package p91

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p81"
	"unsafe"
)

func Fn76(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dA, dB, dC, dD, dE, x, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, d, y, bW, aE, O, C, g, P, h, i, j, dQ, dR, dS int32
	var dT, dU, dV, dW, e, dX, T, dY, aF, ad, aG, dZ, bX, d0, bY, d1 int32
	var d2, d3, bZ, aH, d4, b0, b1, ae, bd, Q, d5, af, b2, be, bf, bg int32
	var d6, b3, d7, d8, b4, ag, d9, b5, ea, N, eb, b6, bh, c, ec, ed int32
	var ee, D, ef, b7, aI, E, eg, b8, b9, bi, bj, U, eh, ca, aJ, R int32
	var ei, ej, cb, ek, aK, el, em, en, cc, bk, eo, ep, aL, eq, cd, er int32
	var V, es, et, eu, ev, ew, W, ex, ey, ez, eA, eB, eC, S, ce, cf int32
	var cg, aM, bl, eD, eE, eF, eG, eH, eI, eJ, ah, eK, eL, bm, eM, ch int32
	var aN, aO, bn, eN, ci, eO, eP, H, eQ, cj, bo, eR, eS, ck, eT, ai int32
	var eU, eV, eW, cl, cm, aP, cn, co, eX, eY, eZ, cp, bp, e0, e1, e2 int32
	var e3, e4, aQ, aR, aS, aT, e5, e6, e7, e8, e9, fa, X, fb, fc, fd int32
	var cq, fe, aj, ff, aU, fg, I, aV, aW, fh, cr, cs, ct, cu, fi, aX int32
	var f, J, z, F, K, fj, aY, fk, ak, fl, fm, fn, fo, fp, al, fq int32
	var fr, fs, ft, fu, aZ, cv, cw, cx, cy, fv, fw, fx, fy, fz, fA, fB int32
	var a0, fC, fD, cz, cA, cB, bq, fE, fF, am, an, ao, a1, fG, cC, a2 int32
	var fH, cD, fI, fJ, ap, fK, cE, Y, cF, fL, cG, a3, fM, fN, cH, fO int32
	var Z, fP, br, fQ, cI, fR, fS, bs, fT, fU, cJ, fV, bt, bu, bv, bw int32
	var fW, fX, fY, fZ, f0, f1, aq, f2, f3, f4, cK, f5, aa, f6, f7, a4 int32
	var G, f8, f9, ga, cL, gb, cM, cN, gc, gd, bx, cO, ge, gf, by, cP int32
	var cQ, a5, a6, gg, gh, gi, bz, ab, ac, gj, bA, bB, gk, gl, gm, cR int32
	var cS, gn, gp, a7, gq, a8, bC, gr, gs, gt, gu, cT, cU, cV, cW, gv int32
	var cX, a9, ar, ba, gw, bD, gx, gy, gz, gA, gB, bE, gC, gD, gE, bF int32
	var L, cY, gF, gG, gH, gI, gJ, gK, gL, bG, gM, gN, bH, cZ, bb, gO int32
	var gP, gQ, c0, gR, gS, bI, gT, bc, gU, gV, c1, gW, c2, gX, c3, c4 int32
	var gY, gZ, g0, g1, g2, g3, bJ, g4, g5, g6, c5, g7, c6, g8, g9, c7 int32
	var as, bK, c8, c9, da, db, dc, dd, de, ha, df, hb, hc, at, hd, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, he, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, hf, hg, hh, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, hi, hj, hk, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, hl, hm int32
	var bV, hn, ho, hp, k, l, n, o, p, q, r, s, t, u, v, w int32
	var hq, hr, hs, ht, hu, hv, A, hw, hx, hy int32
	B = 0
	dA = m.G1
	if dA == 2 {
		goto n
	}
	d = l0
	y = l1
	bW = B
	aE = B
	O = B
	C = B
	g = B
	P = B
	h = B
	i = B
	j = B
o:
	dQ = m.G1
	if dQ == 2 {
		goto p
	}
	e = B
q:
	dX = m.G1
	if dX != 0 {
		goto r
	}
	T = base.B2i32(d == 0)
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	ad = T
	aG = aE
u:
	dZ = m.G1
	if ad != 0 {
		goto v
	}
	bX = 1
w:
	if bX != 0 {
		goto x
	}
	aH = aG
y:
	d4 = m.G1
	if d4 == 0 {
		goto z
	}
	ae = ad
	bd = aH
	Q = O
A:
	d5 = m.G1
	if d5 == 0 {
		goto B
	}
	bf = bd
	bg = P
C:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	b4 = bf
	ag = bg
G:
	d9 = m.G1
	if d9 == 0 {
		goto H
	}
	bh = ae
	c = b4
I:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	D = y
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	aI = bh
	E = C
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	bi = aI
	bj = Q
	U = ag
O:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	aJ = bi
	R = bj
Q:
	ei = m.G1
	if ei == 0 {
		goto R
	}
	aK = aJ
S:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	cc = aK
U:
	bk = cc
f:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	aL = bk
W:
	eq = m.G1
	if aL != 0 {
		goto X
	}
	cd = 1
Y:
	if cd != 0 {
		goto Z
	}
	aU = D
aa:
	fg = m.G1
	if fg == 0 {
		goto ab
	}
	I = aU
	aV = aL
	aW = R
ac:
	fh = m.G1
	if fh == 0 {
		goto ad
	}
	aX = aW
	f = g
	J = U
	z = h
	F = i
	K = j
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	aY = aV
ag:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	aa = aY
ai:
	f6 = m.G1
	if f6 == 0 {
		goto aj
	}
	a4 = aa
	G = aX
ak:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 6) != 0 {
		goto al
	}
	cL = a4
am:
	gb = m.G1
	if gb == 0 {
		goto an
	}
	a5 = cL
	a6 = E
ao:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	bz = a5
	ab = G
	ac = a6
as:
	gj = m.G1
	if gj == 0 {
		goto at
	}
	bB = bz
au:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
aw:
	gm = m.G1
	if gm == 0 {
		goto ax
	}
	a8 = bB
	bC = ab
ay:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
aA:
	gt = m.G1
	if gt == 0 {
		goto aB
	}
	cT = bC
aC:
	cU = a8
	cV = cT
	cW = ac
aD:
	gv = m.G1
	if gv != 0 {
		goto aE
	}
	cX = 0
aF:
	a9 = cX
	ar = cV
	ba = cW
g:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
	c6 = I
aH:
	g8 = m.G1
	if g8 == 0 {
		goto aI
	}
	c7 = c6
aJ:
	as = c7
	bK = a9
	c8 = ar
	c9 = ba
	da = f
	db = J
	dc = z
	dd = F
	de = K
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	dg = c8
aM:
	dh = as
	di = bK
	dj = dg
	dk = c9
	dl = da
	dm = db
	dn = dc
	do = dd
	dp = de
aN:
	he = m.G1
	if he == 0 {
		goto aO
	}
	au = dh
	av = di
	aw = c
	ax = dj
	ay = dk
	az = dl
	aA = dm
	aB = dn
	aC = do
	aD = dp
c:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 11) != 0 {
		goto aP
	}
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	bL = au
	bM = av
	bN = aw
	bO = ax
	bP = ay
	bQ = az
	bR = aA
	bS = aB
	bT = aC
	bU = aD
aS:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
aU:
	hk = m.G1
	if hk == 0 {
		goto aV
	}
	dq = bL
	dr = bM
	ds = bN
	dt = bO
	du = bP
	dv = bQ
	dw = bR
	dx = bS
	dy = bT
	dz = bU
aW:
	hl = m.G1
	if hl == 0 {
		goto aX
	}
	bV = d
aY:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 13) != 0 {
		goto aZ
	}
a0:
	hp = m.G1
	if hp == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 44
	dE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	dG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = dF
	y = dP
	bW = dG
	aE = dH
	O = dI
	C = dJ
	g = dK
	P = dL
	h = dM
	i = dN
	j = dO
	goto o
a:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = w
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = v
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 44
	m.StepsLeft = b
	return 0
p:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	e = dW
	goto q
r:
	T = bW
	goto s
t:
	if T != 0 {
		au = y
		av = T
		aw = aE
		ax = O
		ay = C
		az = g
		aA = P
		aB = h
		aC = i
		aD = j
		goto c
	}
	if d&3 != 0 {
		au = y
		av = T
		aw = aE
		ax = O
		ay = C
		az = g
		aA = P
		aB = h
		aC = i
		aD = j
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&2048 != 0 {
		au = y
		av = T
		aw = aF
		ax = O
		ay = C
		az = g
		aA = P
		aB = h
		aC = i
		aD = j
		goto c
	}
	ad = base.B2i32(aF&16415 != 16389)
	aG = aF
	goto u
v:
	bX = dZ
	goto w
x:
	d0 = m.G1
	bY = 0
	if base.B2i32(d0 == bY)|base.B2i32(e == bY) != 0 {
		goto a2
	}
a3:
	d2 = m.G1
	if d2 != 0 {
		goto a4
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = d3
a5:
	aH = bZ
	goto y
a2:
	m.StepsLeft = b - 1
	Fn7454(m, d)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		k = d
		l = y
		n = ad
		o = aG
		p = O
		q = C
		r = g
		s = P
		t = h
		u = i
		v = j
		w = 0
		goto a
	}
	goto a3
a4:
	bZ = aG
	goto a5
z:
	if aH&31 != 12 {
		bL = y
		bM = ad
		bN = aH
		bO = O
		bP = C
		bQ = g
		bR = P
		bS = h
		bT = i
		bU = j
		goto aS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = b0 & -2
	ae = b1
	bd = b1
	Q = b0
	goto A
B:
	af = bd
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = base.B2i32(af == 17194592)
	if af == 17194592 {
		b4 = af
		ag = b2
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if be != 0 {
		af = be
		goto a6
	}
	bf = be
	bg = b2
	goto C
D:
	m.StepsLeft = b - 1
	Fn3913(m, ae, 17194592)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	d7 = m.G1
	if d7 == b3 {
		k = d
		l = y
		n = ae
		o = bf
		p = Q
		q = C
		r = g
		s = bg
		t = h
		u = i
		v = j
		w = b3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b5 = d + 20
	if Q&1 == 0 {
		goto a7
	}
	N = b5
a8:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+381)))
	if eb == 1 {
		dq = y
		dr = ae
		ds = N
		dt = Q
		du = C
		dv = g
		dw = ag
		dx = h
		dy = i
		dz = j
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = N + 344
	b6 = N + 328
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = b6
	bh = b6
	c = N
	goto I
a7:
	ea = *(*int32)(unsafe.Add(a, uint32(b5)))
	N = ea
	goto a8
J:
	m.StepsLeft = b - 1
	ed = Fn88(m, y)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = d
		l = y
		n = bh
		o = c
		p = Q
		q = C
		r = g
		s = ag
		t = h
		u = i
		v = j
		w = 2
		goto a
	}
	D = ed
	goto K
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aI = base.B2i32(b7 == 0)
	E = b7
	goto M
N:
	if aI != 0 {
		dh = D
		di = aI
		dj = Q
		dk = E
		dl = g
		dm = ag
		dn = h
		do = i
		dp = j
		goto aN
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bi = b8
	bj = b9
	U = base.B2i32(b8 != b9)
	goto O
P:
	if U != 0 {
		I = D
		aV = bi
		aW = bj
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+360))
	aJ = base.B2i32(ca == 0)
	R = ca
	goto Q
R:
	if aJ != 0 {
		bk = aJ
		goto f
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	cb = ej & 8
	if cb != 0 {
		bk = cb
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = ek
	goto S
T:
	m.StepsLeft = b - 1
	em = Fn7488(m, R, aK)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		k = d
		l = D
		n = aK
		o = c
		p = R
		q = E
		r = g
		s = U
		t = h
		u = i
		v = j
		w = 3
		goto a
	}
	cc = em
	goto U
V:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	aL = ep & 8
	goto W
X:
	cd = eq
	goto Y
Z:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto a9
	}
	aj = D
ba:
	ff = m.G1
	if ff != 0 {
		goto d
	}
	if aj == 0 {
		goto d
	}
	if aj&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
d:
	aU = aj
	goto aa
a9:
	V = 0
	es = m.G1
	if es == 2 {
		goto bb
	}
	S = D
	ce = V
	cf = V
	cg = V
	aM = V
	bl = V
bc:
	eD = m.G1
	if eD == 2 {
		goto bd
	}
	ah = V
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	aN = ce
	aO = cf
	bn = cg
bg:
	eN = m.G1
	ci = 0
	if base.B2i32(eN == ci)|base.B2i32(ah == ci) != 0 {
		goto bh
	}
	H = aN
bi:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	bo = aO
bk:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ah == 1) != 0 {
		goto bl
	}
	ai = aM
bm:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto bn
	}
	eW = *(*int32)(unsafe.Add(a, uint32(S)))
	cl = 127
	cm = int32(uint32(eW)>>22) & cl
	aP = cm
	cn = base.B2i32(cm != cl)
bo:
	if cn != 0 {
		goto bp
	}
	co = 1
bq:
	if co != 0 {
		goto br
	}
	bp = aP
bs:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(ah == 3) != 0 {
		goto bt
	}
bu:
	e2 = m.G1
	if e2 == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		k = d
		l = D
		n = aL
		o = c
		p = R
		q = E
		r = g
		s = U
		t = h
		u = i
		v = j
		w = 4
		goto a
	}
	aj = cq
	goto ba
bb:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 24
	ew = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	ey = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(W)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	S = ex
	ce = eC
	cf = ey
	cg = ez
	aM = eA
	bl = eB
	goto bc
b:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = aT
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bl
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	cq = 0
	goto h
bd:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	ah = eJ
	goto be
bf:
	eL = m.G0
	bm = eL - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	eM = Fn5948(m, S)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ch
	aN = eM
	aO = ch
	bn = bm
	goto bg
bh:
	m.StepsLeft = b - 1
	eO = Fn4356(m, aO, aN, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aQ = aN
		aR = aO
		aS = aM
		aT = 0
		goto b
	}
	H = eO
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(H+20))) = 0
	cj = H + 12
	*(*int64)(unsafe.Add(a, uint32(cj))) = 0
	bo = cj
	goto bk
bl:
	m.StepsLeft = b - 1
	eS = Fn7420(m, H, S)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eT = m.G1
	if eT == ck {
		aQ = H
		aR = bo
		aS = aM
		aT = ck
		goto b
	}
	ai = eS
	goto bm
bn:
	aP = bo
	cn = bl
	goto bo
bp:
	co = eU
	goto bq
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ah == 2) != 0 {
		goto bw
	}
	cp = aP
bx:
	bp = cp
	goto bs
bw:
	m.StepsLeft = b - 1
	eY = Fn3462(m, S)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aQ = H
		aR = aP
		aS = ai
		aT = 2
		goto b
	}
	cp = eY
	goto bx
bt:
	m.StepsLeft = b - 1
	Fn3489(m, ai, bp)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		aQ = H
		aR = bp
		aS = ai
		aT = 3
		goto b
	}
	goto bu
bv:
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e3&3145728 | e4&-3145729
	m.G0 = bn + 16
	cq = ai
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aU
	as = aU
	bK = 0
	c8 = R
	c9 = E
	da = g
	db = U
	dc = h
	dd = i
	de = j
	goto aK
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = aW - cr
	ct = aW - aV
	cu = *(*int32)(unsafe.Add(a, uint32(c)+360))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	aX = cu
	f = ct
	J = base.B2i32(fi&8 == 0)
	z = cs - ct
	F = cs
	K = cr
	goto ae
af:
	if J != 0 {
		bz = aV
		ab = aX
		ac = E
		goto as
	}
	aY = E + f
	goto ag
ah:
	ak = 0
	fl = m.G1
	if fl == 2 {
		goto by
	}
	aZ = aY
	cv = ak
	cw = ak
	cx = ak
	cy = ak
bz:
	fv = m.G1
	if fv == 2 {
		goto bA
	}
	a0 = ak
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	am = cv
	an = cw
	ao = cx
	a1 = cy
bD:
	fG = m.G1
	if fG == 0 {
		goto bE
	}
	a2 = aZ
bF:
	fH = m.G1
	cD = 0
	if base.B2i32(fH == cD)|base.B2i32(a0 == cD) != 0 {
		goto bG
	}
	ap = am
bH:
	fK = m.G1
	if fK == 0 {
		goto bI
	}
	Y = a2
	cF = ap
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	a3 = cF
bL:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(a0 == 1) != 0 {
		goto bM
	}
	Z = a3
bN:
	fP = m.G1
	if fP == 0 {
		goto bO
	}
	br = an
bP:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(a0 == 2) != 0 {
		goto bQ
	}
	bs = Y
bR:
	fT = m.G1
	if fT == 0 {
		goto bS
	}
bT:
	cJ = Z
bU:
	fV = m.G1
	if fV == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f5 = m.G1
	if f5 == 1 {
		k = d
		l = I
		n = aY
		o = c
		p = aX
		q = E
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 5
		goto a
	}
	aa = cK
	goto ai
by:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 20
	fp = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(al)))
	fr = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aZ = fq
	cv = fu
	cw = fr
	cx = fs
	cy = ft
	goto bz
e:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bw
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bt
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = a1
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	cK = 0
	goto i
bA:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	a0 = fB
	goto bB
bC:
	fD = m.G0
	cz = fD - 16
	m.G0 = cz
	cA = aZ + 17
	cB = 24
	if uint32(cB) < uint32(cA) {
		goto bW
	}
	bq = cB
bX:
	m.StepsLeft = b - 1
	fE = Fn4472(m, bq)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, _consts[2]))
	am = base.B2i32(fE == 0)
	an = bq
	ao = cz
	a1 = fF
	goto bD
bW:
	bq = cA
	goto bX
bE:
	if am != 0 {
		Y = aZ
		cF = am
		goto bJ
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cC
	a2 = cC
	goto bF
bG:
	m.StepsLeft = b - 1
	fI = Fn4356(m, a2, a1, 5, an)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bt = a2
		bu = am
		bv = an
		bw = 0
		goto e
	}
	ap = fI
	goto bH
bI:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+16))) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = cE
	cJ = ap
	goto bU
bK:
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cG
	a3 = cG
	goto bL
bM:
	m.StepsLeft = b - 1
	fN = Fn4356(m, a3, a1, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fO = m.G1
	if fO == cH {
		bt = Y
		bu = a3
		bv = an
		bw = cH
		goto e
	}
	Z = fN
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(Z+20))) = Y
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = 0
	br = Z + 16
	goto bP
bQ:
	cI = 1
	m.StepsLeft = b - 1
	fR = Fn4508(m, Y, cI)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == cI {
		bt = Y
		bu = Z
		bv = br
		bw = 2
		goto e
	}
	bs = fR
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(fU)
	goto bT
bV:
	m.G0 = ao + 16
	cK = cJ
	goto i
aj:
	if aa == 0 {
		goto j
	}
	if aa&3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
j:
	f7 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = f7
	G = aa
	goto ak
al:
	m.StepsLeft = b - 1
	f9 = Fn3491(m, G, a4)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		k = d
		l = I
		n = a4
		o = c
		p = G
		q = E
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 6
		goto a
	}
	cL = f9
	goto am
an:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+360))
	cN = cM + 16
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+1)))
	if gc&32 != 0 {
		goto bY
	}
	bx = cN
bZ:
	cO = G + 16
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if ge&32 != 0 {
		goto b0
	}
	by = cO
b1:
	if f != 0 {
		goto b2
	}
	cQ = bx
b3:
	a5 = cQ
	a6 = by
	goto ao
bY:
	gd = *(*int32)(unsafe.Add(a, uint32(cN)))
	bx = gd
	goto bZ
b0:
	gf = *(*int32)(unsafe.Add(a, uint32(cO)))
	by = gf
	goto b1
b2:
	cP = bx + z
	base.MemoryCopy(m, by, cP, f)
	cQ = cP
	goto b3
ap:
	m.StepsLeft = b - 1
	Fn7451(m, G, f)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = d
		l = I
		n = a5
		o = c
		p = G
		q = a6
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 7
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = G
	cU = a5
	cV = G
	cW = a6
	goto aD
at:
	bA = bz - K
	if uint32(F) < 512 {
		a9 = bA
		ar = ab
		ba = ac
		goto g
	}
	if uint32(z) <= uint32(int32(uint32(F)>>1)) {
		a9 = bA
		ar = ab
		ba = ac
		goto g
	}
	bB = bA
	goto au
av:
	m.StepsLeft = b - 1
	Fn7454(m, ab)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = d
		l = I
		n = bB
		o = c
		p = ab
		q = ac
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 8
		goto a
	}
	goto aw
ax:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+360))
	cS = cR + 16
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+1)))
	if gn&32 != 0 {
		goto b4
	}
	a7 = cS
b5:
	if f != 0 {
		goto b6
	}
b7:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+360))
	a8 = gq
	bC = a7
	goto ay
b4:
	gp = *(*int32)(unsafe.Add(a, uint32(cS)))
	a7 = gp
	goto b5
b6:
	base.MemoryCopy(m, a7, a7+z, f)
	goto b7
az:
	m.StepsLeft = b - 1
	Fn7451(m, a8, f)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		k = d
		l = I
		n = a8
		o = c
		p = bC
		q = ac
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 9
		goto a
	}
	goto aA
aB:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+360))
	cT = gu
	goto aC
aE:
	cX = cU
	goto aF
aG:
	bD = 0
	gx = m.G1
	if gx == 2 {
		goto b8
	}
	bF = ar
	L = I
	cY = bD
b9:
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	bG = bD
cb:
	gM = m.G1
	if gM == 0 {
		goto cc
	}
	cZ = bD
	bb = cY
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
cf:
	gQ = m.G1
	c0 = 0
	if base.B2i32(gQ == c0)|base.B2i32(bG == c0) != 0 {
		goto cg
	}
	bI = L
ch:
	gT = m.G1
	if gT == 0 {
		goto ci
	}
cj:
	bc = bI
ck:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bG == 1) != 0 {
		goto cl
	}
	c2 = bc
cm:
	gX = m.G1
	if gX == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g7 = m.G1
	if g7 == 1 {
		k = d
		l = I
		n = a9
		o = c
		p = ar
		q = ba
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 10
		goto a
	}
	c6 = c5
	goto aH
b8:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 12
	gB = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gD = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bF = gC
	L = gD
	cY = gE
	goto b9
l:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c4
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bb
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	c5 = 0
	goto k
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bG = gL
	goto cb
cc:
	gN = m.G0
	bH = gN - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = L
	cZ = base.B2i32(L == 0)
	bb = bH
	goto cd
ce:
	if cZ != 0 {
		goto m
	}
	if L&3 != 0 {
		goto m
	}
	gP = *(*int32)(unsafe.Add(a, uint32(L)))
	if gP&31 == 5 {
		bc = L
		goto ck
	}
m:
	goto cf
cg:
	m.StepsLeft = b - 1
	gR = Fn5985(m, L, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		c3 = L
		c4 = 0
		goto l
	}
	bI = gR
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bI
	goto cj
cl:
	m.StepsLeft = b - 1
	gV = Fn7523(m, bF, bc)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gW = m.G1
	if gW == c1 {
		c3 = bc
		c4 = c1
		goto l
	}
	c2 = gV
	goto cm
cn:
	m.G0 = bb + 16
	c5 = c2
	goto k
aI:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	c7 = g9
	goto aJ
aL:
	df = as + 16
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if hb&32 != 0 {
		goto co
	}
	at = df
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bK + at
	hd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at + hd
	dg = at
	goto aM
co:
	hc = *(*int32)(unsafe.Add(a, uint32(df)))
	at = hc
	goto cp
aO:
	m.StepsLeft = b
	return d
aP:
	m.StepsLeft = b - 1
	Fn3997(m, d)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		k = d
		l = au
		n = av
		o = aw
		p = ax
		q = ay
		r = az
		s = aA
		t = aB
		u = aC
		v = aD
		w = 11
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn3914(m, d, 16827749)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		k = d
		l = bL
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = bR
		t = bS
		u = bT
		v = bU
		w = 12
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hm = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = hm
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3887(m, bV, 16780154, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		k = bV
		l = dq
		n = dr
		o = ds
		p = dt
		q = du
		r = dv
		s = dw
		t = dx
		u = dy
		v = dz
		w = 13
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d1, d2, d3, d4, d5, o, d6, d7, d8, d9, ea, eb, ec, ed, d int32
	var av, c, a9, cy, h, P, ba, ee, ef, eg, eh, ei, ej, ek, i, el int32
	var j, e, em, en, aw, k, eo, cz, ep, cA, eq, ab, Q, er, cB, es int32
	var cC, et, eu, ev, ew, ex, R, ey, ez, eA, eB, eC, eD, S, cD, bb int32
	var cE, v, w, eE, eF, eG, eH, eI, eJ, eK, ax, eL, cF, cG, cH, bc int32
	var bd, eM, be, ay, bf, x, ac, eN, bg, eO, eP, cI, az, eQ, bh, cJ int32
	var eR, eS, bi, cK, eT, eU, bj, cL, eV, eW, cM, aA, eX, bk, ad, cN int32
	var eY, eZ, cO, cP, cQ, bl, bm, cR, e0, e1, cS, bn, cT, aB, aC, e2 int32
	var aD, cU, bo, cV, cW, e3, T, aE, p, e4, cX, e5, e6, U, e7, bp int32
	var e8, e9, fa, fb, fc, bq, fd, fe, ff, br, cY, bs, fg, fh, fi, fj int32
	var fk, fl, fm, aF, fn, fo, ae, aG, bt, fp, cZ, c0, fq, fr, af, fs int32
	var aH, ft, bu, bv, fu, c1, fv, fw, y, fx, fy, fz, fA, fB, bw, fC int32
	var bx, by, bz, fD, fE, fF, fG, fH, fI, bA, fJ, fK, fL, c2, c3, fM int32
	var ag, fN, bB, bC, c4, aI, bD, c5, c6, bE, bF, aJ, bG, fO, c7, bH int32
	var c8, c9, fP, da, fQ, fR, fS, fT, fU, db, fV, fW, bI, dc, fX, fY int32
	var fZ, f0, f1, f2, f3, dd, f4, f5, aK, f6, bJ, bK, f7, de, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, df, gg, gh, gi, gj, gk, bL, bM, bN, bO int32
	var bP, gl, gm, gn, gp, gq, gr, V, gs, gt, gu, dg, gv, bQ, gw, l int32
	var q, dh, f, W, r, X, gx, bR, di, aL, bS, aM, aN, dj, gy, gz int32
	var dk, dl, dm, bT, bU, dn, gA, gB, do, bV, dp, bW, aO, gC, aP, dq int32
	var bX, dr, ds, gD, z, aQ, bY, gE, gF, dt, gG, ah, gH, aR, gI, bZ int32
	var du, b0, b1, dv, dw, dx, ai, aj, ak, Y, al, am, an, ao, ap, gJ int32
	var dy, aS, A, s, aq, t, B, C, D, n, gK, gL, aT, gM, gN, gO int32
	var ar, gP, dz, b2, gQ, b3, gR, gS, gT, gU, gV, b4, gW, gX, gY, b5 int32
	var dA, b6, gZ, g0, g1, g2, g3, g4, g5, aU, g6, g7, as, aV, b7, g8 int32
	var dB, dC, g9, ha, at, hb, aW, hc, b8, b9, hd, dD, he, hf, E, hg int32
	var hh, hi, hj, hk, ca, hl, cb, cc, cd, hm, hn, ho, hp, hq, hr, ce int32
	var hs, ht, hu, dE, hv, cf, hw, dF, au, Z, aX, aa, aY, aZ, a0, a1 int32
	var hx, hy, a2, hz, hA, a3, hB, hC, hD, cg, hE, ch, hF, ci, hG, hH int32
	var hI, hJ, hK, a4, hL, hM, hN, hO, a5, cj, dG, dH, hP, hQ, hR, hS int32
	var hT, hU, hV, dI, hW, hX, hY, ck, cl, hZ, dJ, h0, h1, dK, h2, h3 int32
	var h4, h5, h6, h7, h8, a6, h9, ia, ib, dL, ic, dM, cm, cn, co, a7 int32
	var cp, cq, cr, cs, ct, id, dN, dO, dP, dQ, dR, cu, dS, dT, dU, ie int32
	var dV, ig, ih, ii, ij, ik, dW, il, im, cv, dX, in, io, ip, iq, ir int32
	var is, it, dY, iu, iv, a8, iw, cw, cx, ix, dZ, iy, iz, iA, iB, iC int32
	var iD, iE, iF, d0, iG, iH, iI, iJ, iK, F, G, H, I, J, K, L int32
	var N, O, iL, iM, iN, iO, iP, iQ, u, iR, iS, iT int32
	_, _ = e2, gC
	g = 0
	d1 = m.G1
	if d1 == 2 {
		goto u
	}
	d = l0
	av = l1
	c = l2
	a9 = l3
	cy = g
	h = g
	P = g
	ba = g
v:
	ee = m.G1
	if ee == 2 {
		goto w
	}
	i = g
x:
	el = m.G1
	if el == 0 {
		goto y
	}
	j = a9
	e = cy
z:
	em = m.G1
	if em == 0 {
		goto A
	}
	aw = av
	k = ba
B:
	eo = m.G1
	if eo == 0 {
		goto C
	}
	ab = aw
	Q = P
D:
	er = m.G1
	if ab != 0 {
		goto E
	}
	cB = 1
F:
	if cB != 0 {
		goto G
	}
	l = d
	q = c
	dh = j
	f = e
	W = i
	r = Q
	X = k
H:
	gx = m.G1
	if gx == 0 {
		goto I
	}
	z = ab
	aQ = dh
	bY = h
J:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(W == 1) != 0 {
		goto K
	}
	ah = aQ
L:
	gH = m.G1
	if gH == 0 {
		goto M
	}
	dw = z
	dx = bY
N:
	ai = l
	aj = dw
	ak = q
	Y = ah
	al = f
	am = dx
	an = W
	ao = r
	ap = X
b:
	gJ = m.G1
	if Y != 0 {
		goto O
	}
	dy = 1
P:
	if dy == 0 {
		cm = ai
		cn = aj
		co = ak
		a7 = Y
		cp = al
		cq = am
		cr = an
		cs = ao
		ct = ap
		goto h
	}
	aS = ai
	A = aj
	s = ak
	aq = Y
	t = al
	B = am
	C = an
	D = ao
	n = ap
c:
	gK = m.G1
	if gK == 0 {
		goto Q
	}
	aT = aS
R:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(C == 2) != 0 {
		goto S
	}
	ar = aq
T:
	gP = m.G1
	if gP == 0 {
		goto U
	}
	b2 = aT
V:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(C == 3) != 0 {
		goto W
	}
	cf = b2
X:
	hw = m.G1
	if hw == 0 {
		goto Y
	}
	dF = cf
	au = A
	Z = s
	aX = ar
	aa = t
	aY = B
	aZ = C
	a0 = D
	a1 = n
Z:
	hx = m.G1
	if hx == 0 {
		goto aa
	}
	a2 = dF
ab:
	hz = m.G1
	if hz == 0 {
		goto ac
	}
	a3 = a2
ad:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aZ == 4) != 0 {
		goto ae
	}
	cg = a3
af:
	hE = m.G1
	if hE == 0 {
		goto ag
	}
	ch = cg
ah:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(aZ == 5) != 0 {
		goto ai
	}
	dM = aX
aj:
	cm = ch
	cn = au
	co = Z
	a7 = dM
	cp = aa
	cq = aY
	cr = aZ
	cs = a0
	ct = a1
h:
	id = m.G1
	if id == 0 {
		goto ak
	}
	dN = cm
	dO = cn
	dP = co
	dQ = a7
	dR = cp
	cu = cq
	dS = cr
	dT = cs
	dU = ct
al:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(dS == 6) != 0 {
		goto am
	}
an:
	iK = m.G1
	if iK == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 32
	d5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(o)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = d6
	av = ed
	c = d7
	a9 = d8
	cy = d9
	h = ea
	P = eb
	ba = ec
	goto v
a:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = O
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = N
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 32
	m.StepsLeft = b
	return 0
w:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	i = ek
	goto x
y:
	j = 0
	e = a9 - c
	goto z
A:
	if j != 0 {
		dF = d
		au = av
		Z = c
		aX = j
		aa = e
		aY = h
		aZ = i
		a0 = P
		a1 = ba
		goto Z
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(av)+22)))
	aw = base.B2i32(55 < uint32(e))
	k = en
	goto B
C:
	if aw != 0 {
		aS = d
		A = aw
		s = c
		aq = j
		t = e
		B = h
		C = i
		D = P
		n = k
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+284))
	ep = base.B2i32(cz == 0)
	if cz == 0 {
		aS = d
		A = ep
		s = c
		aq = j
		t = e
		B = h
		C = i
		D = P
		n = k
		goto c
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	eq = base.B2i32(25 < uint32(cA&-33-65))
	if 25 < uint32(cA&-33-65) {
		aS = d
		A = eq
		s = c
		aq = j
		t = e
		B = h
		C = i
		D = P
		n = k
		goto c
	}
	ab = base.B2i32(k&1 == 0)
	Q = d + 28
	goto D
E:
	cB = er
	goto F
G:
	es = m.G1
	cC = 0
	if base.B2i32(es == cC)|base.B2i32(i == cC) != 0 {
		goto ap
	}
	bQ = j
aq:
	gw = m.G1
	if gw == 0 {
		ai = d
		aj = ab
		ak = c
		Y = bQ
		al = e
		am = h
		an = i
		ao = Q
		ap = k
		goto b
	}
	l = d
	q = c
	dh = bQ
	f = e
	W = i
	r = Q
	X = k
	goto H
ap:
	et = m.G1
	if et == 2 {
		goto ar
	}
	S = c
	cD = g
	bb = g
	cE = g
	v = Q
	w = e
as:
	eE = m.G1
	if eE == 2 {
		goto at
	}
	ax = g
au:
	eL = m.G1
	if eL == 0 {
		goto av
	}
	cH = g
	bc = cD
	bd = cE
aw:
	eM = m.G1
	if eM == 0 {
		goto ax
	}
	T = bc
	aE = bb
	p = bd
ay:
	e4 = m.G1
	cX = 0
	if base.B2i32(e4 == cX)|base.B2i32(ax == cX) != 0 {
		goto az
	}
	U = S
aA:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(ax == 1) != 0 {
		goto aB
	}
	ag = aE
aC:
	fN = m.G1
	if fN == 0 {
		goto aD
	}
	c5 = T
	c6 = p
aE:
	bE = U
	bF = c5
	aJ = ag
	bG = c6
i:
	fO = m.G1
	if fO == 0 {
		dg = aJ
		goto j
	}
	c7 = bE
	bH = bF
	c8 = aJ
	c9 = bG
aF:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ax == 2) != 0 {
		goto aG
	}
aH:
	gk = m.G1
	if gk == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gv = m.G1
	if gv == 1 {
		F = d
		G = ab
		H = c
		I = j
		J = e
		K = h
		L = Q
		N = k
		O = 0
		goto a
	}
	bQ = dg
	goto aq
ar:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 24
	ex = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	ez = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(R)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(R)+20))
	S = ez
	cD = eB
	bb = eD
	cE = eC
	v = ey
	w = eA
	goto as
d:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = bP
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = bN
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 24
	dg = 0
	goto j
at:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ax = eK
	goto au
av:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	cH = cG
	bc = base.B2i32(cG <= cF)
	bd = cF
	goto aw
ax:
	if bc == 0 {
		goto aJ
	}
	cV = bb
	cW = bd
aK:
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	T = e3
	aE = cV
	p = cW
	goto ay
aJ:
	be = cH - 1
	ay = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(uint32(be+ay) >> 1)
	x = *(*int32)(unsafe.Add(a, uint32(v+4+bf<<2)))
	ac = 0
	eN = m.G0
	bg = eN - 16
	if x == ac {
		goto e
	}
	if x&3 != 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if eO&31 != 20 {
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ad = eP
k:
	cN = ad + 16
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if eY&32 != 0 {
		goto aM
	}
	cO = cN
aN:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if w != cP {
		goto aO
	}
	if w != 0 {
		goto aP
	}
aQ:
	aB = 0
aR:
	if aB == 0 {
		bE = S
		bF = aB
		aJ = x
		bG = ay
		goto i
	}
	aC = aB
aS:
	e2 = base.B2i32(0 < aC)
	if 0 < aC {
		goto aT
	}
	aD = ay
aU:
	cU = bf - 1
	if 0 < aC {
		goto aV
	}
	bo = cU
aW:
	if aD <= bo {
		be = bo
		ay = aD
		goto aL
	}
	cV = cU
	cW = aD
	goto aK
e:
	if 44799 < uint32(x) {
		goto aX
	}
	cI = 8
aY:
	az = int32(uint32(x) >> (uint(cI) % 32))
	if az == 0 {
		bk = ac
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(eQ) <= uint32(az) {
		bk = ac
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bh
	cJ = bh + 20
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bh+16))))
	if eR&1 == 0 {
		goto aZ
	}
	bi = cJ
a0:
	cK = int32(uint32(az) >> 9)
	eT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(eT) <= uint32(cK) {
		aA = ac
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(eU+cK<<2)))
	if bj == 0 {
		aA = ac
		goto m
	}
	cL = bj + 20
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bj+16))))
	if eV&1 != 0 {
		goto a1
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = eW
a2:
	aA = cM + az&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bg + 12
	if aA == 0 {
		goto a3
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bk = eX
l:
	ad = bk
	goto k
aX:
	cI = 12
	goto aY
aZ:
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bi = eS
	goto a0
a1:
	cM = cL
	goto a2
a3:
	ad = 0
	goto k
aM:
	eZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = eZ
	goto aN
aO:
	if uint32(w) < uint32(cP) {
		goto a4
	}
	cQ = 1
a5:
	aC = cQ
	goto aS
a4:
	cQ = -1
	goto a5
aP:
	bl = S
	bm = cO
	cR = w
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	cS = e0 - e1
	if cS != 0 {
		aB = cS
		goto aR
	}
	bn = 1
	cT = cR - bn
	if cT != 0 {
		bl = bl + bn
		bm = bm + bn
		cR = cT
		goto a6
	}
	goto aQ
aT:
	aD = bf + 1
	goto aU
aV:
	bo = be
	goto aW
az:
	m.StepsLeft = b - 1
	e5 = Fn7571(m, S, w, T)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bL = S
		bM = T
		bN = aE
		bO = p
		bP = 0
		goto d
	}
	U = e5
	goto aA
aB:
	bp = 0
	e8 = m.G1
	if e8 == 2 {
		goto a7
	}
	br = U
	cY = bp
	bs = bp
a8:
	fg = m.G1
	if fg == 2 {
		goto a9
	}
	aF = bp
ba:
	fn = m.G1
	if fn == 0 {
		goto bb
	}
	aG = br
	bt = cY
bc:
	fp = m.G1
	cZ = 0
	if base.B2i32(fp == cZ)|base.B2i32(aF == cZ) != 0 {
		goto bd
	}
	af = aG
be:
	fs = m.G1
	if fs != 0 {
		goto bf
	}
	aH = base.B2i32(af&1 == 0)
bg:
	ft = m.G1
	if ft == 0 {
		goto bh
	}
	bv = af
bi:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aF == 1) != 0 {
		goto bj
	}
bk:
	fw = m.G1
	if fw == 0 {
		goto bl
	}
	y = bv
bm:
	fx = m.G1
	if fx == 0 {
		goto bn
	}
bo:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aF == 2) != 0 {
		goto bp
	}
bq:
	fB = m.G1
	if fB == 0 {
		goto br
	}
	bw = y
n:
	fC = m.G1
	if fC == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c3 = 1
	fM = m.G1
	if fM == c3 {
		bL = U
		bM = T
		bN = aE
		bO = p
		bP = c3
		goto d
	}
	ag = c2
	goto aC
a7:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bq)))
	fe = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = fd
	cY = ff
	bs = fe
	goto a8
f:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bz
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = by
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	c2 = 0
	goto o
a9:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aF = fm
	goto ba
bb:
	fo = m.G0
	ae = fo - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	aG = ae + 8 | 1
	bt = ae
	goto bc
bd:
	c0 = 1
	m.StepsLeft = b - 1
	fq = Fn7403(m, 18695752, aG, c0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == c0 {
		bx = aG
		by = bs
		bz = 0
		goto f
	}
	af = fq
	goto be
bf:
	aH = bs
	goto bg
bh:
	if aH != 0 {
		y = af
		goto bm
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af&-2)))
	if bu&255 == 14 {
		bw = bu
		goto n
	}
	bv = bu
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3907(m, 16846182, 0)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fv = m.G1
	if fv == c1 {
		bx = bv
		by = aH
		bz = c1
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	if y == 0 {
		goto p
	}
	if y&2 != 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(y)))
	if fy&31 == 20 {
		bw = y
		goto n
	}
p:
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3907(m, 16846182, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		bx = y
		by = aH
		bz = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.G0 = bt + 16
	c2 = bw
	goto o
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 62 < bB {
		bE = U
		bF = T
		aJ = ag
		bG = p
		goto i
	}
	bC = bB - p
	if 1073741824 <= uint32(bC) {
		c7 = U
		bH = bC
		c8 = ag
		c9 = p
		goto aF
	}
	c4 = 2
	aI = p<<(uint(c4)%32) + v
	bD = bC << (uint(c4) % 32)
	if bD != 0 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(v))) = bB + 1
	c5 = bD
	c6 = aI
	goto aE
bt:
	base.MemoryCopy(m, aI+8, aI+4, bD)
	goto bu
aG:
	da = 0
	fQ = m.G1
	if fQ == 2 {
		goto bv
	}
	bI = 4
	dc = da
bw:
	fX = m.G1
	if fX == 2 {
		goto bx
	}
	dd = da
by:
	f4 = m.G1
	if f4 == 0 {
		goto bz
	}
	bJ = bI
	bK = dc
bA:
	f7 = m.G1
	de = 0
	if base.B2i32(f7 == de)|base.B2i32(dd == de) != 0 {
		goto bB
	}
bC:
	f9 = m.G1
	if f9 == 0 {
		goto bD
	}
bE:
	gj = m.G1
	if gj == 1 {
		bL = c7
		bM = bH
		bN = c8
		bO = c9
		bP = 2
		goto d
	}
	goto aH
bv:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 8
	fU = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(db)))
	fW = *(*int32)(unsafe.Add(a, uint32(db)+4))
	bI = fV
	dc = fW
	goto bw
bF:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bJ
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bK
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	goto bE
bx:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	dd = f3
	goto by
bz:
	f5 = m.G0
	aK = f5 - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = bI
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bH
	f6 = *(*int32)(unsafe.Add(a, _consts[4]))
	bJ = f6
	bK = aK
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3887(m, bJ, 16956367, bK)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bF
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bR = 0
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if bR < di {
		goto bG
	}
	dr = bR
	ds = h
bH:
	gD = *(*int32)(unsafe.Add(a, _consts[5]))
	z = dr
	aQ = gD
	bY = ds
	goto J
bG:
	aL = bR
	bS = di - 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(uint32(aL+bS) >> 1)
	aN = *(*int32)(unsafe.Add(a, uint32(l+32+aM<<2)))
	dj = aN + 16
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if gy&32 != 0 {
		goto bJ
	}
	dk = dj
bK:
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if dl != f {
		goto bL
	}
	if f != 0 {
		goto bM
	}
bN:
	bW = 0
bO:
	if bW == 0 {
		ai = l
		aj = aL
		ak = q
		Y = aN
		al = f
		am = aM
		an = W
		ao = r
		ap = X
		goto b
	}
	aO = bW
bP:
	gC = base.B2i32(0 < aO)
	if 0 < aO {
		goto bQ
	}
	aP = aL
bR:
	dq = aM - 1
	if 0 < aO {
		goto bS
	}
	bX = dq
bT:
	if aP <= bX {
		aL = aP
		bS = bX
		goto bI
	}
	dr = aP
	ds = dq
	goto bH
bJ:
	gz = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = gz
	goto bK
bL:
	if uint32(f) < uint32(dl) {
		goto bU
	}
	dm = 1
bV:
	aO = dm
	goto bP
bU:
	dm = -1
	goto bV
bM:
	bT = q
	bU = dk
	dn = f
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	do = gA - gB
	if do != 0 {
		bW = do
		goto bO
	}
	bV = 1
	dp = dn - bV
	if dp != 0 {
		bT = bT + bV
		bU = bU + bV
		dn = dp
		goto bW
	}
	goto bN
bQ:
	aP = aM + 1
	goto bR
bS:
	bX = bS
	goto bT
K:
	m.StepsLeft = b - 1
	gF = Fn7571(m, q, f, aQ)
	a = m.M
	b = m.StepsLeft
	dt = 1
	gG = m.G1
	if gG == dt {
		F = l
		G = z
		H = q
		I = aQ
		J = f
		K = bY
		L = r
		N = X
		O = dt
		goto a
	}
	ah = gF
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	gI = base.B2i32(62 < aR)
	if 62 < aR {
		ai = l
		aj = z
		ak = q
		Y = ah
		al = f
		am = gI
		an = W
		ao = r
		ap = X
		goto b
	}
	bZ = aR - z
	if 1073741824 <= uint32(bZ) {
		dN = l
		dO = z
		dP = q
		dQ = ah
		dR = f
		cu = bZ
		dS = W
		dT = r
		dU = X
		goto al
	}
	du = 2
	b0 = z<<(uint(du)%32) + l
	b1 = bZ << (uint(du) % 32)
	if b1 != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(b0)+32)) = ah
	dv = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = dv
	dw = dv
	dx = b1
	goto N
bX:
	base.MemoryCopy(m, b0+36, b0+32, b1)
	goto bY
O:
	dy = gJ
	goto P
Q:
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = gL
	goto R
S:
	m.StepsLeft = b - 1
	gN = Fn7571(m, s, t, aT)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		F = aT
		G = A
		H = s
		I = aq
		J = t
		K = B
		L = D
		N = n
		O = 2
		goto a
	}
	ar = gN
	goto T
U:
	dz = base.B2i32(n&1 == 0)
	if n&1 == 0 {
		cm = dz
		cn = A
		co = s
		a7 = ar
		cp = t
		cq = B
		cr = C
		cs = D
		ct = n
		goto h
	}
	b2 = dz
	goto V
W:
	b3 = 0
	gR = m.G1
	if gR == 2 {
		goto bZ
	}
	b5 = ar
	dA = b3
	b6 = b3
b0:
	gZ = m.G1
	if gZ == 2 {
		goto b1
	}
	aU = b3
b2:
	g6 = m.G1
	if g6 == 0 {
		goto b3
	}
	aV = b5
	b7 = dA
b4:
	g8 = m.G1
	dB = 0
	if base.B2i32(g8 == dB)|base.B2i32(aU == dB) != 0 {
		goto b5
	}
	at = aV
b6:
	hb = m.G1
	if hb != 0 {
		goto b7
	}
	aW = base.B2i32(at&1 == 0)
b8:
	hc = m.G1
	if hc == 0 {
		goto b9
	}
	b9 = at
ca:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(aU == 1) != 0 {
		goto cb
	}
cc:
	hf = m.G1
	if hf == 0 {
		goto cd
	}
	E = b9
ce:
	hg = m.G1
	if hg == 0 {
		goto cf
	}
cg:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(aU == 2) != 0 {
		goto ch
	}
ci:
	hk = m.G1
	if hk == 0 {
		goto cj
	}
	ca = E
q:
	hl = m.G1
	if hl == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hv = m.G1
	if hv == 1 {
		F = b2
		G = A
		H = s
		I = ar
		J = t
		K = B
		L = D
		N = n
		O = 3
		goto a
	}
	cf = dE
	goto X
bZ:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(b4)))
	gX = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b5 = gW
	dA = gY
	b6 = gX
	goto b0
g:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = cd
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cb
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = cc
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 12
	dE = 0
	goto r
b1:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	aU = g5
	goto b2
b3:
	g7 = m.G0
	as = g7 - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 0
	aV = as + 8 | 1
	b7 = as
	goto b4
b5:
	dC = 1
	m.StepsLeft = b - 1
	g9 = Fn7403(m, 18695752, aV, dC)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == dC {
		cb = aV
		cc = b6
		cd = 0
		goto g
	}
	at = g9
	goto b6
b7:
	aW = b6
	goto b8
b9:
	if aW != 0 {
		E = at
		goto ce
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(at&-2)))
	if b8&255 == 14 {
		ca = b8
		goto q
	}
	b9 = b8
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn3907(m, 16846182, 0)
	a = m.M
	b = m.StepsLeft
	dD = 1
	he = m.G1
	if he == dD {
		cb = b9
		cc = aW
		cd = dD
		goto g
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if E == 0 {
		goto s
	}
	if E&2 != 0 {
		goto s
	}
	hh = *(*int32)(unsafe.Add(a, uint32(E)))
	if hh&31 == 20 {
		ca = E
		goto q
	}
s:
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn3907(m, 16846182, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		cb = E
		cc = aW
		cd = 2
		goto g
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.G0 = b7 + 16
	dE = ca
	goto r
Y:
	m.StepsLeft = b
	return cf
aa:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(au)+23)))
	a2 = base.B2i32(hy != 1)
	goto ab
ac:
	if a2 != 0 {
		ch = a2
		goto ah
	}
	hA = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = hA
	goto ad
ae:
	m.StepsLeft = b - 1
	hC = Fn7571(m, Z, aa, a3)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		F = a3
		G = au
		H = Z
		I = aX
		J = aa
		K = aY
		L = a0
		N = a1
		O = 4
		goto a
	}
	cg = hC
	goto af
ag:
	m.StepsLeft = b
	return cg
ai:
	ci = 0
	hG = m.G1
	if hG == 2 {
		goto cl
	}
	a5 = Z
	cj = aa
	dG = ci
	dH = ci
cm:
	hP = m.G1
	if hP == 2 {
		goto cn
	}
	dI = ci
co:
	hW = m.G1
	if hW == 0 {
		goto cp
	}
	ck = dG
	cl = dH
cq:
	hZ = m.G1
	dJ = 0
	if base.B2i32(hZ == dJ)|base.B2i32(dI == dJ) != 0 {
		goto cr
	}
	dK = a5
cs:
	h2 = m.G1
	if h2 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ic = m.G1
	if ic == 1 {
		F = ch
		G = au
		H = Z
		I = aX
		J = aa
		K = aY
		L = a0
		N = a1
		O = 5
		goto a
	}
	dM = dL
	goto aj
cl:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 16
	hK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(a4)))
	hM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = hL
	cj = hM
	dG = hO
	dH = hN
	goto cm
cu:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ck
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 16
	dL = 0
	goto t
cn:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	dI = hV
	goto co
cp:
	hX = *(*int32)(unsafe.Add(a, _consts[8]))
	hY = *(*int32)(unsafe.Add(a, _consts[2]))
	ck = hY
	cl = hX
	goto cq
cr:
	m.StepsLeft = b - 1
	h0 = Fn7417(m, ck, a5, cj, cl)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto cu
	}
	dK = h0
	goto cs
ct:
	dL = dK
	goto t
ak:
	m.StepsLeft = b
	return a7
am:
	dV = 0
	ig = m.G1
	if ig == 2 {
		goto cv
	}
	cv = 4
	dX = dV
cw:
	in = m.G1
	if in == 2 {
		goto cx
	}
	dY = dV
cy:
	iu = m.G1
	if iu == 0 {
		goto cz
	}
	cw = cv
	cx = dX
cA:
	ix = m.G1
	dZ = 0
	if base.B2i32(ix == dZ)|base.B2i32(dY == dZ) != 0 {
		goto cB
	}
cC:
	iz = m.G1
	if iz == 0 {
		goto cD
	}
cE:
	iJ = m.G1
	if iJ == 1 {
		F = dN
		G = dO
		H = dP
		I = dQ
		J = dR
		K = cu
		L = dT
		N = dU
		O = 6
		goto a
	}
	goto an
cv:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 8
	ik = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(dW)))
	im = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	cv = il
	dX = im
	goto cw
cF:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = cw
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = cx
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 8
	goto cE
cx:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	dY = it
	goto cy
cz:
	iv = m.G0
	a8 = iv - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = cv
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cu
	iw = *(*int32)(unsafe.Add(a, _consts[4]))
	cw = iw
	cx = a8
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn3887(m, cw, 16956367, cx)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var be, dw, dx, dy, dz, dA, ae, dB, dC, dD, dE, b, bf, af, cf, dF int32
	var dG, dH, dI, dJ, dK, dL, f, dM, dN, cg, ch, ag, s, u, dO, d int32
	var dP, t, g, ci, cj, ah, ai, ck, dQ, cl, aj, bg, cm, dR, dS, ak int32
	var cn, co, dT, dU, bh, cp, dV, dW, dX, dY, al, cq, cr, dZ, d0, am int32
	var cs, ct, d1, d2, d3, O, bi, cu, d4, d5, bj, cv, d6, d7, d8, d9 int32
	var an, cw, cx, ea, eb, bk, ec, ed, ee, ef, cy, bl, cz, eg, eh, ei int32
	var ao, D, ap, ej, cA, cB, ek, el, em, en, eo, bm, ep, eq, er, aq int32
	var ar, cC, es, et, eu, ev, ew, ex, ey, cD, ez, eA, cE, P, eB, cF int32
	var eC, eD, bn, eE, eF, eG, eH, cG, eI, eJ, cH, bo, eK, eL, eM, eN int32
	var eO, eP, bp, eQ, eR, eS, cI, eT, z, eU, cJ, as, eV, bq, eW, eX int32
	var eY, eZ, e0, br, e1, e2, e3, at, cK, cL, e4, e5, e6, e7, e8, e9 int32
	var fa, au, fb, fc, bs, v, av, fd, cM, fe, ff, E, fg, fh, aw, fi int32
	var fj, ax, ay, fk, cN, fl, fm, Q, F, fn, fo, az, fp, fq, fr, bt int32
	var bu, fs, bv, bw, bx, by, ft, fu, fv, fw, fx, fy, bz, fz, fA, fB int32
	var cO, cP, fC, bA, fD, fE, aA, aB, fF, fG, fH, e, h, i, fI, cQ int32
	var fJ, cR, bB, cS, fK, fL, fM, aC, A, aD, fN, cT, fO, fP, fQ, fR int32
	var fS, bC, fT, fU, fV, aE, aF, cU, fW, fX, fY, fZ, f0, f1, f2, cV int32
	var f3, f4, cW, R, f5, cX, f6, f7, bD, f8, f9, ga, gb, cY, gc, gd int32
	var cZ, bE, ge, gf, gg, gh, gi, gj, bF, gk, gl, gm, c0, gn, B, gp int32
	var c1, aG, gq, bG, gr, gs, gt, gu, gv, bH, gw, gx, gy, aH, c2, c3 int32
	var gz, gA, gB, gC, gD, gE, gF, aI, gG, gH, bI, w, aJ, gI, c4, gJ int32
	var gK, G, gL, gM, aK, gN, gO, aL, aM, gP, c5, gQ, gR, S, H, gS int32
	var gT, aN, gU, gV, gW, bJ, bK, gX, bL, bM, bN, bO, gY, gZ, g0, g1 int32
	var g2, g3, bP, g4, g5, g6, c6, g7, bQ, g8, g9, aO, ha, hb, hc, j int32
	var k, l, hd, he, c7, bR, c8, hf, hg, hh, aP, I, aQ, hi, c9, hj int32
	var hk, hl, hm, hn, bS, ho, hp, hq, aR, aS, da, hr, hs, ht, hu, hv int32
	var hw, hx, db, hy, hz, dc, T, hA, dd, hB, hC, bT, hD, hE, hF, hG int32
	var de, hH, hI, df, bU, hJ, hK, hL, hM, hN, hO, bV, hP, hQ, hR, dg int32
	var hS, C, hT, dh, aT, hU, bW, hV, hW, hX, hY, hZ, bX, h0, h1, h2 int32
	var aU, di, dj, h3, h4, h5, h6, h7, h8, h9, aV, ia, ib, bY, x, aW int32
	var ic, dk, id, ie, J, ig, ih, aX, ii, ij, aY, aZ, ik, dl, il, im int32
	var U, K, in, io, a0, ip, iq, ir, bZ, b0, is, b1, b2, b3, b4, it int32
	var iu, iv, iw, ix, iy, b5, iz, iA, iB, dm, iC, b6, iD, iE, a1, a2 int32
	var iF, iG, iH, a3, a4, a5, iI, iJ, dn, b7, do, iK, iL, iM, b8, b9 int32
	var ca, iN, cb, iO, iP, iQ, iR, iS, V, iT, iU, iV, iW, iX, n, W int32
	var X, dp, L, iY, iZ, i0, i1, i2, i3, i4, Y, i5, Z, i6, i7, cc int32
	var cd, i8, dq, i9, ja, N, jb, dr, jc, y, aa, jd, je, jf, ds, jg int32
	var jh, dt, ji, ce, jj, jk, a6, jl, jm, jn, du, dv, jo, ab, a7, a8 int32
	var jp, jq, jr, a9, ba, bb, bc, js, jt, ju, jv, jw, jx, ac, jy, jz int32
	var jA, jB, ad, jC, o, p, q, r, jD, jE, jF, jG, jH, jI, bd, jJ int32
	var jK, jL int32
	_ = je
	be = 0
	dw = m.G1
	if dw == 2 {
		goto y
	}
	b = l0
	bf = l1
	af = l2
	cf = be
z:
	dF = m.G1
	if dF == 2 {
		goto A
	}
	f = be
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	ag = bf
	s = cf
	u = be
D:
	dO = m.G1
	if dO == 0 {
		goto E
	}
	ao = b
	D = ag
	ap = af
F:
	ej = m.G1
	cA = 0
	if base.B2i32(ej == cA)|base.B2i32(f == cA) != 0 {
		goto G
	}
	z = ao
H:
	eU = m.G1
	if eU == 0 {
		goto I
	}
	as = ap
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	bA = z
L:
	fD = m.G1
	if fD == 0 {
		goto M
	}
	aA = bA
	aB = D
N:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
P:
	fH = m.G1
	if fH == 0 {
		goto Q
	}
	e = aA
	h = aB
	i = as
c:
	fI = m.G1
	if fI == 0 {
		goto R
	}
	aC = e
	A = h
	aD = i
S:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	B = aC
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aG = aD
W:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	bQ = B
Y:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	aO = bQ
aa:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	hc = m.G1
	if hc == 0 {
		goto ad
	}
	j = aO
	k = A
	l = aG
d:
	hd = m.G1
	if hd == 0 {
		goto ae
	}
	aP = j
	I = k
	aQ = l
af:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	C = aP
ah:
	hT = m.G1
	if hT == 0 {
		goto ai
	}
	aT = aQ
aj:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	b6 = C
al:
	iD = m.G1
	if iD == 0 {
		goto am
	}
	a1 = b6
	a2 = I
an:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	iH = m.G1
	if iH == 0 {
		goto aq
	}
	a3 = a1
	a4 = a2
	a5 = aT
h:
	iI = m.G1
	if iI == 0 {
		goto ar
	}
	b8 = a3
	b9 = a4
	ca = a5
as:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	ad = b9
e:
	jC = m.G1
	if jC == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	b = dB
	bf = dC
	af = dD
	cf = dE
	goto z
a:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = r
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = o
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = s
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 16
	m.StepsLeft = c
	return 0
A:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	f = dL
	goto B
C:
	dN = m.G0
	cg = dN - 48
	m.G0 = cg
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+12)))
	ag = base.B2i32(ch == 0)
	s = cg
	u = ch
	goto D
E:
	if ag != 0 {
		e = b
		h = ag
		i = af
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(af)+12)))
	dP = base.B2i32(d == 0)
	if d == 0 {
		e = b
		h = dP
		i = d
		goto c
	}
	t = base.I32_extend16_s(u)
	g = base.I32_extend16_s(d)
	if base.B2i32(u != 65533)&base.B2i32(u != 3) == 0 {
		goto aw
	}
	if d != 65533 {
		goto ax
	}
	O = d
ay:
	switch l3 - 2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	cu = base.B2i32(g <= bi)
	if cu == bi {
		goto aC
	}
	d5 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d5)
b:
	ef = m.G0
	cy = 16
	bl = ef - cy
	m.G0 = bl
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cz
	eg = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	m.G0 = bl + cy
	ei = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = eh
	D = 0
	ap = ei
	goto F
aD:
	ee = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ee)
	goto b
aw:
	if base.B2i32(d != 65533)&base.B2i32(d != 3) == 0 {
		goto aE
	}
	switch l3 - 3 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	cp = base.B2i32(t <= bh)
	if cp == bh {
		goto aH
	}
	dW = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dW)
	goto b
aE:
	ci = 1
	cj = l3 - ci
	switch cj - ci {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		e = b
		h = cj
		i = d
		goto c
	default:
	}
	ah = 0
	ai = base.B2i32(t <= ah)
	ck = base.B2i32(ai == base.B2i32(ah < g))
	if ai == base.B2i32(ah < g) {
		e = b
		h = ai
		i = ck
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if t <= ah {
		goto aD
	}
	dQ = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dQ)
	j = b
	k = ai
	l = ck
	goto d
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	cn = base.B2i32(ak < g)
	co = base.B2i32(cn == base.B2i32(t <= ak))
	if co == ak {
		goto aK
	}
	dU = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dU)
	goto b
aI:
	cl = 0
	aj = base.B2i32(t <= cl)
	bg = aj ^ base.B2i32(cl < g)
	if bg != 0 {
		e = b
		h = aj
		i = bg
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	if aj != cm {
		dS = 65533
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dS)
		goto b
	}
	dR = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dR)
	j = b
	k = aj
	l = bg
	goto d
aK:
	dT = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dT)
	j = b
	k = co
	l = cn
	goto d
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	cs = base.B2i32(am < g)
	ct = base.B2i32(cs == base.B2i32(t <= am))
	if ct == am {
		goto aL
	}
	d2 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d2)
	goto b
aF:
	dX = base.B2i32(d == 1)
	if d == 1 {
		e = b
		h = dX
		i = d
		goto c
	}
	dY = base.B2i32(d == 65535)
	if d == 65535 {
		e = b
		h = dY
		i = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	cq = base.B2i32(al < g)
	cr = base.B2i32(cq == base.B2i32(t <= al))
	if cr == al {
		goto aM
	}
	d0 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d0)
	goto b
aH:
	dV = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dV)
	j = b
	k = cp
	l = d
	goto d
aM:
	dZ = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dZ)
	j = b
	k = cr
	l = cq
	goto d
aL:
	d1 = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d1)
	j = b
	k = ct
	l = cs
	goto d
ax:
	d3 = base.B2i32(d != 3)
	if d != 3 {
		ad = 1
		goto e
	}
	O = d3
	goto ay
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	if base.B2i32(t <= bk) != base.B2i32(bk < g) {
		goto aN
	}
	ed = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ed)
	goto b
aA:
	d8 = base.B2i32(u == 1)
	if u == 1 {
		e = b
		h = d8
		i = O
		goto c
	}
	d9 = base.B2i32(u == 65535)
	if u == 65535 {
		e = b
		h = d9
		i = O
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	cw = base.B2i32(an < g)
	cx = base.B2i32(cw == base.B2i32(t <= an))
	if cx == an {
		goto aO
	}
	eb = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(eb)
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	cv = base.B2i32(bj < g)
	if cv == bj {
		goto aP
	}
	d7 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d7)
	goto b
aC:
	d4 = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d4)
	j = b
	k = cu
	l = O
	goto d
aP:
	d6 = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d6)
	j = b
	k = cv
	l = O
	goto d
aO:
	ea = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ea)
	j = b
	k = cx
	l = cw
	goto d
aN:
	ec = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ec)
	goto b
G:
	cB = 0
	ek = m.G1
	if ek == 2 {
		goto aQ
	}
	aq = ao
	ar = ap
	cC = cB
aR:
	es = m.G1
	if es == 2 {
		goto aS
	}
	cD = cB
aT:
	ez = m.G1
	if ez == 0 {
		goto aU
	}
	P = cC
aV:
	eB = m.G1
	cF = 0
	if base.B2i32(eB == cF)|base.B2i32(cD == cF) != 0 {
		goto aW
	}
	bn = aq
aX:
	eE = m.G1
	if eE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eT = m.G1
	if eT == 1 {
		o = ao
		p = D
		q = ap
		r = 0
		goto a
	}
	z = cI
	goto H
aQ:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bm)))
	eq = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aq = ep
	ar = eq
	cC = er
	goto aR
aZ:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aq
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = P
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	cI = 0
	goto m
aS:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cD = ey
	goto aT
aU:
	eA = m.G0
	cE = eA - 16
	m.G0 = cE
	P = cE
	goto aV
aW:
	m.StepsLeft = c - 1
	eC = Fn3915(m, aq, 18080544)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aZ
	}
	bn = eC
	goto aX
aY:
	if ar == 3249 {
		goto a0
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	cG = *(*int32)(unsafe.Add(a, uint32(eH+48)))
	if cG == 0 {
		bo = 2
		goto n
	}
	m.StepsLeft = c - 1
	eI = Fn7864(m, cG, ar, P+12)
	a = m.M
	c = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if eI != 0 {
		goto a1
	}
	cH = 2
a2:
	bo = cH
n:
	m.G0 = P + 16
	cI = bo
	goto m
a0:
	eF = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+52)))
	bo = eG
	goto n
a1:
	cH = eJ
	goto a2
I:
	cJ = base.B2i32(z == 2)
	if z == 2 {
		a3 = z
		a4 = D
		a5 = cJ
		goto h
	}
	as = cJ
	goto J
K:
	bq = 0
	eW = m.G1
	if eW == 2 {
		goto a3
	}
	at = z
	cK = bq
	cL = bq
a4:
	e4 = m.G1
	if e4 == 2 {
		goto a5
	}
	au = bq
a6:
	fb = m.G1
	if fb == 0 {
		goto a7
	}
	v = cK
	av = cL
a8:
	fd = m.G1
	cM = 0
	if base.B2i32(fd == cM)|base.B2i32(au == cM) != 0 {
		goto a9
	}
	E = at
ba:
	fg = m.G1
	if fg == 0 {
		goto bb
	}
	aw = av
bc:
	fi = m.G1
	if fi == 0 {
		goto bd
	}
	ax = E
	ay = v
be:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(au == 1) != 0 {
		goto bf
	}
bg:
	fm = m.G1
	if fm == 0 {
		goto bh
	}
	Q = ax
	F = ay
bi:
	fn = m.G1
	if fn == 0 {
		goto bj
	}
	az = Q
bk:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(au == 2) != 0 {
		goto bl
	}
bm:
	fr = m.G1
	if fr == 0 {
		goto bn
	}
	bt = az
	bu = F
o:
	fs = m.G1
	if fs == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cP = 1
	fC = m.G1
	if fC == cP {
		o = z
		p = D
		q = as
		r = cP
		goto a
	}
	bA = cO
	goto L
a3:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(br)))
	e2 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	at = e1
	cK = e3
	cL = e2
	goto a4
i:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = by
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 12
	cO = 0
	goto p
a5:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	au = fa
	goto a6
a7:
	fc = m.G0
	bs = fc - 32
	m.G0 = bs
	v = bs
	av = bs + 28
	goto a8
a9:
	m.StepsLeft = c - 1
	fe = Fn5817(m, at, av)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bv = at
		bw = v
		bx = av
		by = 0
		goto i
	}
	E = fe
	goto ba
bb:
	fh = *(*int32)(unsafe.Add(a, uint32(v)+28))
	aw = base.B2i32(fh == 0)
	goto bc
bd:
	if aw != 0 {
		Q = E
		F = v
		goto bi
	}
	if 4294934527 < uint32(E) {
		bt = E
		bu = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = E
	fj = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = fj
	ay = v + 16
	goto be
bf:
	m.StepsLeft = c - 1
	Fn3887(m, ax, 16973818, ay)
	a = m.M
	c = m.StepsLeft
	cN = 1
	fl = m.G1
	if fl == cN {
		bv = ax
		bw = ay
		bx = aw
		by = cN
		goto i
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if uint32(Q) < 65536 {
		bt = Q
		bu = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q
	fo = *(*int32)(unsafe.Add(a, _consts[10]))
	az = fo
	goto bk
bl:
	m.StepsLeft = c - 1
	Fn3887(m, az, 16973871, F)
	a = m.M
	c = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bv = az
		bw = F
		bx = aw
		by = 2
		goto i
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.G0 = bu + 32
	cO = bt & 65535
	goto p
M:
	if bA&1 == 0 {
		ad = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = 16973539
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = fE
	aB = s + 32
	goto N
O:
	m.StepsLeft = c - 1
	Fn3887(m, aA, 16819180, aB)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		o = aA
		p = aB
		q = as
		r = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cQ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cQ)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cQ
	fJ = m.G0
	cR = 16
	bB = fJ - cR
	m.G0 = bB
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cS
	fK = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+8)))
	m.G0 = bB + cR
	fM = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = fL
	A = 0
	aD = fM
	goto S
T:
	cT = 0
	fO = m.G1
	if fO == 2 {
		goto bp
	}
	aE = aC
	aF = aD
	cU = cT
bq:
	fW = m.G1
	if fW == 2 {
		goto br
	}
	cV = cT
bs:
	f3 = m.G1
	if f3 == 0 {
		goto bt
	}
	R = cU
bu:
	f5 = m.G1
	cX = 0
	if base.B2i32(f5 == cX)|base.B2i32(cV == cX) != 0 {
		goto bv
	}
	bD = aE
bw:
	f8 = m.G1
	if f8 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gn = m.G1
	if gn == 1 {
		o = aC
		p = A
		q = aD
		r = 3
		goto a
	}
	B = c0
	goto U
bp:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(bC)))
	fU = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aE = fT
	aF = fU
	cU = fV
	goto bq
by:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aE
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = R
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	c0 = 0
	goto q
br:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cV = f2
	goto bs
bt:
	f4 = m.G0
	cW = f4 - 16
	m.G0 = cW
	R = cW
	goto bu
bv:
	m.StepsLeft = c - 1
	f6 = Fn3915(m, aE, 18080544)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto by
	}
	bD = f6
	goto bw
bx:
	if aF == 3249 {
		goto bz
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bD+24)))
	cY = *(*int32)(unsafe.Add(a, uint32(gb+48)))
	if cY == 0 {
		bE = 2
		goto r
	}
	m.StepsLeft = c - 1
	gc = Fn7864(m, cY, aF, R+12)
	a = m.M
	c = m.StepsLeft
	gd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if gc != 0 {
		goto bA
	}
	cZ = 2
bB:
	bE = cZ
r:
	m.G0 = R + 16
	c0 = bE
	goto q
bz:
	f9 = *(*int32)(unsafe.Add(a, uint32(bD+24)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+52)))
	bE = ga
	goto r
bA:
	cZ = gd
	goto bB
V:
	c1 = base.B2i32(B == 2)
	if B == 2 {
		a3 = B
		a4 = A
		a5 = c1
		goto h
	}
	aG = c1
	goto W
X:
	bG = 0
	gr = m.G1
	if gr == 2 {
		goto bC
	}
	aH = B
	c2 = bG
	c3 = bG
bD:
	gz = m.G1
	if gz == 2 {
		goto bE
	}
	aI = bG
bF:
	gG = m.G1
	if gG == 0 {
		goto bG
	}
	w = c2
	aJ = c3
bH:
	gI = m.G1
	c4 = 0
	if base.B2i32(gI == c4)|base.B2i32(aI == c4) != 0 {
		goto bI
	}
	G = aH
bJ:
	gL = m.G1
	if gL == 0 {
		goto bK
	}
	aK = aJ
bL:
	gN = m.G1
	if gN == 0 {
		goto bM
	}
	aL = G
	aM = w
bN:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(aI == 1) != 0 {
		goto bO
	}
bP:
	gR = m.G1
	if gR == 0 {
		goto bQ
	}
	S = aL
	H = aM
bR:
	gS = m.G1
	if gS == 0 {
		goto bS
	}
	aN = S
bT:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(aI == 2) != 0 {
		goto bU
	}
bV:
	gW = m.G1
	if gW == 0 {
		goto bW
	}
	bJ = aN
	bK = H
s:
	gX = m.G1
	if gX == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g7 = m.G1
	if g7 == 1 {
		o = B
		p = A
		q = aG
		r = 4
		goto a
	}
	bQ = c6
	goto Y
bC:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bH)))
	gx = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = gw
	c2 = gy
	c3 = gx
	goto bD
j:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bO
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bL
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bN
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	c6 = 0
	goto t
bE:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	aI = gF
	goto bF
bG:
	gH = m.G0
	bI = gH - 32
	m.G0 = bI
	w = bI
	aJ = bI + 28
	goto bH
bI:
	m.StepsLeft = c - 1
	gJ = Fn5817(m, aH, aJ)
	a = m.M
	c = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		bL = aH
		bM = w
		bN = aJ
		bO = 0
		goto j
	}
	G = gJ
	goto bJ
bK:
	gM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	aK = base.B2i32(gM == 0)
	goto bL
bM:
	if aK != 0 {
		S = G
		H = w
		goto bR
	}
	if 4294934527 < uint32(G) {
		bJ = G
		bK = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = G
	gO = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = gO
	aM = w + 16
	goto bN
bO:
	m.StepsLeft = c - 1
	Fn3887(m, aL, 16973818, aM)
	a = m.M
	c = m.StepsLeft
	c5 = 1
	gQ = m.G1
	if gQ == c5 {
		bL = aL
		bM = aM
		bN = aK
		bO = c5
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if uint32(S) < 65536 {
		bJ = S
		bK = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S
	gT = *(*int32)(unsafe.Add(a, _consts[10]))
	aN = gT
	goto bT
bU:
	m.StepsLeft = c - 1
	Fn3887(m, aN, 16973871, H)
	a = m.M
	c = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		bL = aN
		bM = H
		bN = aK
		bO = 2
		goto j
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.G0 = bK + 32
	c6 = bJ & 65535
	goto t
Z:
	if bQ&2 == 0 {
		ad = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 16975737
	g9 = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = g9
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn3887(m, aO, 16819180, s)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		o = aO
		p = A
		q = aG
		r = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	he = m.G0
	c7 = 16
	bR = he - c7
	m.G0 = bR
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = c8
	hf = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf+8)))
	m.G0 = bR + c7
	hh = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = hg
	I = 0
	aQ = hh
	goto af
ag:
	c9 = 0
	hj = m.G1
	if hj == 2 {
		goto bY
	}
	aR = aP
	aS = aQ
	da = c9
bZ:
	hr = m.G1
	if hr == 2 {
		goto b0
	}
	db = c9
b1:
	hy = m.G1
	if hy == 0 {
		goto b2
	}
	T = da
b3:
	hA = m.G1
	dd = 0
	if base.B2i32(hA == dd)|base.B2i32(db == dd) != 0 {
		goto b4
	}
	bT = aR
b5:
	hD = m.G1
	if hD == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hS = m.G1
	if hS == 1 {
		o = aP
		p = I
		q = aQ
		r = 6
		goto a
	}
	C = dg
	goto ah
bY:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 12
	hn = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bS)))
	hp = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	aR = ho
	aS = hp
	da = hq
	goto bZ
b7:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aR
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = T
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 12
	dg = 0
	goto u
b0:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	db = hx
	goto b1
b2:
	hz = m.G0
	dc = hz - 16
	m.G0 = dc
	T = dc
	goto b3
b4:
	m.StepsLeft = c - 1
	hB = Fn3915(m, aR, 18080544)
	a = m.M
	c = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto b7
	}
	bT = hB
	goto b5
b6:
	if aS == 3249 {
		goto b8
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	de = *(*int32)(unsafe.Add(a, uint32(hG+48)))
	if de == 0 {
		bU = 2
		goto v
	}
	m.StepsLeft = c - 1
	hH = Fn7864(m, de, aS, T+12)
	a = m.M
	c = m.StepsLeft
	hI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if hH != 0 {
		goto b9
	}
	df = 2
ca:
	bU = df
v:
	m.G0 = T + 16
	dg = bU
	goto u
b8:
	hE = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+52)))
	bU = hF
	goto v
b9:
	df = hI
	goto ca
ai:
	dh = base.B2i32(C == 2)
	if C == 2 {
		a3 = C
		a4 = I
		a5 = dh
		goto h
	}
	aT = dh
	goto aj
ak:
	bW = 0
	hV = m.G1
	if hV == 2 {
		goto cb
	}
	aU = C
	di = bW
	dj = bW
cc:
	h3 = m.G1
	if h3 == 2 {
		goto cd
	}
	aV = bW
ce:
	ia = m.G1
	if ia == 0 {
		goto cf
	}
	x = di
	aW = dj
cg:
	ic = m.G1
	dk = 0
	if base.B2i32(ic == dk)|base.B2i32(aV == dk) != 0 {
		goto ch
	}
	J = aU
ci:
	ig = m.G1
	if ig == 0 {
		goto cj
	}
	aX = aW
ck:
	ii = m.G1
	if ii == 0 {
		goto cl
	}
	aY = J
	aZ = x
cm:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(aV == 1) != 0 {
		goto cn
	}
co:
	im = m.G1
	if im == 0 {
		goto cp
	}
	U = aY
	K = aZ
cq:
	in = m.G1
	if in == 0 {
		goto cr
	}
	a0 = U
cs:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aV == 2) != 0 {
		goto ct
	}
cu:
	ir = m.G1
	if ir == 0 {
		goto cv
	}
	bZ = a0
	b0 = K
w:
	is = m.G1
	if is == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iC = m.G1
	if iC == 1 {
		o = C
		p = I
		q = aT
		r = 7
		goto a
	}
	b6 = dm
	goto al
cb:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 12
	hZ = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aU = h0
	di = h2
	dj = h1
	goto cc
k:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = b4
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b3
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	dm = 0
	goto x
cd:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	aV = h9
	goto ce
cf:
	ib = m.G0
	bY = ib - 32
	m.G0 = bY
	x = bY
	aW = bY + 28
	goto cg
ch:
	m.StepsLeft = c - 1
	id = Fn5817(m, aU, aW)
	a = m.M
	c = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		b1 = aU
		b2 = x
		b3 = aW
		b4 = 0
		goto k
	}
	J = id
	goto ci
cj:
	ih = *(*int32)(unsafe.Add(a, uint32(x)+28))
	aX = base.B2i32(ih == 0)
	goto ck
cl:
	if aX != 0 {
		U = J
		K = x
		goto cq
	}
	if 4294934527 < uint32(J) {
		bZ = J
		b0 = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = J
	ij = *(*int32)(unsafe.Add(a, _consts[10]))
	aY = ij
	aZ = x + 16
	goto cm
cn:
	m.StepsLeft = c - 1
	Fn3887(m, aY, 16973818, aZ)
	a = m.M
	c = m.StepsLeft
	dl = 1
	il = m.G1
	if il == dl {
		b1 = aY
		b2 = aZ
		b3 = aX
		b4 = dl
		goto k
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if uint32(U) < 65536 {
		bZ = U
		b0 = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U
	io = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = io
	goto cs
ct:
	m.StepsLeft = c - 1
	Fn3887(m, a0, 16973871, K)
	a = m.M
	c = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		b1 = a0
		b2 = K
		b3 = aX
		b4 = 2
		goto k
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.G0 = b0 + 32
	dm = bZ & 65535
	goto x
am:
	if b6&1 == 0 {
		ad = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 16973609
	iE = *(*int32)(unsafe.Add(a, _consts[11]))
	a1 = iE
	a2 = s + 16
	goto an
ao:
	m.StepsLeft = c - 1
	Fn3887(m, a1, 16819180, a2)
	a = m.M
	c = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		o = a1
		p = a2
		q = aT
		r = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	iJ = m.G0
	dn = 16
	b7 = iJ - dn
	m.G0 = b7
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = do
	iK = *(*int32)(unsafe.Add(a, uint32(do+28)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+8)))
	m.G0 = b7 + dn
	iM = *(*int32)(unsafe.Add(a, _consts[9]))
	b8 = iL
	b9 = 0
	ca = iM
	goto as
at:
	cb = 0
	iO = m.G1
	if iO == 2 {
		goto cx
	}
	n = b8
	W = ca
	X = 1
	dp = cb
	L = cb
cy:
	iY = m.G1
	if iY == 2 {
		goto cz
	}
	Y = cb
cA:
	i5 = m.G1
	if i5 != 0 {
		goto cB
	}
	Z = base.B2i32(n == 0)
cC:
	i6 = m.G1
	if i6 == 0 {
		goto cD
	}
	cd = Z
cE:
	i8 = m.G1
	dq = 0
	if base.B2i32(i8 == dq)|base.B2i32(Y == dq) != 0 {
		goto cF
	}
	N = cd
cG:
	jb = m.G1
	if jb == 0 {
		goto cH
	}
	y = n
	aa = L
cI:
	jd = m.G1
	if jd|aa == 0 {
		goto cJ
	}
	jf = m.G1
	if y != 0 {
		goto cK
	}
	ds = 1
cL:
	if ds != 0 {
		goto cM
	}
	a6 = y
cN:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(Y == 2) != 0 {
		goto cO
	}
	du = a6
cP:
	dv = du
cQ:
	jo = m.G1
	if jo == 0 {
		goto f
	}
	ab = dv
	a7 = N
	a8 = aa
l:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(Y == 3) != 0 {
		goto cR
	}
cS:
	jr = m.G1
	if jr == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jB = m.G1
	if jB == 1 {
		o = b8
		p = b9
		q = ca
		r = 9
		goto a
	}
	goto au
cx:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 20
	iS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(V)))
	iU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(V)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	n = iT
	W = iX
	X = iU
	dp = iV
	L = iW
	goto cy
g:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = bc
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bb
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 20
	goto f
cz:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	Y = i4
	goto cA
cB:
	Z = dp
	goto cC
cD:
	if Z != 0 {
		ab = n
		a7 = Z
		a8 = L
		goto l
	}
	if n&3 != 0 {
		ab = n
		a7 = Z
		a8 = L
		goto l
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cc = i7 & 8
	if cc != 0 {
		ab = n
		a7 = cc
		a8 = L
		goto l
	}
	cd = cc
	goto cE
cF:
	m.StepsLeft = c - 1
	i9 = Fn3915(m, n, 18080544)
	a = m.M
	c = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		a9 = n
		ba = cd
		bb = L
		bc = 0
		goto g
	}
	N = i9
	goto cG
cH:
	dr = *(*int32)(unsafe.Add(a, uint32(N+24)))
	if W != 3249 {
		jc = *(*int32)(unsafe.Add(a, uint32(dr+48)))
		y = jc
		aa = base.B2i32(X != 2)
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dr+52))) = X
	goto f
cJ:
	if y == 0 {
		dv = y
		goto cQ
	}
	m.StepsLeft = c - 1
	je = Fn7867(m, y, W)
	a = m.M
	c = m.StepsLeft
	goto f
cK:
	ds = jf
	goto cL
cM:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(Y == 1) != 0 {
		goto cU
	}
	ce = y
cV:
	jj = m.G1
	if jj == 0 {
		goto cW
	}
cX:
	a6 = ce
	goto cN
cU:
	m.StepsLeft = c - 1
	jh = Fn7859(m, 0)
	a = m.M
	c = m.StepsLeft
	dt = 1
	ji = m.G1
	if ji == dt {
		a9 = y
		ba = N
		bb = aa
		bc = dt
		goto g
	}
	ce = jh
	goto cV
cW:
	jk = *(*int32)(unsafe.Add(a, uint32(N+24)))
	*(*int32)(unsafe.Add(a, uint32(jk+48))) = ce
	goto cX
cO:
	m.StepsLeft = c - 1
	jm = Fn7865(m, a6, W, X)
	a = m.M
	c = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		a9 = a6
		ba = N
		bb = aa
		bc = 2
		goto g
	}
	du = jm
	goto cP
cR:
	m.StepsLeft = c - 1
	Fn3996(m, ab)
	a = m.M
	c = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		a9 = ab
		ba = a7
		bb = a8
		bc = 3
		goto g
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = s + 48
	m.StepsLeft = c
	return ad
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, b, B int32
	var o, Y, C, D, Z, bI, bJ, bK, bL, bM, bN, bO, l, bP, E, bQ int32
	var ax, ay, az, F, G, aa, bR, aA, bS, aB, bT, bU, ab, bV, bW, aC int32
	var H, bX, aD, aE, bY, bZ, aF, aG, aH, ac, ad, ae, b0, af, b1, g int32
	var d, aI, aJ, aK, p, b2, ag, q, r, ah, b3, aL, aM, b4, I, ai int32
	var b5, aN, b6, b7, aO, b8, aj, b9, ca, aP, e, cb, J, aQ, cc, aR int32
	var aS, aT, cd, aU, ce, cf, aV, ak, cg, aW, ch, aX, ci, K, L, al int32
	var aY, aZ, a0, a1, cj, am, h, an, ck, a2, a3, a4, a5, cl, N, O int32
	var a6, a7, i, a8, a9, n, ba, cm, cn, bb, co, P, j, Q, cp, bc int32
	var cq, cr, cs, ao, ct, cu, bd, R, cv, be, cw, cx, cy, bf, S, T int32
	var cz, bg, cA, cB, cC, ap, cD, cE, bh, U, cF, bi, bj, cG, cH, cI int32
	var bk, V, W, cJ, bl, cK, cL, cM, aq, cN, cO, bm, ar, cP, bn, bo int32
	var bp, X, as, cQ, bq, br, at, bs, bt, bu, bv, s, au, av, aw, cR int32
	var cS, cT, t, u, v, w, x, y, z, cU, cV, cW, cX, cY, cZ, k int32
	var c0, c1, c2 int32
	A = 0
	bw = m.G1
	if bw == 2 {
		goto h
	}
	b = l0
	B = l1
	o = l2
	Y = l3
	C = A
	D = A
	Z = A
i:
	bI = m.G1
	if bI == 2 {
		goto j
	}
	l = A
k:
	bP = m.G1
	if bP != 0 {
		goto l
	}
	E = base.B2i32(Y == 0)
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	F = E
	G = C
	aa = D
o:
	bR = m.G1
	if G != 0 {
		goto p
	}
	aA = 1
q:
	if aA != 0 {
		goto r
	}
	H = F
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	aG = H
	aH = G
u:
	ac = aG
	ad = aH
	ae = aa
d:
	b0 = m.G1
	if b0 != 0 {
		goto v
	}
	af = base.B2i32(o == 0)
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	g = Z
y:
	d = B
	aI = o
	aJ = af
	aK = ad
	p = ae
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	q = aI
	r = aJ
	ah = aK
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	I = r
	ai = ah
D:
	b5 = m.G1
	if I != 0 {
		goto E
	}
	aN = 1
F:
	if aN != 0 {
		goto G
	}
	e = q
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	am = e
	h = I
	an = ai
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
	a6 = am
	a7 = an
L:
	i = d
	a8 = a6
	a9 = h
	n = a7
	ba = p
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = m.G1
	if cm == 0 {
		goto N
	}
	P = a8
	j = a9
	Q = ba
O:
	cp = m.G1
	if Q != 0 {
		goto P
	}
	bc = 1
Q:
	if bc != 0 {
		goto R
	}
	R = P
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	S = R
	T = Q
U:
	cz = m.G1
	if T != 0 {
		goto V
	}
	bg = 1
W:
	if bg != 0 {
		goto X
	}
	U = S
Y:
	cF = m.G1
	if cF == 0 {
		goto Z
	}
	V = U
	W = T
aa:
	cJ = m.G1
	if W != 0 {
		goto ab
	}
	bl = 1
ac:
	if bl != 0 {
		goto ad
	}
	ar = V
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	bs = i
	bt = j
	bu = n
	bv = W
ag:
	s = bs
	au = bt
	av = bu
	aw = bv
e:
	cR = m.G1
	if cR == 0 {
		goto ah
	}
f:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bB
	B = bH
	o = bC
	Y = bD
	C = bE
	D = bF
	Z = bG
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 28
	m.StepsLeft = c
	return 0
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto k
l:
	E = Y
	goto m
n:
	if E != 0 {
		ac = E
		ad = C
		ae = D
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ax != 0 {
		ac = ax
		ad = C
		ae = D
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = az
	G = base.B2i32(uint32(az+5) < uint32(ay))
	aa = ay
	goto o
p:
	aA = bR
	goto q
r:
	bS = m.G1
	aB = 0
	if base.B2i32(bS == aB)|base.B2i32(l == aB) != 0 {
		goto aj
	}
	ab = F
ak:
	bV = m.G1
	if bV != 0 {
		goto al
	}
	if ab == 0 {
		goto am
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = bW
an:
	H = aC
	goto s
aj:
	m.StepsLeft = c - 1
	bT = Fn1146(m, b)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		t = B
		u = o
		v = F
		w = G
		x = aa
		y = Z
		z = 0
		goto a
	}
	ab = bT
	goto ak
al:
	aC = ab
	goto an
am:
	m.StepsLeft = c
	return 0
t:
	aD = 1
	aE = H + aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	bY = 32
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aF = bZ + aD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = aF
	aH = aE
	goto u
v:
	af = ac
	goto w
x:
	if af != 0 {
		goto f
	}
	g = B + o
	goto y
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = base.I32_extend8_s(ag)
	r = ag
	ah = base.B2i32(uint32((ag-48)&255) < 10)
	goto B
C:
	if ah != 0 {
		goto g
	}
	if uint32((r&223-65)&255) < 26 {
		goto g
	}
	aL = r - 36
	switch aL {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 22, 23, 25, 27, 28, 55, 57, 59, 90:
	default:
		am = q
		h = r
		an = aL
		goto J
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = base.B2i32(uint32(b4+5) < uint32(aM))
	ai = aM
	goto D
E:
	aN = b5
	goto F
G:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 1) != 0 {
		goto ao
	}
	aj = q
ap:
	b9 = m.G1
	if b9 != 0 {
		goto aq
	}
	if aj == 0 {
		goto ar
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = ca
as:
	e = aP
	goto H
ao:
	m.StepsLeft = c - 1
	b7 = Fn1146(m, b)
	a = m.M
	c = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		t = d
		u = q
		v = I
		w = ai
		x = p
		y = g
		z = aO
		goto a
	}
	aj = b7
	goto ap
aq:
	aP = aj
	goto as
ar:
	m.StepsLeft = c
	return 0
I:
	if 0 <= base.I32_extend8_s(e) {
		K = e
		L = d + 1
		goto b
	}
	J = e & 255
	if J&224 == 192 {
		goto at
	}
	aR = base.B2i32(J&240 != 224)
	if aR == 0 {
		goto au
	}
	cf = base.B2i32(J&248 != 240)
	if J&248 != 240 {
		aZ = d
		a0 = cf
		a1 = aR
		goto av
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + ak
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(e)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + ak
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + ak
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	K = ci
	L = d + 4
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(K)
	aZ = L
	a0 = al
	a1 = aY
av:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cj + 1
	s = aZ
	au = a0
	av = a1
	aw = p
	goto e
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(e)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	K = cc
	L = d + 2
	goto b
au:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + aT
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aT
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	K = ce
	L = d + 3
	goto b
K:
	a2 = 0
	a3 = base.B2i32(am < a2)
	if a3 == a2 {
		N = a3
		O = 1
		goto c
	}
	a4 = base.B2i32(h&224 != 192)
	if a4 == 0 {
		N = a4
		O = 2
		goto c
	}
	a5 = base.B2i32(h&240 != 224)
	if a5 == 0 {
		N = a5
		O = 3
		goto c
	}
	cl = base.B2i32(h&248 != 240)
	if h&248 != 240 {
		s = d
		au = h
		av = an
		aw = p
		goto e
	}
	N = cl
	O = 4
c:
	a6 = N
	a7 = O
	goto L
N:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	P = bb
	j = co
	Q = base.B2i32(uint32(bb+5) < uint32(cn))
	goto O
P:
	bc = cp
	goto Q
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto aw
	}
	ao = P
ax:
	ct = m.G1
	if ct != 0 {
		goto ay
	}
	if ao == 0 {
		goto az
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = cu
aA:
	R = bd
	goto S
aw:
	m.StepsLeft = c - 1
	cr = Fn1146(m, b)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = i
		u = P
		v = j
		w = n
		x = Q
		y = g
		z = 2
		goto a
	}
	ao = cr
	goto ax
ay:
	bd = ao
	goto aA
az:
	m.StepsLeft = c
	return 0
T:
	be = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + be
	cw = 37
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx + be
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = bf
	T = base.B2i32(uint32(bf+5) < uint32(cy))
	goto U
V:
	bg = cz
	goto W
X:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 3) != 0 {
		goto aB
	}
	ap = S
aC:
	cD = m.G1
	if cD != 0 {
		goto aD
	}
	if ap == 0 {
		goto aE
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = cE
aF:
	U = bh
	goto Y
aB:
	m.StepsLeft = c - 1
	cB = Fn1146(m, b)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		t = i
		u = S
		v = j
		w = n
		x = T
		y = g
		z = 3
		goto a
	}
	ap = cB
	goto aC
aD:
	bh = ap
	goto aF
aE:
	m.StepsLeft = c
	return 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 1
	bi = j & 255
	if uint32(bi) < 160 {
		goto aG
	}
	bj = 55
aH:
	cG = bj + int32(uint32(bi)>>4)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = bk
	W = base.B2i32(uint32(bk+5) < uint32(cI))
	goto aa
aG:
	bj = 48
	goto aH
ab:
	bl = cJ
	goto ac
ad:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 4) != 0 {
		goto aI
	}
	aq = V
aJ:
	cN = m.G1
	if cN != 0 {
		goto aK
	}
	if aq == 0 {
		goto aL
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bm = cO
aM:
	ar = bm
	goto ae
aI:
	m.StepsLeft = c - 1
	cL = Fn1146(m, b)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		t = i
		u = V
		v = j
		w = n
		x = W
		y = g
		z = 4
		goto a
	}
	aq = cL
	goto aJ
aK:
	bm = aq
	goto aM
aL:
	m.StepsLeft = c
	return 0
af:
	bn = 1
	bo = i + bn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + bn
	bp = j & 15
	if uint32(bp) < 10 {
		goto aN
	}
	X = 55
aO:
	as = bp + X
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bq = 1
	br = cQ + bq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	at = n - bq
	if at != 0 {
		i = bo
		a8 = br
		a9 = as
		n = at
		ba = X
		goto M
	}
	bs = bo
	bt = as
	bu = at
	bv = X
	goto ag
aN:
	X = 48
	goto aO
ah:
	cS = base.B2i32(s != g)
	if s != g {
		d = s
		aI = cS
		aJ = au
		aK = av
		p = aw
		goto z
	}
	goto f
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	m.StepsLeft = c
	return 1
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, j, bp, bq, br, bs, bt, bu, b, c, t int32
	var as, at, au, bv, bw, bx, by, bz, bA, bB, k, bC, bD, I, av, bE int32
	var u, l, e, bF, aw, bG, ax, bH, bI, J, bJ, bK, ay, az, bL, aA int32
	var S, bM, aB, aC, n, aD, bN, T, bO, U, bP, aE, V, o, bQ, bR int32
	var aF, bS, K, bT, aG, W, aH, aI, bU, aJ, g, aK, bV, X, aL, Y int32
	var v, bW, Z, bX, bY, aa, bZ, aM, b0, L, ab, ac, aN, b1, ad, aO int32
	var ae, aP, af, b2, b3, w, b4, b5, aQ, b6, b7, ag, b8, ah, aR, b9 int32
	var ca, ai, p, x, cb, aj, cc, cd, aS, N, y, h, ce, cf, cg, ak int32
	var ch, ci, O, cj, aT, ck, cl, cm, aU, cn, co, q, cp, aV, aW, cq int32
	var P, Q, al, aX, cr, am, aY, an, aZ, ao, cs, ct, z, cu, cv, a0 int32
	var cw, cx, ap, cy, aq, a1, a2, a3, ar, cz, cA, cB, cC, a4, a5, cD int32
	var cE, A, a6, cF, a7, a8, cG, cH, a9, ba, cI, cJ, bb, cK, R, cL int32
	var bc, bd, B, C, be, bf, bg, bh, cM, bi, f, cN, D, E, F, G int32
	var cO, cP, cQ, cR, cS, cT, r, cU, cV, cW int32
	var i, cX, cY, cZ, c0, bj, c1, s, c2, c3 int64
	H = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	b = l0
	c = l1
	t = l2
	as = H
	at = H
	au = H
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	k = H
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	u = as
	l = at
	e = au
l:
	bF = m.G1
	if u != 0 {
		goto m
	}
	aw = 1
n:
	if aw != 0 {
		goto o
	}
	az = u
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	S = az
r:
	bM = m.G1
	if t != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	aJ = t
	g = S
	aK = l
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	Y = aJ
	v = aK
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	aa = Y
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	ai = aa
	p = g
	x = v
d:
	cb = m.G1
	if cb != 0 {
		goto B
	}
	aj = base.B2i32(x == 2)
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	N = aj
	y = p
	h = x
E:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = N
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	O = ak
I:
	cj = m.G1
	if O != 0 {
		goto J
	}
	aT = 1
K:
	if aT != 0 {
		goto L
	}
M:
	co = m.G1
	if co == 0 {
		goto N
	}
	A = y
	a6 = h
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
	bb = a6
Q:
	cK = m.G1
	if cK == 0 {
		goto R
	}
S:
	R = bb
c:
	cL = m.G1
	if cL == 0 {
		goto T
	}
	bg = R
U:
	bh = bg
V:
	cM = m.G1
	if cM != 0 {
		goto W
	}
	bi = 0
X:
	f = bi
a:
	cN = m.G1
	if cN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = bp
	c = bu
	t = bq
	as = br
	at = bs
	au = bt
	goto h
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = G
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	m.StepsLeft = d
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	k = bB
	goto j
k:
	bD = m.G0
	I = bD + -64
	m.G0 = I
	av = 0
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = av
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	u = bE
	l = av
	e = I
	goto l
m:
	aw = bF
	goto n
o:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(k == ax) != 0 {
		goto Z
	}
	J = u
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	ay = J
ac:
	az = ay
	goto p
Z:
	m.StepsLeft = d - 1
	bH = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		D = t
		E = u
		F = l
		G = 0
		goto b
	}
	J = bH
	goto aa
ab:
	bK = base.B2i32(J == 0)
	if J == 0 {
		f = l
		goto a
	}
	ay = bK
	goto ac
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA == 0 {
		f = l
		goto a
	}
	S = aA
	goto r
s:
	aB = bM
	goto t
u:
	aC = t
	n = S
	aD = l
ad:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	V = aC
	o = aD
af:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto ag
	}
	K = V
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	aH = K
	aI = n
aj:
	bU = m.G1
	if bU == 0 {
		f = o
		goto a
	}
	aJ = aH
	g = aI
	aK = o
	goto v
ae:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = base.B2i32(T != 6)
	if T != 6 {
		ai = bO
		p = n
		x = T
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n + 40
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aE = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	V = aE
	o = U
	goto af
ag:
	m.StepsLeft = d - 1
	bR = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	aF = 1
	bS = m.G1
	if bS == aF {
		D = V
		E = n
		F = o
		G = aF
		goto b
	}
	K = bR
	goto ah
ai:
	aG = base.B2i32(K == 0)
	if K == 0 {
		f = o
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if W != 0 {
		aC = aG
		n = W
		aD = o
		goto ad
	}
	aH = aG
	aI = W
	goto aj
w:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = base.B2i32(uint32(X-2) < 4)
	if uint32(X-2) < 4 {
		ai = aL
		p = g
		x = X
		goto d
	}
	Y = aL
	v = 0
	goto x
y:
	Z = 0
	m.StepsLeft = d - 1
	bX = Fn637(m, b, Z, Z, Z)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		D = Y
		E = g
		F = v
		G = 2
		goto b
	}
	aa = bX
	goto z
A:
	if aa == 0 {
		f = v
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aM == b0 {
		goto ak
	}
	ah = aM
al:
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah + aR
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = i
	cX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b9
	cY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cY
	ca = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = i
	f = 1
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	f = v
	goto a
ak:
	L = b + 192
	ab = b + 200
	ac = b + 196
	aN = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	aO = b1 - ad
	if 1073741822 < aO {
		ag = aN
		goto e
	}
	ae = 1
	aP = aO << (uint(ae) % 32)
	if uint32(aP) <= uint32(ae) {
		goto an
	}
	af = aP
ao:
	if ad != 0 {
		goto ap
	}
	m.StepsLeft = d - 1
	b3 = Fn9751(m, af)
	a = m.M
	d = m.StepsLeft
	w = b3
aq:
	if w == 0 {
		ag = aN
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = w + (b4 - b5)
	aQ = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = w + (b6-b7)<<(uint(aQ)%32)
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	ag = aQ
e:
	if ag == 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ah = b8
	goto al
an:
	af = ae
	goto ao
ap:
	m.StepsLeft = d - 1
	b2 = Fn9754(m, ad, af)
	a = m.M
	d = m.StepsLeft
	w = b2
	goto aq
B:
	aj = ai
	goto C
D:
	if aj != 0 {
		A = p
		a6 = x
		goto O
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cZ
	cd = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cd
	aS = e + 32
	N = e + 44
	y = aS
	h = aS | 4
	goto E
F:
	m.StepsLeft = d - 1
	cf = Fn637(m, b, N, y, h)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		D = N
		E = y
		F = h
		G = 3
		goto b
	}
	ak = cf
	goto G
H:
	if ak == 0 {
		bh = h
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+156))
	O = ci
	goto I
J:
	aT = cj
	goto K
L:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 4) != 0 {
		goto ar
	}
	aU = O
as:
	cn = m.G1
	if aU|cn == 0 {
		R = h
		goto c
	}
	goto M
ar:
	m.StepsLeft = d - 1
	cl = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		D = O
		E = y
		F = h
		G = 4
		goto b
	}
	aU = cl
	goto as
N:
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == 0 {
		R = h
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp != 5 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aW == cq {
		goto au
	}
	aq = aW
av:
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq + a1
	a2 = 3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	bj = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	c1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c1
	cz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	cA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	cB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	cC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4 + 40
	a5 = 1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD + a5
	cE = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cE == 2)
	f = a5
	goto a
at:
	aV = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c0 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16938012
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	R = aV
	goto c
au:
	P = b + 192
	Q = b + 200
	al = b + 196
	aX = 0
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = cr - am
	if 1073741822 < aY {
		ap = aX
		goto f
	}
	an = 1
	aZ = aY << (uint(an) % 32)
	if uint32(aZ) <= uint32(an) {
		goto aw
	}
	ao = aZ
ax:
	if am != 0 {
		goto ay
	}
	m.StepsLeft = d - 1
	ct = Fn9751(m, ao)
	a = m.M
	d = m.StepsLeft
	z = ct
az:
	if z == 0 {
		ap = aX
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = z + (cu - cv)
	a0 = 1
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(al))) = z + (cw-cx)<<(uint(a0)%32)
	*(*int32)(unsafe.Add(a, uint32(P))) = z
	ap = a0
f:
	if ap == 0 {
		bb = Q
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	aq = cy
	goto av
aw:
	ao = an
	goto ax
ay:
	m.StepsLeft = d - 1
	cs = Fn9754(m, am, ao)
	a = m.M
	d = m.StepsLeft
	z = cs
	goto az
P:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 23
	a7 = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a8
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	cG = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cG
	c2 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c2
	cH = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cH
	c3 = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9 + 40
	ba = 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI + ba
	cJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cJ == a7)
	f = ba
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto S
T:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bc != 0 {
		goto aA
	}
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bd != B {
		goto aC
	}
aD:
	if B != 0 {
		goto aE
	}
aF:
	bg = B
	goto U
aA:
	m.StepsLeft = d - 1
	Fn9752(m, bc)
	a = m.M
	d = m.StepsLeft
	goto aB
aC:
	C = bd - 8
aG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be != 0 {
		goto aH
	}
aI:
	bf = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bf != 0 {
		goto aJ
	}
aK:
	if C != B {
		C = C - 8
		goto aG
	}
	goto aD
aH:
	m.StepsLeft = d - 1
	Fn9752(m, be)
	a = m.M
	d = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = d - 1
	Fn9752(m, bf)
	a = m.M
	d = m.StepsLeft
	goto aK
aE:
	m.StepsLeft = d - 1
	Fn9752(m, B)
	a = m.M
	d = m.StepsLeft
	goto aF
W:
	bi = bh
	goto X
Y:
	m.G0 = e - -64
	m.StepsLeft = d
	return f
}
func Fn1379(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b9, ca, cb, cc, cd, w, ce, cf, cg, ch, ci, cj, ck, b, d int32
	var aL, aM, S, aN, T, cl, cm, cn, co, cp, cq, cr, f, cs, ct, aO int32
	var cu, cv, F, e, u, cw, aP, cx, aQ, cy, cz, U, cA, cB, cC, cD int32
	var cE, G, cF, cG, cH, cI, cJ, q, v, aR, aS, aT, cK, cL, cM, cN int32
	var cO, cP, cQ, ao, cR, cS, ap, aU, cT, H, s, V, cU, aV, cV, aW int32
	var cW, cX, cY, cZ, c0, c1, aX, aY, c2, aq, c3, c4, aZ, c5, c6, a0 int32
	var ar, I, c7, a1, c8, c9, da, a2, db, dc, dd, de, df, dg, J, dh int32
	var di, dj, a3, dk, dl, dm, a4, a5, dn, as, W, g, do, X, dp, dq int32
	var a6, Y, Z, dr, a7, ds, a8, a9, dt, du, dv, ba, aa, dw, bb, bc int32
	var dx, dy, dz, bd, be, dA, dB, dC, ab, K, dD, ac, dE, bf, dF, bg int32
	var bh, dG, dH, bi, bj, dI, dJ, bk, bl, dK, at, dL, dM, ad, bm, dN int32
	var bn, dO, dP, bo, bp, dQ, dR, bq, br, dS, bs, bt, bu, au, av, A int32
	var dT, dU, bv, h, ae, dV, bw, dW, dX, dY, dZ, bx, af, aw, d0, by int32
	var d1, bz, d2, d3, bA, d4, d5, bB, ax, L, d6, bC, d7, d8, ay, x int32
	var t, d9, ag, ea, bD, eb, bE, ec, ed, ah, ee, bF, ef, eg, eh, ei int32
	var ej, bG, ek, el, ai, bH, em, en, eo, ep, eq, er, es, bI, et, eu int32
	var bJ, N, ev, ew, az, bK, ex, aA, bL, aB, ey, bM, ez, eA, aC, eB int32
	var eC, eD, eE, eF, eG, eH, bN, eI, eJ, eK, bO, eL, aj, eM, ak, bP int32
	var eN, eO, eP, eQ, eR, B, eS, eT, eU, eV, eW, eX, O, aD, al, aE int32
	var bQ, bR, eY, eZ, e0, e1, e2, e3, e4, aF, e5, e6, C, am, an, aG int32
	var e7, bS, bT, e8, e9, aH, fa, fb, aI, fc, fd, bU, fe, bV, ff, bW int32
	var bX, bY, fg, fh, fi, fj, fk, fl, D, fm, fn, fo, bZ, fp, aJ, fq int32
	var fr, b0, i, P, E, fs, ft, fu, b1, fv, Q, r, fw, b2, fx, fy int32
	var fz, fA, fB, fC, fD, b3, b4, fE, b5, fF, fG, b6, fH, fI, b7, aK int32
	var R, fJ, b8, fK, fL, fM, j, k, l, n, o, p, fN, fO, fP, fQ int32
	var fR, fS, y, fT, fU, fV int32
	z = 0
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	b = l0
	d = l1
	aL = z
	aM = z
	S = z
	aN = z
	T = z
p:
	cl = m.G1
	if cl == 2 {
		goto q
	}
	f = z
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	F = aL
	e = aM
	u = aN
t:
	cw = m.G1
	if F != 0 {
		goto u
	}
	aP = 1
v:
	if aP != 0 {
		goto w
	}
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	as = F
	W = S
	g = T
z:
	do = m.G1
	if do == 0 {
		goto A
	}
	X = as
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	Y = X
	Z = W
D:
	dr = m.G1
	if Z != 0 {
		goto E
	}
	a7 = 1
F:
	if a7 != 0 {
		goto G
	}
	aa = Y
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	bd = aa
	be = Z
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	ab = bd
	K = be
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	ac = ab
N:
	dE = m.G1
	if ac != 0 {
		goto O
	}
	bf = 1
P:
	if bf != 0 {
		goto Q
	}
R:
	dH = m.G1
	if dH == 0 {
		goto S
	}
	at = ac
T:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto U
	}
	ad = base.B2i32(4 < uint32(at))
V:
	if ad != 0 {
		goto W
	}
	bm = 1
X:
	if bm != 0 {
		goto Y
	}
Z:
	dP = m.G1
	if dP != 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	dQ = 198
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = 16711935
	br = base.I32_rotr(e, int32(24))&bq | base.I32_rotr(e&bq, int32(8))
	*(*int32)(unsafe.Add(a, uint32(dR))) = br
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = br
	bt = bp
	bu = dS + 4
ab:
	au = bs
	av = bt
	A = bu
e:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	h = au
	ae = av
ad:
	dV = m.G1
	if ae != 0 {
		goto ae
	}
	bw = 1
af:
	if bw != 0 {
		goto ag
	}
ah:
	dZ = m.G1
	if dZ == 0 {
		goto ai
	}
	af = A
	aw = ae
aj:
	d0 = m.G1
	if af != 0 {
		goto ak
	}
	by = 1
al:
	if by != 0 {
		goto am
	}
an:
	d3 = m.G1
	if d3 == 0 {
		goto ao
	}
	ay = af
	x = h
	t = aw
ap:
	d9 = m.G1
	if d9 != 0 {
		goto aq
	}
	ag = base.B2i32(ay&3145728 == 1048576)
ar:
	ea = m.G1
	if ea == 0 {
		goto as
	}
	ah = ag
at:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto au
	}
	aj = ah
av:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	aJ = d
ax:
	fq = m.G1
	if fq == 0 {
		goto ay
	}
	b0 = x
az:
	i = aJ
	P = aj
	E = b0
c:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	fu = m.G1
	if fu == 0 {
		goto aC
	}
	Q = P
	r = E
aD:
	fw = m.G1
	if Q != 0 {
		goto aE
	}
	b2 = 1
aF:
	if b2 != 0 {
		goto aG
	}
aH:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto aI
	}
	if r == 0 {
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = base.B2i32(uint32(r) <= uint32(fC-fD))
aJ:
	if b3 != 0 {
		goto aK
	}
	b4 = 1
aL:
	if b4 != 0 {
		goto aM
	}
aN:
	fG = m.G1
	if fG == 0 {
		goto aO
	}
b:
	fM = m.G1
	if fM == 0 {
		goto aP
	}
aQ:
	m.StepsLeft = c
	return
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 28
	cd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = ce
	d = ck
	aL = cf
	aM = cg
	S = ch
	aN = ci
	T = cj
	goto p
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = p
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 28
	m.StepsLeft = c
	return
q:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto r
s:
	ct = m.G0
	aO = ct - 16
	m.G0 = aO
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	F = base.B2i32(cv != 1)
	e = cu
	u = aO
	goto t
u:
	aP = cw
	goto v
w:
	cx = m.G1
	aQ = 0
	if base.B2i32(cx == aQ)|base.B2i32(f == aQ) != 0 {
		goto aR
	}
aS:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto b
	}
	goto x
aR:
	m.StepsLeft = c - 1
	Fn1385(m, b, e)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = d
		k = F
		l = e
		n = S
		o = T
		p = 0
		goto a
	}
	goto aS
aT:
	U = 0
	cA = m.G1
	if cA == 2 {
		goto aV
	}
	q = b
	v = d
	aR = U
	aS = U
	aT = U
aW:
	cK = m.G1
	if cK == 2 {
		goto aX
	}
	ao = U
aY:
	cR = m.G1
	if cR == 0 {
		goto aZ
	}
	H = aR
	s = aS
	V = aT
a0:
	cU = m.G1
	if V != 0 {
		goto a1
	}
	aV = 1
a2:
	if aV != 0 {
		goto a3
	}
a4:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto a5
	}
	if s == 0 {
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = base.B2i32(uint32(s) <= uint32(c0-c1))
a6:
	if aX != 0 {
		goto a7
	}
	aY = 1
a8:
	if aY != 0 {
		goto a9
	}
ba:
	c4 = m.G1
	if c4 == 0 {
		goto bb
	}
d:
	da = m.G1
	if da == 0 {
		goto bc
	}
f:
	a3 = 1
	dk = m.G1
	if dk == a3 {
		j = d
		k = F
		l = e
		n = S
		o = T
		p = a3
		goto a
	}
	goto aU
aV:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(G)))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	q = cF
	v = cG
	aR = cJ
	aS = cH
	aT = cI
	goto aW
g:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a2
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	goto f
aX:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ao = cQ
	goto aY
aZ:
	cS = m.G0
	ap = cS - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = v
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(q)+68))
	H = ap
	s = aU
	V = base.B2i32(uint32(aU) <= uint32(cT))
	goto a0
a1:
	aV = cU
	goto a2
a3:
	cV = m.G1
	aW = 0
	if base.B2i32(cV == aW)|base.B2i32(ao == aW) != 0 {
		goto bd
	}
be:
	cX = m.G1
	if cX == 0 {
		goto d
	}
	goto a4
bd:
	m.StepsLeft = c - 1
	Fn1344(m, q, v)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a2 = 0
		goto g
	}
	goto be
a5:
	aX = V
	goto a6
a7:
	aY = cY
	goto a8
a9:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ao == 1) != 0 {
		goto bf
	}
bg:
	goto ba
bf:
	aq = 1
	m.StepsLeft = c - 1
	Fn1346(m, q, 0, s, aq)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == aq {
		a2 = aq
		goto g
	}
	goto bg
bb:
	aZ = v + 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if c5&32 != 0 {
		goto bh
	}
	a0 = aZ
bi:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(ar) < uint32(s) {
		goto bj
	}
	I = s
bk:
	if I != 0 {
		goto bl
	}
bm:
	if uint32(s) <= uint32(ar) {
		goto h
	}
	a1 = s - I
	if a1 == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryFill(m, c8+I, int32(0), a1)
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s + c9
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = H + 12
	goto d
bh:
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = c6
	goto bi
bj:
	I = ar
	goto bk
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, c7, a0, I)
	goto bm
bc:
	m.G0 = H + 16
	goto f
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = int32(uint32(a4)>>22) & 127
	dn = *(*int32)(unsafe.Add(a, _consts[12]))
	as = a4
	W = a5
	g = base.B2i32(a5 != dn)
	goto z
A:
	if g != 0 {
		ay = as
		x = e
		t = W
		goto ap
	}
	X = base.B2i32(255 < uint32(e))
	goto B
C:
	if X != 0 {
		bd = X
		be = W
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = a6
	Z = base.B2i32(1 < uint32(dq-a6))
	goto D
E:
	a7 = dr
	goto F
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto bn
	}
bo:
	du = m.G1
	if du != 0 {
		goto bp
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = dv
bq:
	aa = ba
	goto H
bn:
	a8 = 2
	a9 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, a8, a9)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == a9 {
		j = d
		k = Y
		l = e
		n = Z
		o = g
		p = a8
		goto a
	}
	goto bo
bp:
	ba = Y
	goto bq
I:
	bb = 1
	bc = aa + bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	dx = 196
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(e)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = e
	av = bc
	A = dz + bb
	goto e
K:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = dB - dC
	K = base.B2i32(65535 < uint32(e))
	goto L
M:
	if K != 0 {
		at = ab
		goto T
	}
	ac = base.B2i32(2 < uint32(ab))
	goto N
O:
	bf = dE
	goto P
Q:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
bs:
	goto R
br:
	bg = 3
	bh = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, bg, bh)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bh {
		j = d
		k = ac
		l = e
		n = K
		o = g
		p = bg
		goto a
	}
	goto bs
S:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dI = 197
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = 8
	bl = (e<<(uint(bk)%32) | int32(uint32(e)>>(uint(bk)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(bl)
	dK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = bl
	av = bj
	A = dK + 2
	goto e
U:
	ad = at
	goto V
W:
	bm = dL
	goto X
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 4) != 0 {
		goto bt
	}
bu:
	goto Z
bt:
	bn = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, bn)
	a = m.M
	c = m.StepsLeft
	dO = m.G1
	if dO == bn {
		j = d
		k = ad
		l = e
		n = K
		o = g
		p = 4
		goto a
	}
	goto bu
aa:
	bs = e
	bt = K
	bu = ad
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	dU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = bv
	ae = base.B2i32(uint32(bv) <= uint32(dU))
	goto ad
ae:
	bw = dV
	goto af
ag:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 5) != 0 {
		goto bv
	}
bw:
	dY = m.G1
	if dY == 0 {
		goto b
	}
	goto ah
bv:
	m.StepsLeft = c - 1
	Fn1344(m, b, d)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = d
		k = A
		l = h
		n = ae
		o = g
		p = 5
		goto a
	}
	goto bw
ai:
	if h == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = base.B2i32(uint32(h) <= uint32(bx-A))
	aw = bx
	goto aj
ak:
	by = d0
	goto al
am:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 6) != 0 {
		goto bx
	}
by:
	goto an
bx:
	bz = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, h, bz)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == bz {
		j = d
		k = af
		l = h
		n = aw
		o = g
		p = 6
		goto a
	}
	goto by
ao:
	bA = d + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d4&32 != 0 {
		goto bz
	}
	bB = bA
bA:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ax) < uint32(h) {
		goto bB
	}
	L = h
bC:
	if L != 0 {
		goto bD
	}
bE:
	if uint32(h) <= uint32(ax) {
		goto i
	}
	bC = h - L
	if bC == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, L+d7, int32(0), bC)
i:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + d8
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	goto b
bz:
	d5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = d5
	goto bA
bB:
	L = ax
	goto bC
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, d6, bB, L)
	goto bE
aq:
	ag = ay
	goto ar
as:
	if ag != 0 {
		i = d
		P = ag
		E = x
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	eb = base.B2i32(t == bD)
	if t == bD {
		i = d
		P = eb
		E = x
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	ec = base.B2i32(t == bE)
	if t == bE {
		i = d
		P = ec
		E = x
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = ed
	goto at
au:
	bF = 0
	ef = m.G1
	if ef == 2 {
		goto bF
	}
	ai = ah
	bH = bF
bG:
	em = m.G1
	if em == 2 {
		goto bH
	}
	bI = bF
bI:
	et = m.G1
	if et == 0 {
		goto bJ
	}
	N = bH
bK:
	ev = m.G1
	if ev == 0 {
		goto bL
	}
	aB = ai
bM:
	ey = m.G1
	bM = 0
	if base.B2i32(ey == bM)|base.B2i32(bI == bM) != 0 {
		goto bN
	}
bO:
	eA = m.G1
	if eA == 0 {
		goto bP
	}
	aC = aB
j:
	eB = m.G1
	if eB == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eL = m.G1
	if eL == 1 {
		j = d
		k = ah
		l = x
		n = t
		o = g
		p = 7
		goto a
	}
	aj = bO
	goto av
bF:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	el = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ai = ek
	bH = el
	goto bG
bR:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aB
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = N
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	bO = 0
	goto k
bH:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bI = es
	goto bI
bJ:
	eu = m.G0
	bJ = eu - 16
	m.G0 = bJ
	N = bJ
	goto bK
bL:
	if ai == 0 {
		goto bS
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ai+68)))
	az = ew & 16777215
	bK = base.B2i32(255 < uint32(az))
	if bK == 0 {
		goto bT
	}
	bL = bK
bU:
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	aB = bL
	goto bM
bS:
	aC = 2
	goto j
bT:
	ex = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = c - 1
	aA = Fn2982(m, ex, az)
	a = m.M
	c = m.StepsLeft
	if aA != 2 {
		aC = aA
		goto j
	}
	bL = aA
	goto bU
bN:
	m.StepsLeft = c - 1
	Fn3907(m, 16794929, N)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bR
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.G0 = N + 16
	bO = aC
	goto k
aw:
	ak = 0
	bP = 2
	eN = m.G1
	if eN == bP {
		goto bV
	}
	O = d
	aD = aj
	al = ak
	aE = bP
	bQ = ak
	bR = ak
bW:
	eY = m.G1
	if eY == 2 {
		goto bX
	}
	aF = ak
bY:
	e5 = m.G1
	if e5 == 0 {
		goto bZ
	}
	am = aD
	an = bQ
	aG = bR
b0:
	e7 = m.G1
	bS = 0
	if base.B2i32(e7 == bS)|base.B2i32(aF == bS) != 0 {
		goto b1
	}
	aH = am
b2:
	fa = m.G1
	if fa == 0 {
		goto b3
	}
	aI = al
b4:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aF == 1) != 0 {
		goto b5
	}
	bV = O
b6:
	ff = m.G1
	if ff == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fp = m.G1
	if fp == 1 {
		j = d
		k = aj
		l = x
		n = t
		o = g
		p = 8
		goto a
	}
	aJ = bZ
	goto ax
bV:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(B)))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	O = eS
	aD = eX
	al = eT
	aE = eU
	bQ = eV
	bR = eW
	goto bW
m:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aG
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	bZ = 0
	goto l
bX:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aF = e4
	goto bY
bZ:
	e6 = m.G0
	C = e6 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = O
	am = C + 12
	an = C
	aG = C + 8
	goto b0
b1:
	bT = 1
	m.StepsLeft = c - 1
	e8 = Fn8253(m, bT, am, aG, al, aE)
	a = m.M
	c = m.StepsLeft
	e9 = m.G1
	if e9 == bT {
		bW = am
		bX = al
		bY = 0
		goto m
	}
	aH = e8
	goto b2
b3:
	fb = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aI = fb
	goto b4
b5:
	m.StepsLeft = c - 1
	fd = Fn8254(m, aI, O, aH)
	a = m.M
	c = m.StepsLeft
	bU = 1
	fe = m.G1
	if fe == bU {
		bW = aH
		bX = aI
		bY = bU
		goto m
	}
	bV = fd
	goto b6
b7:
	m.G0 = an + 16
	bZ = bV
	goto l
ay:
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	b0 = fr
	goto az
aA:
	m.StepsLeft = c - 1
	Fn1385(m, b, E)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		j = i
		k = P
		l = E
		n = t
		o = g
		p = 9
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = base.B2i32(uint32(b1) <= uint32(fv))
	r = b1
	goto aD
aE:
	b2 = fw
	goto aF
aG:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto b8
	}
b9:
	fz = m.G1
	if fz == 0 {
		goto b
	}
	goto aH
b8:
	m.StepsLeft = c - 1
	Fn1344(m, b, i)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = i
		k = Q
		l = r
		n = t
		o = g
		p = 10
		goto a
	}
	goto b9
aI:
	b3 = Q
	goto aJ
aK:
	b4 = fA
	goto aL
aM:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 11) != 0 {
		goto ca
	}
cb:
	goto aN
ca:
	b5 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, r, b5)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == b5 {
		j = i
		k = Q
		l = r
		n = t
		o = g
		p = 11
		goto a
	}
	goto cb
aO:
	b6 = i + 16
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fH&32 != 0 {
		goto cc
	}
	b7 = b6
cd:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aK) < uint32(r) {
		goto ce
	}
	R = r
cf:
	if R != 0 {
		goto cg
	}
ch:
	if uint32(r) <= uint32(aK) {
		goto n
	}
	b8 = r - R
	if b8 == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, R+fK, int32(0), b8)
n:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + fL
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	goto b
cc:
	fI = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = fI
	goto cd
ce:
	R = aK
	goto cf
cg:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, fJ, b7, R)
	goto ch
aP:
	m.G0 = u + 16
	goto aQ
}
func Fn1673(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b3, b4, b5, b6, b7, g, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, k, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, ck int32
	var cl, cm, cn, co, cp, cq, q, cr, cs, bd, P, ct, cu, aj, ak, S int32
	var T, be, cv, bf, bg, bh, aD, aE, bi, bj, h, r, al, s, cw, bk int32
	var t, bl, bm, bn, am, bo, u, l, bp, cx, bq, cy, aF, v, cz, aG int32
	var aH, br, cA, z, A, aI, bs, bt, bu, cB, bv, aJ, bw, aK, aL, aM int32
	var cC, bx, an, by, aN, bz, B, bA, bB, cD, cE, ao, U, aO, cF, bC int32
	var bD, cG, cH, V, cI, cJ, ap, cK, cL, bE, cM, W, cN, X, bF, aP int32
	var bG, bH, Y, cO, cP, bI, Z, aq, ar, cQ, cR, cS, aQ, aR, aS, C int32
	var cT, cU, cV, cW, as, at, D, cX, cY, cZ, n, c0, c1, aa, ab, c2 int32
	var c3, d, c4, c5, p, c6, c7, Q, bJ, aT, bK, bL, ac, c8, c9, bM int32
	var au, aU, aV, da, db, E, w, c, j, dc, aW, bN, bO, bP, bQ, aX int32
	var dd, de, bR, bS, bT, aY, R, av, df, dg, dh, di, aw, ad, dj, dk int32
	var dl, o, dm, ax, dn, ae, ay, do, dp, e, dq, dr, x, ds, dt, y int32
	var aZ, du, bU, bV, af, dv, dw, bW, a0, az, a1, dx, dy, aA, aB, aC int32
	var dz, bX, bY, ag, dA, dB, dC, F, G, H, I, J, K, L, N, O int32
	var dD, dE, dF, dG, dH, dI, i, dJ, dK, dL int32
	var dM, dN, dO, dP, bZ, dQ, ah, dR, b0, dS, dT, b1, dU, ai, dV, b2 int64
	var dW int64
	f = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	k = l0
	a2 = f
	a3 = f
	a4 = f
	a5 = f
	a6 = f
	a7 = f
	a8 = f
	a9 = f
	ba = f
	bb = f
	bc = f
h:
	ck = m.G1
	if ck == 2 {
		goto i
	}
	q = f
j:
	cr = m.G1
	if cr == 0 {
		goto k
	}
	aE = a2
	bi = a3
	bj = a4
	h = a5
	r = a6
	al = a8
	s = bc
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	t = a7
	bl = a9
	bm = ba
n:
	bn = aE
	am = bi
	bo = bj
	u = bl
	l = bm
	bp = bb
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto p
	}
	aF = bn
	v = bp
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	ao = aF
	U = am
	aO = bo
s:
	cF = m.G1
	bC = 0
	if base.B2i32(cF == bC)|base.B2i32(q == bC) != 0 {
		goto t
	}
	V = aO
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	ap = ao
w:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	W = V
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	Z = ap
	aq = U
	ar = u
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		E = Z
		w = aq
		c = W
		j = ar
		goto b
	}
	aQ = Z
	aR = aq
	aS = W
	C = ar
f:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	as = aQ
	at = aR
	D = aS
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
	n = at
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	au = as
	aU = n
	aV = C
I:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(q == 4) != 0 {
		goto J
	}
K:
	E = au
	w = aU
	c = D
	j = aV
b:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	bQ = E
	aX = l
M:
	dd = m.G1
	if dd == 0 {
		goto N
	}
	bR = k
O:
	bS = bR
	bT = bQ
	aY = w
	R = t
	av = s
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto Q
	}
	aw = bS
	ad = bT
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(q == 5) != 0 {
		goto S
	}
	o = aY
T:
	dm = m.G1
	if dm != 0 {
		goto U
	}
	ax = base.B2i32(o == 0)
V:
	dn = m.G1
	if dn == 0 {
		goto W
	}
	a0 = ax
	az = ad
	a1 = o
X:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(q == 6) != 0 {
		goto Y
	}
Z:
	aA = a0
	aB = az
	aC = a1
e:
	dz = m.G1
	if dz == 0 {
		goto aa
	}
ab:
	ag = c
d:
	dA = m.G1
	if dA == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 48
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = b8
	a2 = b9
	a3 = cj
	a4 = ca
	a5 = cb
	a6 = cc
	a7 = cd
	a8 = ce
	a9 = cf
	ba = cg
	bb = ch
	bc = ci
	goto h
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = O
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = N
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 48
	m.StepsLeft = b
	return 0
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	q = cq
	goto j
k:
	cs = m.G0
	bd = cs - 16
	m.G0 = bd
	P = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(P)+21)))
	cu = ct | 4
	*(*uint8)(unsafe.Add(a, uint32(P)+21)) = uint8(cu)
	aj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(P)+156)))
	dN = *(*int64)(unsafe.Add(a, uint32(P)+168))
	dO = base.I64_div_s(dM, dN)
	ak = base.I32_wrap_i64(dO)
	S = (aj - 1) & (0 - ak)
	T = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if uint32(T) < uint32(aj) {
		goto ad
	}
	be = T - S
	cv = base.B2i32(uint32(T) < uint32(ak+S))
	if uint32(T) < uint32(ak+S) {
		goto ae
	}
	bf = ak
af:
	bg = cv
	bh = be
	aD = bf
ag:
	aE = base.B2i32(0 < aD)
	bi = bg
	bj = bh
	h = P
	r = bd
	al = S
	s = aD
	goto l
ad:
	bg = T
	bh = aj
	aD = aj - S
	goto ag
ae:
	bf = be
	goto af
m:
	if aE != 0 {
		bk = 0
		t = al + 1
		bl = bk
		bm = bk
		goto n
	}
	ag = 0
	goto d
p:
	bq = t + l
	cy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aF = base.B2i32(bq == cy)
	v = bq
	goto q
r:
	if aF != 0 {
		B = am
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if aG == 0 {
		B = am
		goto c
	}
	aH = al + l
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	cA = base.B2i32(uint32(br) <= uint32(aH))
	if uint32(br) <= uint32(aH) {
		B = cA
		goto c
	}
	z = aH
	A = aG
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aI == 0 {
		goto ai
	}
	bs = base.I32_div_u_s(z, aI)
	bt = A + bs<<2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu != 0 {
		z = z - bs*aI
		A = bu
		goto ah
	}
	B = bt
c:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(h)+164))
	cD = base.B2i32(v == bB)
	if v == bB {
		E = cD
		w = B
		c = bA
		j = u
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)+220))
	ao = r + 12
	U = cE
	aO = bA
	goto s
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 4001 <= uint32(cB) {
		goto aj
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(z)>>3))+12)))
	bz = int32(uint32(aN)>>(uint(z&7)%32)) & 1
	if bz != 0 {
		aQ = bz
		aR = aN
		aS = A
		C = u
		goto f
	}
	B = aN
	goto c
aj:
	bv = A + 12
	aJ = base.I32_rem_u_s(z, int32(125))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+aJ<<2)))
	if bw == 0 {
		B = aJ
		goto c
	}
	aK = z + 1
	aL = aJ
	aM = bw
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = base.B2i32(aK == aM)
	if aK == aM {
		aQ = aK
		aR = aL
		aS = cC
		C = u
		goto f
	}
	bx = aL + 1
	if bx == 125 {
		goto al
	}
	an = bx
am:
	by = *(*int32)(unsafe.Add(a, uint32(bv+an<<2)))
	if by != 0 {
		aL = an
		aM = by
		goto ak
	}
	B = an
	goto c
al:
	an = 0
	goto am
t:
	bD = 0
	m.StepsLeft = b - 1
	cG = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, v, ao, bD)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		F = k
		G = ao
		H = U
		I = aO
		J = t
		K = u
		L = l
		N = s
		O = bD
		goto a
	}
	V = cG
	goto u
v:
	if V != 0 {
		ag = V
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = cJ
	goto w
x:
	m.StepsLeft = b - 1
	cL = Fn1674(m, ap)
	a = m.M
	b = m.StepsLeft
	bE = 1
	cM = m.G1
	if cM == bE {
		F = k
		G = ap
		H = U
		I = V
		J = t
		K = u
		L = l
		N = s
		O = bE
		goto a
	}
	W = cL
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(X)+28)))
	if bF&8 != 0 {
		goto an
	}
	aP = u
ao:
	bG = 0
	bH = base.B2i32(bF&32 == bG)
	if bH == bG {
		goto ap
	}
	Z = X
	aq = bH
	ar = aP
	goto A
an:
	aP = 1
	goto ao
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	bI = cP - 1
	*(*int32)(unsafe.Add(a, uint32(Y)+128)) = bI
	E = bI
	w = Y
	c = W
	j = aP
	goto b
B:
	m.StepsLeft = b - 1
	Fn1638(m, Z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		F = k
		G = Z
		H = aq
		I = W
		J = t
		K = ar
		L = l
		N = s
		O = 2
		goto a
	}
	goto C
D:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+228))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+52))
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	as = cV
	at = cW
	D = 0
	goto E
F:
	m.StepsLeft = b - 1
	cY = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, as, v, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		F = k
		G = as
		H = at
		I = D
		J = t
		K = C
		L = l
		N = s
		O = 3
		goto a
	}
	n = cY
	goto G
H:
	c1 = base.B2i32(n == 0)
	if n == 0 {
		E = c1
		w = n
		c = D
		j = C
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+228))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c2 != 0 {
		goto aq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = c3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c4
	p = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6 == 0 {
		d = p
		goto ar
	}
	dR = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dR + b0
	dS = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = dS + b0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	c7 = base.B2i32(p == 0)
	if p == 0 {
		E = p
		w = c7
		c = D
		j = C
		goto b
	}
	Q = p
as:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+28)))
	if bJ&8 != 0 {
		goto at
	}
	aT = C
au:
	bK = 0
	bL = base.B2i32(bJ&32 == bK)
	if bL == bK {
		goto av
	}
	au = Q
	aU = bL
	aV = aT
	goto I
aq:
	dP = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dP + bZ
	dQ = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = dQ + bZ
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	Q = ab
	goto as
at:
	aT = 1
	goto au
av:
	ac = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	*(*int32)(unsafe.Add(a, uint32(ac)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	bM = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(ac)+128)) = bM
	E = bM
	w = ac
	c = D
	j = aT
	goto b
J:
	m.StepsLeft = b - 1
	Fn1638(m, au)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		F = k
		G = au
		H = aU
		I = D
		J = t
		K = aV
		L = l
		N = s
		O = 4
		goto a
	}
	goto K
L:
	aW = l + 1
	bN = base.B2i32(s <= aW)
	if bN == 0 {
		goto aw
	}
	bP = bN
ax:
	bQ = bP
	aX = aW
	goto M
aw:
	bO = base.B2i32(c == 0)
	if c == 0 {
		bn = bO
		am = w
		bo = c
		u = j
		l = aW
		bp = v
		goto o
	}
	bP = bO
	goto ax
N:
	if c != 0 {
		ag = c
		goto d
	}
	de = base.B2i32(j == 0)
	if j == 0 {
		ag = c
		goto d
	}
	bR = de
	goto O
Q:
	dg = *(*int32)(unsafe.Add(a, _consts[16]))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+228))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	aw = di
	ad = dg
	goto R
S:
	m.StepsLeft = b - 1
	dk = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, aw, R, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		F = aw
		G = ad
		H = aY
		I = c
		J = R
		K = j
		L = aX
		N = av
		O = 5
		goto a
	}
	o = dk
	goto T
U:
	ax = aw
	goto V
W:
	if ax != 0 {
		aA = ax
		aB = ad
		aC = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+228))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if do != 0 {
		goto ay
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = dp
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 48
	dr = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dq
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if ds == 0 {
		e = x
		goto az
	}
	dV = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = dV + b2
	dW = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dW + b2
	dt = base.B2i32(x == 0)
	if x == 0 {
		aA = dt
		aB = x
		aC = o
		goto e
	}
	y = x
aA:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	du = aZ | 8
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(du)
	bU = 0
	bV = base.B2i32(aZ&32 == bU)
	if bV == bU {
		goto aB
	}
	a0 = bV
	az = y
	a1 = aZ
	goto X
ay:
	dT = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = dT + b1
	dU = *(*int64)(unsafe.Add(a, uint32(ay)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = dU + b1
	y = ay
	goto aA
aB:
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(af)+144))
	*(*int32)(unsafe.Add(a, uint32(af)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(af)+128))
	bW = dw - 1
	*(*int32)(unsafe.Add(a, uint32(af)+128)) = bW
	aA = bW
	aB = y
	aC = af
	goto e
Y:
	m.StepsLeft = b - 1
	Fn1638(m, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		F = a0
		G = az
		H = a1
		I = c
		J = R
		K = j
		L = aX
		N = av
		O = 6
		goto a
	}
	goto Z
aa:
	bX = 1
	bY = av - bX
	if bY != 0 {
		bS = aA
		bT = aB
		aY = aC
		R = R + bX
		av = bY
		goto P
	}
	goto ab
ac:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	dC = dB & 251
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(dC)
	m.G0 = r + 16
	m.StepsLeft = b
	return ag
}
func Fn1845(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, br, bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, bC, bD, c int32
	var t, az, aA, aB, w, aC, l, bE, bF, bG, bH, bI, bJ, bK, h, bL int32
	var bM, aD, aE, E, ae, b, af, bN, bO, F, e, bP, bQ, u, ag, bR int32
	var bS, G, bT, aF, bU, bV, H, I, x, bW, aG, bX, bY, y, bZ, aH int32
	var b0, aI, aJ, aK, aL, b1, b2, b3, J, K, L, b4, b5, aM, b6, aN int32
	var N, aO, aP, b7, b8, b9, aQ, aR, n, f, ah, ca, cb, O, cc, aS int32
	var cd, ce, P, Q, z, cf, cg, ch, A, ci, aT, cj, aU, aV, aW, ai int32
	var ck, cl, cm, R, S, T, cn, co, cp, aX, U, aY, aZ, a0, cq, a1 int32
	var a2, a3, a4, a5, cr, cs, aj, a6, B, V, ct, cu, ak, al, am, cv int32
	var cw, W, cx, an, a7, cy, cz, cA, X, i, Y, cB, cC, cD, v, cE int32
	var cF, a8, cG, a9, ba, bb, bc, cH, cI, cJ, Z, aa, ab, cK, cL, cM int32
	var bd, ac, ao, ap, cN, be, bf, bg, aq, cO, bh, ar, as, at, cP, au int32
	var cQ, bi, bj, C, av, ad, cR, cS, bk, aw, cT, bl, cU, cV, cW, bm int32
	var cX, ax, cY, cZ, ay, c0, c1, bn, D, c2, o, p, q, r, s, c3 int32
	var c4, c5, c6, c7, c8, j, c9, da, db int32
	var bo, bp, bq int64
	k = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	c = l0
	t = l1
	az = k
	aA = k
	aB = k
	w = k
	aC = k
	l = k
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	h = k
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	E = az
	ae = aA
	b = aB
	af = aC
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	F = ae
	e = af
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	u = E
	ag = F
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	G = ag
	bp = 0
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	H = u
	I = G
	x = w
u:
	bW = m.G1
	aG = 0
	if base.B2i32(bW == aG)|base.B2i32(h == aG) != 0 {
		goto v
	}
	y = H
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	aJ = y
	aK = I
	aL = x
y:
	b1 = m.G1
	if b1 == 0 {
		goto z
	}
	J = aJ
	K = aK
	L = aL
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	aN = J
C:
	N = aN
	aO = K
	aP = L
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	aQ = N
	aR = aO
F:
	n = aQ
	f = aR
	ah = aP
c:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	O = ah
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	P = n
	Q = O
	z = l
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	A = P
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	aV = A
	aW = Q
	ai = z
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	R = aV
	S = f
	T = aW
P:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	aX = R
R:
	U = aX
	aY = S
	aZ = T
	a0 = ai
S:
	cq = m.G1
	if U != 0 {
		goto T
	}
	a1 = 1
U:
	if a1 == 0 {
		ay = U
		goto d
	}
	a2 = U
	a3 = aY
	a4 = aZ
	a5 = a0
V:
	cr = m.G1
	if cr == 0 {
		goto W
	}
X:
	aj = a2
	a6 = a3
	B = a4
	V = a5
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	al = aj
	am = a6
aa:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	W = am
ac:
	cx = m.G1
	if cx == 0 {
		goto ad
	}
	X = al
	i = W
	Y = B
ae:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	v = X
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	ba = v
	bb = i
	bc = Y
ai:
	cH = m.G1
	if cH == 0 {
		goto aj
	}
	Z = ba
	aa = bb
	ab = bc
ak:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	bd = Z
am:
	ac = bd
	ao = aa
	ap = ab
an:
	cN = m.G1
	if ac != 0 {
		goto ao
	}
	be = 1
ap:
	if be == 0 {
		ar = ac
		as = ao
		at = ap
		goto e
	}
	bf = ac
	bg = ao
	aq = ap
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	ar = bf
	as = bg
	at = aq
e:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	cQ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	bi = 2058
	bj = au
at:
	C = bi
	av = at
	ad = bj
f:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	aw = av
av:
	cT = m.G1
	if aw != 0 {
		goto aw
	}
	bl = 1
ax:
	if bl != 0 {
		goto ay
	}
az:
	cW = m.G1
	if cW|ad == 0 {
		D = C
		goto b
	}
	bm = C
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	ax = bm
g:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	ay = ax
d:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	bn = ay
aE:
	D = bn
b:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bw
	t = bD
	az = by
	aA = bx
	aB = bz
	w = bA
	aC = bB
	l = bC
	goto i
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = s
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = d
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto k
l:
	bM = m.G0
	aD = bM - 160
	m.G0 = aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	E = 0
	ae = aE
	b = aD
	af = base.B2i32(aE <= t)
	goto m
n:
	if af != 0 {
		D = E
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = base.B2i32(uint32(ae) < 2)
	e = bO
	goto o
p:
	if F != 0 {
		aj = E
		a6 = F
		B = w
		V = l
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[18]))
	u = bQ
	ag = base.B2i32(t == 1)
	goto q
r:
	if ag != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = 510
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
		bo = base.I64_extend_i32_s(u + 2)
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
		bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
		G = base.B2i32(bS&3 != 1)
		bp = bo
		goto s
	}
	n = u
	f = e
	ah = w
	goto c
t:
	if G != 0 {
		aJ = u
		aK = G
		aL = w
		goto y
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if aF != 0 {
		n = u
		f = e
		ah = aF
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	bV = *(*int32)(unsafe.Add(a, _consts[19]))
	H = bU
	I = b - -64
	x = bV
	goto u
v:
	m.StepsLeft = d - 1
	bX = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, H, 13, I)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = H
		p = I
		q = x
		r = l
		s = 0
		goto a
	}
	y = bX
	goto w
x:
	if y < 0 {
		ax = y
		goto g
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aH)
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = b0 + aH
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aI
	N = y
	aO = aI
	aP = x
	goto D
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 96
	b3 = *(*int32)(unsafe.Add(a, _consts[19]))
	J = b2
	K = b + 80
	L = b3
	goto A
B:
	m.StepsLeft = d - 1
	b5 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 13, K)
	a = m.M
	d = m.StepsLeft
	aM = 1
	b6 = m.G1
	if b6 == aM {
		o = J
		p = K
		q = L
		r = l
		s = aM
		goto a
	}
	aN = b5
	goto C
E:
	if N != 0 {
		ax = N
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, _consts[18]))
	aQ = b9
	aR = b8
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(n)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	O = base.B2i32(cb&3 != 1)
	goto H
I:
	if O != 0 {
		aV = n
		aW = O
		ai = l
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if aS != 0 {
		a2 = n
		a3 = f
		a4 = aS
		a5 = l
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(n + 2)
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	ce = *(*int32)(unsafe.Add(a, _consts[19]))
	P = cd
	Q = b + 32
	z = ce
	goto J
K:
	m.StepsLeft = d - 1
	cg = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, P, 13, Q)
	a = m.M
	d = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		o = P
		p = f
		q = Q
		r = z
		s = 2
		goto a
	}
	A = cg
	goto L
M:
	if A < 0 {
		ay = A
		goto d
	}
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(aT)
	cj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aU = cj + aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aU
	U = A
	aY = f
	aZ = aU
	a0 = z
	goto S
O:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	cm = *(*int32)(unsafe.Add(a, _consts[19]))
	R = cl
	S = b + 48
	T = cm
	goto P
Q:
	m.StepsLeft = d - 1
	co = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 13, S)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = R
		p = S
		q = T
		r = ai
		s = 3
		goto a
	}
	aX = co
	goto R
T:
	a1 = cq
	goto U
W:
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(cs)
	goto X
Z:
	if t != 0 {
		bm = aj
		goto aA
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = cu - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	al = ak
	am = base.B2i32(ak == 0)
	goto aa
ab:
	if am != 0 {
		bq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
		W = base.B2i32(cw&3 != 1)
		goto ac
	}
	C = 0
	av = B
	ad = 1
	goto f
ad:
	if W != 0 {
		ba = al
		bb = W
		bc = B
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+29)))
	if a7 != 0 {
		bf = a7
		bg = an
		aq = B
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(cy + 2)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	cA = *(*int32)(unsafe.Add(a, _consts[19]))
	X = cz
	i = an
	Y = cA
	goto ae
af:
	m.StepsLeft = d - 1
	cC = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, X, 13, b)
	a = m.M
	d = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		o = X
		p = i
		q = Y
		r = V
		s = 4
		goto a
	}
	v = cC
	goto ag
ah:
	cF = base.B2i32(v < 0)
	if v < 0 {
		ar = v
		as = i
		at = cF
		goto e
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+29)) = uint8(a8)
	cG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a9 = cG + a8
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a9
	ac = v
	ao = i
	ap = a9
	goto an
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	cJ = *(*int32)(unsafe.Add(a, _consts[19]))
	Z = cI
	aa = b + 16
	ab = cJ
	goto ak
al:
	m.StepsLeft = d - 1
	cL = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 13, aa)
	a = m.M
	d = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		o = Z
		p = aa
		q = ab
		r = V
		s = 5
		goto a
	}
	bd = cL
	goto am
ao:
	be = cN
	goto ap
ar:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bh)
	C = bh
	av = aq
	ad = 1
	goto f
as:
	bi = ar
	bj = as
	goto at
au:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = cS - 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bk
	aw = bk
	goto av
aw:
	bl = cT
	goto ax
ay:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 6) != 0 {
		goto aG
	}
aH:
	goto az
aG:
	m.StepsLeft = d - 1
	Fn1846(m, c)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		o = C
		p = ad
		q = aw
		r = V
		s = 6
		goto a
	}
	goto aH
aB:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	D = 0
	goto b
aC:
	cZ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ
	D = 2314
	goto b
aD:
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1
	bn = 2058
	goto aE
aF:
	m.G0 = b + 160
	m.StepsLeft = d
	return D
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var w, bg, bh, bi, bj, bk, l, bl, bm, bn, bo, bp, bq, br, bs, z int32
	var A, s, J, t, K, au, Y, bt, bu, bv, bw, bx, by, bz, L, bA int32
	var bB, Z, bC, av, aw, aa, bD, ax, bE, bF, bG, bH, bI, h, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, ay, N, i, g, az, aA, x, O, P int32
	var bS, bT, bU, bV, bW, bX, bY, B, bZ, b0, aB, aC, ab, j, Q, b1 int32
	var ac, aD, b2, b3, C, y, R, b4, aE, b5, aF, b6, b7, b8, b9, aG int32
	var ca, ad, cb, u, D, ae, cc, cd, n, ce, b, d, aH, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, aI, cp, aJ, cq, cr, cs, ct, aK, aL int32
	var aM, cu, af, cv, cw, v, cx, o, cy, c, e, aN, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, aO, cJ, aP, cK, cL, cM, cN, aQ, aR, aS int32
	var cO, ag, cP, ah, cQ, cR, cS, cT, aT, cU, cV, cW, cX, cY, E, F int32
	var ai, cZ, aU, c0, c1, c2, c3, aV, c4, c5, aW, S, c6, T, U, V int32
	var W, c7, c8, c9, da, db, dc, k, dd, de, df, aX, dg, aj, dh, G int32
	var aY, di, dj, p, dk, q, ak, dl, dm, dn, do, aZ, dp, dq, dr, al int32
	var X, ds, dt, du, H, I, dv, a0, dw, a1, dx, dy, dz, a2, dA, dB int32
	var a3, a4, dC, am, an, ao, ap, dD, dE, dF, dG, dH, dI, r, dJ, dK int32
	var dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aq, a5, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, ar, a6, eJ int64
	var eK, a7, eL, eM, a8, eN, a9, eO, ba, eP, bb, eQ, bc, eR, bd, eS int64
	var eT, eU, eV, eW, eX, eY, eZ int64
	var as, at, be, bf float64
	w = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	z = l0
	A = l1
	s = l2
	J = l3
	t = l4
	K = l5
	au = w
	Y = w
h:
	bt = m.G1
	if bt == 2 {
		goto i
	}
	L = w
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	Z = au
l:
	bC = m.G1
	if bC|Z == 0 {
		goto m
	}
	aa = Z
n:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(L == ax) != 0 {
		goto o
	}
	aj = z
p:
	dh = m.G1
	if dh == 0 {
		goto q
	}
	G = aj
	aY = aa
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	al = aY
	X = Y
t:
	ds = m.G1
	if ds == 0 {
		goto u
	}
	H = G
	I = al
v:
	dv = m.G1
	if I != 0 {
		goto w
	}
	a0 = 1
x:
	if a0 != 0 {
		goto y
	}
z:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(L == 2) != 0 {
		goto A
	}
	a3 = I
B:
	a4 = a3
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	br = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = bl
	A = bs
	s = bm
	J = bn
	t = bo
	K = bp
	au = bq
	Y = br
	goto h
d:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ap
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ao
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 32
	m.StepsLeft = f
	return 0
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	L = bz
	goto j
k:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Z = base.B2i32(bB != 7)
	goto l
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	aw = base.B2i32(av == 7)
	if av == 7 {
		G = z
		aY = aw
		goto r
	}
	aa = aw
	goto n
o:
	bE = m.G1
	if bE == 2 {
		goto E
	}
	ay = 0
	N = z
	i = s
	g = t
	az = w
	aA = w
	x = A
	O = J
	P = K
F:
	bS = m.G1
	if bS == 2 {
		goto G
	}
	B = w
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ab = ay
	j = az
	Q = aA
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	C = ab
	y = N
	R = Q
L:
	b4 = m.G1
	if C != 0 {
		goto M
	}
	aE = 1
N:
	if aE != 0 {
		goto O
	}
P:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(B == 1) != 0 {
		goto Q
	}
	ad = C
R:
	cb = m.G1
	if cb == 0 {
		S = ad
		goto e
	}
	u = ad
	D = y
	ae = R
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
	E = u
	F = D
	ai = ae
U:
	cZ = m.G1
	if E != 0 {
		goto V
	}
	aU = 1
W:
	if aU != 0 {
		goto X
	}
Y:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(B == 3) != 0 {
		goto Z
	}
	aW = E
aa:
	S = aW
e:
	c6 = m.G1
	if c6 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		am = z
		an = aa
		ao = Y
		ap = 0
		goto d
	}
	aj = aX
	goto p
E:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 36
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ay = bR
	N = bJ
	i = bK
	g = bM
	az = bO
	aA = bP
	x = bQ
	O = bL
	P = bN
	goto F
c:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = V
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	aX = 0
	goto f
G:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	B = bY
	goto H
I:
	b0 = m.G0
	aB = b0 - 48
	m.G0 = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ab = aC
	j = aB
	Q = base.B2i32(aC == 6)
	goto J
K:
	if Q == 0 {
		goto ac
	}
	aD = Q
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	C = b3
	y = b2
	R = aD
	goto L
ac:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ac != 6 {
		u = ab
		D = N
		ae = ac
		goto S
	}
	aD = ac
	goto ad
M:
	aE = b4
	goto N
O:
	b5 = m.G1
	aF = 0
	if base.B2i32(b5 == aF)|base.B2i32(B == aF) != 0 {
		goto ae
	}
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
ah:
	goto P
ae:
	m.StepsLeft = f - 1
	Fn1998(m, P, g, y)
	a = m.M
	f = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		T = C
		U = y
		V = R
		W = 0
		goto c
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto ah
Q:
	m.StepsLeft = f - 1
	b9 = Fn1984(m, O, i, y, 0)
	a = m.M
	f = m.StepsLeft
	aG = 1
	ca = m.G1
	if ca == aG {
		T = C
		U = y
		V = R
		W = aG
		goto c
	}
	ad = b9
	goto R
T:
	if u == 7 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b = ce + i
	d = j + 8
	switch u {
	case 0, 11:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8, 9:
		goto ar
	case 10:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	af = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32(u-12) >> (uint(af) % 32))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(u&af<<(uint(af)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cv)
a:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ef = *(*int64)(unsafe.Add(a, uint32(j)+8))
	v = cw
	as = base.F64_convert_i64_s(ef)
at:
	if v == 7 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = cy + g
	e = j + 8
	switch v {
	case 0, 11:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8, 9:
		goto aD
	case 10:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32(v-12) >> (uint(ag) % 32))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(v&ag<<(uint(ag)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cP)
b:
	eJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	at = base.F64_convert_i64_s(eJ)
aF:
	if base.F64_lt(as, at) != 0 {
		goto aG
	}
	if base.F64_gt(as, at) == 0 {
		goto aH
	}
	ah = 1
aI:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cT != 0 {
		goto aJ
	}
	aT = ah
aK:
	S = aT
	goto e
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+28))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV)+6)))
	if uint32(cW) < 2 {
		S = 0
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	E = cY
	F = cX
	ai = v
	goto U
ai:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = cd + i
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	v = ae
	as = base.F64_reinterpret_i64(dN + (dM<<48 | dO<<56 | dP<<40 | dQ<<32 | dR<<24 | dS<<16 | dT<<8))
	goto at
ar:
	cu = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cu)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(u - 8)
	goto a
aq:
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aq = d7 + (d8<<48 | d9<<56 | ea<<40 | eb<<32 | ec<<24 | ed<<16 | ee<<8)
	*(*int64)(unsafe.Add(a, uint32(d))) = aq
	aK = 8
	if aq&4503599627370495 != 0 {
		goto aL
	}
	aL = aK
aM:
	a5 = 9218868437227405312
	if aq&a5 != a5 {
		goto aN
	}
	aM = aL
aO:
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aM)
	goto a
ap:
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	ct = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(d))) = dZ + (d5<<48 | d6<<56 | d4<<40 | d3<<32 | d2<<24 | d1<<16 | d0<<8)
	goto a
ao:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cs = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(d))) = dV | (dX<<16 | dY<<24 | dW<<8) | base.I64_extend_i32_u(cq|cr<<8)<<32
	goto a
an:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cp)
	aJ = 16711935
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(base.I32_rotr(aI, int32(24))&aJ | base.I32_rotr(aI&aJ, int32(8)))
	goto a
am:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	co = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(cl | (cm<<8 | cn<<16))
	goto a
al:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	ck = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(ci | cj<<8)
	goto a
ak:
	dU = int64(*(*int8)(unsafe.Add(a, uint32(b))))
	ch = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(d))) = dU
	goto a
aj:
	cg = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cg)
	goto a
as:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	cf = 1025
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cf)
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	goto a
aL:
	aL = 1
	goto aM
aN:
	aM = aK
	goto aO
au:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = cx + g
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	el = int64(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	em = int64(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	en = int64(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	at = base.F64_reinterpret_i64(eh + (eg<<48 | ei<<56 | ej<<40 | ek<<32 | el<<24 | em<<16 | en<<8))
	goto aF
aD:
	cO = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cO)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(v - 8)
	goto b
aC:
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ar = eB + (eC<<48 | eD<<56 | eE<<40 | eF<<32 | eG<<24 | eH<<16 | eI<<8)
	*(*int64)(unsafe.Add(a, uint32(e))) = ar
	aQ = 8
	if ar&4503599627370495 != 0 {
		goto aP
	}
	aR = aQ
aQ:
	a6 = 9218868437227405312
	if ar&a6 != a6 {
		goto aR
	}
	aS = aR
aS:
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aS)
	goto b
aB:
	et = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	cN = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cN)
	*(*int64)(unsafe.Add(a, uint32(e))) = et + (ez<<48 | eA<<56 | ey<<40 | ex<<32 | ew<<24 | ev<<16 | eu<<8)
	goto b
aA:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	er = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	es = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cM = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(e))) = ep | (er<<16 | es<<24 | eq<<8) | base.I64_extend_i32_u(cK|cL<<8)<<32
	goto b
az:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cJ)
	aP = 16711935
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(base.I32_rotr(aO, int32(24))&aP | base.I32_rotr(aO&aP, int32(8)))
	goto b
ay:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cI = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cI)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(cF | (cG<<8 | cH<<16))
	goto b
ax:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cE = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cE)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(cC | cD<<8)
	goto b
aw:
	eo = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	cB = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(e))) = eo
	goto b
av:
	cA = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cA)
	goto b
aE:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aN
	cz = 1025
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	goto b
aP:
	aR = 1
	goto aQ
aR:
	aS = aQ
	goto aS
aG:
	ah = -1
	goto aI
aJ:
	aT = 0 - ah
	goto aK
V:
	aU = cZ
	goto W
X:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(B == 2) != 0 {
		goto aT
	}
aU:
	c2 = m.G1
	if c2 == 0 {
		goto aV
	}
aW:
	goto Y
aT:
	m.StepsLeft = f - 1
	Fn1998(m, P, g, F)
	a = m.M
	f = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		T = E
		U = F
		V = ai
		W = 2
		goto c
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto aW
Z:
	aV = 1
	m.StepsLeft = f - 1
	c4 = Fn1984(m, O, i, F, aV)
	a = m.M
	f = m.StepsLeft
	c5 = m.G1
	if c5 == aV {
		T = E
		U = F
		V = ai
		W = 3
		goto c
	}
	aW = c4
	goto aa
ab:
	m.G0 = j + 48
	aX = S
	goto f
q:
	m.StepsLeft = f
	return aj
s:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	p = dj + s
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a7 = 48
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	a8 = 56
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	a9 = 40
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	ba = 32
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	bb = 24
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	bc = 16
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	bd = 8
	be = base.F64_reinterpret_i64(eL + (eK<<(uint(a7)%64) | eM<<(uint(a8)%64) | eN<<(uint(a9)%64) | eO<<(uint(ba)%64) | eP<<(uint(bb)%64) | eQ<<(uint(bc)%64) | eR<<(uint(bd)%64)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	q = dk + t
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	bf = base.F64_reinterpret_i64(eT + (eS<<(uint(a7)%64) | eU<<(uint(a8)%64) | eV<<(uint(a9)%64) | eW<<(uint(ba)%64) | eX<<(uint(bb)%64) | eY<<(uint(bc)%64) | eZ<<(uint(bd)%64)))
	if base.F64_lt(be, bf) != 0 {
		goto aX
	}
	if base.F64_gt(be, bf) == 0 {
		goto aY
	}
	ak = 1
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+16))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do != 0 {
		goto a0
	}
	aZ = ak
a1:
	m.StepsLeft = f
	return aZ
aY:
	dp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+28))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+6)))
	al = 0
	X = base.B2i32(uint32(dr) < 2)
	goto t
aX:
	ak = -1
	goto aZ
a0:
	aZ = 0 - ak
	goto a1
u:
	if X != 0 {
		a4 = al
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	du = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = du
	I = dt
	goto v
w:
	a0 = dv
	goto x
y:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(L == 1) != 0 {
		goto a2
	}
a3:
	dy = m.G1
	if dy == 0 {
		goto a4
	}
a5:
	goto z
a2:
	m.StepsLeft = f - 1
	Fn1998(m, K, t, H)
	a = m.M
	f = m.StepsLeft
	a1 = 1
	dx = m.G1
	if dx == a1 {
		am = H
		an = I
		ao = X
		ap = a1
		goto d
	}
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto a5
A:
	a2 = 1
	m.StepsLeft = f - 1
	dA = Fn1984(m, J, s, H, a2)
	a = m.M
	f = m.StepsLeft
	dB = m.G1
	if dB == a2 {
		am = H
		an = I
		ao = X
		ap = 2
		goto d
	}
	a3 = dA
	goto B
D:
	m.StepsLeft = f
	return a4
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a8, a9, ba, bb, bc, n, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var e, c, h, aD, N, aE, aF, O, P, bm, bn, bo, bp, bq, br, bs int32
	var i, bt, bu, aG, aH, W, j, E, bv, bw, Q, bx, aI, by, aJ, aK int32
	var bz, bA, bB, aL, bC, aM, an, bD, o, J, k, l, bE, bF, f, bG int32
	var bH, bI, bJ, bK, bL, bM, F, p, bN, aN, bO, bP, bQ, g, bR, bS int32
	var bT, bU, bV, bW, K, z, bX, aO, bY, ao, bZ, aP, ap, aQ, R, X int32
	var Y, b0, aR, aq, b1, aS, b2, ar, b3, aT, as, G, b4, aU, at, S int32
	var b5, b6, Z, b7, b8, b9, d, ca, aV, aW, cb, cc, cd, aX, aY, aa int32
	var ce, ab, au, av, cf, cg, ch, ci, aZ, a0, aw, T, cj, a1, a2, a3 int32
	var ax, a4, ck, a5, a6, ac, U, ad, cl, cm, cn, A, H, B, C, co int32
	var cp, ae, cq, cr, I, ay, af, ag, ah, ai, cs, ct, cu, aj, az, cv int32
	var cw, cx, V, ak, a7, aA, aB, aC, al, cy, cz, am, cA, cB, cC, cD int32
	var cE, q, r, s, t, u, v, w, x, cF, cG, cH, cI, cJ, cK, y int32
	var cL, cM, cN int32
	var L int64
	D = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	e = l0
	c = l1
	h = l2
	aD = D
	N = D
	aE = D
	aF = D
	O = D
	P = D
l:
	bm = m.G1
	if bm == 2 {
		goto m
	}
	i = D
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	W = aD
	j = aE
	E = aF
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	Q = W
r:
	bx = m.G1
	if Q != 0 {
		goto s
	}
	aI = 1
t:
	if aI != 0 {
		goto u
	}
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	o = Q
	J = N
	k = O
	l = P
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	R = h
	X = o
	Y = J
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	aq = R
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	ar = aq
g:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	as = ar
	G = X
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	at = as
	S = Y
H:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	Z = at
J:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	d = Z
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	au = c
	av = S
N:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 3) != 0 {
		goto O
	}
P:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	aZ = av
R:
	a0 = au
	aw = d
	T = aZ
S:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	a2 = a0
U:
	a3 = a2
	ax = aw
	a4 = T
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	a6 = a3
X:
	ac = a6
	U = ax
	ad = a4
h:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	cn = m.G1
	if cn == 0 {
		goto e
	}
	A = ac
	H = U
	B = G
	C = ad
b:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = H
ab:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
ad:
	I = A
	ay = ae
	af = B
	ag = C
	ah = k
	ai = l
i:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	aj = e
	az = ay
af:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
ah:
	cx = m.G1
	if cx == 0 {
		goto e
	}
	V = aj
	ak = I
	a7 = az
	aA = af
	aB = ag
	aC = ah
	al = ai
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	am = a7
ak:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 7) != 0 {
		goto al
	}
am:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
e:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = bd
	c = bl
	h = be
	aD = bf
	N = bg
	aE = bh
	aF = bi
	O = bj
	P = bk
	goto l
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = x
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 36
	m.StepsLeft = b
	return
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto n
o:
	bu = m.G0
	aG = bu - 32
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+268))
	W = base.B2i32(aH == 0)
	j = aH
	E = aG
	goto p
q:
	if W != 0 {
		I = c
		ay = h
		af = W
		ag = N
		ah = O
		ai = P
		goto i
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	Q = base.B2i32(bw != 1)
	goto r
s:
	aI = bx
	goto t
u:
	by = m.G1
	aJ = 0
	if base.B2i32(by == aJ)|base.B2i32(i == aJ) != 0 {
		goto aq
	}
ar:
	bA = m.G1
	if bA == 0 {
		I = c
		ay = h
		af = Q
		ag = N
		ah = O
		ai = P
		goto i
	}
	goto v
aq:
	aK = 0
	m.StepsLeft = b - 1
	Fn1644(m, e, 16806256, aK)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		q = e
		r = c
		s = h
		t = Q
		u = N
		v = O
		w = P
		x = aK
		goto a
	}
	goto ar
w:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	aM = 12
	an = aL + bC*aM
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(an-4))))
	o = bD
	J = aL
	k = an
	l = an - aM
	goto x
y:
	if o != 0 {
		A = c
		H = h
		B = o
		C = J
		goto b
	}
	if h == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch bF - 6 {
	case 0:
		goto as
	case 1:
		goto at
	default:
		A = c
		H = h
		B = o
		C = J
		goto b
	}
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao | bZ
	aP = k - 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	aQ = ap | ao
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	R = aQ
	X = base.B2i32(ap&1 == 0)
	Y = ap
	goto z
as:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 0 {
		A = c
		H = g
		B = o
		C = J
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bR&223 != 83 {
		K = g
		z = 115
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bS&223 != 84 {
		goto au
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bT&223 != 79 {
		goto av
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bU&223 != 82 {
		goto aw
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bV&223 != 69 {
		goto ax
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bW&223 == 68 {
		goto ay
	}
	K = g + 5
	z = 100
d:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[21]))))
	bY = base.B2i32(z != aO)
	if z != aO {
		A = c
		H = bY
		B = o
		C = z
		goto b
	}
ay:
	ao = 64
	goto j
f:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	bQ = bP - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+36)) = uint16(bQ)
	ao = 32
	goto j
at:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		A = c
		H = f
		B = o
		C = J
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG&223 != 86 {
		F = f
		p = 118
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bH&223 != 73 {
		goto az
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bI&223 != 82 {
		goto aA
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bJ&223 != 84 {
		goto aB
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bK&223 != 85 {
		goto aC
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bL&223 != 65 {
		goto aD
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if bM&223 == 76 {
		goto f
	}
	F = f + 6
	p = 108
c:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[21]))))
	bO = base.B2i32(p != aN)
	if p != aN {
		A = c
		H = bO
		B = o
		C = p
		goto b
	}
	goto f
az:
	F = f + 1
	p = 105
	goto c
aA:
	F = f + 2
	p = 114
	goto c
aB:
	F = f + 3
	p = 116
	goto c
aC:
	F = f + 4
	p = 117
	goto c
aD:
	F = f + 5
	p = 97
	goto c
au:
	K = g + 1
	z = 116
	goto d
av:
	K = g + 2
	z = 111
	goto d
aw:
	K = g + 3
	z = 114
	goto d
ax:
	K = g + 4
	z = 101
	goto d
A:
	if X != 0 {
		ar = R
		goto g
	}
	aR = base.B2i32(R&96 == 0)
	if R&96 == 0 {
		ar = aR
		goto g
	}
	aq = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn1644(m, e, 16911933, 0)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b2 = m.G1
	if b2 == aS {
		q = e
		r = c
		s = aq
		t = X
		u = Y
		v = k
		w = l
		x = aS
		goto a
	}
	goto D
E:
	aT = 0
	as = aT
	G = base.B2i32(c == aT)
	goto F
G:
	if G != 0 {
		ac = c
		U = as
		ad = Y
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = base.B2i32(aU == 60)
	S = aU
	goto H
I:
	if at != 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(e)))
		Z = b6
		goto J
	}
	a0 = c
	aw = c
	T = S
	goto S
K:
	m.StepsLeft = b - 1
	b8 = Fn1603(m, Z, 52)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		q = e
		r = c
		s = Z
		t = G
		u = S
		v = k
		w = l
		x = 2
		goto a
	}
	d = b8
	goto L
M:
	if d == 0 {
		V = e
		ak = c
		a7 = d
		aA = G
		aB = S
		aC = k
		al = l
		goto ai
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	cb = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(cb)
	cc = 173
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cd & 4194824
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aV < aX {
		goto aE
	}
	aa = aW
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(ce)+140))
	if aa <= ab {
		a3 = ab
		ax = d
		a4 = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	au = ab
	av = aa
	goto N
aE:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	aa = aY
	goto aF
O:
	m.StepsLeft = b - 1
	Fn1644(m, e, 16966677, E)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		q = e
		r = au
		s = d
		t = G
		u = av
		v = k
		w = l
		x = 3
		goto a
	}
	goto P
Q:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aZ = ci
	goto R
T:
	a1 = base.B2i32(T&255 == 72)
	if T&255 == 72 {
		ac = a1
		U = aw
		ad = T
		goto h
	}
	a2 = a1
	goto U
W:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k-7))))
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(a5)
	a6 = a5
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2222(m, e, j, l, U)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		q = e
		r = ac
		s = U
		t = G
		u = ad
		v = k
		w = l
		x = 4
		goto a
	}
	goto Z
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cp
	ae = E + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1644(m, e, 16978262, ae)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = e
		r = A
		s = ae
		t = B
		u = C
		v = k
		w = l
		x = 5
		goto a
	}
	goto ad
ae:
	ct = base.B2i32(I == 0)
	if I == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = cu
	az = ct
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1583(m, aj, I)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		q = aj
		r = I
		s = az
		t = af
		u = ag
		v = ah
		w = ai
		x = 6
		goto a
	}
	goto ah
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	am = cz
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1583(m, am, ak)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		q = V
		r = ak
		s = am
		t = aA
		u = aB
		v = aC
		w = al
		x = 7
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn2222(m, V, j, al, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		q = V
		r = ak
		s = am
		t = aA
		u = aB
		v = aC
		w = al
		x = 8
		goto a
	}
	goto e
ao:
	m.G0 = E + 32
	goto ap
}
func Fn2174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bH, bI, bJ, bK, bL, u, bM, bN, bO, bP, bQ, bR, e, f, aN int32
	var aO, r, aP, bS, bT, bU, bV, bW, bX, bY, g, bZ, b0, aQ, b1, b2 int32
	var O, c, y, b3, aR, ai, b4, aS, aT, b5, b6, b7, b8, P, b9, ca int32
	var Q, cb, cc, cd, aU, aj, aV, ak, ce, al, cf, cg, ch, ci, cj, R int32
	var ck, cl, cm, h, am, an, cn, co, cp, cq, cr, cs, ct, ao, cu, aW int32
	var cv, cw, S, cx, cy, cz, cA, cB, aX, cC, aY, ap, cD, aZ, cE, cF int32
	var a0, a1, z, cG, a2, cH, a3, a4, a5, cI, cJ, cK, cL, cM, cN, T int32
	var cO, cP, cQ, a6, a7, cR, aq, cS, a8, cT, ar, cU, cV, as, a9, at int32
	var cW, cX, cY, ba, au, U, cZ, av, c0, c1, c2, c3, c4, V, c5, c6 int32
	var c7, i, aw, ax, c8, c9, da, db, dc, dd, de, ay, df, bb, dg, dh int32
	var W, di, dj, dk, dl, dm, bc, dn, bd, az, do, be, dp, dq, bf, bg int32
	var A, dr, bh, ds, bi, bj, bk, dt, du, dv, dw, dx, dy, X, dz, dA int32
	var dB, bl, dC, aA, dD, bm, B, dE, dF, Y, dG, dH, Z, dI, dJ, dK int32
	var v, dL, dM, dN, C, dO, dP, dQ, s, dR, dS, aa, dT, dU, dV, aB int32
	var dW, dX, dY, aC, dZ, d0, d1, D, d2, bn, aD, d3, d4, ab, d5, d6 int32
	var d7, bo, E, ac, d8, bp, F, G, d9, ea, aE, eb, ec, ed, p, d int32
	var t, ee, ef, eg, eh, ei, ej, ad, ek, aF, el, em, en, eo, ep, H int32
	var eq, er, es, et, eu, ae, I, aG, af, bq, ev, ew, ex, ey, ez, eA int32
	var eB, br, eC, eD, bs, q, bt, eE, bu, aH, eF, bv, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, J, eR, eS, eT, bw, eU, K, eV, eW int32
	var eX, bx, eY, eZ, ag, L, ah, aI, e0, e1, e2, aJ, e3, e4, e5, e6 int32
	var e7, by, e8, bz, aK, e9, fa, fb, bA, bB, N, fc, bC, fd, j, k int32
	var l, n, o, fe, ff, fg, fh, fi, fj, w, fk, fl, fm int32
	var fn, aL, fo, aM, bD, bE, bF, bG int64
	_, _, _ = dX, d0, eg
	x = 0
	bH = m.G1
	if bH == 2 {
		goto o
	}
	e = l0
	f = l1
	aN = x
	aO = x
	r = x
	aP = x
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	g = x
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	O = aN
	c = aO
	y = aP
t:
	b3 = m.G1
	if O != 0 {
		goto u
	}
	aR = 1
v:
	ai = 0
	b4 = m.G1
	if base.B2i32(b4 == ai)|base.B2i32(g == ai) != 0 {
		goto w
	}
	aS = ai
x:
	if aS != 0 {
		goto y
	}
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	P = O
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	Q = P
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	ak = Q
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	aq = ak
H:
	cS = m.G1
	if cS == 0 {
		E = aq
		ac = r
		goto h
	}
	a8 = aq
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	au = a8
	U = r
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	aA = au
M:
	dD = m.G1
	if dD == 0 {
		E = aA
		ac = U
		goto h
	}
	bm = aA
	B = U
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	Y = bm
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	Z = Y
R:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	v = Z
T:
	dL = m.G1
	if dL == 0 {
		goto U
	}
	C = B
V:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	s = v
X:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	aa = C
Z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aB = aa
ab:
	dW = m.G1
	if dW == 0 {
		goto ac
	}
	bn = s
	aD = aB
ad:
	d3 = m.G1
	if d3 == 0 {
		goto ae
	}
	ab = bn
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	bo = ab
ah:
	E = bo
	ac = aD
h:
	d8 = m.G1
	if E != 0 {
		goto ai
	}
	bp = 1
aj:
	if bp == 0 {
		p = e
		d = E
		t = ac
		goto e
	}
	F = E
	G = ac
f:
	d9 = m.G1
	if d9 == 0 {
		goto ak
	}
	aE = e
al:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	ed = m.G1
	if ed == 0 {
		goto b
	}
	p = aE
	d = F
	t = G
e:
	ee = m.G1
	if ee == 0 {
		goto ao
	}
ap:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
ar:
	ei = m.G1
	if ei == 0 {
		goto as
	}
	ad = p
at:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
	K = ad
av:
	eV = m.G1
	if eV == 0 {
		goto aw
	}
	L = f
	ah = d
	aI = t
ax:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
	aJ = K
az:
	e3 = m.G1
	if e3 == 0 {
		goto aA
	}
	aK = aJ
aB:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 11) != 0 {
		goto aC
	}
aD:
	fb = m.G1
	if fb == 0 {
		goto aE
	}
b:
	fd = m.G1
	if fd == 0 {
		goto aF
	}
aG:
	m.StepsLeft = b
	return
o:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bM
	f = bR
	aN = bN
	aO = bO
	r = bP
	aP = bQ
	goto p
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = o
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = y
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	m.StepsLeft = b
	return
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	g = bY
	goto r
s:
	b0 = m.G0
	aQ = b0 - 16
	m.G0 = aQ
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+276))
	O = base.B2i32(b2 == 0)
	c = b1
	y = aQ
	goto t
u:
	aR = b3
	goto v
w:
	aS = aR
	goto x
y:
	aT = 0
	m.StepsLeft = b - 1
	Fn1644(m, e, 16828532, aT)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = e
		k = f
		l = O
		n = r
		o = aT
		goto a
	}
	goto z
A:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	b8 = b7 | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(b8)
	P = base.B2i32(c == 0)
	goto B
C:
	if P != 0 {
		bm = P
		B = r
		goto N
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+332)))
	Q = base.B2i32(143 < uint32(ca))
	goto D
E:
	if Q != 0 {
		a8 = Q
		goto I
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if cc == 0 {
		goto aH
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if aj != 0 {
		F = aj
		G = r
		goto f
	}
	aV = aj
aI:
	ak = aV
	goto F
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+348))
	aU = cd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = aU
	aV = aU
	goto aI
G:
	al = 0
	cf = m.G1
	if cf == 2 {
		goto aJ
	}
	h = c
	aL = 144
	am = al
	an = al
aK:
	cn = m.G1
	if cn == 2 {
		goto aL
	}
	ao = al
aM:
	cu = m.G1
	aW = 0
	if base.B2i32(cu == aW)|base.B2i32(ao == aW) != 0 {
		goto aN
	}
	S = am
aO:
	cx = m.G1
	if cx == 0 {
		goto aP
	}
	ap = an
aQ:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ao == 1) != 0 {
		goto aR
	}
aS:
	cF = m.G1
	if cF == 0 {
		goto aT
	}
c:
	cH = m.G1
	if cH == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = 1
	cR = m.G1
	if cR == a7 {
		j = e
		k = f
		l = ak
		n = r
		o = a7
		goto a
	}
	aq = a6
	goto H
aJ:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fn = *(*int64)(unsafe.Add(a, uint32(R)+4))
	h = ck
	aL = fn
	am = cl
	an = cm
	goto aK
j:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a5
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a4
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	a6 = 0
	goto i
aL:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ao = ct
	goto aM
aN:
	m.StepsLeft = b - 1
	cv = Fn1588(m, aL)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a3 = am
		a4 = an
		a5 = 0
		goto j
	}
	S = cv
	goto aO
aP:
	if S != 0 {
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if cy != 0 {
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if cz != 0 {
		goto c
	}
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < cB {
		goto aV
	}
aW:
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(aX)
	cC = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = cC + 1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if aY == aX {
		goto c
	}
	ap = aY
	goto aQ
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto aW
aR:
	m.StepsLeft = b - 1
	Fn1644(m, ap, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cE = m.G1
	if cE == aZ {
		a3 = S
		a4 = ap
		a5 = aZ
		goto j
	}
	goto aS
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 7
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+164))
	if a1 == 0 {
		goto c
	}
	z = a1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 7
	cG = *(*int32)(unsafe.Add(a, uint32(z)+40))
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = cG + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+164))
	if a2 != 0 {
		z = a2
		goto aX
	}
	goto c
aU:
	a6 = S
	goto i
J:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if ar != 0 {
		goto aY
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+356))
	a9 = 0
	at = base.B2i32(as == a9)
	if at == a9 {
		goto aZ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+352))
	ba = cY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = ba
	au = ba
	U = at
	goto K
aY:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = cV + 1
	p = e
	d = ar
	t = r
	goto e
aZ:
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = cX + 1
	p = e
	d = as
	t = at
	goto e
L:
	av = 0
	c0 = m.G1
	if c0 == 2 {
		goto a0
	}
	i = c
	aM = 144
	aw = av
	ax = av
a1:
	c8 = m.G1
	if c8 == 2 {
		goto a2
	}
	ay = av
a3:
	df = m.G1
	bb = 0
	if base.B2i32(df == bb)|base.B2i32(ay == bb) != 0 {
		goto a4
	}
	W = aw
a5:
	di = m.G1
	if di == 0 {
		goto a6
	}
	az = ax
a7:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ay == 1) != 0 {
		goto a8
	}
a9:
	dq = m.G1
	if dq == 0 {
		goto ba
	}
d:
	ds = m.G1
	if ds == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dC = m.G1
	if dC == 1 {
		j = e
		k = f
		l = au
		n = U
		o = 2
		goto a
	}
	aA = bl
	goto M
a0:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fo = *(*int64)(unsafe.Add(a, uint32(V)+4))
	i = c5
	aM = fo
	aw = c6
	ax = c7
	goto a1
l:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bk
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bj
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	bl = 0
	goto k
a2:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ay = de
	goto a3
a4:
	m.StepsLeft = b - 1
	dg = Fn1588(m, aM)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bi = aw
		bj = ax
		bk = 0
		goto l
	}
	W = dg
	goto a5
a6:
	if W != 0 {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+83)))
	if dj != 0 {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if dk != 0 {
		goto d
	}
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < dm {
		goto bc
	}
bd:
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bc)
	dn = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = dn + 1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bd == bc {
		goto d
	}
	az = bd
	goto a7
bc:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bd
a8:
	m.StepsLeft = b - 1
	Fn1644(m, az, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	be = 1
	dp = m.G1
	if dp == be {
		bi = W
		bj = az
		bk = be
		goto l
	}
	goto a9
ba:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 7
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+164))
	if bg == 0 {
		goto d
	}
	A = bg
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 7
	dr = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = dr + 1
	bh = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if bh != 0 {
		A = bh
		goto be
	}
	goto d
bb:
	bl = W
	goto k
O:
	dF = *(*int32)(unsafe.Add(a, _consts[22]))
	Y = base.B2i32(dF == 0)
	goto P
Q:
	if Y != 0 {
		bn = Y
		aD = B
		goto ad
	}
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = dH
	goto R
S:
	m.StepsLeft = b - 1
	dJ = m.T0[Z].(func(*base.Module, int32) int32)(m, 144)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = e
		k = f
		l = Z
		n = B
		o = 3
		goto a
	}
	v = dJ
	goto T
U:
	dM = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(dM) <= 143 {
		goto bf
	}
bg:
	bD = *(*int64)(unsafe.Add(a, _consts[26]))
	if bD <= 0 {
		goto g
	}
	bE = base.I64_extend_i32_s(v)
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	if bD-bE <= bF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
g:
	dN = *(*int32)(unsafe.Add(a, _consts[23]))
	C = dN
	goto V
bf:
	*(*int32)(unsafe.Add(a, _consts[25])) = 144
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[28])) = 1
	bG = *(*int64)(unsafe.Add(a, _consts[29]))
	if bG == 0 {
		goto g
	}
	if bF < bG-bE {
		goto g
	}
	F = v
	G = B
	goto f
W:
	m.StepsLeft = b - 1
	dP = m.T0[C].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = e
		k = f
		l = v
		n = C
		o = 4
		goto a
	}
	s = dP
	goto X
Y:
	if s == 0 {
		F = s
		G = C
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, _consts[30]))
	aa = dS
	goto Z
aa:
	m.StepsLeft = b - 1
	dU = m.T0[aa].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = e
		k = f
		l = s
		n = aa
		o = 5
		goto a
	}
	aB = dU
	goto ab
ac:
	dX = 18703064
	dY = *(*int32)(unsafe.Add(a, _consts[27]))
	aC = dY + aB
	*(*int32)(unsafe.Add(a, _consts[27])) = aC
	dZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(dZ) < uint32(aC) {
		goto bi
	}
bj:
	d0 = 18703100
	d1 = *(*int32)(unsafe.Add(a, _consts[32]))
	D = d1 + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	d2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(D) <= uint32(d2) {
		p = e
		d = s
		t = D
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = D
	p = e
	d = s
	t = D
	goto e
bi:
	*(*int32)(unsafe.Add(a, _consts[31])) = aC
	goto bj
ae:
	d4 = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = d4
	goto af
ag:
	m.StepsLeft = b - 1
	d6 = m.T0[ab].(func(*base.Module, int32) int32)(m, 144)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = e
		k = f
		l = ab
		n = aD
		o = 6
		goto a
	}
	bo = d6
	goto ah
ai:
	bp = d8
	goto aj
ak:
	ea = base.B2i32(f == 0)
	if f == 0 {
		goto b
	}
	aE = ea
	goto al
am:
	m.StepsLeft = b - 1
	Fn1783(m, c, f)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = aE
		k = f
		l = F
		n = G
		o = 7
		goto a
	}
	goto an
ao:
	base.MemoryFill(m, d, int32(0), int32(144))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto ap
aq:
	m.StepsLeft = b - 1
	eg = Fn2252(m, p, 1140, d)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = p
		k = f
		l = d
		n = t
		o = 8
		goto a
	}
	goto ar
as:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if ej != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	ad = d + 104
	goto at
au:
	aF = 0
	el = m.G1
	if el == 2 {
		goto bk
	}
	ae = 40
	I = ad
	aG = 16834123
	af = y
	bq = aF
bl:
	ev = m.G1
	if ev == 2 {
		goto bm
	}
	br = aF
bn:
	eC = m.G1
	if eC == 0 {
		goto bo
	}
	q = bq
	bt = aF
bp:
	eE = m.G1
	if eE == 0 {
		goto bq
	}
	aH = ae
br:
	eF = m.G1
	bv = 0
	if base.B2i32(eF == bv)|base.B2i32(br == bv) != 0 {
		goto bs
	}
bt:
	eH = m.G1
	if eH == 0 {
		goto bu
	}
m:
	eK = m.G1
	if eK == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eU = m.G1
	if eU == 1 {
		j = ad
		k = f
		l = d
		n = t
		o = 9
		goto a
	}
	K = bw
	goto av
bk:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	er = *(*int32)(unsafe.Add(a, uint32(H)+4))
	es = *(*int32)(unsafe.Add(a, uint32(H)+8))
	et = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ae = eq
	I = er
	aG = es
	af = et
	bq = eu
	goto bl
bw:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = q
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	bw = 0
	goto n
bm:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	br = eB
	goto bn
bo:
	eD = m.G0
	bs = eD - 32
	m.G0 = bs
	q = bs
	bt = base.B2i32(ae <= 0)
	goto bp
bq:
	if bt != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bu
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = I
	aH = q + 8
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1592(m, aH, aG, af)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bw
	}
	goto bt
bu:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(I+eI))) = uint8(eJ)
	goto m
bv:
	m.G0 = q + 32
	bw = I
	goto n
aw:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(eW)
	eX = 663
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = f
	bx = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bx
	eY = 151
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 48
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(eZ)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	L = bx
	ah = ag + 40
	aI = ag
	goto ax
ay:
	m.StepsLeft = b - 1
	e1 = Fn1817(m, ah, K, L)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = K
		k = L
		l = ah
		n = aI
		o = 10
		goto a
	}
	aJ = e1
	goto az
aA:
	if aJ != L {
		goto b
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if e4 != 0 {
		goto b
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if e5 != 0 {
		goto b
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < e7 {
		goto bx
	}
by:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(by)
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = e8 + 1
	bz = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if bz == by {
		goto b
	}
	aK = bz
	goto aB
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto by
aC:
	m.StepsLeft = b - 1
	Fn1644(m, aK, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = aK
		k = L
		l = ah
		n = aI
		o = 11
		goto a
	}
	goto aD
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 7
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+164))
	if bB == 0 {
		goto b
	}
	N = bB
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 7
	fc = *(*int32)(unsafe.Add(a, uint32(N)+40))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = fc + 1
	bC = *(*int32)(unsafe.Add(a, uint32(N)+164))
	if bC != 0 {
		N = bC
		goto bz
	}
	goto b
aF:
	m.G0 = y + 16
	goto aG
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cS, cT, cU, cV, cW, e, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, aB, aC, ad, aV, aW, aX, bI, bJ, aY, aZ, a0 int32
	var bK, a1, a2, db, dc, dd, de, df, dg, dh, a3, di, dj, bL, dk, dl int32
	var aD, a4, a5, dm, bM, dn, bN, bO, bP, bQ, f, h, p, j, a6, a7 int32
	var bR, c, bS, n, ae, i, q, v, o, do, bT, aE, k, dp, D, a8 int32
	var bU, bV, bW, dq, bX, dr, bY, bZ, a9, ds, af, ba, d, dt, du, bb int32
	var b0, aF, ag, aG, b1, bc, bd, b2, dv, aH, be, aI, b3, b4, b5, dw int32
	var b6, ah, ai, b7, dx, dy, aj, b8, dz, dA, dB, b9, ca, aJ, aK, cb int32
	var aL, cc, bf, bg, dC, A, s, dD, dE, bh, cd, t, dF, dG, bi, ce int32
	var cf, cg, ch, bj, aM, ci, dH, bk, cj, ck, cl, bl, bm, E, aN, dI int32
	var cm, dJ, dK, dL, ak, bn, bo, dM, cn, u, w, x, y, dN, dO, dP int32
	var dQ, co, dR, aO, dS, dT, cp, bp, bq, aP, cq, br, cr, dU, F, r int32
	var cs, bs, bt, z, G, dV, bu, dW, ct, cu, cv, bv, H, I, dX, dY int32
	var aQ, dZ, d0, d1, aR, d2, d3, aS, d4, aT, d5, d6, d7, cw, cx, d8 int32
	var cy, cz, cA, d9, cB, bw, bx, ea, by, bz, bA, eb, J, K, L, B int32
	var N, O, P, ec, Q, R, C, S, T, U, al, V, W, X, Y, Z int32
	var aa, ed, cC, aU, cD, cE, cF, cG, cH, cI, bB, bC, bD, cJ, bE, cK int32
	var bF, cL, cM, cN, bG, cO, cP, cQ, ee, ef, eg, cR, ab, ac, eh, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, ei, ej int32
	var ek, el, em, en, g, eo, ep, eq int32
	var bH int64
	l = 0
	cS = m.G1
	if cS == 2 {
		goto l
	}
	aB = l0
	aC = l1
	ad = l2
	aV = l3
	aW = l
	aX = l
	bI = l
	bJ = l
	aY = l
	aZ = l
	a0 = l
	bK = l
	a1 = l
	a2 = l
m:
	db = m.G1
	if db == 2 {
		goto n
	}
	a3 = l
o:
	di = m.G1
	if di == 0 {
		goto p
	}
	aD = bI
	a4 = bJ
	a5 = bK
q:
	dm = m.G1
	if dm == 0 {
		goto r
	}
	bN = aD
	bO = aZ
	bP = a1
	bQ = a2
s:
	f = aB
	h = aC
	p = ad
	j = aV
	a6 = aW
	a7 = aX
	bR = bN
	c = a4
	bS = aY
	n = bO
	ae = a0
	i = a5
	q = a3
	v = bP
	o = bQ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	if do == 0 {
		goto u
	}
	aE = bR
	k = bS
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	af = a6
	ba = a7
	d = aE
x:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	cc = af
	bf = ba
	bg = ae
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	bl = f
	bm = cc
	E = bf
	aN = bg
B:
	dI = m.G1
	cm = 0
	if base.B2i32(dI == cm)|base.B2i32(q == cm) != 0 {
		goto C
	}
D:
	dK = m.G1
	if dK == 0 {
		goto E
	}
	u = bl
	w = bm
	x = E
	y = aN
a:
	dN = m.G1
	if dN == 0 {
		goto F
	}
G:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
	aO = d
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	cp = u
	bp = h
	bq = w
	aP = x
	cq = aO
	br = k
	cr = y
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	F = cp
	r = bp
	cs = bq
	bs = aP
	bt = cq
	z = br
	G = cr
M:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	ct = cs
	cu = bs
	cv = bt
O:
	bv = ct
	H = cu
	I = cv
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto Q
	}
	aQ = bv
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	aR = aQ
T:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	aS = aR
V:
	d4 = m.G1
	if d4 == 0 {
		goto W
	}
	aT = aS
X:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(q == 3) != 0 {
		goto Y
	}
	cw = aT
Z:
	cx = cw
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	cz = cx
ac:
	cA = cz
ad:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	by = cA
	bz = H
	bA = I
af:
	eb = m.G1
	if eb == 0 {
		Q = F
		R = r
		C = p
		S = j
		T = by
		U = bz
		al = bA
		V = c
		W = z
		X = G
		Y = i
		Z = q
		aa = o
		goto e
	}
	J = F
	K = r
	L = by
	B = bz
	N = bA
	O = z
	P = G
b:
	ec = m.G1
	if ec == 0 {
		goto ag
	}
ah:
	Q = J
	R = K
	C = p
	S = j
	T = L
	U = B
	al = N
	V = c
	W = O
	X = P
	Y = i
	Z = q
	aa = o
e:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	cF = al
	cG = n
	cH = v
aj:
	cI = Q
	bB = R
	bC = C
	bD = S
	cJ = T
	bE = U
	cK = cF
	bF = V
	cL = W
	cM = cG
	cN = X
	bG = Y
	cO = Z
	cP = cH
	cQ = aa
ak:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(cO == 4) != 0 {
		goto al
	}
	cR = bE
am:
	ab = cR
	ac = bF
c:
	eh = m.G1
	if eh == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 56
	cW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = cX
	aC = da
	ad = cY
	aV = cZ
	aW = c0
	aX = c1
	bI = c2
	bJ = c3
	aY = c4
	aZ = c5
	a0 = c6
	bK = c7
	a1 = c8
	a2 = c9
	goto m
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aA
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = az
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 56
	m.StepsLeft = b
	return 0
n:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a3 = dh
	goto o
p:
	dj = m.G0
	bL = dj - 48
	m.G0 = bL
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	aD = base.B2i32(dl <= 0)
	a4 = bL
	a5 = dk
	goto q
r:
	if aD != 0 {
		cI = aB
		bB = aC
		bC = ad
		bD = aV
		cJ = aW
		bE = aX
		cK = aD
		bF = a4
		cL = aY
		cM = aZ
		cN = a0
		bG = a5
		cO = a3
		cP = a1
		cQ = a2
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = bM
	bO = ad + 8
	bP = 0
	bQ = dn
	goto s
u:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = base.B2i32(bT == 0)
	k = bT
	goto v
w:
	if aE != 0 {
		Q = f
		R = h
		C = p
		S = j
		T = a6
		U = a7
		al = aE
		V = c
		W = k
		X = ae
		Y = i
		Z = q
		aa = o
		goto e
	}
	D = k
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bU = base.B2i32(a8&532480 == 0)
	if a8&532480 == 0 {
		goto h
	}
	bV = 0
	bW = base.B2i32(a8&524288 == bV)
	if bW == bV {
		goto ap
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	dr = base.B2i32(bX != 114)
	if bX != 114 {
		goto h
	}
	bY = dr
	bZ = D + 12
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if a9 != 0 {
		D = a9
		goto ao
	}
	Q = f
	R = h
	C = p
	S = j
	T = bU
	U = bY
	al = a9
	V = c
	W = k
	X = ae
	Y = i
	Z = q
	aa = o
	goto e
h:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	af = bU
	ba = base.B2i32(ds == 71)
	d = D
	goto x
ap:
	dq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bY = bW
	bZ = dq + 8
	goto aq
y:
	if ba != 0 {
		aL = af
		goto f
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if du != 60 {
		aL = af
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if b0 <= 0 {
		aL = af
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = ae
	aG = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = bb + 8 + aG<<4
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+9)))
	bd = bc & 3
	if bd != 0 {
		aJ = bd
		aK = ag
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto as
	}
	dv = base.B2i32(aF == 0)
	if aF == 0 {
		aJ = dv
		aK = ag
		goto g
	}
	aH = aF
	be = b2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == b3 {
		goto au
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[21]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[21]))))
	dw = base.B2i32(b4 != b5)
	if b4 != b5 {
		aJ = aH
		aK = dw
		goto g
	}
av:
	b6 = 1
	aH = aH + b6
	be = be + b6
	goto at
f:
	cc = aL
	bf = d
	bg = 1
	goto z
aw:
	aL = aJ
	goto f
g:
	cb = aG + 1
	if b0 != cb {
		ag = aK
		aG = cb
		goto ar
	}
	goto aw
i:
	ai = aG + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	dx = base.B2i32(uint32(b7) < 2)
	if uint32(b7) < 2 {
		J = f
		K = h
		L = dx
		B = ai
		N = d
		O = k
		P = ah
		goto b
	}
	dy = base.B2i32(bc&256 == 0)
	if bc&256 == 0 {
		J = f
		K = h
		L = dy
		B = ai
		N = d
		O = k
		P = ah
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bb+ai<<4-8)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	dz = base.B2i32(b8 != 168)
	if b8 != 168 {
		J = f
		K = h
		L = aj
		B = ai
		N = d
		O = dz
		P = ah
		goto b
	}
	dA = 168
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dB
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+32)))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ca
	J = f
	K = h
	L = ca
	B = ai
	N = d
	O = b9
	P = ah
	goto b
as:
	if aF == 0 {
		ah = ag
		goto i
	}
	aJ = bd
	aK = ag
	goto g
au:
	if aI != 0 {
		goto av
	}
	ah = aI
	goto i
A:
	A = bf
	s = bg
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if dD&8 != 0 {
		aM = A
		goto j
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bh = dE - 173
	switch bh {
	case 0:
		goto ay
	case 1:
		cf = bh
		cg = A
		goto k
	default:
		u = f
		w = bh
		x = A
		y = s
		goto a
	}
j:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	if ci != 0 {
		u = f
		w = ci
		x = aM
		y = s
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	bk = s * dH
	cj = base.B2i32(4294901760 < uint32(bk-65536))
	if 4294901760 < uint32(bk-65536) {
		J = f
		K = h
		L = cj
		B = bk
		N = d
		O = k
		P = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	ck = 1
	cl = v + ck
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	bl = cl
	bm = cj
	E = ck
	aN = s
	goto B
az:
	u = f
	w = cf
	x = bj
	y = ch
	goto a
k:
	ch = 0 - s
	bj = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	if bj != 0 {
		A = bj
		s = ch
		goto ax
	}
	goto az
ay:
	cd = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	dF = base.B2i32(t == 0)
	if t == 0 {
		u = f
		w = dF
		x = t
		y = s
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if dG&8 != 0 {
		aM = t
		goto j
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi == 173 {
		cd = t
		goto aA
	}
	ce = base.B2i32(bi != 174)
	if bi != 174 {
		u = f
		w = ce
		x = t
		y = s
		goto a
	}
	cf = ce
	cg = t
	goto k
C:
	m.StepsLeft = b - 1
	Fn1644(m, i, 16903984, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		am = bl
		an = h
		ao = p
		ap = j
		aq = bm
		ar = E
		as = d
		at = c
		au = k
		av = n
		aw = aN
		ax = i
		ay = v
		az = o
		aA = 0
		goto d
	}
	goto D
E:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = d
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bn&81920 != 0 {
		ab = E
		ac = c
		goto c
	}
	if bn&3 == 0 {
		goto aC
	}
aD:
	cn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cn != 0 {
		ak = cn
		goto aB
	}
	ab = E
	ac = c
	goto c
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	dM = base.B2i32(0 < bo)
	if 0 < bo {
		cp = dM
		bp = bo
		bq = bn
		aP = E
		cq = ak
		br = dL
		cr = aN
		goto K
	}
	goto aD
F:
	dO = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(dO)
	goto G
H:
	m.StepsLeft = b - 1
	dQ = Fn2221(m, u, k)
	a = m.M
	b = m.StepsLeft
	co = 1
	dR = m.G1
	if dR == co {
		am = u
		an = h
		ao = p
		ap = j
		aq = w
		ar = x
		as = d
		at = c
		au = k
		av = n
		aw = y
		ax = i
		ay = v
		az = o
		aA = co
		goto d
	}
	aO = dQ
	goto I
J:
	dT = base.B2i32(aO == 0)
	if aO == 0 {
		F = u
		r = h
		cs = w
		bs = x
		bt = dT
		z = k
		G = y
		goto M
	}
	ab = 1
	ac = c
	goto c
L:
	if bq&1073741824 != 0 {
		ab = aP
		ac = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(br)+68)) = bp
	ab = aP
	ac = c
	goto c
N:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dW <= 0 {
		Q = F
		R = r
		C = p
		S = j
		T = bu
		U = bs
		al = bt
		V = c
		W = z
		X = G
		Y = i
		Z = q
		aa = o
		goto e
	}
	ct = bu
	cu = 0
	cv = 8
	goto O
Q:
	dY = *(*int32)(unsafe.Add(a, uint32(bv+I)))
	aQ = dY
	goto R
S:
	m.StepsLeft = b - 1
	d0 = Fn2391(m, 0, z, aQ, -1)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		am = F
		an = r
		ao = p
		ap = j
		aq = aQ
		ar = H
		as = I
		at = c
		au = z
		av = n
		aw = G
		ax = i
		ay = v
		az = o
		aA = 2
		goto d
	}
	aR = d0
	goto T
U:
	if aR != 0 {
		cA = aR
		goto ad
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	aS = base.B2i32(d3 == 0)
	goto V
W:
	if aS != 0 {
		cx = aS
		goto aa
	}
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1123
	aT = c + 16
	goto X
Y:
	m.StepsLeft = b - 1
	d6 = Fn1763(m, aT, z)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		am = F
		an = r
		ao = p
		ap = j
		aq = aT
		ar = H
		as = I
		at = c
		au = z
		av = n
		aw = G
		ax = i
		ay = v
		az = o
		aA = 3
		goto d
	}
	cw = d6
	goto Z
ab:
	cy = H + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(cy)
	cz = cy
	goto ac
ae:
	cB = I + 16
	bw = H + 1
	bx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if bw < ea {
		bv = bx
		H = bw
		I = cB
		goto P
	}
	by = bx
	bz = bw
	bA = cB
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(B)
	goto ah
ai:
	cC = n + 16
	aU = v + 1
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	cE = base.B2i32(aU < cD)
	if aU < cD {
		f = Q
		h = R
		p = C
		j = S
		a6 = T
		a7 = U
		bR = cE
		c = V
		bS = W
		n = cC
		ae = X
		i = Y
		q = Z
		v = aU
		o = aa
		goto t
	}
	cF = cE
	cG = cC
	cH = aU
	goto aj
al:
	m.StepsLeft = b - 1
	ef = Fn2431(m, bG, bB, bC, bD)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		am = cI
		an = bB
		ao = bC
		ap = bD
		aq = cJ
		ar = bE
		as = cK
		at = bF
		au = cL
		av = cM
		aw = cN
		ax = bG
		ay = cP
		az = cQ
		aA = 4
		goto d
	}
	cR = ef
	goto am
an:
	m.G0 = ac + 48
	m.StepsLeft = b
	return ab
}
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cp, cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var P, F, Z, be, bf, aa, ab, ac, ad, cD, cE, cF, cG, cH, cI, cJ int32
	var d, cK, cL, bg, ae, c, cM, cN, af, cO, bh, bi, cP, cQ, bj, cR int32
	var ag, cS, cT, cU, ah, cV, bk, Q, R, bl, G, H, I, f, cW, cX int32
	var A, cY, cZ, ai, c0, ay, c1, c2, bm, c3, c4, c5, az, c6, aj, J int32
	var c7, c8, ak, c9, da, db, aA, dc, dd, de, df, dg, bn, bo, bp, aB int32
	var dh, di, al, dj, dk, dl, g, h, bq, dm, am, dn, do, aC, br, dp int32
	var S, T, dq, bs, dr, bt, ds, dt, du, dv, dw, aD, dx, dy, dz, K int32
	var aE, aF, dA, dB, dC, dD, dE, dF, dG, dH, bu, bv, dI, dJ, bw, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, aG, dS, dT, dU, dV, dW, dX, dY, an int32
	var ao, dZ, bx, by, bz, y, ap, aq, d0, bA, bB, d1, aH, bC, aI, aJ int32
	var aK, aL, d2, bD, d3, d4, bE, d5, d6, bF, e, aM, aN, i, d7, bG int32
	var aO, B, d8, d9, ea, bH, bI, bJ, bK, aP, aQ, aR, eb, ec, ed, ee int32
	var ef, eg, bL, eh, ei, ar, as, ej, ek, el, em, en, eo, ep, eq, bM int32
	var er, es, bN, et, eu, ev, ew, ex, ey, ez, eA, bO, eB, eC, eD, aS int32
	var eE, bP, L, j, w, eF, eG, eH, U, eI, bQ, eJ, bR, eK, eL, eM int32
	var eN, eO, aT, eP, eQ, eR, N, aU, aV, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, bS, bT, e0, e1, bU, e2, e3, e4, e5, e6, e7, e8, e9, aW, fa int32
	var fb, fc, fd, fe, ff, bV, fg, bW, fh, bX, bY, bZ, C, fi, fj, at int32
	var fk, fl, fm, b0, au, b1, V, W, X, fn, fo, b2, fp, fq, fr, fs int32
	var ft, aX, fu, fv, fw, O, aY, aZ, fx, fy, fz, fA, fB, fC, fD, fE int32
	var b3, b4, fF, fG, b5, fH, fI, fJ, fK, fL, fM, fN, fO, a0, fP, fQ int32
	var fR, fS, fT, a1, a2, a3, a4, a5, a6, a7, fU, fV, fW, a8, b6, b7 int32
	var b8, b9, ca, cb, fX, cc, fY, fZ, a9, f0, f1, f2, f3, k, l, n int32
	var o, p, q, r, s, f4, f5, f6, f7, f8, f9, v, ga, gb, gc int32
	var gd, ba, cd, bb, ce, ge, cf, av, bc, aw, cg, ch, x, gf, ci, cj int64
	var ck, D, cl, gg, E, cm, bd, gh, ax, cn, Y, co, t int64
	_, _ = dd, df
	z = 0
	cp = m.G1
	if cp == 2 {
		goto l
	}
	P = l0
	F = l1
	Z = l2
	be = z
	bf = z
	aa = z
	ab = z
	ac = z
	ad = z
	ba = 0
m:
	cD = m.G1
	if cD == 2 {
		goto n
	}
	d = z
o:
	cK = m.G1
	if cK == 0 {
		goto p
	}
	ae = be
	c = bf
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	af = P
s:
	cO = m.G1
	bh = 0
	if base.B2i32(cO == bh)|base.B2i32(d == bh) != 0 {
		goto t
	}
	bj = af
u:
	cR = m.G1
	if cR == 0 {
		goto b
	}
	ag = bj
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	ah = ae
	bb = ba
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	bk = ad
z:
	Q = ag
	R = Z
	bl = ah
	G = aa
	H = ab
	I = ac
	f = bk
	ce = bb
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto B
	}
	A = bl
	av = ce
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	ai = Q
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	bm = ai
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	aj = bm
	J = R
	aw = av
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ak = aj
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	aA = A
M:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	bo = ak
O:
	bp = bo
	aB = aA
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	al = bp
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	dl = m.G1
	if dl == 0 {
		goto b
	}
	g = al
	h = J
	bq = aB
	cg = aw
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	am = bq
	x = cg
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	S = am
	T = G
Y:
	dq = m.G1
	if T != 0 {
		goto Z
	}
	bs = 1
aa:
	if bs != 0 {
		goto ab
	}
ac:
	dX = m.G1
	if dX == 0 {
		goto ad
	}
	ck = x
ae:
	an = S
	ao = T
	D = ck
d:
	dZ = m.G1
	if dZ == 0 {
		goto af
	}
	y = an
	ap = ao
	aq = H
ag:
	d0 = m.G1
	if d0 == 0 {
		goto ah
	}
	aJ = ap
	aK = aq
	aL = I
ai:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bE = aL
ak:
	d5 = m.G1
	if d5 == 0 {
		goto al
	}
	bF = y
am:
	e = bF
	aM = aJ
	aN = aK
	i = bE
f:
	d7 = m.G1
	if d7 == 0 {
		goto an
	}
	aO = aM
	B = aN
ao:
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	aQ = aO
	aR = B
aq:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 6) != 0 {
		goto ar
	}
	bP = aQ
as:
	L = e
	j = aR
	w = bP
c:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
au:
	eH = m.G1
	if eH == 0 {
		goto av
	}
	U = L
	E = D
aw:
	eI = m.G1
	if U != 0 {
		goto ax
	}
	bQ = 1
ay:
	if bQ != 0 {
		goto az
	}
aA:
	ff = m.G1
	if ff == 0 {
		goto aB
	}
	bX = U
	bY = w
aC:
	bZ = bX
	C = bY
aD:
	fi = m.G1
	if fi == 0 {
		goto aE
	}
	at = bZ
aF:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
aH:
	fm = m.G1
	if fm == 0 {
		goto aI
	}
	V = h
	W = at
	X = f
aJ:
	fn = m.G1
	if fn == 0 {
		goto aK
	}
	ax = E
aL:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 10) != 0 {
		goto aM
	}
aN:
	fT = m.G1
	if fT == 0 {
		a8 = g
		b6 = V
		b7 = W
		b8 = C
		b9 = j
		ca = i
		cb = X
		co = ax
		goto aO
	}
	a1 = g
	a2 = V
	a3 = W
	a4 = C
	a5 = j
	a6 = i
	a7 = X
	Y = ax
g:
	fU = m.G1
	if fU == 0 {
		goto aP
	}
aQ:
	a8 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
	cb = a7
	co = Y
aO:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
aS:
	fZ = m.G1
	if fZ == 0 {
		goto aT
	}
b:
	f3 = m.G1
	if f3 == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 44
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gd = *(*int64)(unsafe.Add(a, uint32(u)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = cu
	F = cC
	Z = cv
	be = cw
	bf = cx
	aa = cy
	ab = cz
	ac = cB
	ad = cA
	ba = gd
	goto m
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = s
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = q
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 44
	m.StepsLeft = b
	return
n:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	d = cJ
	goto o
p:
	cL = m.G0
	bg = cL - 128
	m.G0 = bg
	ae = base.B2i32(F&1 == 0)
	c = bg
	goto q
r:
	if ae != 0 {
		ag = P
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 1
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	af = cN
	goto s
t:
	bi = 1
	m.StepsLeft = b - 1
	cP = Fn1648(m, af, 16800377, -1, bi, -1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bi {
		k = af
		l = Z
		n = ae
		o = aa
		p = ab
		q = ac
		r = ad
		t = ba
		s = 0
		goto a
	}
	bj = cP
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	cT = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(cT)
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cU)
	ah = base.B2i32(F <= 0)
	bb = cd
	goto x
y:
	if ah != 0 {
		a1 = ag
		a2 = Z
		a3 = ah
		a4 = aa
		a5 = ab
		a6 = ac
		a7 = ad
		Y = bb
		goto g
	}
	bk = 0
	goto z
B:
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	ge = int64(*(*uint16)(unsafe.Add(a, uint32(cX)+16)))
	cf = int64(1) << (uint(ge) % 64) & 1125899907104772
	A = base.B2i32(cf != 0)
	av = cf
	goto C
D:
	if A != 0 {
		g = Q
		h = R
		bq = A
		cg = av
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	ai = cZ
	goto E
F:
	ay = 1
	m.StepsLeft = b - 1
	c1 = Fn1648(m, ai, 16913708, -1, ay, -1)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == ay {
		k = ai
		l = R
		n = A
		o = G
		p = H
		q = I
		r = f
		t = av
		s = ay
		goto a
	}
	bm = c1
	goto G
H:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if c4 != 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = c5 - 8
	bc = *(*int64)(unsafe.Add(a, uint32(az)))
	if !(2 <= uint64(bc)) {
		c6 = *(*int32)(unsafe.Add(a, _consts[22]))
		aj = base.B2i32(c6 == 0)
		J = az
		aw = bc
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = bc - 1
	goto b
J:
	if aj != 0 {
		bp = aj
		aB = A
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[30]))
	ak = c8
	goto K
L:
	m.StepsLeft = b - 1
	da = m.T0[ak].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		k = ak
		l = J
		n = A
		o = G
		p = H
		q = I
		r = f
		t = aw
		s = 2
		goto a
	}
	aA = da
	goto M
N:
	dd = 18703064
	de = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = de - aA
	df = 18703100
	dg = *(*int32)(unsafe.Add(a, _consts[32]))
	bn = dg - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bn
	bo = bn
	goto O
Q:
	di = *(*int32)(unsafe.Add(a, _consts[34]))
	al = di
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		k = al
		l = J
		n = aB
		o = G
		p = H
		q = I
		r = f
		t = aw
		s = 3
		goto a
	}
	goto T
V:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	am = base.B2i32(ch == 0)
	x = ch
	goto W
X:
	if am != 0 {
		an = am
		ao = G
		D = x
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = do + base.I32_wrap_i64(x)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aC-1))))
	dp = base.B2i32(br&223 == 91)
	if br&223 == 91 {
		an = aC
		ao = dp
		D = x
		goto d
	}
	gf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = aC
	T = base.B2i32(uint64(x) < uint64(gf))
	goto Y
Z:
	bs = dq
	goto aa
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 4) != 0 {
		goto aW
	}
aX:
	dW = m.G1
	if dW == 0 {
		an = S
		ao = T
		D = x
		goto d
	}
	goto ac
aW:
	bt = 0
	ds = m.G1
	if ds == 2 {
		goto aY
	}
	K = c
	aE = 44
	aF = bt
aZ:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto a0
	}
	bu = bt
a1:
	if base.B2i32(dA == 0)|base.B2i32(bu == 0) != 0 {
		goto a2
	}
	bw = aF
a3:
	dK = m.G1
	if bw|dK == 0 {
		goto a4
	}
h:
	dV = m.G1
	if dV == 1 {
		k = g
		l = h
		n = S
		o = T
		p = H
		q = I
		r = f
		t = x
		s = 4
		goto a
	}
	goto aX
aY:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	dy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	K = dx
	aE = dy
	aF = dz
	goto aZ
a5:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = K
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto h
a0:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bu = dH
	goto a1
a2:
	bv = 1
	m.StepsLeft = b - 1
	dI = Fn2129(m, K, bv)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bv {
		goto a5
	}
	bw = dI
	goto a3
a4:
	ci = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ci + 1
	dL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*uint8)(unsafe.Add(a, uint32(dL+base.I32_wrap_i64(ci)))) = uint8(aE)
	goto h
ad:
	cj = x + 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cj
	dY = 44
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dY)
	ck = cj
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	bz = 514
	y = bx
	ap = by
	aq = base.B2i32(by&bz != bz)
	goto ag
ah:
	if aq != 0 {
		aH = aq
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	bB = base.B2i32(bA != 1)
	if bA != 1 {
		aH = bB
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	e = y
	aM = ap
	aN = bB
	i = d1
	goto f
i:
	bC = 0
	aI = ap & 1
	if aI != 0 {
		e = y
		aM = aI
		aN = aH
		i = bC
		goto f
	}
	aJ = aI
	aK = aH
	aL = bC
	goto ai
aj:
	bD = 1
	m.StepsLeft = b - 1
	d3 = Fn1596(m, y, bD)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bD {
		k = g
		l = h
		n = y
		o = aJ
		p = aK
		q = aL
		r = f
		t = D
		s = 5
		goto a
	}
	bE = d3
	goto ak
al:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = d6
	goto am
an:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	aO = base.B2i32(bG&2 == 0)
	B = bG
	goto ao
ap:
	if aO != 0 {
		goto a6
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if d9 == 1 {
		ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
		L = e
		j = B
		w = ea
		goto c
	}
a6:
	if B&16 != 0 {
		goto a7
	}
	bK = 0
	aP = B & 1
	if aP != 0 {
		L = e
		j = aP
		w = bK
		goto c
	}
	aQ = bK
	aR = aP
	goto aq
a7:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = base.B2i32(B&1024 == 0)
	if B&1024 == 0 {
		L = e
		j = bI
		w = bH
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	L = bJ
	j = bI
	w = bH + bJ
	goto c
ar:
	ec = m.G1
	if ec == 2 {
		goto a8
	}
	ar = e
	as = 1
a9:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto ba
	}
	bM = 0
bb:
	if base.B2i32(ej == 0)|base.B2i32(bM == 0) != 0 {
		goto bc
	}
	bN = as
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eE = m.G1
	if eE == 1 {
		k = g
		l = h
		n = e
		o = aQ
		p = aR
		q = i
		r = f
		t = D
		s = 6
		goto a
	}
	bP = aS
	goto as
a8:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bL)))
	ei = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ar = eh
	as = ei
	goto a9
bf:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ar
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = as
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	aS = 0
	goto e
ba:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bM = eq
	goto bb
bc:
	m.StepsLeft = b - 1
	er = Fn1596(m, ar, as)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto bf
	}
	bN = er
	goto bd
be:
	if bN != 0 {
		eu = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		aS = eu
		goto e
	}
	aS = 0
	goto e
at:
	m.StepsLeft = b - 1
	Fn2137(m, c, i, w)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		k = g
		l = h
		n = L
		o = w
		p = j
		q = i
		r = f
		t = D
		s = 7
		goto a
	}
	goto au
av:
	cl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	U = base.B2i32(uint64(cl) < uint64(gg))
	E = cl
	goto aw
ax:
	bQ = eI
	goto ay
az:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 8) != 0 {
		goto bg
	}
bh:
	fe = m.G1
	if fe == 0 {
		bZ = U
		C = w
		goto aD
	}
	goto aA
bg:
	bR = 0
	eK = m.G1
	if eK == 2 {
		goto bi
	}
	N = c
	aU = 58
	aV = bR
bj:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bk
	}
	bS = bR
bl:
	if base.B2i32(eS == 0)|base.B2i32(bS == 0) != 0 {
		goto bm
	}
	bU = aV
bn:
	e2 = m.G1
	if bU|e2 == 0 {
		goto bo
	}
j:
	fd = m.G1
	if fd == 1 {
		k = g
		l = h
		n = U
		o = w
		p = j
		q = i
		r = f
		t = E
		s = 8
		goto a
	}
	goto bh
bi:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	N = eP
	aU = eQ
	aV = eR
	goto bj
bp:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	goto j
bk:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bS = eZ
	goto bl
bm:
	bT = 1
	m.StepsLeft = b - 1
	e0 = Fn2129(m, N, bT)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bT {
		goto bp
	}
	bU = e0
	goto bn
bo:
	cm = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cm + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*uint8)(unsafe.Add(a, uint32(e3+base.I32_wrap_i64(cm)))) = uint8(aU)
	goto j
aB:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E + 1
	bV = base.I32_wrap_i64(E)
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = bV + fg
	fh = 58
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(fh)
	bX = bW
	bY = bV
	goto aC
aE:
	fj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	at = fj
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2651(m, c, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		k = g
		l = h
		n = at
		o = C
		p = j
		q = i
		r = f
		t = E
		s = 9
		goto a
	}
	goto aH
aI:
	b0 = h + 8
	au = f + 2
	b1 = base.B2i32(au < F)
	if au < F {
		Q = g
		R = b0
		bl = b1
		G = C
		H = j
		I = i
		f = au
		ce = E
		goto A
	}
	V = b0
	W = b1
	X = au
	goto aJ
aK:
	bd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bd) < uint64(gh) {
		a1 = g
		a2 = V
		a3 = W
		a4 = C
		a5 = j
		a6 = i
		a7 = X
		Y = bd
		goto g
	}
	ax = bd
	goto aL
aM:
	b2 = 0
	fp = m.G1
	if fp == 2 {
		goto bq
	}
	O = c
	aY = 125
	aZ = b2
br:
	fx = m.G1
	fy = m.G1
	if fy == 2 {
		goto bs
	}
	b3 = b2
bt:
	if base.B2i32(fx == 0)|base.B2i32(b3 == 0) != 0 {
		goto bu
	}
	b5 = aZ
bv:
	fH = m.G1
	if b5|fH == 0 {
		goto bw
	}
k:
	fS = m.G1
	if fS == 1 {
		k = g
		l = V
		n = W
		o = C
		p = j
		q = i
		r = X
		t = ax
		s = 10
		goto a
	}
	goto aN
bq:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	fv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	O = fu
	aY = fv
	aZ = fw
	goto br
bx:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	goto k
bs:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	b3 = fE
	goto bt
bu:
	b4 = 1
	m.StepsLeft = b - 1
	fF = Fn2129(m, O, b4)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == b4 {
		goto bx
	}
	b5 = fF
	goto bv
bw:
	cn = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cn + 1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*uint8)(unsafe.Add(a, uint32(fI+base.I32_wrap_i64(cn)))) = uint8(aY)
	goto k
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y + 1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = 125
	*(*uint8)(unsafe.Add(a, uint32(fV+base.I32_wrap_i64(Y)))) = uint8(fW)
	goto aQ
aR:
	cc = 0
	m.StepsLeft = b - 1
	Fn2135(m, c, cc, cc)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = a8
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		t = co
		s = 11
		goto a
	}
	goto aS
aT:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	f0 = 74
	*(*uint8)(unsafe.Add(a, uint32(a9)+19)) = uint8(f0)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+16)))
	f2 = f1 | 2048
	*(*uint16)(unsafe.Add(a, uint32(a9)+16)) = uint16(f2)
	goto b
aU:
	m.G0 = c + 128
	goto aV
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, by, bz, bA, bB, bC, g, bD, bE, bF, bG, bH, bI, bJ, h, v int32
	var l, aQ, aR, aS, aT, bK, bL, bM, bN, bO, bP, bQ, H, bR, bS, aU int32
	var bT, aV, n, aA, bU, bV, aW, I, bW, bX, bY, bZ, b0, aX, W, w int32
	var o, J, b1, i, aB, b2, b3, b4, x, y, K, p, z, b5, aY, b6 int32
	var b7, aZ, a0, X, A, b8, b9, Y, ca, cb, Z, cc, cd, a1, ce, aC int32
	var cf, cg, ch, ci, cj, a2, a3, a4, ck, cl, aa, cm, cn, a5, co, L int32
	var ab, ac, N, ad, ae, cp, cq, cr, cs, ct, cu, cv, O, cw, cx, cy int32
	var cz, cA, q, a6, a7, r, a8, cB, cC, cD, cE, cF, cG, cH, s, cI int32
	var cJ, aD, cK, c, af, P, cL, a9, cM, ba, cN, cO, ag, cP, bb, Q int32
	var cQ, aE, ah, cR, bc, cS, cT, bd, t, B, cU, cV, be, cW, cX, R int32
	var cY, aF, cZ, c0, c1, c2, c3, ai, c4, c5, c6, d, bf, bg, c7, c8 int32
	var c9, da, db, dc, dd, aj, de, bh, S, ak, df, bi, dg, bj, dh, di int32
	var aG, dj, aH, dk, dl, bk, dm, bl, j, dn, do, dp, bm, dq, dr, ds int32
	var dt, du, bn, bo, dv, dw, dx, aI, aJ, dy, dz, dA, dB, dC, dD, al int32
	var dE, dF, dG, aK, dH, aL, dI, am, an, dJ, dK, bp, e, T, U, dL int32
	var dM, ao, dN, bq, dO, dP, br, dQ, aM, dR, dS, ap, dT, dU, aq, dV int32
	var dW, dX, aN, dY, dZ, d0, d1, d2, bs, bt, bu, d3, d4, aO, d5, d6 int32
	var d7, C, D, E, F, G, d8, d9, ea, eb, ec, ed, V, ee, ef, eg int32
	var eh, ei, ar, as, at, au, av, aw, ax, ej, ek, el, em, en, eo, k int32
	var ep, eq, er int32
	var es, bv, et, bw, eu, u, ay, ev, ew, bx, ex, az int64
	var aP float64
	_, _, _, _, _ = bZ, cg, ci, dZ, d1
	f = 0
	by = m.G1
	if by == 2 {
		goto l
	}
	h = l0
	v = l1
	l = l2
	aQ = f
	aR = f
	aS = f
	aT = f
	bv = 0
m:
	bK = m.G1
	if bK == 2 {
		goto n
	}
	H = f
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	W = aQ
	w = aR
	o = aS
	J = aT
	ay = bv
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	x = v
	y = l
	K = W
	p = w
	z = o
s:
	b5 = m.G1
	aY = 0
	if base.B2i32(b5 == aY)|base.B2i32(H == aY) != 0 {
		goto t
	}
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	X = h
	A = K
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	Y = X
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	Z = Y
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(H == 1) != 0 {
		goto B
	}
	aC = Z
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	a3 = aC
E:
	a4 = a3
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	aa = a4
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(H == 2) != 0 {
		goto I
	}
J:
	a5 = aa
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	L = a5
	ab = x
	ac = y
	N = A
	ad = p
	ae = z
d:
	cp = m.G1
	if cp == 0 {
		goto M
	}
N:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(H == 3) != 0 {
		goto O
	}
h:
	ei = m.G1
	if ei == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
l:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 36
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	es = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bD
	v = bJ
	l = bE
	aQ = bF
	aR = bG
	aS = bH
	aT = bI
	bv = es
	goto m
c:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = J
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 36
	m.StepsLeft = b
	return
n:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	H = bQ
	goto o
p:
	bS = m.G0
	aU = bS - 16
	m.G0 = aU
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if aA&36 != 0 {
		goto R
	}
	if aA&8 != 0 {
		goto S
	}
	bw = 0
	if aA&18 == 0 {
		u = bw
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bU == 0 {
		u = bw
		goto a
	}
	bV = m.G0
	aW = 16
	I = bV - aW
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	m.StepsLeft = b - 1
	bZ = Fn1757(m, bW, I+8, bX, bY)
	a = m.M
	b = m.StepsLeft
	eu = *(*int64)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + aW
	u = eu
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+52))
	W = aX
	w = base.B2i32(aX == 0)
	o = aV
	J = aU
	ay = u
	goto q
R:
	et = *(*int64)(unsafe.Add(a, uint32(n)))
	u = et
	goto a
S:
	aP = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aP, float64(-9.223372036854775e+18)) != 0 {
		goto T
	}
	if base.F64_gt(aP, float64(9.223372036854775e+18)) != 0 {
		goto U
	}
	u = base.I64_trunc_sat_f64_s(aP)
	goto a
T:
	u = int64(-9223372036854775807 - 1)
	goto a
U:
	u = 9223372036854775807
	goto a
r:
	if w != 0 {
		L = h
		ab = v
		ac = l
		N = W
		ad = w
		ae = o
		goto d
	}
	i = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ev == ay {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aB != 0 {
		i = aB
		goto V
	}
	L = h
	ab = v
	ac = l
	N = aB
	ad = w
	ae = o
	goto d
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	switch b2 {
	case 0, 3:
		L = h
		ab = v
		ac = l
		N = i
		ad = w
		ae = o
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = o
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = v - 1
	y = l + 4
	K = i
	p = b3
	z = b4
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32))(m, 17946612, K, h, x, y)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ar = h
		as = x
		at = y
		au = K
		av = p
		aw = z
		ax = 0
		goto c
	}
	goto u
v:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(K)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = base.B2i32(a0 == aZ)
	A = a0
	goto w
x:
	if X != 0 {
		a5 = X
		goto K
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	Y = base.B2i32(b9 == 0)
	goto y
z:
	if Y != 0 {
		a4 = Y
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = cb
	goto A
B:
	m.StepsLeft = b - 1
	cd = m.T0[Z].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ce = m.G1
	if ce == a1 {
		ar = Z
		as = x
		at = y
		au = A
		av = p
		aw = z
		ax = a1
		goto c
	}
	aC = cd
	goto C
D:
	cg = 18703064
	ch = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ch - aC
	ci = 18703100
	cj = *(*int32)(unsafe.Add(a, _consts[32]))
	a2 = cj - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a2
	a3 = a2
	goto E
G:
	cl = *(*int32)(unsafe.Add(a, _consts[34]))
	aa = cl
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ar = aa
		as = x
		at = y
		au = A
		av = p
		aw = z
		ax = 2
		goto c
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	goto h
M:
	*(*int64)(unsafe.Add(a, uint32(J))) = ay
	goto N
O:
	cr = m.G1
	if cr == 2 {
		goto X
	}
	q = L
	a6 = N
	a7 = f
	r = J
	a8 = f
Y:
	cB = m.G1
	if cB == 2 {
		goto Z
	}
	s = f
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	c = a6
	af = a7
	P = a8
ac:
	cL = m.G1
	if P != 0 {
		goto ad
	}
	a9 = 1
ae:
	if a9 != 0 {
		goto af
	}
	Q = P
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
	ah = af
ai:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(s == 1) != 0 {
		goto aj
	}
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	t = ah
	B = r
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	R = B
ao:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 2) != 0 {
		goto ap
	}
	aL = t
aq:
	dI = m.G1
	if dI == 0 {
		e = aL
		T = R
		U = Q
		goto i
	}
	am = aL
	an = R
e:
	dJ = m.G1
	if dJ == 0 {
		goto ar
	}
	bp = am
as:
	e = bp
	T = an
	U = Q
i:
	dL = m.G1
	if dL == 0 {
		goto at
	}
	ao = q
au:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(s == 3) != 0 {
		goto av
	}
	br = ao
aw:
	dQ = m.G1
	if dQ != 0 {
		goto ax
	}
	aM = base.B2i32(e == 0)
ay:
	dR = m.G1
	if dR == 0 {
		goto az
	}
	ap = aM
aA:
	dT = m.G1
	if dT == 0 {
		goto aB
	}
	aq = ap
aC:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(s == 4) != 0 {
		goto aD
	}
	aN = aq
aE:
	dY = m.G1
	if dY == 0 {
		goto aF
	}
	bt = aN
aG:
	bu = bt
aH:
	d3 = m.G1
	if d3 == 0 {
		goto aI
	}
	aO = bu
aJ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(s == 5) != 0 {
		goto aK
	}
j:
	d7 = m.G1
	if d7 == 0 {
		goto aL
	}
k:
	eh = m.G1
	if eh == 1 {
		ar = L
		as = ab
		at = ac
		au = N
		av = ad
		aw = ae
		ax = 3
		goto c
	}
	goto h
X:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = cw
	a6 = cA
	a7 = cy
	r = cx
	a8 = cz
	goto Y
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = G
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = F
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	goto k
Z:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	s = cH
	goto aa
ab:
	cJ = m.G0
	aD = cJ - 112
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = r
	cK = *(*int32)(unsafe.Add(a, _consts[35]))
	c = aD
	af = 0
	P = cK
	goto ac
ad:
	a9 = cL
	goto ae
af:
	cM = m.G1
	ba = 0
	if base.B2i32(cM == ba)|base.B2i32(s == ba) != 0 {
		goto aM
	}
	ag = P
aN:
	cP = m.G1
	if ag != 0 {
		goto aO
	}
	bb = 1
aP:
	if bb == 0 {
		e = af
		T = r
		U = ag
		goto i
	}
	Q = ag
	goto ag
aM:
	m.StepsLeft = b - 1
	cN = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		C = q
		D = af
		E = r
		F = P
		G = 0
		goto b
	}
	ag = cN
	goto aN
aO:
	bb = cP
	goto aP
ah:
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	ah = c + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1592(m, ah, 16891865, r)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cS = m.G1
	if cS == bc {
		C = q
		D = ah
		E = r
		F = Q
		G = bc
		goto b
	}
	goto ak
al:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = bd
	B = base.B2i32(bd == 0)
	goto am
an:
	if B != 0 {
		am = t
		an = B
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(t+cV))) = uint8(be)
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cW == be {
		am = t
		an = B
		goto e
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if cX&4 != 0 {
		am = t
		an = B
		goto e
	}
	R = c + 8
	goto ao
ap:
	aF = 0
	cZ = m.G1
	if cZ == 2 {
		goto aQ
	}
	d = R
	bf = aF
	bg = aF
	bx = 0
aR:
	c7 = m.G1
	if c7 == 2 {
		goto aS
	}
	aj = aF
aT:
	de = m.G1
	if de == 0 {
		goto aU
	}
	S = bf
	ak = bg
	az = bx
aV:
	df = m.G1
	if ak != 0 {
		goto aW
	}
	bi = 1
aX:
	if bi != 0 {
		goto aY
	}
	aH = S
aZ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(aj == 1) != 0 {
		goto a0
	}
	bl = aH
a1:
	j = bl
a2:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto a3
	}
	if j != 0 {
		goto a4
	}
	dt = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = base.B2i32(du == 0)
a5:
	if bn != 0 {
		goto a6
	}
	bo = 1
a7:
	if bo != 0 {
		goto a8
	}
a9:
	dx = m.G1
	if dx == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dH = m.G1
	if dH == 1 {
		C = q
		D = t
		E = R
		F = Q
		G = 2
		goto b
	}
	aL = aK
	goto aq
aQ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(ai)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = c4
	bf = c6
	bg = c5
	bx = ew
	goto aR
g:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = az
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	aK = 0
	goto f
aS:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aj = dd
	goto aT
aU:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	S = bh
	ak = base.B2i32(bh == 0)
	az = ex + 1
	goto aV
aW:
	bi = df
	goto aX
aY:
	dg = m.G1
	bj = 0
	if base.B2i32(dg == bj)|base.B2i32(aj == bj) != 0 {
		goto bb
	}
	aG = S
bc:
	dj = m.G1
	if dj == 0 {
		j = aG
		goto a2
	}
	aH = aG
	goto aZ
bb:
	m.StepsLeft = b - 1
	dh = Fn1603(m, S, az)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aI = S
		aJ = 0
		goto g
	}
	aG = dh
	goto bc
a0:
	m.StepsLeft = b - 1
	dl = Fn1588(m, az)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dm = m.G1
	if dm == bk {
		aI = aH
		aJ = bk
		goto g
	}
	bl = dl
	goto a1
a3:
	bn = ak
	goto a5
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = dp + 1
	if bm != 0 {
		goto bd
	}
be:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	ds = dr | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	aK = j
	goto f
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, j, dq, bm)
	goto be
a6:
	bo = dn
	goto a7
a8:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(aj == 2) != 0 {
		goto bf
	}
bg:
	goto a9
bf:
	m.StepsLeft = b - 1
	Fn1599(m, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aI = j
		aJ = 2
		goto g
	}
	goto bg
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	aK = j
	goto f
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = dK
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 1
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = dM
	goto au
av:
	bq = 1
	m.StepsLeft = b - 1
	dO = Fn1648(m, ao, e, -1, bq, -1)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bq {
		C = ao
		D = e
		E = T
		F = U
		G = 3
		goto b
	}
	br = dO
	goto aw
ax:
	aM = br
	goto ay
az:
	if aM != 0 {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, _consts[22]))
	ap = base.B2i32(dS == 0)
	goto aA
aB:
	if ap != 0 {
		bu = ap
		goto aH
	}
	dU = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = dU
	goto aC
aD:
	m.StepsLeft = b - 1
	dW = m.T0[aq].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		C = aq
		D = e
		E = T
		F = U
		G = 4
		goto b
	}
	aN = dW
	goto aE
aF:
	dZ = 18703064
	d0 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = d0 - aN
	d1 = 18703100
	d2 = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = d2 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bs
	bt = bs
	goto aG
aI:
	d4 = *(*int32)(unsafe.Add(a, _consts[34]))
	aO = d4
	goto aJ
aK:
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		C = aO
		D = e
		E = T
		F = U
		G = 5
		goto b
	}
	goto j
aL:
	m.G0 = c + 112
	goto k
P:
	m.G0 = J + 16
	goto Q
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, br, bs, bt, bu, bv, d, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, e, I, z, aF, aX, aa, ab, aG, aY, aZ, aH, bH, bI, bJ int32
	var bK, bL, bM, bN, f, bO, bP, ac, aI, a0, ad, J, A, a1, a2, B int32
	var K, aJ, ae, a3, bQ, aK, a4, af, ag, ah, ai, aj, ak, al, bR, i int32
	var g, L, aL, u, C, v, aM, w, bS, a5, bT, a6, bU, bV, am, bW int32
	var bX, aN, bY, a7, bZ, aO, N, b0, b1, an, b2, b3, a8, b4, O, b5 int32
	var b6, a9, ba, b7, b8, ao, b9, ap, aq, ca, cb, cc, x, cd, ce, ar int32
	var cf, cg, ch, aP, ci, cj, ck, aQ, cl, cm, cn, D, bb, bc, P, bd int32
	var as, co, cp, at, cq, cr, cs, au, ct, av, c, aw, cu, cv, Q, R int32
	var y, cw, cx, cy, S, cz, be, bf, bg, bh, bi, cA, cB, T, U, V int32
	var W, X, cC, cD, cE, ax, cF, aR, Y, Z, aS, E, F, cG, bj, ay int32
	var az, cH, cI, aA, cJ, cK, bk, cL, bl, cM, aB, aC, cN, cO, aD, cP int32
	var cQ, cR, aT, cS, cT, cU, cV, cW, bm, bn, bo, bp, cX, cY, aU, cZ int32
	var c0, G, H, c1, j, k, l, n, o, p, q, r, s, c2, c3, c4 int32
	var c5, c6, c7, h, c8, c9, da int32
	var bq, aV, aW, aE, db, dc int64
	_, _, _, _ = cj, cm, cT, cV
	t = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	e = l0
	I = l1
	z = l2
	aF = l3
	aX = t
	aa = t
	ab = t
	aG = t
	aY = t
	aZ = t
	aH = t
j:
	bH = m.G1
	if bH == 2 {
		goto k
	}
	f = t
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	i = I
	g = z
	L = aX
	aL = aa
	u = ab
	C = aG
	v = aY
	aM = aZ
	w = aH
n:
	bS = m.G1
	if L != 0 {
		goto o
	}
	a5 = 1
p:
	if a5 == 0 {
		aN = L
		goto f
	}
	bT = m.G1
	a6 = 0
	if base.B2i32(bT == a6)|base.B2i32(f == a6) != 0 {
		goto q
	}
	am = L
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	aN = am
f:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	aO = aN
	N = aL
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	an = aO
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	O = N
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	ap = an
	aq = C
A:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	x = O
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	ar = ap
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	aP = ar
G:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	P = aP
	bd = x
	as = aq
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	at = bd
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	au = at
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	av = P
	c = au
	aw = as
c:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	Q = av
	R = aw
	y = w
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	S = u
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	T = e
	U = i
	V = g
	W = Q
	X = R
T:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	ax = S
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	aR = T
	Y = U
	Z = V
	aS = W
	E = ax
	F = X
g:
	cG = m.G1
	if cG == 0 {
		goto X
	}
	ay = aR
	az = aS
Y:
	cH = m.G1
	if cH == 0 {
		goto Z
	}
	aA = ay
aa:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	bk = aA
ad:
	cL = m.G1
	if cL == 0 {
		goto ae
	}
	aB = bk
	aC = az
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
	aD = aB
ah:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
	aT = F
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	bn = aD
al:
	bo = bn
	bp = aT
am:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	aU = bo
ao:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
aq:
	G = aC
	H = E
b:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 44
	bv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = bw
	I = bG
	z = bx
	aF = by
	aX = bz
	aa = bA
	ab = bC
	aG = bB
	aY = bD
	aZ = bE
	aH = bF
	goto j
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = r
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 44
	m.StepsLeft = b
	return 0
k:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	f = bN
	goto l
m:
	bP = m.G0
	ac = bP - 16
	m.G0 = ac
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aI
	a0 = 16946398
	if z <= aI {
		af = I
		ag = z
		ah = aa
		ai = ab
		aj = aG
		ak = a0
		al = aH
		goto d
	}
	ad = z<<2 + I
	J = I
	A = z
	a1 = aa
	a2 = ab
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(J)))
	if B == 0 {
		goto at
	}
	K = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[36]))))
	if aJ == ae {
		goto av
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[21]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[21]))))
	if a3 == bQ {
		goto h
	}
	af = J
	ag = A
	ah = K
	ai = a3
	aj = B
	ak = B
	al = ad
d:
	bR = *(*int32)(unsafe.Add(a, _consts[35]))
	i = af
	g = ag
	L = bR
	aL = ah
	u = ai
	C = aj
	v = ac
	aM = ak
	w = al
	goto n
at:
	af = J
	ag = A
	ah = a1
	ai = a2
	aj = B
	ak = 0
	al = ad
	goto d
h:
	K = K + 1
	goto au
aw:
	aK = 1
	a4 = base.B2i32(aK < A)
	if aK < A {
		J = J + 4
		A = A - aK
		a1 = a4
		a2 = ae
		goto as
	}
	af = ad
	ag = 0
	ah = a4
	ai = ae
	aj = B
	ak = a0
	al = ad
	goto d
av:
	if aJ == 0 {
		goto aw
	}
	goto h
o:
	a5 = bS
	goto p
q:
	m.StepsLeft = b - 1
	bU = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = e
		k = i
		l = g
		n = L
		o = aL
		p = u
		q = C
		r = w
		s = 0
		goto a
	}
	am = bU
	goto r
s:
	bX = base.B2i32(am == 0)
	if am == 0 {
		aN = bX
		goto f
	}
	G = 0
	H = 7
	goto b
t:
	a7 = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[22]))
	aO = a7
	N = base.B2i32(bZ == a7)
	goto u
v:
	if N != 0 {
		P = aO
		bd = N
		as = C
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[24]))
	an = b1
	goto w
x:
	m.StepsLeft = b - 1
	b3 = m.T0[an].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	b4 = m.G1
	if b4 == a8 {
		j = e
		k = i
		l = g
		n = an
		o = N
		p = u
		q = C
		r = w
		s = a8
		goto a
	}
	O = b3
	goto y
z:
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b6) <= 147 {
		goto ax
	}
ay:
	bq = *(*int64)(unsafe.Add(a, _consts[26]))
	if bq <= 0 {
		ao = C
		goto e
	}
	a9 = 0
	aV = base.I64_extend_i32_s(O)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	ba = base.B2i32(aW < bq-aV)
	if ba == a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	ao = ba
e:
	b9 = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = b9
	aq = ao
	goto A
ax:
	*(*int32)(unsafe.Add(a, _consts[25])) = 148
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[28])) = 1
	aE = *(*int64)(unsafe.Add(a, _consts[29]))
	b7 = base.B2i32(aE == 0)
	if aE == 0 {
		ao = b7
		goto e
	}
	b8 = base.B2i32(aW < aE-aV)
	if aW < aE-aV {
		ao = b8
		goto e
	}
	G = a9
	H = 7
	goto b
B:
	m.StepsLeft = b - 1
	cb = m.T0[ap].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = e
		k = i
		l = g
		n = ap
		o = O
		p = u
		q = aq
		r = w
		s = 2
		goto a
	}
	x = cb
	goto C
D:
	if x != 0 {
		ce = *(*int32)(unsafe.Add(a, _consts[30]))
		ar = ce
		goto E
	}
	G = 0
	H = 7
	goto b
F:
	m.StepsLeft = b - 1
	cg = m.T0[ar].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = e
		k = i
		l = g
		n = ar
		o = x
		p = u
		q = aq
		r = w
		s = 3
		goto a
	}
	aP = cg
	goto G
H:
	cj = 18703064
	ck = *(*int32)(unsafe.Add(a, _consts[27]))
	aQ = ck + aP
	*(*int32)(unsafe.Add(a, _consts[27])) = aQ
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(cl) < uint32(aQ) {
		goto aA
	}
aB:
	cm = 18703100
	cn = *(*int32)(unsafe.Add(a, _consts[32]))
	D = cn + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	bb = *(*int32)(unsafe.Add(a, _consts[33]))
	bc = base.B2i32(uint32(D) <= uint32(bb))
	if uint32(D) <= uint32(bb) {
		av = D
		c = x
		aw = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = D
	av = D
	c = x
	aw = bc
	goto c
aA:
	*(*int32)(unsafe.Add(a, _consts[31])) = aQ
	goto aB
J:
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
	at = cp
	goto K
L:
	m.StepsLeft = b - 1
	cr = m.T0[at].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = e
		k = i
		l = g
		n = P
		o = at
		p = u
		q = as
		r = w
		s = 4
		goto a
	}
	au = cr
	goto M
N:
	if au != 0 {
		av = P
		c = au
		aw = as
		goto c
	}
	G = P
	H = 7
	goto b
O:
	base.MemoryFill(m, c, int32(0), int32(148))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = v + 12
	R = v + 8
	y = cv
	goto P
Q:
	m.StepsLeft = b - 1
	cx = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, aM, Q, R)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = e
		k = i
		l = g
		n = Q
		o = c
		p = u
		q = R
		r = y
		s = 5
		goto a
	}
	S = cx
	goto R
S:
	if S != 0 {
		aR = e
		Y = i
		Z = g
		aS = Q
		E = S
		F = R
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	db = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(c))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dc
	bf = 1
	if g <= bf {
		goto aC
	}
	bg = g
aD:
	bh = bg - 1
	if bh != 0 {
		goto aE
	}
	bi = 0
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = cB
	U = bi
	V = c + 16
	W = bh
	X = cA
	goto T
aC:
	bg = bf
	goto aD
aE:
	bi = i + 4
	goto aF
U:
	m.StepsLeft = b - 1
	cD = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, U, W, V)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		j = T
		k = U
		l = V
		n = W
		o = c
		p = S
		q = X
		r = y
		s = 6
		goto a
	}
	ax = cD
	goto V
W:
	if ax != 0 {
		aR = T
		Y = U
		Z = V
		aS = W
		E = ax
		F = X
		goto g
	}
	G = c
	H = 0
	goto b
X:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = base.B2i32(bj == 0)
	az = bj
	goto Y
Z:
	if ay != 0 {
		bk = ay
		goto ad
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = cI
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = aA
		k = Y
		l = Z
		n = az
		o = c
		p = E
		q = F
		r = y
		s = 7
		goto a
	}
	goto ac
ae:
	bl = 0
	cM = *(*int32)(unsafe.Add(a, _consts[22]))
	aB = base.B2i32(cM == bl)
	aC = bl
	goto af
ag:
	if aB != 0 {
		bo = aB
		bp = F
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, _consts[30]))
	aD = cO
	goto ah
ai:
	m.StepsLeft = b - 1
	cQ = m.T0[aD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = aD
		k = Y
		l = Z
		n = aC
		o = c
		p = E
		q = F
		r = y
		s = 8
		goto a
	}
	aT = cQ
	goto aj
ak:
	cT = 18703064
	cU = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cU - aT
	cV = 18703100
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	bm = cW - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bm
	bn = bm
	goto al
an:
	cY = *(*int32)(unsafe.Add(a, _consts[34]))
	aU = cY
	goto ao
ap:
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = aU
		k = Y
		l = Z
		n = aC
		o = c
		p = E
		q = bp
		r = y
		s = 9
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	m.G0 = v + 16
	m.StepsLeft = b
	return H
}
func Fn2941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bo, bp, bq, br, bs, y, bt, bu, bv, bw, bx, by, bz, bA, c int32
	var ao, ap, aN, Z, aO, aa, C, bB, bC, bD, bE, bF, bG, bH, f, bI int32
	var bJ, aq, aP, bK, ab, h, bL, ac, bM, aQ, bN, bO, ar, bP, g, bQ int32
	var bR, as, ad, ae, bS, bT, aR, bU, z, bV, aS, at, bW, aT, bX, af int32
	var ag, D, bY, aU, bZ, b0, E, b1, b2, ah, b3, b4, ai, b5, b6, b7 int32
	var au, b8, b9, aV, ca, cb, aW, aX, aY, aZ, H, cc, cd, aj, ce, cf int32
	var cg, a0, av, a1, I, A, ch, ci, cj, ak, ck, a2, aw, P, cl, cm int32
	var cn, co, al, cp, Q, a3, ax, cq, a4, a5, a6, u, J, d, e, K int32
	var cr, ay, s, v, cs, a7, ct, cu, cv, a8, cw, F, cx, a9, cy, cz int32
	var cA, R, cB, cC, cD, cE, az, cF, ba, am, cG, cH, cI, bb, cJ, aA int32
	var aB, cK, cL, cM, S, cN, cO, T, bc, cP, cQ, cR, bd, cS, be, cT int32
	var cU, cV, cW, U, V, cX, bf, cY, cZ, c0, an, c1, bg, aC, c2, bh int32
	var bi, aD, L, c3, c4, c5, t, c6, c7, bj, c8, c9, aE, aF, aG, da int32
	var aH, db, dc, dd, W, X, de, bk, df, i, j, k, l, n, o, p int32
	var q, dg, dh, di, dj, dk, dl, B, dm, dn, do int32
	var dp, aI, dq, bl, aJ, w, dr, N, bm, x, ds, bn, aK, aL, O, Y int64
	var aM, r int64
	_, _, _ = b9, ca, dc
	G = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	c = l0
	ao = l1
	ap = G
	aN = G
	Z = G
	aO = G
	aa = G
	C = G
	aI = 0
f:
	bB = m.G1
	if bB == 2 {
		goto g
	}
	f = G
h:
	bI = m.G1
	if bI == 0 {
		goto i
	}
	ab = aN
	h = aO
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	ac = ao
	aJ = aI
l:
	bM = m.G1
	aQ = 0
	if base.B2i32(bM == aQ)|base.B2i32(f == aQ) != 0 {
		goto m
	}
	ar = ac
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	g = ar
	w = aJ
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	ad = ap
	ae = ab
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	z = ad
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	af = ae
	ag = Z
	D = aa
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	E = af
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	ah = ag
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	ai = ah
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	au = ai
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aX = au
	aY = C
F:
	aZ = aX
	H = aY
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	aj = aZ
I:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cg = m.G1
	if cg == 0 {
		goto L
	}
	I = z
	A = aj
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	ak = E
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	aw = ak
	P = D
Q:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
	N = w
S:
	cn = m.G1
	if cn == 0 {
		goto T
	}
	a4 = aw
	a5 = P
	a6 = H
U:
	u = I
	J = a4
	d = A
	e = a5
	K = a6
	x = N
b:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	s = J
	v = K
W:
	cs = m.G1
	if v != 0 {
		goto X
	}
	a7 = 1
Y:
	if a7 != 0 {
		goto Z
	}
	F = c
aa:
	cx = m.G1
	if e != 0 {
		goto ab
	}
	a9 = 1
ac:
	if a9 != 0 {
		goto ad
	}
	aA = F
	aB = u
	O = x
ae:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	S = aB
ag:
	cN = m.G1
	cO = m.G1
	if cO != 0 {
		goto ah
	}
	T = base.B2i32(S == 0)
ai:
	if T != 0 {
		goto aj
	}
	bc = 1
ak:
	if bc != 0 {
		goto al
	}
	be = T
am:
	cT = m.G1
	if cT == 0 {
		goto an
	}
	U = be
	V = S
ao:
	cX = m.G1
	if V != 0 {
		goto ap
	}
	bf = 1
aq:
	if bf != 0 {
		goto ar
	}
	aC = V
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	aD = U
	L = v
	Y = O
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
	t = aD
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	aE = t
	aF = aC
	aG = L
	aM = Y
d:
	da = m.G1
	if da != 0 {
		goto ay
	}
	aH = 7
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 15) != 0 {
		goto aA
	}
aB:
	W = aH
	X = s
c:
	de = m.G1
	if de == 0 {
		goto aC
	}
aD:
	bk = W
aE:
	df = m.G1
	if df == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 40
	bs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	by = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dp = *(*int64)(unsafe.Add(a, uint32(y)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bt
	ao = bA
	ap = bu
	aN = bv
	Z = bw
	aO = bx
	aa = by
	C = bz
	aI = dp
	goto f
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = q
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = r
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 40
	m.StepsLeft = b
	return 0
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	f = bH
	goto h
i:
	bJ = m.G0
	aq = bJ - 48
	m.G0 = aq
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = aP
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = base.B2i32(bK == aP)
	h = aq
	goto j
k:
	if ab != 0 {
		g = ao
		w = aI
		goto p
	}
	dq = *(*int64)(unsafe.Add(a, uint32(c)+12))
	bl = base.I64_rotl(dq, int64(32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bl
	ac = h + 32
	aJ = bl
	goto l
m:
	m.StepsLeft = b - 1
	bN = Fn1608(m, 16811501, ac)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = ac
		k = ap
		l = ab
		n = Z
		o = aa
		p = C
		r = aJ
		q = 0
		goto a
	}
	ar = bN
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bk = 1
	goto aE
q:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	ad = h + 16
	ae = h + 44
	goto r
s:
	m.StepsLeft = b - 1
	bT = Fn2727(m, ae, 16975378, ad)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bU = m.G1
	if bU == aR {
		i = c
		j = g
		k = ad
		l = ae
		n = Z
		o = aa
		p = C
		r = w
		q = aR
		goto a
	}
	z = bT
	goto t
u:
	if z != 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
		af = bX
		ag = h + 40
		D = 0
		goto v
	}
	aS = 0
	at = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bW = base.B2i32(at == 1)
	if at == 1 {
		goto aG
	}
	aT = at
aH:
	u = aT
	J = bW
	d = aS
	e = 0
	K = C
	x = w
	goto b
aG:
	aT = aS
	goto aH
w:
	aU = 0
	m.StepsLeft = b - 1
	bZ = Fn1632(m, af, z, -1, 128, aU, ag, aU)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = c
		j = g
		k = z
		l = af
		n = ag
		o = D
		p = C
		r = w
		q = 2
		goto a
	}
	E = bZ
	goto x
y:
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = base.B2i32(b2 == 0)
	goto z
A:
	if ah != 0 {
		aZ = ah
		H = C
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = b4
	goto B
C:
	m.StepsLeft = b - 1
	b6 = m.T0[ai].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = g
		k = z
		l = E
		n = ai
		o = D
		p = C
		r = w
		q = 3
		goto a
	}
	au = b6
	goto D
E:
	b9 = 18703064
	aV = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = aV - au
	ca = 18703100
	cb = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = cb - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aW
	aX = aW
	aY = aV
	goto F
H:
	cd = *(*int32)(unsafe.Add(a, _consts[34]))
	aj = cd
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		i = c
		j = g
		k = z
		l = E
		n = aj
		o = D
		p = H
		r = w
		q = 4
		goto a
	}
	goto K
L:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	if E != a0 {
		goto aI
	}
	av = 0
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if a1 == 0 {
		goto aK
	}
	I = av
	A = a1
	goto M
aI:
	av = E
	goto aJ
aK:
	u = av
	J = E
	d = 0
	e = D
	K = H
	x = w
	goto b
N:
	m.StepsLeft = b - 1
	ci = Fn1633(m, A)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = c
		j = g
		k = I
		l = E
		n = A
		o = D
		p = H
		r = w
		q = 5
		goto a
	}
	ak = ci
	goto O
P:
	a2 = base.B2i32(ak != 100)
	if ak != 100 {
		u = I
		J = a2
		d = A
		e = D
		K = H
		x = w
		goto b
	}
	aw = a2
	P = 0
	goto Q
R:
	m.StepsLeft = b - 1
	dr = Fn1634(m, A, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = c
		j = g
		k = I
		l = aw
		n = A
		o = P
		p = H
		r = w
		q = 6
		goto a
	}
	N = dr
	goto S
T:
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cp = base.B2i32(al == 0)
	if al == 0 {
		u = I
		J = al
		d = A
		e = P
		K = cp
		x = N
		goto b
	}
	Q = al
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	a3 = base.B2i32(bm == N)
	if bm == N {
		goto aM
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ax != 0 {
		Q = ax
		goto aL
	}
	u = I
	J = ax
	d = A
	e = P
	K = a3
	x = N
	goto b
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	a4 = Q
	a5 = cq
	a6 = a3
	goto U
V:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	s = ay
	v = base.B2i32(u == ay)
	goto W
X:
	a7 = cs
	goto Y
Z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 7) != 0 {
		goto aN
	}
	a8 = c
aO:
	cw = m.G1
	if cw == 0 {
		W = u
		X = s
		goto c
	}
	F = a8
	goto aa
aN:
	m.StepsLeft = b - 1
	cu = Fn1639(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = c
		j = g
		k = u
		l = s
		n = d
		o = e
		p = v
		r = x
		q = 7
		goto a
	}
	a8 = cu
	goto aO
ab:
	a9 = cx
	goto ac
ad:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 8) != 0 {
		goto aP
	}
	R = u
aQ:
	cB = m.G1
	if cB == 0 {
		goto aR
	}
	aK = x
aS:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 9) != 0 {
		goto aT
	}
	az = R
aU:
	cF = m.G1
	if cF == 0 {
		goto aV
	}
	ba = az
aW:
	am = ba
	aL = aK
aX:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	bb = F
aZ:
	cJ = m.G1
	if cJ == 0 {
		W = am
		X = s
		goto c
	}
	aA = bb
	aB = am
	O = aL
	goto ae
aP:
	m.StepsLeft = b - 1
	cz = Fn1639(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = F
		j = g
		k = u
		l = s
		n = d
		o = e
		p = v
		r = x
		q = 8
		goto a
	}
	R = cz
	goto aQ
aR:
	if R != 0 {
		am = R
		aL = x
		goto aX
	}
	ds = *(*int64)(unsafe.Add(a, uint32(F)+12))
	bn = base.I64_rotl(ds, int64(32))
	*(*int64)(unsafe.Add(a, uint32(h))) = bn
	aK = bn
	goto aS
aT:
	m.StepsLeft = b - 1
	cD = Fn1608(m, 16811741, h)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = F
		j = g
		k = R
		l = s
		n = d
		o = e
		p = v
		r = aK
		q = 9
		goto a
	}
	az = cD
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = az
	ba = 1
	goto aW
aY:
	m.StepsLeft = b - 1
	cH = Fn1639(m, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		i = F
		j = g
		k = am
		l = s
		n = d
		o = e
		p = v
		r = aL
		q = 10
		goto a
	}
	bb = cH
	goto aZ
af:
	m.StepsLeft = b - 1
	cL = Fn2747(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = aA
		j = g
		k = aB
		l = s
		n = d
		o = e
		p = v
		r = O
		q = 11
		goto a
	}
	S = cL
	goto ag
ah:
	T = aA
	goto ai
aj:
	bc = cN
	goto ak
al:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 12) != 0 {
		goto a0
	}
	bd = T
a1:
	cS = m.G1
	if cS == 0 {
		W = S
		X = s
		goto c
	}
	be = bd
	goto am
a0:
	m.StepsLeft = b - 1
	cQ = Fn1639(m, d)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		i = T
		j = g
		k = S
		l = s
		n = d
		o = e
		p = v
		r = O
		q = 12
		goto a
	}
	bd = cQ
	goto a1
an:
	cU = *(*int32)(unsafe.Add(a, _consts[35]))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	U = cW
	V = cU
	goto ao
ap:
	bf = cX
	goto aq
ar:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 13) != 0 {
		goto a2
	}
	an = V
a3:
	c1 = m.G1
	if an != 0 {
		goto a4
	}
	bg = 1
a5:
	if bg == 0 {
		aE = U
		aF = an
		aG = v
		aM = O
		goto d
	}
	aC = an
	goto as
a2:
	m.StepsLeft = b - 1
	cZ = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = U
		j = g
		k = V
		l = s
		n = d
		o = e
		p = v
		r = O
		q = 13
		goto a
	}
	an = cZ
	goto a3
a4:
	bg = c1
	goto a5
at:
	bh = U << 4
	bi = bh + 88
	aD = bh
	L = bi
	Y = base.I64_extend_i32_u(bi)
	goto au
av:
	m.StepsLeft = b - 1
	c4 = Fn1588(m, Y)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = aD
		j = g
		k = aC
		l = s
		n = d
		o = e
		p = L
		r = Y
		q = 14
		goto a
	}
	t = c4
	goto aw
ax:
	c7 = base.B2i32(t == 0)
	if t == 0 {
		aE = t
		aF = c7
		aG = L
		aM = Y
		goto d
	}
	if L != 0 {
		goto a6
	}
a7:
	bj = t + 88
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = c9<<3 + bj
	W = 0
	X = t
	goto c
a6:
	base.MemoryFill(m, t, int32(0), L)
	goto a7
ay:
	aH = aF
	goto az
aA:
	m.StepsLeft = b - 1
	dc = Fn1639(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = aE
		j = g
		k = aH
		l = s
		n = d
		o = e
		p = aG
		r = aM
		q = 15
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	goto aD
aF:
	m.G0 = h + 48
	m.StepsLeft = b
	return bk
}
func Fn3106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dI, dJ, dK, dL, dM, j, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, E, b5, b6, a3, a4, b7, a5, a6, b8, a7, a8, dY, dZ, d0 int32
	var d1, d2, d3, d4, k, d5, d6, b9, a9, d7, ca, d8, cb, ba, cc, d9 int32
	var ea, bb, bc, ar, J, eb, cd, ce, bd, ec, be, cf, ed, cg, ee, ef int32
	var as, ch, ci, cj, eg, ck, cl, at, bf, eh, cm, ai, ei, ej, ek, el int32
	var em, W, en, eo, ep, eq, er, es, au, bg, bh, bi, bj, cn, et, eu int32
	var ev, ew, ex, ey, ez, co, eA, eB, bk, eC, cp, eD, eE, cq, eF, eG int32
	var eH, eI, eJ, eK, eL, X, eM, eN, eO, cr, eP, bl, eQ, cs, ct, cu int32
	var cv, cw, g, h, d, cx, cy, cz, Y, K, c, Z, eR, av, eS, aa int32
	var cA, eT, eU, cB, ab, eV, bm, eW, cC, cD, eX, aw, ax, bn, p, ay int32
	var eY, eZ, cE, e0, L, e1, bo, e2, bp, e3, cF, cG, cH, N, cI, cJ int32
	var cK, cL, e4, e5, cM, e6, e7, ac, cN, ad, bq, e8, br, bs, e9, az int32
	var aA, F, bt, ae, aB, af, fa, fb, fc, O, fd, aC, cO, cP, fe, cQ int32
	var cR, cS, cT, f, bu, e, G, l, n, ff, fg, aD, fh, fi, fj, bv int32
	var fk, aE, fl, aF, fm, fn, fo, fp, fq, fr, aG, fs, ft, fu, fv, aH int32
	var bw, bx, by, fw, fx, fy, fz, fA, fB, fC, fD, cU, cV, fE, fF, cW int32
	var fG, fH, fI, fJ, fK, fL, fM, aI, fN, fO, fP, cX, fQ, aJ, fR, cY int32
	var fS, fT, bz, fU, P, fV, cZ, c0, c1, bA, fW, bB, fX, fY, fZ, f0 int32
	var f1, bC, f2, f3, f4, aj, c2, c3, f5, f6, f7, f8, f9, ga, gb, c4 int32
	var gc, c5, gd, aK, aL, ge, c6, bD, gf, gg, Q, gh, bE, c7, gi, c8 int32
	var c9, gj, gk, gl, gm, gn, gp, bF, gq, gr, gs, da, gt, bG, gu, bH int32
	var bI, gv, bJ, bK, gw, db, dc, bL, gx, gy, dd, ak, aM, gz, de, bM int32
	var gA, df, bN, bO, aN, gB, gC, gD, aO, H, bP, ag, aP, aQ, aR, gE int32
	var aS, gF, dg, dh, di, bQ, gG, bR, gH, gI, gJ, gK, gL, bS, gM, gN int32
	var gO, al, dj, dk, gP, gQ, gR, gS, gT, gU, gV, dl, gW, dm, gX, aT int32
	var aU, gY, dn, bT, gZ, g0, R, g1, bU, do, g2, dp, dq, g3, g4, g5 int32
	var g6, g7, g8, bV, g9, ha, hb, dr, hc, bW, hd, ds, dt, he, du, S int32
	var B, am, T, C, ah, I, hf, an, ao, dv, bX, bY, bZ, hg, aV, ap int32
	var aW, aX, aY, aZ, U, a0, hh, dw, dx, hi, b0, hj, hk, hl, hm, hn int32
	var b1, ho, hp, hq, aq, dy, dz, hr, hs, ht, hu, hv, hw, hx, dA, hy int32
	var dB, hz, a1, a2, hA, dC, b2, hB, hC, V, hD, b3, dD, hE, dE, dF int32
	var hF, hG, hH, hI, hJ, hK, b4, hL, hM, hN, dG, hO, dH, D, hP, q int32
	var r, s, t, u, v, w, x, y, z, A, hQ, hR, hS, hT, hU, hV int32
	var o, hW, hX, hY int32
	i = 0
	dI = m.G1
	if dI == 2 {
		goto o
	}
	E = l0
	b5 = i
	b6 = i
	a3 = i
	a4 = i
	b7 = i
	a5 = i
	a6 = i
	b8 = i
	a7 = i
	a8 = i
p:
	dY = m.G1
	if dY == 2 {
		goto q
	}
	k = i
r:
	d5 = m.G1
	if d5 == 0 {
		goto s
	}
	bb = b5
	bc = b6
	ar = b7
	J = b8
t:
	eb = m.G1
	if eb == 0 {
		goto u
	}
	at = bb
	bf = bc
v:
	eh = m.G1
	cm = 0
	if base.B2i32(eh == cm)|base.B2i32(k == cm) != 0 {
		goto w
	}
	bl = at
x:
	eQ = m.G1
	if eQ == 0 {
		D = bl
		goto b
	}
	cs = bl
	ct = bf
	cu = a4
	cv = a5
	cw = a6
	g = a7
	h = a8
y:
	d = E
	cx = cs
	cy = ct
	cz = a3
	Y = cu
	K = ar
	c = cv
	Z = cw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto A
	}
	bn = cx
	p = cy
	ay = cz
B:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	L = ay
D:
	e1 = m.G1
	if e1 != 0 {
		goto E
	}
	bo = base.B2i32(L&1 == 0)
F:
	e2 = m.G1
	if e2 == 0 {
		goto G
	}
	bp = bo
H:
	e3 = m.G1
	if e3 == 0 {
		goto I
	}
	cG = bp
J:
	cH = cG
	N = p
	cI = L
	cJ = Y
	cK = K
	cL = Z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto L
	}
	F = cH
	bt = cI
	ae = cJ
	aB = cK
	af = cL
M:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	O = bt
O:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	cP = aB
Q:
	fe = m.G1
	if fe == 0 {
		goto R
	}
	cR = ae
	cS = cP
	cT = af
S:
	f = F
	bu = N
	e = O
	G = cR
	l = cS
	n = cT
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	aD = bu
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(k == 3) != 0 {
		goto W
	}
	bv = aD
X:
	fk = m.G1
	if fk != 0 {
		goto Y
	}
	aE = base.B2i32(bv == 0)
Z:
	fl = m.G1
	if fl == 0 {
		goto aa
	}
	aF = aE
ab:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(k == 4) != 0 {
		goto ac
	}
	aJ = aF
ad:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(k == 5) != 0 {
		goto ae
	}
	bz = aJ
af:
	fU = m.G1
	if fU != 0 {
		goto ag
	}
	P = bz + 1
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	bA = d
aj:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(k == 6) != 0 {
		goto ak
	}
	bG = f
al:
	gu = m.G1
	if gu == 0 {
		D = bG
		goto b
	}
	bH = bA
	bI = bG
am:
	gv = m.G1
	if gv == 0 {
		goto an
	}
	bJ = bH
	bK = bI
ao:
	gw = m.G1
	if gw == 0 {
		goto ap
	}
	db = bJ
	dc = bK
	bL = P
aq:
	gx = m.G1
	if gx == 0 {
		goto ar
	}
	bO = db
	aN = dc
as:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
au:
	gD = m.G1
	if gD == 0 {
		goto av
	}
	aO = bO
	H = aN
	bP = bL
	ag = e
	aP = G
	aQ = l
	aR = n
h:
	gE = m.G1
	if gE != 0 {
		goto aw
	}
	aS = base.B2i32(ag != 1)
ax:
	gF = m.G1
	if gF == 0 {
		goto ay
	}
	bQ = aO
az:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(k == 8) != 0 {
		goto aA
	}
	bW = H
aB:
	hd = m.G1
	if hd == 0 {
		D = bW
		goto b
	}
	ds = bQ
	dt = bW
aC:
	he = m.G1
	if he != 0 {
		goto aD
	}
	du = int32(uint32(ag) >> 31)
aE:
	S = ds
	B = dt
	am = aS
	T = ag
	C = du
	ah = aQ
	I = aR
c:
	hf = m.G1
	if hf == 0 {
		goto aF
	}
	bX = am
	bY = ah
	bZ = c
aG:
	hg = m.G1
	if hg == 0 {
		goto aH
	}
	aV = S
	ap = B
	aW = bX
	aX = T
	aY = C
	aZ = bY
	U = bZ
	a0 = I
e:
	hh = m.G1
	dw = 0
	if base.B2i32(hh == dw)&base.B2i32(dw <= U+1073741824) != 0 {
		goto aI
	}
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(k == 9) != 0 {
		goto aJ
	}
	dH = ap
aK:
	D = dH
b:
	hP = m.G1
	if hP == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	dO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(j)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = dN
	b5 = dO
	b6 = dX
	a3 = dP
	a4 = dQ
	b7 = dR
	a5 = dS
	a6 = dT
	b8 = dU
	a7 = dV
	a8 = dW
	goto p
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = A
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = z
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 44
	m.StepsLeft = b
	return 0
q:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	k = d4
	goto r
s:
	d6 = m.G0
	b9 = d6 - 16
	m.G0 = b9
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a9&8192 != 0 {
		goto aM
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ca = d7
aN:
	d8 = m.G0
	cb = 16
	ba = d8 - cb
	m.G0 = ba
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cc
	d9 = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	m.StepsLeft = b - 1
	ea = Fn8479(m, d9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ba + cb
	bb = a9
	bc = base.B2i32(base.B2i32(ea != 0) == 0)
	ar = ca
	J = b9
	goto t
aM:
	ca = int32(uint32(a9)>>15) & 127
	goto aN
u:
	if bc == 0 {
		goto aO
	}
	ec = m.G0
	be = ec - 16
	m.G0 = be
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cf
	ed = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	m.StepsLeft = b - 1
	cg = Fn8496(m, ed)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		goto aP
	}
	as = 0
aQ:
	m.G0 = be + 16
	ch = 0
	ci = base.B2i32(as&1 == ch)
	if ci == ch {
		goto aR
	}
	m.StepsLeft = b - 1
	eg = Fn7835(m, as)
	a = m.M
	b = m.StepsLeft
	ck = ci
	cl = eg
aS:
	at = cl
	bf = ck
	goto v
aO:
	cd = 0
	ce = base.B2i32(cd < ar)
	if ce != cd {
		bd = 0
		cs = bb
		ct = ce
		cu = bd
		cv = bd
		cw = bd
		g = E + 12
		h = E + 20
		goto y
	}
	D = 2
	goto b
aP:
	ee = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+32)))
	as = ef
	goto aQ
aR:
	cj = as << 8
	ck = cj
	cl = cj | 14
	goto aS
w:
	ai = 0
	ei = m.G1
	if ei == 2 {
		goto aT
	}
	au = E
	bg = at
	bh = ai
	bi = ai
	bj = ai
	cn = ai
aU:
	et = m.G1
	if et == 2 {
		goto aV
	}
	co = ai
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	bk = cn
aY:
	eC = m.G1
	cp = 0
	if base.B2i32(eC == cp)|base.B2i32(co == cp) != 0 {
		goto aZ
	}
	cq = au
a0:
	eF = m.G1
	if eF == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		q = E
		r = at
		s = bf
		t = a3
		u = a4
		v = ar
		w = a5
		x = a6
		y = a7
		z = a8
		A = 0
		goto a
	}
	bl = cr
	goto x
aT:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(W)))
	eo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	er = *(*int32)(unsafe.Add(a, uint32(W)+16))
	es = *(*int32)(unsafe.Add(a, uint32(W)+20))
	au = en
	bg = eo
	bh = ep
	bi = eq
	bj = er
	cn = es
	goto aU
a2:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(X))) = au
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bk
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 24
	cr = 0
	goto i
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	co = ez
	goto aW
aX:
	m.StepsLeft = b - 1
	eB = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	bk = eB
	goto aY
aZ:
	m.StepsLeft = b - 1
	eD = Fn3737(m, au, bg, bh, bi, bj, bk)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a2
	}
	cq = eD
	goto a0
a1:
	cr = cq
	goto i
A:
	av = 2
	eS = base.I32_div_s(K-c, av)
	aa = c + eS
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if cA&8192 != 0 {
		goto a3
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	eU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cB = eT
	ab = eU
a4:
	if ab == 0 {
		aw = ab
		ax = av
		goto f
	}
	if 0 <= aa {
		goto a5
	}
	bm = ab + aa
	eW = base.B2i32(bm < 0)
	if bm < 0 {
		aw = eW
		ax = av
		goto f
	}
	cC = bm
a6:
	cD = cB + cC<<2
	eX = *(*int32)(unsafe.Add(a, uint32(cD)))
	aw = cD
	ax = eX
f:
	bn = aw
	p = aa
	ay = ax
	goto B
a3:
	cB = g
	ab = int32(uint32(cA)>>15) & 127
	goto a4
a5:
	eV = base.B2i32(aa < ab)
	if aa < ab {
		cC = aa
		goto a6
	}
	aw = eV
	ax = av
	goto f
C:
	m.StepsLeft = b - 1
	eZ = Fn8668(m, ay)
	a = m.M
	b = m.StepsLeft
	cE = 1
	e0 = m.G1
	if e0 == cE {
		q = d
		r = bn
		s = p
		t = ay
		u = Y
		v = K
		w = c
		x = Z
		y = g
		z = h
		A = cE
		goto a
	}
	L = eZ
	goto D
E:
	bo = bn
	goto F
G:
	if bo != 0 {
		bp = base.B2i32(L == 6)
		goto H
	}
	aO = d
	H = p
	bP = p
	ag = L
	aP = Y
	aQ = K
	aR = Z
	goto h
I:
	if bp == 0 {
		goto a7
	}
	cF = base.B2i32(p <= c)
	if p <= c {
		aV = d
		ap = cF
		aW = p
		aX = L
		aY = Y
		aZ = K
		U = c
		a0 = Z
		goto e
	}
	cG = cF
	goto J
a7:
	f = p
	bu = p
	e = L
	G = Y
	l = K
	n = Z
	goto T
L:
	e5 = base.I32_div_s(N-c, int32(2))
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if cM&8192 != 0 {
		goto a8
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = e6
	cN = e7
a9:
	ad = e5 + c
	bq = 2
	e8 = base.B2i32(ac == 0)
	if ac == 0 {
		az = e8
		aA = bq
		goto g
	}
	if ad < 0 {
		goto ba
	}
	if ac <= ad {
		az = ad
		aA = bq
		goto g
	}
	bs = ad
bb:
	e9 = *(*int32)(unsafe.Add(a, uint32(cN+bs<<2)))
	az = bs
	aA = e9
g:
	F = ad
	bt = ac
	ae = az
	aB = aA
	af = 1
	goto M
a8:
	ac = int32(uint32(cM)>>15) & 127
	cN = g
	goto a9
ba:
	br = ad + ac
	if 0 <= br {
		bs = br
		goto bb
	}
	az = br
	aA = bq
	goto g
N:
	m.StepsLeft = b - 1
	fb = Fn8668(m, aB)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		q = d
		r = F
		s = N
		t = bt
		u = ae
		v = aB
		w = c
		x = af
		y = g
		z = h
		A = 2
		goto a
	}
	O = fb
	goto O
P:
	if O&1 != 0 {
		goto bc
	}
	aC = base.B2i32(O != 6)
	if aC == 0 {
		goto bd
	}
	cP = aC
	goto Q
bc:
	aO = d
	H = F
	bP = N
	ag = O
	aP = ae
	aQ = N
	aR = af
	goto h
bd:
	cO = base.B2i32(F <= c)
	if F <= c {
		aV = d
		ap = cO
		aW = F
		aX = O
		aY = ae
		aZ = aC
		U = c
		a0 = af
		goto e
	}
	cH = cO
	N = F
	cI = O
	cJ = ae
	cK = aC
	cL = af
	goto K
R:
	cQ = 1
	cR = cQ
	cS = N
	cT = cQ
	goto S
U:
	if !(uint32(e) < 4) {
		fg = *(*int32)(unsafe.Add(a, _consts[37]))
		aD = fg
		goto V
	}
	S = d
	B = f
	am = bu
	T = e
	C = 0
	ah = l
	I = n
	goto c
W:
	m.StepsLeft = b - 1
	fi = Fn5966(m, e, aD)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		q = d
		r = f
		s = aD
		t = e
		u = G
		v = l
		w = c
		x = n
		y = g
		z = h
		A = 3
		goto a
	}
	bv = fi
	goto X
Y:
	aE = bv
	goto Z
aa:
	if aE != 0 {
		db = d
		dc = f
		bL = aE
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 1
	aF = J + 12
	goto ab
ac:
	fn = m.G1
	if fn == 2 {
		goto be
	}
	aH = e
	bw = 135
	bx = 1
	by = aF
bf:
	fw = m.G1
	fx = m.G1
	if fx == 2 {
		goto bg
	}
	cU = 0
bh:
	if base.B2i32(fw == 0)|base.B2i32(cU == 0) != 0 {
		goto bi
	}
	cW = aH
bj:
	fG = m.G1
	if fG == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fQ = m.G1
	if fQ == 1 {
		q = d
		r = f
		s = aF
		t = e
		u = G
		v = l
		w = c
		x = n
		y = g
		z = h
		A = 4
		goto a
	}
	aJ = cX
	goto ad
be:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(aG)))
	ft = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = fs
	bw = ft
	bx = fu
	by = fv
	goto bf
bl:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = by
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 16
	cX = 0
	goto j
bg:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	cU = fD
	goto bh
bi:
	cV = 1
	m.StepsLeft = b - 1
	fE = Fn8540(m, aH, bw, bx, by, cV)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cV {
		goto bl
	}
	cW = fE
	goto bj
bk:
	cX = cW
	goto j
ae:
	cY = 1
	m.StepsLeft = b - 1
	fS = Fn3158(m, aJ, e, cY)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == cY {
		q = d
		r = f
		s = aJ
		t = e
		u = G
		v = l
		w = c
		x = n
		y = g
		z = h
		A = 5
		goto a
	}
	bz = fS
	goto af
ag:
	P = bz
	goto ah
ai:
	switch P {
	case 0:
		bJ = d
		bK = f
		goto ao
	case 1:
	case 2:
		bH = d
		bI = f
		goto am
	default:
		S = d
		B = f
		am = P
		T = e
		C = G
		ah = l
		I = n
		goto c
	}
	cZ = 0
	c0 = base.B2i32(f+1073741824 < cZ)
	if c0 != cZ {
		bA = c0
		goto aj
	}
	c1 = 1
	D = f<<(uint(c1)%32) | c1
	goto b
ak:
	bB = 0
	fX = m.G1
	if fX == 2 {
		goto bm
	}
	aj = f
	c2 = bB
	c3 = bB
bn:
	f5 = m.G1
	if f5 == 2 {
		goto bo
	}
	c4 = bB
bp:
	gc = m.G1
	if gc == 0 {
		goto bq
	}
	aK = c2
	aL = c3
br:
	ge = m.G1
	c6 = 0
	if base.B2i32(ge == c6)|base.B2i32(c4 == c6) != 0 {
		goto bs
	}
	Q = aK
bt:
	gh = m.G1
	if gh == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gt = m.G1
	if gt == 1 {
		q = bA
		r = f
		s = P
		t = e
		u = G
		v = l
		w = c
		x = n
		y = g
		z = h
		A = 6
		goto a
	}
	bG = da
	goto al
bm:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aj = f2
	c2 = f3
	c3 = f4
	goto bn
bv:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aj
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = aL
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	da = 0
	goto k
bo:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	c4 = gb
	goto bp
bq:
	c5 = aj >> 31
	gd = *(*int32)(unsafe.Add(a, _consts[38]))
	aK = gd
	aL = c5 ^ aj - c5
	goto br
bs:
	bD = 1
	m.StepsLeft = b - 1
	gf = Fn3147(m, aK, bD, bD)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == bD {
		goto bv
	}
	Q = gf
	goto bt
bu:
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bE&16384 != 0 {
		goto bw
	}
	gi = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aL
	c8 = bE
	c9 = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = c9
	if aj < 0 {
		goto by
	}
bz:
	da = Q
	goto k
bw:
	c7 = bE&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	c8 = c7
	c9 = aL
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(Q))) = c8 & -8193
	goto bz
an:
	S = bH
	B = bI
	am = P
	T = e
	C = 0
	ah = l
	I = n
	goto c
ap:
	S = bJ
	B = bK
	am = P
	T = e
	C = 1
	ah = l
	I = n
	goto c
ar:
	gy = *(*int32)(unsafe.Add(a, _consts[39]))
	if e == 0 {
		goto l
	}
	if e&3 != 0 {
		goto l
	}
	ak = e + 4
d:
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aM == 0 {
		goto bA
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if gz&8220 != 0 {
		goto bB
	}
	df = aM
bC:
	bN = df
bD:
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	bO = bN
	aN = gy
	goto as
l:
	switch e {
	case 0:
		ak = 18728596
		goto d
	default:
	case 2:
		goto bE
	case 6:
		goto bF
	}
	if e&1 != 0 {
		goto bG
	}
	dd = 18730076
bH:
	ak = dd
	goto d
bF:
	ak = 18728592
	goto d
bE:
	ak = 18728588
	goto d
bG:
	dd = 18728524
	goto bH
bA:
	bN = 0
	goto bD
bB:
	de = aM
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(de+20)))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if gA&8220 != 0 {
		de = bM
		goto bI
	}
	df = bM
	goto bC
at:
	m.StepsLeft = b - 1
	Fn3887(m, aN, 16962181, J)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		q = bO
		r = aN
		s = bL
		t = e
		u = G
		v = l
		w = c
		x = n
		y = g
		z = h
		A = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aS = bP
	goto ax
ay:
	if aS != 0 {
		ds = aO
		dt = H
		goto aC
	}
	dg = 0
	dh = base.B2i32(H+1073741824 < dg)
	if dh != dg {
		bQ = dh
		goto az
	}
	di = 1
	D = H<<(uint(di)%32) | di
	goto b
aA:
	bR = 0
	gH = m.G1
	if gH == 2 {
		goto bJ
	}
	al = H
	dj = bR
	dk = bR
bK:
	gP = m.G1
	if gP == 2 {
		goto bL
	}
	dl = bR
bM:
	gW = m.G1
	if gW == 0 {
		goto bN
	}
	aT = dj
	aU = dk
bO:
	gY = m.G1
	dn = 0
	if base.B2i32(gY == dn)|base.B2i32(dl == dn) != 0 {
		goto bP
	}
	R = aT
bQ:
	g1 = m.G1
	if g1 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hc = m.G1
	if hc == 1 {
		q = bQ
		r = H
		s = aS
		t = ag
		u = aP
		v = aQ
		w = c
		x = aR
		y = g
		z = h
		A = 8
		goto a
	}
	bW = dr
	goto aB
bJ:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(bS)))
	gN = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	al = gM
	dj = gN
	dk = gO
	goto bK
bS:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = 0
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = al
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = aU
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	dr = 0
	goto m
bL:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	dl = gV
	goto bM
bN:
	dm = al >> 31
	gX = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = gX
	aU = dm ^ al - dm
	goto bO
bP:
	bT = 1
	m.StepsLeft = b - 1
	gZ = Fn3147(m, aT, bT, bT)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == bT {
		goto bS
	}
	R = gZ
	goto bQ
bR:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if bU&16384 != 0 {
		goto bT
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = aU
	dp = bU
	dq = 1
bU:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = dq
	if al < 0 {
		goto bV
	}
bW:
	dr = R
	goto m
bT:
	do = bU&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	dp = do
	dq = aU
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(R))) = dp & -8193
	goto bW
aD:
	du = aP
	goto aE
aF:
	if C != 0 {
		goto bX
	}
	an = ah
bY:
	if C != 0 {
		goto bZ
	}
	ao = B + 1
b0:
	dv = base.B2i32(ao < an)
	if ao < an {
		d = S
		cx = B
		cy = dv
		cz = T
		Y = C
		K = an
		c = ao
		Z = I
		goto z
	}
	bX = dv
	bY = an
	bZ = ao
	goto aG
bX:
	an = B
	goto bY
bZ:
	ao = c
	goto b0
aH:
	if I != 0 {
		aV = S
		ap = B
		aW = bX
		aX = T
		aY = C
		aZ = bY
		U = bZ
		a0 = I
		goto e
	}
	D = 2
	goto b
aI:
	dx = 1
	D = U<<(uint(dx)%32) | dx
	goto b
aJ:
	b0 = 0
	hj = m.G1
	if hj == 2 {
		goto b1
	}
	aq = U
	dy = b0
	dz = b0
b2:
	hr = m.G1
	if hr == 2 {
		goto b3
	}
	dA = b0
b4:
	hy = m.G1
	if hy == 0 {
		goto b5
	}
	a1 = dy
	a2 = dz
b6:
	hA = m.G1
	dC = 0
	if base.B2i32(hA == dC)|base.B2i32(dA == dC) != 0 {
		goto b7
	}
	V = a1
b8:
	hD = m.G1
	if hD == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hO = m.G1
	if hO == 1 {
		q = aV
		r = ap
		s = aW
		t = aX
		u = aY
		v = aZ
		w = U
		x = a0
		y = g
		z = h
		A = 9
		goto a
	}
	dH = dG
	goto aK
b1:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 12
	hn = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	hp = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aq = ho
	dy = hp
	dz = hq
	goto b2
ca:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aq
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = a2
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	dG = 0
	goto n
b3:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	dA = hx
	goto b4
b5:
	dB = aq >> 31
	hz = *(*int32)(unsafe.Add(a, _consts[38]))
	a1 = hz
	a2 = dB ^ aq - dB
	goto b6
b7:
	b2 = 1
	m.StepsLeft = b - 1
	hB = Fn3147(m, a1, b2, b2)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == b2 {
		goto ca
	}
	V = hB
	goto b8
b9:
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b3&16384 != 0 {
		goto cb
	}
	hE = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = a2
	dE = b3
	dF = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = dF
	if aq < 0 {
		goto cd
	}
ce:
	dG = V
	goto n
cb:
	dD = b3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	dE = dD
	dF = a2
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(V))) = dE & -8193
	goto ce
aL:
	m.G0 = J + 16
	m.StepsLeft = b
	return D
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cj, ck, cl, cm, cn, i, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var d, an, c, e, E, bj, V, bk, f, cx, cy, cz, cA, cB, cC, cD int32
	var r, cE, bl, ao, F, W, j, cF, X, cG, Y, ap, cH, bm, G, Z int32
	var H, k, cI, bn, cJ, cK, s, cL, cM, cN, aa, ab, aq, cO, cP, ar int32
	var bo, as, bp, t, u, bq, at, br, bs, bt, au, bu, ac, bv, bw, bx int32
	var av, aw, by, bz, bA, ax, bB, bC, bD, bE, bF, bG, ay, bH, ad, az int32
	var o, cQ, bI, aA, cR, bJ, I, aB, ae, cS, cT, J, aC, af, aD, cU int32
	var bK, aE, ag, ah, aF, cV, cW, bL, cX, g, cY, aG, cZ, c0, aH, ai int32
	var bM, bN, c1, aj, v, w, h, c2, c3, c4, l, c5, bO, c6, ak, bP int32
	var bQ, bR, aI, aJ, aK, aL, bS, al, bT, aM, aN, aO, bU, bV, bW, bX int32
	var bY, bZ, aP, aQ, aR, aS, b0, b1, aT, aU, aV, aW, aX, c7, c8, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, c9, b2, da, b3, x, y, z, A, p int32
	var B, C, D, db, a6, a7, a8, a9, ba, bb, bc, bd, dc, dd, be, de int32
	var df, dg, K, L, N, O, P, Q, R, S, T, dh, di, dj, dk, dl int32
	var dm, n, dn, do, dp int32
	var b4, U, b5, dq, b6, dr, ds, b7, am, dt, du, b8, dv, dw, b9, dx int64
	var bf, ca, cb, dy, cc, dz, cd, ce, bg, bh, cf, cg, ch, dA, bi, dB int64
	var ci, dC, dD int64
	q = 0
	b4 = 0
	cj = m.G1
	if cj == 2 {
		goto f
	}
	d = l0
	an = l1
	c = l2
	e = l3
	E = q
	bj = q
	V = q
	bk = q
	f = q
g:
	cx = m.G1
	if cx == 2 {
		goto h
	}
	r = q
i:
	cE = m.G1
	if cE == 0 {
		goto j
	}
	F = an
	W = bj
	j = bk
k:
	cF = m.G1
	if cF == 0 {
		goto l
	}
	G = F
	Z = E
	H = W
	k = V
m:
	cI = m.G1
	bn = 0
	if base.B2i32(cI == bn)|base.B2i32(r == bn) != 0 {
		goto n
	}
	s = Z
o:
	cL = m.G1
	if cL == 0 {
		goto p
	}
	bH = G
	ad = s
	az = H
	o = k
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	ag = d
	ah = bH
	aF = az
s:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	g = f
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	aj = ag
	v = ah
	w = aF
	h = o
w:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	l = ad
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	aT = aj
	aU = v
	aV = c
	aW = e
	aX = w
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(r == 3) != 0 {
		goto B
	}
C:
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = l
	a3 = aX
	a4 = h
	a5 = g
c:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	b3 = aY
E:
	x = b3
	y = aZ
	z = a0
	A = a1
	p = a2
	B = a3
	C = a4
	D = a5
a:
	db = m.G1
	if db == 0 {
		goto F
	}
	a6 = x
	a7 = y
	a8 = z
	a9 = A
	ba = p
	bb = B
	bc = C
	bd = D
d:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	be = a6
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(r == 4) != 0 {
		goto I
	}
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = co
	an = cw
	c = cp
	e = cq
	E = cs
	bj = cr
	V = ct
	bk = cu
	f = cv
	goto g
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = T
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = S
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	r = cD
	goto i
j:
	bl = m.G0
	ao = bl - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = d
	F = base.B2i32(an == 0)
	W = bl
	j = ao
	goto k
l:
	if F != 0 {
		bH = F
		ad = E
		az = W
		o = V
		goto q
	}
	if c < 0 {
		a6 = d
		a7 = F
		a8 = c
		a9 = e
		ba = E
		bb = W
		bc = V
		bd = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&16384 == 0 {
		goto L
	}
	Y = int32(uint32(X)>>15) & 511
M:
	ap = Y + c
	if 536870910 < ap {
		a6 = d
		a7 = X
		a8 = c
		a9 = e
		ba = E
		bb = ap
		bc = Y
		bd = f
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, _consts[38]))
	bm = 1
	G = int32(uint32(X)>>13) & bm
	Z = cH
	H = ap + bm
	k = Y
	goto m
L:
	cG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = cG
	goto M
n:
	m.StepsLeft = b - 1
	cJ = Fn3147(m, Z, H, G)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		K = d
		L = G
		N = c
		O = e
		P = Z
		Q = H
		R = k
		S = f
		T = 0
		goto b
	}
	s = cJ
	goto o
p:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cM&64 != 0 {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aa = cN
O:
	if c == 0 {
		aq = G
		goto e
	}
	ab = c << 2
	if ab == 0 {
		aq = ab
		goto e
	}
	base.MemoryFill(m, aa, int32(0), ab)
	aq = ab
e:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cO&64 != 0 {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = cP
Q:
	bo = 2
	if k != 0 {
		goto R
	}
	bE = aq
	bF = e
	bG = H
	ay = 0
S:
	*(*int32)(unsafe.Add(a, uint32(aa+k<<(uint(bo)%32)+c<<(uint(bo)%32)))) = ay
	aY = ay
	aZ = bE
	a0 = c
	a1 = bF
	a2 = s
	a3 = bG
	a4 = k
	a5 = f
	goto c
N:
	aa = s + 12
	goto O
P:
	ar = d + 12
	goto Q
R:
	as = k & 3
	bp = aa + c<<2
	U = base.I64_extend_i32_u(e)
	if 4 <= uint32(k) {
		goto T
	}
	bv = ar
	bw = bp
	bx = e
	ca = b4
U:
	av = bv
	aw = bw
	by = as
	cb = ca
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	cc = dy << (uint(U) % 64)
	dz = cb | cc
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(dz)
	bz = 4
	bA = aw + bz
	cd = int64(uint64(cc) >> 32)
	ax = by - 1
	if ax != 0 {
		av = av + bz
		aw = bA
		by = ax
		cb = cd
		goto V
	}
	bB = bA
	bC = bx
	bD = ax
	ce = cd
W:
	bE = bB
	bF = bC
	bG = bD
	ay = base.I32_wrap_i64(ce)
	goto S
T:
	t = ar
	u = bp
	bq = k & -4
	b5 = b4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	b6 = dq << (uint(U) % 64)
	dr = b5 | b6
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(dr)
	at = 4
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(t+at))))
	b7 = ds << (uint(U) % 64)
	am = 32
	dt = b7 | int64(uint64(b6)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u+at))) = uint32(dt)
	br = 8
	du = int64(*(*uint32)(unsafe.Add(a, uint32(t+br))))
	b8 = du << (uint(U) % 64)
	dv = b8 | int64(uint64(b7)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u+br))) = uint32(dv)
	bs = 12
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(t+bs))))
	b9 = dw << (uint(U) % 64)
	dx = b9 | int64(uint64(b8)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u+bs))) = uint32(dx)
	bt = 16
	au = u + bt
	bu = t + bt
	bf = int64(uint64(b9) >> (uint(am) % 64))
	ac = bq - at
	if ac != 0 {
		t = bu
		u = au
		bq = ac
		b5 = bf
		goto X
	}
	if as == 0 {
		bB = au
		bC = ac
		bD = as
		ce = bf
		goto W
	}
	bv = bu
	bw = au
	bx = ac
	ca = bf
	goto U
r:
	if 0 <= c {
		goto Y
	}
	I = az
Z:
	aB = 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&8192 != 0 {
		x = d
		y = ae
		z = c
		A = e
		p = aB
		B = I
		C = o
		D = f
		goto a
	}
	if ae&16384 == 0 {
		goto aa
	}
	J = int32(uint32(ae)>>15) & 511
	aC = d + 12
ab:
	if J == 0 {
		x = aC
		y = J
		z = c
		A = e
		p = aB
		B = I
		C = o
		D = f
		goto a
	}
	af = J<<2 + aC - 4
	aD = J
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if cU != 0 {
		goto ad
	}
	bK = af - 4
	aE = aD - 1
	if aE != 0 {
		af = bK
		aD = aE
		goto ac
	}
	x = bK
	y = aE
	z = c
	A = e
	p = aB
	B = I
	C = o
	D = f
	goto a
ae:
	ag = j + 12
	ah = j + 8
	aF = aA
	goto s
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bI & 16384
	if aA == 0 {
		goto af
	}
	bJ = int32(uint32(bI)>>15) & 511
ag:
	if uint32(c) < uint32(bJ) {
		goto ae
	}
	I = aA
	goto Z
af:
	cR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bJ = cR
	goto ag
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	J = cS
	aC = cT
	goto ab
ad:
	x = af
	y = aD
	z = c
	A = e
	p = -1
	B = I
	C = o
	D = f
	goto a
t:
	m.StepsLeft = b - 1
	cW = Fn3226(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	bL = 1
	cX = m.G1
	if cX == bL {
		K = ag
		L = ah
		N = c
		O = e
		P = ad
		Q = aF
		R = o
		S = f
		T = bL
		goto b
	}
	g = cW
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if cZ&64 != 0 {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	aH = c0
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = base.B2i32(c < ai)
	if bM == 0 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[38]))
	aj = c1
	v = ai
	w = aH
	h = ai - c
	goto w
ah:
	aH = aG + 12
	goto ai
aj:
	if g != 0 {
		goto ak
	}
	bN = 1
al:
	x = bM
	y = ai
	z = c
	A = e
	p = bN
	B = aH
	C = o
	D = g
	goto a
ak:
	bN = -1
	goto al
x:
	m.StepsLeft = b - 1
	c3 = Fn3147(m, aj, h, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		K = aj
		L = v
		N = c
		O = e
		P = ad
		Q = w
		R = h
		S = g
		T = 2
		goto b
	}
	l = c3
	goto y
z:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO&16384 != 0 {
		goto am
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ak = c6
an:
	if g != 0 {
		goto ao
	}
	bg = 0
ap:
	bP = c << 2
	bQ = bP + w
	bh = base.I64_extend_i32_u(e)
	if v != c+1 {
		goto aq
	}
	bU = 0
	bV = v
	bW = c
	bX = e
	bY = w
	ci = bg
ar:
	bZ = (h + (bU ^ -1)) << 2
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(bZ+bQ))))
	dD = int64(uint64(dC|ci<<32) >> (uint(bh) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ak+bZ))) = uint32(dD)
	aP = bV
	aQ = bW
	aR = bX
	aS = bY
as:
	if g != 0 {
		goto at
	}
	b0 = 8192
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = bO&-8193 | b0
	b1 = base.B2i32(g == 0)
	if g == 0 {
		aY = b1
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = l
		a3 = aS
		a4 = h
		a5 = g
		goto c
	}
	aT = b1
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
	goto A
am:
	ak = l + 12
	goto an
ao:
	bg = 4294967295
	goto ap
aq:
	bR = v<<2 - 4
	aI = h & -2
	aJ = 0
	aK = ak + (bR - bP)
	aL = bR + w
	cf = bg
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 32
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(aL))))
	dA = int64(uint64(cf<<(uint(cg)%64)|ch) >> (uint(bh) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aK))) = uint32(dA)
	bS = 2
	al = (h + (aJ ^ 1073741822)) << (uint(bS) % 32)
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(al+bQ))))
	dB = int64(uint64(ch<<(uint(cg)%64)|bi) >> (uint(bh) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ak+al))) = uint32(dB)
	bT = 8
	aM = aL - bT
	aN = aK - bT
	aO = aJ + bS
	if aI != aO {
		aJ = aO
		aK = aN
		aL = aM
		cf = bi
		goto av
	}
	if h&1 == 0 {
		aP = aN
		aQ = aI
		aR = al
		aS = aM
		goto as
	}
	bU = aO
	bV = aN
	bW = aI
	bX = al
	bY = aM
	ci = bi
	goto ar
at:
	b0 = 0
	goto au
B:
	m.StepsLeft = b - 1
	Fn3160(m, l)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		K = aT
		L = aU
		N = aV
		O = aW
		P = l
		Q = aX
		R = h
		S = g
		T = 3
		goto b
	}
	goto C
D:
	b2 = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b2
	da = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = da
	goto E
F:
	m.G0 = j + 16
	m.StepsLeft = b
	return p
G:
	dd = *(*int32)(unsafe.Add(a, _consts[10]))
	be = dd
	goto H
I:
	m.StepsLeft = b - 1
	Fn3887(m, be, 16861462, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		K = be
		L = a7
		N = a8
		O = a9
		P = ba
		Q = bb
		R = bc
		S = bd
		T = 4
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, dC, dD, dE, dF, dG, B, dH, dI, dJ, dK, dL, dM, dN, dO, d int32
	var bT, V, F, r, bU, al, bf, dP, dQ, dR, dS, dT, dU, dV, f, dW int32
	var bV, bW, bg, g, dX, bX, H, dY, dZ, d0, d1, d2, W, d3, d4, d5 int32
	var d6, d7, bY, bZ, b0, bh, am, d8, d9, ea, eb, ec, ed, ee, an, ef int32
	var eg, b1, eh, ei, X, ao, ap, ej, b2, ek, b3, el, em, bi, en, aq int32
	var eo, b4, ar, ep, eq, b5, er, Y, es, b6, b7, bj, bk, et, eu, ev int32
	var b8, ew, b9, ex, bl, bm, bn, bo, ey, ez, eA, eB, eC, eD, Z, eE int32
	var eF, eG, ca, eH, e, eI, eJ, as, eK, bp, cb, bq, eL, br, eM, eN int32
	var eO, eP, eQ, cc, eR, eS, cd, ce, eT, eU, eV, eW, eX, eY, eZ, cf int32
	var e0, e1, cg, e2, at, au, e3, e4, ch, av, e5, ci, e6, e7, cj, bs int32
	var e8, e9, fa, fb, fc, fd, fe, ck, ff, fg, fh, cl, cm, fi, s, fj int32
	var fk, cn, co, fl, aw, I, fm, ax, fn, fo, ay, aa, ab, fp, fq, fr int32
	var az, fs, cp, ft, cq, cr, aA, aB, aC, J, fu, cs, ct, cu, cv, bt int32
	var ac, K, aD, fv, fw, fx, aE, t, fy, bu, cw, bv, fz, bw, fA, fB int32
	var fC, fD, fE, cx, fF, fG, cy, cz, fH, fI, fJ, fK, fL, fM, fN, cA int32
	var fO, fP, cB, fQ, aF, aG, fR, fS, cC, aH, fT, cD, fU, fV, cE, bx int32
	var fW, fX, fY, fZ, f0, f1, f2, cF, f3, f4, f5, cG, f6, u, f7, f8 int32
	var cH, f9, cI, L, aI, ga, aJ, gb, gc, aK, ad, ae, gd, ge, gf, aL int32
	var gg, cJ, gh, cK, cL, N, aM, aN, aO, cM, gi, cN, by, bz, bA, bB int32
	var aP, gj, cO, cP, bC, gk, cQ, c, cR, af, aQ, O, gl, aR, gm, gn int32
	var bD, gp, bE, cS, cT, bF, P, gq, bG, gr, gs, gt, gu, gv, cU, gw int32
	var gx, cV, cW, gy, gz, gA, gB, gC, gD, gE, cX, gF, gG, cY, gH, aS int32
	var aT, gI, gJ, cZ, aU, gK, c0, gL, gM, c1, bH, gN, gO, gP, gQ, gR int32
	var gS, gT, c2, gU, gV, gW, c3, gX, v, gY, gZ, g0, g1, c4, Q, aV int32
	var g2, aW, g3, g4, aX, ag, ah, g5, g6, g7, aY, g8, c5, g9, c6, c7 int32
	var R, aZ, a0, a1, ha, c8, c9, da, db, ai, w, x, a2, hb, dc, hc int32
	var dd, hd, C, he, de, df, dg, a3, bI, hf, hg, hh, dh, G, y, D int32
	var h, hi, hj, a4, hk, bJ, bK, di, dj, bL, S, hl, bM, hm, hn, ho int32
	var hp, hq, dk, hr, hs, dl, dm, ht, hu, hv, hw, hx, hy, hz, dn, hA int32
	var hB, do, hC, a5, a6, hD, hE, dp, a7, hF, dq, hG, hH, dr, bN, hI int32
	var hJ, hK, hL, hM, hN, hO, ds, hP, hQ, hR, dt, hS, z, hT, hU, du int32
	var hV, dv, T, a8, hW, a9, hX, hY, ba, aj, ak, hZ, h0, h1, bb, h2 int32
	var dw, h3, dx, dy, U, bc, bd, be, dz, h4, dA, bO, bP, bQ, bR, bS int32
	var h5, dB, h6, i, j, k, l, n, o, p, q, h7, h8, h9, ia, ib int32
	var ic, E, id, ie, ig int32
	A = 0
	dC = m.G1
	if dC == 2 {
		goto y
	}
	d = l0
	bT = A
	V = A
	F = A
	r = A
	bU = A
	al = A
	bf = A
z:
	dP = m.G1
	if dP == 2 {
		goto A
	}
	f = A
B:
	dW = m.G1
	if dW == 0 {
		goto C
	}
	bg = bT
	g = bU
D:
	dX = m.G1
	bX = 0
	if base.B2i32(dX == bX)|base.B2i32(f == bX) != 0 {
		goto E
	}
	e = bf
F:
	eI = m.G1
	if eI == 0 {
		goto G
	}
	as = bg
H:
	eK = m.G1
	if eK == 0 {
		goto I
	}
	bq = as
J:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	s = bq
L:
	fj = m.G1
	if fj == 0 {
		goto M
	}
	aw = V
	I = al
N:
	fm = m.G1
	if fm == 0 {
		goto O
	}
	ay = s
	aa = aw
	ab = F
P:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	az = ay
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	cq = az
	cr = I
T:
	aA = cq
	aB = aa
	aC = ab
	J = cr
c:
	fu = m.G1
	if fu != 0 {
		goto U
	}
	cs = d + 16
	if J != 0 {
		goto V
	}
	ct = cs
W:
	cu = cs
	cv = ct
X:
	bt = cu
	ac = aB
	K = aC
	aD = cv
h:
	fv = m.G1
	if fv == 0 {
		goto Y
	}
	aE = bt
	t = aD
Z:
	fy = m.G1
	if fy == 0 {
		goto aa
	}
	bv = aE
ab:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 3) != 0 {
		goto ac
	}
	u = ac
ad:
	f7 = m.G1
	if f7 == 0 {
		goto ae
	}
	L = bv
	aI = K
af:
	ga = m.G1
	if ga == 0 {
		goto ag
	}
	aK = u
	ad = aI
	ae = r
ah:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	aL = aK
aj:
	gg = m.G1
	if gg == 0 {
		goto ak
	}
	cK = L
	cL = aL
al:
	N = cK
	aM = cL
	aN = ad
	aO = ae
d:
	if N != 0 {
		goto am
	}
	cM = d + 16
an:
	gi = m.G1
	if gi != 0 {
		goto ao
	}
	cN = cM
ap:
	by = N
	bz = aM
	bA = aN
	bB = aO
	aP = cN
i:
	gj = m.G1
	if gj == 0 {
		goto aq
	}
	cP = aP
	bC = by
ar:
	gk = m.G1
	if bC != 0 {
		goto as
	}
	cQ = 1
at:
	if cQ != 0 {
		goto au
	}
av:
	h6 = m.G1
	if h6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 32
	dG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	dI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d = dH
	bT = dI
	V = dO
	F = dJ
	r = dK
	bU = dL
	al = dM
	bf = dN
	goto z
a:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = q
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 32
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
	f = dV
	goto B
C:
	bV = m.G0
	bW = bV - 16
	m.G0 = bW
	bg = bV
	g = bW
	goto D
E:
	H = 0
	dY = m.G1
	if dY == 2 {
		goto ax
	}
	bY = H
	bZ = H
	b0 = H
	bh = H
	am = H
ay:
	d8 = m.G1
	if d8 == 2 {
		goto az
	}
	an = H
aA:
	ef = m.G1
	if ef == 0 {
		goto aB
	}
	X = bY
	ao = bZ
	ap = b0
aC:
	ej = m.G1
	if ao != 0 {
		goto aD
	}
	b2 = 1
aE:
	if b2 != 0 {
		goto aF
	}
	aq = X
aG:
	eo = m.G1
	if eo == 0 {
		goto aH
	}
	ar = ao
aI:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(an == 1) != 0 {
		goto aJ
	}
	Y = aq
aK:
	es = m.G1
	if es == 0 {
		goto aL
	}
	bj = ar
	bk = am
aM:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(an == 2) != 0 {
		goto aN
	}
	b8 = bh
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
aQ:
	b9 = Y
aR:
	ex = m.G1
	if ex == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eH = m.G1
	if eH == 1 {
		i = d
		j = bg
		k = V
		l = F
		n = r
		o = al
		p = bf
		q = 0
		goto a
	}
	e = ca
	goto F
ax:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bY = d3
	bZ = d4
	b0 = d5
	bh = d7
	am = d6
	goto ay
e:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bo
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bh
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	ca = 0
	goto j
az:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	an = ee
	goto aA
aB:
	eg = m.G0
	b1 = eg - 16
	m.G0 = b1
	eh = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	ei = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	X = eh
	ao = base.B2i32(ei == 0)
	ap = b1
	goto aC
aD:
	b2 = ej
	goto aE
aF:
	ek = m.G1
	b3 = 0
	if base.B2i32(ek == b3)|base.B2i32(an == b3) != 0 {
		goto aT
	}
	bi = X
aU:
	en = m.G1
	if en == 0 {
		b9 = bi
		goto aR
	}
	aq = bi
	goto aG
aT:
	m.StepsLeft = b - 1
	el = Fn4357(m, X, 8199, 24)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bl = X
		bm = ao
		bn = am
		bo = 0
		goto e
	}
	bi = el
	goto aU
aH:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b4
	ar = b4
	goto aI
aJ:
	m.StepsLeft = b - 1
	eq = Fn4356(m, ar, aq, 7, 24)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	er = m.G1
	if er == b5 {
		bl = aq
		bm = ar
		bn = am
		bo = b5
		goto e
	}
	Y = eq
	goto aK
aL:
	b6 = Y + 20
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = Y + 12
	*(*int64)(unsafe.Add(a, uint32(b7))) = 0
	bj = b6
	bk = b7
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bl = Y
		bm = bj
		bn = bk
		bo = 2
		goto e
	}
	b8 = eu
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8
	goto aQ
aS:
	m.G0 = ap + 16
	ca = b9
	goto j
G:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	as = base.B2i32(eJ&1 == 0)
	goto H
I:
	if as == 0 {
		goto aV
	}
	cb = as
aW:
	bt = cb
	ac = V
	K = F
	aD = d + 16
	goto h
aX:
	bq = bp
	goto J
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bp != 0 {
		goto aX
	}
	cb = bp
	goto aW
K:
	br = 0
	eM = m.G1
	if eM == 2 {
		goto aY
	}
	cd = br
	ce = br
aZ:
	eT = m.G1
	if eT == 2 {
		goto a0
	}
	cf = br
a1:
	e0 = m.G1
	if e0 == 0 {
		goto a2
	}
	at = cd
	au = ce
a3:
	e3 = m.G1
	if e3 == 0 {
		goto a4
	}
	av = at
a5:
	e5 = m.G1
	ci = 0
	if base.B2i32(e5 == ci)|base.B2i32(cf == ci) != 0 {
		goto a6
	}
	cj = av
a7:
	bs = cj
k:
	e8 = m.G1
	if e8 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = 1
	fi = m.G1
	if fi == cm {
		i = d
		j = bq
		k = V
		l = F
		n = r
		o = al
		p = e
		q = cm
		goto a
	}
	s = cl
	goto L
aY:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	eS = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = eR
	ce = eS
	goto aZ
a9:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = av
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = au
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cl = 0
	goto l
a0:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cf = eZ
	goto a1
a2:
	e1 = m.G0
	cg = e1 - 16
	m.G0 = cg
	e2 = *(*int32)(unsafe.Add(a, _consts[41]))
	at = e2
	au = cg
	goto a3
a4:
	if at == 0 {
		goto ba
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[42]))
	if e4 == 0 {
		bs = at
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ch
	av = ch
	goto a5
ba:
	bs = 18712896
	goto k
a6:
	m.StepsLeft = b - 1
	e6 = Fn8755(m, av)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto a9
	}
	cj = e6
	goto a7
a8:
	m.G0 = au + 16
	cl = bs
	goto l
M:
	if s == 0 {
		goto m
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if fk != 0 {
		goto m
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if cn == 0 {
		bt = s
		ac = cn
		K = F
		aD = d + 16
		goto h
	}
m:
	co = 0
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = base.B2i32(fl&1 == co)
	I = co
	goto N
O:
	if aw != 0 {
		aA = s
		aB = aw
		aC = F
		J = I
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+96)))
	fn = base.B2i32(ax == 0)
	if ax == 0 {
		aA = s
		aB = ax
		aC = fn
		J = I
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = fo
	aa = ax
	ab = g + 12
	goto P
Q:
	m.StepsLeft = b - 1
	fq = Fn7354(m, aa, ay, ab)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = d
		j = ay
		k = aa
		l = ab
		n = r
		o = I
		p = e
		q = 2
		goto a
	}
	az = fq
	goto R
S:
	cp = base.B2i32(az == 0)
	if az == 0 {
		aA = cp
		aB = aa
		aC = ab
		J = I
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = cp
	cr = ft
	goto T
U:
	cu = aA
	cv = J
	goto X
V:
	ct = J
	goto W
Y:
	fw = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aE = base.B2i32(fx&1 == 0)
	t = fw
	goto Z
aa:
	if aE == 0 {
		goto bb
	}
	cw = aE
bc:
	by = cw
	bz = ac
	bA = K
	bB = r
	aP = d + 16
	goto i
bd:
	bv = bu
	goto ab
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bu != 0 {
		goto bd
	}
	cw = bu
	goto bc
ac:
	bw = 0
	fA = m.G1
	if fA == 2 {
		goto be
	}
	cy = bw
	cz = bw
bf:
	fH = m.G1
	if fH == 2 {
		goto bg
	}
	cA = bw
bh:
	fO = m.G1
	if fO == 0 {
		goto bi
	}
	aF = cy
	aG = cz
bj:
	fR = m.G1
	if fR == 0 {
		goto bk
	}
	aH = aF
bl:
	fT = m.G1
	cD = 0
	if base.B2i32(fT == cD)|base.B2i32(cA == cD) != 0 {
		goto bm
	}
	cE = aH
bn:
	bx = cE
n:
	fW = m.G1
	if fW == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f6 = m.G1
	if f6 == 1 {
		i = d
		j = bv
		k = ac
		l = K
		n = r
		o = t
		p = e
		q = 3
		goto a
	}
	u = cG
	goto ad
be:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	fG = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = fF
	cz = fG
	goto bf
bp:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aH
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aG
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 8
	cG = 0
	goto o
bg:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cA = fN
	goto bh
bi:
	fP = m.G0
	cB = fP - 16
	m.G0 = cB
	fQ = *(*int32)(unsafe.Add(a, _consts[41]))
	aF = fQ
	aG = cB
	goto bj
bk:
	if aF == 0 {
		goto bq
	}
	fS = *(*int32)(unsafe.Add(a, _consts[42]))
	if fS == 0 {
		bx = aF
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cC
	aH = cC
	goto bl
bq:
	bx = 18712896
	goto n
bm:
	m.StepsLeft = b - 1
	fU = Fn8755(m, aH)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bp
	}
	cE = fU
	goto bn
bo:
	m.G0 = aG + 16
	cG = bx
	goto o
ae:
	if u == 0 {
		goto p
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if f8 != 0 {
		goto p
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if cH == 0 {
		by = cH
		bz = u
		bA = K
		bB = r
		aP = d + 16
		goto i
	}
p:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cI = 0
	L = cI
	aI = base.B2i32(f9&1 == cI)
	goto af
ag:
	if aI != 0 {
		N = L
		aM = u
		aN = aI
		aO = r
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+96)))
	gb = base.B2i32(aJ == 0)
	if aJ == 0 {
		N = L
		aM = u
		aN = aJ
		aO = gb
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = gc
	ad = aJ
	ae = g + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	ge = Fn7354(m, ad, aK, ae)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		i = d
		j = L
		k = aK
		l = ad
		n = ae
		o = t
		p = e
		q = 4
		goto a
	}
	aL = ge
	goto aj
ak:
	cJ = base.B2i32(aL == 0)
	if aL == 0 {
		N = L
		aM = cJ
		aN = ad
		aO = ae
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cK = gh
	cL = cJ
	goto al
am:
	cM = N
	goto an
ao:
	cN = d
	goto ap
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	cP = cO
	bC = base.B2i32(cO == 0)
	goto ar
as:
	cQ = gk
	goto at
au:
	c = cP
	cR = bC
	af = bz
	aQ = bA
	O = bB
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl != 0 {
		goto bs
	}
	aR = base.B2i32(c == t)
bt:
	gm = m.G1
	if gm == 0 {
		goto bu
	}
	bD = aR
bv:
	gp = m.G1
	if gp == 0 {
		goto bw
	}
	bF = bD
	P = aQ
bx:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 5) != 0 {
		goto by
	}
	v = af
bz:
	gY = m.G1
	if gY == 0 {
		goto bA
	}
	Q = bF
	aV = O
bB:
	g2 = m.G1
	if g2 == 0 {
		goto bC
	}
	aX = v
	ag = P
	ah = aV
bD:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(f == 6) != 0 {
		goto bE
	}
	aY = aX
bF:
	g8 = m.G1
	if g8 == 0 {
		goto bG
	}
	c6 = Q
	c7 = aY
bH:
	R = c6
	aZ = c7
	a0 = ag
	a1 = ah
f:
	ha = m.G1
	if ha != 0 {
		goto bI
	}
	c8 = c + 16
	if R != 0 {
		goto bJ
	}
	c9 = c8
bK:
	da = c8
	db = c9
bL:
	ai = da
	w = a0
	x = a1
	a2 = db
q:
	hb = m.G1
	if hb == 0 {
		goto bM
	}
	a3 = a2
	bI = ai
bN:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 7) != 0 {
		goto bO
	}
	dh = a3
bP:
	G = dh
	y = bI
	D = w
	h = x
b:
	hi = m.G1
	if hi == 0 {
		goto bQ
	}
	a4 = G
bR:
	hk = m.G1
	if hk == 0 {
		goto bS
	}
	bL = a4
	S = D
bT:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 8) != 0 {
		goto bU
	}
	z = y
bV:
	hT = m.G1
	if hT == 0 {
		goto bW
	}
	T = bL
	a8 = h
bX:
	hW = m.G1
	if hW == 0 {
		goto bY
	}
	ba = z
	aj = S
	ak = a8
bZ:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 9) != 0 {
		goto b0
	}
	bb = ba
b1:
	h2 = m.G1
	if h2 == 0 {
		goto b2
	}
	dx = T
	dy = bb
b3:
	U = dx
	bc = dy
	bd = aj
	be = ak
g:
	if U != 0 {
		goto b4
	}
	dz = c + 16
b5:
	h4 = m.G1
	if h4 != 0 {
		goto b6
	}
	dA = dz
b7:
	bO = U
	bP = bc
	bQ = bd
	bR = be
	bS = dA
r:
	h5 = m.G1
	if h5 == 0 {
		goto b8
	}
b9:
	goto av
bs:
	aR = cR
	goto bt
bu:
	if aR != 0 {
		G = aR
		y = af
		D = aQ
		h = O
		goto b
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bD = base.B2i32(gn&1 == 0)
	goto bv
bw:
	if bD == 0 {
		goto ca
	}
	cT = aQ
cb:
	ai = af
	w = cT
	x = O
	a2 = c + 16
	goto q
cc:
	bF = cS
	P = bE
	goto bx
ca:
	bE = c + 96
	cS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cS != 0 {
		goto cc
	}
	cT = bE
	goto cb
by:
	bG = 0
	gr = m.G1
	if gr == 2 {
		goto cd
	}
	cV = bG
	cW = bG
ce:
	gy = m.G1
	if gy == 2 {
		goto cf
	}
	cX = bG
cg:
	gF = m.G1
	if gF == 0 {
		goto ch
	}
	aS = cV
	aT = cW
ci:
	gI = m.G1
	if gI == 0 {
		goto cj
	}
	aU = aS
ck:
	gK = m.G1
	c0 = 0
	if base.B2i32(gK == c0)|base.B2i32(cX == c0) != 0 {
		goto cl
	}
	c1 = aU
cm:
	bH = c1
s:
	gN = m.G1
	if gN == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gX = m.G1
	if gX == 1 {
		i = c
		j = bF
		k = af
		l = P
		n = O
		o = t
		p = e
		q = 5
		goto a
	}
	v = c3
	goto bz
cd:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cU)))
	gx = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = gw
	cW = gx
	goto ce
co:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aU
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = aT
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 8
	c3 = 0
	goto t
cf:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cX = gE
	goto cg
ch:
	gG = m.G0
	cY = gG - 16
	m.G0 = cY
	gH = *(*int32)(unsafe.Add(a, _consts[41]))
	aS = gH
	aT = cY
	goto ci
cj:
	if aS == 0 {
		goto cp
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if gJ == 0 {
		bH = aS
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cZ
	aU = cZ
	goto ck
cp:
	bH = 18712896
	goto s
cl:
	m.StepsLeft = b - 1
	gL = Fn8755(m, aU)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto co
	}
	c1 = gL
	goto cm
cn:
	m.G0 = aT + 16
	c3 = bH
	goto t
bA:
	if v == 0 {
		goto u
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+72))))
	if gZ != 0 {
		goto u
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if g0 == 0 {
		ai = v
		w = P
		x = O
		a2 = c + 16
		goto q
	}
u:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c4 = 0
	Q = c4
	aV = base.B2i32(g1&1 == c4)
	goto bB
bC:
	if aV != 0 {
		R = Q
		aZ = v
		a0 = P
		a1 = aV
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	g3 = base.B2i32(aW == 0)
	if aW == 0 {
		R = Q
		aZ = v
		a0 = aW
		a1 = g3
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = g4
	ag = aW
	ah = g + 12
	goto bD
bE:
	m.StepsLeft = b - 1
	g6 = Fn7354(m, ag, aX, ah)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		i = c
		j = Q
		k = aX
		l = ag
		n = ah
		o = t
		p = e
		q = 6
		goto a
	}
	aY = g6
	goto bF
bG:
	c5 = base.B2i32(aY == 0)
	if aY == 0 {
		R = Q
		aZ = c5
		a0 = ag
		a1 = ah
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = g9
	c7 = c5
	goto bH
bI:
	da = aZ
	db = R
	goto bL
bJ:
	c9 = R
	goto bK
bM:
	dc = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	hc = base.B2i32(dc != c)
	if dc != c {
		G = hc
		y = ai
		D = w
		h = x
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	hd = base.B2i32(dd&31 != 28)
	if dd&31 != 28 {
		G = hd
		y = ai
		D = w
		h = x
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	he = base.B2i32(C == 0)
	if C == 0 {
		G = C
		y = he
		D = w
		h = x
		goto b
	}
	de = C & 3
	if de != 0 {
		G = C
		y = de
		D = w
		h = x
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	dg = base.B2i32(df&31 != 3)
	if df&31 != 3 {
		G = C
		y = dg
		D = w
		h = x
		goto b
	}
	a3 = C
	bI = dg
	goto bN
bO:
	m.StepsLeft = b - 1
	hg = Fn2972(m, e, a3)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		i = c
		j = a3
		k = bI
		l = w
		n = x
		o = t
		p = e
		q = 7
		goto a
	}
	dh = hg
	goto bP
bQ:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a4 = base.B2i32(hj&1 == 0)
	goto bR
bS:
	if a4 == 0 {
		goto cq
	}
	di = a4
	dj = D
cr:
	bO = di
	bP = y
	bQ = dj
	bR = h
	bS = c + 16
	goto r
cs:
	bL = bK
	S = bJ
	goto bT
cq:
	bJ = c + 96
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 0 {
		goto cs
	}
	di = bK
	dj = bJ
	goto cr
bU:
	bM = 0
	hm = m.G1
	if hm == 2 {
		goto ct
	}
	dl = bM
	dm = bM
cu:
	ht = m.G1
	if ht == 2 {
		goto cv
	}
	dn = bM
cw:
	hA = m.G1
	if hA == 0 {
		goto cx
	}
	a5 = dl
	a6 = dm
cy:
	hD = m.G1
	if hD == 0 {
		goto cz
	}
	a7 = a5
cA:
	hF = m.G1
	dq = 0
	if base.B2i32(hF == dq)|base.B2i32(dn == dq) != 0 {
		goto cB
	}
	dr = a7
cC:
	bN = dr
v:
	hI = m.G1
	if hI == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hS = m.G1
	if hS == 1 {
		i = c
		j = bL
		k = y
		l = S
		n = h
		o = t
		p = e
		q = 8
		goto a
	}
	z = dt
	goto bV
ct:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 8
	hq = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(dk)))
	hs = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	dl = hr
	dm = hs
	goto cu
cE:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a7
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a6
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	dt = 0
	goto w
cv:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dn = hz
	goto cw
cx:
	hB = m.G0
	do = hB - 16
	m.G0 = do
	hC = *(*int32)(unsafe.Add(a, _consts[41]))
	a5 = hC
	a6 = do
	goto cy
cz:
	if a5 == 0 {
		goto cF
	}
	hE = *(*int32)(unsafe.Add(a, _consts[42]))
	if hE == 0 {
		bN = a5
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dp
	a7 = dp
	goto cA
cF:
	bN = 18712896
	goto v
cB:
	m.StepsLeft = b - 1
	hG = Fn8755(m, a7)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cE
	}
	dr = hG
	goto cC
cD:
	m.G0 = a6 + 16
	dt = bN
	goto w
bW:
	if z == 0 {
		goto x
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if hU != 0 {
		goto x
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if du == 0 {
		bO = du
		bP = z
		bQ = S
		bR = h
		bS = c + 16
		goto r
	}
x:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dv = 0
	T = dv
	a8 = base.B2i32(hV&1 == dv)
	goto bX
bY:
	if a8 != 0 {
		U = T
		bc = z
		bd = S
		be = a8
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	hX = base.B2i32(a9 == 0)
	if a9 == 0 {
		U = T
		bc = z
		bd = a9
		be = hX
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = hY
	aj = a9
	ak = g + 12
	goto bZ
b0:
	m.StepsLeft = b - 1
	h0 = Fn7354(m, aj, ba, ak)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		i = c
		j = T
		k = ba
		l = aj
		n = ak
		o = t
		p = e
		q = 9
		goto a
	}
	bb = h0
	goto b1
b2:
	dw = base.B2i32(bb == 0)
	if bb == 0 {
		U = T
		bc = dw
		bd = aj
		be = ak
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = h3
	dy = dw
	goto b3
b4:
	dz = U
	goto b5
b6:
	dA = c
	goto b7
b8:
	dB = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if dB != 0 {
		c = dB
		cR = bO
		af = bP
		aQ = bQ
		O = bR
		goto br
	}
	goto b9
aw:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ds, dt, du, dv, dw, e, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, am, O, a6, a7, a8, a9, ba, B, aC, H, w, x int32
	var y, dK, dL, dM, dN, dO, dP, dQ, h, dR, bZ, dS, b0, aD, dT, dU int32
	var dV, dW, dX, bb, dY, dZ, d0, aE, bc, b1, d1, d2, d3, d4, d5, d6 int32
	var d7, b2, d8, d9, bd, ea, b3, b4, eb, ec, b5, ed, ee, ef, eg, eh int32
	var ei, ej, be, ek, el, em, b6, en, bf, eo, d, ep, aF, bg, eq, U int32
	var P, V, bh, C, er, b7, I, es, b8, b9, ca, cb, bi, bj, aG, an int32
	var ao, bk, ap, et, aq, eu, ev, ew, ex, ey, ar, ez, eA, eB, eC, eD int32
	var aH, cc, cd, ce, cf, eE, eF, eG, eH, eI, eJ, eK, aI, eL, eM, cg int32
	var ch, ci, bl, eN, eO, as, at, au, aJ, eP, cj, aK, eQ, ck, eR, eS int32
	var av, eT, cl, W, cm, eU, cn, aL, eV, eW, co, eX, X, eY, bm, eZ int32
	var cp, e0, e1, bn, e2, e3, cq, e4, bo, bp, bq, br, e5, e6, e7, e8 int32
	var e9, fa, aw, fb, fc, fd, cr, cs, fe, c, ff, fg, ct, fh, fi, cu int32
	var cv, fj, aM, aN, aO, fk, fl, fm, cw, fn, cx, fo, fp, cy, aP, z int32
	var fq, cz, J, cA, K, cB, cC, cD, cE, L, D, cF, fr, aQ, cG, fs int32
	var ft, cH, fu, cI, E, N, aR, A, F, fv, cJ, fw, fx, Y, cK, fy int32
	var bs, fz, bt, bu, ax, aS, fA, fB, fC, Q, bv, fD, cL, cM, cN, cO int32
	var cP, bw, fE, cQ, fF, fG, cR, ay, bx, fH, fI, R, fJ, cS, fK, by int32
	var fL, fM, fN, fO, fP, aT, fQ, fR, fS, fT, Z, bz, bA, aU, fU, fV int32
	var fW, fX, fY, fZ, f0, aV, f1, cT, f2, f3, aa, f4, f5, cU, aW, f6 int32
	var f7, f8, cV, f9, az, ga, gb, aX, cW, gc, gd, ge, cX, bB, gf, cY int32
	var cZ, gg, gh, bC, c0, c1, gi, bD, bE, bF, bG, gj, gk, gl, gm, gn int32
	var gp, aY, gq, gr, gs, c2, gt, ab, gu, gv, gw, gx, gy, gz, c3, gA int32
	var gB, aA, aB, gC, gD, gE, gF, gG, gH, gI, bH, gJ, c4, gK, c5, c6 int32
	var gL, gM, c7, gN, bI, gO, gP, bJ, gQ, gR, c8, gS, gT, c9, da, db int32
	var gU, gV, gW, gX, gY, gZ, dc, g0, g1, g2, g3, g4, g5, dd, de, aZ int32
	var a0, g6, g7, g8, g9, a1, df, dg, dh, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, ha, hb, hc, hd, di, S, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, he, bT, hf, hg, hh, hi, hj, a2, hk, hl, hm, hn, T, a3 int32
	var dj, bU, ho, hp, hq, hr, hs, ht, hu, bV, hv, hw, a4, hx, dk, hy int32
	var hz, G, hA, bW, hB, hC, dl, hD, hE, dm, hF, dn, do, dp, hG, hH int32
	var hI, hJ, hK, hL, a5, hM, hN, hO, bX, hP, bY, hQ, hR, hS, dq, dr int32
	var hT, i, j, k, l, n, o, p, q, r, s, t, u, v, hU, hV int32
	var hW, hX, hY, hZ, f, h0, h1, h2 int32
	_, _, _ = gR, g7, hb
	g = 0
	ds = m.G1
	if ds == 2 {
		goto q
	}
	am = l0
	O = l1
	a6 = g
	a7 = g
	a8 = g
	a9 = g
	ba = g
	B = g
	aC = g
	H = g
	w = g
	x = g
	y = g
r:
	dK = m.G1
	if dK == 2 {
		goto s
	}
	h = g
t:
	dR = m.G1
	if am != 0 {
		goto u
	}
	bZ = 1
v:
	if bZ != 0 {
		goto w
	}
	d = am
x:
	ep = m.G1
	if ep == 0 {
		goto y
	}
	aF = a7
	bg = ba
z:
	eq = m.G1
	if eq|bg == 0 {
		goto A
	}
	bj = a6
	aG = aF
	an = a8
	ao = a9
	bk = bg
	ap = aC
B:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	c = bj
D:
	ff = m.G1
	if ff == 0 {
		goto E
	}
	aM = aG
	aN = bk
	aO = H
F:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	cw = aM
H:
	fn = m.G1
	if fn == 0 {
		goto I
	}
	aP = cw
	z = B
J:
	fq = m.G1
	if fq == 0 {
		goto K
	}
	J = ap
	cA = w
	K = x
L:
	cB = aP
	cC = an
	cD = ao
	cE = aN
	L = aO
	D = cA
	cF = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = m.G1
	if fr == 0 {
		goto N
	}
	E = cB
	N = cC
	aR = cD
	A = cE
	F = cF
O:
	fv = m.G1
	if fv == 0 {
		goto P
	}
	ax = N
	aS = aR
Q:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
S:
	fC = m.G1
	if fC == 0 {
		ay = ax
		bx = aS
		goto h
	}
	Q = ax
	bv = aS
i:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	bw = bv
U:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	cR = bw
W:
	ay = Q
	bx = cR
h:
	fH = m.G1
	if fH == 0 {
		goto X
	}
	R = bx
Y:
	fJ = m.G1
	if R != 0 {
		goto Z
	}
	cS = 1
aa:
	if cS != 0 {
		goto ab
	}
	aZ = ay
	a0 = L
ac:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	g9 = m.G1
	if g9 == 0 {
		goto af
	}
	dg = E
	dh = D
ag:
	bK = dg
	bL = aZ
	bM = R
	bN = A
	bO = J
	bP = a0
	bQ = dh
	bR = K
	bS = F
ah:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 8) != 0 {
		goto ai
	}
aj:
	hd = m.G1
	if c != 0 {
		goto ak
	}
	di = 1
al:
	if di == 0 {
		dr = c
		goto am
	}
	S = c
	ac = bK
	ad = bL
	ae = bM
	af = bN
	ag = z
	ah = bO
	ai = bP
	aj = bQ
	ak = bR
	al = bS
b:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(h == 9) != 0 {
		goto an
	}
	bY = d
ao:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(h == 10) != 0 {
		goto ap
	}
	dq = S
aq:
	dr = dq
am:
	hT = m.G1
	if hT == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 52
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
	dI = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = dx
	O = dJ
	a6 = dy
	a7 = dz
	a8 = dA
	a9 = dB
	ba = dC
	B = dD
	aC = dE
	H = dF
	w = dG
	x = dH
	y = dI
	goto r
a:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = v
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 52
	m.StepsLeft = b
	return 0
s:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	h = dQ
	goto t
u:
	bZ = dR
	goto v
w:
	dS = m.G1
	b0 = 0
	if base.B2i32(dS == b0)|base.B2i32(h == b0) != 0 {
		goto as
	}
	bf = am
at:
	eo = m.G1
	if eo == 0 {
		goto au
	}
	d = bf
	goto x
as:
	aD = 0
	dT = m.G1
	if dT == 2 {
		goto av
	}
	aE = aD
	bc = aD
	b1 = aD
aw:
	d1 = m.G1
	if d1 == 2 {
		goto ax
	}
	b2 = aD
ay:
	d8 = m.G1
	if d8 == 0 {
		goto az
	}
	bd = b1
aA:
	ea = m.G1
	b3 = 0
	if base.B2i32(ea == b3)|base.B2i32(b2 == b3) != 0 {
		goto aB
	}
	b5 = aE
aC:
	ed = m.G1
	if ed == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	en = m.G1
	if en == 1 {
		i = am
		j = a6
		k = a7
		l = a8
		n = a9
		o = ba
		p = B
		q = aC
		r = H
		s = w
		t = x
		u = y
		v = 0
		goto a
	}
	bf = b6
	goto at
av:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bb)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	aE = dY
	bc = dZ
	b1 = d0
	goto aw
aE:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = b4
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aE
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	b6 = 0
	goto j
ax:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	b2 = d7
	goto ay
az:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = d9
	goto aA
aB:
	b4 = 0
	m.StepsLeft = b - 1
	eb = Fn7442(m, bd, aE, bc, b4)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aE
	}
	b5 = eb
	goto aC
aD:
	b6 = b5
	goto j
au:
	m.StepsLeft = b
	return bf
y:
	aF = d
	bg = base.B2i32(d <= 0)
	goto z
A:
	U = aF
	P = O
	V = aF
	bh = aC
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	er = base.B2i32(C == 0)
	if C == 0 {
		S = er
		ac = U
		ad = C
		ae = P
		af = V
		ag = B
		ah = bh
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	b7 = C & 3
	if b7 != 0 {
		S = b7
		ac = U
		ad = C
		ae = P
		af = V
		ag = B
		ah = bh
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	es = base.B2i32(I&31 != 5)
	if I&31 != 5 {
		S = es
		ac = U
		ad = C
		ae = P
		af = V
		ag = B
		ah = I
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	b8 = base.B2i32(12582911 < uint32(I&532676608))
	if 12582911 < uint32(I&532676608) {
		S = b8
		ac = U
		ad = C
		ae = P
		af = V
		ag = B
		ah = I
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	b9 = P + 4
	ca = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cb = ca + U
	bi = V - 1
	if bi != 0 {
		U = cb
		P = b9
		V = bi
		bh = I
		goto aF
	}
	bj = b8
	aG = cb
	an = ca
	ao = b9
	bk = bi
	ap = I
	goto B
C:
	aq = 0
	eu = m.G1
	if eu == 2 {
		goto aG
	}
	aH = aG
	cc = aq
	cd = aq
	ce = aq
	cf = aq
aH:
	eE = m.G1
	if eE == 2 {
		goto aI
	}
	aI = aq
aJ:
	eL = m.G1
	if eL == 0 {
		goto aK
	}
	as = cc
	at = cd
	au = ce
	aJ = cf
aL:
	eP = m.G1
	if eP == 0 {
		goto aM
	}
	aK = aH
aN:
	eQ = m.G1
	ck = 0
	if base.B2i32(eQ == ck)|base.B2i32(aI == ck) != 0 {
		goto aO
	}
	av = as
aP:
	eT = m.G1
	if eT == 0 {
		goto aQ
	}
	W = aK
	cm = av
aR:
	eU = m.G1
	if eU == 0 {
		goto aS
	}
	aL = cm
aT:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aI == 1) != 0 {
		goto aU
	}
	X = aL
aV:
	eY = m.G1
	if eY == 0 {
		goto aW
	}
	bm = at
aX:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aI == 2) != 0 {
		goto aY
	}
	bn = W
aZ:
	e2 = m.G1
	if e2 == 0 {
		goto a0
	}
a1:
	cq = X
a2:
	e4 = m.G1
	if e4 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cs = 1
	fe = m.G1
	if fe == cs {
		i = d
		j = bj
		k = aG
		l = an
		n = ao
		o = bk
		p = B
		q = ap
		r = H
		s = w
		t = x
		u = y
		v = cs
		goto a
	}
	c = cr
	goto D
aG:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ar)))
	eA = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aH = ez
	cc = eD
	cd = eA
	ce = eB
	cf = eC
	goto aH
c:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = br
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = aJ
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	cr = 0
	goto k
aI:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aI = eK
	goto aJ
aK:
	eM = m.G0
	cg = eM - 16
	m.G0 = cg
	ch = aH + 17
	ci = 24
	if uint32(ci) < uint32(ch) {
		goto a4
	}
	bl = ci
a5:
	m.StepsLeft = b - 1
	eN = Fn4472(m, bl)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, _consts[2]))
	as = base.B2i32(eN == 0)
	at = bl
	au = cg
	aJ = eO
	goto aL
a4:
	bl = ch
	goto a5
aM:
	if as != 0 {
		W = aH
		cm = as
		goto aR
	}
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cj
	aK = cj
	goto aN
aO:
	m.StepsLeft = b - 1
	eR = Fn4356(m, aK, aJ, 5, at)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bo = aK
		bp = as
		bq = at
		br = 0
		goto c
	}
	av = eR
	goto aP
aQ:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(av+16))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(av+12))) = cl
	cq = av
	goto a2
aS:
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cn
	aL = cn
	goto aT
aU:
	m.StepsLeft = b - 1
	eW = Fn4356(m, aL, aJ, 8197, 24)
	a = m.M
	b = m.StepsLeft
	co = 1
	eX = m.G1
	if eX == co {
		bo = W
		bp = aL
		bq = at
		br = co
		goto c
	}
	X = eW
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(X+20))) = W
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 0
	bm = X + 16
	goto aX
aY:
	cp = 1
	m.StepsLeft = b - 1
	e0 = Fn4508(m, W, cp)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cp {
		bo = W
		bp = X
		bq = bm
		br = 2
		goto c
	}
	bn = e0
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(e3)
	goto a1
a3:
	m.G0 = au + 16
	cr = cq
	goto k
E:
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = fg & -532676609
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cu = 22
	cv = int32(uint32(fi)>>(uint(cu)%32)) & 127
	*(*int32)(unsafe.Add(a, uint32(c))) = ct | cv<<(uint(cu)%32)
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	aM = fj
	aN = ct
	aO = cv
	goto F
G:
	m.StepsLeft = b - 1
	fl = Fn7523(m, c, aM)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = d
		j = c
		k = aM
		l = an
		n = ao
		o = aN
		p = B
		q = ap
		r = aO
		s = w
		t = x
		u = y
		v = 2
		goto a
	}
	cw = fl
	goto H
I:
	cx = c + 16
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fo&32 != 0 {
		goto a6
	}
	cy = cx
a7:
	aP = base.B2i32(d < 2)
	z = cy
	goto J
a6:
	fp = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fp
	goto a7
K:
	if aP != 0 {
		bK = aP
		bL = an
		bM = ao
		bN = aN
		bO = ap
		bP = aO
		bQ = w
		bR = x
		bS = y
		goto ah
	}
	cz = 1
	J = z - cz
	cA = cz
	K = c + 12
	goto L
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(D<<2+O)))
	cG = aQ + 16
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	if fs&32 != 0 {
		goto a8
	}
	cH = cG
a9:
	fu = *(*int32)(unsafe.Add(a, uint32(K)))
	cI = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	E = aQ
	N = fu
	aR = base.B2i32(cI <= 0)
	A = cH
	F = cI
	goto O
a8:
	ft = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = ft
	goto a9
P:
	if aR != 0 {
		Q = N
		bv = aR
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	fw = base.B2i32(cJ != 47)
	if cJ != 47 {
		Q = N
		bv = fw
		goto i
	}
	fx = base.B2i32(N <= 0)
	if N <= 0 {
		bt = N
		bu = fx
		goto l
	}
	Y = N
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(Y+J))))
	fy = base.B2i32(cK != 47)
	if cK != 47 {
		bt = Y
		bu = fy
		goto l
	}
	bs = 1
	fz = base.B2i32(bs < Y)
	if bs < Y {
		Y = Y - bs
		goto ba
	}
	bt = 0
	bu = fz
l:
	ax = bt
	aS = bu
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7451(m, c, ax)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		i = d
		j = c
		k = E
		l = ax
		n = aS
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 3
		goto a
	}
	goto S
T:
	cL = 0
	cM = base.B2i32(Q <= cL)
	if cM == cL {
		goto bb
	}
	cP = cM
bc:
	bw = cP
	goto U
bb:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(Q+z-1))))
	cO = base.B2i32(cN == 47)
	if cN == 47 {
		ay = Q
		bx = cO
		goto h
	}
	cP = cO
	goto bc
V:
	cQ = 1
	m.StepsLeft = b - 1
	fF = Fn7455(m, c, 16949661, cQ)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == cQ {
		i = d
		j = c
		k = E
		l = Q
		n = bw
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 4
		goto a
	}
	cR = fF
	goto W
X:
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	R = base.B2i32(L == int32(uint32(fI)>>22)&127)
	goto Y
Z:
	cS = fJ
	goto aa
ab:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto bd
	}
	ab = ay
be:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(h == 6) != 0 {
		goto bf
	}
bg:
	g4 = m.G1
	if g4 != 0 {
		goto bh
	}
	if ab == 0 {
		goto bi
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ab+68)))
	dd = g5 & 16777215
bj:
	de = dd
bk:
	aZ = ab
	a0 = de
	goto ac
bd:
	by = 0
	fL = m.G1
	if fL == 2 {
		goto bl
	}
	Z = c
	bz = by
	bA = by
	aU = E
bm:
	fU = m.G1
	if fU == 2 {
		goto bn
	}
	aV = by
bo:
	f1 = m.G1
	cT = 0
	if base.B2i32(f1 == cT)|base.B2i32(aV == cT) != 0 {
		goto bp
	}
	aa = bz
bq:
	f4 = m.G1
	if f4 == 0 {
		goto br
	}
	aW = bA
bs:
	f6 = m.G1
	if aW&base.B2i32(f6 == 0) != 0 {
		goto bt
	}
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aV == 1) != 0 {
		goto bu
	}
	az = Z
bv:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto bw
	}
	aX = base.B2i32(az != 2)
bx:
	if aX != 0 {
		goto by
	}
	cW = 1
bz:
	if cW != 0 {
		goto bA
	}
	bB = az
bB:
	gf = m.G1
	if gf != 0 {
		goto bC
	}
	cY = 0
	if bB < cY {
		bC = cY
		goto m
	}
	cZ = bB & 16777215
	gg = *(*int32)(unsafe.Add(a, _consts[43]))
	if gg <= cZ {
		bC = 0
		goto m
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cZ<<4)+uint32(_consts[44])))
	bC = gh
m:
	c0 = bC
bD:
	c1 = c0
bE:
	gi = m.G1
	if gi == 0 {
		c2 = c1
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gt = m.G1
	if gt == 1 {
		i = d
		j = c
		k = E
		l = ay
		n = R
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 5
		goto a
	}
	ab = c2
	goto be
bl:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 16
	fP = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	fR = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	Z = fQ
	bz = fT
	bA = fR
	aU = fS
	goto bm
d:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = bG
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bF
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	c2 = 0
	goto n
bn:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aV = f0
	goto bo
bp:
	m.StepsLeft = b - 1
	f2 = Fn3494(m, Z, aU)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bD = Z
		bE = bz
		bF = bA
		bG = 0
		goto d
	}
	aa = f2
	goto bq
br:
	if aa == 0 {
		goto bF
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	cU = f5 & 16777215
bG:
	aW = base.B2i32(cU != 2)
	goto bs
bF:
	cU = 0
	goto bG
bt:
	c1 = aa
	goto bE
bu:
	m.StepsLeft = b - 1
	f8 = Fn3462(m, Z)
	a = m.M
	b = m.StepsLeft
	cV = 1
	f9 = m.G1
	if f9 == cV {
		bD = Z
		bE = aa
		bF = aW
		bG = cV
		goto d
	}
	az = f8
	goto bv
bw:
	aX = aa
	goto bx
by:
	cW = ga
	goto bz
bA:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(aV == 2) != 0 {
		goto bH
	}
	cX = az
bI:
	bB = cX
	goto bB
bH:
	m.StepsLeft = b - 1
	gd = Fn3462(m, aU)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		bD = az
		bE = aX
		bF = aW
		bG = 2
		goto d
	}
	cX = gd
	goto bI
bC:
	c0 = aX
	goto bD
bf:
	gv = m.G1
	if gv == 2 {
		goto bJ
	}
	aA = c
	aB = ab
bK:
	gC = m.G1
	if gC == 2 {
		goto bL
	}
	bH = 0
bM:
	gJ = m.G1
	if aB != 0 {
		goto bN
	}
	c4 = 1
bO:
	if c4 != 0 {
		goto bP
	}
	bI = aA
bQ:
	gO = m.G1
	if gO == 0 {
		goto bR
	}
	bJ = aB
bS:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bH == 1) != 0 {
		goto bT
	}
bU:
	gT = m.G1
	if gT == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g3 = m.G1
	if g3 == 1 {
		i = d
		j = c
		k = E
		l = ab
		n = R
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 6
		goto a
	}
	goto bg
bJ:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 8
	gz = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(c3)))
	gB = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	aA = gA
	aB = gB
	goto bK
o:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = db
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = c9
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = da
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	goto e
bL:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bH = gI
	goto bM
bN:
	c4 = gJ
	goto bO
bP:
	gK = m.G1
	c5 = 0
	if base.B2i32(gK == c5)|base.B2i32(bH == c5) != 0 {
		goto bV
	}
	c7 = aA
bW:
	gN = m.G1
	if gN == 0 {
		goto e
	}
	bI = c7
	goto bQ
bV:
	c6 = 0
	m.StepsLeft = b - 1
	gL = Fn3491(m, aA, c6)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		c9 = aA
		da = aB
		db = c6
		goto o
	}
	c7 = gL
	goto bW
bR:
	gP = *(*int32)(unsafe.Add(a, uint32(aB+68)))
	bJ = gP & 16777215
	goto bS
bT:
	m.StepsLeft = b - 1
	gR = Fn3491(m, bI, bJ)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	gS = m.G1
	if gS == c8 {
		c9 = bI
		da = bJ
		db = c8
		goto o
	}
	goto bU
bh:
	de = L
	goto bk
bi:
	dd = 0
	goto bj
ad:
	m.StepsLeft = b - 1
	g7 = Fn7455(m, c, A, F)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		i = d
		j = c
		k = E
		l = aZ
		n = R
		o = A
		p = z
		q = J
		r = a0
		s = D
		t = K
		u = F
		v = 7
		goto a
	}
	goto ae
af:
	a1 = D + 1
	df = base.B2i32(a1 != d)
	if a1 != d {
		cB = df
		cC = aZ
		cD = R
		cE = A
		L = a0
		D = a1
		cF = F
		goto M
	}
	dg = df
	dh = a1
	goto ag
ai:
	m.StepsLeft = b - 1
	hb = Fn7503(m, c)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		i = d
		j = c
		k = bK
		l = bL
		n = bM
		o = bN
		p = z
		q = bO
		r = bP
		s = bQ
		t = bR
		u = bS
		v = 8
		goto a
	}
	goto aj
ak:
	di = hd
	goto al
an:
	bT = 0
	hf = m.G1
	if hf == 2 {
		goto bX
	}
	T = d
	a3 = O
	dj = bT
	bU = bT
bY:
	ho = m.G1
	if ho == 2 {
		goto bZ
	}
	bV = bT
b0:
	hv = m.G1
	if hv == 0 {
		goto b1
	}
	a4 = dj
b2:
	hx = m.G1
	dk = 0
	if base.B2i32(hx == dk)|base.B2i32(bV == dk) != 0 {
		goto b3
	}
	G = a4
b4:
	hA = m.G1
	if hA != 0 {
		goto b5
	}
	bW = base.B2i32(T <= 0)
b6:
	hB = m.G1
	if hB == 0 {
		goto b7
	}
b8:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bV == 1) != 0 {
		goto b9
	}
ca:
	hE = m.G1
	if hE == 0 {
		goto cb
	}
f:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hP = m.G1
	if hP == 1 {
		i = d
		j = S
		k = ac
		l = ad
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 9
		goto a
	}
	bY = bX
	goto ao
bX:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 16
	hj = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(a2)))
	hl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	T = hk
	a3 = hn
	dj = hl
	bU = hm
	goto bY
p:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = dp
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = do
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	bX = 0
	goto g
bZ:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	bV = hu
	goto b0
b1:
	hw = *(*int32)(unsafe.Add(a, _consts[40]))
	a4 = hw
	goto b2
b3:
	m.StepsLeft = b - 1
	hy = Fn2958(m, a4, T)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		dn = a4
		do = bU
		dp = 0
		goto p
	}
	G = hy
	goto b4
b5:
	bW = bU
	goto b6
b7:
	if bW != 0 {
		goto f
	}
	if a3 == 0 {
		goto f
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2962(m, G, 0, T, a3, G)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hD = m.G1
	if hD == dl {
		dn = G
		do = bW
		dp = dl
		goto p
	}
	goto ca
cb:
	dm = *(*int32)(unsafe.Add(a, uint32(G)))
	if dm&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(G+12))) = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dm&-4161537 | T<<15
	bX = G
	goto g
cc:
	bX = G
	goto g
ap:
	m.StepsLeft = b - 1
	hR = Fn4335(m, bY)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		i = bY
		j = S
		k = ac
		l = ad
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 10
		goto a
	}
	dq = hR
	goto aq
ar:
	m.StepsLeft = b
	return dr
}
func Fn4380(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aC, aD, aE, aF, aG, v, aH, aI, aJ, d, Q, R, aK, aL, aM int32
	var aN, aO, aP, aQ, h, aR, S, T, U, c, j, aS, aT, V, aU, W int32
	var w, X, aV, Y, x, Z, y, z, aW, aa, aX, aY, aZ, ab, e, k int32
	var a0, i, a1, a2, A, a3, a4, a5, a6, a7, a8, ac, a9, ba, ad, g int32
	var bb, bc, bd, be, bf, bg, bh, ae, bi, bj, B, bk, af, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, ag, bu, bv, bw, ah, bx, by, C, bz, ai int32
	var bA, bB, bC, bD, bE, D, bF, bG, bH, aj, q, ak, bI, bJ, bK, bL int32
	var bM, bN, bO, al, bP, am, bQ, bR, E, F, bS, an, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, G, b1, b2, b3, b4, b5, H, b6, r, b7, b8, ao int32
	var b9, ca, cb, cc, cd, ap, ce, cf, aq, s, cg, ch, ci, cj, ck, cl int32
	var cm, ar, cn, co, I, cp, as, cq, cr, cs, ct, cu, cv, cw, cx, at int32
	var cy, cz, cA, cB, cC, cD, t, cE, cF, cG, cH, cI, J, cJ, cK, cL int32
	var au, u, av, cM, cN, cO, cP, cQ, cR, cS, aw, cT, cU, ax, ay, l int32
	var K, az, cV, cW, cX, L, N, cY, aA, aB, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, O, c8, c9, da, db, n, o, p, dc, dd, de, df, dg int32
	var dh, P, di, dj, dk int32
	_, _ = cq, cZ
	f = 0
	aC = m.G1
	if aC == 2 {
		goto l
	}
	d = l0
	Q = f
	R = f
m:
	aK = m.G1
	if aK == 2 {
		goto n
	}
	h = f
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	U = f
	c = Q
	j = R
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	z = j
s:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(h == aa) != 0 {
		goto t
	}
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	ab = c
w:
	e = ab
	k = z
b:
	a0 = m.G1
	if a0 != 0 {
		goto x
	}
	i = e&31 - 5
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	A = e
A:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	C = A
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
	H = C
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	r = H
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
M:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
Q:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
c:
	m.StepsLeft = b
	return
l:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d = aH
	Q = aI
	R = aJ
	goto m
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = p
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = o
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	m.StepsLeft = b
	return
n:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = aQ
	goto o
p:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = S & 31
	U = base.B2i32(uint32(T) < 4)
	c = S
	j = T
	goto q
r:
	if U != 0 {
		e = c
		k = j
		goto b
	}
	aT = base.B2i32(j != 26)
	if aT == 0 {
		goto S
	}
	if j != 26 {
		goto g
	}
	if c&127002 == 53274 {
		goto g
	}
	if c&131072 != 0 {
		goto T
	}
	X = 1610612736
U:
	Y = X
V:
	x = Y & 67633151
	if x != 0 {
		y = x
		goto d
	}
	e = c
	k = x
	goto b
d:
	z = y
	goto s
W:
	Z = base.B2i32(c&131072 == 0)
	if c&131072 == 0 {
		e = c
		k = Z
		goto b
	}
	y = Z
	goto d
S:
	if c&127007 == 53274 {
		goto W
	}
	if c&127002 != 53274 {
		goto X
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	W = aU
Y:
	w = W & 67633151
	if w != 0 {
		y = w
		goto d
	}
	e = c
	k = w
	goto b
X:
	if c&131072 != 0 {
		goto Z
	}
	V = 1610612736
aa:
	W = V
	goto Y
Z:
	V = 1879048193
	goto aa
g:
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = aV
	goto V
T:
	X = 1879048193
	goto U
t:
	m.StepsLeft = b - 1
	Fn8371(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = c
		o = z
		p = 0
		goto a
	}
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aZ
	goto w
x:
	i = k
	goto y
z:
	switch i {
	case 0:
	default:
		goto c
	case 15:
		C = e
		goto E
	case 21:
		H = e
		goto I
	}
	a2 = base.B2i32(e&536870912 == 0)
	if e&536870912 == 0 {
		goto c
	}
	A = a2
	goto A
B:
	a4 = m.G1
	if a4 == 2 {
		goto ab
	}
	ad = f
	g = d
ac:
	bb = m.G1
	if bb == 2 {
		goto ad
	}
	ae = f
ae:
	bi = m.G1
	if bi == 0 {
		goto af
	}
	B = ad
ag:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(ae == af) != 0 {
		goto ah
	}
ai:
	bm = m.G1
	if bm == 0 {
		goto aj
	}
h:
	ah = 1
	bx = m.G1
	if bx == ah {
		n = A
		o = i
		p = ah
		goto a
	}
	goto C
ab:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ba
	g = a9
	goto ac
ak:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	goto h
ad:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = bh
	goto ae
af:
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	B = bj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7404(m, B, g)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto ak
	}
	goto ai
aj:
	if g == 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bn & -536870913
i:
	goto h
D:
	m.StepsLeft = b
	return
F:
	ai = 0
	bA = m.G1
	if bA == 2 {
		goto al
	}
	aj = ai
	q = d
	ak = f
am:
	bI = m.G1
	if bI == 2 {
		goto an
	}
	al = ai
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	E = aj
	F = ak
aq:
	bS = m.G1
	an = 0
	if base.B2i32(bS == an)|base.B2i32(al == an) != 0 {
		goto ar
	}
as:
	bU = m.G1
	if bU == 0 {
		goto at
	}
e:
	b4 = m.G1
	if b4 == 1 {
		n = C
		o = i
		p = 2
		goto a
	}
	goto G
al:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aj = bH
	q = bF
	ak = bG
	goto am
au:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	goto e
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	al = bO
	goto ao
ap:
	am = q + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if bQ == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, _consts[46]))
	E = am
	F = bR
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7404(m, F, q)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto au
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto e
H:
	m.StepsLeft = b
	return
J:
	r = int32(uint32(H)>>12)&31 - 6
	goto K
L:
	switch r {
	case 0:
		goto Q
	default:
		goto c
	case 4:
	}
	goto M
N:
	ao = 0
	b9 = m.G1
	if b9 == 2 {
		goto av
	}
	aq = ao
	s = d
aw:
	cg = m.G1
	if cg == 2 {
		goto ax
	}
	ar = ao
ay:
	cn = m.G1
	if cn == 0 {
		goto az
	}
	I = aq
aA:
	cp = m.G1
	as = 0
	if base.B2i32(cp == as)|base.B2i32(ar == as) != 0 {
		goto aB
	}
j:
	cB = m.G1
	if cB == 1 {
		n = r
		o = i
		p = 3
		goto a
	}
	goto O
av:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	cf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = cf
	s = ce
	goto aw
aC:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = I
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	goto j
ax:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ar = cm
	goto ay
az:
	co = *(*int32)(unsafe.Add(a, _consts[47]))
	I = co + 628
	goto aA
aB:
	m.StepsLeft = b - 1
	cq = Fn7367(m, I, s, 4636, s)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aC
	}
	goto j
P:
	m.StepsLeft = b
	return
R:
	t = 0
	cE = m.G1
	if cE == 2 {
		goto aD
	}
	au = t
	u = d
	av = t
aE:
	cM = m.G1
	if cM == 2 {
		goto aF
	}
	aw = t
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	l = au
	K = av
	az = t
aI:
	cV = m.G1
	if cV == 0 {
		goto aJ
	}
	L = u
	N = K
aK:
	cY = m.G1
	aA = 0
	if base.B2i32(cY == aA)|base.B2i32(aw == aA) != 0 {
		goto aL
	}
f:
	c1 = m.G1
	if c1 == 0 {
		goto aM
	}
k:
	db = m.G1
	if db == 1 {
		n = r
		o = i
		p = 4
		goto a
	}
	goto c
aD:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	au = cK
	u = cJ
	av = cL
	goto aE
aN:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aB
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = L
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	goto k
aF:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aw = cS
	goto aG
aH:
	cU = m.G0
	ax = cU - 16
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(u+8)))
	l = ax
	K = ay
	az = base.B2i32(ay == 0)
	goto aI
aJ:
	if az != 0 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cW&16 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	cX = *(*int32)(unsafe.Add(a, _consts[47]))
	L = cX + 668
	N = l + 12
	goto aK
aL:
	aB = 0
	m.StepsLeft = b - 1
	cZ = Fn7365(m, L, N, aB)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aN
	}
	goto f
aM:
	m.G0 = l + 16
	goto k
}
func Fn5052(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cV, cW, cX, cY, cZ, s, c0, c1, c2, c3, c4, c5, c6, c, Q int32
	var bR, bS, bT, aG, aH, c7, c8, c9, da, db, dc, dd, f, de, df, bU int32
	var bV, R, t, u, dg, bW, bX, bY, o, S, d, e, dh, di, bZ, aI int32
	var aJ, F, aK, dj, b0, aL, dk, b1, dl, dm, A, dn, T, b2, q, aM int32
	var v, do, aN, dp, dq, w, dr, G, ds, b3, dt, du, U, dv, b4, V int32
	var B, p, dw, dx, b5, aO, aP, H, aQ, dy, b6, dz, dA, dB, C, dC int32
	var W, b7, r, aR, D, dD, b8, dE, dF, x, dG, I, dH, b9, X, dI int32
	var dJ, dK, Y, dL, ca, cb, cc, dM, cd, aS, aT, aU, aV, aW, dN, dO int32
	var Z, dP, dQ, dR, aa, J, ab, ac, ad, ae, dS, dT, dU, ce, aX, aY int32
	var aZ, a0, a1, dV, dW, af, dX, dY, dZ, a2, ag, ah, ai, aj, ak, d0 int32
	var a3, d1, d2, d3, d4, d5, cf, d6, d7, cg, ch, d8, d9, ea, eb, ec int32
	var ed, ee, ci, ef, eg, a4, cj, a5, a6, eh, ck, ei, ej, ek, el, em int32
	var en, eo, ep, cl, eq, er, es, et, eu, ev, al, ew, ex, ey, cm, cn int32
	var a7, am, a8, a9, ez, eA, eB, an, ao, eC, eD, eE, eF, eG, eH, ba int32
	var eI, eJ, eK, ap, bb, bc, eL, eM, eN, eO, eP, eQ, eR, bd, eS, co int32
	var eT, eU, be, eV, cp, eW, eX, cq, cr, eY, eZ, e0, e1, e2, e3, bf int32
	var e4, e5, e6, e7, e8, cs, ct, bg, aq, bh, bi, e9, fa, fb, ar, as int32
	var fc, fd, fe, ff, fg, fh, bj, fi, fj, fk, at, bk, bl, fl, fm, fn int32
	var fo, fp, fq, fr, bm, fs, cu, ft, fu, bn, fv, cv, fw, fx, cw, cx int32
	var fy, fz, fA, fB, fC, fD, bo, fE, fF, fG, fH, fI, E, K, L, N int32
	var O, P, fJ, fK, fL, cy, bp, bq, br, bs, bt, fM, fN, au, fO, fP int32
	var fQ, bu, av, aw, ax, ay, az, fR, bv, fS, fT, fU, fV, fW, cz, fX int32
	var fY, cA, cB, fZ, f0, f1, f2, f3, f4, f5, cC, f6, f7, bw, cD, bx int32
	var by, f8, cE, f9, ga, gb, gc, gd, ge, gf, gg, cF, gh, gi, gj, gk int32
	var gl, gm, aA, gn, gp, gq, cG, cH, aB, bz, bA, bB, gr, gs, gt, aC int32
	var aD, gu, gv, gw, gx, gy, gz, bC, gA, gB, gC, aE, bD, bE, gD, gE int32
	var gF, gG, gH, gI, gJ, bF, gK, cI, gL, gM, bG, gN, cJ, gO, gP, cK int32
	var cL, gQ, gR, gS, gT, gU, gV, bH, gW, gX, gY, gZ, g0, cM, cN, bI int32
	var cO, cP, cQ, g1, g2, g3, bJ, bK, g4, g5, g6, g7, g8, g9, bL, ha int32
	var hb, hc, aF, bM, bN, hd, he, hf, hg, hh, hi, hj, bO, hk, cR, hl int32
	var hm, bP, hn, cS, ho, hp, cT, cU, hq, hr, hs, ht, hu, hv, bQ, hw int32
	var hx, hy, hz, hA, g, h, i, j, k, l, n, hB, hC, hD, hE, hF int32
	var hG, y, hH, hI, hJ int32
	z = 0
	cV = m.G1
	if cV == 2 {
		goto k
	}
	c = l0
	Q = l1
	bR = z
	bS = z
	bT = z
	aG = z
	aH = z
l:
	c7 = m.G1
	if c7 == 2 {
		goto m
	}
	f = z
n:
	de = m.G1
	if de == 0 {
		goto o
	}
	R = bR
	t = bS
	u = bT
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	o = Q
	S = R
	d = aG
	e = aH
r:
	dh = m.G1
	if dh == 0 {
		goto s
	}
	F = S
	aK = t
t:
	dj = m.G1
	if F != 0 {
		goto u
	}
	b0 = 1
v:
	aL = 0
	dk = m.G1
	if base.B2i32(dk == aL)|base.B2i32(f == aL) != 0 {
		goto w
	}
	b1 = aL
x:
	if b1 != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	q = o
	aM = F
	v = aK
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	w = aM
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	G = w
F:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	U = q
H:
	dv = m.G1
	if U != 0 {
		goto I
	}
	b4 = 1
J:
	if b4 == 0 {
		cs = c
		ct = U
		bg = G
		aq = v
		bh = d
		bi = e
		goto K
	}
	V = U
	B = G
	p = v
b:
	dw = m.G1
	if dw == 0 {
		goto L
	}
	H = V
	aQ = B
M:
	dy = m.G1
	if H != 0 {
		goto N
	}
	b6 = 1
O:
	if b6 != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	r = c
	aR = H
	D = aQ
S:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	x = aR
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	I = p
W:
	dH = m.G1
	if dH == 0 {
		goto X
	}
	X = x
Y:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	Y = r
aa:
	dL = m.G1
	if Y != 0 {
		goto ab
	}
	ca = 1
ac:
	if ca == 0 {
		cM = Y
		cN = X
		bI = D
		cO = I
		cP = d
		cQ = e
		goto ad
	}
	cb = Y
	cc = X
ae:
	dM = m.G1
	if dM == 0 {
		goto af
	}
	cd = cb
	aS = cc
	aT = D
	aU = I
	aV = d
	aW = e
ag:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	Z = cd
ai:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	dR = m.G1
	if dR == 0 {
		goto al
	}
	aa = Z
	J = aS
	ab = aT
	ac = aU
	ad = aV
	ae = aW
d:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	dU = m.G1
	if dU == 0 {
		goto ao
	}
	ce = aa
	aX = J
	aY = ab
	aZ = ac
	a0 = ad
	a1 = ae
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	af = ce
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	a2 = af
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
av:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	eu = m.G1
	if eu == 0 {
		goto ay
	}
	al = a2
az:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	ey = m.G1
	if ey == 0 {
		goto aC
	}
	cm = al
	cn = ag
	a7 = ah
	am = ai
	a8 = aj
	a9 = ak
aD:
	ez = m.G1
	if ez == 0 {
		goto aE
	}
	an = cm
	ao = cn
aF:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
aH:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	cs = an
	ct = ao
	bg = a7
	aq = am
	bh = a8
	bi = a9
K:
	e9 = m.G1
	if e9 == 0 {
		goto aJ
	}
	ar = cs
	as = ct
aK:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
aM:
	fI = m.G1
	if fI == 0 {
		goto aN
	}
	E = ar
	K = as
	L = bg
	N = aq
	O = bh
	P = bi
c:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 13) != 0 {
		goto aO
	}
aP:
	fL = m.G1
	if fL == 0 {
		goto aQ
	}
	cy = E
	bp = K
	bq = L
	br = N
	bs = O
	bt = P
aR:
	fM = m.G1
	if fM == 0 {
		goto aS
	}
	au = cy
aT:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	fQ = m.G1
	if fQ == 0 {
		goto aW
	}
	bu = au
	av = bp
	aw = bq
	ax = br
	ay = bs
	az = bt
aX:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 15) != 0 {
		goto aY
	}
aZ:
	gl = m.G1
	if gl == 0 {
		goto a0
	}
	aA = bu
a1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 16) != 0 {
		goto a2
	}
a3:
	gq = m.G1
	if gq == 0 {
		goto a4
	}
	cG = aA
	cH = av
	aB = aw
	bz = ax
	bA = ay
	bB = az
a5:
	gr = m.G1
	if gr == 0 {
		goto a6
	}
	aC = cG
	aD = cH
a7:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 17) != 0 {
		goto a8
	}
a9:
	g0 = m.G1
	if g0 == 0 {
		goto ba
	}
	cM = aC
	cN = aD
	bI = aB
	cO = bz
	cP = bA
	cQ = bB
ad:
	g1 = m.G1
	if g1 == 0 {
		goto bb
	}
	bJ = cM
	bK = cN
bc:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 18) != 0 {
		goto bd
	}
be:
	hA = m.G1
	if hA == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = c0
	Q = c6
	bR = c1
	bS = c2
	bT = c3
	aG = c4
	aH = c5
	goto l
a:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = n
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = l
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 28
	m.StepsLeft = b
	return 0
m:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	f = dd
	goto n
o:
	df = m.G0
	bU = df - 32
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = bV
	t = base.B2i32(bV == 0)
	u = bU
	goto p
q:
	if t != 0 {
		cd = c
		aS = Q
		aT = R
		aU = t
		aV = aG
		aW = aH
		goto ag
	}
	bW = Q & -3
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(R - -64)))
	o = bY
	S = base.B2i32(bY == bX)
	d = bW
	e = base.B2i32(bW != bX)
	goto r
s:
	if S != 0 {
		V = o
		B = S
		p = t
		goto b
	}
	di = base.B2i32(c == o)
	if c == o {
		V = o
		B = di
		p = t
		goto b
	}
	bZ = o & 3
	if bZ != 0 {
		aa = c
		J = o
		ab = bZ
		ac = t
		ad = d
		ae = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = aI & 2048
	if aJ != 0 {
		aa = c
		J = o
		ab = aI
		ac = aJ
		ad = d
		ae = e
		goto d
	}
	F = base.B2i32(aI&16415 != 16389)
	aK = aJ
	goto t
u:
	b0 = dj
	goto v
w:
	b1 = b0
	goto x
y:
	m.StepsLeft = b - 1
	Fn7454(m, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = c
		h = o
		i = F
		j = aK
		k = d
		l = e
		n = 0
		goto a
	}
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dn = base.B2i32(A == 0)
	if A == 0 {
		ce = c
		aX = dn
		aY = F
		aZ = A
		a0 = d
		a1 = e
		goto ap
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+8)))
	b2 = base.B2i32(T < 0)
	if T < 0 {
		a2 = c
		ag = T
		ah = b2
		ai = A
		aj = d
		ak = e
		goto av
	}
	q = T
	aM = b2
	v = A
	goto B
C:
	aN = 1
	m.StepsLeft = b - 1
	dp = Fn9574(m, q, aN, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == aN {
		g = c
		h = q
		i = aM
		j = v
		k = d
		l = e
		n = aN
		goto a
	}
	w = dp
	goto D
E:
	if w == -1 {
		cm = c
		cn = q
		a7 = w
		am = v
		a8 = d
		a9 = e
		goto aD
	}
	if w&1 == base.B2i32(d != 0) {
		V = q
		B = w
		p = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e | w&-2
	G = u + 16
	goto F
G:
	b3 = 2
	m.StepsLeft = b - 1
	dt = Fn9574(m, q, b3, G)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = q
		i = G
		j = v
		k = d
		l = e
		n = b3
		goto a
	}
	U = dt
	goto H
I:
	b4 = dv
	goto J
L:
	dx = base.B2i32(c == 0)
	if c == 0 {
		E = c
		K = dx
		L = B
		N = p
		O = d
		P = e
		goto c
	}
	b5 = c & 3
	if b5 != 0 {
		E = c
		K = b5
		L = B
		N = p
		O = d
		P = e
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = aO & 2048
	if aP != 0 {
		E = c
		K = aO
		L = aP
		N = p
		O = d
		P = e
		goto c
	}
	H = base.B2i32(aO&16415 != 16389)
	aQ = aP
	goto M
N:
	b6 = dy
	goto O
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 3) != 0 {
		goto bg
	}
bh:
	goto Q
bg:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = c
		h = H
		i = aQ
		j = p
		k = d
		l = e
		n = 3
		goto a
	}
	goto bh
R:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dC = base.B2i32(C == 0)
	if C == 0 {
		cy = dC
		bp = H
		bq = C
		br = p
		bs = d
		bt = e
		goto aR
	}
	W = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b7 = base.B2i32(W < 0)
	if W < 0 {
		bu = W
		av = b7
		aw = C
		ax = p
		ay = d
		az = e
		goto aX
	}
	r = W
	aR = b7
	D = C
	goto S
T:
	b8 = 1
	m.StepsLeft = b - 1
	dE = Fn9574(m, r, b8, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == b8 {
		g = r
		h = aR
		i = D
		j = p
		k = d
		l = e
		n = 4
		goto a
	}
	x = dE
	goto U
V:
	if x == -1 {
		cG = r
		cH = x
		aB = D
		bz = p
		bA = d
		bB = e
		goto a5
	}
	I = base.B2i32(x&1 == base.B2i32(d != 0))
	goto W
X:
	if I != 0 {
		cb = r
		cc = x
		goto ae
	}
	b9 = e | x&-2
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	X = b9
	goto Y
Z:
	m.StepsLeft = b - 1
	dJ = Fn9574(m, r, 2, u)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = r
		h = X
		i = D
		j = I
		k = d
		l = e
		n = 5
		goto a
	}
	Y = dJ
	goto aa
ab:
	ca = dL
	goto ac
af:
	m.G0 = u + 32
	m.StepsLeft = b
	return 2
ah:
	dO = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = dO
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3887(m, Z, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = Z
		h = aS
		i = aT
		j = aU
		k = aV
		l = aW
		n = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn3997(m, J)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = aa
		h = J
		i = ab
		j = ac
		k = ad
		l = ae
		n = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dW = *(*int32)(unsafe.Add(a, _consts[48]))
	af = dW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3887(m, af, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = af
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		n = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = 0
	d1 = m.G1
	if d1 == 2 {
		goto bi
	}
	cg = a3
	ch = a3
bj:
	d8 = m.G1
	if d8 == 2 {
		goto bk
	}
	ci = a3
bl:
	ef = m.G1
	if ef == 0 {
		goto bm
	}
	a5 = cg
	a6 = ch
bn:
	eh = m.G1
	ck = 0
	if base.B2i32(eh == ck)|base.B2i32(ci == ck) != 0 {
		goto bo
	}
bp:
	ej = m.G1
	if ej == 0 {
		goto bq
	}
e:
	et = m.G1
	if et == 1 {
		g = a2
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 9
		goto a
	}
	goto ax
bi:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = d7
	ch = d6
	goto bj
br:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = a6
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = a5
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto e
bk:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ci = ee
	goto bl
bm:
	eg = m.G0
	a4 = eg - 16
	m.G0 = a4
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cj
	a5 = cj
	a6 = a4
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn7977(m, a5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto br
	}
	goto bp
bq:
	m.G0 = a6 + 16
	goto e
ay:
	ev = *(*int32)(unsafe.Add(a, _consts[48]))
	al = ev
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3887(m, al, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = al
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	eA = *(*int32)(unsafe.Add(a, uint32(am+24)))
	eB = *(*int32)(unsafe.Add(a, _consts[17]))
	an = eB
	ao = eA
	goto aF
aG:
	eD = m.G1
	if eD == 2 {
		goto bs
	}
	ap = 16906406
	bb = an
	bc = ao
bt:
	eL = m.G1
	if eL == 2 {
		goto bu
	}
	bd = 0
bv:
	eS = m.G1
	co = 0
	if base.B2i32(eS == co)|base.B2i32(bd == co) != 0 {
		goto bw
	}
	be = ap
bx:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(bd == 1) != 0 {
		goto by
	}
bz:
	eX = m.G1
	if eX == 0 {
		goto bA
	}
bB:
	e7 = m.G1
	if e7 == 1 {
		g = an
		h = ao
		i = a7
		j = am
		k = a8
		l = a9
		n = 11
		goto a
	}
	goto aH
bs:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ba)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ap = eI
	bb = eJ
	bc = eK
	goto bt
f:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cr
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cq
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto bB
bu:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bd = eR
	goto bv
bw:
	m.StepsLeft = b - 1
	eT = Fn3993(m, ap, bb, bc)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		cq = ap
		cr = 0
		goto f
	}
	be = eT
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4016(m, be)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eW = m.G1
	if eW == cp {
		cq = be
		cr = cp
		goto f
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fa = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	fb = *(*int32)(unsafe.Add(a, _consts[17]))
	ar = fb
	as = fa
	goto aK
aL:
	fd = m.G1
	if fd == 2 {
		goto bC
	}
	at = 16906406
	bk = ar
	bl = as
bD:
	fl = m.G1
	if fl == 2 {
		goto bE
	}
	bm = 0
bF:
	fs = m.G1
	cu = 0
	if base.B2i32(fs == cu)|base.B2i32(bm == cu) != 0 {
		goto bG
	}
	bn = at
bH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bm == 1) != 0 {
		goto bI
	}
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
bL:
	fH = m.G1
	if fH == 1 {
		g = ar
		h = as
		i = bg
		j = aq
		k = bh
		l = bi
		n = 12
		goto a
	}
	goto aM
bC:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	fj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	at = fi
	bk = fj
	bl = fk
	goto bD
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cx
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cw
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	goto bL
bE:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bm = fr
	goto bF
bG:
	m.StepsLeft = b - 1
	ft = Fn3993(m, at, bk, bl)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cw = at
		cx = 0
		goto g
	}
	bn = ft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4016(m, bn)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fw = m.G1
	if fw == cv {
		cw = bn
		cx = cv
		goto g
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn3997(m, E)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = E
		h = K
		i = L
		j = N
		k = O
		l = P
		n = 13
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fN = *(*int32)(unsafe.Add(a, _consts[48]))
	au = fN
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3887(m, au, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		g = au
		h = bp
		i = bq
		j = br
		k = bs
		l = bt
		n = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bv = 0
	fS = m.G1
	if fS == 2 {
		goto bM
	}
	cA = bv
	cB = bv
bN:
	fZ = m.G1
	if fZ == 2 {
		goto bO
	}
	cC = bv
bP:
	f6 = m.G1
	if f6 == 0 {
		goto bQ
	}
	bx = cA
	by = cB
bR:
	f8 = m.G1
	cE = 0
	if base.B2i32(f8 == cE)|base.B2i32(cC == cE) != 0 {
		goto bS
	}
bT:
	ga = m.G1
	if ga == 0 {
		goto bU
	}
h:
	gk = m.G1
	if gk == 1 {
		g = bu
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = 15
		goto a
	}
	goto aZ
bM:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 8
	fW = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cz)))
	fY = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = fY
	cB = fX
	goto bN
bV:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = by
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bx
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	goto h
bO:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cC = f5
	goto bP
bQ:
	f7 = m.G0
	bw = f7 - 16
	m.G0 = bw
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cD
	bx = cD
	by = bw
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn7977(m, bx)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bV
	}
	goto bT
bU:
	m.G0 = by + 16
	goto h
a0:
	gm = *(*int32)(unsafe.Add(a, _consts[48]))
	aA = gm
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3887(m, aA, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = aA
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = 16
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gs = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	gt = *(*int32)(unsafe.Add(a, _consts[17]))
	aC = gt
	aD = gs
	goto a7
a8:
	gv = m.G1
	if gv == 2 {
		goto bW
	}
	aE = 16906406
	bD = aC
	bE = aD
bX:
	gD = m.G1
	if gD == 2 {
		goto bY
	}
	bF = 0
bZ:
	gK = m.G1
	cI = 0
	if base.B2i32(gK == cI)|base.B2i32(bF == cI) != 0 {
		goto b0
	}
	bG = aE
b1:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(bF == 1) != 0 {
		goto b2
	}
b3:
	gP = m.G1
	if gP == 0 {
		goto b4
	}
b5:
	gZ = m.G1
	if gZ == 1 {
		g = aC
		h = aD
		i = aB
		j = bz
		k = bA
		l = bB
		n = 17
		goto a
	}
	goto a9
bW:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bC)))
	gB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aE = gA
	bD = gB
	bE = gC
	goto bX
i:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = cL
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bE
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 12
	goto b5
bY:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bF = gJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	gL = Fn3993(m, aE, bD, bE)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		cK = aE
		cL = 0
		goto i
	}
	bG = gL
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn4016(m, bG)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gO = m.G1
	if gO == cJ {
		cK = bG
		cL = cJ
		goto i
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	g2 = *(*int32)(unsafe.Add(a, uint32(bI+24)))
	g3 = *(*int32)(unsafe.Add(a, _consts[17]))
	bJ = g3
	bK = g2
	goto bc
bd:
	g5 = m.G1
	if g5 == 2 {
		goto b6
	}
	aF = 16906406
	bM = bJ
	bN = bK
b7:
	hd = m.G1
	if hd == 2 {
		goto b8
	}
	bO = 0
b9:
	hk = m.G1
	cR = 0
	if base.B2i32(hk == cR)|base.B2i32(bO == cR) != 0 {
		goto ca
	}
	bP = aF
cb:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(bO == 1) != 0 {
		goto cc
	}
cd:
	hp = m.G1
	if hp == 0 {
		goto ce
	}
cf:
	hz = m.G1
	if hz == 1 {
		g = bJ
		h = bK
		i = bI
		j = cO
		k = cP
		l = cQ
		n = 18
		goto a
	}
	goto be
b6:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(bL)))
	hb = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	aF = ha
	bM = hb
	bN = hc
	goto b7
j:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cU
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cT
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bN
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto cf
b8:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	bO = hj
	goto b9
ca:
	m.StepsLeft = b - 1
	hl = Fn3993(m, aF, bM, bN)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		cT = aF
		cU = 0
		goto j
	}
	bP = hl
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4016(m, bP)
	a = m.M
	b = m.StepsLeft
	cS = 1
	ho = m.G1
	if ho == cS {
		cT = bP
		cU = cS
		goto j
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dG, dH, dI, dJ, dK, e, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, A, B, cn, V, co, W, X, cp, cq, Y, Z, aa int32
	var ab, dY, dZ, d0, d1, d2, d3, d4, c, d5, d6, cr, d7, cs, ai, aj int32
	var R, G, d8, ct, d9, cu, bp, ea, eb, ec, ed, ee, bq, ef, eg, eh int32
	var ak, cv, cw, ei, ej, ek, el, em, en, eo, cx, ep, eq, er, es, aE int32
	var br, bs, et, cy, eu, ev, cz, ew, ex, ey, ez, eA, eB, eC, bt, eD int32
	var eE, eF, cA, eG, H, eH, eI, al, eJ, cB, eK, eL, cC, eM, am, eN int32
	var cD, cE, cF, cG, eO, aF, bu, cH, cI, bv, aG, eP, eQ, eR, aH, aI int32
	var aJ, eS, ac, eT, eU, eV, eW, eX, I, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, an, aK, bw, ao, cJ, cK, cL, cM, cN, e7, e8, e9, fa, fb int32
	var fc, fd, aL, fe, ff, bx, cO, fg, by, fh, cP, bz, bA, aM, bB, bC int32
	var fi, cQ, cR, fj, fk, N, fl, fm, aN, fn, fo, cS, fp, fq, fr, fs int32
	var ft, fu, fv, bD, bE, bF, fw, fx, fy, fz, fA, fB, J, fC, fD, fE int32
	var fF, fG, bG, bH, aO, bI, bJ, bK, fH, fI, fJ, cT, ad, bL, bM, bN int32
	var bO, bP, aP, fK, aQ, fL, d, v, w, x, y, cU, S, cV, O, D int32
	var C, z, fM, cW, fN, ap, ae, fO, fP, aR, fQ, bQ, fR, fS, fT, fU int32
	var fV, bR, fW, fX, fY, aq, cX, cY, fZ, f0, f1, f2, f3, f4, f5, cZ int32
	var f6, f7, f8, f9, aS, bS, bT, ga, c0, gb, gc, c1, gd, ge, gf, gg int32
	var gh, gi, gj, bU, gk, gl, gm, c2, gn, E, gp, gq, ar, gr, c3, gs int32
	var gt, gu, T, gv, bV, c4, bW, bX, gw, aT, bY, bZ, b0, as, aU, gx int32
	var gy, gz, b1, gA, c5, c6, c7, c8, gB, gC, c9, aV, b2, b3, aW, aX int32
	var gD, aY, gE, af, gF, gG, gH, gI, gJ, K, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, at, aZ, b4, au, da, db, dc, dd, de, gT, gU, gV, gW int32
	var gX, gY, gZ, a0, g0, g1, b5, df, g2, b6, g3, dg, b7, b8, a1, b9 int32
	var ca, g4, dh, di, g5, g6, P, g7, g8, a2, g9, ha, dj, hb, hc, hd int32
	var he, hf, hg, hh, cb, cc, cd, hi, hj, hk, hl, hm, hn, L, ho, hp int32
	var hq, hr, hs, av, a3, ce, a4, aw, a5, a6, ht, hu, hv, a7, hw, F int32
	var ag, dk, dl, U, dm, ah, hx, dn, do, ax, ay, az, hy, hz, aA, hA int32
	var hB, hC, Q, hD, cf, hE, dp, hF, hG, a8, a9, aB, hH, dq, hI, hJ int32
	var aC, hK, cg, dr, ds, ba, ch, ci, hL, dt, hM, bb, hN, hO, cj, hP int32
	var hQ, du, dv, dw, dx, dy, ck, cl, hR, hS, hT, bc, bd, be, hU, hV int32
	var hW, bf, hX, hY, hZ, dz, dA, dB, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, h0, cm, dC, dD, dE, h1, dF, aD, h2, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, h3, h4, h5, h6, h7, h8, t, h9, ia int32
	var ib int32
	u = 0
	dG = m.G1
	if dG == 2 {
		goto q
	}
	A = l0
	B = l1
	cn = u
	V = u
	co = u
	W = u
	X = u
	cp = u
	cq = u
	Y = u
	Z = u
	aa = u
	ab = u
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	c = u
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	ai = cn
	aj = co
	R = cp
	G = cq
v:
	d8 = m.G1
	if ai != 0 {
		goto w
	}
	ct = 1
x:
	if ct == 0 {
		ad = A
		bL = B
		bM = ai
		bN = V
		bO = aj
		bP = W
		aP = R
		goto j
	}
	d9 = m.G1
	cu = 0
	if base.B2i32(d9 == cu)|base.B2i32(c == cu) != 0 {
		goto y
	}
	H = aj
z:
	eH = m.G1
	if eH == 0 {
		goto A
	}
	al = ai
B:
	eJ = m.G1
	if al != 0 {
		goto C
	}
	cB = 1
D:
	if cB != 0 {
		goto E
	}
	cF = al
	cG = W
F:
	eO = m.G1
	if eO == 0 {
		goto G
	}
	bv = cF
	aG = cG
H:
	eP = m.G1
	if eP == 0 {
		goto I
	}
	aH = A
	aI = B
	aJ = R
J:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 2) != 0 {
		goto K
	}
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	bG = aH
	bH = aI
	aO = bv
	bI = V
	bJ = aG
	bK = aJ
N:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(c == 3) != 0 {
		goto O
	}
	cT = aO
P:
	ad = bG
	bL = bH
	bM = cT
	bN = bI
	bO = H
	bP = bJ
	aP = bK
j:
	fK = m.G1
	if fK != 0 {
		goto Q
	}
	aQ = base.B2i32(aP == 0)
R:
	fL = m.G1
	if fL == 0 {
		goto S
	}
	d = bP
	v = Z
	w = aa
T:
	x = ad
	y = bL
	cU = aQ
	S = bN
	cV = bO
	O = X
	D = aP
	C = Y
	z = ab
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = m.G1
	if fM == 0 {
		goto V
	}
	ap = cU
	ae = cV
W:
	fO = m.G1
	if fO == 0 {
		goto X
	}
	aR = ap
Y:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
	E = ae
aa:
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	ar = aR
ac:
	gr = m.G1
	if ar != 0 {
		goto ad
	}
	c3 = 1
ae:
	if c3 == 0 {
		bW = ar
		bX = S
		goto k
	}
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(c == 5) != 0 {
		goto af
	}
	T = ar
ag:
	gv = m.G1
	if gv == 0 {
		goto ah
	}
	bW = T
	bX = S
k:
	gw = m.G1
	if gw == 0 {
		goto ai
	}
	b0 = bW
	as = bX
	aU = O
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	b1 = b0
al:
	gA = m.G1
	if gA == 0 {
		bg = x
		bh = y
		bi = b1
		bj = as
		bk = E
		bl = aU
		bm = D
		bn = C
		bo = z
		goto c
	}
	c5 = b1
	c6 = as
	c7 = aU
	c8 = D
am:
	gB = m.G1
	if gB != 0 {
		goto an
	}
	gC = *(*int32)(unsafe.Add(a, uint32(y)))
	c9 = gC >> 15
ao:
	aV = c5
	b2 = c6
	b3 = c7
	aW = c8
	aX = c9
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	aY = y
ar:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
at:
	hs = m.G1
	if hs == 0 {
		goto au
	}
	av = aX
	a3 = aY
	ce = aV
	a4 = b2
	aw = E
	a5 = b3
	a6 = aW
av:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(c == 8) != 0 {
		goto aw
	}
	a7 = ce
ax:
	hw = m.G1
	if hw == 0 {
		goto ay
	}
	F = av
	ag = a3
	dk = a7
	dl = a4
	U = aw
	dm = a5
	ah = a6
az:
	hx = m.G1
	if hx == 0 {
		goto aA
	}
	ax = dk
	ay = dl
	az = dm
aB:
	hy = m.G1
	if hy == 0 {
		goto aC
	}
	aA = C
aD:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(c == 9) != 0 {
		goto aE
	}
	Q = ax
aF:
	hD = m.G1
	if hD == 0 {
		goto aG
	}
	a8 = ay
	a9 = az
	aB = z
aH:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(c == 10) != 0 {
		goto aI
	}
	aC = a8
aJ:
	hK = m.G1
	if hK == 0 {
		goto aK
	}
	ba = aC
	ch = a9
	ci = aA
aL:
	hL = m.G1
	if hL == 0 {
		goto aM
	}
	bb = ba
aN:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 11) != 0 {
		goto aO
	}
aP:
	cj = bb
l:
	hP = m.G1
	if hP == 0 {
		goto aQ
	}
	dv = Q
aR:
	dw = dv
	dx = cj
	dy = ch
	ck = ci
	cl = aB
aS:
	hR = m.G1
	if hR == 0 {
		goto aT
	}
	bc = dw
	bd = dx
	be = dy
aU:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(c == 12) != 0 {
		goto aV
	}
	bf = U
aW:
	hX = m.G1
	if hX == 0 {
		goto aX
	}
	dA = bc
	dB = bf
aY:
	bg = F
	bh = ag
	bi = dA
	bj = bd
	bk = dB
	bl = be
	bm = ah
	bn = ck
	bo = cl
c:
	h0 = m.G1
	if h0 == 0 {
		goto aZ
	}
	dD = bi
a0:
	dE = dD
a1:
	h1 = m.G1
	if h1 != 0 {
		goto a2
	}
	dF = 1
a3:
	aD = dF
b:
	h2 = m.G1
	if h2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 52
	dK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = dL
	B = dX
	cn = dM
	V = dN
	co = dO
	W = dP
	X = dQ
	cp = dR
	cq = dS
	Y = dT
	Z = dU
	aa = dV
	ab = dW
	goto r
a:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = s
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = r
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 52
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	c = d4
	goto t
u:
	d6 = m.G0
	cr = d6 - 48
	m.G0 = cr
	d7 = *(*int32)(unsafe.Add(a, uint32(B+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ai = base.B2i32(cs == 0)
	aj = cs
	R = d7
	G = cr
	goto v
w:
	ct = d8
	goto x
y:
	bp = 0
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	ak = aj
	cv = bp
	cw = bp
a6:
	ei = m.G1
	if ei == 2 {
		goto a7
	}
	cx = bp
a8:
	ep = m.G1
	if ep == 0 {
		goto a9
	}
	aE = ak
	br = cv
	bs = cw
ba:
	et = m.G1
	cy = 0
	if base.B2i32(et == cy)|base.B2i32(cx == cy) != 0 {
		goto bb
	}
	cz = aE
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eG = m.G1
	if eG == 1 {
		f = A
		g = B
		h = ai
		i = V
		j = aj
		k = W
		l = X
		n = R
		o = Y
		p = Z
		q = aa
		r = ab
		s = 0
		goto a
	}
	H = cA
	goto z
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bq)))
	eg = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ak = ef
	cv = eh
	cw = eg
	goto a6
be:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	cA = 0
	goto m
a7:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	cx = eo
	goto a8
a9:
	eq = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	er = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	es = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	aE = es
	br = er
	bs = eq
	goto ba
bb:
	m.StepsLeft = b - 1
	eu = Fn7436(m, bs, br, aE)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto be
	}
	cz = eu
	goto bc
bd:
	cA = cz
	goto m
A:
	eI = *(*int32)(unsafe.Add(a, uint32(A+20)))
	al = base.B2i32(eI == 0)
	goto B
C:
	cB = eJ
	goto D
E:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 1) != 0 {
		goto bf
	}
	am = W
bg:
	eN = m.G1
	if eN == 0 {
		goto bh
	}
	cE = al
bi:
	cF = cE
	cG = am
	goto F
bf:
	m.StepsLeft = b - 1
	eL = Fn6856(m, H)
	a = m.M
	b = m.StepsLeft
	cC = 1
	eM = m.G1
	if eM == cC {
		f = A
		g = B
		h = al
		i = V
		j = H
		k = W
		l = X
		n = R
		o = Y
		p = Z
		q = aa
		r = ab
		s = cC
		goto a
	}
	am = eL
	goto bg
bh:
	cD = base.B2i32(am != 2)
	if am != 2 {
		bv = cD
		aG = am
		goto H
	}
	cE = cD
	goto bi
G:
	aF = A + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	cH = base.B2i32(bu != 2)
	if bu != 2 {
		bG = A
		bH = B
		aO = bu
		bI = cH
		bJ = aF
		bK = R
		goto N
	}
	cI = A + 12
	*(*int32)(unsafe.Add(a, uint32(cI))) = B
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	ad = A
	bL = B
	bM = cI
	bN = cH
	bO = H
	bP = aF
	aP = R
	goto j
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	eR = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = aG
	aH = eR >> 15
	aI = G + 32
	aJ = eQ
	goto J
K:
	ac = 0
	eT = m.G1
	if eT == 2 {
		goto bj
	}
	an = aJ
	aK = aH
	bw = 16994009
	ao = aI
	cJ = ac
	cK = ac
	cL = ac
	cM = ac
	cN = ac
bk:
	e7 = m.G1
	if e7 == 2 {
		goto bl
	}
	aL = ac
bm:
	fe = m.G1
	if fe == 0 {
		goto bn
	}
	bz = cJ
	bA = cK
	aM = cL
	bB = cM
	bC = cN
bo:
	fi = m.G1
	cQ = 0
	if base.B2i32(fi == cQ)|base.B2i32(aL == cQ) != 0 {
		goto bp
	}
	N = ao
bq:
	fl = m.G1
	if fl == 0 {
		goto br
	}
	aN = aK
bs:
	fn = m.G1
	if fn == 0 {
		goto bt
	}
bu:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aL == 1) != 0 {
		goto bv
	}
d:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aL == 2) != 0 {
		goto bw
	}
bx:
	fs = m.G1
	if fs == 0 {
		goto e
	}
by:
	ft = m.G1
	if ft == 0 {
		goto bz
	}
e:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
n:
	fF = m.G1
	if fF == 1 {
		f = aH
		g = aI
		h = bv
		i = V
		j = H
		k = aG
		l = X
		n = aJ
		o = Y
		p = Z
		q = aa
		r = ab
		s = 2
		goto a
	}
	goto L
bj:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 36
	eX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(I)))
	eZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = eY
	aK = e6
	bw = eZ
	ao = e0
	cJ = e1
	cK = e2
	cL = e3
	cM = e4
	cN = e5
	goto bk
f:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bF
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = bC
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 36
	goto n
bl:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	aL = fd
	goto bm
bn:
	ff = m.G0
	bx = ff - 16
	m.G0 = bx
	cO = an + 8
	fg = *(*int32)(unsafe.Add(a, uint32(cO)))
	by = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.StepsLeft = b - 1
	fh = Fn5558(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = ao
	if by != 6 {
		goto bB
	}
	cP = 0
bC:
	bz = by
	bA = bx
	aM = cO
	bB = cP
	bC = fh
	goto bo
bB:
	cP = by
	goto bC
bp:
	cR = 0
	m.StepsLeft = b - 1
	fj = Fn3886(m, bB, bC, aK, -1, cR, bw, ao)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		bD = aK
		bE = ao
		bF = cR
		goto f
	}
	N = fj
	goto bq
br:
	switch bz {
	case 0:
		goto by
	default:
		goto e
	case 2:
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = N
	aN = base.B2i32(N == 0)
	goto bs
bt:
	if aN != 0 {
		goto d
	}
	if N&3 != 0 {
		goto d
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4361(m, an, N)
	a = m.M
	b = m.StepsLeft
	cS = 1
	fp = m.G1
	if fp == cS {
		bD = aN
		bE = N
		bF = cS
		goto f
	}
	goto d
bw:
	m.StepsLeft = b - 1
	Fn4055(m, N)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bD = aN
		bE = N
		bF = 2
		goto f
	}
	goto bx
bz:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 6
	goto e
bA:
	m.G0 = bA + 16
	goto n
M:
	aD = 0
	goto b
O:
	m.StepsLeft = b - 1
	fI = Fn7523(m, aO, H)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		f = bG
		g = bH
		h = aO
		i = bI
		j = H
		k = bJ
		l = X
		n = bK
		o = Y
		p = Z
		q = aa
		r = ab
		s = 3
		goto a
	}
	cT = fI
	goto P
Q:
	aQ = bM
	goto R
S:
	if aQ != 0 {
		dE = aQ
		goto a1
	}
	d = ad + 16
	v = ad + 4
	w = ad + 12
	goto T
V:
	cW = *(*int32)(unsafe.Add(a, uint32(D+24)))
	fN = *(*int32)(unsafe.Add(a, uint32(cW)))
	ap = int32(uint32(fN)>>8)&127 - 63
	ae = cW
	goto W
X:
	switch ap {
	case 0:
	case 1:
		av = x
		a3 = y
		ce = ap
		a4 = S
		aw = ae
		a5 = O
		a6 = D
		goto av
	default:
		F = x
		ag = y
		dk = ap
		dl = S
		U = ae
		dm = O
		ah = D
		goto az
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	aR = fP
	goto Y
Z:
	bQ = 0
	fR = m.G1
	if fR == 2 {
		goto bD
	}
	aq = aR
	cX = bQ
	cY = bQ
bE:
	fZ = m.G1
	if fZ == 2 {
		goto bF
	}
	cZ = bQ
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
	aS = aq
	bS = cX
	bT = cY
bI:
	ga = m.G1
	c0 = 0
	if base.B2i32(ga == c0)|base.B2i32(cZ == c0) != 0 {
		goto bJ
	}
	c1 = aS
bK:
	gd = m.G1
	if gd == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gn = m.G1
	if gn == 1 {
		f = x
		g = y
		h = aR
		i = S
		j = ae
		k = d
		l = O
		n = D
		o = C
		p = v
		q = w
		r = z
		s = 4
		goto a
	}
	E = c2
	goto aa
bD:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bR)))
	fX = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aq = fW
	cX = fY
	cY = fX
	goto bE
bM:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aS
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bS
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	c2 = 0
	goto o
bF:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cZ = f5
	goto bG
bH:
	f7 = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	aS = f9
	bS = f8
	bT = f7
	goto bI
bJ:
	m.StepsLeft = b - 1
	gb = Fn7436(m, bT, bS, aS)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bM
	}
	c1 = gb
	goto bK
bL:
	c2 = c1
	goto o
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(x+20)))
	ar = base.B2i32(gq == 0)
	goto ac
ad:
	c3 = gr
	goto ae
af:
	m.StepsLeft = b - 1
	gt = Fn6856(m, E)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = x
		g = y
		h = ar
		i = S
		j = E
		k = d
		l = O
		n = D
		o = C
		p = v
		q = w
		r = z
		s = 5
		goto a
	}
	T = gt
	goto ag
ah:
	bV = base.B2i32(T == 2)
	if T == 2 {
		bW = T
		bX = bV
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		c5 = T
		c6 = bV
		c7 = O
		c8 = c4
		goto am
	}
	aV = T
	b2 = bV
	b3 = O
	aW = c4
	aX = -1
	goto ap
ai:
	aT = x + 8
	bY = *(*int32)(unsafe.Add(a, uint32(aT)))
	bZ = base.B2i32(bY != 2)
	if bZ != 0 {
		b0 = aT
		as = bY
		aU = bZ
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	bg = x
	bh = y
	bi = aT
	bj = bY
	bk = E
	bl = bZ
	bm = D
	bn = C
	bo = z
	goto c
ak:
	m.StepsLeft = b - 1
	gy = Fn7523(m, as, E)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = x
		g = y
		h = b0
		i = as
		j = E
		k = d
		l = aU
		n = D
		o = C
		p = v
		q = w
		r = z
		s = 6
		goto a
	}
	b1 = gy
	goto al
an:
	c9 = x
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aV
	aY = G + 16
	goto ar
as:
	af = 0
	gF = m.G1
	if gF == 2 {
		goto bN
	}
	at = aW
	aZ = aX
	b4 = 16994009
	au = aY
	da = af
	db = af
	dc = af
	dd = af
	de = af
bO:
	gT = m.G1
	if gT == 2 {
		goto bP
	}
	a0 = af
bQ:
	g0 = m.G1
	if g0 == 0 {
		goto bR
	}
	b7 = da
	b8 = db
	a1 = dc
	b9 = dd
	ca = de
bS:
	g4 = m.G1
	dh = 0
	if base.B2i32(g4 == dh)|base.B2i32(a0 == dh) != 0 {
		goto bT
	}
	P = au
bU:
	g7 = m.G1
	if g7 == 0 {
		goto bV
	}
	a2 = aZ
bW:
	g9 = m.G1
	if g9 == 0 {
		goto bX
	}
bY:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(a0 == 1) != 0 {
		goto bZ
	}
g:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(a0 == 2) != 0 {
		goto b0
	}
b1:
	he = m.G1
	if he == 0 {
		goto h
	}
b2:
	hf = m.G1
	if hf == 0 {
		goto b3
	}
h:
	hh = m.G1
	if hh == 0 {
		goto b4
	}
p:
	hr = m.G1
	if hr == 1 {
		f = aX
		g = aY
		h = aV
		i = b2
		j = E
		k = d
		l = b3
		n = aW
		o = C
		p = v
		q = w
		r = z
		s = 7
		goto a
	}
	goto at
bN:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 36
	gJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(K)))
	gL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(K)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(K)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(K)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	at = gK
	aZ = gS
	b4 = gL
	au = gM
	da = gN
	db = gO
	dc = gP
	dd = gQ
	de = gR
	goto bO
i:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cd
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = ca
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 36
	goto p
bP:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	a0 = gZ
	goto bQ
bR:
	g1 = m.G0
	b5 = g1 - 16
	m.G0 = b5
	df = at + 8
	g2 = *(*int32)(unsafe.Add(a, uint32(df)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.StepsLeft = b - 1
	g3 = Fn5558(m, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = au
	if b6 != 6 {
		goto b5
	}
	dg = 0
b6:
	b7 = b6
	b8 = b5
	a1 = df
	b9 = dg
	ca = g3
	goto bS
b5:
	dg = b6
	goto b6
bT:
	di = 0
	m.StepsLeft = b - 1
	g5 = Fn3886(m, b9, ca, aZ, -1, di, b4, au)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		cb = aZ
		cc = au
		cd = di
		goto i
	}
	P = g5
	goto bU
bV:
	switch b7 {
	case 0:
		goto b2
	default:
		goto h
	case 2:
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = P
	a2 = base.B2i32(P == 0)
	goto bW
bX:
	if a2 != 0 {
		goto g
	}
	if P&3 != 0 {
		goto g
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4361(m, at, P)
	a = m.M
	b = m.StepsLeft
	dj = 1
	hb = m.G1
	if hb == dj {
		cb = a2
		cc = P
		cd = dj
		goto i
	}
	goto g
b0:
	m.StepsLeft = b - 1
	Fn4055(m, P)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		cb = a2
		cc = P
		cd = 2
		goto i
	}
	goto b1
b3:
	hg = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 6
	goto h
b4:
	m.G0 = b8 + 16
	goto p
au:
	aD = 0
	goto b
aw:
	m.StepsLeft = b - 1
	hu = Fn5432(m, av, aw)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		f = av
		g = a3
		h = ce
		i = a4
		j = aw
		k = d
		l = a5
		n = a6
		o = C
		p = v
		q = w
		r = z
		s = 8
		goto a
	}
	a7 = hu
	goto ax
ay:
	if a7 != 0 {
		bg = av
		bh = a3
		bi = a7
		bj = a4
		bk = aw
		bl = a5
		bm = a6
		bn = C
		bo = z
		goto c
	}
	aD = 0
	goto b
aA:
	dn = F + 8
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ax = dn
	ay = do
	az = base.B2i32(do == 2)
	goto aB
aC:
	if az != 0 {
		dw = ax
		dx = ay
		dy = az
		ck = C
		cl = z
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	hz = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = hz
	goto aD
aE:
	m.StepsLeft = b - 1
	hB = Fn7416(m, ay)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		f = F
		g = ag
		h = ax
		i = ay
		j = U
		k = d
		l = az
		n = ah
		o = aA
		p = v
		q = w
		r = z
		s = 9
		goto a
	}
	Q = hB
	goto aF
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if cf != 0 {
		goto b7
	}
	dp = -1
b8:
	hF = *(*int32)(unsafe.Add(a, uint32(v)))
	hG = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Q
	a8 = hG
	a9 = dp
	aB = hF
	goto aH
b7:
	hE = *(*int32)(unsafe.Add(a, uint32(cf)))
	dp = hE >> 15
	goto b8
aI:
	dq = 1
	m.StepsLeft = b - 1
	hI = Fn5308(m, aA, a9, a8, 7, dq, G)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == dq {
		f = F
		g = ag
		h = Q
		i = a8
		j = U
		k = d
		l = a9
		n = ah
		o = aA
		p = v
		q = w
		r = aB
		s = 10
		goto a
	}
	aC = hI
	goto aJ
aK:
	cg = aB + 12
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = dr
	*(*int32)(unsafe.Add(a, uint32(cg))) = aC
	ds = dr + 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = aC
	ba = base.B2i32(Q == 0)
	ch = ds
	ci = cg
	goto aL
aM:
	if ba != 0 {
		cj = ba
		goto l
	}
	dt = Q & 3
	if dt != 0 {
		cj = dt
		goto l
	}
	hM = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = hM
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4361(m, bb, Q)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		f = F
		g = ag
		h = Q
		i = bb
		j = U
		k = d
		l = ch
		n = ah
		o = ci
		p = v
		q = w
		r = aB
		s = 11
		goto a
	}
	goto aP
aQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	du = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	dv = du
	goto aR
aT:
	hS = *(*int32)(unsafe.Add(a, uint32(F)))
	hT = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = 0
	bd = hS
	be = hT
	goto aU
aV:
	m.StepsLeft = b - 1
	hV = Fn5312(m, bd, be, U, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		f = F
		g = ag
		h = bc
		i = bd
		j = U
		k = d
		l = be
		n = ah
		o = ck
		p = v
		q = w
		r = cl
		s = 12
		goto a
	}
	bf = hV
	goto aW
aX:
	hY = base.B2i32(bf == 0)
	if bf == 0 {
		aD = bc
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = hZ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	dA = dz
	dB = hY
	goto aY
aZ:
	cm = bm + 32
	dC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if dC != 0 {
		x = bg
		y = bh
		cU = cm
		S = bj
		cV = bk
		O = bl
		D = dC
		C = bn
		z = bo
		goto U
	}
	dD = cm
	goto a0
a2:
	dF = dE
	goto a3
a4:
	m.G0 = G + 48
	m.StepsLeft = b
	return aD
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bx, by, bz, bA, bB, r, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var e, g, B, c, aS, aT, aU, aV, x, bL, bM, bN, bO, bP, bQ, bR int32
	var f, bS, bT, aW, aX, aY, y, z, A, d, bU, aZ, bV, N, O, P int32
	var Q, bW, a0, a1, bX, bY, C, bZ, a2, a3, ao, b0, b1, ap, a4, a5 int32
	var b2, aq, ar, R, as, at, S, au, b3, av, b4, b5, D, b6, a6, aw int32
	var h, a7, a8, ax, ay, az, b7, a9, b8, T, U, u, b9, ba, ca, cb int32
	var E, cc, aA, bb, cd, ce, cf, v, V, W, X, cg, bc, ch, ci, F int32
	var cj, bd, ck, cl, Y, Z, G, cm, be, cn, co, H, cp, aB, cq, cr int32
	var aC, bf, bg, cs, bh, aa, ab, aD, aE, ac, ct, bi, cu, cv, I, cw int32
	var bj, aF, s, ad, bk, aG, aH, J, cx, cy, ae, cz, cA, cB, aI, cC int32
	var bl, cD, cE, af, ag, ah, ai, cF, bm, bn, cG, cH, K, cI, aJ, aK int32
	var cJ, cK, aL, cL, bo, aj, ak, aM, aN, al, cM, bp, cN, cO, L, cP int32
	var bq, aO, aP, aQ, br, bs, bt, bu, cQ, am, cR, cS, cT, bv, cU, an int32
	var cV, bw, aR, cW, i, j, k, l, n, o, p, q, cX, cY, cZ, c0 int32
	var c1, c2, t, c3, c4, c5 int32
	w = 0
	bx = m.G1
	if bx == 2 {
		goto d
	}
	e = l0
	g = l1
	B = l2
	c = l3
	aS = w
	aT = w
	aU = w
	aV = w
	x = w
e:
	bL = m.G1
	if bL == 2 {
		goto f
	}
	f = w
g:
	bS = m.G1
	if bS == 0 {
		goto h
	}
	y = aS
	z = aT
	A = aU
	d = aV
i:
	bU = m.G1
	if bU == 0 {
		goto j
	}
	N = B
	O = y
	P = z
	Q = A
k:
	bW = m.G1
	a0 = 0
	if base.B2i32(bW == a0)|base.B2i32(f == a0) != 0 {
		goto l
	}
	C = N
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	ar = g
	R = C
	as = O
	at = P
	S = Q
	au = x
o:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	D = ar
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	h = D
	a7 = R
	a8 = as
	ax = at
	ay = S
	az = au
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	T = a7
	U = a8
	u = ay
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	E = U
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	v = T
	V = E
	W = ax
	X = az
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	F = V
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	Y = F
	Z = W
	G = X
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	H = Y
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	aa = h
	ab = v
	aD = H
	aE = Z
	ac = u
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	I = aa
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	s = I
	ad = ab
	bk = aD
	aG = aE
	aH = ac
	J = G
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	ae = bk
M:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	aI = ad
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	af = aI
	ag = ae
	ah = aG
	ai = aH
Q:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
	K = af
S:
	cI = m.G1
	if cI == 0 {
		goto T
	}
	aj = s
	ak = K
	aM = ag
	aN = ah
	al = ai
U:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 8) != 0 {
		goto V
	}
	L = aj
W:
	cP = m.G1
	if cP == 0 {
		goto X
	}
	aP = L
	aQ = ak
	br = aM
	bs = aN
	bt = al
	bu = J
Y:
	cQ = m.G1
	if cQ != 0 {
		goto Z
	}
	am = 0
aa:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 9) != 0 {
		goto ab
	}
	bv = e
ac:
	cU = m.G1
	if bv|cU == 0 {
		aR = am
		goto c
	}
	an = am
b:
	cV = m.G1
	if cV != 0 {
		goto ad
	}
	bw = 1
ae:
	aR = bw
c:
	cW = m.G1
	if cW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bC
	g = bK
	B = bD
	c = bE
	aS = bF
	aT = bG
	aU = bH
	aV = bI
	x = bJ
	goto e
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = q
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = p
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 36
	m.StepsLeft = b
	return 0
f:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	f = bR
	goto g
h:
	bT = m.G0
	aW = bT - 112
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = int32(uint32(aX)>>8) & 127
	y = aY
	z = aY - 88
	A = aX
	d = aW
	goto i
j:
	switch z {
	case 0:
		s = g
		ad = B
		bk = y
		aG = z
		aH = A
		J = x
		goto K
	case 1:
		h = g
		a7 = B
		a8 = y
		ax = z
		ay = A
		az = x
		goto s
	default:
	}
	if y != 52 {
		aP = g
		aQ = B
		br = y
		bs = z
		bt = A
		bu = x
		goto Y
	}
	aZ = g + 20
	bV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	N = bV
	O = aZ
	P = d + 16
	Q = A >> 15
	goto k
l:
	a1 = 1
	m.StepsLeft = b - 1
	bX = Fn5308(m, e, Q, N, 7, a1, P)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == a1 {
		i = g
		j = N
		k = c
		l = O
		n = P
		o = Q
		p = x
		q = 0
		goto a
	}
	C = bX
	goto m
n:
	a2 = C + 8
	a3 = c + 12
	ao = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao
	*(*int32)(unsafe.Add(a, uint32(a3))) = C
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = C
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = *(*int32)(unsafe.Add(a, uint32(g+24)))
	a4 = 0
	a5 = base.B2i32(ap&1 == a4)
	if a5 == a4 {
		goto ag
	}
	m.StepsLeft = b - 1
	b2 = Fn7835(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = b2
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = aq
	R = b0 >> 15
	as = a5
	at = ao
	S = b1
	au = a2
	goto o
ag:
	aq = ap<<8 | 14
	goto ah
p:
	av = 1
	m.StepsLeft = b - 1
	b4 = Fn5308(m, e, R, S, 37, av, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == av {
		i = ar
		j = R
		k = c
		l = as
		n = at
		o = S
		p = au
		q = av
		goto a
	}
	D = b4
	goto q
r:
	a6 = c + 12
	aw = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(a6))) = D
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = D
	an = aw
	goto b
t:
	a9 = h + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	T = ay >> 15
	U = b8
	u = a9
	goto u
v:
	ba = 0
	m.StepsLeft = b - 1
	ca = Fn5305(m, e, T, U, 9, ba, ba)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		i = h
		j = T
		k = c
		l = U
		n = ax
		o = u
		p = az
		q = 2
		goto a
	}
	E = ca
	goto w
x:
	aA = c + 12
	bb = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = E
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cf
	v = aA
	V = cd
	W = ce >> 15
	X = d - -64
	goto y
z:
	bc = 1
	m.StepsLeft = b - 1
	ch = Fn5308(m, e, W, V, 7, bc, X)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == bc {
		i = h
		j = v
		k = c
		l = V
		n = W
		o = u
		p = X
		q = 3
		goto a
	}
	F = ch
	goto A
B:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = F
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 6
	Y = ck
	Z = cl >> 15
	G = d + 48
	goto C
D:
	be = 1
	m.StepsLeft = b - 1
	cn = Fn5308(m, e, Z, Y, 7, be, G)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == be {
		i = h
		j = v
		k = c
		l = Y
		n = Z
		o = u
		p = G
		q = 4
		goto a
	}
	H = cn
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = H
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bf = 0
	bg = base.B2i32(aC&1 == bf)
	if bg == bf {
		goto ai
	}
	m.StepsLeft = b - 1
	cs = Fn7835(m, aC)
	a = m.M
	b = m.StepsLeft
	bh = cs
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bh
	aa = d + 32
	ab = cq >> 15
	aD = bg
	aE = aB
	ac = cr
	goto G
ai:
	bh = aC<<8 | 14
	goto aj
H:
	bi = 1
	m.StepsLeft = b - 1
	cu = Fn5308(m, e, ab, ac, 37, bi, aa)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == bi {
		i = aa
		j = ab
		k = c
		l = aD
		n = aE
		o = ac
		p = G
		q = 5
		goto a
	}
	I = cu
	goto I
J:
	bj = c + 12
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(bj))) = I
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = I
	an = aF
	goto b
L:
	cy = *(*int32)(unsafe.Add(a, uint32(s+24)))
	ae = cy
	goto M
N:
	m.StepsLeft = b - 1
	cA = Fn5434(m, e, ae, ad, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		i = s
		j = ad
		k = c
		l = ae
		n = aG
		o = aH
		p = J
		q = 6
		goto a
	}
	aI = cA
	goto O
P:
	if aI != 0 {
		bl = s + 20
		cD = *(*int32)(unsafe.Add(a, uint32(bl)))
		cE = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
		af = cD
		ag = cE >> 15
		ah = d + 96
		ai = bl
		goto Q
	}
	aR = 0
	goto c
R:
	bm = 7
	bn = 1
	m.StepsLeft = b - 1
	cG = Fn5308(m, e, ag, af, bm, bn, ah)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == bn {
		i = s
		j = af
		k = c
		l = ag
		n = ah
		o = ai
		p = J
		q = bm
		goto a
	}
	K = cG
	goto S
T:
	aJ = c + 12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = K
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	aL = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if aL&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cL = Fn7835(m, aL)
	a = m.M
	b = m.StepsLeft
	bo = cL
al:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bo
	aj = d + 80
	ak = cJ >> 15
	aM = aJ
	aN = aK
	al = cK
	goto U
ak:
	bo = aL<<8 | 14
	goto al
V:
	bp = 1
	m.StepsLeft = b - 1
	cN = Fn5308(m, e, ak, al, 37, bp, aj)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == bp {
		i = aj
		j = ak
		k = c
		l = aM
		n = aN
		o = al
		p = J
		q = 8
		goto a
	}
	L = cN
	goto W
X:
	bq = c + 12
	aO = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(bq))) = L
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = L
	an = aO
	goto b
Z:
	am = c
	goto aa
ab:
	m.StepsLeft = b - 1
	cS = Fn5312(m, e, aQ, aP, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		i = aP
		j = aQ
		k = am
		l = br
		n = bs
		o = bt
		p = bu
		q = 9
		goto a
	}
	bv = cS
	goto ac
ad:
	bw = an
	goto ae
af:
	m.G0 = d + 112
	m.StepsLeft = b
	return aR
}
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bs, bt, bu, bv, bw, d, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, e, ag, ah, ai, aj, B, ak, al, o, aJ, aK int32
	var am, an, G, bL, bM, bN, bO, bP, bQ, bR, n, bS, aL, aM, ao, g int32
	var bT, aN, aO, bU, bV, bW, bX, bY, ap, bZ, b0, b1, aq, ar, as, b2 int32
	var b3, b4, b5, b6, b7, b8, aP, b9, H, ca, aQ, cb, cc, aR, cd, ce int32
	var cf, cg, ch, ci, cj, at, ck, cl, cm, aS, cn, h, co, aT, aU, I int32
	var J, cp, au, cq, cr, j, cs, av, ct, aV, cu, aW, cv, aX, cw, cx int32
	var aY, aZ, cy, a0, cz, a1, cA, K, L, aw, a2, a3, C, cB, a4, N int32
	var ax, O, P, cC, Q, ay, a5, cD, R, cE, cF, D, cG, a6, S, az int32
	var T, U, cH, V, aA, a7, cI, cJ, cK, a8, cL, a9, p, q, r, s int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, W, cU, cV, cW, cX, k, ba, bb int32
	var l, cY, cZ, c0, c1, c2, c3, c4, E, c5, c6, t, c7, c8, bc, c int32
	var F, bd, c9, da, be, aB, X, db, bf, bg, dc, dd, bh, aC, de, df int32
	var bi, aD, aE, dg, bj, aF, dh, Y, di, bk, dj, aG, Z, dk, aa, dl int32
	var dm, dn, aH, do, bl, aI, dp, dq, dr, bm, bn, ds, ab, ac, ad, dt int32
	var du, dv, dw, dx, dy, ae, dz, dA, dB, bo, dC, af, dD, dE, dF, dG int32
	var dH, bp, dI, u, v, w, x, y, z, A, dJ, dK, dL, dM, dN, dO int32
	var f, dP, dQ, dR int32
	var dS, bq, dT, dU, br int64
	_, _ = cC, cH
	i = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	e = l0
	ag = l1
	ah = l2
	ai = l3
	aj = l4
	B = l5
	ak = l6
	al = l7
	o = l8
	aJ = i
	aK = i
	am = i
	an = i
	G = i
h:
	bL = m.G1
	if bL == 2 {
		goto i
	}
	n = i
j:
	bS = m.G1
	if bS == 0 {
		goto k
	}
	ao = aJ
	g = aK
l:
	bT = m.G1
	aN = 0
	if base.B2i32(bT == aN)|base.B2i32(n == aN) != 0 {
		goto m
	}
	h = an
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	I = ao
	J = am
p:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	j = I
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	p = o
	q = j
	r = J
	s = G
t:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	af = e
x:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(n == 4) != 0 {
		goto y
	}
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 5) != 0 {
		goto A
	}
	bp = af
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 56
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = bx
	ag = bK
	ah = by
	ai = bz
	aj = bA
	B = bB
	ak = bC
	al = bD
	o = bE
	aJ = bF
	aK = bG
	am = bH
	an = bI
	G = bJ
	goto h
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = A
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = z
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 56
	m.StepsLeft = b
	return 0
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	n = bR
	goto j
k:
	aL = m.G0
	aM = aL - 48
	m.G0 = aM
	ao = aL
	g = aM
	goto l
m:
	aO = 0
	bU = m.G1
	if bU == 2 {
		goto D
	}
	aq = 7
	ar = aO
	as = 16
E:
	b2 = m.G1
	if b2 == 2 {
		goto F
	}
	aP = aO
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	H = aq
I:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(aP == aQ) != 0 {
		goto J
	}
	aR = H
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cn = m.G1
	if cn == 1 {
		u = e
		v = o
		w = ao
		x = am
		y = an
		z = G
		A = 0
		goto a
	}
	h = aS
	goto n
D:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = bZ
	ar = b0
	as = b1
	goto E
M:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	aS = 0
	goto c
F:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aP = b8
	goto G
H:
	H = aq<<12 | 256 | 26
	goto I
J:
	m.StepsLeft = b - 1
	cb = Fn4357(m, ar, H, as)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto M
	}
	aR = cb
	goto K
L:
	aS = aR
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	aT = h + 4
	*(*int64)(unsafe.Add(a, uint32(aT))) = 0
	if B != 0 {
		goto N
	}
	aU = 104
O:
	I = aU
	J = aT
	goto p
N:
	aU = 112
	goto O
q:
	au = 1
	m.StepsLeft = b - 1
	cq = Fn4369(m, au, I)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == au {
		u = e
		v = o
		w = I
		x = J
		y = h
		z = G
		A = au
		goto a
	}
	j = cq
	goto r
s:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(j+17))) = av
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(j+20))) = av
	aV = j + 86
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if B != 0 {
		goto P
	}
	aW = av
Q:
	cv = cu&65503 | aW
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	dS = *(*int64)(unsafe.Add(a, uint32(e+48)))
	*(*int64)(unsafe.Add(a, uint32(j+96))) = dS
	aX = j + 84
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cx = cw | 32
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cx)
	if o != 0 {
		goto R
	}
	aY = 18695360
S:
	bq = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bq
	aZ = 0
	cy = *(*int32)(unsafe.Add(a, uint32(e+100)))
	if aZ < cy {
		goto T
	}
	a0 = aZ
U:
	cz = base.I32_wrap_i64(bq)&65023 | a0
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(cz)
	a1 = e + 40
	cA = *(*int32)(unsafe.Add(a, uint32(a1)))
	K = *(*int32)(unsafe.Add(a, uint32(cA+452)))
	L = g + 32
	aw = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = aw + 380
	a3 = e + 8
	C = *(*int32)(unsafe.Add(a, uint32(a3)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw+388)))
	N = 0
	ax = cB - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(uint32(ax-N)>>1) + N
	P = *(*int32)(unsafe.Add(a, uint32(a4+O<<2)))
	if C == P {
		goto W
	}
	cC = base.B2i32(uint32(P) < uint32(C))
	if uint32(P) < uint32(C) {
		goto X
	}
	Q = N
Y:
	if uint32(P) < uint32(C) {
		goto Z
	}
	ay = O - 1
aa:
	if uint32(Q) <= uint32(ay) {
		N = Q
		ax = ay
		goto V
	}
	a5 = Q - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5 + K
	cD = *(*int32)(unsafe.Add(a, uint32(a4+a5<<2)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = C - cD
ab:
	R = g + 24
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	cF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	D = cE + cF
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw+388)))
	S = 0
	az = cG - 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(uint32(az-S)>>1) + S
	U = *(*int32)(unsafe.Add(a, uint32(a6+T<<2)))
	if D == U {
		goto ad
	}
	cH = base.B2i32(uint32(U) < uint32(D))
	if uint32(U) < uint32(D) {
		goto ae
	}
	V = S
af:
	if uint32(U) < uint32(D) {
		goto ag
	}
	aA = T - 1
ah:
	if uint32(V) <= uint32(aA) {
		S = V
		az = aA
		goto ac
	}
	a7 = V - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + K
	cI = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2)))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = D - cI
ai:
	dT = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dU
	cJ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if a8 != 0 {
		goto aj
	}
	a9 = 2
ak:
	p = a9
	q = cK
	r = g + 8
	s = g + 40
	goto t
P:
	aW = 32
	goto Q
R:
	aY = o
	goto S
T:
	a0 = 512
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = K + O
	goto ab
X:
	Q = O + 1
	goto Y
Z:
	ay = ax
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = K + T
	goto ai
ae:
	V = T + 1
	goto af
ag:
	aA = az
	goto ah
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cL
	goto ak
u:
	m.StepsLeft = b - 1
	Fn5548(m, h, ag, ah, ai, aj, r, q, B, ak, al, p, s)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		u = e
		v = p
		w = q
		x = r
		y = h
		z = s
		A = 2
		goto a
	}
	goto v
w:
	cP = m.G1
	if cP == 2 {
		goto al
	}
	k = e
	ba = i
	bb = i
	l = h
am:
	cY = m.G1
	if cY == 2 {
		goto an
	}
	E = i
ao:
	c5 = m.G1
	if c5 == 0 {
		goto ap
	}
	c = ba
	F = bb
	bd = i
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	X = F
as:
	db = m.G1
	bf = 0
	if base.B2i32(db == bf)|base.B2i32(E == bf) != 0 {
		goto at
	}
au:
	dd = m.G1
	if dd == 0 {
		goto av
	}
	aF = X
d:
	dh = m.G1
	if dh != 0 {
		goto aw
	}
	Y = c + 32
ax:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(E == 1) != 0 {
		goto ay
	}
az:
	aG = k
	Z = Y
e:
	dk = m.G1
	if dk != 0 {
		goto aA
	}
	aa = c + 32
aB:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(E == 2) != 0 {
		goto aC
	}
	aH = aa
aD:
	do = m.G1
	if do == 0 {
		goto aE
	}
	aI = aH
aF:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(E == 3) != 0 {
		goto aG
	}
	bm = l
aH:
	bn = bm
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dC = m.G1
	if dC == 1 {
		u = e
		v = p
		w = q
		x = r
		y = h
		z = s
		A = 3
		goto a
	}
	af = bo
	goto x
al:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	cV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	k = cV
	ba = cW
	bb = cX
	l = cU
	goto am
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ad
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bo = 0
	goto f
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	E = c4
	goto ao
ap:
	c6 = m.G0
	t = c6 - 48
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = t + 32
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+84))))
	bc = c8 & 31
	c = t
	F = bc
	bd = base.B2i32(7 < uint32(bc))
	goto aq
ar:
	if bd != 0 {
		aF = F
		goto d
	}
	da = base.B2i32(int32(1)<<(uint(F)%32)&193 == 0)
	if int32(1)<<(uint(F)%32)&193 == 0 {
		aF = da
		goto d
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = be
	br = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br
	aB = c + 16
	*(*int32)(unsafe.Add(a, uint32(k+108))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(c))) = br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	X = aB
	goto as
at:
	bg = 0
	m.StepsLeft = b - 1
	Fn5335(m, l, k, c, bg, k)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ab = k
		ac = X
		ad = bg
		goto b
	}
	goto au
av:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bh != 0 {
		goto aK
	}
	bi = X
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 0 {
		aG = aD
		Z = bi
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = aD
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dg+8))) = aE
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	aG = bj
	Z = aE
	goto e
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = bh
	de = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(de+8))) = aC
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = df
	bi = aC
	goto aL
aw:
	Y = aF
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5335(m, l, k, Y, 0, k)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dj = m.G1
	if dj == bk {
		ab = k
		ac = Y
		ad = bk
		goto b
	}
	goto az
aA:
	aa = aG
	goto aB
aC:
	m.StepsLeft = b - 1
	dm = Fn5306(m, l, aa)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		ab = aa
		ac = Z
		ad = 2
		goto b
	}
	aH = dm
	goto aD
aE:
	bl = 0
	if aH == bl {
		bn = bl
		goto aI
	}
	aI = c + 32
	goto aF
aG:
	m.StepsLeft = b - 1
	dq = Fn5307(m, l, aI)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ab = aI
		ac = Z
		ad = 3
		goto b
	}
	bm = dq
	goto aH
aJ:
	m.G0 = c + 48
	bo = bn
	goto f
y:
	m.StepsLeft = b - 1
	Fn5549(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		u = af
		v = p
		w = q
		x = r
		y = h
		z = s
		A = 4
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	dG = Fn5550(m, h)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		u = af
		v = p
		w = q
		x = r
		y = h
		z = s
		A = 5
		goto a
	}
	bp = dG
	goto B
C:
	m.G0 = g + 48
	m.StepsLeft = b
	return bp
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, df, dg, dh, di, dj, x, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, f, e, d, F, G, t, bz, bA, bB, bC, bD, dv, dw, dx int32
	var dy, dz, dA, dB, i, dC, dD, bE, dE, Z, dF, aa, dG, bF, ab, dH int32
	var aP, H, bG, bH, bI, bJ, aQ, bK, bL, bM, aR, bN, bO, dI, N, aS int32
	var dJ, ac, dK, ad, dL, bP, ae, dM, aT, I, bQ, bR, bS, bT, aU, bU int32
	var bV, bW, aV, bX, bY, dN, O, bZ, b0, b1, b2, aW, af, dO, dP, b3 int32
	var dQ, dR, b4, dS, dT, b5, c, ag, g, ah, aX, dU, dV, aY, dW, aZ int32
	var dX, ai, dY, b6, P, dZ, d0, d1, d2, d3, aj, d4, d5, d6, d7, ak int32
	var b7, b8, b9, d8, d9, ea, eb, ec, ed, ee, ca, ef, eg, a0, cb, cc int32
	var cd, ce, cf, eh, al, ei, cg, am, ch, an, ej, ci, ek, cj, ck, cl int32
	var cm, cn, el, a1, a2, em, co, en, eo, ep, eq, er, es, et, eu, ao int32
	var ev, ew, ex, ey, ez, ap, eA, eB, aq, eC, eD, a3, eE, cp, eF, cq int32
	var ar, eG, a4, eH, eI, eJ, eK, eL, J, eM, eN, eO, eP, eQ, eR, a5 int32
	var a6, a7, a8, cr, cs, eS, eT, eU, eV, eW, eX, eY, ct, eZ, e0, a9 int32
	var cu, ba, bb, e1, cv, e2, e3, e4, e5, e6, e7, e8, e9, fa, K, fb int32
	var fc, fd, cw, fe, cx, ff, cy, cz, as, u, fg, fh, fi, at, fj, fk int32
	var fl, au, h, fm, cA, fn, fo, Q, fp, cB, fq, bc, fr, fs, ft, fu int32
	var fv, bd, fw, fx, fy, z, cC, cD, fz, fA, fB, fC, fD, fE, fF, be int32
	var fG, fH, cE, cF, fI, fJ, fK, bf, R, fL, fM, fN, bg, fO, bh, fP int32
	var av, fQ, cG, fR, fS, aw, fT, fU, cH, bi, fV, fW, cI, fX, fY, fZ int32
	var cJ, cK, f0, f1, f2, f3, f4, f5, bj, f6, f7, f8, cL, f9, cM, ax int32
	var ga, gb, cN, gc, gd, ge, gf, gg, ay, gh, gi, gj, gk, bk, bl, az int32
	var cO, gl, gm, gn, gp, gq, gr, gs, cP, gt, gu, S, bm, bn, gv, cQ int32
	var bo, gw, gx, cR, gy, gz, gA, gB, gC, gD, gE, aA, gF, gG, gH, cS int32
	var gI, cT, gJ, T, gK, cU, bp, cV, cW, aB, C, gL, gM, gN, bq, gO int32
	var gP, gQ, aC, gR, cX, gS, gT, gU, gV, gW, cY, gX, gY, aD, cZ, gZ int32
	var g0, g1, g2, g3, g4, g5, c0, g6, g7, br, g8, c1, bs, g9, ha, c2 int32
	var hb, hc, hd, he, hf, hg, hh, c3, hi, hj, hk, c4, hl, j, hm, c5 int32
	var hn, ho, aE, hp, c6, bt, c7, v, w, U, hq, hr, hs, A, ht, hu int32
	var hv, hw, V, hx, hy, hz, hA, aF, hB, hC, c8, L, W, hD, hE, hF int32
	var X, hG, c9, hH, hI, hJ, hK, aG, aH, aI, hL, hM, hN, hO, da, hP int32
	var bu, aJ, aK, hQ, hR, hS, hT, hU, db, D, Y, hV, bv, aL, bw, bx int32
	var by, aM, dc, aN, aO, dd, de, B, hW, k, l, n, o, p, q, r int32
	var s, hX, hY, hZ, h0, h1, h2, y, h3, h4, h5 int32
	_, _, _, _, _ = e2, fW, hI, hM, hR
	E = 0
	df = m.G1
	if df == 2 {
		goto B
	}
	f = l0
	e = l1
	d = l2
	F = l3
	G = l4
	t = l5
	bz = E
	bA = E
	bB = E
	bC = E
	bD = E
C:
	dv = m.G1
	if dv == 2 {
		goto D
	}
	i = E
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	c = bz
	ag = bA
	g = bB
	ah = bC
	aX = bD
G:
	dU = m.G1
	if dU == 0 {
		goto H
	}
	aY = ag
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	ai = aY
K:
	dY = m.G1
	b6 = 0
	if base.B2i32(dY == b6)|base.B2i32(i == b6) != 0 {
		goto L
	}
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	cq = ai
O:
	ar = cq
j:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
Q:
	cx = ar
R:
	ff = m.G1
	if ff == 0 {
		goto S
	}
	as = F
	u = cx
T:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	at = as
V:
	fj = m.G1
	if fj == 0 {
		goto W
	}
	au = at
	h = G
X:
	fm = m.G1
	if fm == 0 {
		goto Y
	}
	Q = au
Z:
	fp = m.G1
	if Q != 0 {
		goto aa
	}
	cB = 1
ab:
	if cB != 0 {
		goto ac
	}
	ax = Q
ad:
	ga = m.G1
	if ga == 0 {
		goto ae
	}
af:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
	cT = f
ah:
	gJ = m.G1
	if gJ == 0 {
		goto ai
	}
	cV = cT
	cW = ax
aj:
	aB = cV
	C = cW
k:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(i == 5) != 0 {
		goto ak
	}
	bq = aB
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	aC = bq
an:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(i == 6) != 0 {
		goto ao
	}
	j = d
ap:
	hm = m.G1
	if hm == 0 {
		goto aq
	}
	v = aC
	w = e
	U = C
ar:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
	A = g
at:
	ht = m.G1
	if ht == 0 {
		goto au
	}
av:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
	V = U
ax:
	hx = m.G1
	if hx == 0 {
		goto ay
	}
az:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(i == 9) != 0 {
		goto aA
	}
	aF = V
aB:
	hB = m.G1
	if hB == 0 {
		goto aC
	}
	L = aF
	W = A
aD:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	X = v
aF:
	hG = m.G1
	if X != 0 {
		goto aG
	}
	c9 = 1
aH:
	if c9 == 0 {
		aG = X
		aH = L
		aI = W
		goto l
	}
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(i == 11) != 0 {
		goto aI
	}
aJ:
	hK = m.G1
	if hK == 0 {
		B = L
		goto b
	}
	aG = X
	aH = L
	aI = W
l:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(i == 12) != 0 {
		goto aK
	}
aL:
	hO = m.G1
	if hO == 0 {
		goto aM
	}
	bu = aG
	aJ = aH
	aK = aI
m:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(i == 13) != 0 {
		goto aN
	}
aO:
	hT = m.G1
	if hT == 0 {
		goto aP
	}
	D = j
	Y = aJ
c:
	hV = m.G1
	if hV == 0 {
		goto aQ
	}
	de = Y
aR:
	B = de
b:
	hW = m.G1
	if hW == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 44
	dj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	do = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+40))
	du = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = dk
	e = du
	d = dl
	F = dm
	G = dn
	t = do
	bz = dp
	bA = dq
	bB = dr
	bC = ds
	bD = dt
	goto C
a:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = s
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = aX
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 44
	m.StepsLeft = b
	return 0
D:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	i = dB
	goto E
F:
	dD = m.G0
	bE = dD + -64
	m.G0 = bE
	if t != 0 {
		goto aT
	}
aU:
	if e&3 == 0 {
		H = e
		goto d
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dE == 0 {
		goto aV
	}
	Z = e + 1
	if Z&3 == 0 {
		H = Z
		goto d
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dF == 0 {
		N = Z
		goto e
	}
	aa = e + 2
	if aa&3 == 0 {
		H = aa
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dG == 0 {
		N = aa
		goto e
	}
	bF = 3
	ab = e + bF
	if ab&bF == 0 {
		H = ab
		goto d
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dH == 0 {
		N = ab
		goto e
	}
	aP = e + 4
	if aP&3 != 0 {
		N = aP
		goto e
	}
	H = aP
d:
	bG = H - 5
	bH = H - 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aQ = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aQ
		goto aW
	}
	bM = bJ
	aR = aQ
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dI != 0 {
		bM = bO
		aR = aR + bN
		goto aX
	}
	N = bO
e:
	aS = N - e
aY:
	if d != 0 {
		goto aZ
	}
	b1 = aS
	b2 = 0
a0:
	aW = *(*int32)(unsafe.Add(a, uint32(f+36)))
	af = *(*int32)(unsafe.Add(a, uint32(f+32)))
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dO&12288 != 4096 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	if dP&12288 != 4096 {
		goto h
	}
	b3 = 16
	dQ = *(*int32)(unsafe.Add(a, uint32(aW+b3)))
	dR = *(*int32)(unsafe.Add(a, uint32(af+b3)))
	if dQ != dR {
		goto h
	}
	b4 = 12
	dS = *(*int32)(unsafe.Add(a, uint32(aW+b4)))
	dT = *(*int32)(unsafe.Add(a, uint32(af+b4)))
	if dS == dT {
		b5 = 6
		goto a1
	}
h:
	b5 = 0
a1:
	c = bE
	ag = b5
	g = b1
	ah = b2
	aX = af
	goto G
aT:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto aU
aV:
	aS = 0
	goto aY
aZ:
	if d&3 == 0 {
		I = d
		goto f
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dJ == 0 {
		goto a2
	}
	ac = d + 1
	if ac&3 == 0 {
		I = ac
		goto f
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dK == 0 {
		O = ac
		goto g
	}
	ad = d + 2
	if ad&3 == 0 {
		I = ad
		goto f
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dL == 0 {
		O = ad
		goto g
	}
	bP = 3
	ae = d + bP
	if ae&bP == 0 {
		I = ae
		goto f
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dM == 0 {
		O = ae
		goto g
	}
	aT = d + 4
	if aT&3 != 0 {
		O = aT
		goto g
	}
	I = aT
f:
	bQ = I - 5
	bR = I - 4
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 4
	bT = bQ + bS
	aU = bR + bS
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = -2139062144
	if (16843008-bU|bU)&bV == bV {
		bQ = bT
		bR = aU
		goto a3
	}
	bW = bT
	aV = aU
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1
	bY = bW + bX
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dN != 0 {
		bW = bY
		aV = aV + bX
		goto a4
	}
	O = bY
g:
	bZ = O - d
a5:
	if F != 0 {
		goto a6
	}
	b0 = 115
a7:
	b1 = aS - bZ
	b2 = b0
	goto a0
a2:
	bZ = 0
	goto a5
a6:
	b0 = 114
	goto a7
H:
	if ag != 0 {
		cx = ag
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, _consts[50]))
	aY = base.B2i32(dV == 0)
	goto I
J:
	if aY != 0 {
		ai = c + 20
		goto K
	}
	aZ = f + 56
	dX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX + 1
	ar = aZ
	goto j
L:
	P = 0
	dZ = m.G1
	if dZ == 2 {
		goto a8
	}
	ak = ai
	b7 = P
	b8 = P
	b9 = P
a9:
	d8 = m.G1
	if d8 == 2 {
		goto ba
	}
	ca = P
bb:
	ef = m.G1
	if ef == 0 {
		goto bc
	}
	cg = P
	am = b7
	ch = b8
	an = b9
bd:
	ej = m.G1
	if ej == 0 {
		goto be
	}
	a2 = ch
bf:
	em = m.G1
	co = 0
	if base.B2i32(em == co)|base.B2i32(ca == co) != 0 {
		goto bg
	}
n:
	eo = m.G1
	if eo == 0 {
		goto bh
	}
o:
	ey = m.G1
	if ey == 1 {
		k = f
		l = e
		n = d
		o = F
		p = G
		q = ai
		r = g
		s = 0
		goto a
	}
	goto M
a8:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 16
	d3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = d4
	b7 = d7
	b8 = d5
	b9 = d6
	goto a9
bi:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	goto o
ba:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ca = ee
	goto bb
bc:
	eg = m.G0
	a0 = eg - 16
	m.G0 = a0
	cb = *(*int32)(unsafe.Add(a, _consts[47]))
	cc = *(*int32)(unsafe.Add(a, _consts[50]))
	if cc != 0 {
		al = cc
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cd
	ce = 0
	cf = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	if cf == ce {
		al = ce
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	al = eh
p:
	ei = *(*int32)(unsafe.Add(a, uint32(cb+44)))
	cg = base.B2i32(al != ei)
	am = a0
	ch = al
	an = cb
	goto bd
be:
	if cg == 0 {
		goto bj
	}
	ck = *(*int32)(unsafe.Add(a, _consts[50]))
	if ck != 0 {
		a1 = ck
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cl
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	if cn == cm {
		a1 = cm
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	a1 = el
q:
	a2 = a1
	goto bf
bj:
	ci = an + 48
	ek = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = ek + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	goto n
bg:
	m.StepsLeft = b - 1
	Fn8976(m, a2, an, ak)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bi
	}
	goto n
bh:
	m.G0 = am + 16
	goto o
N:
	ap = f + 56
	eA = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA + 1
	eB = *(*int32)(unsafe.Add(a, _consts[50]))
	if eB != 0 {
		ar = ap
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	eC = *(*int32)(unsafe.Add(a, uint32(aq+184)))
	eD = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	if eC == eD {
	}
	a3 = aq + 48
	eE = *(*int32)(unsafe.Add(a, uint32(a3)))
	cp = eE - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cp
	*(*int32)(unsafe.Add(a, uint32(c+20))) = cp
	eF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eF == 0 {
		goto bk
	}
bl:
	cq = ap
	goto O
bk:
	*(*int32)(unsafe.Add(a, uint32(aq+44))) = 0
	goto bl
P:
	a4 = 0
	eH = m.G1
	if eH == 2 {
		goto bm
	}
	a5 = 3125
	a6 = f
	a7 = 3124
	a8 = f
	cr = a4
	cs = a4
bn:
	eS = m.G1
	if eS == 2 {
		goto bo
	}
	ct = a4
bp:
	eZ = m.G1
	if eZ == 0 {
		goto bq
	}
	ba = cr
	bb = cs
br:
	e1 = m.G1
	cv = 0
	if base.B2i32(e1 == cv)|base.B2i32(ct == cv) != 0 {
		goto bs
	}
bt:
	e4 = m.G1
	if e4 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cw = 1
	fe = m.G1
	if fe == cw {
		k = f
		l = e
		n = d
		o = F
		p = G
		q = ar
		r = g
		s = cw
		goto a
	}
	goto Q
bm:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 24
	eL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(J)+20))
	a5 = eM
	a6 = eN
	a7 = eO
	a8 = eP
	cr = eR
	cs = eQ
	goto bn
bv:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ba
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	goto r
bo:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	ct = eY
	goto bp
bq:
	e0 = m.G0
	a9 = e0 - 16
	m.G0 = a9
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cu
	ba = cu
	bb = a9
	goto br
bs:
	m.StepsLeft = b - 1
	e2 = Fn4043(m, ba, a5, a6, a7, a8)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bv
	}
	goto bt
bu:
	m.G0 = bb + 16
	goto r
S:
	cy = *(*int32)(unsafe.Add(a, uint32(f+48)))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	as = c + 20
	u = cy
	goto T
U:
	m.StepsLeft = b - 1
	fh = Fn5618(m, as)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		k = f
		l = e
		n = d
		o = as
		p = G
		q = u
		r = g
		s = 2
		goto a
	}
	at = fh
	goto V
W:
	if at != 0 {
		B = at
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f+52)))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	au = fl
	h = fk
	goto X
Y:
	if au != 0 {
		aB = f
		C = au
		goto k
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fn = base.B2i32(cA == 47)
	if cA == 47 {
		aB = f
		C = fn
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = fo
	goto Z
aa:
	cB = fp
	goto ab
ac:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(i == 3) != 0 {
		goto bw
	}
	cM = Q
bx:
	ax = cM
	goto ad
bw:
	bc = 0
	fr = m.G1
	if fr == 2 {
		goto by
	}
	z = f
	cC = bc
	cD = bc
bz:
	fz = m.G1
	if fz == 2 {
		goto bA
	}
	be = bc
bB:
	fG = m.G1
	if fG == 0 {
		goto bC
	}
	bf = cC
	R = cD
bD:
	fL = m.G1
	if fL == 0 {
		goto bE
	}
	bg = bf
bF:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
	av = bg
bH:
	fQ = m.G1
	cG = 0
	if base.B2i32(fQ == cG)|base.B2i32(be == cG) != 0 {
		goto bI
	}
bJ:
	fS = m.G1
	if fS == 0 {
		goto bK
	}
	cH = av
bL:
	bi = cH
s:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(be == 1) != 0 {
		goto bM
	}
t:
	fY = m.G1
	if fY == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	f9 = m.G1
	if f9 == 1 {
		k = f
		l = e
		n = d
		o = Q
		p = h
		q = u
		r = g
		s = 3
		goto a
	}
	cM = cL
	goto bx
by:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bd)))
	fx = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	z = fw
	cC = fx
	cD = fy
	goto bz
v:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cK
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = z
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = R
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	cL = 0
	goto u
bA:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	be = fF
	goto bB
bC:
	fH = m.G0
	cE = 16
	cF = fH - cE
	m.G0 = cF
	fI = *(*int32)(unsafe.Add(a, uint32(z+cE)))
	fJ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	m.StepsLeft = b - 1
	fK = Fn2956(m, fI, fJ)
	a = m.M
	b = m.StepsLeft
	bf = base.B2i32(fK&-3 == 0)
	R = cF
	goto bD
bE:
	if bf == 0 {
		goto bO
	}
bP:
	fN = *(*int32)(unsafe.Add(a, _consts[50]))
	bg = base.B2i32(fN == 0)
	goto bF
bO:
	fM = *(*int32)(unsafe.Add(a, uint32(z+20)))
	if fM == 0 {
		goto t
	}
	goto bP
bG:
	if bg != 0 {
		av = R + 12
		goto bH
	}
	bh = z + 56
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = fP + 1
	bi = bh
	goto s
bI:
	m.StepsLeft = b - 1
	Fn8975(m, av)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cJ = av
		cK = 0
		goto v
	}
	goto bJ
bK:
	aw = z + 56
	fT = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fT + 1
	fU = *(*int32)(unsafe.Add(a, _consts[50]))
	if fU != 0 {
		bi = aw
		goto s
	}
	m.StepsLeft = b - 1
	Fn8978(m, R+12)
	a = m.M
	b = m.StepsLeft
	cH = aw
	goto bL
bM:
	m.StepsLeft = b - 1
	fW = Fn4044(m, 3123, z, 3124, z)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fX = m.G1
	if fX == cI {
		cJ = bi
		cK = cI
		goto v
	}
	goto t
bN:
	fZ = *(*int32)(unsafe.Add(a, uint32(z+24)))
	m.G0 = R + 16
	cL = fZ
	goto u
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	goto af
ag:
	cN = 0
	gc = m.G1
	if gc == 2 {
		goto bQ
	}
	bk = h
	bl = 3126
	az = c
	cO = cN
bR:
	gl = m.G1
	if gl == 2 {
		goto bS
	}
	cP = cN
bT:
	gt = m.G1
	if gt == 0 {
		goto bU
	}
	bm = bl
	bn = cO
bV:
	gv = m.G1
	cQ = 0
	if base.B2i32(gv == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bW
	}
	cR = az
bX:
	gy = m.G1
	if gy == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gI = m.G1
	if gI == 1 {
		k = f
		l = e
		n = d
		o = ax
		p = h
		q = u
		r = g
		s = 4
		goto a
	}
	cT = cS
	goto ah
bQ:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ay)))
	gi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bk = gh
	bl = gi
	az = gj
	cO = gk
	goto bR
bZ:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bo
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bk
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bn
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	cS = 0
	goto w
bS:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cP = gs
	goto bT
bU:
	gu = m.G0
	S = gu - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bl
	bm = S + 8
	bn = S
	goto bV
bW:
	bo = 0
	m.StepsLeft = b - 1
	gw = Fn7369(m, bk, 4075, bo, bm, bo)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bZ
	}
	cR = gw
	goto bX
bY:
	m.G0 = bn + 16
	cS = cR
	goto w
ai:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gK = base.B2i32(t == 0)
	if t == 0 {
		bp = gK
		goto x
	}
	cU = base.B2i32(T == 0)
	if T == 0 {
		bp = cU
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	D = d
	Y = cU
	goto c
x:
	if T != 0 {
		D = d
		Y = bp
		goto c
	}
	cV = T
	cW = bp
	goto aj
ak:
	m.StepsLeft = b - 1
	gM = Fn7356(m, h, e, c)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		k = aB
		l = e
		n = d
		o = C
		p = h
		q = u
		r = g
		s = 5
		goto a
	}
	bq = gM
	goto al
am:
	if bq != 0 {
		goto b0
	}
	if d == 0 {
		goto y
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gQ == 0 {
		goto y
	}
	B = 0
	goto b
b0:
	if t == 0 {
		D = d
		Y = C
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = gP
	D = d
	Y = C
	goto c
y:
	aC = g + 3
	goto an
ao:
	cX = 0
	gS = m.G1
	if gS == 2 {
		goto b1
	}
	aD = aC
	cZ = cX
b2:
	gZ = m.G1
	if gZ == 2 {
		goto b3
	}
	c0 = cX
b4:
	g6 = m.G1
	if g6 == 0 {
		goto b5
	}
	br = cZ
b6:
	g8 = m.G1
	c1 = 0
	if base.B2i32(g8 == c1)|base.B2i32(c0 == c1) != 0 {
		goto b7
	}
	c2 = aD
b8:
	hb = m.G1
	if hb == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hl = m.G1
	if hl == 1 {
		k = aC
		l = e
		n = d
		o = C
		p = h
		q = u
		r = g
		s = 6
		goto a
	}
	j = c4
	goto ap
b1:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 8
	gW = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(cY)))
	gY = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aD = gX
	cZ = gY
	goto b2
ca:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = bs
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aD
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = br
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 8
	c4 = 0
	goto z
b3:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	c0 = g5
	goto b4
b5:
	g7 = *(*int32)(unsafe.Add(a, _consts[51]))
	br = g7
	goto b6
b7:
	bs = 0
	m.StepsLeft = b - 1
	g9 = Fn7417(m, bs, bs, aD, br)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto ca
	}
	c2 = g9
	goto b8
b9:
	c4 = c2
	goto z
aq:
	c5 = j + 16
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hn&32 != 0 {
		goto cb
	}
	aE = c5
cc:
	hp = base.B2i32(g == 0)
	if g == 0 {
		bt = hp
		goto A
	}
	c6 = base.B2i32(g == 0)
	if g == 0 {
		bt = c6
		goto A
	}
	base.MemoryCopy(m, aE, e, g)
	bt = c6
A:
	c7 = aE + g
	*(*int32)(unsafe.Add(a, uint32(c7))) = 6451758
	v = aE
	w = c7
	U = bt
	goto ar
cb:
	ho = *(*int32)(unsafe.Add(a, uint32(c5)))
	aE = ho
	goto cc
as:
	m.StepsLeft = b - 1
	hr = Fn7356(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		k = v
		l = w
		n = j
		o = U
		p = h
		q = u
		r = g
		s = 7
		goto a
	}
	A = hr
	goto at
au:
	if A != 0 {
		bu = v
		aJ = U
		aK = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7303982
	goto av
aw:
	m.StepsLeft = b - 1
	hv = Fn7356(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		k = v
		l = w
		n = j
		o = U
		p = h
		q = u
		r = A
		s = 8
		goto a
	}
	V = hv
	goto ax
ay:
	if V != 0 {
		bu = v
		aJ = V
		aK = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7303982
	goto az
aA:
	m.StepsLeft = b - 1
	hz = Fn7356(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		k = v
		l = w
		n = j
		o = V
		p = h
		q = u
		r = A
		s = 9
		goto a
	}
	aF = hz
	goto aB
aC:
	if aF != 0 {
		aG = v
		aH = aF
		aI = A
		goto l
	}
	hC = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(hC)
	c8 = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(c8)
	L = 0
	W = c8
	goto aD
aE:
	m.StepsLeft = b - 1
	hE = Fn7356(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		k = v
		l = w
		n = j
		o = L
		p = h
		q = u
		r = W
		s = 10
		goto a
	}
	X = hE
	goto aF
aG:
	c9 = hG
	goto aH
aI:
	m.StepsLeft = b - 1
	hI = Fn7418(m, j, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = X
		l = w
		n = j
		o = L
		p = h
		q = u
		r = W
		s = 11
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	hM = Fn7418(m, j, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		k = aG
		l = w
		n = j
		o = aH
		p = h
		q = u
		r = aI
		s = 12
		goto a
	}
	goto aL
aM:
	da = 115
	if t == 0 {
		B = da
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hP
	B = da
	goto b
aN:
	m.StepsLeft = b - 1
	hR = Fn7418(m, j, 0)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		k = bu
		l = w
		n = j
		o = aJ
		p = h
		q = u
		r = aK
		s = 13
		goto a
	}
	goto aO
aP:
	if t != 0 {
		goto cd
	}
ce:
	if aK != 0 {
		goto cf
	}
	db = 115
cg:
	B = db
	goto b
cd:
	hU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hU
	goto ce
cf:
	db = 114
	goto cg
aQ:
	if D == 0 {
		goto ch
	}
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aL == 0 {
		aN = bv
		aO = aL
		goto i
	}
	if bv != aL {
		aN = bv
		aO = aL
		goto i
	}
	bw = D + 1
	bx = 16907766
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if aM == 0 {
		aN = by
		aO = aM
		goto i
	}
	dc = 1
	if by == aM {
		bw = bw + dc
		bx = bx + dc
		goto ci
	}
	aN = by
	aO = aM
i:
	if aO-aN != 0 {
		goto cj
	}
	dd = 114
ck:
	de = dd
	goto aR
ch:
	B = 117
	goto b
cj:
	dd = 115
	goto ck
aS:
	m.G0 = c - -64
	m.StepsLeft = b
	return B
}
func Fn6166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eq, er, es, et, eu, y, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, J, K, P, ad, cj, ae, ck, af, ag, ah, aZ, ai int32
	var aj, eI, eJ, eK, eL, eM, eN, eO, h, eP, eQ, cl, ak, z, eR, eS int32
	var eT, al, e, eU, cm, eV, eW, a0, eX, cn, i, d, a1, L, a2, co int32
	var Q, R, G, eY, a3, eZ, cp, am, g, c, f, e0, e1, a4, e2, e3 int32
	var an, S, T, e4, e5, cq, e6, a5, e7, ao, e8, e9, cr, fa, cs, fb int32
	var ct, A, v, w, x, fc, fd, a6, fe, ff, fg, fh, fi, a7, fj, fk int32
	var fl, N, cu, cv, fm, fn, fo, fp, fq, fr, fs, a8, ft, fu, fv, ap int32
	var a9, fw, cw, fx, fy, U, fz, fA, fB, cx, cy, fC, fD, cz, fE, cA int32
	var cB, fF, cC, cD, fG, fH, fI, fJ, fK, fL, ba, fM, fN, fO, cE, fP int32
	var bb, fQ, bc, fR, fS, fT, fU, fV, fW, cF, fX, aq, fY, fZ, f0, f1 int32
	var f2, f3, f4, cG, f5, f6, cH, bd, f7, cI, f8, f9, cJ, ga, gb, gc int32
	var gd, ge, gf, gg, cK, gh, gi, gj, cL, gk, be, gl, bf, gm, ar, gn int32
	var gp, gq, gr, gs, as, gt, gu, gv, gw, H, cM, cN, cO, gx, gy, gz int32
	var gA, gB, gC, gD, bg, gE, gF, gG, gH, at, bh, bi, gI, cP, gJ, gK int32
	var V, gL, gM, gN, cQ, cR, gO, gP, cS, gQ, cT, cU, gR, cV, cW, gS int32
	var gT, gU, gV, gW, gX, au, gY, gZ, g0, cX, g1, bj, g2, bk, g3, g4 int32
	var g5, bl, g6, bm, g7, bn, g8, g9, ha, hb, hc, bo, hd, he, hf, bp int32
	var cY, cZ, hg, hh, hi, hj, hk, hl, hm, c0, hn, bq, ho, hp, hq, av int32
	var br, bs, hr, c1, hs, ht, aw, hu, hv, hw, hx, hy, hz, hA, hB, bt int32
	var hC, hD, hE, bu, hF, bv, hG, bw, hH, ax, hI, hJ, hK, hL, hM, ay int32
	var hN, hO, hP, hQ, W, c2, c3, c4, hR, hS, hT, hU, hV, hW, hX, bx int32
	var hY, by, hZ, h0, h1, az, bz, bA, h2, c5, h3, h4, bB, h5, h6, aA int32
	var h7, c6, h8, c7, h9, c8, ia, c9, da, db, ib, ic, id, ie, ig, ih int32
	var aB, ii, ij, ik, dc, il, bC, im, bD, in, io, ip, iq, ir, is, it int32
	var iu, bE, iv, iw, ix, iy, iz, iA, iB, dd, iC, bF, de, aC, iD, df int32
	var iE, iF, dg, iG, iH, iI, iJ, iK, iL, dh, iM, iN, iO, iP, iQ, bG int32
	var iR, bH, iS, bI, iT, iU, iV, iW, iX, iY, iZ, i0, bJ, i1, i2, i3 int32
	var i4, i5, i6, i7, di, i8, i9, aD, ja, dj, jb, jc, dk, jd, je, jf int32
	var jg, jh, ji, dl, jj, jk, jl, jm, jn, dm, jo, bK, jp, bL, jq, bM int32
	var jr, js, jt, ju, jv, bN, jw, jx, jy, bO, dn, do, jz, jA, jB, jC int32
	var jD, jE, jF, bP, jG, bQ, jH, jI, jJ, aE, aF, bR, jK, dp, jL, jM int32
	var X, jN, jO, jP, dq, dr, jQ, jR, ds, jS, jT, dt, du, jU, jV, jW int32
	var jX, jY, jZ, bS, j0, j1, j2, dv, j3, bT, j4, I, j5, bU, j6, j7 int32
	var j8, j9, ka, dw, kb, kc, dx, dy, kd, ke, kf, kg, kh, ki, kj, dz int32
	var kk, kl, dA, km, dB, aG, Y, kn, ko, dC, kp, kq, kr, ks, kt, ku int32
	var kv, kw, kx, dD, ky, kz, kA, dE, kB, aH, kC, kD, kE, kF, bV, bW int32
	var kG, bX, kH, kI, kJ, kK, kL, bY, kM, kN, kO, bZ, dF, dG, kP, kQ int32
	var kR, kS, kT, kU, kV, b0, kW, b1, kX, kY, kZ, aI, aJ, b2, k0, dH int32
	var k1, k2, Z, k3, k4, k5, dI, dJ, k6, k7, dK, k8, k9, dL, dM, la int32
	var lb, lc, ld, le, lf, b3, lg, lh, li, dN, lj, dO, F, D, lk, ll int32
	var aK, lm, b4, ln, lo, lp, lq, lr, aa, ls, lt, lu, lv, lw, aL, aM int32
	var aN, ab, dP, lx, ly, lz, lA, lB, lC, lD, b5, lE, lF, dQ, lG, lH int32
	var O, dR, lI, lJ, dS, dT, lK, lL, b6, lM, lN, lO, b7, b8, b9, lP int32
	var ca, lQ, lR, lS, dU, dV, dW, dX, dY, lT, lU, lV, lW, lX, lY, ac int32
	var lZ, l3, l4, l5, cb, dZ, d0, cc, cd, ce, l6, l7, l8, aO, aP, l9 int32
	var ma, mb, d1, aQ, aR, aS, aT, aU, aV, aW, mc, d2, cf, d3, d4, d5 int32
	var d6, d7, d8, d9, md, cg, ch, me, mf, ea, aX, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, mg, mh, aY, mi, mj, mk, B, ml, ek, el, mm, mn int32
	var j, k, l, n, o, p, q, r, s, t, u, mo, mp, mq, mr, ms int32
	var mt, C, mu, mv, mw int32
	var mx, em, en, eo, ci float64
	var ep, my, mz int64
	_, _, _ = jR, k7, lQ
	E = 0
	eq = m.G1
	if eq == 2 {
		goto v
	}
	J = l0
	K = l1
	P = l2
	ad = E
	cj = E
	ae = E
	ck = E
	af = E
	ag = E
	ah = E
	aZ = E
	ai = E
	aj = E
w:
	eI = m.G1
	if eI == 2 {
		goto x
	}
	h = E
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	ak = cj
	z = ck
A:
	eR = m.G1
	if eR == 0 {
		goto B
	}
	al = ak
	e = aZ
C:
	eU = m.G1
	cm = 0
	if base.B2i32(eU == cm)|base.B2i32(h == cm) != 0 {
		goto D
	}
	a0 = al
E:
	eX = m.G1
	if eX == 0 {
		goto F
	}
	cn = a0
	i = ai
G:
	d = J
	a1 = ad
	L = cn
	a2 = ae
	co = af
	Q = ag
	R = ah
	G = aj
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = m.G1
	if eY == 0 {
		goto I
	}
	am = a1
	g = L
	c = a2
	f = co
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	an = am
	S = Q
	T = R
L:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	a5 = an
N:
	e7 = m.G1
	if e7 != 0 {
		goto O
	}
	ao = base.B2i32(a5 == 0)
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	A = ao
	v = S
	w = T
	x = G
R:
	fc = m.G1
	if fc == 0 {
		goto S
	}
T:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	bb = A
V:
	fQ = m.G1
	if fQ == 0 {
		F = d
		D = bb
		goto b
	}
	bc = bb
W:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	be = bc
Y:
	gl = m.G1
	if gl == 0 {
		F = d
		D = be
		goto b
	}
	bf = be
Z:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	bj = bf
ab:
	g2 = m.G1
	if g2 == 0 {
		F = d
		D = bj
		goto b
	}
	bk = bj
ac:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	bl = bk
ae:
	g6 = m.G1
	if g6 == 0 {
		F = d
		D = bl
		goto b
	}
	bm = bl
af:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
	bv = bm
ah:
	hG = m.G1
	if hG == 0 {
		F = d
		D = bv
		goto b
	}
	bw = bv
ai:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(h == 7) != 0 {
		goto aj
	}
	bC = bw
ak:
	im = m.G1
	if im == 0 {
		F = d
		D = bC
		goto b
	}
	bD = bC
al:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(h == 8) != 0 {
		goto am
	}
	bH = bD
an:
	iS = m.G1
	if iS == 0 {
		F = d
		D = bH
		goto b
	}
	bI = bH
ao:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(h == 9) != 0 {
		goto ap
	}
	bK = bI
aq:
	jp = m.G1
	if jp == 0 {
		F = d
		D = bK
		goto b
	}
	bL = bK
ar:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 10) != 0 {
		goto as
	}
	bT = bL
at:
	j4 = m.G1
	if j4 == 0 {
		F = d
		D = bT
		goto b
	}
	I = bT
au:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(h == 11) != 0 {
		goto av
	}
	aH = d
aw:
	kC = m.G1
	if kC == 0 {
		goto ax
	}
ay:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(h == 12) != 0 {
		goto az
	}
aA:
	kF = m.G1
	if kF == 0 {
		goto aB
	}
	bV = aH
	bW = I
aC:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(h == 13) != 0 {
		goto aD
	}
	dO = bW
aE:
	F = bV
	D = dO
b:
	lk = m.G1
	if lk == 0 {
		goto aF
	}
	aK = c
aG:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(h == 14) != 0 {
		goto aH
	}
aI:
	cb = F
	dZ = D
	d0 = aK
	cc = v
	cd = w
	ce = x
aJ:
	l6 = m.G1
	if l6 == 0 {
		goto aK
	}
	aO = dZ
	aP = d0
aL:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(h == 15) != 0 {
		goto aM
	}
	d1 = f
aN:
	aQ = cb
	aR = aO
	aS = aP
	aT = d1
	aU = cc
	aV = cd
	aW = ce
e:
	mc = m.G1
	if g != 0 {
		goto aO
	}
	d2 = 1
aP:
	if d2 == 0 {
		d = aQ
		a1 = aR
		L = g
		a2 = aS
		co = aT
		Q = aU
		R = aV
		G = aW
		goto H
	}
	cf = aQ
	d3 = aR
	d4 = g
	d5 = aS
	d6 = aT
	d7 = aU
	d8 = aV
	d9 = aW
aQ:
	md = m.G1
	if md == 0 {
		goto aR
	}
	ea = d4
aS:
	aX = cf
	eb = d3
	ec = ea
	ed = d5
	ee = d6
	ef = d7
	eg = d8
	eh = e
	ei = i
	ej = d9
aT:
	mg = m.G1
	if mg == 0 {
		goto aU
	}
	aY = ec
aV:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(h == 16) != 0 {
		goto aW
	}
	B = aY
aX:
	ml = m.G1
	if ml == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 52
	eu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	J = ev
	K = eH
	P = ew
	ad = ey
	cj = ex
	ae = ez
	ck = eA
	af = eB
	ag = eC
	ah = eD
	aZ = eE
	ai = eF
	aj = eG
	goto w
a:
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = u
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 4
	mt = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = t
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 52
	m.StepsLeft = b
	return 0
x:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	h = eO
	goto y
z:
	eQ = m.G0
	cl = eQ - 32
	m.G0 = cl
	ak = base.B2i32(K == 0)
	z = cl
	goto A
B:
	if ak != 0 {
		aX = J
		eb = ad
		ec = ak
		ed = ae
		ee = af
		ef = ag
		eg = ah
		eh = aZ
		ei = ai
		ej = aj
		goto aT
	}
	eS = *(*int32)(unsafe.Add(a, uint32(K+28)))
	eT = base.I32_div_s(eS, int32(2))
	al = eT
	e = J + 212
	goto C
D:
	m.StepsLeft = b - 1
	eV = Fn7342(m, 18064572, al)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		j = J
		k = ad
		l = al
		n = ae
		o = af
		p = ag
		q = ah
		r = e
		s = ai
		t = aj
		u = 0
		goto a
	}
	a0 = eV
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	cn = K
	i = J + 148
	goto G
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(L+32)))
	if a3 == 0 {
		cf = d
		d3 = a1
		d4 = a3
		d5 = a2
		d6 = L
		d7 = Q
		d8 = R
		d9 = G
		goto aQ
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3+32)))
	cp = *(*int32)(unsafe.Add(a, uint32(L+24)))
	am = base.B2i32(cp == 0)
	g = eZ
	c = cp
	f = L
	goto J
K:
	if am != 0 {
		aQ = d
		aR = am
		aS = c
		aT = f
		aU = Q
		aV = R
		aW = G
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(e1)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a4 = 1
		goto aZ
	default:
	}
	a4 = 0
aZ:
	e2 = base.B2i32(a4 == 0)
	if a4 == 0 {
		aQ = d
		aR = e2
		aS = c
		aT = f
		aU = Q
		aV = R
		aW = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	an = e3
	S = z + 28
	T = z + 24
	goto L
M:
	m.StepsLeft = b - 1
	e5 = Fn7365(m, an, S, T)
	a = m.M
	b = m.StepsLeft
	cq = 1
	e6 = m.G1
	if e6 == cq {
		j = d
		k = an
		l = g
		n = c
		o = f
		p = S
		q = T
		r = e
		s = i
		t = G
		u = cq
		goto a
	}
	a5 = e5
	goto N
O:
	ao = a5
	goto P
Q:
	if ao != 0 {
		cb = d
		dZ = ao
		d0 = c
		cc = S
		cd = T
		ce = G
		goto aJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = int32(uint32(e9)>>8) & 127
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if cs != 0 {
		goto a0
	}
	ct = -1
a1:
	A = cr
	v = ct
	w = fa
	x = cr - 59
	goto R
a0:
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fb >> 15
	goto a1
S:
	switch x {
	case 0:
	case 1:
		bc = A
		goto W
	case 2:
		bf = A
		goto Z
	case 3:
		bk = A
		goto ac
	case 4:
		bV = d
		bW = A
		goto aC
	default:
		I = A
		goto au
	case 9:
		bw = A
		goto ai
	case 42:
		bm = A
		goto af
	case 50:
		bD = A
		goto al
	case 51:
		bL = A
		goto ar
	case 52:
		bI = A
		goto ao
	}
	goto T
U:
	a6 = 0
	fe = m.G1
	if fe == 2 {
		goto a2
	}
	N = c
	cu = a6
	cv = a6
a3:
	fm = m.G1
	if fm == 2 {
		goto a4
	}
	a8 = a6
a5:
	ft = m.G1
	if ft == 0 {
		goto a6
	}
	ap = cu
	a9 = cv
a7:
	fw = m.G1
	cw = 0
	if base.B2i32(fw == cw)|base.B2i32(a8 == cw) != 0 {
		goto a8
	}
	U = ap
a9:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto ba
	}
	fB = *(*int32)(unsafe.Add(a, uint32(N+28)))
	cx = base.B2i32(fB == 0)
bb:
	if cx != 0 {
		goto bc
	}
	cy = 1
bd:
	if cy != 0 {
		goto be
	}
	cB = U
bf:
	fF = m.G1
	if fF == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fP = m.G1
	if fP == 1 {
		j = d
		k = A
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 2
		goto a
	}
	bb = cE
	goto V
a2:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)))
	fk = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	N = fj
	cu = fl
	cv = fk
	goto a3
g:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cD
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	cE = 0
	goto f
a4:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	a8 = fs
	goto a5
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(N+32)))
	fv = *(*int32)(unsafe.Add(a, uint32(N+24)))
	ap = fv
	a9 = fu
	goto a7
a8:
	m.StepsLeft = b - 1
	fx = Fn3175(m, ap, a9)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		cC = ap
		cD = 0
		goto g
	}
	U = fx
	goto a9
ba:
	cx = N
	goto bb
bc:
	cy = fz
	goto bd
be:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(a8 == 1) != 0 {
		goto bh
	}
	cA = U
bi:
	cB = cA
	goto bf
bh:
	m.StepsLeft = b - 1
	fD = Fn7141(m, U)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fE = m.G1
	if fE == cz {
		cC = U
		cD = cz
		goto g
	}
	cA = fD
	goto bi
bg:
	cE = cB
	goto f
X:
	fS = m.G1
	if fS == 2 {
		goto bj
	}
	aq = c
	em = float64(0)
bk:
	fY = m.G1
	if fY == 2 {
		goto bl
	}
	cG = 0
bm:
	f5 = m.G1
	if f5 == 0 {
		goto bn
	}
	bd = aq
	ci = em
bo:
	f7 = m.G1
	cI = 0
	if base.B2i32(f7 == cI)|base.B2i32(cG == cI) != 0 {
		goto bp
	}
	cJ = bd
bq:
	ga = m.G1
	if ga == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gk = m.G1
	if gk == 1 {
		j = d
		k = bc
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 3
		goto a
	}
	be = cL
	goto Y
bj:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cF)))
	mx = *(*float64)(unsafe.Add(a, uint32(cF)+4))
	aq = fX
	em = mx
	goto bk
bs:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bd
	*(*float64)(unsafe.Add(a, uint32(cK)+4)) = ci
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	cL = 0
	goto h
bl:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cG = f4
	goto bm
bn:
	f6 = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	m.StepsLeft = b - 1
	en = Fn8304(m, f6, 0)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if cH != 0 {
		goto bt
	}
	eo = en
bu:
	bd = cH
	ci = eo
	goto bo
bt:
	eo = base.F64_neg(en)
	goto bu
bp:
	m.StepsLeft = b - 1
	f8 = Fn5779(m, ci)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bs
	}
	cJ = f8
	goto bq
br:
	cL = cJ
	goto h
aa:
	ar = 0
	gn = m.G1
	if gn == 2 {
		goto bv
	}
	H = c
	cM = ar
	cN = ar
	cO = ar
bw:
	gx = m.G1
	if gx == 2 {
		goto bx
	}
	bg = ar
by:
	gE = m.G1
	if gE == 0 {
		goto bz
	}
	at = cM
	bh = cN
	bi = cO
bA:
	gI = m.G1
	cP = 0
	if base.B2i32(gI == cP)|base.B2i32(bg == cP) != 0 {
		goto bB
	}
	V = at
bC:
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto bD
	}
	gN = *(*int32)(unsafe.Add(a, uint32(H+28)))
	cQ = base.B2i32(gN == 0)
bE:
	if cQ != 0 {
		goto bF
	}
	cR = 1
bG:
	if cR != 0 {
		goto bH
	}
	cU = V
bI:
	gR = m.G1
	if gR == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g1 = m.G1
	if g1 == 1 {
		j = d
		k = bf
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 4
		goto a
	}
	bj = cX
	goto ab
bv:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 16
	gs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(as)))
	gu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	H = gt
	cM = gw
	cN = gu
	cO = gv
	goto bw
j:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = cW
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bi
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	cX = 0
	goto i
bx:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bg = gD
	goto by
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(H+32)))
	gG = *(*int32)(unsafe.Add(a, uint32(H+36)))
	gH = *(*int32)(unsafe.Add(a, uint32(H+24)))
	at = gH
	bh = gF
	bi = gG
	goto bA
bB:
	m.StepsLeft = b - 1
	gJ = Fn7144(m, at, bh, bi)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		cV = at
		cW = 0
		goto j
	}
	V = gJ
	goto bC
bD:
	cQ = H
	goto bE
bF:
	cR = gL
	goto bG
bH:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bg == 1) != 0 {
		goto bK
	}
	cT = V
bL:
	cU = cT
	goto bI
bK:
	m.StepsLeft = b - 1
	gP = Fn7141(m, V)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gQ = m.G1
	if gQ == cS {
		cV = V
		cW = cS
		goto j
	}
	cT = gP
	goto bL
bJ:
	cX = cU
	goto i
ad:
	m.StepsLeft = b - 1
	g4 = Fn7145(m, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		j = d
		k = bk
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 5
		goto a
	}
	bl = g4
	goto ae
ag:
	bn = 0
	g8 = m.G1
	if g8 == 2 {
		goto bM
	}
	bp = c
	cY = bn
	cZ = bn
bN:
	hg = m.G1
	if hg == 2 {
		goto bO
	}
	c0 = bn
bP:
	hn = m.G1
	if hn == 0 {
		goto bQ
	}
	av = bp
	br = cY
	bs = cZ
bR:
	hr = m.G1
	c1 = 0
	if base.B2i32(hr == c1)|base.B2i32(c0 == c1) != 0 {
		goto bS
	}
	aw = av
bT:
	hu = m.G1
	if hu == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hF = m.G1
	if hF == 1 {
		j = d
		k = bm
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 6
		goto a
	}
	bv = bu
	goto ah
bM:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 12
	hc = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bo)))
	he = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = hd
	cY = hf
	cZ = he
	goto bN
bV:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = av
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	bu = 0
	goto c
bO:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	c0 = hm
	goto bP
bQ:
	bq = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	ho = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	hp = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	hq = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	av = hq
	br = hp
	bs = ho
	goto bR
bS:
	m.StepsLeft = b - 1
	hs = Fn7827(m, bs, br, av)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto bV
	}
	aw = hs
	goto bT
bU:
	if aw&1 == 0 {
		m.StepsLeft = b - 1
		hv = Fn7835(m, aw)
		a = m.M
		b = m.StepsLeft
		bu = hv
		goto c
	}
	bu = aw<<8 | 14
	goto c
aj:
	ax = 0
	hI = m.G1
	if hI == 2 {
		goto bW
	}
	W = c
	c2 = ax
	c3 = ax
	c4 = ax
bX:
	hR = m.G1
	if hR == 2 {
		goto bY
	}
	bx = ax
bZ:
	hY = m.G1
	if hY == 0 {
		goto b0
	}
	az = c2
	bz = c3
	bA = c4
b1:
	h2 = m.G1
	c5 = 0
	if base.B2i32(h2 == c5)|base.B2i32(bx == c5) != 0 {
		goto b2
	}
	bB = az
b3:
	h5 = m.G1
	if h5 == 0 {
		goto b4
	}
	aA = W
b5:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(bx == 1) != 0 {
		goto b6
	}
	c8 = aA
b7:
	ia = m.G1
	if ia == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	il = m.G1
	if il == 1 {
		j = d
		k = bw
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 7
		goto a
	}
	bC = dc
	goto ak
bW:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 16
	hM = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(ay)))
	hO = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	W = hN
	c2 = hQ
	c3 = hO
	c4 = hP
	goto bX
l:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = db
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bA
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 16
	dc = 0
	goto k
bY:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bx = hX
	goto bZ
b0:
	by = *(*int32)(unsafe.Add(a, uint32(W+24)))
	hZ = *(*int32)(unsafe.Add(a, uint32(by+12)))
	h0 = *(*int32)(unsafe.Add(a, uint32(by+8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(by+4)))
	az = h1
	bz = hZ
	bA = h0
	goto b1
b2:
	m.StepsLeft = b - 1
	h3 = Fn7436(m, bz, bA, az)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		c9 = W
		da = az
		db = 0
		goto l
	}
	bB = h3
	goto b3
b4:
	h6 = *(*int32)(unsafe.Add(a, uint32(W+28)))
	aA = h6
	goto b5
b6:
	c6 = 0
	m.StepsLeft = b - 1
	h8 = Fn6865(m, bB, aA, c6, c6)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	h9 = m.G1
	if h9 == c7 {
		c9 = aA
		da = bB
		db = c7
		goto l
	}
	c8 = h8
	goto b7
b8:
	dc = c8
	goto k
am:
	io = m.G1
	if io == 2 {
		goto b9
	}
	bE = c
ca:
	iv = m.G1
	if iv == 2 {
		goto cb
	}
	dd = 0
cc:
	iC = m.G1
	if iC == 0 {
		goto cd
	}
	aC = bE
ce:
	iD = m.G1
	df = 0
	if base.B2i32(iD == df)|base.B2i32(dd == df) != 0 {
		goto cf
	}
	dg = aC
cg:
	iG = m.G1
	if iG == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iR = m.G1
	if iR == 1 {
		j = d
		k = bD
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 8
		goto a
	}
	bH = bG
	goto an
b9:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bE = iu
	goto ca
ci:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + dh
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = aC
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + dh
	bG = 0
	goto d
cb:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	dd = iB
	goto cc
cd:
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if !(0 <= bF+1073741824) {
		aC = bF
		goto ce
	}
	de = 1
	bG = bF<<(uint(de)%32) | de
	goto d
cf:
	m.StepsLeft = b - 1
	iE = Fn3164(m, aC)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto ci
	}
	dg = iE
	goto cg
ch:
	bG = dg
	goto d
ap:
	iU = m.G1
	if iU == 2 {
		goto cj
	}
	bJ = c
ck:
	i1 = m.G1
	if i1 == 2 {
		goto cl
	}
	di = 0
cm:
	i8 = m.G1
	if i8 == 0 {
		goto cn
	}
	aD = bJ
co:
	ja = m.G1
	dj = 0
	if base.B2i32(ja == dj)|base.B2i32(di == dj) != 0 {
		goto cp
	}
	dk = aD
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jo = m.G1
	if jo == 1 {
		j = d
		k = bI
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 9
		goto a
	}
	bK = dm
	goto aq
cj:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	bJ = i0
	goto ck
cs:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dl = 4
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + dl
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = aD
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + dl
	dm = 0
	goto m
cl:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	di = i7
	goto cm
cn:
	i9 = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	aD = i9
	goto co
cp:
	m.StepsLeft = b - 1
	jb = Fn3457(m, aD)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cs
	}
	dk = jb
	goto cq
cr:
	dm = dk
	goto m
as:
	bM = 0
	jr = m.G1
	if jr == 2 {
		goto ct
	}
	bO = c
	dn = bM
	do = bM
cu:
	jz = m.G1
	if jz == 2 {
		goto cv
	}
	bP = bM
cw:
	jG = m.G1
	if jG == 0 {
		goto cx
	}
	aE = bO
	aF = dn
	bR = do
cy:
	jK = m.G1
	dp = 0
	if base.B2i32(jK == dp)|base.B2i32(bP == dp) != 0 {
		goto cz
	}
	X = aE
cA:
	jN = m.G1
	jO = m.G1
	if jO != 0 {
		goto cB
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	dq = jP & 48
cC:
	if dq != 0 {
		goto cD
	}
	dr = 1
cE:
	if dr != 0 {
		goto cF
	}
cG:
	jT = m.G1
	if jT == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j3 = m.G1
	if j3 == 1 {
		j = d
		k = bL
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 10
		goto a
	}
	bT = dv
	goto at
ct:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 12
	jv = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bN)))
	jx = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = jw
	dn = jy
	do = jx
	goto cu
o:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = du
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dt
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bR
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	dv = 0
	goto n
cv:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	bP = jF
	goto cw
cx:
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	jH = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	jI = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aE = jJ
	aF = jH
	bR = jI
	goto cy
cz:
	m.StepsLeft = b - 1
	jL = Fn7572(m, aF, bR, aE)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		dt = aE
		du = 0
		goto o
	}
	X = jL
	goto cA
cB:
	dq = aF
	goto cC
cD:
	dr = jN
	goto cE
cF:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(bP == 1) != 0 {
		goto cI
	}
cJ:
	goto cG
cI:
	m.StepsLeft = b - 1
	jR = Fn7431(m, X)
	a = m.M
	b = m.StepsLeft
	ds = 1
	jS = m.G1
	if jS == ds {
		dt = X
		du = ds
		goto o
	}
	goto cJ
cH:
	dv = X
	goto n
av:
	bU = 0
	j6 = m.G1
	if j6 == 2 {
		goto cK
	}
	dx = bU
	dy = bU
cL:
	kd = m.G1
	if kd == 2 {
		goto cM
	}
	dz = bU
cN:
	kk = m.G1
	if kk == 0 {
		goto cO
	}
	aG = dx
	Y = dy
cP:
	kn = m.G1
	if kn == 0 {
		goto cQ
	}
cR:
	ko = m.G1
	dC = 0
	if base.B2i32(ko == dC)|base.B2i32(dz == dC) != 0 {
		goto cS
	}
cT:
	kq = m.G1
	if kq == 0 {
		goto cU
	}
cV:
	kr = m.G1
	if kr == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kB = m.G1
	if kB == 1 {
		j = d
		k = I
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 11
		goto a
	}
	aH = dE
	goto aw
cK:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 8
	ka = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(dw)))
	kc = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	dx = kc
	dy = kb
	goto cL
cX:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = 0
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = Y
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = aG
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 8
	dE = 0
	goto p
cM:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	dz = kj
	goto cN
cO:
	kl = m.G0
	dA = kl - 16
	m.G0 = dA
	if uint32(I) <= 111 {
		goto cY
	}
	dB = 0
cZ:
	aG = dB
	Y = dA
	goto cP
cY:
	km = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[55])))
	dB = km
	goto cZ
cQ:
	if aG != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = I
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn3907(m, 16905166, Y)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		goto cX
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.G0 = Y + 16
	dE = aG
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3907(m, 16817761, z)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		j = aH
		k = I
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 12
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bX = 0
	kH = m.G1
	if kH == 2 {
		goto c0
	}
	bZ = c
	dF = bX
	dG = bX
c1:
	kP = m.G1
	if kP == 2 {
		goto c2
	}
	b0 = bX
c3:
	kW = m.G1
	if kW == 0 {
		goto c4
	}
	aI = bZ
	aJ = dF
	b2 = dG
c5:
	k0 = m.G1
	dH = 0
	if base.B2i32(k0 == dH)|base.B2i32(b0 == dH) != 0 {
		goto c6
	}
	Z = aI
c7:
	k3 = m.G1
	k4 = m.G1
	if k4 != 0 {
		goto c8
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	dI = k5 & 48
c9:
	if dI != 0 {
		goto da
	}
	dJ = 1
db:
	if dJ != 0 {
		goto dc
	}
dd:
	k9 = m.G1
	if k9 == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lj = m.G1
	if lj == 1 {
		j = bV
		k = bW
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 13
		goto a
	}
	dO = dN
	goto aE
c0:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 12
	kL = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(bY)))
	kN = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = kM
	dF = kO
	dG = kN
	goto c1
r:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = dM
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dL
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 12
	dN = 0
	goto q
c2:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	b0 = kV
	goto c3
c4:
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	kX = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	kY = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	aI = kZ
	aJ = kX
	b2 = kY
	goto c5
c6:
	m.StepsLeft = b - 1
	k1 = Fn7572(m, aJ, b2, aI)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		dL = aI
		dM = 0
		goto r
	}
	Z = k1
	goto c7
c8:
	dI = aJ
	goto c9
da:
	dJ = k3
	goto db
dc:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(b0 == 1) != 0 {
		goto df
	}
dg:
	goto dd
df:
	m.StepsLeft = b - 1
	k7 = Fn7431(m, Z)
	a = m.M
	b = m.StepsLeft
	dK = 1
	k8 = m.G1
	if k8 == dK {
		dL = Z
		dM = dK
		goto r
	}
	goto dg
de:
	dN = Z
	goto q
aF:
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ll >> 15
	aK = z + 16
	goto aG
aH:
	b4 = 0
	ln = m.G1
	if ln == 2 {
		goto dh
	}
	aL = w
	aM = v
	aN = 16903815
	ab = aK
	dP = b4
di:
	lx = m.G1
	if lx == 2 {
		goto dj
	}
	b5 = b4
dk:
	lE = m.G1
	if lE == 0 {
		goto dl
	}
	O = dP
	dR = b4
dm:
	lI = m.G1
	if lI == 0 {
		goto dn
	}
do:
	lJ = m.G1
	dS = 0
	if base.B2i32(lJ == dS)|base.B2i32(b5 == dS) != 0 {
		goto dp
	}
	b6 = ab
dq:
	lM = m.G1
	if lM == 0 {
		goto dr
	}
	b7 = aL
	b8 = aM
	b9 = aN
ds:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(b5 == 1) != 0 {
		goto dt
	}
s:
	lS = m.G1
	if lS == 0 {
		goto du
	}
t:
	l5 = m.G1
	if l5 == 1 {
		j = F
		k = D
		l = g
		n = aK
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 14
		goto a
	}
	goto aI
dh:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 20
	lr = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aL = ls
	aM = lt
	aN = lu
	ab = lv
	dP = lw
	goto di
u:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = dY
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = O
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 20
	goto t
dj:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	b5 = lD
	goto dk
dl:
	lF = m.G0
	dQ = lF - 16
	m.G0 = dQ
	m.StepsLeft = b - 1
	lG = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	O = dQ
	dR = base.B2i32(lH == 2)
	goto dm
dn:
	if dR != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ab
	goto do
dp:
	dT = 0
	m.StepsLeft = b - 1
	lK = Fn3894(m, dT, aL, aM, aN, ab)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		dU = aL
		dV = aM
		dW = aN
		dX = ab
		dY = dT
		goto u
	}
	b6 = lK
	goto dq
dr:
	lN = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b6
	lO = *(*int32)(unsafe.Add(a, _consts[57]))
	b7 = lO
	b8 = O + 12
	b9 = lN
	goto ds
dt:
	ca = 1
	m.StepsLeft = b - 1
	lQ = Fn8603(m, b9, b7, ca, b8)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == ca {
		dU = b7
		dV = b8
		dW = b9
		dX = b6
		dY = ca
		goto u
	}
	goto s
du:
	m.G0 = O + 16
	goto t
aK:
	l7 = *(*int32)(unsafe.Add(a, uint32(e)))
	l8 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aO = l8
	aP = l7
	goto aL
aM:
	m.StepsLeft = b - 1
	ma = Fn7357(m, aP, aO, f)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		j = cb
		k = aO
		l = g
		n = aP
		o = f
		p = cc
		q = cd
		r = e
		s = i
		t = ce
		u = 15
		goto a
	}
	d1 = ma
	goto aN
aO:
	d2 = mc
	goto aP
aR:
	cg = cf + 212
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	me = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if !(5 <= uint32(mf)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, me)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ea = cg
	goto aS
aU:
	mh = *(*int32)(unsafe.Add(a, uint32(aX+204)))
	aY = mh
	goto aV
aW:
	m.StepsLeft = b - 1
	mj = Fn5759(m, aY, 45, 32)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		j = aX
		k = eb
		l = aY
		n = ed
		o = ee
		p = ef
		q = eg
		r = eh
		s = ei
		t = ej
		u = 16
		goto a
	}
	B = mj
	goto aX
aY:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = ep
	*(*int64)(unsafe.Add(a, uint32(B+12))) = ep
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 11520
	my = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(B+12))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(B+4))) = mz
	*(*int32)(unsafe.Add(a, uint32(B+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(B+24))) = K
	ek = aX + 208
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(B+20))) = el
	*(*int32)(unsafe.Add(a, uint32(ek))) = el + 1
	mm = *(*int32)(unsafe.Add(a, uint32(B)))
	mn = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(B))) = mm&32767 | mn<<15
	m.G0 = z + 32
	m.StepsLeft = b
	return B
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aX, aY, aZ, a0, a1, l, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, A, n, e, E, am, T, U, V, I, an, bc, bd, be, bf, bg int32
	var bh, bi, p, bj, ao, bk, J, h, bl, ap, bm, bn, d, bo, W, aq int32
	var bp, ar, bq, br, K, X, f, bs, bt, as, bu, g, bv, at, au, bw int32
	var av, aw, bx, by, L, Y, bz, bA, bB, i, bC, ax, bD, bE, ay, Z int32
	var bF, bG, bH, B, bI, bJ, N, bK, bL, bM, j, bN, az, bO, bP, bQ int32
	var O, bR, bS, bT, c, bU, aA, aB, bV, bW, aC, bX, bY, H, bZ, aD int32
	var b0, b1, b2, aa, b3, ab, b4, b5, P, b6, b7, b8, k, b9, ac, ca int32
	var cb, aE, aF, aG, aH, Q, ad, cc, ae, cd, aI, af, ag, ce, cf, cg int32
	var ah, ch, ci, cj, R, ck, aJ, q, r, s, t, u, v, w, x, cl int32
	var cm, cn, co, cp, cq, o, cr, cs, ct int32
	var aK, cu, cv, ai, C, aL, cw, aM, aj, aN, cx, aO, ak, aP, cy, aQ int64
	var S, aR, cz, aS, al, aT, cA, cB, aU, aV, F, G, aW, cC, cD, cE int64
	var y, z int64
	D = 0
	aK = 0
	aX = m.G1
	if aX == 2 {
		goto b
	}
	A = l0
	n = l1
	e = l2
	E = l3
	am = D
	T = D
	U = D
	V = D
	I = D
	an = D
	ai = aK
	C = aK
c:
	bc = m.G1
	if bc == 2 {
		goto d
	}
	p = D
e:
	bj = m.G1
	if bj == 0 {
		goto f
	}
	J = am
	h = an
g:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(p == ap) != 0 {
		goto h
	}
	d = V
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	K = J
	X = T
	f = U
	aj = ai
k:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
	g = X
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	L = K
	Y = I
	ak = aj
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto p
	}
	i = L
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	Z = Y
	S = ak
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 3) != 0 {
		goto t
	}
	B = Z
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	N = i
w:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 4) != 0 {
		goto x
	}
	j = N
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	O = g
	al = S
A:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(p == 5) != 0 {
		goto B
	}
	c = O
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	H = j
	F = al
	G = C
E:
	bZ = m.G1
	if H != 0 {
		goto F
	}
	aD = 1
G:
	if aD != 0 {
		goto H
	}
	ab = H
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	P = n
K:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(p == 7) != 0 {
		goto L
	}
	k = ab
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	aF = P
	aG = h
O:
	aH = aF
	Q = k
	ad = aG
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	af = aH
	ag = f
R:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(p == 8) != 0 {
		goto S
	}
	ah = af
T:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 9) != 0 {
		goto U
	}
	R = e
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 56
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cu = *(*int64)(unsafe.Add(a, uint32(l)+40))
	cv = *(*int64)(unsafe.Add(a, uint32(l)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = a2
	n = bb
	e = a3
	E = a4
	am = a5
	T = a6
	U = a7
	V = a8
	I = ba
	an = a9
	ai = cu
	C = cv
	goto c
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = x
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 56
	m.StepsLeft = b
	return 0
d:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	p = bi
	goto e
f:
	ao = A + 204
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	J = bk
	h = ao
	goto g
h:
	m.StepsLeft = b - 1
	bm = Fn5759(m, J, 48, 28)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		q = n
		r = J
		s = T
		t = U
		u = V
		v = I
		w = h
		y = ai
		z = C
		x = 0
		goto a
	}
	d = bm
	goto i
j:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aL
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aL
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 12288
	cw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = cw
	aM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aM
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 42
	W = A + 208
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bp << 15
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar | bq&32767
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	K = br
	X = ar
	f = W
	aj = aM
	goto k
l:
	m.StepsLeft = b - 1
	bt = Fn5759(m, K, 43, 36)
	a = m.M
	b = m.StepsLeft
	as = 1
	bu = m.G1
	if bu == as {
		q = n
		r = K
		s = X
		t = f
		u = d
		v = I
		w = h
		y = aj
		z = C
		x = as
		goto a
	}
	g = bt
	goto m
n:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aN
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	cx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = cx
	aO = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aO
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = at + au
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g+28))) = au
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = av
	*(*int32)(unsafe.Add(a, uint32(g+32))) = av
	*(*int32)(unsafe.Add(a, uint32(g+20))) = at
	aw = bw << 15
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw | bx&32767
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	L = by
	Y = aw
	ak = aO
	goto o
p:
	m.StepsLeft = b - 1
	bA = Fn5759(m, L, 48, 28)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		q = n
		r = L
		s = g
		t = f
		u = d
		v = Y
		w = h
		y = ak
		z = C
		x = 2
		goto a
	}
	i = bA
	goto q
r:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aP
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aP
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	cy = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cy
	aQ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aQ
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 134
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bD&32767 | bE<<15
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	Z = ay
	S = aQ
	goto s
t:
	m.StepsLeft = b - 1
	bG = Fn6154(m, A, g, i)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		q = n
		r = i
		s = g
		t = f
		u = d
		v = Z
		w = h
		y = S
		z = C
		x = 3
		goto a
	}
	B = bG
	goto u
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	N = bJ
	goto w
x:
	m.StepsLeft = b - 1
	bL = Fn5759(m, N, 48, 28)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		q = n
		r = N
		s = g
		t = f
		u = d
		v = B
		w = h
		y = S
		z = C
		x = 4
		goto a
	}
	j = bL
	goto y
z:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aR
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aR
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 12288
	cz = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cz
	aS = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aS
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 38
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bO&32767 | bP<<15
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	O = bQ
	al = aS
	goto A
B:
	m.StepsLeft = b - 1
	bS = Fn5759(m, O, 79, 52)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = n
		r = j
		s = O
		t = f
		u = d
		v = B
		w = h
		y = al
		z = C
		x = 5
		goto a
	}
	c = bS
	goto C
D:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aT
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aT
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	cA = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = cB
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aA
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = aU
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW&32767 | bV<<15
	aV = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = aV
	aC = c + 32
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bY = bX & 254
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bY)
	H = base.B2i32(n == aB)
	F = aU
	G = aV
	goto E
F:
	aD = bZ
	goto G
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 6) != 0 {
		goto X
	}
	aa = H
Y:
	b3 = m.G1
	if b3 == 0 {
		aH = n
		Q = aa
		ad = h
		goto P
	}
	ab = aa
	goto I
X:
	m.StepsLeft = b - 1
	b1 = Fn6233(m, A, n, d, E)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = n
		r = H
		s = c
		t = f
		u = d
		v = B
		w = h
		y = F
		z = G
		x = 6
		goto a
	}
	aa = b1
	goto Y
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	P = b5
	goto K
L:
	m.StepsLeft = b - 1
	b7 = Fn5759(m, P, 78, 44)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		q = P
		r = ab
		s = c
		t = f
		u = d
		v = B
		w = h
		y = F
		z = G
		x = 7
		goto a
	}
	k = b7
	goto M
N:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = aW
	*(*int64)(unsafe.Add(a, uint32(k+12))) = aW
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 19968
	cC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k+12))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k+4))) = cD
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(k+24))) = d
	*(*int32)(unsafe.Add(a, uint32(k+20))) = ac
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ca&32767 | cb<<15
	*(*int64)(unsafe.Add(a, uint32(k+28))) = F
	aE = k + 36
	*(*int64)(unsafe.Add(a, uint32(aE))) = G
	aF = aE
	aG = ac
	goto O
Q:
	ae = c + 32
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aI = cd | 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aI)
	af = aI
	ag = ae
	goto R
S:
	m.StepsLeft = b - 1
	cf = Fn6166(m, A, B, e)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		q = af
		r = Q
		s = c
		t = ag
		u = d
		v = B
		w = ad
		y = F
		z = G
		x = 8
		goto a
	}
	ah = cf
	goto T
U:
	m.StepsLeft = b - 1
	ci = Fn6167(m, A, Q, ah, E)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = ah
		r = Q
		s = c
		t = ag
		u = d
		v = B
		w = ad
		y = F
		z = G
		x = 9
		goto a
	}
	R = ci
	goto V
W:
	if R != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return c
Z:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = R
	aJ = 4
	cE = *(*int64)(unsafe.Add(a, uint32(R+aJ)))
	*(*int64)(unsafe.Add(a, uint32(c+aJ))) = cE
	goto aa
}
func Fn6218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dY, dZ, d0, d1, d2, i, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var d, c, cv, cw, bh, F, G, cx, H, ec, ed, ee, ef, eg, eh, ei int32
	var q, ej, ek, cy, cz, cA, I, l, e, cB, el, bi, em, bj, J, en int32
	var bk, eo, bl, cC, ep, bm, K, bn, eq, bo, bp, cD, er, bq, cE, cF int32
	var cG, br, es, am, L, cH, et, bs, cI, eu, cJ, cK, ev, bt, cL, ew int32
	var cM, bu, ex, cN, cO, bv, cP, cQ, bw, an, ey, cR, cS, ez, cT, bx int32
	var eA, cU, eB, by, bz, A, ao, N, cV, cW, cX, bA, ap, eC, bB, O int32
	var eD, bC, cY, eE, eF, bD, cZ, eG, eH, bE, c0, eI, eJ, c1, aq, eK int32
	var bF, ar, c2, eL, eM, c3, eN, c4, c5, bG, eO, c6, bH, bI, bJ, bK int32
	var as, eP, c7, eQ, eR, at, c8, bL, bM, bN, au, av, eS, aw, ax, B int32
	var c9, ay, da, db, dc, dd, de, n, bO, r, s, az, P, Q, eT, bP int32
	var eU, aA, bQ, eV, bR, bS, bT, df, eW, aB, bU, dg, eX, dh, bV, di int32
	var dj, dk, bW, dl, dm, eY, dn, aC, bX, eZ, e0, e1, bY, do, e2, bZ int32
	var dp, e3, dq, aD, dr, e4, ds, dt, C, R, aE, D, E, t, u, e5 int32
	var e6, S, e7, du, e8, e9, fa, dv, fb, aF, aG, fc, fd, fe, aH, aI int32
	var T, aJ, dw, aK, aL, aM, aN, aO, ff, dx, U, V, b0, aP, aQ, aR int32
	var W, X, Y, Z, fg, aS, aT, v, dy, b1, dz, dA, dB, dC, aa, w int32
	var b2, o, x, aU, ab, p, ac, ad, fh, b3, fi, aV, b4, fj, b5, b6 int32
	var b7, dD, fk, aW, b8, fl, dE, aX, ae, dF, b9, ca, af, cb, ag, cc int32
	var cd, fm, dG, aY, ce, fn, fo, fp, cf, dH, fq, cg, dI, fr, dJ, ah int32
	var ch, aZ, ci, cj, ck, a0, cl, a1, cm, cn, fs, y, z, dK, ai, dL int32
	var a2, dM, j, dN, dO, ft, a3, fu, co, aj, fv, cp, dP, fw, fx, cq int32
	var dQ, fy, fz, cr, dR, fA, fB, dS, a4, fC, cs, a5, ct, fD, fE, dT int32
	var fF, a6, dU, fG, cu, fH, dV, dW, fI, fJ, ak, al, fK, dX, f, g int32
	var fL, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, fM, fN, fO, fP, fQ int32
	var fR, k, fS, fT, fU int32
	h = 0
	dY = m.G1
	if dY == 2 {
		goto A
	}
	d = l0
	c = l1
	cv = h
	cw = h
	bh = h
	F = h
	G = h
	cx = h
	H = h
B:
	ec = m.G1
	if ec == 2 {
		goto C
	}
	q = h
D:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	I = cv
	l = cw
	e = cx
	cB = h
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	bj = I
	J = bh
H:
	en = m.G1
	if en == 0 {
		goto I
	}
	bH = c
	bI = bj
	bJ = l
	bK = J
	as = F
J:
	eP = m.G1
	c7 = 0
	if base.B2i32(eP == c7)|base.B2i32(q == c7) != 0 {
		goto K
	}
L:
	eR = m.G1
	if eR == 0 {
		f = as
		g = e
		goto a
	}
	at = bH
	c8 = bI
	bL = bJ
	bM = bK
	bN = as
	au = G
	av = H
M:
	eS = m.G1
	if eS == 0 {
		goto N
	}
	db = c8
	dc = bL
	dd = bM
	de = bN
O:
	n = at
	bO = db
	r = dc
	s = dd
	az = de
	P = au
	Q = av
j:
	eT = m.G1
	if eT == 0 {
		goto P
	}
	bV = n
	di = bO
	dj = r
	dk = s
	bW = az
	dl = P
	dm = Q
Q:
	eY = m.G1
	if eY == 0 {
		goto R
	}
	ds = dj
	dt = dm
S:
	C = bV
	R = di
	aE = ds
	D = dk
	E = bW
	t = dl
	u = dt
d:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	S = aE
U:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
W:
	e9 = m.G1
	if e9 == 0 {
		goto X
	}
	aF = C
	aG = R
Y:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(q == 2) != 0 {
		goto Z
	}
aa:
	fe = m.G1
	if fe == 0 {
		goto ab
	}
	aH = d
	aI = aF
	T = aG
	aJ = S
	dw = D
	aK = E
	aL = t
	aM = e
	aN = u
	aO = q
ac:
	ff = m.G1
	if ff == 0 {
		goto ad
	}
	U = aH
	V = aI
	b0 = T
	aP = aJ
	aQ = dw
	aR = aK
	W = aL
	X = aM
	Y = aN
	Z = aO
k:
	fg = m.G1
	if fg == 0 {
		goto ae
	}
	dz = b0
	dA = aP
	dB = aQ
	dC = aR
af:
	aa = U
	w = V
	b2 = dz
	o = dA
	x = dB
	aU = dC
	ab = W
	p = X
	ac = Y
	ad = Z
l:
	fh = m.G1
	if fh == 0 {
		goto ag
	}
	aX = aa
	ae = w
	dF = b2
	b9 = o
	ca = x
	af = aU
	cb = ab
	ag = p
	cc = ac
	cd = ad
ah:
	fm = m.G1
	if fm == 0 {
		goto ai
	}
	ch = aX
	aZ = ae
	ci = dF
	cj = b9
	ck = ca
	a0 = af
	cl = cb
	a1 = ag
	cm = cc
	cn = cd
m:
	fs = m.G1
	if base.B2i32(fs == 0)&base.B2i32(aZ == 3889) != 0 {
		ak = a0
		al = a1
		goto b
	}
	y = ch
	z = aZ
	dK = ci
	ai = cj
	dL = ck
	a2 = a0
	dM = cl
	j = a1
	dN = cm
	dO = cn
aj:
	ft = m.G1
	if ft == 0 {
		goto ak
	}
	dV = dK
	dW = ai
al:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(dO == 3) != 0 {
		goto am
	}
an:
	ak = a2
	al = j
b:
	fK = m.G1
	if fK != 0 {
		goto ao
	}
	dX = 1
ap:
	f = dX
	g = al
a:
	fL = m.G1
	if fL == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 36
	d2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d = d3
	c = d4
	cv = d5
	cw = d6
	bh = d7
	F = d8
	G = eb
	cx = d9
	H = ea
	goto B
c:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bg
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bd
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 36
	m.StepsLeft = b
	return 0
C:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	q = ei
	goto D
E:
	ek = m.G0
	cy = ek - 16
	m.G0 = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	I = cz
	l = cA
	e = cy
	cB = base.B2i32(uint32(cA) < 2)
	goto F
G:
	if cB != 0 {
		aH = d
		aI = c
		T = I
		aJ = l
		dw = bh
		aK = F
		aL = G
		aM = e
		aN = H
		aO = q
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	em = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if em == 0 {
		U = d
		V = c
		b0 = I
		aP = l
		aQ = bi
		aR = F
		W = G
		X = e
		Y = H
		Z = q
		goto k
	}
	bj = base.B2i32(uint32(bi) < 2)
	J = bi
	goto H
I:
	if bj != 0 {
		K = F
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if bk <= 0 {
		K = bk
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = eo
	cC = bk
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ep == c {
		cX = J
		goto o
	}
	bm = cC - 1
	if bm != 0 {
		bl = bl + 4
		cC = bm
		goto ar
	}
	K = bm
n:
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if 0 < bn {
		goto as
	}
	cE = l
	cF = bn
at:
	cG = *(*int32)(unsafe.Add(a, uint32(d+128)))
	br = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if 2 <= uint32(br) {
		goto au
	}
	cN = br
av:
	cO = 0
	if cN != 1 {
		bz = cO
		goto e
	}
	if uint32(c) < 3904 {
		goto p
	}
	if c&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		bz = cO
		goto e
	}
p:
	bv = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if cP == bv {
		by = bv
		goto q
	}
	cQ = cP
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	an = *(*int32)(unsafe.Add(a, uint32(cQ+bw)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(an+84))))
	cR = ey & 31
	if base.B2i32(uint32(bw) <= uint32(cR-bw))&base.B2i32(cR != 2) != 0 {
		by = bv
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if cS == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(an+24)))
	cT = cS
	bx = ez
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if c != eA {
		goto ay
	}
	by = 1
q:
	A = by
s:
	ao = d + 128
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if A != 0 {
		C = c
		R = A
		aE = cE
		D = cF
		E = K
		t = ao
		u = N
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	cW = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if cW != 0 {
		at = c
		c8 = A
		bL = cW
		bM = cV
		bN = K
		au = ao
		av = N
		goto M
	}
	n = c
	bO = A
	r = 0
	s = cV
	az = K
	P = ao
	Q = N
	goto j
o:
	bA = 1
	if c == 3889 {
		f = bA
		g = e
		goto a
	}
	if uint32(c) < 175 {
		goto f
	}
	if c&14 != 0 {
		goto f
	}
	ap = 0
	eC = m.G0
	bB = eC - 16
	if 174 < uint32(c) {
		goto az
	}
	O = c
aA:
	if O == 0 {
		bF = ap
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(eD) <= uint32(O) {
		bF = ap
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bC
	cY = bC + 20
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bC+16))))
	if eE&1 == 0 {
		goto aB
	}
	bD = cY
aC:
	cZ = int32(uint32(O) >> 9)
	eG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(eG) <= uint32(cZ) {
		aq = ap
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(eH+cZ<<2)))
	if bE == 0 {
		aq = ap
		goto u
	}
	c0 = bE + 20
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bE+16))))
	if eI&1 != 0 {
		goto aD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = eJ
aE:
	aq = c1 + O&511<<3 + 8
u:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bB + 12
	if aq == 0 {
		goto aF
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	bF = eK
t:
	ar = bF
aG:
	if ar == 0 {
		goto f
	}
	c2 = ar + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if eL&32 != 0 {
		goto aH
	}
	c3 = c2
aI:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if eN == 95 {
		f = bA
		g = e
		goto a
	}
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	bG = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c5 - bG
	eO = *(*int32)(unsafe.Add(a, uint32(d+48)))
	c6 = eO - bG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c6
	bH = c6
	bI = bG
	bJ = c5
	bK = cX
	as = bA
	goto J
as:
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = eq
	bp = bn
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bo)))
	er = base.B2i32(cD == c)
	if cD == c {
		cX = bp
		goto o
	}
	bq = bp - 1
	if bq != 0 {
		bo = bo + 4
		bp = bq
		goto aJ
	}
	cE = er
	cF = bq
	goto at
e:
	A = bz
	goto s
aK:
	bz = 1
	goto e
au:
	es = *(*int32)(unsafe.Add(a, uint32(cG)))
	am = br
	L = es
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < 2 {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cH <= 0 {
		goto v
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	bs = et
	cI = cH
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if c == eu {
		goto aN
	}
	cJ = cI - 1
	if cJ != 0 {
		bs = bs + 4
		cI = cJ
		goto aM
	}
v:
	cK = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if 0 < cK {
		goto aO
	}
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ex = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if 1 < uint32(bu) {
		am = bu
		L = ex
		goto aL
	}
	cN = bu
	goto av
aN:
	A = 1
	goto s
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(am)))
	bt = 0
	cL = cK
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bt+ev)))
	if ew == c {
		goto aK
	}
	cM = cL - 1
	if cM != 0 {
		bt = bt + 4
		cL = cM
		goto aQ
	}
	goto aP
r:
	eB = *(*int32)(unsafe.Add(a, uint32(an+104)))
	cQ = eB
	goto aw
ay:
	cU = cT - 1
	if cU != 0 {
		cT = cU
		bx = bx + 4
		goto ax
	}
	goto r
az:
	O = int32(uint32(c) >> 4)
	goto aA
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(cY)))
	bD = eF
	goto aC
aD:
	c1 = c0
	goto aE
aF:
	ar = 0
	goto aG
aH:
	eM = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = eM
	goto aI
K:
	m.StepsLeft = b - 1
	Fn6110(m, d, e, 16876291)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		a7 = d
		a8 = bH
		a9 = bI
		ba = bJ
		bb = bK
		bc = as
		bd = G
		be = e
		bf = H
		bg = 0
		goto c
	}
	goto L
N:
	aw = bL
	ax = bM
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if uint32(B) < 2 {
		goto aS
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if B != 0 {
		aw = B
		ax = c9
		goto aR
	}
	n = at
	bO = B
	r = 0
	s = c9
	az = bN
	P = au
	Q = av
	goto j
aS:
	ay = 1
	da = base.B2i32(B == ay)
	if B == ay {
		bV = at
		di = da
		dj = aw
		dk = ax
		bW = ay
		dl = au
		dm = av
		goto Q
	}
	db = da
	dc = aw
	dd = ax
	de = ay
	goto O
P:
	if uint32(s) < 2 {
		bS = az
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bP <= 0 {
		bS = bP
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = eU
	bQ = bP
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if eV == n {
		C = n
		R = aA
		aE = r
		D = s
		E = bQ
		t = P
		u = Q
		goto d
	}
	bR = bQ - 1
	if bR != 0 {
		aA = aA + 4
		bQ = bR
		goto aT
	}
	bS = bR
w:
	if uint32(r) < 2 {
		ak = bS
		al = e
		goto b
	}
	bT = 1
	df = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if df <= 0 {
		f = bT
		g = e
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = eW
	bU = df
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	eX = base.B2i32(dg == n)
	if dg == n {
		C = n
		R = aB
		aE = eX
		D = bU
		E = bT
		t = P
		u = Q
		goto d
	}
	dh = bU - 1
	if dh != 0 {
		aB = aB + 4
		bU = dh
		goto aU
	}
	f = bT
	g = e
	goto a
R:
	dn = *(*int32)(unsafe.Add(a, uint32(d+236)))
	aC = 0
	if dn == aC {
		aD = aC
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+86))))
	if eZ&32 != 0 {
		goto aV
	}
	bY = bX
aW:
	do = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if do == 0 {
		aD = aC
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bY+24)))
	bZ = e2
	dp = do
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if bV != e3 {
		goto aY
	}
	aD = 1
g:
	if aD == 0 {
		f = bW
		g = e
		goto a
	}
	dr = d + 128
	e4 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = dr
	dt = e4
	goto S
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(bX+108)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	bY = e1
	goto aW
aY:
	dq = dp - 1
	if dq != 0 {
		bZ = bZ + 4
		dp = dq
		goto aX
	}
	aD = aC
	goto g
T:
	e6 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	S = e6
	goto U
V:
	m.StepsLeft = b - 1
	Fn6219(m, d, 13972, 16804986, S, C)
	a = m.M
	b = m.StepsLeft
	du = 1
	e8 = m.G1
	if e8 == du {
		a7 = d
		a8 = C
		a9 = R
		ba = S
		bb = D
		bc = E
		bd = t
		be = e
		bf = u
		bg = du
		goto c
	}
	goto W
X:
	fa = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(fa+8)))
	if dv != 0 {
		fb = *(*int32)(unsafe.Add(a, uint32(d+144)))
		aF = fb | -2147483648
		aG = dv
		goto Y
	}
	f = 0
	g = e
	goto a
Z:
	m.StepsLeft = b - 1
	Fn6219(m, d, 13974, 16896788, aG, aF)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		a7 = d
		a8 = aF
		a9 = aG
		ba = S
		bb = D
		bc = E
		bd = t
		be = e
		bf = u
		bg = 2
		goto c
	}
	goto aa
ab:
	f = 0
	g = e
	goto a
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if aJ != 0 {
		U = aH
		V = aI
		b0 = T
		aP = aJ
		aQ = dx
		aR = aK
		W = aL
		X = aM
		Y = aN
		Z = aO
		goto k
	}
	aa = aH
	w = aI
	b2 = T
	o = 0
	x = dx
	aU = aK
	ab = aL
	p = aM
	ac = aN
	ad = aO
	goto l
ae:
	aS = aP
	aT = aQ
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if uint32(v) < 2 {
		goto a0
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	if v != 0 {
		aS = v
		aT = dy
		goto aZ
	}
	aa = U
	w = V
	b2 = v
	o = 0
	x = dy
	aU = aR
	ab = W
	p = X
	ac = Y
	ad = Z
	goto l
a0:
	b1 = 1
	if v == b1 {
		aX = U
		ae = V
		dF = v
		b9 = aS
		ca = aT
		af = b1
		cb = W
		ag = X
		cc = Y
		cd = Z
		goto ah
	}
	dz = v
	dA = aS
	dB = aT
	dC = b1
	goto af
ag:
	if uint32(x) < 2 {
		b6 = aU
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if b3 <= 0 {
		b6 = b3
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = fi
	b4 = b3
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fj == w {
		ch = aa
		aZ = w
		ci = aV
		cj = o
		ck = x
		a0 = b4
		cl = ab
		a1 = p
		cm = ac
		cn = ad
		goto m
	}
	b5 = b4 - 1
	if b5 != 0 {
		aV = aV + 4
		b4 = b5
		goto a1
	}
	b6 = b5
x:
	if uint32(o) < 2 {
		ak = b6
		al = p
		goto b
	}
	b7 = 1
	dD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if dD <= 0 {
		f = b7
		g = p
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = fk
	b8 = dD
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fl == w {
		ch = aa
		aZ = w
		ci = aW
		cj = o
		ck = b8
		a0 = b7
		cl = ab
		a1 = p
		cm = ac
		cn = ad
		goto m
	}
	dE = b8 - 1
	if dE != 0 {
		aW = aW + 4
		b8 = dE
		goto a2
	}
	f = b7
	g = p
	goto a
ai:
	dG = *(*int32)(unsafe.Add(a, uint32(aX+236)))
	aY = 0
	if dG == aY {
		ah = aY
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ce+86))))
	if fn&32 != 0 {
		goto a3
	}
	cf = ce
a4:
	dH = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if dH == 0 {
		ah = aY
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cf+24)))
	cg = fq
	dI = dH
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ae != fr {
		goto a6
	}
	ah = 1
h:
	if ae == 3889 {
		f = af
		g = ag
		goto a
	}
	if ah != 0 {
		y = aX
		z = ae
		dK = ah
		ai = b9
		dL = ca
		a2 = af
		dM = cb
		j = ag
		dN = cc
		dO = cd
		goto aj
	}
	f = af
	g = ag
	goto a
a3:
	fo = *(*int32)(unsafe.Add(a, uint32(ce+108)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	cf = fp
	goto a4
a6:
	dJ = dI - 1
	if dJ != 0 {
		cg = cg + 4
		dI = dJ
		goto a5
	}
	ah = aY
	goto h
ak:
	if uint32(z) < 175 {
		a6 = ai
		goto i
	}
	if z&14 != 0 {
		a6 = ai
		goto i
	}
	a3 = 0
	fu = m.G0
	co = fu - 16
	if 174 < uint32(z) {
		goto a7
	}
	aj = z
a8:
	if aj == 0 {
		cs = a3
		goto y
	}
	fv = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fv) <= uint32(aj) {
		cs = a3
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = cp
	dP = cp + 20
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cp+16))))
	if fw&1 == 0 {
		goto a9
	}
	cq = dP
ba:
	dQ = int32(uint32(aj) >> 9)
	fy = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(fy) <= uint32(dQ) {
		a4 = a3
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(fz+dQ<<2)))
	if cr == 0 {
		a4 = a3
		goto z
	}
	dR = cr + 20
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cr+16))))
	if fA&1 != 0 {
		goto bb
	}
	fB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = fB
bc:
	a4 = dS + aj&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = co + 12
	if a4 == 0 {
		goto bd
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	cs = fC
y:
	a5 = cs
be:
	if a5 == 0 {
		a6 = ai
		goto i
	}
	ct = a5 + 16
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if fD&32 != 0 {
		goto bf
	}
	dT = ct
bg:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if fF == 95 {
		ak = a2
		al = j
		goto b
	}
	a6 = ct
i:
	dU = *(*int32)(unsafe.Add(a, uint32(y+144)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	fG = *(*int32)(unsafe.Add(a, uint32(y+40)))
	cu = *(*int32)(unsafe.Add(a, uint32(y+36)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fG - cu
	fH = *(*int32)(unsafe.Add(a, uint32(y+48)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fH - cu
	dV = cu
	dW = a6
	goto al
a7:
	aj = int32(uint32(z) >> 4)
	goto a8
a9:
	fx = *(*int32)(unsafe.Add(a, uint32(dP)))
	cq = fx
	goto ba
bb:
	dS = dR
	goto bc
bd:
	a5 = 0
	goto be
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(ct)))
	dT = fE
	goto bg
am:
	m.StepsLeft = b - 1
	Fn6110(m, y, j, 16876291)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		a7 = y
		a8 = z
		a9 = dV
		ba = dW
		bb = dL
		bc = a2
		bd = dM
		be = j
		bf = dN
		bg = 3
		goto c
	}
	goto an
ao:
	dX = ak
	goto ap
aq:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
}
func Fn6501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, cs, d, c, e int32
	var F, a5, a6, ct, cu, cv, cw, cx, cy, cz, g, cA, cB, a7, ap, cC int32
	var a8, G, H, cD, cE, a9, ba, cF, cG, aq, cH, I, cI, ar, cJ, bb int32
	var J, cK, cL, as, cM, cN, at, cO, K, cP, au, cQ, bc, L, cR, cS int32
	var bd, cT, cU, av, cV, N, cW, aw, cX, be, O, cY, bf, cZ, c0, c1 int32
	var ax, c2, W, c3, ay, c4, bg, P, c5, bh, bi, az, bj, X, aA, c6 int32
	var Y, c7, c8, c9, da, db, Z, dc, dd, de, bk, bl, bm, df, dg, dh int32
	var di, dj, dk, dl, aB, dm, dn, aC, bn, do, aa, ab, aD, dp, bo, dq int32
	var dr, h, ds, aE, dt, du, dv, bp, dw, dx, bq, br, bs, dy, dz, dA int32
	var dB, dC, dD, ac, dE, dF, dG, bt, dH, aF, dI, i, Q, dJ, aG, dK int32
	var bu, u, dL, dM, dN, dO, dP, dQ, dR, bv, dS, ad, dT, dU, dV, dW int32
	var dX, dY, dZ, bw, d0, bx, aH, d1, by, ae, d2, d3, d4, d5, d6, af int32
	var d7, d8, d9, bz, bA, bB, ea, eb, ec, ed, ee, ef, eg, aI, eh, ei int32
	var aJ, bC, ej, ag, ah, aK, ek, bD, el, em, j, en, aL, eo, ep, eq int32
	var bE, er, es, bF, bG, bH, et, eu, ev, ew, ex, ey, ai, ez, eA, eB int32
	var bI, eC, bJ, eD, eE, eF, eG, eH, eI, eJ, bK, eK, eL, eM, bL, eN int32
	var aM, eO, B, eP, R, eQ, bM, bN, bO, aN, aO, eR, aj, eS, eT, eU int32
	var eV, eW, ak, eX, eY, eZ, bP, bQ, bR, e0, e1, e2, e3, e4, e5, e6 int32
	var aP, e7, e8, aQ, bS, e9, al, am, aR, fa, bT, fb, fc, k, fd, aS int32
	var fe, ff, fg, bU, fh, fi, bV, bW, bX, fj, fk, fl, fm, fn, fo, an int32
	var fp, fq, fr, bY, fs, bZ, v, w, l, x, ft, b0, b1, aT, b2, fu int32
	var fv, aU, fw, fx, fy, n, o, p, q, r, fz, fA, fB, fC, fD, fE int32
	var y, fF, fG, fH int32
	var b3, fI, f, b4, aV, S, fJ, aW, T, fK, b5, aX, fL, aY, ao, fM float64
	var aZ, z, b6, s float64
	var C, b7, b8, b9, ca, cb, a0, A, a1, cc, fN, fO, cd, fP, a2, fQ int64
	var D, U, ce, cf, cg, a3, E, a4, ch, fR, fS, fT, fU, fV, fW, fX int64
	var fY int64
	V = 0
	b3 = float64(0)
	ci = m.G1
	if ci == 2 {
		goto o
	}
	d = l0
	c = l1
	e = l2
	F = l3
	a5 = V
	a6 = V
	f = b3
p:
	ct = m.G1
	if ct == 2 {
		goto q
	}
	g = V
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
	G = a5
	H = a6
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
v:
	cE = m.G1
	a9 = 0
	if base.B2i32(cE == a9)|base.B2i32(g == a9) != 0 {
		goto w
	}
	aq = F
x:
	cH = m.G1
	if cH == 0 {
		v = d
		w = c
		l = aq
		x = G
		z = f
		goto b
	}
	I = aq
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	J = G
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	at = I
E:
	cO = m.G1
	if cO == 0 {
		v = d
		w = c
		l = at
		x = J
		z = f
		goto b
	}
	K = at
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	L = J
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	av = K
L:
	cV = m.G1
	if cV == 0 {
		v = d
		w = c
		l = av
		x = L
		z = f
		goto b
	}
	N = av
M:
	cW = m.G1
	if cW == 0 {
		goto N
	}
	O = L
O:
	cY = m.G1
	if O != 0 {
		goto P
	}
	bf = 1
Q:
	if bf != 0 {
		goto R
	}
	W = N
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
	P = O
U:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	X = d
	aA = W
	S = f
W:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	aF = aA
Y:
	dI = m.G1
	if dI == 0 {
		v = X
		w = c
		l = aF
		x = P
		z = S
		goto b
	}
	i = X
	Q = aF
	T = S
Z:
	dJ = m.G1
	if dJ == 0 {
		goto aa
	}
	u = P
ab:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
ad:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	aM = Q
af:
	eO = m.G1
	if eO == 0 {
		v = i
		w = c
		l = aM
		x = u
		z = T
		goto b
	}
	B = aM
ag:
	eP = m.G1
	if eP == 0 {
		goto ah
	}
	aN = i
	aO = c
	ao = T
ai:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	bZ = B
ak:
	v = aN
	w = aO
	l = bZ
	x = u
	z = ao
b:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	b0 = v
	b1 = w
	aT = l
	b2 = x
	b6 = z
am:
	fu = m.G1
	if fu == 0 {
		goto an
	}
	aU = b0
ao:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	fy = m.G1
	if fy == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 32
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fI = *(*float64)(unsafe.Add(a, uint32(t)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = cn
	c = cs
	e = co
	F = cp
	a5 = cq
	a6 = cr
	f = fI
	goto p
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = r
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(y)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = H
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 32
	m.StepsLeft = b
	return 0
q:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	g = cz
	goto r
s:
	cB = m.G0
	a7 = cB - 16
	m.G0 = a7
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	if ap&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	cC = Fn7835(m, ap)
	a = m.M
	b = m.StepsLeft
	a8 = cC
at:
	G = base.B2i32(a8 != F)
	H = a7
	goto t
as:
	a8 = ap<<8 | 14
	goto at
u:
	if G != 0 {
		I = F
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000000
	goto v
w:
	ba = 1
	m.StepsLeft = b - 1
	cF = Fn6505(m, d, c, ba, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ba {
		n = d
		o = c
		p = F
		q = G
		s = f
		r = 0
		goto a
	}
	aq = cF
	goto x
z:
	ar = *(*int32)(unsafe.Add(a, _consts[61]))
	if ar&1 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cJ = Fn7835(m, ar)
	a = m.M
	b = m.StepsLeft
	bb = cJ
av:
	J = base.B2i32(bb != I)
	goto A
au:
	bb = ar<<8 | 14
	goto av
B:
	if J != 0 {
		K = I
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	goto C
D:
	as = 1
	m.StepsLeft = b - 1
	cM = Fn6505(m, d, c, as, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == as {
		n = d
		o = c
		p = I
		q = J
		s = f
		r = as
		goto a
	}
	at = cM
	goto E
G:
	au = *(*int32)(unsafe.Add(a, _consts[62]))
	if au&1 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	cQ = Fn7835(m, au)
	a = m.M
	b = m.StepsLeft
	bc = cQ
ax:
	L = base.B2i32(bc != K)
	goto H
aw:
	bc = au<<8 | 14
	goto ax
I:
	if L != 0 {
		N = K
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto J
K:
	bd = 1
	m.StepsLeft = b - 1
	cT = Fn6505(m, d, c, bd, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bd {
		n = d
		o = c
		p = K
		q = L
		s = f
		r = 2
		goto a
	}
	av = cT
	goto L
N:
	aw = *(*int32)(unsafe.Add(a, _consts[63]))
	if aw&1 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	cX = Fn7835(m, aw)
	a = m.M
	b = m.StepsLeft
	be = cX
az:
	O = base.B2i32(be != N)
	goto O
ay:
	be = aw<<8 | 14
	goto az
P:
	bf = cY
	goto Q
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 3) != 0 {
		goto aA
	}
	ax = N
aB:
	c2 = m.G1
	if c2 == 0 {
		v = d
		w = c
		l = ax
		x = O
		z = f
		goto b
	}
	W = ax
	goto S
aA:
	m.StepsLeft = b - 1
	c0 = Fn6505(m, d, c, 0, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = d
		o = c
		p = N
		q = O
		s = f
		r = 3
		goto a
	}
	ax = c0
	goto aB
T:
	ay = *(*int32)(unsafe.Add(a, _consts[64]))
	if ay&1 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	c4 = Fn7835(m, ay)
	a = m.M
	b = m.StepsLeft
	bg = c4
aD:
	P = base.B2i32(bg != W)
	goto U
aC:
	bg = ay<<8 | 14
	goto aD
V:
	if P != 0 {
		i = d
		Q = W
		T = f
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	b4 = float64(1e+06)
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	bh = base.B2i32(C != 1)
	if bh == 0 {
		goto aE
	}
	b7 = 1000000
	if b7 <= C {
		goto aF
	}
	b8 = C
aG:
	b9 = 1000000
	if C <= b9 {
		goto aH
	}
	ca = C
aI:
	a0 = ca
	a1 = b8
	cb = a0
	A = a1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = base.I64_rem_s(cb, A)
	if cc != 0 {
		a0 = A
		a1 = cc
		cb = a0
		A = a1
		goto aJ
	}
	bi = base.B2i32(A == 1)
	if A == 1 {
		az = bi
		a2 = C
		aV = b4
		goto g
	}
	fN = base.I64_div_s(int64(1000000), A)
	*(*int64)(unsafe.Add(a, uint32(c))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(e)))
	cd = base.I64_div_s(fO, A)
	*(*int64)(unsafe.Add(a, uint32(e))) = cd
	fP = *(*int64)(unsafe.Add(a, uint32(c)))
	az = bi
	a2 = cd
	aV = base.F64_convert_i64_s(fP)
g:
	fQ = *(*int64)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = bj
	aA = az
	S = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(fQ), float64(1e+09)), base.F64_convert_i32_s(bj)), aV), base.F64_convert_i64_s(a2))
	goto W
aE:
	az = bh
	a2 = 1
	aV = b4
	goto g
aF:
	b8 = b7
	goto aG
aH:
	ca = b9
	goto aI
X:
	Y = 0
	c7 = m.G1
	if c7 == 2 {
		goto aK
	}
	aW = S
	bk = Y
	bl = Y
	bm = Y
aL:
	df = m.G1
	if df == 2 {
		goto aM
	}
	aB = Y
aN:
	dm = m.G1
	if dm == 0 {
		goto aO
	}
	aa = bk
	ab = bl
	aD = bm
aP:
	dp = m.G1
	bo = 0
	if base.B2i32(dp == bo)|base.B2i32(aB == bo) != 0 {
		goto aQ
	}
	h = aa
aR:
	ds = m.G1
	if ds == 0 {
		goto aS
	}
	aE = ab
aT:
	dt = m.G1
	if dt == 0 {
		goto aU
	}
aV:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(aB == 1) != 0 {
		goto aW
	}
c:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		n = X
		o = c
		p = aA
		q = P
		s = S
		r = 4
		goto a
	}
	aF = bt
	goto Y
aK:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 20
	db = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(db)))
	fJ = *(*float64)(unsafe.Add(a, uint32(Z)))
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aW = fJ
	bk = de
	bl = dc
	bm = dd
	goto aL
i:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bs
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = aW
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aD
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	bt = 0
	goto h
aM:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aB = dl
	goto aN
aO:
	dn = m.G0
	aC = dn - 16
	m.G0 = aC
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bn
	do = *(*int32)(unsafe.Add(a, _consts[65]))
	aa = bn
	ab = do
	aD = aC
	goto aP
aQ:
	m.StepsLeft = b - 1
	dq = Fn4356(m, aa, ab, 4, 20)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bq = aa
		br = ab
		bs = 0
		goto i
	}
	h = dq
	goto aR
aS:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aW
	aE = base.B2i32(h == 0)
	goto aT
aU:
	if aE != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if du&8 != 0 {
		goto c
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn8322(m, h)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dw = m.G1
	if dw == bp {
		bq = h
		br = aE
		bs = bp
		goto i
	}
	goto c
aX:
	m.G0 = aD + 16
	bt = h
	goto h
aa:
	aG = *(*int32)(unsafe.Add(a, _consts[66]))
	if aG&1 != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	dK = Fn7835(m, aG)
	a = m.M
	b = m.StepsLeft
	bu = dK
aZ:
	u = base.B2i32(bu != Q)
	goto ab
aY:
	bu = aG<<8 | 14
	goto aZ
ac:
	if u != 0 {
		B = Q
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto ad
ae:
	dN = m.G1
	if dN == 2 {
		goto a0
	}
	ad = i
	b5 = b3
a1:
	dT = m.G1
	if dT == 2 {
		goto a2
	}
	bw = V
a3:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
	aH = ad
	aX = b5
a5:
	d1 = m.G1
	by = 0
	if base.B2i32(d1 == by)|base.B2i32(bw == by) != 0 {
		goto a6
	}
	bJ = aH
a7:
	eD = m.G1
	if eD == 0 {
		bL = bJ
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eN = m.G1
	if eN == 1 {
		n = i
		o = c
		p = Q
		q = u
		s = T
		r = 5
		goto a
	}
	aM = bL
	goto af
a0:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bv)))
	fK = *(*float64)(unsafe.Add(a, uint32(bv)+4))
	ad = dS
	b5 = fK
	goto a1
a8:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aH
	*(*float64)(unsafe.Add(a, uint32(bK)+4)) = aX
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	bL = 0
	goto j
a2:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bw = dZ
	goto a3
a4:
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	if D == 1 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	if U == 1 {
		goto f
	}
	if D < U {
		goto a9
	}
	ce = U
ba:
	if U < D {
		goto bb
	}
	cf = U
bc:
	a3 = cf
	a4 = ce
	cg = a3
	E = a4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = base.I64_rem_s(cg, E)
	if ch != 0 {
		a3 = E
		a4 = ch
		cg = a3
		E = a4
		goto bd
	}
	if E == 1 {
		goto f
	}
	fR = base.I64_div_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(c))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(e)))
	fT = base.I64_div_s(fS, E)
	*(*int64)(unsafe.Add(a, uint32(e))) = fT
f:
	fU = *(*int64)(unsafe.Add(a, uint32(ad)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	fV = *(*int64)(unsafe.Add(a, uint32(c)))
	fW = *(*int64)(unsafe.Add(a, uint32(e)))
	aH = bx
	aX = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(fU), float64(1e+09)), base.F64_convert_i32_s(bx)), base.F64_convert_i64_s(fV)), base.F64_convert_i64_s(fW))
	goto a5
a9:
	ce = D
	goto ba
bb:
	cf = D
	goto bc
a6:
	ae = 0
	d2 = m.G1
	if d2 == 2 {
		goto be
	}
	aY = aX
	bz = ae
	bA = ae
	bB = ae
bf:
	ea = m.G1
	if ea == 2 {
		goto bg
	}
	aI = ae
bh:
	eh = m.G1
	if eh == 0 {
		goto bi
	}
	ag = bz
	ah = bA
	aK = bB
bj:
	ek = m.G1
	bD = 0
	if base.B2i32(ek == bD)|base.B2i32(aI == bD) != 0 {
		goto bk
	}
	j = ag
bl:
	en = m.G1
	if en == 0 {
		goto bm
	}
	aL = ah
bn:
	eo = m.G1
	if eo == 0 {
		goto bo
	}
bp:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aI == 1) != 0 {
		goto bq
	}
d:
	es = m.G1
	if es == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eC = m.G1
	if eC == 1 {
		goto a8
	}
	bJ = bI
	goto a7
be:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d6)))
	fL = *(*float64)(unsafe.Add(a, uint32(af)))
	d7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	aY = fL
	bz = d9
	bA = d7
	bB = d8
	goto bf
l:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bH
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*float64)(unsafe.Add(a, uint32(ai))) = aY
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = aK
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 20
	bI = 0
	goto k
bg:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aI = eg
	goto bh
bi:
	ei = m.G0
	aJ = ei - 16
	m.G0 = aJ
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bC
	ej = *(*int32)(unsafe.Add(a, _consts[65]))
	ag = bC
	ah = ej
	aK = aJ
	goto bj
bk:
	m.StepsLeft = b - 1
	el = Fn4356(m, ag, ah, 4, 20)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bF = ag
		bG = ah
		bH = 0
		goto l
	}
	j = el
	goto bl
bm:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aY
	aL = base.B2i32(j == 0)
	goto bn
bo:
	if aL != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ep&8 != 0 {
		goto d
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn8322(m, j)
	a = m.M
	b = m.StepsLeft
	bE = 1
	er = m.G1
	if er == bE {
		bF = j
		bG = aL
		bH = bE
		goto l
	}
	goto d
br:
	m.G0 = aK + 16
	bI = j
	goto k
ah:
	if B != 2 {
		goto bs
	}
	bN = c
bt:
	fX = *(*int64)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	fY = *(*int64)(unsafe.Add(a, uint32(e)))
	aN = bO
	aO = bN
	ao = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i64_s(fX), float64(1e+09)), base.F64_convert_i32_s(bO)), base.F64_convert_i64_s(fY))
	goto ai
bs:
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	if R&1 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	eQ = Fn7835(m, R)
	a = m.M
	b = m.StepsLeft
	bM = eQ
bv:
	if bM != B {
		b0 = i
		b1 = R
		aT = B
		b2 = u
		b6 = T
		goto am
	}
	bN = R
	goto bt
bu:
	bM = R<<8 | 14
	goto bv
aj:
	aj = 0
	eS = m.G1
	if eS == 2 {
		goto bw
	}
	aZ = ao
	bP = aj
	bQ = aj
	bR = aj
bx:
	e0 = m.G1
	if e0 == 2 {
		goto by
	}
	aP = aj
bz:
	e7 = m.G1
	if e7 == 0 {
		goto bA
	}
	al = bP
	am = bQ
	aR = bR
bB:
	fa = m.G1
	bT = 0
	if base.B2i32(fa == bT)|base.B2i32(aP == bT) != 0 {
		goto bC
	}
	k = al
bD:
	fd = m.G1
	if fd == 0 {
		goto bE
	}
	aS = am
bF:
	fe = m.G1
	if fe == 0 {
		goto bG
	}
bH:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aP == 1) != 0 {
		goto bI
	}
e:
	fi = m.G1
	if fi == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G1
	if fs == 1 {
		n = aN
		o = aO
		p = B
		q = u
		s = ao
		r = 6
		goto a
	}
	bZ = bY
	goto ak
bw:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 20
	eW = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eW)))
	fM = *(*float64)(unsafe.Add(a, uint32(ak)))
	eX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	aZ = fM
	bP = eZ
	bQ = eX
	bR = eY
	goto bx
n:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bX
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*float64)(unsafe.Add(a, uint32(an))) = aZ
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aR
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
	bY = 0
	goto m
by:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aP = e6
	goto bz
bA:
	e8 = m.G0
	aQ = e8 - 16
	m.G0 = aQ
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bS
	e9 = *(*int32)(unsafe.Add(a, _consts[65]))
	al = bS
	am = e9
	aR = aQ
	goto bB
bC:
	m.StepsLeft = b - 1
	fb = Fn4356(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bV = al
		bW = am
		bX = 0
		goto n
	}
	k = fb
	goto bD
bE:
	*(*float64)(unsafe.Add(a, uint32(k+12))) = aZ
	aS = base.B2i32(k == 0)
	goto bF
bG:
	if aS != 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ff&8 != 0 {
		goto e
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn8322(m, k)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fh = m.G1
	if fh == bU {
		bV = k
		bW = aS
		bX = bU
		goto n
	}
	goto e
bJ:
	m.G0 = aR + 16
	bY = k
	goto m
al:
	m.G0 = H + 16
	m.StepsLeft = b
	return l
an:
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	fv = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = fv
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3887(m, aU, 16992761, H)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = aU
		o = b1
		p = aT
		q = b2
		s = b6
		r = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, el, em, en, eo, ep, k, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, Y, f, br, cp, bs, cq, ay, az, bt, bu, bv, aA int32
	var aB, eD, eE, eF, eG, eH, eI, eJ, w, eK, cr, bw, bx, by, e, eL int32
	var eM, cs, ct, aC, eN, cu, cv, eO, eP, bz, aD, bA, h, i, v, eQ int32
	var cw, t, g, x, aE, Z, bB, L, eR, eS, aF, eT, cx, eU, eV, j int32
	var eW, aG, eX, aH, eY, aI, eZ, y, aJ, N, e0, bC, e1, e2, e3, e4 int32
	var e5, aa, e6, e7, e8, e9, fa, fb, P, aK, bD, aL, cy, cz, fc, fd int32
	var fe, ff, fg, fh, fi, cA, fj, fk, cB, aM, l, fl, cC, cD, fm, cE int32
	var bE, bF, bG, fn, cF, fo, fp, bH, fq, fr, fs, bI, ft, fu, fv, fw int32
	var fx, fy, fz, ab, fA, fB, fC, cG, cH, fD, cI, fE, aN, aO, fF, bJ int32
	var fG, fH, fI, fJ, fK, ac, fL, fM, fN, fO, fP, fQ, Q, aP, bK, aQ int32
	var cJ, cK, fR, fS, fT, fU, fV, fW, fX, cL, fY, fZ, cM, aR, n, f0 int32
	var cN, cO, f1, cP, bL, bM, bN, f2, cQ, f3, f4, bO, f5, f6, f7, bP int32
	var f8, f9, ga, gb, gc, gd, ge, ad, gf, gg, gh, cR, gi, cS, gj, aS int32
	var ae, gk, bQ, gl, gm, gn, gp, gq, af, gr, gs, gt, gu, gv, gw, R int32
	var aT, bR, aU, cT, cU, gx, gy, gz, gA, gB, gC, gD, cV, gE, gF, cW int32
	var aV, o, gG, cX, cY, gH, cZ, bS, bT, bU, gI, c0, gJ, gK, bV, gL int32
	var gM, gN, bW, gO, gP, gQ, gR, gS, gT, gU, ag, gV, gW, gX, c1, gY int32
	var aW, gZ, c2, aX, aY, g0, bX, g1, g2, g3, g4, g5, ah, g6, g7, g8 int32
	var g9, ha, hb, S, aZ, bY, a0, c3, c4, hc, hd, he, hf, hg, hh, hi int32
	var c5, hj, hk, c6, a1, p, hl, c7, c8, hm, c9, bZ, b0, b1, hn, da int32
	var ho, hp, b2, hq, hr, hs, b3, ht, hu, hv, hw, hx, hy, hz, ai, hA int32
	var hB, hC, db, hD, dc, hE, aj, T, a2, b4, U, hF, b5, aq, a3, ak int32
	var hG, b6, hH, hI, hJ, hK, hL, al, hM, hN, hO, hP, hQ, hR, V, a4 int32
	var b7, a5, dd, de, hS, hT, hU, hV, hW, hX, hY, df, hZ, h0, dg, a6 int32
	var q, h1, dh, di, h2, dj, b8, b9, ca, h3, dk, h4, h5, cb, h6, h7 int32
	var h8, cc, h9, ia, ib, ic, id, ie, ig, am, ih, ii, ij, dl, ik, a7 int32
	var il, a8, ar, im, cd, in, io, ip, iq, ir, an, is, it, iu, iv, iw int32
	var ix, W, a9, ce, ba, dm, dn, iy, iz, iA, iB, iC, iD, iE, do, iF int32
	var iG, dp, bb, r, iH, dq, dr, iI, ds, cf, cg, ch, iJ, dt, iK, iL int32
	var ci, iM, iN, iO, cj, iP, iQ, iR, iS, iT, iU, iV, ao, iW, iX, iY int32
	var du, iZ, dv, i0, bc, ck, dw, dx, dy, i1, dz, dA, dB, cl, as, at int32
	var au, X, i2, i3, dC, i4, bd, dD, dE, i5, i6, i7, dF, be, i8, dG int32
	var dH, dI, dJ, av, bf, bg, bh, bi, bj, i9, bk, dK, dL, dM, dN, dO int32
	var dP, ja, bl, dQ, bm, dR, dS, dT, dU, aw, dV, dW, dX, dY, dZ, cm int32
	var jb, d0, c, O, ap, cn, d1, d2, bn, jc, jd, d3, je, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, jf, eh, ei, b, co, bo int32
	var bp, jg, ej, jh, ji, jj, ax, jk, bq, jl, jm, ek, jn, z, A, B int32
	var C, D, E, F, G, H, I, J, K, jo, jp, jq, jr, js, jt, s int32
	var ju, jv, jw int32
	u = 0
	el = m.G1
	if el == 2 {
		goto v
	}
	Y = l0
	f = l1
	br = l2
	cp = u
	bs = u
	cq = u
	ay = u
	az = u
	bt = u
	bu = u
	bv = u
	aA = u
	aB = u
w:
	eD = m.G1
	if eD == 2 {
		goto x
	}
	w = u
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	bx = br
	by = cp
	e = cq
A:
	eL = m.G1
	if eL == 0 {
		goto B
	}
	bz = bx
	aD = by
	bA = bs
	h = bt
	i = bu
	v = bv
C:
	eQ = m.G1
	if eQ == 0 {
		goto D
	}
	cw = aD
	t = aB
E:
	g = bz
	x = cw
	aE = bA
	Z = ay
	bB = az
	L = aA
F:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eR = m.G1
	if eR == 0 {
		goto G
	}
	aF = bB
H:
	eT = m.G1
	cx = 0
	if base.B2i32(eT == cx)|base.B2i32(w == cx) != 0 {
		goto I
	}
	j = aE
J:
	eW = m.G1
	if eW != 0 {
		goto K
	}
	aG = base.B2i32(uint32(j) < 128)
L:
	eX = m.G1
	if eX == 0 {
		goto M
	}
	aH = aG
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	y = x
	aJ = Z
	N = aH
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(w == 1) != 0 {
		goto Q
	}
	cI = aJ
R:
	fE = m.G1
	if fE == 0 {
		goto S
	}
	aN = cI
	aO = L
T:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(w == 2) != 0 {
		goto U
	}
	cS = aN
V:
	gj = m.G1
	if gj == 0 {
		goto W
	}
	aS = cS
	ae = aO
X:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(w == 3) != 0 {
		goto Y
	}
	aW = aS
Z:
	gZ = m.G1
	if gZ == 0 {
		goto aa
	}
	aX = y
	aY = j
ab:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(w == 4) != 0 {
		goto ac
	}
	dc = aX
ad:
	hE = m.G1
	if hE == 0 {
		cl = aY
		as = aW
		at = N
		au = ae
		X = N
		goto d
	}
	aj = dc
	T = aY
	a2 = aW
	b4 = N
	U = ae
e:
	hF = m.G1
	if hF == 0 {
		goto ae
	}
	aq = aj
	a3 = a2
	ak = b4
af:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(w == 5) != 0 {
		goto ag
	}
	a7 = a3
ah:
	il = m.G1
	if il == 0 {
		goto ai
	}
	a8 = aq
	ar = T
aj:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(w == 6) != 0 {
		goto ak
	}
	dv = a8
al:
	i0 = m.G1
	if i0 == 0 {
		cl = ar
		as = a7
		at = ak
		au = U
		X = ak
		goto d
	}
	bc = dv
	ck = ar
	dw = a7
	dx = ak
	dy = U
am:
	i1 = m.G1
	if i1 != 0 {
		goto an
	}
	dz = e + 96 + bc
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(ck)
	dA = dz
	dB = bc + 1
ao:
	cl = ck
	as = dw
	at = dA
	au = dy
	X = dB
d:
	i2 = m.G1
	i3 = m.G1
	if i3 != 0 {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i+8)))
	i4 = *(*int32)(unsafe.Add(a, uint32(v)))
	bd = dC
	dD = base.B2i32(dC == i4)
aq:
	if dD != 0 {
		goto ar
	}
	dE = 1
as:
	if dE != 0 {
		goto at
	}
	be = bd
au:
	i8 = m.G1
	if i8 == 0 {
		goto av
	}
	dI = g
	dJ = at
aw:
	av = dI
	bf = X
	bg = be
	bh = as
	bi = dJ
	bj = au
f:
	i9 = m.G1
	if i9 == 0 {
		dU = av
		aw = bf
		dV = bg
		dW = bh
		dX = bi
		dY = bj
		dZ = t
		cm = base.B2i32(uint32(av) < uint32(h))
		goto ax
	}
	bk = av
	dK = bf
	dL = bg
	dM = bh
	dN = bi
	dO = bj
	dP = t
ay:
	ja = m.G1
	if ja != 0 {
		goto az
	}
	bl = h - bk
	dQ = 47
	if bl < dQ {
		goto aA
	}
	bm = dQ
aB:
	if bm != 0 {
		goto aC
	}
aD:
	dR = bm
	dS = bl
	dT = base.B2i32(47 < bl)
aE:
	dU = bk
	aw = dR
	dV = dS
	dW = dM
	dX = dN
	dY = dO
	dZ = dP
	cm = dT
ax:
	jb = m.G1
	if jb == 0 {
		goto aF
	}
	d7 = dU
	d8 = aw
	d9 = dV
	ea = dW
	eb = dX
	ec = h
	ed = i
	ee = cm
	ef = dY
	eg = dZ
aG:
	jf = m.G1
	if jf == 0 {
		goto aH
	}
	co = f
	bo = d7
	bp = d9
aI:
	jg = m.G1
	if co != 0 {
		goto aJ
	}
	ej = 1
aK:
	if ej == 0 {
		bq = bo
		goto g
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(w == 8) != 0 {
		goto aL
	}
	ax = bo
aM:
	jk = m.G1
	if jk == 0 {
		goto aN
	}
aO:
	bq = ax
g:
	jl = m.G1
	if jl == 0 {
		goto aP
	}
aQ:
	ek = bq
aR:
	jn = m.G1
	if jn == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 52
	ep = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	es = *(*int32)(unsafe.Add(a, uint32(k)+12))
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+40))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eB = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = eq
	f = eC
	br = er
	cp = es
	bs = et
	cq = eu
	ay = ew
	az = ev
	bt = ex
	bu = ey
	bv = eA
	aA = ez
	aB = eB
	goto w
c:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = K
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = J
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 52
	m.StepsLeft = d
	return 0
x:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	w = eJ
	goto y
z:
	cr = m.G0
	bw = cr - 160
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+92)) = br
	bx = base.B2i32(uint32(f+220) < 6)
	by = cr
	e = bw
	goto A
B:
	if bx == 0 {
		goto aT
	}
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cs + ct
	aC = *(*int32)(unsafe.Add(a, uint32(cs)))
	eN = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	cv = cu + 12
	eO = *(*int32)(unsafe.Add(a, uint32(cv)))
	eP = *(*int32)(unsafe.Add(a, uint32(aC+ct)))
	bz = eP
	aD = base.B2i32(eO < 2)
	bA = aC
	h = eN
	i = cu
	v = cv
	goto C
aT:
	eM = base.B2i32(f != -223)
	if f != -223 {
		d7 = eM
		d8 = by
		d9 = bs
		ea = ay
		eb = az
		ec = bt
		ed = bu
		ee = bv
		ef = aA
		eg = aB
		goto aG
	}
	goto aU
D:
	if aD != 0 {
		bk = bz
		dK = aD
		dL = bA
		dM = ay
		dN = az
		dO = aA
		dP = aB
		goto ay
	}
	cw = 0
	t = i + 20
	goto E
G:
	if uint32(h) <= uint32(g) {
		av = g
		bf = x
		bg = aE
		bh = Z
		bi = bB
		bj = L
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = eS
	goto H
I:
	m.StepsLeft = d - 1
	eU = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, g, h, i)
	a = m.M
	d = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		z = f
		A = g
		B = x
		C = aE
		D = Z
		E = aF
		F = h
		G = i
		H = v
		I = L
		J = t
		K = 0
		goto c
	}
	j = eU
	goto J
K:
	aG = aF
	goto L
M:
	if aG != 0 {
		bc = x
		ck = j
		dw = Z
		dx = aG
		dy = L
		goto am
	}
	aH = base.B2i32(uint32(j) < 65536)
	goto N
O:
	if aH != 0 {
		aj = x
		T = j
		a2 = Z
		b4 = aH
		U = L
		goto e
	}
	aI = x + 10
	eZ = base.B2i32(47 < aI)
	if 47 < aI {
		aj = x
		T = j
		a2 = eZ
		b4 = aI
		U = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = int32(uint32(j) >> 24)
	y = e + 96 + x
	aJ = e + 48
	N = aI
	goto P
Q:
	bC = 0
	e1 = m.G1
	if e1 == 2 {
		goto aV
	}
	P = y
	aK = 5
	bD = 16782940
	aL = aJ
	cy = bC
	cz = bC
aW:
	fc = m.G1
	if fc == 2 {
		goto aX
	}
	cA = bC
aY:
	fj = m.G1
	if fj == 0 {
		goto aZ
	}
	aM = cy
	l = cz
a0:
	fl = m.G1
	if fl == 0 {
		goto a1
	}
	bF = aK
	bG = aM
a2:
	fn = m.G1
	cF = 0
	if base.B2i32(fn == cF)|base.B2i32(cA == cF) != 0 {
		goto a3
	}
	bH = bG
a4:
	fq = m.G1
	if fq == 0 {
		goto a5
	}
a6:
	bI = bH
h:
	ft = m.G1
	if ft == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cH = 1
	fD = m.G1
	if fD == cH {
		z = f
		A = g
		B = y
		C = j
		D = aJ
		E = N
		F = h
		G = i
		H = v
		I = L
		J = t
		K = cH
		goto c
	}
	cI = cG
	goto R
aV:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	P = e6
	aK = e7
	bD = e8
	aL = e9
	cy = fb
	cz = fa
	goto aW
a8:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = P
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	cG = 0
	goto i
aX:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cA = fi
	goto aY
aZ:
	fk = m.G0
	cB = fk - 32
	m.G0 = cB
	aM = base.B2i32(P == 0)
	l = cB
	goto a0
a1:
	if aM == 0 {
		goto a9
	}
	cD = aM
ba:
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	fm = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(fm)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4072
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cE
	if P != 0 {
		goto bb
	}
	bE = cE
bc:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bE
	bF = l + 4
	bG = cD
	goto a2
a9:
	cC = -1
	if aK <= 0 {
		bI = cC
		goto h
	}
	cD = cC
	goto ba
bb:
	bE = aK - 1
	goto bc
a3:
	m.StepsLeft = d - 1
	fo = Fn7333(m, bF, bD, aL)
	a = m.M
	d = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto a8
	}
	bH = fo
	goto a4
a5:
	if P == 0 {
		bI = bH
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(fs)
	goto a6
a7:
	m.G0 = l + 32
	cG = bI
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(j)>>16) & 255
	aN = y + 4
	aO = e + 32
	goto T
U:
	bJ = 0
	fG = m.G1
	if fG == 2 {
		goto bd
	}
	Q = aN
	aP = 3
	bK = 16782969
	aQ = aO
	cJ = bJ
	cK = bJ
be:
	fR = m.G1
	if fR == 2 {
		goto bf
	}
	cL = bJ
bg:
	fY = m.G1
	if fY == 0 {
		goto bh
	}
	aR = cJ
	n = cK
bi:
	f0 = m.G1
	if f0 == 0 {
		goto bj
	}
	bM = aP
	bN = aR
bk:
	f2 = m.G1
	cQ = 0
	if base.B2i32(f2 == cQ)|base.B2i32(cL == cQ) != 0 {
		goto bl
	}
	bO = bN
bm:
	f5 = m.G1
	if f5 == 0 {
		goto bn
	}
bo:
	bP = bO
j:
	f8 = m.G1
	if f8 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gi = m.G1
	if gi == 1 {
		z = f
		A = g
		B = y
		C = j
		D = aN
		E = N
		F = h
		G = i
		H = v
		I = aO
		J = t
		K = 2
		goto c
	}
	cS = cR
	goto V
bd:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 24
	fK = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(ac)))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	Q = fL
	aP = fM
	bK = fN
	aQ = fO
	cJ = fQ
	cK = fP
	goto be
bq:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Q
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bN
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	cR = 0
	goto k
bf:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cL = fX
	goto bg
bh:
	fZ = m.G0
	cM = fZ - 32
	m.G0 = cM
	aR = base.B2i32(Q == 0)
	n = cM
	goto bi
bj:
	if aR == 0 {
		goto br
	}
	cO = aR
bs:
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	f1 = 520
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(f1)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4072
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cP
	if Q != 0 {
		goto bt
	}
	bL = cP
bu:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bL
	bM = n + 4
	bN = cO
	goto bk
br:
	cN = -1
	if aP <= 0 {
		bP = cN
		goto j
	}
	cO = cN
	goto bs
bt:
	bL = aP - 1
	goto bu
bl:
	m.StepsLeft = d - 1
	f3 = Fn7333(m, bM, bK, aQ)
	a = m.M
	d = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bq
	}
	bO = f3
	goto bm
bn:
	if Q == 0 {
		bP = bO
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(f6))) = uint8(f7)
	goto bo
bp:
	m.G0 = n + 32
	cR = bP
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = int32(uint32(j)>>8) & 255
	aS = y + 6
	ae = e + 16
	goto X
Y:
	bQ = 0
	gl = m.G1
	if gl == 2 {
		goto bv
	}
	R = aS
	aT = 3
	bR = 16782969
	aU = ae
	cT = bQ
	cU = bQ
bw:
	gx = m.G1
	if gx == 2 {
		goto bx
	}
	cV = bQ
by:
	gE = m.G1
	if gE == 0 {
		goto bz
	}
	aV = cT
	o = cU
bA:
	gG = m.G1
	if gG == 0 {
		goto bB
	}
	bT = aT
	bU = aV
bC:
	gI = m.G1
	c0 = 0
	if base.B2i32(gI == c0)|base.B2i32(cV == c0) != 0 {
		goto bD
	}
	bV = bU
bE:
	gL = m.G1
	if gL == 0 {
		goto bF
	}
bG:
	bW = bV
l:
	gO = m.G1
	if gO == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gY = m.G1
	if gY == 1 {
		z = f
		A = g
		B = y
		C = j
		D = aS
		E = N
		F = h
		G = i
		H = v
		I = ae
		J = t
		K = 3
		goto c
	}
	aW = c1
	goto Z
bv:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 24
	gq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(af)))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+20))
	R = gr
	aT = gs
	bR = gt
	aU = gu
	cT = gw
	cU = gv
	goto bw
bI:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = R
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = bU
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 24
	c1 = 0
	goto m
bx:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cV = gD
	goto by
bz:
	gF = m.G0
	cW = gF - 32
	m.G0 = cW
	aV = base.B2i32(R == 0)
	o = cW
	goto bA
bB:
	if aV == 0 {
		goto bJ
	}
	cY = aV
bK:
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	gH = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(gH)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4072
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cZ
	if R != 0 {
		goto bL
	}
	bS = cZ
bM:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bS
	bT = o + 4
	bU = cY
	goto bC
bJ:
	cX = -1
	if aT <= 0 {
		bW = cX
		goto l
	}
	cY = cX
	goto bK
bL:
	bS = aT - 1
	goto bM
bD:
	m.StepsLeft = d - 1
	gJ = Fn7333(m, bT, bR, aU)
	a = m.M
	d = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bI
	}
	bV = gJ
	goto bE
bF:
	if R == 0 {
		bW = bV
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(gN)
	goto bG
bH:
	m.G0 = o + 32
	c1 = bW
	goto m
aa:
	c2 = j & 255
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	aX = y + 8
	aY = c2
	goto ab
ac:
	bX = 0
	g1 = m.G1
	if g1 == 2 {
		goto bN
	}
	S = aX
	aZ = 3
	bY = 16782969
	a0 = e
	c3 = bX
	c4 = bX
bO:
	hc = m.G1
	if hc == 2 {
		goto bP
	}
	c5 = bX
bQ:
	hj = m.G1
	if hj == 0 {
		goto bR
	}
	a1 = c3
	p = c4
bS:
	hl = m.G1
	if hl == 0 {
		goto bT
	}
	b0 = aZ
	b1 = a1
bU:
	hn = m.G1
	da = 0
	if base.B2i32(hn == da)|base.B2i32(c5 == da) != 0 {
		goto bV
	}
	b2 = b1
bW:
	hq = m.G1
	if hq == 0 {
		goto bX
	}
bY:
	b3 = b2
n:
	ht = m.G1
	if ht == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hD = m.G1
	if hD == 1 {
		z = f
		A = g
		B = aX
		C = aY
		D = aW
		E = N
		F = h
		G = i
		H = v
		I = ae
		J = t
		K = 4
		goto c
	}
	dc = db
	goto ad
bN:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 24
	g5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	S = g6
	aZ = g7
	bY = g8
	a0 = g9
	c3 = hb
	c4 = ha
	goto bO
b0:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = S
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = b1
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 24
	db = 0
	goto o
bP:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	c5 = hi
	goto bQ
bR:
	hk = m.G0
	c6 = hk - 32
	m.G0 = c6
	a1 = base.B2i32(S == 0)
	p = c6
	goto bS
bT:
	if a1 == 0 {
		goto b1
	}
	c8 = a1
b2:
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = S
	hm = 520
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 4072
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c9
	if S != 0 {
		goto b3
	}
	bZ = c9
b4:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bZ
	b0 = p + 4
	b1 = c8
	goto bU
b1:
	c7 = -1
	if aZ <= 0 {
		b3 = c7
		goto n
	}
	c8 = c7
	goto b2
b3:
	bZ = aZ - 1
	goto b4
bV:
	m.StepsLeft = d - 1
	ho = Fn7333(m, b0, bY, a0)
	a = m.M
	d = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto b0
	}
	b2 = ho
	goto bW
bX:
	if S == 0 {
		b3 = b2
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(hr))) = uint8(hs)
	goto bY
bZ:
	m.G0 = p + 32
	db = b3
	goto o
ae:
	b5 = aj + 6
	if 47 < b5 {
		av = g
		bf = aj
		bg = T
		bh = a2
		bi = b5
		bj = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = int32(uint32(T)>>8) & 255
	aq = e + 96 + aj
	a3 = e + 80
	ak = b5
	goto af
ag:
	b6 = 0
	hH = m.G1
	if hH == 2 {
		goto b5
	}
	V = aq
	a4 = 5
	b7 = 16782940
	a5 = a3
	dd = b6
	de = b6
b6:
	hS = m.G1
	if hS == 2 {
		goto b7
	}
	df = b6
b8:
	hZ = m.G1
	if hZ == 0 {
		goto b9
	}
	a6 = dd
	q = de
ca:
	h1 = m.G1
	if h1 == 0 {
		goto cb
	}
	b9 = a4
	ca = a6
cc:
	h3 = m.G1
	dk = 0
	if base.B2i32(h3 == dk)|base.B2i32(df == dk) != 0 {
		goto cd
	}
	cb = ca
ce:
	h6 = m.G1
	if h6 == 0 {
		goto cf
	}
cg:
	cc = cb
p:
	h9 = m.G1
	if h9 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ik = m.G1
	if ik == 1 {
		z = f
		A = g
		B = aq
		C = T
		D = a3
		E = ak
		F = h
		G = i
		H = v
		I = U
		J = t
		K = 5
		goto c
	}
	a7 = dl
	goto ah
b5:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 24
	hL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(al)))
	hN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(al)+20))
	V = hM
	a4 = hN
	b7 = hO
	a5 = hP
	dd = hR
	de = hQ
	goto b6
ci:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = 0
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(am))) = V
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = ca
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 24
	dl = 0
	goto q
b7:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	df = hY
	goto b8
b9:
	h0 = m.G0
	dg = h0 - 32
	m.G0 = dg
	a6 = base.B2i32(V == 0)
	q = dg
	goto ca
cb:
	if a6 == 0 {
		goto cj
	}
	di = a6
ck:
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = V
	h2 = 520
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(h2)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 4072
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dj
	if V != 0 {
		goto cl
	}
	b8 = dj
cm:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b8
	b9 = q + 4
	ca = di
	goto cc
cj:
	dh = -1
	if a4 <= 0 {
		cc = dh
		goto p
	}
	di = dh
	goto ck
cl:
	b8 = a4 - 1
	goto cm
cd:
	m.StepsLeft = d - 1
	h4 = Fn7333(m, b9, b7, a5)
	a = m.M
	d = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto ci
	}
	cb = h4
	goto ce
cf:
	if V == 0 {
		cc = cb
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h7))) = uint8(h8)
	goto cg
ch:
	m.G0 = q + 32
	dl = cc
	goto q
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T & 255
	a8 = aq + 4
	ar = e - -64
	goto aj
ak:
	cd = 0
	in = m.G1
	if in == 2 {
		goto cn
	}
	W = a8
	a9 = 3
	ce = 16782969
	ba = ar
	dm = cd
	dn = cd
co:
	iy = m.G1
	if iy == 2 {
		goto cp
	}
	do = cd
cq:
	iF = m.G1
	if iF == 0 {
		goto cr
	}
	bb = dm
	r = dn
cs:
	iH = m.G1
	if iH == 0 {
		goto ct
	}
	cg = a9
	ch = bb
cu:
	iJ = m.G1
	dt = 0
	if base.B2i32(iJ == dt)|base.B2i32(do == dt) != 0 {
		goto cv
	}
	ci = ch
cw:
	iM = m.G1
	if iM == 0 {
		goto cx
	}
cy:
	cj = ci
r:
	iP = m.G1
	if iP == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iZ = m.G1
	if iZ == 1 {
		z = f
		A = g
		B = a8
		C = ar
		D = a7
		E = ak
		F = h
		G = i
		H = v
		I = U
		J = t
		K = 6
		goto c
	}
	dv = du
	goto al
cn:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 24
	ir = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(an)))
	it = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(an)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(an)+20))
	W = is
	a9 = it
	ce = iu
	ba = iv
	dm = ix
	dn = iw
	goto co
cA:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = W
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ch
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 24
	du = 0
	goto s
cp:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	do = iE
	goto cq
cr:
	iG = m.G0
	dp = iG - 32
	m.G0 = dp
	bb = base.B2i32(W == 0)
	r = dp
	goto cs
ct:
	if bb == 0 {
		goto cB
	}
	dr = bb
cC:
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	iI = 520
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(iI)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4072
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ds
	if W != 0 {
		goto cD
	}
	cf = ds
cE:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cf
	cg = r + 4
	ch = dr
	goto cu
cB:
	dq = -1
	if a9 <= 0 {
		cj = dq
		goto r
	}
	dr = dq
	goto cC
cD:
	cf = a9 - 1
	goto cE
cv:
	m.StepsLeft = d - 1
	iK = Fn7333(m, cg, ce, ba)
	a = m.M
	d = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto cA
	}
	ci = iK
	goto cw
cx:
	if W == 0 {
		cj = ci
		goto r
	}
	iN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(iO)
	goto cy
cz:
	m.G0 = r + 32
	du = cj
	goto s
an:
	dA = dx
	dB = bc
	goto ao
ap:
	bd = cl
	dD = at
	goto aq
ar:
	dE = i2
	goto as
at:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(w == 7) != 0 {
		goto cF
	}
	dF = bd
cG:
	be = dF
	goto au
cF:
	m.StepsLeft = d - 1
	i6 = Fn6993(m, g, h, i)
	a = m.M
	d = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		z = f
		A = g
		B = X
		C = bd
		D = as
		E = at
		F = h
		G = i
		H = v
		I = au
		J = t
		K = 7
		goto c
	}
	dF = i6
	goto cG
av:
	dG = g + be
	dH = base.B2i32(X < 47)
	if X < 47 {
		g = dG
		x = X
		aE = be
		Z = as
		bB = dH
		L = au
		goto F
	}
	dI = dG
	dJ = dH
	goto aw
az:
	dR = dK
	dS = dL
	dT = v
	goto aE
aA:
	bm = bl
	goto aB
aC:
	base.MemoryCopy(m, e+96, bk, bm)
	goto aD
aF:
	if 0 <= f {
		goto cH
	}
	switch f + 403 {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	case 3:
		goto cL
	default:
	case 177:
		goto cM
	case 178:
		goto cN
	case 179:
		goto cO
	case 180:
		goto cP
	case 182:
		goto cQ
	case 183:
		goto cR
	case 184:
		goto cS
	case 185:
		goto cT
	case 186:
		goto cU
	case 187:
		goto cV
	case 188:
		goto cW
	case 189:
		goto cX
	case 191:
		goto cY
	case 192:
		goto cZ
	case 193:
		goto c0
	case 194:
		goto c1
	case 195:
		goto c2
	case 197:
		goto c3
	case 198:
		goto c4
	case 200:
		goto c5
	case 201:
		goto c6
	case 202:
		goto c7
	case 203:
		goto c8
	case 279:
		goto c9
	case 280:
		goto da
	case 281:
		goto db
	case 282:
		goto dc
	case 284:
		goto dd
	case 285:
		goto de
	case 286:
		goto df
	case 287:
		goto dg
	case 289:
		goto dh
	case 290:
		goto di
	case 291:
		goto dj
	case 293:
		goto dk
	case 294:
		goto dl
	case 295:
		goto dm
	case 297:
		goto dn
	case 298:
		goto do
	case 299:
		goto dp
	case 300:
		goto dq
	case 301:
		goto dr
	case 303:
		goto ds
	case 373:
		goto dt
	case 382:
		goto du
	case 387:
		goto dv
	case 388:
		goto dw
	case 389:
		goto dx
	case 390:
		goto dy
	case 391:
		goto dz
	case 392:
		goto dA
	case 397:
		goto dB
	case 398:
		goto dC
	case 401:
		goto dD
	case 402:
		d0 = 16856855
		goto dE
	}
	d0 = 16884301
dE:
	c = d0
a:
	O = Y
	ap = c
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cn != 37 {
		goto dF
	}
	d1 = ap + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if d2 != 110 {
		d4 = d2
		d5 = d1
		goto u
	}
	if aw != 0 {
		goto dG
	}
dH:
	bn = O + aw
	if cm != 0 {
		goto dI
	}
	d3 = bn
dJ:
	O = d3
	ap = ap + 2
	goto t
cH:
	c = 0
	goto a
cI:
	c = 16805357
	goto a
cJ:
	c = 16841255
	goto a
cK:
	c = 16866051
	goto a
cL:
	c = 16865860
	goto a
c0:
	c = 16900229
	goto a
cM:
	c = 16847278
	goto a
cN:
	c = 16853945
	goto a
cO:
	c = 16799142
	goto a
cP:
	c = 16777279
	goto a
cQ:
	c = 16842743
	goto a
cR:
	c = 16848699
	goto a
cS:
	c = 16938291
	goto a
cT:
	c = 16888117
	goto a
cU:
	c = 16888148
	goto a
cV:
	c = 16938235
	goto a
cW:
	c = 16938267
	goto a
cX:
	c = 16777602
	goto a
cY:
	c = 16866026
	goto a
cZ:
	c = 16801537
	goto a
c1:
	c = 16964086
	goto a
c2:
	c = 16876215
	goto a
c3:
	c = 16859199
	goto a
c4:
	c = 16900312
	goto a
c5:
	c = 16803146
	goto a
c6:
	c = 16882023
	goto a
c7:
	c = 16881991
	goto a
c8:
	c = 16830110
	goto a
c9:
	c = 16836833
	goto a
da:
	c = 16777244
	goto a
db:
	c = 16890939
	goto a
dc:
	c = 16873781
	goto a
dd:
	c = 16837524
	goto a
de:
	c = 16831923
	goto a
df:
	c = 16807251
	goto a
dg:
	c = 16807223
	goto a
dh:
	c = 16893320
	goto a
di:
	c = 16899942
	goto a
dj:
	c = 16802909
	goto a
dk:
	c = 16882724
	goto a
dl:
	c = 16782863
	goto a
dm:
	c = 16782891
	goto a
dn:
	c = 16847777
	goto a
do:
	c = 16907924
	goto a
dp:
	c = 16874296
	goto a
dq:
	c = 16802949
	goto a
dr:
	c = 16802892
	goto a
ds:
	c = 16889065
	goto a
dt:
	c = 16790829
	goto a
du:
	c = 16795718
	goto a
dv:
	c = 16825389
	goto a
dw:
	c = 16825366
	goto a
dx:
	c = 16962787
	goto a
dy:
	c = 16962813
	goto a
dz:
	c = 16962748
	goto a
dA:
	c = 16962720
	goto a
dB:
	c = 16962766
	goto a
dC:
	c = 16779131
	goto a
dD:
	c = 16840558
	goto a
u:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(d4)
	d6 = 1
	O = O + d6
	ap = d5 + d6
	goto t
dK:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(je)
	ek = O - Y
	goto aR
dF:
	if cn == 0 {
		goto dK
	}
	d4 = cn
	d5 = ap
	goto u
dG:
	base.MemoryCopy(m, O, e+96, aw)
	goto dH
dI:
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2)) = uint8(jc)
	jd = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(jd)
	d3 = bn + 3
	goto dJ
aH:
	eh = 0
	if eh <= f {
		goto dL
	}
	switch f + 403 {
	case 0:
		goto dM
	case 1:
		goto dN
	case 2:
		goto dO
	case 3:
		goto dP
	default:
	case 177:
		goto dQ
	case 178:
		goto dR
	case 179:
		goto dS
	case 180:
		goto dT
	case 182:
		goto dU
	case 183:
		goto dV
	case 184:
		goto dW
	case 185:
		goto dX
	case 186:
		goto dY
	case 187:
		goto dZ
	case 188:
		goto d0
	case 189:
		goto d1
	case 191:
		goto d2
	case 192:
		goto d3
	case 193:
		goto d4
	case 194:
		goto d5
	case 195:
		goto d6
	case 197:
		goto d7
	case 198:
		goto d8
	case 200:
		goto d9
	case 201:
		goto ea
	case 202:
		goto eb
	case 203:
		goto ec
	case 279:
		goto ed
	case 280:
		goto ee
	case 281:
		goto ef
	case 282:
		goto eg
	case 284:
		goto eh
	case 285:
		goto ei
	case 286:
		goto ej
	case 287:
		goto ek
	case 289:
		goto el
	case 290:
		goto em
	case 291:
		goto en
	case 293:
		goto eo
	case 294:
		goto ep
	case 295:
		goto eq
	case 297:
		goto er
	case 298:
		goto es
	case 299:
		goto et
	case 300:
		goto eu
	case 301:
		goto ev
	case 303:
		goto ew
	case 373:
		goto ex
	case 382:
		goto ey
	case 387:
		goto ez
	case 388:
		goto eA
	case 389:
		goto eB
	case 390:
		goto eC
	case 391:
		goto eD
	case 392:
		goto eE
	case 397:
		goto eF
	case 398:
		goto eG
	case 401:
		goto eH
	case 402:
		ei = 16856855
		goto eI
	}
	ei = 16884301
eI:
	b = ei
b:
	co = base.B2i32(b == 0)
	bo = eh
	bp = b
	goto aI
dL:
	b = 0
	goto b
dM:
	b = 16805357
	goto b
dN:
	b = 16841255
	goto b
dO:
	b = 16866051
	goto b
dP:
	b = 16865860
	goto b
d4:
	b = 16900229
	goto b
dQ:
	b = 16847278
	goto b
dR:
	b = 16853945
	goto b
dS:
	b = 16799142
	goto b
dT:
	b = 16777279
	goto b
dU:
	b = 16842743
	goto b
dV:
	b = 16848699
	goto b
dW:
	b = 16938291
	goto b
dX:
	b = 16888117
	goto b
dY:
	b = 16888148
	goto b
dZ:
	b = 16938235
	goto b
d0:
	b = 16938267
	goto b
d1:
	b = 16777602
	goto b
d2:
	b = 16866026
	goto b
d3:
	b = 16801537
	goto b
d5:
	b = 16964086
	goto b
d6:
	b = 16876215
	goto b
d7:
	b = 16859199
	goto b
d8:
	b = 16900312
	goto b
d9:
	b = 16803146
	goto b
ea:
	b = 16882023
	goto b
eb:
	b = 16881991
	goto b
ec:
	b = 16830110
	goto b
ed:
	b = 16836833
	goto b
ee:
	b = 16777244
	goto b
ef:
	b = 16890939
	goto b
eg:
	b = 16873781
	goto b
eh:
	b = 16837524
	goto b
ei:
	b = 16831923
	goto b
ej:
	b = 16807251
	goto b
ek:
	b = 16807223
	goto b
el:
	b = 16893320
	goto b
em:
	b = 16899942
	goto b
en:
	b = 16802909
	goto b
eo:
	b = 16882724
	goto b
ep:
	b = 16782863
	goto b
eq:
	b = 16782891
	goto b
er:
	b = 16847777
	goto b
es:
	b = 16907924
	goto b
et:
	b = 16874296
	goto b
eu:
	b = 16802949
	goto b
ev:
	b = 16802892
	goto b
ew:
	b = 16889065
	goto b
ex:
	b = 16790829
	goto b
ey:
	b = 16795718
	goto b
ez:
	b = 16825389
	goto b
eA:
	b = 16825366
	goto b
eB:
	b = 16962787
	goto b
eC:
	b = 16962813
	goto b
eD:
	b = 16962748
	goto b
eE:
	b = 16962720
	goto b
eF:
	b = 16962766
	goto b
eG:
	b = 16779131
	goto b
eH:
	b = 16840558
	goto b
aJ:
	ej = jg
	goto aK
aL:
	m.StepsLeft = d - 1
	ji = Fn6999(m, bp)
	a = m.M
	d = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		z = co
		A = bo
		B = d8
		C = bp
		D = ea
		E = eb
		F = ec
		G = ed
		H = ee
		I = ef
		J = eg
		K = 8
		goto c
	}
	ax = ji
	goto aM
aN:
	if ax == 0 {
		bq = ax
		goto g
	}
	base.MemoryCopy(m, Y, bp, ax)
	goto aO
aP:
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+bq))) = uint8(jm)
	goto aQ
aS:
	m.G0 = e + 160
	m.StepsLeft = d
	return ek
}
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bM, bN, bO, bP, bQ, ac, bR, bS, bT, L, ad, ae, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, a1, b2, b3, b4, b5, b6, d, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, af, a2 int32
	var ag, c, ah, a3, D, ai, B, aj, ak, al, am, an, ao, a4, ap, aq int32
	var cp, cq, cr, cs, ct, cu, cv, N, cw, a5, cx, cy, cz, O, P, ar int32
	var cA, a6, cB, cC, Q, cD, a7, E, C, F, G, q, z, r, s, A int32
	var t, u, v, w, x, cE, cF, cG, R, g, cH, as, a8, a9, ba, cI int32
	var bb, bc, bd, be, bf, h, i, k, o, l, p, j, bg, bh, cJ, cK int32
	var at, S, cL, T, au, bi, bj, cM, cN, U, V, cO, cP, bk, cQ, H int32
	var cR, bl, cS, bm, cT, bn, bo, bp, bq, br, W, bs, cU, bt, bu, av int32
	var cV, X, cW, bv, bw, aw, ax, cX, bx, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, cY, cZ, c0, n, c1, Y, by, c2, bz, c3, Z, c4, I, bA int32
	var c5, c6, c7, c8, aa, c9, J, ab, da, bB, bC, y, db, bD, aH, dc int32
	var dd, bE, de, df, bF, aI, bG, bH, aJ, bI, aK, dg, bJ, dh, di, bK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, dj int32
	var dk, dl, dm, dn, do, e, dp, dq, dr, K, ds, bL, dt, du, dv, dw int32
	var dx, dy, dz, a0, dA, dB, dC int32
	f = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	L = l0
	ad = l1
	ae = l2
j:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto k
	}
	a1 = 0
l:
	if base.B2i32(bU == 0)|base.B2i32(a1 == 0) != 0 {
		goto m
	}
	bL = L
n:
	dt = m.G1
	if dt == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	L = bR
	ad = bS
	ae = bT
	goto j
p:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = L
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ae
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	m.StepsLeft = b
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	a1 = b1
	goto l
m:
	b2 = m.G1
	if b2 == 2 {
		goto q
	}
	af = f
	a2 = f
	ag = f
	c = L
	ah = f
	a3 = f
	D = ad
	ai = f
	B = ae
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	a4 = f
	ap = f
	aq = f
r:
	cp = m.G1
	if cp == 2 {
		goto s
	}
	N = f
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	O = a2
	P = a3
	ar = a4
v:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(N == a6) != 0 {
		goto w
	}
	Q = O
x:
	cD = m.G1
	if cD == 0 {
		goto y
	}
	E = P
	C = aj
	F = ak
	G = al
z:
	q = af
	z = Q
	r = ag
	s = ah
	A = ai
	t = am
	u = an
	v = ao
	w = ap
	x = aq
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto A
	}
	R = z
	g = A
B:
	cH = m.G1
	if cH == 0 {
		goto C
	}
	bd = q
	be = R
	bf = r
	h = t
	i = u
	k = v
	o = w
	l = x
D:
	p = bd
	j = be
	bg = bf
	bh = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	at = bg
	S = bh
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	U = at
	V = S
I:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(N == 1) != 0 {
		goto J
	}
	H = U
K:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	bq = H
	br = V
M:
	W = bq
	bs = br
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
	X = bs
P:
	cW = m.G1
	if X != 0 {
		goto Q
	}
	bv = 1
R:
	if bv == 0 {
		q = p
		z = j
		r = W
		s = X
		A = g
		t = h
		u = i
		v = k
		w = o
		x = l
		goto a
	}
	bw = p
	aw = W
	ax = X
S:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	ay = bw
	az = j
	aA = aw
	aB = ax
	aC = h
	aD = i
	aE = k
	aF = o
	aG = l
U:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(N == 2) != 0 {
		goto V
	}
	n = ay
W:
	c1 = m.G1
	if c1 == 0 {
		goto X
	}
	by = az
Y:
	c2 = m.G1
	if c2 == 0 {
		goto Z
	}
	bz = by
aa:
	c3 = m.G1
	if c3 == 0 {
		goto ab
	}
	bC = bz
ac:
	y = bC
c:
	db = m.G1
	if db == 0 {
		goto ad
	}
d:
	dh = m.G1
	if dh == 0 {
		goto ae
	}
g:
	di = m.G1
	if di == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ds = m.G1
	if ds == 1 {
		goto p
	}
	bL = K
	goto n
q:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 72
	b6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = b9
	a2 = co
	ag = ca
	c = b7
	ah = cb
	a3 = cc
	D = cn
	ai = cd
	B = b8
	aj = ce
	ak = cf
	al = cg
	am = ch
	an = ci
	ao = cj
	a4 = ck
	ap = cl
	aq = cm
	goto r
e:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aZ
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aY
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 72
	K = 0
	goto b
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	N = cv
	goto t
u:
	a5 = c + 8
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	O = cz
	P = cy
	ar = a5
	goto v
w:
	m.StepsLeft = b - 1
	cB = m.T0[P].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aL = af
		aM = O
		aN = ag
		aO = ah
		aP = P
		aQ = ai
		aR = aj
		aS = ak
		aT = al
		aU = am
		aV = an
		aW = ao
		aX = ap
		aY = aq
		aZ = 0
		goto e
	}
	Q = cB
	goto x
y:
	if Q != -1 {
		goto ag
	}
	a7 = 0
ah:
	E = a7
	C = c + 20
	F = c + 16
	G = c + 3
	goto z
ag:
	a7 = Q
	goto ah
A:
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(4 < uint32(cG))
	g = cF
	goto B
C:
	if R != 0 {
		ay = q
		az = R
		aA = r
		aB = s
		aC = t
		aD = u
		aE = v
		aF = w
		aG = x
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(a8) <= uint32(as) {
		goto d
	}
	a9 = 12
	ba = c + a9
	cI = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = bc + as*a9
	be = as
	bf = bb
	h = a8
	i = bc
	k = bb
	o = ba
	l = cI
	goto D
F:
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	at = 0
	S = base.B2i32(cK != E)
	goto G
H:
	if S != 0 {
		W = at
		bs = S
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(p+4)))
	au = base.B2i32(g != T)
	if au != 0 {
		cM = *(*int32)(unsafe.Add(a, uint32(ar)))
		cN = *(*int32)(unsafe.Add(a, uint32(cM)))
		U = T
		V = cN
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	bj = base.B2i32(i != bi)
	if i != bi {
		q = bj
		z = j
		r = T
		s = au
		A = g
		t = h
		u = i
		v = k
		w = o
		x = l
		goto a
	}
	bw = bj
	aw = T
	ax = au
	goto S
J:
	m.StepsLeft = b - 1
	cP = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cQ = m.G1
	if cQ == bk {
		aL = p
		aM = j
		aN = U
		aO = V
		aP = E
		aQ = g
		aR = C
		aS = F
		aT = G
		aU = h
		aV = i
		aW = k
		aX = o
		aY = l
		aZ = bk
		goto e
	}
	H = cP
	goto K
L:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cS = base.B2i32(k != bl)
	if k != bl {
		q = p
		z = j
		r = H
		s = cS
		A = g
		t = h
		u = i
		v = k
		w = o
		x = l
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	cT = base.B2i32(h != bm)
	if h != bm {
		q = p
		z = j
		r = H
		s = cT
		A = g
		t = h
		u = i
		v = k
		w = o
		x = l
		goto a
	}
	bn = base.B2i32(H == 0)
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	bp = base.B2i32(l != bo)
	if l != bo {
		q = p
		z = j
		r = bn
		s = bp
		A = g
		t = h
		u = i
		v = k
		w = o
		x = l
		goto a
	}
	bq = bn
	br = bp
	goto M
O:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = base.B2i32(i != bt)
	if i != bt {
		goto h
	}
	if W != 0 {
		goto h
	}
	av = j + 1
	cV = base.B2i32(h != av)
	if h != av {
		p = p + 12
		j = av
		bg = cV
		bh = bu
		goto E
	}
	goto d
h:
	X = bu
	goto P
Q:
	bv = cW
	goto R
T:
	bx = j + 2
	switch bx {
	case 0:
		q = bx
		z = j
		r = aw
		s = ax
		A = g
		t = h
		u = i
		v = k
		w = o
		x = l
		goto a
	case 1:
		goto d
	default:
		y = j
		goto c
	}
V:
	m.StepsLeft = b - 1
	cZ = Fn7366(m, c, E, g)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		aL = ay
		aM = az
		aN = aA
		aO = aB
		aP = E
		aQ = g
		aR = C
		aS = F
		aT = G
		aU = aC
		aV = aD
		aW = aE
		aX = aF
		aY = aG
		aZ = 2
		goto e
	}
	n = cZ
	goto W
X:
	Y = n + 2
	switch Y {
	case 0:
		q = n
		z = Y
		r = aA
		s = aB
		A = g
		t = aC
		u = aD
		v = aE
		w = aF
		x = aG
		goto a
	case 1:
	default:
		bz = Y
		goto aa
	}
	by = Y
	goto Y
Z:
	if B != 0 {
		goto g
	}
	K = 0
	goto b
ab:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(Z) {
		goto ai
	}
	I = 0
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch bA {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(I+n<<2)))
	aa = c8
f:
	if 5 <= uint32(Z) {
		goto an
	}
	J = 0
ao:
	ab = aa - 2
	switch bA {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+n<<2))) = 1
	bC = ab
	goto ac
ai:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	I = int32(int64(c4) + int64(int32(12)<<(uint(Z)%32)))
	goto aj
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(I+n<<2)))
	aa = c7
	goto f
al:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(I+n<<1))))
	aa = c6
	goto f
ak:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+I))))
	aa = c5
	goto f
an:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	J = int32(int64(c9) + int64(int32(12)<<(uint(Z)%32)))
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(J+n<<2))) = 1
	y = ab
	goto c
aq:
	bB = 1
	*(*uint16)(unsafe.Add(a, uint32(J+n<<(uint(bB)%32)))) = uint16(bB)
	y = ab
	goto c
ap:
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(n+J))) = uint8(da)
	y = ab
	goto c
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aH = bD + y*12
	dc = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if B != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(aH))) = -1
	bE = c + 12
	de = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = de - 1
	df = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if df == y {
		goto au
	}
av:
	K = 1
	goto b
as:
	dd = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = dd
	goto at
au:
	bF = y + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(bF) < uint32(aI) {
		goto aw
	}
	bG = bF
ax:
	bH = 12
	aJ = bD + y*bH + bH
	bI = y
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = bI + 1
	if uint32(aI) <= uint32(aK) {
		goto az
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dg == -1 {
		aJ = aJ + 12
		bI = aK
		goto ay
	}
	bJ = aK
aA:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bJ
	goto av
aw:
	bG = aI
	goto ax
az:
	bJ = bG
	goto aA
ae:
	if B != 0 {
		goto g
	}
	K = 0
	goto b
af:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	K = bK
	goto b
o:
	m.StepsLeft = b
	return bL
}
func Fn8036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b3, b4, b5, b6, b7, v, b8, b9, ca, cb, cc, cd, aM, A, aN int32
	var B, o, p, ce, cf, cg, ch, ci, cj, ck, e, cl, cm, s, cn, ad int32
	var co, cp, aO, ae, aP, cq, cr, C, c, cs, aQ, ct, aR, cu, cv, cw int32
	var cx, cy, cz, cA, L, cB, cC, cD, cE, cF, cG, cH, cI, aS, cJ, cK int32
	var aT, cL, cM, cN, cO, cP, cQ, aU, cR, cS, cT, cU, cV, aV, cW, n int32
	var cX, cY, cZ, N, c0, aW, c1, c2, aX, f, D, c3, aY, c4, aZ, c5 int32
	var c6, af, c7, O, c8, E, c9, da, a0, ag, db, dc, dd, de, a1, t int32
	var df, dg, dh, P, di, dj, dk, a2, dl, dm, a3, a4, dn, a5, do, a6 int32
	var dp, dq, dr, ds, a7, dt, du, Q, ah, a8, a9, ba, ai, dv, dw, bb int32
	var dx, aj, ak, F, R, S, u, dy, dz, dA, r, dB, dC, dD, dE, dF int32
	var dG, dH, bc, dI, dJ, d, bd, dK, dL, al, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, be, dU, bf, dV, am, dW, bg, dX, dY, dZ, d0, d1, d2, d3 int32
	var bh, d4, d5, d6, bi, d7, q, d8, G, d9, ea, T, eb, H, ec, ed int32
	var ee, ef, eg, U, eh, ei, ej, ek, V, bj, bk, bl, el, em, en, eo int32
	var ep, eq, er, bm, es, et, bn, bo, bp, bq, eu, br, bs, bt, ev, ew int32
	var ex, an, bu, ao, ap, aq, bv, bw, ar, ey, bx, ez, eA, eB, eC, eD int32
	var eE, eF, eG, W, eH, eI, eJ, by, eK, as, eL, eM, X, bz, eN, bA int32
	var bB, at, au, eO, eP, eQ, av, eR, eS, eT, bC, bD, bE, w, aw, I int32
	var x, eU, bF, eV, ax, eW, bG, ay, az, bH, eX, J, eY, eZ, Y, e0 int32
	var e1, e2, Z, aA, e3, e4, e5, bI, e6, e7, bJ, bK, e8, bL, e9, bM int32
	var fa, fb, fc, fd, bN, fe, ff, aB, fg, fh, aa, K, fi, fj, ab, fk int32
	var fl, fm, bO, aC, fn, fo, bP, bQ, aD, bR, bS, bT, fp, bU, aE, aF int32
	var aG, aH, fq, fr, ac, fs, ft, fu, bV, bW, bX, aI, bY, fv, fw, fx int32
	var aJ, fy, fz, fA, fB, fC, fD, fE, fF, aK, fG, fH, fI, fJ, fK, fL int32
	var fM, bZ, fN, b0, fO, aL, fP, b1, fQ, fR, fS, fT, fU, fV, fW, b2 int32
	var fX, fY, fZ, f0, f1, f2, f3, g, h, i, j, k, l, f4, f5, f6 int32
	var f7, f8, f9, y, ga, gb, gc int32
	_ = cn
	z = 0
	b3 = m.G1
	if b3 == 2 {
		goto k
	}
	aM = l0
	A = l1
	aN = z
	B = z
	o = z
	p = z
l:
	ce = m.G1
	if ce == 2 {
		goto m
	}
	e = z
n:
	cl = m.G1
	if cl == 0 {
		goto o
	}
	C = aM
	c = aN
p:
	cs = m.G1
	if C != 0 {
		goto q
	}
	aQ = 1
r:
	if aQ != 0 {
		goto s
	}
	bU = C
	aE = A
	aF = B
	aG = o
	aH = p
t:
	fq = m.G1
	if fq == 0 {
		goto u
	}
	ac = bU
v:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 11) != 0 {
		goto w
	}
x:
	fu = m.G1
	if fu == 0 {
		goto y
	}
	bV = ac
	bW = aE
	bX = aF
	aI = aG
	bY = aH
z:
	fv = m.G1
	if fv == 0 {
		goto A
	}
	aJ = bV
B:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 12) != 0 {
		goto C
	}
D:
	f3 = m.G1
	if f3 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aM = b8
	A = cd
	aN = b9
	B = ca
	o = cb
	p = cc
	goto l
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = l
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 24
	m.StepsLeft = b
	return 0
m:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	e = ck
	goto n
o:
	cm = m.G0
	s = cm - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = 10
	cn = 18731632
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = ad
	co = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = 2
	cp = m.G0
	aO = 16
	ae = cp - aO
	m.G0 = ae
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aP
	cq = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	cr = Fn8479(m, cq)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + aO
	C = base.B2i32(base.B2i32(cr != 0) == 0)
	c = s
	goto p
q:
	aQ = cs
	goto r
s:
	ct = m.G1
	aR = 0
	if base.B2i32(ct == aR)|base.B2i32(e == aR) != 0 {
		goto F
	}
	n = A
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	N = C
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	f = N
	D = B
M:
	c3 = m.G1
	if D != 0 {
		goto N
	}
	aY = 1
O:
	if aY != 0 {
		goto P
	}
	O = n
Q:
	c8 = m.G1
	if c8 != 0 {
		goto R
	}
	E = f & -3
S:
	c9 = m.G1
	if c9 == 0 {
		goto T
	}
	ag = O
U:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	dd = m.G1
	if dd == 0 {
		goto X
	}
	a1 = ag
Y:
	t = a1
b:
	df = m.G1
	if df == 0 {
		goto Z
	}
	P = f
aa:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	a2 = P
ac:
	dl = m.G1
	if dl == 0 {
		goto ad
	}
	ak = a2
	F = t
	R = E
	S = o
	u = p
ae:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	r = ak
ag:
	dB = m.G1
	if dB == 0 {
		goto ah
	}
ai:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	q = R
ak:
	d8 = m.G1
	if d8 != 0 {
		goto al
	}
	G = base.B2i32(q == 0)
am:
	d9 = m.G1
	if d9 == 0 {
		goto an
	}
	T = F
ao:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	as = G
aq:
	eL = m.G1
	if eL == 0 {
		goto ar
	}
	X = T
	bz = as
as:
	eN = m.G1
	if eN == 0 {
		goto at
	}
	at = r
	au = bz
au:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	av = at
aw:
	eR = m.G1
	if eR == 0 {
		goto ax
	}
	bC = av
	bD = au
	bE = u
ay:
	w = bC
	aw = X
	I = bD
	x = bE
az:
	eU = m.G1
	if eU == 0 {
		goto aA
	}
	Z = w
	aA = aw
aB:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 9) != 0 {
		goto aC
	}
	bI = Z
aD:
	e6 = m.G1
	if e6 == 0 {
		goto aE
	}
	aa = bI
	K = aA
aF:
	fi = m.G1
	if fi == 0 {
		goto aG
	}
	ab = aa
aH:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 10) != 0 {
		goto aI
	}
	bO = ab
aJ:
	aC = bO
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	bP = K
aM:
	bQ = aC
	aD = bP
	bR = q
	bS = I
	bT = x
aN:
	fp = m.G1
	if fp == 0 {
		goto aO
	}
	bU = bQ
	aE = aD
	aF = bR
	aG = bS
	aH = bT
	goto t
F:
	cu = m.G1
	if cu == 2 {
		goto aP
	}
	L = A
aQ:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto aR
	}
	aS = 0
aS:
	if base.B2i32(cB == 0)|base.B2i32(aS == 0) != 0 {
		goto aT
	}
	aT = L
aU:
	cL = m.G1
	if cL == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cW = m.G1
	if cW == 1 {
		g = C
		h = A
		i = B
		j = o
		k = p
		l = 0
		goto a
	}
	n = aV
	goto G
aP:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	L = cA
	goto aQ
aW:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aU
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = L
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + aU
	aV = 0
	goto f
aR:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aS = cI
	goto aS
aT:
	m.StepsLeft = b - 1
	cJ = Fn5985(m, L, 8, 16856581, 3409)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aW
	}
	aT = cJ
	goto aU
aV:
	aV = aT
	goto f
H:
	if n == 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cY&8 == 0 {
		goto h
	}
g:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if cZ<<7>>31&6 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
h:
	N = c + 44
	goto I
J:
	m.StepsLeft = b - 1
	Fn4626(m, n, 4402, N)
	a = m.M
	b = m.StepsLeft
	aW = 1
	c1 = m.G1
	if c1 == aW {
		g = N
		h = n
		i = B
		j = o
		k = p
		l = aW
		goto a
	}
	goto K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = aX
	D = base.B2i32(aX != 10)
	goto M
N:
	aY = c3
	goto O
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto aX
	}
	af = n
aY:
	c7 = m.G1
	if c7 == 0 {
		bQ = f
		aD = af
		bR = D
		bS = o
		bT = p
		goto aN
	}
	O = af
	goto Q
aX:
	aZ = 2
	m.StepsLeft = b - 1
	c5 = Fn8668(m, aZ)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = f
		h = n
		i = D
		j = o
		k = p
		l = aZ
		goto a
	}
	af = c5
	goto aY
R:
	E = D
	goto S
T:
	if E == 0 {
		goto aZ
	}
	if f == 0 {
		goto a0
	}
	if f&3 != 0 {
		goto a1
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = base.B2i32(da&2079 == 8)
	if a0 == 0 {
		goto a2
	}
	ag = a0
	goto U
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	t = O
	goto b
a0:
	t = f
	goto b
a1:
	t = f
	goto b
a2:
	t = f
	goto b
V:
	m.StepsLeft = b - 1
	Fn8322(m, f)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = f
		h = ag
		i = E
		j = o
		k = p
		l = 3
		goto a
	}
	goto W
X:
	de = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = de
	goto Y
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+184)))
	P = dh
	goto aa
ab:
	m.StepsLeft = b - 1
	dj = Fn2972(m, P, t)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = P
		h = t
		i = E
		j = o
		k = p
		l = 4
		goto a
	}
	a2 = dj
	goto ac
ad:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(dm+180)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4&8192 != 0 {
		goto a3
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	a5 = dn
a4:
	if a5 != 0 {
		goto a5
	}
a6:
	du = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(du+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	a8 = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(Q+a8)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	dv = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	dw = *(*int32)(unsafe.Add(a, uint32(ba+a8)))
	bb = base.B2i32(dv != dw)
	if bb == ah {
		goto a7
	}
	aj = ah
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = aj
	F = Q
	R = bb
	S = ai
	u = a9
	goto ae
a3:
	a5 = int32(uint32(a4)>>15) & 127
	goto a4
a5:
	do = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = do + 160
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dq = dp & 127
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+24)))
	a7 = ds + 16
	dt = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dt | 2
	goto a6
a7:
	dx = *(*int32)(unsafe.Add(a, uint32(ai+48)))
	aj = dx
	goto a8
af:
	m.StepsLeft = b - 1
	dz = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = ak
		h = F
		i = R
		j = S
		k = u
		l = 5
		goto a
	}
	r = dz
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	goto ai
aj:
	dD = m.G1
	if dD == 2 {
		goto a9
	}
	d = r
	bd = 0
ba:
	dK = m.G0
	dL = m.G1
	if dL != 0 {
		goto bb
	}
	al = dK
bc:
	dM = m.G1
	dN = m.G1
	if dN == 2 {
		goto bd
	}
	be = 0
be:
	if base.B2i32(dM == 0)|base.B2i32(be == 0) != 0 {
		goto bf
	}
	bg = d
bg:
	dX = m.G1
	if dX == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		g = r
		h = F
		i = R
		j = S
		k = u
		l = 6
		goto a
	}
	q = bi
	goto ak
bi:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = al
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bi = 0
	goto i
a9:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bc)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	d = dI
	bd = dJ
	goto ba
bb:
	al = bd
	goto bc
bd:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	be = dT
	goto be
bf:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	switch dU {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	case 3:
		goto bl
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dW = m.G1
	if dW == 1 {
		goto bi
	}
	bg = am
	goto bg
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	m.StepsLeft = b - 1
	Fn9765(m, d)
	a = m.M
	b = m.StepsLeft
	am = -1
	goto d
bl:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = 2
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	am = dV
	goto d
bk:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = 2
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = bf
	am = bf
	goto d
bh:
	m.G0 = al
	bi = bg
	goto i
al:
	G = S
	goto am
an:
	if G != 0 {
		X = F
		bz = G
		goto as
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = ea
	goto ao
ap:
	H = 0
	ec = m.G1
	if ec == 2 {
		goto bm
	}
	V = T
	bj = H
	bk = H
	bl = H
bn:
	el = m.G1
	if el == 2 {
		goto bo
	}
	bm = H
bp:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto bq
	}
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(V+bn)))
	bp = 16
	bq = bo + bp
	eu = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bp)))
	ev = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	ew = *(*int32)(unsafe.Add(a, uint32(bs+bn)))
	if ev == ew {
		goto br
	}
	an = br
bs:
	bu = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	ao = eu
	ap = bu
	aq = an
	bv = base.B2i32(an == bu)
bt:
	if bv != 0 {
		goto bu
	}
	bw = 1
bv:
	ar = 0
	ey = m.G1
	if base.B2i32(ey == ar)|base.B2i32(bm == ar) != 0 {
		goto bw
	}
	bx = ar
bx:
	if bx != 0 {
		goto by
	}
bz:
	eA = m.G1
	if eA == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		g = r
		h = T
		i = q
		j = G
		k = u
		l = 7
		goto a
	}
	as = by
	goto aq
bm:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	ei = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = eh
	bj = ek
	bk = ei
	bl = ej
	goto bn
bB:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ao
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	by = 0
	goto j
bo:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bm = er
	goto bp
bq:
	ao = bj
	ap = bk
	aq = bl
	bv = H
	goto bt
br:
	ex = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	an = ex
	goto bs
bu:
	bw = es
	goto bv
bw:
	bx = bw
	goto bx
by:
	m.StepsLeft = b - 1
	Fn8982(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bB
	}
	goto bz
bA:
	by = ao
	goto j
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = r
	aw = eM
	I = as
	x = u
	goto az
at:
	bA = X + 12
	bB = c + 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	at = bA
	au = bB
	goto au
av:
	m.StepsLeft = b - 1
	eP = Fn8668(m, 2)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		g = at
		h = X
		i = q
		j = au
		k = u
		l = 8
		goto a
	}
	av = eP
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = eT
	bD = 0
	bE = eS
	goto ay
aA:
	bF = aw + 12
	*(*int32)(unsafe.Add(a, uint32(bF))) = x
	eV = m.G0
	ax = eV - 16
	m.G0 = ax
	if w == 0 {
		goto e
	}
	eW = *(*int32)(unsafe.Add(a, _consts[47]))
	if eW != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn9752(m, w)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = ax + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+184)))
	Z = e2
	aA = bF
	goto aB
bC:
	bG = *(*int32)(unsafe.Add(a, _consts[50]))
	if bG == 0 {
		goto bD
	}
	J = bG
bE:
	if J == 0 {
		Y = J
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, _consts[75]))
	if eY != 0 {
		Y = J
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn4431(m, eZ, w)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	e0 = Fn4342(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, e0, w)
	a = m.M
	b = m.StepsLeft
	goto e
bD:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	az = 0
	if ay == az {
		Y = az
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bH == 0 {
		Y = az
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	J = eX
	goto bE
aC:
	m.StepsLeft = b - 1
	e4 = Fn2975(m, Z)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = Z
		h = aA
		i = q
		j = I
		k = x
		l = 9
		goto a
	}
	bI = e4
	goto aD
aE:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e7+180)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK&8192 != 0 {
		goto bF
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bL = e8
bG:
	if bL != 0 {
		goto bH
	}
bI:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(ff+24)))
	fg = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	fh = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	aa = base.B2i32((fg^-1)&fh == 0)
	K = aB
	goto aF
bF:
	bL = int32(uint32(bK)>>15) & 127
	goto bG
bH:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bM = e9 + 160
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fb = fa & 127
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+24)))
	bN = fd + 16
	fe = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = fe | 2
	goto bI
aG:
	if aa != 0 {
		aC = aa
		goto aK
	}
	fj = *(*int32)(unsafe.Add(a, uint32(K+28)))
	ab = fj
	goto aH
aI:
	m.StepsLeft = b - 1
	fl = Fn7903(m, ab, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		g = ab
		h = K
		i = q
		j = I
		k = x
		l = 10
		goto a
	}
	bO = fl
	goto aJ
aL:
	if q != 0 {
		bV = aC
		bW = K
		bX = q
		aI = I
		bY = x
		goto z
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bP = fo
	goto aM
aO:
	m.G0 = c + 48
	m.StepsLeft = b
	return aD
u:
	fr = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = fr
	goto v
w:
	m.StepsLeft = b - 1
	Fn3887(m, ac, 16953665, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		g = ac
		h = aE
		i = aF
		j = aG
		k = aH
		l = 11
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+24)))
	aJ = fx
	goto B
C:
	fz = m.G1
	if fz == 2 {
		goto bJ
	}
	aK = aJ
bK:
	fG = m.G1
	if fG == 2 {
		goto bL
	}
	bZ = 0
bM:
	fN = m.G1
	if fN == 0 {
		goto bN
	}
	aL = aK
bO:
	fP = m.G1
	b1 = 0
	if base.B2i32(fP == b1)|base.B2i32(bZ == b1) != 0 {
		goto bP
	}
bQ:
	fR = m.G1
	if fR == 0 {
		goto bR
	}
bS:
	f2 = m.G1
	if f2 == 1 {
		g = aJ
		h = bW
		i = bX
		j = aI
		k = bY
		l = 12
		goto a
	}
	goto D
bJ:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	aK = fF
	goto bK
bT:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + b2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aL
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + b2
	goto bS
bL:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bZ = fM
	goto bM
bN:
	b0 = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	*(*int32)(unsafe.Add(a, uint32(b0+16))) = aI
	fO = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	aL = fO
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn9548(m, aL)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8081(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ei, ej, ek, el, em, aY, en, eo, ep, S, cd, ce, eq, er, es int32
	var et, eu, ev, ew, aZ, ex, a0, ey, ez, a1, eA, a2, a3, eB, cf, eC int32
	var eD, eE, eF, eG, p, eH, eI, eJ, eK, eL, eM, eN, eO, cg, ch, ci int32
	var cj, ck, cl, q, a4, eP, eQ, eR, eS, eT, eU, eV, f, eW, cm, cn int32
	var co, a5, a6, a7, H, w, r, c, eX, cp, eY, I, J, K, eZ, e0 int32
	var a8, L, cq, e1, cr, e2, cs, ct, s, x, T, am, cu, e3, e4, cv int32
	var a9, e5, e6, e7, e8, e9, ba, fa, fb, fc, U, cw, cx, fd, fe, ff int32
	var fg, fh, fi, fj, cy, fk, cz, fl, an, ao, fm, cA, bb, fn, fo, y int32
	var fp, bc, cB, fq, cC, cD, fr, fs, ft, fu, fv, fw, bd, fx, fy, fz int32
	var cE, fA, cF, N, fB, cG, V, ap, cH, fC, fD, be, fE, fF, fG, fH int32
	var fI, bf, fJ, fK, fL, W, cI, cJ, fM, fN, fO, fP, fQ, fR, fS, cK int32
	var fT, cL, fU, aq, ar, fV, cM, bg, fW, fX, z, fY, bh, cN, fZ, cO int32
	var cP, f0, f1, f2, f3, f4, f5, bi, f6, f7, f8, cQ, cR, f9, cS, X int32
	var ga, cT, Y, as, cU, gb, gc, bj, gd, ge, gf, gg, gh, bk, gi, gj int32
	var gk, Z, cV, cW, gl, gm, gn, gp, gq, gr, gs, cX, gt, cY, gu, at int32
	var au, gv, cZ, bl, gw, gx, A, gy, bm, c0, gz, c1, c2, gA, gB, gC int32
	var gD, gE, gF, bn, gG, gH, gI, c3, gJ, c4, av, gK, aw, gL, c5, c6 int32
	var c7, bo, bp, bq, ax, aa, gM, gN, ay, az, gO, gP, gQ, ab, gR, gS int32
	var O, c8, gT, c9, gU, da, db, dc, t, u, ac, aA, dd, gV, gW, br int32
	var gX, gY, gZ, g0, g1, bs, g2, g3, g4, ad, de, df, g5, g6, g7, g8 int32
	var g9, ha, hb, dg, hc, dh, hd, aB, aC, he, di, bt, hf, hg, B, hh int32
	var bu, dj, hi, dk, dl, hj, hk, hl, hm, hn, ho, bv, hp, hq, hr, dm int32
	var hs, dn, C, ht, do, ae, aD, dp, hu, hv, bw, hw, hx, hy, hz, hA int32
	var bx, hB, hC, hD, af, dq, dr, hE, hF, hG, hH, hI, hJ, hK, ds, hL int32
	var dt, hM, aE, aF, hN, du, by, hO, hP, D, hQ, bz, dv, hR, dw, dx int32
	var hS, hT, hU, hV, hW, hX, bA, hY, hZ, h0, dy, h1, dz, P, h2, dA int32
	var ag, aG, dB, h3, h4, bB, h5, h6, h7, h8, h9, bC, ia, ib, ic, ah int32
	var dC, dD, id, ie, ig, ih, ii, ij, ik, dE, il, dF, im, aH, aI, in int32
	var dG, bD, io, ip, E, iq, bE, dH, ir, dI, dJ, is, it, iu, iv, iw int32
	var ix, bF, iy, iz, iA, dK, iB, dL, ai, iC, bG, dM, dN, dO, dP, aj int32
	var bH, iD, bI, iE, iF, iG, iH, iI, bJ, iJ, iK, iL, ak, dQ, dR, iM int32
	var iN, iO, iP, iQ, iR, iS, dS, iT, dT, iU, aJ, aK, iV, dU, bK, iW int32
	var iX, F, iY, bL, dV, iZ, dW, dX, i0, i1, i2, i3, i4, i5, bM, i6 int32
	var i7, i8, dY, i9, bN, ja, bO, aL, bP, bQ, bR, bS, jb, jc, bT, aM int32
	var bU, bV, bW, bX, jd, bY, dZ, d0, je, aN, bZ, b0, b1, b2, b3, b4 int32
	var jf, b5, jg, jh, ji, jj, jk, b6, jl, jm, jn, al, d1, d2, jo, jp int32
	var jq, jr, js, jt, ju, d3, jv, d4, jw, aO, aP, jx, d5, b7, jy, jz int32
	var G, jA, b8, d6, jB, d7, d8, jC, jD, jE, jF, jG, jH, b9, jI, jJ int32
	var jK, d9, jL, ea, aQ, d, aR, aS, aT, aU, aV, jM, jN, eb, jO, jP int32
	var ec, ca, ed, jQ, Q, jR, aW, ee, aX, jS, g, h, i, j, k, l int32
	var n, o, jT, jU, jV, jW, jX, jY, v, jZ, j0, j1, R, j2, cb, j3 int32
	var j4, j5, ef, j6, eg, eh, j7, j8, j9, ka, kb, kc, cc, kd, ke, kf int32
	_ = j5
	e = 0
	ei = m.G1
	if ei == 2 {
		goto t
	}
	S = l0
	cd = e
	ce = e
u:
	eq = m.G1
	if eq == 2 {
		goto v
	}
	aZ = e
w:
	ex = m.G1
	if ex == 0 {
		goto x
	}
	a2 = cd
	a3 = ce
y:
	eB = m.G1
	cf = 0
	if base.B2i32(eB == cf)|base.B2i32(aZ == cf) != 0 {
		goto z
	}
	cb = a2
A:
	j3 = m.G1
	if base.B2i32(j3 == 0)&base.B2i32(S != cb) != 0 {
		goto b
	}
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(aZ == 1) != 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return
t:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	eo = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	S = en
	cd = ep
	ce = eo
	goto u
g:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = eh
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = S
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = eg
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 12
	m.StepsLeft = b
	return
v:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aZ = ew
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	ey = *(*int32)(unsafe.Add(a, uint32(a0+560)))
	if ey&-3 == 0 {
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(a0+572))))
	if ez&4 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+568)))
	eA = base.B2i32(a1&-3 == 0)
	if a1&-3 == 0 {
		goto b
	}
	a2 = eA
	a3 = a1
	goto y
z:
	eC = m.G1
	if eC == 2 {
		goto C
	}
	cg = e
	ch = e
	ci = e
	cj = e
	ck = e
	cl = e
	q = e
	a4 = S
D:
	eP = m.G1
	if eP == 2 {
		goto E
	}
	f = e
F:
	eW = m.G1
	if eW == 0 {
		goto G
	}
	co = cg
H:
	a5 = co
	a6 = ch
	a7 = ci
	H = cj
	w = ck
	r = cl
	c = a4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto I
	}
	I = a5
	J = a6
	K = a7
J:
	eZ = m.G1
	if eZ == 0 {
		goto K
	}
	s = I
	x = J
	T = K
	am = H
L:
	cu = 1
	e3 = m.G1
	if e3|am == 0 {
		N = T<<(uint(cu)%32) | cu
		goto M
	}
	e4 = m.G1
	cv = 0
	if base.B2i32(e4 == cv)|base.B2i32(f == cv) != 0 {
		goto N
	}
	cF = T
O:
	N = cF
M:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	V = am
	ap = w
Q:
	cH = 1
	fC = m.G1
	if fC|ap == 0 {
		X = V<<(uint(cH)%32) | cH
		goto R
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 1) != 0 {
		goto S
	}
	cS = V
T:
	X = cS
R:
	ga = m.G1
	if ga == 0 {
		goto U
	}
	Y = ap
	as = r
V:
	cU = 1
	gb = m.G1
	if gb|as == 0 {
		av = Y<<(uint(cU)%32) | cU
		goto W
	}
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
	c4 = Y
Y:
	av = c4
W:
	gK = m.G1
	if gK == 0 {
		goto Z
	}
	c7 = s
	bo = x
	bp = N
	bq = X
	ax = av
	aa = as
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
	ay = c7
	az = bo
ac:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	ab = bp
ae:
	gR = m.G1
	if gR == 0 {
		goto af
	}
	t = ay
	u = az
	ac = ab
	aA = bq
ag:
	dd = 1
	gV = m.G1
	if gV|aA == 0 {
		C = ac<<(uint(dd)%32) | dd
		goto ah
	}
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	dn = ac
aj:
	C = dn
ah:
	ht = m.G1
	if ht == 0 {
		goto ak
	}
	ae = aA
	aD = ax
al:
	dp = 1
	hu = m.G1
	if hu|aD == 0 {
		P = ae<<(uint(dp)%32) | dp
		goto am
	}
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
	dz = ae
ao:
	P = dz
am:
	h2 = m.G1
	if h2 == 0 {
		goto ap
	}
	ag = aD
	aG = aa
aq:
	dB = 1
	h3 = m.G1
	if h3|aG == 0 {
		ai = ag<<(uint(dB)%32) | dB
		goto ar
	}
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
	dL = ag
at:
	ai = dL
ar:
	iC = m.G1
	if iC == 0 {
		goto au
	}
	aj = t
	bH = aG
av:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 7) != 0 {
		goto aw
	}
	bN = bH
ax:
	ja = m.G1
	if ja == 0 {
		aQ = aj
		d = u
		aR = C
		aS = P
		aT = ai
		aU = bN
		aV = c
		goto d
	}
	bO = aj
	aL = u
	bP = C
	bQ = P
	bR = ai
	bS = bN
ay:
	jb = m.G1
	if jb == 0 {
		goto az
	}
	bT = bO
	aM = aL
	bU = bP
	bV = bQ
	bW = bR
	bX = bS
aA:
	jd = m.G1
	if jd == 0 {
		goto aB
	}
	dZ = c
aC:
	d0 = 0
	je = m.G1
	if je == d0 {
		R = d0
		goto c
	}
	aN = bT
	bZ = aM
	b0 = bU
	b1 = bV
	b2 = bW
	b3 = bX
	b4 = dZ
aD:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(f == 8) != 0 {
		goto aE
	}
	ea = b3
aF:
	aQ = aN
	d = bZ
	aR = b0
	aS = b1
	aT = b2
	aU = ea
	aV = b4
d:
	jM = m.G1
	if jM == 0 {
		goto aG
	}
	ee = aQ
aH:
	aX = ee
e:
	jS = m.G1
	if jS == 0 {
		R = aX
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j2 = m.G1
	if j2 == 1 {
		eg = a2
		eh = 0
		goto g
	}
	cb = R
	goto A
C:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 32
	eG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cg = eI
	ch = eJ
	ci = eK
	cj = eL
	ck = eM
	cl = eO
	q = eN
	a4 = eH
	goto D
a:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = o
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 32
	R = 0
	goto c
E:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	f = eV
	goto F
G:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if cn == cm {
		R = cm
		goto c
	}
	co = cn
	goto H
I:
	cp = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	I = 0
	J = cp
	K = eY & 15
	goto J
K:
	switch K {
	case 0:
	default:
		aX = I
		goto e
	case 4:
		c7 = I
		bo = J
		bp = K
		bq = H
		ax = w
		aa = r
		goto aa
	case 6:
		bO = I
		aL = J
		bP = K
		bQ = H
		bR = w
		bS = r
		goto ay
	case 11:
		bT = I
		aM = J
		bU = K
		bV = H
		bW = w
		bX = r
		goto aA
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if L == 0 {
		goto i
	}
	if L&3 != 0 {
		goto i
	}
	if cq&31 == 5 {
		cs = L
		goto aI
	}
i:
	if cq&8192 != 0 {
		goto aJ
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cr = e1
aK:
	e2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = e2
aI:
	ct = *(*int32)(unsafe.Add(a, uint32(a8+44)))
	s = a8
	x = cs
	T = ct
	am = base.B2i32(ct+1073741824 < 0)
	goto L
aJ:
	cr = L + 12
	goto aK
N:
	a9 = 0
	e5 = m.G1
	if e5 == 2 {
		goto aL
	}
	U = T
	cw = a9
	cx = a9
aM:
	fd = m.G1
	if fd == 2 {
		goto aN
	}
	cy = a9
aO:
	fk = m.G1
	if fk == 0 {
		goto aP
	}
	an = cw
	ao = cx
aQ:
	fm = m.G1
	cA = 0
	if base.B2i32(fm == cA)|base.B2i32(cy == cA) != 0 {
		goto aR
	}
	y = an
aS:
	fp = m.G1
	if fp == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		g = s
		h = x
		i = T
		j = am
		k = w
		l = r
		n = c
		o = 0
		goto a
	}
	cF = cE
	goto O
aL:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(ba)))
	fb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	U = fa
	cw = fb
	cx = fc
	goto aM
aU:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = U
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ao
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	cE = 0
	goto j
aN:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cy = fj
	goto aO
aP:
	cz = U >> 31
	fl = *(*int32)(unsafe.Add(a, _consts[38]))
	an = fl
	ao = cz ^ U - cz
	goto aQ
aR:
	bb = 1
	m.StepsLeft = b - 1
	fn = Fn3147(m, an, bb, bb)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == bb {
		goto aU
	}
	y = fn
	goto aS
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if bc&16384 != 0 {
		goto aV
	}
	fq = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = ao
	cC = bc
	cD = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cD
	if U < 0 {
		goto aX
	}
aY:
	cE = y
	goto j
aV:
	cB = bc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	cC = cB
	cD = ao
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(y))) = cC & -8193
	goto aY
P:
	cG = *(*int32)(unsafe.Add(a, uint32(s+48)))
	V = cG
	ap = base.B2i32(cG+1073741824 < 0)
	goto Q
S:
	be = 0
	fE = m.G1
	if fE == 2 {
		goto aZ
	}
	W = V
	cI = be
	cJ = be
a0:
	fM = m.G1
	if fM == 2 {
		goto a1
	}
	cK = be
a2:
	fT = m.G1
	if fT == 0 {
		goto a3
	}
	aq = cI
	ar = cJ
a4:
	fV = m.G1
	cM = 0
	if base.B2i32(fV == cM)|base.B2i32(cK == cM) != 0 {
		goto a5
	}
	z = aq
a6:
	fY = m.G1
	if fY == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cR = 1
	f9 = m.G1
	if f9 == cR {
		g = s
		h = x
		i = N
		j = V
		k = ap
		l = r
		n = c
		o = cR
		goto a
	}
	cS = cQ
	goto T
aZ:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 12
	fI = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	fK = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	W = fJ
	cI = fK
	cJ = fL
	goto a0
a8:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = W
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ar
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	cQ = 0
	goto k
a1:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cK = fS
	goto a2
a3:
	cL = W >> 31
	fU = *(*int32)(unsafe.Add(a, _consts[38]))
	aq = fU
	ar = cL ^ W - cL
	goto a4
a5:
	bg = 1
	m.StepsLeft = b - 1
	fW = Fn3147(m, aq, bg, bg)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == bg {
		goto a8
	}
	z = fW
	goto a6
a7:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if bh&16384 != 0 {
		goto a9
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ar
	cO = bh
	cP = 1
ba:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cP
	if W < 0 {
		goto bb
	}
bc:
	cQ = z
	goto k
a9:
	cN = bh&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = cN
	cO = cN
	cP = ar
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(z))) = cO & -8193
	goto bc
U:
	cT = *(*int32)(unsafe.Add(a, uint32(s+52)))
	Y = cT
	as = base.B2i32(cT+1073741824 < 0)
	goto V
X:
	bj = 0
	gd = m.G1
	if gd == 2 {
		goto bd
	}
	Z = Y
	cV = bj
	cW = bj
be:
	gl = m.G1
	if gl == 2 {
		goto bf
	}
	cX = bj
bg:
	gt = m.G1
	if gt == 0 {
		goto bh
	}
	at = cV
	au = cW
bi:
	gv = m.G1
	cZ = 0
	if base.B2i32(gv == cZ)|base.B2i32(cX == cZ) != 0 {
		goto bj
	}
	A = at
bk:
	gy = m.G1
	if gy == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gJ = m.G1
	if gJ == 1 {
		g = s
		h = x
		i = N
		j = X
		k = Y
		l = as
		n = c
		o = 2
		goto a
	}
	c4 = c3
	goto Y
bd:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 12
	gh = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	gj = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	Z = gi
	cV = gj
	cW = gk
	goto be
bm:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Z
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = au
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 12
	c3 = 0
	goto l
bf:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cX = gs
	goto bg
bh:
	cY = Z >> 31
	gu = *(*int32)(unsafe.Add(a, _consts[38]))
	at = gu
	au = cY ^ Z - cY
	goto bi
bj:
	bl = 1
	m.StepsLeft = b - 1
	gw = Fn3147(m, at, bl, bl)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == bl {
		goto bm
	}
	A = gw
	goto bk
bl:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if bm&16384 != 0 {
		goto bn
	}
	gz = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = au
	c1 = bm
	c2 = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = c2
	if Z < 0 {
		goto bp
	}
bq:
	c3 = A
	goto l
bn:
	c0 = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	c1 = c0
	c2 = au
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(A))) = c1 & -8193
	goto bq
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(s+56)))
	gL = base.B2i32(aw+1073741824 < 0)
	if aw+1073741824 < 0 {
		aN = aw
		bZ = x
		b0 = N
		b1 = X
		b2 = av
		b3 = gL
		b4 = c
		goto aD
	}
	c5 = 1
	c6 = aw << (uint(c5) % 32)
	aQ = c6
	d = x
	aR = N
	aS = X
	aT = av
	aU = c6 | c5
	aV = c
	goto d
ab:
	gN = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	ay = 0
	az = gN
	goto ac
ad:
	m.StepsLeft = b - 1
	gP = Fn6320(m, az, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		g = ay
		h = az
		i = bp
		j = bq
		k = ax
		l = aa
		n = c
		o = 3
		goto a
	}
	ab = gP
	goto ae
af:
	if ab == 0 {
		aX = ay
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	O = *(*int32)(unsafe.Add(a, uint32(gS+28)))
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if O == 0 {
		goto m
	}
	if O&3 != 0 {
		goto m
	}
	if c8&31 == 5 {
		da = O
		goto br
	}
m:
	if c8&8192 != 0 {
		goto bs
	}
	gT = *(*int32)(unsafe.Add(a, uint32(O+20)))
	c9 = gT
bt:
	gU = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = gU
br:
	db = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+44)))
	t = db
	u = da
	ac = dc
	aA = base.B2i32(dc+1073741824 < 0)
	goto ag
bs:
	c9 = O + 12
	goto bt
ai:
	br = 0
	gX = m.G1
	if gX == 2 {
		goto bu
	}
	ad = ac
	de = br
	df = br
bv:
	g5 = m.G1
	if g5 == 2 {
		goto bw
	}
	dg = br
bx:
	hc = m.G1
	if hc == 0 {
		goto by
	}
	aB = de
	aC = df
bz:
	he = m.G1
	di = 0
	if base.B2i32(he == di)|base.B2i32(dg == di) != 0 {
		goto bA
	}
	B = aB
bB:
	hh = m.G1
	if hh == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hs = m.G1
	if hs == 1 {
		g = t
		h = u
		i = ac
		j = aA
		k = ax
		l = aa
		n = c
		o = 4
		goto a
	}
	dn = dm
	goto aj
bu:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 12
	g1 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ad = g2
	de = g3
	df = g4
	goto bv
bD:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ad
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aC
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	dm = 0
	goto n
bw:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dg = hb
	goto bx
by:
	dh = ad >> 31
	hd = *(*int32)(unsafe.Add(a, _consts[38]))
	aB = hd
	aC = dh ^ ad - dh
	goto bz
bA:
	bt = 1
	m.StepsLeft = b - 1
	hf = Fn3147(m, aB, bt, bt)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == bt {
		goto bD
	}
	B = hf
	goto bB
bC:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if bu&16384 != 0 {
		goto bE
	}
	hi = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = aC
	dk = bu
	dl = 1
bF:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = dl
	if ad < 0 {
		goto bG
	}
bH:
	dm = B
	goto n
bE:
	dj = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	dk = dj
	dl = aC
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(B))) = dk & -8193
	goto bH
ak:
	do = *(*int32)(unsafe.Add(a, uint32(t+48)))
	ae = do
	aD = base.B2i32(do+1073741824 < 0)
	goto al
an:
	bw = 0
	hw = m.G1
	if hw == 2 {
		goto bI
	}
	af = ae
	dq = bw
	dr = bw
bJ:
	hE = m.G1
	if hE == 2 {
		goto bK
	}
	ds = bw
bL:
	hL = m.G1
	if hL == 0 {
		goto bM
	}
	aE = dq
	aF = dr
bN:
	hN = m.G1
	du = 0
	if base.B2i32(hN == du)|base.B2i32(ds == du) != 0 {
		goto bO
	}
	D = aE
bP:
	hQ = m.G1
	if hQ == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h1 = m.G1
	if h1 == 1 {
		g = t
		h = u
		i = C
		j = ae
		k = aD
		l = aa
		n = c
		o = 5
		goto a
	}
	dz = dy
	goto ao
bI:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 12
	hA = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(bx)))
	hC = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	af = hB
	dq = hC
	dr = hD
	goto bJ
bR:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = af
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = aF
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 12
	dy = 0
	goto o
bK:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	ds = hK
	goto bL
bM:
	dt = af >> 31
	hM = *(*int32)(unsafe.Add(a, _consts[38]))
	aE = hM
	aF = dt ^ af - dt
	goto bN
bO:
	by = 1
	m.StepsLeft = b - 1
	hO = Fn3147(m, aE, by, by)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == by {
		goto bR
	}
	D = hO
	goto bP
bQ:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz&16384 != 0 {
		goto bS
	}
	hR = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = aF
	dw = bz
	dx = 1
bT:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = dx
	if af < 0 {
		goto bU
	}
bV:
	dy = D
	goto o
bS:
	dv = bz&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	dw = dv
	dx = aF
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(D))) = dw & -8193
	goto bV
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(t+52)))
	ag = dA
	aG = base.B2i32(dA+1073741824 < 0)
	goto aq
as:
	bB = 0
	h5 = m.G1
	if h5 == 2 {
		goto bW
	}
	ah = ag
	dC = bB
	dD = bB
bX:
	id = m.G1
	if id == 2 {
		goto bY
	}
	dE = bB
bZ:
	il = m.G1
	if il == 0 {
		goto b0
	}
	aH = dC
	aI = dD
b1:
	in = m.G1
	dG = 0
	if base.B2i32(in == dG)|base.B2i32(dE == dG) != 0 {
		goto b2
	}
	E = aH
b3:
	iq = m.G1
	if iq == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iB = m.G1
	if iB == 1 {
		g = t
		h = u
		i = C
		j = P
		k = ag
		l = aG
		n = c
		o = 6
		goto a
	}
	dL = dK
	goto at
bW:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 12
	h9 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(bC)))
	ib = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ah = ia
	dC = ib
	dD = ic
	goto bX
b5:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = aI
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 12
	dK = 0
	goto p
bY:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	dE = ik
	goto bZ
b0:
	dF = ah >> 31
	im = *(*int32)(unsafe.Add(a, _consts[38]))
	aH = im
	aI = dF ^ ah - dF
	goto b1
b2:
	bD = 1
	m.StepsLeft = b - 1
	io = Fn3147(m, aH, bD, bD)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == bD {
		goto b5
	}
	E = io
	goto b3
b4:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if bE&16384 != 0 {
		goto b6
	}
	ir = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = aI
	dI = bE
	dJ = 1
b7:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = dJ
	if ah < 0 {
		goto b8
	}
b9:
	dK = E
	goto p
b6:
	dH = bE&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	dI = dH
	dJ = aI
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(E))) = dI & -8193
	goto b9
au:
	bG = *(*int32)(unsafe.Add(a, uint32(t+56)))
	dM = 0
	dN = base.B2i32(bG+1073741824 < dM)
	if dN != dM {
		aj = bG
		bH = dN
		goto av
	}
	dO = 1
	dP = bG << (uint(dO) % 32)
	aQ = dP
	d = u
	aR = C
	aS = P
	aT = ai
	aU = dP | dO
	aV = c
	goto d
aw:
	bI = 0
	iE = m.G1
	if iE == 2 {
		goto ca
	}
	ak = aj
	dQ = bI
	dR = bI
cb:
	iM = m.G1
	if iM == 2 {
		goto cc
	}
	dS = bI
cd:
	iT = m.G1
	if iT == 0 {
		goto ce
	}
	aJ = dQ
	aK = dR
cf:
	iV = m.G1
	dU = 0
	if base.B2i32(iV == dU)|base.B2i32(dS == dU) != 0 {
		goto cg
	}
	F = aJ
ch:
	iY = m.G1
	if iY == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i9 = m.G1
	if i9 == 1 {
		g = aj
		h = u
		i = C
		j = P
		k = ai
		l = bH
		n = c
		o = 7
		goto a
	}
	bN = dY
	goto ax
ca:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ak = iJ
	dQ = iK
	dR = iL
	goto cb
cj:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = 0
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aK
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 12
	dY = 0
	goto q
cc:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	dS = iS
	goto cd
ce:
	dT = ak >> 31
	iU = *(*int32)(unsafe.Add(a, _consts[38]))
	aJ = iU
	aK = dT ^ ak - dT
	goto cf
cg:
	bK = 1
	m.StepsLeft = b - 1
	iW = Fn3147(m, aJ, bK, bK)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == bK {
		goto cj
	}
	F = iW
	goto ch
ci:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if bL&16384 != 0 {
		goto ck
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aK
	dW = bL
	dX = 1
cl:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dX
	if ak < 0 {
		goto cm
	}
cn:
	dY = F
	goto q
ck:
	dV = bL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = dV
	dW = dV
	dX = aK
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(F))) = dW & -8193
	goto cn
az:
	jc = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	a5 = bO
	a6 = aL
	a7 = bP
	H = bQ
	w = bR
	r = bS
	c = jc
	goto h
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if bY != 0 {
		a5 = bT
		a6 = aM
		a7 = bU
		H = bV
		w = bW
		r = bX
		c = bY
		goto h
	}
	dZ = bY
	goto aC
aE:
	b5 = 0
	jg = m.G1
	if jg == 2 {
		goto co
	}
	al = aN
	d1 = b5
	d2 = b5
cp:
	jo = m.G1
	if jo == 2 {
		goto cq
	}
	d3 = b5
cr:
	jv = m.G1
	if jv == 0 {
		goto cs
	}
	aO = d1
	aP = d2
ct:
	jx = m.G1
	d5 = 0
	if base.B2i32(jx == d5)|base.B2i32(d3 == d5) != 0 {
		goto cu
	}
	G = aO
cv:
	jA = m.G1
	if jA == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jL = m.G1
	if jL == 1 {
		g = aN
		h = bZ
		i = b0
		j = b1
		k = b2
		l = b3
		n = b4
		o = 8
		goto a
	}
	ea = d9
	goto aF
co:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 12
	jk = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(b6)))
	jm = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	al = jl
	d1 = jm
	d2 = jn
	goto cp
cx:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = al
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = aP
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 12
	d9 = 0
	goto r
cq:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	d3 = ju
	goto cr
cs:
	d4 = al >> 31
	jw = *(*int32)(unsafe.Add(a, _consts[38]))
	aO = jw
	aP = d4 ^ al - d4
	goto ct
cu:
	b7 = 1
	m.StepsLeft = b - 1
	jy = Fn3147(m, aO, b7, b7)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == b7 {
		goto cx
	}
	G = jy
	goto cv
cw:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b8&16384 != 0 {
		goto cy
	}
	jB = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = aP
	d7 = b8
	d8 = 1
cz:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = d8
	if al < 0 {
		goto cA
	}
cB:
	d9 = G
	goto r
cy:
	d6 = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = d6
	d7 = d6
	d8 = aP
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(G))) = d7 & -8193
	goto cB
aG:
	if d == 0 {
		aW = d
		goto f
	}
	if d&3 != 0 {
		aW = d
		goto f
	}
	jN = *(*int32)(unsafe.Add(a, uint32(d)))
	if jN&31 != 7 {
		aW = d
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if eb&8192 != 0 {
		goto cC
	}
	jO = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ec = jO
	ca = jP
cD:
	ed = 2
	if ca == 0 {
		Q = ed
		goto s
	}
	if ca <= 1 {
		Q = ed
		goto s
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ec+4)))
	Q = jQ
s:
	if Q == 0 {
		R = 0
		goto c
	}
	if Q&3 != 0 {
		R = 0
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jR&31 != 5 {
		aX = 0
		goto e
	}
	aW = Q
f:
	if q != 0 {
		goto cE
	}
cF:
	ee = aV
	goto aH
cC:
	ec = d + 12
	ca = int32(uint32(eb)>>15) & 127
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	*(*int32)(unsafe.Add(a, uint32(q+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(q+12))) = aT
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(q+4))) = aR
	goto cF
B:
	m.StepsLeft = b - 1
	j5 = Fn4667(m, a3, S, 6)
	a = m.M
	b = m.StepsLeft
	ef = 1
	j6 = m.G1
	if j6 == ef {
		eg = cb
		eh = ef
		goto g
	}
	goto b
	goto b
}
func Fn8119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, b9, ca, cb, cc, cd, v, ce, cf, cg, ch, ci, cj, c, d, C int32
	var a8, a9, i, ck, cl, cm, cn, co, cp, cq, f, cr, cs, ba, I, g int32
	var ct, X, bb, bc, Y, cu, bd, cv, w, be, bf, Z, ax, bg, ay, az int32
	var cw, bh, J, cx, bi, cy, cz, bj, bk, bl, bm, aa, cA, ab, cB, cC int32
	var cD, cE, cF, cG, ac, cH, cI, cJ, cK, ad, aA, aB, aC, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, bn, bo, cT, cU, bp, cV, cW, cX, cY, cZ, c0 int32
	var c1, ae, c2, c3, c4, bq, br, c5, F, c6, c7, G, bs, c8, bt, c9 int32
	var da, db, dc, dd, de, df, x, dg, dh, di, dj, dk, dl, dm, bu, dn int32
	var bv, do, dp, dq, bw, dr, ds, bx, by, dt, du, dv, dw, dx, dy, bz int32
	var dz, dA, dB, dC, dD, bA, dE, s, dF, bB, dG, dH, bC, aD, bD, dI int32
	var K, bE, bF, dJ, dK, bG, aE, bH, dL, aF, L, y, z, dM, bI, dN int32
	var dO, bJ, dP, bK, bL, bM, bN, aG, dQ, bO, dR, dS, N, dT, bP, O int32
	var af, ag, bQ, dU, ah, dV, dW, dX, dY, dZ, d0, bR, d1, d2, aH, aI int32
	var d3, d4, d5, d6, d7, d8, d9, ea, bS, eb, ec, ed, ee, ef, eg, eh int32
	var ei, bT, ej, ek, el, em, en, ai, aj, aJ, aK, eo, ep, eq, aL, er int32
	var P, Q, R, S, es, bU, aM, aN, aO, et, eu, ak, ev, ew, ex, bV int32
	var aP, aQ, aR, ey, ez, al, eA, eB, eC, bW, bX, aS, aT, eD, eE, am int32
	var an, eF, eG, eH, aU, aV, ao, ap, eI, eJ, aq, ar, eK, eL, eM, bY int32
	var aW, aX, aY, eN, eO, as, eP, eQ, eR, bZ, b0, b1, b2, eS, eT, aZ int32
	var eU, eV, eW, j, k, l, n, o, eX, eY, eZ, e0, e1, e2, A, e3 int32
	var e4, e5 int32
	var e6, e, h, b3, H, at, B, T, a0, a1, au, U, a2, b4, p float64
	var e7, q, D, b5, b6, e8, E, t, e9, b7, u, av, a3, V, a4, a5 int64
	var a6, aw, a7, b8, r int64
	W = 0
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	c = l0
	d = l1
	C = l2
	a8 = W
	a9 = W
	i = W
	q = 0
	e = float64(0)
n:
	ck = m.G1
	if ck == 2 {
		goto o
	}
	f = W
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	I = a8
	g = a9
r:
	ct = m.G1
	if ct == 0 {
		goto s
	}
	Y = I
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	J = Y
v:
	cx = m.G1
	bi = 0
	if base.B2i32(cx == bi)|base.B2i32(f == bi) != 0 {
		goto w
	}
	E = q
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	aa = J
	t = E
c:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	ab = aa
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	F = ab
C:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	G = base.B2i32(F == 10)
E:
	if G != 0 {
		goto F
	}
	bs = 1
G:
	if bs == 0 {
		O = d
		af = F
		ag = G
		av = t
		goto f
	}
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	s = F
I:
	dF = m.G1
	if dF == 0 {
		goto J
	}
	L = d
	y = s
	z = G
K:
	dM = m.G1
	if dM|z == 0 {
		goto L
	}
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	b7 = t
N:
	bJ = L
	u = b7
O:
	dP = m.G1
	if dP == 0 {
		goto P
	}
	aG = bJ
Q:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	N = aG
S:
	dT = m.G1
	if dT == 0 {
		goto T
	}
	O = N
	af = y
	ag = z
	av = u
f:
	if C != 0 {
		goto U
	}
	bQ = 16875815
V:
	dU = m.G1
	if dU != 0 {
		goto W
	}
	ah = bQ
X:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	en = m.G1
	if en == 0 {
		goto aa
	}
	ai = ah
	aj = O
	aJ = af
	aK = ag
	a3 = av
ab:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	aL = aj
ad:
	er = m.G1
	if er == 0 {
		goto ae
	}
af:
	P = ai
	Q = aL
	R = aJ
	S = aK
	V = a3
	T = e
b:
	es = m.G1
	if es == 0 {
		goto ag
	}
	bU = P
	aM = Q
	aN = R
	aO = S
	a4 = V
	a0 = T
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
	ak = bU
aj:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	ex = m.G1
	if ex == 0 {
		goto am
	}
	bV = ak
	aP = aM
	aQ = aN
	aR = aO
	a5 = a4
	a1 = a0
an:
	ey = m.G1
	if ey == 0 {
		goto ao
	}
	al = bV
ap:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	eC = m.G1
	if eC == 0 {
		goto as
	}
	bW = al
	bX = aP
	aS = aQ
	aT = aR
	a6 = a5
	au = a1
at:
	eD = m.G1
	if eD == 0 {
		goto au
	}
	am = bW
	an = bX
av:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	eH = m.G1
	if eH == 0 {
		goto ay
	}
	aU = am
	aV = an
	ao = aS
	ap = aT
	aw = a6
	U = au
g:
	eI = m.G1
	if eI == 0 {
		goto az
	}
	aq = aU
	ar = aV
aA:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
aC:
	eM = m.G1
	if eM == 0 {
		goto aD
	}
	bY = aq
	aW = ar
	aX = ao
	aY = ap
	a7 = aw
	a2 = U
aE:
	eN = m.G1
	if eN == 0 {
		goto aF
	}
	as = bY
aG:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
aI:
	eR = m.G1
	if eR == 0 {
		goto aJ
	}
	bZ = as
	b0 = aW
	b1 = aX
	b2 = aY
	b8 = a7
	b4 = a2
aK:
	eS = m.G1
	if eS == 0 {
		goto aL
	}
	aZ = bZ
aM:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 12) != 0 {
		goto aN
	}
aO:
	eW = m.G1
	if eW == 0 {
		goto aP
	}
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 40
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e6 = *(*float64)(unsafe.Add(a, uint32(v)+20))
	e7 = *(*int64)(unsafe.Add(a, uint32(v)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = ce
	d = cj
	C = cf
	a8 = cg
	a9 = ch
	i = ci
	q = e7
	e = e6
	goto n
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = o
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = n
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 40
	m.StepsLeft = b
	return
o:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	f = cq
	goto p
q:
	cs = m.G0
	ba = cs + -64
	m.G0 = ba
	I = base.B2i32(d&1 == 0)
	g = ba
	goto r
s:
	if I != 0 {
		Y = base.B2i32(d == 0)
		goto t
	}
	X = d >> 1
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(X)
	if C != 0 {
		goto aQ
	}
	bc = X
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	P = c
	Q = bc
	R = I
	S = i
	V = q
	T = e
	goto b
aQ:
	bb = base.B2i32(X < 0)
	if X < 0 {
		bU = c
		aM = bb
		aN = I
		aO = i
		a4 = q
		a0 = e
		goto ah
	}
	bc = bb
	goto aR
u:
	if Y != 0 {
		aa = Y
		t = q
		goto c
	}
	bd = d & 2
	if bd != 0 {
		aa = bd
		t = q
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	w = cv&31 - 4
	switch w {
	case 0:
		goto aS
	default:
		aa = w
		t = q
		goto c
	case 6:
	}
	J = w
	goto v
aS:
	h = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if C != 0 {
		goto aT
	}
aU:
	bf = base.F64_ne(h, h)
	if bf != 0 {
		bW = c
		bX = bf
		aS = w
		aT = i
		a6 = q
		au = h
		goto at
	}
	Z = g + 48
	D = base.I64_reinterpret_f64(h)
	ax = base.I32_wrap_i64(int64(uint64(D)>>52)) & 2047
	bg = ax - 1023
	if 1075 <= uint32(ax) {
		goto aV
	}
	if uint32(ax) <= 1022 {
		goto aW
	}
	b5 = base.I64_extend_i32_u(bg)
	if D<<(uint(b5)%64)&4503599627370495 == 0 {
		goto aX
	}
	b6 = int64(-4503599627370496) >> (uint(b5) % 64) & D
	*(*int64)(unsafe.Add(a, uint32(Z))) = b6
	b3 = base.F64_sub(h, base.F64_reinterpret_i64(b6))
aY:
	H = b3
d:
	at = *(*float64)(unsafe.Add(a, uint32(g)+48))
	if base.F64_ge(H, float64(0)) != 0 {
		goto aZ
	}
	az = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(H, float64(-1e+09)), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	if az <= 0 {
		B = at
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1000000000 - az
	B = base.F64_add(at, float64(-1))
e:
	cw = base.B2i32(base.F64_ge(B, float64(-9.223372036854776e+18)) == 0)
	if base.F64_ge(B, float64(-9.223372036854776e+18)) == 0 {
		aU = c
		aV = cw
		ao = w
		ap = i
		aw = q
		U = h
		goto g
	}
	bh = base.B2i32(base.F64_lt(B, float64(9.223372036854776e+18)) == 0)
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		aU = c
		aV = bh
		ao = w
		ap = i
		aw = q
		U = h
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_trunc_sat_f64_s(B)
	P = c
	Q = bh
	R = w
	S = i
	V = q
	T = h
	goto b
aT:
	be = base.F64_lt(h, float64(0))
	if be != 0 {
		bV = c
		aP = be
		aQ = w
		aR = i
		a5 = q
		a1 = h
		goto an
	}
	goto aU
aV:
	*(*float64)(unsafe.Add(a, uint32(Z))) = h
	if base.B2i32(bg == 1024)&base.B2i32(D&4503599627370495 != 0) != 0 {
		b3 = h
		goto aY
	}
	H = base.F64_reinterpret_i64(D & int64(-9223372036854775807-1))
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(Z))) = D & int64(-9223372036854775807-1)
	H = h
	goto d
aX:
	*(*float64)(unsafe.Add(a, uint32(Z))) = h
	H = base.F64_reinterpret_i64(D & int64(-9223372036854775807-1))
	goto d
aZ:
	ay = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(H, float64(1e+09)), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	if ay < 1000000000 {
		B = at
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay - 1000000000
	B = base.F64_add(at, float64(1))
	goto e
w:
	m.StepsLeft = b - 1
	e8 = Fn5819(m, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = c
		k = d
		l = J
		n = i
		r = q
		p = e
		o = 0
		goto a
	}
	E = e8
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	bj = 0
	bk = base.B2i32(C == bj)
	if bk == bj {
		goto a0
	}
	bm = bk
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	P = c
	Q = bm
	R = J
	S = i
	V = E
	T = e
	goto b
a0:
	bl = base.B2i32(E < 0)
	if E < 0 {
		bY = c
		aW = bl
		aX = J
		aY = i
		a7 = E
		a2 = e
		goto aE
	}
	bm = bl
	goto a1
z:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 3
	ab = g + 60
	goto A
B:
	cC = m.G1
	if cC == 2 {
		goto a2
	}
	ad = d
	aA = 3713
	aB = 1
	aC = ab
a3:
	cL = m.G1
	cM = m.G1
	if cM == 2 {
		goto a4
	}
	bn = 0
a5:
	if base.B2i32(cL == 0)|base.B2i32(bn == 0) != 0 {
		goto a6
	}
	bp = ad
a7:
	cV = m.G1
	if cV == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = 1
	c5 = m.G1
	if c5 == br {
		j = c
		k = d
		l = ab
		n = i
		r = t
		p = e
		o = br
		goto a
	}
	F = bq
	goto C
a2:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(ac)))
	cI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = cH
	aA = cI
	aB = cJ
	aC = cK
	goto a3
a9:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bo
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aC
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	bq = 0
	goto h
a4:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bn = cS
	goto a5
a6:
	bo = 0
	m.StepsLeft = b - 1
	cT = Fn8528(m, ad, aA, aB, aC, 10, bo)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto a9
	}
	bp = cT
	goto a7
a8:
	bq = bp
	goto h
D:
	G = i
	goto E
F:
	bs = c6
	goto G
H:
	bt = 0
	c9 = m.G1
	if c9 == 2 {
		goto ba
	}
	x = F
bb:
	dg = m.G1
	if dg == 2 {
		goto bc
	}
	bu = bt
bd:
	dn = m.G1
	if dn != 0 {
		goto be
	}
	bv = base.B2i32(x == 0)
bf:
	do = m.G1
	if do == 0 {
		goto bg
	}
bh:
	dq = m.G1
	bw = 0
	if base.B2i32(dq == bw)|base.B2i32(bu == bw) != 0 {
		goto bi
	}
	bx = x
bj:
	by = bx
bk:
	dt = m.G1
	if dt == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dE = m.G1
	if dE == 1 {
		j = c
		k = d
		l = F
		n = G
		r = t
		p = e
		o = 2
		goto a
	}
	s = bA
	goto I
ba:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	x = df
	goto bb
bm:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + bz
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = x
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bz
	bA = 0
	goto i
bc:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bu = dm
	goto bd
be:
	bv = bt
	goto bf
bg:
	if bv != 0 {
		goto j
	}
	if x&3 != 0 {
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if dp&31 == 7 {
		by = x
		goto bk
	}
j:
	goto bh
bi:
	m.StepsLeft = b - 1
	dr = Fn5987(m, x, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto bm
	}
	bx = dr
	goto bj
bl:
	bA = by
	goto i
J:
	if s == 2 {
		O = d
		af = s
		ag = G
		av = t
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if bB&8192 != 0 {
		goto bn
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s+20)))
	dH = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bC = dG
	aD = dH
bo:
	bD = 2
	if aD == 0 {
		K = bD
		goto k
	}
	if aD <= 0 {
		K = bD
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bC+0)))
	K = dI
k:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = K
	bE = 1
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if bF&8192 != 0 {
		goto bp
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(s+20)))
	dK = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bG = dJ
	aE = dK
bq:
	bH = 2
	if aE == 0 {
		aF = bH
		goto l
	}
	if aE <= bE {
		aF = bH
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	aF = dL
l:
	L = K
	y = aF
	z = base.B2i32(K&bE == 0)
	goto K
bn:
	bC = s + 12
	aD = int32(uint32(bB)>>15) & 127
	goto bo
bp:
	bG = s + 12
	aE = int32(uint32(bF)>>15) & 127
	goto bq
L:
	bI = L >> 1
	bJ = bI
	u = base.I64_extend_i32_s(bI)
	goto O
M:
	m.StepsLeft = b - 1
	e9 = Fn5819(m, L)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		j = c
		k = L
		l = y
		n = z
		r = t
		p = e
		o = 3
		goto a
	}
	b7 = e9
	goto N
P:
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	bK = 0
	bL = base.B2i32(C == bK)
	if bL == bK {
		goto br
	}
	bN = bL
bs:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2000000001
	aG = bN
	goto Q
br:
	bM = base.B2i32(u < 0)
	if u < 0 {
		bZ = c
		b0 = bM
		b1 = y
		b2 = z
		b8 = u
		b4 = e
		goto aK
	}
	bN = bM
	goto bs
R:
	bO = 1
	m.StepsLeft = b - 1
	dR = Fn8516(m, y, 42, bO, g)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bO {
		j = c
		k = aG
		l = y
		n = z
		r = u
		p = e
		o = 4
		goto a
	}
	N = dR
	goto S
T:
	if N&1 == 0 {
		ai = c
		aj = N
		aJ = y
		aK = z
		a3 = u
		goto ab
	}
	bP = N >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	P = c
	Q = bP
	R = y
	S = z
	V = u
	T = e
	goto b
U:
	bQ = 16849702
	goto V
W:
	ah = c
	goto X
Y:
	dW = m.G1
	if dW == 2 {
		goto bt
	}
	aH = O
	aI = ah
bu:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto bv
	}
	bS = 0
bw:
	if base.B2i32(d3 == 0)|base.B2i32(bS == 0) != 0 {
		goto bx
	}
by:
	ec = m.G1
	if ec == 0 {
		goto bz
	}
bA:
	em = m.G1
	if em == 1 {
		j = ah
		k = O
		l = af
		n = ag
		r = av
		p = e
		o = 5
		goto a
	}
	goto Z
bt:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aH = d1
	aI = d2
	goto bu
bB:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aH
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	goto bA
bv:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bS = ea
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3931(m, aH, aI, 16787775)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bB
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	ep = Fn5792(m, aj)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = ai
		k = aj
		l = aJ
		n = aK
		r = a3
		p = e
		o = 6
		goto a
	}
	aL = ep
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aL
	goto af
ag:
	m.G0 = g - -64
	m.StepsLeft = b
	return
ai:
	eu = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = eu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3887(m, ak, 16865023, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = ak
		k = aM
		l = aN
		n = aO
		r = a4
		p = a0
		o = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ez = *(*int32)(unsafe.Add(a, _consts[4]))
	al = ez
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3887(m, al, 16865023, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		j = al
		k = aP
		l = aQ
		n = aR
		r = a5
		p = a1
		o = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = au
	eE = *(*int32)(unsafe.Add(a, _consts[10]))
	am = eE
	an = g + 16
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3887(m, am, 16882794, an)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		j = am
		k = an
		l = aS
		n = aT
		r = a6
		p = au
		o = 9
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = U
	eJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = eJ
	ar = g + 32
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3887(m, aq, 16882794, ar)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		j = aq
		k = ar
		l = ao
		n = ap
		r = aw
		p = U
		o = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eO = *(*int32)(unsafe.Add(a, _consts[4]))
	as = eO
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3887(m, as, 16865023, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		j = as
		k = aW
		l = aX
		n = aY
		r = a7
		p = a2
		o = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	eT = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = eT
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3887(m, aZ, 16865023, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		j = aZ
		k = b0
		l = b1
		n = b2
		r = b8
		p = b4
		o = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8141(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dK, dL, dM, dN, dO, A, dP, dQ, dR, dS, dT, dU, dV, P, b6 int32
	var v, b7, as, at, bc, dW, dX, dY, dZ, d0, d1, d2, e, d3, b8, b9 int32
	var bd, f, d4, ca, V, d5, d6, d7, d8, d9, W, ea, eb, ec, ed, ee int32
	var w, X, Y, cb, cc, ef, eg, eh, ei, ej, ek, el, au, em, en, cd int32
	var Q, Z, eo, ep, ce, cf, be, aa, ab, eq, av, bf, bg, er, cg, es int32
	var et, ch, eu, ci, ev, aw, ew, ac, ad, ae, ex, cj, ey, ez, ck, cl int32
	var cm, eA, eB, eC, bh, eD, eE, eF, bi, bj, bk, bl, eG, eH, eI, eJ int32
	var eK, eL, af, eM, eN, eO, cn, eP, d, eQ, eR, ax, eS, eT, co, eU int32
	var c, eV, ay, ag, s, eW, eX, eY, az, eZ, cp, cq, bm, e0, cr, e1 int32
	var e2, e3, e4, e5, bn, e6, cs, e7, e8, e9, fa, fb, fc, fd, ct, fe int32
	var cu, ff, aA, fg, cv, cw, fh, fi, x, fj, cx, cy, cz, fk, cA, fl int32
	var fm, fn, fo, fp, fq, fr, bo, fs, ft, fu, bp, fv, bq, fw, cB, fx int32
	var cC, t, fy, aB, fz, ah, fA, cD, fB, cE, fC, fD, br, fE, cF, fF int32
	var cG, ai, aj, fG, aC, fH, cH, fI, fJ, fK, fL, fM, aD, fN, fO, fP int32
	var fQ, bs, bt, ak, cI, fR, fS, fT, fU, fV, fW, fX, cJ, fY, fZ, bu int32
	var bv, f0, cK, f1, f2, cL, f3, f4, f5, f6, f7, f8, f9, aE, ga, gb int32
	var gc, cM, gd, cN, ge, bw, gf, gg, aF, gh, cO, aG, gi, cP, gj, cQ int32
	var aH, aI, aJ, aK, gk, gl, gm, bx, gn, R, by, bz, aL, gp, cR, gq int32
	var gr, cS, gs, cT, cU, cV, cW, aM, I, bA, J, gt, bB, gu, gv, gw int32
	var gx, gy, aN, gz, gA, gB, gC, r, B, cX, cY, gD, gE, gF, gG, gH int32
	var gI, gJ, al, gK, gL, bC, aO, aP, gM, cZ, c0, c1, bD, gN, c2, gO int32
	var gP, bE, gQ, u, aQ, gR, am, gS, gT, aR, gU, bF, gV, gW, bG, gX int32
	var K, gY, gZ, g0, bH, g1, g2, g3, c3, bI, g4, aS, aT, aU, aV, g5 int32
	var g6, g7, g8, g9, ha, aW, hb, hc, hd, c4, he, q, hf, hg, c5, c6 int32
	var hh, c7, hi, c8, hj, c9, da, L, C, y, D, hk, bJ, hl, hm, hn int32
	var ho, hp, bK, hq, hr, hs, z, db, bL, ht, hu, hv, hw, hx, hy, hz int32
	var bM, hA, hB, dc, dd, hC, bN, bO, hD, de, bP, hE, hF, N, hG, bQ int32
	var hH, hI, hJ, hK, df, hL, dg, dh, hM, di, dj, dk, hN, hO, hP, hQ int32
	var hR, hS, bR, hT, hU, hV, bS, hW, aX, hX, hY, hZ, dl, bT, S, aY int32
	var E, h0, h1, an, h2, dm, h3, h4, h5, dn, h6, do, h7, h8, h9, ao int32
	var T, ia, dp, ib, ic, id, bU, ie, aZ, ig, dq, ih, ii, U, dr, ij int32
	var a0, ik, il, im, in, ds, ap, io, dt, du, bV, ip, dv, dw, iq, a1 int32
	var a2, a3, ir, dx, is, it, iu, iv, iw, a4, ix, iy, iz, iA, bW, bX int32
	var a5, dy, iB, iC, iD, iE, iF, iG, iH, dz, iI, iJ, bY, bZ, iK, dA int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, a6, iU, iV, iW, iX, iY, b0 int32
	var dB, iZ, dC, i0, i1, i2, i3, i4, a7, i5, i6, i7, i8, b1, b2, a8 int32
	var dD, i9, ja, jb, jc, jd, je, jf, dE, jg, jh, b3, b4, ji, dF, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, a9, js, jt, ju, jv, jw, g, h int32
	var i, j, k, l, n, jx, jy, jz, jA, jB, jC, F, jD, jE, jF int32
	var jG, aq, dG, jH, dH, ba, bb, ar, jI, jJ, O, dI, dJ, G, b5, p int64
	var o int64
	_, _ = iL, jj
	H = 0
	dK = m.G1
	if dK == 2 {
		goto v
	}
	P = l0
	b6 = H
	v = H
	b7 = H
	as = H
	at = H
	bc = H
	aq = 0
w:
	dW = m.G1
	if dW == 2 {
		goto x
	}
	e = H
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	bd = b6
	f = b7
A:
	d4 = m.G1
	ca = 0
	if base.B2i32(d4 == ca)|base.B2i32(e == ca) != 0 {
		goto B
	}
	d = bc
C:
	eQ = m.G1
	if eQ == 0 {
		goto D
	}
	ax = bd
E:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	c = as
G:
	eV = m.G1
	if eV == 0 {
		goto H
	}
	ay = P
	ag = ax
	s = at
I:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	eY = m.G1
	if eY == 0 {
		goto L
	}
	az = ay
	ba = aq
M:
	eZ = m.G1
	if eZ == 0 {
		goto N
	}
	bm = az
	ar = ba
O:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	bq = bm
Q:
	fw = m.G1
	if fw == 0 {
		t = bq
		p = ar
		goto l
	}
	cB = bq
	b5 = ar
R:
	fx = m.G1
	if fx != 0 {
		goto S
	}
	cC = base.I32_wrap_i64(b5)
T:
	t = cC
	p = b5
l:
	fy = m.G1
	if fy != 0 {
		goto U
	}
	aB = base.B2i32(t == 1)
V:
	fz = m.G1
	if fz == 0 {
		goto W
	}
	ah = aB
X:
	fA = m.G1
	if ah != 0 {
		goto Y
	}
	cD = 1
Z:
	if cD != 0 {
		goto aa
	}
	cF = ah
ab:
	fF = m.G1
	if fF == 0 {
		goto ac
	}
	ai = cF
	aj = v
ad:
	fG = m.G1
	if fG == 0 {
		goto ae
	}
	aC = t
af:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	cN = aC
ah:
	ge = m.G1
	if ge == 0 {
		goto ai
	}
	aH = cN
	aI = ai
	aJ = aj
	aK = s
aj:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	bx = aH
al:
	gn = m.G1
	if gn == 0 {
		bT = bx
		S = aI
		aY = aJ
		E = aK
		goto m
	}
	R = bx
	by = aI
	bz = aJ
	aL = aK
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
	cS = by
ao:
	gs = m.G1
	if gs == 0 {
		goto ap
	}
	cV = cS
	cW = bz
aq:
	aM = R
	I = cV
	bA = cW
	J = aL
ar:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
	q = bA
at:
	hf = m.G1
	if hf == 0 {
		goto au
	}
	c9 = aM
	da = q
av:
	L = c9
	C = I
	y = da
	D = J
b:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
	aX = L
ax:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto ay
	}
	dl = aX
az:
	bT = dl
	S = C
	aY = y
	E = D
m:
	h0 = m.G1
	if h0 == 0 {
		goto aA
	}
	an = bT
aB:
	h2 = m.G1
	if an != 0 {
		goto aC
	}
	dm = 1
aD:
	if dm != 0 {
		goto aE
	}
	do = an
aF:
	h7 = m.G1
	if h7 == 0 {
		goto aG
	}
	ao = do
	T = aY
aH:
	ia = m.G1
	if ao != 0 {
		goto aI
	}
	dp = 1
aJ:
	if dp != 0 {
		goto aK
	}
	aZ = ao
aL:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	U = aZ
aN:
	dr = 1
	ij = m.G1
	if ij != 0 {
		goto aO
	}
	a0 = base.B2i32(U&dr == 0)
aP:
	ik = m.G1
	if a0|ik == 0 {
		ap = U >> (uint(dr) % 32)
		goto aQ
	}
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(e == 14) != 0 {
		goto aR
	}
	ds = U
aS:
	ap = ds
aQ:
	io = m.G1
	if io == 0 {
		goto aT
	}
	a1 = ap
	a2 = a0
	a3 = T
aU:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(e == 15) != 0 {
		goto aV
	}
aW:
	iY = m.G1
	if iY == 0 {
		goto aX
	}
	dB = a1
aY:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 16) != 0 {
		goto aZ
	}
d:
	jw = m.G1
	if jw == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 36
	dO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jG = *(*int64)(unsafe.Add(a, uint32(A)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	P = dP
	b6 = dV
	v = dQ
	b7 = dR
	as = dS
	at = dT
	bc = dU
	aq = jG
	goto w
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = n
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 36
	m.StepsLeft = b
	return 0
x:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	e = d2
	goto y
z:
	b8 = m.G0
	b9 = b8 - 80
	m.G0 = b9
	bd = b8
	f = b9
	goto A
B:
	V = 0
	d5 = m.G1
	if d5 == 2 {
		goto a1
	}
	w = P
	X = V
	Y = V
	cb = V
	cc = V
a2:
	ef = m.G1
	if ef == 2 {
		goto a3
	}
	au = V
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	Q = cb
	Z = cc
a6:
	eo = m.G1
	if eo == 0 {
		goto a7
	}
	be = X
	aa = Y
	ab = Q
a8:
	eq = m.G1
	if eq == 0 {
		goto a9
	}
	bg = be
ba:
	er = m.G1
	cg = 0
	if base.B2i32(er == cg)|base.B2i32(au == cg) != 0 {
		goto bb
	}
bc:
	et = m.G1
	if et == 0 {
		goto bd
	}
	ch = bg
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	ac = ch
	ad = aa
	ae = ab
e:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(au == 1) != 0 {
		goto bg
	}
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	ck = ac
	cl = ad
	cm = ae
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	bh = ck
bl:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(au == 2) != 0 {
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
n:
	eP = m.G1
	if eP == 1 {
		g = P
		h = bd
		i = v
		j = as
		k = at
		l = bc
		o = aq
		n = 0
		goto a
	}
	d = cn
	goto C
a1:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(W)+16))
	w = ea
	X = eb
	Y = ee
	cb = ec
	cc = ed
	goto a2
f:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bl
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = w
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bj
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	cn = 0
	goto n
a3:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	au = el
	goto a4
a5:
	en = m.G0
	cd = en - 16
	m.G0 = cd
	Q = base.B2i32(w == 0)
	Z = cd
	goto a6
a7:
	if Q != 0 {
		ac = X
		ad = Y
		ae = Q
		goto e
	}
	if w&3 != 0 {
		ac = X
		ad = Y
		ae = Q
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if ep&31 != 12 {
		ac = X
		ad = Y
		ae = Q
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cf = ce & -2
	be = cf
	aa = ce
	ab = cf
	goto a8
a9:
	av = be
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 18076992 {
		ch = av
		goto be
	}
	bf = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if bf != 0 {
		av = bf
		goto bp
	}
	bg = bf
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3913(m, ab, 18076992)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bi = bg
		bj = aa
		bk = ab
		bl = 0
		goto f
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	ci = w + 20
	if aa&1 == 0 {
		goto bq
	}
	aw = ci
br:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(aw+28))))
	if ew&14336 == 6144 {
		ck = aw
		cl = aa
		cm = ab
		goto bj
	}
	m.G0 = Z + 16
	cn = aw
	goto n
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(ci)))
	aw = ev
	goto br
bg:
	m.StepsLeft = b - 1
	Fn3914(m, w, 16875815)
	a = m.M
	b = m.StepsLeft
	cj = 1
	ey = m.G1
	if ey == cj {
		bi = ac
		bj = ad
		bk = ae
		bl = cj
		goto f
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eB = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	eC = Fn5948(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z))) = eC
	bh = eB
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3887(m, bh, 16992442, Z)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bi = bh
		bj = cl
		bk = cm
		bl = 2
		goto f
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eR = *(*int32)(unsafe.Add(a, _consts[76]))
	ax = eR
	goto E
F:
	m.StepsLeft = b - 1
	eT = Fn8186(m, 16917928, 17, P, ax)
	a = m.M
	b = m.StepsLeft
	co = 1
	eU = m.G1
	if eU == co {
		g = P
		h = ax
		i = v
		j = as
		k = at
		l = d
		o = aq
		n = co
		goto a
	}
	c = eT
	goto G
H:
	dG = 2000000001
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dG
	jH = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = jH
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = dG
	ay = f + 48
	ag = f + 56
	s = f + 72
	goto I
J:
	m.StepsLeft = b - 1
	Fn8187(m, s, ag, ay)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		g = ay
		h = ag
		i = v
		j = c
		k = s
		l = d
		o = aq
		n = 2
		goto a
	}
	goto K
L:
	dH = *(*int64)(unsafe.Add(a, uint32(f)+72))
	az = base.B2i32(dH&1 == 0)
	ba = dH
	goto M
N:
	if az != 0 {
		cB = az
		b5 = ba
		goto R
	}
	bb = ba >> 1
	cp = base.B2i32(2147483647 < uint64(bb+1073741824))
	if cp != 0 {
		bm = cp
		ar = bb
		goto O
	}
	cq = 1
	t = base.I32_wrap_i64(bb)<<(uint(cq)%32) | cq
	p = bb
	goto l
P:
	cr = 0
	e1 = m.G1
	if e1 == 2 {
		goto bs
	}
	O = ar
	cs = cr
	dI = 0
bt:
	e7 = m.G1
	if e7 == 2 {
		goto bu
	}
	ct = cr
bv:
	fe = m.G1
	if fe == 0 {
		goto bw
	}
	aA = cs
	G = dI
bx:
	fg = m.G1
	cv = 0
	if base.B2i32(fg == cv)|base.B2i32(ct == cv) != 0 {
		goto by
	}
	x = aA
bz:
	fj = m.G1
	if fj == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fv = m.G1
	if fv == 1 {
		g = bm
		h = ag
		i = v
		j = c
		k = s
		l = d
		o = ar
		n = 3
		goto a
	}
	bq = bp
	goto Q
bs:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 20
	e5 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(e5)))
	jI = *(*int64)(unsafe.Add(a, uint32(bn)))
	jJ = *(*int64)(unsafe.Add(a, uint32(bn)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	O = jI
	cs = e6
	dI = jJ
	goto bt
bB:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = O
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(bo)+12)) = G
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	bp = 0
	goto g
bu:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ct = fd
	goto bv
bw:
	if !(uint64(O+1073741824) <= 2147483647) {
		dJ = O >> 63
		ff = *(*int32)(unsafe.Add(a, _consts[38]))
		aA = ff
		G = dJ ^ O - dJ
		goto bx
	}
	cu = 1
	bp = base.I32_wrap_i64(O)<<(uint(cu)%32) | cu
	goto g
by:
	cw = 1
	m.StepsLeft = b - 1
	fh = Fn3147(m, aA, 2, cw)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cw {
		goto bB
	}
	x = fh
	goto bz
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&16384 != 0 {
		goto bC
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int64)(unsafe.Add(a, uint32(fk))) = G
	if 4294967296 <= uint64(G) {
		goto bD
	}
	cA = base.B2i32(base.I32_wrap_i64(G) != 0)
bE:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cA
bF:
	if O < 0 {
		goto bG
	}
bH:
	bp = x
	goto g
bC:
	*(*int64)(unsafe.Add(a, uint32(x+12))) = G
	if base.I32_wrap_i64(G) != 0 {
		goto bI
	}
	cy = 0
bJ:
	if 4294967296 <= uint64(G) {
		goto bK
	}
	cz = cy
bL:
	*(*int32)(unsafe.Add(a, uint32(x))) = cx&-16744449 | cz
	goto bF
bI:
	cy = 32768
	goto bJ
bK:
	cz = 65536
	goto bL
bD:
	cA = 2
	goto bE
bG:
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = fl & -8193
	goto bH
S:
	cC = cB
	goto T
U:
	aB = ag
	goto V
W:
	if aB != 0 {
		bT = t
		S = aB
		aY = v
		E = s
		goto m
	}
	ah = t & 1
	goto X
Y:
	cD = fA
	goto Z
aa:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 4) != 0 {
		goto bM
	}
	br = ah
bN:
	fE = m.G1
	if fE == 0 {
		aM = t
		I = br
		bA = v
		J = s
		goto ar
	}
	cF = br
	goto ab
bM:
	cE = 1
	m.StepsLeft = b - 1
	fC = Fn7455(m, c, 16990496, cE)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == cE {
		g = t
		h = ah
		i = v
		j = c
		k = s
		l = d
		o = p
		n = 4
		goto a
	}
	br = fC
	goto bN
ac:
	cG = t >> 1
	ai = base.B2i32(999999999 < cG)
	aj = cG
	goto ad
ae:
	if ai != 0 {
		R = t
		by = ai
		bz = aj
		aL = s
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aj
	aC = f + 32
	goto af
ag:
	cH = 0
	fI = m.G1
	if fI == 2 {
		goto bO
	}
	bs = c
	bt = 16892266
	ak = aC
	cI = cH
bP:
	fR = m.G1
	if fR == 2 {
		goto bQ
	}
	cJ = cH
bR:
	fY = m.G1
	if fY == 0 {
		goto bS
	}
	bv = cI
bT:
	f0 = m.G1
	cK = 0
	if base.B2i32(f0 == cK)|base.B2i32(cJ == cK) != 0 {
		goto bU
	}
	cL = ak
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		g = aC
		h = ai
		i = aj
		j = c
		k = s
		l = d
		o = p
		n = 5
		goto a
	}
	cN = cM
	goto ah
bO:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	fO = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bs = fN
	bt = fO
	ak = fP
	cI = fQ
	goto bP
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bs
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bv
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cM = 0
	goto o
bQ:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cJ = fX
	goto bR
bS:
	fZ = m.G0
	bu = fZ - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ak
	bv = bu
	goto bT
bU:
	m.StepsLeft = b - 1
	f1 = Fn7330(m, bs, bt, ak)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bX
	}
	cL = f1
	goto bV
bW:
	m.G0 = bv + 16
	cM = cL
	goto o
ai:
	bw = c + 16
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	gg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = gg
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf&8192 != 0 {
		goto bZ
	}
	cO = bw
b0:
	aG = aF - 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cO+aG))))
	cP = base.B2i32(gi != 48)
	if cP == 0 {
		goto b1
	}
	cQ = cP
b2:
	aH = aG + 1
	aI = bw
	aJ = cQ
	aK = aG
	goto aj
bZ:
	gh = *(*int32)(unsafe.Add(a, uint32(bw)))
	cO = gh
	goto b0
b1:
	gj = base.B2i32(0 < aF)
	if 0 < aF {
		aF = aG
		goto bY
	}
	cQ = gj
	goto b2
ak:
	m.StepsLeft = b - 1
	gl = Fn7418(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		g = aH
		h = aI
		i = aJ
		j = c
		k = aK
		l = d
		o = p
		n = 6
		goto a
	}
	bx = gl
	goto al
an:
	cR = 1
	m.StepsLeft = b - 1
	gq = Fn7455(m, c, 16990496, cR)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == cR {
		g = R
		h = by
		i = bz
		j = c
		k = aL
		l = d
		o = p
		n = 7
		goto a
	}
	cS = gq
	goto ao
ap:
	cT = 3
	cU = base.B2i32(R&-2 == 2000000000)
	if R&-2 == 2000000000 {
		L = R
		C = cU
		y = cT
		D = aL
		goto b
	}
	cV = cU
	cW = cT
	goto aq
as:
	bB = 0
	gu = m.G1
	if gu == 2 {
		goto b3
	}
	r = aM
	B = 2000000001
	cX = bB
	cY = bB
b4:
	gD = m.G1
	if gD == 2 {
		goto b5
	}
	al = bB
b6:
	gK = m.G1
	if gK == 0 {
		goto b7
	}
	aO = cX
	aP = cY
b8:
	gM = m.G1
	if gM == 0 {
		goto b9
	}
	bD = aO
ca:
	gN = m.G1
	c2 = 0
	if base.B2i32(gN == c2)|base.B2i32(al == c2) != 0 {
		goto cb
	}
	bE = B
cc:
	gQ = m.G1
	if gQ == 0 {
		bI = bE
		goto p
	}
	u = bE
	aQ = bD
h:
	gR = m.G1
	if gR != 0 {
		goto cd
	}
	am = base.B2i32(u == 0)
ce:
	gS = m.G1
	if gS == 0 {
		goto cf
	}
	aR = u
cg:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(al == 1) != 0 {
		goto ch
	}
	bG = aR
ci:
	gX = m.G1
	if gX == 0 {
		bI = bG
		goto p
	}
	K = bG
i:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(al == 2) != 0 {
		goto cj
	}
	bH = r
ck:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(al == 3) != 0 {
		goto cl
	}
	c3 = K
cm:
	bI = c3
p:
	g4 = m.G1
	if g4 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	he = m.G1
	if he == 1 {
		g = aM
		h = I
		i = bA
		j = c
		k = J
		l = d
		o = p
		n = 8
		goto a
	}
	q = c4
	goto at
b3:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(aN)))
	gA = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	r = gz
	B = gC
	cX = gA
	cY = gB
	goto b4
c:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aV
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aP
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	c4 = 0
	goto q
b5:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	al = gJ
	goto b6
b7:
	gL = m.G0
	bC = gL - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = B
	aO = base.B2i32(r == 0)
	aP = bC
	goto b8
b9:
	if aO != 0 {
		u = B
		aQ = aO
		goto h
	}
	cZ = r & 3
	if cZ != 0 {
		u = B
		aQ = cZ
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	c1 = base.B2i32(c0&31 != 14)
	if c0&31 != 14 {
		u = B
		aQ = c1
		goto h
	}
	bD = c1
	goto ca
cb:
	m.StepsLeft = b - 1
	gO = Fn3399(m, r, B)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		aS = r
		aT = B
		aU = bD
		aV = 0
		goto c
	}
	bE = gO
	goto cc
cd:
	am = aQ
	goto ce
cf:
	if am != 0 {
		K = u
		goto i
	}
	if u&3 != 0 {
		K = u
		goto i
	}
	gT = *(*int32)(unsafe.Add(a, uint32(u)))
	if gT&31 != 4 {
		K = u
		goto i
	}
	aR = aP + 12
	goto cg
ch:
	bF = 1
	m.StepsLeft = b - 1
	gV = Fn8603(m, r, 3729, bF, aR)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == bF {
		aS = r
		aT = aR
		aU = am
		aV = bF
		goto c
	}
	bG = gV
	goto ci
cj:
	m.StepsLeft = b - 1
	gZ = Fn5983(m, r, 15, 16850819, 16831423)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aS = r
		aT = K
		aU = am
		aV = 2
		goto c
	}
	bH = gZ
	goto ck
cl:
	m.StepsLeft = b - 1
	g2 = Fn6770(m, bH, K)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aS = bH
		aT = K
		aU = am
		aV = 3
		goto c
	}
	c3 = g2
	goto cm
cn:
	m.G0 = aP + 16
	c4 = bI
	goto q
au:
	hg = base.B2i32(q == 0)
	if q == 0 {
		L = hg
		C = I
		y = q
		D = J
		goto b
	}
	c5 = q & 3
	if c5 != 0 {
		L = c5
		C = I
		y = q
		D = J
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	hh = base.B2i32(c6&31 != 15)
	if c6&31 != 15 {
		L = hh
		C = I
		y = q
		D = J
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	hi = base.B2i32(c7 != 3)
	if c7 != 3 {
		L = hi
		C = I
		y = q
		D = J
		goto b
	}
	c8 = q + 12
	hj = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = c8
	da = hj
	goto av
aw:
	bJ = 0
	hl = m.G1
	if hl == 2 {
		goto co
	}
	z = y
	db = bJ
	bL = bJ
cp:
	ht = m.G1
	if ht == 2 {
		goto cq
	}
	bM = bJ
cr:
	hA = m.G1
	if hA == 0 {
		goto cs
	}
	bO = db
ct:
	hD = m.G1
	de = 0
	if base.B2i32(hD == de)|base.B2i32(bM == de) != 0 {
		goto cu
	}
	N = bO
cv:
	hG = m.G1
	if hG != 0 {
		goto cw
	}
	bQ = base.B2i32(N == 0)
cx:
	hH = m.G1
	if hH == 0 {
		goto cy
	}
cz:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bM == 1) != 0 {
		goto cA
	}
	dg = N
cB:
	dh = dg
cC:
	hM = m.G1
	if hM == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		g = L
		h = C
		i = y
		j = c
		k = D
		l = d
		o = p
		n = 9
		goto a
	}
	aX = bS
	goto ax
co:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 12
	hp = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(bK)))
	hr = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	z = hq
	db = hs
	bL = hr
	goto cp
r:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dk
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = dj
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	bS = 0
	goto j
cq:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	bM = hz
	goto cr
cs:
	hB = base.B2i32(z == 0)
	if z == 0 {
		bN = hB
		goto k
	}
	dc = z & 3
	if dc != 0 {
		bN = dc
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	hC = base.B2i32(dd&31 != 5)
	if dd&31 != 5 {
		bN = hC
		goto k
	}
	bS = z
	goto j
k:
	bO = bN
	goto ct
cu:
	bP = 0
	m.StepsLeft = b - 1
	hE = Fn8516(m, z, 3473, bP, bP)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		di = bO
		dj = bL
		dk = bP
		goto r
	}
	N = hE
	goto cv
cw:
	bQ = bL
	goto cx
cy:
	if bQ != 0 {
		goto s
	}
	if N&3 != 0 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(N)))
	if hI&31 == 5 {
		dh = N
		goto cC
	}
s:
	goto cz
cA:
	m.StepsLeft = b - 1
	hK = Fn5963(m, z)
	a = m.M
	b = m.StepsLeft
	df = 1
	hL = m.G1
	if hL == df {
		di = N
		dj = bQ
		dk = df
		goto r
	}
	dg = hK
	goto cB
cD:
	bS = dh
	goto j
ay:
	m.StepsLeft = b - 1
	hY = Fn7526(m, c, aX)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		g = aX
		h = C
		i = y
		j = c
		k = D
		l = d
		o = p
		n = 10
		goto a
	}
	dl = hY
	goto az
aA:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	an = base.B2i32(h1&14336 != 2048)
	goto aB
aC:
	dm = h2
	goto aD
aE:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 11) != 0 {
		goto cE
	}
	dn = an
cF:
	h6 = m.G1
	if h6 == 0 {
		goto d
	}
	do = dn
	goto aF
cE:
	m.StepsLeft = b - 1
	h4 = Fn7455(m, c, 16934078, 4)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		g = an
		h = S
		i = aY
		j = c
		k = E
		l = d
		o = p
		n = 11
		goto a
	}
	dn = h4
	goto cF
aG:
	h8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	h9 = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = h9
	T = h8
	goto aH
aI:
	dp = ia
	goto aJ
aK:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(e == 12) != 0 {
		goto cG
	}
	bU = ao
cH:
	ie = m.G1
	if ie == 0 {
		goto cI
	}
cJ:
	aZ = bU
	goto aL
cG:
	m.StepsLeft = b - 1
	ic = Fn7829(m, 16890578, 5)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = ao
		h = S
		i = T
		j = c
		k = E
		l = d
		o = p
		n = 12
		goto a
	}
	bU = ic
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[77])) = bU
	goto cJ
aM:
	dq = 0
	m.StepsLeft = b - 1
	ih = Fn8516(m, T, aZ, dq, dq)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		g = aZ
		h = S
		i = T
		j = c
		k = E
		l = d
		o = p
		n = 13
		goto a
	}
	U = ih
	goto aN
aO:
	a0 = S
	goto aP
aR:
	m.StepsLeft = b - 1
	im = Fn5792(m, U)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		g = U
		h = a0
		i = T
		j = c
		k = E
		l = d
		o = p
		n = 14
		goto a
	}
	ds = im
	goto aS
aT:
	if ap < 0 {
		goto cK
	}
	dt = 43
cL:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dt
	du = ap >> 31
	bV = du ^ ap - du
	ip = base.I32_div_s(bV, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ip
	dv = 60
	dw = base.I32_div_s(bV, dv)
	iq = base.I32_rem_s(dw, dv)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = iq
	a1 = bV
	a2 = f + 16
	a3 = dw
	goto aU
cK:
	dt = 45
	goto cL
aV:
	dx = 0
	is = m.G1
	if is == 2 {
		goto cM
	}
	bW = c
	bX = 16902262
	a5 = a2
	dy = dx
cN:
	iB = m.G1
	if iB == 2 {
		goto cO
	}
	dz = dx
cP:
	iI = m.G1
	if iI == 0 {
		goto cQ
	}
	bZ = dy
cR:
	iK = m.G1
	dA = 0
	if base.B2i32(iK == dA)|base.B2i32(dz == dA) != 0 {
		goto cS
	}
cT:
	iN = m.G1
	if iN == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iX = m.G1
	if iX == 1 {
		g = a1
		h = a2
		i = a3
		j = c
		k = E
		l = d
		o = p
		n = 15
		goto a
	}
	goto aW
cM:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 16
	iw = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(a4)))
	iy = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	bW = ix
	bX = iy
	a5 = iz
	dy = iA
	goto cN
cV:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = 0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bZ
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 16
	goto t
cO:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dz = iH
	goto cP
cQ:
	iJ = m.G0
	bY = iJ - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = a5
	bZ = bY
	goto cR
cS:
	m.StepsLeft = b - 1
	iL = Fn7330(m, bW, bX, a5)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto cV
	}
	goto cT
cU:
	m.G0 = bZ + 16
	goto t
aX:
	b0 = a1 - a3*60
	if b0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	dB = b0
	goto aY
aZ:
	dC = 0
	i0 = m.G1
	if i0 == 2 {
		goto cW
	}
	b1 = c
	b2 = 16902269
	a8 = f
	dD = dC
cX:
	i9 = m.G1
	if i9 == 2 {
		goto cY
	}
	dE = dC
cZ:
	jg = m.G1
	if jg == 0 {
		goto c0
	}
	b4 = dD
c1:
	ji = m.G1
	dF = 0
	if base.B2i32(ji == dF)|base.B2i32(dE == dF) != 0 {
		goto c2
	}
c3:
	jl = m.G1
	if jl == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jv = m.G1
	if jv == 1 {
		g = dB
		h = a2
		i = a3
		j = c
		k = E
		l = d
		o = p
		n = 16
		goto a
	}
	goto d
cW:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 16
	i4 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	b1 = i5
	b2 = i6
	a8 = i7
	dD = i8
	goto cX
c5:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b4
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 16
	goto u
cY:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dE = jf
	goto cZ
c0:
	jh = m.G0
	b3 = jh - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = a8
	b4 = b3
	goto c1
c2:
	m.StepsLeft = b - 1
	jj = Fn7330(m, b1, b2, a8)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = b4 + 16
	goto u
a0:
	m.G0 = f + 80
	m.StepsLeft = b
	return c
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dg, dh, di, dj, dk, h, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, e, c, z, ah, ai, b4, N, b5, O, P, dv, dw, dx, dy, dz int32
	var dA, dB, j, dC, dD, aj, ak, A, dE, b6, dF, dG, a8, dH, a9, ba int32
	var bb, bc, al, dI, dJ, b7, dK, am, dL, dM, an, b8, d, b9, ao, Q int32
	var ap, F, dN, aq, dO, dP, dQ, bd, dR, dS, be, dT, ar, R, dU, bf int32
	var bg, ca, cb, bh, G, dV, bi, dW, dX, dY, dZ, d0, cc, d1, d2, cd int32
	var ce, d3, d4, d5, d6, d7, d8, d9, cf, ea, eb, cg, ec, as, at, ed int32
	var ee, ch, au, ef, ci, eg, eh, cj, bj, ei, ej, ek, el, em, en, eo int32
	var ck, ep, eq, er, cl, es, n, et, eu, cm, ev, cn, H, av, ew, aw int32
	var ex, ey, S, ax, T, ez, eA, eB, ay, eC, co, eD, cp, cq, I, az int32
	var aA, aB, cr, eE, cs, aC, aD, aE, aF, aG, eF, bk, ct, cu, bl, f int32
	var U, V, W, eG, X, eH, eI, eJ, aH, B, eK, aI, eL, eM, eN, eO int32
	var eP, Y, eQ, eR, eS, eT, eU, k, l, cv, cw, cx, eV, eW, eX, eY int32
	var eZ, e0, e1, aJ, e2, e3, cy, C, bm, e4, e5, e6, bn, e7, e8, bo int32
	var e9, fa, fb, aK, bp, bq, fc, cz, fd, fe, aL, ff, fg, aM, fh, fi int32
	var cA, fj, br, fk, fl, fm, fn, fo, bs, bt, bu, fp, fq, fr, fs, ft int32
	var fu, Z, fv, fw, fx, fy, fz, fA, fB, D, fC, cB, fD, bv, bw, cC int32
	var cD, cE, fE, cF, cG, aN, bx, fF, fG, cH, aO, fH, fI, fJ, fK, fL int32
	var fM, by, fN, fO, fP, aP, bz, bA, fQ, fR, fS, fT, fU, fV, fW, bB int32
	var fX, cI, fY, fZ, bC, f0, cJ, f1, f2, cK, cL, f3, f4, f5, f6, f7 int32
	var f8, bD, f9, ga, gb, gc, gd, cM, bE, bF, bG, ge, gf, bH, cN, cO int32
	var gg, gh, cP, cQ, cR, bI, aQ, aR, aS, gi, gj, gk, gl, gm, gn, aa int32
	var gp, gq, gr, gs, gt, aT, cS, cT, J, aU, gu, gv, gw, gx, gy, gz int32
	var gA, bJ, gB, gC, aV, E, aW, gD, cU, gE, gF, bK, gG, gH, gI, aX int32
	var gJ, bL, ab, gK, bM, cV, gL, gM, bN, cW, gN, gO, bO, cX, gP, gQ int32
	var cY, aY, gR, bP, bQ, bR, bS, cZ, gS, gT, gU, gV, gW, gX, aZ, gY int32
	var gZ, g0, g1, ac, bT, a0, a1, g2, g3, g4, g5, g6, g7, g8, a2, g9 int32
	var ha, c0, hb, c1, hc, hd, a3, he, hf, c2, hg, bU, hh, hi, hj, bV int32
	var bW, bX, hk, hl, hm, hn, ho, hp, a4, hq, hr, hs, c3, ht, hu, hv int32
	var c4, c5, c6, c7, hw, hx, hy, hz, hA, hB, ad, hC, hD, hE, hF, a5 int32
	var ae, a6, af, hG, c8, bY, K, hH, hI, hJ, hK, bZ, b0, c9, da, hL int32
	var hM, hN, hO, b1, db, dc, hP, hQ, dd, hR, hS, hT, hU, o, p, q int32
	var r, s, t, u, v, w, hV, hW, hX, hY, hZ, h0, i, h1, h2, h3 int32
	var h4, x, L, ag, de, b2, a7, b3, h5, df, y int64
	_ = hS
	g = 0
	dg = m.G1
	if dg == 2 {
		goto x
	}
	e = l0
	c = l1
	z = l2
	ah = g
	ai = g
	b4 = g
	N = g
	b5 = g
	O = g
	P = g
	x = 0
y:
	dv = m.G1
	if dv == 2 {
		goto z
	}
	j = g
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	ak = b4
	A = b5
C:
	dE = m.G1
	b6 = 0
	if base.B2i32(dE == b6)|base.B2i32(j == b6) != 0 {
		goto D
	}
	a8 = ak
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	bc = ah
	al = a8
G:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
	am = bc
I:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto J
	}
	an = base.B2i32(am == 0)
K:
	if an != 0 {
		goto L
	}
	b8 = 1
M:
	if b8 != 0 {
		goto N
	}
	cu = am
	bl = an
	f = al
	U = N
	V = O
	W = P
O:
	eG = m.G1
	if eG != 0 {
		goto P
	}
	X = base.B2i32(f == 0)
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	aH = e
	B = bl
S:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
U:
	fz = m.G1
	if fz == 0 {
		goto V
	}
	aN = aH
	bx = B
W:
	fF = m.G1
	if fF == 0 {
		goto X
	}
	aO = c
Y:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
aa:
	gd = m.G1
	if gd == 0 {
		goto ab
	}
	cM = aN
	bE = aO
	bF = X
	bG = bx
	ag = x
ac:
	ge = m.G1
	if ge == 0 {
		goto ad
	}
	cR = cM
ae:
	bI = cR
	aQ = bE
	aR = bF
	aS = bG
	b2 = ag
af:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
ah:
	a5 = bI
	ae = aQ
	a6 = aR
	af = aS
	a7 = b2
c:
	hG = m.G1
	if hG == 0 {
		goto ai
	}
	bY = a5
	K = a6
aj:
	hH = m.G1
	if hH == 0 {
		goto ak
	}
	df = a7
al:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
b:
	hU = m.G1
	if hU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 48
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	h4 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dl
	c = du
	z = dm
	ah = dn
	ai = do
	b4 = dp
	N = dr
	b5 = dq
	O = ds
	P = dt
	x = h4
	goto y
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = w
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = y
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 48
	m.StepsLeft = b
	return 0
z:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	j = dB
	goto A
B:
	dD = m.G0
	aj = dD - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 10
	ak = aj + 8
	A = aj
	goto C
D:
	m.StepsLeft = b - 1
	dF = Fn8457(m, e, c, ak)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		o = e
		p = c
		q = ah
		r = ai
		s = ak
		t = N
		u = O
		v = P
		y = x
		w = 0
		goto a
	}
	a8 = dF
	goto E
F:
	if a8 == 0 {
		goto ao
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a9 != 0 {
		ba = a9
		bb = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ba = a9
	bb = e
h:
	bc = ba
	al = bb
	goto G
ao:
	ba = ah
	bb = 0
	goto h
H:
	m.StepsLeft = b - 1
	dJ = Fn8458(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	dK = m.G1
	if dK == b7 {
		o = e
		p = c
		q = bc
		r = ai
		s = al
		t = N
		u = O
		v = P
		y = x
		w = b7
		goto a
	}
	am = dJ
	goto I
J:
	an = ai
	goto K
L:
	b8 = dL
	goto M
N:
	d = am
	b9 = an
	ao = al
	Q = N
	ap = O
	F = P
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN != 0 {
		goto aq
	}
	aq = A + 8
ar:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 2) != 0 {
		goto as
	}
	bd = aq
at:
	dR = m.G1
	if dR == 0 {
		goto au
	}
	ar = bd
	R = ao
av:
	dU = m.G1
	if dU == 0 {
		goto aw
	}
	bh = ar
	G = ap
ax:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 3) != 0 {
		goto ay
	}
	n = Q
az:
	et = m.G1
	if et == 0 {
		goto aA
	}
	H = bh
	av = F
aB:
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	S = n
	ax = G
	T = av
aD:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 4) != 0 {
		goto aE
	}
	ay = ax
aF:
	eC = m.G1
	if eC == 0 {
		goto aG
	}
	cp = H
	cq = ay
aH:
	I = cp
	az = S
	aA = cq
	aB = T
d:
	if I != 0 {
		goto aI
	}
	cr = d + 16
aJ:
	eE = m.G1
	if eE != 0 {
		goto aK
	}
	cs = cr
aL:
	aC = I
	aD = az
	aE = aA
	aF = aB
	aG = cs
i:
	eF = m.G1
	if eF == 0 {
		goto aM
	}
	ct = aG
aN:
	cu = ct
	bl = aC
	f = R
	U = aD
	V = aE
	W = aF
	goto O
aq:
	aq = b9
	goto ar
as:
	m.StepsLeft = b - 1
	dP = Fn8457(m, d, c, aq)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = e
		p = c
		q = d
		r = aq
		s = ao
		t = Q
		u = ap
		v = F
		y = x
		w = 2
		goto a
	}
	bd = dP
	goto at
au:
	if bd == 0 {
		be = ao
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if dS != 0 {
		be = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	be = d
j:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ar = base.B2i32(dT&1 == 0)
	R = be
	goto av
aw:
	if ar == 0 {
		goto aO
	}
	ca = ar
	cb = ap
aP:
	aC = ca
	aD = Q
	aE = cb
	aF = F
	aG = d + 16
	goto i
aQ:
	bh = bg
	G = bf
	goto ax
aO:
	bf = d + 96
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		goto aQ
	}
	ca = bg
	cb = bf
	goto aP
ay:
	bi = 0
	dW = m.G1
	if dW == 2 {
		goto aR
	}
	cd = bi
	ce = bi
aS:
	d3 = m.G1
	if d3 == 2 {
		goto aT
	}
	cf = bi
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	as = cd
	at = ce
aW:
	ed = m.G1
	if ed == 0 {
		goto aX
	}
	au = as
aY:
	ef = m.G1
	ci = 0
	if base.B2i32(ef == ci)|base.B2i32(cf == ci) != 0 {
		goto aZ
	}
	cj = au
a0:
	bj = cj
k:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	es = m.G1
	if es == 1 {
		o = e
		p = c
		q = d
		r = bh
		s = R
		t = Q
		u = G
		v = F
		y = x
		w = 3
		goto a
	}
	n = cl
	goto az
aR:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = d1
	ce = d2
	goto aS
a2:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = au
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = at
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	cl = 0
	goto l
aT:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	cf = d9
	goto aU
aV:
	eb = m.G0
	cg = eb - 16
	m.G0 = cg
	ec = *(*int32)(unsafe.Add(a, _consts[41]))
	as = ec
	at = cg
	goto aW
aX:
	if as == 0 {
		goto a3
	}
	ee = *(*int32)(unsafe.Add(a, _consts[42]))
	if ee == 0 {
		bj = as
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ch
	au = ch
	goto aY
a3:
	bj = 18712896
	goto k
aZ:
	m.StepsLeft = b - 1
	eg = Fn8755(m, au)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto a2
	}
	cj = eg
	goto a0
a1:
	m.G0 = at + 16
	cl = bj
	goto l
aA:
	if n == 0 {
		goto m
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if eu != 0 {
		goto m
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if cm == 0 {
		aC = cm
		aD = n
		aE = G
		aF = F
		aG = d + 16
		goto i
	}
m:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cn = 0
	H = cn
	av = base.B2i32(ev&1 == cn)
	goto aB
aC:
	if av != 0 {
		I = H
		az = n
		aA = G
		aB = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ex = base.B2i32(aw == 0)
	if aw == 0 {
		I = H
		az = n
		aA = aw
		aB = ex
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	S = ey
	ax = aw
	T = A + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	eA = Fn7354(m, ax, S, T)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		o = e
		p = c
		q = d
		r = H
		s = R
		t = S
		u = ax
		v = T
		y = x
		w = 4
		goto a
	}
	ay = eA
	goto aF
aG:
	co = base.B2i32(ay == 0)
	if ay == 0 {
		I = H
		az = S
		aA = co
		aB = T
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cp = eD
	cq = co
	goto aH
aI:
	cr = I
	goto aJ
aK:
	cs = d
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if bk != 0 {
		d = bk
		b9 = aC
		ao = R
		Q = aD
		ap = aE
		F = aF
		goto ap
	}
	ct = bk
	goto aN
P:
	X = cu
	goto Q
R:
	if X != 0 {
		aN = e
		bx = bl
		goto W
	}
	eI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = eJ
	B = eI
	goto S
T:
	aI = 0
	eL = m.G1
	if eL == 2 {
		goto a4
	}
	k = aH
	l = f
	cv = aI
	cw = aI
	cx = aI
a5:
	eV = m.G1
	if eV == 2 {
		goto a6
	}
	aJ = aI
a7:
	e2 = m.G1
	if e2 == 0 {
		goto a8
	}
	C = cw
	bm = cx
a9:
	e4 = m.G1
	if e4 == 0 {
		goto ba
	}
	aK = k
	bp = cv
	bq = bm
bb:
	fc = m.G1
	cz = 0
	if base.B2i32(fc == cz)|base.B2i32(aJ == cz) != 0 {
		goto bc
	}
	aL = aK
bd:
	ff = m.G1
	if ff == 0 {
		goto be
	}
	aM = l
bf:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aJ == 1) != 0 {
		goto bg
	}
	br = aM
bh:
	fk = m.G1
	if fk == 0 {
		goto bi
	}
bj:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aJ == 2) != 0 {
		goto bk
	}
bl:
	fn = m.G1
	if fn == 0 {
		goto bm
	}
e:
	fo = m.G1
	if fo == 0 {
		goto bn
	}
n:
	fy = m.G1
	if fy == 1 {
		o = aH
		p = c
		q = X
		r = B
		s = f
		t = U
		u = V
		v = W
		y = x
		w = 5
		goto a
	}
	goto U
a4:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 20
	eP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	eR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	k = eQ
	l = eR
	cv = eU
	cw = eS
	cx = eT
	goto a5
f:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = bu
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bs
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bp
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 20
	goto n
a6:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aJ = e1
	goto a7
a8:
	e3 = m.G0
	cy = e3 - 16
	m.G0 = cy
	C = cy
	bm = base.B2i32(k == 0)
	goto a9
ba:
	if bm != 0 {
		goto e
	}
	if k == l {
		goto e
	}
	if k&3 != 0 {
		bn = k
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e5&31 != 28 {
		bn = k
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bn = e6
o:
	if l&3 != 0 {
		bo = l
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if e7&31 != 28 {
		bo = l
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bo = e8
p:
	if bn == bo {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	fa = Fn3904(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fb = Fn8460(m, k)
	a = m.M
	b = m.StepsLeft
	aK = fb
	bp = fa
	bq = e9
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn8329(m, aK)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bs = aK
		bt = l
		bu = 0
		goto f
	}
	aL = fd
	goto bd
be:
	m.StepsLeft = b - 1
	fg = Fn8460(m, l)
	a = m.M
	b = m.StepsLeft
	aM = fg
	goto bf
bg:
	m.StepsLeft = b - 1
	fi = Fn8329(m, aM)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fj = m.G1
	if fj == cA {
		bs = aL
		bt = aM
		bu = cA
		goto f
	}
	br = fi
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3887(m, bq, 16991294, C)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bs = aL
		bt = br
		bu = 2
		goto f
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = C + 16
	goto n
V:
	if f&3 != 0 {
		D = f
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if fA&31 != 28 {
		D = f
		goto q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = fB
q:
	L = *(*int64)(unsafe.Add(a, uint32(D+80)))
	fC = base.B2i32(L != 0)
	if L != 0 {
		cM = fC
		bE = c
		bF = D
		bG = B
		ag = L
		goto ac
	}
	cB = *(*int32)(unsafe.Add(a, _consts[50]))
	if cB != 0 {
		a5 = cB
		ae = c
		a6 = D
		af = B
		a7 = L
		goto c
	}
	fD = m.G0
	bv = 16
	bw = fD - bv
	m.G0 = bw
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	fE = *(*int32)(unsafe.Add(a, uint32(cD+bv)))
	cF = *(*int32)(unsafe.Add(a, uint32(fE+32)))
	m.G0 = bw + bv
	cG = base.B2i32(cF == cE)
	if cF == cE {
		a5 = cG
		ae = c
		a6 = D
		af = B
		a7 = L
		goto c
	}
	bI = cG
	aQ = c
	aR = D
	aS = B
	b2 = L
	goto af
X:
	if c&1 != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fG = Fn7835(m, c)
	a = m.M
	b = m.StepsLeft
	cH = fG
bp:
	aO = cH
	goto Y
bo:
	cH = c<<8 | 14
	goto bp
Z:
	fI = m.G1
	if fI == 2 {
		goto bq
	}
	aP = 16819616
	bz = aN
	bA = aO
br:
	fQ = m.G1
	if fQ == 2 {
		goto bs
	}
	bB = 0
bt:
	fX = m.G1
	cI = 0
	if base.B2i32(fX == cI)|base.B2i32(bB == cI) != 0 {
		goto bu
	}
	bC = aP
bv:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(bB == 1) != 0 {
		goto bw
	}
bx:
	f2 = m.G1
	if f2 == 0 {
		goto by
	}
bz:
	gc = m.G1
	if gc == 1 {
		o = aN
		p = aO
		q = X
		r = bx
		s = f
		t = U
		u = V
		v = W
		y = x
		w = 6
		goto a
	}
	goto aa
bq:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(by)))
	fO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aP = fN
	bz = fO
	bA = fP
	goto br
r:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cL
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cK
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bA
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	goto bz
bs:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	bB = fW
	goto bt
bu:
	m.StepsLeft = b - 1
	fY = Fn7428(m, aP)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cK = aP
		cL = 0
		goto r
	}
	bC = fY
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4015(m, bC, bz, bA)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f1 = m.G1
	if f1 == cJ {
		cK = bC
		cL = cJ
		goto r
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gf = m.G0
	bH = gf - 16
	m.G0 = bH
	cN = *(*int32)(unsafe.Add(a, _consts[50]))
	if cN != 0 {
		goto bA
	}
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cO
	gg = *(*int32)(unsafe.Add(a, uint32(cO+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+12)))
	cP = gh
bB:
	de = *(*int64)(unsafe.Add(a, uint32(cP+8)))
	m.G0 = bH + 16
	cQ = base.B2i32(ag == de)
	if ag == de {
		a5 = cQ
		ae = bE
		a6 = bF
		af = bG
		a7 = ag
		goto c
	}
	cR = cQ
	goto ae
bA:
	cP = cN
	goto bB
ag:
	gj = m.G1
	if gj == 2 {
		goto bC
	}
	aT = aS
	cS = g
	cT = g
	J = aQ
	aU = aR
bD:
	gu = m.G1
	if gu == 2 {
		goto bE
	}
	bJ = g
bF:
	gB = m.G1
	if gB == 0 {
		goto bG
	}
	E = cS
	aW = cT
bH:
	gD = m.G1
	cU = 0
	if base.B2i32(gD == cU)|base.B2i32(bJ == cU) != 0 {
		goto bI
	}
	bK = aT
bJ:
	gG = m.G1
	if gG == 0 {
		goto bK
	}
	bR = bK
	bS = aW
	cZ = J
bL:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bJ == 1) != 0 {
		goto bM
	}
bN:
	hu = m.G1
	if hu == 0 {
		goto bO
	}
bP:
	hv = m.G1
	if hv == 0 {
		goto bQ
	}
s:
	hF = m.G1
	if hF == 1 {
		o = bI
		p = aQ
		q = aR
		r = aS
		s = f
		t = U
		u = V
		v = W
		y = b2
		w = 7
		goto a
	}
	goto ah
bC:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 20
	gn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	gq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aT = gt
	cS = gq
	cT = gr
	J = gs
	aU = gp
	goto bD
t:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = c7
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = c5
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 20
	goto s
bE:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bJ = gA
	goto bF
bG:
	gC = m.G0
	aV = gC - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = 2
	E = aV
	aW = aV + 12
	goto bH
bI:
	m.StepsLeft = b - 1
	gE = Fn6593(m, aU, aT, aW)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		c4 = aT
		c5 = aW
		c6 = J
		c7 = 0
		goto t
	}
	bK = gE
	goto bJ
bK:
	if bK != 0 {
		goto bP
	}
	gH = *(*int32)(unsafe.Add(a, _consts[79]))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aX = 0
	gJ = m.G0
	bL = gJ - 16
	if 174 < uint32(J) {
		goto bR
	}
	ab = J
bS:
	if ab == 0 {
		bP = aX
		goto u
	}
	gK = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(gK) <= uint32(ab) {
		bP = aX
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bM
	cV = bM + 20
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if gL&1 == 0 {
		goto bT
	}
	bN = cV
bU:
	cW = int32(uint32(ab) >> 9)
	gN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(gN) <= uint32(cW) {
		aY = aX
		goto v
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(gO+cW<<2)))
	if bO == 0 {
		aY = aX
		goto v
	}
	cX = bO + 20
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+16))))
	if gP&1 != 0 {
		goto bV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = gQ
bW:
	aY = cY + ab&511<<3 + 8
v:
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bL + 12
	if aY == 0 {
		goto bX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	bP = gR
u:
	bQ = bP
bY:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	bR = gH
	bS = gI
	cZ = bQ
	goto bL
bR:
	ab = int32(uint32(J) >> 4)
	goto bS
bT:
	gM = *(*int32)(unsafe.Add(a, uint32(cV)))
	bN = gM
	goto bU
bV:
	cY = cX
	goto bW
bX:
	bQ = 0
	goto bY
bM:
	gT = m.G1
	if gT == 2 {
		goto bZ
	}
	ac = bR
	bT = bS
	a0 = 16820582
	a1 = E
b0:
	g2 = m.G1
	if g2 == 2 {
		goto b1
	}
	a2 = 0
b2:
	g9 = m.G1
	if g9 == 0 {
		goto b3
	}
b4:
	hb = m.G1
	c1 = 0
	if base.B2i32(hb == c1)|base.B2i32(a2 == c1) != 0 {
		goto b5
	}
	a3 = a0
b6:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(a2 == 1) != 0 {
		goto b7
	}
	bU = ac
b8:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(a2 == 2) != 0 {
		goto b9
	}
ca:
	hj = m.G1
	if hj == 0 {
		goto cb
	}
cc:
	c3 = 1
	ht = m.G1
	if ht == c3 {
		c4 = bR
		c5 = bS
		c6 = cZ
		c7 = c3
		goto t
	}
	goto bN
bZ:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = gY
	bT = gZ
	a0 = g0
	a1 = g1
	goto b0
g:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = bX
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bV
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a1
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	goto cc
b1:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	a2 = g8
	goto b2
b3:
	ha = m.G0
	c0 = ha - 16
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = a1
	goto b4
b5:
	m.StepsLeft = b - 1
	hc = Fn7338(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bV = ac
		bW = a0
		bX = 0
		goto g
	}
	a3 = hc
	goto b6
b7:
	m.StepsLeft = b - 1
	hf = Fn3891(m, ac, a3)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hg = m.G1
	if hg == c2 {
		bV = ac
		bW = a3
		bX = c2
		goto g
	}
	bU = hf
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn6553(m, bU, bT)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		bV = bU
		bW = a3
		bX = 2
		goto g
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.G0 = E + 16
	goto s
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	bY = base.B2i32(c8 == 0)
	K = c8
	goto aj
ak:
	if bY != 0 {
		goto b
	}
	if K == f {
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(K)))
	if hI&31 != 2 {
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(K+80)))
	if b3 == 0 {
		goto cd
	}
	hO = m.G0
	b1 = hO - 16
	m.G0 = b1
	db = *(*int32)(unsafe.Add(a, _consts[50]))
	if db != 0 {
		goto ce
	}
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dc
	hP = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+12)))
	dd = hQ
cf:
	h5 = *(*int64)(unsafe.Add(a, uint32(dd+8)))
	m.G0 = b1 + 16
	if base.B2i32(b3 == h5) == 0 {
		goto b
	}
w:
	df = b3
	goto al
cd:
	hJ = *(*int32)(unsafe.Add(a, _consts[50]))
	if hJ != 0 {
		goto w
	}
	hK = m.G0
	bZ = 16
	b0 = hK - bZ
	m.G0 = b0
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	hL = *(*int32)(unsafe.Add(a, uint32(da+12)))
	hM = *(*int32)(unsafe.Add(a, uint32(da+bZ)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+32)))
	m.G0 = b0 + bZ
	if base.B2i32(hN == hL) == 0 {
		goto b
	}
	goto w
ce:
	dd = db
	goto cf
am:
	m.StepsLeft = b - 1
	hS = Fn8380(m, K, ae, 10)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		o = bY
		p = ae
		q = K
		r = af
		s = f
		t = U
		u = V
		v = W
		y = df
		w = 8
		goto a
	}
	goto b
an:
	m.G0 = A + 16
	m.StepsLeft = b
	return af
}
func Fn8543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bM, bN, bO, bP, bQ, k, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, l, f, aK, aL, aM, aN, aO, aP, aQ, aR, aS, am int32
	var aT, b4, b5, b6, b7, b8, b9, ca, p, cb, cc, aU, cd, an, ce, ao int32
	var cf, aV, B, q, C, D, cg, ch, ap, aW, ci, aX, L, aY, F, aZ int32
	var cj, a0, a1, a2, aq, a3, a4, ar, a5, a6, ck, a7, as, cl, at, cm int32
	var a8, G, H, N, au, r, av, cn, O, P, co, a9, cp, cq, aw, cr int32
	var cs, ct, ba, bb, bc, Q, bd, d, cu, be, bf, I, ax, g, cv, ay int32
	var az, cw, cx, aA, cy, bg, aB, cz, cA, aC, bh, bi, R, J, K, cB int32
	var cC, bj, cD, S, cE, cF, cG, bk, bl, bm, T, U, j, i, cH, bn int32
	var cI, bo, cJ, bp, cK, V, h, c, cL, W, cM, cN, cO, cP, cQ, X int32
	var cR, cS, cT, cU, Y, bq, br, bs, cV, cW, cX, cY, cZ, c0, c1, aD int32
	var c2, c3, aE, c4, Z, E, aF, c5, bt, c6, c7, aG, c8, c9, bu, da int32
	var db, dc, dd, de, bv, bw, df, dg, dh, di, dj, dk, aa, dl, dm, dn int32
	var bx, do, aH, dp, dq, ab, e, dr, ds, by, aI, dt, bz, du, ac, dv int32
	var dw, ad, bA, dx, dy, dz, ae, dA, dB, dC, af, dD, dE, bB, dF, bC int32
	var dG, ag, bD, dH, bE, dI, dJ, ah, dK, bF, ai, dL, dM, bG, dN, dO int32
	var aj, bH, dP, dQ, dR, ak, dS, bI, dT, dU, al, dV, dW, bJ, dX, bK int32
	var dY, dZ, aJ, d0, bL, d1, d2, s, t, u, v, w, x, y, z, A int32
	var d3, d4, d5, d6, d7, d8, n, d9, ea, eb int32
	var ec, ed, ee int64
	o = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	l = l0
	f = l1
	aK = o
	aL = o
	aM = o
	aN = o
	aO = o
	aP = o
	aQ = o
	aR = o
	aS = o
	am = o
	aT = o
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	p = o
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	aV = aL
	B = aM
	q = aP
	C = aQ
	D = aS
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	G = aK
	H = aV
	N = aN
	au = aO
	r = aR
	av = aT
p:
	cn = m.G1
	if cn == 0 {
		goto q
	}
	O = N
	P = au
r:
	co = m.G1
	a9 = 0
	if base.B2i32(co == a9)|base.B2i32(p == a9) != 0 {
		goto s
	}
	aw = P
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	bb = G
	bc = aw
v:
	Q = bb
	bd = O
	d = bc
w:
	cu = m.G1
	if cu == 0 {
		goto x
	}
	I = H
	ax = bd
	g = am
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	R = I
	J = B
	K = ax
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	S = R
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	bl = S
	bm = q
E:
	T = bl
	U = J
	j = K
	i = bm
c:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	V = Q
	h = T
	c = U
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	aH = V
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	ab = aH
	e = C
K:
	dr = m.G1
	if dr == 0 {
		goto L
	}
	aI = ab
M:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(p == 3) != 0 {
		goto N
	}
O:
	ac = aI
d:
	dv = m.G1
	dw = m.G1
	if dw != 0 {
		goto P
	}
	ad = base.B2i32(h&266 == 0)
Q:
	if ad != 0 {
		goto R
	}
	bA = 1
S:
	if bA != 0 {
		goto T
	}
U:
	dz = m.G1
	if dz != 0 {
		goto V
	}
	ae = base.B2i32(h&16384 == 0)
W:
	dA = m.G1
	if dA == 0 {
		goto X
	}
	af = ae
Y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(p == 5) != 0 {
		goto Z
	}
aa:
	bB = af
ab:
	dF = m.G1
	bC = 1
	dG = m.G1
	if dG != 0 {
		goto ac
	}
	ag = base.B2i32(h&bC == 0)
ad:
	if ag != 0 {
		goto ae
	}
	bD = bC
af:
	if bD != 0 {
		goto ag
	}
ah:
	dJ = m.G1
	if dJ != 0 {
		goto ai
	}
	ah = base.B2i32(h&1024 == 0)
aj:
	dK = m.G1
	if dK == 0 {
		goto ak
	}
	ai = ah
al:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(p == 7) != 0 {
		goto am
	}
an:
	bG = ai
ao:
	dN = m.G1
	dO = m.G1
	if dO != 0 {
		goto ap
	}
	aj = base.B2i32(h&2048 == 0)
aq:
	if aj != 0 {
		goto ar
	}
	bH = 1
as:
	if bH != 0 {
		goto at
	}
au:
	dR = m.G1
	if dR != 0 {
		goto av
	}
	ak = base.B2i32(h&532 == 0)
aw:
	dS = m.G1
	if dS == 0 {
		goto ax
	}
	al = ak
ay:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(p == 9) != 0 {
		goto az
	}
aA:
	bJ = al
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	aJ = i
aD:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(p == 10) != 0 {
		goto aE
	}
b:
	d2 = m.G1
	if d2 == 0 {
		goto aF
	}
aG:
	m.StepsLeft = b
	return
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 52
	bQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bR
	f = b3
	aK = bS
	aL = bT
	aM = bU
	aN = bV
	aO = bW
	aP = bX
	aQ = bY
	aR = bZ
	aS = b0
	am = b1
	aT = b2
	goto j
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = A
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = av
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 52
	m.StepsLeft = b
	return
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	p = ca
	goto l
m:
	cc = m.G0
	aU = cc - 16
	m.G0 = aU
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if an != 0 {
		goto aH
	}
	ao = 0
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	aV = an
	B = ao
	q = cf & 20351
	C = cd
	D = aU
	goto n
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ao = ce
	goto aI
o:
	if q == 0 {
		goto aJ
	}
aK:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = C - ci
	L = aX >> 2
	aY = 0
	F = *(*int32)(unsafe.Add(a, uint32(aW+60)))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	switch aZ {
	case 0:
		at = aY
		goto e
	case 1:
		goto aL
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a0 = F + (cj+aZ<<3+15)&-8
	if L <= 53 {
		goto aM
	}
	aq = L - 54
	a3 = a0 + int32(uint32(aq)>>9)*80
	a4 = a3 + 48
	ar = int32(uint32(aq)>>6) & 7
	if ar != 0 {
		goto aN
	}
	a6 = 0
aO:
	ee = *(*int64)(unsafe.Add(a, uint32(a4+ar<<3+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = base.I32_wrap_i64(base.I64_popcnt(ee<<(uint(base.I64_extend_i32_u(aq^-1))%64))) + (ck + a6)
aP:
	as = F + a7<<3
aQ:
	if as == 0 {
		at = aY
		goto e
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(as+4))))
	at = cl
e:
	cm = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	a8 = 0
	G = q
	H = ap
	N = base.B2i32(cm == a8)
	au = a8
	r = at
	av = aX
	goto p
aJ:
	ch = *(*int32)(unsafe.Add(a, uint32(B+60)))
	if ch == 0 {
		goto b
	}
	goto aK
aL:
	as = F + 8
	goto aQ
aM:
	a1 = 9
	a2 = base.I32_div_s(L, a1)
	ec = *(*int64)(unsafe.Add(a, uint32(a0+a2<<3)))
	a7 = base.I32_wrap_i64(int64(uint64(ec)>>(uint(base.I64_extend_i32_u((L-a2*a1)*7))%64))) & 127
	goto aP
aN:
	ed = *(*int64)(unsafe.Add(a, uint32(a3+56)))
	a5 = 9
	a6 = base.I32_wrap_i64(int64(uint64(ed)>>(uint(base.I64_extend_i32_u(ar*a5-a5))%64))) & 511
	goto aO
q:
	if N != 0 {
		Q = G
		bd = N
		d = au
		goto w
	}
	O = D + 12
	P = B + 36
	goto r
s:
	m.StepsLeft = b - 1
	cp = Fn7354(m, P, H, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		s = G
		t = H
		u = B
		v = O
		w = P
		x = q
		y = C
		z = am
		A = 0
		goto a
	}
	aw = cp
	goto t
u:
	if aw != 0 {
		goto aR
	}
	ba = G
aS:
	bb = ba
	bc = H
	goto v
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ba = q | ct
	goto aS
x:
	be = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	I = be
	ax = bf
	g = int32(uint32(bf)>>6) & 1
	goto y
z:
	if g == 0 {
		goto aT
	}
	if ax&2 == 0 {
		goto aU
	}
	bg = I
aV:
	aB = *(*int32)(unsafe.Add(a, uint32(bg-8)))
	cz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cz&126976 == 24576 {
		aC = aB
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = cA
f:
	bh = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	if bi == 0 {
		goto aW
	}
	R = B + 36
	J = D + 8
	K = bh
	goto A
aT:
	T = I
	U = B
	j = 0
	i = q
	goto c
aU:
	ay = I
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	if az != 0 {
		goto aY
	}
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	aA = cx & -4
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cy&2 == 0 {
		ay = aA
		goto aX
	}
	bg = aA
	goto aV
aY:
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if cw&126976 == 24576 {
		aC = az
		goto f
	}
	goto aZ
aW:
	T = bi
	U = B
	j = 0
	i = q
	goto c
B:
	m.StepsLeft = b - 1
	cC = Fn7354(m, R, K, J)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cD = m.G1
	if cD == bj {
		s = Q
		t = R
		u = J
		v = K
		w = d
		x = q
		y = C
		z = g
		A = bj
		goto a
	}
	S = cC
	goto C
D:
	cF = base.B2i32(S == 0)
	if S == 0 {
		T = cF
		U = J
		j = K
		i = q
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	bl = bk
	bm = q | bk
	goto E
F:
	bn = Q & r
	if g|bn == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l+72)))
	if cI != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if bo != 0 {
		goto a0
	}
	bp = 0
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	V = cK
	h = bn
	c = bp + 16
	goto G
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	bp = cJ
	goto a1
H:
	W = 0
	cM = m.G1
	if cM == 2 {
		goto a2
	}
	Y = V
	bq = W
	br = W
	bs = W
a3:
	cV = m.G1
	if cV == 2 {
		goto a4
	}
	aD = W
a5:
	c2 = m.G1
	if c2 == 0 {
		goto a6
	}
	Z = bq
	E = br
	aF = bs
a7:
	c5 = m.G1
	bt = 0
	if base.B2i32(c5 == bt)|base.B2i32(aD == bt) != 0 {
		goto a8
	}
	aG = Z
a9:
	c8 = m.G1
	if c8 == 0 {
		goto ba
	}
bb:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aD == 1) != 0 {
		goto bc
	}
bd:
	db = m.G1
	if db == 0 {
		goto be
	}
bf:
	dc = m.G1
	if dc == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		s = V
		t = h
		u = c
		v = j
		w = d
		x = i
		y = C
		z = g
		A = 2
		goto a
	}
	aH = bx
	goto I
a2:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = cR
	bq = cU
	br = cS
	bs = cT
	goto a3
h:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bw
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aF
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bx = 0
	goto g
a4:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aD = c1
	goto a5
a6:
	c3 = m.G0
	aE = c3 - 16
	m.G0 = aE
	c4 = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = c4
	E = aE
	aF = aE + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	c6 = Fn7354(m, Z, Y, aF)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bv = Z
		bw = 0
		goto h
	}
	aG = c6
	goto a9
ba:
	if aG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3907(m, 16834531, E)
	a = m.M
	b = m.StepsLeft
	bu = 1
	da = m.G1
	if da == bu {
		bv = aG
		bw = bu
		goto h
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.G0 = E + 16
	bx = de
	goto g
J:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[81]))))
	ab = base.B2i32(r&256 == 0)
	e = dq
	goto K
L:
	if ab != 0 {
		ac = ab
		goto d
	}
	ds = base.B2i32(g == 0)
	if g == 0 {
		ac = ds
		goto d
	}
	by = base.B2i32(i&8 == 0)
	if i&8 == 0 {
		ac = by
		goto d
	}
	aI = by
	goto M
N:
	bz = 8
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, bz, bz, c, j, 10)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = aI
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 3
		goto a
	}
	goto O
P:
	ad = ac
	goto Q
R:
	bA = dv
	goto S
T:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(p == 4) != 0 {
		goto bh
	}
bi:
	goto U
bh:
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, r, 266, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		s = ad
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 4
		goto a
	}
	goto bi
V:
	ae = ad
	goto W
X:
	if ae != 0 {
		bB = ae
		goto ab
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB-12)))
	af = dC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, r, 16384, c, d, af)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		s = af
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 5
		goto a
	}
	goto aa
ac:
	ag = bB
	goto ad
ae:
	bD = dF
	goto af
ag:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(p == 6) != 0 {
		goto bj
	}
bk:
	goto ah
bj:
	bE = 1
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, r, bE, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bE {
		s = ag
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 6
		goto a
	}
	goto bk
ai:
	ah = ag
	goto aj
ak:
	if ah != 0 {
		bG = ah
		goto ao
	}
	bF = 1
	ai = av>>(uint(bF)%32) | bF
	goto al
am:
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, r, 1024, c, d, ai)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = ai
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 7
		goto a
	}
	goto an
ap:
	aj = bG
	goto aq
ar:
	bH = dN
	goto as
at:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(p == 8) != 0 {
		goto bl
	}
bm:
	goto au
bl:
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, r, 2048, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		s = aj
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 8
		goto a
	}
	goto bm
av:
	ak = aj
	goto aw
ax:
	if ak != 0 {
		bJ = ak
		goto aB
	}
	bI = 4
	dT = *(*int32)(unsafe.Add(a, uint32(f+bI)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT-bI)))
	al = dU
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, r, 532, c, d, al)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		s = al
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 9
		goto a
	}
	goto aA
aC:
	if r&512 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if i&16 == 0 {
		goto b
	}
	bK = 4
	dY = *(*int32)(unsafe.Add(a, uint32(f+bK)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY-bK)))
	aJ = dZ
	goto aD
aE:
	bL = 16
	m.StepsLeft = b - 1
	Fn8867(m, l, f, e, bL, bL, c, j, aJ)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		s = bJ
		t = h
		u = c
		v = j
		w = d
		x = aJ
		y = e
		z = g
		A = 10
		goto a
	}
	goto b
aF:
	m.G0 = D + 16
	goto aG
}
func Fn8945(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dt, du, dv, dw, dx, x, dy, dz, dA, dB, dC, dD, dE, d, b4 int32
	var b5, L, y, b6, W, dF, dG, dH, dI, dJ, dK, dL, c, dM, dN, b7 int32
	var b8, au, av, e, dO, bc, dP, b9, dQ, dR, N, ca, dS, cb, dT, X int32
	var cc, dU, dV, aw, cd, bd, O, be, Y, ce, bf, cf, cg, ax, ay, ch int32
	var ci, dW, cj, ck, cl, az, Z, aA, dX, bg, cm, dY, dZ, P, cn, d0 int32
	var co, d1, aB, cp, aC, aD, bh, d2, bi, cq, d3, cr, aE, z, aa, t int32
	var Q, d4, ab, d5, cs, d6, d7, d8, d9, ea, ct, eb, ec, aF, bj, ed int32
	var bk, ee, ef, eg, eh, ei, ej, ek, el, cu, em, en, cv, eo, ep, eq int32
	var er, es, et, eu, cw, ev, ew, ex, cx, ey, bl, ez, aG, bm, eA, eB int32
	var cy, eC, bn, eD, bo, bp, bq, br, bs, eE, eF, cz, eG, cA, cB, cC int32
	var ac, ad, A, R, B, eH, bt, eI, u, C, o, cD, cE, eJ, eK, cF int32
	var cG, eL, cH, cI, cJ, D, E, F, bu, aH, eM, bv, ae, eN, bw, cK int32
	var eO, eP, bx, cL, eQ, eR, by, cM, eS, eT, cN, aI, eU, bz, aJ, cO int32
	var af, ag, bA, aK, eV, eW, eX, bB, eY, p, aL, aM, aN, S, aO, eZ int32
	var cP, cQ, e0, e1, T, cR, e2, cS, e3, cT, cU, e4, e5, G, v, ah int32
	var ai, e6, e7, cV, cW, e8, cX, aj, U, e9, ak, fa, fb, fc, fd, fe int32
	var ff, cY, fg, fh, aP, bC, fi, bD, fj, fk, fl, fm, fn, fo, fp, fq int32
	var cZ, fr, fs, c0, ft, fu, fv, fw, fx, fy, fz, c1, fA, fB, fC, c2 int32
	var fD, bE, fE, bF, bG, fF, fG, fH, c3, aQ, aR, al, am, fI, c4, an int32
	var V, H, I, fJ, fK, ao, ap, aq, fL, aS, bH, aT, bI, fM, fN, fO int32
	var c5, bJ, bK, n, r, J, s, fP, fQ, bL, fR, fS, fT, fU, fV, aU int32
	var fW, fX, fY, fZ, ar, aV, bM, aW, f0, f1, f2, f3, f4, f5, f6, aX int32
	var f7, c6, f8, f9, aY, ga, gb, c7, gc, bN, gd, ge, gf, c8, gg, bO int32
	var bP, bQ, gh, gi, gj, gk, gl, gm, aZ, gn, gp, gq, c9, gr, a0, gs int32
	var a1, gt, da, gu, gv, gw, gx, gy, a2, gz, gA, gB, gC, bR, bS, as int32
	var db, gD, gE, gF, gG, gH, gI, gJ, dc, gK, gL, bT, bU, gM, dd, gN int32
	var gO, de, gP, gQ, gR, gS, gT, gU, gV, a3, gW, gX, gY, df, gZ, q int32
	var g0, a4, g1, a5, g2, dg, g3, g4, g5, g6, g7, a6, g8, g9, ha, hb int32
	var bV, bW, at, dh, hc, hd, he, hf, hg, hh, hi, di, hj, hk, bX, bY int32
	var hl, dj, hm, hn, dk, ho, hp, hq, hr, hs, ht, hu, a7, hv, hw, hx int32
	var dl, hy, dm, bZ, hz, hA, hB, a8, hC, hD, dn, do, hE, hF, hG, hH int32
	var hI, hJ, dp, hK, hL, hM, hN, hO, a9, hP, hQ, hR, hS, b0, b1, ba int32
	var dq, hT, hU, hV, hW, hX, hY, hZ, dr, h0, h1, b2, b3, h2, ds, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, bb, ic, id, ie, ig, ih, f, g int32
	var h, i, j, k, l, ii, ij, ik, il, im, in, K, io, ip, iq int32
	_, _ = hF, h3
	w = 0
	dt = m.G1
	if dt == 2 {
		goto w
	}
	d = l0
	b4 = w
	b5 = w
	L = w
	y = w
	b6 = w
	W = w
x:
	dF = m.G1
	if dF == 2 {
		goto y
	}
	c = w
z:
	dM = m.G1
	if dM == 0 {
		goto A
	}
	au = b4
	av = b5
	e = b6
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	az = au
	Z = av
	aA = W
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
	aE = az
	z = Z
	aa = L
	t = y
	Q = aA
F:
	d4 = m.G1
	if d4 == 0 {
		goto G
	}
	ab = aE
H:
	d5 = m.G1
	cs = 0
	if base.B2i32(d5 == cs)|base.B2i32(c == cs) != 0 {
		goto I
	}
	bl = aa
J:
	ez = m.G1
	if ez == 0 {
		ac = ab
		ad = z
		A = bl
		R = t
		B = Q
		goto c
	}
	aG = ab
	bm = bl
K:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	bn = bm
M:
	eD = m.G1
	if eD == 0 {
		ac = aG
		ad = z
		A = bn
		R = t
		B = Q
		goto c
	}
	bo = aG
	bp = z
	bq = bn
	br = t
	bs = Q
j:
	eE = m.G1
	if eE == 0 {
		goto N
	}
	cA = bo
	cB = bq
	cC = bs
O:
	ac = cA
	ad = bp
	A = cB
	R = br
	B = cC
c:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	af = d
	ag = ac
	bA = ad
	aK = R
Q:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	bB = bA
S:
	eY = m.G1
	if eY == 0 {
		bJ = af
		bK = ag
		n = bB
		r = A
		J = aK
		s = B
		goto T
	}
	p = af
	aL = ag
	aM = bB
	aN = A
	S = aK
	aO = B
f:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	G = aL
	v = aM
	ah = aN
	ai = aO
V:
	e6 = m.G1
	if e6 == 0 {
		goto W
	}
	aj = ah
	U = S
X:
	e9 = m.G1
	if e9 == 0 {
		goto Y
	}
	ak = v
Z:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 3) != 0 {
		goto aa
	}
	bE = aj
ab:
	fE = m.G1
	if fE == 0 {
		aQ = G
		aR = ak
		al = bE
		am = U
		goto g
	}
	bF = ak
	bG = bE
ac:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	c3 = bG
ae:
	aQ = G
	aR = bF
	al = c3
	am = U
g:
	fI = m.G1
	if fI == 0 {
		goto af
	}
	aS = p
	bH = aQ
	aT = aR
	bI = am
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	c5 = aT
ai:
	bJ = aS
	bK = bH
	n = c5
	r = al
	J = bI
	s = ai
T:
	fP = m.G1
	if fP == 0 {
		goto aj
	}
ak:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	a0 = bJ
am:
	gs = m.G1
	if gs == 0 {
		goto an
	}
	a1 = bK
ao:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
	q = a0
aq:
	g0 = m.G1
	if g0 != 0 {
		goto ar
	}
	a4 = base.B2i32(r == 0)
as:
	g1 = m.G1
	if g1 == 0 {
		goto at
	}
	a5 = a4
au:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 8) != 0 {
		goto av
	}
	dm = a5
aw:
	bZ = dm
ax:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	a8 = bZ
az:
	hC = m.G1
	hD = m.G1
	if hD != 0 {
		goto aA
	}
	dn = base.B2i32(n != 2)
aB:
	if dn != 0 {
		goto aC
	}
	do = 1
aD:
	if do != 0 {
		goto aE
	}
aF:
	hI = m.G1
	if hI == 0 {
		goto aG
	}
aH:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
k:
	ih = m.G1
	if ih == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = dy
	b4 = dE
	b5 = dz
	L = dA
	y = dB
	b6 = dC
	W = dD
	goto x
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = l
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = k
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 28
	m.StepsLeft = b
	return 0
y:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	c = dL
	goto z
A:
	dN = m.G0
	b7 = dN - 48
	m.G0 = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	au = base.B2i32(b8 == 0)
	av = b8
	e = b7
	goto B
C:
	if au != 0 {
		p = d
		aL = au
		aM = av
		aN = L
		S = y
		aO = W
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(av+8)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	b9 = dP & 15
	switch b9 {
	case 0:
		goto aK
	case 1:
		ck = W
	default:
		p = d
		aL = b9
		aM = bc
		aN = L
		S = y
		aO = W
		goto f
	}
aL:
	cl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = base.B2i32(cl == 0)
	Z = cl
	aA = ck
	goto D
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	N = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if N == 0 {
		goto l
	}
	if N&3 != 0 {
		goto l
	}
	if ca&31 == 5 {
		X = N
		goto aM
	}
l:
	if ca&8192 != 0 {
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N+20)))
	cb = dS
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = dT
aM:
	cc = X + 16
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if dU&32 != 0 {
		goto aP
	}
	aw = cc
aQ:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if cd == 0 {
		goto aR
	}
	bd = 18082313
	O = aw
	be = 9
	Y = cd
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if Y != ce {
		ax = O
		ay = Y
		goto h
	}
	if ce == 0 {
		ax = O
		ay = Y
		goto h
	}
	if be == 0 {
		ax = O
		ay = Y
		goto h
	}
	bf = 1
	cf = O + bf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cg != 0 {
		bd = bd + bf
		O = cf
		be = be - bf
		Y = cg
		goto aS
	}
	ax = cf
	ay = 0
h:
	ch = ax
	ci = ay
aT:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	cj = ci - dW
	if cj != 0 {
		p = d
		aL = cj
		aM = aw
		aN = L
		S = y
		aO = X
		goto f
	}
	ck = X
	goto aL
aN:
	cb = N + 12
	goto aO
aP:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	aw = dV
	goto aQ
aR:
	ch = aw
	ci = 0
	goto aT
E:
	if az != 0 {
		bo = az
		bp = Z
		bq = L
		br = y
		bs = aA
		goto j
	}
	bg = d + 8
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	dY = base.B2i32(cm == 0)
	if cm == 0 {
		bo = dY
		bp = Z
		bq = bg
		br = y
		bs = aA
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if P == 0 {
		goto m
	}
	if P&3 != 0 {
		goto m
	}
	if cn&31 == 5 {
		aB = P
		goto aU
	}
m:
	if cn&8192 != 0 {
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P+20)))
	co = d0
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(co)))
	aB = d1
aU:
	cp = 4
	aC = *(*int32)(unsafe.Add(a, uint32(d+cp)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+cp)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		goto aX
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = base.B2i32(cr == bh)
	z = bh
	aa = cr
	t = aC
	Q = aB
	goto F
aV:
	co = P + 12
	goto aW
aX:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+84))))
	bi = d2 & 31
	if bi != 0 {
		cq = aD + 36
		d3 = *(*int32)(unsafe.Add(a, uint32(cq)))
		ac = cq
		ad = bi
		A = d3
		R = aC
		B = aB
		goto c
	}
	ac = aD
	ad = bi
	A = 0
	R = aC
	B = aB
	goto c
G:
	if aE != 0 {
		aG = aE
		bm = aa
		goto K
	}
	ab = (z - aa) >> 2
	goto H
I:
	d6 = m.G1
	if d6 == 2 {
		goto aY
	}
	aF = t
	bj = ab
aZ:
	ed = m.G1
	if ed != 0 {
		goto a0
	}
	bk = bj - 1
a1:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto a2
	}
	cu = 0
a3:
	if base.B2i32(ee == 0)|base.B2i32(cu == 0) != 0 {
		goto a4
	}
	cv = aF
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ey = m.G1
	if ey == 1 {
		f = d
		g = ab
		h = z
		i = aa
		j = t
		k = Q
		l = 0
		goto a
	}
	bl = cx
	goto J
a7:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aF
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bk
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	cx = 0
	goto n
aY:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	ec = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aF = eb
	bj = ec
	goto aZ
a0:
	bk = bj
	goto a1
a2:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cu = el
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn5565(m, aF, bk)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a7
	}
	cv = em
	goto a5
a6:
	cx = cv
	goto n
L:
	m.StepsLeft = b - 1
	eB = Fn5565(m, t, 0)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eC = m.G1
	if eC == cy {
		f = d
		g = aG
		h = z
		i = bm
		j = t
		k = Q
		l = cy
		goto a
	}
	bn = eB
	goto M
N:
	eF = *(*int32)(unsafe.Add(a, _consts[47]))
	cz = eF + 556
	eG = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = cz
	cB = 0
	cC = eG
	goto O
P:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt == 0 {
		goto a8
	}
	u = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	C = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	o = *(*int32)(unsafe.Add(a, uint32(C+36)))
	cD = 0
	cE = base.B2i32(o == cD)
	if cE == cD {
		goto a9
	}
	cJ = cE
ba:
	D = u
	E = C
	F = cJ
b:
	bu = *(*int32)(unsafe.Add(a, uint32(E+32)))
	aH = 0
	eM = m.G0
	bv = eM - 16
	if 174 < uint32(bu) {
		goto bb
	}
	ae = bu
bc:
	if ae == 0 {
		bz = aH
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(eN) <= uint32(ae) {
		bz = aH
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bw
	cK = bw + 20
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if eO&1 == 0 {
		goto bd
	}
	bx = cK
be:
	cL = int32(uint32(ae) >> 9)
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(eQ) <= uint32(cL) {
		aI = aH
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = *(*int32)(unsafe.Add(a, uint32(eR+cL<<2)))
	if by == 0 {
		aI = aH
		goto p
	}
	cM = by + 20
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(by+16))))
	if eS&1 != 0 {
		goto bf
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = eT
bg:
	aI = cN + ae&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bv + 12
	if aI == 0 {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bz = eU
o:
	aJ = bz
bi:
	if aJ != 0 {
		goto bj
	}
	cO = 2
bk:
	af = D
	ag = cO
	bA = aJ
	aK = F
	goto Q
a8:
	eI = *(*int32)(unsafe.Add(a, 8))
	D = 2
	E = eI
	F = R
	goto b
a9:
	eJ = base.B2i32(o == u)
	if o == u {
		D = o
		E = C
		F = eJ
		goto b
	}
	eK = base.B2i32(u == 0)
	if u == 0 {
		D = o
		E = C
		F = eK
		goto b
	}
	cF = u & 3
	if cF != 0 {
		D = o
		E = C
		F = cF
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	eL = base.B2i32(cG&8223 != 8194)
	if cG&8223 != 8194 {
		D = o
		E = C
		F = eL
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u+68)))
	cI = base.B2i32(cH != o)
	if cH != o {
		D = o
		E = C
		F = cI
		goto b
	}
	cJ = cI
	goto ba
bb:
	ae = int32(uint32(bu) >> 4)
	goto bc
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(cK)))
	bx = eP
	goto be
bf:
	cN = cM
	goto bg
bh:
	aJ = 0
	goto bi
bj:
	cO = aJ
	goto bk
R:
	m.StepsLeft = b - 1
	eW = Fn8937(m, af, ag)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		f = af
		g = ag
		h = bA
		i = A
		j = aK
		k = B
		l = 2
		goto a
	}
	bB = eW
	goto S
U:
	cP = 4
	cQ = p + cP
	e0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+cP)))
	T = *(*int32)(unsafe.Add(a, uint32(e1+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto q
	}
	if T&3 != 0 {
		goto q
	}
	if cR&31 == 5 {
		cT = T
		goto bl
	}
q:
	if cR&8192 != 0 {
		goto bm
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	cS = e2
bn:
	e3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = e3
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	G = cU
	v = e5
	ah = e4
	ai = cT
	goto V
bm:
	cS = T + 12
	goto bn
W:
	if v != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = cX
		U = base.B2i32(cX == v)
		goto X
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+84))))
	cV = e7 & 31
	if cV != 0 {
		cW = ah + 36
		e8 = *(*int32)(unsafe.Add(a, uint32(cW)))
		aQ = cW
		aR = v
		al = e8
		am = S
		goto g
	}
	aQ = cV
	aR = v
	al = 0
	am = S
	goto g
Y:
	if U != 0 {
		bF = v
		bG = aj
		goto ac
	}
	ak = (v - aj) >> 2
	goto Z
aa:
	fb = m.G1
	if fb == 2 {
		goto bo
	}
	aP = G
	bC = ak
bp:
	fi = m.G1
	if fi != 0 {
		goto bq
	}
	bD = bC - 1
br:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bs
	}
	cZ = 0
bt:
	if base.B2i32(fj == 0)|base.B2i32(cZ == 0) != 0 {
		goto bu
	}
	c0 = aP
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		f = p
		g = G
		h = ak
		i = aj
		j = U
		k = ai
		l = 3
		goto a
	}
	bE = c2
	goto ab
bx:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aP
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bD
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	c2 = 0
	goto r
bo:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(cY)))
	fh = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aP = fg
	bC = fh
	goto bp
bq:
	bD = bC
	goto br
bs:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cZ = fq
	goto bt
bu:
	m.StepsLeft = b - 1
	fr = Fn5565(m, aP, bD)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bx
	}
	c0 = fr
	goto bv
bw:
	c2 = c0
	goto r
ad:
	m.StepsLeft = b - 1
	fG = Fn5565(m, G, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = p
		g = G
		h = bF
		i = bG
		j = U
		k = ai
		l = 4
		goto a
	}
	c3 = fG
	goto ae
af:
	c4 = 2
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an == 0 {
		ao = an
		ap = c4
		aq = am
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if V == 0 {
		ao = an
		ap = c4
		aq = V
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(an+16)))
	I = *(*int32)(unsafe.Add(a, uint32(V+36)))
	if I == 0 {
		ao = I
		ap = H
		aq = V
		goto d
	}
	if I == H {
		goto e
	}
	if H == 0 {
		goto e
	}
	if H&3 != 0 {
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if fJ&8223 != 8194 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(H+68)))
	if fK == I {
		ao = I
		ap = H
		aq = V
		goto d
	}
e:
	ao = I
	ap = I
	aq = V
d:
	fL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aS = fL
	bH = ao
	aT = ap
	bI = aq
	goto ag
ah:
	m.StepsLeft = b - 1
	fN = Fn8965(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		f = aS
		g = bH
		h = aT
		i = al
		j = bI
		k = ai
		l = 5
		goto a
	}
	c5 = fN
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = n
	goto ak
al:
	bL = 0
	fR = m.G1
	if fR == 2 {
		goto by
	}
	ar = s
	aV = n
	bM = bL
	aW = bL
bz:
	f0 = m.G1
	if f0 == 2 {
		goto bA
	}
	aX = bL
bB:
	f7 = m.G1
	c6 = 0
	if base.B2i32(f7 == c6)|base.B2i32(aX == c6) != 0 {
		goto bC
	}
	aY = bM
bD:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aX == 1) != 0 {
		goto bE
	}
	bN = aW
bF:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(aX == 2) != 0 {
		goto bG
	}
	c8 = ar
bH:
	gg = m.G1
	if gg == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gr = m.G1
	if gr == 1 {
		f = bJ
		g = bK
		h = n
		i = r
		j = J
		k = s
		l = 6
		goto a
	}
	a0 = c9
	goto am
by:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	fX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ar = fW
	aV = fZ
	bM = fX
	aW = fY
	goto bz
i:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ar
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bP
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	c9 = 0
	goto s
bA:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	aX = f6
	goto bB
bC:
	m.StepsLeft = b - 1
	f8 = Fn3462(m, ar)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bO = bM
		bP = aW
		bQ = 0
		goto i
	}
	aY = f8
	goto bD
bE:
	m.StepsLeft = b - 1
	gb = Fn3462(m, aV)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	gc = m.G1
	if gc == c7 {
		bO = aY
		bP = aW
		bQ = c7
		goto i
	}
	bN = gb
	goto bF
bG:
	m.StepsLeft = b - 1
	ge = Fn3495(m, ar, aV, aY, bN)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bO = aY
		bP = bN
		bQ = 2
		goto i
	}
	c8 = ge
	goto bH
bI:
	c9 = c8
	goto s
an:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	a1 = e + 32
	goto ao
ap:
	da = 0
	gu = m.G1
	if gu == 2 {
		goto bJ
	}
	bR = a0
	bS = 16994009
	as = a1
	db = da
bK:
	gD = m.G1
	if gD == 2 {
		goto bL
	}
	dc = da
bM:
	gK = m.G1
	if gK == 0 {
		goto bN
	}
	bU = db
bO:
	gM = m.G1
	dd = 0
	if base.B2i32(gM == dd)|base.B2i32(dc == dd) != 0 {
		goto bP
	}
	de = as
bQ:
	gP = m.G1
	if gP == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gZ = m.G1
	if gZ == 1 {
		f = a0
		g = a1
		h = n
		i = r
		j = J
		k = s
		l = 7
		goto a
	}
	q = df
	goto aq
bJ:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	gA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	bR = gz
	bS = gA
	as = gB
	db = gC
	goto bK
bS:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = bU
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 16
	df = 0
	goto t
bL:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dc = gJ
	goto bM
bN:
	gL = m.G0
	bT = gL - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = as
	bU = bT
	goto bO
bP:
	m.StepsLeft = b - 1
	gN = Fn7329(m, bR, bS, as)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto bS
	}
	de = gN
	goto bQ
bR:
	m.G0 = bU + 16
	df = de
	goto t
ar:
	a4 = a1
	goto as
at:
	if a4 != 0 {
		bZ = a4
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	a5 = e + 16
	goto au
av:
	dg = 0
	g3 = m.G1
	if g3 == 2 {
		goto bT
	}
	bV = q
	bW = 16902869
	at = a5
	dh = dg
bU:
	hc = m.G1
	if hc == 2 {
		goto bV
	}
	di = dg
bW:
	hj = m.G1
	if hj == 0 {
		goto bX
	}
	bY = dh
bY:
	hl = m.G1
	dj = 0
	if base.B2i32(hl == dj)|base.B2i32(di == dj) != 0 {
		goto bZ
	}
	dk = at
b0:
	ho = m.G1
	if ho == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hy = m.G1
	if hy == 1 {
		f = q
		g = a5
		h = n
		i = r
		j = J
		k = s
		l = 8
		goto a
	}
	dm = dl
	goto aw
bT:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bV = g8
	bW = g9
	at = ha
	dh = hb
	goto bU
b2:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bY
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	dl = 0
	goto u
bV:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	di = hi
	goto bW
bX:
	hk = m.G0
	bX = hk - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = at
	bY = bX
	goto bY
bZ:
	m.StepsLeft = b - 1
	hm = Fn7330(m, bV, bW, at)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto b2
	}
	dk = hm
	goto b0
b1:
	m.G0 = bY + 16
	dl = dk
	goto u
ay:
	m.StepsLeft = b - 1
	hA = Fn7455(m, q, 16983893, 4)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = q
		g = bZ
		h = n
		i = r
		j = J
		k = s
		l = 9
		goto a
	}
	a8 = hA
	goto az
aA:
	dn = a8
	goto aB
aC:
	do = hC
	goto aD
aE:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(c == 10) != 0 {
		goto b3
	}
b4:
	hH = m.G1
	if hH == 0 {
		goto k
	}
	goto aF
b3:
	m.StepsLeft = b - 1
	hF = Fn7455(m, q, 16890251, 14)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = q
		g = a8
		h = n
		i = r
		j = J
		k = s
		l = 10
		goto a
	}
	goto b4
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto aH
aI:
	dp = 0
	hK = m.G1
	if hK == 2 {
		goto b5
	}
	b0 = q
	b1 = 16977373
	ba = e
	dq = dp
b6:
	hT = m.G1
	if hT == 2 {
		goto b7
	}
	dr = dp
b8:
	h0 = m.G1
	if h0 == 0 {
		goto b9
	}
	b3 = dq
ca:
	h2 = m.G1
	ds = 0
	if base.B2i32(h2 == ds)|base.B2i32(dr == ds) != 0 {
		goto cb
	}
cc:
	h5 = m.G1
	if h5 == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ig = m.G1
	if ig == 1 {
		f = q
		g = a8
		h = n
		i = r
		j = J
		k = s
		l = 11
		goto a
	}
	goto k
b5:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(a9)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	b0 = hP
	b1 = hQ
	ba = hR
	dq = hS
	goto b6
ce:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = b0
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b3
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 16
	goto v
b7:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dr = hZ
	goto b8
b9:
	h1 = m.G0
	b2 = h1 - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = ba
	b3 = b2
	goto ca
cb:
	m.StepsLeft = b - 1
	h3 = Fn7330(m, b0, b1, ba)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto ce
	}
	goto cc
cd:
	m.G0 = b3 + 16
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 44
	m.G0 = e + 48
	m.StepsLeft = b
	return q
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, cQ, cR, cS, cT, cU, h, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, X, b, e, k, g, S, bx, by, bz, bA, bB int32
	var aS, G, H, c9, da, db, dc, dd, de, df, l, dg, dh, bC, bD, bE int32
	var di, aT, T, p, f, U, dj, af, aU, bF, ag, aV, dk, dl, d, Y int32
	var bG, dm, dn, bH, bI, do, dp, dq, bJ, dr, ds, bK, dt, aW, du, dv int32
	var bL, dw, dx, dy, dz, dA, dB, I, n, bM, bN, bO, bP, aX, aY, aZ int32
	var dC, bQ, dD, dE, dF, bR, j, ah, J, q, dG, dH, bS, bT, V, dI int32
	var bU, bV, ai, K, aj, dJ, bW, dK, bX, dL, ak, al, am, an, ao, dM int32
	var dN, bY, dO, a0, dP, bZ, b0, dQ, b1, b2, b3, Z, b4, a1, b5, L int32
	var N, dR, b6, b7, a2, aa, b8, dS, dT, r, a3, O, s, ab, dU, dV int32
	var dW, ap, dX, ac, ad, ae, dY, dZ, d0, b9, ca, aq, d1, ar, as, d2 int32
	var d3, cb, a4, at, d4, au, d5, a5, d6, a6, cc, d7, cd, a7, av, aw int32
	var ax, d8, d9, ce, cf, a8, ea, eb, a9, ec, cg, ba, ch, ed, ci, ee int32
	var bb, cj, ef, eg, eh, ay, az, aA, aB, aC, aD, ei, aE, ej, ek, el int32
	var em, en, P, eo, ep, eq, er, es, et, eu, ev, aF, bc, bd, be, bf int32
	var bg, ck, bh, ew, ex, ey, ez, eA, eB, eC, cl, eD, cm, R, cn, eE int32
	var eF, bi, co, cp, aG, eG, cq, eH, eI, cr, t, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, Q, eR, eS, eT, cs, eU, bj, eV, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, eW, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, eX, ct, eY, eZ, e0, e1, e2, e3, e4, cu, e5, e6, e7, e8 int32
	var e9, fa, fb, cv, fc, fd, bv, fe, cw, cx, ff, fg, fh, fi, fj, fk int32
	var fl, fm, cy, fn, fo, fp, fq, fr, fs, ft, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, fu, cK, fv, fw, fx, fy, fz, fA, fB, cL, fC int32
	var fD, fE, fF, fG, fH, fI, cM, fJ, fK, W, bw, fL, cN, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, cO, fU, fV, fW, fX, fY, fZ, f0, u, v, w int32
	var x, y, z, A, B, C, D, E, F, f1, f2, f3, f4, f5, f6, i int32
	var f7, f8, f9 int32
	var ga, cP, gb, gc, gd, ge, gf, gg, gh int64
	_, _ = ff, fM
	o = 0
	cQ = m.G1
	if cQ == 2 {
		goto m
	}
	X = l0
	b = l1
	e = l2
	k = l3
	g = l4
	S = l5
	bx = o
	by = o
	bz = o
	bA = o
	bB = o
	aS = o
	G = o
	H = o
n:
	c9 = m.G1
	if c9 == 2 {
		goto o
	}
	l = o
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	aT = bx
	T = by
	p = bz
	f = bA
	U = bB
r:
	dj = m.G1
	if dj == 0 {
		goto s
	}
	aX = aT
	aY = T
	aZ = aS
t:
	dC = m.G1
	bQ = 0
	if base.B2i32(dC == bQ)|base.B2i32(l == bQ) != 0 {
		goto u
	}
v:
	dE = m.G1
	if dE == 0 {
		goto w
	}
	bR = U
x:
	j = aX
	ah = aY
	J = bR
	q = aZ
e:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	V = ah
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	ai = V
	K = p
	aj = J
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	ak = ai
	al = aj
	am = q
	an = G
	ao = H
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	a0 = ak
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	b1 = K
	b2 = al
	b3 = am
H:
	Z = a0
	b4 = b1
	a1 = b2
	b5 = b3
	L = an
	N = ao
I:
	dR = m.G1
	if dR == 0 {
		goto J
	}
	r = k
	a3 = j
	O = b4
	s = a1
	ab = b5
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	dW = m.G1
	if dW != 0 {
		goto N
	}
	ap = base.B2i32(O == 0)
O:
	dX = m.G1
	if dX == 0 {
		goto P
	}
	ac = ap
	ad = Z
	ae = ab
Q:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
S:
	d0 = m.G1
	if d0 == 0 {
		cb = ac
		a4 = ad
		at = ae
		goto T
	}
	b9 = ac
	ca = ad
	aq = ae
U:
	d1 = m.G1
	if d1 == 0 {
		goto V
	}
	ar = b9
	as = ca
W:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
Y:
	cb = ar
	a4 = as
	at = aq
T:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	a7 = cb
	av = a4
	aw = O
	ax = at
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	a8 = aw
ac:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(l == 5) != 0 {
		goto ad
	}
ae:
	a9 = a8
g:
	ec = m.G1
	if ec == 0 {
		goto af
	}
	ay = b
	az = e
	aA = r
	aB = g
	aC = a7
	aD = a9
ag:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
	bj = ay
ai:
	eV = m.G1
	if eV == 0 {
		goto aj
	}
ak:
	aH = bj
	aI = az
	aJ = aA
	aK = aB
	aL = aC
	aM = av
	aN = aD
	aO = s
	aP = ax
	aQ = L
	aR = N
f:
	eW = m.G1
	if eW == 0 {
		goto al
	}
	bk = aH
	bl = aI
	bm = aJ
	bn = aK
	bo = aL
	bp = aM
	bq = aN
	br = aO
	bs = aP
	bt = aQ
	bu = aR
am:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(l == 7) != 0 {
		goto an
	}
ao:
	ft = m.G1
	if ft == 0 {
		goto ap
	}
	cz = bk
	cA = bl
	cB = bm
	cC = bn
	cD = bo
	cE = bp
	cF = bq
	cG = br
	cH = bs
	cI = bt
	cJ = bu
aq:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(l == 8) != 0 {
		goto ar
	}
as:
	f0 = m.G1
	if f0 == 0 {
		goto at
	}
	m.StepsLeft = c
	return
m:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 56
	cU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = cV
	b = c8
	e = cW
	k = cX
	g = cY
	S = cZ
	bx = c0
	by = c1
	bz = c2
	bA = c3
	bB = c4
	aS = c5
	G = c6
	H = c7
	goto n
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = F
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = E
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 56
	m.StepsLeft = c
	return
o:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	l = df
	goto p
q:
	dh = m.G0
	bC = dh - 48
	m.G0 = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(b+196)))
	di = *(*int32)(unsafe.Add(a, uint32(bE*12)+uint32(_consts[83])))
	aT = base.B2i32(6 < uint32(bD))
	T = di
	p = bD
	f = bC
	U = bE
	goto r
s:
	if aT != 0 {
		ag = aS
		goto h
	}
	af = 1
	aU = base.B2i32(af<<(uint(p)%32)&92 == 0)
	if af<<(uint(p)%32)&92 == 0 {
		ag = aU
		goto h
	}
	bF = base.B2i32(6 < uint32(T))
	if 6 < uint32(T) {
		bN = af
		bO = bF
		bP = aU
		goto i
	}
	j = af
	ah = bF
	J = U
	q = aU
	goto e
i:
	aX = bN
	aY = bO
	aZ = bP
	goto t
h:
	aV = 0
	dk = base.B2i32(uint32(T) < 7)
	if uint32(T) < 7 {
		j = aV
		ah = dk
		J = U
		q = ag
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	d = dl
	Y = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch bG - 107 {
	case 0:
		goto au
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		I = Y
		goto c
	case 22:
		goto av
	case 26:
		goto aw
	case 36:
		goto ax
	case 45:
		goto ay
	default:
	}
	switch bG - 17 {
	case 0:
		goto az
	default:
		I = Y
	case 2:
		goto aA
	}
c:
	n = I
b:
	bM = base.B2i32(n == 0)
	if n == 0 {
		j = aV
		ah = bM
		J = U
		q = ag
		goto e
	}
	bN = aV
	bO = bM
	bP = ag
	goto i
aw:
	dB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	I = base.B2i32(dB != 0)
	goto c
av:
	dA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d = dA
	goto j
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if dy != 0 {
		I = Y
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d+32)))
	n = base.B2i32(dz != 0)
	goto b
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if dv != 0 {
		I = Y
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bL == 0 {
		goto aB
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	n = base.B2i32(dx != 14)
	goto b
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bH != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+68)))
	if bI != 0 {
		goto aC
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dp == 0 {
		goto d
	}
aD:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if dq&16 != 0 {
		goto d
	}
	bJ = 1
	dr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dr == 0 {
		I = bJ
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ds != 0 {
		I = bJ
		goto c
	}
d:
	bK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bK == 0 {
		goto aE
	}
	if bH != 0 {
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dt != 0 {
		goto aG
	}
	aW = 0
	du = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if du == aW {
		d = bK
		Y = aW
		goto j
	}
	I = aW
	goto c
au:
	dn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	n = base.B2i32(dn != 0)
	goto b
az:
	dm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	n = base.B2i32(dm != 0)
	goto b
aC:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if do == 12 {
		goto aD
	}
	goto d
aE:
	n = 0
	goto b
aF:
	n = 0
	goto b
aG:
	n = 0
	goto b
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(d+32)))
	n = base.B2i32(dw != 0)
	goto b
u:
	m.StepsLeft = c - 1
	Fn9364(m, b, g, S)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		u = b
		v = e
		w = k
		x = g
		y = aX
		z = aY
		A = p
		B = U
		C = aZ
		D = G
		E = H
		F = 0
		goto a
	}
	goto v
w:
	dF = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bR = dF
	goto x
y:
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dH
	if k != 0 {
		goto aH
	}
	bS = 6
aI:
	if j != 0 {
		goto aJ
	}
	bT = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bT
	V = k & j
	goto z
aH:
	bS = 0
	goto aI
aJ:
	bT = bS
	goto aK
A:
	if V != 0 {
		aH = b
		aI = e
		aJ = k
		aK = g
		aL = j
		aM = V
		aN = p
		aO = J
		aP = q
		aQ = G
		aR = H
		goto f
	}
	if p == 6 {
		aH = b
		aI = e
		aJ = k
		aK = g
		aL = j
		aM = V
		aN = p
		aO = J
		aP = q
		aQ = G
		aR = H
		goto f
	}
	if J != 99 {
		aH = b
		aI = e
		aJ = k
		aK = g
		aL = j
		aM = V
		aN = p
		aO = J
		aP = q
		aQ = G
		aR = H
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+324)))
	ai = base.B2i32(bU == bV-1)
	K = bV
	aj = bU
	goto B
C:
	if ai == 0 {
		goto aL
	}
	if 268435456 <= uint32(K) {
		bk = b
		bl = e
		bm = k
		bn = g
		bo = j
		bp = ai
		bq = K
		br = aj
		bs = q
		bt = G
		bu = H
		goto am
	}
	bX = b + 316
	dL = *(*int32)(unsafe.Add(a, uint32(bX)))
	ak = b + 16
	al = bX
	am = dL
	an = K << 4
	ao = K << 3
	goto D
aL:
	bW = b + 316
	dK = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = dK
	b4 = bW
	a1 = aj
	b5 = q
	L = G
	N = H
	goto I
E:
	m.StepsLeft = c - 1
	dN = Fn9266(m, ak, am, an, ao)
	a = m.M
	c = m.StepsLeft
	bY = 1
	dO = m.G1
	if dO == bY {
		u = b
		v = e
		w = k
		x = g
		y = j
		z = ak
		A = K
		B = al
		C = am
		D = an
		E = ao
		F = bY
		goto a
	}
	a0 = dN
	goto F
G:
	bZ = b + 324
	*(*int32)(unsafe.Add(a, uint32(bZ))) = K << 1
	*(*int32)(unsafe.Add(a, uint32(al))) = a0
	b0 = b + 320
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = b0
	b2 = dQ
	b3 = bZ
	goto H
J:
	b6 = k | j
	b7 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = b7
	a2 = b + 328
	ga = *(*int64)(unsafe.Add(a, uint32(a2)))
	aa = b7<<3 + Z
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(b8)
	*(*uint8)(unsafe.Add(a, uint32(aa)+5)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 33
	cP = 8589934592
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(base.B2i32(ga&cP == 0))
	gb = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = gb | cP
	dS = *(*int32)(unsafe.Add(a, uint32(b+204)))
	dT = *(*int32)(unsafe.Add(a, uint32(b+200)))
	r = dT
	a3 = aa
	O = b6
	s = dS
	ab = b6 | g&4
	goto K
L:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		u = b
		v = e
		w = r
		x = g
		y = a3
		z = Z
		A = O
		B = s
		C = ab
		D = L
		E = N
		F = 2
		goto a
	}
	goto M
N:
	ap = a3
	goto O
P:
	if ap != 0 {
		b9 = ap
		ca = Z
		aq = ab
		goto U
	}
	ac = f + 24
	ad = ab | 16
	ae = (S + 2) & 65535
	goto Q
R:
	m.StepsLeft = c - 1
	Fn9293(m, ac, b, 2, ad, 259, ae)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		u = b
		v = e
		w = r
		x = g
		y = ac
		z = ad
		A = O
		B = s
		C = ae
		D = L
		E = N
		F = 3
		goto a
	}
	goto S
V:
	ar = f + 24
	as = (S + 2) & 65535
	goto W
X:
	m.StepsLeft = c - 1
	Fn9293(m, ar, b, 14, aq, 259, as)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		u = b
		v = e
		w = r
		x = g
		y = ar
		z = as
		A = O
		B = s
		C = aq
		D = L
		E = N
		F = 4
		goto a
	}
	goto Y
Z:
	au = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if au == 0 {
		cz = b
		cA = e
		cB = r
		cC = g
		cD = au
		cE = a4
		cF = O
		cG = s
		cH = at
		cI = L
		cJ = N
		goto aq
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+316)))
	a5 = d5 + au<<3
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+4))))
	if d6 == 1 {
		goto aM
	}
	cc = at
aN:
	*(*int32)(unsafe.Add(a, uint32(b+320))) = au - 1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cd = base.B2i32(d7 != 8)
	a7 = cd
	av = a5
	aw = base.B2i32(cd&O == 0)
	ax = cc
	goto aa
aM:
	a6 = b + 328
	gc = *(*int64)(unsafe.Add(a, uint32(a6)))
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	*(*int64)(unsafe.Add(a, uint32(a6))) = gc & base.I64_rotl(int64(-2), gd)
	cc = a6
	goto aN
ab:
	if aw != 0 {
		a9 = aw
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ce = *(*int32)(unsafe.Add(a, uint32(d9*12)+uint32(_consts[83])))
	cf = base.B2i32(uint32(ce) < 7)
	if uint32(ce) < 7 {
		a9 = cf
		goto g
	}
	a8 = cf
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn9364(m, b, g, S)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = b
		v = e
		w = r
		x = g
		y = a7
		z = av
		A = a8
		B = s
		C = ax
		D = L
		E = N
		F = 5
		goto a
	}
	goto ae
af:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ch = b + 28
	ed = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = ed + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s - r
	ee = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r - ee
	bb = 8
	cj = *(*int32)(unsafe.Add(a, uint32(cg+bb)))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cj
	ef = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(ba+bb)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ef + (eg - cj)
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	ge = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gf
	ay = eh
	az = cg
	aA = f + 16
	aB = f + bb
	aC = ba
	aD = ci
	goto ag
ah:
	aE = 0
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	aF = ay
	bc = aD
	bd = aA
	be = az
	bf = aB
	bg = aC
	ck = aE
	bh = aE
aP:
	ew = m.G1
	if ew == 2 {
		goto aQ
	}
	cl = aE
aR:
	eD = m.G1
	if eD == 0 {
		goto aS
	}
	R = ck
	cn = aE
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
aV:
	eG = m.G1
	cq = 0
	if base.B2i32(eG == cq)|base.B2i32(cl == cq) != 0 {
		goto aW
	}
	cr = R
aX:
	t = cr
aY:
	eJ = m.G1
	if eJ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eU = m.G1
	if eU == 1 {
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = av
		A = aD
		B = s
		C = ax
		D = L
		E = N
		F = 6
		goto a
	}
	bj = cs
	goto ai
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 32
	en = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	ep = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	er = *(*int32)(unsafe.Add(a, uint32(P)+16))
	es = *(*int32)(unsafe.Add(a, uint32(P)+20))
	et = *(*int32)(unsafe.Add(a, uint32(P)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = eo
	bc = ev
	bd = eq
	be = er
	bf = es
	bg = et
	ck = eu
	bh = ep
	goto aP
a0:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = R
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 32
	cs = 0
	goto k
aQ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cl = eC
	goto aR
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	R = cm
	cn = base.B2i32(cm == 0)
	goto aT
aU:
	if cn != 0 {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(R+8)))
	co = eF - bi
	cp = R + bi
	aG = (-12 - cp) & 3
	if uint32(co) < uint32(aG) {
		goto l
	}
	if !(uint32(co-aG) < 32) {
		*(*int32)(unsafe.Add(a, uint32(R+8))) = aG + bi + 32
		t = aG + (cp + 12)
		goto aY
	}
l:
	goto aV
aW:
	m.StepsLeft = c - 1
	eH = Fn9069(m, aF, 32, 4)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto a0
	}
	cr = eH
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bc
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bh)
	eK = 129
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eK)
	gg = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gh
	cs = t
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	goto ak
al:
	m.G0 = f + 48
	m.StepsLeft = c
	return
an:
	ct = 0
	eY = m.G1
	if eY == 2 {
		goto a1
	}
	cu = ct
a2:
	e5 = m.G1
	if e5 == 2 {
		goto a3
	}
	cv = ct
a4:
	fc = m.G1
	if fc == 0 {
		goto a5
	}
	bv = cu
a6:
	fe = m.G1
	cw = 0
	if base.B2i32(fe == cw)|base.B2i32(cv == cw) != 0 {
		goto a7
	}
a8:
	fh = m.G1
	if fh == 0 {
		goto a9
	}
ba:
	fs = m.G1
	if fs == 1 {
		u = bk
		v = bl
		w = bm
		x = bn
		y = bo
		z = bp
		A = bq
		B = br
		C = bs
		D = bt
		E = bu
		F = 7
		goto a
	}
	goto ao
a1:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cu = e4
	goto a2
bb:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + cy
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bv
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + cy
	goto ba
a3:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cv = fb
	goto a4
a5:
	fd = *(*int32)(unsafe.Add(a, _consts[84]))
	bv = fd
	goto a6
a7:
	cx = 1
	m.StepsLeft = c - 1
	ff = Fn9715(m, 16999327, 33, cx, bv)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == cx {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cK = 0
	fv = m.G1
	if fv == 2 {
		goto bc
	}
	cL = cK
bd:
	fC = m.G1
	if fC == 2 {
		goto be
	}
	cM = cK
bf:
	fJ = m.G1
	if fJ == 0 {
		goto bg
	}
	bw = cL
bh:
	fL = m.G1
	cN = 0
	if base.B2i32(fL == cN)|base.B2i32(cM == cN) != 0 {
		goto bi
	}
bj:
	fO = m.G1
	if fO == 0 {
		goto bk
	}
bl:
	fZ = m.G1
	if fZ == 1 {
		u = cz
		v = cA
		w = cB
		x = cC
		y = cD
		z = cE
		A = cF
		B = cG
		C = cH
		D = cI
		E = cJ
		F = 8
		goto a
	}
	goto as
bc:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cL = fB
	goto bd
bm:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + cO
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bw
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + cO
	goto bl
be:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cM = fI
	goto bf
bg:
	fK = m.G0
	W = fK - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16832316
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(W))) = 16948517
	bw = W
	goto bh
bi:
	m.StepsLeft = c - 1
	fM = Fn9710(m, 18698112, 17008085, bw)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bm
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn9258(m, b)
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
	bi = Fn9324(m, b, q, h, 17, A, p)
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
	Fn9640(m, 16979541, 16906655, 723, 16858389)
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
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[85]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bL - az
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 18098688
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
	Fn9118(m, K, N, I, J, 90, L)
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
	Fn9258(m, b)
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
	Fn9640(m, 16979541, 16906655, 723, 16858389)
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
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[85]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ct - aK
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 18098688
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
	Fn9118(m, ab, ae, ad, aa, 23, ac)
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
func Fn9415(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, cG, cH, cI, cJ, cK, s, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, e, S, bl, bm, bn, aa, ab, t, u, v, cV, cW, cX, cY, cZ int32
	var c0, c1, f, c2, c3, bo, bp, c4, T, U, d, c5, bq, c6, br, c7 int32
	var c8, bs, c9, bt, bu, A, ac, y, B, da, bv, bw, aG, V, db, bx int32
	var dc, dd, W, de, df, dg, aH, dh, b, z, aI, di, dj, dk, by, bz int32
	var dl, dm, L, aJ, N, ad, dn, do, bA, dp, ae, af, ag, ah, dq, dr int32
	var ds, dt, du, dv, ai, dw, dx, dy, dz, aj, aK, aL, aM, dA, dB, dC int32
	var dD, dE, dF, dG, dH, bB, bC, dI, dJ, bD, dK, dL, dM, dN, dO, dP int32
	var dQ, ak, dR, dS, dT, bE, dU, aN, dV, bF, bG, bH, g, aO, al, E int32
	var dW, dX, dY, dZ, aP, bI, d0, aQ, aR, aS, d1, d2, bJ, d3, aT, d4 int32
	var bK, d5, bL, am, aU, an, aV, d6, d7, bM, F, bN, bO, d8, d9, bP int32
	var bQ, ea, bR, ao, G, H, eb, bS, ec, ed, ee, ef, eg, bT, eh, ei int32
	var ap, X, ej, ek, el, em, en, eo, ep, bU, eq, er, bV, es, et, bW int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bX, eE, eF, eG, bY, eH int32
	var Y, eI, eJ, O, eK, eL, eM, Z, eN, eO, eP, aq, eQ, ar, as, eR int32
	var eS, aW, at, eT, au, eU, eV, eW, bZ, P, aX, av, aY, aZ, a0, aw int32
	var ax, C, eX, eY, b0, eZ, b1, ay, e0, az, e1, e2, b2, e3, e4, e5 int32
	var b3, b4, aA, a1, a2, aB, aC, e6, aD, e7, e8, e9, fa, fb, I, fc int32
	var fd, fe, ff, fg, fh, fi, aE, a3, a4, a5, a6, b5, a7, fj, fk, fl int32
	var fm, fn, fo, fp, b6, fq, b7, J, b8, fr, fs, a8, b9, ca, aF, ft int32
	var cb, fu, fv, cc, D, fw, fx, fy, fz, fA, fB, fC, fD, K, fE, fF int32
	var fG, cd, fH, ce, a9, cf, cg, ch, ci, cj, ck, cl, cm, fI, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, fJ, cn, fK, fL, fM, fN, fO, fP, fQ int32
	var co, fR, fS, fT, fU, fV, fW, fX, cp, fY, fZ, Q, bj, f0, cq, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, cr, f9, ga, gb, gc, gd, ge, gf, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, gg, cB, gh, gi, gj, gk, gl, gm int32
	var gn, cC, gp, gq, gr, gs, gt, gu, gv, cD, gw, gx, R, bk, gy, cE int32
	var gz, gA, gB, gC, gD, gE, gF, gG, cF, gH, gI, gJ, gK, gL, gM, gN int32
	var h, i, j, k, l, n, o, p, q, r, gO, gP, gQ, gR, gS, gT int32
	var w, gU, gV, gW int32
	var gX, gY, gZ, g0, g1 int64
	_, _ = f1, gz
	x = 0
	cG = m.G1
	if cG == 2 {
		goto g
	}
	e = l0
	S = l1
	bl = x
	bm = x
	bn = x
	aa = x
	ab = x
	t = x
	u = x
	v = x
h:
	cV = m.G1
	if cV == 2 {
		goto i
	}
	f = x
j:
	c2 = m.G1
	if c2 == 0 {
		goto k
	}
	T = bl
	U = bm
	d = bn
l:
	c5 = m.G1
	if T != 0 {
		goto m
	}
	bq = 1
n:
	if bq != 0 {
		goto o
	}
	ba = e
	bb = S
	bc = T
	bd = U
	be = aa
	bf = ab
	bg = t
	bh = u
	bi = v
p:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto q
	}
r:
	gf = m.G1
	if gf == 0 {
		goto s
	}
	cs = ba
	ct = bb
	cu = bc
	cv = bd
	cw = be
	cx = bf
	cy = bg
	cz = bh
	cA = bi
t:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 12) != 0 {
		goto u
	}
v:
	gN = m.G1
	if gN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 40
	cK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = cL
	S = cU
	bl = cM
	bm = cN
	bn = cO
	aa = cP
	ab = cQ
	t = cR
	u = cS
	v = cT
	goto h
a:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = r
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = q
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 40
	m.StepsLeft = c
	return 0
i:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	f = c1
	goto j
k:
	c3 = m.G0
	bo = c3 - 48
	m.G0 = bo
	bp = e + 196
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	T = base.B2i32(c4 != 166)
	U = bp
	d = bo
	goto l
m:
	bq = c5
	goto n
o:
	c6 = m.G1
	br = 0
	if base.B2i32(c6 == br)|base.B2i32(f == br) != 0 {
		goto x
	}
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	A = T
	ac = U
	y = aa
	B = ab
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	aG = S
	V = ac
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	dd = m.G1
	if dd != 0 {
		goto F
	}
	W = d + 16
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aH = e
I:
	dh = m.G1
	if dh == 0 {
		a9 = aH
		cf = W
		cg = A
		ch = V
		ci = y
		cj = B
		ck = t
		cl = u
		cm = v
		goto J
	}
	b = aH
	z = W
	aI = V
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	L = A
	aJ = aI
	N = y
	ad = B
O:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	ae = aJ
	af = t
	ag = u
	ah = v
Q:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aN = ae
S:
	dV = m.G1
	if dV == 0 {
		goto T
	}
	bG = af
U:
	bH = L
	g = aN
	aO = bG
	al = ag
	E = ah
V:
	dW = m.G1
	if dW == 0 {
		goto W
	}
	aQ = bH
	aR = N
	aS = ad
X:
	d1 = m.G1
	if d1 == 0 {
		goto Y
	}
	am = aQ
	aU = aR
	an = aS
	aV = aO
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
ab:
	bM = am
	F = aU
	bN = an
	bO = aV
ac:
	d8 = m.G1
	if d8 == 0 {
		goto ad
	}
	ao = bM
	G = bN
	H = bO
ae:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	Y = ao
ag:
	eI = m.G1
	if eI == 0 {
		goto ah
	}
	O = al
ai:
	eK = m.G1
	if eK == 0 {
		goto aj
	}
	Z = Y
ak:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	aq = z
am:
	eQ = m.G1
	if eQ == 0 {
		goto an
	}
	ar = aq
	as = Z
ao:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
aq:
	aW = ar
	at = as
b:
	eT = m.G1
	if eT != 0 {
		goto ar
	}
	au = d + 40
as:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	bZ = g
au:
	P = b
	aX = au
	av = at
	aY = F
	aZ = G
	a0 = H
	aw = O
	ax = E
	C = bZ
av:
	eX = m.G1
	if eX == 0 {
		goto aw
	}
	aA = P
	a1 = aX
	a2 = aY
	aB = aZ
	aC = a0
ax:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	ce = aA
az:
	a9 = ce
	cf = a1
	cg = av
	ch = C
	ci = a2
	cj = aB
	ck = aC
	cl = aw
	cm = ax
J:
	fI = m.G1
	if fI == 0 {
		goto aA
	}
	ba = a9
	bb = cf
	bc = cg
	bd = ch
	be = ci
	bf = cj
	bg = ck
	bh = cl
	bi = cm
	goto p
x:
	m.StepsLeft = c - 1
	Fn9258(m, e)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = e
		i = S
		j = T
		k = U
		l = aa
		n = ab
		o = t
		p = u
		q = v
		r = 0
		goto a
	}
	goto y
z:
	bs = e + 192
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c9
	bt = e + 184
	gX = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gX
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	A = bs
	ac = base.B2i32(bu == 69)
	y = bu
	B = bt
	goto A
B:
	if ac != 0 {
		b = e
		z = S
		aI = ac
		goto K
	}
	bv = 0
	bw = base.B2i32(y != 95)
	if y != 95 {
		P = e
		aX = bw
		av = A
		aY = y
		aZ = B
		a0 = t
		aw = u
		ax = v
		C = bv
		goto av
	}
	aG = bw
	V = bv
	goto C
D:
	m.StepsLeft = c - 1
	Fn9258(m, e)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dc = m.G1
	if dc == bx {
		h = e
		i = aG
		j = A
		k = V
		l = y
		n = B
		o = t
		p = u
		q = v
		r = bx
		goto a
	}
	goto E
F:
	W = aG
	goto G
H:
	m.StepsLeft = c - 1
	df = Fn9412(m, e, W, B)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = e
		i = W
		j = A
		k = V
		l = y
		n = B
		o = t
		p = u
		q = v
		r = 2
		goto a
	}
	aH = df
	goto I
L:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		h = b
		i = z
		j = A
		k = aI
		l = y
		n = B
		o = t
		p = u
		q = v
		r = 3
		goto a
	}
	goto M
N:
	by = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bz = b + 32
	dl = *(*int32)(unsafe.Add(a, uint32(bz)))
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	L = dm
	aJ = base.B2i32(by != dl)
	N = by
	ad = bz
	goto O
P:
	if aJ != 0 {
		goto aB
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if do == L {
		bA = b + 40
		dp = *(*int32)(unsafe.Add(a, uint32(bA)))
		bH = bA
		g = dp
		aO = t
		al = u
		E = v
		goto V
	}
aB:
	ae = b + 4
	af = b + 40
	ag = b + 364
	ah = L - N
	goto Q
R:
	dr = m.G1
	if dr == 2 {
		goto aC
	}
	aj = ae
	aK = ag
	aL = N
	aM = ah
aD:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto aE
	}
	bB = 0
aF:
	if base.B2i32(dA == 0)|base.B2i32(bB == 0) != 0 {
		goto aG
	}
	bD = aj
aH:
	dK = m.G1
	if dK == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dU = m.G1
	if dU == 1 {
		h = b
		i = z
		j = L
		k = ae
		l = N
		n = ad
		o = af
		p = ag
		q = ah
		r = 4
		goto a
	}
	aN = bE
	goto S
aC:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	dx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = dw
	aK = dx
	aL = dy
	aM = dz
	goto aD
aJ:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bC
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aM
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bE = 0
	goto c
aE:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bB = dH
	goto aF
aG:
	bC = 0
	m.StepsLeft = c - 1
	dI = Fn9108(m, aj, aK, aL, aM, bC)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aJ
	}
	bD = dI
	goto aH
aI:
	bE = bD
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	bF = b + 36
	*(*int32)(unsafe.Add(a, uint32(bF))) = L
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	bG = bF
	goto U
W:
	dX = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(g) < uint32(dX) {
		goto aK
	}
	aP = 0
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(b+288)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aQ = bI
	aR = aP
	aS = base.B2i32(uint32(aP) < uint32(d0))
	goto X
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(b+304)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+g<<2)))
	aP = dZ
	goto aL
Y:
	if aS == 0 {
		goto aM
	}
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(b+188)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bL = *(*int32)(unsafe.Add(a, uint32(b+192)))
	am = bL - bK
	aU = 0
	an = bK - d5
	aV = bL
	goto Z
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+292)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ+aR*24+16)))
	aT = d2 - d3
	d4 = base.B2i32(aT != -1)
	if aT != -1 {
		bM = d4
		F = aT
		bN = bJ
		bO = aO
		goto ac
	}
	goto aN
aa:
	m.StepsLeft = c - 1
	Fn9251(m, b, g, an, am, 0)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = b
		i = z
		j = am
		k = g
		l = aU
		n = an
		o = aV
		p = al
		q = E
		r = 5
		goto a
	}
	goto ab
ad:
	d9 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bQ = d9 - bP
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bQ
	ea = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bR = bP - ea
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bR
	ao = b + 364
	G = bQ
	H = bR
	goto ae
af:
	bS = 0
	ec = m.G1
	if ec == 2 {
		goto aO
	}
	ap = ao
	X = g
aP:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	bU = bS
aR:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto aS
	}
	bV = base.B2i32(X == 0)
aT:
	if eq|bV == 0 {
		goto aU
	}
aV:
	et = m.G1
	bW = 0
	if base.B2i32(et == bW)|base.B2i32(bU == bW) != 0 {
		goto aW
	}
aX:
	ev = m.G1
	if ev == 0 {
		goto aY
	}
aZ:
	ew = m.G1
	if ew == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eH = m.G1
	if eH == 1 {
		h = b
		i = z
		j = ao
		k = g
		l = F
		n = G
		o = H
		p = al
		q = E
		r = 6
		goto a
	}
	Y = bY
	goto ag
aO:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bT)))
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ap = eh
	X = ei
	goto aP
a1:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ap
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = X
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	bY = 0
	goto d
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bU = ep
	goto aR
aS:
	bV = bS
	goto aT
aU:
	es = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if uint32(X) <= uint32(es) {
		goto aZ
	}
	goto aV
aW:
	m.StepsLeft = c - 1
	Fn9640(m, 16863093, 16906885, 310, 16793222)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto a1
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ex = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bY = ex + X<<3 - 8
	goto d
ah:
	eJ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	O = base.B2i32(eJ == 0)
	goto ai
aj:
	if O == 0 {
		goto a2
	}
a3:
	Z = b + 16
	goto ak
a2:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM == 95 {
		aW = z
		at = Y
		goto b
	}
	goto a3
al:
	m.StepsLeft = c - 1
	eO = Fn9104(m, Z, z, g)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = b
		i = z
		j = Z
		k = g
		l = F
		n = G
		o = H
		p = O
		q = E
		r = 7
		goto a
	}
	aq = eO
	goto am
an:
	if aq != 0 {
		aW = aq
		at = Z
		goto b
	}
	ar = b + 4
	as = b + 276
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn9114(m, ar, as, H, G, 221)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = b
		i = ar
		j = as
		k = g
		l = F
		n = G
		o = H
		p = O
		q = E
		r = 8
		goto a
	}
	goto aq
ar:
	au = aW
	goto as
at:
	m.StepsLeft = c - 1
	eV = Fn9359(m, b, au, g, F)
	a = m.M
	c = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = b
		i = au
		j = at
		k = g
		l = F
		n = G
		o = H
		p = O
		q = E
		r = 9
		goto a
	}
	bZ = eV
	goto au
aw:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if eY != 166 {
		cs = P
		ct = aX
		cu = av
		cv = C
		cw = aY
		cx = aZ
		cy = a0
		cz = aw
		cA = ax
		goto t
	}
	b0 = P + 28
	eZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(P+172)))
	az = ay - e0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if C == 0 {
		goto a4
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	e5 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b3 = e3 - ay
	b4 = e4 + (e5 - az)
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	gY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = gZ
	aA = d + 8
	a1 = ay
	a2 = az
	aB = b1
	aC = e1
	goto ax
a4:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = e2 - ay
	b3 = b2
	b4 = b2
	goto a5
ay:
	aD = 0
	e7 = m.G1
	if e7 == 2 {
		goto a6
	}
	aE = aC
	a3 = aB
	a4 = aA
	a5 = C
	a6 = d
	b5 = aD
	a7 = aD
a7:
	fj = m.G1
	if fj == 2 {
		goto a8
	}
	b6 = aD
a9:
	fq = m.G1
	if fq == 0 {
		goto ba
	}
	J = b5
	b8 = aD
bb:
	fr = m.G1
	if fr == 0 {
		goto bc
	}
bd:
	ft = m.G1
	cb = 0
	if base.B2i32(ft == cb)|base.B2i32(b6 == cb) != 0 {
		goto be
	}
	cc = J
bf:
	D = cc
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fH = m.G1
	if fH == 1 {
		h = aA
		i = a1
		j = av
		k = C
		l = a2
		n = aB
		o = aC
		p = aw
		q = ax
		r = 10
		goto a
	}
	ce = cd
	goto az
a6:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 28
	fb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(I)))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(I)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = fc
	a3 = fi
	a4 = fe
	a5 = ff
	a6 = fg
	b5 = fh
	a7 = fd
	goto a7
bi:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = J
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 28
	cd = 0
	goto e
a8:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	b6 = fp
	goto a9
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = b7
	b8 = base.B2i32(b7 == 0)
	goto bb
bc:
	if b8 != 0 {
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(J+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	b9 = fs - a8
	ca = J + a8
	aF = (-12 - ca) & 3
	if uint32(b9) < uint32(aF) {
		goto f
	}
	if !(uint32(b9-aF) < 28) {
		*(*int32)(unsafe.Add(a, uint32(J+8))) = aF + a8 + 28
		D = aF + (ca + 12)
		goto bg
	}
f:
	goto bd
be:
	m.StepsLeft = c - 1
	fu = Fn9069(m, aE, 28, 4)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bi
	}
	cc = fu
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a3
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a7)
	fx = 9
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(fx)
	g0 = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = g1
	cd = D
	goto e
aA:
	m.G0 = d + 48
	m.StepsLeft = c
	return a9
q:
	cn = 0
	fK = m.G1
	if fK == 2 {
		goto bj
	}
	co = cn
bk:
	fR = m.G1
	if fR == 2 {
		goto bl
	}
	cp = cn
bm:
	fY = m.G1
	if fY == 0 {
		goto bn
	}
	bj = co
bo:
	f0 = m.G1
	cq = 0
	if base.B2i32(f0 == cq)|base.B2i32(cp == cq) != 0 {
		goto bp
	}
bq:
	f3 = m.G1
	if f3 == 0 {
		goto br
	}
bs:
	ge = m.G1
	if ge == 1 {
		h = ba
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = bg
		p = bh
		q = bi
		r = 11
		goto a
	}
	goto r
bj:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	co = fQ
	goto bk
bt:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cr
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = bj
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cr
	goto bs
bl:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cp = fX
	goto bm
bn:
	fZ = m.G0
	Q = fZ - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 17589
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 16787147
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(Q))) = 16919609
	bj = Q
	goto bo
bp:
	m.StepsLeft = c - 1
	f1 = Fn9710(m, 18698112, 17008085, bj)
	a = m.M
	c = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cB = 0
	gh = m.G1
	if gh == 2 {
		goto bu
	}
	cC = cB
bv:
	gp = m.G1
	if gp == 2 {
		goto bw
	}
	cD = cB
bx:
	gw = m.G1
	if gw == 0 {
		goto by
	}
	bk = cC
bz:
	gy = m.G1
	cE = 0
	if base.B2i32(gy == cE)|base.B2i32(cD == cE) != 0 {
		goto bA
	}
bB:
	gB = m.G1
	if gB == 0 {
		goto bC
	}
bD:
	gM = m.G1
	if gM == 1 {
		h = cs
		i = ct
		j = cu
		k = cv
		l = cw
		n = cx
		o = cy
		p = cz
		q = cA
		r = 12
		goto a
	}
	goto v
bu:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cC = gn
	goto bv
bE:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cF
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = bk
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cF
	goto bD
bw:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cD = gv
	goto bx
by:
	gx = m.G0
	R = gx - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 2752
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 16868090
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(R))) = 16919571
	bk = R
	goto bz
bA:
	m.StepsLeft = c - 1
	gz = Fn9710(m, 18698112, 17008085, bk)
	a = m.M
	c = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bE
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, bL, bM, bN, bO, bP, E, bQ, bR, bS, bT, bU, bV, bW, bX, b int32
	var a3, H, I, e, a4, aJ, aK, bY, bZ, b0, b1, b2, b3, b4, h, b5 int32
	var b6, b7, r, al, b8, a5, b9, ca, f, cb, a6, cc, am, D, a7, cd int32
	var ce, cf, a8, cg, a9, i, ch, ci, ba, an, aL, cj, ck, cl, cm, ao int32
	var cn, ap, co, F, Z, cp, aq, aa, N, cq, ar, s, bb, t, cr, bc int32
	var cs, bd, ct, be, cu, bf, cv, bg, cw, bh, cx, bi, aM, cy, aN, aO int32
	var aP, bj, cz, bk, bl, bm, bn, aQ, aR, bo, aS, bp, bq, aT, aU, aV int32
	var cA, br, cB, cC, ab, O, as, d, J, ac, cD, cE, cF, P, cG, cH int32
	var cI, cJ, Q, at, K, cK, cL, cM, ad, cN, bs, bt, cO, bu, cP, cQ int32
	var R, au, av, S, aw, cR, cS, cT, ae, cU, bv, bw, aW, cV, cW, cX int32
	var T, ax, ay, af, L, cY, cZ, c0, ag, c1, bx, by, c2, bz, c3, c4 int32
	var U, az, aA, V, aB, c5, c6, c7, ah, c8, bA, aX, c9, bB, da, db int32
	var W, aC, aD, X, Y, dc, dd, de, ai, df, bC, bD, aE, dg, dh, di int32
	var aF, aG, aH, aI, dj, dk, dl, aY, dm, bE, j, k, l, g, n, o int32
	var p, q, dn, aj, bF, bG, bH, aZ, a0, bI, bJ, do, dp, dq, a1, a2 int32
	var dr, ds, dt, bK, du, u, v, w, x, y, z, A, B, C, dv, dw int32
	var dx, dy, dz, dA, G, dB, dC, dD int32
	ak = 0
	bL = m.G1
	if bL == 2 {
		goto d
	}
	b = l0
	a3 = l1
	H = l2
	I = l3
	e = l4
	a4 = ak
	aJ = ak
	aK = ak
e:
	bY = m.G1
	if bY == 2 {
		goto f
	}
	h = ak
g:
	b5 = m.G1
	if b5 == 0 {
		goto h
	}
	r = a3
	al = a4
i:
	b8 = m.G1
	a5 = 0
	if base.B2i32(b8 == a5)|base.B2i32(h == a5) != 0 {
		goto j
	}
	f = aJ
k:
	cb = m.G1
	if cb == 0 {
		goto l
	}
	am = al
	D = aK
m:
	if uint32(r) < uint32(I) {
		goto n
	}
	a7 = 0
o:
	cd = m.G1
	if cd|D == 0 {
		i = a7
		goto p
	}
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	a9 = I
r:
	i = a9
p:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	an = H
	aL = am
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	ab = r
	O = an
	as = i
	d = aL
	J = f
	ac = D
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	P = as
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	Q = ab
	at = e
	K = ac
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	ad = at
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	R = Q
	au = O
	av = P
	S = ad
	aw = J
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
	ae = au
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	T = R
	ax = ae
	ay = av
	af = aw
	L = K
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
	ag = S
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	U = T
	az = ax
	aA = ay
	V = ag
	aB = af
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
	ah = az
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	W = U
	aC = ah
	aD = aA
	X = aB
	Y = L
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 7) != 0 {
		goto Q
	}
	ai = V
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	aF = W
	aG = aC
	aH = aD
	aI = ai
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 8) != 0 {
		goto U
	}
	aY = b
V:
	dm = m.G1
	if dm != 0 {
		goto W
	}
	bE = aY + aH
X:
	j = aY
	k = aF
	l = aG
	g = bE
	n = aI
	o = d
	p = X
	q = Y
a:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	aj = j
	bF = k
	bG = l
	bH = g
	aZ = n
	a0 = o
	bI = p
	bJ = q
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	a1 = bF
	a2 = bG
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 9) != 0 {
		goto ac
	}
	bK = aj
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 32
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	bR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(E)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b = bQ
	a3 = bX
	H = bR
	I = bS
	e = bT
	a4 = bU
	aJ = bV
	aK = bW
	goto e
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = C
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = B
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 32
	m.StepsLeft = c
	return 0
f:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	h = b4
	goto g
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	r = b7
	al = b6
	goto i
j:
	m.StepsLeft = c - 1
	b9 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, r, I, b)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = b
		v = r
		w = H
		x = I
		y = e
		z = al
		A = aJ
		B = aK
		C = 0
		goto b
	}
	f = b9
	goto k
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = a6
	D = base.B2i32(a6 != cc)
	goto m
n:
	a7 = am
	goto o
q:
	m.StepsLeft = c - 1
	cf = Fn6993(m, r, I, b)
	a = m.M
	c = m.StepsLeft
	a8 = 1
	cg = m.G1
	if cg == a8 {
		u = b
		v = r
		w = H
		x = I
		y = e
		z = am
		A = f
		B = D
		C = a8
		goto b
	}
	a9 = cf
	goto r
s:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	ba = ci + i
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	an = base.B2i32(125152 < uint32(f-65))
	aL = ba
	goto t
u:
	if an != 0 {
		aa = an
		N = aL
		goto c
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>13)&524286)+uint32(_consts[87]))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&254)+uint32(_consts[87]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f&127<<1)+uint32(_consts[88]))))
	ao = ck + (cl + cm)
	cn = base.B2i32(3205 < uint32(ao))
	if 3205 < uint32(ao) {
		aa = ao
		N = cn
		goto c
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[89]))))
	co = base.B2i32(ap < 0)
	if ap < 0 {
		aa = ap
		N = co
		goto c
	}
	F = ap * 20
	Z = F + 18530208
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	if cp != f {
		aa = F
		N = Z
		goto c
	}
	aq = F + 18530212
	if aq != 0 {
		goto af
	}
	aa = aq
	N = Z
c:
	cq = base.B2i32(i <= 0)
	if i <= 0 {
		j = cq
		k = r
		l = aa
		g = i
		n = e
		o = N
		p = f
		q = D
		goto a
	}
	ar = i & 7
	if 8 <= uint32(i) {
		goto ag
	}
	bk = r
	bl = e
	bm = N
ah:
	bn = ar
	aQ = bk
	aR = bl
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bo)
	aS = 1
	bp = aR + aS
	bq = aQ + aS
	aT = bn - aS
	if aT != 0 {
		bn = aT
		aQ = bq
		aR = bp
		goto ai
	}
	j = aT
	k = bq
	l = bo
	g = i
	n = bp
	o = bm
	p = f
	q = D
	goto a
af:
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	aV = aU & 7
	switch aV {
	case 0:
		j = b
		k = aU
		l = aq
		g = aV
		n = e
		o = Z
		p = f
		q = D
		goto a
	case 1:
		aj = b
		bF = aU
		bG = aq
		bH = aV
		aZ = e
		a0 = Z
		bI = f
		bJ = D
		goto Z
	default:
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	br = b + 28
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[91]))))
	ab = cC
	O = F + 18530212
	as = cA
	d = Z
	J = br
	ac = cB
	goto v
ag:
	s = r
	bb = i & 2147483640
	t = e
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cr)
	bc = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(s+bc))))
	*(*uint8)(unsafe.Add(a, uint32(t+bc))) = uint8(cs)
	bd = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(s+bd))))
	*(*uint8)(unsafe.Add(a, uint32(t+bd))) = uint8(ct)
	be = 3
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(s+be))))
	*(*uint8)(unsafe.Add(a, uint32(t+be))) = uint8(cu)
	bf = 4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s+bf))))
	*(*uint8)(unsafe.Add(a, uint32(t+bf))) = uint8(cv)
	bg = 5
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(s+bg))))
	*(*uint8)(unsafe.Add(a, uint32(t+bg))) = uint8(cw)
	bh = 6
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s+bh))))
	*(*uint8)(unsafe.Add(a, uint32(t+bh))) = uint8(cx)
	bi = 7
	aM = t + bi
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(s+bi))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cy)
	aN = 8
	aO = s + aN
	aP = t + aN
	bj = bb - aN
	if bj != 0 {
		s = aO
		bb = bj
		t = aP
		goto aj
	}
	cz = base.B2i32(ar == 0)
	if ar == 0 {
		j = ar
		k = aO
		l = cz
		g = i
		n = aP
		o = aM
		p = f
		q = D
		goto a
	}
	bk = aO
	bl = aP
	bm = aM
	goto ah
w:
	m.StepsLeft = c - 1
	cE = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, as, e, b)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		u = b
		v = ab
		w = O
		x = as
		y = e
		z = d
		A = J
		B = ac
		C = 2
		goto b
	}
	P = cE
	goto x
y:
	cH = base.B2i32(ab&6 == 0)
	if ab&6 == 0 {
		j = b
		k = cH
		l = O
		g = P
		n = e
		o = d
		p = J
		q = ac
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	Q = P + e
	at = cJ
	K = cI
	goto z
A:
	m.StepsLeft = c - 1
	cL = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, K, Q, b)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		u = b
		v = Q
		w = O
		x = P
		y = at
		z = d
		A = J
		B = K
		C = 3
		goto b
	}
	ad = cL
	goto B
C:
	bs = P + ad
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = base.B2i32(uint32(bt&7) < 3)
	if uint32(bt&7) < 3 {
		j = b
		k = Q
		l = cO
		g = bs
		n = ad
		o = d
		p = J
		q = K
		goto a
	}
	bu = b + 28
	cP = *(*int32)(unsafe.Add(a, uint32(bu)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = Q + ad
	au = cQ
	av = bs
	S = bu
	aw = cP
	goto D
E:
	m.StepsLeft = c - 1
	cS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, R, b)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = b
		v = R
		w = au
		x = av
		y = S
		z = d
		A = aw
		B = K
		C = 4
		goto b
	}
	ae = cS
	goto F
G:
	bv = ae + av
	bw = 4
	aW = d + bw
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cV&bw == 0 {
		j = b
		k = R
		l = ae
		g = bv
		n = S
		o = d
		p = aW
		q = K
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	T = R + ae
	ax = cX
	ay = bv
	af = aW
	L = cW
	goto H
I:
	m.StepsLeft = c - 1
	cZ = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, L, T, b)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = b
		v = T
		w = ax
		x = ay
		y = S
		z = d
		A = af
		B = L
		C = 5
		goto b
	}
	ag = cZ
	goto J
K:
	bx = ay + ag
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	c2 = base.B2i32(uint32(by&7) < 5)
	if uint32(by&7) < 5 {
		j = b
		k = T
		l = c2
		g = bx
		n = ag
		o = d
		p = af
		q = L
		goto a
	}
	bz = b + 28
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	U = T + ag
	az = c4
	aA = bx
	V = bz
	aB = c3
	goto L
M:
	m.StepsLeft = c - 1
	c6 = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, U, b)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		u = b
		v = U
		w = az
		x = aA
		y = V
		z = d
		A = aB
		B = L
		C = 6
		goto b
	}
	ah = c6
	goto N
O:
	bA = ah + aA
	aX = d + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	bB = 6
	if c9&bB != bB {
		j = b
		k = U
		l = ah
		g = bA
		n = V
		o = d
		p = aX
		q = L
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(d+28)))
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	W = U + ah
	aC = db
	aD = bA
	X = aX
	Y = da
	goto P
Q:
	m.StepsLeft = c - 1
	dd = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, Y, W, b)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		u = b
		v = W
		w = aC
		x = aD
		y = V
		z = d
		A = X
		B = Y
		C = 7
		goto b
	}
	ai = dd
	goto R
S:
	bC = aD + ai
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	aE = 7
	dg = base.B2i32(bD&aE != aE)
	if bD&aE != aE {
		j = b
		k = W
		l = dg
		g = bC
		n = ai
		o = d
		p = X
		q = Y
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	di = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aF = W + ai
	aG = di
	aH = bC
	aI = dh
	goto T
U:
	m.StepsLeft = c - 1
	dk = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, aF, b)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		u = b
		v = aF
		w = aG
		x = aH
		y = aI
		z = d
		A = X
		B = Y
		C = 8
		goto b
	}
	aY = dk
	goto V
W:
	bE = aH
	goto X
Y:
	m.StepsLeft = c
	return g
aa:
	dp = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = dq
	a2 = dp
	goto ab
ac:
	m.StepsLeft = c - 1
	ds = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, a1, aZ, aj)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		u = aj
		v = a1
		w = a2
		x = bH
		y = aZ
		z = a0
		A = bI
		B = bJ
		C = 9
		goto b
	}
	bK = ds
	goto ad
ae:
	m.StepsLeft = c
	return bK
}
