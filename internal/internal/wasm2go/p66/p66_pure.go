package p66

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p56"
	"unsafe"
)

func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ir, is, it, iu, iv, E, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, cw, bI, cx, cy, cz, fM, fN int32
	var cA, cB, fO, cC, cD, cE, eg, cF, cG, cH, cI, iO, iP, iQ, iR, iS int32
	var iT, iU, cJ, iV, fP, eh, ei, ah, iW, ej, b4, cK, dj, dk, dl, cL int32
	var cM, dm, dn, iX, fQ, iY, iZ, i0, fR, i1, i2, bJ, ek, fS, el, i3 int32
	var fT, i4, do, i5, fU, i6, i7, i8, i9, fV, ja, fW, c, fX, b5, A int32
	var B, bK, em, b6, C, en, d, b7, b8, b9, ca, cb, cc, cd, ce, jb int32
	var fY, cN, cf, jc, jd, je, cO, jf, fZ, dp, eo, jg, dq, f0, f1, f2 int32
	var f3, aB, Z, e, ep, aC, eq, ar, ai, be, as, aj, ak, al, am, jh int32
	var ji, jj, I, jk, dr, jl, cP, jm, ds, jn, f4, f5, jo, er, f6, es int32
	var cQ, aD, jp, jq, jr, bf, js, jt, dt, ju, f7, f8, cR, cS, et, jv int32
	var jw, jx, eu, jy, f9, du, ga, gb, gc, gd, ge, ev, ew, jz, gf, gg int32
	var gh, ex, an, ey, J, jA, dv, aa, jB, gi, gj, gk, gl, gm, at, ay int32
	var ab, bg, ez, eA, ac, cg, ch, ci, jC, jD, jE, cj, jF, cT, jG, gn int32
	var dw, eB, jH, gp, gq, gr, gs, eC, dx, jI, jJ, jK, gt, gu, eD, jL int32
	var gv, jM, jN, gw, ao, ap, au, jO, dy, gx, gy, eE, eF, jP, eG, jQ int32
	var jR, jS, jT, jU, gz, jV, jW, ad, dz, jX, jY, jZ, j0, j1, j2, j3 int32
	var gA, j4, j5, dA, gB, j6, j7, gC, dB, j8, gD, j9, eH, eI, eJ, ka int32
	var gE, kb, kc, gF, kd, ke, kf, kg, kh, ki, kj, kk, gG, kl, km, kn int32
	var eK, ko, gH, gI, az, kp, cU, dC, gJ, gK, kq, kr, eL, ks, dD, gL int32
	var dE, eM, cV, cW, kt, ku, kv, gM, dF, kw, cX, kx, gN, eN, cY, cZ int32
	var c0, dG, c1, c2, c3, c4, ky, gO, gP, dH, gQ, gR, gS, gT, gU, kz int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, eO, kA, g6, g7, g8 int32
	var aE, eP, eQ, aF, ck, bh, bi, aG, aH, bj, bk, bl, bm, kB, dI, kC int32
	var kD, kE, dJ, kF, eR, g9, kG, c5, bn, cl, kH, ha, kI, kJ, kK, hb int32
	var c6, kL, kM, kN, hc, dK, kO, kP, kQ, dL, dM, dN, eS, dO, cm, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, kR, hd, he, dX, N, aI, ae, D, c7 int32
	var O, P, Q, R, S, T, U, V, kS, kT, c8, kU, kV, kW, kX, hf int32
	var av, kY, kZ, k0, k1, hg, hh, cn, k2, k3, k4, k5, k6, hi, k7, hj int32
	var k8, c9, bL, k9, hk, la, lb, lc, ld, le, dY, lf, lg, dZ, lh, li int32
	var lj, eT, lk, ll, hl, lm, ln, hm, hn, ho, hp, d0, lo, lp, da, lq int32
	var lr, ls, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var lt, lu, hE, hF, co, bM, bN, bO, bP, aJ, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, lv, hG, hH, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, d1 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, lw, lx, hI, fc, hJ, fd, fe, ff int32
	var db, fg, hK, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, ly, d2 int32
	var hL, hM, hN, aK, cp, aL, aM, aN, aq, aO, aw, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, lz, lA, dc, lB, hO, lC, lD, lE, hP, fs int32
	var lF, lG, lH, hQ, hR, H, hS, bo, bp, bq, br, bs, G, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, lI, lJ, lK, hT, lL, hU, lM, dd int32
	var lN, hV, lO, lP, lQ, lR, lS, d3, lT, lU, d4, lV, lW, lX, ft, lY int32
	var lZ, l5, l6, l7, hW, hX, hY, fu, l8, l9, d5, ma, mb, W, bY, bE int32
	var a0, K, bZ, a1, a2, a3, ax, X, a4, a5, aA, a6, a7, a8, a9, ba int32
	var mc, hZ, h0, h1, fv, md, fw, me, mf, mg, mh, mi, h2, mj, mk, af int32
	var d6, ml, mm, mn, mo, mp, mq, mr, h3, ms, mt, d7, h4, mu, mv, h5 int32
	var d8, mw, h6, mx, fx, fy, fz, my, h7, mz, mA, h8, mB, mC, mD, mE int32
	var mF, mG, mH, mI, h9, mJ, mK, mL, fA, mM, bb, mN, fB, mO, mP, fC int32
	var mQ, mR, mS, ag, mT, d9, mU, mV, ea, mW, eb, mX, ia, ec, mY, fD int32
	var cq, ib, ic, id, ie, fE, ig, ih, ii, fF, ij, ik, mZ, de, il, im int32
	var cr, m0, m1, m2, cs, m3, fG, fH, m4, in, ed, m5, m6, m7, ee, m8 int32
	var io, m9, ct, cu, na, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, nb, nc, nd, ne, nf, ng, F, nh int32
	var ni, nj int32
	var nk, df, cv, bF, b0, fI, b1, b2, dg, dh, ip, bG, ef, Y, iq, b3 int64
	var fJ, fK, bc, bH, bd, di, fL, z int64
	_, _, _, _ = ll, lm, lZ, l6
	L = 0
	ir = m.G1
	if ir == 2 {
		goto v
	}
	cw = l0
	bI = l1
	cx = l2
	cy = l3
	cz = l4
	fM = L
	fN = L
	cA = L
	cB = L
	fO = L
	cC = L
	cD = L
	cE = L
	eg = L
	cF = L
	cG = L
	cH = L
	cI = L
	df = 0
w:
	iO = m.G1
	if iO == 2 {
		goto x
	}
	cJ = L
y:
	iV = m.G1
	if iV == 0 {
		goto z
	}
	ei = fN
	ah = fO
A:
	iW = m.G1
	if iW == 0 {
		goto B
	}
	cL = cw
	cM = fM
	dm = ei
	dn = eg
C:
	iX = m.G1
	fQ = 0
	if base.B2i32(iX == fQ)|base.B2i32(cJ == fQ) != 0 {
		goto D
	}
E:
	iZ = m.G1
	if iZ == 0 {
		goto F
	}
G:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(cJ == 1) != 0 {
		goto H
	}
I:
	i2 = m.G1
	if i2 == 0 {
		ct = cM
		cu = ah
		goto b
	}
	bJ = cL
	ek = cM
	fS = dm
	el = dn
J:
	i3 = m.G1
	if i3 == 0 {
		goto K
	}
	do = fS
L:
	i5 = m.G1
	if do != 0 {
		goto M
	}
	fU = 1
N:
	if fU != 0 {
		goto O
	}
P:
	i9 = m.G1
	if i9 == 0 {
		goto Q
	}
m:
	if bI != 0 {
		goto R
	}
	fV = 17010062
S:
	ja = m.G1
	if ja != 0 {
		goto T
	}
	fW = fV
U:
	c = bJ
	fX = bI
	b5 = cx
	A = cy
	B = cz
	bK = fW
	em = do
	b6 = cA
	C = cJ
	en = cB
	d = ah
	b7 = cC
	b8 = cD
	b9 = cE
	ca = el
	cb = cF
	cc = cG
	cd = cH
	ce = cI
	cv = df
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto W
	}
	cN = fX
	cf = em
X:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(C == 3) != 0 {
		goto Y
	}
	cO = en
Z:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	dp = cN
	eo = bK
ab:
	jg = m.G1
	if jg == 0 {
		goto ac
	}
	f0 = dp
	f1 = b6
	f2 = b9
	f3 = ca
ad:
	aB = f0
	Z = b5
	e = eo
	ep = cf
	aC = f1
	eq = cO
	ar = b7
	ai = b8
	be = f2
	as = f3
	aj = cb
	ak = cc
	al = cd
	am = ce
	bF = cv
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(C == 4) != 0 {
		goto af
	}
	I = eq
ag:
	jk = m.G1
	if jk != 0 {
		goto ah
	}
	dr = base.B2i32(Z == 0)
ai:
	jl = m.G1
	if jl == 0 {
		goto aj
	}
	cP = dr
ak:
	jm = m.G1
	if jm == 0 {
		goto al
	}
	es = aB
	cQ = cP
	aD = be
	b0 = bF
am:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(C == 5) != 0 {
		goto an
	}
	bf = aC
ao:
	js = m.G1
	if js == 0 {
		goto ap
	}
	dt = es
aq:
	ju = m.G1
	if ju == 0 {
		goto ar
	}
	f7 = dt
	f8 = cQ
as:
	cR = f7
	cS = f8
	et = ar
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(C == 6) != 0 {
		goto au
	}
	eu = et
av:
	jy = m.G1
	if jy == 0 {
		goto aw
	}
	gb = cR
	gc = cS
	gd = eu
ax:
	ge = gb
	ev = gc
	ew = gd
ay:
	jz = m.G1
	if jz == 0 {
		goto az
	}
	gg = ge
aA:
	gh = gg
	ex = ev
	an = bf
	ey = ew
	J = aD
	fI = b0
aB:
	jA = m.G1
	if jA == 0 {
		goto aC
	}
	dv = gh
	aa = as
aD:
	jB = m.G1
	if jB == 0 {
		goto aE
	}
	gk = dv
	gl = ex
	gm = aj
aF:
	at = gk
	ay = Z
	ab = gl
	bg = I
	ez = ey
	eA = ai
	ac = gm
	cg = ak
	ch = al
	ci = am
	b1 = fI
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(C == 7) != 0 {
		goto aH
	}
	cj = eA
aI:
	jF = m.G1
	if jF == 0 {
		goto aJ
	}
	cT = ez
aK:
	jG = m.G1
	if jG == 0 {
		goto aL
	}
	dw = cT
	eB = cj
aM:
	jH = m.G1
	if jH == 0 {
		goto aN
	}
	eC = dw
	dx = eB
aO:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(C == 8) != 0 {
		goto aP
	}
aQ:
	jK = m.G1
	if jK != 0 {
		goto aR
	}
	gt = 17926056
aS:
	gu = eC
	eD = gt
aT:
	jL = m.G1
	if jL == 0 {
		goto aU
	}
	gw = gu
	ao = eD
	ap = ch
	au = ci
aV:
	jO = m.G1
	if jO|ap == 0 {
		goto aW
	}
	eE = gw
	eF = cg
aX:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(C == 9) != 0 {
		goto aY
	}
	gH = eF
aZ:
	gI = eE
	az = gH
a0:
	kp = m.G1
	if kp == 0 {
		goto a1
	}
	dE = at
	eM = ay
	cV = bg
	cW = gI
	dg = b1
a2:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(C == 10) != 0 {
		goto a3
	}
a4:
	kv = m.G1
	if kv == 0 {
		goto a5
	}
	cY = dE
	cZ = eM
	c0 = cV
	dG = cW
	c1 = ao
	c2 = az
	c3 = ap
	c4 = au
	dh = dg
h:
	ky = m.G1
	if ky == 0 {
		goto a6
	}
	gR = cY
	gS = ab
	gT = dG
	gU = ac
a7:
	kz = m.G1
	if kz != 0 {
		goto a8
	}
	gV = J
a9:
	gW = gR
	gX = cZ
	gY = gS
	gZ = c0
	g0 = gT
	g1 = c1
	g2 = gU
	g3 = c2
	g4 = c3
	g5 = c4
	ip = dh
	eO = gV
ba:
	kA = m.G1
	if kA == 0 {
		goto bb
	}
	g7 = gW
bc:
	g8 = g7
	aE = gX
	eP = eO
	eQ = gY
	aF = an
	ck = gZ
	bh = g0
	bi = g1
	aG = J
	aH = aa
	bj = g2
	bk = g3
	bl = g4
	bm = g5
	bG = ip
bd:
	kB = m.G1
	if kB != 0 {
		goto be
	}
	dI = 1
bf:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(C == 11) != 0 {
		goto bg
	}
	dJ = eQ
bh:
	kF = m.G1
	if kF == 0 {
		goto bi
	}
	c5 = dI
	bn = eP
	cl = dJ
bj:
	kH = m.G1
	if c5 != 0 {
		goto bk
	}
	ha = 1
bl:
	if ha != 0 {
		goto bm
	}
	c6 = c5
bn:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(C == 13) != 0 {
		goto bo
	}
bp:
	kN = m.G1
	if kN == 0 {
		goto bq
	}
	dK = ck
br:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(C == 14) != 0 {
		goto bs
	}
bt:
	kQ = m.G1
	if kQ == 0 {
		H = c
		hS = c6
		bo = aE
		bp = A
		bq = B
		br = bn
		bs = cl
		G = aF
		bt = C
		bu = dK
		bv = d
		bw = bh
		bx = bi
		by = aG
		bz = aH
		bA = bj
		bB = bk
		bC = bl
		bD = bm
		bH = bG
		goto bu
	}
	dL = c6
	dM = aE
	dN = bn
	eS = cl
	dO = aF
	cm = dK
	dP = bh
	dQ = bi
	dR = aG
	dS = aH
	dT = bj
	dU = bk
	dV = bl
	dW = bm
	ef = bG
n:
	kR = m.G1
	if kR == 0 {
		goto bv
	}
	he = eS
bw:
	dX = dL
	N = dM
	aI = dN
	ae = he
	D = dO
	c7 = cm
	O = dP
	P = dQ
	Q = dR
	R = dS
	S = dT
	T = dU
	U = dV
	V = dW
	Y = ef
i:
	kS = m.G1
	if kS == 0 {
		goto bx
	}
	c8 = dX
by:
	kU = m.G1
	if kU|c8 != 0 {
		goto bz
	}
	av = 0
bA:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(C == 16) != 0 {
		goto bB
	}
bC:
	k0 = m.G1
	if k0 == 0 {
		goto bD
	}
	c9 = c8
	bL = aI
bE:
	k9 = m.G1
	if c9 != 0 {
		goto bF
	}
	hk = 1
bG:
	if hk != 0 {
		goto bH
	}
bI:
	ld = m.G1
	if ld == 0 {
		goto bJ
	}
	dY = c9
bK:
	lf = m.G1
	if lf == 0 {
		goto bL
	}
	dZ = dY
bM:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(C == 18) != 0 {
		goto bN
	}
	eT = dZ
bO:
	lk = m.G1
	if lk == 0 {
		goto bP
	}
	hn = eT
	ho = ae
bQ:
	hp = hn
	d0 = ho
bR:
	lo = m.G1
	if lo == 0 {
		goto bS
	}
	da = hp
bT:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(C == 19) != 0 {
		goto bU
	}
bV:
	ls = m.G1
	if ls == 0 {
		co = da
		bM = N
		bN = bL
		bO = d0
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
	hq = da
	hr = N
	hs = bL
	ht = d0
	hu = D
	hv = av
	hw = O
	hx = P
	hy = Q
	hz = R
	hA = S
	hB = T
	hC = U
	hD = V
	iq = Y
bW:
	lt = m.G1
	if lt == 0 {
		goto bX
	}
	hE = hs
	hF = hv
bY:
	co = hq
	bM = hr
	bN = hE
	bO = ht
	bP = hu
	aJ = hF
	bQ = hw
	bR = hx
	bS = hy
	bT = hz
	bU = hA
	bV = hB
	bW = hC
	bX = hD
	b3 = iq
c:
	lv = m.G1
	if lv == 0 {
		goto bZ
	}
	hH = co
b0:
	eU = c
	eV = hH
	eW = bM
	eX = A
	eY = B
	eZ = bN
	e0 = bO
	e1 = bP
	e2 = C
	e3 = aJ
	d1 = d
	e4 = bQ
	e5 = bR
	e6 = bS
	e7 = bT
	e8 = bU
	e9 = bV
	fa = bW
	fb = bX
	fJ = b3
o:
	lw = m.G1
	if lw == 0 {
		goto b1
	}
	hI = eZ
b2:
	fc = eU
	hJ = eV
	fd = eW
	fe = eX
	ff = eY
	db = hI
	fg = e0
	hK = e1
	fh = e2
	fi = e3
	fj = d1
	fk = e4
	fl = e5
	fm = e6
	fn = e7
	fo = e8
	fp = e9
	fq = fa
	fr = fb
	fK = fJ
b3:
	ly = m.G1
	if ly == 0 {
		goto b4
	}
	hM = hJ
	hN = hK
b5:
	aK = fc
	cp = hM
	aL = fd
	aM = fe
	aN = ff
	aq = db
	aO = fg
	aw = hN
	aP = fh
	aQ = fi
	aR = fj
	aS = fk
	aT = fl
	aU = fm
	aV = fn
	aW = fo
	aX = fp
	aY = fq
	aZ = fr
	bc = fK
d:
	lz = m.G1
	if lz == 0 {
		goto b6
	}
	dc = cp
b7:
	lB = m.G1
	if dc != 0 {
		goto b8
	}
	hO = 1
b9:
	if hO != 0 {
		goto ca
	}
	fs = dc
cb:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(aP == 21) != 0 {
		goto cc
	}
cd:
	lH = m.G1
	if lH == 0 {
		goto ce
	}
	hR = fs
cf:
	H = aK
	hS = hR
	bo = aL
	bp = aM
	bq = aN
	br = aq
	bs = aO
	G = aw
	bt = aP
	bu = aQ
	bv = aR
	bw = aS
	bx = aT
	by = aU
	bz = aV
	bA = aW
	bB = aX
	bC = aY
	bD = aZ
	bH = bc
bu:
	lI = m.G1
	if lI == 0 {
		goto cg
	}
	dd = hS
ch:
	lN = m.G1
	if dd != 0 {
		goto ci
	}
	hV = 1
cj:
	if hV != 0 {
		goto ck
	}
cl:
	lR = m.G1
	if lR == 0 {
		goto cm
	}
	d3 = dd
cn:
	lT = m.G1
	if lT == 0 {
		goto co
	}
	d4 = d3
cp:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bt == 23) != 0 {
		goto cq
	}
	ft = br
cr:
	lY = m.G1
	if lY == 0 {
		goto cs
	}
	hX = d4
ct:
	hY = hX
	fu = ft
cu:
	l8 = m.G1
	if l8 == 0 {
		goto cv
	}
	d5 = hY
cw:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(bt == 24) != 0 {
		goto cx
	}
cy:
	W = H
	bY = d5
	bE = bo
	a0 = bp
	K = bq
	bZ = fu
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
	bd = bH
e:
	mc = m.G1
	if mc == 0 {
		goto cz
	}
	fv = bY
cA:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(a3 == 25) != 0 {
		goto cB
	}
	bb = bZ
cC:
	mN = m.G1
	if mN != 0 {
		goto cD
	}
	fB = base.B2i32(K == 0)
cE:
	mO = m.G1
	if mO == 0 {
		goto cF
	}
	fC = fB
cG:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(a3 == 26) != 0 {
		goto cH
	}
	ag = fC
cI:
	mT = m.G1
	if mT != 0 {
		goto cJ
	}
	d9 = base.B2i32(ag == 0)
cK:
	mU = m.G1
	if mU == 0 {
		goto cL
	}
	cr = a1
	di = bd
cM:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(a3 == 27) != 0 {
		goto cN
	}
	cs = aA
cO:
	m3 = m.G1
	if m3 == 0 {
		goto cP
	}
	fG = cr
	fH = cs
	fL = di
p:
	m4 = m.G1
	if m4 == 0 {
		goto cQ
	}
	ed = bb
cR:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(a3 == 28) != 0 {
		goto cS
	}
cT:
	m7 = m.G1
	if m7 == 0 {
		ct = ed
		cu = X
		goto b
	}
	ee = ed
q:
	m8 = m.G1
	if m8|K == 0 {
		ct = ee
		cu = X
		goto b
	}
	io = ee
cU:
	m9 = m.G1
	if m9 == 0 {
		goto cV
	}
cW:
	ct = io
	cu = X
b:
	na = m.G1
	if na == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 80
	iv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	ix = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iD = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iE = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iF = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iG = *(*int32)(unsafe.Add(a, uint32(E)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+48))
	nk = *(*int64)(unsafe.Add(a, uint32(E)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+60))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+64))
	iK = *(*int32)(unsafe.Add(a, uint32(E)+68))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+72))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+76))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = iw
	bI = iN
	cx = ix
	cy = iy
	cz = iz
	fM = iA
	fN = iB
	cA = iC
	cB = iE
	fO = iD
	cC = iF
	cD = iH
	cE = iG
	eg = iI
	cF = iJ
	cG = iL
	cH = iK
	cI = iM
	df = nk
	goto w
a:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = y
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(F)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 80
	m.StepsLeft = b
	return 0
x:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	cJ = iU
	goto y
z:
	fP = m.G0
	eh = fP - 32
	m.G0 = eh
	*(*int32)(unsafe.Add(a, uint32(eh)+24)) = 0
	ei = fP
	ah = eh
	goto A
B:
	if cw == 0 {
		goto cY
	}
	ej = 16893413
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+93)))
	cK = b4 - 109
	switch cK {
	case 0:
		goto cZ
	case 1, 2, 3, 4, 5, 6, 7, 8:
		dj = ej
		dk = b4
		dl = cK
		goto j
	case 9:
		bJ = cw
		ek = ej
		fS = b4
		el = cK
		goto J
	default:
	}
	if b4 != 186 {
		dj = ej
		dk = b4
		dl = cK
		goto j
	}
cZ:
	dj = 16899051
	dk = b4
	dl = cK
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = dj
	cL = ah + 16
	cM = 21
	dm = dk
	dn = dl
	goto C
cY:
	dj = 16923114
	dk = ei
	dl = eg
	goto j
D:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16825810, cL)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		z = df
		y = 0
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 145953
	*(*int32)(unsafe.Add(a, uint32(ah))) = 16870143
	goto G
H:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16911088, ah)
	a = m.M
	b = m.StepsLeft
	fR = 1
	i1 = m.G1
	if i1 == fR {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		z = df
		y = fR
		goto a
	}
	goto I
K:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = fT
	i4 = *(*int32)(unsafe.Add(a, uint32(bJ)+312))
	do = base.B2i32(i4 == fT)
	goto L
M:
	fU = i5
	goto N
O:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(cJ == 2) != 0 {
		goto c0
	}
c1:
	i8 = m.G1
	if i8 == 0 {
		goto m
	}
	goto P
c0:
	m.StepsLeft = b - 1
	Fn1651(m, bJ, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = bJ
		g = bI
		h = cx
		i = cy
		j = cz
		k = ek
		l = do
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		t = el
		u = cF
		v = cG
		w = cH
		x = cI
		z = df
		y = 2
		goto a
	}
	goto c1
Q:
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = -1
	goto m
R:
	fV = bI
	goto S
T:
	fW = ek
	goto U
W:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fY != 0 {
		cN = d + 28
		cf = d + 24
		goto X
	}
	eU = c
	eV = fY
	eW = b5
	eX = A
	eY = B
	eZ = bK
	e0 = em
	e1 = b6
	e2 = C
	e3 = 0
	d1 = d
	e4 = b7
	e5 = b8
	e6 = b9
	e7 = ca
	e8 = cb
	e9 = cc
	fa = cd
	fb = ce
	fJ = cv
	goto o
Y:
	m.StepsLeft = b - 1
	jd = Fn1632(m, c, bK, -1, 128, 0, cf, cN)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		f = c
		g = cN
		h = b5
		i = A
		j = B
		k = bK
		l = cf
		n = b6
		o = en
		p = d
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		z = cv
		y = 3
		goto a
	}
	cO = jd
	goto Z
aa:
	if cO != 0 {
		eU = c
		eV = cN
		eW = b5
		eX = A
		eY = B
		eZ = bK
		e0 = cf
		e1 = b6
		e2 = C
		e3 = cO
		d1 = d
		e4 = b7
		e5 = b8
		e6 = b9
		e7 = ca
		e8 = cb
		e9 = cc
		fa = cd
		fb = ce
		fJ = cv
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = base.B2i32(fZ == 0)
	eo = fZ
	goto ab
ac:
	if dp != 0 {
		hq = dp
		hr = b5
		hs = eo
		ht = cf
		hu = b6
		hv = cO
		hw = b7
		hx = b8
		hy = b9
		hz = ca
		hA = cb
		hB = cc
		hC = cd
		hD = ce
		iq = cv
		goto bW
	}
	dq = 0
	f0 = dq
	f1 = dq
	f2 = dq
	f3 = dq
	goto ad
af:
	m.StepsLeft = b - 1
	ji = Fn1633(m, e)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = c
		g = aB
		h = Z
		i = A
		j = B
		k = e
		l = ep
		n = aC
		o = eq
		p = d
		q = ar
		r = ai
		s = be
		t = as
		u = aj
		v = ak
		w = al
		x = am
		z = bF
		y = 4
		goto a
	}
	I = ji
	goto ag
ah:
	dr = ep
	goto ai
aj:
	if dr != 0 {
		dL = aB
		dM = Z
		dN = e
		eS = dr
		dO = aC
		cm = I
		dP = ar
		dQ = ai
		dR = be
		dS = as
		dT = aj
		dU = ak
		dV = al
		dW = am
		ef = bF
		goto n
	}
	cP = base.B2i32(I == 100)
	goto ak
al:
	if cP == 0 {
		goto c2
	}
	if aB != 0 {
		gh = aB
		ex = cP
		an = aC
		ey = ar
		J = be
		fI = bF
		goto aB
	}
	f5 = cP
c3:
	if e != 0 {
		goto c4
	}
	er = 0
c5:
	f6 = er<<3 | 4
	es = f6
	cQ = f5
	aD = er
	b0 = base.I64_extend_i32_u(f6)
	goto am
c2:
	ds = base.B2i32(I != 101)
	if I != 101 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		R = as
		S = aj
		T = ak
		U = al
		V = am
		Y = bF
		goto i
	}
	if aB != 0 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		R = as
		S = aj
		T = ak
		U = al
		V = am
		Y = bF
		goto i
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	f4 = jn & 1
	if f4 != 0 {
		f5 = ds
		goto c3
	}
	dX = f4
	N = Z
	aI = e
	ae = ds
	D = aC
	c7 = I
	O = ar
	P = ai
	Q = be
	R = as
	S = aj
	T = ak
	U = al
	V = am
	Y = bF
	goto i
c4:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	er = jo
	goto c5
an:
	m.StepsLeft = b - 1
	jq = Fn1603(m, c, b0)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		f = c
		g = es
		h = Z
		i = A
		j = B
		k = e
		l = cQ
		n = aC
		o = I
		p = d
		q = ar
		r = ai
		s = aD
		t = as
		u = aj
		v = ak
		w = al
		x = am
		z = b0
		y = 5
		goto a
	}
	bf = jq
	goto ao
ap:
	jt = base.B2i32(bf == 0)
	if bf == 0 {
		fc = c
		hJ = jt
		fd = Z
		fe = A
		ff = B
		db = e
		fg = cQ
		hK = bf
		fh = C
		fi = I
		fj = d
		fk = ar
		fl = ai
		fm = aD
		fn = as
		fo = aj
		fp = ak
		fq = al
		fr = am
		fK = b0
		goto b3
	}
	dt = base.B2i32(aD == 0)
	goto aq
ar:
	if dt != 0 {
		ge = dt
		ev = cQ
		ew = ar
		goto ay
	}
	f7 = 0
	f8 = bf
	goto as
au:
	m.StepsLeft = b - 1
	jw = Fn1652(m, e, cR)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		f = c
		g = cR
		h = Z
		i = A
		j = B
		k = e
		l = cS
		n = bf
		o = I
		p = d
		q = et
		r = ai
		s = aD
		t = as
		u = aj
		v = ak
		w = al
		x = am
		z = b0
		y = 6
		goto a
	}
	eu = jw
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eu
	f9 = cS + 4
	du = cR + 1
	ga = base.B2i32(aD != du)
	if aD != du {
		cR = du
		cS = f9
		et = ga
		goto at
	}
	gb = du
	gc = f9
	gd = ga
	goto ax
az:
	gf = base.B2i32(I != 100)
	if I != 100 {
		g8 = gf
		aE = Z
		eP = e
		eQ = ev
		aF = bf
		ck = I
		bh = ew
		bi = ai
		aG = aD
		aH = as
		bj = aj
		bk = ak
		bl = al
		bm = am
		bG = b0
		goto bd
	}
	gg = gf
	goto aA
aC:
	dv = base.B2i32(0 < J)
	aa = an + J<<2
	goto aD
aE:
	gi = 0
	if dv == gi {
		gW = dv
		gX = Z
		gY = ex
		gZ = I
		g0 = ey
		g1 = ai
		g2 = aj
		g3 = ak
		g4 = al
		g5 = am
		ip = fI
		eO = gi
		goto ba
	}
	gj = 0
	gk = gj
	gl = aa
	gm = gj
	goto aF
aH:
	m.StepsLeft = b - 1
	jD = Fn1653(m, e, at)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = ez
		r = eA
		s = J
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		z = b1
		y = 7
		goto a
	}
	cj = jD
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	cT = base.B2i32(e == 0)
	goto aK
aL:
	if cT != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		c2 = cg
		c3 = ch
		c4 = ci
		dh = b1
		goto h
	}
	if cj != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		c2 = cg
		c3 = ch
		c4 = ci
		dh = b1
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(e)+120))
	dw = base.B2i32(gn == 0)
	eB = gn
	goto aM
aN:
	if dw != 0 {
		gr = dw
		goto r
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	gq = base.B2i32(uint32(gp) <= uint32(at))
	if uint32(gp) <= uint32(at) {
		gr = gq
		goto r
	}
	gu = gq
	eD = eB + ac
	goto aT
r:
	gs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(gs)+64)) = 25
	eC = gr
	dx = gs
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1651(m, dx, 25)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eC
		r = dx
		s = J
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		z = b1
		y = 8
		goto a
	}
	goto aQ
aR:
	gt = dx
	goto aS
aU:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+16)))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	jN = *(*int32)(unsafe.Add(a, uint32(e)))
	gw = gv
	ao = jN
	ap = jM
	au = gv & 63
	goto aV
aW:
	dy = 0
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+83)))
	gy = base.B2i32(gx == dy)
	if gx == dy {
		gI = gy
		az = dy
		goto a0
	}
	eE = gy
	eF = dy
	goto aX
aY:
	eG = 0
	jQ = m.G1
	if jQ == 2 {
		goto c6
	}
	ad = ao
	dz = ap
c7:
	jX = m.G1
	if jX == 2 {
		goto c8
	}
	gA = eG
c9:
	j4 = m.G1
	if j4 == 0 {
		goto da
	}
	dA = eG
	gB = eG
db:
	j6 = m.G1
	if j6 == 0 {
		goto dc
	}
	eJ = dz
dd:
	ka = m.G1
	gE = 0
	if base.B2i32(ka == gE)|base.B2i32(gA == gE) != 0 {
		goto de
	}
df:
	kc = m.G1
	if kc == 0 {
		goto dg
	}
	gF = eJ
dh:
	kd = m.G1
	if kd == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ko = m.G1
	if ko == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eE
		r = ao
		s = J
		t = aa
		u = ac
		v = eF
		w = ap
		x = au
		z = b1
		y = 9
		goto a
	}
	gH = eK
	goto aZ
c6:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 8
	jU = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(gz)))
	jW = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	ad = jV
	dz = jW
	goto c7
dj:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = 0
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = ad
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = eJ
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 8
	eK = 0
	goto k
c8:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	gA = j3
	goto c9
da:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+83)))
	dA = j5
	gB = base.B2i32(dz == 3082)
	goto db
dc:
	if gB|dA&255 == 0 {
		gF = dz
		goto dh
	}
	j7 = base.B2i32(dA&255 == 0)
	if dA&255 == 0 {
		eI = j7
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+220))
	if gC != 0 {
		eI = gC
		goto s
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+320)) = dB
	*(*uint8)(unsafe.Add(a, uint32(ad)+83)) = uint8(dB)
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+328))
	gD = j8 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+328)) = gD
	if gD == dB {
		goto dk
	}
	eH = dB
dl:
	*(*uint16)(unsafe.Add(a, uint32(ad)+332)) = uint16(eH)
	eI = eH
s:
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = 7
	eJ = eI
	goto dd
dk:
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+334)))
	eH = j9
	goto dl
de:
	m.StepsLeft = b - 1
	Fn1651(m, ad, 7)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto dj
	}
	goto df
dg:
	eK = 7
	goto k
di:
	ke = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	eK = gF & ke
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
	b2 = int64(1) << (uint(base.I64_extend_i32_u(au)) % 64) & -6148914691236517206
	cU = base.B2i32(b2 != 0)
	if b2 != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cU
		c1 = ao
		c2 = az
		c3 = ap
		c4 = au
		dh = b2
		goto h
	}
	dC = 100
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if gJ != 0 {
		aK = c
		cp = gJ
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = b2
		goto d
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if gK != 0 {
		aK = c
		cp = gK
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = b2
		goto d
	}
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < kr {
		goto dm
	}
dn:
	eL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(eL)
	ks = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ks + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+288))
	gL = base.B2i32(dD == eL)
	if dD == eL {
		aK = c
		cp = dD
		aL = gL
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = b2
		goto d
	}
	dE = dD
	eM = gL
	cV = dC
	cW = cU
	dg = b2
	goto a2
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto dn
a3:
	m.StepsLeft = b - 1
	Fn1644(m, dE, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		f = c
		g = dE
		h = eM
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = cV
		p = d
		q = cW
		r = ao
		s = J
		t = aa
		u = ac
		v = az
		w = ap
		x = au
		z = dg
		y = 10
		goto a
	}
	goto a4
a5:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = 7
	dF = *(*int32)(unsafe.Add(a, uint32(gM)+164))
	kw = base.B2i32(dF == 0)
	if dF == 0 {
		aK = c
		cp = dF
		aL = kw
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = cV
		aR = d
		aS = cW
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = dg
		goto d
	}
	cX = dF
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = 7
	kx = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	gN = kx + 1
	*(*int32)(unsafe.Add(a, uint32(cX)+40)) = gN
	eN = *(*int32)(unsafe.Add(a, uint32(cX)+164))
	if eN != 0 {
		cX = eN
		goto do
	}
	aK = c
	cp = eN
	aL = gN
	aM = A
	aN = B
	aq = e
	aO = ab
	aw = an
	aP = C
	aQ = cV
	aR = d
	aS = cW
	aT = ao
	aU = J
	aV = aa
	aW = ac
	aX = az
	aY = ap
	aZ = au
	bc = dg
	goto d
a6:
	gO = ab + 4
	gP = ac + 40
	dH = cY + 1
	gQ = base.B2i32(J != dH)
	if J != dH {
		at = dH
		ay = cZ
		ab = gO
		bg = c0
		ez = gQ
		eA = c1
		ac = gP
		cg = c2
		ch = c3
		ci = c4
		b1 = dh
		goto aG
	}
	gR = dH
	gS = gO
	gT = gQ
	gU = gP
	goto a7
a8:
	gV = e
	goto a9
bb:
	g6 = aa + eO<<2
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = g6
	goto bc
be:
	dI = g8
	goto bf
bg:
	m.StepsLeft = b - 1
	kD = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aG, aH, aF)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		f = c
		g = dI
		h = aE
		i = A
		j = B
		k = eP
		l = eQ
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 11
		goto a
	}
	dJ = kD
	goto bh
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g9 = base.B2i32(dJ == 0)
	if dJ == 0 {
		dL = dI
		dM = aE
		dN = eR
		eS = g9
		dO = aF
		cm = ck
		dP = bh
		dQ = bi
		dR = aG
		dS = aH
		dT = bj
		dU = bk
		dV = bl
		dW = bm
		ef = bG
		goto n
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+151)))
	c5 = base.B2i32(kG == 0)
	bn = eR
	cl = g9
	goto bj
bk:
	ha = kH
	goto bl
bm:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(C == 12) != 0 {
		goto dp
	}
	hb = c5
dq:
	c6 = hb
	goto bn
dp:
	m.StepsLeft = b - 1
	kJ = Fn1642(m, bn)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		f = c
		g = c5
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 12
		goto a
	}
	hb = kJ
	goto dq
bo:
	m.StepsLeft = b - 1
	Fn1580(m, bn)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 13
		goto a
	}
	goto bp
bq:
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	dK = hc
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1651(m, c, 4)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = dK
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 14
		goto a
	}
	goto bt
bv:
	hd = base.B2i32(cm == 100)
	if cm == 100 {
		aB = dL
		Z = dM
		e = dN
		ep = hd
		aC = dO
		eq = cm
		ar = dP
		ai = dQ
		be = dR
		as = dS
		aj = dT
		ak = dU
		al = dV
		am = dW
		bF = ef
		goto ae
	}
	he = hd
	goto bw
bx:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+151)))
	c8 = kT
	goto by
bz:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(C == 15) != 0 {
		goto dr
	}
	hf = c7
ds:
	av = hf
	goto bA
dr:
	m.StepsLeft = b - 1
	kW = Fn1642(m, aI)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = c7
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 15
		goto a
	}
	hf = kW
	goto ds
bB:
	m.StepsLeft = b - 1
	Fn1580(m, aI)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 16
		goto a
	}
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hg = k1 - 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = 1
	cn = hg + hh
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[0]))))
	if k3&hh != 0 {
		hg = cn
		goto dt
	}
	k4 = base.B2i32(D == 0)
	if D == 0 {
		co = k4
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(k5) <= uint32(D) {
		goto du
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(k6) <= uint32(D) {
		goto dv
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(D) < uint32(k7)) {
		hj = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(D))) = hj
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = D
		co = hj
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
du:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	c9 = base.B2i32(k8 == 0)
	bL = cn
	goto bE
dv:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(D))) = hi
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = D
	co = hi
	bM = N
	bN = cn
	bO = ae
	bP = D
	aJ = av
	bQ = O
	bR = P
	bS = Q
	bT = R
	bU = S
	bV = T
	bW = U
	bX = V
	b3 = Y
	goto c
bF:
	hk = k9
	goto bG
bH:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(C == 17) != 0 {
		goto dw
	}
dx:
	lc = m.G1
	if lc == 0 {
		co = c9
		bM = N
		bN = bL
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
	goto bI
dw:
	m.StepsLeft = b - 1
	Fn1582(m, c, D)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		f = c
		g = c9
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 17
		goto a
	}
	goto dx
bJ:
	le = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = base.B2i32(le == 0)
	goto bK
bL:
	if dY != 0 {
		hp = dY
		d0 = ae
		goto bR
	}
	lg = *(*int32)(unsafe.Add(a, _consts[2]))
	dZ = lg
	goto bM
bN:
	m.StepsLeft = b - 1
	li = m.T0[dZ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		f = c
		g = dZ
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 18
		goto a
	}
	eT = li
	goto bO
bP:
	ll = 18703064
	hl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = hl - eT
	lm = 18703100
	ln = *(*int32)(unsafe.Add(a, _consts[4]))
	hm = ln - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = hm
	hn = hm
	ho = hl
	goto bQ
bS:
	lp = *(*int32)(unsafe.Add(a, _consts[5]))
	da = lp
	goto bT
bU:
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		f = c
		g = da
		h = N
		i = A
		j = B
		k = bL
		l = d0
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 19
		goto a
	}
	goto bV
bX:
	lu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hE = lu
	hF = 0
	goto bY
bZ:
	hG = base.B2i32(aJ == 0)
	if aJ == 0 {
		fX = hG
		b5 = bM
		bK = bN
		em = bO
		b6 = bP
		en = aJ
		b7 = bQ
		b8 = bR
		b9 = bS
		ca = bT
		cb = bU
		cc = bV
		cd = bW
		ce = bX
		cv = b3
		goto V
	}
	hH = hG
	goto b0
b1:
	lx = *(*int32)(unsafe.Add(a, uint32(d1)+24))
	hI = lx
	goto b2
b4:
	d2 = 0
	hL = base.B2i32(db == d2)
	if db == d2 {
		W = fc
		bY = hL
		bE = fd
		a0 = fe
		K = ff
		bZ = db
		a1 = fg
		a2 = d2
		a3 = fh
		ax = fi
		X = fj
		a4 = fk
		a5 = fl
		aA = fm
		a6 = fn
		a7 = fo
		a8 = fp
		a9 = fq
		ba = fr
		bd = fK
		goto e
	}
	hM = hL
	hN = d2
	goto b5
b6:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+151)))
	dc = base.B2i32(lA == 0)
	goto b7
b8:
	hO = lB
	goto b9
ca:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(aP == 20) != 0 {
		goto dy
	}
	hP = dc
dz:
	fs = hP
	goto cb
dy:
	m.StepsLeft = b - 1
	lD = Fn1642(m, aq)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		f = aK
		g = dc
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		z = bc
		y = 20
		goto a
	}
	hP = lD
	goto dz
cc:
	m.StepsLeft = b - 1
	Fn1580(m, aq)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		f = aK
		g = fs
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		z = bc
		y = 21
		goto a
	}
	goto cd
ce:
	hQ = base.B2i32(aw == 0)
	if aw == 0 {
		W = aK
		bY = hQ
		bE = aL
		a0 = aM
		K = aN
		bZ = aq
		a1 = aO
		a2 = aw
		a3 = aP
		ax = aQ
		X = aR
		a4 = aS
		a5 = aT
		aA = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bd = bc
		goto e
	}
	hR = hQ
	goto cf
cg:
	lJ = *(*int32)(unsafe.Add(a, uint32(H)+380))
	if uint32(lJ) <= uint32(G) {
		goto dA
	}
	lK = *(*int32)(unsafe.Add(a, uint32(H)+372))
	if uint32(lK) <= uint32(G) {
		goto dB
	}
	lL = *(*int32)(unsafe.Add(a, uint32(H)+376))
	if !(uint32(G) < uint32(lL)) {
		hU = *(*int32)(unsafe.Add(a, uint32(H)+360))
		*(*int32)(unsafe.Add(a, uint32(G))) = hU
		*(*int32)(unsafe.Add(a, uint32(H)+360)) = G
		W = H
		bY = hU
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		bd = bH
		goto e
	}
dA:
	lM = *(*int32)(unsafe.Add(a, uint32(H)+552))
	dd = base.B2i32(lM == 0)
	goto ch
dB:
	hT = *(*int32)(unsafe.Add(a, uint32(H)+368))
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	*(*int32)(unsafe.Add(a, uint32(H)+368)) = G
	W = H
	bY = hT
	bE = bo
	a0 = bp
	K = bq
	bZ = br
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
	bd = bH
	goto e
ci:
	hV = lN
	goto cj
ck:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(bt == 22) != 0 {
		goto dC
	}
dD:
	lQ = m.G1
	if lQ == 0 {
		W = H
		bY = dd
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		bd = bH
		goto e
	}
	goto cl
dC:
	m.StepsLeft = b - 1
	Fn1582(m, H, G)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		f = H
		g = dd
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		z = bH
		y = 22
		goto a
	}
	goto dD
cm:
	lS = *(*int32)(unsafe.Add(a, _consts[1]))
	d3 = base.B2i32(lS == 0)
	goto cn
co:
	if d3 != 0 {
		hY = d3
		fu = br
		goto cu
	}
	lU = *(*int32)(unsafe.Add(a, _consts[2]))
	d4 = lU
	goto cp
cq:
	m.StepsLeft = b - 1
	lW = m.T0[d4].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		f = H
		g = d4
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		z = bH
		y = 23
		goto a
	}
	ft = lW
	goto cr
cs:
	lZ = 18703064
	l5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = l5 - ft
	l6 = 18703100
	l7 = *(*int32)(unsafe.Add(a, _consts[4]))
	hW = l7 - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = hW
	hX = hW
	goto ct
cv:
	l9 = *(*int32)(unsafe.Add(a, _consts[5]))
	d5 = l9
	goto cw
cx:
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		f = H
		g = d5
		h = bo
		i = bp
		j = bq
		k = fu
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		z = bH
		y = 24
		goto a
	}
	goto cy
cz:
	if ax != 0 {
		h1 = bY
		goto t
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+83)))
	if hZ != 0 {
		h1 = hZ
		goto t
	}
	h0 = 0
	if K != 0 {
		io = h0
		goto cU
	}
	ct = h0
	cu = X
	goto b
t:
	fv = h1
	goto cA
cB:
	fw = 0
	me = m.G1
	if me == 2 {
		goto dE
	}
	af = W
	d6 = ax
dF:
	ml = m.G1
	if ml == 2 {
		goto dG
	}
	h3 = fw
dH:
	ms = m.G1
	if ms == 0 {
		goto dI
	}
	d7 = fw
	h4 = fw
dJ:
	mu = m.G1
	if mu == 0 {
		goto dK
	}
	fz = d6
dL:
	my = m.G1
	h7 = 0
	if base.B2i32(my == h7)|base.B2i32(h3 == h7) != 0 {
		goto dM
	}
dN:
	mA = m.G1
	if mA == 0 {
		goto dO
	}
	h8 = fz
dP:
	mB = m.G1
	if mB == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	mM = m.G1
	if mM == 1 {
		f = W
		g = fv
		h = bE
		i = a0
		j = K
		k = bZ
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = bd
		y = 25
		goto a
	}
	bb = fA
	goto cC
dE:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 8
	mi = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(h2)))
	mk = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	af = mj
	d6 = mk
	goto dF
dR:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = af
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = fz
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	fA = 0
	goto l
dG:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	h3 = mr
	goto dH
dI:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	d7 = mt
	h4 = base.B2i32(d6 == 3082)
	goto dJ
dK:
	if h4|d7&255 == 0 {
		h8 = d6
		goto dP
	}
	mv = base.B2i32(d7&255 == 0)
	if d7&255 == 0 {
		fy = mv
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(af)+220))
	if h5 != 0 {
		fy = h5
		goto u
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+320)) = d8
	*(*uint8)(unsafe.Add(a, uint32(af)+83)) = uint8(d8)
	mw = *(*int32)(unsafe.Add(a, uint32(af)+328))
	h6 = mw - 1
	*(*int32)(unsafe.Add(a, uint32(af)+328)) = h6
	if h6 == d8 {
		goto dS
	}
	fx = d8
dT:
	*(*uint16)(unsafe.Add(a, uint32(af)+332)) = uint16(fx)
	fy = fx
u:
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = 7
	fz = fy
	goto dL
dS:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(af)+334)))
	fx = mx
	goto dT
dM:
	m.StepsLeft = b - 1
	Fn1651(m, af, 7)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		goto dR
	}
	goto dN
dO:
	fA = 7
	goto l
dQ:
	mC = *(*int32)(unsafe.Add(a, uint32(af)+72))
	fA = h8 & mC
	goto l
cD:
	fB = fv
	goto cE
cF:
	if fB != 0 {
		ee = bb
		goto q
	}
	mP = base.B2i32(bb == 0)
	if bb == 0 {
		ee = bb
		goto q
	}
	fC = mP
	goto cG
cH:
	m.StepsLeft = b - 1
	mR = Fn1654(m, W)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		f = W
		g = fC
		h = bE
		i = a0
		j = K
		k = bb
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = bd
		y = 26
		goto a
	}
	ag = mR
	goto cI
cJ:
	d9 = bE
	goto cK
cL:
	if d9 != 0 {
		fG = a1
		fH = aA
		fL = bd
		goto p
	}
	if ag&3 == 0 {
		cq = ag
		goto f
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if mV == 0 {
		goto dU
	}
	ea = ag + 1
	if ea&3 == 0 {
		cq = ea
		goto f
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if mW == 0 {
		de = ea
		goto g
	}
	eb = ag + 2
	if eb&3 == 0 {
		cq = eb
		goto f
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if mX == 0 {
		de = eb
		goto g
	}
	ia = 3
	ec = ag + ia
	if ec&ia == 0 {
		cq = ec
		goto f
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if mY == 0 {
		de = ec
		goto g
	}
	fD = ag + 4
	if fD&3 != 0 {
		de = fD
		goto g
	}
	cq = fD
f:
	ib = cq - 5
	ic = cq - 4
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = 4
	ie = ib + id
	fE = ic + id
	ig = *(*int32)(unsafe.Add(a, uint32(fE)))
	ih = -2139062144
	if (16843008-ig|ig)&ih == ih {
		ib = ie
		ic = fE
		goto dV
	}
	ii = ie
	fF = fE
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = 1
	ik = ii + ij
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if mZ != 0 {
		ii = ik
		fF = fF + ij
		goto dW
	}
	de = ik
g:
	il = de - ag
dX:
	im = il + 1
	cr = im
	di = base.I64_extend_i32_u(im)
	goto cM
dU:
	il = 0
	goto dX
cN:
	m.StepsLeft = b - 1
	m1 = Fn1588(m, di)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = bb
		l = cr
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = di
		y = 27
		goto a
	}
	cs = m1
	goto cO
cP:
	if cs == 0 {
		fG = cr
		fH = cs
		fL = di
		goto p
	}
	if cr != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	ct = bb
	cu = X
	goto b
dY:
	base.MemoryCopy(m, cs, ag, cr)
	goto dZ
cQ:
	in = 7
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = in
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	ed = in
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1651(m, W, 7)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = ed
		l = fG
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = fH
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = fL
		y = 28
		goto a
	}
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto cW
cX:
	m.G0 = cu + 32
	m.StepsLeft = b
	return ct
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, fR, fS, fT, fU, fV, ai, fW, fX, fY, fZ, f0, f1, c, aL, ao int32
	var da, db, dc, f2, f3, f4, f5, f6, f7, f8, i, f9, ga, dd, gb, aM int32
	var e, gc, de, aN, ap, gd, aO, ge, df, gf, gg, bL, gh, dg, dh, bM int32
	var gi, gj, aP, gk, gl, bN, gm, gn, gp, aQ, bO, gq, gr, aR, di, dj int32
	var dk, bP, bQ, bR, dl, gs, aS, K, gt, dm, gu, f, bS, bT, bU, aT int32
	var dn, do, bV, bW, bX, dp, L, bY, dq, bZ, dr, b0, gv, b1, b2, B int32
	var b3, gw, ds, dt, du, dv, dw, dx, gx, N, b4, dy, b5, dz, b6, gy int32
	var b7, b8, C, b9, gz, dA, dB, dC, dD, gA, gB, dE, dF, aU, ca, cb int32
	var O, cc, dG, cd, dH, ce, gC, cf, cg, D, ch, gD, dI, dJ, dK, dL int32
	var gE, aV, dM, ci, aq, gF, gG, aW, aX, gH, cj, gI, gJ, dN, gK, dO int32
	var dP, dQ, ck, aY, gL, gM, aZ, gN, dR, gO, gP, P, gQ, dS, x, a0 int32
	var gR, gS, dT, dU, ar, dV, gT, dW, cl, gU, gV, cm, a1, a2, gW, gX int32
	var a3, gY, gZ, g0, u, y, cn, Q, g1, g2, g3, g4, g5, g6, as, g7 int32
	var g8, g9, ha, hb, dX, dY, R, a4, dZ, hc, hd, he, hf, hg, hh, hi int32
	var aj, hj, hk, d0, hl, a5, co, ak, hm, hn, ho, a6, a7, hp, d1, d2 int32
	var d3, hq, hr, a8, hs, ht, h, hu, hv, hw, a9, j, hx, d4, d5, hy int32
	var d6, d7, cp, hz, hA, d8, hB, cq, hC, cr, hD, d9, hE, hF, at, hG int32
	var ea, hH, hI, hJ, cs, hK, ct, hL, hM, hN, eb, S, hO, cu, cv, T int32
	var hP, hQ, ec, ba, ed, ee, ef, eg, hR, eh, hS, ei, ej, ek, el, em int32
	var en, hT, hU, eo, bb, bc, cw, hV, bd, U, ep, hW, hX, be, hY, hZ int32
	var h0, h1, au, h2, av, aw, ax, ay, h3, h4, h5, h6, h7, h8, az, h9 int32
	var ia, ib, eq, ic, aA, id, er, ie, bf, ig, ih, ii, ij, ik, v, il int32
	var im, in, io, ip, iq, ir, is, es, et, d, E, eu, ev, ew, ex, it int32
	var iu, iv, iw, ix, iy, iz, F, iA, iB, ey, ez, al, cx, t, iC, iD int32
	var iE, eA, eB, iF, eC, eD, eE, eF, cy, eG, eH, eI, eJ, eK, eL, iG int32
	var eM, eN, eO, iH, bg, k, bh, G, cz, iI, eP, iJ, iK, bi, iL, eQ int32
	var iM, iN, bj, bk, iO, iP, eR, iQ, bl, iR, eS, eT, eU, iS, iT, bm int32
	var bn, bo, iU, iV, iW, bp, iX, eV, eW, eX, iY, iZ, bq, br, aB, i0 int32
	var i1, i2, aC, i3, eY, i4, i5, bs, aD, i6, i7, i8, aE, i9, eZ, ja int32
	var jb, bt, bu, bv, jc, jd, je, bw, jf, e0, e1, jg, jh, cA, cB, cC int32
	var ji, jj, jk, e2, l, jl, V, W, X, Y, Z, aa, ab, jm, jn, jo int32
	var jp, jq, jr, w, js, jt, ju, e3, jv, aF, jw, e4, jx, jy, jz, bx int32
	var jA, jB, jC, g, cD, cE, cF, by, e5, e6, cG, cH, cI, e7, ac, cJ int32
	var e8, cK, e9, cL, jD, cM, cN, H, cO, jE, fa, fb, fc, fd, fe, ff int32
	var jF, ad, cP, fg, cQ, fh, cR, jG, cS, cT, I, cU, jH, fi, fj, fk int32
	var fl, jI, jJ, fm, fn, bz, cV, cW, ae, cX, fo, cY, fp, cZ, jK, c0 int32
	var c1, J, c2, jL, fq, fr, fs, ft, jM, bA, fu, bB, jN, jO, jP, bC int32
	var jQ, jR, bD, jS, jT, jU, fv, jV, aG, bE, jW, jX, bF, jY, jZ, j0 int32
	var bG, j1, fw, bH, j2, fx, j3, j4, j5, fy, aH, j6, fz, aI, j7, j8 int32
	var j9, c3, c4, ka, fA, z, A, kb, n, o, p, q, r, kc, kd, ke int32
	var kf, kg, kh, am, ki, kj, kk int32
	var fB, fC, fD, fE, fF, fG, kl, km, kn, fH, bI, c5, fI, fJ, ko, fK int64
	var fL, c6, fM, fN, aJ, bJ, aK, fO, af, c7, an, bK, kp, fP, c8, fQ int64
	var kq, c9, ag, ah int64
	s = 0
	fR = m.G1
	if fR == 2 {
		goto u
	}
	c = l0
	aL = l1
	ao = l2
	da = s
	db = s
	dc = s
v:
	f2 = m.G1
	if f2 == 2 {
		goto w
	}
	i = s
x:
	f9 = m.G1
	if f9 == 0 {
		goto y
	}
	aM = da
	e = dc
z:
	gc = m.G1
	if gc == 0 {
		goto A
	}
	aN = aM
	ap = db
B:
	gd = m.G1
	if gd == 0 {
		goto C
	}
	aO = aN
D:
	ge = m.G1
	df = 0
	if base.B2i32(ge == df)|base.B2i32(i == df) != 0 {
		goto E
	}
	bL = ap
F:
	gh = m.G1
	if bL != 0 {
		goto G
	}
	dg = 1
H:
	if dg == 0 {
		z = aO
		A = e
		goto c
	}
	dh = aO
	bM = bL
I:
	gi = m.G1
	if gi == 0 {
		goto J
	}
	aP = dh
K:
	gk = m.G1
	if gk == 0 {
		goto L
	}
	bN = aP
M:
	gm = m.G1
	if gm == 0 {
		goto N
	}
	aS = bN
	K = bM
O:
	gt = m.G1
	if gt == 0 {
		goto P
	}
	ci = aL
	aq = aS
Q:
	gF = m.G1
	if gF == 0 {
		goto R
	}
	aW = ci
	aX = ao
S:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	dN = aW
U:
	gK = m.G1
	if gK == 0 {
		goto V
	}
	dP = aq
W:
	dQ = dN
	ck = aX
	aY = dP
X:
	gL = m.G1
	if gL == 0 {
		goto Y
	}
	aZ = dQ
Z:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(i == 2) != 0 {
		goto aa
	}
	P = aY
ab:
	gQ = m.G1
	if gQ == 0 {
		goto ac
	}
	x = aZ
	a0 = ck
ad:
	gR = m.G1
	if gR == 0 {
		goto ae
	}
	cl = a0
af:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(i == 3) != 0 {
		goto ag
	}
ah:
	cm = x
	a1 = cl
	a2 = K
h:
	gW = m.G1
	if gW == 0 {
		goto ai
	}
	a3 = cm
aj:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(i == 4) != 0 {
		goto ak
	}
al:
	g0 = m.G1
	if g0 == 0 {
		aH = P
		goto i
	}
	u = a3
	y = a1
	cn = P
	Q = a2
am:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto an
	}
	aA = cn
ao:
	id = m.G1
	if aA != 0 {
		goto ap
	}
	er = 1
aq:
	if er == 0 {
		z = aA
		A = e
		goto c
	}
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(i == 6) != 0 {
		goto ar
	}
	aF = aA
as:
	jw = m.G1
	if aF != 0 {
		goto at
	}
	e4 = 1
au:
	if e4 == 0 {
		z = aF
		A = e
		goto c
	}
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(i == 7) != 0 {
		goto av
	}
	bx = aF
aw:
	jA = m.G1
	if jA == 0 {
		goto ax
	}
	bB = bx
ay:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(i == 8) != 0 {
		goto az
	}
	bC = bB
aA:
	jQ = m.G1
	if jQ == 0 {
		goto aB
	}
	bD = bC
aC:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 9) != 0 {
		goto aD
	}
aE:
	jU = m.G1
	if jU == 0 {
		goto aF
	}
	aG = bD
	bE = Q
aG:
	jW = m.G1
	if jW == 0 {
		goto aH
	}
	bF = aG
aI:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(i == 10) != 0 {
		goto aJ
	}
	bG = bF
aK:
	j1 = m.G1
	if bG != 0 {
		goto aL
	}
	fw = 1
aM:
	if fw == 0 {
		z = bG
		A = e
		goto c
	}
	bH = bG
aN:
	j2 = m.G1
	if y != 0 {
		goto aO
	}
	fx = 1
aP:
	if fx == 0 {
		aI = bH
		goto g
	}
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(i == 11) != 0 {
		goto aQ
	}
	fy = bH
aR:
	aH = fy
i:
	j6 = m.G1
	if aH != 0 {
		goto aS
	}
	fz = 1
aT:
	if fz == 0 {
		z = aH
		A = e
		goto c
	}
	aI = aH
g:
	j7 = m.G1
	if j7 == 0 {
		goto aU
	}
aV:
	c3 = aI
	c4 = e
j:
	ka = m.G1
	if ka != 0 {
		goto aW
	}
	fA = 0
aX:
	z = fA
	A = c4
c:
	kb = m.G1
	if kb == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c = fW
	aL = f1
	ao = fX
	da = fY
	db = fZ
	dc = f0
	goto v
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = r
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = e
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 24
	m.StepsLeft = b
	return 0
w:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	i = f8
	goto x
y:
	ga = m.G0
	dd = ga - 16
	m.G0 = dd
	gb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = gb
	e = dd
	goto z
A:
	if aM != 0 {
		z = aM
		A = e
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = base.B2i32(de == 0)
	ap = de
	goto B
C:
	if aN != 0 {
		dh = aN
		bM = ap
		goto I
	}
	aO = 10
	goto D
E:
	m.StepsLeft = b - 1
	gf = m.T0[ap].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = aL
		o = ao
		p = aO
		q = ap
		r = 0
		goto a
	}
	bL = gf
	goto F
G:
	dg = gh
	goto H
J:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	aP = base.B2i32(uint32(gj) < 3)
	goto K
L:
	if aP != 0 {
		c3 = aP
		c4 = e
		goto j
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bN = base.B2i32(gl == 0)
	goto M
N:
	if bN != 0 {
		dl = bM
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if bO < 0 {
		goto aZ
	}
	aR = bO
a0:
	di = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if di == 0 {
		goto a1
	}
	dj = di
	fE = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = fE + 100
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+40))
	if dk != 0 {
		dj = dk
		fE = fF
		goto a2
	}
	fG = fF
a3:
	if aR == 0 {
		goto l
	}
	kl = base.I64_div_s(fG, base.I64_extend_i32_s(aR))
	if 24 < base.I32_wrap_i64(kl) {
		dl = aR
		goto k
	}
l:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bP == 0 {
		aI = bP
		goto g
	}
	bQ = bP
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	if bR != 0 {
		bQ = bR
		goto a4
	}
	aI = bR
	goto g
k:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aS = base.B2i32(gs == 0)
	K = dl
	goto O
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(aQ)+36))
	gr = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	fB = base.I64_div_s(0-base.I64_extend_i32_s(bO)<<10, base.I64_extend_i32_s(gq+gr))
	fC = 1000000000
	if fB < fC {
		goto a5
	}
	fD = fC
a6:
	aR = base.I32_wrap_i64(fD)
	goto a0
a5:
	fD = fB
	goto a6
a1:
	fG = 0
	goto a3
P:
	if aS != 0 {
		u = aL
		y = ao
		cn = aS
		Q = K
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(c)+228))
	gu = m.G0
	f = gu - 176
	m.G0 = f
	bS = *(*int32)(unsafe.Add(a, uint32(dm)))
	if bS != 0 {
		goto a7
	}
	dE = 0
	base.MemoryFill(m, f, dE, int32(128))
	dF = dE
a8:
	aU = dF
	ca = 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f+ca<<2)))
	if cb == 0 {
		aV = aU
		goto m
	}
	if aU == 0 {
		goto ba
	}
	cc = aU
	cd = f + 128
	ce = cb
	O = cc
	dG = cd
	dH = ce
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)+24))
	cg = dG
	ch = dH
	cf = cg
	D = ch
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(gC) < uint32(gD) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = D
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dJ != 0 {
		cg = D
		ch = dJ
		cf = cg
		D = ch
		goto bc
	}
	dK = O
	dL = D
be:
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = dK
	gE = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aV = gE
m:
	dM = ca + 1
	if dM != 32 {
		aU = aV
		ca = dM
		goto a9
	}
	m.G0 = f + 176
	ci = dm
	aq = aV
	goto Q
a7:
	bT = bS
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = bU
	if bU != 0 {
		bT = bU
		goto bf
	}
	base.MemoryFill(m, f, int32(0), int32(128))
	aT = bS
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = do
	bV = aT
	bW = do
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = f + bW<<2
	dp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dp == 0 {
		goto bi
	}
	bY = dp
	bZ = f + 128
	b0 = bV
	L = bY
	dq = bZ
	dr = b0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(L)+24))
	b2 = dq
	b3 = dr
	b1 = b2
	B = b3
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(gv) < uint32(gw) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = B
	dt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if dt != 0 {
		b2 = B
		b3 = dt
		b1 = b2
		B = b3
		goto bk
	}
	du = L
	dv = B
bm:
	*(*int32)(unsafe.Add(a, uint32(dv)+16)) = du
	dw = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	dx = bW + 1
	if dx != 31 {
		bV = dw
		bW = dx
		goto bh
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)+124))
	b4 = gx
	b5 = f + 128
	b6 = dw
	N = b4
	dy = b5
	dz = b6
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(N)+24))
	b8 = dy
	b9 = dz
	b7 = b8
	C = b9
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if uint32(gy) < uint32(gz) {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = C
	dB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if dB != 0 {
		b8 = C
		b9 = dB
		b7 = b8
		C = b9
		goto bo
	}
	dC = N
	dD = C
bq:
	*(*int32)(unsafe.Add(a, uint32(dD)+16)) = dC
	gA = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = gA
br:
	if dn != 0 {
		aT = dn
		goto bg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	dF = gB
	goto a8
bi:
	*(*int32)(unsafe.Add(a, uint32(bX))) = bV
	goto br
bl:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = L
	ds = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ds != 0 {
		bY = ds
		bZ = L
		b0 = B
		L = bY
		dq = bZ
		dr = b0
		goto bj
	}
	du = B
	dv = L
	goto bm
bp:
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = N
	dA = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dA != 0 {
		b4 = dA
		b5 = N
		b6 = C
		N = b4
		dy = b5
		dz = b6
		goto bn
	}
	dC = C
	dD = N
	goto bq
ba:
	aV = cb
	goto m
bd:
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = O
	dI = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if dI != 0 {
		cc = dI
		cd = O
		ce = D
		O = cc
		dG = cd
		dH = ce
		goto bb
	}
	dK = D
	dL = O
	goto be
R:
	if aq != 0 {
		dQ = ci
		ck = ao
		aY = aq
		goto X
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aW = e + 12
	aX = gG
	goto S
T:
	cj = 1
	m.StepsLeft = b - 1
	gI = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cj, aW, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == cj {
		n = aW
		o = aX
		p = aq
		q = K
		r = cj
		goto a
	}
	dN = gI
	goto U
V:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = 0
	dP = dO
	goto W
Y:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = gM
	goto Z
aa:
	dR = 1
	m.StepsLeft = b - 1
	gO = Fn1684(m, c, aY, aZ, dR)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == dR {
		n = aZ
		o = ck
		p = aY
		q = K
		r = 2
		goto a
	}
	P = gO
	goto ab
ac:
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = dS
	a0 = base.B2i32(dS == 0)
	goto ad
ae:
	if a0 != 0 {
		cm = x
		a1 = a0
		a2 = K
		goto h
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	dT = 0
	dU = base.B2i32(gS&32 == dT)
	if dU != dT {
		cl = dU
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dV
	gT = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	dW = gT - 1
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = dW
	cm = dW
	a1 = ar
	a2 = dV
	goto h
ag:
	m.StepsLeft = b - 1
	Fn1638(m, x)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		n = x
		o = cl
		p = P
		q = K
		r = 3
		goto a
	}
	goto ah
ai:
	if P != 0 {
		aH = P
		goto i
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+228))
	a3 = gX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1685(m, a3)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		n = a3
		o = a1
		p = P
		q = a2
		r = 4
		goto a
	}
	goto al
an:
	g2 = m.G1
	if g2 == 2 {
		goto bs
	}
	dX = 0
	dY = s
	R = c
	a4 = s
	dZ = s
bt:
	hc = m.G1
	if hc == 2 {
		goto bu
	}
	aj = s
bv:
	hj = m.G1
	if hj == 0 {
		goto bw
	}
	a5 = dX
	co = dY
	ak = dZ
bx:
	hm = m.G1
	if hm == 0 {
		goto by
	}
	a6 = a5
	a7 = co
bz:
	hp = m.G1
	d1 = 0
	if base.B2i32(hp == d1)|base.B2i32(aj == d1) != 0 {
		goto bA
	}
	a8 = a6
bB:
	hs = m.G1
	if hs == 0 {
		goto bC
	}
	h = a7
bD:
	hu = m.G1
	if hu == 0 {
		goto bE
	}
	a9 = a8
	j = a4
bF:
	hx = m.G1
	if hx == 0 {
		goto bG
	}
	cp = a9
bH:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(aj == 1) != 0 {
		goto bI
	}
	cq = cp
bJ:
	hC = m.G1
	if hC == 0 {
		S = cq
		goto n
	}
	cr = cq
o:
	hD = m.G1
	if hD == 0 {
		goto bK
	}
	at = cr
bL:
	hG = m.G1
	if at != 0 {
		goto bM
	}
	ea = 1
bN:
	if ea != 0 {
		goto bO
	}
	ct = at
bP:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(aj == 3) != 0 {
		goto bQ
	}
	eb = ct
bR:
	S = eb
n:
	hO = m.G1
	if hO == 0 {
		goto bS
	}
	cv = S
	T = h
p:
	hP = m.G1
	if hP == 0 {
		goto bT
	}
	ej = cv
	ek = j
bU:
	el = ej
	em = T
	en = ek
bV:
	hT = m.G1
	if hT == 0 {
		goto bW
	}
	eo = el
bX:
	bb = eo
	bc = em
	cw = en
q:
	hV = m.G1
	if hV|bc == 0 {
		au = bb
		goto f
	}
	bd = bb
	U = bc
	ep = cw
bY:
	hW = m.G1
	if hW == 0 {
		goto bZ
	}
b0:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(aj == 4) != 0 {
		goto b1
	}
b2:
	au = bd
f:
	h2 = m.G1
	if h2 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ic = m.G1
	if ic == 1 {
		n = u
		o = y
		p = cn
		q = Q
		r = 5
		goto a
	}
	aA = eq
	goto ao
bs:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 20
	g6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(as)))
	g8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dX = hb
	dY = g8
	R = g7
	a4 = g9
	dZ = ha
	goto bt
e:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ay
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(az))) = R
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = ak
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 20
	eq = 0
	goto r
bu:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aj = hi
	goto bv
bw:
	hk = m.G0
	d0 = hk - 16
	m.G0 = d0
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+19)))
	a5 = 0
	co = hl
	ak = d0
	goto bx
by:
	if co != 0 {
		au = a5
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if hn == 0 {
		au = a5
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(R)+220))
	a6 = ak + 12
	a7 = ho
	goto bz
bA:
	d2 = 1
	d3 = 0
	m.StepsLeft = b - 1
	hq = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, d2, a6, d3)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == d2 {
		av = a6
		aw = a7
		ax = a4
		ay = d3
		goto e
	}
	a8 = hq
	goto bB
bC:
	ht = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h = ht
	goto bD
bE:
	if a8 != 0 {
		bb = a8
		bc = h
		cw = a4
		goto q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	a9 = base.B2i32(hw&4 == 0)
	j = hv
	goto bF
bG:
	if a9 != 0 {
		cr = a9
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	hy = base.B2i32(uint32(d4) < uint32(d5))
	if uint32(d4) < uint32(d5) {
		cr = hy
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	d7 = base.B2i32(d6 == 0)
	if d6 == 0 {
		cv = d7
		T = h
		goto p
	}
	cp = d7
	goto bH
bI:
	m.StepsLeft = b - 1
	hA = Fn1672(m, h)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	hB = m.G1
	if hB == d8 {
		av = cp
		aw = h
		ax = j
		ay = d8
		goto e
	}
	cq = hA
	goto bJ
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if d9 != 0 {
		bd = d9
		U = h
		ep = j
		goto bY
	}
	hE = *(*int32)(unsafe.Add(a, uint32(j)+156))
	hF = *(*int32)(unsafe.Add(a, uint32(j)+168))
	at = base.B2i32(uint32(hE) <= uint32(hF))
	goto bL
bM:
	ea = hG
	goto bN
bO:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(aj == 2) != 0 {
		goto b4
	}
	cs = at
b5:
	hK = m.G1
	if hK == 0 {
		S = cs
		goto n
	}
	ct = cs
	goto bP
b4:
	m.StepsLeft = b - 1
	hI = Fn1673(m, h)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		av = at
		aw = h
		ax = j
		ay = 2
		goto e
	}
	cs = hI
	goto b5
bQ:
	m.StepsLeft = b - 1
	hM = Fn1674(m, h)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		av = ct
		aw = h
		ax = j
		ay = 3
		goto e
	}
	eb = hM
	goto bR
bS:
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if S != 0 {
		bb = S
		bc = cu
		cw = j
		goto q
	}
	if cu != 0 {
		cv = S
		T = cu
		goto p
	}
	el = S
	em = 0
	en = j
	goto bV
bT:
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	ba = 16711935
	ed = 8
	ee = 24
	ef = base.I32_rotr(ec&ba, ed) | base.I32_rotr(ec, ee)&ba + 1
	eg = base.I32_rotr(ef&ba, ed)
	hR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eh = eg | base.I32_rotr(ef, ee)&ba
	*(*int32)(unsafe.Add(a, uint32(hR)+24)) = eh
	hS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(hS)+92)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(ei)+96)) = -1734529536
	ej = ei
	ek = eg
	goto bU
bW:
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+19)) = uint8(hU)
	eo = 0
	goto bX
bZ:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	if hX&32 == 0 {
		goto b0
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(be)+144))
	*(*int32)(unsafe.Add(a, uint32(be)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(be)+128))
	*(*int32)(unsafe.Add(a, uint32(be)+128)) = hZ - 1
	au = bd
	goto f
b1:
	m.StepsLeft = b - 1
	Fn1638(m, U)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		av = bd
		aw = U
		ax = ep
		ay = 4
		goto e
	}
	goto b2
b3:
	m.G0 = ak + 16
	eq = au
	goto r
ap:
	er = id
	goto aq
ar:
	bf = 0
	ig = m.G1
	if ig == 2 {
		goto b6
	}
	es = bf
	et = bf
	d = c
	E = u
	eu = bf
	ev = bf
	ew = s
	ex = s
	fH = 0
	bI = 0
b7:
	it = m.G1
	if it == 2 {
		goto b8
	}
	F = s
b9:
	iA = m.G1
	if iA == 0 {
		goto ca
	}
	al = es
	cx = et
	t = ev
cb:
	iC = m.G1
	if iC == 0 {
		goto cc
	}
	bg = al
	k = cx
	bh = eu
	G = ew
	cz = ex
	aJ = fH
	bJ = bI
cd:
	iI = m.G1
	eP = 0
	if base.B2i32(iI == eP)|base.B2i32(F == eP) != 0 {
		goto ce
	}
	bi = bg
cf:
	iL = m.G1
	if iL == 0 {
		goto cg
	}
	bj = bi
	bk = bh
	aK = aJ
ch:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(F == 1) != 0 {
		goto ci
	}
	bl = bj
cj:
	iR = m.G1
	if iR == 0 {
		goto ck
	}
	bm = bl
	bn = E
	bo = bk
	af = aK
	c7 = bJ
cl:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(F == 2) != 0 {
		goto cm
	}
	bp = bm
cn:
	iX = m.G1
	if iX == 0 {
		goto co
	}
	bq = bp
	br = bn
	aB = bo
	an = c7
cp:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(F == 3) != 0 {
		goto cq
	}
	aC = bq
cr:
	i3 = m.G1
	if i3 == 0 {
		goto cs
	}
	bs = br
	aD = G
	bK = af
ct:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(F == 4) != 0 {
		goto cu
	}
	aE = aC
cv:
	i9 = m.G1
	if i9 == 0 {
		goto cw
	}
	bt = k
	bu = bs
	bv = aB
	c8 = bK
cx:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(F == 5) != 0 {
		goto cy
	}
	bw = aE
cz:
	jf = m.G1
	if jf == 0 {
		goto cA
	}
	cA = bw
	cB = bt
	cC = d
	c9 = c8
cB:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(F == 6) != 0 {
		goto cC
	}
	e2 = cA
cD:
	l = e2
b:
	jl = m.G1
	if jl == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jv = m.G1
	if jv == 1 {
		n = u
		o = y
		p = aA
		q = Q
		r = 6
		goto a
	}
	aF = e3
	goto as
b6:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 48
	ik = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(v)))
	km = *(*int64)(unsafe.Add(a, uint32(v)+12))
	im = *(*int32)(unsafe.Add(a, uint32(v)+20))
	in = *(*int32)(unsafe.Add(a, uint32(v)+24))
	io = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ip = *(*int32)(unsafe.Add(a, uint32(v)+32))
	kn = *(*int64)(unsafe.Add(a, uint32(v)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(v)+44))
	ir = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = *(*int32)(unsafe.Add(a, uint32(v)+8))
	es = is
	et = im
	d = il
	E = ir
	eu = in
	ev = io
	ew = ip
	ex = iq
	fH = km
	bI = kn
	goto b7
d:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = ab
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = cz
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 48
	e3 = 0
	goto s
b8:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	F = iz
	goto b9
ca:
	iB = m.G0
	ey = iB - 16
	m.G0 = ey
	ez = 0
	al = ez
	cx = base.B2i32(E == ez)
	t = ey
	goto cb
cc:
	if cx != 0 {
		l = al
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if iD == 0 {
		l = al
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if iE == 4 {
		l = al
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 0 {
		l = al
		goto b
	}
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(iF)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eC == 0 {
		goto cF
	}
	eE = 0
	eF = eC
	cy = eE
	eG = eE
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = cy + 1
	eI = eG + base.I32_extend8_s(eF)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(E+1+cy))))
	if eJ != 0 {
		eF = eJ
		cy = eH
		eG = eI
		goto cG
	}
	eK = eH
	eL = eI
cH:
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iG != 0 {
		goto cI
	}
	fM = c5
	fN = bI
cJ:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+164))
	eN = 16711935
	eO = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.I32_rotr(eM&eN, eO) | base.I32_rotr(eM, int32(24))&eN
	iH = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bg = iH
	k = eK
	bh = t + eO
	G = eL
	cz = eA
	aJ = fM
	bJ = fN
	goto cd
cF:
	eD = 0
	eK = eD
	eL = eD
	goto cH
cI:
	if c5 == 0 {
		goto cK
	}
	fI = 1
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+156)))
	ko = base.I64_div_s(c5-fI, fJ)
	fK = ko + fI
	fL = fK
	c6 = fJ * fK
cL:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = c6
	fM = c6
	fN = fL
	goto cJ
cK:
	fL = bI
	c6 = 0
	goto cL
ce:
	m.StepsLeft = b - 1
	iJ = m.T0[bg].(func(*base.Module, int32, int32, int32, int64) int32)(m, cz, bh, 4, aJ)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		V = bg
		W = k
		X = d
		Y = E
		Z = bh
		aa = G
		ag = aJ
		ah = bJ
		ab = 0
		goto d
	}
	bi = iJ
	goto cf
cg:
	if bi != 0 {
		l = bi
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	iM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	bj = eQ
	bk = iN
	aK = aJ + 4
	goto ch
ci:
	m.StepsLeft = b - 1
	iP = m.T0[bk].(func(*base.Module, int32, int32, int32, int64) int32)(m, bj, E, k, aK)
	a = m.M
	b = m.StepsLeft
	eR = 1
	iQ = m.G1
	if iQ == eR {
		V = bj
		W = k
		X = d
		Y = E
		Z = bk
		aa = G
		ag = aK
		ah = bJ
		ab = eR
		goto d
	}
	bl = iP
	goto cj
ck:
	if bl != 0 {
		l = bl
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eT = 16711935
	eU = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.I32_rotr(k, int32(24))&eT | base.I32_rotr(k&eT, eU)
	fO = base.I64_extend_i32_u(k)
	iS = *(*int32)(unsafe.Add(a, uint32(eS)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	bm = eS
	bn = t + eU
	bo = iT
	af = fO + aK
	c7 = fO
	goto cl
cm:
	m.StepsLeft = b - 1
	iV = m.T0[bo].(func(*base.Module, int32, int32, int32, int64) int32)(m, bm, bn, 4, af)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		V = bm
		W = k
		X = d
		Y = bn
		Z = bo
		aa = G
		ag = af
		ah = c7
		ab = 2
		goto d
	}
	bp = iV
	goto cn
co:
	if bp != 0 {
		l = bp
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eW = 16711935
	eX = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.I32_rotr(G, int32(24))&eW | base.I32_rotr(G&eW, eX)
	iY = *(*int32)(unsafe.Add(a, uint32(eV)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	bq = eV
	br = t + eX
	aB = iZ
	an = af + 4
	goto cp
cq:
	m.StepsLeft = b - 1
	i1 = m.T0[aB].(func(*base.Module, int32, int32, int32, int64) int32)(m, bq, br, 4, an)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		V = bq
		W = k
		X = d
		Y = br
		Z = aB
		aa = G
		ag = af
		ah = an
		ab = 3
		goto d
	}
	aC = i1
	goto cr
cs:
	if aC != 0 {
		l = aC
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i4 = *(*int32)(unsafe.Add(a, uint32(eY)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	bs = i5
	aD = eY
	bK = af + 8
	goto ct
cu:
	m.StepsLeft = b - 1
	i7 = m.T0[bs].(func(*base.Module, int32, int32, int32, int64) int32)(m, aD, 17924768, 8, bK)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		V = aC
		W = k
		X = d
		Y = bs
		Z = aB
		aa = aD
		ag = bK
		ah = an
		ab = 4
		goto d
	}
	aE = i7
	goto cv
cw:
	if aE != 0 {
		l = aE
		goto b
	}
	kp = *(*int64)(unsafe.Add(a, uint32(d)+80))
	fP = kp + base.I64_extend_i32_u(k+20)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = fP
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ja = *(*int32)(unsafe.Add(a, uint32(eZ)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+24))
	bt = eZ
	bu = t + 8
	bv = jb
	c8 = fP
	goto cx
cy:
	m.StepsLeft = b - 1
	jd = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, bt, bu)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		V = aE
		W = bt
		X = d
		Y = bu
		Z = bv
		aa = aD
		ag = c8
		ah = an
		ab = 5
		goto d
	}
	bw = jd
	goto cz
cA:
	if bw != 0 {
		l = bw
		goto b
	}
	e0 = 0
	fQ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	kq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if kq <= fQ {
		l = e0
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jg = *(*int32)(unsafe.Add(a, uint32(e1)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+16))
	cA = e0
	cB = e1
	cC = jh
	c9 = fQ
	goto cB
cC:
	m.StepsLeft = b - 1
	jj = m.T0[cC].(func(*base.Module, int32, int64) int32)(m, cB, c9)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		V = cA
		W = cB
		X = cC
		Y = bu
		Z = bv
		aa = aD
		ag = c9
		ah = an
		ab = 6
		goto d
	}
	e2 = jj
	goto cD
cE:
	m.G0 = t + 16
	e3 = l
	goto s
at:
	e4 = jw
	goto au
av:
	m.StepsLeft = b - 1
	jy = Fn1686(m, c, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		n = u
		o = y
		p = aF
		q = Q
		r = 7
		goto a
	}
	bx = jy
	goto aw
ax:
	if bx != 0 {
		z = bx
		A = e
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jC = m.G0
	g = jC - 176
	m.G0 = g
	cD = *(*int32)(unsafe.Add(a, uint32(jB)))
	if cD != 0 {
		goto cM
	}
	fm = 0
	base.MemoryFill(m, g, fm, int32(128))
	fn = fm
cN:
	bz = fn
	cV = 1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g+cV<<2)))
	if cW == 0 {
		bA = bz
		goto t
	}
	if bz == 0 {
		goto cP
	}
	cX = bz
	cY = g + 128
	cZ = cW
	ae = cX
	fo = cY
	fp = cZ
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	c1 = fo
	c2 = fp
	c0 = c1
	J = c2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if uint32(jK) < uint32(jL) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = J
	fr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if fr != 0 {
		c1 = J
		c2 = fr
		c0 = c1
		J = c2
		goto cR
	}
	fs = ae
	ft = J
cT:
	*(*int32)(unsafe.Add(a, uint32(ft)+16)) = fs
	jM = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bA = jM
t:
	fu = cV + 1
	if fu != 32 {
		bz = bA
		cV = fu
		goto cO
	}
	m.G0 = g + 176
	bB = bA
	goto ay
cM:
	cE = cD
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+40))
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = cF
	if cF != 0 {
		cE = cF
		goto cU
	}
	base.MemoryFill(m, g, int32(0), int32(128))
	by = cD
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = e6
	cG = by
	cH = e6
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = g + cH<<2
	e7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if e7 == 0 {
		goto cX
	}
	cJ = e7
	cK = g + 128
	cL = cG
	ac = cJ
	e8 = cK
	e9 = cL
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	cN = e8
	cO = e9
	cM = cN
	H = cO
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if uint32(jD) < uint32(jE) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = H
	fb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if fb != 0 {
		cN = H
		cO = fb
		cM = cN
		H = cO
		goto cZ
	}
	fc = ac
	fd = H
c1:
	*(*int32)(unsafe.Add(a, uint32(fd)+16)) = fc
	fe = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	ff = cH + 1
	if ff != 31 {
		cG = fe
		cH = ff
		goto cW
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g)+124))
	cP = jF
	cQ = g + 128
	cR = fe
	ad = cP
	fg = cQ
	fh = cR
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	cT = fg
	cU = fh
	cS = cT
	I = cU
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(jG) < uint32(jH) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = I
	fj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if fj != 0 {
		cT = I
		cU = fj
		cS = cT
		I = cU
		goto c3
	}
	fk = ad
	fl = I
c5:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = fk
	jI = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = jI
c6:
	if e5 != 0 {
		by = e5
		goto cV
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(g)))
	fn = jJ
	goto cN
cX:
	*(*int32)(unsafe.Add(a, uint32(cI))) = cG
	goto c6
c0:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = ac
	fa = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if fa != 0 {
		cJ = fa
		cK = ac
		cL = H
		ac = cJ
		e8 = cK
		e9 = cL
		goto cY
	}
	fc = H
	fd = ac
	goto c1
c4:
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = ad
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fi != 0 {
		cP = fi
		cQ = ad
		cR = I
		ad = cP
		fg = cQ
		fh = cR
		goto c2
	}
	fk = I
	fl = ad
	goto c5
cP:
	bA = cW
	goto t
cS:
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = ae
	fq = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if fq != 0 {
		cX = fq
		cY = ae
		cZ = J
		ae = cX
		fo = cY
		fp = cZ
		goto cQ
	}
	fs = J
	ft = ae
	goto cT
az:
	m.StepsLeft = b - 1
	jO = Fn1687(m, c, bB)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		n = u
		o = y
		p = bB
		q = Q
		r = 8
		goto a
	}
	bC = jO
	goto aA
aB:
	if bC != 0 {
		z = bC
		A = e
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bD = jR
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1685(m, bD)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		n = u
		o = y
		p = bD
		q = Q
		r = 9
		goto a
	}
	goto aE
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = fv
	bE = base.B2i32(uint32(fv) <= uint32(jV))
	goto aG
aH:
	if bE != 0 {
		bH = aG
		goto aN
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bF = aG - base.B2i32(jX == aG)
	goto aI
aJ:
	m.StepsLeft = b - 1
	jZ = Fn1688(m, c, bF)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		n = u
		o = y
		p = bF
		q = bE
		r = 10
		goto a
	}
	bG = jZ
	goto aK
aL:
	fw = j1
	goto aM
aO:
	fx = j2
	goto aP
aQ:
	m.StepsLeft = b - 1
	j4 = Fn1676(m, c, u)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		n = u
		o = y
		p = bH
		q = bE
		r = 11
		goto a
	}
	fy = j4
	goto aR
aS:
	fz = j6
	goto aT
aU:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if j8 != 0 {
		c3 = aI
		c4 = e
		goto j
	}
	j9 = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j9)
	goto aV
aW:
	fA = c3
	goto aX
aY:
	m.G0 = A + 16
	m.StepsLeft = b
	return z
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fi, fj, fk, fl, fm, B, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var c, H, d, dg, co, ab, cp, f, dh, fw, fx, fy, fz, fA, fB, fC int32
	var g, fD, fE, di, fF, cq, aA, fG, dj, fH, dk, fI, aZ, cr, fJ, dl int32
	var dm, aB, a0, dn, fK, fL, fM, a1, fN, do, fO, fP, dp, a2, dq, dr int32
	var ds, dt, du, dv, dw, dx, fQ, fR, dy, fS, I, aC, cs, fT, a3, fU int32
	var fV, ct, fW, a4, cu, fX, fY, dz, fZ, dA, f0, cv, ac, f1, dB, ad int32
	var a5, f2, f3, a6, f4, f5, a7, f6, f7, f8, cw, f9, ga, dC, gb, gc int32
	var dD, dE, dF, dG, cx, gd, ge, a8, gf, gg, dH, dI, gh, cy, dJ, dK int32
	var aD, a9, aE, e, gi, aF, gj, dL, ba, cz, gk, dM, dN, U, dO, bb int32
	var gl, gm, gn, bc, J, gp, gq, bd, gr, gs, gt, cA, gu, gv, dP, gw int32
	var gx, dQ, dR, dS, dT, be, gy, gz, aG, gA, gB, gC, dU, cB, cC, cD int32
	var dV, gD, dW, bf, D, dX, dY, gE, dZ, E, ae, gF, bg, gG, gH, aH int32
	var gI, gJ, gK, bh, gL, d0, bi, bj, gM, d1, gN, gO, bk, bl, bm, cE int32
	var gP, gQ, gR, d2, af, ag, ah, ai, gS, bn, bo, bp, bq, gT, gU, d3 int32
	var d4, d5, cF, F, d6, br, gV, gW, d7, bs, K, gX, bt, gY, gZ, aI int32
	var g0, g1, g2, cG, g3, d8, cH, g4, g5, bu, g6, g7, g8, d9, cI, bv int32
	var g9, ha, bw, bx, hb, ea, hc, hd, he, by, bz, bA, hf, hg, hh, eb int32
	var cJ, bB, bC, aj, hi, hj, ec, hk, hl, aJ, ak, V, hm, hn, ho, bD int32
	var hp, ed, hq, ee, hr, hs, bE, bF, cK, ht, hu, hv, ef, L, N, O int32
	var P, hw, cL, al, cM, bG, hx, hy, hz, bH, aK, hA, hB, hC, cN, hD int32
	var bI, cO, bJ, hE, hF, hG, bK, bL, bM, cP, bN, hH, hI, hJ, eg, W int32
	var x, u, r, t, hK, hL, aL, hM, hN, hO, eh, hP, hQ, cQ, hR, hS int32
	var hT, hU, ei, hV, ej, hW, bO, cR, hX, hY, X, cS, ek, cT, cU, hZ int32
	var h0, bP, cV, bQ, el, em, en, eo, bR, ep, y, eq, er, h1, am, Y int32
	var h2, aM, h3, h4, h5, an, bS, aN, h6, es, h7, h8, h9, ia, bT, bU int32
	var bV, ib, ic, aO, cW, aP, id, cX, cY, ie, ig, ao, ap, aq, ar, as int32
	var ih, bW, cZ, bX, ii, ij, c0, et, eu, ev, ew, ex, c1, bY, bZ, b0 int32
	var aQ, ik, il, b1, im, in, ey, ez, aR, at, au, io, eA, b2, w, ip int32
	var eB, iq, ir, b3, is, eC, it, iu, b4, b5, iv, eD, iw, ix, eE, c2 int32
	var c3, iy, c4, eF, av, iz, eG, eH, b6, eI, eJ, c5, b7, c6, iA, iB int32
	var iC, eK, aw, Q, R, A, iD, aS, iE, eL, eM, b8, aT, aU, iF, iG int32
	var b9, iH, iI, iJ, aV, iK, eN, eO, eP, eQ, iL, eR, ca, cb, cc, Z int32
	var iM, iN, c7, cd, iO, eS, ce, G, iP, c8, iQ, iR, eT, iS, iT, iU int32
	var cf, cg, aW, ch, iV, eU, iW, iX, c9, iY, iZ, eV, eW, eX, eY, eZ int32
	var e0, i0, e1, i1, ci, da, i2, i3, db, cj, i4, i5, dc, i6, e2, i7 int32
	var i8, e3, dd, i9, ja, jb, de, jc, jd, ax, je, jf, jg, e4, e5, e6 int32
	var jh, h, i, j, k, l, n, o, p, ji, jj, jk, jl, jm, jn, C int32
	var jo, jp, jq int32
	var jr, z, e7, aX, ck, e8, e9, df, fa, s, fb, S, aa, v, fc, fd int64
	var fe, ff, fg, aY, fh, cl, cm, js, ay, cn, az, q int64
	_, _, _, _ = ga, gb, gv, gw
	T = 0
	fi = m.G1
	if fi == 2 {
		goto q
	}
	c = l0
	H = l1
	d = l2
	dg = T
	co = T
	ab = T
	cp = T
	f = T
	dh = T
	z = 0
r:
	fw = m.G1
	if fw == 2 {
		goto s
	}
	g = T
t:
	fD = m.G1
	if fD == 0 {
		goto u
	}
	cq = dg
	aA = dh
v:
	fG = m.G1
	if fG == 0 {
		goto w
	}
	aZ = cq
	cr = co
x:
	fJ = m.G1
	if fJ == 0 {
		goto y
	}
	dl = aZ
	dm = cr
z:
	aB = dl
	a0 = dm
	dn = cp
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto B
	}
	a1 = dn
C:
	fN = m.G1
	do = 0
	if base.B2i32(fN == do)|base.B2i32(g == do) != 0 {
		goto D
	}
E:
	fP = m.G1
	if fP == 0 {
		goto F
	}
	ds = aB
	dt = a0
	du = a1
G:
	dv = ds
	dw = dt
	dx = du
H:
	fQ = m.G1
	if fQ == 0 {
		goto I
	}
	I = dv
	aC = dw
	cs = dx
J:
	fT = m.G1
	if fT == 0 {
		goto K
	}
	a4 = I
	cu = cs
L:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	dA = a4
N:
	f0 = m.G1
	if f0 == 0 {
		goto O
	}
P:
	cv = dA
	ac = cu
i:
	f1 = m.G1
	if f1 == 0 {
		goto Q
	}
	ad = cv
	a5 = aC
R:
	f2 = m.G1
	if f2 == 0 {
		goto S
	}
	a6 = a5
T:
	f4 = m.G1
	if f4 == 0 {
		goto U
	}
	a7 = a6
V:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	cw = a7
X:
	f9 = m.G1
	if f9 == 0 {
		goto Y
	}
	dE = cw
	dF = ac
Z:
	dG = dE
	cx = dF
aa:
	gd = m.G1
	if gd == 0 {
		goto ab
	}
	a8 = dG
ac:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 3) != 0 {
		goto ad
	}
ae:
	dH = a8
	dI = cx
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	aD = ad
	a9 = dH
	aE = ab
	e = dI
ah:
	gi = m.G1
	if gi == 0 {
		goto ai
	}
	aF = a9
aj:
	gj = m.G1
	if gj == 0 {
		goto ak
	}
	ba = H
	cz = aD
al:
	gk = m.G1
	if ba != 0 {
		goto am
	}
	dM = 1
an:
	if dM != 0 {
		goto ao
	}
	cB = ba
	cC = cz
	cD = aF
	dV = aE
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	bf = cB
	D = cC
	dX = cD
	dY = dV
ar:
	gE = m.G1
	if gE == 0 {
		goto as
	}
	E = dX
	ae = dY
at:
	gF = m.G1
	if gF == 0 {
		goto au
	}
	bg = bf
	aX = z
av:
	gG = m.G1
	if gG == 0 {
		goto aw
	}
	aH = bg
ax:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 6) != 0 {
		goto ay
	}
	bh = ae
az:
	gL = m.G1
	if gL == 0 {
		goto aA
	}
	bk = aH
	bl = D
	bm = E
	cE = bh
aB:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
	d2 = cE
aD:
	af = bk
	ag = bl
	ah = bm
	ai = d2
f:
	gS = m.G1
	if gS == 0 {
		goto aE
	}
	bn = af
	bo = ag
	bp = ah
	bq = ai
	ck = aX
aF:
	gT = m.G1
	if gT == 0 {
		goto aG
	}
	d5 = bp
aH:
	cF = bn
	F = bo
	d6 = d5
	br = bq
	e8 = ck
aI:
	gV = m.G1
	if gV == 0 {
		goto aJ
	}
	bs = cF
	K = d6
	df = e8
aK:
	gX = m.G1
	if gX == 0 {
		goto aL
	}
	bt = bs
	s = df
aM:
	gY = m.G1
	if gY == 0 {
		goto aN
	}
	aI = bt
aO:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(g == 8) != 0 {
		goto aP
	}
	cG = br
aQ:
	g3 = m.G1
	if g3 == 0 {
		cI = aI
		bv = cG
		goto aR
	}
	d8 = aI
	cH = cG
aS:
	g4 = m.G1
	if g4 == 0 {
		goto aT
	}
	bu = d8
aU:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto aV
	}
	d9 = cH
aW:
	cI = bu
	bv = d9
aR:
	g9 = m.G1
	if g9 == 0 {
		goto aX
	}
	bw = cI
	bx = bv
aY:
	hb = m.G1
	if hb == 0 {
		goto aZ
	}
	by = bw
	bz = F
	bA = K
a0:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
	eb = bx
a2:
	cJ = by
	bB = bz
	bC = bA
	aj = eb
a3:
	hi = m.G1
	if hi == 0 {
		goto a4
	}
	aJ = cJ
	ak = bB
	V = bC
a5:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 11) != 0 {
		goto a6
	}
	bD = aj
a7:
	hp = m.G1
	if hp == 0 {
		goto a8
	}
	bE = aJ
	bF = ak
	cK = bD
a9:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(g == 12) != 0 {
		goto ba
	}
	ef = cK
bb:
	L = bE
	N = bF
	O = V
	P = ef
	S = s
b:
	hw = m.G1
	if hw == 0 {
		goto bc
	}
	cL = L
	al = N
	cM = O
	bG = P
	aa = S
j:
	hx = m.G1
	if hx == 0 {
		goto bd
	}
	bH = cL
	aK = cM
be:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 13) != 0 {
		goto bf
	}
	cN = bH
bg:
	hD = m.G1
	if hD == 0 {
		goto bh
	}
	bK = cN
	bL = al
	bM = aK
	cP = bG
	bN = e
bi:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 14) != 0 {
		goto bj
	}
	eg = cP
bk:
	W = bK
	x = bL
	u = bM
	r = eg
	t = bN
	v = aa
c:
	hK = m.G1
	if hK == 0 {
		goto bl
	}
	aL = W
bm:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(g == 15) != 0 {
		goto bn
	}
bo:
	hO = m.G1
	if hO == 0 {
		goto bp
	}
bq:
	hP = m.G1
	if hP == 0 {
		goto br
	}
	cQ = aL
bs:
	hR = m.G1
	if hR == 0 {
		goto bt
	}
	em = cQ
	en = x
	eo = u
	bR = f
	cm = v
bu:
	ep = em
	y = en
	eq = eo
	er = t
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto bw
	}
	an = ep
	bS = eq
	aN = er
bx:
	h6 = m.G1
	if h6 == 0 {
		goto by
	}
	bT = an
	bU = y
	bV = bS
bz:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 16) != 0 {
		goto bA
	}
bB:
	aO = bT
	cW = bU
	aP = bV
k:
	id = m.G1
	if id == 0 {
		goto bC
	}
	cY = cW
bD:
	ie = m.G1
	if ie == 0 {
		goto bE
	}
	ao = aO
	ap = cY
	aq = aP
	ar = aN
	as = bR
	ay = cm
d:
	ih = m.G1
	if ih == 0 {
		goto bF
	}
	ev = ao
	ew = ap
	ex = as
bG:
	c1 = ev
	bY = ew
	bZ = aq
	b0 = ar
	aQ = ex
	cn = ay
l:
	ik = m.G1
	if ik == 0 {
		goto bH
	}
	b1 = c1
bI:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(g == 17) != 0 {
		goto bJ
	}
bK:
	ey = b1
	ez = bY
	aR = bZ
	at = b0
	au = aQ
	az = cn
bL:
	io = m.G1
	if io == 0 {
		goto bM
	}
	b2 = ey
	w = ez
bN:
	ip = m.G1
	if ip == 0 {
		goto bO
	}
	b3 = b2
bP:
	is = m.G1
	if is == 0 {
		goto bQ
	}
	b4 = b3
	b5 = aR
bR:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 18) != 0 {
		goto bS
	}
	eE = b4
bT:
	c2 = eE
	c3 = b5
bU:
	iy = m.G1
	if iy == 0 {
		goto bV
	}
	eF = c2
	av = c3
bW:
	iz = m.G1
	if iz == 0 {
		goto bX
	}
	c5 = eF
	b7 = w
	c6 = r
bY:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(g == 19) != 0 {
		goto bZ
	}
	eK = c6
b0:
	aw = c5
	Q = b7
	R = av
	A = eK
e:
	iD = m.G1
	if iD != 0 {
		goto b1
	}
	aS = base.B2i32(d == 0)
b2:
	iE = m.G1
	if iE == 0 {
		goto b3
	}
	b8 = aS
	aT = Q
	aU = R
b4:
	iF = m.G1
	if iF == 0 {
		goto b5
	}
	b9 = b8
b6:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 20) != 0 {
		goto b7
	}
	aV = A
b8:
	iK = m.G1
	if iK == 0 {
		goto b9
	}
	eO = b9
ca:
	eP = eO
	eQ = aV
cb:
	iL = m.G1
	if iL != 0 {
		goto cc
	}
	eR = 0
cd:
	ca = eP
	cb = aT
	cc = aU
	Z = eR
h:
	iM = m.G1
	if iM == 0 {
		goto ce
	}
	c7 = ca
	cd = cb
cf:
	iO = m.G1
	if iO == 0 {
		goto cg
	}
	ce = c7
	G = cc
ch:
	iP = m.G1
	if iP == 0 {
		goto ci
	}
	cf = ce
	cg = d
	aW = cd
	ch = at
cj:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 21) != 0 {
		goto ck
	}
	c9 = cf
cl:
	iY = m.G1
	if iY == 0 {
		goto cm
	}
	eW = c9
cn:
	eX = eW
	eY = cg
	eZ = aW
	e0 = ch
co:
	i0 = m.G1
	if i0 == 0 {
		goto cp
	}
	ci = eX
	da = G
cq:
	i2 = m.G1
	if i2 == 0 {
		goto cr
	}
	db = eY
	cj = eZ
cs:
	i4 = m.G1
	if i4 == 0 {
		goto ct
	}
	dc = ci
cu:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 22) != 0 {
		goto cv
	}
	e3 = cj
cw:
	dd = e3
cx:
	i9 = m.G1
	if i9 == 0 {
		goto cy
	}
cz:
	de = dd
m:
	jc = m.G1
	if jc == 0 {
		goto cA
	}
cB:
	ax = de
g:
	je = m.G1
	if je != 0 {
		goto cC
	}
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(jf)
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(jg)
	if Z != 0 {
		goto cD
	}
	e4 = ax
cE:
	e5 = e4
cF:
	e6 = e5
cG:
	jh = m.G1
	if jh == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 44
	fm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+24))
	jr = *(*int64)(unsafe.Add(a, uint32(B)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = fn
	H = fv
	d = fo
	dg = fp
	co = fq
	ab = fr
	cp = fs
	f = ft
	dh = fu
	z = jr
	goto r
a:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = p
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(C)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = aA
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 44
	m.StepsLeft = b
	return 0
s:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	g = fC
	goto t
u:
	fE = m.G0
	di = fE - 16
	m.G0 = di
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	cq = base.B2i32(1 < uint32(fF))
	aA = di
	goto v
w:
	if cq == 0 {
		goto cI
	}
	dk = co
cJ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aZ = base.B2i32(fI <= 0)
	cr = dk
	goto x
cI:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	fH = base.B2i32(uint32(dj) < 2)
	if uint32(dj) < 2 {
		e6 = 0
		goto cG
	}
	dk = fH
	goto cJ
y:
	if aZ != 0 {
		dv = aZ
		dw = cr
		dx = cp
		goto H
	}
	dl = 16
	dm = 0
	goto z
B:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+aB)))
	a1 = fM
	goto C
D:
	m.StepsLeft = b - 1
	Fn1692(m, a1)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = H
		i = d
		j = aB
		k = a0
		l = ab
		n = a1
		o = f
		q = z
		p = 0
		goto a
	}
	goto E
F:
	dp = aB + 48
	a2 = a0 + 1
	dq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dr = base.B2i32(a2 < dq)
	if a2 < dq {
		aB = dp
		a0 = a2
		dn = dr
		goto A
	}
	ds = dp
	dt = a2
	du = dr
	goto G
I:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fS = *(*int32)(unsafe.Add(a, uint32(dy)))
	I = fS
	aC = dy
	cs = base.B2i32(fR == 0)
	goto J
K:
	if cs == 0 {
		goto cK
	}
	fV = base.B2i32(I == 0)
	if I == 0 {
		cv = fV
		ac = I
		goto i
	}
	ct = I
cL:
	fW = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	a4 = fW
	cu = ct
	goto L
cK:
	a3 = 17924776
	fU = base.B2i32(I == a3)
	if I == a3 {
		ct = a3
		goto cL
	}
	cv = fU
	ac = a3
	goto i
M:
	m.StepsLeft = b - 1
	fY = m.T0[a4].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	dz = 1
	fZ = m.G1
	if fZ == dz {
		h = H
		i = d
		j = a4
		k = aC
		l = ab
		n = cu
		o = f
		q = z
		p = dz
		goto a
	}
	dA = fY
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto P
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ad = dB
	a5 = base.B2i32(dB == 0)
	goto R
S:
	if a5 != 0 {
		dH = a5
		dI = ac
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = base.B2i32(f3 == 0)
	goto T
U:
	if a6 != 0 {
		dG = a6
		cx = ac
		goto aa
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = f5
	goto V
W:
	m.StepsLeft = b - 1
	f7 = m.T0[a7].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = H
		i = d
		j = ad
		k = a7
		l = ab
		n = ac
		o = f
		q = z
		p = 2
		goto a
	}
	cw = f7
	goto X
Y:
	ga = 18703064
	dC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = dC - cw
	gb = 18703100
	gc = *(*int32)(unsafe.Add(a, _consts[4]))
	dD = gc - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = dD
	dE = dD
	dF = dC
	goto Z
ab:
	ge = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = ge
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = H
		i = d
		j = ad
		k = a8
		l = ab
		n = cx
		o = f
		q = z
		p = 3
		goto a
	}
	goto ae
ag:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aD = dK
	a9 = base.B2i32(dK == cy)
	aE = cy
	e = dJ
	goto ah
ai:
	if a9 != 0 {
		W = H
		x = aD
		u = a9
		r = aE
		t = e
		v = z
		goto c
	}
	aF = base.B2i32(aD != 17924776)
	goto aj
ak:
	if aF != 0 {
		bf = H
		D = aD
		dX = aF
		dY = aE
		goto ar
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = base.B2i32(dL == 0)
	cz = dL
	goto al
am:
	dM = gk
	goto an
ao:
	dN = ba
	U = cz
	dO = aF
	bb = aE
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl == 0 {
		goto cN
	}
	bc = dN
	J = dO
cO:
	gp = m.G1
	if gp == 0 {
		goto cP
	}
	bd = bc
cQ:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 4) != 0 {
		goto cR
	}
	cA = bd
cS:
	gu = m.G1
	if gu == 0 {
		goto cT
	}
	dR = cA
	dS = bb
cU:
	dT = dR
	be = dS
cV:
	gy = m.G1
	if gy == 0 {
		goto cW
	}
	aG = dT
cX:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 5) != 0 {
		goto cY
	}
cZ:
	gC = m.G1
	if gC == 0 {
		goto c0
	}
	dU = U
c1:
	cB = aG
	cC = dU
	cD = J
	dV = be
	goto ap
cN:
	gm = *(*int32)(unsafe.Add(a, uint32(U)))
	gn = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = base.B2i32(gn == 0)
	J = gm
	goto cO
cP:
	if bc != 0 {
		dT = bc
		be = bb
		goto cV
	}
	gq = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = gq
	goto cQ
cR:
	m.StepsLeft = b - 1
	gs = m.T0[bd].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		h = bd
		i = d
		j = U
		k = J
		l = bb
		n = e
		o = f
		q = z
		p = 4
		goto a
	}
	cA = gs
	goto cS
cT:
	gv = 18703064
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = dP - cA
	gw = 18703100
	gx = *(*int32)(unsafe.Add(a, _consts[4]))
	dQ = gx - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = dQ
	dR = dQ
	dS = dP
	goto cU
cW:
	gz = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = gz
	goto cX
cY:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = aG
		i = d
		j = U
		k = J
		l = be
		n = e
		o = f
		q = z
		p = 5
		goto a
	}
	goto cZ
c0:
	if J != 0 {
		dN = aG
		U = J
		dO = J
		bb = be
		goto cM
	}
	dU = J
	goto c1
aq:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	W = cB
	x = cC
	u = cD
	r = dW
	t = e
	v = z
	goto c
as:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	E = dZ
	ae = dZ - 1
	goto at
au:
	switch ae {
	case 0:
		cF = bf
		F = D
		d6 = E
		br = ae
		e8 = z
		goto aI
	default:
		bn = bf
		bo = D
		bp = E
		bq = ae
		ck = z
		goto aF
	case 2:
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	bg = base.B2i32(e7 != 0)
	aX = e7
	goto av
aw:
	if bg != 0 {
		gH = *(*int32)(unsafe.Add(a, uint32(D)+16))
		aH = gH
		goto ax
	}
	af = bg
	ag = D
	ah = E
	ai = 0
	goto f
ay:
	m.StepsLeft = b - 1
	gJ = m.T0[aH].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = aH
		i = d
		j = D
		k = E
		l = ae
		n = e
		o = f
		q = aX
		p = 6
		goto a
	}
	bh = gJ
	goto az
aA:
	if bh != 0 {
		af = aH
		ag = D
		ah = E
		ai = bh
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d0 == 0 {
		goto c2
	}
	bi = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	gM = base.B2i32(bj == bi)
	if bj == bi {
		af = gM
		ag = bj
		ah = E
		ai = bi
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gN = *(*int32)(unsafe.Add(a, uint32(d1)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	bk = gO
	bl = bj
	bm = d1
	cE = bi
	goto aB
c2:
	af = d0
	ag = D
	ah = E
	ai = 0
	goto f
aC:
	m.StepsLeft = b - 1
	gQ = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, bm, bl)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		h = bk
		i = d
		j = bl
		k = bm
		l = cE
		n = e
		o = f
		q = aX
		p = 7
		goto a
	}
	d2 = gQ
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = af
	x = ag
	u = ah
	r = ai
	t = e
	v = aX
	goto c
aG:
	gU = base.B2i32(4 < uint32(bp))
	if 4 < uint32(bp) {
		cL = bn
		al = bo
		cM = gU
		bG = bq
		aa = ck
		goto j
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	d4 = base.B2i32(d3 == 0)
	if d3 == 0 {
		cL = bn
		al = bo
		cM = d4
		bG = bq
		aa = ck
		goto j
	}
	d5 = d4
	goto aH
aJ:
	if cF == 0 {
		goto c3
	}
	d7 = 1
c4:
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	bs = base.B2i32(e9 != 0)
	K = d7
	df = e9
	goto aK
c3:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	d7 = base.B2i32(gW != 0)
	goto c4
aL:
	if bs != 0 {
		fa = *(*int64)(unsafe.Add(a, uint32(c)+176))
		bt = base.B2i32(K|base.B2i32(fa == 0) != 1)
		s = fa
		goto aM
	}
	L = bs
	N = F
	O = K
	P = 0
	S = df
	goto b
aN:
	if bt != 0 {
		d8 = bt
		cH = br
		goto aS
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aI = gZ
	goto aO
aP:
	m.StepsLeft = b - 1
	g1 = m.T0[aI].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = aI
		i = d
		j = F
		k = K
		l = br
		n = e
		o = f
		q = s
		p = 8
		goto a
	}
	cG = g1
	goto aQ
aT:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bu = g5
	goto aU
aV:
	m.StepsLeft = b - 1
	g7 = m.T0[bu].(func(*base.Module, int32, int32, int32, int64) int32)(m, e, 17924864, 28, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = bu
		i = d
		j = F
		k = K
		l = cH
		n = e
		o = f
		q = s
		p = 9
		goto a
	}
	d9 = g7
	goto aW
aX:
	if bv != 0 {
		L = cI
		N = F
		O = K
		P = bv
		S = s
		goto b
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bw = ha
	bx = 0
	goto aY
aZ:
	if bw != 0 {
		cJ = bw
		bB = F
		bC = K
		aj = bx
		goto a3
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(ea)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+20))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	by = he | 16
	bz = ea
	bA = hd
	goto a0
a1:
	m.StepsLeft = b - 1
	hg = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, bz, by)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		h = by
		i = d
		j = bz
		k = bA
		l = bx
		n = e
		o = f
		q = s
		p = 10
		goto a
	}
	eb = hg
	goto a2
a4:
	if aj != 0 {
		L = cJ
		N = bB
		O = bC
		P = aj
		S = s
		goto b
	}
	hj = base.B2i32(s <= 0)
	if s <= 0 {
		L = hj
		N = bB
		O = bC
		P = aj
		S = s
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hk = *(*int32)(unsafe.Add(a, uint32(ec)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	aJ = aA + 8
	ak = ec
	V = hl
	goto a5
a6:
	m.StepsLeft = b - 1
	hn = m.T0[V].(func(*base.Module, int32, int32) int32)(m, ak, aJ)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		h = aJ
		i = d
		j = ak
		k = V
		l = aj
		n = e
		o = f
		q = s
		p = 11
		goto a
	}
	bD = hn
	goto a7
a8:
	if bD != 0 {
		L = aJ
		N = ak
		O = V
		P = bD
		S = s
		goto b
	}
	ed = 0
	fb = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	hq = base.B2i32(fb <= s)
	if fb <= s {
		L = hq
		N = ak
		O = V
		P = ed
		S = s
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hr = *(*int32)(unsafe.Add(a, uint32(ee)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	bE = hs
	bF = ee
	cK = ed
	goto a9
ba:
	m.StepsLeft = b - 1
	hu = m.T0[bE].(func(*base.Module, int32, int64) int32)(m, bF, s)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		h = bE
		i = d
		j = bF
		k = V
		l = cK
		n = e
		o = f
		q = s
		p = 12
		goto a
	}
	ef = hu
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = L
	x = N
	u = O
	r = P
	t = e
	v = S
	goto c
bd:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	hz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bH = hz
	aK = hy
	goto be
bf:
	m.StepsLeft = b - 1
	hB = m.T0[bH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = bH
		i = d
		j = al
		k = aK
		l = bG
		n = e
		o = f
		q = aa
		p = 13
		goto a
	}
	cN = hB
	goto bg
bh:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if aK != 0 {
		W = cN
		x = al
		u = aK
		r = bI
		t = e
		v = aa
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	hE = base.B2i32(bJ == 0)
	if bJ == 0 {
		W = hE
		x = cO
		u = bJ
		r = bI
		t = e
		v = aa
		goto c
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bK = hG
	bL = cO
	bM = bJ
	cP = bI
	bN = hF
	goto bi
bj:
	m.StepsLeft = b - 1
	hI = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bL, bK, bN)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		h = bK
		i = d
		j = bL
		k = bM
		l = cP
		n = bN
		o = f
		q = aa
		p = 14
		goto a
	}
	eg = hI
	goto bk
bl:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aL = hL
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1692(m, aL)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		h = aL
		i = d
		j = x
		k = u
		l = r
		n = t
		o = f
		q = v
		p = 15
		goto a
	}
	goto bo
bp:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	goto bq
br:
	if r != 0 {
		ey = aL
		ez = x
		aR = u
		at = t
		au = f
		az = v
		goto bL
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	cQ = hQ
	goto bs
bt:
	if cQ != 0 {
		bP = u
		cl = v
		goto n
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hS == 0 {
		bP = u
		cl = v
		goto n
	}
	hT = base.B2i32(d == 0)
	if d == 0 {
		ao = hT
		ap = x
		aq = u
		ar = t
		as = f
		ay = v
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = base.B2i32(ei == 0)
	if ei == 0 {
		ao = hV
		ap = x
		aq = u
		ar = t
		as = f
		ay = v
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	hW = base.B2i32(uint32(ej) < 3)
	if uint32(ej) < 3 {
		ao = hW
		ap = x
		aq = u
		ar = t
		as = f
		ay = v
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cR = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	if cR < 0 {
		goto c5
	}
	X = cR
c6:
	cS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cS == 0 {
		goto c7
	}
	ek = cS
	ff = 0
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = ff + 100
	cT = *(*int32)(unsafe.Add(a, uint32(ek)+40))
	if cT != 0 {
		ek = cT
		ff = fg
		goto c8
	}
	cU = cT
	aY = fg
c9:
	hZ = base.B2i32(X == 0)
	if X == 0 {
		ao = hZ
		ap = cU
		aq = X
		ar = t
		as = f
		ay = aY
		goto d
	}
	fh = base.I64_div_s(aY, base.I64_extend_i32_s(X))
	h0 = base.B2i32(base.I32_wrap_i64(fh) < 25)
	if base.I32_wrap_i64(fh) < 25 {
		ao = h0
		ap = cU
		aq = X
		ar = t
		as = f
		ay = aY
		goto d
	}
	bP = X
	cl = aY
n:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	el = base.B2i32(bQ == 0)
	if bQ == 0 {
		c1 = el
		bY = bQ
		bZ = bP
		b0 = t
		aQ = cV
		cn = cl
		goto l
	}
	em = el
	en = bQ
	eo = bP
	bR = cV
	cm = cl
	goto bu
c5:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)+36))
	hY = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	fc = base.I64_div_s(0-base.I64_extend_i32_s(cR)<<10, base.I64_extend_i32_s(hX+hY))
	fd = 1000000000
	if fc < fd {
		goto da
	}
	fe = fd
db:
	X = base.I32_wrap_i64(fe)
	goto c6
da:
	fe = fc
	goto db
c7:
	cU = cS
	aY = 0
	goto c9
bw:
	am = *(*int32)(unsafe.Add(a, uint32(y)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if y == h2 {
		goto dc
	}
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if aM == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = am
	if am != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM
p:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	h5 = h4&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(h5)
	js = *(*int64)(unsafe.Add(a, uint32(y)+32))
	an = Y
	bS = base.B2i32(js != 0)
	aN = aM
	goto bx
dc:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = am
	goto dd
o:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = aM
	goto p
df:
	h3 = 2
	*(*uint8)(unsafe.Add(a, uint32(Y)+41)) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto p
de:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = am
	if am == 0 {
		goto df
	}
	goto o
by:
	if bS != 0 {
		aO = an
		cW = y
		aP = bS
		goto k
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(an)+40)))
	h7 = base.B2i32(es == 0)
	if es == 0 {
		aO = an
		cW = y
		aP = h7
		goto k
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(y)))
	h9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ia = *(*int32)(unsafe.Add(a, uint32(an)+52))
	bT = ia
	bU = h8
	bV = h9
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, bT, bU, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		h = bT
		i = d
		j = bU
		k = bV
		l = r
		n = aN
		o = bR
		q = cm
		p = 16
		goto a
	}
	goto bB
bC:
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if cX != 0 {
		ep = aO
		y = cX
		eq = aP
		er = aN
		goto bv
	}
	cY = cX
	goto bD
bE:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+228))
	c1 = aO
	bY = cY
	bZ = aP
	b0 = aN
	aQ = ig
	cn = cm
	goto l
bF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if cZ != 0 {
		goto dg
	}
	et = cZ
dh:
	eu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = eu
	ev = eu
	ew = et
	ex = bW
	goto bG
dg:
	bX = cZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+28)))
	ij = ii & 65523
	*(*uint16)(unsafe.Add(a, uint32(bX)+28)) = uint16(ij)
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	if c0 != 0 {
		bX = c0
		goto di
	}
	et = c0
	goto dh
bH:
	il = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = il
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1835(m, aQ, b1)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		h = b1
		i = d
		j = bY
		k = bZ
		l = r
		n = b0
		o = aQ
		q = cn
		p = 17
		goto a
	}
	goto bK
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+232))
	b2 = base.B2i32(eA == 0)
	w = eA
	goto bN
bO:
	if b2 != 0 {
		eF = b2
		av = aR
		goto bW
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	iq = base.B2i32(eB == 0)
	if eB == 0 {
		aw = iq
		Q = w
		R = aR
		A = r
		goto e
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(w)+43)))
	b3 = ir
	goto bP
bQ:
	if b3 != 0 {
		c2 = b3
		c3 = aR
		goto bU
	}
	eC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	it = *(*int32)(unsafe.Add(a, uint32(eC)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+56))
	b4 = iu
	b5 = eC
	goto bR
bS:
	eD = 1
	m.StepsLeft = b - 1
	iw = m.T0[b4].(func(*base.Module, int32, int32, int32, int32) int32)(m, b5, 0, eD, 9)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == eD {
		h = b4
		i = d
		j = w
		k = b5
		l = r
		n = at
		o = au
		q = az
		p = 18
		goto a
	}
	eE = iw
	goto bT
bV:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+104)) = c4
	*(*uint8)(unsafe.Add(a, uint32(w)+44)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(c4)
	aw = c2
	Q = w
	R = c3
	A = r
	goto e
bX:
	eG = base.B2i32(d == 0)
	if d == 0 {
		aw = eG
		Q = w
		R = av
		A = r
		goto e
	}
	if r != 0 {
		aw = eG
		Q = w
		R = av
		A = r
		goto e
	}
	eH = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eJ = base.B2i32(uint32(eI) <= uint32(b6))
	if uint32(eI) <= uint32(b6) {
		aw = eJ
		Q = b6
		R = av
		A = eH
		goto e
	}
	c5 = eJ
	b7 = b6
	c6 = eH
	goto bY
bZ:
	m.StepsLeft = b - 1
	iB = Fn1688(m, c, b7)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		h = c5
		i = d
		j = b7
		k = av
		l = c6
		n = at
		o = au
		q = az
		p = 19
		goto a
	}
	eK = iB
	goto b0
b1:
	aS = aw
	goto b2
b3:
	if aS != 0 {
		ca = aS
		cb = Q
		cc = R
		Z = A
		goto h
	}
	if A != 0 {
		ca = aS
		cb = Q
		cc = R
		Z = A
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b8 = base.B2i32(eM == 0)
	aT = eL
	aU = eM
	goto b4
b5:
	if b8 != 0 {
		eP = b8
		eQ = A
		goto cb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	b9 = iG
	goto b6
b7:
	m.StepsLeft = b - 1
	iI = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, aT, 22, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		h = b9
		i = d
		j = aT
		k = aU
		l = A
		n = at
		o = au
		q = az
		p = 20
		goto a
	}
	aV = iI
	goto b8
b9:
	eN = base.B2i32(aV != 12)
	if aV != 12 {
		ca = eN
		cb = aT
		cc = aU
		Z = aV
		goto h
	}
	eO = eN
	goto ca
cc:
	eR = eQ
	goto cd
ce:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c7 = iN
	cd = 0
	goto cf
cg:
	if c7 != 0 {
		ax = cd
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ce = base.B2i32(eS == 0)
	G = eS
	goto ch
ci:
	if ce != 0 {
		eX = ce
		eY = d
		eZ = cd
		e0 = at
		goto co
	}
	c8 = 0
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+43)))
	if iQ == c8 {
		ax = c8
		goto g
	}
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+43)) = uint8(iR)
	eT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(eT)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+56))
	iU = int32(*(*int16)(unsafe.Add(a, uint32(G)+40)))
	cf = eT
	cg = iU + 3
	aW = c8
	ch = iT
	goto cj
ck:
	eU = 1
	m.StepsLeft = b - 1
	iW = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, cf, cg, eU, 6)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == eU {
		h = cf
		i = cg
		j = aW
		k = G
		l = Z
		n = ch
		o = au
		q = az
		p = 21
		goto a
	}
	c9 = iW
	goto cl
cm:
	if c9 != 0 {
		goto dj
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+43)))
	if eV != 0 {
		ax = aW
		goto g
	}
	eW = eV
	goto cn
dj:
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+43)) = uint8(iZ)
	ax = aW
	goto g
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ci = i1
	da = e1
	goto cq
cr:
	if ci != 0 {
		i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		db = i3
		cj = 0
		goto cs
	}
	de = 0
	goto m
ct:
	if db != 0 {
		dd = cj
		goto cx
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ci)+32))
	dc = i5
	goto cu
cv:
	e2 = 1
	m.StepsLeft = b - 1
	i7 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, da, e2)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == e2 {
		h = dc
		i = db
		j = cj
		k = da
		l = Z
		n = e0
		o = au
		q = az
		p = 22
		goto a
	}
	e3 = i7
	goto cw
cy:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ja == 5 {
		de = dd
		goto m
	}
	jb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(jb)
	goto cz
cA:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jd)
	goto cB
cC:
	e5 = ax
	goto cF
cD:
	e4 = Z
	goto cE
cH:
	m.G0 = aA + 16
	m.StepsLeft = b
	return e6
}
func Fn2519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, e4, e5, e6, e7, e8, D, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, g, c, f, bd, aM, F, aa, ab, dt, be, du, bf, fl int32
	var fm, fn, fo, fp, fq, fr, h, fs, ft, dv, bg, A, fu, fv, aj, N int32
	var fw, bh, fx, U, fy, cm, dw, bi, bj, bk, bl, bm, cn, co, cp, cq int32
	var cr, fz, dx, fA, fB, cs, fC, ct, ak, cu, bn, e, fD, dy, bo, bp int32
	var fE, H, fF, bq, fG, br, fH, dz, bs, fI, cv, al, dA, dB, dC, dD int32
	var cw, dE, dF, dG, cx, dH, dI, fJ, aN, cy, am, bt, fK, bu, fL, bv int32
	var fM, bw, fN, cz, an, dJ, dK, dL, dM, cA, dN, dO, dP, cB, dQ, dR int32
	var fO, aO, dS, dT, cC, ao, bx, cD, fP, dU, dV, fQ, dW, aP, cE, aQ int32
	var dX, fR, aR, by, fS, cF, cG, ap, cH, fT, dY, fU, dZ, fV, cI, aq int32
	var bz, bA, d0, d1, fW, cJ, bB, bC, bD, cK, cL, cM, cN, cO, cP, cQ int32
	var ar, cR, as, t, ac, O, fX, fY, d2, fZ, d, f0, d3, f1, d4, f2 int32
	var f3, V, f4, d5, bE, f5, f6, f7, d6, bF, f8, at, f9, ga, gb, gc int32
	var d7, cS, aS, gd, d8, ge, gf, W, gg, gh, gi, gj, bG, d9, ea, eb int32
	var ec, au, av, aw, gk, ed, gl, gm, ee, cT, bH, P, gn, gp, bI, gq int32
	var gr, gs, y, gt, bJ, gu, ef, gv, gw, cU, gx, eg, eh, ax, gy, aT int32
	var gz, aU, bK, bL, gA, gB, gC, ei, ad, bM, gD, gE, gF, bN, gG, gH int32
	var bO, ae, aV, gI, gJ, aW, gK, ej, gL, gM, gN, gO, gP, cV, gQ, gR int32
	var gS, bP, aX, cW, gT, gU, gV, gW, gX, gY, gZ, cX, g0, ek, g1, g2 int32
	var Q, g3, g4, el, g5, g6, g7, g8, em, en, g9, ha, hb, hc, hd, he int32
	var cY, hf, hg, hh, cZ, hi, X, hj, hk, bQ, hl, hm, hn, u, ho, bR int32
	var hp, eo, hq, hr, c0, hs, ep, eq, ay, ht, bS, er, aY, bT, bU, hu int32
	var hv, hw, af, es, bV, hx, hy, hz, bW, hA, hB, aZ, az, I, hC, hD int32
	var a0, hE, et, hF, hG, hH, hI, hJ, c1, hK, hL, hM, bX, a1, c2, hN int32
	var hO, hP, hQ, hR, hS, hT, c3, hU, eu, hV, hW, R, hX, hY, ev, hZ int32
	var h0, h1, h2, ew, ex, h3, h4, h5, h6, h7, h8, c4, h9, ia, ib, c5 int32
	var ic, c6, id, ey, ag, ie, ez, ig, c7, a2, ih, ii, a3, ij, c8, ik int32
	var il, im, in, io, a4, ip, iq, ir, is, S, B, a5, eA, it, iu, iv int32
	var iw, ix, iy, iz, bY, iA, eB, iB, Y, eC, iC, iD, iE, iF, iG, eD int32
	var iH, iI, aA, iJ, eE, iK, eF, iL, iM, iN, bZ, eG, iO, iP, iQ, c9 int32
	var da, iR, eH, a6, iS, eI, db, dc, dd, de, iT, iU, iV, iW, iX, iY int32
	var a7, iZ, i0, i1, df, i2, dg, i3, b0, b1, i4, dh, eJ, eK, b2, C int32
	var z, i5, i6, eL, i7, i8, eM, T, i9, ja, di, jb, jc, b3, jd, je int32
	var jf, v, jg, eN, jh, ji, eO, b4, jj, jk, jl, dj, b5, dk, jm, jn int32
	var b6, J, a8, jo, jp, b7, jq, jr, js, w, jt, b8, ju, eP, jv, jw int32
	var dl, jx, eQ, eR, dm, jy, eS, b9, aB, jz, ca, jA, jB, cb, jC, jD int32
	var jE, jF, eT, ah, jG, cc, jH, jI, cd, jJ, jK, eU, jL, ce, eV, dn int32
	var do, jM, jN, aC, ai, K, L, G, Z, jO, jP, cf, jQ, jR, jS, x int32
	var jT, cg, jU, eW, jV, jW, dp, jX, eX, eY, aD, jY, a9, eZ, ch, ci int32
	var cj, jZ, j0, j1, aE, dq, ck, j2, j3, cl, j4, j5, ba, bb, bc, j6 int32
	var j7, j8, dr, j9, ka, kb, e0, e1, kc, i, j, k, l, n, o, p int32
	var q, r, s, kd, ke, kf, kg, kh, ki, E, kj, kk, kl, e2 int32
	var aF, aG, aH, km, e3, ds, aI, aJ, aK int64
	aL = 0
	e4 = m.G1
	if e4 == 2 {
		goto H
	}
	g = l0
	c = l1
	f = l2
	bd = l3
	aM = l4
	F = l5
	aa = l6
	ab = l7
	dt = aL
	be = aL
	du = aL
	bf = aL
I:
	fl = m.G1
	if fl == 2 {
		goto J
	}
	h = aL
K:
	fs = m.G1
	if fs == 0 {
		goto L
	}
	bg = dt
	A = du
M:
	fu = m.G1
	if fu == 0 {
		goto N
	}
	cn = bd
	co = aM
	cp = bg
	cq = be
	cr = bf
O:
	fz = m.G1
	dx = 0
	if base.B2i32(fz == dx)|base.B2i32(h == dx) != 0 {
		goto P
	}
	cs = co
Q:
	fC = m.G1
	if fC == 0 {
		e1 = cs
		goto R
	}
	ct = cn
	ak = cs
	cu = cp
	bn = cq
	e = cr
t:
	fD = m.G1
	if fD == 0 {
		goto S
	}
	bo = ct
	bp = cu
T:
	fE = m.G1
	if fE == 0 {
		goto U
	}
	ar = bo
	cR = ak
	as = F
	t = ab
	ac = bp
	O = bn
V:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 1) != 0 {
		goto W
	}
	d = cR
X:
	f0 = m.G1
	if f0 == 0 {
		goto Y
	}
Z:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 2) != 0 {
		goto aa
	}
	V = ar
ab:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	bE = as
ad:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 3) != 0 {
		goto ae
	}
af:
	f7 = m.G1
	if f7 == 0 {
		au = V
		av = bE
		aw = ac
		goto c
	}
	d6 = V
	bF = bE
ag:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	cS = d6
	aS = ac
ai:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	W = cS
ak:
	gg = m.G1
	if gg == 0 {
		goto al
	}
	eb = W
	ec = bF
am:
	au = eb
	av = ec
	aw = aS
c:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
	ee = aw
ao:
	cT = au
	bH = av
	P = ee
u:
	gn = m.G1
	if gn == 0 {
		goto ap
	}
	bI = cT
aq:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(h == 6) != 0 {
		goto ar
	}
	y = bI
as:
	gt = m.G1
	if gt != 0 {
		goto at
	}
	bJ = base.B2i32(y == 0)
au:
	gu = m.G1
	if gu == 0 {
		goto av
	}
	aU = bJ
	bK = P
	bL = O
aw:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 7) != 0 {
		goto ax
	}
ay:
	gC = m.G1
	if gC == 0 {
		bO = aU
		ae = bK
		aV = bL
		goto h
	}
	ei = aU
	ad = bK
	bM = bL
az:
	gD = m.G1
	if gD == 0 {
		goto aA
	}
	bN = ei
aB:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 8) != 0 {
		goto aC
	}
aD:
	bO = bN
	ae = ad
	aV = bM
h:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	aW = bO
aF:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 9) != 0 {
		goto aG
	}
	X = aV
aH:
	hj = m.G1
	if hj == 0 {
		goto aI
	}
	bQ = y
aJ:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 10) != 0 {
		goto aK
	}
	u = bQ
aL:
	ho = m.G1
	if ho != 0 {
		goto aM
	}
	bR = base.B2i32(u == 0)
aN:
	hp = m.G1
	if hp == 0 {
		goto aO
	}
	aY = d
	bT = bR
	bU = ae
aP:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 11) != 0 {
		goto aQ
	}
aR:
	hw = m.G1
	if hw == 0 {
		aZ = aY
		az = bT
		I = bU
		goto i
	}
	af = aY
	es = bT
	bV = bU
aS:
	hx = m.G1
	if hx == 0 {
		goto aT
	}
	bW = es
aU:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 12) != 0 {
		goto aV
	}
aW:
	aZ = af
	az = bW
	I = bV
i:
	hC = m.G1
	if hC == 0 {
		goto aX
	}
	a0 = aZ
aY:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 13) != 0 {
		goto aZ
	}
	c6 = X
a0:
	id = m.G1
	if id == 0 {
		b2 = a0
		C = az
		z = c6
		goto v
	}
	ey = a0
	ag = c6
a1:
	ie = m.G1
	if ie == 0 {
		goto a2
	}
	c7 = ey
	a2 = az
a3:
	ih = m.G1
	if ih == 0 {
		goto a4
	}
	a3 = c7
a5:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(h == 14) != 0 {
		goto a6
	}
	dg = ag
a7:
	i3 = m.G1
	if i3 == 0 {
		b2 = a3
		C = a2
		z = dg
		goto v
	}
	b0 = a3
	b1 = dg
a8:
	i4 = m.G1
	if i4 == 0 {
		goto a9
	}
	eK = b0
ba:
	b2 = eK
	C = a2
	z = b1
v:
	i5 = m.G1
	if i5|f != 0 {
		goto bb
	}
	T = 0
bc:
	i9 = m.G1
	if i9 == 0 {
		goto bd
	}
	di = b2
be:
	jb = m.G1
	if jb == 0 {
		goto bf
	}
	b3 = di
bg:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(h == 16) != 0 {
		goto bh
	}
	v = b3
bi:
	jg = m.G1
	if jg == 0 {
		goto bj
	}
	b5 = T
	dk = I
bk:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 17) != 0 {
		goto bl
	}
bm:
	b6 = b5
	J = v
	a8 = dk
j:
	jo = m.G1
	if jo == 0 {
		goto bn
	}
	b7 = b6
bo:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 18) != 0 {
		goto bp
	}
	w = a8
bq:
	jt = m.G1
	if jt != 0 {
		goto br
	}
	b8 = base.B2i32(w == 0)
bs:
	ju = m.G1
	if ju == 0 {
		goto bt
	}
	b9 = b8
	aB = J
bu:
	jz = m.G1
	if jz == 0 {
		goto bv
	}
	ca = b9
bw:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 19) != 0 {
		goto bx
	}
by:
	cb = ca
bz:
	jC = m.G1
	if jC == 0 {
		goto bA
	}
bB:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 20) != 0 {
		goto bC
	}
bD:
	jF = m.G1
	if jF == 0 {
		aC = cb
		ai = aB
		K = C
		L = t
		G = w
		Z = z
		goto b
	}
	eT = cb
	ah = aB
bE:
	jG = m.G1
	if jG != 0 {
		goto bF
	}
	cc = base.B2i32(ah == 0)
bG:
	jH = m.G1
	if jH == 0 {
		goto bH
	}
	cd = cc
bI:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 21) != 0 {
		goto bJ
	}
bK:
	eU = cd
bL:
	jL = m.G1
	if jL == 0 {
		goto bM
	}
	dn = eU
	do = w
bN:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(h == 22) != 0 {
		goto bO
	}
bP:
	aC = dn
	ai = ah
	K = C
	L = t
	G = do
	Z = z
b:
	jO = m.G1
	if jO == 0 {
		goto bQ
	}
	cf = aC
bR:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 23) != 0 {
		goto bS
	}
	x = ai
bT:
	jT = m.G1
	if jT != 0 {
		goto bU
	}
	cg = base.B2i32(x == 0)
bV:
	jU = m.G1
	if jU == 0 {
		goto bW
	}
	ch = f
	ci = cg
	cj = Z
bX:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(h == 24) != 0 {
		goto bY
	}
bZ:
	j1 = m.G1
	if j1 == 0 {
		ba = ch
		bb = ci
		bc = cj
		goto k
	}
	aE = ch
	dq = ci
	ck = cj
b0:
	j2 = m.G1
	if j2 == 0 {
		goto b1
	}
	cl = dq
b2:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(h == 25) != 0 {
		goto b3
	}
b4:
	ba = aE
	bb = cl
	bc = ck
k:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 26) != 0 {
		goto b5
	}
	dr = c
b6:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(h == 27) != 0 {
		goto b7
	}
	e0 = x
b8:
	e1 = e0
R:
	kc = m.G1
	if kc == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 48
	e8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	fa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(D)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fh = *(*int32)(unsafe.Add(a, uint32(D)+36))
	fi = *(*int32)(unsafe.Add(a, uint32(D)+40))
	fj = *(*int32)(unsafe.Add(a, uint32(D)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = e9
	c = fk
	f = fa
	bd = fb
	aM = fc
	F = fd
	aa = fe
	ab = ff
	dt = fg
	be = fh
	du = fi
	bf = fj
	goto I
a:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = s
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = r
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 48
	m.StepsLeft = b
	return 0
J:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	h = fr
	goto K
L:
	ft = m.G0
	dv = ft - 80
	m.G0 = dv
	bg = base.B2i32(aM < 0)
	A = dv
	goto M
N:
	if bg != 0 {
		bi = bd
		bj = aM
		bk = bg
		bl = be
		bm = bf
		goto l
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aj = fv + aM*12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+5)))
	fw = base.B2i32(66 < uint32(N))
	if 66 < uint32(N) {
		bi = N
		bj = aj
		bk = fw
		bl = be
		bm = bf
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(fx+aa*12)+5)))
	fy = base.B2i32(66 < uint32(U))
	if 66 < uint32(U) {
		ct = N
		ak = aj
		cu = U
		bn = fy
		e = bh
		goto t
	}
	cm = base.B2i32(N == 65)
	if N == 65 {
		bi = N
		bj = aj
		bk = U
		bl = cm
		bm = bh
		goto l
	}
	dw = base.B2i32(N != U)
	if N != U {
		ct = dw
		ak = aj
		cu = U
		bn = cm
		e = bh
		goto t
	}
	bi = dw
	bj = aj
	bk = U
	bl = cm
	bm = bh
l:
	cn = bi
	co = bj
	cp = bk
	cq = bl
	cr = bm
	goto O
P:
	m.StepsLeft = b - 1
	fA = Fn2150(m, g, 54, c, f)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		i = c
		j = f
		k = cn
		l = co
		n = F
		o = ab
		p = cp
		q = cq
		r = cr
		s = 0
		goto a
	}
	cs = fA
	goto Q
S:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+10)))
	bo = dy
	bp = base.B2i32(dy&512 == 0)
	goto T
U:
	if bp != 0 {
		dW = bo
		aP = ak
		cE = bp
		aQ = bn
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(ak)))
	if H&3 == 0 {
		al = H
		goto d
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if fF == 0 {
		goto ca
	}
	bq = H + 1
	if bq&3 == 0 {
		al = bq
		goto d
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if fG == 0 {
		aN = bq
		goto e
	}
	br = H + 2
	if br&3 == 0 {
		al = br
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if fH == 0 {
		aN = br
		goto e
	}
	dz = 3
	bs = H + dz
	if bs&dz == 0 {
		al = bs
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if fI == 0 {
		aN = bs
		goto e
	}
	cv = H + 4
	if cv&3 != 0 {
		aN = cv
		goto e
	}
	al = cv
d:
	dA = al - 5
	dB = al - 4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 4
	dD = dA + dC
	cw = dB + dC
	dE = *(*int32)(unsafe.Add(a, uint32(cw)))
	dF = -2139062144
	if (16843008-dE|dE)&dF == dF {
		dA = dD
		dB = cw
		goto cb
	}
	dG = dD
	cx = cw
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 1
	dI = dG + dH
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if fJ != 0 {
		dG = dI
		cx = cx + dH
		goto cc
	}
	aN = dI
e:
	cy = aN - H
cd:
	am = H + cy
	if bo&4 != 0 {
		goto ce
	}
	dT = am
cf:
	cC = dT + 1
	ao = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cC))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[8]))))
	if bx == cD {
		goto ch
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[9]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[9]))))
	fQ = base.B2i32(dU == dV)
	if dU == dV {
		goto x
	}
	aC = fQ
	ai = ao
	K = F
	L = ab
	G = 0
	Z = cC
	goto b
w:
	if ab != 0 {
		cL = dW
		cM = aP
		cN = F
		cO = ab
		cP = cE
		cQ = aQ
		goto m
	}
	dX = int32(*(*int16)(unsafe.Add(a, uint32(F)+32)))
	fR = base.B2i32(aa == dX)
	if aa == dX {
		cL = fR
		cM = aP
		cN = F
		cO = ab
		cP = cE
		cQ = aQ
		goto m
	}
	aR = 0
	by = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fS = base.B2i32(by == aR)
	if by == aR {
		aC = fS
		ai = aP
		K = F
		L = by
		G = aR
		Z = aQ
		goto b
	}
	cF = aP
	cG = F
	ap = by
	cH = aQ
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(fT))))
	fU = base.B2i32(aa != dY)
	if aa != dY {
		cJ = fU
		bB = cF
		bC = cG
		bD = cH
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	if dZ != 0 {
		cJ = dZ
		bB = cF
		bC = cG
		bD = cH
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(fV)))
	aq = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq+cI))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[8]))))
	if bz == bA {
		goto ck
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[9]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[9]))))
	fW = base.B2i32(d0 != d1)
	if d0 != d1 {
		cJ = fW
		bB = aq
		bC = cI
		bD = bA
		goto n
	}
cl:
	aq = aq + 1
	goto cj
ca:
	cy = 0
	goto cd
ce:
	bt = am + 1
	if bt&3 == 0 {
		an = bt
		goto f
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if fK == 0 {
		goto cm
	}
	bu = am + 2
	if bu&3 == 0 {
		an = bu
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if fL == 0 {
		aO = bu
		goto g
	}
	e2 = 3
	bv = am + e2
	if bv&e2 == 0 {
		an = bv
		goto f
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if fM == 0 {
		aO = bv
		goto g
	}
	bw = am + 4
	if bw&3 == 0 {
		an = bw
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fN == 0 {
		aO = bw
		goto g
	}
	cz = am + 5
	if cz&3 != 0 {
		aO = cz
		goto g
	}
	an = cz
f:
	dJ = an - 5
	dK = an - 4
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 4
	dM = dJ + dL
	cA = dK + dL
	dN = *(*int32)(unsafe.Add(a, uint32(cA)))
	dO = -2139062144
	if (16843008-dN|dN)&dO == dO {
		dJ = dM
		dK = cA
		goto cn
	}
	dP = dM
	cB = cA
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	dR = dP + dQ
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if fO != 0 {
		dP = dR
		cB = cB + dQ
		goto co
	}
	aO = dR
g:
	dS = aO - bt
cp:
	dT = cy + (dS + H) + 1
	goto cf
cm:
	dS = 0
	goto cp
x:
	ao = ao + 1
	goto cg
ch:
	fP = base.B2i32(bx == 0)
	if bx == 0 {
		dW = fP
		aP = ao
		cE = cD
		aQ = cC
		goto w
	}
	goto x
m:
	ar = cL
	cR = cM
	as = cN
	t = cO
	ac = cP
	O = cQ
	goto V
cq:
	aC = cJ
	ai = bB
	K = bC
	L = cK
	G = aR
	Z = bD
	goto b
n:
	cK = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if cK != 0 {
		cF = bB
		cG = bC
		ap = cK
		cH = bD
		goto ci
	}
	goto cq
ck:
	if bz != 0 {
		goto cl
	}
	cL = bz
	cM = aq
	cN = cI
	cO = ap
	cP = aR
	cQ = bA
	goto m
W:
	m.StepsLeft = b - 1
	fY = Fn1603(m, e, 60)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	fZ = m.G1
	if fZ == d2 {
		i = c
		j = f
		k = ar
		l = cR
		n = as
		o = t
		p = ac
		q = O
		r = e
		s = d2
		goto a
	}
	d = fY
	goto X
Y:
	if d != 0 {
		d6 = ar
		bF = as
		goto ag
	}
	d3 = 0
	if c == d3 {
		cT = ar
		bH = as
		P = d3
		goto u
	}
	goto Z
aa:
	d4 = 0
	m.StepsLeft = b - 1
	f2 = Fn2230(m, e, c, d4, d4)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = c
		j = f
		k = ar
		l = d
		n = as
		o = t
		p = ac
		q = O
		r = e
		s = 2
		goto a
	}
	V = f2
	goto ab
ac:
	d5 = base.B2i32(V == 0)
	if V == 0 {
		au = V
		av = d5
		aw = ac
		goto c
	}
	bE = d5
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1583(m, e, V)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		i = c
		j = f
		k = V
		l = d
		n = bE
		o = t
		p = ac
		q = O
		r = e
		s = 3
		goto a
	}
	goto af
ah:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	*(*uint8)(unsafe.Add(a, uint32(d)+59)) = uint8(at)
	f9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(f9)
	ga = 36
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ga)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	gb = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+55)) = gc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	d7 = base.B2i32(c == at)
	if c == at {
		cT = d7
		bH = bF
		P = at
		goto u
	}
	cS = d7
	aS = at
	goto ai
aj:
	d8 = 0
	m.StepsLeft = b - 1
	ge = Fn2230(m, e, c, d8, d8)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		i = c
		j = f
		k = cS
		l = d
		n = bF
		o = t
		p = aS
		q = O
		r = e
		s = 4
		goto a
	}
	W = ge
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	gh = base.B2i32(W == 0)
	if W == 0 {
		au = W
		av = gh
		aw = aS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gi | gj&4194824
	bG = *(*int32)(unsafe.Add(a, uint32(W)+24))
	d9 = base.B2i32(bG <= 0)
	if bG <= 0 {
		au = bG
		av = d9
		aw = aS
		goto c
	}
	ea = bG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ea
	eb = ea
	ec = d9
	goto am
an:
	ed = 0
	m.StepsLeft = b - 1
	gl = Fn2230(m, e, c, ed, ed)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		i = c
		j = f
		k = au
		l = d
		n = av
		o = t
		p = aw
		q = O
		r = e
		s = 5
		goto a
	}
	ee = gl
	goto ao
ap:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = gp
	goto aq
ar:
	m.StepsLeft = b - 1
	gr = Fn1603(m, bI, 52)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		i = c
		j = f
		k = bI
		l = d
		n = bH
		o = t
		p = P
		q = O
		r = e
		s = 6
		goto a
	}
	y = gr
	goto as
at:
	bJ = bH
	goto au
av:
	if bJ != 0 {
		ei = bJ
		ad = P
		bM = O
		goto az
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(y))) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aG
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = ef
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aG
	gv = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(gv)
	gw = 173
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(gw)
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cU
	if P == ef {
		ax = cU
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	gx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = gx & 4194824
	eg = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if eg <= 0 {
		ax = cU
		goto y
	}
	eh = eg + 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = eh
	ax = eh
y:
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(gy)+140))
	gz = base.B2i32(ax <= aT)
	if ax <= aT {
		bO = gz
		ae = aT
		aV = ax
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = aT
	aU = A - -64
	bK = aT
	bL = ax
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1644(m, g, 16966677, aU)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		i = c
		j = f
		k = y
		l = d
		n = aU
		o = t
		p = bK
		q = bL
		r = e
		s = 7
		goto a
	}
	goto ay
aA:
	gE = base.B2i32(ad == 0)
	if ad == 0 {
		bO = gE
		ae = ad
		aV = bM
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = gF
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1583(m, bN, ad)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		i = c
		j = f
		k = y
		l = d
		n = bN
		o = t
		p = ad
		q = bM
		r = e
		s = 8
		goto a
	}
	goto aD
aE:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = gJ
	goto aF
aG:
	ej = 0
	gL = m.G1
	if gL == 2 {
		goto cr
	}
	bP = aW
	aX = y
	cW = ej
cs:
	gT = m.G1
	if gT == 2 {
		goto ct
	}
	cX = ej
cu:
	g0 = m.G1
	ek = 0
	if base.B2i32(g0 == ek)|base.B2i32(cX == ek) != 0 {
		goto cv
	}
	Q = cW
cw:
	g3 = m.G1
	if g3 == 0 {
		goto cx
	}
cy:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(cX == 1) != 0 {
		goto cz
	}
cA:
	g6 = m.G1
	if g6 == 0 {
		goto cB
	}
cC:
	g7 = m.G1
	if g7 == 0 {
		goto cD
	}
z:
	g8 = m.G1
	if g8 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hi = m.G1
	if hi == 1 {
		i = c
		j = f
		k = y
		l = d
		n = aW
		o = t
		p = ae
		q = aV
		r = e
		s = 9
		goto a
	}
	X = cZ
	goto aH
cr:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	bP = gQ
	aX = gS
	cW = gR
	goto cs
A:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = en
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bP
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = em
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cZ = 0
	goto o
ct:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cX = gZ
	goto cu
cv:
	m.StepsLeft = b - 1
	g1 = Fn1603(m, bP, 72)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		em = cW
		en = 0
		goto A
	}
	Q = g1
	goto cw
cx:
	if Q != 0 {
		goto cC
	}
	if aX == 0 {
		goto z
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn1583(m, bP, aX)
	a = m.M
	b = m.StepsLeft
	el = 1
	g5 = m.G1
	if g5 == el {
		em = Q
		en = el
		goto A
	}
	goto cA
cB:
	cZ = Q
	goto o
cD:
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aX
	goto z
cE:
	cZ = Q
	goto o
aI:
	hk = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = hk
	goto aJ
aK:
	m.StepsLeft = b - 1
	hm = Fn1603(m, bQ, 52)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = c
		j = f
		k = bQ
		l = d
		n = aW
		o = t
		p = ae
		q = X
		r = e
		s = 10
		goto a
	}
	u = hm
	goto aL
aM:
	bR = aW
	goto aN
aO:
	if bR != 0 {
		af = d
		es = bR
		bV = ae
		goto aS
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(u))) = aH
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aH
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = eo
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aH
	hq = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(hq)
	hr = 173
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(hr)
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = c0
	if d == eo {
		ay = c0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	hs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = hs & 4194824
	ep = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ep <= 0 {
		ay = c0
		goto B
	}
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = eq
	ay = eq
B:
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = *(*int32)(unsafe.Add(a, uint32(ht)+140))
	er = base.B2i32(ay <= bS)
	if ay <= bS {
		aZ = bS
		az = er
		I = ay
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = bS
	aY = A + 48
	bT = er
	bU = ay
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1644(m, g, 16966677, aY)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		i = c
		j = f
		k = u
		l = aY
		n = bT
		o = t
		p = bU
		q = X
		r = e
		s = 11
		goto a
	}
	goto aR
aT:
	hy = base.B2i32(af == 0)
	if af == 0 {
		aZ = af
		az = hy
		I = bV
		goto i
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = hz
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1583(m, bW, af)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		i = c
		j = f
		k = u
		l = af
		n = bW
		o = t
		p = bV
		q = X
		r = e
		s = 12
		goto a
	}
	goto aW
aX:
	if X != 0 {
		ey = aZ
		ag = X
		goto a1
	}
	hD = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = hD
	goto aY
aZ:
	et = 0
	hF = m.G1
	if hF == 2 {
		goto cF
	}
	bX = a0
	a1 = u
	c2 = et
cG:
	hN = m.G1
	if hN == 2 {
		goto cH
	}
	c3 = et
cI:
	hU = m.G1
	eu = 0
	if base.B2i32(hU == eu)|base.B2i32(c3 == eu) != 0 {
		goto cJ
	}
	R = c2
cK:
	hX = m.G1
	if hX == 0 {
		goto cL
	}
cM:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c3 == 1) != 0 {
		goto cN
	}
cO:
	h0 = m.G1
	if h0 == 0 {
		goto cP
	}
cQ:
	h1 = m.G1
	if h1 == 0 {
		goto cR
	}
C:
	h2 = m.G1
	if h2 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ic = m.G1
	if ic == 1 {
		i = c
		j = f
		k = u
		l = a0
		n = az
		o = t
		p = I
		q = X
		r = e
		s = 13
		goto a
	}
	c6 = c5
	goto a0
cF:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 12
	hJ = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(c1)))
	hL = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	bX = hK
	a1 = hM
	c2 = hL
	goto cG
D:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ex
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bX
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = ew
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 12
	c5 = 0
	goto p
cH:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	c3 = hT
	goto cI
cJ:
	m.StepsLeft = b - 1
	hV = Fn1603(m, bX, 72)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		ew = c2
		ex = 0
		goto D
	}
	R = hV
	goto cK
cL:
	if R != 0 {
		goto cQ
	}
	if a1 == 0 {
		goto C
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1583(m, bX, a1)
	a = m.M
	b = m.StepsLeft
	ev = 1
	hZ = m.G1
	if hZ == ev {
		ew = R
		ex = ev
		goto D
	}
	goto cO
cP:
	c5 = R
	goto p
cR:
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a1
	goto C
cS:
	c5 = R
	goto p
a2:
	ez = *(*int32)(unsafe.Add(a, uint32(ag)))
	ig = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c7 = ez
	a2 = base.B2i32(ez < ig)
	goto a3
a4:
	if a2 != 0 {
		b0 = c7
		b1 = ag
		goto a8
	}
	ii = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = ii
	goto a5
a6:
	c8 = 0
	ik = m.G1
	if ik == 2 {
		goto cT
	}
	S = a3
	B = ag
	a5 = u
	eA = c8
	e3 = 0
cU:
	it = m.G1
	if it == 2 {
		goto cV
	}
	bY = c8
cW:
	iA = m.G1
	if iA == 0 {
		goto cX
	}
	Y = eA
	eC = c8
cY:
	iC = m.G1
	if iC == 0 {
		goto cZ
	}
	ds = e3
c0:
	iG = m.G1
	eD = 0
	if base.B2i32(iG == eD)|base.B2i32(bY == eD) != 0 {
		goto c1
	}
	aA = Y
c2:
	iJ = m.G1
	if aA != 0 {
		goto c3
	}
	eE = 1
c4:
	if eE == 0 {
		a6 = aA
		goto c5
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(bY == 1) != 0 {
		goto c6
	}
c7:
	iM = m.G1
	iN = m.G1
	if iN != 0 {
		goto c8
	}
	bZ = base.B2i32(a5 == 0)
c9:
	if bZ != 0 {
		goto da
	}
	eG = 1
db:
	if eG != 0 {
		goto dc
	}
dd:
	iQ = m.G1
	if iQ == 0 {
		goto de
	}
	c9 = bZ
	da = aA
E:
	iR = m.G1
	if iR != 0 {
		goto df
	}
	eH = c9
dg:
	a6 = eH
c5:
	iS = m.G1
	if iS == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i2 = m.G1
	if i2 == 1 {
		i = c
		j = f
		k = u
		l = a3
		n = a2
		o = t
		p = I
		q = ag
		r = e
		s = 14
		goto a
	}
	dg = df
	goto a7
cT:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 24
	io = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(a4)))
	iq = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	km = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	is = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	S = ip
	B = is
	a5 = iq
	eA = ir
	e3 = km
	goto cU
r:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = de
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = S
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dd
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = ds
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 24
	df = 0
	goto q
cV:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	bY = iz
	goto cW
cX:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eB << 1
	iB = *(*int32)(unsafe.Add(a, uint32(S)+380))
	Y = eB<<5 | 8
	eC = base.B2i32(uint32(iB) <= uint32(B))
	goto cY
cZ:
	if eC != 0 {
		goto s
	}
	iD = *(*int32)(unsafe.Add(a, uint32(S)+372))
	if uint32(iD) <= uint32(B) {
		goto di
	}
	iE = *(*int32)(unsafe.Add(a, uint32(S)+376))
	if uint32(B) < uint32(iE) {
		goto s
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(S)+334)))
	if uint32(Y) <= uint32(iF) {
		c9 = B
		da = Y
		goto E
	}
s:
	ds = base.I64_extend_i32_u(Y)
	goto c0
di:
	if 129 <= uint32(Y) {
		goto s
	}
	c9 = B
	da = Y
	goto E
c1:
	m.StepsLeft = b - 1
	iH = Fn1604(m, S, B, ds)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		dc = B
		dd = Y
		de = 0
		goto r
	}
	aA = iH
	goto c2
c3:
	eE = iJ
	goto c4
c6:
	m.StepsLeft = b - 1
	Fn1783(m, S, B)
	a = m.M
	b = m.StepsLeft
	eF = 1
	iL = m.G1
	if iL == eF {
		dc = B
		dd = aA
		de = eF
		goto r
	}
	goto c7
c8:
	bZ = B
	goto c9
da:
	eG = iM
	goto db
dc:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(bY == 2) != 0 {
		goto dj
	}
dk:
	goto dd
dj:
	m.StepsLeft = b - 1
	Fn1583(m, S, a5)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		dc = bZ
		dd = aA
		de = 2
		goto r
	}
	goto dk
de:
	df = 0
	goto q
df:
	eH = da
	goto dg
dh:
	eI = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = eI + 1
	db = a6 + eI<<4
	*(*int32)(unsafe.Add(a, uint32(db+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(db+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(db+8))) = a5
	df = a6
	goto q
a9:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	dh = b1 + b0<<4
	*(*int32)(unsafe.Add(a, uint32(dh+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(dh+12))) = 0
	eJ = dh + 8
	*(*int32)(unsafe.Add(a, uint32(eJ))) = u
	eK = eJ
	goto ba
bb:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(h == 15) != 0 {
		goto dl
	}
	eM = u
dm:
	T = eM
	goto bc
dl:
	eL = 0
	m.StepsLeft = b - 1
	i7 = Fn2230(m, e, f, eL, eL)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = c
		j = f
		k = u
		l = b2
		n = C
		o = t
		p = I
		q = z
		r = e
		s = 15
		goto a
	}
	eM = i7
	goto dm
bd:
	ja = *(*int32)(unsafe.Add(a, uint32(g)+40))
	di = base.B2i32(ja == 0)
	goto be
bf:
	if di != 0 {
		jc = *(*int32)(unsafe.Add(a, uint32(g)))
		b3 = jc
		goto bg
	}
	b6 = T
	J = T
	a8 = I
	goto j
bh:
	m.StepsLeft = b - 1
	je = Fn1603(m, b3, 59)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		i = c
		j = f
		k = T
		l = b3
		n = C
		o = t
		p = I
		q = z
		r = e
		s = 16
		goto a
	}
	v = je
	goto bi
bj:
	if v == 0 {
		goto dn
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(v))) = aI
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = eN
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = aI
	*(*uint8)(unsafe.Add(a, uint32(v)+58)) = uint8(eN)
	jh = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(v)+56)) = uint16(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ji
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 52
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = eO
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 8704
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = b4 + eO
	jj = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(jj)
	jk = 114
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(jk)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	jl = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = *(*int32)(unsafe.Add(a, uint32(jl)+140))
	if b4 < dj {
		b6 = dj
		J = v
		a8 = b4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dj
	b5 = A + 32
	dk = b4
	goto bk
dn:
	b6 = T
	J = T
	a8 = I
	goto j
bl:
	m.StepsLeft = b - 1
	Fn1644(m, g, 16966677, b5)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		i = c
		j = f
		k = b5
		l = v
		n = C
		o = t
		p = dk
		q = z
		r = e
		s = 17
		goto a
	}
	goto bm
bn:
	jp = *(*int32)(unsafe.Add(a, uint32(g)))
	b7 = jp
	goto bo
bp:
	m.StepsLeft = b - 1
	jr = Fn1603(m, b7, 52)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		i = c
		j = f
		k = b7
		l = J
		n = C
		o = t
		p = a8
		q = z
		r = e
		s = 18
		goto a
	}
	w = jr
	goto bq
br:
	b8 = b7
	goto bs
bt:
	if b8 != 0 {
		eT = b8
		ah = J
		goto bE
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(w))) = aJ
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aJ
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = eP
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aJ
	jv = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(jv)
	jw = 50
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(jw)
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = dl
	if J == eP {
		dm = dl
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	jx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = jx & 4194824
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if eQ <= 0 {
		dm = dl
		goto F
	}
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eR
	dm = eR
F:
	jy = *(*int32)(unsafe.Add(a, uint32(g)))
	eS = *(*int32)(unsafe.Add(a, uint32(jy)+140))
	b9 = base.B2i32(dm <= eS)
	aB = eS
	goto bu
bv:
	if b9 != 0 {
		cb = b9
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aB
	ca = A + 16
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1644(m, g, 16966677, ca)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		i = c
		j = f
		k = ca
		l = aB
		n = C
		o = t
		p = w
		q = z
		r = e
		s = 19
		goto a
	}
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = z
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2190(m, g, w)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = c
		j = f
		k = cb
		l = aB
		n = C
		o = t
		p = w
		q = z
		r = e
		s = 20
		goto a
	}
	goto bD
bF:
	cc = eT
	goto bG
bH:
	if cc != 0 {
		eU = cc
		goto bL
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	cd = jI
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1583(m, cd, ah)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		i = c
		j = f
		k = cd
		l = ah
		n = C
		o = t
		p = w
		q = z
		r = e
		s = 21
		goto a
	}
	goto bK
bM:
	ce = 0
	eV = base.B2i32(z == ce)
	if z == ce {
		aC = eV
		ai = ah
		K = C
		L = t
		G = ce
		Z = z
		goto b
	}
	dn = eV
	do = ce
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1783(m, e, z)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		i = c
		j = f
		k = dn
		l = ah
		n = C
		o = t
		p = do
		q = z
		r = e
		s = 22
		goto a
	}
	goto bP
bQ:
	jP = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = jP
	goto bR
bS:
	m.StepsLeft = b - 1
	jR = Fn1603(m, cf, 52)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = c
		j = f
		k = cf
		l = ai
		n = K
		o = L
		p = G
		q = Z
		r = e
		s = 23
		goto a
	}
	x = jR
	goto bT
bU:
	cg = cf
	goto bV
bW:
	if cg != 0 {
		aE = f
		dq = cg
		ck = Z
		goto b0
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(x))) = aK
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = aK
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = eW
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aK
	jV = 65535
	*(*uint16)(unsafe.Add(a, uint32(x)+34)) = uint16(jV)
	jW = 173
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(jW)
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dp
	if f == eW {
		aD = dp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	jX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = jX & 4194824
	eX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eX <= 0 {
		aD = dp
		goto G
	}
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = eY
	aD = eY
G:
	jY = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = *(*int32)(unsafe.Add(a, uint32(jY)+140))
	eZ = base.B2i32(aD <= a9)
	if aD <= a9 {
		ba = eZ
		bb = aD
		bc = a9
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	ch = eZ
	ci = aD
	cj = a9
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1644(m, g, 16966677, A)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		i = c
		j = ch
		k = ci
		l = x
		n = K
		o = L
		p = G
		q = cj
		r = e
		s = 24
		goto a
	}
	goto bZ
b1:
	if aE == 0 {
		ba = aE
		bb = dq
		bc = ck
		goto k
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = j3
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1583(m, cl, aE)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		i = c
		j = aE
		k = cl
		l = x
		n = K
		o = L
		p = G
		q = ck
		r = e
		s = 25
		goto a
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	j7 = Fn2150(m, g, 54, c, x)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		i = c
		j = ba
		k = bb
		l = x
		n = K
		o = L
		p = G
		q = bc
		r = e
		s = 26
		goto a
	}
	dr = j7
	goto b6
b7:
	m.StepsLeft = b - 1
	ka = Fn2187(m, g, dr, G)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		i = dr
		j = ba
		k = bb
		l = x
		n = K
		o = L
		p = G
		q = bc
		r = e
		s = 27
		goto a
	}
	e0 = ka
	goto b8
b9:
	m.G0 = A + 80
	m.StepsLeft = b
	return e1
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, io, ip, iq, ir, is, r, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, ae, i, h, by, g, d, S, bz int32
	var j, fq, ct, dC, fr, ap, fs, aG, n, iK, iL, iM, iN, iO, iP, iQ int32
	var k, iR, ft, iS, iT, fu, fv, dD, iU, fw, dE, bA, iV, dF, aH, aV int32
	var bB, f, iW, iX, bC, iY, fx, iZ, fy, i0, i1, cu, i2, fz, cv, i3 int32
	var i4, fA, i5, cw, i6, fB, dG, dH, i7, fC, fD, dI, dJ, dK, i8, e int32
	var fE, c, i9, fF, dL, dM, fG, fH, ja, cx, V, W, q, jb, fI, jc int32
	var jd, je, jf, cy, jg, cz, jh, dN, dO, fJ, cA, ji, bD, cB, O, Q int32
	var jj, fK, jk, jl, jm, dP, jn, fL, jo, dQ, l, jp, dR, dS, bE, aI int32
	var jq, jr, fM, fN, js, jt, ju, bF, aq, fO, dT, fP, jv, jw, fQ, jx int32
	var fR, jy, jz, fS, bG, fT, fU, fV, jA, fW, dU, jB, X, Y, bH, Z int32
	var aW, jC, fX, jD, jE, jF, cC, jG, fY, fZ, jH, jI, cD, jJ, jK, cE int32
	var jL, jM, jN, aX, jO, jP, jQ, jR, cF, jS, jT, jU, af, jV, jW, jX int32
	var cG, jY, jZ, j0, dV, j1, j2, j3, dW, j4, j5, j6, aY, f0, f1, f2 int32
	var cH, j7, j8, cI, j9, ka, kb, cJ, kc, f3, cK, cL, kd, f4, f5, f6 int32
	var f7, f8, ke, f9, dX, dY, dZ, d0, d1, kf, ga, gb, gc, gd, d2, kg int32
	var kh, ge, gf, d3, d4, d5, gg, cM, bI, ki, gh, kj, gi, kk, kl, gj int32
	var d6, gk, gl, d7, gm, gn, gp, gq, d8, d9, gr, gs, gt, gu, ea, eb int32
	var ec, ed, km, kn, gv, cN, bJ, ee, cO, aZ, bK, ko, a0, kp, gw, ef int32
	var eg, gx, kq, kr, gy, eh, gz, ei, ks, gA, ej, kt, ku, bL, bM, bN int32
	var kv, gB, kw, kx, ky, cP, kz, gC, gD, kA, gE, gF, gG, cQ, ek, cR int32
	var kB, kC, kD, cS, kE, gH, gI, gJ, gK, kF, gL, cT, cU, cV, cW, kG int32
	var bO, bP, R, el, kH, gM, gN, gO, cX, bQ, ar, aJ, kI, kJ, gP, gQ int32
	var kK, kL, kM, bR, as, gR, em, gS, kN, kO, gT, kP, gU, kQ, kR, gV int32
	var a1, kS, gW, en, gX, gY, gZ, g0, g1, eo, ep, g2, eq, er, kT, kU int32
	var bS, cY, es, bT, bU, bV, bW, bX, kV, g3, g4, cZ, bY, g5, g6, bZ int32
	var c0, b0, kW, kX, a2, kY, kZ, k0, g7, g8, et, eu, ev, ew, k1, c1 int32
	var c2, b1, c3, a3, b2, c4, c5, c6, c7, c8, k2, g9, ha, at, ag, au int32
	var av, T, U, ex, o, b3, aw, ah, k3, c9, k4, hb, da, k5, hc, db int32
	var dc, k6, k7, hd, k8, k9, a4, b4, la, he, lb, lc, ld, dd, le, hf int32
	var de, lf, lg, lh, b5, li, lj, hg, df, ey, dg, lk, hh, hi, ll, hj int32
	var ez, eA, eB, lm, eC, b6, b7, b8, ln, ai, aa, eD, hk, hl, hm, eE int32
	var hn, b9, ho, dh, hp, eF, hq, hr, eG, di, hs, ht, hu, hv, hw, hx int32
	var lo, hy, aj, lp, dj, dk, lq, lr, hz, dl, ls, lt, lu, hA, lv, lw int32
	var dm, lx, ak, ly, lz, lA, hB, hC, hD, eH, hE, lB, hF, eI, lC, lD int32
	var lE, dn, hG, eJ, hH, hI, hJ, lF, lG, eK, eL, eM, hK, hL, lH, ca int32
	var eN, cb, cc, cd, ce, lI, lJ, hM, hN, eO, lK, lL, eP, hO, hP, ab int32
	var aK, al, a5, ac, am, a6, a7, ax, a8, a9, an, ay, ba, az, aA, aB int32
	var aC, lM, hQ, hR, hS, hT, bb, cf, aL, hU, eQ, hV, cg, eR, lN, hW int32
	var do, ch, lO, hX, hY, ci, hZ, h0, h1, h2, cj, aM, bc, lP, lQ, aN int32
	var lR, h3, lS, lT, lU, lV, lW, lX, h4, h5, eS, h6, h7, h8, lY, h9 int32
	var ia, eT, eU, eV, eW, lZ, dp, ib, ic, id, aO, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, aP, bn, bo, bp, aQ, bq, br, l9, ma, mb, mc int32
	var md, eX, eY, eZ, e0, e1, e2, e3, e4, dq, e5, e6, dr, e7, e8, e9 int32
	var fa, fb, fc, me, mf, mg, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, mh, mi, mj, mk, ml, mm, K, mn int32
	var mo, mp int32
	var ie, mq, mr, ig, ih, ck, ii, fd, p, ao, fe, P, ff, aR, aS, fg int64
	var ds, dt, aT, aU, du, dv, dw, dx, ij, ik, fh, fi, bs, cl, cm, il int64
	var dy, im, fj, cn, co, dz, dA, bt, bu, dB, in, aD, bv, fk, fl, fm int64
	var fn, cp, cq, cr, cs, aE, aF, bw, bx, fo, fp, L, N int64
	_, _, _, _ = jw, j2, j5, kO
	ad = 0
	ie = 0
	io = m.G1
	if io == 2 {
		goto w
	}
	ae = l0
	i = l1
	h = l2
	by = l3
	g = l4
	d = l5
	S = l6
	bz = l7
	j = l8
	fq = ad
	ct = ad
	dC = ad
	fr = ad
	ap = ad
	fs = ad
	aG = ad
	n = ad
	ig = ie
	ih = ie
x:
	iK = m.G1
	if iK == 2 {
		goto y
	}
	k = ad
z:
	iR = m.G1
	if iR == 0 {
		goto A
	}
	dF = bz
	aH = fq
	aV = dC
	bB = fr
	f = fs
	fd = ig
	p = ih
B:
	iW = m.G1
	if iW == 0 {
		goto C
	}
	bC = dF
	ao = fd
D:
	iY = m.G1
	if bC != 0 {
		goto E
	}
	fx = 1
F:
	if fx != 0 {
		goto G
	}
	cv = bC
H:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	cw = aV
J:
	i6 = m.G1
	if cw != 0 {
		goto K
	}
	fB = 1
L:
	if fB == 0 {
		e = ae
		fE = cv
		c = cw
		P = ao
		goto M
	}
	dG = cv
	dH = cw
N:
	i7 = m.G1
	if i7 == 0 {
		goto O
	}
	fD = ae
P:
	dI = fD
	dJ = dG
	dK = dH
	fe = ao
k:
	i8 = m.G1
	if i8 == 0 {
		goto Q
	}
	e = dI
	fE = dJ
	c = dK
	P = fe
M:
	i9 = m.G1
	if i9 == 0 {
		goto R
	}
	cx = by
	V = fE
	W = ct
	q = bB
S:
	jb = m.G1
	if cx != 0 {
		goto T
	}
	fI = 1
U:
	if fI != 0 {
		goto V
	}
W:
	je = m.G1
	if je == 0 {
		goto X
	}
	cy = cx
Y:
	jg = m.G1
	if jg == 0 {
		goto Z
	}
	cz = cy
aa:
	jh = m.G1
	if jh == 0 {
		goto ab
	}
	bD = cz
	cB = aH
	O = ap
	Q = aG
ac:
	jj = m.G1
	if g != 0 {
		goto ad
	}
	fK = 1
ae:
	if jj|fK != 0 {
		goto af
	}
	ga = bD
	gb = S
	gc = V
	gd = cB
	d2 = W
	bs = P
	cl = p
ag:
	kg = m.G1
	if kg == 0 {
		goto ah
	}
	cN = ga
	bJ = gb
	ee = gc
	cO = gd
	aZ = d2
	bK = n
ai:
	ko = m.G1
	if ko == 0 {
		goto aj
	}
	bL = cN
	bM = ee
	bN = cO
ak:
	kv = m.G1
	if bL != 0 {
		goto al
	}
	gB = 1
am:
	if gB != 0 {
		goto an
	}
	gD = bL
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	cQ = gD
	ek = bM
	cR = aZ
	cm = bs
aq:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(k == 10) != 0 {
		goto ar
	}
	cS = ek
as:
	kE = m.G1
	if cS != 0 {
		goto at
	}
	gH = 1
au:
	if gH == 0 {
		bO = cQ
		bP = cS
		R = bN
		el = cR
		im = cm
		goto av
	}
	gI = cQ
	gJ = cS
	gK = cR
	il = cm
aw:
	kF = m.G1
	if kF != 0 {
		goto ax
	}
	gL = 7
ay:
	cT = gI
	cU = gL
	cV = bN
	cW = gK
	dy = il
l:
	kG = m.G1
	if kG == 0 {
		goto az
	}
	bO = cT
	bP = cU
	R = cV
	el = cW
	im = dy
av:
	kH = m.G1
	if kH == 0 {
		goto aA
	}
	gX = bJ
	gY = R
	gZ = el
	g0 = bK
aB:
	g1 = bO
	eo = gX
	ep = bP
	g2 = gY
	eq = gZ
	er = g0
	fj = im
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	bS = g1
	cY = eo
	es = ep
	bT = g2
	bU = eq
	bV = O
	bW = Q
	bX = er
	cn = fj
	co = cl
aE:
	kV = m.G1
	if kV == 0 {
		goto aF
	}
	cZ = h
	bY = cY
	g5 = es
aG:
	g6 = i
	bZ = g5
	c0 = bT
	b0 = q
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto aI
	}
	a2 = g6
aJ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(k == 11) != 0 {
		goto aK
	}
aL:
	k0 = m.G1
	if k0 == 0 {
		goto aM
	}
	eu = bZ
	ev = c0
	ew = b0
aN:
	k1 = m.G1
	if k1 == 0 {
		aO = e
		bd = a2
		be = cZ
		bf = bS
		bg = g
		bh = d
		bi = bY
		bj = eu
		bk = j
		bl = ev
		bm = bU
		aP = c
		bn = k
		bo = ew
		bp = bV
		aQ = f
		bq = bW
		br = bX
		bw = cn
		bx = co
		goto g
	}
	c1 = a2
	c2 = cZ
	b1 = bS
	c3 = bY
	a3 = eu
	b2 = ev
	c4 = bU
	c5 = ew
	c6 = bV
	c7 = bW
	c8 = bX
	dz = cn
	dA = co
h:
	k2 = m.G1
	if k2 == 0 {
		goto aO
	}
	ha = c4
aP:
	at = c1
	ag = c2
	au = b1
	av = c3
	T = a3
	U = b2
	ex = ha
	o = c5
	b3 = c6
	aw = c7
	ah = c8
	bt = dz
	bu = dA
m:
	k3 = m.G1
	if k3 != 0 {
		goto aQ
	}
	c9 = base.B2i32(T == 0)
aR:
	k4 = m.G1
	if k4 == 0 {
		goto aS
	}
	da = c9
aT:
	k5 = m.G1
	if k5 == 0 {
		goto aU
	}
	db = da
	dc = b3
aV:
	k6 = m.G1
	if k6 == 0 {
		goto aW
	}
	a4 = db
	b4 = dc
	aD = bt
	bv = bu
aX:
	la = m.G1
	if b4 != 0 {
		goto aY
	}
	he = 1
aZ:
	if he != 0 {
		goto a0
	}
	de = b4
a1:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(k == 13) != 0 {
		goto a2
	}
	b5 = a4
a3:
	li = m.G1
	if li != 0 {
		goto a4
	}
	if b5 == 0 {
		ez = b5
		eA = de
		eB = ah
		fm = aD
		fn = bv
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
	*(*uint32)(unsafe.Add(a, uint32(c)+160)) = uint32(aD)
	lj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hg = lj
a5:
	df = b5
	ey = de
	fk = aD
	fl = bv
	dg = hg
a6:
	lk = m.G1
	if lk == 0 {
		goto a7
	}
	ez = df
	eA = ey
	eB = dg
	fm = fk
	fn = fl
n:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
a9:
	eC = au
	b6 = ez
	b7 = eA
	b8 = eB
	cp = fm
	cq = fn
o:
	ln = m.G1
	if ln == 0 {
		goto ba
	}
	dj = eC
	dk = av
bb:
	lq = m.G1
	if lq == 0 {
		goto bc
	}
	dl = dj
bd:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(k == 14) != 0 {
		goto be
	}
bf:
	lu = m.G1
	if lu == 0 {
		eN = dl
		cb = dk
		cc = b6
		cd = b7
		ce = b8
		cr = cp
		cs = cq
		goto p
	}
	hA = dl
bg:
	lv = m.G1
	if lv == 0 {
		goto bh
	}
bi:
	eN = hA
	cb = dk
	cc = b6
	cd = b7
	ce = b8
	cr = cp
	cs = cq
p:
	lI = m.G1
	if lI == 0 {
		goto bj
	}
	hO = eN
	hP = U
bk:
	ab = e
	aK = at
	al = ag
	a5 = hO
	ac = g
	am = d
	a6 = cb
	a7 = T
	ax = j
	a8 = hP
	a9 = cc
	an = c
	ay = k
	ba = o
	az = cd
	aA = f
	aB = aw
	aC = ce
	aE = cr
	aF = cs
c:
	lM = m.G1
	if lM == 0 {
		goto bl
	}
	hS = aK
	hT = a5
	bb = a9
	cf = aB
bm:
	aL = hS
	hU = hT
	eQ = a6
	hV = a7
	cg = a8
	eR = ba
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = m.G1
	if lN == 0 {
		goto bo
	}
	do = hU
	ch = hV
bp:
	lO = m.G1
	if lO == 0 {
		goto bq
	}
	ci = do
	hZ = eQ
	h0 = cg
	h1 = eR
br:
	h2 = hZ
	cj = ch
	aM = h0
	bc = h1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = m.G1
	if lP == 0 {
		goto bt
	}
	aN = h2
bu:
	lR = m.G1
	if ac != 0 {
		goto bv
	}
	h3 = 1
bw:
	if h3 != 0 {
		goto bx
	}
by:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(ay == 16) != 0 {
		goto bz
	}
q:
	lX = m.G1
	if lX == 0 {
		goto bA
	}
	h6 = cj
	h7 = aM
	h8 = bc
bB:
	lY = m.G1
	if lY != 0 {
		goto bC
	}
	h9 = ci
bD:
	ia = ci
	eT = aN
	eU = h6
	eV = h9
	eW = h8
bE:
	lZ = m.G1
	if lZ == 0 {
		goto bF
	}
	ic = aL
	id = ia
bG:
	aO = ab
	bd = ic
	be = al
	bf = id
	bg = ac
	bh = am
	bi = eT
	bj = eU
	bk = ax
	bl = eV
	bm = bb
	aP = an
	bn = ay
	bo = eW
	bp = az
	aQ = aA
	bq = cf
	br = aC
	bw = aE
	bx = aF
g:
	l9 = m.G1
	if l9 == 0 {
		goto bH
	}
bI:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(bn == 17) != 0 {
		goto bJ
	}
bK:
	md = m.G1
	if md == 0 {
		goto bL
	}
	eX = aO
	eY = bd
	eZ = be
	e0 = bf
	e1 = bg
	e2 = bh
	e3 = bi
	e4 = bj
	dq = bk
	e5 = bl
	e6 = bm
	dr = aP
	e7 = bn
	e8 = bo
	e9 = bp
	fa = aQ
	fb = bq
	fc = br
	fo = bw
	fp = bx
r:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(e7 == 18) != 0 {
		goto bM
	}
bN:
	mg = m.G1
	if mg == 0 {
		goto bO
	}
bP:
	m.StepsLeft = b
	return
w:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 84
	is = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(r)))
	iu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(r)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(r)+24))
	iz = *(*int32)(unsafe.Add(a, uint32(r)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(r)+36))
	iC = *(*int32)(unsafe.Add(a, uint32(r)+40))
	iD = *(*int32)(unsafe.Add(a, uint32(r)+44))
	mq = *(*int64)(unsafe.Add(a, uint32(r)+48))
	iE = *(*int32)(unsafe.Add(a, uint32(r)+56))
	iF = *(*int32)(unsafe.Add(a, uint32(r)+60))
	iG = *(*int32)(unsafe.Add(a, uint32(r)+64))
	mr = *(*int64)(unsafe.Add(a, uint32(r)+68))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+76))
	iI = *(*int32)(unsafe.Add(a, uint32(r)+80))
	iJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = it
	i = iJ
	h = iu
	by = iv
	g = iw
	d = ix
	S = iy
	bz = iz
	j = iA
	fq = iB
	ct = iC
	dC = iD
	fr = iE
	ap = iF
	fs = iG
	aG = iH
	n = iI
	ig = mq
	ih = mr
	goto x
a:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = J
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(K)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = I
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 84
	m.StepsLeft = b
	return
y:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	k = iQ
	goto z
A:
	ft = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	if ft != 0 {
		dE = dC
		bA = 0
		goto s
	}
	if S < 0 {
		goto bQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S*12+i)+36))
	iU = base.B2i32(dD < bz)
	if dD < bz {
		goto bR
	}
	fw = bz
bS:
	dE = iU
	bA = fw
s:
	ck = 2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = ck << 1
	iV = base.B2i32(ck < base.I64_extend_i32_s(bA))
	if ck < base.I64_extend_i32_s(bA) {
		ck = ii
		goto bT
	}
	dF = iV
	aH = bA
	aV = dE
	bB = ft
	f = ae + 44
	fd = ii
	p = ck
	goto B
bQ:
	iS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	iT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fu = 0
	fv = base.B2i32(iT != fu)
	dE = fv
	bA = iS + fv&base.B2i32(h&64 == fu)
	goto s
bR:
	fw = dD
	goto bS
C:
	if bB != 0 {
		dI = ae
		dJ = dF
		dK = aV
		fe = fd
		goto k
	}
	iX = *(*int32)(unsafe.Add(a, _consts[13]))
	bC = iX
	ao = p*104 + p<<2 + 80
	goto D
E:
	fx = iY
	goto F
G:
	iZ = m.G1
	fy = 0
	if base.B2i32(iZ == fy)|base.B2i32(k == fy) != 0 {
		goto bU
	}
	cu = bC
bV:
	i2 = m.G1
	if cu != 0 {
		goto bW
	}
	fz = 1
bX:
	if fz == 0 {
		dG = cu
		dH = aV
		goto N
	}
	cv = cu
	goto H
bU:
	m.StepsLeft = b - 1
	i0 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		s = ae
		t = i
		u = h
		v = by
		w = g
		x = d
		y = S
		z = bC
		A = j
		B = aH
		C = ct
		D = aV
		E = bB
		F = ap
		G = f
		H = aG
		I = n
		L = ao
		N = p
		J = 0
		goto a
	}
	cu = i0
	goto bV
bW:
	fz = i2
	goto bX
I:
	m.StepsLeft = b - 1
	i4 = Fn1588(m, ao)
	a = m.M
	b = m.StepsLeft
	fA = 1
	i5 = m.G1
	if i5 == fA {
		s = ae
		t = i
		u = h
		v = by
		w = g
		x = d
		y = S
		z = cv
		A = j
		B = aH
		C = ct
		D = aV
		E = bB
		F = ap
		G = f
		H = aG
		I = n
		L = ao
		N = p
		J = fA
		goto a
	}
	cw = i4
	goto J
K:
	fB = i6
	goto L
O:
	fC = base.B2i32(ao <= 0)
	if ao <= 0 {
		dI = fC
		dJ = dG
		dK = dH
		fe = ao
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	fD = fC
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b
	return
R:
	fF = base.I32_wrap_i64(P)
	if fF != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1220
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	dL = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	dM = 1
	fG = int32(uint32(h)>>(uint(dM)%32)) & dM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fG
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by
	fH = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fH + dL*104
	ja = int32(uint32(h)>>4) & dM
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ja)
	cx = h & 32
	V = dL
	W = fG
	q = fH
	goto S
bY:
	base.MemoryFill(m, c, int32(0), fF)
	goto bZ
T:
	fI = jb
	goto U
V:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(k == 2) != 0 {
		goto b0
	}
b1:
	goto W
b0:
	m.StepsLeft = b - 1
	Fn2842(m, f, c)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		s = e
		t = i
		u = h
		v = cx
		w = g
		x = d
		y = S
		z = V
		A = j
		B = aH
		C = W
		D = c
		E = q
		F = ap
		G = f
		H = aG
		I = n
		L = P
		N = p
		J = 2
		goto a
	}
	goto b1
X:
	jf = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = jf
	goto Y
Z:
	if cy != 0 {
		eX = e
		eY = i
		eZ = h
		e0 = cy
		e1 = g
		e2 = d
		e3 = S
		e4 = V
		dq = j
		e5 = aH
		e6 = W
		dr = c
		e7 = k
		e8 = q
		e9 = ap
		fa = f
		fb = aG
		fc = n
		fo = P
		fp = p
		goto r
	}
	cz = base.B2i32(0 <= S)
	goto aa
ab:
	if cz != 0 {
		bS = cz
		cY = S
		es = V
		bT = aH
		bU = W
		bV = ap
		bW = aG
		bX = n
		cn = P
		co = p
		goto aE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dO = 0
	fJ = h & 64
	if fJ != 0 {
		ab = e
		aK = i
		al = h
		a5 = fJ
		ac = g
		am = d
		a6 = S
		a7 = V
		ax = j
		a8 = dO
		a9 = W
		an = c
		ay = k
		ba = q
		az = ap
		aA = f
		aB = dN
		aC = n
		aE = P
		aF = p
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ji = base.B2i32(cA == 0)
	if cA == 0 {
		ab = e
		aK = i
		al = h
		a5 = ji
		ac = g
		am = d
		a6 = S
		a7 = V
		ax = j
		a8 = dO
		a9 = W
		an = c
		ay = k
		ba = q
		az = cA
		aA = f
		aB = dN
		aC = n
		aE = P
		aF = p
		goto c
	}
	bD = h & 8
	cB = dO
	O = cA
	Q = dN
	goto ac
ad:
	fK = bD
	goto ae
af:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(k == 3) != 0 {
		goto b2
	}
	dP = bD
b3:
	jn = m.G1
	if jn == 0 {
		goto b4
	}
	dQ = dP
	l = S
b5:
	jp = m.G1
	if jp == 0 {
		goto b6
	}
	X = dQ
	Y = l
	bH = V
	Z = cB
	aW = W
b7:
	jC = m.G1
	if bH != 0 {
		goto b8
	}
	fX = 1
b9:
	if fX != 0 {
		goto ca
	}
	fZ = bH
cb:
	jH = m.G1
	if jH == 0 {
		goto cc
	}
	cD = fZ
cd:
	jJ = m.G1
	if jJ == 0 {
		goto ce
	}
	cE = cD
cf:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 5) != 0 {
		goto cg
	}
	aX = cE
ch:
	jO = m.G1
	if jO == 0 {
		goto ci
	}
	cF = aW
	aT = P
	aU = p
cj:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(k == 6) != 0 {
		goto ck
	}
	af = aX
cl:
	jV = m.G1
	if jV == 0 {
		goto cm
	}
	cG = cF
cn:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(k == 7) != 0 {
		goto co
	}
	dV = cG
cp:
	j1 = m.G1
	if j1 == 0 {
		goto cq
	}
	f2 = af
	cH = dV
	du = aT
	dv = aU
cr:
	j7 = m.G1
	if j7 == 0 {
		goto cs
	}
	cI = f2
ct:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(k == 8) != 0 {
		goto cu
	}
	cJ = cI
cv:
	kc = m.G1
	if cJ != 0 {
		goto cw
	}
	f3 = 1
cx:
	if f3 == 0 {
		c1 = i
		c2 = h
		b1 = X
		c3 = Y
		a3 = cJ
		b2 = Z
		c4 = cH
		c5 = q
		c6 = O
		c7 = Q
		c8 = n
		dz = du
		dA = dv
		goto h
	}
	cK = cJ
	cL = cH
	dw = du
	dx = dv
i:
	kd = m.G1
	if kd == 0 {
		goto cy
	}
cz:
	f4 = X
	f5 = Y
	f6 = cK
	f7 = Z
	f8 = cL
	ij = dw
	ik = dx
cA:
	ke = m.G1
	if ke != 0 {
		goto cB
	}
	f9 = 0
cC:
	dX = f4
	dY = f5
	dZ = f7
	d0 = f8
	fh = ij
	fi = ik
	d1 = f9
cD:
	kf = m.G1
	if kf == 0 {
		goto cE
	}
	ga = dX
	gb = dY
	gc = d1
	gd = dZ
	d2 = d0
	bs = fh
	cl = fi
	goto ag
b2:
	m.StepsLeft = b - 1
	jl = Fn2853(m, O, g, d)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		s = e
		t = i
		u = h
		v = bD
		w = g
		x = d
		y = S
		z = V
		A = j
		B = cB
		C = W
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = P
		N = p
		J = 3
		goto a
	}
	dP = jl
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dP
	fL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	dQ = fL
	l = jo
	goto b5
b6:
	if l == 0 {
		goto cF
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bE == 0 {
		goto cG
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if jq == 1 {
		goto cH
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	bF = aI + (bE ^ -1)
	aq = ju + bF<<1
	if aq <= 127 {
		goto cI
	}
	if 16384 <= uint32(aq) {
		goto cJ
	}
	if bF != 0 {
		goto cK
	}
cL:
	jx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fR = l + jx
	jy = aq & 127
	*(*uint8)(unsafe.Add(a, uint32(fR)+1)) = uint8(jy)
	jz = int32(uint32(aq)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(jz)
	fS = 2
cM:
	bG = aI + fS - 1
d:
	fT = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+24)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
cG:
	fU = 40
	fV = l + fU
	jA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fW = jA - dS - fU
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if dU != 0 {
		dX = fV
		dY = fW
		dZ = dS
		d0 = dU
		fh = P
		fi = p
		d1 = 0
		goto cD
	}
	jB = *(*int32)(unsafe.Add(a, _consts[13]))
	X = fV
	Y = fW
	bH = jB
	Z = dS
	aW = dU
	goto b7
cF:
	dR = 0
	f4 = dR
	f5 = dR
	f6 = V
	f7 = dR
	f8 = W
	ij = P
	ik = p
	goto cA
cH:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if jr == 0 {
		bG = aI
		goto d
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+l))) = uint8(fM)
	fN = aI + 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	if js != fM {
		jt = 0
		*(*uint8)(unsafe.Add(a, uint32(fN+l))) = uint8(jt)
		bG = aI + 2
		goto d
	}
	bG = fN
	goto d
cI:
	*(*uint8)(unsafe.Add(a, uint32(bE+l))) = uint8(aq)
	bG = aI
	goto d
cJ:
	if uint32(aq) < 268435456 {
		goto cN
	}
	fO = 5
cO:
	if uint32(aq) < 2097152 {
		goto cP
	}
	dT = fO
cQ:
	if bF != 0 {
		goto cR
	}
cS:
	jv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	jw = Fn1999(m, l+jv, base.I64_extend_i32_u(aq))
	a = m.M
	b = m.StepsLeft
	fS = dT
	goto cM
cN:
	fO = 4
	goto cO
cP:
	dT = 3
	goto cQ
cR:
	fP = bE + l
	base.MemoryCopy(m, fP+dT, fP+1, bF)
	goto cS
cK:
	fQ = bE + l
	base.MemoryCopy(m, fQ+2, fQ+1, bF)
	goto cL
b8:
	fX = jC
	goto b9
ca:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(k == 4) != 0 {
		goto cT
	}
	cC = bH
cU:
	jG = m.G1
	if cC != 0 {
		goto cV
	}
	fY = 1
cW:
	if fY == 0 {
		cK = cC
		cL = aW
		dw = P
		dx = p
		goto i
	}
	fZ = cC
	goto cb
cT:
	m.StepsLeft = b - 1
	jE = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = bH
		A = j
		B = Z
		C = aW
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = P
		N = p
		J = 4
		goto a
	}
	cC = jE
	goto cU
cV:
	fY = jG
	goto cW
cc:
	jI = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = base.B2i32(jI == 0)
	goto cd
ce:
	if cD != 0 {
		f2 = cD
		cH = aW
		du = P
		dv = p
		goto cr
	}
	jK = *(*int32)(unsafe.Add(a, _consts[14]))
	cE = jK
	goto cf
cg:
	m.StepsLeft = b - 1
	jM = m.T0[cE].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = cE
		A = j
		B = Z
		C = aW
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = P
		N = p
		J = 5
		goto a
	}
	aX = jM
	goto ch
ci:
	jP = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(jP) <= 11 {
		goto cX
	}
cY:
	ff = *(*int64)(unsafe.Add(a, _consts[16]))
	if ff <= 0 {
		ds = ff
		dt = p
		goto j
	}
	aR = base.I64_extend_i32_s(aX)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[3])))
	if ff-aR <= aS {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	ds = aS
	dt = aR
j:
	jR = *(*int32)(unsafe.Add(a, _consts[18]))
	cF = jR
	aT = ds
	aU = dt
	goto cj
cX:
	*(*int32)(unsafe.Add(a, _consts[15])) = 12
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, _consts[17])) = 1
	fg = *(*int64)(unsafe.Add(a, _consts[19]))
	if fg == 0 {
		ds = aS
		dt = aR
		goto j
	}
	jQ = base.B2i32(aS < fg-aR)
	if aS < fg-aR {
		ds = aS
		dt = aR
		goto j
	}
	cK = aX
	cL = jQ
	dw = aS
	dx = aR
	goto i
ck:
	m.StepsLeft = b - 1
	jT = m.T0[cF].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = aX
		A = j
		B = Z
		C = cF
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = aT
		N = aU
		J = 6
		goto a
	}
	af = jT
	goto cl
cm:
	jW = base.B2i32(af == 0)
	if af == 0 {
		cK = af
		cL = jW
		dw = aT
		dx = aU
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = jX
	goto cn
co:
	m.StepsLeft = b - 1
	jZ = m.T0[cG].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = af
		A = j
		B = Z
		C = cG
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = aT
		N = aU
		J = 7
		goto a
	}
	dV = jZ
	goto cp
cq:
	j2 = 18703064
	j3 = *(*int32)(unsafe.Add(a, _consts[3]))
	dW = j3 + dV
	*(*int32)(unsafe.Add(a, _consts[3])) = dW
	j4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(j4) < uint32(dW) {
		goto c0
	}
c1:
	j5 = 18703100
	j6 = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = j6 + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = aY
	f0 = *(*int32)(unsafe.Add(a, _consts[21]))
	f1 = base.B2i32(uint32(aY) <= uint32(f0))
	if uint32(aY) <= uint32(f0) {
		c1 = i
		c2 = h
		b1 = X
		c3 = Y
		a3 = af
		b2 = Z
		c4 = aY
		c5 = q
		c6 = f1
		c7 = Q
		c8 = n
		dz = aT
		dA = aU
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aY
	c1 = i
	c2 = h
	b1 = X
	c3 = Y
	a3 = af
	b2 = Z
	c4 = aY
	c5 = q
	c6 = f1
	c7 = Q
	c8 = n
	dz = aT
	dA = aU
	goto h
c0:
	*(*int32)(unsafe.Add(a, _consts[20])) = dW
	goto c1
cs:
	j8 = *(*int32)(unsafe.Add(a, _consts[18]))
	cI = j8
	goto ct
cu:
	m.StepsLeft = b - 1
	ka = m.T0[cI].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = cI
		A = j
		B = Z
		C = cH
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = du
		N = dv
		J = 8
		goto a
	}
	cJ = ka
	goto cv
cw:
	f3 = kc
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto cz
cB:
	f9 = f6
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	at = i
	ag = h
	au = dX
	av = dY
	T = d1
	U = dZ
	ex = d0
	o = q
	b3 = O
	aw = Q
	ah = n
	bt = fh
	bu = fi
	goto m
ah:
	kh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if d <= 0 {
		goto c2
	}
	ge = d & 3
	gf = 13
	if 4 <= uint32(d) {
		goto c3
	}
	gm = d
	gn = gf
	gp = n
c4:
	gq = ge
	d8 = gm + g - 1
	d9 = gn
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	gs = d9 ^ (gr ^ d9<<3)
	gt = 1
	gu = gq - gt
	if gu != 0 {
		gq = gu
		d8 = d8 - gt
		d9 = gs
		goto c5
	}
	ea = gs
	eb = gr
	ec = gp
t:
	ed = 0
	km = *(*int32)(unsafe.Add(a, uint32(O)+20))
	kn = base.I32_rem_u_s(ea, kh)
	gv = *(*int32)(unsafe.Add(a, uint32(km+kn<<2)))
	cN = base.B2i32(gv == ed)
	bJ = ed
	ee = ed
	cO = gv
	aZ = eb
	bK = ec
	goto ai
c2:
	ea = 13
	eb = d2
	ec = n
	goto t
c3:
	d3 = g - 4
	d4 = d
	d5 = gf
	gg = d & 2147483644
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = d4 + d3
	bI = 3
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(cM+bI))))
	gh = ki ^ d5<<(uint(bI)%32) ^ d5
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cM+2))))
	gi = kj ^ gh<<(uint(bI)%32) ^ gh
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	gj = kl ^ gi<<(uint(bI)%32) ^ gi
	d6 = kk ^ gj<<(uint(bI)%32) ^ gj
	gk = 4
	gl = d4 - gk
	d7 = gg - gk
	if d7 != 0 {
		d4 = gl
		d5 = d6
		gg = d7
		goto c6
	}
	if ge == 0 {
		ea = d6
		eb = d7
		ec = d3
		goto t
	}
	gm = gl
	gn = d6
	gp = d3
	goto c4
aj:
	if cN != 0 {
		cT = cN
		cU = ee
		cV = cO
		cW = aZ
		dy = bs
		goto l
	}
	a0 = cO
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	gw = base.B2i32(d != kp)
	if gw == 0 {
		goto c8
	}
	gA = gw
c9:
	ej = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ej != 0 {
		a0 = ej
		goto c7
	}
	cT = gA
	cU = 0
	cV = ej
	cW = aZ
	dy = bs
	goto l
da:
	kt = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	ku = *(*int32)(unsafe.Add(a, _consts[13]))
	bL = ku
	bM = kt
	bN = a0
	goto ak
c8:
	if d != 0 {
		goto db
	}
dc:
	ei = 0
dd:
	ks = base.B2i32(ei == 0)
	if ei == 0 {
		goto da
	}
	gA = ks
	goto c9
db:
	ef = a0 + 40
	eg = g
	gx = d
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	gy = kq - kr
	if gy != 0 {
		ei = gy
		goto dd
	}
	eh = 1
	gz = gx - eh
	if gz != 0 {
		ef = ef + eh
		eg = eg + eh
		gx = gz
		goto de
	}
	goto dc
al:
	gB = kv
	goto am
an:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(k == 9) != 0 {
		goto df
	}
	cP = bL
dg:
	kz = m.G1
	if cP != 0 {
		goto dh
	}
	gC = 1
di:
	if gC == 0 {
		gI = cP
		gJ = bM
		gK = aZ
		il = bs
		goto aw
	}
	gD = cP
	goto ao
df:
	m.StepsLeft = b - 1
	kx = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		s = e
		t = i
		u = h
		v = bL
		w = g
		x = d
		y = bJ
		z = bM
		A = j
		B = bN
		C = aZ
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = bK
		L = bs
		N = cl
		J = 9
		goto a
	}
	cP = kx
	goto dg
dh:
	gC = kz
	goto di
ap:
	gE = d + 40
	gF = bM - gE
	gG = gF + 22
	cQ = gF
	ek = gG
	cR = gE
	cm = base.I64_extend_i32_s(gG)
	goto aq
ar:
	m.StepsLeft = b - 1
	kC = Fn1588(m, cm)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		s = e
		t = i
		u = h
		v = cQ
		w = g
		x = d
		y = bJ
		z = ek
		A = j
		B = bN
		C = cR
		D = c
		E = q
		F = O
		G = f
		H = Q
		I = bK
		L = cm
		N = cl
		J = 10
		goto a
	}
	cS = kC
	goto as
at:
	gH = kE
	goto au
ax:
	gL = gJ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	g1 = cT
	eo = bJ
	ep = 0
	g2 = cV
	eq = cW
	er = bK
	fj = dy
	goto aC
aA:
	gM = bP + 12
	gN = 0
	gO = base.B2i32(bO == gN)
	if gO == gN {
		goto dj
	}
dk:
	cX = bP - d - 28
	bQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bQ == 0 {
		goto dl
	}
	if cX != 0 {
		goto dm
	}
	ar = R
dn:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(O)))
	if kI == 1 {
		goto do
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	bR = aJ + (bQ ^ -1)
	as = kM + bR<<1
	if as <= 127 {
		goto dp
	}
	if 16384 <= uint32(as) {
		goto dq
	}
	if bR != 0 {
		goto dr
	}
ds:
	kP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gU = ar + kP
	kQ = as & 127
	*(*uint8)(unsafe.Add(a, uint32(gU)+1)) = uint8(kQ)
	kR = int32(uint32(as)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(kR)
	gV = 2
dt:
	a1 = aJ + gV - 1
e:
	kS = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cX == 0 {
		goto du
	}
dv:
	en = a1 - kS
dw:
	*(*int32)(unsafe.Add(a, uint32(bP))) = gM
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	gX = bO + en
	gY = en
	gZ = cX
	g0 = gO
	goto aB
dj:
	base.MemoryCopy(m, gM, R+el, bO)
	goto dk
dl:
	en = 0
	goto dw
dm:
	ar = cX
	goto dn
do:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	if kJ == 0 {
		a1 = aJ
		goto e
	}
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+ar))) = uint8(gP)
	gQ = aJ + 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+25)))
	if kK != gP {
		kL = 0
		*(*uint8)(unsafe.Add(a, uint32(gQ+ar))) = uint8(kL)
		a1 = aJ + 2
		goto e
	}
	a1 = gQ
	goto e
dp:
	*(*uint8)(unsafe.Add(a, uint32(bQ+ar))) = uint8(as)
	a1 = aJ
	goto e
dq:
	if uint32(as) < 268435456 {
		goto dx
	}
	gR = 5
dy:
	if uint32(as) < 2097152 {
		goto dz
	}
	em = gR
dA:
	if bR != 0 {
		goto dB
	}
dC:
	kN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	kO = Fn1999(m, ar+kN, base.I64_extend_i32_u(as))
	a = m.M
	b = m.StepsLeft
	gV = em
	goto dt
dx:
	gR = 4
	goto dy
dz:
	em = 3
	goto dA
dB:
	gS = bQ + ar
	base.MemoryCopy(m, gS+em, gS+1, bR)
	goto dC
dr:
	gT = bQ + ar
	base.MemoryCopy(m, gT+2, gT+1, bR)
	goto ds
du:
	gW = 0
	*(*uint16)(unsafe.Add(a, uint32(R)+24)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gW
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a1
	goto dv
aD:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kU | 1
	at = i
	ag = h
	au = g
	av = eo
	T = ep
	U = d
	ex = eq
	o = q
	b3 = O
	aw = Q
	ah = er
	bt = fj
	bu = cl
	goto m
aF:
	if bT <= 0 {
		aO = e
		bd = i
		be = h
		bf = bS
		bg = g
		bh = d
		bi = cY
		bj = es
		bk = j
		bl = bT
		bm = bU
		aP = c
		bn = k
		bo = q
		bp = bV
		aQ = f
		bq = bW
		br = bX
		bw = cn
		bx = co
		goto g
	}
	g3 = 56
	g4 = cY * 12
	cZ = g4
	bY = g4 + i
	g5 = bT*g3 - g3
	goto aG
aI:
	kX = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	a2 = bZ + kX
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2862(m, e, a2, b0)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		s = e
		t = a2
		u = cZ
		v = bS
		w = g
		x = d
		y = bY
		z = bZ
		A = j
		B = c0
		C = bU
		D = c
		E = b0
		F = bV
		G = f
		H = bW
		I = bX
		L = cn
		N = co
		J = 11
		goto a
	}
	goto aL
aM:
	g7 = bZ - 56
	g8 = b0 + 104
	et = c0 - 1
	if et != 0 {
		g6 = a2
		bZ = g7
		c0 = et
		b0 = g8
		goto aH
	}
	eu = g7
	ev = et
	ew = g8
	goto aN
aO:
	g9 = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(a3))) = g9
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	ha = g9
	goto aP
aQ:
	c9 = ex
	goto aR
aS:
	if c9 != 0 {
		eN = au
		cb = av
		cc = c9
		cd = b3
		ce = ah
		cr = bt
		cs = bu
		goto p
	}
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hb
	da = base.B2i32(U == hb)
	goto aT
aU:
	if da != 0 {
		eC = au
		b6 = da
		b7 = b3
		b8 = ah
		cp = bt
		cq = bu
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+160))
	db = hc
	dc = base.B2i32(uint32(hc) < uint32(U))
	goto aV
aW:
	if dc == 0 {
		goto dD
	}
	if db != 0 {
		goto dE
	}
	hd = 64
dF:
	dB = base.I64_extend_i32_s(hd)
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = dB << 1
	if uint64(dB) < uint64(base.I64_extend_i32_u(U)) {
		dB = in
		goto dG
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[13]))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	a4 = k9
	b4 = k8
	aD = dB
	bv = in
	goto aX
dD:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	df = k7
	ey = dc
	fk = bt
	fl = bu
	dg = 0
	goto a6
dE:
	hd = db
	goto dF
aY:
	he = la
	goto aZ
a0:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(k == 12) != 0 {
		goto dH
	}
	dd = b4
dI:
	le = m.G1
	if dd != 0 {
		goto dJ
	}
	hf = 1
dK:
	if hf == 0 {
		ez = a4
		eA = dd
		eB = ah
		fm = aD
		fn = bv
		goto n
	}
	de = dd
	goto a1
dH:
	m.StepsLeft = b - 1
	lc = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		s = e
		t = at
		u = ag
		v = au
		w = g
		x = d
		y = av
		z = T
		A = j
		B = U
		C = a4
		D = c
		E = o
		F = b4
		G = f
		H = aw
		I = ah
		L = aD
		N = bv
		J = 12
		goto a
	}
	dd = lc
	goto dI
dJ:
	hf = le
	goto dK
a2:
	m.StepsLeft = b - 1
	lg = Fn1591(m, a4, aD)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		s = e
		t = at
		u = ag
		v = au
		w = g
		x = d
		y = av
		z = T
		A = j
		B = U
		C = a4
		D = c
		E = o
		F = de
		G = f
		H = aw
		I = ah
		L = aD
		N = bv
		J = 13
		goto a
	}
	b5 = lg
	goto a3
a4:
	hg = ah
	goto a5
a7:
	if U != 0 {
		goto dL
	}
	hi = df
dM:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hj = U + ll
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hj
	eC = hj
	b6 = hi
	b7 = ey
	b8 = dg
	cp = fk
	cq = fl
	goto o
dL:
	hh = df + dg
	base.MemoryCopy(m, hh, au, U)
	hi = hh
	goto dM
a8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = T
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	aa = c + 168
	eD = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	if 0 <= eD {
		goto dN
	}
	hk = 255
	hl = eD & hk
	hm = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	eE = hm & hk
	if 0 <= hm {
		goto dO
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(ai)+2)))
	b9 = (hn&127 | hl<<14) & 2080895
	if 0 <= hn {
		goto dP
	}
	ho = int32(*(*int8)(unsafe.Add(a, uint32(ai)+3)))
	dh = (eE<<14 | ho&127) & 2080895
	if 0 <= ho {
		goto dQ
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	eF = hp | b9<<14
	hq = base.I32_extend8_s(hp)
	if 0 <= hq {
		goto dR
	}
	hr = int32(*(*int8)(unsafe.Add(a, uint32(ai)+5)))
	eG = hr&255 | dh<<14
	di = dh | b9<<7
	if 0 <= hr {
		goto dS
	}
	hs = int32(*(*int8)(unsafe.Add(a, uint32(ai)+6)))
	ht = hs&255 | eF<<14
	if 0 <= hs {
		goto dT
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(ai)+7)))
	hw = hv&255 | eG<<14
	hx = ht & 2080895
	if 0 <= hv {
		goto dU
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	hy = 15
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(hw<<8&532709120|(lo|hx<<(uint(hy)%32))) | base.I64_extend_i32_u(int32(uint32(hq)>>3)&hy|di<<4)<<32
	aj = 9
b:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = base.I64_extend_i32_u(aj)
	lp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = lp
	dj = base.B2i32(ag&2 == 0)
	dk = aa
	goto bb
dN:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(eD) & 255
	aj = 1
	goto b
dO:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(hl<<7&16256 | eE)
	aj = 2
	goto b
dP:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(b9 | eE<<7&16256)
	aj = 3
	goto b
dQ:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(dh | b9<<7)
	aj = 4
	goto b
dR:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(eF|dh<<7) | base.I64_extend_i32_u(int32(uint32(b9)>>18))<<32
	aj = 5
	goto b
dS:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(eG|eF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(di)>>18))<<32
	aj = 6
	goto b
dT:
	hu = 7
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(ht&-266354561|eG<<(uint(hu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(di)>>11))<<32
	aj = hu
	goto b
dU:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(hw&-266354561|hx<<7) | base.I64_extend_i32_u(int32(uint32(di)>>4))<<32
	aj = 8
	goto b
bc:
	if dj != 0 {
		hA = dj
		goto bg
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hz = lr | 2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hz
	dl = hz
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2830(m, e, o)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		s = e
		t = at
		u = ag
		v = dl
		w = g
		x = d
		y = dk
		z = T
		A = j
		B = U
		C = b6
		D = c
		E = o
		F = b7
		G = f
		H = aw
		I = b8
		L = cp
		N = cq
		J = 14
		goto a
	}
	goto bf
bh:
	lw = m.G0
	dm = lw - 16
	m.G0 = dm
	lx = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if lx == 0 {
		goto dV
	}
dW:
	m.G0 = dm + 16
	goto bi
dV:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ly = *(*int32)(unsafe.Add(a, uint32(e)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+68))
	if lz == 1 {
		goto dX
	}
	lD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	dn = lE + ak
	hG = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	eJ = hG & 255
	if 0 <= hG {
		goto dY
	}
	hH = int32(*(*int8)(unsafe.Add(a, uint32(dn)+1)))
	hI = hH & 255
	if 0 <= hH {
		goto dZ
	}
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(dn)+2)))
	if 0 <= hJ {
		goto d0
	}
	m.StepsLeft = b - 1
	lF = Fn2821(m, dn, dm+8)
	a = m.M
	b = m.StepsLeft
	lG = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	eK = lF
	eL = lG & 2147483647
u:
	eM = eL
	hK = eK + ak
d1:
	hL = 1
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = int32(uint32(eM) >> (uint(hL) % 32))
	lH = eM & hL
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(lH)
	ca = hK
f:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_s(ca)
	goto dW
dX:
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = 1
	hB = *(*int32)(unsafe.Add(a, uint32(o)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	if hB < hD {
		goto d2
	}
	eH = hD
d3:
	if eH <= ak {
		goto d4
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hC)))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(hE+ak))))
	if lB != 0 {
		goto d5
	}
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(hF)
	eI = ak + hF
	if eH <= eI {
		goto v
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eI+hE))))
	if lC != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = 1
	ca = ak + 2
	goto f
d2:
	eH = hB
	goto d3
d4:
	ca = ak
	goto f
d5:
	ca = ak
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = 0
	ca = eI
	goto f
dY:
	eM = eJ
	hK = ak + 1
	goto d1
dZ:
	eK = 2
	eL = eJ<<7&16256 | hI
	goto u
d0:
	eK = 3
	eL = hI<<7&16256 | eJ<<14&2080768 | hJ
	goto u
bj:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	hM = 0
	hN = base.B2i32(lJ&2 == hM)
	if hN == hM {
		goto d6
	}
	eO = 1
	lK = *(*int32)(unsafe.Add(a, uint32(e)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+68))
	eP = base.B2i32(lL != eO)
	if eP == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1223
	hO = eP
	hP = eO
	goto bk
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1221
	ab = e
	aK = at
	al = ag
	a5 = hN
	ac = g
	am = d
	a6 = cb
	a7 = T
	ax = j
	a8 = 1
	a9 = cc
	an = c
	ay = k
	ba = o
	az = cd
	aA = f
	aB = aw
	aC = ce
	aE = cr
	aF = cs
	goto c
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1222
	ab = e
	aK = at
	al = ag
	a5 = eP
	ac = g
	am = d
	a6 = cb
	a7 = T
	ax = j
	a8 = eO
	a9 = cc
	an = c
	ay = k
	ba = o
	az = cd
	aA = f
	aB = aw
	aC = ce
	aE = cr
	aF = cs
	goto c
bl:
	if aB <= 0 {
		aO = ab
		bd = aK
		be = al
		bf = a5
		bg = ac
		bh = am
		bi = a6
		bj = a7
		bk = ax
		bl = a8
		bm = a9
		aP = an
		bn = ay
		bo = ba
		bp = az
		aQ = aA
		bq = aB
		br = aC
		bw = aE
		bx = aF
		goto g
	}
	hQ = aK + 32
	hR = aB * 12
	hS = hQ
	hT = hR
	bb = hQ + hR
	cf = an + 80
	goto bm
bo:
	hW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	do = base.B2i32(hW <= 0)
	ch = hW
	goto bp
bq:
	if do != 0 {
		ia = do
		eT = eQ
		eU = ch
		eV = cg
		eW = eR
		goto bE
	}
	hX = 56
	hY = ch * hX
	ci = ch + cg
	hZ = hY
	h0 = cf + cg*104
	h1 = hY - hX
	goto br
bt:
	lQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aN = bc + lQ
	goto bu
bv:
	h3 = lR
	goto bw
bx:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(ay == 15) != 0 {
		goto d8
	}
d9:
	lU = m.G1
	if lU == 0 {
		goto q
	}
	goto by
d8:
	m.StepsLeft = b - 1
	Fn2862(m, ab, aN, aM)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		s = ab
		t = aL
		u = al
		v = ci
		w = ac
		x = am
		y = aN
		z = cj
		A = ax
		B = aM
		C = bb
		D = an
		E = bc
		F = az
		G = aA
		H = cf
		I = aC
		L = aE
		N = aF
		J = 15
		goto a
	}
	goto d9
bz:
	m.StepsLeft = b - 1
	Fn2836(m, ab, ac, am, al, aN, aM)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		s = ab
		t = aL
		u = al
		v = ci
		w = ac
		x = am
		y = aN
		z = cj
		A = ax
		B = aM
		C = bb
		D = an
		E = bc
		F = az
		G = aA
		H = cf
		I = aC
		L = aE
		N = aF
		J = 16
		goto a
	}
	goto q
bA:
	h4 = aM + 104
	h5 = bc - 56
	eS = cj - 1
	if eS != 0 {
		h2 = aN
		cj = eS
		aM = h4
		bc = h5
		goto bs
	}
	h6 = eS
	h7 = h4
	h8 = h5
	goto bB
bC:
	h9 = h7
	goto bD
bF:
	dp = aL + 12
	ib = base.B2i32(uint32(dp) < uint32(bb))
	if uint32(dp) < uint32(bb) {
		aL = dp
		hU = ib
		eQ = eT
		hV = eU
		cg = eV
		eR = eW
		goto bn
	}
	ic = dp
	id = ib
	goto bG
bH:
	ma = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ma != 0 {
		eX = aO
		eY = bd
		eZ = be
		e0 = bf
		e1 = bg
		e2 = bh
		e3 = bi
		e4 = bj
		dq = bk
		e5 = bl
		e6 = bm
		dr = aP
		e7 = bn
		e8 = bo
		e9 = bp
		fa = aQ
		fb = bq
		fc = br
		fo = bw
		fp = bx
		goto r
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2851(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		s = aO
		t = bd
		u = be
		v = bf
		w = bg
		x = bh
		y = bi
		z = bj
		A = bk
		B = bl
		C = bm
		D = aP
		E = bo
		F = bp
		G = aQ
		H = bq
		I = br
		L = bw
		N = bx
		J = 17
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b
	return
bM:
	m.StepsLeft = b - 1
	Fn2796(m, dr)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		s = eX
		t = eY
		u = eZ
		v = e0
		w = e1
		x = e2
		y = e3
		z = e4
		A = dq
		B = e5
		C = e6
		D = dr
		E = e8
		F = e9
		G = fa
		H = fb
		I = fc
		L = fo
		N = fp
		J = 18
		goto a
	}
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	goto bP
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, k, aj, ak, al, am, r, l, s, t, an, ao int32
	var ap, aq, ar, as, at, u, au, J, v, av, aw, ax, ay, az, w, aA int32
	var aB, aC, h, K, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, aM int32
	var x, y, aN, O, P, aO, aP, Q, aQ, aR, aS, aT, aU, aV, aW, z int32
	var aX, aY, aZ, R, a0, A, a1, S, B, a2, a3, a4, a5, a6, d, a7 int32
	var a8, a9, ba, bb, bc, e, n, f, i, o, T, bd, be, bf, bg, bh int32
	var bi, bj, p, bk, bl, U, V, c, C, bm, W, bn, j, bo, X, Y int32
	var bp, bq, D, br, E, bs, Z, bt, aa, bu, bv, F, bw, bx, by, G int32
	var H, I, bz, bA, bB, bC, bD, bE, g, bF, bG, bH, ab, bI, ac, ad int32
	var bJ, bK, bL, bM, bN, bO, q, bP, bQ, bR int32
	ae = m.G1
	if ae == 2 {
		goto e
	}
	r = l0
	l = l1
	s = l2
	t = l3
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	u = 0
h:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(u == J) != 0 {
		goto i
	}
	A = l
j:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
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
	r = aj
	l = ak
	s = al
	t = am
	goto f
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ad
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	u = at
	goto h
i:
	v = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	h = l
	K = v
	L = v
n:
	aD = m.G1
	if aD == 2 {
		goto o
	}
	N = v
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	x = K
	y = L
r:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(N == O) != 0 {
		goto s
	}
	Q = h
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		ac = l
		ad = 0
		goto b
	}
	A = R
	goto j
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	h = aA
	K = aC
	L = aB
	goto n
v:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	R = 0
	goto c
o:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn9743(m, h)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	x = aL
	y = aM
	goto r
s:
	P = 0
	m.StepsLeft = b - 1
	aO = Fn7828(m, h, x, y, P)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	Q = aO
	goto t
u:
	R = Q
	goto c
k:
	S = 2
	B = 0
	a2 = m.G1
	if a2 == S {
		goto w
	}
	e = r
	n = A
	f = s
	i = t
	o = S
	T = B
x:
	bd = m.G1
	if bd == 2 {
		goto y
	}
	p = B
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	c = T
	C = B
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	W = C
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	j = f
F:
	bo = m.G1
	X = 0
	if base.B2i32(bo == X)|base.B2i32(p == X) != 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		Z = j
		goto I
	}
	D = j
J:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 1) != 0 {
		goto K
	}
L:
	Z = D
I:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	aa = Z
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	F = e
P:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 2) != 0 {
		goto Q
	}
R:
	by = m.G1
	if by == 0 {
		goto S
	}
d:
	ab = 1
	bI = m.G1
	if bI == ab {
		ac = A
		ad = ab
		goto b
	}
	goto l
w:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = a7
	n = a8
	f = a9
	i = ba
	o = bb
	T = bc
	goto x
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = I
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	goto d
y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = bj
	goto z
A:
	bl = m.G0
	U = 16
	V = bl - U
	m.G0 = V
	c = V
	C = base.B2i32(uint32(i-U) <= 4294967277)
	goto B
C:
	if C != 0 {
		aa = f
		goto N
	}
	W = base.B2i32(f == 400)
	goto D
E:
	if W != 0 {
		D = f
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	j = c + 4
	goto F
G:
	Y = 1
	m.StepsLeft = b - 1
	Fn8574(m, e, n, Y, j, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == Y {
		G = e
		H = j
		I = 0
		goto a
	}
	goto H
K:
	E = 1
	m.StepsLeft = b - 1
	Fn8574(m, e, n, 8, E, o)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == E {
		G = e
		H = D
		I = E
		goto a
	}
	goto L
M:
	m.G0 = c + 16
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	F = bv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3887(m, F, 16944284, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		G = F
		H = aa
		I = 2
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, gu, gv, gw, gx, gy, A, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, ax, x, v, bH, y, z, dA, B, dB, dC, gJ, gK, gL, gM, gN int32
	var gO, gP, h, gQ, gR, bI, dD, dE, dF, gS, gT, F, K, w, gU, dG int32
	var ay, gV, bJ, az, gW, dH, bK, gX, gY, gZ, g0, g1, aA, g2, g3, g4 int32
	var g5, N, aB, dI, bL, g6, g7, g8, g9, ha, hb, hc, bM, hd, he, aC int32
	var hf, dJ, hg, hh, G, hi, bN, hj, hk, dK, hl, hm, dL, hn, dM, dN int32
	var dO, ho, hp, hq, hr, hs, ht, aD, hu, hv, hw, bO, hx, bP, hy, aa int32
	var O, hz, hA, dP, hB, hC, hD, dQ, P, hE, hF, aE, hG, dR, hH, hI int32
	var hJ, hK, hL, aF, hM, hN, hO, hP, bQ, aG, aH, dS, hQ, hR, hS, hT int32
	var hU, hV, hW, bR, hX, hY, dT, ak, hZ, dU, h0, h1, bS, h2, bT, h3 int32
	var bU, h4, h5, dV, h6, dW, dX, h7, h8, h9, ia, ib, ic, aI, id, ie int32
	var ig, dY, dZ, ih, aJ, ii, d0, ij, bV, ik, d1, bW, d2, d3, bX, bY int32
	var aK, aL, il, im, in, e, ab, d, f, io, ip, iq, aM, ir, is, it int32
	var d4, d5, d6, d7, d8, d9, ea, eb, iu, ec, ed, al, aN, am, aO, an int32
	var iv, iw, ix, bZ, iy, iz, iA, iB, iC, aP, iD, iE, iF, iG, Q, aQ int32
	var ee, b0, iH, iI, iJ, iK, iL, iM, iN, b1, iO, iP, aR, iQ, ef, iR int32
	var iS, H, iT, b2, iU, iV, eg, iW, iX, eh, iY, ei, ej, ek, iZ, i0 int32
	var i1, i2, i3, i4, aS, i5, i6, i7, b3, i8, el, ao, i9, ja, em, jb int32
	var jc, C, aT, jd, b4, en, je, eo, ep, i, b5, aU, R, jf, ac, eq int32
	var b6, er, aV, aW, b7, es, b8, b9, aX, aY, S, I, jg, jh, ji, ca int32
	var jj, et, eu, cb, ev, ew, ex, cc, cd, jk, ce, jl, jm, jn, jo, jp int32
	var ey, jq, jr, ez, eA, js, jt, ju, jv, jw, jx, jy, eB, jz, jA, eC int32
	var jB, cf, aZ, jC, eD, cg, ch, eE, jD, ap, jE, jF, a0, jG, eF, ci int32
	var jH, eG, aq, eH, jI, jJ, jK, jL, jM, jN, jO, jP, eI, jQ, jR, jS int32
	var jT, jU, eJ, eK, ad, eL, cj, eM, ar, ck, cl, eN, cm, cn, a1, a2 int32
	var as, ae, jV, jW, jX, co, jY, eO, cp, cq, eP, jZ, eQ, j0, eR, j1 int32
	var eS, a3, cr, cs, ct, j2, j3, j4, cu, cv, cw, a4, cx, a5, cy, j5 int32
	var eT, eU, c, a6, cz, D, cA, cB, cC, j6, eV, j7, j8, eW, j9, a7 int32
	var ka, cD, eX, eY, eZ, e0, cE, a8, e1, kb, a9, kc, ba, cF, cG, kd int32
	var bb, ke, cH, kf, kg, bc, cI, cJ, cK, cL, e2, e3, e4, e5, kh, e6 int32
	var ki, kj, bd, kk, cM, kl, km, e7, at, cN, kn, be, e8, e9, ko, kp int32
	var fa, fb, bf, bg, bh, cO, cP, cQ, kq, kr, ks, kt, ku, kv, bi, kw int32
	var kx, ky, kz, au, L, fc, bj, kA, kB, kC, kD, kE, kF, kG, fd, kH int32
	var kI, fe, cR, ff, fg, T, cS, bk, fh, fi, kJ, fj, fk, kK, kL, kM int32
	var kN, kO, kP, kQ, fl, kR, kS, kT, kU, kV, kW, kX, fm, kY, kZ, fn int32
	var fo, cT, k0, fp, fq, k1, k2, k3, k4, k5, k6, k7, fr, k8, k9, la int32
	var lb, lc, ld, le, lf, fs, ft, fu, fv, lg, lh, li, lj, lk, ll, bl int32
	var lm, ln, lo, lp, lq, fw, fx, g, af, fy, U, fz, V, W, X, lr int32
	var fA, ls, lt, fB, cU, ag, lu, lv, lw, lx, fC, ly, Y, fD, lz, lA int32
	var lB, lC, fE, cV, lD, fF, lE, fG, fH, fI, fJ, J, lF, cW, lG, lH int32
	var lI, cX, bm, fK, cY, fL, cZ, fM, fN, lJ, fO, lK, c0, lL, fP, fQ int32
	var lM, fR, fS, lN, fT, lO, lP, lQ, lR, lS, lT, lU, lV, fU, lW, c1 int32
	var lX, fV, bn, bo, c2, lY, lZ, bp, l6, l7, l8, fW, l9, ma, fX, ah int32
	var mb, mc, fY, md, bq, ai, me, fZ, f0, mf, br, bs, c3, mg, mh, mi int32
	var mj, f1, c4, bt, bu, mk, aj, ml, f2, f3, mm, f4, f5, av, bv, bw int32
	var bx, by, bz, aw, bA, bB, bC, mn, f6, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, mo, mp, bD, mq, mr, ms, bE, de, df, dg, dh, di, dj, dk int32
	var dl, dm, mt, mu, mv, mw, mx, my, mz, mA, dn, mB, mC, mD, mE, mF int32
	var mG, mH, mI, f7, mJ, mK, mL, mM, mN, mO, mP, f8, mQ, mR, mS, mT int32
	var mU, mV, mW, f9, do, dp, dq, dr, ds, dt, du, dv, bF, mX, ga, mY int32
	var gb, bG, mZ, m0, m1, m2, m3, m4, m5, m6, dw, m7, m8, m9, na, nb int32
	var nc, nd, gc, ne, gd, ge, nf, dx, ng, gf, nh, ni, nj, nk, nl, nm int32
	var nn, gg, no, np, nq, nr, ns, nt, nu, dy, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, nv, nw, nx, ny, nz, nA, nB, nC, dz, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, gr, nL, nM, nN, nO, nP, nQ, nR, gs, nS, nT, nU int32
	var nV, nW, nX, nY, j, k, l, n, o, p, q, r, s, t, u, nZ int32
	var n0, n1, n2, n3, n4, E, n5, n6, n7 int32
	var n8, n9, oa, gt, ob, oc, od int64
	_, _ = lJ, lS
	Z = 0
	gu = m.G1
	if gu == 2 {
		goto w
	}
	ax = l0
	x = l1
	v = l2
	bH = l3
	y = l4
	z = l5
	dA = Z
	B = Z
	dB = Z
	dC = Z
x:
	gJ = m.G1
	if gJ == 2 {
		goto y
	}
	h = Z
z:
	gQ = m.G1
	if gQ == 0 {
		goto A
	}
	F = dA
	K = dB
	w = dC
B:
	gU = m.G1
	if gU == 0 {
		goto C
	}
	bJ = ax
	az = bH
D:
	gW = m.G1
	dH = 0
	if base.B2i32(gW == dH)|base.B2i32(h == dH) != 0 {
		goto E
	}
	bP = bJ
F:
	hy = m.G1
	if hy == 0 {
		av = bP
		bv = x
		bw = v
		bx = az
		by = y
		bz = z
		aw = F
		bA = B
		bB = K
		bC = w
		goto c
	}
	aa = bP
	O = az
G:
	hz = m.G1
	if hz == 0 {
		goto H
	}
	P = K
I:
	hE = m.G1
	if hE == 0 {
		goto J
	}
	aE = aa
K:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	aJ = aE
M:
	ii = m.G1
	if ii == 0 {
		goto N
	}
	bX = aJ
	bY = x
	aK = F
	aL = w
O:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
Q:
	in = m.G1
	if in == 0 {
		goto R
	}
	e = bX
	ab = bY
	d = aK
	f = aL
S:
	io = m.G1
	if io == 0 {
		goto T
	}
	al = O
	aN = y
	am = z
	aO = B
	an = P
U:
	iv = m.G1
	if iv == 0 {
		goto V
	}
W:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	el = aN
Y:
	ao = el
h:
	i9 = m.G1
	if i9 == 0 {
		goto Z
	}
	C = ab
	aT = v
aa:
	jd = m.G1
	if jd == 0 {
		goto ab
	}
	i = aT
	b5 = al
	aU = ao
	R = aO
ac:
	jf = m.G1
	if jf == 0 {
		goto ad
	}
	aX = b5
	aY = aU
	S = am
	I = an
ae:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	ca = aX
ag:
	jj = m.G1
	if jj == 0 {
		goto ah
	}
	cc = ca
	cd = aY
ai:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	jU = m.G1
	if jU == 0 {
		goto al
	}
	a1 = cc
	a2 = cd
	as = S
	ae = R
am:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	co = a1
ao:
	jY = m.G1
	if jY == 0 {
		goto ap
	}
	a3 = e
	cr = C
	cs = co
	ct = a2
aq:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
as:
	j4 = m.G1
	if j4 == 0 {
		goto at
	}
	cu = a3
	cv = cr
	cw = cs
	a4 = ct
	cx = as
	a5 = ae
	cy = I
i:
	j5 = m.G1
	if j5 == 0 {
		goto au
	}
	eU = cw
av:
	c = cu
	a6 = cv
	cz = eU
	D = a4
	cA = cx
	cB = a5
	cC = cy
j:
	j6 = m.G1
	if j6 == 0 {
		goto aw
	}
	bf = i
	bg = cz
	bh = D
	cO = cA
	cP = cB
	cQ = cC
ax:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 8) != 0 {
		goto ay
	}
az:
	lq = m.G1
	if lq == 0 {
		goto aA
	}
	fx = bf
aB:
	g = c
	af = a6
	fy = fx
	U = bg
	fz = bh
	V = cO
	W = cP
	X = cQ
aC:
	lr = m.G1
	if lr == 0 {
		goto aD
	}
	cU = fy
	ag = fz
aE:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(h == 9) != 0 {
		goto aF
	}
aG:
	lw = m.G1
	if lw == 0 {
		goto aH
	}
	bn = g
	bo = af
	c2 = cU
aI:
	lY = m.G1
	if lY == 0 {
		goto aJ
	}
	bp = bn
aK:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(h == 10) != 0 {
		goto aL
	}
	fW = bp
aM:
	l9 = m.G1
	if l9 == 0 {
		goto aN
	}
	fX = fW
aO:
	ah = fX
aP:
	mb = m.G1
	if mb == 0 {
		goto aQ
	}
	bq = bo
	ai = c2
aR:
	me = m.G1
	if me == 0 {
		goto aS
	}
	br = ah
	bs = bq
	c3 = ag
aT:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(h == 11) != 0 {
		goto aU
	}
aV:
	mi = m.G1
	if mi == 0 {
		goto aW
	}
	f1 = br
aX:
	c4 = f1
	bt = bs
	bu = c3
aY:
	mk = m.G1
	if mk == 0 {
		goto aZ
	}
	f4 = c4
	f5 = f
a0:
	av = f4
	bv = bt
	bw = ai
	bx = U
	by = bu
	bz = V
	aw = d
	bA = W
	bB = X
	bC = f5
c:
	mn = m.G1
	if mn == 0 {
		goto a1
	}
	f6 = av
	c5 = bv
	c6 = bw
	c7 = bx
	c8 = by
	c9 = bz
	da = aw
	db = bA
	dc = bB
	dd = bC
a2:
	mo = m.G1
	if mo == 0 {
		goto a3
	}
	bD = f6
a4:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(h == 12) != 0 {
		goto a5
	}
a6:
	ms = m.G1
	if ms == 0 {
		goto a7
	}
	bE = bD
	de = c5
	df = c6
	dg = c7
	dh = c8
	di = c9
	dj = da
	dk = db
	dl = dc
	dm = dd
a8:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(h == 13) != 0 {
		goto a9
	}
ba:
	mW = m.G1
	if mW == 0 {
		goto bb
	}
	f9 = bE
	do = de
	dp = df
	dq = dg
	dr = dh
	ds = di
	dt = dj
	du = dk
	dv = dl
	bF = dm
bc:
	mX = m.G1
	if mX == 0 {
		goto bd
	}
	bG = f9
be:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(h == 14) != 0 {
		goto bf
	}
bg:
	nu = m.G1
	if nu == 0 {
		goto bh
	}
	dy = bG
	gh = do
	gi = dp
	gj = dq
	gk = dr
	gl = ds
	gm = dt
	gn = du
	gp = dv
	gq = bF
bi:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(h == 15) != 0 {
		goto bj
	}
bk:
	nY = m.G1
	if nY == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 40
	gy = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	gA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gG = *(*int32)(unsafe.Add(a, uint32(A)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(A)+36))
	gI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = gz
	x = gI
	v = gA
	bH = gB
	y = gC
	z = gD
	dA = gE
	B = gF
	dB = gG
	dC = gH
	goto x
a:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = u
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 40
	m.StepsLeft = b
	return 0
y:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	h = gP
	goto z
A:
	gR = m.G0
	bI = gR + -64
	m.G0 = bI
	dD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	dF = 24
	gS = *(*int32)(unsafe.Add(a, uint32(dE+dF)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+dF)))
	F = bI
	K = base.B2i32(gT != ax)
	w = dE
	goto B
C:
	if K != 0 {
		aa = ax
		O = bH
		goto G
	}
	dG = 2
	ay = x + 1
	switch ay {
	case 0, 2:
		goto bm
	case 1:
		av = dG
		bv = x
		bw = v
		bx = ay
		by = y
		bz = z
		aw = F
		bA = B
		bB = K
		bC = w
		goto c
	default:
	}
	bJ = dG
	az = ay
	goto D
bm:
	gV = *(*int32)(unsafe.Add(a, uint32(v)))
	av = gV
	bv = x
	bw = v
	bx = ay
	by = y
	bz = z
	aw = F
	bA = B
	bB = K
	bC = w
	goto c
E:
	bK = 0
	gX = m.G1
	if gX == 2 {
		goto bn
	}
	N = x
	aB = v
	dI = bK
	bL = bK
bo:
	g6 = m.G1
	if g6 == 2 {
		goto bp
	}
	bM = bK
bq:
	hd = m.G1
	if hd == 0 {
		goto br
	}
	aC = dI
bs:
	hf = m.G1
	dJ = 0
	if base.B2i32(hf == dJ)|base.B2i32(bM == dJ) != 0 {
		goto bt
	}
	G = aC
bu:
	hi = m.G1
	if hi != 0 {
		goto bv
	}
	bN = base.B2i32(N <= 0)
bw:
	hj = m.G1
	if hj == 0 {
		goto bx
	}
by:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bM == 1) != 0 {
		goto bz
	}
bA:
	hm = m.G1
	if hm == 0 {
		goto bB
	}
d:
	hn = m.G1
	if hn == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hx = m.G1
	if hx == 1 {
		j = bJ
		k = x
		l = v
		n = az
		o = y
		p = z
		q = F
		r = B
		s = K
		t = w
		u = 0
		goto a
	}
	bP = bO
	goto F
bn:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	N = g2
	aB = g5
	dI = g3
	bL = g4
	goto bo
k:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = dO
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dN
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 16
	bO = 0
	goto e
bp:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	bM = hc
	goto bq
br:
	he = *(*int32)(unsafe.Add(a, _consts[26]))
	aC = he
	goto bs
bt:
	m.StepsLeft = b - 1
	hg = Fn2958(m, aC, N)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		dM = aC
		dN = bL
		dO = 0
		goto k
	}
	G = hg
	goto bu
bv:
	bN = bL
	goto bw
bx:
	if bN != 0 {
		goto d
	}
	if aB == 0 {
		goto d
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2962(m, G, 0, N, aB, G)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hl = m.G1
	if hl == dK {
		dM = G
		dN = bN
		dO = dK
		goto k
	}
	goto bA
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if dL&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(G+12))) = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dL&-4161537 | N<<15
	bO = G
	goto e
bC:
	bO = G
	goto e
H:
	hA = *(*int32)(unsafe.Add(a, uint32(aa+76)))
	dP = 8
	hB = *(*int32)(unsafe.Add(a, uint32(hA+dP)))
	hC = *(*int32)(unsafe.Add(a, uint32(w+dP)))
	if hB != hC {
		f6 = aa
		c5 = x
		c6 = v
		c7 = O
		c8 = y
		c9 = z
		da = F
		db = B
		dc = K
		dd = w
		goto a2
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[27]))))
	dQ = 3
	P = base.B2i32(hD&dQ != dQ)
	goto I
J:
	if P != 0 {
		e = aa
		ab = x
		d = F
		f = w
		goto S
	}
	hF = *(*int32)(unsafe.Add(a, _consts[25]))
	aE = hF
	goto K
L:
	dR = 0
	hH = m.G1
	if hH == 2 {
		goto bD
	}
	bQ = aE
	aG = 16899158
	aH = 17
	dS = dR
bE:
	hQ = m.G1
	if hQ == 2 {
		goto bF
	}
	bR = dR
bG:
	hX = m.G1
	if hX == 0 {
		goto bH
	}
	ak = dS
bI:
	hZ = m.G1
	dU = 0
	if base.B2i32(hZ == dU)|base.B2i32(bR == dU) != 0 {
		goto bJ
	}
	bS = aG
bK:
	h2 = m.G1
	if h2 == 0 {
		goto bL
	}
	bT = bS
bM:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bR == 1) != 0 {
		goto bN
	}
	dV = aH
bO:
	h6 = m.G1
	if h6 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dZ = 1
	ih = m.G1
	if ih == dZ {
		j = aE
		k = x
		l = v
		n = O
		o = y
		p = z
		q = F
		r = B
		s = P
		t = w
		u = dZ
		goto a
	}
	aJ = dY
	goto M
bD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)))
	hN = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bQ = hM
	aG = hP
	aH = hN
	dS = hO
	goto bE
m:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = dX
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ak
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 16
	dY = 0
	goto l
bF:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bR = hW
	goto bG
bH:
	hY = m.G0
	dT = hY - 16
	m.G0 = dT
	ak = dT
	goto bI
bJ:
	m.StepsLeft = b - 1
	h0 = Fn7433(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dW = aG
		dX = 0
		goto m
	}
	bS = h0
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bS
	bT = ak + 12
	goto bM
bN:
	bU = 1
	m.StepsLeft = b - 1
	h4 = Fn5978(m, bU, bT, bQ)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == bU {
		dW = bT
		dX = bU
		goto m
	}
	dV = h4
	goto bO
bP:
	m.G0 = ak + 16
	dY = dV
	goto l
N:
	d0 = 24
	ij = *(*int32)(unsafe.Add(a, uint32(w+d0)))
	bV = *(*int32)(unsafe.Add(a, uint32(ij+d0)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[27]))))
	d1 = 3
	if ik&d1 != d1 {
		bE = aJ
		de = x
		df = v
		dg = O
		dh = y
		di = z
		dj = bV
		dk = B
		dl = P
		dm = w
		goto a8
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w+240)))
	d2 = bW + 16
	*(*int32)(unsafe.Add(a, uint32(d2))) = aJ
	d3 = bW + 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = -1
	bX = d3
	bY = d2
	aK = bV
	aL = bW
	goto O
P:
	m.StepsLeft = b - 1
	Fn3699(m, aL, aK)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		j = bX
		k = bY
		l = v
		n = O
		o = y
		p = z
		q = aK
		r = B
		s = P
		t = aL
		u = 2
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ip = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ip
	iq = *(*int32)(unsafe.Add(a, _consts[24]))
	aM = *(*int32)(unsafe.Add(a, uint32(iq+24)))
	if y != 0 {
		goto bQ
	}
	d5 = P
bR:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[27]))))
	d7 = 0
	d8 = base.B2i32(z == d7)
	if d8 == d7 {
		goto bS
	}
	ea = d6
bT:
	if ea&8 != 0 {
		goto bU
	}
	ed = d8
bV:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = O
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ab
	al = ab + 1
	aN = 2
	am = ed
	aO = aM + 49380
	an = d5
	goto U
bQ:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[28]))) = y
	ir = *(*int32)(unsafe.Add(a, _consts[24]))
	is = *(*int32)(unsafe.Add(a, uint32(ir+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = is
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	d4 = it & 251
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = uint8(d4)
	d5 = d4
	goto bR
bS:
	d9 = d6 | 4
	*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[27]))) = uint8(d9)
	ea = d9
	goto bT
bU:
	eb = f + 248
	iu = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = iu - 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ed = ec
	goto bV
V:
	switch al {
	case 0, 2:
		goto bW
	case 1:
		ao = aN
		goto h
	default:
	}
	goto W
bW:
	iw = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = iw
	goto h
X:
	bZ = 0
	iy = m.G1
	if iy == 2 {
		goto bX
	}
	Q = ab
	aQ = v
	ee = bZ
	b0 = bZ
bY:
	iH = m.G1
	if iH == 2 {
		goto bZ
	}
	b1 = bZ
b0:
	iO = m.G1
	if iO == 0 {
		goto b1
	}
	aR = ee
b2:
	iQ = m.G1
	ef = 0
	if base.B2i32(iQ == ef)|base.B2i32(b1 == ef) != 0 {
		goto b3
	}
	H = aR
b4:
	iT = m.G1
	if iT != 0 {
		goto b5
	}
	b2 = base.B2i32(Q <= 0)
b6:
	iU = m.G1
	if iU == 0 {
		goto b7
	}
b8:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(b1 == 1) != 0 {
		goto b9
	}
ca:
	iX = m.G1
	if iX == 0 {
		goto cb
	}
f:
	iY = m.G1
	if iY == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i8 = m.G1
	if i8 == 1 {
		j = e
		k = ab
		l = v
		n = al
		o = aN
		p = am
		q = d
		r = aO
		s = an
		t = f
		u = 3
		goto a
	}
	el = b3
	goto Y
bX:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 16
	iC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(aP)))
	iE = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Q = iD
	aQ = iG
	ee = iE
	b0 = iF
	goto bY
n:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = ek
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ej
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 16
	b3 = 0
	goto g
bZ:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	b1 = iN
	goto b0
b1:
	iP = *(*int32)(unsafe.Add(a, _consts[26]))
	aR = iP
	goto b2
b3:
	m.StepsLeft = b - 1
	iR = Fn2958(m, aR, Q)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		ei = aR
		ej = b0
		ek = 0
		goto n
	}
	H = iR
	goto b4
b5:
	b2 = b0
	goto b6
b7:
	if b2 != 0 {
		goto f
	}
	if aQ == 0 {
		goto f
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2962(m, H, 0, Q, aQ, H)
	a = m.M
	b = m.StepsLeft
	eg = 1
	iW = m.G1
	if iW == eg {
		ei = H
		ej = b2
		ek = eg
		goto n
	}
	goto ca
cb:
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if eh&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(H+12))) = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eh&-4161537 | Q<<15
	b3 = H
	goto g
cc:
	b3 = H
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ao
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	em = 24
	jb = *(*int32)(unsafe.Add(a, uint32(f+em)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+em)))
	C = jc
	aT = ja & 3
	goto aa
ab:
	if aT != 0 {
		g = e
		af = C
		fy = aT
		U = al
		fz = ao
		V = am
		W = aO
		X = an
		goto aC
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	en = b4 + 4
	je = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, _consts[31]))
	if eo != 0 {
		goto cd
	}
	ep = b4 + 36
ce:
	i = b4
	b5 = ep
	aU = je
	R = en
	goto ac
cd:
	ep = eo
	goto ce
ad:
	if aU != 0 {
		cu = e
		cv = C
		cw = b5
		a4 = aU
		cx = am
		a5 = R
		cy = an
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i+12)))
	eq = 32
	if uint32(eq) < uint32(ac) {
		goto cf
	}
	b6 = eq
cg:
	er = 1024
	if uint32(b6) < uint32(er) {
		goto ch
	}
	aV = er
ci:
	aW = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if aW == 0 {
		b8 = ac
		b9 = aV
		goto o
	}
	if uint32(aW) <= uint32(ac) {
		b8 = ac
		b9 = 0
		goto o
	}
	b7 = aW - ac
	if uint32(aV) < uint32(b7) {
		goto cj
	}
	es = b7
ck:
	b8 = b7
	b9 = es
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aX = d + 20
	aY = b8
	S = b9
	I = aW
	goto ae
cf:
	b6 = ac
	goto cg
ch:
	aV = b6
	goto ci
cj:
	es = aV
	goto ck
af:
	m.StepsLeft = b - 1
	jh = Fn3700(m, i, S, 0, aX)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		j = e
		k = C
		l = i
		n = aX
		o = aY
		p = S
		q = d
		r = R
		s = I
		t = f
		u = 4
		goto a
	}
	ca = jh
	goto ag
ah:
	et = 0
	eu = base.B2i32(ca == et)
	if eu == et {
		goto cl
	}
	ev = aY
cm:
	ew = *(*int32)(unsafe.Add(a, _consts[31]))
	if ew != 0 {
		goto cn
	}
	ex = i + 36
co:
	cc = ex
	cd = ev
	goto ai
cl:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cb != 0 {
		c = e
		a6 = C
		cz = eu
		D = cb
		cA = S
		cB = R
		cC = I
		goto j
	}
	ev = cb
	goto cm
cn:
	ex = ew
	goto co
aj:
	ce = 0
	jl = m.G1
	if jl == 2 {
		goto cp
	}
	ez = ce
	eA = ce
cq:
	js = m.G1
	if js == 2 {
		goto cr
	}
	eB = ce
cs:
	jz = m.G1
	if jz == 0 {
		goto ct
	}
	cf = ez
	aZ = eA
cu:
	jC = m.G1
	if jC == 0 {
		goto cv
	}
	ci = cf
cw:
	jH = m.G1
	eG = 0
	if base.B2i32(jH == eG)|base.B2i32(eB == eG) != 0 {
		goto cx
	}
p:
	jJ = m.G1
	if jJ == 0 {
		goto cy
	}
q:
	jT = m.G1
	if jT == 1 {
		j = e
		k = C
		l = i
		n = cc
		o = cd
		p = S
		q = d
		r = R
		s = I
		t = f
		u = 5
		goto a
	}
	goto ak
cp:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 8
	jp = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(ey)))
	jr = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = jq
	eA = jr
	goto cq
cz:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = eH
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ci
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = aZ
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	goto q
cr:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	eB = jy
	goto cs
ct:
	jA = m.G0
	eC = jA - 16
	m.G0 = eC
	jB = *(*int32)(unsafe.Add(a, _consts[32]))
	cf = base.B2i32(jB == 0)
	aZ = eC
	goto cu
cv:
	if cf != 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, _consts[31]))
	if eD == 0 {
		goto cA
	}
	ap = eD
cB:
	if ap == 0 {
		a0 = ap
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, _consts[33]))
	if jE != 0 {
		a0 = ap
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ap+328)))
	eF = jF
cC:
	ci = eF
	goto cw
b:
	m.StepsLeft = b - 1
	jG = Fn4342(m, a0)
	a = m.M
	b = m.StepsLeft
	eF = jG
	goto cC
cA:
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cg
	ch = 0
	if cg == ch {
		a0 = ch
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if eE == 0 {
		a0 = ch
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(eE+12)))
	ap = jD
	goto cB
cx:
	aq = 1
	eH = 0
	m.StepsLeft = b - 1
	Fn4470(m, ci, aq, aq, aq, eH, aq)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == aq {
		goto cz
	}
	goto p
cy:
	m.G0 = aZ + 16
	goto q
al:
	eJ = i + 4
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK != 0 {
		cu = e
		cv = C
		cw = eJ
		a4 = eK
		cx = S
		a5 = R
		cy = I
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	eL = 32
	if uint32(eL) < uint32(ad) {
		goto cD
	}
	cj = eL
cE:
	eM = 1024
	if uint32(cj) < uint32(eM) {
		goto cF
	}
	ar = eM
cG:
	ck = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if ck == 0 {
		cm = ad
		cn = ar
		goto r
	}
	if uint32(ck) <= uint32(ad) {
		cm = ad
		cn = 0
		goto r
	}
	cl = ck - ad
	if uint32(ar) < uint32(cl) {
		goto cH
	}
	eN = cl
cI:
	cm = cl
	cn = eN
r:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	a1 = d + 20
	a2 = cm
	as = ar
	ae = cn
	goto am
cD:
	cj = ad
	goto cE
cF:
	ar = cj
	goto cG
cH:
	eN = ar
	goto cI
an:
	m.StepsLeft = b - 1
	jW = Fn3700(m, i, ae, 0, a1)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		j = e
		k = C
		l = i
		n = a1
		o = a2
		p = as
		q = d
		r = ae
		s = I
		t = f
		u = 6
		goto a
	}
	co = jW
	goto ao
ap:
	eO = 0
	cp = base.B2i32(co == eO)
	if cp == eO {
		goto cJ
	}
	eP = a2
cK:
	jZ = *(*int32)(unsafe.Add(a, _consts[25]))
	eQ = *(*int32)(unsafe.Add(a, _consts[34]))
	j0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if j0 != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 18894020
cL:
	if uint32(eQ) <= 76 {
		goto cM
	}
	eR = 0
cN:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(eR<<1)+uint32(_consts[36]))))
	eS = j1 + 18656096
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	a3 = jZ
	cr = eS
	cs = cp
	ct = eP
	goto aq
cJ:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cq != 0 {
		c = e
		a6 = C
		cz = cp
		D = cq
		cA = as
		cB = ae
		cC = I
		goto j
	}
	eP = cq
	goto cK
cM:
	eR = eQ
	goto cN
ar:
	m.StepsLeft = b - 1
	Fn3887(m, a3, 16816138, d)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		j = a3
		k = cr
		l = i
		n = cs
		o = ct
		p = as
		q = d
		r = ae
		s = I
		t = f
		u = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	eT = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT
	eU = eT
	goto av
aw:
	eV = i + 28
	j7 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = j7 + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(D)))
	eW = *(*int32)(unsafe.Add(a, _consts[37]))
	if eW == 0 {
		goto cO
	}
	eX = eW
cP:
	eY = *(*int32)(unsafe.Add(a, uint32(D+8)))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = eY
	eZ = 0
	if eX <= eZ {
		goto cQ
	}
	e0 = eZ
cR:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = e0 + j8
	n8 = *(*int64)(unsafe.Add(a, uint32(D)))
	n9 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	oa = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = oa
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = n9
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = n8
	cE = *(*int32)(unsafe.Add(a, uint32(i+32)))
	a8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a8 != 0 {
		goto cS
	}
	kb = m.G0
	a9 = kb - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	Fn7981(m, a9+12)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if uint32(d+20) < uint32(kc) {
		goto cT
	}
	ba = -1
cU:
	*(*int32)(unsafe.Add(a, _consts[37])) = ba
	m.G0 = a9 + 16
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	cG = *(*int32)(unsafe.Add(a, _consts[37]))
	if cG != 0 {
		goto cV
	}
	kd = m.G0
	bb = kd - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	Fn7981(m, bb+12)
	a = m.M
	b = m.StepsLeft
	ke = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if uint32(d+20) < uint32(ke) {
		goto cW
	}
	cH = -1
cX:
	*(*int32)(unsafe.Add(a, _consts[37])) = cH
	m.G0 = bb + 16
	kf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	kg = *(*int32)(unsafe.Add(a, _consts[37]))
	bc = kg
	cI = kf
	cJ = cF
	cK = cH
	cL = ba
s:
	e2 = 0
	e3 = e2 - cE
	if e2 < cK {
		goto cY
	}
	e4 = e3
cZ:
	e5 = e4 + cI
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = e5
	kh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	e6 = kh - cE
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = e6
	ki = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if bc == 0 {
		goto c0
	}
	e7 = bc
	at = e6
	cN = e5
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 1972
	kn = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = c + 114940
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c + 49404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = c + 49384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = 1973
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = c
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = be
	if e7 <= be {
		goto c2
	}
	e8 = be
c3:
	e9 = cN + e8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = e9
	ko = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c+156))) = kp
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = (e9 + at) & -16
	fa = 0
	if cL <= fa {
		goto c4
	}
	fb = fa
c5:
	bf = int32(uint32(ki) >> 2)
	bg = c + 48
	bh = cJ + fb
	cO = c + 114976
	cP = at
	cQ = cN
	goto ax
cO:
	j9 = m.G0
	a7 = j9 - 16
	m.G0 = a7
	m.StepsLeft = b - 1
	Fn7981(m, a7+12)
	a = m.M
	b = m.StepsLeft
	ka = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if uint32(d+20) < uint32(ka) {
		goto c6
	}
	cD = -1
c7:
	*(*int32)(unsafe.Add(a, _consts[37])) = cD
	m.G0 = a7 + 16
	eX = cD
	goto cP
c6:
	cD = 1
	goto c7
cQ:
	e0 = eY
	goto cR
cS:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	bc = a8
	cI = e1
	cJ = e1
	cK = a8
	cL = a8
	goto s
cT:
	ba = 1
	goto cU
cV:
	bc = cG
	cI = cF
	cJ = cF
	cK = cG
	cL = ba
	goto s
cW:
	cH = 1
	goto cX
cY:
	e4 = cE
	goto cZ
c0:
	kj = m.G0
	bd = kj - 16
	m.G0 = bd
	m.StepsLeft = b - 1
	Fn7981(m, bd+12)
	a = m.M
	b = m.StepsLeft
	kk = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if uint32(d+20) < uint32(kk) {
		goto c8
	}
	cM = -1
c9:
	*(*int32)(unsafe.Add(a, _consts[37])) = cM
	m.G0 = bd + 16
	kl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	km = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	e7 = cM
	at = kl
	cN = km
	goto c1
c8:
	cM = 1
	goto c9
c2:
	e8 = be - at
	goto c3
c4:
	fb = e3
	goto c5
ay:
	kr = m.G1
	if kr == 2 {
		goto da
	}
	au = bg
	L = bh
	fc = 0
	bj = bf
db:
	kA = m.G1
	if kA == 2 {
		goto dc
	}
	fd = Z
dd:
	kH = m.G1
	kI = m.G1
	if kI != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = L
	*(*int32)(unsafe.Add(a, uint32(au+4))) = bj
	fe = au + 8
	cR = L + bj<<2
	*(*int32)(unsafe.Add(a, uint32(fe))) = cR
	ff = 28
	fg = cR - ff
	T = cR
	cS = fe
	bk = fg
	fh = base.B2i32(uint32(L+ff) < uint32(fg))
df:
	if fh != 0 {
		goto dg
	}
	fi = 1
dh:
	if fi != 0 {
		goto di
	}
dj:
	lf = m.G1
	if lf == 0 {
		goto dk
	}
t:
	lp = m.G1
	if lp == 1 {
		j = c
		k = a6
		l = bf
		n = bg
		o = bh
		p = cO
		q = d
		r = cP
		s = cQ
		t = f
		u = 8
		goto a
	}
	goto az
da:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bi)))
	kx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	au = kw
	L = kx
	fc = kz
	bj = ky
	goto db
dl:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = T
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cS
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 16
	goto t
dc:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	fd = kG
	goto dd
de:
	T = au
	cS = fc
	bk = bj
	fh = 0
	goto df
dg:
	fi = kH
	goto dh
di:
	kJ = m.G1
	fj = 0
	if base.B2i32(kJ == fj)|base.B2i32(fd == fj) != 0 {
		goto dm
	}
dn:
	le = m.G1
	if le == 0 {
		goto do
	}
	goto dj
dm:
	fk = 0
	kK = m.G1
	if kK == 2 {
		goto dp
	}
	fl = fk
dq:
	kR = m.G1
	if kR == 2 {
		goto dr
	}
	fm = fk
ds:
	kY = m.G1
	if kY == 0 {
		goto dt
	}
	cT = fl
du:
	k0 = m.G1
	fp = 0
	if base.B2i32(k0 == fp)|base.B2i32(fm == fp) != 0 {
		goto dv
	}
dw:
	k2 = m.G1
	if k2 == 0 {
		goto dx
	}
dy:
	ld = m.G1
	if ld == 1 {
		goto dl
	}
	goto dn
dp:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	fl = kQ
	goto dq
dz:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fr = 4
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + fr
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = cT
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + fr
	goto dy
dr:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	fm = kX
	goto ds
dt:
	kZ = m.G0
	fn = kZ - 16
	m.G0 = fn
	fo = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = fo
	cT = fo
	goto du
dv:
	fq = 1
	m.StepsLeft = b - 1
	Fn8488(m, cT, fq)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == fq {
		goto dz
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = gt
	fs = 8
	ft = L + fs
	*(*int32)(unsafe.Add(a, uint32(ft))) = 2040070307
	*(*int64)(unsafe.Add(a, uint32(T-fs))) = gt
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	fv = 12
	*(*int32)(unsafe.Add(a, uint32(T-fv))) = ft
	*(*int32)(unsafe.Add(a, uint32(T-20))) = fu
	*(*int32)(unsafe.Add(a, uint32(T-24))) = L + fv
	*(*int32)(unsafe.Add(a, uint32(T-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(cS))) = bk
	goto t
aA:
	*(*int32)(unsafe.Add(a, uint32(c+104))) = 2
	*(*int64)(unsafe.Add(a, uint32(c+96))) = 8589934592
	fw = c + 60
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = fw
	goto aB
aD:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[27]))))
	if fA&3 == 1 {
		goto dA
	}
dB:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))))
	fB = lt&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = uint8(fB)
	cU = fB
	ag = g + 49380
	goto aE
dA:
	ls = fA&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[27]))) = uint8(ls)
	goto dB
aF:
	m.StepsLeft = b - 1
	Fn3699(m, g, af)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		j = g
		k = af
		l = cU
		n = U
		o = ag
		p = V
		q = d
		r = W
		s = X
		t = f
		u = 9
		goto a
	}
	goto aG
aH:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	fC = 3
	if lx&fC == fC {
		goto dC
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	lT = *(*int32)(unsafe.Add(a, _consts[24]))
	lU = *(*int32)(unsafe.Add(a, uint32(lT+24)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+uint32(_consts[27]))))
	if lV&8 != 0 {
		goto dE
	}
dF:
	c1 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	lX = *(*int32)(unsafe.Add(a, uint32(c1+20)))
	fV = *(*int32)(unsafe.Add(a, uint32(c1+16)))
	bn = c1
	bo = base.B2i32((lX^-1)&fV == 0)
	c2 = fV
	goto aI
dC:
	ly = m.G0
	Y = ly - 16
	m.G0 = Y
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if fD != 0 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	Fn8770(m, g+48)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + 16
	goto dD
dG:
	lz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	lA = *(*int32)(unsafe.Add(a, _consts[31]))
	if lA == 0 {
		goto dI
	}
	fE = fD
	cV = lz
dJ:
	lD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	fF = *(*int32)(unsafe.Add(a, _consts[37]))
	if fF == 0 {
		goto dK
	}
	fG = fF
dL:
	fH = *(*int32)(unsafe.Add(a, _consts[52]))
	fI = 0
	if fG <= fI {
		goto dM
	}
	fJ = fI
dN:
	J = fE + fJ
	ob = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(J))) = od
	lF = *(*int32)(unsafe.Add(a, uint32(J)))
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	if cW == 0 {
		goto dO
	}
	cX = cW
	bm = fH
	fK = cW
dP:
	cY = J + 12
	fL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = fL
	cZ = J + 4
	fM = 0
	if fK <= fM {
		goto dQ
	}
	fN = fM
dR:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lF + fN
	if cX != 0 {
		c0 = cX
		goto u
	}
	m.StepsLeft = b - 1
	lJ = Fn4399(m, Y+12)
	a = m.M
	b = m.StepsLeft
	fO = *(*int32)(unsafe.Add(a, _consts[37]))
	if fO != 0 {
		c0 = fO
		goto u
	}
	m.StepsLeft = b - 1
	lK = Fn4399(m, Y+12)
	a = m.M
	b = m.StepsLeft
	c0 = lK
u:
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fP = 0
	if fP < c0 {
		goto dS
	}
	fQ = fP - bm
dT:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lL + fQ
	lM = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = lM - bm
	fR = 24
	fS = cV + 4
	lN = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(J+fR))) = lN
	*(*int32)(unsafe.Add(a, uint32(fS))) = J
	fT = cV + 28
	lO = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = lO - 1
	lP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+fR)))
	if lQ == 0 {
		goto v
	}
	lR = *(*int32)(unsafe.Add(a, _consts[37]))
	if lR != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	lS = Fn4399(m, Y+12)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = 0
	goto dH
dI:
	lB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	lC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	fE = lC
	cV = lB
	goto dJ
dK:
	m.StepsLeft = b - 1
	lE = Fn4399(m, Y+12)
	a = m.M
	b = m.StepsLeft
	fG = lE
	goto dL
dM:
	fJ = lD - fH
	goto dN
dO:
	m.StepsLeft = b - 1
	lG = Fn4399(m, Y+12)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, _consts[52]))
	lI = *(*int32)(unsafe.Add(a, _consts[37]))
	cX = lI
	bm = lH
	fK = lG
	goto dP
dQ:
	fN = fL
	goto dR
dS:
	fQ = bm
	goto dT
dE:
	fU = f + 248
	lW = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = lW + 1
	goto dF
aJ:
	if bo != 0 {
		ah = bn
		goto aP
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	bp = lZ
	goto aK
aL:
	m.StepsLeft = b - 1
	l7 = Fn7903(m, bp, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		j = bp
		k = bo
		l = c2
		n = U
		o = ag
		p = V
		q = d
		r = W
		s = X
		t = f
		u = 10
		goto a
	}
	fW = l7
	goto aM
aN:
	ma = *(*int32)(unsafe.Add(a, uint32(f+24)))
	fX = ma
	goto aO
aQ:
	mc = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	fY = *(*int32)(unsafe.Add(a, uint32(mc+12)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(fY+22))))
	bq = fY
	ai = base.B2i32(md&8 == 0)
	goto aR
aS:
	if ai != 0 {
		c4 = ah
		bt = bq
		bu = ag
		goto aY
	}
	fZ = 8
	f0 = *(*int32)(unsafe.Add(a, uint32(f+fZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 524288
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 10
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	mf = *(*int32)(unsafe.Add(a, uint32(ah+fZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = mf
	br = d + 20
	bs = bq + 16
	c3 = f0
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn8990(m, br, bs, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		j = br
		k = bs
		l = ai
		n = U
		o = c3
		p = V
		q = d
		r = W
		s = X
		t = f
		u = 11
		goto a
	}
	goto aV
aW:
	mj = *(*int32)(unsafe.Add(a, uint32(f+24)))
	f1 = mj
	goto aX
aZ:
	aj = *(*int32)(unsafe.Add(a, uint32(c4+24)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[27]))))
	f2 = ml & 16
	if f2 != 0 {
		f9 = f2
		do = bt
		dp = ai
		dq = U
		dr = bu
		ds = V
		dt = d
		du = W
		dv = X
		bF = aj
		goto bc
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	mm = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if mm == -1 {
		dy = f3
		gh = bt
		gi = ai
		gj = U
		gk = bu
		gl = V
		gm = d
		gn = W
		gp = X
		gq = aj
		goto bi
	}
	f4 = f3
	f5 = aj
	goto a0
a1:
	m.G0 = aw - -64
	m.StepsLeft = b
	return av
a3:
	mp = *(*int32)(unsafe.Add(a, _consts[25]))
	bD = mp
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3887(m, bD, 16810457, 0)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		j = bD
		k = c5
		l = c6
		n = c7
		o = c8
		p = c9
		q = da
		r = db
		s = dc
		t = dd
		u = 12
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	mu = m.G1
	if mu == 2 {
		goto dU
	}
	dn = bE
dV:
	mB = m.G1
	mC = m.G1
	if mC == 2 {
		goto dW
	}
	f7 = 0
dX:
	if base.B2i32(mB == 0)|base.B2i32(f7 == 0) != 0 {
		goto dY
	}
dZ:
	mK = m.G1
	if mK == 0 {
		goto d0
	}
d1:
	mV = m.G1
	if mV == 1 {
		j = bE
		k = de
		l = df
		n = dg
		o = dh
		p = di
		q = dj
		r = dk
		s = dl
		t = dm
		u = 13
		goto a
	}
	goto ba
dU:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	dn = mA
	goto dV
d2:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	f8 = 4
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + f8
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = dn
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + f8
	goto d1
dW:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	f7 = mI
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn4028(m, dn, 6, 10)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto d2
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	ga = 76
	mY = *(*int32)(unsafe.Add(a, uint32(bF+ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(mY+24)))
	*(*int32)(unsafe.Add(a, uint32(gb+ga))) = 5
	bG = gb
	goto be
bf:
	m0 = m.G1
	if m0 == 2 {
		goto d3
	}
	dw = bG
d4:
	m7 = m.G1
	if m7 == 2 {
		goto d5
	}
	gc = 0
d6:
	ne = m.G1
	if ne == 0 {
		goto d7
	}
	dx = dw
d8:
	ng = m.G1
	gf = 0
	if base.B2i32(ng == gf)|base.B2i32(gc == gf) != 0 {
		goto d9
	}
ea:
	ni = m.G1
	if ni == 0 {
		goto eb
	}
ec:
	nt = m.G1
	if nt == 1 {
		j = bG
		k = do
		l = dp
		n = dq
		o = dr
		p = ds
		q = dt
		r = du
		s = dv
		t = bF
		u = 14
		goto a
	}
	goto bg
d3:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	dw = m6
	goto d4
ed:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	gg = 4
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + gg
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = dx
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + gg
	goto ec
d5:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	gc = nd
	goto d6
d7:
	gd = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	ge = 8
	*(*int32)(unsafe.Add(a, uint32(gd+16))) = ge
	nf = *(*int32)(unsafe.Add(a, uint32(gd+ge)))
	dx = nf
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn9548(m, dx)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ed
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	nw = m.G1
	if nw == 2 {
		goto ee
	}
	dz = dy
ef:
	nD = m.G1
	nE = m.G1
	if nE == 2 {
		goto eg
	}
	gr = 0
eh:
	if base.B2i32(nD == 0)|base.B2i32(gr == 0) != 0 {
		goto ei
	}
ej:
	nM = m.G1
	if nM == 0 {
		goto ek
	}
el:
	nX = m.G1
	if nX == 1 {
		j = dy
		k = gh
		l = gi
		n = gj
		o = gk
		p = gl
		q = gm
		r = gn
		s = gp
		t = gq
		u = 15
		goto a
	}
	goto bk
ee:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	dz = nC
	goto ef
em:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = 0
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	gs = 4
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + gs
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = dz
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + gs
	goto el
eg:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	gr = nK
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4028(m, dz, 6, 10)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		goto em
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ii, ij, ik, il, im, J, in, io, ip, iq, ir, is, it, iu, iv int32
	var aC, K, R, S, ea, a0, eb, a1, a2, iw, ix, iy, iz, iA, iB, iC int32
	var T, iD, iE, ec, aD, z, iF, ed, iG, ee, ef, iH, iI, b1, iJ, U int32
	var iK, eg, iL, iM, iN, iO, iP, eh, iQ, iR, ad, ei, iS, iT, iU, iV int32
	var iW, iX, iY, ej, iZ, i0, b2, i1, i2, b3, i3, ek, el, i4, i5, em int32
	var en, i6, i7, i8, i9, ja, jb, jc, eo, jd, je, jf, ep, eq, jg, V int32
	var jh, er, ji, es, jj, et, a3, aE, ar, jk, eu, ev, a4, b4, jl, ew int32
	var jm, jn, a5, jo, ex, ey, ez, as, b5, at, jp, eA, jq, eB, aF, jr int32
	var js, jt, ju, jv, jw, A, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, ae, eC, eD, eE, eF, eG, eH, eI, au, eJ, b6, eK, eL int32
	var jK, jL, jM, jN, jO, jP, jQ, eM, jR, eN, eO, eP, c, jS, eQ, eR int32
	var a6, a7, b7, jT, eS, b8, eT, eU, eV, eW, a8, eX, eY, eZ, e0, e1 int32
	var e2, b9, e3, a9, B, ba, h, aG, W, F, X, bb, af, jU, e4, jV int32
	var u, ca, jW, cb, e5, jX, e6, e7, e8, jY, cc, cd, e9, aH, fa, aI int32
	var fb, fc, aJ, fd, ag, ce, fe, cf, ff, fg, fh, cg, ch, fi, ci, fj int32
	var bc, fk, Y, cj, fl, L, bd, jZ, j0, fm, j1, j2, j3, fn, fo, j4 int32
	var be, ah, fp, ck, j5, cl, v, G, E, av, j6, fq, j7, j8, fr, bf int32
	var j9, bg, bh, ai, ka, fs, kb, kc, aj, kd, ft, ke, fu, fv, fw, aK int32
	var kf, aw, kg, cm, fx, fy, cn, fz, co, kh, cp, fA, fB, cq, ki, fC int32
	var fD, kj, N, bi, kk, cr, kl, cs, ct, km, fE, fF, cu, kn, cv, fG int32
	var fH, fI, fJ, cw, fK, ko, fL, kp, fM, cx, fN, kq, kr, fO, cy, cz int32
	var ks, cA, kt, cB, ku, cC, kv, cD, ax, fP, fQ, fR, fS, cE, fT, fU int32
	var fV, cF, fW, fX, kw, aL, cG, bj, cH, fY, bk, kx, fZ, f0, f1, f2 int32
	var f3, f4, cI, f5, f6, aM, bl, cJ, f7, ky, kz, ay, cK, f8, cL, f9 int32
	var kA, cM, cN, cO, cP, cQ, cR, cS, cT, kB, ga, gb, gc, ak, al, am int32
	var an, ao, ap, Z, aq, kC, cU, cV, gd, kD, bm, bn, kE, ge, cW, cX int32
	var kF, gf, I, kG, kH, kI, kJ, kK, kL, kM, C, kN, kO, kP, cY, cZ int32
	var c0, c1, c2, gg, gh, c3, c4, c5, gi, kQ, aa, az, f, i, ab, bo int32
	var w, d, x, y, kR, kS, bp, kT, gj, kU, gk, kV, bq, kW, kX, kY int32
	var br, kZ, gl, gm, bs, k0, k1, k2, c6, k3, c7, bt, k4, k5, k6, bu int32
	var c8, k7, k8, k9, la, lb, lc, c9, ld, le, lf, bv, da, db, lg, lh int32
	var li, lj, lk, ll, lm, dc, ln, gn, lo, lp, dd, lq, gp, lr, ls, gq int32
	var gr, lt, lu, lv, lw, lx, ly, de, lz, lA, lB, lC, lD, gs, gt, e int32
	var lE, lF, bw, lG, bx, lH, gu, by, lI, df, aA, gv, gw, gx, gy, dg int32
	var gz, gA, gB, dh, gC, gD, lJ, aN, gE, gF, gG, gH, lK, lL, di, bz int32
	var bA, lM, gI, lN, lO, lP, lQ, lR, bB, lS, lT, lU, lV, bC, dj, dk int32
	var gJ, lW, lX, lY, lZ, l4, l5, l6, gK, l7, l8, dl, l9, gL, ma, mb int32
	var gM, mc, md, me, mf, mg, mh, mi, bD, mj, mk, ml, gN, mm, aB, mn int32
	var gO, mo, mp, dm, bE, ac, mq, mr, ms, dn, mt, bF, mu, mv, mw, bG int32
	var bH, mx, my, mz, mA, mB, mC, do, mD, mE, mF, bI, dp, dq, mG, mH int32
	var mI, mJ, mK, mL, mM, dr, mN, gP, mO, mP, ds, mQ, gQ, mR, mS, gR int32
	var gS, mT, mU, mV, mW, mX, mY, dt, mZ, m0, m1, m2, m3, H, gT, m4 int32
	var m5, aO, gU, m6, gV, m7, m8, m9, na, nb, gW, nc, nd, bJ, gX, ne int32
	var du, nf, ng, nh, ni, nj, nk, nl, nm, gY, nn, no, dv, np, gZ, nq int32
	var nr, dw, ns, nt, nu, nv, nw, nx, g0, ny, nz, nA, g1, nB, bK, nC int32
	var g2, dx, nD, nE, nF, aP, nG, g3, nH, g4, nI, nJ, nK, nL, nM, dy int32
	var nN, nO, nP, bL, dz, dA, nQ, nR, nS, nT, nU, nV, nW, nX, g5, g6 int32
	var nY, nZ, g7, n0, n1, n2, n3, n4, n5, n6, dB, n7, n8, n9, g8, oa int32
	var g9, bM, ob, oc, od, oe, of, og, ha, oh, oi, aQ, aR, oj, ok, ol int32
	var om, on, oo, op, dC, oq, hb, or, hc, hd, os, ot, dD, ou, bN, ov int32
	var ow, dE, ox, oy, he, oz, hf, oA, hg, hh, hi, oB, oC, oD, oE, oF int32
	var oG, hj, oH, oI, oJ, dF, oK, hk, D, dG, oL, hl, dH, aS, oM, hm int32
	var oN, bO, oO, oP, oQ, oR, oS, bP, oT, oU, oV, oW, O, hn, ho, dI int32
	var oX, oY, oZ, o0, o1, o2, o3, dJ, o4, o5, hp, hq, bQ, dK, o6, hr int32
	var dL, o7, hs, o8, o9, dM, pa, ht, pb, pc, pd, pe, hu, bR, dN, dO int32
	var pf, pg, hv, ph, dP, pi, pj, hw, hx, hy, hz, pk, pl, pm, pn, po int32
	var pp, bS, pq, pr, ps, hA, pt, hB, bT, pu, dQ, pv, hC, hD, hE, pw int32
	var px, dR, bU, py, pz, pA, pB, pC, pD, hF, pE, pF, aT, aU, pG, pH int32
	var pI, pJ, pK, pL, pM, dS, pN, hG, pO, hH, hI, pP, pQ, dT, pR, bV int32
	var pS, pT, dU, pU, pV, hJ, pW, hK, pX, hL, hM, hN, pY, pZ, p0, p1 int32
	var p2, p3, hO, p4, p5, p6, dV, p7, hP, p8, hQ, dW, aV, p9, hR, qa int32
	var bW, qb, qc, qd, qe, qf, bX, qg, qh, qi, qj, P, hS, hT, dX, qk int32
	var ql, qm, qn, qo, qp, qq, dY, qr, qs, hU, hV, bY, dZ, qt, hW, d0 int32
	var qu, hX, qv, qw, d1, qx, hY, qy, qz, qA, qB, hZ, bZ, d2, d3, qC int32
	var qD, h0, qE, d4, qF, qG, h1, h2, h3, h4, qH, qI, qJ, qK, qL, qM int32
	var b0, qN, qO, qP, h5, qQ, h6, d5, qR, qS, d6, qT, qU, qV, qW, qX int32
	var qY, h7, qZ, q0, aW, aX, q1, q2, q3, q4, q5, q6, q7, d7, q8, h8 int32
	var q9, h9, ia, ra, rb, ib, rc, d8, rd, re, d9, rf, rg, ic, rh, ri int32
	var id, ie, ig, rj, rk, rl, rm, rn, ro, ih, rp, rq, rr, rs, rt, aY int32
	var aZ, ru, j, k, l, n, o, p, q, r, s, t, rv, rw, rx, ry int32
	var rz, rA, Q, rB, rC, rD int32
	_ = rg
	g = 0
	ii = m.G1
	if ii == 2 {
		goto W
	}
	aC = l0
	K = l1
	R = l2
	S = l3
	ea = g
	a0 = g
	eb = g
	a1 = g
	a2 = g
X:
	iw = m.G1
	if iw == 2 {
		goto Y
	}
	T = g
Z:
	iD = m.G1
	if iD == 0 {
		goto aa
	}
	aD = ea
	z = eb
ab:
	iF = m.G1
	if aD != 0 {
		goto ac
	}
	ed = 1
ad:
	if ed != 0 {
		goto ae
	}
	U = aC
af:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(T == 1) != 0 {
		goto ag
	}
	V = aD
ah:
	jh = m.G1
	if jh == 0 {
		goto ai
	}
	a3 = a0
	aE = a1
	ar = a2
aj:
	jk = m.G1
	if jk == 0 {
		goto ak
	}
	a4 = V
	b4 = a3
al:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(T == 2) != 0 {
		goto am
	}
	a5 = a4
an:
	jo = m.G1
	if jo == 0 {
		goto ao
	}
	ey = b4
	ez = aE
ap:
	as = a5
	b5 = ey
	at = ez
r:
	jp = m.G1
	if jp == 0 {
		goto aq
	}
	aF = b5
ar:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(T == 3) != 0 {
		goto as
	}
	aa = U
	az = K
	f = R
	i = S
	ab = as
	bo = aF
	w = T
	d = z
	x = at
	y = ar
at:
	kR = m.G1
	if kR == 0 {
		goto au
	}
	bp = bo
av:
	kT = m.G1
	if kT == 0 {
		goto aw
	}
	bq = bp
ax:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(w == 4) != 0 {
		goto ay
	}
	br = bq
az:
	kZ = m.G1
	if kZ == 0 {
		goto aA
	}
	gm = br
aB:
	bs = gm
s:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(w == 5) != 0 {
		goto aC
	}
	c6 = aa
aD:
	k3 = m.G1
	if k3 == 0 {
		aY = c6
		aZ = d
		goto f
	}
	c7 = c6
	bt = bs
t:
	k4 = m.G1
	if k4 == 0 {
		goto aE
	}
	bu = c7
	c8 = az
aF:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(w == 6) != 0 {
		goto aG
	}
aH:
	lD = m.G1
	if lD == 0 {
		goto aI
	}
	gs = bu
	gt = c8
	e = bt
aJ:
	lE = m.G1
	if lE == 0 {
		goto aK
	}
	bz = gs
	bA = gt
aL:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(w == 7) != 0 {
		goto aM
	}
	aB = bz
aN:
	mn = m.G1
	if mn == 0 {
		goto aO
	}
	bE = bA
	ac = ab
aP:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(w == 8) != 0 {
		goto aQ
	}
	dn = bE
aR:
	mt = m.G1
	if mt != 0 {
		goto aS
	}
	bF = base.B2i32(0 <= dn)
aT:
	mu = m.G1
	if mu == 0 {
		goto aU
	}
	bG = aB
	bH = bF
aV:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(w == 9) != 0 {
		goto aW
	}
aX:
	m3 = m.G1
	if m3 == 0 {
		goto aY
	}
	H = bG
	gT = bH
aZ:
	m4 = m.G1
	m5 = m.G1
	if m5 != 0 {
		goto a0
	}
	aO = base.B2i32(f == 0)
a1:
	if aO != 0 {
		goto a2
	}
	gU = 1
a3:
	if gU == 0 {
		D = H
		dG = aO
		goto u
	}
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(w == 10) != 0 {
		goto a4
	}
	bK = aO
a5:
	nC = m.G1
	if nC == 0 {
		goto a6
	}
	dx = bK
a7:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(w == 11) != 0 {
		goto a8
	}
	aP = dx
a9:
	nG = m.G1
	if aP != 0 {
		goto ba
	}
	g3 = 1
bb:
	if g3 != 0 {
		goto bc
	}
	bM = H
bd:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(w == 13) != 0 {
		goto be
	}
	hk = aP
bf:
	D = bM
	dG = hk
u:
	oL = m.G1
	if oL == 0 {
		goto bg
	}
	dH = dG
	aS = ac
bh:
	oM = m.G1
	if aS != 0 {
		goto bi
	}
	hm = 1
bj:
	if hm != 0 {
		goto bk
	}
	bT = aS
bl:
	pu = m.G1
	if pu != 0 {
		goto bm
	}
	dQ = base.B2i32(bT != 3145728)
bn:
	pv = m.G1
	if pv == 0 {
		goto bo
	}
	bU = dQ
bp:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(w == 15) != 0 {
		goto bq
	}
	hP = bU
br:
	p8 = m.G1
	if p8 == 0 {
		goto bs
	}
	dW = hP
	aV = bT
bt:
	p9 = m.G1
	if aV != 0 {
		goto bu
	}
	hR = 1
bv:
	if hR != 0 {
		goto bw
	}
	d5 = aV
bx:
	qR = m.G1
	if qR == 0 {
		goto by
	}
	d6 = dW
bz:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(w == 17) != 0 {
		goto bA
	}
k:
	rt = m.G1
	if rt == 0 {
		goto bB
	}
bC:
	aY = D
	aZ = d
f:
	ru = m.G1
	if ru == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 36
	im = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(J)))
	io = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(J)+20))
	is = *(*int32)(unsafe.Add(a, uint32(J)+24))
	it = *(*int32)(unsafe.Add(a, uint32(J)+28))
	iu = *(*int32)(unsafe.Add(a, uint32(J)+32))
	iv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aC = in
	K = iv
	R = io
	S = ip
	ea = ir
	a0 = iq
	eb = is
	a1 = it
	a2 = iu
	goto X
a:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = t
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = s
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 36
	m.StepsLeft = b
	return 0
Y:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	T = iC
	goto Z
aa:
	iE = m.G0
	ec = iE - 160
	m.G0 = ec
	aD = base.B2i32(S != 1)
	z = ec
	goto ab
ac:
	ed = iF
	goto ad
ae:
	iG = m.G1
	ee = 0
	if base.B2i32(iG == ee)|base.B2i32(T == ee) != 0 {
		goto bE
	}
	b1 = aC
bF:
	iJ = m.G1
	if iJ == 0 {
		aY = b1
		aZ = z
		goto f
	}
	U = b1
	goto af
bE:
	ef = 1
	m.StepsLeft = b - 1
	iH = Fn4202(m, aC, K, R, ef)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == ef {
		j = aC
		k = K
		l = R
		n = S
		o = aD
		p = a0
		q = z
		r = a1
		s = a2
		t = 0
		goto a
	}
	b1 = iH
	goto bF
ag:
	eg = 0
	iL = m.G1
	if iL == 2 {
		goto bG
	}
	ad = K
	ei = eg
bH:
	iS = m.G1
	if iS == 2 {
		goto bI
	}
	ej = eg
bJ:
	iZ = m.G1
	if iZ == 0 {
		goto bK
	}
	b2 = ei
bL:
	i1 = m.G1
	if i1 == 0 {
		goto bM
	}
	b3 = b2
bN:
	i3 = m.G1
	ek = 0
	if base.B2i32(i3 == ek)|base.B2i32(ej == ek) != 0 {
		goto bO
	}
	em = ad
bP:
	en = em
bQ:
	i6 = m.G1
	if i6 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eq = 1
	jg = m.G1
	if jg == eq {
		j = U
		k = K
		l = R
		n = S
		o = aD
		p = a0
		q = z
		r = a1
		s = a2
		t = eq
		goto a
	}
	V = ep
	goto ah
bG:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eh)))
	iR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ad = iQ
	ei = iR
	goto bH
bS:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ad
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = b3
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 8
	ep = 0
	goto v
bI:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	ej = iY
	goto bJ
bK:
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	b2 = base.B2i32(i0&18432 == 2048)
	goto bL
bM:
	if b2 != 0 {
		en = ad
		goto bQ
	}
	m.StepsLeft = b - 1
	i2 = Fn5948(m, ad)
	a = m.M
	b = m.StepsLeft
	b3 = i2
	goto bN
bO:
	el = 1
	m.StepsLeft = b - 1
	i4 = Fn7422(m, b3, ad, el)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == el {
		goto bS
	}
	em = i4
	goto bP
bR:
	ep = en
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	er = V + 16
	ji = *(*int32)(unsafe.Add(a, uint32(V)))
	es = ji & 8192
	if es != 0 {
		goto bT
	}
	et = er
bU:
	a3 = et
	aE = es
	ar = base.B2i32(U == 2)
	goto aj
bT:
	jj = *(*int32)(unsafe.Add(a, uint32(er)))
	et = jj
	goto bU
ak:
	if ar != 0 {
		as = V
		b5 = a3
		at = aE
		goto r
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ev = base.B2i32(eu == 47)
	if eu == 47 {
		as = V
		b5 = ev
		at = aE
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = U
	a4 = z + 8
	b4 = ev
	goto al
am:
	ew = 2
	m.StepsLeft = b - 1
	jm = Fn4203(m, ew, a4)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = U
		k = K
		l = R
		n = S
		o = a4
		p = b4
		q = z
		r = aE
		s = ar
		t = ew
		goto a
	}
	a5 = jm
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a5
	ex = *(*int32)(unsafe.Add(a, uint32(a5)))
	ey = ex
	ez = ex & 8192
	goto ap
aq:
	eA = as + 16
	if at != 0 {
		goto bV
	}
	eB = eA
bW:
	aF = eB
	goto ar
bV:
	jq = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = jq
	goto bW
as:
	js = m.G1
	if js == 2 {
		goto bX
	}
	ae = aF
	eC = g
	eD = g
	eE = g
	eF = g
	eG = g
	eH = g
	eI = g
	au = g
	eJ = g
	b6 = g
	eK = g
	eL = g
bY:
	jK = m.G1
	if jK == 2 {
		goto bZ
	}
	eM = g
b0:
	jR = m.G1
	if jR == 0 {
		goto b1
	}
	eP = eD
	c = eE
b2:
	jS = m.G1
	if jS == 0 {
		goto b3
	}
	a7 = eP
	b7 = eG
b4:
	jT = m.G1
	if jT == 0 {
		goto b5
	}
	eX = eC
	eY = a7
	eZ = eF
	e0 = b7
	e1 = eH
	e2 = eI
	b9 = eJ
	e3 = eK
b6:
	a9 = ae
	B = eX
	ba = eY
	h = eZ
	aG = e0
	W = e1
	F = e2
	X = b6
	bb = e3
	af = eL
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = m.G1
	if jU == 0 {
		goto b7
	}
	u = a9
	ca = ba
b8:
	jW = m.G1
	if jW == 0 {
		goto b9
	}
	L = ca
	bd = aG
ca:
	jZ = m.G1
	if jZ == 0 {
		goto cb
	}
	cl = u
	v = B
	G = bd
	E = X
	av = af
cc:
	j6 = m.G1
	if j6 == 0 {
		goto cd
	}
	bh = cl
	ai = av
ce:
	ka = m.G1
	fs = 0
	if base.B2i32(ka == fs)|base.B2i32(eM == fs) != 0 {
		goto cf
	}
	aj = bh
cg:
	kd = m.G1
	if kd == 0 {
		goto ch
	}
	fv = aj
ci:
	fw = fv
	aK = ai
cj:
	kf = m.G1
	if kf == 0 {
		goto ck
	}
	fB = fw
	cq = aK
cl:
	ki = m.G1
	if ki == 0 {
		goto cm
	}
	N = fB
	bi = cq
cn:
	kk = m.G1
	if kk == 0 {
		goto co
	}
	fH = N
	fI = v
	fJ = G
	cw = E
	fK = bi
cp:
	ko = m.G1
	if ko == 0 {
		goto cq
	}
	cO = fH
	cP = fI
	cQ = h
	cR = fJ
	cS = cw
	cT = fK
w:
	kB = m.G1
	if kB == 0 {
		goto cr
	}
	gb = cQ
	gc = W
cs:
	ak = cO
	al = cP
	am = gb
	an = cR
	ao = gc
	ap = F
	Z = cS
	aq = cT
d:
	kC = m.G1
	if kC == 0 {
		goto ct
	}
	bm = ak
	bn = Z
m:
	kE = m.G1
	if kE != 0 {
		goto cu
	}
	ge = 18893940
cv:
	cW = bm
	cX = ge
x:
	kF = m.G1
	if kF == 0 {
		goto cw
	}
	gf = cW
cx:
	I = gf
b:
	kG = m.G1
	if kG == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kQ = m.G1
	if kQ == 1 {
		j = cY
		k = cZ
		l = c0
		n = c1
		o = c2
		p = gg
		q = c3
		r = c4
		s = c5
		t = 3
		goto a
	}
	aa = cY
	az = cZ
	f = c0
	i = c1
	ab = c2
	bo = gi
	w = gh
	d = c3
	x = c4
	y = c5
	goto at
bX:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 52
	jw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(A)))
	jy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	jE = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jF = *(*int32)(unsafe.Add(a, uint32(A)+36))
	jG = *(*int32)(unsafe.Add(a, uint32(A)+40))
	jH = *(*int32)(unsafe.Add(a, uint32(A)+44))
	jI = *(*int32)(unsafe.Add(a, uint32(A)+48))
	jJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = jx
	eC = jy
	eD = jz
	eE = jA
	eF = jB
	eG = jC
	eH = jD
	eI = jE
	au = jJ
	eJ = jF
	b6 = jG
	eK = jH
	eL = jI
	goto bY
cz:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = b9
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = ai
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 52
	cY = U
	cZ = K
	c0 = R
	c1 = S
	c2 = as
	gg = aF
	gh = T
	c3 = z
	c4 = at
	c5 = ar
	gi = 0
	goto y
bZ:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eM = jQ
	goto b0
b1:
	eN = m.G0
	eO = eN - 8208
	m.G0 = eO
	eP = eN
	c = eO
	goto b2
b3:
	if ae == 0 {
		goto cA
	}
	eQ = 4097
	m.StepsLeft = b - 1
	eR = Fn9733(m, ae, 0, eQ)
	a = m.M
	b = m.StepsLeft
	if eR != 0 {
		goto cB
	}
	a6 = eQ
cC:
	if a6 == 0 {
		goto cD
	}
	a7 = a6
	b7 = base.B2i32(4096 <= uint32(a6))
	goto b4
cA:
	*(*int32)(unsafe.Add(a, _consts[34])) = 28
	I = 0
	goto b
cB:
	a6 = eR - ae
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[34])) = 44
	I = 0
	goto b
b5:
	if b7 != 0 {
		bm = ae
		bn = b6
		goto m
	}
	eS = 4096 - a7
	b8 = a7 + 1
	eT = 0
	eU = base.B2i32(b8 == eT)
	if eU == eT {
		goto cE
	}
	eW = eU
cF:
	a8 = 0
	eX = eS
	eY = b8
	eZ = a8
	e0 = eW
	e1 = a8
	e2 = a8
	b9 = c - 1
	e3 = a8
	goto b6
cE:
	eV = eS + (c + 4096)
	base.MemoryCopy(m, eV, ae, b8)
	eW = eV
	goto cF
b7:
	e4 = B + (c + 4096)
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	u = e4
	ca = base.B2i32(jV != 47)
	goto b8
b9:
	if ca == 0 {
		goto cG
	}
	if u&3 == 0 {
		ag = u
		goto e
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if e9 == 0 {
		goto cH
	}
	if e9 != 47 {
		goto cI
	}
	cj = u
z:
	fl = cj - u
	L = fl
	bd = base.B2i32(W|fl == 0)
	goto ca
cG:
	cb = 1
	e5 = B + cb
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(e5+(c+4096)))))
	e6 = 47
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e6)
	if jX != e6 {
		cc = u
		cd = cb
		goto A
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	e8 = base.B2i32(e7 == 47)
	if e7 == 47 {
		cc = e8
		cd = cb
		goto A
	}
	jY = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(jY)
	cc = e8
	cd = 2
A:
	ak = cc
	al = e5
	am = cd
	an = aG
	ao = 0
	ap = 0
	Z = X
	aq = af
	goto d
c:
	cj = Y
	goto z
e:
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	fe = -2139062144
	if (16843008-ce|ce)&fe != fe {
		ci = ag
		goto B
	}
	cf = ag
	ff = ce
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = ff ^ 791621423
	fh = -2139062144
	if (16843008-fg|fg)&fh != fh {
		ci = cf
		goto B
	}
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	fi = -2139062144
	if (16843008-ch|ch)&fi == fi {
		cf = cg
		ff = ch
		goto cJ
	}
	ci = cg
B:
	fj = ci - 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = fj + 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fk == 0 {
		Y = bc
		goto c
	}
	if fk != 47 {
		fj = bc
		goto cK
	}
	Y = bc
	goto c
cI:
	aH = u + 1
	if aH&3 == 0 {
		goto cL
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if fa == 0 {
		Y = aH
		goto c
	}
	if fa == 47 {
		Y = aH
		goto c
	}
	aI = u + 2
	if aI&3 == 0 {
		goto cM
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if fb == 0 {
		Y = aI
		goto c
	}
	if fb == 47 {
		Y = aI
		goto c
	}
	fc = 3
	aJ = u + fc
	if aJ&fc == 0 {
		goto cN
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fd == 0 {
		Y = aJ
		goto c
	}
	if fd == 47 {
		Y = aJ
		goto c
	}
	ag = u + 4
	goto e
cH:
	cj = u
	goto z
cL:
	ag = aH
	goto e
cM:
	ag = aI
	goto e
cN:
	ag = aJ
	goto e
cb:
	if bd != 0 {
		fH = u
		fI = B
		fJ = bd
		cw = X
		fK = af
		goto cp
	}
	j0 = base.B2i32(L != 1)
	if L != 1 {
		goto cO
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	j1 = base.B2i32(fm != 46)
	if fm == 46 {
		ak = j1
		al = B + 1
		am = h
		an = j0
		ao = W
		ap = F
		Z = X
		aq = af
		goto d
	}
cO:
	if h == 0 {
		be = B
		ah = L
		goto C
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h-1))))
	if j2 == 47 {
		be = B
		ah = L
		goto C
	}
	j3 = base.B2i32(B == 0)
	if B == 0 {
		bm = j3
		bn = X
		goto m
	}
	fn = 1
	fo = B - fn
	j4 = 47
	*(*uint8)(unsafe.Add(a, uint32(fo+(c+4096)))) = uint8(j4)
	be = fo
	ah = L + fn
C:
	fp = 18893940
	ck = ah + h
	if 4095 < uint32(ck) {
		cW = ah
		cX = fp
		goto x
	}
	if ah != 0 {
		goto cP
	}
cQ:
	j5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ck))) = uint8(j5)
	cl = base.B2i32(L != 2)
	v = ah + be
	G = ck
	E = fp
	av = 1
	goto cc
cP:
	base.MemoryCopy(m, c+h, c+4096+be, ah)
	goto cQ
cd:
	if cl != 0 {
		bg = av
		goto n
	}
	fq = v + (c + 4096)
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(fq-2))))
	if j7 != 46 {
		bg = av
		goto n
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fq-1))))
	if j8 != 46 {
		bg = av
		goto n
	}
	fr = base.B2i32(uint32(F*3) < uint32(h))
	if fr == 0 {
		goto cR
	}
	bf = 0
	j9 = base.B2i32(W == bf)
	if W == bf {
		fw = j9
		aK = bf
		goto cj
	}
	bg = bf
n:
	bh = c + 4096
	ai = bg
	goto ce
cR:
	ak = fr
	al = v
	am = G
	an = G
	ao = W
	ap = F + 1
	Z = E
	aq = av
	goto d
cf:
	m.StepsLeft = b - 1
	kb = Fn9624(m, c, bh, v)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto cz
	}
	aj = kb
	goto cg
ch:
	if aj == v {
		cW = aj
		cX = E
		goto x
	}
	if aj == 0 {
		goto cS
	}
	if 0 <= aj {
		N = aj
		bi = ai
		goto cn
	}
	ft = 0
	ke = *(*int32)(unsafe.Add(a, _consts[34]))
	if ke != 28 {
		I = ft
		goto b
	}
	if ai != 0 {
		fB = ft
		cq = ai
		goto cl
	}
	fu = base.B2i32(h == 0)
	if h == 0 {
		cO = fu
		cP = v
		cQ = h
		cR = G
		cS = E
		cT = ai
		goto w
	}
	fv = fu
	goto ci
cS:
	*(*int32)(unsafe.Add(a, _consts[34])) = 44
	I = 0
	goto b
ck:
	aw = h
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aw+b9))))
	if kg != 47 {
		goto cU
	}
	cn = 0
	fz = base.B2i32(aw != 1)
	if fz == cn {
		goto cV
	}
	co = aw - 1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if kh == 47 {
		goto cW
	}
	cp = co
cX:
	if aw != 2 {
		goto cY
	}
	fA = cp
cZ:
	ak = co
	al = v
	am = fA
	an = cp
	ao = cn
	ap = F
	Z = E
	aq = aK
	goto d
cU:
	cm = aw - 1
	fx = 0
	fy = base.B2i32(cm == fx)
	if fy == fx {
		aw = cm
		goto cT
	}
	cO = fy
	cP = v
	cQ = cm
	cR = G
	cS = E
	cT = aK
	goto w
cV:
	ak = fz
	al = v
	am = 1
	an = G
	ao = cn
	ap = F
	Z = E
	aq = aK
	goto d
cW:
	cp = 2
	goto cX
cY:
	fA = co
	goto cZ
cm:
	if L != 0 {
		goto c0
	}
	fC = h
c1:
	fD = v + (c + 4096)
	kj = int32(*(*int8)(unsafe.Add(a, uint32(fD))))
	ak = fD
	al = v
	am = fC
	an = G
	ao = kj
	ap = F
	Z = E
	aq = cq
	goto d
c0:
	fC = G
	goto c1
co:
	cr = bb + 1
	if cr == 40 {
		goto c2
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(N+c+4095))))
	if kl == 47 {
		goto c3
	}
	fE = G
	fF = v
c4:
	cu = fF - N
	kn = base.B2i32(N == 0)
	if N == 0 {
		a9 = N
		B = cu
		ba = kn
		aG = fE
		X = E
		bb = cr
		af = bi
		goto l
	}
	cv = c + 4096
	fG = cu + cv
	base.MemoryCopy(m, fG, cv, N)
	a9 = N
	B = cu
	ba = cv
	aG = fG
	X = E
	bb = cr
	af = bi
	goto l
c2:
	*(*int32)(unsafe.Add(a, _consts[34])) = 32
	I = 0
	goto b
c3:
	cs = v
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = cs + 1
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cs+(c+4096)))))
	if km == 47 {
		cs = ct
		goto c5
	}
	fE = ct
	fF = ct - 1
	goto c4
cq:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(fL)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if kp == 47 {
		cL = h
		goto D
	}
	fM = c + 4096
	cx = *(*int32)(unsafe.Add(a, _consts[53]))
	if fM == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	kq = Fn9743(m, cx)
	a = m.M
	b = m.StepsLeft
	if 4097 < uint32(kq+1) {
		goto c7
	}
	m.StepsLeft = b - 1
	kr = Fn9739(m, fM, cx)
	a = m.M
	b = m.StepsLeft
	fO = kr
c8:
	cy = fO
E:
	if cy == 0 {
		I = fL
		goto b
	}
	cz = c + 4096
	if cz&3 == 0 {
		ax = cz
		goto g
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	if ks == 0 {
		goto c9
	}
	cA = c + 4097
	if cA&3 == 0 {
		ax = cA
		goto g
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	if kt == 0 {
		aL = cA
		goto h
	}
	cB = c + 4098
	if cB&3 == 0 {
		ax = cB
		goto g
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	if ku == 0 {
		aL = cB
		goto h
	}
	cC = c + 4099
	if cC&3 == 0 {
		ax = cC
		goto g
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	if kv == 0 {
		aL = cC
		goto h
	}
	cD = c + 4100
	if cD&3 != 0 {
		aL = cD
		goto h
	}
	ax = cD
g:
	fP = ax - 5
	fQ = ax - 4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 4
	fS = fP + fR
	cE = fQ + fR
	fT = *(*int32)(unsafe.Add(a, uint32(cE)))
	fU = -2139062144
	if (16843008-fT|fT)&fU == fU {
		fP = fS
		fQ = cE
		goto da
	}
	fV = fS
	cF = cE
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = 1
	fX = fV + fW
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if kw != 0 {
		fV = fX
		cF = cF + fW
		goto db
	}
	aL = fX
h:
	cG = aL - cz
dc:
	if F == 0 {
		goto dd
	}
	bj = cG
	cH = 0
	fY = F
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(bj) {
		goto df
	}
	f1 = bj
dg:
	f2 = f1
	f3 = 0
dh:
	f4 = cH + 2
	if uint32(f4) < uint32(h) {
		goto di
	}
	cI = f4
dj:
	f5 = f2 + f3
	f6 = fY - 1
	if f6 != 0 {
		bj = f5
		cH = cI
		fY = f6
		goto de
	}
	aM = f5
	bl = cI
dk:
	cJ = h - bl
	if bl == h {
		ay = aM
		goto F
	}
	f7 = aM + (c + 4096)
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(f7-1))))
	if ky == 47 {
		ay = aM
		goto F
	}
	kz = 47
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(kz)
	ay = aM + 1
F:
	cK = cJ + ay
	if uint32(cK-4095) < 4294963200 {
		bm = cJ
		bn = cw
		goto m
	}
	f8 = cJ + 1
	if f8 != 0 {
		goto dl
	}
dm:
	if ay == 0 {
		cL = cK
		goto D
	}
	base.MemoryCopy(m, c, c+4096, ay)
	cL = cK
D:
	if au != 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	kA = Fn9743(m, c)
	a = m.M
	b = m.StepsLeft
	cM = kA + 1
	m.StepsLeft = b - 1
	cN = Fn9751(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto G
	}
	if cM == 0 {
		goto G
	}
	base.MemoryCopy(m, cN, c, cM)
G:
	I = cN
	goto b
c6:
	m.StepsLeft = b - 1
	fN = Fn9741(m, cx)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		fO = fN
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 48
	cy = 0
	goto E
c7:
	*(*int32)(unsafe.Add(a, _consts[34])) = 68
	cy = 0
	goto E
c9:
	cG = 0
	goto dc
dd:
	aM = cG
	bl = 0
	goto dk
df:
	bk = bj
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c+4095+bk))))
	if kx == 47 {
		f2 = bk
		f3 = -1
		goto dh
	}
	fZ = 1
	f0 = bk - fZ
	if uint32(fZ) < uint32(f0) {
		bk = f0
		goto do
	}
	f1 = 1
	goto dg
di:
	cI = cH + 3
	goto dj
dl:
	base.MemoryCopy(m, ay+c, bl+c, f8)
	goto dm
dn:
	f9 = cL + 1
	if f9 != 0 {
		base.MemoryCopy(m, au, c, f9)
		I = au
		goto b
	}
	I = au
	goto b
cr:
	ga = 0
	gb = ga
	gc = ga
	goto cs
ct:
	cU = al
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU + 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cU+(c+4096)))))
	kD = base.B2i32(gd == 47)
	if gd == 47 {
		cU = cV
		goto dp
	}
	a9 = kD
	B = cV - 1
	ba = cV
	h = am
	aG = an
	W = ao
	F = ap
	X = Z
	af = aq
	goto l
cu:
	ge = bn
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(cX))) = 37
	gf = 0
	goto cx
cy:
	m.G0 = c + 8208
	cY = U
	cZ = K
	c0 = R
	c1 = S
	c2 = as
	gg = aF
	gh = T
	c3 = z
	c4 = at
	c5 = ar
	gi = I
	goto y
au:
	if bo != 0 {
		gs = aa
		gt = az
		e = bo
		goto aJ
	}
	kS = *(*int32)(unsafe.Add(a, _consts[34]))
	bp = base.B2i32(kS == 58)
	goto av
aw:
	if bp != 0 {
		bs = bp
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, _consts[34]))
	kU = base.B2i32(gj == 54)
	if gj == 54 {
		bs = kU
		goto s
	}
	gk = *(*int32)(unsafe.Add(a, _consts[34]))
	kV = base.B2i32(gk != 44)
	if gk != 44 {
		c7 = aa
		bt = kV
		goto t
	}
	bq = d + 8
	goto ax
ay:
	m.StepsLeft = b - 1
	kX = Fn4183(m, ab, bq)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		j = aa
		k = az
		l = f
		n = i
		o = ab
		p = bq
		q = d
		r = x
		s = y
		t = 4
		goto a
	}
	br = kX
	goto az
aA:
	gl = base.B2i32(br < 0)
	if br < 0 {
		c7 = aa
		bt = gl
		goto t
	}
	gm = gl
	goto aB
aC:
	m.StepsLeft = b - 1
	k1 = Fn4202(m, aa, az, f, i)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		j = aa
		k = az
		l = f
		n = i
		o = ab
		p = bs
		q = d
		r = x
		s = y
		t = 5
		goto a
	}
	c6 = k1
	goto aD
aE:
	k5 = base.B2i32(i == 0)
	if i == 0 {
		aY = 2
		aZ = d
		goto f
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[34]))
	bu = k6
	c8 = k5
	goto aF
aG:
	k8 = m.G1
	if k8 == 2 {
		goto dq
	}
	bv = 16850658
	da = bu
	db = ab
dr:
	lg = m.G1
	if lg == 2 {
		goto ds
	}
	dc = 0
dt:
	ln = m.G1
	gn = 0
	if base.B2i32(ln == gn)|base.B2i32(dc == gn) != 0 {
		goto du
	}
	dd = bv
dv:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(dc == 1) != 0 {
		goto dw
	}
dx:
	ls = m.G1
	if ls == 0 {
		goto dy
	}
dz:
	lC = m.G1
	if lC == 1 {
		j = bu
		k = c8
		l = f
		n = i
		o = ab
		p = bt
		q = d
		r = x
		s = y
		t = 6
		goto a
	}
	goto aH
dq:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 12
	lc = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(c9)))
	le = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	bv = ld
	da = le
	db = lf
	goto dr
H:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = gr
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(de))) = gq
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = db
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 12
	goto dz
ds:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dc = lm
	goto dt
du:
	m.StepsLeft = b - 1
	lo = Fn3993(m, bv, da, db)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		gq = bv
		gr = 0
		goto H
	}
	dd = lo
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4016(m, dd)
	a = m.M
	b = m.StepsLeft
	gp = 1
	lr = m.G1
	if lr == gp {
		gq = dd
		gr = gp
		goto H
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if e&3 == 0 {
		aA = e
		goto i
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if lF == 0 {
		goto dA
	}
	bw = e + 1
	if bw&3 == 0 {
		aA = bw
		goto i
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if lG == 0 {
		aN = bw
		goto j
	}
	bx = e + 2
	if bx&3 == 0 {
		aA = bx
		goto i
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if lH == 0 {
		aN = bx
		goto j
	}
	gu = 3
	by = e + gu
	if by&gu == 0 {
		aA = by
		goto i
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if lI == 0 {
		aN = by
		goto j
	}
	df = e + 4
	if df&3 != 0 {
		aN = df
		goto j
	}
	aA = df
i:
	gv = aA - 5
	gw = aA - 4
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 4
	gy = gv + gx
	dg = gw + gx
	gz = *(*int32)(unsafe.Add(a, uint32(dg)))
	gA = -2139062144
	if (16843008-gz|gz)&gA == gA {
		gv = gy
		gw = dg
		goto dB
	}
	gB = gy
	dh = dg
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = 1
	gD = gB + gC
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if lJ != 0 {
		gB = gD
		dh = dh + gC
		goto dC
	}
	aN = gD
j:
	gE = aN - e
dD:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[58]))
	if gG < gF {
		di = gF
		goto I
	}
	gH = gG & 16777215
	lK = *(*int32)(unsafe.Add(a, _consts[59]))
	if lK <= gH {
		di = 0
		goto I
	}
	lL = *(*int32)(unsafe.Add(a, uint32(gH<<4)+uint32(_consts[60])))
	di = lL
I:
	bz = gE
	bA = di
	goto aL
dA:
	gE = 0
	goto dD
aM:
	gI = 0
	lN = m.G1
	if lN == 2 {
		goto dE
	}
	bC = e
	dj = bz
	dk = bA
	gJ = gI
dF:
	lW = m.G1
	if lW == 2 {
		goto dG
	}
	gK = gI
dH:
	l7 = m.G1
	if l7 == 0 {
		goto dI
	}
	dl = gJ
dJ:
	l9 = m.G1
	gL = 0
	if base.B2i32(l9 == gL)|base.B2i32(gK == gL) != 0 {
		goto dK
	}
	gM = bC
dL:
	mc = m.G1
	if mc == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mm = m.G1
	if mm == 1 {
		j = bz
		k = bA
		l = f
		n = i
		o = ab
		p = e
		q = d
		r = x
		s = y
		t = 7
		goto a
	}
	aB = gN
	goto aN
dE:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 16
	lR = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bB)))
	lT = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = lS
	dj = lT
	dk = lU
	gJ = lV
	goto dF
dN:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dl
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 16
	gN = 0
	goto J
dG:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	gK = l6
	goto dH
dI:
	l8 = *(*int32)(unsafe.Add(a, _consts[61]))
	dl = l8
	goto dJ
dK:
	m.StepsLeft = b - 1
	ma = Fn7417(m, dl, bC, dj, dk)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dN
	}
	gM = ma
	goto dL
dM:
	gN = gM
	goto J
aO:
	m.StepsLeft = b - 1
	Fn9752(m, e)
	a = m.M
	b = m.StepsLeft
	gO = aB + 16
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if mo&32 != 0 {
		goto dO
	}
	dm = gO
dP:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dm
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 8
	bE = d + 152
	ac = dm
	goto aP
dO:
	mp = *(*int32)(unsafe.Add(a, uint32(gO)))
	dm = mp
	goto dP
aQ:
	m.StepsLeft = b - 1
	mr = Fn7982(m, 2310, bE, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		j = aB
		k = bE
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 8
		goto a
	}
	dn = mr
	goto aR
aS:
	bF = dn
	goto aT
aU:
	if bF != 0 {
		H = aB
		gT = bF
		goto aZ
	}
	if i == 0 {
		aY = 2
		aZ = d
		goto f
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = *(*int32)(unsafe.Add(a, _consts[34]))
	bG = mw
	bH = mv
	goto aV
aW:
	my = m.G1
	if my == 2 {
		goto dQ
	}
	bI = 16850658
	dp = bG
	dq = bH
dR:
	mG = m.G1
	if mG == 2 {
		goto dS
	}
	dr = 0
dT:
	mN = m.G1
	gP = 0
	if base.B2i32(mN == gP)|base.B2i32(dr == gP) != 0 {
		goto dU
	}
	ds = bI
dV:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(dr == 1) != 0 {
		goto dW
	}
dX:
	mS = m.G1
	if mS == 0 {
		goto dY
	}
dZ:
	m2 = m.G1
	if m2 == 1 {
		j = bG
		k = bH
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 9
		goto a
	}
	goto aX
dQ:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 12
	mC = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(do)))
	mE = *(*int32)(unsafe.Add(a, uint32(do)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(do)+8))
	bI = mD
	dp = mE
	dq = mF
	goto dR
K:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gS
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = gR
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = dq
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	goto dZ
dS:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	dr = mM
	goto dT
dU:
	m.StepsLeft = b - 1
	mO = Fn3993(m, bI, dp, dq)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		gR = bI
		gS = 0
		goto K
	}
	ds = mO
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn4016(m, ds)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	mR = m.G1
	if mR == gQ {
		gR = ds
		gS = gQ
		goto K
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aO = gT
	goto a1
a2:
	gU = m4
	goto a3
a4:
	gV = 0
	m7 = m.G1
	if m7 == 2 {
		goto d0
	}
	bJ = H
	gX = gV
d1:
	ne = m.G1
	if ne != 0 {
		goto d2
	}
	du = 0
d3:
	nf = m.G1
	ng = m.G1
	if ng == 2 {
		goto d4
	}
	gY = gV
d5:
	if base.B2i32(nf == 0)|base.B2i32(gY == 0) != 0 {
		goto d6
	}
	dv = bJ
d7:
	np = m.G1
	if np == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nB = m.G1
	if nB == 1 {
		j = H
		k = aO
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 10
		goto a
	}
	bK = g1
	goto a5
d9:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bJ
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = du
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 8
	g1 = 0
	goto L
d0:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 8
	nb = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(gW)))
	nd = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bJ = nc
	gX = nd
	goto d1
d2:
	du = gX
	goto d3
d4:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	gY = nm
	goto d5
d6:
	m.StepsLeft = b - 1
	nn = Fn3462(m, bJ)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto d9
	}
	dv = nn
	goto d7
d8:
	if dv < 0 {
		dw = du
		goto M
	}
	gZ = dv & 16777215
	nq = *(*int32)(unsafe.Add(a, _consts[59]))
	if nq <= gZ {
		dw = 0
		goto M
	}
	nr = *(*int32)(unsafe.Add(a, uint32(gZ<<4)+uint32(_consts[60])))
	dw = nr
M:
	g1 = dw
	goto L
a6:
	g2 = base.B2i32(bK == f)
	if bK == f {
		D = H
		dG = g2
		goto u
	}
	dx = g2
	goto a7
a8:
	m.StepsLeft = b - 1
	nE = Fn7432(m, H)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		j = H
		k = dx
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 11
		goto a
	}
	aP = nE
	goto a9
ba:
	g3 = nG
	goto bb
bc:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(w == 12) != 0 {
		goto ea
	}
	g9 = H
eb:
	bM = g9
	goto bd
ea:
	g4 = 0
	nI = m.G1
	if nI == 2 {
		goto ec
	}
	bL = H
	dz = g4
	dA = f
ed:
	nQ = m.G1
	nR = m.G1
	if nR == 2 {
		goto ee
	}
	g5 = g4
ef:
	if base.B2i32(nQ == 0)|base.B2i32(g5 == 0) != 0 {
		goto eg
	}
	g7 = bL
eh:
	n0 = m.G1
	if n0 == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oa = m.G1
	if oa == 1 {
		j = H
		k = aP
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 12
		goto a
	}
	g9 = g8
	goto eb
ec:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 12
	nM = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(dy)))
	nO = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bL = nN
	dz = nO
	dA = nP
	goto ed
ej:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = g6
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bL
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dA
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 12
	g8 = 0
	goto N
ee:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	g5 = nX
	goto ef
eg:
	g6 = 0
	m.StepsLeft = b - 1
	nY = Fn7446(m, bL, dz, dA, g6, 2)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		goto ej
	}
	g7 = nY
	goto eh
ei:
	g8 = g7
	goto N
be:
	oc = m.G1
	if oc == 2 {
		goto ek
	}
	aQ = bM
	aR = f
el:
	oj = m.G1
	if oj == 2 {
		goto em
	}
	dC = 0
en:
	oq = m.G1
	if aR != 0 {
		goto eo
	}
	hb = 1
ep:
	if hb != 0 {
		goto eq
	}
	bN = aQ
er:
	ov = m.G1
	if ov == 0 {
		goto es
	}
	dE = aR
et:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(dC == 1) != 0 {
		goto eu
	}
	hf = bN
ev:
	oA = m.G1
	if oA == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	oK = m.G1
	if oK == 1 {
		j = bM
		k = aP
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 13
		goto a
	}
	hk = dF
	goto bf
ek:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 8
	og = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(og)))
	oh = *(*int32)(unsafe.Add(a, uint32(ha)))
	oi = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	aQ = oh
	aR = oi
	goto el
O:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = hi
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hg
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = hh
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 8
	dF = 0
	goto o
em:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	dC = op
	goto en
eo:
	hb = oq
	goto ep
eq:
	or = m.G1
	hc = 0
	if base.B2i32(or == hc)|base.B2i32(dC == hc) != 0 {
		goto ex
	}
	dD = aQ
ey:
	ou = m.G1
	if ou == 0 {
		goto ez
	}
	bN = dD
	goto er
ex:
	hd = 0
	m.StepsLeft = b - 1
	os = Fn3491(m, aQ, hd)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		hg = aQ
		hh = aR
		hi = hd
		goto O
	}
	dD = os
	goto ey
ez:
	dF = dD
	goto o
es:
	ow = *(*int32)(unsafe.Add(a, uint32(aR+68)))
	dE = ow & 16777215
	goto et
eu:
	m.StepsLeft = b - 1
	oy = Fn3491(m, bN, dE)
	a = m.M
	b = m.StepsLeft
	he = 1
	oz = m.G1
	if oz == he {
		hg = bN
		hh = dE
		hi = he
		goto O
	}
	hf = oy
	goto ev
ew:
	dF = hf
	goto o
bg:
	hl = *(*int32)(unsafe.Add(a, uint32(D)))
	dH = hl
	aS = hl & 3145728
	goto bh
bi:
	hm = oM
	goto bj
bk:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(w == 14) != 0 {
		goto eA
	}
	hB = aS
eB:
	bT = hB
	goto bl
eA:
	bO = 0
	oO = m.G1
	if oO == 2 {
		goto eC
	}
	O = D
	hn = bO
	ho = bO
	dI = bO
eD:
	oX = m.G1
	if oX == 2 {
		goto eE
	}
	dJ = bO
eF:
	o4 = m.G1
	if o4 == 0 {
		goto eG
	}
	bQ = hn
	dK = ho
eH:
	o6 = m.G1
	if bQ != 0 {
		goto eI
	}
	hr = 1
eJ:
	dL = 0
	o7 = m.G1
	if base.B2i32(o7 == dL)|base.B2i32(dJ == dL) != 0 {
		goto eK
	}
	hs = dL
eL:
	if hs != 0 {
		goto eM
	}
	dM = dK
eN:
	pa = m.G1
	if pa == 0 {
		goto eO
	}
	bR = bQ
	dN = dM
	dO = dI
eP:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(dJ == 1) != 0 {
		goto eQ
	}
	dP = bR
eR:
	pi = m.G1
	if pi == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pt = m.G1
	if pt == 1 {
		j = D
		k = dH
		l = f
		n = i
		o = aS
		p = e
		q = d
		r = x
		s = y
		t = 14
		goto a
	}
	hB = hA
	goto eB
eC:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 16
	oS = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(bP)))
	oU = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	O = oT
	hn = oW
	ho = oU
	dI = oV
	goto eD
Q:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = hz
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = O
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = hy
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 16
	hA = 0
	goto P
eE:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	dJ = o3
	goto eF
eG:
	o5 = *(*int32)(unsafe.Add(a, uint32(O)))
	hp = 127
	hq = int32(uint32(o5)>>22) & hp
	bQ = base.B2i32(hq != hp)
	dK = hq
	goto eH
eI:
	hr = o6
	goto eJ
eK:
	hs = hr
	goto eL
eM:
	m.StepsLeft = b - 1
	o8 = Fn3462(m, O)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		hw = bQ
		hx = dK
		hy = dI
		hz = 0
		goto Q
	}
	dM = o8
	goto eN
eO:
	ht = O + 16
	m.StepsLeft = b - 1
	pb = Fn3469(m, dM)
	a = m.M
	b = m.StepsLeft
	pc = *(*int32)(unsafe.Add(a, uint32(O+12)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if pd&32 != 0 {
		goto eT
	}
	hu = ht
eU:
	bR = hu
	dN = pb
	dO = pc
	goto eP
eT:
	pe = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = pe
	goto eU
eQ:
	m.StepsLeft = b - 1
	pg = Fn7430(m, bR, dO, dN)
	a = m.M
	b = m.StepsLeft
	hv = 1
	ph = m.G1
	if ph == hv {
		hw = bR
		hx = dN
		hy = dO
		hz = hv
		goto Q
	}
	dP = pg
	goto eR
eS:
	pj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = pj&-3145729 | dP
	hA = dP
	goto P
bm:
	dQ = dH
	goto bn
bo:
	if dQ != 0 {
		goto k
	}
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[58]))
	if hD < hC {
		dR = hC
		goto R
	}
	hE = hD & 16777215
	pw = *(*int32)(unsafe.Add(a, _consts[59]))
	if pw <= hE {
		dR = 0
		goto R
	}
	px = *(*int32)(unsafe.Add(a, uint32(hE<<4)+uint32(_consts[60])))
	dR = px
R:
	bU = dR
	goto bp
bq:
	pz = m.G1
	if pz == 2 {
		goto eV
	}
	aT = D
	aU = bU
eW:
	pG = m.G1
	if pG == 2 {
		goto eX
	}
	dS = 0
eY:
	pN = m.G1
	if aU != 0 {
		goto eZ
	}
	hG = 1
e0:
	if hG != 0 {
		goto e1
	}
	bV = aT
e2:
	pS = m.G1
	if pS == 0 {
		goto e3
	}
	dU = aU
e4:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(dS == 1) != 0 {
		goto e5
	}
	hK = bV
e6:
	pX = m.G1
	if pX == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p7 = m.G1
	if p7 == 1 {
		j = D
		k = bU
		l = f
		n = i
		o = bT
		p = e
		q = d
		r = x
		s = y
		t = 15
		goto a
	}
	hP = dV
	goto br
eV:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 8
	pD = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(hF)))
	pF = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	aT = pE
	aU = pF
	goto eW
S:
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = hN
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 4
	p3 = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hL
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = hM
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 8
	dV = 0
	goto p
eX:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	dS = pM
	goto eY
eZ:
	hG = pN
	goto e0
e1:
	pO = m.G1
	hH = 0
	if base.B2i32(pO == hH)|base.B2i32(dS == hH) != 0 {
		goto e8
	}
	dT = aT
e9:
	pR = m.G1
	if pR == 0 {
		goto fa
	}
	bV = dT
	goto e2
e8:
	hI = 0
	m.StepsLeft = b - 1
	pP = Fn3491(m, aT, hI)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		hL = aT
		hM = aU
		hN = hI
		goto S
	}
	dT = pP
	goto e9
fa:
	dV = dT
	goto p
e3:
	pT = *(*int32)(unsafe.Add(a, uint32(aU+68)))
	dU = pT & 16777215
	goto e4
e5:
	m.StepsLeft = b - 1
	pV = Fn3491(m, bV, dU)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	pW = m.G1
	if pW == hJ {
		hL = bV
		hM = dU
		hN = hJ
		goto S
	}
	hK = pV
	goto e6
e7:
	dV = hK
	goto p
bs:
	hQ = *(*int32)(unsafe.Add(a, uint32(D)))
	dW = hQ
	aV = hQ & 3145728
	goto bt
bu:
	hR = p9
	goto bv
bw:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(w == 16) != 0 {
		goto fb
	}
	h6 = aV
fc:
	d5 = h6
	goto bx
fb:
	bW = 0
	qb = m.G1
	if qb == 2 {
		goto fd
	}
	P = D
	hS = bW
	hT = bW
	dX = bW
fe:
	qk = m.G1
	if qk == 2 {
		goto ff
	}
	dY = bW
fg:
	qr = m.G1
	if qr == 0 {
		goto fh
	}
	bY = hS
	dZ = hT
fi:
	qt = m.G1
	if bY != 0 {
		goto fj
	}
	hW = 1
fk:
	d0 = 0
	qu = m.G1
	if base.B2i32(qu == d0)|base.B2i32(dY == d0) != 0 {
		goto fl
	}
	hX = d0
fm:
	if hX != 0 {
		goto fn
	}
	d1 = dZ
fo:
	qx = m.G1
	if qx == 0 {
		goto fp
	}
	bZ = bY
	d2 = d1
	d3 = dX
fq:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(dY == 1) != 0 {
		goto fr
	}
	d4 = bZ
fs:
	qF = m.G1
	if qF == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qQ = m.G1
	if qQ == 1 {
		j = D
		k = dW
		l = f
		n = i
		o = aV
		p = e
		q = d
		r = x
		s = y
		t = 16
		goto a
	}
	h6 = h5
	goto fc
fd:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 16
	qf = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(bX)))
	qh = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	qi = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	P = qg
	hS = qj
	hT = qh
	dX = qi
	goto fe
U:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = h4
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = P
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = h3
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 16
	h5 = 0
	goto T
ff:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	dY = qq
	goto fg
fh:
	qs = *(*int32)(unsafe.Add(a, uint32(P)))
	hU = 127
	hV = int32(uint32(qs)>>22) & hU
	bY = base.B2i32(hV != hU)
	dZ = hV
	goto fi
fj:
	hW = qt
	goto fk
fl:
	hX = hW
	goto fm
fn:
	m.StepsLeft = b - 1
	qv = Fn3462(m, P)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		h1 = bY
		h2 = dZ
		h3 = dX
		h4 = 0
		goto U
	}
	d1 = qv
	goto fo
fp:
	hY = P + 16
	m.StepsLeft = b - 1
	qy = Fn3469(m, d1)
	a = m.M
	b = m.StepsLeft
	qz = *(*int32)(unsafe.Add(a, uint32(P+12)))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if qA&32 != 0 {
		goto fu
	}
	hZ = hY
fv:
	bZ = hZ
	d2 = qy
	d3 = qz
	goto fq
fu:
	qB = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = qB
	goto fv
fr:
	m.StepsLeft = b - 1
	qD = Fn7430(m, bZ, d3, d2)
	a = m.M
	b = m.StepsLeft
	h0 = 1
	qE = m.G1
	if qE == h0 {
		h1 = bZ
		h2 = d2
		h3 = d3
		h4 = h0
		goto U
	}
	d4 = qD
	goto fs
ft:
	qG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = qG&-3145729 | d4
	h5 = d4
	goto T
by:
	if d5 != 3145728 {
		goto k
	}
	qS = *(*int32)(unsafe.Add(a, _consts[62]))
	d6 = qS
	goto bz
bA:
	qU = m.G1
	if qU == 2 {
		goto fw
	}
	aW = D
	aX = d6
fx:
	q1 = m.G1
	if q1 == 2 {
		goto fy
	}
	d7 = 0
fz:
	q8 = m.G1
	if aX != 0 {
		goto fA
	}
	h8 = 1
fB:
	if h8 != 0 {
		goto fC
	}
	d8 = aW
fD:
	rd = m.G1
	if rd == 0 {
		goto fE
	}
	d9 = aX
fF:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(d7 == 1) != 0 {
		goto fG
	}
fH:
	ri = m.G1
	if ri == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	rs = m.G1
	if rs == 1 {
		j = D
		k = d6
		l = f
		n = i
		o = d5
		p = e
		q = d
		r = x
		s = y
		t = 17
		goto a
	}
	goto k
fw:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 8
	qY = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(qY)))
	qZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	q0 = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	aW = qZ
	aX = q0
	goto fx
V:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = ig
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = id
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = ie
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 8
	goto q
fy:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	d7 = q7
	goto fz
fA:
	h8 = q8
	goto fB
fC:
	q9 = m.G1
	h9 = 0
	if base.B2i32(q9 == h9)|base.B2i32(d7 == h9) != 0 {
		goto fI
	}
	ib = aW
fJ:
	rc = m.G1
	if rc == 0 {
		goto q
	}
	d8 = ib
	goto fD
fI:
	ia = 0
	m.StepsLeft = b - 1
	ra = Fn3491(m, aW, ia)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		id = aW
		ie = aX
		ig = ia
		goto V
	}
	ib = ra
	goto fJ
fE:
	re = *(*int32)(unsafe.Add(a, uint32(aX+68)))
	d9 = re & 16777215
	goto fF
fG:
	m.StepsLeft = b - 1
	rg = Fn3491(m, d8, d9)
	a = m.M
	b = m.StepsLeft
	ic = 1
	rh = m.G1
	if rh == ic {
		id = d8
		ie = d9
		ig = ic
		goto V
	}
	goto fH
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 4
	goto bC
bD:
	m.G0 = aZ + 160
	m.StepsLeft = b
	return aY
}
func Fn4524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, kw, kx, ky, kz, kA, s, kB, kC, kD, kE, kF, kG, kH, cx, a2 int32
	var n, c, ex, ey, a3, kI, kJ, kK, kL, kM, kN, kO, d, kP, ez, a4 int32
	var o, kQ, cy, eA, eB, eC, cz, a5, kR, eD, eE, kS, kT, kU, kV, kW int32
	var eF, kX, kY, a6, eG, kZ, k0, k1, k2, k3, k4, k5, eH, k6, k7, a7 int32
	var k8, eI, cA, k9, la, v, lb, eJ, lc, eK, ld, le, lf, lg, lh, li int32
	var eL, lj, lk, ll, eM, lm, cB, ln, q, l, lo, a8, lp, eN, aw, w int32
	var eO, lq, lr, eP, ls, lt, lu, lv, lw, eQ, lx, ly, a9, eR, lz, lA int32
	var lB, lC, lD, lE, lF, eS, lG, lH, ba, lI, eT, cC, lJ, lK, x, lL int32
	var eU, lM, eV, lN, lO, lP, lQ, lR, lS, eW, lT, lU, lV, eX, eY, lW int32
	var eZ, bb, lX, lY, lZ, cD, l4, bc, l5, l6, l7, bd, e0, e1, cE, p int32
	var l8, l9, e2, ma, e3, mb, e4, mc, e5, md, e6, t, e7, me, e8, mf int32
	var e9, mg, fa, mh, fb, fc, be, cF, cG, mi, fd, mj, mk, ml, mm, mn int32
	var fe, mo, mp, bf, ff, mq, mr, ms, mt, mu, mv, mw, fg, mx, my, bg int32
	var mz, fh, cH, mA, mB, y, mC, fi, mD, fj, mE, mF, mG, mH, mI, mJ int32
	var fk, mK, mL, mM, fl, mN, fm, bh, bi, bj, mO, mP, mQ, fn, mR, bk int32
	var fo, fp, fq, cI, cJ, cK, mS, mT, mU, fr, cL, fs, ft, cM, bl, cN int32
	var mV, fu, mW, mX, mY, mZ, m0, fv, m1, m2, bm, fw, m3, m4, m5, m6 int32
	var m7, m8, m9, fx, na, nb, bn, nc, fy, cO, nd, ne, z, nf, fz, ng int32
	var fA, nh, ni, nj, nk, nl, nm, fB, nn, no, np, fC, nq, cP, nr, ax int32
	var r, A, fD, ay, fE, ns, nt, nu, nv, fF, az, B, fG, nw, nx, fH int32
	var ny, nz, nA, nB, nC, fI, nD, nE, bo, fJ, nF, nG, nH, nI, nJ, nK int32
	var nL, fK, nM, nN, bp, nO, fL, cQ, nP, nQ, C, nR, fM, nS, fN, nT int32
	var nU, nV, nW, nX, nY, fO, nZ, n0, n1, fP, n2, fQ, bq, n3, n4, n5 int32
	var fR, n6, br, fS, fT, fU, fV, cR, cS, cT, cU, cV, n7, cW, fW, fX int32
	var cX, bs, n8, fY, n9, oa, ob, oc, od, fZ, oe, of, bt, f0, og, oh int32
	var oi, oj, ok, ol, om, f1, on, oo, bu, op, f2, cY, oq, or, D, os int32
	var f3, ot, f4, ou, ov, ow, ox, oy, oz, f5, oA, oB, oC, f6, oD, cZ int32
	var oE, aA, E, F, f7, aB, f8, oF, f9, aC, G, ga, oG, oH, gb, oI int32
	var oJ, oK, oL, oM, gc, oN, oO, bv, gd, oP, oQ, oR, oS, oT, oU, oV int32
	var ge, oW, oX, bw, oY, gf, c0, oZ, o0, H, o1, gg, o2, gh, o3, o4 int32
	var o5, o6, o7, o8, gi, o9, pa, pb, gj, pc, gk, bx, pd, pe, pf, gl int32
	var pg, by, gm, gn, gp, gq, c1, c2, c3, c4, c5, ph, c6, gr, gs, c7 int32
	var bz, pi, gt, pj, pk, pl, pm, pn, gu, po, pp, bA, gv, pq, pr, ps int32
	var pt, pu, pv, pw, gw, px, py, bB, pz, gx, c8, pA, pB, I, pC, gy int32
	var pD, gz, pE, pF, pG, pH, pI, pJ, gA, pK, pL, pM, gB, pN, c9, pO int32
	var aD, J, K, gC, aE, gD, pP, gE, aF, L, gF, pQ, pR, gG, pS, pT int32
	var pU, pV, pW, gH, pX, pY, bC, gI, pZ, p0, p1, p2, p3, p4, p5, gJ int32
	var p6, p7, bD, p8, gK, da, p9, qa, N, qb, gL, qc, gM, qd, qe, qf int32
	var qg, qh, qi, gN, qj, qk, ql, gO, qm, gP, bE, qn, qo, qp, gQ, qq int32
	var bF, gR, gS, gT, gU, db, dc, dd, de, df, qr, dg, gV, gW, dh, bG int32
	var qs, gX, qt, qu, qv, qw, qx, gY, qy, qz, bH, gZ, qA, qB, qC, qD int32
	var qE, qF, qG, g0, qH, qI, bI, qJ, g1, di, qK, qL, O, qM, g2, qN int32
	var g3, qO, qP, qQ, qR, qS, qT, g4, qU, qV, qW, g5, qX, dj, qY, aG int32
	var P, Q, g6, aH, R, qZ, g7, aI, g8, q0, g9, q1, ha, q2, q3, q4 int32
	var q5, q6, hb, q7, q8, bJ, hc, q9, ra, rb, rc, rd, re, rf, hd, rg int32
	var rh, bK, ri, he, dk, rj, rk, S, rl, hf, rm, hg, rn, ro, rp, rq int32
	var rr, rs, hh, rt, ru, rv, hi, rw, hj, bL, rx, ry, rz, hk, rA, bM int32
	var hl, hm, hn, dl, dm, dn, do, dp, dq, rB, rC, rD, dr, ho, hp, ds int32
	var bN, rE, hq, rF, rG, rH, rI, rJ, hr, rK, rL, bO, hs, rM, rN, rO int32
	var rP, rQ, rR, rS, ht, rT, rU, bP, rV, hu, dt, rW, rX, T, rY, hv int32
	var rZ, hw, r0, r1, r2, r3, r4, r5, hx, r6, r7, r8, hy, r9, du, sa int32
	var dv, U, V, hz, aJ, aK, sb, sc, sd, hA, aL, W, hB, se, sf, hC int32
	var sg, sh, si, sj, sk, hD, sl, sm, bQ, hE, sn, so, sp, sq, sr, ss int32
	var st, hF, su, sv, bR, sw, hG, dw, sx, sy, X, sz, hH, sA, hI, sB int32
	var sC, sD, sE, sF, sG, hJ, sH, sI, sJ, hK, sK, hL, bS, sL, sM, sN int32
	var hM, sO, bT, hN, hO, hP, hQ, dx, dy, dz, dA, dB, sP, dC, hR, hS int32
	var dD, bU, sQ, hT, sR, sS, sT, sU, sV, hU, sW, sX, bV, hV, sY, sZ int32
	var s0, s1, s2, s3, s4, hW, s5, s6, bW, s7, hX, dE, s8, s9, Y, ta int32
	var hY, tb, hZ, tc, td, te, tf, tg, th, h0, ti, tj, tk, h1, tl, dF int32
	var tm, h2, Z, aa, h3, aM, aN, tn, h4, aO, ab, h5, to, tp, h6, tq int32
	var tr, ts, tt, tu, h7, tv, tw, bX, h8, tx, ty, tz, tA, tB, tC, tD int32
	var h9, tE, tF, bY, tG, ia, dG, tH, tI, ac, tJ, ib, tK, ic, tL, tM int32
	var tN, tO, tP, tQ, id, tR, tS, tT, ie, tU, ig, bZ, tV, tW, tX, ih int32
	var tY, b0, ii, ij, ik, il, dH, dI, dJ, dK, dL, tZ, dM, im, in, dN int32
	var b1, t0, io, t1, t2, t3, t4, t5, ip, t6, t7, b2, iq, t8, t9, ua int32
	var ub, uc, ud, ue, ir, uf, ug, b3, uh, is, dO, ui, uj, ad, uk, it int32
	var ul, iu, um, un, uo, up, uq, ur, iv, us, ut, uu, iw, uv, dP, uw int32
	var ix, ae, af, iy, aP, aQ, ux, iz, aR, ag, iA, uy, uz, iB, uA, uB int32
	var uC, uD, uE, iC, uF, uG, b4, iD, uH, uI, uJ, uK, uL, uM, uN, iE int32
	var uO, uP, b5, uQ, iF, dQ, uR, uS, ah, uT, iG, uU, iH, uV, uW, uX int32
	var uY, uZ, u0, iI, u1, u2, u3, iJ, u4, iK, b6, u5, u6, u7, iL, u8 int32
	var b7, iM, iN, iO, iP, dR, dS, dT, dU, dV, u9, dW, iQ, iR, dX, b8 int32
	var va, iS, vb, vc, vd, ve, vf, iT, vg, vh, b9, iU, vi, vj, vk, vl int32
	var vm, vn, vo, iV, vp, vq, ca, vr, iW, dY, vs, vt, ai, vu, iX, vv int32
	var iY, vw, vx, vy, vz, vA, vB, iZ, vC, vD, vE, i0, vF, dZ, vG, i1 int32
	var aj, ak, i2, aS, aT, vH, i3, aU, al, i4, vI, vJ, i5, vK, vL, vM int32
	var vN, vO, i6, vP, vQ, cb, i7, vR, vS, vT, vU, vV, vW, vX, i8, vY int32
	var vZ, cc, v0, i9, d0, v1, v2, am, v3, ja, v4, jb, v5, v6, v7, v8 int32
	var v9, wa, jc, wb, wc, wd, jd, we, je, cd, wf, wg, wh, jf, wi, ce int32
	var jg, jh, ji, jj, d1, d2, d3, d4, d5, wj, d6, jk, jl, d7, cf, wk int32
	var jm, wl, wm, wn, wo, wp, jn, wq, wr, cg, jo, ws, wt, wu, wv, ww int32
	var wx, wy, jp, wz, wA, ch, wB, jq, d8, wC, wD, an, wE, jr, wF, js int32
	var wG, wH, wI, wJ, wK, wL, jt, wM, wN, wO, ju, wP, d9, wQ, jv, ao int32
	var ap, aq, aV, aW, wR, jw, aX, jx, wS, jy, wT, jz, wU, wV, wW, wX int32
	var wY, jA, wZ, w0, ci, jB, w1, w2, w3, w4, w5, w6, w7, jC, w8, w9 int32
	var cj, xa, jD, ea, xb, xc, ar, xd, jE, xe, jF, xf, xg, xh, xi, xj int32
	var xk, jG, xl, xm, xn, jH, xo, jI, ck, xp, xq, xr, jJ, xs, cl, jK int32
	var jL, jM, jN, eb, ec, ed, ee, ef, xt, eg, jO, jP, eh, cm, xu, jQ int32
	var xv, xw, xx, xy, xz, jR, xA, xB, cn, jS, xC, xD, xE, xF, xG, xH int32
	var xI, jT, xJ, xK, co, xL, jU, ei, xM, xN, as, xO, jV, xP, jW, xQ int32
	var xR, xS, xT, xU, xV, jX, xW, xX, xY, jY, xZ, ej, x0, jZ, ek, aY int32
	var cp, aZ, cq, x1, j0, cr, a0, x2, j1, j2, x3, j3, x4, x5, x6, x7 int32
	var x8, j4, x9, ya, cs, j5, yb, yc, yd, ye, yf, yg, yh, j6, yi, yj int32
	var ct, yk, j7, el, yl, ym, at, yn, j8, yo, j9, yp, yq, yr, ys, yt int32
	var yu, ka, yv, yw, yx, kb, yy, kc, em, cu, yz, yA, yB, kd, ke, kf int32
	var en, kg, kh, ki, yC, kj, eo, au, ep, eq, er, es, yD, yE, yF, yG int32
	var et, kk, kl, eu, ev, yH, km, yI, yJ, yK, yL, yM, kn, yN, yO, cv int32
	var ko, yP, yQ, yR, yS, yT, yU, yV, kp, yW, yX, cw, yY, kq, ew, yZ int32
	var y0, av, y1, kr, y2, ks, y3, y4, y5, y6, y7, y8, kt, y9, za, zb int32
	var ku, zc, kv, zd, e, f, g, h, i, j, k, ze, zf, zg, zh, zi int32
	var zj, u, zk, zl, zm int32
	a1 = 0
	kw = m.G1
	if kw == 2 {
		goto A
	}
	cx = l0
	a2 = l1
	n = l2
	c = l3
	ex = a1
	ey = a1
	a3 = a1
B:
	kI = m.G1
	if kI == 2 {
		goto C
	}
	d = a1
D:
	kP = m.G1
	if kP == 0 {
		goto E
	}
	a4 = ex
	o = ey
F:
	kQ = m.G1
	if kQ == 0 {
		goto G
	}
	cz = cx
	a5 = a2
H:
	kR = m.G1
	eD = 0
	if base.B2i32(kR == eD)|base.B2i32(d == eD) != 0 {
		goto I
	}
	cB = cz
J:
	ln = m.G1
	if ln == 0 {
		goto K
	}
	q = cB
	l = a5
L:
	lo = m.G1
	if lo != 0 {
		goto M
	}
	a8 = base.B2i32(n == 2)
N:
	lp = m.G1
	if lp == 0 {
		goto O
	}
	aw = a8
	w = a3
P:
	eO = 1
	lq = m.G1
	if lq|w == 0 {
		bb = aw<<(uint(eO)%32) | eO
		goto Q
	}
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	eZ = aw
S:
	bb = eZ
Q:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	cD = bb
U:
	l4 = m.G1
	if l4 == 0 {
		goto V
	}
	cE = cD
	p = w
W:
	l8 = m.G1
	if l8 == 0 {
		goto X
	}
	be = cE
	cF = o
	cG = p
Y:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	fm = be
aa:
	bh = cF
	bi = cG
	bj = fm
ab:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	fn = bj
ad:
	mR = m.G1
	if mR == 0 {
		goto ae
	}
	fp = fn
	fq = bh
af:
	cI = fp
	cJ = fq
	cK = bi
ag:
	mS = m.G1
	if mS == 0 {
		goto ah
	}
	cM = q
	bl = l
	cN = n
ai:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	cP = cM
ak:
	nr = m.G1
	if nr == 0 {
		goto al
	}
	ax = cP
	r = bl
	A = cN
	fD = cI
	ay = cJ
	fE = cK
am:
	ns = m.G1
	if ns == 0 {
		goto an
	}
	az = fD
	B = fE
ao:
	fG = 1
	nw = m.G1
	if nw|B == 0 {
		bq = az<<(uint(fG)%32) | fG
		goto ap
	}
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 6) != 0 {
		goto aq
	}
	fQ = az
ar:
	bq = fQ
ap:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	fR = bq
at:
	n6 = m.G1
	if n6 == 0 {
		goto au
	}
	fT = fR
	fU = ay
av:
	fV = ax
	cR = r
	cS = A
	cT = fT
	cU = fU
	cV = B
aw:
	n7 = m.G1
	if n7 == 0 {
		goto ax
	}
	cX = fV
	bs = cR
ay:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
	cZ = cX
aA:
	oE = m.G1
	if oE == 0 {
		goto aB
	}
	aA = cZ
	E = bs
	F = cS
	f7 = cT
	aB = cU
	f8 = cV
aC:
	oF = m.G1
	if oF == 0 {
		goto aD
	}
	aC = f7
	G = f8
aE:
	ga = 1
	oG = m.G1
	if oG|G == 0 {
		bx = aC<<(uint(ga)%32) | ga
		goto aF
	}
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	gk = aC
aH:
	bx = gk
aF:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	gl = bx
aJ:
	pg = m.G1
	if pg == 0 {
		goto aK
	}
	gn = gl
	gp = aB
aL:
	gq = aA
	c1 = E
	c2 = F
	c3 = gn
	c4 = gp
	c5 = G
aM:
	ph = m.G1
	if ph == 0 {
		goto aN
	}
	c7 = gq
	bz = c1
aO:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	c9 = c7
aQ:
	pO = m.G1
	if pO == 0 {
		goto aR
	}
	aD = c9
	J = bz
	K = c2
	gC = c3
	aE = c4
	gD = c5
aS:
	pP = m.G1
	if pP == 0 {
		goto aT
	}
	aF = gC
	L = gD
aU:
	gF = 1
	pQ = m.G1
	if pQ|L == 0 {
		bE = aF<<(uint(gF)%32) | gF
		goto aV
	}
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	gP = aF
aX:
	bE = gP
aV:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 13) != 0 {
		goto aY
	}
	gQ = bE
aZ:
	qq = m.G1
	if qq == 0 {
		goto a0
	}
	gS = gQ
	gT = aE
a1:
	gU = aD
	db = J
	dc = K
	dd = gS
	de = gT
	df = L
a2:
	qr = m.G1
	if qr == 0 {
		goto a3
	}
	dh = gU
	bG = db
a4:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	dj = dh
a6:
	qY = m.G1
	if qY == 0 {
		goto a7
	}
	aG = dj
	P = bG
	Q = dc
	g6 = dd
	aH = de
	R = df
a8:
	qZ = m.G1
	if qZ != 0 {
		goto a9
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	aI = g7
	g8 = base.B2i32(1073741823 < uint32(g7))
ba:
	q0 = m.G1
	if g8|q0 == 0 {
		goto bb
	}
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(d == 15) != 0 {
		goto bc
	}
	hj = aI
bd:
	bL = hj
be:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(d == 16) != 0 {
		goto bf
	}
	hk = bL
bg:
	rA = m.G1
	if rA == 0 {
		goto bh
	}
	hm = hk
	hn = aH
bi:
	dl = aG
	dm = P
	dn = Q
	do = hm
	dp = hn
	dq = R
bj:
	rB = m.G1
	if rB == 0 {
		goto bk
	}
	ds = dl
	bN = dm
bl:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
	du = ds
bn:
	sa = m.G1
	if sa == 0 {
		goto bo
	}
	dv = du
	U = bN
	V = dn
	hz = do
	aJ = dp
	aK = dq
bp:
	sb = m.G1
	if sb == 0 {
		goto bq
	}
	aL = dv
	W = hz
br:
	hB = 1
	se = m.G1
	if se|W == 0 {
		bS = aL<<(uint(hB)%32) | hB
		goto bs
	}
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(d == 18) != 0 {
		goto bt
	}
	hL = aL
bu:
	bS = hL
bs:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(d == 19) != 0 {
		goto bv
	}
	hM = bS
bw:
	sO = m.G1
	if sO == 0 {
		goto bx
	}
	hO = hM
	hP = aJ
by:
	hQ = hO
	dx = U
	dy = V
	dz = W
	dA = hP
	dB = aK
bz:
	sP = m.G1
	if sP == 0 {
		goto bA
	}
	dD = hQ
	bU = dx
bB:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	dF = dD
bD:
	tm = m.G1
	if tm == 0 {
		goto bE
	}
	h2 = dF
	Z = bU
	aa = dy
	h3 = dz
	aM = dA
	aN = dB
bF:
	tn = m.G1
	if tn == 0 {
		goto bG
	}
	aO = h2
	ab = h3
bH:
	h5 = 1
	to = m.G1
	if to|ab == 0 {
		bZ = aO<<(uint(h5)%32) | h5
		goto bI
	}
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(d == 21) != 0 {
		goto bJ
	}
	ig = aO
bK:
	bZ = ig
bI:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(d == 22) != 0 {
		goto bL
	}
	ih = bZ
bM:
	tY = m.G1
	if tY == 0 {
		goto bN
	}
	ij = ih
	ik = aM
bO:
	il = ij
	dH = Z
	dI = aa
	dJ = ab
	dK = ik
	dL = aN
bP:
	tZ = m.G1
	if tZ == 0 {
		goto bQ
	}
	dN = il
	b1 = dH
bR:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(d == 23) != 0 {
		goto bS
	}
	dP = dN
bT:
	uw = m.G1
	if uw == 0 {
		goto bU
	}
	ix = dP
	ae = b1
	af = dI
	iy = dJ
	aP = dK
	aQ = dL
bV:
	ux = m.G1
	if ux == 0 {
		goto bW
	}
	aR = ix
	ag = iy
bX:
	iA = 1
	uy = m.G1
	if uy|ag == 0 {
		b6 = aR<<(uint(iA)%32) | iA
		goto bY
	}
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(d == 24) != 0 {
		goto bZ
	}
	iK = aR
b0:
	b6 = iK
bY:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(d == 25) != 0 {
		goto b1
	}
	iL = b6
b2:
	u8 = m.G1
	if u8 == 0 {
		goto b3
	}
	iN = iL
	iO = aP
b4:
	iP = iN
	dR = ae
	dS = af
	dT = ag
	dU = iO
	dV = aQ
b5:
	u9 = m.G1
	if u9 == 0 {
		goto b6
	}
	dX = iP
	b8 = dR
b7:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(d == 26) != 0 {
		goto b8
	}
	dZ = dX
b9:
	vG = m.G1
	if vG == 0 {
		goto ca
	}
	i1 = dZ
	aj = b8
	ak = dS
	i2 = dT
	aS = dU
	aT = dV
cb:
	vH = m.G1
	if vH == 0 {
		goto cc
	}
	aU = i1
	al = i2
cd:
	i4 = 1
	vI = m.G1
	if vI|al == 0 {
		cd = aU<<(uint(i4)%32) | i4
		goto ce
	}
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(d == 27) != 0 {
		goto cf
	}
	je = aU
cg:
	cd = je
ce:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(d == 28) != 0 {
		goto ch
	}
	jf = cd
ci:
	wi = m.G1
	if wi == 0 {
		goto cj
	}
	jh = jf
	ji = aS
ck:
	jj = jh
	d1 = aj
	d2 = ak
	d3 = al
	d4 = ji
	d5 = aT
cl:
	wj = m.G1
	if wj == 0 {
		goto cm
	}
	d7 = jj
	cf = d1
cn:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(d == 29) != 0 {
		goto co
	}
	d9 = d7
cp:
	wQ = m.G1
	if wQ == 0 {
		goto cq
	}
	jv = d9
	ao = cf
	ap = d2
	aq = d3
	aV = d4
	aW = d5
cr:
	wR = m.G1
	if wR != 0 {
		goto cs
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	aX = jw
	jx = base.B2i32(1073741823 < uint32(jw))
ct:
	wS = m.G1
	if jx|wS == 0 {
		goto cu
	}
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(d == 30) != 0 {
		goto cv
	}
	jI = aX
cw:
	ck = jI
cx:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(d == 31) != 0 {
		goto cy
	}
	jJ = ck
cz:
	xs = m.G1
	if xs == 0 {
		goto cA
	}
	jL = jJ
	jM = aV
cB:
	jN = jL
	eb = ao
	ec = ap
	ed = aq
	ee = jM
	ef = aW
cC:
	xt = m.G1
	if xt == 0 {
		goto cD
	}
	eh = jN
	cm = eb
cE:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(d == 32) != 0 {
		goto cF
	}
	ej = eh
cG:
	x0 = m.G1
	if x0 == 0 {
		goto cH
	}
	jZ = ej
	ek = cm
	aY = ec
	cp = ed
	aZ = ee
	cq = ef
cI:
	x1 = m.G1
	if x1 == 0 {
		goto cJ
	}
	cr = jZ
	a0 = ek
cK:
	x2 = m.G1
	if x2|cr == 0 {
		goto cL
	}
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(d == 33) != 0 {
		goto cM
	}
	kc = a0
cN:
	em = cr
	cu = kc
cO:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(d == 34) != 0 {
		goto cP
	}
	kd = em
cQ:
	ke = kd
	kf = cu
	en = aY
	kg = cp
	kh = aZ
	ki = cq
cR:
	yC = m.G1
	if yC == 0 {
		goto cS
	}
	eo = ke
	au = kf
	ep = en
	eq = kg
	er = kh
	es = ki
b:
	yD = m.G1
	if yD == 0 {
		goto cT
	}
	eu = eo
	ev = au
cU:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(d == 35) != 0 {
		goto cV
	}
	kv = eu
cW:
	zd = m.G1
	if zd == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 28
	kA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(s)))
	kC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kG = *(*int32)(unsafe.Add(a, uint32(s)+24))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cx = kB
	a2 = kH
	n = kC
	c = kD
	ex = kE
	ey = kF
	a3 = kG
	goto B
a:
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = k
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 4
	zj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + 28
	m.StepsLeft = b
	return 0
C:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	d = kO
	goto D
E:
	ez = *(*int32)(unsafe.Add(a, _consts[63]))
	a4 = base.B2i32(ez != c)
	o = ez
	goto F
G:
	if a4 != 0 {
		q = cx
		l = a2
		goto L
	}
	cy = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	eA = 0
	eB = base.B2i32(cy < eA)
	if eB != eA {
		cz = eB
		a5 = cy
		goto H
	}
	eC = 1
	m.StepsLeft = b
	return cy<<(uint(eC)%32) | eC
I:
	eE = 0
	kS = m.G1
	if kS == 2 {
		goto cY
	}
	a6 = a5
	eG = eE
cZ:
	kZ = m.G1
	if kZ == 2 {
		goto c0
	}
	eH = eE
c1:
	k6 = m.G1
	if k6 == 0 {
		goto c2
	}
	a7 = eG
c3:
	k8 = m.G1
	eI = 0
	if base.B2i32(k8 == eI)|base.B2i32(eH == eI) != 0 {
		goto c4
	}
	v = a7
c5:
	lb = m.G1
	if lb == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	lm = m.G1
	if lm == 1 {
		e = cz
		f = a5
		g = n
		h = a4
		i = o
		j = a3
		k = 0
		goto a
	}
	cB = eM
	goto J
cY:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(eF)))
	kY = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	a6 = kX
	eG = kY
	goto cZ
c7:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = a6
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = a7
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	eM = 0
	goto c
c0:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eH = k5
	goto c1
c2:
	k7 = *(*int32)(unsafe.Add(a, _consts[65]))
	a7 = k7
	goto c3
c4:
	cA = 1
	m.StepsLeft = b - 1
	k9 = Fn3147(m, a7, cA, cA)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == cA {
		goto c7
	}
	v = k9
	goto c5
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eJ&16384 != 0 {
		goto c8
	}
	lc = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = a6
	eK = 1
c9:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = eK
	eM = v
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ&-16744449 | 32768
	eK = a6
	goto c9
K:
	m.StepsLeft = b
	return cB
M:
	a8 = a4
	goto N
O:
	if a8 != 0 {
		cE = a8
		p = a3
		goto W
	}
	eN = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	aw = eN
	w = base.B2i32(eN < 0)
	goto P
R:
	eP = 0
	ls = m.G1
	if ls == 2 {
		goto da
	}
	a9 = aw
	eR = eP
db:
	lz = m.G1
	if lz == 2 {
		goto dc
	}
	eS = eP
dd:
	lG = m.G1
	if lG == 0 {
		goto de
	}
	ba = eR
df:
	lI = m.G1
	eT = 0
	if base.B2i32(lI == eT)|base.B2i32(eS == eT) != 0 {
		goto dg
	}
	x = ba
dh:
	lL = m.G1
	if lL == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = 1
	lW = m.G1
	if lW == eY {
		e = q
		f = l
		g = n
		h = aw
		i = o
		j = w
		k = eY
		goto a
	}
	eZ = eX
	goto S
da:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 8
	lw = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ly = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	a9 = lx
	eR = ly
	goto db
dj:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a9
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = ba
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 8
	eX = 0
	goto d
dc:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eS = lF
	goto dd
de:
	lH = *(*int32)(unsafe.Add(a, _consts[65]))
	ba = lH
	goto df
dg:
	cC = 1
	m.StepsLeft = b - 1
	lJ = Fn3147(m, ba, cC, cC)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == cC {
		goto dj
	}
	x = lJ
	goto dh
di:
	eU = *(*int32)(unsafe.Add(a, uint32(x)))
	if eU&16384 != 0 {
		goto dk
	}
	lM = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = a9
	eV = 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = eV
	eX = x
	goto d
dk:
	*(*int32)(unsafe.Add(a, uint32(x))) = eU&-16744449 | 32768
	eV = a9
	goto dl
T:
	m.StepsLeft = b - 1
	lY = Fn4667(m, n, o, bb)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		e = q
		f = l
		g = n
		h = bb
		i = o
		j = w
		k = 2
		goto a
	}
	cD = lY
	goto U
V:
	bc = *(*int32)(unsafe.Add(a, _consts[64]))
	if bc == c {
		eo = q
		au = l
		ep = n
		eq = cD
		er = bc
		es = w
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bd = l5 - (l6 + l7)
	e0 = base.B2i32(1073741823 < uint32(bd))
	if 1073741823 < uint32(bd) {
		be = bd
		cF = bc
		cG = e0
		goto Y
	}
	e1 = 1
	bh = bc
	bi = e0
	bj = bd<<(uint(e1)%32) | e1
	goto ab
X:
	l9 = *(*int32)(unsafe.Add(a, _consts[64]))
	if l9 == c {
		eo = q
		au = l
		ep = n
		eq = cE
		er = o
		es = p
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[66]))
	ma = base.B2i32(e2 == c)
	if e2 == c {
		cI = ma
		cJ = o
		cK = p
		goto ag
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[67]))
	mb = base.B2i32(e3 == c)
	if e3 == c {
		fV = q
		cR = l
		cS = n
		cT = mb
		cU = o
		cV = p
		goto aw
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[68]))
	mc = base.B2i32(e4 == c)
	if e4 == c {
		gq = q
		c1 = l
		c2 = n
		c3 = mc
		c4 = o
		c5 = p
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[69]))
	md = base.B2i32(e5 == c)
	if e5 == c {
		gU = q
		db = l
		dc = n
		dd = md
		de = o
		df = p
		goto a2
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[70]))
	t = base.B2i32(e6 == c)
	if e6 == c {
		dl = q
		dm = l
		dn = n
		do = t
		dp = o
		dq = p
		goto bj
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[71]))
	me = base.B2i32(c == e7)
	if c == e7 {
		hQ = me
		dx = l
		dy = n
		dz = t
		dA = o
		dB = p
		goto bz
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[72]))
	mf = base.B2i32(c == e8)
	if c == e8 {
		il = mf
		dH = l
		dI = n
		dJ = t
		dK = o
		dL = p
		goto bP
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[73]))
	mg = base.B2i32(c == e9)
	if c == e9 {
		iP = mg
		dR = l
		dS = n
		dT = t
		dU = o
		dV = p
		goto b5
	}
	fa = *(*int32)(unsafe.Add(a, _consts[74]))
	mh = base.B2i32(c == fa)
	if c == fa {
		jj = mh
		d1 = l
		d2 = n
		d3 = t
		d4 = o
		d5 = p
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, _consts[75]))
	fc = base.B2i32(c == fb)
	if c == fb {
		jN = fc
		eb = l
		ec = n
		ed = t
		ee = o
		ef = p
		goto cC
	}
	ke = fc
	kf = l
	en = n
	kg = t
	kh = o
	ki = p
	goto cR
Z:
	fd = 0
	mj = m.G1
	if mj == 2 {
		goto dm
	}
	bf = be
	ff = fd
dn:
	mq = m.G1
	if mq == 2 {
		goto do
	}
	fg = fd
dp:
	mx = m.G1
	if mx == 0 {
		goto dq
	}
	bg = ff
dr:
	mz = m.G1
	fh = 0
	if base.B2i32(mz == fh)|base.B2i32(fg == fh) != 0 {
		goto ds
	}
	y = bg
dt:
	mC = m.G1
	if mC == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	mN = m.G1
	if mN == 1 {
		e = q
		f = l
		g = n
		h = be
		i = cF
		j = cG
		k = 3
		goto a
	}
	fm = fl
	goto aa
dm:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 8
	mn = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(fe)))
	mp = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	bf = mo
	ff = mp
	goto dn
dv:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bf
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bg
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fl = 0
	goto e
do:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	fg = mw
	goto dp
dq:
	my = *(*int32)(unsafe.Add(a, _consts[65]))
	bg = my
	goto dr
ds:
	cH = 1
	m.StepsLeft = b - 1
	mA = Fn3147(m, bg, cH, cH)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == cH {
		goto dv
	}
	y = mA
	goto dt
du:
	fi = *(*int32)(unsafe.Add(a, uint32(y)))
	if fi&16384 != 0 {
		goto dw
	}
	mD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = bf
	fj = 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = fj
	fl = y
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(y))) = fi&-16744449 | 32768
	fj = bf
	goto dx
ac:
	m.StepsLeft = b - 1
	mP = Fn4667(m, n, bh, bj)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = q
		f = l
		g = n
		h = bj
		i = bh
		j = bi
		k = 4
		goto a
	}
	fn = mP
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, _consts[66]))
	fo = base.B2i32(bk != c)
	if bk != c {
		ax = q
		r = l
		A = n
		fD = fo
		ay = bk
		fE = bi
		goto am
	}
	fp = fo
	fq = bk
	goto af
ah:
	mT = *(*int32)(unsafe.Add(a, uint32(l+84)))
	mU = *(*int32)(unsafe.Add(a, uint32(l+20)))
	fr = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cL = mT + (mU - fr)
	fs = base.B2i32(1073741823 < uint32(cL))
	if fs != 0 {
		cM = fs
		bl = cL
		cN = fr
		goto ai
	}
	ft = 1
	m.StepsLeft = b
	return cL<<(uint(ft)%32) | ft
aj:
	fu = 0
	mW = m.G1
	if mW == 2 {
		goto dy
	}
	bm = bl
	fw = fu
dz:
	m3 = m.G1
	if m3 == 2 {
		goto dA
	}
	fx = fu
dB:
	na = m.G1
	if na == 0 {
		goto dC
	}
	bn = fw
dD:
	nc = m.G1
	fy = 0
	if base.B2i32(nc == fy)|base.B2i32(fx == fy) != 0 {
		goto dE
	}
	z = bn
dF:
	nf = m.G1
	if nf == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	nq = m.G1
	if nq == 1 {
		e = cM
		f = bl
		g = cN
		h = cI
		i = cJ
		j = cK
		k = 5
		goto a
	}
	cP = fC
	goto ak
dy:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 8
	m0 = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(fv)))
	m2 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bm = m1
	fw = m2
	goto dz
dH:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bm
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = bn
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 8
	fC = 0
	goto f
dA:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	fx = m9
	goto dB
dC:
	nb = *(*int32)(unsafe.Add(a, _consts[65]))
	bn = nb
	goto dD
dE:
	cO = 1
	m.StepsLeft = b - 1
	nd = Fn3147(m, bn, cO, cO)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == cO {
		goto dH
	}
	z = nd
	goto dF
dG:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if fz&16384 != 0 {
		goto dI
	}
	ng = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = bm
	fA = 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = fA
	fC = z
	goto f
dI:
	*(*int32)(unsafe.Add(a, uint32(z))) = fz&-16744449 | 32768
	fA = bm
	goto dJ
al:
	m.StepsLeft = b
	return cP
an:
	nt = *(*int32)(unsafe.Add(a, uint32(r+84)))
	nu = *(*int32)(unsafe.Add(a, uint32(r+20)))
	nv = *(*int32)(unsafe.Add(a, uint32(r+16)))
	fF = nt + (nu - nv)
	az = fF
	B = base.B2i32(1073741823 < uint32(fF))
	goto ao
aq:
	fH = 0
	ny = m.G1
	if ny == 2 {
		goto dK
	}
	bo = az
	fJ = fH
dL:
	nF = m.G1
	if nF == 2 {
		goto dM
	}
	fK = fH
dN:
	nM = m.G1
	if nM == 0 {
		goto dO
	}
	bp = fJ
dP:
	nO = m.G1
	fL = 0
	if base.B2i32(nO == fL)|base.B2i32(fK == fL) != 0 {
		goto dQ
	}
	C = bp
dR:
	nR = m.G1
	if nR == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n2 = m.G1
	if n2 == 1 {
		e = ax
		f = r
		g = A
		h = az
		i = ay
		j = B
		k = 6
		goto a
	}
	fQ = fP
	goto ar
dK:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 8
	nC = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(fI)))
	nE = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	bo = nD
	fJ = nE
	goto dL
dT:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bo
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = bp
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fP = 0
	goto g
dM:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	fK = nL
	goto dN
dO:
	nN = *(*int32)(unsafe.Add(a, _consts[65]))
	bp = nN
	goto dP
dQ:
	cQ = 1
	m.StepsLeft = b - 1
	nP = Fn3147(m, bp, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == cQ {
		goto dT
	}
	C = nP
	goto dR
dS:
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	if fM&16384 != 0 {
		goto dU
	}
	nS = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = bo
	fN = 1
dV:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = fN
	fP = C
	goto g
dU:
	*(*int32)(unsafe.Add(a, uint32(C))) = fM&-16744449 | 32768
	fN = bo
	goto dV
as:
	m.StepsLeft = b - 1
	n4 = Fn4667(m, A, ay, bq)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		e = ax
		f = r
		g = A
		h = bq
		i = ay
		j = B
		k = 7
		goto a
	}
	fR = n4
	goto at
au:
	br = *(*int32)(unsafe.Add(a, _consts[67]))
	fS = base.B2i32(br != c)
	if br != c {
		aA = ax
		E = r
		F = A
		f7 = fS
		aB = br
		f8 = B
		goto aC
	}
	fT = fS
	fU = br
	goto av
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(cR+24)))
	fW = base.B2i32(1073741823 < uint32(cW))
	if fW != 0 {
		cX = fW
		bs = cW
		goto ay
	}
	fX = 1
	m.StepsLeft = b
	return cW<<(uint(fX)%32) | fX
az:
	fY = 0
	n9 = m.G1
	if n9 == 2 {
		goto dW
	}
	bt = bs
	f0 = fY
dX:
	og = m.G1
	if og == 2 {
		goto dY
	}
	f1 = fY
dZ:
	on = m.G1
	if on == 0 {
		goto d0
	}
	bu = f0
d1:
	op = m.G1
	f2 = 0
	if base.B2i32(op == f2)|base.B2i32(f1 == f2) != 0 {
		goto d2
	}
	D = bu
d3:
	os = m.G1
	if os == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	oD = m.G1
	if oD == 1 {
		e = cX
		f = bs
		g = cS
		h = cT
		i = cU
		j = cV
		k = 8
		goto a
	}
	cZ = f6
	goto aA
dW:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(fZ)))
	of = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bt = oe
	f0 = of
	goto dX
d5:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bt
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = bu
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	f6 = 0
	goto h
dY:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	f1 = om
	goto dZ
d0:
	oo = *(*int32)(unsafe.Add(a, _consts[65]))
	bu = oo
	goto d1
d2:
	cY = 1
	m.StepsLeft = b - 1
	oq = Fn3147(m, bu, cY, cY)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == cY {
		goto d5
	}
	D = oq
	goto d3
d4:
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f3&16384 != 0 {
		goto d6
	}
	ot = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = bt
	f4 = 1
d7:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = f4
	f6 = D
	goto h
d6:
	*(*int32)(unsafe.Add(a, uint32(D))) = f3&-16744449 | 32768
	f4 = bt
	goto d7
aB:
	m.StepsLeft = b
	return cZ
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	aC = f9
	G = base.B2i32(1073741823 < uint32(f9))
	goto aE
aG:
	gb = 0
	oI = m.G1
	if oI == 2 {
		goto d8
	}
	bv = aC
	gd = gb
d9:
	oP = m.G1
	if oP == 2 {
		goto ea
	}
	ge = gb
eb:
	oW = m.G1
	if oW == 0 {
		goto ec
	}
	bw = gd
ed:
	oY = m.G1
	gf = 0
	if base.B2i32(oY == gf)|base.B2i32(ge == gf) != 0 {
		goto ee
	}
	H = bw
ef:
	o1 = m.G1
	if o1 == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	pc = m.G1
	if pc == 1 {
		e = aA
		f = E
		g = F
		h = aC
		i = aB
		j = G
		k = 9
		goto a
	}
	gk = gj
	goto aH
d8:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 8
	oM = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(gc)))
	oO = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	bv = oN
	gd = oO
	goto d9
eh:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bv
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = bw
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gj = 0
	goto i
ea:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	ge = oV
	goto eb
ec:
	oX = *(*int32)(unsafe.Add(a, _consts[65]))
	bw = oX
	goto ed
ee:
	c0 = 1
	m.StepsLeft = b - 1
	oZ = Fn3147(m, bw, c0, c0)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == c0 {
		goto eh
	}
	H = oZ
	goto ef
eg:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	if gg&16384 != 0 {
		goto ei
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = bv
	gh = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = gh
	gj = H
	goto i
ei:
	*(*int32)(unsafe.Add(a, uint32(H))) = gg&-16744449 | 32768
	gh = bv
	goto ej
aI:
	m.StepsLeft = b - 1
	pe = Fn4667(m, F, aB, bx)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		e = aA
		f = E
		g = F
		h = bx
		i = aB
		j = G
		k = 10
		goto a
	}
	gl = pe
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, _consts[68]))
	gm = base.B2i32(by != c)
	if by != c {
		aD = aA
		J = E
		K = F
		gC = gm
		aE = by
		gD = G
		goto aS
	}
	gn = gm
	gp = by
	goto aL
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(c1+80)))
	gr = base.B2i32(1073741823 < uint32(c6))
	if gr != 0 {
		c7 = gr
		bz = c6
		goto aO
	}
	gs = 1
	m.StepsLeft = b
	return c6<<(uint(gs)%32) | gs
aP:
	gt = 0
	pj = m.G1
	if pj == 2 {
		goto ek
	}
	bA = bz
	gv = gt
el:
	pq = m.G1
	if pq == 2 {
		goto em
	}
	gw = gt
en:
	px = m.G1
	if px == 0 {
		goto eo
	}
	bB = gv
ep:
	pz = m.G1
	gx = 0
	if base.B2i32(pz == gx)|base.B2i32(gw == gx) != 0 {
		goto eq
	}
	I = bB
er:
	pC = m.G1
	if pC == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pN = m.G1
	if pN == 1 {
		e = c7
		f = bz
		g = c2
		h = c3
		i = c4
		j = c5
		k = 11
		goto a
	}
	c9 = gB
	goto aQ
ek:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(gu)))
	pp = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	bA = po
	gv = pp
	goto el
et:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = 0
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bA
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = bB
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 8
	gB = 0
	goto j
em:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	gw = pw
	goto en
eo:
	py = *(*int32)(unsafe.Add(a, _consts[65]))
	bB = py
	goto ep
eq:
	c8 = 1
	m.StepsLeft = b - 1
	pA = Fn3147(m, bB, c8, c8)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == c8 {
		goto et
	}
	I = pA
	goto er
es:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if gy&16384 != 0 {
		goto eu
	}
	pD = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = bA
	gz = 1
ev:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = gz
	gB = I
	goto j
eu:
	*(*int32)(unsafe.Add(a, uint32(I))) = gy&-16744449 | 32768
	gz = bA
	goto ev
aR:
	m.StepsLeft = b
	return c9
aT:
	gE = *(*int32)(unsafe.Add(a, uint32(J+80)))
	aF = gE
	L = base.B2i32(1073741823 < uint32(gE))
	goto aU
aW:
	gG = 0
	pS = m.G1
	if pS == 2 {
		goto ew
	}
	bC = aF
	gI = gG
ex:
	pZ = m.G1
	if pZ == 2 {
		goto ey
	}
	gJ = gG
ez:
	p6 = m.G1
	if p6 == 0 {
		goto eA
	}
	bD = gI
eB:
	p8 = m.G1
	gK = 0
	if base.B2i32(p8 == gK)|base.B2i32(gJ == gK) != 0 {
		goto eC
	}
	N = bD
eD:
	qb = m.G1
	if qb == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qm = m.G1
	if qm == 1 {
		e = aD
		f = J
		g = K
		h = aF
		i = aE
		j = L
		k = 12
		goto a
	}
	gP = gO
	goto aX
ew:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 8
	pW = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(gH)))
	pY = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	bC = pX
	gI = pY
	goto ex
eF:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = 0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bC
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = bD
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 8
	gO = 0
	goto k
ey:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	gJ = p5
	goto ez
eA:
	p7 = *(*int32)(unsafe.Add(a, _consts[65]))
	bD = p7
	goto eB
eC:
	da = 1
	m.StepsLeft = b - 1
	p9 = Fn3147(m, bD, da, da)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == da {
		goto eF
	}
	N = p9
	goto eD
eE:
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if gL&16384 != 0 {
		goto eG
	}
	qc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = bC
	gM = 1
eH:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = gM
	gO = N
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(N))) = gL&-16744449 | 32768
	gM = bC
	goto eH
aY:
	m.StepsLeft = b - 1
	qo = Fn4667(m, K, aE, bE)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = aD
		f = J
		g = K
		h = bE
		i = aE
		j = L
		k = 13
		goto a
	}
	gQ = qo
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, _consts[69]))
	gR = base.B2i32(bF != c)
	if bF != c {
		aG = aD
		P = J
		Q = K
		g6 = gR
		aH = bF
		R = L
		goto a8
	}
	gS = gR
	gT = bF
	goto a1
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(db+84)))
	gV = base.B2i32(1073741823 < uint32(dg))
	if gV != 0 {
		dh = gV
		bG = dg
		goto a4
	}
	gW = 1
	m.StepsLeft = b
	return dg<<(uint(gW)%32) | gW
a5:
	gX = 0
	qt = m.G1
	if qt == 2 {
		goto eI
	}
	bH = bG
	gZ = gX
eJ:
	qA = m.G1
	if qA == 2 {
		goto eK
	}
	g0 = gX
eL:
	qH = m.G1
	if qH == 0 {
		goto eM
	}
	bI = gZ
eN:
	qJ = m.G1
	g1 = 0
	if base.B2i32(qJ == g1)|base.B2i32(g0 == g1) != 0 {
		goto eO
	}
	O = bI
eP:
	qM = m.G1
	if qM == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qX = m.G1
	if qX == 1 {
		e = dh
		f = bG
		g = dc
		h = dd
		i = de
		j = df
		k = 14
		goto a
	}
	dj = g5
	goto a6
eI:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 8
	qx = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(gY)))
	qz = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	bH = qy
	gZ = qz
	goto eJ
eR:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = 0
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bH
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = bI
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 8
	g5 = 0
	goto l
eK:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	g0 = qG
	goto eL
eM:
	qI = *(*int32)(unsafe.Add(a, _consts[65]))
	bI = qI
	goto eN
eO:
	di = 1
	m.StepsLeft = b - 1
	qK = Fn3147(m, bI, di, di)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == di {
		goto eR
	}
	O = qK
	goto eP
eQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if g2&16384 != 0 {
		goto eS
	}
	qN = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = bH
	g3 = 1
eT:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = g3
	g5 = O
	goto l
eS:
	*(*int32)(unsafe.Add(a, uint32(O))) = g2&-16744449 | 32768
	g3 = bH
	goto eT
a7:
	m.StepsLeft = b
	return dj
a9:
	aI = g6
	g8 = R
	goto ba
bb:
	g9 = 1
	bL = aI<<(uint(g9)%32) | g9
	goto be
bc:
	ha = 0
	q2 = m.G1
	if q2 == 2 {
		goto eU
	}
	bJ = aI
	hc = ha
eV:
	q9 = m.G1
	if q9 == 2 {
		goto eW
	}
	hd = ha
eX:
	rg = m.G1
	if rg == 0 {
		goto eY
	}
	bK = hc
eZ:
	ri = m.G1
	he = 0
	if base.B2i32(ri == he)|base.B2i32(hd == he) != 0 {
		goto e0
	}
	S = bK
e1:
	rl = m.G1
	if rl == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	rw = m.G1
	if rw == 1 {
		e = aG
		f = P
		g = Q
		h = aI
		i = aH
		j = R
		k = 15
		goto a
	}
	hj = hi
	goto bd
eU:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(hb)))
	q8 = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	bJ = q7
	hc = q8
	goto eV
e3:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bJ
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = bK
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	hi = 0
	goto m
eW:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hd = rf
	goto eX
eY:
	rh = *(*int32)(unsafe.Add(a, _consts[65]))
	bK = rh
	goto eZ
e0:
	dk = 1
	m.StepsLeft = b - 1
	rj = Fn3147(m, bK, dk, dk)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == dk {
		goto e3
	}
	S = rj
	goto e1
e2:
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if hf&16384 != 0 {
		goto e4
	}
	rm = *(*int32)(unsafe.Add(a, uint32(S+16)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = bJ
	hg = 1
e5:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = hg
	hi = S
	goto m
e4:
	*(*int32)(unsafe.Add(a, uint32(S))) = hf&-16744449 | 32768
	hg = bJ
	goto e5
bf:
	m.StepsLeft = b - 1
	ry = Fn4667(m, Q, aH, bL)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		e = aG
		f = P
		g = Q
		h = bL
		i = aH
		j = R
		k = 16
		goto a
	}
	hk = ry
	goto bg
bh:
	bM = *(*int32)(unsafe.Add(a, _consts[70]))
	hl = base.B2i32(bM != c)
	if bM != c {
		dv = aG
		U = P
		V = Q
		hz = hl
		aJ = bM
		aK = R
		goto bp
	}
	hm = hl
	hn = bM
	goto bi
bk:
	rC = *(*int32)(unsafe.Add(a, uint32(dl+548)))
	rD = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dr = base.I32_div_u_s(rC, rD)
	ho = base.B2i32(1073741823 < uint32(dr))
	if ho != 0 {
		ds = ho
		bN = dr
		goto bl
	}
	hp = 1
	m.StepsLeft = b
	return dr<<(uint(hp)%32) | hp
bm:
	hq = 0
	rF = m.G1
	if rF == 2 {
		goto e6
	}
	bO = bN
	hs = hq
e7:
	rM = m.G1
	if rM == 2 {
		goto e8
	}
	ht = hq
e9:
	rT = m.G1
	if rT == 0 {
		goto fa
	}
	bP = hs
fb:
	rV = m.G1
	hu = 0
	if base.B2i32(rV == hu)|base.B2i32(ht == hu) != 0 {
		goto fc
	}
	T = bP
fd:
	rY = m.G1
	if rY == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r9 = m.G1
	if r9 == 1 {
		e = ds
		f = bN
		g = dn
		h = do
		i = dp
		j = dq
		k = 17
		goto a
	}
	du = hy
	goto bn
e6:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 8
	rJ = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(hr)))
	rL = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	bO = rK
	hs = rL
	goto e7
ff:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = 0
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bO
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = bP
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 8
	hy = 0
	goto n
e8:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	ht = rS
	goto e9
fa:
	rU = *(*int32)(unsafe.Add(a, _consts[65]))
	bP = rU
	goto fb
fc:
	dt = 1
	m.StepsLeft = b - 1
	rW = Fn3147(m, bP, dt, dt)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == dt {
		goto ff
	}
	T = rW
	goto fd
fe:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if hv&16384 != 0 {
		goto fg
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = bO
	hw = 1
fh:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = hw
	hy = T
	goto n
fg:
	*(*int32)(unsafe.Add(a, uint32(T))) = hv&-16744449 | 32768
	hw = bO
	goto fh
bo:
	m.StepsLeft = b
	return du
bq:
	sc = *(*int32)(unsafe.Add(a, uint32(dv+548)))
	sd = int32(*(*int16)(unsafe.Add(a, uint32(U))))
	hA = base.I32_div_u_s(sc, sd)
	aL = hA
	W = base.B2i32(1073741823 < uint32(hA))
	goto br
bt:
	hC = 0
	sg = m.G1
	if sg == 2 {
		goto fi
	}
	bQ = aL
	hE = hC
fj:
	sn = m.G1
	if sn == 2 {
		goto fk
	}
	hF = hC
fl:
	su = m.G1
	if su == 0 {
		goto fm
	}
	bR = hE
fn:
	sw = m.G1
	hG = 0
	if base.B2i32(sw == hG)|base.B2i32(hF == hG) != 0 {
		goto fo
	}
	X = bR
fp:
	sz = m.G1
	if sz == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	sK = m.G1
	if sK == 1 {
		e = aL
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 18
		goto a
	}
	hL = hK
	goto bu
fi:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 8
	sk = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = *(*int32)(unsafe.Add(a, uint32(hD)))
	sm = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	bQ = sl
	hE = sm
	goto fj
fr:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 0
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = bR
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 8
	hK = 0
	goto o
fk:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 4
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	hF = st
	goto fl
fm:
	sv = *(*int32)(unsafe.Add(a, _consts[65]))
	bR = sv
	goto fn
fo:
	dw = 1
	m.StepsLeft = b - 1
	sx = Fn3147(m, bR, dw, dw)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == dw {
		goto fr
	}
	X = sx
	goto fp
fq:
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if hH&16384 != 0 {
		goto fs
	}
	sA = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = bQ
	hI = 1
ft:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hI
	hK = X
	goto o
fs:
	*(*int32)(unsafe.Add(a, uint32(X))) = hH&-16744449 | 32768
	hI = bQ
	goto ft
bv:
	m.StepsLeft = b - 1
	sM = Fn4667(m, V, aJ, bS)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		e = bS
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 19
		goto a
	}
	hM = sM
	goto bw
bx:
	bT = *(*int32)(unsafe.Add(a, _consts[71]))
	hN = base.B2i32(bT != c)
	if bT != c {
		h2 = hN
		Z = U
		aa = V
		h3 = W
		aM = bT
		aN = aK
		goto bF
	}
	hO = hN
	hP = bT
	goto by
bA:
	dC = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	hR = base.B2i32(1073741823 < uint32(dC))
	if hR != 0 {
		dD = hR
		bU = dC
		goto bB
	}
	hS = 1
	m.StepsLeft = b
	return dC<<(uint(hS)%32) | hS
bC:
	hT = 0
	sR = m.G1
	if sR == 2 {
		goto fu
	}
	bV = bU
	hV = hT
fv:
	sY = m.G1
	if sY == 2 {
		goto fw
	}
	hW = hT
fx:
	s5 = m.G1
	if s5 == 0 {
		goto fy
	}
	bW = hV
fz:
	s7 = m.G1
	hX = 0
	if base.B2i32(s7 == hX)|base.B2i32(hW == hX) != 0 {
		goto fA
	}
	Y = bW
fB:
	ta = m.G1
	if ta == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	tl = m.G1
	if tl == 1 {
		e = dD
		f = bU
		g = dy
		h = dz
		i = dA
		j = dB
		k = 20
		goto a
	}
	dF = h1
	goto bD
fu:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 8
	sV = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(hU)))
	sX = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	bV = sW
	hV = sX
	goto fv
fD:
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(td))) = 0
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 4
	th = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = bV
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = bW
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 8
	h1 = 0
	goto p
fw:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	hW = s4
	goto fx
fy:
	s6 = *(*int32)(unsafe.Add(a, _consts[65]))
	bW = s6
	goto fz
fA:
	dE = 1
	m.StepsLeft = b - 1
	s8 = Fn3147(m, bW, dE, dE)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == dE {
		goto fD
	}
	Y = s8
	goto fB
fC:
	hY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hY&16384 != 0 {
		goto fE
	}
	tb = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = bV
	hZ = 1
fF:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = hZ
	h1 = Y
	goto p
fE:
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY&-16744449 | 32768
	hZ = bV
	goto fF
bE:
	m.StepsLeft = b
	return dF
bG:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aO = h4
	ab = base.B2i32(1073741823 < uint32(h4))
	goto bH
bJ:
	h6 = 0
	tq = m.G1
	if tq == 2 {
		goto fG
	}
	bX = aO
	h8 = h6
fH:
	tx = m.G1
	if tx == 2 {
		goto fI
	}
	h9 = h6
fJ:
	tE = m.G1
	if tE == 0 {
		goto fK
	}
	bY = h8
fL:
	tG = m.G1
	ia = 0
	if base.B2i32(tG == ia)|base.B2i32(h9 == ia) != 0 {
		goto fM
	}
	ac = bY
fN:
	tJ = m.G1
	if tJ == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	tU = m.G1
	if tU == 1 {
		e = aO
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 21
		goto a
	}
	ig = ie
	goto bK
fG:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 8
	tu = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(h7)))
	tw = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	bX = tv
	h8 = tw
	goto fH
fP:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = 0
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 4
	tQ = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bX
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = bY
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT + 8
	ie = 0
	goto q
fI:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	h9 = tD
	goto fJ
fK:
	tF = *(*int32)(unsafe.Add(a, _consts[65]))
	bY = tF
	goto fL
fM:
	dG = 1
	m.StepsLeft = b - 1
	tH = Fn3147(m, bY, dG, dG)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == dG {
		goto fP
	}
	ac = tH
	goto fN
fO:
	ib = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ib&16384 != 0 {
		goto fQ
	}
	tK = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = bX
	ic = 1
fR:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ic
	ie = ac
	goto q
fQ:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ib&-16744449 | 32768
	ic = bX
	goto fR
bL:
	m.StepsLeft = b - 1
	tW = Fn4667(m, aa, aM, bZ)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		e = bZ
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 22
		goto a
	}
	ih = tW
	goto bM
bN:
	b0 = *(*int32)(unsafe.Add(a, _consts[72]))
	ii = base.B2i32(b0 != c)
	if b0 != c {
		ix = ii
		ae = Z
		af = aa
		iy = ab
		aP = b0
		aQ = aN
		goto bV
	}
	ij = ii
	ik = b0
	goto bO
bQ:
	dM = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	im = base.B2i32(1073741823 < uint32(dM))
	if im != 0 {
		dN = im
		b1 = dM
		goto bR
	}
	in = 1
	m.StepsLeft = b
	return dM<<(uint(in)%32) | in
bS:
	io = 0
	t1 = m.G1
	if t1 == 2 {
		goto fS
	}
	b2 = b1
	iq = io
fT:
	t8 = m.G1
	if t8 == 2 {
		goto fU
	}
	ir = io
fV:
	uf = m.G1
	if uf == 0 {
		goto fW
	}
	b3 = iq
fX:
	uh = m.G1
	is = 0
	if base.B2i32(uh == is)|base.B2i32(ir == is) != 0 {
		goto fY
	}
	ad = b3
fZ:
	uk = m.G1
	if uk == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	uv = m.G1
	if uv == 1 {
		e = dN
		f = b1
		g = dI
		h = dJ
		i = dK
		j = dL
		k = 23
		goto a
	}
	dP = iw
	goto bT
fS:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 8
	t5 = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	t7 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	b2 = t6
	iq = t7
	goto fT
f1:
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = 0
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 4
	ur = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = b2
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = b3
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 8
	iw = 0
	goto r
fU:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 4
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	ir = ue
	goto fV
fW:
	ug = *(*int32)(unsafe.Add(a, _consts[65]))
	b3 = ug
	goto fX
fY:
	dO = 1
	m.StepsLeft = b - 1
	ui = Fn3147(m, b3, dO, dO)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == dO {
		goto f1
	}
	ad = ui
	goto fZ
f0:
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if it&16384 != 0 {
		goto f2
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = b2
	iu = 1
f3:
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = iu
	iw = ad
	goto r
f2:
	*(*int32)(unsafe.Add(a, uint32(ad))) = it&-16744449 | 32768
	iu = b2
	goto f3
bU:
	m.StepsLeft = b
	return dP
bW:
	iz = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aR = iz
	ag = base.B2i32(1073741823 < uint32(iz))
	goto bX
bZ:
	iB = 0
	uA = m.G1
	if uA == 2 {
		goto f4
	}
	b4 = aR
	iD = iB
f5:
	uH = m.G1
	if uH == 2 {
		goto f6
	}
	iE = iB
f7:
	uO = m.G1
	if uO == 0 {
		goto f8
	}
	b5 = iD
f9:
	uQ = m.G1
	iF = 0
	if base.B2i32(uQ == iF)|base.B2i32(iE == iF) != 0 {
		goto ga
	}
	ah = b5
gb:
	uT = m.G1
	if uT == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u4 = m.G1
	if u4 == 1 {
		e = aR
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 24
		goto a
	}
	iK = iJ
	goto b0
f4:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 8
	uE = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(iC)))
	uG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	b4 = uF
	iD = uG
	goto f5
gd:
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = 0
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 4
	u0 = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = b4
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = b5
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 8
	iJ = 0
	goto s
f6:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 4
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	iE = uN
	goto f7
f8:
	uP = *(*int32)(unsafe.Add(a, _consts[65]))
	b5 = uP
	goto f9
ga:
	dQ = 1
	m.StepsLeft = b - 1
	uR = Fn3147(m, b5, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == dQ {
		goto gd
	}
	ah = uR
	goto gb
gc:
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if iG&16384 != 0 {
		goto ge
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = b4
	iH = 1
gf:
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = iH
	iJ = ah
	goto s
ge:
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG&-16744449 | 32768
	iH = b4
	goto gf
b1:
	m.StepsLeft = b - 1
	u6 = Fn4667(m, af, aP, b6)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		e = b6
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 25
		goto a
	}
	iL = u6
	goto b2
b3:
	b7 = *(*int32)(unsafe.Add(a, _consts[73]))
	iM = base.B2i32(b7 != c)
	if b7 != c {
		i1 = iM
		aj = ae
		ak = af
		i2 = ag
		aS = b7
		aT = aQ
		goto cb
	}
	iN = iM
	iO = b7
	goto b4
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	iQ = base.B2i32(1073741823 < uint32(dW))
	if iQ != 0 {
		dX = iQ
		b8 = dW
		goto b7
	}
	iR = 1
	m.StepsLeft = b
	return dW<<(uint(iR)%32) | iR
b8:
	iS = 0
	vb = m.G1
	if vb == 2 {
		goto gg
	}
	b9 = b8
	iU = iS
gh:
	vi = m.G1
	if vi == 2 {
		goto gi
	}
	iV = iS
gj:
	vp = m.G1
	if vp == 0 {
		goto gk
	}
	ca = iU
gl:
	vr = m.G1
	iW = 0
	if base.B2i32(vr == iW)|base.B2i32(iV == iW) != 0 {
		goto gm
	}
	ai = ca
gn:
	vu = m.G1
	if vu == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vF = m.G1
	if vF == 1 {
		e = dX
		f = b8
		g = dS
		h = dT
		i = dU
		j = dV
		k = 26
		goto a
	}
	dZ = i0
	goto b9
gg:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 8
	vf = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(iT)))
	vh = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	b9 = vg
	iU = vh
	goto gh
gq:
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = 0
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA + 4
	vB = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = b9
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = ca
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 8
	i0 = 0
	goto t
gi:
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl - 4
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	iV = vo
	goto gj
gk:
	vq = *(*int32)(unsafe.Add(a, _consts[65]))
	ca = vq
	goto gl
gm:
	dY = 1
	m.StepsLeft = b - 1
	vs = Fn3147(m, ca, dY, dY)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == dY {
		goto gq
	}
	ai = vs
	goto gn
gp:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if iX&16384 != 0 {
		goto gr
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = b9
	iY = 1
gs:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = iY
	i0 = ai
	goto t
gr:
	*(*int32)(unsafe.Add(a, uint32(ai))) = iX&-16744449 | 32768
	iY = b9
	goto gs
ca:
	m.StepsLeft = b
	return dZ
cc:
	i3 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	aU = i3
	al = base.B2i32(1073741823 < uint32(i3))
	goto cd
cf:
	i5 = 0
	vK = m.G1
	if vK == 2 {
		goto gt
	}
	cb = aU
	i7 = i5
gu:
	vR = m.G1
	if vR == 2 {
		goto gv
	}
	i8 = i5
gw:
	vY = m.G1
	if vY == 0 {
		goto gx
	}
	cc = i7
gy:
	v0 = m.G1
	i9 = 0
	if base.B2i32(v0 == i9)|base.B2i32(i8 == i9) != 0 {
		goto gz
	}
	am = cc
gA:
	v3 = m.G1
	if v3 == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	we = m.G1
	if we == 1 {
		e = aU
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 27
		goto a
	}
	je = jd
	goto cg
gt:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 8
	vO = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(vO)))
	vP = *(*int32)(unsafe.Add(a, uint32(i6)))
	vQ = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	cb = vP
	i7 = vQ
	goto gu
gC:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = cb
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = cc
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 8
	jd = 0
	goto u
gv:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 4
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	i8 = vX
	goto gw
gx:
	vZ = *(*int32)(unsafe.Add(a, _consts[65]))
	cc = vZ
	goto gy
gz:
	d0 = 1
	m.StepsLeft = b - 1
	v1 = Fn3147(m, cc, d0, d0)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == d0 {
		goto gC
	}
	am = v1
	goto gA
gB:
	ja = *(*int32)(unsafe.Add(a, uint32(am)))
	if ja&16384 != 0 {
		goto gD
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = cb
	jb = 1
gE:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = jb
	jd = am
	goto u
gD:
	*(*int32)(unsafe.Add(a, uint32(am))) = ja&-16744449 | 32768
	jb = cb
	goto gE
ch:
	m.StepsLeft = b - 1
	wg = Fn4667(m, ak, aS, cd)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		e = cd
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 28
		goto a
	}
	jf = wg
	goto ci
cj:
	ce = *(*int32)(unsafe.Add(a, _consts[74]))
	jg = base.B2i32(ce != c)
	if ce != c {
		jv = jg
		ao = aj
		ap = ak
		aq = al
		aV = ce
		aW = aT
		goto cr
	}
	jh = jg
	ji = ce
	goto ck
cm:
	d6 = *(*int32)(unsafe.Add(a, uint32(d1+16)))
	jk = base.B2i32(1073741823 < uint32(d6))
	if jk != 0 {
		d7 = jk
		cf = d6
		goto cn
	}
	jl = 1
	m.StepsLeft = b
	return d6<<(uint(jl)%32) | jl
co:
	jm = 0
	wl = m.G1
	if wl == 2 {
		goto gF
	}
	cg = cf
	jo = jm
gG:
	ws = m.G1
	if ws == 2 {
		goto gH
	}
	jp = jm
gI:
	wz = m.G1
	if wz == 0 {
		goto gJ
	}
	ch = jo
gK:
	wB = m.G1
	jq = 0
	if base.B2i32(wB == jq)|base.B2i32(jp == jq) != 0 {
		goto gL
	}
	an = ch
gM:
	wE = m.G1
	if wE == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	wP = m.G1
	if wP == 1 {
		e = d7
		f = cf
		g = d2
		h = d3
		i = d4
		j = d5
		k = 29
		goto a
	}
	d9 = ju
	goto cp
gF:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 8
	wp = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(jn)))
	wr = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	cg = wq
	jo = wr
	goto gG
gO:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = 0
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = cg
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = ch
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 8
	ju = 0
	goto v
gH:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 4
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	jp = wy
	goto gI
gJ:
	wA = *(*int32)(unsafe.Add(a, _consts[65]))
	ch = wA
	goto gK
gL:
	d8 = 1
	m.StepsLeft = b - 1
	wC = Fn3147(m, ch, d8, d8)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == d8 {
		goto gO
	}
	an = wC
	goto gM
gN:
	jr = *(*int32)(unsafe.Add(a, uint32(an)))
	if jr&16384 != 0 {
		goto gP
	}
	wF = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = cg
	js = 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = js
	ju = an
	goto v
gP:
	*(*int32)(unsafe.Add(a, uint32(an))) = jr&-16744449 | 32768
	js = cg
	goto gQ
cq:
	m.StepsLeft = b
	return d9
cs:
	aX = jv
	jx = aq
	goto ct
cu:
	jy = 1
	ck = aX<<(uint(jy)%32) | jy
	goto cx
cv:
	jz = 0
	wU = m.G1
	if wU == 2 {
		goto gR
	}
	ci = aX
	jB = jz
gS:
	w1 = m.G1
	if w1 == 2 {
		goto gT
	}
	jC = jz
gU:
	w8 = m.G1
	if w8 == 0 {
		goto gV
	}
	cj = jB
gW:
	xa = m.G1
	jD = 0
	if base.B2i32(xa == jD)|base.B2i32(jC == jD) != 0 {
		goto gX
	}
	ar = cj
gY:
	xd = m.G1
	if xd == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xo = m.G1
	if xo == 1 {
		e = aX
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 30
		goto a
	}
	jI = jH
	goto cw
gR:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 8
	wY = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(wY)))
	wZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	w0 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	ci = wZ
	jB = w0
	goto gS
g0:
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = 0
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 4
	xk = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = ci
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = cj
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 8
	jH = 0
	goto w
gT:
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 - 4
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	jC = w7
	goto gU
gV:
	w9 = *(*int32)(unsafe.Add(a, _consts[65]))
	cj = w9
	goto gW
gX:
	ea = 1
	m.StepsLeft = b - 1
	xb = Fn3147(m, cj, ea, ea)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == ea {
		goto g0
	}
	ar = xb
	goto gY
gZ:
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if jE&16384 != 0 {
		goto g1
	}
	xe = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = ci
	jF = 1
g2:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = jF
	jH = ar
	goto w
g1:
	*(*int32)(unsafe.Add(a, uint32(ar))) = jE&-16744449 | 32768
	jF = ci
	goto g2
cy:
	m.StepsLeft = b - 1
	xq = Fn4667(m, ap, aV, ck)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		e = ck
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 31
		goto a
	}
	jJ = xq
	goto cz
cA:
	cl = *(*int32)(unsafe.Add(a, _consts[75]))
	jK = base.B2i32(cl != c)
	if cl != c {
		jZ = jK
		ek = ao
		aY = ap
		cp = aq
		aZ = cl
		cq = aW
		goto cI
	}
	jL = jK
	jM = cl
	goto cB
cD:
	eg = *(*int32)(unsafe.Add(a, uint32(eb+20)))
	jO = base.B2i32(1073741823 < uint32(eg))
	if jO != 0 {
		eh = jO
		cm = eg
		goto cE
	}
	jP = 1
	m.StepsLeft = b
	return eg<<(uint(jP)%32) | jP
cF:
	jQ = 0
	xv = m.G1
	if xv == 2 {
		goto g3
	}
	cn = cm
	jS = jQ
g4:
	xC = m.G1
	if xC == 2 {
		goto g5
	}
	jT = jQ
g6:
	xJ = m.G1
	if xJ == 0 {
		goto g7
	}
	co = jS
g8:
	xL = m.G1
	jU = 0
	if base.B2i32(xL == jU)|base.B2i32(jT == jU) != 0 {
		goto g9
	}
	as = co
ha:
	xO = m.G1
	if xO == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	xZ = m.G1
	if xZ == 1 {
		e = eh
		f = cm
		g = ec
		h = ed
		i = ee
		j = ef
		k = 32
		goto a
	}
	ej = jY
	goto cG
g3:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 8
	xz = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(xz)))
	xA = *(*int32)(unsafe.Add(a, uint32(jR)))
	xB = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	cn = xA
	jS = xB
	goto g4
hc:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = 0
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = cn
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = co
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 8
	jY = 0
	goto x
g5:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	jT = xI
	goto g6
g7:
	xK = *(*int32)(unsafe.Add(a, _consts[65]))
	co = xK
	goto g8
g9:
	ei = 1
	m.StepsLeft = b - 1
	xM = Fn3147(m, co, ei, ei)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == ei {
		goto hc
	}
	as = xM
	goto ha
hb:
	jV = *(*int32)(unsafe.Add(a, uint32(as)))
	if jV&16384 != 0 {
		goto hd
	}
	xP = *(*int32)(unsafe.Add(a, uint32(as+16)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = cn
	jW = 1
he:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jW
	jY = as
	goto x
hd:
	*(*int32)(unsafe.Add(a, uint32(as))) = jV&-16744449 | 32768
	jW = cn
	goto he
cH:
	m.StepsLeft = b
	return ej
cJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	cr = base.B2i32(1073741823 < uint32(j0))
	a0 = j0
	goto cK
cL:
	j1 = 1
	j2 = a0 << (uint(j1) % 32)
	em = j2
	cu = j2 | j1
	goto cO
cM:
	j3 = 0
	x4 = m.G1
	if x4 == 2 {
		goto hf
	}
	cs = a0
	j5 = j3
hg:
	yb = m.G1
	if yb == 2 {
		goto hh
	}
	j6 = j3
hi:
	yi = m.G1
	if yi == 0 {
		goto hj
	}
	ct = j5
hk:
	yk = m.G1
	j7 = 0
	if base.B2i32(yk == j7)|base.B2i32(j6 == j7) != 0 {
		goto hl
	}
	at = ct
hm:
	yn = m.G1
	if yn == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	yy = m.G1
	if yy == 1 {
		e = cr
		f = a0
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 33
		goto a
	}
	kc = kb
	goto cN
hf:
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 - 8
	x8 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(x8)))
	x9 = *(*int32)(unsafe.Add(a, uint32(j4)))
	ya = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	cs = x9
	j5 = ya
	goto hg
ho:
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = 0
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt + 4
	yu = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = cs
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = ct
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx + 8
	kb = 0
	goto y
hh:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 4
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	j6 = yh
	goto hi
hj:
	yj = *(*int32)(unsafe.Add(a, _consts[65]))
	ct = yj
	goto hk
hl:
	el = 1
	m.StepsLeft = b - 1
	yl = Fn3147(m, ct, el, el)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == el {
		goto ho
	}
	at = yl
	goto hm
hn:
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if j8&16384 != 0 {
		goto hp
	}
	yo = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = cs
	j9 = 1
hq:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = j9
	kb = at
	goto y
hp:
	*(*int32)(unsafe.Add(a, uint32(at))) = j8&-16744449 | 32768
	j9 = cs
	goto hq
cP:
	m.StepsLeft = b - 1
	yA = Fn4667(m, aY, aZ, cu)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		e = em
		f = cu
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 34
		goto a
	}
	kd = yA
	goto cQ
cS:
	if c != 2 {
		goto hr
	}
	kj = en
hs:
	m.StepsLeft = b
	return kj
hr:
	kj = 10
	goto hs
cT:
	yE = *(*int32)(unsafe.Add(a, uint32(au+16)))
	yF = *(*int32)(unsafe.Add(a, uint32(au+24)))
	yG = *(*int32)(unsafe.Add(a, uint32(au+20)))
	et = yE - (yF + yG)
	kk = base.B2i32(1073741823 < uint32(et))
	if kk != 0 {
		eu = kk
		ev = et
		goto cU
	}
	kl = 1
	m.StepsLeft = b
	return et<<(uint(kl)%32) | kl
cV:
	km = 0
	yI = m.G1
	if yI == 2 {
		goto ht
	}
	cv = ev
	ko = km
hu:
	yP = m.G1
	if yP == 2 {
		goto hv
	}
	kp = km
hw:
	yW = m.G1
	if yW == 0 {
		goto hx
	}
	cw = ko
hy:
	yY = m.G1
	kq = 0
	if base.B2i32(yY == kq)|base.B2i32(kp == kq) != 0 {
		goto hz
	}
	av = cw
hA:
	y1 = m.G1
	if y1 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	zc = m.G1
	if zc == 1 {
		e = eu
		f = ev
		g = ep
		h = eq
		i = er
		j = es
		k = 35
		goto a
	}
	kv = ku
	goto cW
ht:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 8
	yM = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = *(*int32)(unsafe.Add(a, uint32(kn)))
	yO = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	cv = yN
	ko = yO
	goto hu
hC:
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = 0
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 + 4
	y8 = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cv
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = cw
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 8
	ku = 0
	goto z
hv:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	kp = yV
	goto hw
hx:
	yX = *(*int32)(unsafe.Add(a, _consts[65]))
	cw = yX
	goto hy
hz:
	ew = 1
	m.StepsLeft = b - 1
	yZ = Fn3147(m, cw, ew, ew)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == ew {
		goto hC
	}
	av = yZ
	goto hA
hB:
	kr = *(*int32)(unsafe.Add(a, uint32(av)))
	if kr&16384 != 0 {
		goto hD
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(av+16)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = cv
	ks = 1
hE:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = ks
	ku = av
	goto z
hD:
	*(*int32)(unsafe.Add(a, uint32(av))) = kr&-16744449 | 32768
	ks = cv
	goto hE
cX:
	m.StepsLeft = b
	return kv
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h8, h9, ia, ib, ic, c3, id, ie, ig, S, Z, eS, ih, ii, ij int32
	var ik, il, im, in, ai, io, bG, ip, c4, iq, eT, c5, ir, eU, eV, is int32
	var it, c6, iu, eW, iv, iw, ix, iy, iz, iA, iB, eX, iC, iD, iE, iF int32
	var iG, iH, iI, eY, iJ, iK, bH, iL, eZ, e0, iM, iN, e1, iO, iP, iQ int32
	var iR, iS, iT, e2, iU, iV, iW, iX, iY, e3, e4, iZ, e5, bI, aN, i0 int32
	var i1, i2, i3, i4, i5, aj, i6, i7, i8, i9, ja, jb, v, aO, e6, ak int32
	var e7, al, jc, jd, je, jf, jg, jh, ji, aP, jj, aa, T, jk, jl, jm int32
	var bJ, e8, e9, fa, fb, am, aQ, bK, fc, jn, bL, jo, aR, fd, c7, c8 int32
	var c9, jp, fe, jq, jr, da, bM, js, db, dc, jt, ff, fg, ju, fh, jv int32
	var dd, jw, fi, fj, aS, aT, aU, aV, an, aW, jx, bN, de, bO, bP, bQ int32
	var bR, jy, jz, fk, jA, bS, jB, jC, aX, jD, fl, jE, jF, jG, df, jH int32
	var bT, jI, fm, jJ, jK, fn, jL, bU, bV, bW, bX, bY, bZ, b0, jM, jN int32
	var jO, jP, jQ, jR, ao, jS, jT, jU, dg, jV, ap, aq, ar, jW, jX, fo int32
	var fp, jY, aY, jZ, j0, j1, j2, j3, aZ, j4, j5, j6, j7, j8, a0, as int32
	var fq, fr, dh, j9, ka, kb, kc, kd, ke, kf, b1, kg, kh, fs, ki, kj int32
	var di, U, kk, b2, kl, ft, km, kn, b3, ko, kp, b4, kq, kr, fu, ks int32
	var dj, kt, ku, kv, dk, dl, dm, kw, fv, kx, ky, kz, dn, do, dp, dq int32
	var dr, kA, kB, kC, kD, kE, kF, a1, kG, kH, kI, kJ, kK, at, kL, kM int32
	var kN, kO, kP, C, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, fw, w, H, fx, b5, K, L, d, x, E, y, z, A, k3, k4 int32
	var k5, k6, k7, k8, k9, e, la, lb, fy, b6, c, lc, fz, ds, dt, a2 int32
	var a3, ld, fA, du, le, fB, lf, lg, dv, lh, li, lj, lk, ll, a4, lm int32
	var ln, lo, lp, lq, dw, dx, b7, fC, fD, lr, ls, lt, lu, lv, lw, lx int32
	var fE, ly, lz, dy, fF, dz, dA, lA, fG, lB, lC, fH, lD, lE, lF, lG int32
	var lH, lI, lJ, a5, lK, lL, lM, fI, fJ, lN, b8, lO, lP, dB, fK, b9 int32
	var ca, lQ, lR, a6, fL, fM, lS, dC, a7, lT, lU, fN, lV, lW, lX, lY int32
	var fO, lZ, fP, dD, a8, l3, l4, a9, l5, cb, l6, l7, l8, l9, ma, cc int32
	var mb, mc, md, me, ab, fQ, fR, fS, mf, mg, mh, mi, mj, mk, ml, fT int32
	var mm, mn, dE, fU, ba, mo, mp, dF, cd, dG, dH, mq, fV, mr, ms, ce int32
	var mt, fW, mu, mv, dI, mw, mx, my, mz, mA, mB, cf, mC, mD, mE, fX int32
	var mF, dJ, mG, cg, mH, mI, mJ, dK, ch, dL, mK, mL, mM, fY, fZ, dM int32
	var mN, mO, f0, bb, ci, mP, f1, dN, mQ, f2, dO, cj, dP, mR, mS, mT int32
	var dQ, f3, f4, f5, mU, f6, mV, f7, f8, f9, F, dR, au, mW, mX, mY int32
	var ck, mZ, m0, av, ga, dS, bc, cl, m1, gb, gc, gd, m2, dT, dU, cm int32
	var aw, m3, cn, m4, bd, m5, m6, m7, m8, m9, co, na, nb, nc, nd, cp int32
	var ge, gf, gg, ne, nf, ng, nh, ni, nj, nk, gh, nl, nm, dV, gi, gj int32
	var gk, gl, gm, nn, cq, no, gn, cr, gp, cs, np, gq, nq, gr, gs, gt int32
	var gu, gv, nr, dW, dX, ns, gw, nt, nu, nv, nw, nx, ny, nz, nA, ct int32
	var nB, nC, nD, nE, nF, nG, gx, ax, nH, gy, nI, ac, ay, cu, nJ, nK int32
	var nL, dY, nM, az, nN, nO, t, nP, dZ, nQ, nR, nS, nT, nU, d0, nV int32
	var nW, nX, V, gz, gA, nY, nZ, n0, n1, n2, n3, n4, d1, n5, gB, n6 int32
	var gC, n7, cv, aA, n8, gD, n9, oa, N, ob, oc, od, gE, d2, oe, gF int32
	var of, og, gG, gH, gI, gJ, oh, oi, oj, ok, ol, om, d3, on, oo, op int32
	var d4, oq, u, or, os, cw, ot, ou, d5, ov, gK, ow, gL, ox, d6, cx int32
	var d7, oy, d8, gM, gN, gO, O, I, G, P, gP, Q, d9, J, ad, oz int32
	var oA, oB, gQ, ea, oC, f, cy, oD, oE, cz, gR, gS, oF, be, bf, oG int32
	var gT, oH, gU, cA, gV, gW, eb, R, oI, oJ, oK, cB, oL, oM, gX, oN int32
	var oO, ec, oP, oQ, cC, ed, ee, gY, oR, oS, gZ, ef, g0, cD, g1, bg int32
	var oT, g2, g3, g4, aB, ae, oU, cE, oV, oW, oX, oY, oZ, bh, o0, o1 int32
	var o2, o3, o4, aC, cF, g5, g6, g7, o5, o6, o7, o8, o9, pa, pb, eg int32
	var pc, pd, af, g8, bi, cG, cH, pe, g9, pf, pg, bj, ph, eh, pi, ei int32
	var cI, pj, pk, ha, cJ, hb, pl, ej, pm, pn, ek, po, hc, hd, he, pp int32
	var hf, hg, hh, pq, pr, ps, pt, pu, pv, bk, pw, px, py, hi, pz, cK int32
	var pA, hj, W, X, pB, hk, el, hl, hm, hn, ho, bl, bm, bn, bo, bp int32
	var bq, br, pC, hp, pD, cL, cM, pE, cN, pF, bs, pG, pH, pI, pJ, pK int32
	var cO, pL, pM, pN, pO, cP, hq, hr, hs, pP, pQ, pR, pS, pT, pU, pV int32
	var ht, pW, pX, em, hu, hv, hw, hx, hy, pY, cQ, pZ, hz, cR, hA, cS int32
	var p0, hB, p1, hC, hD, hE, hF, hG, p2, en, eo, p3, hH, p4, p5, p6 int32
	var p7, p8, p9, qa, qb, cT, qc, qd, qe, qf, qg, qh, hI, cU, hJ, qi int32
	var hK, qj, ep, qk, ql, qm, eq, qn, bt, ag, bu, bv, er, es, bw, bx int32
	var by, bz, bA, qo, qp, qq, cV, qr, bB, qs, qt, qu, ah, qv, qw, cW int32
	var qx, qy, cX, hL, et, eu, ev, ew, ex, ey, ez, eA, eB, qz, hM, hN int32
	var cY, qA, qB, eC, qC, hO, qD, hP, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, qE, hQ, aD, cZ, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var qF, c0, qG, qH, qI, Y, qJ, c1, qK, hR, qL, eO, eP, qM, qN, c2 int32
	var qO, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, qP, qQ, eQ, qR int32
	var qS, qT, g, h, i, j, k, l, n, o, p, q, r, s, qU, qV int32
	var qW, qX, qY, qZ, D, q0, q1, q2, h3, h4, h5, h6, q3, h7, q4, bC int32
	var bD, bE, bF, q5, q6, q7, q8, q9, ra, eR, rb, rc, rd int32
	_ = kx
	B = 0
	h8 = m.G1
	if h8 == 2 {
		goto N
	}
	S = l0
	Z = l1
	eS = l2
O:
	ih = m.G1
	if ih == 2 {
		goto P
	}
	ai = B
Q:
	io = m.G1
	if io != 0 {
		goto R
	}
	bG = base.B2i32(S <= 0)
S:
	ip = m.G1
	if ip == 0 {
		goto T
	}
	c5 = bG
U:
	ir = m.G1
	eU = 0
	if base.B2i32(ir == eU)|base.B2i32(ai == eU) != 0 {
		goto V
	}
W:
	it = m.G1
	if it == 0 {
		goto X
	}
	c6 = c5
Y:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(ai == 1) != 0 {
		goto Z
	}
	e5 = S
aa:
	bI = c6
	aN = e5
ab:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(ai == 2) != 0 {
		goto ac
	}
	ap = aN
	aq = Z
	ar = bI
ad:
	jW = m.G1
	jX = m.G1
	if jX != 0 {
		goto ae
	}
	fo = base.B2i32(aq != ar)
af:
	if fo != 0 {
		goto ag
	}
	fp = 1
ah:
	if fp != 0 {
		goto ai
	}
aj:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(ai == 4) != 0 {
		goto ak
	}
	h7 = ap
al:
	q4 = m.G1
	if q4 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	ie = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	S = id
	Z = ie
	eS = ig
	goto O
c:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = bF
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 4
	ra = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bC
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = bE
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 12
	m.StepsLeft = b
	return 0
P:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	ai = in
	goto Q
R:
	bG = eS
	goto S
T:
	if bG != 0 {
		eT = bG
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if S == 1 {
		c6 = c4
		goto Y
	}
	if S != 2 {
		eT = c4
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bI = c4
	aN = iq
	goto ab
o:
	c5 = eT
	goto U
V:
	eV = 1
	m.StepsLeft = b - 1
	Fn8492(m, S, eV, 2)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == eV {
		bC = S
		bD = Z
		bE = c5
		bF = 0
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eW = 0
	iv = m.G1
	if iv == 2 {
		goto an
	}
	eX = eW
ao:
	iC = m.G1
	if iC == 2 {
		goto ap
	}
	eY = eW
aq:
	iJ = m.G1
	if iJ == 0 {
		goto ar
	}
	bH = eX
as:
	iL = m.G1
	eZ = 0
	if base.B2i32(iL == eZ)|base.B2i32(eY == eZ) != 0 {
		goto at
	}
	e1 = bH
au:
	iO = m.G1
	if iO == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e4 = 1
	iZ = m.G1
	if iZ == e4 {
		bC = S
		bD = Z
		bE = c6
		bF = e4
		goto c
	}
	e5 = e3
	goto aa
an:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	eX = iB
	goto ao
aw:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = e0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	e2 = 4
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + e2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = bH
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + e2
	e3 = 0
	goto p
ap:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	eY = iI
	goto aq
ar:
	iK = *(*int32)(unsafe.Add(a, _consts[76]))
	bH = iK
	goto as
at:
	e0 = 0
	m.StepsLeft = b - 1
	iM = Fn6307(m, bH, e0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto aw
	}
	e1 = iM
	goto au
av:
	e3 = e1
	goto p
ac:
	i1 = m.G1
	if i1 == 2 {
		goto ax
	}
	v = aN
	aO = B
	e6 = B
	ak = B
	e7 = B
	al = B
ay:
	jc = m.G1
	if jc == 2 {
		goto az
	}
	aP = B
aA:
	jj = m.G1
	if jj == 0 {
		goto aB
	}
	aa = e6
	T = e7
aC:
	jk = m.G1
	if jk == 0 {
		goto aD
	}
	fb = aO
	am = aa
	aQ = al
aE:
	bK = fb
	fc = ak
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn != 0 {
		goto aG
	}
	bL = base.B2i32(bK != 18065840)
aH:
	jo = m.G1
	if jo == 0 {
		goto aI
	}
	c8 = bK
	c9 = bL
aJ:
	jp = m.G1
	fe = 0
	if base.B2i32(jp == fe)|base.B2i32(aP == fe) != 0 {
		goto aK
	}
aL:
	jr = m.G1
	if jr == 0 {
		goto aM
	}
	da = c8
	bM = c9
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	dc = da
aP:
	jt = m.G1
	if jt == 0 {
		aS = v
		aT = dc
		aU = am
		aV = bM
		an = T
		aW = aQ
		goto d
	}
	ff = dc
	fg = bM
aQ:
	ju = m.G1
	if ju == 0 {
		goto aR
	}
	fi = v
	fj = T
aS:
	aS = fi
	aT = ff
	aU = am
	aV = fg
	an = fj
	aW = aQ
d:
	jx = m.G1
	if jx == 0 {
		dg = an
		goto j
	}
	bN = aS
	de = aT
	bO = aU
	bP = aV
	bQ = an
	bR = aW
aT:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(aP == 1) != 0 {
		goto aU
	}
	bS = de
aV:
	jB = m.G1
	if jB == 0 {
		goto aW
	}
	aX = bN
aX:
	jD = m.G1
	if aX != 0 {
		goto aY
	}
	fl = 1
aZ:
	if fl != 0 {
		goto a0
	}
	bT = aX
a1:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aP == 3) != 0 {
		goto a2
	}
	fn = bT
a3:
	jL = m.G1
	if jL == 0 {
		dg = fn
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jV = m.G1
	if jV == 1 {
		bC = aN
		bD = Z
		bE = bI
		bF = 2
		goto c
	}
	ap = aN
	aq = dg
	ar = bI
	goto ad
ax:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 24
	i5 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v = i6
	aO = jb
	e6 = i7
	ak = i9
	e7 = i8
	al = ja
	goto ay
e:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = b0
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bU
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bZ
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 24
	dg = 0
	goto j
az:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	aP = ji
	goto aA
aB:
	aa = base.B2i32(v == 0)
	T = 10
	goto aC
aD:
	if aa != 0 {
		aS = v
		aT = aO
		aU = aa
		aV = ak
		an = T
		aW = al
		goto d
	}
	if v&3 != 0 {
		aS = v
		aT = aO
		aU = aa
		aV = ak
		an = T
		aW = al
		goto d
	}
	jl = *(*int32)(unsafe.Add(a, uint32(v)))
	if jl&31 != 12 {
		aS = v
		aT = aO
		aU = aa
		aV = ak
		an = T
		aW = al
		goto d
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bJ = jm & -2
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 18065712 {
		bN = v
		de = bJ
		bO = aa
		bP = ak
		bQ = T
		bR = al
		goto aT
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ+52)))
	if e8 != 0 {
		bJ = e8
		goto a4
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	fa = e9 & -2
	fb = fa
	am = fa
	aQ = e9
	goto aE
aG:
	bL = fc
	goto aH
aI:
	if bL != 0 {
		da = bK
		bM = bL
		goto aN
	}
	aR = am
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = base.B2i32(aR == 18065840)
	if aR == 18065840 {
		ff = aR
		fg = fd
		goto aQ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aR+52)))
	if c7 != 0 {
		aR = c7
		goto a5
	}
	c8 = c7
	c9 = fd
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3913(m, am, 18065840)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		bU = v
		bV = c8
		bW = am
		bX = c9
		bY = T
		bZ = aQ
		b0 = 0
		goto e
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	db = *(*int32)(unsafe.Add(a, uint32(da+52)))
	if db != 0 {
		bK = db
		fc = bM
		goto aF
	}
	dc = db
	goto aP
aR:
	fh = v + 20
	if aQ&1 == 0 {
		goto a6
	}
	dd = fh
a7:
	jw = *(*int32)(unsafe.Add(a, uint32(dd)))
	fi = dd
	fj = jw
	goto aS
a6:
	jv = *(*int32)(unsafe.Add(a, uint32(fh)))
	dd = jv
	goto a7
aU:
	m.StepsLeft = b - 1
	jz = Fn6338(m, bN)
	a = m.M
	b = m.StepsLeft
	fk = 1
	jA = m.G1
	if jA == fk {
		bU = bN
		bV = de
		bW = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = fk
		goto e
	}
	bS = jz
	goto aV
aW:
	jC = *(*int32)(unsafe.Add(a, _consts[77]))
	aX = jC
	goto aX
aY:
	fl = jD
	goto aZ
a0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(aP == 2) != 0 {
		goto a8
	}
	df = aX
a9:
	jH = m.G1
	if jH == 0 {
		goto ba
	}
bb:
	bT = df
	goto a1
a8:
	m.StepsLeft = b - 1
	jF = Fn7829(m, 16825488, 8)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		bU = aX
		bV = bS
		bW = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = 2
		goto e
	}
	df = jF
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[77])) = df
	goto bb
a2:
	fm = 0
	m.StepsLeft = b - 1
	jJ = Fn8516(m, bS, bT, fm, fm)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bU = bT
		bV = bS
		bW = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = 3
		goto e
	}
	fn = jJ
	goto a3
ae:
	fo = aq
	goto af
ag:
	fp = jW
	goto ah
ai:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(ai == 3) != 0 {
		goto bc
	}
bd:
	goto aj
bc:
	aY = 0
	jZ = m.G1
	if jZ == 2 {
		goto be
	}
	a0 = 16894046
	as = aY
	fq = aY
	fr = aY
	dh = aY
bf:
	j9 = m.G1
	if j9 == 2 {
		goto bg
	}
	b1 = aY
bh:
	kg = m.G1
	if kg == 0 {
		goto bi
	}
	di = fq
	U = fr
bj:
	kk = m.G1
	if kk == 0 {
		goto bk
	}
	b2 = di
bl:
	kl = m.G1
	ft = 0
	if base.B2i32(kl == ft)|base.B2i32(b1 == ft) != 0 {
		goto bm
	}
	b3 = b2
bn:
	ko = m.G1
	if ko == 0 {
		goto bo
	}
	b4 = dh
bp:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(b1 == 1) != 0 {
		goto bq
	}
	dj = as
br:
	kt = m.G1
	if kt == 0 {
		goto bs
	}
	dk = a0
	dl = dj
	dm = b3
bt:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(b1 == 2) != 0 {
		goto bu
	}
q:
	kz = m.G1
	if kz == 0 {
		goto bv
	}
r:
	kJ = m.G1
	if kJ == 1 {
		bC = ap
		bD = aq
		bE = ar
		bF = 3
		goto c
	}
	goto bd
be:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 20
	j3 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	j5 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = j4
	as = j8
	fq = j5
	fr = j6
	dh = j7
	goto bf
k:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = dr
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dn
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dq
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 20
	goto r
bg:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	b1 = kf
	goto bh
bi:
	kh = m.G0
	fs = kh - 16
	m.G0 = fs
	m.StepsLeft = b - 1
	ki = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	di = base.B2i32(kj == 2)
	U = fs
	goto bj
bk:
	if di != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = as
	b2 = U + 8
	goto bl
bm:
	m.StepsLeft = b - 1
	km = Fn8720(m, b2)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		dn = a0
		do = as
		dp = b2
		dq = dh
		dr = 0
		goto k
	}
	b3 = km
	goto bn
bo:
	kp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b4 = kp
	goto bp
bq:
	m.StepsLeft = b - 1
	kr = Fn3894(m, 0, b3, b4, a0, as)
	a = m.M
	b = m.StepsLeft
	fu = 1
	ks = m.G1
	if ks == fu {
		dn = a0
		do = as
		dp = b3
		dq = b4
		dr = fu
		goto k
	}
	dj = kr
	goto br
bs:
	ku = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dj
	kv = *(*int32)(unsafe.Add(a, _consts[79]))
	dk = ku
	dl = kv
	dm = U + 12
	goto bt
bu:
	fv = 1
	m.StepsLeft = b - 1
	kx = Fn8603(m, dk, dl, fv, dm)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == fv {
		dn = dk
		do = dl
		dp = dm
		dq = b4
		dr = 2
		goto k
	}
	goto q
bv:
	m.G0 = U + 16
	goto r
ak:
	at = 0
	kL = m.G1
	if kL == 2 {
		goto bw
	}
	fw = at
	w = ar
	H = at
	fx = B
	b5 = at
	K = at
	L = at
	d = ap
	x = at
	E = B
	y = B
	z = B
	A = B
bx:
	k3 = m.G1
	if k3 == 2 {
		goto by
	}
	e = B
bz:
	la = m.G1
	if la == 0 {
		goto bA
	}
	b6 = fw
	c = fx
bB:
	lc = m.G1
	if lc == 0 {
		goto bC
	}
	a2 = b6
	a3 = b5
bD:
	ld = m.G1
	if a2 != 0 {
		goto bE
	}
	fA = 1
bF:
	du = 0
	le = m.G1
	if base.B2i32(le == du)|base.B2i32(e == du) != 0 {
		goto bG
	}
	fB = du
bH:
	if fB != 0 {
		goto bI
	}
bJ:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 1) != 0 {
		goto bK
	}
	b8 = a2
bL:
	lO = m.G1
	if lO == 0 {
		goto bM
	}
	dD = b8
	a8 = a3
s:
	l3 = m.G1
	if l3 == 0 {
		goto bN
	}
	a9 = dD
bO:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(e == 2) != 0 {
		goto bP
	}
	dJ = w
bQ:
	mG = m.G1
	if mG == 0 {
		goto bR
	}
	cg = dJ
bS:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(e == 3) != 0 {
		goto bT
	}
bU:
	mJ = m.G1
	if mJ == 0 {
		goto bV
	}
	dK = a9
	ch = cg
	dL = a8
bW:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 4) != 0 {
		goto bX
	}
bY:
	mM = m.G1
	if mM == 0 {
		goto bZ
	}
	fY = dK
	fZ = ch
	dM = dL
b0:
	mN = m.G1
	if mN == 0 {
		goto b1
	}
	cj = fY
	dP = fZ
b2:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 5) != 0 {
		goto b3
	}
b4:
	mT = m.G1
	if mT == 0 {
		goto b5
	}
	dQ = cj
	f3 = dP
	f4 = dM
	f5 = L
b6:
	mU = m.G1
	if mU != 0 {
		goto b7
	}
	f6 = dQ + 328
	mV = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = f6
	f8 = mV
b8:
	f9 = f7
	F = f3
	dR = f4
	au = f8
b9:
	mW = m.G1
	if mW == 0 {
		goto ca
	}
	ck = f9
cb:
	mZ = m.G1
	if mZ == 0 {
		goto cc
	}
	dT = ck
	dU = H
	cm = dR
	aw = K
cd:
	m3 = m.G1
	if m3 == 0 {
		goto ce
	}
	cn = dT
cf:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 6) != 0 {
		goto cg
	}
ch:
	nF = m.G1
	if nF == 0 {
		goto ci
	}
	gx = cn
cj:
	ax = gx
ck:
	nH = m.G1
	if nH == 0 {
		goto cl
	}
	ac = dU
	ay = cm
	cu = au
cm:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(e == 7) != 0 {
		goto cn
	}
	dY = cu
co:
	nM = m.G1
	if nM != 0 {
		goto cp
	}
	az = base.B2i32(dY == 0)
cq:
	nN = m.G1
	if nN == 0 {
		goto cr
	}
	t = E
cs:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(e == 8) != 0 {
		goto ct
	}
	u = aw
cu:
	or = m.G1
	if or == 0 {
		goto cv
	}
	cx = ax
	d7 = F
cw:
	oy = m.G1
	if oy == 0 {
		goto cx
	}
	gN = cx
	gO = ay
	O = az
	I = x
	G = z
	P = A
cy:
	gP = gN
	Q = d7
	d9 = ac
	J = gO
	ad = y
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = m.G1
	if oz == 0 {
		goto cA
	}
	f = gP
	cy = d9
cB:
	oD = m.G1
	if oD == 0 {
		goto cC
	}
	be = cy
	bf = ad
cD:
	oG = m.G1
	if oG == 0 {
		goto cE
	}
	eb = be
	R = bf
cF:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(e == 9) != 0 {
		goto cG
	}
	cB = eb
cH:
	oL = m.G1
	if oL == 0 {
		goto cI
	}
	g1 = cB
	bg = R
cJ:
	oT = m.G1
	if oT == 0 {
		goto cK
	}
	g4 = g1
cL:
	aB = g4
	ae = bg
f:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(e == 10) != 0 {
		goto cM
	}
	cK = aB
cN:
	pA = m.G1
	if cK != 0 {
		goto cO
	}
	hj = 1
cP:
	if hj == 0 {
		aD = f
		cZ = Q
		aE = cK
		aF = J
		aG = u
		aH = O
		aI = I
		aJ = t
		aK = ae
		aL = G
		aM = P
		goto l
	}
	W = cK
	X = ae
b:
	pB = m.G1
	if pB == 0 {
		goto cQ
	}
	hl = Q
	hm = J
cR:
	hn = f
	ho = hl
	bl = W
	bm = hm
	bn = O
	bo = I
	bp = X
	bq = G
	br = P
cS:
	pC = m.G1
	if pC == 0 {
		goto cT
	}
	cL = hn
	cM = ho
cU:
	pE = m.G1
	if pE == 0 {
		goto cV
	}
	cN = cM
cW:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(e == 11) != 0 {
		goto cX
	}
cY:
	qg = m.G1
	if qg == 0 {
		goto cZ
	}
	hI = cL
c0:
	cU = hI
	hJ = cN
c1:
	qi = m.G1
	if qi == 0 {
		goto c2
	}
	ep = hJ
c3:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 12) != 0 {
		goto c4
	}
	eq = ep
c5:
	qn = m.G1
	if qn == 0 {
		cX = cU
		hL = eq
		et = bl
		eu = bm
		ev = u
		ew = bn
		ex = bo
		ey = t
		ez = bp
		eA = bq
		eB = br
		goto c6
	}
	bt = cU
	ag = eq
	bu = bl
	bv = bm
	er = u
	es = bn
	bw = bo
	bx = t
	by = bp
	bz = bq
	bA = br
c7:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(e == 13) != 0 {
		goto c8
	}
	cV = er
c9:
	qr = m.G1
	if qr == 0 {
		goto da
	}
	bB = es
db:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(e == 14) != 0 {
		goto dc
	}
	ah = cV
dd:
	qv = m.G1
	if qv == 0 {
		goto de
	}
	cW = bv
df:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 15) != 0 {
		goto dg
	}
dh:
	cX = bt
	hL = ag
	et = bu
	eu = cW
	ev = ah
	ew = bB
	ex = bw
	ey = bx
	ez = by
	eA = bz
	eB = bA
c6:
	qz = m.G1
	if qz == 0 {
		goto di
	}
	hP = hL
dj:
	eD = cX
	eE = hP
	eF = et
	eG = eu
	eH = ev
	eI = ew
	eJ = ex
	eK = ey
	eL = ez
	eM = eA
	eN = eB
t:
	qE = m.G1
	if qE != 0 {
		goto dk
	}
	hQ = d
dl:
	aD = hQ
	cZ = eE
	aE = eF
	aF = eG
	aG = eH
	aH = eI
	aI = eJ
	aJ = eK
	aK = eL
	aL = eM
	aM = eN
l:
	qF = m.G1
	if qF == 0 {
		goto dm
	}
	c0 = cZ
dn:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(e == 16) != 0 {
		goto do
	}
	Y = aD
dp:
	qJ = m.G1
	if qJ != 0 {
		goto dq
	}
	c1 = base.B2i32(Y == 0)
dr:
	qK = m.G1
	if qK == 0 {
		goto ds
	}
	eP = c1
dt:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(e == 17) != 0 {
		goto du
	}
dv:
	c2 = eP
m:
	qO = m.G1
	if qO == 0 {
		goto dw
	}
	hS = Y
	hT = c2
	hU = aE
	hV = aF
	hW = aG
	hX = aH
	hY = aI
	hZ = aJ
	h0 = aK
	h1 = aL
	h2 = aM
dx:
	qP = m.G1
	if qP == 0 {
		goto dy
	}
	eQ = hT
dz:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(e == 18) != 0 {
		goto dA
	}
dB:
	qT = m.G1
	if qT == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q3 = m.G1
	if q3 == 1 {
		bC = h3
		bD = h4
		bE = h5
		bF = 4
		goto c
	}
	h7 = h6
	goto al
bw:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 52
	kP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(C)))
	kR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(C)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(C)+24))
	kV = *(*int32)(unsafe.Add(a, uint32(C)+28))
	kW = *(*int32)(unsafe.Add(a, uint32(C)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(C)+36))
	kY = *(*int32)(unsafe.Add(a, uint32(C)+40))
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fw = k2
	w = kQ
	H = kS
	fx = kR
	b5 = kT
	K = kV
	L = kU
	d = k1
	x = kZ
	E = kW
	y = kX
	z = kY
	A = k0
	goto bx
a:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = s
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = r
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 52
	h3 = ap
	h4 = aq
	h5 = ar
	h6 = 0
	goto u
by:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	e = k9
	goto bz
bA:
	lb = m.G0
	fy = lb + -64
	m.G0 = fy
	b6 = base.B2i32(w == 0)
	c = fy
	goto bB
bC:
	if b6 != 0 {
		dD = b6
		a8 = b5
		goto s
	}
	fz = w & 3
	if fz != 0 {
		dD = fz
		a8 = b5
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	dt = ds & 2048
	if dt != 0 {
		dK = ds
		ch = w
		dL = dt
		goto bW
	}
	a2 = base.B2i32(ds&16415 != 16389)
	a3 = dt
	goto bD
bE:
	fA = ld
	goto bF
bG:
	fB = fA
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn7454(m, w)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = a2
		h = w
		i = H
		j = a3
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 0
		goto a
	}
	goto bJ
bK:
	dv = 0
	lh = m.G1
	if lh == 2 {
		goto dD
	}
	dw = d
	dx = 3569
	b7 = 1
	fC = dv
	fD = dv
dE:
	lr = m.G1
	if lr == 2 {
		goto dF
	}
	fE = dv
dG:
	ly = m.G1
	if ly == 0 {
		goto dH
	}
	dz = fC
	dA = fD
dI:
	lA = m.G1
	fG = 0
	if base.B2i32(lA == fG)|base.B2i32(fE == fG) != 0 {
		goto dJ
	}
	fH = b7
dK:
	lD = m.G1
	if lD == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fJ = 1
	lN = m.G1
	if lN == fJ {
		g = a2
		h = w
		i = H
		j = a3
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = fJ
		goto a
	}
	b8 = fI
	goto bL
dD:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 20
	ll = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(a4)))
	ln = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	dw = lm
	dx = ln
	b7 = lo
	fC = lq
	fD = lp
	goto dE
dM:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = 0
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 4
	lJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dw
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dz
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 20
	fI = 0
	goto v
dF:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	fE = lx
	goto dG
dH:
	lz = m.G0
	dy = lz - 16
	m.G0 = dy
	fF = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = fF
	dz = fF
	dA = dy
	goto dI
dJ:
	m.StepsLeft = b - 1
	lB = Fn8526(m, dz, dw, dx, b7)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		goto dM
	}
	fH = lB
	goto dK
dL:
	m.G0 = dA + 16
	fI = fH
	goto v
bM:
	lP = base.B2i32(b8 == 0)
	if b8 == 0 {
		fY = lP
		fZ = w
		dM = a3
		goto b0
	}
	dB = 0
	fK = *(*int32)(unsafe.Add(a, _consts[31]))
	if fK == dB {
		goto dN
	}
	a6 = fK
	fL = L
dO:
	if a6 != 0 {
		goto dP
	}
dQ:
	dC = a6
	a7 = a6
w:
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if lT == 1 {
		goto dR
	}
dS:
	if a7 == 0 {
		goto dT
	}
	fO = a7 + 328
dU:
	lZ = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = lZ
dV:
	f9 = dC
	F = w
	dR = a7
	au = fP
	goto b9
dN:
	b9 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b9
	if b9 == 0 {
		dC = b9
		a7 = dB
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	lQ = base.B2i32(ca == 0)
	if ca == 0 {
		dC = ca
		a7 = dB
		goto w
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	a6 = lR
	fL = lQ
	goto dO
dP:
	fM = *(*int32)(unsafe.Add(a, _consts[33]))
	lS = base.B2i32(fM == 0)
	if fM == 0 {
		dQ = a6
		f3 = w
		f4 = lS
		f5 = fL
		goto b6
	}
	goto dQ
dR:
	lU = *(*int32)(unsafe.Add(a, _consts[32]))
	fN = lU + 616
	lV = *(*int32)(unsafe.Add(a, uint32(fN)))
	if lV != 0 {
		fO = fN
		goto dU
	}
	goto dS
dT:
	lW = *(*int32)(unsafe.Add(a, _consts[32]))
	lX = *(*int32)(unsafe.Add(a, uint32(lW+32)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX+328)))
	fP = lY
	goto dV
bN:
	l4 = *(*int32)(unsafe.Add(a, _consts[23]))
	a9 = l4
	goto bO
bP:
	cb = 0
	l6 = m.G1
	if l6 == 2 {
		goto dW
	}
	ab = w
	fQ = cb
	fR = cb
	fS = cb
dX:
	mf = m.G1
	if mf == 2 {
		goto dY
	}
	fT = cb
dZ:
	mm = m.G1
	if mm == 0 {
		goto d0
	}
	dF = ab
	cd = fQ
	dG = fR
	dH = fS
d1:
	mq = m.G1
	fV = 0
	if base.B2i32(mq == fV)|base.B2i32(fT == fV) != 0 {
		goto d2
	}
	ce = cd
d3:
	mt = m.G1
	if mt == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mF = m.G1
	if mF == 1 {
		g = a9
		h = w
		i = H
		j = a8
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 2
		goto a
	}
	dJ = fX
	goto bQ
dW:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 16
	ma = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(cc)))
	mc = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	md = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	me = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ab = mb
	fQ = mc
	fR = me
	fS = md
	goto dX
d5:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = 0
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dF
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dG
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	fX = 0
	goto x
dY:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	fT = ml
	goto dZ
d0:
	mn = m.G0
	dE = mn - 16
	m.G0 = dE
	if ab == 0 {
		goto y
	}
	if ab&3 != 0 {
		goto y
	}
	ba = ab + 4
g:
	mo = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	mp = Fn5947(m, mo)
	a = m.M
	b = m.StepsLeft
	dF = 0
	cd = mp
	dG = dE + 15
	dH = dE
	goto d1
y:
	switch ab {
	case 0:
		ba = 18728596
		goto g
	default:
	case 2:
		goto d6
	case 6:
		goto d7
	}
	if ab&1 != 0 {
		goto d8
	}
	fU = 18730076
d9:
	ba = fU
	goto g
d7:
	ba = 18728592
	goto g
d6:
	ba = 18728588
	goto g
d8:
	fU = 18728524
	goto d9
d2:
	m.StepsLeft = b - 1
	mr = Fn8321(m, cd, dG, 4561)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto d5
	}
	ce = mr
	goto d3
d4:
	if ce == 2 {
		dI = dF
		goto z
	}
	fW = ce + 16
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	if mu&32 == 0 {
		dI = fW
		goto z
	}
	mv = *(*int32)(unsafe.Add(a, uint32(fW)))
	dI = mv
z:
	m.G0 = dH + 16
	fX = dI
	goto x
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dJ
	cg = c + 48
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3887(m, a9, 16812682, cg)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		g = a9
		h = cg
		i = H
		j = a8
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 3
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn3997(m, ch)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		g = dK
		h = ch
		i = H
		j = dL
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 4
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	mO = *(*int32)(unsafe.Add(a, _consts[23]))
	if d == 0 {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	bb = d + 4
h:
	ci = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ci == 0 {
		goto ea
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if mP&8220 != 0 {
		goto eb
	}
	f2 = ci
ec:
	dO = f2
ed:
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	cj = mO
	dP = dO
	goto b2
A:
	switch d {
	case 0:
		bb = 18728596
		goto h
	default:
	case 2:
		goto ee
	case 6:
		goto ef
	}
	if d&1 != 0 {
		goto eg
	}
	f0 = 18730076
eh:
	bb = f0
	goto h
ef:
	bb = 18728592
	goto h
ee:
	bb = 18728588
	goto h
eg:
	f0 = 18728524
	goto eh
ea:
	dO = 0
	goto ed
eb:
	f1 = ci
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f1+20)))
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if mQ&8220 != 0 {
		f1 = dN
		goto ei
	}
	f2 = dN
	goto ec
b3:
	m.StepsLeft = b - 1
	Fn3887(m, cj, 16964412, c)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		g = cj
		h = dP
		i = H
		j = dM
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 5
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	f7 = dQ
	f8 = f5
	goto b8
ca:
	mX = *(*int32)(unsafe.Add(a, uint32(F&-65536)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+36)))
	ck = base.B2i32(au != mY)
	goto cb
cc:
	if ck != 0 {
		hS = ck
		hT = F
		hU = H
		hV = dR
		hW = K
		hX = au
		hY = x
		hZ = E
		h0 = y
		h1 = z
		h2 = A
		goto dx
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(F)))
	av = m0
	ga = H
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = av | 128
	if av != dS {
		goto ek
	}
	gb = ga
	gc = dS
el:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gd
	m2 = *(*int32)(unsafe.Add(a, _consts[31]))
	dT = gd
	dU = gb
	cm = m2
	aw = gc
	goto cd
ek:
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if bc == av {
		goto em
	}
	cl = bc
en:
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	m1 = base.B2i32(av != bc)
	if av != bc {
		av = bc
		ga = cl
		goto ej
	}
	gb = cl
	gc = m1
	goto el
em:
	cl = dS
	goto en
ce:
	if cm != 0 {
		ax = dT
		goto ck
	}
	cn = c + 60
	goto cf
cg:
	bd = 0
	m5 = m.G1
	if m5 == 2 {
		goto eo
	}
	cp = cn
	ge = bd
	gf = bd
	gg = bd
ep:
	ne = m.G1
	if ne == 2 {
		goto eq
	}
	gh = bd
er:
	nl = m.G1
	if nl == 0 {
		goto es
	}
	gn = bd
	cr = ge
	gp = gf
	cs = gg
et:
	np = m.G1
	if np == 0 {
		goto eu
	}
	dX = gp
ev:
	ns = m.G1
	gw = 0
	if base.B2i32(ns == gw)|base.B2i32(gh == gw) != 0 {
		goto ew
	}
B:
	nu = m.G1
	if nu == 0 {
		goto ex
	}
C:
	nE = m.G1
	if nE == 1 {
		g = cn
		h = F
		i = dU
		j = cm
		k = aw
		l = au
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 6
		goto a
	}
	goto ch
eo:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 16
	m9 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(co)))
	nb = *(*int32)(unsafe.Add(a, uint32(co)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(co)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = na
	ge = nd
	gf = nb
	gg = nc
	goto ep
ey:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = 0
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cp
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = cr
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 16
	goto C
eq:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	gh = nk
	goto er
es:
	nm = m.G0
	dV = nm - 16
	m.G0 = dV
	gi = *(*int32)(unsafe.Add(a, _consts[32]))
	gj = *(*int32)(unsafe.Add(a, _consts[31]))
	if gj != 0 {
		cq = gj
		goto D
	}
	gk = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = gk
	gl = 0
	gm = *(*int32)(unsafe.Add(a, uint32(gk+28)))
	if gm == gl {
		cq = gl
		goto D
	}
	nn = *(*int32)(unsafe.Add(a, uint32(gm+12)))
	cq = nn
D:
	no = *(*int32)(unsafe.Add(a, uint32(gi+44)))
	gn = base.B2i32(cq != no)
	cr = dV
	gp = cq
	cs = gi
	goto et
eu:
	if gn == 0 {
		goto ez
	}
	gs = *(*int32)(unsafe.Add(a, _consts[31]))
	if gs != 0 {
		dW = gs
		goto E
	}
	gt = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = gt
	gu = 0
	gv = *(*int32)(unsafe.Add(a, uint32(gt+28)))
	if gv == gu {
		dW = gu
		goto E
	}
	nr = *(*int32)(unsafe.Add(a, uint32(gv+12)))
	dW = nr
E:
	dX = dW
	goto ev
ez:
	gq = cs + 48
	nq = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = nq + 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	*(*int32)(unsafe.Add(a, uint32(cp))) = gr
	goto B
ew:
	m.StepsLeft = b - 1
	Fn8976(m, dX, cs, cp)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto ey
	}
	goto B
ex:
	m.G0 = cr + 16
	goto C
ci:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gx = nG
	goto cj
cl:
	gy = au + 556
	nI = *(*int32)(unsafe.Add(a, uint32(gy)))
	ac = c + 56
	ay = gy
	cu = nI
	goto cm
cn:
	m.StepsLeft = b - 1
	nK = Fn7354(m, cu, F, ac)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		g = ax
		h = F
		i = ac
		j = ay
		k = aw
		l = cu
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 7
		goto a
	}
	dY = nK
	goto co
cp:
	az = dY
	goto cq
cr:
	if az != 0 {
		bt = ax
		ag = F
		bu = ac
		bv = ay
		er = aw
		es = az
		bw = x
		bx = E
		by = y
		bz = z
		bA = A
		goto c7
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = nO
	goto cs
ct:
	dZ = 0
	nQ = m.G1
	if nQ == 2 {
		goto eA
	}
	V = t
	gz = dZ
	gA = dZ
eB:
	nY = m.G1
	if nY == 2 {
		goto eC
	}
	d1 = dZ
eD:
	n5 = m.G1
	if n5 == 0 {
		goto eE
	}
	cv = gz
	aA = gA
eF:
	n8 = m.G1
	gD = 0
	if base.B2i32(n8 == gD)|base.B2i32(d1 == gD) != 0 {
		goto eG
	}
	N = cv
eH:
	ob = m.G1
	if ob == 0 {
		goto eI
	}
	d2 = V
eJ:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(d1 == 1) != 0 {
		goto eK
	}
eL:
	og = m.G1
	if og == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	oq = m.G1
	if oq == 1 {
		g = ax
		h = F
		i = ac
		j = ay
		k = aw
		l = az
		n = x
		o = t
		p = y
		q = z
		r = A
		s = 8
		goto a
	}
	u = d4
	goto cu
eA:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 12
	nU = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(nU)))
	nV = *(*int32)(unsafe.Add(a, uint32(d0)))
	nW = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	V = nV
	gz = nX
	gA = nW
	goto eB
F:
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = gJ
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 4
	om = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = gH
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = aA
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 12
	d4 = 0
	goto n
eC:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	d1 = n4
	goto eD
eE:
	gB = *(*int32)(unsafe.Add(a, uint32(V)))
	if gB&8192 != 0 {
		goto eN
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	gC = n6
eO:
	n7 = *(*int32)(unsafe.Add(a, _consts[26]))
	cv = n7
	aA = gC
	goto eF
eN:
	gC = int32(uint32(gB)>>15) & 127
	goto eO
eG:
	m.StepsLeft = b - 1
	n9 = Fn2958(m, cv, aA)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		gH = V
		gI = cv
		gJ = 0
		goto F
	}
	N = n9
	goto eH
eI:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if oc&32 != 0 {
		goto eP
	}
	od = *(*int32)(unsafe.Add(a, uint32(V+20)))
	gE = od
eQ:
	d2 = gE
	goto eJ
eP:
	gE = V + 12
	goto eQ
eK:
	m.StepsLeft = b - 1
	Fn2962(m, N, 0, aA, d2, N)
	a = m.M
	b = m.StepsLeft
	gF = 1
	of = m.G1
	if of == gF {
		gH = d2
		gI = N
		gJ = gF
		goto F
	}
	goto eL
eM:
	gG = *(*int32)(unsafe.Add(a, uint32(N)))
	if gG&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(N+12))) = aA
		d4 = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gG&-4161537 | aA<<15
	d4 = N
	goto n
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax
	os = *(*int32)(unsafe.Add(a, _consts[31]))
	if os == 0 {
		goto eR
	}
eS:
	gL = *(*int32)(unsafe.Add(a, uint32(t)))
	if gL&8192 != 0 {
		goto eT
	}
	ox = *(*int32)(unsafe.Add(a, uint32(t+12)))
	d6 = ox
eU:
	cx = base.B2i32(d6 <= 0)
	d7 = d6
	goto cw
eR:
	cw = *(*int32)(unsafe.Add(a, _consts[32]))
	ot = *(*int32)(unsafe.Add(a, uint32(cw+184)))
	ou = *(*int32)(unsafe.Add(a, uint32(cw+44)))
	if ot == ou {
	}
	d5 = cw + 48
	ov = *(*int32)(unsafe.Add(a, uint32(d5)))
	gK = ov - 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = gK
	*(*int32)(unsafe.Add(a, uint32(c+60))) = gK
	ow = *(*int32)(unsafe.Add(a, uint32(d5)))
	if ow == 0 {
		goto eV
	}
eW:
	goto eS
eV:
	*(*int32)(unsafe.Add(a, uint32(cw+44))) = 0
	goto eW
eT:
	d6 = int32(uint32(gL)>>15) & 127
	goto eU
cx:
	if cx != 0 {
		hn = cx
		ho = d7
		bl = ac
		bm = ay
		bn = az
		bo = x
		bp = y
		bq = z
		br = A
		goto cS
	}
	d8 = 0
	gM = base.B2i32(d == d8)
	gN = gM
	gO = d8
	O = u + 12
	I = d + 16
	G = gM | base.B2i32(d&3 != d8)
	P = u + 20
	goto cy
cA:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if oA&32 != 0 {
		goto eX
	}
	oB = *(*int32)(unsafe.Add(a, uint32(P)))
	gQ = oB
eY:
	ea = *(*int32)(unsafe.Add(a, uint32(gQ+J)))
	if ea == d {
		eD = ea
		eE = Q
		eF = d9
		eG = J
		eH = u
		eI = O
		eJ = I
		eK = t
		eL = ad
		eM = G
		eN = P
		goto t
	}
	oC = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	f = ea
	cy = oC & 32
	goto cB
eX:
	gQ = O
	goto eY
cC:
	if cy != 0 {
		aB = cy
		ae = ad
		goto f
	}
	oE = base.B2i32(f == 0)
	if f == 0 {
		W = oE
		X = ad
		goto b
	}
	if f&3 == 0 {
		gS = *(*int32)(unsafe.Add(a, uint32(f+4)))
		oF = *(*int32)(unsafe.Add(a, _consts[61]))
		be = base.B2i32(gS != oF)
		bf = gS
		goto cD
	}
	cz = 0
	gR = base.B2i32(G|base.B2i32(f&1 == cz) == cz)
	if G|base.B2i32(f&1 == cz) == cz {
		aB = gR
		ae = ad
		goto f
	}
	W = gR
	X = ad
	goto b
cE:
	if be != 0 {
		g1 = be
		bg = bf
		goto cJ
	}
	if G != 0 {
		aB = be
		ae = bf
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	oH = base.B2i32(gT&31 != 5)
	if gT&31 != 5 {
		aB = oH
		ae = bf
		goto f
	}
	gU = 12
	cA = *(*int32)(unsafe.Add(a, uint32(f+gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(d+gU)))
	gW = base.B2i32(cA != gV)
	if cA != gV {
		W = gW
		X = cA
		goto b
	}
	eb = gW
	R = cA
	goto cF
cG:
	m.StepsLeft = b - 1
	oJ = Fn7529(m, f, d)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		g = f
		h = Q
		i = eb
		j = J
		k = u
		l = O
		n = I
		o = t
		p = R
		q = G
		r = P
		s = 9
		goto a
	}
	cB = oJ
	goto cH
cI:
	oM = base.B2i32(cB == 0)
	if cB == 0 {
		W = oM
		X = R
		goto b
	}
	gX = f + 16
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if oN&32 != 0 {
		goto eZ
	}
	ec = gX
e0:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if oP&32 != 0 {
		goto e1
	}
	cC = I
e2:
	if ec == cC {
		aD = f
		cZ = Q
		aE = cC
		aF = J
		aG = u
		aH = O
		aI = I
		aJ = t
		aK = R
		aL = G
		aM = P
		goto l
	}
	if R != 0 {
		goto e3
	}
e4:
	cD = 0
e5:
	if cD != 0 {
		W = cD
		X = R
		goto b
	}
	aD = f
	cZ = Q
	aE = cD
	aF = J
	aG = u
	aH = O
	aI = I
	aJ = t
	aK = R
	aL = G
	aM = P
	goto l
eZ:
	oO = *(*int32)(unsafe.Add(a, uint32(gX)))
	ec = oO
	goto e0
e1:
	oQ = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = oQ
	goto e2
e3:
	ed = ec
	ee = cC
	gY = R
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gZ = oR - oS
	if gZ != 0 {
		cD = gZ
		goto e5
	}
	ef = 1
	g0 = gY - ef
	if g0 != 0 {
		ed = ed + ef
		ee = ee + ef
		gY = g0
		goto e6
	}
	goto e4
cK:
	g2 = *(*int32)(unsafe.Add(a, _consts[82]))
	g3 = base.B2i32(bg == g2)
	if bg == g2 {
		W = g3
		X = bg
		goto b
	}
	g4 = g3
	goto cL
cM:
	cE = 0
	oV = m.G1
	if oV == 2 {
		goto e7
	}
	aC = f
	cF = d
	g5 = cE
	g6 = cE
	g7 = cE
e8:
	o5 = m.G1
	if o5 == 2 {
		goto e9
	}
	eg = cE
fa:
	pc = m.G1
	if pc == 0 {
		goto fb
	}
	bi = g5
	cG = g6
	cH = g7
fc:
	pe = m.G1
	g9 = 0
	if base.B2i32(pe == g9)|base.B2i32(eg == g9) != 0 {
		goto fd
	}
	bj = cG
fe:
	ph = m.G1
	if ph != 0 {
		goto ff
	}
	eh = base.B2i32(bj == 0)
fg:
	pi = m.G1
	if pi == 0 {
		goto fh
	}
	hb = bj
fi:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(eg == 1) != 0 {
		goto fj
	}
	ek = aC
fk:
	po = m.G1
	if po != 0 {
		goto fl
	}
	if ek&-3 != 0 {
		goto fm
	}
	hc = 0
fn:
	hd = hc
fo:
	he = hd
fp:
	pp = m.G1
	if pp == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pz = m.G1
	if pz == 1 {
		g = f
		h = Q
		i = aB
		j = J
		k = u
		l = O
		n = I
		o = t
		p = ae
		q = G
		r = P
		s = 10
		goto a
	}
	cK = hi
	goto cN
e7:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 20
	oZ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	o1 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	o2 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	o4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aC = o0
	cF = o4
	g5 = o1
	g6 = o2
	g7 = o3
	goto e8
H:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = hh
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aC
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = hf
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = hg
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 20
	hi = 0
	goto G
e9:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	eg = pb
	goto fa
fb:
	pd = m.G0
	af = pd - 32
	m.G0 = af
	g8 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = g8
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 303130
	bi = af
	cG = g8
	cH = af + 8
	goto fc
fd:
	m.StepsLeft = b - 1
	pf = Fn8515(m, cG, aC, 140, cH)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		hf = cG
		hg = cH
		hh = 0
		goto H
	}
	bj = pf
	goto fe
ff:
	eh = cH
	goto fg
fh:
	if eh != 0 {
		cJ = bj
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if ei == 0 {
		cJ = ei
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ei+8)))
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if pj&15 != 1 {
		cJ = cI
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	if pk != 3323 {
		cJ = cI
		goto i
	}
	if aC == cF {
		goto fr
	}
	ha = 0
fs:
	he = ha
	goto fp
i:
	*(*int32)(unsafe.Add(a, uint32(bi))) = cF
	hb = cJ
	goto fi
fr:
	ha = 6
	goto fs
fj:
	ej = 1
	m.StepsLeft = b - 1
	pm = Fn8516(m, aC, 140, ej, bi)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == ej {
		hf = hb
		hg = eh
		hh = ej
		goto H
	}
	ek = pm
	goto fk
fl:
	hd = ek
	goto fo
fm:
	hc = 6
	goto fn
fq:
	m.G0 = bi + 32
	hi = he
	goto G
cO:
	hj = pA
	goto cP
cQ:
	hk = J + 4
	el = Q - 1
	if el != 0 {
		gP = f
		Q = el
		d9 = W
		J = hk
		ad = X
		goto cz
	}
	hl = el
	hm = hk
	goto cR
cT:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hp
	pD = *(*int32)(unsafe.Add(a, _consts[31]))
	cL = hp
	cM = pD
	goto cU
cV:
	if cM != 0 {
		cU = cL
		hJ = cM
		goto c1
	}
	cN = c + 60
	goto cW
cX:
	bs = 0
	pG = m.G1
	if pG == 2 {
		goto ft
	}
	cP = cN
	hq = bs
	hr = bs
	hs = bs
fu:
	pP = m.G1
	if pP == 2 {
		goto fv
	}
	ht = bs
fw:
	pW = m.G1
	if pW == 0 {
		goto fx
	}
	hz = bs
	cR = hq
	hA = hr
	cS = hs
fy:
	p0 = m.G1
	if p0 == 0 {
		goto fz
	}
	eo = hA
fA:
	p3 = m.G1
	hH = 0
	if base.B2i32(p3 == hH)|base.B2i32(ht == hH) != 0 {
		goto fB
	}
I:
	p5 = m.G1
	if p5 == 0 {
		goto fC
	}
J:
	qf = m.G1
	if qf == 1 {
		g = cL
		h = cN
		i = bl
		j = bm
		k = u
		l = bn
		n = bo
		o = t
		p = bp
		q = bq
		r = br
		s = 11
		goto a
	}
	goto cY
ft:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 16
	pK = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(cO)))
	pM = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = pL
	hq = pO
	hr = pM
	hs = pN
	goto fu
fD:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cP
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = cR
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 16
	goto J
fv:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 4
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	ht = pV
	goto fw
fx:
	pX = m.G0
	em = pX - 16
	m.G0 = em
	hu = *(*int32)(unsafe.Add(a, _consts[32]))
	hv = *(*int32)(unsafe.Add(a, _consts[31]))
	if hv != 0 {
		cQ = hv
		goto K
	}
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = hw
	hx = 0
	hy = *(*int32)(unsafe.Add(a, uint32(hw+28)))
	if hy == hx {
		cQ = hx
		goto K
	}
	pY = *(*int32)(unsafe.Add(a, uint32(hy+12)))
	cQ = pY
K:
	pZ = *(*int32)(unsafe.Add(a, uint32(hu+44)))
	hz = base.B2i32(cQ != pZ)
	cR = em
	hA = cQ
	cS = hu
	goto fy
fz:
	if hz == 0 {
		goto fE
	}
	hD = *(*int32)(unsafe.Add(a, _consts[31]))
	if hD != 0 {
		en = hD
		goto L
	}
	hE = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = hE
	hF = 0
	hG = *(*int32)(unsafe.Add(a, uint32(hE+28)))
	if hG == hF {
		en = hF
		goto L
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(hG+12)))
	en = p2
L:
	eo = en
	goto fA
fE:
	hB = cS + 48
	p1 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = p1 + 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	*(*int32)(unsafe.Add(a, uint32(cP))) = hC
	goto I
fB:
	m.StepsLeft = b - 1
	Fn8976(m, eo, cS, cP)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		goto fD
	}
	goto I
fC:
	m.G0 = cR + 16
	goto J
cZ:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hI = qh
	goto c0
c2:
	hK = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hK
	qj = *(*int32)(unsafe.Add(a, uint32(hK)))
	ep = qj
	goto c3
c4:
	m.StepsLeft = b - 1
	ql = Fn2972(m, t, d)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		g = cU
		h = ep
		i = bl
		j = bm
		k = u
		l = bn
		n = bo
		o = t
		p = bp
		q = bq
		r = br
		s = 12
		goto a
	}
	eq = ql
	goto c5
c8:
	m.StepsLeft = b - 1
	qp = Fn4374(m, ag)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		g = bt
		h = ag
		i = bu
		j = bv
		k = er
		l = es
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = 13
		goto a
	}
	cV = qp
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cV
	bB = c + 32
	goto db
dc:
	m.StepsLeft = b - 1
	qt = Fn2960(m, 2, bB)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		g = bt
		h = ag
		i = bu
		j = bv
		k = cV
		l = bB
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = 14
		goto a
	}
	ah = qt
	goto dd
de:
	if ah == 0 {
		goto M
	}
	if ah&3 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 0
M:
	qw = *(*int32)(unsafe.Add(a, uint32(bv)))
	cW = qw
	goto df
dg:
	m.StepsLeft = b - 1
	Fn7361(m, cW, ag, ah)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		g = bt
		h = ag
		i = bu
		j = cW
		k = ah
		l = bB
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = 15
		goto a
	}
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cX
	hM = *(*int32)(unsafe.Add(a, _consts[31]))
	if hM != 0 {
		eD = cX
		eE = hM
		eF = et
		eG = eu
		eH = ev
		eI = ew
		eJ = ex
		eK = ey
		eL = ez
		eM = eA
		eN = eB
		goto t
	}
	hN = c + 60
	cY = *(*int32)(unsafe.Add(a, _consts[32]))
	qA = *(*int32)(unsafe.Add(a, uint32(cY+184)))
	qB = *(*int32)(unsafe.Add(a, uint32(cY+44)))
	if qA == qB {
	}
	eC = cY + 48
	qC = *(*int32)(unsafe.Add(a, uint32(eC)))
	hO = qC - 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = hO
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	qD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if qD == 0 {
		goto fF
	}
fG:
	hP = hN
	goto dj
fF:
	*(*int32)(unsafe.Add(a, uint32(cY+44))) = 0
	goto fG
dk:
	hQ = eD
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	c0 = c + 16
	goto dn
do:
	m.StepsLeft = b - 1
	qH = Fn2960(m, 2, c0)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		g = aD
		h = c0
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = aK
		q = aL
		r = aM
		s = 16
		goto a
	}
	Y = qH
	goto dp
dq:
	c1 = c0
	goto dr
ds:
	if c1 != 0 {
		c2 = c1
		goto m
	}
	hR = Y & 3
	if hR != 0 {
		c2 = hR
		goto m
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	eO = qL & 8
	if eO != 0 {
		c2 = eO
		goto m
	}
	eP = eO
	goto dt
du:
	m.StepsLeft = b - 1
	Fn8322(m, Y)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		g = Y
		h = eP
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = aK
		q = aL
		r = aM
		s = 17
		goto a
	}
	goto dv
dw:
	m.G0 = c - -64
	h3 = ap
	h4 = aq
	h5 = ar
	h6 = Y
	goto u
dy:
	qQ = *(*int32)(unsafe.Add(a, _consts[83]))
	eQ = qQ
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn3887(m, eQ, 16820996, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		g = hS
		h = eQ
		i = hU
		j = hV
		k = hW
		l = hX
		n = hY
		o = hZ
		p = h0
		q = h1
		r = h2
		s = 18
		goto a
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b
	return h7
}
func Fn4562(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kf, kg, kh, ki, kj, e, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, kK, kL, g, gX, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, x, y, z, as, A, B, C, D, E, F, G, H, kM int32
	var kN, kO, kP, kQ, kR, kS, I, kT, kU, br, kV, gY, kW, gZ, kX, ey int32
	var kY, kZ, g0, k0, ch, k1, g1, g2, k2, ez, k3, g3, g4, k4, g5, g6 int32
	var bs, bt, g7, g8, eA, eB, eC, eD, eE, eF, eG, eH, g9, eI, aA, ha int32
	var k5, eJ, hb, ci, eK, ax, k6, hc, hd, eL, eM, eN, eO, he, eP, eQ int32
	var eR, J, eS, k7, k8, hf, bu, cj, k9, hg, la, ck, cl, hh, cm, hi int32
	var cn, hj, hk, bv, eT, bw, lb, hl, lc, ld, hm, eU, co, le, hn, bx int32
	var ay, ho, lf, cp, lg, lh, hp, eV, li, lj, eW, lk, hq, eX, hr, hs int32
	var ht, eY, eZ, ll, hu, cq, hv, hw, hx, hy, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, lm, cr, hz, hA, hB, e9, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, ln, lo, lp, cC, hC, hD, hE, hF, by, hG, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, lq, lr, ls, lt, aB, K, lu int32
	var lv, lw, lx, ly, bL, lz, aC, fa, lA, hH, lB, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, cD, hQ, fb, fc, fd, fe, ff, fg, fh, hR, fi, fj, fk int32
	var fl, fm, fn, fo, cE, fp, hS, fq, cF, cG, fr, fs, ft, fu, fv, fw int32
	var lC, lD, fx, hT, cH, fy, fz, lE, hU, cI, hV, cJ, cK, cL, cM, cN int32
	var cO, cP, j, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, fA, c4, c5, c6, c7, lF, hW, lG, bM, lH, lI, fB, hX, hY, lJ int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, bN, h8, h9, ia, fC, fD, ib int32
	var bO, fE, ic, bP, fF, fG, fH, id, fI, fJ, ie, c8, ig, fK, ih, ii int32
	var fL, c9, fM, fN, fO, fP, lK, fQ, lL, ij, lM, ik, il, da, fR, fS int32
	var fT, lN, im, in, h, bQ, fU, aD, bR, aE, aF, aG, aH, aI, lO, db int32
	var lP, lQ, dc, io, bS, dd, lR, ip, lS, lT, lU, lV, k, L, lW, de int32
	var l, N, w, aJ, O, lX, lY, aK, iq, ir, df, lZ, is, it, l1, iu int32
	var l2, bT, iv, iw, dg, fV, ix, iy, fW, l3, iz, iA, fX, iB, iC, l4 int32
	var aL, iD, iE, iF, fY, l5, aM, iG, bU, iH, l6, fZ, iI, l7, bV, iJ int32
	var dh, l8, iK, iL, di, l9, iM, iN, ma, iO, mb, iP, mc, md, iQ, me int32
	var mf, iR, mg, iS, mh, iT, mi, f0, mj, f1, iU, iV, f2, f3, mk, ml int32
	var iW, mm, iX, bW, bX, bY, bZ, b0, mn, iY, mo, aN, aO, at, au, av int32
	var n, mp, mq, mr, dj, f4, iZ, ms, mt, mu, aP, mv, i0, dk, f5, dl int32
	var f6, mw, i1, i2, i3, i4, i5, i6, i7, i8, i9, o, p, q, r, s int32
	var t, u, v, mx, ja, jb, jc, f7, jd, je, jf, jg, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, my, jh, dm, ji, jj, jk, jl, dn, gi, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var aQ, dF, dG, dH, dI, dJ, dK, dL, dM, dN, mz, dO, jm, jn, jo, b1 int32
	var jp, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var gj, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, mA, ef, jq, gk int32
	var gl, mB, mC, c, b2, b3, b4, b5, b6, b7, b8, b9, aR, ca, aS, aT int32
	var cb, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var mD, mE, mF, gm, mG, jr, js, jt, gn, mH, az, gp, gq, gr, cc, gs int32
	var ju, jv, gt, jw, jx, jy, mI, jz, jA, jB, jC, cd, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, jD, jE, gu, mT, mU, mV, mW, mX, jF, mY int32
	var gv, eg, mZ, aw, a9, ba, gw, eh, bb, m0, m1, gx, m2, jG, ei, jH int32
	var m3, m4, jI, gy, bc, gz, m5, ej, m6, jJ, jK, gA, jL, jM, gB, jN int32
	var gC, jO, gD, jP, jQ, jR, jS, m7, m8, ek, el, m9, jT, em, en, eo int32
	var ep, eq, er, es, na, nb, gE, nc, jU, jV, jW, nd, ne, gF, nf, jX int32
	var ce, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, ng, nh, ni, nj, nk int32
	var jY, jZ, nl, et, nm, nn, no, np, nq, eu, nr, ns, nt, nu, cf, j0 int32
	var j1, j2, nv, nw, nx, ny, nz, nA, nB, j3, nC, nD, cg, gQ, nE, nF int32
	var j4, nG, i, gR, gS, nH, ev, gT, nI, j5, nJ, nK, gU, gV, nL, j6 int32
	var j7, nM, nN, nO, nP, nQ, nR, nS, nT, nU, ew, nV, nW, nX, nY, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, nZ, n0, n1, n2 int32
	var n3, n4, f, n5, n6, n7 int32
	var n8, n9, oa, ob, oc, j8 int64
	var od, oe, ex, j9, of, ka, kb, gW, kc, kd, ke, og float64
	d = 0
	kf = m.G1
	if kf == 2 {
		goto r
	}
	g = l0
	gX = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
	bi = d
	bj = d
	bk = d
	bl = d
	bm = d
	bn = d
	bo = d
	bp = d
	bq = d
	x = d
	y = d
	z = d
	as = d
	A = d
	B = d
	C = d
	D = d
	E = d
	F = d
	G = d
	H = d
s:
	kM = m.G1
	if kM == 2 {
		goto t
	}
	I = d
u:
	kT = m.G1
	if kT == 0 {
		goto v
	}
	br = gX
w:
	kV = m.G1
	if br != 0 {
		goto x
	}
	gY = 1
y:
	if gY != 0 {
		goto z
	}
	hF = br
	by = bd
	hG = be
	bz = bf
	bA = bg
	bB = bh
	bC = bi
	bD = bj
	bE = bk
	bF = bl
	bG = bm
	bH = bn
	bI = bo
	bJ = bp
	bK = bq
A:
	lq = m.G1
	if lq == 0 {
		goto B
	}
	aB = hF
	K = hG
C:
	lu = m.G1
	if lu == 0 {
		goto D
	}
	hI = aB
	hJ = K
	hK = x
	hL = y
	hM = as
	hN = A
	hO = B
	hP = C
E:
	cD = g
	hQ = hI
	fb = by
	fc = hJ
	fd = bz
	fe = bA
	ff = bB
	fg = bC
	fh = bD
	hR = bE
	fi = bF
	fj = bG
	fk = bH
	fl = bI
	fm = I
	fn = bJ
	fo = bK
	cE = hK
	fp = hL
	hS = z
	fq = hM
	cF = hN
	cG = hO
	fr = hP
	fs = D
	ft = E
	fu = F
	fv = G
	fw = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = m.G1
	if lC == 0 {
		goto G
	}
	cH = hQ
	fy = hR
	fz = hS
H:
	lE = m.G1
	if cH != 0 {
		goto I
	}
	hU = 1
J:
	if hU != 0 {
		goto K
	}
	b1 = cD
	jp = cH
	dP = fb
	dQ = fc
	dR = fd
	dS = fe
	dT = ff
	dU = fg
	dV = fh
	dW = fy
	dX = fi
	dY = fj
	dZ = fk
	d0 = fl
	d1 = fm
	d2 = fn
	d3 = fo
	gj = cE
	d4 = fp
	d5 = fz
	d6 = fq
	d7 = cF
	d8 = cG
	d9 = fr
	ea = fs
	eb = ft
	ec = fu
	ed = fv
	ee = fw
L:
	mA = m.G1
	if mA == 0 {
		goto M
	}
	gk = jp
	gl = gj
N:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d1 == 5) != 0 {
		goto O
	}
P:
	c = b1
	b2 = gk
	b3 = dP
	b4 = dQ
	b5 = dR
	b6 = dS
	b7 = dT
	b8 = dU
	b9 = dV
	aR = dW
	ca = dX
	aS = dY
	aT = dZ
	cb = d0
	aU = d1
	aV = d2
	aW = d3
	aX = gl
	aY = d4
	aZ = d5
	a0 = d6
	a1 = d7
	a2 = d8
	a3 = d9
	a4 = ea
	a5 = eb
	a6 = ec
	a7 = ed
	a8 = ee
f:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(aU == 6) != 0 {
		goto Q
	}
R:
	mF = m.G1
	if mF == 0 {
		goto S
	}
	ce = c
	gG = b2
	gH = b3
	gI = b4
	gJ = b5
	gK = b6
	gL = b7
	gM = b8
	gN = b9
	gO = ca
	gP = cb
T:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(aU == 7) != 0 {
		goto U
	}
V:
	ni = m.G1
	nj = m.G1
	if nj != 0 {
		goto W
	}
	nk = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	jY = base.B2i32(nk&2 == 0)
X:
	if jY != 0 {
		goto Y
	}
	jZ = 1
Z:
	if jZ != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
r:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 112
	kj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(e)))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	km = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(e)+36))
	kt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ku = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	kx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ky = *(*int32)(unsafe.Add(a, uint32(e)+60))
	kz = *(*int32)(unsafe.Add(a, uint32(e)+64))
	kA = *(*int32)(unsafe.Add(a, uint32(e)+68))
	kB = *(*int32)(unsafe.Add(a, uint32(e)+72))
	kC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	kE = *(*int32)(unsafe.Add(a, uint32(e)+84))
	kF = *(*int32)(unsafe.Add(a, uint32(e)+88))
	kG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+96))
	kI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	kL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = kk
	gX = kL
	bd = kl
	be = km
	bf = kn
	bg = ko
	bh = kp
	bi = kq
	bj = kr
	bk = ks
	bl = kt
	bm = ku
	bn = kv
	bo = kw
	bp = kx
	bq = ky
	x = kz
	y = kA
	z = kB
	as = kC
	A = kD
	B = kE
	C = kF
	D = kG
	E = kH
	F = kI
	G = kJ
	H = kK
	goto s
a:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = ar
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = aq
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 112
	m.StepsLeft = b
	return
t:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	I = kS
	goto u
v:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(g+1400))))
	br = base.B2i32(kU != 1)
	goto w
x:
	gY = kV
	goto y
z:
	kW = m.G1
	gZ = 0
	if base.B2i32(kW == gZ)|base.B2i32(I == gZ) != 0 {
		goto ac
	}
ad:
	ey = br
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(I == 1) != 0 {
		goto af
	}
	ch = ey
ag:
	k1 = m.G1
	if k1 == 0 {
		goto ah
	}
	g2 = ch
ai:
	k2 = m.G1
	if k2 == 0 {
		goto aj
	}
	g5 = g2
	g6 = be
	bs = bf
	bt = bo
	g7 = bp
ak:
	g8 = g5
	eA = bd
	eB = g6
	eC = bg
	eD = bh
	eE = bi
	eF = bj
	eG = bk
	eH = bl
	g9 = bm
	eI = bn
	aA = g7
	ha = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = m.G1
	if k5 == 0 {
		goto am
	}
	ci = g8
	eK = g9
	ax = ha
an:
	k6 = m.G1
	if ci != 0 {
		goto ao
	}
	hc = 1
ap:
	if hc != 0 {
		goto aq
	}
	e9 = ci
	cs = eA
	ct = eB
	cu = eC
	cv = eD
	cw = eE
	cx = eF
	cy = eG
	cz = eH
	cA = eK
	cB = eI
ar:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(I == 3) != 0 {
		goto as
	}
at:
	lp = m.G1
	if lp == 0 {
		goto au
	}
	hD = e9
	hE = aA
av:
	hF = hD
	by = cs
	hG = ct
	bz = bs
	bA = cu
	bB = cv
	bC = cw
	bD = cx
	bE = cy
	bF = cz
	bG = cA
	bH = cB
	bI = bt
	bJ = hE
	bK = ax
	goto A
ac:
	m.StepsLeft = b - 1
	Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		P = g
		Q = br
		R = bd
		S = be
		T = bf
		U = bg
		V = bh
		W = bi
		X = bj
		Y = bk
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 0
		goto a
	}
	goto ad
af:
	m.StepsLeft = b - 1
	kZ = Fn4559(m, g, 2147483647)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	k0 = m.G1
	if k0 == g0 {
		P = g
		Q = ey
		R = bd
		S = be
		T = bf
		U = bg
		V = bh
		W = bi
		X = bj
		Y = bk
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = g0
		goto a
	}
	ch = kZ
	goto ag
ah:
	g1 = base.B2i32(ch == 0)
	if ch == 0 {
		ey = g1
		goto ae
	}
	g2 = g1
	goto ai
aj:
	ez = g + 1400
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	g3 = 0
	g4 = base.B2i32(k3 == g3)
	if g4 == g3 {
		goto aw
	}
ax:
	g5 = g4
	g6 = ez
	bs = g + 776
	bt = g + 780
	g7 = 0
	goto ak
aw:
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(k4)
	goto ax
am:
	eJ = aA*88 + g + 80
	hb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ci = base.B2i32(hb == eJ)
	eK = hb
	ax = eJ
	goto an
ao:
	hc = k6
	goto ap
aq:
	hd = ci
	eL = eA
	eM = eB
	eN = eC
	eO = eD
	he = eE
	eP = eF
	eQ = eG
	eR = eH
	J = eK
	eS = eI
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = m.G1
	if k7 == 0 {
		goto az
	}
	bu = hd
	cj = he
aA:
	k9 = m.G1
	if k9 == 0 {
		goto aB
	}
	ck = eN
	cl = eO
	hh = cj
	cm = eP
	hi = eR
	cn = eS
aC:
	hj = eL
	hk = eM
	bv = hh
	eT = eQ
	bw = hi
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = m.G1
	if lb == 0 {
		goto aE
	}
	eU = hj
	co = hk
aF:
	le = m.G1
	if le == 0 {
		goto aG
	}
	hn = co
aH:
	bx = eU
	ay = hn
	ho = eT
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if lf != 0 {
		goto aJ
	}
	cp = base.B2i32(bx&1 == 0)
aK:
	lg = m.G1
	if lg == 0 {
		goto aL
	}
	eV = cp
aM:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(I == 2) != 0 {
		goto aN
	}
aO:
	eW = eV
aP:
	lk = m.G1
	if lk == 0 {
		goto aQ
	}
	hr = bx
	hs = ay
aR:
	ht = hr
	eY = hs
	eZ = eW
aS:
	ll = m.G1
	if ll == 0 {
		goto aT
	}
	hw = ht
	hx = bv
	hy = bw
aU:
	e0 = hw
	e1 = eY
	e2 = ck
	e3 = cl
	e4 = hx
	e5 = cm
	e6 = eZ
	e7 = hy
	e8 = cn
aV:
	lm = m.G1
	if lm == 0 {
		goto aW
	}
	hA = bu
	hB = J
aX:
	e9 = hA
	cs = e0
	ct = e1
	cu = e2
	cv = e3
	cw = e4
	cx = e5
	cy = e6
	cz = e7
	cA = hB
	cB = e8
	goto ar
az:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(J-34))))
	hf = int32(uint32(k8+31) >> 5)
	bu = hf
	cj = base.B2i32(hf == 0)
	goto aA
aB:
	if cj != 0 {
		e0 = eL
		e1 = eM
		e2 = eN
		e3 = eO
		e4 = cj
		e5 = eP
		e6 = eQ
		e7 = eR
		e8 = eS
		goto aV
	}
	hg = int32(*(*int16)(unsafe.Add(a, uint32(J-36))))
	la = *(*int32)(unsafe.Add(a, uint32(J-48)))
	ck = J + 8
	cl = hg
	hh = la
	cm = J + 264
	hi = 0
	cn = hg << 5
	goto aC
aE:
	hl = bw << 2
	lc = *(*int32)(unsafe.Add(a, uint32(hl+ck)))
	ld = *(*int32)(unsafe.Add(a, uint32(hl+cm)))
	hm = lc & ld
	eU = hm
	co = base.B2i32(hm == 0)
	goto aF
aG:
	if co != 0 {
		ht = eU
		eY = co
		eZ = eT
		goto aS
	}
	hn = bv
	goto aH
aJ:
	cp = ho
	goto aK
aL:
	if cp != 0 {
		eW = cp
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ay
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	hp = int32(uint32(lh)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(hp)
	eV = hp
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4486(m, ay)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		P = g
		Q = bu
		R = bx
		S = ay
		T = bs
		U = ck
		V = cl
		W = bv
		X = cm
		Y = eV
		Z = bw
		aa = J
		ab = cn
		ac = bt
		ad = aA
		ae = ax
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 2
		goto a
	}
	goto aO
aQ:
	hq = ay + cl
	eX = int32(uint32(bx) >> 1)
	if eX != 0 {
		bx = eX
		ay = hq
		ho = eW
		goto aI
	}
	hr = eX
	hs = hq
	goto aR
aT:
	hu = bv + cn
	cq = bw + 1
	hv = base.B2i32(cq != bu)
	if cq != bu {
		hj = hv
		hk = eY
		bv = hu
		eT = eZ
		bw = cq
		goto aD
	}
	hw = hv
	hx = hu
	hy = cq
	goto aU
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	hz = base.B2i32(ax != cr)
	if ax != cr {
		hd = hz
		eL = e0
		eM = e1
		eN = e2
		eO = e3
		he = e4
		eP = e5
		eQ = e6
		eR = e7
		J = cr
		eS = e8
		goto ay
	}
	hA = hz
	hB = cr
	goto aX
as:
	m.StepsLeft = b - 1
	Fn4561(m, g)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		P = g
		Q = e9
		R = cs
		S = ct
		T = bs
		U = cu
		V = cv
		W = cw
		X = cx
		Y = cy
		Z = cz
		aa = cA
		ab = cB
		ac = bt
		ad = aA
		ae = ax
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 3
		goto a
	}
	goto at
au:
	cC = aA + 1
	hC = base.B2i32(cC != 5)
	if cC != 5 {
		g8 = hC
		eA = cs
		eB = ct
		eC = cu
		eD = cv
		eE = cw
		eF = cx
		eG = cy
		eH = cz
		g9 = cA
		eI = cB
		aA = cC
		ha = ax
		goto al
	}
	hD = hC
	hE = cC
	goto av
B:
	lr = 0
	*(*uint8)(unsafe.Add(a, uint32(g+520))) = uint8(lr)
	ls = *(*int32)(unsafe.Add(a, _consts[32]))
	lt = *(*int32)(unsafe.Add(a, _consts[31]))
	aB = lt
	K = ls
	goto C
D:
	if aB == 0 {
		goto aY
	}
aZ:
	lw = *(*int32)(unsafe.Add(a, uint32(K+584)))
	if lw != 0 {
		aC = K
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, _consts[85]))
	if lx != 0 {
		aC = K
		goto d
	}
	ly = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ly&1 != 0 {
		aC = K
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K+32)))
	if bL == 0 {
		c = g
		b2 = aB
		b3 = by
		b4 = bL
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aR = bE
		ca = bF
		aS = bG
		aT = bH
		cb = bI
		aU = I
		aV = bJ
		aW = bK
		aX = x
		aY = y
		aZ = z
		a0 = as
		a1 = A
		a2 = B
		a3 = C
		a4 = D
		a5 = E
		a6 = F
		a7 = G
		a8 = H
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bL+332)))
	if lz == 0 {
		c = g
		b2 = aB
		b3 = by
		b4 = bL
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aR = bE
		ca = bF
		aS = bG
		aT = bH
		cb = bI
		aU = I
		aV = bJ
		aW = bK
		aX = x
		aY = y
		aZ = z
		a0 = as
		a1 = A
		a2 = B
		a3 = C
		a4 = D
		a5 = E
		a6 = F
		a7 = G
		a8 = H
		goto f
	}
	aC = bL
d:
	fa = g + 16
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if lA&128 != 0 {
		c = g
		b2 = aB
		b3 = by
		b4 = aC
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aR = bE
		ca = bF
		aS = bG
		aT = bH
		cb = bI
		aU = I
		aV = bJ
		aW = bK
		aX = x
		aY = y
		aZ = z
		a0 = fa
		a1 = A
		a2 = B
		a3 = C
		a4 = D
		a5 = E
		a6 = F
		a7 = G
		a8 = H
		goto f
	}
	hH = g + 520
	lB = 1
	*(*uint8)(unsafe.Add(a, uint32(hH))) = uint8(lB)
	hI = hH
	hJ = aC
	hK = 0
	hL = g + 12
	hM = fa
	hN = g + 776
	hO = g + 780
	hP = g + 17
	goto E
aY:
	lv = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if lv != 1 {
		aC = K
		goto d
	}
	goto aZ
G:
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(lD)
	*(*int32)(unsafe.Add(a, uint32(cG))) = 10
	fx = cE*88 + cD + 80
	hT = *(*int32)(unsafe.Add(a, uint32(fx)))
	cH = base.B2i32(hT == fx)
	fy = hT
	fz = fx
	goto H
I:
	hU = lE
	goto J
K:
	cI = cD
	hV = cH
	cJ = fb
	cK = fc
	cL = fd
	cM = fe
	cN = ff
	cO = fg
	cP = fh
	j = fy
	cQ = fi
	cR = fj
	cS = fk
	cT = fl
	cU = fm
	cV = fn
	cW = fo
	cX = cE
	cY = fp
	cZ = fz
	c0 = fq
	c1 = cF
	c2 = cG
	c3 = fr
	fA = fs
	c4 = ft
	c5 = fu
	c6 = fv
	c7 = fw
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = m.G1
	if lF == 0 {
		goto a1
	}
	bM = hV
a2:
	lH = m.G1
	if lH == 0 {
		goto a3
	}
	hZ = bM
	h0 = cO
	h1 = cQ
	h2 = cT
	h3 = fA
	h4 = c4
	h5 = c5
	h6 = c6
	h7 = c7
a4:
	bN = cI
	h8 = hZ
	h9 = cJ
	ia = cK
	fC = cL
	fD = cM
	ib = cN
	bO = h0
	fE = cP
	ic = j
	bP = h1
	fF = cR
	fG = cS
	fH = h2
	id = cU
	fI = cV
	fJ = cW
	ie = cX
	c8 = cY
	ig = cZ
	fK = c0
	ih = c1
	ii = c2
	fL = c3
	c9 = h3
	fM = h4
	fN = h5
	fO = h6
	fP = h7
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = m.G1
	if lK == 0 {
		goto a6
	}
	da = h8
	fR = h9
	fS = ia
	fT = ib
a7:
	lN = m.G1
	if lN == 0 {
		goto a8
	}
	im = fR
a9:
	in = da
	h = im
	bQ = fS
	fU = fC
	aD = fD
	bR = fT
	aE = fE
	aF = fF
	aG = fG
	aH = fI
	aI = fJ
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = m.G1
	if lO != 0 {
		goto bb
	}
	db = base.B2i32(bQ&1 == 0)
bc:
	lP = m.G1
	if lP == 0 {
		goto bd
	}
	bS = db
	dd = fU
be:
	lR = m.G1
	if bS != 0 {
		goto bf
	}
	ip = 1
bg:
	if ip != 0 {
		goto bh
	}
bi:
	lV = m.G1
	if lV == 0 {
		goto bj
	}
	i2 = bS
	i3 = dd
	i4 = aD
	i5 = aE
	i6 = aF
	i7 = aG
	i8 = aH
	i9 = aI
bk:
	o = i2
	p = i3
	q = i4
	r = i5
	s = i6
	t = i7
	u = i8
	v = i9
b:
	mx = m.G1
	if mx == 0 {
		goto bl
	}
	jd = h
	je = bQ
	jf = bR
bm:
	jg = o
	f8 = jd
	f9 = je
	ga = p
	gb = q
	gc = jf
	gd = r
	ge = s
	gf = t
	gg = u
	gh = v
bn:
	my = m.G1
	if my == 0 {
		goto bo
	}
	jj = jg
	jk = bO
	jl = bP
bp:
	dn = bN
	gi = jj
	do = f8
	dp = f9
	dq = ga
	dr = gb
	ds = gc
	dt = jk
	du = gd
	dv = ic
	dw = jl
	dx = ge
	dy = gf
	dz = fH
	dA = id
	dB = gg
	dC = gh
	dD = ie
	dE = c8
	aQ = ig
	dF = fK
	dG = ih
	dH = ii
	dI = fL
	dJ = c9
	dK = fM
	dL = fN
	dM = fO
	dN = fP
h:
	mz = m.G1
	if mz == 0 {
		goto bq
	}
	jn = gi
	jo = dv
br:
	b1 = dn
	jp = jn
	dP = do
	dQ = dp
	dR = dq
	dS = dr
	dT = ds
	dU = dt
	dV = du
	dW = jo
	dX = dw
	dY = dx
	dZ = dy
	d0 = dz
	d1 = dA
	d2 = dB
	d3 = dC
	gj = dD
	d4 = dE
	d5 = aQ
	d6 = dF
	d7 = dG
	d8 = dH
	d9 = dI
	ea = dJ
	eb = dK
	ec = dL
	ed = dM
	ee = dN
	goto L
a1:
	hW = 24
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(j-hW))))
	bM = base.B2i32(lG&hW == 0)
	goto a2
a3:
	if bM != 0 {
		dn = cI
		gi = bM
		do = cJ
		dp = cK
		dq = cL
		dr = cM
		ds = cN
		dt = cO
		du = cP
		dv = j
		dw = cQ
		dx = cR
		dy = cS
		dz = cT
		dA = cU
		dB = cV
		dC = cW
		dD = cX
		dE = cY
		aQ = cZ
		dF = c0
		dG = c1
		dH = c2
		dI = c3
		dJ = fA
		dK = c4
		dL = c5
		dM = c6
		dN = c7
		goto h
	}
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(j-34))))
	fB = int32(uint32(lI+31) >> 5)
	if fB == 0 {
		dn = cI
		gi = bM
		do = cJ
		dp = cK
		dq = cL
		dr = cM
		ds = cN
		dt = cO
		du = cP
		dv = j
		dw = cQ
		dx = cR
		dy = cS
		dz = cT
		dA = cU
		dB = cV
		dC = cW
		dD = cX
		dE = cY
		aQ = cZ
		dF = c0
		dG = c1
		dH = c2
		dI = c3
		dJ = fB
		dK = c4
		dL = c5
		dM = c6
		dN = c7
		goto h
	}
	hX = int32(*(*int16)(unsafe.Add(a, uint32(j-36))))
	hY = j - 48
	lJ = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = hY
	h0 = lJ
	h1 = 0
	h2 = hX
	h3 = fB
	h4 = j + 264
	h5 = j + 1288
	h6 = j + 1544
	h7 = hX << 5
	goto a4
a6:
	fQ = bP << 2
	lL = *(*int32)(unsafe.Add(a, uint32(fN+fQ)))
	ij = *(*int32)(unsafe.Add(a, uint32(fQ+fO)))
	lM = *(*int32)(unsafe.Add(a, uint32(fQ+fM)))
	ik = lM ^ -1
	il = (lL | ij) & ik
	da = base.B2i32(il == 0)
	fR = ik
	fS = il
	fT = ij
	goto a7
a8:
	if da != 0 {
		jg = da
		f8 = fR
		f9 = fS
		ga = fC
		gb = fD
		gc = fT
		gd = fE
		ge = fF
		gf = fG
		gg = fI
		gh = fJ
		goto bn
	}
	im = bO
	goto a9
bb:
	db = in
	goto bc
bd:
	if db != 0 {
		o = db
		p = fU
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(h)))
	dc = lQ & 31
	if uint32(dc) <= 30 {
		goto bs
	}
bt:
	bS = base.B2i32(bR&1 == 0)
	dd = dc
	goto be
bs:
	io = int32(1) << (uint(dc) % 32) & 1610612737
	if io != 0 {
		o = io
		p = dc
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		goto b
	}
	goto bt
bf:
	ip = lR
	goto bg
bh:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(id == 4) != 0 {
		goto bu
	}
bv:
	lU = m.G1
	if lU == 0 {
		o = bS
		p = dd
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		goto b
	}
	goto bi
bu:
	m.StepsLeft = b - 1
	Fn4405(m, bN, h)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		P = bN
		Q = bS
		R = h
		S = bQ
		T = dd
		U = aD
		V = bR
		W = bO
		X = aE
		Y = ic
		Z = bP
		aa = aF
		ab = aG
		ac = fH
		ad = aH
		ae = aI
		af = ie
		ag = c8
		ah = ig
		ai = fK
		aj = ih
		ak = ii
		al = fL
		am = c9
		an = fM
		ao = fN
		ap = fO
		aq = fP
		ar = 4
		goto a
	}
	goto bv
bj:
	k = h & -65536
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	n8 = *(*int64)(unsafe.Add(a, uint32(L+8)))
	lW = *(*int32)(unsafe.Add(a, uint32(L+4)))
	de = base.I32_wrap_i64(int64(uint64(n8*base.I64_extend_i32_u(h-lW)) >> 48))
	l = int32(1) << (uint(de) % 32)
	N = int32(uint32(de) >> 5)
	w = L + N<<2
	aJ = w + 316
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if l&O != 0 {
		o = de
		p = L
		q = l
		r = w
		s = O
		t = aJ
		u = k
		v = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(int64(l) | int64(O))
	lX = *(*int32)(unsafe.Add(a, uint32(w+60)))
	if lX&l == 0 {
		goto bw
	}
	mh = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iT = mh + 800
	mi = *(*int32)(unsafe.Add(a, uint32(iT)))
	f0 = mi + 1
	*(*int32)(unsafe.Add(a, uint32(iT))) = f0
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if mj != 0 {
		bW = f0
		bX = w
		bY = O
		bZ = aJ
		b0 = N
		goto c
	}
	aN = f0
	aO = w
	at = O
	au = aJ
	av = N
i:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	mp = base.B2i32(n&256 == 0)
	if n&256 == 0 {
		o = mp
		p = n
		q = aN
		r = aO
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if mq != 0 {
		goto bx
	}
	mt = base.B2i32(n&64 == 0)
	if n&64 == 0 {
		o = mt
		p = n
		q = aN
		r = aO
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = mu
by:
	oc = *(*int64)(unsafe.Add(a, uint32(aP+8)))
	mv = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	i0 = base.I32_wrap_i64(int64(uint64(oc*base.I64_extend_i32_u(h-mv)) >> 48))
	dk = int32(1) << (uint(i0) % 32)
	f5 = aP + int32(uint32(i0)>>3)&8188 + 1852
	dl = *(*int32)(unsafe.Add(a, uint32(f5)))
	if dk&dl != 0 {
		o = f5
		p = aP
		q = dk
		r = dl
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = int32(int64(dk) | int64(dl))
	f6 = aP + 24
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	i1 = mw + 1
	*(*uint16)(unsafe.Add(a, uint32(f6))) = uint16(i1)
	i2 = i1
	i3 = f6
	i4 = dk
	i5 = dl
	i6 = at
	i7 = au
	i8 = k
	i9 = av
	goto bk
c:
	mn = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iY = mn + 504
	mo = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = mo + 1
	aN = bW
	aO = bX
	at = bY
	au = bZ
	av = b0
	goto i
j:
	f3 = f2<<2 + f1 + 572
	mk = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = mk | iU
	ml = *(*int32)(unsafe.Add(a, uint32(f1+36)))
	iW = ml + 804
	mm = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = mm + 1
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	bW = iX
	bX = f3
	bY = is
	bZ = iV
	b0 = f2
	goto c
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = iu | 32
	f1 = L
	iU = l
	iV = df
	f2 = N
	goto j
bw:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if lY == 0 {
		aN = l
		aO = w
		at = O
		au = aJ
		av = N
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK&32 == 0 {
		goto bA
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if md&8 != 0 {
		bW = l
		bX = w
		bY = O
		bZ = aK
		b0 = N
		goto c
	}
	iQ = w + 572
	me = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = int32(int64(me) | int64(l))
	mf = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iR = mf + 804
	mg = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = mg + 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	bW = iS
	bX = w
	bY = O
	bZ = aK
	b0 = N
	goto c
bA:
	if base.B2i32(aK&30 != 2)&base.B2i32(aK&31 != 28) == 0 {
		goto bB
	}
	iA = h & -65536
	fX = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = fX + 2108
	oa = *(*int64)(unsafe.Add(a, uint32(fX+8)))
	iC = 4
	l4 = *(*int32)(unsafe.Add(a, uint32(fX+iC)))
	aL = base.I32_wrap_i64(int64(uint64(oa*base.I64_extend_i32_u(h-l4)) >> 48))
	iD = 2
	iE = int32(uint32(aL) >> (uint(iD) % 32))
	iF = iB + iE&16376
	fY = iB + (iE|iC)&16380
	l5 = *(*int32)(unsafe.Add(a, uint32(fY)))
	aM = 1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bU = int32(uint32(l5)>>(uint(aL)%32))<<(uint(aM)%32)&iD | int32(uint32(iG)>>(uint(aL)%32))&aM + aM
	iH = base.I32_rotl(int32(-2), aL)
	*(*int32)(unsafe.Add(a, uint32(iF))) = int32(int64(bU&aM<<(uint(aL)%32)) | int64(iG&iH))
	l6 = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = int32(int64(l6&iH) | int64(int32(uint32(bU)>>(uint(aM)%32))&aM<<(uint(aL)%32)))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if fZ&256 != 0 {
		goto bC
	}
	if bU == 3 {
		goto bD
	}
	iL = fZ & -289
bE:
	*(*int32)(unsafe.Add(a, uint32(h))) = iL
k:
	if bU == 3 {
		goto bF
	}
bG:
	bW = l
	bX = w
	bY = O
	bZ = aK
	b0 = N
	goto c
bB:
	iq = L + 2108
	ir = int32(uint32(de) >> 2)
	df = iq + ir&16376
	lZ = *(*int32)(unsafe.Add(a, uint32(df)))
	is = int32(int64(lZ) | int64(l))
	*(*int32)(unsafe.Add(a, uint32(df))) = is
	it = iq + (ir|4)&16380
	l1 = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(it))) = int32(int64(l1) | int64(l))
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	if iu&256 == 0 {
		goto bz
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = l2
	iv = df
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = bT | 32
	if bT != iw {
		goto bI
	}
	iy = iv
bJ:
	fW = *(*int32)(unsafe.Add(a, uint32(k)))
	n9 = *(*int64)(unsafe.Add(a, uint32(fW+8)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fW+4)))
	iz = base.I32_wrap_i64(int64(uint64(n9*base.I64_extend_i32_u(h-l3)) >> 48))
	f1 = fW
	iU = int32(1) << (uint(iz) % 32)
	iV = iy
	f2 = int32(uint32(iz) >> 5)
	goto j
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	fV = base.B2i32(dg == bT)
	if dg == bT {
		goto bK
	}
	ix = dg
bL:
	*(*int32)(unsafe.Add(a, uint32(h))) = ix
	if fV == 0 {
		bT = dg
		iv = fV
		goto bH
	}
	iy = fV
	goto bJ
bK:
	ix = iw
	goto bL
bC:
	if bU == 3 {
		goto bM
	}
	iI = 0
bN:
	l7 = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = l7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = bV&-33 | iI
	if iJ == bV {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	l8 = base.B2i32(bV == dh)
	if bV == dh {
		goto bP
	}
	iK = dh
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = iK
	if l8 == 0 {
		bV = dh
		goto bO
	}
	goto k
bM:
	iI = 32
	goto bN
bP:
	iK = iJ
	goto bQ
bD:
	iL = fZ | 32
	goto bE
bF:
	di = *(*int32)(unsafe.Add(a, uint32(iA)))
	ob = *(*int64)(unsafe.Add(a, uint32(di+8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(di+4)))
	iM = base.I32_wrap_i64(int64(uint64(ob*base.I64_extend_i32_u(h-l9)) >> 48))
	iN = di + int32(uint32(iM)>>3)&8188 + 572
	ma = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = 1
	*(*int32)(unsafe.Add(a, uint32(iN))) = int32(int64(ma) | int64(iO<<(uint(iM)%32)))
	mb = *(*int32)(unsafe.Add(a, uint32(di+36)))
	iP = mb + 804
	mc = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = mc + iO
	goto bG
bx:
	mr = base.B2i32(n&64 == 0)
	if n&64 == 0 {
		o = mr
		p = n
		q = aN
		r = aO
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	dj = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(k)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f4+36)))
	ms = base.B2i32(base.B2i32(n&128 == dj)&base.B2i32(iZ != bN) == dj)
	if base.B2i32(n&128 == dj)&base.B2i32(iZ != bN) == dj {
		aP = f4
		goto by
	}
	o = ms
	p = f4
	q = aN
	r = aO
	s = at
	t = au
	u = k
	v = av
	goto b
bl:
	ja = 1
	jb = int32(uint32(bR) >> (uint(ja) % 32))
	jc = h + fH
	f7 = int32(uint32(bQ) >> (uint(ja) % 32))
	if f7 != 0 {
		in = o
		h = jc
		bQ = f7
		fU = p
		aD = q
		bR = jb
		aE = r
		aF = s
		aG = t
		aH = u
		aI = v
		goto ba
	}
	jd = jc
	je = f7
	jf = jb
	goto bm
bo:
	jh = bO + fP
	dm = bP + 1
	ji = base.B2i32(c9 != dm)
	if c9 != dm {
		h8 = ji
		h9 = f8
		ia = f9
		fC = ga
		fD = gb
		ib = gc
		bO = jh
		fE = gd
		bP = dm
		fF = ge
		fG = gf
		fI = gg
		fJ = gh
		goto a5
	}
	jj = ji
	jk = jh
	jl = dm
	goto bp
bq:
	dO = *(*int32)(unsafe.Add(a, uint32(dv)))
	jm = base.B2i32(aQ != dO)
	if aQ != dO {
		cI = dn
		hV = jm
		cJ = do
		cK = dp
		cL = dq
		cM = dr
		cN = ds
		cO = dt
		cP = du
		j = dO
		cQ = dw
		cR = dx
		cS = dy
		cT = dz
		cU = dA
		cV = dB
		cW = dC
		cX = dD
		cY = dE
		cZ = aQ
		c0 = dF
		c1 = dG
		c2 = dH
		c3 = dI
		fA = dJ
		c4 = dK
		c5 = dL
		c6 = dM
		c7 = dN
		goto a0
	}
	jn = jm
	jo = dO
	goto br
M:
	ef = gj + 1
	jq = base.B2i32(ef != 5)
	if ef != 5 {
		cD = b1
		hQ = jq
		fb = dP
		fc = dQ
		fd = dR
		fe = dS
		ff = dT
		fg = dU
		fh = dV
		hR = dW
		fi = dX
		fj = dY
		fk = dZ
		fl = d0
		fm = d1
		fn = d2
		fo = d3
		cE = ef
		fp = d4
		hS = d5
		fq = d6
		cF = d7
		cG = d8
		fr = d9
		fs = ea
		ft = eb
		fu = ec
		fv = ed
		fw = ee
		goto F
	}
	gk = jq
	gl = ef
	goto N
O:
	m.StepsLeft = b - 1
	Fn4561(m, b1)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		P = b1
		Q = gk
		R = dP
		S = dQ
		T = dR
		U = dS
		V = dT
		W = dU
		X = dV
		Y = dW
		Z = dX
		aa = dY
		ab = dZ
		ac = d0
		ad = d2
		ae = d3
		af = gl
		ag = d4
		ah = d5
		ai = d6
		aj = d7
		ak = d8
		al = d9
		am = ea
		an = eb
		ao = ec
		ap = ed
		aq = ee
		ar = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4572(m, c)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		P = c
		Q = b2
		R = b3
		S = b4
		T = b5
		U = b6
		V = b7
		W = b8
		X = b9
		Y = aR
		Z = ca
		aa = aS
		ab = aT
		ac = cb
		ad = aV
		ae = aW
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = a1
		ak = a2
		al = a3
		am = a4
		an = a5
		ao = a6
		ap = a7
		aq = a8
		ar = 6
		goto a
	}
	goto R
S:
	gm = *(*int32)(unsafe.Add(a, _consts[88]))
	if c == gm {
		goto bR
	}
	gn = 1
bS:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	az = *(*int32)(unsafe.Add(a, uint32(c+504)))
	gp = *(*int32)(unsafe.Add(a, uint32(c+460)))
	gq = *(*int32)(unsafe.Add(a, uint32(c+372)))
	gr = *(*int32)(unsafe.Add(a, uint32(c+284)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+196)))
	gs = *(*int32)(unsafe.Add(a, uint32(c+108)))
	ju = *(*int32)(unsafe.Add(a, _consts[89]))
	od = *(*float64)(unsafe.Add(a, _consts[90]))
	jv = 0
	gt = gp + (gq + (gr + (cc + gs)))
	jw = gt - az
	jx = *(*int32)(unsafe.Add(a, _consts[88]))
	if jx == c {
		goto bT
	}
	jB = 1
bU:
	if c == jx {
		goto bV
	}
	jC = 18695244
bW:
	cd = *(*int32)(unsafe.Add(a, uint32(jC)))
	mJ = int32(*(*int16)(unsafe.Add(a, uint32(c+376))))
	mK = base.I32_div_u_s(cd, mJ)
	mL = int32(*(*int16)(unsafe.Add(a, uint32(c+112))))
	mM = base.I32_div_u_s(cd, mL)
	mN = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	mO = base.I32_div_u_s(cd, mN)
	mP = int32(*(*int16)(unsafe.Add(a, uint32(c+200))))
	mQ = base.I32_div_u_s(cd, mP)
	mR = int32(*(*int16)(unsafe.Add(a, uint32(c+288))))
	mS = base.I32_div_u_s(cd, mR)
	jD = jB * (mK + (mM + mO + mQ + mS))
	oe = *(*float64)(unsafe.Add(a, _consts[91]))
	jE = base.I32_trunc_sat_f64_u(base.F64_mul(oe, base.F64_convert_i32_u(gt)))
	if uint32(jE) < uint32(jD) {
		goto bX
	}
	gu = jE
bY:
	if uint32(jw) <= uint32(gu) {
		gv = jv
		goto l
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c+456)))
	mU = *(*int32)(unsafe.Add(a, uint32(c+368)))
	mV = *(*int32)(unsafe.Add(a, uint32(c+280)))
	mW = *(*int32)(unsafe.Add(a, uint32(c+192)))
	mX = *(*int32)(unsafe.Add(a, uint32(c+104)))
	jF = mT + (mU + (mV + (mW + mX)))
	if jF == 0 {
		gv = jv
		goto l
	}
	mY = base.I32_div_u_s(jF*(jw-gu), gt)
	gv = mY
l:
	*(*int32)(unsafe.Add(a, uint32(c+544))) = gv
	eg = mH & 2048
	mZ = *(*int32)(unsafe.Add(a, uint32(c+548)))
	if mZ != 0 {
		gB = gs
		jN = gp
		gC = gq
		jO = gn
		gD = gr
		goto m
	}
	aw = gp + (gq + (gr + (gs + cc)))
	a9 = aw - az
	ex = base.F64_convert_i32_u(aw)
	ba = base.I32_trunc_sat_f64_u(base.F64_mul(od, ex))
	gw = ju * gn
	eh = base.B2i32(uint32(ba) < uint32(gw))
	if uint32(ba) < uint32(gw) {
		goto bZ
	}
	bb = ba
b0:
	if uint32(bb) <= uint32(a9) {
		gB = eh
		jN = aw
		gC = ba
		jO = bb
		gD = a9
		goto m
	}
	if eg == 0 {
		goto n
	}
	if uint32(int32(uint32(bb*7)>>3)) <= uint32(a9) {
		em = eh
		en = aw
		eo = ba
		ep = bb
		eq = cc
		er = a9
		es = az
		goto g
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c+712)))
	m1 = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(m0-m1) < 3 {
		goto n
	}
	gx = c + 784
	m2 = *(*int32)(unsafe.Add(a, uint32(gx)))
	jG = m2 | 1
	*(*int32)(unsafe.Add(a, uint32(gx))) = jG
	em = jG
	en = gx
	eo = ba
	ep = bb
	eq = cc
	er = a9
	es = az
g:
	na = *(*int32)(unsafe.Add(a, uint32(c+792)))
	nb = *(*int32)(unsafe.Add(a, uint32(c+796)))
	if uint32(nb) < uint32(na) {
		goto b1
	}
	jV = em
	jW = en
b2:
	nd = *(*int32)(unsafe.Add(a, uint32(c+804)))
	ne = *(*int32)(unsafe.Add(a, uint32(c+808)))
	if uint32(ne) < uint32(nd) {
		goto b3
	}
	jX = jW
b4:
	ce = base.B2i32(eg == 0)
	gG = jV
	gH = jX
	gI = eg
	gJ = eo
	gK = ju
	gL = ep
	gM = eq
	gN = gm
	gO = er
	gP = es
	goto T
bR:
	mG = *(*int32)(unsafe.Add(a, _consts[32]))
	jr = *(*int32)(unsafe.Add(a, uint32(mG+24)))
	js = 8
	if uint32(jr) < uint32(js) {
		goto b5
	}
	jt = js
b6:
	gn = jt
	goto bS
b5:
	jt = jr
	goto b6
bT:
	jy = 8
	mI = *(*int32)(unsafe.Add(a, _consts[32]))
	jz = *(*int32)(unsafe.Add(a, uint32(mI+24)))
	if uint32(jy) <= uint32(jz) {
		goto b7
	}
	jA = jz
b8:
	jB = jA
	goto bU
b7:
	jA = jy
	goto b8
bV:
	jC = 18695240
	goto bW
bX:
	gu = jD
	goto bY
o:
	kd = *(*float64)(unsafe.Add(a, _consts[92]))
	m7 = *(*int32)(unsafe.Add(a, uint32(c+804)))
	ke = base.F64_convert_i32_u(m7)
	*(*int32)(unsafe.Add(a, uint32(c+808))) = base.I32_trunc_sat_f64_u(base.F64_mul(kd, ke))
	m8 = *(*int32)(unsafe.Add(a, uint32(c+792)))
	ek = base.I32_trunc_sat_f64_u(base.F64_mul(kd, base.F64_convert_i32_u(m8)))
	og = *(*float64)(unsafe.Add(a, _consts[93]))
	el = base.I32_trunc_sat_f64_u(base.F64_mul(og, ke))
	m9 = base.B2i32(uint32(el) < uint32(ek))
	if uint32(el) < uint32(ek) {
		goto b9
	}
	jT = el
ca:
	*(*int32)(unsafe.Add(a, uint32(c+796))) = jT
	em = jP
	en = ek
	eo = jQ
	ep = el
	eq = m9
	er = jR
	es = jS
	goto g
m:
	if eg != 0 {
		em = gB
		en = jN
		eo = gC
		ep = jO
		eq = cc
		er = gD
		es = az
		goto g
	}
	jP = gB
	jQ = gC
	jR = gD
	jS = az
	goto o
bZ:
	bb = gw
	goto b0
n:
	ei = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	j9 = *(*float64)(unsafe.Add(a, _consts[94]))
	if base.F64_eq(j9, float64(0)) != 0 {
		goto cb
	}
	if aw == 0 {
		goto cc
	}
	ka = base.F64_div(base.F64_convert_i32_u(az), base.F64_mul(base.F64_sub(float64(1), j9), ex))
	kb = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_gt(ka, kb) != 0 {
		goto cd
	}
	gW = ka
ce:
	jI = base.F64_lt(gW, float64(1))
	if jI != 0 {
		goto cf
	}
	kc = gW
cg:
	gy = jI
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(kc, ex))
p:
	gz = *(*int32)(unsafe.Add(a, _consts[96]))
	if gz != 0 {
		goto ch
	}
	jK = gy
	gA = bc
	jL = gz
ci:
	if aw == gA {
		goto cj
	}
	jM = gA - aw
ck:
	*(*int32)(unsafe.Add(a, uint32(c+548))) = ei * jM
	jP = jK
	jQ = ei
	jR = a9
	jS = jL
	goto o
cb:
	of = *(*float64)(unsafe.Add(a, _consts[95]))
	gy = eh
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(of, ex))
	goto p
cc:
	if c == gm {
		goto cl
	}
	jH = 18695244
cm:
	m3 = *(*int32)(unsafe.Add(a, uint32(jH)))
	m4 = base.I32_div_u_s(m3, ei)
	gy = eh
	bc = m4
	goto p
cl:
	jH = 18695240
	goto cm
cd:
	gW = kb
	goto ce
cf:
	kc = float64(1.1)
	goto cg
ch:
	m5 = base.I32_div_u_s(gz, ei)
	ej = aw + m5
	m6 = base.B2i32(uint32(bc) < uint32(ej))
	if uint32(bc) < uint32(ej) {
		goto cn
	}
	jJ = ej
co:
	jK = m6
	gA = jJ
	jL = ej
	goto ci
cn:
	jJ = bc
	goto co
cj:
	jM = 1
	goto ck
b9:
	jT = ek
	goto ca
b1:
	gE = c + 784
	nc = *(*int32)(unsafe.Add(a, uint32(gE)))
	jU = nc | 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = jU
	jV = jU
	jW = gE
	goto b2
b3:
	gF = c + 784
	nf = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = nf | 2
	jX = gF
	goto b4
U:
	m.StepsLeft = b - 1
	Fn6580(m, ce)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		P = ce
		Q = gG
		R = gH
		S = gI
		T = gJ
		U = gK
		V = gL
		W = gM
		X = gN
		Y = aR
		Z = gO
		aa = aS
		ab = aT
		ac = gP
		ad = aV
		ae = aW
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = a1
		ak = a2
		al = a3
		am = a4
		an = a5
		ao = a6
		ap = a7
		aq = a8
		ar = 7
		goto a
	}
	goto V
W:
	jY = ce
	goto X
Y:
	jZ = ni
	goto Z
aa:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(aU == 8) != 0 {
		goto cp
	}
cq:
	goto ab
cp:
	et = 0
	nm = m.G1
	if nm == 2 {
		goto cr
	}
	cf = 33554432
	j0 = et
	j1 = et
	j2 = et
cs:
	nv = m.G1
	if nv == 2 {
		goto ct
	}
	j3 = et
cu:
	nC = m.G1
	if nC == 0 {
		goto cv
	}
	i = j0
	gR = j1
	gS = j2
cw:
	nH = m.G1
	if nH == 0 {
		goto cx
	}
	gU = cf
	gV = gS
cy:
	nL = m.G1
	j6 = 0
	if base.B2i32(nL == j6)|base.B2i32(j3 == j6) != 0 {
		goto cz
	}
e:
	nN = m.G1
	if nN == 0 {
		goto cA
	}
q:
	nY = m.G1
	if nY == 1 {
		P = ce
		Q = gG
		R = gH
		S = gI
		T = gJ
		U = gK
		V = gL
		W = gM
		X = gN
		Y = aR
		Z = gO
		aa = aS
		ab = aT
		ac = gP
		ad = aV
		ae = aW
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = a1
		ak = a2
		al = a3
		am = a4
		an = a5
		ao = a6
		ap = a7
		aq = a8
		ar = 8
		goto a
	}
	goto cq
cr:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 16
	nq = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(eu)))
	ns = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	cf = nr
	j0 = ns
	j1 = nu
	j2 = nt
	goto cs
cB:
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = j7
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 4
	nU = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = gU
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = gR
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 16
	goto q
ct:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	j3 = nB
	goto cu
cv:
	nD = m.G0
	cg = nD - 48
	m.G0 = cg
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = gQ
	nE = *(*int32)(unsafe.Add(a, _consts[31]))
	if nE == gQ {
		goto cC
	}
	j4 = gQ
cD:
	nG = *(*int32)(unsafe.Add(a, _consts[97]))
	i = cg
	gR = j4
	gS = base.B2i32(nG&cf == 0)
	goto cw
cC:
	m.StepsLeft = b - 1
	Fn8977(m, cg+4)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	j4 = nF
	goto cD
cx:
	if gS != 0 {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ev
	gT = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	if gT == 0 {
		goto e
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ev+28)))
	j5 = *(*int32)(unsafe.Add(a, uint32(nI+16)))
	nJ = *(*int32)(unsafe.Add(a, uint32(j5+524)))
	if nJ&cf == 0 {
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(gT+12)))
	j8 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = nK
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cf
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	gU = i + 4
	gV = j5 + 520
	goto cy
cz:
	j7 = 0
	m.StepsLeft = b - 1
	Fn8990(m, gU, gV, j7)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto cB
	}
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gR
	nO = *(*int32)(unsafe.Add(a, _consts[31]))
	if nO == 0 {
		goto cE
	}
cF:
	m.G0 = i + 48
	goto q
cE:
	m.StepsLeft = b - 1
	Fn8978(m, i+4)
	a = m.M
	b = m.StepsLeft
	goto cF
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ji, jj, jk, jl, jm, E, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, w, aX, F, eO, eP, eQ, eR, eS, eT, eU, ac, P, jz int32
	var jA, jB, jC, jD, jE, jF, c, jG, jH, eV, eW, jI, eX, jJ, jK, t int32
	var av, Q, L, aw, C, N, jL, eY, eZ, jM, jN, jO, jP, ax, jQ, e0 int32
	var jR, jS, jT, jU, jV, e1, jW, jX, aY, e2, jY, cp, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, e3, j7, j8, cq, j9, e4, e5, e6, ka, kb, e7, kc int32
	var kd, ke, kf, kg, kh, e8, ki, kj, kk, e9, fa, kl, x, km, V, kn int32
	var aZ, ko, fb, kp, a0, R, kq, fc, kr, ks, kt, ku, kv, fd, kw, kx int32
	var a1, fe, ky, kz, kA, kB, kC, kD, kE, ff, kF, kG, cr, kH, fg, kI int32
	var kJ, fh, kK, kL, kM, kN, kO, kP, kQ, fi, kR, kS, kT, fj, kU, cs int32
	var kV, fk, a2, ct, kW, fl, fm, ay, ad, cu, fn, ae, fo, kX, kY, fp int32
	var cv, kZ, k0, k1, fq, k2, k3, a3, az, af, k4, fr, k5, k6, k7, k8 int32
	var k9, a4, la, lb, lc, ld, a5, cw, cx, fs, le, lf, lg, lh, li, lj int32
	var lk, ft, ll, lm, cy, ln, fu, lo, lp, fv, lq, lr, ls, lt, lu, lv int32
	var lw, a6, lx, ly, lz, fw, lA, a7, lB, lC, lD, fx, lE, fy, a8, a9 int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, lF, fK, fL, fM, cz int32
	var cA, cB, fN, r, s, lG, lH, fO, cC, ba, q, lI, fP, S, fQ, fR int32
	var fS, fT, lJ, bb, aA, fU, lK, fV, bc, cD, bd, be, lL, bf, cE, fW int32
	var lM, lN, fX, lO, fY, lP, bg, W, aB, X, lQ, aC, lR, cF, lS, lT int32
	var lU, lV, lW, ag, lX, lY, lZ, l3, l4, l5, aD, fZ, bh, bi, bj, cG int32
	var l6, l7, l8, l9, ma, mb, mc, cH, md, me, f0, f1, mf, f2, f3, f4 int32
	var f5, mg, cI, mh, ah, f6, mi, mj, f7, mk, ml, cJ, mm, mn, mo, cK int32
	var cL, cM, mp, mq, mr, ms, mt, mu, bk, mv, mw, mx, my, cN, cO, cP int32
	var cQ, mz, mA, mB, mC, mD, mE, mF, mG, f8, f9, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, mP, bl, mQ, mR, mS, ga, mT, mU, gb, gc, gd, ge, gf int32
	var mV, mW, mX, mY, mZ, m0, ai, m1, m2, m3, m4, m5, gg, m6, bm, m7 int32
	var cR, m8, m9, na, nb, nc, aj, nd, ne, nf, ng, nh, ni, aE, gh, bn int32
	var bo, bp, cS, nj, nk, nl, nm, nn, no, np, cT, nq, nr, gi, gj, ns int32
	var gk, gl, gm, gn, nt, cU, nu, ak, gp, nv, nw, gq, nx, ny, cV, nz int32
	var nA, nB, cW, cX, cY, nC, nD, nE, nF, nG, nH, bq, nI, nJ, nK, nL int32
	var cZ, c0, c1, c2, nM, nN, nO, nP, nQ, nR, nS, nT, gr, gs, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, br, n3, n4, n5, gt, n6, n7, gu, gv int32
	var gw, gx, gy, n8, n9, oa, ob, oc, od, al, oe, of, og, oh, c3, oi int32
	var c4, gz, gA, am, J, u, v, oj, ok, bs, ol, gB, om, c5, K, on int32
	var c6, oo, op, oq, or, os, gC, ot, ou, c7, c8, ov, ow, ox, oy, oz int32
	var oA, oB, c9, oC, gD, oD, oE, aF, oF, oG, oH, gE, oI, gF, oJ, gG int32
	var gH, oK, oL, oM, oN, oO, oP, gI, oQ, oR, oS, gJ, oT, aG, oU, oV int32
	var bt, oW, gK, oX, oY, oZ, o0, o1, bu, o2, o3, o4, o5, da, bv, bw int32
	var gL, o6, o7, o8, o9, pa, pb, pc, db, pd, pe, gM, aH, pf, gN, pg int32
	var ph, dc, pi, dd, pj, de, pk, pl, gO, pm, gP, gQ, pn, po, pp, pq int32
	var pr, ps, bx, pt, pu, pv, gR, pw, df, px, z, D, py, by, pz, pA int32
	var pB, pC, pD, dg, pE, pF, pG, gS, dh, di, pH, bz, pI, pJ, pK, pL int32
	var pM, pN, pO, dj, pP, gT, pQ, pR, dk, pS, gU, dl, dm, pT, pU, pV int32
	var pW, pX, bA, pY, pZ, gV, p0, gW, gX, p1, gY, gZ, g0, g1, p2, p3 int32
	var p4, p5, p6, p7, dn, p8, p9, qa, g2, qb, an, qc, qd, aI, qe, qf int32
	var qg, qh, qi, qj, qk, Y, ql, qm, qn, qo, qp, qq, qr, qs, g3, qt int32
	var qu, g4, do, qv, dp, g5, dq, dr, qw, g6, qx, g7, aJ, qy, qz, qA int32
	var qB, qC, g8, qD, qE, qF, qG, qH, ds, qI, bB, qJ, g9, ha, hb, hc int32
	var bC, aK, qK, qL, qM, G, qN, qO, aL, hd, qP, dt, qQ, qR, qS, qT int32
	var qU, he, qV, qW, du, hf, qX, dv, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var hg, q6, q7, dw, q8, hh, q9, ra, dx, rb, rc, rd, re, rf, rg, hi int32
	var rh, ri, rj, hj, rk, dy, rl, bD, rm, rn, ro, bE, rp, hk, rq, rr int32
	var rs, rt, ru, hl, rv, rw, bF, hm, rx, dz, ry, rz, rA, rB, rC, rD int32
	var rE, rF, hn, rG, rH, dA, rI, ho, hp, hq, rJ, rK, hr, rL, rM, rN int32
	var rO, rP, rQ, hs, rR, rS, rT, ht, rU, hu, hv, bG, rV, rW, rX, O int32
	var A, rY, hw, rZ, r0, r1, r2, r3, bH, r4, r5, r6, r7, bI, dB, dC int32
	var hx, r8, r9, sa, sb, sc, sd, se, hy, sf, sg, dD, sh, hz, si, sj int32
	var hA, sk, sl, sm, sn, so, sp, sq, bJ, sr, ss, st, hB, su, T, sv int32
	var sw, Z, sx, sy, bK, sz, hC, sA, sB, sC, sD, sE, dE, sF, sG, sH int32
	var dF, dG, hD, sI, sJ, sK, sL, sM, sN, sO, dH, sP, sQ, aM, sR, bL int32
	var bM, sS, hE, sT, sU, hF, sV, bN, sW, dI, sX, sY, hG, sZ, hH, hI int32
	var s0, s1, s2, s3, s4, s5, dJ, s6, s7, s8, hJ, s9, aa, ta, hK, hL int32
	var hM, tb, hN, tc, td, aN, ao, dK, ap, te, hO, tf, tg, th, ti, tj int32
	var bO, tk, tl, tm, tn, bP, dL, dM, hP, to, tp, tq, tr, ts, tt, tu int32
	var hQ, tv, tw, dN, tx, hR, ty, tz, hS, tA, tB, tC, tD, tE, tF, tG int32
	var bQ, tH, tI, tJ, hT, tK, aO, tL, tM, tN, bR, tO, tP, tQ, tR, tS int32
	var tT, dO, tU, tV, tW, bS, dP, bT, tX, tY, tZ, t0, t1, t2, t3, dQ int32
	var t4, hU, t5, t6, t7, hV, t8, t9, hW, ua, ub, uc, ud, ue, uf, dR int32
	var ug, uh, ui, hX, uj, hY, uk, hZ, dS, aP, aq, aQ, ul, um, aR, un int32
	var h0, uo, up, uq, ur, us, dT, ut, uu, uv, dU, dV, h1, uw, ux, uy int32
	var uz, uA, uB, uC, dW, uD, uE, aS, uF, bU, bV, uG, h2, uH, uI, h3 int32
	var uJ, bW, uK, dX, uL, uM, h4, uN, h5, h6, uO, uP, uQ, uR, uS, uT int32
	var dY, uU, uV, uW, h7, uX, ar, uY, uZ, u0, bX, u1, h8, u2, u3, u4 int32
	var u5, u6, dZ, u7, u8, u9, bY, d0, bZ, va, vb, vc, vd, ve, vf, vg int32
	var d1, vh, h9, vi, vj, vk, ia, vl, vm, ib, vn, vo, vp, vq, vr, vs int32
	var d2, vt, vu, vv, ic, vw, id, vx, ie, d3, d4, b0, d5, vy, vz, b1 int32
	var vA, ig, vB, vC, vD, vE, vF, d6, vG, vH, vI, d7, d8, ih, vJ, vK int32
	var vL, vM, vN, vO, vP, d9, vQ, vR, aT, vS, b2, b3, vT, ii, vU, vV int32
	var ij, vW, b4, vX, ea, vY, vZ, ik, v0, il, im, v1, v2, v3, v4, v5 int32
	var v6, eb, v7, v8, v9, in, wa, ec, wb, io, ed, ee, b5, ef, wc, wd int32
	var b6, we, ip, wf, wg, wh, wi, wj, eg, wk, wl, wm, eh, ei, iq, wn int32
	var wo, wp, wq, wr, ws, wt, ej, wu, wv, aU, ww, b7, b8, wx, ir, wy int32
	var wz, is, wA, b9, wB, ek, wC, wD, it, wE, iu, iv, wF, wG, wH, wI int32
	var wJ, wK, el, wL, wM, wN, iw, wO, em, wP, y, ix, iy, B, as, iz int32
	var wQ, wR, en, ca, iA, iB, iC, iD, wS, wT, eo, iE, cb, cc, ab, wU int32
	var wV, wW, ep, wX, iF, at, eq, er, au, wY, iG, wZ, w0, w1, w2, w3 int32
	var iH, w4, w5, cd, ce, w6, w7, w8, w9, xa, xb, xc, iI, xd, xe, xf int32
	var iJ, iK, xg, iL, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, iM, xr int32
	var xs, xt, iN, xu, cf, xv, xw, xx, cg, aV, xy, xz, xA, xB, xC, xD int32
	var es, xE, xF, xG, ch, et, eu, xH, xI, xJ, xK, xL, xM, xN, xO, iO int32
	var iP, xP, xQ, iQ, xR, xS, xT, xU, xV, xW, xX, ev, xY, xZ, x0, iR int32
	var x1, ew, x2, iS, ci, iT, ex, iU, iV, x3, iW, ey, ez, cj, eA, eB int32
	var eC, eD, x4, x5, ck, x6, iX, x7, x8, x9, ya, yb, eE, yc, yd, ye int32
	var eF, eG, iY, yf, yg, yh, yi, yj, yk, yl, eH, ym, yn, aW, yo, cl int32
	var cm, yp, iZ, yq, yr, i0, ys, cn, yt, eI, yu, yv, i1, yw, i2, i3 int32
	var yx, yy, yz, yA, yB, yC, eJ, yD, yE, yF, i4, yG, eK, yH, eL, co int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, yI, yJ, yK, yL, eM, eN, yM int32
	var yN, je, U, yO, d, e, f, g, h, i, j, k, l, n, o, p int32
	var yP, yQ, yR, yS, yT, yU, H, yV, yW, yX int32
	var yY, jf, jg, jh int64
	_, _, _, _, _ = lL, mH, nU, t7, vk
	I = 0
	ji = m.G1
	if ji == 2 {
		goto U
	}
	w = l0
	aX = l1
	F = l2
	eO = I
	eP = I
	eQ = I
	eR = I
	eS = I
	eT = I
	eU = I
	ac = I
	P = I
V:
	jz = m.G1
	if jz == 2 {
		goto W
	}
	c = I
X:
	jG = m.G1
	if jG == 0 {
		goto Y
	}
	t = eO
	av = eP
	Q = eQ
	L = eR
	aw = eS
	C = eT
	N = eU
Z:
	jL = m.G1
	eY = 0
	if base.B2i32(jL == eY)|base.B2i32(c == eY) != 0 {
		goto aa
	}
ab:
	jN = m.G1
	if jN == 0 {
		goto ac
	}
	ax = aX
ad:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c == 1) != 0 {
		goto ae
	}
	x = av
af:
	km = m.G1
	if km != 0 {
		goto ag
	}
	V = base.B2i32(x == 0)
ah:
	kn = m.G1
	if kn == 0 {
		goto ai
	}
	aZ = ax
aj:
	ko = m.G1
	if ko == 0 {
		goto ak
	}
	a0 = aZ
	R = ac
al:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 2) != 0 {
		goto am
	}
	cs = a0
an:
	kV = m.G1
	if kV == 0 {
		goto ao
	}
	a2 = cs
	ct = Q
ap:
	kW = m.G1
	if kW == 0 {
		goto aq
	}
	fl = a2
	fm = V
	ay = P
ar:
	ad = fl
	cu = ct
	fn = L
	ae = fm
	fo = N
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	if kX == 0 {
		goto at
	}
	a3 = cu
	az = fn
	af = fo
au:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(c == 3) != 0 {
		goto av
	}
	a7 = a3
aw:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(c == 4) != 0 {
		goto ax
	}
	fx = a7
ay:
	lE = m.G1
	if lE == 0 {
		goto az
	}
	fA = ad
	fB = fx
	fC = az
	fD = ae
aA:
	fE = fA
	fF = fB
	fG = fC
	fH = fD
	fI = af
	fJ = ay
aB:
	lF = m.G1
	if lF == 0 {
		goto aC
	}
	fL = fE
aD:
	fM = fL
	cz = fF
	cA = fG
	cB = fH
	fN = fI
	r = R
	s = fJ
aE:
	lG = m.G1
	if lG == 0 {
		goto aF
	}
	cC = fM
	ba = F
	q = fN
aG:
	lI = m.G1
	if ba != 0 {
		goto aH
	}
	fP = 1
aI:
	if fP != 0 {
		goto aJ
	}
	gA = cC
	am = ba
	J = cz
	u = cA
	v = cB
aK:
	oj = m.G1
	if oj == 0 {
		goto aL
	}
	bs = gA
aM:
	ol = m.G1
	if ol == 0 {
		goto aN
	}
	c5 = bs
	K = t
aO:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(c == 7) != 0 {
		goto aP
	}
	aG = c5
aQ:
	oU = m.G1
	if oU == 0 {
		goto aR
	}
	bt = w
aS:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(c == 8) != 0 {
		goto aT
	}
	df = aG
aU:
	px = m.G1
	if px == 0 {
		U = df
		goto b
	}
	z = bt
	D = df
aV:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(c == 9) != 0 {
		goto aW
	}
	an = am
aX:
	qc = m.G1
	if qc|an == 0 {
		bC = an
		aK = 1
		goto e
	}
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(c == 10) != 0 {
		goto aY
	}
	bB = x
aZ:
	qJ = m.G1
	if qJ != 0 {
		goto a0
	}
	if bB == 0 {
		bC = an
		aK = 3
		goto e
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if g9 != 0 {
		goto a1
	}
	ha = 3
a2:
	hb = g9
	hc = ha
a3:
	bC = hb
	aK = hc
e:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(c == 11) != 0 {
		goto a4
	}
	G = aK
a5:
	qN = m.G1
	qO = m.G1
	if qO != 0 {
		goto a6
	}
	aL = base.B2i32(G != 2)
a7:
	if aL != 0 {
		goto a8
	}
	hd = 1
a9:
	if hd != 0 {
		goto ba
	}
	bD = K
bb:
	rm = m.G1
	if rm == 0 {
		goto bc
	}
	bE = aL
bd:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(c == 13) != 0 {
		goto be
	}
	hu = bD
bf:
	hv = bE
	bG = hu
bg:
	rV = m.G1
	if rV == 0 {
		goto bh
	}
	O = hv
	A = J
bi:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(c == 14) != 0 {
		goto bj
	}
	T = bG
bk:
	sv = m.G1
	if sv == 0 {
		goto bl
	}
	Z = D
bm:
	sx = m.G1
	if sx == 0 {
		goto bn
	}
	bK = Z
bo:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(c == 15) != 0 {
		goto bp
	}
	aa = bK
bq:
	ta = m.G1
	if ta == 0 {
		goto br
	}
	aN = z
	ao = O
	dK = T
	ap = G
bs:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(c == 16) != 0 {
		goto bt
	}
	aO = dK
bu:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(c == 17) != 0 {
		goto bv
	}
	bR = aN
bw:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(c == 18) != 0 {
		goto bx
	}
	hY = bR
by:
	uk = m.G1
	if uk == 0 {
		U = aa
		goto b
	}
	hZ = hY
	dS = aa
	aP = ao
	aq = aO
	aQ = ap
bz:
	ul = m.G1
	if ul == 0 {
		goto bA
	}
	aR = hZ
bB:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(c == 19) != 0 {
		goto bC
	}
	ar = dS
bD:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(c == 20) != 0 {
		goto bE
	}
	bX = aR
bF:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 21) != 0 {
		goto bG
	}
	id = bX
bH:
	vx = m.G1
	if vx == 0 {
		U = ar
		goto b
	}
	ie = id
	d3 = ar
	d4 = aP
	b0 = aq
	d5 = aQ
bI:
	vy = m.G1
	if vy == 0 {
		goto bJ
	}
	b1 = ie
bK:
	vA = m.G1
	if base.B2i32(vA == 0)|base.B2i32(c == 22) != 0 {
		goto bL
	}
	ec = d3
bM:
	wb = m.G1
	if wb == 0 {
		U = ec
		goto b
	}
	io = b1
	ed = ec
	ee = d4
	b5 = b0
	ef = d5
bN:
	wc = m.G1
	if wc == 0 {
		goto bO
	}
	b6 = io
bP:
	we = m.G1
	if base.B2i32(we == 0)|base.B2i32(c == 23) != 0 {
		goto bQ
	}
	em = ed
bR:
	wP = m.G1
	if wP == 0 {
		U = em
		goto b
	}
	y = b6
	ix = em
	iy = ee
	B = b5
	as = ef
	iz = A
bS:
	wQ = m.G1
	if wQ == 0 {
		goto bT
	}
	cb = ix
	cc = iy
	ab = iz
bU:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(c == 24) != 0 {
		goto bV
	}
	ep = cb
bW:
	wX = m.G1
	if wX == 0 {
		goto bX
	}
	iF = v
bY:
	at = ep
	eq = cc
	er = u
	au = iF
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wY = m.G1
	if base.B2i32(wY == 0)|base.B2i32(c == 25) != 0 {
		goto b0
	}
	cf = er
b1:
	xv = m.G1
	if xv == 0 {
		goto b2
	}
	cg = eq
	aV = cf
b3:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(c == 26) != 0 {
		goto b4
	}
	ew = cg
b5:
	x2 = m.G1
	if x2 == 0 {
		goto b6
	}
	ex = at
	iU = ew
	iV = au
b7:
	x3 = m.G1
	if x3 == 0 {
		eM = y
		eN = ex
		goto f
	}
	iW = y
	ey = ex
	ez = iU
	cj = B
	eA = as
	eB = ab
	eC = aV
	eD = iV
b8:
	x4 = m.G1
	if x4 == 0 {
		goto b9
	}
	ck = iW
ca:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(c == 27) != 0 {
		goto cb
	}
	eK = ey
cc:
	yH = m.G1
	if yH == 0 {
		U = eK
		goto b
	}
	eL = ck
	co = eK
	i5 = ez
	i6 = cj
	i7 = eA
	i8 = eB
	i9 = eC
	ja = eD
	jb = q
	jc = r
	jd = s
cd:
	yI = m.G1
	if yI == 0 {
		goto ce
	}
cf:
	yJ = m.G1
	if base.B2i32(yJ == 0)|base.B2i32(c == 28) != 0 {
		goto cg
	}
ch:
	yL = m.G1
	if yL == 0 {
		goto ci
	}
	eM = eL
	eN = co
f:
	yM = m.G1
	if yM == 0 {
		goto cj
	}
	je = eN
ck:
	U = je
b:
	yO = m.G1
	if yO == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 48
	jm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(E)))
	jo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(E)+20))
	js = *(*int32)(unsafe.Add(a, uint32(E)+24))
	jt = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ju = *(*int32)(unsafe.Add(a, uint32(E)+32))
	jv = *(*int32)(unsafe.Add(a, uint32(E)+36))
	jw = *(*int32)(unsafe.Add(a, uint32(E)+40))
	jx = *(*int32)(unsafe.Add(a, uint32(E)+44))
	jy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	w = jn
	aX = jy
	F = jo
	eO = jp
	eP = jq
	eQ = jr
	eR = js
	eS = jt
	eT = ju
	eU = jv
	ac = jw
	P = jx
	goto V
a:
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = p
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT + 4
	yU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 48
	m.StepsLeft = b
	return 0
W:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	c = jF
	goto X
Y:
	jH = m.G0
	eV = jH + -64
	m.G0 = eV
	eW = w + 132
	jI = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = w + 108
	jJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	jK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	t = jK
	av = eX
	Q = jI
	L = eW
	aw = jJ
	C = eV
	N = w + 32
	goto Z
aa:
	eZ = 0
	m.StepsLeft = b - 1
	Fn5334(m, aX, N, eZ)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		d = w
		e = aX
		f = F
		g = t
		h = av
		i = Q
		j = L
		k = aw
		l = N
		n = ac
		o = P
		p = eZ
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(t+336)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	ax = jP
	goto ad
ae:
	e0 = 0
	jR = m.G1
	if jR == 2 {
		goto cm
	}
	aY = ax
	e2 = e0
cn:
	jY = m.G1
	if jY != 0 {
		goto co
	}
	cp = 0
cp:
	jZ = m.G1
	j0 = m.G1
	if j0 == 2 {
		goto cq
	}
	e3 = e0
cr:
	if base.B2i32(jZ == 0)|base.B2i32(e3 == 0) != 0 {
		goto cs
	}
	cq = aY
ct:
	j9 = m.G1
	if j9 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fa = 1
	kl = m.G1
	if kl == fa {
		d = w
		e = ax
		f = F
		g = t
		h = av
		i = Q
		j = L
		k = aw
		l = N
		n = ac
		o = P
		p = fa
		goto a
	}
	x = e9
	goto af
cv:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aY
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = cp
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 8
	e9 = 0
	goto g
cm:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(e1)))
	jX = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	aY = jW
	e2 = jX
	goto cn
co:
	cp = e2
	goto cp
cq:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	e3 = j6
	goto cr
cs:
	m.StepsLeft = b - 1
	j7 = Fn3463(m, aY)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto cv
	}
	cq = j7
	goto ct
cu:
	e4 = 0
	if e4 < cq {
		goto cw
	}
	e5 = e4
cx:
	e6 = e5 & 16777215
	ka = *(*int32)(unsafe.Add(a, _consts[59]))
	if e6 < ka {
		goto cy
	}
	e7 = cp
cz:
	e9 = e7
	goto g
cw:
	e5 = cq
	goto cx
cy:
	kb = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[60])))
	e7 = kb
	goto cz
ag:
	V = aw
	goto ah
ai:
	if V != 0 {
		eL = w
		co = ax
		i5 = F
		i6 = t
		i7 = x
		i8 = Q
		i9 = L
		ja = V
		jb = N
		jc = ac
		jd = P
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	*(*int32)(unsafe.Add(a, uint32(w+100))) = x
	aZ = base.B2i32(F == 0)
	goto aj
ak:
	if aZ != 0 {
		fM = aZ
		cz = Q
		cA = L
		cB = V
		fN = N
		r = ac
		s = P
		goto aE
	}
	fb = t + 380
	kp = *(*int32)(unsafe.Add(a, uint32(fb)))
	a0 = kp
	R = fb
	goto al
am:
	fc = 0
	kr = m.G1
	if kr == 2 {
		goto cA
	}
	a1 = a0
	fe = fc
cB:
	ky = m.G1
	if ky == 2 {
		goto cC
	}
	ff = fc
cD:
	kF = m.G1
	if kF == 0 {
		goto cE
	}
	cr = fe
cF:
	kH = m.G1
	fg = 0
	if base.B2i32(kH == fg)|base.B2i32(ff == fg) != 0 {
		goto cG
	}
	fh = a1
cH:
	kK = m.G1
	if kK == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kU = m.G1
	if kU == 1 {
		d = w
		e = a0
		f = F
		g = t
		h = x
		i = Q
		j = L
		k = V
		l = N
		n = R
		o = P
		p = 2
		goto a
	}
	cs = fj
	goto an
cA:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 8
	kv = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(fd)))
	kx = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	a1 = kw
	fe = kx
	goto cB
cJ:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = a1
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = cr
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 8
	fj = 0
	goto h
cC:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	ff = kE
	goto cD
cE:
	kG = *(*int32)(unsafe.Add(a, _consts[26]))
	cr = kG
	goto cF
cG:
	m.StepsLeft = b - 1
	kI = Fn2958(m, cr, a1)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto cJ
	}
	fh = kI
	goto cH
cI:
	fj = fh
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = base.B2i32(fk == 0)
	ct = fk
	goto ap
aq:
	if a2 != 0 {
		fE = a2
		fF = ct
		fG = L
		fH = V
		fI = N
		fJ = P
		goto aB
	}
	fl = 0
	fm = 4
	ay = R + 8
	goto ar
at:
	kY = *(*int32)(unsafe.Add(a, uint32(ay)))
	fp = ae + kY
	cv = *(*int32)(unsafe.Add(a, uint32(fp-4)))
	if ad == cu-1 {
		goto cK
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = k1 - cv
cL:
	k2 = *(*int32)(unsafe.Add(a, uint32(F)))
	k3 = *(*int32)(unsafe.Add(a, uint32(t+172)))
	a3 = fq
	az = k3 + cv
	af = k2
	goto au
cK:
	kZ = *(*int32)(unsafe.Add(a, uint32(t+176)))
	k0 = *(*int32)(unsafe.Add(a, uint32(t+172)))
	fq = kZ - (k0 + cv)
	goto cL
av:
	fr = 0
	k5 = m.G1
	if k5 == 2 {
		goto cM
	}
	a5 = az
	cw = a3
	cx = x
	fs = fr
cN:
	le = m.G1
	if le == 2 {
		goto cO
	}
	ft = fr
cP:
	ll = m.G1
	if ll == 0 {
		goto cQ
	}
	cy = fs
cR:
	ln = m.G1
	fu = 0
	if base.B2i32(ln == fu)|base.B2i32(ft == fu) != 0 {
		goto cS
	}
	fv = a5
cT:
	lq = m.G1
	if lq == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lA = m.G1
	if lA == 1 {
		d = w
		e = ad
		f = F
		g = t
		h = x
		i = a3
		j = az
		k = ae
		l = af
		n = R
		o = ay
		p = 3
		goto a
	}
	a7 = fw
	goto aw
cM:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 16
	k9 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(a4)))
	lb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = la
	cw = lb
	cx = lc
	fs = ld
	goto cN
cV:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cy
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 16
	fw = 0
	goto i
cO:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ft = lk
	goto cP
cQ:
	lm = *(*int32)(unsafe.Add(a, _consts[61]))
	cy = lm
	goto cR
cS:
	m.StepsLeft = b - 1
	lo = Fn7417(m, cy, a5, cw, cx)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto cV
	}
	fv = lo
	goto cT
cU:
	fw = fv
	goto i
ax:
	m.StepsLeft = b - 1
	lC = Fn2972(m, af, a7)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		d = w
		e = ad
		f = F
		g = t
		h = x
		i = a7
		j = az
		k = ae
		l = af
		n = R
		o = ay
		p = 4
		goto a
	}
	fx = lC
	goto ay
az:
	fy = ae + 4
	a8 = ad + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	fz = base.B2i32(uint32(a8) < uint32(a9))
	if uint32(a8) < uint32(a9) {
		ad = a8
		cu = a9
		fn = fz
		ae = fy
		fo = af
		goto as
	}
	fA = a8
	fB = a9
	fC = fz
	fD = fy
	goto aA
aC:
	fK = w + 104
	*(*int32)(unsafe.Add(a, uint32(fK))) = F
	fL = fK
	goto aD
aF:
	lH = *(*int32)(unsafe.Add(a, uint32(t+356)))
	fO = *(*int32)(unsafe.Add(a, uint32(t+268)))
	cC = fO
	ba = base.B2i32(fO == 0)
	q = lH
	goto aG
aH:
	fP = lI
	goto aI
aJ:
	S = cC
	fQ = ba
	fR = cz
	fS = cA
	fT = cB
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = m.G1
	if lJ == 0 {
		goto cX
	}
	bg = fQ
	W = fR
	aB = fS
	X = fT
cY:
	lQ = m.G1
	if lQ == 0 {
		goto cZ
	}
	aC = bg
c0:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(c == 5) != 0 {
		goto c1
	}
c2:
	m5 = m.G1
	if m5 == 0 {
		c3 = aC
		goto c3
	}
	gg = aC
c4:
	m6 = m.G1
	if m6 == 0 {
		goto c5
	}
	bm = gg
c6:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(c == 6) != 0 {
		goto c7
	}
c8:
	c3 = bm
c3:
	oi = m.G1
	if oi == 0 {
		goto c9
	}
	gz = S
da:
	gA = gz
	am = c3
	J = W
	u = aB
	v = X
	goto aK
cX:
	yY = *(*int64)(unsafe.Add(a, uint32(S+4)))
	*(*int64)(unsafe.Add(a, uint32(C+48))) = yY
	bb = C + 56
	aA = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fU = *(*int32)(unsafe.Add(a, uint32(t+452)))
	lK = *(*int32)(unsafe.Add(a, uint32(t+380)))
	fV = *(*int32)(unsafe.Add(a, uint32(t+388)))
	bc = 0
	cD = lK - 1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(uint32(cD-bc)>>1) + bc
	be = *(*int32)(unsafe.Add(a, uint32(fV+bd<<2)))
	if aA == be {
		goto dc
	}
	lL = base.B2i32(uint32(be) < uint32(aA))
	if uint32(be) < uint32(aA) {
		goto dd
	}
	bf = bc
de:
	if uint32(be) < uint32(aA) {
		goto df
	}
	cE = bd - 1
dg:
	if uint32(bf) <= uint32(cE) {
		bc = bf
		cD = cE
		goto db
	}
	fW = bf - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fW + fU
	lM = *(*int32)(unsafe.Add(a, uint32(fV+fW<<2)))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aA - lM
dh:
	lN = *(*int32)(unsafe.Add(a, uint32(C)+56))
	fX = 12
	lO = *(*int32)(unsafe.Add(a, uint32(S+fX)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(lO*fX)+uint32(_consts[98]))))
	lP = *(*int32)(unsafe.Add(a, uint32(S+16)))
	bg = base.B2i32(fY != 1)
	W = lP
	aB = fY
	X = lN
	goto cY
dc:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fU + bd
	goto dh
dd:
	bf = bd + 1
	goto de
df:
	cE = cD
	goto dg
cZ:
	if bg != 0 {
		gg = bg
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = W
	aC = C + 16
	goto c0
c1:
	cF = 0
	lS = m.G1
	if lS == 2 {
		goto di
	}
	aD = aC
	fZ = cF
	bh = q
	bi = x
	bj = 16819180
	cG = X
dj:
	l6 = m.G1
	if l6 == 2 {
		goto dk
	}
	cH = cF
dl:
	md = m.G1
	if md == 0 {
		goto dm
	}
	ah = fZ
	f6 = cF
dn:
	mi = m.G1
	if mi == 0 {
		goto do
	}
dp:
	mj = m.G1
	f7 = 0
	if base.B2i32(mj == f7)|base.B2i32(cH == f7) != 0 {
		goto dq
	}
	cJ = aD
dr:
	mm = m.G1
	if mm == 0 {
		goto ds
	}
	cK = bh
	cL = bi
	cM = bj
dt:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(cH == 1) != 0 {
		goto du
	}
j:
	mU = m.G1
	if mU == 0 {
		goto dv
	}
k:
	m4 = m.G1
	if m4 == 1 {
		d = w
		e = S
		f = aC
		g = t
		h = x
		i = W
		j = aB
		k = X
		l = q
		n = r
		o = s
		p = 5
		goto a
	}
	goto c2
di:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 24
	lW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(ag)))
	lY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	l4 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	aD = l4
	fZ = l5
	bh = lY
	bi = lX
	bj = l3
	cG = lZ
	goto dj
l:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = gf
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = gd
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ah
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 24
	goto k
dk:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	cH = mc
	goto dl
dm:
	me = m.G0
	f0 = 16
	f1 = me - f0
	m.G0 = f1
	mf = m.G0
	f2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if f2 != 0 {
		cI = f2
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(mf-f0)+12)) = f3
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(f3+28)))
	if f5 == f4 {
		cI = f4
		goto m
	}
	mg = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	cI = mg
m:
	mh = *(*int32)(unsafe.Add(a, uint32(cI+312)))
	ah = f1
	f6 = base.B2i32(mh&-3 == 0)
	goto dn
do:
	if f6 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aD
	goto dp
dq:
	m.StepsLeft = b - 1
	mk = Fn3894(m, bi, bh, cG, bj, aD)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		gb = aD
		gc = bh
		gd = bi
		ge = bj
		gf = 0
		goto l
	}
	cJ = mk
	goto dr
ds:
	mn = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cJ
	mo = *(*int32)(unsafe.Add(a, _consts[79]))
	cK = ah + 12
	cL = mo
	cM = mn
	goto dt
du:
	mq = m.G1
	if mq == 2 {
		goto dw
	}
	cN = cM
	cO = cL
	cP = 1
	cQ = cK
dx:
	mz = m.G1
	mA = m.G1
	if mA == 2 {
		goto dy
	}
	f8 = 0
dz:
	if base.B2i32(mz == 0)|base.B2i32(f8 == 0) != 0 {
		goto dA
	}
dB:
	mJ = m.G1
	if mJ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ga = 1
	mT = m.G1
	if mT == ga {
		gb = cJ
		gc = cK
		gd = cL
		ge = cM
		gf = ga
		goto l
	}
	goto j
dw:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 16
	mu = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(bk)))
	mw = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	my = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cN = mv
	cO = mw
	cP = mx
	cQ = my
	goto dx
dC:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = 0
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cN
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cQ
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 16
	goto n
dy:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	f8 = mG
	goto dz
dA:
	f9 = 1
	m.StepsLeft = b - 1
	mH = Fn8540(m, cN, cO, cP, cQ, f9)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == f9 {
		goto dC
	}
	goto dB
dv:
	m.G0 = ah + 16
	goto k
c5:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = W
	bm = C + 32
	goto c6
c7:
	cR = 0
	m8 = m.G1
	if m8 == 2 {
		goto dD
	}
	aE = bm
	gh = cR
	bn = q
	bo = x
	bp = 16819180
	cS = X
dE:
	nj = m.G1
	if nj == 2 {
		goto dF
	}
	cT = cR
dG:
	nq = m.G1
	if nq == 0 {
		goto dH
	}
	ak = gh
	gp = cR
dI:
	nv = m.G1
	if nv == 0 {
		goto dJ
	}
dK:
	nw = m.G1
	gq = 0
	if base.B2i32(nw == gq)|base.B2i32(cT == gq) != 0 {
		goto dL
	}
	cV = aE
dM:
	nz = m.G1
	if nz == 0 {
		goto dN
	}
	cW = bn
	cX = bo
	cY = bp
dO:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(cT == 1) != 0 {
		goto dP
	}
o:
	n7 = m.G1
	if n7 == 0 {
		goto dQ
	}
p:
	oh = m.G1
	if oh == 1 {
		d = w
		e = S
		f = bm
		g = t
		h = x
		i = W
		j = aB
		k = X
		l = q
		n = r
		o = s
		p = 6
		goto a
	}
	goto c8
dD:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 24
	nc = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ne = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	aE = nh
	gh = ni
	bn = ne
	bo = nd
	bp = ng
	cS = nf
	goto dE
q:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = gy
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(al))) = gw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = ak
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 24
	goto p
dF:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	cT = np
	goto dG
dH:
	nr = m.G0
	gi = 16
	gj = nr - gi
	m.G0 = gj
	ns = m.G0
	gk = *(*int32)(unsafe.Add(a, _consts[31]))
	if gk != 0 {
		cU = gk
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ns-gi)+12)) = gl
	gm = 0
	gn = *(*int32)(unsafe.Add(a, uint32(gl+28)))
	if gn == gm {
		cU = gm
		goto r
	}
	nt = *(*int32)(unsafe.Add(a, uint32(gn+12)))
	cU = nt
r:
	nu = *(*int32)(unsafe.Add(a, uint32(cU+312)))
	ak = gj
	gp = base.B2i32(nu == 2)
	goto dI
dJ:
	if gp != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aE
	goto dK
dL:
	m.StepsLeft = b - 1
	nx = Fn3894(m, bo, bn, cS, bp, aE)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		gu = aE
		gv = bn
		gw = bo
		gx = bp
		gy = 0
		goto q
	}
	cV = nx
	goto dM
dN:
	nA = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cV
	nB = *(*int32)(unsafe.Add(a, _consts[79]))
	cW = ak + 12
	cX = nB
	cY = nA
	goto dO
dP:
	nD = m.G1
	if nD == 2 {
		goto dR
	}
	cZ = cY
	c0 = cX
	c1 = 1
	c2 = cW
dS:
	nM = m.G1
	nN = m.G1
	if nN == 2 {
		goto dT
	}
	gr = 0
dU:
	if base.B2i32(nM == 0)|base.B2i32(gr == 0) != 0 {
		goto dV
	}
dW:
	nW = m.G1
	if nW == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gt = 1
	n6 = m.G1
	if n6 == gt {
		gu = cV
		gv = cW
		gw = cX
		gx = cY
		gy = gt
		goto q
	}
	goto o
dR:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 16
	nH = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(bq)))
	nJ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cZ = nI
	c0 = nJ
	c1 = nK
	c2 = nL
	goto dS
dX:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = 0
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cZ
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = c2
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 16
	goto s
dT:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	gr = nT
	goto dU
dV:
	gs = 1
	m.StepsLeft = b - 1
	nU = Fn8540(m, cZ, c0, c1, c2, gs)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == gs {
		goto dX
	}
	goto dW
dQ:
	m.G0 = ak + 16
	goto p
c9:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c4 != 0 {
		S = c4
		fQ = c3
		fR = W
		fS = aB
		fT = X
		goto cW
	}
	gz = c4
	goto da
aL:
	ok = *(*int32)(unsafe.Add(a, uint32(t+276)))
	bs = base.B2i32(ok == 0)
	goto aM
aN:
	if bs != 0 {
		y = w
		ix = bs
		iy = am
		B = t
		as = x
		iz = J
		goto bS
	}
	gB = w + 4
	om = *(*int32)(unsafe.Add(a, uint32(gB)))
	c5 = gB
	K = om
	goto aO
aP:
	c6 = 0
	oo = m.G1
	if oo == 2 {
		goto dY
	}
	c7 = c6
	c8 = c6
dZ:
	ov = m.G1
	if ov == 2 {
		goto d0
	}
	c9 = c6
d1:
	oC = m.G1
	gD = 0
	if base.B2i32(oC == gD)|base.B2i32(c9 == gD) != 0 {
		goto d2
	}
	aF = c7
d3:
	oF = m.G1
	if oF == 0 {
		goto d4
	}
d5:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(c9 == 1) != 0 {
		goto d6
	}
	gF = c8
d7:
	oJ = m.G1
	if oJ == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oT = m.G1
	if oT == 1 {
		d = w
		e = c5
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 7
		goto a
	}
	aG = gJ
	goto aQ
dY:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 8
	os = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(gC)))
	ou = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	c7 = ot
	c8 = ou
	goto dZ
u:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = gH
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gG
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = c8
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 8
	gJ = 0
	goto t
d0:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 4
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	c9 = oB
	goto d1
d2:
	m.StepsLeft = b - 1
	oD = Fn4485(m, 12)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		gG = c7
		gH = 0
		goto u
	}
	aF = oD
	goto d3
d4:
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4398046511104
	goto d5
d6:
	m.StepsLeft = b - 1
	oH = Fn4485(m, 1024)
	a = m.M
	b = m.StepsLeft
	gE = 1
	oI = m.G1
	if oI == gE {
		gG = aF
		gH = gE
		goto u
	}
	gF = oH
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = gF
	gJ = aF
	goto t
aR:
	if aG != 0 {
		z = w
		D = aG
		goto aV
	}
	oV = *(*int32)(unsafe.Add(a, _consts[99]))
	bt = oV
	goto aS
aT:
	gK = 0
	oX = m.G1
	if oX == 2 {
		goto d9
	}
	da = bt
	bv = 16779131
	bw = 25
	gL = gK
ea:
	o6 = m.G1
	if o6 == 2 {
		goto eb
	}
	db = gK
ec:
	pd = m.G1
	if pd == 0 {
		goto ed
	}
	aH = gL
ee:
	pf = m.G1
	gN = 0
	if base.B2i32(pf == gN)|base.B2i32(db == gN) != 0 {
		goto ef
	}
	dc = bv
eg:
	pi = m.G1
	if pi == 0 {
		goto eh
	}
	dd = dc
ei:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(db == 1) != 0 {
		goto ej
	}
	gO = bw
ek:
	pm = m.G1
	if pm == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pw = m.G1
	if pw == 1 {
		d = bt
		e = aG
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 8
		goto a
	}
	df = gR
	goto aU
d9:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 16
	o1 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	da = o2
	bv = o5
	bw = o3
	gL = o4
	goto ea
w:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = gQ
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = da
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = aH
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	gR = 0
	goto v
eb:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	db = pc
	goto ec
ed:
	pe = m.G0
	gM = pe - 16
	m.G0 = gM
	aH = gM
	goto ee
ef:
	m.StepsLeft = b - 1
	pg = Fn7433(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		gP = bv
		gQ = 0
		goto w
	}
	dc = pg
	goto eg
eh:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dc
	dd = aH + 12
	goto ei
ej:
	de = 1
	m.StepsLeft = b - 1
	pk = Fn5978(m, de, dd, da)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == de {
		gP = dd
		gQ = de
		goto w
	}
	gO = pk
	goto ek
el:
	m.G0 = aH + 16
	gR = gO
	goto v
aW:
	by = 0
	pz = m.G1
	if pz == 2 {
		goto em
	}
	gS = by
	dh = by
	di = by
en:
	pH = m.G1
	if pH != 0 {
		goto eo
	}
	bz = 0
ep:
	pI = m.G1
	if pI == 2 {
		goto eq
	}
	dj = by
er:
	pP = m.G1
	gT = 0
	if base.B2i32(pP == gT)|base.B2i32(dj == gT) != 0 {
		goto es
	}
	dk = dh
et:
	pS = m.G1
	if pS == 0 {
		goto eu
	}
	dl = dk
	dm = di
ev:
	pT = m.G1
	if pT == 0 {
		goto ew
	}
	bA = bz
ex:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(dj == 1) != 0 {
		goto ey
	}
	gW = bA
ez:
	gX = gW
eA:
	p1 = m.G1
	if p1 == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qb = m.G1
	if qb == 1 {
		d = z
		e = D
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 9
		goto a
	}
	an = g2
	goto aX
em:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 12
	pD = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(dg)))
	pF = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gS = pE
	dh = pG
	di = pF
	goto en
y:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = g1
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = gY
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = g0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 12
	g2 = 0
	goto x
eo:
	bz = gS
	goto ep
eq:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	dj = pO
	goto er
es:
	m.StepsLeft = b - 1
	pQ = Fn6539(m)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		gY = bz
		gZ = dh
		g0 = di
		g1 = 0
		goto y
	}
	dk = pQ
	goto et
eu:
	gU = *(*int32)(unsafe.Add(a, _consts[100]))
	dl = base.B2i32(dk == gU)
	dm = gU
	goto ev
ew:
	if dl == 0 {
		goto eC
	}
eD:
	pW = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	pX = Fn9707(m, pW)
	a = m.M
	b = m.StepsLeft
	bA = pX
	goto ex
eC:
	pU = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU+8)))
	if 0 <= pV {
		gX = bz
		goto eA
	}
	goto eD
ey:
	m.StepsLeft = b - 1
	pZ = Fn9620(m, bA)
	a = m.M
	b = m.StepsLeft
	gV = 1
	p0 = m.G1
	if p0 == gV {
		gY = bA
		gZ = dl
		g0 = dm
		g1 = gV
		goto y
	}
	gW = pZ
	goto ez
eB:
	g2 = gX
	goto x
aY:
	aI = 0
	qe = m.G1
	if qe == 2 {
		goto eE
	}
	Y = 16918727
eF:
	ql = m.G1
	qm = m.G1
	if qm == 2 {
		goto eG
	}
	g3 = aI
eH:
	if base.B2i32(ql == 0)|base.B2i32(g3 == 0) != 0 {
		goto eI
	}
eJ:
	qu = m.G1
	if qu == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	qI = m.G1
	if qI == 1 {
		d = z
		e = D
		f = an
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 10
		goto a
	}
	bB = ds
	goto aZ
eE:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	Y = qk
	goto eF
eL:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = 0
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	g8 = 4
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + g8
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = Y
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + g8
	ds = 0
	goto d
eG:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	g3 = qs
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn9617(m)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		goto eL
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	g4 = Fn9737(m, Y, 61)
	a = m.M
	b = m.StepsLeft
	if Y == g4 {
		goto eM
	}
	do = g4 - Y
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(do+Y))))
	if qv != 0 {
		aJ = aI
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[102]))
	if dp == 0 {
		aJ = aI
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if g5 == 0 {
		aJ = aI
		goto c
	}
	dq = g5
	dr = dp + 4
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qw = Fn9745(m, Y, dq, do)
	a = m.M
	b = m.StepsLeft
	if qw == 0 {
		goto eO
	}
eP:
	g7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if g7 != 0 {
		dq = g7
		dr = dr + 4
		goto eN
	}
	aJ = aI
c:
	ds = aJ
	goto d
eM:
	ds = 0
	goto d
eQ:
	aJ = g6 + 1
	goto c
eO:
	g6 = dq + do
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if qx == 61 {
		goto eQ
	}
	goto eP
a0:
	hb = an
	hc = bB
	goto a3
a1:
	ha = 2
	goto a2
a4:
	m.StepsLeft = b - 1
	qL = Fn9129(m, K, D, aK)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		d = z
		e = D
		f = bC
		g = K
		h = aK
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 11
		goto a
	}
	G = qL
	goto a5
a6:
	aL = bC
	goto a7
a8:
	hd = qN
	goto a9
ba:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(c == 12) != 0 {
		goto eR
	}
	dy = K
eS:
	rl = m.G1
	if rl == 0 {
		hv = aL
		bG = dy
		goto bg
	}
	bD = dy
	goto bb
eR:
	dt = 0
	qQ = m.G1
	if qQ == 2 {
		goto eT
	}
	du = dt
	hf = dt
eU:
	qX = m.G1
	if qX != 0 {
		goto eV
	}
	dv = 0
eW:
	qY = m.G1
	qZ = m.G1
	if qZ == 2 {
		goto eX
	}
	hg = dt
eY:
	if base.B2i32(qY == 0)|base.B2i32(hg == 0) != 0 {
		goto eZ
	}
	dw = du
e0:
	q8 = m.G1
	if q8 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	rk = m.G1
	if rk == 1 {
		d = z
		e = D
		f = aL
		g = K
		h = G
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 12
		goto a
	}
	dy = hj
	goto eS
eT:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 8
	qU = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(qU)))
	qV = *(*int32)(unsafe.Add(a, uint32(he)))
	qW = *(*int32)(unsafe.Add(a, uint32(he)+4))
	du = qW
	hf = qV
	goto eU
e2:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = dv
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = du
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 8
	hj = 0
	goto z
eV:
	dv = hf
	goto eW
eX:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	hg = q5
	goto eY
eZ:
	m.StepsLeft = b - 1
	q6 = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		goto e2
	}
	dw = q6
	goto e0
e1:
	if dw < 0 {
		dx = dv
		goto A
	}
	hh = dw & 16777215
	q9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if q9 <= hh {
		dx = 0
		goto A
	}
	ra = *(*int32)(unsafe.Add(a, uint32(hh<<4)+uint32(_consts[60])))
	dx = ra
A:
	hj = dx
	goto z
bc:
	rn = *(*int32)(unsafe.Add(a, uint32(bD+336)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	bE = ro
	goto bd
be:
	hk = 0
	rq = m.G1
	if rq == 2 {
		goto e3
	}
	bF = bE
	hm = hk
e4:
	rx = m.G1
	if rx != 0 {
		goto e5
	}
	dz = 0
e6:
	ry = m.G1
	rz = m.G1
	if rz == 2 {
		goto e7
	}
	hn = hk
e8:
	if base.B2i32(ry == 0)|base.B2i32(hn == 0) != 0 {
		goto e9
	}
	dA = bF
fa:
	rI = m.G1
	if rI == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rU = m.G1
	if rU == 1 {
		d = z
		e = D
		f = bE
		g = bD
		h = G
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 13
		goto a
	}
	hu = ht
	goto bf
fc:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = 0
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = bF
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = dz
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 8
	ht = 0
	goto B
e3:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 8
	ru = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = *(*int32)(unsafe.Add(a, uint32(hl)))
	rw = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	bF = rv
	hm = rw
	goto e4
e5:
	dz = hm
	goto e6
e7:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	hn = rF
	goto e8
e9:
	m.StepsLeft = b - 1
	rG = Fn3463(m, bF)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		goto fc
	}
	dA = rG
	goto fa
fb:
	ho = 0
	if ho < dA {
		goto fd
	}
	hp = ho
fe:
	hq = hp & 16777215
	rJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if hq < rJ {
		goto ff
	}
	hr = dz
fg:
	ht = hr
	goto B
fd:
	hp = dA
	goto fe
ff:
	rK = *(*int32)(unsafe.Add(a, uint32(hq<<4)+uint32(_consts[60])))
	hr = rK
	goto fg
bh:
	rW = *(*int32)(unsafe.Add(a, uint32(D+8)))
	rX = *(*int32)(unsafe.Add(a, uint32(D)))
	O = rW
	A = rX
	goto bi
bj:
	hw = 0
	rZ = m.G1
	if rZ == 2 {
		goto fh
	}
	bI = O
	dB = A
	dC = bG
	hx = hw
fi:
	r8 = m.G1
	if r8 == 2 {
		goto fj
	}
	hy = hw
fk:
	sf = m.G1
	if sf == 0 {
		goto fl
	}
	dD = hx
fm:
	sh = m.G1
	hz = 0
	if base.B2i32(sh == hz)|base.B2i32(hy == hz) != 0 {
		goto fn
	}
	hA = bI
fo:
	sk = m.G1
	if sk == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	su = m.G1
	if su == 1 {
		d = z
		e = D
		f = O
		g = bG
		h = G
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 14
		goto a
	}
	T = hB
	goto bk
fh:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 16
	r3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	r5 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = r4
	dB = r5
	dC = r6
	hx = r7
	goto fi
fq:
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = 0
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 4
	sq = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dD
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 16
	hB = 0
	goto C
fj:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 4
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	hy = se
	goto fk
fl:
	sg = *(*int32)(unsafe.Add(a, _consts[61]))
	dD = sg
	goto fm
fn:
	m.StepsLeft = b - 1
	si = Fn7417(m, dD, bI, dB, dC)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		goto fq
	}
	hA = si
	goto fo
fp:
	hB = hA
	goto C
bl:
	sw = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	Fn4506(m, sw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, D)
	a = m.M
	b = m.StepsLeft
	Z = 2
	goto bm
bn:
	switch G {
	case 0:
	case 1:
		iW = z
		ey = Z
		ez = O
		cj = T
		eA = G
		eB = A
		eC = u
		eD = v
		goto b8
	case 2:
		hZ = z
		dS = Z
		aP = O
		aq = T
		aQ = G
		goto bz
	case 3:
		ie = z
		d3 = Z
		d4 = O
		b0 = T
		d5 = G
		goto bI
	case 4:
		io = z
		ed = Z
		ee = O
		b5 = T
		ef = G
		goto bN
	default:
		U = Z
		goto b
	}
	sy = *(*int32)(unsafe.Add(a, _consts[103]))
	bK = sy
	goto bo
bp:
	hC = 0
	sA = m.G1
	if sA == 2 {
		goto fr
	}
	dF = bK
	dG = T
	hD = hC
fs:
	sI = m.G1
	if sI == 2 {
		goto ft
	}
	dH = hC
fu:
	sP = m.G1
	if sP == 0 {
		goto fv
	}
	bL = dG
	bM = hD
fw:
	sS = m.G1
	hE = 0
	if base.B2i32(sS == hE)|base.B2i32(dH == hE) != 0 {
		goto fx
	}
	hF = bL
fy:
	sV = m.G1
	if sV != 0 {
		goto fz
	}
	bN = bM + 8
fA:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(dH == 1) != 0 {
		goto fB
	}
	hG = bN
fC:
	sZ = m.G1
	if sZ == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	s9 = m.G1
	if s9 == 1 {
		d = z
		e = bK
		f = O
		g = T
		h = G
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 15
		goto a
	}
	aa = hJ
	goto bq
fr:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 12
	sE = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(dE)))
	sG = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = sF
	dG = sH
	hD = sG
	goto fs
E:
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = hI
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 4
	s5 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dF
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = bM
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 12
	hJ = 0
	goto D
ft:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	dH = sO
	goto fu
fv:
	sQ = m.G0
	aM = sQ - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dG
	sR = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = sR
	bL = aM + 8
	bM = aM
	goto fw
fx:
	m.StepsLeft = b - 1
	sT = Fn7496(m, bL)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		hH = bL
		hI = 0
		goto E
	}
	hF = sT
	goto fy
fz:
	bN = hF
	goto fA
fB:
	dI = 1
	m.StepsLeft = b - 1
	sX = Fn5978(m, dI, bN, dF)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == dI {
		hH = bN
		hI = dI
		goto E
	}
	hG = sX
	goto fC
fD:
	m.G0 = bM + 16
	hJ = hG
	goto D
br:
	hK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hL = hK + 356
	hM = *(*int32)(unsafe.Add(a, uint32(z+108)))
	if hM == 0 {
		goto fE
	}
	hN = hM
fF:
	tc = *(*int32)(unsafe.Add(a, uint32(hL)))
	td = *(*int32)(unsafe.Add(a, uint32(hK+360)))
	aN = tc
	ao = td
	dK = hL
	ap = hN
	goto bs
fE:
	tb = *(*int32)(unsafe.Add(a, _consts[104]))
	hN = tb
	goto fF
bt:
	hO = 0
	tf = m.G1
	if tf == 2 {
		goto fG
	}
	bP = aN
	dL = ao
	dM = ap
	hP = hO
fH:
	to = m.G1
	if to == 2 {
		goto fI
	}
	hQ = hO
fJ:
	tv = m.G1
	if tv == 0 {
		goto fK
	}
	dN = hP
fL:
	tx = m.G1
	hR = 0
	if base.B2i32(tx == hR)|base.B2i32(hQ == hR) != 0 {
		goto fM
	}
	hS = bP
fN:
	tA = m.G1
	if tA == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	tK = m.G1
	if tK == 1 {
		d = aN
		e = aa
		f = ao
		g = dK
		h = ap
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 16
		goto a
	}
	aO = hT
	goto bu
fG:
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti - 16
	tj = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(tj)))
	tk = *(*int32)(unsafe.Add(a, uint32(bO)))
	tl = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = tk
	dL = tl
	dM = tm
	hP = tn
	goto fH
fP:
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = 0
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 4
	tG = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = dN
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 16
	hT = 0
	goto F
fI:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	hQ = tu
	goto fJ
fK:
	tw = *(*int32)(unsafe.Add(a, _consts[61]))
	dN = tw
	goto fL
fM:
	m.StepsLeft = b - 1
	ty = Fn7417(m, dN, bP, dL, dM)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		goto fP
	}
	hS = ty
	goto fN
fO:
	hT = hS
	goto F
bv:
	m.StepsLeft = b - 1
	tM = Fn7829(m, 16855613, 5)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		d = aN
		e = aa
		f = ao
		g = aO
		h = ap
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 17
		goto a
	}
	bR = tM
	goto bw
bx:
	tP = m.G1
	if tP == 2 {
		goto fQ
	}
	bS = aa
	dP = bR
	bT = aO
fR:
	tX = m.G1
	if tX == 2 {
		goto fS
	}
	dQ = 0
fT:
	t4 = m.G1
	hU = 0
	if base.B2i32(t4 == hU)|base.B2i32(dQ == hU) != 0 {
		goto fU
	}
fV:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(dQ == 1) != 0 {
		goto fW
	}
fX:
	t9 = m.G1
	if t9 == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	uj = m.G1
	if uj == 1 {
		d = bR
		e = aa
		f = ao
		g = aO
		h = ap
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 18
		goto a
	}
	hY = hX
	goto by
fQ:
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS - 12
	tT = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(tT)))
	tU = *(*int32)(unsafe.Add(a, uint32(dO)))
	tV = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	bS = tU
	dP = tV
	bT = tW
	goto fR
H:
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = hW
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 4
	uf = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bS
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = bT
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 12
	hX = 0
	goto G
fS:
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 - 4
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	dQ = t3
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn8389(m, bS)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		hW = 0
		goto H
	}
	goto fV
fW:
	m.StepsLeft = b - 1
	t7 = Fn8392(m, bS, dP, bT)
	a = m.M
	b = m.StepsLeft
	hV = 1
	t8 = m.G1
	if t8 == hV {
		hW = hV
		goto H
	}
	goto fX
fY:
	hX = bT
	goto G
bA:
	um = *(*int32)(unsafe.Add(a, _consts[105]))
	aR = um
	goto bB
bC:
	h0 = 0
	uo = m.G1
	if uo == 2 {
		goto fZ
	}
	dU = aR
	dV = aq
	h1 = h0
f0:
	uw = m.G1
	if uw == 2 {
		goto f1
	}
	dW = h0
f2:
	uD = m.G1
	if uD == 0 {
		goto f3
	}
	bU = dV
	bV = h1
f4:
	uG = m.G1
	h2 = 0
	if base.B2i32(uG == h2)|base.B2i32(dW == h2) != 0 {
		goto f5
	}
	h3 = bU
f6:
	uJ = m.G1
	if uJ != 0 {
		goto f7
	}
	bW = bV + 8
f8:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(dW == 1) != 0 {
		goto f9
	}
	h4 = bW
ga:
	uN = m.G1
	if uN == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	uX = m.G1
	if uX == 1 {
		d = aR
		e = dS
		f = aP
		g = aq
		h = aQ
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 19
		goto a
	}
	ar = h7
	goto bD
fZ:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 12
	us = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(us)))
	ut = *(*int32)(unsafe.Add(a, uint32(dT)))
	uu = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	uv = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dU = ut
	dV = uv
	h1 = uu
	goto f0
J:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = h6
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dU
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = bV
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 12
	h7 = 0
	goto I
f1:
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz - 4
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	dW = uC
	goto f2
f3:
	uE = m.G0
	aS = uE - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dV
	uF = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = uF
	bU = aS + 8
	bV = aS
	goto f4
f5:
	m.StepsLeft = b - 1
	uH = Fn7496(m, bU)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		h5 = bU
		h6 = 0
		goto J
	}
	h3 = uH
	goto f6
f7:
	bW = h3
	goto f8
f9:
	dX = 1
	m.StepsLeft = b - 1
	uL = Fn5978(m, dX, bW, dU)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == dX {
		h5 = bW
		h6 = dX
		goto J
	}
	h4 = uL
	goto ga
gb:
	m.G0 = bV + 16
	h7 = h4
	goto I
bE:
	m.StepsLeft = b - 1
	uZ = Fn7829(m, 16855613, 5)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		d = aR
		e = ar
		f = aP
		g = aq
		h = aQ
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 20
		goto a
	}
	bX = uZ
	goto bF
bG:
	h8 = 2
	u2 = m.G1
	if u2 == h8 {
		goto gc
	}
	bY = ar
	d0 = bX
	bZ = h8
gd:
	va = m.G1
	if va == 2 {
		goto ge
	}
	d1 = 0
gf:
	vh = m.G1
	h9 = 0
	if base.B2i32(vh == h9)|base.B2i32(d1 == h9) != 0 {
		goto gg
	}
gh:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(d1 == 1) != 0 {
		goto gi
	}
gj:
	vm = m.G1
	if vm == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vw = m.G1
	if vw == 1 {
		d = bX
		e = ar
		f = aP
		g = aq
		h = aQ
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 21
		goto a
	}
	id = ic
	goto bH
gc:
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 - 12
	u6 = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(u6)))
	u7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	u8 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	u9 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bY = u7
	d0 = u8
	bZ = u9
	goto gd
L:
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = ib
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 4
	vs = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bY
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = bZ
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 12
	ic = 0
	goto K
ge:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	d1 = vg
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn8389(m, bY)
	a = m.M
	b = m.StepsLeft
	vi = m.G1
	if vi == 1 {
		ib = 0
		goto L
	}
	goto gh
gi:
	m.StepsLeft = b - 1
	vk = Fn8392(m, bY, d0, bZ)
	a = m.M
	b = m.StepsLeft
	ia = 1
	vl = m.G1
	if vl == ia {
		ib = ia
		goto L
	}
	goto gj
gk:
	ic = bZ
	goto K
bJ:
	vz = *(*int32)(unsafe.Add(a, _consts[106]))
	b1 = vz
	goto bK
bL:
	ig = 0
	vB = m.G1
	if vB == 2 {
		goto gl
	}
	d7 = b1
	d8 = b0
	ih = ig
gm:
	vJ = m.G1
	if vJ == 2 {
		goto gn
	}
	d9 = ig
gp:
	vQ = m.G1
	if vQ == 0 {
		goto gq
	}
	b2 = d8
	b3 = ih
gr:
	vT = m.G1
	ii = 0
	if base.B2i32(vT == ii)|base.B2i32(d9 == ii) != 0 {
		goto gs
	}
	ij = b2
gt:
	vW = m.G1
	if vW != 0 {
		goto gu
	}
	b4 = b3 + 8
gv:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(d9 == 1) != 0 {
		goto gw
	}
	ik = b4
gx:
	v0 = m.G1
	if v0 == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	wa = m.G1
	if wa == 1 {
		d = b1
		e = d3
		f = d4
		g = b0
		h = d5
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 22
		goto a
	}
	ec = in
	goto bM
gl:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 12
	vF = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(vF)))
	vG = *(*int32)(unsafe.Add(a, uint32(d6)))
	vH = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	d7 = vG
	d8 = vI
	ih = vH
	goto gm
N:
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = im
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 4
	v6 = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = d7
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = b3
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 12
	in = 0
	goto M
gn:
	vK = m.G2
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = vM - 4
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	d9 = vP
	goto gp
gq:
	vR = m.G0
	aT = vR - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = d8
	vS = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = vS
	b2 = aT + 8
	b3 = aT
	goto gr
gs:
	m.StepsLeft = b - 1
	vU = Fn7496(m, b2)
	a = m.M
	b = m.StepsLeft
	vV = m.G1
	if vV == 1 {
		il = b2
		im = 0
		goto N
	}
	ij = vU
	goto gt
gu:
	b4 = ij
	goto gv
gw:
	ea = 1
	m.StepsLeft = b - 1
	vY = Fn5978(m, ea, b4, d7)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == ea {
		il = b4
		im = ea
		goto N
	}
	ik = vY
	goto gx
gy:
	m.G0 = b3 + 16
	in = ik
	goto M
bO:
	wd = *(*int32)(unsafe.Add(a, _consts[107]))
	b6 = wd
	goto bP
bQ:
	ip = 0
	wf = m.G1
	if wf == 2 {
		goto gz
	}
	eh = b6
	ei = b5
	iq = ip
gA:
	wn = m.G1
	if wn == 2 {
		goto gB
	}
	ej = ip
gC:
	wu = m.G1
	if wu == 0 {
		goto gD
	}
	b7 = ei
	b8 = iq
gE:
	wx = m.G1
	ir = 0
	if base.B2i32(wx == ir)|base.B2i32(ej == ir) != 0 {
		goto gF
	}
	is = b7
gG:
	wA = m.G1
	if wA != 0 {
		goto gH
	}
	b9 = b8 + 8
gI:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(ej == 1) != 0 {
		goto gJ
	}
	it = b9
gK:
	wE = m.G1
	if wE == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wO = m.G1
	if wO == 1 {
		d = b6
		e = ed
		f = ee
		g = b5
		h = ef
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 23
		goto a
	}
	em = iw
	goto bR
gz:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 12
	wj = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(wj)))
	wk = *(*int32)(unsafe.Add(a, uint32(eg)))
	wl = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = wk
	ei = wm
	iq = wl
	goto gA
P:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = iv
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(el))) = eh
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = b8
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 12
	iw = 0
	goto O
gB:
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq - 4
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	ej = wt
	goto gC
gD:
	wv = m.G0
	aU = wv - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ei
	ww = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = ww
	b7 = aU + 8
	b8 = aU
	goto gE
gF:
	m.StepsLeft = b - 1
	wy = Fn7496(m, b7)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		iu = b7
		iv = 0
		goto P
	}
	is = wy
	goto gG
gH:
	b9 = is
	goto gI
gJ:
	ek = 1
	m.StepsLeft = b - 1
	wC = Fn5978(m, ek, b9, eh)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == ek {
		iu = b9
		iv = ek
		goto P
	}
	it = wC
	goto gK
gL:
	m.G0 = b8 + 16
	iw = it
	goto O
bT:
	*(*int32)(unsafe.Add(a, uint32(y+72))) = B
	wR = int32(*(*int8)(unsafe.Add(a, uint32(B+477))))
	*(*uint8)(unsafe.Add(a, uint32(y+136))) = uint8(wR)
	en = *(*int32)(unsafe.Add(a, uint32(B+180)))
	ca = *(*int32)(unsafe.Add(a, uint32(B+176)))
	if en != ca {
		goto gM
	}
	iC = ca
gN:
	iD = *(*int32)(unsafe.Add(a, uint32(B+172)))
	m.StepsLeft = b - 1
	jf = Fn9479(m, iD, iC-iD)
	a = m.M
	b = m.StepsLeft
	wS = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, uint32(y+88))) = wS
	jg = 1
	if uint64(jf) <= uint64(jg) {
		goto gO
	}
	jh = jf
gP:
	*(*int64)(unsafe.Add(a, uint32(y+80))) = jh
	*(*int32)(unsafe.Add(a, uint32(y+92))) = B + 380
	wT = *(*int32)(unsafe.Add(a, uint32(B+452)))
	*(*int32)(unsafe.Add(a, uint32(y+96))) = wT
	eo = *(*int32)(unsafe.Add(a, uint32(B+372)))
	if eo == 0 {
		goto gQ
	}
	cb = eo << 2
	cc = y + 116
	ab = eo
	goto bU
gM:
	m.StepsLeft = b - 1
	iA = Fn9209(m, en, 10, ca-en)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto gR
	}
	iB = ca
gS:
	iC = iB
	goto gN
gR:
	iB = iA + 1
	goto gS
gO:
	jh = jg
	goto gP
gQ:
	iE = y + 116
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	eM = y
	eN = iE
	goto f
bV:
	m.StepsLeft = b - 1
	wV = Fn4485(m, cb)
	a = m.M
	b = m.StepsLeft
	wW = m.G1
	if wW == 1 {
		d = y
		e = cb
		f = cc
		g = B
		h = as
		i = ab
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 24
		goto a
	}
	ep = wV
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ep
	iF = 0
	goto bY
b0:
	iG = 0
	wZ = m.G1
	if wZ == 2 {
		goto gT
	}
	cd = B
	ce = au
gU:
	w6 = m.G1
	if w6 == 2 {
		goto gV
	}
	iI = iG
gW:
	xd = m.G1
	xe = m.G1
	if xe != 0 {
		goto gX
	}
	xf = *(*int32)(unsafe.Add(a, uint32(cd+372)))
	iJ = base.B2i32(uint32(ce) < uint32(xf))
gY:
	if iJ != 0 {
		goto gZ
	}
	iK = 1
g0:
	if iK != 0 {
		goto g1
	}
g2:
	xj = m.G1
	if xj == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xu = m.G1
	if xu == 1 {
		d = y
		e = at
		f = eq
		g = B
		h = as
		i = ab
		j = er
		k = au
		l = q
		n = r
		o = s
		p = 25
		goto a
	}
	cf = iN
	goto b1
gT:
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 - 8
	w3 = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(w3)))
	w4 = *(*int32)(unsafe.Add(a, uint32(iH)))
	w5 = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	cd = w4
	ce = w5
	goto gU
g4:
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = 0
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 4
	xq = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = cd
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = ce
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 8
	iN = 0
	goto Q
gV:
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 - 4
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	iI = xc
	goto gW
gX:
	iJ = iG
	goto gY
gZ:
	iK = xd
	goto g0
g1:
	xg = m.G1
	iL = 0
	if base.B2i32(xg == iL)|base.B2i32(iI == iL) != 0 {
		goto g5
	}
g6:
	xi = m.G1
	if xi == 0 {
		goto g7
	}
	goto g2
g5:
	m.StepsLeft = b - 1
	Fn9640(m, 16863173, 16906730, 375, 16799274)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		goto g4
	}
	goto g6
g7:
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	xk = *(*int32)(unsafe.Add(a, uint32(cd+368)))
	iN = xk + ce<<3
	goto Q
b2:
	xw = *(*int32)(unsafe.Add(a, uint32(cf)))
	xx = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	cg = xw
	aV = xx
	goto b3
b4:
	xz = m.G1
	if xz == 2 {
		goto g8
	}
	ch = cg
	et = aV
	eu = as
g9:
	xH = m.G1
	xI = m.G1
	if xI == 2 {
		goto ha
	}
	iO = 0
hb:
	if base.B2i32(xH == 0)|base.B2i32(iO == 0) != 0 {
		goto hc
	}
	iQ = ch
hd:
	xR = m.G1
	if xR == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x1 = m.G1
	if x1 == 1 {
		d = y
		e = at
		f = cg
		g = B
		h = as
		i = ab
		j = aV
		k = au
		l = q
		n = r
		o = s
		p = 26
		goto a
	}
	ew = iR
	goto b5
g8:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 12
	xD = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(xD)))
	xE = *(*int32)(unsafe.Add(a, uint32(es)))
	xF = *(*int32)(unsafe.Add(a, uint32(es)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(es)+8))
	ch = xE
	et = xF
	eu = xG
	goto g9
hf:
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = iP
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + 4
	xX = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ch
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = eu
	xY = m.G2
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = x0 + 12
	iR = 0
	goto R
ha:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 4
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	iO = xO
	goto hb
hc:
	iP = 0
	m.StepsLeft = b - 1
	xP = Fn7828(m, ch, et, eu, iP)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		goto hf
	}
	iQ = xP
	goto hd
he:
	iR = iQ
	goto R
b6:
	*(*int32)(unsafe.Add(a, uint32(at))) = ew
	iS = at + 4
	ci = au + 1
	iT = base.B2i32(ci != ab)
	if ci != ab {
		at = iS
		eq = iT
		er = aV
		au = ci
		goto bZ
	}
	ex = iS
	iU = iT
	iV = ci
	goto b7
b9:
	x5 = *(*int32)(unsafe.Add(a, _consts[23]))
	ck = x5
	goto ca
cb:
	iX = 0
	x7 = m.G1
	if x7 == 2 {
		goto hg
	}
	eF = ck
	eG = cj
	iY = iX
hh:
	yf = m.G1
	if yf == 2 {
		goto hi
	}
	eH = iX
hj:
	ym = m.G1
	if ym == 0 {
		goto hk
	}
	cl = eG
	cm = iY
hl:
	yp = m.G1
	iZ = 0
	if base.B2i32(yp == iZ)|base.B2i32(eH == iZ) != 0 {
		goto hm
	}
	i0 = cl
hn:
	ys = m.G1
	if ys != 0 {
		goto ho
	}
	cn = cm + 8
hp:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(eH == 1) != 0 {
		goto hq
	}
	i1 = cn
hr:
	yw = m.G1
	if yw == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	yG = m.G1
	if yG == 1 {
		d = ck
		e = ey
		f = ez
		g = cj
		h = eA
		i = eB
		j = eC
		k = eD
		l = q
		n = r
		o = s
		p = 27
		goto a
	}
	eK = i4
	goto cc
hg:
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya - 12
	yb = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = *(*int32)(unsafe.Add(a, uint32(eE)))
	yd = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	ye = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eF = yc
	eG = ye
	iY = yd
	goto hh
T:
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = i3
	yz = m.G2
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = yB + 4
	yC = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eF
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = cm
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF + 12
	i4 = 0
	goto S
hi:
	yg = m.G2
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = yi - 4
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	eH = yl
	goto hj
hk:
	yn = m.G0
	aW = yn - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = eG
	yo = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = yo
	cl = aW + 8
	cm = aW
	goto hl
hm:
	m.StepsLeft = b - 1
	yq = Fn7496(m, cl)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		i2 = cl
		i3 = 0
		goto T
	}
	i0 = yq
	goto hn
ho:
	cn = i0
	goto hp
hq:
	eI = 1
	m.StepsLeft = b - 1
	yu = Fn5978(m, eI, cn, eF)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == eI {
		i2 = cn
		i3 = eI
		goto T
	}
	i1 = yu
	goto hr
hs:
	m.G0 = cm + 16
	i4 = i1
	goto S
ce:
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3907(m, 16981021, C)
	a = m.M
	b = m.StepsLeft
	yK = m.G1
	if yK == 1 {
		d = eL
		e = co
		f = i5
		g = i6
		h = i7
		i = i8
		j = i9
		k = ja
		l = jb
		n = jc
		o = jd
		p = 28
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	yN = 1
	*(*uint8)(unsafe.Add(a, uint32(eM+152))) = uint8(yN)
	je = 2
	goto ck
cl:
	m.G0 = C - -64
	m.StepsLeft = b
	return U
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, gv, gw, gx, gy, gz, C, gA, gB, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, c, s, d, W, al, z, aa, dU, v, dV, t, u, gM int32
	var gN, gO, gP, gQ, gR, gS, e, gT, gU, dW, A, w, gV, gW, gX, aZ int32
	var gY, gZ, J, D, g0, g1, dX, co, g2, g3, g4, g5, g6, cp, g7, g8 int32
	var g9, am, dY, dZ, ha, hb, hc, hd, he, hf, hg, cq, hh, hi, hj, a0 int32
	var cr, hk, d0, hl, hm, aC, hn, ho, hp, d1, d2, hq, hr, d3, hs, d4 int32
	var d5, ht, d6, d7, hu, hv, hw, hx, hy, hz, cs, hA, hB, hC, d8, hD int32
	var ct, hE, cu, hF, hG, hH, hI, hJ, hK, d9, hL, a1, hM, hN, hO, hP int32
	var hQ, hR, hS, ea, hT, hU, eb, cv, hV, ec, hW, hX, ed, hY, hZ, h0 int32
	var h1, h2, h3, h4, ee, h5, h6, h7, ef, eg, h8, a2, h9, a3, cw, eh int32
	var a4, ia, ib, ei, ej, cx, a5, ic, ek, id, ie, ig, ih, ii, el, ij int32
	var cy, ik, il, im, in, io, ip, iq, cz, ir, em, is, it, a6, iu, iv int32
	var en, iw, eo, ix, ep, eq, iy, iz, iA, iB, iC, iD, er, iE, iF, iG int32
	var es, iH, cA, iI, et, cB, iJ, cC, a7, iK, cD, iL, iM, iN, iO, iP int32
	var cE, iQ, iR, iS, cF, eu, ev, iT, iU, iV, iW, iX, iY, iZ, ew, i0 int32
	var cG, i1, i2, i3, a8, cH, cI, i4, ex, i5, i6, a9, i7, i8, i9, ja int32
	var jb, jc, jd, je, cJ, jf, jg, jh, cK, ji, cL, jj, cM, ba, jk, jl int32
	var jm, jn, jo, jp, jq, jr, cN, js, jt, ju, jv, jw, jx, jy, ey, jz int32
	var cO, ez, bb, jA, eA, jB, jC, eB, jD, jE, jF, jG, jH, jI, eC, jJ int32
	var jK, jL, jM, jN, cP, jO, cQ, jP, cR, cS, jQ, cT, jR, jS, jT, jU int32
	var jV, cU, jW, jX, jY, cV, eD, eE, jZ, j0, j1, j2, j3, j4, j5, cW int32
	var j6, cX, j7, j8, j9, bc, bd, cY, ka, eF, kb, kc, aD, kd, ke, kf int32
	var eG, eH, kg, kh, eI, ki, kj, eJ, eK, kk, kl, km, kn, ko, kp, cZ int32
	var kq, kr, ks, eL, kt, eM, P, an, ku, eN, eO, c0, c1, kv, eP, eQ int32
	var kw, eR, x, aE, kx, eS, ab, Q, be, ky, kz, kA, X, kB, eT, kC int32
	var kD, kE, eU, kF, kG, c2, c3, kH, kI, ao, R, S, T, kJ, kK, aF int32
	var kL, eV, kM, c4, kN, kO, kP, kQ, kR, c5, kS, kT, kU, c6, eW, eX int32
	var kV, kW, kX, kY, kZ, k0, k1, c7, k2, c8, k3, k4, k5, bf, bg, c9 int32
	var k6, eY, k7, k8, aG, k9, la, lb, eZ, e0, lc, ld, e1, le, lf, e2 int32
	var e3, lg, lh, li, lj, lk, ll, da, lm, ln, lo, e4, lp, bh, lq, lr int32
	var ls, lt, lu, lv, lw, lx, bi, ly, lz, lA, lB, lC, lD, lE, lF, e5 int32
	var lG, lH, lI, lJ, lK, lL, lM, e6, lN, lO, lP, lQ, lR, e7, lS, G int32
	var lT, lU, lV, bj, bk, bl, lW, e8, lX, lY, aH, lZ, bm, e9, aI, bn int32
	var l7, db, bo, bp, bq, br, l8, l9, ma, dc, fa, dd, de, df, mb, bs int32
	var mc, md, me, bt, mf, mg, fb, bu, bv, bw, bx, by, mh, fc, mi, mj int32
	var ap, aq, bz, bA, bB, mk, fd, ml, mm, aJ, mn, fe, dg, ff, mo, mp int32
	var Y, bC, bD, dh, mq, fg, mr, ms, aK, mt, fh, fi, fj, mu, mv, bE int32
	var bF, bG, di, dj, mw, fk, mx, my, aL, mz, fl, fm, mA, K, E, ac int32
	var dk, ad, fn, fo, mB, mC, fp, mD, bH, bI, bJ, mE, fq, mF, mG, aM int32
	var mH, fr, fs, dl, ft, mI, ar, bK, bL, as, mJ, mK, fu, mL, mM, fv int32
	var bM, mN, fw, mO, mP, at, mQ, fx, fy, dm, fz, bN, mR, mS, mT, bO int32
	var mU, mV, fA, fB, fC, fD, dn, mW, mX, mY, bP, bQ, bR, mZ, fE, m0 int32
	var m1, au, m2, fF, fG, do, fH, L, H, dp, dq, bS, bT, bU, aN, aO int32
	var m3, bV, fI, m4, m5, fJ, bW, aP, dr, m6, m7, m8, I, m9, na, fK int32
	var fL, fM, ds, nb, fN, dt, du, dv, nc, nd, ne, dw, nf, fO, fP, ae int32
	var aQ, fQ, aR, fR, fS, ng, nh, fT, ni, av, bX, bY, nj, fU, nk, nl int32
	var aw, nm, fV, fW, dx, fX, bZ, b0, b1, nn, no, np, b2, nq, N, U int32
	var V, ax, fY, ay, b3, aS, aT, aU, nr, b4, ns, fZ, nt, nu, nv, f0 int32
	var nw, nx, f1, b5, b6, ny, f2, nz, nA, az, nB, f3, f4, dy, b7, dz int32
	var nC, nD, nE, b8, nF, nG, f5, dA, dB, b9, dC, dD, dE, dF, dG, dH int32
	var dI, nH, f6, f7, f8, f9, aV, ca, aW, dJ, ga, cb, cc, cd, gb, gc int32
	var nI, gd, nJ, ge, gf, ce, cf, cg, ch, nK, gg, nL, nM, aX, nN, dK int32
	var dL, nO, gh, nP, ci, cj, dM, gi, nQ, gj, nR, nS, ck, nT, gk, gl int32
	var nU, Z, nV, f, g, h, i, j, k, l, n, o, p, q, nW, nX int32
	var nY, nZ, n0, n1, F, n2, n3, n4 int32
	var n5, y, n6, gm, gn, gp, dN, aA, gq, cl, af, aY, n7, dO, dP, cm float64
	var cn, dQ, ag, dR, gr, O, B, ah, ai, aB, dS, dT, r float64
	var aj, gs, gt, gu int64
	_, _ = kh, ld
	ak = 0
	gv = m.G1
	if gv == 2 {
		goto v
	}
	c = l0
	s = l1
	d = l2
	W = l3
	al = l4
	z = l5
	aa = l6
	dU = ak
	v = ak
	dV = ak
	t = ak
	u = ak
	y = float64(0)
w:
	gM = m.G1
	if gM == 2 {
		goto x
	}
	e = ak
y:
	gT = m.G1
	if gT == 0 {
		goto z
	}
	A = dU
	w = dV
A:
	gV = m.G1
	if gV == 0 {
		goto B
	}
C:
	gW = m.G1
	if gW == 0 {
		goto D
	}
	aZ = al
E:
	gY = m.G1
	if gY == 0 {
		goto F
	}
	J = aZ
	D = aa
G:
	g0 = m.G1
	if g0 == 0 {
		goto H
	}
I:
	g1 = m.G1
	dX = 0
	if base.B2i32(g1 == dX)|base.B2i32(e == dX) != 0 {
		goto J
	}
	ct = J
K:
	hE = m.G1
	if hE == 0 {
		P = ct
		an = D
		ag = y
		goto c
	}
	cu = ct
L:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	a2 = cu
N:
	h9 = m.G1
	if h9 == 0 {
		goto O
	}
	cx = a2
	a5 = D
	aY = y
P:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	cA = cx
R:
	iI = m.G1
	if iI == 0 {
		P = cA
		an = a5
		ag = aY
		goto c
	}
	et = cA
	cB = a5
	dP = aY
S:
	iJ = m.G1
	if iJ == 0 {
		goto T
	}
	cC = et
	a7 = cB
	cm = dP
U:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	cL = cC
W:
	jj = m.G1
	if jj == 0 {
		P = cL
		an = a7
		ag = cm
		goto c
	}
	cM = cL
	ba = a7
	cn = cm
X:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	cQ = cM
Z:
	jP = m.G1
	if jP == 0 {
		P = cQ
		an = ba
		ag = cn
		goto c
	}
	cR = cQ
	cS = ba
	dQ = cn
aa:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	eM = cR
ac:
	P = eM
	an = cS
	ag = dQ
c:
	ku = m.G1
	if ku == 0 {
		goto ad
	}
	eO = an
ae:
	c0 = P
	c1 = eO
	dR = ag
af:
	kv = m.G1
	if kv == 0 {
		goto ag
	}
	eP = c0
	eQ = c1
	gr = dR
ah:
	kw = m.G1
	if kw != 0 {
		goto ai
	}
	eR = 6
aj:
	x = eR
	aE = eQ
	O = gr
e:
	kx = m.G1
	if kx == 0 {
		goto ak
	}
	ab = z
	Q = aE
	be = A
al:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	X = be
an:
	kB = m.G1
	if X != 0 {
		goto ao
	}
	eT = 1
ap:
	if eT == 0 {
		ao = x
		R = ab
		S = Q
		T = X
		B = O
		goto d
	}
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	eU = ab
ar:
	kF = m.G1
	if kF == 0 {
		goto as
	}
	c3 = eU
at:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
av:
	ao = x
	R = c3
	S = Q
	T = X
	B = O
d:
	kJ = m.G1
	if kJ == 0 {
		goto aw
	}
	aF = ao
ax:
	kL = m.G1
	if aF != 0 {
		goto ay
	}
	eV = 1
az:
	if eV != 0 {
		goto aA
	}
	dc = aF
	fa = R
	dd = S
	de = T
	df = v
aB:
	mb = m.G1
	if mb != 0 {
		goto aC
	}
	bs = 0
aD:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
	bt = dc
aF:
	mf = m.G1
	if mf == 0 {
		goto aG
	}
	fb = bt
aH:
	bu = fb
	bv = bs
	bw = dd
	bx = de
	by = df
f:
	mh = m.G1
	if mh == 0 {
		goto aI
	}
	ap = bu
	aq = bv
	bz = bw
	bA = bx
	bB = by
aJ:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
	aJ = bz
aL:
	mn = m.G1
	if mn == 0 {
		goto aM
	}
	Y = s
	bC = aJ
	bD = bA
	dh = bB
aN:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(e == 15) != 0 {
		goto aO
	}
	aK = bC
aP:
	mt = m.G1
	if mt == 0 {
		goto aQ
	}
	bE = d
	bF = ap
	bG = aK
	di = bD
	dj = dh
aR:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	aL = bE
aT:
	mz = m.G1
	if mz == 0 {
		goto aU
	}
	K = Y
	E = aL
	ac = bF
	dk = aq
	ad = bG
	fn = di
	fo = dj
	ah = B
aV:
	mB = m.G1
	if mB == 0 {
		goto aW
	}
	bH = dk
	bI = fn
	bJ = fo
aX:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(e == 17) != 0 {
		goto aY
	}
	aM = bI
aZ:
	mH = m.G1
	if mH == 0 {
		goto a0
	}
	ar = aM
	bK = bJ
	bL = t
	as = u
a1:
	mJ = m.G1
	if mJ == 0 {
		goto a2
	}
	bM = bH
a3:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(e == 18) != 0 {
		goto a4
	}
	at = bM
a5:
	mQ = m.G1
	if mQ == 0 {
		goto a6
	}
	bN = at
a7:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 19) != 0 {
		goto a8
	}
	bO = ar
a9:
	mU = m.G1
	if mU == 0 {
		goto ba
	}
	fA = bO
bb:
	fB = bN
	fC = fA
	fD = bK
	dn = bL
bc:
	mW = m.G1
	if mW == 0 {
		goto bd
	}
	bP = fB
	bQ = fC
	bR = fD
be:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(e == 20) != 0 {
		goto bf
	}
	au = bP
bg:
	m2 = m.G1
	if m2 == 0 {
		goto bh
	}
	L = K
	H = E
	dp = ac
	dq = au
	bS = ad
	bT = bQ
	bU = bR
	aN = dn
	aO = as
	ai = ah
bi:
	m3 = m.G1
	if m3 == 0 {
		goto bj
	}
	bW = dp
	aP = dq
	dr = bS
bk:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(e == 21) != 0 {
		goto bl
	}
	I = bW
bm:
	m9 = m.G1
	if m9 == 0 {
		goto bn
	}
	dt = dr
	du = bT
	dv = bU
bo:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(e == 22) != 0 {
		goto bp
	}
	dw = c
bq:
	nf = m.G1
	if nf == 0 {
		goto br
	}
	ae = dw
	aQ = I
	fQ = aP
	aR = dt
	fR = du
	fS = dv
bs:
	ng = m.G1
	if ng == 0 {
		goto bt
	}
	av = fQ
	bX = fR
	bY = fS
bu:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(e == 23) != 0 {
		goto bv
	}
	aw = bX
bw:
	nm = m.G1
	if nm == 0 {
		goto bx
	}
	bZ = bY
	b0 = aN
	b1 = aO
by:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(e == 24) != 0 {
		goto bz
	}
	b2 = aw
bA:
	nq = m.G1
	if nq == 0 {
		goto bB
	}
	N = ae
	U = L
	V = H
	ax = aQ
	fY = av
	ay = aR
	b3 = b2
	aS = bZ
	aT = b0
	aU = b1
	aB = ai
bC:
	nr = m.G1
	if nr != 0 {
		goto bD
	}
	b4 = 0
bE:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(e == 25) != 0 {
		goto bF
	}
bG:
	nu = m.G1
	if nu == 0 {
		goto bH
	}
	b5 = b4
	b6 = b3
bI:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(e == 26) != 0 {
		goto bJ
	}
	az = b5
bK:
	nB = m.G1
	if nB == 0 {
		goto bL
	}
	b7 = az
	dz = b6
bM:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(e == 27) != 0 {
		goto bN
	}
	b8 = dz
bO:
	nF = m.G1
	if nF == 0 {
		goto bP
	}
	f5 = b8
bQ:
	dA = N
	dB = U
	b9 = V
	dC = ax
	dD = b7
	dE = ay
	dF = f5
	dG = aS
	dH = aT
	dI = aU
	dS = aB
j:
	nH = m.G1
	if nH == 0 {
		goto bR
	}
	f7 = dD
	f8 = dF
	f9 = dG
bS:
	aV = dA
	ca = dB
	aW = b9
	dJ = dC
	ga = f7
	cb = dE
	cc = f8
	cd = f9
	gb = dH
	gc = dI
	dT = dS
bT:
	nI = m.G1
	if nI == 0 {
		goto bU
	}
	ce = dJ
	cf = ga
	cg = gb
	ch = gc
bV:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(e == 28) != 0 {
		goto bW
	}
	aX = ce
bX:
	nN = m.G1
	if nN == 0 {
		goto bY
	}
	ci = ca
	cj = aW
	dM = aX
	gi = cb
bZ:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(e == 29) != 0 {
		goto b0
	}
	ck = cj
b1:
	nT = m.G1
	if nT == 0 {
		goto b2
	}
b3:
	Z = cf
b:
	nV = m.G1
	if nV == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 56
	gz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	gB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gH = *(*int32)(unsafe.Add(a, uint32(C)+32))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+36))
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+40))
	gK = *(*int32)(unsafe.Add(a, uint32(C)+44))
	n5 = *(*float64)(unsafe.Add(a, uint32(C)+48))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = gA
	s = gL
	d = gB
	W = gC
	al = gD
	z = gE
	aa = gF
	dU = gG
	v = gH
	dV = gI
	t = gJ
	u = gK
	y = n5
	goto w
a:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = q
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = p
	*(*float64)(unsafe.Add(a, uint32(F)+48)) = r
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 56
	m.StepsLeft = b
	return 0
x:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	e = gS
	goto y
z:
	gU = m.G0
	dW = gU - 112
	m.G0 = dW
	A = al - 1
	w = dW
	goto A
B:
	switch A - 1 {
	case 0:
	case 1:
		N = c
		U = s
		V = d
		ax = al
		fY = z
		ay = aa
		b3 = A
		aS = v
		aT = t
		aU = u
		aB = y
		goto bC
	default:
		L = s
		H = d
		dp = al
		dq = z
		bS = aa
		bT = A
		bU = v
		aN = t
		aO = u
		ai = y
		goto bi
	}
	goto C
D:
	if aa != 0 {
		K = s
		E = d
		ac = al
		dk = z
		ad = aa
		fn = A
		fo = v
		ah = y
		goto aV
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = base.B2i32(gX == 10)
	goto E
F:
	if aZ != 0 {
		ao = aZ
		R = z
		S = aa
		T = A
		B = y
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 2
	D = int32(uint32(gZ)>>8)&127 - 59
	goto G
H:
	switch D {
	case 0:
	case 1:
		cu = J
		goto L
	default:
		c0 = J
		c1 = D
		dR = y
		goto af
	case 4:
		cR = J
		cS = D
		dQ = y
		goto aa
	case 36:
		x = J
		aE = D
		O = y
		goto e
	case 37:
		eP = J
		eQ = D
		gr = y
		goto ah
	case 38:
		et = J
		cB = D
		dP = y
		goto S
	case 42:
		cC = J
		a7 = D
		cm = y
		goto U
	case 50:
		cM = J
		ba = D
		cn = y
		goto X
	}
	goto I
J:
	co = 0
	g2 = m.G1
	if g2 == 2 {
		goto b5
	}
	am = d
	dY = co
	dZ = co
b6:
	ha = m.G1
	if ha == 2 {
		goto b7
	}
	cq = co
b8:
	hh = m.G1
	if hh == 0 {
		goto b9
	}
	a0 = dY
	cr = dZ
ca:
	hk = m.G1
	d0 = 0
	if base.B2i32(hk == d0)|base.B2i32(cq == d0) != 0 {
		goto cb
	}
	aC = a0
cc:
	hn = m.G1
	ho = m.G1
	if ho != 0 {
		goto cd
	}
	hp = *(*int32)(unsafe.Add(a, uint32(am+28)))
	d1 = base.B2i32(hp == 0)
ce:
	if d1 != 0 {
		goto cf
	}
	d2 = 1
cg:
	if d2 != 0 {
		goto ch
	}
	d5 = aC
ci:
	ht = m.G1
	if ht == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hD = m.G1
	if hD == 1 {
		f = c
		g = s
		h = d
		i = J
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = 0
		goto a
	}
	ct = d8
	goto K
b5:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 12
	g6 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	am = g7
	dY = g9
	dZ = g8
	goto b6
l:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = d7
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = am
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cr
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 12
	d8 = 0
	goto k
b7:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cq = hg
	goto b8
b9:
	hi = *(*int32)(unsafe.Add(a, uint32(am+32)))
	hj = *(*int32)(unsafe.Add(a, uint32(am+24)))
	a0 = hj
	cr = hi
	goto ca
cb:
	m.StepsLeft = b - 1
	hl = Fn3175(m, a0, cr)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		d6 = a0
		d7 = 0
		goto l
	}
	aC = hl
	goto cc
cd:
	d1 = am
	goto ce
cf:
	d2 = hn
	goto cg
ch:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(cq == 1) != 0 {
		goto ck
	}
	d4 = aC
cl:
	d5 = d4
	goto ci
ck:
	m.StepsLeft = b - 1
	hr = Fn7141(m, aC)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	hs = m.G1
	if hs == d3 {
		d6 = aC
		d7 = d3
		goto l
	}
	d4 = hr
	goto cl
cj:
	d8 = d5
	goto k
M:
	hG = m.G1
	if hG == 2 {
		goto cm
	}
	a1 = d
	gm = float64(0)
cn:
	hM = m.G1
	if hM == 2 {
		goto co
	}
	ea = 0
cp:
	hT = m.G1
	if hT == 0 {
		goto cq
	}
	cv = a1
	dN = gm
cr:
	hV = m.G1
	ec = 0
	if base.B2i32(hV == ec)|base.B2i32(ea == ec) != 0 {
		goto cs
	}
	ed = cv
ct:
	hY = m.G1
	if hY == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eg = 1
	h8 = m.G1
	if h8 == eg {
		f = c
		g = s
		h = d
		i = cu
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = eg
		goto a
	}
	a2 = ef
	goto N
cm:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 12
	hK = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(d9)))
	n6 = *(*float64)(unsafe.Add(a, uint32(d9)+4))
	a1 = hL
	gm = n6
	goto cn
cv:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cv
	*(*float64)(unsafe.Add(a, uint32(ee)+4)) = dN
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 12
	ef = 0
	goto m
co:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ea = hS
	goto cp
cq:
	hU = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	m.StepsLeft = b - 1
	gn = Fn8304(m, hU, 0)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if eb != 0 {
		goto cw
	}
	gp = gn
cx:
	cv = eb
	dN = gp
	goto cr
cw:
	gp = base.F64_neg(gn)
	goto cx
cs:
	m.StepsLeft = b - 1
	hW = Fn5779(m, dN)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cv
	}
	ed = hW
	goto ct
cu:
	ef = ed
	goto m
O:
	aA = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	a3 = w + 96
	aj = base.I64_reinterpret_f64(aA)
	cw = base.I32_wrap_i64(int64(uint64(aj)>>52)) & 2047
	eh = cw - 1023
	if 1075 <= uint32(cw) {
		goto cy
	}
	if uint32(cw) <= 1022 {
		goto cz
	}
	gs = base.I64_extend_i32_u(eh)
	if aj<<(uint(gs)%64)&4503599627370495 == 0 {
		goto cA
	}
	gt = int64(-4503599627370496) >> (uint(gs) % 64) & aj
	*(*int64)(unsafe.Add(a, uint32(a3))) = gt
	gq = base.F64_sub(aA, base.F64_reinterpret_i64(gt))
cB:
	cl = gq
g:
	a4 = base.F64_ne(cl, float64(0))
	if a4 != 0 {
		P = a2
		an = a4
		ag = y
		goto c
	}
	af = *(*float64)(unsafe.Add(a, uint32(w)+96))
	ia = base.B2i32(base.F64_lt(af, float64(1.073741824e+09)) == 0)
	if base.F64_lt(af, float64(1.073741824e+09)) == 0 {
		ej = ia
		goto n
	}
	ib = base.B2i32(base.F64_ge(af, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(af, float64(-1.073741824e+09)) == 0 {
		ej = ib
		goto n
	}
	ei = 1
	x = base.I32_trunc_sat_f64_s(af)<<(uint(ei)%32) | ei
	aE = a4
	O = af
	goto e
cy:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	if base.B2i32(eh == 1024)&base.B2i32(aj&4503599627370495 != 0) != 0 {
		gq = aA
		goto cB
	}
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
cz:
	*(*int64)(unsafe.Add(a, uint32(a3))) = aj & int64(-9223372036854775807-1)
	cl = aA
	goto g
cA:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
n:
	cx = ej
	a5 = a4
	aY = af
	goto P
Q:
	ek = 0
	id = m.G1
	if id == 2 {
		goto cC
	}
	dO = aY
	cy = ek
cD:
	ik = m.G1
	if ik == 2 {
		goto cE
	}
	cz = ek
cF:
	ir = m.G1
	em = 0
	if base.B2i32(ir == em)|base.B2i32(cz == em) != 0 {
		goto cG
	}
	a6 = cy
cH:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(cz == 1) != 0 {
		goto cI
	}
	eo = a6
cJ:
	ix = m.G1
	if ix == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iH = m.G1
	if iH == 1 {
		f = c
		g = s
		h = d
		i = cx
		j = z
		k = a5
		l = A
		n = v
		o = t
		p = u
		r = aY
		q = 2
		goto a
	}
	cA = es
	goto R
cC:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 12
	ii = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ii)))
	n7 = *(*float64)(unsafe.Add(a, uint32(el)))
	ij = *(*int32)(unsafe.Add(a, uint32(el)+8))
	dO = n7
	cy = ij
	goto cD
p:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = eq
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*float64)(unsafe.Add(a, uint32(er))) = dO
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = ep
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	es = 0
	goto o
cE:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cz = iq
	goto cF
cG:
	m.StepsLeft = b - 1
	is = Fn3194(m, dO)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ep = cy
		eq = 0
		goto p
	}
	a6 = is
	goto cH
cI:
	m.StepsLeft = b - 1
	iv = Fn3162(m, a6)
	a = m.M
	b = m.StepsLeft
	en = 1
	iw = m.G1
	if iw == en {
		ep = a6
		eq = en
		goto p
	}
	eo = iv
	goto cJ
cK:
	es = eo
	goto o
T:
	x = 0
	aE = cB
	O = dP
	goto e
V:
	cD = 0
	iL = m.G1
	if iL == 2 {
		goto cL
	}
	cF = d
	eu = cD
	ev = cD
cM:
	iT = m.G1
	if iT == 2 {
		goto cN
	}
	ew = cD
cO:
	i0 = m.G1
	if i0 == 0 {
		goto cP
	}
	a8 = cF
	cH = eu
	cI = ev
cQ:
	i4 = m.G1
	ex = 0
	if base.B2i32(i4 == ex)|base.B2i32(ew == ex) != 0 {
		goto cR
	}
	a9 = a8
cS:
	i7 = m.G1
	if i7 == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ji = m.G1
	if ji == 1 {
		f = c
		g = s
		h = d
		i = cC
		j = z
		k = a7
		l = A
		n = v
		o = t
		p = u
		r = cm
		q = 3
		goto a
	}
	cL = cK
	goto W
cL:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	iR = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	cF = iQ
	eu = iS
	ev = iR
	goto cM
cU:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a8
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cH
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 12
	cK = 0
	goto h
cN:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	ew = iZ
	goto cO
cP:
	cG = *(*int32)(unsafe.Add(a, uint32(cF+24)))
	i1 = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	i2 = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	a8 = i3
	cH = i2
	cI = i1
	goto cQ
cR:
	m.StepsLeft = b - 1
	i5 = Fn7827(m, cI, cH, a8)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cU
	}
	a9 = i5
	goto cS
cT:
	if a9&1 == 0 {
		m.StepsLeft = b - 1
		i8 = Fn7835(m, a9)
		a = m.M
		b = m.StepsLeft
		cK = i8
		goto h
	}
	cK = a9<<8 | 14
	goto h
Y:
	jl = m.G1
	if jl == 2 {
		goto cV
	}
	cN = d
cW:
	js = m.G1
	if js == 2 {
		goto cX
	}
	ey = 0
cY:
	jz = m.G1
	if jz == 0 {
		goto cZ
	}
	bb = cN
c0:
	jA = m.G1
	eA = 0
	if base.B2i32(jA == eA)|base.B2i32(ey == eA) != 0 {
		goto c1
	}
	eB = bb
c2:
	jD = m.G1
	if jD == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jO = m.G1
	if jO == 1 {
		f = c
		g = s
		h = d
		i = cM
		j = z
		k = ba
		l = A
		n = v
		o = t
		p = u
		r = cn
		q = 4
		goto a
	}
	cQ = cP
	goto Z
cV:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	cN = jr
	goto cW
c4:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = 0
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	eC = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + eC
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bb
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + eC
	cP = 0
	goto i
cX:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ey = jy
	goto cY
cZ:
	cO = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	if !(0 <= cO+1073741824) {
		bb = cO
		goto c0
	}
	ez = 1
	cP = cO<<(uint(ez)%32) | ez
	goto i
c1:
	m.StepsLeft = b - 1
	jB = Fn3164(m, bb)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto c4
	}
	eB = jB
	goto c2
c3:
	cP = eB
	goto i
ab:
	cT = 0
	jR = m.G1
	if jR == 2 {
		goto c5
	}
	cV = d
	eD = cT
	eE = cT
c6:
	jZ = m.G1
	if jZ == 2 {
		goto c7
	}
	cW = cT
c8:
	j6 = m.G1
	if j6 == 0 {
		goto c9
	}
	bc = cV
	bd = eD
	cY = eE
da:
	ka = m.G1
	eF = 0
	if base.B2i32(ka == eF)|base.B2i32(cW == eF) != 0 {
		goto db
	}
	aD = bc
dc:
	kd = m.G1
	ke = m.G1
	if ke != 0 {
		goto dd
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	eG = kf & 48
de:
	if eG != 0 {
		goto df
	}
	eH = 1
dg:
	if eH != 0 {
		goto dh
	}
di:
	kj = m.G1
	if kj == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kt = m.G1
	if kt == 1 {
		f = c
		g = s
		h = d
		i = cR
		j = z
		k = cS
		l = A
		n = v
		o = t
		p = u
		r = dQ
		q = 5
		goto a
	}
	eM = eL
	goto ac
c5:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 12
	jV = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(cU)))
	jX = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = jW
	eD = jY
	eE = jX
	goto c6
r:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = eK
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eJ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cY
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 12
	eL = 0
	goto q
c7:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	cW = j5
	goto c8
c9:
	cX = *(*int32)(unsafe.Add(a, uint32(cV+24)))
	j7 = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	bc = j9
	bd = j7
	cY = j8
	goto da
db:
	m.StepsLeft = b - 1
	kb = Fn7572(m, bd, cY, bc)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		eJ = bc
		eK = 0
		goto r
	}
	aD = kb
	goto dc
dd:
	eG = bd
	goto de
df:
	eH = kd
	goto dg
dh:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(cW == 1) != 0 {
		goto dk
	}
dl:
	goto di
dk:
	m.StepsLeft = b - 1
	kh = Fn7431(m, aD)
	a = m.M
	b = m.StepsLeft
	eI = 1
	ki = m.G1
	if ki == eI {
		eJ = aD
		eK = eI
		goto r
	}
	goto dl
dj:
	eL = aD
	goto q
ad:
	eN = base.B2i32(P != 10)
	if P != 10 {
		x = P
		aE = eN
		O = ag
		goto e
	}
	eO = eN
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = 10
	ao = c0
	R = z
	S = c1
	T = A
	B = dR
	goto d
ai:
	eR = eP
	goto aj
ak:
	eS = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = eS + 4
	Q = eS
	be = w + 108
	goto al
am:
	m.StepsLeft = b - 1
	kz = Fn7354(m, ab, x, be)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = be
		n = v
		o = t
		p = u
		r = O
		q = 6
		goto a
	}
	X = kz
	goto an
ao:
	eT = kB
	goto ap
aq:
	m.StepsLeft = b - 1
	kD = Fn7357(m, ab, x, W)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 7
		goto a
	}
	eU = kD
	goto ar
as:
	kG = base.B2i32(x == 0)
	if x == 0 {
		ao = x
		R = kG
		S = Q
		T = X
		B = O
		goto d
	}
	c2 = x & 3
	if c2 != 0 {
		ao = x
		R = c2
		S = Q
		T = X
		B = O
		goto d
	}
	c3 = c2
	goto at
au:
	m.StepsLeft = b - 1
	Fn4361(m, Q, x)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = c
		g = s
		h = d
		i = x
		j = c3
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 8
		goto a
	}
	goto av
aw:
	kK = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.B2i32(kK&32512 != 16128)
	goto ax
ay:
	eV = kL
	goto az
aA:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 9) != 0 {
		goto dm
	}
	bh = aF
dn:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(e == 10) != 0 {
		goto do
	}
	G = R
dp:
	lT = m.G1
	if lT == 0 {
		goto dq
	}
	bj = bh
	bk = S
	bl = T
dr:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(e == 11) != 0 {
		goto ds
	}
	aH = bj
dt:
	lZ = m.G1
	if lZ == 0 {
		goto du
	}
	bo = aH
	bp = bk
	bq = bl
	br = v
dv:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(e == 12) != 0 {
		goto dw
	}
dx:
	ma = m.G1
	if ma == 0 {
		bu = bo
		bv = G
		bw = bp
		bx = bq
		by = br
		goto f
	}
	dc = bo
	fa = G
	dd = bp
	de = bq
	df = br
	goto aB
dm:
	c4 = 0
	kN = m.G1
	if kN == 2 {
		goto dy
	}
	c6 = d
	eW = c4
	eX = c4
dz:
	kV = m.G1
	if kV == 2 {
		goto dA
	}
	c7 = c4
dB:
	k2 = m.G1
	if k2 == 0 {
		goto dC
	}
	bf = c6
	bg = eW
	c9 = eX
dD:
	k6 = m.G1
	eY = 0
	if base.B2i32(k6 == eY)|base.B2i32(c7 == eY) != 0 {
		goto dE
	}
	aG = bf
dF:
	k9 = m.G1
	la = m.G1
	if la != 0 {
		goto dG
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	eZ = lb & 48
dH:
	if eZ != 0 {
		goto dI
	}
	e0 = 1
dJ:
	if e0 != 0 {
		goto dK
	}
dL:
	lf = m.G1
	if lf == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lp = m.G1
	if lp == 1 {
		f = c
		g = s
		h = d
		i = aF
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 9
		goto a
	}
	bh = e4
	goto dn
dy:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(c5)))
	kT = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = kS
	eW = kU
	eX = kT
	goto dz
t:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = e3
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(da))) = e2
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 12
	e4 = 0
	goto s
dA:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	c7 = k1
	goto dB
dC:
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	k3 = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	k4 = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	k5 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	bf = k5
	bg = k3
	c9 = k4
	goto dD
dE:
	m.StepsLeft = b - 1
	k7 = Fn7572(m, bg, c9, bf)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		e2 = bf
		e3 = 0
		goto t
	}
	aG = k7
	goto dF
dG:
	eZ = bg
	goto dH
dI:
	e0 = k9
	goto dJ
dK:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c7 == 1) != 0 {
		goto dN
	}
dO:
	goto dL
dN:
	m.StepsLeft = b - 1
	ld = Fn7431(m, aG)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	le = m.G1
	if le == e1 {
		e2 = aG
		e3 = e1
		goto t
	}
	goto dO
dM:
	e4 = aG
	goto s
do:
	lr = m.G1
	if lr == 2 {
		goto dP
	}
	bi = bh
dQ:
	ly = m.G1
	lz = m.G1
	if lz == 2 {
		goto dR
	}
	e5 = 0
dS:
	if base.B2i32(ly == 0)|base.B2i32(e5 == 0) != 0 {
		goto dT
	}
dU:
	lH = m.G1
	if lH == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lS = m.G1
	if lS == 1 {
		f = c
		g = s
		h = d
		i = bh
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 10
		goto a
	}
	G = e7
	goto dp
dP:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	bi = lx
	goto dQ
dW:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = 0
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	e6 = 4
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + e6
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = bi
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + e6
	e7 = 0
	goto u
dR:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	e5 = lF
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn6521(m, bi)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto dW
	}
	goto dU
dV:
	e7 = bi
	goto u
dq:
	lU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	lV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = G
	bj = lU
	bk = lV >> 15
	bl = w + 80
	goto dr
ds:
	e8 = 1
	m.StepsLeft = b - 1
	lX = Fn5308(m, c, bk, bj, 7, e8, bl)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == e8 {
		f = c
		g = s
		h = d
		i = bj
		j = G
		k = bk
		l = bl
		n = v
		o = t
		p = u
		r = B
		q = 11
		goto a
	}
	aH = lX
	goto dt
du:
	bm = aH + 8
	e9 = s + 12
	aI = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	*(*int32)(unsafe.Add(a, uint32(e9))) = aH
	bn = aI + 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = aH
	l7 = base.B2i32(G == 0)
	if G == 0 {
		bu = l7
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	db = G & 3
	if db != 0 {
		bu = db
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	bo = db
	bp = bn
	bq = aI
	br = bm
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4361(m, c, G)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		f = c
		g = s
		h = d
		i = bo
		j = G
		k = bp
		l = bq
		n = br
		o = t
		p = u
		r = B
		q = 12
		goto a
	}
	goto dx
aC:
	bs = fa
	goto aD
aE:
	m.StepsLeft = b - 1
	md = Fn5312(m, c, s, d, 0)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		f = c
		g = s
		h = d
		i = dc
		j = bs
		k = dd
		l = de
		n = df
		o = t
		p = u
		r = B
		q = 13
		goto a
	}
	bt = md
	goto aF
aG:
	mg = base.B2i32(bt == 0)
	if bt == 0 {
		Z = bs
		goto b
	}
	fb = mg
	goto aH
aI:
	fc = d + 20
	mi = *(*int32)(unsafe.Add(a, uint32(fc)))
	mj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 3
	ap = fc
	aq = 1
	bz = mi
	bA = mj >> 15
	bB = w - -64
	goto aJ
aK:
	fd = 1
	m.StepsLeft = b - 1
	ml = Fn5308(m, c, bA, bz, 59, fd, bB)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == fd {
		f = c
		g = s
		h = d
		i = ap
		j = aq
		k = bz
		l = bA
		n = bB
		o = t
		p = u
		r = B
		q = 14
		goto a
	}
	aJ = ml
	goto aL
aM:
	fe = aJ + 8
	dg = s + 12
	ff = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ff+4))) = aJ
	mo = *(*int32)(unsafe.Add(a, uint32(ap)))
	mp = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = dg
	bC = mp >> 15
	bD = mo
	dh = fe
	goto aN
aO:
	fg = 0
	m.StepsLeft = b - 1
	mr = Fn5346(m, c, bC, bD, 141, 3, fg, 9, fg)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		f = c
		g = Y
		h = d
		i = ap
		j = aq
		k = bC
		l = bD
		n = dh
		o = t
		p = u
		r = B
		q = 15
		goto a
	}
	aK = mr
	goto aP
aQ:
	fh = aK + 8
	fi = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	fj = fi + 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = aK
	mu = *(*int32)(unsafe.Add(a, uint32(d)))
	mv = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = W
	bE = mu >> 15
	bF = mv
	bG = w + 48
	di = fj
	dj = fh
	goto aR
aS:
	fk = 1
	m.StepsLeft = b - 1
	mx = Fn5308(m, c, bE, bF, 21, fk, bG)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == fk {
		f = c
		g = Y
		h = bE
		i = bF
		j = aq
		k = bG
		l = di
		n = dj
		o = t
		p = u
		r = B
		q = 16
		goto a
	}
	aL = mx
	goto aT
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = fl
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
	*(*int32)(unsafe.Add(a, uint32(fl+4))) = aL
	fm = W + 28
	mA = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = mA + 1
	Z = aq
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dk))) = 10
	if E != 0 {
		goto dX
	}
	fp = -1
dY:
	mD = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bH = 0
	bI = fp
	bJ = mD
	goto aX
dX:
	mC = *(*int32)(unsafe.Add(a, uint32(E)))
	fp = mC >> 15
	goto dY
aY:
	fq = 0
	m.StepsLeft = b - 1
	mF = Fn5305(m, c, bI, bJ, 18, fq, fq)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bH
		k = ad
		l = bI
		n = bJ
		o = t
		p = u
		r = ah
		q = 17
		goto a
	}
	aM = mF
	goto aZ
a0:
	fr = aM + 8
	fs = K + 12
	dl = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = dl
	*(*int32)(unsafe.Add(a, uint32(fs))) = aM
	ft = dl + 4
	*(*int32)(unsafe.Add(a, uint32(ft))) = aM
	mI = *(*int32)(unsafe.Add(a, uint32(E+24)))
	ar = mI
	bK = ft
	bL = dl
	as = fr
	goto a1
a2:
	if ar != 0 {
		bN = bH
		goto a7
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(mK - -64)))
	if fu != 0 {
		goto dZ
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL+36)))
	fv = mM
d0:
	bM = fv
	goto a3
dZ:
	fv = fu
	goto d0
a4:
	fw = 0
	m.StepsLeft = b - 1
	mO = Fn5305(m, c, bM, -1, 14, fw, fw)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bM
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 18
		goto a
	}
	at = mO
	goto a5
a6:
	fx = at + 8
	fy = K + 12
	dm = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = dm
	*(*int32)(unsafe.Add(a, uint32(fy))) = at
	fz = dm + 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = at
	fB = at
	fC = fz
	fD = dm
	dn = fx
	goto bc
a8:
	m.StepsLeft = b - 1
	mS = Fn5312(m, c, K, ar, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bN
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 19
		goto a
	}
	bO = mS
	goto a9
ba:
	mV = base.B2i32(bO == 0)
	if bO == 0 {
		Z = bN
		goto b
	}
	fA = mV
	goto bb
bd:
	mX = *(*int32)(unsafe.Add(a, uint32(E+20)))
	mY = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	bP = mX
	bQ = mY >> 15
	bR = w + 32
	goto be
bf:
	fE = 1
	m.StepsLeft = b - 1
	m0 = Fn5308(m, c, bQ, bP, 53, fE, bR)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == fE {
		f = c
		g = K
		h = E
		i = ac
		j = bP
		k = ad
		l = bQ
		n = bR
		o = dn
		p = as
		r = ah
		q = 20
		goto a
	}
	au = m0
	goto bg
bh:
	fF = au + 8
	fG = K + 12
	do = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = do
	*(*int32)(unsafe.Add(a, uint32(fG))) = au
	fH = do + 4
	*(*int32)(unsafe.Add(a, uint32(fH))) = au
	dA = c
	dB = K
	b9 = E
	dC = ac
	dD = au
	dE = ad
	dF = fH
	dG = do
	dH = fF
	dI = as
	dS = ah
	goto j
bj:
	if bS != 0 {
		ae = c
		aQ = dp
		fQ = dq
		aR = bS
		fR = bT
		fS = bU
		goto bs
	}
	bV = 0
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m4 = base.B2i32(fI&16 == bV)
	if fI&16 == bV {
		goto d1
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fJ = m5
d2:
	bW = fJ + 44
	aP = bV
	dr = m4
	goto bk
d1:
	fJ = bV
	goto d2
bl:
	m.StepsLeft = b - 1
	m7 = Fn5309(m, bW, 36)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		f = c
		g = L
		h = H
		i = bW
		j = aP
		k = dr
		l = bT
		n = bU
		o = aN
		p = aO
		r = ai
		q = 21
		goto a
	}
	I = m7
	goto bm
bn:
	*(*int64)(unsafe.Add(a, uint32(I))) = 1
	na = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fK = na + 68
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM
	gu = 4294967295
	*(*int64)(unsafe.Add(a, uint32(I+24))) = gu
	*(*int64)(unsafe.Add(a, uint32(I+16))) = gu
	*(*int32)(unsafe.Add(a, uint32(I+12))) = fL
	ds = I + 32
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	fN = nb & 192
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(fN)
	dt = ds
	du = fN
	dv = fM
	goto bo
bp:
	m.StepsLeft = b - 1
	nd = Fn5414(m, c, L, H, W, I)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		f = c
		g = L
		h = H
		i = I
		j = aP
		k = dt
		l = du
		n = dv
		o = aN
		p = aO
		r = ai
		q = 22
		goto a
	}
	dw = nd
	goto bq
br:
	if dw == 0 {
		Z = aP
		goto b
	}
	fO = L + 12
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = fP
	*(*int32)(unsafe.Add(a, uint32(fO))) = I
	*(*int32)(unsafe.Add(a, uint32(fP+4))) = I
	Z = 1
	goto b
bt:
	if H != 0 {
		goto d3
	}
	fT = -1
d4:
	ni = *(*int32)(unsafe.Add(a, uint32(H+20)))
	av = 0
	bX = fT
	bY = ni
	goto bu
d3:
	nh = *(*int32)(unsafe.Add(a, uint32(H)))
	fT = nh >> 15
	goto d4
bv:
	fU = 0
	m.StepsLeft = b - 1
	nk = Fn5305(m, ae, bX, bY, 14, fU, fU)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = bX
		n = bY
		o = aN
		p = aO
		r = ai
		q = 23
		goto a
	}
	aw = nk
	goto bw
bx:
	fV = aw + 8
	fW = L + 12
	dx = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = dx
	*(*int32)(unsafe.Add(a, uint32(fW))) = aw
	fX = dx + 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = aw
	bZ = fX
	b0 = dx
	b1 = fV
	goto by
bz:
	m.StepsLeft = b - 1
	no = Fn5312(m, ae, L, H, 0)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = aw
		n = bZ
		o = b0
		p = b1
		r = ai
		q = 24
		goto a
	}
	b2 = no
	goto bA
bB:
	if b2 != 0 {
		dA = ae
		dB = L
		b9 = H
		dC = aQ
		dD = av
		dE = aR
		dF = b2
		dG = bZ
		dH = b0
		dI = b1
		dS = ai
		goto j
	}
	Z = av
	goto b
bD:
	b4 = fY
	goto bE
bF:
	fZ = 1
	m.StepsLeft = b - 1
	Fn5314(m, N, U, V, fZ, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == fZ {
		f = N
		g = U
		h = V
		i = ax
		j = b4
		k = ay
		l = b3
		n = aS
		o = aT
		p = aU
		r = aB
		q = 25
		goto a
	}
	goto bG
bH:
	if V != 0 {
		b7 = b4
		dz = b3
		goto bM
	}
	nv = *(*int32)(unsafe.Add(a, uint32(N+8)))
	f0 = *(*int32)(unsafe.Add(a, uint32(nv - -64)))
	if f0 != 0 {
		goto d5
	}
	nw = *(*int32)(unsafe.Add(a, uint32(N+4)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+36)))
	f1 = nx
d6:
	b5 = f1
	b6 = -1
	goto bI
d5:
	f1 = f0
	goto d6
bJ:
	f2 = 0
	m.StepsLeft = b - 1
	nz = Fn5305(m, N, b5, -1, 14, f2, f2)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b5
		k = ay
		l = b6
		n = aS
		o = aT
		p = aU
		r = aB
		q = 26
		goto a
	}
	az = nz
	goto bK
bL:
	f3 = az + 8
	f4 = U + 12
	dy = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = dy
	*(*int32)(unsafe.Add(a, uint32(f4))) = az
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = az
	aV = N
	ca = U
	aW = V
	dJ = ax
	ga = az
	cb = ay
	cc = b6
	cd = 1
	gb = dy
	gc = f3
	dT = aB
	goto bT
bN:
	m.StepsLeft = b - 1
	nD = Fn5312(m, N, U, V, 0)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b7
		k = ay
		l = dz
		n = aS
		o = aT
		p = aU
		r = aB
		q = 27
		goto a
	}
	b8 = nD
	goto bO
bP:
	nG = base.B2i32(b8 == 0)
	if b8 == 0 {
		Z = b7
		goto b
	}
	f5 = nG
	goto bQ
bR:
	f6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	f7 = f6
	f8 = f6 >> 15
	f9 = 0
	goto bS
bU:
	gd = aW + 20
	nJ = *(*int32)(unsafe.Add(a, uint32(gd)))
	if cb != 0 {
		goto d7
	}
	ge = 0
d8:
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = (ge|dJ)<<(uint(gf)%32) | gf
	ce = w + 16
	cf = 1
	cg = gd
	ch = nJ
	goto bV
d7:
	ge = 4
	goto d8
bW:
	gg = 1
	m.StepsLeft = b - 1
	nL = Fn5308(m, aV, cc, ch, 64, gg, ce)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == gg {
		f = aV
		g = ca
		h = aW
		i = ce
		j = cf
		k = cb
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 28
		goto a
	}
	aX = nL
	goto bX
bY:
	dK = ca + 12
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(dK))) = aX
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = aX
	if cd == 0 {
		goto d9
	}
	gh = -1
ea:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	ci = dK
	cj = nP
	dM = gh
	gi = dL
	goto bZ
d9:
	nO = *(*int32)(unsafe.Add(a, uint32(aW)))
	gh = nO >> 15
	goto ea
b0:
	gj = 1
	m.StepsLeft = b - 1
	nR = Fn5308(m, aV, dM, cj, 21, gj, w)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == gj {
		f = aV
		g = ci
		h = cj
		i = dM
		j = cf
		k = gi
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 29
		goto a
	}
	ck = nR
	goto b1
b2:
	gk = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ck+8))) = gk
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	*(*int32)(unsafe.Add(a, uint32(gk+4))) = ck
	gl = W + 28
	nU = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = nU + 1
	goto b3
b4:
	m.G0 = w + 112
	m.StepsLeft = b
	return Z
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, gR, gS, gT, gU, gV, ag, gW, gX, gY, gZ, g0, g1, g2, aa, ap int32
	var ah, dL, dM, dN, dO, g3, g4, g5, g6, g7, g8, g9, aq, ha, hb, bX int32
	var hc, hd, he, ar, as, at, au, hf, dP, hg, hh, hi, hj, hk, i, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, aO, ab, av, a9 int32
	var ba, I, dQ, dR, L, bb, bc, bd, be, hy, hz, hA, hB, hC, hD, hE int32
	var j, hF, hG, dS, c, aP, hH, dT, bY, hI, hJ, hK, hL, hM, aw, hN int32
	var hO, hP, hQ, hR, hS, ai, bf, bZ, b0, dU, dV, hT, hU, hV, hW, hX int32
	var hY, hZ, dW, h0, h1, dX, bg, u, h2, dY, dZ, h3, d0, b1, b2, b3 int32
	var h4, d1, h5, h6, b4, h7, h8, h9, b5, ia, ib, ic, id, ie, ig, ih int32
	var ax, ii, ij, ik, d2, il, aQ, im, d3, b6, b7, in, d4, b8, io, ip int32
	var d5, iq, b9, ir, ca, cb, is, d6, d7, e, f, g, k, cc, W, J int32
	var bh, bi, ac, it, iu, iv, cd, iw, bj, ix, ce, iy, bk, bl, bm, iz int32
	var d8, iA, iB, iC, d9, iD, iE, ea, N, aR, iF, eb, iG, cf, cg, ch int32
	var ec, ed, ci, ee, ef, cj, ck, cl, cm, eg, cn, eh, O, P, iH, ei int32
	var iI, ej, iJ, ek, iK, el, iL, em, iM, en, iN, eo, ep, aS, eq, er int32
	var co, iO, es, cp, aj, ay, et, aT, eu, iP, iQ, bn, aU, X, iR, cq int32
	var iS, iT, iU, iV, iW, az, iX, iY, iZ, i0, i1, i2, ak, bo, cr, bp int32
	var ev, ew, i3, i4, i5, i6, i7, i8, i9, ex, ja, jb, ey, bq, l, jc int32
	var ez, eA, jd, eB, cs, ct, cu, je, eC, jf, jg, cv, jh, ji, jj, cw int32
	var jk, jl, jm, jn, jo, jp, jq, aA, jr, js, jt, eD, ju, eE, jv, br int32
	var jw, jx, jy, ad, jz, eF, cx, cy, eG, jA, cz, eH, eI, eJ, eK, cA int32
	var jB, Q, R, jC, eL, jD, eM, jE, eN, jF, eO, jG, eP, jH, eQ, jI int32
	var eR, cB, jJ, eS, eT, jK, bs, bt, eU, eV, eW, eX, aB, aC, eY, aV int32
	var n, jL, eZ, aD, bu, jM, cC, jN, e0, e1, cD, e2, jO, bv, aE, al int32
	var bw, bx, jP, e3, jQ, jR, jS, e4, Y, jT, e5, e6, cE, cF, e7, cG int32
	var e8, e9, fa, cH, cI, cJ, cK, fb, S, T, jU, fc, jV, fd, jW, fe int32
	var jX, ff, jY, fg, jZ, fh, j0, fi, fj, aW, fk, fl, cL, j1, fm, aX int32
	var by, fn, cM, j2, j3, fo, bz, v, w, fp, ae, j4, j5, aY, j6, fq int32
	var j7, j8, cN, j9, ka, kb, bA, aZ, kc, kd, ke, cO, kf, bB, kg, kh int32
	var ki, bC, a0, kj, kk, kl, bD, km, kn, fr, fs, bE, ko, kp, bF, kq int32
	var cP, kr, ks, kt, ku, kv, aF, kw, kx, ky, kz, kA, kB, am, bG, cQ int32
	var bH, ft, fu, kC, kD, kE, kF, kG, kH, kI, fv, kJ, kK, fw, bI, o int32
	var kL, fx, fy, kM, fz, cR, cS, cT, kN, fA, kO, kP, cU, kQ, kR, kS int32
	var cV, kT, kU, kV, kW, kX, kY, kZ, aG, k0, k1, k2, fB, k3, fC, k4 int32
	var cW, aH, k5, k6, k7, Z, k8, fD, cX, cY, fE, fF, cZ, fG, fH, fI int32
	var fJ, c0, fK, k9, c1, U, V, la, fL, lb, fM, lc, fN, ld, fO, le int32
	var fP, lf, fQ, lg, fR, fS, c2, lh, fT, fU, li, bJ, c3, lj, lk, fV int32
	var c4, fW, fX, fY, ll, fZ, h, d, p, q, r, lm, ln, f0, lo, lp int32
	var f1, f2, f3, f4, f5, f6, f7, f8, lq, x, y, z, A, B, C, D int32
	var E, F, G, H, lr, ls, lt, lu, lv, lw, s, lx, ly, lz, c5, c6 int32
	var c7, c8, f9, c9, da, db, lA, a1, ga, gb, gc, gd, bK, ge, gf, lB int32
	var lC, lD, lE, dc, dd, de, lF, df, lG, lH, lI, lJ, lK, aI, lL, lM int32
	var lN, lO, lP, lQ, aJ, gg, aK, an, a2, bL, lR, lS, lT, lU, lV, lW int32
	var lX, bM, lY, lZ, bN, K, l3, gh, l4, l5, gi, bO, l6, l7, l8, l9 int32
	var ma, a3, mb, mc, md, me, mf, a4, aL, gj, gk, dg, mg, mh, mi, mj int32
	var mk, ml, mm, bP, mn, mo, gl, mp, mq, dh, af, mr, bQ, ms, gm, mt int32
	var mu, bR, mv, mw, bS, mx, my, gn, mz, di, mA, mB, mC, dj, dk, dl int32
	var mD, gp, mE, mF, mG, dm, dn, do, dp, dq, mH, mI, mJ, mK, mL, mM int32
	var a5, mN, mO, mP, mQ, mR, mS, bT, mT, dr, mU, mV, mW, mX, mY, a6 int32
	var mZ, m0, m1, m2, m3, bU, bV, bW, a7, gq, m4, m5, m6, m7, m8, m9 int32
	var na, ds, nb, nc, gr, nd, ne, aM, gs, nf, ng, gt, gu, nh, ni, dt int32
	var nj, nk, nl, du, dv, dw, nm, dx, nn, no, np, gv, gw, gx, gy, gz int32
	var nq, nr, ns, nt, nu, nv, a8, nw, nx, ny, gA, nz, nA, gB, nB, nC int32
	var gC, gD, gE, gF, nD, dy, nE, dz, gG, nF, dA, dB, dC, dD, dE, nG int32
	var nH, nI, nJ, nK, gH, nL, nM, nN, dF, dG, dH, dI, dJ, dK, nO, nP int32
	var nQ, nR, nS, nT, aN, nU, nV, nW, gI, nX, nY, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, nZ, n0, n1, n2, n3, n4, ao, n5, n6, n7 int32
	_, _, _ = mE, nn, nH
	t = 0
	gR = m.G1
	if gR == 2 {
		goto v
	}
	aa = l0
	ap = l1
	ah = l2
	dL = t
	dM = t
	dN = t
	dO = t
w:
	g3 = m.G1
	if g3 == 2 {
		goto x
	}
	aq = t
y:
	ha = m.G1
	if ha == 0 {
		goto z
	}
	ar = dL
	as = dM
	at = dN
	au = dO
A:
	hf = m.G1
	dP = 0
	if base.B2i32(hf == dP)|base.B2i32(aq == dP) != 0 {
		goto B
	}
	a1 = aa
	ga = ap
	gb = ah
	gc = ar
	gd = aq
	bK = as
	ge = at
	gf = au
C:
	lB = m.G1
	if lB == 0 {
		goto D
	}
	dc = a1
	dd = ga
	de = gb
E:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(gd == 1) != 0 {
		goto F
	}
G:
	nY = m.G1
	if nY == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
v:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 28
	gV = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(ag)))
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	aa = gW
	ap = gX
	ah = gY
	dL = g2
	dM = gZ
	dN = g0
	dO = g1
	goto w
f:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = gQ
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = gJ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = gO
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = gP
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = gM
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 28
	m.StepsLeft = b
	return
x:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	aq = g9
	goto y
z:
	hb = m.G0
	bX = hb - 272
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+268)) = ah
	hc = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	hd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	he = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	ar = he
	as = bX
	at = hd
	au = hc
	goto A
B:
	hg = m.G1
	if hg == 2 {
		goto J
	}
	aO = 256
	ab = as
	av = au
	a9 = ap
	ba = ah
	I = at
	dQ = t
	dR = t
	L = ar
	bb = t
	bc = t
	bd = t
	be = t
K:
	hy = m.G1
	if hy == 2 {
		goto L
	}
	j = t
M:
	hF = m.G1
	if hF == 0 {
		goto N
	}
	c = dQ
	aP = dR
O:
	hH = m.G1
	dT = 0
	if base.B2i32(hH == dT)|base.B2i32(j == dT) != 0 {
		goto P
	}
	aQ = ba
Q:
	im = m.G1
	if im == 0 {
		goto R
	}
	b6 = aO
	b7 = a9
S:
	in = m.G1
	if in == 0 {
		goto T
	}
	b8 = b6
U:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(j == 1) != 0 {
		goto V
	}
	b9 = b8
W:
	ir = m.G1
	if ir == 0 {
		goto X
	}
	ca = b9
	cb = ab
Y:
	is = m.G1
	if is == 0 {
		goto Z
	}
	d7 = ca
	e = bb
	f = bc
	g = bd
	k = be
aa:
	cc = d7
	W = cb
	J = av
	bh = b7
	bi = aQ
	ac = aP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	cd = cc
ad:
	iw = m.G1
	if iw != 0 {
		goto ae
	}
	bj = base.B2i32(cd == 1)
af:
	ix = m.G1
	if ix == 0 {
		goto ag
	}
	bk = bj
	bl = bh
	bm = bi
ah:
	iz = m.G1
	if bl != 0 {
		goto ai
	}
	d8 = 1
aj:
	if d8 != 0 {
		goto ak
	}
	N = bk
	aR = bm
al:
	iF = m.G1
	if iF == 0 {
		goto am
	}
	es = bl
an:
	cp = N
	aj = W
	ay = J
	et = es
	aT = aR
	eu = ac
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = m.G1
	if iP == 0 {
		goto ap
	}
	bn = cp
	aU = et
	X = eu
aq:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(j == 4) != 0 {
		goto ar
	}
	eE = bn
as:
	jv = m.G1
	if jv != 0 {
		goto at
	}
	br = c + 26
au:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(j == 5) != 0 {
		goto av
	}
	ad = aU
aw:
	jz = m.G1
	if jz == 0 {
		goto ax
	}
	eX = br
	aB = aj
	aC = ay
	eY = ad
	aV = aT
	n = X
ay:
	jL = m.G1
	if jL == 0 {
		goto az
	}
	aD = eX
	bu = eY
aA:
	jM = m.G1
	if jM == 0 {
		goto aB
	}
	bv = aD
	aE = aB
	al = aC
	bw = bu
	bx = aV
aC:
	jP = m.G1
	if bv != 0 {
		goto aD
	}
	e3 = 1
aE:
	if e3 != 0 {
		goto aF
	}
	Y = bx
aG:
	jT = m.G1
	if jT == 0 {
		goto aH
	}
	fm = bv
	aX = aE
	by = al
	fn = bw
	cM = Y
aI:
	j2 = m.G1
	if j2 == 0 {
		goto aJ
	}
	bz = fm
	v = aX
	w = by
	fp = fn
	ae = cM
aK:
	j4 = m.G1
	if j4 == 0 {
		goto aL
	}
	aY = fp
aM:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(j == 7) != 0 {
		goto aN
	}
	cN = bz
aO:
	j9 = m.G1
	if j9 == 0 {
		goto aP
	}
	bA = cN
	aZ = aY
aQ:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 8) != 0 {
		goto aR
	}
	cO = bA
aS:
	kf = m.G1
	if kf != 0 {
		goto aT
	}
	bB = base.B2i32(cO == 0)
aU:
	kg = m.G1
	if kg == 0 {
		goto aV
	}
	bC = bB
	a0 = aZ
aW:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(j == 9) != 0 {
		goto aX
	}
	bD = bC
aY:
	km = m.G1
	if km == 0 {
		goto aZ
	}
	fr = bD
a0:
	fs = fr
	bE = a0
a1:
	ko = m.G1
	if ko == 0 {
		goto a2
	}
	bF = fs
a3:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(j == 10) != 0 {
		goto a4
	}
	fC = bF
a5:
	k4 = m.G1
	if k4 == 0 {
		goto a6
	}
	cW = fC
	aH = w
a7:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(j == 11) != 0 {
		goto a8
	}
	Z = bE
a9:
	k8 = m.G1
	if k8 == 0 {
		goto ba
	}
	bJ = aH
	c3 = Z
g:
	lj = m.G1
	if lj != 0 {
		goto bb
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(lk)
	fV = v + 1
bc:
	c4 = bJ
	fW = c3
	fX = ae
	fY = fV
bd:
	ll = m.G1
	if ll != 0 {
		goto be
	}
	fZ = c4 + 1
bf:
	h = fY
	d = fZ
	p = fW
	q = fX
	r = n
a:
	lm = m.G1
	if lm == 0 {
		goto bg
	}
bh:
	f0 = h
bi:
	lo = m.G1
	if lo == 0 {
		goto bj
	}
bk:
	f1 = aa
	f2 = ap
	f3 = ah
	f4 = ar
	f5 = aq
	f6 = as
	f7 = at
	f8 = au
bl:
	lq = m.G1
	if lq == 0 {
		goto bm
	}
bn:
	c5 = f1
	c6 = f2
	c7 = f3
	c8 = f4
	f9 = f5
	c9 = f6
	da = f7
	db = f8
bo:
	lA = m.G1
	if lA == 1 {
		gJ = c5
		gK = c6
		gL = c7
		gM = c8
		gN = c9
		gO = da
		gP = db
		gQ = 0
		goto f
	}
	a1 = c5
	ga = c6
	gb = c7
	gc = c8
	gd = f9
	bK = c9
	ge = da
	gf = db
	goto C
J:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 52
	hk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(i)))
	hm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hq = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hr = *(*int32)(unsafe.Add(a, uint32(i)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ht = *(*int32)(unsafe.Add(a, uint32(i)+40))
	hu = *(*int32)(unsafe.Add(a, uint32(i)+44))
	hv = *(*int32)(unsafe.Add(a, uint32(i)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = hx
	ab = hl
	av = hm
	a9 = ho
	ba = hp
	I = hw
	dQ = hq
	dR = hr
	L = hn
	bb = hs
	bc = ht
	bd = hu
	be = hv
	goto K
b:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = H
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = G
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 52
	c5 = aa
	c6 = ap
	c7 = ah
	c8 = ar
	f9 = aq
	c9 = as
	da = at
	db = au
	goto bo
L:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	j = hE
	goto M
N:
	hG = m.G0
	dS = hG - 32
	m.G0 = dS
	c = dS
	aP = (L - av) << 2
	goto O
P:
	bY = 0
	hI = m.G1
	if hI == 2 {
		goto bp
	}
	ai = ab
	bf = aO
	bZ = a9
	b0 = ba
	dU = bY
	dV = bY
bq:
	hT = m.G1
	if hT == 2 {
		goto br
	}
	dW = bY
bs:
	h0 = m.G1
	if h0 == 0 {
		goto bt
	}
	bg = dU
	u = dV
bu:
	h2 = m.G1
	if h2 == 0 {
		goto bv
	}
	b2 = bf
	b3 = bg
bw:
	h4 = m.G1
	d1 = 0
	if base.B2i32(h4 == d1)|base.B2i32(dW == d1) != 0 {
		goto bx
	}
	b4 = b3
by:
	h7 = m.G1
	if h7 == 0 {
		goto bz
	}
bA:
	b5 = b4
h:
	ia = m.G1
	if ia == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	il = m.G1
	if il == 1 {
		x = aO
		y = ab
		z = av
		A = a9
		B = ba
		C = aP
		D = bb
		E = bc
		F = bd
		G = be
		H = 0
		goto b
	}
	aQ = d2
	goto Q
bp:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 24
	hM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(aw)))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	ai = hN
	bf = hO
	bZ = hP
	b0 = hQ
	dU = hS
	dV = hR
	goto bq
bC:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ai
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = b3
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 24
	d2 = 0
	goto i
br:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dW = hZ
	goto bs
bt:
	h1 = m.G0
	dX = h1 - 32
	m.G0 = dX
	bg = base.B2i32(ai == 0)
	u = dX
	goto bu
bv:
	if bg == 0 {
		goto bD
	}
	dZ = bg
bE:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ai
	h3 = 520
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4072
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = d0
	if ai != 0 {
		goto bF
	}
	b1 = d0
bG:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b1
	b2 = u + 4
	b3 = dZ
	goto bw
bD:
	dY = -1
	if bf <= 0 {
		b5 = dY
		goto h
	}
	dZ = dY
	goto bE
bF:
	b1 = bf - 1
	goto bG
bx:
	m.StepsLeft = b - 1
	h5 = Fn7333(m, b2, bZ, b0)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto bC
	}
	b4 = h5
	goto by
bz:
	if ai == 0 {
		b5 = b4
		goto h
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(h8))) = uint8(h9)
	goto bA
bB:
	m.G0 = u + 32
	d2 = b5
	goto i
R:
	d3 = aQ + aP + 4
	b6 = base.B2i32(uint32(aO) <= uint32(d3))
	b7 = d3
	goto S
T:
	if b6 != 0 {
		f1 = aa
		f2 = ap
		f3 = ah
		f4 = ar
		f5 = aq
		f6 = as
		f7 = at
		f8 = au
		goto bl
	}
	d4 = ab + aQ
	*(*int32)(unsafe.Add(a, uint32(d4))) = 3088442
	b8 = d4
	goto U
V:
	m.StepsLeft = b - 1
	ip = Fn6999(m, ab)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	iq = m.G1
	if iq == d5 {
		x = b8
		y = ab
		z = av
		A = b7
		B = aQ
		C = aP
		D = bb
		E = bc
		F = bd
		G = be
		H = d5
		goto b
	}
	b9 = ip
	goto W
X:
	ca = base.B2i32(uint32(L) <= uint32(av))
	cb = b9 + ab
	goto Y
Z:
	if ca != 0 {
		f0 = cb
		goto bi
	}
	d6 = c + 26
	d7 = d6
	e = I + 12
	f = I + 48
	g = d6 - 1
	k = I + 8
	goto aa
ac:
	m.StepsLeft = b - 1
	iu = Fn6993(m, J, L, I)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		x = cc
		y = W
		z = J
		A = bh
		B = bi
		C = ac
		D = e
		E = f
		F = g
		G = k
		H = 2
		goto b
	}
	cd = iu
	goto ad
ae:
	bj = cd
	goto af
ag:
	if bj != 0 {
		eX = bj
		aB = W
		aC = J
		eY = bh
		aV = bi
		n = ac
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	iy = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = ce
	bl = base.B2i32(ce == iy)
	bm = ce
	goto ah
ai:
	d8 = iz
	goto aj
ak:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(j == 3) != 0 {
		goto bH
	}
	d9 = bk
bI:
	iD = m.G1
	if iD != 0 {
		goto bJ
	}
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = iE
bK:
	N = d9
	aR = ea
	goto al
bH:
	m.StepsLeft = b - 1
	iB = Fn6993(m, J, L, I)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		x = bk
		y = W
		z = J
		A = bl
		B = bm
		C = ac
		D = e
		E = f
		F = g
		G = k
		H = 3
		goto b
	}
	d9 = iB
	goto bI
bJ:
	ea = bm
	goto bK
am:
	if aR != 1 {
		goto bL
	}
	iG = base.B2i32(N <= 0)
	if N <= 0 {
		h = W
		d = J
		p = iG
		q = aR
		r = ac
		goto a
	}
	cf = N & 7
	if cf == 0 {
		goto bM
	}
	cg = W
	ch = J
	ec = cf
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(ed)
	ci = 1
	ee = cg + ci
	ef = ch + ci
	cj = ec - ci
	if cj != 0 {
		cg = ee
		ch = ef
		ec = cj
		goto bN
	}
	ck = ee
	cl = ef
	cm = N & -8
	eg = cj
	cn = ed
bO:
	if uint32(N) < 8 {
		h = ck
		d = cl
		p = cm
		q = eg
		r = cn
		goto a
	}
	eh = cm + 8
	O = ck
	P = cl
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(iH)
	ei = 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(P+ei))))
	*(*uint8)(unsafe.Add(a, uint32(O+ei))) = uint8(iI)
	ej = 2
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(P+ej))))
	*(*uint8)(unsafe.Add(a, uint32(O+ej))) = uint8(iJ)
	ek = 3
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(P+ek))))
	*(*uint8)(unsafe.Add(a, uint32(O+ek))) = uint8(iK)
	el = 4
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(P+el))))
	*(*uint8)(unsafe.Add(a, uint32(O+el))) = uint8(iL)
	em = 5
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(P+em))))
	*(*uint8)(unsafe.Add(a, uint32(O+em))) = uint8(iM)
	en = 6
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(P+en))))
	*(*uint8)(unsafe.Add(a, uint32(O+en))) = uint8(iN)
	eo = 7
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(P+eo))))
	*(*uint8)(unsafe.Add(a, uint32(O+eo))) = uint8(ep)
	aS = 8
	eq = O + aS
	er = P + aS
	co = eh - aS
	iO = base.B2i32(aS < co)
	if aS < co {
		eh = co
		O = eq
		P = er
		goto bP
	}
	h = eq
	d = er
	p = iO
	q = ep
	r = cn
	goto a
bQ:
	es = eb
	goto an
bL:
	eb = base.B2i32(0 < N)
	if 0 < N {
		goto bQ
	}
	h = W
	d = J
	p = eb
	q = aR
	r = ac
	goto a
bM:
	ck = W
	cl = J
	cm = N
	eg = cf
	cn = ac
	goto bO
ap:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iQ
	bn = c + 26
	aU = c + 16
	X = cp
	goto aq
ar:
	cq = 0
	iS = m.G1
	if iS == 2 {
		goto bR
	}
	ak = bn
	bo = 5
	cr = 16782940
	bp = aU
	ev = cq
	ew = cq
bS:
	i3 = m.G1
	if i3 == 2 {
		goto bT
	}
	ex = cq
bU:
	ja = m.G1
	if ja == 0 {
		goto bV
	}
	bq = ev
	l = ew
bW:
	jc = m.G1
	if jc == 0 {
		goto bX
	}
	ct = bo
	cu = bq
bY:
	je = m.G1
	eC = 0
	if base.B2i32(je == eC)|base.B2i32(ex == eC) != 0 {
		goto bZ
	}
	cv = cu
b0:
	jh = m.G1
	if jh == 0 {
		goto b1
	}
b2:
	cw = cv
j:
	jk = m.G1
	if jk == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ju = m.G1
	if ju == 1 {
		x = bn
		y = aj
		z = ay
		A = aU
		B = aT
		C = X
		D = e
		E = f
		F = g
		G = k
		H = 4
		goto b
	}
	eE = eD
	goto as
bR:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 24
	iW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(az)))
	iY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	ak = iX
	bo = iY
	cr = iZ
	bp = i0
	ev = i2
	ew = i1
	goto bS
b4:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ak
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = cu
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 24
	eD = 0
	goto k
bT:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ex = i9
	goto bU
bV:
	jb = m.G0
	ey = jb - 32
	m.G0 = ey
	bq = base.B2i32(ak == 0)
	l = ey
	goto bW
bX:
	if bq == 0 {
		goto b5
	}
	eA = bq
b6:
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	jd = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(jd)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4072
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eB
	if ak != 0 {
		goto b7
	}
	cs = eB
b8:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cs
	ct = l + 4
	cu = eA
	goto bY
b5:
	ez = -1
	if bo <= 0 {
		cw = ez
		goto j
	}
	eA = ez
	goto b6
b7:
	cs = bo - 1
	goto b8
bZ:
	m.StepsLeft = b - 1
	jf = Fn7333(m, ct, cr, bp)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		goto b4
	}
	cv = jf
	goto b0
b1:
	if ak == 0 {
		cw = cv
		goto j
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jj = 0
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(jj)
	goto b2
b3:
	m.G0 = l + 32
	eD = cw
	goto k
at:
	br = eE
	goto au
av:
	m.StepsLeft = b - 1
	jx = Fn6999(m, br)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		x = br
		y = aj
		z = ay
		A = aU
		B = aT
		C = X
		D = e
		E = f
		F = g
		G = k
		H = 5
		goto b
	}
	ad = jx
	goto aw
ax:
	if ad <= 0 {
		bs = aj
		bt = aT
		goto l
	}
	eF = ad & 7
	if eF == 0 {
		goto b9
	}
	cx = c + 26
	cy = aj
	eG = eF
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(jA)
	cz = 1
	eH = cy + cz
	eI = cx + cz
	eJ = eG - cz
	if eJ != 0 {
		cx = eI
		cy = eH
		eG = eJ
		goto ca
	}
	eK = eI
	cA = eH
cb:
	jB = base.B2i32(uint32(ad) < 8)
	if uint32(ad) < 8 {
		bs = cA
		bt = jB
		goto l
	}
	Q = eK
	R = cA
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(jC)
	eL = 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eL))))
	*(*uint8)(unsafe.Add(a, uint32(R+eL))) = uint8(jD)
	eM = 2
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eM))))
	*(*uint8)(unsafe.Add(a, uint32(R+eM))) = uint8(jE)
	eN = 3
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eN))))
	*(*uint8)(unsafe.Add(a, uint32(R+eN))) = uint8(jF)
	eO = 4
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eO))))
	*(*uint8)(unsafe.Add(a, uint32(R+eO))) = uint8(jG)
	eP = 5
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eP))))
	*(*uint8)(unsafe.Add(a, uint32(R+eP))) = uint8(jH)
	eQ = 6
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eQ))))
	*(*uint8)(unsafe.Add(a, uint32(R+eQ))) = uint8(jI)
	eR = 7
	cB = Q + eR
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	*(*uint8)(unsafe.Add(a, uint32(R+eR))) = uint8(jJ)
	eS = 8
	eT = R + eS
	jK = base.B2i32(ad+g != cB)
	if ad+g != cB {
		Q = Q + eS
		R = eT
		goto cc
	}
	bs = eT
	bt = jK
l:
	eU = 1
	eV = ay + eU
	eW = base.B2i32(uint32(X) < 2)
	if uint32(X) < 2 {
		h = bs
		d = eV
		p = eW
		q = bt
		r = X
		goto a
	}
	cp = X - eU
	aj = bs
	ay = eV
	et = eW
	aT = bt
	eu = X
	goto ao
b9:
	eK = c + 26
	cA = aj
	goto cb
az:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = eZ
	bu = base.B2i32(eZ == 47)
	goto aA
aB:
	if bu != 0 {
		fm = aD
		aX = aB
		by = aC
		fn = bu
		cM = aV
		goto aI
	}
	cC = base.B2i32(aD != 92)
	if aD != 92 {
		bz = aD
		v = aB
		w = aC
		fp = cC
		ae = aV
		goto aK
	}
	jN = 92
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(jN)
	e0 = 1
	e1 = aB + e0
	cD = aC + e0
	if uint32(L) <= uint32(cD) {
		h = e1
		d = cD
		p = cC
		q = aV
		r = n
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = base.B2i32(e2 == jO)
	aE = e1
	al = cD
	bw = cC
	bx = e2
	goto aC
aD:
	e3 = jP
	goto aE
aF:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(j == 6) != 0 {
		goto cd
	}
	e4 = bx
ce:
	Y = e4
	goto aG
cd:
	m.StepsLeft = b - 1
	jR = Fn6993(m, al, L, I)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		x = bv
		y = aE
		z = al
		A = bw
		B = bx
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 6
		goto b
	}
	e4 = jR
	goto ce
aH:
	if Y <= 0 {
		h = aE
		d = al
		p = bw
		q = Y
		r = n
		goto a
	}
	e5 = Y & 7
	if e5 == 0 {
		goto cf
	}
	e6 = e5
	cE = aE
	cF = al
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(e7)
	cG = 1
	e8 = cE + cG
	e9 = cF + cG
	fa = e6 - cG
	if fa != 0 {
		e6 = fa
		cE = e8
		cF = e9
		goto cg
	}
	cH = e8
	cI = e9
	cJ = Y & -8
	cK = e7
ch:
	if uint32(Y) < 8 {
		h = cH
		d = cI
		p = cJ
		q = Y
		r = cK
		goto a
	}
	fb = cJ + 8
	S = cH
	T = cI
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(jU)
	fc = 1
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(T+fc))))
	*(*uint8)(unsafe.Add(a, uint32(S+fc))) = uint8(jV)
	fd = 2
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(T+fd))))
	*(*uint8)(unsafe.Add(a, uint32(S+fd))) = uint8(jW)
	fe = 3
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(T+fe))))
	*(*uint8)(unsafe.Add(a, uint32(S+fe))) = uint8(jX)
	ff = 4
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(T+ff))))
	*(*uint8)(unsafe.Add(a, uint32(S+ff))) = uint8(jY)
	fg = 5
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+fg))))
	*(*uint8)(unsafe.Add(a, uint32(S+fg))) = uint8(jZ)
	fh = 6
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+fh))))
	*(*uint8)(unsafe.Add(a, uint32(S+fh))) = uint8(j0)
	fi = 7
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(T+fi))))
	*(*uint8)(unsafe.Add(a, uint32(S+fi))) = uint8(fj)
	aW = 8
	fk = S + aW
	fl = T + aW
	cL = fb - aW
	j1 = base.B2i32(aW < cL)
	if aW < cL {
		fb = cL
		S = fk
		T = fl
		goto ci
	}
	h = fk
	d = fl
	p = j1
	q = fj
	r = cK
	goto a
cf:
	cH = aE
	cI = al
	cJ = Y
	cK = n
	goto ch
aJ:
	j3 = 92
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(j3)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(aX+1))) = uint8(fo)
	c4 = by
	fW = fo
	fX = cM
	fY = aX + 2
	goto bd
aL:
	j5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = j5
	goto aM
aN:
	fq = 7
	m.StepsLeft = b - 1
	j7 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, bz, fq, I)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		x = bz
		y = v
		z = w
		A = aY
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = fq
		goto b
	}
	cN = j7
	goto aO
aP:
	if cN != 0 {
		bJ = w
		c3 = aY
		goto g
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bA = kb
	aZ = ka
	goto aQ
aR:
	m.StepsLeft = b - 1
	kd = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, bA, 9, I)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		x = bA
		y = v
		z = w
		A = aZ
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 8
		goto b
	}
	cO = kd
	goto aS
aT:
	bB = cO
	goto aU
aV:
	if bB != 0 {
		fs = bB
		bE = aZ
		goto a1
	}
	kh = *(*int32)(unsafe.Add(a, uint32(f)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bC = ki
	a0 = kh
	goto aW
aX:
	m.StepsLeft = b - 1
	kk = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, bC, 3, I)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		x = bC
		y = v
		z = w
		A = a0
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 9
		goto b
	}
	bD = kk
	goto aY
aZ:
	kn = base.B2i32(bD == 0)
	if bD == 0 {
		bJ = w
		c3 = a0
		goto g
	}
	fr = kn
	goto a0
a2:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(c))) = kp
	bF = c + 26
	goto a3
a4:
	cP = 0
	kr = m.G1
	if kr == 2 {
		goto cj
	}
	am = bF
	bG = 5
	cQ = 16782940
	bH = c
	ft = cP
	fu = cP
ck:
	kC = m.G1
	if kC == 2 {
		goto cl
	}
	fv = cP
cm:
	kJ = m.G1
	if kJ == 0 {
		goto cn
	}
	bI = ft
	o = fu
co:
	kL = m.G1
	if kL == 0 {
		goto cp
	}
	cS = bG
	cT = bI
cq:
	kN = m.G1
	fA = 0
	if base.B2i32(kN == fA)|base.B2i32(fv == fA) != 0 {
		goto cr
	}
	cU = cT
cs:
	kQ = m.G1
	if kQ == 0 {
		goto ct
	}
cu:
	cV = cU
m:
	kT = m.G1
	if kT == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k3 = m.G1
	if k3 == 1 {
		x = bF
		y = v
		z = w
		A = bE
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 10
		goto b
	}
	fC = fB
	goto a5
cj:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 24
	kv = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	kx = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	am = kw
	bG = kx
	cQ = ky
	bH = kz
	ft = kB
	fu = kA
	goto ck
cw:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = am
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = cT
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 24
	fB = 0
	goto n
cl:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	fv = kI
	goto cm
cn:
	kK = m.G0
	fw = kK - 32
	m.G0 = fw
	bI = base.B2i32(am == 0)
	o = fw
	goto co
cp:
	if bI == 0 {
		goto cx
	}
	fy = bI
cy:
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = am
	kM = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(kM)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4072
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = fz
	if am != 0 {
		goto cz
	}
	cR = fz
cA:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cR
	cS = o + 4
	cT = fy
	goto cq
cx:
	fx = -1
	if bG <= 0 {
		cV = fx
		goto m
	}
	fy = fx
	goto cy
cz:
	cR = bG - 1
	goto cA
cr:
	m.StepsLeft = b - 1
	kO = Fn7333(m, cS, cQ, bH)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		goto cw
	}
	cU = kO
	goto cs
ct:
	if am == 0 {
		cV = cU
		goto m
	}
	kR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(kS)
	goto cu
cv:
	m.G0 = o + 32
	fB = cV
	goto n
a6:
	cW = c + 26
	aH = w + 1
	goto a7
a8:
	m.StepsLeft = b - 1
	k6 = Fn6999(m, cW)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		x = cW
		y = v
		z = aH
		A = bE
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 11
		goto b
	}
	Z = k6
	goto a9
ba:
	if Z <= 0 {
		h = v
		d = aH
		p = Z
		q = ae
		r = n
		goto a
	}
	fD = Z & 7
	if fD == 0 {
		goto cB
	}
	cX = c + 26
	cY = v
	fE = fD
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(fF)
	cZ = 1
	fG = cY + cZ
	fH = cX + cZ
	fI = fE - cZ
	if fI != 0 {
		cX = fH
		cY = fG
		fE = fI
		goto cC
	}
	fJ = fH
	c0 = fG
	fK = fF
cD:
	k9 = base.B2i32(uint32(Z) < 8)
	if uint32(Z) < 8 {
		h = c0
		d = aH
		p = Z
		q = k9
		r = fK
		goto a
	}
	c1 = Z + g
	U = fJ
	V = c0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(la)
	fL = 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(U+fL))))
	*(*uint8)(unsafe.Add(a, uint32(V+fL))) = uint8(lb)
	fM = 2
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(U+fM))))
	*(*uint8)(unsafe.Add(a, uint32(V+fM))) = uint8(lc)
	fN = 3
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(U+fN))))
	*(*uint8)(unsafe.Add(a, uint32(V+fN))) = uint8(ld)
	fO = 4
	le = int32(*(*uint8)(unsafe.Add(a, uint32(U+fO))))
	*(*uint8)(unsafe.Add(a, uint32(V+fO))) = uint8(le)
	fP = 5
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(U+fP))))
	*(*uint8)(unsafe.Add(a, uint32(V+fP))) = uint8(lf)
	fQ = 6
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(U+fQ))))
	*(*uint8)(unsafe.Add(a, uint32(V+fQ))) = uint8(lg)
	fR = 7
	fS = V + fR
	c2 = U + fR
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(lh)
	fT = 8
	fU = V + fT
	li = base.B2i32(c1 != c2)
	if c1 != c2 {
		U = U + fT
		V = fU
		goto cE
	}
	h = fU
	d = aH
	p = c1
	q = li
	r = fS
	goto a
cB:
	fJ = c + 26
	c0 = v
	fK = n
	goto cD
bb:
	fV = v
	goto bc
be:
	fZ = c4
	goto bf
bg:
	ln = base.B2i32(uint32(d) < uint32(L))
	if uint32(d) < uint32(L) {
		cc = ln
		W = h
		J = d
		bh = p
		bi = q
		ac = r
		goto ab
	}
	goto bh
bj:
	lp = 47
	*(*uint16)(unsafe.Add(a, uint32(f0))) = uint16(lp)
	goto bk
bm:
	m.G0 = c + 32
	goto bn
D:
	lC = *(*int32)(unsafe.Add(a, uint32(a1+128)))
	lD = *(*int32)(unsafe.Add(a, uint32(a1+120)))
	lE = *(*int32)(unsafe.Add(a, uint32(a1+124)))
	dc = lE
	dd = lC
	de = lD
	goto E
F:
	df = 0
	lG = m.G1
	if lG == 2 {
		goto cF
	}
	aJ = de
	gg = df
	aK = dd
	an = bK
	a2 = dc
	bL = df
cG:
	lR = m.G1
	if lR == 2 {
		goto cH
	}
	bM = df
cI:
	lY = m.G1
	if lY == 0 {
		goto cJ
	}
	K = gg
cK:
	l3 = m.G1
	if aK != 0 {
		goto cL
	}
	gh = 1
cM:
	if gh != 0 {
		goto cN
	}
	gB = aK
cO:
	nB = m.G1
	if nB == 0 {
		goto cP
	}
	dA = aJ
	dB = gB
	dC = an
	dD = a2
	dE = bL
cQ:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(bM == 2) != 0 {
		goto cR
	}
cS:
	nJ = m.G1
	if nJ == 0 {
		goto cT
	}
c:
	nN = m.G1
	if nN == 0 {
		goto cU
	}
o:
	gI = 1
	nX = m.G1
	if nX == gI {
		gJ = dc
		gK = dd
		gL = de
		gM = gc
		gN = bK
		gO = ge
		gP = gf
		gQ = gI
		goto f
	}
	goto G
cF:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 24
	lK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(aI)))
	lM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	aJ = lM
	gg = lP
	aK = lL
	an = lO
	a2 = lN
	bL = lQ
	goto cG
d:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = dK
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = dJ
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 24
	goto o
cH:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	bM = lX
	goto cI
cJ:
	lZ = m.G0
	bN = lZ - 32
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = aK
	K = bN
	goto cK
cL:
	gh = l3
	goto cM
cN:
	l4 = m.G1
	if l4 == 0 {
		goto cV
	}
cW:
	l5 = m.G1
	gi = 0
	if base.B2i32(l5 == gi)|base.B2i32(bM == gi) != 0 {
		goto cX
	}
cY:
	mR = m.G1
	if mR == 0 {
		goto c
	}
cZ:
	mS = m.G1
	if mS == 0 {
		goto c0
	}
	bT = aK
c1:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(bM == 1) != 0 {
		goto c2
	}
c3:
	nA = m.G1
	if nA == 0 {
		goto c
	}
	gB = bT
	goto cO
cV:
	if aJ != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	goto cW
cX:
	bO = 0
	l6 = m.G1
	if l6 == 2 {
		goto c4
	}
	a4 = 16819180
	aL = K
	gj = bO
	gk = bO
	dg = bO
c5:
	mg = m.G1
	if mg == 2 {
		goto c6
	}
	bP = bO
c7:
	mn = m.G1
	if mn == 0 {
		goto c8
	}
	dh = gj
	af = gk
c9:
	mr = m.G1
	if mr == 0 {
		goto da
	}
	bQ = dh
db:
	ms = m.G1
	gm = 0
	if base.B2i32(ms == gm)|base.B2i32(bP == gm) != 0 {
		goto dc
	}
	bR = bQ
dd:
	mv = m.G1
	if mv == 0 {
		goto de
	}
	bS = dg
df:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(bP == 1) != 0 {
		goto dg
	}
	di = aL
dh:
	mA = m.G1
	if mA == 0 {
		goto di
	}
	dj = a4
	dk = di
	dl = bR
dj:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(bP == 2) != 0 {
		goto dk
	}
p:
	mG = m.G1
	if mG == 0 {
		goto dl
	}
q:
	mQ = m.G1
	if mQ == 1 {
		dF = aJ
		dG = aK
		dH = an
		dI = a2
		dJ = bL
		dK = 0
		goto d
	}
	goto cY
c4:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 20
	ma = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(a3)))
	mc = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	md = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	me = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = mb
	aL = mf
	gj = mc
	gk = md
	dg = me
	goto c5
e:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = dq
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dp
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 20
	goto q
c6:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	bP = mm
	goto c7
c8:
	mo = m.G0
	gl = mo - 16
	m.G0 = gl
	m.StepsLeft = b - 1
	mp = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	dh = base.B2i32(mq == 2)
	af = gl
	goto c9
da:
	if dh != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aL
	bQ = af + 8
	goto db
dc:
	m.StepsLeft = b - 1
	mt = Fn8720(m, bQ)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		dm = a4
		dn = aL
		do = bQ
		dp = dg
		dq = 0
		goto e
	}
	bR = mt
	goto dd
de:
	mw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bS = mw
	goto df
dg:
	m.StepsLeft = b - 1
	my = Fn3894(m, 0, bR, bS, a4, aL)
	a = m.M
	b = m.StepsLeft
	gn = 1
	mz = m.G1
	if mz == gn {
		dm = a4
		dn = aL
		do = bR
		dp = bS
		dq = gn
		goto e
	}
	di = my
	goto dh
di:
	mB = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = di
	mC = *(*int32)(unsafe.Add(a, _consts[79]))
	dj = mB
	dk = mC
	dl = af + 12
	goto dj
dk:
	gp = 1
	m.StepsLeft = b - 1
	mE = Fn8603(m, dj, dk, gp, dl)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == gp {
		dm = dj
		dn = dk
		do = dl
		dp = bS
		dq = 2
		goto e
	}
	goto p
dl:
	m.G0 = af + 16
	goto q
c0:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = an
	bT = K + 16
	goto c1
c2:
	dr = 0
	mU = m.G1
	if mU == 2 {
		goto dm
	}
	bU = aJ
	bV = a2
	bW = 16819180
	a7 = bT
	gq = dr
dn:
	m4 = m.G1
	if m4 == 2 {
		goto do
	}
	ds = dr
dp:
	nb = m.G1
	if nb == 0 {
		goto dq
	}
	aM = gq
	gs = dr
dr:
	nf = m.G1
	if nf == 0 {
		goto ds
	}
dt:
	ng = m.G1
	gt = 0
	if base.B2i32(ng == gt)|base.B2i32(ds == gt) != 0 {
		goto du
	}
	dt = a7
dv:
	nj = m.G1
	if nj == 0 {
		goto dw
	}
	du = bU
	dv = bV
	dw = bW
dx:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(ds == 1) != 0 {
		goto dy
	}
r:
	np = m.G1
	if np == 0 {
		goto dz
	}
s:
	gA = 1
	nz = m.G1
	if nz == gA {
		dF = aJ
		dG = bT
		dH = an
		dI = a2
		dJ = bL
		dK = gA
		goto d
	}
	goto c3
dm:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 20
	mY = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	m0 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	bU = mZ
	bV = m0
	bW = m1
	a7 = m2
	gq = m3
	goto dn
t:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gz
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = gv
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = aM
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 20
	goto s
do:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	ds = na
	goto dp
dq:
	nc = m.G0
	gr = nc - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	nd = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	aM = gr
	gs = base.B2i32(ne == 2)
	goto dr
ds:
	if gs != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = a7
	goto dt
du:
	gu = 0
	m.StepsLeft = b - 1
	nh = Fn3894(m, gu, bU, bV, bW, a7)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		gv = bU
		gw = bV
		gx = bW
		gy = a7
		gz = gu
		goto t
	}
	dt = nh
	goto dv
dw:
	nk = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dt
	nl = *(*int32)(unsafe.Add(a, _consts[79]))
	du = nl
	dv = aM + 12
	dw = nk
	goto dx
dy:
	dx = 1
	m.StepsLeft = b - 1
	nn = Fn8603(m, dw, du, dx, dv)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == dx {
		gv = du
		gw = dv
		gx = dw
		gy = dt
		gz = dx
		goto t
	}
	goto r
dz:
	m.G0 = aM + 16
	goto s
cP:
	nC = m.G0
	gC = *(*int32)(unsafe.Add(a, _consts[31]))
	if gC != 0 {
		dy = gC
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(nC-16)+12)) = gD
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(gD+28)))
	if gF == gE {
		dy = gE
		goto u
	}
	nD = *(*int32)(unsafe.Add(a, uint32(gF+12)))
	dy = nD
u:
	nE = *(*int32)(unsafe.Add(a, uint32(dy+312)))
	if nE == 2 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = dz
	gG = dz + 76
	nF = *(*int32)(unsafe.Add(a, uint32(gG)))
	dA = nF
	dB = dz
	dC = gG
	dD = K + 20
	dE = K + 28
	goto cQ
cR:
	m.StepsLeft = b - 1
	nH = Fn4042(m, 3838, dD, dE)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		dF = dA
		dG = dB
		dH = dC
		dI = dD
		dJ = dE
		dK = 2
		goto d
	}
	goto cS
cT:
	nK = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if nK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = dA
	gH = dB + 84
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	nM = nL & 251
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(nM)
	goto c
cU:
	m.G0 = K + 32
	goto o
H:
	m.G0 = bK + 272
	goto I
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, gJ, gK, gL, gM, gN, c, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, k, aB, cn, aC, co, P, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, hl, hm, hn, ho, hp, hq, hr int32
	var p, hs, ht, Q, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, g int32
	var el, i, n, s, D, R, L, T, an, ao, ap, aq, aD, aE, aF, bi int32
	var bj, bk, bl, cp, cq, cr, cs, ct, f, aG, aH, aI, aJ, aK, E, q int32
	var hu, hv, U, hw, hx, em, aL, bm, bn, aM, cu, hy, en, eo, ep, hz int32
	var cv, hA, eq, cw, cx, bo, cy, cz, N, hB, er, es, cA, et, hC, eu int32
	var ev, hD, cB, ew, hE, aN, ex, ey, cC, cD, V, hF, bp, hG, aO, ar int32
	var as, hH, hI, ez, cE, cF, hJ, eA, cG, cH, cI, cJ, cK, cL, eB, hK int32
	var hL, hM, bq, eC, eD, cM, cN, cO, cP, cQ, hN, br, aP, cR, t, F int32
	var G, H, hO, bs, eE, hP, bt, aQ, hQ, eF, hR, hS, aR, hT, eG, eH int32
	var cS, at, bu, hU, bv, hV, bw, hW, bx, au, hX, hY, eI, hZ, aS, h0 int32
	var eJ, eK, cT, by, bz, h1, eL, eM, eN, cU, bA, aT, h2, aU, h3, h4 int32
	var h5, cV, h6, eO, eP, cW, eQ, cX, h7, bB, h8, h9, ia, aV, ib, eR int32
	var eS, aW, r, W, X, Y, Z, aa, ic, id, ie, ig, ih, aX, eT, eU int32
	var eV, eW, ii, ij, eX, eY, eZ, e0, e1, O, h, I, J, u, l, j int32
	var ik, il, bC, im, e2, cY, cZ, in, io, ip, e3, c0, c1, iq, ir, is int32
	var bD, it, c2, bE, bF, bG, iu, iv, iw, bH, ix, e4, iy, iz, iA, iB int32
	var iC, e5, iD, iE, bI, e6, iF, c3, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var e7, iO, iP, c4, iQ, e8, e9, fa, iR, iS, fb, iT, iU, iV, iW, iX int32
	var iY, fc, iZ, i0, i1, fd, i2, fe, i3, c5, c6, aY, aZ, ff, fg, fh int32
	var fi, c7, c8, fj, bJ, fk, fl, fm, fn, fo, fp, c9, da, bK, i4, fq int32
	var fr, bL, a0, a1, bM, i5, i6, i7, bN, i8, fs, ft, fu, db, dc, dd int32
	var i9, fv, fw, fx, bO, bP, a2, ja, jb, a3, jc, fy, de, df, jd, je int32
	var jf, fz, dg, dh, jg, jh, ji, bQ, jj, di, bR, bS, bT, jk, jl, jm int32
	var bU, jn, fA, jo, jp, jq, jr, js, fB, jt, ju, bV, fC, jv, dj, jw int32
	var jx, jy, jz, jA, jB, jC, jD, fD, jE, jF, dk, jG, fE, fF, fG, jH int32
	var jI, fH, jJ, jK, jL, jM, jN, jO, fI, jP, jQ, jR, fJ, jS, fK, jT int32
	var dl, dm, a4, a5, fL, fM, fN, fO, dn, do, fP, bW, fQ, fR, fS, fT int32
	var fU, fV, dp, dq, bX, jU, fW, fX, bY, av, aw, a6, jV, jW, jX, bZ int32
	var jY, fY, fZ, f0, f1, f2, jZ, j0, j1, f3, dr, ds, a7, a8, f4, f5 int32
	var f6, f7, dt, du, f8, f9, a9, ba, b0, bb, j2, bc, bd, be, j3, j4 int32
	var j5, ab, j6, j7, j8, ga, j9, gb, gc, ac, dv, K, S, b1, ka, b2 int32
	var kb, gd, ge, gf, ax, ad, gg, gh, kc, gi, gj, gk, b3, dw, kd, dx int32
	var ke, kf, kg, kh, ki, ay, kj, kk, kl, km, kn, ko, ae, b4, dy, b5 int32
	var gl, gm, kp, kq, kr, ks, kt, ku, kv, gn, kw, kx, gp, b6, o, ky int32
	var gq, gr, kz, gs, dz, dA, dB, kA, gt, kB, kC, dC, kD, kE, kF, dD int32
	var kG, kH, kI, kJ, kK, kL, kM, az, kN, kO, kP, gu, kQ, gv, kR, b7 int32
	var kS, b8, kT, b9, kU, ca, kV, dE, aA, gw, gx, gy, gz, dF, gA, gB int32
	var gC, dG, gD, gE, kW, bf, gF, cb, af, kX, kY, kZ, cc, k0, k1, cd int32
	var gG, ce, gH, cf, cg, ch, ci, k2, k3, gI, ag, ah, ai, aj, ak, al int32
	var am, k4, cj, dH, ck, cl, bg, bh, cm, k5, k6, v, w, x, y, z int32
	var A, B, C, k7, k8, k9, la, lb, lc, d, ld, le, lf int32
	var dI, lg, lh int64
	e = 0
	gJ = m.G1
	if gJ == 2 {
		goto w
	}
	k = l0
	aB = l1
	cn = l2
	aC = l3
	co = l4
	P = l5
	dJ = e
	dK = e
	dL = e
	dM = e
	dN = e
	dO = e
	dP = e
	dQ = e
	dR = e
	dS = e
	dT = e
	dU = e
	dV = e
	dW = e
	dX = e
	dY = e
	dZ = e
	d0 = e
	d1 = e
	d2 = e
	d3 = e
	d4 = e
	d5 = e
	d6 = e
	d7 = e
	d8 = e
	d9 = e
x:
	hl = m.G1
	if hl == 2 {
		goto y
	}
	p = e
z:
	hs = m.G1
	if hs == 0 {
		goto A
	}
	ej = cn
	ek = co
	g = dJ
	el = dK
	i = dL
	n = dM
	s = dO
	D = dQ
	R = dR
	L = dS
	T = dT
	an = dU
	ao = dV
	ap = dW
	aq = dX
	aD = dY
	aE = dZ
	aF = d0
	bi = d1
	bj = d2
	bk = d3
	bl = d4
	cp = d5
	cq = d6
	cr = d7
	cs = d8
	ct = d9
B:
	f = k
	aG = aB
	aH = ej
	aI = aC
	aJ = ek
	aK = el
	E = dN
	q = dP
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = m.G1
	if hu == 0 {
		goto C
	}
	U = aI
D:
	hw = m.G1
	if hw == 0 {
		goto E
	}
	br = aG
	aP = aH
	cR = U
	t = aJ
	F = aK
	G = E
	H = q
F:
	hO = m.G1
	if hO == 0 {
		goto G
	}
	bt = br
	aQ = cR
H:
	hQ = m.G1
	eF = 0
	if base.B2i32(hQ == eF)|base.B2i32(p == eF) != 0 {
		goto I
	}
	aR = aP
J:
	hT = m.G1
	if hT == 0 {
		goto K
	}
	eH = bt
L:
	cS = eH
	at = aR
	bu = aQ
i:
	hU = m.G1
	if hU != 0 {
		goto M
	}
	bv = t | base.B2i32(T == 0)
N:
	hV = m.G1
	if hV == 0 {
		goto O
	}
	bx = bv
	au = bu
P:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(p == 1) != 0 {
		goto Q
	}
	aS = at
R:
	h0 = m.G1
	if h0 == 0 {
		goto S
	}
	cT = bx
	by = aS
	bz = au
T:
	h1 = m.G1
	if h1 == 0 {
		goto U
	}
	eN = cT
V:
	cU = eN
	bA = by
	aT = bz
j:
	h2 = m.G1
	if h2 != 0 {
		goto W
	}
	aU = g + 48
X:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(p == 2) != 0 {
		goto Y
	}
	cV = bA
Z:
	h6 = m.G1
	if h6 == 0 {
		aW = aU
		r = cV
		W = aT
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eO = aU
	eP = cV
	cW = aT
aa:
	eQ = eO
	cX = eP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = m.G1
	if h7 != 0 {
		goto ac
	}
	bB = g + 48
ad:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(p == 3) != 0 {
		goto ae
	}
	aV = cX
af:
	ib = m.G1
	if ib == 0 {
		goto ag
	}
	eS = bB
ah:
	aW = eS
	r = aV
	W = cW
	X = t
	Y = F
	Z = G
	aa = H
e:
	ic = m.G1
	if ic == 0 {
		goto ai
	}
	eZ = aW
	e0 = W
	e1 = X
aj:
	O = eZ
	h = r
	I = e0
	J = e1
	u = Y
	l = Z
	j = aa
b:
	ik = m.G1
	if ik == 0 {
		goto ak
	}
	bC = O
al:
	im = m.G1
	if im == 0 {
		goto am
	}
	cY = bC
	cZ = I
an:
	in = m.G1
	if in == 0 {
		goto ao
	}
	c2 = cY
	bE = cZ
	bF = J
	bG = u
ap:
	iu = m.G1
	if iu == 0 {
		goto aq
	}
	bH = c2
ar:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(p == 4) != 0 {
		goto as
	}
	fe = bH
at:
	i3 = m.G1
	if i3 != 0 {
		goto au
	}
	c5 = bE
	c6 = 16943381
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if aZ != 0 {
		goto aw
	}
	ff = 0
ax:
	if ff == 0 {
		goto ay
	}
	fi = 1
	if uint32((aY-65)&255) < 26 {
		goto az
	}
	c7 = aY
aA:
	if uint32((aZ-65)&255) < 26 {
		goto aB
	}
	c8 = aZ
aC:
	if c7 == c8&255 {
		c5 = c5 + fi
		c6 = c6 + fi
		goto av
	}
	if base.I32_extend8_s(c8) < base.I32_extend8_s(c7) {
		goto aD
	}
	fj = -1
aE:
	bJ = fj
aF:
	if bJ != 0 {
		goto aG
	}
	fk = 16777226
aH:
	if bJ != 0 {
		goto aI
	}
	fl = 16943381
aJ:
	if bJ != 0 {
		goto aK
	}
	fm = 3
aL:
	fn = fk
	fo = fl
	fp = fm
aM:
	c9 = fn
	da = fo
	bK = fp
aN:
	i4 = m.G1
	if i4 == 0 {
		goto aO
	}
	fr = bG
aP:
	bL = bK
	a0 = c9
	a1 = da
	bM = fr
aQ:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(p == 5) != 0 {
		goto aR
	}
	bN = bL
aS:
	i8 = m.G1
	if i8 == 0 {
		goto aT
	}
	ft = bN
aU:
	fu = ft
	db = a0
	dc = a1
	dd = bM
aV:
	i9 = m.G1
	if i9 == 0 {
		goto aW
	}
	fw = fu
aX:
	fx = fw
	bO = db
	bP = dc
	a2 = dd
aY:
	ja = m.G1
	if ja == 0 {
		goto aZ
	}
	a3 = fx
a0:
	jc = m.G1
	if jc == 0 {
		goto a1
	}
	de = a3
	df = bO
a2:
	jd = m.G1
	if jd == 0 {
		goto a3
	}
	di = de
	bR = df
	bS = bP
	bT = a2
a4:
	jk = m.G1
	if jk == 0 {
		goto a5
	}
	bU = di
a6:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(p == 6) != 0 {
		goto a7
	}
	fK = bU
a8:
	jT = m.G1
	if jT != 0 {
		goto a9
	}
	dl = bR
	dm = 16943381
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if a5 != 0 {
		goto bb
	}
	fL = 0
bc:
	if fL == 0 {
		goto bd
	}
	fO = 1
	if uint32((a4-65)&255) < 26 {
		goto be
	}
	dn = a4
bf:
	if uint32((a5-65)&255) < 26 {
		goto bg
	}
	do = a5
bh:
	if dn == do&255 {
		dl = dl + fO
		dm = dm + fO
		goto ba
	}
	if base.I32_extend8_s(do) < base.I32_extend8_s(dn) {
		goto bi
	}
	fP = -1
bj:
	bW = fP
bk:
	if bW != 0 {
		goto bl
	}
	fQ = 16777226
bm:
	if bW != 0 {
		goto bn
	}
	fR = 16943381
bo:
	if bW != 0 {
		goto bp
	}
	fS = 3
bq:
	fT = fQ
	fU = fR
	fV = fS
br:
	dp = fT
	dq = fU
	bX = fV
bs:
	jU = m.G1
	if jU == 0 {
		goto bt
	}
	fX = bT
bu:
	bY = dp
	av = bX
	aw = dq
	a6 = fX
bv:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(p == 7) != 0 {
		goto bw
	}
	bZ = bY
bx:
	jY = m.G1
	if jY == 0 {
		goto by
	}
	fZ = bZ
	f0 = av
	f1 = aw
	f2 = a6
bz:
	jZ = m.G1
	if jZ == 0 {
		goto bA
	}
	a9 = fZ
	ba = f0
	b0 = f1
	bb = f2
bB:
	j2 = m.G1
	if j2 == 0 {
		goto bC
	}
	bc = b0
	bd = l
	be = j
bD:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(p == 8) != 0 {
		goto bE
	}
	ab = bb
bF:
	j6 = m.G1
	if j6 == 0 {
		goto bG
	}
	gb = a9
	gc = bd
bH:
	ac = gb
	dv = bc
	K = ab
	S = gc
	b1 = be
bI:
	ka = m.G1
	if ka != 0 {
		goto bJ
	}
	b2 = ac & 3
bK:
	kb = m.G1
	if kb == 0 {
		goto bL
	}
	ge = b2
	gf = dv
bM:
	ax = ac
	ad = ge
	gg = gf
	gh = b1
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = m.G1
	if kc == 0 {
		goto bO
	}
	b3 = gg
	dw = gh
bP:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(p == 9) != 0 {
		goto bQ
	}
	gv = b3
bR:
	kR = m.G1
	if kR == 0 {
		goto bS
	}
	cb = gv
	af = dw
bT:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(p == 10) != 0 {
		goto bU
	}
	cc = cb
bV:
	k0 = m.G1
	if k0 == 0 {
		goto bW
	}
	cf = ax
	cg = ad
	ch = cc
	ci = af
k:
	k2 = m.G1
	if k2 == 0 {
		goto bX
	}
	gI = f
bY:
	ag = gI
	ah = cf
	ai = cg
	aj = ch
	ak = K
	al = S
	am = ci
c:
	k4 = m.G1
	if k4 == 0 {
		goto bZ
	}
	cj = ag
	dH = ah
	ck = ai
	cl = aj
	bg = ak
	bh = al
	cm = am
l:
	k5 = m.G1
	if k5 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 132
	gN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+96))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	he = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = gO
	aB = hk
	cn = gP
	aC = gQ
	co = gR
	P = gS
	dJ = gT
	dK = gU
	dL = gV
	dM = gW
	dN = gX
	dO = gY
	dP = gZ
	dQ = g0
	dR = g1
	dS = g2
	dT = g3
	dU = g4
	dV = g5
	dW = g6
	dX = g7
	dY = g8
	dZ = g9
	d0 = ha
	d1 = hb
	d2 = hc
	d3 = hd
	d4 = he
	d5 = hf
	d6 = hg
	d7 = hh
	d8 = hi
	d9 = hj
	goto x
a:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = C
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = ct
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 132
	m.StepsLeft = b
	return 0
y:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	p = hr
	goto z
A:
	ht = m.G0
	Q = ht - 1072
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 1
	ea = 262144
	eb = Q + 15
	if aC != 0 {
		goto b1
	}
	ec = eb
b2:
	ed = Q + 15
	if aB != 0 {
		goto b3
	}
	ee = ed
b4:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 15
	if aC != 0 {
		goto b5
	}
	ef = Q + 8
b6:
	eg = Q + 8
	if aB != 0 {
		goto b7
	}
	eh = eg
b8:
	if P&131072 != 0 {
		goto b9
	}
	ei = 4
ca:
	ej = eg
	ek = ed
	g = Q
	el = eb
	i = ef
	n = ec
	s = k + 72
	D = eh
	R = k + 36
	L = ee
	T = P & ea
	an = k + 60
	ao = k + 48
	ap = k + 16
	aq = k + 20
	aD = k + 32
	aE = k + 40
	aF = k + 88
	bi = k + 80
	bj = k + 92
	bk = k + 68
	bl = k + 52
	cp = ei
	cq = P | ea
	cr = P | 131072
	cs = P&-393217 | 131072
	ct = k + 76
	goto B
b1:
	ec = co
	goto b2
b3:
	ee = cn
	goto b4
b5:
	ef = aC
	goto b6
b7:
	eh = aB
	goto b8
b9:
	ei = 3
	goto ca
C:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dI
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(s))) = dI
	hv = *(*int32)(unsafe.Add(a, uint32(an)))
	U = hv
	goto D
E:
	if U == 0 {
		goto cb
	}
	ey = 1
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	cD = cC + U*24
	V = *(*int32)(unsafe.Add(a, uint32(cD-16)))
	hF = base.B2i32(V == 0)
	if V == 0 {
		cM = cD
		cN = U
		cO = ey
		cP = hF
		cQ = q
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cD-12)))
	hG = base.B2i32(bp == V)
	if bp == V {
		cM = bp
		cN = U
		cO = ey
		cP = hG
		cQ = q
		goto h
	}
	aO = bp - V
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = n - ar
	if aO <= as {
		goto cc
	}
	if n != ar {
		goto cd
	}
	ez = U
	cE = cC
ce:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	cF = cE + ez*24 - 16
	hJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	eA = as + hJ
	*(*int32)(unsafe.Add(a, uint32(cF))) = eA
	cG = eA
	cH = cF
	cI = aO
	cJ = cE
	cK = as
	cL = ar
m:
	eB = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = eB
	O = cG
	h = eB
	I = cH
	J = cI
	u = cJ
	l = cK
	j = cL
	goto b
h:
	hN = *(*int32)(unsafe.Add(a, uint32(aD)))
	br = base.B2i32(hN == 0)
	aP = cM
	cR = cN
	t = cO
	F = cC
	G = cP
	H = cQ
	goto F
cc:
	if aO != 0 {
		goto cf
	}
cg:
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + hK
	hL = *(*int32)(unsafe.Add(a, uint32(ao)))
	hM = *(*int32)(unsafe.Add(a, uint32(an)))
	bq = hL + hM*24
	eC = *(*int32)(unsafe.Add(a, uint32(bq-20)))
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = eC
	eD = bq - 16
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC
	cM = eD
	cN = bq
	cO = 0
	cP = as
	cQ = ar
	goto h
cb:
	hx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if hx == 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if em == aL {
		goto n
	}
	bm = em - aL
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = n - bn
	cu = base.B2i32(bm <= aM)
	if cu == 0 {
		goto ch
	}
	eo = 0
	ep = base.B2i32(bm == eo)
	if ep == eo {
		goto ci
	}
cj:
	hz = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hz + bm
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	hA = base.B2i32(T == 0)
	if T != 0 {
		eq = 5
		*(*int32)(unsafe.Add(a, uint32(s))) = eq
		O = hA
		h = eq
		I = cv
		J = ep
		u = cu
		l = E
		j = q
		goto b
	}
n:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = n - cw
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	cy = L - bo
	cz = base.B2i32(cx < cy)
	if cx < cy {
		goto ck
	}
	N = cy
cl:
	if T == 0 {
		goto o
	}
	hB = base.B2i32(N == 0)
	if N == 0 {
		goto o
	}
	er = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo + er
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + er
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(es)
	et = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	O = cA
	h = et
	I = es
	J = hB
	u = cz
	l = E
	j = q
	goto b
ch:
	if bn == n {
		goto p
	}
	if aM == 0 {
		goto p
	}
	base.MemoryCopy(m, bn, aL, aM)
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	hy = *(*int32)(unsafe.Add(a, uint32(R)))
	en = aM + hy
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	cG = en
	cH = aL
	cI = aM
	cJ = cu
	cK = E
	cL = q
	goto m
ci:
	base.MemoryCopy(m, bn, aL, bm)
	goto cj
ck:
	N = cx
	goto cl
o:
	hC = base.B2i32(N == 0)
	if N == 0 {
		goto cm
	}
	eu = 0
	ev = base.B2i32(N == eu)
	if ev == eu {
		goto cn
	}
co:
	hD = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = ev
	ew = hD
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + N
	hE = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = N + hE
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	ex = base.B2i32(aN != L)
	if aN != L {
		cG = ex
		cH = aN
		cI = cB
		cJ = cz
		cK = E
		cL = q
		goto m
	}
	aW = ex
	r = cp
	W = aN
	X = cB
	Y = cz
	Z = E
	aa = q
	goto e
cm:
	cB = hC
	ew = cw
	goto cp
cn:
	base.MemoryCopy(m, cw, bo, N)
	goto co
cd:
	if as != 0 {
		goto cq
	}
cr:
	hH = *(*int32)(unsafe.Add(a, uint32(ao)))
	hI = *(*int32)(unsafe.Add(a, uint32(an)))
	ez = hI
	cE = hH
	goto ce
cq:
	base.MemoryCopy(m, ar, V, as)
	goto cr
cf:
	base.MemoryCopy(m, ar, V, aO)
	goto cg
G:
	if br != 0 {
		cS = br
		at = aP
		bu = cR
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	hP = base.B2i32(bs == eE)
	if bs == eE {
		cS = hP
		at = aP
		bu = bs
		goto i
	}
	bt = g + 48
	aQ = bs
	goto H
I:
	m.StepsLeft = b - 1
	hR = Fn8234(m, f, R, aQ, i, n, cs, bt)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		v = bt
		w = aP
		x = aQ
		y = t
		z = F
		A = G
		B = H
		C = 0
		goto a
	}
	aR = hR
	goto J
K:
	eG = base.B2i32(aR != 3)
	if aR != 3 {
		aW = eG
		r = aR
		W = aQ
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eH = eG
	goto L
M:
	bv = cS
	goto N
O:
	if bv != 0 {
		cT = bv
		by = at
		bz = bu
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	hW = base.B2i32(L == bw)
	if L == bw {
		cU = hW
		bA = at
		aT = bw
		goto j
	}
	bx = g + 48
	au = bw
	goto P
Q:
	m.StepsLeft = b - 1
	hY = Fn8234(m, f, D, au, i, n, cr, bx)
	a = m.M
	b = m.StepsLeft
	eI = 1
	hZ = m.G1
	if hZ == eI {
		v = bx
		w = at
		x = au
		y = t
		z = F
		A = G
		B = H
		C = eI
		goto a
	}
	aS = hY
	goto R
S:
	eJ = base.B2i32(aS != 3)
	if aS != 3 {
		aW = eJ
		r = aS
		W = au
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eK = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = eK
	O = eJ
	h = eK
	I = au
	J = t
	u = F
	l = G
	j = H
	goto b
U:
	if T != 0 {
		cU = cT
		bA = by
		aT = bz
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	eM = base.B2i32(eL != 1)
	if eL != 1 {
		eO = eM
		eP = by
		cW = bz
		goto aa
	}
	eN = eM
	goto V
W:
	aU = cU
	goto X
Y:
	m.StepsLeft = b - 1
	h4 = Fn8234(m, f, D, L, i, n, P, aU)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		v = aU
		w = bA
		x = aT
		y = t
		z = F
		A = G
		B = H
		C = 2
		goto a
	}
	cV = h4
	goto Z
ac:
	bB = eQ
	goto ad
ae:
	m.StepsLeft = b - 1
	h9 = Fn8234(m, f, D, L, i, n, cq, bB)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		v = bB
		w = cX
		x = cW
		y = t
		z = F
		A = G
		B = H
		C = 3
		goto a
	}
	aV = h9
	goto af
ag:
	eR = base.B2i32(aV == 5)
	if aV == 5 {
		eQ = eR
		cX = aV
		goto ab
	}
	eS = eR
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	id = base.B2i32(6 < uint32(r))
	if 6 < uint32(r) {
		O = id
		h = r
		I = W
		J = X
		u = Y
		l = Z
		j = aa
		goto b
	}
	ie = base.B2i32(int32(1)<<(uint(r)%32)&67 == 0)
	if int32(1)<<(uint(r)%32)&67 == 0 {
		O = ie
		h = r
		I = W
		J = X
		u = Y
		l = Z
		j = aa
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ao)))
	ih = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(ig+ih*24)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aX
	eT = *(*int32)(unsafe.Add(a, uint32(aX)))
	lg = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = lg
	eU = 36
	eV = aX + eU
	eW = *(*int32)(unsafe.Add(a, uint32(eT+eU)))
	ii = base.B2i32(eW < 9)
	if eW < 9 {
		goto cs
	}
	ij = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = ij
ct:
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	eY = aX + 28
	lh = *(*int64)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = lh
	eZ = eY
	e0 = aX
	e1 = ii
	goto aj
cs:
	eX = eV
	goto ct
ak:
	switch h {
	case 0, 6:
	case 1:
		fx = O
		bO = I
		bP = J
		a2 = u
		goto aY
	default:
		ag = f
		ah = O
		ai = I
		aj = J
		ak = u
		al = l
		am = j
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = base.B2i32(il&15 != 2)
	goto al
am:
	if bC != 0 {
		fu = bC
		db = I
		dc = J
		dd = u
		goto aV
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cY = base.B2i32(e2 == 0)
	cZ = e2
	goto an
ao:
	if cY == 0 {
		goto cu
	}
	e3 = 17010062
	c0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c0 == 0 {
		bD = e3
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	iq = *(*int32)(unsafe.Add(a, uint32(c1+44)))
	if iq == 2 {
		goto cv
	}
	is = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	bD = is
q:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	c2 = c0
	bE = bD
	bF = e3
	bG = it
	goto ap
cu:
	io = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ip = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = ip
	a0 = cZ
	a1 = io
	bM = u
	goto aQ
cv:
	ir = *(*int32)(unsafe.Add(a, uint32(c1)))
	bD = ir
	goto q
aq:
	if bG != 0 {
		iv = *(*int32)(unsafe.Add(a, uint32(c2)))
		iw = *(*int32)(unsafe.Add(a, uint32(iv+4)))
		bH = iw
		goto ar
	}
	c9 = 16937945
	da = bF
	bK = 1
	goto aN
as:
	e4 = 0
	iy = m.G1
	if iy == 2 {
		goto cw
	}
	bI = bH
	e6 = e4
cx:
	iF = m.G1
	if iF != 0 {
		goto cy
	}
	c3 = 0
cz:
	iG = m.G1
	iH = m.G1
	if iH == 2 {
		goto cA
	}
	e7 = e4
cB:
	if base.B2i32(iG == 0)|base.B2i32(e7 == 0) != 0 {
		goto cC
	}
	c4 = bI
cD:
	iQ = m.G1
	if iQ == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i2 = m.G1
	if i2 == 1 {
		v = bH
		w = h
		x = bE
		y = bF
		z = bG
		A = l
		B = j
		C = 4
		goto a
	}
	fe = fd
	goto at
cF:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bI
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = c3
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 8
	fd = 0
	goto r
cw:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 8
	iC = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(e5)))
	iE = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bI = iD
	e6 = iE
	goto cx
cy:
	c3 = e6
	goto cz
cA:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	e7 = iN
	goto cB
cC:
	m.StepsLeft = b - 1
	iO = Fn3463(m, bI)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cF
	}
	c4 = iO
	goto cD
cE:
	e8 = 0
	if e8 < c4 {
		goto cG
	}
	e9 = e8
cH:
	fa = e9 & 16777215
	iR = *(*int32)(unsafe.Add(a, _consts[59]))
	if fa < iR {
		goto cI
	}
	fb = c3
cJ:
	fd = fb
	goto r
cG:
	e9 = c4
	goto cH
cI:
	iS = *(*int32)(unsafe.Add(a, uint32(fa<<4)+uint32(_consts[60])))
	fb = iS
	goto cJ
au:
	fn = bE
	fo = bF
	fp = fe
	goto aM
aw:
	ff = aY
	goto ax
ay:
	if aZ&255 != 0 {
		goto cK
	}
	fg = 0
cL:
	if aY != 0 {
		goto cM
	}
	fh = fg
cN:
	bJ = fh
	goto aF
cK:
	fg = -1
	goto cL
cM:
	fh = 1
	goto cN
az:
	c7 = aY | 32
	goto aA
aB:
	c8 = aZ | 32
	goto aC
aD:
	fj = 1
	goto aE
aG:
	fk = 16937945
	goto aH
aI:
	fl = 16924532
	goto aJ
aK:
	fm = 1
	goto aL
aO:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+28))) = da
	fq = f + 24
	*(*int32)(unsafe.Add(a, uint32(fq))) = bK
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	fr = fq
	goto aP
aR:
	m.StepsLeft = b - 1
	i6 = Fn8235(m, f, a0, bL, a1)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		v = bL
		w = h
		x = a0
		y = a1
		z = bM
		A = l
		B = j
		C = 5
		goto a
	}
	bN = i6
	goto aS
aT:
	fs = base.B2i32(bN != -1)
	if bN != -1 {
		aG = fs
		aH = h
		aI = a0
		aJ = a1
		aK = bM
		E = l
		q = j
		goto d
	}
	ft = fs
	goto aU
aW:
	fv = base.B2i32(h != 1)
	if h != 1 {
		ag = f
		ah = fv
		ai = db
		aj = dc
		ak = dd
		al = l
		am = j
		goto c
	}
	fw = fv
	goto aX
aZ:
	jb = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = jb&240 - 32
	goto a0
a1:
	switch a3 {
	case 0:
	default:
		ag = f
		ah = a3
		ai = bO
		aj = bP
		ak = a2
		al = l
		am = j
		goto c
	case 16:
		fZ = a3
		f0 = bO
		f1 = bP
		f2 = a2
		goto bz
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	de = fy
	df = base.B2i32(fy == 0)
	goto a2
a3:
	if df == 0 {
		goto cO
	}
	fz = 17010062
	dg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dg == 0 {
		bQ = fz
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	jg = *(*int32)(unsafe.Add(a, uint32(dh+44)))
	if jg == 2 {
		goto cP
	}
	ji = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	bQ = ji
s:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	di = dg
	bR = bQ
	bS = fz
	bT = jj
	goto a4
cO:
	je = *(*int32)(unsafe.Add(a, uint32(f+28)))
	jf = *(*int32)(unsafe.Add(a, uint32(aq)))
	bY = de
	av = jf
	aw = je
	a6 = a2
	goto bv
cP:
	jh = *(*int32)(unsafe.Add(a, uint32(dh)))
	bQ = jh
	goto s
a5:
	if bT != 0 {
		jl = *(*int32)(unsafe.Add(a, uint32(di)))
		jm = *(*int32)(unsafe.Add(a, uint32(jl+4)))
		bU = jm
		goto a6
	}
	dp = 16937945
	dq = bS
	bX = 1
	goto bs
a7:
	fA = 0
	jo = m.G1
	if jo == 2 {
		goto cQ
	}
	bV = bU
	fC = fA
cR:
	jv = m.G1
	if jv != 0 {
		goto cS
	}
	dj = 0
cT:
	jw = m.G1
	jx = m.G1
	if jx == 2 {
		goto cU
	}
	fD = fA
cV:
	if base.B2i32(jw == 0)|base.B2i32(fD == 0) != 0 {
		goto cW
	}
	dk = bV
cX:
	jG = m.G1
	if jG == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jS = m.G1
	if jS == 1 {
		v = bU
		w = h
		x = bR
		y = bS
		z = bT
		A = l
		B = j
		C = 6
		goto a
	}
	fK = fJ
	goto a8
cZ:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bV
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = dj
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 8
	fJ = 0
	goto t
cQ:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 8
	js = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(fB)))
	ju = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	bV = jt
	fC = ju
	goto cR
cS:
	dj = fC
	goto cT
cU:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	fD = jD
	goto cV
cW:
	m.StepsLeft = b - 1
	jE = Fn3463(m, bV)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		goto cZ
	}
	dk = jE
	goto cX
cY:
	fE = 0
	if fE < dk {
		goto c0
	}
	fF = fE
c1:
	fG = fF & 16777215
	jH = *(*int32)(unsafe.Add(a, _consts[59]))
	if fG < jH {
		goto c2
	}
	fH = dj
c3:
	fJ = fH
	goto t
c0:
	fF = dk
	goto c1
c2:
	jI = *(*int32)(unsafe.Add(a, uint32(fG<<4)+uint32(_consts[60])))
	fH = jI
	goto c3
a9:
	fT = fK
	fU = bS
	fV = bR
	goto br
bb:
	fL = a4
	goto bc
bd:
	if a5&255 != 0 {
		goto c4
	}
	fM = 0
c5:
	if a4 != 0 {
		goto c6
	}
	fN = fM
c7:
	bW = fN
	goto bk
c4:
	fM = -1
	goto c5
c6:
	fN = 1
	goto c7
be:
	dn = a4 | 32
	goto bf
bg:
	do = a5 | 32
	goto bh
bi:
	fP = 1
	goto bj
bl:
	fQ = 16937945
	goto bm
bn:
	fR = 16924532
	goto bo
bp:
	fS = 1
	goto bq
bt:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+28))) = dq
	fW = f + 24
	*(*int32)(unsafe.Add(a, uint32(fW))) = bX
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	fX = fW
	goto bu
bw:
	m.StepsLeft = b - 1
	jW = Fn8235(m, f, bY, av, aw)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		v = bY
		w = h
		x = av
		y = aw
		z = a6
		A = l
		B = j
		C = 7
		goto a
	}
	bZ = jW
	goto bx
by:
	fY = base.B2i32(bZ != -1)
	if bZ != -1 {
		aG = fY
		aH = h
		aI = av
		aJ = aw
		aK = a6
		E = l
		q = j
		goto d
	}
	ag = f
	ah = fY
	ai = av
	aj = aw
	ak = a6
	al = l
	am = j
	goto c
bA:
	j0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	dr = f3
	ds = 16932512
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if a8 != 0 {
		goto c9
	}
	f4 = 0
da:
	if f4 == 0 {
		goto db
	}
	f7 = 1
	if uint32((a7-65)&255) < 26 {
		goto dc
	}
	dt = a7
dd:
	if uint32((a8-65)&255) < 26 {
		goto de
	}
	du = a8
df:
	if dt == du&255 {
		dr = dr + f7
		ds = ds + f7
		goto c8
	}
	if base.I32_extend8_s(du) < base.I32_extend8_s(dt) {
		goto dg
	}
	f8 = -1
dh:
	f9 = f8
di:
	a9 = j0
	ba = f3
	b0 = f9
	bb = j1
	goto bB
c9:
	f4 = a7
	goto da
db:
	if a8&255 != 0 {
		goto dj
	}
	f5 = 0
dk:
	if a7 != 0 {
		goto dl
	}
	f6 = f5
dm:
	f9 = f6
	goto di
dj:
	f5 = -1
	goto dk
dl:
	f6 = 1
	goto dm
dc:
	dt = a7 | 32
	goto dd
de:
	du = a8 | 32
	goto df
dg:
	f8 = 1
	goto dh
bC:
	if b0 != 0 {
		bc = g + 48
		bd = g + 44
		be = g + 40
		goto bD
	}
	ac = a9
	dv = b0
	K = bb
	S = 1
	b1 = j
	goto bI
bE:
	m.StepsLeft = b - 1
	j4 = Fn8236(m, ba, 16932512, bb, a9, bc, 1024, bd, be)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		v = a9
		w = h
		x = ba
		y = bc
		z = bb
		A = bd
		B = be
		C = 8
		goto a
	}
	ab = j4
	goto bF
bG:
	j7 = base.B2i32(ab == 0)
	if ab == 0 {
		ag = f
		ah = j7
		ai = ba
		aj = bc
		ak = ab
		al = bd
		am = be
		goto c
	}
	if g+48 == ab {
		goto dn
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ga = base.B2i32(ab == j8)
do:
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	gb = j9
	gc = ga
	goto bH
dn:
	ga = 1
	goto do
bJ:
	b2 = ba
	goto bK
bL:
	if b2 != 0 {
		cf = ac
		cg = b2
		ch = dv
		ci = b1
		goto k
	}
	gd = base.B2i32(uint32(ac) < 4)
	if uint32(ac) < 4 {
		cj = f
		dH = ac
		ck = K
		cl = gd
		bg = K
		bh = S
		cm = b1
		goto l
	}
	ge = K
	gf = gd
	goto bM
bO:
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	gj = 16711935
	gk = base.I32_rotr(gi&gj, int32(8))
	*(*int32)(unsafe.Add(a, uint32(g))) = gk | base.I32_rotr(gi, int32(24))&gj
	b3 = g + 16
	dw = gk
	goto bP
bQ:
	dx = 0
	ke = m.G1
	if ke == 2 {
		goto dp
	}
	ae = b3
	b4 = 16
	dy = 16940071
	b5 = g
	gl = dx
	gm = dx
dq:
	kp = m.G1
	if kp == 2 {
		goto dr
	}
	gn = dx
ds:
	kw = m.G1
	if kw == 0 {
		goto dt
	}
	b6 = gl
	o = gm
du:
	ky = m.G1
	if ky == 0 {
		goto dv
	}
	dA = b4
	dB = b6
dw:
	kA = m.G1
	gt = 0
	if base.B2i32(kA == gt)|base.B2i32(gn == gt) != 0 {
		goto dx
	}
	dC = dB
dy:
	kD = m.G1
	if kD == 0 {
		goto dz
	}
dA:
	dD = dC
u:
	kG = m.G1
	if kG == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kQ = m.G1
	if kQ == 1 {
		v = ax
		w = h
		x = ad
		y = b3
		z = K
		A = S
		B = dw
		C = 9
		goto a
	}
	gv = gu
	goto bR
dp:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 24
	ki = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(ay)))
	kk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	ae = kj
	b4 = kk
	dy = kl
	b5 = km
	gl = ko
	gm = kn
	goto dq
dC:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ae
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = dB
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 24
	gu = 0
	goto v
dr:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	gn = kv
	goto ds
dt:
	kx = m.G0
	gp = kx - 32
	m.G0 = gp
	b6 = base.B2i32(ae == 0)
	o = gp
	goto du
dv:
	if b6 == 0 {
		goto dD
	}
	gr = b6
dE:
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	kz = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(kz)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4072
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = gs
	if ae != 0 {
		goto dF
	}
	dz = gs
dG:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dz
	dA = o + 4
	dB = gr
	goto dw
dD:
	gq = -1
	if b4 <= 0 {
		dD = gq
		goto u
	}
	gr = gq
	goto dE
dF:
	dz = b4 - 1
	goto dG
dx:
	m.StepsLeft = b - 1
	kB = Fn7333(m, dA, dy, b5)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto dC
	}
	dC = kB
	goto dy
dz:
	if ae == 0 {
		dD = dC
		goto u
	}
	kE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(kF)
	goto dA
dB:
	m.G0 = o + 32
	gu = dD
	goto v
bS:
	b7 = g + 16
	if b7&3 == 0 {
		aA = b7
		goto f
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if kS == 0 {
		goto dH
	}
	b8 = g + 17
	if b8&3 == 0 {
		aA = b8
		goto f
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if kT == 0 {
		bf = b8
		goto g
	}
	b9 = g + 18
	if b9&3 == 0 {
		aA = b9
		goto f
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if kU == 0 {
		bf = b9
		goto g
	}
	ca = g + 19
	if ca&3 == 0 {
		aA = ca
		goto f
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if kV == 0 {
		bf = ca
		goto g
	}
	dE = g + 20
	if dE&3 != 0 {
		bf = dE
		goto g
	}
	aA = dE
f:
	gw = aA - 5
	gx = aA - 4
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = 4
	gz = gw + gy
	dF = gx + gy
	gA = *(*int32)(unsafe.Add(a, uint32(dF)))
	gB = -2139062144
	if (16843008-gA|gA)&gB == gB {
		gw = gz
		gx = dF
		goto dI
	}
	gC = gz
	dG = dF
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = 1
	gE = gC + gD
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if kW != 0 {
		gC = gE
		dG = dG + gD
		goto dJ
	}
	bf = gE
g:
	gF = bf - b7
dK:
	cb = g + 16
	af = gF
	goto bT
dH:
	gF = 0
	goto dK
bU:
	m.StepsLeft = b - 1
	kY = Fn8235(m, f, cb, af, 16924532)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		v = ax
		w = h
		x = ad
		y = cb
		z = K
		A = S
		B = af
		C = 10
		goto a
	}
	cc = kY
	goto bV
bW:
	k1 = base.B2i32(cc == -1)
	if cc == -1 {
		cf = ax
		cg = ad
		ch = k1
		ci = af
		goto k
	}
	cd = 4
	gG = ad + cd
	ce = ax - cd
	gH = base.B2i32(uint32(ce) < uint32(cd))
	if uint32(ce) < uint32(cd) {
		cj = f
		dH = ce
		ck = gG
		cl = gH
		bg = K
		bh = S
		cm = af
		goto l
	}
	ax = ce
	ad = gG
	gg = gH
	gh = af
	goto bN
bX:
	if S != 0 {
		ag = f
		ah = cf
		ai = cg
		aj = ch
		ak = K
		al = S
		am = ci
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn4506(m, K)
	a = m.M
	b = m.StepsLeft
	gI = k3
	goto bY
bZ:
	m.G0 = g + 1072
	m.StepsLeft = b
	return h
b0:
	if bh != 0 {
		f = cj
		aG = dH
		aH = h
		aI = ck
		aJ = cl
		aK = bg
		E = bh
		q = cm
		goto d
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn4506(m, bg)
	a = m.M
	b = m.StepsLeft
	f = cj
	aG = k6
	aH = h
	aI = ck
	aJ = cl
	aK = bg
	E = bh
	q = cm
	goto d
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ll, lm, ln, lo, lp, D, lq, lr, ls, lt, lu, lv, lw, lx, ly int32
	var lz, lA, lB, lC, aa, Y, d, dS, gJ, K, L, aG, N, O, P, Q int32
	var R, lD, lE, lF, lG, lH, lI, lJ, e, lK, lL, gK, c, lM, gL, bQ int32
	var lN, lO, lP, lQ, lR, bR, lS, lT, lU, lV, ab, aH, bd, gM, lW, lX int32
	var lY, lZ, l3, l4, l5, dT, l6, aI, l7, l8, gN, gO, gP, bS, bT, l9 int32
	var dU, gQ, ma, gR, mb, mc, md, gS, me, gT, bU, bV, mf, mg, dV, mh int32
	var gU, mi, mj, gV, gW, gX, gY, mk, ml, mm, mn, mo, mp, bW, mq, mr int32
	var ms, gZ, mt, bX, mu, bY, mv, mw, bZ, mx, g0, my, mz, mA, mB, mC int32
	var mD, mE, ac, mF, mG, mH, mI, mJ, mK, mL, g1, mM, g2, mN, mO, mP int32
	var g3, mQ, mR, g4, g5, mS, mT, mU, mV, mW, mX, g6, mY, mZ, m0, m1 int32
	var m2, g7, g8, m3, u, m4, g9, be, m5, b0, m6, m7, m8, m9, na, b1 int32
	var nb, nc, nd, ne, ad, aJ, bf, ha, nf, ng, nh, ni, nj, nk, nl, dW int32
	var nm, aK, nn, no, hb, hc, hd, b2, b3, np, dX, he, nq, hf, nr, ns int32
	var nt, hg, nu, hh, b4, b5, nv, nw, dY, nx, hi, ny, nz, hj, hk, hl int32
	var hm, nA, nB, nC, nD, nE, nF, b6, nG, nH, nI, hn, nJ, b7, nK, ho int32
	var hp, hq, nL, hr, hs, dZ, aL, nM, nN, nO, y, nP, ht, hu, d0, nQ int32
	var d1, b8, d2, nR, nS, nT, d3, nU, d4, hv, hw, hx, hy, x, z, v int32
	var hz, hA, bg, B, ae, G, w, nV, hB, hC, hD, nW, hE, b9, ca, nX int32
	var hF, nY, nZ, hG, cb, d5, hH, hI, n0, bh, cc, n1, hJ, n2, n3, n4 int32
	var n5, n6, n7, n8, af, n9, oa, ob, oc, od, oe, of, hK, og, hL, oh int32
	var oi, oj, hM, ok, ol, hN, hO, om, on, oo, op, oq, or, hP, os, ot int32
	var ou, ov, ow, hQ, ox, A, oy, cd, oz, hR, hS, d6, oA, d7, oB, hT int32
	var oC, oD, hU, d8, hV, oE, ce, cf, d9, oF, oG, oH, aM, oI, ap, oJ int32
	var hW, hX, oK, oL, bi, hY, cg, ch, oM, ea, oN, oO, oP, oQ, oR, hZ int32
	var oS, oT, ci, h0, oU, oV, oW, oX, oY, oZ, o0, h1, o1, h2, aq, h3 int32
	var o2, o3, o4, h4, o5, o6, eb, o7, h5, o8, o9, pa, pb, pc, pd, pe int32
	var h6, pf, pg, ph, h7, pi, cj, pj, h8, pk, pl, pm, pn, po, h9, pp int32
	var pq, ar, ia, pr, ps, pt, pu, pv, pw, px, ib, py, pz, ec, pA, pB int32
	var ed, pC, ic, id, pD, pE, ie, ig, pF, pG, pH, pI, pJ, pK, pL, ih int32
	var pM, pN, pO, ii, pP, ee, pQ, ck, cl, pR, cm, pS, pT, pU, pV, pW int32
	var ef, pX, pY, pZ, bj, ij, ik, p0, p1, p2, p3, p4, p5, p6, bk, p7 int32
	var p8, il, im, as, in, bl, p9, qa, qb, io, qc, qd, eg, qe, cn, qf int32
	var bm, qg, qh, ip, qi, co, qj, iq, qk, cp, ql, qm, qn, eh, qo, ei int32
	var qp, qq, qr, cq, cr, cs, qs, qt, qu, qv, qw, qx, ej, qy, qz, qA int32
	var ir, qB, ek, qC, is, el, qD, qE, it, ag, ah, qF, iu, qG, qH, iv int32
	var em, iw, qI, ct, cu, qJ, qK, qL, aN, qM, at, qN, ix, iy, qO, qP int32
	var bn, iz, cv, cw, qQ, en, qR, qS, qT, qU, qV, iA, qW, qX, cx, iB int32
	var qY, qZ, q0, q1, q2, q3, q4, iC, q5, iD, au, iE, q6, q7, q8, iF int32
	var q9, ra, eo, rb, iG, rc, rd, re, rf, rg, rh, ri, iH, rj, rk, rl int32
	var iI, rm, cy, rn, iJ, ro, rp, rq, rr, rs, iK, rt, ru, av, iL, rv int32
	var rw, rx, ry, rz, rA, rB, iM, rC, rD, ep, rE, rF, eq, rG, iN, iO int32
	var rH, rI, iP, iQ, rJ, rK, rL, rM, rN, rO, rP, iR, rQ, rR, rS, iS int32
	var rT, er, rU, bo, cz, rV, cA, rW, rX, rY, rZ, r0, es, r1, r2, r3 int32
	var bp, iT, iU, r4, r5, r6, r7, r8, r9, sa, bq, sb, sc, iV, iW, aw int32
	var iX, br, sd, se, sf, iY, sg, sh, et, si, cB, sj, bs, sk, sl, iZ int32
	var sm, cC, sn, i0, so, cD, sp, sq, sr, eu, ss, ev, st, su, sv, cE int32
	var cF, cG, sw, sx, sy, sz, sA, sB, ew, sC, sD, sE, i1, sF, ex, sG int32
	var i2, i3, cH, sH, i4, sI, i5, i6, ey, ez, eA, sJ, eB, cI, sK, cJ int32
	var sL, sM, sN, sO, sP, eC, sQ, sR, sS, bt, i7, i8, sT, sU, sV, sW int32
	var sX, sY, sZ, bu, s0, s1, i9, ja, ax, jb, bv, s2, s3, s4, jc, s5 int32
	var s6, eD, s7, cK, s8, bw, s9, ta, jd, tb, cL, tc, je, td, cM, te int32
	var tf, tg, eE, th, eF, ti, tj, tk, cN, cO, cP, tl, tm, tn, to, tp int32
	var tq, eG, tr, ts, tt, jf, tu, jg, ay, eH, C, H, I, tv, tw, tx int32
	var E, ai, ty, jh, tz, tA, tB, cQ, tC, ji, bx, tD, cR, tE, tF, tG int32
	var tH, tI, by, tJ, tK, tL, tM, tN, eI, cS, jj, eJ, jk, tO, tP, tQ int32
	var tR, tS, tT, tU, eK, tV, jl, eL, eM, eN, tW, jm, tX, tY, aO, tZ int32
	var jn, t0, t1, jo, eO, t2, jp, t3, t4, jq, jr, js, t5, t6, t7, t8 int32
	var t9, ua, bz, ub, uc, ud, jt, ue, cT, uf, ug, bA, uh, ju, ui, uj int32
	var uk, ul, um, eP, un, uo, up, eQ, eR, jv, uq, ur, us, ut, uu, uv int32
	var uw, eS, ux, uy, bB, uz, cU, cV, uA, jw, uB, uC, jx, uD, cW, uE int32
	var eT, uF, uG, jy, uH, jz, jA, uI, uJ, uK, uL, uM, uN, eU, uO, uP int32
	var uQ, jB, uR, cX, uS, uT, uU, uV, uW, uX, uY, uZ, eV, u0, u1, u2 int32
	var u3, u4, u5, u6, u7, jC, u8, u9, va, vb, vc, vd, ve, jD, vf, vg int32
	var vh, vi, vj, vk, vl, aj, bC, aP, vm, cY, vn, vo, vp, cZ, vq, jE int32
	var jF, jG, jH, jI, vr, vs, vt, vu, jJ, jK, vv, vw, jL, jM, jN, jO int32
	var jP, jQ, eW, eX, eY, eZ, e0, e1, e2, vx, bD, jR, jS, e3, e4, e5 int32
	var e6, e7, c0, vy, vz, vA, jT, c1, e8, e9, aQ, az, fa, fb, fc, fd int32
	var S, fe, ff, fg, fh, vB, aR, aS, T, ak, U, V, W, X, vC, vD int32
	var vE, c2, vF, vG, vH, vI, vJ, c3, vK, vL, vM, vN, al, aT, bE, jU int32
	var vO, vP, vQ, vR, vS, vT, vU, fi, vV, aU, vW, vX, jV, jW, jX, c4 int32
	var c5, vY, fj, jY, vZ, jZ, v0, v1, v2, j0, v3, j1, c6, c7, v4, v5 int32
	var fk, v6, j2, v7, v8, j3, j4, j5, j6, v9, wa, wb, wc, wd, we, c8 int32
	var wf, wg, wh, j7, wi, c9, wj, wk, wl, wm, wn, da, aV, am, an, wo int32
	var wp, wq, aA, wr, db, ws, wt, wu, wv, ww, dc, wx, wy, wz, wA, ao int32
	var aW, bF, j8, wB, wC, wD, wE, wF, wG, wH, fl, wI, aX, wJ, wK, j9 int32
	var ka, kb, dd, de, wL, fm, kc, wM, kd, wN, wO, wP, ke, wQ, kf, df int32
	var dg, wR, wS, fn, wT, kg, wU, wV, kh, ki, kj, kk, wW, wX, wY, wZ int32
	var w0, w1, dh, w2, w3, w4, kl, w5, fo, w6, aY, w7, bG, w8, km, w9 int32
	var aZ, xa, xb, xc, xd, xe, a0, xf, xg, xh, xi, xj, xk, Z, kn, fp int32
	var ko, kp, kq, xl, xm, xn, xo, xp, xq, xr, kr, xs, xt, xu, xv, ks int32
	var kt, xw, fq, ku, fr, xx, kv, kw, di, bH, fs, kx, xy, xz, xA, ft int32
	var xB, ky, xC, xD, xE, xF, fu, kz, xG, xH, xI, xJ, xK, xL, xM, xN int32
	var xO, xP, a1, xQ, xR, xS, xT, xU, xV, dj, xW, xX, xY, dk, fv, xZ int32
	var aB, kA, bI, kB, dl, dm, dn, do, dp, dq, dr, x0, x1, x2, a2, a3 int32
	var x3, x4, x5, kC, x6, x7, x8, ds, x9, kD, kE, ya, yb, fw, kF, fx int32
	var yc, yd, dt, ye, yf, du, yg, yh, yi, dv, yj, kG, kH, yk, yl, fy int32
	var kI, kJ, ym, kK, yn, kL, fz, fA, kM, yo, kN, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, yp, yq, dw, yr, ys, yt, kO, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, yu, yv, dx, yw, yx, yy, kP, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, yz, yA, dy, yB, yC, yD, f5, dz, aC int32
	var a4, aD, a5, a6, a7, a8, a9, ba, yE, dA, yF, dB, yG, yH, yI, yJ int32
	var yK, bJ, yL, yM, yN, yO, yP, f6, dC, kQ, f7, kR, yQ, yR, yS, yT int32
	var yU, yV, yW, f8, yX, kS, f9, ga, gb, yY, kT, yZ, y0, bb, y1, kU int32
	var y2, y3, kV, gc, y4, kW, y5, y6, kX, kY, kZ, y7, y8, y9, za, zb int32
	var zc, bK, zd, ze, zf, k0, zg, dD, zh, zi, bL, zj, k1, zk, zl, zm int32
	var zn, zo, gd, zp, zq, zr, ge, gf, k2, zs, zt, zu, zv, zw, zx, zy int32
	var gg, zz, zA, bM, zB, dE, dF, zC, k3, zD, zE, k4, zF, dG, zG, gh int32
	var zH, zI, k5, zJ, k6, k7, zK, zL, zM, zN, zO, zP, gi, zQ, zR, zS int32
	var k8, zT, dH, zU, zV, zW, zX, zY, zZ, z0, z1, gj, z2, z3, z4, z5 int32
	var z6, z7, z8, z9, k9, Aa, Ab, Ac, Ad, Ae, Af, Ag, la, Ah, Ai, Aj int32
	var Ak, Al, Am, An, lb, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Ao int32
	var Ap, dI, Aq, Ar, As, gv, dJ, gw, dK, aE, dL, gx, gy, gz, gA, gB int32
	var gC, gD, At, lc, Au, Av, Aw, Ax, Ay, dM, Az, AA, AB, AC, bc, gE int32
	var gF, gG, AD, AE, AF, AG, AH, AI, AJ, bN, AK, ld, AL, AM, aF, AN int32
	var le, AO, AP, lf, AQ, AR, lg, AS, AT, dN, AU, AV, AW, lh, AX, dO int32
	var dP, dQ, AY, AZ, A0, A1, A2, A3, dR, A4, A5, A6, li, A7, gH, A8 int32
	var A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, gI, Bh, Bi, Bj, Bk, Bl, Bm, Bn int32
	var Bo, lj, Bp, Bq, Br, Bs, Bt, Bu, Bv, lk, Bw, Bx, By, Bz, BA, BB int32
	var BC, f, g, h, i, j, k, l, n, o, p, q, r, s, t, BD int32
	var BE, BF, BG, BH, BI, F, BJ, BK, BL int32
	var bO, bP int64
	J = 0
	ll = m.G1
	if ll == 2 {
		goto ac
	}
	aa = l0
	Y = l1
	d = l2
	dS = J
	gJ = J
	K = J
	L = J
	aG = J
	N = J
	O = J
	P = J
	Q = J
	R = J
ad:
	lD = m.G1
	if lD == 2 {
		goto ae
	}
	e = J
af:
	lK = m.G1
	if lK == 0 {
		goto ag
	}
	c = gJ
ah:
	lM = m.G1
	gL = 0
	if base.B2i32(lM == gL)|base.B2i32(e == gL) != 0 {
		goto ai
	}
	bX = dS
aj:
	mu = m.G1
	if mu == 0 {
		goto ak
	}
	bY = bX
al:
	mv = m.G1
	if mv == 0 {
		goto am
	}
	bZ = bY
an:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 1) != 0 {
		goto ao
	}
	u = aG
ap:
	m4 = m.G1
	if m4 == 0 {
		goto aq
	}
	be = bZ
ar:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(e == 2) != 0 {
		goto as
	}
	b7 = aa
at:
	nK = m.G1
	if nK == 0 {
		goto au
	}
	dZ = b7
	aL = Y
av:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(e == 3) != 0 {
		goto aw
	}
	y = dZ
ax:
	nP = m.G1
	if nP == 0 {
		goto ay
	}
	b8 = aL
	d2 = be
az:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(e == 4) != 0 {
		goto aA
	}
	d3 = b8
aB:
	nU = m.G1
	if nU == 0 {
		goto aC
	}
	hv = d3
	hw = O
	hx = P
	hy = Q
	x = R
aD:
	z = y
	v = hv
	hz = d2
	hA = K
	bg = L
	B = N
	ae = hw
	G = hx
	w = hy
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = m.G1
	if nV == 0 {
		goto aF
	}
	b9 = hz
	ca = hA
aG:
	nX = m.G1
	if nX == 0 {
		goto aH
	}
	cc = b9
aI:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(e == 5) != 0 {
		goto aJ
	}
	A = ca
aK:
	oy = m.G1
	if oy != 0 {
		goto aL
	}
	cd = base.B2i32(A == 2)
aM:
	oz = m.G1
	if oz == 0 {
		goto aN
	}
	cf = cd
	d9 = bg
aO:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 6) != 0 {
		goto aP
	}
	aM = cf
aQ:
	oI = m.G1
	if oI != 0 {
		goto aR
	}
	ap = base.B2i32(aM < 0)
aS:
	oJ = m.G1
	if oJ == 0 {
		goto aT
	}
	cg = aM
	ch = ae
aU:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(e == 7) != 0 {
		goto aV
	}
	cj = cg
aW:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(e == 8) != 0 {
		goto aX
	}
	ee = cj
aY:
	pQ = m.G1
	if pQ == 0 {
		goto aZ
	}
	ck = ee
	cl = ch
a0:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(e == 9) != 0 {
		goto a1
	}
	ek = ck
a2:
	qC = m.G1
	if qC == 0 {
		ag = ek
		ah = cl
		goto a3
	}
	is = ek
	el = cl
a4:
	qD = m.G1
	if qD == 0 {
		goto a5
	}
	it = is
a6:
	ag = it
	ah = el
a3:
	qF = m.G1
	if qF == 0 {
		goto a7
	}
	cu = A
a8:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
	aN = cu
ba:
	qM = m.G1
	if qM != 0 {
		goto bb
	}
	at = base.B2i32(aN < 0)
bc:
	qN = m.G1
	if qN == 0 {
		goto bd
	}
	cv = aN
	cw = G
be:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(e == 11) != 0 {
		goto bf
	}
	cy = cv
bg:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(e == 12) != 0 {
		goto bh
	}
	er = cy
bi:
	rU = m.G1
	if rU == 0 {
		goto bj
	}
	bo = er
	cz = cw
bk:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(e == 13) != 0 {
		goto bl
	}
	ex = at
bm:
	sG = m.G1
	if sG == 0 {
		ay = ag
		eH = bo
		C = ex
		H = ah
		I = cz
		goto k
	}
	i2 = bo
	i3 = ex
	cH = cz
bn:
	sH = m.G1
	if sH == 0 {
		goto bo
	}
	i5 = ag
	i6 = i2
	ey = i3
	ez = ah
	eA = cH
bp:
	sJ = m.G1
	if sJ == 0 {
		goto bq
	}
	eB = i5
	cI = i6
br:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(e == 14) != 0 {
		goto bs
	}
	jg = ey
bt:
	ay = eB
	eH = cI
	C = jg
	H = ez
	I = eA
k:
	tv = m.G1
	if tv == 0 {
		goto bu
	}
	E = eH
	ai = B
bv:
	ty = m.G1
	if ai != 0 {
		goto bw
	}
	jh = 1
bx:
	if jh != 0 {
		goto by
	}
	aj = z
	bC = v
	aP = ay
bz:
	vm = m.G1
	if vm == 0 {
		goto bA
	}
	cY = ai
bB:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(e == 19) != 0 {
		goto bC
	}
	cZ = cY
bD:
	vq = m.G1
	if vq == 0 {
		goto bE
	}
	jM = aP
	jN = E
	jO = C
	jP = cZ
	jQ = w
bF:
	eW = aj
	eX = bC
	eY = jM
	eZ = jN
	e0 = jO
	e1 = jP
	e2 = jQ
bG:
	vx = m.G1
	if vx == 0 {
		goto bH
	}
	bD = eW
	jR = eX
	jS = eY
	e3 = eZ
	e4 = e0
	e5 = e1
	e6 = H
	e7 = I
	c0 = e2
bI:
	vy = m.G1
	if vy == 0 {
		goto bJ
	}
	aQ = bD
	az = jR
	fa = jS
	fb = e3
	fc = e4
	fd = u
	S = e5
	fe = e6
	ff = e7
	fg = c0
	fh = x
l:
	vB = m.G1
	if vB == 0 {
		goto bK
	}
	aR = fa
	aS = fb
	T = fc
	ak = fd
	U = fe
	V = ff
	W = fg
	X = fh
bL:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(e == 20) != 0 {
		goto bM
	}
bN:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(e == 21) != 0 {
		goto bO
	}
	c9 = aQ
bP:
	wj = m.G1
	if wj == 0 {
		goto bQ
	}
	da = c9
	aV = az
	am = aR
	an = aS
bR:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(e == 22) != 0 {
		goto bS
	}
	aA = da
bT:
	wr = m.G1
	if base.B2i32(wr == 0)|base.B2i32(e == 23) != 0 {
		goto bU
	}
	fo = ak
bV:
	w6 = m.G1
	if w6 != 0 {
		goto bW
	}
	aY = base.B2i32(fo == 0)
bX:
	w7 = m.G1
	if w7 == 0 {
		goto bY
	}
	bG = aV
bZ:
	w8 = m.G1
	if bG != 0 {
		goto b0
	}
	km = 1
b1:
	if km != 0 {
		goto b2
	}
b3:
	xU = m.G1
	if xU == 0 {
		goto b4
	}
	dj = aA
b5:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(e == 25) != 0 {
		goto b6
	}
b7:
	xY = m.G1
	if xY == 0 {
		goto b8
	}
	dk = dj
	fv = bG
b9:
	xZ = m.G1
	if xZ|dk == 0 {
		gv = dk
		dJ = fv
		gw = d
		dK = am
		aE = c
		dL = an
		gx = T
		gy = aY
		gz = S
		gA = U
		gB = V
		gC = W
		gD = X
		goto ca
	}
	aB = dk
	kA = fv
	bI = am
	kB = an
	dl = T
	dm = aY
	dn = S
	do = U
	dp = V
	dq = W
	dr = X
cb:
	x0 = m.G1
	if x0 == 0 {
		goto cc
	}
	a2 = kA
	a3 = kB
cd:
	x3 = m.G1
	if x3|a3 == 0 {
		goto ce
	}
	x5 = m.G1
	if a2 != 0 {
		goto cf
	}
	kC = 1
cg:
	if kC != 0 {
		goto ch
	}
	fx = a2
ci:
	yc = m.G1
	if yc == 0 {
		goto cj
	}
	dt = bI
ck:
	ye = m.G1
	if ye == 0 {
		goto cl
	}
	du = dt
cm:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(e == 27) != 0 {
		goto cn
	}
	dv = du
co:
	yj = m.G1
	if yj == 0 {
		goto cp
	}
	kI = dv
cq:
	kJ = kI
cr:
	ym = m.G1
	if ym == 0 {
		goto cs
	}
	kL = a3
ct:
	fz = fx
	fA = kJ
	kM = kL
cu:
	yo = m.G1
	if yo == 0 {
		goto cv
	}
	kN = aB
	fB = fz
	fC = fA
	fD = kM
	fE = dl
	fF = dm
	fG = dn
	fH = do
	fI = dp
	fJ = dq
	fK = dr
cw:
	yp = m.G1
	if yp == 0 {
		goto cx
	}
	dw = kN
cy:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(e == 28) != 0 {
		goto cz
	}
cA:
	yt = m.G1
	if yt == 0 {
		goto cB
	}
	kO = dw
	fL = fB
	fM = fC
	fN = fD
	fO = fE
	fP = fF
	fQ = fG
	fR = fH
	fS = fI
	fT = fJ
	fU = fK
cC:
	yu = m.G1
	if yu == 0 {
		goto cD
	}
	dx = kO
cE:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(e == 29) != 0 {
		goto cF
	}
cG:
	yy = m.G1
	if yy == 0 {
		goto cH
	}
	kP = dx
	fV = fL
	fW = fM
	fX = fN
	fY = fO
	fZ = fP
	f0 = fQ
	f1 = fR
	f2 = fS
	f3 = fT
	f4 = fU
cI:
	yz = m.G1
	if yz == 0 {
		goto cJ
	}
	dy = kP
cK:
	yB = m.G1
	if base.B2i32(yB == 0)|base.B2i32(e == 30) != 0 {
		goto cL
	}
cM:
	yD = m.G1
	if yD == 0 {
		goto cN
	}
	f5 = dy
	dz = fV
	aC = fW
	a4 = fX
	aD = fY
	a5 = fZ
	a6 = f0
	a7 = f1
	a8 = f2
	a9 = f3
	ba = f4
m:
	yE = m.G1
	if yE == 0 {
		goto cO
	}
	dA = f5
cP:
	yF = m.G1
	if base.B2i32(yF == 0)|base.B2i32(e == 31) != 0 {
		goto cQ
	}
	dD = dA
cR:
	zh = m.G1
	if zh == 0 {
		goto cS
	}
	bL = dz
cT:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(e == 32) != 0 {
		goto cU
	}
	dH = dD
cV:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(e == 33) != 0 {
		goto cW
	}
cX:
	An = m.G1
	if An == 0 {
		goto cY
	}
	lb = dH
	gk = bL
	gl = aC
	gm = a4
	gn = aD
	gp = a5
	gq = a6
	gr = a7
	gs = a8
	gt = a9
	gu = ba
cZ:
	Ao = m.G1
	if Ao == 0 {
		goto c0
	}
	dI = lb
c1:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(e == 34) != 0 {
		goto c2
	}
c3:
	As = m.G1
	if As == 0 {
		goto c4
	}
	gv = dI
	dJ = gk
	gw = d
	dK = gl
	aE = c
	dL = gm
	gx = gn
	gy = gp
	gz = gq
	gA = gr
	gB = gs
	gC = gt
	gD = gu
ca:
	At = m.G1
	if base.B2i32(At == 0)|base.B2i32(e == 35) != 0 {
		goto c5
	}
	gH = gv
c6:
	A8 = m.G1
	if A8 == 0 {
		goto c7
	}
c8:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(e == 36) != 0 {
		goto c9
	}
da:
	BC = m.G1
	if BC == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 52
	lp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(D)))
	lr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(D)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(D)+20))
	lv = *(*int32)(unsafe.Add(a, uint32(D)+24))
	lw = *(*int32)(unsafe.Add(a, uint32(D)+28))
	lx = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ly = *(*int32)(unsafe.Add(a, uint32(D)+36))
	lz = *(*int32)(unsafe.Add(a, uint32(D)+40))
	lA = *(*int32)(unsafe.Add(a, uint32(D)+44))
	lB = *(*int32)(unsafe.Add(a, uint32(D)+48))
	lC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = lq
	Y = lC
	d = lr
	dS = ls
	gJ = lt
	K = lu
	L = lv
	aG = lw
	N = lx
	O = ly
	P = lz
	Q = lA
	R = lB
	goto ad
a:
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = t
	BF = m.G2
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BH + 4
	BI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = s
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + 52
	m.StepsLeft = b
	return 0
ae:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	e = lJ
	goto af
ag:
	lL = m.G0
	gK = lL - 80
	m.G0 = gK
	c = gK
	goto ah
ai:
	bQ = 0
	lN = m.G1
	if lN == 2 {
		goto dc
	}
	ab = d
	aH = 18079168
	bd = bQ
	gM = bQ
dd:
	lW = m.G1
	if lW == 2 {
		goto de
	}
	dT = bQ
df:
	l6 = m.G1
	if l6 != 0 {
		goto dg
	}
	aI = base.B2i32(ab == 0)
dh:
	l7 = m.G1
	if l7 == 0 {
		goto di
	}
	gP = bQ
	bS = bd
	bT = aI
dj:
	l9 = m.G1
	if l9 == 0 {
		goto dk
	}
dl:
	ma = m.G1
	gR = 0
	if base.B2i32(ma == gR)|base.B2i32(dT == gR) != 0 {
		goto dm
	}
dn:
	mc = m.G1
	if mc == 0 {
		goto do
	}
dp:
	md = m.G1
	if md == 0 {
		goto dq
	}
	bU = bS
	bV = bT
f:
	mf = m.G1
	if mf == 0 {
		goto dr
	}
	dV = aH
ds:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(dT == 1) != 0 {
		goto dt
	}
du:
	mj = m.G1
	if mj == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mt = m.G1
	if mt == 1 {
		f = aa
		g = Y
		h = d
		i = dS
		j = c
		k = K
		l = L
		n = aG
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 0
		goto a
	}
	bX = gZ
	goto aj
dc:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 16
	lR = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bR)))
	lT = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ab = lS
	aH = lT
	bd = lV
	gM = lU
	goto dd
o:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = gY
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ab
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = gW
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 16
	gZ = 0
	goto n
de:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	dT = l5
	goto df
dg:
	aI = gM
	goto dh
di:
	if aI != 0 {
		bU = bd
		bV = aI
		goto f
	}
	if ab&3 != 0 {
		bU = bd
		bV = aI
		goto f
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l8&31 != 12 {
		bU = bd
		bV = aI
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	gO = gN & -2
	gP = gO
	bS = gN
	bT = gO
	goto dj
dk:
	dU = gP
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == dU {
		goto dp
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dU+52)))
	if gQ != 0 {
		dU = gQ
		goto dw
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn3913(m, bT, aH)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		gV = aH
		gW = bS
		gX = bT
		gY = 0
		goto o
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	gS = ab + 20
	if bS&1 != 0 {
		goto dx
	}
	me = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = me
dy:
	gZ = gT
	goto n
dx:
	gT = gS
	goto dy
dr:
	mg = *(*int32)(unsafe.Add(a, uint32(aH)))
	dV = mg
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3914(m, ab, dV)
	a = m.M
	b = m.StepsLeft
	gU = 1
	mi = m.G1
	if mi == gU {
		gV = dV
		gW = bU
		gX = bV
		gY = gU
		goto o
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if bX != 0 {
		kN = aa
		fB = Y
		fC = bX
		fD = K
		fE = L
		fF = aG
		fG = N
		fH = O
		fI = P
		fJ = Q
		fK = R
		goto cw
	}
	bY = base.B2i32(aa != 1)
	goto al
am:
	if bY != 0 {
		aQ = aa
		az = Y
		fa = bY
		fb = K
		fc = L
		fd = aG
		S = N
		fe = O
		ff = P
		fg = Q
		fh = R
		goto l
	}
	mw = *(*int32)(unsafe.Add(a, uint32(Y)))
	bZ = mw
	goto an
ao:
	g0 = 0
	my = m.G1
	if my == 2 {
		goto dz
	}
	ac = bZ
dA:
	mF = m.G1
	if mF == 2 {
		goto dB
	}
	g1 = g0
dC:
	mM = m.G1
	if mM != 0 {
		goto dD
	}
	g2 = base.B2i32(ac == 0)
dE:
	mN = m.G1
	if mN == 0 {
		goto dF
	}
dG:
	mP = m.G1
	g3 = 0
	if base.B2i32(mP == g3)|base.B2i32(g1 == g3) != 0 {
		goto dH
	}
	g4 = ac
dI:
	g5 = g4
dJ:
	mS = m.G1
	if mS == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g8 = 1
	m3 = m.G1
	if m3 == g8 {
		f = aa
		g = Y
		h = d
		i = bZ
		j = c
		k = K
		l = L
		n = aG
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = g8
		goto a
	}
	u = g7
	goto ap
dz:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	ac = mE
	goto dA
dL:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	g6 = 4
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + g6
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = ac
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + g6
	g7 = 0
	goto p
dB:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	g1 = mL
	goto dC
dD:
	g2 = g0
	goto dE
dF:
	if g2 != 0 {
		goto q
	}
	if ac&3 != 0 {
		goto q
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mO&31 == 7 {
		g5 = ac
		goto dJ
	}
q:
	goto dG
dH:
	m.StepsLeft = b - 1
	mQ = Fn5987(m, ac, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto dL
	}
	g4 = mQ
	goto dI
dK:
	g7 = g5
	goto p
aq:
	g9 = base.B2i32(u == 2)
	if u == 2 {
		aQ = aa
		az = Y
		fa = g9
		fb = K
		fc = L
		fd = u
		S = N
		fe = O
		ff = P
		fg = Q
		fh = R
		goto l
	}
	be = g9
	goto ar
as:
	b0 = 0
	m6 = m.G1
	if m6 == 2 {
		goto dM
	}
	ad = d
	aJ = 18079168
	bf = b0
	ha = b0
dN:
	nf = m.G1
	if nf == 2 {
		goto dO
	}
	dW = b0
dP:
	nm = m.G1
	if nm != 0 {
		goto dQ
	}
	aK = base.B2i32(ad == 0)
dR:
	nn = m.G1
	if nn == 0 {
		goto dS
	}
	hd = b0
	b2 = bf
	b3 = aK
dT:
	np = m.G1
	if np == 0 {
		goto dU
	}
dV:
	nq = m.G1
	hf = 0
	if base.B2i32(nq == hf)|base.B2i32(dW == hf) != 0 {
		goto dW
	}
dX:
	ns = m.G1
	if ns == 0 {
		goto dY
	}
dZ:
	nt = m.G1
	if nt == 0 {
		goto d0
	}
	b4 = b2
	b5 = b3
g:
	nv = m.G1
	if nv == 0 {
		goto d1
	}
	dY = aJ
d2:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(dW == 1) != 0 {
		goto d3
	}
d4:
	nz = m.G1
	if nz == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	nJ = m.G1
	if nJ == 1 {
		f = aa
		g = Y
		h = d
		i = be
		j = c
		k = K
		l = L
		n = u
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 2
		goto a
	}
	b7 = hn
	goto at
dM:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 16
	na = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(b1)))
	nc = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ad = nb
	aJ = nc
	bf = ne
	ha = nd
	goto dN
s:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = hm
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ad
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = hl
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = hk
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 16
	hn = 0
	goto r
dO:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	dW = nl
	goto dP
dQ:
	aK = ha
	goto dR
dS:
	if aK != 0 {
		b4 = bf
		b5 = aK
		goto g
	}
	if ad&3 != 0 {
		b4 = bf
		b5 = aK
		goto g
	}
	no = *(*int32)(unsafe.Add(a, uint32(ad)))
	if no&31 != 12 {
		b4 = bf
		b5 = aK
		goto g
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	hc = hb & -2
	hd = hc
	b2 = hb
	b3 = hc
	goto dT
dU:
	dX = hd
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == dX {
		goto dZ
	}
	he = *(*int32)(unsafe.Add(a, uint32(dX+52)))
	if he != 0 {
		dX = he
		goto d6
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn3913(m, b3, aJ)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		hj = aJ
		hk = b2
		hl = b3
		hm = 0
		goto s
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	hg = ad + 20
	if b2&1 != 0 {
		goto d7
	}
	nu = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = nu
d8:
	hn = hh
	goto r
d7:
	hh = hg
	goto d8
d1:
	nw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dY = nw
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn3914(m, ad, dY)
	a = m.M
	b = m.StepsLeft
	hi = 1
	ny = m.G1
	if ny == hi {
		hj = dY
		hk = b4
		hl = b5
		hm = hi
		goto s
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if b7 != 0 {
		kO = b7
		fL = Y
		fM = be
		fN = K
		fO = L
		fP = u
		fQ = N
		fR = O
		fS = P
		fT = Q
		fU = R
		goto cC
	}
	ho = *(*int32)(unsafe.Add(a, uint32(u)))
	if ho&8192 != 0 {
		goto d9
	}
	hq = u + 12
	nL = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = hq
	hs = nL
ea:
	dZ = hr
	aL = hs
	goto av
d9:
	hp = int32(uint32(ho) >> 15)
	hr = hp
	hs = hp & 127
	goto ea
aw:
	m.StepsLeft = b - 1
	nN = Fn4485(m, 108)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		f = dZ
		g = aL
		h = d
		i = be
		j = c
		k = K
		l = L
		n = u
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 3
		goto a
	}
	y = nN
	goto ax
ay:
	ht = 17010062
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ht
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ht
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = bO
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = hu
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = hu
	d0 = 1
	nQ = base.B2i32(d0 < aL)
	if d0 < aL {
		goto eb
	}
	d1 = d0
ec:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = d1
	b8 = d1
	d2 = nQ
	goto az
eb:
	d1 = aL
	goto ec
aA:
	m.StepsLeft = b - 1
	nS = Fn4430(m, b8, 24)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = y
		g = b8
		h = d
		i = d2
		j = c
		k = K
		l = L
		n = u
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 4
		goto a
	}
	d3 = nS
	goto aB
aC:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(y)+76)) = bP
	*(*int64)(unsafe.Add(a, uint32(y)+84)) = bP
	*(*int64)(unsafe.Add(a, uint32(y)+92)) = bP
	*(*int64)(unsafe.Add(a, uint32(y)+100)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = 3
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = d3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = y
	d4 = 0
	hv = d4
	hw = d4
	hx = d4
	hy = 1
	x = u + 12
	goto aD
aF:
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	hC = 0
	hD = base.B2i32(hB&8192 == hC)
	if hD == hC {
		goto ed
	}
	nW = *(*int32)(unsafe.Add(a, uint32(x)))
	hE = nW
ee:
	b9 = base.B2i32(hE <= v)
	ca = hD
	goto aG
ed:
	hE = int32(uint32(hB)>>15) & 127
	goto ee
aH:
	if b9 != 0 {
		bD = z
		jR = v
		jS = b9
		e3 = ca
		e4 = bg
		e5 = B
		e6 = ae
		e7 = G
		c0 = w
		goto bI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)))
	if hF&8192 != 0 {
		goto ef
	}
	nY = *(*int32)(unsafe.Add(a, uint32(u+20)))
	nZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	hG = nY
	cb = nZ
eg:
	d5 = 2
	if cb == 0 {
		bh = d5
		goto h
	}
	if v < 0 {
		goto eh
	}
	if cb <= v {
		bh = d5
		goto h
	}
	hI = v
ei:
	n0 = *(*int32)(unsafe.Add(a, uint32(hG+hI<<2)))
	bh = n0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bh
	cc = bh
	goto aI
ef:
	hG = u + 12
	cb = int32(uint32(hF)>>15) & 127
	goto eg
eh:
	hH = cb + v
	if 0 <= hH {
		hI = hH
		goto ei
	}
	bh = d5
	goto h
aJ:
	hJ = 0
	n2 = m.G1
	if n2 == 2 {
		goto ej
	}
	af = cc
ek:
	n9 = m.G1
	if n9 == 2 {
		goto el
	}
	hK = hJ
em:
	og = m.G1
	if og != 0 {
		goto en
	}
	hL = base.B2i32(af == 0)
eo:
	oh = m.G1
	if oh == 0 {
		goto ep
	}
eq:
	oj = m.G1
	hM = 0
	if base.B2i32(oj == hM)|base.B2i32(hK == hM) != 0 {
		goto er
	}
	hN = af
es:
	hO = hN
et:
	om = m.G1
	if om == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ox = m.G1
	if ox == 1 {
		f = z
		g = v
		h = d
		i = cc
		j = c
		k = ca
		l = bg
		n = u
		o = B
		p = ae
		q = G
		r = w
		s = x
		t = 5
		goto a
	}
	A = hQ
	goto aK
ej:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	af = n8
	goto ek
ev:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = 0
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(op))) = or + hP
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = af
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + hP
	hQ = 0
	goto t
el:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 4
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	hK = of
	goto em
en:
	hL = hJ
	goto eo
ep:
	if hL != 0 {
		goto u
	}
	if af&3 != 0 {
		goto u
	}
	oi = *(*int32)(unsafe.Add(a, uint32(af)))
	if oi&31 == 7 {
		hO = af
		goto et
	}
u:
	goto eq
er:
	m.StepsLeft = b - 1
	ok = Fn5987(m, af, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		goto ev
	}
	hN = ok
	goto es
eu:
	hQ = hO
	goto t
aL:
	cd = cc
	goto aM
aN:
	if cd != 0 {
		i5 = cd
		i6 = A
		ey = bg
		ez = ae
		eA = G
		goto bp
	}
	hR = *(*int32)(unsafe.Add(a, uint32(A)))
	hS = 0
	d6 = base.B2i32(hR&8192 == hS)
	if d6 == hS {
		goto ew
	}
	oA = *(*int32)(unsafe.Add(a, uint32(A+12)))
	d7 = oA
ex:
	oB = base.B2i32(d7 != 2)
	if d7 != 2 {
		kP = z
		fV = v
		fW = oB
		fX = A
		fY = d6
		fZ = u
		f0 = B
		f1 = ae
		f2 = G
		f3 = w
		f4 = x
		goto cI
	}
	hT = *(*int32)(unsafe.Add(a, uint32(A)))
	if hT&8192 != 0 {
		goto ey
	}
	oC = *(*int32)(unsafe.Add(a, uint32(A+20)))
	oD = *(*int32)(unsafe.Add(a, uint32(A+12)))
	hU = oC
	d8 = oD
ez:
	hV = 2
	if d8 == 0 {
		ce = hV
		goto v
	}
	if d8 <= 0 {
		ce = hV
		goto v
	}
	oE = *(*int32)(unsafe.Add(a, uint32(hU+0)))
	ce = oE
v:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	cf = ce
	d9 = d6
	goto aO
ew:
	d7 = int32(uint32(hR)>>15) & 127
	goto ex
ey:
	hU = A + 12
	d8 = int32(uint32(hT)>>15) & 127
	goto ez
aP:
	m.StepsLeft = b - 1
	oG = Fn3460(m, cf)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		f = z
		g = v
		h = d
		i = cf
		j = c
		k = A
		l = d9
		n = u
		o = B
		p = ae
		q = G
		r = w
		s = x
		t = 6
		goto a
	}
	aM = oG
	goto aQ
aR:
	ap = d9
	goto aS
aT:
	if ap == 0 {
		goto eA
	}
	hY = ae
eB:
	cg = c + 72
	ch = hY
	goto aU
eA:
	hW = 0
	if aM < hW {
		bi = hW
		goto w
	}
	hX = aM & 16777215
	oK = *(*int32)(unsafe.Add(a, _consts[59]))
	if oK <= hX {
		bi = 0
		goto w
	}
	oL = *(*int32)(unsafe.Add(a, uint32(hX<<4)+uint32(_consts[60])))
	bi = oL
w:
	if bi != 0 {
		is = aM
		el = bi
		goto a4
	}
	hY = bi
	goto eB
aV:
	ea = 0
	oN = m.G1
	if oN == 2 {
		goto eC
	}
	ci = cg
	h0 = ea
eD:
	oU = m.G1
	if oU == 2 {
		goto eE
	}
	h1 = ea
eF:
	o1 = m.G1
	if o1 == 0 {
		goto eG
	}
	aq = h0
	h3 = ea
eH:
	o2 = m.G1
	if o2 == 0 {
		goto eI
	}
eJ:
	o4 = m.G1
	h4 = 0
	if base.B2i32(o4 == h4)|base.B2i32(h1 == h4) != 0 {
		goto eK
	}
	eb = aq
eL:
	o7 = m.G1
	if o7 == 0 {
		goto eM
	}
eN:
	h5 = eb
eO:
	o8 = m.G1
	if o8 == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pi = m.G1
	if pi == 1 {
		f = z
		g = v
		h = d
		i = cg
		j = c
		k = A
		l = ap
		n = u
		o = B
		p = ch
		q = G
		r = w
		s = x
		t = 7
		goto a
	}
	cj = h7
	goto aW
eC:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 8
	oR = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	ci = oS
	h0 = oT
	goto eD
eQ:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = 0
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	pe = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = ci
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = aq
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 8
	h7 = 0
	goto x
eE:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	h1 = o0
	goto eF
eG:
	h2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	aq = h2
	h3 = base.B2i32(h2 == 0)
	goto eH
eI:
	if h3 != 0 {
		goto y
	}
	if aq&3 != 0 {
		goto y
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o3&31 == 5 {
		h5 = aq
		goto eO
	}
y:
	goto eJ
eK:
	m.StepsLeft = b - 1
	o5 = Fn5985(m, aq, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		goto eQ
	}
	eb = o5
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eb
	goto eN
eP:
	h7 = h5
	goto x
aX:
	h8 = 0
	pk = m.G1
	if pk == 2 {
		goto eR
	}
	ar = cj
	ia = h8
eS:
	pr = m.G1
	if pr == 2 {
		goto eT
	}
	ib = h8
eU:
	py = m.G1
	if py == 0 {
		goto eV
	}
	ec = ia
eW:
	pA = m.G1
	if pA == 0 {
		goto eX
	}
	ed = ec
eY:
	pC = m.G1
	ic = 0
	if base.B2i32(pC == ic)|base.B2i32(ib == ic) != 0 {
		goto eZ
	}
	ie = ar
e0:
	ig = ie
e1:
	pF = m.G1
	if pF == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pP = m.G1
	if pP == 1 {
		f = z
		g = v
		h = d
		i = cj
		j = c
		k = A
		l = ap
		n = u
		o = B
		p = ch
		q = G
		r = w
		s = x
		t = 8
		goto a
	}
	ee = ii
	goto aY
eR:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 8
	po = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(h9)))
	pq = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	ar = pp
	ia = pq
	goto eS
e3:
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = 0
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 4
	pL = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ar
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = ed
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 8
	ii = 0
	goto z
eT:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	ib = px
	goto eU
eV:
	pz = *(*int32)(unsafe.Add(a, uint32(ar)))
	ec = base.B2i32(pz&18432 == 2048)
	goto eW
eX:
	if ec != 0 {
		ig = ar
		goto e1
	}
	m.StepsLeft = b - 1
	pB = Fn5948(m, ar)
	a = m.M
	b = m.StepsLeft
	ed = pB
	goto eY
eZ:
	id = 1
	m.StepsLeft = b - 1
	pD = Fn7422(m, ed, ar, id)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == id {
		goto e3
	}
	ie = pD
	goto e0
e2:
	ii = ig
	goto z
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ee
	ck = c + 72
	cl = 0
	goto a0
a1:
	cm = 0
	pS = m.G1
	if pS == 2 {
		goto e4
	}
	bj = ck
	ij = cm
	ik = cm
e5:
	p0 = m.G1
	if p0 == 2 {
		goto e6
	}
	bk = cm
e7:
	p7 = m.G1
	if p7 == 0 {
		goto e8
	}
	as = ij
	in = cm
	bl = ik
e9:
	p9 = m.G1
	if p9 == 0 {
		goto fa
	}
fb:
	qb = m.G1
	io = 0
	if base.B2i32(qb == io)|base.B2i32(bk == io) != 0 {
		goto fc
	}
	eg = as
fd:
	qe = m.G1
	if qe == 0 {
		goto fe
	}
ff:
	cn = eg
fg:
	qf = m.G1
	if qf != 0 {
		goto fh
	}
	bm = bl + 12
fi:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(bk == 1) != 0 {
		goto fj
	}
	co = cn
fk:
	qj = m.G1
	if qj == 0 {
		goto fl
	}
	cp = co
fm:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(bk == 2) != 0 {
		goto fn
	}
fo:
	qn = m.G1
	if qn == 0 {
		goto fp
	}
	eh = cp
fq:
	qo = m.G1
	if qo == 0 {
		goto fr
	}
	ei = eh
fs:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(bk == 3) != 0 {
		goto ft
	}
fu:
	qr = m.G1
	if qr == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	qB = m.G1
	if qB == 1 {
		f = z
		g = v
		h = d
		i = ck
		j = c
		k = A
		l = ap
		n = u
		o = B
		p = cl
		q = G
		r = w
		s = x
		t = 9
		goto a
	}
	ek = ir
	goto a2
e4:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 12
	pW = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(ef)))
	pY = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bj = pX
	ij = pY
	ik = pZ
	goto e5
b:
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = cs
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 4
	qx = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cq
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = bl
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 12
	ir = 0
	goto A
e6:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	bk = p6
	goto e7
e8:
	p8 = m.G0
	il = p8 - 16
	m.G0 = il
	im = *(*int32)(unsafe.Add(a, uint32(bj)))
	as = im
	in = base.B2i32(im == 0)
	bl = il
	goto e9
fa:
	if in != 0 {
		goto B
	}
	if as&3 != 0 {
		goto B
	}
	qa = *(*int32)(unsafe.Add(a, uint32(as)))
	if qa&31 == 5 {
		cn = as
		goto fg
	}
B:
	goto fb
fc:
	m.StepsLeft = b - 1
	qc = Fn5985(m, as, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		cq = bj
		cr = as
		cs = 0
		goto b
	}
	eg = qc
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(bj))) = eg
	goto ff
fh:
	bm = bj
	goto fi
fj:
	m.StepsLeft = b - 1
	qh = Fn7504(m, cn, bm)
	a = m.M
	b = m.StepsLeft
	ip = 1
	qi = m.G1
	if qi == ip {
		cq = bm
		cr = cn
		cs = ip
		goto b
	}
	co = qh
	goto fk
fl:
	if co != 0 {
		eh = co
		goto fq
	}
	iq = *(*int32)(unsafe.Add(a, _consts[23]))
	qk = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if qk != 0 {
		ei = iq
		goto fs
	}
	cp = iq
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn3887(m, cp, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		cq = bm
		cr = cp
		cs = 2
		goto b
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	m.G0 = bl + 16
	ir = eh
	goto A
ft:
	m.StepsLeft = b - 1
	Fn3887(m, ei, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		cq = bm
		cr = ei
		cs = 3
		goto b
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	qE = *(*int32)(unsafe.Add(a, uint32(el+4)))
	it = qE
	goto a6
a7:
	iu = *(*int32)(unsafe.Add(a, uint32(A)))
	if iu&8192 != 0 {
		goto fw
	}
	qG = *(*int32)(unsafe.Add(a, uint32(A+20)))
	qH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	iv = qG
	em = qH
fx:
	iw = 2
	if em == 0 {
		ct = iw
		goto C
	}
	if em <= 1 {
		ct = iw
		goto C
	}
	qI = *(*int32)(unsafe.Add(a, uint32(iv+4)))
	ct = qI
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ct
	cu = ct
	goto a8
fw:
	iv = A + 12
	em = int32(uint32(iu)>>15) & 127
	goto fx
a9:
	m.StepsLeft = b - 1
	qK = Fn3460(m, cu)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = cu
		l = ap
		n = u
		o = B
		p = ah
		q = G
		r = w
		s = x
		t = 10
		goto a
	}
	aN = qK
	goto ba
bb:
	at = ap
	goto bc
bd:
	if at == 0 {
		goto fy
	}
	iz = G
fz:
	cv = c + 68
	cw = iz
	goto be
fy:
	ix = 0
	if aN < ix {
		bn = ix
		goto D
	}
	iy = aN & 16777215
	qO = *(*int32)(unsafe.Add(a, _consts[59]))
	if qO <= iy {
		bn = 0
		goto D
	}
	qP = *(*int32)(unsafe.Add(a, uint32(iy<<4)+uint32(_consts[60])))
	bn = qP
D:
	if bn != 0 {
		i2 = aN
		i3 = at
		cH = bn
		goto bn
	}
	iz = bn
	goto fz
bf:
	en = 0
	qR = m.G1
	if qR == 2 {
		goto fA
	}
	cx = cv
	iB = en
fB:
	qY = m.G1
	if qY == 2 {
		goto fC
	}
	iC = en
fD:
	q5 = m.G1
	if q5 == 0 {
		goto fE
	}
	au = iB
	iE = en
fF:
	q6 = m.G1
	if q6 == 0 {
		goto fG
	}
fH:
	q8 = m.G1
	iF = 0
	if base.B2i32(q8 == iF)|base.B2i32(iC == iF) != 0 {
		goto fI
	}
	eo = au
fJ:
	rb = m.G1
	if rb == 0 {
		goto fK
	}
fL:
	iG = eo
fM:
	rc = m.G1
	if rc == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rm = m.G1
	if rm == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = cv
		l = at
		n = u
		o = B
		p = ah
		q = cw
		r = w
		s = x
		t = 11
		goto a
	}
	cy = iI
	goto bg
fA:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 8
	qV = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(qV)))
	qW = *(*int32)(unsafe.Add(a, uint32(iA)))
	qX = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	cx = qW
	iB = qX
	goto fB
fO:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cx
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = au
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 8
	iI = 0
	goto E
fC:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 4
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	iC = q4
	goto fD
fE:
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	au = iD
	iE = base.B2i32(iD == 0)
	goto fF
fG:
	if iE != 0 {
		goto F
	}
	if au&3 != 0 {
		goto F
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if q7&31 == 5 {
		iG = au
		goto fM
	}
F:
	goto fH
fI:
	m.StepsLeft = b - 1
	q9 = Fn5985(m, au, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto fO
	}
	eo = q9
	goto fJ
fK:
	*(*int32)(unsafe.Add(a, uint32(cx))) = eo
	goto fL
fN:
	iI = iG
	goto E
bh:
	iJ = 0
	ro = m.G1
	if ro == 2 {
		goto fP
	}
	av = cy
	iL = iJ
fQ:
	rv = m.G1
	if rv == 2 {
		goto fR
	}
	iM = iJ
fS:
	rC = m.G1
	if rC == 0 {
		goto fT
	}
	ep = iL
fU:
	rE = m.G1
	if rE == 0 {
		goto fV
	}
	eq = ep
fW:
	rG = m.G1
	iN = 0
	if base.B2i32(rG == iN)|base.B2i32(iM == iN) != 0 {
		goto fX
	}
	iP = av
fY:
	iQ = iP
fZ:
	rJ = m.G1
	if rJ == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	rT = m.G1
	if rT == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = cy
		l = at
		n = u
		o = B
		p = ah
		q = cw
		r = w
		s = x
		t = 12
		goto a
	}
	er = iS
	goto bi
fP:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 8
	rs = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(rs)))
	rt = *(*int32)(unsafe.Add(a, uint32(iK)))
	ru = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	av = rt
	iL = ru
	goto fQ
f1:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = 0
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = av
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = eq
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 8
	iS = 0
	goto G
fR:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 4
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	iM = rB
	goto fS
fT:
	rD = *(*int32)(unsafe.Add(a, uint32(av)))
	ep = base.B2i32(rD&18432 == 2048)
	goto fU
fV:
	if ep != 0 {
		iQ = av
		goto fZ
	}
	m.StepsLeft = b - 1
	rF = Fn5948(m, av)
	a = m.M
	b = m.StepsLeft
	eq = rF
	goto fW
fX:
	iO = 1
	m.StepsLeft = b - 1
	rH = Fn7422(m, eq, av, iO)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == iO {
		goto f1
	}
	iP = rH
	goto fY
f0:
	iS = iQ
	goto G
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = er
	bo = c + 68
	cz = 0
	goto bk
bl:
	cA = 0
	rW = m.G1
	if rW == 2 {
		goto f2
	}
	bp = bo
	iT = cA
	iU = cA
f3:
	r4 = m.G1
	if r4 == 2 {
		goto f4
	}
	bq = cA
f5:
	sb = m.G1
	if sb == 0 {
		goto f6
	}
	aw = iT
	iX = cA
	br = iU
f7:
	sd = m.G1
	if sd == 0 {
		goto f8
	}
f9:
	sf = m.G1
	iY = 0
	if base.B2i32(sf == iY)|base.B2i32(bq == iY) != 0 {
		goto ga
	}
	et = aw
gb:
	si = m.G1
	if si == 0 {
		goto gc
	}
gd:
	cB = et
ge:
	sj = m.G1
	if sj != 0 {
		goto gf
	}
	bs = br + 12
gg:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(bq == 1) != 0 {
		goto gh
	}
	cC = cB
gi:
	sn = m.G1
	if sn == 0 {
		goto gj
	}
	cD = cC
gk:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(bq == 2) != 0 {
		goto gl
	}
gm:
	sr = m.G1
	if sr == 0 {
		goto gn
	}
	eu = cD
gp:
	ss = m.G1
	if ss == 0 {
		goto gq
	}
	ev = eu
gr:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(bq == 3) != 0 {
		goto gs
	}
gt:
	sv = m.G1
	if sv == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	sF = m.G1
	if sF == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = bo
		l = at
		n = u
		o = B
		p = ah
		q = cz
		r = w
		s = x
		t = 13
		goto a
	}
	ex = i1
	goto bm
f2:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 12
	r0 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(es)))
	r2 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	bp = r1
	iT = r2
	iU = r3
	goto f3
c:
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = cG
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 4
	sB = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = cE
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = br
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 12
	i1 = 0
	goto H
f4:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	bq = sa
	goto f5
f6:
	sc = m.G0
	iV = sc - 16
	m.G0 = iV
	iW = *(*int32)(unsafe.Add(a, uint32(bp)))
	aw = iW
	iX = base.B2i32(iW == 0)
	br = iV
	goto f7
f8:
	if iX != 0 {
		goto I
	}
	if aw&3 != 0 {
		goto I
	}
	se = *(*int32)(unsafe.Add(a, uint32(aw)))
	if se&31 == 5 {
		cB = aw
		goto ge
	}
I:
	goto f9
ga:
	m.StepsLeft = b - 1
	sg = Fn5985(m, aw, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		cE = bp
		cF = aw
		cG = 0
		goto c
	}
	et = sg
	goto gb
gc:
	*(*int32)(unsafe.Add(a, uint32(bp))) = et
	goto gd
gf:
	bs = bp
	goto gg
gh:
	m.StepsLeft = b - 1
	sl = Fn7504(m, cB, bs)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	sm = m.G1
	if sm == iZ {
		cE = bs
		cF = cB
		cG = iZ
		goto c
	}
	cC = sl
	goto gi
gj:
	if cC != 0 {
		eu = cC
		goto gp
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[23]))
	so = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if so != 0 {
		ev = i0
		goto gr
	}
	cD = i0
	goto gk
gl:
	m.StepsLeft = b - 1
	Fn3887(m, cD, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		cE = bs
		cF = cD
		cG = 2
		goto c
	}
	goto gm
gn:
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	m.G0 = br + 16
	i1 = eu
	goto H
gs:
	m.StepsLeft = b - 1
	Fn3887(m, ev, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		cE = bs
		cF = ev
		cG = 3
		goto c
	}
	goto gt
gu:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	i4 = cH + 4
	sI = *(*int32)(unsafe.Add(a, uint32(i4)))
	ay = ag
	eH = i4
	C = sI
	H = ah
	I = cH
	goto k
bq:
	eB = 17010062
	cI = c + 76
	goto br
bs:
	cJ = 0
	sL = m.G1
	if sL == 2 {
		goto gv
	}
	bt = cI
	i7 = cJ
	i8 = cJ
gw:
	sT = m.G1
	if sT == 2 {
		goto gx
	}
	bu = cJ
gy:
	s0 = m.G1
	if s0 == 0 {
		goto gz
	}
	ax = i7
	jb = cJ
	bv = i8
gA:
	s2 = m.G1
	if s2 == 0 {
		goto gB
	}
gC:
	s4 = m.G1
	jc = 0
	if base.B2i32(s4 == jc)|base.B2i32(bu == jc) != 0 {
		goto gD
	}
	eD = ax
gE:
	s7 = m.G1
	if s7 == 0 {
		goto gF
	}
gG:
	cK = eD
gH:
	s8 = m.G1
	if s8 != 0 {
		goto gI
	}
	bw = bv + 12
gJ:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(bu == 1) != 0 {
		goto gK
	}
	cL = cK
gL:
	tc = m.G1
	if tc == 0 {
		goto gM
	}
	cM = cL
gN:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(bu == 2) != 0 {
		goto gO
	}
gP:
	tg = m.G1
	if tg == 0 {
		goto gQ
	}
	eE = cM
gR:
	th = m.G1
	if th == 0 {
		goto gS
	}
	eF = eE
gT:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(bu == 3) != 0 {
		goto gU
	}
gV:
	tk = m.G1
	if tk == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	tu = m.G1
	if tu == 1 {
		f = z
		g = v
		h = d
		i = eB
		j = c
		k = cI
		l = ey
		n = u
		o = B
		p = ez
		q = eA
		r = w
		s = x
		t = 14
		goto a
	}
	jg = jf
	goto bt
gv:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 12
	sP = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(sP)))
	sQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	sR = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	bt = sQ
	i7 = sR
	i8 = sS
	goto gw
d:
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = cP
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 4
	tq = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cN
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = bv
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 12
	jf = 0
	goto J
gx:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 4
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	bu = sZ
	goto gy
gz:
	s1 = m.G0
	i9 = s1 - 16
	m.G0 = i9
	ja = *(*int32)(unsafe.Add(a, uint32(bt)))
	ax = ja
	jb = base.B2i32(ja == 0)
	bv = i9
	goto gA
gB:
	if jb != 0 {
		goto K
	}
	if ax&3 != 0 {
		goto K
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if s3&31 == 5 {
		cK = ax
		goto gH
	}
K:
	goto gC
gD:
	m.StepsLeft = b - 1
	s5 = Fn5985(m, ax, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		cN = bt
		cO = ax
		cP = 0
		goto d
	}
	eD = s5
	goto gE
gF:
	*(*int32)(unsafe.Add(a, uint32(bt))) = eD
	goto gG
gI:
	bw = bt
	goto gJ
gK:
	m.StepsLeft = b - 1
	ta = Fn7504(m, cK, bw)
	a = m.M
	b = m.StepsLeft
	jd = 1
	tb = m.G1
	if tb == jd {
		cN = bw
		cO = cK
		cP = jd
		goto d
	}
	cL = ta
	goto gL
gM:
	if cL != 0 {
		eE = cL
		goto gR
	}
	je = *(*int32)(unsafe.Add(a, _consts[23]))
	td = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if td != 0 {
		eF = je
		goto gT
	}
	cM = je
	goto gN
gO:
	m.StepsLeft = b - 1
	Fn3887(m, cM, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		cN = bw
		cO = cM
		cP = 2
		goto d
	}
	goto gP
gQ:
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	m.G0 = bv + 16
	jf = eE
	goto J
gU:
	m.StepsLeft = b - 1
	Fn3887(m, eF, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		cN = bw
		cO = eF
		cP = 3
		goto d
	}
	goto gV
gW:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	tx = *(*int32)(unsafe.Add(a, uint32(z)+60))
	E = tx
	ai = tw
	goto bv
bw:
	jh = ty
	goto bx
by:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(e == 15) != 0 {
		goto gX
	}
	cQ = ay
gY:
	tC = m.G1
	if tC == 0 {
		goto gZ
	}
	bx = cQ
g0:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(e == 16) != 0 {
		goto g1
	}
	cT = z
g2:
	uf = m.G1
	if uf == 0 {
		goto g3
	}
	bA = v
g4:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(e == 17) != 0 {
		goto g5
	}
	cX = cT
g6:
	uS = m.G1
	if base.B2i32(uS == 0)|base.B2i32(e == 18) != 0 {
		goto g7
	}
g8:
	vl = m.G1
	if vl == 0 {
		goto g9
	}
	aj = cX
	bC = bA
	aP = bx
	goto bz
gX:
	m.StepsLeft = b - 1
	tA = Fn8230(m, z, ay, C, E)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		f = z
		g = v
		h = d
		i = ay
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 15
		goto a
	}
	cQ = tA
	goto gY
gZ:
	ji = base.B2i32(cQ != -1)
	if cQ != -1 {
		eW = z
		eX = v
		eY = ji
		eZ = E
		e0 = C
		e1 = ai
		e2 = w
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	bx = ji
	goto g0
g1:
	cR = 0
	tE = m.G1
	if tE == 2 {
		goto ha
	}
	eI = 16818117
	cS = c
	jj = cR
	eJ = cR
	jk = cR
hb:
	tO = m.G1
	if tO == 2 {
		goto hc
	}
	eK = cR
hd:
	tV = m.G1
	if tV == 0 {
		goto he
	}
	eM = jj
	eN = jk
hf:
	tW = m.G1
	jm = 0
	if base.B2i32(tW == jm)|base.B2i32(eK == jm) != 0 {
		goto hg
	}
	aO = eM
hh:
	tZ = m.G1
	if tZ == 0 {
		goto hi
	}
	eO = eJ
hj:
	t2 = m.G1
	if base.B2i32(t2 == 0)|base.B2i32(eK == 1) != 0 {
		goto hk
	}
hl:
	t4 = m.G1
	if t4 == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ue = m.G1
	if ue == 1 {
		f = z
		g = v
		h = d
		i = bx
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 16
		goto a
	}
	cT = jt
	goto g2
ha:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 20
	tI = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = *(*int32)(unsafe.Add(a, uint32(by)))
	tK = *(*int32)(unsafe.Add(a, uint32(by)+8))
	tL = *(*int32)(unsafe.Add(a, uint32(by)+12))
	tM = *(*int32)(unsafe.Add(a, uint32(by)+16))
	tN = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eI = tJ
	cS = tN
	jj = tK
	eJ = tL
	jk = tM
	goto hb
M:
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = js
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 4
	ua = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = eI
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = jq
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = jr
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = eN
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + 20
	jt = 0
	goto L
hc:
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR - 4
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	eK = tU
	goto hd
he:
	jl = m.G0
	eL = jl - 16
	m.G0 = eL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = cS
	eM = jl
	eN = eL
	goto hf
hg:
	m.StepsLeft = b - 1
	tX = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		jq = eM
		jr = eJ
		js = 0
		goto M
	}
	aO = tX
	goto hh
hi:
	jn = aO + 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if t0&32 != 0 {
		goto hn
	}
	jo = jn
ho:
	eO = jo
	goto hj
hn:
	t1 = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = t1
	goto ho
hk:
	m.StepsLeft = b - 1
	Fn7335(m, aO, eO, eI, cS)
	a = m.M
	b = m.StepsLeft
	jp = 1
	t3 = m.G1
	if t3 == jp {
		jq = aO
		jr = eO
		js = jp
		goto M
	}
	goto hl
hm:
	m.G0 = eN + 16
	jt = aO
	goto L
g3:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 68
	ug = *(*int32)(unsafe.Add(a, _consts[23]))
	bA = ug
	goto g4
g5:
	ju = 0
	ui = m.G1
	if ui == 2 {
		goto hp
	}
	eQ = bA
	eR = cT
	jv = ju
hq:
	uq = m.G1
	if uq == 2 {
		goto hr
	}
	eS = ju
hs:
	ux = m.G1
	if ux == 0 {
		goto ht
	}
	cU = eR
	cV = jv
hu:
	uA = m.G1
	jw = 0
	if base.B2i32(uA == jw)|base.B2i32(eS == jw) != 0 {
		goto hv
	}
	jx = cU
hw:
	uD = m.G1
	if uD != 0 {
		goto hx
	}
	cW = cV + 8
hy:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(eS == 1) != 0 {
		goto hz
	}
	jy = cW
hA:
	uH = m.G1
	if uH == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	uR = m.G1
	if uR == 1 {
		f = cT
		g = bA
		h = d
		i = bx
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 17
		goto a
	}
	cX = jB
	goto g6
hp:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 12
	um = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(eP)))
	uo = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	up = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	eQ = un
	eR = up
	jv = uo
	goto hq
O:
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = jA
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM + 4
	uN = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eQ
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = cV
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 12
	jB = 0
	goto N
hr:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	eS = uw
	goto hs
ht:
	uy = m.G0
	bB = uy - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = eR
	uz = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = uz
	cU = bB + 8
	cV = bB
	goto hu
hv:
	m.StepsLeft = b - 1
	uB = Fn7496(m, cU)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		jz = cU
		jA = 0
		goto O
	}
	jx = uB
	goto hw
hx:
	cW = jx
	goto hy
hz:
	eT = 1
	m.StepsLeft = b - 1
	uF = Fn5978(m, eT, cW, eQ)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == eT {
		jz = cW
		jA = eT
		goto O
	}
	jy = uF
	goto hA
hB:
	m.G0 = cV + 16
	jB = jy
	goto N
g7:
	uT = m.G1
	if uT == 2 {
		goto hC
	}
	eV = cX
hD:
	u0 = m.G1
	u1 = m.G1
	if u1 == 2 {
		goto hE
	}
	jC = 0
hF:
	if base.B2i32(u0 == 0)|base.B2i32(jC == 0) != 0 {
		goto hG
	}
hH:
	u9 = m.G1
	if u9 == 0 {
		goto hI
	}
hJ:
	vk = m.G1
	if vk == 1 {
		f = cX
		g = bA
		h = d
		i = bx
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 18
		goto a
	}
	goto g8
hC:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	eV = uZ
	goto hD
hK:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = 0
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	jD = 4
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + jD
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = eV
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + jD
	goto hJ
hE:
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 - 4
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	jC = u7
	goto hF
hG:
	m.StepsLeft = b - 1
	Fn4028(m, eV, 6, 10)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == 1 {
		goto hK
	}
	goto hH
hI:
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj
	cY = c + 56
	goto bB
bC:
	m.StepsLeft = b - 1
	vo = Fn8228(m, aP, C, 4557, cY)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		f = aj
		g = bC
		h = d
		i = aP
		j = c
		k = E
		l = C
		n = u
		o = cY
		p = H
		q = I
		r = w
		s = x
		t = 19
		goto a
	}
	cZ = vo
	goto bD
bE:
	if cZ == -1 {
		f5 = aj
		dz = bC
		aC = aP
		a4 = E
		aD = C
		a5 = u
		a6 = cZ
		a7 = H
		a8 = I
		a9 = w
		ba = x
		goto m
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jF = base.B2i32(jE == -1)
	if jE == -1 {
		f5 = aj
		dz = bC
		aC = aP
		a4 = E
		aD = C
		a5 = u
		a6 = jF
		a7 = H
		a8 = I
		a9 = w
		ba = x
		goto m
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	jH = 0
	jI = base.B2i32(w == jH)
	if jI == jH {
		goto hL
	}
hM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	vu = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	jJ = 24
	jK = vu * jJ
	vv = *(*int32)(unsafe.Add(a, uint32(jK+jG-jJ)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	jL = *(*int32)(unsafe.Add(a, uint32(vw+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jL
	jM = jL
	jN = jK
	jO = jI
	jP = jF
	jQ = 0
	goto bF
hL:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	vr = *(*int32)(unsafe.Add(a, uint32(E*24+jG)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vt
	goto hM
bH:
	z = eW
	v = eX + 1
	hz = eY
	hA = eZ
	bg = e0
	B = e1
	ae = H
	G = I
	w = e2
	goto aE
bJ:
	if c0 == 0 {
		goto hN
	}
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jT
	c1 = 17010062
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c1
	e8 = c1
	e9 = c1
hO:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = e9
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	aB = bD
	kA = e9
	bI = e8
	kB = e3
	dl = e4
	dm = u
	dn = e5
	do = e6
	dp = e7
	dq = c0
	dr = x
	goto cb
hN:
	vz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e8 = vz
	e9 = vA
	goto hO
bK:
	aR = c + 76
	aS = c + 72
	T = c + 44
	ak = c + 48
	U = c + 40
	V = c + 36
	W = c + 68
	X = c + 56
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn8292(m, aQ, az, aR, aS, ak, T, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 20
		goto a
	}
	goto bN
bO:
	c2 = 0
	vF = m.G1
	if vF == 2 {
		goto hP
	}
	al = d
	aT = 18079168
	bE = c2
	jU = c2
hQ:
	vO = m.G1
	if vO == 2 {
		goto hR
	}
	fi = c2
hS:
	vV = m.G1
	if vV != 0 {
		goto hT
	}
	aU = base.B2i32(al == 0)
hU:
	vW = m.G1
	if vW == 0 {
		goto hV
	}
	jX = c2
	c4 = bE
	c5 = aU
hW:
	vY = m.G1
	if vY == 0 {
		goto hX
	}
hY:
	vZ = m.G1
	jZ = 0
	if base.B2i32(vZ == jZ)|base.B2i32(fi == jZ) != 0 {
		goto hZ
	}
h0:
	v1 = m.G1
	if v1 == 0 {
		goto h1
	}
h2:
	v2 = m.G1
	if v2 == 0 {
		goto h3
	}
	c6 = c4
	c7 = c5
i:
	v4 = m.G1
	if v4 == 0 {
		goto h4
	}
	fk = aT
h5:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(fi == 1) != 0 {
		goto h6
	}
h7:
	v8 = m.G1
	if v8 == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	wi = m.G1
	if wi == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 21
		goto a
	}
	c9 = j7
	goto bP
hP:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 16
	vJ = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(c3)))
	vL = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	al = vK
	aT = vL
	bE = vN
	jU = vM
	goto hQ
Q:
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = j6
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 4
	we = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = al
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = j4
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 16
	j7 = 0
	goto P
hR:
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR - 4
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	fi = vU
	goto hS
hT:
	aU = jU
	goto hU
hV:
	if aU != 0 {
		c6 = bE
		c7 = aU
		goto i
	}
	if al&3 != 0 {
		c6 = bE
		c7 = aU
		goto i
	}
	vX = *(*int32)(unsafe.Add(a, uint32(al)))
	if vX&31 != 12 {
		c6 = bE
		c7 = aU
		goto i
	}
	jV = *(*int32)(unsafe.Add(a, uint32(al+16)))
	jW = jV & -2
	jX = jW
	c4 = jV
	c5 = jW
	goto hW
hX:
	fj = jX
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == fj {
		goto h2
	}
	jY = *(*int32)(unsafe.Add(a, uint32(fj+52)))
	if jY != 0 {
		fj = jY
		goto h9
	}
	goto hY
hZ:
	m.StepsLeft = b - 1
	Fn3913(m, c5, aT)
	a = m.M
	b = m.StepsLeft
	v0 = m.G1
	if v0 == 1 {
		j3 = aT
		j4 = c4
		j5 = c5
		j6 = 0
		goto Q
	}
	goto h0
h1:
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	j0 = al + 20
	if c4&1 != 0 {
		goto ia
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = v3
ib:
	j7 = j1
	goto P
ia:
	j1 = j0
	goto ib
h4:
	v5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	fk = v5
	goto h5
h6:
	m.StepsLeft = b - 1
	Fn3914(m, al, fk)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	v7 = m.G1
	if v7 == j2 {
		j3 = fk
		j4 = c6
		j5 = c7
		j6 = j2
		goto Q
	}
	goto h7
h8:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if c9 != 0 {
		lb = c9
		gk = az
		gl = aR
		gm = aS
		gn = T
		gp = ak
		gq = S
		gr = U
		gs = V
		gt = W
		gu = X
		goto cZ
	}
	wk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	wl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	wm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	wn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	da = wn
	aV = wl
	am = wk
	an = wm
	goto bR
bS:
	m.StepsLeft = b - 1
	wp = Fn8251(m, am, aV, an, da)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		f = da
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 22
		goto a
	}
	aA = wp
	goto bT
bU:
	db = 0
	ws = m.G1
	if ws == 2 {
		goto ic
	}
	ao = d
	aW = 18079168
	bF = db
	j8 = db
id:
	wB = m.G1
	if wB == 2 {
		goto ie
	}
	fl = db
ig:
	wI = m.G1
	if wI != 0 {
		goto ih
	}
	aX = base.B2i32(ao == 0)
ii:
	wJ = m.G1
	if wJ == 0 {
		goto ij
	}
	kb = db
	dd = bF
	de = aX
ik:
	wL = m.G1
	if wL == 0 {
		goto il
	}
im:
	wM = m.G1
	kd = 0
	if base.B2i32(wM == kd)|base.B2i32(fl == kd) != 0 {
		goto in
	}
io:
	wO = m.G1
	if wO == 0 {
		goto ip
	}
iq:
	wP = m.G1
	if wP == 0 {
		goto ir
	}
	df = dd
	dg = de
j:
	wR = m.G1
	if wR == 0 {
		goto is
	}
	fn = aW
it:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(fl == 1) != 0 {
		goto iu
	}
iv:
	wV = m.G1
	if wV == 0 {
		goto iw
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	w5 = m.G1
	if w5 == 1 {
		f = aA
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 23
		goto a
	}
	fo = kl
	goto bV
ic:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 16
	ww = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ww)))
	wx = *(*int32)(unsafe.Add(a, uint32(dc)))
	wy = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	wz = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	wA = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	ao = wx
	aW = wy
	bF = wA
	j8 = wz
	goto id
S:
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = kk
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 4
	w1 = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ao
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = kh
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = ki
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 16
	kl = 0
	goto R
ie:
	wC = m.G2
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wE - 4
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	fl = wH
	goto ig
ih:
	aX = j8
	goto ii
ij:
	if aX != 0 {
		df = bF
		dg = aX
		goto j
	}
	if ao&3 != 0 {
		df = bF
		dg = aX
		goto j
	}
	wK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if wK&31 != 12 {
		df = bF
		dg = aX
		goto j
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	ka = j9 & -2
	kb = ka
	dd = j9
	de = ka
	goto ik
il:
	fm = kb
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == fm {
		goto iq
	}
	kc = *(*int32)(unsafe.Add(a, uint32(fm+52)))
	if kc != 0 {
		fm = kc
		goto ix
	}
	goto im
in:
	m.StepsLeft = b - 1
	Fn3913(m, de, aW)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		kh = aW
		ki = dd
		kj = de
		kk = 0
		goto S
	}
	goto io
ip:
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	ke = ao + 20
	if dd&1 != 0 {
		goto iy
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = wQ
iz:
	kl = kf
	goto R
iy:
	kf = ke
	goto iz
is:
	wS = *(*int32)(unsafe.Add(a, uint32(aW)))
	fn = wS
	goto it
iu:
	m.StepsLeft = b - 1
	Fn3914(m, ao, fn)
	a = m.M
	b = m.StepsLeft
	kg = 1
	wU = m.G1
	if wU == kg {
		kh = fn
		ki = df
		kj = dg
		kk = kg
		goto S
	}
	goto iv
iw:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	aY = fo
	goto bX
bY:
	if aY != 0 {
		dk = aA
		fv = aV
		goto b9
	}
	bG = base.B2i32(aA == 0)
	goto bZ
b0:
	km = w8
	goto b1
b2:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(e == 24) != 0 {
		goto iA
	}
iB:
	goto b3
iA:
	aZ = 0
	xa = m.G1
	if xa == 2 {
		goto iC
	}
	Z = aA
	kn = aZ
	fp = aZ
	ko = aZ
	kp = aZ
	kq = aZ
iD:
	xl = m.G1
	if xl == 2 {
		goto iE
	}
	kr = aZ
iF:
	xs = m.G1
	if xs == 0 {
		goto iG
	}
	fq = kn
	ku = fp
	fr = kq
iH:
	xx = m.G1
	if xx == 0 {
		goto iI
	}
	kv = fq
	kw = ku
	di = kp
iJ:
	bH = kv
	fs = kw
	kx = ko
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xy = m.G1
	if xy == 0 {
		goto iL
	}
	ft = kx
iM:
	xB = m.G1
	ky = 0
	if base.B2i32(xB == ky)|base.B2i32(kr == ky) != 0 {
		goto iN
	}
iO:
	xD = m.G1
	if xD == 0 {
		goto iP
	}
T:
	xH = m.G1
	if xH == 0 {
		goto iQ
	}
U:
	xT = m.G1
	if xT == 1 {
		f = aA
		g = bG
		h = d
		i = am
		j = c
		k = an
		l = T
		n = aY
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 24
		goto a
	}
	goto iB
iC:
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd - 24
	xe = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(xe)))
	xf = *(*int32)(unsafe.Add(a, uint32(a0)))
	xg = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	xh = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	xi = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	xj = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	xk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = xf
	kn = xk
	fp = xg
	ko = xh
	kp = xi
	kq = xj
	goto iD
iR:
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = 0
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO + 4
	xP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = fr
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS + 24
	goto U
iE:
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo - 4
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	kr = xr
	goto iF
iG:
	xt = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if xt != 0 {
		goto iS
	}
	ks = fp
iT:
	kt = Z + 60
	xw = *(*int32)(unsafe.Add(a, uint32(kt)))
	fq = base.B2i32(xw <= 0)
	ku = ks
	fr = kt
	goto iH
iS:
	xu = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	xv = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	m.StepsLeft = b - 1
	Fn4506(m, xu)
	a = m.M
	b = m.StepsLeft
	ks = xv
	goto iT
iI:
	if fq != 0 {
		goto T
	}
	kv = 16
	kw = 0
	di = Z + 48
	goto iJ
iL:
	xz = *(*int32)(unsafe.Add(a, uint32(di)))
	xA = *(*int32)(unsafe.Add(a, uint32(xz+bH-16)))
	ft = xA
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn8232(m, ft)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		goto iR
	}
	goto iO
iP:
	xE = *(*int32)(unsafe.Add(a, uint32(di)))
	xF = *(*int32)(unsafe.Add(a, uint32(xE+bH-12)))
	m.StepsLeft = b - 1
	Fn4506(m, xF)
	a = m.M
	b = m.StepsLeft
	fu = fs + 1
	kz = *(*int32)(unsafe.Add(a, uint32(fr)))
	xG = base.B2i32(fu < kz)
	if fu < kz {
		bH = bH + 24
		fs = fu
		kx = xG
		goto iK
	}
	goto T
iQ:
	xI = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	m.StepsLeft = b - 1
	Fn4506(m, xI)
	a = m.M
	b = m.StepsLeft
	xJ = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	m.StepsLeft = b - 1
	Fn4506(m, xJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, Z)
	a = m.M
	b = m.StepsLeft
	goto U
b4:
	xV = *(*int32)(unsafe.Add(a, _consts[108]))
	dj = xV
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3887(m, dj, 16894100, 0)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		f = dj
		g = bG
		h = d
		i = am
		j = c
		k = an
		l = T
		n = aY
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 25
		goto a
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a2 = x2
	a3 = x1
	goto cd
ce:
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fz = a2
	fA = x4
	kM = a3
	goto cu
cf:
	kC = x5
	goto cg
ch:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(e == 26) != 0 {
		goto iU
	}
	ds = a2
iV:
	x9 = m.G1
	if x9 != 0 {
		goto iW
	}
	kD = 0
	if ds < kD {
		fw = kD
		goto V
	}
	kE = ds & 16777215
	ya = *(*int32)(unsafe.Add(a, _consts[59]))
	if ya <= kE {
		fw = 0
		goto V
	}
	yb = *(*int32)(unsafe.Add(a, uint32(kE<<4)+uint32(_consts[60])))
	fw = yb
V:
	kF = fw
iX:
	fx = kF
	goto ci
iU:
	m.StepsLeft = b - 1
	x7 = Fn3478(m, bI)
	a = m.M
	b = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		f = aB
		g = a2
		h = d
		i = bI
		j = c
		k = a3
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = dq
		s = dr
		t = 26
		goto a
	}
	ds = x7
	goto iV
iW:
	kF = ds
	goto iX
cj:
	yd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dt = yd
	goto ck
cl:
	if dt != 0 {
		kJ = dt
		goto cr
	}
	yf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	du = yf
	goto cm
cn:
	m.StepsLeft = b - 1
	yh = Fn3478(m, du)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		f = aB
		g = fx
		h = d
		i = du
		j = c
		k = a3
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = dq
		s = dr
		t = 27
		goto a
	}
	dv = yh
	goto co
cp:
	kG = 0
	if dv < kG {
		fy = kG
		goto W
	}
	kH = dv & 16777215
	yk = *(*int32)(unsafe.Add(a, _consts[59]))
	if yk <= kH {
		fy = 0
		goto W
	}
	yl = *(*int32)(unsafe.Add(a, uint32(kH<<4)+uint32(_consts[60])))
	fy = yl
W:
	kI = fy
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 76
	kK = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kK
	yn = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = yn
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(aB+104))) = fA
	*(*int32)(unsafe.Add(a, uint32(aB+100))) = fz
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	m.G0 = c + 80
	m.StepsLeft = b
	return d
cx:
	yq = *(*int32)(unsafe.Add(a, _consts[108]))
	dw = yq
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn3887(m, dw, 16894100, 0)
	a = m.M
	b = m.StepsLeft
	ys = m.G1
	if ys == 1 {
		f = dw
		g = fB
		h = d
		i = fC
		j = c
		k = fD
		l = fE
		n = fF
		o = fG
		p = fH
		q = fI
		r = fJ
		s = fK
		t = 28
		goto a
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	yv = *(*int32)(unsafe.Add(a, _consts[108]))
	dx = yv
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3887(m, dx, 16894100, 0)
	a = m.M
	b = m.StepsLeft
	yx = m.G1
	if yx == 1 {
		f = dx
		g = fL
		h = d
		i = fM
		j = c
		k = fN
		l = fO
		n = fP
		o = fQ
		p = fR
		q = fS
		r = fT
		s = fU
		t = 29
		goto a
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	yA = *(*int32)(unsafe.Add(a, _consts[23]))
	dy = yA
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn3887(m, dy, 16855387, 0)
	a = m.M
	b = m.StepsLeft
	yC = m.G1
	if yC == 1 {
		f = dy
		g = fV
		h = d
		i = fW
		j = c
		k = fX
		l = fY
		n = fZ
		o = f0
		p = f1
		q = f2
		r = f3
		s = f4
		t = 30
		goto a
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	dA = c + 16
	goto cP
cQ:
	dB = 0
	yG = m.G1
	if yG == 2 {
		goto iY
	}
	f6 = 16813058
	dC = dA
	kQ = dB
	f7 = dB
	kR = dB
iZ:
	yQ = m.G1
	if yQ == 2 {
		goto i0
	}
	f8 = dB
i1:
	yX = m.G1
	if yX == 0 {
		goto i2
	}
	ga = kQ
	gb = kR
i3:
	yY = m.G1
	kT = 0
	if base.B2i32(yY == kT)|base.B2i32(f8 == kT) != 0 {
		goto i4
	}
	bb = ga
i5:
	y1 = m.G1
	if y1 == 0 {
		goto i6
	}
	gc = f7
i7:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(f8 == 1) != 0 {
		goto i8
	}
i9:
	y6 = m.G1
	if y6 == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	zg = m.G1
	if zg == 1 {
		f = dA
		g = dz
		h = d
		i = aC
		j = c
		k = a4
		l = aD
		n = a5
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = 31
		goto a
	}
	dD = k0
	goto cR
iY:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 20
	yK = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(yK)))
	yL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	yM = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	yN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	yO = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	yP = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	f6 = yL
	dC = yP
	kQ = yM
	f7 = yN
	kR = yO
	goto iZ
Y:
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = kZ
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 4
	zc = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = f6
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = kX
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = kY
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = gb
	zd = m.G2
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = zf + 20
	k0 = 0
	goto X
i0:
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT - 4
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	f8 = yW
	goto i1
i2:
	kS = m.G0
	f9 = kS - 16
	m.G0 = f9
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = dC
	ga = kS
	gb = f9
	goto i3
i4:
	m.StepsLeft = b - 1
	yZ = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == 1 {
		kX = ga
		kY = f7
		kZ = 0
		goto Y
	}
	bb = yZ
	goto i5
i6:
	kU = bb + 16
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if y2&32 != 0 {
		goto jb
	}
	kV = kU
jc:
	gc = kV
	goto i7
jb:
	y3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = y3
	goto jc
i8:
	m.StepsLeft = b - 1
	Fn7335(m, bb, gc, f6, dC)
	a = m.M
	b = m.StepsLeft
	kW = 1
	y5 = m.G1
	if y5 == kW {
		kX = bb
		kY = gc
		kZ = kW
		goto Y
	}
	goto i9
ja:
	m.G0 = gb + 16
	k0 = bb
	goto X
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 68
	zi = *(*int32)(unsafe.Add(a, _consts[23]))
	bL = zi
	goto cT
cU:
	k1 = 0
	zk = m.G1
	if zk == 2 {
		goto jd
	}
	ge = bL
	gf = dD
	k2 = k1
je:
	zs = m.G1
	if zs == 2 {
		goto jf
	}
	gg = k1
jg:
	zz = m.G1
	if zz == 0 {
		goto jh
	}
	dE = gf
	dF = k2
ji:
	zC = m.G1
	k3 = 0
	if base.B2i32(zC == k3)|base.B2i32(gg == k3) != 0 {
		goto jj
	}
	k4 = dE
jk:
	zF = m.G1
	if zF != 0 {
		goto jl
	}
	dG = dF + 8
jm:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(gg == 1) != 0 {
		goto jn
	}
	k5 = dG
jo:
	zJ = m.G1
	if zJ == 0 {
		goto jp
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	zT = m.G1
	if zT == 1 {
		f = dD
		g = bL
		h = d
		i = aC
		j = c
		k = a4
		l = aD
		n = a5
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = 32
		goto a
	}
	dH = k8
	goto cV
jd:
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn - 12
	zo = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(zo)))
	zp = *(*int32)(unsafe.Add(a, uint32(gd)))
	zq = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	zr = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = zp
	gf = zr
	k2 = zq
	goto je
aa:
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = k7
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO + 4
	zP = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ge
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = k6
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = dF
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 12
	k8 = 0
	goto Z
jf:
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv - 4
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	gg = zy
	goto jg
jh:
	zA = m.G0
	bM = zA - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gf
	zB = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = zB
	dE = bM + 8
	dF = bM
	goto ji
jj:
	m.StepsLeft = b - 1
	zD = Fn7496(m, dE)
	a = m.M
	b = m.StepsLeft
	zE = m.G1
	if zE == 1 {
		k6 = dE
		k7 = 0
		goto aa
	}
	k4 = zD
	goto jk
jl:
	dG = k4
	goto jm
jn:
	gh = 1
	m.StepsLeft = b - 1
	zH = Fn5978(m, gh, dG, ge)
	a = m.M
	b = m.StepsLeft
	zI = m.G1
	if zI == gh {
		k6 = dG
		k7 = gh
		goto aa
	}
	k5 = zH
	goto jo
jp:
	m.G0 = dF + 16
	k8 = k5
	goto Z
cW:
	zV = m.G1
	if zV == 2 {
		goto jq
	}
	gj = dH
jr:
	z2 = m.G1
	z3 = m.G1
	if z3 == 2 {
		goto js
	}
	k9 = 0
jt:
	if base.B2i32(z2 == 0)|base.B2i32(k9 == 0) != 0 {
		goto ju
	}
jv:
	Ab = m.G1
	if Ab == 0 {
		goto jw
	}
jx:
	Am = m.G1
	if Am == 1 {
		f = dH
		g = bL
		h = d
		i = aC
		j = c
		k = a4
		l = aD
		n = a5
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = 33
		goto a
	}
	goto cX
jq:
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY - 4
	zZ = m.G2
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	gj = z1
	goto jr
jy:
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ad))) = 0
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	la = 4
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag + la
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = gj
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al + la
	goto jx
js:
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 - 4
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	k9 = z9
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn4028(m, gj, 6, 10)
	a = m.M
	b = m.StepsLeft
	Aa = m.G1
	if Aa == 1 {
		goto jy
	}
	goto jv
jw:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Ap = *(*int32)(unsafe.Add(a, _consts[108]))
	dI = Ap
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn3887(m, dI, 16894100, 0)
	a = m.M
	b = m.StepsLeft
	Ar = m.G1
	if Ar == 1 {
		f = dI
		g = gk
		h = d
		i = gl
		j = c
		k = gm
		l = gn
		n = gp
		o = gq
		p = gr
		q = gs
		r = gt
		s = gu
		t = 34
		goto a
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	lc = 0
	Au = m.G1
	if Au == 2 {
		goto jz
	}
	bc = dK
	gE = dJ
	gF = dL
	gG = lc
jA:
	AD = m.G1
	if AD == 2 {
		goto jB
	}
	bN = lc
jC:
	AK = m.G1
	ld = 0
	if base.B2i32(AK == ld)|base.B2i32(bN == ld) != 0 {
		goto jD
	}
	aF = gG
jE:
	AN = m.G1
	if base.B2i32(AN == 0)|base.B2i32(bN == 1) != 0 {
		goto jF
	}
jG:
	AP = m.G1
	if base.B2i32(AP == 0)|base.B2i32(bN == 2) != 0 {
		goto jH
	}
	lg = bc
jI:
	AS = m.G1
	if AS == 0 {
		goto jJ
	}
	dN = lg
jK:
	AU = m.G1
	if base.B2i32(AU == 0)|base.B2i32(bN == 3) != 0 {
		goto jL
	}
	lh = dN
jM:
	AX = m.G1
	if AX == 0 {
		goto jN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	A7 = m.G1
	if A7 == 1 {
		f = gv
		g = dJ
		h = gw
		i = dK
		j = aE
		k = dL
		l = gx
		n = gy
		o = gz
		p = gA
		q = gB
		r = gC
		s = gD
		t = 35
		goto a
	}
	gH = li
	goto c6
jz:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 16
	Ay = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(Ay)))
	Az = *(*int32)(unsafe.Add(a, uint32(dM)))
	AA = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	AB = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	AC = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	bc = Az
	gE = AC
	gF = AA
	gG = AB
	goto jA
e:
	AY = m.G2
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = dQ
	A0 = m.G2
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = A2 + 4
	A3 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dO
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = dP
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 + 16
	li = 0
	goto ab
jB:
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG - 4
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	bN = AJ
	goto jC
jD:
	m.StepsLeft = b - 1
	AL = Fn7441(m, 16973402, 26)
	a = m.M
	b = m.StepsLeft
	AM = m.G1
	if AM == 1 {
		dO = bc
		dP = gG
		dQ = 0
		goto e
	}
	aF = AL
	goto jE
jF:
	m.StepsLeft = b - 1
	Fn8247(m, bc, gE, gF, aF)
	a = m.M
	b = m.StepsLeft
	le = 1
	AO = m.G1
	if AO == le {
		dO = bc
		dP = aF
		dQ = le
		goto e
	}
	goto jG
jH:
	lf = 1
	m.StepsLeft = b - 1
	AQ = Fn7455(m, aF, 16973376, lf)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == lf {
		dO = bc
		dP = aF
		dQ = 2
		goto e
	}
	lg = AQ
	goto jI
jJ:
	AT = *(*int32)(unsafe.Add(a, _consts[109]))
	dN = AT
	goto jK
jL:
	m.StepsLeft = b - 1
	AV = Fn3891(m, dN, aF)
	a = m.M
	b = m.StepsLeft
	AW = m.G1
	if AW == 1 {
		dO = dN
		dP = aF
		dQ = 3
		goto e
	}
	lh = AV
	goto jM
jN:
	li = lh
	goto ab
c7:
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 76
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 72
	goto c8
c9:
	Ba = m.G1
	if Ba == 2 {
		goto jO
	}
	gI = gH
jP:
	Bh = m.G1
	Bi = m.G1
	if Bi == 2 {
		goto jQ
	}
	lj = 0
jR:
	if base.B2i32(Bh == 0)|base.B2i32(lj == 0) != 0 {
		goto jS
	}
jT:
	Bq = m.G1
	if Bq == 0 {
		goto jU
	}
jV:
	BB = m.G1
	if BB == 1 {
		f = gH
		g = dJ
		h = gw
		i = dK
		j = aE
		k = dL
		l = gx
		n = gy
		o = gz
		p = gA
		q = gB
		r = gC
		s = gD
		t = 36
		goto a
	}
	goto da
jO:
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd - 4
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	gI = Bg
	goto jP
jW:
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bs))) = 0
	Bt = m.G2
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	lk = 4
	*(*int32)(unsafe.Add(a, uint32(Bt))) = Bv + lk
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = gI
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA + lk
	goto jV
jQ:
	Bj = m.G2
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bl - 4
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	lj = Bo
	goto jR
jS:
	m.StepsLeft = b - 1
	Fn4028(m, gI, 6, 10)
	a = m.M
	b = m.StepsLeft
	Bp = m.G1
	if Bp == 1 {
		goto jW
	}
	goto jT
jU:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eB, eC, eD, eE, eF, G, eG, eH, eI, eJ, eK, eL, eM, eN, g int32
	var f, t, cC, cD, cE, cF, cG, eO, eP, eQ, eR, eS, eT, eU, h, eV int32
	var eW, cH, cI, cJ, cK, cL, aB, eX, eY, cM, bo, aC, S, v, bp, A int32
	var eZ, bq, cN, ae, aD, e0, e1, cO, e2, e3, e4, br, aE, e5, e6, e7 int32
	var aF, e8, d, w, cP, e9, fa, fb, cQ, cR, cS, cT, cU, fc, cV, fd int32
	var fe, c, ff, aG, af, ag, ah, fg, fh, cW, fi, cX, fj, fk, aH, fl int32
	var fm, fn, cY, x, s, e, r, fo, bs, fp, fq, B, fr, bt, fs, ai int32
	var aI, T, ft, bu, bv, fu, fv, bw, fw, cZ, bx, fx, fy, aJ, fz, c0 int32
	var fA, fB, c1, by, bz, bA, aK, fC, bB, fD, bC, aj, H, fE, c2, fF int32
	var fG, fH, fI, fJ, bD, fK, fL, fM, bE, bF, bG, fN, fO, fP, fQ, fR int32
	var fS, fT, c3, fU, aL, fV, c4, fW, fX, c5, fY, fZ, f0, f1, f2, f3 int32
	var f4, bH, f5, f6, f7, c6, f8, y, f9, U, ga, gb, gc, gd, ge, gf int32
	var gg, bI, gh, aM, c7, bJ, aN, gi, bK, gj, gk, c8, C, ak, al, am int32
	var gl, gm, gn, c9, bL, gp, gq, gr, bM, aO, bN, bO, bP, gs, da, gt int32
	var gu, aP, aQ, aR, gv, gw, gx, gy, gz, gA, aS, gB, gC, gD, gE, K int32
	var db, V, bQ, gF, gG, gH, gI, gJ, gK, gL, bR, gM, gN, bS, dc, gO int32
	var gP, L, an, dd, gQ, aT, gR, de, gS, gT, bT, gU, df, bU, bV, gV int32
	var gW, bW, dg, gX, gY, dh, gZ, g0, di, dj, dk, g1, g2, g3, g4, g5 int32
	var g6, aU, g7, g8, g9, ha, hb, E, F, bX, dl, dm, I, hc, aV, dn int32
	var do, hd, he, bY, aW, hf, dp, hg, dq, ao, bZ, b0, hh, aX, hi, hj int32
	var hk, hl, hm, b1, hn, ho, hp, ap, dr, ds, hq, hr, hs, ht, hu, hv int32
	var hw, b2, hx, hy, hz, aY, b3, hA, aZ, hB, hC, hD, W, X, aq, dt int32
	var hE, hF, hG, du, ar, dv, hH, a0, hI, dw, hJ, hK, b4, hL, dx, b5 int32
	var hM, hN, dy, hO, dz, as, hP, hQ, dA, b6, hR, hS, dB, a1, hT, dC int32
	var dD, dE, hU, hV, hW, hX, hY, hZ, b7, h0, h1, h2, dF, h3, N, h4 int32
	var dG, h5, h6, Y, dH, h7, dI, h8, dJ, at, a2, h9, dK, dL, ia, b8 int32
	var ib, ic, id, ie, ig, b9, ih, ii, ij, au, dM, dN, ik, il, im, in int32
	var io, ip, iq, dO, ir, dP, is, a3, a4, it, dQ, ca, iu, iv, O, iw int32
	var cb, dR, ix, dS, dT, iy, iz, iA, iB, iC, iD, cc, iE, iF, iG, dU int32
	var iH, dV, a5, P, iI, iJ, iK, iL, z, iM, Z, iN, iO, iP, iQ, iR int32
	var aa, iS, iT, iU, iV, iW, iX, u, dW, dX, a6, cd, a7, iY, iZ, i0 int32
	var i1, i2, i3, i4, ce, i5, cf, i6, dY, dZ, a8, cg, i7, ch, ci, cj int32
	var d0, i8, av, a9, ba, bb, bc, i9, d1, ja, jb, ck, jc, cl, cm, cn int32
	var co, cp, jd, je, d2, jf, d3, bd, jg, d4, d5, d6, d7, d8, d9, jh int32
	var ji, jj, jk, jl, jm, ab, jn, jo, jp, ea, jq, cq, jr, js, jt, ju int32
	var jv, jw, jx, jy, be, jz, jA, jB, jC, jD, jE, jF, jG, eb, jH, jI int32
	var jJ, jK, jL, jM, jN, ec, jO, jP, jQ, jR, jS, ed, jT, cr, jU, ee int32
	var cs, jV, jW, jX, bf, aw, ac, ef, ct, cu, jY, bg, jZ, eg, j0, j1 int32
	var j2, eh, ei, ax, ej, ek, el, em, j3, en, j4, j5, eo, ep, cv, cw int32
	var eq, er, es, j6, ad, ay, Q, et, bh, bi, j7, bj, j8, eu, j9, ka int32
	var kb, ev, ew, kc, bk, ex, bl, cx, cy, kd, ke, kf, az, aA, R, bm int32
	var cz, cA, kg, kh, ey, ez, ki, kj, kk, eA, kl, bn, cB, km, kn, ko int32
	var i, j, k, l, n, o, p, q, kp, kq, kr, ks, kt, ku, J, kv int32
	var kw, kx int32
	var ky, kz int64
	D = 0
	eB = m.G1
	if eB == 2 {
		goto y
	}
	g = l0
	f = l1
	t = l2
	cC = D
	cD = D
	cE = D
	cF = D
	cG = D
z:
	eO = m.G1
	if eO == 2 {
		goto A
	}
	h = D
B:
	eV = m.G1
	if eV == 0 {
		goto C
	}
	aC = cC
	S = cD
	v = cE
	bp = cF
	A = cG
D:
	eZ = m.G1
	if eZ == 0 {
		goto E
	}
	ae = aC
	aD = bp
F:
	e0 = m.G1
	if e0 == 0 {
		goto G
	}
H:
	e1 = m.G1
	cO = 0
	if base.B2i32(e1 == cO)|base.B2i32(h == cO) != 0 {
		goto I
	}
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
L:
	e4 = m.G1
	if e4 == 0 {
		goto M
	}
N:
	br = ae
	aE = aD
h:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	aF = br
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	aG = aF
	af = S
	ag = v
	ah = aE
R:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	cX = aG
T:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	aH = cX
V:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	cY = aH
X:
	x = cY
	s = af
	e = ag
	r = ah
d:
	fo = m.G1
	if fo != 0 {
		goto Y
	}
	bs = base.B2i32(t == 0)
Z:
	fp = m.G1
	if fp == 0 {
		goto aa
	}
	B = bs
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	ai = t
	aI = B
	T = s
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	bv = aI
af:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(h == 3) != 0 {
		goto ag
	}
ah:
	bw = bv
i:
	fw = m.G1
	if fw == 0 {
		goto ai
	}
	bz = bw
	bA = T
	aK = r
aj:
	fC = m.G1
	if fC == 0 {
		goto ak
	}
	bC = ai
	aj = bz
	H = bA
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(h == 4) != 0 {
		goto am
	}
	y = bC
an:
	f9 = m.G1
	if f9 != 0 {
		goto ao
	}
	U = base.B2i32(H == 0)
ap:
	ga = m.G1
	if ga == 0 {
		goto aq
	}
ar:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
at:
	gd = m.G1
	if gd == 0 {
		goto e
	}
au:
	ge = m.G1
	if ge == 0 {
		goto av
	}
e:
	gf = m.G1
	if gf == 0 {
		goto aw
	}
	bJ = aj
	aN = H
ax:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 6) != 0 {
		goto ay
	}
	c8 = y
az:
	C = c8
	ak = bJ
	al = aN
	am = U
j:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 7) != 0 {
		goto aA
	}
aB:
	gn = m.G1
	if gn == 0 {
		goto aC
	}
	bL = f
aD:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	gr = m.G1
	if gr == 0 {
		goto b
	}
	bM = bL
	aO = C
	bN = ak
	bO = al
	bP = am
aG:
	gs = m.G1
	if gs == 0 {
		goto aH
	}
	aP = g
	aQ = bM
	aR = aO
aI:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 9) != 0 {
		goto aJ
	}
aK:
	hb = m.G1
	if hb == 0 {
		goto b
	}
	E = aP
	F = aQ
	bX = aR
	dl = bN
	dm = bO
	I = bP
aL:
	hc = m.G1
	if hc == 0 {
		goto aM
	}
	ao = bX
	bZ = dl
	b0 = dm
aN:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(h == 10) != 0 {
		goto aO
	}
	N = b0
aP:
	h4 = m.G1
	if h4 == 0 {
		goto aQ
	}
	at = ao
	a2 = bZ
aR:
	h9 = m.G1
	if h9|a2 == 0 {
		goto aS
	}
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(h == 11) != 0 {
		goto aT
	}
	dV = N
aU:
	a5 = a2
	P = dV
aV:
	iI = m.G1
	if iI == 0 {
		goto aW
	}
aX:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
	z = at
aZ:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 13) != 0 {
		goto a0
	}
	cq = a5
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(h == 14) != 0 {
		goto a2
	}
	cr = cq
a3:
	jU = m.G1
	if jU == 0 {
		goto a4
	}
	cs = F
a5:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 15) != 0 {
		goto a6
	}
a7:
	jX = m.G1
	if jX == 0 {
		goto b
	}
	bf = E
	aw = cs
	ac = z
	ef = cr
	ct = P
	cu = I
a8:
	jY = m.G1
	if jY == 0 {
		goto a9
	}
	bg = ef
ba:
	jZ = m.G1
	if bg != 0 {
		goto bb
	}
	eg = 1
bc:
	if eg != 0 {
		goto bd
	}
be:
	j2 = m.G1
	if j2 == 0 {
		goto bf
	}
	ei = bf
	ax = aw
	ej = ac
	ek = bg
	el = ct
	em = cu
bg:
	j3 = m.G1
	if j3 == 0 {
		goto bh
	}
	ep = ei
	cv = ax
	cw = ej
	eq = ek
	er = el
	es = em
bi:
	j6 = m.G1
	if j6 == 0 {
		goto bj
	}
	ad = ep
	ay = cv
	Q = cw
	et = eq
	bh = er
	bi = es
bk:
	j7 = m.G1
	if j7 == 0 {
		goto bl
	}
	bj = et
bm:
	j8 = m.G1
	if bj != 0 {
		goto bn
	}
	eu = 1
bo:
	if eu != 0 {
		goto bp
	}
bq:
	kb = m.G1
	if kb == 0 {
		goto br
	}
	bl = ay
	cx = Q
	cy = bj
bs:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(h == 18) != 0 {
		goto bt
	}
bu:
	kf = m.G1
	if kf == 0 {
		goto b
	}
	az = ad
	aA = bl
	R = cx
	bm = cy
	cz = bh
	cA = bi
bv:
	kg = m.G1
	kh = m.G1
	if kh != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = R
	ey = R & 3
bx:
	if ey != 0 {
		goto by
	}
	ez = 1
bz:
	if ez != 0 {
		goto bA
	}
bB:
	kk = m.G1
	if kk == 0 {
		goto bC
	}
	cB = aA
bD:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(h == 20) != 0 {
		goto bE
	}
b:
	ko = m.G1
	if ko == 0 {
		goto bF
	}
bG:
	m.StepsLeft = b
	return
y:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 32
	eF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(G)))
	eH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(G)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(G)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+28))
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = eG
	f = eN
	t = eH
	cC = eI
	cD = eJ
	cE = eK
	cF = eL
	cG = eM
	goto z
c:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = q
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = A
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 32
	m.StepsLeft = b
	return
A:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	h = eU
	goto B
C:
	eW = m.G0
	cH = eW - 16
	m.G0 = cH
	cI = g + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	cL = f + 4
	aB = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aB + 1
	if cK&2097152 != 0 {
		bo = aB
		goto k
	}
	eX = base.B2i32(aB == 0)
	if aB == 0 {
		bo = eX
		goto k
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cM = eY | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cM)
	bo = cM
k:
	*(*int32)(unsafe.Add(a, uint32(cI))) = f
	aC = base.B2i32(cJ == 0)
	S = cJ
	v = cK
	bp = bo
	A = cH
	goto D
E:
	if aC != 0 {
		br = aC
		aE = bp
		goto h
	}
	bq = S + 4
	cN = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cN - 1
	ae = cN
	aD = bq
	goto F
G:
	switch ae {
	case 0:
	case 1:
		goto L
	default:
		br = ae
		aE = aD
		goto h
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn3911(m, 16906984, 1026, 16871538, 16949209)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = g
		j = f
		k = t
		l = ae
		n = S
		o = v
		p = aD
		q = 0
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4506(m, S)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	e6 = *(*int32)(unsafe.Add(a, _consts[32]))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+200))))
	aF = e7 & 1
	goto P
Q:
	if aF != 0 {
		x = aF
		s = S
		e = v
		r = aE
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+12)))
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(w+32)))
	e9 = base.B2i32(d != cP)
	if d != cP {
		x = w
		s = d
		e = v
		r = e9
		goto d
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fa&16 == 0 {
		goto bH
	}
bI:
	if d <= 2800 {
		goto bJ
	}
	if d <= 3152 {
		goto bK
	}
	if d <= 3808 {
		goto bL
	}
	if d == 3809 {
		goto bM
	}
	fd = base.B2i32(d != 4065)
	if d != 4065 {
		x = w
		s = d
		e = v
		r = fd
		goto d
	}
	c = 32
a:
	ff = *(*int32)(unsafe.Add(a, _consts[110]))
	aG = w
	af = d
	ag = c
	ah = ff
	goto R
bH:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cQ = (fb&15 - 1) & -9
	if cQ != 0 {
		x = w
		s = d
		e = v
		r = cQ
		goto d
	}
	goto bI
bM:
	c = 33
	goto a
bN:
	c = 31
	goto a
bO:
	c = 15
	goto a
bP:
	c = 30
	goto a
bQ:
	c = 29
	goto a
bR:
	c = 35
	goto a
bS:
	c = 28
	goto a
bT:
	c = 27
	goto a
bU:
	c = 26
	goto a
bV:
	c = 25
	goto a
bW:
	c = 24
	goto a
bX:
	c = 23
	goto a
bY:
	c = 22
	goto a
bZ:
	fe = base.B2i32(d != 3153)
	if d != 3153 {
		x = w
		s = d
		e = v
		r = fe
		goto d
	}
	c = 16
	goto a
b0:
	c = 14
	goto a
b1:
	c = 12
	goto a
b2:
	c = 11
	goto a
b3:
	c = 10
	goto a
b4:
	c = 9
	goto a
b5:
	c = 18
	goto a
b6:
	c = 17
	goto a
b7:
	c = 8
	goto a
b8:
	c = 7
	goto a
b9:
	c = 6
	goto a
ca:
	c = 5
	goto a
cb:
	c = 4
	goto a
cc:
	c = 3
	goto a
cd:
	c = 2
	goto a
ce:
	c = 1
	goto a
bJ:
	cR = 0
	cS = d - 37
	switch cS {
	case 0:
		goto cb
	case 1:
		goto bQ
	default:
		x = w
		s = d
		e = cR
		r = cS
		goto d
	case 5:
		goto cd
	case 6:
		c = cR
		goto a
	case 8:
		goto ce
	case 10:
		goto cc
	case 23:
		goto b8
	case 25:
		goto b6
	case 87:
		goto bP
	case 96:
		goto bW
	case 98:
		goto bN
	case 99:
		goto b4
	case 101:
		goto b7
	case 102:
		goto b5
	case 103:
		goto ca
	case 104:
		goto b9
	case 106:
		goto bY
	case 108:
		goto b3
	case 109:
		goto b2
	case 114:
		goto bO
	case 118:
		goto b0
	}
bK:
	if d <= 3088 {
		goto cf
	}
	if d == 3089 {
		goto b1
	}
	fc = base.B2i32(d != 3121)
	if d != 3121 {
		x = w
		s = d
		e = v
		r = fc
		goto d
	}
	c = 13
	goto a
cf:
	cT = d - 2801
	switch cT {
	case 0:
		goto bV
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		x = w
		s = d
		e = v
		r = cT
		goto d
	case 16:
		goto bU
	default:
	}
	cU = d - 2833
	switch cU {
	case 0:
		goto bT
	default:
		x = w
		s = d
		e = v
		r = cU
		goto d
	case 16:
		goto bX
	}
bL:
	cV = d - 3569
	switch cV {
	case 0:
		goto bS
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		x = w
		s = d
		e = v
		r = cV
		goto d
	case 16:
		goto bR
	default:
		goto bZ
	}
S:
	m.StepsLeft = b - 1
	fh = Fn7357(m, ah, aG, ag)
	a = m.M
	b = m.StepsLeft
	cW = 1
	fi = m.G1
	if fi == cW {
		i = g
		j = f
		k = t
		l = aG
		n = af
		o = ag
		p = ah
		q = cW
		goto c
	}
	cX = fh
	goto T
U:
	fk = *(*int32)(unsafe.Add(a, _consts[111]))
	aH = fk
	goto V
W:
	m.StepsLeft = b - 1
	fm = Fn7357(m, aH, af, 6)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = g
		j = f
		k = t
		l = aH
		n = af
		o = ag
		p = ah
		q = 2
		goto c
	}
	cY = fm
	goto X
Y:
	bs = x
	goto Z
aa:
	if bs != 0 {
		goto b
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = fq & 15
	goto ab
ac:
	switch B {
	case 0:
	case 1:
		bM = f
		aO = t
		bN = B
		bO = s
		bP = r
		goto aG
	case 2, 3:
		E = g
		F = f
		bX = t
		dl = B
		dm = s
		I = r
		goto aL
	case 4:
		bf = g
		aw = f
		ac = t
		ef = B
		ct = s
		cu = r
		goto a8
	default:
		goto b
	case 6:
		az = g
		aA = f
		R = t
		bm = B
		cz = s
		cA = r
		goto bv
	case 8:
		ei = g
		ax = f
		ej = t
		ek = B
		el = s
		em = r
		goto bg
	case 9:
		ep = g
		cv = f
		cw = t
		eq = B
		er = s
		es = r
		goto bi
	case 11:
		ad = g
		ay = f
		Q = t
		et = B
		bh = s
		bi = r
		goto bk
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bt
	fs = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ai = fs
	aI = base.B2i32(bt == 0)
	T = bt
	goto ad
ae:
	if aI != 0 {
		bw = aI
		goto i
	}
	bu = T & 3
	if bu != 0 {
		bw = bu
		goto i
	}
	bv = bu
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4361(m, g, T)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		i = g
		j = f
		k = ai
		l = bv
		n = T
		o = e
		p = r
		q = 3
		goto c
	}
	goto ah
ai:
	cZ = T + 4
	bx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bx
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bx+85))))
	if fx&8 != 0 {
		goto cg
	}
ch:
	aJ = *(*int32)(unsafe.Add(a, uint32(bx+80)))
	fz = base.B2i32(aJ == 0)
	if aJ == 0 {
		by = fz
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	fA = base.B2i32(c0 == 0)
	if c0 == 0 {
		by = fA
		goto l
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c1 = fB | 16
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c1)
	by = c1
l:
	bz = by
	bA = aJ
	aK = cZ
	goto aj
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fy | 1048576
	goto ch
ak:
	if ai != 0 {
		C = ai
		ak = bz
		al = bA
		am = aK
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bB
	fD = *(*int32)(unsafe.Add(a, _consts[112]))
	bC = bB
	aj = bB
	H = fD
	goto al
am:
	c2 = 2
	fF = m.G1
	if fF == c2 {
		goto ci
	}
	bE = 1
	bF = c2
	bG = 20
cj:
	fN = m.G1
	if fN == 2 {
		goto ck
	}
	c3 = 0
cl:
	fU = m.G1
	if fU == 0 {
		goto cm
	}
	aL = bE
cn:
	fV = m.G1
	c4 = 0
	if base.B2i32(fV == c4)|base.B2i32(c3 == c4) != 0 {
		goto co
	}
	c5 = aL
cp:
	fY = m.G1
	if fY == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f8 = m.G1
	if f8 == 1 {
		i = g
		j = f
		k = bC
		l = aj
		n = H
		o = e
		p = aK
		q = 4
		goto c
	}
	y = c6
	goto an
ci:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(bD)))
	fL = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bE = fK
	bF = fL
	bG = fM
	goto cj
cr:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aL
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 12
	c6 = 0
	goto m
ck:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	c3 = fT
	goto cl
cm:
	aL = bE<<12 | 0 | 26
	goto cn
co:
	m.StepsLeft = b - 1
	fW = Fn4357(m, bF, aL, bG)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto cr
	}
	c5 = fW
	goto cp
cq:
	c6 = c5
	goto m
ao:
	U = aK
	goto ap
aq:
	if U != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(y+8))) = H
	if H&3 != 0 {
		goto e
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4361(m, y, H)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		i = g
		j = f
		k = y
		l = aj
		n = H
		o = e
		p = U
		q = 5
		goto c
	}
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 0
	goto e
aw:
	gg = 2
	*(*uint8)(unsafe.Add(a, uint32(y+16))) = uint8(gg)
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bI
	gh = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(gh+156)))
	c7 = base.B2i32(aM == bI)
	if aM == bI {
		C = y
		ak = c7
		al = aM
		am = U
		goto j
	}
	bJ = c7
	aN = aM
	goto ax
ay:
	bK = 0
	m.StepsLeft = b - 1
	gj = Fn8481(m, aN, 2, bK, y, bK, bK)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = g
		j = f
		k = y
		l = bJ
		n = aN
		o = e
		p = U
		q = 6
		goto c
	}
	c8 = gj
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8484(m, C)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		i = g
		j = f
		k = C
		l = ak
		n = al
		o = e
		p = am
		q = 7
		goto c
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = C
	if C == 0 {
		goto b
	}
	c9 = C & 3
	if c9 != 0 {
		goto b
	}
	bL = c9
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4361(m, g, C)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		i = g
		j = bL
		k = C
		l = ak
		n = al
		o = e
		p = am
		q = 8
		goto c
	}
	goto aF
aH:
	da = 8
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	gu = *(*int32)(unsafe.Add(a, uint32(aO+da)))
	aP = bM + da
	aQ = gt
	aR = gu
	goto aI
aJ:
	gw = m.G1
	if gw == 2 {
		goto cs
	}
	K = aR
	db = D
	V = aP
	bQ = aQ
ct:
	gF = m.G1
	if gF == 2 {
		goto cu
	}
	bR = D
cv:
	gM = m.G1
	if gM == 0 {
		goto cw
	}
	L = db
	an = bQ
	dd = D
cx:
	gQ = m.G1
	if gQ == 0 {
		goto cy
	}
	aT = V
cz:
	gR = m.G1
	de = 0
	if base.B2i32(gR == de)|base.B2i32(bR == de) != 0 {
		goto cA
	}
cB:
	gT = m.G1
	if gT == 0 {
		goto cC
	}
	bT = aT
cD:
	gU = m.G1
	if gU != 0 {
		goto cE
	}
	if 18 <= uint32(an) {
		bW = K
		dg = bT
		goto cF
	}
	df = 18081964
cG:
	bU = bT
	bV = df
cH:
	gV = m.G1
	if gV == 0 {
		goto cI
	}
	bW = bV
	dg = bU
cF:
	gX = m.G1
	if gX == 0 {
		goto cJ
	}
cK:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(bR == 1) != 0 {
		goto cL
	}
cM:
	g0 = m.G1
	if g0 == 0 {
		goto cN
	}
n:
	ha = m.G1
	if ha == 1 {
		i = aP
		j = aQ
		k = aR
		l = bN
		n = bO
		o = e
		p = bP
		q = 9
		goto c
	}
	goto aK
cs:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 16
	gA = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(aS)))
	gC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	K = gD
	db = gE
	V = gB
	bQ = gC
	goto ct
o:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = dk
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = L
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	goto n
cu:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bR = gL
	goto cv
cw:
	gN = m.G0
	bS = gN - 32
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	*(*int32)(unsafe.Add(a, uint32(V+8))) = K
	dc = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(bS)+28)) = dc
	gO = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO+260))))
	L = bS
	an = K + 2
	dd = gP
	goto cx
cy:
	if dd != 0 {
		bT = V
		goto cD
	}
	if uint32(an) < 18 {
		bU = V
		bV = 18081892
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = K
	aT = L + 16
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn3907(m, 16904638, aT)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		di = K
		dj = aT
		dk = 0
		goto o
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	df = K
	goto cG
cI:
	gW = *(*int32)(unsafe.Add(a, uint32(bV+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = gW
	m.G0 = L + 32
	goto n
cJ:
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn3907(m, 16904638, L)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gZ = m.G1
	if gZ == dh {
		di = bW
		dj = dg
		dk = dh
		goto o
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aV
	dn = 8
	*(*int32)(unsafe.Add(a, uint32(F+dn))) = bX
	do = *(*int32)(unsafe.Add(a, uint32(aV+dn)))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	he = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	bY = hd + he<<2
	if uint32(bY) <= uint32(do) {
		goto b
	}
	aW = do
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	hg = base.B2i32(dp&128 == 0)
	if dp&128 == 0 {
		goto cP
	}
	dq = aW + 28
	if uint32(dq) < uint32(bY) {
		aW = dq
		goto cO
	}
	goto b
cP:
	ao = aW
	bZ = hg
	b0 = bY
	goto aN
aO:
	aX = 0
	hi = m.G1
	if hi == 2 {
		goto cQ
	}
	ap = ao
	dr = aX
	ds = aX
cR:
	hq = m.G1
	if hq == 2 {
		goto cS
	}
	b2 = aX
cT:
	hx = m.G1
	if hx == 0 {
		goto cU
	}
	aY = dr
	b3 = ds
cV:
	hA = m.G1
	if hA == 0 {
		goto cW
	}
	W = ap
	X = aY
	aq = b3
	dt = aX
cX:
	hE = m.G1
	if hE == 0 {
		goto cY
	}
	ar = X
	dv = dt
cZ:
	hH = m.G1
	if hH == 0 {
		goto c0
	}
	a0 = W
c1:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(b2 == dw) != 0 {
		goto c2
	}
	b4 = ar
c3:
	hL = m.G1
	if hL == 0 {
		as = b4
		goto p
	}
	dx = a0
	b5 = b4
c4:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(b2 == 1) != 0 {
		goto c5
	}
	dz = b5
c6:
	as = dz
p:
	hP = m.G1
	if hP == 0 {
		goto c7
	}
	dA = as
c8:
	b6 = dA
c9:
	hR = m.G1
	if hR == 0 {
		goto da
	}
	dB = b6
db:
	a1 = dB
f:
	hT = m.G1
	if hT == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h3 = m.G1
	if h3 == 1 {
		i = E
		j = F
		k = ao
		l = bZ
		n = b0
		o = e
		p = I
		q = 10
		goto c
	}
	N = dF
	goto aP
cQ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 12
	hm = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(b1)))
	ho = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ap = hn
	dr = ho
	ds = hp
	goto cR
r:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dE
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dC
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = aq
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dF = 0
	goto q
cS:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	b2 = hw
	goto cT
cU:
	hy = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	aY = 0
	b3 = hz & 128
	goto cV
cW:
	if b3 != 0 {
		a1 = aY
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	hB = base.B2i32(aZ == 0)
	if aZ == 0 {
		a1 = aY
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	hD = *(*int32)(unsafe.Add(a, uint32(ap)))
	W = hD
	X = hC
	aq = aZ
	dt = hB
	goto cX
cY:
	if W != 0 {
		du = *(*int32)(unsafe.Add(a, uint32(X)))
		ar = du
		dv = base.B2i32(du == W)
		goto cZ
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	if hF&31 == 0 {
		b6 = X
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X+36)))
	as = hG
	goto p
c0:
	if dv != 0 {
		dx = W
		b5 = ar
		goto c4
	}
	a0 = (W - ar) >> 2
	goto c1
c2:
	m.StepsLeft = b - 1
	hJ = Fn5566(m, aq, a0)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		dC = a0
		dD = ar
		dE = 0
		goto r
	}
	b4 = hJ
	goto c3
c5:
	m.StepsLeft = b - 1
	hN = Fn5565(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hO = m.G1
	if hO == dy {
		dC = dx
		dD = b5
		dE = dy
		goto r
	}
	dz = hN
	goto c6
c7:
	if as != 0 {
		a1 = as
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	dA = hQ
	goto c8
da:
	hS = *(*int32)(unsafe.Add(a, uint32(b6+36)))
	dB = hS
	goto db
dc:
	dF = a1
	goto q
aQ:
	if N == 0 {
		goto b
	}
	dG = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(h6+28)))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Y == dG {
		goto s
	}
	if Y&3 != 0 {
		goto s
	}
	if dH&31 == 5 {
		dJ = Y
		goto dd
	}
s:
	if dH&8192 != 0 {
		goto de
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	dI = h7
df:
	h8 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = h8
dd:
	at = dJ
	a2 = base.B2i32(N+1073741824 < dG)
	goto aR
de:
	dI = Y + 12
	goto df
aS:
	dK = 1
	dL = N << (uint(dK) % 32)
	a5 = dL
	P = dL | dK
	goto aV
aT:
	b8 = 0
	ib = m.G1
	if ib == 2 {
		goto dg
	}
	au = N
	dM = b8
	dN = b8
dh:
	ik = m.G1
	if ik == 2 {
		goto di
	}
	dO = b8
dj:
	ir = m.G1
	if ir == 0 {
		goto dk
	}
	a3 = dM
	a4 = dN
dl:
	it = m.G1
	dQ = 0
	if base.B2i32(it == dQ)|base.B2i32(dO == dQ) != 0 {
		goto dm
	}
	O = a3
dn:
	iw = m.G1
	if iw == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iH = m.G1
	if iH == 1 {
		i = E
		j = F
		k = at
		l = a2
		n = N
		o = e
		p = I
		q = 11
		goto c
	}
	dV = dU
	goto aU
dg:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(b9)))
	ii = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	au = ih
	dM = ii
	dN = ij
	goto dh
dp:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = au
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = a4
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	dU = 0
	goto t
di:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dO = iq
	goto dj
dk:
	dP = au >> 31
	is = *(*int32)(unsafe.Add(a, _consts[65]))
	a3 = is
	a4 = dP ^ au - dP
	goto dl
dm:
	ca = 1
	m.StepsLeft = b - 1
	iu = Fn3147(m, a3, ca, ca)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == ca {
		goto dp
	}
	O = iu
	goto dn
do:
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if cb&16384 != 0 {
		goto dq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = a4
	dS = cb
	dT = 1
dr:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dT
	if au < 0 {
		goto ds
	}
dt:
	dU = O
	goto t
dq:
	dR = cb&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = dR
	dS = dR
	dT = a4
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(O))) = dS & -8193
	goto dt
aW:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	goto aX
aY:
	m.StepsLeft = b - 1
	iK = Fn2960(m, 2, A)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		i = E
		j = F
		k = at
		l = a5
		n = P
		o = e
		p = I
		q = 12
		goto c
	}
	z = iK
	goto aZ
a0:
	Z = 0
	iN = m.G1
	if iN == 2 {
		goto du
	}
	u = z
	dW = Z
	dX = Z
	a6 = Z
	cd = Z
	a7 = Z
dv:
	iY = m.G1
	if iY == 2 {
		goto dw
	}
	ce = Z
dx:
	i5 = m.G1
	if i5 != 0 {
		goto dy
	}
	cf = base.B2i32(u == 0)
dz:
	i6 = m.G1
	if i6 == 0 {
		goto dA
	}
	a8 = cf
	cg = dX
dB:
	i7 = m.G1
	if i7 == 0 {
		goto dC
	}
	av = a8
	a9 = cg
	ba = a6
	bb = cd
	bc = a7
dD:
	i9 = m.G1
	d1 = 0
	if base.B2i32(i9 == d1)|base.B2i32(ce == d1) != 0 {
		goto dE
	}
	ck = a9
dF:
	jc = m.G1
	if jc == 0 {
		goto dG
	}
dH:
	cl = av
	cm = ck
	cn = ba
	co = bb
	cp = bc
u:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(ce == 1) != 0 {
		goto dI
	}
	d3 = u
dJ:
	bd = d3
g:
	jg = m.G1
	if jg == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jq = m.G1
	if jq == 1 {
		i = E
		j = F
		k = z
		l = a5
		n = P
		o = e
		p = I
		q = 13
		goto c
	}
	cq = ea
	goto a1
du:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 24
	iR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(aa)))
	iT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	u = iS
	dW = iT
	dX = iX
	a6 = iU
	cd = iV
	a7 = iW
	goto dv
w:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = d9
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = d8
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 24
	ea = 0
	goto v
dw:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	ce = i4
	goto dx
dy:
	cf = dW
	goto dz
dA:
	if cf != 0 {
		bd = u
		goto g
	}
	if u&3 != 0 {
		bd = u
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	dZ = dY & 2048
	if dZ != 0 {
		bd = u
		goto g
	}
	a8 = dY & 16789504
	cg = dZ
	goto dB
dC:
	if a8 != 0 {
		cl = a8
		cm = cg
		cn = a6
		co = cd
		cp = a7
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ci = u + 16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj <= ch {
		cl = ch
		cm = cj
		cn = a6
		co = ci
		cp = a7
		goto u
	}
	d0 = u + 20
	i8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	av = ch
	a9 = cj
	ba = i8
	bb = ci
	bc = d0
	goto dD
dE:
	m.StepsLeft = b - 1
	ja = Fn4504(m, ba, av, 4, a9)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		d4 = av
		d5 = a9
		d6 = ba
		d7 = bb
		d8 = bc
		d9 = 0
		goto w
	}
	ck = ja
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(bb))) = av
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck
	goto dH
dI:
	m.StepsLeft = b - 1
	je = Fn5968(m, u)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jf = m.G1
	if jf == d2 {
		d4 = cl
		d5 = cm
		d6 = cn
		d7 = co
		d8 = cp
		d9 = d2
		goto w
	}
	d3 = je
	goto dJ
dK:
	ea = bd
	goto v
a2:
	js = m.G1
	if js == 2 {
		goto dL
	}
	be = z
dM:
	jz = m.G1
	jA = m.G1
	if jA == 2 {
		goto dN
	}
	eb = 0
dO:
	if base.B2i32(jz == 0)|base.B2i32(eb == 0) != 0 {
		goto dP
	}
dQ:
	jI = m.G1
	if jI == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jT = m.G1
	if jT == 1 {
		i = E
		j = F
		k = z
		l = cq
		n = P
		o = e
		p = I
		q = 14
		goto c
	}
	cr = ed
	goto a3
dL:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	be = jy
	goto dM
dS:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	ec = 4
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + ec
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = be
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + ec
	ed = 0
	goto x
dN:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eb = jG
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn6521(m, be)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		goto dS
	}
	goto dQ
dR:
	ed = be
	goto x
a4:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = z
	if z == 0 {
		goto b
	}
	ee = z & 3
	if ee != 0 {
		goto b
	}
	cs = ee
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4361(m, E, z)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		i = E
		j = cs
		k = z
		l = cr
		n = P
		o = e
		p = I
		q = 15
		goto c
	}
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = ac
	bg = ac & 3
	goto ba
bb:
	eg = jZ
	goto bc
bd:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 16) != 0 {
		goto dT
	}
dU:
	goto be
dT:
	m.StepsLeft = b - 1
	Fn4361(m, bf, ac)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		i = bf
		j = aw
		k = ac
		l = bg
		n = ct
		o = e
		p = cu
		q = 16
		goto c
	}
	goto dU
bf:
	eh = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = eh
	ky = *(*int64)(unsafe.Add(a, uint32(eh+40)))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = ky
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = 4614
	en = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = en
	j4 = *(*int32)(unsafe.Add(a, uint32(en+28)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4+260))))
	if j5 != 0 {
		goto dV
	}
	eo = 4616
dW:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = eo
	goto b
dV:
	eo = 4615
	goto dW
bj:
	kz = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv+8))) = kz
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = Q
	bj = Q & 3
	goto bm
bn:
	eu = j8
	goto bo
bp:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(h == 17) != 0 {
		goto dX
	}
dY:
	goto bq
dX:
	m.StepsLeft = b - 1
	Fn4361(m, ad, Q)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		i = ad
		j = ay
		k = Q
		l = bj
		n = bh
		o = e
		p = bi
		q = 17
		goto c
	}
	goto dY
br:
	ev = 36
	ew = ay + ev
	kc = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(kc+ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bk
	if bk == 0 {
		goto b
	}
	ex = bk & 3
	if ex != 0 {
		goto b
	}
	bl = bk
	cx = ex
	cy = ew
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4361(m, ad, bl)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		i = ad
		j = bl
		k = cx
		l = cy
		n = bh
		o = e
		p = bi
		q = 18
		goto c
	}
	goto bu
bw:
	ey = bm
	goto bx
by:
	ez = kg
	goto bz
bA:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(h == 19) != 0 {
		goto dZ
	}
d0:
	goto bB
dZ:
	m.StepsLeft = b - 1
	Fn4361(m, az, R)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		i = az
		j = aA
		k = R
		l = bm
		n = cz
		o = e
		p = cA
		q = 19
		goto c
	}
	goto d0
bC:
	eA = 36
	kl = *(*int32)(unsafe.Add(a, uint32(R+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(kl+eA)))
	*(*int32)(unsafe.Add(a, uint32(aA+eA))) = bn
	if bn == 0 {
		goto b
	}
	if bn&3 != 0 {
		goto b
	}
	cB = bn
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4361(m, az, cB)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		i = az
		j = cB
		k = R
		l = bm
		n = cz
		o = e
		p = cA
		q = 20
		goto c
	}
	goto b
bF:
	m.G0 = A + 16
	goto bG
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ia, ib, ic, id, ie, aw, ig, ih, ii, ij, ik, il, im, in, io int32
	var f, g, h, i, ds, dt, fo, fp, fq, ip, iq, ir, is, it, iu, iv int32
	var j, iw, b3, al, bm, du, ix, fr, iy, iz, dv, dw, b4, dx, dy, iA int32
	var by, d, k, b5, n, iB, fs, dz, iC, bz, b6, p, r, iD, ft, iE int32
	var iF, iG, iH, iI, B, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, b7, a8, dA, dB, b8, D, dC, b9, dD int32
	var dE, dF, l, s, dG, q, dH, dI, dJ, i1, i2, i3, i4, i5, i6, i7 int32
	var w, i8, fu, ca, i9, ja, jb, jc, jd, dK, je, jf, jg, bf, fv, fw int32
	var jh, ji, jj, jk, jl, jm, jn, dL, jo, fx, fy, jp, jq, dM, jr, dN int32
	var bA, fz, js, jt, ju, cb, jv, fA, dO, jw, fB, jx, jy, jz, dP, jA int32
	var jB, fC, jC, cc, jD, jE, jF, fD, jG, fE, fF, jH, fG, fH, jI, jJ int32
	var jK, jL, jM, jN, dQ, jO, jP, jQ, fI, jR, z, jS, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, bn, cd, e, c, dR, bB, bg, o, A, t, u int32
	var jT, ce, fS, fT, dS, dT, cf, jU, dU, cg, fU, fV, a9, ch, ax, J int32
	var bC, jV, fW, jW, jX, fX, jY, dV, bD, ay, jZ, ci, j0, fY, fZ, cj int32
	var j1, j2, ck, dW, j3, f0, j4, j5, j6, j7, j8, j9, ka, ba, kb, kc int32
	var kd, ke, kf, kg, kh, f1, ki, f2, kj, kk, kl, f3, km, kn, f4, f5 int32
	var ko, kp, kq, kr, ks, kt, f6, ku, kv, kw, kx, ky, f7, kz, af, kA int32
	var f8, kB, f9, ga, gb, kC, dX, kD, dY, kE, dZ, bo, d0, gc, bE, gd int32
	var ge, kF, kG, gf, kH, kI, kJ, gg, kK, d1, gh, gi, kL, kM, gj, kN int32
	var d2, gk, gl, bb, bp, H, kO, d3, gm, bF, d4, gn, d5, bq, gp, gq int32
	var gr, bG, gs, gt, gu, d6, d7, gv, gw, d8, d9, ea, eb, ec, cl, cm int32
	var br, kP, gx, cn, co, bH, cp, kQ, ed, ee, cq, ef, eg, kR, kS, kT int32
	var bh, bi, az, F, eh, ei, bI, cr, kU, ej, kV, ek, gy, el, gz, kW int32
	var gA, kX, gB, gC, aA, am, an, bJ, ao, kY, gD, kZ, gE, gF, v, av int32
	var k0, k1, k2, gG, k3, em, bc, k4, cs, k5, k6, k7, ct, k8, gH, k9 int32
	var la, lb, lc, ld, le, lf, bd, lg, lh, li, lj, lk, ll, lm, gI, ln int32
	var gJ, lo, lp, lq, gK, lr, ls, gL, gM, lt, lu, lv, lw, lx, ly, gN int32
	var lz, lA, lB, lC, lD, gO, lE, ap, lF, gP, gQ, lG, gR, lH, en, lI int32
	var eo, lJ, ep, aB, gS, gT, bK, gU, gV, bL, gW, gX, lK, lL, gY, lM int32
	var lN, lO, gZ, lP, bM, g0, lQ, eq, g1, g2, lR, lS, g3, g4, er, cu int32
	var es, et, eu, g5, g6, g7, g8, g9, ha, hb, bj, bN, K, bs, be, cv int32
	var lT, ev, hc, bO, ew, hd, ex, bt, he, hf, hg, bP, hh, hi, hj, ey int32
	var ez, hk, hl, eA, eB, eC, eD, eE, cw, cx, bu, cy, cz, eF, lU, hm int32
	var cA, cB, bQ, cC, cD, cE, lV, eG, eH, cF, eI, eJ, eK, eL, lW, lX int32
	var lY, eM, eN, eO, eP, eQ, eR, hn, cG, eS, eT, cH, cI, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, cJ, e2, cK, e3, e4, cL, e5, e6, e7, lZ, cM int32
	var l6, l7, l8, ho, P, Q, R, S, T, U, aq, ar, as, at, I, au int32
	var ag, ah, V, W, X, Y, G, Z, L, ai, N, aa, O, ab, ac, ad int32
	var ae, l9, e8, cN, hp, cO, hq, bv, bk, hr, cP, ma, mb, mc, md, e9 int32
	var hs, ht, hu, bw, hv, fa, hw, hx, fb, hy, hz, hA, hB, hC, hD, bR int32
	var bS, bT, bU, bV, bW, cQ, cR, cS, cT, cU, cV, cW, cX, cY, bX, bY int32
	var bZ, cZ, b0, c0, c1, c2, c3, c4, c5, c6, c7, c8, me, hE, mf, mg int32
	var mh, mi, mj, mk, ml, hF, mm, mn, mo, mp, mq, mr, ms, hG, mt, mu int32
	var hH, hI, fc, mv, hJ, hK, mw, mx, my, mz, mA, mB, mC, hL, mD, mE int32
	var mF, mG, mH, mI, mJ, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, mK, mL, mM, mN, mO, mP, C, mQ, mR, mS, c9, da, db, dc int32
	var dd, de, df, fd, dg, dh, mT, hM, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, mU, b1, di, dj, dk, dl, bl, fe, ff, fg, b2, mV, fh, mW, bx int32
	var fi, fj, mX, mY, hW, mZ, hX, m0, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, m1, m2, m3, m4, m5, m6, a5, m7, m8, m9 int32
	var h8, na, nb, fk, fl, dm, h9, x, y, dn, do, fm, fn, aj, ak, dp int64
	var dq, dr, a6, a7 int64
	E = 0
	h8 = 0
	ia = m.G1
	if ia == 2 {
		goto y
	}
	f = l0
	g = l1
	h = l2
	i = l3
	ds = l4
	dt = l5
	fo = E
	fp = E
	fq = E
z:
	ip = m.G1
	if ip == 2 {
		goto A
	}
	j = E
B:
	iw = m.G1
	if iw == 0 {
		goto C
	}
	by = ds
	d = dt
	k = fo
	b5 = fp
	n = fq
D:
	iB = m.G1
	if iB == 0 {
		goto E
	}
	p = by
	r = b5
F:
	iD = m.G1
	ft = 0
	if base.B2i32(iD == ft)|base.B2i32(j == ft) != 0 {
		goto G
	}
	hM = f
	hN = g
	hO = h
	hP = i
	hQ = p
	hR = d
	hS = k
	hT = j
	hU = r
	hV = n
H:
	mU = m.G1
	if mU == 0 {
		goto I
	}
	b1 = hM
	di = hN
	dj = hO
	dk = hP
	dl = hQ
	bl = hR
	fe = hS
	ff = hT
	fg = hU
	b2 = hV
j:
	mV = m.G1
	if mV == 0 {
		goto J
	}
	fi = dl
	fj = fg
K:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(ff == 1) != 0 {
		goto L
	}
	hX = b1
M:
	m0 = m.G1
	if m0 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 36
	ie = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)))
	ih = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	il = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	im = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	in = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	io = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	f = ig
	g = ih
	h = ii
	i = ij
	ds = ik
	dt = il
	fo = io
	fp = im
	fq = in
	goto z
k:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = h7
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = hY
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = h1
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = h2
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = h3
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = h5
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = h6
	*(*int32)(unsafe.Add(a, uint32(a5)+32)) = h4
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 36
	m.StepsLeft = b
	return 0
A:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	j = iv
	goto B
C:
	b3 = ds
	al = dt
	bm = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = al & 3
	switch du - 1 {
	case 0, 2:
		goto g
	default:
	}
	if al&255 == 14 {
		goto g
	}
	if al == 0 {
		goto l
	}
	if du != 0 {
		goto l
	}
	ix = *(*int32)(unsafe.Add(a, uint32(al)))
	if ix&31 == 20 {
		goto g
	}
l:
	fr = al + 20
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if iy&1 == 0 {
		goto O
	}
	dv = fr
P:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if dw&2048 != 0 {
		goto Q
	}
	b4 = bm
R:
	dx = dv + 4
	dy = int32(uint32(dw&512) >> 9)
	switch dw&255 - 1 {
	case 0:
		goto S
	case 1, 2:
		goto T
	default:
	}
	b3 = dy
	al = dx | 1
	bm = b4
	goto f
U:
	by = b3
	d = al
	k = bm
	b5 = base.B2i32(bm == 0)
	n = du
	goto D
g:
	goto U
O:
	iz = *(*int32)(unsafe.Add(a, uint32(fr)))
	dv = iz
	goto P
Q:
	b4 = al
	goto R
T:
	iA = *(*int32)(unsafe.Add(a, uint32(dx)))
	b3 = dy
	al = iA
	bm = b4
	goto f
S:
	b3 = dy
	al = dx | 3
	bm = b4
	goto f
E:
	if b5 != 0 {
		b1 = f
		di = g
		dj = h
		dk = i
		dl = by
		bl = d
		fe = k
		ff = j
		fg = b5
		b2 = n
		goto j
	}
	fs = d & 3
	switch fs - 1 {
	case 0:
		bz = E
		goto c
	default:
	case 2:
		goto V
	}
	if d&255 != 14 {
		goto W
	}
X:
	b6 = 2
Y:
	if b6 != 0 {
		b1 = f
		di = g
		dj = h
		dk = i
		dl = by
		bl = d
		fe = k
		ff = j
		fg = b6
		b2 = n
		goto j
	}
	p = by & 1
	r = b6
	goto F
c:
	b6 = bz
	goto Y
V:
	bz = 1
	goto c
W:
	dz = 3
	if d == 0 {
		bz = dz
		goto c
	}
	if fs != 0 {
		bz = dz
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(d)))
	if iC&31 != 20 {
		bz = dz
		goto c
	}
	goto X
G:
	iE = m.G1
	if iE == 2 {
		goto Z
	}
	b7 = d
	a8 = i
	dA = E
	dB = E
	b8 = k
	D = h
	dC = E
	b9 = E
	dD = E
	dE = E
	dF = E
	l = f
	s = g
	dG = E
	q = p
	dH = E
	dI = E
	dJ = E
	fk = h8
	fl = h8
aa:
	i1 = m.G1
	if i1 == 2 {
		goto ab
	}
	w = E
ac:
	i8 = m.G1
	fu = 0
	if base.B2i32(i8 == fu)|base.B2i32(w == fu) != 0 {
		goto ad
	}
	z = dJ
ae:
	jS = m.G1
	if jS == 0 {
		goto af
	}
	bn = b7
	cd = dA
	e = dB
	c = b8
	dR = dC
	bB = dD
	bg = dE
	o = dF
	A = dG
	t = dH
	u = dI
	x = fk
	y = fl
ag:
	jT = m.G1
	if jT == 0 {
		goto ah
	}
	a9 = bn
	ch = cd
	ax = dR
	J = b9
	bC = bB
ai:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(w == 1) != 0 {
		goto aj
	}
ak:
	jX = m.G1
	if jX == 0 {
		goto al
	}
	dV = a8
	bD = ch
	ay = bg
am:
	jZ = m.G1
	if jZ == 0 {
		goto an
	}
	ci = dV
ao:
	j0 = m.G1
	if j0 == 0 {
		goto ap
	}
	ck = ci
	dW = bD
aq:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(w == 2) != 0 {
		goto ar
	}
	af = a9
as:
	kA = m.G1
	if kA == 0 {
		goto at
	}
	gk = ck
	gl = dW
au:
	bb = af
	bp = gk
	H = gl
e:
	kO = m.G1
	if kO == 0 {
		goto av
	}
	cl = bb
	cm = bp
	br = H
aw:
	kP = m.G1
	if kP == 0 {
		goto ax
	}
	cn = cl
	co = cm
	bH = br
	cp = bC
ay:
	kQ = m.G1
	if kQ == 0 {
		goto az
	}
	ed = cn
	ee = co
	cq = bH
	ef = D
	eg = cp
aA:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(w == 3) != 0 {
		goto aB
	}
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	bh = ed
	bi = ee
	az = cq
	F = ef
	eh = ax
	ei = J
	bI = eg
	cr = ay
m:
	kU = m.G1
	if kU == 0 {
		goto aE
	}
	aA = bh
	am = eh
	an = ei
	bJ = bI
	ao = cr
aF:
	kY = m.G1
	if kY == 0 {
		goto aG
	}
	v = e
	av = bJ
aH:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(w == 4) != 0 {
		goto aI
	}
aJ:
	k2 = m.G1
	if k2 == 0 {
		goto aK
	}
	em = bi
	bc = az
aL:
	k4 = m.G1
	if k4 == 0 {
		goto aM
	}
	cs = em
aN:
	k5 = m.G1
	if k5 == 0 {
		goto aO
	}
	ct = cs
aP:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(w == 5) != 0 {
		goto aQ
	}
	ap = ct
aR:
	lF = m.G1
	if lF == 0 {
		goto aS
	}
	g6 = aA
	g7 = ap
	g8 = bc
	g9 = am
	ha = an
	hb = av
aT:
	bj = g6
	bN = g7
	K = g8
	bs = g9
	be = ha
	cv = hb
h:
	lT = m.G1
	if lT == 0 {
		goto aU
	}
	cw = bj
	cx = bN
	bu = K
	cy = bs
	cz = be
	eF = cv
aV:
	lU = m.G1
	if lU == 0 {
		goto aW
	}
	cA = cw
	cB = cx
	bQ = bu
	cC = cy
	cD = cz
	cE = eF
aX:
	lV = m.G1
	if lV == 0 {
		goto aY
	}
	eG = cA
	eH = cB
	cF = bQ
	eI = F
	eJ = cC
	eK = cD
	eL = cE
aZ:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(w == 6) != 0 {
		goto a0
	}
a1:
	lY = m.G1
	if lY == 0 {
		goto a2
	}
	eM = f
	eN = g
	eO = h
	eP = i
	eQ = p
	eR = d
	hn = eG
	cG = eH
	eS = cF
	eT = v
	cH = c
	cI = eI
	eU = eJ
	eV = eK
	eW = eL
	eX = k
	eY = j
	eZ = r
	e0 = ao
	e1 = n
	cJ = o
	e2 = w
	cK = l
	e3 = s
	e4 = A
	cL = q
	e5 = t
	e6 = u
	e7 = z
	fm = x
	fn = y
a3:
	lZ = m.G1
	if lZ != 0 {
		goto a4
	}
	cM = cL ^ 1
a5:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(e2 == 7) != 0 {
		goto a6
	}
	ho = eW
a7:
	P = eM
	Q = eN
	R = eO
	S = eP
	T = eQ
	U = eR
	aq = cM
	ar = cG
	as = eS
	at = eT
	I = cH
	au = cI
	ag = eU
	ah = eV
	V = ho
	W = eX
	X = eY
	Y = eZ
	G = e0
	Z = e1
	L = cJ
	ai = e2
	N = cK
	aa = e3
	O = e4
	ab = cL
	ac = e5
	ad = e6
	ae = e7
	aj = fm
	ak = fn
a:
	l9 = m.G1
	if l9 == 0 {
		goto a8
	}
	bR = P
	bS = Q
	bT = R
	bU = S
	bV = T
	bW = U
	cQ = aq
	cR = ar
	cS = as
	cT = at
	cU = I
	cV = au
	cW = ag
	cX = ah
	cY = V
	bX = W
	bY = X
	bZ = Y
	cZ = G
	b0 = Z
	c0 = L
	c1 = ai
	c2 = N
	c3 = aa
	c4 = O
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	dq = aj
	dr = ak
i:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(c1 == 8) != 0 {
		goto a9
	}
ba:
	mJ = m.G1
	if mJ == 0 {
		goto bb
	}
	c9 = bR
	da = bS
	db = bT
	dc = bU
	dd = bV
	de = bW
	df = bX
	fd = bY
	dg = bZ
	dh = b0
n:
	mT = m.G1
	if mT == 1 {
		hY = c9
		hZ = da
		h0 = db
		h1 = dc
		h2 = dd
		h3 = de
		h4 = df
		h5 = dg
		h6 = dh
		h7 = 0
		goto k
	}
	hM = c9
	hN = da
	hO = db
	hP = dc
	hQ = dd
	hR = de
	hS = df
	hT = fd
	hU = dg
	hV = dh
	goto H
Z:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 88
	iI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(B)))
	iK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(B)+24))
	iO = *(*int32)(unsafe.Add(a, uint32(B)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(B)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(B)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(B)+44))
	iT = *(*int32)(unsafe.Add(a, uint32(B)+48))
	iU = *(*int32)(unsafe.Add(a, uint32(B)+52))
	iV = *(*int32)(unsafe.Add(a, uint32(B)+56))
	na = *(*int64)(unsafe.Add(a, uint32(B)+60))
	iW = *(*int32)(unsafe.Add(a, uint32(B)+68))
	iX = *(*int32)(unsafe.Add(a, uint32(B)+72))
	iY = *(*int32)(unsafe.Add(a, uint32(B)+76))
	nb = *(*int64)(unsafe.Add(a, uint32(B)+80))
	iZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	b7 = i0
	a8 = iL
	dA = iO
	dB = iP
	b8 = iN
	D = iK
	dC = iQ
	b9 = iR
	dD = iS
	dE = iT
	dF = iU
	l = iJ
	s = iZ
	dG = iV
	q = iM
	dH = iW
	dI = iX
	dJ = iY
	fk = na
	fl = nb
	goto aa
b:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = a4
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(C)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = a3
	*(*int64)(unsafe.Add(a, uint32(C)+80)) = a7
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 88
	c9 = aC
	da = aD
	db = aE
	dc = aF
	dd = aG
	de = aH
	df = aR
	fd = aS
	dg = aT
	dh = aV
	goto n
ab:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	w = i7
	goto ac
ad:
	ca = 0
	i9 = m.G1
	if i9 == 2 {
		goto bc
	}
	bf = b8
	fv = ca
	fw = ca
bd:
	jh = m.G1
	if jh == 2 {
		goto be
	}
	dL = ca
bf:
	jo = m.G1
	if jo == 0 {
		goto bg
	}
	dN = fv
	bA = fw
	fz = ca
bh:
	js = m.G1
	if js == 0 {
		goto bi
	}
	cb = dN
bj:
	jv = m.G1
	if cb != 0 {
		goto bk
	}
	fA = 1
bl:
	dO = 0
	jw = m.G1
	if base.B2i32(jw == dO)|base.B2i32(dL == dO) != 0 {
		goto bm
	}
	fB = dO
bn:
	if fB != 0 {
		goto bo
	}
bp:
	jy = m.G1
	if jy == 0 {
		goto bq
	}
	dP = bA
br:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(dL == 1) != 0 {
		goto bs
	}
	cc = bf
bt:
	jD = m.G1
	if jD == 0 {
		goto bu
	}
	fE = cb
bv:
	fF = fE
bw:
	jH = m.G1
	if jH == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jR = m.G1
	if jR == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = b7
		aJ = a8
		aK = dA
		aL = dB
		aM = b8
		aN = D
		aO = dC
		aP = b9
		aQ = dD
		aR = k
		aS = j
		aT = r
		aU = dE
		aV = n
		aW = dF
		aX = l
		aY = s
		aZ = dG
		a0 = q
		a1 = dH
		a2 = dI
		a3 = dJ
		a6 = fk
		a7 = fl
		a4 = 0
		goto b
	}
	z = fI
	goto ae
bc:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 12
	jd = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(dK)))
	jf = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	bf = je
	fv = jg
	fw = jf
	goto bd
p:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fH
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bf
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = cb
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 12
	fI = 0
	goto o
be:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dL = jn
	goto bf
bg:
	fx = bf + 20
	fy = 0
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(bf+16))))
	if jp&1 == fy {
		goto by
	}
	dM = fx
bz:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	dN = fy
	bA = dM
	fz = base.B2i32(jr&8 == 0)
	goto bh
by:
	jq = *(*int32)(unsafe.Add(a, uint32(fx)))
	dM = jq
	goto bz
bi:
	if fz != 0 {
		fF = dN
		goto bw
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+2)))
	cb = ju & 64
	goto bj
bk:
	fA = jv
	goto bl
bm:
	fB = fA
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn6298(m, bf, bA)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		fG = bA
		fH = 0
		goto p
	}
	goto bp
bq:
	jz = *(*int32)(unsafe.Add(a, _consts[113]))
	dP = jz
	goto br
bs:
	m.StepsLeft = b - 1
	jB = Fn8378(m, bf, dP)
	a = m.M
	b = m.StepsLeft
	fC = 1
	jC = m.G1
	if jC == fC {
		fG = dP
		fH = fC
		goto p
	}
	cc = jB
	goto bt
bu:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+1)))
	if jE&32 != 0 {
		goto bA
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cc+20)))
	fD = jF
bB:
	jG = *(*int32)(unsafe.Add(a, uint32(fD+4)))
	fE = jG
	goto bv
bA:
	fD = cc + 12
	goto bB
bx:
	fI = fF
	goto o
af:
	fJ = b7 & -4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+8)))
	fL = 4
	fM = *(*int32)(unsafe.Add(a, uint32(fK+fL)))
	fN = 16
	fO = fM + fN
	dm = *(*int64)(unsafe.Add(a, uint32(fO)))
	fP = base.I32_wrap_i64(dm)
	h9 = dm & 1
	fQ = *(*int32)(unsafe.Add(a, uint32(s+fL)))
	fR = *(*int32)(unsafe.Add(a, uint32(D+fN)))
	bn = fM
	cd = fP
	e = int32(uint32(fP) >> 24)
	c = fQ - fR<<2
	dR = fO
	bB = base.B2i32(h9 == 0)
	bg = base.I32_wrap_i64(int64(uint64(dm) >> 40))
	o = fK
	A = fJ
	t = fQ
	u = fR
	x = dm
	y = h9
	goto ag
ah:
	if bB != 0 {
		bh = bn
		bi = a8
		az = cd
		F = D
		eh = dR
		ei = b9
		bI = bB
		cr = bg
		goto m
	}
	ce = base.I32_wrap_i64(int64(uint64(x) >> 8))
	fS = ce & 24958
	if fS != 0 {
		bh = bn
		bi = a8
		az = cd
		F = D
		eh = fS
		ei = ce
		bI = bB
		cr = bg
		goto m
	}
	fT = 8
	dS = *(*int32)(unsafe.Add(a, uint32(l+fT)))
	dT = 28
	cf = dS - dT
	jU = *(*int32)(unsafe.Add(a, uint32(bn+fT)))
	dU = 2
	cg = jU<<(uint(dU)%32) + c
	fU = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	fV = base.B2i32(uint32(cf) <= uint32(cg+fU<<(uint(dU)%32)+dT))
	if uint32(cf) <= uint32(cg+fU<<(uint(dU)%32)+dT) {
		bR = f
		bS = g
		bT = h
		bU = i
		bV = p
		bW = d
		cQ = fV
		cR = a8
		cS = dS
		cT = e
		cU = c
		cV = D
		cW = cf
		cX = ce
		cY = cg
		bX = k
		bY = j
		bZ = r
		cZ = bg
		b0 = n
		c0 = o
		c1 = w
		c2 = l
		c3 = s
		c4 = A
		c5 = q
		c6 = t
		c7 = u
		c8 = z
		dq = x
		dr = y
		goto i
	}
	a9 = fV
	ch = dS
	ax = cf
	J = ce
	bC = cg
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8798(m, ch, D, a8, e)
	a = m.M
	b = m.StepsLeft
	fW = 1
	jW = m.G1
	if jW == fW {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = a9
		aJ = a8
		aK = ch
		aL = e
		aM = c
		aN = D
		aO = ax
		aP = J
		aQ = bC
		aR = k
		aS = j
		aT = r
		aU = bg
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = fW
		goto b
	}
	goto ak
al:
	fX = D + 16
	jY = *(*int32)(unsafe.Add(a, uint32(fX)))
	dV = fX
	bD = jY
	ay = bg & 255
	goto am
an:
	if q != 0 {
		cl = a9
		cm = dV
		br = bD
		goto aw
	}
	ci = base.B2i32(bD != 1)
	goto ao
ap:
	if ci != 0 {
		bb = a9
		bp = ci
		H = bD
		goto e
	}
	fY = 0
	fZ = base.B2i32(J&128 == fY)
	if fZ == fY {
		goto bC
	}
	cj = 1
	j1 = base.B2i32(J&cj == 0)
	if J&cj == 0 {
		bb = a9
		bp = j1
		H = cj
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = j2
	dW = cj
	goto aq
bC:
	bb = a9
	bp = fZ
	H = 1
	goto e
ar:
	f0 = 0
	j4 = m.G1
	if j4 == 2 {
		goto bD
	}
	ba = ck
bE:
	kb = m.G1
	if kb == 2 {
		goto bF
	}
	f1 = f0
bG:
	ki = m.G1
	if ki != 0 {
		goto bH
	}
	f2 = base.B2i32(ba == 0)
bI:
	kj = m.G1
	if kj == 0 {
		goto bJ
	}
bK:
	kl = m.G1
	f3 = 0
	if base.B2i32(kl == f3)|base.B2i32(f1 == f3) != 0 {
		goto bL
	}
	f4 = ba
bM:
	f5 = f4
bN:
	ko = m.G1
	if ko == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kz = m.G1
	if kz == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = a9
		aJ = ck
		aK = dW
		aL = e
		aM = c
		aN = D
		aO = ax
		aP = J
		aQ = bC
		aR = k
		aS = j
		aT = r
		aU = ay
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 2
		goto b
	}
	af = f7
	goto as
bD:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	ba = ka
	goto bE
bP:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	f6 = 4
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + f6
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = ba
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + f6
	f7 = 0
	goto q
bF:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	f1 = kh
	goto bG
bH:
	f2 = f0
	goto bI
bJ:
	if f2 != 0 {
		goto r
	}
	if ba&3 != 0 {
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kk&31 == 7 {
		f5 = ba
		goto bN
	}
r:
	goto bK
bL:
	m.StepsLeft = b - 1
	km = Fn5987(m, ba, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		goto bP
	}
	f4 = km
	goto bM
bO:
	f7 = f5
	goto q
at:
	if af == 2 {
		goto bQ
	}
	f9 = D + 16
	ga = 0
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	if gb&8192 != 0 {
		goto bR
	}
	kC = *(*int32)(unsafe.Add(a, uint32(af+12)))
	dX = kC
bS:
	kD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(kD+16)))
	if dY&1 == 0 {
		goto bT
	}
	dZ = int32(uint32(dY) >> 24)
bU:
	if dX < dZ {
		goto bV
	}
	bo = dZ
bW:
	if bo <= 0 {
		goto bX
	}
	d0 = af + 12
	if bo != 1 {
		goto bY
	}
	gh = ga
bZ:
	gi = gh << 2
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if kL&32 != 0 {
		goto b0
	}
	kM = *(*int32)(unsafe.Add(a, uint32(af+20)))
	gj = kM
b1:
	kN = *(*int32)(unsafe.Add(a, uint32(gj+gi)))
	*(*int32)(unsafe.Add(a, uint32(c+gi))) = kN
b2:
	d2 = bo
b3:
	*(*int32)(unsafe.Add(a, uint32(f9))) = d2
	gk = f9
	gl = d2
	goto au
bQ:
	f8 = D + 16
	kB = *(*int32)(unsafe.Add(a, uint32(f8)))
	bb = af
	bp = f8
	H = kB
	goto e
bR:
	dX = int32(uint32(gb)>>15) & 127
	goto bS
bT:
	kE = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	dZ = kE
	goto bU
bV:
	bo = dX
	goto bW
bX:
	d2 = 0
	goto b3
bY:
	gc = af + 20
	bE = 4
	gd = ga
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = c + bE
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if kF&32 != 0 {
		goto b5
	}
	kG = *(*int32)(unsafe.Add(a, uint32(gc)))
	gf = kG
b6:
	kH = *(*int32)(unsafe.Add(a, uint32(gf+bE-4)))
	*(*int32)(unsafe.Add(a, uint32(ge-4))) = kH
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if kI&32 != 0 {
		goto b7
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	gg = kJ
b8:
	kK = *(*int32)(unsafe.Add(a, uint32(gg+bE)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = kK
	d1 = gd + 2
	if bo&2147483646 != d1 {
		bE = bE + 8
		gd = d1
		goto b4
	}
	if bo&1 == 0 {
		goto b2
	}
	gh = d1
	goto bZ
b5:
	gf = d0
	goto b6
b7:
	gg = d0
	goto b8
b0:
	gj = d0
	goto b1
av:
	d3 = 0
	if H == e {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = bb
		ar = bp
		as = H
		at = e
		I = c
		au = D
		ag = ax
		ah = J
		V = d3
		W = k
		X = j
		Y = r
		G = ay
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	gm = base.B2i32(e <= H)
	if e <= H {
		cn = bb
		co = gm
		bH = H
		cp = d3
		goto ay
	}
	bF = e - H
	if bF <= 0 {
		d9 = bb
		ea = gm
		eb = bF
		ec = J
		goto s
	}
	d4 = bF & 7
	if uint32(H-e) <= 4294967288 {
		goto b9
	}
	gs = bF
	gt = J
	gu = 0
ca:
	d6 = 2
	d7 = t + (gu<<(uint(d6)%32) + H<<(uint(d6)%32) - u<<(uint(d6)%32))
	gv = d4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	gw = d7 + 4
	d8 = gv - 1
	if d8 != 0 {
		d7 = gw
		gv = d8
		goto cb
	}
	d9 = gw
	ea = d8
	eb = gs
	ec = gt
s:
	*(*int32)(unsafe.Add(a, uint32(D+16))) = e
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = d9
	ar = ea
	as = H
	at = e
	I = c
	au = D
	ag = eb
	ah = ec
	V = d3
	W = k
	X = j
	Y = r
	G = ay
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
b9:
	gn = 0
	d5 = gn - bF&2147483640
	bq = c + H<<2
	gp = gn
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bq))) = dn
	*(*int64)(unsafe.Add(a, uint32(bq+24))) = dn
	*(*int64)(unsafe.Add(a, uint32(bq+16))) = dn
	gq = 8
	*(*int64)(unsafe.Add(a, uint32(bq+gq))) = dn
	gr = bq + 32
	bG = gp - gq
	if bG != d5 {
		bq = gr
		gp = bG
		goto cc
	}
	if d4 == 0 {
		d9 = gr
		ea = d4
		eb = d5
		ec = bG
		goto s
	}
	gs = d5
	gt = bG
	gu = 0 - bG
	goto ca
ax:
	gx = base.B2i32(br != e)
	if br != e {
		ed = cl
		ee = cm
		cq = br
		ef = gx
		eg = bC
		goto aA
	}
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cl
	ar = cm
	as = br
	at = e
	I = c
	au = gx
	ag = ax
	ah = J
	V = 0
	W = k
	X = j
	Y = r
	G = ay
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
az:
	if uint32(bH) <= uint32(e) {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = cn
		ar = co
		as = bH
		at = e
		I = c
		au = D
		ag = ax
		ah = J
		V = cp
		W = k
		X = j
		Y = r
		G = ay
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D+16))) = e
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cn
	ar = co
	as = bH
	at = e
	I = c
	au = D
	ag = ax
	ah = J
	V = cp
	W = k
	X = j
	Y = r
	G = ay
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
aB:
	m.StepsLeft = b - 1
	Fn8828(m, l, o, 0, cq, e, e)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = ed
		aJ = ee
		aK = cq
		aL = e
		aM = c
		aN = ef
		aO = ax
		aP = J
		aQ = eg
		aR = k
		aS = j
		aT = r
		aU = ay
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 3
		goto b
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ej = base.I32_wrap_i64(y)
	if ej == 0 {
		goto cd
	}
	ek = cr & 255
ce:
	gy = 8
	el = *(*int32)(unsafe.Add(a, uint32(l+gy)))
	gz = 28
	kW = *(*int32)(unsafe.Add(a, uint32(bh+gy)))
	gA = 2
	kX = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if uint32(el-gz) <= uint32(kW<<(uint(gA)%32)+c+kX<<(uint(gA)%32)+gz) {
		bR = f
		bS = g
		bT = h
		bU = i
		bV = p
		bW = d
		cQ = bh
		cR = bi
		cS = az
		cT = e
		cU = c
		cV = F
		cW = el
		cX = ej
		cY = bI
		bX = k
		bY = j
		bZ = r
		cZ = ek
		b0 = n
		c0 = o
		c1 = w
		c2 = l
		c3 = s
		c4 = A
		c5 = q
		c6 = t
		c7 = u
		c8 = z
		dq = x
		dr = y
		goto i
	}
	if bI != 0 {
		goto cf
	}
	gB = bh + 17
cg:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(gB))))
	aA = gC
	am = el
	an = ej
	bJ = gC & 24958
	ao = ek
	goto aF
cd:
	kV = *(*int32)(unsafe.Add(a, uint32(az+4)))
	ek = kV
	goto ce
cf:
	gB = az
	goto cg
aG:
	if bJ != 0 {
		eM = f
		eN = g
		eO = h
		eP = i
		eQ = p
		eR = d
		hn = aA
		cG = bi
		eS = az
		eT = e
		cH = c
		cI = F
		eU = am
		eV = an
		eW = bJ
		eX = k
		eY = j
		eZ = r
		e0 = ao
		e1 = n
		cJ = o
		e2 = w
		cK = l
		e3 = s
		e4 = A
		cL = q
		e5 = t
		e6 = u
		e7 = z
		fm = x
		fn = y
		goto a3
	}
	if an != 0 {
		goto ch
	}
	gD = az + 8
	kZ = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = gD
	gF = kZ
ci:
	v = gF
	av = gE
	goto aH
ch:
	gE = bJ
	gF = e
	goto ci
aI:
	m.StepsLeft = b - 1
	Fn8798(m, am, F, bi, v)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = aA
		aJ = bi
		aK = az
		aL = v
		aM = c
		aN = F
		aO = am
		aP = an
		aQ = av
		aR = k
		aS = j
		aT = r
		aU = ao
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 4
		goto b
	}
	goto aJ
aK:
	gG = F + 16
	k3 = *(*int32)(unsafe.Add(a, uint32(gG)))
	em = gG
	bc = k3
	goto aL
aM:
	if q != 0 {
		cw = aA
		cx = em
		bu = bc
		cy = am
		cz = an
		eF = av
		goto aV
	}
	cs = base.B2i32(aA&129 != 1)
	goto aN
aO:
	if cs != 0 {
		bj = aA
		bN = cs
		K = bc
		bs = am
		be = an
		cv = av
		goto h
	}
	k6 = base.B2i32(bc != 1)
	if bc != 1 {
		bj = aA
		bN = k6
		K = bc
		bs = am
		be = an
		cv = av
		goto h
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = k7
	goto aP
aQ:
	gH = 0
	k9 = m.G1
	if k9 == 2 {
		goto cj
	}
	bd = ct
ck:
	lg = m.G1
	if lg == 2 {
		goto cl
	}
	gI = gH
cm:
	ln = m.G1
	if ln != 0 {
		goto cn
	}
	gJ = base.B2i32(bd == 0)
co:
	lo = m.G1
	if lo == 0 {
		goto cp
	}
cq:
	lq = m.G1
	gK = 0
	if base.B2i32(lq == gK)|base.B2i32(gI == gK) != 0 {
		goto cr
	}
	gL = bd
cs:
	gM = gL
ct:
	lt = m.G1
	if lt == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lE = m.G1
	if lE == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = aA
		aJ = ct
		aK = bc
		aL = v
		aM = c
		aN = F
		aO = am
		aP = an
		aQ = av
		aR = k
		aS = j
		aT = r
		aU = ao
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 5
		goto b
	}
	ap = gO
	goto aR
cj:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	bd = lf
	goto ck
cv:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	gN = 4
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + gN
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = bd
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + gN
	gO = 0
	goto t
cl:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	gI = lm
	goto cm
cn:
	gJ = gH
	goto co
cp:
	if gJ != 0 {
		goto u
	}
	if bd&3 != 0 {
		goto u
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if lp&31 == 7 {
		gM = bd
		goto ct
	}
u:
	goto cq
cr:
	m.StepsLeft = b - 1
	lr = Fn5987(m, bd, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto cv
	}
	gL = lr
	goto cs
cu:
	gO = gM
	goto t
aS:
	gP = base.B2i32(ap != 2)
	if gP == 0 {
		goto cw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gR&8192 != 0 {
		goto cx
	}
	lH = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	en = lH
cy:
	lI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	eo = *(*int32)(unsafe.Add(a, uint32(lI+16)))
	if eo&1 == 0 {
		goto cz
	}
	ep = int32(uint32(eo) >> 24)
cA:
	if en < ep {
		goto cB
	}
	aB = ep
cC:
	gS = 0
	gT = base.B2i32(gS < aB)
	if gT == gS {
		goto cD
	}
	bK = ap + 12
	gU = 0
	if aB != 1 {
		goto cE
	}
	eq = gU
	g1 = av
cF:
	g2 = eq << 2
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if lR&32 != 0 {
		goto cG
	}
	lS = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	g3 = lS
cH:
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+g2)))
	*(*int32)(unsafe.Add(a, uint32(c+g2))) = g4
	er = g4
	cu = aB
	es = bK
	et = eq
	eu = g1
v:
	g5 = F + 16
	*(*int32)(unsafe.Add(a, uint32(g5))) = cu
	g6 = er
	g7 = g5
	g8 = cu
	g9 = es
	ha = et
	hb = eu
	goto aT
cw:
	gQ = F + 16
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bj = gP
	bN = gQ
	K = lG
	bs = am
	be = an
	cv = av
	goto h
cx:
	en = int32(uint32(gR)>>15) & 127
	goto cy
cz:
	lJ = *(*int32)(unsafe.Add(a, uint32(eo+8)))
	ep = lJ
	goto cA
cB:
	aB = en
	goto cC
cD:
	er = gT
	cu = 0
	es = am
	et = an
	eu = av
	goto v
cE:
	gV = ap + 20
	bL = 4
	gW = gU
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = bL + c
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if lK&32 != 0 {
		goto cJ
	}
	lL = *(*int32)(unsafe.Add(a, uint32(gV)))
	gY = lL
cK:
	lM = *(*int32)(unsafe.Add(a, uint32(gY+bL-4)))
	*(*int32)(unsafe.Add(a, uint32(gX-4))) = lM
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if lN&32 != 0 {
		goto cL
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gV)))
	gZ = lO
cM:
	lP = *(*int32)(unsafe.Add(a, uint32(gZ+bL)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = lP
	bM = gW + 2
	g0 = base.B2i32(aB&2147483646 != bM)
	if aB&2147483646 != bM {
		bL = bL + 8
		gW = bM
		goto cI
	}
	lQ = base.B2i32(aB&1 == 0)
	if aB&1 == 0 {
		er = lQ
		cu = aB
		es = bK
		et = bM
		eu = g0
		goto v
	}
	eq = bM
	g1 = g0
	goto cF
cJ:
	gY = bK
	goto cK
cL:
	gZ = bK
	goto cM
cG:
	g3 = bK
	goto cH
aU:
	ev = 0
	if K == v {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = bj
		ar = bN
		as = K
		at = v
		I = c
		au = F
		ag = bs
		ah = be
		V = ev
		W = k
		X = j
		Y = r
		G = ao
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	hc = base.B2i32(v <= K)
	if v <= K {
		cA = bj
		cB = hc
		bQ = K
		cC = bs
		cD = be
		cE = ev
		goto aX
	}
	bO = v - K
	if bO <= 0 {
		eB = bj
		eC = hc
		eD = bO
		eE = be
		goto w
	}
	ew = bO & 7
	if uint32(K-v) <= 4294967288 {
		goto cN
	}
	hh = bO
	hi = be
	hj = 0
cO:
	ey = 2
	ez = t + (hj<<(uint(ey)%32) + K<<(uint(ey)%32) - u<<(uint(ey)%32))
	hk = ew
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = 2
	hl = ez + 4
	eA = hk - 1
	if eA != 0 {
		ez = hl
		hk = eA
		goto cP
	}
	eB = hl
	eC = eA
	eD = hh
	eE = hi
w:
	*(*int32)(unsafe.Add(a, uint32(F+16))) = v
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = eB
	ar = eC
	as = K
	at = v
	I = c
	au = F
	ag = eD
	ah = eE
	V = ev
	W = k
	X = j
	Y = r
	G = ao
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
cN:
	hd = 0
	ex = hd - bO&2147483640
	bt = c + K<<2
	he = hd
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bt))) = do
	*(*int64)(unsafe.Add(a, uint32(bt+24))) = do
	*(*int64)(unsafe.Add(a, uint32(bt+16))) = do
	hf = 8
	*(*int64)(unsafe.Add(a, uint32(bt+hf))) = do
	hg = bt + 32
	bP = he - hf
	if bP != ex {
		bt = hg
		he = bP
		goto cQ
	}
	if ew == 0 {
		eB = hg
		eC = ew
		eD = ex
		eE = bP
		goto w
	}
	hh = ex
	hi = bP
	hj = 0 - bP
	goto cO
aW:
	hm = base.B2i32(bu != v)
	if bu != v {
		eG = cw
		eH = cx
		cF = bu
		eI = hm
		eJ = cy
		eK = cz
		eL = eF
		goto aZ
	}
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cw
	ar = cx
	as = bu
	at = v
	I = c
	au = hm
	ag = cy
	ah = cz
	V = 0
	W = k
	X = j
	Y = r
	G = ao
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
aY:
	if bQ <= v {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = cA
		ar = cB
		as = bQ
		at = v
		I = c
		au = F
		ag = cC
		ah = cD
		V = cE
		W = k
		X = j
		Y = r
		G = ao
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F+16))) = v
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cA
	ar = cB
	as = bQ
	at = v
	I = c
	au = F
	ag = cC
	ah = cD
	V = cE
	W = k
	X = j
	Y = r
	G = ao
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
a0:
	m.StepsLeft = b - 1
	Fn8828(m, l, o, 0, cF, v, v)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = eG
		aJ = eH
		aK = cF
		aL = v
		aM = c
		aN = eI
		aO = eJ
		aP = eK
		aQ = eL
		aR = k
		aS = j
		aT = r
		aU = ao
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 6
		goto b
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cM = hn
	goto a5
a6:
	m.StepsLeft = b - 1
	l7 = Fn8832(m, cK, cJ, cI, cG, cH, cM)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		aC = eM
		aD = eN
		aE = eO
		aF = eP
		aG = eQ
		aH = eR
		aI = cM
		aJ = cG
		aK = eS
		aL = eT
		aM = cH
		aN = cI
		aO = eU
		aP = eV
		aQ = eW
		aR = eX
		aS = eY
		aT = eZ
		aU = e0
		aV = e1
		aW = cJ
		aX = cK
		aY = e3
		aZ = e4
		a0 = cL
		a1 = e5
		a2 = e6
		a3 = e7
		a6 = fm
		a7 = fn
		a4 = 7
		goto b
	}
	ho = l7
	goto a7
a8:
	e8 = 4
	*(*int32)(unsafe.Add(a, uint32(aa+e8))) = I
	cN = *(*int32)(unsafe.Add(a, uint32(L+e8)))
	hp = 8
	cO = *(*int32)(unsafe.Add(a, uint32(cN+hp)))
	hq = 2
	bv = I + cO<<(uint(hq)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(N+hp)))
	hr = 28
	cP = bk - hr
	ma = *(*int32)(unsafe.Add(a, uint32(cN+e8)))
	if uint32(cP) <= uint32(bv+ma<<(uint(hq)%32)+hr) {
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		cQ = cO
		cR = bv
		cS = cP
		cT = bk
		cU = I
		cV = cN
		cW = ag
		cX = ah
		cY = V
		bX = W
		bY = X
		bZ = Y
		cZ = G
		b0 = Z
		c0 = L
		c1 = ai
		c2 = N
		c3 = aa
		c4 = O
		c5 = ab
		c6 = ac
		c7 = ad
		c8 = ae
		dq = aj
		dr = ak
		goto i
	}
	mb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	mc = *(*int32)(unsafe.Add(a, uint32(cN)))
	md = *(*int32)(unsafe.Add(a, uint32(O)))
	e9 = cO - G
	if e9 <= 0 {
		goto x
	}
	hs = e9 & 7
	if uint32(G-cO) <= 4294967288 {
		goto cR
	}
	hw = 0
cS:
	hx = 2
	fb = ac + (G<<2 + hw<<(uint(hx)%32) - ad<<(uint(hx)%32))
	hy = hs
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = 2
	hz = hy - 1
	if hz != 0 {
		fb = fb + 4
		hy = hz
		goto cT
	}
x:
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	hA = bv + 8
	if ab != 0 {
		goto cU
	}
	hB = 572653569
cV:
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = mb | 1
	hC = 8
	*(*int64)(unsafe.Add(a, uint32(bk-hC))) = 0
	hD = 12
	*(*int32)(unsafe.Add(a, uint32(bk-hD))) = hA
	*(*int32)(unsafe.Add(a, uint32(bk-20))) = L
	*(*int32)(unsafe.Add(a, uint32(bk-24))) = bv + hD
	*(*int32)(unsafe.Add(a, uint32(cP))) = mc + V<<2
	*(*int32)(unsafe.Add(a, uint32(bk-16))) = md
	*(*int32)(unsafe.Add(a, uint32(N+hC))) = cP
	c9 = P
	da = Q
	db = R
	dc = S
	dd = T
	de = U
	df = W
	fd = X
	dg = Y
	dh = Z
	goto n
cR:
	ht = 0
	hu = ht
	bw = I + G<<2
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bw))) = dp
	*(*int64)(unsafe.Add(a, uint32(bw+24))) = dp
	*(*int64)(unsafe.Add(a, uint32(bw+16))) = dp
	hv = 8
	*(*int64)(unsafe.Add(a, uint32(bw+hv))) = dp
	fa = hu - hv
	if fa != ht-e9&2147483640 {
		hu = fa
		bw = bw + 32
		goto cW
	}
	if hs == 0 {
		goto x
	}
	hw = 0 - fa
	goto cS
cU:
	hB = 572653825
	goto cV
a9:
	hE = 0
	mf = m.G1
	if mf == 2 {
		goto cX
	}
	hF = hE
cY:
	mm = m.G1
	if mm == 2 {
		goto cZ
	}
	hG = hE
c0:
	mt = m.G1
	if mt == 0 {
		goto c1
	}
	fc = hF
c2:
	mv = m.G1
	hJ = 0
	if base.B2i32(mv == hJ)|base.B2i32(hG == hJ) != 0 {
		goto c3
	}
c4:
	mx = m.G1
	if mx == 0 {
		goto c5
	}
c6:
	mI = m.G1
	if mI == 1 {
		aC = bR
		aD = bS
		aE = bT
		aF = bU
		aG = bV
		aH = bW
		aI = cQ
		aJ = cR
		aK = cS
		aL = cT
		aM = cU
		aN = cV
		aO = cW
		aP = cX
		aQ = cY
		aR = bX
		aS = bY
		aT = bZ
		aU = cZ
		aV = b0
		aW = c0
		aX = c2
		aY = c3
		aZ = c4
		a0 = c5
		a1 = c6
		a2 = c7
		a3 = c8
		a6 = dq
		a7 = dr
		a4 = 8
		goto b
	}
	goto ba
cX:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	hF = ml
	goto cY
c7:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = 0
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	hL = 4
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + hL
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = fc
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + hL
	goto c6
cZ:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	hG = ms
	goto c0
c1:
	mu = m.G0
	hH = mu - 16
	m.G0 = hH
	hI = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = hI
	fc = hI
	goto c2
c3:
	hK = 1
	m.StepsLeft = b - 1
	Fn8488(m, fc, hK)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == hK {
		goto c7
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b
	return 10
J:
	switch b2 - 1 {
	case 0:
		goto c8
	default:
	case 2:
		bx = 4623
		goto d
	}
	if bl&255 != 14 {
		goto c9
	}
da:
	bx = 4626
d:
	fi = dl & 1
	fj = bx
	goto K
c8:
	bx = 4624
	goto d
c9:
	fh = 4625
	if bl == 0 {
		bx = fh
		goto d
	}
	if b2 != 0 {
		bx = fh
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if mW&31 != 20 {
		bx = fh
		goto d
	}
	goto da
L:
	m.StepsLeft = b - 1
	mY = m.T0[fj].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b1, di, dj, dk, fi, bl)
	a = m.M
	b = m.StepsLeft
	hW = 1
	mZ = m.G1
	if mZ == hW {
		hY = b1
		hZ = di
		h0 = dj
		h1 = dk
		h2 = fi
		h3 = bl
		h4 = fe
		h5 = fj
		h6 = b2
		h7 = hW
		goto k
	}
	hX = mY
	goto M
N:
	m.StepsLeft = b
	return hX
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, fH, fI, fJ, fK, fL, f, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, c, at, bD, au, aH, av, du, cP, cQ, dv, af, a7, a8, a9, ag int32
	var ah, dw, ai, aj, ak, al, am, an, ao, ap, aq, gc, gd, ge, gf, gg int32
	var gh, gi, i, gj, gk, dx, gl, bE, X, aI, gm, dy, dz, bF, bG, aw int32
	var gn, dA, gp, dB, gq, bH, bI, bJ, bK, bL, gr, dC, gs, gt, cR, gu int32
	var dD, dE, gv, dF, dG, dH, cS, cT, dI, dJ, bM, bN, gw, dK, dL, bO int32
	var bP, dM, cU, dN, dO, dP, bQ, aJ, ba, bR, bS, bb, gx, dQ, cV, gy int32
	var gz, cW, gA, bT, dR, gB, cX, gC, cY, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, cZ, aK, aL, c0, aM, aN, aO, aP, aQ, p, gD, bU, gE, d1 int32
	var d2, bV, bW, aR, gF, d3, gG, gH, gI, gJ, d4, aS, gK, d5, c1, gL int32
	var gM, gN, d, j, e, k, q, g, l, n, o, r, R, S, T, U int32
	var V, d6, aA, aB, aa, ac, Y, Z, gO, gP, ax, gQ, d7, gR, d8, aT int32
	var aU, bc, gS, gT, gU, gV, gW, d9, ea, eb, gX, ec, gY, ed, aV, aW int32
	var bd, gZ, g0, g1, g2, g3, ee, ef, eg, g4, eh, g5, ei, aX, aY, be int32
	var g6, g7, g8, g9, ha, ej, ek, el, hb, em, hc, en, bX, bY, c2, hd int32
	var eo, he, bZ, b0, b1, hf, hg, hh, ep, eq, c3, hi, er, hj, b2, b3 int32
	var hk, hl, hm, aZ, a0, a1, hn, ho, hp, ab, hq, hr, es, hs, ar, c4 int32
	var ay, ht, hu, hv, b4, hw, hx, hy, hz, hA, hB, b5, hC, hD, hE, hF int32
	var b6, c5, c6, c7, hG, hH, hI, hJ, hK, hL, hM, hN, et, eu, hO, hP int32
	var ev, hQ, hR, hS, hT, hU, hV, hW, b7, hX, hY, hZ, ew, h0, c8, h1 int32
	var bf, h2, b8, h3, h4, b9, ca, h5, ex, h6, h7, h8, ey, c9, ez, h9 int32
	var ia, eA, eB, cb, eC, ib, ic, cc, a2, aC, aD, ad, ae, id, eD, ie int32
	var ig, eE, da, ih, ii, ij, ik, il, im, cd, in, io, ip, iq, ce, db int32
	var dc, dd, ir, is, it, iu, iv, iw, ix, iy, eF, eG, iz, iA, eH, iB int32
	var iC, iD, iE, iF, iG, iH, cf, iI, iJ, iK, eI, iL, de, iM, cg, iN int32
	var ch, iO, ci, iP, iQ, iR, iS, iT, a3, iU, iV, iW, iX, iY, iZ, df int32
	var eJ, cj, dg, dh, di, i0, i1, i2, i3, i4, i5, i6, eK, i7, eL, aE int32
	var eM, i8, i9, dj, eN, eO, ck, ja, eP, jb, jc, eQ, aF, jd, je, jf int32
	var jg, jh, ji, jj, jk, a4, jl, jm, jn, eR, jo, as, jp, cl, jq, eS int32
	var bg, cm, jr, dk, eT, dl, js, eU, jt, ju, jv, jw, jx, jy, jz, eV int32
	var jA, jB, jC, jD, jE, jF, jG, eW, jH, jI, a5, dm, jJ, eX, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, eY, jS, jT, jU, jV, jW, jX, jY, dn, jZ int32
	var do, j0, eZ, e0, e1, e2, dp, j1, dq, e3, cn, az, aG, j2, e4, co int32
	var j3, j4, e5, bh, j5, e6, e7, cp, j6, j7, j8, cq, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, j9, cr, ka, kb, kc, dr, kd, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ke int32
	var e8, kf, kg, kh, ki, kj, kk, kl, e9, km, kn, ko, kp, kq, kr, ks int32
	var fa, kt, ku, ds, kv, fb, fc, kw, kx, ky, kz, kA, kB, kC, kD, fd int32
	var kE, kF, kG, kH, kI, kJ, kK, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, kL, fB int32
	var kM, kN, kO, kP, kQ, kR, kS, fC, kT, kU, kV, kW, kX, kY, kZ, fD int32
	var k0, k1, a6, dt, k2, fE, k3, k4, k5, k6, k7, k8, k9, la, fF, lb int32
	var lc, ld, le, lf, lg, lh, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, li, lj int32
	var lk, ll, lm, ln, h, lo, lp, lq int32
	var lr, fG, ls, lt, lu, lv, lw int64
	_, _, _ = jK, kw, k3
	W = 0
	fH = m.G1
	if fH == 2 {
		goto k
	}
	c = l0
	at = l1
	bD = l2
	au = l3
	aH = l4
	av = 1
	du = W
	cP = W
	cQ = W
	dv = W
	af = W
	a7 = W
	a8 = W
	a9 = W
	ag = W
	ah = W
	dw = W
	ai = W
	aj = W
	ak = W
	al = W
	am = W
	an = W
	ao = W
	ap = W
	aq = W
l:
	gc = m.G1
	if gc == 2 {
		goto m
	}
	i = W
n:
	gj = m.G1
	if gj == 0 {
		goto o
	}
	bE = du
	X = dv
	aI = dw
p:
	gm = m.G1
	if gm == 0 {
		goto q
	}
	bF = bE
	bG = cP
	aw = cQ
r:
	gn = m.G1
	if gn == 0 {
		goto s
	}
	bH = bF
	bI = bG
	bJ = a7
	bK = a8
	bL = a9
t:
	gr = m.G1
	dC = 0
	if base.B2i32(gr == dC)|base.B2i32(i == dC) != 0 {
		goto u
	}
	cR = bI
v:
	gu = m.G1
	if gu == 0 {
		goto w
	}
	dF = bH
	dG = aw
	dH = bJ
x:
	cS = dF
	cT = cR
	dI = dG
	dJ = dH
	bM = bK
	bN = bL
y:
	gw = m.G1
	if gw == 0 {
		goto z
	}
	bQ = au
	aJ = aH
	ba = cS
	bR = cT
	bS = dI
	bb = dJ
A:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	cW = aI
C:
	gA = m.G1
	if gA == 0 {
		goto D
	}
	dV = at
	dW = bQ
	dX = aJ
	dY = av
	dZ = ba
E:
	d0 = dV
	cZ = dW
	aK = dX
	aL = dY
	c0 = dZ
	aM = bR
	aN = bS
	aO = bb
	aP = bM
	aQ = bN
	p = cW
F:
	gD = m.G1
	if gD == 0 {
		goto G
	}
	bU = d0
H:
	gE = m.G1
	if gE == 0 {
		goto I
	}
	bV = bU
	bW = cZ
	aR = c0
J:
	gF = m.G1
	if bV != 0 {
		goto K
	}
	d3 = 1
L:
	if d3 != 0 {
		goto M
	}
	aS = bW
N:
	gK = m.G1
	if gK == 0 {
		goto O
	}
	c1 = bV
P:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
R:
	gN = m.G1
	if gN == 0 {
		goto S
	}
	d = c1
	j = aK
	e = aM
	k = aN
	q = aO
	g = aP
	l = aQ
	n = ag
	o = ah
	r = ai
	R = aj
	S = ak
	T = al
	U = am
	V = ao
T:
	d6 = aS
	aA = aL
	aB = aR
	aa = af
	ac = an
	Y = ap
	Z = aq
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto V
	}
	ax = d6
W:
	gQ = m.G1
	if gQ == 0 {
		goto X
	}
	aT = ax
	aU = aA
	bc = aB
Y:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
aa:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	gW = m.G1
	if gW == 0 {
		aZ = aT
		a0 = aU
		a1 = bc
		goto b
	}
	d9 = aT
	ea = aU
	eb = bc
ad:
	gX = m.G1
	if gX == 0 {
		goto ae
	}
	aV = d9
	aW = ea
	bd = eb
af:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
ah:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 7) != 0 {
		goto ai
	}
aj:
	g3 = m.G1
	if g3 == 0 {
		aZ = aV
		a0 = aW
		a1 = bd
		goto b
	}
	ee = aV
	ef = aW
	eg = bd
ak:
	g4 = m.G1
	if g4 == 0 {
		goto al
	}
	aX = ee
	aY = ef
	be = eg
am:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
ao:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
aq:
	ha = m.G1
	if ha == 0 {
		aZ = aX
		a0 = aY
		a1 = be
		goto b
	}
	ej = aX
	ek = aY
	el = be
ar:
	hb = m.G1
	if hb == 0 {
		goto as
	}
	bX = ej
	bY = ek
	c2 = el
at:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(i == 10) != 0 {
		goto au
	}
av:
	bZ = bX
	b0 = bY
	b1 = c2
aw:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(i == 11) != 0 {
		goto ax
	}
ay:
	hh = m.G1
	if hh == 0 {
		aZ = bZ
		a0 = b0
		a1 = b1
		goto b
	}
	ep = bZ
	eq = b0
	c3 = b1
az:
	hi = m.G1
	if hi == 0 {
		goto aA
	}
	b2 = ep
	b3 = eq
aB:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(i == 12) != 0 {
		goto aC
	}
aD:
	hm = m.G1
	if hm == 0 {
		goto aE
	}
aF:
	aZ = b2
	a0 = b3
	a1 = c3
b:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(i == 13) != 0 {
		goto aG
	}
	ab = ac
aH:
	hq = m.G1
	if hq == 0 {
		goto aI
	}
	ar = aZ
	c4 = a0
	ay = a1
aJ:
	ht = m.G1
	if ht == 0 {
		goto aK
	}
	b4 = c4
aL:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 14) != 0 {
		goto aM
	}
	c8 = b4
aN:
	h1 = m.G1
	if h1 == 0 {
		goto aO
	}
aP:
	bf = c8
aQ:
	h2 = m.G1
	if h2 != 0 {
		goto aR
	}
	b8 = base.B2i32(bf == 0)
aS:
	h3 = m.G1
	if h3 == 0 {
		goto aT
	}
	b9 = ar
	ca = b8
aU:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(i == 15) != 0 {
		goto aV
	}
aW:
	h7 = m.G1
	if h7 == 0 {
		goto aX
	}
	ey = b9
aY:
	c9 = ey
	ez = ca
aZ:
	h9 = m.G1
	if h9 == 0 {
		goto a0
	}
	cc = c9
	a2 = bf
	aC = ay
	aD = ez
	ad = Y
	ae = Z
a1:
	id = m.G1
	if id == 0 {
		goto a2
	}
	da = cc
a3:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(i == 16) != 0 {
		goto a4
	}
	de = da
a5:
	iM = m.G1
	if iM == 0 {
		goto a6
	}
a7:
	cg = de
a8:
	iN = m.G1
	if iN == 0 {
		goto a9
	}
	ch = a2
ba:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(i == 17) != 0 {
		goto bb
	}
	as = cg
bc:
	jp = m.G1
	if jp != 0 {
		goto bd
	}
	cl = base.B2i32(ab == 0)
be:
	jq = m.G1
	if jq == 0 {
		goto bf
	}
	bg = cl
	cm = aC
bg:
	jr = m.G1
	if jr == 0 {
		goto bh
	}
	dl = bg
bi:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 18) != 0 {
		goto bj
	}
bk:
	jY = m.G1
	if jY == 0 {
		goto bl
	}
	dn = dl
d:
	jZ = m.G1
	if jZ == 0 {
		goto bm
	}
	e0 = dn
	e1 = cm
bn:
	e2 = e0
	dp = e1
bo:
	j1 = m.G1
	if j1 == 0 {
		goto bp
	}
	cn = e2
	az = dp
	aG = aD
bq:
	j2 = m.G1
	if j2 == 0 {
		goto br
	}
	co = cn
bs:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(i == 19) != 0 {
		goto bt
	}
bu:
	e5 = as
	bh = co
bv:
	j5 = m.G1
	if j5 == 0 {
		goto bw
	}
	cp = e5
bx:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(i == 20) != 0 {
		goto by
	}
bz:
	j8 = m.G1
	if j8 == 0 {
		d6 = cp
		aA = bh
		aB = az
		aa = aG
		ac = ab
		Y = ad
		Z = ae
		goto U
	}
	cq = d
	bi = cp
	bj = j
	bk = bh
	bl = az
	bm = e
	bn = k
	bo = aG
	bp = q
	bq = g
	br = l
	bs = n
	bt = o
	bu = r
	bv = R
	bw = S
	bx = T
	by = U
	bz = ab
	bA = V
	bB = ad
	bC = ae
c:
	j9 = m.G1
	if j9 != 0 {
		goto bA
	}
	cr = X + 16
bB:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(i == 21) != 0 {
		goto bC
	}
	dr = bi
bD:
	kd = m.G1
	if kd == 0 {
		goto bE
	}
	cs = cr
	ct = dr
	cu = bj
	cv = bk
	cw = bl
	cx = bm
	cy = bn
	cz = bo
	cA = bp
	cB = bq
	cC = br
	cD = bs
	cE = bt
	cF = p
	cG = bu
	cH = bv
	cI = bw
	cJ = bx
	cK = by
	cL = bz
	cM = bA
	cN = bB
	cO = bC
e:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(i == 22) != 0 {
		goto bF
	}
bG:
	kK = m.G1
	if kK == 0 {
		goto bH
	}
	fe = cs
	ff = ct
	fg = cu
	fh = cv
	fi = cw
	fj = cx
	fk = cy
	fl = cz
	fm = cA
	fn = cB
	fo = cC
	fp = cD
	fq = cE
	fr = cF
	fs = cG
	ft = cH
	fu = cI
	fv = cJ
	fw = cK
	fx = cL
	fy = cM
	fz = cN
	fA = cO
bI:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(i == 23) != 0 {
		goto bJ
	}
bK:
	lh = m.G1
	if lh == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 104
	fL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(f)))
	fN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+80))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+100))
	gb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = fM
	at = gb
	bD = fN
	au = fO
	aH = fQ
	av = fP
	du = fR
	cP = fS
	cQ = fT
	dv = fU
	af = fV
	a7 = fW
	a8 = fX
	a9 = fY
	ag = fZ
	ah = f0
	dw = f2
	ai = f1
	aj = f3
	ak = f4
	al = f5
	am = f6
	an = f8
	ao = f7
	ap = f9
	aq = ga
	goto l
a:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = Q
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = P
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 104
	m.StepsLeft = b
	return 0
m:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	i = gi
	goto n
o:
	gk = m.G0
	dx = gk - 32
	m.G0 = dx
	gl = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bE = base.B2i32(gl == 19)
	X = dx
	aI = 0
	goto p
q:
	if bE != 0 {
		d0 = at
		cZ = au
		aK = aH
		aL = av
		c0 = bE
		aM = cP
		aN = cQ
		aO = a7
		aP = a8
		aQ = a9
		p = aI
		goto F
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+320)))
	dz = *(*int32)(unsafe.Add(a, uint32(c+324)))
	bF = dy
	bG = base.B2i32(dy == dz-1)
	aw = dz
	goto r
s:
	if bG == 0 {
		goto bM
	}
	if 268435456 <= uint32(aw) {
		cs = at
		ct = au
		cu = aH
		cv = av
		cw = bF
		cx = bG
		cy = aw
		cz = af
		cA = a7
		cB = a8
		cC = a9
		cD = ag
		cE = ah
		cF = aI
		cG = ai
		cH = aj
		cI = ak
		cJ = al
		cK = am
		cL = an
		cM = ao
		cN = ap
		cO = aq
		goto e
	}
	dB = c + 316
	gq = *(*int32)(unsafe.Add(a, uint32(dB)))
	bH = dB
	bI = c + 16
	bJ = gq
	bK = aw << 4
	bL = aw << 3
	goto t
bM:
	dA = c + 316
	gp = *(*int32)(unsafe.Add(a, uint32(dA)))
	cS = bF
	cT = gp
	dI = dA
	dJ = a7
	bM = a8
	bN = a9
	goto y
u:
	m.StepsLeft = b - 1
	gs = Fn9266(m, bI, bJ, bK, bL)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		s = at
		t = au
		u = aH
		v = av
		w = bH
		x = bI
		y = aw
		z = af
		A = bJ
		B = bK
		C = bL
		D = ag
		E = ah
		F = aI
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = 0
		goto a
	}
	cR = gs
	goto v
w:
	dD = c + 324
	dE = aw << 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	*(*int32)(unsafe.Add(a, uint32(bH))) = cR
	gv = *(*int32)(unsafe.Add(a, uint32(c+320)))
	dF = gv
	dG = dE
	dH = dD
	goto x
z:
	dK = c + 320
	dL = cS + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bO = c + 328
	lr = *(*int64)(unsafe.Add(a, uint32(bO)))
	bP = cT + dL<<3
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(bP)+6)) = uint16(dM)
	*(*uint8)(unsafe.Add(a, uint32(bP)+5)) = uint8(dM)
	if au != 0 {
		goto bN
	}
	cU = 4
bO:
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU
	fG = int64(1) << (uint(base.I64_extend_i32_u(cU)) % 64)
	dN = base.B2i32(lr&fG == 0)
	*(*uint8)(unsafe.Add(a, uint32(bP)+4)) = uint8(dN)
	ls = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = ls | fG
	if au != 0 {
		goto bP
	}
	dO = 48
bQ:
	if au != 0 {
		goto bR
	}
	dP = 18
bS:
	bQ = dP
	aJ = (aH + 1) & 65535
	ba = dO
	bR = dN
	bS = bO
	bb = dK
	goto A
bN:
	cU = 20
	goto bO
bP:
	dO = 14
	goto bQ
bR:
	dP = 17
	goto bS
B:
	dQ = 0
	cV = 1
	m.StepsLeft = b - 1
	gy = Fn9390(m, c, ba, dQ, at, dQ, av, cV, bQ, aJ)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cV {
		s = at
		t = bQ
		u = aJ
		v = av
		w = ba
		x = bR
		y = bS
		z = af
		A = bb
		B = bM
		C = bN
		D = ag
		E = ah
		F = aI
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = cV
		goto a
	}
	cW = gy
	goto C
D:
	bT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bT == 0 {
		fe = at
		ff = bT
		fg = aJ
		fh = av
		fi = ba
		fj = bR
		fk = bS
		fl = af
		fm = bb
		fn = bM
		fo = bN
		fp = ag
		fq = ah
		fr = cW
		fs = ai
		ft = aj
		fu = ak
		fv = al
		fw = am
		fx = an
		fy = ao
		fz = ap
		fA = aq
		goto bI
	}
	dR = bT << 3
	gB = *(*int32)(unsafe.Add(a, uint32(c+316)))
	cX = dR + gB
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cX+4))))
	if gC == 1 {
		goto bT
	}
	dS = aJ
bU:
	dT = c + 320
	dU = bT - 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	dV = dT
	dW = dU
	dX = dS
	dY = dR
	dZ = cX
	goto E
bT:
	cY = c + 328
	lt = *(*int64)(unsafe.Add(a, uint32(cY)))
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	*(*int64)(unsafe.Add(a, uint32(cY))) = lt & base.I64_rotl(int64(-2), lu)
	dS = cY
	goto bU
G:
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 0
	bU = base.B2i32(bD == 0)
	goto H
I:
	if bU != 0 {
		cq = bU
		bi = cZ
		bj = aK
		bk = aL
		bl = c0
		bm = aM
		bn = aN
		bo = af
		bp = aO
		bq = aP
		br = aQ
		bs = ag
		bt = ah
		bu = ai
		bv = aj
		bw = ak
		bx = al
		by = am
		bz = an
		bA = ao
		bB = ap
		bC = aq
		goto c
	}
	d1 = c + 196
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bV = base.B2i32(d2 != 15)
	bW = d2
	aR = d1
	goto J
K:
	d3 = gF
	goto L
M:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(i == 2) != 0 {
		goto bV
	}
bW:
	gI = m.G1
	if gI != 0 {
		goto bX
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	d4 = gJ
bY:
	aS = d4
	goto N
bV:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		s = bV
		t = bW
		u = aK
		v = aL
		w = aR
		x = aM
		y = aN
		z = af
		A = aO
		B = aP
		C = aQ
		D = ag
		E = ah
		F = p
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = 2
		goto a
	}
	goto bW
bX:
	d4 = bW
	goto bY
O:
	d5 = base.B2i32(aS != 19)
	if aS != 19 {
		cq = d5
		bi = aS
		bj = aK
		bk = aL
		bl = aR
		bm = aM
		bn = aN
		bo = af
		bp = aO
		bq = aP
		br = aQ
		bs = ag
		bt = ah
		bu = ai
		bv = aj
		bw = ak
		bx = al
		by = am
		bz = an
		bA = ao
		bB = ap
		bC = aq
		goto c
	}
	c1 = d5
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		s = c1
		t = aS
		u = aK
		v = aL
		w = aR
		x = aM
		y = aN
		z = af
		A = aO
		B = aP
		C = aQ
		D = ag
		E = ah
		F = p
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = 3
		goto a
	}
	goto R
S:
	d = c + 4
	j = c + 32
	e = c + 172
	k = c + 36
	q = c + 188
	g = c + 276
	l = c + 200
	n = c + 204
	o = c + 40
	r = c + 192
	R = c + 364
	S = c + 184
	T = c + 196
	U = c + 28
	V = c + 156
	goto T
V:
	gP = *(*int32)(unsafe.Add(a, uint32(T)))
	ax = gP - 41
	goto W
X:
	switch ax {
	case 0:
		ej = ax
		ek = aA
		el = aB
		goto ar
	default:
		ep = ax
		eq = aA
		c3 = aB
		goto az
	case 4:
	case 22:
		ee = ax
		ef = aA
		eg = aB
		goto ak
	case 28:
		bZ = ax
		b0 = aA
		b1 = aB
		goto aw
	case 30:
		d9 = ax
		ea = aA
		eb = aB
		goto ad
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	gR = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = d8 - d7
	aU = d7 - gR
	bc = d8
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9114(m, d, g, aU, aT, 11)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		s = d
		t = aT
		u = j
		v = aU
		w = bc
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 4
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		s = d
		t = aT
		u = j
		v = aU
		w = bc
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 5
		goto a
	}
	goto ac
ae:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	gY = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = ed - ec
	aW = ec - gY
	bd = ed
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9114(m, d, g, aW, aV, 13)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		s = d
		t = aV
		u = j
		v = aW
		w = bd
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		s = d
		t = aV
		u = j
		v = aW
		w = bd
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 7
		goto a
	}
	goto aj
al:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = ei - eh
	aY = eh - g5
	be = ei
	goto am
an:
	m.StepsLeft = b - 1
	Fn9114(m, d, g, aY, aX, 12)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		s = d
		t = aX
		u = j
		v = aY
		w = be
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 8
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		s = d
		t = aX
		u = j
		v = aY
		w = be
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 9
		goto a
	}
	goto aq
as:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = en - em
	bY = em - hc
	c2 = en
	goto at
au:
	eo = 10
	m.StepsLeft = b - 1
	Fn9114(m, d, g, bY, bX, eo)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		s = d
		t = bX
		u = j
		v = bY
		w = c2
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = eo
		goto a
	}
	goto av
ax:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		s = d
		t = bZ
		u = j
		v = b0
		w = b1
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 11
		goto a
	}
	goto ay
aA:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = er
	b3 = er - hj
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9114(m, d, g, b3, 0, 35)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		s = d
		t = b2
		u = j
		v = b3
		w = c3
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 12
		goto a
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	goto aF
aG:
	m.StepsLeft = b - 1
	ho = Fn9409(m, c, S)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		s = d
		t = aZ
		u = j
		v = a0
		w = a1
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 13
		goto a
	}
	ab = ho
	goto aH
aI:
	hr = *(*int32)(unsafe.Add(a, uint32(r)))
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = es
	c4 = base.B2i32(es != hs)
	ay = hr
	goto aJ
aK:
	if c4 != 0 {
		goto bZ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay == hu {
		hv = *(*int32)(unsafe.Add(a, uint32(o)))
		bf = hv
		goto aQ
	}
bZ:
	b4 = ay - ar
	goto aL
aM:
	hx = m.G1
	if hx == 2 {
		goto b0
	}
	b6 = d
	c5 = R
	c6 = ar
	c7 = b4
b1:
	hG = m.G1
	hH = m.G1
	if hH == 2 {
		goto b2
	}
	et = 0
b3:
	if base.B2i32(hG == 0)|base.B2i32(et == 0) != 0 {
		goto b4
	}
	ev = b6
b5:
	hQ = m.G1
	if hQ == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h0 = m.G1
	if h0 == 1 {
		s = d
		t = ar
		u = j
		v = b4
		w = ay
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = Y
		P = Z
		Q = 14
		goto a
	}
	c8 = ew
	goto aN
b0:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	hD = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = hC
	c5 = hD
	c6 = hE
	c7 = hF
	goto b1
b7:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = eu
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = c7
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	ew = 0
	goto f
b2:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	et = hN
	goto b3
b4:
	eu = 0
	m.StepsLeft = b - 1
	hO = Fn9108(m, b6, c5, c6, c7, eu)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto b7
	}
	ev = hO
	goto b5
b6:
	ew = ev
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	goto aP
aR:
	b8 = aa
	goto aS
aT:
	if b8 != 0 {
		c9 = ar
		ez = b8
		goto aZ
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = ay - ar
	ca = ar - h4
	goto aU
aV:
	ex = 1
	m.StepsLeft = b - 1
	Fn9251(m, c, bf, ca, b9, ex)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == ex {
		s = d
		t = b9
		u = j
		v = bf
		w = ay
		x = e
		y = k
		z = ca
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = Y
		P = Z
		Q = 15
		goto a
	}
	goto aW
aX:
	h8 = *(*int32)(unsafe.Add(a, uint32(j)))
	ey = h8
	goto aY
a0:
	ia = *(*int32)(unsafe.Add(a, uint32(U)))
	eA = ia + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	eC = eB - cb
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = eC
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = cb - ib
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = base.B2i32(c9 != cb)
	a2 = eB
	aC = cb
	aD = eA
	ad = eC
	ae = ic
	goto a1
a2:
	if cc != 0 {
		eE = cc
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)))
	ie = base.B2i32(a2 != eD)
	if a2 != eD {
		eE = ie
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	cg = ig
	goto a8
g:
	da = eE
	goto a3
a4:
	ii = m.G1
	if ii == 2 {
		goto b8
	}
	ce = d
	db = R
	dc = aC
	dd = ad
b9:
	ir = m.G1
	is = m.G1
	if is == 2 {
		goto ca
	}
	eF = 0
cb:
	if base.B2i32(ir == 0)|base.B2i32(eF == 0) != 0 {
		goto cc
	}
	eH = ce
cd:
	iB = m.G1
	if iB == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iL = m.G1
	if iL == 1 {
		s = d
		t = da
		u = j
		v = a2
		w = aC
		x = e
		y = k
		z = aD
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 16
		goto a
	}
	de = eI
	goto a5
b8:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 16
	im = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(cd)))
	io = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = in
	db = io
	dc = ip
	dd = iq
	goto b9
cf:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = eG
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dd
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 16
	eI = 0
	goto h
ca:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	eF = iy
	goto cb
cc:
	eG = 0
	m.StepsLeft = b - 1
	iz = Fn9108(m, ce, db, dc, dd, eG)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cf
	}
	eH = iz
	goto cd
ce:
	eI = eH
	goto h
a6:
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	goto a7
a9:
	lv = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = lv
	ch = X + 8
	goto ba
bb:
	ci = 0
	iP = m.G1
	if iP == 2 {
		goto cg
	}
	df = cg
	eJ = ci
	cj = ae
	dg = aD
	dh = ch
	di = ci
ch:
	i0 = m.G1
	if i0 == 2 {
		goto ci
	}
	eK = ci
cj:
	i7 = m.G1
	if i7 == 0 {
		goto ck
	}
	aE = eJ
	eM = ci
cl:
	i8 = m.G1
	if i8 == 0 {
		goto cm
	}
cn:
	ja = m.G1
	eP = 0
	if base.B2i32(ja == eP)|base.B2i32(eK == eP) != 0 {
		goto co
	}
	eQ = aE
cp:
	aF = eQ
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jo = m.G1
	if jo == 1 {
		s = d
		t = cg
		u = j
		v = ch
		w = aC
		x = e
		y = k
		z = aD
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 17
		goto a
	}
	as = eR
	goto bc
cg:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 24
	iT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(a3)))
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	df = iZ
	eJ = iX
	cj = iU
	dg = iY
	dh = iW
	di = iV
	goto ch
cs:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cj
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = aE
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 24
	eR = 0
	goto i
ci:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	eK = i6
	goto cj
ck:
	eL = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = eL
	eM = base.B2i32(eL == 0)
	goto cl
cm:
	if eM != 0 {
		goto j
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	eN = i9 - dj
	eO = aE + dj
	ck = (-12 - eO) & 3
	if uint32(eN) < uint32(ck) {
		goto j
	}
	if !(uint32(eN-ck) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aE+8))) = ck + dj + 20
		aF = ck + (eO + 12)
		goto cq
	}
j:
	goto cn
co:
	m.StepsLeft = b - 1
	jb = Fn9069(m, cj, 20, 4)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cs
	}
	eQ = jb
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dg
	*(*uint16)(unsafe.Add(a, uint32(aF)+2)) = uint16(di)
	je = 13
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(je)
	lw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = lw
	eR = aF
	goto i
bd:
	cl = ch
	goto be
bf:
	if cl != 0 {
		e2 = cl
		dp = aC
		goto bo
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bg = eS - 92
	cm = eS
	goto bg
bh:
	switch bg {
	case 0, 21, 22, 35, 36, 39:
		dn = bg
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 37, 38:
		eT = bg
		goto ct
	default:
	}
	dk = cm - 13
	switch dk {
	case 0, 2:
		dn = dk
		goto d
	default:
		eT = dk
	}
ct:
	dl = eT
	goto bi
bj:
	eU = 0
	jt = m.G1
	if jt == 2 {
		goto cu
	}
	eV = eU
cv:
	jA = m.G1
	if jA == 2 {
		goto cw
	}
	eW = eU
cx:
	jH = m.G1
	if jH == 0 {
		goto cy
	}
	dm = eV
cz:
	jJ = m.G1
	eX = 0
	if base.B2i32(jJ == eX)|base.B2i32(eW == eX) != 0 {
		goto cA
	}
cB:
	jM = m.G1
	if jM == 0 {
		goto cC
	}
cD:
	jX = m.G1
	if jX == 1 {
		s = d
		t = as
		u = j
		v = dl
		w = cm
		x = e
		y = k
		z = aD
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 18
		goto a
	}
	goto bk
cu:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	eV = jz
	goto cv
cE:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	eY = 4
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + eY
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = dm
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + eY
	goto cD
cw:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eW = jG
	goto cx
cy:
	jI = m.G0
	a5 = jI - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = 2256
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 16826363
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(a5))) = 16928921
	dm = a5
	goto cz
cA:
	m.StepsLeft = b - 1
	jK = Fn9710(m, 18698112, 17008085, dm)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	do = as + 2
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	eZ = j0 | 4
	*(*uint16)(unsafe.Add(a, uint32(do))) = uint16(eZ)
	e0 = eZ
	e1 = do
	goto bn
bp:
	dq = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if dq == -1 {
		cs = d
		ct = as
		cu = j
		cv = dq
		cw = dp
		cx = e
		cy = k
		cz = aD
		cA = q
		cB = g
		cC = l
		cD = n
		cE = o
		cF = p
		cG = r
		cH = R
		cI = S
		cJ = T
		cK = U
		cL = ab
		cM = V
		cN = ad
		cO = ae
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	cn = dq
	az = e3
	aG = base.B2i32(e3&31 == 0)
	goto bq
br:
	if aG != 0 {
		co = X + 16
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = as
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = az + 4
	e4 = cn + 1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e4
	e5 = e4
	bh = cn
	goto bv
bt:
	m.StepsLeft = b - 1
	Fn9143(m, V, co, as)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		s = d
		t = as
		u = j
		v = co
		w = az
		x = e
		y = k
		z = aG
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 19
		goto a
	}
	goto bu
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	e7 = base.B2i32(e6 != 3)
	if e6 != 3 {
		cq = d
		bi = e7
		bj = j
		bk = bh
		bl = az
		bm = e
		bn = k
		bo = aG
		bp = q
		bq = g
		br = l
		bs = n
		bt = o
		bu = r
		bv = R
		bw = S
		bx = T
		by = U
		bz = ab
		bA = V
		bB = ad
		bC = ae
		goto c
	}
	cp = e7
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9258(m, c)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		s = d
		t = cp
		u = j
		v = bh
		w = az
		x = e
		y = k
		z = aG
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 20
		goto a
	}
	goto bz
bA:
	cr = cq
	goto bB
bC:
	m.StepsLeft = b - 1
	kb = Fn9401(m, c, p, bD, cr)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		s = cr
		t = bi
		u = bj
		v = bk
		w = bl
		x = bm
		y = bn
		z = bo
		A = bp
		B = bq
		C = br
		D = bs
		E = bt
		F = p
		G = bu
		H = bv
		I = bw
		J = bx
		K = by
		L = bz
		N = bA
		O = bB
		P = bC
		Q = 21
		goto a
	}
	dr = kb
	goto bD
bE:
	m.G0 = X + 32
	m.StepsLeft = b
	return dr
bF:
	e8 = 0
	kf = m.G1
	if kf == 2 {
		goto cF
	}
	e9 = e8
cG:
	km = m.G1
	if km == 2 {
		goto cH
	}
	fa = e8
cI:
	kt = m.G1
	if kt == 0 {
		goto cJ
	}
	ds = e9
cK:
	kv = m.G1
	fb = 0
	if base.B2i32(kv == fb)|base.B2i32(fa == fb) != 0 {
		goto cL
	}
cM:
	ky = m.G1
	if ky == 0 {
		goto cN
	}
cO:
	kJ = m.G1
	if kJ == 1 {
		s = cs
		t = ct
		u = cu
		v = cv
		w = cw
		x = cx
		y = cy
		z = cz
		A = cA
		B = cB
		C = cC
		D = cD
		E = cE
		F = cF
		G = cG
		H = cH
		I = cI
		J = cJ
		K = cK
		L = cL
		N = cM
		O = cN
		P = cO
		Q = 22
		goto a
	}
	goto bG
cF:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	e9 = kl
	goto cG
cP:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	fd = 4
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + fd
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = ds
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + fd
	goto cO
cH:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	fa = ks
	goto cI
cJ:
	ku = *(*int32)(unsafe.Add(a, _consts[101]))
	ds = ku
	goto cK
cL:
	fc = 1
	m.StepsLeft = b - 1
	kw = Fn9715(m, 16999327, 33, fc, ds)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == fc {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fB = 0
	kM = m.G1
	if kM == 2 {
		goto cQ
	}
	fC = fB
cR:
	kT = m.G1
	if kT == 2 {
		goto cS
	}
	fD = fB
cT:
	k0 = m.G1
	if k0 == 0 {
		goto cU
	}
	dt = fC
cV:
	k2 = m.G1
	fE = 0
	if base.B2i32(k2 == fE)|base.B2i32(fD == fE) != 0 {
		goto cW
	}
cX:
	k5 = m.G1
	if k5 == 0 {
		goto cY
	}
cZ:
	lg = m.G1
	if lg == 1 {
		s = fe
		t = ff
		u = fg
		v = fh
		w = fi
		x = fj
		y = fk
		z = fl
		A = fm
		B = fn
		C = fo
		D = fp
		E = fq
		F = fr
		G = fs
		H = ft
		I = fu
		J = fv
		K = fw
		L = fx
		N = fy
		O = fz
		P = fA
		Q = 23
		goto a
	}
	goto bK
cQ:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fC = kS
	goto cR
c0:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	fF = 4
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + fF
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = dt
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + fF
	goto cZ
cS:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	fD = kZ
	goto cT
cU:
	k1 = m.G0
	a6 = k1 - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 16832316
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(a6))) = 16948517
	dt = a6
	goto cV
cW:
	m.StepsLeft = b - 1
	k3 = Fn9710(m, 18698112, 17008085, dt)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto c0
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gD, gE, gF, gG, gH, A, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, e, d, bR, aC, J, y, bS, dE, aD, aE, bT, aF int32
	var r, gV, gW, gX, gY, gZ, g0, g1, f, g2, g3, bU, g4, aG, c, g5 int32
	var dF, dG, g6, g7, g8, g9, ha, dH, hb, hc, aH, dI, hd, he, hf, hg int32
	var hh, hi, hj, dJ, hk, hl, bV, hm, dK, hn, ho, dL, hp, hq, hr, hs int32
	var ht, hu, hv, dM, hw, hx, hy, dN, hz, w, hA, dO, bW, aI, hB, dP int32
	var D, dQ, dR, aJ, aK, hC, hD, hE, aL, hF, aM, aN, hG, hH, hI, hJ int32
	var hK, hL, bX, hM, hN, hO, aO, bY, bZ, hP, hQ, hR, hS, hT, hU, hV int32
	var hW, dS, dT, hX, hY, dU, hZ, h0, h1, h2, h3, h4, h5, b0, h6, h7 int32
	var h8, dV, dW, h9, O, ia, ib, ab, dX, ic, id, ie, dY, dZ, ig, ih int32
	var d0, aP, ii, aQ, aR, K, ij, ik, il, im, in, io, b1, ip, iq, ir int32
	var aS, b2, b3, is, it, iu, iv, iw, ix, iy, iz, d1, d2, iA, iB, d3 int32
	var iC, iD, iE, iF, iG, iH, iI, b4, iJ, iK, iL, d4, iM, ac, iN, iO int32
	var ad, d5, iP, iQ, iR, d6, V, iS, iT, aT, aU, iU, d7, iV, iW, iX int32
	var iY, iZ, b5, i0, i1, i2, aV, b6, b7, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, d8, d9, jb, jc, ea, jd, je, jf, jg, jh, ji, jj, b8, jk, jl int32
	var jm, eb, jn, P, jo, jp, ae, ec, jq, jr, js, ed, b9, jt, ju, jv int32
	var ca, jw, cb, ee, ef, cc, cd, W, Q, jx, jy, af, eg, jz, jA, jB int32
	var eh, ei, jC, ej, jD, ce, cf, L, jE, jF, aW, jG, aX, aY, jH, jI int32
	var jJ, jK, jL, jM, cg, jN, jO, jP, aZ, ch, ci, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, ek, el, jY, jZ, em, j0, j1, j2, j3, j4, j5, j6, cj int32
	var j7, j8, j9, en, ka, ag, kb, eo, ck, kc, kd, ke, ep, a0, a1, kf int32
	var kg, a2, kh, eq, ki, kj, kk, kl, km, er, kn, ko, a3, es, kp, kq int32
	var kr, ks, kt, ku, kv, et, kw, kx, cl, ky, eu, kz, kA, ev, kB, kC int32
	var kD, kE, kF, kG, kH, ew, kI, kJ, kK, ex, kL, t, kM, ey, cm, a4 int32
	var kN, ez, s, cn, X, Y, a5, kO, eA, kP, kQ, kR, kS, kT, kU, kV int32
	var co, kW, kX, kY, kZ, k0, k1, k2, eB, k3, eC, cp, eD, k4, eE, k5 int32
	var eF, k6, k7, k8, k9, la, lb, lc, ld, le, eG, lf, lg, lh, li, lj int32
	var eH, lk, a6, ll, cq, lm, ln, lo, lp, lq, cr, lr, ls, lt, ah, eI int32
	var eJ, lu, lv, lw, lx, ly, lz, lA, eK, lB, lC, lD, cs, ct, lE, eL int32
	var eM, lF, lG, eN, lH, lI, lJ, lK, lL, lM, lN, cu, lO, lP, lQ, eO int32
	var lR, cv, lS, lT, lU, a7, x, lV, cw, lW, lX, lY, lZ, l6, a8, l7 int32
	var l8, l9, ma, cx, a9, cy, eP, mb, mc, md, me, mf, mg, mh, cz, mi int32
	var mj, ba, mk, ml, bb, mm, eQ, eR, mn, mo, ai, mp, mq, mr, cA, cB int32
	var ms, mt, eS, mu, eT, mv, eU, eV, eW, eX, mw, mx, my, mz, mA, mB int32
	var bc, mC, mD, mE, eY, mF, bd, mG, mH, mI, z, mJ, mK, mL, be, mM int32
	var bf, bg, mN, mO, mP, mQ, mR, mS, cC, mT, mU, mV, bh, cD, cE, mW int32
	var mX, mY, mZ, m0, m1, m2, m3, eZ, e0, m4, m5, e1, m6, m7, m8, m9 int32
	var na, nb, nc, cF, nd, ne, nf, e2, ng, E, nh, ni, aj, e3, nj, nk int32
	var nl, e4, e5, nm, e6, nn, no, N, np, cG, cH, nq, nr, ns, bi, nt int32
	var e7, nu, cI, cJ, nv, nw, nx, bj, ny, e8, nz, cK, cL, nA, nB, nC int32
	var bk, nD, e9, nE, cM, cN, nF, nG, nH, bl, nI, fa, nJ, cO, cP, nK int32
	var fb, nL, nM, cQ, nN, F, nO, nP, nQ, bm, bn, nR, nS, nT, nU, nV int32
	var nW, cR, nX, nY, nZ, bo, cS, cT, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var fc, fd, n8, n9, fe, oa, ob, oc, od, oe, of, og, cU, oh, oi, oj int32
	var ff, ok, R, ol, om, ak, fg, on, oo, op, fh, cV, oq, or, os, cW int32
	var ot, cX, fi, fj, bp, al, am, an, ou, ov, ao, fk, ow, ox, oy, fl int32
	var fm, oz, oA, bq, oB, fn, oC, oD, oE, oF, oG, fo, oH, oI, br, fp int32
	var oJ, oK, oL, oM, oN, oO, oP, fq, oQ, oR, cY, oS, fr, oT, oU, fs int32
	var oV, oW, oX, oY, oZ, o0, o1, ft, o2, o3, o4, fu, o5, u, o6, fv int32
	var cZ, bs, o7, fw, v, c0, Z, aa, bt, G, o8, fx, o9, pa, pb, pc int32
	var pd, pe, pf, c1, pg, ph, pi, pj, pk, pl, pm, fy, pn, fz, c2, fA int32
	var po, fB, pp, fC, pq, pr, ps, pt, pu, pv, pw, px, py, fD, pz, pA int32
	var pB, pC, pD, fE, pE, bu, pF, c3, pG, pH, pI, pJ, pK, c4, pL, pM int32
	var pN, ap, fF, fG, pO, pP, pQ, pR, pS, pT, pU, fH, pV, pW, pX, c5 int32
	var c6, pY, fI, fJ, pZ, p0, fK, p1, p2, p3, p4, p5, p6, p7, c7, p8 int32
	var p9, qa, fL, qb, c8, qc, qd, qe, bv, B, qf, c9, qg, qh, qi, qj int32
	var qk, bw, ql, qm, qn, qo, da, bx, db, fM, qp, qq, qr, qs, qt, qu int32
	var qv, dc, qw, qx, by, qy, qz, bz, qA, fN, fO, qB, qC, aq, qD, qE int32
	var qF, dd, de, qG, qH, fP, qI, fQ, qJ, fR, fS, fT, fU, qK, qL, qM int32
	var qN, qO, qP, bA, qQ, qR, qS, fV, qT, bB, qU, qV, qW, H, qX, qY int32
	var qZ, bC, q0, bD, bE, q1, q2, q3, q4, q5, q6, df, q7, q8, q9, bF int32
	var dg, dh, ra, rb, rc, rd, re, rf, rg, rh, fW, fX, ri, rj, fY, rk int32
	var rl, rm, rn, ro, rp, rq, di, rr, rs, rt, fZ, ru, S, rv, rw, ar int32
	var f0, rx, ry, rz, f1, f2, rA, f3, rB, rC, bG, rD, f4, f5, f6, f7 int32
	var bH, bI, rE, rF, rG, dj, rH, bJ, T, rI, rJ, rK, bK, bL, rL, rM int32
	var rN, rO, rP, rQ, dk, rR, rS, rT, bM, dl, dm, rU, rV, rW, rX, rY int32
	var rZ, r0, r1, f8, f9, r2, r3, ga, r4, r5, r6, r7, r8, r9, sa, dn int32
	var sb, sc, sd, gb, se, U, sf, sg, as, gc, sh, si, sj, gd, do, sk int32
	var sl, sm, dp, sn, dq, ge, gf, at, au, av, aw, ax, so, sp, ay, gg int32
	var sq, sr, ss, gh, gi, st, gj, gk, az, dr, su, sv, sw, sx, sy, sz int32
	var ds, sA, sB, sC, bN, dt, du, sD, sE, sF, sG, sH, sI, sJ, sK, gl int32
	var gm, sL, sM, gn, sN, sO, sP, sQ, sR, sS, sT, dv, sU, sV, sW, gp int32
	var sX, aA, sY, sZ, aB, gq, s0, s1, s2, gr, gs, s3, gt, gu, dw, bO int32
	var dx, dy, dz, dA, dB, s4, s5, bP, bQ, s6, s7, s8, gv, gw, gx, dC int32
	var gy, gz, gA, gB, gC, s9, ta, dD, tb, tc, td, g, h, i, j, k int32
	var l, n, o, p, q, te, tf, tg, th, ti, tj, C, tk, tl, tm int32
	var tn, to, tp, tq, tr, ts int64
	I = 0
	gD = m.G1
	if gD == 2 {
		goto z
	}
	e = l0
	d = l1
	bR = l2
	aC = l3
	J = l4
	y = l5
	bS = I
	dE = I
	aD = I
	aE = I
	bT = I
	aF = I
	r = I
A:
	gV = m.G1
	if gV == 2 {
		goto B
	}
	f = I
C:
	g2 = m.G1
	if g2 == 0 {
		goto D
	}
	aG = bR
	c = dE
E:
	g5 = m.G1
	dF = 0
	if base.B2i32(g5 == dF)|base.B2i32(f == dF) != 0 {
		goto F
	}
	w = bT
G:
	hA = m.G1
	if hA == 0 {
		goto H
	}
	bW = aG
	aI = bS
I:
	hB = m.G1
	if aI != 0 {
		goto J
	}
	dP = 1
K:
	if dP != 0 {
		goto L
	}
	ef = bW
	cc = aI
	cd = aD
	W = aE
	Q = aF
M:
	jx = m.G1
	jy = m.G1
	if jy != 0 {
		goto N
	}
	af = base.B2i32(y == 0)
O:
	if af != 0 {
		goto P
	}
	eg = 1
Q:
	if eg != 0 {
		goto R
	}
	ei = af
S:
	jC = m.G1
	if jC == 0 {
		goto T
	}
	ce = ei
	cf = cc
	L = cd
U:
	jE = m.G1
	if jE == 0 {
		goto V
	}
	aX = ce
	aY = cf
W:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 9) != 0 {
		goto X
	}
	ag = aX
Y:
	kb = m.G1
	if kb == 0 {
		goto Z
	}
	ck = aY
aa:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
	ep = ck
ac:
	a0 = ag
	a1 = ep
c:
	kf = m.G1
	if kf == 0 {
		goto ad
	}
	a2 = a0
ae:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	t = W
ag:
	kM = m.G1
	if kM == 0 {
		goto ah
	}
	cm = a2
	a4 = a1
ai:
	kN = m.G1
	if a4 != 0 {
		goto aj
	}
	ez = 1
ak:
	if ez != 0 {
		goto al
	}
	fj = cm
	bp = a4
	al = L
	am = w
	an = Q
am:
	ou = m.G1
	ov = m.G1
	if ov != 0 {
		goto an
	}
	ao = base.B2i32(y == 0)
ao:
	if ao != 0 {
		goto ap
	}
	fk = 1
aq:
	if fk != 0 {
		goto ar
	}
	fm = ao
as:
	oz = m.G1
	if oz == 0 {
		goto at
	}
	bq = fm
au:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 27) != 0 {
		goto av
	}
	u = t
aw:
	o6 = m.G1
	if o6 == 0 {
		goto ax
	}
	cZ = bq
	bs = bp
ay:
	o7 = m.G1
	if bs != 0 {
		goto az
	}
	fw = 1
aA:
	if fw != 0 {
		goto aB
	}
	gf = cZ
	at = bs
	au = al
	av = am
	aw = an
	ax = r
aC:
	so = m.G1
	sp = m.G1
	if sp != 0 {
		goto aD
	}
	ay = base.B2i32(y == 0)
aE:
	if ay != 0 {
		goto aF
	}
	gg = 1
aG:
	if gg != 0 {
		goto aH
	}
	gi = ay
aI:
	st = m.G1
	if st == 0 {
		goto aJ
	}
	az = d
	dr = gi
aK:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(f == 39) != 0 {
		goto aL
	}
	aA = dr
aM:
	sY = m.G1
	sZ = m.G1
	if sZ != 0 {
		goto aN
	}
	aB = base.B2i32(y == 0)
aO:
	if aB != 0 {
		goto aP
	}
	gq = 1
aQ:
	if gq != 0 {
		goto aR
	}
	gs = aB
aS:
	s3 = m.G1
	if s3 == 0 {
		goto aT
	}
	gt = gs
	gu = az
	dw = aA
	bO = at
	dx = au
	dy = u
	dz = av
	dA = aw
	dB = ax
aU:
	s4 = m.G1
	if s4 == 0 {
		goto aV
	}
	bP = gt
	bQ = gu
aW:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(f == 41) != 0 {
		goto aX
	}
aY:
	s8 = m.G1
	if s8 == 0 {
		goto aZ
	}
	gv = bP
	gw = bQ
	gx = dw
	dC = bO
	gy = dx
	gz = dy
	gA = dz
	gB = dA
	gC = dB
a0:
	s9 = m.G1
	if s9 == 0 {
		goto a1
	}
	dD = gv
a2:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(f == 42) != 0 {
		goto a3
	}
a4:
	td = m.G1
	if td == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 52
	gH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	gJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(A)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(A)+36))
	gR = *(*int32)(unsafe.Add(a, uint32(A)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(A)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(A)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = gI
	d = gU
	bR = gJ
	aC = gK
	J = gL
	y = gM
	bS = gN
	dE = gO
	aD = gP
	aE = gQ
	bT = gR
	aF = gS
	r = gT
	goto A
a:
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = q
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + 4
	tj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = p
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm + 52
	m.StepsLeft = b
	return 0
B:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	f = g1
	goto C
D:
	g3 = m.G0
	bU = g3 - 96
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+32)) = bR
	g4 = *(*int32)(unsafe.Add(a, uint32(d+244)))
	aG = g4
	c = bU
	goto E
F:
	dG = 0
	g6 = m.G1
	if g6 == 2 {
		goto a6
	}
	aH = aG
	dI = dG
a7:
	hd = m.G1
	if hd == 2 {
		goto a8
	}
	dJ = dG
a9:
	hk = m.G1
	if hk == 0 {
		goto ba
	}
	bV = dI
bb:
	hm = m.G1
	dK = 0
	if base.B2i32(hm == dK)|base.B2i32(dJ == dK) != 0 {
		goto bc
	}
	dL = aH
bd:
	hp = m.G1
	if hp == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hz = m.G1
	if hz == 1 {
		g = e
		h = d
		i = aG
		j = bS
		k = aD
		l = aE
		n = bT
		o = aF
		p = r
		q = 0
		goto a
	}
	w = dN
	goto G
a6:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 8
	ha = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(dH)))
	hc = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aH = hb
	dI = hc
	goto a7
bf:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aH
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bV
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	dN = 0
	goto d
a8:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dJ = hj
	goto a9
ba:
	hl = *(*int32)(unsafe.Add(a, _consts[26]))
	bV = hl
	goto bb
bc:
	m.StepsLeft = b - 1
	hn = Fn2958(m, bV, aH)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto bf
	}
	dL = hn
	goto bd
be:
	dN = dL
	goto d
H:
	dO = *(*int32)(unsafe.Add(a, uint32(d+248)))
	bW = dO
	aI = base.B2i32(dO == 0)
	goto I
J:
	dP = hB
	goto K
L:
	D = bW
	dQ = aI
	dR = aD
	aJ = aE
	aK = aF
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC == 0 {
		goto bh
	}
	aM = dQ
	aN = dR
bi:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 1) != 0 {
		goto bj
	}
	O = aN
bk:
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto bl
	}
	ab = base.B2i32(y == 0)
bm:
	if ab != 0 {
		goto bn
	}
	dX = 1
bo:
	if dX != 0 {
		goto bp
	}
	dZ = ab
bq:
	ig = m.G1
	if ig == 0 {
		goto br
	}
	aQ = dZ
	aR = aJ
	K = aK
bs:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 3) != 0 {
		goto bt
	}
	ac = aQ
bu:
	iN = m.G1
	iO = m.G1
	if iO != 0 {
		goto bv
	}
	ad = base.B2i32(y == 0)
bw:
	if ad != 0 {
		goto bx
	}
	d5 = 1
by:
	if d5 != 0 {
		goto bz
	}
	V = ad
bA:
	iS = m.G1
	if iS == 0 {
		goto bB
	}
	aT = ac
	aU = O
bC:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 5) != 0 {
		goto bD
	}
	P = aU
bE:
	jo = m.G1
	jp = m.G1
	if jp != 0 {
		goto bF
	}
	ae = base.B2i32(y == 0)
bG:
	if ae != 0 {
		goto bH
	}
	ec = 1
bI:
	if ec != 0 {
		goto bJ
	}
	b9 = ae
bK:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 7) != 0 {
		goto bL
	}
	ca = b9
bM:
	jw = m.G1
	if jw == 0 {
		goto bN
	}
	ee = D
bO:
	ef = ee
	cc = ca
	cd = P
	W = V
	Q = K
	goto M
bh:
	tn = *(*int64)(unsafe.Add(a, uint32(D+4)))
	*(*int64)(unsafe.Add(a, uint32(c+88))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(D+12)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = to
	hD = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hE<<(uint(aL)%32) | aL
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hD<<(uint(aL)%32) | aL
	hF = *(*int32)(unsafe.Add(a, _consts[114]))
	aM = c - -64
	aN = hF
	goto bi
bj:
	hH = m.G1
	if hH == 2 {
		goto bP
	}
	aO = 3
	bY = aM
	bZ = aN
bQ:
	hP = m.G1
	hQ = m.G1
	if hQ == 2 {
		goto bR
	}
	dS = 0
bS:
	if base.B2i32(hP == 0)|base.B2i32(dS == 0) != 0 {
		goto bT
	}
	dU = aO
bU:
	hZ = m.G1
	if hZ == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dW = 1
	h9 = m.G1
	if h9 == dW {
		g = e
		h = d
		i = D
		j = aM
		k = aN
		l = aJ
		n = w
		o = aK
		p = r
		q = dW
		goto a
	}
	O = dV
	goto bk
bP:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(bX)))
	hN = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aO = hM
	bY = hN
	bZ = hO
	goto bQ
bW:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = dT
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	dV = 0
	goto e
bR:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	dS = hW
	goto bS
bT:
	dT = 0
	m.StepsLeft = b - 1
	hX = Fn5977(m, aO, bY, bZ, dT)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto bW
	}
	dU = hX
	goto bU
bV:
	dV = dU
	goto e
bl:
	ab = aM
	goto bm
bn:
	dX = ia
	goto bo
bp:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 2) != 0 {
		goto bX
	}
	dY = ab
bY:
	dZ = dY
	goto bq
bX:
	m.StepsLeft = b - 1
	id = Fn5968(m, O)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = e
		h = d
		i = D
		j = ab
		k = O
		l = aJ
		n = w
		o = aK
		p = r
		q = 2
		goto a
	}
	dY = id
	goto bY
br:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d0<<(uint(aP)%32) | aP
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ih<<(uint(aP)%32) | aP
	ii = *(*int32)(unsafe.Add(a, _consts[114]))
	aQ = c - -64
	aR = ii
	K = d0
	goto bs
bt:
	ik = m.G1
	if ik == 2 {
		goto bZ
	}
	aS = 3
	b2 = aQ
	b3 = aR
b0:
	is = m.G1
	it = m.G1
	if it == 2 {
		goto b1
	}
	d1 = 0
b2:
	if base.B2i32(is == 0)|base.B2i32(d1 == 0) != 0 {
		goto b3
	}
	d3 = aS
b4:
	iC = m.G1
	if iC == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iM = m.G1
	if iM == 1 {
		g = e
		h = d
		i = D
		j = aQ
		k = O
		l = aR
		n = w
		o = K
		p = r
		q = 3
		goto a
	}
	ac = d4
	goto bu
bZ:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(b1)))
	iq = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aS = ip
	b2 = iq
	b3 = ir
	goto b0
b6:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = d2
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aS
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b3
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	d4 = 0
	goto f
b1:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	d1 = iz
	goto b2
b3:
	d2 = 0
	m.StepsLeft = b - 1
	iA = Fn5977(m, aS, b2, b3, d2)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto b6
	}
	d3 = iA
	goto b4
b5:
	d4 = d3
	goto f
bv:
	ad = aR
	goto bw
bx:
	d5 = iN
	goto by
bz:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 4) != 0 {
		goto b7
	}
	d6 = ad
b8:
	V = d6
	goto bA
b7:
	m.StepsLeft = b - 1
	iQ = Fn5968(m, ac)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		g = e
		h = d
		i = D
		j = ac
		k = O
		l = ad
		n = w
		o = K
		p = r
		q = 4
		goto a
	}
	d6 = iQ
	goto b8
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	iT = *(*int32)(unsafe.Add(a, _consts[115]))
	aT = c - -64
	aU = iT
	goto bC
bD:
	d7 = 2
	iV = m.G1
	if iV == d7 {
		goto b9
	}
	aV = d7
	b6 = aT
	b7 = aU
ca:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto cb
	}
	d8 = 0
cc:
	if base.B2i32(i3 == 0)|base.B2i32(d8 == 0) != 0 {
		goto cd
	}
	ea = aV
ce:
	jd = m.G1
	if jd == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jn = m.G1
	if jn == 1 {
		g = e
		h = d
		i = D
		j = aT
		k = aU
		l = V
		n = w
		o = K
		p = r
		q = 5
		goto a
	}
	P = eb
	goto bE
b9:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	aV = i0
	b6 = i1
	b7 = i2
	goto ca
cg:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = d9
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aV
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b7
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 12
	eb = 0
	goto g
cb:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	d8 = ja
	goto cc
cd:
	d9 = 0
	m.StepsLeft = b - 1
	jb = Fn5977(m, aV, b6, b7, d9)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cg
	}
	ea = jb
	goto ce
cf:
	eb = ea
	goto g
bF:
	ae = aT
	goto bG
bH:
	ec = jo
	goto bI
bJ:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(f == 6) != 0 {
		goto ch
	}
	ed = ae
ci:
	b9 = ed
	goto bK
ch:
	m.StepsLeft = b - 1
	jr = Fn5968(m, P)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		g = e
		h = d
		i = D
		j = ae
		k = P
		l = V
		n = w
		o = K
		p = r
		q = 6
		goto a
	}
	ed = jr
	goto ci
bL:
	m.StepsLeft = b - 1
	ju = Fn2972(m, w, P)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = e
		h = d
		i = D
		j = b9
		k = P
		l = V
		n = w
		o = K
		p = r
		q = 7
		goto a
	}
	ca = ju
	goto bM
bN:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if cb != 0 {
		D = cb
		dQ = ca
		dR = P
		aJ = V
		aK = K
		goto bg
	}
	ee = cb
	goto bO
N:
	af = ef
	goto O
P:
	eg = jx
	goto Q
R:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(f == 8) != 0 {
		goto cj
	}
	eh = af
ck:
	ei = eh
	goto S
cj:
	m.StepsLeft = b - 1
	jA = Fn5968(m, w)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = e
		h = d
		i = af
		j = cc
		k = cd
		l = W
		n = w
		o = Q
		p = r
		q = 8
		goto a
	}
	eh = jA
	goto ck
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	ej = d + 260
	jD = *(*int32)(unsafe.Add(a, uint32(ej)))
	ce = d + 256
	cf = ej
	L = jD
	goto U
V:
	if L != 0 {
		jF = *(*int32)(unsafe.Add(a, uint32(ce)))
		aW = 1
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = L<<(uint(aW)%32) | aW
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = jF<<(uint(aW)%32) | aW
		jG = *(*int32)(unsafe.Add(a, _consts[114]))
		aX = c - -64
		aY = jG
		goto W
	}
	a0 = 2
	a1 = cf
	goto c
X:
	jI = m.G1
	if jI == 2 {
		goto cl
	}
	aZ = 3
	ch = aX
	ci = aY
cm:
	jQ = m.G1
	jR = m.G1
	if jR == 2 {
		goto cn
	}
	ek = 0
co:
	if base.B2i32(jQ == 0)|base.B2i32(ek == 0) != 0 {
		goto cp
	}
	em = aZ
cq:
	j0 = m.G1
	if j0 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ka = m.G1
	if ka == 1 {
		g = e
		h = d
		i = aX
		j = aY
		k = L
		l = W
		n = w
		o = Q
		p = r
		q = 9
		goto a
	}
	ag = en
	goto Y
cl:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 12
	jM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(cg)))
	jO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	aZ = jN
	ch = jO
	ci = jP
	goto cm
cs:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = el
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ci
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 12
	en = 0
	goto h
cn:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	ek = jX
	goto co
cp:
	el = 0
	m.StepsLeft = b - 1
	jY = Fn5977(m, aZ, ch, ci, el)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto cs
	}
	em = jY
	goto cq
cr:
	en = em
	goto h
Z:
	eo = base.B2i32(y == 0)
	if y == 0 {
		a0 = ag
		a1 = eo
		goto c
	}
	ck = eo
	goto aa
ab:
	m.StepsLeft = b - 1
	kd = Fn5968(m, ag)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		g = e
		h = d
		i = ag
		j = ck
		k = L
		l = W
		n = w
		o = Q
		p = r
		q = 10
		goto a
	}
	ep = kd
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a0
	kg = *(*int32)(unsafe.Add(a, uint32(d+276)))
	a2 = kg
	goto ae
af:
	eq = 0
	ki = m.G1
	if ki == 2 {
		goto ct
	}
	a3 = a2
	es = eq
cu:
	kp = m.G1
	if kp == 2 {
		goto cv
	}
	et = eq
cw:
	kw = m.G1
	if kw == 0 {
		goto cx
	}
	cl = es
cy:
	ky = m.G1
	eu = 0
	if base.B2i32(ky == eu)|base.B2i32(et == eu) != 0 {
		goto cz
	}
	ev = a3
cA:
	kB = m.G1
	if kB == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	kL = m.G1
	if kL == 1 {
		g = e
		h = d
		i = a2
		j = a1
		k = L
		l = W
		n = w
		o = Q
		p = r
		q = 11
		goto a
	}
	t = ex
	goto ag
ct:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 8
	km = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(er)))
	ko = *(*int32)(unsafe.Add(a, uint32(er)+4))
	a3 = kn
	es = ko
	goto cu
cC:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = a3
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = cl
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	ex = 0
	goto i
cv:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	et = kv
	goto cw
cx:
	kx = *(*int32)(unsafe.Add(a, _consts[26]))
	cl = kx
	goto cy
cz:
	m.StepsLeft = b - 1
	kz = Fn2958(m, cl, a3)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto cC
	}
	ev = kz
	goto cA
cB:
	ex = ev
	goto i
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(d+280)))
	cm = ey
	a4 = base.B2i32(ey == 0)
	goto ai
aj:
	ez = kN
	goto ak
al:
	s = cm
	cn = a4
	X = L
	Y = w
	a5 = Q
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(f == 12) != 0 {
		goto cE
	}
	a6 = cn
cF:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 13) != 0 {
		goto cG
	}
	cv = a6
cH:
	lS = m.G1
	if lS == 0 {
		goto cI
	}
	a7 = cv
	x = a5
cJ:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(f == 14) != 0 {
		goto cK
	}
	bd = a7
cL:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(f == 15) != 0 {
		goto cM
	}
	z = Y
cN:
	mJ = m.G1
	if mJ == 0 {
		goto cO
	}
	bf = bd
	bg = X
cP:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(f == 16) != 0 {
		goto cQ
	}
	E = bg
cR:
	nh = m.G1
	ni = m.G1
	if ni != 0 {
		goto cS
	}
	aj = base.B2i32(y == 0)
cT:
	if aj != 0 {
		goto cU
	}
	e3 = 1
cV:
	if e3 != 0 {
		goto cW
	}
	e5 = aj
cX:
	nm = m.G1
	if nm == 0 {
		goto cY
	}
	N = e5
cZ:
	np = m.G1
	if np == 0 {
		goto c0
	}
	cH = N
c1:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(f == 18) != 0 {
		goto c2
	}
	bi = cH
c3:
	nt = m.G1
	if nt == 0 {
		goto c4
	}
	e7 = bi
c5:
	nu = m.G1
	if nu == 0 {
		goto c6
	}
	cJ = e7
c7:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(f == 19) != 0 {
		goto c8
	}
	bj = cJ
c9:
	ny = m.G1
	if ny == 0 {
		goto da
	}
	e8 = bj
db:
	nz = m.G1
	if nz == 0 {
		goto dc
	}
	cL = e8
dd:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 20) != 0 {
		goto de
	}
	bk = cL
df:
	nD = m.G1
	if nD == 0 {
		goto dg
	}
	e9 = bk
dh:
	nE = m.G1
	if nE == 0 {
		goto di
	}
	cN = e9
dj:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(f == 21) != 0 {
		goto dk
	}
	bl = cN
dl:
	nI = m.G1
	if nI == 0 {
		goto dm
	}
	fa = bl
dn:
	nJ = m.G1
	if nJ == 0 {
		goto do
	}
	cP = fa
dp:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(f == 22) != 0 {
		goto dq
	}
	cQ = cP
dr:
	nN = m.G1
	if nN == 0 {
		goto ds
	}
dt:
	F = cQ
b:
	nO = m.G1
	if nO == 0 {
		goto du
	}
	bm = F
	bn = E
dv:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(f == 23) != 0 {
		goto dw
	}
	R = bn
dx:
	ol = m.G1
	om = m.G1
	if om != 0 {
		goto dy
	}
	ak = base.B2i32(y == 0)
dz:
	if ak != 0 {
		goto dA
	}
	fg = 1
dB:
	if fg != 0 {
		goto dC
	}
	cV = ak
dD:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(f == 25) != 0 {
		goto dE
	}
	cW = cV
dF:
	ot = m.G1
	if ot == 0 {
		goto dG
	}
	fi = s
dH:
	fj = fi
	bp = cW
	al = R
	am = z
	an = x
	goto am
cE:
	eA = 0
	kP = m.G1
	if kP == 2 {
		goto dI
	}
	co = s
dJ:
	kW = m.G1
	if kW == 2 {
		goto dK
	}
	eB = eA
dL:
	k3 = m.G1
	if k3 != 0 {
		goto dM
	}
	eC = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cp = eC
	eD = base.B2i32(uint32(eC) < 331)
dN:
	k4 = m.G1
	eE = 0
	if eD&base.B2i32(k4 == eE) == eE {
		goto dO
	}
dP:
	k8 = m.G1
	if k8 == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	lk = m.G1
	if lk == 1 {
		g = e
		h = d
		i = s
		j = cn
		k = X
		l = t
		n = Y
		o = a5
		p = r
		q = 12
		goto a
	}
	a6 = eH
	goto cF
dI:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	co = kV
	goto dJ
dR:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	eG = 4
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + eG
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = cp
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + eG
	eH = 0
	goto j
dK:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	eB = k2
	goto dL
dM:
	cp = co
	eD = eA
	goto dN
dO:
	k5 = m.G1
	eF = 0
	if base.B2i32(k5 == eF)|base.B2i32(eB == eF) != 0 {
		goto dS
	}
dT:
	k7 = m.G1
	if k7 == 0 {
		goto dU
	}
	goto dP
dS:
	m.StepsLeft = b - 1
	Fn9640(m, 16979541, 16907007, 2071, 16876187)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto dR
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	k9 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[116])))
	eH = k9
	goto j
cG:
	cq = 0
	lm = m.G1
	if lm == 2 {
		goto dV
	}
	ah = a6
	eI = cq
	eJ = cq
dW:
	lu = m.G1
	if lu == 2 {
		goto dX
	}
	eK = cq
dY:
	lB = m.G1
	if lB == 0 {
		goto dZ
	}
	cs = eI
	ct = eJ
d0:
	lE = m.G1
	eL = 0
	if base.B2i32(lE == eL)|base.B2i32(eK == eL) != 0 {
		goto d1
	}
	eN = ah
d2:
	lH = m.G1
	if lH == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	lR = m.G1
	if lR == 1 {
		g = e
		h = d
		i = s
		j = a6
		k = X
		l = t
		n = Y
		o = a5
		p = r
		q = 13
		goto a
	}
	cv = eO
	goto cH
dV:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 12
	lq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(cr)))
	ls = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	ah = lr
	eI = lt
	eJ = ls
	goto dW
d4:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = eM
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ah
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cs
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 12
	eO = 0
	goto k
dX:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	eK = lA
	goto dY
dZ:
	m.StepsLeft = b - 1
	lC = Fn9743(m, ah)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, _consts[22]))
	cs = lC
	ct = lD
	goto d0
d1:
	eM = 0
	m.StepsLeft = b - 1
	lF = Fn7828(m, ah, cs, ct, eM)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto d4
	}
	eN = lF
	goto d2
d3:
	eO = eN
	goto k
cI:
	m.StepsLeft = b - 1
	lT = Fn7835(m, cv)
	a = m.M
	b = m.StepsLeft
	lU = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a7 = lU
	x = lT
	goto cJ
cK:
	cw = 0
	lW = m.G1
	if lW == 2 {
		goto d5
	}
	cx = a7
	a9 = aC
	cy = cw
	eP = cw
d6:
	mb = m.G1
	if mb == 2 {
		goto d7
	}
	cz = cw
d8:
	mi = m.G1
	if mi == 0 {
		goto d9
	}
	ba = eP
ea:
	mk = m.G1
	if mk == 0 {
		goto eb
	}
	bb = cx
ec:
	mm = m.G1
	eQ = 0
	if base.B2i32(mm == eQ)|base.B2i32(cz == eQ) != 0 {
		goto ed
	}
ee:
	mo = m.G1
	if mo == 0 {
		goto ef
	}
	ai = bb
eg:
	mp = m.G1
	if mp == 0 {
		goto eh
	}
	cA = cy
	cB = ba
ei:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(cz == 1) != 0 {
		goto ej
	}
	eT = ai
ek:
	mv = m.G1
	if mv == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	mF = m.G1
	if mF == 1 {
		g = e
		h = d
		i = s
		j = a7
		k = X
		l = t
		n = Y
		o = x
		p = r
		q = 14
		goto a
	}
	bd = eY
	goto cL
d5:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l6 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	cx = l7
	a9 = l8
	cy = ma
	eP = l9
	goto d6
m:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = eX
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eV
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	eY = 0
	goto l
d7:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	cz = mh
	goto d8
d9:
	mj = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	ba = base.B2i32(mj == 1)
	goto ea
eb:
	if ba != 0 {
		ai = cx
		goto eg
	}
	ml = *(*int32)(unsafe.Add(a, _consts[23]))
	bb = ml
	goto ec
ed:
	eR = 0
	m.StepsLeft = b - 1
	Fn3887(m, bb, 16844774, eR)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		eU = bb
		eV = cy
		eW = ba
		eX = eR
		goto m
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	mq = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	mr = Fn9743(m, ai)
	a = m.M
	b = m.StepsLeft
	cA = mr
	cB = mq
	goto ei
ej:
	m.StepsLeft = b - 1
	mt = Fn7417(m, cB, ai, cA, a9)
	a = m.M
	b = m.StepsLeft
	eS = 1
	mu = m.G1
	if mu == eS {
		eU = ai
		eV = cA
		eW = cB
		eX = eS
		goto m
	}
	eT = mt
	goto ek
el:
	eY = eT
	goto l
cM:
	m.StepsLeft = b - 1
	mH = Fn5968(m, bd)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		g = e
		h = d
		i = s
		j = bd
		k = X
		l = t
		n = Y
		o = x
		p = r
		q = 15
		goto a
	}
	z = mH
	goto cN
cO:
	tp = *(*int64)(unsafe.Add(a, uint32(s+4)))
	*(*int64)(unsafe.Add(a, uint32(c+88))) = tp
	mK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	tq = *(*int64)(unsafe.Add(a, uint32(s+4)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = tq
	mL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mK<<(uint(be)%32) | be
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = mL<<(uint(be)%32) | be
	mM = *(*int32)(unsafe.Add(a, _consts[114]))
	bf = c - -64
	bg = mM
	goto cP
cQ:
	mO = m.G1
	if mO == 2 {
		goto em
	}
	bh = 3
	cD = bf
	cE = bg
en:
	mW = m.G1
	mX = m.G1
	if mX == 2 {
		goto eo
	}
	eZ = 0
ep:
	if base.B2i32(mW == 0)|base.B2i32(eZ == 0) != 0 {
		goto eq
	}
	e1 = bh
er:
	m6 = m.G1
	if m6 == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ng = m.G1
	if ng == 1 {
		g = e
		h = d
		i = s
		j = bf
		k = bg
		l = t
		n = z
		o = x
		p = r
		q = 16
		goto a
	}
	E = e2
	goto cR
em:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 12
	mS = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(cC)))
	mU = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bh = mT
	cD = mU
	cE = mV
	goto en
et:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = e0
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bh
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cE
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 12
	e2 = 0
	goto n
eo:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	eZ = m3
	goto ep
eq:
	e0 = 0
	m.StepsLeft = b - 1
	m4 = Fn5977(m, bh, cD, cE, e0)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto et
	}
	e1 = m4
	goto er
es:
	e2 = e1
	goto n
cS:
	aj = bf
	goto cT
cU:
	e3 = nh
	goto cV
cW:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(f == 17) != 0 {
		goto eu
	}
	e4 = aj
ev:
	e5 = e4
	goto cX
eu:
	m.StepsLeft = b - 1
	nk = Fn5968(m, E)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = e
		h = d
		i = s
		j = aj
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 17
		goto a
	}
	e4 = nk
	goto ev
cY:
	e6 = 12
	nn = *(*int32)(unsafe.Add(a, uint32(s+e6)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn*e6)+uint32(_consts[98]))))
	N = no
	goto cZ
c0:
	switch N {
	case 0:
	case 1:
		e7 = N
		goto c5
	case 2:
		e8 = N
		goto db
	case 3:
		e9 = N
		goto dh
	case 4:
		fa = N
		goto dn
	default:
		gt = e
		gu = d
		dw = s
		bO = N
		dx = E
		dy = t
		dz = z
		dA = x
		dB = r
		goto aU
	}
	cG = *(*int32)(unsafe.Add(a, _consts[117]))
	if cG != 0 {
		F = cG
		goto b
	}
	cH = cG
	goto c1
c2:
	m.StepsLeft = b - 1
	nr = Fn7829(m, 16782909, 6)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		g = e
		h = d
		i = s
		j = cH
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 18
		goto a
	}
	bi = nr
	goto c3
c4:
	*(*int32)(unsafe.Add(a, _consts[117])) = bi
	F = bi
	goto b
c6:
	cI = *(*int32)(unsafe.Add(a, _consts[118]))
	if cI != 0 {
		F = cI
		goto b
	}
	cJ = cI
	goto c7
c8:
	m.StepsLeft = b - 1
	nw = Fn7829(m, 16790963, 8)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = e
		h = d
		i = s
		j = cJ
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 19
		goto a
	}
	bj = nw
	goto c9
da:
	*(*int32)(unsafe.Add(a, _consts[118])) = bj
	F = bj
	goto b
dc:
	cK = *(*int32)(unsafe.Add(a, _consts[119]))
	if cK != 0 {
		F = cK
		goto b
	}
	cL = cK
	goto dd
de:
	m.StepsLeft = b - 1
	nB = Fn7829(m, 16901381, 4)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		g = e
		h = d
		i = s
		j = cL
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 20
		goto a
	}
	bk = nB
	goto df
dg:
	*(*int32)(unsafe.Add(a, _consts[119])) = bk
	F = bk
	goto b
di:
	cM = *(*int32)(unsafe.Add(a, _consts[120]))
	if cM != 0 {
		F = cM
		goto b
	}
	cN = cM
	goto dj
dk:
	m.StepsLeft = b - 1
	nG = Fn7829(m, 16854131, 5)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		g = e
		h = d
		i = s
		j = cN
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 21
		goto a
	}
	bl = nG
	goto dl
dm:
	*(*int32)(unsafe.Add(a, _consts[120])) = bl
	F = bl
	goto b
do:
	cO = *(*int32)(unsafe.Add(a, _consts[121]))
	if cO != 0 {
		F = cO
		goto b
	}
	cP = cO
	goto dp
dq:
	fb = 22
	m.StepsLeft = b - 1
	nL = Fn7829(m, 16777964, fb)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		g = e
		h = d
		i = s
		j = cP
		k = E
		l = t
		n = z
		o = x
		p = r
		q = fb
		goto a
	}
	cQ = nL
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[121])) = cQ
	goto dt
du:
	m.StepsLeft = b - 1
	nP = Fn7835(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	nQ = *(*int32)(unsafe.Add(a, _consts[122]))
	bm = c - -64
	bn = nQ
	goto dv
dw:
	nS = m.G1
	if nS == 2 {
		goto ew
	}
	bo = 4
	cS = bm
	cT = bn
ex:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto ey
	}
	fc = 0
ez:
	if base.B2i32(n0 == 0)|base.B2i32(fc == 0) != 0 {
		goto eA
	}
	fe = bo
eB:
	oa = m.G1
	if oa == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ok = m.G1
	if ok == 1 {
		g = e
		h = d
		i = s
		j = bm
		k = bn
		l = t
		n = z
		o = x
		p = r
		q = 23
		goto a
	}
	R = ff
	goto dx
ew:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 12
	nW = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(cR)))
	nY = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	bo = nX
	cS = nY
	cT = nZ
	goto ex
eD:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = fd
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bo
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cT
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 12
	ff = 0
	goto o
ey:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fc = n7
	goto ez
eA:
	fd = 0
	m.StepsLeft = b - 1
	n8 = Fn5977(m, bo, cS, cT, fd)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto eD
	}
	fe = n8
	goto eB
eC:
	ff = fe
	goto o
dy:
	ak = bm
	goto dz
dA:
	fg = ol
	goto dB
dC:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 24) != 0 {
		goto eE
	}
	fh = ak
eF:
	cV = fh
	goto dD
eE:
	m.StepsLeft = b - 1
	oo = Fn5968(m, R)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		g = e
		h = d
		i = s
		j = ak
		k = R
		l = t
		n = z
		o = x
		p = r
		q = 24
		goto a
	}
	fh = oo
	goto eF
dE:
	m.StepsLeft = b - 1
	or = Fn2972(m, t, R)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		g = e
		h = d
		i = s
		j = cV
		k = R
		l = t
		n = z
		o = x
		p = r
		q = 25
		goto a
	}
	cW = or
	goto dF
dG:
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if cX != 0 {
		s = cX
		cn = cW
		X = R
		Y = z
		a5 = x
		goto cD
	}
	fi = cX
	goto dH
an:
	ao = fj
	goto ao
ap:
	fk = ou
	goto aq
ar:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(f == 26) != 0 {
		goto eG
	}
	fl = ao
eH:
	fm = fl
	goto as
eG:
	m.StepsLeft = b - 1
	ox = Fn5968(m, t)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		g = e
		h = d
		i = ao
		j = bp
		k = al
		l = t
		n = am
		o = an
		p = r
		q = 26
		goto a
	}
	fl = ox
	goto eH
at:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	oA = *(*int32)(unsafe.Add(a, uint32(d+264)))
	bq = oA
	goto au
av:
	fn = 0
	oC = m.G1
	if oC == 2 {
		goto eI
	}
	br = bq
	fp = fn
eJ:
	oJ = m.G1
	if oJ == 2 {
		goto eK
	}
	fq = fn
eL:
	oQ = m.G1
	if oQ == 0 {
		goto eM
	}
	cY = fp
eN:
	oS = m.G1
	fr = 0
	if base.B2i32(oS == fr)|base.B2i32(fq == fr) != 0 {
		goto eO
	}
	fs = br
eP:
	oV = m.G1
	if oV == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o5 = m.G1
	if o5 == 1 {
		g = e
		h = d
		i = bq
		j = bp
		k = al
		l = t
		n = am
		o = an
		p = r
		q = 27
		goto a
	}
	u = fu
	goto aw
eI:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 8
	oG = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(oG)))
	oH = *(*int32)(unsafe.Add(a, uint32(fo)))
	oI = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	br = oH
	fp = oI
	goto eJ
eR:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = 0
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = br
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = cY
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 8
	fu = 0
	goto p
eK:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 4
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	fq = oP
	goto eL
eM:
	oR = *(*int32)(unsafe.Add(a, _consts[26]))
	cY = oR
	goto eN
eO:
	m.StepsLeft = b - 1
	oT = Fn2958(m, cY, br)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto eR
	}
	fs = oT
	goto eP
eQ:
	fu = fs
	goto p
ax:
	fv = *(*int32)(unsafe.Add(a, uint32(d+268)))
	cZ = fv
	bs = base.B2i32(fv == 0)
	goto ay
az:
	fw = o7
	goto aA
aB:
	v = cZ
	c0 = bs
	Z = al
	aa = am
	bt = an
	G = r
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(f == 28) != 0 {
		goto eT
	}
	bu = c0
eU:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(f == 29) != 0 {
		goto eV
	}
	c8 = bu
eW:
	qc = m.G1
	if qc == 0 {
		goto eX
	}
	bv = c8
	B = bt
eY:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(f == 30) != 0 {
		goto eZ
	}
	bB = bv
e0:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(f == 31) != 0 {
		goto e1
	}
	H = aa
e2:
	qX = m.G1
	if qX == 0 {
		goto e3
	}
	bD = bB
	bE = Z
e4:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 32) != 0 {
		goto e5
	}
	S = bE
e6:
	rv = m.G1
	rw = m.G1
	if rw != 0 {
		goto e7
	}
	ar = base.B2i32(y == 0)
e8:
	if ar != 0 {
		goto e9
	}
	f0 = 1
fa:
	if f0 != 0 {
		goto fb
	}
	f2 = ar
fc:
	rA = m.G1
	if rA == 0 {
		goto fd
	}
	bG = f2
fe:
	rD = m.G1
	if rD == 0 {
		goto ff
	}
	bH = bG
	bI = G
fg:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(f == 34) != 0 {
		goto fh
	}
	dj = bH
fi:
	rH = m.G1
	if rH == 0 {
		goto fj
	}
fk:
	bJ = dj
	T = bI
q:
	rI = m.G1
	if rI == 0 {
		goto fl
	}
	bK = bJ
	bL = S
fm:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(f == 35) != 0 {
		goto fn
	}
	U = bL
fo:
	sf = m.G1
	sg = m.G1
	if sg != 0 {
		goto fp
	}
	as = base.B2i32(y == 0)
fq:
	if as != 0 {
		goto fr
	}
	gc = 1
fs:
	if gc != 0 {
		goto ft
	}
	do = as
fu:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(f == 37) != 0 {
		goto fv
	}
	dp = do
fw:
	sn = m.G1
	if sn == 0 {
		goto fx
	}
	ge = v
fy:
	gf = ge
	at = dp
	au = U
	av = H
	aw = B
	ax = T
	goto aC
eT:
	fx = 0
	o9 = m.G1
	if o9 == 2 {
		goto fz
	}
	c1 = v
fA:
	pg = m.G1
	if pg == 2 {
		goto fB
	}
	fy = fx
fC:
	pn = m.G1
	if pn != 0 {
		goto fD
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	c2 = fz
	fA = base.B2i32(uint32(fz) < 331)
fE:
	po = m.G1
	fB = 0
	if fA&base.B2i32(po == fB) == fB {
		goto fF
	}
fG:
	ps = m.G1
	if ps == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pE = m.G1
	if pE == 1 {
		g = e
		h = d
		i = v
		j = c0
		k = Z
		l = u
		n = aa
		o = bt
		p = G
		q = 28
		goto a
	}
	bu = fE
	goto eU
fz:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 4
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	c1 = pf
	goto fA
fI:
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = 0
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	fD = 4
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + fD
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = c2
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + fD
	fE = 0
	goto r
fB:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	fy = pm
	goto fC
fD:
	c2 = c1
	fA = fx
	goto fE
fF:
	pp = m.G1
	fC = 0
	if base.B2i32(pp == fC)|base.B2i32(fy == fC) != 0 {
		goto fJ
	}
fK:
	pr = m.G1
	if pr == 0 {
		goto fL
	}
	goto fG
fJ:
	m.StepsLeft = b - 1
	Fn9640(m, 16979541, 16907007, 2071, 16876187)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		goto fI
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	pt = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[116])))
	fE = pt
	goto r
eV:
	c3 = 0
	pG = m.G1
	if pG == 2 {
		goto fM
	}
	ap = bu
	fF = c3
	fG = c3
fN:
	pO = m.G1
	if pO == 2 {
		goto fO
	}
	fH = c3
fP:
	pV = m.G1
	if pV == 0 {
		goto fQ
	}
	c5 = fF
	c6 = fG
fR:
	pY = m.G1
	fI = 0
	if base.B2i32(pY == fI)|base.B2i32(fH == fI) != 0 {
		goto fS
	}
	fK = ap
fT:
	p1 = m.G1
	if p1 == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	qb = m.G1
	if qb == 1 {
		g = e
		h = d
		i = v
		j = bu
		k = Z
		l = u
		n = aa
		o = bt
		p = G
		q = 29
		goto a
	}
	c8 = fL
	goto eW
fM:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(c4)))
	pM = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ap = pL
	fF = pN
	fG = pM
	goto fN
fV:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = fJ
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ap
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c5
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 12
	fL = 0
	goto s
fO:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	fH = pU
	goto fP
fQ:
	m.StepsLeft = b - 1
	pW = Fn9743(m, ap)
	a = m.M
	b = m.StepsLeft
	pX = *(*int32)(unsafe.Add(a, _consts[22]))
	c5 = pW
	c6 = pX
	goto fR
fS:
	fJ = 0
	m.StepsLeft = b - 1
	pZ = Fn7828(m, ap, c5, c6, fJ)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		goto fV
	}
	fK = pZ
	goto fT
fU:
	fL = fK
	goto s
eX:
	m.StepsLeft = b - 1
	qd = Fn7835(m, c8)
	a = m.M
	b = m.StepsLeft
	qe = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bv = qe
	B = qd
	goto eY
eZ:
	c9 = 0
	qg = m.G1
	if qg == 2 {
		goto fW
	}
	da = bv
	bx = aC
	db = c9
	fM = c9
fX:
	qp = m.G1
	if qp == 2 {
		goto fY
	}
	dc = c9
fZ:
	qw = m.G1
	if qw == 0 {
		goto f0
	}
	by = fM
f1:
	qy = m.G1
	if qy == 0 {
		goto f2
	}
	bz = da
f3:
	qA = m.G1
	fN = 0
	if base.B2i32(qA == fN)|base.B2i32(dc == fN) != 0 {
		goto f4
	}
f5:
	qC = m.G1
	if qC == 0 {
		goto f6
	}
	aq = bz
f7:
	qD = m.G1
	if qD == 0 {
		goto f8
	}
	dd = db
	de = by
f9:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(dc == 1) != 0 {
		goto ga
	}
	fQ = aq
gb:
	qJ = m.G1
	if qJ == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	qT = m.G1
	if qT == 1 {
		g = e
		h = d
		i = v
		j = bv
		k = Z
		l = u
		n = aa
		o = B
		p = G
		q = 30
		goto a
	}
	bB = fV
	goto e0
fW:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 16
	qk = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(bw)))
	qm = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	da = ql
	bx = qm
	db = qo
	fM = qn
	goto fX
u:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = fU
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = fR
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = fT
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = fS
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 16
	fV = 0
	goto t
fY:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	dc = qv
	goto fZ
f0:
	qx = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	by = base.B2i32(qx == 1)
	goto f1
f2:
	if by != 0 {
		aq = da
		goto f7
	}
	qz = *(*int32)(unsafe.Add(a, _consts[23]))
	bz = qz
	goto f3
f4:
	fO = 0
	m.StepsLeft = b - 1
	Fn3887(m, bz, 16844774, fO)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		fR = bz
		fS = db
		fT = by
		fU = fO
		goto u
	}
	goto f5
f6:
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	qE = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	qF = Fn9743(m, aq)
	a = m.M
	b = m.StepsLeft
	dd = qF
	de = qE
	goto f9
ga:
	m.StepsLeft = b - 1
	qH = Fn7417(m, de, aq, dd, bx)
	a = m.M
	b = m.StepsLeft
	fP = 1
	qI = m.G1
	if qI == fP {
		fR = aq
		fS = dd
		fT = de
		fU = fP
		goto u
	}
	fQ = qH
	goto gb
gc:
	fV = fQ
	goto t
e1:
	m.StepsLeft = b - 1
	qV = Fn5968(m, bB)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		g = e
		h = d
		i = v
		j = bB
		k = Z
		l = u
		n = aa
		o = B
		p = G
		q = 31
		goto a
	}
	H = qV
	goto e2
e3:
	tr = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(c+88))) = tr
	qY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ts = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = ts
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = qY<<(uint(bC)%32) | bC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = qZ<<(uint(bC)%32) | bC
	q0 = *(*int32)(unsafe.Add(a, _consts[114]))
	bD = c - -64
	bE = q0
	goto e4
e5:
	q2 = m.G1
	if q2 == 2 {
		goto gd
	}
	bF = 3
	dg = bD
	dh = bE
ge:
	ra = m.G1
	rb = m.G1
	if rb == 2 {
		goto gf
	}
	fW = 0
gg:
	if base.B2i32(ra == 0)|base.B2i32(fW == 0) != 0 {
		goto gh
	}
	fY = bF
gi:
	rk = m.G1
	if rk == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ru = m.G1
	if ru == 1 {
		g = e
		h = d
		i = v
		j = bD
		k = bE
		l = u
		n = H
		o = B
		p = G
		q = 32
		goto a
	}
	S = fZ
	goto e6
gd:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 12
	q6 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(df)))
	q8 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bF = q7
	dg = q8
	dh = q9
	goto ge
gk:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = fX
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bF
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dh
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 12
	fZ = 0
	goto v
gf:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 4
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	fW = rh
	goto gg
gh:
	fX = 0
	m.StepsLeft = b - 1
	ri = Fn5977(m, bF, dg, dh, fX)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		goto gk
	}
	fY = ri
	goto gi
gj:
	fZ = fY
	goto v
e7:
	ar = bD
	goto e8
e9:
	f0 = rv
	goto fa
fb:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(f == 33) != 0 {
		goto gl
	}
	f1 = ar
gm:
	f2 = f1
	goto fc
gl:
	m.StepsLeft = b - 1
	ry = Fn5968(m, S)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		g = e
		h = d
		i = v
		j = ar
		k = S
		l = u
		n = H
		o = B
		p = G
		q = 33
		goto a
	}
	f1 = ry
	goto gm
fd:
	f3 = 12
	rB = *(*int32)(unsafe.Add(a, uint32(v+f3)))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(rB*f3)+uint32(_consts[98]))))
	bG = rC
	goto fe
ff:
	switch bG {
	case 0:
		goto gn
	case 1:
		goto gp
	default:
		gv = e
		gw = d
		gx = v
		dC = bG
		gy = S
		gz = u
		gA = H
		gB = B
		gC = G
		goto a0
	}
w:
	bH = f7
	bI = f6
	goto fg
gp:
	f5 = *(*int32)(unsafe.Add(a, _consts[123]))
	if f5 != 0 {
		bJ = f5
		T = G
		goto q
	}
	f6 = 18737944
	f7 = 16871117
	goto w
gn:
	f4 = *(*int32)(unsafe.Add(a, _consts[124]))
	if f4 != 0 {
		bJ = f4
		T = G
		goto q
	}
	f6 = 18737940
	f7 = 16793846
	goto w
fh:
	m.StepsLeft = b - 1
	rF = Fn7829(m, bH, 7)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		g = e
		h = d
		i = v
		j = bH
		k = S
		l = u
		n = H
		o = B
		p = bI
		q = 34
		goto a
	}
	dj = rF
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dj
	goto fk
fl:
	m.StepsLeft = b - 1
	rJ = Fn7835(m, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	rK = *(*int32)(unsafe.Add(a, _consts[125]))
	bK = c - -64
	bL = rK
	goto fm
fn:
	rM = m.G1
	if rM == 2 {
		goto gq
	}
	bM = 4
	dl = bK
	dm = bL
gr:
	rU = m.G1
	rV = m.G1
	if rV == 2 {
		goto gs
	}
	f8 = 0
gt:
	if base.B2i32(rU == 0)|base.B2i32(f8 == 0) != 0 {
		goto gu
	}
	ga = bM
gv:
	r4 = m.G1
	if r4 == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	se = m.G1
	if se == 1 {
		g = e
		h = d
		i = v
		j = bK
		k = bL
		l = u
		n = H
		o = B
		p = T
		q = 35
		goto a
	}
	U = gb
	goto fo
gq:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 12
	rQ = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rR = *(*int32)(unsafe.Add(a, uint32(dk)))
	rS = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	rT = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bM = rR
	dl = rS
	dm = rT
	goto gr
gx:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = f9
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bM
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = dm
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 12
	gb = 0
	goto x
gs:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	f8 = r1
	goto gt
gu:
	f9 = 0
	m.StepsLeft = b - 1
	r2 = Fn5977(m, bM, dl, dm, f9)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		goto gx
	}
	ga = r2
	goto gv
gw:
	gb = ga
	goto x
fp:
	as = bK
	goto fq
fr:
	gc = sf
	goto fs
ft:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(f == 36) != 0 {
		goto gy
	}
	gd = as
gz:
	do = gd
	goto fu
gy:
	m.StepsLeft = b - 1
	si = Fn5968(m, U)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		g = e
		h = d
		i = v
		j = as
		k = U
		l = u
		n = H
		o = B
		p = T
		q = 36
		goto a
	}
	gd = si
	goto gz
fv:
	m.StepsLeft = b - 1
	sl = Fn2972(m, u, U)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		g = e
		h = d
		i = v
		j = do
		k = U
		l = u
		n = H
		o = B
		p = T
		q = 37
		goto a
	}
	dp = sl
	goto fw
fx:
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if dq != 0 {
		v = dq
		c0 = dp
		Z = U
		aa = H
		bt = B
		G = T
		goto eS
	}
	ge = dq
	goto fy
aD:
	ay = gf
	goto aE
aF:
	gg = so
	goto aG
aH:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(f == 38) != 0 {
		goto gA
	}
	gh = ay
gB:
	gi = gh
	goto aI
gA:
	m.StepsLeft = b - 1
	sr = Fn5968(m, u)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		g = e
		h = d
		i = ay
		j = at
		k = au
		l = u
		n = av
		o = aw
		p = ax
		q = 38
		goto a
	}
	gh = sr
	goto gB
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d+484))))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	if gj != 0 {
		goto gC
	}
	gk = 0
gD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gk
	az = c + 32
	dr = gj
	goto aK
gC:
	gk = 6
	goto gD
aL:
	sv = m.G1
	if sv == 2 {
		goto gE
	}
	bN = 7
	dt = az
	du = e
gF:
	sD = m.G1
	sE = m.G1
	if sE == 2 {
		goto gG
	}
	gl = 0
gH:
	if base.B2i32(sD == 0)|base.B2i32(gl == 0) != 0 {
		goto gI
	}
	gn = bN
gJ:
	sN = m.G1
	if sN == 0 {
		goto gK
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sX = m.G1
	if sX == 1 {
		g = e
		h = az
		i = dr
		j = at
		k = au
		l = u
		n = av
		o = aw
		p = ax
		q = 39
		goto a
	}
	aA = gp
	goto aM
gE:
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy - 12
	sz = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(sz)))
	sA = *(*int32)(unsafe.Add(a, uint32(ds)))
	sB = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	bN = sA
	dt = sB
	du = sC
	goto gF
gL:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = gm
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bN
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = du
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 12
	gp = 0
	goto y
gG:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 4
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	gl = sK
	goto gH
gI:
	gm = 0
	m.StepsLeft = b - 1
	sL = Fn5977(m, bN, dt, du, gm)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		goto gL
	}
	gn = sL
	goto gJ
gK:
	gp = gn
	goto y
aN:
	aB = e
	goto aO
aP:
	gq = sY
	goto aQ
aR:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(f == 40) != 0 {
		goto gM
	}
	gr = aB
gN:
	gs = gr
	goto aS
gM:
	m.StepsLeft = b - 1
	s1 = Fn5968(m, aA)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		g = aB
		h = az
		i = aA
		j = at
		k = au
		l = u
		n = av
		o = aw
		p = ax
		q = 40
		goto a
	}
	gr = s1
	goto gN
aT:
	m.G0 = c + 96
	m.StepsLeft = b
	return aA
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	s5 = *(*int32)(unsafe.Add(a, _consts[126]))
	bP = s5
	bQ = c + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3887(m, bP, 16784369, bQ)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		g = bP
		h = bQ
		i = dw
		j = bO
		k = dx
		l = dy
		n = dz
		o = dA
		p = dB
		q = 41
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	ta = *(*int32)(unsafe.Add(a, _consts[126]))
	dD = ta
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3887(m, dD, 16784369, c)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		g = dD
		h = gw
		i = gx
		j = dC
		k = gy
		l = gz
		n = gA
		o = gB
		p = gC
		q = 42
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e7, e8, e9, fa, fb, G, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, K, c, d, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, B, fv, fw, fx int32
	var fy, fz, fA, fB, f, fC, cF, cG, cH, ao, cI, cJ, cK, cL, cM, bU int32
	var bV, bW, O, bX, P, bY, bZ, b0, b1, b2, fD, cN, fE, cO, aZ, aA int32
	var a0, fF, fG, cP, Q, R, S, T, U, V, W, X, cQ, A, cR, cS int32
	var fH, cT, fI, a1, C, D, fJ, cU, cV, fK, fL, a2, fM, a3, fN, b3 int32
	var fO, fP, a4, fQ, aF, fR, cW, fS, cX, fT, fU, a5, fV, fW, a6, fX int32
	var cY, fY, fZ, a7, f0, cZ, b4, f1, c0, f2, f3, a8, f4, f5, a9, f6 int32
	var c1, f7, f8, ba, f9, c2, b5, ga, c3, gb, gc, bb, gd, ge, bc, gf int32
	var c4, gg, gh, bd, gi, c5, b6, gj, c6, gk, gl, be, gm, gn, bf, gp int32
	var c7, gq, gr, bg, gs, c8, b7, gt, c9, gu, gv, bh, gw, gx, bi, gy int32
	var da, gz, gA, bj, gB, db, b8, gC, dc, gD, gE, bk, gF, gG, bl, gH int32
	var dd, gI, gJ, bm, gK, de, aE, gL, bn, df, dg, dh, di, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, gM, dj, bo, dk, dl, bp, bq, gN int32
	var br, gO, dm, gP, gQ, bs, gR, bt, gS, dn, gT, gU, bu, gV, bv, gW int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, am, dx, dy, ac, dz, dA, dB int32
	var dC, dD, dE, gX, aC, gY, b9, dF, dG, dH, ap, dI, dJ, ad, ae, af int32
	var ab, ag, ah, ai, aj, ak, dK, F, dL, gZ, dM, g0, ca, H, g1, g2 int32
	var g3, bw, g4, aR, g5, dN, g6, dO, g7, g8, bx, g9, dP, dQ, ha, by int32
	var hb, aS, hc, dR, hd, dS, he, hf, bz, hg, dT, dU, hh, hi, aT, hj int32
	var dV, hk, dW, hl, hm, bA, hn, dX, cb, ho, aU, hp, dY, hq, dZ, hr int32
	var hs, bB, ht, d0, d1, cc, hu, d2, hv, hw, bC, hx, d3, d4, cd, hy int32
	var d5, hz, hA, bD, hB, d6, d7, ce, hC, d8, hD, hE, bE, hF, d9, aV int32
	var hG, bF, ea, bG, bH, hH, eb, bI, ec, cf, cg, ch, hI, hJ, hK, bJ int32
	var hL, ed, ee, ef, eg, eh, ei, al, aq, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, hM, aD, hN, et, eu, ev, ew, ex, aB, ey, ez, ar, as int32
	var at, au, av, aw, ax, ay, an, az, eA, E, eB, hO, eC, hP, ci, N int32
	var hQ, hR, hS, bK, hT, aW, hU, eD, hV, eE, hW, hX, bL, hY, eF, cj int32
	var hZ, aX, h0, eG, h1, eH, h2, h3, bM, h4, eI, ck, h5, aY, h6, eJ int32
	var h7, eK, h8, h9, bN, ia, eL, eM, cl, ib, eN, ic, id, bO, ie, eO int32
	var eP, cm, ig, eQ, ih, ii, bP, ij, eR, eS, cn, ik, eT, il, im, bQ int32
	var in, eU, eV, co, io, eW, ip, iq, bR, ir, eX, bS, is, bT, eY, eZ int32
	var e0, it, e1, cp, iu, e2, e, iv, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, iw, ix, iy, iz, iA, iB, I int32
	var iC, iD, iE int32
	var e3, iF, iG, Y, Z, e4, e5, e6, L, J, y, z int64
	aa = 0
	e3 = 0
	e7 = m.G1
	if e7 == 2 {
		goto f
	}
	K = l0
	c = l1
	d = l2
	cq = l3
	cr = aa
	cs = aa
	ct = aa
	cu = aa
	cv = aa
	cw = aa
	cx = aa
	cy = aa
	cz = aa
	cA = aa
	cB = aa
	cC = aa
	cD = aa
	cE = aa
	B = aa
	Y = e3
	Z = e3
g:
	fv = m.G1
	if fv == 2 {
		goto h
	}
	f = aa
i:
	fC = m.G1
	if fC == 0 {
		goto j
	}
	cH = cq
	ao = cw
	cI = cx
	cJ = cz
k:
	cK = cH
	cL = cr
	cM = cs
	bU = ct
	bV = cu
	bW = cv
	O = cI
	bX = cy
	P = cJ
	bY = cA
	bZ = cB
	b0 = cC
	b1 = cD
	b2 = cE
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto m
	}
	aZ = cK
	aA = cL
	a0 = cM
n:
	fF = m.G1
	if fF == 0 {
		goto o
	}
	cP = aA
	Q = bU
	R = bV
	S = bX
	T = bY
	U = bZ
	V = b0
	W = b1
	X = b2
p:
	cQ = aZ
	A = cP
	cR = a0
	cS = bW
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if fH == 0 {
		goto r
	}
	a1 = cQ
	C = cR
	D = cS
s:
	fJ = m.G1
	cU = 0
	if base.B2i32(fJ == cU)|base.B2i32(f == cU) != 0 {
		goto t
	}
	a2 = a1
u:
	fM = m.G1
	if fM == 0 {
		goto v
	}
	a3 = a2
w:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	a4 = a3
y:
	fQ = m.G1
	if fQ == 0 {
		goto z
	}
	aF = a4
A:
	fR = m.G1
	if aF != 0 {
		goto B
	}
	cW = 1
C:
	if cW == 0 {
		aE = aF
		goto c
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	a5 = aF
E:
	fV = m.G1
	if fV == 0 {
		goto F
	}
	a6 = a5
G:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	a7 = a6
I:
	f0 = m.G1
	if f0 == 0 {
		goto J
	}
	b4 = a7
K:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a8 = b4
M:
	f4 = m.G1
	if f4 == 0 {
		goto N
	}
	a9 = a8
O:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	ba = a9
Q:
	f9 = m.G1
	if f9 == 0 {
		goto R
	}
	b5 = ba
S:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bb = b5
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	bc = bb
W:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	bd = bc
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	b6 = bd
aa:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	be = b6
ac:
	gm = m.G1
	if gm == 0 {
		goto ad
	}
	bf = be
ae:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	bg = bf
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
	b7 = bg
ai:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
	bh = b7
ak:
	gw = m.G1
	if gw == 0 {
		goto al
	}
	bi = bh
am:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
	bj = bi
ao:
	gB = m.G1
	if gB == 0 {
		goto ap
	}
	b8 = bj
aq:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	bk = b8
as:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	bl = bk
au:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 13) != 0 {
		goto av
	}
	bm = bl
aw:
	gK = m.G1
	if bm != 0 {
		goto ax
	}
	de = 1
ay:
	if de == 0 {
		e = bm
		goto a
	}
	aE = bm
c:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	dg = aE
	dh = A
aA:
	di = dg
	aG = dh
	aH = C
	aI = Q
	aJ = R
	aK = D
	aL = S
	aM = T
	aN = U
	aO = V
	aP = W
	aQ = X
aB:
	gM = m.G1
	if gM == 0 {
		goto aC
	}
	dl = di
	bp = O
	bq = P
aD:
	gN = m.G1
	if gN == 0 {
		goto aE
	}
	br = dl
aF:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 14) != 0 {
		goto aG
	}
	bs = br
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	bt = bs
aJ:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 15) != 0 {
		goto aK
	}
	bu = bt
aL:
	gV = m.G1
	if gV == 0 {
		goto aM
	}
	do = K
	dp = bu
	dq = aJ
	dr = aL
aN:
	ds = do
	dt = dp
	du = aG
	dv = aH
	dw = aI
	am = dq
	dx = aK
	dy = bp
	ac = dr
	dz = bq
	dA = aM
	dB = aN
	dC = aO
	dD = aP
	dE = aQ
	e4 = Y
	e5 = Z
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = m.G1
	if gX == 0 {
		goto aP
	}
	ap = ds
	dI = dt
	dJ = du
	ad = dw
	ae = dx
	af = dy
	ab = dz
	ag = dA
	ah = dB
	ai = dC
	aj = dD
	ak = dE
	L = e4
	J = e5
aQ:
	dK = dI
	F = dJ
	dL = dv
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = m.G1
	if gZ == 0 {
		goto aS
	}
	ca = dK
	H = dL
aT:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
	bw = ca
aV:
	g4 = m.G1
	if g4 == 0 {
		goto aW
	}
	aR = bw
aX:
	g5 = m.G1
	if aR != 0 {
		goto aY
	}
	dN = 1
aZ:
	if dN != 0 {
		goto a0
	}
	dQ = aR
a1:
	ha = m.G1
	if ha != 0 {
		goto a2
	}
	by = base.B2i32(L != 0)
a3:
	hb = m.G1
	if hb == 0 {
		goto a4
	}
	aS = by
a5:
	hc = m.G1
	if aS != 0 {
		goto a6
	}
	dR = 1
a7:
	if dR != 0 {
		goto a8
	}
	dU = aS
a9:
	hh = m.G1
	if hh == 0 {
		goto ba
	}
	aT = dU
bb:
	hj = m.G1
	if aT != 0 {
		goto bc
	}
	dV = 1
bd:
	if dV != 0 {
		goto be
	}
	cb = aT
bf:
	ho = m.G1
	if ho == 0 {
		goto bg
	}
	aU = cb
bh:
	hp = m.G1
	if aU != 0 {
		goto bi
	}
	dY = 1
bj:
	if dY != 0 {
		goto bk
	}
	cc = aU
bl:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 21) != 0 {
		goto bm
	}
	bC = cc
bn:
	hx = m.G1
	if hx == 0 {
		goto bo
	}
	d4 = bC
bp:
	cd = d4
bq:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 22) != 0 {
		goto br
	}
	bD = cd
bs:
	hB = m.G1
	if hB == 0 {
		goto bt
	}
	d7 = bD
bu:
	ce = d7
bv:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(f == 23) != 0 {
		goto bw
	}
	bE = ce
bx:
	hF = m.G1
	if bE != 0 {
		goto by
	}
	d9 = 1
bz:
	if d9 == 0 {
		e = bE
		goto a
	}
	aV = bE
d:
	hG = m.G1
	if hG == 0 {
		goto bA
	}
	bG = aV
	bH = F
bB:
	hH = m.G1
	if hH == 0 {
		goto bC
	}
	cf = ap
	cg = am
	ch = ac
bD:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 24) != 0 {
		goto bE
	}
	bJ = bG
bF:
	hL = m.G1
	if hL == 0 {
		goto bG
	}
	ed = ad
	ee = cg
bH:
	ef = cf
	eg = bJ
	eh = bH
	ei = H
	al = ed
	aq = ee
	ej = ae
	ek = af
	el = ch
	em = ab
	en = ag
	eo = ah
	ep = ai
	eq = aj
	er = ak
	es = B
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto bJ
	}
	aB = ef
	ey = eg
	ez = eh
	ar = ej
	as = ek
	at = el
	au = em
	av = en
	aw = eo
	ax = ep
	ay = eq
	an = er
	az = es
bK:
	eA = ey
	E = ez
	eB = ei
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto bM
	}
	ci = eA
	N = eB
bN:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 25) != 0 {
		goto bO
	}
	bK = ci
bP:
	hT = m.G1
	if hT == 0 {
		goto bQ
	}
	aW = bK
bR:
	hU = m.G1
	if aW != 0 {
		goto bS
	}
	eD = 1
bT:
	if eD != 0 {
		goto bU
	}
	cj = aW
bV:
	hZ = m.G1
	if hZ == 0 {
		goto bW
	}
	aX = cj
bX:
	h0 = m.G1
	if aX != 0 {
		goto bY
	}
	eG = 1
bZ:
	if eG != 0 {
		goto b0
	}
	ck = aX
b1:
	h5 = m.G1
	if h5 == 0 {
		goto b2
	}
	aY = ck
b3:
	h6 = m.G1
	if aY != 0 {
		goto b4
	}
	eJ = 1
b5:
	if eJ != 0 {
		goto b6
	}
	cl = aY
b7:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 29) != 0 {
		goto b8
	}
	bO = cl
b9:
	ie = m.G1
	if ie == 0 {
		goto ca
	}
	eP = bO
cb:
	cm = eP
cc:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 30) != 0 {
		goto cd
	}
	bP = cm
ce:
	ij = m.G1
	if ij == 0 {
		goto cf
	}
	eS = bP
cg:
	cn = eS
ch:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 31) != 0 {
		goto ci
	}
	bQ = cn
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	eV = bQ
cl:
	co = eV
cm:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 32) != 0 {
		goto cn
	}
	bR = co
co:
	ir = m.G1
	if bR != 0 {
		goto cp
	}
	eX = 1
cq:
	if eX == 0 {
		e = bR
		goto a
	}
	bS = bR
e:
	is = m.G1
	if is == 0 {
		goto cr
	}
	eZ = bS
	e0 = E
cs:
	it = m.G1
	if it == 0 {
		goto ct
	}
	e2 = eZ
cu:
	e = e2
a:
	iv = m.G1
	if iv == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 92
	fb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(G)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+56))
	fq = *(*int32)(unsafe.Add(a, uint32(G)+60))
	fr = *(*int32)(unsafe.Add(a, uint32(G)+64))
	fs = *(*int32)(unsafe.Add(a, uint32(G)+68))
	iF = *(*int64)(unsafe.Add(a, uint32(G)+72))
	iG = *(*int64)(unsafe.Add(a, uint32(G)+80))
	ft = *(*int32)(unsafe.Add(a, uint32(G)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	K = fc
	c = fu
	d = fd
	cq = fe
	cr = ff
	cs = fg
	ct = fh
	cu = fi
	cv = fj
	cw = fk
	cx = fl
	cy = fm
	cz = fn
	cA = fo
	cB = fp
	cC = fq
	cD = fr
	cE = fs
	B = ft
	Y = iF
	Z = iG
	goto g
b:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = x
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = v
	*(*int64)(unsafe.Add(a, uint32(I)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(I)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = w
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 92
	m.StepsLeft = b
	return 0
h:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	f = fB
	goto i
j:
	cF = m.G0
	cG = cF - 16
	m.G0 = cG
	cH = cF
	ao = cG
	cI = 0
	cJ = 18103528
	goto k
m:
	cN = O * 20
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[127])))
	cO = fE & 7
	aZ = cO
	aA = cN
	a0 = base.B2i32(cO == 0)
	goto n
o:
	if a0 != 0 {
		di = aZ
		aG = aA
		aH = a0
		aI = bU
		aJ = bV
		aK = bW
		aL = bX
		aM = bY
		aN = bZ
		aO = b0
		aP = b1
		aQ = b2
		goto aB
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[128])))
	cP = 0
	Q = aA + 18103536
	R = fG
	S = aZ << 2
	T = aA + 18103548
	U = aA + 18103544
	V = aA + 18103540
	W = aA + 18103532
	X = aA + 18103528
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = R
	cT = A + P
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	a1 = ao + 12
	C = fI
	D = cT
	goto s
t:
	cV = 1
	m.StepsLeft = b - 1
	fK = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, a1, cV, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cV {
		g = K
		h = a1
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 0
		goto b
	}
	a2 = fK
	goto u
v:
	if a2 != 0 {
		e = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	a3 = ao + 12
	goto w
x:
	b3 = 1
	m.StepsLeft = b - 1
	fO = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, a3, b3, d)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == b3 {
		g = K
		h = a3
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = b3
		goto b
	}
	a4 = fO
	goto y
z:
	if a4 != 0 {
		e = a4
		goto a
	}
	aF = base.B2i32(A == 0)
	goto A
B:
	cW = fR
	goto C
D:
	cX = 1
	m.StepsLeft = b - 1
	fT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, X, cX, d)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cX {
		g = K
		h = aF
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 2
		goto b
	}
	a5 = fT
	goto E
F:
	if a5 != 0 {
		e = a5
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	a6 = fW
	goto G
H:
	cY = 1
	m.StepsLeft = b - 1
	fY = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a6, D, cY, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cY {
		g = K
		h = a6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 3
		goto b
	}
	a7 = fY
	goto I
J:
	if a7 != 0 {
		e = a7
		goto a
	}
	cZ = base.B2i32(A == 4)
	if A == 4 {
		aE = cZ
		goto c
	}
	b4 = cZ
	goto K
L:
	c0 = 1
	m.StepsLeft = b - 1
	f2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, W, c0, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == c0 {
		g = K
		h = b4
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 4
		goto b
	}
	a8 = f2
	goto M
N:
	if a8 != 0 {
		e = a8
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	a9 = f5
	goto O
P:
	c1 = 1
	m.StepsLeft = b - 1
	f7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, D, c1, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == c1 {
		g = K
		h = a9
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 5
		goto b
	}
	ba = f7
	goto Q
R:
	if ba != 0 {
		e = ba
		goto a
	}
	c2 = base.B2i32(A == 8)
	if A == 8 {
		aE = c2
		goto c
	}
	b5 = c2
	goto S
T:
	c3 = 1
	m.StepsLeft = b - 1
	gb = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, Q, c3, d)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == c3 {
		g = K
		h = b5
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 6
		goto b
	}
	bb = gb
	goto U
V:
	if bb != 0 {
		e = bb
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	bc = ge
	goto W
X:
	c4 = 1
	m.StepsLeft = b - 1
	gg = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, D, c4, d)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == c4 {
		g = K
		h = bc
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 7
		goto b
	}
	bd = gg
	goto Y
Z:
	if bd != 0 {
		e = bd
		goto a
	}
	c5 = base.B2i32(A == 12)
	if A == 12 {
		aE = c5
		goto c
	}
	b6 = c5
	goto aa
ab:
	c6 = 1
	m.StepsLeft = b - 1
	gk = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, V, c6, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == c6 {
		g = K
		h = b6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 8
		goto b
	}
	be = gk
	goto ac
ad:
	if be != 0 {
		e = be
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = gn
	goto ae
af:
	c7 = 1
	m.StepsLeft = b - 1
	gq = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bf, D, c7, d)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == c7 {
		g = K
		h = bf
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 9
		goto b
	}
	bg = gq
	goto ag
ah:
	if bg != 0 {
		e = bg
		goto a
	}
	c8 = base.B2i32(A == 16)
	if A == 16 {
		aE = c8
		goto c
	}
	b7 = c8
	goto ai
aj:
	c9 = 1
	m.StepsLeft = b - 1
	gu = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, U, c9, d)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == c9 {
		g = K
		h = b7
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 10
		goto b
	}
	bh = gu
	goto ak
al:
	if bh != 0 {
		e = bh
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(U)))
	bi = gx
	goto am
an:
	da = 1
	m.StepsLeft = b - 1
	gz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bi, D, da, d)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == da {
		g = K
		h = bi
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 11
		goto b
	}
	bj = gz
	goto ao
ap:
	if bj != 0 {
		e = bj
		goto a
	}
	db = base.B2i32(A == 20)
	if A == 20 {
		aE = db
		goto c
	}
	b8 = db
	goto aq
ar:
	dc = 1
	m.StepsLeft = b - 1
	gD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, T, dc, d)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dc {
		g = K
		h = b8
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 12
		goto b
	}
	bk = gD
	goto as
at:
	if bk != 0 {
		e = bk
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(T)))
	bl = gG
	goto au
av:
	dd = 1
	m.StepsLeft = b - 1
	gI = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, D, dd, d)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == dd {
		g = K
		h = bl
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		w = B
		y = Y
		z = Z
		x = 13
		goto b
	}
	bm = gI
	goto aw
ax:
	de = gK
	goto ay
az:
	bn = A + 4
	df = base.B2i32(S != bn)
	if S != bn {
		cQ = df
		A = bn
		cR = C
		cS = D
		goto q
	}
	dg = df
	dh = bn
	goto aA
aC:
	dj = P + 20
	bo = O + 1
	dk = base.B2i32(bo != 1470)
	if bo != 1470 {
		cK = dk
		cL = aG
		cM = aH
		bU = aI
		bV = aJ
		bW = aK
		O = bo
		bX = aL
		P = dj
		bY = aM
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto l
	}
	dl = dk
	bp = bo
	bq = dj
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 105
	br = ao + 12
	goto aF
aG:
	dm = 1
	m.StepsLeft = b - 1
	gP = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 73, br, dm, d)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dm {
		g = K
		h = br
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		w = B
		y = Y
		z = Z
		x = 14
		goto b
	}
	bs = gP
	goto aH
aI:
	if bs != 0 {
		e = bs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 73
	bt = ao + 12
	goto aJ
aK:
	dn = 1
	m.StepsLeft = b - 1
	gT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 105, bt, dn, d)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == dn {
		g = K
		h = bt
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		w = B
		y = Y
		z = Z
		x = 15
		goto b
	}
	bu = gT
	goto aL
aM:
	if bu != 0 {
		e = bu
		goto a
	}
	bv = 0
	gW = base.B2i32(K&1073741824 == bv)
	if K&1073741824 == bv {
		e = bv
		goto a
	}
	do = gW
	dp = bv
	dq = 18132956
	dr = 0
	goto aN
aP:
	aC = ac * 24
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[129])))
	b9 = gY & 7
	dF = 1
	if uint32(dF) < uint32(b9) {
		goto cw
	}
	dG = dF
cx:
	dH = ac & 536870911
	e6 = int64(1) << (uint(base.I64_extend_i32_u(dH)) % 64)
	ap = aC + 18132968
	dI = b9
	dJ = 0
	ad = aC + 18132964
	ae = aC + 18132944
	af = base.B2i32(dH == 6)
	ab = dG << 2
	ag = aC + 18132976
	ah = aC + 18132980
	ai = aC + 18132972
	aj = aC + 18132960
	ak = aC + 18132956
	L = e6 & 540431957423390527
	J = e6 & 36028794880032896
	goto aQ
cw:
	dG = b9
	goto cx
aS:
	dM = F + am
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ca = dM
	H = g0
	goto aT
aU:
	m.StepsLeft = b - 1
	g2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ae, 2, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = ap
		h = ca
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 16
		goto b
	}
	bw = g2
	goto aV
aW:
	if bw != 0 {
		e = bw
		goto a
	}
	aR = base.B2i32(F == 0)
	goto aX
aY:
	dN = g5
	goto aZ
a0:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 17) != 0 {
		goto cy
	}
	bx = aR
cz:
	g9 = m.G1
	if bx != 0 {
		goto cA
	}
	dP = 1
cB:
	if dP == 0 {
		e = bx
		goto a
	}
	dQ = bx
	goto a1
cy:
	dO = 1
	m.StepsLeft = b - 1
	g7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ak, dO, d)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == dO {
		g = ap
		h = aR
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 17
		goto b
	}
	bx = g7
	goto cz
cA:
	dP = g9
	goto cB
a2:
	by = dQ
	goto a3
a4:
	if by != 0 {
		aV = by
		goto d
	}
	aS = base.B2i32(F == 4)
	goto a5
a6:
	dR = hc
	goto a7
a8:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 18) != 0 {
		goto cC
	}
	bz = aS
cD:
	hg = m.G1
	if bz != 0 {
		goto cE
	}
	dT = 1
cF:
	if dT == 0 {
		e = bz
		goto a
	}
	dU = bz
	goto a9
cC:
	dS = 1
	m.StepsLeft = b - 1
	he = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, aj, dS, d)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dS {
		g = ap
		h = aS
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 18
		goto b
	}
	bz = he
	goto cD
cE:
	dT = hg
	goto cF
ba:
	hi = base.B2i32(J != 0)
	if J != 0 {
		aV = hi
		goto d
	}
	aT = base.B2i32(F == 8)
	goto bb
bc:
	dV = hj
	goto bd
be:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 19) != 0 {
		goto cG
	}
	bA = aT
cH:
	hn = m.G1
	if bA != 0 {
		goto cI
	}
	dX = 1
cJ:
	if dX == 0 {
		e = bA
		goto a
	}
	cb = bA
	goto bf
cG:
	dW = 1
	m.StepsLeft = b - 1
	hl = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ad, dW, d)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == dW {
		g = ap
		h = aT
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 19
		goto b
	}
	bA = hl
	goto cH
cI:
	dX = hn
	goto cJ
bg:
	if af != 0 {
		aV = cb
		goto d
	}
	aU = base.B2i32(F == 12)
	goto bh
bi:
	dY = hp
	goto bj
bk:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 20) != 0 {
		goto cK
	}
	bB = aU
cL:
	ht = m.G1
	if ht == 0 {
		goto cM
	}
	d1 = bB
cN:
	cc = d1
	goto bl
cK:
	dZ = 1
	m.StepsLeft = b - 1
	hr = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ap, dZ, d)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == dZ {
		g = ap
		h = aU
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 20
		goto b
	}
	bB = hr
	goto cL
cM:
	if bB != 0 {
		e = bB
		goto a
	}
	d0 = base.B2i32(F == 16)
	if F == 16 {
		cd = d0
		goto bq
	}
	d1 = d0
	goto cN
bm:
	d2 = 1
	m.StepsLeft = b - 1
	hv = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ai, d2, d)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == d2 {
		g = ap
		h = cc
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 21
		goto b
	}
	bC = hv
	goto bn
bo:
	if bC != 0 {
		e = bC
		goto a
	}
	d3 = base.B2i32(F == 20)
	if F == 20 {
		ce = d3
		goto bv
	}
	d4 = d3
	goto bp
br:
	d5 = 1
	m.StepsLeft = b - 1
	hz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ag, d5, d)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == d5 {
		g = ap
		h = cd
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 22
		goto b
	}
	bD = hz
	goto bs
bt:
	if bD != 0 {
		e = bD
		goto a
	}
	d6 = base.B2i32(F == 24)
	if F == 24 {
		aV = d6
		goto d
	}
	d7 = d6
	goto bu
bw:
	d8 = 1
	m.StepsLeft = b - 1
	hD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ah, d8, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == d8 {
		g = ap
		h = ce
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 23
		goto b
	}
	bE = hD
	goto bx
by:
	d9 = hF
	goto bz
bA:
	bF = F + 4
	ea = base.B2i32(ab != bF)
	if ab != bF {
		dK = ea
		F = bF
		dL = H
		goto aR
	}
	bG = ea
	bH = bF
	goto bB
bC:
	eb = am + 24
	bI = ac + 1
	ec = base.B2i32(bI != 58)
	if bI != 58 {
		ds = ec
		dt = bG
		du = bH
		dv = H
		dw = ad
		am = eb
		dx = ae
		dy = af
		ac = bI
		dz = ab
		dA = ag
		dB = ah
		dC = ai
		dD = aj
		dE = ak
		e4 = L
		e5 = J
		goto aO
	}
	cf = ec
	cg = eb
	ch = bI
	goto bD
bE:
	m.StepsLeft = b - 1
	hJ = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 304, 18134336, 2, d)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = cf
		h = bG
		i = bH
		j = H
		k = ad
		l = cg
		n = ae
		o = af
		p = ch
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = B
		y = L
		z = J
		x = 24
		goto b
	}
	bJ = hJ
	goto bF
bG:
	if bJ != 0 {
		e = bJ
		goto a
	}
	ed = 0
	ee = 18134384
	goto bH
bJ:
	aD = al * 28
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[130])))
	et = hN & 7
	eu = 1
	if uint32(eu) < uint32(et) {
		goto cO
	}
	ev = eu
cP:
	ew = 5
	ex = al & 13
	aB = aD + 18134400
	ey = ex
	ez = 0
	ar = aD + 18134368
	as = aD + 18134388
	at = ex - ew
	au = al&1073741823 - ew
	av = aD + 18134408
	aw = aD + 18134404
	ax = aD + 18134396
	ay = aD + 18134384
	an = ev << 2
	az = aD + 18134392
	goto bK
cO:
	ev = et
	goto cP
bM:
	eC = E + aq
	hP = *(*int32)(unsafe.Add(a, uint32(eC)))
	ci = eC
	N = hP
	goto bN
bO:
	m.StepsLeft = b - 1
	hR = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ar, 3, d)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		g = aB
		h = ci
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 25
		goto b
	}
	bK = hR
	goto bP
bQ:
	if bK != 0 {
		e = bK
		goto a
	}
	aW = base.B2i32(E == 0)
	goto bR
bS:
	eD = hU
	goto bT
bU:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 26) != 0 {
		goto cQ
	}
	bL = aW
cR:
	hY = m.G1
	if bL != 0 {
		goto cS
	}
	eF = 1
cT:
	if eF == 0 {
		e = bL
		goto a
	}
	cj = bL
	goto bV
cQ:
	eE = 1
	m.StepsLeft = b - 1
	hW = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ay, eE, d)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == eE {
		g = aB
		h = aW
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 26
		goto b
	}
	bL = hW
	goto cR
cS:
	eF = hY
	goto cT
bW:
	switch au {
	case 0, 3:
	default:
		bS = cj
		goto e
	}
	aX = base.B2i32(E == 4)
	goto bX
bY:
	eG = h0
	goto bZ
b0:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 27) != 0 {
		goto cU
	}
	bM = aX
cV:
	h4 = m.G1
	if bM != 0 {
		goto cW
	}
	eI = 1
cX:
	if eI == 0 {
		e = bM
		goto a
	}
	ck = bM
	goto b1
cU:
	eH = 1
	m.StepsLeft = b - 1
	h2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, as, eH, d)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == eH {
		g = aB
		h = aX
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 27
		goto b
	}
	bM = h2
	goto cV
cW:
	eI = h4
	goto cX
b2:
	switch at {
	case 0, 3:
		bS = ck
		goto e
	default:
	}
	aY = base.B2i32(E == 8)
	goto b3
b4:
	eJ = h6
	goto b5
b6:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 28) != 0 {
		goto cY
	}
	bN = aY
cZ:
	ia = m.G1
	if ia == 0 {
		goto c0
	}
	eM = bN
c1:
	cl = eM
	goto b7
cY:
	eK = 1
	m.StepsLeft = b - 1
	h8 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, az, eK, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == eK {
		g = aB
		h = aY
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 28
		goto b
	}
	bN = h8
	goto cZ
c0:
	if bN != 0 {
		e = bN
		goto a
	}
	eL = base.B2i32(E == 12)
	if E == 12 {
		cm = eL
		goto cc
	}
	eM = eL
	goto c1
b8:
	eN = 1
	m.StepsLeft = b - 1
	ic = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ax, eN, d)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == eN {
		g = aB
		h = cl
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 29
		goto b
	}
	bO = ic
	goto b9
ca:
	if bO != 0 {
		e = bO
		goto a
	}
	eO = base.B2i32(E == 16)
	if E == 16 {
		cn = eO
		goto ch
	}
	eP = eO
	goto cb
cd:
	eQ = 1
	m.StepsLeft = b - 1
	ih = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aB, eQ, d)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == eQ {
		g = aB
		h = cm
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 30
		goto b
	}
	bP = ih
	goto ce
cf:
	if bP != 0 {
		e = bP
		goto a
	}
	eR = base.B2i32(E == 20)
	if E == 20 {
		co = eR
		goto cm
	}
	eS = eR
	goto cg
ci:
	eT = 1
	m.StepsLeft = b - 1
	il = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aw, eT, d)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eT {
		g = aB
		h = cn
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 31
		goto b
	}
	bQ = il
	goto cj
ck:
	if bQ != 0 {
		e = bQ
		goto a
	}
	eU = base.B2i32(E == 24)
	if E == 24 {
		bS = eU
		goto e
	}
	eV = eU
	goto cl
cn:
	eW = 1
	m.StepsLeft = b - 1
	ip = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, av, eW, d)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == eW {
		g = aB
		h = co
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		w = az
		y = L
		z = J
		x = 32
		goto b
	}
	bR = ip
	goto co
cp:
	eX = ir
	goto cq
cr:
	bT = E + 4
	eY = base.B2i32(an != bT)
	if an != bT {
		eA = eY
		E = bT
		eB = N
		goto bL
	}
	eZ = eY
	e0 = bT
	goto cs
ct:
	e1 = 0
	cp = al + 1
	iu = base.B2i32(cp != 14)
	if cp != 14 {
		ef = iu
		eg = e1
		eh = e0
		ei = N
		al = cp
		aq = aq + 28
		ej = ar
		ek = as
		el = at
		em = au
		en = av
		eo = aw
		ep = ax
		eq = ay
		er = an
		es = az
		goto bI
	}
	e2 = e1
	goto cu
cv:
	m.G0 = ao + 16
	m.StepsLeft = b
	return e
}
