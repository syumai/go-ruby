package p67

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p57"
	"math"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, hq, hr, hs, ht, hu, E, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, f, aa, d, fr, bS, fs, aA, dx, a8, aB int32
	var aC, a9, ba, bb, aD, hK, hL, hM, hN, hO, hP, hQ, g, hR, ft, fu int32
	var dy, e, hS, fv, bT, hT, hU, hV, hW, hX, bU, hY, hZ, h0, h1, ag int32
	var aE, bc, fw, h2, h3, h4, h5, h6, h7, h8, dz, h9, aF, ia, ib, fx int32
	var fy, fz, bV, bW, ic, dA, fA, id, fB, ie, ig, ih, fC, ii, fD, bX int32
	var bY, ij, ik, dB, il, fE, im, in, fF, fG, fH, fI, io, ip, iq, ir int32
	var is, it, bZ, iu, iv, iw, fJ, ix, c, iy, iz, b0, iA, b1, iB, dC int32
	var iC, bd, dD, iD, dE, be, iE, dF, aG, fK, iF, fL, b2, dG, iG, b3 int32
	var am, Y, U, S, F, G, H, A, I, B, C, iH, iI, fM, iJ, iK int32
	var iL, iM, iN, dH, iO, iP, L, fN, iQ, iR, iS, iT, iU, iV, iW, aH int32
	var iX, dI, iY, iZ, fO, fP, dJ, i0, fQ, i1, i2, fR, i3, i4, aI, i5 int32
	var i6, fS, i7, i8, i9, ja, jb, jc, jd, je, jf, fT, jg, jh, fU, ji int32
	var bf, bg, jj, jk, jl, jm, jn, jo, dK, jp, jq, jr, fV, js, jt, fW int32
	var fX, fY, fZ, dL, dM, ju, bh, jv, jw, jx, jy, jz, bi, jA, jB, jC int32
	var jD, jE, bj, aJ, f0, f1, dN, jF, jG, jH, jI, jJ, jK, jL, b4, jM int32
	var jN, f2, jO, jP, dO, ah, jQ, b5, jR, f3, jS, jT, b6, jU, jV, b7 int32
	var jW, jX, f4, jY, dP, jZ, j0, j1, dQ, dR, dS, j2, f5, j3, j4, j5 int32
	var dT, dU, dV, dW, dX, j6, j7, j8, j9, ka, kb, bk, kc, kd, ke, kf int32
	var kg, b8, kh, ki, b9, kj, kk, kl, ca, km, kn, cb, ko, kp, kq, aK int32
	var f6, kr, cc, ks, kt, ku, kv, f7, ai, kw, f8, K, dY, kx, ky, f9 int32
	var ga, gb, gc, aL, gd, ge, gf, gg, gh, kz, cd, bl, kA, gi, kB, kC int32
	var ce, kD, gj, aM, aN, kE, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, kF, kG, cf, kH, kI, kJ, bm, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, kK, kL, kM, gk, gl, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, kN, kO, cr, cs, kP, kQ, kR, gm, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, kS, kT, ct, kU, kV, kW, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, kX, gn, ew, an, ao, aO, aP, Z int32
	var aQ, aR, aS, aT, aU, aV, kY, kZ, cG, k0, k1, k2, cH, k3, k4, cI int32
	var k5, k6, k7, k8, gp, gq, k9, gr, gs, ex, gt, gu, gv, bn, cJ, gw int32
	var bo, cK, bp, cL, cM, la, lb, cN, cO, cP, bq, cQ, lc, ld, le, cR int32
	var lf, gx, gy, gz, ab, z, V, br, ap, W, aq, ac, ad, P, Q, lg int32
	var cS, lh, cT, li, cU, lj, gA, lk, ll, ey, lm, ez, gB, ln, cV, cW int32
	var gC, gD, gE, cX, bs, lo, lp, cY, ar, lq, lr, ls, aj, lt, ak, cZ int32
	var lu, lv, gF, gG, c0, eA, as, lw, ae, lx, ly, lz, at, bt, c1, bu int32
	var c2, c3, bv, c4, lA, eB, eC, lB, lC, c5, lD, gH, gI, eD, aW, au int32
	var eE, eF, av, eG, lE, c6, aX, aY, aZ, a0, a1, lF, lG, lH, c7, lI int32
	var lJ, af, lK, lL, lM, aw, bw, c8, lN, eH, eI, lO, lP, eJ, lQ, lR int32
	var lS, lT, gJ, lU, gK, gL, gM, gN, eK, c9, da, db, dc, dd, de, df int32
	var lV, eL, lW, lX, gO, eM, gP, gQ, ax, gR, gS, gT, gU, gV, gW, lY int32
	var dg, dh, lZ, gX, l3, l4, di, l5, gY, bx, by, l6, l7, l8, gZ, dj int32
	var dk, bz, l9, g0, g1, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var ma, mb, dl, dm, mc, md, me, g2, g3, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, mf, mg, dn, do, mh, mi, mj, dp, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, mk, ml, dq, mm, mn, mo, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, mp, mq, e9, mr, ms int32
	var mt, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var mu, mv, mw, mx, my, mz, J, mA, mB, mC int32
	var hh, mD, mE, a2, a3, hi, ay, al, mF, az, mG, mH, fa, fb, mI, fc float64
	var fd, hj, mJ, bM, a4, X, bN, fe, ff, hk, N, T, fg, fh, fi, dr float64
	var ds, fj, fk, fl, fm, bO, dt, hl, a5, a6, du, dv, hm, D, bP, mK float64
	var mL, mM, hn, R, a7, dw, fn, fo, fp, fq, bQ, bR, ho, hp, x, y float64
	_ = j3
	O = 0
	hh = float64(0)
	hq = m.G1
	if hq == 2 {
		goto A
	}
	f = l0
	aa = l1
	d = l2
	fr = O
	bS = O
	fs = O
	aA = O
	dx = O
	a8 = O
	aB = O
	aC = O
	a9 = O
	ba = O
	bb = O
	aD = O
	a2 = hh
	a3 = hh
B:
	hK = m.G1
	if hK == 2 {
		goto C
	}
	g = O
D:
	hR = m.G1
	if hR == 0 {
		goto E
	}
	dy = fr
	e = fs
F:
	hS = m.G1
	fv = 0
	if base.B2i32(hS == fv)|base.B2i32(g == fv) != 0 {
		goto G
	}
	c = dx
H:
	iy = m.G1
	if iy == 0 {
		goto I
	}
	b0 = dy
J:
	iA = m.G1
	if iA == 0 {
		goto K
	}
	am = aa
	Y = b0
	U = bS
	S = aA
	F = a8
	G = aB
	H = aC
	A = a9
	I = ba
	B = bb
	C = aD
	ay = a2
	al = a3
L:
	iH = m.G1
	if iH == 0 {
		goto M
	}
N:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
	X = ay
P:
	jt = m.G1
	if jt == 0 {
		goto Q
	}
	dM = am
	ff = al
R:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	kg = m.G1
	if kg != 0 {
		goto U
	}
	hk = float64(2.299161e+06)
V:
	b8 = dM
	N = hk
	T = ff
f:
	kh = m.G1
	if kh == 0 {
		goto W
	}
	b9 = b8
X:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 3) != 0 {
		goto Y
	}
	ca = b9
Z:
	km = m.G1
	if km == 0 {
		goto aa
	}
	cb = ca
ab:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(g == 4) != 0 {
		goto ac
	}
	aK = Y
ad:
	f6 = 1
	kr = m.G1
	if kr != 0 {
		goto ae
	}
	cc = base.B2i32(aK&f6 == 0)
af:
	ks = m.G1
	if cc|ks == 0 {
		ai = aK >> (uint(f6) % 32)
		goto ag
	}
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
	f7 = cc
ai:
	ai = f7
ag:
	kw = m.G1
	if kw == 0 {
		goto aj
	}
	K = aK
	dY = U
ak:
	kx = m.G1
	if kx == 0 {
		goto al
	}
	cd = dY
	bl = S
am:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	ce = cd
ao:
	kD = m.G1
	if ce != 0 {
		goto ap
	}
	gj = 1
aq:
	if gj == 0 {
		cu = f
		cv = ai
		cw = K
		cx = ce
		cy = bl
		cz = F
		cA = G
		cB = H
		cC = A
		cD = I
		cE = B
		cF = C
		bO = N
		dt = T
		goto g
	}
	aM = ce
	aN = bl
h:
	kE = m.G1
	if kE == 0 {
		goto ar
	}
	d0 = ai
	d1 = K
	d2 = aM
	d3 = aN
	d4 = F
	d5 = G
	d6 = H
	d7 = A
	d8 = I
	d9 = B
	ea = C
	fh = N
	fi = T
as:
	kF = m.G1
	if kF == 0 {
		goto at
	}
	cf = f
au:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(g == 7) != 0 {
		goto av
	}
aw:
	kJ = m.G1
	if kJ == 0 {
		goto ax
	}
	bm = cf
	cg = d0
	ch = d1
	ci = d2
	cj = d3
	ck = d4
	cl = d5
	cm = d6
	cn = d7
	co = d8
	cp = d9
	cq = ea
	dr = fh
	ds = fi
o:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(g == 8) != 0 {
		goto ay
	}
az:
	kM = m.G1
	if kM == 0 {
		goto aA
	}
	gk = bm
	gl = cg
	eb = ch
	ec = ci
	ed = cj
	ee = ck
	ef = cl
	eg = cm
	eh = cn
	ei = co
	ej = cp
	ek = cq
	fj = dr
	fk = ds
aB:
	kN = m.G1
	if kN == 0 {
		goto aC
	}
	cr = gk
	cs = gl
aD:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(g == 9) != 0 {
		goto aE
	}
aF:
	kR = m.G1
	if kR == 0 {
		goto aG
	}
	gm = cr
	el = cs
	em = eb
	en = ec
	eo = ed
	ep = ee
	eq = ef
	er = eg
	es = eh
	et = ei
	eu = ej
	ev = ek
	fl = fj
	fm = fk
aH:
	kS = m.G1
	if kS == 0 {
		goto aI
	}
	ct = gm
aJ:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 10) != 0 {
		goto aK
	}
aL:
	kW = m.G1
	if kW == 0 {
		goto aM
	}
	cu = ct
	cv = el
	cw = em
	cx = en
	cy = eo
	cz = ep
	cA = eq
	cB = er
	cC = es
	cD = et
	cE = eu
	cF = ev
	bO = fl
	dt = fm
g:
	kX = m.G1
	if kX == 0 {
		goto aN
	}
	gn = cw
	hl = dt
aO:
	ew = cu
	an = cv
	ao = gn
	aO = cx
	aP = cy
	Z = cz
	aQ = cA
	aR = cB
	aS = cC
	aT = cD
	aU = cE
	aV = cF
	a5 = bO
	a6 = hl
p:
	kY = m.G1
	if kY == 0 {
		goto aP
	}
	cG = ew
aQ:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(g == 11) != 0 {
		goto aR
	}
	cH = cG
aS:
	k3 = m.G1
	if k3 == 0 {
		goto aT
	}
	cI = cH
aU:
	k5 = m.G1
	if k5|cI != 0 {
		goto aV
	}
	gq = Z >> 1
aW:
	k9 = m.G1
	if k9 == 0 {
		goto aX
	}
	gr = cI
	gs = aP
aY:
	ex = gr
	gt = an
	gu = ao
	gv = aO
	bn = gs
	cJ = Z
	gw = aQ
	bo = gq
	cK = aS
	bp = aT
	cL = aU
	cM = aV
	du = a5
	dv = a6
aZ:
	la = m.G1
	if la == 0 {
		goto a0
	}
	cN = ex
	cO = gt
	cP = gu
	bq = gv
	cQ = gw
a1:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(g == 13) != 0 {
		goto a2
	}
	cR = cN
a3:
	lf = m.G1
	if lf == 0 {
		goto a4
	}
	gy = cR
a5:
	gz = gy
	ab = cO
	z = cP
	V = bq
	br = bn
	ap = cJ
	W = cQ
	aq = bo
	ac = cK
	ad = bp
	P = cL
	Q = cM
	hm = du
	D = dv
a6:
	lg = m.G1
	if lg == 0 {
		goto a7
	}
	cS = gz
	bP = hm
a8:
	lh = m.G1
	if lh == 0 {
		goto a9
	}
	cT = cS
ba:
	li = m.G1
	if li == 0 {
		goto bb
	}
	cU = cT
bc:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(g == 14) != 0 {
		goto bd
	}
	ey = cU
be:
	lm = m.G1
	if lm == 0 {
		goto bf
	}
	gB = ey
bg:
	ln = m.G1
	if ln == 0 {
		goto bh
	}
	gD = gB
	gE = br
	hn = bP
bi:
	cX = gD
	bs = gE
	R = hn
i:
	lo = m.G1
	if lo == 0 {
		goto bj
	}
	cY = cX
	ar = bs
bk:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 15) != 0 {
		goto bl
	}
bm:
	ls = m.G1
	if ls == 0 {
		goto bn
	}
	bt = cY
	c1 = ab
	bu = V
	c2 = ar
	c3 = ap
	bv = W
	c4 = aq
bo:
	lA = m.G1
	if lA == 0 {
		goto bp
	}
	eC = c2
bq:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(g == 16) != 0 {
		goto br
	}
bs:
	c5 = eC
q:
	lD = m.G1
	if lD == 0 {
		goto bt
	}
	eD = bt
	aW = c1
	au = bu
	eE = c5
	eF = c3
	av = bv
	eG = c4
	a7 = R
r:
	lE = m.G1
	if lE == 0 {
		goto bu
	}
	c6 = eD
	aX = eE
	aY = eF
	aZ = eG
	a0 = ac
	a1 = ad
bv:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(g == 17) != 0 {
		goto bw
	}
	c7 = c6
bx:
	lI = m.G1
	if lI == 0 {
		goto by
	}
	bw = c7
	c8 = aW
bz:
	lN = m.G1
	if lN == 0 {
		goto bA
	}
	eI = c8
bB:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 18) != 0 {
		goto bC
	}
bD:
	eJ = eI
s:
	lQ = m.G1
	if lQ == 0 {
		goto bE
	}
	gL = bw
	gM = eJ
bF:
	gN = gL
	eK = gM
	c9 = au
	da = aX
	db = aY
	dc = av
	dd = aZ
	de = a0
	df = a1
	dw = a7
bG:
	lV = m.G1
	if lV != 0 {
		goto bH
	}
	eL = base.B2i32(z == 0)
bI:
	lW = m.G1
	if lW == 0 {
		goto bJ
	}
	dg = eL
	dh = eK
bK:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(g == 19) != 0 {
		goto bL
	}
	di = dg
bM:
	l5 = m.G1
	if di != 0 {
		goto bN
	}
	gY = 1
bO:
	if gY == 0 {
		dj = di
		dk = dh
		bz = d
		goto j
	}
	bx = di
	by = dh
k:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(g == 20) != 0 {
		goto bP
	}
	gZ = d
bQ:
	dj = bx
	dk = by
	bz = gZ
j:
	l9 = m.G1
	if l9 == 0 {
		goto bR
	}
	g0 = dj
	g1 = dk
	eN = bz
	eO = z
	eP = c9
	eQ = da
	eR = db
	eS = dc
	eT = dd
	eU = de
	eV = df
	eW = P
	eX = Q
	fn = dw
	fo = D
bS:
	ma = m.G1
	if ma == 0 {
		goto bT
	}
	dl = g0
	dm = g1
bU:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(g == 21) != 0 {
		goto bV
	}
bW:
	me = m.G1
	if me == 0 {
		goto bX
	}
	g2 = dl
	g3 = dm
	eY = eN
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eR
	e3 = eS
	e4 = eT
	e5 = eU
	e6 = eV
	e7 = eW
	e8 = eX
	fp = fn
	fq = fo
bY:
	mf = m.G1
	if mf == 0 {
		goto bZ
	}
	dn = g2
	do = g3
b0:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(g == 22) != 0 {
		goto b1
	}
b2:
	mj = m.G1
	if mj == 0 {
		goto b3
	}
	dp = dn
	bA = do
	bB = eY
	bC = eZ
	bD = e0
	bE = e1
	bF = e2
	bG = e3
	bH = e4
	bI = e5
	bJ = e6
	bK = e7
	bL = e8
	bQ = fp
	bR = fq
l:
	mk = m.G1
	if mk == 0 {
		goto b4
	}
	dq = dp
b5:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(g == 23) != 0 {
		goto b6
	}
b7:
	mo = m.G1
	if mo == 0 {
		goto b8
	}
	g4 = dq
	g5 = bA
	g6 = bB
	g7 = bC
	g8 = bD
	g9 = bE
	ha = bF
	hb = bG
	hc = bH
	hd = bI
	he = bJ
	hf = bK
	hg = bL
	ho = bQ
	hp = bR
b9:
	mp = m.G1
	if mp == 0 {
		goto ca
	}
	e9 = g4
cb:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 24) != 0 {
		goto cc
	}
cd:
	mt = m.G1
	if mt == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 76
	hu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(E)))
	hw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(E)+20))
	mD = *(*float64)(unsafe.Add(a, uint32(E)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(E)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(E)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(E)+40))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+44))
	mE = *(*float64)(unsafe.Add(a, uint32(E)+48))
	hE = *(*int32)(unsafe.Add(a, uint32(E)+56))
	hF = *(*int32)(unsafe.Add(a, uint32(E)+60))
	hG = *(*int32)(unsafe.Add(a, uint32(E)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(E)+68))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+72))
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = hv
	aa = hJ
	d = hw
	fr = hx
	bS = hy
	fs = hz
	aA = hA
	dx = hB
	a8 = hC
	aB = hD
	aC = hE
	a9 = hF
	ba = hG
	bb = hH
	aD = hI
	a2 = mD
	a3 = mE
	goto B
a:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = w
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = e
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = q
	*(*float64)(unsafe.Add(a, uint32(J)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = v
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 76
	m.StepsLeft = b
	return 0
C:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	g = hQ
	goto D
E:
	ft = m.G0
	fu = ft - 112
	m.G0 = fu
	dy = ft
	e = fu
	goto F
G:
	bT = 0
	hT = m.G1
	if hT == 2 {
		goto cf
	}
	ag = d
	aE = 17197188
	bc = bT
	fw = bT
cg:
	h2 = m.G1
	if h2 == 2 {
		goto ch
	}
	dz = bT
ci:
	h9 = m.G1
	if h9 != 0 {
		goto cj
	}
	aF = base.B2i32(ag == 0)
ck:
	ia = m.G1
	if ia == 0 {
		goto cl
	}
	fz = bT
	bV = bc
	bW = aF
cm:
	ic = m.G1
	if ic == 0 {
		goto cn
	}
co:
	id = m.G1
	fB = 0
	if base.B2i32(id == fB)|base.B2i32(dz == fB) != 0 {
		goto cp
	}
cq:
	ig = m.G1
	if ig == 0 {
		goto cr
	}
cs:
	ih = m.G1
	if ih == 0 {
		goto ct
	}
	bX = bV
	bY = bW
m:
	ij = m.G1
	if ij == 0 {
		goto cu
	}
	dB = aE
cv:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(dz == 1) != 0 {
		goto cw
	}
cx:
	in = m.G1
	if in == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ix = m.G1
	if ix == 1 {
		h = f
		i = aa
		j = d
		k = dy
		l = bS
		n = aA
		o = dx
		p = a8
		q = aB
		r = aC
		s = a9
		t = ba
		u = bb
		v = aD
		x = a2
		y = a3
		w = 0
		goto a
	}
	c = fJ
	goto H
cf:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ag = hY
	aE = hZ
	bc = h1
	fw = h0
	goto cg
u:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = fI
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ag
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = fG
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 16
	fJ = 0
	goto t
ch:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dz = h8
	goto ci
cj:
	aF = fw
	goto ck
cl:
	if aF != 0 {
		bX = bc
		bY = aF
		goto m
	}
	if ag&3 != 0 {
		bX = bc
		bY = aF
		goto m
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ib&31 != 12 {
		bX = bc
		bY = aF
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	fy = fx & -2
	fz = fy
	bV = fx
	bW = fy
	goto cm
cn:
	dA = fz
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == dA {
		goto cs
	}
	fA = *(*int32)(unsafe.Add(a, uint32(dA+52)))
	if fA != 0 {
		dA = fA
		goto cz
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3913(m, bW, aE)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		fF = aE
		fG = bV
		fH = bW
		fI = 0
		goto u
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	fC = ag + 20
	if bV&1 != 0 {
		goto cA
	}
	ii = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = ii
cB:
	fJ = fD
	goto t
cA:
	fD = fC
	goto cB
cu:
	ik = *(*int32)(unsafe.Add(a, uint32(aE)))
	dB = ik
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3914(m, ag, dB)
	a = m.M
	b = m.StepsLeft
	fE = 1
	im = m.G1
	if im == fE {
		fF = dB
		fG = bX
		fH = bY
		fI = fE
		goto u
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b0 = iz & 128
	goto J
K:
	if b0 != 0 {
		d0 = aa
		d1 = b0
		d2 = bS
		d3 = aA
		d4 = a8
		d5 = aB
		d6 = aC
		d7 = a9
		d8 = ba
		d9 = bb
		ea = aD
		fh = a2
		fi = a3
		goto as
	}
	b1 = 0
	iB = base.B2i32(f < b1)
	if f < b1 {
		bm = f
		cg = aa
		ch = b1
		ci = iB
		cj = aA
		ck = a8
		cl = aB
		cm = aC
		cn = a9
		co = ba
		cp = bb
		cq = aD
		dr = a2
		ds = a3
		goto o
	}
	dC = 2
	if f != 0 {
		goto cC
	}
	bd = b1
	dD = dC
cD:
	if uint32(f) <= uint32(bd) {
		dE = dC
		be = bd
		goto cE
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bd<<2+aa)))
	dE = iD
	be = bd + 1
cE:
	if uint32(f) <= uint32(be) {
		goto cF
	}
	iE = *(*int32)(unsafe.Add(a, uint32(be<<2+aa)))
	dF = iE
	aG = be + 1
cG:
	if uint32(f) <= uint32(aG) {
		goto cH
	}
	fK = aG << 2
	iF = *(*int32)(unsafe.Add(a, uint32(fK+aa)))
	fL = fK
	b2 = aG + 1
	dG = iF
cI:
	iG = base.B2i32(f != b2)
	if f != b2 {
		bm = f
		cg = iG
		ch = fL
		ci = b2
		cj = aA
		ck = dE
		cl = aB
		cm = aC
		cn = dF
		co = dD
		cp = dG
		cq = aD
		dr = a2
		ds = a3
		goto o
	}
	hi = float64(2.299161e+06)
	b3 = 1
	am = b3
	Y = b3
	U = -9423
	S = f
	F = dE
	G = b3
	H = f
	A = dF
	I = dD
	B = dG
	C = f - b3
	ay = hi
	al = hi
	goto L
cC:
	iC = *(*int32)(unsafe.Add(a, uint32(aa)))
	bd = 1
	dD = iC
	goto cD
cF:
	dF = 2
	aG = be
	goto cG
cH:
	fL = aG
	b2 = aG
	dG = dC
	goto cI
M:
	switch C {
	case 0:
		ex = f
		gt = am
		gu = Y
		gv = U
		bn = S
		cJ = F
		gw = G
		bo = H
		cK = A
		bp = I
		cL = B
		cM = C
		du = ay
		dv = al
		goto aZ
	case 1:
		ew = f
		an = am
		ao = Y
		aO = U
		aP = S
		Z = F
		aQ = G
		aR = H
		aS = A
		aT = I
		aU = B
		aV = C
		a5 = ay
		a6 = al
		goto p
	case 2:
		b8 = am
		N = ay
		T = al
		goto f
	case 3:
	default:
		gz = f
		ab = am
		z = Y
		V = U
		br = S
		ap = F
		W = G
		aq = H
		ac = A
		ad = I
		P = B
		Q = C
		hm = ay
		D = al
		goto a6
	}
	goto N
O:
	fM = 0
	iJ = m.G1
	if iJ == 2 {
		goto cJ
	}
	L = B
	fN = fM
	az = float64(0)
cK:
	iQ = m.G1
	if iQ == 2 {
		goto cL
	}
	aH = fM
cM:
	iX = m.G1
	if iX != 0 {
		goto cN
	}
	dI = base.B2i32(L == 0)
cO:
	iY = m.G1
	if iY == 0 {
		goto cP
	}
	dJ = dI
cQ:
	i0 = m.G1
	fQ = 0
	if base.B2i32(i0 == fQ)|base.B2i32(aH == fQ) != 0 {
		goto cR
	}
cS:
	i2 = m.G1
	if i2 == 0 {
		goto cT
	}
	fR = dJ
cU:
	i3 = m.G1
	if i3 == 0 {
		goto cV
	}
	aI = fR
cW:
	i5 = m.G1
	if i5 == 0 {
		goto cX
	}
cY:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(aH == 1) != 0 {
		goto cZ
	}
	fa = az
c0:
	i8 = m.G1
	if i8 == 0 {
		goto c1
	}
	fb = fa
c2:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(aH == 2) != 0 {
		goto c3
	}
	fc = fb
c4:
	jb = m.G1
	if jb == 0 {
		goto c5
	}
	fd = fc
c6:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(aH == 3) != 0 {
		goto c7
	}
c8:
	je = m.G1
	if je == 0 {
		goto c9
	}
	hj = fd
da:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(aH == 4) != 0 {
		goto db
	}
	fU = L
dc:
	ji = m.G1
	if ji == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fV = 1
	js = m.G1
	if js == fV {
		h = f
		i = am
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = ay
		y = al
		w = fV
		goto a
	}
	X = a4
	goto P
cJ:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 16
	iN = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(dH)))
	iP = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	mF = *(*float64)(unsafe.Add(a, uint32(dH)+8))
	L = iO
	fN = iP
	az = mF
	goto cK
c:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = bg
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = L
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = bf
	*(*float64)(unsafe.Add(a, uint32(dK)+8)) = bM
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	a4 = float64(0)
	goto b
cL:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	aH = iW
	goto cM
cN:
	dI = fN
	goto cO
cP:
	if dI == 0 {
		goto de
	}
df:
	fO = 0
	fP = base.B2i32(L&1 == fO)
	if fP == fO {
		goto dg
	}
	dJ = fP
	goto cQ
de:
	iZ = base.B2i32(L&3 == 0)
	if L&3 == 0 {
		fR = iZ
		goto cU
	}
	goto df
dg:
	a4 = base.F64_convert_i32_s(L >> 1)
	goto b
cR:
	m.StepsLeft = b - 1
	Fn3930(m, L, 16798671)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		bf = dJ
		bM = az
		bg = 0
		goto c
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = i4&31 - 4
	goto cW
cX:
	switch aI {
	case 0:
		goto dh
	case 1:
		fd = az
		goto c6
	default:
		hj = az
		goto da
	case 6:
	case 11:
		fb = az
		goto c2
	}
	goto cY
dh:
	mG = *(*float64)(unsafe.Add(a, uint32(L+12)))
	a4 = mG
	goto b
cZ:
	m.StepsLeft = b - 1
	mH = Fn3195(m, L)
	a = m.M
	b = m.StepsLeft
	fS = 1
	i7 = m.G1
	if i7 == fS {
		bf = aI
		bM = az
		bg = fS
		goto c
	}
	fa = mH
	goto c0
c1:
	a4 = fa
	goto b
c3:
	m.StepsLeft = b - 1
	mI = Fn6006(m, L)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		bf = aI
		bM = fb
		bg = 2
		goto c
	}
	fc = mI
	goto c4
c5:
	a4 = fc
	goto b
c7:
	m.StepsLeft = b - 1
	Fn3930(m, L, 16798671)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		bf = aI
		bM = fd
		bg = 3
		goto c
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	fT = 4
	m.StepsLeft = b - 1
	jg = Fn5985(m, L, fT, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		bf = aI
		bM = hj
		bg = fT
		goto c
	}
	fU = jg
	goto dc
dd:
	mJ = *(*float64)(unsafe.Add(a, uint32(fU+12)))
	a4 = mJ
	goto b
Q:
	fW = base.F64_ne(X, X)
	if fW != 0 {
		dL = fW
		fe = al
		goto v
	}
	bN = base.F64_abs(X)
	fX = base.F64_eq(bN, math.Float64frombits(uint64(0x7ff0000000000000)))
	if fX != 0 {
		b8 = fX
		N = X
		T = bN
		goto f
	}
	fY = base.F64_lt(X, float64(2.298874e+06))
	if fY != 0 {
		dL = fY
		fe = bN
		goto v
	}
	fZ = base.B2i32(base.F64_gt(X, float64(2.426355e+06)) == 0)
	if base.F64_gt(X, float64(2.426355e+06)) == 0 {
		b8 = fZ
		N = X
		T = bN
		goto f
	}
	dL = fZ
	fe = bN
v:
	dM = dL
	ff = fe
	goto R
S:
	bh = 0
	jv = m.G1
	if jv == 2 {
		goto di
	}
	bj = 16897266
	aJ = bh
	f0 = bh
	f1 = bh
	dN = bh
dj:
	jF = m.G1
	if jF == 2 {
		goto dk
	}
	b4 = bh
dl:
	jM = m.G1
	if jM == 0 {
		goto dm
	}
	dO = f0
	ah = f1
dn:
	jQ = m.G1
	if jQ == 0 {
		goto do
	}
	b5 = dO
dp:
	jR = m.G1
	f3 = 0
	if base.B2i32(jR == f3)|base.B2i32(b4 == f3) != 0 {
		goto dq
	}
	b6 = b5
dr:
	jU = m.G1
	if jU == 0 {
		goto ds
	}
	b7 = dN
dt:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(b4 == 1) != 0 {
		goto du
	}
	dP = aJ
dv:
	jZ = m.G1
	if jZ == 0 {
		goto dw
	}
	dQ = bj
	dR = dP
	dS = b6
dx:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(b4 == 2) != 0 {
		goto dy
	}
w:
	j5 = m.G1
	if j5 == 0 {
		goto dz
	}
x:
	kf = m.G1
	if kf == 1 {
		h = f
		i = dM
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = X
		y = ff
		w = 2
		goto a
	}
	goto T
di:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 20
	jz = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(bi)))
	jB = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = jA
	aJ = jE
	f0 = jB
	f1 = jC
	dN = jD
	goto dj
n:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dX
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = dW
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 20
	goto x
dk:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	b4 = jL
	goto dl
dm:
	jN = m.G0
	f2 = jN - 16
	m.G0 = f2
	m.StepsLeft = b - 1
	jO = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	dO = base.B2i32(jP&-3 == 0)
	ah = f2
	goto dn
do:
	if dO != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	b5 = ah + 8
	goto dp
dq:
	m.StepsLeft = b - 1
	jS = Fn8720(m, b5)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		dT = bj
		dU = aJ
		dV = b5
		dW = dN
		dX = 0
		goto n
	}
	b6 = jS
	goto dr
ds:
	jV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b7 = jV
	goto dt
du:
	m.StepsLeft = b - 1
	jX = Fn3894(m, 0, b6, b7, bj, aJ)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	jY = m.G1
	if jY == f4 {
		dT = bj
		dU = aJ
		dV = b6
		dW = b7
		dX = f4
		goto n
	}
	dP = jX
	goto dv
dw:
	j0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dP
	j1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = j0
	dR = j1
	dS = ah + 12
	goto dx
dy:
	f5 = 1
	m.StepsLeft = b - 1
	j3 = Fn8603(m, dQ, dR, f5, dS)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == f5 {
		dT = dQ
		dU = dR
		dV = dS
		dW = b7
		dX = 2
		goto n
	}
	goto w
dz:
	m.G0 = ah + 16
	goto x
U:
	hk = X
	goto V
W:
	ki = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = ki
	goto X
Y:
	m.StepsLeft = b - 1
	kk = Fn5966(m, A, b9)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		h = f
		i = b9
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 3
		goto a
	}
	ca = kk
	goto Z
aa:
	kn = base.B2i32(ca&-3 == 0)
	if ca&-3 == 0 {
		gk = f
		gl = kn
		eb = Y
		ec = U
		ed = S
		ee = F
		ef = G
		eg = H
		eh = A
		ei = I
		ej = B
		ek = C
		fj = N
		fk = T
		goto aB
	}
	cb = e + 108
	goto ab
ac:
	m.StepsLeft = b - 1
	kp = Fn347(m, A, cb)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = f
		i = cb
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 4
		goto a
	}
	aK = kp
	goto ad
ae:
	cc = cb
	goto af
ah:
	m.StepsLeft = b - 1
	ku = Fn5792(m, aK)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		h = f
		i = cc
		j = d
		k = aK
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 5
		goto a
	}
	f7 = ku
	goto ai
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	K = f8
	dY = base.B2i32(f8 == 0)
	goto ak
al:
	if dY != 0 {
		goto y
	}
	if K&3 != 0 {
		goto y
	}
	ky = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = S
	gd = ky & 31
dA:
	ge = gd - 10
	switch ge {
	case 0:
		aM = ge
		aN = aL
		goto h
	default:
	case 5:
		goto dB
	case 11:
		goto dC
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 1
	kz = *(*int32)(unsafe.Add(a, _consts[3]))
	cd = kz
	bl = e + 80
	goto am
dB:
	gg = *(*int32)(unsafe.Add(a, uint32(K+12)))
	gh = base.B2i32(gg != 1)
	if gg != 1 {
		aM = gh
		aN = aL
		goto h
	}
	cu = f
	cv = ai
	cw = K
	cx = gh
	cy = aL
	cz = F
	cA = G
	cB = H
	cC = A
	cD = I
	cE = B
	cF = C
	bO = N
	dt = T
	goto g
dC:
	gf = base.B2i32(uint32(K) < 2)
	if uint32(K) < 2 {
		cu = f
		cv = ai
		cw = K
		cx = gf
		cy = aL
		cz = F
		cA = G
		cB = H
		cC = A
		cD = I
		cE = B
		cF = C
		bO = N
		dt = T
		goto g
	}
	aM = gf
	aN = aL
	goto h
y:
	f9 = base.I32_rotl(K, int32(31))
	ga = base.B2i32(5 < uint32(f9))
	gb = 1
	if gb<<(uint(f9)%32)&43 != 0 {
		goto dE
	}
	gc = gb
dF:
	if gc == 0 {
		goto dD
	}
	aL = ga
	gd = K&1 | 20
	goto dA
dE:
	gc = ga
	goto dF
an:
	gi = 1
	m.StepsLeft = b - 1
	kB = Fn8516(m, K, cd, gi, bl)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == gi {
		h = f
		i = ai
		j = d
		k = K
		l = cd
		n = bl
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 6
		goto a
	}
	ce = kB
	goto ao
ap:
	gj = kD
	goto aq
ar:
	fg = *(*float64)(unsafe.Add(a, _consts[4]))
	dZ = base.F64_lt(fg, base.F64_convert_i32_u(f))
	if dZ != 0 {
		gm = dZ
		el = ai
		em = K
		en = aM
		eo = aN
		ep = F
		eq = G
		er = H
		es = A
		et = I
		eu = B
		ev = C
		fl = fg
		fm = N
		goto aH
	}
	ew = dZ
	an = ai
	ao = K
	aO = aM
	aP = aN
	Z = F
	aQ = G
	aR = H
	aS = A
	aT = I
	aU = B
	aV = C
	a5 = fg
	a6 = N
	goto p
at:
	kG = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = kG
	goto au
av:
	m.StepsLeft = b - 1
	Fn3887(m, cf, 16896174, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		h = cf
		i = d0
		j = d
		k = d1
		l = d2
		n = d3
		o = c
		p = d4
		q = d5
		r = d6
		s = d7
		t = d8
		u = d9
		v = ea
		x = fh
		y = fi
		w = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn8492(m, bm, 0, 4)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		h = bm
		i = cg
		j = d
		k = ch
		l = ci
		n = cj
		o = c
		p = ck
		q = cl
		r = cm
		s = cn
		t = co
		u = cp
		v = cq
		x = dr
		y = ds
		w = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16781573
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = kO
	cs = e + 32
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3887(m, cr, 16967051, cs)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		h = cr
		i = cs
		j = d
		k = eb
		l = ec
		n = ed
		o = c
		p = ee
		q = ef
		r = eg
		s = eh
		t = ei
		u = ej
		v = ek
		x = fj
		y = fk
		w = 9
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	kT = *(*int32)(unsafe.Add(a, _consts[6]))
	ct = kT
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3887(m, ct, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		h = ct
		i = el
		j = d
		k = em
		l = en
		n = eo
		o = c
		p = ep
		q = eq
		r = er
		s = es
		t = et
		u = eu
		v = ev
		x = fl
		y = fm
		w = 10
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gn = 1
	hl = bO
	goto aO
aP:
	kZ = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = kZ
	goto aQ
aR:
	m.StepsLeft = b - 1
	k1 = Fn5966(m, Z, cG)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		h = cG
		i = an
		j = d
		k = ao
		l = aO
		n = aP
		o = c
		p = Z
		q = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		x = a5
		y = a6
		w = 11
		goto a
	}
	cH = k1
	goto aS
aT:
	k4 = base.B2i32(cH&-3 == 0)
	if cH&-3 == 0 {
		g0 = k4
		g1 = an
		eN = d
		eO = ao
		eP = aO
		eQ = aP
		eR = Z
		eS = aQ
		eT = aR
		eU = aS
		eV = aT
		eW = aU
		eX = aV
		fn = a5
		fo = a6
		goto bS
	}
	cI = base.B2i32(Z&1 == 0)
	goto aU
aV:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(g == 12) != 0 {
		goto dG
	}
	gp = aR
dH:
	gq = gp
	goto aW
dG:
	m.StepsLeft = b - 1
	k7 = Fn5792(m, Z)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		h = cI
		i = an
		j = d
		k = ao
		l = aO
		n = aP
		o = c
		p = Z
		q = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		x = a5
		y = a6
		w = 12
		goto a
	}
	gp = k7
	goto dH
aX:
	gr = ao
	gs = an
	goto aY
a0:
	lb = *(*int32)(unsafe.Add(a, _consts[2]))
	cN = lb
	cO = bo
	cP = ex
	bq = bp
	cQ = bn
	goto a1
a2:
	m.StepsLeft = b - 1
	ld = Fn5966(m, bq, cN)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		h = cN
		i = cO
		j = d
		k = cP
		l = bq
		n = bn
		o = c
		p = cJ
		q = cQ
		r = bo
		s = cK
		t = bp
		u = cL
		v = cM
		x = du
		y = dv
		w = 13
		goto a
	}
	cR = ld
	goto a3
a4:
	gx = base.B2i32(cR&-3 == 0)
	if cR&-3 == 0 {
		g2 = gx
		g3 = cO
		eY = d
		eZ = cP
		e0 = bq
		e1 = bn
		e2 = cJ
		e3 = cQ
		e4 = bo
		e5 = cK
		e6 = bp
		e7 = cL
		e8 = cM
		fp = du
		fq = dv
		goto bY
	}
	gy = gx
	goto a5
a7:
	cS = base.F64_eq(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000)))
	bP = D
	goto a8
a9:
	if cS != 0 {
		cX = cS
		bs = br
		R = bP
		goto i
	}
	cT = V & 1
	goto ba
bb:
	if cT != 0 {
		gB = cT
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	cU = e + 16
	goto bc
bd:
	gA = 1
	m.StepsLeft = b - 1
	lk = Fn8516(m, V, 60, gA, cU)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == gA {
		h = cU
		i = ab
		j = d
		k = z
		l = V
		n = br
		o = c
		p = ap
		q = W
		r = aq
		s = ac
		t = ad
		u = P
		v = Q
		x = bP
		y = D
		w = 14
		goto a
	}
	ey = lk
	goto be
bf:
	if ey != 0 {
		goto dI
	}
	ez = 18699048
dJ:
	mK = *(*float64)(unsafe.Add(a, uint32(ez)))
	cX = ez
	bs = br
	R = mK
	goto i
dI:
	ez = 18699040
	goto dJ
bh:
	cV = V >> 1
	cW = base.B2i32(1581 < cV)
	if cW == 0 {
		goto dK
	}
	gC = base.B2i32(uint32(cV) < 1931)
	if uint32(cV) < 1931 {
		eD = gC
		aW = ab
		au = V
		eE = cW
		eF = ap
		av = W
		eG = aq
		a7 = bP
		goto r
	}
	mM = *(*float64)(unsafe.Add(a, _consts[7]))
	gD = gC
	gE = cW
	hn = mM
	goto bi
dK:
	mL = *(*float64)(unsafe.Add(a, _consts[4]))
	cX = cV
	bs = cW
	R = mL
	goto i
bj:
	lp = base.B2i32(base.F64_lt(R, float64(0)) == 0)
	if base.F64_lt(R, float64(0)) == 0 {
		eD = lp
		aW = ab
		au = V
		eE = bs
		eF = ap
		av = W
		eG = aq
		a7 = R
		goto r
	}
	cY = e + 104
	ar = e + 100
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn344(m, V, float64(-1), cY, ar)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		h = cY
		i = ab
		j = d
		k = z
		l = V
		n = ar
		o = c
		p = ap
		q = W
		r = aq
		s = ac
		t = ad
		u = P
		v = Q
		x = R
		y = D
		w = 15
		goto a
	}
	goto bm
bn:
	if ab < 0 {
		goto dL
	}
	aj = ab
dM:
	lt = base.B2i32(uint32(aj-13) < 4294967284)
	if uint32(aj-13) < 4294967284 {
		dp = lt
		bA = aj
		bB = d
		bC = z
		bD = V
		bE = ar
		bF = ap
		bG = W
		bH = aq
		bI = ac
		bJ = ad
		bK = P
		bL = Q
		bQ = R
		bR = D
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+100))
	cZ = base.I32_rem_s(ak, int32(100))
	if ak&3 == 0 {
		goto dN
	}
dO:
	if ak < 0 {
		goto dP
	}
	lv = base.I32_rem_u_s(ak, int32(400))
	gF = lv
dQ:
	gG = base.B2i32(gF == 0)
dR:
	c0 = *(*int32)(unsafe.Add(a, uint32(gG*52+aj<<2)+uint32(_consts[8])))
	eA = base.B2i32(W < 0)
	if W < 0 {
		goto dS
	}
	as = W
dT:
	if as <= 0 {
		dp = c0
		bA = aj
		bB = d
		bC = z
		bD = ak
		bE = ar
		bF = cZ
		bG = as
		bH = eA
		bI = ac
		bJ = ad
		bK = P
		bL = Q
		bQ = R
		bR = D
		goto l
	}
	lw = base.B2i32(c0 < as)
	if c0 < as {
		dp = lw
		bA = aj
		bB = d
		bC = z
		bD = ak
		bE = ar
		bF = cZ
		bG = as
		bH = eA
		bI = ac
		bJ = ad
		bK = P
		bL = Q
		bQ = R
		bR = D
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ae == 0 {
		at = ae
		goto d
	}
	if ae&3 != 0 {
		at = ae
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if lx&31 != 15 {
		at = ae
		goto d
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if ly != 3 {
		at = ae
		goto d
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	at = lz
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	bt = at
	c1 = aj
	bu = ak
	c2 = base.B2i32(at == 0)
	c3 = cZ
	bv = as
	c4 = eA
	goto bo
dL:
	aj = ab + 13
	goto dM
dN:
	if cZ != 0 {
		gG = 1
		goto dR
	}
	goto dO
dP:
	lu = base.I32_rem_u_s(ak^-1, int32(400))
	gF = 399 - lu
	goto dQ
dS:
	as = W + c0 + 1
	goto dT
bp:
	if c2 != 0 {
		c5 = c2
		goto q
	}
	eB = bt & 3
	if eB != 0 {
		c5 = eB
		goto q
	}
	eC = eB
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4361(m, d, bt)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		h = bt
		i = c1
		j = d
		k = z
		l = bu
		n = eC
		o = c
		p = c3
		q = bv
		r = c4
		s = ac
		t = ad
		u = P
		v = Q
		x = R
		y = D
		w = 16
		goto a
	}
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(D)
	gH = c1 << 22
	gI = gH | bv<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gI
	gN = gI
	eK = gH
	c9 = bu
	da = c5
	db = c3
	dc = bv
	dd = c4
	de = ac
	df = ad
	dw = R
	goto bG
bu:
	c6 = e + 104
	aX = e + 100
	aY = e + 88
	aZ = e + 96
	a0 = e + 84
	a1 = e + 92
	goto bv
bw:
	m.StepsLeft = b - 1
	lG = Fn345(m, au, aW, av, D, c6, aX, aZ, a1, aY, a0)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		h = c6
		i = aW
		j = d
		k = z
		l = au
		n = aX
		o = c
		p = aY
		q = av
		r = aZ
		s = a0
		t = a1
		u = P
		v = Q
		x = a7
		y = D
		w = 17
		goto a
	}
	c7 = lG
	goto bx
by:
	lJ = base.B2i32(c7 == 0)
	if c7 == 0 {
		g4 = lJ
		g5 = aW
		g6 = d
		g7 = z
		g8 = au
		g9 = aX
		ha = aY
		hb = av
		hc = aZ
		hd = a0
		he = a1
		hf = P
		hg = Q
		ho = a7
		hp = D
		goto b9
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if af == 0 {
		aw = af
		goto e
	}
	if af&3 != 0 {
		aw = af
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(af)))
	if lK&31 != 15 {
		aw = af
		goto e
	}
	lL = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if lL != 3 {
		aw = af
		goto e
	}
	lM = *(*int32)(unsafe.Add(a, uint32(af+12)))
	aw = lM
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	bw = aw
	c8 = base.B2i32(aw == 0)
	goto bz
bA:
	if c8 != 0 {
		eJ = c8
		goto s
	}
	eH = bw & 3
	if eH != 0 {
		eJ = eH
		goto s
	}
	eI = eH
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4361(m, d, bw)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		h = bw
		i = eI
		j = d
		k = z
		l = au
		n = aX
		o = c
		p = aY
		q = av
		r = aZ
		s = a0
		t = a1
		u = P
		v = Q
		x = a7
		y = D
		w = 18
		goto a
	}
	goto bD
bE:
	lR = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lS
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(D)
	lT = *(*int32)(unsafe.Add(a, uint32(e)+96))
	gJ = lT << 22
	lU = *(*int32)(unsafe.Add(a, uint32(e)+92))
	gK = gJ | lU<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gK
	gL = gK
	gM = gJ
	goto bF
bH:
	eL = gN
	goto bI
bJ:
	if eL != 0 {
		goto z
	}
	if z&3 != 0 {
		goto z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = eK
	gR = lX & 31
dU:
	gS = gR - 10
	switch gS {
	case 0:
		bx = gS
		by = ax
		goto k
	default:
		gW = ax
	case 5:
		goto dV
	case 11:
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	lY = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = lY
	dh = gW
	goto bK
dV:
	gU = *(*int32)(unsafe.Add(a, uint32(z+12)))
	gV = base.B2i32(gU != 1)
	if gU != 1 {
		bx = gV
		by = ax
		goto k
	}
	dj = gV
	dk = ax
	bz = d
	goto j
dW:
	gT = base.B2i32(2 <= uint32(z))
	if 2 <= uint32(z) {
		bx = gT
		by = ax
		goto k
	}
	dj = gT
	dk = ax
	bz = d
	goto j
z:
	gO = base.I32_rotl(z, int32(31))
	eM = base.B2i32(5 < uint32(gO))
	gP = 1
	if gP<<(uint(gO)%32)&43 != 0 {
		goto dY
	}
	gQ = gP
dZ:
	if gQ == 0 {
		gW = eM
		goto dX
	}
	ax = eM
	gR = z&1 | 20
	goto dU
dY:
	gQ = eM
	goto dZ
bL:
	gX = 1
	m.StepsLeft = b - 1
	l3 = Fn8516(m, z, dg, gX, e)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == gX {
		h = dg
		i = dh
		j = d
		k = z
		l = c9
		n = da
		o = c
		p = db
		q = dc
		r = dd
		s = de
		t = df
		u = P
		v = Q
		x = dw
		y = D
		w = 19
		goto a
	}
	di = l3
	goto bM
bN:
	gY = l5
	goto bO
bP:
	m.StepsLeft = b - 1
	l7 = Fn279(m, d, z)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		h = bx
		i = by
		j = d
		k = z
		l = c9
		n = da
		o = c
		p = db
		q = dc
		r = dd
		s = de
		t = df
		u = P
		v = Q
		x = dw
		y = D
		w = 20
		goto a
	}
	gZ = l7
	goto bQ
bR:
	m.G0 = e + 112
	m.StepsLeft = b
	return bz
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 16855013
	mb = *(*int32)(unsafe.Add(a, _consts[5]))
	dl = mb
	dm = e + 48
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3887(m, dl, 16967051, dm)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		h = dl
		i = dm
		j = eN
		k = eO
		l = eP
		n = eQ
		o = c
		p = eR
		q = eS
		r = eT
		s = eU
		t = eV
		u = eW
		v = eX
		x = fn
		y = fo
		w = 21
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 16831398
	mg = *(*int32)(unsafe.Add(a, _consts[5]))
	dn = mg
	do = e - -64
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3887(m, dn, 16967051, do)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		h = dn
		i = do
		j = eY
		k = eZ
		l = e0
		n = e1
		o = c
		p = e2
		q = e3
		r = e4
		s = e5
		t = e6
		u = e7
		v = e8
		x = fp
		y = fq
		w = 22
		goto a
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	ml = *(*int32)(unsafe.Add(a, _consts[6]))
	dq = ml
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3887(m, dq, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		h = dq
		i = bA
		j = bB
		k = bC
		l = bD
		n = bE
		o = c
		p = bF
		q = bG
		r = bH
		s = bI
		t = bJ
		u = bK
		v = bL
		x = bQ
		y = bR
		w = 23
		goto a
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	mq = *(*int32)(unsafe.Add(a, _consts[6]))
	e9 = mq
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn3887(m, e9, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		h = e9
		i = g5
		j = g6
		k = g7
		l = g8
		n = g9
		o = c
		p = ha
		q = hb
		r = hc
		s = hd
		t = he
		u = hf
		v = hg
		x = ho
		y = hp
		w = 24
		goto a
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, i7, i8, i9, ja, jb, ad, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var c, T, w, fj, fk, bM, fl, bN, d, jl, jm, jn, jo, jp, jq, jr int32
	var f, js, jt, fm, fn, ju, bO, aX, x, jv, jw, fo, fp, fq, dt, du int32
	var jx, fr, jy, jz, bP, jA, jB, fs, ft, H, jC, fu, fv, P, U, V int32
	var jD, fw, jE, jF, jG, jH, jI, jJ, dv, jK, aY, dw, fx, dx, aE, aF int32
	var jL, dy, fy, bQ, dz, fz, dA, dB, jM, jN, bR, jO, dC, jP, jQ, jR int32
	var jS, jT, bS, jU, jV, jW, jX, R, bT, fA, fB, jY, jZ, j0, j1, j2 int32
	var j3, j4, aZ, j5, j6, fC, bU, j7, fD, j8, bV, a0, a1, j9, ka, bW int32
	var kb, fE, kc, kd, ke, bX, kf, kg, fF, kh, dD, ki, kj, kk, bY, a2 int32
	var kl, fG, km, kn, fH, ko, kp, fI, dE, kq, kr, ks, fJ, fK, kt, ku int32
	var fL, kv, bZ, b0, b1, kw, kx, ky, kz, kA, kB, b2, kC, kD, kE, fM int32
	var fN, kF, dF, kG, kH, fO, fP, kI, fQ, kJ, Q, kK, kL, kM, b3, kN int32
	var kO, fR, fS, fT, dG, b4, kP, kQ, kR, b5, kS, kT, fU, aa, fV, kU int32
	var ae, al, aG, kV, fW, kW, fX, kX, fY, dH, af, N, kY, dI, kZ, k0 int32
	var k1, k2, k3, dJ, k4, k5, k6, W, fZ, f0, k7, k8, k9, la, lb, lc int32
	var ld, f1, le, f2, lf, b6, dK, lg, lh, f3, li, b7, lj, f4, lk, ll int32
	var dL, lm, ln, f5, b8, f6, lo, dM, f7, lp, lq, f8, b9, lr, ls, lt int32
	var lu, lv, lw, lx, dN, ly, lz, lA, dO, lB, as, lC, lD, ca, lE, f9 int32
	var lF, cb, aH, lG, ga, gb, cc, lH, dP, lI, lJ, lK, lL, lM, dQ, lN int32
	var lO, lP, X, gc, gd, lQ, lR, lS, lT, lU, lV, lW, ge, lX, gf, lY int32
	var cd, dR, lZ, l3, gg, l4, ce, l5, gh, l6, l7, dS, l8, l9, gi, cf int32
	var gj, ma, dT, gk, mb, mc, gl, cg, md, me, mf, mg, mh, mi, mj, dU int32
	var mk, ml, mm, dV, mn, dW, mo, ch, ci, mp, cj, mq, mr, ms, dX, mt int32
	var at, au, gm, B, mu, mv, a3, gn, mw, a4, mx, my, mz, mA, mB, a5 int32
	var mC, mD, mE, mF, mG, ag, gp, gq, gr, gs, mH, mI, mJ, mK, mL, mM int32
	var mN, dY, mO, mP, gt, mQ, mR, mS, ck, cl, a6, dZ, mT, gu, mU, mV int32
	var cm, mW, d0, mX, mY, gv, d1, mZ, gw, m0, m1, gx, m2, m3, m4, gy int32
	var gz, gA, m5, m6, m7, m8, m9, na, a7, nb, nc, nd, ne, nf, ng, gB int32
	var av, cn, co, nh, gC, d2, gD, gE, gF, ni, nj, gG, d3, cp, d4, cq int32
	var cr, cs, nk, gH, nl, nm, nn, no, np, d5, nq, nr, ns, ct, d6, gI int32
	var nt, nu, nv, nw, nx, ny, nz, gJ, nA, nB, d7, nC, gK, nD, nE, gL int32
	var nF, nG, nH, nI, nJ, nK, nL, d8, nM, nN, nO, gM, nP, d9, nQ, a8 int32
	var gN, a9, ba, bb, nR, nS, gO, ea, eb, ec, ed, ee, nT, gP, nU, nV int32
	var nW, nX, nY, ef, nZ, n0, n1, cu, eg, gQ, n2, n3, n4, n5, n6, n7 int32
	var n8, gR, n9, oa, eh, ob, gS, oc, od, gT, oe, of, og, oh, oi, oj int32
	var ok, ei, ol, om, on, gU, oo, gV, cv, ej, ek, cw, cx, op, cy, oq int32
	var or, os, gW, gX, gY, gZ, g0, g1, ot, D, am, ab, bc, g2, cz, cA int32
	var ou, ov, cB, ow, ox, g3, g4, g5, el, cC, oy, oz, oA, cD, oB, oC int32
	var g6, an, g7, oD, ac, ah, aw, g8, oE, g9, oF, ha, hb, hc, em, cE int32
	var en, cF, hd, eo, ep, oG, eq, he, hf, v, Y, K, hg, aI, cG, ao int32
	var oH, oI, cH, oJ, oK, hh, hi, hj, er, es, oL, oM, oN, cI, oO, oP int32
	var hk, hl, S, oQ, hm, et, eu, L, I, oR, bd, cJ, hn, oS, ho, hp int32
	var oT, cK, oU, hq, hr, cL, oV, ev, oW, oX, oY, oZ, o0, ew, o1, o2 int32
	var o3, Z, hs, ht, o4, o5, o6, o7, o8, o9, pa, hu, pb, hv, pc, cM int32
	var ex, pd, pe, hw, pf, cN, pg, hx, ph, pi, ey, pj, pk, hy, cO, hz int32
	var pl, ez, hA, pm, pn, hB, cP, po, pp, pq, pr, ps, pt, pu, eA, pv int32
	var pw, px, eB, py, eC, pz, cQ, cR, pA, be, pB, pC, pD, eD, pE, bf int32
	var hC, bg, pF, hD, cS, cT, pG, bh, pH, pI, pJ, pK, pL, bi, pM, pN int32
	var pO, pP, pQ, ai, hE, hF, hG, hH, pR, pS, pT, pU, pV, pW, pX, eE int32
	var pY, pZ, hI, p0, p1, p2, cU, cV, bj, eF, p3, hJ, p4, p5, cW, p6 int32
	var eG, p7, p8, hK, eH, p9, hL, qa, qb, hM, qc, qd, qe, hN, hO, hP int32
	var qf, qg, qh, qi, qj, qk, bk, ql, qm, qn, qo, qp, bl, hQ, cX, cY int32
	var cZ, ax, c0, c1, qq, qr, c2, qs, bm, qt, qu, qv, qw, qx, bn, qy int32
	var qz, qA, qB, qC, aj, hR, hS, hT, hU, qD, qE, qF, qG, qH, qI, qJ int32
	var eI, qK, qL, hV, qM, qN, qO, c3, c4, bo, eJ, qP, hW, qQ, qR, c5 int32
	var qS, eK, qT, qU, hX, eL, qV, hY, qW, qX, hZ, qY, qZ, q0, h0, h1 int32
	var h2, q1, q2, q3, q4, q5, q6, bp, q7, q8, q9, ra, rb, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, rc, ay, ap, aJ, A, bq, br, bs, E, rd, ib int32
	var az, aA, c6, J, re, ic, rf, rg, aB, F, G, rh, bt, ri, id, rj int32
	var ie, rk, rl, rm, rn, ro, eM, rp, rq, rr, c7, eN, ig, rs, rt, ru int32
	var rv, rw, rx, ry, ih, rz, rA, eO, rB, ii, rC, rD, ij, rE, rF, rG int32
	var rH, rI, rJ, rK, eP, rL, rM, rN, ik, rO, bu, rP, bv, rQ, rR, rS int32
	var eQ, rT, bw, eR, eS, rU, il, rV, rW, rX, rY, rZ, eT, r0, r1, r2 int32
	var c8, eU, im, r3, r4, r5, r6, r7, r8, r9, in, sa, sb, eV, sc, io int32
	var sd, se, ip, sf, sg, sh, si, sj, sk, sl, eW, sm, sn, so, iq, sp int32
	var bx, sq, by, sr, ss, st, eX, su, aK, eY, c9, sv, sw, bz, ir, sx int32
	var is, sy, sz, sA, sB, sC, eZ, sD, sE, sF, da, e0, it, sG, sH, sI int32
	var sJ, sK, sL, sM, iu, sN, sO, e1, sP, iv, sQ, sR, iw, sS, sT, sU int32
	var sV, sW, sX, sY, e2, sZ, s0, s1, ix, s2, bA, s3, bB, s4, s5, s6 int32
	var e3, s7, bC, e4, e5, s8, iy, s9, ta, tb, tc, td, e6, te, tf, tg int32
	var db, e7, iz, th, ti, tj, tk, tl, tm, tn, iA, to, tp, e8, tq, iB int32
	var tr, ts, iC, tt, tu, tv, tw, tx, ty, tz, e9, tA, tB, tC, iD, tD int32
	var bD, tE, bE, tF, tG, tH, fa, tI, fb, iE, fc, bF, fd, tJ, iF, iG int32
	var aL, aM, aN, aC, aO, aP, aQ, aR, tK, e, y, g, z, t, u, h int32
	var i, tL, tM, tN, dc, aS, tO, tP, tQ, tR, dd, tS, iH, tT, tU, tV int32
	var tW, tX, de, tY, tZ, t0, t1, df, fe, ff, iI, t2, t3, t4, t5, t6 int32
	var t7, t8, iJ, t9, ua, fg, ub, iK, uc, ud, iL, ue, uf, ug, uh, ui int32
	var uj, uk, dg, ul, um, un, iM, uo, dh, up, uq, ur, di, bG, us, iN int32
	var ut, uu, uv, uw, ux, uy, bH, uz, uA, uB, uC, uD, aT, uE, uF, uG int32
	var uH, uI, uJ, O, aD, iO, iP, iQ, iR, uK, uL, uM, uN, uO, uP, uQ int32
	var bI, uR, uS, iS, iT, iU, aq, aU, dj, bJ, uT, dk, uU, uV, bK, aV int32
	var uW, iV, uX, uY, bL, uZ, u0, iW, u1, dl, u2, u3, dm, u4, iX, u5 int32
	var u6, fh, u7, u8, u9, va, iY, iZ, i0, i1, vb, i2, i3, i4, i5, vc int32
	var vd, fi, ve, vf, vg, dn, do, dp, dq, dr, ds, vh, vi, vj, vk, vl int32
	var vm, aW, vn, vo, vp, vq, vr, i6, C, vs, j, k, l, n, o, p int32
	var q, r, s, vt, vu, vv, vw, vx, vy, ak, vz, vA, vB int32
	_, _ = ut, u9
	ar = 0
	i7 = m.G1
	if i7 == 2 {
		goto V
	}
	c = l0
	T = l1
	w = l2
	fj = ar
	fk = ar
	bM = ar
	fl = ar
	bN = ar
	d = ar
W:
	jl = m.G1
	if jl == 2 {
		goto X
	}
	f = ar
Y:
	js = m.G1
	if js == 0 {
		goto Z
	}
	bO = fj
	aX = fk
	x = fl
aa:
	jv = m.G1
	if jv == 0 {
		goto ab
	}
	du = bO
ac:
	jx = m.G1
	fr = 0
	if base.B2i32(jx == fr)|base.B2i32(f == fr) != 0 {
		goto ad
	}
	bP = du
ae:
	jA = m.G1
	if jA == 0 {
		goto af
	}
	fs = aX
ag:
	ft = bP
	H = fs
ah:
	jC = m.G1
	if jC == 0 {
		goto ai
	}
	P = ft
	U = bM
	V = bN
aj:
	jD = m.G1
	if jD == 0 {
		goto ak
	}
	bR = T
al:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
	dF = bR
an:
	kG = m.G1
	if kG == 0 {
		goto ao
	}
	fP = dF
ap:
	kI = m.G1
	if kI == 0 {
		goto aq
	}
	fQ = fP
ar:
	kJ = m.G1
	if kJ == 0 {
		goto as
	}
	Q = fQ
at:
	kK = m.G1
	if kK == 0 {
		goto au
	}
	b3 = H
av:
	kN = m.G1
	if kN == 0 {
		goto aw
	}
	b4 = b3
ax:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(f == 2) != 0 {
		goto ay
	}
	b5 = P
az:
	kS = m.G1
	if kS == 0 {
		goto aA
	}
	fU = b5
aB:
	aa = fU
	fV = b4
aC:
	kU = m.G1
	if kU == 0 {
		goto aD
	}
	dH = fV
	af = U
	N = V
aE:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
	as = dH
aG:
	lC = m.G1
	if lC == 0 {
		goto aH
	}
	ca = aa
aI:
	lE = m.G1
	if lE == 0 {
		goto aJ
	}
	cb = ca
	aH = as
aK:
	lG = m.G1
	if lG == 0 {
		goto aL
	}
	cc = cb
aM:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(f == 4) != 0 {
		goto aN
	}
	dW = Q
aO:
	mo = m.G1
	if mo == 0 {
		e = c
		y = dW
		g = w
		z = cc
		t = aH
		u = af
		h = N
		i = d
		goto b
	}
	ch = dW
	ci = cc
q:
	mp = m.G1
	if mp != 0 {
		goto aP
	}
	cj = ch | 2
aQ:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(f == 5) != 0 {
		goto aR
	}
	dX = c
aS:
	mt = m.G1
	if mt == 0 {
		goto aT
	}
	at = dX
	au = cj
	gm = ci
	B = aH
aU:
	mu = m.G1
	mv = m.G1
	if mv != 0 {
		goto aV
	}
	a3 = base.B2i32(uint32(B) < 128)
aW:
	if a3 != 0 {
		goto aX
	}
	gn = 1
aY:
	if gn != 0 {
		goto aZ
	}
a0:
	ng = m.G1
	if ng == 0 {
		goto a1
	}
	cn = a3
	co = af
a2:
	nh = m.G1
	if nh == 0 {
		goto a3
	}
	cp = at
	d4 = au
	cq = w
	cr = cn
	cs = co
a4:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(f == 7) != 0 {
		goto a5
	}
	d9 = d4
a6:
	nQ = m.G1
	if nQ == 0 {
		cv = cp
		ej = d9
		ek = cq
		cw = cr
		cx = cs
		goto a7
	}
	a8 = cp
	gN = d9
	a9 = cq
	ba = cr
	bb = cs
a8:
	nR = m.G1
	if nR == 0 {
		goto a9
	}
	ea = a8
	eb = gN
	ec = a9
	ed = ba
	ee = bb
ba:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 8) != 0 {
		goto bb
	}
	gV = eb
bc:
	cv = ea
	ej = gV
	ek = ec
	cw = ed
	cx = ee
a7:
	op = m.G1
	if op == 0 {
		goto bd
	}
	cy = ej
be:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(f == 9) != 0 {
		goto bf
	}
	gW = cv
bg:
	gX = gW
	gY = cy
	gZ = ek
	g0 = cw
	g1 = cx
bh:
	ot = m.G1
	if ot == 0 {
		goto bi
	}
	D = gX
	am = gY
	ab = gZ
	bc = g0
	g2 = B
	cz = g1
	cA = N
bj:
	ou = m.G1
	if ou == 0 {
		goto bk
	}
	cB = g2
bl:
	ow = m.G1
	if ow == 0 {
		goto bm
	}
	cC = cB
bn:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 10) != 0 {
		goto bo
	}
	cD = bc
bp:
	oB = m.G1
	if oB == 0 {
		goto bq
	}
	g6 = cD
br:
	an = g6
	g7 = cC
bs:
	oD = m.G1
	if oD == 0 {
		goto bt
	}
	em = D
	cE = am
	en = ab
	cF = an
	hd = g7
	eo = cz
	ep = cA
bu:
	oG = m.G1
	if oG == 0 {
		goto bv
	}
	he = cF
	hf = hd
bw:
	v = em
	Y = cE
	K = en
	hg = he
	aI = hf
	cG = eo
	ao = ep
bx:
	oH = m.G1
	if oH == 0 {
		goto by
	}
	cH = hg
bz:
	oJ = m.G1
	if oJ == 0 {
		goto bA
	}
	es = cH
bB:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(f == 11) != 0 {
		goto bC
	}
	cI = es
bD:
	oO = m.G1
	if oO == 0 {
		goto bE
	}
	hk = aI
bF:
	hl = cI
	S = hk
bG:
	oQ = m.G1
	if oQ == 0 {
		goto bH
	}
	eu = hl
	L = cG
	I = d
bI:
	oR = m.G1
	if oR == 0 {
		goto bJ
	}
	cK = eu
bK:
	oU = m.G1
	if oU == 0 {
		goto bL
	}
	cL = cK
bM:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(f == 12) != 0 {
		goto bN
	}
	eC = Y
bO:
	pz = m.G1
	if pz == 0 {
		e = v
		y = eC
		g = K
		z = cL
		t = S
		u = L
		h = ao
		i = I
		goto b
	}
	cQ = eC
	cR = cL
r:
	pA = m.G1
	if pA != 0 {
		goto bP
	}
	be = cQ | 1
bQ:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(f == 13) != 0 {
		goto bR
	}
	eD = cR
bS:
	pE = m.G1
	if pE == 0 {
		aL = v
		aM = be
		aN = K
		aC = eD
		aO = S
		aP = L
		aQ = ao
		aR = I
		goto d
	}
	bf = be
	hC = eD
	bg = ao
bT:
	pF = m.G1
	if pF == 0 {
		goto bU
	}
	cS = hC
	cT = S
bV:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(f == 14) != 0 {
		goto bW
	}
bX:
	qp = m.G1
	if qp == 0 {
		e = v
		y = bf
		g = K
		z = cS
		t = cT
		u = L
		h = bg
		i = I
		goto b
	}
	bl = v
	hQ = bf
	cX = K
	cY = cS
	cZ = cT
	ax = L
	c0 = bg
	c1 = I
bY:
	qq = m.G1
	if qq == 0 {
		goto bZ
	}
	c2 = hQ
b0:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(f == 15) != 0 {
		goto b1
	}
b2:
	rb = m.G1
	if rb == 0 {
		e = bl
		y = c2
		g = cX
		z = cY
		t = cZ
		u = ax
		h = c0
		i = c1
		goto b
	}
	h3 = bl
	h4 = c2
	h5 = cX
	h6 = cY
	h7 = cZ
	h8 = ax
	h9 = c0
	ia = c1
b3:
	rc = m.G1
	if rc == 0 {
		goto b4
	}
	ay = h3
	ap = h4
	aJ = h5
	A = h6
	bq = h7
	br = h8
	bs = h9
	E = ia
g:
	rd = m.G1
	if rd == 0 {
		goto b5
	}
	aA = bq
	c6 = br
	J = bs
b6:
	re = m.G1
	if re == 0 {
		goto b7
	}
	aB = ay
	F = aJ
	G = c6
b8:
	rh = m.G1
	if rh == 0 {
		goto b9
	}
	bt = ap
ca:
	ri = m.G1
	if bt != 0 {
		goto cb
	}
	id = 1
cc:
	if id != 0 {
		goto cd
	}
	bw = aB
	eR = bt
	eS = aA
ce:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(f == 18) != 0 {
		goto cf
	}
	bx = eS
cg:
	sq = m.G1
	if sq == 0 {
		goto ch
	}
	by = eR
ci:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(f == 19) != 0 {
		goto cj
	}
	eX = bw
ck:
	su = m.G1
	if su == 0 {
		aL = eX
		aM = by
		aN = F
		aC = A
		aO = bx
		aP = G
		aQ = J
		aR = E
		goto d
	}
	aK = eX
	eY = by
	c9 = bx
cl:
	sv = m.G1
	sw = m.G1
	if sw != 0 {
		goto cm
	}
	bz = base.B2i32(eY == 0)
cn:
	if bz != 0 {
		goto co
	}
	ir = 1
cp:
	if ir != 0 {
		goto cq
	}
	bC = aK
	e4 = bz
	e5 = c9
cr:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(f == 22) != 0 {
		goto cs
	}
	bD = e5
ct:
	tE = m.G1
	if tE == 0 {
		goto cu
	}
	bE = e4
cv:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(f == 23) != 0 {
		goto cw
	}
	fa = bC
cx:
	tI = m.G1
	if tI == 0 {
		aL = fa
		aM = bE
		aN = F
		aC = A
		aO = bD
		aP = G
		aQ = J
		aR = E
		goto d
	}
	fb = fa
	iE = bE
	fc = F
	bF = bD
	fd = G
cy:
	tJ = m.G1
	if tJ == 0 {
		goto cz
	}
	iG = iE
cA:
	aL = fb
	aM = iG
	aN = fc
	aC = A
	aO = bF
	aP = fd
	aQ = J
	aR = E
d:
	tK = m.G1
	if tK == 0 {
		goto cB
	}
	e = aL
	y = aM
	g = aN
	z = aC
	t = aO
	u = aP
	h = aQ
	i = aR
b:
	tL = m.G1
	if tL == 0 {
		goto cC
	}
	dc = y
	aS = z
cD:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(f == 24) != 0 {
		goto cE
	}
cF:
	tQ = m.G1
	if tQ == 0 {
		goto cG
	}
	dd = dc
cH:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(f == 25) != 0 {
		goto cI
	}
	dh = t
cJ:
	up = m.G1
	if up == 0 {
		goto cK
	}
	di = dd
	bG = u
cL:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(f == 26) != 0 {
		goto cM
	}
cN:
	uv = m.G1
	if uv == 0 {
		goto cO
	}
cP:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(f == 27) != 0 {
		goto cQ
	}
cR:
	vr = m.G1
	if vr != 0 {
		goto cS
	}
	i6 = 0
cT:
	C = i6
c:
	vs = m.G1
	if vs == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 36
	jb = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(ad)))
	jd = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	je = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	ji = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c = jc
	T = jk
	w = jd
	fj = je
	fk = jf
	bM = jg
	fl = jh
	bN = ji
	d = jj
	goto W
a:
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = s
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 4
	vy = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = j
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = r
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 36
	m.StepsLeft = b
	return 0
X:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	f = jr
	goto Y
Z:
	jt = m.G0
	fm = jt - 96
	m.G0 = fm
	fn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bO = base.B2i32(uint32(ju) <= uint32(fn))
	aX = fn
	x = fm
	goto aa
ab:
	if bO != 0 {
		dt = bO
		goto s
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	fo = jw & 64
	if fo != 0 {
		dt = fo
		goto s
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fq = base.B2i32(uint32(fp) < 2)
	if uint32(fp) < 2 {
		ft = fq
		H = aX
		goto ah
	}
	dt = fq
s:
	du = dt
	goto ac
ad:
	m.StepsLeft = b - 1
	jy = Fn824(m, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		j = c
		k = T
		l = w
		n = du
		o = aX
		p = bM
		q = bN
		r = d
		s = 0
		goto a
	}
	bP = jy
	goto ae
af:
	if bP != 0 {
		e = c
		y = T
		g = w
		z = bP
		t = aX
		u = bM
		h = bN
		i = d
		goto b
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fs = jB
	goto ag
ai:
	fu = H + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fu
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	P = fu
	U = fv
	V = fv - 13
	goto aj
ak:
	switch V {
	case 0:
		goto cV
	default:
		bl = c
		hQ = T
		cX = w
		cY = P
		cZ = H
		ax = U
		c0 = V
		c1 = d
		goto bY
	case 35, 36, 37, 38, 39, 40, 41, 42:
		goto cW
	case 54:
		D = c
		am = T
		ab = w
		bc = P
		g2 = H
		cz = U
		cA = V
		goto bj
	case 64:
		Q = T
		goto at
	case 79:
		C = U
		goto c
	case 84:
		goto cX
	case 85:
		fP = T
		goto ap
	case 86:
		em = c
		cE = T
		en = w
		cF = P
		hd = H
		eo = U
		ep = V
		goto bu
	case 88:
		goto cY
	case 89:
		goto cZ
	case 97:
		goto t
	case 101:
		goto c0
	case 102:
		fQ = T
		goto ar
	case 103:
		h3 = c
		h4 = T
		h5 = w
		h6 = P
		h7 = H
		h8 = U
		h9 = V
		ia = d
		goto b3
	case 105:
		goto c1
	case 107:
	}
	bR = x + 92
	goto al
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	jH = jG & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(H) <= uint32(jI) {
		aY = H
		goto j
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if jJ != 10 {
		aY = H
		goto j
	}
	dv = H - 1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if jK != 13 {
		aY = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dv
	aY = dv
j:
	dw = 8
	fx = x + 88
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	dx = 3
	aE = 0
	aF = aY
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	dy = int32(*(*int8)(unsafe.Add(a, uint32(jL)+uint32(_consts[9]))))
	if dy == -1 {
		goto c2
	}
	if dw <= dy {
		goto c3
	}
	fy = dw * aE
	bQ = fy + dy
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(dw)*base.I64_extend_i32_u(aE))>>32) == 0)&base.B2i32(uint32(fy) <= uint32(bQ)) == 0 {
		goto c4
	}
c5:
	dz = aF + 1
	if dx < 0 {
		aE = bQ
		aF = dz
		goto u
	}
	fz = dx - 1
	if fz != 0 {
		dx = fz
		aE = bQ
		aF = dz
		goto u
	}
	dA = bQ
	dB = dz
v:
	*(*int32)(unsafe.Add(a, uint32(x+92))) = dB - aY
	jM = *(*int32)(unsafe.Add(a, uint32(x)+92))
	jN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jM + jN
	C = dA
	goto c
cY:
	C = 27
	goto c
cX:
	C = 7
	goto c
c1:
	C = 11
	goto c
cZ:
	C = 12
	goto c
c0:
	C = 13
	goto c
t:
	C = 10
	goto c
cV:
	fw = 13
	jE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(jE) <= uint32(P) {
		C = fw
		goto c
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if jF != 10 {
		C = fw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H + 2
	goto t
c2:
	dA = aE
	dB = aF
	goto v
c3:
	dA = aE
	dB = aF
	goto v
c4:
	*(*int32)(unsafe.Add(a, uint32(fx))) = 1
	goto c5
am:
	dC = 0
	jP = m.G1
	if jP == 2 {
		goto c6
	}
	R = c
	bT = bR
	fA = dC
	fB = dC
c7:
	jY = m.G1
	if jY == 2 {
		goto c8
	}
	aZ = dC
c9:
	j5 = m.G1
	if j5 == 0 {
		goto da
	}
	bV = bT
	a0 = fA
	a1 = fB
db:
	j9 = m.G1
	if j9 == 0 {
		goto dc
	}
	bW = bV
dd:
	kb = m.G1
	fE = 0
	if base.B2i32(kb == fE)|base.B2i32(aZ == fE) != 0 {
		goto de
	}
df:
	kd = m.G1
	if kd == 0 {
		goto dg
	}
	bX = bW
dh:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(aZ == 1) != 0 {
		goto di
	}
	dD = bX
dj:
	ki = m.G1
	if ki == 0 {
		goto dk
	}
	bY = dD
	a2 = a1
dl:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(aZ == 2) != 0 {
		goto dm
	}
	fH = bY
dn:
	ko = m.G1
	if ko == 0 {
		goto do
	}
	dE = fH
dp:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aZ == 3) != 0 {
		goto dq
	}
dr:
	ks = m.G1
	if ks == 0 {
		goto ds
	}
	fJ = dE
	fK = a2
dt:
	kt = m.G1
	if kt == 0 {
		goto du
	}
dv:
	fL = fK
dw:
	kv = m.G1
	if kv == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fN = 1
	kF = m.G1
	if kF == fN {
		j = c
		k = bR
		l = w
		n = P
		o = H
		p = U
		q = V
		r = d
		s = fN
		goto a
	}
	dF = fM
	goto an
c6:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 16
	jT = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(bS)))
	jV = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	R = jU
	bT = jX
	fA = jV
	fB = jW
	goto c7
h:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = b1
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = R
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = b0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 16
	fM = 0
	goto w
c8:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	aZ = j4
	goto c9
da:
	j6 = m.G0
	fC = 16
	bU = j6 - fC
	m.G0 = bU
	j7 = *(*int32)(unsafe.Add(a, uint32(R)+40))
	m.StepsLeft = b - 1
	fD = Fn8298(m, j7, 2, fC, bT, bU+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = fD
	j8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = j8
	a0 = bU
	a1 = fD
	goto db
dc:
	if bV != 0 {
		fJ = bV
		fK = a1
		goto dt
	}
	ka = *(*int32)(unsafe.Add(a, uint32(R)+156))
	bW = ka
	goto dd
de:
	m.StepsLeft = b - 1
	Fn835(m, R, bW, 2)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		bZ = bW
		b0 = a1
		b1 = 0
		goto h
	}
	goto df
dg:
	ke = *(*int32)(unsafe.Add(a, uint32(R)+156))
	bX = ke
	goto dh
di:
	m.StepsLeft = b - 1
	kg = Fn7436(m, 16874194, 18, bX)
	a = m.M
	b = m.StepsLeft
	fF = 1
	kh = m.G1
	if kh == fF {
		bZ = bX
		b0 = a1
		b1 = fF
		goto h
	}
	dD = kg
	goto dj
dk:
	kj = *(*int32)(unsafe.Add(a, uint32(R)+256))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dD
	kk = *(*int32)(unsafe.Add(a, _consts[10]))
	bY = kk
	a2 = kj
	goto dl
dm:
	fG = 1
	m.StepsLeft = b - 1
	km = Fn8516(m, a2, bY, fG, a0)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == fG {
		bZ = bY
		b0 = a2
		b1 = 2
		goto h
	}
	fH = km
	goto dn
do:
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(R)+240)))
	fI = kp | 4096
	*(*uint16)(unsafe.Add(a, uint32(R)+240)) = uint16(fI)
	dE = fI
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn686(m, R, 321)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		bZ = dE
		b0 = a2
		b1 = 3
		goto h
	}
	goto dr
ds:
	fL = 0
	goto dw
du:
	ku = *(*int32)(unsafe.Add(a, uint32(R)+40))
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = ku + fJ
	goto dv
dx:
	m.G0 = a0 + 16
	fM = fL
	goto w
ao:
	kH = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if kH != 0 {
		goto dy
	}
	fO = 0
dz:
	C = fO
	goto c
dy:
	fO = dF
	goto dz
aq:
	C = 8
	goto c
as:
	C = 32
	goto c
au:
	kL = base.B2i32(1 < uint32(Q))
	if 1 < uint32(Q) {
		e = c
		y = Q
		g = w
		z = P
		t = kL
		u = U
		h = V
		i = d
		goto b
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b3 = base.B2i32(uint32(kM) <= uint32(P))
	goto av
aw:
	if b3 != 0 {
		dG = b3
		goto x
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	fR = kO & 64
	if fR != 0 {
		dG = fR
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fT = base.B2i32(uint32(fS) < 2)
	if uint32(fS) < 2 {
		aa = P
		fV = fT
		goto aC
	}
	dG = fT
x:
	b4 = dG
	goto ax
ay:
	m.StepsLeft = b - 1
	kQ = Fn824(m, c)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		j = c
		k = Q
		l = w
		n = P
		o = b4
		p = U
		q = V
		r = d
		s = 2
		goto a
	}
	b5 = kQ
	goto az
aA:
	if b5 != 0 {
		e = c
		y = Q
		g = w
		z = b5
		t = b4
		u = U
		h = V
		i = d
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fU = kT
	goto aB
aD:
	ae = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aG = base.B2i32(al == 45)
	if aG != 0 {
		dH = al
		af = ae
		N = aG
		goto aE
	}
	kV = base.B2i32(al != 13)
	if al != 13 {
		e = c
		y = kV
		g = w
		z = aa
		t = al
		u = ae
		h = aG
		i = d
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kW = base.B2i32(uint32(fW) <= uint32(ae))
	if uint32(fW) <= uint32(ae) {
		e = c
		y = kW
		g = w
		z = aa
		t = al
		u = ae
		h = aG
		i = d
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	kX = base.B2i32(fX != 10)
	if fX != 10 {
		e = c
		y = kX
		g = w
		z = aa
		t = al
		u = ae
		h = aG
		i = d
		goto b
	}
	fY = aa + 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fY
	e = c
	y = fY
	g = w
	z = aa
	t = al
	u = ae
	h = aG
	i = d
	goto b
aF:
	dI = 0
	kZ = m.G1
	if kZ == 2 {
		goto dA
	}
	W = c
	fZ = dI
	f0 = dI
dB:
	k7 = m.G1
	if k7 == 2 {
		goto dC
	}
	f1 = dI
dD:
	le = m.G1
	if le == 0 {
		goto dE
	}
	b6 = fZ
	dK = f0
dF:
	lg = m.G1
	if lg == 0 {
		goto dG
	}
	b7 = dK
dH:
	lj = m.G1
	f4 = 0
	if base.B2i32(lj == f4)|base.B2i32(f1 == f4) != 0 {
		goto dI
	}
	dL = b6
dJ:
	lm = m.G1
	if lm == 0 {
		goto dK
	}
	f5 = dL
dL:
	b8 = f5
	f6 = b7
dM:
	lo = m.G1
	if lo == 0 {
		goto dN
	}
	f8 = f6
dO:
	b9 = f8
k:
	lr = m.G1
	if lr == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lB = m.G1
	if lB == 1 {
		j = c
		k = Q
		l = w
		n = aa
		o = dH
		p = af
		q = N
		r = d
		s = 3
		goto a
	}
	as = dO
	goto aG
dA:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 12
	k3 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	k5 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	W = k4
	fZ = k6
	f0 = k5
	goto dB
dQ:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = 0
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = W
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = b6
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 12
	dO = 0
	goto l
dC:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	f1 = ld
	goto dD
dE:
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	lf = *(*int32)(unsafe.Add(a, uint32(W)+44))
	b6 = f2
	dK = base.B2i32(uint32(lf) <= uint32(f2))
	goto dF
dG:
	if dK != 0 {
		goto y
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(W)+240)))
	if lh&64 != 0 {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	li = base.B2i32(uint32(f3) < 2)
	if uint32(f3) < 2 {
		b8 = b6
		f6 = li
		goto dM
	}
y:
	b7 = -1
	goto dH
dI:
	m.StepsLeft = b - 1
	lk = Fn824(m, W)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		goto dQ
	}
	dL = lk
	goto dJ
dK:
	if dL != 0 {
		b9 = b7
		goto k
	}
	ln = *(*int32)(unsafe.Add(a, uint32(W)+40))
	f5 = ln
	goto dL
dN:
	dM = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = dM
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if f7 != 13 {
		b9 = f7
		goto k
	}
	lp = *(*int32)(unsafe.Add(a, uint32(W)+44))
	if uint32(lp) <= uint32(dM) {
		goto dR
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if lq != 10 {
		b9 = 13
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = b8 + 2
	f8 = 10
	goto dO
dR:
	dO = 13
	goto l
dP:
	dO = b9
	goto l
aH:
	lD = base.B2i32(as == -1)
	if as == -1 {
		e = c
		y = Q
		g = w
		z = lD
		t = as
		u = af
		h = N
		i = d
		goto b
	}
	ca = base.B2i32(as != 92)
	goto aI
aJ:
	if ca != 0 {
		at = c
		au = Q
		gm = ca
		B = as
		goto aU
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cb = base.B2i32(uint32(lF) <= uint32(f9))
	aH = f9
	goto aK
aL:
	if cb != 0 {
		ch = Q
		ci = cb
		goto q
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	gb = base.B2i32(ga|32 != 117)
	if ga|32 != 117 {
		ch = Q
		ci = gb
		goto q
	}
	cc = gb
	goto aM
aN:
	dP = 0
	lI = m.G1
	if lI == 2 {
		goto dS
	}
	X = c
	gc = dP
	gd = dP
dT:
	lQ = m.G1
	if lQ == 2 {
		goto dU
	}
	ge = dP
dV:
	lX = m.G1
	if lX == 0 {
		goto dW
	}
	cd = gc
	dR = gd
dX:
	lZ = m.G1
	if lZ == 0 {
		goto dY
	}
	ce = dR
dZ:
	l5 = m.G1
	gh = 0
	if base.B2i32(l5 == gh)|base.B2i32(ge == gh) != 0 {
		goto d0
	}
	dS = cd
d1:
	l8 = m.G1
	if l8 == 0 {
		goto d2
	}
	gi = dS
d3:
	cf = gi
	gj = ce
d4:
	ma = m.G1
	if ma == 0 {
		goto d5
	}
	gl = gj
d6:
	cg = gl
m:
	md = m.G1
	if md == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mn = m.G1
	if mn == 1 {
		j = c
		k = Q
		l = w
		n = cc
		o = aH
		p = af
		q = N
		r = d
		s = 4
		goto a
	}
	dW = dV
	goto aO
dS:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 12
	lM = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(dQ)))
	lO = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	X = lN
	gc = lP
	gd = lO
	goto dT
d8:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = 0
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = X
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = cd
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 12
	dV = 0
	goto n
dU:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	ge = lW
	goto dV
dW:
	gf = *(*int32)(unsafe.Add(a, uint32(X)+40))
	lY = *(*int32)(unsafe.Add(a, uint32(X)+44))
	cd = gf
	dR = base.B2i32(uint32(lY) <= uint32(gf))
	goto dX
dY:
	if dR != 0 {
		goto z
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+240)))
	if l3&64 != 0 {
		goto z
	}
	gg = *(*int32)(unsafe.Add(a, uint32(X)+32))
	l4 = base.B2i32(uint32(gg) < 2)
	if uint32(gg) < 2 {
		cf = cd
		gj = l4
		goto d4
	}
z:
	ce = -1
	goto dZ
d0:
	m.StepsLeft = b - 1
	l6 = Fn824(m, X)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		goto d8
	}
	dS = l6
	goto d1
d2:
	if dS != 0 {
		cg = ce
		goto m
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(X)+40))
	gi = l9
	goto d3
d5:
	dT = cf + 1
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = dT
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if gk != 13 {
		cg = gk
		goto m
	}
	mb = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if uint32(mb) <= uint32(dT) {
		goto d9
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if mc != 10 {
		cg = 13
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = cf + 2
	gl = 10
	goto d6
d9:
	dV = 13
	goto n
d7:
	dV = cg
	goto n
aP:
	cj = ch
	goto aQ
aR:
	m.StepsLeft = b - 1
	mr = Fn846(m, c, cj, w)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		j = c
		k = cj
		l = w
		n = ci
		o = aH
		p = af
		q = N
		r = d
		s = 5
		goto a
	}
	dX = mr
	goto aS
aT:
	C = dX | 128
	goto c
aV:
	a3 = gm
	goto aW
aX:
	gn = mu
	goto aY
aZ:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(f == 6) != 0 {
		goto ea
	}
eb:
	nf = m.G1
	if nf == 0 {
		e = at
		y = au
		g = w
		z = a3
		t = B
		u = af
		h = N
		i = d
		goto b
	}
	goto a0
ea:
	a4 = 0
	mx = m.G1
	if mx == 2 {
		goto ec
	}
	ag = at
	gp = a4
	gq = a4
	gr = a4
	gs = a4
ed:
	mH = m.G1
	if mH == 2 {
		goto ee
	}
	dY = a4
ef:
	mO = m.G1
	if mO == 0 {
		goto eg
	}
	ck = gp
	cl = gq
	a6 = gr
	dZ = gs
eh:
	mT = m.G1
	gu = 0
	if base.B2i32(mT == gu)|base.B2i32(dY == gu) != 0 {
		goto ei
	}
	cm = ck
ej:
	mW = m.G1
	if mW != 0 {
		goto ek
	}
	d0 = base.B2i32(0 < cm)
el:
	mX = m.G1
	if mX == 0 {
		goto em
	}
	d1 = cm
en:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(dY == 1) != 0 {
		goto eo
	}
ep:
	m1 = m.G1
	if m1 == 0 {
		goto A
	}
	gx = d1
eq:
	m2 = m.G1
	if m2 == 0 {
		goto er
	}
A:
	m4 = m.G1
	if m4 == 0 {
		goto es
	}
B:
	ne = m.G1
	if ne == 1 {
		j = at
		k = au
		l = w
		n = a3
		o = B
		p = af
		q = N
		r = d
		s = 6
		goto a
	}
	goto eb
ec:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 20
	mB = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(a5)))
	mD = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	mF = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	mG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ag = mC
	gp = mG
	gq = mD
	gr = mE
	gs = mF
	goto ed
C:
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = gA
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 4
	na = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = dZ
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 20
	goto B
ee:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	dY = mN
	goto ef
eg:
	mP = m.G0
	gt = mP - 16
	m.G0 = gt
	mQ = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	mR = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	mS = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	ck = mS - 1
	cl = mQ
	a6 = gt
	dZ = mR
	goto eh
ei:
	m.StepsLeft = b - 1
	mU = Fn3503(m, ck, cl, dZ)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		gy = ck
		gz = cl
		gA = 0
		goto C
	}
	cm = mU
	goto ej
ek:
	d0 = cl
	goto el
em:
	if d0 != 0 {
		gx = cm
		goto eq
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	gv = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	*(*int32)(unsafe.Add(a, uint32(a6))) = gv
	d1 = gv
	goto en
eo:
	m.StepsLeft = b - 1
	Fn865(m, ag, 16959247, a6)
	a = m.M
	b = m.StepsLeft
	gw = 1
	m0 = m.G1
	if m0 == gw {
		gy = d1
		gz = d0
		gA = gw
		goto C
	}
	goto ep
er:
	m3 = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = m3 + gx - 1
	goto A
es:
	m.G0 = a6 + 16
	goto B
a1:
	switch B - 9 {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	case 3:
		goto ew
	case 4:
		goto ex
	default:
		gB = 0
	case 23:
		goto ey
	}
ez:
	av = gB
e:
	cn = base.B2i32(av == 0)
	co = av
	goto a2
ew:
	gB = 102
	goto ez
ex:
	av = 114
	goto e
ev:
	av = 118
	goto e
et:
	av = 116
	goto e
eu:
	av = 110
	goto e
ey:
	av = 115
	goto e
a3:
	if cn != 0 {
		a8 = at
		gN = au
		a9 = w
		ba = cn
		bb = co
		goto a8
	}
	gC = 1
	d2 = co << (uint(gC) % 32)
	gD = d2 | gC
	gE = *(*int32)(unsafe.Add(a, _consts[11]))
	gF = *(*int32)(unsafe.Add(a, uint32(at)+256))
	ni = base.B2i32(au == 0)
	if au == 0 {
		d3 = ni
		goto D
	}
	nj = base.B2i32(uint32(B) < 32)
	if uint32(B) < 32 {
		d3 = nj
		goto D
	}
	gG = base.B2i32(B != 127)
	if B != 127 {
		ea = gF
		eb = gG
		ec = d2
		ed = gE
		ee = gD
		goto ba
	}
	d3 = gG
D:
	cp = gF
	d4 = d3
	cq = d2
	cr = gE
	cs = gD
	goto a4
a5:
	gH = 0
	nl = m.G1
	if nl == 2 {
		goto eA
	}
	ct = 16907126
	d6 = 36
	gI = gH
eB:
	nt = m.G1
	if nt == 2 {
		goto eC
	}
	gJ = gH
eD:
	nA = m.G1
	if nA == 0 {
		goto eE
	}
	d7 = gI
eF:
	nC = m.G1
	gK = 0
	if base.B2i32(nC == gK)|base.B2i32(gJ == gK) != 0 {
		goto eG
	}
	gL = ct
eH:
	nF = m.G1
	if nF == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nP = m.G1
	if nP == 1 {
		j = cp
		k = d4
		l = cq
		n = cr
		o = B
		p = cs
		q = N
		r = d
		s = 7
		goto a
	}
	d9 = gM
	goto a6
eA:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 12
	np = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(d5)))
	nr = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	ct = nq
	d6 = nr
	gI = ns
	goto eB
eJ:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = 0
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ct
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d7
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 12
	gM = 0
	goto E
eC:
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw - 4
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	gJ = nz
	goto eD
eE:
	nB = *(*int32)(unsafe.Add(a, _consts[12]))
	d7 = nB
	goto eF
eG:
	m.StepsLeft = b - 1
	nD = Fn7442(m, d7, ct, d6, 2)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		goto eJ
	}
	gL = nD
	goto eH
eI:
	gM = gL
	goto E
a9:
	nS = base.B2i32(uint32(B) < 32)
	if uint32(B) < 32 {
		e = a8
		y = nS
		g = a9
		z = ba
		t = B
		u = bb
		h = N
		i = d
		goto b
	}
	gO = base.B2i32(B != 127)
	if B != 127 {
		gX = a8
		gY = gO
		gZ = a9
		g0 = ba
		g1 = bb
		goto bh
	}
	e = a8
	y = gO
	g = a9
	z = ba
	t = B
	u = bb
	h = N
	i = d
	goto b
bb:
	gP = 0
	nU = m.G1
	if nU == 2 {
		goto eK
	}
	cu = 16907086
	eg = 39
	gQ = gP
eL:
	n2 = m.G1
	if n2 == 2 {
		goto eM
	}
	gR = gP
eN:
	n9 = m.G1
	if n9 == 0 {
		goto eO
	}
	eh = gQ
eP:
	ob = m.G1
	gS = 0
	if base.B2i32(ob == gS)|base.B2i32(gR == gS) != 0 {
		goto eQ
	}
	gT = cu
eR:
	oe = m.G1
	if oe == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oo = m.G1
	if oo == 1 {
		j = ea
		k = eb
		l = ec
		n = ed
		o = B
		p = ee
		q = N
		r = d
		s = 8
		goto a
	}
	gV = gU
	goto bc
eK:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 12
	nY = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(ef)))
	n0 = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	cu = nZ
	eg = n0
	gQ = n1
	goto eL
eT:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = 0
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = cu
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = eh
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 12
	gU = 0
	goto F
eM:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	gR = n8
	goto eN
eO:
	oa = *(*int32)(unsafe.Add(a, _consts[12]))
	eh = oa
	goto eP
eQ:
	m.StepsLeft = b - 1
	oc = Fn7442(m, eh, cu, eg, 2)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		goto eT
	}
	gT = oc
	goto eR
eS:
	gU = gT
	goto F
bd:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ej
	cy = x + 16
	goto be
bf:
	m.StepsLeft = b - 1
	or = Fn8516(m, cv, cw, 2, cy)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		j = cv
		k = cy
		l = ek
		n = cw
		o = B
		p = cx
		q = N
		r = d
		s = 9
		goto a
	}
	gW = or
	goto bg
bi:
	C = B | 128
	goto c
bk:
	ov = *(*int32)(unsafe.Add(a, uint32(D)+44))
	cB = base.B2i32(uint32(ov) <= uint32(bc))
	goto bl
bm:
	if cB != 0 {
		el = cB
		goto G
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(D)+240)))
	g3 = ox & 64
	if g3 != 0 {
		el = g3
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	g5 = base.B2i32(uint32(g4) < 2)
	if uint32(g4) < 2 {
		an = bc
		g7 = g5
		goto bs
	}
	el = g5
G:
	cC = el
	goto bn
bo:
	m.StepsLeft = b - 1
	oz = Fn824(m, D)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		j = D
		k = am
		l = ab
		n = bc
		o = cC
		p = cz
		q = cA
		r = d
		s = 10
		goto a
	}
	cD = oz
	goto bp
bq:
	if cD != 0 {
		e = D
		y = am
		g = ab
		z = cD
		t = cC
		u = cz
		h = cA
		i = d
		goto b
	}
	oC = *(*int32)(unsafe.Add(a, uint32(D)+40))
	g6 = oC
	goto br
bt:
	ac = an + 1
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ac
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	aw = base.B2i32(ah != 13)
	if aw == 0 {
		goto eU
	}
	hb = am & 1
	if hb != 0 {
		e = D
		y = am
		g = ab
		z = hb
		t = ac
		u = ah
		h = aw
		i = d
		goto b
	}
	hc = base.B2i32(ah == 45)
	if ah == 45 {
		v = D
		Y = am
		K = ab
		hg = hc
		aI = ac
		cG = ah
		ao = aw
		goto bx
	}
	e = D
	y = am
	g = ab
	z = hc
	t = ac
	u = ah
	h = aw
	i = d
	goto b
eU:
	g8 = *(*int32)(unsafe.Add(a, uint32(D)+44))
	oE = base.B2i32(uint32(g8) <= uint32(ac))
	if uint32(g8) <= uint32(ac) {
		e = D
		y = oE
		g = ab
		z = an
		t = ac
		u = ah
		h = aw
		i = d
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	oF = base.B2i32(g9 != 10)
	if g9 != 10 {
		e = D
		y = oF
		g = ab
		z = an
		t = ac
		u = ah
		h = aw
		i = d
		goto b
	}
	ha = an + 2
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ha
	e = D
	y = ha
	g = ab
	z = an
	t = ac
	u = ah
	h = aw
	i = d
	goto b
bv:
	eq = cE & 1
	if eq != 0 {
		e = em
		y = cE
		g = en
		z = eq
		t = cF
		u = eo
		h = ep
		i = d
		goto b
	}
	he = eq
	hf = cF
	goto bw
by:
	oI = *(*int32)(unsafe.Add(a, uint32(v)+44))
	cH = base.B2i32(uint32(oI) <= uint32(aI))
	goto bz
bA:
	if cH != 0 {
		er = cH
		goto H
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+240)))
	hh = oK & 64
	if hh != 0 {
		er = hh
		goto H
	}
	hi = *(*int32)(unsafe.Add(a, uint32(v)+32))
	hj = base.B2i32(uint32(hi) < 2)
	if uint32(hi) < 2 {
		hl = hj
		S = aI
		goto bG
	}
	er = hj
H:
	es = er
	goto bB
bC:
	m.StepsLeft = b - 1
	oM = Fn824(m, v)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		j = v
		k = Y
		l = K
		n = es
		o = aI
		p = cG
		q = ao
		r = d
		s = 11
		goto a
	}
	cI = oM
	goto bD
bE:
	if cI != 0 {
		e = v
		y = Y
		g = K
		z = cI
		t = aI
		u = cG
		h = ao
		i = d
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	hk = oP
	goto bF
bH:
	hm = S + 1
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = hm
	et = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if et != 63 {
		eu = base.B2i32(et == 92)
		L = et
		I = hm
		goto bI
	}
	C = 127
	goto c
bJ:
	if eu != 0 {
		oT = *(*int32)(unsafe.Add(a, uint32(v)+44))
		cK = base.B2i32(uint32(oT) <= uint32(I))
		goto bK
	}
	bd = 13
	cJ = base.B2i32(L != bd)
	if L != bd {
		bf = Y
		hC = bd
		bg = cJ
		goto bT
	}
	hn = *(*int32)(unsafe.Add(a, uint32(v)+44))
	oS = base.B2i32(uint32(hn) <= uint32(I))
	if uint32(hn) <= uint32(I) {
		ay = v
		ap = Y
		aJ = K
		A = bd
		bq = S
		br = oS
		bs = cJ
		E = I
		goto g
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	hp = base.B2i32(ho != 10)
	if ho != 10 {
		ay = v
		ap = Y
		aJ = K
		A = bd
		bq = S
		br = hp
		bs = cJ
		E = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = S + 2
	ay = v
	ap = Y
	aJ = K
	A = 10
	bq = S
	br = hp
	bs = cJ
	E = I
	goto g
bL:
	if cK != 0 {
		cQ = Y
		cR = cK
		goto r
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	hr = base.B2i32(hq|32 != 117)
	if hq|32 != 117 {
		cQ = Y
		cR = hr
		goto r
	}
	cL = hr
	goto bM
bN:
	ev = 0
	oW = m.G1
	if oW == 2 {
		goto eV
	}
	Z = v
	hs = ev
	ht = ev
eW:
	o4 = m.G1
	if o4 == 2 {
		goto eX
	}
	hu = ev
eY:
	pb = m.G1
	if pb == 0 {
		goto eZ
	}
	cM = hs
	ex = ht
e0:
	pd = m.G1
	if pd == 0 {
		goto e1
	}
	cN = ex
e2:
	pg = m.G1
	hx = 0
	if base.B2i32(pg == hx)|base.B2i32(hu == hx) != 0 {
		goto e3
	}
	ey = cM
e4:
	pj = m.G1
	if pj == 0 {
		goto e5
	}
	hy = ey
e6:
	cO = hy
	hz = cN
e7:
	pl = m.G1
	if pl == 0 {
		goto e8
	}
	hB = hz
e9:
	cP = hB
o:
	po = m.G1
	if po == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	py = m.G1
	if py == 1 {
		j = v
		k = Y
		l = K
		n = cL
		o = S
		p = L
		q = ao
		r = I
		s = 12
		goto a
	}
	eC = eB
	goto bO
eV:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 12
	o0 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	o2 = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	o3 = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	Z = o1
	hs = o3
	ht = o2
	goto eW
fb:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = 0
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = Z
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = cM
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 12
	eB = 0
	goto p
eX:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	hu = pa
	goto eY
eZ:
	hv = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	pc = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	cM = hv
	ex = base.B2i32(uint32(pc) <= uint32(hv))
	goto e0
e1:
	if ex != 0 {
		goto I
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+240)))
	if pe&64 != 0 {
		goto I
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	pf = base.B2i32(uint32(hw) < 2)
	if uint32(hw) < 2 {
		cO = cM
		hz = pf
		goto e7
	}
I:
	cN = -1
	goto e2
e3:
	m.StepsLeft = b - 1
	ph = Fn824(m, Z)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		goto fb
	}
	ey = ph
	goto e4
e5:
	if ey != 0 {
		cP = cN
		goto o
	}
	pk = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	hy = pk
	goto e6
e8:
	ez = cO + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = ez
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if hA != 13 {
		cP = hA
		goto o
	}
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if uint32(pm) <= uint32(ez) {
		goto fc
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if pn != 10 {
		cP = 13
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = cO + 2
	hB = 10
	goto e9
fc:
	eB = 13
	goto p
fa:
	eB = cP
	goto p
bP:
	be = cQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	pC = Fn846(m, v, be, K)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		j = v
		k = be
		l = K
		n = cR
		o = S
		p = L
		q = ao
		r = I
		s = 13
		goto a
	}
	eD = pC
	goto bS
bU:
	hD = base.B2i32(0 <= base.I32_extend8_s(L))
	if 0 <= base.I32_extend8_s(L) {
		ay = v
		ap = bf
		aJ = K
		A = L
		bq = hD
		br = L
		bs = bg
		E = I
		goto g
	}
	cS = L
	cT = hD
	goto bV
bW:
	bh = 0
	pH = m.G1
	if pH == 2 {
		goto fd
	}
	ai = v
	hE = bh
	hF = bh
	hG = bh
	hH = bh
fe:
	pR = m.G1
	if pR == 2 {
		goto ff
	}
	eE = bh
fg:
	pY = m.G1
	if pY == 0 {
		goto fh
	}
	cU = hE
	cV = hF
	bj = hG
	eF = hH
fi:
	p3 = m.G1
	hJ = 0
	if base.B2i32(p3 == hJ)|base.B2i32(eE == hJ) != 0 {
		goto fj
	}
	cW = cU
fk:
	p6 = m.G1
	if p6 != 0 {
		goto fl
	}
	eG = base.B2i32(0 < cW)
fm:
	p7 = m.G1
	if p7 == 0 {
		goto fn
	}
	eH = cW
fo:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(eE == 1) != 0 {
		goto fp
	}
fq:
	qb = m.G1
	if qb == 0 {
		goto J
	}
	hM = eH
fr:
	qc = m.G1
	if qc == 0 {
		goto fs
	}
J:
	qe = m.G1
	if qe == 0 {
		goto ft
	}
K:
	qo = m.G1
	if qo == 1 {
		j = v
		k = bf
		l = K
		n = cS
		o = cT
		p = L
		q = bg
		r = I
		s = 14
		goto a
	}
	goto bX
fd:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 20
	pL = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(pL)))
	pM = *(*int32)(unsafe.Add(a, uint32(bi)))
	pN = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	pP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	pQ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ai = pM
	hE = pQ
	hF = pN
	hG = pO
	hH = pP
	goto fe
L:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = hP
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ai
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = eF
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 20
	goto K
ff:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	eE = pX
	goto fg
fh:
	pZ = m.G0
	hI = pZ - 16
	m.G0 = hI
	p0 = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	p1 = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	p2 = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	cU = p2 - 1
	cV = p0
	bj = hI
	eF = p1
	goto fi
fj:
	m.StepsLeft = b - 1
	p4 = Fn3503(m, cU, cV, eF)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		hN = cU
		hO = cV
		hP = 0
		goto L
	}
	cW = p4
	goto fk
fl:
	eG = cV
	goto fm
fn:
	if eG != 0 {
		hM = cW
		goto fr
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	hK = *(*int32)(unsafe.Add(a, uint32(p8)+4))
	*(*int32)(unsafe.Add(a, uint32(bj))) = hK
	eH = hK
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn865(m, ai, 16959247, bj)
	a = m.M
	b = m.StepsLeft
	hL = 1
	qa = m.G1
	if qa == hL {
		hN = eH
		hO = eG
		hP = hL
		goto L
	}
	goto fq
fs:
	qd = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = qd + hM - 1
	goto J
ft:
	m.G0 = bj + 16
	goto K
bZ:
	qr = base.B2i32(0 <= base.I32_extend8_s(ax))
	if 0 <= base.I32_extend8_s(ax) {
		C = ax
		goto c
	}
	c2 = qr
	goto b0
b1:
	bm = 0
	qt = m.G1
	if qt == 2 {
		goto fu
	}
	aj = bl
	hR = bm
	hS = bm
	hT = bm
	hU = bm
fv:
	qD = m.G1
	if qD == 2 {
		goto fw
	}
	eI = bm
fx:
	qK = m.G1
	if qK == 0 {
		goto fy
	}
	c3 = hR
	c4 = hS
	bo = hT
	eJ = hU
fz:
	qP = m.G1
	hW = 0
	if base.B2i32(qP == hW)|base.B2i32(eI == hW) != 0 {
		goto fA
	}
	c5 = c3
fB:
	qS = m.G1
	if qS != 0 {
		goto fC
	}
	eK = base.B2i32(0 < c5)
fD:
	qT = m.G1
	if qT == 0 {
		goto fE
	}
	eL = c5
fF:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(eI == 1) != 0 {
		goto fG
	}
fH:
	qX = m.G1
	if qX == 0 {
		goto M
	}
	hZ = eL
fI:
	qY = m.G1
	if qY == 0 {
		goto fJ
	}
M:
	q0 = m.G1
	if q0 == 0 {
		goto fK
	}
N:
	ra = m.G1
	if ra == 1 {
		j = bl
		k = c2
		l = cX
		n = cY
		o = cZ
		p = ax
		q = c0
		r = c1
		s = 15
		goto a
	}
	goto b2
fu:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 20
	qx = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(bn)))
	qz = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aj = qy
	hR = qC
	hS = qz
	hT = qA
	hU = qB
	goto fv
O:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = h2
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = eJ
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 20
	goto N
fw:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 4
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	eI = qJ
	goto fx
fy:
	qL = m.G0
	hV = qL - 16
	m.G0 = hV
	qM = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	qN = *(*int32)(unsafe.Add(a, uint32(aj)+156))
	qO = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	c3 = qO - 1
	c4 = qM
	bo = hV
	eJ = qN
	goto fz
fA:
	m.StepsLeft = b - 1
	qQ = Fn3503(m, c3, c4, eJ)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		h0 = c3
		h1 = c4
		h2 = 0
		goto O
	}
	c5 = qQ
	goto fB
fC:
	eK = c4
	goto fD
fE:
	if eK != 0 {
		hZ = c5
		goto fI
	}
	qU = *(*int32)(unsafe.Add(a, uint32(aj)+156))
	hX = *(*int32)(unsafe.Add(a, uint32(qU)+4))
	*(*int32)(unsafe.Add(a, uint32(bo))) = hX
	eL = hX
	goto fF
fG:
	m.StepsLeft = b - 1
	Fn865(m, aj, 16959247, bo)
	a = m.M
	b = m.StepsLeft
	hY = 1
	qW = m.G1
	if qW == hY {
		h0 = eL
		h1 = eK
		h2 = hY
		goto O
	}
	goto fH
fJ:
	qZ = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qZ + hZ - 1
	goto M
fK:
	m.G0 = bo + 16
	goto N
b4:
	C = 9
	goto c
b5:
	switch A - 9 {
	case 0:
		goto fL
	case 1:
		goto fM
	case 2:
		goto fN
	case 3:
		goto fO
	case 4:
		goto fP
	default:
		ib = 0
	case 23:
		goto fQ
	}
fR:
	az = ib
f:
	aA = base.B2i32(A != 127) & base.B2i32(31 < uint32(A))
	c6 = az
	J = base.B2i32(az == 0)
	goto b6
fO:
	ib = 102
	goto fR
fP:
	az = 114
	goto f
fN:
	az = 118
	goto f
fL:
	az = 116
	goto f
fM:
	az = 110
	goto f
fQ:
	az = 115
	goto f
b7:
	if J != 0 {
		fb = ay
		iE = ap
		fc = aJ
		bF = aA
		fd = c6
		goto cy
	}
	ic = 1
	rf = *(*int32)(unsafe.Add(a, _consts[11]))
	rg = *(*int32)(unsafe.Add(a, uint32(ay)+256))
	aB = rg
	F = rf
	G = c6<<(uint(ic)%32) | ic
	goto b8
b9:
	if aA != 0 {
		aK = aB
		eY = ap
		c9 = aA
		goto cl
	}
	bt = base.B2i32(ap == 0)
	goto ca
cb:
	id = ri
	goto cc
cd:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(f == 16) != 0 {
		goto fS
	}
	bu = aA
fT:
	rP = m.G1
	if rP == 0 {
		goto fU
	}
	bv = bt
fV:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(f == 17) != 0 {
		goto fW
	}
	eQ = aB
fX:
	rT = m.G1
	if rT == 0 {
		aL = eQ
		aM = bv
		aN = F
		aC = A
		aO = bu
		aP = G
		aQ = J
		aR = E
		goto d
	}
	bw = eQ
	eR = bv
	eS = bu
	goto ce
fS:
	ie = 0
	rk = m.G1
	if rk == 2 {
		goto fY
	}
	c7 = 16907126
	eN = 36
	ig = ie
fZ:
	rs = m.G1
	if rs == 2 {
		goto f0
	}
	ih = ie
f1:
	rz = m.G1
	if rz == 0 {
		goto f2
	}
	eO = ig
f3:
	rB = m.G1
	ii = 0
	if base.B2i32(rB == ii)|base.B2i32(ih == ii) != 0 {
		goto f4
	}
	ij = c7
f5:
	rE = m.G1
	if rE == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	rO = m.G1
	if rO == 1 {
		j = aB
		k = bt
		l = F
		n = A
		o = aA
		p = G
		q = J
		r = E
		s = 16
		goto a
	}
	bu = ik
	goto fT
fY:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 12
	ro = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(eM)))
	rq = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	c7 = rp
	eN = rq
	ig = rr
	goto fZ
f7:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = 0
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = c7
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = eO
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 12
	ik = 0
	goto P
f0:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 4
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	ih = ry
	goto f1
f2:
	rA = *(*int32)(unsafe.Add(a, _consts[12]))
	eO = rA
	goto f3
f4:
	m.StepsLeft = b - 1
	rC = Fn7442(m, eO, c7, eN, 2)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		goto f7
	}
	ij = rC
	goto f5
f6:
	ik = ij
	goto P
fU:
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = bu
	bv = x + 80
	goto fV
fW:
	m.StepsLeft = b - 1
	rR = Fn8516(m, aB, F, 2, bv)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		j = aB
		k = bv
		l = F
		n = A
		o = bu
		p = G
		q = J
		r = E
		s = 17
		goto a
	}
	eQ = rR
	goto fX
cf:
	il = 0
	rV = m.G1
	if rV == 2 {
		goto f8
	}
	c8 = 16907269
	eU = 33
	im = il
f9:
	r3 = m.G1
	if r3 == 2 {
		goto ga
	}
	in = il
gb:
	sa = m.G1
	if sa == 0 {
		goto gc
	}
	eV = im
gd:
	sc = m.G1
	io = 0
	if base.B2i32(sc == io)|base.B2i32(in == io) != 0 {
		goto ge
	}
	ip = c8
gf:
	sf = m.G1
	if sf == 0 {
		goto gg
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	sp = m.G1
	if sp == 1 {
		j = bw
		k = eR
		l = F
		n = A
		o = eS
		p = G
		q = J
		r = E
		s = 18
		goto a
	}
	bx = iq
	goto cg
f8:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 12
	rZ = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	r1 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	c8 = r0
	eU = r1
	im = r2
	goto f9
gh:
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = 0
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 4
	sl = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = c8
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = eV
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + 12
	iq = 0
	goto Q
ga:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	in = r9
	goto gb
gc:
	sb = *(*int32)(unsafe.Add(a, _consts[12]))
	eV = sb
	goto gd
ge:
	m.StepsLeft = b - 1
	sd = Fn7442(m, eV, c8, eU, 2)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		goto gh
	}
	ip = sd
	goto gf
gg:
	iq = ip
	goto Q
ch:
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bx
	by = x - -64
	goto ci
cj:
	m.StepsLeft = b - 1
	ss = Fn8516(m, bw, F, 2, by)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		j = bw
		k = by
		l = F
		n = A
		o = bx
		p = G
		q = J
		r = E
		s = 19
		goto a
	}
	eX = ss
	goto ck
cm:
	bz = eY
	goto cn
co:
	ir = sv
	goto cp
cq:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(f == 20) != 0 {
		goto gi
	}
	bA = c9
gj:
	s3 = m.G1
	if s3 == 0 {
		goto gk
	}
	bB = bz
gl:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(f == 21) != 0 {
		goto gm
	}
	e3 = aK
gn:
	s7 = m.G1
	if s7 == 0 {
		aL = e3
		aM = bB
		aN = F
		aC = A
		aO = bA
		aP = G
		aQ = J
		aR = E
		goto d
	}
	bC = e3
	e4 = bB
	e5 = bA
	goto cr
gi:
	is = 0
	sy = m.G1
	if sy == 2 {
		goto gp
	}
	da = 16907163
	e0 = 39
	it = is
gq:
	sG = m.G1
	if sG == 2 {
		goto gr
	}
	iu = is
gs:
	sN = m.G1
	if sN == 0 {
		goto gt
	}
	e1 = it
gu:
	sP = m.G1
	iv = 0
	if base.B2i32(sP == iv)|base.B2i32(iu == iv) != 0 {
		goto gv
	}
	iw = da
gw:
	sS = m.G1
	if sS == 0 {
		goto gx
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	s2 = m.G1
	if s2 == 1 {
		j = aK
		k = bz
		l = F
		n = A
		o = c9
		p = G
		q = J
		r = E
		s = 20
		goto a
	}
	bA = ix
	goto gj
gp:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 12
	sC = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(sC)))
	sD = *(*int32)(unsafe.Add(a, uint32(eZ)))
	sE = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	da = sD
	e0 = sE
	it = sF
	goto gq
gy:
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = 0
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 4
	sY = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = da
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = e1
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 12
	ix = 0
	goto R
gr:
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ - 4
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	iu = sM
	goto gs
gt:
	sO = *(*int32)(unsafe.Add(a, _consts[12]))
	e1 = sO
	goto gu
gv:
	m.StepsLeft = b - 1
	sQ = Fn7442(m, e1, da, e0, 2)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		goto gy
	}
	iw = sQ
	goto gw
gx:
	ix = iw
	goto R
gk:
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = bA
	bB = x + 48
	goto gl
gm:
	m.StepsLeft = b - 1
	s5 = Fn8516(m, aK, F, 2, bB)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		j = aK
		k = bB
		l = F
		n = A
		o = bA
		p = G
		q = J
		r = E
		s = 21
		goto a
	}
	e3 = s5
	goto gn
cs:
	iy = 0
	s9 = m.G1
	if s9 == 2 {
		goto gz
	}
	db = 16907203
	e7 = 36
	iz = iy
gA:
	th = m.G1
	if th == 2 {
		goto gB
	}
	iA = iy
gC:
	to = m.G1
	if to == 0 {
		goto gD
	}
	e8 = iz
gE:
	tq = m.G1
	iB = 0
	if base.B2i32(tq == iB)|base.B2i32(iA == iB) != 0 {
		goto gF
	}
	iC = db
gG:
	tt = m.G1
	if tt == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	tD = m.G1
	if tD == 1 {
		j = bC
		k = e4
		l = F
		n = A
		o = e5
		p = G
		q = J
		r = E
		s = 22
		goto a
	}
	bD = iD
	goto ct
gz:
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc - 12
	td = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(td)))
	te = *(*int32)(unsafe.Add(a, uint32(e6)))
	tf = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	db = te
	e7 = tf
	iz = tg
	goto gA
gI:
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = 0
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 4
	tz = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = db
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = e8
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 12
	iD = 0
	goto S
gB:
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 4
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	iA = tn
	goto gC
gD:
	tp = *(*int32)(unsafe.Add(a, _consts[12]))
	e8 = tp
	goto gE
gF:
	m.StepsLeft = b - 1
	tr = Fn7442(m, e8, db, e7, 2)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		goto gI
	}
	iC = tr
	goto gG
gH:
	iD = iC
	goto S
cu:
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bD
	bE = x + 32
	goto cv
cw:
	m.StepsLeft = b - 1
	tG = Fn8516(m, bC, F, 2, bE)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		j = bC
		k = bE
		l = F
		n = A
		o = bD
		p = G
		q = J
		r = E
		s = 23
		goto a
	}
	fa = tG
	goto cx
cz:
	iF = base.B2i32(bF == 0)
	if bF == 0 {
		e = fb
		y = iF
		g = fc
		z = A
		t = bF
		u = fd
		h = J
		i = E
		goto b
	}
	iG = iF
	goto cA
cB:
	C = aC & 159
	goto c
cC:
	tM = *(*int32)(unsafe.Add(a, uint32(e)+156))
	tN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dc = tN - g
	aS = tM
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn835(m, e, aS, dc)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		j = e
		k = dc
		l = g
		n = aS
		o = t
		p = u
		q = h
		r = i
		s = 24
		goto a
	}
	goto cF
cG:
	tR = *(*int32)(unsafe.Add(a, uint32(e)+156))
	dd = tR
	goto cH
cI:
	iH = 0
	tT = m.G1
	if tT == 2 {
		goto gJ
	}
	df = 16782831
	fe = 31
	ff = dd
	iI = iH
gK:
	t2 = m.G1
	if t2 == 2 {
		goto gL
	}
	iJ = iH
gM:
	t9 = m.G1
	if t9 == 0 {
		goto gN
	}
	fg = iI
gO:
	ub = m.G1
	iK = 0
	if base.B2i32(ub == iK)|base.B2i32(iJ == iK) != 0 {
		goto gP
	}
	iL = df
gQ:
	ue = m.G1
	if ue == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	uo = m.G1
	if uo == 1 {
		j = e
		k = dd
		l = g
		n = aS
		o = t
		p = u
		q = h
		r = i
		s = 25
		goto a
	}
	dh = iM
	goto cJ
gJ:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 16
	tX = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(tX)))
	tY = *(*int32)(unsafe.Add(a, uint32(de)))
	tZ = *(*int32)(unsafe.Add(a, uint32(de)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = tY
	fe = tZ
	ff = t0
	iI = t1
	goto gK
gS:
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = 0
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 4
	uk = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = df
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = fg
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 16
	iM = 0
	goto T
gL:
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 - 4
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	iJ = t8
	goto gM
gN:
	ua = *(*int32)(unsafe.Add(a, _consts[12]))
	fg = ua
	goto gO
gP:
	m.StepsLeft = b - 1
	uc = Fn7417(m, fg, df, fe, ff)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		goto gS
	}
	iL = uc
	goto gQ
gR:
	iM = iL
	goto T
cK:
	uq = *(*int32)(unsafe.Add(a, uint32(e)+256))
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	ur = *(*int32)(unsafe.Add(a, _consts[10]))
	di = ur
	bG = uq
	goto cL
cM:
	iN = 1
	m.StepsLeft = b - 1
	ut = Fn8516(m, bG, di, iN, x)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == iN {
		j = e
		k = di
		l = g
		n = aS
		o = dh
		p = bG
		q = h
		r = i
		s = 26
		goto a
	}
	goto cN
cO:
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	ux = uw | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(ux)
	goto cP
cQ:
	bH = 0
	uz = m.G1
	if uz == 2 {
		goto gT
	}
	O = e
	aD = 321
	iO = bH
	iP = bH
	iQ = bH
	iR = bH
gU:
	uK = m.G1
	if uK == 2 {
		goto gV
	}
	bI = bH
gW:
	uR = m.G1
	if uR == 0 {
		goto gX
	}
	aq = iO
	aU = iP
	dj = iQ
	bJ = iR
gY:
	uT = m.G1
	if uT == 0 {
		goto gZ
	}
	dk = dj
g0:
	uU = m.G1
	if uU == 0 {
		goto g1
	}
	bK = aU
	aV = dk
g2:
	uW = m.G1
	iV = 0
	if base.B2i32(uW == iV)|base.B2i32(bI == iV) != 0 {
		goto g3
	}
	bL = aq
g4:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(bI == 1) != 0 {
		goto g5
	}
	dl = bK
g6:
	u2 = m.G1
	if u2 == 0 {
		goto g7
	}
	dm = aD
g8:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(bI == 2) != 0 {
		goto g9
	}
	fh = bL
ha:
	u7 = m.G1
	if u7 == 0 {
		goto hb
	}
hc:
	iY = dm
	iZ = fh
	i0 = dl
	i1 = aV
hd:
	vb = m.G1
	if vb == 0 {
		goto he
	}
	i2 = iY
	i3 = iZ
	i4 = i0
	i5 = i1
hf:
	vc = m.G1
	if vc == 0 {
		goto hg
	}
	fi = O
hh:
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(bI == 3) != 0 {
		goto hi
	}
hj:
	vg = m.G1
	if vg == 0 {
		goto hk
	}
U:
	vq = m.G1
	if vq == 1 {
		j = e
		k = di
		l = g
		n = aS
		o = dh
		p = bG
		q = h
		r = i
		s = 27
		goto a
	}
	goto cR
gT:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 24
	uD = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(uD)))
	uE = *(*int32)(unsafe.Add(a, uint32(aT)))
	uF = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	uG = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	uH = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	uI = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	uJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	O = uE
	aD = uJ
	iO = uF
	iP = uG
	iQ = uH
	iR = uI
	goto gU
i:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = ds
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = dn
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = bJ
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 24
	goto U
gV:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	bI = uQ
	goto gW
gX:
	uS = m.G0
	iS = uS - 16
	m.G0 = iS
	iT = *(*int32)(unsafe.Add(a, uint32(O)+48))
	iU = *(*int32)(unsafe.Add(a, uint32(O)+40))
	aq = iT
	aU = iU
	dj = base.B2i32(uint32(iU) < uint32(iT))
	bJ = iS
	goto gY
gZ:
	if dj != 0 {
		i2 = aD
		i3 = aq
		i4 = aU
		i5 = dj
		goto hf
	}
	dk = base.B2i32(uint32(aU) <= uint32(aq))
	goto g0
g1:
	if dk != 0 {
		iY = aD
		iZ = aq
		i0 = aU
		i1 = dk
		goto hd
	}
	uV = *(*int32)(unsafe.Add(a, uint32(O)+156))
	bK = aU - aq
	aV = uV
	goto g2
g3:
	m.StepsLeft = b - 1
	uX = Fn7436(m, aq, bK, aV)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		dn = O
		do = aD
		dp = aq
		dq = bK
		dr = aV
		ds = 0
		goto i
	}
	bL = uX
	goto g4
g5:
	m.StepsLeft = b - 1
	u0 = Fn619(m, aD)
	a = m.M
	b = m.StepsLeft
	iW = 1
	u1 = m.G1
	if u1 == iW {
		dn = O
		do = aD
		dp = bL
		dq = bK
		dr = aV
		ds = iW
		goto i
	}
	dl = u0
	goto g6
g7:
	u3 = *(*int32)(unsafe.Add(a, uint32(O)+256))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL
	dm = u3
	goto g8
g9:
	iX = 1
	m.StepsLeft = b - 1
	u5 = Fn8516(m, dm, dl, iX, bJ)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == iX {
		dn = O
		do = dm
		dp = bL
		dq = dl
		dr = aV
		ds = 2
		goto i
	}
	fh = u5
	goto ha
hb:
	u8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	u9 = Fn6247(m, O, u8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+268)) = fh
	va = *(*int32)(unsafe.Add(a, uint32(O)+40))
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = va
	goto hc
he:
	m.G0 = bJ + 16
	goto U
hg:
	vd = *(*int32)(unsafe.Add(a, _consts[13]))
	fi = vd
	goto hh
hi:
	m.StepsLeft = b - 1
	Fn3887(m, fi, 16851486, 0)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		dn = fi
		do = i2
		dp = i3
		dq = i4
		dr = i5
		ds = 3
		goto i
	}
	goto hj
hk:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	i6 = bG
	goto cT
cU:
	m.G0 = x + 96
	m.StepsLeft = b
	return C
}
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, ex, ey, ez, eA, eB, D, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, b, T, f, bb, cK, cL, bc, bd int32
	var cM, I, O, J, be, cN, P, bf, bg, eT, eU, eV, eW, eX, eY, eZ int32
	var h, e0, e1, F, cO, cP, bh, e2, bi, bj, Q, R, B, e3, cQ, e4 int32
	var e5, cR, e6, cS, e7, bk, aU, e8, bW, cT, aV, cU, e9, fa, cV, cW int32
	var fb, aW, an, ao, d, g, e, fc, cX, fd, cY, fe, cZ, ff, Y, fg int32
	var bX, aN, fh, c0, fi, fj, fk, fl, bY, fm, fn, c1, c2, c3, c4, bl int32
	var aX, bZ, fo, b0, c5, c6, b1, bm, bn, bo, bp, fp, fq, fr, bq, br int32
	var bs, bt, fs, ft, fu, aY, c7, bu, c8, fv, c9, aZ, fw, da, db, fx int32
	var b2, b3, bv, bw, a0, fy, fz, fA, dc, dd, b4, bx, b5, fB, fC, aC int32
	var de, aO, by, bz, df, dg, dh, b6, b7, fD, b8, di, b9, ca, dj, dk int32
	var dl, dm, dn, do, dp, cb, cc, cd, ce, cf, cg, ch, dq, ci, fE, fF int32
	var dr, a1, Z, aD, aE, aF, aG, ds, aH, fG, fH, dt, a2, du, fI, fJ int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, bA, fK, fL, bB, a3, cj, dE int32
	var fM, ck, cl, dF, bC, bD, a4, dG, dH, dI, bE, dJ, cm, fN, cn, bF int32
	var dK, co, bG, fO, fP, fQ, a5, aP, aQ, ap, aa, aR, ab, A, C, i int32
	var fR, fS, bH, fT, dL, dM, fU, dN, bI, aI, fV, a6, fW, fX, fY, dO int32
	var fZ, dP, dQ, bJ, cp, cq, cr, bK, bL, f0, f1, f2, f3, dR, dS, aS int32
	var K, G, L, N, f4, aT, f5, f6, dT, cs, f7, f8, f9, ct, ga, gb int32
	var gc, gd, ge, dU, gf, gg, gh, dV, cu, cv, cw, gi, dW, gj, gk, gl int32
	var gm, gn, bM, gp, gq, gr, gs, cx, cy, a7, dX, gt, gu, gv, gw, gx int32
	var gy, gz, dY, gA, gB, cz, cA, gC, dZ, gD, gE, d0, gF, gG, gH, gI int32
	var gJ, gK, gL, bN, gM, gN, gO, d1, gP, j, gQ, gR, bO, W, gS, gT int32
	var gU, bP, gV, gW, d2, U, bQ, gX, gY, gZ, d3, g0, d4, g1, a8, g2 int32
	var d5, g3, g4, g5, g6, g7, bR, g8, g9, bS, ha, hb, hc, cB, hd, he int32
	var hf, hg, hh, d6, d7, d8, cC, hi, hj, bT, hk, hl, ac, ad, hm, d9 int32
	var hn, ho, hp, ea, hq, cD, eb, hr, ec, ed, ee, bU, hs, ht, hu, hv int32
	var ef, hw, eg, hx, eh, ei, ej, hy, hz, ek, hA, el, em, en, aJ, ae int32
	var aK, af, ag, ah, ai, aj, ak, al, am, X, hB, cE, eo, hC, aL, cF int32
	var hD, hE, hF, a9, hG, ep, hH, hI, hJ, eq, V, S, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, hK, hL, hM, hN, hO, er, hP, cG int32
	var bV, hQ, hR, hS, es, cH, ba, hT, cI, et, aM, hU, hV, cJ, hW, hX int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, z, hY int32
	var hZ, h0, h1, h2, h3, E, h4, h5, h6 int32
	var eu, ev, ew, h7 int64
	_, _ = he, hg
	H = 0
	ex = m.G1
	if ex == 2 {
		goto o
	}
	b = l0
	T = l1
	f = l2
	bb = l3
	cK = H
	cL = H
	bc = H
	bd = H
	cM = H
	I = H
	O = H
	J = H
	be = H
	cN = H
	P = H
	bf = H
	bg = H
p:
	eT = m.G1
	if eT == 2 {
		goto q
	}
	h = H
r:
	e0 = m.G1
	if e0 == 0 {
		goto s
	}
	bi = bb
	bj = cK
	Q = cL
	R = cM
	B = cN
t:
	e3 = m.G1
	cQ = 0
	if base.B2i32(e3 == cQ)|base.B2i32(h == cQ) != 0 {
		goto u
	}
	cR = bj
v:
	e6 = m.G1
	if e6 == 0 {
		goto w
	}
	bk = bi
	aU = cR
x:
	e8 = m.G1
	if e8 == 0 {
		goto y
	}
	aW = bk
	an = bc
	ao = bd
	d = be
	g = bf
	e = bg
z:
	fc = m.G1
	if e != 0 {
		goto A
	}
	cX = 1
B:
	if cX != 0 {
		goto C
	}
	c4 = aW
	bl = aU
	aX = an
	bZ = ao
D:
	fo = m.G1
	if fo == 0 {
		goto E
	}
	bm = c4
	bn = bl
	bo = aX
	bp = bZ
F:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	fr = m.G1
	if fr == 0 {
		V = f
		S = bm
		aq = bn
		ar = bo
		as = bp
		at = R
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	bq = bm
	br = bn
	bs = bo
	bt = bp
I:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	fu = m.G1
	if fu == 0 {
		V = f
		S = bq
		aq = br
		ar = bs
		as = bt
		at = R
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	aY = bq
	c7 = br
	bu = bs
	c8 = bt
L:
	fv = m.G1
	if fv == 0 {
		goto M
	}
	bv = c7
	bw = c8
	a0 = R
N:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	fA = m.G1
	if fA == 0 {
		V = f
		S = aY
		aq = bv
		ar = bu
		as = bw
		at = a0
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	dc = aY
	dd = bv
	b4 = bu
	bx = bw
	b5 = a0
Q:
	fB = m.G1
	if fB == 0 {
		goto R
	}
	dj = dc
	dk = dd
	dl = b4
	dm = I
	dn = O
	do = J
	dp = P
S:
	cb = dj
	cc = dk
	cd = dl
	ce = bx
	cf = b5
	cg = dm
	ch = dn
	dq = do
	ci = dp
T:
	fE = m.G1
	if fE == 0 {
		goto U
	}
	dr = cb
	a1 = cc
	Z = cd
	aD = ce
	aE = cf
	aF = cg
	aG = ch
	ds = dq
	aH = ci
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	co = dr
	bG = ds
X:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	fQ = m.G1
	if fQ == 0 {
		goto aa
	}
	a5 = co
	aP = a1
	aQ = Z
	ap = aD
	aa = aE
	aR = aF
	ab = aG
	A = bG
	C = B
	i = aH
e:
	fR = m.G1
	if fR == 0 {
		goto ab
	}
	bH = a5
ac:
	fT = m.G1
	if fT == 0 {
		goto ad
	}
	bJ = bH
	cp = aP
	cq = aQ
	cr = ap
	bK = aR
	bL = ab
ae:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	f2 = m.G1
	if f2 == 0 {
		goto ah
	}
	dR = cr
ai:
	dS = bJ
	aS = cp
	K = cq
	G = dR
	L = bK
	N = bL
aj:
	f4 = m.G1
	if f4 == 0 {
		goto ak
	}
	aT = dS
al:
	f5 = m.G1
	if f5 == 0 {
		goto am
	}
	cs = aT
an:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	f9 = m.G1
	if f9 == 0 {
		goto aq
	}
	ct = cs
h:
	ga = m.G1
	if ga == 0 {
		goto ar
	}
	cv = f
	cw = ct
as:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
	j = cv
au:
	gQ = m.G1
	if gQ == 0 {
		goto av
	}
	bO = cw
	W = aa
aw:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
	bP = bO
ay:
	gV = m.G1
	if gV == 0 {
		goto az
	}
	U = bP
	bQ = aS
aA:
	gX = m.G1
	if gX == 0 {
		goto aB
	}
	a8 = bQ
aC:
	g2 = m.G1
	if a8 != 0 {
		goto aD
	}
	d5 = 1
aE:
	if d5 != 0 {
		goto aF
	}
aG:
	g6 = m.G1
	if g6 == 0 {
		goto aH
	}
	bR = a8
aI:
	g8 = m.G1
	if g8 == 0 {
		goto aJ
	}
	bS = bR
aK:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 12) != 0 {
		goto aL
	}
	cB = W
aM:
	hd = m.G1
	if hd == 0 {
		goto aN
	}
	d7 = bS
aO:
	d8 = d7
	cC = cB
aP:
	hi = m.G1
	if hi == 0 {
		goto aQ
	}
	bT = d8
aR:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
aT:
	ac = bT
	ad = cC
f:
	hm = m.G1
	if U != 0 {
		goto aU
	}
	d9 = 1
aV:
	if d9 != 0 {
		goto aW
	}
	eb = j
aX:
	hr = m.G1
	if hr == 0 {
		goto aY
	}
	ee = eb
aZ:
	bU = ee
a0:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 15) != 0 {
		goto a1
	}
a2:
	hu = m.G1
	if hu == 0 {
		goto a3
	}
	ef = bU
a4:
	hw = m.G1
	if hw == 0 {
		goto a5
	}
	ei = ef
a6:
	ej = ei
a7:
	hy = m.G1
	if hy == 0 {
		goto a8
	}
	em = ej
	en = U
a9:
	aJ = em
	ae = en
	aK = ac
	af = K
	ag = G
	ah = ad
	ai = L
	aj = N
	ak = A
	al = C
	am = i
	X = g
d:
	hB = m.G1
	if hB == 0 {
		goto ba
	}
	aL = aJ
	cF = aK
bb:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 16) != 0 {
		goto bc
	}
	a9 = cF
bd:
	hG = m.G1
	if a9 != 0 {
		goto be
	}
	ep = 1
bf:
	if ep == 0 {
		V = aL
		S = ae
		aq = a9
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = d
		ay = al
		az = am
		aA = X
		aB = e
		goto b
	}
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(h == 17) != 0 {
		goto bg
	}
	eq = aL
bh:
	V = eq
	S = ae
	aq = a9
	ar = af
	as = ag
	at = ah
	au = ai
	av = aj
	aw = ak
	ax = d
	ay = al
	az = am
	aA = X
	aB = e
b:
	hK = m.G1
	if hK == 0 {
		goto bi
	}
	bV = V
bj:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(h == 18) != 0 {
		goto bk
	}
bl:
	hS = m.G1
	if hS == 0 {
		goto bm
	}
	et = bV
bn:
	aM = et
c:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 19) != 0 {
		goto bo
	}
bp:
	cJ = S
i:
	hW = m.G1
	if hW == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 68
	eB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	eD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(D)+36))
	eL = *(*int32)(unsafe.Add(a, uint32(D)+40))
	eM = *(*int32)(unsafe.Add(a, uint32(D)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(D)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+60))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = eC
	T = eS
	f = eD
	bb = eE
	cK = eF
	cL = eG
	bc = eH
	bd = eI
	cM = eJ
	I = eK
	O = eL
	J = eM
	be = eN
	cN = eO
	P = eP
	bf = eQ
	bg = eR
	goto p
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = z
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = y
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 68
	m.StepsLeft = c
	return 0
q:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	h = eZ
	goto r
s:
	e1 = m.G0
	F = e1 - 80
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = bb
	if bb&3 != 0 {
		goto br
	}
	cO = 1
bs:
	*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(cO)
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = 16956859
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = 16947030
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = 16879672
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = cP
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
	if T == 1 {
		goto bt
	}
	bh = 16825689
bu:
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = bh
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = e2
	bj = F + 20
	Q = F
	R = bh
	B = F + 48
	goto t
br:
	cO = 2
	goto bs
bt:
	bh = 16825670
	goto bu
u:
	m.StepsLeft = c - 1
	e4 = Fn1981(m, bj, Q, B, Q)
	a = m.M
	c = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = f
		l = bi
		n = bj
		o = bc
		p = bd
		q = R
		r = I
		s = O
		t = J
		u = be
		v = B
		w = P
		x = bf
		y = bg
		z = 0
		goto a
	}
	cR = e4
	goto v
w:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cS & (bi | -65)
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	bk = e7
	aU = cS
	goto x
y:
	if bk != 0 {
		V = f
		S = bk
		aq = aU
		ar = bc
		as = bd
		at = R
		au = I
		av = O
		aw = J
		ax = be
		ay = B
		az = P
		aA = bf
		aB = bg
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = bW + T<<4
	aV = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if aV != 0 {
		cV = *(*int32)(unsafe.Add(a, uint32(aV)+4))
		cW = *(*int32)(unsafe.Add(a, uint32(aV)))
		*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cW
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
		aW = aV
		an = cV
		ao = cW
		d = cT
		g = bW
		e = fb
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+78)))
	fa = e9 | 1
	*(*uint16)(unsafe.Add(a, uint32(cU)+78)) = uint16(fa)
	cJ = 0
	goto i
A:
	cX = fc
	goto B
C:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 1) != 0 {
		goto bv
	}
	Y = aW
bw:
	fg = m.G1
	if fg == 0 {
		goto bx
	}
	aN = aU
by:
	fh = m.G1
	if aN != 0 {
		goto bz
	}
	c0 = 1
bA:
	if c0 != 0 {
		goto bB
	}
bC:
	fl = m.G1
	if fl != 0 {
		goto bD
	}
	if Y != 0 {
		aY = Y
		c7 = aN
		bu = an
		c8 = ao
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bY)))
	fn = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	c1 = bY
	c2 = fm
	c3 = fn
bE:
	c4 = c1
	bl = aN
	aX = c3
	bZ = c2
	goto D
bv:
	cY = 0
	m.StepsLeft = c - 1
	fe = Fn1664(m, aW, cY, cY)
	a = m.M
	c = m.StepsLeft
	cZ = 1
	ff = m.G1
	if ff == cZ {
		k = f
		l = aW
		n = aU
		o = an
		p = ao
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = cZ
		goto a
	}
	Y = fe
	goto bw
bx:
	bX = Y - 100
	switch bX {
	case 0:
		bm = Y
		bn = bX
		bo = an
		bp = ao
		goto F
	case 1:
		bq = Y
		br = bX
		bs = an
		bt = ao
		goto I
	default:
	}
	aN = base.B2i32(Y != 516)
	goto by
bz:
	c0 = fh
	goto bA
bB:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 2) != 0 {
		goto bF
	}
bG:
	fk = m.G1
	if fk == 0 {
		V = f
		S = Y
		aq = aN
		ar = an
		as = ao
		at = R
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	goto bC
bF:
	m.StepsLeft = c - 1
	Fn2026(m, f, b, 16924375)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = f
		l = Y
		n = aN
		o = an
		p = ao
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 2
		goto a
	}
	goto bG
bD:
	c1 = Y
	c2 = ao
	c3 = an
	goto bE
E:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	c6 = base.B2i32(c5&2 == 0)
	if c5&2 == 0 {
		dc = c6
		dd = bl
		b4 = aX
		bx = b0
		b5 = R
		goto Q
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	cb = c6
	cc = bl
	cd = aX
	ce = b0
	cf = R
	cg = I
	ch = b1
	dq = J
	ci = b1
	goto T
G:
	m.StepsLeft = c - 1
	Fn2026(m, f, b, 16879957)
	a = m.M
	c = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		k = f
		l = bm
		n = bn
		o = bo
		p = bp
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 3
		goto a
	}
	goto H
J:
	m.StepsLeft = c - 1
	Fn2026(m, f, b, 16879979)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		k = f
		l = bq
		n = br
		o = bs
		p = bt
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 4
		goto a
	}
	goto K
M:
	c9 = 16823752
	aZ = aY & 255
	fw = base.B2i32(28 < uint32(aZ))
	if 28 < uint32(aZ) {
		b2 = fw
		b3 = c9
		goto j
	}
	da = int32(1) << (uint(aZ) % 32) & 21037060
	if da != 0 {
		b2 = da
		b3 = c9
		goto j
	}
	db = aZ << 2
	fx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[14])))
	b2 = db
	b3 = fx
j:
	bv = b2
	bw = aZ
	a0 = b3
	goto N
O:
	m.StepsLeft = c - 1
	Fn2026(m, f, b, a0)
	a = m.M
	c = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = f
		l = aY
		n = bv
		o = bu
		p = bw
		q = a0
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 5
		goto a
	}
	goto P
R:
	fC = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	de = *(*int32)(unsafe.Add(a, uint32(aC+48)))
	aO = 16711935
	by = 8
	bz = 24
	df = base.I32_rotr(de&aO, by) | base.I32_rotr(de, bz)&aO
	dg = *(*int32)(unsafe.Add(a, uint32(aC+44)))
	dh = base.I32_rotr(dg&aO, by) | base.I32_rotr(dg, bz)&aO
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+59))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+58))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+57))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+56))))
	di = *(*int32)(unsafe.Add(a, uint32(aC+40)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = base.I32_rotr(di&aO, by) | base.I32_rotr(di, bz)&aO
	b9 = b7 << (uint(by) % 32)
	ca = b6 | (b9 | (fD<<16 | b8<<(uint(bz)%32)))
	if ca != 0 {
		dr = ca
		a1 = b9
		Z = b6
		aD = bx
		aE = b5
		aF = b7
		aG = df
		ds = b8
		aH = dh
		goto V
	}
	dj = ca
	dk = b9
	dl = b6
	dm = b7
	dn = df
	do = b8
	dp = dh
	goto S
U:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	a5 = cb
	aP = cc
	aQ = cd
	ap = ce
	aa = cf
	aR = cg
	ab = ch
	A = fF
	C = B
	i = ci
	goto e
W:
	if T != 0 {
		goto k
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if fH&64 != 0 {
		goto k
	}
	dt = Z & 3
	if dt != 0 {
		goto bH
	}
	a2 = 1
bI:
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(a2)
	du = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if du != 0 {
		goto bJ
	}
	dw = b + 460
	dx = b + 464
bK:
	dy = 18703460
	dz = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dz == 0 {
		bC = Z
		bD = aF
		a4 = dy
		goto g
	}
	dA = dx
	dB = Z
	dC = aF
	dD = dz
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(dA)))
	fK = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if fK != -1458796171 {
		ck = dB
		cl = dC
		goto l
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = 0
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bB+fL))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[15]))))
	if a3 == cj {
		goto bN
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[16]))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[16]))))
	if dE != fM {
		ck = a3
		cl = dE
		goto l
	}
bO:
	bB = bB + 1
	goto bM
k:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	dK = base.B2i32(bF == Z&3)
	if bF == Z&3 {
		a5 = dK
		aP = a1
		aQ = Z
		ap = aD
		aa = aE
		aR = aF
		ab = aG
		A = bF
		C = B
		i = aH
		goto e
	}
	co = dK
	bG = bF
	goto X
bH:
	a2 = dt
	goto bI
bJ:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+456))
	fJ = base.I32_rem_u_s(int32(-1458796171), fI)
	dv = fJ<<3 + du
	dw = dv
	dx = dv + 4
	goto bK
g:
	dG = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	dH = 20
	if dG != 0 {
		goto bP
	}
	dI = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = base.B2i32(bE == 0)
	if bE == 0 {
		a5 = bE
		aP = dJ
		aQ = bC
		ap = aD
		aa = aE
		aR = bD
		ab = aG
		A = a2
		C = a4
		i = aH
		goto e
	}
	cm = bE
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fN = 2
	*(*uint8)(unsafe.Add(a, uint32(cm)+152)) = uint8(fN)
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cn != 0 {
		cm = cn
		goto bR
	}
	a5 = cn
	aP = dJ
	aQ = bC
	ap = aD
	aa = aE
	aR = bD
	ab = aG
	A = a2
	C = a4
	i = aH
	goto e
bS:
	bC = ck
	bD = cl
	a4 = dy
	goto g
l:
	dF = dD - 1
	if dF != 0 {
		dA = bA
		dB = ck
		dC = cl
		dD = dF
		goto bL
	}
	goto bS
bN:
	if a3 != 0 {
		goto bO
	}
	bC = a3
	bD = cj
	a4 = bA
	goto g
bP:
	dI = dG + a2*dH - dH
	goto bQ
Y:
	m.StepsLeft = c - 1
	Fn2026(m, f, b, 16872114)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		k = f
		l = co
		n = a1
		o = Z
		p = aD
		q = aE
		r = aF
		s = aG
		t = bG
		u = d
		v = B
		w = aH
		x = g
		y = e
		z = 6
		goto a
	}
	goto Z
aa:
	aJ = f
	ae = 1
	aK = a1
	af = Z
	ag = aD
	ah = aE
	ai = aF
	aj = aG
	ak = bG
	al = B
	am = aH
	X = g
	goto d
ab:
	*(*uint8)(unsafe.Add(a, uint32(ap)+77)) = uint8(A)
	fS = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	bH = fS
	goto ac
ad:
	if bH != 0 {
		dS = bH
		aS = aP
		K = aQ
		G = ap
		L = aR
		N = ab
		goto aj
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = fU
	if ab == -2147483648 {
		goto bT
	}
	dN = 0 - ab
bU:
	if ab < 0 {
		goto bV
	}
	bI = ab
bW:
	if bI != 0 {
		goto bX
	}
	aI = -2000
bY:
	*(*int32)(unsafe.Add(a, uint32(ap)+80)) = aI
	fV = *(*int32)(unsafe.Add(a, uint32(dM)))
	a6 = *(*int32)(unsafe.Add(a, uint32(fV)+228))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = aI
	fW = *(*int32)(unsafe.Add(a, _consts[17]))
	fX = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	fY = base.B2i32(0 <= aI)
	if 0 <= aI {
		goto bZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	eu = base.I64_div_s(0-base.I64_extend_i32_s(aI)<<10, base.I64_extend_i32_s(dO+fZ))
	ev = 1000000000
	if eu < ev {
		goto b0
	}
	ew = ev
b1:
	dP = dO
	dQ = base.I32_wrap_i64(ew)
b2:
	bJ = dQ
	cp = dP
	cq = aI
	cr = a6
	bK = fW
	bL = fX
	goto ae
bT:
	dN = 2147483647
	goto bU
bV:
	bI = dN
	goto bW
bX:
	aI = bI
	goto bY
bZ:
	dP = fY
	dQ = bI
	goto b2
b0:
	ew = eu
	goto b1
af:
	m.StepsLeft = c - 1
	m.T0[bK].(func(*base.Module, int32, int32))(m, bL, bJ)
	a = m.M
	c = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		k = f
		l = bJ
		n = cp
		o = cq
		p = cr
		q = aa
		r = bK
		s = bL
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 7
		goto a
	}
	goto ag
ah:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dR = f3
	goto ai
ak:
	*(*uint8)(unsafe.Add(a, uint32(G)+76)) = uint8(i)
	aT = i & 255
	goto al
am:
	if aT == 0 {
		goto b3
	}
	dT = base.B2i32(uint32(aT) < 5)
	if uint32(aT) < 5 {
		ct = dT
		goto h
	}
	cs = dT
	goto an
b3:
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+76)) = uint8(f6)
	ct = aT
	goto h
ao:
	m.StepsLeft = c - 1
	Fn2026(m, f, b, 16798756)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		k = f
		l = cs
		n = aS
		o = K
		p = G
		q = aa
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 8
		goto a
	}
	goto ap
aq:
	aJ = f
	ae = 1
	aK = aS
	af = K
	ag = G
	ah = aa
	ai = L
	aj = N
	ak = A
	al = C
	am = i
	X = g
	goto d
ar:
	if T != 0 {
		goto m
	}
	if i < 4 {
		goto m
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h7 & -3
m:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+48))
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dU = ge + T<<4
	gf = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(gg)+24)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dV
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aa
	if gh&1 != 0 {
		goto b4
	}
	cu = 17010062
b5:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cu
	cv = cu
	cw = dV
	goto as
b4:
	cu = 16974582
	goto b5
at:
	dW = 0
	gj = m.G1
	if gj == 2 {
		goto b6
	}
	cx = b
	cy = 16893036
	a7 = Q
	dX = dW
b7:
	gt = m.G1
	if gt == 2 {
		goto b8
	}
	dY = dW
b9:
	gA = m.G1
	if gA == 0 {
		goto ca
	}
	cA = dX
cb:
	gC = m.G1
	dZ = 0
	if base.B2i32(gC == dZ)|base.B2i32(dY == dZ) != 0 {
		goto cc
	}
	d0 = a7
cd:
	gF = m.G1
	if gF == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gP = m.G1
	if gP == 1 {
		k = cv
		l = cw
		n = aS
		o = K
		p = G
		q = aa
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 9
		goto a
	}
	j = d1
	goto au
b6:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bM)))
	gq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	cx = gp
	cy = gq
	a7 = gr
	dX = gs
	goto b7
cf:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = cx
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cA
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	d1 = 0
	goto n
b8:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	dY = gz
	goto b9
ca:
	gB = m.G0
	cz = gB - 16
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = a7
	cA = cz
	goto cb
cc:
	m.StepsLeft = c - 1
	gD = Fn1659(m, cx, cy, a7)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto cf
	}
	d0 = gD
	goto cd
ce:
	m.G0 = cA + 16
	d1 = d0
	goto n
av:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	bO = Q + 20
	W = gR
	goto aw
ax:
	m.StepsLeft = c - 1
	gT = Fn1636(m, b, j, 1083, bO, 0)
	a = m.M
	c = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		k = j
		l = bO
		n = aS
		o = K
		p = G
		q = W
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 10
		goto a
	}
	bP = gT
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = W
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if bP != 0 {
		goto cg
	}
	d2 = gW
ch:
	U = d2
	bQ = base.B2i32(j == 0)
	goto aA
cg:
	d2 = bP
	goto ch
aB:
	if bQ != 0 {
		ac = bQ
		ad = W
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(gY) <= uint32(j) {
		goto ci
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(gZ) <= uint32(j) {
		goto cj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(j) < uint32(g0)) {
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(j))) = d4
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
		ac = d4
		ad = W
		goto f
	}
ci:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	a8 = base.B2i32(g1 == 0)
	goto aC
cj:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(j))) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = j
	ac = d3
	ad = W
	goto f
aD:
	d5 = g2
	goto aE
aF:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 11) != 0 {
		goto ck
	}
cl:
	g5 = m.G1
	if g5 == 0 {
		ac = a8
		ad = W
		goto f
	}
	goto aG
ck:
	m.StepsLeft = c - 1
	Fn1582(m, b, j)
	a = m.M
	c = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = j
		l = U
		n = a8
		o = K
		p = G
		q = W
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 11
		goto a
	}
	goto cl
aH:
	g7 = *(*int32)(unsafe.Add(a, _consts[18]))
	bR = base.B2i32(g7 == 0)
	goto aI
aJ:
	if bR != 0 {
		d8 = bR
		cC = W
		goto aP
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[19]))
	bS = g9
	goto aK
aL:
	m.StepsLeft = c - 1
	hb = m.T0[bS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		k = j
		l = U
		n = bS
		o = K
		p = G
		q = W
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 12
		goto a
	}
	cB = hb
	goto aM
aN:
	he = 18703064
	hf = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = hf - cB
	hg = 18703100
	hh = *(*int32)(unsafe.Add(a, _consts[21]))
	d6 = hh - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = d6
	d7 = d6
	goto aO
aQ:
	hj = *(*int32)(unsafe.Add(a, _consts[22]))
	bT = hj
	goto aR
aS:
	m.StepsLeft = c - 1
	m.T0[bT].(func(*base.Module, int32))(m, j)
	a = m.M
	c = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		k = j
		l = U
		n = bT
		o = K
		p = G
		q = cC
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 13
		goto a
	}
	goto aT
aU:
	d9 = hm
	goto aV
aW:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(h == 14) != 0 {
		goto cm
	}
	ea = j
cn:
	hq = m.G1
	if hq == 0 {
		goto co
	}
	eb = ea
	goto aX
cm:
	m.StepsLeft = c - 1
	ho = Fn1980(m, b, T)
	a = m.M
	c = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		k = j
		l = U
		n = ac
		o = K
		p = G
		q = ad
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 14
		goto a
	}
	ea = ho
	goto cn
co:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if cD != 0 {
		bU = cD
		goto a0
	}
	ej = cD
	goto a7
aY:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	ed = base.B2i32(ec == 0)
	if ec == 0 {
		ef = ed
		goto a4
	}
	ee = ed
	goto aZ
a1:
	m.StepsLeft = c - 1
	Fn1670(m, b)
	a = m.M
	c = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		k = bU
		l = U
		n = ac
		o = K
		p = G
		q = ad
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 15
		goto a
	}
	goto a2
a3:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = bU
	ae = 7
	aK = ac
	af = K
	ag = G
	ah = ad
	ai = L
	aj = N
	ak = A
	al = C
	am = i
	X = hv
	goto d
a5:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	hx = base.B2i32(eg&8 == 0)
	if eg&8 == 0 {
		aJ = hx
		ae = U
		aK = ac
		af = K
		ag = G
		ah = ad
		ai = L
		aj = N
		ak = A
		al = C
		am = i
		X = g
		goto d
	}
	eh = base.B2i32(U == 7)
	if U == 7 {
		aJ = eh
		ae = U
		aK = ac
		af = K
		ag = G
		ah = ad
		ai = L
		aj = N
		ak = A
		al = C
		am = i
		X = g
		goto d
	}
	ei = eh
	goto a6
a8:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(hz+T<<4)+12))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+78)))
	el = hA | 1
	*(*uint16)(unsafe.Add(a, uint32(ek)+78)) = uint16(el)
	em = el
	en = 0
	goto a9
ba:
	if e != 0 {
		V = aJ
		S = ae
		aq = aK
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = d
		ay = al
		az = am
		aA = X
		aB = e
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X+T<<4)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = hC
	aL = cE
	cF = eo
	goto bb
bc:
	m.StepsLeft = c - 1
	hE = Fn1678(m, aL, 0)
	a = m.M
	c = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		k = aL
		l = ae
		n = cF
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = d
		v = al
		w = am
		x = X
		y = e
		z = 16
		goto a
	}
	a9 = hE
	goto bd
be:
	ep = hG
	goto bf
bg:
	m.StepsLeft = c - 1
	hI = Fn1677(m, aL, 0)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = aL
		l = ae
		n = a9
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = d
		v = al
		w = am
		x = X
		y = e
		z = 17
		goto a
	}
	eq = hI
	goto bh
bi:
	switch S {
	case 0:
		cJ = S
		goto i
	case 1, 2, 3, 4, 5, 6:
		aM = V
		goto c
	case 7:
		goto cp
	default:
	}
	if S != 3082 {
		aM = V
		goto c
	}
cp:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if hL != 0 {
		aM = V
		goto c
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if hM != 0 {
		aM = V
		goto c
	}
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(hN)
	hO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < hO {
		goto cq
	}
cr:
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(er)
	hP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hP + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cG == er {
		aM = cG
		goto c
	}
	bV = cG
	goto bj
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto cr
bk:
	m.StepsLeft = c - 1
	Fn1644(m, bV, 16779079, 0)
	a = m.M
	c = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		k = bV
		l = S
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = aA
		y = aB
		z = 18
		goto a
	}
	goto bl
bm:
	es = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = 7
	cH = *(*int32)(unsafe.Add(a, uint32(es)+164))
	if cH == 0 {
		aM = cH
		goto c
	}
	ba = cH
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 7
	hT = *(*int32)(unsafe.Add(a, uint32(ba)+40))
	*(*int32)(unsafe.Add(a, uint32(ba)+40)) = hT + 1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+164))
	if cI != 0 {
		ba = cI
		goto cs
	}
	et = cI
	goto bn
bo:
	m.StepsLeft = c - 1
	Fn1792(m, b, T, 0)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		k = aM
		l = S
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = aA
		y = aB
		z = 19
		goto a
	}
	goto bp
bq:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(hX)
	m.G0 = Q + 80
	m.StepsLeft = c
	return cJ
}
func Fn1975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, dN, dO, dP, dQ, dR, i, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, d, bb, bc, aB, cL, bV, bW int32
	var cM, cN, bX, bY, bZ, b0, b1, b2, b3, b4, cO, ea, eb, ec, ed, ee int32
	var ef, eg, k, eh, ei, cP, ej, b, b5, bd, b6, ek, cQ, g, h, b7 int32
	var b8, C, b9, be, K, L, V, N, O, H, el, em, cR, ca, aC, en int32
	var cb, eo, cS, cc, ep, cT, eq, bf, bg, f, W, er, cU, cV, es, et int32
	var X, eu, cW, cX, ev, ew, ex, bh, cd, e, ey, cY, ez, cZ, eA, c0 int32
	var eB, c1, c2, eC, aD, P, Q, R, S, bi, l, eD, Y, Z, eE, eF int32
	var c3, eG, aE, eH, eI, aF, eJ, eK, eL, c4, eM, bj, bk, eN, c5, bl int32
	var ce, cf, eO, eP, cg, ch, ci, eQ, eR, c6, cj, I, J, eS, c7, bm int32
	var c8, bn, ck, eT, c9, da, db, dc, D, T, dd, de, df, dg, cl, eU int32
	var dh, eV, di, eW, eX, eY, aG, E, U, bo, eZ, aa, ab, e0, e1, e2 int32
	var aH, e3, e4, aI, e5, e6, e7, dj, e8, bp, bq, e9, dk, br, cm, cn int32
	var fa, fb, bs, bt, ac, fc, dl, aJ, bu, fd, aK, fe, ff, fg, aL, fh int32
	var dm, fi, dn, do, aM, aN, aO, aP, fj, aQ, fk, fl, fm, dp, fn, dq int32
	var dr, bv, bw, bx, by, bz, fo, ds, co, dt, du, cp, cq, cr, dv, cs int32
	var ct, cu, fp, ad, dw, bA, dx, bB, ae, af, ag, ah, ai, fq, dy, fr int32
	var bC, aj, fs, ft, dz, dA, F, ak, al, fu, fv, fw, am, fx, fy, aR int32
	var fz, fA, fB, an, fC, aS, bD, dB, dC, dD, bE, cv, cw, cx, fD, fE int32
	var ao, ap, aq, aT, ar, fF, cy, cz, cA, bF, cB, cC, cD, cE, cF, cG int32
	var fG, bG, fH, fI, fJ, dE, cH, cI, aU, aV, as, at, au, av, aw, ax int32
	var fK, dF, dG, dH, ay, G, bH, fL, fM, dI, dJ, aW, dK, fN, dL, cJ int32
	var fO, fP, aX, aY, aZ, fQ, a0, a1, az, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, fR, bI, fS, fT, bJ, bK, bL, aA, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, fU, cK, fV, fW, dM, fX, fY, fZ, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, f0, f1, f2, f3, f4, f5, j int32
	var f6, f7, f8 int32
	B = 0
	dN = m.G1
	if dN == 2 {
		goto o
	}
	d = l0
	bb = l1
	bc = l2
	aB = l3
	cL = B
	bV = B
	bW = B
	cM = B
	cN = B
	bX = B
	bY = B
	bZ = B
	b0 = B
	b1 = B
	b2 = B
	b3 = B
	b4 = B
	cO = B
p:
	ea = m.G1
	if ea == 2 {
		goto q
	}
	k = B
r:
	eh = m.G1
	if eh == 0 {
		goto s
	}
	b = cL
	b5 = cM
	bd = cN
	b6 = cO
t:
	ek = m.G1
	if ek == 0 {
		goto u
	}
	cQ = bd
	g = b4
v:
	h = bc
	b7 = bV
	b8 = bW
	C = b5
	b9 = cQ
	be = bX
	K = bY
	L = bZ
	V = b0
	N = b1
	O = b2
	H = b3
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	el = m.G1
	if el == 0 {
		goto x
	}
	ca = b7
	aC = b9
y:
	en = m.G1
	if en == 0 {
		goto z
	}
	bf = ca
	bg = b8
	f = aC
	W = be
A:
	er = m.G1
	cU = 0
	if base.B2i32(er == cU)|base.B2i32(k == cU) != 0 {
		goto B
	}
	X = bf
C:
	eu = m.G1
	if eu == 0 {
		goto D
	}
	bh = X
	cd = bg
	e = V
E:
	ey = m.G1
	if ey == 0 {
		goto F
	}
	aD = bh
	P = cd
	Q = W
	R = K
	S = L
	bi = N
	l = O
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	Y = bi
	Z = H
I:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	aE = aD
K:
	eH = m.G1
	if eH == 0 {
		goto L
	}
	aF = aE
M:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
O:
	eL = m.G1
	if eL == 0 {
		cg = aF
		ch = Y
		ci = Z
		goto j
	}
	c4 = aF
P:
	eM = m.G1
	if eM == 0 {
		goto Q
	}
	bl = c4
	ce = Y
	cf = Z
R:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	cg = bl
	ch = ce
	ci = cf
j:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	c6 = cg
V:
	cj = c6
	I = ch
	J = ci
W:
	eS = m.G1
	if eS == 0 {
		goto X
	}
	bn = h
	ck = cj
Y:
	eT = m.G1
	if eT == 0 {
		goto Z
	}
	da = bn
	db = ck
	dc = C
aa:
	D = da
	T = db
	dd = P
	de = dc
	df = Q
	dg = R
	cl = S
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eU = m.G1
	if eU == 0 {
		goto ac
	}
	aG = dd
	E = de
	U = df
	bo = dg
ad:
	eZ = m.G1
	if eZ == 0 {
		goto ae
	}
	aa = bo
	ab = cl
af:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	aH = aG
ah:
	e3 = m.G1
	if e3 == 0 {
		goto ai
	}
	aI = aH
aj:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(k == 5) != 0 {
		goto ak
	}
al:
	e7 = m.G1
	if e7 == 0 {
		bs = aI
		bt = aa
		ac = ab
		goto c
	}
	dj = aI
am:
	e8 = m.G1
	if e8 == 0 {
		goto an
	}
	br = dj
	cm = aa
	cn = ab
ao:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 6) != 0 {
		goto ap
	}
aq:
	bs = br
	bt = cm
	ac = cn
c:
	fc = m.G1
	if fc == 0 {
		goto ar
	}
	aJ = bs
	bu = bt
as:
	fd = m.G1
	if fd == 0 {
		goto at
	}
	aK = E
au:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 7) != 0 {
		goto av
	}
aw:
	fg = m.G1
	if fg == 0 {
		bv = aJ
		bw = aK
		bx = U
		by = bu
		bz = ac
		goto k
	}
	aL = aK
ax:
	fh = m.G1
	if fh == 0 {
		goto ay
	}
	aM = aJ
	aN = U
	aO = bu
	aP = ac
az:
	fj = m.G1
	if fj == 0 {
		goto aA
	}
	aQ = aL
aB:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(k == 8) != 0 {
		goto aC
	}
aD:
	fm = m.G1
	if fm == 0 {
		bv = aM
		bw = aQ
		bx = aN
		by = aO
		bz = aP
		goto k
	}
	dp = aQ
aE:
	fn = m.G1
	if fn == 0 {
		goto aF
	}
	dr = dp
aG:
	bv = aM
	bw = dr
	bx = aN
	by = aO
	bz = aP
k:
	fo = m.G1
	if fo == 0 {
		goto aH
	}
	dt = D
	du = T
aI:
	cp = dt
	cq = du
	cr = bv
	dv = bw
	cs = bx
	ct = by
	cu = bz
aJ:
	fp = m.G1
	if fp == 0 {
		cH = cp
		cI = cq
		aU = cr
		aV = cs
		as = ct
		at = cu
		au = I
		av = l
		aw = J
		ax = f - l
		goto l
	}
	ad = cp
	dw = cq
	bA = cr
	dx = dv
	bB = cs
	ae = ct
	af = cu
	ag = I
	ah = l
	ai = J
aK:
	fq = m.G1
	if fq == 0 {
		goto aL
	}
	bC = dw
	aj = dx
aM:
	fs = m.G1
	if fs == 0 {
		goto aN
	}
	F = bC
	ak = bA
	al = bB
aO:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(k == 9) != 0 {
		goto aP
	}
	am = aj
aQ:
	fx = m.G1
	if fx == 0 {
		goto aR
	}
	aR = ad
aS:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(k == 10) != 0 {
		goto aT
	}
aU:
	fB = m.G1
	if fB == 0 {
		ao = aR
		ap = F
		aq = ak
		aT = am
		ar = al
		goto b
	}
	an = aR
aV:
	fC = m.G1
	if fC == 0 {
		goto aW
	}
	bE = an
	cv = ak
	cw = am
	cx = al
aX:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(k == 11) != 0 {
		goto aY
	}
aZ:
	ao = bE
	ap = F
	aq = cv
	aT = cw
	ar = cx
b:
	fF = m.G1
	if fF == 0 {
		cH = ao
		cI = ap
		aU = aq
		aV = ar
		as = ae
		at = af
		au = ag
		av = ah
		aw = ai
		ax = f
		goto l
	}
	cy = ao
	cz = ap
	cA = aq
	bF = aT
	cB = ar
	cC = ae
	cD = af
	cE = ag
	cF = ah
	cG = ai
a0:
	fG = m.G1
	if fG == 0 {
		goto a1
	}
	bG = cy
a2:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(k == 12) != 0 {
		goto a3
	}
a4:
	fJ = m.G1
	if fJ != 0 {
		goto a5
	}
	dE = bF - 2
a6:
	cH = bG
	cI = cz
	aU = cA
	aV = cB
	as = cC
	at = cD
	au = cE
	av = cF
	aw = cG
	ax = dE
l:
	fK = m.G1
	if fK == 0 {
		goto a7
	}
	ay = cH
	G = cI
	bH = f
a8:
	fL = m.G1
	if fL == 0 {
		goto a9
	}
	cJ = bH
ba:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(k == 13) != 0 {
		goto bb
	}
bc:
	aX = aU
	aY = cJ
	aZ = aV
m:
	fQ = m.G1
	if fQ == 0 {
		goto bd
	}
	a0 = ay
	a1 = G
	az = aX
	a2 = ax
	a3 = aY
	a4 = aZ
	a5 = as
	a6 = at
	a7 = e
	a8 = au
	a9 = av
	ba = aw
d:
	fR = m.G1
	if fR == 0 {
		goto be
	}
	bI = a0
bf:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(k == 14) != 0 {
		goto bg
	}
bh:
	bJ = bI
	bK = a1
	bL = az
	aA = a2
	bM = a3
	bN = a4
	bO = a5
	bP = a6
	bQ = a7
	bR = a8
	bS = a9
	bT = ba
	bU = g
e:
	fU = m.G1
	if fU != 0 {
		goto bi
	}
	cK = base.B2i32(aA == 0)
bj:
	fV = m.G1
	if fV == 0 {
		goto bk
	}
bl:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(k == 15) != 0 {
		goto bm
	}
f:
	fZ = m.G1
	if fZ == 0 {
		goto bn
	}
bo:
	m.StepsLeft = c
	return
o:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 72
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+68))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dS
	bb = d9
	bc = dT
	aB = dU
	cL = dV
	bV = dW
	bW = dX
	cM = dY
	cN = dZ
	bX = d0
	bY = d1
	bZ = d2
	b0 = d3
	b1 = d4
	b2 = d5
	b3 = d6
	b4 = d7
	cO = d8
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = A
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = b6
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 72
	m.StepsLeft = c
	return
q:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	k = eg
	goto r
s:
	ei = m.G0
	cP = ei - 224
	m.G0 = cP
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = cP
	b5 = aB
	bd = base.B2i32(bc == 0)
	b6 = ej
	goto t
u:
	if bd != 0 {
		bJ = bc
		bK = bV
		bL = bW
		aA = b5
		bM = bd
		bN = bX
		bO = bY
		bP = bZ
		bQ = b0
		bR = b1
		bS = b2
		bT = b3
		bU = b4
		goto e
	}
	cQ = b + 48
	g = b + 64
	goto v
x:
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if em == 0 {
		bJ = h
		bK = b7
		bL = b8
		aA = C
		bM = b9
		bN = be
		bO = K
		bP = L
		bQ = V
		bR = N
		bS = O
		bT = H
		bU = g
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = cR
	aC = base.B2i32(uint32(h-1) < uint32(cR))
	goto y
z:
	if aC == 0 {
		goto bp
	}
	cb = int32(1) << (uint(h&7) % 32)
	eo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = eo + int32(uint32(h)>>3)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cb&cc != 0 {
		goto bq
	}
	ep = int32(int64(cb) | int64(cc))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(ep)
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cT)+220))
	bf = cT
	bg = b + 212
	f = C - 1
	W = eq
	goto A
bp:
	a0 = h
	a1 = ca
	az = 16784562
	a2 = C
	a3 = aC
	a4 = be
	a5 = K
	a6 = L
	a7 = V
	a8 = N
	a9 = O
	ba = H
	goto d
bq:
	a0 = h
	a1 = cb
	az = 16784607
	a2 = C
	a3 = aC
	a4 = cc
	a5 = K
	a6 = L
	a7 = V
	a8 = N
	a9 = O
	ba = H
	goto d
B:
	cV = 0
	m.StepsLeft = c - 1
	es = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, bf, h, bg, cV)
	a = m.M
	c = m.StepsLeft
	et = m.G1
	if et == 1 {
		n = h
		o = bf
		p = bg
		q = C
		r = f
		s = W
		t = K
		u = L
		v = V
		w = N
		x = O
		y = H
		z = g
		A = cV
		goto a
	}
	X = es
	goto C
D:
	cW = 0
	cX = base.B2i32(X == cW)
	if cX != cW {
		ew = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
		bh = base.B2i32(bb == 0)
		cd = cX
		e = ex
		goto E
	}
	if base.B2i32(X != 3082)&base.B2i32(X != 7) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	ev = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ev != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
n:
	a0 = h
	a1 = X
	az = 16784585
	a2 = f
	a3 = f
	a4 = W
	a5 = K
	a6 = L
	a7 = V
	a8 = N
	a9 = O
	ba = H
	goto d
F:
	if bh != 0 {
		ad = h
		dw = bh
		bA = cd
		dx = C
		bB = W
		ae = K
		af = L
		ag = N
		ah = O
		ai = H
		goto aK
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cZ = ez << 8
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	c0 = eA << 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	c1 = eB << 24
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+17)))
	aD = c2
	P = c0
	Q = c1
	R = cZ
	S = cY
	bi = base.B2i32(eC == 0)
	l = cY | (cZ | (c0 | c1))
	goto G
H:
	if bi != 0 {
		cj = aD
		I = bi
		J = H
		goto W
	}
	Y = b + 223
	Z = b + 216
	goto I
J:
	m.StepsLeft = c - 1
	eF = Fn1925(m, aD, h, Y, Z)
	a = m.M
	c = m.StepsLeft
	c3 = 1
	eG = m.G1
	if eG == c3 {
		n = h
		o = aD
		p = P
		q = C
		r = f
		s = Q
		t = R
		u = S
		v = e
		w = Y
		x = l
		y = Z
		z = g
		A = c3
		goto a
	}
	aE = eF
	goto K
L:
	switch aE {
	case 0:
		c4 = aE
		goto P
	case 1, 2, 3, 4, 5, 6:
		goto g
	case 7:
		goto br
	default:
	}
	if aE != 3082 {
		goto g
	}
br:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	eI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	aF = b + 176
	goto M
N:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784407, aF)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = h
		o = aF
		p = P
		q = C
		r = f
		s = Q
		t = R
		u = S
		v = e
		w = Y
		x = l
		y = Z
		z = g
		A = 2
		goto a
	}
	goto O
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if bk == 2 {
		goto bs
	}
bt:
	c5 = b + 208
	*(*int32)(unsafe.Add(a, uint32(c5))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	bl = b + 192
	ce = bk
	cf = c5
	goto R
bs:
	eN = base.B2i32(bj == 0)
	if bj == 0 {
		cg = bj
		ch = bk
		ci = eN
		goto j
	}
	goto bt
S:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16956668, bl)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		n = h
		o = bl
		p = P
		q = C
		r = f
		s = Q
		t = R
		u = S
		v = e
		w = ce
		x = l
		y = cf
		z = g
		A = 3
		goto a
	}
	goto T
U:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = eR
	goto V
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(cj)+40))
	bm = 2
	c8 = base.B2i32(uint32(int32(uint32(c7)>>(uint(bm)%32))-bm) < uint32(l))
	if uint32(int32(uint32(c7)>>(uint(bm)%32))-bm) < uint32(l) {
		cy = h
		cz = c8
		cA = P
		bF = C
		cB = Q
		cC = R
		cD = S
		cE = I
		cF = l
		cG = J
		goto a0
	}
	bn = base.B2i32(l <= 0)
	ck = c8
	goto Y
Z:
	if bn != 0 {
		cp = bn
		cq = ck
		cr = P
		dv = C
		cs = Q
		ct = R
		cu = S
		goto aJ
	}
	c9 = R + (P + Q)
	da = e + 11
	db = S + c9
	dc = c9
	goto aa
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+17)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(D-3))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D-2))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	aG = dh
	E = di | (eW<<24 | eX<<16 | eY<<8)
	U = di
	bo = base.B2i32(eV == 0)
	goto ad
ae:
	if bo != 0 {
		bs = aG
		bt = bo
		ac = cl
		goto c
	}
	aa = b + 223
	ab = b + 216
	goto af
ag:
	m.StepsLeft = c - 1
	e1 = Fn1925(m, aG, E, aa, ab)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = D
		o = T
		p = aG
		q = E
		r = f
		s = U
		t = aa
		u = ab
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 4
		goto a
	}
	aH = e1
	goto ah
ai:
	switch aH {
	case 0:
		dj = aH
		goto am
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto bu
	default:
	}
	if aH != 3082 {
		goto h
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	aI = b + 128
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784407, aI)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		n = D
		o = T
		p = aI
		q = E
		r = f
		s = U
		t = aa
		u = ab
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 5
		goto a
	}
	goto al
an:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if bq == 2 {
		goto bv
	}
bw:
	dk = b + 160
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	br = b + 144
	cm = bq
	cn = dk
	goto ao
bv:
	e9 = base.B2i32(bp == 0)
	if bp == 0 {
		bs = bp
		bt = bq
		ac = e9
		goto c
	}
	goto bw
ap:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16956668, br)
	a = m.M
	c = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		n = D
		o = T
		p = br
		q = E
		r = f
		s = U
		t = cm
		u = cn
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 6
		goto a
	}
	goto aq
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = base.B2i32(uint32(E-1) < uint32(dl))
	bu = dl
	goto as
at:
	if aJ != 0 {
		aL = E
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aK = b + 112
	goto au
av:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784562, aK)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		n = D
		o = T
		p = aJ
		q = aK
		r = f
		s = U
		t = bu
		u = ac
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 7
		goto a
	}
	goto aw
ay:
	dm = int32(1) << (uint(U&7) % 32)
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = fi + int32(uint32(aL)>>3)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	aM = dm
	aN = dn
	aO = do
	aP = base.B2i32(dm&do == 0)
	goto az
aA:
	if aP != 0 {
		dp = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aQ = b + 96
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784607, aQ)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		n = D
		o = T
		p = aM
		q = aQ
		r = f
		s = aN
		t = aO
		u = aP
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 8
		goto a
	}
	goto aD
aF:
	dq = aM | aO
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dq)
	dr = dq
	goto aG
aH:
	ds = D + 4
	co = T - 1
	if co != 0 {
		D = ds
		T = co
		dd = bv
		de = bw
		df = bx
		dg = by
		cl = bz
		goto ab
	}
	dt = ds
	du = co
	goto aI
aL:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+17)))
	bC = base.B2i32(fr == 0)
	aj = dy
	goto aM
aN:
	if bC != 0 {
		ao = ad
		ap = bC
		aq = bA
		aT = aj
		ar = bB
		goto b
	}
	ft = base.B2i32(f == 0)
	if f == 0 {
		ao = ad
		ap = ft
		aq = bA
		aT = aj
		ar = bB
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	dA = 16711935
	F = base.I32_rotr(dz&dA, int32(8)) | base.I32_rotr(dz, int32(24))&dA
	ak = b + 223
	al = b + 216
	goto aO
aP:
	m.StepsLeft = c - 1
	fv = Fn1925(m, aj, F, ak, al)
	a = m.M
	c = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		n = ad
		o = F
		p = ak
		q = aj
		r = f
		s = al
		t = ae
		u = af
		v = e
		w = ag
		x = ah
		y = ai
		z = g
		A = 9
		goto a
	}
	am = fv
	goto aQ
aR:
	switch am {
	case 0:
		an = ad
		goto aV
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		goto bx
	default:
	}
	if am != 3082 {
		goto i
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	fy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if fy != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	aR = b + 32
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784407, aR)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		n = aR
		o = F
		p = ak
		q = am
		r = f
		s = al
		t = ae
		u = af
		v = e
		w = ag
		x = ah
		y = ai
		z = g
		A = 10
		goto a
	}
	goto aU
aW:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	dB = base.B2i32(bD != 4)
	if dB == 0 {
		goto by
	}
	dD = dB
bz:
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	bE = b + 48
	cv = bD
	cw = aS
	cx = dD
	goto aX
by:
	dC = base.B2i32(an == aS)
	if an == aS {
		ao = an
		ap = F
		aq = bD
		aT = aS
		ar = dC
		goto b
	}
	dD = dC
	goto bz
aY:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16956668, bE)
	a = m.M
	c = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		n = bE
		o = F
		p = cv
		q = cw
		r = f
		s = cx
		t = ae
		u = af
		v = e
		w = ag
		x = ah
		y = ai
		z = g
		A = 11
		goto a
	}
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	bG = b + 80
	goto a2
a3:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784684, bG)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		n = bG
		o = cz
		p = cA
		q = bF
		r = f
		s = cB
		t = cC
		u = cD
		v = e
		w = cE
		x = cF
		y = cG
		z = g
		A = 12
		goto a
	}
	goto a4
a5:
	dE = bF
	goto a6
a7:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = 16711935
	dH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ay = base.I32_rotr(dF&dG, int32(8)) | base.I32_rotr(dF, int32(24))&dG
	G = dH
	bH = base.B2i32(dH == 0)
	goto a8
a9:
	if bH != 0 {
		aX = aU
		aY = bH
		aZ = aV
		goto m
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+28)))
	dI = 0
	dJ = base.B2i32(fM&32 == dI)
	if dJ != dI {
		cJ = dJ
		goto ba
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(aW)+144))
	*(*int32)(unsafe.Add(a, uint32(aW)+144)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dK
	fN = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	dL = fN - 1
	*(*int32)(unsafe.Add(a, uint32(aW)+128)) = dL
	aX = aW
	aY = dL
	aZ = dK
	goto m
bb:
	m.StepsLeft = c - 1
	Fn1638(m, G)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		n = ay
		o = G
		p = aU
		q = ax
		r = cJ
		s = aV
		t = as
		u = at
		v = e
		w = au
		x = av
		y = aw
		z = g
		A = 13
		goto a
	}
	goto bc
bd:
	if ay != 0 {
		h = ay
		b7 = G
		b8 = aX
		C = ax
		b9 = aY
		be = aZ
		K = as
		L = at
		V = e
		N = au
		O = av
		H = aw
		goto w
	}
	bJ = ay
	bK = G
	bL = aX
	aA = ax
	bM = aY
	bN = aZ
	bO = as
	bP = at
	bQ = e
	bR = au
	bS = av
	bT = aw
	bU = g
	goto e
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	bI = b + 16
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn1976(m, d, az, bI)
	a = m.M
	c = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		n = bI
		o = a1
		p = az
		q = a2
		r = a3
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = a9
		y = ba
		z = g
		A = 14
		goto a
	}
	goto bh
bi:
	cK = bJ
	goto bj
bk:
	if cK != 0 {
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b6 != fW {
		goto f
	}
	if bb != 0 {
		goto bA
	}
	dM = 16855173
bB:
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB - aA
	goto bl
bA:
	dM = 16863456
	goto bB
bm:
	m.StepsLeft = c - 1
	Fn1976(m, d, 16784760, b)
	a = m.M
	c = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		n = cK
		o = bK
		p = bL
		q = aA
		r = bM
		s = bN
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = bT
		z = bU
		A = 15
		goto a
	}
	goto f
bn:
	m.G0 = b + 224
	goto bo
}
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var s, gz, gA, gB, gC, gD, o, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, bh, c, E, bP, bQ, bR, di, dj int32
	var bS, dk, dl, bT, bU, dm, dn, bV, bW, gV, gW, gX, gY, gZ, g0, g1 int32
	var ai, g2, g3, aE, do, dp, g4, w, bX, dq, g5, bY, g6, dr, ds, dt int32
	var du, dv, dw, aj, dx, bZ, b0, dy, dz, b1, dA, dB, b2, dC, g7, b3 int32
	var g8, dD, dE, dF, dG, dH, dI, ak, dJ, b4, b5, g9, dK, b6, dL, dM int32
	var dN, ha, dO, b7, b8, dP, dQ, dR, dS, dT, b9, ca, cb, bi, d, cc int32
	var cd, bj, ce, hb, B, I, x, cf, dU, dV, a2, b, p, y, N, e int32
	var F, hc, dW, a3, a4, hd, J, dX, al, O, dY, dZ, d0, am, n, bk int32
	var he, d1, hf, hg, d2, hh, d3, hi, cg, d4, d5, d6, hj, d7, an, ao int32
	var ap, r, d8, aq, P, ch, d9, bl, g, l, ea, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, eb, hu, ec, hv, hw, hx, hy, ed, ee, ef, hz int32
	var ci, hA, bm, hB, z, eg, cj, eh, hC, ck, hD, ei, ej, ek, el, em int32
	var en, eo, cl, hE, aF, ep, eq, cm, bn, bo, C, A, hF, cn, er, es int32
	var et, eu, bp, co, cp, hG, ev, hH, hI, hJ, ar, aG, ew, hK, ex, as int32
	var bq, hL, hM, ey, hN, ez, eA, br, a5, cq, hO, hP, hQ, hR, hS, bs int32
	var a6, a7, a8, hT, hU, eB, hV, cr, hW, eC, cs, a9, bt, bu, hX, bv int32
	var hY, hZ, h0, ct, h1, cu, eD, eE, eF, eG, h2, bw, eH, bx, cv, cw int32
	var eI, h3, h4, eJ, cx, eK, cy, ba, eL, by, eM, eN, aH, aI, at, h5 int32
	var eO, h6, bb, t, bz, h7, eP, cz, eQ, h8, cA, h9, eR, eS, eT, eU int32
	var eV, eW, eX, cB, ia, au, eY, eZ, bc, bA, bd, G, ib, bB, ic, id int32
	var ie, ig, bC, ih, ii, cC, e0, ij, e1, cD, e2, e3, e4, e5, ik, bD int32
	var il, bE, cE, cF, e6, im, in, e7, cG, e8, cH, e9, fa, bF, aJ, fb int32
	var bG, bH, io, cI, fc, fd, fe, ff, fg, fh, fi, fj, fk, ip, fl, Q int32
	var K, H, R, S, T, U, V, iq, fm, fn, fo, fp, fq, fr, fs, ft int32
	var ir, W, cJ, cK, fu, fv, fw, fx, fy, L, D, aK, av, aw, ax, ay int32
	var az, is, be, it, iu, bf, bI, fz, fA, bg, fB, cL, cM, cN, cO, cP int32
	var cQ, iv, bJ, iw, ix, iy, iz, cR, cS, cT, cU, cV, cW, cX, iA, iB int32
	var iC, fC, fD, cY, cZ, fE, fF, c0, fG, fH, fI, c1, fJ, fK, iD, iE int32
	var iF, iG, iH, h, i, j, k, iI, fL, aA, aL, bK, bL, bM, iJ, iK int32
	var iL, c2, iM, fM, fN, X, Y, iN, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, iO, iP, iQ, iR, iS, iT, q, iU, iV, iW int32
	var fO, iX, iY, c3, c4, u, v, aB, fP, c5, c6, Z, c7, c8, c9, aa float64
	var ab, fQ, fR, aC, aD, fS, fT, a0, a1 float64
	var fU, da, fV, fW, fX, fY, fZ, iZ, ac, f0, db, f1, f2, f3, f4, f5 int64
	var i0, ad, i1, i2, i3, i4, i5, i6, i7, i8, bN, f6, f7, dc, f8, i9 int64
	var ja, jb, jc, jd, ae, f9, ga, gb, gc, gd, ge, gf, af, je, jf, jg int64
	var jh, ji, jj, jk, jl, bO, gg, jm, jn, jo, jp, jq, jr, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, dd, gh, gi, de int64
	var gj, df, gk, gl, gm, gn, gp, jH, ag, gq, dg, gr, gs, gt, gu, gv int64
	var jI, ah, jJ, jK, jL, jM, jN, jO, jP, jQ, dh, gw, gx, gy int64
	s = 0
	fO = float64(0)
	gz = m.G1
	if gz == 2 {
		goto u
	}
	bh = l0
	c = l1
	E = l2
	bP = l3
	bQ = s
	bR = s
	di = s
	dj = s
	bS = s
	dk = s
	dl = s
	bT = s
	bU = s
	dm = s
	dn = s
	bV = s
	bW = s
	c3 = fO
	c4 = fO
v:
	gV = m.G1
	if gV == 2 {
		goto w
	}
	ai = s
x:
	g2 = m.G1
	if g2 == 0 {
		goto y
	}
	ca = bP
	cb = bQ
	bi = di
	d = dj
	cc = dk
	cd = dl
	bj = dm
	ce = dn
z:
	hb = m.G1
	if hb == 0 {
		goto A
	}
	B = bV
B:
	I = bh
	x = ca
	cf = cb
	dU = bR
	dV = bi
	a2 = bS
	b = cc
	p = cd
	y = bT
	N = bU
	e = ce
	F = bW
	u = c3
	v = c4
C:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	hc = m.G1
	if hc == 0 {
		goto D
	}
	a3 = dU
	a4 = dV
E:
	hd = m.G1
	if hd == 0 {
		goto F
	}
	bm = a4
G:
	hB = m.G1
	if hB == 0 {
		goto H
	}
	bn = cf
	bo = a3
	C = bm
	A = a2
I:
	hF = m.G1
	if hF == 0 {
		goto J
	}
	bp = I
	co = bo
	cp = y
K:
	hG = m.G1
	ev = 0
	if base.B2i32(hG == ev)|base.B2i32(ai == ev) != 0 {
		goto L
	}
M:
	hI = m.G1
	if hI == 0 {
		goto N
	}
	ar = bp
	aG = co
	ew = cp
O:
	hK = m.G1
	if hK == 0 {
		goto P
	}
	as = ew
	bq = N
Q:
	hL = m.G1
	if hL == 0 {
		goto R
	}
	br = bn
	a5 = aG
	cq = bq
S:
	hO = m.G1
	if hO == 0 {
		goto T
	}
	bs = br
	a6 = as
	a7 = cq
	a8 = F
U:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ai == 1) != 0 {
		goto V
	}
	cr = a5
W:
	hW = m.G1
	if hW == 0 {
		goto X
	}
	eC = bs
	cs = cr
	a9 = a6
	bt = a7
	bu = a8
Y:
	hX = m.G1
	if hX != 0 {
		goto Z
	}
	bv = d - -64
aa:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ai == 2) != 0 {
		goto ab
	}
	ct = cs
ac:
	h1 = m.G1
	if h1 == 0 {
		goto ad
	}
	cu = bv
	eD = ct
	eE = a9
	eF = bt
	eG = bu
ae:
	h2 = m.G1
	if h2 == 0 {
		goto af
	}
	ba = ar
	eL = cu
	by = eD
	eM = C
	eN = A
	aH = eE
	aI = eF
	at = eG
ag:
	h5 = m.G1
	if h5 == 0 {
		goto ah
	}
	bb = eL
	t = eM
	bz = eN
ai:
	h7 = m.G1
	if h7 == 0 {
		goto aj
	}
	bc = bb
	bA = by
	bd = t
	G = bz
ak:
	ib = m.G1
	if ib == 0 {
		goto al
	}
	bB = ba
am:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ai == 3) != 0 {
		goto an
	}
ao:
	ie = m.G1
	if ie == 0 {
		goto ap
	}
	bC = bB
aq:
	ih = m.G1
	if ih == 0 {
		goto ar
	}
	bF = bC
	aJ = bc
	fb = bA
	bG = bd
	bH = G
as:
	io = m.G1
	if io == 0 {
		goto at
	}
	fc = bF
	fd = aJ
	fe = fb
	ff = bG
	fg = bH
	fh = aH
	fi = aI
	fj = at
	c8 = u
	c9 = v
au:
	if base.F64_lt(c8, c9) != 0 {
		goto av
	}
	fk = 0
aw:
	ip = m.G1
	if ip != 0 {
		goto ax
	}
	fl = fk
ay:
	Q = fc
	K = fd
	H = fl
	R = ff
	S = fg
	T = fh
	U = fi
	V = fj
	aa = c8
	ab = c9
d:
	iq = m.G1
	if iq == 0 {
		goto az
	}
	fm = Q
	fn = K
	fo = H
	fp = R
	fq = S
	fr = T
	fs = U
	ft = V
	fQ = aa
	fR = ab
aA:
	ir = m.G1
	if ir == 0 {
		goto aB
	}
	fw = fn
	fx = fo
	fy = fp
aC:
	L = fm
	D = fw
	aK = fx
	av = fy
	aw = fq
	ax = fr
	ay = fs
	az = ft
	aC = fQ
	aD = fR
k:
	is = m.G1
	if is == 0 {
		goto aD
	}
	cL = x
	cM = aK
	cN = av
	cO = b
	cP = p
	cQ = e
aE:
	iv = m.G1
	if iv == 0 {
		goto aF
	}
	bJ = L
aG:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(ai == 4) != 0 {
		goto aH
	}
aI:
	iy = m.G1
	if iy == 0 {
		goto aJ
	}
	cR = bJ
	cS = cL
	cT = cM
	cU = cN
	cV = cO
	cW = cP
	cX = cQ
m:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	fC = cR
	fD = cS
	cY = D
	cZ = cT
	fE = cU
	fF = aw
	c0 = cV
	fG = cW
	fH = ax
	fI = ay
	c1 = cX
	fJ = B
	fK = az
	fS = aC
	fT = aD
aL:
	iD = m.G1
	if iD == 0 {
		goto aM
	}
aN:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ai == 5) != 0 {
		goto aO
	}
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	h = cY
	i = cZ
	j = c0
	k = c1
a:
	iI = m.G1
	if iI != 0 {
		goto aR
	}
	fL = base.B2i32(h == 0)
aS:
	aA = i
	aL = d
	bK = j
	bL = k
	bM = fL
l:
	iJ = m.G1
	if iJ == 0 {
		goto aT
	}
	fN = aA
aU:
	X = fN
	Y = aL
c:
	iN = m.G1
	if iN == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 84
	gD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(o)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	iX = *(*float64)(unsafe.Add(a, uint32(o)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(o)+52))
	gP = *(*int32)(unsafe.Add(a, uint32(o)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+60))
	gR = *(*int32)(unsafe.Add(a, uint32(o)+64))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+68))
	iY = *(*float64)(unsafe.Add(a, uint32(o)+72))
	gT = *(*int32)(unsafe.Add(a, uint32(o)+80))
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = gE
	c = gU
	E = gF
	bP = gG
	bQ = gH
	bR = gI
	di = gJ
	dj = gK
	bS = gL
	dk = gM
	dl = gN
	bT = gO
	bU = gP
	dm = gQ
	dn = gR
	bV = gS
	bW = gT
	c3 = iX
	c4 = iY
	goto v
e:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = aZ
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aT
	*(*float64)(unsafe.Add(a, uint32(q)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = aX
	*(*float64)(unsafe.Add(a, uint32(q)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = aY
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 84
	m.StepsLeft = f
	return 0
w:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	ai = g1
	goto x
y:
	g3 = m.G0
	aE = g3 - 112
	m.G0 = aE
	do = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bP != 0 {
		goto aW
	}
	dA = 0
	dB = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if dA <= dB {
		goto aX
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	dC = b2 & 255
	if 0 <= b2 {
		goto aY
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= b3 {
		goto aZ
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f0 = base.I64_extend_i32_u(dD) & 255
	if 0 <= dD {
		ad = f0
		ak = c
		goto f
	}
	db = 255
	dE = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	f1 = base.I64_extend_i32_u(b2)&db<<14 ^ base.I64_extend_i32_u(b3)&db<<7 ^ f0<<21 ^ base.I64_extend_i32_u(dE)&db ^ 270548992
	if 0 <= dE {
		ad = f1
		ak = c + 3
		goto f
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	f2 = base.I64_extend_i32_u(dF)&255 ^ f1<<7 ^ 16384
	if 0 <= dF {
		ad = f2
		ak = c + 4
		goto f
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	f3 = base.I64_extend_i32_u(dG)&255 ^ f2<<7 ^ 16384
	if 0 <= dG {
		ad = f3
		ak = c + 5
		goto f
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	f4 = base.I64_extend_i32_u(dH)&255 ^ f3<<7 ^ 16384
	if 0 <= dH {
		ad = f4
		ak = c + 6
		goto f
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	f5 = base.I64_extend_i32_u(dI)&255 ^ f4<<7 ^ 16384
	if 0 <= dI {
		ad = f5
		ak = c + 7
		goto f
	}
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ad = i0 | f5<<8 ^ 32768
	ak = c + 8
f:
	if 4294967296 <= uint64(ad) {
		goto a0
	}
	dJ = base.I32_wrap_i64(ad)
a1:
	b4 = dJ
	b5 = ak - c + 1
n:
	*(*int32)(unsafe.Add(a, uint32(aE+108))) = b4
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	dK = b5 & 255
	b6 = g9
a2:
	dP = dK
	dQ = bQ
	dR = do
	dS = b6
	dT = dA
	b9 = b6
a3:
	ca = dP
	cb = dQ
	bi = base.B2i32(uint32(bh) < uint32(b9))
	d = aE
	cc = dR
	cd = b9
	bj = dS
	ce = dT
	goto z
o:
	dP = dO
	dQ = b8
	dR = do + 40
	dS = b7
	dT = 1
	b9 = b8 + b7
	goto a3
p:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[23]))))
	dO = dL
	b7 = dN
	b8 = ha
	goto o
aW:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if 0 <= dp {
		goto a4
	}
	w = c + 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	dq = bX & 255
	if 0 <= bX {
		goto a5
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	if 0 <= bY {
		goto a6
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	fU = base.I64_extend_i32_u(dr) & 255
	if 0 <= dr {
		ac = fU
		aj = w
		goto g
	}
	da = 255
	ds = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	fV = base.I64_extend_i32_u(bX)&da<<14 ^ base.I64_extend_i32_u(bY)&da<<7 ^ fU<<21 ^ base.I64_extend_i32_u(ds)&da ^ 270548992
	if 0 <= ds {
		ac = fV
		aj = c + 4
		goto g
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(w)+4)))
	fW = base.I64_extend_i32_u(dt)&255 ^ fV<<7 ^ 16384
	if 0 <= dt {
		ac = fW
		aj = c + 5
		goto g
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(w)+5)))
	fX = base.I64_extend_i32_u(du)&255 ^ fW<<7 ^ 16384
	if 0 <= du {
		ac = fX
		aj = c + 6
		goto g
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(w)+6)))
	fY = base.I64_extend_i32_u(dv)&255 ^ fX<<7 ^ 16384
	if 0 <= dv {
		ac = fY
		aj = c + 7
		goto g
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(w)+7)))
	fZ = base.I64_extend_i32_u(dw)&255 ^ fY<<7 ^ 16384
	if 0 <= dw {
		ac = fZ
		aj = c + 8
		goto g
	}
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	ac = iZ | fZ<<8 ^ 32768
	aj = c + 9
g:
	if 4294967296 <= uint64(ac) {
		goto a7
	}
	dx = base.I32_wrap_i64(ac)
a8:
	bZ = dx
	b0 = aj - w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(aE - -64))) = bZ
	dy = b0&255 + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if uint32(b1) < 128 {
		dL = dy
		dM = b1
		dN = dz
		goto p
	}
	dO = dy
	b7 = dz
	b8 = int32(uint32(b1-12) >> 1)
	goto o
a4:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dL = 2
	dM = dp
	dN = g4
	goto p
a5:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = g5&127<<7 | dq
	b0 = 2
	goto q
a6:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = bY&255 | (dq<<7&16256 | g6&127<<14)
	b0 = 3
	goto q
a7:
	dx = -1
	goto a8
aX:
	dK = 1
	b6 = dB & 255
	goto a2
aY:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b4 = g7&127<<7 | dC
	b5 = 2
	goto n
aZ:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b4 = b3&255 | (dC<<7&16256 | g8&127<<14)
	b5 = 3
	goto n
a0:
	dJ = -1
	goto a1
A:
	if bi != 0 {
		fC = bh
		fD = ca
		cY = cb
		cZ = bR
		fE = bi
		fF = bS
		c0 = cc
		fG = cd
		fH = bT
		fI = bU
		c1 = ce
		fJ = bV
		fK = bW
		fS = c3
		fT = c4
		goto aL
	}
	B = E + 23
	goto B
D:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a3 = dW
	a4 = base.B2i32(dW&36 == 0)
	goto E
F:
	if a4 == 0 {
		goto a9
	}
	if a3&8 != 0 {
		goto ba
	}
	bm = base.B2i32(a3&2 == 0)
	goto G
a9:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if 10 <= uint32(J) {
		goto bb
	}
	al = -1
	switch J {
	case 0:
		h = J
		i = al
		j = b
		k = e
		goto a
	default:
	case 7:
		goto bc
	}
	n = c + p
	f8 = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = J - 1
	switch bk {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	case 4:
		goto bh
	case 5:
		goto bi
	default:
	}
	an = n
	ao = bk
	ap = y
	af = base.I64_extend_i32_u(J - 8)
h:
	if af < f8 {
		h = J
		i = al
		j = b
		k = e
		goto a
	}
	if af <= f8 {
		L = I
		D = J
		aK = al
		av = an
		aw = ao
		ax = ap
		ay = N
		az = F
		aC = u
		aD = v
		goto k
	}
	h = J
	i = 1
	j = b
	k = e
	goto a
bb:
	if J == 10 {
		goto bj
	}
	dX = 1
bk:
	aA = dX
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
bj:
	dX = -1
	goto bk
bc:
	O = c + p
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+7)))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(O))))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	bN = i2 + (i1<<48 | i3<<56 | i4<<40 | i5<<32 | i6<<24 | i7<<16 | i8<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bN
	dY = 8
	if bN&4503599627370495 != 0 {
		goto bl
	}
	dZ = dY
bm:
	f6 = 9218868437227405312
	if bN&f6 != f6 {
		goto bn
	}
	d0 = dZ
bo:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(d0)
	am = 7
	aB = base.F64_reinterpret_i64(bN)
	if base.F64_ne(aB, aB) != 0 {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	if base.F64_lt(aB, float64(-9.223372036854776e+18)) != 0 {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	if base.F64_ge(aB, float64(9.223372036854776e+18)) != 0 {
		goto bp
	}
	f7 = base.I64_trunc_sat_f64_s(aB)
	dc = *(*int64)(unsafe.Add(a, uint32(b)))
	if dc < f7 {
		goto bq
	}
	if f7 < dc {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	fP = base.F64_convert_i64_s(dc)
	if base.F64_lt(fP, aB) == 0 {
		fc = I
		fd = am
		fe = al
		ff = a4
		fg = a2
		fh = y
		fi = N
		fj = F
		c8 = aB
		c9 = fP
		goto au
	}
	h = am
	i = 1
	j = b
	k = e
	goto a
bl:
	dZ = 1
	goto bm
bn:
	d0 = dY
	goto bo
bp:
	h = am
	i = 1
	j = b
	k = e
	goto a
bq:
	h = am
	i = 1
	j = b
	k = e
	goto a
bi:
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	f9 = 56
	ga = 65280
	gb = 40
	gc = 16711680
	gd = 24
	ge = 4278190080
	gf = 8
	an = n
	ao = bk
	ap = y
	af = ae<<(uint(f9)%64) | ae&ga<<(uint(gb)%64) | (ae&gc<<(uint(gd)%64) | ae&ge<<(uint(gf)%64)) | (int64(uint64(ae)>>(uint(gb)%64))&ga | int64(uint64(ae)>>(uint(f9)%64)) | (int64(uint64(ae)>>(uint(gf)%64))&ge | int64(uint64(ae)>>(uint(gd)%64))&gc))
	goto h
bh:
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	hj = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d7 = d6 | hj<<8
	an = n
	ao = d7
	ap = d6
	af = ja | (jb<<16 | jc<<24 | jd<<8) | base.I64_extend_i32_u(d7)<<32
	goto h
bg:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	d4 = 16711935
	d5 = base.I32_rotr(cg&d4, int32(8))
	an = cg
	ao = d5
	ap = y
	af = base.I64_extend_i32_s(d5 | base.I32_rotr(cg, int32(24))&d4)
	goto h
bf:
	hg = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d2 = hg << 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	d3 = d2 | hh<<8
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	an = n
	ao = d3
	ap = d2
	af = base.I64_extend_i32_s(d3 | hi)
	goto h
be:
	he = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d1 = he << 8
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	an = n
	ao = d1
	ap = y
	af = base.I64_extend_i32_s(d1 | hf)
	goto h
bd:
	i9 = int64(*(*int8)(unsafe.Add(a, uint32(n))))
	an = n
	ao = bk
	ap = y
	af = i9
	goto h
ba:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if 10 <= uint32(r) {
		goto br
	}
	aq = -1
	switch r {
	case 0:
		h = r
		i = aq
		j = b
		k = e
		goto a
	default:
	case 7:
		goto bs
	}
	g = c + p
	l = d - -64
	switch r {
	case 0, 11:
		goto bt
	case 1:
		goto bu
	case 2:
		goto bv
	case 3:
		goto bw
	case 4:
		goto bx
	case 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8, 9:
		goto bB
	case 10:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32(r-12) >> (uint(ci) % 32))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(r&ci<<(uint(ci)%32))+uint32(_consts[24]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hA)
b:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(Z, Z) != 0 {
		goto bD
	}
	if base.F64_lt(Z, float64(-9.223372036854776e+18)) != 0 {
		goto bE
	}
	if base.F64_ge(Z, float64(9.223372036854776e+18)) != 0 {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	gi = base.I64_trunc_sat_f64_s(Z)
	de = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if de < gi {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	if gi < de {
		goto bF
	}
	c7 = base.F64_convert_i64_s(de)
	if base.F64_lt(c7, Z) != 0 {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	Q = I
	K = r
	H = base.F64_lt(Z, c7)
	R = a4
	S = l
	T = y
	U = N
	V = F
	aa = Z
	ab = c7
	goto d
br:
	if r == 10 {
		goto bG
	}
	d8 = 1
bH:
	aA = d8
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
bG:
	d8 = -1
	goto bH
bs:
	P = c + p
	je = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(P))))
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	jj = int64(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	bO = jf + (je<<48 | jg<<56 | jh<<40 | ji<<32 | jj<<24 | jk<<16 | jl<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bO
	gg = 9218868437227405312
	ch = base.B2i32(bO&4503599627370495 == 0) | base.B2i32(bO&gg != gg)
	if ch != 0 {
		goto bI
	}
	d9 = 1
bJ:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(d9)
	bl = 7
	if ch == 0 {
		h = bl
		i = aq
		j = b
		k = e
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)))
	c6 = base.F64_reinterpret_i64(bO)
	if base.F64_gt(c5, c6) != 0 {
		h = bl
		i = aq
		j = b
		k = e
		goto a
	}
	if base.F64_lt(c5, c6) == 0 {
		L = I
		D = bl
		aK = aq
		av = ch
		aw = a2
		ax = y
		ay = N
		az = F
		aC = c5
		aD = c6
		goto k
	}
	h = bl
	i = 1
	j = b
	k = e
	goto a
bI:
	d9 = 8
	goto bJ
bB:
	hz = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hz)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(r - 8)
	goto b
bA:
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jF = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	jG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	dd = jz + (jA<<48 | jB<<56 | jC<<40 | jD<<32 | jE<<24 | jF<<16 | jG<<8)
	*(*int64)(unsafe.Add(a, uint32(l))) = dd
	ed = 8
	if dd&4503599627370495 != 0 {
		goto bK
	}
	ee = ed
bL:
	gh = 9218868437227405312
	if dd&gh != gh {
		goto bM
	}
	ef = ee
bN:
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ef)
	goto b
bz:
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	js = int64(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	jx = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	hy = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hy)
	*(*int64)(unsafe.Add(a, uint32(l))) = jr + (jx<<48 | jy<<56 | jw<<40 | jv<<32 | ju<<24 | jt<<16 | js<<8)
	goto b
by:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hw = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jp = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hx = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hx)
	*(*int64)(unsafe.Add(a, uint32(l))) = jn | (jp<<16 | jq<<24 | jo<<8) | base.I64_extend_i32_u(hv|hw<<8)<<32
	goto b
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	hu = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hu)
	ec = 16711935
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(base.I32_rotr(eb, int32(24))&ec | base.I32_rotr(eb&ec, int32(8)))
	goto b
bw:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hs = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	ht = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ht)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(hq | (hr<<8 | hs<<16))
	goto b
bv:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ho = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	hp = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(hn | ho<<8)
	goto b
bu:
	jm = int64(*(*int8)(unsafe.Add(a, uint32(g))))
	hm = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hm)
	*(*int64)(unsafe.Add(a, uint32(l))) = jm
	goto b
bt:
	hl = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hl)
	goto b
bC:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ea
	hk = 1025
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hk)
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	goto b
bK:
	ee = 1
	goto bL
bM:
	ef = ed
	goto bN
bD:
	h = r
	i = 1
	j = b
	k = e
	goto a
bE:
	h = r
	i = 1
	j = b
	k = e
	goto a
bF:
	h = r
	i = 1
	j = b
	k = e
	goto a
H:
	if bm != 0 {
		ba = I
		eL = cf
		by = a3
		eM = bm
		eN = a2
		aH = y
		aI = N
		at = F
		goto ag
	}
	z = c + x
	eg = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if 0 <= eg {
		goto bO
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	eh = cj & 255
	if 0 <= cj {
		goto bP
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 0 <= ck {
		goto bQ
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	gj = base.I64_extend_i32_u(ei) & 255
	if 0 <= ei {
		ag = gj
		goto i
	}
	df = 255
	ej = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	gk = base.I64_extend_i32_u(cj)&df<<14 ^ base.I64_extend_i32_u(ck)&df<<7 ^ gj<<21 ^ base.I64_extend_i32_u(ej)&df ^ 270548992
	if 0 <= ej {
		ag = gk
		goto i
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(z)+4)))
	gl = base.I64_extend_i32_u(ek)&255 ^ gk<<7 ^ 16384
	if 0 <= ek {
		ag = gl
		goto i
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(z)+5)))
	gm = base.I64_extend_i32_u(el)&255 ^ gl<<7 ^ 16384
	if 0 <= el {
		ag = gm
		goto i
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(z)+6)))
	gn = base.I64_extend_i32_u(em)&255 ^ gm<<7 ^ 16384
	if 0 <= em {
		ag = gn
		goto i
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(z)+7)))
	gp = base.I64_extend_i32_u(en)&255 ^ gn<<7 ^ 16384
	if 0 <= en {
		ag = gp
		goto i
	}
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ag = jH | gp<<8 ^ 32768
i:
	if 4294967296 <= uint64(ag) {
		goto bR
	}
	eo = base.I32_wrap_i64(ag)
bS:
	cl = eo
r:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cl
	hE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aF = hE
bT:
	if uint32(aF) < 12 {
		goto bU
	}
	ep = 1
	eq = 7
	if aF&ep == 0 {
		h = eq
		i = ep
		j = b
		k = e
		goto a
	}
	cm = int32(uint32(aF-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cm
	bn = eq
	bo = base.B2i32(uint32(I) < uint32(cm+p))
	C = aF
	A = cm
	goto I
bO:
	aF = eg & 255
	goto bT
bP:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cl = hC&127<<7 | eh
	goto r
bQ:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cl = ck&255 | (eh<<7&16256 | hD&127<<14)
	goto r
bR:
	eo = -1
	goto bS
bU:
	h = aF
	i = -1
	j = b
	k = e
	goto a
J:
	if bo == 0 {
		goto bV
	}
	et = bo
	eu = y
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 93862
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16837379
	bp = d + 48
	co = et
	cp = eu
	goto K
bV:
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+8)))
	es = base.B2i32(uint32(e) < uint32(er))
	if uint32(e) < uint32(er) {
		ar = I
		aG = cn
		ew = es
		goto O
	}
	et = cn
	eu = es
	goto bW
L:
	m.StepsLeft = f - 1
	Fn1577(m, 11, 16911088, bp)
	a = m.M
	f = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aM = bp
		aN = x
		aO = bn
		aP = co
		aQ = C
		aR = A
		aS = b
		aT = p
		aU = cp
		aV = N
		aW = e
		aX = B
		aY = F
		a0 = u
		a1 = v
		aZ = 0
		goto e
	}
	goto M
N:
	hJ = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hJ)
	X = 0
	Y = d
	goto c
P:
	ex = *(*int32)(unsafe.Add(a, uint32(e<<2+aG)+20))
	as = ex
	bq = base.B2i32(ex == 0)
	goto Q
R:
	if bq != 0 {
		cu = bn
		eD = aG
		eE = as
		eF = bq
		eG = F
		goto ae
	}
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(hM)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+82)) = uint8(ey)
	hN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = hN
	ez = c + p
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	br = base.B2i32(eA != ey)
	a5 = ez
	cq = eA
	goto S
T:
	if br != 0 {
		eC = br
		cs = a5
		a9 = as
		bt = cq
		bu = F
		goto Y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = hP
	a6 = hR
	a7 = hQ
	a8 = hS
	goto U
V:
	m.StepsLeft = f - 1
	hU = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bs, A, a5, a7, a8)
	a = m.M
	f = m.StepsLeft
	eB = 1
	hV = m.G1
	if hV == eB {
		aM = ar
		aN = x
		aO = bs
		aP = a5
		aQ = C
		aR = A
		aS = b
		aT = p
		aU = a6
		aV = a7
		aW = e
		aX = B
		aY = a8
		a0 = u
		a1 = v
		aZ = eB
		goto e
	}
	cr = hU
	goto W
X:
	Q = ar
	K = C
	H = cr
	R = C
	S = A
	T = a6
	U = a7
	V = a8
	aa = u
	ab = v
	goto d
Z:
	bv = eC
	goto aa
ab:
	m.StepsLeft = f - 1
	hZ = Fn2024(m, bv, b, a9, B)
	a = m.M
	f = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		aM = ar
		aN = x
		aO = bv
		aP = cs
		aQ = C
		aR = A
		aS = b
		aT = p
		aU = a9
		aV = bt
		aW = e
		aX = B
		aY = bu
		a0 = u
		a1 = v
		aZ = 2
		goto e
	}
	ct = hZ
	goto ac
ad:
	Q = ar
	K = C
	H = ct
	R = C
	S = A
	T = a9
	U = bt
	V = bu
	aa = u
	ab = v
	goto d
af:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A < bw {
		goto bX
	}
	bx = bw
bY:
	if bx != 0 {
		goto bZ
	}
b0:
	cy = 0
b1:
	if cy != 0 {
		h = cu
		i = cy
		j = b
		k = e
		goto a
	}
	Q = ar
	K = C
	H = A - bw
	R = C
	S = A
	T = bw
	U = eH
	V = bx
	aa = u
	ab = v
	goto d
bX:
	bx = A
	goto bY
bZ:
	cv = c + p
	cw = eH
	eI = bx
b2:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	eJ = h3 - h4
	if eJ != 0 {
		cy = eJ
		goto b1
	}
	cx = 1
	eK = eI - cx
	if eK != 0 {
		cv = cv + cx
		cw = cw + cx
		eI = eK
		goto b2
	}
	goto b0
ah:
	eO = c + x
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bb = h6
	t = eO
	bz = base.B2i32(by&16 == 0)
	goto ai
aj:
	if bz != 0 {
		bF = ba
		aJ = bb
		fb = by
		bG = t
		bH = bz
		goto as
	}
	eP = -1
	if base.I32_extend8_s(bb) < 0 {
		goto b3
	}
	au = bb
b4:
	if uint32(au) < 12 {
		h = au
		i = eP
		j = b
		k = e
		goto a
	}
	if au&1 != 0 {
		h = au
		i = eP
		j = b
		k = e
		goto a
	}
	eY = au - 12
	eZ = int32(uint32(eY) >> 1)
	bc = au
	bA = eY
	bd = base.B2i32(uint32(p+eZ) <= uint32(ba))
	G = eZ
	goto ak
b3:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	eQ = cz & 255
	if 0 <= cz {
		goto b5
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	if 0 <= cA {
		goto b6
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	gq = base.I64_extend_i32_u(eR) & 255
	if 0 <= eR {
		ah = gq
		goto j
	}
	dg = 255
	eS = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	gr = base.I64_extend_i32_u(cz)&dg<<14 ^ base.I64_extend_i32_u(cA)&dg<<7 ^ gq<<21 ^ base.I64_extend_i32_u(eS)&dg ^ 270548992
	if 0 <= eS {
		ah = gr
		goto j
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(t)+4)))
	gs = base.I64_extend_i32_u(eT)&255 ^ gr<<7 ^ 16384
	if 0 <= eT {
		ah = gs
		goto j
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(t)+5)))
	gt = base.I64_extend_i32_u(eU)&255 ^ gs<<7 ^ 16384
	if 0 <= eU {
		ah = gt
		goto j
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(t)+6)))
	gu = base.I64_extend_i32_u(eV)&255 ^ gt<<7 ^ 16384
	if 0 <= eV {
		ah = gu
		goto j
	}
	eW = int32(*(*int8)(unsafe.Add(a, uint32(t)+7)))
	gv = base.I64_extend_i32_u(eW)&255 ^ gu<<7 ^ 16384
	if 0 <= eW {
		ah = gv
		goto j
	}
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	ah = jI | gv<<8 ^ 32768
j:
	if 4294967296 <= uint64(ah) {
		goto b7
	}
	eX = base.I32_wrap_i64(ah)
b8:
	cB = eX
s:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cB
	ia = *(*int32)(unsafe.Add(a, uint32(d)+60))
	au = ia
	goto b4
b5:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cB = h8&127<<7 | eQ
	goto s
b6:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cB = cA&255 | (eQ<<7&16256 | h9&127<<14)
	goto s
b7:
	eX = -1
	goto b8
al:
	if bd != 0 {
		bC = ba
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 93892
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16837379
	bB = d + 32
	goto am
an:
	m.StepsLeft = f - 1
	Fn1577(m, 11, 16911088, bB)
	a = m.M
	f = m.StepsLeft
	id = m.G1
	if id == 1 {
		aM = bB
		aN = x
		aO = bc
		aP = bA
		aQ = bd
		aR = G
		aS = b
		aT = p
		aU = aH
		aV = aI
		aW = e
		aX = B
		aY = at
		a0 = u
		a1 = v
		aZ = 3
		goto e
	}
	goto ao
ap:
	ig = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ig)
	X = 0
	Y = d
	goto c
ar:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ii&4 != 0 {
		goto b9
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G < bD {
		goto ca
	}
	bE = bD
cb:
	if bE != 0 {
		goto cc
	}
cd:
	cH = 0
ce:
	e9 = 0
	fa = base.B2i32(cH == e9)
	if fa == e9 {
		goto cf
	}
	Q = bC
	K = bc
	H = G - bD
	R = bD
	S = G
	T = fa
	U = bE
	V = at
	aa = u
	ab = v
	goto d
b9:
	if bA == 0 {
		e4 = bd
		e5 = aH
		goto t
	}
	cC = c + p
	e0 = G
cg:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ij == 0 {
		goto ch
	}
	aA = 1
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
t:
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = bC
	K = bc
	H = G - ik
	R = e4
	S = G
	T = e5
	U = aI
	V = at
	aa = u
	ab = v
	goto d
ch:
	e1 = 1
	cD = e0 - e1
	e2 = 0
	e3 = base.B2i32(cD == e2)
	if e3 == e2 {
		cC = cC + e1
		e0 = cD
		goto cg
	}
	e4 = cD
	e5 = e3
	goto t
ca:
	bE = G
	goto cb
cc:
	cE = c + p
	cF = il
	e6 = bE
ci:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	e7 = im - in
	if e7 != 0 {
		cH = e7
		goto ce
	}
	cG = 1
	e8 = e6 - cG
	if e8 != 0 {
		cE = cE + cG
		cF = cF + cG
		e6 = e8
		goto ci
	}
	goto cd
cf:
	h = 7
	i = cH
	j = b
	k = e
	goto a
at:
	cI = 1
	switch aJ {
	case 0, 10:
		L = bF
		D = aJ
		aK = cI
		av = bG
		aw = bH
		ax = aH
		ay = aI
		az = at
		aC = u
		aD = v
		goto k
	default:
		h = aJ
		i = cI
		j = b
		k = e
		goto a
	case 7:
		fm = bF
		fn = aJ
		fo = cI
		fp = bG
		fq = bH
		fr = aH
		fs = aI
		ft = at
		fQ = u
		fR = v
		goto aA
	}
av:
	fk = -1
	goto aw
ax:
	fl = fe
	goto ay
az:
	if H == 0 {
		L = Q
		D = K
		aK = H
		av = R
		aw = S
		ax = T
		ay = U
		az = V
		aC = aa
		aD = ab
		goto k
	}
	h = K
	i = H
	j = b
	k = e
	goto a
aB:
	W = c + p
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(W))))
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	dh = jK + (jJ<<48 | jL<<56 | jM<<40 | jN<<32 | jO<<24 | jP<<16 | jQ<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dh
	cJ = 1
	gw = 9218868437227405312
	cK = base.B2i32(dh&4503599627370495 == 0) | base.B2i32(dh&gw != gw)
	if cK != 0 {
		goto cj
	}
	fu = cJ
ck:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(fu)
	fv = 7
	if cK != 0 {
		h = fv
		i = cJ
		j = b
		k = e
		goto a
	}
	fw = fv
	fx = cJ
	fy = cK
	goto aC
cj:
	fu = 8
	goto ck
aD:
	be = e + 1
	it = int32(*(*uint16)(unsafe.Add(a, uint32(E)+20)))
	if be == it {
		cR = L
		cS = x
		cT = aK
		cU = av
		cV = b
		cW = p
		cX = be
		goto m
	}
	if 128 <= uint32(D) {
		goto cl
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))))
	bf = iu
cm:
	bI = p + bf
	if uint32(L) < uint32(bI) {
		cR = L
		cS = x
		cT = bf
		cU = av
		cV = b
		cW = bI
		cX = be
		goto m
	}
	fz = b + 40
	fA = x
	gx = base.I64_extend_i32_u(D)
cn:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bg = fA + 1
	gy = int64(uint64(gx) >> 7)
	if gy != 0 {
		fA = bg
		gx = gy
		goto cn
	}
	fB = base.B2i32(uint32(bg) < uint32(bj))
	if uint32(bg) < uint32(bj) {
		I = L
		x = bg
		cf = D
		dU = bf
		dV = fB
		a2 = aw
		b = fz
		p = bI
		y = ax
		N = ay
		e = be
		F = az
		u = aC
		v = aD
		goto C
	}
	cL = bg
	cM = bf
	cN = fB
	cO = fz
	cP = bI
	cQ = be
	goto aE
cl:
	bf = int32(uint32(D-12) >> 1)
	goto cm
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 93943
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16837379
	bJ = d + 16
	goto aG
aH:
	m.StepsLeft = f - 1
	Fn1577(m, 11, 16911088, bJ)
	a = m.M
	f = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		aM = bJ
		aN = cL
		aO = D
		aP = cM
		aQ = cN
		aR = aw
		aS = cO
		aT = cP
		aU = ax
		aV = ay
		aW = cQ
		aX = B
		aY = az
		a0 = aC
		a1 = aD
		aZ = 4
		goto e
	}
	goto aI
aJ:
	iz = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(iz)
	X = 0
	Y = d
	goto c
aK:
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+26)) = uint8(iB)
	iC = int32(*(*int8)(unsafe.Add(a, uint32(E)+22)))
	X = iC
	Y = d
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 93781
	*(*int32)(unsafe.Add(a, uint32(d))) = 16837379
	goto aN
aO:
	m.StepsLeft = f - 1
	Fn1577(m, 11, 16911088, d)
	a = m.M
	f = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		aM = fC
		aN = fD
		aO = cY
		aP = cZ
		aQ = fE
		aR = fF
		aS = c0
		aT = fG
		aU = fH
		aV = fI
		aW = c1
		aX = fJ
		aY = fK
		a0 = fS
		a1 = fT
		aZ = 5
		goto e
	}
	goto aP
aQ:
	iH = 11
	*(*uint8)(unsafe.Add(a, uint32(E)+23)) = uint8(iH)
	X = 0
	Y = d
	goto c
aR:
	fL = h
	goto aS
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+16))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+iL))))
	if c2 == 0 {
		X = aA
		Y = aL
		goto c
	}
	if c2&2 != 0 {
		goto co
	}
cp:
	fN = 0 - aA
	goto aU
co:
	if bM != 0 {
		goto cq
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	fM = iM & 1
cr:
	if fM == c2&1 {
		X = aA
		Y = aL
		goto c
	}
	goto cp
cq:
	fM = 1
	goto cr
aV:
	m.G0 = Y + 112
	m.StepsLeft = f
	return X
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, gp, gq, gr, gs, gt, i, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, j, bG, aa, bH, aS, bI, aT, dh, di, aU int32
	var dj, dk, dl, bJ, bK, gJ, gK, gL, gM, gN, gO, gP, n, gQ, gR, dm int32
	var dn, bL, k, P, gS, do, dp, gT, f, aV, bM, gU, gV, aW, gW, dq int32
	var gX, gY, G, gZ, g0, R, bN, g1, g2, bO, dr, g3, g4, ds, dt, at int32
	var S, du, T, dv, ab, bP, bQ, bR, bS, bT, bU, aj, ak, g5, ac, ad int32
	var g6, g7, al, bV, bW, bX, bY, dw, dx, e, d, au, g8, dy, bZ, g9 int32
	var dz, ha, hb, b0, hc, hd, he, dA, aX, dB, hf, dC, hg, hh, hi, hj int32
	var hk, dD, hl, dE, hm, dF, dG, hn, ho, hp, b1, b2, hq, b3, dH, b4 int32
	var hr, dI, dJ, b5, hs, b6, aY, dK, ht, hu, dL, hv, hw, b7, dM, hx int32
	var hy, hz, dN, dO, dP, aZ, b8, hA, hB, hC, b9, ca, hD, hE, dQ, dR int32
	var hF, hG, dS, cb, dT, hH, cc, cd, hI, hJ, ce, hK, hL, a0, a1, av int32
	var dU, dV, dW, hM, dX, cf, aw, cg, ch, dY, ci, cj, dZ, ck, d0, ax int32
	var d1, d2, d3, hN, cl, cm, ay, hO, cn, hP, hQ, ae, hR, co, d4, a2 int32
	var am, cp, cq, d5, cr, d6, a3, az, U, aA, hS, hT, d7, cs, hU, hV int32
	var d8, d9, aB, aC, V, ct, hW, ea, a4, eb, cu, ec, hX, ed, cv, a5 int32
	var ee, hY, hZ, a6, ef, eg, eh, ei, h0, a7, ej, cw, ek, el, em, en int32
	var eo, ep, eq, er, es, et, a8, eu, ev, ew, ex, W, a9, aD, an, o int32
	var p, h, q, r, h1, ey, h2, h3, ez, h4, cx, h5, cy, h6, h7, h8 int32
	var eA, c, h9, ia, aE, ib, eB, ic, id, ie, eC, eD, ig, ih, eE, ba int32
	var ii, aF, bb, bc, eF, cz, ij, eG, eH, eI, ik, eJ, eK, eL, I, X int32
	var H, J, il, bd, eM, eN, eO, cA, im, eP, eQ, be, in, eR, eS, eT int32
	var eU, io, ip, cB, cC, cD, eV, iq, ir, eW, eX, eY, eZ, bf, e0, is int32
	var it, cE, cF, cG, e1, iu, iv, e2, e3, cH, iw, ix, iy, bg, iz, iA int32
	var iB, iC, iD, iE, e4, e5, cI, iF, iG, iH, cJ, iI, iJ, bh, iK, iL int32
	var bi, iM, iN, iO, cK, iP, iQ, iR, iS, iT, e6, e7, e8, cL, iU, iV int32
	var bj, iW, iX, iY, af, cM, iZ, i0, aG, i1, e9, i2, i3, i4, cN, i5 int32
	var Q, i6, i7, i8, i9, ja, jb, jc, fa, bk, jd, je, fb, aH, bl, jf int32
	var bm, fc, aI, bn, jg, bo, jh, ji, jj, jk, jl, jm, fd, fe, cO, jn int32
	var jo, jp, cP, jq, jr, bp, js, jt, bq, ju, jv, jw, cQ, jx, jy, jz int32
	var jA, jB, ff, fg, fh, cR, jC, jD, br, jE, jF, jG, fi, fj, fk, jH int32
	var fl, cS, fm, jI, fn, fo, fp, fq, fr, K, jJ, jK, bs, jL, bt, jM int32
	var fs, bu, jN, cT, ao, ft, fu, fv, fw, cU, fx, fy, fz, cV, fA, fB int32
	var jO, aJ, fC, cW, ap, jP, fD, cX, jQ, bv, bw, bx, fE, fF, jR, fG int32
	var fH, fI, jS, cY, jT, aK, fJ, fK, Y, by, aL, fL, jU, N, jV, fM int32
	var fN, jW, fO, jX, aM, aN, aO, bz, aP, cZ, fP, fQ, c0, jY, fR, jZ int32
	var fS, fT, fU, fV, aQ, j0, j1, j2, c1, j3, fW, j4, j5, j6, j7, t int32
	var u, v, w, x, y, z, A, B, C, D, E, j8, j9, ka, kb, kc int32
	var kd, l, ke, kf, kg int32
	var kh, c2, bA, aR, fX, fY, c3, fZ, bB, f0, f1, c4, bC, f2, c5, f3 int64
	var c6, c7, f4, f5, f6, ag, aq, c8, f7, f8, f9, c9, da, bD, db, ga int64
	var gb, Z, ki, kj, kk, kl, gc, gd, ge, bE, gf, dc, gg, gh, ah, gi int64
	var gj, bF, dd, de, gk, df, ar, dg, ai, gl, gm, as, g, L, gn, O int64
	var km, F int64
	_, _, _, _, _, _ = hR, iQ, iS, jy, jA, jY
	s = 0
	gp = m.G1
	if gp == 2 {
		goto W
	}
	j = l0
	bG = l1
	aa = l2
	bH = s
	aS = s
	bI = s
	aT = s
	dh = s
	di = s
	aU = s
	dj = s
	dk = s
	dl = s
	bJ = s
	bK = s
	c2 = 0
X:
	gJ = m.G1
	if gJ == 2 {
		goto Y
	}
	n = s
Z:
	gQ = m.G1
	if gQ == 0 {
		goto aa
	}
	bL = di
	k = dk
	P = dl
ab:
	gS = m.G1
	if gS == 0 {
		goto ac
	}
	f = dh
	aV = bL
	bM = dj
ad:
	gU = m.G1
	if gU == 0 {
		goto ae
	}
	aW = bG
af:
	gW = m.G1
	dq = 0
	if base.B2i32(gW == dq)|base.B2i32(n == dq) != 0 {
		goto ag
	}
ah:
	gY = m.G1
	if gY == 0 {
		goto d
	}
	G = aW
ai:
	gZ = m.G1
	if gZ == 0 {
		goto aj
	}
	W = bH
	a9 = aS
	aD = bI
	an = aT
	o = aV
	p = aU
	h = bM
	q = bJ
	r = bK
	L = c2
ak:
	h1 = m.G1
	if aD != 0 {
		goto al
	}
	ey = 1
am:
	if ey != 0 {
		goto an
	}
	cy = a9
ao:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(n == 2) != 0 {
		goto ap
	}
	eA = cy
aq:
	c = eA
ar:
	h9 = m.G1
	if h9 == 0 {
		goto as
	}
	aE = aD
at:
	ib = m.G1
	if aE != 0 {
		goto au
	}
	eB = 1
av:
	if eB != 0 {
		goto aw
	}
	eD = aE
ax:
	ig = m.G1
	if ig == 0 {
		goto ay
	}
	I = G
	X = W
	H = eD
	J = an
az:
	il = m.G1
	if il == 0 {
		goto aA
	}
aB:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(n == 4) != 0 {
		goto aC
	}
aD:
	iy = m.G1
	if iy != 0 {
		goto aE
	}
	bg = base.B2i32(f == 0)
aF:
	iz = m.G1
	if iz == 0 {
		goto aG
	}
	cI = bg
aH:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(n == 5) != 0 {
		goto aI
	}
aJ:
	iH = m.G1
	if iH == 0 {
		goto d
	}
	cJ = cI
w:
	iI = m.G1
	if iI == 0 {
		goto aK
	}
	bh = cJ
aL:
	iK = m.G1
	if iK == 0 {
		goto aM
	}
	bi = bh
aN:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(n == 6) != 0 {
		goto aO
	}
	cK = X
aP:
	iP = m.G1
	if iP == 0 {
		goto aQ
	}
	e7 = bi
aR:
	e8 = e7
	cL = cK
aS:
	iU = m.G1
	if iU == 0 {
		goto aT
	}
	bj = e8
aU:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(n == 7) != 0 {
		goto aV
	}
aW:
	iY = m.G1
	if iY == 0 {
		goto d
	}
	af = bj
	cM = cL
x:
	iZ = m.G1
	if iZ == 0 {
		goto aX
	}
	aG = cM
	O = L
aY:
	i1 = m.G1
	if aG != 0 {
		goto aZ
	}
	e9 = 1
a0:
	if e9 != 0 {
		goto a1
	}
	Q = aG
a2:
	i6 = m.G1
	if i6 == 0 {
		goto a3
	}
a4:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(n == 9) != 0 {
		goto a5
	}
	fa = Q
a6:
	bk = fa
a7:
	jd = m.G1
	if jd == 0 {
		goto a8
	}
	fb = H
a9:
	aH = bk
	bl = fb
y:
	jf = m.G1
	if jf == 0 {
		goto ba
	}
	aI = aH
	bn = bl
bb:
	jg = m.G1
	if jg != 0 {
		goto bc
	}
	bo = base.B2i32(f == 0)
bd:
	jh = m.G1
	if jh == 0 {
		goto be
	}
	cO = bo
bf:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(n == 10) != 0 {
		goto bg
	}
bh:
	jp = m.G1
	if jp == 0 {
		goto d
	}
	cP = cO
z:
	jq = m.G1
	if jq == 0 {
		goto bi
	}
	bp = cP
bj:
	js = m.G1
	if js == 0 {
		goto bk
	}
	bq = bp
bl:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(n == 11) != 0 {
		goto bm
	}
	cQ = aI
bn:
	jx = m.G1
	if jx == 0 {
		goto bo
	}
	fg = bq
bp:
	fh = fg
	cR = cQ
bq:
	jC = m.G1
	if jC == 0 {
		goto br
	}
	br = fh
bs:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(n == 12) != 0 {
		goto bt
	}
bu:
	jG = m.G1
	if jG == 0 {
		goto d
	}
	fi = br
	fj = cR
	fk = p
bv:
	jH = m.G1
	if jH == 0 {
		goto bw
	}
	fp = J
bx:
	fq = fi
	fr = fp
	K = fk
by:
	jJ = m.G1
	if jJ == 0 {
		goto bz
	}
d:
	j7 = m.G1
	if j7 == 0 {
		goto bA
	}
bB:
	m.StepsLeft = b
	return
W:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 68
	gt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	gv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gB = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+44))
	kh = *(*int64)(unsafe.Add(a, uint32(i)+48))
	gF = *(*int32)(unsafe.Add(a, uint32(i)+56))
	gG = *(*int32)(unsafe.Add(a, uint32(i)+60))
	gH = *(*int32)(unsafe.Add(a, uint32(i)+64))
	gI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = gu
	bG = gI
	aa = gv
	bH = gw
	aS = gx
	bI = gy
	aT = gz
	dh = gA
	di = gB
	aU = gC
	dj = gD
	dk = gE
	dl = gF
	bJ = gG
	bK = gH
	c2 = kh
	goto X
c:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = E
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = D
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 68
	m.StepsLeft = b
	return
Y:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	n = gP
	goto Z
aa:
	gR = m.G0
	dm = gR - 32
	m.G0 = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+268))
	bL = base.B2i32(dn == 0)
	k = dn
	P = dm
	goto ab
ac:
	if bL != 0 {
		goto d
	}
	do = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	gT = *(*int32)(unsafe.Add(a, uint32(dp)+136))
	f = dp
	aV = base.B2i32(do < gT)
	bM = do
	goto ad
ae:
	if aV != 0 {
		G = bG
		goto ai
	}
	gV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = gV
	aW = P + 16
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1644(m, j, 16813164, aW)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		t = j
		u = aW
		v = bH
		w = aS
		x = bI
		y = aT
		z = aV
		A = aU
		B = bM
		C = bJ
		D = bK
		F = c2
		E = 0
		goto c
	}
	goto ah
aj:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+242)))
	if 1 < uint32(g0) {
		at = aT
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(R) < 2 {
		at = R
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(g1)+uint32(_consts[25]))))
	if 0 <= g2 {
		at = R
		goto j
	}
	if 2 <= uint32(R-1) {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = R - 2
	at = R
j:
	S = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(S) < 16 {
		goto bE
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	T = du + S
	dv = T - 6
	if dv == 0 {
		az = T
		U = S
		goto k
	}
	ab = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if bP == ab {
		goto bF
	}
	if bP&223 != 65 {
		goto bG
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(T-5))))
	if bQ == 0 {
		goto bH
	}
	if bQ&223 != 76 {
		goto bI
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T-4))))
	if bR == 0 {
		goto bJ
	}
	if bR&223 != 87 {
		goto bK
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T-3))))
	if bS == 0 {
		goto bL
	}
	if bS&223 != 65 {
		goto bM
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(T-2))))
	if bT == 0 {
		goto bN
	}
	if bT&223 != 89 {
		goto bO
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	if bU == 0 {
		goto bP
	}
	if bU&223 == 83 {
		goto bQ
	}
	aj = bU + 17921408
	ak = 16799560
g:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ac = ak
	ad = g5
e:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+uint32(_consts[16]))))
	if g7 != ad {
		az = T
		U = S
		goto k
	}
bQ:
	al = 0
	bV = al
	bW = al
	bX = al
	bY = al
	dw = al
	dx = al
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = bX + du
	d = P + 28
	bA = 0
	aR = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[26]))))
	switch g8 {
	case 0:
		goto bS
	case 1:
		goto bT
	case 2, 27:
		ah = aR
		goto f
	case 3:
		goto A
	case 4, 5:
		goto bU
	case 6:
		goto bV
	case 7:
		goto bW
	case 8:
		goto bX
	case 9:
		goto bY
	case 10:
		goto bZ
	case 11:
		goto b0
	case 12:
		goto b1
	case 13:
		goto b2
	case 14:
		goto b3
	case 15:
		goto b4
	case 16:
		goto b5
	case 17:
		goto b6
	case 18:
		goto b7
	case 19:
		goto b8
	case 20:
		goto b9
	case 21:
		goto ca
	case 22:
		goto cb
	case 23:
		goto cc
	case 24:
		goto cd
	case 25:
		goto ce
	case 26:
		goto cf
	default:
	case 29:
		goto cg
	case 30:
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
b:
	as = 1
h:
	g = as
a:
	ae = *(*int32)(unsafe.Add(a, uint32(P)+28))
	hR = base.B2i32(ae&-2 == 184)
	if ae&-2 == 184 {
		goto ci
	}
	co = bV
cj:
	if ae&-2 == 184 {
		goto ck
	}
	d4 = bW
cl:
	if ae&-2 == 184 {
		goto cm
	}
	a2 = bY
cn:
	if ae&-2 == 184 {
		goto co
	}
	am = ae
cp:
	cp = base.I32_wrap_i64(g) + bX
	if ae&-2 == 184 {
		goto cq
	}
	cq = cp
cr:
	if uint32(cp) < uint32(S) {
		bV = d4
		bW = cq
		bX = cp
		bY = am
		dw = a2
		dx = co
		goto bR
	}
	if am != 97 {
		az = am
		U = S
		goto k
	}
	if a2 != 96 {
		az = am
		U = S
		goto k
	}
	d5 = cq
	cr = am
	d6 = a2
	a3 = co
cs:
	if uint32(a3) < 3 {
		goto ct
	}
	az = cr
	U = a3
k:
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	hT = int32(*(*int8)(unsafe.Add(a, uint32(hS)+uint32(_consts[25]))))
	if 0 <= hT {
		goto cu
	}
	d7 = 2
	cs = d7
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cs+aA-1))))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU)+uint32(_consts[25]))))
	if 0 <= hV {
		goto cw
	}
	aB = aA
	aC = U
B:
	V = 0
	ct = az
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[27]))))
	if aC != hW {
		a7 = ct
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[28])))
	if ea == 0 {
		a7 = ct
		goto p
	}
	a4 = ea
	eb = aC + 1
	cu = aB
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if ec == 0 {
		goto cz
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[16]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[16]))))
	if ed != cv {
		a6 = cv
		ef = ed
		goto C
	}
	a5 = 1
	ee = eb - a5
	if uint32(a5) < uint32(ee) {
		a4 = a4 + a5
		eb = ee
		cu = cu + a5
		goto cy
	}
	eg = cv
cA:
	eh = 1
	if V&3 == eh {
		goto cB
	}
	ei = eh
cC:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[29]))))
	eq = V
	er = eg
	es = ei
	et = aB
	a8 = 0
	eu = h0
	ev = V<<4 + 16
cD:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(G)+4))
	W = ex
	a9 = eq
	aD = base.B2i32(f == ew)
	an = er
	o = es
	p = et
	h = a8
	q = ev
	r = eu
	L = base.I64_extend_i32_u(base.B2i32(a8 != ew)) + (base.I64_extend_i32_u(ex) + base.I64_extend_i32_u(a8)) + 1
	goto ak
bC:
	bO = bN + 1
	dr = R - 2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(g3)+uint32(_consts[25]))))
	if g4 < 0 {
		at = R
		goto j
	}
	ds = 1
	dt = dr - ds
	if dt != 0 {
		bO = bO + ds
		dr = dt
		goto cE
	}
	goto bD
D:
	eq = ek
	er = el
	es = em
	et = en
	a8 = eo
	eu = ep
	ev = 0
	goto cD
ct:
	ek = d5
	el = cr
	em = 1
	en = d6
	eo = a3
	ep = 65
	goto D
bE:
	d5 = aS
	cr = at
	d6 = aU
	a3 = S
	goto cs
bF:
	ac = 16799555
	ad = ab
	goto e
bG:
	aj = bP + 17921408
	ak = 16799555
	goto g
bH:
	ac = 16799556
	ad = ab
	goto e
bI:
	aj = bQ + 17921408
	ak = 16799556
	goto g
bJ:
	ac = 16799557
	ad = ab
	goto e
bK:
	aj = bR + 17921408
	ak = 16799557
	goto g
bL:
	ac = 16799558
	ad = ab
	goto e
bM:
	aj = bS + 17921408
	ak = 16799558
	goto g
bN:
	ac = 16799559
	ad = ab
	goto e
bO:
	aj = bT + 17921408
	ak = 16799559
	goto g
bP:
	ac = 16799560
	ad = ab
	goto e
i:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ay&255)+uint32(_consts[25]))))
	if hO&70 == 0 {
		as = ai
		goto h
	}
	cn = base.I32_wrap_i64(ai) + e + 1
	gl = ai
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	gm = gl + 1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+uint32(_consts[25]))))
	if hQ&70 != 0 {
		cn = cn + 1
		gl = gm
		goto cF
	}
	as = gm
	goto h
q:
	a0 = 0
	a1 = dG
	av = dF
	bF = bA
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a1-58)&255) <= 245 {
		goto cH
	}
	dW = av
cI:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(a0+(e+1)))))
	a0 = a0 + 1
	a1 = hM
	av = dW
	bF = bF + 1
	goto cG
f:
	ce = e + base.I32_wrap_i64(ah)
	gi = ah - 1
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = gi + 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[25]))))
	if hL&70 != 0 {
		ce = ce + 1
		gi = gj
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = gj
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = 0
	goto a
ch:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hI != 187 {
		ah = aR
		goto f
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hJ != 191 {
		ah = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	g = 3
	goto a
bS:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hG != 39 {
		ah = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	dS = e + 1
	ge = 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = ge + 1
	cb = dS + 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[25]))))
	if hH&8 != 0 {
		dS = cb
		ge = bE
		goto cK
	}
	if dT == 39 {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	cc = cb
	dc = bE
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd == 0 {
		goto F
	}
	if cd == 39 {
		goto F
	}
	cc = cc + 1
	dc = dc + 1
	goto cN
bT:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[26]))))
	if 2 < uint32(hw) {
		ah = aR
		goto f
	}
	b7 = e + 2
	gb = 1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = gb + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[26]))))
	if uint32(hx) < 3 {
		b7 = b7 + 1
		gb = Z
		goto cO
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[25]))))
	if hy&70 != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(Z)-1))))
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[16]))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	kj = int64(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[16]))))
	kk = base.I64_rem_s(Z^(ki*3^kj<<2), int64(127))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(kk))+uint32(_consts[30]))))
	if dO != 0 {
		goto cQ
	}
G:
	g = Z
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dI == 0 {
		goto cR
	}
	dJ = dI
	ag = 1
	aq = bA
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = dJ & 255
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[25]))))
	if hs&70 != 0 {
		goto cT
	}
	if b5 != 40 {
		goto H
	}
	if aq <= 0 {
		goto H
	}
	b6 = e + base.I32_wrap_i64(ag) + 1
	c8 = ag + 1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if aY == 0 {
		goto cV
	}
	f7 = c8 + 1
	if aY != 41 {
		goto cW
	}
cX:
	if aY == 41 {
		as = f7
		goto h
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = c8
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	b4 = e + 1
	f5 = bA
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = f5 + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if 246 <= uint32((hr-58)&255) {
		b4 = b4 + 1
		f5 = f6
		goto cY
	}
	as = f6
	goto h
cZ:
	b3 = e + 1
	c7 = 1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dH == 0 {
		goto c1
	}
	f4 = c7 + 1
	if dH != 93 {
		b3 = b3 + 1
		c7 = f4
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = f4
	goto a
A:
	dF = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dG != 48 {
		goto q
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hn|32 != 120 {
		goto q
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[25]))))
	if hp&8 == 0 {
		goto q
	}
	b1 = e + 3
	c6 = 3
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[25]))))
	if hq&8 == 0 {
		goto c3
	}
c4:
	b1 = b1 + 1
	c6 = c6 + 1
	goto c2
cf:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((hm-58)&255) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto b
c5:
	if au == 39 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = bC
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = f3
	goto a
c7:
	dD = dy
	c4 = 1
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == dD&255 {
		goto c9
	}
	f2 = c4
da:
	c5 = f2 + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(c5)))))
	if dE != 0 {
		dD = dE
		c4 = c5
		goto c8
	}
	f3 = c5
	goto I
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto b
bZ:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hk != 124 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	g = 2
	goto a
b4:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hj != 61 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	g = 2
	goto a
b2:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch hi - 61 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto b
b1:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch hh - 60 {
	case 0:
		goto df
	case 1:
		goto dg
	case 2:
		goto dh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto b
b3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hg == 61 {
		goto di
	}
	f1 = 1
dj:
	g = f1
	goto a
cb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto b
b5:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if he != 42 {
		goto E
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dA == 0 {
		goto E
	}
	aX = e + 3
	dB = dA
	bB = 3
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB&255 == 42 {
		goto dl
	}
dm:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dC == 0 {
		f0 = bB
		goto J
	}
	aX = aX + 1
	dB = dC
	bB = bB + 1
	goto dk
ca:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
b7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto b
b6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto b
b0:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch hb - 45 {
	case 0:
		goto dn
	default:
	case 17:
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto b
bW:
	bZ = e + 1
	fX = bA
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = fX + 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	dz = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[25]))))
	if ha&dz != 0 {
		bZ = bZ + dz
		fX = fY
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	g = fY
	goto a
bX:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dy != 0 {
		goto c7
	}
	f3 = 1
	goto I
bY:
	if au != 93 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = 1
	goto a
do:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hd == 62 {
		goto dq
	}
	fZ = 2
dr:
	g = fZ
	goto a
dn:
	b0 = e + 2
	c3 = 2
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	switch hc {
	case 0, 10:
		goto dt
	default:
	}
	b0 = b0 + 1
	c3 = c3 + 1
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	g = c3
	goto a
dq:
	fZ = 3
	goto dr
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	g = f0
	goto a
du:
	f0 = bB + 1
	goto J
dl:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if hf == 47 {
		goto du
	}
	goto dm
di:
	f1 = 2
	goto dj
df:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	g = 2
	goto a
dh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	g = 2
	goto a
dg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	g = 2
	goto a
de:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	g = 2
	goto a
dd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	g = 2
	goto a
dc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto b
c9:
	bC = c4 + 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bC)))))
	if hl != au {
		goto c5
	}
	f2 = bC
	goto da
c6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	g = bC
	goto a
c3:
	if b2 != 95 {
		ay = b2
		ai = c6
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto c4
c1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = c7
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = ga
	goto a
cR:
	ga = 1
	goto K
dv:
	if db != 0 {
		as = bD
		goto h
	}
	ga = bD
	goto K
r:
	goto dv
L:
	da = f9 + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(da)))))
	if dL != 0 {
		dJ = dL
		ag = da
		aq = c9
		goto cS
	}
	bD = da
	db = c9
	goto r
cT:
	f9 = ag
	c9 = aq + 1
	goto L
H:
	if b5 != 58 {
		bD = ag
		db = aq
		goto r
	}
	f8 = ag + 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(f8)))))
	if hu != 58 {
		bD = ag
		db = aq
		goto r
	}
	f9 = f8
	c9 = aq
	goto L
cW:
	dK = 1
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[25]))))
	if ht&dK == 0 {
		b6 = b6 + dK
		c8 = f7
		goto cU
	}
	goto cX
cP:
	ah = Z + 1
	goto f
M:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	goto G
cQ:
	dP = dO
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = dP & 255
	kl = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32]))))
	if Z != kl {
		goto l
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[33]))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[34]))))
	if dN&223 != hA {
		goto l
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[35]))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hB != hC&223 {
		goto l
	}
	if Z < 3 {
		goto M
	}
	b9 = e + 2
	ca = b8 + 17922050
	gc = Z - 2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if hD != hE&223 {
		goto l
	}
	dQ = 1
	gd = gc - 1
	if gd != 0 {
		b9 = b9 + dQ
		ca = ca + dQ
		gc = gd
		goto dx
	}
	goto M
l:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36]))))
	if dR != 0 {
		dP = dR
		goto dw
	}
	goto G
N:
	g = gh + gg
	goto a
cL:
	gf = 1
	if bE&gf == 0 {
		gg = bE
		gh = gf
		goto N
	}
	goto cM
dy:
	gg = dc
	gh = base.I64_extend_i32_u(base.B2i32(cd != 0))
	goto N
F:
	goto dy
O:
	if (ax|32)&255 != 101 {
		ay = ax
		ai = ar
		goto i
	}
	d2 = e + d0
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+1))))
	if uint32((d3-58)&255) <= 245 {
		goto dz
	}
dA:
	if d1 == 156 {
		goto dB
	}
dC:
	cl = base.I32_wrap_i64(ar) + e + 2
	dg = ar + 2
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if uint32((cm-58)&255) <= 245 {
		goto dE
	}
dF:
	cl = cl + 1
	dg = dg + 1
	goto dD
P:
	aw = dX
	ch = 154
	ci = av
	de = bF
	cf = aw
	cg = ch
	dY = ci
	dd = de
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		goto dG
	}
	cj = base.I32_wrap_i64(dd)
	gk = dd
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = cj + 1
	df = gk + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+(e+1)))))
	if 245 < uint32((ck-58)&255) {
		cj = dZ
		gk = df
		goto dH
	}
	if ck&255 != 95 {
		d0 = dZ
		ax = ck
		d1 = dY
		ar = df
		goto O
	}
	aw = 0
	ch = 183
	de = df
	cf = aw
	cg = ch
	dd = de
	goto Q
dI:
	dX = 1
	goto P
cH:
	dU = a1 & 255
	if dU == 95 {
		dV = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = dV
		dW = dV
		goto cI
	}
	if dU != 46 {
		d0 = a0
		ax = a1
		d1 = av
		ar = bF
		goto O
	}
	if av != 156 {
		goto dI
	}
	dX = 0
	goto P
dG:
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	aw = 1
	ci = cg
	cf = aw
	dY = ci
	goto Q
dz:
	switch d3 - 43 {
	case 0, 2:
	default:
		ay = ax
		ai = ar
		goto i
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(d2+2))))
	if uint32((hN-58)&255) < 246 {
		ay = ax
		ai = ar
		goto i
	}
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto dC
dE:
	if cm&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto dF
	}
	ay = cm
	ai = dg
	goto i
ci:
	co = dx
	goto cj
ck:
	d4 = bV
	goto cl
cm:
	a2 = dw
	goto cn
co:
	am = bY
	goto cp
cq:
	cq = bW
	goto cr
cu:
	aB = aA
	aC = U
	goto B
dJ:
	d9 = aA + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	aB = d9
	aC = U - d7
	goto B
cw:
	d8 = cs + 1
	if d8 != U {
		cs = d8
		goto cv
	}
	goto dJ
dK:
	ek = cw
	el = a7
	em = ej
	en = aB
	eo = aC
	ep = 65
	goto D
p:
	ej = 1
	cw = V + ej
	if cw != 6 {
		V = cw
		ct = a7
		goto cx
	}
	goto dK
C:
	if a6 != ef&255 {
		a7 = a6
		goto p
	}
	eg = a6
	goto cA
cz:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+uint32(_consts[16]))))
	a6 = 0
	ef = hZ
	goto C
cB:
	ei = 5
	goto cC
al:
	ey = h1
	goto am
an:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(n == 1) != 0 {
		goto dL
	}
	cx = a9
dM:
	h5 = m.G1
	if h5 == 0 {
		c = cx
		goto ar
	}
	cy = cx
	goto ao
dL:
	m.StepsLeft = b - 1
	h3 = Fn1603(m, f, L)
	a = m.M
	b = m.StepsLeft
	ez = 1
	h4 = m.G1
	if h4 == ez {
		t = j
		u = G
		v = W
		w = a9
		x = aD
		y = an
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = ez
		goto c
	}
	cx = h3
	goto dM
ap:
	m.StepsLeft = b - 1
	h7 = Fn1588(m, L)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		t = j
		u = G
		v = W
		w = cy
		x = aD
		y = an
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 2
		goto c
	}
	eA = h7
	goto aq
as:
	if c == 0 {
		goto d
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(j)+242)))
	aE = base.B2i32(uint32(ia) < 2)
	goto at
au:
	eB = ib
	goto av
aw:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(n == 3) != 0 {
		goto dN
	}
	eC = aE
dO:
	eD = eC
	goto ax
dN:
	m.StepsLeft = b - 1
	id = Fn2169(m, j, c, G)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		t = j
		u = G
		v = W
		w = c
		x = aE
		y = an
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 3
		goto c
	}
	eC = id
	goto dO
ay:
	if W != 0 {
		goto dP
	}
dQ:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(W+c))) = uint8(eE)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ii = int32(*(*int8)(unsafe.Add(a, uint32(ba)+uint32(_consts[25]))))
	if ii < eE {
		goto dR
	}
	eJ = ba
	eK = an
dS:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	I = base.B2i32(eL == 0)
	X = eJ
	H = eL
	J = eK
	goto az
dP:
	ih = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, c, ih, W)
	goto dQ
dR:
	if ba == 91 {
		goto dT
	}
	aF = ba
dU:
	bb = 1
	bc = c
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bb+c))))
	if eF == aF {
		goto dW
	}
	eG = bb
	eH = eF
dX:
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(eH)
	eI = 1
	bb = eG + eI
	bc = bc + eI
	goto dV
dT:
	aF = 93
	goto dU
dY:
	ik = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(ik)
	eJ = cz
	eK = aF
	goto dS
dW:
	cz = bb + 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c+cz))))
	if aF != ij {
		goto dY
	}
	eG = cz
	eH = aF
	goto dX
aA:
	if I != 0 {
		af = j
		cM = X
		goto x
	}
	bd = 0
	if c == bd {
		be = bd
		goto R
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eM == 0 {
		be = bd
		goto R
	}
	eN = eM
	eO = bd
	cA = c + 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(eN&255)+uint32(_consts[16]))))
	eP = im + eO
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if eQ != 0 {
		eN = eQ
		eO = eP
		cA = cA + 1
		goto dZ
	}
	be = eP
R:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	eR = be & 255
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k+be&15)+64)))
	eU = eS + eT*12
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+7)))
	if eR != io {
		goto S
	}
	ip = *(*int32)(unsafe.Add(a, uint32(eU)))
	cB = ip
	cC = c
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if cD == eV {
		goto d1
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[16]))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[16]))))
	if iq != ir {
		goto S
	}
d2:
	eW = 1
	cB = cB + eW
	cC = cC + eW
	goto d0
d3:
	if cH < 0 {
		af = j
		cM = X
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	goto aB
s:
	goto d3
S:
	eX = 1
	eY = base.I32_extend16_s(in)
	if eY <= eX {
		goto d4
	}
	eZ = eY
d5:
	bf = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = eS + bf*12
	is = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+7)))
	if is != eR {
		goto T
	}
	it = *(*int32)(unsafe.Add(a, uint32(e0)))
	cE = it
	cF = c
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == e1 {
		goto d8
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[16]))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[16]))))
	if iu != iv {
		goto T
	}
d9:
	e2 = 1
	cE = cE + e2
	cF = cF + e2
	goto d7
d1:
	if cD != 0 {
		goto d2
	}
	cH = eT
	goto s
d4:
	eZ = eX
	goto d5
ea:
	cH = -1
	goto s
T:
	e3 = bf + 1
	if e3 != eZ {
		bf = e3
		goto d6
	}
	goto ea
d8:
	if cG != 0 {
		goto d9
	}
	cH = bf
	goto s
aC:
	m.StepsLeft = b - 1
	Fn1644(m, j, 16816916, P)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		t = j
		u = I
		v = X
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 4
		goto c
	}
	goto aD
aE:
	bg = j
	goto aF
aG:
	if bg != 0 {
		cJ = bg
		goto w
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(iA) <= uint32(c) {
		goto eb
	}
	iB = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(iB) <= uint32(c) {
		goto ec
	}
	iD = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(iD)) {
		iE = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = iE
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		goto d
	}
eb:
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+552))
	e5 = base.B2i32(e4 == 0)
	if e4 == 0 {
		cJ = e5
		goto w
	}
	cI = e5
	goto aH
ec:
	iC = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	goto d
aI:
	m.StepsLeft = b - 1
	Fn1582(m, f, c)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		t = cI
		u = I
		v = X
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 5
		goto c
	}
	goto aJ
aK:
	iJ = *(*int32)(unsafe.Add(a, _consts[18]))
	bh = base.B2i32(iJ == 0)
	goto aL
aM:
	if bh != 0 {
		e8 = bh
		cL = X
		goto aS
	}
	iL = *(*int32)(unsafe.Add(a, _consts[19]))
	bi = iL
	goto aN
aO:
	m.StepsLeft = b - 1
	iN = m.T0[bi].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		t = bi
		u = I
		v = X
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 6
		goto c
	}
	cK = iN
	goto aP
aQ:
	iQ = 18703064
	iR = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = iR - cK
	iS = 18703100
	iT = *(*int32)(unsafe.Add(a, _consts[21]))
	e6 = iT - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = e6
	e7 = e6
	goto aR
aT:
	iV = *(*int32)(unsafe.Add(a, _consts[22]))
	bj = iV
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		t = bj
		u = I
		v = cL
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 7
		goto c
	}
	goto aW
aX:
	gn = 12
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = i0
	O = base.I64_extend16_s(base.I64_extend_i32_u(H))*gn + gn
	goto aY
aZ:
	e9 = i1
	goto a0
a1:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(n == 8) != 0 {
		goto ed
	}
	cN = aG
ee:
	i5 = m.G1
	if i5 == 0 {
		bk = cN
		goto a7
	}
	Q = cN
	goto a2
ed:
	m.StepsLeft = b - 1
	i3 = Fn1603(m, f, O)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		t = af
		u = I
		v = aG
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 8
		goto c
	}
	cN = i3
	goto ee
a3:
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(i7) <= uint32(Q) {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(i8) <= uint32(Q) {
		goto ef
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(Q) < uint32(i9) {
		goto t
	}
	km = int64(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint64(O) <= uint64(km) {
		aH = Q
		bl = H
		goto y
	}
t:
	goto a4
ef:
	if 129 <= uint64(O) {
		goto t
	}
	aH = Q
	bl = H
	goto y
a5:
	m.StepsLeft = b - 1
	jb = Fn1604(m, f, Q, O)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		t = af
		u = I
		v = Q
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 9
		goto c
	}
	fa = jb
	goto a6
a8:
	if bk == 0 {
		aI = bk
		bn = H
		goto bb
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	fb = je
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aH
	bm = aH + base.I32_extend16_s(bl)*12
	*(*int32)(unsafe.Add(a, uint32(bm))) = c
	*(*int64)(unsafe.Add(a, uint32(bm)+4)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fc != 0 {
		fi = af
		fj = fc
		fk = bm
		goto bv
	}
	fq = af
	fr = 0
	K = bm
	goto by
bc:
	bo = af
	goto bd
be:
	if bo != 0 {
		cP = bo
		goto z
	}
	ji = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(ji) <= uint32(c) {
		goto eg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(jj) <= uint32(c) {
		goto eh
	}
	jl = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(jl)) {
		jm = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = jm
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		goto d
	}
eg:
	fd = *(*int32)(unsafe.Add(a, uint32(f)+552))
	fe = base.B2i32(fd == 0)
	if fd == 0 {
		cP = fe
		goto z
	}
	cO = fe
	goto bf
eh:
	jk = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = jk
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	goto d
bg:
	m.StepsLeft = b - 1
	Fn1582(m, f, c)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		t = cO
		u = I
		v = aI
		w = c
		x = bn
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 10
		goto c
	}
	goto bh
bi:
	jr = *(*int32)(unsafe.Add(a, _consts[18]))
	bp = base.B2i32(jr == 0)
	goto bj
bk:
	if bp != 0 {
		fh = bp
		cR = aI
		goto bq
	}
	jt = *(*int32)(unsafe.Add(a, _consts[19]))
	bq = jt
	goto bl
bm:
	m.StepsLeft = b - 1
	jv = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		t = bq
		u = I
		v = aI
		w = c
		x = bn
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 11
		goto c
	}
	cQ = jv
	goto bn
bo:
	jy = 18703064
	jz = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = jz - cQ
	jA = 18703100
	jB = *(*int32)(unsafe.Add(a, _consts[21]))
	ff = jB - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = ff
	fg = ff
	goto bp
br:
	jD = *(*int32)(unsafe.Add(a, _consts[22]))
	br = jD
	goto bs
bt:
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		t = br
		u = I
		v = cR
		w = c
		x = bn
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 12
		goto c
	}
	goto bu
bw:
	fl = fj
	cS = c + 1
	fm = 0
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(fl&255)+uint32(_consts[16]))))
	fn = fm + jI
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fo != 0 {
		fl = fo
		cS = cS + 1
		fm = fn
		goto ei
	}
	fp = fn
	goto bx
bz:
	*(*uint8)(unsafe.Add(a, uint32(K)+7)) = uint8(fr)
	if h == 0 {
		goto ej
	}
	if c&3 == 0 {
		ao = c
		goto m
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if jK == 0 {
		goto ek
	}
	bs = c + 1
	if bs&3 == 0 {
		ao = bs
		goto m
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if jL == 0 {
		aJ = bs
		goto n
	}
	bt = c + 2
	if bt&3 == 0 {
		ao = bt
		goto m
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if jM == 0 {
		aJ = bt
		goto n
	}
	fs = 3
	bu = c + fs
	if bu&fs == 0 {
		ao = bu
		goto m
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if jN == 0 {
		aJ = bu
		goto n
	}
	cT = c + 4
	if cT&3 != 0 {
		aJ = cT
		goto n
	}
	ao = cT
m:
	ft = ao - 5
	fu = ao - 4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 4
	fw = ft + fv
	cU = fu + fv
	fx = *(*int32)(unsafe.Add(a, uint32(cU)))
	fy = -2139062144
	if (16843008-fx|fx)&fy == fy {
		ft = fw
		fu = cU
		goto el
	}
	fz = fw
	cV = cU
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = 1
	fB = fz + fA
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if jO != 0 {
		fz = fB
		cV = cV + fA
		goto em
	}
	aJ = fB
n:
	fC = aJ - c
en:
	cW = c + fC&1073741823
	ap = cW + 1
	if h != 0 {
		goto eo
	}
ep:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+h))) = uint8(fD)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+1)))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(cX)+uint32(_consts[25]))))
	if jQ < fD {
		goto eq
	}
er:
	cY = 0
	jT = m.G0
	aK = jT - 16
	m.G0 = aK
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if fJ == cY {
		goto es
	}
	fK = 0
	Y = cW + 2
	by = 67
	aL = cY
	fL = fJ
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[16]))))
	N = jU | fK<<8
	if N <= 1668050785 {
		goto eu
	}
	if base.B2i32(N != 1668050786)&base.B2i32(N != 1952807028) != 0 {
		goto u
	}
	fO = 66
ev:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = fO
	aN = aL
	aO = jX
v:
	if aO != 0 {
		fK = N
		Y = Y + 1
		by = aM
		aL = aN
		fL = aO
		goto et
	}
	bz = aM
	aP = aN
U:
	if K != 0 {
		goto ew
	}
ex:
	m.G0 = aK + 16
	j0 = base.I32_extend8_s(bz)
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(j0)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+10)))
	j2 = j1 | 4
	*(*uint16)(unsafe.Add(a, uint32(K)+10)) = uint16(j2)
ey:
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if c1 <= 255 {
		goto ez
	}
eA:
	fW = 1
	j4 = c1 + fW
	*(*uint16)(unsafe.Add(a, uint32(k)+34)) = uint16(j4)
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+36)))
	j6 = j5 + fW
	*(*uint16)(unsafe.Add(a, uint32(k)+36)) = uint16(j6)
	*(*int32)(unsafe.Add(a, uint32(fq)+192)) = 0
	goto d
ej:
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(r)
	goto ey
ek:
	fC = 0
	goto en
eo:
	jP = *(*int32)(unsafe.Add(a, uint32(aa)))
	base.MemoryCopy(m, ap, jP, h)
	goto ep
eq:
	if cX == 91 {
		goto eB
	}
	bv = cX
eC:
	bw = 1
	bx = ap
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ap))))
	if fE == bv {
		goto eE
	}
	fG = bw
	fH = fE
eF:
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fH)
	fI = 1
	bw = fG + fI
	bx = bx + fI
	goto eD
eB:
	bv = 93
	goto eC
eG:
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(jS)
	goto er
eE:
	fF = bw + 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(ap+fF))))
	if bv != jR {
		goto eG
	}
	fG = fF
	fH = bv
	goto eF
es:
	bz = 67
	aP = cY
	goto U
u:
	if base.B2i32(N != 1919246700)&base.B2i32(N != 1718382433)&base.B2i32(N != 1685026146) != 0 {
		goto V
	}
	if by != 67 {
		goto V
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = 69
	aN = aL
	aO = jW
	goto v
eH:
	switch by - 67 {
	case 0, 2:
		goto eI
	default:
		goto u
	}
eu:
	if N == 1651273570 {
		goto eH
	}
	if N != 1667785074 {
		goto u
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = 66
	aN = Y
	aO = jV
	goto v
eI:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fM == 40 {
		goto eJ
	}
	fN = aL
eK:
	aM = 65
	aN = fN
	aO = fM
	goto v
eJ:
	fN = Y
	goto eK
V:
	if N&16777215 != 6909556 {
		fO = by
		goto ev
	}
	bz = 68
	aP = aL
	goto U
ew:
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 0
	cZ = 1
	if 66 < uint32(bz) {
		aQ = cZ
		goto o
	}
	if aP == 0 {
		goto eL
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fP == 0 {
		aQ = cZ
		goto o
	}
	fQ = fP
	c0 = aP
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 246 <= uint32((fQ-58)&255) {
		goto eN
	}
	fU = c0 + 1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if fV != 0 {
		fQ = fV
		c0 = fU
		goto eM
	}
	aQ = cZ
o:
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(aQ)
	goto ex
eL:
	aQ = 5
	goto o
eN:
	m.StepsLeft = b - 1
	jY = Fn1753(m, c0, aK+12)
	a = m.M
	b = m.StepsLeft
	fR = 254
	jZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fS = base.I32_div_s(jZ, int32(4))
	if fR <= fS {
		goto eO
	}
	fT = fS
eP:
	aQ = fT + 1
	goto o
eO:
	fT = fR
	goto eP
ez:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+7)))
	*(*uint8)(unsafe.Add(a, uint32(k+j3&15)+64)) = uint8(c1)
	goto eA
bA:
	m.G0 = P + 32
	goto bB
}
func Fn2475(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, y, D, a0, q, d, ab, E, a1, F, a2, ac, ad, G, a3 int64
	var h, ae, c, H, af, ag, I, a4, i, ah, J, ai, aj, K, a5, j int64
	var ak, L, N, a6, k, O int64
	var a7, al, a8, am, P, an, a9, ao, r, ap, ba, aq, bb, ar, Q, as int32
	var bc, at, s, au, bd, av, be, aw, R, ax, bf, ay, az, bg, z, aA int32
	var S, l, t, aB, bh, aC, bi, aD, T, aE, bj, aF, bk, e, aG, bl int32
	var bm, U, A, aH, V, n, u, aI, bn, aJ, bo, aK, W, aL, bp, aM int32
	var bq, f, aN, br, v, B, aO, X, o, w, aP, bs, aQ, bt, aR, Y int32
	var aS, bu, aT, bv, g, aU, bw, Z, x, aV, bx, aW, by, aX, aa, aY int32
	var bz, aZ int32
	p = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a7 != 179 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == a8 {
		y = 1
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am < 2 {
		goto g
	}
	P = l0 + 12
	an = am - 1
	C = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if al == a9 {
		y = int64(1) << (uint(C) % 64)
		goto h
	}
	ao = an - 1
	if ao != 0 {
		P = P + 4
		an = ao
		C = C + 1
		goto s
	}
g:
	y = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto t
	}
	d = y
u:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az&4096 != 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		c = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA <= 0 {
		c = d
		goto a
	}
	S = 0
	l = aA
	ac = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(z+8+S<<4)))
	if t == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh != 168 {
		goto i
	}
	if aB&32 != 0 {
		goto i
	}
	ad = 1
	aC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == bi {
		e = l
		h = ad
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD < 2 {
		goto z
	}
	T = l0 + 12
	aE = aD - 1
	G = ad
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if aC == bj {
		goto B
	}
	aF = aE - 1
	if aF != 0 {
		T = T + 4
		aE = aF
		G = G + 1
		goto A
	}
	e = l
	h = 0
b:
	ae = h | ac
	aG = S + 1
	if aG < e {
		S = aG
		l = e
		ac = ae
		goto x
	}
	c = ae | d
a:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bl - 169 {
	case 0, 3:
		goto C
	default:
		O = c
	}
j:
	m.StepsLeft = b
	return O
t:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ba != 168 {
		goto k
	}
	if ap&32 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == bb {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar < 2 {
		q = p
		goto f
	}
	Q = l0 + 12
	as = ar - 1
	D = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq == bc {
		goto F
	}
	at = as - 1
	if at != 0 {
		Q = Q + 4
		as = at
		D = D + 1
		goto E
	}
	q = p
f:
	d = q | y
	goto u
k:
	if ap&8454144 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a0 = Fn2475(m, l0, r)
	a = m.M
	b = m.StepsLeft
	q = a0
	goto f
D:
	q = 1
	goto f
F:
	q = int64(1) << (uint(D) % 64)
	goto f
G:
	q = p
	goto f
v:
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bd != 168 {
		goto l
	}
	if au&32 != 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == be {
		goto H
	}
	ab = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw < 2 {
		F = ab
		goto m
	}
	R = l0 + 12
	ax = aw - 1
	E = 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if av == bf {
		goto J
	}
	ay = ax - 1
	if ay != 0 {
		R = R + 4
		ax = ay
		E = E + 1
		goto I
	}
	F = ab
m:
	c = F | d
	goto a
l:
	if au&8454144 != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn2475(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = a1
	goto m
H:
	c = d | 1
	goto a
J:
	c = int64(1)<<(uint(E)%64) | d
	goto a
w:
	if az&64 != 0 {
		goto K
	}
L:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	a2 = Fn2489(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	c = a2 | d
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto L
y:
	e = l
	h = 0
	goto b
i:
	if aB&8454144 != 0 {
		e = l
		h = 0
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn2475(m, l0, t)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	e = bk
	h = a3
	goto b
z:
	e = l
	h = 0
	goto b
B:
	e = l
	h = int64(1) << (uint(G) % 64)
	goto b
C:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bm&1 == 0 {
		O = c
		goto j
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if A == 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH <= 0 {
		v = U
		J = p
		goto n
	}
	V = 0
	n = aH
	af = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(A+8+V<<4)))
	if u == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bn != 168 {
		goto o
	}
	if aI&32 != 0 {
		goto o
	}
	ag = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ == bo {
		f = n
		i = ag
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK < 2 {
		goto P
	}
	W = l0 + 12
	aL = aK - 1
	I = ag
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == bp {
		goto R
	}
	aM = aL - 1
	if aM != 0 {
		W = W + 4
		aL = aM
		I = I + 1
		goto Q
	}
	f = n
	i = 0
c:
	ah = i | af
	aN = V + 1
	if aN < f {
		V = aN
		n = f
		af = ah
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	v = br
	J = ah
n:
	B = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if B == 0 {
		Z = v
		L = H
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if aO <= 0 {
		Z = v
		L = H
		goto p
	}
	X = 0
	o = aO
	ai = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(B+8+X<<4)))
	if w == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bs != 168 {
		goto q
	}
	if aP&32 != 0 {
		goto q
	}
	aj = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bt {
		g = o
		j = aj
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		goto U
	}
	Y = l0 + 12
	aS = aR - 1
	K = aj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aQ == bu {
		goto W
	}
	aT = aS - 1
	if aT != 0 {
		Y = Y + 4
		aS = aT
		K = K + 1
		goto V
	}
	g = o
	j = 0
d:
	ak = j | ai
	aU = X + 1
	if aU < g {
		X = aU
		o = g
		ai = ak
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Z = bw
	L = ak
p:
	x = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if x == 0 {
		k = 0
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx != 168 {
		goto r
	}
	if aV&32 != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+28))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == by {
		k = 1
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		k = 0
		goto e
	}
	aa = l0 + 12
	aY = aX - 1
	N = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aW == bz {
		k = int64(1) << (uint(N) % 64)
		goto e
	}
	aZ = aY - 1
	if aZ != 0 {
		aa = aa + 4
		aY = aZ
		N = N + 1
		goto X
	}
	k = 0
e:
	O = k | (L | J) | c
	goto j
M:
	v = U
	J = p
	goto n
O:
	f = n
	i = 0
	goto c
o:
	if aI&8454144 != 0 {
		f = n
		i = 0
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn2475(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	f = bq
	i = a4
	goto c
P:
	f = n
	i = 0
	goto c
R:
	f = n
	i = int64(1) << (uint(I) % 64)
	goto c
T:
	g = o
	j = 0
	goto d
q:
	if aP&8454144 != 0 {
		g = o
		j = 0
		goto d
	}
	m.StepsLeft = b - 1
	a5 = Fn2475(m, l0, w)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	g = bv
	j = a5
	goto d
U:
	g = o
	j = 0
	goto d
W:
	g = o
	j = int64(1) << (uint(K) % 64)
	goto d
r:
	if aV&8454144 != 0 {
		k = 0
		goto e
	}
	m.StepsLeft = b - 1
	a6 = Fn2475(m, l0, x)
	a = m.M
	b = m.StepsLeft
	k = a6
	goto e
}
func Fn2489(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, H, I, ap, Q, j, y, aq, bm, ar, bn, as, R, at, bo int32
	var au, bp, e, av, J, aw, S, k, z, ax, bq, ay, br, az, T, aA int32
	var bs, aB, bt, f, aC, K, aD, U, l, A, aE, bu, aF, bv, aG, V int32
	var aH, bw, aI, bx, g, aJ, B, aK, by, aL, bz, aM, W, aN, bA, aO int32
	var C, aP, bB, aQ, bC, aR, X, aS, bD, aT, bE, Y, w, aU, bF, bG int32
	var bH, c, D, aV, bI, aW, bJ, aX, Z, aY, bK, aZ, bL, n, a0, L int32
	var a1, aa, o, E, a2, bM, a3, bN, a4, ab, a5, bO, a6, bP, h, a7 int32
	var a8, bQ, a9 int32
	var N, ba, bb, ac, bR, p, bc, ad, x, bd, be, ae, bS, q, bf, af int64
	var bg, bh, ag, bT, r, bi, ah, ai, bU, s, aj, bV, t, ak, al, bW int64
	var am, O, an, bX, u, F, bj, bk, ao, bY, v, bl, G, P int64
	if l1 == 0 {
		goto t
	}
	i = l0 + 12
	d = l1
	N = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		ad = N
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap <= 0 {
		ad = N
		goto i
	}
	Q = 0
	j = ap
	ba = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(I+8+Q<<4)))
	if y == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bm != 168 {
		goto j
	}
	if aq&32 != 0 {
		goto j
	}
	bb = 1
	ar = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bn {
		e = j
		p = bb
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		goto x
	}
	R = i
	at = as - 1
	ac = bb
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar == bo {
		goto z
	}
	au = at - 1
	if au != 0 {
		R = R + 4
		at = au
		ac = ac + 1
		goto y
	}
	e = j
	p = 0
a:
	bc = p | ba
	av = Q + 1
	if av < e {
		Q = av
		j = e
		ba = bc
		goto v
	}
	ad = bc | N
i:
	x = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == 0 {
		af = x
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw <= 0 {
		af = x
		goto k
	}
	S = 0
	k = aw
	bd = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(J+8+S<<4)))
	if z == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bq != 168 {
		goto l
	}
	if ax&32 != 0 {
		goto l
	}
	be = 1
	ay = *(*int32)(unsafe.Add(a, uint32(z)+28))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay == br {
		f = k
		q = be
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az < 2 {
		goto C
	}
	T = i
	aA = az - 1
	ae = be
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay == bs {
		goto E
	}
	aB = aA - 1
	if aB != 0 {
		T = T + 4
		aA = aB
		ae = ae + 1
		goto D
	}
	f = k
	q = 0
b:
	bf = q | bd
	aC = S + 1
	if aC < f {
		S = aC
		k = f
		bd = bf
		goto A
	}
	af = bf
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if K == 0 {
		ah = x
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if aD <= 0 {
		ah = x
		goto m
	}
	U = 0
	l = aD
	bg = x
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(K+8+U<<4)))
	if A == 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu != 168 {
		goto n
	}
	if aE&32 != 0 {
		goto n
	}
	bh = 1
	aF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == bv {
		g = l
		r = bh
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG < 2 {
		goto H
	}
	V = i
	aH = aG - 1
	ag = bh
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if aF == bw {
		goto J
	}
	aI = aH - 1
	if aI != 0 {
		V = V + 4
		aH = aI
		ag = ag + 1
		goto I
	}
	g = l
	r = 0
c:
	bi = r | bg
	aJ = U + 1
	if aJ < g {
		U = aJ
		l = g
		bg = bi
		goto F
	}
	ah = bi
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		s = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if by != 168 {
		goto o
	}
	if aK&32 != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL == bz {
		s = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM < 2 {
		s = 0
		goto d
	}
	W = i
	aN = aM - 1
	ai = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL == bA {
		s = int64(1) << (uint(ai) % 64)
		goto d
	}
	aO = aN - 1
	if aO != 0 {
		W = W + 4
		aN = aO
		ai = ai + 1
		goto K
	}
	s = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C == 0 {
		t = 0
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB != 168 {
		goto p
	}
	if aP&32 != 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bC {
		t = 1
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		t = 0
		goto e
	}
	X = i
	aS = aR - 1
	aj = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == bD {
		t = int64(1) << (uint(aj) % 64)
		goto e
	}
	aT = aS - 1
	if aT != 0 {
		X = X + 4
		aS = aT
		aj = aj + 1
		goto L
	}
	t = 0
e:
	ak = t | (af | ad | ah | s)
	if H == 0 {
		P = ak
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if bE <= 0 {
		P = ak
		goto q
	}
	Y = 0
	al = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = H + 8 + Y*48
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	if aU&4 != 0 {
		goto N
	}
	c = aU
	am = al
O:
	if c&2048 == 0 {
		goto P
	}
	a0 = c
	F = am
Q:
	if a0&8 == 0 {
		G = F
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if L == 0 {
		G = F
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1 <= 0 {
		G = F
		goto h
	}
	aa = 0
	o = a1
	bj = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(L+8+aa<<4)))
	if E == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM != 168 {
		goto r
	}
	if a2&32 != 0 {
		goto r
	}
	bk = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == bN {
		h = o
		v = bk
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4 < 2 {
		goto T
	}
	ab = i
	a5 = a4 - 1
	ao = bk
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 == bO {
		goto V
	}
	a6 = a5 - 1
	if a6 != 0 {
		ab = ab + 4
		a5 = a6
		ao = ao + 1
		goto U
	}
	h = o
	v = 0
f:
	bl = v | bj
	a7 = aa + 1
	if a7 < h {
		aa = a7
		o = h
		bj = bl
		goto R
	}
	G = bl | F
h:
	a8 = Y + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < bQ {
		Y = a8
		al = G
		goto M
	}
	P = G
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a9 != 0 {
		d = a9
		N = P
		goto u
	}
	m.StepsLeft = b
	return P
t:
	m.StepsLeft = b
	return 0
w:
	e = j
	p = 0
	goto a
j:
	if aq&8454144 != 0 {
		e = j
		p = 0
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn2475(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	e = bp
	p = bR
	goto a
x:
	e = j
	p = 0
	goto a
z:
	e = j
	p = int64(1) << (uint(ac) % 64)
	goto a
B:
	f = k
	q = 0
	goto b
l:
	if ax&8454144 != 0 {
		f = k
		q = 0
		goto b
	}
	m.StepsLeft = b - 1
	bS = Fn2475(m, l0, z)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	f = bt
	q = bS
	goto b
C:
	f = k
	q = 0
	goto b
E:
	f = k
	q = int64(1) << (uint(ae) % 64)
	goto b
G:
	g = l
	r = 0
	goto c
n:
	if aE&8454144 != 0 {
		g = l
		r = 0
		goto c
	}
	m.StepsLeft = b - 1
	bT = Fn2475(m, l0, A)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	g = bx
	r = bT
	goto c
H:
	g = l
	r = 0
	goto c
J:
	g = l
	r = int64(1) << (uint(ag) % 64)
	goto c
o:
	if aK&8454144 != 0 {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	bU = Fn2475(m, l0, B)
	a = m.M
	b = m.StepsLeft
	s = bU
	goto d
p:
	if aP&8454144 != 0 {
		t = 0
		goto e
	}
	m.StepsLeft = b - 1
	bV = Fn2475(m, l0, C)
	a = m.M
	b = m.StepsLeft
	t = bV
	goto e
N:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	bW = Fn2489(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	c = bH
	am = bW | al
	goto O
P:
	O = 0
	D = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if D == 0 {
		n = c
		u = O
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bI != 168 {
		goto s
	}
	if aV&32 != 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == bJ {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		n = c
		u = O
		goto g
	}
	Z = i
	aY = aX - 1
	an = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aW == bK {
		goto Y
	}
	aZ = aY - 1
	if aZ != 0 {
		Z = Z + 4
		aY = aZ
		an = an + 1
		goto X
	}
	n = c
	u = O
g:
	a0 = n
	F = u | am
	goto Q
s:
	if aV&8454144 != 0 {
		n = c
		u = O
		goto g
	}
	m.StepsLeft = b - 1
	bX = Fn2475(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	n = bL
	u = bX
	goto g
W:
	n = c
	u = 1
	goto g
Y:
	n = c
	u = int64(1) << (uint(an) % 64)
	goto g
S:
	h = o
	v = 0
	goto f
r:
	if a2&8454144 != 0 {
		h = o
		v = 0
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn2475(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	h = bP
	v = bY
	goto f
T:
	h = o
	v = 0
	goto f
V:
	h = o
	v = int64(1) << (uint(ao) % 64)
	goto f
}
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, fo, fp, fq, fr, fs, O, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, aj, D, ae, da, aw, db, dc, ak, T, P, fD, fE, fF, fG, fH int32
	var fI, fJ, h, fK, dd, bR, af, bS, fL, a6, bT, fM, de, fN, df, bU int32
	var bV, fO, dg, fP, fQ, dh, bW, bX, bY, fR, di, dj, fS, fT, dk, dl int32
	var dm, E, fU, a7, fV, dn, al, bZ, b0, fW, do, fX, fY, dp, aM, dq int32
	var fZ, dr, ds, b1, b2, b3, b4, f0, f1, f2, f3, f4, f5, dt, f6, f7 int32
	var a8, a9, f8, f9, ga, gb, gc, gd, ge, gf, du, gg, gh, dv, gi, gj int32
	var gk, gl, gm, gn, gp, gq, dw, gr, gs, gt, b5, dx, gu, dy, aN, aO int32
	var F, gv, am, gw, ba, gx, bb, dz, dA, b6, ax, gy, b7, Q, b8, b9 int32
	var ca, gz, gA, dB, cb, bc, dC, gB, gC, cc, cd, dD, gD, gE, dE, ce int32
	var dF, dG, dH, bd, gF, ah, be, dI, dJ, dK, dL, bf, dM, dN, dO, dP int32
	var dQ, dR, cf, dS, cg, ch, ci, ai, gG, gH, cj, gI, dT, dU, dV, dW int32
	var dX, dY, dZ, U, V, W, X, Y, Z, aa, gJ, d0, d1, d2, gK, d3 int32
	var e, i, g, k, j, J, d4, bg, an, d, gL, gM, aP, d5, gN, gO int32
	var gP, ck, gQ, bh, gR, gS, bi, gT, gU, bj, gV, gW, gX, ay, gY, gZ int32
	var g0, bk, bl, g1, g2, g3, A, g4, d6, g5, bm, cl, g6, g7, g8, cm int32
	var g9, ha, hb, cn, hc, hd, he, co, hf, cp, cq, hg, d7, d8, cr, cs int32
	var hh, hi, bn, hj, hk, hl, d9, ea, B, ao, hm, ct, hn, cu, eb, cv int32
	var bo, ho, hp, hq, cw, hr, ap, cx, c, az, hs, ht, aQ, ec, hu, hv int32
	var hw, bp, hx, hy, hz, cy, bq, hA, aR, hB, hC, hD, hE, hF, aA, hG int32
	var hH, hI, hJ, hK, R, cz, ed, ee, ef, hL, hM, hN, hO, hP, hQ, hR int32
	var eg, hS, hT, cA, cB, hU, eh, hV, hW, hX, cC, hY, hZ, cD, cE, cF int32
	var br, h0, ei, h1, h2, bs, h3, h4, ej, bt, h5, h6, h7, h8, h9, ia int32
	var ib, aB, ic, id, ie, cG, ig, bu, ih, f, cH, ii, ek, el, aC, cI int32
	var ij, ik, il, em, cJ, im, en, in, io, eo, ip, iq, ep, aD, bv, ir int32
	var cK, is, eq, it, iu, aS, er, iv, es, cL, cM, cN, iw, ix, iy, iz int32
	var iA, iB, et, iC, iD, bw, bx, iE, iF, iG, iH, iI, iJ, iK, iL, eu int32
	var iM, iN, ev, iO, iP, iQ, iR, iS, iT, iU, iV, ew, iW, iX, iY, cO int32
	var iZ, ex, by, aE, i0, ey, ez, cP, bz, i1, cQ, eA, eB, bA, aT, i2 int32
	var eC, cR, i3, i4, i5, cS, i6, bB, i7, eD, eE, i8, cT, i9, ja, jb int32
	var ac, jc, eF, cU, aq, jd, eG, je, jf, aU, jg, eH, jh, ji, jj, bC int32
	var jk, jl, bD, jm, jn, jo, jp, aV, jq, cV, eI, jr, eJ, eK, js, eL int32
	var jt, ju, cW, eM, cX, aW, jv, jw, jx, jy, jz, cY, jA, eN, aF, cZ int32
	var aX, aY, jB, eO, eP, jC, bE, jD, jE, jF, jG, bF, jH, eQ, jI, jJ int32
	var eR, jK, bG, bH, bI, bJ, bK, jL, jM, jN, eS, c0, ar, as, ad, bL int32
	var jO, jP, eT, c1, jQ, jR, jS, G, K, H, I, L, jT, jU, jV, jW int32
	var jX, eU, jY, jZ, j0, j1, j2, eV, j3, j4, aG, c2, j5, j6, j7, j8 int32
	var j9, ka, kb, c3, kc, kd, eW, ke, aZ, eX, eY, kf, eZ, kg, kh, ki int32
	var kj, kk, c4, kl, e0, km, ab, c5, kn, ko, kp, kq, e1, kr, e2, c6 int32
	var ks, e3, kt, ku, e4, e5, a0, kv, e6, e7, e8, e9, kw, kx, ky, kz int32
	var kA, kB, fa, kC, kD, kE, kF, c7, kG, fb, aH, kH, l, n, o, p int32
	var q, r, s, t, u, v, w, kI, kJ, kK, kL, kM, kN, S, kO, kP int32
	var kQ int32
	var fc, kR, kS, fd, bM, fe, at, x, aI, c8, ff, aJ, fg, bN, aK, au int64
	var c9, bO, av, fh, a1, C, kT, fi, fj, fk, bP, kU, a2, aL, fl, kV int64
	var fm, fn, a3, a4, a5, bQ, N, y, z int64
	_, _ = ha, hd
	ag = 0
	fc = 0
	fo = m.G1
	if fo == 2 {
		goto w
	}
	aj = l0
	D = l1
	ae = l2
	da = ag
	aw = ag
	db = ag
	dc = ag
	ak = ag
	T = ag
	P = ag
	fd = fc
	bM = fc
x:
	fD = m.G1
	if fD == 2 {
		goto y
	}
	h = ag
z:
	fK = m.G1
	if fK == 0 {
		goto A
	}
	bR = da
	af = db
	bS = dc
	at = fd
B:
	fL = m.G1
	if fL == 0 {
		goto C
	}
	a6 = bR
	bT = bS
D:
	fM = m.G1
	if fM == 0 {
		goto E
	}
	bU = a6
	bV = bT
F:
	fO = m.G1
	if fO == 0 {
		goto G
	}
	bX = bU
	bY = bV
H:
	fR = m.G1
	di = 0
	if base.B2i32(fR == di)|base.B2i32(h == di) != 0 {
		goto I
	}
	dk = aw
J:
	dl = bX
	dm = bY
	E = dk
K:
	fU = m.G1
	if fU == 0 {
		goto L
	}
	al = dl
	bZ = af
	b0 = dm
M:
	fW = m.G1
	if fW == 0 {
		goto N
	}
	b2 = al
	b3 = bZ
	b4 = ak
O:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	dy = b4
Q:
	aN = b2
	aO = b3
	F = dy
f:
	gv = m.G1
	if gv == 0 {
		goto R
	}
	dT = aN
	dU = E
	dV = aO
	dW = b0
	dX = F
	dY = T
	dZ = P
S:
	U = dT
	V = dU
	W = dV
	X = dW
	Y = dX
	Z = dY
	aa = dZ
b:
	gJ = m.G1
	if gJ == 0 {
		goto T
	}
	d3 = ae
	e = W
	i = Y
	g = Z
	k = aa
	x = bM
U:
	j = aj
	J = D
	d4 = d3
	bg = U
	an = V
	d = X
	aI = at
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto W
	}
	aP = base.B2i32(e == 0)
X:
	if aP != 0 {
		goto Y
	}
	d5 = 1
Z:
	if d5 != 0 {
		goto aa
	}
	bh = bg
ab:
	gR = m.G1
	if gR == 0 {
		goto ac
	}
	bi = aP
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	bj = bi
af:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 3) != 0 {
		goto ag
	}
	ay = bh
ah:
	gY = m.G1
	if gY == 0 {
		goto ai
	}
	bk = bj
	bl = an
	aK = aI
aj:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(h == 4) != 0 {
		goto ak
	}
	A = ay
al:
	g4 = m.G1
	if g4 == 0 {
		goto am
	}
	bm = bk
	cl = bl
an:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(h == 5) != 0 {
		goto ao
	}
	cm = bm
ap:
	g9 = m.G1
	if g9 == 0 {
		goto aq
	}
	d8 = cm
	cr = A
	cs = cl
	c9 = aK
ar:
	hh = m.G1
	if hh == 0 {
		goto as
	}
	bn = d8
at:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	d9 = cr
av:
	ea = bn
	B = d9
	ao = cs
	bO = c9
aw:
	hm = m.G1
	if hm == 0 {
		goto ax
	}
	cv = J
	bo = ea
	a1 = bO
ay:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 7) != 0 {
		goto az
	}
	cw = cv
aA:
	hr = m.G1
	if hr == 0 {
		c0 = j
		ar = cw
		as = bo
		ad = B
		bL = ao
		bQ = a1
		goto aB
	}
	ap = cw
	cx = bo
	c = B
	az = ao
	C = a1
n:
	hs = m.G1
	ht = m.G1
	if ht != 0 {
		goto aC
	}
	aQ = base.B2i32(x == 0)
aD:
	if aQ != 0 {
		goto aE
	}
	ec = 1
aF:
	if ec == 0 {
		f = ap
		cH = aQ
		goto o
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 8) != 0 {
		goto aG
	}
	bp = aQ
aH:
	hx = m.G1
	if hx == 0 {
		goto aI
	}
	cy = ap
	bq = bp
aJ:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
	bu = cy
aL:
	ih = m.G1
	if ih == 0 {
		goto aM
	}
	f = bu
	cH = bq
o:
	ii = m.G1
	if ii == 0 {
		goto aN
	}
	aC = cH
	cI = az
aO:
	ij = m.G1
	if ij == 0 {
		goto aP
	}
	cJ = cI
aQ:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	eo = cJ
aS:
	ip = m.G1
	if ip == 0 {
		goto aT
	}
	ep = aC
aU:
	aD = ep
	bv = eo
p:
	ir = m.G1
	if ir == 0 {
		goto aV
	}
	cK = bv
aW:
	is = m.G1
	if is == 0 {
		goto aX
	}
	cM = aD
	cN = cK
aY:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 11) != 0 {
		goto aZ
	}
	ex = cM
a0:
	by = cN
	aE = ex
g:
	i0 = m.G1
	if i0 == 0 {
		goto a1
	}
	cP = aE
	bz = by
a2:
	i1 = m.G1
	if i1 == 0 {
		goto a3
	}
	bA = cP
	aT = bz
a4:
	i2 = m.G1
	if i2 == 0 {
		goto a5
	}
	cR = bA
a6:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(h == 12) != 0 {
		goto a7
	}
	cS = cR
a8:
	i6 = m.G1
	if i6 != 0 {
		goto a9
	}
	bB = base.B2i32(cS == 0)
ba:
	i7 = m.G1
	if i7 == 0 {
		goto bb
	}
	cT = j
bc:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
be:
	jb = m.G1
	if jb == 0 {
		c7 = c
		goto q
	}
	ac = cT
bf:
	jc = m.G1
	if jc == 0 {
		goto bg
	}
	cU = bB
	aq = aT
bh:
	jd = m.G1
	if jd == 0 {
		goto bi
	}
	aU = cU
	a2 = C
bj:
	jg = m.G1
	if aU != 0 {
		goto bk
	}
	eH = 1
bl:
	if eH == 0 {
		bD = aU
		goto r
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(h == 14) != 0 {
		goto bm
	}
	bC = aU
bn:
	jk = m.G1
	if jk == 0 {
		goto bo
	}
	bD = bC
r:
	jm = m.G1
	if jm != 0 {
		goto bp
	}
	aL = a2 + 9
bq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(h == 15) != 0 {
		goto br
	}
	aV = bD
bs:
	jq = m.G1
	if jq == 0 {
		goto bt
	}
	eL = aV
	fl = aL
bu:
	jt = m.G1
	if jt == 0 {
		goto bv
	}
	eM = eL
	fn = fl
bw:
	cX = eM
	aW = aq
	a3 = fn
bx:
	jv = m.G1
	if jv == 0 {
		goto by
	}
bz:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 16) != 0 {
		goto bA
	}
	cY = cX
bB:
	jA = m.G1
	if jA == 0 {
		goto bC
	}
	aF = ac
	cZ = f
	aX = cY
	aY = aW
	a4 = a3
s:
	jB = m.G1
	if jB == 0 {
		goto bD
	}
	bE = cZ
bE:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 17) != 0 {
		goto bF
	}
bG:
	jF = m.G1
	if jF == 0 {
		goto bH
	}
	bF = aF
bI:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 18) != 0 {
		goto bJ
	}
	eR = bF
bK:
	jK = m.G1
	if jK == 0 {
		c7 = c
		goto q
	}
	bG = eR
	bH = bE
	bI = aX
	bJ = c
	bK = aY
	a5 = a4
t:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(h == 19) != 0 {
		goto bL
	}
	eS = bH
bM:
	c0 = bG
	ar = eS
	as = bI
	ad = bJ
	bL = bK
	bQ = a5
aB:
	jO = m.G1
	if jO == 0 {
		goto bN
	}
	c1 = c0
bO:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 20) != 0 {
		goto bP
	}
bQ:
	jS = m.G1
	if jS == 0 {
		goto bR
	}
	G = c1
	K = ar
	H = as
	I = ad
	L = bL
	N = bQ
c:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(h == 21) != 0 {
		goto bS
	}
bT:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 22) != 0 {
		goto bU
	}
bV:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 23) != 0 {
		goto bW
	}
bX:
	c7 = I
q:
	kG = m.G1
	if kG != 0 {
		goto bY
	}
	fb = 0
bZ:
	aH = fb
e:
	kH = m.G1
	if kH == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 56
	fs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(O)))
	fu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(O)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(O)+24))
	kR = *(*int64)(unsafe.Add(a, uint32(O)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(O)+36))
	fA = *(*int32)(unsafe.Add(a, uint32(O)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(O)+44))
	kS = *(*int64)(unsafe.Add(a, uint32(O)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aj = ft
	D = fC
	ae = fu
	da = fv
	aw = fw
	db = fx
	dc = fy
	ak = fz
	T = fA
	P = fB
	fd = kR
	bM = kS
	goto x
a:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = w
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(S)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = z
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 56
	m.StepsLeft = b
	return 0
y:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	h = fJ
	goto z
A:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	fe = int64(1) << (uint(base.I64_extend_i32_u(dd)) % 64)
	bR = 0
	af = dd
	bS = base.B2i32(fe&-6148914691236517206 != 0)
	at = fe
	goto B
C:
	if bS != 0 {
		aH = bR
		goto e
	}
	a6 = base.B2i32(3 < uint32(ae))
	bT = 0
	goto D
E:
	if a6 != 0 {
		U = a6
		V = aw
		W = af
		X = bT
		Y = ak
		Z = T
		aa = P
		goto b
	}
	de = 0
	fN = base.B2i32(at&1125899907104772 == 0)
	if at&1125899907104772 == 0 {
		U = fN
		V = aw
		W = af
		X = de
		Y = ak
		Z = T
		aa = P
		goto b
	}
	df = 514
	bU = base.B2i32(af&df != df)
	bV = de
	goto F
G:
	if bU != 0 {
		goto b1
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	fP = base.B2i32(dg != 1)
	if dg == 1 {
		fQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
		dl = fP
		dm = bV
		E = fQ
		goto K
	}
b1:
	dh = 0
	bW = af & 1
	if bW != 0 {
		U = bW
		V = aw
		W = af
		X = dh
		Y = ak
		Z = T
		aa = P
		goto b
	}
	bX = bW
	bY = dh
	goto H
I:
	dj = 1
	m.StepsLeft = b - 1
	fS = Fn1596(m, D, dj)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == dj {
		l = aj
		n = D
		o = ae
		p = bX
		q = aw
		r = af
		s = bY
		t = ak
		u = T
		v = P
		y = at
		z = bM
		w = 0
		goto a
	}
	dk = fS
	goto J
L:
	a7 = 0
	fV = base.B2i32(E == a7)
	if E == a7 {
		U = fV
		V = E
		W = af
		X = a7
		Y = ak
		Z = T
		aa = P
		goto b
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	al = dn
	bZ = base.B2i32(dn&2 == 0)
	b0 = a7
	goto M
N:
	if bZ != 0 {
		goto b2
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	fX = base.B2i32(do != 1)
	if do == 1 {
		fY = *(*int32)(unsafe.Add(a, uint32(D)+12))
		aN = al
		aO = fX
		F = fY
		goto f
	}
b2:
	dp = 0
	aM = base.B2i32(al&16 == dp)
	if aM == dp {
		goto b3
	}
	ds = 0
	b1 = al & 1
	if b1 != 0 {
		aN = b1
		aO = aM
		F = ds
		goto f
	}
	b2 = b1
	b3 = aM
	b4 = ds
	goto O
b3:
	dq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fZ = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		aN = fZ
		aO = aM
		F = dq
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = dr
	aO = aM
	F = dq + dr
	goto f
P:
	f1 = m.G1
	if f1 == 2 {
		goto b4
	}
	a8 = D
	a9 = 1
b5:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto b6
	}
	du = 0
b7:
	if base.B2i32(f8 == 0)|base.B2i32(du == 0) != 0 {
		goto b8
	}
	dv = a9
b9:
	gi = m.G1
	if gi == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dx = 1
	gu = m.G1
	if gu == dx {
		l = aj
		n = D
		o = ae
		p = b2
		q = E
		r = b3
		s = b0
		t = b4
		u = T
		v = P
		y = at
		z = bM
		w = dx
		goto a
	}
	dy = b5
	goto Q
b4:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(dt)))
	f7 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	a8 = f6
	a9 = f7
	goto b5
cb:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a8
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = a9
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	b5 = 0
	goto h
b6:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	du = gf
	goto b7
b8:
	m.StepsLeft = b - 1
	gg = Fn1596(m, a8, a9)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto cb
	}
	dv = gg
	goto b9
ca:
	if dv != 0 {
		gj = *(*int32)(unsafe.Add(a, uint32(a8)+12))
		b5 = gj
		goto h
	}
	b5 = 0
	goto h
R:
	am = 0
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(gw)+232))
	gx = base.B2i32(ba == am)
	if ba == am {
		U = ba
		V = E
		W = gx
		X = am
		Y = F
		Z = T
		aa = P
		goto b
	}
	bb = ba
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dA = base.B2i32(dz == -429938)
	if dz == -429938 {
		goto cd
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if b6 != 0 {
		bb = b6
		goto cc
	}
	U = b6
	V = E
	W = dA
	X = am
	Y = F
	Z = T
	aa = P
	goto b
cd:
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	gy = base.B2i32(ax == 0)
	if ax == 0 {
		U = gy
		V = E
		W = dA
		X = am
		Y = F
		Z = T
		aa = P
		goto b
	}
	b7 = 0
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if Q <= b7 {
		ah = b7
		be = P
		goto i
	}
	b8 = ax + 8
	b9 = b7
	ca = b8
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ca)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	if gA == E {
		ah = b9
		be = b8
		goto i
	}
	dB = b9 + 1
	if Q != dB {
		b9 = dB
		ca = ca + 4
		goto ce
	}
	cb = 0
	bc = b8
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	gB = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	if gB == F {
		goto cg
	}
ch:
	dH = bc + 4
	bd = cb + 1
	gF = base.B2i32(Q != bd)
	if Q != bd {
		cb = bd
		bc = dH
		goto cf
	}
	U = bd
	V = E
	W = gF
	X = am
	Y = F
	Z = Q
	aa = dH
	goto b
i:
	dI = base.B2i32(ah < Q)
	if dI == 0 {
		goto ci
	}
	dJ = Q - 1
	if dJ <= ah {
		goto cj
	}
	dK = ax + 8
	dL = 2
	bf = dK + ah<<(uint(dL)%32)
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	dN = (Q + (ah ^ -1)) << (uint(dL) % 32)
	dO = 0
	dP = base.B2i32(dN == dO)
	if dP == dO {
		goto ck
	}
	dR = dP
cl:
	*(*int32)(unsafe.Add(a, uint32(dK+Q<<2-4))) = dM
	cf = bf
	dS = dJ
	cg = dR
	ch = dM
cm:
	ci = 0
	ai = *(*int32)(unsafe.Add(a, uint32(ax+dS<<2+8)))
	gG = base.B2i32(ai == ci)
	if ai == ci {
		U = ai
		V = cf
		W = gG
		X = ci
		Y = cg
		Z = Q
		aa = ch
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = gH + cj
	gI = base.B2i32(ae&cj == 0)
	if ae&cj == 0 {
		aH = ai
		goto e
	}
	dT = ai
	dU = cf
	dV = gI
	dW = ai
	dX = cg
	dY = Q
	dZ = ch
	goto S
cg:
	gC = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if F != 0 {
		goto cn
	}
co:
	dG = 0
cp:
	if dG == 0 {
		ah = cb
		be = bc
		goto i
	}
	goto ch
cn:
	cc = gC
	cd = E
	dD = F
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	dE = gD - gE
	if dE != 0 {
		dG = dE
		goto cp
	}
	ce = 1
	dF = dD - ce
	if dF != 0 {
		cc = cc + ce
		cd = cd + ce
		dD = dF
		goto cq
	}
	goto co
ci:
	U = ah
	V = E
	W = dI
	X = am
	Y = F
	Z = Q
	aa = be
	goto b
cj:
	cf = E
	dS = ah
	cg = F
	ch = be
	goto cm
ck:
	dQ = bf + 4
	base.MemoryCopy(m, bf, dQ, dN)
	dR = dQ
	goto cl
T:
	d0 = ae & 2
	if d0 != 0 {
		goto cr
	}
	d1 = aj
cs:
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	gK = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	d3 = d2
	e = gK
	i = d0
	g = ae & 1
	k = d1
	x = at & 281474976776193
	goto U
cr:
	d1 = 0
	goto cs
W:
	aP = d4
	goto X
Y:
	d5 = gL
	goto Z
aa:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 2) != 0 {
		goto ct
	}
	ck = bg
cu:
	gQ = m.G1
	if gQ == 0 {
		ea = aP
		B = ck
		ao = an
		bO = aI
		goto aw
	}
	bh = ck
	goto ab
ct:
	m.StepsLeft = b - 1
	gO = Fn1603(m, e, 60)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		l = j
		n = J
		o = aP
		p = bg
		q = an
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aI
		z = x
		w = 2
		goto a
	}
	ck = gO
	goto cu
ac:
	gS = *(*int32)(unsafe.Add(a, _consts[18]))
	bi = base.B2i32(gS == 0)
	goto ad
ae:
	if bi != 0 {
		d8 = bi
		cr = bh
		cs = an
		c9 = aI
		goto ar
	}
	gU = *(*int32)(unsafe.Add(a, _consts[37]))
	bj = gU
	goto af
ag:
	m.StepsLeft = b - 1
	gW = m.T0[bj].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		l = j
		n = J
		o = bj
		p = bh
		q = an
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aI
		z = x
		w = 3
		goto a
	}
	ay = gW
	goto ah
ai:
	gZ = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(gZ) <= 59 {
		goto cv
	}
cw:
	c8 = *(*int64)(unsafe.Add(a, _consts[39]))
	if c8 <= 0 {
		bN = c8
		goto j
	}
	ff = base.I64_extend_i32_s(ay)
	aJ = int64(*(*uint32)(unsafe.Add(a, _consts[20])))
	if c8-ff <= aJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	bN = aJ
j:
	g0 = *(*int32)(unsafe.Add(a, _consts[41]))
	bk = 0
	bl = g0
	aK = bN
	goto aj
cv:
	*(*int32)(unsafe.Add(a, _consts[38])) = 60
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
	fg = *(*int64)(unsafe.Add(a, _consts[42]))
	if fg == 0 {
		bN = aJ
		goto j
	}
	if aJ < fg-ff {
		bN = aJ
		goto j
	}
	G = j
	K = J
	H = 0
	I = ay
	L = an
	N = aJ
	goto c
ak:
	m.StepsLeft = b - 1
	g2 = m.T0[bl].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		l = j
		n = J
		o = bk
		p = ay
		q = bl
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aK
		z = x
		w = 4
		goto a
	}
	A = g2
	goto al
am:
	d6 = base.B2i32(A == 0)
	if A == 0 {
		G = j
		K = J
		H = bk
		I = A
		L = d6
		N = aK
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[19]))
	bm = g5
	cl = d6
	goto an
ao:
	m.StepsLeft = b - 1
	g7 = m.T0[bm].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		l = j
		n = J
		o = bm
		p = A
		q = cl
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aK
		z = x
		w = 5
		goto a
	}
	cm = g7
	goto ap
aq:
	ha = 18703064
	hb = *(*int32)(unsafe.Add(a, _consts[20]))
	cn = hb + cm
	*(*int32)(unsafe.Add(a, _consts[20])) = cn
	hc = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(hc) < uint32(cn) {
		goto cy
	}
cz:
	hd = 18703100
	he = *(*int32)(unsafe.Add(a, _consts[21]))
	co = he + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = co
	hf = *(*int32)(unsafe.Add(a, _consts[44]))
	cp = base.B2i32(uint32(co) <= uint32(hf))
	if cp == 0 {
		goto cA
	}
cB:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = au
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(A))) = au
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 1
	hg = base.B2i32(d == cq)
	if d == cq {
		ap = J
		cx = hg
		c = A
		az = cp
		C = aK
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = j
	bH = J
	bI = d7
	bJ = A
	bK = cp
	a5 = base.I64_extend_i32_u(d7)
	goto t
cy:
	*(*int32)(unsafe.Add(a, _consts[43])) = cn
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[44])) = co
	goto cB
as:
	hi = *(*int32)(unsafe.Add(a, _consts[41]))
	bn = hi
	goto at
au:
	m.StepsLeft = b - 1
	hk = m.T0[bn].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		l = j
		n = J
		o = bn
		p = cr
		q = cs
		r = e
		s = d
		t = i
		u = g
		v = k
		y = c9
		z = x
		w = 6
		goto a
	}
	d9 = hk
	goto av
ax:
	if B == 0 {
		goto cC
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = av
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = ct
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(B))) = av
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	hn = base.B2i32(d == ct)
	if d == ct {
		ap = J
		cx = hn
		c = B
		az = ao
		C = bO
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = base.I64_extend_i32_u(cu)
	eb = base.B2i32(e == 0)
	if e == 0 {
		bG = j
		bH = eb
		bI = cu
		bJ = B
		bK = ao
		a5 = fh
		goto t
	}
	cv = eb
	bo = cu
	a1 = fh
	goto ay
cC:
	G = j
	K = J
	H = 0
	I = B
	L = ao
	N = bO
	goto c
az:
	m.StepsLeft = b - 1
	hp = Fn1603(m, e, a1)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		l = j
		n = cv
		o = bo
		p = B
		q = ao
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a1
		z = x
		w = 7
		goto a
	}
	cw = hp
	goto aA
aC:
	aQ = cx
	goto aD
aE:
	ec = hs
	goto aF
aG:
	m.StepsLeft = b - 1
	hv = Fn2101(m, ap, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		l = j
		n = ap
		o = aQ
		p = c
		q = az
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 8
		goto a
	}
	bp = hv
	goto aH
aI:
	hy = base.B2i32(bp == 0)
	if bp == 0 {
		f = ap
		cH = hy
		goto o
	}
	hz = base.B2i32(g == 0)
	if g == 0 {
		aH = c
		goto e
	}
	cy = hz
	bq = c
	goto aJ
aK:
	aR = 0
	hB = m.G1
	if hB == 2 {
		goto cD
	}
	R = c
	cz = aR
	ed = aR
	ee = aR
	ef = aR
	fi = 0
cE:
	hL = m.G1
	if hL == 2 {
		goto cF
	}
	eg = aR
cG:
	hS = m.G1
	if hS == 0 {
		goto cH
	}
	cA = ee
	cB = ef
cI:
	hU = m.G1
	if hU == 0 {
		goto cJ
	}
	cD = cz
	cE = ed
	cF = cA
	br = cB
	bP = fi
cK:
	h0 = m.G1
	ei = 0
	if base.B2i32(h0 == ei)|base.B2i32(eg == ei) != 0 {
		goto cL
	}
	bs = cD
cM:
	h3 = m.G1
	if h3 == 0 {
		goto cN
	}
cO:
	bt = br
k:
	h5 = m.G1
	if h5 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ig = m.G1
	if ig == 1 {
		l = j
		n = cy
		o = bq
		p = c
		q = az
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 9
		goto a
	}
	bu = cG
	goto aL
cD:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 28
	hF = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(aA)))
	hH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	kT = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	R = hG
	cz = hH
	ed = hK
	ee = hI
	ef = hJ
	fi = kT
	goto cE
cQ:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = cE
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 28
	cG = 0
	goto l
cF:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	eg = hR
	goto cG
cH:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+35)))
	cA = hT
	cB = 0
	goto cI
cJ:
	if cA != 0 {
		bt = cB
		goto k
	}
	eh = 1
	hV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if hV != 0 {
		bt = eh
		goto k
	}
	hW = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = hX + cz
	fj = 100
	hY = base.B2i32(100 < uint32(cC))
	if 100 < uint32(cC) {
		goto cR
	}
	fk = fj
cS:
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cD = hY
	cE = hZ
	cF = hW
	br = eh
	bP = fk
	goto cK
cR:
	fk = base.I64_extend_i32_u(cC) + fj
	goto cS
cL:
	m.StepsLeft = b - 1
	h1 = Fn1603(m, cE, bP)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cQ
	}
	bs = h1
	goto cM
cN:
	if bs == 0 {
		goto cT
	}
	*(*uint32)(unsafe.Add(a, uint32(R)+8)) = uint32(bP)
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	ej = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ej == 0 {
		bt = br
		goto k
	}
	base.MemoryCopy(m, bs, cF, ej)
	goto cO
cT:
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+35)) = uint8(h4)
	cG = 0
	goto l
cP:
	cG = bt
	goto l
aM:
	if bu == 0 {
		G = j
		K = bu
		H = bq
		I = c
		L = az
		N = C
		goto c
	}
	aH = c
	goto e
aN:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	el = 514
	aC = ek
	cI = base.B2i32(ek&el != el)
	goto aO
aP:
	if cI != 0 {
		goto cU
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if ik == 1 {
		il = *(*int32)(unsafe.Add(a, uint32(f)+8))
		aD = aC
		bv = il
		goto p
	}
cU:
	em = 0
	if aC&1 != 0 {
		aD = aC
		bv = em
		goto p
	}
	cJ = em
	goto aQ
aR:
	en = 1
	m.StepsLeft = b - 1
	in = Fn1596(m, f, en)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == en {
		l = j
		n = f
		o = aC
		p = c
		q = cJ
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 10
		goto a
	}
	eo = in
	goto aS
aT:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ep = iq
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	cK = base.B2i32(aD&2 == 0)
	goto aW
aX:
	if cK != 0 {
		goto cV
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	it = base.B2i32(eq != 1)
	if eq == 1 {
		iu = *(*int32)(unsafe.Add(a, uint32(f)+12))
		by = it
		aE = iu
		goto g
	}
cV:
	aS = aD & 65535
	if aD&16 != 0 {
		goto cW
	}
	cL = aS & 1
	if cL != 0 {
		cP = cL
		bz = aS
		goto a2
	}
	cM = cL
	cN = aS
	goto aY
cW:
	er = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iv = base.B2i32(aS&1024 == 0)
	if aS&1024 == 0 {
		by = iv
		aE = er
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	by = es
	aE = es + er
	goto g
aZ:
	ix = m.G1
	if ix == 2 {
		goto cX
	}
	bw = f
	bx = 1
cY:
	iE = m.G1
	iF = m.G1
	if iF == 2 {
		goto cZ
	}
	eu = 0
c0:
	if base.B2i32(iE == 0)|base.B2i32(eu == 0) != 0 {
		goto c1
	}
	ev = bx
c2:
	iO = m.G1
	if iO == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iZ = m.G1
	if iZ == 1 {
		l = j
		n = f
		o = cM
		p = c
		q = cN
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 11
		goto a
	}
	ex = cO
	goto a0
cX:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 8
	iB = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(et)))
	iD = *(*int32)(unsafe.Add(a, uint32(et)+4))
	bw = iC
	bx = iD
	goto cY
c4:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bw
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bx
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	cO = 0
	goto m
cZ:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	eu = iL
	goto c0
c1:
	m.StepsLeft = b - 1
	iM = Fn1596(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto c4
	}
	ev = iM
	goto c2
c3:
	if ev != 0 {
		iP = *(*int32)(unsafe.Add(a, uint32(bw)+12))
		cO = iP
		goto m
	}
	cO = 0
	goto m
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ez = base.B2i32(ey == 0)
	if ey == 0 {
		bA = aE
		aT = ez
		goto a4
	}
	G = j
	K = f
	H = c
	I = c
	L = ez
	N = C
	goto c
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	eB = base.B2i32(eA == cQ)
	if eA == cQ {
		aF = j
		cZ = eB
		aX = cP
		aY = bz
		a4 = C
		goto s
	}
	G = j
	K = eB
	H = c
	I = c
	L = bz
	N = C
	goto c
a5:
	eC = base.B2i32(bA == 0)
	if bA == 0 {
		aF = j
		cZ = f
		aX = eC
		aY = aT
		a4 = C
		goto s
	}
	cR = eC
	goto a6
a7:
	m.StepsLeft = b - 1
	i4 = Fn2115(m, c, k)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		l = j
		n = f
		o = cR
		p = c
		q = aT
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 12
		goto a
	}
	cS = i4
	goto a8
a9:
	bB = cS
	goto ba
bb:
	if bB != 0 {
		ac = j
		goto bf
	}
	eD = 0
	eE = base.B2i32(i == eD)
	if eE != eD {
		cT = eE
		goto bc
	}
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(i8)
	m.StepsLeft = b
	return c
bd:
	m.StepsLeft = b - 1
	Fn2141(m, c)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		l = cT
		n = f
		o = bB
		p = c
		q = aT
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 13
		goto a
	}
	goto be
bg:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	cU = eF
	aq = base.B2i32(eF&18 == 0)
	goto bh
bi:
	if aq != 0 {
		goto u
	}
	if cU&4096 == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	je = base.B2i32(eG == 1079)
	if eG == 1079 {
		eL = je
		fl = C
		goto bu
	}
u:
	kU = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	jf = *(*int32)(unsafe.Add(a, _consts[45]))
	aU = jf
	a2 = kU
	goto bj
bk:
	eH = jg
	goto bl
bm:
	m.StepsLeft = b - 1
	ji = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		l = ac
		n = f
		o = aU
		p = c
		q = aq
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a2
		z = x
		w = 14
		goto a
	}
	bC = ji
	goto bn
bo:
	jl = base.B2i32(bC == 0)
	if bC == 0 {
		bD = jl
		goto r
	}
	G = ac
	K = f
	H = c
	I = c
	L = aq
	N = a2
	goto c
bp:
	aL = a2
	goto bq
br:
	m.StepsLeft = b - 1
	jo = Fn1588(m, aL)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		l = ac
		n = f
		o = bD
		p = c
		q = aq
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aL
		z = x
		w = 15
		goto a
	}
	aV = jo
	goto bs
bt:
	if aV == 0 {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(aV))) = 1
	cV = aV + 8
	eI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eI != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cV
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eK = eJ + cV
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(js)
	cX = eK
	aW = eJ
	a3 = aL
	goto bx
c5:
	G = ac
	K = f
	H = c
	I = c
	L = aq
	N = aL
	goto c
c6:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, cV, jr, eI)
	goto c7
bv:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = ju - 8
	kV = *(*int64)(unsafe.Add(a, uint32(cW)))
	fm = kV + 1
	*(*int64)(unsafe.Add(a, uint32(cW))) = fm
	eM = cW
	fn = fm
	goto bw
by:
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(jw)
	goto bz
bA:
	m.StepsLeft = b - 1
	jy = Fn2139(m, ac, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		l = ac
		n = f
		o = cX
		p = c
		q = aW
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a3
		z = x
		w = 16
		goto a
	}
	cY = jy
	goto bB
bC:
	eN = base.B2i32(cY != 7)
	if eN == 0 {
		goto c8
	}
	if g != 0 {
		j = ac
		J = f
		d4 = eN
		bg = c
		an = aW
		d = c
		aI = a3
		goto V
	}
	aH = c
	goto e
c8:
	G = ac
	K = f
	H = c
	I = c
	L = aW
	N = a3
	goto c
bD:
	eO = 0
	eP = base.B2i32(i == eO)
	if eP != eO {
		bE = eP
		goto bE
	}
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(jC)
	m.StepsLeft = b
	return c
bF:
	m.StepsLeft = b - 1
	Fn2141(m, c)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		l = aF
		n = bE
		o = aX
		p = c
		q = aY
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a4
		z = x
		w = 17
		goto a
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 1
	jG = *(*int32)(unsafe.Add(a, uint32(aF)))
	bF = jG
	goto bI
bJ:
	eQ = 1
	m.StepsLeft = b - 1
	jI = Fn1648(m, bF, 16921507, -1, eQ, -1)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == eQ {
		l = bF
		n = bE
		o = aX
		p = c
		q = aY
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a4
		z = x
		w = 18
		goto a
	}
	eR = jI
	goto bK
bL:
	m.StepsLeft = b - 1
	jM = Fn1588(m, a5)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		l = bG
		n = bH
		o = bI
		p = bJ
		q = bK
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a5
		z = x
		w = 19
		goto a
	}
	eS = jM
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ar
	if ar == 0 {
		goto c9
	}
	if as != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = as
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+37)) = uint8(eT)
	c1 = eT
	goto bO
c9:
	G = c0
	K = ar
	H = ad
	I = ad
	L = bL
	N = bQ
	goto c
da:
	jP = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ar, jP, as)
	goto db
bP:
	m.StepsLeft = b - 1
	Fn2141(m, d)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		l = c1
		n = ar
		o = as
		p = ad
		q = bL
		r = e
		s = d
		t = i
		u = g
		v = k
		y = bQ
		z = x
		w = 20
		goto a
	}
	goto bQ
bR:
	m.StepsLeft = b
	return ad
bS:
	m.StepsLeft = b - 1
	Fn2141(m, d)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		l = G
		n = K
		o = H
		p = I
		q = L
		r = e
		s = d
		t = i
		u = g
		v = k
		y = N
		z = x
		w = 21
		goto a
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2141(m, H)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		l = G
		n = K
		o = H
		p = I
		q = L
		r = e
		s = d
		t = i
		u = g
		v = k
		y = N
		z = x
		w = 22
		goto a
	}
	goto bV
bW:
	eU = 0
	jY = m.G1
	if jY == 2 {
		goto dc
	}
	aG = G
	c2 = eU
dd:
	j5 = m.G1
	if j5 == 2 {
		goto de
	}
	c3 = eU
df:
	kc = m.G1
	kd = m.G1
	if kd != 0 {
		goto dg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aG)))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+17)))
	aZ = eW
	eX = base.B2i32(ke&144 == 0)
dh:
	if eX != 0 {
		goto di
	}
	eY = 1
dj:
	if eY != 0 {
		goto dk
	}
dl:
	kj = m.G1
	if kj == 0 {
		goto dm
	}
dn:
	c4 = aZ
do:
	kl = m.G1
	if kl == 0 {
		goto dp
	}
	ab = aG
	c5 = c4
dq:
	kn = m.G1
	if kn == 0 {
		goto dr
	}
	c6 = c5
ds:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c3 == 1) != 0 {
		goto dt
	}
du:
	ku = m.G1
	if ku == 0 {
		goto dv
	}
d:
	kF = m.G1
	if kF == 1 {
		l = G
		n = K
		o = H
		p = I
		q = L
		r = e
		s = d
		t = i
		u = g
		v = k
		y = N
		z = x
		w = 23
		goto a
	}
	goto bX
dc:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	aG = j3
	c2 = j4
	goto dd
v:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = e9
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = e7
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e8
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 8
	goto d
de:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	c3 = kb
	goto df
dg:
	aZ = c2
	eX = c2
	goto dh
di:
	eY = kc
	goto dj
dk:
	kf = m.G1
	eZ = 0
	if base.B2i32(kf == eZ)|base.B2i32(c3 == eZ) != 0 {
		goto dw
	}
dx:
	kh = m.G1
	if kh == 0 {
		goto dy
	}
	goto dl
dw:
	m.StepsLeft = b - 1
	Fn1649(m, aZ)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		e7 = aG
		e8 = aZ
		e9 = 0
		goto v
	}
	goto dx
dy:
	ki = *(*int32)(unsafe.Add(a, uint32(aG)))
	c4 = ki
	goto do
dm:
	kk = 1
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(kk)
	goto dn
dp:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 7
	e0 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+83)))
	ab = e0
	c5 = km
	goto dq
dr:
	if c5 != 0 {
		goto d
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+84)))
	if ko != 0 {
		goto d
	}
	kp = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+83)) = uint8(kp)
	kq = *(*int32)(unsafe.Add(a, uint32(ab)+220))
	if 0 < kq {
		goto dz
	}
dA:
	e1 = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+332)) = uint16(e1)
	kr = *(*int32)(unsafe.Add(a, uint32(ab)+328))
	*(*int32)(unsafe.Add(a, uint32(ab)+328)) = kr + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	if e2 == e1 {
		goto d
	}
	c6 = e2
	goto ds
dz:
	*(*int32)(unsafe.Add(a, uint32(ab)+320)) = 1
	goto dA
dt:
	m.StepsLeft = b - 1
	Fn1644(m, c6, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	kt = m.G1
	if kt == e3 {
		e7 = ab
		e8 = c6
		e9 = e3
		goto v
	}
	goto du
dv:
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = 7
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+164))
	if e5 == 0 {
		goto d
	}
	a0 = e5
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 7
	kv = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	*(*int32)(unsafe.Add(a, uint32(a0)+40)) = kv + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)+164))
	if e6 != 0 {
		a0 = e6
		goto dB
	}
	goto d
bY:
	fb = c7
	goto bZ
b0:
	m.StepsLeft = b
	return aH
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, iF, iG, iH, iI, iJ, E, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var fc, b1, fd, dZ, fe, d0, ff, fg, fh, iT, iU, iV, iW, iX, iY, iZ int32
	var fi, i0, i1, fj, d1, d2, i2, fk, aO, af, aP, aQ, fl, Q, fm, fn int32
	var aR, aS, i3, fo, fp, aT, aU, ag, i4, fq, b2, fr, fs, ft, fu, fv int32
	var aV, ah, aW, aX, fw, R, fx, fy, aY, aZ, i5, fz, fA, a0, a1, ai int32
	var i6, fB, b3, fC, fD, fE, fF, fG, a2, aj, a3, a4, fH, S, fI, fJ int32
	var a5, a6, i7, fK, fL, a7, a8, ak, i8, fM, b4, fN, fO, fP, fQ, fR int32
	var a9, al, ba, bb, fS, T, fT, fU, bc, bd, i9, fV, fW, be, bf, am int32
	var ja, fX, b5, fY, fZ, f0, f1, f2, bg, an, bh, bi, f3, U, f4, f5 int32
	var bj, bk, jb, f6, f7, bl, bm, ao, jc, f8, b6, f9, ga, gb, gc, gd int32
	var i, ap, bn, h, ge, V, gf, gg, k, g, jd, gh, gi, bo, bp, aq int32
	var je, gj, b7, gk, gl, gm, gn, gp, ar, bq, gq, W, gr, gs, jf, gt int32
	var gu, br, bs, as, jg, gv, b8, gw, gx, gy, gz, gA, at, j, gB, X int32
	var gC, gD, jh, gE, gF, bt, bu, au, ji, gG, b9, gH, gI, gJ, gK, gL int32
	var bv, gM, N, gN, gO, jj, gP, gQ, av, aw, ax, jk, bw, jl, gR, jm int32
	var jn, jo, jp, jq, jr, js, bx, jt, ju, jv, jw, jx, jy, jz, gS, jA int32
	var jB, jC, gT, gU, jD, jE, jF, jG, jH, jI, jJ, jK, jL, gV, jM, jN int32
	var jO, jP, jQ, d3, jR, ca, jS, jT, gW, d4, jU, ay, gX, d5, d6, jV int32
	var d7, gY, jW, gZ, g0, d8, d9, ea, jX, g1, eb, cb, az, aA, jY, by int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, bz, j7, j8, j9, ka, kb, kc, kd int32
	var g2, ke, kf, kg, g3, g4, kh, ki, kj, kk, kl, km, kn, ko, kp, g5 int32
	var kq, kr, ks, kt, ku, ec, g6, kv, cc, kw, kx, g7, ed, ky, O, kz int32
	var cd, ee, bA, ce, kA, kB, g8, kC, cf, kD, kE, kF, cg, kG, g9, ha int32
	var ch, ci, cj, ck, cl, cm, kH, hb, P, hc, hd, aB, aC, kI, ef, aD int32
	var cn, eg, kJ, eh, he, kK, kL, hf, ei, ej, ek, kM, hg, kN, kO, hh int32
	var co, aE, kP, aF, aG, kQ, kR, kS, Y, kT, kU, cp, kV, kW, kX, kY int32
	var cq, kZ, k0, k1, k2, k3, hi, cr, cs, ct, cu, cv, cw, k4, hj, D int32
	var el, em, en, eo, k5, cx, k6, hk, k7, k8, k9, la, ep, lb, Z, hl int32
	var hm, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, lc, cI, hn, y, aa int32
	var ho, eq, er, es, et, ab, ld, hp, cJ, cK, le, hq, lf, lg, lh, hr int32
	var hs, bB, li, cL, eu, lj, lk, ht, bC, ll, lm, ln, lo, cM, hu, hv int32
	var hw, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, lp, cX, hx, z, G int32
	var hy, ev, ew, ex, ey, H, lq, hz, cY, cZ, lr, hA, ls, lt, lu, hB int32
	var hC, bD, lv, aH, bE, lw, lx, hD, bF, ly, lz, lA, lB, hE, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, lC, bG, hF, A, ac, hG, ez, eA int32
	var da, db, ad, lD, hH, dc, dd, lE, hI, lF, lG, lH, hJ, hK, aI, lI int32
	var de, eB, hL, hM, eC, lJ, lK, hN, bH, lL, lM, lN, lO, eD, hO, df int32
	var bI, aJ, bJ, aK, bK, bL, bM, bN, bO, aL, lP, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, lQ, dq, hP, B, I, hQ, eE, eF, eG, eH, J int32
	var lR, hR, dr, ds, lS, hS, lT, lU, lV, hT, hU, bP, lW, aM, bQ, lX int32
	var lY, hV, bR, lZ, l4, l5, l6, hW, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, l7, dD, hX, C, K, hY, eI, eJ, eK, eL, L, l8, hZ, dE int32
	var dF, l9, h0, ma, mb, mc, h1, h2, bS, md, aN, bT, me, mf, h3, bU int32
	var mg, mh, mi, mj, h4, eM, dG, eN, dH, eO, dI, eP, eQ, eR, dJ, mk int32
	var dK, dL, dM, dN, ml, h5, h6, f, c, d, e, mm, h7, h8, h9, ia int32
	var mn, ib, ic, mo, n, o, p, q, r, s, t, u, v, w, mp, mq int32
	var mr, ms, mt, mu, F, mv, mw, mx int32
	var my, id, bV, bW, bX, bY, bZ, l, ie, ig, mz, mA, eS, ih, ii, mB int64
	var mC, eT, mD, ij, dO, mE, ik, eU, il, mF, mG, eV, dP, im, in, dQ int64
	var io, eW, mH, mI, eX, dR, ip, iq, dS, ir, eY, mJ, mK, eZ, dT, is int64
	var it, dU, iu, e0, iv, mL, mM, e1, b0, dV, iw, ix, dW, iy, e2, mN int64
	var mO, e3, dX, iz, iA, dY, iB, e4, mP, mQ, e5, e6, x int64
	var e7, e8, e9, fa, iC, fb, iD, iE float64
	_, _, _, _, _ = lo, lB, lO, l6, mj
	ae = 0
	iF = m.G1
	if iF == 2 {
		goto D
	}
	fc = l0
	b1 = l1
	fd = l2
	dZ = l3
	fe = ae
	d0 = ae
	ff = ae
	fg = ae
	fh = ae
	id = 0
E:
	iT = m.G1
	if iT == 2 {
		goto F
	}
	fi = ae
G:
	i0 = m.G1
	if i0 == 0 {
		goto H
	}
	d1 = fe
	d2 = fh
I:
	i2 = m.G1
	if i2 == 0 {
		goto J
	}
	fk = d0
K:
	aO = fc
	af = b1
	aP = fd
	aQ = dZ
	fl = d1
	Q = fk
	fm = ff
	fn = fg
	aR = fi
	aS = d2
	bV = id
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto M
	}
	aT = fl
	aU = fm
	ag = fn
N:
	i4 = m.G1
	if i4 == 0 {
		goto O
	}
	ft = aT
	fu = Q
	fv = aU
P:
	aV = aO
	ah = af
	aW = aP
	aX = aQ
	fw = ft
	R = fu
	fx = fv
	fy = ag
	aY = aR
	aZ = aS
	bW = bV
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = m.G1
	if i5 == 0 {
		goto R
	}
	a0 = fw
	a1 = fx
	ai = fy
S:
	i6 = m.G1
	if i6 == 0 {
		goto T
	}
	fE = a0
	fF = R
	fG = a1
U:
	a2 = aV
	aj = ah
	a3 = aW
	a4 = aX
	fH = fE
	S = fF
	fI = fG
	fJ = ai
	a5 = aY
	a6 = aZ
	bX = bW
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 == 0 {
		goto W
	}
	a7 = fH
	a8 = fI
	ak = fJ
X:
	i8 = m.G1
	if i8 == 0 {
		goto Y
	}
	fP = a7
	fQ = S
	fR = a8
Z:
	a9 = a2
	al = aj
	ba = a3
	bb = a4
	fS = fP
	T = fQ
	fT = fR
	fU = ak
	bc = a5
	bd = a6
	bY = bX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = m.G1
	if i9 == 0 {
		goto ab
	}
	be = fS
	bf = fT
	am = fU
ac:
	ja = m.G1
	if ja == 0 {
		goto ad
	}
	f0 = be
	f1 = T
	f2 = bf
ae:
	bg = a9
	an = al
	bh = ba
	bi = bb
	f3 = f0
	U = f1
	f4 = f2
	f5 = am
	bj = bc
	bk = bd
	bZ = bY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto ag
	}
	bl = f3
	bm = f4
	ao = f5
ah:
	jc = m.G1
	if jc == 0 {
		goto ai
	}
	gb = bl
	gc = U
	gd = bm
aj:
	i = bg
	ap = an
	bn = bh
	h = bi
	ge = gb
	V = gc
	gf = gd
	gg = ao
	k = bj
	g = bk
	l = bZ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = m.G1
	if jd == 0 {
		goto al
	}
	bo = ge
	bp = gf
	aq = gg
am:
	je = m.G1
	if je == 0 {
		goto an
	}
	gm = bo
	gn = V
	gp = bp
ao:
	ar = ap
	bq = bn
	gq = gm
	W = gn
	gr = gp
	gs = aq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto aq
	}
	br = gq
	bs = gr
	as = gs
ar:
	jg = m.G1
	if jg == 0 {
		goto as
	}
	gy = br
	gz = W
	gA = bs
at:
	at = ar
	j = bq
	gB = gy
	X = gz
	gC = gA
	gD = as
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if jh == 0 {
		goto av
	}
	bt = gB
	bu = gC
	au = gD
aw:
	ji = m.G1
	if ji == 0 {
		goto ax
	}
	gJ = bt
	gK = X
	gL = bu
ay:
	bv = at
	gM = gJ
	N = gK
	gN = gL
	gO = au
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = m.G1
	if jj == 0 {
		goto aA
	}
	av = gM
	aw = gN
	ax = gO
aB:
	jk = m.G1
	if jk == 0 {
		goto aC
	}
	bw = bv
aD:
	jl = m.G1
	gR = 0
	if base.B2i32(jl == gR)|base.B2i32(k == gR) != 0 {
		goto aE
	}
	ca = av
aF:
	jS = m.G1
	if jS == 0 {
		goto aG
	}
	d5 = bw
	d6 = ca
aH:
	jV = m.G1
	if jV == 0 {
		goto aI
	}
	gZ = d6
	g0 = aw
aJ:
	d8 = d5
	d9 = gZ
	ea = g0
aK:
	jX = m.G1
	if jX == 0 {
		goto aL
	}
	g1 = d8
	eb = d9
	cb = N
	az = ea
	aA = ax
aM:
	jY = m.G1
	if jY != 0 {
		goto aN
	}
	by = 1
aO:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(k == 1) != 0 {
		goto aP
	}
	cc = eb
aQ:
	kw = m.G1
	if kw == 0 {
		goto aR
	}
	cd = by
	ee = j
	bA = cc
	ce = cb
aS:
	kA = m.G1
	if kA == 0 {
		goto aT
	}
	cf = cd
aU:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(k == 2) != 0 {
		goto aV
	}
aW:
	kF = m.G1
	if kF == 0 {
		goto aX
	}
	cg = cf
h:
	kG = m.G1
	if kG == 0 {
		goto aY
	}
	ch = cg
	ci = ee
	cj = bA
	ck = ce
	cl = az
	cm = aA
n:
	kH = m.G1
	if kH == 0 {
		goto aZ
	}
	hb = ch
	P = ci
	hc = cj
	hd = ck
	aB = cl
	aC = cm
a0:
	kI = m.G1
	if kI == 0 {
		goto a1
	}
	aD = hb
	cn = hc
	eg = hd
a2:
	kJ = m.G1
	if kJ == 0 {
		goto a3
	}
	ej = cn
	ek = eg
a4:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 3) != 0 {
		goto a5
	}
	hh = ek
a6:
	co = ej
	aE = hh
i:
	kP = m.G1
	if kP == 0 {
		goto a7
	}
	aF = P
	aG = co
a8:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(k == 4) != 0 {
		goto a9
	}
	Y = aE
ba:
	kT = m.G1
	if kT == 0 {
		goto bb
	}
	cp = aD
bc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(k == 5) != 0 {
		goto bd
	}
be:
	kX = m.G1
	if kX == 0 {
		goto bf
	}
	cq = cp
bg:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(k == 6) != 0 {
		goto bh
	}
bi:
	k1 = m.G1
	if k1 == 0 {
		goto bj
	}
	cr = cq
	cs = aF
	ct = aG
	cu = Y
	cv = aB
	cw = aC
o:
	k4 = m.G1
	if k4 == 0 {
		goto bk
	}
	hj = cr
	D = cs
	el = ct
	em = cu
	en = cv
	eo = cw
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	cx = hj
	dO = l
bn:
	k6 = m.G1
	if cx != 0 {
		goto bo
	}
	hk = 1
bp:
	if hk != 0 {
		goto bq
	}
	eU = dO
br:
	la = m.G1
	if la == 0 {
		goto bs
	}
	cy = i
	cz = cx
	cA = D
	cB = h
	cC = el
	cD = em
	cE = en
	cF = eo
	cG = k
	cH = g
	dP = eU
p:
	lc = m.G1
	if lc == 0 {
		goto bt
	}
	cI = cy
	hn = cz
	y = cA
	aa = cB
	ho = cC
	eq = cD
	er = cE
	es = cF
	et = cG
	ab = cH
	im = dP
bu:
	ld = m.G1
	if ld == 0 {
		goto bv
	}
	cJ = hn
	cK = ho
	dQ = im
bw:
	le = m.G1
	if cJ != 0 {
		goto bx
	}
	hq = 1
by:
	if hq != 0 {
		goto bz
	}
	bB = cK
	eW = dQ
bA:
	li = m.G1
	if li == 0 {
		goto bB
	}
	cN = cI
	cO = cJ
	cP = y
	cQ = aa
	cR = bB
	cS = eq
	cT = er
	cU = es
	cV = et
	cW = ab
	dR = eW
q:
	lp = m.G1
	if lp == 0 {
		goto bC
	}
	cX = cN
	hx = cO
	z = cP
	G = cQ
	hy = cR
	ev = cS
	ew = cT
	ex = cU
	ey = cV
	H = cW
	ip = dR
bD:
	lq = m.G1
	if lq == 0 {
		goto bE
	}
	cY = hx
	cZ = hy
	dS = ip
bF:
	lr = m.G1
	if cY != 0 {
		goto bG
	}
	hA = 1
bH:
	if hA != 0 {
		goto bI
	}
	bD = cZ
	eY = dS
bJ:
	lv = m.G1
	if lv == 0 {
		goto bK
	}
	c0 = cX
	c1 = cY
	c2 = z
	c3 = G
	c4 = bD
	c5 = ev
	c6 = ew
	c7 = ex
	c8 = ey
	c9 = H
	dT = eY
r:
	lC = m.G1
	if lC == 0 {
		goto bL
	}
	bG = c0
	hF = c1
	A = c2
	ac = c3
	hG = c4
	ez = c5
	eA = c6
	da = c7
	db = c8
	ad = c9
	is = dT
bM:
	lD = m.G1
	if lD == 0 {
		goto bN
	}
	dc = hF
	dd = hG
	dU = is
bO:
	lE = m.G1
	if dc != 0 {
		goto bP
	}
	hI = 1
bQ:
	if hI != 0 {
		goto bR
	}
	aI = dd
	e0 = dU
bS:
	lI = m.G1
	if lI == 0 {
		goto bT
	}
	bI = bG
	aJ = dc
	bJ = A
	aK = ac
	bK = aI
	bL = ez
	bM = eA
	bN = da
	bO = db
	aL = ad
	b0 = e0
c:
	lP = m.G1
	if lP == 0 {
		goto bU
	}
	dg = bI
	dh = aJ
	di = bJ
	dj = aK
	dk = bK
	dl = bL
	dm = bM
	dn = bN
	do = bO
	dp = aL
	dV = b0
s:
	lQ = m.G1
	if lQ == 0 {
		goto bV
	}
	dq = dg
	hP = dh
	B = di
	I = dj
	hQ = dk
	eE = dl
	eF = dm
	eG = dn
	eH = do
	J = dp
	iw = dV
bW:
	lR = m.G1
	if lR == 0 {
		goto bX
	}
	dr = hP
	ds = hQ
	dW = iw
bY:
	lS = m.G1
	if dr != 0 {
		goto bZ
	}
	hS = 1
b0:
	if hS != 0 {
		goto b1
	}
	bP = ds
	e2 = dW
b2:
	lW = m.G1
	if lW == 0 {
		goto b3
	}
	dt = dq
	du = dr
	dv = B
	dw = I
	dx = bP
	dy = eE
	dz = eF
	dA = eG
	dB = eH
	dC = J
	dX = e2
t:
	l7 = m.G1
	if l7 == 0 {
		goto b4
	}
	dD = dt
	hX = du
	C = dv
	K = dw
	hY = dx
	eI = dy
	eJ = dz
	eK = dA
	eL = dB
	L = dC
	iz = dX
b5:
	l8 = m.G1
	if l8 == 0 {
		goto b6
	}
	dE = hX
	dF = hY
	dY = iz
b7:
	l9 = m.G1
	if dE != 0 {
		goto b8
	}
	h0 = 1
b9:
	if h0 != 0 {
		goto ca
	}
	bS = dF
	e4 = dY
cb:
	md = m.G1
	if md == 0 {
		goto cc
	}
	eM = dD
	dG = dE
	eN = C
	dH = K
	eO = bS
	dI = eI
	eP = eJ
	eQ = eK
	eR = eL
	dJ = L
	e6 = e4
u:
	mk = m.G1
	if mk == 0 {
		goto cd
	}
	dK = dG
	dL = dH
	dM = dI
	dN = dJ
j:
	ml = m.G1
	if ml == 0 {
		goto ce
	}
	h5 = dK
	h6 = dM
cf:
	f = h5
	c = dL
	d = h6
	e = dN
a:
	mm = m.G1
	if mm|c == 0 {
		ib = d
		ic = e
		goto cg
	}
	h7 = f
	h8 = c
	h9 = d
	ia = e
ch:
	mn = m.G1
	if mn == 0 {
		goto ci
	}
cj:
	ib = h9
	ic = ia
cg:
	mo = m.G1
	if mo == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 44
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	my = *(*int64)(unsafe.Add(a, uint32(E)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fc = iK
	b1 = iS
	fd = iL
	dZ = iM
	fe = iN
	d0 = iO
	ff = iP
	fg = iQ
	fh = iR
	id = my
	goto E
b:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = w
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = v
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 44
	m.StepsLeft = b
	return 0
F:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	fi = iZ
	goto G
H:
	i1 = m.G0
	fj = i1 - 16
	m.G0 = fj
	d1 = base.B2i32(b1 == 0)
	d2 = fj
	goto I
J:
	if d1 != 0 {
		dK = b1
		dL = dZ
		dM = d0
		dN = d2
		goto j
	}
	fk = 0
	goto K
M:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(af+Q))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[46]))))
	aT = fo
	aU = fp
	ag = base.B2i32(fo != fp)
	goto N
O:
	if ag == 0 {
		goto cl
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[16]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[16]))))
	fs = base.B2i32(b2 == fr)
	if b2 == fr {
		eM = aO
		dG = af
		eN = aP
		dH = aQ
		eO = fs
		dI = Q
		eP = b2
		eQ = ag
		eR = aR
		dJ = aS
		e6 = bV
		goto u
	}
	ft = fs
	fu = 0
	fv = b2
	goto P
cl:
	fq = base.B2i32(aT == 0)
	if aT == 0 {
		dD = aO
		hX = af
		C = aP
		K = aQ
		hY = fq
		eI = Q
		eJ = aU
		eK = ag
		eL = aR
		L = aS
		iz = bV
		goto b5
	}
	eM = aO
	dG = af
	eN = aP
	dH = aQ
	eO = fq
	dI = Q
	eP = aU
	eQ = ag
	eR = aR
	dJ = aS
	e6 = bV
	goto u
R:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+R))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[47]))))
	a0 = fz
	a1 = fA
	ai = base.B2i32(fz != fA)
	goto S
T:
	if ai == 0 {
		goto cm
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[16]))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[16]))))
	fD = base.B2i32(b3 == fC)
	if b3 == fC {
		dt = aV
		du = ah
		dv = aW
		dw = aX
		dx = fD
		dy = R
		dz = b3
		dA = ai
		dB = aY
		dC = aZ
		dX = bW
		goto t
	}
	fE = fD
	fF = 0
	fG = b3
	goto U
cm:
	fB = base.B2i32(a0 == 0)
	if a0 == 0 {
		dq = aV
		hP = ah
		B = aW
		I = aX
		hQ = fB
		eE = R
		eF = a1
		eG = ai
		eH = aY
		J = aZ
		iw = bW
		goto bW
	}
	dt = aV
	du = ah
	dv = aW
	dw = aX
	dx = fB
	dy = R
	dz = a1
	dA = ai
	dB = aY
	dC = aZ
	dX = bW
	goto t
W:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aj+S))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[48]))))
	a7 = fK
	a8 = fL
	ak = base.B2i32(fK != fL)
	goto X
Y:
	if ak == 0 {
		goto cn
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[16]))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[16]))))
	fO = base.B2i32(b4 == fN)
	if b4 == fN {
		dg = a2
		dh = aj
		di = a3
		dj = a4
		dk = fO
		dl = S
		dm = b4
		dn = ak
		do = a5
		dp = a6
		dV = bX
		goto s
	}
	fP = fO
	fQ = 0
	fR = b4
	goto Z
cn:
	fM = base.B2i32(a7 == 0)
	if a7 == 0 {
		bG = a2
		hF = aj
		A = a3
		ac = a4
		hG = fM
		ez = S
		eA = a8
		da = ak
		db = a5
		ad = a6
		is = bX
		goto bM
	}
	dg = a2
	dh = aj
	di = a3
	dj = a4
	dk = fM
	dl = S
	dm = a8
	dn = ak
	do = a5
	dp = a6
	dV = bX
	goto s
ab:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(al+T))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[49]))))
	be = fV
	bf = fW
	am = base.B2i32(fV != fW)
	goto ac
ad:
	if am == 0 {
		goto co
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[16]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[16]))))
	fZ = base.B2i32(b5 == fY)
	if b5 == fY {
		c0 = a9
		c1 = al
		c2 = ba
		c3 = bb
		c4 = fZ
		c5 = T
		c6 = b5
		c7 = am
		c8 = bc
		c9 = bd
		dT = bY
		goto r
	}
	f0 = fZ
	f1 = 0
	f2 = b5
	goto ae
co:
	fX = base.B2i32(be == 0)
	if be == 0 {
		cX = a9
		hx = al
		z = ba
		G = bb
		hy = fX
		ev = T
		ew = bf
		ex = am
		ey = bc
		H = bd
		ip = bY
		goto bD
	}
	c0 = a9
	c1 = al
	c2 = ba
	c3 = bb
	c4 = fX
	c5 = T
	c6 = bf
	c7 = am
	c8 = bc
	c9 = bd
	dT = bY
	goto r
ag:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(an+U))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[50]))))
	bl = f6
	bm = f7
	ao = base.B2i32(f6 != f7)
	goto ah
ai:
	if ao == 0 {
		goto cp
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[16]))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[16]))))
	ga = base.B2i32(b6 == f9)
	if b6 == f9 {
		cN = bg
		cO = an
		cP = bh
		cQ = bi
		cR = ga
		cS = U
		cT = b6
		cU = ao
		cV = bj
		cW = bk
		dR = bZ
		goto q
	}
	gb = ga
	gc = 0
	gd = b6
	goto aj
cp:
	f8 = base.B2i32(bl == 0)
	if bl == 0 {
		cI = bg
		hn = an
		y = bh
		aa = bi
		ho = f8
		eq = U
		er = bm
		es = ao
		et = bj
		ab = bk
		im = bZ
		goto bu
	}
	cN = bg
	cO = an
	cP = bh
	cQ = bi
	cR = f8
	cS = U
	cT = bm
	cU = ao
	cV = bj
	cW = bk
	dR = bZ
	goto q
al:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+V))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[51]))))
	bo = gh
	bp = gi
	aq = base.B2i32(gh != gi)
	goto am
an:
	if aq == 0 {
		goto cq
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[16]))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[16]))))
	gl = base.B2i32(b7 == gk)
	if b7 == gk {
		cy = i
		cz = ap
		cA = bn
		cB = h
		cC = gl
		cD = V
		cE = b7
		cF = aq
		cG = k
		cH = g
		dP = l
		goto p
	}
	gm = gl
	gn = 0
	gp = b7
	goto ao
cq:
	gj = base.B2i32(bo == 0)
	if bo == 0 {
		hj = ap
		D = bn
		el = gj
		em = V
		en = bp
		eo = aq
		goto bl
	}
	cy = i
	cz = ap
	cA = bn
	cB = h
	cC = gj
	cD = V
	cE = bp
	cF = aq
	cG = k
	cH = g
	dP = l
	goto p
aq:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[52]))))
	br = gt
	bs = gu
	as = base.B2i32(gt != gu)
	goto ar
as:
	if as == 0 {
		goto cr
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[16]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[16]))))
	gx = base.B2i32(b8 == gw)
	if b8 == gw {
		cr = ar
		cs = bq
		ct = gx
		cu = W
		cv = b8
		cw = as
		goto o
	}
	gy = gx
	gz = 0
	gA = b8
	goto at
cr:
	gv = base.B2i32(br == 0)
	if br == 0 {
		hb = ar
		P = bq
		hc = gv
		hd = W
		aB = bs
		aC = as
		goto a0
	}
	cr = ar
	cs = bq
	ct = gv
	cu = W
	cv = bs
	cw = as
	goto o
av:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(at+X))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[53]))))
	bt = gE
	bu = gF
	au = base.B2i32(gE != gF)
	goto aw
ax:
	if au == 0 {
		goto cs
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[16]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[16]))))
	gI = base.B2i32(b9 == gH)
	if b9 == gH {
		ch = at
		ci = j
		cj = gI
		ck = X
		cl = b9
		cm = au
		goto n
	}
	gJ = gI
	gK = 0
	gL = b9
	goto ay
cs:
	gG = base.B2i32(bt == 0)
	if bt == 0 {
		g1 = at
		eb = gG
		cb = X
		az = bu
		aA = au
		goto aM
	}
	ch = at
	ci = j
	cj = gG
	ck = X
	cl = bu
	cm = au
	goto n
aA:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bv+N))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[54]))))
	av = gP
	aw = gQ
	ax = base.B2i32(gP != gQ)
	goto aB
aC:
	if ax != 0 {
		d5 = bv
		d6 = av
		goto aH
	}
	if av != 0 {
		d8 = bv
		d9 = av
		ea = aw
		goto aK
	}
	bw = 1
	goto aD
aE:
	jm = m.G1
	if jm == 2 {
		goto ct
	}
	bx = j
cu:
	jt = m.G1
	if jt == 2 {
		goto cv
	}
	gS = 0
cw:
	jA = m.G1
	if jA == 0 {
		goto cx
	}
cy:
	jC = m.G1
	gT = 0
	if base.B2i32(jC == gT)|base.B2i32(gS == gT) != 0 {
		goto cz
	}
cA:
	jE = m.G1
	if jE == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jR = m.G1
	if jR == 1 {
		n = i
		o = bw
		p = j
		q = h
		r = av
		s = N
		t = aw
		u = ax
		v = g
		x = l
		w = 0
		goto b
	}
	ca = d3
	goto aF
ct:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bx = js
	goto cu
cC:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = gU
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + gV
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = bx
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + gV
	d3 = 0
	goto k
cv:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	gS = jz
	goto cw
cx:
	ie = int64(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	if int64(1)<<(uint(ie)%64)&1125899907104772 != 0 {
		goto cy
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ie&63))+uint32(_consts[55]))))
	d3 = jB
	goto k
cz:
	gU = 0
	m.StepsLeft = b - 1
	Fn1755(m, bx, gU)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cC
	}
	goto cA
cB:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF&63)+uint32(_consts[55]))))
	d3 = jG
	goto k
aG:
	jT = base.B2i32(ca != 1)
	if ca != 1 {
		bI = i
		aJ = bw
		bJ = j
		aK = h
		bK = jT
		bL = N
		bM = aw
		bN = ax
		bO = k
		aL = g
		b0 = l
		goto c
	}
	gW = 0
	ig = 0
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if d4&36 != 0 {
		goto cD
	}
	if d4&8 != 0 {
		goto cE
	}
	if d4&18 == 0 {
		eS = ig
		goto v
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jU == 0 {
		eS = ig
		goto v
	}
	m.StepsLeft = b - 1
	mA = Fn1594(m, j)
	a = m.M
	b = m.StepsLeft
	eS = mA
v:
	ay = base.I32_wrap_i64(eS)
d:
	if ay < 0 {
		f = bw
		c = h
		d = gW
		e = g
		goto a
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = base.B2i32(ay != gX)
	f = gX
	c = h
	d = gW
	e = g
	goto a
cD:
	mz = *(*int64)(unsafe.Add(a, uint32(j)))
	ay = base.I32_wrap_i64(mz)
	goto d
cE:
	e7 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e7, float64(-9.223372036854775e+18)) != 0 {
		goto cF
	}
	if base.F64_gt(e7, float64(9.223372036854775e+18)) != 0 {
		goto cG
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e7))
	goto d
cF:
	ay = 0
	goto d
cG:
	ay = -1
	goto d
aI:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[16]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[16]))))
	jW = base.B2i32(d7 != gY)
	if d7 != gY {
		dK = d5
		dL = h
		dM = N
		dN = g
		goto j
	}
	gZ = jW
	g0 = d7
	goto aJ
aL:
	bv = d8
	gM = d9
	N = N + 1
	gN = ea
	gO = ax
	goto az
aN:
	by = g1
	goto aO
aP:
	j0 = m.G1
	if j0 == 2 {
		goto cH
	}
	bz = j
cI:
	j7 = m.G1
	if j7 == 2 {
		goto cJ
	}
	g2 = 0
cK:
	ke = m.G1
	if ke == 0 {
		goto cL
	}
cM:
	kg = m.G1
	g3 = 0
	if base.B2i32(kg == g3)|base.B2i32(g2 == g3) != 0 {
		goto cN
	}
cO:
	ki = m.G1
	if ki == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g6 = 1
	kv = m.G1
	if kv == g6 {
		n = i
		o = by
		p = j
		q = h
		r = eb
		s = cb
		t = az
		u = aA
		v = g
		x = l
		w = g6
		goto b
	}
	cc = ec
	goto aQ
cH:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	bz = j6
	goto cI
cQ:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = g4
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	g5 = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + g5
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bz
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + g5
	ec = 0
	goto l
cJ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	g2 = kd
	goto cK
cL:
	ih = int64(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	if int64(1)<<(uint(ih)%64)&1125899907104772 != 0 {
		goto cM
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ih&63))+uint32(_consts[55]))))
	ec = kf
	goto l
cN:
	g4 = 0
	m.StepsLeft = b - 1
	Fn1755(m, bz, g4)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto cQ
	}
	goto cO
cP:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj&63)+uint32(_consts[55]))))
	ec = kk
	goto l
aR:
	kx = base.B2i32(cc != 1)
	if cc != 1 {
		bI = i
		aJ = by
		bJ = j
		aK = h
		bK = kx
		bL = cb
		bM = az
		bN = aA
		bO = k
		aL = g
		b0 = l
		goto c
	}
	g7 = 0
	ii = 0
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if ed&36 != 0 {
		goto cR
	}
	if ed&8 != 0 {
		goto cS
	}
	if ed&18 == 0 {
		eT = ii
		goto w
	}
	ky = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ky == 0 {
		eT = ii
		goto w
	}
	m.StepsLeft = b - 1
	mC = Fn1594(m, j)
	a = m.M
	b = m.StepsLeft
	eT = mC
w:
	O = base.I32_wrap_i64(eT)
e:
	kz = base.B2i32(O < 0)
	if O < 0 {
		f = by
		c = h
		d = g7
		e = g
		goto a
	}
	cd = base.B2i32(O == 0)
	ee = kz
	bA = O
	ce = g7
	goto aS
cR:
	mB = *(*int64)(unsafe.Add(a, uint32(j)))
	O = base.I32_wrap_i64(mB)
	goto e
cS:
	e8 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e8, float64(-9.223372036854775e+18)) != 0 {
		goto cT
	}
	if base.F64_gt(e8, float64(9.223372036854775e+18)) != 0 {
		goto cU
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e8))
	goto e
cT:
	O = 0
	goto e
cU:
	O = -1
	goto e
aT:
	if cd != 0 {
		cg = cd
		goto h
	}
	kB = base.B2i32(h == 0)
	if h == 0 {
		cg = kB
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	kC = base.B2i32(g8 == 0)
	if g8 == 0 {
		cg = kC
		goto h
	}
	cf = 0
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2767(m, i, 16879553, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		n = i
		o = cf
		p = ee
		q = h
		r = bA
		s = ce
		t = az
		u = aA
		v = g
		x = l
		w = 2
		goto b
	}
	goto aW
aX:
	h7 = cf
	h8 = h
	h9 = 1
	ia = g
	goto ch
aY:
	g9 = 0
	ha = base.B2i32(bA != g9)
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = ha
	bI = i
	aJ = g9
	bJ = ha
	aK = h
	bK = bA
	bL = ce
	bM = az
	bN = aA
	bO = k
	aL = g
	b0 = l
	goto c
aZ:
	at = ch
	j = ci
	gB = cj
	X = ck + 1
	gC = cl
	gD = cm
	goto au
a1:
	ef = 0
	aD = ef
	cn = base.B2i32(P == ef)
	eg = ef
	goto a2
a3:
	if cn != 0 {
		co = cn
		aE = eg
		goto i
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+16)))
	he = 514
	if eh&he != he {
		goto cV
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	if kK == 1 {
		kL = *(*int32)(unsafe.Add(a, uint32(P)+8))
		co = eh
		aE = kL
		goto i
	}
cV:
	hf = 0
	ei = eh & 1
	if ei != 0 {
		co = ei
		aE = hf
		goto i
	}
	ej = ei
	ek = hf
	goto a4
a5:
	hg = 1
	m.StepsLeft = b - 1
	kN = Fn1596(m, P, hg)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == hg {
		n = i
		o = aD
		p = P
		q = h
		r = ej
		s = ek
		t = aB
		u = aC
		v = g
		x = l
		w = 3
		goto b
	}
	hh = kN
	goto a6
a7:
	aF = g + 12
	aG = g + 8
	goto a8
a9:
	m.StepsLeft = b - 1
	kR = Fn2732(m, aE, aF, aG)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		n = i
		o = aD
		p = aF
		q = h
		r = aG
		s = aE
		t = aB
		u = aC
		v = g
		x = l
		w = 4
		goto b
	}
	Y = kR
	goto ba
bb:
	switch Y {
	case 0:
	case 1:
		dK = aD
		dL = h
		dM = Y
		dN = g
		goto j
	default:
		f = aD
		c = h
		d = Y
		e = g
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+144))
	cp = kU
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1590(m, cp)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		n = i
		o = cp
		p = aF
		q = h
		r = aG
		s = Y
		t = aB
		u = aC
		v = g
		x = l
		w = 5
		goto b
	}
	goto be
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(i)+148))
	cq = kY
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1590(m, cq)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		n = i
		o = cq
		p = aF
		q = h
		r = aG
		s = Y
		t = aB
		u = aC
		v = g
		x = l
		w = 6
		goto b
	}
	goto bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = k3
	hi = 0
	f = hi
	c = h
	d = hi
	e = g
	goto a
bk:
	ar = cr
	bq = cs
	gq = ct
	W = cu + 1
	gr = cv
	gs = cw
	goto ap
bm:
	mD = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ij = int64(1) << (uint(mD) % 64)
	cx = base.B2i32(ij&1125899907104772 == 0)
	dO = ij
	goto bn
bo:
	hk = k6
	goto bp
bq:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(k == 7) != 0 {
		goto cW
	}
cX:
	k9 = m.G1
	if k9 != 0 {
		goto cY
	}
	mE = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ik = int64(1) << (uint(mE) % 64)
cZ:
	eU = ik
	goto br
cW:
	m.StepsLeft = b - 1
	Fn1755(m, D, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		n = i
		o = cx
		p = D
		q = h
		r = el
		s = em
		t = en
		u = eo
		v = g
		x = dO
		w = 7
		goto b
	}
	goto cX
cY:
	ik = dO
	goto cZ
bs:
	if eU&1347440720 == 0 {
		goto c0
	}
	il = 0
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if ep&36 != 0 {
		goto c1
	}
	if ep&8 != 0 {
		goto c2
	}
	if ep&18 == 0 {
		eV = il
		goto x
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if lb == 0 {
		eV = il
		goto x
	}
	m.StepsLeft = b - 1
	mG = Fn1594(m, D)
	a = m.M
	b = m.StepsLeft
	eV = mG
x:
	Z = base.I32_wrap_i64(eV)
f:
	if 0 <= Z {
		goto c3
	}
	hm = 10
c4:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hm
	f = 0
	c = h
	d = 0
	e = g
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 10
	f = 1
	c = h
	d = 0
	e = g
	goto a
c1:
	mF = *(*int64)(unsafe.Add(a, uint32(D)))
	Z = base.I32_wrap_i64(mF)
	goto f
c2:
	e9 = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(e9, float64(-9.223372036854775e+18)) != 0 {
		goto c5
	}
	if base.F64_gt(e9, float64(9.223372036854775e+18)) != 0 {
		goto c6
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
	goto f
c5:
	Z = 0
	goto f
c6:
	Z = -1
	goto f
c3:
	if uint32(Z) <= 100 {
		goto c7
	}
	hl = 0
c8:
	hm = hl
	goto c4
c7:
	hl = Z
	goto c8
bt:
	i = cy
	ap = cz
	bn = cA
	h = cB
	ge = cC
	V = cD + 1
	gf = cE
	gg = cF
	k = cG
	g = cH
	l = dP
	goto ak
bv:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	in = int64(1) << (uint(base.I64_extend_i32_u(hp)) % 64)
	cJ = base.B2i32(in&1125899907104772 == 0)
	cK = hp
	dQ = in
	goto bw
bx:
	hq = le
	goto by
bz:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(et == 8) != 0 {
		goto c9
	}
da:
	lh = m.G1
	if lh != 0 {
		goto db
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	hs = hr
	io = int64(1) << (uint(base.I64_extend_i32_u(hr)) % 64)
dc:
	bB = hs
	eW = io
	goto bA
c9:
	m.StepsLeft = b - 1
	Fn1755(m, y, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		n = cI
		o = cJ
		p = y
		q = aa
		r = cK
		s = eq
		t = er
		u = es
		v = ab
		x = dQ
		w = 8
		goto b
	}
	goto da
db:
	hs = cK
	io = dQ
	goto dc
bB:
	cL = 0
	eu = 1
	if eW&1347440720 == 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if bB&36 != 0 {
		goto dd
	}
	if bB&8 != 0 {
		goto de
	}
	if bB&18 == 0 {
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if lj == 0 {
		goto g
	}
	lk = m.G0
	ht = 16
	bC = lk - ht
	m.G0 = bC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	m.StepsLeft = b - 1
	lo = Fn1757(m, ll, bC+8, lm, ln)
	a = m.M
	b = m.StepsLeft
	mI = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	m.G0 = bC + ht
	eX = mI
y:
	cM = base.I32_wrap_i64(eX)
	if cM < 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if uint32(cM) <= 1 {
		goto g
	}
	hu = 1999
	if uint32(hu) <= uint32(cM) {
		goto df
	}
	hv = cM
dg:
	hw = hv
dh:
	*(*int32)(unsafe.Add(a, uint32(cI)+132)) = hw
	f = 0
	c = aa
	d = cL
	e = ab
	goto a
g:
	hw = 16
	goto dh
dd:
	mH = *(*int64)(unsafe.Add(a, uint32(y)))
	eX = mH
	goto y
de:
	fa = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(fa, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(fa, float64(9.223372036854775e+18)) != 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	eX = base.I64_trunc_sat_f64_s(fa)
	goto y
df:
	hv = hu
	goto dg
bC:
	bg = cN
	an = cO
	bh = cP
	bi = cQ
	f3 = cR
	U = cS + 1
	f4 = cT
	f5 = cU
	bj = cV
	bk = cW
	bZ = dR
	goto af
bE:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	iq = int64(1) << (uint(base.I64_extend_i32_u(hz)) % 64)
	cY = base.B2i32(iq&1125899907104772 == 0)
	cZ = hz
	dS = iq
	goto bF
bG:
	hA = lr
	goto bH
bI:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(ey == 9) != 0 {
		goto di
	}
dj:
	lu = m.G1
	if lu != 0 {
		goto dk
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	hC = hB
	ir = int64(1) << (uint(base.I64_extend_i32_u(hB)) % 64)
dl:
	bD = hC
	eY = ir
	goto bJ
di:
	m.StepsLeft = b - 1
	Fn1755(m, z, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		n = cX
		o = cY
		p = z
		q = G
		r = cZ
		s = ev
		t = ew
		u = ex
		v = H
		x = dS
		w = 9
		goto b
	}
	goto dj
dk:
	hC = cZ
	ir = dS
	goto dl
bK:
	aH = 0
	bE = 1
	if eY&1347440720 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	if bD&36 != 0 {
		goto dm
	}
	if bD&8 != 0 {
		goto dn
	}
	if bD&18 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if lw == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lx = m.G0
	hD = 16
	bF = lx - hD
	m.G0 = bF
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	m.StepsLeft = b - 1
	lB = Fn1757(m, ly, bF+8, lz, lA)
	a = m.M
	b = m.StepsLeft
	mK = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	m.G0 = bF + hD
	eZ = mK
z:
	hE = base.I32_wrap_i64(eZ)
	if uint32(hE-17) < 4294967281 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+136)) = hE
	f = 0
	c = G
	d = aH
	e = H
	goto a
dm:
	mJ = *(*int64)(unsafe.Add(a, uint32(z)))
	eZ = mJ
	goto z
dn:
	iC = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_gt(base.F64_abs(iC), float64(9.223372036854775e+18)) != 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	eZ = base.I64_trunc_sat_f64_s(iC)
	goto z
bL:
	a9 = c0
	al = c1
	ba = c2
	bb = c3
	fS = c4
	T = c5 + 1
	fT = c6
	fU = c7
	bc = c8
	bd = c9
	bY = dT
	goto aa
bN:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	it = int64(1) << (uint(base.I64_extend_i32_u(hH)) % 64)
	dc = base.B2i32(it&1125899907104772 == 0)
	dd = hH
	dU = it
	goto bO
bP:
	hI = lE
	goto bQ
bR:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(db == 10) != 0 {
		goto do
	}
dp:
	lH = m.G1
	if lH != 0 {
		goto dq
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	hK = hJ
	iu = int64(1) << (uint(base.I64_extend_i32_u(hJ)) % 64)
dr:
	aI = hK
	e0 = iu
	goto bS
do:
	m.StepsLeft = b - 1
	Fn1755(m, A, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		n = bG
		o = dc
		p = A
		q = ac
		r = dd
		s = ez
		t = eA
		u = da
		v = ad
		x = dU
		w = 10
		goto b
	}
	goto dp
dq:
	hK = dd
	iu = dU
	goto dr
bT:
	de = 0
	eB = 1
	iv = e0 & 1347440720
	if iv == 0 {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if aI&36 != 0 {
		goto ds
	}
	if aI&8 != 0 {
		goto dt
	}
	eC = 0
	if aI&18 == eC {
		df = eC
		goto m
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lJ == 0 {
		df = eC
		goto m
	}
	lK = m.G0
	hN = 16
	bH = lK - hN
	m.G0 = bH
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 0
	lL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	m.StepsLeft = b - 1
	lO = Fn1757(m, lL, bH+8, lM, lN)
	a = m.M
	b = m.StepsLeft
	mM = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	m.G0 = bH + hN
	e1 = mM
A:
	eD = base.I32_wrap_i64(e1)
	if 64 < uint32(eD) {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if eD == 1 {
		goto du
	}
	hO = eD
dv:
	df = hO
m:
	*(*int32)(unsafe.Add(a, uint32(bG)+128)) = df
	f = 0
	c = ac
	d = de
	e = ad
	goto a
ds:
	mL = *(*int64)(unsafe.Add(a, uint32(A)))
	e1 = mL
	goto A
dt:
	hL = 0
	fb = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(fb, float64(-9.223372036854775e+18)) != 0 {
		df = hL
		goto m
	}
	hM = base.F64_gt(fb, float64(9.223372036854775e+18))
	if hM != 0 {
		bI = bG
		aJ = eB
		bJ = hM
		aK = ac
		bK = aI
		bL = de
		bM = hL
		bN = da
		bO = db
		aL = ad
		b0 = iv
		goto c
	}
	e1 = base.I64_trunc_sat_f64_s(fb)
	goto A
du:
	hO = 4
	goto dv
bU:
	f = aJ
	c = aK
	d = 0
	e = aL
	goto a
bV:
	a2 = dg
	aj = dh
	a3 = di
	a4 = dj
	fH = dk
	S = dl + 1
	fI = dm
	fJ = dn
	a5 = do
	a6 = dp
	bX = dV
	goto V
bX:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	ix = int64(1) << (uint(base.I64_extend_i32_u(hR)) % 64)
	dr = base.B2i32(ix&1125899907104772 == 0)
	ds = hR
	dW = ix
	goto bY
bZ:
	hS = lS
	goto b0
b1:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(eH == 11) != 0 {
		goto dw
	}
dx:
	lV = m.G1
	if lV != 0 {
		goto dy
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	hU = hT
	iy = int64(1) << (uint(base.I64_extend_i32_u(hT)) % 64)
dz:
	bP = hU
	e2 = iy
	goto b2
dw:
	m.StepsLeft = b - 1
	Fn1755(m, B, 0)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		n = dq
		o = dr
		p = B
		q = I
		r = ds
		s = eE
		t = eF
		u = eG
		v = J
		x = dW
		w = 11
		goto b
	}
	goto dx
dy:
	hU = ds
	iy = dW
	goto dz
b3:
	aM = 0
	bQ = 1
	if e2&1347440720 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	if bP&36 != 0 {
		goto dA
	}
	if bP&8 != 0 {
		goto dB
	}
	if bP&18 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if lX == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lY = m.G0
	hV = 16
	bR = lY - hV
	m.G0 = bR
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	m.StepsLeft = b - 1
	l6 = Fn1757(m, lZ, bR+8, l4, l5)
	a = m.M
	b = m.StepsLeft
	mO = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	m.G0 = bR + hV
	e3 = mO
B:
	hW = base.I32_wrap_i64(e3)
	if hW <= 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+140)) = hW
	f = 0
	c = I
	d = aM
	e = J
	goto a
dA:
	mN = *(*int64)(unsafe.Add(a, uint32(B)))
	e3 = mN
	goto B
dB:
	iD = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_gt(base.F64_abs(iD), float64(9.223372036854775e+18)) != 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	e3 = base.I64_trunc_sat_f64_s(iD)
	goto B
b4:
	aV = dt
	ah = du
	aW = dv
	aX = dw
	fw = dx
	R = dy + 1
	fx = dz
	fy = dA
	aY = dB
	aZ = dC
	bW = dX
	goto Q
b6:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	iA = int64(1) << (uint(base.I64_extend_i32_u(hZ)) % 64)
	dE = base.B2i32(iA&1125899907104772 == 0)
	dF = hZ
	dY = iA
	goto b7
b8:
	h0 = l9
	goto b9
ca:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(eL == 12) != 0 {
		goto dC
	}
dD:
	mc = m.G1
	if mc != 0 {
		goto dE
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	h2 = h1
	iB = int64(1) << (uint(base.I64_extend_i32_u(h1)) % 64)
dF:
	bS = h2
	e4 = iB
	goto cb
dC:
	m.StepsLeft = b - 1
	Fn1755(m, C, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		n = dD
		o = dE
		p = C
		q = K
		r = dF
		s = eI
		t = eJ
		u = eK
		v = L
		x = dY
		w = 12
		goto b
	}
	goto dD
dE:
	h2 = dF
	iB = dY
	goto dF
cc:
	aN = 0
	bT = 1
	if e4&1347440720 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	if bS&36 != 0 {
		goto dG
	}
	if bS&8 != 0 {
		goto dH
	}
	if bS&18 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if me == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	mf = m.G0
	h3 = 16
	bU = mf - h3
	m.G0 = bU
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	m.StepsLeft = b - 1
	mj = Fn1757(m, mg, bU+8, mh, mi)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	m.G0 = bU + h3
	e5 = mQ
C:
	h4 = base.I32_wrap_i64(e5)
	if uint32(h4-65537) < 4294901791 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+124)) = h4
	f = 0
	c = K
	d = aN
	e = L
	goto a
dG:
	mP = *(*int64)(unsafe.Add(a, uint32(C)))
	e5 = mP
	goto C
dH:
	iE = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_gt(base.F64_abs(iE), float64(9.223372036854775e+18)) != 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	e5 = base.I64_trunc_sat_f64_s(iE)
	goto C
cd:
	aO = eM
	af = dG
	aP = eN
	aQ = dH
	fl = eO
	Q = dI + 1
	fm = eP
	fn = eQ
	aR = eR
	aS = dJ
	bV = e6
	goto L
ce:
	h5 = 1
	h6 = 0
	goto cf
ci:
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7
	goto cj
ck:
	m.G0 = ic + 16
	m.StepsLeft = b
	return ib
}
func Fn3814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, iD, iE, iF, iG, iH, P, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, iS, B, e, u, aS, aT, aU, fR, aV, fS, aD, as, iT, iU, iV int32
	var iW, iX, iY, iZ, f, i0, i1, fT, bH, c, i2, fU, fV, i3, fW, dV int32
	var K, bI, at, dW, i4, aW, fX, dX, dY, dZ, i5, fY, i6, i7, fZ, f0 int32
	var i8, bJ, d0, i9, f1, bK, ja, d1, aE, A, x, jb, aX, f2, d2, d3 int32
	var d4, jc, f3, jd, je, f4, f5, jf, jg, f6, jh, E, ji, aY, f7, d5 int32
	var d6, d7, jj, jk, jl, f8, L, jm, jn, f9, jo, bL, G, jp, jq, ga int32
	var jr, aZ, gb, d8, js, d9, jt, ju, jv, jw, jx, bM, jy, jz, jA, jB int32
	var aF, au, gc, gd, jC, jD, jE, jF, jG, jH, jI, a0, jJ, jK, ge, Q int32
	var bN, jL, gf, jM, gg, jN, jO, ea, jP, Y, jQ, a1, jR, jS, jT, jU int32
	var gh, jV, eb, jW, a2, jX, bO, bP, jY, jZ, j0, j1, j2, bQ, j3, gi int32
	var j4, j5, gj, ec, j6, bR, bS, bT, bU, j7, j8, j9, ka, kb, kc, bV int32
	var kd, ke, kf, gk, kg, ed, kh, ee, ki, kj, kk, ef, kl, eg, km, kn int32
	var ko, eh, kp, bW, kq, bX, kr, ks, kt, ku, kv, kw, bY, kx, ky, kz int32
	var kA, bZ, ei, ej, ek, kB, kC, kD, kE, kF, kG, kH, kI, gl, gm, kJ int32
	var kK, gn, kL, kM, kN, kO, kP, kQ, kR, b0, kS, kT, kU, gp, kV, gq int32
	var aG, kW, kX, kY, D, kZ, b1, k0, k1, b2, k2, gr, k3, k4, k5, k6 int32
	var k7, el, k8, k9, la, a3, em, gs, lb, lc, ld, le, lf, lg, lh, gt int32
	var li, a4, lj, gu, gv, lk, ll, b3, lm, gw, ln, lo, b4, lp, lq, lr int32
	var ls, lt, lu, en, lv, lw, lx, eo, ly, b5, lz, lA, gx, gy, lB, lC int32
	var gz, gA, lD, lE, b6, lF, gB, lG, lH, lI, lJ, lK, ep, lL, lM, lN int32
	var a5, eq, gC, lO, lP, lQ, lR, lS, lT, lU, gD, lV, a6, lW, gE, gF int32
	var lX, lY, b7, lZ, gG, l3, l4, b8, l5, l6, l7, l8, l9, ma, er, mb int32
	var mc, md, es, me, b9, mf, mg, mh, et, aH, mi, ca, mj, mk, ml, mm int32
	var mn, mo, cb, mp, mq, mr, ms, cc, eu, ev, ew, mt, mu, mv, mw, mx int32
	var my, mz, mA, gH, gI, mB, mC, gJ, mD, mE, mF, mG, mH, mI, mJ, cd int32
	var mK, mL, mM, gK, mN, av, mO, ex, gL, gM, gN, aI, aJ, mP, mQ, ey int32
	var mR, mS, mT, mU, mV, gO, mW, mX, ce, gP, mY, mZ, m0, m1, m2, m3 int32
	var m4, gQ, m5, m6, ez, m7, gR, m8, m9, gS, na, nb, nc, nd, ne, nf int32
	var ng, gT, nh, ni, nj, gU, nk, eA, nl, a7, a8, a9, ba, bb, bc, bd int32
	var nm, nn, no, eB, eC, eD, eE, eF, eG, eH, np, nq, cf, nr, ns, nt int32
	var gV, eI, eJ, cg, eK, eL, eM, eN, nu, nv, ch, nw, nx, ny, v, ci int32
	var F, w, d, J, t, ai, nz, cj, nA, nB, gW, nC, be, gX, eO, nD int32
	var nE, nF, eP, nG, eQ, nH, nI, nJ, eR, nK, eS, nL, nM, nN, eT, nO int32
	var ck, nP, cl, nQ, nR, nS, nT, nU, nV, cm, nW, nX, nY, nZ, cn, eU int32
	var eV, eW, n0, n1, n2, n3, n4, n5, n6, n7, gY, gZ, n8, n9, g0, oa int32
	var ob, oc, od, oe, of, og, co, oh, oi, oj, g1, ok, g2, N, ol, cp int32
	var om, on, g3, oo, bf, g4, cq, op, eX, oq, or, os, ot, ou, cr, ov int32
	var ow, ox, oy, aK, aw, g5, g6, oz, oA, oB, oC, oD, oE, oF, bg, oG int32
	var oH, g7, R, cs, oI, g8, oJ, g9, oK, oL, eY, oM, Z, oN, bh, oO int32
	var oP, oQ, oR, ha, oS, eZ, oT, bi, oU, ct, cu, oV, oW, oX, oY, oZ int32
	var cv, o0, hb, o1, o2, hc, e0, o3, cw, cx, cy, cz, o4, o5, o6, o7 int32
	var o8, o9, cA, pa, pb, pc, hd, pd, e1, pe, cB, cC, pf, pg, ph, e2 int32
	var pi, cD, cE, pj, pk, pl, e3, pm, aL, bj, pn, cF, po, pp, pq, pr int32
	var ps, pt, cG, pu, pv, pw, px, cH, e4, e5, e6, py, pz, pA, pB, pC int32
	var pD, pE, pF, he, hf, pG, pH, hg, pI, pJ, pK, pL, pM, pN, pO, cI int32
	var pP, pQ, pR, hh, pS, hi, bk, C, bl, pT, pU, hj, hk, e7, y, z int32
	var pV, cJ, e8, e9, pW, pX, pY, hl, pZ, p0, fa, p1, bm, H, p2, hm int32
	var p3, p4, p5, cK, p6, p7, cL, p8, p9, hn, qa, bn, ho, bo, qb, fb int32
	var qc, qd, qe, qf, qg, cM, qh, qi, qj, qk, aM, ax, hp, hq, ql, qm int32
	var qn, qo, qp, qq, qr, bp, qs, qt, hr, S, cN, qu, hs, qv, ht, qw int32
	var qx, fc, qy, aa, qz, bq, qA, qB, qC, qD, hu, qE, fd, qF, br, qG int32
	var cO, cP, qH, qI, qJ, qK, qL, cQ, qM, hv, qN, qO, hw, fe, qP, cR int32
	var cS, cT, cU, qQ, qR, qS, qT, qU, qV, cV, qW, qX, qY, hx, qZ, cW int32
	var q0, bs, cX, q1, q2, q3, cY, q4, bt, cZ, q5, q6, q7, c0, q8, c1 int32
	var aN, q9, aO, ra, rb, rc, rd, re, rf, c2, rg, rh, ri, rj, c3, ff int32
	var fg, fh, rk, rl, rm, rn, ro, rp, rq, rr, hy, hz, rs, rt, hA, ru int32
	var rv, rw, rx, ry, rz, rA, c4, rB, rC, rD, hB, rE, c5, rF, fi, bu int32
	var rG, hC, fj, rH, fk, rI, rJ, rK, rL, rM, c6, rN, rO, rP, rQ, aP int32
	var ay, hD, hE, rR, rS, rT, rU, rV, rW, rX, bv, rY, rZ, hF, T, c7 int32
	var r0, hG, r1, hH, r2, r3, fl, r4, ab, r5, bw, r6, r7, r8, r9, hI int32
	var sa, fm, sb, bx, sc, c8, c9, sd, se, sf, sg, sh, da, si, hJ, sj int32
	var sk, hK, fn, sl, db, dc, dd, de, sm, sn, so, sp, sq, sr, df, ss int32
	var st, su, hL, sv, hM, az, I, O, sw, hN, dg, ac, sx, sy, hO, hP int32
	var hQ, fo, fp, sz, sA, sB, hR, dh, aA, sC, sD, sE, fq, sF, fr, di int32
	var ad, sG, sH, sI, sJ, hS, U, sK, hT, dj, sL, hU, sM, sN, sO, sP int32
	var sQ, hV, sR, sS, dk, hW, sT, sU, sV, sW, sX, sY, sZ, hX, s0, s1 int32
	var fs, s2, hY, s3, s4, hZ, s5, s6, s7, s8, s9, ta, tb, h0, tc, td int32
	var te, h1, tf, aj, tg, th, ti, dl, tj, ft, tk, tl, tm, tn, to, dm int32
	var tp, tq, tr, ts, aQ, aB, h2, h3, tt, tu, tv, tw, tx, ty, tz, by int32
	var tA, tB, h4, V, dn, tC, h5, tD, h6, tE, tF, fu, tG, ae, tH, bz int32
	var tI, tJ, tK, tL, h7, tM, fv, tN, bA, tO, do, dp, tP, tQ, tR, tS int32
	var tT, dq, tU, h8, tV, tW, h9, fw, tX, dr, ds, dt, du, tY, tZ, t0 int32
	var t1, t2, t3, dv, t4, t5, t6, ia, t7, fx, t8, t9, dw, ib, dx, bB int32
	var dy, ua, fy, ub, uc, ud, ue, uf, dz, ug, uh, ui, uj, aR, aC, ic int32
	var id, uk, ul, um, un, uo, up, uq, bC, ur, us, ie, W, dA, ut, ig int32
	var uu, ih, uv, uw, fz, ux, af, uy, bD, uz, uA, uB, uC, ii, uD, fA int32
	var uE, bE, uF, dB, dC, uG, uH, uI, uJ, uK, dD, uL, ij, uM, uN, ik int32
	var fB, uO, dE, dF, dG, dH, uP, uQ, uR, uS, uT, uU, dI, uV, uW, uX int32
	var il, uY, bF, uZ, u0, u1, fC, u2, fD, im, in, io, ip, u3, iq, ak int32
	var al, am, ah, an, ao, ap, aq, ar, u4, fE, fF, dJ, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, u5, u6, u7, bG, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, u8, fP, u9, va, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, vb, vc, fQ, vd, ve, vf, g, h, i, j, k, l int32
	var n, o, p, q, r, s, vg, vh, vi, vj, vk, vl, X, vm, vn, vo int32
	ag = 0
	iD = m.G1
	if iD == 2 {
		goto ab
	}
	B = l0
	e = l1
	u = l2
	aS = ag
	aT = ag
	aU = ag
	fR = ag
	aV = ag
	fS = ag
	aD = ag
	as = ag
ac:
	iT = m.G1
	if iT == 2 {
		goto ad
	}
	f = ag
ae:
	i0 = m.G1
	if i0 == 0 {
		goto af
	}
	bH = fR
	c = fS
ag:
	i2 = m.G1
	if i2 == 0 {
		goto ah
	}
	K = aS
	bI = aU
	at = bH
	dW = aV
ai:
	i4 = m.G1
	if i4 == 0 {
		goto aj
	}
	dY = aT
	dZ = dW
ak:
	i5 = m.G1
	fY = 0
	if base.B2i32(i5 == fY)|base.B2i32(f == fY) != 0 {
		goto al
	}
am:
	i7 = m.G1
	if i7 == 0 {
		goto an
	}
	fZ = dY
	f0 = dZ
ao:
	i8 = m.G1
	if i8 == 0 {
		goto ap
	}
	d1 = fZ
	aE = bI
	A = f0
	x = aD
aq:
	jb = m.G1
	if jb == 0 {
		goto ar
	}
	d3 = d1
	d4 = as
as:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 1) != 0 {
		goto at
	}
au:
	je = m.G1
	if je == 0 {
		goto av
	}
	f4 = d3
	f5 = d4
aw:
	jf = m.G1
	if jf == 0 {
		goto ax
	}
	E = f4
ay:
	ji = m.G1
	if ji == 0 {
		goto az
	}
	d6 = at
	d7 = f5
aA:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
aC:
	jl = m.G1
	if jl == 0 {
		goto aD
	}
	f8 = d6
	L = d7
aE:
	jm = m.G1
	if jm == 0 {
		goto aF
	}
	bL = aE
	G = f8
aG:
	jp = m.G1
	if jp == 0 {
		goto aH
	}
	d8 = bL
aI:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(f == 3) != 0 {
		goto aJ
	}
	ed = d8
aK:
	kh = m.G1
	if kh == 0 {
		aG = ed
		goto k
	}
	ee = ed
aL:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 4) != 0 {
		goto aM
	}
	ef = ee
aN:
	kl = m.G1
	if kl == 0 {
		aG = ef
		goto k
	}
	eg = ef
aO:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(f == 5) != 0 {
		goto aP
	}
	eh = eg
aQ:
	kp = m.G1
	if kp == 0 {
		aG = eh
		goto k
	}
	bW = eh
l:
	kq = m.G1
	if kq != 0 {
		goto aR
	}
	bX = c + 12
aS:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 6) != 0 {
		goto aT
	}
	gq = bX
aU:
	aG = gq
k:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(f == 7) != 0 {
		goto aV
	}
	D = aG
aW:
	kZ = m.G1
	if kZ != 0 {
		goto aX
	}
	b1 = base.B2i32(D&1 == 0)
aY:
	k0 = m.G1
	if k0 == 0 {
		goto aZ
	}
	b2 = b1
a0:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 8) != 0 {
		goto a1
	}
	b5 = b2
a2:
	lz = m.G1
	if lz == 0 {
		goto a3
	}
	gy = b5
a4:
	lB = m.G1
	if lB == 0 {
		goto a5
	}
	b6 = gy
a6:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(f == 9) != 0 {
		goto a7
	}
	b9 = b6
a8:
	mf = m.G1
	if mf == 0 {
		goto a9
	}
	aH = b9
c:
	mi = m.G1
	if mi == 0 {
		goto ba
	}
	ca = aH
bb:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
	av = ca
bd:
	mO = m.G1
	if mO == 0 {
		goto be
	}
	gM = av
	gN = L
bf:
	aI = gM
	aJ = gN
D:
	mP = m.G1
	if mP|B == 0 {
		goto bg
	}
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(f == 11) != 0 {
		goto bh
	}
	eA = E
bi:
	nl = m.G1
	if nl == 0 {
		ak = B
		al = u
		am = aI
		ah = eA
		an = D
		ao = G
		ap = A
		aq = x
		ar = aJ
		goto b
	}
	a7 = aI
	a8 = eA
	a9 = D
	ba = G
	bb = A
	bc = x
	bd = aJ
m:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(f == 12) != 0 {
		goto bj
	}
bk:
	no = m.G1
	if no == 0 {
		goto bl
	}
	eB = a7
	eC = a8
	eD = a9
	eE = ba
	eF = bb
	eG = bc
	eH = bd
bm:
	np = m.G1
	if np == 0 {
		goto bn
	}
	cf = B
bo:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(f == 13) != 0 {
		goto bp
	}
bq:
	nt = m.G1
	if nt == 0 {
		goto br
	}
	gV = cf
	eI = eB
	eJ = eC
	cg = eD
	eK = eE
	eL = eF
	eM = eG
	eN = eH
bs:
	nu = m.G1
	if nu == 0 {
		goto bt
	}
	ch = gV
bu:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(f == 14) != 0 {
		goto bv
	}
bw:
	ny = m.G1
	if ny == 0 {
		goto bx
	}
	v = ch
	ci = eI
	F = eJ
	w = cg
	d = eK
	J = eL
	t = eM
	ai = eN
n:
	nz = m.G1
	if nz == 0 {
		goto by
	}
	cj = ci
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	eO = cj
bB:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(f == 15) != 0 {
		goto bC
	}
	eP = eO
bD:
	nG = m.G1
	if nG == 0 {
		N = eP
		goto o
	}
	eQ = eP
bE:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(f == 16) != 0 {
		goto bF
	}
	eR = eQ
bG:
	nK = m.G1
	if nK == 0 {
		N = eR
		goto o
	}
	eS = eR
bH:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 17) != 0 {
		goto bI
	}
	eT = eS
bJ:
	nO = m.G1
	if nO == 0 {
		N = eT
		goto o
	}
	ck = eT
p:
	nP = m.G1
	if nP != 0 {
		goto bK
	}
	cl = c + 12
bL:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 18) != 0 {
		goto bM
	}
	g2 = cl
bN:
	N = g2
o:
	ol = m.G1
	if ol == 0 {
		goto bO
	}
	cp = ai
bP:
	om = m.G1
	if om == 0 {
		goto bQ
	}
	cq = cp
bR:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(f == 19) != 0 {
		goto bS
	}
	e1 = F
bT:
	pe = m.G1
	if pe == 0 {
		bk = N
		C = e1
		bl = cq
		goto q
	}
	cB = e1
	cC = cq
bU:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(f == 20) != 0 {
		goto bV
	}
	e2 = cB
bW:
	pi = m.G1
	if pi == 0 {
		bk = N
		C = e2
		bl = cC
		goto q
	}
	cD = e2
	cE = cC
bX:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(f == 21) != 0 {
		goto bY
	}
	e3 = cD
bZ:
	pm = m.G1
	if pm == 0 {
		bk = N
		C = e3
		bl = cE
		goto q
	}
	aL = e3
	bj = cE
r:
	pn = m.G1
	if pn != 0 {
		goto b0
	}
	cF = c + 12
b1:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(f == 22) != 0 {
		goto b2
	}
	hi = aL
b3:
	bk = cF
	C = hi
	bl = bj
q:
	pT = m.G1
	if pT == 0 {
		goto b4
	}
	e7 = u
	y = bk
	z = bl
b5:
	pV = m.G1
	if pV == 0 {
		goto b6
	}
	e9 = e7
b7:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(f == 23) != 0 {
		goto b8
	}
b9:
	pY = m.G1
	if pY == 0 {
		goto ca
	}
	hl = e9
cb:
	pZ = m.G1
	if pZ == 0 {
		goto cc
	}
	bm = hl
	H = J
cd:
	p2 = m.G1
	if bm != 0 {
		goto ce
	}
	hm = 1
cf:
	if hm == 0 {
		fi = bm
		bu = C
		goto E
	}
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(f == 24) != 0 {
		goto cg
	}
	cK = bm
ch:
	p6 = m.G1
	if p6 == 0 {
		goto ci
	}
	cL = cK
cj:
	p8 = m.G1
	if p8 == 0 {
		goto ck
	}
	bo = cL
cl:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(f == 25) != 0 {
		goto cm
	}
	cW = C
cn:
	q0 = m.G1
	if q0 == 0 {
		goto co
	}
	bs = bo
	cX = cW
cp:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 26) != 0 {
		goto cq
	}
	cY = cX
cr:
	q4 = m.G1
	if q4 == 0 {
		goto cs
	}
	bt = bs
	cZ = cY
ct:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(f == 27) != 0 {
		goto cu
	}
	c0 = cZ
cv:
	q8 = m.G1
	if q8 == 0 {
		goto cw
	}
	c1 = bt
	aN = c0
s:
	q9 = m.G1
	if q9 != 0 {
		goto cx
	}
	aO = c + 12
cy:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(f == 28) != 0 {
		goto cz
	}
	c5 = aN
cA:
	rF = m.G1
	if rF == 0 {
		goto cB
	}
	fi = aO
	bu = c5
E:
	rG = m.G1
	if rG == 0 {
		goto cC
	}
	fj = fi
cD:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(f == 29) != 0 {
		goto cE
	}
	hM = w
cF:
	az = fj
	I = bu
	O = hM
d:
	sw = m.G1
	if sw == 0 {
		goto cG
	}
	dg = v
	ac = az
cH:
	sx = m.G1
	if sx == 0 {
		goto cI
	}
	fp = dg
cJ:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(f == 30) != 0 {
		goto cK
	}
	hR = ac
cL:
	dh = fp
	aA = hR
F:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(f == 31) != 0 {
		goto cM
	}
	fq = dh
cN:
	sF = m.G1
	if sF == 0 {
		goto cO
	}
	di = fq
	ad = H
cP:
	sG = m.G1
	if sG|di == 0 {
		U = ad >> 1
		goto cQ
	}
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(f == 32) != 0 {
		goto cR
	}
	hS = aA
cS:
	U = hS
cQ:
	sK = m.G1
	if sK == 0 {
		goto cT
	}
	dj = di
cU:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(f == 33) != 0 {
		goto cV
	}
	aj = O
cW:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(f == 34) != 0 {
		goto cX
	}
	dl = dj
cY:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(f == 35) != 0 {
		goto cZ
	}
	fx = ad
c0:
	t8 = m.G1
	t9 = m.G1
	if t9 != 0 {
		goto c1
	}
	dw = base.B2i32(U == 0)
c2:
	if dw != 0 {
		goto c3
	}
	ib = 1
c4:
	if ib != 0 {
		goto c5
	}
	in = dw
	io = U
	ip = fx
c6:
	u3 = m.G1
	if u3 != 0 {
		goto c7
	}
	iq = aj
c8:
	ak = in
	al = io
	am = y
	ah = iq
	an = aj
	ao = d
	ap = ip
	aq = t
	ar = z
b:
	u4 = m.G1
	if u4 == 0 {
		goto c9
	}
	fE = ak
	fF = e
	dJ = al
	fG = am
	fH = ah
	fI = an
	fJ = f
	fK = ao
	fL = ap
	fM = c
	fN = aq
	fO = ar
da:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(fJ == 38) != 0 {
		goto db
	}
dc:
	u7 = m.G1
	if u7 == 0 {
		goto dd
	}
	bG = fE
	dK = fF
	dL = dJ
	dM = fG
	dN = fH
	dO = fI
	dP = fJ
	dQ = fK
	dR = fL
	dS = fM
	dT = fN
	dU = fO
G:
	u8 = m.G1
	if base.B2i32(u8 == 0)|base.B2i32(dP == 39) != 0 {
		goto de
	}
df:
	va = m.G1
	if va == 0 {
		goto dg
	}
	ir = bG
	is = dK
	it = dL
	iu = dM
	iv = dN
	iw = dO
	ix = dP
	iy = dQ
	iz = dR
	iA = dS
	iB = dT
	iC = dU
dh:
	vb = m.G1
	if vb == 0 {
		goto di
	}
	fQ = ir
dj:
	vd = m.G1
	if base.B2i32(vd == 0)|base.B2i32(ix == 40) != 0 {
		goto dk
	}
dl:
	vf = m.G1
	if vf == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 44
	iH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(P)))
	iJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(P)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(P)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(P)+24))
	iO = *(*int32)(unsafe.Add(a, uint32(P)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(P)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(P)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(P)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	B = iI
	e = iS
	u = iJ
	aS = iK
	aT = iL
	aU = iM
	fR = iN
	aV = iO
	fS = iP
	aD = iQ
	as = iR
	goto ac
a:
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = s
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk + 4
	vl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = r
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo + 44
	m.StepsLeft = b
	return 0
ad:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	f = iZ
	goto ae
af:
	i1 = m.G0
	fT = i1 - 16
	m.G0 = fT
	bH = base.B2i32(u == 0)
	c = fT
	goto ag
ah:
	if bH != 0 {
		a7 = aS
		a8 = aT
		a9 = aU
		ba = bH
		bb = aV
		bc = aD
		bd = as
		goto m
	}
	fU = u & 3
	if fU != 0 {
		a7 = aS
		a8 = aT
		a9 = aU
		ba = fU
		bb = aV
		bc = aD
		bd = as
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	i3 = base.B2i32(fV&31 != 12)
	if fV&31 != 12 {
		a7 = aS
		a8 = aT
		a9 = aU
		ba = i3
		bb = aV
		bc = aD
		bd = as
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	dV = fW & -2
	K = dV
	bI = fW
	at = dV
	dW = dV
	goto ai
aj:
	aW = dW
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = base.B2i32(aW == 17957248)
	if aW == 17957248 {
		fZ = fX
		f0 = aW
		goto ao
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aW+52)))
	if dX != 0 {
		aW = dX
		goto dn
	}
	dY = fX
	dZ = dX
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3913(m, K, 17957248)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = B
		h = e
		i = u
		j = K
		k = dY
		l = bI
		n = at
		o = dZ
		p = c
		q = aD
		r = as
		s = 0
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bJ = u + 20
	d0 = bI & 1
	if d0 != 0 {
		goto do
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f1 = i9
dp:
	bK = *(*int32)(unsafe.Add(a, uint32(f1+52)))
	ja = base.B2i32(bK == 2)
	if bK == 2 {
		eB = K
		eC = ja
		eD = d0
		eE = at
		eF = bJ
		eG = bK
		eH = as
		goto bm
	}
	d1 = at
	aE = d0
	A = bJ
	x = bK
	goto aq
do:
	f1 = bJ
	goto dp
ar:
	aX = d1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = base.B2i32(aX == 17957248)
	if aX == 17957248 {
		f4 = aX
		f5 = f2
		goto aw
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if d2 != 0 {
		aX = d2
		goto dq
	}
	d3 = d2
	d4 = f2
	goto as
at:
	m.StepsLeft = b - 1
	Fn3913(m, K, 17957248)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	jd = m.G1
	if jd == f3 {
		g = B
		h = e
		i = u
		j = K
		k = d3
		l = aE
		n = at
		o = A
		p = c
		q = x
		r = d4
		s = f3
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if aE != 0 {
		goto dr
	}
	jg = *(*int32)(unsafe.Add(a, uint32(A)))
	f6 = jg
ds:
	jh = *(*int32)(unsafe.Add(a, uint32(f6+48)))
	E = jh
	goto ay
dr:
	f6 = A
	goto ds
az:
	aY = at
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = base.B2i32(aY == 17957248)
	if aY == 17957248 {
		f8 = aY
		L = f7
		goto aE
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if d5 != 0 {
		aY = d5
		goto dt
	}
	d6 = d5
	d7 = f7
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3913(m, K, 17957248)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = aE
		n = d6
		o = A
		p = c
		q = x
		r = d7
		s = 2
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if aE != 0 {
		goto du
	}
	jn = *(*int32)(unsafe.Add(a, uint32(A)))
	f9 = jn
dv:
	jo = *(*int32)(unsafe.Add(a, uint32(f9+56)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bL = x & 1
	G = jo
	goto aG
du:
	f9 = A
	goto dv
aH:
	if bL != 0 {
		gb = bL
		goto dw
	}
	jq = base.B2i32(x == 0)
	if x == 0 {
		bW = jq
		goto l
	}
	ga = x & 2
	if ga != 0 {
		bW = ga
		goto l
	}
	jr = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = jr&31 - 4
	switch aZ {
	case 0:
		ee = aZ
		goto aL
	default:
		bW = aZ
		goto l
	case 6:
		gb = aZ
	case 11:
		eg = aZ
		goto aO
	}
dw:
	d8 = gb
	goto aI
aJ:
	d9 = 0
	jt = m.G1
	if jt == 2 {
		goto dx
	}
	aF = x
	au = E
	gc = d9
	gd = d9
dy:
	jC = m.G1
	if jC == 2 {
		goto dz
	}
	a0 = d9
dA:
	jJ = m.G1
	if jJ == 0 {
		goto dB
	}
	Q = gc
	bN = gd
dC:
	jL = m.G1
	if bN != 0 {
		goto dD
	}
	gf = 1
dE:
	if gf != 0 {
		goto dF
	}
	Y = aF
dG:
	jQ = m.G1
	if jQ != 0 {
		goto dH
	}
	a1 = base.B2i32(Y == 0)
dI:
	jR = m.G1
	if jR == 0 {
		goto dJ
	}
dK:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a0 == 1) != 0 {
		goto dL
	}
	eb = Y
dM:
	jW = m.G1
	if jW == 0 {
		ec = eb
		goto H
	}
	a2 = eb
t:
	jX = m.G1
	if jX == 0 {
		goto dN
	}
	bO = a2
	bP = au
dO:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(a0 == 2) != 0 {
		goto dP
	}
dQ:
	j0 = m.G1
	if j0 == 0 {
		goto dR
	}
	bQ = bO
dS:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(a0 == 3) != 0 {
		goto dT
	}
	gj = bQ
dU:
	ec = gj
H:
	j6 = m.G1
	if j6 == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kg = m.G1
	if kg == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = d8
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 3
		goto a
	}
	ed = gk
	goto aK
dx:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(bM)))
	jz = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aF = jy
	au = jB
	gc = jz
	gd = jA
	goto dy
e:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = bU
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bR
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bT
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 16
	gk = 0
	goto I
dz:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	a0 = jI
	goto dA
dB:
	jK = m.G0
	ge = jK - 16
	m.G0 = ge
	Q = ge
	bN = base.B2i32(aF&1 == 0)
	goto dC
dD:
	gf = jL
	goto dE
dF:
	jM = m.G1
	gg = 0
	if base.B2i32(jM == gg)|base.B2i32(a0 == gg) != 0 {
		goto dW
	}
	ea = aF
dX:
	jP = m.G1
	if jP == 0 {
		ec = ea
		goto H
	}
	Y = ea
	goto dG
dW:
	m.StepsLeft = b - 1
	jN = Fn5810(m, aF, au)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		bR = aF
		bS = au
		bT = bN
		bU = 0
		goto e
	}
	ea = jN
	goto dX
dH:
	a1 = bN
	goto dI
dJ:
	if a1 != 0 {
		a2 = Y
		goto t
	}
	if Y&2 != 0 {
		a2 = Y
		goto t
	}
	jS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if jS&31 != 10 {
		a2 = Y
		goto t
	}
	goto dK
dL:
	m.StepsLeft = b - 1
	jU = Fn3209(m, Y, au)
	a = m.M
	b = m.StepsLeft
	gh = 1
	jV = m.G1
	if jV == gh {
		bR = Y
		bS = au
		bT = a1
		bU = gh
		goto e
	}
	eb = jU
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = au
	bO = Q + 12
	bP = Q + 8
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5774(m, bO, bP)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		bR = bO
		bS = bP
		bT = a1
		bU = 2
		goto e
	}
	goto dQ
dR:
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bQ = j2
	goto dS
dT:
	gi = 1
	m.StepsLeft = b - 1
	j4 = Fn8516(m, bQ, 45, gi, Q)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == gi {
		bR = bQ
		bS = bP
		bT = a1
		bU = 3
		goto e
	}
	gj = j4
	goto dU
dV:
	m.G0 = Q + 16
	gk = ec
	goto I
aM:
	m.StepsLeft = b - 1
	kj = Fn5782(m, x, E)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = ee
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 4
		goto a
	}
	ef = kj
	goto aN
aP:
	m.StepsLeft = b - 1
	kn = Fn6765(m, x, E)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = eg
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 5
		goto a
	}
	eh = kn
	goto aQ
aR:
	bX = bW
	goto aS
aT:
	ks = m.G1
	if ks == 2 {
		goto dY
	}
	bZ = x
	ei = 45
	ej = 1
	ek = bX
dZ:
	kB = m.G1
	kC = m.G1
	if kC == 2 {
		goto d0
	}
	gl = 0
d1:
	if base.B2i32(kB == 0)|base.B2i32(gl == 0) != 0 {
		goto d2
	}
	gn = bZ
d3:
	kL = m.G1
	if kL == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kV = m.G1
	if kV == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = bX
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 6
		goto a
	}
	gq = gp
	goto aU
dY:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 16
	kw = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(bY)))
	ky = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = kx
	ei = ky
	ej = kz
	ek = kA
	goto dZ
d5:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ek
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 16
	gp = 0
	goto J
d0:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	gl = kI
	goto d1
d2:
	gm = 1
	m.StepsLeft = b - 1
	kJ = Fn8540(m, bZ, ei, ej, ek, gm)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == gm {
		goto d5
	}
	gn = kJ
	goto d3
d4:
	gp = gn
	goto J
aV:
	m.StepsLeft = b - 1
	kX = Fn3842(m, aG, G)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = aG
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 7
		goto a
	}
	D = kX
	goto aW
aX:
	b1 = K
	goto aY
aZ:
	if b1 != 0 {
		gy = b1
		goto a4
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[56]))
	b2 = k1
	goto a0
a1:
	gr = 0
	k3 = m.G1
	if k3 == 2 {
		goto d6
	}
	a3 = b2
	em = 60
	gs = gr
d7:
	lb = m.G1
	if lb == 2 {
		goto d8
	}
	gt = gr
d9:
	li = m.G1
	if li == 0 {
		goto ea
	}
	a4 = gs
eb:
	lj = m.G1
	gu = 0
	if base.B2i32(lj == gu)|base.B2i32(gt == gu) != 0 {
		goto ec
	}
	b3 = a3
ed:
	lm = m.G1
	if lm == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ly = m.G1
	if ly == 1 {
		g = B
		h = e
		i = u
		j = b2
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 8
		goto a
	}
	b5 = eo
	goto a2
d6:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 12
	k7 = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(el)))
	k9 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	la = *(*int32)(unsafe.Add(a, uint32(el)+8))
	a3 = k8
	em = k9
	gs = la
	goto d7
ef:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = gv
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(en))) = a3
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = a4
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 12
	eo = 0
	goto u
d8:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	gt = lh
	goto d9
ea:
	if a3 != 0 {
		a4 = 0
		goto eb
	}
	eo = 1
	goto u
ec:
	gv = 0
	m.StepsLeft = b - 1
	lk = Fn8509(m, a3, em, gv)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		goto ef
	}
	b3 = lk
	goto ed
ee:
	if b3 == 0 {
		b4 = a4
		goto v
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	if gw == 0 {
		b4 = a4
		goto v
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if ln&15 == 7 {
		b4 = a4
		goto v
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = int32(uint32(lo)>>20) & 1
v:
	eo = b4
	goto u
a3:
	lA = base.B2i32(b5 == 0)
	if b5 == 0 {
		aH = lA
		goto c
	}
	gx = base.B2i32(D < 0)
	if D < 0 {
		aI = gx
		aJ = L
		goto D
	}
	v = B
	ci = gx
	F = E
	w = D
	d = G
	J = A
	t = x
	ai = L
	goto n
a5:
	lC = base.B2i32(D == 0)
	if D == 0 {
		aH = lC
		goto c
	}
	gz = D & 2
	if gz != 0 {
		aH = gz
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	lD = base.B2i32(gA&31 != 10)
	if gA&31 != 10 {
		aH = lD
		goto c
	}
	lE = *(*int32)(unsafe.Add(a, _consts[56]))
	b6 = lE
	goto a6
a7:
	gB = 0
	lG = m.G1
	if lG == 2 {
		goto eg
	}
	a5 = b6
	eq = 60
	gC = gB
eh:
	lO = m.G1
	if lO == 2 {
		goto ei
	}
	gD = gB
ej:
	lV = m.G1
	if lV == 0 {
		goto ek
	}
	a6 = gC
el:
	lW = m.G1
	gE = 0
	if base.B2i32(lW == gE)|base.B2i32(gD == gE) != 0 {
		goto em
	}
	b7 = a5
en:
	lZ = m.G1
	if lZ == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	me = m.G1
	if me == 1 {
		g = B
		h = e
		i = u
		j = b6
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 9
		goto a
	}
	b9 = es
	goto a8
eg:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 12
	lK = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(ep)))
	lM = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	a5 = lL
	eq = lM
	gC = lN
	goto eh
ep:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = gF
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(er))) = a5
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = a6
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 12
	es = 0
	goto w
ei:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	gD = lU
	goto ej
ek:
	if a5 != 0 {
		a6 = 0
		goto el
	}
	es = 1
	goto w
em:
	gF = 0
	m.StepsLeft = b - 1
	lX = Fn8509(m, a5, eq, gF)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		goto ep
	}
	b7 = lX
	goto en
eo:
	if b7 == 0 {
		b8 = a6
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	if gG == 0 {
		b8 = a6
		goto x
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if l3&15 == 7 {
		b8 = a6
		goto x
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = int32(uint32(l4)>>20) & 1
x:
	es = b8
	goto w
a9:
	mg = base.B2i32(b9 == 0)
	if b9 == 0 {
		aH = mg
		goto c
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	et = mh & 32
	if et != 0 {
		v = B
		ci = et
		F = E
		w = D
		d = G
		J = A
		t = x
		ai = L
		goto n
	}
	aI = et
	aJ = L
	goto D
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	ca = c + 12
	goto bb
bc:
	mk = m.G1
	if mk == 2 {
		goto eq
	}
	cc = D
	eu = 60
	ev = 1
	ew = ca
er:
	mt = m.G1
	mu = m.G1
	if mu == 2 {
		goto es
	}
	gH = 0
et:
	if base.B2i32(mt == 0)|base.B2i32(gH == 0) != 0 {
		goto eu
	}
	gJ = cc
ev:
	mD = m.G1
	if mD == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mN = m.G1
	if mN == 1 {
		g = B
		h = e
		i = u
		j = ca
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 10
		goto a
	}
	av = gK
	goto bd
eq:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 16
	mo = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(cb)))
	mq = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = mp
	eu = mq
	ev = mr
	ew = ms
	goto er
ex:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = gI
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ew
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 16
	gK = 0
	goto K
es:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	gH = mA
	goto et
eu:
	gI = 0
	m.StepsLeft = b - 1
	mB = Fn8528(m, cc, eu, ev, ew, 10, gI)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		goto ex
	}
	gJ = mB
	goto ev
ew:
	gK = gJ
	goto K
be:
	ex = base.B2i32(av == 10)
	if av == 10 {
		gV = B
		eI = av
		eJ = E
		cg = D
		eK = G
		eL = A
		eM = x
		eN = ex
		goto bs
	}
	gL = base.B2i32(av&-3 == 0)
	if av&-3 == 0 {
		v = B
		ci = gL
		F = E
		w = D
		d = G
		J = A
		t = x
		ai = ex
		goto n
	}
	gM = gL
	gN = ex
	goto bf
bg:
	ak = B
	al = u
	am = aI
	ah = 2
	an = D
	ao = G
	ap = A
	aq = x
	ar = aJ
	goto b
bh:
	ey = 0
	mR = m.G1
	if mR == 2 {
		goto ey
	}
	ce = ey
	gP = ey
ez:
	mY = m.G1
	if mY == 2 {
		goto eA
	}
	gQ = ey
eB:
	m5 = m.G1
	if m5 == 0 {
		goto eC
	}
	ez = gP
eD:
	m7 = m.G1
	gR = 0
	if base.B2i32(m7 == gR)|base.B2i32(gQ == gR) != 0 {
		goto eE
	}
	gS = ce
eF:
	na = m.G1
	if na == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nk = m.G1
	if nk == 1 {
		g = B
		h = e
		i = u
		j = aI
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = aJ
		s = 11
		goto a
	}
	eA = gU
	goto bi
ey:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 8
	mV = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(gO)))
	mX = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	ce = mW
	gP = mX
	goto ez
eH:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = ce
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = ez
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 8
	gU = 0
	goto L
eA:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	gQ = m4
	goto eB
eC:
	m6 = *(*int32)(unsafe.Add(a, _consts[57]))
	ez = m6
	goto eD
eE:
	m.StepsLeft = b - 1
	m8 = Fn2958(m, ez, ce)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		goto eH
	}
	gS = m8
	goto eF
eG:
	gU = gS
	goto L
bj:
	m.StepsLeft = b - 1
	Fn3914(m, u, 16823119)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		g = B
		h = e
		i = u
		j = a7
		k = a8
		l = a9
		n = ba
		o = bb
		p = c
		q = bc
		r = bd
		s = 12
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	nq = *(*int32)(unsafe.Add(a, _consts[58]))
	cf = nq
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3887(m, cf, 16887754, 0)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		g = cf
		h = e
		i = u
		j = eB
		k = eC
		l = eD
		n = eE
		o = eF
		p = c
		q = eG
		r = eH
		s = 13
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	nv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = nv
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3373(m, cg, ch, 16835669)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = ch
		h = e
		i = u
		j = eI
		k = eJ
		l = cg
		n = eK
		o = eL
		p = c
		q = eM
		r = eN
		s = 14
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	cj = d & 1
	goto bz
bA:
	if cj != 0 {
		gX = cj
		goto eI
	}
	nB = base.B2i32(d == 0)
	if d == 0 {
		ck = nB
		goto p
	}
	gW = d & 2
	if gW != 0 {
		ck = gW
		goto p
	}
	nC = *(*int32)(unsafe.Add(a, uint32(d)))
	be = nC&31 - 4
	switch be {
	case 0:
		eQ = be
		goto bE
	default:
		ck = be
		goto p
	case 6:
		gX = be
	case 11:
		eS = be
		goto bH
	}
eI:
	eO = gX
	goto bB
bC:
	m.StepsLeft = b - 1
	nE = Fn5804(m, d, w)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		g = v
		h = e
		i = u
		j = eO
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 15
		goto a
	}
	eP = nE
	goto bD
bF:
	m.StepsLeft = b - 1
	nI = Fn5783(m, d, w)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		g = v
		h = e
		i = u
		j = eQ
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 16
		goto a
	}
	eR = nI
	goto bG
bI:
	m.StepsLeft = b - 1
	nM = Fn6766(m, d, w)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = v
		h = e
		i = u
		j = eS
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 17
		goto a
	}
	eT = nM
	goto bJ
bK:
	cl = ck
	goto bL
bM:
	nR = m.G1
	if nR == 2 {
		goto eJ
	}
	cn = d
	eU = 42
	eV = 1
	eW = cl
eK:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto eL
	}
	gY = 0
eM:
	if base.B2i32(n0 == 0)|base.B2i32(gY == 0) != 0 {
		goto eN
	}
	g0 = cn
eO:
	oa = m.G1
	if oa == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ok = m.G1
	if ok == 1 {
		g = v
		h = e
		i = u
		j = cl
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 18
		goto a
	}
	g2 = g1
	goto bN
eJ:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 16
	nV = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(cm)))
	nX = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = nW
	eU = nX
	eV = nY
	eW = nZ
	goto eK
eQ:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = 0
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cn
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = eW
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 16
	g1 = 0
	goto M
eL:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	gY = n7
	goto eM
eN:
	gZ = 1
	m.StepsLeft = b - 1
	n8 = Fn8540(m, cn, eU, eV, eW, gZ)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == gZ {
		goto eQ
	}
	g0 = n8
	goto eO
eP:
	g1 = g0
	goto M
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	cp = F & 1
	goto bP
bQ:
	if cp != 0 {
		g4 = cp
		goto eR
	}
	on = base.B2i32(F == 0)
	if F == 0 {
		aL = F
		bj = on
		goto r
	}
	g3 = F & 2
	if g3 != 0 {
		aL = F
		bj = g3
		goto r
	}
	oo = *(*int32)(unsafe.Add(a, uint32(F)))
	bf = oo&31 - 4
	switch bf {
	case 0:
		cB = F
		cC = bf
		goto bU
	default:
		aL = F
		bj = bf
		goto r
	case 6:
		g4 = bf
	case 11:
		cD = F
		cE = bf
		goto bX
	}
eR:
	cq = g4
	goto bR
bS:
	eX = 0
	oq = m.G1
	if oq == 2 {
		goto eS
	}
	aK = F
	aw = N
	g5 = eX
	g6 = eX
eT:
	oz = m.G1
	if oz == 2 {
		goto eU
	}
	bg = eX
eV:
	oG = m.G1
	if oG == 0 {
		goto eW
	}
	R = g5
	cs = g6
eX:
	oI = m.G1
	if cs != 0 {
		goto eY
	}
	g8 = 1
eZ:
	if g8 != 0 {
		goto e0
	}
	Z = aK
e1:
	oN = m.G1
	if oN != 0 {
		goto e2
	}
	bh = base.B2i32(Z == 0)
e3:
	oO = m.G1
	if oO == 0 {
		goto e4
	}
e5:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(bg == 1) != 0 {
		goto e6
	}
	eZ = Z
e7:
	oT = m.G1
	if oT == 0 {
		e0 = eZ
		goto N
	}
	bi = eZ
y:
	oU = m.G1
	if oU == 0 {
		goto e8
	}
	ct = bi
	cu = aw
e9:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(bg == 2) != 0 {
		goto fa
	}
fb:
	oX = m.G1
	if oX == 0 {
		goto fc
	}
	cv = ct
fd:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(bg == 3) != 0 {
		goto fe
	}
	hc = cv
ff:
	e0 = hc
N:
	o3 = m.G1
	if o3 == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	pd = m.G1
	if pd == 1 {
		g = v
		h = e
		i = u
		j = N
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cq
		s = 19
		goto a
	}
	e1 = hd
	goto bT
eS:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 16
	ou = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(cr)))
	ow = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	oy = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aK = ov
	aw = oy
	g5 = ow
	g6 = ox
	goto eT
f:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = cz
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cw
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cy
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 16
	hd = 0
	goto O
eU:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	bg = oF
	goto eV
eW:
	oH = m.G0
	g7 = oH - 16
	m.G0 = g7
	R = g7
	cs = base.B2i32(aK&1 == 0)
	goto eX
eY:
	g8 = oI
	goto eZ
e0:
	oJ = m.G1
	g9 = 0
	if base.B2i32(oJ == g9)|base.B2i32(bg == g9) != 0 {
		goto fh
	}
	eY = aK
fi:
	oM = m.G1
	if oM == 0 {
		e0 = eY
		goto N
	}
	Z = eY
	goto e1
fh:
	m.StepsLeft = b - 1
	oK = Fn5809(m, aK, aw)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		cw = aK
		cx = aw
		cy = cs
		cz = 0
		goto f
	}
	eY = oK
	goto fi
e2:
	bh = cs
	goto e3
e4:
	if bh != 0 {
		bi = Z
		goto y
	}
	if Z&2 != 0 {
		bi = Z
		goto y
	}
	oP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if oP&31 != 10 {
		bi = Z
		goto y
	}
	goto e5
e6:
	m.StepsLeft = b - 1
	oR = Fn3204(m, Z, aw)
	a = m.M
	b = m.StepsLeft
	ha = 1
	oS = m.G1
	if oS == ha {
		cw = Z
		cx = aw
		cy = bh
		cz = ha
		goto f
	}
	eZ = oR
	goto e7
e8:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	ct = R + 12
	cu = R + 8
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn5774(m, ct, cu)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		cw = ct
		cx = cu
		cy = bh
		cz = 2
		goto f
	}
	goto fb
fc:
	oY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cv = oZ
	goto fd
fe:
	hb = 1
	m.StepsLeft = b - 1
	o1 = Fn8516(m, cv, 43, hb, R)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == hb {
		cw = cv
		cx = cu
		cy = bh
		cz = 3
		goto f
	}
	hc = o1
	goto ff
fg:
	m.G0 = R + 16
	hd = e0
	goto O
bV:
	m.StepsLeft = b - 1
	pg = Fn5781(m, cB, N)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		g = v
		h = e
		i = u
		j = N
		k = cB
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cC
		s = 20
		goto a
	}
	e2 = pg
	goto bW
bY:
	m.StepsLeft = b - 1
	pk = Fn6762(m, cD, N)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		g = v
		h = e
		i = u
		j = N
		k = cD
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cE
		s = 21
		goto a
	}
	e3 = pk
	goto bZ
b0:
	cF = N
	goto b1
b2:
	pp = m.G1
	if pp == 2 {
		goto fj
	}
	cH = aL
	e4 = 43
	e5 = 1
	e6 = cF
fk:
	py = m.G1
	pz = m.G1
	if pz == 2 {
		goto fl
	}
	he = 0
fm:
	if base.B2i32(py == 0)|base.B2i32(he == 0) != 0 {
		goto fn
	}
	hg = cH
fo:
	pI = m.G1
	if pI == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pS = m.G1
	if pS == 1 {
		g = v
		h = e
		i = u
		j = cF
		k = aL
		l = w
		n = d
		o = J
		p = c
		q = t
		r = bj
		s = 22
		goto a
	}
	hi = hh
	goto b3
fj:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 16
	pt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(cG)))
	pv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	px = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = pu
	e4 = pv
	e5 = pw
	e6 = px
	goto fk
fq:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = 0
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = e6
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 16
	hh = 0
	goto P
fl:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	he = pF
	goto fm
fn:
	hf = 1
	m.StepsLeft = b - 1
	pG = Fn8540(m, cH, e4, e5, e6, hf)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == hf {
		goto fq
	}
	hg = pG
	goto fo
fp:
	hh = hg
	goto P
b4:
	pU = *(*int32)(unsafe.Add(a, uint32(u)))
	if pU&31 != 12 {
		fE = v
		fF = e
		dJ = u
		fG = bk
		fH = C
		fI = w
		fJ = f
		fK = d
		fL = J
		fM = c
		fN = t
		fO = bl
		goto da
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hk = hj & -2
	e7 = hk
	y = hj
	z = hk
	goto b5
b6:
	cJ = e7
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 17957248 {
		hl = cJ
		goto cb
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cJ+52)))
	if e8 != 0 {
		cJ = e8
		goto fr
	}
	e9 = e8
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3913(m, z, 17957248)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		g = v
		h = e
		i = e9
		j = y
		k = C
		l = w
		n = d
		o = J
		p = c
		q = t
		r = z
		s = 23
		goto a
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	if y&1 == 0 {
		goto fs
	}
	fa = J
ft:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(fa+60))))
	bm = base.B2i32(p1 == 0)
	H = fa
	goto cd
fs:
	p0 = *(*int32)(unsafe.Add(a, uint32(J)))
	fa = p0
	goto ft
ce:
	hm = p2
	goto cf
cg:
	m.StepsLeft = b - 1
	p4 = Fn3018(m, C, t)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g = v
		h = e
		i = bm
		j = y
		k = C
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 24
		goto a
	}
	cK = p4
	goto ch
ci:
	p7 = base.B2i32(cK == 0)
	if cK == 0 {
		fi = p7
		bu = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cL = C & 1
	goto cj
ck:
	if cL != 0 {
		ho = cL
		goto fu
	}
	p9 = base.B2i32(C == 0)
	if C == 0 {
		c1 = p9
		aN = C
		goto s
	}
	hn = C & 2
	if hn != 0 {
		c1 = hn
		aN = C
		goto s
	}
	qa = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = qa&31 - 4
	switch bn {
	case 0:
		bs = bn
		cX = C
		goto cp
	default:
		c1 = bn
		aN = C
		goto s
	case 6:
		ho = bn
	case 11:
		bt = bn
		cZ = C
		goto ct
	}
fu:
	bo = ho
	goto cl
cm:
	fb = 0
	qc = m.G1
	if qc == 2 {
		goto fv
	}
	aM = C
	ax = d
	hp = fb
	hq = fb
fw:
	ql = m.G1
	if ql == 2 {
		goto fx
	}
	bp = fb
fy:
	qs = m.G1
	if qs == 0 {
		goto fz
	}
	S = hp
	cN = hq
fA:
	qu = m.G1
	if cN != 0 {
		goto fB
	}
	hs = 1
fC:
	if hs != 0 {
		goto fD
	}
	aa = aM
fE:
	qz = m.G1
	if qz != 0 {
		goto fF
	}
	bq = base.B2i32(aa == 0)
fG:
	qA = m.G1
	if qA == 0 {
		goto fH
	}
fI:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(bp == 1) != 0 {
		goto fJ
	}
	fd = aa
fK:
	qF = m.G1
	if qF == 0 {
		fe = fd
		goto Q
	}
	br = fd
z:
	qG = m.G1
	if qG == 0 {
		goto fL
	}
	cO = br
	cP = ax
fM:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(bp == 2) != 0 {
		goto fN
	}
fO:
	qJ = m.G1
	if qJ == 0 {
		goto fP
	}
	cQ = cO
fQ:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(bp == 3) != 0 {
		goto fR
	}
	hw = cQ
fS:
	fe = hw
Q:
	qP = m.G1
	if qP == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	qZ = m.G1
	if qZ == 1 {
		g = v
		h = e
		i = bo
		j = y
		k = C
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 25
		goto a
	}
	cW = hx
	goto cn
fv:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 16
	qg = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(cM)))
	qi = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aM = qh
	ax = qk
	hp = qi
	hq = qj
	goto fw
g:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = cU
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cR
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = cT
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 16
	hx = 0
	goto R
fx:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	bp = qr
	goto fy
fz:
	qt = m.G0
	hr = qt - 16
	m.G0 = hr
	S = hr
	cN = base.B2i32(aM&1 == 0)
	goto fA
fB:
	hs = qu
	goto fC
fD:
	qv = m.G1
	ht = 0
	if base.B2i32(qv == ht)|base.B2i32(bp == ht) != 0 {
		goto fU
	}
	fc = aM
fV:
	qy = m.G1
	if qy == 0 {
		fe = fc
		goto Q
	}
	aa = fc
	goto fE
fU:
	m.StepsLeft = b - 1
	qw = Fn5810(m, aM, ax)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		cR = aM
		cS = ax
		cT = cN
		cU = 0
		goto g
	}
	fc = qw
	goto fV
fF:
	bq = cN
	goto fG
fH:
	if bq != 0 {
		br = aa
		goto z
	}
	if aa&2 != 0 {
		br = aa
		goto z
	}
	qB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if qB&31 != 10 {
		br = aa
		goto z
	}
	goto fI
fJ:
	m.StepsLeft = b - 1
	qD = Fn3209(m, aa, ax)
	a = m.M
	b = m.StepsLeft
	hu = 1
	qE = m.G1
	if qE == hu {
		cR = aa
		cS = ax
		cT = bq
		cU = hu
		goto g
	}
	fd = qD
	goto fK
fL:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	cO = S + 12
	cP = S + 8
	goto fM
fN:
	m.StepsLeft = b - 1
	Fn5774(m, cO, cP)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		cR = cO
		cS = cP
		cT = bq
		cU = 2
		goto g
	}
	goto fO
fP:
	qK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cQ = qL
	goto fQ
fR:
	hv = 1
	m.StepsLeft = b - 1
	qN = Fn8516(m, cQ, 45, hv, S)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == hv {
		cR = cQ
		cS = cP
		cT = bq
		cU = 3
		goto g
	}
	hw = qN
	goto fS
fT:
	m.G0 = S + 16
	hx = fe
	goto R
co:
	if v != 0 {
		az = bo
		I = cW
		O = w
		goto d
	}
	ak = v
	al = bo
	am = y
	ah = cW
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cq:
	m.StepsLeft = b - 1
	q2 = Fn5782(m, cX, d)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		g = v
		h = e
		i = bs
		j = y
		k = cX
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 26
		goto a
	}
	cY = q2
	goto cr
cs:
	if v != 0 {
		az = bs
		I = cY
		O = w
		goto d
	}
	ak = v
	al = bs
	am = y
	ah = cY
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cu:
	m.StepsLeft = b - 1
	q6 = Fn6765(m, cZ, d)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		g = v
		h = e
		i = bt
		j = y
		k = cZ
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 27
		goto a
	}
	c0 = q6
	goto cv
cw:
	if v != 0 {
		az = bt
		I = c0
		O = w
		goto d
	}
	ak = v
	al = bt
	am = y
	ah = c0
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cx:
	aO = c1
	goto cy
cz:
	rb = m.G1
	if rb == 2 {
		goto fW
	}
	c3 = aN
	ff = 45
	fg = 1
	fh = aO
fX:
	rk = m.G1
	rl = m.G1
	if rl == 2 {
		goto fY
	}
	hy = 0
fZ:
	if base.B2i32(rk == 0)|base.B2i32(hy == 0) != 0 {
		goto f0
	}
	hA = c3
f1:
	ru = m.G1
	if ru == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	rE = m.G1
	if rE == 1 {
		g = v
		h = e
		i = aO
		j = y
		k = aN
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 28
		goto a
	}
	c5 = hB
	goto cA
fW:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 16
	rf = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(rf)))
	rg = *(*int32)(unsafe.Add(a, uint32(c2)))
	rh = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = rg
	ff = rh
	fg = ri
	fh = rj
	goto fX
f3:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = 0
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = fh
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 16
	hB = 0
	goto S
fY:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	hy = rr
	goto fZ
f0:
	hz = 1
	m.StepsLeft = b - 1
	rs = Fn8540(m, c3, ff, fg, fh, hz)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == hz {
		goto f3
	}
	hA = rs
	goto f1
f2:
	hB = hA
	goto S
cB:
	if v != 0 {
		az = aO
		I = c5
		O = w
		goto d
	}
	ak = v
	al = aO
	am = y
	ah = c5
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cC:
	hC = base.B2i32(v == 0)
	if v == 0 {
		ak = v
		al = hC
		am = y
		ah = bu
		an = w
		ao = d
		ap = H
		aq = t
		ar = z
		goto b
	}
	fj = hC
	goto cD
cE:
	fk = 0
	rI = m.G1
	if rI == 2 {
		goto f4
	}
	aP = w
	ay = 3
	hD = fk
	hE = fk
f5:
	rR = m.G1
	if rR == 2 {
		goto f6
	}
	bv = fk
f7:
	rY = m.G1
	if rY == 0 {
		goto f8
	}
	T = hD
	c7 = hE
f9:
	r0 = m.G1
	if c7 != 0 {
		goto ga
	}
	hG = 1
gb:
	if hG != 0 {
		goto gc
	}
	ab = aP
gd:
	r5 = m.G1
	if r5 != 0 {
		goto ge
	}
	bw = base.B2i32(ab == 0)
gf:
	r6 = m.G1
	if r6 == 0 {
		goto gg
	}
gh:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(bv == 1) != 0 {
		goto gi
	}
	fm = ab
gj:
	sb = m.G1
	if sb == 0 {
		fn = fm
		goto T
	}
	bx = fm
A:
	sc = m.G1
	if sc == 0 {
		goto gk
	}
	c8 = bx
	c9 = ay
gl:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(bv == 2) != 0 {
		goto gm
	}
gn:
	sf = m.G1
	if sf == 0 {
		goto gp
	}
	da = c8
gq:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(bv == 3) != 0 {
		goto gr
	}
	hK = da
gs:
	fn = hK
T:
	sl = m.G1
	if sl == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	sv = m.G1
	if sv == 1 {
		g = v
		h = e
		i = fj
		j = y
		k = bu
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 29
		goto a
	}
	hM = hL
	goto cF
f4:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 16
	rM = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(rM)))
	rN = *(*int32)(unsafe.Add(a, uint32(c6)))
	rO = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aP = rN
	ay = rQ
	hD = rO
	hE = rP
	goto f5
h:
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = de
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 4
	sr = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(df))) = db
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = dd
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 16
	hL = 0
	goto U
f6:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 4
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	bv = rX
	goto f7
f8:
	rZ = m.G0
	hF = rZ - 16
	m.G0 = hF
	T = hF
	c7 = base.B2i32(aP&1 == 0)
	goto f9
ga:
	hG = r0
	goto gb
gc:
	r1 = m.G1
	hH = 0
	if base.B2i32(r1 == hH)|base.B2i32(bv == hH) != 0 {
		goto gu
	}
	fl = aP
gv:
	r4 = m.G1
	if r4 == 0 {
		fn = fl
		goto T
	}
	ab = fl
	goto gd
gu:
	m.StepsLeft = b - 1
	r2 = Fn5809(m, aP, ay)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		db = aP
		dc = ay
		dd = c7
		de = 0
		goto h
	}
	fl = r2
	goto gv
ge:
	bw = c7
	goto gf
gg:
	if bw != 0 {
		bx = ab
		goto A
	}
	if ab&2 != 0 {
		bx = ab
		goto A
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if r7&31 != 10 {
		bx = ab
		goto A
	}
	goto gh
gi:
	m.StepsLeft = b - 1
	r9 = Fn3204(m, ab, ay)
	a = m.M
	b = m.StepsLeft
	hI = 1
	sa = m.G1
	if sa == hI {
		db = ab
		dc = ay
		dd = bw
		de = hI
		goto h
	}
	fm = r9
	goto gj
gk:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ay
	c8 = T + 12
	c9 = T + 8
	goto gl
gm:
	m.StepsLeft = b - 1
	Fn5774(m, c8, c9)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		db = c8
		dc = c9
		dd = bw
		de = 2
		goto h
	}
	goto gn
gp:
	sg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	da = sh
	goto gq
gr:
	hJ = 1
	m.StepsLeft = b - 1
	sj = Fn8516(m, da, 43, hJ, T)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == hJ {
		db = da
		dc = c9
		dd = bw
		de = 3
		goto h
	}
	hK = sj
	goto gs
gt:
	m.G0 = T + 16
	hL = fn
	goto U
cG:
	if v <= 0 {
		bG = v
		dK = e
		dL = az
		dM = y
		dN = I
		dO = O
		dP = f
		dQ = d
		dR = H
		dS = c
		dT = t
		dU = z
		goto G
	}
	if v != 1 {
		bG = v
		dK = e
		dL = az
		dM = y
		dN = I
		dO = O
		dP = f
		dQ = d
		dR = H
		dS = c
		dT = t
		dU = z
		goto G
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	dg = hN & 1
	ac = hN
	goto cH
cI:
	if dg != 0 {
		dh = dg
		aA = ac
		goto F
	}
	sy = base.B2i32(ac == 0)
	if ac == 0 {
		fo = sy
		goto V
	}
	hO = ac & 2
	if hO != 0 {
		fo = hO
		goto V
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ac)))
	hQ = base.B2i32(hP&31 == 10)
	if hP&31 == 10 {
		dh = hQ
		aA = ac
		goto F
	}
	fo = hQ
V:
	fp = fo
	goto cJ
cK:
	m.StepsLeft = b - 1
	sA = Fn5989(m, ac)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		g = fp
		h = e
		i = ac
		j = y
		k = I
		l = O
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 30
		goto a
	}
	hR = sA
	goto cL
cM:
	m.StepsLeft = b - 1
	sD = Fn5846(m, aA, O)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		g = dh
		h = e
		i = aA
		j = y
		k = I
		l = O
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 31
		goto a
	}
	fq = sD
	goto cN
cO:
	if fq&-3 != 0 {
		goto gw
	}
	fr = aA
gx:
	di = base.B2i32(fr&1 == 0)
	ad = fr
	goto cP
gw:
	fr = O
	goto gx
cR:
	m.StepsLeft = b - 1
	sI = Fn5792(m, ad)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		g = di
		h = e
		i = aA
		j = y
		k = I
		l = O
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 32
		goto a
	}
	hS = sI
	goto cS
cT:
	hT = base.B2i32(U < 0)
	if U < 0 {
		ir = hT
		is = e
		it = U
		iu = y
		iv = I
		iw = O
		ix = f
		iy = d
		iz = ad
		iA = c
		iB = t
		iC = z
		goto dh
	}
	dj = hT
	goto cU
cV:
	hU = 0
	sM = m.G1
	if sM == 2 {
		goto gy
	}
	dk = U
	hW = hU
gz:
	sT = m.G1
	if sT == 2 {
		goto gA
	}
	hX = hU
gB:
	s0 = m.G1
	if s0 == 0 {
		goto gC
	}
	fs = hW
gD:
	s2 = m.G1
	hY = 0
	if base.B2i32(s2 == hY)|base.B2i32(hX == hY) != 0 {
		goto gE
	}
	hZ = dk
gF:
	s5 = m.G1
	if s5 == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	tf = m.G1
	if tf == 1 {
		g = dj
		h = e
		i = U
		j = y
		k = I
		l = O
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 33
		goto a
	}
	aj = h1
	goto cW
gy:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 8
	sQ = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sR = *(*int32)(unsafe.Add(a, uint32(hV)))
	sS = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	dk = sR
	hW = sS
	goto gz
gH:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = 0
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = dk
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = fs
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 8
	h1 = 0
	goto W
gA:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 4
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	hX = sZ
	goto gB
gC:
	s1 = *(*int32)(unsafe.Add(a, _consts[57]))
	fs = s1
	goto gD
gE:
	m.StepsLeft = b - 1
	s3 = Fn2958(m, fs, dk)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		goto gH
	}
	hZ = s3
	goto gF
gG:
	h1 = hZ
	goto W
cX:
	m.StepsLeft = b - 1
	th = Fn5804(m, d, ad)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		g = dj
		h = e
		i = U
		j = y
		k = I
		l = aj
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 34
		goto a
	}
	dl = th
	goto cY
cZ:
	ft = 0
	tk = m.G1
	if tk == 2 {
		goto gI
	}
	aQ = I
	aB = dl
	h2 = ft
	h3 = ft
gJ:
	tt = m.G1
	if tt == 2 {
		goto gK
	}
	by = ft
gL:
	tA = m.G1
	if tA == 0 {
		goto gM
	}
	V = h2
	dn = h3
gN:
	tC = m.G1
	if dn != 0 {
		goto gO
	}
	h5 = 1
gP:
	if h5 != 0 {
		goto gQ
	}
	ae = aQ
gR:
	tH = m.G1
	if tH != 0 {
		goto gS
	}
	bz = base.B2i32(ae == 0)
gT:
	tI = m.G1
	if tI == 0 {
		goto gU
	}
gV:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(by == 1) != 0 {
		goto gW
	}
	fv = ae
gX:
	tN = m.G1
	if tN == 0 {
		fw = fv
		goto X
	}
	bA = fv
B:
	tO = m.G1
	if tO == 0 {
		goto gY
	}
	do = bA
	dp = aB
gZ:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(by == 2) != 0 {
		goto g0
	}
g1:
	tR = m.G1
	if tR == 0 {
		goto g2
	}
	dq = do
g3:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(by == 3) != 0 {
		goto g4
	}
	h9 = dq
g5:
	fw = h9
X:
	tX = m.G1
	if tX == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	t7 = m.G1
	if t7 == 1 {
		g = dl
		h = e
		i = U
		j = y
		k = I
		l = aj
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 35
		goto a
	}
	fx = ia
	goto c0
gI:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 16
	to = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = *(*int32)(unsafe.Add(a, uint32(dm)))
	tq = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aQ = tp
	aB = ts
	h2 = tq
	h3 = tr
	goto gJ
i:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = du
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dr
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = dt
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 16
	ia = 0
	goto Y
gK:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	by = tz
	goto gL
gM:
	tB = m.G0
	h4 = tB - 16
	m.G0 = h4
	V = h4
	dn = base.B2i32(aQ&1 == 0)
	goto gN
gO:
	h5 = tC
	goto gP
gQ:
	tD = m.G1
	h6 = 0
	if base.B2i32(tD == h6)|base.B2i32(by == h6) != 0 {
		goto g7
	}
	fu = aQ
g8:
	tG = m.G1
	if tG == 0 {
		fw = fu
		goto X
	}
	ae = fu
	goto gR
g7:
	m.StepsLeft = b - 1
	tE = Fn5810(m, aQ, aB)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		dr = aQ
		ds = aB
		dt = dn
		du = 0
		goto i
	}
	fu = tE
	goto g8
gS:
	bz = dn
	goto gT
gU:
	if bz != 0 {
		bA = ae
		goto B
	}
	if ae&2 != 0 {
		bA = ae
		goto B
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if tJ&31 != 10 {
		bA = ae
		goto B
	}
	goto gV
gW:
	m.StepsLeft = b - 1
	tL = Fn3209(m, ae, aB)
	a = m.M
	b = m.StepsLeft
	h7 = 1
	tM = m.G1
	if tM == h7 {
		dr = ae
		ds = aB
		dt = bz
		du = h7
		goto i
	}
	fv = tL
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aB
	do = V + 12
	dp = V + 8
	goto gZ
g0:
	m.StepsLeft = b - 1
	Fn5774(m, do, dp)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		dr = do
		ds = dp
		dt = bz
		du = 2
		goto i
	}
	goto g1
g2:
	tS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dq = tT
	goto g3
g4:
	h8 = 1
	m.StepsLeft = b - 1
	tV = Fn8516(m, dq, 45, h8, V)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == h8 {
		dr = dq
		ds = dp
		dt = bz
		du = 3
		goto i
	}
	h9 = tV
	goto g5
g6:
	m.G0 = V + 16
	ia = fw
	goto Y
c1:
	dw = dl
	goto c2
c3:
	ib = t8
	goto c4
c5:
	dx = dw
	bB = U
	dy = fx
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(f == 36) != 0 {
		goto ha
	}
	bF = dy
hb:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(f == 37) != 0 {
		goto hc
	}
	fC = dx
hd:
	u2 = m.G1
	if u2 == 0 {
		goto he
	}
	im = bB
hf:
	in = fC
	io = im
	ip = bF
	goto c6
ha:
	fy = 0
	ub = m.G1
	if ub == 2 {
		goto hg
	}
	aR = dy
	aC = d
	ic = fy
	id = fy
hh:
	uk = m.G1
	if uk == 2 {
		goto hi
	}
	bC = fy
hj:
	ur = m.G1
	if ur == 0 {
		goto hk
	}
	W = ic
	dA = id
hl:
	ut = m.G1
	if dA != 0 {
		goto hm
	}
	ig = 1
hn:
	if ig != 0 {
		goto ho
	}
	af = aR
hp:
	uy = m.G1
	if uy != 0 {
		goto hq
	}
	bD = base.B2i32(af == 0)
hr:
	uz = m.G1
	if uz == 0 {
		goto hs
	}
ht:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(bC == 1) != 0 {
		goto hu
	}
	fA = af
hv:
	uE = m.G1
	if uE == 0 {
		fB = fA
		goto Z
	}
	bE = fA
C:
	uF = m.G1
	if uF == 0 {
		goto hw
	}
	dB = bE
	dC = aC
hx:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(bC == 2) != 0 {
		goto hy
	}
hz:
	uI = m.G1
	if uI == 0 {
		goto hA
	}
	dD = dB
hB:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(bC == 3) != 0 {
		goto hC
	}
	ik = dD
hD:
	fB = ik
Z:
	uO = m.G1
	if uO == 0 {
		goto hE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	uY = m.G1
	if uY == 1 {
		g = dx
		h = e
		i = bB
		j = y
		k = I
		l = aj
		n = d
		o = dy
		p = c
		q = t
		r = z
		s = 36
		goto a
	}
	bF = il
	goto hb
hg:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 16
	uf = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = *(*int32)(unsafe.Add(a, uint32(dz)))
	uh = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	uj = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	aR = ug
	aC = uj
	ic = uh
	id = ui
	goto hh
j:
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = dH
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 4
	uU = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dE
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = dG
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 16
	il = 0
	goto aa
hi:
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un - 4
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	bC = uq
	goto hj
hk:
	us = m.G0
	ie = us - 16
	m.G0 = ie
	W = ie
	dA = base.B2i32(aR&1 == 0)
	goto hl
hm:
	ig = ut
	goto hn
ho:
	uu = m.G1
	ih = 0
	if base.B2i32(uu == ih)|base.B2i32(bC == ih) != 0 {
		goto hF
	}
	fz = aR
hG:
	ux = m.G1
	if ux == 0 {
		fB = fz
		goto Z
	}
	af = fz
	goto hp
hF:
	m.StepsLeft = b - 1
	uv = Fn5809(m, aR, aC)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		dE = aR
		dF = aC
		dG = dA
		dH = 0
		goto j
	}
	fz = uv
	goto hG
hq:
	bD = dA
	goto hr
hs:
	if bD != 0 {
		bE = af
		goto C
	}
	if af&2 != 0 {
		bE = af
		goto C
	}
	uA = *(*int32)(unsafe.Add(a, uint32(af)))
	if uA&31 != 10 {
		bE = af
		goto C
	}
	goto ht
hu:
	m.StepsLeft = b - 1
	uC = Fn3204(m, af, aC)
	a = m.M
	b = m.StepsLeft
	ii = 1
	uD = m.G1
	if uD == ii {
		dE = af
		dF = aC
		dG = bD
		dH = ii
		goto j
	}
	fA = uC
	goto hv
hw:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aC
	dB = W + 12
	dC = W + 8
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn5774(m, dB, dC)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		dE = dB
		dF = dC
		dG = bD
		dH = 2
		goto j
	}
	goto hz
hA:
	uJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dD = uK
	goto hB
hC:
	ij = 1
	m.StepsLeft = b - 1
	uM = Fn8516(m, dD, 43, ij, W)
	a = m.M
	b = m.StepsLeft
	uN = m.G1
	if uN == ij {
		dE = dD
		dF = dC
		dG = bD
		dH = 3
		goto j
	}
	ik = uM
	goto hD
hE:
	m.G0 = W + 16
	il = fB
	goto aa
hc:
	m.StepsLeft = b - 1
	u0 = Fn2972(m, aj, bF)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		g = dx
		h = e
		i = bB
		j = y
		k = I
		l = aj
		n = d
		o = bF
		p = c
		q = t
		r = z
		s = 37
		goto a
	}
	fC = u0
	goto hd
he:
	fD = bB - 1
	if fD != 0 {
		dx = fC
		bB = fD
		dy = bF
		goto g9
	}
	im = fD
	goto hf
c7:
	iq = I
	goto c8
c9:
	m.G0 = c + 16
	m.StepsLeft = b
	return ah
db:
	m.StepsLeft = b - 1
	Fn3914(m, dJ, 16823119)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		g = fE
		h = fF
		i = dJ
		j = fG
		k = fH
		l = fI
		n = fK
		o = fL
		p = fM
		q = fN
		r = fO
		s = 38
		goto a
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	fP = 1
	m.StepsLeft = b - 1
	Fn8492(m, bG, fP, fP)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == fP {
		g = bG
		h = dK
		i = dL
		j = dM
		k = dN
		l = dO
		n = dQ
		o = dR
		p = dS
		q = dT
		r = dU
		s = 39
		goto a
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	vc = *(*int32)(unsafe.Add(a, _consts[59]))
	fQ = vc
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3887(m, fQ, 16863238, 0)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		g = fQ
		h = is
		i = it
		j = iu
		k = iv
		l = iw
		n = iy
		o = iz
		p = iA
		q = iB
		r = iC
		s = 40
		goto a
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h3, h4, h5, h6, h7, Z, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var bT, bg, ae, bh, bU, bi, bj, eM, bV, bW, bX, bY, eN, bZ, b0, eO int32
	var dl, dm, b1, b2, b3, b4, b5, b6, b7, iy, iz, iA, iB, iC, iD, iE int32
	var b8, iF, iG, eP, iH, b9, iI, ca, iJ, eQ, cb, iK, dn, aR, eR, eS int32
	var eT, eU, do, eV, eW, eX, dp, eY, eZ, iL, bk, e0, iM, bl, cc, bm int32
	var iN, e1, e2, iO, iP, iQ, iR, iS, e3, iT, iU, cd, e4, iV, dq, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, e5, i4, i5, dr, i6, e6, i7, i8, ds int32
	var i9, ja, jb, jc, jd, je, e7, jf, jg, jh, e8, ji, dt, jj, jk, bn int32
	var jl, e9, jm, jn, fa, jo, du, jp, ce, jq, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, i, e, bo, o, j, k, fk, fl, fm, cf, X, ao, dv int32
	var c, au, av, f, p, g, fn, h, q, r, l, U, s, jr, fo, js int32
	var dw, fp, fq, af, cg, n, fr, aE, jt, fs, ju, ch, jv, ft, jw, jx int32
	var jy, fu, dx, jz, ci, fv, fw, fx, fy, ai, jA, fz, cj, fA, fB, fC int32
	var fD, fE, dy, dz, V, ck, ap, aw, jB, fF, fG, fH, jC, fI, jD, bp int32
	var cl, bq, jE, fJ, jF, dA, jG, fK, fL, jH, dB, cm, dC, aS, ag, dD int32
	var aF, aG, jI, aT, br, fM, jJ, fN, fO, fP, dE, fQ, aU, jK, jL, bs int32
	var aH, jM, dF, fR, jN, jO, cn, jP, jQ, jR, jS, jT, aI, jU, jV, jW int32
	var jX, jY, jZ, j0, dG, aJ, dH, fS, fT, fU, dI, j1, j2, j3, j4, j5 int32
	var j6, j7, fV, j8, dJ, dK, j9, fW, ax, fX, co, fY, ka, kb, dL, kc int32
	var cp, fZ, f0, kd, dM, cq, ke, f1, dN, kf, f2, kg, kh, f3, ki, f4 int32
	var dO, f5, cr, kj, kk, dP, kl, km, kn, ko, kp, kq, kr, aK, ks, kt int32
	var ku, f6, kv, f7, kw, kx, ky, f8, f9, bt, bu, aL, aq, aM, ay, az int32
	var kz, ga, cs, ct, kA, kB, kC, gb, kD, al, ar, bv, aV, aW, am, W int32
	var Y, kE, kF, cu, kG, gc, kH, kI, kJ, kK, kL, gd, kM, kN, bw, ge int32
	var kO, kP, kQ, kR, kS, kT, kU, gf, kV, kW, dQ, kX, gg, kY, kZ, gh int32
	var k0, k1, k2, k3, k4, k5, k6, gi, k7, k8, k9, gj, la, d, lb, gk int32
	var lc, bx, ab, ld, gl, le, gm, lf, lg, gn, ac, lh, li, lj, dR, lk int32
	var ll, lm, aA, ln, aX, lo, lp, gp, by, lq, lr, ls, lt, lu, lv, lw int32
	var dS, lx, ly, lz, cv, dT, dU, lA, lB, lC, lD, lE, lF, lG, dV, lH int32
	var gq, lI, lJ, dW, lK, gr, lL, lM, gs, gt, lN, lO, lP, lQ, lR, lS int32
	var dX, lT, lU, lV, lW, lX, lY, gu, lZ, l7, l8, l9, ma, gv, mb, mc int32
	var bz, gw, md, me, mf, mg, mh, mi, mj, gx, mk, ml, dY, mm, gy, mn int32
	var mo, gz, mp, mq, mr, ms, mt, mu, mv, gA, mw, mx, my, gB, mz, cw int32
	var mA, aB, mB, gC, gD, mC, mD, gE, cx, cy, mE, mF, mG, dZ, mH, cz int32
	var mI, gF, d0, bA, mJ, cA, mK, gG, mL, mM, gH, cB, aY, mN, mO, mP int32
	var bB, mQ, mR, cC, mS, mT, mU, gI, mV, bC, cD, bD, mW, gJ, cE, cF int32
	var mX, gK, d1, mY, mZ, m0, m1, m2, m3, d2, m4, m5, m6, cG, d3, d4 int32
	var m7, m8, m9, na, nb, nc, nd, d5, ne, gL, nf, ng, d6, nh, gM, ni int32
	var nj, gN, gO, nk, nl, nm, nn, no, np, d7, nq, nr, ns, nt, nu, cH int32
	var cI, bE, nv, gP, ah, gQ, bF, nw, nx, cJ, ny, nz, gR, cK, nA, nB int32
	var nC, d8, nD, nE, nF, aC, nG, gS, nH, nI, nJ, gT, aj, bG, nK, gU int32
	var nL, nM, nN, nO, nP, gV, nQ, nR, cL, gW, nS, d9, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, gX, n1, n2, ea, n3, gY, n4, n5, eb, n6, n7, n8 int32
	var n9, oa, ob, gZ, oc, od, oe, g0, of, g1, og, ec, oh, cM, g2, g3 int32
	var g4, g5, g6, cN, ed, g7, ak, cO, an, cP, oi, oj, aZ, ok, g8, ol int32
	var om, on, oo, op, g9, oq, or, cQ, ha, os, ee, ot, ou, ov, ow, ox int32
	var oy, oz, oA, hb, oB, oC, ef, oD, hc, oE, oF, eg, oG, oH, oI, oJ int32
	var oK, oL, hd, oM, oN, oO, he, oP, as, oQ, hf, cR, oR, hg, oS, oT int32
	var oU, oV, oW, eh, oX, oY, oZ, cS, ei, cT, o0, o1, o2, o3, o4, o5 int32
	var o6, ej, o7, hh, o8, o9, cU, pa, hi, pb, pc, hj, hk, pd, pe, pf int32
	var pg, ph, pi, ek, pj, pk, pl, hl, pm, aD, pn, po, aN, pp, pq, pr int32
	var a0, ps, pt, hm, a1, pu, hn, pv, pw, px, bH, py, pz, cV, ho, pA int32
	var pB, pC, hp, cW, pD, hq, hr, pE, pF, el, hs, bI, ht, pG, pH, bJ int32
	var cX, pI, hu, pJ, pK, pL, pM, pN, pO, em, pP, pQ, pR, cY, en, eo int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, hv, hw, p0, p1, hx, p2, p3, p4 int32
	var p5, p6, p7, p8, ep, p9, qa, qb, hy, qc, eq, qd, er, qe, a2, a3 int32
	var a4, a5, a6, qf, qg, cZ, a7, qh, qi, qj, a8, qk, ql, c0, qm, hz int32
	var qn, qo, qp, qq, qr, hA, qs, qt, aO, hB, qu, qv, qw, qx, qy, qz int32
	var qA, hC, qB, qC, es, qD, qE, et, qF, hD, hE, qG, qH, hF, hG, qI int32
	var qJ, qK, qL, qM, qN, qO, hH, qP, qQ, qR, hI, qS, c1, qT, qU, qV int32
	var qW, hJ, hK, c2, qX, eu, c3, c4, c5, c6, c7, c8, c9, qY, hL, qZ int32
	var q0, q1, q2, q3, hM, q4, q5, aP, hN, q6, q7, q8, q9, ra, rb, rc int32
	var hO, rd, re, ev, rf, rg, ew, rh, hP, hQ, ri, rj, hR, hS, rk, rl int32
	var rm, rn, ro, rp, rq, hT, rr, rs, rt, hU, ru, bK, rv, rw, rx, hV int32
	var ry, da, db, bL, bM, bN, bO, bP, bQ, bR, rz, dc, ex, bS, dd, de int32
	var df, dg, dh, di, rA, rB, rC, rD, rE, rF, ey, rG, rH, rI, dj, ez int32
	var eA, rJ, rK, rL, rM, rN, rO, rP, eB, rQ, hW, rR, rS, eC, rT, hX int32
	var rU, rV, hY, hZ, rW, rX, rY, rZ, r0, r1, eD, r2, r3, r4, r5, r6 int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, r7, h0, h1, at, a9, ba, bb, bc int32
	var bd, be, aQ, bf, r8, r9, sa, h2, dk, sb, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, sc, sd, se, sf, sg, sh, aa, si, sj, sk int32
	_ = qU
	ad = 0
	h3 = m.G1
	if h3 == 2 {
		goto G
	}
	bT = l0
	bg = l1
	ae = l2
	bh = l3
	bU = l4
	bi = l5
	bj = l6
	eM = ad
	bV = ad
	bW = ad
	bX = ad
	bY = ad
	eN = ad
	bZ = ad
	b0 = ad
	eO = ad
	dl = ad
	dm = ad
	b1 = ad
	b2 = ad
	b3 = ad
	b4 = ad
	b5 = ad
	b6 = ad
	b7 = ad
H:
	iy = m.G1
	if iy == 2 {
		goto I
	}
	b8 = ad
J:
	iF = m.G1
	if iF == 0 {
		goto K
	}
	bl = eM
	cc = eN
	bm = eO
L:
	iN = m.G1
	e1 = 0
	if base.B2i32(iN == e1)|base.B2i32(b8 == e1) != 0 {
		goto M
	}
	dt = dm
N:
	jj = m.G1
	if jj == 0 {
		goto O
	}
	bn = dl
P:
	jl = m.G1
	if bn != 0 {
		goto Q
	}
	e9 = 1
R:
	if e9 != 0 {
		goto S
	}
	ce = bn
T:
	jq = m.G1
	if jq == 0 {
		goto U
	}
	fd = bj
	fe = bl
	ff = bm
	fg = b3
	fh = b4
	fi = b6
	fj = b7
V:
	i = bT
	e = bg
	bo = ae
	o = bh
	j = bU
	k = bi
	fk = fd
	fl = fe
	fm = bV
	cf = bW
	X = b8
	ao = bX
	dv = bY
	c = cc
	au = bZ
	av = b0
	f = ff
	p = ce
	g = dt
	fn = b1
	h = b2
	q = fg
	r = fh
	l = b5
	U = fi
	s = fj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if jr == 0 {
		goto X
	}
	fp = bo
	fq = fk
	af = fl
	cg = fm
	n = fn
Y:
	fr = fp
	aE = fq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = m.G1
	if jt == 0 {
		goto aa
	}
	ch = fr
ab:
	jv = m.G1
	if cg != 0 {
		goto ac
	}
	ft = 1
ad:
	if ft != 0 {
		goto ae
	}
	dx = ch
af:
	jz = m.G1
	if jz == 0 {
		goto ag
	}
	fw = dx
	fx = aE
ah:
	fy = fw
	ai = fx
ai:
	jA = m.G1
	if jA == 0 {
		goto aj
	}
	V = fy
	ck = cg
	ap = cf
	aw = dv
ak:
	jB = m.G1
	if jB == 0 {
		goto al
	}
	cm = ai
	dC = af
	aS = ck
	ag = ao
	dD = aw
	aF = au
	aG = av
am:
	jI = m.G1
	if jI|cm == 0 {
		goto an
	}
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(X == 3) != 0 {
		goto ao
	}
	f7 = ap
ap:
	kw = m.G1
	if kw == 0 {
		goto aq
	}
	f8 = aF
	f9 = aG
ar:
	bt = cm
	bu = dC
	aL = aS
	aq = f7
	aM = dD
	ay = f8
	az = f9
c:
	kz = m.G1
	if kz == 0 {
		goto as
	}
	cs = bt
	ct = bu
at:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(X == 4) != 0 {
		goto au
	}
	gb = ct
av:
	kD = m.G1
	if kD == 0 {
		at = cs
		a9 = aL
		ba = aq
		bb = ag
		bc = aM
		bd = ay
		be = az
		aQ = h
		bf = l
		goto b
	}
	al = cs
	ar = gb
	bv = aL
	aV = aq
	aW = ag
	am = aM
	W = ay
	Y = az
d:
	kE = m.G1
	if kE == 0 {
		goto aw
	}
	cu = bv
ax:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(X == 5) != 0 {
		goto ay
	}
	d = cu
az:
	lb = m.G1
	if lb == 0 {
		goto aA
	}
	bx = aV
	ab = aW
aB:
	ld = m.G1
	if bx != 0 {
		goto aC
	}
	gl = 1
aD:
	if gl != 0 {
		goto aE
	}
	ac = bx
aF:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(X == 7) != 0 {
		goto aG
	}
	dR = ar
aH:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(X == 8) != 0 {
		goto aI
	}
	aA = dR
aJ:
	ln = m.G1
	if ln != 0 {
		goto aK
	}
	aX = base.B2i32(aA == 2)
aL:
	lo = m.G1
	if lo == 0 {
		goto aM
	}
	by = al
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
aP:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(X == 9) != 0 {
		goto aQ
	}
aR:
	lX = m.G1
	if lX == 0 {
		goto aS
	}
aT:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(X == 10) != 0 {
		goto aU
	}
	cw = by
aV:
	mA = m.G1
	if mA == 0 {
		goto aW
	}
	aB = cw
aX:
	mB = m.G1
	if mB == 0 {
		goto aY
	}
	cx = aA
	cy = aX
aZ:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(X == 11) != 0 {
		goto a0
	}
	dZ = cx
a1:
	mH = m.G1
	if mH != 0 {
		goto a2
	}
	cz = base.B2i32(dZ != -1)
a3:
	mI = m.G1
	if mI == 0 {
		goto a4
	}
	d0 = cz
	bA = cy
a5:
	mJ = m.G1
	if mJ == 0 {
		goto a6
	}
	cA = d0
a7:
	mK = m.G1
	if mK == 0 {
		goto a8
	}
	cB = cA
	aY = bA
a9:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(X == 12) != 0 {
		goto ba
	}
	bB = cB
bb:
	mQ = m.G1
	if mQ == 0 {
		goto bc
	}
	cC = aB
bd:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(X == 13) != 0 {
		goto be
	}
	gI = cC
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
	bC = gI
	cD = bB
	bD = aY
i:
	mW = m.G1
	if mW == 0 {
		goto bh
	}
	gJ = bC
	cE = cD
	cF = bD
bi:
	mX = m.G1
	if mX == 0 {
		goto bj
	}
	d1 = gJ
bk:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(X == 14) != 0 {
		goto bl
	}
bm:
	nu = m.G1
	if nu == 0 {
		goto bn
	}
	cH = d1
	cI = cE
	bE = cF
bo:
	nv = m.G1
	if nv == 0 {
		goto bp
	}
	ah = cH
	gQ = cI
	bF = bE
bq:
	nw = m.G1
	if nw == 0 {
		goto br
	}
	cJ = gQ
bs:
	ny = m.G1
	if ny == 0 {
		goto bt
	}
	cK = cJ
bu:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(X == 15) != 0 {
		goto bv
	}
	d8 = cK
bw:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(X == 16) != 0 {
		goto bx
	}
	aC = d8
by:
	nG = m.G1
	if nG == 0 {
		goto bz
	}
	aj = ab
	bG = bF
bA:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(X == 17) != 0 {
		goto bB
	}
	g1 = aC
bC:
	og = m.G1
	if og == 0 {
		goto bD
	}
	ak = g1
	cO = ac
	an = bG
	cP = Y
bE:
	oi = m.G1
	if oi == 0 {
		goto bF
	}
	aZ = cO
bG:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(X == 18) != 0 {
		goto bH
	}
	as = cP
bI:
	oQ = m.G1
	if oQ == 0 {
		goto bJ
	}
	cR = aj
bK:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(X == 19) != 0 {
		goto bL
	}
	aD = cR
bM:
	pn = m.G1
	if pn == 0 {
		goto bN
	}
	aN = W
bO:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(X == 20) != 0 {
		goto bP
	}
	a0 = aZ
bQ:
	ps = m.G1
	if ps == 0 {
		goto bR
	}
	a1 = l
bS:
	pu = m.G1
	hn = 0
	if a1&base.B2i32(pu == hn) == hn {
		goto bT
	}
	bI = a0
	ht = aN
bU:
	pG = m.G1
	if pG == 0 {
		goto bV
	}
	bJ = aD
	cX = ht
bW:
	pI = m.G1
	if cX != 0 {
		goto bX
	}
	hu = 1
bY:
	if hu != 0 {
		goto bZ
	}
	er = bJ
b0:
	qe = m.G1
	if qe == 0 {
		goto b1
	}
b2:
	a2 = bI
	a3 = er
	a4 = cX
	a5 = as
	a6 = a1
b3:
	qf = m.G1
	if qf == 0 {
		goto b4
	}
	cZ = ah
	a7 = an
b5:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(X == 24) != 0 {
		goto b6
	}
	a8 = cZ
b7:
	qk = m.G1
	if qk == 0 {
		goto b8
	}
	c0 = ak
b9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(X == 25) != 0 {
		goto ca
	}
	c1 = c0
cb:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 26) != 0 {
		goto cc
	}
cd:
	qW = m.G1
	if qW != 0 {
		goto ce
	}
	hJ = h
cf:
	hK = c1
	c2 = hJ
cg:
	qX = m.G1
	if qX == 0 {
		goto ch
	}
	eu = a8
	c3 = hK
	c4 = a2
	c5 = a3
	c6 = c2
	c7 = a4
	c8 = a5
	c9 = a6
ci:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 27) != 0 {
		goto cj
	}
	bK = eu
ck:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(X == 28) != 0 {
		goto cl
	}
	hV = bK
cm:
	ry = m.G1
	if ry == 0 {
		goto cn
	}
co:
	da = hV
	db = c3
	bL = d
	bM = c4
	bN = c5
	bO = c6
	bP = c7
	bQ = c8
	bR = c9
g:
	rz = m.G1
	if rz == 0 {
		goto cp
	}
	dc = da
	ex = db
	bS = bL
	dd = bM
	de = bN
	df = bO
	dg = bP
	dh = bQ
	di = bR
j:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(X == 29) != 0 {
		goto cq
	}
cr:
	r6 = m.G1
	if r6 == 0 {
		goto cs
	}
	eE = dc
	eF = bS
	eG = dd
	eH = de
	eI = df
	eJ = dg
	eK = dh
	eL = di
k:
	r7 = m.G1
	if r7 == 0 {
		goto ct
	}
	h0 = eE
	h1 = h
cu:
	at = h0
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	aQ = h1
	bf = eL
b:
	r8 = m.G1
	if r8 == 0 {
		goto cv
	}
cw:
	sa = m.G1
	if sa == 0 {
		goto cx
	}
	h2 = n
cy:
	dk = h2
h:
	sb = m.G1
	if sb == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 100
	h7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	h9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	id = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	il = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	im = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	in = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	io = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ip = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	iq = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	ir = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	is = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	iu = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	iv = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	iw = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	ix = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bT = h8
	bg = ix
	ae = h9
	bh = ia
	bU = ib
	bi = ic
	bj = id
	eM = ie
	bV = ig
	bW = ih
	bX = ik
	bY = ii
	eN = ij
	bZ = il
	b0 = im
	eO = in
	dl = io
	dm = ip
	b1 = iq
	b2 = ir
	b3 = is
	b4 = it
	b5 = iu
	b6 = iv
	b7 = iw
	goto H
a:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = T
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = t
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+96)) = S
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 100
	m.StepsLeft = b
	return 0
I:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	b8 = iE
	goto J
K:
	iG = m.G0
	eP = iG - 160
	m.G0 = eP
	if ae&3 == 0 {
		aR = ae
		goto e
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if iH == 0 {
		goto cA
	}
	b9 = ae + 1
	if b9&3 == 0 {
		aR = b9
		goto e
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if iI == 0 {
		bk = b9
		goto f
	}
	ca = ae + 2
	if ca&3 == 0 {
		aR = ca
		goto e
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if iJ == 0 {
		bk = ca
		goto f
	}
	eQ = 3
	cb = ae + eQ
	if cb&eQ == 0 {
		aR = cb
		goto e
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if iK == 0 {
		bk = cb
		goto f
	}
	dn = ae + 4
	if dn&3 != 0 {
		bk = dn
		goto f
	}
	aR = dn
e:
	eR = aR - 5
	eS = aR - 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 4
	eU = eR + eT
	do = eS + eT
	eV = *(*int32)(unsafe.Add(a, uint32(do)))
	eW = -2139062144
	if (16843008-eV|eV)&eW == eW {
		eR = eU
		eS = do
		goto cB
	}
	eX = eU
	dp = do
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	eZ = eX + eY
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if iL != 0 {
		eX = eZ
		dp = dp + eY
		goto cC
	}
	bk = eZ
f:
	e0 = bk - ae
cD:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)))
	bl = iM
	cc = eP
	bm = e0
	goto L
cA:
	e0 = 0
	goto cD
M:
	e2 = 0
	iO = m.G1
	if iO == 2 {
		goto cE
	}
	cd = bl
	e4 = e2
cF:
	iV = m.G1
	if iV != 0 {
		goto cG
	}
	dq = 0
cH:
	iW = m.G1
	iX = m.G1
	if iX == 2 {
		goto cI
	}
	e5 = e2
cJ:
	if base.B2i32(iW == 0)|base.B2i32(e5 == 0) != 0 {
		goto cK
	}
	dr = cd
cL:
	i6 = m.G1
	if i6 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ji = m.G1
	if ji == 1 {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = dl
		K = dm
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = 0
		goto a
	}
	dt = e8
	goto N
cN:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cd
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = dq
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	e8 = 0
	goto l
cE:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(e3)))
	iU = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	cd = iT
	e4 = iU
	goto cF
cG:
	dq = e4
	goto cH
cI:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	e5 = i3
	goto cJ
cK:
	m.StepsLeft = b - 1
	i4 = Fn3462(m, cd)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto cN
	}
	dr = i4
	goto cL
cM:
	if dr < 0 {
		ds = dq
		goto m
	}
	e6 = dr & 16777215
	i7 = *(*int32)(unsafe.Add(a, _consts[60]))
	if i7 <= e6 {
		ds = 0
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[61])))
	ds = i8
m:
	e8 = ds
	goto l
O:
	jk = *(*int32)(unsafe.Add(a, _consts[62]))
	bn = jk
	goto P
Q:
	e9 = jl
	goto R
S:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(b8 == 1) != 0 {
		goto cO
	}
	du = bn
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
cR:
	ce = du
	goto T
cO:
	m.StepsLeft = b - 1
	jn = Fn7829(m, 16857920, 9)
	a = m.M
	b = m.StepsLeft
	fa = 1
	jo = m.G1
	if jo == fa {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = bn
		K = dt
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = fa
		goto a
	}
	du = jn
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[62])) = du
	goto cR
U:
	fb = base.B2i32(bi != 2)
	fc = ce << 8
	fd = fc
	fe = fb
	ff = ae + bm
	fg = fc | 14
	fh = ce & 1
	fi = fb & base.B2i32(bj != 0)
	fj = bh + 16
	goto V
X:
	fo = 0
	if uint32(f) <= uint32(bo) {
		dk = fo
		goto h
	}
	if g == 0 {
		goto cS
	}
	js = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dw = js & 16777215
cT:
	fp = dw
	fq = bo
	af = bo
	cg = base.B2i32(uint32(dw) < 3)
	n = fo
	goto Y
cS:
	dw = 0
	goto cT
aa:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ju = base.B2i32(fs == 47)
	if fs == 47 {
		fy = ju
		ai = aE
		goto ai
	}
	ch = 1
	goto ab
ac:
	ft = jv
	goto ad
ae:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(X == 2) != 0 {
		goto cU
	}
	fu = ch
cV:
	dx = fu
	goto af
cU:
	m.StepsLeft = b - 1
	jx = Fn3502(m, aE, f, g)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		t = i
		u = e
		v = ch
		w = o
		x = j
		y = k
		z = aE
		A = af
		B = cg
		C = cf
		D = ao
		E = dv
		F = c
		G = au
		H = av
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 2
		goto a
	}
	fu = jx
	goto cV
ag:
	ci = dx + aE
	fv = base.B2i32(uint32(ci) < uint32(f))
	if uint32(ci) < uint32(f) {
		fr = fv
		aE = ci
		goto Z
	}
	fw = fv
	fx = ci
	goto ah
aj:
	fz = ai - af
	if uint32(f) <= uint32(ai) {
		dy = ai
		dz = cf
		goto n
	}
	cj = ai
	fA = f - ai
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fC = base.B2i32(fB != 47)
	if fB != 47 {
		dy = cj
		dz = fC
		goto n
	}
	fD = 1
	fE = fA - fD
	if fE != 0 {
		cj = cj + fD
		fA = fE
		goto cW
	}
	dy = f
	dz = fC
n:
	V = dy
	ck = fz - 1
	ap = dz
	aw = fz
	goto ak
al:
	switch ck {
	case 0:
		goto cX
	case 1:
	default:
		al = ai
		ar = af
		bv = ck
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jC = base.B2i32(fH != 46)
	if fH != 46 {
		al = ai
		ar = af
		bv = jC
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	jD = base.B2i32(fI != 46)
	if fI != 46 {
		al = ai
		ar = af
		bv = jD
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	jE = base.B2i32(cl <= bq)
	if cl <= bq {
		da = jE
		db = af
		bL = cl
		bM = ap
		bN = ao
		bO = aw
		bP = bq
		bQ = bp
		bR = l
		goto g
	}
	fJ = bp + 16
	if g == 0 {
		goto cY
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dA = jF & 16777215
cZ:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	fK = 0
	fL = base.B2i32(jG&32 == fK)
	if fL == fK {
		goto c0
	}
	dB = fJ
c1:
	cm = base.B2i32(2 < uint32(dA))
	dC = dA
	aS = dB + cl
	ag = dB + bq
	dD = fL
	aF = bq
	aG = bp
	goto am
cX:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	fG = base.B2i32(fF == 46)
	if fF == 46 {
		da = ai
		db = af
		bL = fG
		bM = ap
		bN = ao
		bO = aw
		bP = au
		bQ = av
		bR = l
		goto g
	}
	al = ai
	ar = af
	bv = fG
	aV = ap
	aW = ao
	am = aw
	W = au
	Y = av
	goto d
cY:
	dA = 0
	goto cZ
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(fJ)))
	dB = jH
	goto c1
an:
	aT = aS - 1
	br = aS - 2
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	jJ = base.B2i32(uint32(aT) < uint32(ag))
	if uint32(aT) < uint32(ag) {
		bt = aT
		bu = br
		aL = br
		aq = fM
		aM = jJ
		ay = aF
		az = aG
		goto c
	}
	fN = 1
	fO = br - fN
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dE = base.B2i32(fP == 47)
	if fP == 47 {
		aT = aT - fN
		br = fO
		goto c2
	}
	fQ = fO
	aU = br
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = base.B2i32(uint32(aU) < uint32(ag))
	if uint32(aU) < uint32(ag) {
		bt = jK
		bu = fQ
		aL = aU
		aq = fM
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bs = aU - 1
	if jL != 47 {
		fQ = bs
		aU = bs
		goto c3
	}
	aH = bs + 1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = base.B2i32(uint32(aH) <= uint32(ag))
	if uint32(aH) <= uint32(ag) {
		bt = aH
		bu = jM
		aL = bs
		aq = aH
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	dF = aH - 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	jN = base.B2i32(fR == 47)
	if fR == 47 {
		aH = dF
		goto c4
	}
	bt = dF
	bu = jN
	aL = bs
	aq = aH
	aM = dE
	ay = aF
	az = aG
	goto c
ao:
	cn = 0
	jP = m.G1
	if jP == 2 {
		goto c5
	}
	dG = ag
	aJ = aS
	dH = g
	fS = cn
	fT = cn
	fU = cn
	dI = 1
c6:
	j1 = m.G1
	if j1 == 2 {
		goto c7
	}
	fV = cn
c8:
	j8 = m.G1
	if j8 == 0 {
		goto c9
	}
	dJ = fS
	dK = fT
da:
	j9 = m.G1
	if j9 == 0 {
		goto db
	}
	fW = dK
dc:
	ax = dG
	fX = dJ
	co = fW
	fY = fU
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = m.G1
	if ka == 0 {
		goto de
	}
	dL = fX
df:
	kc = m.G1
	if kc == 0 {
		goto dg
	}
	dM = dL
	cq = fY
dh:
	ke = m.G1
	if cq != 0 {
		goto di
	}
	f1 = 1
dj:
	dN = 0
	kf = m.G1
	if base.B2i32(kf == dN)|base.B2i32(fV == dN) != 0 {
		goto dk
	}
	f2 = dN
dl:
	if f2 != 0 {
		goto dm
	}
	f3 = dM
dn:
	ki = m.G1
	if ki != 0 {
		goto do
	}
	f4 = f3 + ax
dp:
	dO = co
	f5 = cq
	cr = f4
dq:
	kj = m.G1
	if kj == 0 {
		goto dr
	}
ds:
	dP = dO
o:
	kl = m.G1
	if kl == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kv = m.G1
	if kv == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cm
		A = dC
		B = aS
		C = ap
		D = ag
		E = dD
		F = c
		G = aF
		H = aG
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 3
		goto a
	}
	f7 = f6
	goto ap
c5:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 28
	jT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(aI)))
	jV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dG = jU
	aJ = j0
	dH = jW
	fS = jX
	fT = jY
	fU = jZ
	dI = jV
	goto c6
du:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ax
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = cq
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 28
	f6 = 0
	goto p
c7:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fV = j7
	goto c8
c9:
	dJ = base.B2i32(uint32(aJ) <= uint32(dG))
	dK = 0
	goto da
db:
	if dJ != 0 {
		dP = dK
		goto o
	}
	fW = 0
	goto dc
de:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dL = base.B2i32(kb != 47)
	goto df
dg:
	if dL != 0 {
		dM = 1
		cq = base.B2i32(dI == 0)
		goto dh
	}
	cp = ax + 1
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aJ) <= uint32(cp) {
		dP = co
		goto o
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	f0 = cp + 1
	kd = base.B2i32(fZ == 47)
	if fZ == 47 {
		cp = f0
		goto dv
	}
	dO = ax
	f5 = kd
	cr = f0 - 1
	goto dq
di:
	f1 = ke
	goto dj
dk:
	f2 = f1
	goto dl
dm:
	m.StepsLeft = b - 1
	kg = Fn3502(m, ax, aJ, dH)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto du
	}
	f3 = kg
	goto dn
do:
	f4 = ax
	goto dp
dr:
	kk = base.B2i32(uint32(cr) < uint32(aJ))
	if uint32(cr) < uint32(aJ) {
		ax = cr
		fX = kk
		co = dO
		fY = f5
		goto dd
	}
	goto ds
dt:
	f6 = dP
	goto p
aq:
	kx = *(*int32)(unsafe.Add(a, uint32(i)))
	ky = *(*int32)(unsafe.Add(a, uint32(e)))
	f8 = kx
	f9 = ky
	goto ar
as:
	if aq != 0 {
		goto dw
	}
	ga = 0
dx:
	cs = 0
	ct = ay + ga
	goto at
dw:
	ga = aq - ag
	goto dx
au:
	m.StepsLeft = b - 1
	kB = Fn7418(m, az, ct)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cs
		A = ct
		B = aL
		C = aq
		D = ag
		E = aM
		F = c
		G = ay
		H = az
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 4
		goto a
	}
	gb = kB
	goto av
aw:
	kF = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = kF
	goto ax
ay:
	gc = 0
	kH = m.G1
	if kH == 2 {
		goto dy
	}
	bw = cu
	ge = gc
dz:
	kO = m.G1
	if kO == 2 {
		goto dA
	}
	gf = gc
dB:
	kV = m.G1
	if kV == 0 {
		goto dC
	}
	dQ = ge
dD:
	kX = m.G1
	gg = 0
	if base.B2i32(kX == gg)|base.B2i32(gf == gg) != 0 {
		goto dE
	}
	gh = bw
dF:
	k0 = m.G1
	if k0 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	la = m.G1
	if la == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = cu
		C = aV
		D = aW
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 5
		goto a
	}
	d = gj
	goto az
dy:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 8
	kL = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(gd)))
	kN = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	bw = kM
	ge = kN
	goto dz
dH:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bw
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = dQ
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 8
	gj = 0
	goto q
dA:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	gf = kU
	goto dB
dC:
	m.StepsLeft = b - 1
	kW = Fn5948(m, bw)
	a = m.M
	b = m.StepsLeft
	dQ = kW
	goto dD
dE:
	m.StepsLeft = b - 1
	kY = Fn7447(m, dQ, bw)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dH
	}
	gh = kY
	goto dF
dG:
	gj = gh
	goto q
aA:
	gk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	lc = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = base.B2i32(gk <= lc)
	ab = gk
	goto aB
aC:
	gl = ld
	goto aD
aE:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(X == 6) != 0 {
		goto dI
	}
	gn = bx
dJ:
	ac = gn
	goto aF
dI:
	gm = 1
	m.StepsLeft = b - 1
	lf = Fn7455(m, d, 16949661, gm)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == gm {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = bx
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 6
		goto a
	}
	gn = lf
	goto dJ
aG:
	m.StepsLeft = b - 1
	li = Fn7455(m, d, ar, am)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 7
		goto a
	}
	dR = li
	goto aH
aI:
	m.StepsLeft = b - 1
	ll = Fn4652(m, j, d)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = dR
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 8
		goto a
	}
	aA = ll
	goto aJ
aK:
	aX = am
	goto aL
aM:
	if aX != 0 {
		aB = al
		goto aX
	}
	if r != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	lp = Fn7835(m, p)
	a = m.M
	b = m.StepsLeft
	gp = lp
dL:
	by = base.B2i32(gp != aA)
	goto aN
dK:
	gp = q
	goto dL
aO:
	if by != 0 {
		goto aT
	}
	if k != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 32
	dk = -1
	goto h
aQ:
	ls = m.G1
	if ls == 2 {
		goto dM
	}
	cv = 16906494
	dT = 32
	dU = d
dN:
	lA = m.G1
	if lA == 2 {
		goto dO
	}
	dV = 0
dP:
	lH = m.G1
	gq = 0
	if base.B2i32(lH == gq)|base.B2i32(dV == gq) != 0 {
		goto dQ
	}
	dW = cv
dR:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(dV == 1) != 0 {
		goto dS
	}
dT:
	lM = m.G1
	if lM == 0 {
		goto dU
	}
dV:
	lW = m.G1
	if lW == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 9
		goto a
	}
	goto aR
dM:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 12
	lw = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	ly = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	cv = lx
	dT = ly
	dU = lz
	goto dN
r:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = gt
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gs
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	goto dV
dO:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	dV = lG
	goto dP
dQ:
	m.StepsLeft = b - 1
	lI = Fn3993(m, cv, dT, dU)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		gs = cv
		gt = 0
		goto r
	}
	dW = lI
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn4016(m, dW)
	a = m.M
	b = m.StepsLeft
	gr = 1
	lL = m.G1
	if lL == gr {
		gs = dW
		gt = gr
		goto r
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gu = 0
	lZ = m.G1
	if lZ == 2 {
		goto dW
	}
	bz = aA
	gw = gu
dX:
	md = m.G1
	if md == 2 {
		goto dY
	}
	gx = gu
dZ:
	mk = m.G1
	if mk == 0 {
		goto d0
	}
	dY = gw
d1:
	mm = m.G1
	gy = 0
	if base.B2i32(mm == gy)|base.B2i32(gx == gy) != 0 {
		goto d2
	}
	gz = bz
d3:
	mp = m.G1
	if mp == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mz = m.G1
	if mz == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 10
		goto a
	}
	cw = gB
	goto aV
dW:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(gv)))
	mc = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bz = mb
	gw = mc
	goto dX
d5:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bz
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = dY
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	gB = 0
	goto s
dY:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	gx = mj
	goto dZ
d0:
	m.StepsLeft = b - 1
	ml = Fn5948(m, bz)
	a = m.M
	b = m.StepsLeft
	dY = ml
	goto d1
d2:
	m.StepsLeft = b - 1
	mn = Fn7447(m, dY, bz)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto d5
	}
	gz = mn
	goto d3
d4:
	gB = gz
	goto s
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	da = cw
	db = aA
	bL = d
	bM = ac
	bN = ab
	bO = aX
	bP = W
	bQ = Y
	bR = l
	goto g
aY:
	gC = d + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	mC = base.B2i32(gD&32 == 0)
	if gD&32 == 0 {
		goto d6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = mD
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cx = c + 152
	cy = mC
	goto aZ
d6:
	gE = gC
	goto d7
a0:
	m.StepsLeft = b - 1
	mF = Fn7982(m, 2421, cx, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cx
		B = d
		C = ac
		D = ab
		E = cy
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 11
		goto a
	}
	dZ = mF
	goto a1
a2:
	cz = dZ
	goto a3
a4:
	if cz != 0 {
		ah = aB
		gQ = cz
		bF = cy
		goto bq
	}
	gF = *(*int32)(unsafe.Add(a, _consts[63]))
	d0 = gF
	bA = base.B2i32(gF != 44)
	goto a5
a6:
	if bA != 0 {
		gJ = aB
		cE = d0
		cF = bA
		goto bi
	}
	cA = base.B2i32(o == 2)
	goto a7
a8:
	if cA != 0 {
		bC = aB
		cD = cA
		bD = bA
		goto i
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	mL = base.B2i32(gG&32 == 0)
	if gG&32 == 0 {
		goto d8
	}
	mM = *(*int32)(unsafe.Add(a, uint32(s)))
	gH = mM
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gH
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cB = c + 152
	aY = mL
	goto a9
d8:
	gH = s
	goto d9
ba:
	m.StepsLeft = b - 1
	mO = Fn7982(m, 2310, cB, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 12
		goto a
	}
	bB = mO
	goto bb
bc:
	if bB != 0 {
		bC = aB
		cD = bB
		bD = aY
		goto i
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = mR
	goto bd
be:
	m.StepsLeft = b - 1
	mT = Fn7488(m, cC, o)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cC
		A = bB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 13
		goto a
	}
	gI = mT
	goto bf
bg:
	at = 1
	a9 = d
	ba = ac
	bb = ab
	bc = aY
	bd = W
	be = Y
	aQ = 0
	bf = l
	goto b
bh:
	if k != 0 {
		cH = bC
		cI = cD
		bE = bD
		goto bo
	}
	eE = bC
	eF = d
	eG = ac
	eH = ab
	eI = bD
	eJ = W
	eK = Y
	eL = l
	goto k
bj:
	gK = base.B2i32(k == 0)
	if k == 0 {
		eE = gK
		eF = d
		eG = ac
		eH = ab
		eI = cF
		eJ = W
		eK = Y
		eL = l
		goto k
	}
	d1 = gK
	goto bk
bl:
	mZ = m.G1
	if mZ == 2 {
		goto ea
	}
	cG = 16906494
	d3 = cE
	d4 = d
eb:
	m7 = m.G1
	if m7 == 2 {
		goto ec
	}
	d5 = 0
ed:
	ne = m.G1
	gL = 0
	if base.B2i32(ne == gL)|base.B2i32(d5 == gL) != 0 {
		goto ee
	}
	d6 = cG
ef:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d5 == 1) != 0 {
		goto eg
	}
eh:
	nj = m.G1
	if nj == 0 {
		goto ei
	}
ej:
	nt = m.G1
	if nt == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = d1
		A = cE
		B = d
		C = ac
		D = ab
		E = cF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 14
		goto a
	}
	goto bm
ea:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 12
	m3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	cG = m4
	d3 = m5
	d4 = m6
	goto eb
t:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gO
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gN
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d4
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	goto ej
ec:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	d5 = nd
	goto ed
ee:
	m.StepsLeft = b - 1
	nf = Fn3993(m, cG, d3, d4)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		gN = cG
		gO = 0
		goto t
	}
	d6 = nf
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn4016(m, d6)
	a = m.M
	b = m.StepsLeft
	gM = 1
	ni = m.G1
	if ni == gM {
		gN = d6
		gO = gM
		goto t
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if U == 0 {
		dc = cH
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gP != 0 {
		dc = gP
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	at = 5
	a9 = d
	ba = ac
	bb = ab
	bc = bE
	bd = W
	be = Y
	aQ = h
	bf = l
	goto b
br:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cJ = base.B2i32(nx&61440 != 40960)
	goto bs
bt:
	if cJ != 0 {
		eu = ah
		c3 = cJ
		c4 = ac
		c5 = ab
		c6 = bF
		c7 = W
		c8 = Y
		c9 = l
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if r != 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	nz = Fn7835(m, p)
	a = m.M
	b = m.StepsLeft
	gR = nz
el:
	cK = gR
	goto bu
ek:
	gR = q
	goto el
bv:
	m.StepsLeft = b - 1
	nB = Fn4667(m, j, d, cK)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = cK
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 15
		goto a
	}
	d8 = nB
	goto bw
bx:
	m.StepsLeft = b - 1
	nE = Fn4187(m, d, g)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = d8
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 16
		goto a
	}
	aC = nE
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aC
	gS = aC + 16
	nH = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if nI&32 != 0 {
		goto em
	}
	gT = gS
en:
	aj = gT
	bG = nH
	goto bA
em:
	nJ = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = nJ
	goto en
bB:
	gU = 0
	nL = m.G1
	if nL == 2 {
		goto eo
	}
	cL = aC
	gW = gU
ep:
	nS = m.G1
	if nS != 0 {
		goto eq
	}
	d9 = 0
er:
	nT = m.G1
	nU = m.G1
	if nU == 2 {
		goto es
	}
	gX = gU
et:
	if base.B2i32(nT == 0)|base.B2i32(gX == 0) != 0 {
		goto eu
	}
	ea = cL
ev:
	n3 = m.G1
	if n3 == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	of = m.G1
	if of == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = aC
		B = d
		C = ac
		D = aj
		E = bG
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 17
		goto a
	}
	g1 = g0
	goto bC
ex:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cL
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = d9
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	g0 = 0
	goto u
eo:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 8
	nP = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	nR = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	cL = nQ
	gW = nR
	goto ep
eq:
	d9 = gW
	goto er
es:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	gX = n0
	goto et
eu:
	m.StepsLeft = b - 1
	n1 = Fn3462(m, cL)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ex
	}
	ea = n1
	goto ev
ew:
	if ea < 0 {
		eb = d9
		goto v
	}
	gY = ea & 16777215
	n4 = *(*int32)(unsafe.Add(a, _consts[60]))
	if n4 <= gY {
		eb = 0
		goto v
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(gY<<4)+uint32(_consts[61])))
	eb = n5
v:
	g0 = eb
	goto u
bD:
	ec = bG + aj
	oh = base.B2i32(uint32(ec) <= uint32(aj))
	if uint32(ec) <= uint32(aj) {
		cN = aj
		ed = oh
		goto w
	}
	cM = aj
	g2 = bG
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	g4 = base.B2i32(g3 != 47)
	if g3 != 47 {
		cN = cM
		ed = g4
		goto w
	}
	g5 = 1
	g6 = g2 - g5
	if g6 != 0 {
		cM = cM + g5
		g2 = g6
		goto ey
	}
	cN = ec
	ed = g4
w:
	g7 = cN - aj
	ak = cN
	cO = base.B2i32(g7 <= 0)
	an = g7
	cP = ed
	goto bE
bF:
	if cO != 0 {
		a2 = cO
		a3 = aj
		a4 = W
		a5 = cP
		a6 = l
		goto b3
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aZ = oj
	goto bG
bH:
	g8 = 0
	ol = m.G1
	if ol == 2 {
		goto ez
	}
	cQ = aZ
	ha = g8
eA:
	os = m.G1
	if os != 0 {
		goto eB
	}
	ee = 0
eC:
	ot = m.G1
	ou = m.G1
	if ou == 2 {
		goto eD
	}
	hb = g8
eE:
	if base.B2i32(ot == 0)|base.B2i32(hb == 0) != 0 {
		goto eF
	}
	ef = cQ
eG:
	oD = m.G1
	if oD == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oP = m.G1
	if oP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aj
		E = an
		F = c
		G = W
		H = cP
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 18
		goto a
	}
	as = he
	goto bI
eI:
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = 0
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 4
	oL = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = ee
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 8
	he = 0
	goto x
ez:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 8
	op = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(g9)))
	or = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	cQ = oq
	ha = or
	goto eA
eB:
	ee = ha
	goto eC
eD:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	hb = oA
	goto eE
eF:
	m.StepsLeft = b - 1
	oB = Fn3462(m, cQ)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto eI
	}
	ef = oB
	goto eG
eH:
	if ef < 0 {
		eg = ee
		goto y
	}
	hc = ef & 16777215
	oE = *(*int32)(unsafe.Add(a, _consts[60]))
	if oE <= hc {
		eg = 0
		goto y
	}
	oF = *(*int32)(unsafe.Add(a, uint32(hc<<4)+uint32(_consts[61])))
	eg = oF
y:
	he = eg
	goto x
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hf
	cR = hf
	goto bK
bL:
	hg = 0
	oS = m.G1
	if oS == 2 {
		goto eJ
	}
	cS = cR
	ei = hg
	cT = an
eK:
	o0 = m.G1
	if o0 == 2 {
		goto eL
	}
	ej = hg
eM:
	o7 = m.G1
	hh = 0
	if base.B2i32(o7 == hh)|base.B2i32(ej == hh) != 0 {
		goto eN
	}
	cU = cT
eO:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(ej == 1) != 0 {
		goto eP
	}
eQ:
	pc = m.G1
	if pc == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pm = m.G1
	if pm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = cR
		E = an
		F = c
		G = W
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 19
		goto a
	}
	aD = hl
	goto bM
eJ:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(eh)))
	oY = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	cS = oX
	ei = oY
	cT = oZ
	goto eK
A:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = hk
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = cS
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = hj
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	hl = 0
	goto z
eL:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	ej = o6
	goto eM
eN:
	m.StepsLeft = b - 1
	o8 = Fn7512(m, cS, ei, cT)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		hj = cT
		hk = 0
		goto A
	}
	cU = o8
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn7498(m, cU, cS)
	a = m.M
	b = m.StepsLeft
	hi = 1
	pb = m.G1
	if pb == hi {
		hj = cU
		hk = hi
		goto A
	}
	goto eQ
eR:
	hl = cU
	goto z
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aD
	po = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = po
	goto bO
bP:
	m.StepsLeft = b - 1
	pq = Fn3494(m, aN, aD)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 20
		goto a
	}
	a0 = pq
	goto bQ
bR:
	if a0 == 0 {
		goto eS
	}
	pt = *(*int32)(unsafe.Add(a, uint32(a0+68)))
	hm = pt & 16777215
eT:
	a1 = base.B2i32(hm != 2)
	goto bS
eS:
	hm = 0
	goto eT
bT:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(X == 21) != 0 {
		goto eU
	}
	bH = a0
eV:
	py = m.G1
	pz = m.G1
	if pz != 0 {
		goto eW
	}
	cV = base.B2i32(bH != 2)
eX:
	if cV != 0 {
		goto eY
	}
	ho = 1
eZ:
	if ho != 0 {
		goto e0
	}
	cW = bH
e1:
	pD = m.G1
	if pD != 0 {
		goto e2
	}
	hq = 0
	if cW < hq {
		el = hq
		goto B
	}
	hr = cW & 16777215
	pE = *(*int32)(unsafe.Add(a, _consts[60]))
	if pE <= hr {
		el = 0
		goto B
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hr<<4)+uint32(_consts[61])))
	el = pF
B:
	hs = el
e3:
	bI = hs
	ht = cV
	goto bU
eU:
	m.StepsLeft = b - 1
	pw = Fn3462(m, aN)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = a0
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 21
		goto a
	}
	bH = pw
	goto eV
eW:
	cV = aN
	goto eX
eY:
	ho = py
	goto eZ
e0:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(X == 22) != 0 {
		goto e4
	}
	hp = bH
e5:
	cW = hp
	goto e1
e4:
	m.StepsLeft = b - 1
	pB = Fn3462(m, aD)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bH
		D = aD
		E = an
		F = c
		G = cV
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 22
		goto a
	}
	hp = pB
	goto e5
e2:
	hs = cW
	goto e3
bV:
	pH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bJ = pH
	cX = base.B2i32(bI == as)
	goto bW
bX:
	hu = pI
	goto bY
bZ:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(X == 23) != 0 {
		goto e6
	}
	eq = bJ
e7:
	qd = m.G1
	if qd == 0 {
		goto e8
	}
e9:
	er = eq
	goto b0
e6:
	pK = m.G1
	if pK == 2 {
		goto fa
	}
	cY = bJ
	en = as
	eo = bI
fb:
	pS = m.G1
	pT = m.G1
	if pT == 2 {
		goto fc
	}
	hv = 0
fd:
	if base.B2i32(pS == 0)|base.B2i32(hv == 0) != 0 {
		goto fe
	}
	hx = cY
ff:
	p2 = m.G1
	if p2 == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qc = m.G1
	if qc == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bI
		D = bJ
		E = an
		F = c
		G = cX
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 23
		goto a
	}
	eq = hy
	goto e7
fa:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 12
	pO = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(em)))
	pQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(em)+8))
	cY = pP
	en = pQ
	eo = pR
	goto fb
fh:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = hw
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cY
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = eo
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	hy = 0
	goto C
fc:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	hv = pZ
	goto fd
fe:
	hw = 0
	m.StepsLeft = b - 1
	p0 = Fn7446(m, cY, en, eo, hw, 2)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto fh
	}
	hx = p0
	goto ff
fg:
	hy = hx
	goto C
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eq
	goto e9
b1:
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto b2
b4:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cZ = base.B2i32(qg == 0)
	a7 = -1
	goto b5
b6:
	m.StepsLeft = b - 1
	qi = Fn4334(m, i, e, ak, d, j, k, cZ)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cZ
		A = ak
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 24
		goto a
	}
	a8 = qi
	goto b7
b8:
	if a8 != 0 {
		hK = ak
		c2 = a7
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 152
	ql = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = ql
	goto b9
ca:
	hz = 0
	qn = m.G1
	if qn == 2 {
		goto fi
	}
	aO = c0
	hB = hz
fj:
	qu = m.G1
	if qu == 2 {
		goto fk
	}
	hC = hz
fl:
	qB = m.G1
	if qB == 0 {
		goto fm
	}
	es = hB
fn:
	qD = m.G1
	if qD == 0 {
		goto fo
	}
	et = es
fp:
	qF = m.G1
	hD = 0
	if base.B2i32(qF == hD)|base.B2i32(hC == hD) != 0 {
		goto fq
	}
	hF = aO
fr:
	hG = hF
fs:
	qI = m.G1
	if qI == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qS = m.G1
	if qS == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c0
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 25
		goto a
	}
	c1 = hI
	goto cb
fi:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 8
	qr = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(hA)))
	qt = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	aO = qs
	hB = qt
	goto fj
fu:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aO
	*(*int32)(unsafe.Add(a, uint32(hH)+4)) = et
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	hI = 0
	goto D
fk:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	hC = qA
	goto fl
fm:
	qC = *(*int32)(unsafe.Add(a, uint32(aO)))
	es = base.B2i32(qC&18432 == 2048)
	goto fn
fo:
	if es != 0 {
		hG = aO
		goto fs
	}
	m.StepsLeft = b - 1
	qE = Fn5948(m, aO)
	a = m.M
	b = m.StepsLeft
	et = qE
	goto fp
fq:
	hE = 1
	m.StepsLeft = b - 1
	qG = Fn7422(m, et, aO, hE)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == hE {
		goto fu
	}
	hF = qG
	goto fr
ft:
	hI = hG
	goto D
cc:
	m.StepsLeft = b - 1
	qU = Fn4667(m, j, d, c1)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c1
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 26
		goto a
	}
	goto cd
ce:
	hJ = a7
	goto cf
ch:
	at = base.B2i32(a8 != 0)
	a9 = d
	ba = a2
	bb = a3
	bc = c2
	bd = a4
	be = a5
	aQ = c2
	bf = a6
	goto b
cj:
	hL = 0
	qZ = m.G1
	if qZ == 2 {
		goto fv
	}
	aP = d
	hN = hL
fw:
	q6 = m.G1
	if q6 == 2 {
		goto fx
	}
	hO = hL
fy:
	rd = m.G1
	if rd == 0 {
		goto fz
	}
	ev = hN
fA:
	rf = m.G1
	if rf == 0 {
		goto fB
	}
	ew = ev
fC:
	rh = m.G1
	hP = 0
	if base.B2i32(rh == hP)|base.B2i32(hO == hP) != 0 {
		goto fD
	}
	hR = aP
fE:
	hS = hR
fF:
	rk = m.G1
	if rk == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ru = m.G1
	if ru == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = eu
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 27
		goto a
	}
	bK = hU
	goto ck
fv:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hM)))
	q5 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	aP = q4
	hN = q5
	goto fw
fH:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aP
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = ew
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 8
	hU = 0
	goto E
fx:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	hO = rc
	goto fy
fz:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	ev = base.B2i32(re&18432 == 2048)
	goto fA
fB:
	if ev != 0 {
		hS = aP
		goto fF
	}
	m.StepsLeft = b - 1
	rg = Fn5948(m, aP)
	a = m.M
	b = m.StepsLeft
	ew = rg
	goto fC
fD:
	hQ = 1
	m.StepsLeft = b - 1
	ri = Fn7422(m, ew, aP, hQ)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == hQ {
		goto fH
	}
	hR = ri
	goto fE
fG:
	hU = hS
	goto E
cl:
	m.StepsLeft = b - 1
	rw = Fn4667(m, j, bK, bK)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = bK
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 28
		goto a
	}
	hV = rw
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto co
cp:
	at = 0
	a9 = bL
	ba = bM
	bb = bN
	bc = bO
	bd = bP
	be = bQ
	aQ = h
	bf = bR
	goto b
cq:
	rB = m.G1
	if rB == 2 {
		goto fI
	}
	dj = 16906494
	ez = 44
	eA = bS
fJ:
	rJ = m.G1
	if rJ == 2 {
		goto fK
	}
	eB = 0
fL:
	rQ = m.G1
	hW = 0
	if base.B2i32(rQ == hW)|base.B2i32(eB == hW) != 0 {
		goto fM
	}
	eC = dj
fN:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(eB == 1) != 0 {
		goto fO
	}
fP:
	rV = m.G1
	if rV == 0 {
		goto fQ
	}
fR:
	r5 = m.G1
	if r5 == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = dc
		A = ex
		B = bS
		C = dd
		D = de
		E = df
		F = c
		G = dg
		H = dh
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = di
		R = U
		S = s
		T = 29
		goto a
	}
	goto cr
fI:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 12
	rF = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = *(*int32)(unsafe.Add(a, uint32(ey)))
	rH = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	dj = rG
	ez = rH
	eA = rI
	goto fJ
F:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = hZ
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = hY
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = eA
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 12
	goto fR
fK:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	eB = rP
	goto fL
fM:
	m.StepsLeft = b - 1
	rR = Fn3993(m, dj, ez, eA)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		hY = dj
		hZ = 0
		goto F
	}
	eC = rR
	goto fN
fO:
	m.StepsLeft = b - 1
	Fn4016(m, eC)
	a = m.M
	b = m.StepsLeft
	hX = 1
	rU = m.G1
	if rU == hX {
		hY = eC
		hZ = hX
		goto F
	}
	goto fP
fQ:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	h0 = 1
	h1 = -1
	goto cu
cv:
	r9 = base.B2i32(at == 0)
	if at == 0 {
		bo = V
		fk = at
		fl = r9
		fm = a9
		cf = ba
		ao = bb
		dv = bc
		au = bd
		av = be
		fn = n
		h = aQ
		l = bf
		goto W
	}
	goto cw
cx:
	if at == 5 {
		dk = n
		goto h
	}
	h2 = aQ
	goto cy
cz:
	m.G0 = c + 160
	m.StepsLeft = b
	return dk
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dD, dE, dF, dG, dH, i, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, d, ar, R, D, h, H, j, F int32
	var g, n, b7, b8, b9, ca, a7, cb, cc, dZ, d0, d1, d2, d3, d4, d5 int32
	var o, d6, d7, cd, as, d8, d9, ea, ce, cf, eb, cg, a8, at, au, b int32
	var a9, ba, k, av, ec, ch, ed, ee, e, ef, bb, eg, ci, cj, ck, cl int32
	var eh, cm, ei, ej, bc, aw, bd, be, ax, ek, el, cn, em, f, en, eo int32
	var co, cp, bf, ep, eq, cq, cr, bg, ay, az, er, es, et, bh, cs, ct int32
	var eu, ev, cu, cv, ew, bi, aA, ex, cw, ey, L, bj, ez, aa, eA, bk int32
	var ab, eB, eC, bl, eD, cx, eE, cy, aB, ac, S, bm, eF, eG, eH, aC int32
	var eI, bn, T, U, p, q, eJ, bo, cz, cA, aD, ad, eK, ae, eL, eM int32
	var eN, bp, eO, eP, cB, cC, eQ, cD, eR, cE, cF, bq, aE, eS, cG, eT int32
	var eU, af, eV, cH, cI, cJ, br, bs, eW, eX, aF, eY, eZ, cK, aG, aH int32
	var e0, V, e1, e2, e3, ag, cL, e4, N, cM, e5, e6, r, aI, ah, I int32
	var cN, cO, bt, bu, e7, cP, bv, bw, ai, aj, cQ, e8, cR, cS, cT, aJ int32
	var bx, by, bz, cU, bA, cV, aK, e9, cW, aL, bB, aM, aN, fa, aO, bC int32
	var cX, fb, cY, fc, O, ak, W, bD, bE, fd, cZ, aP, aQ, aR, bF, bG int32
	var fe, ff, aS, al, am, aT, K, fg, fh, fi, bH, aU, bI, fj, fk, fl int32
	var E, fm, fn, c0, c1, c2, bJ, fo, c3, bK, bL, bM, fp, c4, fq, fr int32
	var P, fs, c5, aV, ft, bN, bO, bP, fu, c6, c7, fv, fw, an, fx, bQ int32
	var c8, c9, da, bR, bS, aW, aX, aY, fy, ao, fz, bT, bU, fA, fB, db int32
	var dc, dd, de, df, aZ, a0, a1, G, X, Q, Y, fC, fD, bV, fE, bW int32
	var bX, dg, dh, a2, Z, a3, a4, fF, ap, fG, fH, fI, bY, fJ, fK, di int32
	var fL, fM, dj, a5, fN, dk, fO, fP, aq, fQ, bZ, dl, dm, dn, b0, b1 int32
	var b2, fR, fS, b3, fT, fU, do, a6, fV, fW, dp, fX, fY, dq, dr, fZ int32
	var ds, b4, b5, b6, f0, dt, f1, f2, du, dv, dw, f3, f4, f5, dx, dy int32
	var s, t, u, v, w, x, y, z, A, B, C, f6, f7, f8, f9, ga int32
	var gb, l, gc, gd, ge int32
	var dz, dA, dB, gf, gg, dC, gh, gi int64
	_ = fa
	J = 0
	dD = m.G1
	if dD == 2 {
		goto n
	}
	d = l0
	ar = l1
	R = l2
	D = l3
	h = l4
	H = l5
	j = l6
	F = l7
	g = l8
	n = l9
	b7 = J
	b8 = J
	b9 = J
	ca = J
	a7 = J
	cb = J
	cc = J
o:
	dZ = m.G1
	if dZ == 2 {
		goto p
	}
	o = J
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
	at = ar
	au = b7
	b = b8
	a9 = b9
	ba = ca
	k = cb
	av = cc
s:
	ec = m.G1
	ch = 0
	if base.B2i32(ec == ch)|base.B2i32(o == ch) != 0 {
		goto t
	}
	e = ba
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	aw = at
	bd = au
	be = a9
	ax = a7
w:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	f = aw
y:
	en = m.G1
	if en == 0 {
		goto z
	}
	bg = bd
	ay = be
	az = ax
A:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	et = m.G1
	if et == 0 {
		goto D
	}
	bi = bg
	aA = ay
E:
	ex = m.G1
	if ex == 0 {
		goto F
	}
	L = aA
	bj = az
G:
	ez = m.G1
	if ez == 0 {
		goto H
	}
	aB = D
	ac = bi
	S = L
	bm = bj
I:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	aC = bm
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	T = aB
	U = ac
	p = S
	q = aC
b:
	eJ = m.G1
	if eJ == 0 {
		goto M
	}
	aD = T
	ad = U
N:
	eK = m.G1
	if eK == 0 {
		goto O
	}
	ae = aD
P:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
R:
	eN = m.G1
	if eN == 0 {
		br = ae
		bs = ad
		goto i
	}
	bp = ae
S:
	eO = m.G1
	if eO == 0 {
		goto T
	}
	bq = bp
	aE = ad
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	af = aE
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	cJ = bq
Y:
	br = cJ
	bs = af
i:
	eW = m.G1
	if eW == 0 {
		goto Z
	}
	aF = br
aa:
	eY = m.G1
	if eY == 0 {
		goto ab
	}
	aG = aF
	aH = bs
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	aP = aG
	aQ = h
	aR = j
	bF = aH
	bG = p
ae:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(o == 6) != 0 {
		goto af
	}
ag:
	aS = aP
	al = aQ
	am = aR
	aT = bF
	K = bG
e:
	fg = m.G1
	if fg == 0 {
		goto ah
	}
	aU = aS
	bI = aT
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(o == 7) != 0 {
		goto aj
	}
	E = bI
ak:
	fm = m.G1
	if fm == 0 {
		goto al
	}
	bK = aU
	bL = al
	bM = am
am:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(o == 8) != 0 {
		goto an
	}
	P = bL
ao:
	fs = m.G1
	if fs == 0 {
		goto ap
	}
	bO = bK
	bP = bM
aq:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(o == 9) != 0 {
		goto ar
	}
	an = P
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	c9 = bO
	da = bP
au:
	bR = c9
	bS = an
	aW = da
	aX = E
	aY = K
j:
	fy = m.G1
	if fy == 0 {
		goto av
	}
	dc = bR
	dd = bS
	de = aW
	df = k
aw:
	aZ = dc
	a0 = dd
	a1 = de
	G = aX
	X = aY
	Q = q
	Y = df
f:
	fC = m.G1
	if fC == 0 {
		goto ax
	}
	bV = aZ
ay:
	fE = m.G1
	if fE == 0 {
		goto az
	}
	a2 = f
	Z = bV
	a3 = a0
	a4 = a1
aA:
	fF = m.G1
	if fF == 0 {
		goto aB
	}
	ap = a2
aC:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	fI = m.G1
	if fI == 0 {
		b0 = ap
		b1 = Z
		b2 = g
		goto k
	}
	bY = ap
aF:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	a5 = bY
aH:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 11) != 0 {
		goto aI
	}
	aq = a5
aJ:
	fQ = m.G1
	if fQ == 0 {
		goto aK
	}
	dm = Z
	dn = g
aL:
	b0 = aq
	b1 = dm
	b2 = dn
k:
	fR = m.G1
	if fR == 0 {
		goto aM
	}
	b3 = b0
aN:
	fT = m.G1
	if fT == 0 {
		goto aO
	}
	b4 = b3
	b5 = b1
	b6 = a3
aP:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(o == 12) != 0 {
		goto aQ
	}
c:
	f2 = m.G1
	if f2 == 0 {
		goto aR
	}
g:
	f5 = m.G1
	if f5 == 0 {
		goto aS
	}
aT:
	m.StepsLeft = c
	return
n:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 68
	dH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dI
	ar = dY
	R = dJ
	D = dK
	h = dL
	H = dM
	j = dN
	F = dO
	g = dP
	n = dQ
	b7 = dR
	b8 = dS
	b9 = dT
	ca = dU
	a7 = dV
	cb = dW
	cc = dX
	goto o
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = C
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = av
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 68
	m.StepsLeft = c
	return
p:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	o = d5
	goto q
r:
	d7 = m.G0
	cd = d7 - 80
	m.G0 = cd
	as = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ce = base.B2i32(ea&16 == as)
	if ce == as {
		goto aU
	}
	cg = ce
	a8 = as
aV:
	at = a8 + 44
	au = as
	b = cd
	a9 = cg
	ba = a8
	k = d8
	av = d9
	goto s
aU:
	cf = d + 8
	eb = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = cf
	a8 = eb
	goto aV
t:
	m.StepsLeft = c - 1
	ed = Fn5309(m, at, 36)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = at
		t = D
		u = h
		v = j
		w = g
		x = au
		y = a9
		z = ba
		A = a7
		B = k
		C = 0
		goto a
	}
	e = ed
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bb = d + 8
	eg = *(*int32)(unsafe.Add(a, uint32(bb)))
	ci = eg + 68
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj + 1
	dz = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = dz
	ck = 16
	*(*int64)(unsafe.Add(a, uint32(e+ck))) = dz
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cj
	cl = e + 32
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = eh & 192
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(cm)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ei&ck != 0 {
		goto aW
	}
	bc = au
aX:
	aw = bc + 44
	bd = bc
	be = cm
	ax = bb
	goto w
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = ej
	goto aX
x:
	m.StepsLeft = c - 1
	el = Fn5309(m, aw, 36)
	a = m.M
	c = m.StepsLeft
	cn = 1
	em = m.G1
	if em == cn {
		s = aw
		t = D
		u = h
		v = j
		w = g
		x = bd
		y = be
		z = e
		A = ax
		B = k
		C = cn
		goto a
	}
	f = el
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	eo = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = eo + 68
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp + 1
	dA = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = dA
	*(*int64)(unsafe.Add(a, uint32(f+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cp
	bf = f + 32
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	eq = ep & 192
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(eq)
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cr = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	bg = bf
	ay = cr
	az = cq
	goto A
B:
	m.StepsLeft = c - 1
	Fn5492(m, d, ay, j, e, f, n)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == 1 {
		s = f
		t = D
		u = h
		v = j
		w = g
		x = bg
		y = ay
		z = e
		A = az
		B = k
		C = 2
		goto a
	}
	goto C
D:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh != 0 {
		goto aY
	}
	cv = bh
aZ:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	ew = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bi = cv
	aA = ew
	goto E
aY:
	cs = F + 12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = bh
	eu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cs))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cu = ev + 8
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	cv = cu
	goto aZ
F:
	if aA != 0 {
		cw = 0
		ey = *(*int32)(unsafe.Add(a, uint32(f+28)))
		L = base.B2i32(ey == cw)
		bj = cw
		goto G
	}
	aZ = D
	a0 = h
	a1 = j
	G = 0
	X = aA
	Q = az
	Y = k
	goto f
H:
	if L != 0 {
		T = D
		U = bi
		p = L
		q = bj
		goto b
	}
	aa = 0
	eA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(eA+80)))
	if bk == aa {
		T = D
		U = bk
		p = L
		q = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if ab == 0 {
		T = D
		U = ab
		p = L
		q = aa
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if eB&32 != 0 {
		goto a0
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	bl = eC
a1:
	eD = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if eD == 0 {
		T = D
		U = bl
		p = L
		q = aa
		goto b
	}
	cx = b + 48
	m.StepsLeft = c - 1
	Fn5387(m, cx, n, D)
	a = m.M
	c = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R == 68 {
		goto a2
	}
	cy = 16802359
a3:
	aB = cy
	ac = eE
	S = cx
	bm = aa
	goto I
a0:
	bl = ab + 12
	goto a1
a2:
	cy = 16862382
	goto a3
J:
	m.StepsLeft = c - 1
	eG = Fn5415(m, d, ac, S, aB)
	a = m.M
	c = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		s = f
		t = aB
		u = h
		v = j
		w = g
		x = ac
		y = S
		z = e
		A = bm
		B = k
		C = 3
		goto a
	}
	aC = eG
	goto K
L:
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bn != 0 {
		T = bn
		U = ac
		p = S
		q = aC
		goto b
	}
	aZ = bn
	a0 = h
	a1 = j
	G = 0
	X = S
	Q = aC
	Y = k
	goto f
M:
	bo = F + 12
	cz = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = cz
	*(*int32)(unsafe.Add(a, uint32(bo))) = e
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = e
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	aD = base.B2i32(h == cA)
	ad = bo
	goto N
O:
	if aD != 0 {
		bp = aD
		goto S
	}
	ae = b + 32
	goto P
Q:
	m.StepsLeft = c - 1
	Fn5335(m, d, h, ae, g, n)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		s = f
		t = ae
		u = h
		v = j
		w = g
		x = ad
		y = p
		z = e
		A = q
		B = k
		C = 4
		goto a
	}
	goto R
T:
	if g != 0 {
		br = bp
		bs = ad
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = eP - -64
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC != 0 {
		goto a4
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cD = eQ + 36
	eR = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD
	cF = eR
a5:
	bq = cE
	aE = cF
	goto U
a4:
	cE = cB
	cF = cC
	goto a5
V:
	cG = 0
	m.StepsLeft = c - 1
	eT = Fn5305(m, d, aE, -1, 14, cG, cG)
	a = m.M
	c = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		s = f
		t = bq
		u = h
		v = j
		w = g
		x = aE
		y = p
		z = e
		A = q
		B = k
		C = 5
		goto a
	}
	af = eT
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = cH
	cI = cH + 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	cJ = cI
	goto Y
Z:
	eX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aF = eX
	goto aa
ab:
	if aF != 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
		cK = *(*int32)(unsafe.Add(a, uint32(eZ+80)))
		aG = base.B2i32(cK == 0)
		aH = cK
		goto ac
	}
	bR = aF
	bS = h
	aW = j
	aX = 0
	aY = p
	goto j
ad:
	if aG != 0 {
		aS = aG
		al = h
		am = j
		aT = aH
		K = p
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	e1 = base.B2i32(V == 0)
	if V == 0 {
		aS = e1
		al = h
		am = j
		aT = V
		K = p
		goto e
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if e2&32 != 0 {
		goto a6
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(V+20)))
	ag = e3
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	e4 = base.B2i32(cL == 0)
	if cL == 0 {
		aS = e4
		al = h
		am = j
		aT = ag
		K = p
		goto e
	}
	if h != 0 {
		goto a8
	}
	if R == 68 {
		goto a9
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gg
	bD = ag
	bE = p
l:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 68 {
		goto ba
	}
	cZ = 16871288
bb:
	aP = cZ
	aQ = fd
	aR = b + 16
	bF = bD
	bG = bE
	goto ae
a6:
	ag = V + 12
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn5387(m, b+16, n, h)
	a = m.M
	c = m.StepsLeft
	bD = ag
	bE = p
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bD = O
	bE = ak
	goto l
h:
	cV = 8
	aK = b + cV
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	cW = *(*int32)(unsafe.Add(a, uint32(aI+cV)))
	aL = 0
	bB = e9 - 1
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = int32(uint32(bB-aL)>>1) + aL
	aN = *(*int32)(unsafe.Add(a, uint32(cW+aM<<2)))
	if r == aN {
		goto bd
	}
	fa = base.B2i32(uint32(aN) < uint32(r))
	if uint32(aN) < uint32(r) {
		goto be
	}
	aO = aL
bf:
	if uint32(aN) < uint32(r) {
		goto bg
	}
	bC = aM - 1
bh:
	if uint32(aO) <= uint32(bC) {
		aL = aO
		bB = bC
		goto bc
	}
	cX = aO - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + N
	fb = *(*int32)(unsafe.Add(a, uint32(cW+cX<<2)))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = r - fb
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n+112))) = cY - N
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = cY
	ak = bA
	W = fc
	goto d
bj:
	cT = I - 8
	if uint32(I) < uint32(cT) {
		goto bk
	}
	aJ = cT
bl:
	bx = cN - 4
	by = I
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(by) <= uint32(aJ) {
		bA = aJ
		goto h
	}
	bz = by - 1
	cU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(r) < uint32(cU) {
		bx = bx - 4
		by = bz
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(n+112))) = bz
	O = N + bz
	ak = aJ
	W = r - cU
	goto d
a9:
	N = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	cM = 8
	e5 = *(*int32)(unsafe.Add(a, uint32(j+cM)))
	e6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	r = e5 + e6
	aI = *(*int32)(unsafe.Add(a, uint32(n+60)))
	ah = *(*int32)(unsafe.Add(a, uint32(aI+cM)))
	I = *(*int32)(unsafe.Add(a, uint32(n+112)))
	cN = ah + I<<2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(r) < uint32(cO) {
		goto bj
	}
	bt = I + 1
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(bt) < uint32(bu) {
		goto bn
	}
bo:
	O = N + I
	ak = ah
	W = r - cO
	goto d
bp:
	cP = I + 9
	if uint32(cP) < uint32(bu) {
		goto bq
	}
	bv = bu
br:
	if uint32(bv) <= uint32(bt) {
		bA = ah
		goto h
	}
	bw = ah + I<<2
	ai = I
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = bw + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(r) < uint32(cQ) {
		goto bt
	}
	if cQ == r {
		goto bu
	}
	cS = ai + 1
	if bv-1 != cS {
		bw = aj
		ai = cS
		goto bs
	}
	bA = aj
	goto h
bn:
	e7 = *(*int32)(unsafe.Add(a, uint32(bt<<2+ah)))
	if uint32(e7) <= uint32(r) {
		goto bp
	}
	goto bo
bq:
	bv = cP
	goto br
bt:
	*(*int32)(unsafe.Add(a, uint32(n+112))) = ai
	e8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	O = N + ai
	ak = aj
	W = r - e8
	goto d
bu:
	cR = ai + 1
	*(*int32)(unsafe.Add(a, uint32(n+112))) = cR
	O = N + cR
	ak = aj
	W = 0
	goto d
bk:
	aJ = 0
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = N + aM
	goto bi
be:
	aO = aM + 1
	goto bf
bg:
	bC = bB
	goto bh
ba:
	cZ = 16845981
	goto bb
af:
	m.StepsLeft = c - 1
	Fn5416(m, d, F, aR, aQ, 0, aP, q)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		s = f
		t = aP
		u = aQ
		v = aR
		w = g
		x = bF
		y = bG
		z = e
		A = q
		B = k
		C = 6
		goto a
	}
	goto ag
ah:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fh&16 != 0 {
		goto bv
	}
	bH = 0
bw:
	aU = bH + 44
	bI = bH
	goto ai
bv:
	fi = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bH = fi
	goto bw
aj:
	m.StepsLeft = c - 1
	fk = Fn5309(m, aU, 36)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		s = f
		t = aU
		u = al
		v = am
		w = g
		x = bI
		y = K
		z = e
		A = q
		B = k
		C = 7
		goto a
	}
	E = fk
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(E))) = 1
	fn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c0 = fn + 68
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2
	dC = 4294967295
	*(*int64)(unsafe.Add(a, uint32(E+24))) = dC
	*(*int64)(unsafe.Add(a, uint32(E+16))) = dC
	*(*int32)(unsafe.Add(a, uint32(E+12))) = c1
	bJ = E + 32
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	c3 = fo & 192
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bK = c3
	bL = bJ
	bM = c2
	goto am
an:
	c4 = 1
	m.StepsLeft = c - 1
	fq = Fn5308(m, d, av, k, 23, c4, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == c4 {
		s = f
		t = bK
		u = bL
		v = bM
		w = g
		x = E
		y = K
		z = e
		A = q
		B = k
		C = 8
		goto a
	}
	P = fq
	goto ao
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = P
	aV = E + 28
	ft = *(*int32)(unsafe.Add(a, uint32(aV)))
	bN = ft + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	if g != 0 {
		bR = bN
		bS = P
		aW = aV
		aX = E
		aY = K
		goto j
	}
	bO = bN
	bP = aV
	goto aq
ar:
	c6 = 9
	c7 = 0
	m.StepsLeft = c - 1
	fv = Fn5305(m, d, av, k, c6, c7, c7)
	a = m.M
	c = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		s = f
		t = bO
		u = P
		v = bP
		w = g
		x = E
		y = K
		z = e
		A = q
		B = k
		C = c6
		goto a
	}
	an = fv
	goto as
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = bQ
	c8 = bQ + 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	c9 = c8
	da = bQ
	goto au
av:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fz = base.B2i32(ao == 0)
	if ao == 0 {
		aZ = fz
		a0 = ao
		a1 = aW
		G = aX
		X = aY
		Q = q
		Y = k
		goto f
	}
	bT = F + 12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = ao
	fA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bT))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	db = fB + 8
	*(*int32)(unsafe.Add(a, uint32(db))) = bU
	dc = db
	dd = ao
	de = bT
	df = bU
	goto aw
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bV = base.B2i32(fD == 0)
	goto ay
az:
	if bV != 0 {
		goto g
	}
	bW = F + 12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bX
	*(*int32)(unsafe.Add(a, uint32(bW))) = f
	dg = bX + 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = f
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	a2 = base.B2i32(H == dh)
	Z = dg
	a3 = bW
	a4 = bX
	goto aA
aB:
	if a2 != 0 {
		bY = a2
		goto aF
	}
	ap = b + 32
	goto aC
aD:
	m.StepsLeft = c - 1
	Fn5335(m, d, H, ap, g, n)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		s = ap
		t = Z
		u = a3
		v = a4
		w = g
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 10
		goto a
	}
	goto aE
aG:
	if g != 0 {
		b0 = bY
		b1 = Z
		b2 = g
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	di = *(*int32)(unsafe.Add(a, uint32(fK - -64)))
	if di != 0 {
		goto bx
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+36)))
	dj = fM
by:
	a5 = dj
	goto aH
bx:
	dj = di
	goto by
aI:
	dk = 0
	m.StepsLeft = c - 1
	fO = Fn5305(m, d, a5, -1, 14, dk, dk)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		s = a5
		t = Z
		u = a3
		v = a4
		w = g
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 11
		goto a
	}
	aq = fO
	goto aJ
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bZ
	dl = bZ + 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	dm = dl
	dn = bZ
	goto aL
aM:
	fS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b3 = base.B2i32(fS == 0)
	goto aN
aO:
	if b3 != 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	do = *(*int32)(unsafe.Add(a, uint32(fU+80)))
	if do == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if a6 == 0 {
		goto c
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if fV&32 != 0 {
		goto bz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	dp = fW
bA:
	fX = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	if fX == 0 {
		goto c
	}
	if H == 0 {
		goto bB
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if fY == 47 {
		goto bC
	}
	m.StepsLeft = c - 1
	Fn5387(m, b+16, n, H)
	a = m.M
	c = m.StepsLeft
m:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 68 {
		goto bD
	}
	ds = 16845981
bE:
	b4 = ds
	b5 = fZ
	b6 = b + 16
	goto aP
bz:
	dp = a6 + 12
	goto bA
bB:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gi
	goto m
bC:
	dq = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if dq != 0 {
		goto bF
	}
	dr = H
bG:
	m.StepsLeft = c - 1
	Fn5387(m, b+16, n, dr)
	a = m.M
	c = m.StepsLeft
	goto m
bF:
	dr = dq
	goto bG
bD:
	ds = 16871288
	goto bE
aQ:
	dt = 1
	m.StepsLeft = c - 1
	Fn5416(m, d, F, b6, b5, dt, b4, Q)
	a = m.M
	c = m.StepsLeft
	f1 = m.G1
	if f1 == dt {
		s = b4
		t = b5
		u = b6
		v = a4
		w = b2
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 12
		goto a
	}
	goto c
aR:
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if du == 0 {
		goto g
	}
	dv = F + 12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw+4))) = du
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dv))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f4+8))) = dw
	goto g
aS:
	if G != 0 {
		goto bH
	}
bI:
	m.G0 = b + 80
	goto aT
bH:
	dx = F + 12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = G
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = G
	goto bI
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, hG, hH, hI, hJ, hK, aE, hL, hM, hN, hO, hP, hQ, a8, aF, n int32
	var e5, e6, O, hR, hS, hT, hU, hV, hW, hX, d, hY, hZ, e7, b2, c int32
	var h0, h1, b3, B, h2, h3, aj, b4, h4, e8, e9, fa, b5, h5, fb, h6 int32
	var h7, dX, h8, ak, a9, h9, ia, fc, ib, al, ic, id, ie, b6, ig, dY int32
	var ih, ii, ij, ik, il, b7, im, in, io, ip, aG, am, fd, fe, iq, ir int32
	var is, it, iu, iv, iw, ba, ix, iy, ff, F, b8, iz, fg, iA, fh, iB int32
	var iC, dZ, iD, P, iE, bb, iF, iG, iH, iI, fi, iJ, d0, iK, bc, iL int32
	var b9, ca, iM, iN, iO, iP, iQ, cb, iR, fj, iS, iT, fk, d1, iU, cc int32
	var cd, ce, cf, iV, iW, iX, iY, iZ, i0, cg, i1, i2, i3, fl, i4, ch int32
	var i5, i6, i7, d2, i8, fm, fn, i9, ci, bd, e, ja, jb, jc, d3, jd int32
	var cj, je, fo, jf, be, bf, C, jg, fp, jh, ji, jj, d4, jk, jl, jm int32
	var ck, bg, jn, fq, jo, d5, jp, jq, jr, js, jt, cl, ju, jv, jw, jx int32
	var aH, an, fr, fs, jy, jz, jA, jB, jC, jD, jE, bh, jF, jG, ft, G int32
	var cm, jH, fu, jI, fv, jJ, jK, d6, jL, Q, jM, bi, jN, jO, jP, jQ int32
	var fw, jR, d7, jS, bj, jT, cn, co, jU, jV, jW, jX, jY, cp, jZ, fx int32
	var j0, j1, fy, d8, j2, cq, cr, cs, ct, j3, j4, j5, j6, j7, j8, cu int32
	var j9, ka, kb, fz, kc, d9, kd, cv, ke, ao, kf, kg, kh, cw, ki, ea int32
	var kj, kk, kl, km, kn, cx, ko, kp, kq, kr, aI, ap, fA, fB, ks, kt int32
	var ku, kv, kw, kx, ky, bk, kz, kA, fC, H, cy, kB, fD, kC, fE, kD int32
	var kE, eb, kF, R, kG, bl, kH, kI, kJ, kK, fF, kL, ec, kM, bm, kN int32
	var cz, cA, kO, kP, kQ, kR, kS, cB, kT, fG, kU, kV, fH, ed, kW, cC int32
	var cD, cE, cF, kX, kY, kZ, k0, k1, k2, cG, k3, k4, k5, fI, k6, cH int32
	var k7, k8, k9, E, la, fJ, ee, ef, fK, lb, eg, fL, fM, lc, fN, fO int32
	var fP, eh, ei, fQ, ld, fR, bn, aJ, fS, le, cI, ej, lf, lg, lh, aq int32
	var ar, q, li, lj, fT, lk, ll, aK, lm, ln, fU, fV, lo, lp, lq, aL int32
	var lr, fW, aM, cJ, ls, fX, lt, cK, cL, lu, ek, lv, lw, lx, ly, lz int32
	var cM, lA, lB, lC, lD, aN, as, fY, fZ, lE, lF, lG, lH, lI, lJ, lK int32
	var bo, lL, lM, f0, I, cN, lN, f1, lO, f2, lP, lQ, el, lR, S, lS int32
	var bp, lT, lU, lV, lW, f3, lX, em, lY, bq, lZ, cO, cP, l3, l4, l5 int32
	var l6, l7, cQ, l8, f4, l9, ma, f5, en, mb, cR, cS, cT, cU, mc, md int32
	var me, mf, mg, mh, cV, mi, mj, mk, f6, ml, br, mm, mn, cW, mo, f7 int32
	var mp, eo, mq, mr, ms, mt, mu, cX, mv, mw, mx, my, aO, at, f8, f9 int32
	var mz, mA, mB, mC, mD, mE, mF, bs, mG, mH, ga, J, cY, mI, gb, mJ int32
	var gc, mK, mL, ep, mM, T, mN, bt, mO, mP, mQ, mR, gd, mS, eq, mT int32
	var bu, mU, cZ, c0, mV, mW, mX, mY, mZ, c1, m0, ge, m1, m2, gf, er int32
	var m3, c2, c3, c4, c5, m4, m5, m6, m7, m8, m9, c6, na, nb, nc, gg int32
	var nd, gh, au, ne, nf, av, c7, ng, gi, gj, gk, c8, nh, ni, nj, es int32
	var nk, aw, X, nl, nm, nn, ax, no, np, nq, c9, nr, et, ns, nt, nu int32
	var nv, nw, da, nx, ny, nz, nA, aP, ay, gl, gm, nB, nC, nD, nE, nF int32
	var nG, nH, bv, nI, nJ, gn, K, db, nK, gp, nL, gq, nM, nN, eu, nO int32
	var U, nP, bw, nQ, nR, nS, nT, gr, nU, ev, nV, bx, nW, dc, dd, nX int32
	var nY, nZ, n0, n1, de, n2, gs, n3, n4, gt, ew, n5, df, dg, dh, di int32
	var n6, n7, n8, n9, oa, ob, dj, oc, od, oe, gu, of, dk, og, oh, oi int32
	var ex, oj, by, aQ, aR, ok, gv, ol, ey, bz, bA, om, on, dl, oo, op int32
	var oq, ez, or, gw, gx, gy, os, ot, gz, gA, eA, aS, o, ou, bB, ov int32
	var L, ow, ox, oy, aT, oz, gB, oA, bC, gC, oB, oC, oD, oE, oF, oG int32
	var oH, oI, dm, oJ, oK, oL, oM, oN, oO, oP, oQ, gD, oR, oS, gE, oT int32
	var oU, oV, oW, oX, oY, gF, oZ, o0, o1, o2, o3, gG, o4, aU, o5, gH int32
	var gI, o6, gJ, gK, eB, dn, o7, gL, aV, gM, gN, gO, gP, z, r, o8 int32
	var do, o9, D, pa, pb, pc, pd, pe, pf, az, pg, ph, pi, pj, pk, pl int32
	var pm, bD, p, gQ, dp, bE, V, gR, pn, po, pp, pq, pr, ps, pt, bF int32
	var pu, pv, gS, dq, A, pw, gT, aA, px, gU, py, pz, gV, eC, dr, bG int32
	var aW, ds, gW, pA, eD, aB, pB, pC, bH, gX, eE, eF, dt, pD, gY, pE int32
	var pF, pG, gZ, bI, du, W, Z, pH, eG, eH, pI, eI, eJ, bJ, dv, bK int32
	var bL, pJ, dw, pK, pL, pM, g0, pN, g1, bM, pO, pP, g2, g3, dx, eK int32
	var pQ, eL, eM, g4, g5, eN, eO, eP, eQ, pR, pS, pT, Y, pU, g6, g7 int32
	var pV, pW, eR, g8, aX, eS, aC, dy, g9, ha, hb, pX, eT, pY, dz, dA int32
	var eU, eV, pZ, hc, dB, dC, dD, bN, p0, p1, hd, bO, bP, bQ, bR, aY int32
	var dE, bS, bT, bU, dF, dG, bV, bW, bX, p2, p3, p4, he, aZ, a0, a1 int32
	var eW, hf, a2, a3, a4, bY, a5, a6, p5, bZ, dH, p6, p7, hg, eX, hh int32
	var b0, b1, hi, hj, hk, eY, p8, hl, hm, hn, ho, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, p9, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, qa, qb, qc, qd, qe, qf, aD, qg, qh, qi, hp, eZ int32
	var e0, hq, e1, e2, e3, hr, qj, hs, ht, hu, hv, hw, hx, hy, s, u int32
	var v, w, x, t, y, qk, e4, hz, hA, hB, hC, hD, hE, ql, hF, qm int32
	var qn, f, g, h, i, j, k, l, qo, qp, qq, qr, qs, qt, a7, qu int32
	var qv, qw int32
	N = 0
	hG = m.G1
	if hG == 2 {
		goto U
	}
	a8 = l0
	aF = l1
	n = l2
	e5 = N
	e6 = N
	O = N
V:
	hR = m.G1
	if hR == 2 {
		goto W
	}
	d = N
X:
	hY = m.G1
	if hY == 0 {
		goto Y
	}
	b2 = e5
	c = e6
Z:
	h0 = m.G1
	if h0 == 0 {
		goto aa
	}
	b3 = a8
	B = b2
ab:
	h2 = m.G1
	if h2 == 0 {
		goto ac
	}
	aj = b3
	b4 = aF
ad:
	h4 = m.G1
	if h4 == 0 {
		goto ae
	}
	b5 = b4
af:
	h5 = m.G1
	fb = 0
	if base.B2i32(h5 == fb)|base.B2i32(d == fb) != 0 {
		goto ag
	}
	dX = aj
ah:
	h8 = m.G1
	if h8 == 0 {
		s = dX
		u = b5
		v = n
		w = d
		x = B
		t = c
		y = O
		goto b
	}
	ak = dX
	a9 = b5
l:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(d == 1) != 0 {
		goto ai
	}
	al = a9
aj:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 2) != 0 {
		goto ak
	}
	b6 = ak
al:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(d == 3) != 0 {
		goto am
	}
	ch = b6
an:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	d2 = ch
ap:
	i8 = m.G1
	if i8 == 0 {
		s = d2
		u = al
		v = n
		w = d
		x = B
		t = c
		y = O
		goto b
	}
	fm = d2
	fn = al
aq:
	i9 = m.G1
	if i9 == 0 {
		goto ar
	}
	ci = fm
	bd = fn
	e = O
as:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 5) != 0 {
		goto at
	}
	d3 = ci
au:
	jd = m.G1
	if jd != 0 {
		goto av
	}
	cj = base.B2i32(d3 == 0)
aw:
	je = m.G1
	if je == 0 {
		goto ax
	}
	be = cj
	bf = bd
	C = B
ay:
	jg = m.G1
	if C != 0 {
		goto az
	}
	fp = 1
aA:
	if fp != 0 {
		goto aB
	}
	aq = be
	ar = bf
	q = n
aC:
	li = m.G1
	if li == 0 {
		goto aD
	}
aE:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 12) != 0 {
		goto aF
	}
	aK = C
aG:
	lm = m.G1
	ln = m.G1
	if ln != 0 {
		goto aH
	}
	fU = base.B2i32(aK == 2)
aI:
	if fU != 0 {
		goto aJ
	}
	fV = 1
aK:
	if fV == 0 {
		ey = aq
		bz = ar
		bA = aK
		goto w
	}
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(d == 13) != 0 {
		goto aL
	}
	aL = aq
aM:
	lr = m.G1
	if lr == 0 {
		goto aN
	}
	aM = ar
	cJ = aK
aO:
	ls = m.G1
	if ls == 0 {
		goto aP
	}
	cK = aL
	cL = cJ
aQ:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(d == 14) != 0 {
		goto aR
	}
	br = cK
aS:
	mm = m.G1
	if mm == 0 {
		goto aT
	}
	cW = aM
aU:
	mo = m.G1
	if cW != 0 {
		goto aV
	}
	f7 = 1
aW:
	if f7 != 0 {
		goto aX
	}
	au = br
aY:
	ne = m.G1
	if ne == 0 {
		goto aZ
	}
	av = cW
	c7 = cL
a0:
	ng = m.G1
	if ng == 0 {
		goto a1
	}
	c8 = c7
a2:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d == 16) != 0 {
		goto a3
	}
	es = au
a4:
	nk = m.G1
	if nk == 0 {
		s = es
		u = av
		v = q
		w = d
		x = c8
		t = c
		y = e
		goto b
	}
	aw = es
	X = c8
m:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(d == 17) != 0 {
		goto a5
	}
	ax = av
a6:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 18) != 0 {
		goto a7
	}
	c9 = aw
a8:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 19) != 0 {
		goto a9
	}
	dk = c9
ba:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 20) != 0 {
		goto bb
	}
	ex = dk
bc:
	oj = m.G1
	if oj == 0 {
		s = ex
		u = ax
		v = q
		w = d
		x = X
		t = c
		y = e
		goto b
	}
	by = ex
	aQ = ax
	aR = X
x:
	ok = m.G1
	if ok == 0 {
		goto bd
	}
	ey = by
	bz = aQ
	bA = aR
w:
	om = m.G1
	if om == 0 {
		goto be
	}
	dl = ey
bf:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(d == 21) != 0 {
		goto bg
	}
	ez = dl
bh:
	or = m.G1
	if or == 0 {
		s = ez
		u = bz
		v = q
		w = d
		x = bA
		t = c
		y = e
		goto b
	}
	gw = ez
	gx = bz
	gy = bA
bi:
	os = m.G1
	if os == 0 {
		goto bj
	}
	gz = gy
bk:
	gA = gw
	eA = gx
	aS = q
	o = gz
bl:
	ou = m.G1
	if ou != 0 {
		goto bm
	}
	bB = base.B2i32(aS&1 == 0)
bn:
	ov = m.G1
	if ov == 0 {
		goto bo
	}
	L = eA
bp:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(d == 22) != 0 {
		goto bq
	}
	aT = aS
br:
	oz = m.G1
	gB = 1
	oA = m.G1
	if oA != 0 {
		goto bs
	}
	bC = aT & gB
bt:
	if bC != 0 {
		goto bu
	}
	gC = gB
bv:
	if gC == 0 {
		eB = bC
		dn = aT
		goto y
	}
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(d == 23) != 0 {
		goto bw
	}
	aU = aT
bx:
	o5 = m.G1
	if o5 == 0 {
		goto by
	}
	eB = bC
	dn = aU
y:
	o7 = m.G1
	if o7 == 0 {
		goto bz
	}
	gP = eB
	z = L
	r = dn
bA:
	o8 = m.G1
	if o8 == 0 {
		goto bB
	}
	D = gP
bC:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(d == 24) != 0 {
		goto bD
	}
	hs = D
	ht = z
	hu = r
	hv = d
	hw = o
	hx = c
	hy = e
bE:
	s = hs
	u = ht
	v = hu
	w = hv
	x = hw
	t = hx
	y = hy
b:
	qk = m.G1
	if qk == 0 {
		goto bF
	}
	e4 = s
	hz = u
	hA = v
	hB = w
	hC = x
	hD = t
	hE = y
bG:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(hB == 25) != 0 {
		goto bH
	}
bI:
	qn = m.G1
	if qn == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 24
	hK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(aE)))
	hM = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	a8 = hL
	aF = hQ
	n = hM
	e5 = hN
	e6 = hO
	O = hP
	goto V
a:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = l
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 4
	qt = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = f
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = k
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 24
	m.StepsLeft = b
	return 0
W:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	d = hX
	goto X
Y:
	hZ = m.G0
	e7 = hZ - 16
	m.G0 = e7
	b2 = base.B2i32(uint32(a8-3) <= 4294967293)
	c = e7
	goto Z
aa:
	if b2 != 0 {
		e4 = a8
		hz = aF
		hA = n
		hB = d
		hC = b2
		hD = c
		hE = O
		goto bG
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b3 = base.B2i32(a8 != 2)
	B = h1
	goto ab
ac:
	if b3 != 0 {
		fm = b3
		fn = aF
		goto aq
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aj = h3
	b4 = base.B2i32(n == 0)
	goto ad
ae:
	if b4 != 0 {
		ak = aj
		a9 = b4
		goto l
	}
	e8 = n & 3
	if e8 != 0 {
		ak = aj
		a9 = e8
		goto l
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n)))
	fa = base.B2i32(e9&31 != 10)
	if e9&31 != 10 {
		ak = aj
		a9 = fa
		goto l
	}
	b5 = fa
	goto af
ag:
	m.StepsLeft = b - 1
	h6 = Fn3232(m, n, B, aj)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		f = aj
		g = b5
		h = n
		i = B
		j = c
		k = O
		l = 0
		goto a
	}
	dX = h6
	goto ah
ai:
	m.StepsLeft = b - 1
	ia = Fn5854(m, n, B)
	a = m.M
	b = m.StepsLeft
	fc = 1
	ib = m.G1
	if ib == fc {
		f = ak
		g = a9
		h = n
		i = B
		j = c
		k = O
		l = fc
		goto a
	}
	al = ia
	goto aj
ak:
	m.StepsLeft = b - 1
	id = Fn5853(m, 3, ak)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		f = ak
		g = al
		h = n
		i = B
		j = c
		k = O
		l = 2
		goto a
	}
	b6 = id
	goto al
am:
	dY = 0
	ih = m.G1
	if ih == 2 {
		goto bK
	}
	aG = b6
	am = 3
	fd = dY
	fe = dY
bL:
	iq = m.G1
	if iq == 2 {
		goto bM
	}
	ba = dY
bN:
	ix = m.G1
	if ix == 0 {
		goto bO
	}
	F = fd
	b8 = fe
bP:
	iz = m.G1
	if b8 != 0 {
		goto bQ
	}
	fg = 1
bR:
	if fg != 0 {
		goto bS
	}
	P = aG
bT:
	iE = m.G1
	if iE != 0 {
		goto bU
	}
	bb = base.B2i32(P == 0)
bV:
	iF = m.G1
	if iF == 0 {
		goto bW
	}
bX:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(ba == 1) != 0 {
		goto bY
	}
	d0 = P
bZ:
	iK = m.G1
	if iK == 0 {
		d1 = d0
		goto z
	}
	bc = d0
n:
	iL = m.G1
	if iL == 0 {
		goto b0
	}
	b9 = bc
	ca = am
b1:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(ba == 2) != 0 {
		goto b2
	}
b3:
	iO = m.G1
	if iO == 0 {
		goto b4
	}
	cb = b9
b5:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(ba == 3) != 0 {
		goto b6
	}
	fk = cb
b7:
	d1 = fk
z:
	iU = m.G1
	if iU == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i4 = m.G1
	if i4 == 1 {
		f = b6
		g = al
		h = n
		i = B
		j = c
		k = O
		l = 3
		goto a
	}
	ch = fl
	goto an
bK:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 16
	il = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(b7)))
	in = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	io = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aG = im
	am = ip
	fd = in
	fe = io
	goto bL
e:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = cf
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cc
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ce
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 16
	fl = 0
	goto A
bM:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ba = iw
	goto bN
bO:
	iy = m.G0
	ff = iy - 16
	m.G0 = ff
	F = ff
	b8 = base.B2i32(aG&1 == 0)
	goto bP
bQ:
	fg = iz
	goto bR
bS:
	iA = m.G1
	fh = 0
	if base.B2i32(iA == fh)|base.B2i32(ba == fh) != 0 {
		goto b9
	}
	dZ = aG
ca:
	iD = m.G1
	if iD == 0 {
		d1 = dZ
		goto z
	}
	P = dZ
	goto bT
b9:
	m.StepsLeft = b - 1
	iB = Fn5810(m, aG, am)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		cc = aG
		cd = am
		ce = b8
		cf = 0
		goto e
	}
	dZ = iB
	goto ca
bU:
	bb = b8
	goto bV
bW:
	if bb != 0 {
		bc = P
		goto n
	}
	if P&2 != 0 {
		bc = P
		goto n
	}
	iG = *(*int32)(unsafe.Add(a, uint32(P)))
	if iG&31 != 10 {
		bc = P
		goto n
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	iI = Fn3209(m, P, am)
	a = m.M
	b = m.StepsLeft
	fi = 1
	iJ = m.G1
	if iJ == fi {
		cc = P
		cd = am
		ce = bb
		cf = fi
		goto e
	}
	d0 = iI
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = am
	b9 = F + 12
	ca = F + 8
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5774(m, b9, ca)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		cc = b9
		cd = ca
		ce = bb
		cf = 2
		goto e
	}
	goto b3
b4:
	iP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cb = iQ
	goto b5
b6:
	fj = 1
	m.StepsLeft = b - 1
	iS = Fn8516(m, cb, 45, fj, F)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == fj {
		cc = cb
		cd = ca
		ce = bb
		cf = 3
		goto e
	}
	fk = iS
	goto b7
b8:
	m.G0 = F + 16
	fl = d1
	goto A
ao:
	m.StepsLeft = b - 1
	i6 = Fn5851(m, al, ch)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = ch
		g = al
		h = n
		i = B
		j = c
		k = O
		l = 4
		goto a
	}
	d2 = i6
	goto ap
ar:
	ci = c + 12
	bd = c + 8
	e = c + 4
	goto as
at:
	m.StepsLeft = b - 1
	jb = Fn6708(m, B, ci, bd, e)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		f = ci
		g = bd
		h = n
		i = B
		j = c
		k = e
		l = 5
		goto a
	}
	d3 = jb
	goto au
av:
	cj = d3
	goto aw
ax:
	if cj != 0 {
		gA = cj
		eA = bd
		aS = n
		o = B
		goto bl
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = jf
	bf = fo
	C = base.B2i32(fo != 2)
	goto ay
az:
	fp = jg
	goto aA
aB:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 6) != 0 {
		goto cb
	}
	d4 = be
cc:
	jk = m.G1
	if jk == 0 {
		goto cd
	}
	ck = d4
	bg = bf
ce:
	jn = m.G1
	if ck != 0 {
		goto cf
	}
	fq = 1
cg:
	if fq != 0 {
		goto ch
	}
	cv = bg
ci:
	ke = m.G1
	if ke != 0 {
		goto cj
	}
	ao = 1
ck:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 8) != 0 {
		goto cl
	}
	cw = cv
cm:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(d == 9) != 0 {
		goto cn
	}
	cH = cw
co:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(d == 10) != 0 {
		goto cp
	}
	E = n
cq:
	la = m.G1
	if la == 0 {
		goto cr
	}
	cI = ao
	ej = cH
cs:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(d == 11) != 0 {
		goto ct
	}
cu:
	lh = m.G1
	if lh == 0 {
		goto cv
	}
	aq = cI
	ar = ej
	q = E
	goto aC
cb:
	m.StepsLeft = b - 1
	ji = Fn5876(m, be)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = be
		g = bf
		h = n
		i = C
		j = c
		k = e
		l = 6
		goto a
	}
	d4 = ji
	goto cc
cd:
	if d4&5 == 0 {
		jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
		jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
		ck = jm
		bg = jl
		goto ce
	}
	s = 1
	u = bf
	v = n
	w = d
	x = C
	t = c
	y = e
	goto b
cf:
	fq = jn
	goto cg
ch:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(d == 7) != 0 {
		goto cw
	}
	d9 = bg
cx:
	kd = m.G1
	if kd == 0 {
		goto cy
	}
cz:
	cv = d9
	goto ci
cw:
	d5 = 0
	jp = m.G1
	if jp == 2 {
		goto cA
	}
	aH = bg
	an = 3
	fr = d5
	fs = d5
cB:
	jy = m.G1
	if jy == 2 {
		goto cC
	}
	bh = d5
cD:
	jF = m.G1
	if jF == 0 {
		goto cE
	}
	G = fr
	cm = fs
cF:
	jH = m.G1
	if cm != 0 {
		goto cG
	}
	fu = 1
cH:
	if fu != 0 {
		goto cI
	}
	Q = aH
cJ:
	jM = m.G1
	if jM != 0 {
		goto cK
	}
	bi = base.B2i32(Q == 0)
cL:
	jN = m.G1
	if jN == 0 {
		goto cM
	}
cN:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(bh == 1) != 0 {
		goto cO
	}
	d7 = Q
cP:
	jS = m.G1
	if jS == 0 {
		d8 = d7
		goto B
	}
	bj = d7
o:
	jT = m.G1
	if jT == 0 {
		goto cQ
	}
	cn = bj
	co = an
cR:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(bh == 2) != 0 {
		goto cS
	}
cT:
	jW = m.G1
	if jW == 0 {
		goto cU
	}
	cp = cn
cV:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(bh == 3) != 0 {
		goto cW
	}
	fy = cp
cX:
	d8 = fy
B:
	j2 = m.G1
	if j2 == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kc = m.G1
	if kc == 1 {
		f = ck
		g = bg
		h = n
		i = C
		j = c
		k = e
		l = 7
		goto a
	}
	d9 = fz
	goto cx
cA:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 16
	jt = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(cl)))
	jv = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aH = ju
	an = jx
	fr = jv
	fs = jw
	goto cB
f:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = ct
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cq
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = cs
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 16
	fz = 0
	goto C
cC:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	bh = jE
	goto cD
cE:
	jG = m.G0
	ft = jG - 16
	m.G0 = ft
	G = ft
	cm = base.B2i32(aH&1 == 0)
	goto cF
cG:
	fu = jH
	goto cH
cI:
	jI = m.G1
	fv = 0
	if base.B2i32(jI == fv)|base.B2i32(bh == fv) != 0 {
		goto cZ
	}
	d6 = aH
c0:
	jL = m.G1
	if jL == 0 {
		d8 = d6
		goto B
	}
	Q = d6
	goto cJ
cZ:
	m.StepsLeft = b - 1
	jJ = Fn5809(m, aH, an)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		cq = aH
		cr = an
		cs = cm
		ct = 0
		goto f
	}
	d6 = jJ
	goto c0
cK:
	bi = cm
	goto cL
cM:
	if bi != 0 {
		bj = Q
		goto o
	}
	if Q&2 != 0 {
		bj = Q
		goto o
	}
	jO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jO&31 != 10 {
		bj = Q
		goto o
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	jQ = Fn3204(m, Q, an)
	a = m.M
	b = m.StepsLeft
	fw = 1
	jR = m.G1
	if jR == fw {
		cq = Q
		cr = an
		cs = bi
		ct = fw
		goto f
	}
	d7 = jQ
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	cn = G + 12
	co = G + 8
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5774(m, cn, co)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		cq = cn
		cr = co
		cs = bi
		ct = 2
		goto f
	}
	goto cT
cU:
	jX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cp = jY
	goto cV
cW:
	fx = 1
	m.StepsLeft = b - 1
	j0 = Fn8516(m, cp, 43, fx, G)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == fx {
		cq = cp
		cr = co
		cs = bi
		ct = 3
		goto f
	}
	fy = j0
	goto cX
cY:
	m.G0 = G + 16
	fz = d8
	goto C
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d9
	goto cz
cj:
	ao = ck
	goto ck
cl:
	m.StepsLeft = b - 1
	kg = Fn5853(m, 3, cv)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		f = ao
		g = cv
		h = n
		i = C
		j = c
		k = e
		l = 8
		goto a
	}
	cw = kg
	goto cm
cn:
	ea = 0
	kj = m.G1
	if kj == 2 {
		goto c1
	}
	aI = cw
	ap = 3
	fA = ea
	fB = ea
c2:
	ks = m.G1
	if ks == 2 {
		goto c3
	}
	bk = ea
c4:
	kz = m.G1
	if kz == 0 {
		goto c5
	}
	H = fA
	cy = fB
c6:
	kB = m.G1
	if cy != 0 {
		goto c7
	}
	fD = 1
c8:
	if fD != 0 {
		goto c9
	}
	R = aI
da:
	kG = m.G1
	if kG != 0 {
		goto db
	}
	bl = base.B2i32(R == 0)
dc:
	kH = m.G1
	if kH == 0 {
		goto dd
	}
de:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(bk == 1) != 0 {
		goto df
	}
	ec = R
dg:
	kM = m.G1
	if kM == 0 {
		ed = ec
		goto D
	}
	bm = ec
p:
	kN = m.G1
	if kN == 0 {
		goto dh
	}
	cz = bm
	cA = ap
di:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(bk == 2) != 0 {
		goto dj
	}
dk:
	kQ = m.G1
	if kQ == 0 {
		goto dl
	}
	cB = cz
dm:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(bk == 3) != 0 {
		goto dn
	}
	fH = cB
do:
	ed = fH
D:
	kW = m.G1
	if kW == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	k6 = m.G1
	if k6 == 1 {
		f = ao
		g = cw
		h = n
		i = C
		j = c
		k = e
		l = 9
		goto a
	}
	cH = fI
	goto co
c1:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 16
	kn = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(cx)))
	kp = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	aI = ko
	ap = kr
	fA = kp
	fB = kq
	goto c2
g:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = cF
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cC
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = cE
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 16
	fI = 0
	goto E
c3:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 4
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	bk = ky
	goto c4
c5:
	kA = m.G0
	fC = kA - 16
	m.G0 = fC
	H = fC
	cy = base.B2i32(aI&1 == 0)
	goto c6
c7:
	fD = kB
	goto c8
c9:
	kC = m.G1
	fE = 0
	if base.B2i32(kC == fE)|base.B2i32(bk == fE) != 0 {
		goto dq
	}
	eb = aI
dr:
	kF = m.G1
	if kF == 0 {
		ed = eb
		goto D
	}
	R = eb
	goto da
dq:
	m.StepsLeft = b - 1
	kD = Fn5810(m, aI, ap)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		cC = aI
		cD = ap
		cE = cy
		cF = 0
		goto g
	}
	eb = kD
	goto dr
db:
	bl = cy
	goto dc
dd:
	if bl != 0 {
		bm = R
		goto p
	}
	if R&2 != 0 {
		bm = R
		goto p
	}
	kI = *(*int32)(unsafe.Add(a, uint32(R)))
	if kI&31 != 10 {
		bm = R
		goto p
	}
	goto de
df:
	m.StepsLeft = b - 1
	kK = Fn3209(m, R, ap)
	a = m.M
	b = m.StepsLeft
	fF = 1
	kL = m.G1
	if kL == fF {
		cC = R
		cD = ap
		cE = bl
		cF = fF
		goto g
	}
	ec = kK
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	cz = H + 12
	cA = H + 8
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5774(m, cz, cA)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		cC = cz
		cD = cA
		cE = bl
		cF = 2
		goto g
	}
	goto dk
dl:
	kR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cB = kS
	goto dm
dn:
	fG = 1
	m.StepsLeft = b - 1
	kU = Fn8516(m, cB, 45, fG, H)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == fG {
		cC = cB
		cD = cA
		cE = bl
		cF = 3
		goto g
	}
	fH = kU
	goto do
dp:
	m.G0 = H + 16
	fI = ed
	goto E
cp:
	m.StepsLeft = b - 1
	k8 = Fn5851(m, n, cH)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		f = ao
		g = cH
		h = n
		i = C
		j = c
		k = e
		l = 10
		goto a
	}
	E = k8
	goto cq
cr:
	if E&1 != 0 {
		goto ds
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	if ee&16384 == 0 {
		goto dt
	}
	eg = 1
	fL = ee & 16744448
	if fL == 0 {
		bn = eg
		goto d
	}
	fM = E + 12
	lc = *(*int32)(unsafe.Add(a, uint32(fM)))
	if lc == 0 {
		goto du
	}
	aJ = 0
q:
	if aJ != 0 {
		s = ao
		u = aJ
		v = E
		w = d
		x = C
		t = c
		y = e
		goto b
	}
	fS = aJ
dv:
	le = *(*int32)(unsafe.Add(a, _consts[59]))
	cI = le
	ej = fS
	goto cs
ds:
	fJ = base.B2i32(E != 1)
	if E != 1 {
		fS = fJ
		goto dv
	}
	s = ao
	u = fJ
	v = E
	w = d
	x = C
	t = c
	y = e
	goto b
d:
	aJ = bn
	goto q
F:
	bn = 1
	goto d
G:
	ei = eh<<2 + fP - 4
	fQ = eh
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ld != 0 {
		goto dx
	}
	fR = fQ - 1
	if fR != 0 {
		ei = ei - 4
		fQ = fR
		goto dw
	}
	goto F
du:
	if fL == 32768 {
		bn = eg
		goto d
	}
	fO = int32(uint32(ee)>>15) & 511
	if fO == 0 {
		bn = eg
		goto d
	}
	fP = fM
	eh = fO
	goto G
dy:
	fN = 1
	if ef != fN {
		fP = fK
		eh = ef
		goto G
	}
	bn = fN
	goto d
dt:
	ef = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ef == 0 {
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(E+16)))
	lb = *(*int32)(unsafe.Add(a, uint32(fK)))
	if lb == 0 {
		goto dy
	}
	aJ = 0
	goto q
dx:
	aJ = 0
	goto q
ct:
	m.StepsLeft = b - 1
	Fn3887(m, cI, 16777853, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		f = cI
		g = ej
		h = E
		i = C
		j = c
		k = e
		l = 11
		goto a
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	goto aE
aF:
	fT = 1
	m.StepsLeft = b - 1
	lk = Fn8516(m, ar, 135, fT, c)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == fT {
		f = aq
		g = ar
		h = q
		i = C
		j = c
		k = e
		l = 12
		goto a
	}
	aK = lk
	goto aG
aH:
	fU = e
	goto aI
aJ:
	fV = lm
	goto aK
aL:
	m.StepsLeft = b - 1
	lp = Fn3158(m, aK, ar, aq)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f = aq
		g = ar
		h = q
		i = aK
		j = c
		k = e
		l = 13
		goto a
	}
	aL = lp
	goto aM
aN:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = fW
	cJ = base.B2i32(fW == 2)
	goto aO
aP:
	if cJ != 0 {
		by = aL
		aQ = aM
		aR = cJ
		goto x
	}
	fX = base.B2i32(0 <= aL)
	if 0 <= aL {
		by = aL
		aQ = aM
		aR = fX
		goto x
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = lt
	cL = fX
	goto aQ
aR:
	ek = 0
	lv = m.G1
	if lv == 2 {
		goto dz
	}
	aN = aM
	as = cK
	fY = ek
	fZ = ek
dA:
	lE = m.G1
	if lE == 2 {
		goto dB
	}
	bo = ek
dC:
	lL = m.G1
	if lL == 0 {
		goto dD
	}
	I = fY
	cN = fZ
dE:
	lN = m.G1
	if cN != 0 {
		goto dF
	}
	f1 = 1
dG:
	if f1 != 0 {
		goto dH
	}
	S = aN
dI:
	lS = m.G1
	if lS != 0 {
		goto dJ
	}
	bp = base.B2i32(S == 0)
dK:
	lT = m.G1
	if lT == 0 {
		goto dL
	}
dM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bo == 1) != 0 {
		goto dN
	}
	em = S
dO:
	lY = m.G1
	if lY == 0 {
		en = em
		goto H
	}
	bq = em
r:
	lZ = m.G1
	if lZ == 0 {
		goto dP
	}
	cO = bq
	cP = as
dQ:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(bo == 2) != 0 {
		goto dR
	}
dS:
	l5 = m.G1
	if l5 == 0 {
		goto dT
	}
	cQ = cO
dU:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(bo == 3) != 0 {
		goto dV
	}
	f5 = cQ
dW:
	en = f5
H:
	mb = m.G1
	if mb == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ml = m.G1
	if ml == 1 {
		f = cK
		g = aM
		h = q
		i = cL
		j = c
		k = e
		l = 14
		goto a
	}
	br = f6
	goto aS
dz:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(cM)))
	lB = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aN = lA
	as = lD
	fY = lB
	fZ = lC
	goto dA
h:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = cU
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cR
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = cT
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 16
	f6 = 0
	goto I
dB:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	bo = lK
	goto dC
dD:
	lM = m.G0
	f0 = lM - 16
	m.G0 = f0
	I = f0
	cN = base.B2i32(aN&1 == 0)
	goto dE
dF:
	f1 = lN
	goto dG
dH:
	lO = m.G1
	f2 = 0
	if base.B2i32(lO == f2)|base.B2i32(bo == f2) != 0 {
		goto dY
	}
	el = aN
dZ:
	lR = m.G1
	if lR == 0 {
		en = el
		goto H
	}
	S = el
	goto dI
dY:
	m.StepsLeft = b - 1
	lP = Fn5810(m, aN, as)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		cR = aN
		cS = as
		cT = cN
		cU = 0
		goto h
	}
	el = lP
	goto dZ
dJ:
	bp = cN
	goto dK
dL:
	if bp != 0 {
		bq = S
		goto r
	}
	if S&2 != 0 {
		bq = S
		goto r
	}
	lU = *(*int32)(unsafe.Add(a, uint32(S)))
	if lU&31 != 10 {
		bq = S
		goto r
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	lW = Fn3209(m, S, as)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	lX = m.G1
	if lX == f3 {
		cR = S
		cS = as
		cT = bp
		cU = f3
		goto h
	}
	em = lW
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = as
	cO = I + 12
	cP = I + 8
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn5774(m, cO, cP)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		cR = cO
		cS = cP
		cT = bp
		cU = 2
		goto h
	}
	goto dS
dT:
	l6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cQ = l7
	goto dU
dV:
	f4 = 1
	m.StepsLeft = b - 1
	l9 = Fn8516(m, cQ, 45, f4, I)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == f4 {
		cR = cQ
		cS = cP
		cT = bp
		cU = 3
		goto h
	}
	f5 = l9
	goto dW
dX:
	m.G0 = I + 16
	f6 = en
	goto I
aT:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = mn
	goto aU
aV:
	f7 = mo
	goto aW
aX:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(d == 15) != 0 {
		goto d0
	}
	gh = br
d1:
	au = gh
	goto aY
d0:
	eo = 0
	mq = m.G1
	if mq == 2 {
		goto d2
	}
	aO = br
	at = 3
	f8 = eo
	f9 = eo
d3:
	mz = m.G1
	if mz == 2 {
		goto d4
	}
	bs = eo
d5:
	mG = m.G1
	if mG == 0 {
		goto d6
	}
	J = f8
	cY = f9
d7:
	mI = m.G1
	if cY != 0 {
		goto d8
	}
	gb = 1
d9:
	if gb != 0 {
		goto ea
	}
	T = aO
eb:
	mN = m.G1
	if mN != 0 {
		goto ec
	}
	bt = base.B2i32(T == 0)
ed:
	mO = m.G1
	if mO == 0 {
		goto ee
	}
ef:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(bs == 1) != 0 {
		goto eg
	}
	eq = T
eh:
	mT = m.G1
	if mT == 0 {
		er = eq
		goto J
	}
	bu = eq
s:
	mU = m.G1
	if mU == 0 {
		goto ei
	}
	cZ = bu
	c0 = at
ej:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(bs == 2) != 0 {
		goto ek
	}
el:
	mX = m.G1
	if mX == 0 {
		goto em
	}
	c1 = cZ
en:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(bs == 3) != 0 {
		goto eo
	}
	gf = c1
ep:
	er = gf
J:
	m3 = m.G1
	if m3 == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nd = m.G1
	if nd == 1 {
		f = br
		g = cW
		h = q
		i = cL
		j = c
		k = e
		l = 15
		goto a
	}
	gh = gg
	goto d1
d2:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 16
	mu = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(cX)))
	mw = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	my = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aO = mv
	at = my
	f8 = mw
	f9 = mx
	goto d3
i:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = c5
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c2
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = c4
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 16
	gg = 0
	goto K
d4:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	bs = mF
	goto d5
d6:
	mH = m.G0
	ga = mH - 16
	m.G0 = ga
	J = ga
	cY = base.B2i32(aO&1 == 0)
	goto d7
d8:
	gb = mI
	goto d9
ea:
	mJ = m.G1
	gc = 0
	if base.B2i32(mJ == gc)|base.B2i32(bs == gc) != 0 {
		goto er
	}
	ep = aO
es:
	mM = m.G1
	if mM == 0 {
		er = ep
		goto J
	}
	T = ep
	goto eb
er:
	m.StepsLeft = b - 1
	mK = Fn5809(m, aO, at)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		c2 = aO
		c3 = at
		c4 = cY
		c5 = 0
		goto i
	}
	ep = mK
	goto es
ec:
	bt = cY
	goto ed
ee:
	if bt != 0 {
		bu = T
		goto s
	}
	if T&2 != 0 {
		bu = T
		goto s
	}
	mP = *(*int32)(unsafe.Add(a, uint32(T)))
	if mP&31 != 10 {
		bu = T
		goto s
	}
	goto ef
eg:
	m.StepsLeft = b - 1
	mR = Fn3204(m, T, at)
	a = m.M
	b = m.StepsLeft
	gd = 1
	mS = m.G1
	if mS == gd {
		c2 = T
		c3 = at
		c4 = bt
		c5 = gd
		goto i
	}
	eq = mR
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = at
	cZ = J + 12
	c0 = J + 8
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn5774(m, cZ, c0)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		c2 = cZ
		c3 = c0
		c4 = bt
		c5 = 2
		goto i
	}
	goto el
em:
	mY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c1 = mZ
	goto en
eo:
	ge = 1
	m.StepsLeft = b - 1
	m1 = Fn8516(m, c1, 43, ge, J)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == ge {
		c2 = c1
		c3 = c0
		c4 = bt
		c5 = 3
		goto i
	}
	gf = m1
	goto ep
eq:
	m.G0 = J + 16
	gg = er
	goto K
aZ:
	nf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = nf
	c7 = base.B2i32(q == 0)
	goto a0
a1:
	if c7 != 0 {
		aw = au
		X = c7
		goto m
	}
	gi = q & 3
	if gi != 0 {
		aw = au
		X = gi
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(q)))
	gk = base.B2i32(gj&31 != 10)
	if gj&31 != 10 {
		aw = au
		X = gk
		goto m
	}
	c8 = gk
	goto a2
a3:
	m.StepsLeft = b - 1
	ni = Fn3232(m, q, av, au)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		f = au
		g = av
		h = q
		i = c8
		j = c
		k = e
		l = 16
		goto a
	}
	es = ni
	goto a4
a5:
	m.StepsLeft = b - 1
	nm = Fn5854(m, q, av)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		f = aw
		g = av
		h = q
		i = X
		j = c
		k = e
		l = 17
		goto a
	}
	ax = nm
	goto a6
a7:
	m.StepsLeft = b - 1
	np = Fn5853(m, 3, aw)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		f = aw
		g = ax
		h = q
		i = X
		j = c
		k = e
		l = 18
		goto a
	}
	c9 = np
	goto a8
a9:
	et = 0
	ns = m.G1
	if ns == 2 {
		goto et
	}
	aP = c9
	ay = 3
	gl = et
	gm = et
eu:
	nB = m.G1
	if nB == 2 {
		goto ev
	}
	bv = et
ew:
	nI = m.G1
	if nI == 0 {
		goto ex
	}
	K = gl
	db = gm
ey:
	nK = m.G1
	if db != 0 {
		goto ez
	}
	gp = 1
eA:
	if gp != 0 {
		goto eB
	}
	U = aP
eC:
	nP = m.G1
	if nP != 0 {
		goto eD
	}
	bw = base.B2i32(U == 0)
eE:
	nQ = m.G1
	if nQ == 0 {
		goto eF
	}
eG:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(bv == 1) != 0 {
		goto eH
	}
	ev = U
eI:
	nV = m.G1
	if nV == 0 {
		ew = ev
		goto L
	}
	bx = ev
t:
	nW = m.G1
	if nW == 0 {
		goto eJ
	}
	dc = bx
	dd = ay
eK:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(bv == 2) != 0 {
		goto eL
	}
eM:
	nZ = m.G1
	if nZ == 0 {
		goto eN
	}
	de = dc
eO:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(bv == 3) != 0 {
		goto eP
	}
	gt = de
eQ:
	ew = gt
L:
	n5 = m.G1
	if n5 == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	of = m.G1
	if of == 1 {
		f = c9
		g = ax
		h = q
		i = X
		j = c
		k = e
		l = 19
		goto a
	}
	dk = gu
	goto ba
et:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 16
	nw = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(da)))
	ny = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(da)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(da)+4))
	aP = nx
	ay = nA
	gl = ny
	gm = nz
	goto eu
j:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = di
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = df
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = dh
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 16
	gu = 0
	goto M
ev:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	bv = nH
	goto ew
ex:
	nJ = m.G0
	gn = nJ - 16
	m.G0 = gn
	K = gn
	db = base.B2i32(aP&1 == 0)
	goto ey
ez:
	gp = nK
	goto eA
eB:
	nL = m.G1
	gq = 0
	if base.B2i32(nL == gq)|base.B2i32(bv == gq) != 0 {
		goto eS
	}
	eu = aP
eT:
	nO = m.G1
	if nO == 0 {
		ew = eu
		goto L
	}
	U = eu
	goto eC
eS:
	m.StepsLeft = b - 1
	nM = Fn5810(m, aP, ay)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		df = aP
		dg = ay
		dh = db
		di = 0
		goto j
	}
	eu = nM
	goto eT
eD:
	bw = db
	goto eE
eF:
	if bw != 0 {
		bx = U
		goto t
	}
	if U&2 != 0 {
		bx = U
		goto t
	}
	nR = *(*int32)(unsafe.Add(a, uint32(U)))
	if nR&31 != 10 {
		bx = U
		goto t
	}
	goto eG
eH:
	m.StepsLeft = b - 1
	nT = Fn3209(m, U, ay)
	a = m.M
	b = m.StepsLeft
	gr = 1
	nU = m.G1
	if nU == gr {
		df = U
		dg = ay
		dh = bw
		di = gr
		goto j
	}
	ev = nT
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ay
	dc = K + 12
	dd = K + 8
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn5774(m, dc, dd)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		df = dc
		dg = dd
		dh = bw
		di = 2
		goto j
	}
	goto eM
eN:
	n0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	de = n1
	goto eO
eP:
	gs = 1
	m.StepsLeft = b - 1
	n3 = Fn8516(m, de, 45, gs, K)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == gs {
		df = de
		dg = dd
		dh = bw
		di = 3
		goto j
	}
	gt = n3
	goto eQ
eR:
	m.G0 = K + 16
	gu = ew
	goto M
bb:
	m.StepsLeft = b - 1
	oh = Fn5851(m, ax, dk)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		f = dk
		g = ax
		h = q
		i = X
		j = c
		k = e
		l = 20
		goto a
	}
	ex = oh
	goto bc
bd:
	if by != 0 {
		ey = by
		bz = aQ
		bA = aR
		goto w
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ol = base.B2i32(gv == 0)
	if gv == 0 {
		gw = ol
		gx = aQ
		gy = aR
		goto bi
	}
	s = 1
	u = aQ
	v = q
	w = d
	x = aR
	t = c
	y = e
	goto b
be:
	on = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dl = on
	goto bf
bg:
	m.StepsLeft = b - 1
	op = Fn5854(m, q, dl)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		f = dl
		g = bz
		h = q
		i = bA
		j = c
		k = e
		l = 21
		goto a
	}
	ez = op
	goto bh
bj:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gz = ot
	goto bk
bm:
	bB = gA
	goto bn
bo:
	if bB != 0 {
		gP = bB
		z = eA
		r = aS
		goto bA
	}
	L = aS >> 1
	goto bp
bq:
	m.StepsLeft = b - 1
	ox = Fn5989(m, o)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		f = bB
		g = L
		h = aS
		i = o
		j = c
		k = e
		l = 22
		goto a
	}
	aT = ox
	goto br
bs:
	bC = bB
	goto bt
bu:
	gC = oz
	goto bv
bw:
	oC = m.G1
	if oC == 2 {
		goto eU
	}
	dm = aT
eV:
	oJ = m.G1
	oK = m.G1
	if oK == 2 {
		goto eW
	}
	gD = 0
eX:
	if base.B2i32(oJ == 0)|base.B2i32(gD == 0) != 0 {
		goto eY
	}
	gE = dm
eZ:
	oT = m.G1
	if oT == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	o4 = m.G1
	if o4 == 1 {
		f = bC
		g = L
		h = aT
		i = o
		j = c
		k = e
		l = 23
		goto a
	}
	aU = gG
	goto bx
eU:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	dm = oI
	goto eV
e1:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	gF = 4
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + gF
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = dm
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + gF
	gG = 0
	goto N
eW:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 4
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	gD = oQ
	goto eX
eY:
	m.StepsLeft = b - 1
	oR = Fn3162(m, dm)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		goto e1
	}
	gE = oR
	goto eZ
e0:
	gG = gE
	goto N
by:
	gH = aU & 1
	if gH != 0 {
		eB = gH
		dn = aU
		goto y
	}
	gI = 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if int32(uint32(o6&32)>>5) != 0 {
		goto e2
	}
	gJ = gI
e3:
	if 0 <= L {
		goto e4
	}
	gK = gJ
e5:
	s = gK
	u = L
	v = aU
	w = d
	x = o
	t = c
	y = e
	goto b
e2:
	gJ = 3
	goto e3
e4:
	gK = gI
	goto e5
bz:
	gL = 1
	aV = dn >> (uint(gL) % 32)
	if aV < 0 {
		s = gL
		u = L
		v = aV
		w = d
		x = o
		t = c
		y = e
		goto b
	}
	if 31 <= uint32(aV) {
		goto e6
	}
	gN = 1
	if int32(uint32(L)>>(uint(aV)%32))&gN != 0 {
		goto e7
	}
	gO = gN
e8:
	s = gO
	u = L
	v = aV
	w = d
	x = o
	t = c
	y = e
	goto b
e6:
	if L < 0 {
		goto e9
	}
	gM = 1
fa:
	s = gM
	u = L
	v = aV
	w = d
	x = o
	t = c
	y = e
	goto b
e9:
	gM = 3
	goto fa
e7:
	gO = 3
	goto e8
bB:
	do = 2
	if r == 0 {
		s = do
		u = z
		v = r
		w = d
		x = o
		t = c
		y = e
		goto b
	}
	if r&2 != 0 {
		s = do
		u = z
		v = r
		w = d
		x = o
		t = c
		y = e
		goto b
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if o9&31 != 10 {
		s = do
		u = z
		v = r
		w = d
		x = o
		t = c
		y = e
		goto b
	}
	D = do
	goto bC
bD:
	pb = m.G1
	if pb == 2 {
		goto fb
	}
	bD = 0
	p = o
	gQ = N
	dp = N
	bE = N
	V = r
	gR = N
fc:
	pn = m.G1
	if pn == 2 {
		goto fd
	}
	bF = N
fe:
	pu = m.G1
	if pu == 0 {
		goto ff
	}
	dq = gQ
	A = gR
fg:
	pw = m.G1
	if pw == 0 {
		goto fh
	}
	dr = bD
	bG = dq
	aW = dp
	ds = bE
	gW = N
fi:
	pA = m.G1
	if pA == 0 {
		goto fj
	}
	eE = dr
	eF = bG
	dt = ds
fk:
	pD = m.G1
	gY = 0
	if base.B2i32(pD == gY)|base.B2i32(bF == gY) != 0 {
		goto fl
	}
fm:
	pF = m.G1
	if pF == 0 {
		goto fn
	}
	gZ = aW
fo:
	bI = eE
	du = eF
	W = gZ
	Z = dt
O:
	pH = m.G1
	if pH == 0 {
		goto fp
	}
	bJ = bI
	dv = du
	bK = W
	bL = Z
u:
	pJ = m.G1
	if pJ != 0 {
		goto fq
	}
	dw = base.B2i32(p&1 == 0)
fr:
	pK = m.G1
	if dw|pK != 0 {
		goto fs
	}
	bM = p >> 1
ft:
	pO = m.G1
	if pO == 0 {
		goto fu
	}
	g2 = bM
	g3 = dw
	dx = bK
	eK = bL
fv:
	pQ = m.G1
	if pQ == 0 {
		goto fw
	}
	g4 = g2
	g5 = g3
fx:
	eN = g4
	eO = g5
	eP = dx
	eQ = eK
fy:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(bF == 2) != 0 {
		goto fz
	}
	Y = eN
fA:
	pU = m.G1
	if pU == 0 {
		goto fB
	}
	dz = Y
	dA = eO
	eU = eP
	eV = eQ
P:
	pZ = m.G1
	if pZ != 0 {
		goto fC
	}
	hc = dz - int32(uint32(base.I32_clz(dA))>>3)
fD:
	dB = dA
	dC = eU
	dD = eV
	bN = hc
Q:
	p0 = m.G1
	if p0 == 0 {
		goto fE
	}
	bO = D
	bP = z
	bQ = r
	bR = bN
	aY = p
	dE = dB
	bS = d
	bT = o
	bU = c
	dF = dC
	dG = dD
	bV = V
	bW = A
	bX = e
v:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(bF == 3) != 0 {
		goto fF
	}
	he = bR
fG:
	aZ = bO
	a0 = bP
	a1 = bQ
	eW = he
	hf = aY
	a2 = bS
	a3 = bT
	a4 = bU
	bY = bV
	a5 = bW
	a6 = bX
fH:
	p5 = m.G1
	if p5 != 0 {
		goto fI
	}
	bZ = int32(uint32(eW) >> 5)
	dH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dH&16384 == 0 {
		goto fJ
	}
	if uint32(bZ) < uint32(int32(uint32(dH)>>15)&511) {
		goto fK
	}
fL:
	if dH&8192 != 0 {
		goto fM
	}
	hg = 3
fN:
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	ae = a3
	af = a4
	ag = a5
	ah = a6
	ai = hg
c:
	p9 = m.G1
	if p9 == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	qj = m.G1
	if qj == 1 {
		f = hp
		g = eZ
		h = e0
		i = e1
		j = e2
		k = e3
		l = 24
		goto a
	}
	hs = hr
	ht = eZ
	hu = e0
	hv = hq
	hw = e1
	hx = e2
	hy = e3
	goto bE
fb:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 28
	pf = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(az)))
	ph = *(*int32)(unsafe.Add(a, uint32(az)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pj = *(*int32)(unsafe.Add(a, uint32(az)+20))
	pk = *(*int32)(unsafe.Add(a, uint32(az)+24))
	pl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bD = pm
	p = pl
	gQ = ph
	dp = pi
	bE = pj
	V = pg
	gR = pk
	goto fc
k:
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = dW
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 4
	qf = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = dT
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = dU
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 28
	hp = dI
	eZ = dJ
	e0 = dK
	hq = dO
	e1 = dP
	e2 = dQ
	e3 = dV
	hr = 0
	goto R
fd:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 4
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	bF = pt
	goto fe
ff:
	pv = m.G0
	gS = pv - 16
	m.G0 = gS
	dq = base.B2i32(p == 0)
	A = gS
	goto fg
fh:
	if dq != 0 {
		bJ = bD
		dv = dq
		bK = dp
		bL = bE
		goto u
	}
	gT = p & 3
	if gT != 0 {
		bJ = bD
		dv = gT
		bK = dp
		bL = bE
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	px = base.B2i32(aA&31 != 10)
	if aA&31 != 10 {
		bJ = bD
		dv = px
		bK = aA
		bL = bE
		goto u
	}
	if aA&8192 == 0 {
		aa = D
		ab = z
		ac = r
		ad = d
		ae = o
		af = c
		ag = A
		ah = e
		ai = 1
		goto c
	}
	gU = aA & 16384
	if gU != 0 {
		goto fP
	}
	py = *(*int32)(unsafe.Add(a, uint32(p+16)))
	pz = *(*int32)(unsafe.Add(a, uint32(p+12)))
	gV = py
	eC = pz
fQ:
	dr = gV
	bG = eC
	aW = aA
	ds = base.B2i32(eC == 0)
	gW = gU
	goto fi
fP:
	gV = p + 12
	eC = int32(uint32(aA)>>15) & 511
	goto fQ
fj:
	if ds != 0 {
		bI = dr
		du = bG
		W = aW
		Z = ds
		goto O
	}
	eD = bG<<2 + dr - 4
	aB = bG
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 1 {
		goto fS
	}
	pB = *(*int32)(unsafe.Add(a, uint32(eD)))
	if pB == 0 {
		eD = eD - 4
		aB = aB - 1
		goto fR
	}
fS:
	if gW == 0 {
		goto fT
	}
	bH = int32(uint32(aW)>>15) & 511
fU:
	gX = base.B2i32(uint32(bH) <= uint32(aB))
	if uint32(bH) <= uint32(aB) {
		bI = bH
		du = gX
		W = aW
		Z = aB
		goto O
	}
	eE = bH
	eF = gX
	dt = aB
	goto fk
fT:
	pC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bH = pC
	goto fU
fl:
	m.StepsLeft = b - 1
	Fn3155(m, p, dt)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		dI = D
		dJ = z
		dK = r
		dL = eE
		dM = p
		dN = eF
		dO = d
		dP = o
		dQ = c
		dR = aW
		dS = dt
		dT = V
		dU = A
		dV = e
		dW = 0
		goto k
	}
	goto fm
fn:
	pG = *(*int32)(unsafe.Add(a, uint32(p)))
	gZ = pG
	goto fo
fp:
	if W&16384 == 0 {
		goto fV
	}
	eJ = W & 16744448
	if eJ != 0 {
		g2 = bI
		g3 = eJ
		dx = W
		eK = Z
		goto fv
	}
	bO = D
	bP = z
	bQ = r
	bR = bI
	aY = p
	dE = eJ
	bS = d
	bT = o
	bU = c
	dF = W
	dG = Z
	bV = V
	bW = A
	bX = e
	goto v
fV:
	eG = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if eG == 0 {
		bO = D
		bP = z
		bQ = r
		bR = eG
		aY = p
		dE = du
		bS = d
		bT = o
		bU = c
		dF = W
		dG = Z
		bV = V
		bW = A
		bX = e
		goto v
	}
	eH = eG << 2
	pI = *(*int32)(unsafe.Add(a, uint32(p+16)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+pI-4)))
	if eI == 0 {
		eN = eH
		eO = eI
		eP = W
		eQ = Z
		goto fy
	}
	dz = eH
	dA = eI
	eU = W
	eV = Z
	goto P
fq:
	dw = dv
	goto fr
fs:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(bF == 1) != 0 {
		goto fW
	}
	g1 = bJ
fX:
	bM = g1
	goto ft
fW:
	m.StepsLeft = b - 1
	pM = Fn5792(m, p)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	pN = m.G1
	if pN == g0 {
		dI = D
		dJ = z
		dK = r
		dL = bJ
		dM = p
		dN = dw
		dO = d
		dP = o
		dQ = c
		dR = bK
		dS = bL
		dT = V
		dU = A
		dV = e
		dW = g0
		goto k
	}
	g1 = pM
	goto fX
fu:
	pP = base.B2i32(0 <= bM)
	if 0 <= bM {
		aZ = D
		a0 = z
		a1 = r
		eW = bM
		hf = pP
		a2 = d
		a3 = o
		a4 = c
		bY = V
		a5 = A
		a6 = e
		goto fH
	}
	aa = D
	ab = z
	ac = r
	ad = d
	ae = o
	af = c
	ag = A
	ah = e
	ai = 1
	goto c
fw:
	eL = int32(uint32(dx)>>13) & 2044
	eM = *(*int32)(unsafe.Add(a, uint32(eL+p+8)))
	if eM != 0 {
		dz = eL
		dA = eM
		eU = dx
		eV = eK
		goto P
	}
	g4 = eL
	g5 = eM
	goto fx
fz:
	m.StepsLeft = b - 1
	pS = Fn5989(m, p)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		dI = D
		dJ = z
		dK = r
		dL = eN
		dM = p
		dN = eO
		dO = d
		dP = o
		dQ = c
		dR = eP
		dS = eQ
		dT = V
		dU = A
		dV = e
		dW = 2
		goto k
	}
	Y = pS
	goto fA
fB:
	if Y&1 != 0 {
		goto fY
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g7&16384 == 0 {
		goto fZ
	}
	eR = Y + 12
	g8 = int32(uint32(g7)>>15) & 511
f0:
	aX = eR
	eS = g8<<2 + eR
f1:
	aC = eS
	dy = aX - eS
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aC) <= uint32(aX) {
		eT = dy
		goto f3
	}
	g9 = 4
	ha = dy + g9
	hb = aC - g9
	pX = *(*int32)(unsafe.Add(a, uint32(hb)))
	if pX == 0 {
		aC = hb
		dy = ha
		goto f2
	}
	eT = ha
f3:
	if aC == aX {
		dB = aC
		dC = aX
		dD = eT
		bN = 0
		goto Q
	}
	pY = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	dB = aC
	dC = aX
	dD = eT
	bN = 0 - (dy + int32(uint32(base.I32_clz(pY))>>3))
	goto Q
fY:
	g6 = Y >> 31
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y>>1 ^ g6 - g6
	aX = A + 12
	eS = A + 16
	goto f1
fZ:
	pV = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	pW = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	eR = pV
	g8 = pW
	goto f0
fC:
	hc = dz
	goto fD
fE:
	if uint32(bN) < 5 {
		bO = D
		bP = z
		bQ = r
		bR = bN
		aY = p
		dE = dB
		bS = d
		bT = o
		bU = c
		dF = dC
		dG = dD
		bV = V
		bW = A
		bX = e
		goto v
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if p1&32 != 0 {
		goto f4
	}
	hd = 3
f5:
	aa = D
	ab = z
	ac = r
	ad = d
	ae = o
	af = c
	ag = A
	ah = e
	ai = hd
	goto c
f4:
	hd = 1
	goto f5
fF:
	m.StepsLeft = b - 1
	p3 = Fn3189(m, aY, 16857915)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		dI = bO
		dJ = bP
		dK = bQ
		dL = bR
		dM = aY
		dN = dE
		dO = bS
		dP = bT
		dQ = bU
		dR = dF
		dS = dG
		dT = bV
		dU = bW
		dV = bX
		dW = 3
		goto k
	}
	he = p3
	goto fG
fI:
	ho = hf
f6:
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	ae = a3
	af = a4
	ag = a5
	ah = a6
	ai = ho
	goto c
S:
	hh = 1
	b0 = hh << (uint(eW) % 32)
	b1 = *(*int32)(unsafe.Add(a, uint32(eX+bZ<<2)))
	if b0&b1 != 0 {
		goto f7
	}
	hi = hh
f8:
	if dH&8192 != 0 {
		aa = aZ
		ab = a0
		ac = a1
		ad = a2
		ae = a3
		af = a4
		ag = a5
		ah = a6
		ai = hi
		goto c
	}
	if b1&(b0-1) == 0 {
		goto f9
	}
	if b0&b1 != 0 {
		goto ga
	}
	hj = 3
gb:
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	ae = a3
	af = a4
	ag = a5
	ah = a6
	ai = hj
	goto c
fK:
	eX = bY + 12
	goto S
fJ:
	p6 = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	if uint32(p6) <= uint32(bZ) {
		goto fL
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	eX = p7
	goto S
fM:
	hg = 1
	goto fN
f7:
	hi = 3
	goto f8
T:
	if b0&b1 != 0 {
		goto gc
	}
	hn = 1
gd:
	ho = hn
	goto f6
ge:
	hk = bZ
	eY = eX
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if p8 == 0 {
		goto gg
	}
	if b0&b1 != 0 {
		goto gh
	}
	hm = 3
gi:
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	ae = a3
	af = a4
	ag = a5
	ah = a6
	ai = hm
	goto c
f9:
	if bZ == 0 {
		goto T
	}
	goto ge
ga:
	hj = 1
	goto gb
gg:
	hl = hk - 1
	if hl != 0 {
		hk = hl
		eY = eY + 4
		goto gf
	}
	goto T
gh:
	hm = 1
	goto gi
gc:
	hn = 3
	goto gd
fO:
	m.G0 = ag + 16
	hp = aa
	eZ = ab
	e0 = ac
	hq = ad
	e1 = ae
	e2 = af
	e3 = ah
	hr = ai
	goto R
bF:
	m.G0 = t + 16
	m.StepsLeft = b
	return s
bH:
	hF = 1
	m.StepsLeft = b - 1
	Fn8492(m, e4, hF, 2)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == hF {
		f = e4
		g = hz
		h = hA
		i = hC
		j = hD
		k = hE
		l = 25
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, i3, i4, i5, i6, i7, ab, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var c, S, j, e4, e5, bH, bI, e6, bJ, jh, ji, jj, jk, jl, jm, jn int32
	var p, jo, jp, e7, e8, jq, bK, bL, q, jr, js, e9, fa, fb, dq, bM int32
	var jt, fc, fd, ju, jv, bN, jw, jx, fe, D, ff, jy, fg, fh, fi, T int32
	var K, U, e, jz, fj, jA, jB, fk, jC, jD, jE, jF, dr, jG, a2, ds int32
	var fl, dt, aE, aF, jH, du, fm, bO, dv, fn, dw, dx, jI, fo, jJ, bP int32
	var jK, jL, fp, jM, dy, jN, jO, fq, fr, jP, fs, jQ, Q, jR, jS, jT int32
	var bQ, jU, jV, ft, fu, fv, dz, dA, jW, fw, jX, jY, bR, jZ, fx, j0 int32
	var fy, fz, fA, B, j1, ac, am, aG, j2, fB, j3, fC, j4, fD, fE, dB int32
	var dC, ad, j5, dD, j6, j7, j8, j9, ka, bS, kb, kc, kd, ke, V, fF int32
	var fG, bT, kf, kg, kh, ki, kj, kk, kl, fH, km, fI, kn, bU, dE, ko int32
	var kp, fJ, kq, bV, kr, fK, ks, kt, fL, ku, kv, fM, bW, fN, kw, dF int32
	var fO, kx, ky, fP, bX, kz, kA, kB, kC, kD, kE, kF, bY, kG, kH, kI int32
	var dG, kJ, an, kK, kL, bZ, kM, fQ, kN, b0, aH, kO, fR, fS, b1, kP int32
	var dH, kQ, kR, kS, kT, kU, b2, kV, kW, kX, kY, W, fT, fU, b3, kZ int32
	var k0, k1, k2, k3, k4, k5, fV, k6, fW, k7, b4, dI, k8, k9, fX, la int32
	var b5, lb, fY, lc, ld, fZ, le, lf, f0, b6, f1, lg, dJ, f2, lh, li int32
	var f3, b7, lj, lk, ll, lm, ln, lo, lp, b8, lq, lr, ls, dK, lt, dL int32
	var lu, b9, ca, lv, cb, lw, lx, ly, dM, lz, ag, aI, G, f4, lA, lB int32
	var a3, f5, lC, ao, lD, lE, lF, lG, lH, ap, lI, lJ, lK, lL, lM, lN int32
	var lO, aJ, f6, f7, f8, f9, ga, gb, lP, lQ, lR, lS, lT, lU, lV, dN int32
	var lW, lX, gc, lY, gd, lZ, ge, l3, cc, cd, a4, ce, dO, dP, l4, gf int32
	var l5, l6, cf, l7, dQ, l8, l9, gg, dR, ma, gh, mb, mc, dS, md, me int32
	var mf, gi, gj, gk, gl, mg, mh, mi, mj, mk, ml, aq, mm, mn, mo, mp int32
	var mq, mr, gm, ar, cg, ch, ms, mt, mu, gn, dT, dU, gp, a5, a6, ci int32
	var cj, a7, mv, dV, mw, mx, my, mz, mA, a8, mB, mC, mD, mE, mF, ck int32
	var cl, cm, a9, gq, mG, mH, mI, mJ, mK, mL, mM, dW, mN, mO, gr, mP int32
	var mQ, aK, gs, mR, mS, gt, gu, mT, mU, dX, mV, mW, mX, dY, dZ, d0 int32
	var mY, d1, mZ, m0, m1, gv, gw, gx, gy, gz, m2, m3, m4, m5, m6, m7 int32
	var ba, m8, m9, na, nb, nc, cn, gA, co, cp, cq, nd, ne, gB, gC, gD int32
	var gE, gF, gG, gH, nf, C, ah, aa, gI, cr, aL, cs, ng, nh, ct, ni int32
	var nj, gJ, gK, gL, d2, d3, nk, gM, nl, nm, cu, nn, gN, no, gO, gP int32
	var gQ, X, np, ae, as, cv, gR, nq, gS, nr, gT, gU, cw, gV, d4, cx int32
	var d5, gW, gX, bb, d6, ns, d7, gY, gZ, g, Y, H, bc, g0, cy, cz int32
	var nt, nu, cA, nv, nw, g1, g2, g3, d8, cB, nx, g4, ny, nz, cC, nA int32
	var nB, g5, ai, g6, nC, g7, d9, I, E, aM, nD, bd, cD, g8, nE, g9 int32
	var nF, ha, hb, nG, cE, nH, hc, hd, cF, nI, ea, nJ, nK, nL, nM, nN int32
	var cG, nO, nP, nQ, nR, Z, he, hf, cH, nS, nT, nU, nV, nW, nX, nY int32
	var hg, nZ, hh, n0, cI, eb, n1, n2, hi, n3, cJ, n4, hj, n5, n6, hk int32
	var n7, n8, hl, cK, hm, n9, ec, hn, oa, ob, ho, cL, oc, od, oe, of int32
	var og, oh, oi, cM, oj, ok, ol, ed, om, ee, on, cN, be, oo, bf, op int32
	var oq, or, ef, os, bg, hp, hq, bh, ot, hr, cO, cP, ou, at, ov, ow int32
	var ox, oy, oz, au, oA, oB, oC, oD, oE, oF, oG, aN, hs, ht, hu, hv int32
	var hw, hx, oH, oI, oJ, oK, oL, oM, oN, eg, oO, oP, hy, oQ, hz, oR int32
	var hA, oS, cQ, cR, bi, cS, eh, ei, oT, hB, oU, oV, cT, oW, ej, oX int32
	var oY, hC, ek, oZ, hD, o0, o1, el, o2, o3, o4, hE, hF, hG, hH, o5 int32
	var o6, o7, o8, o9, pa, av, pb, pc, pd, pe, pf, bj, hI, cU, cV, aw int32
	var cW, cX, cY, pg, ph, cZ, pi, ax, pj, pk, pl, pm, pn, ay, po, pp int32
	var pq, pr, ps, pt, pu, aO, hJ, hK, hL, hM, hN, hO, pv, pw, px, py int32
	var pz, pA, pB, em, pC, pD, hP, pE, hQ, pF, hR, pG, c0, c1, bk, c2 int32
	var en, eo, pH, hS, pI, pJ, c3, pK, ep, pL, pM, hT, eq, pN, hU, pO int32
	var pP, er, pQ, pR, pS, hV, hW, hX, hY, pT, pU, pV, pW, pX, pY, az int32
	var pZ, p0, p1, p2, p3, hZ, h0, h1, h2, h3, h4, h5, h6, p4, aj, ak int32
	var aP, bl, bm, bn, F, L, p5, h7, aA, N, J, R, p6, p7, p8, O int32
	var P, p9, c4, qa, bo, qb, es, qc, qd, qe, qf, qg, bp, qh, qi, qj int32
	var qk, ql, c5, c6, c7, bq, h8, qm, qn, qo, qp, qq, qr, qs, et, qt int32
	var qu, h9, qv, qw, aQ, ia, qx, qy, ib, ic, qz, qA, eu, qB, qC, qD int32
	var ev, ew, ex, qE, ey, qF, qG, qH, id, ie, ig, ih, ii, qI, qJ, qK int32
	var qL, qM, qN, br, qO, qP, qQ, qR, qS, ij, qT, bs, qU, ez, qV, qW int32
	var qX, qY, qZ, bt, q0, q1, q2, q3, q4, c8, c9, da, bu, ik, q5, q6 int32
	var q7, q8, q9, ra, rb, eA, rc, rd, il, re, rf, aR, im, rg, rh, in int32
	var io, ri, rj, eB, rk, rl, rm, eC, eD, eE, rn, eF, ro, rp, rq, ip int32
	var iq, ir, is, it, rr, rs, rt, ru, rv, rw, bv, rx, ry, rz, rA, rB int32
	var eG, rC, db, rD, bw, rE, eH, rF, rG, rH, rI, rJ, bx, rK, rL, rM int32
	var rN, rO, dc, dd, de, by, iu, rP, rQ, rR, rS, rT, rU, rV, eI, rW int32
	var rX, iv, rY, rZ, aS, iw, r0, r1, ix, iy, r2, r3, eJ, r4, r5, r6 int32
	var eK, eL, eM, r7, eN, r8, r9, sa, iz, iA, iB, iC, iD, sb, sc, sd int32
	var se, sf, sg, bz, sh, si, sj, sk, sl, iE, sm, bA, sn, eO, so, sp int32
	var sq, sr, ss, bB, st, su, sv, sw, sx, df, dg, dh, bC, iF, sy, sz int32
	var sA, sB, sC, sD, sE, eP, sF, sG, iG, sH, sI, aT, iH, sJ, sK, iI int32
	var iJ, sL, sM, eQ, sN, sO, sP, eR, eS, eT, sQ, eU, sR, sS, sT, iK int32
	var iL, iM, iN, iO, sU, sV, sW, sX, sY, sZ, bD, s0, s1, s2, s3, s4 int32
	var eV, iP, eW, s5, iQ, iR, aU, aV, aW, aX, aY, aZ, aB, a0, s6, d int32
	var k, f, l, n, h, o, i, s7, eX, s8, iS, di, aC, a1, aD, s9 int32
	var iT, iU, iV, bE, bF, bG, dj, ta, tb, dk, tc, iW, td, te, tf, tg int32
	var th, iX, iY, eY, eZ, ti, tj, tk, iZ, i0, e0, dl, dm, dn, tl, tm int32
	var tn, to, e1, i1, e2, tp, do, e3, dp, tq, tr, ts, tt, tu, i2, A int32
	var tv, r, s, t, u, v, w, x, y, z, tw, tx, ty, tz, tA, tB int32
	var af, tC, tD, tE int32
	_, _, _, _, _ = mZ, qF, ro, r8, sR
	al = 0
	i3 = m.G1
	if i3 == 2 {
		goto Y
	}
	c = l0
	S = l1
	j = l2
	e4 = al
	e5 = al
	bH = al
	bI = al
	e6 = al
	bJ = al
Z:
	jh = m.G1
	if jh == 2 {
		goto aa
	}
	p = al
ab:
	jo = m.G1
	if jo == 0 {
		goto ac
	}
	bK = e4
	bL = e5
	q = e6
ad:
	jr = m.G1
	if jr == 0 {
		goto ae
	}
	bM = bL
af:
	jt = m.G1
	fc = 0
	if base.B2i32(jt == fc)|base.B2i32(p == fc) != 0 {
		goto ag
	}
	bN = bK
ah:
	jw = m.G1
	if jw == 0 {
		goto ai
	}
	fe = bN
aj:
	D = fe
	ff = bM
ak:
	jy = m.G1
	if jy == 0 {
		goto al
	}
	T = ff
	K = bH
	U = bI
	e = bJ
am:
	jz = m.G1
	if jz == 0 {
		goto an
	}
	bP = S
ao:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
	dy = bP
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	fr = dy
as:
	jP = m.G1
	if jP == 0 {
		goto at
	}
	fs = fr
au:
	jQ = m.G1
	if jQ == 0 {
		goto av
	}
	Q = fs
aw:
	jR = m.G1
	if jR == 0 {
		goto ax
	}
	bQ = D
ay:
	jU = m.G1
	if jU == 0 {
		goto az
	}
	dA = bQ
aA:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(p == 2) != 0 {
		goto aB
	}
	bR = dA
aC:
	jZ = m.G1
	if jZ == 0 {
		goto aD
	}
	fy = bR
	fz = K
aE:
	fA = fy
	B = fz
aF:
	j1 = m.G1
	if j1 == 0 {
		goto aG
	}
	dB = fA
	dC = T
	ad = U
aH:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(p == 3) != 0 {
		goto aI
	}
	an = dB
aJ:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	bZ = dC
aL:
	kM = m.G1
	if kM == 0 {
		goto aM
	}
	b0 = an
	aH = bZ
aN:
	kO = m.G1
	if kO == 0 {
		goto aO
	}
	b1 = b0
aP:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(p == 4) != 0 {
		goto aQ
	}
	dL = Q
aR:
	lu = m.G1
	if lu == 0 {
		d = c
		k = dL
		f = j
		l = b1
		n = aH
		h = B
		o = ad
		i = e
		goto a
	}
	b9 = dL
	ca = b1
o:
	lv = m.G1
	if lv != 0 {
		goto aS
	}
	cb = b9 | 2
aT:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(p == 5) != 0 {
		goto aU
	}
	dM = c
aV:
	lz = m.G1
	if lz == 0 {
		goto aW
	}
	ag = dM
	aI = cb
	G = ca
	f4 = aH
aX:
	lA = m.G1
	lB = m.G1
	if lB != 0 {
		goto aY
	}
	a3 = base.B2i32(uint32(G) < 128)
aZ:
	if a3 != 0 {
		goto a0
	}
	f5 = 1
a1:
	if f5 != 0 {
		goto a2
	}
a3:
	mr = m.G1
	if mr == 0 {
		goto a4
	}
	cg = a3
	ch = ad
a5:
	ms = m.G1
	if ms == 0 {
		goto a6
	}
	a5 = ag
	a6 = aI
	ci = j
	cj = cg
	a7 = ch
a7:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(p == 7) != 0 {
		goto a8
	}
a9:
	nc = m.G1
	if nc == 0 {
		gD = a5
		gE = a6
		gF = ci
		gG = cj
		gH = a7
		goto ba
	}
	cn = a5
	gA = a6
	co = ci
	cp = cj
	cq = a7
bb:
	nd = m.G1
	if nd == 0 {
		goto bc
	}
	gC = gA
bd:
	gD = cn
	gE = gC
	gF = co
	gG = cp
	gH = cq
ba:
	nf = m.G1
	if nf == 0 {
		goto be
	}
	C = gD
	ah = gE
	aa = gF
	gI = G
	cr = gG
	aL = B
	cs = gH
bf:
	ng = m.G1
	if ng == 0 {
		goto bg
	}
	ct = gI
bh:
	ni = m.G1
	if ni == 0 {
		goto bi
	}
	d3 = ct
bj:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(p == 8) != 0 {
		goto bk
	}
	cu = d3
bl:
	nn = m.G1
	if nn == 0 {
		goto bm
	}
	gO = cu
	gP = aL
bn:
	gQ = gO
	X = gP
bo:
	np = m.G1
	if np == 0 {
		goto bp
	}
	d4 = C
	cx = ah
	d5 = aa
	gW = gQ
	gX = cr
	bb = X
	d6 = cs
bq:
	ns = m.G1
	if ns == 0 {
		goto br
	}
	gY = gW
	gZ = gX
bs:
	g = d4
	Y = cx
	H = d5
	bc = gY
	g0 = gZ
	cy = bb
	cz = d6
bt:
	nt = m.G1
	if nt == 0 {
		goto bu
	}
	cA = g0
bv:
	nv = m.G1
	if nv == 0 {
		goto bw
	}
	cB = cA
bx:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(p == 9) != 0 {
		goto by
	}
	cC = bc
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	g5 = cC
bB:
	ai = g5
	g6 = cB
bC:
	nC = m.G1
	if nC == 0 {
		goto bD
	}
	I = g6
	E = cy
	aM = cz
bE:
	nD = m.G1
	if nD == 0 {
		goto bF
	}
	cE = ai
bG:
	nH = m.G1
	if nH == 0 {
		goto bH
	}
	cF = cE
bI:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(p == 10) != 0 {
		goto bJ
	}
	ee = Y
bK:
	on = m.G1
	if on == 0 {
		d = g
		k = ee
		f = H
		l = cF
		n = I
		h = E
		o = aM
		i = e
		goto a
	}
	cN = ee
	be = cF
p:
	oo = m.G1
	if oo != 0 {
		goto bL
	}
	bf = cN | 1
bM:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(p == 11) != 0 {
		goto bN
	}
	ef = aM
bO:
	os = m.G1
	if os == 0 {
		aU = g
		aV = bf
		aW = H
		aX = be
		aY = I
		aZ = E
		aB = ef
		a0 = e
		goto d
	}
	bg = bf
	hp = be
	hq = ef
	bh = e
bP:
	ot = m.G1
	if ot == 0 {
		goto bQ
	}
	cO = hp
	cP = hq
bR:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(p == 12) != 0 {
		goto bS
	}
bT:
	pf = m.G1
	if pf == 0 {
		d = g
		k = bg
		f = H
		l = cO
		n = I
		h = E
		o = cP
		i = bh
		goto a
	}
	bj = g
	hI = bg
	cU = H
	cV = cO
	aw = I
	cW = E
	cX = cP
	cY = bh
bU:
	pg = m.G1
	if pg == 0 {
		goto bV
	}
	cZ = hI
bW:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(p == 13) != 0 {
		goto bX
	}
bY:
	p3 = m.G1
	if p3 == 0 {
		d = bj
		k = cZ
		f = cU
		l = cV
		n = aw
		h = cW
		o = cX
		i = cY
		goto a
	}
	hZ = bj
	h0 = cZ
	h1 = cU
	h2 = cV
	h3 = aw
	h4 = cW
	h5 = cX
	h6 = cY
bZ:
	p4 = m.G1
	if p4 == 0 {
		goto b0
	}
	aj = hZ
	ak = h0
	aP = h1
	bl = h2
	bm = h3
	bn = h4
	F = h5
	L = h6
g:
	p5 = m.G1
	if p5 == 0 {
		goto b1
	}
	N = bl
	J = bm
	R = bn
b2:
	p6 = m.G1
	if p6 == 0 {
		goto b3
	}
	O = aj
	P = aP
b4:
	p9 = m.G1
	if p9 == 0 {
		goto b5
	}
	c4 = ak
b6:
	qa = m.G1
	if qa == 0 {
		goto b7
	}
	bo = c4
b8:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(p == 14) != 0 {
		goto b9
	}
ca:
	qS = m.G1
	if qS == 0 {
		aU = O
		aV = bo
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	ij = bo
cb:
	qT = m.G1
	if qT == 0 {
		goto cc
	}
	bs = ij
cd:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(p == 15) != 0 {
		goto ce
	}
cf:
	rB = m.G1
	if rB == 0 {
		aU = O
		aV = bs
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	eG = bs
cg:
	rC = m.G1
	if rC != 0 {
		goto ch
	}
	db = base.B2i32(eG == 0)
ci:
	rD = m.G1
	if rD == 0 {
		goto cj
	}
	bw = db
ck:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(p == 16) != 0 {
		goto cl
	}
cm:
	sl = m.G1
	if sl == 0 {
		aU = O
		aV = bw
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	iE = bw
cn:
	sm = m.G1
	if sm == 0 {
		goto co
	}
	bA = iE
cp:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(p == 17) != 0 {
		goto cq
	}
cr:
	s4 = m.G1
	if s4 == 0 {
		aU = O
		aV = bA
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	eV = O
	iP = bA
	eW = P
cs:
	s5 = m.G1
	if s5 == 0 {
		goto ct
	}
	iR = iP
cu:
	aU = eV
	aV = iR
	aW = eW
	aX = N
	aY = J
	aZ = R
	aB = F
	a0 = L
d:
	s6 = m.G1
	if s6 == 0 {
		goto cv
	}
	d = aU
	k = aV
	f = aW
	l = aX
	n = aY
	h = aZ
	o = aB
	i = a0
a:
	s7 = m.G1
	if s7 == 0 {
		goto cw
	}
	di = k
	aC = l
	a1 = n
	aD = o
cx:
	s9 = m.G1
	if s9 == 0 {
		goto cy
	}
	bE = di
	bF = f
	bG = h
	dj = i
cz:
	ta = m.G1
	if ta == 0 {
		goto cA
	}
	dk = dj
cB:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(p == 18) != 0 {
		goto cC
	}
cD:
	te = m.G1
	if te == 0 {
		goto cE
	}
	iY = bE
cF:
	eY = iY
	eZ = dk
cG:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(p == 19) != 0 {
		goto cH
	}
cI:
	tk = m.G1
	if tk == 0 {
		goto cJ
	}
	i0 = eY
cK:
	e0 = i0
	dl = bF
	dm = bG
	dn = eZ
cL:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(p == 20) != 0 {
		goto cM
	}
cN:
	tn = m.G1
	if tn == 0 {
		goto cO
	}
	do = e0
	e3 = aC
	dp = a1
cP:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(p == 21) != 0 {
		goto cQ
	}
cR:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(p == 22) != 0 {
		goto cS
	}
cT:
	tu = m.G1
	if tu != 0 {
		goto cU
	}
	i2 = 0
cV:
	A = i2
c:
	tv = m.G1
	if tv == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 36
	i7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	je = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = i8
	S = jg
	j = i9
	e4 = ja
	e5 = jb
	bH = jc
	bI = jd
	e6 = je
	bJ = jf
	goto Z
b:
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = z
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 4
	tB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = y
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE + 36
	m.StepsLeft = b
	return 0
aa:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	p = jn
	goto ab
ac:
	jp = m.G0
	e7 = jp - 96
	m.G0 = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	jq = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bK = e8
	bL = base.B2i32(uint32(jq) <= uint32(e8))
	q = e7
	goto ad
ae:
	if bL != 0 {
		dq = bL
		goto q
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	e9 = js & 64
	if e9 != 0 {
		dq = e9
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fb = base.B2i32(uint32(fa) < 2)
	if uint32(fa) < 2 {
		D = bK
		ff = fb
		goto ak
	}
	dq = fb
q:
	bM = dq
	goto af
ag:
	fd = 1
	m.StepsLeft = b - 1
	ju = Fn6256(m, c, fd)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == fd {
		r = c
		s = S
		t = j
		u = bK
		v = bM
		w = bH
		x = bI
		y = bJ
		z = 0
		goto b
	}
	bN = ju
	goto ah
ai:
	if bN != 0 {
		d = c
		k = S
		f = j
		l = bN
		n = bM
		h = bH
		o = bI
		i = bJ
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c+40)))
	fe = jx
	goto aj
al:
	fg = c + 40
	fh = D + 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	T = fi
	K = fh
	U = fg
	e = fi - 13
	goto am
an:
	switch e {
	case 0:
		goto cX
	default:
		bj = c
		hI = S
		cU = j
		cV = D
		aw = T
		cW = K
		cX = U
		cY = e
		goto bU
	case 35, 36, 37, 38, 39, 40, 41, 42:
		goto cY
	case 54:
		C = c
		ah = S
		aa = j
		gI = D
		cr = T
		aL = K
		cs = U
		goto bf
	case 64:
		Q = S
		goto aw
	case 79:
		A = T
		goto c
	case 84:
		goto cZ
	case 85:
		fr = S
		goto as
	case 86:
		d4 = c
		cx = S
		d5 = j
		gW = D
		gX = T
		bb = K
		d6 = U
		goto bq
	case 88:
		goto c0
	case 89:
		goto c1
	case 97:
		goto r
	case 101:
		goto c2
	case 102:
		fs = S
		goto au
	case 103:
		hZ = c
		h0 = S
		h1 = j
		h2 = D
		h3 = T
		h4 = K
		h5 = U
		h6 = e
		goto bZ
	case 105:
		goto c3
	case 107:
	}
	bP = q + 80
	goto ao
cY:
	*(*int32)(unsafe.Add(a, uint32(U))) = D
	fk = c + 240
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	jD = jC & 65471
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(jD)
	jE = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(D) <= uint32(jE) {
		a2 = D
		goto h
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if jF != 10 {
		a2 = D
		goto h
	}
	dr = D - 1
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if jG != 13 {
		a2 = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = dr
	a2 = dr
h:
	ds = 8
	fl = q + 76
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	dt = 3
	aE = 0
	aF = a2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	du = int32(*(*int8)(unsafe.Add(a, uint32(jH)+uint32(_consts[9]))))
	if du == -1 {
		goto c4
	}
	if ds <= du {
		goto c5
	}
	fm = ds * aE
	bO = fm + du
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(ds)*base.I64_extend_i32_u(aE))>>32) == 0)&base.B2i32(uint32(fm) <= uint32(bO)) == 0 {
		goto c6
	}
c7:
	dv = aF + 1
	if dt < 0 {
		aE = bO
		aF = dv
		goto s
	}
	fn = dt - 1
	if fn != 0 {
		dt = fn
		aE = bO
		aF = dv
		goto s
	}
	dw = bO
	dx = dv
t:
	*(*int32)(unsafe.Add(a, uint32(q+80))) = dx - a2
	jI = *(*int32)(unsafe.Add(a, uint32(q)+80))
	fo = c + 40
	jJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jI + jJ
	A = dw
	goto c
c0:
	A = 27
	goto c
cZ:
	A = 7
	goto c
c3:
	A = 11
	goto c
c1:
	A = 12
	goto c
c2:
	A = 13
	goto c
r:
	A = 10
	goto c
cX:
	fj = 13
	jA = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(jA) <= uint32(K) {
		A = fj
		goto c
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if jB != 10 {
		A = fj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = D + 2
	goto r
c4:
	dw = aE
	dx = aF
	goto t
c5:
	dw = aE
	dx = aF
	goto t
c6:
	*(*int32)(unsafe.Add(a, uint32(fl))) = 1
	goto c7
ap:
	m.StepsLeft = b - 1
	jL = Fn6278(m, c, bP)
	a = m.M
	b = m.StepsLeft
	fp = 1
	jM = m.G1
	if jM == fp {
		r = c
		s = bP
		t = j
		u = D
		v = T
		w = K
		x = U
		y = e
		z = fp
		goto b
	}
	dy = jL
	goto aq
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if jO != 0 {
		goto c8
	}
	fq = 0
c9:
	A = fq
	goto c
c8:
	fq = dy
	goto c9
at:
	A = 8
	goto c
av:
	A = 32
	goto c
ax:
	jS = base.B2i32(1 < uint32(Q))
	if 1 < uint32(Q) {
		d = c
		k = Q
		f = j
		l = jS
		n = T
		h = K
		o = U
		i = e
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bQ = base.B2i32(uint32(jT) <= uint32(K))
	goto ay
az:
	if bQ != 0 {
		dz = bQ
		goto u
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	ft = jV & 64
	if ft != 0 {
		dz = ft
		goto u
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fv = base.B2i32(uint32(fu) < 2)
	if uint32(fu) < 2 {
		fA = fv
		B = K
		goto aF
	}
	dz = fv
u:
	dA = dz
	goto aA
aB:
	fw = 1
	m.StepsLeft = b - 1
	jX = Fn6256(m, c, fw)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == fw {
		r = c
		s = Q
		t = j
		u = dA
		v = T
		w = K
		x = U
		y = e
		z = 2
		goto b
	}
	bR = jX
	goto aC
aD:
	if bR != 0 {
		d = c
		k = Q
		f = j
		l = bR
		n = T
		h = K
		o = U
		i = e
		goto a
	}
	fx = c + 40
	j0 = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = fx
	fz = j0
	goto aE
aG:
	ac = B + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ac
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aG = base.B2i32(am == 45)
	if aG != 0 {
		dB = am
		dC = ac
		ad = aG
		goto aH
	}
	j2 = base.B2i32(am != 13)
	if am != 13 {
		d = c
		k = j2
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	j3 = base.B2i32(uint32(fB) <= uint32(ac))
	if uint32(fB) <= uint32(ac) {
		d = c
		k = j3
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	j4 = base.B2i32(fC != 10)
	if fC != 10 {
		d = c
		k = j4
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fD = c + 40
	fE = B + 2
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	d = c
	k = fE
	f = j
	l = fD
	n = ac
	h = B
	o = aG
	i = e
	goto a
aI:
	dD = 0
	j6 = m.G1
	if j6 == 2 {
		goto da
	}
	V = c
	fF = dD
	fG = dD
	bT = 1
db:
	kf = m.G1
	if kf == 2 {
		goto dc
	}
	fH = dD
dd:
	km = m.G1
	if km == 0 {
		goto de
	}
	bU = fF
	dE = fG
df:
	ko = m.G1
	if ko == 0 {
		goto dg
	}
	bV = dE
dh:
	kr = m.G1
	fK = 0
	if base.B2i32(kr == fK)|base.B2i32(fH == fK) != 0 {
		goto di
	}
	fL = bT
dj:
	ku = m.G1
	if ku == 0 {
		goto dk
	}
	fM = bU
dl:
	bW = fM
	fN = bV
dm:
	kw = m.G1
	if kw == 0 {
		goto dn
	}
	fP = fN
do:
	bX = fP
i:
	kz = m.G1
	if kz == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kJ = m.G1
	if kJ == 1 {
		r = c
		s = Q
		t = j
		u = dB
		v = dC
		w = B
		x = ad
		y = e
		z = 3
		goto b
	}
	an = dG
	goto aJ
da:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 16
	ka = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(bS)))
	kc = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	V = kb
	fF = ke
	fG = kd
	bT = kc
	goto db
dq:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bU
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 16
	dG = 0
	goto j
dc:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fH = kl
	goto dd
de:
	fI = *(*int32)(unsafe.Add(a, uint32(V+40)))
	kn = *(*int32)(unsafe.Add(a, uint32(V+44)))
	bU = fI
	dE = base.B2i32(uint32(kn) <= uint32(fI))
	goto df
dg:
	if dE != 0 {
		goto v
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(V+240))))
	if kp&64 != 0 {
		goto v
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(V+32)))
	kq = base.B2i32(uint32(fJ) < 2)
	if uint32(fJ) < 2 {
		bW = bU
		fN = kq
		goto dm
	}
v:
	bV = -1
	goto dh
di:
	m.StepsLeft = b - 1
	ks = Fn6256(m, V, bT)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto dq
	}
	fL = ks
	goto dj
dk:
	if fL != 0 {
		bX = bV
		goto i
	}
	kv = *(*int32)(unsafe.Add(a, uint32(V+40)))
	fM = kv
	goto dl
dn:
	dF = bW + 1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = dF
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fO != 13 {
		bX = fO
		goto i
	}
	kx = *(*int32)(unsafe.Add(a, uint32(V+44)))
	if uint32(kx) <= uint32(dF) {
		goto dr
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if ky != 10 {
		bX = 13
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+40))) = bW + 2
	fP = 10
	goto do
dr:
	dG = 13
	goto j
dp:
	dG = bX
	goto j
aK:
	kL = base.B2i32(an == -1)
	if an == -1 {
		d = c
		k = Q
		f = j
		l = an
		n = kL
		h = B
		o = ad
		i = e
		goto a
	}
	bZ = base.B2i32(an != 92)
	goto aL
aM:
	if bZ != 0 {
		ag = c
		aI = Q
		G = an
		f4 = bZ
		goto aX
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+40)))
	kN = *(*int32)(unsafe.Add(a, uint32(c+44)))
	b0 = fQ
	aH = base.B2i32(uint32(kN) <= uint32(fQ))
	goto aN
aO:
	if aH != 0 {
		b9 = Q
		ca = b0
		goto o
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fS = base.B2i32(fR|32 != 117)
	if fR|32 != 117 {
		b9 = Q
		ca = fS
		goto o
	}
	b1 = fS
	goto aP
aQ:
	dH = 0
	kQ = m.G1
	if kQ == 2 {
		goto ds
	}
	W = c
	fT = dH
	fU = dH
	b3 = 1
dt:
	kZ = m.G1
	if kZ == 2 {
		goto du
	}
	fV = dH
dv:
	k6 = m.G1
	if k6 == 0 {
		goto dw
	}
	b4 = fT
	dI = fU
dx:
	k8 = m.G1
	if k8 == 0 {
		goto dy
	}
	b5 = dI
dz:
	lb = m.G1
	fY = 0
	if base.B2i32(lb == fY)|base.B2i32(fV == fY) != 0 {
		goto dA
	}
	fZ = b3
dB:
	le = m.G1
	if le == 0 {
		goto dC
	}
	f0 = b4
dD:
	b6 = f0
	f1 = b5
dE:
	lg = m.G1
	if lg == 0 {
		goto dF
	}
	f3 = f1
dG:
	b7 = f3
k:
	lj = m.G1
	if lj == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lt = m.G1
	if lt == 1 {
		r = c
		s = Q
		t = j
		u = b1
		v = aH
		w = B
		x = ad
		y = e
		z = 4
		goto b
	}
	dL = dK
	goto aR
ds:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(b2)))
	kW = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	W = kV
	fT = kY
	fU = kX
	b3 = kW
	goto dt
dI:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = 0
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = W
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b4
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 16
	dK = 0
	goto l
du:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	fV = k5
	goto dv
dw:
	fW = *(*int32)(unsafe.Add(a, uint32(W+40)))
	k7 = *(*int32)(unsafe.Add(a, uint32(W+44)))
	b4 = fW
	dI = base.B2i32(uint32(k7) <= uint32(fW))
	goto dx
dy:
	if dI != 0 {
		goto w
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(W+240))))
	if k9&64 != 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W+32)))
	la = base.B2i32(uint32(fX) < 2)
	if uint32(fX) < 2 {
		b6 = b4
		f1 = la
		goto dE
	}
w:
	b5 = -1
	goto dz
dA:
	m.StepsLeft = b - 1
	lc = Fn6256(m, W, b3)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		goto dI
	}
	fZ = lc
	goto dB
dC:
	if fZ != 0 {
		b7 = b5
		goto k
	}
	lf = *(*int32)(unsafe.Add(a, uint32(W+40)))
	f0 = lf
	goto dD
dF:
	dJ = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(W+40))) = dJ
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if f2 != 13 {
		b7 = f2
		goto k
	}
	lh = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if uint32(lh) <= uint32(dJ) {
		goto dJ
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if li != 10 {
		b7 = 13
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(W+40))) = b6 + 2
	f3 = 10
	goto dG
dJ:
	dK = 13
	goto l
dH:
	dK = b7
	goto l
aS:
	cb = b9
	goto aT
aU:
	m.StepsLeft = b - 1
	lx = Fn6272(m, c, cb, j)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		r = c
		s = cb
		t = j
		u = ca
		v = aH
		w = B
		x = ad
		y = e
		z = 5
		goto b
	}
	dM = lx
	goto aV
aW:
	A = dM | 128
	goto c
aY:
	a3 = f4
	goto aZ
a0:
	f5 = lA
	goto a1
a2:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(p == 6) != 0 {
		goto dK
	}
dL:
	mq = m.G1
	if mq == 0 {
		d = ag
		k = aI
		f = j
		l = G
		n = a3
		h = B
		o = ad
		i = e
		goto a
	}
	goto a3
dK:
	ao = 0
	lD = m.G1
	if lD == 2 {
		goto dM
	}
	aJ = ag
	f6 = ao
	f7 = ao
	f8 = ao
	f9 = ao
	ga = ao
	gb = ao
dN:
	lP = m.G1
	if lP == 2 {
		goto dO
	}
	dN = ao
dP:
	lW = m.G1
	if lW == 0 {
		goto dQ
	}
	cc = f6
	cd = f7
	a4 = f8
	ce = f9
	dO = ga
	dP = gb
dR:
	l4 = m.G1
	gf = 0
	if base.B2i32(l4 == gf)|base.B2i32(dN == gf) != 0 {
		goto dS
	}
	cf = cc
dT:
	l7 = m.G1
	if l7 != 0 {
		goto dU
	}
	dQ = base.B2i32(0 < cf)
dV:
	l8 = m.G1
	if l8 == 0 {
		goto dW
	}
	dR = ce
dX:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(dN == 1) != 0 {
		goto dY
	}
dZ:
	mc = m.G1
	if mc == 0 {
		goto x
	}
	dS = dR
d0:
	md = m.G1
	if md == 0 {
		goto d1
	}
x:
	mf = m.G1
	if mf == 0 {
		goto d2
	}
y:
	mp = m.G1
	if mp == 1 {
		r = ag
		s = aI
		t = j
		u = G
		v = a3
		w = B
		x = ad
		y = e
		z = 6
		goto b
	}
	goto dL
dM:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 28
	lH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(ap)))
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	lO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aJ = lI
	f6 = lO
	f7 = lJ
	f8 = lK
	f9 = lL
	ga = lM
	gb = lN
	goto dN
z:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = gl
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = gk
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = dP
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 28
	goto y
dO:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	dN = lV
	goto dP
dQ:
	lX = m.G0
	gc = lX - 16
	m.G0 = gc
	lY = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	gd = aJ + 156
	lZ = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = aJ + 40
	l3 = *(*int32)(unsafe.Add(a, uint32(ge)))
	cc = l3 - 1
	cd = lY
	a4 = gc
	ce = ge
	dO = gd
	dP = lZ
	goto dR
dS:
	m.StepsLeft = b - 1
	l5 = Fn3503(m, cc, cd, dP)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		gi = cc
		gj = cd
		gk = ce
		gl = 0
		goto z
	}
	cf = l5
	goto dT
dU:
	dQ = cd
	goto dV
dW:
	if dQ != 0 {
		dS = ce
		goto d0
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	gg = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = gg
	dR = gg
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn6129(m, aJ, 0, 16959247, a4)
	a = m.M
	b = m.StepsLeft
	gh = 1
	mb = m.G1
	if mb == gh {
		gi = cf
		gj = dQ
		gk = dR
		gl = gh
		goto z
	}
	goto dZ
d1:
	me = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cf + me - 1
	goto x
d2:
	m.G0 = a4 + 16
	goto y
a4:
	switch G - 9 {
	case 0:
		goto d3
	case 1:
		goto d4
	case 2:
		goto d5
	case 3:
		goto d6
	case 4:
		goto d7
	default:
		gm = 0
	case 23:
		goto d8
	}
d9:
	ar = gm
e:
	cg = ar
	ch = base.B2i32(ar == 0)
	goto a5
d6:
	gm = 102
	goto d9
d7:
	ar = 114
	goto e
d5:
	ar = 118
	goto e
d3:
	ar = 116
	goto e
d4:
	ar = 110
	goto e
d8:
	ar = 115
	goto e
a6:
	if ch != 0 {
		cn = ag
		gA = aI
		co = j
		cp = cg
		cq = ch
		goto bb
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ag+144)))
	mu = *(*int32)(unsafe.Add(a, uint32(ag+148)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	gn = 16907126
	if G == 127 {
		goto ea
	}
	dT = 16907086
eb:
	if uint32(G) < 32 {
		goto ec
	}
	dU = dT
ed:
	if aI != 0 {
		goto ee
	}
	gp = 16907126
ef:
	a5 = mu
	a6 = gp
	ci = dU
	cj = dT
	a7 = mt
	goto a7
ea:
	dT = gn
	goto eb
ec:
	dU = gn
	goto ed
ee:
	gp = dU
	goto ef
a8:
	dV = 0
	mw = m.G1
	if mw == 2 {
		goto eg
	}
	ck = a5
	cl = a7
	cm = a6
	a9 = q
	gq = dV
eh:
	mG = m.G1
	if mG == 2 {
		goto ei
	}
	dW = dV
ej:
	mN = m.G1
	if mN == 0 {
		goto ek
	}
	aK = gq
	gs = dV
el:
	mR = m.G1
	if mR == 0 {
		goto em
	}
en:
	mS = m.G1
	gt = 0
	if base.B2i32(mS == gt)|base.B2i32(dW == gt) != 0 {
		goto eo
	}
	dX = a9
ep:
	mV = m.G1
	if mV == 0 {
		goto eq
	}
	dY = ck
	dZ = cl
	d0 = cm
er:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(dW == 1) != 0 {
		goto es
	}
A:
	m1 = m.G1
	if m1 == 0 {
		goto et
	}
B:
	nb = m.G1
	if nb == 1 {
		r = a5
		s = a6
		t = ci
		u = G
		v = cj
		w = B
		x = a7
		y = e
		z = 7
		goto b
	}
	goto a9
eg:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 20
	mA = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(a8)))
	mC = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	mF = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ck = mB
	cl = mC
	cm = mD
	a9 = mE
	gq = mF
	goto eh
C:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = gz
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = gv
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = aK
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 20
	goto B
ei:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	dW = mM
	goto ej
ek:
	mO = m.G0
	gr = mO - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	mP = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	aK = gr
	gs = base.B2i32(mQ == 2)
	goto el
em:
	if gs != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = a9
	goto en
eo:
	gu = 0
	m.StepsLeft = b - 1
	mT = Fn3894(m, gu, ck, cl, cm, a9)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		gv = ck
		gw = cl
		gx = cm
		gy = a9
		gz = gu
		goto C
	}
	dX = mT
	goto ep
eq:
	mW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dX
	mX = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = mX
	dZ = aK + 12
	d0 = mW
	goto er
es:
	d1 = 1
	m.StepsLeft = b - 1
	mZ = Fn8603(m, d0, dY, d1, dZ)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == d1 {
		gv = dY
		gw = dZ
		gx = d0
		gy = dX
		gz = d1
		goto C
	}
	goto A
et:
	m.G0 = aK + 16
	goto B
bc:
	ne = base.B2i32(uint32(G) < 32)
	if uint32(G) < 32 {
		d = cn
		k = ne
		f = co
		l = G
		n = cp
		h = B
		o = cq
		i = e
		goto a
	}
	gB = base.B2i32(G == 127)
	if G == 127 {
		d = cn
		k = gB
		f = co
		l = G
		n = cp
		h = B
		o = cq
		i = e
		goto a
	}
	gC = gB
	goto bd
be:
	A = G | 128
	goto c
bg:
	nh = *(*int32)(unsafe.Add(a, uint32(C+44)))
	ct = base.B2i32(uint32(nh) <= uint32(aL))
	goto bh
bi:
	if ct != 0 {
		d2 = ct
		goto D
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(C+240))))
	gJ = nj & 64
	if gJ != 0 {
		d2 = gJ
		goto D
	}
	gK = *(*int32)(unsafe.Add(a, uint32(C+32)))
	gL = base.B2i32(uint32(gK) < 2)
	if uint32(gK) < 2 {
		gQ = gL
		X = aL
		goto bo
	}
	d2 = gL
D:
	d3 = d2
	goto bj
bk:
	gM = 1
	m.StepsLeft = b - 1
	nl = Fn6256(m, C, gM)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == gM {
		r = C
		s = ah
		t = aa
		u = d3
		v = cr
		w = aL
		x = cs
		y = e
		z = 8
		goto b
	}
	cu = nl
	goto bl
bm:
	if cu != 0 {
		d = C
		k = ah
		f = aa
		l = cu
		n = cr
		h = aL
		o = cs
		i = e
		goto a
	}
	gN = C + 40
	no = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = gN
	gP = no
	goto bn
bp:
	ae = X + 1
	*(*int32)(unsafe.Add(a, uint32(C+40))) = ae
	as = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cv = base.B2i32(as != 13)
	if cv == 0 {
		goto eu
	}
	cw = ah & 1
	if cw != 0 {
		d = C
		k = ah
		f = aa
		l = ae
		n = as
		h = X
		o = cw
		i = e
		goto a
	}
	gV = base.B2i32(as == 45)
	if as == 45 {
		g = C
		Y = ah
		H = aa
		bc = ae
		g0 = gV
		cy = X
		cz = cw
		goto bt
	}
	d = C
	k = ah
	f = aa
	l = ae
	n = gV
	h = X
	o = cw
	i = e
	goto a
eu:
	gR = *(*int32)(unsafe.Add(a, uint32(C+44)))
	nq = base.B2i32(uint32(gR) <= uint32(ae))
	if uint32(gR) <= uint32(ae) {
		d = C
		k = nq
		f = aa
		l = ae
		n = as
		h = X
		o = cv
		i = e
		goto a
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	nr = base.B2i32(gS != 10)
	if gS != 10 {
		d = C
		k = nr
		f = aa
		l = ae
		n = as
		h = X
		o = cv
		i = e
		goto a
	}
	gT = C + 40
	gU = X + 2
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	d = C
	k = gU
	f = aa
	l = gT
	n = as
	h = X
	o = cv
	i = e
	goto a
br:
	d7 = cx & 1
	if d7 != 0 {
		d = d4
		k = cx
		f = d5
		l = bb
		n = d7
		h = bb
		o = d6
		i = e
		goto a
	}
	gY = bb
	gZ = d7
	goto bs
bu:
	nu = *(*int32)(unsafe.Add(a, uint32(g+44)))
	cA = base.B2i32(uint32(nu) <= uint32(bc))
	goto bv
bw:
	if cA != 0 {
		d8 = cA
		goto E
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g+240))))
	g1 = nw & 64
	if g1 != 0 {
		d8 = g1
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	g3 = base.B2i32(uint32(g2) < 2)
	if uint32(g2) < 2 {
		ai = bc
		g6 = g3
		goto bC
	}
	d8 = g3
E:
	cB = d8
	goto bx
by:
	g4 = 1
	m.StepsLeft = b - 1
	ny = Fn6256(m, g, g4)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == g4 {
		r = g
		s = Y
		t = H
		u = bc
		v = cB
		w = cy
		x = cz
		y = e
		z = 9
		goto b
	}
	cC = ny
	goto bz
bA:
	if cC != 0 {
		d = g
		k = Y
		f = H
		l = cC
		n = cB
		h = cy
		o = cz
		i = e
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(g+40)))
	g5 = nB
	goto bB
bD:
	g7 = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g+40))) = g7
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if d9 != 63 {
		I = d9
		E = g7
		aM = base.B2i32(d9 == 92)
		goto bE
	}
	A = 127
	goto c
bF:
	if aM != 0 {
		nG = *(*int32)(unsafe.Add(a, uint32(g+44)))
		cE = base.B2i32(uint32(nG) <= uint32(E))
		goto bG
	}
	bd = 13
	cD = base.B2i32(I != bd)
	if I != bd {
		bg = Y
		hp = ai
		hq = bd
		bh = cD
		goto bP
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g+44)))
	nE = base.B2i32(uint32(g8) <= uint32(E))
	if uint32(g8) <= uint32(E) {
		aj = g
		ak = Y
		aP = H
		bl = ai
		bm = nE
		bn = E
		F = bd
		L = cD
		goto g
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	nF = base.B2i32(g9 != 10)
	if g9 != 10 {
		aj = g
		ak = Y
		aP = H
		bl = ai
		bm = nF
		bn = E
		F = bd
		L = cD
		goto g
	}
	ha = g + 40
	hb = ai + 2
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	aj = g
	ak = Y
	aP = H
	bl = hb
	bm = ha
	bn = E
	F = 10
	L = cD
	goto g
bH:
	if cE != 0 {
		cN = Y
		be = cE
		goto p
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	hd = base.B2i32(hc|32 != 117)
	if hc|32 != 117 {
		cN = Y
		be = hd
		goto p
	}
	cF = hd
	goto bI
bJ:
	ea = 0
	nJ = m.G1
	if nJ == 2 {
		goto ev
	}
	Z = g
	he = ea
	hf = ea
	cH = 1
ew:
	nS = m.G1
	if nS == 2 {
		goto ex
	}
	hg = ea
ey:
	nZ = m.G1
	if nZ == 0 {
		goto ez
	}
	cI = he
	eb = hf
eA:
	n1 = m.G1
	if n1 == 0 {
		goto eB
	}
	cJ = eb
eC:
	n4 = m.G1
	hj = 0
	if base.B2i32(n4 == hj)|base.B2i32(hg == hj) != 0 {
		goto eD
	}
	hk = cH
eE:
	n7 = m.G1
	if n7 == 0 {
		goto eF
	}
	hl = cI
eG:
	cK = hl
	hm = cJ
eH:
	n9 = m.G1
	if n9 == 0 {
		goto eI
	}
	ho = hm
eJ:
	cL = ho
m:
	oc = m.G1
	if oc == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	om = m.G1
	if om == 1 {
		r = g
		s = Y
		t = H
		u = cF
		v = I
		w = E
		x = aM
		y = e
		z = 10
		goto b
	}
	ee = ed
	goto bK
ev:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 16
	nN = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(cG)))
	nP = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Z = nO
	he = nR
	hf = nQ
	cH = nP
	goto ew
eL:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = 0
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Z
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cI
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 16
	ed = 0
	goto n
ex:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	hg = nY
	goto ey
ez:
	hh = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	n0 = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	cI = hh
	eb = base.B2i32(uint32(n0) <= uint32(hh))
	goto eA
eB:
	if eb != 0 {
		goto F
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+240))))
	if n2&64 != 0 {
		goto F
	}
	hi = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	n3 = base.B2i32(uint32(hi) < 2)
	if uint32(hi) < 2 {
		cK = cI
		hm = n3
		goto eH
	}
F:
	cJ = -1
	goto eC
eD:
	m.StepsLeft = b - 1
	n5 = Fn6256(m, Z, cH)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		goto eL
	}
	hk = n5
	goto eE
eF:
	if hk != 0 {
		cL = cJ
		goto m
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	hl = n8
	goto eG
eI:
	ec = cK + 1
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = ec
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if hn != 13 {
		cL = hn
		goto m
	}
	oa = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if uint32(oa) <= uint32(ec) {
		goto eM
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if ob != 10 {
		cL = 13
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = cK + 2
	ho = 10
	goto eJ
eM:
	ed = 13
	goto n
eK:
	ed = cL
	goto n
bL:
	bf = cN
	goto bM
bN:
	m.StepsLeft = b - 1
	oq = Fn6272(m, g, bf, H)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		r = g
		s = bf
		t = H
		u = be
		v = I
		w = E
		x = aM
		y = e
		z = 11
		goto b
	}
	ef = oq
	goto bO
bQ:
	hr = base.B2i32(0 <= base.I32_extend8_s(I))
	if 0 <= base.I32_extend8_s(I) {
		aj = g
		ak = bg
		aP = H
		bl = hr
		bm = I
		bn = E
		F = I
		L = bh
		goto g
	}
	cO = hr
	cP = I
	goto bR
bS:
	at = 0
	ov = m.G1
	if ov == 2 {
		goto eN
	}
	aN = g
	hs = at
	ht = at
	hu = at
	hv = at
	hw = at
	hx = at
eO:
	oH = m.G1
	if oH == 2 {
		goto eP
	}
	eg = at
eQ:
	oO = m.G1
	if oO == 0 {
		goto eR
	}
	cQ = hs
	cR = ht
	bi = hu
	cS = hv
	eh = hw
	ei = hx
eS:
	oT = m.G1
	hB = 0
	if base.B2i32(oT == hB)|base.B2i32(eg == hB) != 0 {
		goto eT
	}
	cT = cQ
eU:
	oW = m.G1
	if oW != 0 {
		goto eV
	}
	ej = base.B2i32(0 < cT)
eW:
	oX = m.G1
	if oX == 0 {
		goto eX
	}
	ek = cS
eY:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(eg == 1) != 0 {
		goto eZ
	}
e0:
	o1 = m.G1
	if o1 == 0 {
		goto G
	}
	el = ek
e1:
	o2 = m.G1
	if o2 == 0 {
		goto e2
	}
G:
	o4 = m.G1
	if o4 == 0 {
		goto e3
	}
H:
	pe = m.G1
	if pe == 1 {
		r = g
		s = bg
		t = H
		u = cO
		v = I
		w = E
		x = cP
		y = bh
		z = 12
		goto b
	}
	goto bT
eN:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 28
	oz = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(oz)))
	oA = *(*int32)(unsafe.Add(a, uint32(au)))
	oB = *(*int32)(unsafe.Add(a, uint32(au)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(au)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(au)+20))
	oF = *(*int32)(unsafe.Add(a, uint32(au)+24))
	oG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aN = oA
	hs = oG
	ht = oB
	hu = oC
	hv = oD
	hw = oE
	hx = oF
	goto eO
I:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = hH
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aN
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = hG
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = ei
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 28
	goto H
eP:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	eg = oN
	goto eQ
eR:
	oP = m.G0
	hy = oP - 16
	m.G0 = hy
	oQ = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	hz = aN + 156
	oR = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = aN + 40
	oS = *(*int32)(unsafe.Add(a, uint32(hA)))
	cQ = oS - 1
	cR = oQ
	bi = hy
	cS = hA
	eh = hz
	ei = oR
	goto eS
eT:
	m.StepsLeft = b - 1
	oU = Fn3503(m, cQ, cR, ei)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		hE = cQ
		hF = cR
		hG = cS
		hH = 0
		goto I
	}
	cT = oU
	goto eU
eV:
	ej = cR
	goto eW
eX:
	if ej != 0 {
		el = cS
		goto e1
	}
	oY = *(*int32)(unsafe.Add(a, uint32(eh)))
	hC = *(*int32)(unsafe.Add(a, uint32(oY+4)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hC
	ek = hC
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn6129(m, aN, 0, 16959247, bi)
	a = m.M
	b = m.StepsLeft
	hD = 1
	o0 = m.G1
	if o0 == hD {
		hE = cT
		hF = ej
		hG = ek
		hH = hD
		goto I
	}
	goto e0
e2:
	o3 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cT + o3 - 1
	goto G
e3:
	m.G0 = bi + 16
	goto H
bV:
	ph = base.B2i32(0 <= base.I32_extend8_s(aw))
	if 0 <= base.I32_extend8_s(aw) {
		A = aw
		goto c
	}
	cZ = ph
	goto bW
bX:
	ax = 0
	pj = m.G1
	if pj == 2 {
		goto e4
	}
	aO = bj
	hJ = ax
	hK = ax
	hL = ax
	hM = ax
	hN = ax
	hO = ax
e5:
	pv = m.G1
	if pv == 2 {
		goto e6
	}
	em = ax
e7:
	pC = m.G1
	if pC == 0 {
		goto e8
	}
	c0 = hJ
	c1 = hK
	bk = hL
	c2 = hM
	en = hN
	eo = hO
e9:
	pH = m.G1
	hS = 0
	if base.B2i32(pH == hS)|base.B2i32(em == hS) != 0 {
		goto fa
	}
	c3 = c0
fb:
	pK = m.G1
	if pK != 0 {
		goto fc
	}
	ep = base.B2i32(0 < c3)
fd:
	pL = m.G1
	if pL == 0 {
		goto fe
	}
	eq = c2
ff:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(em == 1) != 0 {
		goto fg
	}
fh:
	pP = m.G1
	if pP == 0 {
		goto J
	}
	er = eq
fi:
	pQ = m.G1
	if pQ == 0 {
		goto fj
	}
J:
	pS = m.G1
	if pS == 0 {
		goto fk
	}
K:
	p2 = m.G1
	if p2 == 1 {
		r = bj
		s = cZ
		t = cU
		u = cV
		v = aw
		w = cW
		x = cX
		y = cY
		z = 13
		goto b
	}
	goto bY
e4:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 28
	pn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(ay)))
	pp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	pq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	pr = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	pt = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aO = po
	hJ = pu
	hK = pp
	hL = pq
	hM = pr
	hN = ps
	hO = pt
	goto e5
L:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = hY
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aO
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = hW
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = hX
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = en
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = eo
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 28
	goto K
e6:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 4
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	em = pB
	goto e7
e8:
	pD = m.G0
	hP = pD - 16
	m.G0 = hP
	pE = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	hQ = aO + 156
	pF = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = aO + 40
	pG = *(*int32)(unsafe.Add(a, uint32(hR)))
	c0 = pG - 1
	c1 = pE
	bk = hP
	c2 = hR
	en = hQ
	eo = pF
	goto e9
fa:
	m.StepsLeft = b - 1
	pI = Fn3503(m, c0, c1, eo)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		hV = c0
		hW = c1
		hX = c2
		hY = 0
		goto L
	}
	c3 = pI
	goto fb
fc:
	ep = c1
	goto fd
fe:
	if ep != 0 {
		er = c2
		goto fi
	}
	pM = *(*int32)(unsafe.Add(a, uint32(en)))
	hT = *(*int32)(unsafe.Add(a, uint32(pM+4)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hT
	eq = hT
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn6129(m, aO, 0, 16959247, bk)
	a = m.M
	b = m.StepsLeft
	hU = 1
	pO = m.G1
	if pO == hU {
		hV = c3
		hW = ep
		hX = eq
		hY = hU
		goto L
	}
	goto fh
fj:
	pR = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = c3 + pR - 1
	goto J
fk:
	m.G0 = bk + 16
	goto K
b0:
	A = 9
	goto c
b1:
	switch F - 9 {
	case 0:
		goto fl
	case 1:
		goto fm
	case 2:
		goto fn
	case 3:
		goto fo
	case 4:
		goto fp
	default:
		h7 = 0
	case 23:
		goto fq
	}
fr:
	aA = h7
f:
	N = base.B2i32(F != 127) & base.B2i32(31 < uint32(F))
	J = aA
	R = base.B2i32(aA == 0)
	goto b2
fo:
	h7 = 102
	goto fr
fp:
	aA = 114
	goto f
fn:
	aA = 118
	goto f
fl:
	aA = 116
	goto f
fm:
	aA = 110
	goto f
fq:
	aA = 115
	goto f
b3:
	if R != 0 {
		eV = aj
		iP = ak
		eW = aP
		goto cs
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aj+144)))
	p8 = *(*int32)(unsafe.Add(a, uint32(aj+148)))
	O = p8
	P = p7
	goto b4
b5:
	if N != 0 {
		eG = ak
		goto cg
	}
	c4 = base.B2i32(ak == 0)
	goto b6
b7:
	if c4 != 0 {
		ij = c4
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = J
	bo = q - -64
	goto b8
b9:
	es = 0
	qc = m.G1
	if qc == 2 {
		goto fs
	}
	c5 = O
	c6 = P
	c7 = 16907126
	bq = bo
	h8 = es
ft:
	qm = m.G1
	if qm == 2 {
		goto fu
	}
	et = es
fv:
	qt = m.G1
	if qt == 0 {
		goto fw
	}
	aQ = h8
	ia = es
fx:
	qx = m.G1
	if qx == 0 {
		goto fy
	}
fz:
	qy = m.G1
	ib = 0
	if base.B2i32(qy == ib)|base.B2i32(et == ib) != 0 {
		goto fA
	}
	eu = bq
fB:
	qB = m.G1
	if qB == 0 {
		goto fC
	}
	ev = c5
	ew = c6
	ex = c7
fD:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(et == 1) != 0 {
		goto fE
	}
M:
	qH = m.G1
	if qH == 0 {
		goto fF
	}
N:
	qR = m.G1
	if qR == 1 {
		r = O
		s = bo
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 14
		goto b
	}
	goto ca
fs:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 20
	qg = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(bp)))
	qi = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ql = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	c5 = qh
	c6 = qi
	c7 = qj
	bq = qk
	h8 = ql
	goto ft
O:
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = ii
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 4
	qN = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(br))) = id
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ih
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = aQ
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 20
	goto N
fu:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	et = qs
	goto fv
fw:
	qu = m.G0
	h9 = qu - 16
	m.G0 = h9
	m.StepsLeft = b - 1
	qv = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	aQ = h9
	ia = base.B2i32(qw == 2)
	goto fx
fy:
	if ia != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bq
	goto fz
fA:
	ic = 0
	m.StepsLeft = b - 1
	qz = Fn3894(m, ic, c5, c6, c7, bq)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		id = c5
		ie = c6
		ig = c7
		ih = bq
		ii = ic
		goto O
	}
	eu = qz
	goto fB
fC:
	qC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = eu
	qD = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = qD
	ew = aQ + 12
	ex = qC
	goto fD
fE:
	ey = 1
	m.StepsLeft = b - 1
	qF = Fn8603(m, ex, ev, ey, ew)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == ey {
		id = ev
		ie = ew
		ig = ex
		ih = eu
		ii = ey
		goto O
	}
	goto M
fF:
	m.G0 = aQ + 16
	goto N
cc:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = J
	bs = q + 48
	goto cd
ce:
	ez = 0
	qV = m.G1
	if qV == 2 {
		goto fG
	}
	c8 = O
	c9 = P
	da = 16907269
	bu = bs
	ik = ez
fH:
	q5 = m.G1
	if q5 == 2 {
		goto fI
	}
	eA = ez
fJ:
	rc = m.G1
	if rc == 0 {
		goto fK
	}
	aR = ik
	im = ez
fL:
	rg = m.G1
	if rg == 0 {
		goto fM
	}
fN:
	rh = m.G1
	in = 0
	if base.B2i32(rh == in)|base.B2i32(eA == in) != 0 {
		goto fO
	}
	eB = bu
fP:
	rk = m.G1
	if rk == 0 {
		goto fQ
	}
	eC = c8
	eD = c9
	eE = da
fR:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(eA == 1) != 0 {
		goto fS
	}
P:
	rq = m.G1
	if rq == 0 {
		goto fT
	}
Q:
	rA = m.G1
	if rA == 1 {
		r = O
		s = bs
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 15
		goto b
	}
	goto cf
fG:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 20
	qZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	q1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	q4 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	c8 = q0
	c9 = q1
	da = q2
	bu = q3
	ik = q4
	goto fH
R:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = it
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ip
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = ir
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = is
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = aR
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 20
	goto Q
fI:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 4
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	eA = rb
	goto fJ
fK:
	rd = m.G0
	il = rd - 16
	m.G0 = il
	m.StepsLeft = b - 1
	re = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	aR = il
	im = base.B2i32(rf == 2)
	goto fL
fM:
	if im != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bu
	goto fN
fO:
	io = 0
	m.StepsLeft = b - 1
	ri = Fn3894(m, io, c8, c9, da, bu)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		ip = c8
		iq = c9
		ir = da
		is = bu
		it = io
		goto R
	}
	eB = ri
	goto fP
fQ:
	rl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eB
	rm = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = rm
	eD = aR + 12
	eE = rl
	goto fR
fS:
	eF = 1
	m.StepsLeft = b - 1
	ro = Fn8603(m, eE, eC, eF, eD)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == eF {
		ip = eC
		iq = eD
		ir = eE
		is = eB
		it = eF
		goto R
	}
	goto P
fT:
	m.G0 = aR + 16
	goto Q
ch:
	db = eG
	goto ci
cj:
	if db != 0 {
		iE = db
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = J
	bw = q + 32
	goto ck
cl:
	eH = 0
	rF = m.G1
	if rF == 2 {
		goto fU
	}
	dc = O
	dd = P
	de = 16907163
	by = bw
	iu = eH
fV:
	rP = m.G1
	if rP == 2 {
		goto fW
	}
	eI = eH
fX:
	rW = m.G1
	if rW == 0 {
		goto fY
	}
	aS = iu
	iw = eH
fZ:
	r0 = m.G1
	if r0 == 0 {
		goto f0
	}
f1:
	r1 = m.G1
	ix = 0
	if base.B2i32(r1 == ix)|base.B2i32(eI == ix) != 0 {
		goto f2
	}
	eJ = by
f3:
	r4 = m.G1
	if r4 == 0 {
		goto f4
	}
	eK = dc
	eL = dd
	eM = de
f5:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(eI == 1) != 0 {
		goto f6
	}
S:
	sa = m.G1
	if sa == 0 {
		goto f7
	}
T:
	sk = m.G1
	if sk == 1 {
		r = O
		s = bw
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 16
		goto b
	}
	goto cm
fU:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 20
	rJ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(bx)))
	rL = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	rO = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	dc = rK
	dd = rL
	de = rM
	by = rN
	iu = rO
	goto fV
U:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = iD
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = iz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = iC
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = aS
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 20
	goto T
fW:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	eI = rV
	goto fX
fY:
	rX = m.G0
	iv = rX - 16
	m.G0 = iv
	m.StepsLeft = b - 1
	rY = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	aS = iv
	iw = base.B2i32(rZ == 2)
	goto fZ
f0:
	if iw != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = by
	goto f1
f2:
	iy = 0
	m.StepsLeft = b - 1
	r2 = Fn3894(m, iy, dc, dd, de, by)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		iz = dc
		iA = dd
		iB = de
		iC = by
		iD = iy
		goto U
	}
	eJ = r2
	goto f3
f4:
	r5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = eJ
	r6 = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = r6
	eL = aS + 12
	eM = r5
	goto f5
f6:
	eN = 1
	m.StepsLeft = b - 1
	r8 = Fn8603(m, eM, eK, eN, eL)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == eN {
		iz = eK
		iA = eL
		iB = eM
		iC = eJ
		iD = eN
		goto U
	}
	goto S
f7:
	m.G0 = aS + 16
	goto T
co:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	bA = q + 16
	goto cp
cq:
	eO = 0
	so = m.G1
	if so == 2 {
		goto f8
	}
	df = O
	dg = P
	dh = 16907203
	bC = bA
	iF = eO
f9:
	sy = m.G1
	if sy == 2 {
		goto ga
	}
	eP = eO
gb:
	sF = m.G1
	if sF == 0 {
		goto gc
	}
	aT = iF
	iH = eO
gd:
	sJ = m.G1
	if sJ == 0 {
		goto ge
	}
gf:
	sK = m.G1
	iI = 0
	if base.B2i32(sK == iI)|base.B2i32(eP == iI) != 0 {
		goto gg
	}
	eQ = bC
gh:
	sN = m.G1
	if sN == 0 {
		goto gi
	}
	eR = df
	eS = dg
	eT = dh
gj:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(eP == 1) != 0 {
		goto gk
	}
V:
	sT = m.G1
	if sT == 0 {
		goto gl
	}
W:
	s3 = m.G1
	if s3 == 1 {
		r = O
		s = bA
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 17
		goto b
	}
	goto cr
f8:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 20
	ss = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(bB)))
	su = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	sw = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	sx = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	df = st
	dg = su
	dh = sv
	bC = sw
	iF = sx
	goto f9
X:
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = iO
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY + 4
	sZ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = iK
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = iL
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = iM
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = aT
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 20
	goto W
ga:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	eP = sE
	goto gb
gc:
	sG = m.G0
	iG = sG - 16
	m.G0 = iG
	m.StepsLeft = b - 1
	sH = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	aT = iG
	iH = base.B2i32(sI == 2)
	goto gd
ge:
	if iH != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bC
	goto gf
gg:
	iJ = 0
	m.StepsLeft = b - 1
	sL = Fn3894(m, iJ, df, dg, dh, bC)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		iK = df
		iL = dg
		iM = dh
		iN = bC
		iO = iJ
		goto X
	}
	eQ = sL
	goto gh
gi:
	sO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = eQ
	sP = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = sP
	eS = aT + 12
	eT = sO
	goto gj
gk:
	eU = 1
	m.StepsLeft = b - 1
	sR = Fn8603(m, eT, eR, eU, eS)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == eU {
		iK = eR
		iL = eS
		iM = eT
		iN = eQ
		iO = eU
		goto X
	}
	goto V
gl:
	m.G0 = aT + 16
	goto W
ct:
	iQ = base.B2i32(N == 0)
	if N == 0 {
		d = eV
		k = iQ
		f = eW
		l = N
		n = J
		h = R
		o = F
		i = L
		goto a
	}
	iR = iQ
	goto cu
cv:
	A = aB & 159
	goto c
cw:
	eX = d + 40
	s8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = f
	iS = *(*int32)(unsafe.Add(a, uint32(d+184)))
	di = base.B2i32(iS == 0)
	aC = eX
	a1 = s8 - f
	aD = iS
	goto cx
cy:
	if di != 0 {
		e0 = di
		dl = f
		dm = h
		dn = i
		goto cL
	}
	iT = d + 48
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = f - iU
	bE = iU
	bF = iV
	bG = iT
	dj = base.B2i32(iV <= 0)
	goto cz
cA:
	if dj != 0 {
		eY = bE
		eZ = dj
		goto cG
	}
	tb = *(*int32)(unsafe.Add(a, uint32(d+156)))
	dk = tb
	goto cB
cC:
	iW = 0
	m.StepsLeft = b - 1
	Fn6261(m, d, aD, bE, bF, dk, iW, iW)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		r = d
		s = bE
		t = bF
		u = aC
		v = a1
		w = bG
		x = aD
		y = dk
		z = 18
		goto b
	}
	goto cD
cE:
	tf = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(d+196))) = tf
	tg = *(*int32)(unsafe.Add(a, uint32(d+40)))
	th = *(*int32)(unsafe.Add(a, uint32(d+36)))
	iX = tg - th
	*(*int32)(unsafe.Add(a, uint32(d+200))) = iX
	iY = iX
	goto cF
cH:
	m.StepsLeft = b - 1
	Fn6097(m, d, 321, 8863)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		r = d
		s = eY
		t = bF
		u = aC
		v = a1
		w = bG
		x = aD
		y = eZ
		z = 19
		goto b
	}
	goto cI
cJ:
	iZ = *(*int32)(unsafe.Add(a, uint32(d+40)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = iZ
	i0 = iZ
	goto cK
cM:
	m.StepsLeft = b - 1
	Fn6098(m, d, 321, 8866)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		r = d
		s = e0
		t = dl
		u = aC
		v = a1
		w = dm
		x = aD
		y = dn
		z = 20
		goto b
	}
	goto cN
cO:
	to = *(*int32)(unsafe.Add(a, uint32(aC)))
	e1 = a1 + to
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1
	i1 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = i1
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = i1
	e2 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = e1 - e2
	tp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = tp - e2
	do = q + 80
	e3 = e2
	dp = e1
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn6110(m, d, do, 16782831)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == 1 {
		r = d
		s = do
		t = dl
		u = e3
		v = dp
		w = dm
		x = aD
		y = dn
		z = 21
		goto b
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn6098(m, d, 321, 8457)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		r = d
		s = do
		t = dl
		u = e3
		v = dp
		w = dm
		x = aD
		y = dn
		z = 22
		goto b
	}
	goto cT
cU:
	i2 = dp
	goto cV
cW:
	m.G0 = q + 96
	m.StepsLeft = b
	return A
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gZ, g0, g1, g2, g3, J, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, c, f, d, dp, ao, dq, dr, ap, ds int32
	var aq, U, ar, dt, Z, aa, ab, hk, hl, hm, hn, ho, hp, hq, h, hr int32
	var hs, du, dv, b9, ht, dw, hu, dx, as, H, V, ac, ag, hv, hw, hx int32
	var aZ, hy, dy, dz, dA, ax, a0, dB, hz, dC, ah, a1, hA, dD, dE, dF int32
	var ca, cb, hB, dG, hC, hD, cc, hE, dH, cd, dI, dJ, dK, dL, W, L int32
	var hF, dM, hG, hH, ce, hI, a2, ay, P, g, hJ, hK, a3, hL, hM, hN int32
	var hO, hP, hQ, dN, hR, hS, a4, cf, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var dO, h1, h2, dP, h3, h4, h5, h6, h7, h8, h9, dQ, ia, ib, ic, dR int32
	var dS, id, az, ie, dT, dU, dV, dW, ig, ih, aA, a5, a6, ii, ij, ik int32
	var il, im, in, io, ip, cg, iq, ir, is, it, iu, iv, iw, dX, ix, iy int32
	var a7, iz, dY, iA, dZ, d0, iB, iC, iD, iE, iF, iG, iH, iI, d1, iJ int32
	var iK, iL, iM, iN, d2, iO, a8, iP, d3, at, d4, d5, iQ, iR, d6, ch int32
	var ci, iS, iT, d7, d8, d9, ea, eb, ec, aB, e, C, i, A, iU, iV int32
	var ed, aC, B, iW, ee, iX, ef, iY, iZ, i0, i1, a9, i2, ba, i3, aD int32
	var i4, i5, i6, i7, i8, bb, i9, ja, jb, jc, bc, eg, eh, ei, jd, je int32
	var jf, jg, jh, ji, jj, ej, jk, jl, cj, ek, el, em, en, eo, jm, bd int32
	var jn, ep, be, eq, bf, jo, er, jp, es, et, eu, ev, ew, jq, ck, cl int32
	var jr, ex, js, jt, ju, jv, jw, jx, jy, jz, bg, jA, jB, jC, jD, cm int32
	var jE, jF, aE, jG, jH, cn, jI, jJ, jK, jL, jM, bh, jN, jO, jP, jQ int32
	var co, bi, ey, ez, jR, jS, jT, jU, jV, jW, jX, eA, jY, jZ, cp, cq int32
	var bj, j0, eB, j1, j2, eC, j3, j4, eD, j5, j6, j7, j8, j9, ka, bk int32
	var kb, kc, kd, eE, ke, eF, ad, kf, kg, bl, kh, ki, cr, kj, eG, kk int32
	var kl, km, kn, eH, I, eI, ko, eJ, au, cs, Q, kp, eK, eL, kq, eM int32
	var ct, kr, eN, aF, ks, cu, kt, aG, cv, ku, eO, bm, kv, eP, eQ, kw int32
	var eR, cw, eS, eT, eU, eV, bn, bo, cx, kx, eW, eX, eY, eZ, e0, e1 int32
	var cy, cz, cA, cB, e2, e3, e4, e5, e6, e7, e8, ae, R, N, af, S int32
	var D, ky, kz, kA, E, kB, kC, bp, kD, bq, kE, aH, kF, kG, kH, kI int32
	var kJ, br, kK, kL, kM, kN, bs, e9, fa, fb, kO, kP, kQ, kR, kS, kT int32
	var kU, fc, kV, kW, cC, fd, fe, ff, fg, fh, kX, bt, kY, fi, bu, fj int32
	var bv, kZ, fk, k0, fl, fm, fn, fo, fp, k1, cD, cE, k2, fq, k3, k4 int32
	var k5, k6, k7, k8, k9, la, bw, lb, lc, ld, le, fr, lf, bx, lg, fs int32
	var ft, by, aI, fu, lh, li, aJ, lj, lk, ll, fv, cF, fw, fx, fy, fz int32
	var bz, lm, ln, bA, lo, lp, cG, lq, fA, lr, fB, bB, X, ls, bC, lt int32
	var fC, lu, cH, cI, lv, lw, aK, lx, ly, lz, lA, lB, lC, lD, lE, bD int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, fD, lN, lO, lP, lQ, lR, lS, lT int32
	var fE, lU, lV, lW, lX, lY, fF, lZ, fG, fH, l3, l4, ai, cJ, av, fI int32
	var l5, fJ, fK, l6, fL, fM, fN, fO, l7, fP, cK, fQ, fR, fS, bE, Y int32
	var aL, O, l8, l9, ma, mb, mc, aM, md, me, mf, mg, mh, mi, mj, mk int32
	var bF, ml, mm, mn, mo, mp, mq, mr, ms, fT, fU, mt, mu, fV, mv, mw int32
	var mx, my, mz, mA, fW, mB, mC, mD, mE, mF, fX, mG, G, mH, mI, mJ int32
	var cL, mK, mL, mM, cM, mN, mO, mP, fY, mQ, bG, mR, fZ, f0, bH, bI int32
	var f1, aN, bJ, mS, mT, mU, f2, mV, bK, mW, mX, mY, cN, mZ, f3, cO int32
	var f4, f5, f6, aO, aP, aQ, aR, m0, m1, bL, f7, bM, aS, f8, m2, m3 int32
	var bN, m4, m5, m6, cP, m7, f9, cQ, ga, gb, gc, bO, bP, m8, bQ, m9 int32
	var gd, na, cR, cS, nb, nc, aT, nd, ne, nf, ng, nh, ni, nj, nk, bR int32
	var nl, nm, nn, no, np, nq, nr, ns, ge, nt, nu, nv, nw, nx, ny, nz int32
	var gf, nA, nB, nC, nD, nE, gg, nF, gh, gi, bS, bT, bU, aU, bV, bW int32
	var bX, bY, nG, nH, aV, gj, nI, nJ, nK, gk, bZ, nL, nM, nN, nO, nP int32
	var nQ, aj, nR, nS, nT, nU, nV, nW, nX, T, gl, gm, cT, cU, gn, cV int32
	var nY, nZ, n0, n1, n2, n3, n4, b0, n5, n6, ak, gp, n7, n8, aW, n9 int32
	var gq, aX, b1, oa, gr, cW, ob, gs, gt, oc, od, b2, cX, aw, cY, b3 int32
	var oe, gu, of, og, oh, oi, oj, gv, ok, ol, b4, cZ, om, on, oo, op int32
	var oq, or, os, gw, ot, gx, c0, ou, gy, ov, ow, gz, ox, oy, oz, oA int32
	var oB, oC, oD, gA, oE, oF, oG, gB, oH, al, oI, oJ, am, b5, oK, gC int32
	var oL, oM, oN, oO, oP, c1, oQ, oR, oS, oT, oU, b6, oV, oW, oX, oY int32
	var aY, c2, gD, gE, oZ, o0, o1, o2, o3, o4, o5, gF, o6, gG, o7, o8 int32
	var o9, gH, c3, b7, pa, gI, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk int32
	var pl, b8, pm, pn, po, pp, pq, c4, c5, c6, c7, pr, ps, pt, pu, pv int32
	var pw, an, px, py, pz, gJ, pA, gK, gL, gM, c8, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, gY, pB, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, pC, pD, do, pE, pF, pG, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, pH, pI, pJ int32
	var pK, pL, pM, K, pN, pO, pP int32
	var pQ int64
	_ = pb
	F = 0
	gZ = m.G1
	if gZ == 2 {
		goto A
	}
	c = l0
	f = l1
	d = l2
	dp = F
	ao = F
	dq = F
	dr = F
	ap = F
	ds = F
	aq = F
	U = F
	ar = F
	dt = F
	Z = F
	aa = F
	ab = F
B:
	hk = m.G1
	if hk == 2 {
		goto C
	}
	h = F
D:
	hr = m.G1
	if hr == 0 {
		goto E
	}
	as = dp
	H = dq
	V = dr
	ac = ds
	ag = dt
F:
	hv = m.G1
	if hv == 0 {
		goto G
	}
	aZ = as
H:
	hy = m.G1
	if hy == 0 {
		goto I
	}
	dy = ao
	dz = ap
J:
	dA = aZ
	ax = dy
	a0 = dz
	dB = aq
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = m.G1
	if hz == 0 {
		goto L
	}
	ah = dA
	a1 = dB
M:
	hA = m.G1
	if hA == 0 {
		goto N
	}
	cb = a1
O:
	hB = m.G1
	dG = 0
	if base.B2i32(hB == dG)|base.B2i32(h == dG) != 0 {
		goto P
	}
Q:
	hD = m.G1
	if hD == 0 {
		goto R
	}
	cc = cb
S:
	hE = m.G1
	if hE == 0 {
		goto T
	}
	dI = ax
	dJ = a0
U:
	dK = ah
	dL = dI
	W = dJ
	L = cc
V:
	hF = m.G1
	if hF == 0 {
		goto W
	}
	a2 = dK
	ay = dL
	P = ac
	g = ar
X:
	hJ = m.G1
	if hJ == 0 {
		goto Y
	}
	a3 = a2
Z:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	az = V
ab:
	ie = m.G1
	if ie == 0 {
		goto ac
	}
	dU = a3
ad:
	dV = dU
	dW = az
ae:
	ig = m.G1
	if ig == 0 {
		goto af
	}
	aA = dV
	a5 = dW
	a6 = Z
ag:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(h == 2) != 0 {
		goto ah
	}
	a8 = U
ai:
	iP = m.G1
	if iP == 0 {
		goto aj
	}
	d3 = aA
	at = a5
	d4 = a8
	d5 = a6
ak:
	iQ = m.G1
	if iQ == 0 {
		goto al
	}
	d7 = d3
	d8 = ay
	d9 = d4
	ea = d5
	eb = aa
am:
	ec = d7
	aB = d8
	e = at
	C = d9
	i = ea
	A = eb
an:
	iU = m.G1
	if iU == 0 {
		goto ao
	}
	aC = ec
	B = ab
ap:
	iW = m.G1
	if aC != 0 {
		goto aq
	}
	ee = 1
ar:
	if ee != 0 {
		goto as
	}
at:
	i0 = m.G1
	if i0 == 0 {
		goto au
	}
	a9 = aC
av:
	i2 = m.G1
	if i2 == 0 {
		goto aw
	}
	ba = a9
ax:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(h == 4) != 0 {
		goto ay
	}
az:
	cm = ba
aA:
	jE = m.G1
	if jE == 0 {
		goto aB
	}
	aE = aB
aC:
	jG = m.G1
	if jG|aE != 0 {
		goto aD
	}
	ad = 2
aE:
	kf = m.G1
	if kf == 0 {
		goto aF
	}
	e3 = cm
	e4 = ad
	e5 = H
	e6 = W
	e7 = P
	e8 = L
aG:
	ae = e3
	R = e4
	N = e5
	af = e6
	S = e7
	D = e8
b:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(h == 6) != 0 {
		goto aH
	}
	E = af
aI:
	kB = m.G1
	if kB == 0 {
		goto aJ
	}
	bp = ae
aK:
	kD = m.G1
	if kD == 0 {
		goto aL
	}
	bq = bp
aM:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(h == 7) != 0 {
		goto aN
	}
aO:
	fr = bq
aP:
	lf = m.G1
	if lf != 0 {
		goto aQ
	}
	bx = base.B2i32(c <= 0)
aR:
	lg = m.G1
	if lg == 0 {
		goto aS
	}
	fs = bx
	ft = R
aT:
	by = fs
	aI = ft
	fu = S
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = m.G1
	if lh == 0 {
		goto aV
	}
	aJ = fu
aW:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(h == 8) != 0 {
		goto aX
	}
aY:
	ll = m.G1
	if ll == 0 {
		goto aZ
	}
	fw = by
	fx = aI
a0:
	fy = fw
	fz = fx
	bz = aJ
a1:
	lm = m.G1
	if lm == 0 {
		goto a2
	}
	bB = fy
	X = fz
a3:
	ls = m.G1
	if ls == 0 {
		goto a4
	}
	bC = bB
a5:
	lt = m.G1
	if lt == 0 {
		goto a6
	}
	cI = bC
a7:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(h == 9) != 0 {
		goto a8
	}
a9:
	aK = cI
d:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(h == 10) != 0 {
		goto ba
	}
	fG = aK
bb:
	fH = fG
bc:
	l3 = m.G1
	if l3 == 0 {
		goto bd
	}
	bE = fH
	Y = X
	aL = N
	O = bz
be:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(h == 11) != 0 {
		goto bf
	}
bg:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(h == 12) != 0 {
		goto bh
	}
bi:
	mc = m.G1
	if mc != 0 {
		goto bj
	}
	aM = c + O + 3
bk:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(h == 13) != 0 {
		goto bl
	}
	G = aL
bm:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(h == 14) != 0 {
		goto bn
	}
	cL = aM
bo:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(h == 15) != 0 {
		goto bp
	}
	cM = cL
bq:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(h == 16) != 0 {
		goto br
	}
	fY = cM
bs:
	mQ = m.G1
	if mQ != 0 {
		goto bt
	}
	bG = base.B2i32(O <= 0)
bu:
	mR = m.G1
	if mR == 0 {
		goto bv
	}
	f0 = Y
	bH = E
	bI = C
bw:
	f1 = bG
	aN = f0
	bJ = O
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = m.G1
	if mS == 0 {
		goto by
	}
	bK = f1
bz:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(h == 17) != 0 {
		goto bA
	}
	cN = bK
bB:
	mZ = m.G1
	if mZ == 0 {
		goto bC
	}
	f4 = aN
	f5 = bJ
bD:
	f6 = cN
	aO = f4
	aP = bH
	aQ = f5
	aR = bI
bE:
	m0 = m.G1
	m1 = m.G1
	if m1 != 0 {
		goto bF
	}
	bL = base.B2i32(c <= 0)
bG:
	if bL != 0 {
		goto bH
	}
	f7 = 1
bI:
	if f7 != 0 {
		goto bJ
	}
	gc = c
	bO = f
	bP = bL
bK:
	m8 = m.G1
	if m8 != 0 {
		goto bL
	}
	bQ = base.B2i32(G == 0)
bM:
	m9 = m.G1
	if m9 == 0 {
		goto bN
	}
	cS = bQ
bO:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(h == 19) != 0 {
		goto bP
	}
bQ:
	aT = cS
e:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(h == 20) != 0 {
		goto bR
	}
	gh = aT
bS:
	gi = gh
	bS = bO
	bT = bP
	bU = aO
	aU = G
	bV = aP
	bW = aQ
	bX = D
	bY = aR
bT:
	nG = m.G1
	nH = m.G1
	if nH != 0 {
		goto bU
	}
	aV = base.B2i32(B == 0)
bV:
	if aV != 0 {
		goto bW
	}
	gj = 1
bX:
	if gj != 0 {
		goto bY
	}
	bZ = g
bZ:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(h == 22) != 0 {
		goto b0
	}
	gK = d
b1:
	gL = aV
	gM = bS
	c8 = gK
	gN = bT
	gO = bU
	gP = aU
	gQ = e
	gR = bV
	gS = bW
	gT = bX
	gU = bY
	gV = bZ
	gW = i
	gX = A
	gY = B
b2:
	pB = m.G1
	if pB == 0 {
		goto b3
	}
	c9 = gL
	da = gM
	db = c8
	dc = gN
	dd = gO
	de = gP
	df = gQ
	dg = gR
	dh = gS
	di = gT
	dj = gU
	dk = gV
	dl = gW
	dm = gX
	dn = gY
g:
	pC = m.G1
	if pC == 0 {
		goto b4
	}
	do = c9
b5:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(h == 23) != 0 {
		goto b6
	}
b7:
	pG = m.G1
	if pG == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + -64
	g3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(J)))
	g5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(J)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(J)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(J)+36))
	hd = *(*int32)(unsafe.Add(a, uint32(J)+40))
	he = *(*int32)(unsafe.Add(a, uint32(J)+44))
	hf = *(*int32)(unsafe.Add(a, uint32(J)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(J)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(J)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(J)+60))
	hj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = g4
	f = hj
	d = g5
	dp = g6
	ao = g7
	dq = g8
	dr = ha
	ap = hb
	ds = g9
	aq = hc
	U = hd
	ar = he
	dt = hf
	Z = hg
	aa = hh
	ab = hi
	goto B
a:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = z
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = y
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - -64
	m.StepsLeft = b
	return 0
C:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	h = hq
	goto D
E:
	hs = m.G0
	du = 16
	dv = hs - du
	m.G0 = dv
	b9 = d + 20
	ht = *(*int32)(unsafe.Add(a, uint32(d+du)))
	dw = ht & 1
	if dw == 0 {
		goto b9
	}
	dx = b9
ca:
	as = base.B2i32(c == 0)
	H = dx
	V = dw
	ac = b9
	ag = dv
	goto F
b9:
	hu = *(*int32)(unsafe.Add(a, uint32(b9)))
	dx = hu
	goto ca
G:
	if as != 0 {
		gL = c
		gM = f
		c8 = d
		gN = as
		gO = ao
		gP = H
		gQ = V
		gR = ap
		gS = ac
		gT = aq
		gU = U
		gV = ar
		gW = Z
		gX = aa
		gY = ab
		goto b2
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if hw != 0 {
		c9 = c
		da = f
		db = d
		dc = as
		dd = ao
		de = H
		df = V
		dg = ap
		dh = ac
		di = aq
		dj = U
		dk = ar
		dl = Z
		dm = aa
		dn = ab
		goto g
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if hx&1 != 0 {
		c9 = c
		da = f
		db = d
		dc = as
		dd = ao
		de = H
		df = V
		dg = ap
		dh = ac
		di = aq
		dj = U
		dk = ar
		dl = Z
		dm = aa
		dn = ab
		goto g
	}
	aZ = base.B2i32(c <= 0)
	goto H
I:
	if aZ != 0 {
		dK = aZ
		dL = ao
		W = ap
		L = aq
		goto V
	}
	dy = f
	dz = c
	goto J
L:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	ah = dC
	a1 = base.B2i32(dC == 0)
	goto M
N:
	if a1 != 0 {
		ca = a1
		goto h
	}
	dD = ah & 3
	if dD != 0 {
		ca = dD
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	dF = base.B2i32(dE&31 == 3)
	if dE&31 == 3 {
		cc = dF
		goto S
	}
	ca = dF
h:
	cb = ca
	goto O
P:
	m.StepsLeft = b - 1
	Fn3890(m, ah, 3)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = c
		k = f
		l = d
		n = ah
		o = ax
		p = H
		q = V
		r = a0
		s = ac
		t = cb
		u = U
		v = ar
		w = Z
		x = aa
		y = ab
		z = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dH = ax + 4
	cd = a0 - 1
	if cd != 0 {
		dA = ah
		ax = dH
		a0 = cd
		dB = cc
		goto K
	}
	dI = dH
	dJ = cd
	goto U
W:
	dM = H + 12
	hG = *(*int32)(unsafe.Add(a, uint32(dM)))
	if V == 0 {
		goto cb
	}
	ce = ac
cc:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	a2 = base.B2i32(hI&8 == 0)
	ay = dM
	P = ce
	g = hG
	goto X
cb:
	hH = *(*int32)(unsafe.Add(a, uint32(ac)))
	ce = hH
	goto cc
Y:
	if a2 != 0 {
		dV = a2
		dW = V
		goto ae
	}
	hK = *(*int32)(unsafe.Add(a, _consts[64]))
	a3 = hK
	goto Z
aa:
	hM = m.G1
	if hM == 2 {
		goto cd
	}
	a4 = d
	cf = a3
ce:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cf
	}
	dO = 0
cg:
	if base.B2i32(hT == 0)|base.B2i32(dO == 0) != 0 {
		goto ch
	}
	dP = a4
ci:
	h3 = m.G1
	if h3 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = 1
	id = m.G1
	if id == dS {
		j = c
		k = f
		l = d
		n = a3
		o = ay
		p = H
		q = V
		r = W
		s = P
		t = L
		u = U
		v = g
		w = Z
		x = aa
		y = ab
		z = dS
		goto a
	}
	az = dR
	goto ab
cd:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 8
	hQ = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(dN)))
	hS = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	a4 = hR
	cf = hS
	goto ce
ck:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a4
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = cf
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	dR = 0
	goto i
cf:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dO = h0
	goto cg
ch:
	m.StepsLeft = b - 1
	h1 = Fn8376(m, a4, cf, 2)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto ck
	}
	dP = h1
	goto ci
cj:
	dR = dP
	goto i
ac:
	dT = base.B2i32(az != 2)
	if az != 2 {
		d3 = dT
		at = az
		d4 = U
		d5 = Z
		goto ak
	}
	dU = dT
	goto ad
af:
	ih = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aA = ih
	a5 = 2
	a6 = 1
	goto ag
ah:
	ij = m.G1
	if ij == 2 {
		goto cl
	}
	cg = aA
cm:
	iq = m.G1
	if iq == 2 {
		goto cn
	}
	dX = 0
co:
	ix = m.G1
	if ix == 0 {
		goto cp
	}
	a7 = cg
cq:
	iz = m.G1
	if a7 != 0 {
		goto cr
	}
	dY = 1
cs:
	if dY != 0 {
		goto ct
	}
cu:
	iD = m.G1
	if iD == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iO = m.G1
	if iO == 1 {
		j = c
		k = f
		l = d
		n = aA
		o = ay
		p = H
		q = a5
		r = W
		s = P
		t = L
		u = U
		v = g
		w = a6
		x = aa
		y = ab
		z = 2
		goto a
	}
	a8 = d2
	goto ai
cl:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cg = ip
	goto cm
cw:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = d0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + d1
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = a7
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + d1
	d2 = 0
	goto j
cn:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	dX = iw
	goto co
cp:
	m.StepsLeft = b - 1
	iy = Fn8498(m, cg)
	a = m.M
	b = m.StepsLeft
	a7 = iy
	goto cq
cr:
	dY = iz
	goto cs
ct:
	iA = m.G1
	dZ = 0
	if base.B2i32(iA == dZ)|base.B2i32(dX == dZ) != 0 {
		goto cx
	}
cy:
	iC = m.G1
	if iC == 0 {
		goto cz
	}
	goto cu
cx:
	d0 = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16881001, d0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cw
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	d2 = a7
	goto j
aj:
	ec = aA
	aB = ay
	e = a5
	C = a8
	i = a6
	A = a8
	goto an
al:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if iR&32 != 0 {
		goto cA
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(at+20)))
	ch = d6
	ci = d6 + 4
cB:
	iS = *(*int32)(unsafe.Add(a, uint32(ci)))
	iT = *(*int32)(unsafe.Add(a, uint32(ch)))
	d7 = ci
	d8 = ch
	d9 = iT
	ea = 0
	eb = iS
	goto am
cA:
	ch = at + 12
	ci = at + 16
	goto cB
ao:
	iV = *(*int32)(unsafe.Add(a, uint32(g)))
	ed = iV & 4194304
	aC = base.B2i32(ed == 0)
	B = ed
	goto ap
aq:
	ee = iW
	goto ar
as:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 3) != 0 {
		goto cC
	}
cD:
	iZ = m.G1
	if iZ == 0 {
		ae = aC
		R = aB
		N = H
		af = W
		S = P
		D = L
		goto b
	}
	goto at
cC:
	ef = 3
	m.StepsLeft = b - 1
	Fn3898(m, ef, 16893849, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = c
		k = f
		l = d
		n = aC
		o = aB
		p = H
		q = e
		r = W
		s = P
		t = L
		u = C
		v = g
		w = i
		x = A
		y = B
		z = ef
		goto a
	}
	goto cD
au:
	i1 = *(*int32)(unsafe.Add(a, _consts[65]))
	a9 = i1
	goto av
aw:
	if a9 != 0 {
		cm = a9
		goto aA
	}
	ba = ag + 12
	goto ax
ay:
	aD = 0
	i4 = m.G1
	if i4 == 2 {
		goto cE
	}
	bc = ba
	eg = aD
	eh = aD
	ei = aD
cF:
	jd = m.G1
	if jd == 2 {
		goto cG
	}
	ej = aD
cH:
	jk = m.G1
	if jk == 0 {
		goto cI
	}
	ep = aD
	be = eg
	eq = eh
	bf = ei
cJ:
	jo = m.G1
	if jo == 0 {
		goto cK
	}
	cl = eq
cL:
	jr = m.G1
	ex = 0
	if base.B2i32(jr == ex)|base.B2i32(ej == ex) != 0 {
		goto cM
	}
k:
	jt = m.G1
	if jt == 0 {
		goto cN
	}
l:
	jD = m.G1
	if jD == 1 {
		j = c
		k = f
		l = d
		n = ba
		o = aB
		p = H
		q = e
		r = W
		s = P
		t = L
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 4
		goto a
	}
	goto az
cE:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 16
	i8 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	ja = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = i9
	eg = jc
	eh = ja
	ei = jb
	goto cF
cO:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bc
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = be
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 16
	goto l
cG:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	ej = jj
	goto cH
cI:
	jl = m.G0
	cj = jl - 16
	m.G0 = cj
	ek = *(*int32)(unsafe.Add(a, _consts[66]))
	el = *(*int32)(unsafe.Add(a, _consts[65]))
	if el != 0 {
		bd = el
		goto m
	}
	em = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = em
	en = 0
	eo = *(*int32)(unsafe.Add(a, uint32(em+28)))
	if eo == en {
		bd = en
		goto m
	}
	jm = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	bd = jm
m:
	jn = *(*int32)(unsafe.Add(a, uint32(ek+44)))
	ep = base.B2i32(bd != jn)
	be = cj
	eq = bd
	bf = ek
	goto cJ
cK:
	if ep == 0 {
		goto cP
	}
	et = *(*int32)(unsafe.Add(a, _consts[65]))
	if et != 0 {
		ck = et
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = eu
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(eu+28)))
	if ew == ev {
		ck = ev
		goto n
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	ck = jq
n:
	cl = ck
	goto cL
cP:
	er = bf + 48
	jp = *(*int32)(unsafe.Add(a, uint32(er)))
	es = jp + 1
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	*(*int32)(unsafe.Add(a, uint32(bc))) = es
	goto k
cM:
	m.StepsLeft = b - 1
	Fn8976(m, cl, bf, bc)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto cO
	}
	goto k
cN:
	m.G0 = be + 16
	goto l
aB:
	jF = *(*int32)(unsafe.Add(a, _consts[68]))
	aE = jF
	goto aC
aD:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 5) != 0 {
		goto cQ
	}
	eF = aE
cR:
	ad = eF
	goto aE
cQ:
	cn = 0
	jI = m.G1
	if jI == 2 {
		goto cS
	}
	co = aE
	bi = g
	ey = cn
	ez = cn
cT:
	jR = m.G1
	if jR == 2 {
		goto cU
	}
	eA = cn
cV:
	jY = m.G1
	if jY == 0 {
		goto cW
	}
	cq = ey
	bj = ez
cX:
	j0 = m.G1
	eB = 0
	if base.B2i32(j0 == eB)|base.B2i32(eA == eB) != 0 {
		goto cY
	}
	eC = bi
cZ:
	j3 = m.G1
	if j3 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ke = m.G1
	if ke == 1 {
		j = c
		k = f
		l = d
		n = cm
		o = aE
		p = H
		q = e
		r = W
		s = P
		t = L
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 5
		goto a
	}
	eF = eE
	goto cR
cS:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 16
	jM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(bh)))
	jO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	co = jN
	bi = jO
	ey = jQ
	ez = jP
	goto cT
c1:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = co
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cq
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	eE = 0
	goto o
cU:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	eA = jX
	goto cV
cW:
	jZ = m.G0
	cp = jZ - 16
	m.G0 = cp
	cq = cp + 12
	bj = cp
	goto cX
cY:
	m.StepsLeft = b - 1
	j1 = Fn4651(m, co, bi, cq)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		goto c1
	}
	eC = j1
	goto cZ
c0:
	j4 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.G0 = bj + 16
	if eC != 0 {
		goto c2
	}
	eD = 2
c3:
	eE = eD
	goto o
c2:
	eD = j4
	goto c3
aF:
	kg = *(*int32)(unsafe.Add(a, _consts[65]))
	if kg == 0 {
		goto c4
	}
c5:
	kl = base.B2i32(ad == 2)
	if ad == 2 {
		ae = kl
		R = ad
		N = H
		af = W
		S = P
		D = L
		goto b
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if km&32 != 0 {
		goto c6
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	eH = kn
c7:
	I = *(*int32)(unsafe.Add(a, uint32(eH)))
	if i == 0 {
		goto c8
	}
	au = F
c9:
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	Q = cs & 8192
	if Q != 0 {
		goto da
	}
	kp = *(*int32)(unsafe.Add(a, uint32(I+20)))
	eK = kp
db:
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	kq = base.B2i32(C != eL)
	if C != eL {
		ae = cs
		R = kq
		N = I
		af = Q
		S = P
		D = L
		goto b
	}
	eM = 0
	ct = base.B2i32(I == 2)
	if ct == eM {
		goto dc
	}
	aF = eM
dd:
	ks = base.B2i32(aF != c+au)
	if aF != c+au {
		ae = ks
		R = aF
		N = I
		af = Q
		S = ct
		D = L
		goto b
	}
	if 0 < au {
		goto de
	}
	eS = aF
	eT = ct
	eU = L
df:
	if 0 < c {
		goto dg
	}
	cz = eS
	cA = eT
	cB = eU
dh:
	e2 = base.B2i32(I != 2)
	if I != 2 {
		gi = c
		bS = f
		bT = e2
		bU = cz
		aU = I
		bV = Q
		bW = cA
		bX = cB
		bY = C
		goto bT
	}
	e3 = e2
	e4 = cz
	e5 = I
	e6 = Q
	e7 = cA
	e8 = cB
	goto aG
c4:
	bl = *(*int32)(unsafe.Add(a, _consts[66]))
	kh = *(*int32)(unsafe.Add(a, uint32(bl+184)))
	ki = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	if kh == ki {
	}
	cr = bl + 48
	kj = *(*int32)(unsafe.Add(a, uint32(cr)))
	eG = kj - 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = eG
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = eG
	kk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if kk == 0 {
		goto di
	}
dj:
	goto c5
di:
	*(*int32)(unsafe.Add(a, uint32(bl+44))) = 0
	goto dj
c6:
	eH = ad + 12
	goto c7
c8:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if eI&8192 != 0 {
		goto dk
	}
	ko = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eJ = ko
dl:
	au = eJ - 3
	goto c9
dk:
	eJ = int32(uint32(eI)>>15) & 127
	goto dl
da:
	eK = I + 12
	goto db
dc:
	if Q != 0 {
		goto dm
	}
	kr = *(*int32)(unsafe.Add(a, uint32(I+12)))
	eN = kr
dn:
	aF = eN - 3
	goto dd
dm:
	eN = int32(uint32(cs)>>15) & 127
	goto dn
de:
	cu = 12
	kt = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = cu
	cv = au
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto dp
	}
	ku = *(*int32)(unsafe.Add(a, uint32(I+20)))
	eO = ku
dq:
	bm = *(*int32)(unsafe.Add(a, uint32(eO+aG)))
	if kt&8192 != 0 {
		goto dr
	}
	kv = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eP = kv
ds:
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+aG)))
	kw = base.B2i32(bm != eQ)
	if bm != eQ {
		ae = kw
		R = aG
		N = I
		af = Q
		S = bm
		D = cv
		goto b
	}
	eR = aG + 4
	cw = cv - 1
	if cw != 0 {
		aG = eR
		cv = cw
		goto do
	}
	eS = eR
	eT = bm
	eU = cw
	goto df
dp:
	eO = I + cu
	goto dq
dr:
	eP = e + cu
	goto ds
dg:
	eV = 12
	bn = f
	bo = au<<2 + eV
	cx = c
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto du
	}
	kx = *(*int32)(unsafe.Add(a, uint32(I+20)))
	eW = kx
dv:
	eX = *(*int32)(unsafe.Add(a, uint32(eW+bo)))
	eY = *(*int32)(unsafe.Add(a, uint32(bn)))
	eZ = base.B2i32(eX != eY)
	if eX != eY {
		ae = bn
		R = bo
		N = I
		af = Q
		S = eZ
		D = cx
		goto b
	}
	e0 = 4
	e1 = bo + e0
	cy = cx - 1
	if cy != 0 {
		bn = bn + e0
		bo = e1
		cx = cy
		goto dt
	}
	cz = e1
	cA = eZ
	cB = cy
	goto dh
du:
	eW = I + eV
	goto dv
aH:
	m.StepsLeft = b - 1
	kz = Fn8480(m, A)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		j = c
		k = f
		l = d
		n = ae
		o = R
		p = N
		q = e
		r = af
		s = S
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 6
		goto a
	}
	E = kz
	goto aI
aJ:
	kC = *(*int32)(unsafe.Add(a, _consts[65]))
	bp = kC
	goto aK
aL:
	if bp != 0 {
		fr = bp
		goto aP
	}
	bq = ag + 8
	goto aM
aN:
	aH = 0
	kF = m.G1
	if kF == 2 {
		goto dw
	}
	bs = bq
	e9 = aH
	fa = aH
	fb = aH
dx:
	kO = m.G1
	if kO == 2 {
		goto dy
	}
	fc = aH
dz:
	kV = m.G1
	if kV == 0 {
		goto dA
	}
	fi = aH
	bu = e9
	fj = fa
	bv = fb
dB:
	kZ = m.G1
	if kZ == 0 {
		goto dC
	}
	cE = fj
dD:
	k2 = m.G1
	fq = 0
	if base.B2i32(k2 == fq)|base.B2i32(fc == fq) != 0 {
		goto dE
	}
p:
	k4 = m.G1
	if k4 == 0 {
		goto dF
	}
q:
	le = m.G1
	if le == 1 {
		j = c
		k = f
		l = d
		n = bq
		o = R
		p = N
		q = e
		r = E
		s = S
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 7
		goto a
	}
	goto aO
dw:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 16
	kJ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(br)))
	kL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = kK
	e9 = kN
	fa = kL
	fb = kM
	goto dx
dG:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = 0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 16
	goto q
dy:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	fc = kU
	goto dz
dA:
	kW = m.G0
	cC = kW - 16
	m.G0 = cC
	fd = *(*int32)(unsafe.Add(a, _consts[66]))
	fe = *(*int32)(unsafe.Add(a, _consts[65]))
	if fe != 0 {
		bt = fe
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = ff
	fg = 0
	fh = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	if fh == fg {
		bt = fg
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(fh+12)))
	bt = kX
r:
	kY = *(*int32)(unsafe.Add(a, uint32(fd+44)))
	fi = base.B2i32(bt != kY)
	bu = cC
	fj = bt
	bv = fd
	goto dB
dC:
	if fi == 0 {
		goto dH
	}
	fm = *(*int32)(unsafe.Add(a, _consts[65]))
	if fm != 0 {
		cD = fm
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = fn
	fo = 0
	fp = *(*int32)(unsafe.Add(a, uint32(fn+28)))
	if fp == fo {
		cD = fo
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fp+12)))
	cD = k1
s:
	cE = cD
	goto dD
dH:
	fk = bv + 48
	k0 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = k0 + 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	*(*int32)(unsafe.Add(a, uint32(bs))) = fl
	goto p
dE:
	m.StepsLeft = b - 1
	Fn8976(m, cE, bv, bs)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		goto dG
	}
	goto p
dF:
	m.G0 = bu + 16
	goto q
aQ:
	bx = fr
	goto aR
aS:
	if bx != 0 {
		fy = bx
		fz = R
		bz = S
		goto a1
	}
	fs = c
	ft = f
	goto aT
aV:
	li = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = li
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4048(m, E, aJ)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		j = c
		k = f
		l = d
		n = by
		o = aI
		p = N
		q = e
		r = E
		s = aJ
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 8
		goto a
	}
	goto aY
aZ:
	fv = aI + 4
	cF = by - 1
	if cF != 0 {
		by = cF
		aI = fv
		fu = aJ
		goto aU
	}
	fw = cF
	fx = fv
	goto a0
a2:
	ln = *(*int32)(unsafe.Add(a, _consts[65]))
	if ln == 0 {
		goto dI
	}
dJ:
	fB = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bB = base.B2i32(fB == 2)
	X = fB
	goto a3
dI:
	bA = *(*int32)(unsafe.Add(a, _consts[66]))
	lo = *(*int32)(unsafe.Add(a, uint32(bA+184)))
	lp = *(*int32)(unsafe.Add(a, uint32(bA+44)))
	if lo == lp {
	}
	cG = bA + 48
	lq = *(*int32)(unsafe.Add(a, uint32(cG)))
	fA = lq - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fA
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = fA
	lr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lr == 0 {
		goto dK
	}
dL:
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(bA+44))) = 0
	goto dL
a4:
	if bB != 0 {
		fH = bB
		goto bc
	}
	bC = base.B2i32(X == 0)
	goto a5
a6:
	if bC != 0 {
		aK = bC
		goto d
	}
	fC = X & 3
	if fC != 0 {
		aK = fC
		goto d
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	cH = lu & 8
	if cH != 0 {
		aK = cH
		goto d
	}
	cI = cH
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn8322(m, X)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		j = c
		k = f
		l = d
		n = cI
		o = X
		p = N
		q = e
		r = E
		s = bz
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 9
		goto a
	}
	goto a9
ba:
	ly = m.G1
	if ly == 2 {
		goto dM
	}
	bD = X
dN:
	lF = m.G1
	lG = m.G1
	if lG == 2 {
		goto dO
	}
	fD = 0
dP:
	if base.B2i32(lF == 0)|base.B2i32(fD == 0) != 0 {
		goto dQ
	}
dR:
	lO = m.G1
	if lO == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lZ = m.G1
	if lZ == 1 {
		j = c
		k = f
		l = d
		n = aK
		o = X
		p = N
		q = e
		r = E
		s = bz
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 10
		goto a
	}
	fG = fF
	goto bb
dM:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	bD = lE
	goto dN
dT:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	fE = 4
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + fE
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = bD
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + fE
	fF = 0
	goto t
dO:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fD = lM
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn6521(m, bD)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		goto dT
	}
	goto dR
dS:
	fF = bD
	goto t
bd:
	l4 = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = l4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = ai | 1048576
	if ai != cJ {
		goto dV
	}
	fJ = ai
	fK = cJ
dW:
	l6 = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = l6 | 8388608
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if i != 0 {
		goto dX
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if fM&8192 != 0 {
		goto dY
	}
	fO = e + 12
	l7 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = fO
	cK = l7
dZ:
	fQ = fP
	fR = cK
	fS = cK - 3
d0:
	bE = fQ
	Y = fR
	aL = fK
	O = fS
	goto be
dV:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if ai == av {
		goto d1
	}
	fI = av
d2:
	*(*int32)(unsafe.Add(a, uint32(E))) = fI
	l5 = base.B2i32(av != ai)
	if av != ai {
		ai = av
		goto dU
	}
	fJ = av
	fK = l5
	goto dW
d1:
	fI = cJ
	goto d2
dX:
	fQ = fL
	fR = fJ
	fS = 0
	goto d0
dY:
	fN = int32(uint32(fM) >> 15)
	fP = fN
	cK = fN & 127
	goto dZ
bf:
	m.StepsLeft = b - 1
	Fn8484(m, C)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		j = c
		k = f
		l = d
		n = bE
		o = Y
		p = aL
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 11
		goto a
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn8484(m, E)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		j = c
		k = f
		l = d
		n = bE
		o = Y
		p = aL
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 12
		goto a
	}
	goto bi
bj:
	aM = bE
	goto bk
bl:
	me = m.G1
	if me == 2 {
		goto d3
	}
	bF = aM
d4:
	ml = m.G1
	mm = m.G1
	if mm == 2 {
		goto d5
	}
	fT = 0
d6:
	if base.B2i32(ml == 0)|base.B2i32(fT == 0) != 0 {
		goto d7
	}
	fV = bF
d8:
	mv = m.G1
	if mv == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mG = m.G1
	if mG == 1 {
		j = c
		k = f
		l = d
		n = aM
		o = Y
		p = aL
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 13
		goto a
	}
	G = fX
	goto bm
d3:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	bF = mk
	goto d4
ea:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = fU
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	fW = 4
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + fW
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = bF
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + fW
	fX = 0
	goto u
d5:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	fT = ms
	goto d6
d7:
	fU = 0
	m.StepsLeft = b - 1
	mt = Fn2958(m, fU, bF)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		goto ea
	}
	fV = mt
	goto d8
d9:
	fX = fV
	goto u
bn:
	m.StepsLeft = b - 1
	mI = Fn2972(m, G, C)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		j = c
		k = f
		l = d
		n = aM
		o = Y
		p = G
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 14
		goto a
	}
	cL = mI
	goto bo
bp:
	m.StepsLeft = b - 1
	mL = Fn2972(m, G, E)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		j = c
		k = f
		l = d
		n = cL
		o = Y
		p = G
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 15
		goto a
	}
	cM = mL
	goto bq
br:
	m.StepsLeft = b - 1
	mO = Fn2972(m, G, g)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		j = c
		k = f
		l = d
		n = cM
		o = Y
		p = G
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 16
		goto a
	}
	fY = mO
	goto bs
bt:
	bG = fY
	goto bu
bv:
	if bG != 0 {
		f6 = bG
		aO = Y
		aP = E
		aQ = O
		aR = C
		goto bE
	}
	fZ = 12
	f0 = fZ
	bH = e + fZ
	bI = e + 20
	goto bw
by:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mT&32 != 0 {
		goto eb
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bI)))
	f2 = mU
ec:
	mV = *(*int32)(unsafe.Add(a, uint32(f2+aN)))
	bK = mV
	goto bz
eb:
	f2 = bH
	goto ec
bA:
	m.StepsLeft = b - 1
	mX = Fn2972(m, G, bK)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		j = c
		k = f
		l = d
		n = bK
		o = aN
		p = G
		q = e
		r = bH
		s = bJ
		t = D
		u = bI
		v = g
		w = i
		x = A
		y = B
		z = 17
		goto a
	}
	cN = mX
	goto bB
bC:
	f3 = aN + 4
	cO = bJ - 1
	if cO != 0 {
		f1 = cN
		aN = f3
		bJ = cO
		goto bx
	}
	f4 = f3
	f5 = cO
	goto bD
bF:
	bL = f6
	goto bG
bH:
	f7 = m0
	goto bI
bJ:
	bM = c
	aS = f
	f8 = bL
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = m.G1
	if m2 == 0 {
		goto ee
	}
	bN = f8
ef:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(h == 18) != 0 {
		goto eg
	}
	cP = bN
eh:
	m7 = m.G1
	if m7 == 0 {
		goto ei
	}
	ga = bM
	gb = aS
ej:
	gc = ga
	bO = gb
	bP = cP
	goto bK
ee:
	m3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	bN = m3
	goto ef
eg:
	m.StepsLeft = b - 1
	m5 = Fn2972(m, G, bN)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		j = bM
		k = aS
		l = d
		n = bN
		o = aO
		p = G
		q = e
		r = aP
		s = aQ
		t = D
		u = aR
		v = g
		w = i
		x = A
		y = B
		z = 18
		goto a
	}
	cP = m5
	goto eh
ei:
	f9 = aS + 4
	cQ = bM - 1
	if cQ != 0 {
		bM = cQ
		aS = f9
		f8 = cP
		goto ed
	}
	ga = cQ
	gb = f9
	goto ej
bL:
	bQ = gc
	goto bM
bN:
	if bQ != 0 {
		aT = bQ
		goto e
	}
	gd = G & 3
	if gd != 0 {
		aT = gd
		goto e
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cR = na & 8
	if cR != 0 {
		aT = cR
		goto e
	}
	cS = cR
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn8322(m, G)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		j = cS
		k = bO
		l = d
		n = bP
		o = aO
		p = G
		q = e
		r = aP
		s = aQ
		t = D
		u = aR
		v = g
		w = i
		x = A
		y = B
		z = 19
		goto a
	}
	goto bQ
bR:
	ne = m.G1
	if ne == 2 {
		goto ek
	}
	bR = G
el:
	nl = m.G1
	nm = m.G1
	if nm == 2 {
		goto em
	}
	ge = 0
en:
	if base.B2i32(nl == 0)|base.B2i32(ge == 0) != 0 {
		goto eo
	}
ep:
	nu = m.G1
	if nu == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nF = m.G1
	if nF == 1 {
		j = aT
		k = bO
		l = d
		n = bP
		o = aO
		p = G
		q = e
		r = aP
		s = aQ
		t = D
		u = aR
		v = g
		w = i
		x = A
		y = B
		z = 20
		goto a
	}
	gh = gg
	goto bS
ek:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	bR = nk
	goto el
er:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = 0
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	gf = 4
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + gf
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = bR
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + gf
	gg = 0
	goto v
em:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	ge = ns
	goto en
eo:
	m.StepsLeft = b - 1
	Fn6521(m, bR)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto er
	}
	goto ep
eq:
	gg = bR
	goto v
bU:
	aV = gi
	goto bV
bW:
	gj = nG
	goto bX
bY:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(h == 21) != 0 {
		goto es
	}
	gk = g
et:
	bZ = gk
	goto bZ
es:
	m.StepsLeft = b - 1
	nJ = Fn5330(m, g)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		j = aV
		k = bS
		l = d
		n = bT
		o = bU
		p = aU
		q = e
		r = bV
		s = bW
		t = bX
		u = bY
		v = g
		w = i
		x = A
		y = B
		z = 21
		goto a
	}
	gk = nJ
	goto et
b0:
	nM = m.G1
	if nM == 2 {
		goto eu
	}
	T = d
	gl = 0
	gm = F
	cT = bZ
	cU = aU
	gn = F
	cV = F
ev:
	nY = m.G1
	if nY == 2 {
		goto ew
	}
	b0 = F
ex:
	n5 = m.G1
	if n5 == 0 {
		goto ey
	}
	b2 = T
	cX = gl
	aw = gm
	cY = cT
	b3 = gn
ez:
	oe = m.G1
	gu = 0
	if base.B2i32(oe == gu)|base.B2i32(b0 == gu) != 0 {
		goto eA
	}
	al = b2
eB:
	oI = m.G1
	if oI == 0 {
		goto eC
	}
	am = cX
	b5 = cV
eD:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(b0 == 1) != 0 {
		goto eE
	}
eF:
	oM = m.G1
	if oM == 0 {
		goto eG
	}
eH:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(b0 == 2) != 0 {
		goto eI
	}
eJ:
	pq = m.G1
	if pq == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	pA = m.G1
	if pA == 1 {
		j = aV
		k = bS
		l = d
		n = bT
		o = bU
		p = aU
		q = e
		r = bV
		s = bW
		t = bX
		u = bY
		v = bZ
		w = i
		x = A
		y = B
		z = 22
		goto a
	}
	gK = gJ
	goto b1
eu:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 28
	nQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(aj)))
	nS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	nX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	T = nR
	gl = nT
	gm = nU
	cT = nX
	cU = nS
	gn = nV
	cV = nW
	goto ev
f:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = c7
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 4
	pw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = c6
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 28
	gJ = 0
	goto w
ew:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	b0 = n4
	goto ex
ey:
	n6 = m.G0
	ak = n6 - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = T
	gp = T + 20
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if n7&1 == 0 {
		goto eL
	}
	aW = gp
eM:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = cT
	n9 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n9
	pQ = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = pQ
	if T == 0 {
		goto x
	}
	if T&3 != 0 {
		goto x
	}
	aX = T + 4
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b1 == 0 {
		goto eN
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if oa&8220 != 0 {
		goto eO
	}
	gs = b1
eP:
	gt = gs
eQ:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	od = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	b2 = gt
	cX = aW
	aw = ak
	cY = od
	b3 = oc
	goto ez
eL:
	n8 = *(*int32)(unsafe.Add(a, uint32(gp)))
	aW = n8
	goto eM
x:
	switch T {
	case 0:
		aX = 18728596
		goto c
	default:
	case 2:
		goto eR
	case 6:
		goto eS
	}
	if T&1 != 0 {
		goto eT
	}
	gq = 18730076
eU:
	aX = gq
	goto c
eS:
	aX = 18728592
	goto c
eR:
	aX = 18728588
	goto c
eT:
	gq = 18728524
	goto eU
eN:
	gt = 0
	goto eQ
eO:
	gr = b1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(gr+20)))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	if ob&8220 != 0 {
		gr = cW
		goto eV
	}
	gs = cW
	goto eP
eA:
	of = m.G1
	if of == 2 {
		goto eW
	}
	b4 = b2
	cZ = b3
eX:
	om = m.G1
	if om == 2 {
		goto eY
	}
	gw = 0
eZ:
	ot = m.G1
	if ot == 0 {
		goto e0
	}
	c0 = cZ
e1:
	ou = m.G1
	gy = 0
	if base.B2i32(ou == gy)|base.B2i32(gw == gy) != 0 {
		goto e2
	}
	gz = b4
e3:
	ox = m.G1
	if ox == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oH = m.G1
	if oH == 1 {
		c4 = b2
		c5 = cX
		c6 = cV
		c7 = 0
		goto f
	}
	al = gB
	goto eB
eW:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 8
	oj = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(gv)))
	ol = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	b4 = ok
	cZ = ol
	goto eX
e5:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = 0
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = b4
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = c0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	gB = 0
	goto y
eY:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	gw = os
	goto eZ
e0:
	if cZ&-2 == 2 {
		goto e6
	}
	gx = 16
e7:
	c0 = gx
	goto e1
e6:
	gx = 8
	goto e7
e2:
	m.StepsLeft = b - 1
	ov = Fn4367(m, b4, c0, 18065712)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto e5
	}
	gz = ov
	goto e3
e4:
	gB = gz
	goto y
eC:
	oJ = *(*int32)(unsafe.Add(a, uint32(al+20)))
	am = oJ
	b5 = aw + 8
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn8723(m, al, am, b5)
	a = m.M
	b = m.StepsLeft
	gC = 1
	oL = m.G1
	if oL == gC {
		c4 = al
		c5 = am
		c6 = b5
		c7 = gC
		goto f
	}
	goto eF
eG:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(b3)
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	oO = cY&768 | oN&64767
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(oO)
	goto eH
eI:
	c1 = 0
	oQ = m.G1
	if oQ == 2 {
		goto e8
	}
	aY = al
	c2 = cU
	gD = c1
	gE = c1
e9:
	oZ = m.G1
	if oZ == 2 {
		goto fa
	}
	gF = c1
fb:
	o6 = m.G1
	if o6 == 0 {
		goto fc
	}
	c3 = gD
	b7 = gE
fd:
	pa = m.G1
	gI = 0
	if base.B2i32(pa == gI)|base.B2i32(gF == gI) != 0 {
		goto fe
	}
ff:
	pd = m.G1
	if pd == 0 {
		goto fg
	}
z:
	pp = m.G1
	if pp == 1 {
		c4 = al
		c5 = am
		c6 = b5
		c7 = 2
		goto f
	}
	goto eJ
e8:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 16
	oU = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(b6)))
	oW = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aY = oV
	c2 = oW
	gD = oY
	gE = oX
	goto e9
fh:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = 0
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aY
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = c3
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 16
	goto z
fa:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	gF = o5
	goto fb
fc:
	gG = aY + 20
	o7 = *(*int32)(unsafe.Add(a, _consts[64]))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+16))))
	if o8&1 != 0 {
		goto fi
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = o9
fj:
	c3 = o7
	b7 = gH
	goto fd
fi:
	gH = gG
	goto fj
fe:
	m.StepsLeft = b - 1
	pb = Fn8391(m, aY, c3, c2)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		goto fh
	}
	goto ff
fg:
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	pf = pe | 2048
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(pf)
	goto z
eK:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aw + 28
	m.G0 = aw + 32
	gJ = al
	goto w
b3:
	m.G0 = ag + 16
	m.StepsLeft = b
	return c8
b4:
	pD = *(*int32)(unsafe.Add(a, _consts[59]))
	do = pD
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3887(m, do, 16852457, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		j = do
		k = da
		l = db
		n = dc
		o = dd
		p = de
		q = df
		r = dg
		s = dh
		t = di
		u = dj
		v = dk
		w = dl
		x = dm
		y = dn
		z = 23
		goto a
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, hl, hm, hn, ho, hp, G, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, eo, ep, cX, cY, eq, er, es, et, eu, ev, ew, ex int32
	var ey, hD, hE, hF, hG, hH, hI, hJ, g, hK, hL, ez, eA, eB, eC, r int32
	var eD, eE, eF, f, cZ, e, c0, eG, c1, eH, c2, aL, c3, w, c4, t int32
	var c5, u, c6, s, c7, I, c8, hM, bi, J, hN, bj, hO, eI, hP, bk int32
	var bl, hQ, eJ, eK, hR, hS, c9, hT, ao, bm, hU, hV, aM, hW, eL, hX int32
	var hY, eM, hZ, da, h0, bn, h1, eN, h2, h3, eO, bo, v, h4, eP, ab int32
	var db, h5, dc, h6, h7, eQ, eR, eS, eT, dd, h8, h9, ia, ah, ib, eU int32
	var aN, ic, id, ie, ig, ih, ii, ij, ik, ai, il, im, in, io, ip, iq int32
	var ir, eV, is, eW, it, de, iu, eX, eY, iv, iw, ix, iy, iz, iA, iB int32
	var eZ, iC, iD, iE, iF, iG, df, iH, bp, iI, e0, aO, aj, iJ, bq, iK int32
	var e1, iL, iM, dg, iN, dh, e2, di, br, F, iO, bs, iP, e3, iQ, iR int32
	var c, iS, bt, dj, iT, dk, e4, e5, iU, bu, ac, iV, ap, e6, iW, e7 int32
	var e8, e9, fa, iX, fb, fc, fd, aP, aQ, bv, dl, iY, iZ, i0, dm, i1 int32
	var bw, aR, i2, bx, i3, fe, i4, i5, ff, ad, x, i6, by, i7, fg, dn int32
	var i8, i9, fh, fi, fj, bz, ja, do, jb, jc, jd, je, jf, bA, jg, jh int32
	var ji, jj, aq, ak, fk, fl, jk, jl, jm, jn, jo, jp, jq, aS, jr, js int32
	var fm, K, bB, jt, fn, ju, fo, jv, jw, dp, jx, T, jy, aT, jz, jA int32
	var jB, jC, fp, jD, dq, jE, aU, jF, bC, bD, jG, jH, jI, jJ, jK, bE int32
	var jL, fq, jM, jN, fr, dr, jO, bF, bG, bH, bI, jP, jQ, jR, jS, jT int32
	var jU, bJ, jV, jW, jX, fs, jY, ds, jZ, bK, ar, j0, bL, j1, ft, j2 int32
	var j3, fu, bM, C, j4, dt, bN, j5, du, fv, fw, j6, dv, X, j7, as int32
	var fx, j8, fy, fz, fA, fB, j9, fC, fD, fE, aV, aW, dw, bO, ka, kb int32
	var kc, dx, kd, bP, aX, ke, bQ, kf, fF, kg, kh, fG, y, ae, ki, bR int32
	var kj, fH, dy, kk, kl, fI, fJ, fK, bS, km, dz, kn, ko, kp, kq, kr int32
	var bT, ks, kt, ku, kv, at, al, fL, fM, kw, kx, ky, kz, kA, kB, kC int32
	var aY, kD, kE, fN, L, bU, kF, fO, kG, fP, kH, kI, dA, kJ, U, kK int32
	var aZ, kL, kM, kN, kO, fQ, kP, dB, kQ, a0, kR, bV, bW, kS, kT, kU int32
	var kV, kW, bX, kX, fR, kY, kZ, fS, dC, k0, bY, bZ, b0, b1, k1, k2 int32
	var k3, k4, k5, k6, b2, k7, k8, k9, fT, la, dD, lb, au, a1, lc, b3 int32
	var ld, fU, le, lf, fV, N, Y, b4, lg, fW, lh, a2, fX, li, dE, lj int32
	var lk, ll, lm, ln, b5, lo, lp, lq, lr, av, b6, fY, dF, ls, lt, lu int32
	var lv, lw, lx, ly, dG, lz, fZ, lA, b7, f0, lB, f1, lC, lD, dH, lE int32
	var aw, lF, ax, dI, lG, lH, lI, lJ, f2, lK, f3, b8, lL, f4, f5, f6 int32
	var f7, lM, lN, lO, lP, lQ, lR, b9, lS, lT, lU, dJ, lV, dK, lW, ca int32
	var lX, ay, lY, f8, lZ, l4, a3, l5, dL, l6, l7, l8, l9, ma, cb, mb int32
	var mc, md, me, az, cc, f9, dM, mf, mg, mh, mi, mj, mk, ml, dN, mm int32
	var ga, mn, cd, gb, mo, gc, mp, mq, dO, mr, aA, ms, aB, dP, mt, mu int32
	var mv, mw, gd, mx, ge, ce, my, gf, gg, gh, gi, mz, mA, mB, mC, mD int32
	var mE, cf, mF, mG, mH, dQ, mI, dR, mJ, mK, gj, mL, mM, gk, cg, dS int32
	var dT, a4, mN, dU, mO, mP, mQ, mR, mS, ch, mT, mU, mV, mW, aC, ci int32
	var gl, dV, mX, mY, mZ, m0, m1, m2, m3, dW, m4, gm, m5, cj, gn, m6 int32
	var gp, m7, m8, dX, m9, aD, na, aE, dY, nb, nc, nd, ne, gq, nf, gr int32
	var ck, ng, gs, gt, gu, gv, nh, ni, nj, nk, nl, nm, cl, nn, no, np int32
	var dZ, nq, d0, nr, cm, cn, B, d, O, D, E, P, ns, d1, co, nt int32
	var gw, nu, gx, nv, d2, Z, nw, aF, gy, nx, gz, gA, gB, ny, nz, gC int32
	var gD, gE, a5, a6, d3, cp, nA, nB, nC, d4, nD, cq, a7, nE, cr, nF int32
	var gF, nG, nH, gG, z, af, nI, cs, nJ, gH, d5, nK, nL, gI, gJ, gK int32
	var ct, nM, d6, nN, nO, nP, nQ, nR, cu, nS, nT, nU, nV, aG, am, gL int32
	var gM, nW, nX, nY, nZ, n0, n1, n2, a8, n3, n4, gN, Q, cv, n5, gO int32
	var n6, gP, n7, n8, d7, n9, V, oa, a9, ob, oc, od, oe, gQ, of, d8 int32
	var og, ba, oh, cw, cx, oi, oj, ok, ol, om, cy, on, gR, oo, op, gS int32
	var d9, oq, cz, cA, cB, cC, or, os, ot, ou, ov, ow, cD, ox, oy, oz int32
	var gT, oA, ea, oB, aH, cE, oC, cF, oD, gU, oE, oF, gV, bb, cG, oG int32
	var eb, cH, oH, gW, oI, gX, oJ, ec, aa, oK, aI, gY, oL, gZ, g0, g1 int32
	var oM, oN, g2, g3, g4, bc, bd, ed, cI, oO, oP, oQ, ee, oR, cJ, be int32
	var oS, cK, oT, g5, oU, oV, g6, A, ag, oW, ef, oX, eg, oY, oZ, g7 int32
	var g8, g9, eh, o0, ei, o1, o2, o3, o4, o5, cL, o6, o7, o8, o9, aJ int32
	var an, ha, hb, pa, pb, pc, pd, pe, pf, pg, bf, ph, pi, hc, R, cM int32
	var pj, hd, pk, he, pl, pm, ej, pn, W, po, bg, pp, pq, pr, ps, hf int32
	var pt, ek, pu, bh, pv, cN, cO, pw, px, py, pz, pA, cP, pB, hg, pC int32
	var pD, hh, el, pE, cQ, cR, cS, cT, pF, pG, pH, pI, pJ, pK, cU, pL int32
	var pM, pN, hi, pO, em, pP, aK, cV, pQ, en, pR, hj, pS, pT, hk, cW int32
	var pU, h, i, j, k, l, n, o, p, q, pV, pW, pX, pY, pZ, p0 int32
	var H, p1, p2, p3 int32
	S = 0
	hl = m.G1
	if hl == 2 {
		goto af
	}
	eo = l0
	ep = l1
	cX = l2
	cY = l3
	eq = S
	er = S
	es = S
	et = S
	eu = S
	ev = S
	ew = S
	ex = S
	ey = S
ag:
	hD = m.G1
	if hD == 2 {
		goto ah
	}
	g = S
ai:
	hK = m.G1
	if hK == 0 {
		goto aj
	}
	eC = et
	r = eu
	eD = ev
	eE = ew
	eF = ex
ak:
	cZ = eo
	c0 = ep
	c1 = eq
	c2 = er
	c3 = es
	c4 = eC
	c5 = eD
	c6 = eE
	c7 = eF
	c8 = ey
	f = cZ
	e = c0
	eG = c1
	eH = c2
	aL = c3
	w = c4
	t = c5
	u = c6
	s = c7
	I = c8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto am
	}
	bi = eG
	J = eH
an:
	hN = m.G1
	if hN == 0 {
		goto ao
	}
	bj = bi
ap:
	hO = m.G1
	if hO == 0 {
		goto aq
	}
	bl = bj
ar:
	hQ = m.G1
	eJ = 0
	if base.B2i32(hQ == eJ)|base.B2i32(g == eJ) != 0 {
		goto as
	}
	c9 = J
at:
	hT = m.G1
	if hT == 0 {
		bo = bl
		v = c9
		goto o
	}
	ao = bl
	bm = c9
p:
	hU = m.G1
	if hU == 0 {
		goto au
	}
	aM = bm
av:
	hW = m.G1
	if aM != 0 {
		goto aw
	}
	eL = 1
ax:
	if eL != 0 {
		goto ay
	}
	bn = aM
az:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	eO = bn
aB:
	bo = ao
	v = eO
o:
	h4 = m.G1
	if h4 == 0 {
		goto aC
	}
	ab = bo
	db = aL
aD:
	h5 = m.G1
	if h5 == 0 {
		goto aE
	}
	dd = db
aF:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(g == 3) != 0 {
		goto aG
	}
	ah = dd
aH:
	ib = m.G1
	if ib == 0 {
		goto aI
	}
	aN = I
aJ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 4) != 0 {
		goto aK
	}
	bp = ah
aL:
	iI = m.G1
	if iI == 0 {
		goto aM
	}
	aO = bp
	aj = aN
f:
	iJ = m.G1
	if iJ == 0 {
		goto aN
	}
	bq = aO
aO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(g == 5) != 0 {
		goto aP
	}
	dg = bq
aQ:
	iN = m.G1
	if iN == 0 {
		goto aR
	}
	e2 = dg
aS:
	di = ab
	br = e2
	F = aj
T:
	iO = m.G1
	if iO == 0 {
		goto aT
	}
	bs = di
aU:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	c = v
aW:
	iS = m.G1
	if iS == 0 {
		goto aX
	}
	bt = bs
	dj = br
aY:
	iT = m.G1
	if iT == 0 {
		goto aZ
	}
	bu = bt
	ac = dj
a0:
	iV = m.G1
	if iV == 0 {
		goto a1
	}
	bv = bu
	dl = ac
a2:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 7) != 0 {
		goto a3
	}
	dm = dl
a4:
	i1 = m.G1
	if i1 == 0 {
		ad = bv
		x = dm
		goto b
	}
	bw = bv
	aR = dm
q:
	i2 = m.G1
	if i2 == 0 {
		goto a5
	}
	bx = bw
a6:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 8) != 0 {
		goto a7
	}
	ff = aR
a8:
	ad = bx
	x = ff
b:
	i6 = m.G1
	if i6 != 0 {
		goto a9
	}
	by = base.B2i32(w == 1)
ba:
	i7 = m.G1
	if i7 == 0 {
		goto bb
	}
	dn = by
bc:
	i8 = m.G1
	if i8|dn == 0 {
		goto bd
	}
	bz = dn
be:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(g == 9) != 0 {
		goto bf
	}
	ds = x
bg:
	jZ = m.G1
	if jZ == 0 {
		bM = bz
		C = ds
		goto r
	}
	bK = bz
	ar = ds
s:
	j0 = m.G1
	if j0 == 0 {
		goto bh
	}
	bL = bK
bi:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 10) != 0 {
		goto bj
	}
	fu = ar
bk:
	bM = bL
	C = fu
r:
	j4 = m.G1
	if j4 == 0 {
		goto bl
	}
	dt = bM
	bN = w
bm:
	j5 = m.G1
	if j5 == 0 {
		goto bn
	}
	dv = dt
	X = bN
bo:
	j7 = m.G1
	if j7 == 0 {
		goto bp
	}
	dw = dv
	bO = X
bq:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(g == 11) != 0 {
		goto br
	}
	dx = dw
bs:
	kd = m.G1
	if kd == 0 {
		y = dx
		ae = bO
		goto c
	}
	bP = dx
	aX = bO
t:
	ke = m.G1
	if ke == 0 {
		goto bt
	}
	bQ = bP
bu:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(g == 12) != 0 {
		goto bv
	}
	fG = bQ
bw:
	y = fG
	ae = aX
c:
	ki = m.G1
	if ki != 0 {
		goto bx
	}
	bR = base.B2i32(s == 1)
by:
	kj = m.G1
	if kj == 0 {
		goto bz
	}
	dy = bR
bA:
	kk = m.G1
	if kk|dy == 0 {
		goto bB
	}
	bS = dy
bC:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 13) != 0 {
		goto bD
	}
	dD = y
bE:
	lb = m.G1
	if lb == 0 {
		N = dD
		Y = bS
		b4 = s
		goto u
	}
	au = dD
	a1 = bS
v:
	lc = m.G1
	if lc == 0 {
		goto bF
	}
	b3 = s
bG:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(g == 14) != 0 {
		goto bH
	}
	fV = au
bI:
	N = fV
	Y = a1
	b4 = b3
u:
	lg = m.G1
	fW = 1
	lh = m.G1
	if lh != 0 {
		goto bJ
	}
	a2 = base.B2i32(c != fW)
bK:
	if a2 != 0 {
		goto bL
	}
	fX = fW
bM:
	if fX != 0 {
		goto bN
	}
	ca = F
bO:
	lX = m.G1
	if lX == 0 {
		goto bP
	}
	ay = a2
bQ:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(g == 16) != 0 {
		goto bR
	}
	a3 = e
bS:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(g == 17) != 0 {
		goto bT
	}
	dR = ca
bU:
	mJ = m.G1
	if mJ == 0 {
		goto bV
	}
bW:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(g == 18) != 0 {
		goto bX
	}
	gk = f
bY:
	cg = gk
	dS = a3
	dT = ay
	a4 = dR
bZ:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(g == 19) != 0 {
		goto b0
	}
	d0 = dS
b1:
	nr = m.G1
	if nr == 0 {
		goto b2
	}
	cm = cg
	cn = d0
	B = N
	d = c
	O = C
	D = Y
	E = dT
	P = a4
w:
	ns = m.G1
	if ns == 0 {
		goto b3
	}
	d1 = cm
	co = cn
b4:
	nt = m.G1
	if nt == 0 {
		goto b5
	}
	d2 = d1
	Z = co
b6:
	nw = m.G1
	if nw == 0 {
		goto b7
	}
	d3 = d2
	cp = Z
b8:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(g == 20) != 0 {
		goto b9
	}
	d4 = d3
ca:
	nD = m.G1
	if nD == 0 {
		z = d4
		af = cp
		goto d
	}
	cq = d4
	a7 = cp
x:
	nE = m.G1
	if nE == 0 {
		goto cb
	}
	cr = cq
cc:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 21) != 0 {
		goto cd
	}
	gG = cr
ce:
	z = gG
	af = a7
d:
	nI = m.G1
	if nI != 0 {
		goto cf
	}
	cs = base.B2i32(D == 1)
cg:
	nJ = m.G1
	if nJ == 0 {
		goto ch
	}
	d5 = cs
ci:
	nK = m.G1
	if nK|d5 == 0 {
		goto cj
	}
	ct = d5
ck:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 22) != 0 {
		goto cl
	}
	ea = z
cm:
	oB = m.G1
	if oB == 0 {
		bb = ea
		cG = ct
		goto y
	}
	aH = ea
	cE = ct
z:
	oC = m.G1
	if oC == 0 {
		goto cn
	}
	cF = cE
co:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(g == 23) != 0 {
		goto cp
	}
	gV = aH
cq:
	bb = gV
	cG = cF
y:
	oG = m.G1
	if oG == 0 {
		goto cr
	}
	eb = bb
	cH = cG
cs:
	oH = m.G1
	if oH == 0 {
		goto ct
	}
	ec = eb
	aa = cH
cu:
	oK = m.G1
	if oK == 0 {
		goto cv
	}
	ed = ec
	cI = aa
cw:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(g == 24) != 0 {
		goto cx
	}
	ee = ed
cy:
	oR = m.G1
	if oR == 0 {
		A = ee
		ag = cI
		goto e
	}
	cJ = ee
	be = cI
A:
	oS = m.G1
	if oS == 0 {
		goto cz
	}
	cK = cJ
cA:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(g == 25) != 0 {
		goto cB
	}
	g6 = cK
cC:
	A = g6
	ag = be
e:
	oW = m.G1
	if oW != 0 {
		goto cD
	}
	ef = base.B2i32(E == 1)
cE:
	oX = m.G1
	if oX == 0 {
		goto cF
	}
	eg = ef
cG:
	oY = m.G1
	if oY|eg == 0 {
		goto cH
	}
	eh = eg
cI:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(g == 26) != 0 {
		goto cJ
	}
	em = A
cK:
	pP = m.G1
	if pP == 0 {
		cW = em
		goto B
	}
	aK = em
	cV = eh
C:
	pQ = m.G1
	if pQ == 0 {
		goto cL
	}
	en = cV
cM:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(g == 27) != 0 {
		goto cN
	}
	hk = aK
cO:
	cW = hk
B:
	pU = m.G1
	if pU == 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b
	return
af:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 52
	hp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(G)))
	hr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(G)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+36))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+40))
	hA = *(*int32)(unsafe.Add(a, uint32(G)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(G)+48))
	hC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eo = hq
	ep = hC
	cX = hr
	cY = hs
	eq = ht
	er = hu
	es = hv
	et = hw
	eu = hx
	ev = hy
	ew = hz
	ex = hA
	ey = hB
	goto ag
a:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = q
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = p
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 52
	m.StepsLeft = b
	return
ah:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	g = hJ
	goto ai
aj:
	hL = m.G0
	ez = hL - 192
	m.G0 = ez
	eA = 1
	eB = 3
	eC = eA
	r = ez
	eD = eB
	eE = eA
	eF = eB
	goto ak
am:
	bi = f & 1
	J = f
	goto an
ao:
	if bi != 0 {
		bo = bi
		v = J
		goto o
	}
	bj = base.B2i32(J == 0)
	goto ap
aq:
	if bj != 0 {
		ao = bj
		bm = J
		goto p
	}
	eI = J & 2
	if eI != 0 {
		ao = eI
		bm = J
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(J)))
	bk = hP&31 - 4
	switch bk {
	case 0:
	default:
		ao = bk
		bm = J
		goto p
	case 6:
		bo = bk
		v = J
		goto o
	}
	bl = bk
	goto ar
as:
	eK = 0
	m.StepsLeft = b - 1
	hR = Fn5805(m, f, eK)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		h = f
		i = e
		j = bl
		k = J
		l = aL
		n = w
		o = s
		p = I
		q = eK
		goto a
	}
	c9 = hR
	goto at
au:
	hV = *(*int32)(unsafe.Add(a, _consts[69]))
	aM = hV
	goto av
aw:
	eL = hW
	goto ax
ay:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(g == 1) != 0 {
		goto cR
	}
	da = aM
cS:
	h0 = m.G1
	if h0 == 0 {
		goto cT
	}
cU:
	bn = da
	goto az
cR:
	m.StepsLeft = b - 1
	hY = Fn7829(m, 16849192, 4)
	a = m.M
	b = m.StepsLeft
	eM = 1
	hZ = m.G1
	if hZ == eM {
		h = f
		i = e
		j = ao
		k = aM
		l = aL
		n = w
		o = s
		p = I
		q = eM
		goto a
	}
	da = hY
	goto cS
cT:
	*(*int32)(unsafe.Add(a, _consts[69])) = da
	goto cU
aA:
	eN = 0
	m.StepsLeft = b - 1
	h2 = Fn8516(m, f, bn, eN, eN)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		h = f
		i = e
		j = ao
		k = bn
		l = aL
		n = w
		o = s
		p = I
		q = 2
		goto a
	}
	eO = h2
	goto aB
aC:
	eP = base.B2i32(v&1 == 0)
	ab = eP
	db = eP
	goto aD
aE:
	if db == 0 {
		goto cV
	}
	h7 = base.B2i32(v == 0)
	if v == 0 {
		aO = h7
		aj = I
		goto f
	}
	eQ = v & 2
	if eQ != 0 {
		aO = eQ
		aj = I
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	eS = base.B2i32(eR&31 != 10)
	if eR&31 != 10 {
		aO = eS
		aj = I
		goto f
	}
	eT = eS
cW:
	dd = eT
	goto aF
cV:
	dc = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		eT = dc
		goto cW
	}
	h6 = base.B2i32(e <= v)
	if e <= v {
		di = h6
		br = dc
		F = I
		goto T
	}
	cm = f
	cn = e
	B = 0
	d = v
	O = dc
	D = w
	E = s
	P = I
	goto w
aG:
	m.StepsLeft = b - 1
	h9 = Fn5845(m, v, e)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = dd
		n = w
		o = s
		p = I
		q = 3
		goto a
	}
	ah = h9
	goto aH
aI:
	eU = base.B2i32(ah == 2)
	if ah == 2 {
		aO = ah
		aj = eU
		goto f
	}
	aN = eU
	goto aJ
aK:
	id = m.G1
	if id == 2 {
		goto cX
	}
	ai = ah
cY:
	il = m.G1
	if il == 2 {
		goto cZ
	}
	eV = 0
c0:
	is = m.G1
	if is == 0 {
		goto c1
	}
	de = ai
c2:
	iu = m.G1
	eX = 0
	if base.B2i32(iu == eX)|base.B2i32(eV == eX) != 0 {
		goto c3
	}
c4:
	iw = m.G1
	if iw == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iH = m.G1
	if iH == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = ah
		n = w
		o = s
		p = aN
		q = 4
		goto a
	}
	bp = df
	goto aL
cX:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ai = ik
	goto cY
c6:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = eY
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	eZ = 4
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + eZ
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = de
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + eZ
	df = 0
	goto D
cZ:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	eV = ir
	goto c0
c1:
	if ai&1 != 0 {
		goto c7
	}
	if ai == 0 {
		goto E
	}
	if ai&2 != 0 {
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eW&31 != 10 {
		goto E
	}
	df = base.B2i32(eW&8192 == 0)
	goto D
c7:
	df = int32(uint32(ai) >> 31)
	goto D
E:
	it = *(*int32)(unsafe.Add(a, _consts[5]))
	de = it
	goto c2
c3:
	eY = 0
	m.StepsLeft = b - 1
	Fn3887(m, de, 16829144, eY)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto c6
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	e0 = base.B2i32(bp == 0)
	if bp == 0 {
		di = ab
		br = e0
		F = aN
		goto T
	}
	cm = f
	cn = e
	B = ab
	d = v
	O = e0
	D = w
	E = s
	P = aN
	goto w
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = e
	bq = r + 176
	goto aO
aP:
	e1 = 1
	m.StepsLeft = b - 1
	iL = Fn8516(m, v, 60, e1, bq)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == e1 {
		h = f
		i = e
		j = ab
		k = v
		l = bq
		n = w
		o = s
		p = aj
		q = 5
		goto a
	}
	dg = iL
	goto aQ
aR:
	dh = dg & -3
	if dh != 0 {
		cm = f
		cn = e
		B = ab
		d = v
		O = dh
		D = w
		E = s
		P = aj
		goto w
	}
	e2 = dh
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 3
	bs = r + 96
	goto aU
aV:
	e3 = 1
	m.StepsLeft = b - 1
	iQ = Fn8516(m, v, 45, e3, bs)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == e3 {
		h = f
		i = e
		j = bs
		k = v
		l = br
		n = w
		o = s
		p = F
		q = 6
		goto a
	}
	c = iQ
	goto aW
aX:
	bt = t - 1
	dj = c
	goto aY
aZ:
	switch bt {
	case 0:
		goto c8
	default:
	case 2:
		ad = bt
		x = dj
		goto b
	}
F:
	bu = c - 1
	ac = t
	goto a0
c8:
	dk = 1
	e4 = c & dk
	if e4 != 0 {
		ad = e4
		x = dk
		goto b
	}
	if c == 0 {
		goto F
	}
	if c&2 != 0 {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	iU = base.B2i32(e5&31 == 10)
	if e5&31 == 10 {
		ad = iU
		x = dk
		goto b
	}
	goto F
a1:
	switch bu {
	case 0:
		goto c9
	default:
	case 2:
		ad = bu
		x = ac
		goto b
	}
	fa = c & 1
	if fa != 0 {
		aP = fa
		aQ = ac
		goto g
	}
	iX = base.B2i32(c == 0)
	if c == 0 {
		bw = iX
		aR = ac
		goto q
	}
	fb = c & 2
	if fb != 0 {
		bw = fb
		aR = ac
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	fd = base.B2i32(fc&31 != 10)
	if fc&31 != 10 {
		bw = fd
		aR = ac
		goto q
	}
	aP = fd
	aQ = ac
g:
	bv = aP
	dl = aQ
	goto a2
c9:
	ap = 1
	e6 = t & ap
	if e6 != 0 {
		ad = e6
		x = ap
		goto b
	}
	iW = base.B2i32(t == 0)
	if t == 0 {
		aP = iW
		aQ = ap
		goto g
	}
	e7 = t & 2
	if e7 != 0 {
		aP = e7
		aQ = ap
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	e9 = base.B2i32(e8&31 != 10)
	if e8&31 != 10 {
		aP = e9
		aQ = ap
		goto g
	}
	ad = e9
	x = ap
	goto b
a3:
	m.StepsLeft = b - 1
	iZ = Fn5804(m, c, t)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		h = f
		i = e
		j = bv
		k = c
		l = dl
		n = w
		o = s
		p = F
		q = 7
		goto a
	}
	dm = iZ
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = t
	bx = r + 80
	goto a6
a7:
	fe = 1
	m.StepsLeft = b - 1
	i4 = Fn8516(m, c, 42, fe, bx)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == fe {
		h = f
		i = e
		j = bx
		k = c
		l = aR
		n = w
		o = s
		p = F
		q = 8
		goto a
	}
	ff = i4
	goto a8
a9:
	by = ad
	goto ba
bb:
	if by != 0 {
		bM = by
		C = x
		goto r
	}
	fg = base.B2i32(x != 1)
	if fg != 0 {
		dn = x & 1
		goto bc
	}
	bM = fg
	C = w
	goto r
bd:
	i9 = base.B2i32(x == 0)
	if x == 0 {
		bK = i9
		ar = x
		goto s
	}
	fh = x & 2
	if fh != 0 {
		bK = fh
		ar = x
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)))
	fj = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		bK = fj
		ar = x
		goto s
	}
	bz = fj
	goto be
bf:
	do = 0
	jb = m.G1
	if jb == 2 {
		goto da
	}
	aq = x
	ak = w
	fk = do
	fl = do
db:
	jk = m.G1
	if jk == 2 {
		goto dc
	}
	aS = do
dd:
	jr = m.G1
	if jr == 0 {
		goto de
	}
	K = fk
	bB = fl
df:
	jt = m.G1
	if bB != 0 {
		goto dg
	}
	fn = 1
dh:
	if fn != 0 {
		goto di
	}
	T = aq
dj:
	jy = m.G1
	if jy != 0 {
		goto dk
	}
	aT = base.B2i32(T == 0)
dl:
	jz = m.G1
	if jz == 0 {
		goto dm
	}
dn:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(aS == 1) != 0 {
		goto do
	}
	dq = T
dp:
	jE = m.G1
	if jE == 0 {
		dr = dq
		goto U
	}
	aU = dq
G:
	jF = m.G1
	if jF == 0 {
		goto dq
	}
	bC = aU
	bD = ak
dr:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(aS == 2) != 0 {
		goto ds
	}
dt:
	jI = m.G1
	if jI == 0 {
		goto du
	}
	bE = bC
dv:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(aS == 3) != 0 {
		goto dw
	}
	fr = bE
dx:
	dr = fr
U:
	jO = m.G1
	if jO == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	jY = m.G1
	if jY == 1 {
		h = f
		i = e
		j = bz
		k = c
		l = x
		n = w
		o = s
		p = F
		q = 9
		goto a
	}
	ds = fs
	goto bg
da:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 16
	jf = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bA)))
	jh = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aq = jg
	ak = jj
	fk = jh
	fl = ji
	goto db
h:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = bI
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bH
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 16
	fs = 0
	goto V
dc:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	aS = jq
	goto dd
de:
	js = m.G0
	fm = js - 16
	m.G0 = fm
	K = fm
	bB = base.B2i32(aq&1 == 0)
	goto df
dg:
	fn = jt
	goto dh
di:
	ju = m.G1
	fo = 0
	if base.B2i32(ju == fo)|base.B2i32(aS == fo) != 0 {
		goto dz
	}
	dp = aq
dA:
	jx = m.G1
	if jx == 0 {
		dr = dp
		goto U
	}
	T = dp
	goto dj
dz:
	m.StepsLeft = b - 1
	jv = Fn5809(m, aq, ak)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		bF = aq
		bG = ak
		bH = bB
		bI = 0
		goto h
	}
	dp = jv
	goto dA
dk:
	aT = bB
	goto dl
dm:
	if aT != 0 {
		aU = T
		goto G
	}
	if T&2 != 0 {
		aU = T
		goto G
	}
	jA = *(*int32)(unsafe.Add(a, uint32(T)))
	if jA&31 != 10 {
		aU = T
		goto G
	}
	goto dn
do:
	m.StepsLeft = b - 1
	jC = Fn3204(m, T, ak)
	a = m.M
	b = m.StepsLeft
	fp = 1
	jD = m.G1
	if jD == fp {
		bF = T
		bG = ak
		bH = aT
		bI = fp
		goto h
	}
	dq = jC
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	bC = K + 12
	bD = K + 8
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5774(m, bC, bD)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		bF = bC
		bG = bD
		bH = aT
		bI = 2
		goto h
	}
	goto dt
du:
	jJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bE = jK
	goto dv
dw:
	fq = 1
	m.StepsLeft = b - 1
	jM = Fn8516(m, bE, 43, fq, K)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == fq {
		bF = bE
		bG = bD
		bH = aT
		bI = 3
		goto h
	}
	fr = jM
	goto dx
dy:
	m.G0 = K + 16
	fs = dr
	goto V
bh:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = w
	bL = r - -64
	goto bi
bj:
	ft = 1
	m.StepsLeft = b - 1
	j2 = Fn8516(m, ar, 43, ft, bL)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == ft {
		h = f
		i = e
		j = bL
		k = c
		l = ar
		n = w
		o = s
		p = F
		q = 10
		goto a
	}
	fu = j2
	goto bk
bl:
	dt = c
	bN = u - 1
	goto bm
bn:
	switch bN {
	case 0:
		goto dB
	default:
	case 2:
		y = dt
		ae = bN
		goto c
	}
H:
	dv = u
	X = c - 1
	goto bo
dB:
	du = 1
	fv = c & du
	if fv != 0 {
		y = du
		ae = fv
		goto c
	}
	if c == 0 {
		goto H
	}
	if c&2 != 0 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	j6 = base.B2i32(fw&31 == 10)
	if fw&31 == 10 {
		y = du
		ae = j6
		goto c
	}
	goto H
bp:
	switch X {
	case 0:
		goto dC
	default:
	case 2:
		y = dv
		ae = X
		goto c
	}
	fB = c & 1
	if fB != 0 {
		aV = fB
		aW = X
		goto i
	}
	j9 = base.B2i32(c == 0)
	if c == 0 {
		bP = j9
		aX = X
		goto t
	}
	fC = c & 2
	if fC != 0 {
		bP = fC
		aX = X
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	fE = base.B2i32(fD&31 != 10)
	if fD&31 != 10 {
		bP = fE
		aX = X
		goto t
	}
	aV = fE
	aW = X
i:
	dw = aV
	bO = aW
	goto bq
dC:
	as = 1
	fx = u & as
	if fx != 0 {
		y = as
		ae = fx
		goto c
	}
	j8 = base.B2i32(u == 0)
	if u == 0 {
		aV = as
		aW = j8
		goto i
	}
	fy = u & 2
	if fy != 0 {
		aV = as
		aW = fy
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	fA = base.B2i32(fz&31 != 10)
	if fz&31 != 10 {
		aV = as
		aW = fA
		goto i
	}
	y = as
	ae = fA
	goto c
br:
	m.StepsLeft = b - 1
	kb = Fn5804(m, c, u)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		h = f
		i = e
		j = dw
		k = c
		l = C
		n = bO
		o = s
		p = F
		q = 11
		goto a
	}
	dx = kb
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = u
	bQ = r + 48
	goto bu
bv:
	fF = 1
	m.StepsLeft = b - 1
	kg = Fn8516(m, c, 42, fF, bQ)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == fF {
		h = f
		i = e
		j = bQ
		k = c
		l = C
		n = aX
		o = s
		p = F
		q = 12
		goto a
	}
	fG = kg
	goto bw
bx:
	bR = ae
	goto by
bz:
	if bR != 0 {
		N = y
		Y = bR
		b4 = s
		goto u
	}
	fH = base.B2i32(y != 1)
	if fH != 0 {
		dy = y & 1
		goto bA
	}
	N = s
	Y = fH
	b4 = s
	goto u
bB:
	kl = base.B2i32(y == 0)
	if y == 0 {
		au = y
		a1 = kl
		goto v
	}
	fI = y & 2
	if fI != 0 {
		au = y
		a1 = fI
		goto v
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(y)))
	fK = base.B2i32(fJ&31 != 10)
	if fJ&31 != 10 {
		au = y
		a1 = fK
		goto v
	}
	bS = fK
	goto bC
bD:
	dz = 0
	kn = m.G1
	if kn == 2 {
		goto dD
	}
	at = y
	al = s
	fL = dz
	fM = dz
dE:
	kw = m.G1
	if kw == 2 {
		goto dF
	}
	aY = dz
dG:
	kD = m.G1
	if kD == 0 {
		goto dH
	}
	L = fL
	bU = fM
dI:
	kF = m.G1
	if bU != 0 {
		goto dJ
	}
	fO = 1
dK:
	if fO != 0 {
		goto dL
	}
	U = at
dM:
	kK = m.G1
	if kK != 0 {
		goto dN
	}
	aZ = base.B2i32(U == 0)
dO:
	kL = m.G1
	if kL == 0 {
		goto dP
	}
dQ:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(aY == 1) != 0 {
		goto dR
	}
	dB = U
dS:
	kQ = m.G1
	if kQ == 0 {
		dC = dB
		goto W
	}
	a0 = dB
I:
	kR = m.G1
	if kR == 0 {
		goto dT
	}
	bV = a0
	bW = al
dU:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(aY == 2) != 0 {
		goto dV
	}
dW:
	kU = m.G1
	if kU == 0 {
		goto dX
	}
	bX = bV
dY:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(aY == 3) != 0 {
		goto dZ
	}
	fS = bX
d0:
	dC = fS
W:
	k0 = m.G1
	if k0 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	la = m.G1
	if la == 1 {
		h = f
		i = e
		j = y
		k = c
		l = C
		n = bS
		o = s
		p = F
		q = 13
		goto a
	}
	dD = fT
	goto bE
dD:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 16
	kr = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bT)))
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	at = ks
	al = kv
	fL = kt
	fM = ku
	goto dE
j:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = b1
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = b0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 16
	fT = 0
	goto X
dF:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	aY = kC
	goto dG
dH:
	kE = m.G0
	fN = kE - 16
	m.G0 = fN
	L = fN
	bU = base.B2i32(at&1 == 0)
	goto dI
dJ:
	fO = kF
	goto dK
dL:
	kG = m.G1
	fP = 0
	if base.B2i32(kG == fP)|base.B2i32(aY == fP) != 0 {
		goto d2
	}
	dA = at
d3:
	kJ = m.G1
	if kJ == 0 {
		dC = dA
		goto W
	}
	U = dA
	goto dM
d2:
	m.StepsLeft = b - 1
	kH = Fn5809(m, at, al)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		bY = at
		bZ = al
		b0 = bU
		b1 = 0
		goto j
	}
	dA = kH
	goto d3
dN:
	aZ = bU
	goto dO
dP:
	if aZ != 0 {
		a0 = U
		goto I
	}
	if U&2 != 0 {
		a0 = U
		goto I
	}
	kM = *(*int32)(unsafe.Add(a, uint32(U)))
	if kM&31 != 10 {
		a0 = U
		goto I
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	kO = Fn3204(m, U, al)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	kP = m.G1
	if kP == fQ {
		bY = U
		bZ = al
		b0 = aZ
		b1 = fQ
		goto j
	}
	dB = kO
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	bV = L + 12
	bW = L + 8
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn5774(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		bY = bV
		bZ = bW
		b0 = aZ
		b1 = 2
		goto j
	}
	goto dW
dX:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bX = kW
	goto dY
dZ:
	fR = 1
	m.StepsLeft = b - 1
	kY = Fn8516(m, bX, 43, fR, L)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == fR {
		bY = bX
		bZ = bW
		b0 = aZ
		b1 = 3
		goto j
	}
	fS = kY
	goto d0
d1:
	m.G0 = L + 16
	fT = dC
	goto X
bF:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = s
	b3 = r + 32
	goto bG
bH:
	fU = 1
	m.StepsLeft = b - 1
	le = Fn8516(m, au, 43, fU, b3)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == fU {
		h = f
		i = e
		j = au
		k = c
		l = C
		n = a1
		o = b3
		p = F
		q = 14
		goto a
	}
	fV = le
	goto bI
bJ:
	a2 = b4
	goto bK
bL:
	fX = lg
	goto bM
bN:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 15) != 0 {
		goto d4
	}
	dK = F
d5:
	lW = m.G1
	if lW == 0 {
		cg = f
		dS = e
		dT = a2
		a4 = dK
		goto bZ
	}
	ca = dK
	goto bO
d4:
	dE = 0
	lj = m.G1
	if lj == 2 {
		goto d6
	}
	av = 3
	b6 = e
	fY = dE
	dF = dE
d7:
	ls = m.G1
	if ls == 2 {
		goto d8
	}
	dG = dE
d9:
	lz = m.G1
	fZ = 1
	lA = m.G1
	if lA != 0 {
		goto ea
	}
	b7 = base.B2i32(av&fZ == 0)
eb:
	if b7 != 0 {
		goto ec
	}
	f0 = fZ
ed:
	if f0 != 0 {
		goto ee
	}
	aw = av
ef:
	lF = m.G1
	if lF == 0 {
		goto eg
	}
	ax = b7
	dI = dF
eh:
	lG = m.G1
	if lG == 0 {
		goto ei
	}
ej:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(dG == 1) != 0 {
		goto ek
	}
	f3 = ax
el:
	b8 = f3
J:
	lL = m.G1
	if lL == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lV = m.G1
	if lV == 1 {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = a2
		p = F
		q = 15
		goto a
	}
	dK = dJ
	goto d5
d6:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 16
	ln = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(b5)))
	lp = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	av = lo
	b6 = lr
	fY = lp
	dF = lq
	goto d7
Y:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = f7
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = f4
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = f6
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	dJ = 0
	goto K
d8:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	dG = ly
	goto d9
ea:
	b7 = fY
	goto eb
ec:
	f0 = lz
	goto ed
ee:
	lB = m.G1
	f1 = 0
	if base.B2i32(lB == f1)|base.B2i32(dG == f1) != 0 {
		goto en
	}
	dH = av
eo:
	lE = m.G1
	if lE == 0 {
		goto ep
	}
	aw = dH
	goto ef
en:
	m.StepsLeft = b - 1
	lC = Fn5803(m, av, b6, 47)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		f4 = av
		f5 = b7
		f6 = dF
		f7 = 0
		goto Y
	}
	dH = lC
	goto eo
ep:
	dJ = dH
	goto K
eg:
	ax = 2
	dI = base.B2i32(aw == 0)
	goto eh
ei:
	if dI != 0 {
		b8 = ax
		goto J
	}
	if aw&2 != 0 {
		b8 = ax
		goto J
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if lH&31 != 10 {
		b8 = ax
		goto J
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	lJ = Fn3213(m, aw, b6)
	a = m.M
	b = m.StepsLeft
	f2 = 1
	lK = m.G1
	if lK == f2 {
		f4 = aw
		f5 = ax
		f6 = dI
		f7 = f2
		goto Y
	}
	f3 = lJ
	goto el
em:
	dJ = b8
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	ay = r + 16
	goto bQ
bR:
	f8 = 1
	m.StepsLeft = b - 1
	lZ = Fn8516(m, e, 45, f8, ay)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == f8 {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = ca
		q = 16
		goto a
	}
	a3 = lZ
	goto bS
bT:
	dL = 0
	l6 = m.G1
	if l6 == 2 {
		goto eq
	}
	az = 3
	cc = a3
	f9 = dL
	dM = dL
er:
	mf = m.G1
	if mf == 2 {
		goto es
	}
	dN = dL
et:
	mm = m.G1
	ga = 1
	mn = m.G1
	if mn != 0 {
		goto eu
	}
	cd = base.B2i32(az&ga == 0)
ev:
	if cd != 0 {
		goto ew
	}
	gb = ga
ex:
	if gb != 0 {
		goto ey
	}
	aA = az
ez:
	ms = m.G1
	if ms == 0 {
		goto eA
	}
	aB = cd
	dP = dM
eB:
	mt = m.G1
	if mt == 0 {
		goto eC
	}
eD:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(dN == 1) != 0 {
		goto eE
	}
	ge = aB
eF:
	ce = ge
L:
	my = m.G1
	if my == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	mI = m.G1
	if mI == 1 {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = ca
		q = 17
		goto a
	}
	dR = dQ
	goto bU
eq:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 16
	ma = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(cb)))
	mc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	md = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	me = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	az = mb
	cc = me
	f9 = mc
	dM = md
	goto er
Z:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = gi
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = gf
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gh
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 16
	dQ = 0
	goto M
es:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	dN = ml
	goto et
eu:
	cd = f9
	goto ev
ew:
	gb = mm
	goto ex
ey:
	mo = m.G1
	gc = 0
	if base.B2i32(mo == gc)|base.B2i32(dN == gc) != 0 {
		goto eH
	}
	dO = az
eI:
	mr = m.G1
	if mr == 0 {
		goto eJ
	}
	aA = dO
	goto ez
eH:
	m.StepsLeft = b - 1
	mp = Fn5803(m, az, cc, 47)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		gf = az
		gg = cd
		gh = dM
		gi = 0
		goto Z
	}
	dO = mp
	goto eI
eJ:
	dQ = dO
	goto M
eA:
	aB = 2
	dP = base.B2i32(aA == 0)
	goto eB
eC:
	if dP != 0 {
		ce = aB
		goto L
	}
	if aA&2 != 0 {
		ce = aB
		goto L
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if mu&31 != 10 {
		ce = aB
		goto L
	}
	goto eD
eE:
	m.StepsLeft = b - 1
	mw = Fn3213(m, aA, cc)
	a = m.M
	b = m.StepsLeft
	gd = 1
	mx = m.G1
	if mx == gd {
		gf = aA
		gg = aB
		gh = dP
		gi = gd
		goto Z
	}
	ge = mw
	goto eF
eG:
	dQ = ce
	goto M
bV:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto bW
bX:
	gj = 1
	m.StepsLeft = b - 1
	mL = Fn8516(m, f, 45, gj, r)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == gj {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = dR
		q = 18
		goto a
	}
	gk = mL
	goto bY
b0:
	dU = 0
	mO = m.G1
	if mO == 2 {
		goto eK
	}
	aC = 3
	ci = cg
	gl = dU
	dV = dU
eL:
	mX = m.G1
	if mX == 2 {
		goto eM
	}
	dW = dU
eN:
	m4 = m.G1
	gm = 1
	m5 = m.G1
	if m5 != 0 {
		goto eO
	}
	cj = base.B2i32(aC&gm == 0)
eP:
	if cj != 0 {
		goto eQ
	}
	gn = gm
eR:
	if gn != 0 {
		goto eS
	}
	aD = aC
eT:
	na = m.G1
	if na == 0 {
		goto eU
	}
	aE = cj
	dY = dV
eV:
	nb = m.G1
	if nb == 0 {
		goto eW
	}
eX:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(dW == 1) != 0 {
		goto eY
	}
	gr = aE
eZ:
	ck = gr
N:
	ng = m.G1
	if ng == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nq = m.G1
	if nq == 1 {
		h = cg
		i = dS
		j = N
		k = c
		l = C
		n = Y
		o = dT
		p = a4
		q = 19
		goto a
	}
	d0 = dZ
	goto b1
eK:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 16
	mS = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(ch)))
	mU = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aC = mT
	ci = mW
	gl = mU
	dV = mV
	goto eL
aa:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = gv
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gs
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = gu
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 16
	dZ = 0
	goto O
eM:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	dW = m3
	goto eN
eO:
	cj = gl
	goto eP
eQ:
	gn = m4
	goto eR
eS:
	m6 = m.G1
	gp = 0
	if base.B2i32(m6 == gp)|base.B2i32(dW == gp) != 0 {
		goto e1
	}
	dX = aC
e2:
	m9 = m.G1
	if m9 == 0 {
		goto e3
	}
	aD = dX
	goto eT
e1:
	m.StepsLeft = b - 1
	m7 = Fn5803(m, aC, ci, 47)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		gs = aC
		gt = cj
		gu = dV
		gv = 0
		goto aa
	}
	dX = m7
	goto e2
e3:
	dZ = dX
	goto O
eU:
	aE = 2
	dY = base.B2i32(aD == 0)
	goto eV
eW:
	if dY != 0 {
		ck = aE
		goto N
	}
	if aD&2 != 0 {
		ck = aE
		goto N
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nc&31 != 10 {
		ck = aE
		goto N
	}
	goto eX
eY:
	m.StepsLeft = b - 1
	ne = Fn3213(m, aD, ci)
	a = m.M
	b = m.StepsLeft
	gq = 1
	nf = m.G1
	if nf == gq {
		gs = aD
		gt = aE
		gu = dY
		gv = gq
		goto aa
	}
	gr = ne
	goto eZ
e0:
	dZ = ck
	goto O
b2:
	cZ = a4
	c0 = d0
	c1 = N
	c2 = c
	c3 = C
	c4 = t
	c5 = C
	c6 = N
	c7 = u
	c8 = a4
	f = cZ
	e = c0
	eG = c1
	eH = c2
	aL = c3
	w = c4
	t = c5
	u = c6
	s = c7
	I = c8
	goto al
b3:
	d1 = d
	co = t - 1
	goto b4
b5:
	switch co {
	case 0:
		goto e4
	default:
	case 2:
		z = d1
		af = co
		goto d
	}
P:
	d2 = t
	Z = d - 1
	goto b6
e4:
	gw = 1
	nu = base.B2i32(B == 0)
	if B == 0 {
		z = gw
		af = nu
		goto d
	}
	if d == 0 {
		goto P
	}
	if d&2 != 0 {
		goto P
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	nv = base.B2i32(gx&31 == 10)
	if gx&31 == 10 {
		z = gw
		af = nv
		goto d
	}
	goto P
b7:
	switch Z {
	case 0:
		goto e5
	default:
	case 2:
		z = d2
		af = Z
		goto d
	}
	ny = base.B2i32(B == 0)
	if B == 0 {
		a5 = ny
		a6 = Z
		goto k
	}
	nz = base.B2i32(d == 0)
	if d == 0 {
		cq = nz
		a7 = Z
		goto x
	}
	gC = d & 2
	if gC != 0 {
		cq = gC
		a7 = Z
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	gE = base.B2i32(gD&31 != 10)
	if gD&31 != 10 {
		cq = gE
		a7 = Z
		goto x
	}
	a5 = gE
	a6 = Z
k:
	d3 = a5
	cp = a6
	goto b8
e5:
	aF = 1
	gy = t & aF
	if gy != 0 {
		z = aF
		af = gy
		goto d
	}
	nx = base.B2i32(t == 0)
	if t == 0 {
		a5 = aF
		a6 = nx
		goto k
	}
	gz = t & 2
	if gz != 0 {
		a5 = aF
		a6 = gz
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(t)))
	gB = base.B2i32(gA&31 != 10)
	if gA&31 != 10 {
		a5 = aF
		a6 = gB
		goto k
	}
	z = aF
	af = gB
	goto d
b9:
	m.StepsLeft = b - 1
	nB = Fn5804(m, d, t)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		h = d3
		i = cp
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 20
		goto a
	}
	d4 = nB
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = t
	cr = r + 160
	goto cc
cd:
	gF = 1
	m.StepsLeft = b - 1
	nG = Fn8516(m, d, 42, gF, cr)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == gF {
		h = cr
		i = a7
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 21
		goto a
	}
	gG = nG
	goto ce
cf:
	cs = af
	goto cg
ch:
	if cs != 0 {
		bb = z
		cG = cs
		goto y
	}
	gH = base.B2i32(z != 1)
	if gH != 0 {
		d5 = z & 1
		goto ci
	}
	bb = D
	cG = gH
	goto y
cj:
	nL = base.B2i32(z == 0)
	if z == 0 {
		aH = z
		cE = nL
		goto z
	}
	gI = z & 2
	if gI != 0 {
		aH = z
		cE = gI
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)))
	gK = base.B2i32(gJ&31 != 10)
	if gJ&31 != 10 {
		aH = z
		cE = gK
		goto z
	}
	ct = gK
	goto ck
cl:
	d6 = 0
	nN = m.G1
	if nN == 2 {
		goto e6
	}
	aG = z
	am = D
	gL = d6
	gM = d6
e7:
	nW = m.G1
	if nW == 2 {
		goto e8
	}
	a8 = d6
e9:
	n3 = m.G1
	if n3 == 0 {
		goto fa
	}
	Q = gL
	cv = gM
fb:
	n5 = m.G1
	if cv != 0 {
		goto fc
	}
	gO = 1
fd:
	if gO != 0 {
		goto fe
	}
	V = aG
ff:
	oa = m.G1
	if oa != 0 {
		goto fg
	}
	a9 = base.B2i32(V == 0)
fh:
	ob = m.G1
	if ob == 0 {
		goto fi
	}
fj:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(a8 == 1) != 0 {
		goto fk
	}
	d8 = V
fl:
	og = m.G1
	if og == 0 {
		d9 = d8
		goto ab
	}
	ba = d8
Q:
	oh = m.G1
	if oh == 0 {
		goto fm
	}
	cw = ba
	cx = am
fn:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(a8 == 2) != 0 {
		goto fo
	}
fp:
	ok = m.G1
	if ok == 0 {
		goto fq
	}
	cy = cw
fr:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(a8 == 3) != 0 {
		goto fs
	}
	gS = cy
ft:
	d9 = gS
ab:
	oq = m.G1
	if oq == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	oA = m.G1
	if oA == 1 {
		h = z
		i = ct
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 22
		goto a
	}
	ea = gT
	goto cm
e6:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 16
	nR = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(cu)))
	nT = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aG = nS
	am = nV
	gL = nT
	gM = nU
	goto e7
l:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = cC
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cz
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = cB
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 16
	gT = 0
	goto ac
e8:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	a8 = n2
	goto e9
fa:
	n4 = m.G0
	gN = n4 - 16
	m.G0 = gN
	Q = gN
	cv = base.B2i32(aG&1 == 0)
	goto fb
fc:
	gO = n5
	goto fd
fe:
	n6 = m.G1
	gP = 0
	if base.B2i32(n6 == gP)|base.B2i32(a8 == gP) != 0 {
		goto fv
	}
	d7 = aG
fw:
	n9 = m.G1
	if n9 == 0 {
		d9 = d7
		goto ab
	}
	V = d7
	goto ff
fv:
	m.StepsLeft = b - 1
	n7 = Fn5809(m, aG, am)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		cz = aG
		cA = am
		cB = cv
		cC = 0
		goto l
	}
	d7 = n7
	goto fw
fg:
	a9 = cv
	goto fh
fi:
	if a9 != 0 {
		ba = V
		goto Q
	}
	if V&2 != 0 {
		ba = V
		goto Q
	}
	oc = *(*int32)(unsafe.Add(a, uint32(V)))
	if oc&31 != 10 {
		ba = V
		goto Q
	}
	goto fj
fk:
	m.StepsLeft = b - 1
	oe = Fn3204(m, V, am)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	of = m.G1
	if of == gQ {
		cz = V
		cA = am
		cB = a9
		cC = gQ
		goto l
	}
	d8 = oe
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = am
	cw = Q + 12
	cx = Q + 8
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn5774(m, cw, cx)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		cz = cw
		cA = cx
		cB = a9
		cC = 2
		goto l
	}
	goto fp
fq:
	ol = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ol
	om = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cy = om
	goto fr
fs:
	gR = 1
	m.StepsLeft = b - 1
	oo = Fn8516(m, cy, 43, gR, Q)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == gR {
		cz = cy
		cA = cx
		cB = a9
		cC = 3
		goto l
	}
	gS = oo
	goto ft
fu:
	m.G0 = Q + 16
	gT = d9
	goto ac
cn:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = D
	cF = r + 144
	goto co
cp:
	gU = 1
	m.StepsLeft = b - 1
	oE = Fn8516(m, aH, 43, gU, cF)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == gU {
		h = aH
		i = cF
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 23
		goto a
	}
	gV = oE
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cX))) = bb
	eb = d
	cH = u - 1
	goto cs
ct:
	switch cH {
	case 0:
		goto fx
	default:
	case 2:
		A = eb
		ag = cH
		goto e
	}
R:
	ec = u
	aa = d - 1
	goto cu
fx:
	gW = 1
	oI = base.B2i32(B == 0)
	if B == 0 {
		A = gW
		ag = oI
		goto e
	}
	if d == 0 {
		goto R
	}
	if d&2 != 0 {
		goto R
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)))
	oJ = base.B2i32(gX&31 == 10)
	if gX&31 == 10 {
		A = gW
		ag = oJ
		goto e
	}
	goto R
cv:
	switch aa {
	case 0:
		goto fy
	default:
	case 2:
		A = ec
		ag = aa
		goto e
	}
	oM = base.B2i32(B == 0)
	if B == 0 {
		bc = oM
		bd = aa
		goto m
	}
	oN = base.B2i32(d == 0)
	if d == 0 {
		cJ = oN
		be = aa
		goto A
	}
	g2 = d & 2
	if g2 != 0 {
		cJ = g2
		be = aa
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	g4 = base.B2i32(g3&31 != 10)
	if g3&31 != 10 {
		cJ = g4
		be = aa
		goto A
	}
	bc = g4
	bd = aa
m:
	ed = bc
	cI = bd
	goto cw
fy:
	aI = 1
	gY = u & aI
	if gY != 0 {
		A = aI
		ag = gY
		goto e
	}
	oL = base.B2i32(u == 0)
	if u == 0 {
		bc = aI
		bd = oL
		goto m
	}
	gZ = u & 2
	if gZ != 0 {
		bc = aI
		bd = gZ
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(u)))
	g1 = base.B2i32(g0&31 != 10)
	if g0&31 != 10 {
		bc = aI
		bd = g1
		goto m
	}
	A = aI
	ag = g1
	goto e
cx:
	m.StepsLeft = b - 1
	oP = Fn5804(m, d, u)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		h = ed
		i = cI
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 24
		goto a
	}
	ee = oP
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = u
	cK = r + 128
	goto cA
cB:
	g5 = 1
	m.StepsLeft = b - 1
	oU = Fn8516(m, d, 42, g5, cK)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == g5 {
		h = cK
		i = be
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 25
		goto a
	}
	g6 = oU
	goto cC
cD:
	ef = ag
	goto cE
cF:
	if ef != 0 {
		cW = A
		goto B
	}
	if A != 1 {
		eg = A & 1
		goto cG
	}
	cW = E
	goto B
cH:
	oZ = base.B2i32(A == 0)
	if A == 0 {
		aK = A
		cV = oZ
		goto C
	}
	g7 = A & 2
	if g7 != 0 {
		aK = A
		cV = g7
		goto C
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	g9 = base.B2i32(g8&31 != 10)
	if g8&31 != 10 {
		aK = A
		cV = g9
		goto C
	}
	eh = g9
	goto cI
cJ:
	ei = 0
	o1 = m.G1
	if o1 == 2 {
		goto fz
	}
	aJ = A
	an = E
	ha = ei
	hb = ei
fA:
	pa = m.G1
	if pa == 2 {
		goto fB
	}
	bf = ei
fC:
	ph = m.G1
	if ph == 0 {
		goto fD
	}
	R = ha
	cM = hb
fE:
	pj = m.G1
	if cM != 0 {
		goto fF
	}
	hd = 1
fG:
	if hd != 0 {
		goto fH
	}
	W = aJ
fI:
	po = m.G1
	if po != 0 {
		goto fJ
	}
	bg = base.B2i32(W == 0)
fK:
	pp = m.G1
	if pp == 0 {
		goto fL
	}
fM:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(bf == 1) != 0 {
		goto fN
	}
	ek = W
fO:
	pu = m.G1
	if pu == 0 {
		el = ek
		goto ad
	}
	bh = ek
S:
	pv = m.G1
	if pv == 0 {
		goto fP
	}
	cN = bh
	cO = an
fQ:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(bf == 2) != 0 {
		goto fR
	}
fS:
	py = m.G1
	if py == 0 {
		goto fT
	}
	cP = cN
fU:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(bf == 3) != 0 {
		goto fV
	}
	hh = cP
fW:
	el = hh
ad:
	pE = m.G1
	if pE == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	pO = m.G1
	if pO == 1 {
		h = A
		i = eh
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 26
		goto a
	}
	em = hi
	goto cK
fz:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 16
	o5 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	o7 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aJ = o6
	an = o9
	ha = o7
	hb = o8
	goto fA
n:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = cT
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = cS
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 16
	hi = 0
	goto ae
fB:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	bf = pg
	goto fC
fD:
	pi = m.G0
	hc = pi - 16
	m.G0 = hc
	R = hc
	cM = base.B2i32(aJ&1 == 0)
	goto fE
fF:
	hd = pj
	goto fG
fH:
	pk = m.G1
	he = 0
	if base.B2i32(pk == he)|base.B2i32(bf == he) != 0 {
		goto fY
	}
	ej = aJ
fZ:
	pn = m.G1
	if pn == 0 {
		el = ej
		goto ad
	}
	W = ej
	goto fI
fY:
	m.StepsLeft = b - 1
	pl = Fn5809(m, aJ, an)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		cQ = aJ
		cR = an
		cS = cM
		cT = 0
		goto n
	}
	ej = pl
	goto fZ
fJ:
	bg = cM
	goto fK
fL:
	if bg != 0 {
		bh = W
		goto S
	}
	if W&2 != 0 {
		bh = W
		goto S
	}
	pq = *(*int32)(unsafe.Add(a, uint32(W)))
	if pq&31 != 10 {
		bh = W
		goto S
	}
	goto fM
fN:
	m.StepsLeft = b - 1
	ps = Fn3204(m, W, an)
	a = m.M
	b = m.StepsLeft
	hf = 1
	pt = m.G1
	if pt == hf {
		cQ = W
		cR = an
		cS = bg
		cT = hf
		goto n
	}
	ek = ps
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	cN = R + 12
	cO = R + 8
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn5774(m, cN, cO)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		cQ = cN
		cR = cO
		cS = bg
		cT = 2
		goto n
	}
	goto fS
fT:
	pz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cP = pA
	goto fU
fV:
	hg = 1
	m.StepsLeft = b - 1
	pC = Fn8516(m, cP, 43, hg, R)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == hg {
		cQ = cP
		cR = cO
		cS = bg
		cT = 3
		goto n
	}
	hh = pC
	goto fW
fX:
	m.G0 = R + 16
	hi = el
	goto ae
cL:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = E
	en = r + 112
	goto cM
cN:
	hj = 1
	m.StepsLeft = b - 1
	pS = Fn8516(m, aK, 43, hj, en)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == hj {
		h = aK
		i = en
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 27
		goto a
	}
	hk = pS
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(cY))) = cW
	m.G0 = r + 192
	goto cQ
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, a7, g int32
	var a8, c, k, cz, aB, cA, a9, cB, cC, cD, cE, cF, aS, aC, cG, aD int32
	var aE, aT, cH, aF, ba, e1, e2, e3, e4, e5, e6, e7, j, e8, e9, cI int32
	var cJ, cK, aU, bL, bM, h, P, l, I, fa, fb, cL, cM, cN, cO, fc int32
	var bN, d, aG, bb, aV, fd, fe, ff, bc, fg, cP, fh, fi, cQ, fj, fk int32
	var cR, ac, aW, fl, fm, bd, fn, cS, fo, fp, cT, fq, cU, be, fr, fs int32
	var bf, aH, aX, ft, fu, fv, bO, fw, bP, bQ, bR, bg, L, bS, bT, F int32
	var fx, cV, ad, al, am, an, cW, bU, bV, aI, cX, ae, V, fy, fz, bW int32
	var Q, fA, fB, fC, bh, fD, fE, fF, cY, fG, fH, cZ, W, aY, fI, fJ int32
	var bi, fK, c0, fL, fM, fN, c1, bj, fO, bX, aJ, fP, fQ, c2, c3, fR int32
	var c4, c5, bY, bk, aK, fS, c6, fT, bl, fU, fV, fW, bm, fX, c7, c8 int32
	var c9, da, bZ, b0, b1, fY, db, dc, dd, de, df, b2, dg, dh, di, dj int32
	var dk, dl, dm, fZ, G, dn, bn, n, J, bo, ao, aL, af, K, ag, f0 int32
	var b3, f1, bp, do, b4, dp, dq, f2, bq, br, R, S, N, f3, f4, f5 int32
	var bs, f6, f7, f8, dr, f9, ga, ds, dt, aZ, ah, gb, gc, bt, gd, du int32
	var ge, gf, gg, dv, b5, gh, dw, gi, bu, aM, gj, gk, gl, b6, gm, bv int32
	var gn, gp, gq, ap, gr, dx, b7, dy, dz, gs, dA, b8, bw, ai, a0, gt int32
	var gu, gv, bx, gw, gx, gy, dB, gz, gA, dC, a1, aN, gB, gC, by, gD int32
	var dD, gE, gF, gG, dE, b9, gH, dF, gI, dG, dH, dI, dJ, dK, dL, dM int32
	var aq, ar, as, O, H, at, au, av, gJ, aw, X, ax, aO, dN, Y, dO int32
	var bz, bA, aP, Z, gK, dP, gL, ca, dQ, dR, dS, T, dT, dU, cb, cc int32
	var aj, U, gM, gN, cd, gO, gP, gQ, bB, gR, gS, gT, dV, gU, gV, dW int32
	var ak, a2, gW, gX, bC, gY, dX, gZ, g0, g1, dY, aQ, g2, g3, bD, g4 int32
	var g5, g6, ce, g7, dZ, d0, g8, cf, d1, bE, d2, d3, d4, d5, d6, d7 int32
	var d8, ay, cg, g9, d9, ea, eb, ec, ed, ha, ee, ch, ci, a3, bF, cj int32
	var ck, cl, aa, cm, az, hb, ef, cn, hc, hd, eg, bG, he, co, hf, eh int32
	var ei, hg, ej, hh, ek, el, a4, cp, hi, cq, cr, hj, hk, hl, em, hm int32
	var aA, aR, hn, a5, a6, ho, en, eo, hp, ep, bH, bI, hq, hr, hs, cs int32
	var eq, ct, er, es, et, ht, eu, cu, ev, hu, ew, hv, ex, cv, cw, hw int32
	var bJ, bK, hx, ey, cx, cy, hy, ab, hz, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, hA, hB, hC, hD, hE, hF int32
	var f, hG, hH, hI int32
	i = 0
	ez = m.G1
	if ez == 2 {
		goto m
	}
	a7 = l0
	g = l1
	a8 = l2
	c = l3
	k = l4
	cz = i
	aB = i
	cA = i
	a9 = i
	cB = i
	cC = i
	cD = i
	cE = i
	cF = i
	aS = i
	aC = i
	cG = i
	aD = i
	aE = i
	aT = i
	cH = i
	aF = i
	ba = i
n:
	e1 = m.G1
	if e1 == 2 {
		goto o
	}
	j = i
p:
	e8 = m.G1
	if e8 == 0 {
		goto q
	}
	bL = a7
	bM = cz
	h = cC
	P = cE
	l = cF
	I = cG
r:
	fa = m.G1
	if fa == 0 {
		goto s
	}
	bN = bL
	d = cA
	aG = cB
	bb = cD
	aV = cH
t:
	fd = m.G1
	if fd == 0 {
		goto u
	}
	bc = bN
v:
	fg = m.G1
	cP = 0
	if base.B2i32(fg == cP)|base.B2i32(j == cP) != 0 {
		goto w
	}
	cQ = bc
x:
	fj = m.G1
	if fj == 0 {
		goto y
	}
	cR = bb
z:
	ac = cQ
	aW = cR
A:
	fl = m.G1
	if fl == 0 {
		goto B
	}
	bd = bM
C:
	fn = m.G1
	if bd != 0 {
		goto D
	}
	cS = 1
E:
	if cS != 0 {
		goto F
	}
	be = aW
G:
	fr = m.G1
	if fr == 0 {
		goto H
	}
	bf = bd
	aH = a9
	aX = ba
I:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	bO = bf
K:
	fw = m.G1
	if fw == 0 {
		goto L
	}
	bg = bO
	L = be
	bS = aS
	bT = aT
	F = aX
M:
	fx = m.G1
	if fx == 0 {
		goto N
	}
	cV = bS
	ad = aC
	al = aD
	am = aE
	an = aF
O:
	cW = ac
	bU = bg
	bV = aB
	aI = aH
	cX = aG
	ae = cV
	V = bT
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = m.G1
	if fy == 0 {
		goto Q
	}
	bW = cW
	Q = cX
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	bh = bW
T:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
	cY = bh
V:
	fG = m.G1
	if fG != 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	cZ = fH
X:
	W = cY
	aY = cZ
Y:
	fI = m.G1
	if fI == 0 {
		goto Z
	}
	bi = bU
aa:
	fK = m.G1
	if bi != 0 {
		goto ab
	}
	c0 = 1
ac:
	if c0 != 0 {
		goto ad
	}
	bj = aY
ae:
	fO = m.G1
	if fO == 0 {
		goto af
	}
	bY = bi
	bk = bj
	aK = aI
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
	bl = bY
ai:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(j == 5) != 0 {
		goto aj
	}
	bm = bk
ak:
	fX = m.G1
	if fX != 0 {
		goto al
	}
	if bm != 0 {
		goto am
	}
	c7 = -215
an:
	c8 = c7
	c9 = base.B2i32(bm != 0)
ao:
	da = bl
	bZ = bm
	b0 = c8
	b1 = c9
ap:
	fY = m.G1
	if fY == 0 {
		goto aq
	}
	dc = da
ar:
	dd = W
	de = dc
	df = bZ
	b2 = aK
	dg = Q
	dh = b0
	di = ad
	dj = al
	dk = am
	dl = b1
	dm = an
as:
	fZ = m.G1
	if fZ == 0 {
		goto at
	}
au:
	G = dd
	dn = de
	bn = df
	n = b2
	J = dg
	bo = dh
	ao = di
	aL = dj
	af = dk
	K = dl
	ag = dm
av:
	f0 = m.G1
	if f0 != 0 {
		goto aw
	}
	b3 = base.B2i32(bo == 0)
ax:
	f1 = m.G1
	if f1 == 0 {
		goto ay
	}
	bq = b3
	br = bn
	R = P
	S = bo
	N = aL
az:
	f3 = m.G1
	if f3 == 0 {
		goto aA
	}
	bs = bq
aB:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(j == 6) != 0 {
		goto aC
	}
	dr = ao
aD:
	f9 = m.G1
	if f9 == 0 {
		goto aE
	}
	ds = br
aF:
	dt = bs
	aZ = ds
	ah = dr
aG:
	gb = m.G1
	if gb == 0 {
		goto aH
	}
	bt = dt
aI:
	gd = m.G1
	if bt != 0 {
		goto aJ
	}
	du = 1
aK:
	if du != 0 {
		goto aL
	}
	b5 = aZ
aM:
	gh = m.G1
	if gh == 0 {
		goto aN
	}
	bu = bt
	aM = b5
aO:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 8) != 0 {
		goto aP
	}
	b6 = bu
aQ:
	gm = m.G1
	if gm == 0 {
		goto aR
	}
	bv = b6
aS:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	ap = aM
aU:
	gr = m.G1
	if gr == 0 {
		goto aV
	}
	b8 = G
	bw = bv
	ai = n
	a0 = ah
aW:
	gt = m.G1
	if gt == 0 {
		goto aX
	}
	bx = b8
aY:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(j == 10) != 0 {
		goto aZ
	}
	dB = ap
a0:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	dC = bx
a2:
	a1 = dC
	aN = dB
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	by = bw
a5:
	gD = m.G1
	if by != 0 {
		goto a6
	}
	dD = 1
a7:
	if dD != 0 {
		goto a8
	}
	b9 = a1
a9:
	gH = m.G1
	if gH == 0 {
		goto ba
	}
	dI = b9
	dJ = by
	dK = ai
	dL = R
	dM = S
bb:
	aq = dI
	ar = dJ
	as = aN
	O = dK
	H = dL
	at = dM
	au = a0
	av = N
c:
	gJ = m.G1
	if gJ == 0 {
		goto bc
	}
	aw = au
	X = av
	ax = af
	aO = ag
bd:
	dN = aq
	Y = ar
	dO = as
	bz = J
	bA = h
	aP = L
	Z = at
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto bf
	}
	dS = dN
	T = dO
	dT = bA
bg:
	dU = dS
	cb = Y
	cc = bz
	aj = dT
	U = aP
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = m.G1
	if gM == 0 {
		goto bi
	}
	cd = dU
bj:
	gO = m.G1
	if gO == 0 {
		goto bk
	}
	bB = cd
bl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 12) != 0 {
		goto bm
	}
	dV = bB
bn:
	gU = m.G1
	if gU != 0 {
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aw)))
	dW = gV
bp:
	ak = dV
	a2 = dW
bq:
	gW = m.G1
	if gW == 0 {
		goto br
	}
	bC = cb
bs:
	gY = m.G1
	if bC != 0 {
		goto bt
	}
	dX = 1
bu:
	if dX != 0 {
		goto bv
	}
	aQ = a2
bw:
	g2 = m.G1
	if g2 == 0 {
		goto bx
	}
	bD = bC
by:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 14) != 0 {
		goto bz
	}
	ce = bD
bA:
	g7 = m.G1
	if g7 == 0 {
		goto bB
	}
	d7 = ak
	d8 = ce
	ay = aj
	cg = U
bC:
	g9 = m.G1
	if g9 == 0 {
		goto bD
	}
	eb = d7
	ec = d8
	ed = Z
bE:
	ha = m.G1
	if ha != 0 {
		goto bF
	}
	ee = ay * F
bG:
	ch = c
	ci = ec
	a3 = T
	bF = O
	cj = aQ
	ck = ay
	cl = cg
	aa = H
	cm = ed
	az = ee
g:
	hb = m.G1
	if hb == 0 {
		goto bH
	}
	cn = ch
bI:
	hc = m.G1
	if hc == 0 {
		goto bJ
	}
	a4 = az
	cp = cn
bK:
	hi = m.G1
	if hi == 0 {
		goto bL
	}
	cq = cp
	cr = ci
bM:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(j == 15) != 0 {
		goto bN
	}
	em = a4
bO:
	hm = m.G1
	if hm == 0 {
		goto bP
	}
	a5 = em
	a6 = X
d:
	ho = m.G1
	if ho == 0 {
		goto bQ
	}
	en = a5
	eo = a6
bR:
	hp = m.G1
	if hp != 0 {
		goto bS
	}
	ep = en + 16
bT:
	bH = eo
	bI = ep
bU:
	hq = m.G1
	if hq == 0 {
		goto bV
	}
	ex = aa
bW:
	cv = g
	cw = ex
h:
	hw = m.G1
	if hw == 0 {
		goto bX
	}
	bJ = cv
	bK = cw
f:
	hx = m.G1
	if hx != 0 {
		goto bY
	}
	ey = -200
bZ:
	cx = bJ
	cy = ey
i:
	hy = m.G1
	if hy == 0 {
		goto b0
	}
b1:
	ab = cy
b:
	hz = m.G1
	if hz == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 92
	eD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	eV = *(*int32)(unsafe.Add(a, uint32(e)+72))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+76))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = eE
	g = e0
	a8 = eF
	c = eG
	k = eH
	cz = eI
	aB = eK
	cA = eJ
	a9 = eL
	cB = eN
	cC = eM
	cD = eO
	cE = eP
	cF = eQ
	aS = eR
	aC = eS
	cG = eT
	aD = eU
	aE = eV
	aT = eW
	cH = eX
	aF = eY
	ba = eZ
	goto n
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = E
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = D
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 92
	m.StepsLeft = b
	return 0
o:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	j = e7
	goto p
q:
	e9 = m.G0
	cI = e9 - 16
	m.G0 = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cK = a7 - 39
	switch cK {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto b5
	case 21:
		aU = 62
		goto e
	default:
	}
	if a7 == 123 {
		goto b6
	}
b5:
	aU = 0
e:
	bL = base.B2i32(uint32(c) <= uint32(cJ))
	bM = cK
	h = aU
	P = -214
	l = cI
	I = cJ
	goto r
b6:
	aU = 125
	goto e
b4:
	aU = 41
	goto e
b3:
	aU = 39
	goto e
s:
	if bL != 0 {
		cx = g
		cy = P
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cL = 1
	cM = 8
	cN = *(*int32)(unsafe.Add(a, uint32(k+cM)))
	cO = cN + cM
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	bN = base.B2i32(fc != cL)
	d = cN
	aG = cO
	bb = cL
	aV = fb
	goto t
u:
	if bN != 0 {
		ff = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bc = ff
		goto v
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ac = fe
	aW = bb
	goto A
w:
	m.StepsLeft = b - 1
	fh = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = bc
		p = c
		q = bM
		r = aB
		s = a9
		t = aG
		u = h
		v = bb
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = 0
		goto a
	}
	cQ = fh
	goto x
y:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	cR = fk
	goto z
B:
	fm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bd = base.B2i32(aW == fm)
	goto C
D:
	cS = fn
	goto E
F:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 1) != 0 {
		goto b7
	}
	cU = aW
b8:
	be = cU
	goto G
b7:
	m.StepsLeft = b - 1
	fp = Fn6993(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fq = m.G1
	if fq == cT {
		o = ac
		p = c
		q = bd
		r = aB
		s = a9
		t = aG
		u = h
		v = aW
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = cT
		goto a
	}
	cU = fp
	goto b8
H:
	if ac == h {
		cx = g
		cy = P
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bf = fs
	aH = be + I
	aX = 1
	goto I
J:
	m.StepsLeft = b - 1
	fu = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ac, 4, d)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = ac
		p = c
		q = bf
		r = aB
		s = aH
		t = aG
		u = h
		v = be
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = aX
		E = 2
		goto a
	}
	bO = fu
	goto K
L:
	if bO != 0 {
		goto b9
	}
	if ac != 45 {
		bP = 0
		bQ = aX
		bR = I
		goto j
	}
	bP = 2
	bQ = -1
	bR = aH
j:
	bg = base.B2i32(uint32(aH) < uint32(c))
	L = bR
	bS = 0
	bT = bP
	F = bQ
	goto M
b9:
	bP = 1
	bQ = aX
	bR = I
	goto j
N:
	if bg != 0 {
		cV = 0
		ad = d + 8
		al = d + 12
		am = d + 48
		an = d + 20
		goto O
	}
	dd = ac
	de = bg
	df = aB
	b2 = aH
	dg = c
	dh = bS
	di = aC
	dj = aD
	dk = aE
	dl = bT
	dm = aF
	goto as
Q:
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	bW = base.B2i32(fz != 1)
	Q = aI
	goto R
S:
	if bW != 0 {
		fC = *(*int32)(unsafe.Add(a, uint32(an)))
		bh = fC
		goto T
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	W = fB
	aY = 1
	goto Y
U:
	m.StepsLeft = b - 1
	fE = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = bh
		p = c
		q = bU
		r = bV
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 3
		goto a
	}
	cY = fE
	goto V
W:
	cZ = bV
	goto X
Z:
	fJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = base.B2i32(aY == fJ)
	goto aa
ab:
	c0 = fK
	goto ac
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 4) != 0 {
		goto ca
	}
	c1 = aY
cb:
	bj = c1
	goto ae
ca:
	m.StepsLeft = b - 1
	fM = Fn6993(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = W
		p = c
		q = bi
		r = aY
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 4
		goto a
	}
	c1 = fM
	goto cb
af:
	bX = bj + Q
	if W == h {
		goto cc
	}
	aJ = W - 41
	fP = base.B2i32(4 < uint32(aJ))
	if 4 < uint32(aJ) {
		c5 = fP
		goto k
	}
	fQ = base.B2i32(int32(1)<<(uint(aJ)%32)&21 == 0)
	if int32(1)<<(uint(aJ)%32)&21 == 0 {
		c5 = fQ
		goto k
	}
	c2 = W
	c3 = aJ
cd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bX
	fR = base.B2i32(V == 2)
	if V == 2 {
		goto ce
	}
	c4 = ae
cf:
	G = c2
	dn = fR
	bn = c3
	n = bX
	J = Q
	bo = c4
	ao = ad
	aL = al
	af = am
	K = V
	ag = an
	goto av
k:
	bY = c5
	bk = aJ
	aK = bX
	goto ag
cc:
	c2 = h
	c3 = bj
	goto cd
ce:
	c4 = -215
	goto cf
ah:
	c6 = 0
	if V == c6 {
		da = bY
		bZ = bk
		b0 = ae
		b1 = c6
		goto ap
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = fT
	goto ai
aj:
	m.StepsLeft = b - 1
	fV = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, W, 4, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		o = W
		p = c
		q = bl
		r = bk
		s = aK
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 5
		goto a
	}
	bm = fV
	goto ak
al:
	c8 = ae
	c9 = V
	goto ao
am:
	c7 = ae
	goto an
aq:
	db = base.B2i32(uint32(aK) < uint32(c))
	if uint32(aK) < uint32(c) {
		cW = W
		bU = db
		bV = bZ
		aI = aK
		cX = Q
		ae = b0
		V = b1
		goto P
	}
	dc = db
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b2
	goto au
aw:
	b3 = dn
	goto ax
ay:
	if b3 == 0 {
		goto cg
	}
	bp = 0
	if G == h {
		goto ch
	}
	do = -215
	b4 = G - 43
	switch b4 {
	case 0, 2:
		goto ci
	default:
		aq = G
		ar = c
		as = b4
		O = n
		H = bp
		at = do
		au = ao
		av = aL
		goto c
	}
cg:
	aq = G
	ar = J
	as = bn
	O = n
	H = 0
	at = bo
	au = ao
	av = aL
	goto c
ch:
	aq = G
	ar = J
	as = bn
	O = n
	H = bp
	at = 0
	au = ao
	av = aL
	goto c
ci:
	if !(uint32(c) <= uint32(n)) {
		dp = 1
		dq = d + 8
		f2 = *(*int32)(unsafe.Add(a, uint32(dq)))
		bq = base.B2i32(f2 != dp)
		br = dp
		R = bp
		S = do
		N = dq
		goto az
	}
	aq = G
	ar = J
	as = b4
	O = n
	H = bp
	at = -216
	au = ao
	av = aL
	goto c
aA:
	if bq != 0 {
		f5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bs = f5
		goto aB
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dt = bq
	aZ = br
	ah = f4
	goto aG
aC:
	m.StepsLeft = b - 1
	f7 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		o = G
		p = c
		q = bs
		r = br
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ao
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 6
		goto a
	}
	dr = f7
	goto aD
aE:
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	ds = ga
	goto aF
aH:
	gc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bt = base.B2i32(aZ == gc)
	goto aI
aJ:
	du = gd
	goto aK
aL:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(j == 7) != 0 {
		goto cj
	}
	dv = aZ
ck:
	b5 = dv
	goto aM
cj:
	m.StepsLeft = b - 1
	gf = Fn6993(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = G
		p = c
		q = bt
		r = aZ
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 7
		goto a
	}
	dv = gf
	goto ck
aN:
	dw = b5 + n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dw
	gi = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bu = gi
	aM = dw
	goto aO
aP:
	m.StepsLeft = b - 1
	gk = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, ah, 4, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		o = G
		p = c
		q = bu
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 8
		goto a
	}
	b6 = gk
	goto aQ
aR:
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
		bv = l + 8
		goto aS
	}
	aq = G
	ar = c
	as = aM
	O = aM
	H = R
	at = S
	au = ah
	av = N
	goto c
aT:
	m.StepsLeft = b - 1
	gp = Fn7057(m, bv, c, d)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		o = G
		p = c
		q = bv
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 9
		goto a
	}
	ap = gp
	goto aU
aV:
	if ap < 0 {
		bJ = g
		bK = R
		goto f
	}
	if G == 45 {
		goto cl
	}
	dx = ap
cm:
	*(*int32)(unsafe.Add(a, uint32(g+36))) = dx
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dy = base.B2i32(uint32(b7) < uint32(c))
	if dy == 0 {
		goto cn
	}
	dz = d + 8
	gs = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = 1
	b8 = dA
	bw = base.B2i32(gs != dA)
	ai = b7
	a0 = dz
	goto aW
cl:
	dx = 0 - ap
	goto cm
cn:
	aq = dy
	ar = c
	as = ap
	O = b7
	H = 1
	at = S
	au = ah
	av = N
	goto c
aX:
	if bw != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bx = gv
		goto aY
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a1 = b8
	aN = gu
	goto a3
aZ:
	m.StepsLeft = b - 1
	gx = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = bx
		p = c
		q = bw
		r = ap
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 10
		goto a
	}
	dB = gx
	goto a0
a1:
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	dC = gA
	goto a2
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	by = base.B2i32(gC == a1)
	goto a5
a6:
	dD = gD
	goto a7
a8:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(j == 11) != 0 {
		goto co
	}
	dE = a1
cp:
	b9 = dE
	goto a9
co:
	m.StepsLeft = b - 1
	gF = Fn6993(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		o = a1
		p = c
		q = by
		r = aN
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 11
		goto a
	}
	dE = gF
	goto cp
ba:
	dF = b9 + ai
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dF
	gI = base.B2i32(aN == h)
	if aN == h {
		goto cq
	}
	dG = -215
cr:
	if aN == h {
		goto cs
	}
	dH = c
ct:
	dI = gI
	dJ = dH
	dK = dF
	dL = 1
	dM = dG
	goto bb
cq:
	dG = 0
	goto cr
cs:
	dH = J
	goto ct
bc:
	aw = d + 8
	X = d + 12
	ax = d + 48
	aO = d + 20
	goto bd
bf:
	if Z != 0 {
		goto cu
	}
	dP = 0
	if K == dP {
		ch = c
		ci = Y
		a3 = Y
		bF = O
		cj = bz
		ck = bA
		cl = aP
		aa = H
		cm = Z
		az = dP
		goto g
	}
	gL = base.B2i32(uint32(aP) < uint32(Y))
	if uint32(aP) < uint32(Y) {
		goto cv
	}
	ca = c
	dQ = -215
cw:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = ca
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	dR = 0
	ch = ca
	ci = Y
	a3 = dR
	bF = I
	cj = bz
	ck = bA
	cl = aP
	aa = dQ
	cm = Z
	az = dR
	goto g
cv:
	dS = gL
	T = Y
	dT = 0
	goto bg
cu:
	ca = Y
	dQ = Z
	goto cw
bi:
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cd = base.B2i32(gN != 1)
	goto bj
bk:
	if cd != 0 {
		gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
		bB = gQ
		goto bl
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ak = gP
	a2 = 1
	goto bq
bm:
	m.StepsLeft = b - 1
	gS = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = bB
		p = c
		q = cb
		r = T
		s = O
		t = cc
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 12
		goto a
	}
	dV = gS
	goto bn
bo:
	dW = cc
	goto bp
br:
	gX = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = base.B2i32(a2 == gX)
	goto bs
bt:
	dX = gY
	goto bu
bv:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 13) != 0 {
		goto cx
	}
	dY = a2
cy:
	aQ = dY
	goto bw
cx:
	m.StepsLeft = b - 1
	g0 = Fn6993(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		o = ak
		p = c
		q = bC
		r = T
		s = O
		t = a2
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 13
		goto a
	}
	dY = g0
	goto cy
bx:
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bD = g3
	goto by
bz:
	m.StepsLeft = b - 1
	g5 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, ak, 4, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = ak
		p = c
		q = bD
		r = T
		s = O
		t = aQ
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 14
		goto a
	}
	ce = g5
	goto bA
bB:
	dZ = 0
	d0 = base.B2i32(ce == dZ)
	if d0 == dZ {
		goto cz
	}
	d3 = ak
	d4 = d0
	d5 = aj
	d6 = U
cA:
	d7 = d3
	d8 = d4
	ay = d5
	cg = d6
	goto bC
cz:
	g8 = base.I32_div_u_s(-2147483601-ak, int32(10))
	if uint32(g8) < uint32(aj) {
		bJ = g
		bK = H
		goto f
	}
	cf = aj * 10
	d1 = cf + ak - 48
	bE = aQ + U
	d2 = base.B2i32(uint32(bE) < uint32(T))
	if uint32(bE) < uint32(T) {
		dU = d2
		cb = cf
		cc = aQ
		aj = d1
		U = bE
		goto bh
	}
	d3 = d2
	d4 = cf
	d5 = d1
	d6 = bE
	goto cA
bD:
	if ay < 0 {
		bJ = g
		bK = H
		goto f
	}
	d9 = -215
	ea = base.B2i32(ay == 0)
	if ay == 0 {
		dN = ea
		Y = c
		dO = T
		bz = aQ
		bA = ay
		aP = cg
		Z = d9
		goto be
	}
	eb = ea
	ec = c
	ed = d9
	goto bE
bF:
	ee = eb
	goto bG
bH:
	if aa == 1 {
		goto cB
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = ef
	if aa < ef {
		ab = aa
		goto b
	}
cC:
	cn = base.B2i32(az == 0)
	goto bI
cB:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 1
	goto cC
bJ:
	if cn != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(k+48)))
		ek = *(*int32)(unsafe.Add(a, uint32(hh+68)))
		el = 0
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = el
		a4 = ek
		cp = base.B2i32(ek == el)
		goto bK
	}
	if 0 <= az {
		bG = az
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k+60)))
	eg = hd + az + 1
	if 0 < eg {
		bG = eg
		goto l
	}
	ab = -208
	goto b
l:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if he&32 != 0 {
		goto cD
	}
	ej = aa
cE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bG
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	cv = g
	cw = ej
	goto h
cD:
	co = -208
	hf = *(*int32)(unsafe.Add(a, uint32(k+60)))
	if hf < bG {
		ab = co
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if eh != 0 {
		goto cF
	}
	ei = k + 72
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(bG<<2+ei)))
	if hg == 0 {
		ab = co
		goto b
	}
	ej = co
	goto cE
cF:
	ei = eh
	goto cG
bL:
	if cp != 0 {
		a5 = a4
		a6 = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	cq = l + 4
	cr = l + 8
	goto bM
bN:
	m.StepsLeft = b - 1
	hk = Fn7354(m, a4, cr, cq)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		o = a4
		p = cq
		q = cr
		r = a3
		s = bF
		t = cj
		u = ck
		v = cl
		w = aa
		x = cm
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 15
		goto a
	}
	em = hk
	goto bO
bP:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA == 0 {
		a5 = aA
		a6 = X
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	switch aR {
	case 0:
		a5 = aA
		a6 = aR
		goto d
	case 1:
		en = aA
		eo = aR
		goto bR
	default:
	}
	if aR <= 0 {
		a5 = aA
		a6 = aR
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bH = aR
	bI = hn
	goto bU
bQ:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = a3
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	ab = -217
	goto b
bS:
	ep = ax
	goto bT
bV:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if hr&32 != 0 {
		goto cH
	}
	cu = aa
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ev
	if bH != ev {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	ew = g + 20
	hv = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hv
	cv = ew
	cw = cu
	goto h
cH:
	hs = *(*int32)(unsafe.Add(a, uint32(k+60)))
	cs = bI
	eq = bH
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = -208
	er = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hs < er {
		ab = ct
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if es != 0 {
		goto cM
	}
	et = k + 72
cN:
	ht = *(*int32)(unsafe.Add(a, uint32(er<<2+et)))
	if ht == 0 {
		ab = ct
		goto b
	}
	eu = eq - 1
	if eu != 0 {
		cs = cs + 4
		eq = eu
		goto cL
	}
	cu = ct
	goto cI
cM:
	et = es
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bI
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bH
	ex = cu
	goto bW
cJ:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if hu&8 == 0 {
		goto cO
	}
	goto cK
bX:
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF
	ab = 0
	goto b
bY:
	ey = bK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = 0
	goto b1
b2:
	m.G0 = l + 16
	m.StepsLeft = b
	return ab
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, j6, j7, j8, j9, ka, l, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, aR, bN, c, dI, hK, dJ, al, hL, am, an, hM, dK, kn int32
	var ko, kp, kq, kr, ks, kt, i, ku, kv, hN, hO, bO, aS, d, kw, hP int32
	var kx, bP, bQ, bR, bS, ky, hQ, kz, kA, dL, kB, e, f, dM, hR, kC int32
	var hS, bT, V, W, kD, hT, kE, hU, aT, hV, hW, aU, kF, hX, aV, hY int32
	var hZ, aW, kG, dN, aX, h0, h1, aY, kH, h2, h3, o, p, Q, kI, bU int32
	var dO, kJ, h4, h5, h6, h7, dP, dQ, bV, ao, ap, bW, h8, kK, h9, ia int32
	var bX, dR, aZ, G, bY, kL, ib, dS, bZ, dT, b0, ic, id, ie, dU, dV int32
	var a0, kM, dW, ig, dX, b1, dY, ih, dZ, kN, b2, d0, a1, a2, ii, kO int32
	var b3, X, d1, d2, ij, kP, a3, ik, il, im, d3, d4, d5, d6, d7, d8 int32
	var kQ, b4, b5, d9, b6, ea, eb, ec, ed, kR, kS, in, kT, ee, kU, H int32
	var N, a4, h, aq, ar, as, at, kV, io, ip, ef, eg, eh, ei, kW, iq int32
	var ej, b7, ek, a5, el, em, ir, is, it, iu, en, eo, a6, kX, ep, iv int32
	var eq, b8, er, b9, es, kY, ca, iw, et, a7, a8, ix, kZ, cb, Y, eu int32
	var iy, ev, cc, k0, a9, iz, iA, iB, ew, ex, ey, ez, eA, eB, eC, k1 int32
	var cd, ce, eD, cf, eE, eF, eG, eH, eI, eJ, k2, k3, k4, eK, k5, R int32
	var Z, eL, I, cg, ch, ci, cj, ck, cl, k6, cm, k7, eM, eN, eO, eP int32
	var k8, iC, eQ, cn, eR, ba, eS, eT, iD, iE, iF, iG, eU, eV, bb, k9 int32
	var eW, iH, eX, co, eY, cp, eZ, la, cq, iI, e0, bc, bd, iJ, lb, cr int32
	var aa, e1, iK, e2, cs, lc, be, iL, iM, iN, e3, e4, e5, e6, e7, e8 int32
	var e9, ld, ct, cu, fa, cv, fb, fc, fd, fe, ff, fg, le, lf, lg, fh int32
	var lh, S, ab, fi, q, fj, cw, cx, cy, cz, fk, li, fl, lj, iO, fm int32
	var cA, fn, bf, fo, fp, iP, iQ, iR, iS, fq, fr, bg, lk, fs, iT, ft int32
	var cB, fu, cC, fv, ll, cD, iU, fw, bh, bi, iV, lm, cE, ac, fx, iW int32
	var fy, cF, ln, bj, iX, iY, iZ, fz, fA, fB, fC, fD, fE, fF, lo, cG int32
	var cH, fG, cI, fH, fI, fJ, fK, fL, fM, lp, lq, lr, fN, ls, bk, bl int32
	var cJ, J, cK, bm, bn, bo, bp, cL, lt, i0, i1, i2, i3, i4, au, bq int32
	var i5, i6, ad, i7, i8, i9, ja, fO, lu, fP, fQ, fR, fS, lv, cM, fT int32
	var cN, fU, br, jb, jc, fV, fW, cO, fX, jd, fY, bs, fZ, lw, je, bt int32
	var f0, bu, bv, lx, cP, ae, f1, jf, av, ly, cQ, jg, jh, f2, f3, f4 int32
	var f5, f6, f7, lz, cR, cS, f8, cT, f9, ga, gb, gc, lA, lB, lC, gd int32
	var lD, ge, gf, gg, gh, gi, gj, gk, gl, lE, ji, af, aw, jj, O, gm int32
	var gn, gp, gq, gr, gs, lF, cU, lG, cV, gt, cW, gu, bw, jk, jl, jm int32
	var jn, gv, gw, cX, gx, jo, gy, bx, gz, jp, gA, lH, cY, gB, by, bz int32
	var jq, cZ, ag, gC, jr, bA, c0, c1, js, jt, gD, gE, gF, gG, gH, gI int32
	var gJ, lI, c2, c3, gK, c4, gL, gM, gN, gO, gP, lJ, lK, lL, gQ, lM int32
	var c5, c6, c7, bB, c8, c9, da, db, dc, lN, ju, ah, ax, j, ay, dd int32
	var g, az, aA, aB, aC, P, r, K, lO, lP, lQ, gR, de, gS, jv, df int32
	var jw, jx, jy, gT, jz, gU, jA, gV, lR, gW, dg, jB, jC, jD, jE, gX int32
	var dh, di, gY, jF, jG, jH, jI, jJ, gZ, dj, dk, lS, lT, dl, dm, dn int32
	var lU, lV, lW, g0, lX, ai, aD, g1, lY, jK, do, g2, dp, g3, bC, jL int32
	var jM, jN, g4, g5, dq, g6, jO, g7, bD, jP, g8, lZ, jQ, dr, g9, ha int32
	var bE, bF, ds, aj, hb, jR, bG, dt, jS, jT, hc, hd, he, hf, hg, hh int32
	var l3, du, dv, hi, dw, hj, hk, hl, hm, l4, l5, l6, hn, l7, aE, ak int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO, l8, dx, l9, dy, ma int32
	var mb, mc, md, me, bH, mf, mg, mh, mi, mj, bI, aP, jU, jV, ho, mk int32
	var ml, mm, mn, mo, mp, mq, dz, mr, ms, jW, mt, mu, hp, T, mv, dA int32
	var mw, jX, mx, my, dB, mz, mA, dC, mB, mC, jY, mD, hq, mE, mF, mG int32
	var hr, hs, ht, mH, jZ, mI, mJ, mK, hu, hv, hw, hx, hy, mL, mM, mN int32
	var mO, mP, mQ, bJ, mR, mS, mT, mU, mV, mW, dD, mX, mY, mZ, m0, m1 int32
	var bK, m2, m3, m4, m5, m6, bL, aQ, j0, j1, hz, m7, m8, m9, na, nb int32
	var nc, nd, dE, ne, nf, j2, ng, nh, hA, U, ni, dF, nj, j3, nk, nl int32
	var dG, nm, nn, dH, no, np, j4, nq, hB, nr, ns, nt, hC, hD, hE, nu int32
	var j5, nv, nw, nx, hF, hG, hH, hI, hJ, ny, nz, nA, nB, nC, nD, bM int32
	var nE, nF, nG, nH, L, nI, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, nJ, nK, nL, nM, nN, nO, n, nP, nQ, nR int32
	_, _ = mI, nv
	F = 0
	j6 = m.G1
	if j6 == 2 {
		goto N
	}
	aR = l0
	bN = l1
	c = l2
	dI = F
	hK = F
	dJ = F
	al = F
	hL = F
	am = F
	an = F
	hM = F
	dK = F
O:
	kn = m.G1
	if kn == 2 {
		goto P
	}
	i = F
Q:
	ku = m.G1
	if ku == 0 {
		goto R
	}
	bO = hK
	aS = hL
	d = hM
S:
	kw = m.G1
	if kw == 0 {
		goto T
	}
	bP = aR
	bQ = bN
	bR = dI
	bS = bO
U:
	ky = m.G1
	hQ = 0
	if base.B2i32(ky == hQ)|base.B2i32(i == hQ) != 0 {
		goto V
	}
	dL = bP
W:
	kB = m.G1
	if kB == 0 {
		goto X
	}
	e = dL
	f = bQ
	dM = bR
	hR = bS
Y:
	kC = m.G1
	if kC == 0 {
		goto Z
	}
	bT = hR
	V = dJ
	W = dK
aa:
	kD = m.G1
	if kD == 0 {
		goto ab
	}
	aZ = dM
	G = bT
	bY = aS
ac:
	kL = m.G1
	if kL == 0 {
		goto ad
	}
	b4 = e
	b5 = f
	d9 = aZ
	b6 = G
	ea = al
	eb = bY
	ec = am
	ed = an
ae:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(i == 1) != 0 {
		goto af
	}
	ee = b4
ag:
	kU = m.G1
	if kU == 0 {
		goto ah
	}
	H = ee
	N = b5
	a4 = d9
	h = b6
	aq = ea
	ar = eb
	as = ec
	at = ed
f:
	kV = m.G1
	if kV == 0 {
		goto ai
	}
	ip = a4
	ef = aq
	eg = ar
	eh = as
	ei = at
aj:
	kW = m.G1
	if kW == 0 {
		goto ak
	}
	cd = H
	ce = N
	eD = ip
	cf = h
	eE = V
	eF = ef
	eG = eg
	eH = eh
	eI = ei
	eJ = W
al:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(i == 2) != 0 {
		goto am
	}
	eK = cd
an:
	k5 = m.G1
	if k5 == 0 {
		goto ao
	}
	R = eK
	Z = ce
	eL = eD
	I = cf
	cg = eE
	ch = eF
	ci = eG
	cj = eH
	ck = eI
	cl = eJ
n:
	k6 = m.G1
	if k6 != 0 {
		goto ap
	}
	cm = base.B2i32(6 < I)
aq:
	k7 = m.G1
	if k7 == 0 {
		goto ar
	}
	eM = ch
	eN = ci
	eO = cj
	eP = ck
as:
	k8 = m.G1
	if k8 == 0 {
		goto at
	}
	ct = R
	cu = Z
	fa = cm
	cv = I
	fb = cg
	fc = eM
	fd = eN
	fe = eO
	ff = eP
	fg = cl
au:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
	fh = ct
aw:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	S = fh
	ab = cu
	fi = fa
	q = cv
	fj = fb
	cw = fc
	cx = fd
	cy = fe
	cz = ff
	fk = fg
o:
	li = m.G1
	if li == 0 {
		goto ay
	}
	cG = S
	cH = ab
	fG = fi
	cI = q
	fH = fj
	fI = cw
	fJ = cx
	fK = cy
	fL = cz
	fM = fk
az:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(i == 4) != 0 {
		goto aA
	}
	fN = cG
aB:
	ls = m.G1
	if ls == 0 {
		goto aC
	}
	bk = fN
	bl = cH
	cJ = fG
	J = cI
	cK = fH
	bm = fI
	bn = fJ
	bo = fK
	bp = fL
	cL = fM
g:
	lt = m.G1
	if lt == 0 {
		goto aD
	}
	i2 = cJ
	i3 = cK
	i4 = cL
aE:
	au = bk
	bq = bl
	i5 = i2
	i6 = J
	ad = i3
	i7 = bm
	i8 = bn
	i9 = bo
	ja = bp
	fO = i4
aF:
	lu = m.G1
	if lu == 0 {
		goto aG
	}
	fP = i7
	fQ = i8
	fR = i9
	fS = ja
aH:
	lv = m.G1
	if lv == 0 {
		goto aI
	}
	cR = au
	cS = bq
	f8 = i5
	cT = i6
	f9 = fP
	ga = fQ
	gb = fR
	gc = fS
aJ:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(i == 5) != 0 {
		goto aK
	}
	gd = cR
aL:
	lD = m.G1
	if lD == 0 {
		goto aM
	}
	ge = gd
	gf = cS
	gg = f8
	gh = cT
	gi = f9
	gj = ga
	gk = gb
	gl = gc
p:
	lE = m.G1
	if lE != 0 {
		goto aN
	}
	ji = ad
aO:
	af = ge
	aw = gf
	jj = gg
	O = ji
	gm = ad
	gn = gi
	gp = gj
	gq = gk
	gr = gl
	gs = fO
aP:
	lF = m.G1
	if lF != 0 {
		goto aQ
	}
	cU = base.B2i32(7 < O)
aR:
	lG = m.G1
	if lG == 0 {
		goto aS
	}
	c2 = af
	c3 = aw
	gK = cU
	c4 = O
	gL = gm
	gM = gn
	gN = gp
	gO = gq
	gP = gr
aT:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(i == 6) != 0 {
		goto aU
	}
	gQ = c2
aV:
	lM = m.G1
	if lM == 0 {
		goto aW
	}
	c5 = gQ
	c6 = c3
	c7 = gK
	bB = c4
	c8 = gL
	c9 = gM
	da = gN
	db = gO
	dc = gP
h:
	lN = m.G1
	if lN != 0 {
		goto aX
	}
	ju = bB
aY:
	ah = c5
	ax = c6
	j = c
	ay = c7
	dd = bB
	g = ju
	az = c9
	aA = da
	aB = db
	aC = dc
	P = i
	r = d
	K = gs
i:
	lO = m.G1
	if lO == 0 {
		goto aZ
	}
	dk = dd
a0:
	lS = m.G1
	if lS == 0 {
		goto a1
	}
	dl = ah
	dm = ax
	dn = dk
a2:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(P == 7) != 0 {
		goto a3
	}
	g0 = dl
a4:
	lX = m.G1
	if lX == 0 {
		goto a5
	}
	ai = g0
	aD = dm
	g1 = dn
a6:
	lY = m.G1
	if lY == 0 {
		goto a7
	}
	du = ai
	dv = aD
	hi = ay
	dw = g1
	hj = az
	hk = aA
	hl = aB
	hm = aC
a8:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(P == 8) != 0 {
		goto a9
	}
	hn = du
ba:
	l7 = m.G1
	if l7 == 0 {
		goto bb
	}
	aE = hn
	ak = dv
	aF = j
	aG = hi
	aH = dw
	aI = g
	aJ = hj
	aK = hk
	aL = hl
	aM = hm
	aN = P
	k = r
	aO = K
e:
	l8 = m.G1
	if l8 == 0 {
		goto bc
	}
	dx = aE
bd:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(aN == 9) != 0 {
		goto be
	}
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
bh:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(aN == 10) != 0 {
		goto bi
	}
bj:
	L = k
b:
	nI = m.G1
	if nI == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
N:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 48
	ka = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(l)))
	kc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	kh = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(l)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(l)+36))
	kk = *(*int32)(unsafe.Add(a, uint32(l)+40))
	kl = *(*int32)(unsafe.Add(a, uint32(l)+44))
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = kb
	bN = km
	c = kc
	dI = kd
	hK = ke
	dJ = kf
	al = kg
	hL = kh
	am = kj
	an = ki
	hM = kk
	dK = kl
	goto O
a:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = E
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 4
	nO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = D
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 48
	m.StepsLeft = b
	return
P:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	i = kt
	goto Q
R:
	kv = m.G0
	hN = kv - 32
	m.G0 = hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = hO - 43
	aS = hO
	d = hN
	goto S
T:
	switch bO {
	case 0, 2:
	default:
		e = aR
		f = bN
		dM = dI
		hR = bO
		goto Y
	}
	hP = 1
	kx = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = aR + hP
	bQ = bN - hP
	bR = base.B2i32(aS == 43)
	bS = kx
	goto U
V:
	m.StepsLeft = b - 1
	kz = Fn7119(m, bP, bQ, bS, bR)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		s = bP
		t = bQ
		u = c
		v = bR
		w = bS
		x = dJ
		y = al
		z = aS
		A = am
		B = an
		C = d
		D = dK
		E = 0
		goto a
	}
	dL = kz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	L = d
	goto b
Z:
	hS = 0
	bT = base.B2i32(f <= hS)
	V = hS
	W = 1
	goto aa
ab:
	if bT != 0 {
		ah = e
		ax = f
		j = c
		ay = dM
		dd = bT
		g = V
		az = al
		aA = aS
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	hT = 0
	if e&3 == hT {
		goto q
	}
	if f == 0 {
		goto q
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if kE == 43 {
		goto bm
	}
	hU = 1
	aT = f - hU
	hV = 0
	hW = base.B2i32(aT != hV)
	aU = e + hU
	if aU&3 == hV {
		o = aU
		p = aT
		Q = hW
		goto c
	}
	if aT == 0 {
		o = aU
		p = aT
		Q = hW
		goto c
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kF == 43 {
		ao = aU
		ap = aT
		goto d
	}
	hX = 2
	aV = f - hX
	hY = 0
	hZ = base.B2i32(aV != hY)
	aW = e + hX
	if aW&3 == hY {
		o = aW
		p = aV
		Q = hZ
		goto c
	}
	if aV == 0 {
		o = aW
		p = aV
		Q = hZ
		goto c
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if kG == 43 {
		ao = aW
		ap = aV
		goto d
	}
	dN = 3
	aX = f - dN
	h0 = 0
	h1 = base.B2i32(aX != h0)
	aY = e + dN
	if aY&dN == h0 {
		o = aY
		p = aX
		Q = h1
		goto c
	}
	if aX == 0 {
		o = aY
		p = aX
		Q = h1
		goto c
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if kH == 43 {
		ao = aY
		ap = aX
		goto d
	}
	h2 = 4
	h3 = f - h2
	o = e + h2
	p = h3
	Q = base.B2i32(h3 != 0)
c:
	if Q == 0 {
		goto r
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kI == 43 {
		dQ = o
		bV = p
		goto s
	}
	if uint32(p) < 4 {
		dQ = o
		bV = p
		goto s
	}
	bU = o
	dO = p
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	h4 = kJ ^ 724249387
	h5 = -2139062144
	if (16843008-h4|h4)&h5 != h5 {
		ao = bU
		ap = dO
		goto d
	}
	h6 = 4
	h7 = bU + h6
	dP = dO - h6
	if 3 < uint32(dP) {
		bU = h7
		dO = dP
		goto bn
	}
	dQ = h7
	bV = dP
s:
	if bV == 0 {
		goto r
	}
	ao = dQ
	ap = bV
d:
	bW = ao
	h8 = ap
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if 43 == kK {
		goto bp
	}
	h9 = 1
	ia = h8 - h9
	if ia != 0 {
		bW = bW + h9
		h8 = ia
		goto bo
	}
r:
	bX = 0
bq:
	if bX != 0 {
		goto br
	}
	dR = f
bs:
	aZ = base.B2i32(8 < dR)
	G = dR
	bY = bX
	goto ac
q:
	o = e
	p = f
	Q = base.B2i32(f != hT)
	goto c
bm:
	ao = e
	ap = f
	goto d
bp:
	bX = bW
	goto bq
br:
	dR = bX - e
	goto bs
ad:
	if aZ != 0 {
		H = e
		N = f
		a4 = aZ
		h = G
		aq = al
		ar = bY
		as = am
		at = an
		goto f
	}
	if G == 0 {
		ah = e
		ax = f
		j = c
		ay = aZ
		dd = G
		g = V
		az = al
		aA = bY
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	ib = 118
	dS = 16955260
	bZ = e
	dT = G
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	if uint32(b0-91) < 4294967270 {
		goto bu
	}
	ic = b0 | 32
bv:
	id = base.B2i32(base.I32_extend8_s(ib) != ic)
	if id == 0 {
		goto bw
	}
	b2 = b0
	d0 = dS
	a1 = bZ
	a2 = dT
bx:
	ii = base.B2i32(b2 == 95)
	if ii == 0 {
		goto by
	}
bz:
	b3 = d0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = b3 + 1
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	if 4294967269 < uint32(d1&-33-91) {
		b3 = X
		goto t
	}
	if 4294967285 < uint32(d1-58) {
		b3 = X
		goto t
	}
	d2 = d1 & 255
	ij = base.B2i32(d2 == 95)
	if ij == 0 {
		goto bA
	}
bB:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ik = base.B2i32(a3 == 0)
	if a3 == 0 {
		d4 = ik
		d5 = a3
		d6 = X
		d7 = a1
		d8 = a2
		goto u
	}
	il = 1
	im = a1 + il
	d3 = a2 - il
	if d3 != 0 {
		ib = a3
		dS = X
		bZ = im
		dT = d3
		goto bt
	}
	d4 = ik
	d5 = a3
	d6 = X
	d7 = im
	d8 = d3
u:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = e + G
	b5 = f - G
	d9 = d4
	b6 = kQ | 16
	ea = d5
	eb = d6
	ec = d7
	ed = d8
	goto ae
bu:
	ic = b0
	goto bv
bw:
	ie = id
	dU = dS
	dV = bZ
	a0 = dT
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = base.B2i32(a0 == 1)
	if a0 == 1 {
		d4 = kM
		d5 = ie
		d6 = dU
		d7 = dV
		d8 = a0
		goto u
	}
	dW = 1
	ig = a0 - dW
	dX = dV + dW
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	dY = dU + dW
	ih = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	if uint32(b1-91) < 4294967270 {
		goto bD
	}
	dZ = b1 | 32
bE:
	kN = base.B2i32(ih == dZ)
	if ih == dZ {
		ie = kN
		dU = dY
		dV = dX
		a0 = ig
		goto bC
	}
	b2 = b1
	d0 = dY
	a1 = dX
	a2 = ig
	goto bx
bD:
	dZ = b1
	goto bE
by:
	kO = base.B2i32(b2&255 != 45)
	if b2&255 != 45 {
		H = e
		N = f
		a4 = kO
		h = G
		aq = ii
		ar = d0
		as = a1
		at = a2
		goto f
	}
	goto bz
bA:
	kP = base.B2i32(d2 != 45)
	if d2 != 45 {
		H = e
		N = f
		a4 = kP
		h = G
		aq = ij
		ar = X
		as = a1
		at = a2
		goto f
	}
	goto bB
af:
	m.StepsLeft = b - 1
	kS = Fn7120(m, b4, b5, b6)
	a = m.M
	b = m.StepsLeft
	in = 1
	kT = m.G1
	if kT == in {
		s = b4
		t = b5
		u = c
		v = d9
		w = b6
		x = V
		y = ea
		z = eb
		A = ec
		B = ed
		C = d
		D = W
		E = in
		goto a
	}
	ee = kS
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	L = d
	goto b
ai:
	if 10 < h {
		aE = H
		ak = N
		aF = c
		aG = a4
		aH = h
		aI = V
		aJ = aq
		aK = ar
		aL = as
		aM = at
		aN = i
		k = d
		aO = W
		goto e
	}
	io = base.B2i32(h == 0)
	if h == 0 {
		ah = H
		ax = N
		j = c
		ay = io
		dd = h
		g = V
		az = aq
		aA = ar
		aB = as
		aC = at
		P = i
		r = d
		K = W
		goto i
	}
	ip = io
	ef = 99
	eg = 16955236
	eh = H
	ei = h
	goto aj
ak:
	iq = ef
	ej = eg
	b7 = eh
	ek = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	el = base.I32_extend8_s(iq)
	em = base.B2i32(uint32(a5-91) < 4294967270)
	if uint32(a5-91) < 4294967270 {
		goto bG
	}
	ir = a5 | 32
bH:
	is = base.B2i32(el != ir)
	if is == 0 {
		goto bI
	}
	ca = a5
	iw = el
	et = ej
	a7 = b7
	a8 = ek
bJ:
	ix = base.B2i32(ca == 95)
	if ix == 0 {
		goto bK
	}
bL:
	cb = et
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = cb + 1
	eu = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	iy = eu - 58
	if 4294967269 < uint32(eu&-33-91) {
		cb = Y
		goto v
	}
	if 4294967285 < uint32(iy) {
		cb = Y
		goto v
	}
	ev = eu & 255
	cc = base.B2i32(ev == 95)
	if cc == 0 {
		goto bM
	}
bN:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	iz = base.B2i32(a9 == 0)
	if a9 == 0 {
		ex = iz
		ey = cc
		ez = a9
		eA = Y
		eB = a7
		eC = a8
		goto w
	}
	iA = 1
	iB = a7 + iA
	ew = a8 - iA
	if ew != 0 {
		iq = a9
		ej = Y
		b7 = iB
		ek = ew
		goto bF
	}
	ex = iz
	ey = cc
	ez = a9
	eA = Y
	eB = iB
	eC = ew
w:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = H + h
	ce = N - h
	eD = ex
	cf = k1 | 32
	eE = ey
	eF = ez
	eG = eA
	eH = eB
	eI = eC
	eJ = em
	goto al
bG:
	ir = a5
	goto bH
bI:
	it = is
	iu = el
	en = ej
	eo = b7
	a6 = ek
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = base.B2i32(a6 == 1)
	if a6 == 1 {
		ex = kX
		ey = it
		ez = iu
		eA = en
		eB = eo
		eC = a6
		goto w
	}
	ep = 1
	iv = a6 - ep
	eq = eo + ep
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	er = en + ep
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	if uint32(b8-91) < 4294967270 {
		goto bP
	}
	es = b8 | 32
bQ:
	kY = base.B2i32(b9 == es)
	if b9 == es {
		it = kY
		iu = b9
		en = er
		eo = eq
		a6 = iv
		goto bO
	}
	ca = b8
	iw = b9
	et = er
	a7 = eq
	a8 = iv
	goto bJ
bP:
	es = b8
	goto bQ
bK:
	kZ = base.B2i32(ca&255 != 45)
	if ca&255 != 45 {
		R = H
		Z = N
		eL = kZ
		I = h
		cg = ix
		ch = iw
		ci = et
		cj = a7
		ck = a8
		cl = em
		goto n
	}
	goto bL
bM:
	k0 = base.B2i32(ev != 45)
	if ev != 45 {
		R = H
		Z = N
		eL = k0
		I = h
		cg = cc
		ch = iy
		ci = Y
		cj = a7
		ck = a8
		cl = em
		goto n
	}
	goto bN
am:
	m.StepsLeft = b - 1
	k3 = Fn7120(m, cd, ce, cf)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		s = cd
		t = ce
		u = c
		v = eD
		w = cf
		x = eE
		y = eF
		z = eG
		A = eH
		B = eI
		C = d
		D = eJ
		E = 2
		goto a
	}
	eK = k3
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	L = d
	goto b
ap:
	cm = eL
	goto aq
ar:
	if cm != 0 {
		bk = R
		bl = Z
		cJ = cm
		J = I
		cK = cg
		bm = ch
		bn = ci
		bo = cj
		bp = ck
		cL = cl
		goto g
	}
	eM = 117
	eN = 16955278
	eO = R
	eP = I
	goto as
at:
	iC = eM
	eQ = eN
	cn = eO
	eR = eP
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	eS = base.I32_extend8_s(iC)
	eT = base.B2i32(uint32(ba-91) < 4294967270)
	if uint32(ba-91) < 4294967270 {
		goto bS
	}
	iD = ba | 32
bT:
	iE = base.B2i32(eS != iD)
	if iE == 0 {
		goto bU
	}
	cq = ba
	iI = eS
	e0 = eQ
	bc = cn
	bd = eR
bV:
	iJ = base.B2i32(cq == 95)
	if iJ == 0 {
		goto bW
	}
bX:
	cr = e0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = cr + 1
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	iK = e1 - 58
	if 4294967269 < uint32(e1&-33-91) {
		cr = aa
		goto x
	}
	if 4294967285 < uint32(iK) {
		cr = aa
		goto x
	}
	e2 = e1 & 255
	cs = base.B2i32(e2 == 95)
	if cs == 0 {
		goto bY
	}
bZ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	iL = base.B2i32(be == 0)
	if be == 0 {
		e4 = iL
		e5 = cs
		e6 = be
		e7 = aa
		e8 = bc
		e9 = bd
		goto y
	}
	iM = 1
	iN = bc + iM
	e3 = bd - iM
	if e3 != 0 {
		iC = be
		eQ = aa
		cn = iN
		eR = e3
		goto bR
	}
	e4 = iL
	e5 = cs
	e6 = be
	e7 = aa
	e8 = iN
	e9 = e3
y:
	ld = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = R + I
	cu = Z - I
	fa = e4
	cv = ld | 64
	fb = e5
	fc = e6
	fd = e7
	fe = e8
	ff = e9
	fg = eT
	goto au
bS:
	iD = ba
	goto bT
bU:
	iF = iE
	iG = eS
	eU = eQ
	eV = cn
	bb = eR
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = base.B2i32(bb == 1)
	if bb == 1 {
		e4 = k9
		e5 = iF
		e6 = iG
		e7 = eU
		e8 = eV
		e9 = bb
		goto y
	}
	eW = 1
	iH = bb - eW
	eX = eV + eW
	co = int32(*(*int8)(unsafe.Add(a, uint32(eX))))
	eY = eU + eW
	cp = int32(*(*int8)(unsafe.Add(a, uint32(eY))))
	if uint32(co-91) < 4294967270 {
		goto b1
	}
	eZ = co | 32
b2:
	la = base.B2i32(cp == eZ)
	if cp == eZ {
		iF = la
		iG = cp
		eU = eY
		eV = eX
		bb = iH
		goto b0
	}
	cq = co
	iI = cp
	e0 = eY
	bc = eX
	bd = iH
	goto bV
b1:
	eZ = co
	goto b2
bW:
	lb = base.B2i32(cq&255 != 45)
	if cq&255 != 45 {
		S = R
		ab = Z
		fi = lb
		q = I
		fj = iJ
		cw = iI
		cx = e0
		cy = bc
		cz = bd
		fk = eT
		goto o
	}
	goto bX
bY:
	lc = base.B2i32(e2 != 45)
	if e2 != 45 {
		S = R
		ab = Z
		fi = lc
		q = I
		fj = cs
		cw = iK
		cx = aa
		cy = bc
		cz = bd
		fk = eT
		goto o
	}
	goto bZ
av:
	m.StepsLeft = b - 1
	lf = Fn7120(m, ct, cu, cv)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		s = ct
		t = cu
		u = c
		v = fa
		w = cv
		x = fb
		y = fc
		z = fd
		A = fe
		B = ff
		C = d
		D = fg
		E = 3
		goto a
	}
	fh = lf
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	L = d
	goto b
ay:
	fl = 6
	lj = base.B2i32(q == fl)
	if q == fl {
		au = S
		bq = ab
		i5 = lj
		i6 = q
		ad = fl
		i7 = cw
		i8 = cx
		i9 = cy
		ja = cz
		fO = 1
		goto aF
	}
	iO = 104
	fm = 16955254
	cA = S
	fn = q
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	fo = base.I32_extend8_s(iO)
	fp = base.B2i32(uint32(bf-91) < 4294967270)
	if uint32(bf-91) < 4294967270 {
		goto b4
	}
	iP = bf | 32
b5:
	iQ = base.B2i32(fo != iP)
	if iQ == 0 {
		goto b6
	}
	cD = bf
	iU = fo
	fw = fm
	bh = cA
	bi = fn
b7:
	iV = base.B2i32(cD == 95)
	if iV == 0 {
		goto b8
	}
b9:
	cE = fw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = cE + 1
	fx = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	iW = fx - 58
	if 4294967269 < uint32(fx&-33-91) {
		cE = ac
		goto z
	}
	if 4294967285 < uint32(iW) {
		cE = ac
		goto z
	}
	fy = fx & 255
	cF = base.B2i32(fy == 95)
	if cF == 0 {
		goto ca
	}
cb:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	iX = base.B2i32(bj == 0)
	if bj == 0 {
		fA = iX
		fB = cF
		fC = bj
		fD = ac
		fE = bh
		fF = bi
		goto A
	}
	iY = 1
	iZ = bh + iY
	fz = bi - iY
	if fz != 0 {
		iO = bj
		fm = ac
		cA = iZ
		fn = fz
		goto b3
	}
	fA = iX
	fB = cF
	fC = bj
	fD = ac
	fE = iZ
	fF = fz
A:
	lo = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = S + q
	cH = ab - q
	fG = fA
	cI = lo | 128
	fH = fB
	fI = fC
	fJ = fD
	fK = fE
	fL = fF
	fM = fp
	goto az
b4:
	iP = bf
	goto b5
b6:
	iR = iQ
	iS = fo
	fq = fm
	fr = cA
	bg = fn
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = base.B2i32(bg == 1)
	if bg == 1 {
		fA = lk
		fB = iR
		fC = iS
		fD = fq
		fE = fr
		fF = bg
		goto A
	}
	fs = 1
	iT = bg - fs
	ft = fr + fs
	cB = int32(*(*int8)(unsafe.Add(a, uint32(ft))))
	fu = fq + fs
	cC = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	if uint32(cB-91) < 4294967270 {
		goto cd
	}
	fv = cB | 32
ce:
	ll = base.B2i32(cC == fv)
	if cC == fv {
		iR = ll
		iS = cC
		fq = fu
		fr = ft
		bg = iT
		goto cc
	}
	cD = cB
	iU = cC
	fw = fu
	bh = ft
	bi = iT
	goto b7
cd:
	fv = cB
	goto ce
b8:
	lm = base.B2i32(cD&255 != 45)
	if cD&255 != 45 {
		bk = S
		bl = ab
		cJ = lm
		J = q
		cK = iV
		bm = iU
		bn = fw
		bo = bh
		bp = bi
		cL = fp
		goto g
	}
	goto b9
ca:
	ln = base.B2i32(fy != 45)
	if fy != 45 {
		bk = S
		bl = ab
		cJ = ln
		J = q
		cK = cF
		bm = iW
		bn = ac
		bo = bh
		bp = bi
		cL = fp
		goto g
	}
	goto cb
aA:
	m.StepsLeft = b - 1
	lq = Fn7120(m, cG, cH, cI)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		s = cG
		t = cH
		u = c
		v = fG
		w = cI
		x = fH
		y = fI
		z = fJ
		A = fK
		B = fL
		C = d
		D = fM
		E = 4
		goto a
	}
	fN = lq
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	L = d
	goto b
aD:
	i0 = base.B2i32(J < 7)
	i1 = base.B2i32(8 < J)
	if 8 < J {
		af = bk
		aw = bl
		jj = i1
		O = J
		gm = J
		gn = bm
		gp = bn
		gq = bo
		gr = bp
		gs = i0
		goto aP
	}
	i2 = i1
	i3 = J
	i4 = i0
	goto aE
aG:
	fP = 121
	fQ = 16955269
	fR = au
	fS = ad
	goto aH
aI:
	cM = fP
	fT = fQ
	cN = fR
	fU = fS
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	if uint32(br-91) < 4294967270 {
		goto cg
	}
	jb = br | 32
ch:
	if base.I32_extend8_s(cM) == jb {
		goto ci
	}
	bt = br
	f0 = fT
	bu = cN
	bv = fU
cj:
	if bt != 95 {
		goto ck
	}
cl:
	cP = f0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cP + 1
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	jf = f1 - 58
	if 4294967269 < uint32(f1&-33-91) {
		cP = ae
		goto B
	}
	if 4294967285 < uint32(jf) {
		cP = ae
		goto B
	}
	av = f1 & 255
	if av != 95 {
		goto cm
	}
cn:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cQ == 0 {
		f3 = av
		f4 = cQ
		f5 = ae
		f6 = bu
		f7 = bv
		goto C
	}
	jg = 1
	jh = bu + jg
	f2 = bv - jg
	if f2 != 0 {
		cM = cQ
		fT = ae
		cN = jh
		fU = f2
		goto cf
	}
	f3 = av
	f4 = cQ
	f5 = ae
	f6 = jh
	f7 = f2
C:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = au + ad
	cS = bq - ad
	f8 = f3
	cT = lz | 256
	f9 = f4
	ga = f5
	gb = f6
	gc = f7
	goto aJ
cg:
	jb = br
	goto ch
ci:
	jc = br
	fV = fT
	fW = cN
	cO = fU
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 1 {
		f3 = jc
		f4 = cM
		f5 = fV
		f6 = fW
		f7 = cO
		goto C
	}
	fX = 1
	jd = cO - fX
	fY = fW + fX
	bs = int32(*(*int8)(unsafe.Add(a, uint32(fY))))
	fZ = fV + fX
	lw = int32(*(*int8)(unsafe.Add(a, uint32(fZ))))
	if uint32(bs-91) < 4294967270 {
		goto cp
	}
	je = bs | 32
cq:
	if lw == je {
		jc = bs
		fV = fZ
		fW = fY
		cO = jd
		goto co
	}
	bt = bs
	f0 = fZ
	bu = fY
	bv = jd
	goto cj
cp:
	je = bs
	goto cq
ck:
	lx = base.B2i32(bt&255 != 45)
	if bt&255 != 45 {
		ge = au
		gf = bq
		gg = bt
		gh = lx
		gi = cM
		gj = f0
		gk = bu
		gl = bv
		goto p
	}
	goto cl
cm:
	ly = base.B2i32(av != 45)
	if av != 45 {
		ge = au
		gf = bq
		gg = av
		gh = ly
		gi = jf
		gj = ae
		gk = bu
		gl = bv
		goto p
	}
	goto cn
aK:
	m.StepsLeft = b - 1
	lB = Fn7120(m, cR, cS, cT)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		s = cR
		t = cS
		u = c
		v = f8
		w = cT
		x = ad
		y = f9
		z = ga
		A = gb
		B = gc
		C = d
		D = fO
		E = 5
		goto a
	}
	gd = lB
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	L = d
	goto b
aN:
	ji = gh
	goto aO
aQ:
	cU = jj
	goto aR
aS:
	if cU != 0 {
		c5 = af
		c6 = aw
		c7 = cU
		bB = O
		c8 = gm
		c9 = gn
		da = gp
		db = gq
		dc = gr
		goto h
	}
	cV = 115
	gt = 16955228
	cW = af
	gu = O
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	if uint32(bw-91) < 4294967270 {
		goto cs
	}
	jk = bw | 32
ct:
	jl = base.B2i32(base.I32_extend8_s(cV) != jk)
	if jl == 0 {
		goto cu
	}
	cY = bw
	gB = gt
	by = cW
	bz = gu
cv:
	jq = base.B2i32(cY == 95)
	if base.B2i32(jq == 0)&base.B2i32(cY&255 != 45) != 0 {
		c5 = af
		c6 = aw
		c7 = cY
		bB = O
		c8 = jq
		c9 = cV
		da = gB
		db = by
		dc = bz
		goto h
	}
	cZ = gB
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cZ + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	jr = gC - 58
	if 4294967269 < uint32(gC&-33-91) {
		cZ = ag
		goto D
	}
	if 4294967285 < uint32(jr) {
		cZ = ag
		goto D
	}
	bA = gC & 255
	c0 = base.B2i32(bA == 95)
	if base.B2i32(c0 == 0)&base.B2i32(bA != 45) != 0 {
		c5 = af
		c6 = aw
		c7 = bA
		bB = O
		c8 = c0
		c9 = jr
		da = ag
		db = by
		dc = bz
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c1 == 0 {
		gE = bA
		gF = c0
		gG = c1
		gH = ag
		gI = by
		gJ = bz
		goto E
	}
	js = 1
	jt = by + js
	gD = bz - js
	if gD != 0 {
		cV = c1
		gt = ag
		cW = jt
		gu = gD
		goto cr
	}
	gE = bA
	gF = c0
	gG = c1
	gH = ag
	gI = jt
	gJ = gD
E:
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = af + O
	c3 = aw - O
	gK = gE
	c4 = lI | 512
	gL = gF
	gM = gG
	gN = gH
	gO = gI
	gP = gJ
	goto aT
cs:
	jk = bw
	goto ct
cu:
	jm = bw
	jn = jl
	gv = gt
	gw = cW
	cX = gu
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX == 1 {
		gE = jm
		gF = jn
		gG = cV
		gH = gv
		gI = gw
		gJ = cX
		goto E
	}
	gx = 1
	jo = cX - gx
	gy = gw + gx
	bx = int32(*(*int8)(unsafe.Add(a, uint32(gy))))
	gz = gv + gx
	jp = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	if uint32(bx-91) < 4294967270 {
		goto cx
	}
	gA = bx | 32
cy:
	lH = base.B2i32(jp == gA)
	if jp == gA {
		jm = bx
		jn = lH
		gv = gz
		gw = gy
		cX = jo
		goto cw
	}
	cY = bx
	gB = gz
	by = gy
	bz = jo
	goto cv
cx:
	gA = bx
	goto cy
aU:
	m.StepsLeft = b - 1
	lK = Fn7120(m, c2, c3, c4)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		s = c2
		t = c3
		u = c
		v = gK
		w = c4
		x = gL
		y = gM
		z = gN
		A = gO
		B = gP
		C = d
		D = gs
		E = 6
		goto a
	}
	gQ = lK
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ
	L = d
	goto b
aX:
	ju = c8
	goto aY
aZ:
	lP = 16955285
	if g == 0 {
		goto cz
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	gR = lP
	de = ah
	gS = g
	jv = lQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	if uint32(df-91) < 4294967270 {
		goto cB
	}
	jw = df | 32
cC:
	if base.I32_extend8_s(jv) == jw {
		goto cD
	}
	jC = gR
	jD = de
	jE = gS
	gX = df
cE:
	if gX == 95 {
		goto F
	}
	if gX&255 == 45 {
		goto F
	}
	dj = 0
j:
	dk = base.B2i32(dj == 0)
	goto a0
cz:
	dj = 0
	goto j
cF:
	dj = gZ
	goto j
k:
	goto cF
cB:
	jw = df
	goto cC
cD:
	jx = gR
	jy = de
	gT = gS
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = 1
	if gT == jz {
		gZ = jz
		goto k
	}
	gU = 1
	jA = gT - gU
	gV = jx + gU
	lR = int32(*(*int8)(unsafe.Add(a, uint32(gV))))
	gW = jy + gU
	dg = int32(*(*int8)(unsafe.Add(a, uint32(gW))))
	if uint32(dg-91) < 4294967270 {
		goto cH
	}
	jB = dg | 32
cI:
	if lR == jB {
		jx = gV
		jy = gW
		gT = jA
		goto cG
	}
	jC = gV
	jD = gW
	jE = jA
	gX = dg
	goto cE
cH:
	jB = dg
	goto cI
F:
	dh = jC
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = dh + 1
	gY = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	if 4294967269 < uint32(gY&-33-91) {
		dh = di
		goto G
	}
	if 4294967285 < uint32(gY-58) {
		dh = di
		goto G
	}
	jF = gY & 255
	if jF == 95 {
		goto cJ
	}
	if jF != 45 {
		dj = 0
		goto j
	}
cJ:
	jG = 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if jH == 0 {
		gZ = jG
		goto k
	}
	jI = 1
	jJ = jE - jI
	if jJ != 0 {
		gR = di
		de = jD + jI
		gS = jJ
		jv = jH
		goto cA
	}
	gZ = jG
	goto k
a1:
	if dk != 0 {
		ai = ah
		aD = ax
		g1 = dk
		goto a6
	}
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	dl = ah + g
	dm = ax - g
	dn = lT | 1024
	goto a2
a3:
	m.StepsLeft = b - 1
	lV = Fn7120(m, dl, dm, dn)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		s = dl
		t = dm
		u = j
		v = ay
		w = dn
		x = g
		y = az
		z = aA
		A = aB
		B = aC
		C = r
		D = K
		E = 7
		goto a
	}
	g0 = lV
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	L = r
	goto b
a7:
	jK = 0
	if base.B2i32(g == jK)|base.B2i32(K == jK) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = ay
		aH = g1
		aI = g
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = P
		k = r
		aO = K
		goto e
	}
	do = 105
	g2 = 16955247
	dp = ai
	g3 = g
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	jL = bC | 32
	if uint32(bC-91) < 4294967270 {
		goto cL
	}
	jM = jL
cM:
	if base.I32_extend8_s(do) == jM {
		goto cN
	}
	dr = bC
	g9 = jL
	ha = g2
	bE = dp
	bF = g3
cO:
	if base.B2i32(dr != 95)&base.B2i32(dr&255 != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = dr
		aH = g9
		aI = g
		aJ = do
		aK = ha
		aL = bE
		aM = bF
		aN = P
		k = r
		aO = K
		goto e
	}
	ds = ha
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = ds + 1
	hb = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	jR = hb - 58
	if 4294967269 < uint32(hb&-33-91) {
		ds = aj
		goto H
	}
	if 4294967285 < uint32(jR) {
		ds = aj
		goto H
	}
	bG = hb & 255
	if base.B2i32(bG != 95)&base.B2i32(bG != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = bG
		aH = g9
		aI = g
		aJ = jR
		aK = aj
		aL = bE
		aM = bF
		aN = P
		k = r
		aO = K
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dt == 0 {
		hd = bG
		he = dt
		hf = aj
		hg = bE
		hh = bF
		goto I
	}
	jS = 1
	jT = bE + jS
	hc = bF - jS
	if hc != 0 {
		do = dt
		g2 = aj
		dp = jT
		g3 = hc
		goto cK
	}
	hd = bG
	he = dt
	hf = aj
	hg = jT
	hh = hc
I:
	l3 = *(*int32)(unsafe.Add(a, uint32(j)))
	du = ai + g
	dv = aD - g
	hi = hd
	dw = l3 | 2048
	hj = he
	hk = hf
	hl = hg
	hm = hh
	goto a8
cL:
	jM = bC
	goto cM
cN:
	jN = bC
	g4 = g2
	g5 = dp
	dq = g3
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 1 {
		hd = jN
		he = do
		hf = g4
		hg = g5
		hh = dq
		goto I
	}
	g6 = 1
	jO = dq - g6
	g7 = g5 + g6
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g7))))
	jP = bD | 32
	g8 = g4 + g6
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(g8))))
	if uint32(bD-91) < 4294967270 {
		goto cQ
	}
	jQ = jP
cR:
	if lZ == jQ {
		jN = bD
		g4 = g8
		g5 = g7
		dq = jO
		goto cP
	}
	dr = bD
	g9 = jP
	ha = g8
	bE = g7
	bF = jO
	goto cO
cQ:
	jQ = bD
	goto cR
a9:
	m.StepsLeft = b - 1
	l5 = Fn7120(m, du, dv, dw)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		s = du
		t = dv
		u = j
		v = hi
		w = dw
		x = g
		y = hj
		z = hk
		A = hl
		B = hm
		C = r
		D = K
		E = 8
		goto a
	}
	hn = l5
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(j))) = hn
	L = r
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	dx = k + 16
	goto bd
be:
	dy = 0
	ma = m.G1
	if ma == 2 {
		goto cS
	}
	bI = 16955343
	aP = dx
	jU = dy
	jV = dy
	ho = dy
cT:
	mk = m.G1
	if mk == 2 {
		goto cU
	}
	dz = dy
cV:
	mr = m.G1
	if mr == 0 {
		goto cW
	}
	hp = jU
	T = jV
cX:
	mv = m.G1
	if mv == 0 {
		goto cY
	}
	dA = hp
cZ:
	mw = m.G1
	jX = 0
	if base.B2i32(mw == jX)|base.B2i32(dz == jX) != 0 {
		goto c0
	}
	dB = dA
c1:
	mz = m.G1
	if mz == 0 {
		goto c2
	}
	dC = ho
c3:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(dz == 1) != 0 {
		goto c4
	}
	hq = aP
c5:
	mE = m.G1
	if mE == 0 {
		goto c6
	}
	hr = bI
	hs = hq
	ht = dB
c7:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(dz == 2) != 0 {
		goto c8
	}
J:
	mK = m.G1
	if mK == 0 {
		goto c9
	}
K:
	mU = m.G1
	if mU == 1 {
		s = dx
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 9
		goto a
	}
	goto bf
cS:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 20
	me = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(bH)))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	mj = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = mf
	aP = mj
	jU = mg
	jV = mh
	ho = mi
	goto cT
l:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = hy
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hu
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = hx
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 20
	goto K
cU:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	dz = mq
	goto cV
cW:
	ms = m.G0
	jW = ms - 16
	m.G0 = jW
	m.StepsLeft = b - 1
	mt = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	hp = base.B2i32(mu == 2)
	T = jW
	goto cX
cY:
	if hp != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP
	dA = T + 8
	goto cZ
c0:
	m.StepsLeft = b - 1
	mx = Fn8720(m, dA)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		hu = bI
		hv = aP
		hw = dA
		hx = ho
		hy = 0
		goto l
	}
	dB = mx
	goto c1
c2:
	mA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = mA
	goto c3
c4:
	m.StepsLeft = b - 1
	mC = Fn3894(m, 0, dB, dC, bI, aP)
	a = m.M
	b = m.StepsLeft
	jY = 1
	mD = m.G1
	if mD == jY {
		hu = bI
		hv = aP
		hw = dB
		hx = dC
		hy = jY
		goto l
	}
	hq = mC
	goto c5
c6:
	mF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hq
	mG = *(*int32)(unsafe.Add(a, _consts[1]))
	hr = mF
	hs = mG
	ht = T + 12
	goto c7
c8:
	jZ = 1
	m.StepsLeft = b - 1
	mI = Fn8603(m, hr, hs, jZ, ht)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == jZ {
		hu = hr
		hv = hs
		hw = ht
		hx = dC
		hy = 2
		goto l
	}
	goto J
c9:
	m.G0 = T + 16
	goto K
bg:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 18071744
	*(*int32)(unsafe.Add(a, uint32(k))) = 66
	goto bh
bi:
	dD = 0
	mX = m.G1
	if mX == 2 {
		goto da
	}
	bL = 16953968
	aQ = k
	j0 = dD
	j1 = dD
	hz = dD
db:
	m7 = m.G1
	if m7 == 2 {
		goto dc
	}
	dE = dD
dd:
	ne = m.G1
	if ne == 0 {
		goto de
	}
	hA = j0
	U = j1
df:
	ni = m.G1
	if ni == 0 {
		goto dg
	}
	dF = hA
dh:
	nj = m.G1
	j3 = 0
	if base.B2i32(nj == j3)|base.B2i32(dE == j3) != 0 {
		goto di
	}
	dG = dF
dj:
	nm = m.G1
	if nm == 0 {
		goto dk
	}
	dH = hz
dl:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(dE == 1) != 0 {
		goto dm
	}
	hB = aQ
dn:
	nr = m.G1
	if nr == 0 {
		goto do
	}
	hC = bL
	hD = hB
	hE = dG
dp:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(dE == 2) != 0 {
		goto dq
	}
L:
	nx = m.G1
	if nx == 0 {
		goto dr
	}
M:
	nH = m.G1
	if nH == 1 {
		s = dx
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 10
		goto a
	}
	goto bj
da:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 20
	m1 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = m2
	aQ = m6
	j0 = m3
	j1 = m4
	hz = m5
	goto db
m:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = hJ
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = hI
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	goto M
dc:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	dE = nd
	goto dd
de:
	nf = m.G0
	j2 = nf - 16
	m.G0 = j2
	m.StepsLeft = b - 1
	ng = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	hA = base.B2i32(nh == 2)
	U = j2
	goto df
dg:
	if hA != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aQ
	dF = U + 8
	goto dh
di:
	m.StepsLeft = b - 1
	nk = Fn8720(m, dF)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		hF = bL
		hG = aQ
		hH = dF
		hI = hz
		hJ = 0
		goto m
	}
	dG = nk
	goto dj
dk:
	nn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dH = nn
	goto dl
dm:
	m.StepsLeft = b - 1
	np = Fn3894(m, 0, dG, dH, bL, aQ)
	a = m.M
	b = m.StepsLeft
	j4 = 1
	nq = m.G1
	if nq == j4 {
		hF = bL
		hG = aQ
		hH = dG
		hI = dH
		hJ = j4
		goto m
	}
	hB = np
	goto dn
do:
	ns = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = hB
	nt = *(*int32)(unsafe.Add(a, _consts[1]))
	hC = ns
	hD = nt
	hE = U + 12
	goto dp
dq:
	j5 = 1
	m.StepsLeft = b - 1
	nv = Fn8603(m, hC, hD, j5, hE)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == j5 {
		hF = hC
		hG = hD
		hH = hE
		hI = dH
		hJ = 2
		goto m
	}
	goto L
dr:
	m.G0 = U + 16
	goto M
bk:
	m.G0 = L + 32
	goto bl
}
func Fn8107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, jR, jS, jT, jU, jV, Z, jW, jX, jY, jZ, j0, j1, j2, j3, f int32
	var e, fK, fL, fM, fN, fO, fP, j4, j5, j6, j7, j8, j9, ka, h, kb int32
	var kc, T, fQ, kd, ke, da, bP, bQ, d, bk, g, u, kf, fR, kg, kh int32
	var ki, bl, bR, kj, kk, fS, kl, db, km, kn, bS, bT, ko, kp, kq, kr int32
	var ks, kt, bU, ku, kv, kw, kx, bV, dc, dd, de, ky, kz, kA, kB, kC int32
	var kD, kE, kF, fT, fU, kG, kH, fV, kI, kJ, kK, kL, kM, kN, kO, bW int32
	var kP, kQ, kR, fW, kS, E, kT, bm, kU, bX, kV, fX, kW, fY, bn, N int32
	var kX, fZ, bY, kY, f0, kZ, k0, k1, k2, k3, df, k4, k5, k6, aN, dg int32
	var f1, k7, k8, k9, la, lb, lc, ld, dh, le, lf, bZ, b0, b1, lg, f2 int32
	var f3, lh, li, b2, lj, lk, ll, f4, lm, ln, di, lo, f5, lp, lq, f6 int32
	var f7, lr, ls, lt, lu, lv, lw, dj, lx, ly, lz, f8, lA, b3, lB, lC int32
	var lD, lE, lF, lG, lH, lI, b4, lJ, lK, lL, lM, lN, lO, lP, lQ, f9 int32
	var ga, gb, lR, lS, gc, lT, lU, lV, lW, lX, lY, gd, lZ, l2, l3, l4 int32
	var l5, ge, l6, F, l7, l8, gf, gg, l9, gh, gi, gj, b5, ma, dk, b6 int32
	var dl, gk, gl, aZ, a0, aa, mb, dm, mc, md, me, mf, mg, b7, mh, mi int32
	var mj, mk, b8, dn, do, dp, ml, mm, mn, mo, mp, mq, mr, ms, gm, gn int32
	var mt, mu, gp, mv, mw, mx, my, mz, mA, mB, b9, mC, mD, mE, gq, mF int32
	var ca, mG, mH, mI, mJ, mK, mL, mM, mN, cb, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, gr, gs, gt, mW, mX, gu, mY, mZ, m0, m1, m2, m3, gv, m4 int32
	var m5, m6, m7, m8, gw, m9, O, na, nb, gx, nc, nd, aw, gy, gz, bo int32
	var dq, ne, gA, gB, nf, gC, bp, bq, ng, nh, ni, gD, nj, cc, nk, gE int32
	var gF, dr, nl, gG, nm, nn, no, np, nq, ds, nr, gH, ns, nt, nu, nv int32
	var nw, nx, ny, gI, nz, gJ, nA, cd, nB, gK, gL, nC, nD, ab, nE, gM int32
	var gN, gO, nF, gP, nG, nH, nI, nJ, nK, nL, nM, dt, nN, nO, nP, du int32
	var nQ, dv, nR, gQ, nS, gR, aO, nT, ce, nU, dw, gS, cf, cg, gT, gU int32
	var gV, gW, gX, dx, dy, dz, nV, dA, nW, nX, nY, nZ, n0, ch, n1, n2 int32
	var n3, n4, P, ax, gY, gZ, n5, n6, n7, n8, n9, oa, ob, br, oc, od int32
	var dB, ci, cj, oe, g0, g1, g2, dC, of, g3, og, oh, dD, oi, U, ck int32
	var oj, bs, ok, ol, cl, om, dE, on, oo, dF, op, aP, oq, or, os, dG int32
	var ot, ou, ov, g4, dH, ow, cm, cn, co, cp, ox, oy, oz, oA, oB, oC int32
	var cq, oD, oE, oF, g5, oG, g6, g7, V, bt, Q, oH, dI, oI, oJ, g8 int32
	var oK, oL, C, g9, ha, oM, hb, hc, hd, dJ, G, oN, dK, oO, oP, oQ int32
	var oR, oS, dL, oT, oU, oV, cr, a1, he, oW, oX, oY, oZ, o0, o1, o2 int32
	var hf, o3, o4, hg, a2, o5, hh, o6, o7, ay, o8, hi, hj, o9, pa, dM int32
	var hk, cs, dN, bu, dO, hl, hm, pb, dP, pc, hn, dQ, pd, pe, pf, pg int32
	var ph, pi, dR, pj, pk, pl, ho, pm, ct, pn, po, cu, pp, bv, pq, pr int32
	var ps, pt, pu, ac, pv, pw, px, py, pz, pA, pB, pC, pD, bw, dS, dT int32
	var dU, dV, dW, hp, dX, dY, pE, pF, pG, pH, pI, pJ, pK, dZ, pL, pM int32
	var d0, az, pN, hq, pO, pP, d1, pQ, hr, hs, aQ, ht, d2, d3, d4, pR int32
	var pS, d5, d6, d7, cv, d8, d9, pT, pU, hu, pV, hv, pW, hw, hx, hy int32
	var hz, pX, pY, pZ, p0, p1, p2, ad, p3, p4, p5, hA, p6, a3, p7, aR int32
	var hB, p8, hC, ae, W, af, p9, a4, bx, a5, qa, hD, qb, hE, ea, hF int32
	var hG, qc, qd, hH, cw, y, R, S, qe, hI, hJ, cx, qf, hK, hL, hM int32
	var eb, qg, ec, qh, qi, qj, qk, ql, ed, qm, qn, qo, cy, a6, hN, qp int32
	var qq, qr, qs, qt, qu, qv, hO, qw, qx, hP, a7, qy, hQ, qz, qA, aA int32
	var qB, hR, hS, qC, qD, ee, hT, cz, ef, by, eg, hU, hV, qE, eh, qF int32
	var hW, ei, qG, qH, qI, qJ, qK, qL, ej, qM, qN, qO, hX, qP, cA, qQ int32
	var qR, cB, qS, bz, qT, qU, qV, qW, qX, ag, qY, qZ, q0, q1, q2, q3 int32
	var q4, q5, q6, bA, ek, el, em, en, eo, hY, ep, eq, q7, q8, q9, ra int32
	var rb, rc, rd, er, re, rf, es, aB, rg, hZ, rh, ri, et, rj, h0, h1 int32
	var aS, h2, eu, ev, ew, rk, rl, ex, ey, ez, cC, eA, eB, rm, rn, h3 int32
	var ro, h4, rp, h5, h6, h7, h8, rq, rr, rs, rt, ru, rv, ah, rw, rx int32
	var ry, h9, rz, a8, rA, aT, ia, rB, ib, ai, aj, rC, ic, w, aC, D int32
	var rD, rE, id, ie, ig, eC, rF, eD, rG, rH, rI, rJ, rK, eE, rL, rM int32
	var rN, cD, a9, ih, rO, rP, rQ, rR, rS, rT, rU, ii, rV, rW, ij, ba int32
	var rX, ik, rY, rZ, aD, r0, il, im, r1, r2, eF, in, cE, eG, bB, eH int32
	var io, ip, r3, eI, r4, iq, eJ, r5, r6, r7, r8, r9, sa, eK, sb, sc int32
	var sd, ir, se, cF, sf, sg, cG, sh, bC, si, sj, sk, sl, sm, ak, sn int32
	var so, sp, sq, sr, ss, st, su, sv, bD, eL, eM, eN, eO, eP, is, eQ int32
	var eR, sw, sx, sy, sz, sA, sB, sC, eS, sD, sE, eT, aE, sF, it, sG int32
	var sH, eU, sI, iu, iv, aU, iw, eV, eW, eX, sJ, sK, eY, eZ, e0, cH int32
	var e1, e2, sL, sM, ix, sN, iy, sO, iz, iA, iB, iC, sP, sQ, sR, sS int32
	var sT, sU, al, sV, sW, sX, iD, sY, bb, sZ, aV, iE, s0, iF, am, X int32
	var an, ao, s1, v, x, K, L, c, H, t, z, s2, cI, cJ, s3, s4 int32
	var s5, cK, cL, ap, s6, s7, s8, iG, cM, I, s9, e3, ta, tb, tc, iH int32
	var td, aF, iI, iJ, cN, J, te, iK, iL, iM, e4, tf, e5, tg, th, ti int32
	var tj, tk, e6, tl, tm, tn, cO, bc, iN, to, tp, tq, tr, ts, tt, tu int32
	var iO, tv, tw, iP, bd, tx, iQ, ty, tz, aG, tA, iR, iS, tB, tC, e7 int32
	var iT, cP, e8, bE, e9, iU, iV, tD, fa, tE, iW, fb, tF, tG, tH, tI int32
	var tJ, tK, fc, tL, tM, tN, iX, tO, cQ, tP, tQ, cR, tR, bF, tS, tT int32
	var tU, tV, tW, aq, tX, tY, tZ, t0, t1, t2, t3, t4, t5, bG, fd, fe int32
	var ff, fg, fh, iY, fi, fj, t6, t7, t8, t9, ua, ub, uc, fk, ud, ue int32
	var fl, aH, uf, iZ, ug, uh, fm, ui, i0, i1, aW, i2, fn, fo, fp, uj int32
	var uk, fq, fr, fs, cS, ft, fu, ul, um, i3, un, i4, uo, i5, i6, i7 int32
	var i8, up, uq, ur, us, ut, uu, ar, uv, uw, ux, i9, uy, be, uz, ja int32
	var uA, jb, fv, jc, bH, uB, bf, bg, uC, cT, cU, uD, uE, uF, jd, je int32
	var uG, jf, cV, aI, uH, uI, fw, fx, uJ, uK, bI, uL, uM, uN, bJ, uO int32
	var jg, uP, uQ, uR, fy, uS, cW, uT, fz, fA, cX, uU, uV, uW, uX, uY int32
	var uZ, cY, u0, u1, u2, u3, cZ, fB, fC, fD, u4, u5, u6, u7, u8, u9 int32
	var va, vb, jh, ji, vc, vd, jj, ve, vf, vg, vh, vi, vj, vk, c0, vl int32
	var vm, vn, jk, vo, fE, vp, vq, jl, jm, vr, jn, jo, vs, i, j, k int32
	var l, n, o, p, q, r, vt, vu, vv, vw, vx, vy, as, vz, vA, vB int32
	var vC, jp, jq, jr, B, js, c1, c2, bK, vD, vE, aX, jt, ju, aJ, fF int64
	var Y, bL, c3, jv, c4, jw, at, jx, bh, jy, au, bM, c5, jz, c6, jA int64
	var aK, aY, bN, c7, jB, c8, jC, av, jD, A, vF, jE, jF, aL, jG, jH int64
	var c9, fG, jI, jJ, fH, jK, jL, fI, bO, jM, jN, bi, vG, jO, fJ, jP int64
	var jQ, bj, s int64
	aM = 0
	jR = m.G1
	if jR == 2 {
		goto Z
	}
	f = l0
	e = l1
	fK = aM
	fL = aM
	fM = aM
	fN = aM
	fO = aM
	fP = aM
	jp = 0
aa:
	j4 = m.G1
	if j4 == 2 {
		goto ab
	}
	h = aM
ac:
	kb = m.G1
	if kb == 0 {
		goto ad
	}
	bP = fK
	bQ = fL
	d = fM
	bk = fN
	g = fO
	u = fP
	B = jp
ae:
	kf = m.G1
	fR = 0
	if base.B2i32(kf == fR)|base.B2i32(h == fR) != 0 {
		goto af
	}
ag:
	kh = m.G1
	if kh == 0 {
		goto ah
	}
	bl = bP
	bR = bQ
ai:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(h == 1) != 0 {
		goto aj
	}
	db = bR
ak:
	km = m.G1
	if km == 0 {
		goto al
	}
	bS = db
	bT = bk
am:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(h == 2) != 0 {
		goto an
	}
	E = bS
ao:
	kT = m.G1
	if kT != 0 {
		goto ap
	}
	bm = base.B2i32(E == 10)
aq:
	kU = m.G1
	if kU == 0 {
		goto ar
	}
	bX = bl
as:
	kV = m.G1
	if kV == 0 {
		goto at
	}
	bn = bX
	N = bm
au:
	kX = m.G1
	if kX == 0 {
		goto av
	}
	bY = bn
aw:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(h == 3) != 0 {
		goto ax
	}
	b3 = E
ay:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(h == 4) != 0 {
		goto az
	}
	F = b3
aA:
	l7 = m.G1
	if l7 == 0 {
		goto aB
	}
	gj = bY
	b5 = F
aC:
	ma = m.G1
	if ma == 0 {
		goto aD
	}
	gk = gj
	gl = N
aE:
	aZ = gk
	a0 = b5
	aa = gl
j:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(h == 5) != 0 {
		goto aF
	}
	ca = a0
aG:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(h == 6) != 0 {
		goto aH
	}
	O = ca
aI:
	na = m.G1
	if na == 0 {
		goto aJ
	}
	gz = aZ
	bo = O
	dq = aa
aK:
	ne = m.G1
	if ne == 0 {
		goto aL
	}
	bp = gz
	bq = dq
aM:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(h == 7) != 0 {
		goto aN
	}
	gD = bo
aO:
	nj = m.G1
	if nj == 0 {
		goto aP
	}
	cc = gD
	c1 = B
aQ:
	nk = m.G1
	if nk == 0 {
		goto aR
	}
	dr = cc
	bK = c1
aS:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(h == 8) != 0 {
		goto aT
	}
	dv = dr
aU:
	nR = m.G1
	if nR == 0 {
		aO = dv
		Y = bK
		goto t
	}
	gQ = dv
	fF = bK
aV:
	nS = m.G1
	if nS != 0 {
		goto aW
	}
	gR = base.I32_wrap_i64(fF)
aX:
	aO = gR
	Y = fF
t:
	nT = m.G1
	if nT != 0 {
		goto aY
	}
	ce = base.B2i32(aO&1 == 0)
aZ:
	nU = m.G1
	if nU == 0 {
		goto a0
	}
	dx = ce
	dy = bq
	dz = u
a1:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(h == 9) != 0 {
		goto a2
	}
	g6 = aO
a3:
	g7 = dx
	V = dy
	bt = dz
	Q = g6
a4:
	oH = m.G1
	if oH != 0 {
		goto a5
	}
	dI = base.B2i32(Q == 0)
a6:
	oI = m.G1
	if oI == 0 {
		goto a7
	}
	dJ = dI
	G = Q
a8:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(h == 10) != 0 {
		goto a9
	}
	ct = dJ
ba:
	pn = m.G1
	if pn == 0 {
		goto bb
	}
	cu = ct
	bL = Y
bc:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(h == 11) != 0 {
		goto bd
	}
	a3 = cu
be:
	p7 = m.G1
	if p7 == 0 {
		goto bf
	}
	ae = a3
	W = G
	af = V
	at = bL
c:
	p9 = m.G1
	if p9 != 0 {
		goto bg
	}
	jx = base.I64_extend_i32_u(W)
bh:
	a4 = ae
	bx = W
	a5 = af
	bh = jx
g:
	qa = m.G1
	if qa == 0 {
		goto bi
	}
	hE = a4
	ea = bx
	hF = a5
	hG = bt
	jy = bh
bj:
	qc = m.G1
	if qc == 0 {
		goto bk
	}
	hH = ea
bl:
	cw = hE
	y = hH
	R = hF
	S = hG
	au = jy
k:
	qe = m.G1
	if qe == 0 {
		goto bm
	}
	cx = cw
bn:
	qf = m.G1
	if qf == 0 {
		goto bo
	}
	eb = cx
bp:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(h == 12) != 0 {
		goto bq
	}
	cA = eb
br:
	qQ = m.G1
	if qQ == 0 {
		goto bs
	}
	cB = cA
	bM = au
bt:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(h == 13) != 0 {
		goto bu
	}
	a8 = cB
bv:
	rA = m.G1
	if rA == 0 {
		goto bw
	}
	ai = a8
	aj = R
	aK = bM
e:
	rC = m.G1
	if rC == 0 {
		goto bx
	}
	ic = ai
	w = y
	aC = aj
	D = S
	aY = aK
by:
	rD = m.G1
	if rD == 0 {
		goto bz
	}
	eC = ic
bA:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(h == 14) != 0 {
		goto bB
	}
	cF = eC
bC:
	sf = m.G1
	if sf == 0 {
		goto bD
	}
	cG = cF
	bN = aY
bE:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(h == 15) != 0 {
		goto bF
	}
	bb = cG
bG:
	sZ = m.G1
	if sZ == 0 {
		goto bH
	}
	am = bb
	X = w
	an = aC
	ao = D
	av = bN
d:
	s1 = m.G1
	if s1 != 0 {
		goto bI
	}
	jD = base.I64_extend_i32_u(X)
bJ:
	v = f
	x = e
	K = am
	L = X
	c = d
	H = an
	t = g
	z = ao
	A = jD
b:
	s2 = m.G1
	if s2 == 0 {
		goto bK
	}
	cI = K
	cJ = L
bL:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(h == 16) != 0 {
		goto bM
	}
bN:
	s5 = m.G1
	if s5 == 0 {
		goto bO
	}
	cK = cI
	cL = cJ
	ap = H
bP:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(h == 17) != 0 {
		goto bQ
	}
bR:
	s8 = m.G1
	if s8 == 0 {
		goto bS
	}
	cM = cK
	I = cL
	aL = A
bT:
	s9 = m.G1
	if s9 == 0 {
		goto bU
	}
	e3 = cM
bV:
	ta = m.G1
	if ta == 0 {
		goto bW
	}
	cN = e3
	J = I
bX:
	te = m.G1
	if te == 0 {
		goto bY
	}
	e4 = cN
bZ:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(h == 18) != 0 {
		goto b0
	}
	cQ = e4
b1:
	tP = m.G1
	if tP == 0 {
		goto b2
	}
	cR = cQ
	c9 = aL
b3:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(h == 19) != 0 {
		goto b4
	}
	be = cR
b5:
	uz = m.G1
	if uz == 0 {
		goto b6
	}
	bH = be
	bO = c9
h:
	uB = m.G1
	if uB == 0 {
		goto b7
	}
	jN = bO
b8:
	bf = bH
	bg = J
	bi = jN
f:
	uC = m.G1
	if uC == 0 {
		goto b9
	}
	cT = bf
	cU = bg
	fJ = bi
ca:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(h == 20) != 0 {
		goto cb
	}
cc:
	uF = m.G1
	if uF == 0 {
		goto cd
	}
	jQ = fJ
ce:
	jd = cT
	je = cU
	bj = jQ
cf:
	uG = m.G1
	if uG == 0 {
		goto cg
	}
	cV = jd
	aI = je
ch:
	uH = m.G1
	if uH == 0 {
		goto ci
	}
	fx = cV
cj:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(h == 21) != 0 {
		goto ck
	}
cl:
	bI = fx
l:
	uL = m.G1
	if uL == 0 {
		goto cm
	}
	bJ = x
cn:
	uO = m.G1
	if bJ != 0 {
		goto co
	}
	jg = 1
cp:
	if jg != 0 {
		goto cq
	}
	cW = bJ
cr:
	uT = m.G1
	if uT == 0 {
		goto cs
	}
	fz = bI
	fA = aI
	cX = t
ct:
	uU = m.G1
	if base.B2i32(uU == 0)|base.B2i32(h == 23) != 0 {
		goto cu
	}
	fE = cW
cv:
	vp = m.G1
	if vp == 0 {
		goto cw
	}
cx:
	jn = fz
	jo = c
cy:
	vs = m.G1
	if vs == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 40
	jV = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(Z)))
	jX = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	vC = *(*int64)(unsafe.Add(a, uint32(Z)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	j1 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	j2 = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	j3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = jW
	e = j3
	fK = jX
	fL = jY
	fM = jZ
	fN = j0
	fO = j1
	fP = j2
	jp = vC
	goto aa
a:
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = r
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 4
	vy = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(as))) = i
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(as)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = q
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 40
	m.StepsLeft = b
	return 0
ab:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	h = ka
	goto ac
ad:
	kc = m.G0
	T = kc - 128
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = e
	fQ = e + 20
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if kd&1 == 0 {
		goto cA
	}
	da = fQ
cB:
	jq = 2000000001
	*(*int64)(unsafe.Add(a, uint32(T)+80)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(T)+56)) = jr
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = jq
	bP = T + 48
	bQ = T + 56
	d = T
	bk = T + 96
	g = da
	u = T + 88
	B = jr
	goto ae
cA:
	ke = *(*int32)(unsafe.Add(a, uint32(fQ)))
	da = ke
	goto cB
af:
	m.StepsLeft = b - 1
	Fn8114(m, bQ, bP, bk, u)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		i = f
		j = e
		k = bP
		l = bQ
		n = d
		o = bk
		p = g
		q = u
		s = B
		r = 0
		goto a
	}
	goto ag
ah:
	ki = *(*int32)(unsafe.Add(a, _consts[71]))
	bl = 0
	bR = ki
	goto ai
aj:
	m.StepsLeft = b - 1
	kk = Fn8115(m, bR, e)
	a = m.M
	b = m.StepsLeft
	fS = 1
	kl = m.G1
	if kl == fS {
		i = f
		j = e
		k = bl
		l = bR
		n = d
		o = bk
		p = g
		q = u
		s = B
		r = fS
		goto a
	}
	db = kk
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = db
	kn = *(*int32)(unsafe.Add(a, _consts[72]))
	bS = kn
	bT = d + 104
	goto am
an:
	kp = m.G1
	if kp == 2 {
		goto cC
	}
	bV = f
	dc = bS
	dd = 1
	de = bT
cD:
	ky = m.G1
	kz = m.G1
	if kz == 2 {
		goto cE
	}
	fT = 0
cF:
	if base.B2i32(ky == 0)|base.B2i32(fT == 0) != 0 {
		goto cG
	}
	fV = bV
cH:
	kI = m.G1
	if kI == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kS = m.G1
	if kS == 1 {
		i = f
		j = e
		k = bl
		l = bS
		n = d
		o = bT
		p = g
		q = u
		s = B
		r = 2
		goto a
	}
	E = fW
	goto ao
cC:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 16
	kt = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(bU)))
	kv = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = ku
	dc = kv
	dd = kw
	de = kx
	goto cD
cJ:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = fU
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = de
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 16
	fW = 0
	goto u
cE:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	fT = kF
	goto cF
cG:
	fU = 0
	m.StepsLeft = b - 1
	kG = Fn8528(m, bV, dc, dd, de, 10, fU)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto cJ
	}
	fV = kG
	goto cH
cI:
	fW = fV
	goto u
ap:
	bm = bT
	goto aq
ar:
	if bm != 0 {
		jn = bl
		jo = d
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = E
	bX = base.B2i32(E == 0)
	goto as
at:
	if bX != 0 {
		aZ = bX
		a0 = E
		aa = bm
		goto j
	}
	fX = E & 3
	if fX != 0 {
		aZ = fX
		a0 = E
		aa = bm
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(E)))
	fY = kW & 31
	bn = fY
	N = base.B2i32(fY == 12)
	goto au
av:
	if N != 0 {
		gj = bn
		b5 = E
		goto aC
	}
	fZ = base.B2i32(bn != 9)
	if bn != 9 {
		aZ = fZ
		a0 = E
		aa = N
		goto j
	}
	bY = fZ
	goto aw
ax:
	f0 = 0
	kZ = m.G1
	if kZ == 2 {
		goto cK
	}
	aN = E
	dg = 893198
	f1 = f0
cL:
	k7 = m.G1
	if k7 == 2 {
		goto cM
	}
	dh = f0
cN:
	le = m.G1
	if le == 0 {
		goto cO
	}
	b0 = dg
	b1 = f1
cP:
	lg = m.G1
	f2 = 0
	if base.B2i32(lg == f2)|base.B2i32(dh == f2) != 0 {
		goto cQ
	}
	b2 = b0
cR:
	lj = m.G1
	if lj == 0 {
		goto cS
	}
	di = b2
cT:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(dh == 1) != 0 {
		goto cU
	}
cV:
	lq = m.G1
	if lq == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lA = m.G1
	if lA == 1 {
		i = f
		j = e
		k = bY
		l = E
		n = d
		o = N
		p = g
		q = u
		s = B
		r = 3
		goto a
	}
	b3 = f8
	goto ay
cK:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 12
	k3 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(df)))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aN = k4
	dg = k6
	f1 = k5
	goto cL
w:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = f7
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aN
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = b1
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 12
	f8 = 0
	goto v
cM:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	dh = ld
	goto cN
cO:
	lf = m.G0
	bZ = lf - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = dg
	b0 = bZ + 12
	b1 = bZ
	goto cP
cQ:
	f3 = 0
	m.StepsLeft = b - 1
	lh = Fn7782(m, aN, b0, f3)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		f6 = b0
		f7 = f3
		goto w
	}
	b2 = lh
	goto cR
cS:
	if !(0 <= b2) {
		ln = *(*int32)(unsafe.Add(a, uint32(b1)+12))
		di = ln
		goto cT
	}
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+1)))
	if lk&4064 != 0 {
		goto cX
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	f4 = ll
cY:
	lm = *(*int32)(unsafe.Add(a, uint32(f4+b2<<2)))
	m.G0 = b1 + 16
	f8 = lm
	goto v
cX:
	f4 = aN + 16
	goto cY
cU:
	m.StepsLeft = b - 1
	Fn7783(m, aN, di)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	lp = m.G1
	if lp == f5 {
		f6 = di
		f7 = f5
		goto w
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	lC = m.G1
	if lC == 2 {
		goto cZ
	}
	b4 = b3
c0:
	lJ = m.G1
	lK = m.G1
	if lK == 2 {
		goto c1
	}
	f9 = 0
c2:
	if base.B2i32(lJ == 0)|base.B2i32(f9 == 0) != 0 {
		goto c3
	}
	gc = b4
c4:
	lT = m.G1
	if lT == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l6 = m.G1
	if l6 == 1 {
		i = f
		j = e
		k = bY
		l = b3
		n = d
		o = N
		p = g
		q = u
		s = B
		r = 4
		goto a
	}
	F = ge
	goto aA
cZ:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	b4 = lI
	goto c0
c6:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = ga
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	gd = 4
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + gd
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b4
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + gd
	ge = 0
	goto x
c1:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	f9 = lQ
	goto c2
c3:
	ga = 0
	gb = 1
	m.StepsLeft = b - 1
	lR = Fn5992(m, b4, ga, gb)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == gb {
		goto c6
	}
	gc = lR
	goto c4
c5:
	ge = gc
	goto x
aB:
	l8 = base.B2i32(F == 0)
	if F == 0 {
		cw = l8
		y = F
		R = N
		S = u
		au = B
		goto k
	}
	gf = F & 3
	if gf != 0 {
		cw = gf
		y = F
		R = N
		S = u
		au = B
		goto k
	}
	gg = *(*int32)(unsafe.Add(a, uint32(F)))
	l9 = base.B2i32(gg&31 != 15)
	if gg&31 != 15 {
		cw = l9
		y = F
		R = N
		S = u
		au = B
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(F+16)))
	gi = base.B2i32(gh == 3)
	if gh == 3 {
		hE = gi
		ea = F
		hF = N
		hG = u
		jy = B
		goto bj
	}
	v = f
	x = e
	K = gi
	L = F
	c = d
	H = N
	t = g
	z = u
	A = base.I64_extend_i32_u(F)
	goto b
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	b6 = dk & -2
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == 18076992 {
		gz = b6
		bo = b5
		dq = dk
		goto aK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if dl != 0 {
		b6 = dl
		goto c7
	}
	gk = dl
	gl = dk
	goto aE
aF:
	dm = 0
	mc = m.G1
	if mc == 2 {
		goto c8
	}
	b8 = a0
	dn = 3489
	do = dm
	dp = dm
c9:
	ml = m.G1
	mm = m.G1
	if mm == 2 {
		goto da
	}
	gm = dm
db:
	if base.B2i32(ml == 0)|base.B2i32(gm == 0) != 0 {
		goto dc
	}
	gp = b8
dd:
	mv = m.G1
	if mv == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mF = m.G1
	if mF == 1 {
		i = f
		j = e
		k = aZ
		l = a0
		n = d
		o = aa
		p = g
		q = u
		s = B
		r = 5
		goto a
	}
	ca = gq
	goto aG
c8:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 16
	mg = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(b7)))
	mi = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = mh
	dn = mi
	do = mj
	dp = mk
	goto c9
df:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = 0
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dp
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	gq = 0
	goto y
da:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	gm = ms
	goto db
dc:
	gn = 1
	m.StepsLeft = b - 1
	mt = Fn8540(m, b8, dn, do, dp, gn)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == gn {
		goto df
	}
	gp = mt
	goto dd
de:
	gq = gp
	goto y
aH:
	mH = m.G1
	if mH == 2 {
		goto dg
	}
	cb = ca
dh:
	mO = m.G1
	mP = m.G1
	if mP == 2 {
		goto di
	}
	gr = 0
dj:
	if base.B2i32(mO == 0)|base.B2i32(gr == 0) != 0 {
		goto dk
	}
	gu = cb
dl:
	mY = m.G1
	if mY == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m9 = m.G1
	if m9 == 1 {
		i = f
		j = e
		k = aZ
		l = ca
		n = d
		o = aa
		p = g
		q = u
		s = B
		r = 6
		goto a
	}
	O = gw
	goto aI
dg:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	cb = mN
	goto dh
dn:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = gs
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	gv = 4
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + gv
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = cb
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + gv
	gw = 0
	goto z
di:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 4
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	gr = mV
	goto dj
dk:
	gs = 0
	gt = 1
	m.StepsLeft = b - 1
	mW = Fn5992(m, cb, gs, gt)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == gt {
		goto dn
	}
	gu = mW
	goto dl
dm:
	gw = gu
	goto z
aJ:
	if O == 0 {
		aw = O
		goto m
	}
	if O&3 != 0 {
		aw = O
		goto m
	}
	nb = *(*int32)(unsafe.Add(a, uint32(O)))
	if nb&31 != 15 {
		aw = O
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(O+16)))
	nc = base.B2i32(gx != 3)
	if gx != 3 {
		am = nc
		X = O
		an = aa
		ao = u
		av = B
		goto d
	}
	nd = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aw = nd
m:
	gy = base.B2i32(aw&1 == 0)
	if aw&1 == 0 {
		ic = gy
		w = aw
		aC = aa
		D = u
		aY = B
		goto by
	}
	v = f
	x = e
	K = gy
	L = aw
	c = d
	H = aa
	t = g
	z = u
	A = base.I64_extend_i32_s(aw)
	goto b
aL:
	gA = bo + 20
	gB = dq & 1
	if gB != 0 {
		goto do
	}
	nf = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = nf
dp:
	bp = gC
	bq = gB
	goto aM
do:
	gC = gA
	goto dp
aN:
	m.StepsLeft = b - 1
	nh = Fn8106(m, bo)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		i = f
		j = e
		k = bp
		l = bo
		n = d
		o = bq
		p = g
		q = u
		s = B
		r = 7
		goto a
	}
	gD = nh
	goto aO
aP:
	js = *(*int64)(unsafe.Add(a, uint32(bp)))
	cc = base.B2i32(js&1 == 0)
	c1 = js
	goto aQ
aR:
	if cc != 0 {
		gQ = cc
		fF = c1
		goto aV
	}
	c2 = c1 >> 1
	gE = base.B2i32(2147483647 < uint64(c2+1073741824))
	if gE != 0 {
		dr = gE
		bK = c2
		goto aS
	}
	gF = 1
	aO = base.I32_wrap_i64(c2)<<(uint(gF)%32) | gF
	Y = c2
	goto t
aT:
	gG = 0
	nm = m.G1
	if nm == 2 {
		goto dq
	}
	aX = bK
	gH = gG
	jt = 0
dr:
	ns = m.G1
	if ns == 2 {
		goto ds
	}
	gI = gG
dt:
	nz = m.G1
	if nz == 0 {
		goto du
	}
	cd = gH
	aJ = jt
dv:
	nB = m.G1
	gK = 0
	if base.B2i32(nB == gK)|base.B2i32(gI == gK) != 0 {
		goto dw
	}
	ab = cd
dx:
	nE = m.G1
	if nE == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nQ = m.G1
	if nQ == 1 {
		i = f
		j = e
		k = bp
		l = dr
		n = d
		o = bq
		p = g
		q = u
		s = bK
		r = 8
		goto a
	}
	dv = du
	goto aU
dq:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 20
	nq = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(nq)))
	vD = *(*int64)(unsafe.Add(a, uint32(ds)))
	vE = *(*int64)(unsafe.Add(a, uint32(ds)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	aX = vD
	gH = nr
	jt = vE
	goto dr
dz:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = 0
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = aX
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(dt)+12)) = aJ
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 20
	du = 0
	goto n
ds:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	gI = ny
	goto dt
du:
	if !(uint64(aX+1073741824) <= 2147483647) {
		ju = aX >> 63
		nA = *(*int32)(unsafe.Add(a, _consts[56]))
		cd = nA
		aJ = ju ^ aX - ju
		goto dv
	}
	gJ = 1
	du = base.I32_wrap_i64(aX)<<(uint(gJ)%32) | gJ
	goto n
dw:
	gL = 1
	m.StepsLeft = b - 1
	nC = Fn3147(m, cd, 2, gL)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == gL {
		goto dz
	}
	ab = nC
	goto dx
dy:
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gM&16384 != 0 {
		goto dA
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int64)(unsafe.Add(a, uint32(nF))) = aJ
	if 4294967296 <= uint64(aJ) {
		goto dB
	}
	gP = base.B2i32(base.I32_wrap_i64(aJ) != 0)
dC:
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = gP
dD:
	if aX < 0 {
		goto dE
	}
dF:
	du = ab
	goto n
dA:
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = aJ
	if base.I32_wrap_i64(aJ) != 0 {
		goto dG
	}
	gN = 0
dH:
	if 4294967296 <= uint64(aJ) {
		goto dI
	}
	gO = gN
dJ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = gM&-16744449 | gO
	goto dD
dG:
	gN = 32768
	goto dH
dI:
	gO = 65536
	goto dJ
dB:
	gP = 2
	goto dC
dE:
	nG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = nG & -8193
	goto dF
aW:
	gR = gQ
	goto aX
aY:
	ce = bp
	goto aZ
a0:
	if ce != 0 {
		gV = ce
		gW = bq
		gX = u
		goto A
	}
	dw = aO >> 1
	gS = 1000000000
	cf = base.I32_div_s(dw, gS)
	cg = cf * gS
	gT = base.B2i32(dw != cg)
	if dw != cg {
		gV = gT
		gW = cf
		gX = cg
		goto A
	}
	gU = 1
	g7 = gT
	V = cf
	bt = cg
	Q = cf<<(uint(gU)%32) | gU
	goto a4
A:
	dx = gV
	dy = gW
	dz = gX
	goto a1
a2:
	dA = 0
	nW = m.G1
	if nW == 2 {
		goto dK
	}
	P = aO
	ax = 2000000001
	gY = dA
	gZ = dA
dL:
	n5 = m.G1
	if n5 == 2 {
		goto dM
	}
	br = dA
dN:
	oc = m.G1
	if oc == 0 {
		goto dO
	}
	ci = gY
	cj = gZ
dP:
	oe = m.G1
	if oe == 0 {
		goto dQ
	}
	dC = ci
dR:
	of = m.G1
	g3 = 0
	if base.B2i32(of == g3)|base.B2i32(br == g3) != 0 {
		goto dS
	}
	dD = ax
dT:
	oi = m.G1
	if oi == 0 {
		dH = dD
		goto B
	}
	U = dD
	ck = dC
o:
	oj = m.G1
	if oj != 0 {
		goto dU
	}
	bs = base.B2i32(U == 0)
dV:
	ok = m.G1
	if ok == 0 {
		goto dW
	}
	cl = U
dX:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(br == 1) != 0 {
		goto dY
	}
	dF = cl
dZ:
	op = m.G1
	if op == 0 {
		dH = dF
		goto B
	}
	aP = dF
p:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(br == 2) != 0 {
		goto d0
	}
	dG = P
d1:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(br == 3) != 0 {
		goto d2
	}
	g4 = aP
d3:
	dH = g4
B:
	ow = m.G1
	if ow == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oG = m.G1
	if oG == 1 {
		i = f
		j = e
		k = dx
		l = aO
		n = d
		o = dy
		p = g
		q = dz
		s = Y
		r = 9
		goto a
	}
	g6 = g5
	goto a3
dK:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 16
	n0 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	n4 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	P = n1
	ax = n4
	gY = n2
	gZ = n3
	goto dL
i:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = cp
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cm
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cj
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 16
	g5 = 0
	goto C
dM:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	br = ob
	goto dN
dO:
	od = m.G0
	dB = od - 16
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = ax
	ci = base.B2i32(P == 0)
	cj = dB
	goto dP
dQ:
	if ci != 0 {
		U = ax
		ck = ci
		goto o
	}
	g0 = P & 3
	if g0 != 0 {
		U = ax
		ck = g0
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)))
	g2 = base.B2i32(g1&31 != 14)
	if g1&31 != 14 {
		U = ax
		ck = g2
		goto o
	}
	dC = g2
	goto dR
dS:
	m.StepsLeft = b - 1
	og = Fn3399(m, P, ax)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		cm = P
		cn = ax
		co = dC
		cp = 0
		goto i
	}
	dD = og
	goto dT
dU:
	bs = ck
	goto dV
dW:
	if bs != 0 {
		aP = U
		goto p
	}
	if U&3 != 0 {
		aP = U
		goto p
	}
	ol = *(*int32)(unsafe.Add(a, uint32(U)))
	if ol&31 != 4 {
		aP = U
		goto p
	}
	cl = cj + 12
	goto dX
dY:
	dE = 1
	m.StepsLeft = b - 1
	on = Fn8603(m, P, 3729, dE, cl)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == dE {
		cm = P
		cn = cl
		co = bs
		cp = dE
		goto i
	}
	dF = on
	goto dZ
d0:
	m.StepsLeft = b - 1
	or = Fn5983(m, P, 15, 16850819, 16831423)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		cm = P
		cn = aP
		co = bs
		cp = 2
		goto i
	}
	dG = or
	goto d1
d2:
	m.StepsLeft = b - 1
	ou = Fn6770(m, dG, aP)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		cm = dG
		cn = aP
		co = bs
		cp = 3
		goto i
	}
	g4 = ou
	goto d3
d4:
	m.G0 = cj + 16
	g5 = dH
	goto C
a5:
	dI = g7
	goto a6
a7:
	if dI != 0 {
		C = Q
		goto q
	}
	if Q&3 != 0 {
		C = Q
		goto q
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if oJ&31 != 15 {
		C = Q
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	oK = base.B2i32(g8 != 3)
	if g8 != 3 {
		ae = oK
		W = Q
		af = V
		at = Y
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	C = oL
q:
	g9 = 0
	ha = base.B2i32(C&1 == g9)
	if ha == g9 {
		goto d5
	}
	oM = base.B2i32(C == 0)
	if C == 0 {
		ae = oM
		W = C
		af = V
		at = Y
		goto c
	}
	hb = C & 2
	if hb != 0 {
		ae = hb
		W = C
		af = V
		at = Y
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(C)))
	hd = base.B2i32(hc&31 != 10)
	if hc&31 != 10 {
		ae = hd
		W = C
		af = V
		at = Y
		goto c
	}
	dJ = hd
	G = C
	goto a8
d5:
	a4 = ha
	bx = C
	a5 = V
	bh = base.I64_extend_i32_s(C)
	goto g
a9:
	dK = 0
	oO = m.G1
	if oO == 2 {
		goto d6
	}
	cr = G
	a1 = dK
	he = dK
d7:
	oW = m.G1
	if oW == 2 {
		goto d8
	}
	hf = dK
d9:
	o3 = m.G1
	if o3 == 0 {
		goto ea
	}
	a2 = he
eb:
	o5 = m.G1
	hh = 0
	if base.B2i32(o5 == hh)|base.B2i32(hf == hh) != 0 {
		goto ec
	}
	ay = cr
ed:
	o8 = m.G1
	if o8 == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pm = m.G1
	if pm == 1 {
		i = f
		j = e
		k = dJ
		l = G
		n = d
		o = V
		p = g
		q = bt
		s = Y
		r = 10
		goto a
	}
	ct = ho
	goto ba
d6:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 12
	oS = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(dL)))
	oU = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	cr = oT
	a1 = oV
	he = oU
	goto d7
ef:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = 0
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = cr
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = a2
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	ho = 0
	goto D
d8:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	hf = o2
	goto d9
ea:
	o4 = m.G0
	hg = o4 - 16
	m.G0 = hg
	a2 = hg
	goto eb
ec:
	m.StepsLeft = b - 1
	o6 = Fn5989(m, cr)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		goto ef
	}
	ay = o6
	goto ed
ee:
	if ay&1 != 0 {
		goto eg
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hj&16384 == 0 {
		goto eh
	}
	dM = ay + 12
	hk = int32(uint32(hj)>>15) & 511
ei:
	cs = dM
	dN = hk<<2 + dM
ej:
	bu = dN
	dO = cs - dN
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bu) <= uint32(cs) {
		goto el
	}
	hl = 4
	hm = bu - hl
	pb = *(*int32)(unsafe.Add(a, uint32(hm)))
	if pb == 0 {
		bu = hm
		dO = dO + hl
		goto ek
	}
el:
	if bu == cs {
		goto em
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bu-4)))
	hn = base.I32_clz(pc)
	if a1 != 0 {
		goto en
	}
eo:
	dQ = 0 - (dO + int32(uint32(hn)>>3))
E:
	m.G0 = a2 + 16
	ho = dQ
	goto D
eg:
	hi = ay >> 31
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ay>>1 ^ hi - hi
	cs = a2 + 12
	dN = a2 + 16
	goto ej
eh:
	o9 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	pa = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	dM = o9
	hk = pa
	goto ei
em:
	dP = 0
	if a1 == dP {
		dQ = dP
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	dQ = dP
	goto E
en:
	*(*int32)(unsafe.Add(a, uint32(a1))) = hn & 7
	goto eo
bb:
	po = base.B2i32(8 < uint32(ct))
	if 8 < uint32(ct) {
		ae = po
		W = G
		af = V
		at = Y
		goto c
	}
	cu = d + 120
	bL = 1
	goto bc
bd:
	bv = 0
	pq = m.G1
	if pq == 2 {
		goto ep
	}
	bw = G
	dS = cu
	dT = 1
	dU = 8
	dV = bv
	dW = 64
	hp = bv
	dX = bv
	dY = bv
eq:
	pE = m.G1
	if pE == 2 {
		goto er
	}
	dZ = bv
es:
	pL = m.G1
	if pL == 0 {
		goto et
	}
	az = hp
eu:
	pN = m.G1
	hq = 0
	if base.B2i32(pN == hq)|base.B2i32(dZ == hq) != 0 {
		goto ev
	}
	d1 = bw
ew:
	pQ = m.G1
	if pQ == 0 {
		goto ex
	}
	cv = d1
	d8 = dX
	d9 = dY
ey:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(dZ == 1) != 0 {
		goto ez
	}
	hv = cv
eA:
	pW = m.G1
	if pW == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	p6 = m.G1
	if p6 == 1 {
		i = f
		j = e
		k = cu
		l = G
		n = d
		o = V
		p = g
		q = bt
		s = bL
		r = 11
		goto a
	}
	a3 = hA
	goto be
ep:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 36
	pu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(pu)))
	pv = *(*int32)(unsafe.Add(a, uint32(ac)))
	pw = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	px = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	py = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	pz = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	pB = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	pC = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	pD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bw = pv
	dS = pD
	dT = pw
	dU = px
	dV = py
	dW = pz
	hp = pA
	dX = pB
	dY = pC
	goto eq
G:
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = hz
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 4
	p2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = hw
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = hx
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = hy
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 36
	hA = 0
	goto F
er:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	dZ = pK
	goto es
et:
	pM = m.G0
	d0 = pM - 16
	m.G0 = d0
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = bw
	az = d0
	goto eu
ev:
	m.StepsLeft = b - 1
	pO = Fn5989(m, bw)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		hw = bw
		hx = dX
		hy = dY
		hz = 0
		goto G
	}
	d1 = pO
	goto ew
ex:
	hr = az + 12
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(hr))) = d1
	hs = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aQ&hs != 0 {
		goto eC
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d3&8192 != 0 {
		goto eD
	}
	d4 = -1
eE:
	if d3&16384 == 0 {
		goto eF
	}
	d5 = int32(uint32(d3)>>15) & 511
	d6 = d4
	d7 = aQ + 12
H:
	cv = d7
	d8 = d5
	d9 = d6
	goto ey
eC:
	ht = 1
	d2 = aQ >> 31
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aQ>>(uint(ht)%32) ^ d2 - d2
	d5 = hs
	d6 = d2 | ht
	d7 = az + 8
	goto H
eD:
	d4 = 1
	goto eE
eF:
	pR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	pS = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	d5 = pR
	d6 = d4
	d7 = pS
	goto H
ez:
	m.StepsLeft = b - 1
	pU = Fn3167(m, d9, cv, d8, dS, dT, dU, dV, dW)
	a = m.M
	b = m.StepsLeft
	hu = 1
	pV = m.G1
	if pV == hu {
		hw = cv
		hx = d8
		hy = d9
		hz = hu
		goto G
	}
	hv = pU
	goto eA
eB:
	m.G0 = az + 16
	hA = hv
	goto F
bf:
	aR = a3 + 1
	switch aR {
	case 0:
		goto eG
	case 1:
		a4 = a3
		bx = G
		a5 = aR
		bh = bL
		goto g
	default:
	}
	p8 = base.B2i32(a3 != 1)
	if a3 != 1 {
		ae = p8
		W = G
		af = aR
		at = bL
		goto c
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	hC = base.B2i32(4611686018427387903 < uint64(c4))
	if 4611686018427387903 < uint64(c4) {
		ae = hC
		W = G
		af = aR
		at = c4
		goto c
	}
	jw = 1
	a4 = hC
	bx = G
	a5 = aR
	bh = c4<<(uint(jw)%64) | jw
	goto g
eG:
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	hB = base.B2i32(4611686018427387904 < uint64(c3))
	if 4611686018427387904 < uint64(c3) {
		ae = hB
		W = G
		af = aR
		at = c3
		goto c
	}
	jv = 1
	a4 = hB
	bx = G
	a5 = aR
	bh = jv - c3<<(uint(jv)%64)
	goto g
bg:
	jx = at
	goto bh
bi:
	hD = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = hD
	qb = *(*int32)(unsafe.Add(a, uint32(hD)))
	v = f
	x = e
	K = a4
	L = qb
	c = d
	H = a5
	t = g
	z = bt
	A = bh
	goto b
bk:
	qd = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	hH = qd
	goto bl
bm:
	hI = 0
	hJ = base.B2i32(y&1 == hI)
	if hJ != hI {
		cx = base.B2i32(y == 0)
		goto bn
	}
	v = f
	x = e
	K = hJ
	L = y
	c = d
	H = R
	t = g
	z = S
	A = base.I64_extend_i32_s(y)
	goto b
bo:
	if cx != 0 {
		ai = cx
		aj = R
		aK = au
		goto e
	}
	hK = y & 2
	if hK != 0 {
		ai = hK
		aj = R
		aK = au
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	hM = base.B2i32(hL&31 != 10)
	if hL&31 != 10 {
		ai = hM
		aj = R
		aK = au
		goto e
	}
	eb = hM
	goto bp
bq:
	ec = 0
	qh = m.G1
	if qh == 2 {
		goto eH
	}
	cy = y
	a6 = ec
	hN = ec
eI:
	qp = m.G1
	if qp == 2 {
		goto eJ
	}
	hO = ec
eK:
	qw = m.G1
	if qw == 0 {
		goto eL
	}
	a7 = hN
eM:
	qy = m.G1
	hQ = 0
	if base.B2i32(qy == hQ)|base.B2i32(hO == hQ) != 0 {
		goto eN
	}
	aA = cy
eO:
	qB = m.G1
	if qB == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qP = m.G1
	if qP == 1 {
		i = f
		j = e
		k = eb
		l = y
		n = d
		o = R
		p = g
		q = S
		s = au
		r = 12
		goto a
	}
	cA = hX
	goto br
eH:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 12
	ql = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(ed)))
	qn = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	cy = qm
	a6 = qo
	hN = qn
	goto eI
eQ:
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = 0
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 4
	qL = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cy
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = a7
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 12
	hX = 0
	goto I
eJ:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	hO = qv
	goto eK
eL:
	qx = m.G0
	hP = qx - 16
	m.G0 = hP
	a7 = hP
	goto eM
eN:
	m.StepsLeft = b - 1
	qz = Fn5989(m, cy)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		goto eQ
	}
	aA = qz
	goto eO
eP:
	if aA&1 != 0 {
		goto eR
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if hS&16384 == 0 {
		goto eS
	}
	ee = aA + 12
	hT = int32(uint32(hS)>>15) & 511
eT:
	cz = ee
	ef = hT<<2 + ee
eU:
	by = ef
	eg = cz - ef
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(by) <= uint32(cz) {
		goto eW
	}
	hU = 4
	hV = by - hU
	qE = *(*int32)(unsafe.Add(a, uint32(hV)))
	if qE == 0 {
		by = hV
		eg = eg + hU
		goto eV
	}
eW:
	if by == cz {
		goto eX
	}
	qF = *(*int32)(unsafe.Add(a, uint32(by-4)))
	hW = base.I32_clz(qF)
	if a6 != 0 {
		goto eY
	}
eZ:
	ei = 0 - (eg + int32(uint32(hW)>>3))
J:
	m.G0 = a7 + 16
	hX = ei
	goto I
eR:
	hR = aA >> 31
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aA>>1 ^ hR - hR
	cz = a7 + 12
	ef = a7 + 16
	goto eU
eS:
	qC = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	qD = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	ee = qC
	hT = qD
	goto eT
eX:
	eh = 0
	if a6 == eh {
		ei = eh
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	ei = eh
	goto J
eY:
	*(*int32)(unsafe.Add(a, uint32(a6))) = hW & 7
	goto eZ
bs:
	qR = base.B2i32(8 < uint32(cA))
	if 8 < uint32(cA) {
		ai = qR
		aj = R
		aK = au
		goto e
	}
	cB = d + 120
	bM = 1
	goto bt
bu:
	bz = 0
	qT = m.G1
	if qT == 2 {
		goto e0
	}
	bA = y
	ek = cB
	el = 1
	em = 8
	en = bz
	eo = 64
	hY = bz
	ep = bz
	eq = bz
e1:
	q7 = m.G1
	if q7 == 2 {
		goto e2
	}
	er = bz
e3:
	re = m.G1
	if re == 0 {
		goto e4
	}
	aB = hY
e5:
	rg = m.G1
	hZ = 0
	if base.B2i32(rg == hZ)|base.B2i32(er == hZ) != 0 {
		goto e6
	}
	et = bA
e7:
	rj = m.G1
	if rj == 0 {
		goto e8
	}
	cC = et
	eA = ep
	eB = eq
e9:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(er == 1) != 0 {
		goto fa
	}
	h4 = cC
fb:
	rp = m.G1
	if rp == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rz = m.G1
	if rz == 1 {
		i = f
		j = e
		k = cB
		l = y
		n = d
		o = R
		p = g
		q = S
		s = bM
		r = 13
		goto a
	}
	a8 = h9
	goto bv
e0:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 36
	qX = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(ag)))
	qZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	q0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	q2 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	q3 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	q4 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	q5 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	q6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bA = qY
	ek = q6
	el = qZ
	em = q0
	en = q1
	eo = q2
	hY = q3
	ep = q4
	eq = q5
	goto e1
L:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = h8
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h5
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = en
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = eo
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = h6
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = h7
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 36
	h9 = 0
	goto K
e2:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	er = rd
	goto e3
e4:
	rf = m.G0
	es = rf - 16
	m.G0 = es
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = bA
	aB = es
	goto e5
e6:
	m.StepsLeft = b - 1
	rh = Fn5989(m, bA)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		h5 = bA
		h6 = ep
		h7 = eq
		h8 = 0
		goto L
	}
	et = rh
	goto e7
e8:
	h0 = aB + 12
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(h0))) = et
	h1 = 1
	aS = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if aS&h1 != 0 {
		goto fd
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ev&8192 != 0 {
		goto fe
	}
	ew = -1
ff:
	if ev&16384 == 0 {
		goto fg
	}
	ex = int32(uint32(ev)>>15) & 511
	ey = ew
	ez = aS + 12
M:
	cC = ez
	eA = ex
	eB = ey
	goto e9
fd:
	h2 = 1
	eu = aS >> 31
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aS>>(uint(h2)%32) ^ eu - eu
	ex = h1
	ey = eu | h2
	ez = aB + 8
	goto M
fe:
	ew = 1
	goto ff
fg:
	rk = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	rl = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	ex = rk
	ey = ew
	ez = rl
	goto M
fa:
	m.StepsLeft = b - 1
	rn = Fn3167(m, eB, cC, eA, ek, el, em, en, eo)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	ro = m.G1
	if ro == h3 {
		h5 = cC
		h6 = eA
		h7 = eB
		h8 = h3
		goto L
	}
	h4 = rn
	goto fb
fc:
	m.G0 = aB + 16
	h9 = h4
	goto K
bw:
	aT = a8 + 1
	switch aT {
	case 0:
		goto fh
	case 1:
		v = f
		x = e
		K = a8
		L = y
		c = d
		H = aT
		t = g
		z = S
		A = bM
		goto b
	default:
	}
	rB = base.B2i32(a8 != 1)
	if a8 != 1 {
		ai = rB
		aj = aT
		aK = bM
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ib = base.B2i32(4611686018427387903 < uint64(c6))
	if 4611686018427387903 < uint64(c6) {
		ai = ib
		aj = aT
		aK = c6
		goto e
	}
	jA = 1
	v = f
	x = e
	K = ib
	L = y
	c = d
	H = aT
	t = g
	z = S
	A = c6<<(uint(jA)%64) | jA
	goto b
fh:
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ia = base.B2i32(4611686018427387904 < uint64(c5))
	if 4611686018427387904 < uint64(c5) {
		ai = ia
		aj = aT
		aK = c5
		goto e
	}
	jz = 1
	v = f
	x = e
	K = ia
	L = y
	c = d
	H = aT
	t = g
	z = S
	A = jz - c5<<(uint(jz)%64)
	goto b
bx:
	v = f
	x = e
	K = ai
	L = y
	c = d
	H = aj
	t = g
	z = S
	A = base.I64_extend_i32_u(y)
	goto b
bz:
	rE = base.B2i32(w == 0)
	if w == 0 {
		am = rE
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	id = w & 2
	if id != 0 {
		am = id
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	ig = base.B2i32(ie&31 != 10)
	if ie&31 != 10 {
		am = ig
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	eC = ig
	goto bA
bB:
	eD = 0
	rG = m.G1
	if rG == 2 {
		goto fi
	}
	cD = w
	a9 = eD
	ih = eD
fj:
	rO = m.G1
	if rO == 2 {
		goto fk
	}
	ii = eD
fl:
	rV = m.G1
	if rV == 0 {
		goto fm
	}
	ba = ih
fn:
	rX = m.G1
	ik = 0
	if base.B2i32(rX == ik)|base.B2i32(ii == ik) != 0 {
		goto fo
	}
	aD = cD
fp:
	r0 = m.G1
	if r0 == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	se = m.G1
	if se == 1 {
		i = f
		j = e
		k = eC
		l = w
		n = d
		o = aC
		p = g
		q = D
		s = aY
		r = 14
		goto a
	}
	cF = ir
	goto bC
fi:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 12
	rK = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(eE)))
	rM = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	cD = rL
	a9 = rN
	ih = rM
	goto fj
fr:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cD
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = ba
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 12
	ir = 0
	goto N
fk:
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR - 4
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	ii = rU
	goto fl
fm:
	rW = m.G0
	ij = rW - 16
	m.G0 = ij
	ba = ij
	goto fn
fo:
	m.StepsLeft = b - 1
	rY = Fn5989(m, cD)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		goto fr
	}
	aD = rY
	goto fp
fq:
	if aD&1 != 0 {
		goto fs
	}
	im = *(*int32)(unsafe.Add(a, uint32(aD)))
	if im&16384 == 0 {
		goto ft
	}
	eF = aD + 12
	in = int32(uint32(im)>>15) & 511
fu:
	cE = eF
	eG = in<<2 + eF
fv:
	bB = eG
	eH = cE - eG
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bB) <= uint32(cE) {
		goto fx
	}
	io = 4
	ip = bB - io
	r3 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if r3 == 0 {
		bB = ip
		eH = eH + io
		goto fw
	}
fx:
	if bB == cE {
		goto fy
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bB-4)))
	iq = base.I32_clz(r4)
	if a9 != 0 {
		goto fz
	}
fA:
	eJ = 0 - (eH + int32(uint32(iq)>>3))
O:
	m.G0 = ba + 16
	ir = eJ
	goto N
fs:
	il = aD >> 31
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = aD>>1 ^ il - il
	cE = ba + 12
	eG = ba + 16
	goto fv
ft:
	r1 = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	r2 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	eF = r1
	in = r2
	goto fu
fy:
	eI = 0
	if a9 == eI {
		eJ = eI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	eJ = eI
	goto O
fz:
	*(*int32)(unsafe.Add(a, uint32(a9))) = iq & 7
	goto fA
bD:
	sg = base.B2i32(8 < uint32(cF))
	if 8 < uint32(cF) {
		am = sg
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	cG = d + 120
	bN = 1
	goto bE
bF:
	bC = 0
	si = m.G1
	if si == 2 {
		goto fB
	}
	bD = w
	eL = cG
	eM = 1
	eN = 8
	eO = bC
	eP = 64
	is = bC
	eQ = bC
	eR = bC
fC:
	sw = m.G1
	if sw == 2 {
		goto fD
	}
	eS = bC
fE:
	sD = m.G1
	if sD == 0 {
		goto fF
	}
	aE = is
fG:
	sF = m.G1
	it = 0
	if base.B2i32(sF == it)|base.B2i32(eS == it) != 0 {
		goto fH
	}
	eU = bD
fI:
	sI = m.G1
	if sI == 0 {
		goto fJ
	}
	cH = eU
	e1 = eQ
	e2 = eR
fK:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(eS == 1) != 0 {
		goto fL
	}
	iy = cH
fM:
	sO = m.G1
	if sO == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	sY = m.G1
	if sY == 1 {
		i = f
		j = e
		k = cG
		l = w
		n = d
		o = aC
		p = g
		q = D
		s = bN
		r = 15
		goto a
	}
	bb = iD
	goto bG
fB:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 36
	sm = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(sm)))
	sn = *(*int32)(unsafe.Add(a, uint32(ak)))
	so = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	sq = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	sr = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	ss = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	st = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	su = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	sv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bD = sn
	eL = sv
	eM = so
	eN = sp
	eO = sq
	eP = sr
	is = ss
	eQ = st
	eR = su
	goto fC
Q:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = iC
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(al))) = iz
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = eN
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = eO
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = eP
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = iA
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = iB
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 36
	iD = 0
	goto P
fD:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	eS = sC
	goto fE
fF:
	sE = m.G0
	eT = sE - 16
	m.G0 = eT
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = bD
	aE = eT
	goto fG
fH:
	m.StepsLeft = b - 1
	sG = Fn5989(m, bD)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		iz = bD
		iA = eQ
		iB = eR
		iC = 0
		goto Q
	}
	eU = sG
	goto fI
fJ:
	iu = aE + 12
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(iu))) = eU
	iv = 1
	aU = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aU&iv != 0 {
		goto fO
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eW&8192 != 0 {
		goto fP
	}
	eX = -1
fQ:
	if eW&16384 == 0 {
		goto fR
	}
	eY = int32(uint32(eW)>>15) & 511
	eZ = eX
	e0 = aU + 12
R:
	cH = e0
	e1 = eY
	e2 = eZ
	goto fK
fO:
	iw = 1
	eV = aU >> 31
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aU>>(uint(iw)%32) ^ eV - eV
	eY = iv
	eZ = eV | iw
	e0 = aE + 8
	goto R
fP:
	eX = 1
	goto fQ
fR:
	sJ = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	sK = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	eY = sJ
	eZ = eX
	e0 = sK
	goto R
fL:
	m.StepsLeft = b - 1
	sM = Fn3167(m, e2, cH, e1, eL, eM, eN, eO, eP)
	a = m.M
	b = m.StepsLeft
	ix = 1
	sN = m.G1
	if sN == ix {
		iz = cH
		iA = e1
		iB = e2
		iC = ix
		goto Q
	}
	iy = sM
	goto fM
fN:
	m.G0 = aE + 16
	iD = iy
	goto P
bH:
	aV = bb + 1
	switch aV {
	case 0:
		goto fS
	case 1:
		v = f
		x = e
		K = bb
		L = w
		c = d
		H = aV
		t = g
		z = D
		A = bN
		goto b
	default:
	}
	s0 = base.B2i32(bb != 1)
	if bb != 1 {
		am = s0
		X = w
		an = aV
		ao = D
		av = bN
		goto d
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	iF = base.B2i32(4611686018427387903 < uint64(c8))
	if 4611686018427387903 < uint64(c8) {
		am = iF
		X = w
		an = aV
		ao = D
		av = c8
		goto d
	}
	jC = 1
	v = f
	x = e
	K = iF
	L = w
	c = d
	H = aV
	t = g
	z = D
	A = c8<<(uint(jC)%64) | jC
	goto b
fS:
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	iE = base.B2i32(4611686018427387904 < uint64(c7))
	if 4611686018427387904 < uint64(c7) {
		am = iE
		X = w
		an = aV
		ao = D
		av = c7
		goto d
	}
	jB = 1
	v = f
	x = e
	K = iE
	L = w
	c = d
	H = aV
	t = g
	z = D
	A = jB - c7<<(uint(jB)%64)
	goto b
bI:
	jD = av
	goto bJ
bK:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	vF = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = vF
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	cI = c + 32
	cJ = c + 40
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn8116(m, v, t, cJ, cI, x)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		i = v
		j = x
		k = cI
		l = cJ
		n = c
		o = H
		p = t
		q = z
		s = A
		r = 16
		goto a
	}
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	jE = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = jE
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = jE
	cK = c + 24
	cL = c + 72
	ap = c + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn8102(m, cL, cK, ap)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		i = v
		j = x
		k = cK
		l = cL
		n = c
		o = ap
		p = t
		q = z
		s = A
		r = 17
		goto a
	}
	goto bR
bS:
	jF = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jF
	iG = *(*int32)(unsafe.Add(a, uint32(t+12)))
	cM = base.B2i32(iG == 1)
	I = iG
	aL = jF
	goto bT
bU:
	if cM != 0 {
		jd = cM
		je = I
		bj = aL
		goto cf
	}
	e3 = base.B2i32(I == 0)
	goto bV
bW:
	if e3 != 0 {
		aF = I
		goto r
	}
	if I&3 != 0 {
		aF = I
		goto r
	}
	tb = *(*int32)(unsafe.Add(a, uint32(I)))
	if tb&31 != 15 {
		aF = I
		goto r
	}
	tc = *(*int32)(unsafe.Add(a, uint32(I+16)))
	iH = base.B2i32(tc == 3)
	if iH == 0 {
		goto fT
	}
	td = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aF = td
r:
	iI = 0
	iJ = base.B2i32(aF&1 == iI)
	if iJ == iI {
		goto fU
	}
	cN = base.B2i32(aF == 0)
	J = aF
	goto bX
fT:
	jG = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jG
	bf = iH
	bg = I
	bi = jG
	goto f
fU:
	jH = base.I64_extend_i32_s(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jH
	bf = iJ
	bg = aF
	bi = jH
	goto f
bY:
	if cN != 0 {
		bH = cN
		bO = aL
		goto h
	}
	iK = J & 2
	if iK != 0 {
		bH = iK
		bO = aL
		goto h
	}
	iL = *(*int32)(unsafe.Add(a, uint32(J)))
	iM = base.B2i32(iL&31 != 10)
	if iL&31 != 10 {
		bH = iM
		bO = aL
		goto h
	}
	e4 = iM
	goto bZ
b0:
	e5 = 0
	tg = m.G1
	if tg == 2 {
		goto fV
	}
	cO = J
	bc = e5
	iN = e5
fW:
	to = m.G1
	if to == 2 {
		goto fX
	}
	iO = e5
fY:
	tv = m.G1
	if tv == 0 {
		goto fZ
	}
	bd = iN
f0:
	tx = m.G1
	iQ = 0
	if base.B2i32(tx == iQ)|base.B2i32(iO == iQ) != 0 {
		goto f1
	}
	aG = cO
f2:
	tA = m.G1
	if tA == 0 {
		goto f3
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	tO = m.G1
	if tO == 1 {
		i = v
		j = x
		k = e4
		l = J
		n = c
		o = ap
		p = t
		q = z
		s = aL
		r = 18
		goto a
	}
	cQ = iX
	goto b1
fV:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(e6)))
	tm = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	cO = tl
	bc = tn
	iN = tm
	goto fW
f4:
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = 0
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 4
	tK = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cO
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = bd
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 12
	iX = 0
	goto S
fX:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	iO = tu
	goto fY
fZ:
	tw = m.G0
	iP = tw - 16
	m.G0 = iP
	bd = iP
	goto f0
f1:
	m.StepsLeft = b - 1
	ty = Fn5989(m, cO)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		goto f4
	}
	aG = ty
	goto f2
f3:
	if aG&1 != 0 {
		goto f5
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if iS&16384 == 0 {
		goto f6
	}
	e7 = aG + 12
	iT = int32(uint32(iS)>>15) & 511
f7:
	cP = e7
	e8 = iT<<2 + e7
f8:
	bE = e8
	e9 = cP - e8
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) <= uint32(cP) {
		goto ga
	}
	iU = 4
	iV = bE - iU
	tD = *(*int32)(unsafe.Add(a, uint32(iV)))
	if tD == 0 {
		bE = iV
		e9 = e9 + iU
		goto f9
	}
ga:
	if bE == cP {
		goto gb
	}
	tE = *(*int32)(unsafe.Add(a, uint32(bE-4)))
	iW = base.I32_clz(tE)
	if bc != 0 {
		goto gc
	}
gd:
	fb = 0 - (e9 + int32(uint32(iW)>>3))
T:
	m.G0 = bd + 16
	iX = fb
	goto S
f5:
	iR = aG >> 31
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = aG>>1 ^ iR - iR
	cP = bd + 12
	e8 = bd + 16
	goto f8
f6:
	tB = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	tC = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	e7 = tB
	iT = tC
	goto f7
gb:
	fa = 0
	if bc == fa {
		fb = fa
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	fb = fa
	goto T
gc:
	*(*int32)(unsafe.Add(a, uint32(bc))) = iW & 7
	goto gd
b2:
	tQ = base.B2i32(8 < uint32(cQ))
	if 8 < uint32(cQ) {
		bH = tQ
		bO = aL
		goto h
	}
	cR = c + 120
	c9 = 1
	goto b3
b4:
	bF = 0
	tS = m.G1
	if tS == 2 {
		goto ge
	}
	bG = J
	fd = cR
	fe = 1
	ff = 8
	fg = bF
	fh = 64
	iY = bF
	fi = bF
	fj = bF
gf:
	t6 = m.G1
	if t6 == 2 {
		goto gg
	}
	fk = bF
gh:
	ud = m.G1
	if ud == 0 {
		goto gi
	}
	aH = iY
gj:
	uf = m.G1
	iZ = 0
	if base.B2i32(uf == iZ)|base.B2i32(fk == iZ) != 0 {
		goto gk
	}
	fm = bG
gl:
	ui = m.G1
	if ui == 0 {
		goto gm
	}
	cS = fm
	ft = fi
	fu = fj
gn:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(fk == 1) != 0 {
		goto gp
	}
	i4 = cS
gq:
	uo = m.G1
	if uo == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	uy = m.G1
	if uy == 1 {
		i = v
		j = x
		k = cR
		l = J
		n = c
		o = ap
		p = t
		q = z
		s = c9
		r = 19
		goto a
	}
	be = i9
	goto b5
ge:
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV - 36
	tW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(tW)))
	tX = *(*int32)(unsafe.Add(a, uint32(aq)))
	tY = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	t0 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	t1 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	t3 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	t4 = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	t5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bG = tX
	fd = t5
	fe = tY
	ff = tZ
	fg = t0
	fh = t1
	iY = t2
	fi = t3
	fj = t4
	goto gf
V:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = i8
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i5
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = fh
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = i6
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = i7
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 36
	i9 = 0
	goto U
gg:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 4
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	fk = uc
	goto gh
gi:
	ue = m.G0
	fl = ue - 16
	m.G0 = fl
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = bG
	aH = fl
	goto gj
gk:
	m.StepsLeft = b - 1
	ug = Fn5989(m, bG)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		i5 = bG
		i6 = fi
		i7 = fj
		i8 = 0
		goto V
	}
	fm = ug
	goto gl
gm:
	i0 = aH + 12
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(i0))) = fm
	i1 = 1
	aW = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if aW&i1 != 0 {
		goto gs
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fo&8192 != 0 {
		goto gt
	}
	fp = -1
gu:
	if fo&16384 == 0 {
		goto gv
	}
	fq = int32(uint32(fo)>>15) & 511
	fr = fp
	fs = aW + 12
W:
	cS = fs
	ft = fq
	fu = fr
	goto gn
gs:
	i2 = 1
	fn = aW >> 31
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aW>>(uint(i2)%32) ^ fn - fn
	fq = i1
	fr = fn | i2
	fs = aH + 8
	goto W
gt:
	fp = 1
	goto gu
gv:
	uj = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	uk = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	fq = uj
	fr = fp
	fs = uk
	goto W
gp:
	m.StepsLeft = b - 1
	um = Fn3167(m, fu, cS, ft, fd, fe, ff, fg, fh)
	a = m.M
	b = m.StepsLeft
	i3 = 1
	un = m.G1
	if un == i3 {
		i5 = cS
		i6 = ft
		i7 = fu
		i8 = i3
		goto V
	}
	i4 = um
	goto gq
gr:
	m.G0 = aH + 16
	i9 = i4
	goto U
b6:
	switch be + 1 {
	case 0:
		goto gw
	case 1:
		jc = be
		fI = c9
		goto X
	default:
	}
	uA = base.B2i32(be != 1)
	if be != 1 {
		fv = uA
		goto s
	}
	fH = *(*int64)(unsafe.Add(a, uint32(c)+120))
	jb = base.B2i32(4611686018427387903 < uint64(fH))
	if 4611686018427387903 < uint64(fH) {
		fv = jb
		goto s
	}
	jK = 1
	jL = fH<<(uint(jK)%64) | jK
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jL
	bf = jb
	bg = J
	bi = jL
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fI
	bf = jc
	bg = J
	bi = fI
	goto f
s:
	jc = fv
	fI = base.I64_extend_i32_u(J)
	goto X
gw:
	fG = *(*int64)(unsafe.Add(a, uint32(c)+120))
	ja = base.B2i32(4611686018427387904 < uint64(fG))
	if 4611686018427387904 < uint64(fG) {
		fv = ja
		goto s
	}
	jI = 1
	jJ = jI - fG<<(uint(jI)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jJ
	bf = ja
	bg = J
	bi = jJ
	goto f
b7:
	jM = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jM
	jN = jM
	goto b8
b9:
	vG = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = vG
	jO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = jO
	cT = c + 8
	cU = c + 120
	fJ = jO
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn8103(m, cU, cT, c)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		i = v
		j = x
		k = cT
		l = cU
		n = c
		o = ap
		p = t
		q = z
		s = fJ
		r = 20
		goto a
	}
	goto cc
cd:
	jP = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jP
	jQ = jP
	goto ce
cg:
	*(*int64)(unsafe.Add(a, uint32(t))) = bj
	jf = base.I32_wrap_i64(bj)
	cV = jf & 1
	aI = jf
	goto ch
ci:
	if cV != 0 {
		bI = cV
		goto l
	}
	uI = base.B2i32(aI == 0)
	if aI == 0 {
		bI = uI
		goto l
	}
	fw = aI & 2
	if fw != 0 {
		bI = fw
		goto l
	}
	fx = fw
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4361(m, x, aI)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		i = v
		j = x
		k = fx
		l = aI
		n = c
		o = ap
		p = t
		q = z
		s = bj
		r = 21
		goto a
	}
	goto cl
cm:
	uM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = uM
	uN = *(*int32)(unsafe.Add(a, _consts[73]))
	bJ = uN
	goto cn
co:
	jg = uO
	goto cp
cq:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(h == 22) != 0 {
		goto gx
	}
	fy = bJ
gy:
	uS = m.G1
	if uS == 0 {
		goto gz
	}
gA:
	cW = fy
	goto cr
gx:
	m.StepsLeft = b - 1
	uQ = Fn7829(m, 16935507, 4)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		i = v
		j = bJ
		k = bI
		l = aI
		n = c
		o = ap
		p = t
		q = z
		s = bj
		r = 22
		goto a
	}
	fy = uQ
	goto gy
gz:
	*(*int32)(unsafe.Add(a, _consts[73])) = fy
	goto gA
cs:
	fz = 1
	fA = c + 120
	cX = t + 28
	goto ct
cu:
	uV = m.G1
	if uV == 2 {
		goto gB
	}
	cZ = v
	fB = cW
	fC = 1
	fD = fA
gC:
	u4 = m.G1
	u5 = m.G1
	if u5 == 2 {
		goto gD
	}
	jh = 0
gE:
	if base.B2i32(u4 == 0)|base.B2i32(jh == 0) != 0 {
		goto gF
	}
	jj = cZ
gG:
	ve = m.G1
	if ve == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	vo = m.G1
	if vo == 1 {
		i = v
		j = cW
		k = fz
		l = fA
		n = c
		o = ap
		p = cX
		q = z
		s = bj
		r = 23
		goto a
	}
	fE = jk
	goto cv
gB:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 16
	uZ = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	u1 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	u3 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = u0
	fB = u1
	fC = u2
	fD = u3
	goto gC
gI:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = ji
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fD
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 16
	jk = 0
	goto Y
gD:
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 - 4
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	jh = vb
	goto gE
gF:
	ji = 0
	m.StepsLeft = b - 1
	vc = Fn8528(m, cZ, fB, fC, fD, 10, ji)
	a = m.M
	b = m.StepsLeft
	vd = m.G1
	if vd == 1 {
		goto gI
	}
	jj = vc
	goto gG
gH:
	jk = jj
	goto Y
cw:
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if fE&-3 != 0 {
		goto gJ
	}
	jl = 0
gK:
	if fE != 10 {
		goto gL
	}
	jm = 0
gM:
	vr = vq&63999 | jm
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(vr)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 108
	goto cx
gJ:
	jl = 512
	goto gK
gL:
	jm = jl
	goto gM
cz:
	m.G0 = jo + 128
	m.StepsLeft = b
	return jn
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, ge, gf, gg, gh, gi, H, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, b, f, g, e, d, dJ, dK, cO, B, C, dL, z, gw int32
	var gx, gy, gz, gA, gB, gC, h, gD, gE, dM, dN, gF, bI, az, an, gG int32
	var dO, cP, gH, gI, gJ, gK, gL, dP, gM, gN, aA, dQ, gO, gP, gQ, gR int32
	var gS, gT, gU, dR, gV, aZ, dS, gW, dT, gX, cQ, gY, dU, gZ, g0, dV int32
	var g1, dW, g2, g3, dX, cR, g4, g5, g6, g7, g8, g9, ha, dY, hb, hc int32
	var hd, cS, he, cT, hf, hg, A, hh, aB, bJ, hi, dZ, d0, d1, d2, cU int32
	var bK, hj, d3, hk, hl, a0, hm, hn, ho, a1, a2, hp, bL, d4, cV, Y int32
	var hq, cW, hr, hs, ht, hu, hv, d5, hw, hx, aC, d6, hy, hz, hA, hB int32
	var hC, hD, hE, d7, hF, a3, d8, hG, d9, hH, cX, hI, ea, hJ, hK, eb int32
	var hL, ec, hM, hN, ed, cY, hO, hP, hQ, hR, hS, hT, hU, ee, hV, hW int32
	var hX, cZ, hY, c0, hZ, aD, h0, h1, ef, a4, ao, h2, h3, eg, eh, h4 int32
	var a5, aE, N, h5, ap, h6, ei, ej, ek, h7, bM, c1, bN, h8, h9, ia int32
	var ib, el, K, aF, aG, ic, bO, id, em, bP, ie, ig, ih, en, ii, eo int32
	var ep, c2, bQ, ij, eq, er, c3, c4, c5, c6, bR, ik, es, et, bS, aH int32
	var a6, bT, il, c7, bU, c8, im, in, io, ip, eu, bV, c9, iq, ev, ew int32
	var ex, ey, da, a7, a8, ir, bW, bX, is, ez, it, iu, O, iv, iw, ix int32
	var iy, iz, bY, Z, iA, iB, iC, iD, iE, a9, bZ, ba, b0, iF, eA, iG int32
	var iH, iI, iJ, iK, eB, iL, iM, b1, b2, iN, iO, iP, iQ, iR, iS, iT int32
	var eC, iU, iV, eD, eE, iW, eF, iX, iY, iZ, eG, i0, eH, i1, i2, i3 int32
	var i4, i5, i6, eI, i7, i8, i9, ja, jb, b3, b4, b5, b6, jc, jd, je int32
	var eJ, jf, eK, eL, eM, bb, db, dc, dd, jg, jh, eN, eO, eP, eQ, aq int32
	var b7, aI, b8, bc, ji, aa, jj, ar, jk, eR, eS, jl, b9, ca, de, jm int32
	var jn, jo, jp, eT, aJ, aK, aL, jq, eU, df, dg, dh, aM, aN, jr, di int32
	var cb, dj, as, eV, js, eW, eX, eY, eZ, e0, e1, e2, bd, be, at, P int32
	var Q, jt, bf, ju, e3, jv, cc, jw, cd, bg, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, F, R, G, S, T, i, j, jx, jy, fc, jz, I, y, D int32
	var jA, jB, fd, ce, jC, jD, jE, cf, jF, jG, bh, fe, jH, jI, jJ, cg int32
	var jK, jL, jM, U, jN, jO, ff, fg, fh, fi, bi, jP, dk, jQ, jR, fj int32
	var jS, jT, jU, bj, bk, bl, bm, jV, jW, jX, dl, aO, aP, au, aQ, jY int32
	var fk, ch, jZ, j0, j1, ci, av, aR, aS, aT, ab, aw, aU, aV, j2, fl int32
	var dm, j3, j4, j5, dn, cj, bn, ck, cl, cm, cn, co, cp, j6, cq, j7 int32
	var j8, j9, fm, cr, bo, bp, bq, ax, br, bs, bt, bu, ka, fn, fo, fp int32
	var fq, do, dp, ac, dq, bv, bw, bx, kb, fr, kc, by, cs, kd, ke, kf int32
	var kg, bz, bA, bB, bC, kh, ki, kj, L, ct, aW, kk, kl, dr, fs, cu int32
	var km, ds, dt, kn, ko, du, dv, ft, fu, kp, fv, cv, fw, cw, bD, cx int32
	var cy, dw, dx, dy, dz, cz, kq, kr, cA, cB, cC, cD, cE, cF, cG, ks int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, kt, fH, ad, ae, af, ag int32
	var ah, V, ai, aj, ak, al, ku, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, kv, fS, kw, kx, ky, kz, kA, kB, kC, fT, kD, kE, kF, kG, kH int32
	var kI, kJ, fU, kK, kL, dA, kM, fV, fW, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, fX, kV, kW, kX, kY, kZ, k0, k1, l, n, o, p, q, r, s int32
	var t, u, v, w, k2, k3, k4, k5, k6, k7, J, k8, k9, la int32
	var lb, E, lc, cH, dB, fY, dC, ld, fZ, bE, f0, f1, bF, le, f2, cI int64
	var f3, cJ, lf, f4, f5, f6, aX, f7, dD, dE, lg, cK, dF, lh, f8, dG int64
	var f9, dH, li, ga, ay, cL, lj, cM, lk, gb, W, dI, k, aY, cN, bG int64
	var bH, gc, am, gd, x int64
	_ = kN
	X = 0
	ge = m.G1
	if ge == 2 {
		goto y
	}
	b = l0
	f = l1
	g = l2
	e = l3
	d = l4
	dJ = X
	dK = X
	cO = X
	B = X
	C = X
	dL = X
	z = X
	E = 0
z:
	gw = m.G1
	if gw == 2 {
		goto A
	}
	h = X
B:
	gD = m.G1
	if gD == 0 {
		goto C
	}
	bI = dJ
	az = dK
	an = dL
D:
	gG = m.G1
	dO = 0
	if base.B2i32(gG == dO)|base.B2i32(h == dO) != 0 {
		goto E
	}
	cT = bI
F:
	hf = m.G1
	if hf == 0 {
		goto G
	}
	A = cO
H:
	hh = m.G1
	if hh == 0 {
		goto I
	}
	cU = cT
	bK = az
J:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	hl = m.G1
	if hl != 0 {
		goto M
	}
	a0 = base.B2i32(g != 2)
N:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
P:
	ho = m.G1
	if ho == 0 {
		goto Q
	}
	a1 = a0
	a2 = bK
d:
	hp = m.G1
	if hp == 0 {
		goto R
	}
	cV = a1
	Y = a2
S:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	c0 = cV
U:
	hZ = m.G1
	if hZ == 0 {
		goto V
	}
	a4 = c0
	ao = A
W:
	h2 = m.G1
	if h2 == 0 {
		goto X
	}
	a5 = a4
	aE = Y
	N = ao
	cH = E
Y:
	h5 = m.G1
	if h5 == 0 {
		goto Z
	}
	bM = aE
	c1 = B
	bN = C
	dC = cH
aa:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	ia = m.G1
	if ia == 0 {
		goto ad
	}
	el = bM
	fZ = dC
ae:
	K = el
	aF = c1
	aG = bN
	bE = fZ
g:
	ic = m.G1
	if ic == 0 {
		goto af
	}
	bO = a5
	bF = bE
ag:
	id = m.G1
	if id == 0 {
		goto ah
	}
	bP = bO
ai:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	eo = bP
	ep = K
	f2 = bF
am:
	c2 = eo
	bQ = ep
	cI = f2
m:
	ij = m.G1
	if ij == 0 {
		goto an
	}
	c3 = c2
	c4 = bQ
	c5 = N
	c6 = aF
	bR = aG
	cJ = cI
n:
	ik = m.G1
	if ik == 0 {
		goto ao
	}
	bS = c3
	aH = c4
	a6 = c5
	bT = c6
ap:
	il = m.G1
	if il == 0 {
		goto aq
	}
	bU = a6
	c8 = bT
ar:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
at:
	io = m.G1
	if io == 0 {
		goto au
	}
	eu = bU
av:
	bV = eu
	c9 = c8
o:
	iq = m.G1
	if iq == 0 {
		goto aw
	}
	ew = bV
	f6 = cJ
ax:
	ex = bS
	ey = aH
	da = ew
	a7 = c9
	a8 = bR
	aX = f6
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	bW = ex
	bX = ey
aA:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	O = da
aC:
	iv = m.G1
	if iv == 0 {
		goto aD
	}
	bY = bW
	Z = bX
aE:
	iA = m.G1
	if iA == 0 {
		goto aF
	}
	a9 = bY
	bZ = a7
	ba = a8
	b0 = z
aG:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
aI:
	jb = m.G1
	if jb == 0 {
		goto aJ
	}
	b3 = a9
	b4 = Z
	b5 = bZ
	b6 = b0
	dD = aX
aK:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	je = m.G1
	if je == 0 {
		goto aN
	}
	eK = b3
	eL = b4
aO:
	eM = eK
	bb = eL
	db = b5
	dc = ba
	dd = b6
	dE = dD
aP:
	jg = m.G1
	if jg == 0 {
		goto aQ
	}
	aq = eM
	b7 = bb
	aI = db
	b8 = dc
	bc = dd
	cK = dE
aR:
	ji = m.G1
	if ji == 0 {
		goto aS
	}
	b9 = b7
	ca = aI
	de = b8
	dH = cK
aT:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 10) != 0 {
		goto aU
	}
aV:
	jo = m.G1
	if jo == 0 {
		goto aW
	}
	eT = b9
	ga = dH
aX:
	aJ = eT
	aK = ca
	aL = de
	ay = ga
e:
	jq = m.G1
	if jq == 0 {
		goto aY
	}
	df = aq
	dg = aJ
	dh = aK
	aM = aL
	aN = bc
	cL = ay
p:
	jr = m.G1
	if jr == 0 {
		goto aZ
	}
	e0 = df
	e1 = dg
	e2 = dh
	gb = cL
a0:
	bd = e0
	be = e1
	at = e2
	P = aM
	Q = aN
	W = gb
f:
	jt = m.G1
	if jt == 0 {
		goto a1
	}
	e7 = e
	e8 = bd
	e9 = be
	fa = O
	fb = at
a2:
	F = e7
	R = e8
	G = e9
	S = fa
	T = fb
	i = P
	j = Q
	k = W
b:
	jx = m.G1
	if jx == 0 {
		goto a3
	}
	I = R
	y = S
	D = T
a4:
	jA = m.G1
	if jA == 0 {
		goto a5
	}
	ce = g
a6:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(h == 11) != 0 {
		goto a7
	}
a8:
	jE = m.G1
	if jE == 0 {
		goto a9
	}
	cf = ce
h:
	jF = m.G1
	jG = m.G1
	if jG != 0 {
		goto ba
	}
	bh = base.B2i32(y != 30)
bb:
	if bh != 0 {
		goto bc
	}
	fe = 1
bd:
	if fe != 0 {
		goto be
	}
	dl = bh
	aO = F
	aP = d
	au = I
	aQ = G
bf:
	jY = m.G1
	if jY == 0 {
		goto bg
	}
	ch = dl
bh:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(h == 15) != 0 {
		goto bi
	}
bj:
	j1 = m.G1
	if j1 == 0 {
		dn = ch
		cj = aO
		bn = aP
		ck = au
		cl = aQ
		cm = y
		cn = D
		co = i
		cp = j
		cN = k
		goto q
	}
	ci = ch
	av = aO
	aR = aP
	aS = au
	aT = aQ
	ab = y
	aw = D
	aU = i
	aV = j
	aY = k
r:
	j2 = m.G1
	if j2 == 0 {
		goto bk
	}
	dm = ci
bl:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 16) != 0 {
		goto bm
	}
bn:
	j5 = m.G1
	if j5 == 0 {
		goto bo
	}
bp:
	dn = dm
	cj = av
	bn = aR
	ck = aS
	cl = aT
	cm = ab
	cn = aw
	co = aU
	cp = aV
	cN = aY
q:
	j6 = m.G1
	if j6 != 0 {
		goto bq
	}
	cq = (bn + 1) & 65535
br:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 17) != 0 {
		goto bs
	}
	fm = cl
bt:
	cr = cq
	bo = cj
	bp = bn
	bq = ck
	ax = fm
	br = cm
	bs = cn
	bt = co
	bu = cp
	bG = cN
i:
	ka = m.G1
	if ka == 0 {
		goto bu
	}
	fo = cr
bv:
	fp = fo
	fq = bo
	do = bp
	dp = bq
	ac = ax
	dq = br
	bv = bs
	bw = bt
	bx = bu
	bH = bG
bw:
	kb = m.G1
	if kb == 0 {
		goto bx
	}
	by = fp
	cs = fq
by:
	kd = m.G1
	if kd == 0 {
		goto bz
	}
	bz = cs
	bA = do
	bB = dp
	bC = dq
bA:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(h == 18) != 0 {
		goto bB
	}
bC:
	kj = m.G1
	if kj == 0 {
		goto bD
	}
	cx = b
	cy = by
	dw = bz
	dx = bA
	dy = bB
	dz = bC
	cz = bv
bE:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 19) != 0 {
		goto bF
	}
bG:
	cA = cx
	cB = cy
	cC = dw
	cD = dx
	cE = dy
	cF = dz
	cG = cz
j:
	ks = m.G1
	if ks == 0 {
		goto bH
	}
bI:
	fx = cA
	fy = cB
	fz = cC
	fA = cD
	fB = cE
	fC = ac
	fD = cF
	fE = cG
	fF = bw
	fG = bx
	gc = bH
bJ:
	kt = m.G1
	if kt != 0 {
		goto bK
	}
	fH = 1
bL:
	ad = fx
	ae = fy
	af = fz
	ag = fA
	ah = fB
	V = fH
	ai = fD
	aj = fE
	ak = fF
	al = fG
	am = gc
c:
	ku = m.G1
	if ku == 0 {
		goto bM
	}
	fI = ad
	fJ = ae
	fK = af
	fL = ag
	fM = ah
	fN = V
	fO = ai
	fP = aj
	fQ = ak
	fR = al
	gd = am
bN:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(h == 20) != 0 {
		goto bO
	}
bP:
	k1 = m.G1
	if k1 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 56
	gi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	gk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+28))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+32))
	lb = *(*int64)(unsafe.Add(a, uint32(H)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(H)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(H)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b = gj
	f = gv
	g = gk
	e = gl
	d = gm
	dJ = gn
	dK = gp
	cO = gq
	B = gr
	C = gs
	dL = gt
	z = gu
	E = lb
	goto z
a:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = w
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(J)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = v
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 56
	m.StepsLeft = c
	return 0
A:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	h = gC
	goto B
C:
	gE = m.G0
	dM = gE - 16
	m.G0 = dM
	dN = b + 196
	gF = *(*int32)(unsafe.Add(a, uint32(dN)))
	bI = gF
	az = dN
	an = dM
	goto D
E:
	cP = 0
	gH = m.G1
	if gH == 2 {
		goto bR
	}
	aA = bI
	dQ = cP
bS:
	gO = m.G1
	if gO == 2 {
		goto bT
	}
	dR = cP
bU:
	gV = m.G1
	if gV == 0 {
		goto bV
	}
	aZ = dQ
	dS = cP
bW:
	gW = m.G1
	if gW == 0 {
		goto bX
	}
	cQ = aA
bY:
	gY = m.G1
	dU = 0
	if base.B2i32(gY == dU)|base.B2i32(dR == dU) != 0 {
		goto bZ
	}
b0:
	g0 = m.G1
	if g0 == 0 {
		goto b1
	}
	dV = cQ
b2:
	g1 = m.G1
	if g1 == 0 {
		goto b3
	}
	dW = dV
b4:
	g2 = m.G1
	if g2 == 0 {
		goto b5
	}
	dX = aZ
b6:
	cR = dX
s:
	g4 = m.G1
	if g4 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	he = m.G1
	if he == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bI
		r = az
		s = cO
		t = B
		u = C
		v = z
		x = E
		w = 0
		goto a
	}
	cT = cS
	goto F
bR:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dP)))
	gN = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	aA = gM
	dQ = gN
	goto bS
b8:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = cQ
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = aZ
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	cS = 0
	goto k
bT:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dR = gU
	goto bU
bV:
	aZ = 0
	dS = aA - 1
	goto bW
bX:
	switch dS {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		cR = aZ
		goto s
	default:
		dW = aA
		goto b4
	case 26, 156, 158, 159, 160, 161, 162, 163:
		dV = aA
		goto b2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aA*12)+uint32(_consts[74])))
	gX = base.B2i32(dT == 0)
	if dT == 0 {
		cR = aZ
		goto s
	}
	cQ = gX
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto b8
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	cS = 1
	goto k
b5:
	g3 = *(*int32)(unsafe.Add(a, uint32(dW*12)+uint32(_consts[74])))
	dX = base.B2i32(g3 == 0)
	goto b6
b7:
	cS = cR
	goto k
G:
	hg = *(*int32)(unsafe.Add(a, uint32(az)))
	A = hg
	goto H
I:
	if cT == 0 {
		goto b9
	}
	d0 = base.B2i32(A != 129)
	if A != 129 {
		a1 = d0
		a2 = az
		goto d
	}
	d1 = d0
	d2 = az
ca:
	cU = d1
	bK = d2
	goto J
b9:
	aB = 0
	bJ = A - 129
	switch bJ {
	case 0:
		d1 = bJ
		d2 = aB
		goto ca
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35:
		ad = b
		ae = g
		af = e
		ag = d
		ah = bJ
		V = aB
		ai = A
		aj = B
		ak = C
		al = z
		am = E
		goto c
	case 29, 36, 37:
		a1 = bJ
		a2 = aB
		goto d
	default:
	}
	hi = base.B2i32(A == 6)
	if A == 6 {
		a1 = hi
		a2 = aB
		goto d
	}
	dZ = base.B2i32(A != 85)
	if A != 85 {
		ad = b
		ae = g
		af = e
		ag = d
		ah = dZ
		V = aB
		ai = A
		aj = B
		ak = C
		al = z
		am = E
		goto c
	}
	a1 = dZ
	a2 = aB
	goto d
K:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	d3 = 1
	hk = m.G1
	if hk == d3 {
		l = b
		n = g
		o = e
		p = d
		q = cU
		r = bK
		s = A
		t = B
		u = C
		v = z
		x = E
		w = d3
		goto a
	}
	goto L
M:
	a0 = cU
	goto N
O:
	m.StepsLeft = c - 1
	Fn9408(m, b, f, a0, e, d)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a0
		r = bK
		s = A
		t = B
		u = C
		v = z
		x = E
		w = 2
		goto a
	}
	goto P
Q:
	F = e
	R = a0
	G = 1
	S = A
	T = B
	i = C
	j = z
	k = E
	goto b
R:
	bL = 0
	d4 = base.B2i32(e&1 == bL)
	if e&1 == bL {
		F = e
		R = d4
		G = bL
		S = A
		T = B
		i = C
		j = z
		k = E
		goto b
	}
	cV = d4
	Y = bL
	goto S
T:
	cW = 0
	hr = m.G1
	if hr == 2 {
		goto cb
	}
	aC = A
	d6 = cW
cc:
	hy = m.G1
	if hy == 2 {
		goto cd
	}
	d7 = cW
ce:
	hF = m.G1
	if hF == 0 {
		goto cf
	}
	a3 = d6
	d8 = cW
cg:
	hG = m.G1
	if hG == 0 {
		goto ch
	}
	cX = aC
ci:
	hI = m.G1
	ea = 0
	if base.B2i32(hI == ea)|base.B2i32(d7 == ea) != 0 {
		goto cj
	}
ck:
	hK = m.G1
	if hK == 0 {
		goto cl
	}
	eb = cX
cm:
	hL = m.G1
	if hL == 0 {
		goto cn
	}
	ec = eb
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	ed = a3
cq:
	cY = ed
t:
	hO = m.G1
	if hO == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hY = m.G1
	if hY == 1 {
		l = b
		n = g
		o = e
		p = d
		q = cV
		r = Y
		s = A
		t = B
		u = C
		v = z
		x = E
		w = 3
		goto a
	}
	c0 = cZ
	goto U
cb:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 8
	hv = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(d5)))
	hx = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	aC = hw
	d6 = hx
	goto cc
cs:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cX
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = a3
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 8
	cZ = 0
	goto l
cd:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	d7 = hE
	goto ce
cf:
	a3 = 0
	d8 = aC - 1
	goto cg
ch:
	switch d8 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		cY = a3
		goto t
	default:
		ec = aC
		goto co
	case 26, 156, 158, 159, 160, 161, 162, 163:
		eb = aC
		goto cm
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[74])))
	hH = base.B2i32(d9 == 0)
	if d9 == 0 {
		cY = a3
		goto t
	}
	cX = hH
	goto ci
cj:
	m.StepsLeft = c - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto cs
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	cZ = 1
	goto l
cp:
	hN = *(*int32)(unsafe.Add(a, uint32(ec*12)+uint32(_consts[74])))
	ed = base.B2i32(hN == 0)
	goto cq
cr:
	cZ = cY
	goto l
V:
	if c0 == 0 {
		goto ct
	}
cu:
	ef = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a4 = ef - 30
	ao = ef
	goto W
ct:
	aD = A - 158
	h0 = base.B2i32(8 < uint32(aD))
	if 8 < uint32(aD) {
		F = e
		R = h0
		G = Y
		S = aD
		T = B
		i = C
		j = z
		k = E
		goto b
	}
	h1 = base.B2i32(int32(1)<<(uint(aD)%32)&385 == 0)
	if int32(1)<<(uint(aD)%32)&385 == 0 {
		F = e
		R = h1
		G = Y
		S = aD
		T = B
		i = C
		j = z
		k = E
		goto b
	}
	goto cu
X:
	switch a4 {
	case 0:
		F = e
		R = a4
		G = Y
		S = ao
		T = B
		i = C
		j = z
		k = E
		goto b
	case 1, 2:
		c3 = a4
		c4 = Y
		c5 = ao
		c6 = B
		bR = C
		cJ = E
		goto n
	case 3, 4:
		goto cv
	default:
	}
	h3 = base.B2i32(3 <= uint32(ao-129))
	if 3 <= uint32(ao-129) {
		c3 = h3
		c4 = Y
		c5 = ao
		c6 = B
		bR = C
		cJ = E
		goto n
	}
cv:
	eg = b + 88
	lc = *(*int64)(unsafe.Add(a, uint32(eg)))
	eh = b + 96
	h4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	a5 = eh
	aE = h4
	N = eg
	cH = lc
	goto Y
Z:
	if aE == 0 {
		goto cw
	}
	ap = aE - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ap
	dB = int64(uint64(cH) >> 1)
	*(*int64)(unsafe.Add(a, uint32(N))) = dB
	h6 = base.B2i32(ap == 0)
	if ap == 0 {
		K = aE
		aF = ap
		aG = h6
		bE = dB
		goto g
	}
	ei = ap & 63
	if ei != 0 {
		K = aE
		aF = ap
		aG = ei
		bE = dB
		goto g
	}
	ej = b + 88
	ek = int32(uint32(ap) >> 3)
	h7 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fY = *(*int64)(unsafe.Add(a, uint32(ek+h7-8)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = fY
	bM = b + 16
	c1 = ek
	bN = ej
	dC = fY
	goto aa
cw:
	K = 1
	aF = B
	aG = C
	bE = cH
	goto g
ab:
	m.StepsLeft = c - 1
	Fn9252(m, bM, N)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a5
		r = bM
		s = N
		t = c1
		u = bN
		v = z
		x = dC
		w = 4
		goto a
	}
	goto ac
ad:
	ld = *(*int64)(unsafe.Add(a, uint32(bN)))
	ib = *(*int32)(unsafe.Add(a, uint32(b+96)))
	el = ib + 1
	fZ = ld
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(a5))) = K
	f0 = 1
	f1 = bE<<(uint(f0)%64) | f0
	*(*int64)(unsafe.Add(a, uint32(N))) = f1
	bO = base.B2i32(K == 0)
	bF = f1
	goto ag
ah:
	if bO != 0 {
		c2 = bO
		bQ = K
		cI = bF
		goto m
	}
	em = K & 63
	if em != 0 {
		c2 = em
		bQ = K
		cI = bF
		goto m
	}
	bP = b + 16
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn9252(m, bP, N)
	a = m.M
	c = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bP
		r = K
		s = N
		t = aF
		u = aG
		v = z
		x = bF
		w = 5
		goto a
	}
	goto ak
al:
	le = *(*int64)(unsafe.Add(a, uint32(b+88)))
	en = b + 96
	ii = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	ep = ii
	f2 = le
	goto am
an:
	eq = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = eq
	er = b + 88
	f3 = cI << 1
	*(*int64)(unsafe.Add(a, uint32(er))) = f3
	ex = er
	ey = eq
	da = N
	a7 = aF
	a8 = aG
	aX = f3
	goto ay
ao:
	es = b + 96
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bS = es
	aH = b + 88
	a6 = et
	bT = base.B2i32(et == 0)
	goto ap
aq:
	if bT != 0 {
		bV = a6
		c9 = bT
		goto o
	}
	c7 = a6 & 63
	if c7 != 0 {
		bV = a6
		c9 = c7
		goto o
	}
	bU = b + 16
	c8 = c7
	goto ar
as:
	m.StepsLeft = c - 1
	Fn9252(m, bU, aH)
	a = m.M
	c = m.StepsLeft
	in = m.G1
	if in == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bS
		r = aH
		s = bU
		t = c8
		u = bR
		v = z
		x = cJ
		w = 6
		goto a
	}
	goto at
au:
	ip = *(*int32)(unsafe.Add(a, uint32(b+96)))
	eu = ip
	goto av
aw:
	ev = bV + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ev
	lf = *(*int64)(unsafe.Add(a, uint32(aH)))
	f4 = 1
	f5 = lf<<(uint(f4)%64) | f4
	*(*int64)(unsafe.Add(a, uint32(aH))) = f5
	ew = ev
	f6 = f5
	goto ax
az:
	bW = base.B2i32(g != 2)
	bX = (d + 1) & 65535
	goto aA
aB:
	ez = 1
	m.StepsLeft = c - 1
	it = Fn9324(m, b, f, bW, ez, 0, bX)
	a = m.M
	c = m.StepsLeft
	iu = m.G1
	if iu == ez {
		l = b
		n = g
		o = e
		p = d
		q = bW
		r = bX
		s = da
		t = a7
		u = a8
		v = z
		x = aX
		w = 7
		goto a
	}
	O = it
	goto aC
aD:
	iw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if iw == 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 2
u:
	iy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	iz = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bY = base.B2i32(iz != 3)
	Z = iy
	goto aE
cx:
	if g == 2 {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if ix == 0 {
		goto u
	}
	goto cy
aF:
	if bY != 0 {
		eM = bY
		bb = Z
		db = a7
		dc = a8
		dd = z
		dE = aX
		goto aP
	}
	iB = base.B2i32(Z == 19)
	if Z == 19 {
		df = iB
		dg = Z
		dh = a7
		aM = a8
		aN = z
		cL = aX
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iD = *(*int32)(unsafe.Add(a, uint32(b+192)))
	iE = *(*int32)(unsafe.Add(a, uint32(b+188)))
	a9 = iE
	bZ = iC
	ba = iD
	b0 = an + 8
	goto aG
aH:
	eA = 0
	iG = m.G1
	if iG == 2 {
		goto cz
	}
	b1 = b0
	b2 = Z
cA:
	iN = m.G1
	if iN == 2 {
		goto cB
	}
	eC = eA
cC:
	iU = m.G1
	iV = m.G1
	if iV != 0 {
		goto cD
	}
	eD = base.B2i32(4294967125 < uint32(b2-171))
cE:
	if eD != 0 {
		goto cF
	}
	eE = 1
cG:
	if eE != 0 {
		goto cH
	}
cI:
	iZ = m.G1
	if iZ == 0 {
		goto cJ
	}
v:
	ja = m.G1
	if ja == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a9
		r = Z
		s = O
		t = bZ
		u = ba
		v = b0
		x = aX
		w = 8
		goto a
	}
	goto aI
cz:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(eB)))
	iM = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	b1 = iL
	b2 = iM
	goto cA
cK:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = b1
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = b2
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 8
	goto v
cB:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	eC = iT
	goto cC
cD:
	eD = eA
	goto cE
cF:
	eE = iU
	goto cG
cH:
	iW = m.G1
	eF = 0
	if base.B2i32(iW == eF)|base.B2i32(eC == eF) != 0 {
		goto cL
	}
cM:
	iY = m.G1
	if iY == 0 {
		goto cN
	}
	goto cI
cL:
	m.StepsLeft = c - 1
	Fn9640(m, 16979541, 16906655, 723, 16858389)
	a = m.M
	c = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cK
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	eG = b2 << 1
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+uint32(_consts[75]))))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+uint32(_consts[76]))))
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = i0 - eH
	*(*int32)(unsafe.Add(a, uint32(b1))) = eH + 18098688
	goto v
aJ:
	f7 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = f7
	b3 = ba - a9
	b4 = b + 4
	b5 = a9 - bZ
	b6 = b + 276
	dD = f7
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn9118(m, b4, b6, b5, b3, 90, an)
	a = m.M
	c = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		l = b
		n = g
		o = e
		p = d
		q = b3
		r = b4
		s = O
		t = b5
		u = ba
		v = b6
		x = dD
		w = 9
		goto a
	}
	goto aM
aN:
	eJ = b + 196
	jf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = jf
	goto aO
aQ:
	jh = base.B2i32(bb&-2 != 30)
	if bb&-2 != 30 {
		df = jh
		dg = bb
		dh = db
		aM = dc
		aN = dd
		cL = dE
		goto p
	}
	eN = b + 88
	lg = *(*int64)(unsafe.Add(a, uint32(eN)))
	eO = b + 96
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = 0
	aq = eN
	b7 = eQ
	aI = eP
	b8 = base.B2i32(eP == eQ)
	bc = eO
	cK = lg
	goto aR
aS:
	if b8 != 0 {
		aJ = b7
		aK = aI
		aL = b8
		ay = cK
		goto e
	}
	dF = int64(uint64(cK) >> 1)
	*(*int64)(unsafe.Add(a, uint32(aq))) = dF
	aa = aI - 1
	if aa == 0 {
		goto w
	}
	if aa&63 != 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b+104)))
	lh = *(*int64)(unsafe.Add(a, uint32(jj+int32(uint32(aa)>>3)-8)))
	f8 = lh
cO:
	ar = aI - 2
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ar
	dG = int64(uint64(f8) >> 1)
	*(*int64)(unsafe.Add(a, uint32(b+88))) = dG
	jk = base.B2i32(ar == 0)
	if ar == 0 {
		aJ = ar
		aK = jk
		aL = aa
		ay = dG
		goto e
	}
	eR = ar & 63
	if eR != 0 {
		aJ = ar
		aK = eR
		aL = aa
		ay = dG
		goto e
	}
	eS = b + 88
	jl = *(*int32)(unsafe.Add(a, uint32(b+104)))
	f9 = *(*int64)(unsafe.Add(a, uint32(jl+int32(uint32(ar)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = f9
	b9 = b + 16
	ca = eS
	de = aa
	dH = f9
	goto aT
w:
	if aa == 0 {
		aJ = b7
		aK = aI
		aL = aa
		ay = dF
		goto e
	}
	f8 = dF
	goto cO
aU:
	m.StepsLeft = c - 1
	Fn9252(m, b9, aq)
	a = m.M
	c = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		l = b
		n = g
		o = e
		p = d
		q = aq
		r = b9
		s = O
		t = ca
		u = de
		v = bc
		x = dH
		w = 10
		goto a
	}
	goto aV
aW:
	li = *(*int64)(unsafe.Add(a, uint32(ca)))
	jp = *(*int32)(unsafe.Add(a, uint32(b+96)))
	eT = jp
	ga = li
	goto aX
aY:
	eU = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	*(*int64)(unsafe.Add(a, uint32(aq))) = ay << 1
	bd = aq
	be = eU
	at = aK
	P = aL
	Q = bc
	W = ay
	goto f
aZ:
	di = b + 96
	cb = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = base.B2i32(cb == 0)
	if cb == 0 {
		bd = di
		be = cb
		at = dj
		P = aM
		Q = aN
		W = cL
		goto f
	}
	as = cb - 1
	*(*int32)(unsafe.Add(a, uint32(di))) = as
	eV = b + 88
	lj = *(*int64)(unsafe.Add(a, uint32(eV)))
	cM = int64(uint64(lj) >> 1)
	*(*int64)(unsafe.Add(a, uint32(eV))) = cM
	js = base.B2i32(as == 0)
	if as == 0 {
		bd = js
		be = as
		at = dj
		P = aM
		Q = aN
		W = cM
		goto f
	}
	eW = as & 63
	if eW != 0 {
		bd = eW
		be = as
		at = dj
		P = aM
		Q = aN
		W = cM
		goto f
	}
	eX = b + 88
	eY = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eZ = eY + int32(uint32(as)>>3) - 8
	lk = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(eX))) = lk
	e0 = eX
	e1 = eZ
	e2 = eY
	gb = cM
	goto a0
a1:
	bf = 1
	ju = base.B2i32(O != 3)
	if O != 3 {
		F = e
		R = ju
		G = bf
		S = O
		T = at
		i = P
		j = Q
		k = W
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	jv = base.B2i32(e3 != 85)
	if e3 != 85 {
		F = e
		R = jv
		G = bf
		S = O
		T = at
		i = P
		j = Q
		k = W
		goto b
	}
	cc = b + 88
	dI = *(*int64)(unsafe.Add(a, uint32(cc)))
	jw = base.B2i32(dI&1 == 0)
	if dI&1 == 0 {
		goto cP
	}
	cd = e
cQ:
	bg = f + 44
	if g != 0 {
		goto x
	}
	if dI&1 == 0 {
		goto x
	}
	e4 = 85
	e5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	e6 = base.B2i32(e5 == 0)
	if e5 == 0 {
		ad = b
		ae = e6
		af = cd
		ag = d
		ah = cc
		V = bf
		ai = e4
		aj = bg
		ak = P
		al = Q
		am = W
		goto c
	}
	ci = e6
	av = cd
	aR = d
	aS = cc
	aT = bf
	ab = e4
	aw = bg
	aU = P
	aV = Q
	aY = W
	goto r
cP:
	cd = 0
	goto cQ
x:
	*(*int32)(unsafe.Add(a, uint32(bg))) = 3
	e7 = cd
	e8 = cc
	e9 = bf
	fa = jw
	fb = bg
	goto a2
a3:
	if g == 2 {
		ad = b
		ae = g
		af = F
		ag = d
		ah = R
		V = G
		ai = S
		aj = T
		ak = i
		al = j
		am = k
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	fc = f + 44
	jz = *(*int32)(unsafe.Add(a, uint32(fc)))
	I = jz
	y = jy
	D = fc
	goto a4
a5:
	if g != 0 {
		cf = g
		goto h
	}
	jB = base.B2i32(I == 0)
	if I == 0 {
		cf = jB
		goto h
	}
	fd = base.B2i32(y != 31)
	if y != 31 {
		cf = fd
		goto h
	}
	ce = fd
	goto a6
a7:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		l = b
		n = ce
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 11
		goto a
	}
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(D))) = 3
	dn = ce
	cj = F
	bn = d
	ck = I
	cl = G
	cm = y
	cn = D
	co = i
	cp = j
	cN = k
	goto q
ba:
	bh = cf
	goto bb
bc:
	fe = jF
	goto bd
be:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 12) != 0 {
		goto cR
	}
cS:
	jJ = m.G1
	if jJ != 0 {
		goto cT
	}
	cg = (d + 1) & 65535
cU:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 13) != 0 {
		goto cV
	}
	U = G
cW:
	jN = m.G1
	if jN == 0 {
		goto cX
	}
	bj = cg
	bk = F
	bl = d
	bm = I
cY:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 14) != 0 {
		goto cZ
	}
c0:
	jX = m.G1
	if jX == 0 {
		fp = bj
		fq = bk
		do = bl
		dp = bm
		ac = U
		dq = y
		bv = D
		bw = i
		bx = j
		bH = k
		goto bw
	}
	dl = bj
	aO = bk
	aP = bl
	au = bm
	aQ = U
	goto bf
cR:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		l = b
		n = bh
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 12
		goto a
	}
	goto cS
cT:
	cg = bh
	goto cU
cV:
	m.StepsLeft = c - 1
	jL = Fn9325(m, b, cg)
	a = m.M
	c = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		l = b
		n = cg
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 13
		goto a
	}
	U = jL
	goto cW
cX:
	if I != 0 {
		goto c1
	}
	fi = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = fi
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	jP = base.B2i32(bi == 0)
	if bi == 0 {
		cr = bi
		bo = jP
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bt = i
		bu = j
		bG = k
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if dk != 0 {
		cr = bi
		bo = dk
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bt = i
		bu = j
		bG = k
		goto i
	}
	if bi == 1 {
		goto c3
	}
c4:
	jT = *(*int32)(unsafe.Add(a, uint32(U+8)))
	jU = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bj = b + 4
	bk = b + 276
	bl = jT
	bm = jU
	goto cY
c1:
	jO = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ff = *(*int32)(unsafe.Add(a, uint32(jO*12)+uint32(_consts[74])))
	if 8 < uint32(ff) {
		goto c5
	}
	fg = 0
c6:
	if ff == 50 {
		goto c7
	}
	fh = fg
c8:
	fi = fh
	goto c2
c5:
	fg = 2
	goto c6
c7:
	fh = 5
	goto c8
c3:
	jQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ-4)))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(jR))))
	jS = base.B2i32(fj == 117)
	if fj == 117 {
		cr = jS
		bo = dk
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bt = i
		bu = j
		bG = k
		goto i
	}
	goto c4
cZ:
	m.StepsLeft = c - 1
	Fn9114(m, bj, bk, bl, bm, 24)
	a = m.M
	c = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		l = b
		n = bj
		o = bk
		p = bl
		q = bm
		r = U
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 14
		goto a
	}
	goto c0
bg:
	if au != 0 {
		ci = dl
		av = aO
		aR = aP
		aS = au
		aT = aQ
		ab = y
		aw = D
		aU = i
		aV = j
		aY = k
		goto r
	}
	fk = base.B2i32(y != 6)
	if y != 6 {
		ad = b
		ae = fk
		af = aO
		ag = aP
		ah = au
		V = aQ
		ai = y
		aj = D
		ak = i
		al = j
		am = k
		goto c
	}
	ch = fk
	goto bh
bi:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		l = b
		n = ch
		o = aO
		p = aP
		q = au
		r = aQ
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 15
		goto a
	}
	goto bj
bk:
	if av&4 == 0 {
		ad = b
		ae = ci
		af = av
		ag = aR
		ah = aS
		V = aT
		ai = ab
		aj = aw
		ak = aU
		al = aV
		am = aY
		goto c
	}
	fl = base.B2i32(ab != 85)
	if ab != 85 {
		ad = b
		ae = fl
		af = av
		ag = aR
		ah = aS
		V = aT
		ai = ab
		aj = aw
		ak = aU
		al = aV
		am = aY
		goto c
	}
	dm = fl
	goto bl
bm:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		l = b
		n = dm
		o = av
		p = aR
		q = aS
		r = aT
		s = ab
		t = aw
		u = aU
		v = aV
		x = aY
		w = 16
		goto a
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 4
	goto bp
bq:
	cq = dn
	goto br
bs:
	m.StepsLeft = c - 1
	j8 = Fn9325(m, b, cq)
	a = m.M
	c = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		l = b
		n = cq
		o = cj
		p = bn
		q = ck
		r = cl
		s = cm
		t = cn
		u = co
		v = cp
		x = cN
		w = 17
		goto a
	}
	fm = j8
	goto bt
bu:
	fn = base.B2i32(ax == 0)
	if ax == 0 {
		fx = b
		fy = fn
		fz = bo
		fA = bp
		fB = bq
		fC = ax
		fD = br
		fE = bs
		fF = bt
		fG = bu
		gc = bG
		goto bJ
	}
	fo = fn
	goto bv
bx:
	fr = f + 36
	kc = *(*int32)(unsafe.Add(a, uint32(fr)))
	by = fr
	cs = kc
	goto by
bz:
	if cs == 0 {
		goto c9
	}
da:
	kf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	kg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bz = b + 4
	bA = b + 276
	bB = kf
	bC = kg
	goto bA
c9:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	if ke != 1 {
		cA = b
		cB = by
		cC = cs
		cD = do
		cE = dp
		cF = dq
		cG = bv
		goto j
	}
	goto da
bB:
	m.StepsLeft = c - 1
	Fn9114(m, bz, bA, bB, bC, 6)
	a = m.M
	c = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		l = b
		n = by
		o = bz
		p = bA
		q = bB
		r = ac
		s = bC
		t = bv
		u = bw
		v = bx
		x = bH
		w = 18
		goto a
	}
	goto bC
bD:
	L = *(*int32)(unsafe.Add(a, uint32(by)))
	if L == 0 {
		cA = b
		cB = L
		cC = bz
		cD = bA
		cE = bB
		cF = bC
		cG = bv
		goto j
	}
	ct = f + 8
	aW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if aW != 0 {
		goto db
	}
	dr = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dr
	fs = dr
	cu = dr
dc:
	km = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ds = km + fs
	dt = f + 20
	kn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(kn+cu) < uint32(ds) {
		goto dd
	}
de:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ko == 140 {
		goto df
	}
	fv = cu
	cv = dt
	fw = ds
dg:
	if aW == -1 {
		fI = b
		fJ = L
		fK = fv
		fL = cv
		fM = fw
		fN = ac
		fO = aW
		fP = ct
		fQ = bw
		fR = bx
		gd = bH
		goto bN
	}
	cw = f + 12
	bD = *(*int32)(unsafe.Add(a, uint32(cw)))
	if bD&31 != 0 {
		goto dh
	}
	cx = b + 156
	cy = L
	dw = bD
	dx = cv
	dy = cw
	dz = aW
	cz = ct
	goto bE
db:
	kk = *(*int32)(unsafe.Add(a, uint32(L+8)))
	kl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	fs = kk
	cu = kl
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds - cu
	goto de
df:
	du = f + 24
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	ft = 32
	fu = dv&ft + ft
	kp = dv | fu
	*(*uint16)(unsafe.Add(a, uint32(du))) = uint16(kp)
	fv = dv
	cv = du
	fw = fu
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(bD))) = L
	*(*int32)(unsafe.Add(a, uint32(cw))) = bD + 4
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aW + 1
	cA = b
	cB = L
	cC = bD
	cD = cv
	cE = cw
	cF = aW
	cG = ct
	goto j
bF:
	m.StepsLeft = c - 1
	Fn9143(m, cx, cz, cy)
	a = m.M
	c = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		l = cx
		n = cy
		o = dw
		p = dx
		q = dy
		r = ac
		s = dz
		t = cz
		u = bw
		v = bx
		x = bH
		w = 19
		goto a
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = ac
	goto bI
bK:
	fH = fC
	goto bL
bM:
	m.G0 = an + 16
	m.StepsLeft = c
	return V
bO:
	fS = 0
	kw = m.G1
	if kw == 2 {
		goto di
	}
	fT = fS
dj:
	kD = m.G1
	if kD == 2 {
		goto dk
	}
	fU = fS
dl:
	kK = m.G1
	if kK == 0 {
		goto dm
	}
	dA = fT
dn:
	kM = m.G1
	fV = 0
	if base.B2i32(kM == fV)|base.B2i32(fU == fV) != 0 {
		goto do
	}
dp:
	kP = m.G1
	if kP == 0 {
		goto dq
	}
dr:
	k0 = m.G1
	if k0 == 1 {
		l = fI
		n = fJ
		o = fK
		p = fL
		q = fM
		r = fN
		s = fO
		t = fP
		u = fQ
		v = fR
		x = gd
		w = 20
		goto a
	}
	goto bP
di:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fT = kC
	goto dj
ds:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	fX = 4
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + fX
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = dA
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + fX
	goto dr
dk:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	fU = kJ
	goto dl
dm:
	kL = *(*int32)(unsafe.Add(a, _consts[77]))
	dA = kL
	goto dn
do:
	fW = 1
	m.StepsLeft = c - 1
	kN = Fn9715(m, 16999327, 33, fW, dA)
	a = m.M
	c = m.StepsLeft
	kO = m.G1
	if kO == fW {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, iK, iL, iM, iN, iO, D, iP, iQ, iR, iS, iT, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, C, bz, dM, fy, bf, fz, aA int32
	var fA, W, dN, fB, cf, X, Y, cg, ch, Z, aa, i7, i8, i9, ja, jb int32
	var jc, jd, g, je, jf, fC, fD, fE, jg, dO, bg, ab, jh, dP, ji, fF int32
	var dQ, jj, jk, aW, dR, dS, dT, dU, ci, dV, fG, dW, dX, jl, bh, dY int32
	var fH, jm, jn, cj, bA, fI, fJ, aB, jo, bB, dZ, ck, d0, fK, d1, d2 int32
	var jp, aC, d3, fL, cl, jq, d4, fM, jr, d5, cm, fN, fO, d6, d7, js int32
	var jt, ju, aX, d8, d9, ea, eb, cn, ec, fP, ed, ee, jv, bi, ef, fQ int32
	var jw, jx, co, bC, fR, fS, aY, jy, cp, eg, cq, eh, fT, ei, ej, jz int32
	var aZ, ek, jA, jB, el, cr, fU, fV, fW, fX, fY, fZ, aD, cs, bj, em int32
	var bk, bD, jC, f0, ct, cu, cv, jD, f1, jE, jF, en, f2, cw, jG, jH int32
	var jI, cx, cy, jJ, f3, jK, jL, c, e, f, bE, f4, d, bl, jM, cz int32
	var aE, aF, bm, jN, jO, cA, jP, f5, jQ, jR, bn, cB, cC, jS, jT, jU int32
	var a0, jV, jW, jX, bo, bF, jY, jZ, j0, ac, j1, j2, f6, j3, j4, eo int32
	var f7, j5, j6, f8, cD, f9, ga, gb, cE, bG, cF, cG, cH, cI, j7, gc int32
	var cJ, gd, ge, gf, gg, gh, gi, gj, gk, cK, cL, cM, aG, h, i, j8 int32
	var j9, gl, ka, bH, cN, ad, kb, kc, bI, kd, ke, kf, ep, kg, a1, eq int32
	var kh, ki, kj, kk, kl, km, kn, ko, gm, kp, gn, gp, kq, kr, gq, ks int32
	var kt, gr, ku, kv, gs, gt, kw, kx, ky, er, kz, gu, kA, kB, kC, kD int32
	var kE, kF, kG, bJ, kH, gv, cO, gw, kI, gx, es, gy, kJ, et, gz, gA int32
	var cP, bK, bL, eu, kK, gB, cQ, gC, ev, kL, S, gD, T, ak, U, gE int32
	var cR, N, bp, aH, bM, gF, kM, ew, ex, ey, gG, cS, aI, kN, ez, gH int32
	var gI, gJ, gK, kO, kP, kQ, cT, a2, cU, a3, kR, kS, kT, al, kU, kV int32
	var kW, cV, kX, kY, kZ, am, k0, k1, k2, eA, eB, gL, k3, k4, gM, cW int32
	var gN, gO, bN, aJ, bO, a4, a5, k5, k6, gP, k7, bP, cX, ae, k8, k9 int32
	var bQ, la, lb, lc, eC, ld, a6, eD, le, lf, lg, lh, li, lj, lk, ll int32
	var gQ, lm, gR, gS, ln, lo, gT, lp, lq, gU, lr, ls, gV, gW, lt, lu int32
	var lv, eE, lw, gX, lx, ly, lz, lA, lB, lC, lD, bR, lE, gY, cY, gZ int32
	var lF, g0, g1, g2, g3, g4, cZ, eF, eG, bS, bT, c0, lG, lH, an, bU int32
	var lI, c1, g5, eH, g6, g7, g8, g9, lJ, ha, hb, eI, bq, O, c2, bV int32
	var br, aK, bs, bW, bt, bu, lK, lL, bX, c3, lM, lN, bY, lO, lP, lQ int32
	var eJ, lR, aL, eK, lS, lT, lU, lV, lW, lX, lY, lZ, hc, l3, hd, he int32
	var l4, l5, hf, l6, l7, hg, l8, l9, hh, hi, ma, mb, mc, eL, md, hj int32
	var me, mf, mg, mh, mi, mj, mk, bZ, ml, hk, b0, hl, mm, eM, mn, eN int32
	var mo, hm, hn, mp, ho, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var mq, hp, G, c4, E, eZ, aM, I, J, P, Q, K, L, mr, c5, hq int32
	var c6, bv, ms, mt, c7, mu, hr, mv, mw, mx, my, mz, c8, mA, hs, mB int32
	var mC, ht, mD, b1, c9, da, mE, mF, mG, ao, mH, hu, mI, db, b2, mJ int32
	var mK, mL, af, mM, mN, mO, mP, e0, hv, mQ, mR, hw, e1, hx, hy, hz int32
	var hA, e2, e3, mS, e4, dc, e5, hB, hC, hD, hE, hF, ag, ah, ai, ap int32
	var R, hG, hH, V, mT, mU, mV, b3, dd, mW, mX, mY, mZ, de, df, m0 int32
	var m1, m2, aq, m3, m4, m5, dg, m6, m7, m8, aj, m9, na, nb, nc, e6 int32
	var hI, nd, ne, hJ, e7, hK, hL, hM, b4, dh, nf, ng, di, nh, ni, dj int32
	var nj, b5, nk, nl, nm, nn, no, aN, np, nq, nr, ns, nt, nu, nv, nw int32
	var a7, e8, e9, dk, dl, hN, hO, hP, nx, ny, nz, nA, nB, nC, nD, fa int32
	var nE, nF, hQ, nG, nH, hR, hS, bw, dm, fb, hT, aO, fc, nI, hU, dn int32
	var do, dp, nJ, hV, nK, nL, fd, fe, ff, nM, nN, nO, fg, fh, nP, hW int32
	var nQ, nR, hX, hY, hZ, h0, nS, nT, nU, nV, nW, nX, aP, nY, nZ, n0 int32
	var n1, n2, fi, n3, n4, b6, fj, h1, h2, h3, h4, h5, h6, h7, ar, b7 int32
	var b8, aQ, aR, n5, dq, h8, h9, n6, bx, dr, n7, ds, n8, n9, oa, ob int32
	var oc, dt, od, oe, of, og, a8, ia, ib, ic, oh, oi, oj, ok, ol, om int32
	var on, fk, oo, op, oq, id, b9, du, dv, or, os, dw, ot, ie, ou, ov int32
	var fl, ow, dx, ig, ox, oy, ih, oz, ii, fm, oA, ij, oB, ik, il, im int32
	var in, io, oC, oD, oE, oF, oG, oH, dy, oI, oJ, oK, oL, oM, ip, iq int32
	var aS, as, at, au, av, aw, ax, ay, oN, oO, dz, oP, oQ, oR, dA, ca int32
	var cb, a9, ba, bb, bc, bd, oS, oT, dB, ir, oU, oV, oW, oX, is, fn int32
	var cc, cd, oY, dC, oZ, o0, o1, dD, o2, it, o3, ce, o4, o5, o6, o7 int32
	var o8, aT, o9, pa, pb, pc, pd, pe, pf, pg, be, fo, fp, dE, dF, iu int32
	var iv, iw, ph, pi, pj, pk, pl, pm, pn, fq, po, pp, ix, pq, pr, iy int32
	var iz, by, dG, fr, iA, aU, fs, ps, iB, dH, dI, dJ, pt, iC, pu, pv int32
	var ft, fu, fv, pw, px, py, fw, fx, pz, iD, pA, pB, iE, iF, iG, iH int32
	var pC, pD, pE, pF, pG, pH, aV, pI, pJ, pK, pL, pM, pN, iI, pO, dK int32
	var pP, pQ, pR, dL, pS, iJ, az, pT, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, pU, pV, pW, pX, pY, pZ int32
	var F, p0, p1, p2 int32
	var p3, p4, p5 int64
	_, _, _, _ = jl, jp, jv, jz
	H = 0
	iK = m.G1
	if iK == 2 {
		goto K
	}
	C = l0
	bz = l1
	dM = l2
	fy = H
	bf = H
	fz = H
	aA = H
	fA = H
	W = H
	dN = H
	fB = H
	cf = H
	X = H
	Y = H
	cg = H
	ch = H
	Z = H
	aa = H
L:
	i7 = m.G1
	if i7 == 2 {
		goto M
	}
	g = H
N:
	je = m.G1
	if je == 0 {
		goto O
	}
	dO = fz
	bg = fA
	ab = fB
P:
	jh = m.G1
	if jh == 0 {
		goto Q
	}
	aD = bz
	cs = dM
	bj = fy
	em = dO
	bk = bg
	bD = dN
R:
	jC = m.G1
	if jC == 0 {
		goto S
	}
	ct = C
	cu = cs
	cv = em
T:
	jD = m.G1
	f1 = 0
	if base.B2i32(jD == f1)|base.B2i32(g == f1) != 0 {
		goto U
	}
V:
	jF = m.G1
	if jF == 0 {
		az = bj
		goto b
	}
	en = ct
	f2 = cu
	cw = cv
W:
	jG = m.G1
	if jG == 0 {
		goto X
	}
	cx = en
	cy = f2
Y:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
aa:
	jL = m.G1
	if jL == 0 {
		az = bj
		goto b
	}
	c = cx
	e = aD
	f = cy
	bE = bj
	f4 = cw
	d = bk
	bl = bD
ab:
	jM = m.G1
	if jM == 0 {
		goto ac
	}
	cz = f4
	aE = cf
	aF = cg
	bm = ch
ad:
	jN = m.G1
	if jN == 0 {
		goto ae
	}
	cA = cz
af:
	jP = m.G1
	if jP == 0 {
		goto ag
	}
	bn = bE
	cB = bf
	cC = cA
ah:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(g == 2) != 0 {
		goto ai
	}
	a0 = cC
aj:
	jV = m.G1
	if jV == 0 {
		goto ak
	}
	bo = cB
	bF = bm
al:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 3) != 0 {
		goto am
	}
	ac = bn
an:
	j1 = m.G1
	if j1 == 0 {
		goto ao
	}
	f9 = a0
	ga = aE
	gb = aF
ap:
	cE = ac
	bG = bo
	cF = f9
	cG = ga
	cH = gb
	cI = bF
i:
	j7 = m.G1
	if j7 == 0 {
		goto aq
	}
	gg = cE
	gh = cF
	gi = cG
	gj = cH
	gk = cI
ar:
	cK = gg
	cL = bG
	cM = gh
	aG = gi
	h = gj
	i = gk
j:
	j8 = m.G1
	if j8 == 0 {
		goto as
	}
	bH = cK
	cN = cL
	ad = cM
at:
	kb = m.G1
	if kb == 0 {
		goto au
	}
	bI = cN
av:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
	ep = bH
ax:
	kg = m.G1
	if kg == 0 {
		cO = ep
		gw = bI
		goto ay
	}
	a1 = ep
	eq = bI
az:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	gv = a1
aB:
	cO = gv
	gw = eq
ay:
	kI = m.G1
	if kI == 0 {
		goto aC
	}
	gA = cO
	cP = gw
	bK = ad
	bL = aA
	eu = bl
aD:
	kK = m.G1
	if kK == 0 {
		goto aE
	}
	cQ = gA
	gC = cP
	ev = eu
aF:
	kL = m.G1
	if kL == 0 {
		goto aG
	}
	S = W
	gD = ev
	T = Y
	ak = Z
	U = aa
aH:
	gE = cQ
	cR = gC
	N = bK
	bp = bL
	aH = gD
	bM = aG
	gF = X
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = m.G1
	if kM == 0 {
		goto aJ
	}
	cS = gE
	aI = gF
aK:
	kN = m.G1
	if kN == 0 {
		goto aL
	}
	cT = cS
	a2 = cR
	cU = bp
	a3 = bM
aM:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(g == 6) != 0 {
		goto aN
	}
	al = cT
aO:
	kU = m.G1
	if kU == 0 {
		goto aP
	}
	cV = cU
aQ:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(g == 7) != 0 {
		goto aR
	}
	am = cV
aS:
	k0 = m.G1
	if k0 == 0 {
		goto aT
	}
	gN = am
	gO = aI
aU:
	bN = al
	aJ = a2
	bO = gN
	a4 = a3
	a5 = gO
g:
	k5 = m.G1
	if k5 == 0 {
		goto aV
	}
	bP = bN
	cX = bO
	ae = aH
aW:
	k8 = m.G1
	if k8 == 0 {
		goto aX
	}
	bQ = cX
aY:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 8) != 0 {
		goto aZ
	}
	eC = bP
a0:
	ld = m.G1
	if ld == 0 {
		cY = eC
		gZ = bQ
		goto a1
	}
	a6 = eC
	eD = bQ
a2:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(g == 9) != 0 {
		goto a3
	}
	gY = a6
a4:
	cY = gY
	gZ = eD
a1:
	lF = m.G1
	if lF == 0 {
		goto a5
	}
	g2 = cY
	g3 = ae
	g4 = a4
a6:
	cZ = g2
	eF = aJ
	eG = gZ
	bS = g3
	bT = g4
	c0 = a5
o:
	lG = m.G1
	if lG == 0 {
		goto a7
	}
	eH = cZ
	g6 = eF
	g7 = N
	g8 = eG
	g9 = c0
a8:
	lJ = m.G1
	if lJ == 0 {
		goto a9
	}
	ha = g6
	hb = g7
ba:
	eI = eH
	bq = ha
	O = hb
	c2 = g8
	bV = S
	br = bS
	aK = bT
	bs = g9
	bW = T
	bt = ak
	bu = U
p:
	lK = m.G1
	if lK == 0 {
		goto bb
	}
	bX = eI
	c3 = c2
bc:
	lM = m.G1
	if lM == 0 {
		goto bd
	}
	bY = c3
be:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 10) != 0 {
		goto bf
	}
	eJ = bX
bg:
	lR = m.G1
	if lR == 0 {
		b0 = eJ
		hl = bY
		goto bh
	}
	aL = eJ
	eK = bY
bi:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(g == 11) != 0 {
		goto bj
	}
	hk = aL
bk:
	b0 = hk
	hl = eK
bh:
	mm = m.G1
	if mm == 0 {
		goto bl
	}
	eO = b0
	eP = bq
	eQ = O
	eR = hl
	eS = bV
	eT = br
	eU = aK
	eV = bs
	eW = bW
	eX = bt
	eY = bu
q:
	mq = m.G1
	if mq != 0 {
		goto bm
	}
	hp = 0
bn:
	G = eO
	c4 = hp
	E = eQ
	eZ = eR
	aM = eS
	I = eT
	J = eU
	P = eV
	Q = eW
	K = eX
	L = eY
bo:
	mr = m.G1
	if mr == 0 {
		goto bp
	}
	c6 = c4
	bv = eZ
bq:
	ms = m.G1
	if ms == 0 {
		goto br
	}
	c7 = c6
bs:
	mu = m.G1
	if c7 != 0 {
		goto bt
	}
	hr = 1
bu:
	if hr != 0 {
		goto bv
	}
bw:
	my = m.G1
	if my == 0 {
		goto bx
	}
	c8 = c7
by:
	mA = m.G1
	if mA == 0 {
		goto bz
	}
	b1 = c8
	c9 = bv
	da = aM
bA:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(g == 13) != 0 {
		goto bB
	}
	ao = da
bC:
	mH = m.G1
	if mH == 0 {
		goto bD
	}
	db = b1
	b2 = c9
bE:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 14) != 0 {
		goto bF
	}
	af = G
bG:
	mM = m.G1
	if mM == 0 {
		goto bH
	}
	hy = db
bI:
	hz = af
	hA = hy
	e2 = b2
	e3 = ao
bJ:
	mS = m.G1
	if mS == 0 {
		goto bK
	}
	hD = hz
	hE = hA
	hF = e3
	ag = P
	ah = Q
	ai = K
bL:
	ap = e
	R = hD
	hG = hE
	hH = e2
	V = hF
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = m.G1
	if mT == 0 {
		goto bN
	}
	b3 = hG
	dd = hH
bO:
	mW = m.G1
	if mW == 0 {
		goto bP
	}
	de = b3
	df = dd
bQ:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(g == 15) != 0 {
		goto bR
	}
	aq = df
bS:
	m3 = m.G1
	if m3 == 0 {
		goto bT
	}
	dg = de
bU:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(g == 16) != 0 {
		goto bV
	}
	aj = dg
bW:
	m9 = m.G1
	if m9 == 0 {
		goto bX
	}
	hL = R
bY:
	hM = hL
	b4 = aj
	dh = aq
bZ:
	nf = m.G1
	if nf == 0 {
		goto b0
	}
	di = hM
b1:
	nh = m.G1
	if nh == 0 {
		goto b2
	}
	dj = ap
b3:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(g == 17) != 0 {
		goto b4
	}
b5:
	n2 = m.G1
	if n2 == 0 {
		goto b6
	}
	fi = dj
b7:
	n3 = m.G1
	if n3 == 0 {
		goto b8
	}
	h4 = di
	h5 = b4
	h6 = dh
	h7 = V
b9:
	ar = fi
	b7 = h4
	b8 = h5
	aQ = h6
	aR = h7
h:
	n5 = m.G1
	if n5 == 0 {
		goto ca
	}
	bx = b7
	dr = b8
cb:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(g == 18) != 0 {
		goto cc
	}
cd:
	oM = m.G1
	if oM == 0 {
		goto ce
	}
	iq = ar
cf:
	aS = iq
	as = bx
	at = dr
	au = aQ
	av = aR
	aw = ag
	ax = ah
	ay = ai
c:
	oN = m.G1
	if oN == 0 {
		goto cg
	}
	dz = aS
ch:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(g == 19) != 0 {
		goto ci
	}
cj:
	oR = m.G1
	if oR == 0 {
		goto ck
	}
	dA = dz
	ca = as
	cb = at
	a9 = au
	ba = av
	bb = aw
	bc = ax
	bd = ay
k:
	oS = m.G1
	oT = m.G1
	if oT != 0 {
		goto cl
	}
	dB = base.B2i32(I == 0)
cm:
	if dB != 0 {
		goto cn
	}
	ir = 1
co:
	if ir != 0 {
		goto cp
	}
cq:
	oX = m.G1
	if oX == 0 {
		goto cr
	}
	fn = dB
	cc = ca
	cd = cb
cs:
	oY = m.G1
	if oY == 0 {
		goto ct
	}
	dC = fn
cu:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(g == 21) != 0 {
		goto cv
	}
	dD = dC
cw:
	o2 = m.G1
	if dD != 0 {
		goto cx
	}
	it = 1
cy:
	if it != 0 {
		goto cz
	}
cA:
	pN = m.G1
	if pN == 0 {
		goto cB
	}
	dK = dD
cC:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(g == 23) != 0 {
		goto cD
	}
cE:
	pR = m.G1
	if pR == 0 {
		goto cF
	}
	dL = dK
r:
	pS = m.G1
	if pS == 0 {
		goto cG
	}
cH:
	az = cc
b:
	pT = m.G1
	if pT == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 72
	iO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(D)))
	iQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	iV = *(*int32)(unsafe.Add(a, uint32(D)+28))
	iW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(D)+36))
	iY = *(*int32)(unsafe.Add(a, uint32(D)+40))
	iZ = *(*int32)(unsafe.Add(a, uint32(D)+44))
	i0 = *(*int32)(unsafe.Add(a, uint32(D)+48))
	i1 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	i2 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	i3 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	i4 = *(*int32)(unsafe.Add(a, uint32(D)+64))
	i5 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	i6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	C = iP
	bz = i6
	dM = iQ
	fy = iR
	bf = iS
	fz = iT
	aA = iU
	fA = iV
	W = iX
	dN = iW
	fB = iY
	cf = iZ
	X = i0
	Y = i1
	cg = i2
	ch = i3
	Z = i4
	aa = i5
	goto L
a:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = B
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = A
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 72
	m.StepsLeft = b
	return 0
M:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	g = jd
	goto N
O:
	jf = m.G0
	fC = 16
	fD = jf - fC
	m.G0 = fD
	fE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	jg = *(*int32)(unsafe.Add(a, uint32(C+fC)))
	dO = base.B2i32(uint32(jg) <= uint32(fE))
	bg = fE
	ab = fD
	goto P
Q:
	if dO == 0 {
		goto cJ
	}
cK:
	fF = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if dQ == fF {
		goto cL
	}
	jk = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aW = bg - jk
	dR = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if dR == 0 {
		aB = aW
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(dR+4)))
	if dU == dT {
		cj = dT
		bA = aW
		goto t
	}
	ci = dT
	dV = dU
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = 1
	dW = int32(uint32(dV-ci)>>(uint(fG)%32)) + ci
	dX = *(*int32)(unsafe.Add(a, uint32(dS+dW<<3)))
	jl = base.B2i32(uint32(aW) < uint32(dX))
	if uint32(aW) < uint32(dX) {
		goto cN
	}
	bh = dW + fG
cO:
	if uint32(aW) < uint32(dX) {
		goto cP
	}
	dY = dV
cQ:
	if uint32(bh) < uint32(dY) {
		ci = bh
		dV = dY
		goto cM
	}
	if bh == 0 {
		goto cR
	}
	fH = dS + bh<<3
	jm = *(*int32)(unsafe.Add(a, uint32(fH-8)))
	jn = *(*int32)(unsafe.Add(a, uint32(fH-4)))
	cj = bh
	bA = aW - jm + jn
t:
	if uint32(dU) <= uint32(cj) {
		aB = bA
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(dS+cj<<3+4)))
	if uint32(bA) < uint32(fI) {
		goto cS
	}
	fJ = fI
cT:
	aB = fJ
s:
	jo = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	if dZ == 0 {
		goto u
	}
	ck = 0
	d0 = dZ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 1
	d1 = int32(uint32(d0-ck)>>(uint(fK)%32)) + ck
	d2 = *(*int32)(unsafe.Add(a, uint32(bB+d1<<3)))
	jp = base.B2i32(uint32(aB) < uint32(d2))
	if uint32(aB) < uint32(d2) {
		goto cV
	}
	aC = d1 + fK
cW:
	if uint32(aB) < uint32(d2) {
		goto cX
	}
	d3 = d0
cY:
	if uint32(aC) < uint32(d3) {
		ck = aC
		d0 = d3
		goto cU
	}
	if aC == 0 {
		cl = aC
		goto cZ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bB+aC<<3-8)))
	if fL != aB {
		d4 = aC
		fM = fL
		goto c0
	}
	cl = aC - 1
cZ:
	if cl == 0 {
		goto u
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bB+cl<<3-8)))
	d4 = cl
	fM = jq
c0:
	jr = *(*int32)(unsafe.Add(a, uint32(bB+d4<<3-4)))
	d5 = d4
	cm = jr + (aB - fM)
c1:
	if uint32(dZ) <= uint32(d5) {
		d6 = cm
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bB+d5<<3+4)))
	if uint32(cm) < uint32(fN) {
		goto c2
	}
	fO = fN
c3:
	d6 = fO
v:
	d7 = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if d7 == 0 {
		goto c4
	}
	ju = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aX = bg - ju
	d8 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if d8 == 0 {
		aY = aX
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	if eb == ea {
		co = ea
		bC = aX
		goto x
	}
	cn = ea
	ec = eb
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 1
	ed = int32(uint32(ec-cn)>>(uint(fP)%32)) + cn
	ee = *(*int32)(unsafe.Add(a, uint32(d9+ed<<3)))
	jv = base.B2i32(uint32(aX) < uint32(ee))
	if uint32(aX) < uint32(ee) {
		goto c6
	}
	bi = ed + fP
c7:
	if uint32(aX) < uint32(ee) {
		goto c8
	}
	ef = ec
c9:
	if uint32(bi) < uint32(ef) {
		cn = bi
		ec = ef
		goto c5
	}
	if bi == 0 {
		goto da
	}
	fQ = d9 + bi<<3
	jw = *(*int32)(unsafe.Add(a, uint32(fQ-8)))
	jx = *(*int32)(unsafe.Add(a, uint32(fQ-4)))
	co = bi
	bC = aX - jw + jx
x:
	if uint32(eb) <= uint32(co) {
		aY = bC
		goto w
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d9+co<<3+4)))
	if uint32(bC) < uint32(fR) {
		goto db
	}
	fS = fR
dc:
	aY = fS
w:
	jy = *(*int32)(unsafe.Add(a, uint32(C+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(d7)))
	eg = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	if eg == 0 {
		goto y
	}
	cq = 0
	eh = eg
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	ei = int32(uint32(eh-cq)>>(uint(fT)%32)) + cq
	ej = *(*int32)(unsafe.Add(a, uint32(cp+ei<<3)))
	jz = base.B2i32(uint32(aY) < uint32(ej))
	if uint32(aY) < uint32(ej) {
		goto de
	}
	aZ = ei + fT
df:
	if uint32(aY) < uint32(ej) {
		goto dg
	}
	ek = eh
dh:
	if uint32(aZ) < uint32(ek) {
		cq = aZ
		eh = ek
		goto dd
	}
	if aZ == 0 {
		goto y
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cp+aZ<<3-8)))
	jB = *(*int32)(unsafe.Add(a, uint32(cp+aZ<<3-4)))
	el = aZ
	cr = jB + (aY - jA)
di:
	if uint32(eg) <= uint32(el) {
		fW = cr
		goto dj
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cp+el<<3+4)))
	if uint32(cr) < uint32(fU) {
		goto dk
	}
	fV = fU
dl:
	fW = fV
dj:
	fX = fW
dm:
	fY = C + 62
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	aD = d6
	cs = base.B2i32(fZ != 8)
	bj = fF
	em = fY
	bk = fX
	bD = fZ
	goto R
cJ:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ji = base.B2i32(dP != bz)
	if dP != bz {
		c = C
		e = bz
		f = dM
		bE = dP
		f4 = ji
		d = bg
		bl = dN
		goto ab
	}
	goto cK
cL:
	jj = *(*int32)(unsafe.Add(a, uint32(C+32)))
	d6 = jj
	goto v
cN:
	bh = ci
	goto cO
cP:
	dY = dW
	goto cQ
cR:
	cj = 0
	bA = aW
	goto t
cS:
	fJ = bA
	goto cT
u:
	d5 = 0
	cm = aB + jo
	goto c1
cV:
	aC = ck
	goto cW
cX:
	d3 = d1
	goto cY
c2:
	fO = cm
	goto c3
c4:
	js = *(*int32)(unsafe.Add(a, uint32(C+32)))
	jt = *(*int32)(unsafe.Add(a, uint32(C+36)))
	fX = jt + js
	goto dm
c6:
	bi = cn
	goto c7
c8:
	ef = ed
	goto c9
da:
	co = 0
	bC = aX
	goto x
db:
	fS = bC
	goto dc
y:
	el = 0
	cr = aY + jy
	goto di
de:
	aZ = cq
	goto df
dg:
	ek = ei
	goto dh
dk:
	fV = cr
	goto dl
S:
	if cs != 0 {
		en = C
		f2 = cs
		cw = em
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 19
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 16777602
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	p3 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = p3
	ct = f0 + 276
	cu = f0 + 4
	cv = bk - aD
	goto T
U:
	m.StepsLeft = b - 1
	Fn9118(m, cu, ct, aD, cv, 253, ab)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		j = ct
		k = aD
		l = cu
		n = bj
		o = bf
		p = cv
		q = aA
		r = bk
		s = W
		t = bD
		u = cf
		v = X
		w = Y
		x = cg
		y = ch
		z = Z
		A = aa
		B = 0
		goto a
	}
	goto V
X:
	jH = bD + 1
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(en+4)))
	cx = jI
	cy = bk - aD
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9435(m, cx, aD, cy, 16777602, 19)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	jK = m.G1
	if jK == f3 {
		j = cx
		k = aD
		l = cy
		n = bj
		o = bf
		p = cw
		q = aA
		r = bk
		s = W
		t = bD
		u = cf
		v = X
		w = Y
		x = cg
		y = ch
		z = Z
		A = aa
		B = f3
		goto a
	}
	goto aa
ac:
	cz = base.B2i32(uint32((bE-48)&255) < 10)
	aE = 1
	aF = d
	bm = 0
	goto ad
ae:
	if cz != 0 {
		cK = bE
		cL = bf
		cM = cz
		aG = aE
		h = aF
		i = bm
		goto j
	}
	jO = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cA = base.B2i32(0 <= jO)
	goto af
ag:
	if cA != 0 {
		cE = bE
		bG = bf
		cF = cA
		cG = aE
		cH = aF
		cI = bm
		goto i
	}
	f5 = c + 40
	jQ = *(*int32)(unsafe.Add(a, uint32(f5)))
	jR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bn = f5
	cB = jR - d
	cC = jQ
	goto ah
ai:
	m.StepsLeft = b - 1
	jT = Fn9124(m, cC, d, cB)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		j = c
		k = e
		l = f
		n = bn
		o = cB
		p = cC
		q = aA
		r = d
		s = W
		t = bl
		u = aE
		v = X
		w = Y
		x = aF
		y = bm
		z = Z
		A = aa
		B = 2
		goto a
	}
	a0 = jT
	goto aj
ak:
	jW = base.B2i32(a0 == 0)
	if a0 == 0 {
		cE = bn
		bG = jW
		cF = a0
		cG = aE
		cH = aF
		cI = bm
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = jX
	bF = 0
	goto al
am:
	m.StepsLeft = b - 1
	jZ = Fn9123(m, bo, d, a0)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		j = c
		k = e
		l = f
		n = bn
		o = bo
		p = a0
		q = aA
		r = d
		s = W
		t = bl
		u = aE
		v = X
		w = Y
		x = aF
		y = bF
		z = Z
		A = aa
		B = 3
		goto a
	}
	ac = jZ
	goto an
ao:
	j2 = base.B2i32(ac < 0)
	if ac < 0 {
		cE = ac
		bG = bo
		cF = j2
		cG = aE
		cH = aF
		cI = bF
		goto i
	}
	f6 = 1
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3+472)))
	if uint32(ac) <= 130047 {
		goto dn
	}
	cD = 0
do:
	if cD != 0 {
		cK = ac
		cL = bo
		cM = cD
		aG = f6
		h = d
		i = bF
		goto j
	}
	f9 = cD
	ga = f6
	gb = d
	goto ap
dn:
	eo = 3
	f7 = 8
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(f7)%32)))+uint32(_consts[78]))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(eo)%32))&31|j5<<5)+uint32(_consts[79]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac&7|j6<<(uint(eo)%32))+uint32(_consts[80]))))
	cD = base.B2i32(uint32(int32(uint32(f8&240)>>4)) <= uint32(j4)) & int32(uint32(f8&f7)>>(uint(eo)%32))
	goto do
aq:
	gc = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	ge = base.B2i32(gd != 45)
	if gd != 45 {
		cK = cJ
		cL = bG
		cM = ge
		aG = gc
		h = d
		i = gc
		goto j
	}
	gf = 1
	gg = cJ
	gh = ge
	gi = 2
	gj = cJ + gf
	gk = gf
	goto ar
as:
	j9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	bH = gl
	cN = base.B2i32(ka != 1)
	ad = j9 - gl
	goto at
au:
	if cN != 0 {
		a1 = bH
		eq = cN
		goto az
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bI = kc
	goto av
aw:
	m.StepsLeft = b - 1
	ke = Fn9124(m, bI, bH, ad)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		j = c
		k = e
		l = f
		n = bH
		o = bI
		p = ad
		q = aA
		r = d
		s = W
		t = bl
		u = aG
		v = X
		w = Y
		x = h
		y = i
		z = Z
		A = aa
		B = 4
		goto a
	}
	ep = ke
	goto ax
aA:
	ki = m.G1
	if ki == 2 {
		goto dp
	}
	gm = 0
dq:
	kp = m.G1
	gn = 0
	if base.B2i32(kp == gn)&base.B2i32(gn <= ad) != 0 {
		goto dr
	}
	kz = m.G1
	gu = 0
	if base.B2i32(kz == gu)|base.B2i32(gm == gu) != 0 {
		goto ds
	}
dt:
	kB = m.G1
	if kB == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	kH = m.G1
	if kH == 1 {
		j = c
		k = e
		l = f
		n = a1
		o = eq
		p = ad
		q = aA
		r = d
		s = W
		t = bl
		u = aG
		v = X
		w = Y
		x = h
		y = i
		z = Z
		A = aa
		B = 5
		goto a
	}
	gv = bJ
	goto aB
dv:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	bJ = 0
	goto d
dp:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	gm = ko
	goto dq
dr:
	gp = 0
	if ad == gp {
		er = gp
		goto z
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[81]))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(kr)+uint32(_consts[82]))))
	if gq == 0 {
		goto dw
	}
	if ad == 1 {
		goto l
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[81]))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(kt+gq<<4)+uint32(_consts[82]))))
	if gr == 0 {
		goto dx
	}
	if ad == 2 {
		goto l
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(a1+2))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[81]))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(kv+gr<<4)+uint32(_consts[82]))))
	if gs == 0 {
		goto dy
	}
	if ad == 3 {
		goto l
	}
	gt = 4
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(a1+3))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[81]))))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx+gs<<(uint(gt)%32))+uint32(_consts[82]))))
	if ky == 0 {
		er = gt
		goto z
	}
l:
	er = 0
z:
	bJ = er
	goto d
dw:
	bJ = 1
	goto d
dx:
	bJ = 2
	goto d
dy:
	bJ = 3
	goto d
ds:
	m.StepsLeft = b - 1
	Fn9640(m, 16948654, 16906952, 365, 16855314)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto dv
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gx = 1
	if uint32(cO) <= uint32(gx) {
		goto dz
	}
	es = cO
dA:
	gy = c + 12
	kJ = *(*int32)(unsafe.Add(a, uint32(gy)))
	et = es + kJ
	*(*int32)(unsafe.Add(a, uint32(gy))) = et
	gz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gA = es
	cP = base.B2i32(uint32(et) < uint32(gz))
	bK = et
	bL = gz
	eu = 0
	goto aD
dz:
	es = gx
	goto dA
aE:
	if cP != 0 {
		gB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
		cQ = base.B2i32(gB != e)
		gC = gB
		ev = 0
		goto aF
	}
	eO = bK
	eP = cP
	eQ = bL
	eR = bL
	eS = W
	eT = eu
	eU = aG
	eV = X
	eW = Y
	eX = Z
	eY = aa
	goto q
aG:
	if cQ != 0 {
		S = c + 12
		gD = 0
		T = c + 16
		ak = c + 61
		U = c + 40
		goto aH
	}
	eI = cQ
	bq = e
	O = bK
	c2 = bL
	bV = W
	br = ev
	aK = aG
	bs = X
	bW = Y
	bt = Z
	bu = aa
	goto p
aJ:
	ew = cR & 255
	ex = ew - 41
	if uint32(ex) <= 4 {
		goto dB
	}
	gG = ex
dC:
	cS = ew
	aI = gG
	goto aK
dB:
	ey = int32(1) << (uint(ex) % 32) & 21
	if ey != 0 {
		eI = ew
		bq = cR
		O = N
		c2 = bp
		bV = S
		br = aH
		aK = bM
		bs = ey
		bW = T
		bt = ak
		bu = U
		goto p
	}
	gG = ey
	goto dC
aL:
	if bM == 0 {
		goto dD
	}
	ez = 1
	gH = 0
	gI = base.B2i32(base.B2i32(uint32((cS-48)&255) < 10) == gH)
	if gI == gH {
		goto dE
	}
	gJ = 18098108
	gK = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	kO = base.B2i32(0 <= gK)
	if 0 <= gK {
		bN = kO
		aJ = gJ
		bO = bp
		a4 = ez
		a5 = aI
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(T)))
	kQ = *(*int32)(unsafe.Add(a, uint32(U)))
	cT = kQ
	a2 = gJ
	cU = kP - N
	a3 = ez
	goto aM
dD:
	bN = cS
	aJ = aH
	bO = bp
	a4 = bM
	a5 = aI
	goto g
dE:
	cZ = 1
	eF = gI
	eG = bp
	bS = aH
	bT = ez
	c0 = aI
	goto o
aN:
	m.StepsLeft = b - 1
	kS = Fn9124(m, cT, N, cU)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		j = c
		k = e
		l = f
		n = cT
		o = a2
		p = N
		q = cU
		r = d
		s = S
		t = aH
		u = a3
		v = aI
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 6
		goto a
	}
	al = kS
	goto aO
aP:
	kV = base.B2i32(al == 0)
	if al == 0 {
		bN = al
		aJ = a2
		bO = kV
		a4 = a3
		a5 = aI
		goto g
	}
	kW = *(*int32)(unsafe.Add(a, uint32(U)))
	cV = kW
	goto aQ
aR:
	m.StepsLeft = b - 1
	kY = Fn9123(m, cV, N, al)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		j = c
		k = e
		l = f
		n = al
		o = a2
		p = N
		q = cV
		r = d
		s = S
		t = aH
		u = a3
		v = aI
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 7
		goto a
	}
	am = kY
	goto aS
aT:
	k1 = base.B2i32(am < 0)
	if am < 0 {
		bN = al
		aJ = a2
		bO = am
		a4 = a3
		a5 = k1
		goto g
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c)))
	eA = *(*int32)(unsafe.Add(a, uint32(k2+472)))
	if uint32(am) <= 130047 {
		goto dF
	}
	cW = 0
dG:
	if cW != 0 {
		cZ = al
		eF = a2
		eG = cW
		bS = aH
		bT = a3
		c0 = eA
		goto o
	}
	gN = cW
	gO = eA
	goto aU
dF:
	eB = 3
	gL = 8
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(gL)%32)))+uint32(_consts[78]))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(eB)%32))&31|k3<<5)+uint32(_consts[79]))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(am&7|k4<<(uint(eB)%32))+uint32(_consts[80]))))
	cW = base.B2i32(uint32(int32(uint32(gM&240)>>4)) <= uint32(eA)) & int32(uint32(gM&gL)>>(uint(eB)%32))
	goto dG
aV:
	k6 = *(*int32)(unsafe.Add(a, uint32(T)))
	gP = *(*int32)(unsafe.Add(a, uint32(S)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bP = gP
	cX = base.B2i32(k7 != 1)
	ae = k6 - gP
	goto aW
aX:
	if cX != 0 {
		a6 = bP
		eD = cX
		goto a2
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(U)))
	bQ = k9
	goto aY
aZ:
	m.StepsLeft = b - 1
	lb = Fn9124(m, bQ, bP, ae)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		j = c
		k = e
		l = f
		n = bP
		o = aJ
		p = N
		q = bQ
		r = d
		s = S
		t = ae
		u = a4
		v = a5
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 8
		goto a
	}
	eC = lb
	goto a0
a3:
	lf = m.G1
	if lf == 2 {
		goto dH
	}
	gQ = 0
dI:
	lm = m.G1
	gR = 0
	if base.B2i32(lm == gR)&base.B2i32(gR <= ae) != 0 {
		goto dJ
	}
	lw = m.G1
	gX = 0
	if base.B2i32(lw == gX)|base.B2i32(gQ == gX) != 0 {
		goto dK
	}
dL:
	ly = m.G1
	if ly == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	lE = m.G1
	if lE == 1 {
		j = c
		k = e
		l = f
		n = a6
		o = aJ
		p = N
		q = eD
		r = d
		s = S
		t = ae
		u = a4
		v = a5
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 9
		goto a
	}
	gY = bR
	goto a4
dN:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	bR = 0
	goto e
dH:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	gQ = ll
	goto dI
dJ:
	gS = 0
	if ae == gS {
		eE = gS
		goto A
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[81]))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+uint32(_consts[82]))))
	if gT == 0 {
		goto dO
	}
	if ae == 1 {
		goto m
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(a6+1))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[81]))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(lq+gT<<4)+uint32(_consts[82]))))
	if gU == 0 {
		goto dP
	}
	if ae == 2 {
		goto m
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(a6+2))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+uint32(_consts[81]))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ls+gU<<4)+uint32(_consts[82]))))
	if gV == 0 {
		goto dQ
	}
	if ae == 3 {
		goto m
	}
	gW = 4
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(a6+3))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[81]))))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu+gV<<(uint(gW)%32))+uint32(_consts[82]))))
	if lv == 0 {
		eE = gW
		goto A
	}
m:
	eE = 0
A:
	bR = eE
	goto e
dO:
	bR = 1
	goto e
dP:
	bR = 2
	goto e
dQ:
	bR = 3
	goto e
dK:
	m.StepsLeft = b - 1
	Fn9640(m, 16948654, 16906952, 365, 16855314)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto dN
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	g0 = 1
	if uint32(cY) <= uint32(g0) {
		goto dR
	}
	g1 = cY
dS:
	g2 = g1
	g3 = aJ
	g4 = 0
	goto a6
dR:
	g1 = g0
	goto dS
a7:
	lH = *(*int32)(unsafe.Add(a, uint32(S)))
	an = cZ + lH
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	lI = base.B2i32(uint32(bU) <= uint32(an))
	if uint32(bU) <= uint32(an) {
		eO = an
		eP = lI
		eQ = N
		eR = bU
		eS = S
		eT = bS
		eU = bT
		eV = c0
		eW = T
		eX = ak
		eY = U
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	g5 = base.B2i32(c1 != e)
	if c1 != e {
		gE = an
		cR = c1
		N = an
		bp = bU
		aH = bS
		bM = bT
		gF = g5
		goto aI
	}
	eH = an
	g6 = c1
	g7 = an
	g8 = bU
	g9 = g5
	goto a8
a9:
	ha = e
	hb = eH
	goto ba
bb:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	bX = c2 - O
	c3 = base.B2i32(lL != 1)
	goto bc
bd:
	if c3 != 0 {
		aL = bX
		eK = c3
		goto bi
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bY = lN
	goto be
bf:
	m.StepsLeft = b - 1
	lP = Fn9124(m, bY, O, bX)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		j = c
		k = e
		l = f
		n = bX
		o = bq
		p = O
		q = bY
		r = d
		s = bV
		t = br
		u = aK
		v = bs
		w = bW
		x = h
		y = i
		z = bt
		A = bu
		B = 10
		goto a
	}
	eJ = lP
	goto bg
bj:
	lT = m.G1
	if lT == 2 {
		goto dT
	}
	hc = 0
dU:
	l3 = m.G1
	hd = 0
	if base.B2i32(l3 == hd)&base.B2i32(hd <= aL) != 0 {
		goto dV
	}
	md = m.G1
	hj = 0
	if base.B2i32(md == hj)|base.B2i32(hc == hj) != 0 {
		goto dW
	}
dX:
	mf = m.G1
	if mf == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ml = m.G1
	if ml == 1 {
		j = c
		k = e
		l = f
		n = aL
		o = bq
		p = O
		q = eK
		r = d
		s = bV
		t = br
		u = aK
		v = bs
		w = bW
		x = h
		y = i
		z = bt
		A = bu
		B = 11
		goto a
	}
	hk = bZ
	goto bk
dZ:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	bZ = 0
	goto f
dT:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	hc = lZ
	goto dU
dV:
	he = 0
	if aL == he {
		eL = he
		goto B
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+uint32(_consts[81]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+uint32(_consts[82]))))
	if hf == 0 {
		goto d0
	}
	if aL == 1 {
		goto n
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+uint32(_consts[81]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l7+hf<<4)+uint32(_consts[82]))))
	if hg == 0 {
		goto d1
	}
	if aL == 2 {
		goto n
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[81]))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l9+hg<<4)+uint32(_consts[82]))))
	if hh == 0 {
		goto d2
	}
	if aL == 3 {
		goto n
	}
	hi = 4
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ma)+uint32(_consts[81]))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+hh<<(uint(hi)%32))+uint32(_consts[82]))))
	if mc == 0 {
		eL = hi
		goto B
	}
n:
	eL = 0
B:
	bZ = eL
	goto f
d0:
	bZ = 1
	goto f
d1:
	bZ = 2
	goto f
d2:
	bZ = 3
	goto f
dW:
	m.StepsLeft = b - 1
	Fn9640(m, 16948654, 16906952, 365, 16855314)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dZ
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eM = c + 12
	mn = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = 1
	mo = base.B2i32(uint32(eN) < uint32(b0))
	if uint32(eN) < uint32(b0) {
		goto d3
	}
	hm = eN
d4:
	hn = mn + hm
	*(*int32)(unsafe.Add(a, uint32(eM))) = hn
	mp = base.B2i32(aK == 2)
	if aK == 2 {
		goto d5
	}
	ho = br
d6:
	G = hn
	c4 = bq
	E = O
	eZ = mp
	aM = eM
	I = ho
	J = aK
	P = bs
	Q = mo
	K = bt
	L = bu
	goto bo
d3:
	hm = b0
	goto d4
d5:
	ho = 18098108
	goto d6
bm:
	hp = eP
	goto bn
bp:
	if I != 0 {
		dA = e
		ca = G
		cb = c4
		a9 = eZ
		ba = aM
		bb = P
		bc = Q
		bd = K
		goto k
	}
	c5 = c4 & 255
	hq = base.B2i32(c5 == e)
	if c5 == e {
		dA = e
		ca = G
		cb = c5
		a9 = hq
		ba = aM
		bb = P
		bc = Q
		bd = K
		goto k
	}
	c6 = c5 - 43
	bv = hq
	goto bq
br:
	switch c6 {
	case 0, 2:
	default:
		aS = e
		as = G
		at = c6
		au = bv
		av = aM
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	c7 = base.B2i32(uint32(G) < uint32(mt))
	goto bs
bt:
	hr = mu
	goto bu
bv:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(g == 12) != 0 {
		goto d7
	}
d8:
	mx = m.G1
	if mx == 0 {
		goto d9
	}
	goto bw
d7:
	m.StepsLeft = b - 1
	Fn9436(m, c, d, E, 18098120)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		j = c
		k = e
		l = f
		n = G
		o = c7
		p = E
		q = bv
		r = d
		s = aM
		t = I
		u = J
		v = P
		w = Q
		x = h
		y = i
		z = K
		A = L
		B = 12
		goto a
	}
	goto d8
d9:
	az = 0
	goto b
bx:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	c8 = base.B2i32(uint32((mz-48)&255) < 10)
	goto by
bz:
	if c8 != 0 {
		hz = G
		hA = c8
		e2 = bv
		e3 = aM
		goto bJ
	}
	hs = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	mB = base.B2i32(0 <= hs)
	if 0 <= hs {
		aS = e
		as = G
		at = mB
		au = bv
		av = aM
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ht = c + 40
	mD = *(*int32)(unsafe.Add(a, uint32(ht)))
	b1 = ht
	c9 = mD
	da = mC - G
	goto bA
bB:
	m.StepsLeft = b - 1
	mF = Fn9124(m, c9, G, da)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		j = c
		k = e
		l = f
		n = G
		o = b1
		p = E
		q = c9
		r = d
		s = da
		t = I
		u = J
		v = P
		w = Q
		x = h
		y = i
		z = K
		A = L
		B = 13
		goto a
	}
	ao = mF
	goto bC
bD:
	hu = base.B2i32(ao == 0)
	if ao == 0 {
		aS = e
		as = G
		at = b1
		au = hu
		av = ao
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b1)))
	db = mI
	b2 = hu
	goto bE
bF:
	m.StepsLeft = b - 1
	mK = Fn9123(m, db, G, ao)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		j = c
		k = e
		l = f
		n = G
		o = db
		p = E
		q = b2
		r = d
		s = ao
		t = I
		u = J
		v = P
		w = Q
		x = h
		y = i
		z = K
		A = L
		B = 14
		goto a
	}
	af = mK
	goto bG
bH:
	mN = base.B2i32(af < 0)
	if af < 0 {
		aS = e
		as = af
		at = mN
		au = b2
		av = ao
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO+472)))
	if uint32(af) <= 130047 {
		goto ea
	}
	e1 = 0
eb:
	hx = base.B2i32(e1 == 0)
	if e1 == 0 {
		aS = e
		as = af
		at = hx
		au = b2
		av = ao
		aw = P
		ax = Q
		ay = K
		goto c
	}
	hy = hx
	goto bI
ea:
	e0 = 3
	hv = 8
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(hv)%32)))+uint32(_consts[78]))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(e0)%32))&31|mQ<<5)+uint32(_consts[79]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(af&7|mR<<(uint(e0)%32))+uint32(_consts[80]))))
	e1 = base.B2i32(uint32(int32(uint32(hw&240)>>4)) <= uint32(mP)) & int32(uint32(hw&hv)>>(uint(e0)%32))
	goto eb
bK:
	e4 = c + 12
	dc = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = c + 16
	hB = *(*int32)(unsafe.Add(a, uint32(e5)))
	hC = base.B2i32(uint32(hB) <= uint32(dc))
	if uint32(hB) <= uint32(dc) {
		aS = e
		as = dc
		at = hC
		au = e2
		av = e3
		aw = e5
		ax = e4
		ay = K
		goto c
	}
	hD = dc
	hE = hC
	hF = 0
	ag = e5
	ah = e4
	ai = c + 40
	goto bL
bN:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	b3 = mV
	dd = base.B2i32(base.B2i32(uint32((mU-48)&255) < 10) == 0)
	goto bO
bP:
	if dd == 0 {
		goto ec
	}
	mX = base.B2i32(0 <= base.I32_extend8_s(b3))
	if 0 <= base.I32_extend8_s(b3) {
		ar = ap
		b7 = R
		b8 = mX
		aQ = dd
		aR = V
		goto h
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ag)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	de = mZ
	df = mY - R
	goto bQ
ec:
	hM = R
	b4 = b3
	dh = 1
	goto bZ
bR:
	m.StepsLeft = b - 1
	m1 = Fn9124(m, de, R, df)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		j = c
		k = ap
		l = f
		n = R
		o = de
		p = E
		q = df
		r = d
		s = V
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 15
		goto a
	}
	aq = m1
	goto bS
bT:
	m4 = base.B2i32(aq == 0)
	if aq == 0 {
		ar = ap
		b7 = R
		b8 = m4
		aQ = aq
		aR = V
		goto h
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	dg = m5
	goto bU
bV:
	m.StepsLeft = b - 1
	m7 = Fn9123(m, dg, R, aq)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		j = c
		k = ap
		l = f
		n = R
		o = dg
		p = E
		q = aq
		r = d
		s = V
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 16
		goto a
	}
	aj = m7
	goto bW
bX:
	na = base.B2i32(aj < 0)
	if aj < 0 {
		ar = ap
		b7 = na
		b8 = aj
		aQ = aq
		aR = V
		goto h
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb+472)))
	if uint32(aj) <= 130047 {
		goto ed
	}
	e7 = 0
ee:
	hK = base.B2i32(e7 == 0)
	if e7 == 0 {
		ar = ap
		b7 = hK
		b8 = aj
		aQ = aq
		aR = V
		goto h
	}
	hL = hK
	goto bY
ed:
	e6 = 3
	hI = 8
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(hI)%32)))+uint32(_consts[78]))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(e6)%32))&31|nd<<5)+uint32(_consts[79]))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj&7|ne<<(uint(e6)%32))+uint32(_consts[80]))))
	e7 = base.B2i32(uint32(int32(uint32(hJ&240)>>4)) <= uint32(nc)) & int32(uint32(hJ&hI)>>(uint(e6)%32))
	goto ee
b0:
	ng = base.I32_div_u_s(-2147483601-b4, int32(10))
	di = base.B2i32(uint32(V) <= uint32(ng))
	goto b1
b2:
	if di != 0 {
		fi = ap
		goto b7
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dj = ni
	goto b3
b4:
	b5 = 0
	nk = m.G1
	if nk == 2 {
		goto ef
	}
	a7 = c
	e8 = d
	e9 = dj
	dk = 16830110
	dl = 14
	hN = b5
	hO = b5
	hP = b5
eg:
	nx = m.G1
	if nx == 2 {
		goto eh
	}
	fa = b5
ei:
	nE = m.G1
	if nE == 0 {
		goto ej
	}
	bw = e8
	dm = e9
	fb = hN
	hT = b5
	aO = hO
	fc = hP
ek:
	nI = m.G1
	if nI == 0 {
		goto el
	}
	dn = a7
	do = dm
	dp = dk
em:
	nJ = m.G1
	hV = 0
	if base.B2i32(nJ == hV)|base.B2i32(fa == hV) != 0 {
		goto en
	}
eo:
	nL = m.G1
	if nL == 0 {
		goto C
	}
	fd = dn
	fe = do
	ff = dp
ep:
	nM = m.G1
	if nM == 0 {
		goto eq
	}
	fg = fd
	fh = fe
er:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(fa == 1) != 0 {
		goto es
	}
C:
	nR = m.G1
	if nR == 0 {
		goto et
	}
D:
	n1 = m.G1
	if n1 == 1 {
		j = c
		k = dj
		l = f
		n = di
		o = b4
		p = E
		q = dh
		r = d
		s = V
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 17
		goto a
	}
	goto b5
ef:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 32
	no = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(aN)))
	nq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	nu = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	nv = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	nw = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	a7 = np
	e8 = nq
	e9 = nr
	dk = ns
	dl = nt
	hN = nw
	hO = nu
	hP = nv
	goto eg
E:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = h0
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = hX
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = hZ
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = fc
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = fb
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 32
	goto D
eh:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	fa = nD
	goto ei
ej:
	nF = m.G0
	hQ = nF - 16
	m.G0 = hQ
	m.StepsLeft = b - 1
	nG = Fn9434(m, a7, e8, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nH = Fn9434(m, a7, e9, 0)
	a = m.M
	b = m.StepsLeft
	hR = a7 + 62
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	bw = nG
	dm = nH
	fb = hS
	hT = base.B2i32(hS != 8)
	aO = hQ
	fc = hR
	goto ek
el:
	if hT != 0 {
		fd = a7
		fe = dm
		ff = dk
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dk
	hU = *(*int32)(unsafe.Add(a, uint32(a7)))
	p4 = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(aO))) = p4
	dn = hU + 276
	do = dm - bw
	dp = hU + 4
	goto em
en:
	m.StepsLeft = b - 1
	Fn9118(m, dp, dn, bw, do, 253, aO)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		hX = dn
		hY = do
		hZ = dp
		h0 = 0
		goto E
	}
	goto eo
eq:
	nN = fb + 1
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(nN)
	nO = *(*int32)(unsafe.Add(a, uint32(fd+4)))
	fg = nO
	fh = fe - bw
	goto er
es:
	m.StepsLeft = b - 1
	Fn9435(m, fg, bw, fh, ff, dl)
	a = m.M
	b = m.StepsLeft
	hW = 1
	nQ = m.G1
	if nQ == hW {
		hX = fg
		hY = fh
		hZ = ff
		h0 = hW
		goto E
	}
	goto C
et:
	m.G0 = aO + 16
	goto D
b6:
	az = 0
	goto b
b8:
	n4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b6 = dh + n4
	*(*int32)(unsafe.Add(a, uint32(ah))) = b6
	fj = V * 10
	h1 = fj + b4 - 48
	h2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	h3 = base.B2i32(uint32(b6) < uint32(h2))
	if uint32(b6) < uint32(h2) {
		ap = fi
		R = b6
		hG = h3
		hH = fj
		V = h1
		goto bM
	}
	h4 = b6
	h5 = h3
	h6 = fj
	h7 = h1
	goto b9
ca:
	dq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h9 = base.B2i32(uint32(h8) <= uint32(dq))
	if uint32(h8) <= uint32(dq) {
		aS = ar
		as = dq
		at = h9
		au = aQ
		av = aR
		aw = ag
		ax = ah
		ay = ai
		goto c
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	bx = n6
	dr = h9
	goto cb
cc:
	ds = 0
	n8 = m.G1
	if n8 == 2 {
		goto eu
	}
	a8 = c
	ia = ds
	ib = ds
	ic = ds
ev:
	oh = m.G1
	if oh == 2 {
		goto ew
	}
	fk = ds
ex:
	oo = m.G1
	if oo == 0 {
		goto ey
	}
	b9 = ia
	du = ib
	dv = ic
ez:
	or = m.G1
	if or == 0 {
		goto eA
	}
	dw = du
eB:
	ot = m.G1
	ie = 0
	if base.B2i32(ot == ie)|base.B2i32(fk == ie) != 0 {
		goto eC
	}
	fl = b9
eD:
	ow = m.G1
	if ow == 0 {
		fm = fl
		goto eE
	}
	dx = fl
	ig = dw
eF:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(fk == 1) != 0 {
		goto eG
	}
	ii = dx
eH:
	fm = ii
eE:
	oA = m.G1
	if oA == 0 {
		goto eI
	}
F:
	oL = m.G1
	if oL == 1 {
		j = c
		k = ar
		l = f
		n = bx
		o = dr
		p = E
		q = aQ
		r = d
		s = aR
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 18
		goto a
	}
	goto cd
eu:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 16
	oc = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(dt)))
	oe = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	of = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	og = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	a8 = od
	ia = og
	ib = oe
	ic = of
	goto ev
G:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = io
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a8
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = in
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = dv
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 16
	goto F
ew:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	fk = on
	goto ex
ey:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(a8+61))))
	oq = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	id = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	b9 = id
	du = base.B2i32(op != 1)
	dv = oq - id
	goto ez
eA:
	if du != 0 {
		dx = b9
		ig = du
		goto eF
	}
	os = *(*int32)(unsafe.Add(a, uint32(a8+40)))
	dw = os
	goto eB
eC:
	m.StepsLeft = b - 1
	ou = Fn9124(m, dw, b9, dv)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		im = b9
		in = dw
		io = 0
		goto G
	}
	fl = ou
	goto eD
eG:
	m.StepsLeft = b - 1
	oy = Fn9121(m, dx, dv)
	a = m.M
	b = m.StepsLeft
	ih = 1
	oz = m.G1
	if oz == ih {
		im = dx
		in = ig
		io = ih
		goto G
	}
	ii = oy
	goto eH
eI:
	ij = a8 + 12
	oB = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = 1
	if uint32(fm) <= uint32(ik) {
		goto eJ
	}
	il = fm
eK:
	*(*int32)(unsafe.Add(a, uint32(ij))) = oB + il
	goto F
eJ:
	il = ik
	goto eK
ce:
	ip = base.B2i32(ar == bx)
	if ar == bx {
		dA = ip
		ca = bx
		cb = dr
		a9 = aQ
		ba = aR
		bb = ag
		bc = ah
		bd = ai
		goto k
	}
	iq = ip
	goto cf
cg:
	oO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dz = oO
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn9436(m, c, d, dz, 18098108)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		j = c
		k = dz
		l = f
		n = as
		o = at
		p = E
		q = au
		r = d
		s = av
		t = I
		u = J
		v = aw
		w = ax
		x = h
		y = i
		z = ay
		A = L
		B = 19
		goto a
	}
	goto cj
ck:
	az = 0
	goto b
cl:
	dB = dA
	goto cm
cn:
	ir = oS
	goto co
cp:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(g == 20) != 0 {
		goto eL
	}
eM:
	oW = m.G1
	if oW == 0 {
		goto eN
	}
	goto cq
eL:
	m.StepsLeft = b - 1
	Fn9436(m, c, d, E, I)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		j = c
		k = dB
		l = f
		n = ca
		o = cb
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 20
		goto a
	}
	goto eM
eN:
	az = 0
	goto b
cr:
	is = 1
	fn = 0
	cc = is
	cd = base.B2i32(J != is)
	goto cs
ct:
	if cd != 0 {
		dL = fn
		goto r
	}
	dC = ab + 8
	goto cu
cv:
	m.StepsLeft = b - 1
	o0 = Fn9457(m, c, h, E, dC)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		j = c
		k = dC
		l = f
		n = cc
		o = cd
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 21
		goto a
	}
	dD = o0
	goto cw
cx:
	it = o2
	goto cy
cz:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(g == 22) != 0 {
		goto eO
	}
eP:
	pM = m.G1
	if pM == 0 {
		goto eQ
	}
	goto cA
eO:
	ce = 0
	o4 = m.G1
	if o4 == 2 {
		goto eR
	}
	be = c
	fo = d
	fp = E
	dE = 16830110
	dF = 14
	iu = ce
	iv = ce
	iw = ce
eS:
	ph = m.G1
	if ph == 2 {
		goto eT
	}
	fq = ce
eU:
	po = m.G1
	if po == 0 {
		goto eV
	}
	by = fo
	dG = fp
	fr = iu
	iA = ce
	aU = iv
	fs = iw
eW:
	ps = m.G1
	if ps == 0 {
		goto eX
	}
	dH = be
	dI = dG
	dJ = dE
eY:
	pt = m.G1
	iC = 0
	if base.B2i32(pt == iC)|base.B2i32(fq == iC) != 0 {
		goto eZ
	}
e0:
	pv = m.G1
	if pv == 0 {
		goto H
	}
	ft = dH
	fu = dI
	fv = dJ
e1:
	pw = m.G1
	if pw == 0 {
		goto e2
	}
	fw = ft
	fx = fu
e3:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(fq == 1) != 0 {
		goto e4
	}
H:
	pB = m.G1
	if pB == 0 {
		goto e5
	}
I:
	pL = m.G1
	if pL == 1 {
		j = c
		k = dD
		l = f
		n = cc
		o = cd
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 22
		goto a
	}
	goto eP
eR:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 32
	o8 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	pa = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	pf = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	pg = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	be = o9
	fo = pa
	fp = pb
	dE = pc
	dF = pd
	iu = pg
	iv = pe
	iw = pf
	goto eS
J:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = iH
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = iE
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = fs
	*(*int32)(unsafe.Add(a, uint32(aV)+28)) = fr
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 32
	goto I
eT:
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk - 4
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	fq = pn
	goto eU
eV:
	pp = m.G0
	ix = pp - 16
	m.G0 = ix
	m.StepsLeft = b - 1
	pq = Fn9434(m, be, fo, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pr = Fn9434(m, be, fp, 0)
	a = m.M
	b = m.StepsLeft
	iy = be + 62
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	by = pq
	dG = pr
	fr = iz
	iA = base.B2i32(iz != 8)
	aU = ix
	fs = iy
	goto eW
eX:
	if iA != 0 {
		ft = be
		fu = dG
		fv = dE
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = dE
	iB = *(*int32)(unsafe.Add(a, uint32(be)))
	p5 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aU))) = p5
	dH = iB + 276
	dI = dG - by
	dJ = iB + 4
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn9118(m, dJ, dH, by, dI, 253, aU)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		iE = dH
		iF = dI
		iG = dJ
		iH = 0
		goto J
	}
	goto e0
e2:
	px = fr + 1
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(px)
	py = *(*int32)(unsafe.Add(a, uint32(ft+4)))
	fw = py
	fx = fu - by
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn9435(m, fw, by, fx, fv, dF)
	a = m.M
	b = m.StepsLeft
	iD = 1
	pA = m.G1
	if pA == iD {
		iE = fw
		iF = fx
		iG = fv
		iH = iD
		goto J
	}
	goto H
e5:
	m.G0 = aU + 16
	goto I
eQ:
	az = 0
	goto b
cB:
	iI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if iI != 0 {
		dL = iI
		goto r
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dK = pO
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn9436(m, c, d, dK, 18098108)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		j = c
		k = dK
		l = f
		n = cc
		o = cd
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 23
		goto a
	}
	goto cE
cF:
	az = 0
	goto b
cG:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = E
	if i != 0 {
		goto e6
	}
	iJ = dL
e7:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = iJ
	goto cH
e6:
	iJ = 0 - dL
	goto e7
cI:
	m.G0 = ab + 16
	m.StepsLeft = b
	return az
}
