package p84

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p74"
	"unsafe"
)

func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, f0, f1, f2, f3, f4, C, f5, f6, f7, f8, f9, ga, gb, gc, A int32
	var ad, o, dj, bD, bE, dk, dl, gd, ge, gf, gg, gh, gi, gj, d, gk int32
	var gl, dm, dn, aH, aI, y, gm, do, gn, R, aJ, dp, gp, bF, bG, ae int32
	var dq, af, ag, aK, w, n, t, gq, dr, gr, ds, dt, gs, gt, gu, gv int32
	var gw, du, gx, gy, q, dv, gz, gA, gB, gC, gD, gE, gF, S, gG, ah int32
	var gH, bH, ai, gI, dw, bI, gJ, dx, gK, gL, gM, dy, gN, I, gO, gP int32
	var gQ, dz, gR, aj, gS, gT, gU, bJ, gV, gW, aL, gX, gY, gZ, bK, bL int32
	var g0, g1, bM, g2, g3, g4, ak, al, am, g5, g6, g7, g8, g9, ha, dA int32
	var hb, hc, hd, dB, he, bN, hf, dC, hg, aM, hh, hi, hj, dD, hk, dE int32
	var an, hl, dF, dG, dH, u, hm, dI, bO, J, hn, aN, ho, bP, hp, hq int32
	var hr, hs, ht, dJ, hu, hv, aO, dK, hw, hx, hy, hz, hA, hB, hC, dL int32
	var hD, dM, K, dN, hE, hF, hG, dO, hH, hI, bQ, hJ, dP, hK, hL, hM int32
	var hN, hO, hP, hQ, dQ, hR, hS, hT, dR, hU, dS, hV, hW, aP, hX, hY int32
	var hZ, h0, T, h1, aQ, h2, h3, h4, h5, h6, aR, h7, h8, h9, ia, D int32
	var U, ao, dT, ib, ic, id, ie, ig, ih, ii, bR, ij, V, ik, il, dU int32
	var dV, dW, aS, aT, im, bS, dX, in, dY, io, ip, iq, dZ, ir, d0, aU int32
	var aV, is, it, bT, iu, d1, iv, iw, d2, d3, d4, d5, ix, iy, iz, iA int32
	var iB, iC, aW, iD, iE, iF, d6, iG, L, iH, iI, aX, iJ, iK, d7, d8 int32
	var r, bU, bV, iL, d9, iM, iN, iO, iP, iQ, ea, iR, iS, s, eb, iT int32
	var iU, iV, iW, iX, iY, iZ, W, i0, ap, i1, bW, aq, i2, ec, bX, i3 int32
	var ed, i4, i5, i6, ee, i7, N, i8, i9, ja, ef, jb, ar, jc, jd, je int32
	var bY, jf, jg, aY, jh, ji, jj, bZ, b0, jk, jl, b1, jm, jn, jo, as int32
	var at, au, jp, jq, jr, js, jt, ju, eg, jv, jw, jx, eh, jy, c, jz int32
	var jA, aZ, X, jB, b2, a0, ei, b3, b4, jC, ej, b5, b6, b7, jD, a1 int32
	var jE, jF, jG, jH, jI, b8, jJ, jK, jL, a2, b9, ek, jM, jN, jO, jP int32
	var jQ, jR, jS, el, jT, jU, ca, jV, em, en, jW, jX, eo, jY, jZ, j0 int32
	var j1, j2, j3, j4, cb, j5, j6, j7, ep, j8, cc, j9, eq, p, er, ka int32
	var es, et, eu, a3, E, v, kb, kc, av, kd, ev, ke, ew, kf, kg, kh int32
	var ki, kj, ex, kk, kl, a4, ey, km, cd, kn, ko, kp, kq, kr, ks, kt int32
	var ku, ez, kv, kw, ce, kx, eA, ky, kz, cf, kA, kB, kC, kD, kE, kF int32
	var eB, kG, kH, kI, eC, kJ, eD, F, kK, kL, aw, eE, kM, a5, kN, kO int32
	var kP, kQ, kR, cg, kS, kT, kU, a6, ch, eF, kV, kW, kX, kY, kZ, k0 int32
	var k1, eG, k2, k3, ci, k4, eH, eI, k5, k6, eJ, k7, k8, k9, la, lb int32
	var lc, ld, cj, le, lf, lg, eK, lh, ax, li, lj, lk, ll, lm, ln, eL int32
	var lo, lp, ay, az, lq, lr, ls, lt, lu, lv, lw, ck, lx, eM, ly, eN int32
	var eO, lz, lA, cl, lB, a7, lC, lD, cm, lE, lF, eP, lG, eQ, lH, eR int32
	var eS, eT, lI, lJ, lK, lL, lM, lN, eU, lO, lP, lQ, cn, lR, eV, lS int32
	var O, co, lT, lU, lV, eW, lW, a8, lX, lY, lZ, l3, l4, l5, eX, l6 int32
	var l7, aA, aB, l8, l9, ma, mb, mc, md, me, cp, mf, eY, mg, eZ, e0 int32
	var mh, mi, cq, mj, a9, mk, ml, cr, mm, mn, e1, mo, e2, mp, e3, e4 int32
	var e5, mq, mr, ms, mt, mu, mv, e6, mw, mx, my, cs, mz, e7, mA, aC int32
	var ct, Y, mB, cu, cv, cw, cx, ba, bb, mC, e8, mD, mE, mF, mG, mH int32
	var e9, mI, mJ, bc, fa, mK, cy, mL, mM, mN, mO, mP, mQ, mR, mS, fb int32
	var mT, mU, cz, mV, fc, mW, mX, cA, mY, mZ, m0, m1, m2, m3, fd, m4 int32
	var m5, m6, fe, m7, cB, m8, aD, bd, be, Z, cC, ff, m9, fg, bf, na int32
	var fh, fi, fj, fk, fl, z, cD, cE, x, aa, cF, nb, nc, nd, fm, ne int32
	var fn, nf, ng, cG, fo, fp, nh, ni, fq, nj, nk, fr, cH, bg, bh, bi int32
	var nl, nm, bj, nn, no, np, nq, nr, ns, fs, nt, nu, cI, bk, nv, nw int32
	var nx, ny, nz, nA, nB, cJ, nC, ft, nD, nE, cK, nF, nG, fu, nH, fv int32
	var fw, nI, nJ, nK, nL, nM, nN, fx, nO, nP, nQ, nR, fy, nS, fz, fA int32
	var fB, fC, fD, fE, nT, nU, fF, G, cL, cM, B, cN, bl, nV, nW, fG int32
	var nX, fH, cO, nY, cP, bm, ab, ac, aE, fI, fJ, nZ, bn, n0, n1, n2 int32
	var n3, n4, bo, n5, n6, n7, n8, bp, cQ, cR, fK, n9, oa, ob, oc, od int32
	var oe, of, fL, og, oh, oi, cS, cT, oj, fM, ok, ol, fN, om, on, oo int32
	var op, oq, or, os, bq, ot, ou, ov, fO, ow, cU, ox, br, oy, oz, oA int32
	var fP, cV, aF, cW, cX, cY, cZ, oB, oC, oD, aG, bs, bt, bu, bv, bw int32
	var bx, oE, oF, oG, fQ, c0, c1, by, c2, c3, c4, oH, oI, bz, oJ, oK int32
	var oL, fR, c5, c6, c7, c8, c9, da, oM, oN, bA, oO, oP, oQ, fS, db int32
	var dc, dd, de, df, dg, oR, oS, bB, oT, oU, oV, bC, dh, fT, di, fU int32
	var fV, fW, oW, oX, oY, fX, fY, oZ, fZ, P, o0, e, f, g, h, i int32
	var j, k, l, o1, o2, o3, o4, o5, o6, H, o7, o8, o9 int32
	_ = nG
	Q = 0
	f0 = m.G1
	if f0 == 2 {
		goto G
	}
	A = l0
	ad = l1
	o = l2
	dj = Q
	bD = Q
	bE = Q
	dk = Q
	dl = Q
H:
	gd = m.G1
	if gd == 2 {
		goto I
	}
	d = Q
J:
	gk = m.G1
	if gk == 0 {
		goto K
	}
	aH = dj
	aI = dk
	y = dl
L:
	gm = m.G1
	if gm == 0 {
		goto M
	}
	af = A
	ag = ad
	aK = aH
	w = bD
	n = bE
	t = aI
N:
	gq = m.G1
	if af != 0 {
		goto O
	}
	dr = 1
P:
	if dr != 0 {
		goto Q
	}
	dC = af
R:
	hg = m.G1
	if hg != 0 {
		goto S
	}
	aM = base.B2i32(n&1 == 0)
T:
	hh = m.G1
	if aM|hh != 0 {
		goto U
	}
	an = n >> 1
V:
	hl = m.G1
	if hl == 0 {
		goto W
	}
	dG = aM
X:
	dH = dG
	u = an
Y:
	hm = m.G1
	if hm == 0 {
		goto Z
	}
	bO = dH
	J = ag
aa:
	hn = m.G1
	if hn == 0 {
		goto ab
	}
	aN = bO
ac:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 2) != 0 {
		goto ad
	}
	dS = aN
ae:
	hV = m.G1
	if hV == 0 {
		goto af
	}
	aP = dS
ag:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(d == 3) != 0 {
		goto ah
	}
ai:
	hZ = m.G1
	if hZ == 0 {
		goto aj
	}
	T = aP
ak:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 4) != 0 {
		goto al
	}
	L = w
am:
	iH = m.G1
	if iH == 0 {
		goto an
	}
	d7 = T
	d8 = J
ao:
	r = d7
	bU = d8
	bV = L
ap:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
	c = bV
ar:
	jz = m.G1
	if jz == 0 {
		goto as
	}
	aZ = bU
	X = o
at:
	jB = m.G1
	if jB == 0 {
		goto au
	}
	b5 = aZ
	b6 = X
	b7 = t
av:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	cc = b5
ax:
	j9 = m.G1
	if j9 == 0 {
		P = cc
		goto b
	}
	eq = cc
	p = b6
	er = b7
ay:
	ka = m.G1
	if ka == 0 {
		goto az
	}
	a3 = eq
	E = u
	v = er
aA:
	kb = m.G1
	if kb == 0 {
		goto aB
	}
	av = n
aC:
	kd = m.G1
	if av != 0 {
		goto aD
	}
	ev = 1
aE:
	if ev != 0 {
		goto aF
	}
	F = av
aG:
	kK = m.G1
	kL = m.G1
	if kL != 0 {
		goto aH
	}
	aw = base.B2i32(r != 2)
aI:
	if aw != 0 {
		goto aJ
	}
	eE = 1
aK:
	if eE != 0 {
		goto aL
	}
	O = r
	co = aw
aM:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
	eW = co
aO:
	lW = m.G1
	if lW != 0 {
		goto aP
	}
	a8 = O
aQ:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
	e7 = O
aS:
	mA = m.G1
	if mA == 0 {
		P = a8
		goto b
	}
	aC = e7
	ct = a8
	Y = F
aT:
	mB = m.G1
	if mB == 0 {
		goto aU
	}
	cx = aC
	ba = ct
	bb = E
aV:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	cB = cx
aX:
	m8 = m.G1
	if m8 == 0 {
		G = cB
		cL = ba
		cM = p
		B = bb
		cN = Y
		bl = v
		goto j
	}
	aD = cB
	bd = ba
	be = p
	Z = bb
	cC = Y
	ff = v
aY:
	m9 = m.G1
	if m9 == 0 {
		goto aZ
	}
	fi = bd
	fj = be
	fk = Z
	fl = ff
a0:
	z = aD
	cD = fi
	cE = fj
	x = fk
	aa = cC
	cF = fl
a1:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(d == 13) != 0 {
		goto a2
	}
	fm = cD
a3:
	ne = m.G1
	if ne == 0 {
		goto a4
	}
	bg = fm
	bh = cE
	bi = cF
a5:
	nl = m.G1
	if nl == 0 {
		goto a6
	}
	bj = bg
a7:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(d == 14) != 0 {
		goto a8
	}
a9:
	fy = bj
ba:
	nS = m.G1
	if nS == 0 {
		goto bb
	}
	fz = z
	fA = fy
	fB = bh
	fC = x
	fD = aa
	fE = bi
bc:
	nT = m.G1
	if nT == 0 {
		goto bd
	}
	fF = fz
be:
	G = fF
	cL = fA
	cM = fB
	B = fC
	cN = fD
	bl = fE
j:
	nV = m.G1
	nW = m.G1
	if nW != 0 {
		goto bf
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	nX = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = nX - fH
	nY = base.B2i32(B < cO)
	if B < cO {
		goto bg
	}
	cP = cO
bh:
	bm = fH
	ab = fG
	ac = cP
	aE = nY
	fI = base.B2i32(0 < cP)
bi:
	if fI != 0 {
		goto bj
	}
	fJ = 1
bk:
	if fJ != 0 {
		goto bl
	}
	br = bm
bm:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(d == 16) != 0 {
		goto bn
	}
	fP = br
bo:
	cV = G
	aF = fP
	cW = ab
	cX = B
	cY = ac
	cZ = aE
k:
	oB = m.G1
	if oB == 0 {
		goto bp
	}
	aG = cV
	bs = aF
	bt = cW
	bu = cX
	bv = c
	bw = cY
	bx = cZ
l:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(d == 17) != 0 {
		goto bq
	}
br:
	oG = m.G1
	if oG == 0 {
		goto bs
	}
	fQ = aG
	c0 = bs
	c1 = bt
	by = bu
	c2 = bv
	c3 = bw
	c4 = bx
bt:
	oH = m.G1
	if oH == 0 {
		goto bu
	}
	bz = fQ
bv:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(d == 18) != 0 {
		goto bw
	}
bx:
	oL = m.G1
	if oL == 0 {
		goto by
	}
	fR = bz
	c5 = c0
	c6 = c1
	c7 = by
	c8 = c2
	c9 = c3
	da = c4
bz:
	oM = m.G1
	if oM == 0 {
		goto bA
	}
	bA = fR
bB:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(d == 19) != 0 {
		goto bC
	}
bD:
	oQ = m.G1
	if oQ == 0 {
		goto bE
	}
	fS = bA
	db = c5
	dc = c6
	dd = c7
	de = c8
	df = c9
	dg = da
bF:
	oR = m.G1
	if oR == 0 {
		goto bG
	}
	bB = fS
bH:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(d == 20) != 0 {
		goto bI
	}
bJ:
	oV = m.G1
	if oV == 0 {
		goto bK
	}
	bC = bB
	dh = db
	fT = dc
	di = dd
	fU = de
	fV = df
	fW = dg
bL:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(d == 21) != 0 {
		goto bM
	}
	fX = dh
bN:
	if di != 0 {
		goto bO
	}
	fY = bC
bP:
	oZ = m.G1
	if oZ != 0 {
		goto bQ
	}
	fZ = fY
bR:
	P = fZ
b:
	o0 = m.G1
	if o0 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 32
	f4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(C)))
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	A = f5
	ad = gc
	o = f6
	dj = f7
	bD = f8
	bE = ga
	dk = f9
	dl = gb
	goto H
a:
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = l
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 4
	o6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = y
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 32
	m.StepsLeft = b
	return 0
I:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	d = gj
	goto J
K:
	gl = m.G0
	dm = gl - 16
	m.G0 = dm
	dn = 0
	aH = dn
	aI = base.B2i32(A < dn)
	y = dm
	goto L
M:
	if aI != 0 {
		aG = A
		bs = ad
		bt = o
		bu = aH
		bv = bD
		bw = bE
		bx = aI
		goto l
	}
	do = 2
	if A != 0 {
		goto bT
	}
	R = aH
	aJ = do
bU:
	if uint32(A) <= uint32(R) {
		goto bV
	}
	dp = R << 2
	gp = *(*int32)(unsafe.Add(a, uint32(dp+ad)))
	bF = dp
	bG = gp
	ae = R + 1
bW:
	dq = base.B2i32(A != ae)
	if A != ae {
		aG = A
		bs = dq
		bt = o
		bu = bF
		bv = bG
		bw = aJ
		bx = ae
		goto l
	}
	af = base.B2i32(aJ != 2)
	ag = dq
	aK = bF
	w = bG
	n = aJ
	t = ae
	goto N
bT:
	gn = *(*int32)(unsafe.Add(a, uint32(ad)))
	R = 1
	aJ = gn
	goto bU
bV:
	bF = R
	bG = do
	ae = R
	goto bW
O:
	dr = gq
	goto P
Q:
	gr = m.G1
	ds = 0
	if base.B2i32(gr == ds)|base.B2i32(d == ds) != 0 {
		goto bX
	}
	bN = af
bY:
	hf = m.G1
	if hf == 0 {
		goto bZ
	}
	dC = bN
	goto R
bX:
	dt = 0
	gs = m.G1
	if gs == 2 {
		goto b0
	}
	q = o
	dv = dt
b1:
	gz = m.G1
	if gz == 2 {
		goto b2
	}
	S = dt
b3:
	gG = m.G1
	if gG != 0 {
		goto b4
	}
	ah = base.B2i32(q == 0)
b5:
	gH = m.G1
	if gH == 0 {
		goto b6
	}
	ai = ah
b7:
	gI = m.G1
	if ai != 0 {
		goto b8
	}
	dw = 1
b9:
	bI = 0
	gJ = m.G1
	if base.B2i32(gJ == bI)|base.B2i32(S == bI) != 0 {
		goto ca
	}
	dx = bI
cb:
	if dx != 0 {
		goto cc
	}
cd:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(S == 1) != 0 {
		goto ce
	}
	I = ai
cf:
	gO = m.G1
	if gO == 0 {
		goto cg
	}
	aj = I
e:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(S == 2) != 0 {
		goto ch
	}
ci:
	gU = m.G1
	if gU == 0 {
		goto cj
	}
	bJ = aj
ck:
	gV = m.G1
	if gV == 0 {
		goto cl
	}
	aL = q
cm:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(S == 3) != 0 {
		goto cn
	}
co:
	gZ = m.G1
	if gZ == 0 {
		goto cp
	}
	bK = aL
	bL = bJ
m:
	g0 = m.G1
	if g0 == 0 {
		goto cq
	}
	bM = bK
cr:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(S == 4) != 0 {
		goto cs
	}
ct:
	g4 = m.G1
	if g4 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	he = m.G1
	if he == 1 {
		e = af
		f = ag
		g = o
		h = aK
		i = w
		j = n
		k = t
		l = 0
		goto a
	}
	bN = dB
	goto bY
b0:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 8
	gw = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(du)))
	gy = *(*int32)(unsafe.Add(a, uint32(du)+4))
	q = gx
	dv = gy
	goto b1
c:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = am
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = ak
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = al
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	dB = 0
	goto n
b2:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	S = gF
	goto b3
b4:
	ah = dv
	goto b5
b6:
	if ah != 0 {
		aj = ah
		goto e
	}
	if q&3 != 0 {
		aj = ah
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if bH&2048 != 0 {
		aj = bH
		goto e
	}
	ai = base.B2i32(bH&16415 != 16389)
	goto b7
b8:
	dw = gI
	goto b9
ca:
	dx = dw
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn7454(m, q)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		ak = q
		al = ai
		am = 0
		goto c
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	gM = Fn3915(m, q, 17313132)
	a = m.M
	b = m.StepsLeft
	dy = 1
	gN = m.G1
	if gN == dy {
		ak = q
		al = ai
		am = dy
		goto c
	}
	I = gM
	goto cf
cg:
	if I == 0 {
		bJ = I
		goto ck
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if gP&1 == 0 {
		bK = q
		bL = I
		goto m
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+16)))
	gR = base.B2i32(dz&1 == 0)
	if dz&1 == 0 {
		bK = gR
		bL = I
		goto m
	}
	dB = I
	goto n
ch:
	m.StepsLeft = b - 1
	Fn3997(m, q)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		ak = q
		al = aj
		am = 2
		goto c
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = gW
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		ak = aL
		al = bJ
		am = 3
		goto c
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = g1
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3887(m, bM, 16861196, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		ak = bM
		al = bL
		am = 4
		goto c
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	dH = bN
	u = 0
	goto Y
S:
	aM = dC
	goto T
U:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(d == 1) != 0 {
		goto cv
	}
	dE = aK
cw:
	an = dE
	goto V
cv:
	m.StepsLeft = b - 1
	hj = Fn5792(m, n)
	a = m.M
	b = m.StepsLeft
	dD = 1
	hk = m.G1
	if hk == dD {
		e = aM
		f = ag
		g = o
		h = aK
		i = w
		j = n
		k = t
		l = dD
		goto a
	}
	dE = hj
	goto cw
W:
	dF = base.B2i32(an < 0)
	if an < 0 {
		fQ = dF
		c0 = ag
		c1 = o
		by = an
		c2 = w
		c3 = n
		c4 = t
		goto bt
	}
	dG = dF
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	dI = 2
	bO = dI
	J = base.B2i32(w == dI)
	goto aa
ab:
	if J != 0 {
		r = bO
		bU = J
		bV = w
		goto ap
	}
	aN = y + 12
	goto ac
ad:
	bP = 0
	hp = m.G1
	if hp == 2 {
		goto cx
	}
	aO = aN
	dK = bP
cy:
	hw = m.G1
	if hw == 2 {
		goto cz
	}
	dL = bP
cA:
	hD = m.G1
	if hD == 0 {
		goto cB
	}
	K = dK
	dN = bP
cC:
	hE = m.G1
	if hE == 0 {
		goto cD
	}
cE:
	hG = m.G1
	dO = 0
	if base.B2i32(hG == dO)|base.B2i32(dL == dO) != 0 {
		goto cF
	}
	bQ = K
cG:
	hJ = m.G1
	if hJ == 0 {
		goto cH
	}
cI:
	dP = bQ
cJ:
	hK = m.G1
	if hK == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hU = m.G1
	if hU == 1 {
		e = aN
		f = J
		g = o
		h = u
		i = w
		j = n
		k = t
		l = 2
		goto a
	}
	dS = dR
	goto ae
cx:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 8
	ht = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hv = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aO = hu
	dK = hv
	goto cy
cL:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = K
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	dR = 0
	goto o
cz:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	dL = hC
	goto cA
cB:
	dM = *(*int32)(unsafe.Add(a, uint32(aO)))
	K = dM
	dN = base.B2i32(dM == 0)
	goto cC
cD:
	if dN != 0 {
		goto p
	}
	if K&3 != 0 {
		goto p
	}
	hF = *(*int32)(unsafe.Add(a, uint32(K)))
	if hF&31 == 5 {
		dP = K
		goto cJ
	}
p:
	goto cE
cF:
	m.StepsLeft = b - 1
	hH = Fn5985(m, K, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto cL
	}
	bQ = hH
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ
	goto cI
cK:
	dR = dP
	goto o
af:
	hW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aP = hW
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7454(m, aP)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		e = aP
		f = J
		g = o
		h = u
		i = w
		j = n
		k = t
		l = 3
		goto a
	}
	goto ai
aj:
	h0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = h0
	goto ak
al:
	aQ = 0
	h2 = m.G1
	if h2 == 2 {
		goto cM
	}
	D = o
	U = 17313132
	ao = aQ
	dT = aQ
cN:
	ib = m.G1
	if ib == 2 {
		goto cO
	}
	bR = aQ
cP:
	ij = m.G1
	if ij != 0 {
		goto cQ
	}
	V = base.B2i32(D == 0)
cR:
	ik = m.G1
	if ik == 0 {
		goto cS
	}
	dW = aQ
	aS = ao
	aT = V
cT:
	im = m.G1
	if im == 0 {
		goto cU
	}
cV:
	in = m.G1
	dY = 0
	if base.B2i32(in == dY)|base.B2i32(bR == dY) != 0 {
		goto cW
	}
cX:
	ip = m.G1
	if ip == 0 {
		goto cY
	}
cZ:
	iq = m.G1
	if iq == 0 {
		goto c0
	}
	aU = aS
	aV = aT
f:
	is = m.G1
	if is == 0 {
		goto c1
	}
	bT = U
c2:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(bR == 1) != 0 {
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
q:
	iG = m.G1
	if iG == 1 {
		e = T
		f = J
		g = o
		h = u
		i = w
		j = n
		k = t
		l = 4
		goto a
	}
	L = d6
	goto am
cM:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	D = h7
	U = h8
	ao = ia
	dT = h9
	goto cN
r:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = d5
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = D
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d3
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	d6 = 0
	goto q
cO:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	bR = ii
	goto cP
cQ:
	V = dT
	goto cR
cS:
	if V != 0 {
		aU = ao
		aV = V
		goto f
	}
	if D&3 != 0 {
		aU = ao
		aV = V
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(D)))
	if il&31 != 12 {
		aU = ao
		aV = V
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dV = dU & -2
	dW = dV
	aS = dU
	aT = dV
	goto cT
cU:
	bS = dW
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == bS {
		goto cZ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bS+52)))
	if dX != 0 {
		bS = dX
		goto c6
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn3913(m, aT, U)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		d2 = U
		d3 = aS
		d4 = aT
		d5 = 0
		goto r
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	dZ = D + 20
	if aS&1 != 0 {
		goto c7
	}
	ir = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = ir
c8:
	d6 = d0
	goto q
c7:
	d0 = dZ
	goto c8
c1:
	it = *(*int32)(unsafe.Add(a, uint32(U)))
	bT = it
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3914(m, D, bT)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	iv = m.G1
	if iv == d1 {
		d2 = bT
		d3 = aU
		d4 = aV
		d5 = d1
		goto r
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	iI = base.B2i32(L == 0)
	if L == 0 {
		fR = T
		c5 = iI
		c6 = o
		c7 = u
		c8 = L
		c9 = n
		da = t
		goto bz
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	iJ = base.B2i32(aX == T)
	if aX == T {
		fS = iJ
		db = aX
		dc = o
		dd = u
		de = L
		df = n
		dg = t
		goto bF
	}
	iK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d7 = iK
	d8 = aX
	goto ao
aq:
	d9 = 0
	iM = m.G1
	if iM == 2 {
		goto c9
	}
	s = o
	eb = d9
da:
	iT = m.G1
	if iT == 2 {
		goto db
	}
	W = d9
dc:
	i0 = m.G1
	if i0 != 0 {
		goto dd
	}
	ap = base.B2i32(s == 0)
de:
	i1 = m.G1
	if i1 == 0 {
		goto df
	}
	aq = ap
dg:
	i2 = m.G1
	if aq != 0 {
		goto dh
	}
	ec = 1
di:
	bX = 0
	i3 = m.G1
	if base.B2i32(i3 == bX)|base.B2i32(W == bX) != 0 {
		goto dj
	}
	ed = bX
dk:
	if ed != 0 {
		goto dl
	}
dm:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(W == 1) != 0 {
		goto dn
	}
	N = aq
do:
	i8 = m.G1
	if i8 == 0 {
		goto dp
	}
	ar = N
g:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(W == 2) != 0 {
		goto dq
	}
dr:
	je = m.G1
	if je == 0 {
		goto ds
	}
	bY = ar
dt:
	jf = m.G1
	if jf == 0 {
		goto du
	}
	aY = s
dv:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(W == 3) != 0 {
		goto dw
	}
dx:
	jj = m.G1
	if jj == 0 {
		goto dy
	}
	bZ = aY
	b0 = bY
s:
	jk = m.G1
	if jk == 0 {
		goto dz
	}
	b1 = bZ
dA:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(W == 4) != 0 {
		goto dB
	}
dC:
	jo = m.G1
	if jo == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jy = m.G1
	if jy == 1 {
		e = r
		f = bU
		g = o
		h = u
		i = bV
		j = n
		k = t
		l = 5
		goto a
	}
	c = eh
	goto ar
c9:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 8
	iQ = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(ea)))
	iS = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	s = iR
	eb = iS
	goto da
d:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = au
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = as
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = at
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	eh = 0
	goto t
db:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	W = iZ
	goto dc
dd:
	ap = eb
	goto de
df:
	if ap != 0 {
		ar = ap
		goto g
	}
	if s&3 != 0 {
		ar = ap
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW&2048 != 0 {
		ar = bW
		goto g
	}
	aq = base.B2i32(bW&16415 != 16389)
	goto dg
dh:
	ec = i2
	goto di
dj:
	ed = ec
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn7454(m, s)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		as = s
		at = aq
		au = 0
		goto d
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	i6 = Fn3915(m, s, 17313132)
	a = m.M
	b = m.StepsLeft
	ee = 1
	i7 = m.G1
	if i7 == ee {
		as = s
		at = aq
		au = ee
		goto d
	}
	N = i6
	goto do
dp:
	if N == 0 {
		bY = N
		goto dt
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if i9&1 == 0 {
		bZ = s
		b0 = N
		goto s
	}
	ja = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+16)))
	jb = base.B2i32(ef&1 == 0)
	if ef&1 == 0 {
		bZ = jb
		b0 = N
		goto s
	}
	eh = N
	goto t
dq:
	m.StepsLeft = b - 1
	Fn3997(m, s)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		as = s
		at = ar
		au = 2
		goto d
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	jg = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = jg
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn3887(m, aY, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		as = aY
		at = bY
		au = 3
		goto d
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	jl = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = jl
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn3887(m, b1, 16861196, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		as = b1
		at = b0
		au = 4
		goto d
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = base.B2i32(n == 2)
	X = jA
	goto at
au:
	if aZ != 0 {
		eq = aZ
		p = X
		er = t
		goto ay
	}
	if X != 2 {
		goto dE
	}
	b3 = X
	b4 = t
dF:
	jC = base.B2i32(r != 2)
	if r != 2 {
		bC = r
		dh = jC
		fT = b3
		di = u
		fU = c
		fV = n
		fW = b4
		goto bL
	}
	ej = 2
	if u != 0 {
		P = ej
		goto b
	}
	b5 = ej
	b6 = b3
	b7 = b4
	goto av
dE:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ei = base.B2i32(b2 < a0)
	if b2 < a0 {
		aD = r
		bd = b2
		be = a0
		Z = u
		cC = n
		ff = ei
		goto aY
	}
	b3 = a0
	b4 = ei
	goto dF
aw:
	a1 = 0
	jE = m.G1
	if jE == 2 {
		goto dG
	}
	a2 = a1
	b9 = a1
	ek = a1
dH:
	jM = m.G1
	if jM == 2 {
		goto dI
	}
	el = a1
dJ:
	jT = m.G1
	if jT == 0 {
		goto dK
	}
	ca = ek
dL:
	jV = m.G1
	em = 0
	if base.B2i32(jV == em)|base.B2i32(el == em) != 0 {
		goto dM
	}
	eo = a2
dN:
	jY = m.G1
	if jY == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j8 = m.G1
	if j8 == 1 {
		e = r
		f = b5
		g = b6
		h = u
		i = c
		j = n
		k = b7
		l = 6
		goto a
	}
	cc = ep
	goto ax
dG:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	jK = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	a2 = jJ
	b9 = jK
	ek = jL
	goto dH
dP:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = en
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = a2
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ca
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 12
	ep = 0
	goto u
dI:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	el = jS
	goto dJ
dK:
	jU = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = jU
	goto dL
dM:
	en = 0
	m.StepsLeft = b - 1
	jW = Fn7442(m, ca, a2, b9, en)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		goto dP
	}
	eo = jW
	goto dN
dO:
	ep = eo
	goto u
az:
	es = 2
	if p == es {
		P = es
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = et
	E = eu
	v = base.B2i32(et < eu)
	goto aA
aB:
	if v != 0 {
		aC = r
		ct = a3
		Y = n
		goto aT
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = kc
	goto aC
aD:
	ev = kd
	goto aE
aF:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(d == 7) != 0 {
		goto dQ
	}
	eD = av
dR:
	F = eD
	goto aG
dQ:
	ew = 0
	kf = m.G1
	if kf == 2 {
		goto dS
	}
	a4 = p
	ey = ew
dT:
	km = m.G1
	if km != 0 {
		goto dU
	}
	cd = 0
dV:
	kn = m.G1
	ko = m.G1
	if ko == 2 {
		goto dW
	}
	ez = ew
dX:
	if base.B2i32(kn == 0)|base.B2i32(ez == 0) != 0 {
		goto dY
	}
	ce = a4
dZ:
	kx = m.G1
	if kx == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kJ = m.G1
	if kJ == 1 {
		e = r
		f = a3
		g = p
		h = E
		i = c
		j = av
		k = v
		l = 7
		goto a
	}
	eD = eC
	goto dR
d1:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = a4
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cd
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 8
	eC = 0
	goto v
dS:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 8
	kj = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(ex)))
	kl = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	a4 = kk
	ey = kl
	goto dT
dU:
	cd = ey
	goto dV
dW:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	ez = ku
	goto dX
dY:
	m.StepsLeft = b - 1
	kv = Fn3462(m, a4)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		goto d1
	}
	ce = kv
	goto dZ
d0:
	if ce < 0 {
		cf = cd
		goto w
	}
	eA = ce & 16777215
	ky = *(*int32)(unsafe.Add(a, _consts[2]))
	if ky <= eA {
		cf = 0
		goto w
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eA<<4)+uint32(_consts[3])))
	cf = kz
w:
	eC = cf
	goto v
aH:
	aw = a3
	goto aI
aJ:
	eE = kK
	goto aK
aL:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 8) != 0 {
		goto d2
	}
	ax = aw
d3:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 9) != 0 {
		goto d4
	}
	eV = r
d5:
	lS = m.G1
	if lS == 0 {
		P = ax
		goto b
	}
	O = eV
	co = ax
	goto aM
d2:
	a5 = 0
	kN = m.G1
	if kN == 2 {
		goto d6
	}
	a6 = a5
	ch = a5
	eF = a5
d7:
	kV = m.G1
	if kV == 2 {
		goto d8
	}
	eG = a5
d9:
	k2 = m.G1
	if k2 == 0 {
		goto ea
	}
	ci = eF
eb:
	k4 = m.G1
	eH = 0
	if base.B2i32(k4 == eH)|base.B2i32(eG == eH) != 0 {
		goto ec
	}
	eJ = a6
ed:
	k7 = m.G1
	if k7 == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lh = m.G1
	if lh == 1 {
		e = r
		f = aw
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 8
		goto a
	}
	ax = eK
	goto d3
d6:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(cg)))
	kT = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	a6 = kS
	ch = kT
	eF = kU
	goto d7
ef:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = eI
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = a6
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ci
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 12
	eK = 0
	goto x
d8:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	eG = k1
	goto d9
ea:
	k3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = k3
	goto eb
ec:
	eI = 0
	m.StepsLeft = b - 1
	k5 = Fn7442(m, ci, a6, ch, eI)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto ef
	}
	eJ = k5
	goto ed
ee:
	eK = eJ
	goto x
d4:
	lj = m.G1
	if lj == 2 {
		goto eg
	}
	ay = ax
	az = F
eh:
	lq = m.G1
	if lq == 2 {
		goto ei
	}
	ck = 0
ej:
	lx = m.G1
	if az != 0 {
		goto ek
	}
	eM = 1
el:
	if eM != 0 {
		goto em
	}
	a7 = ay
en:
	lC = m.G1
	if lC == 0 {
		goto eo
	}
	cm = az
ep:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(ck == 1) != 0 {
		goto eq
	}
	eQ = a7
er:
	lH = m.G1
	if lH == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	lR = m.G1
	if lR == 1 {
		e = r
		f = ax
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 9
		goto a
	}
	eV = cn
	goto d5
eg:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 8
	ln = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(eL)))
	lp = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	ay = lo
	az = lp
	goto eh
y:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = eT
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eR
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = eS
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 8
	cn = 0
	goto h
ei:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	ck = lw
	goto ej
ek:
	eM = lx
	goto el
em:
	ly = m.G1
	eN = 0
	if base.B2i32(ly == eN)|base.B2i32(ck == eN) != 0 {
		goto et
	}
	cl = ay
eu:
	lB = m.G1
	if lB == 0 {
		goto ev
	}
	a7 = cl
	goto en
et:
	eO = 0
	m.StepsLeft = b - 1
	lz = Fn3491(m, ay, eO)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		eR = ay
		eS = az
		eT = eO
		goto y
	}
	cl = lz
	goto eu
ev:
	cn = cl
	goto h
eo:
	lD = *(*int32)(unsafe.Add(a, uint32(az+68)))
	cm = lD & 16777215
	goto ep
eq:
	m.StepsLeft = b - 1
	lF = Fn3491(m, a7, cm)
	a = m.M
	b = m.StepsLeft
	eP = 1
	lG = m.G1
	if lG == eP {
		eR = a7
		eS = cm
		eT = eP
		goto y
	}
	eQ = lF
	goto er
es:
	cn = eQ
	goto h
aN:
	m.StepsLeft = b - 1
	lU = Fn7418(m, O, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		e = O
		f = co
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 10
		goto a
	}
	eW = lU
	goto aO
aP:
	a8 = eW
	goto aQ
aR:
	lY = m.G1
	if lY == 2 {
		goto ew
	}
	aA = O
	aB = F
ex:
	l8 = m.G1
	if l8 == 2 {
		goto ey
	}
	cp = 0
ez:
	mf = m.G1
	if aB != 0 {
		goto eA
	}
	eY = 1
eB:
	if eY != 0 {
		goto eC
	}
	a9 = aA
eD:
	mk = m.G1
	if mk == 0 {
		goto eE
	}
	cr = aB
eF:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(cp == 1) != 0 {
		goto eG
	}
	e2 = a9
eH:
	mp = m.G1
	if mp == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	mz = m.G1
	if mz == 1 {
		e = O
		f = a8
		g = p
		h = E
		i = c
		j = F
		k = v
		l = 11
		goto a
	}
	e7 = cs
	goto aS
ew:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 8
	l5 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	l7 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	aA = l6
	aB = l7
	goto ex
z:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = e5
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e3
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = e4
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	cs = 0
	goto i
ey:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	cp = me
	goto ez
eA:
	eY = mf
	goto eB
eC:
	mg = m.G1
	eZ = 0
	if base.B2i32(mg == eZ)|base.B2i32(cp == eZ) != 0 {
		goto eJ
	}
	cq = aA
eK:
	mj = m.G1
	if mj == 0 {
		goto eL
	}
	a9 = cq
	goto eD
eJ:
	e0 = 0
	m.StepsLeft = b - 1
	mh = Fn3491(m, aA, e0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		e3 = aA
		e4 = aB
		e5 = e0
		goto z
	}
	cq = mh
	goto eK
eL:
	cs = cq
	goto i
eE:
	ml = *(*int32)(unsafe.Add(a, uint32(aB+68)))
	cr = ml & 16777215
	goto eF
eG:
	m.StepsLeft = b - 1
	mn = Fn3491(m, a9, cr)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	mo = m.G1
	if mo == e1 {
		e3 = a9
		e4 = cr
		e5 = e1
		goto z
	}
	e2 = mn
	goto eH
eI:
	cs = e2
	goto i
aU:
	cu = E - ct
	cv = base.B2i32(aC != 2)
	if aC != 2 {
		z = aC
		cD = cv
		cE = p
		x = cu
		aa = Y
		cF = v
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cw != 0 {
		G = cw
		cL = cv
		cM = p
		B = cu
		cN = Y
		bl = v
		goto j
	}
	cx = cw
	ba = cv
	bb = cu
	goto aV
aW:
	e8 = 0
	mD = m.G1
	if mD == 2 {
		goto eM
	}
	bc = p
	fa = e8
eN:
	mK = m.G1
	if mK != 0 {
		goto eO
	}
	cy = 0
eP:
	mL = m.G1
	mM = m.G1
	if mM == 2 {
		goto eQ
	}
	fb = e8
eR:
	if base.B2i32(mL == 0)|base.B2i32(fb == 0) != 0 {
		goto eS
	}
	cz = bc
eT:
	mV = m.G1
	if mV == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m7 = m.G1
	if m7 == 1 {
		e = cx
		f = ba
		g = p
		h = bb
		i = c
		j = Y
		k = v
		l = 12
		goto a
	}
	cB = fe
	goto aX
eV:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = bc
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = cy
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 8
	fe = 0
	goto A
eM:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 8
	mH = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(e9)))
	mJ = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	bc = mI
	fa = mJ
	goto eN
eO:
	cy = fa
	goto eP
eQ:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	fb = mS
	goto eR
eS:
	m.StepsLeft = b - 1
	mT = Fn3462(m, bc)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		goto eV
	}
	cz = mT
	goto eT
eU:
	if cz < 0 {
		cA = cy
		goto B
	}
	fc = cz & 16777215
	mW = *(*int32)(unsafe.Add(a, _consts[2]))
	if mW <= fc {
		cA = 0
		goto B
	}
	mX = *(*int32)(unsafe.Add(a, uint32(fc<<4)+uint32(_consts[3])))
	cA = mX
B:
	fe = cA
	goto A
aZ:
	fg = base.B2i32(aD == 2)
	if aD == 2 {
		fz = aD
		fA = bd
		fB = be
		fC = Z
		fD = cC
		fE = fg
		goto bc
	}
	bf = be - bd
	na = base.B2i32(Z < bf)
	if Z < bf {
		goto eW
	}
	fh = bf
eX:
	fi = na
	fj = bf
	fk = fh
	fl = fg
	goto a0
eW:
	fh = Z
	goto eX
a2:
	m.StepsLeft = b - 1
	nc = Fn7418(m, z, x)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		e = z
		f = cD
		g = cE
		h = x
		i = c
		j = aa
		k = cF
		l = 13
		goto a
	}
	fm = nc
	goto a3
a4:
	fn = z + 16
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if nf&32 != 0 {
		goto eY
	}
	cG = fn
eZ:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	fp = fo + 16
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+1)))
	if nh&32 != 0 {
		goto e0
	}
	fq = fp
e1:
	nj = base.B2i32(x == 0)
	if x == 0 {
		cH = nj
		goto C
	}
	nk = base.B2i32(x == 0)
	if x == 0 {
		cH = nk
		goto C
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, cG, fr+fq, x)
	cH = fr
C:
	bg = base.B2i32(aa != 2)
	bh = cG
	bi = cH
	goto a5
eY:
	ng = *(*int32)(unsafe.Add(a, uint32(fn)))
	cG = ng
	goto eZ
e0:
	ni = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = ni
	goto e1
a6:
	if bg != 0 {
		fy = bg
		goto ba
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = nm
	goto a7
a8:
	no = m.G1
	if no == 2 {
		goto e2
	}
	cI = z
	bk = bj
e3:
	nv = m.G1
	if nv == 2 {
		goto e4
	}
	cJ = 0
e5:
	nC = m.G1
	ft = 0
	if base.B2i32(nC == ft)|base.B2i32(cJ == ft) != 0 {
		goto e6
	}
	cK = bk
e7:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(cJ == 1) != 0 {
		goto e8
	}
D:
	nR = m.G1
	if nR == 1 {
		e = z
		f = bj
		g = bh
		h = x
		i = c
		j = aa
		k = bi
		l = 14
		goto a
	}
	goto a9
e2:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 8
	ns = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(fs)))
	nu = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	cI = nt
	bk = nu
	goto e3
E:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = fw
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cI
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = fv
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 8
	goto D
e4:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	cJ = nB
	goto e5
e6:
	m.StepsLeft = b - 1
	nD = Fn3462(m, bk)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		fv = bk
		fw = 0
		goto E
	}
	cK = nD
	goto e7
e8:
	m.StepsLeft = b - 1
	nG = Fn3491(m, cI, cK)
	a = m.M
	b = m.StepsLeft
	fu = 1
	nH = m.G1
	if nH == fu {
		fv = cK
		fw = fu
		goto E
	}
	goto D
bb:
	cV = z
	aF = z
	cW = bh
	cX = x
	cY = aa
	cZ = bi
	goto k
bd:
	nU = *(*int32)(unsafe.Add(a, _consts[4]))
	fF = nU
	goto be
bf:
	bm = cL
	ab = cM
	ac = cN
	aE = bl
	fI = bl
	goto bi
bg:
	cP = B
	goto bh
bj:
	fJ = nV
	goto bk
bl:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(d == 15) != 0 {
		goto e9
	}
	cU = bm
fa:
	ox = m.G1
	if ox == 0 {
		cV = G
		aF = cU
		cW = ab
		cX = B
		cY = ac
		cZ = aE
		goto k
	}
	br = cU
	goto bm
e9:
	bn = 0
	n0 = m.G1
	if n0 == 2 {
		goto fb
	}
	bp = bn
	cQ = bn
	cR = G
	fK = bn
fc:
	n9 = m.G1
	if n9 == 2 {
		goto fd
	}
	fL = bn
fe:
	og = m.G1
	if og == 0 {
		goto ff
	}
	cS = cR
	cT = fK
fg:
	oj = m.G1
	fM = 0
	if base.B2i32(oj == fM)|base.B2i32(fL == fM) != 0 {
		goto fh
	}
	fN = bp
fi:
	om = m.G1
	if om == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ow = m.G1
	if ow == 1 {
		e = G
		f = bm
		g = ab
		h = B
		i = c
		j = ac
		k = aE
		l = 15
		goto a
	}
	cU = fO
	goto fa
fb:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 16
	n4 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(n4)))
	n5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	n6 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = n5
	cQ = n6
	cR = n7
	fK = n8
	goto fc
fk:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = 0
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cT
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 16
	fO = 0
	goto F
fd:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 4
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	fL = of
	goto fe
ff:
	oh = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	oi = Fn3458(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = oi
	cT = oh
	goto fg
fh:
	m.StepsLeft = b - 1
	ok = Fn7442(m, cT, bp, cQ, cS)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		goto fk
	}
	fN = ok
	goto fi
fj:
	fO = fN
	goto F
bn:
	m.StepsLeft = b - 1
	oz = Fn994(m, ab, br, ac, G)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		e = G
		f = br
		g = ab
		h = B
		i = c
		j = ac
		k = aE
		l = 16
		goto a
	}
	fP = oz
	goto bo
bp:
	oC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oC + oD
	P = aF
	goto b
bq:
	m.StepsLeft = b - 1
	Fn8492(m, aG, 0, 2)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		e = aG
		f = bs
		g = bt
		h = bu
		i = bv
		j = bw
		k = bx
		l = 17
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	oI = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = oI
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3887(m, bz, 16844910, y)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		e = bz
		f = c0
		g = c1
		h = by
		i = c2
		j = c3
		k = c4
		l = 18
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	oN = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = oN
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3887(m, bA, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		e = bA
		f = c5
		g = c6
		h = c7
		i = c8
		j = c9
		k = da
		l = 19
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	oS = *(*int32)(unsafe.Add(a, _consts[5]))
	bB = oS
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3887(m, bB, 16858808, 0)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		e = bB
		f = db
		g = dc
		h = dd
		i = de
		j = df
		k = dg
		l = 20
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	oX = Fn7418(m, bC, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		e = bC
		f = dh
		g = fT
		h = di
		i = fU
		j = fV
		k = fW
		l = 21
		goto a
	}
	fX = oX
	goto bN
bO:
	fY = 2
	goto bP
bQ:
	fZ = fX
	goto bR
bS:
	m.G0 = y + 16
	m.StepsLeft = b
	return P
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dA, dB, dC, dD, dE, k, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var b, q, l, aY, aZ, N, am, a0, r, dO, dP, dQ, dR, dS, dT, dU int32
	var n, dV, an, dW, ao, dX, dY, ap, aq, dZ, bP, d0, d1, bQ, d2, d3 int32
	var a1, ar, d4, d5, as, at, au, d6, d7, d8, bR, O, d9, bS, bT, bU int32
	var bV, ea, eb, a2, d, e, av, s, h, ec, aw, ed, bW, bX, a3, P int32
	var I, ee, ef, bY, Q, ax, eg, bZ, eh, ei, b0, ej, b1, i, b2, ek int32
	var b3, el, b4, b5, b6, a4, b7, em, a5, b8, b9, R, ay, az, en, ca int32
	var eo, ep, eq, cb, j, cc, er, es, et, eu, cd, ev, ce, cf, cg, ch int32
	var ci, a6, cj, ck, cl, ew, cm, a7, a8, a9, ex, aA, ey, ez, cn, co int32
	var cp, ba, bb, aB, S, eA, cq, T, aC, eB, cr, cs, ct, eC, eD, U int32
	var eE, eF, eG, eH, eI, V, eJ, eK, eL, eM, eN, f, cu, cv, cw, cx int32
	var eO, eP, eQ, eR, eS, eT, eU, bc, eV, aD, aE, D, bd, cy, eW, cz int32
	var be, eX, W, aF, X, J, eY, bf, bg, Y, eZ, cA, e0, e1, Z, e2 int32
	var cB, cC, cD, aG, e3, cE, bh, e4, e5, cF, e6, bi, e7, cG, cH, cI int32
	var cJ, e8, e9, fa, fb, fc, fd, aa, fe, ff, fg, bj, fh, cK, cL, cM int32
	var ab, fi, cN, bk, bl, bm, bn, fj, cO, cP, cQ, bo, bp, bq, br, fk int32
	var fl, fm, bs, fn, fo, cR, o, bt, aH, bu, fp, cS, fq, cT, cU, K int32
	var E, fr, aI, t, fs, cV, aJ, ft, ac, bv, fu, fv, fw, fx, fy, fz int32
	var cW, fA, fB, aK, aL, fC, fD, fE, fF, fG, fH, fI, fJ, cX, fK, fL int32
	var cY, fM, fN, fO, fP, fQ, fR, fS, cZ, fT, fU, fV, c0, fW, aM, fX int32
	var c1, bw, bx, fY, aN, fZ, f0, c2, c3, c4, by, aO, aP, aQ, f1, c5 int32
	var ad, aR, f2, c6, c7, c8, f3, ae, f4, f5, f6, f7, f8, af, f9, ga int32
	var gb, gc, gd, g, c9, da, db, dc, ge, gf, gg, gh, gi, gj, gk, bz int32
	var gl, aS, aT, F, bA, dd, gm, de, bB, gn, ag, aU, ah, L, gp, bC int32
	var bD, ai, gq, df, gr, gs, aj, gt, dg, dh, di, aV, gu, dj, bE, gv int32
	var gw, dk, gx, bF, gy, dl, dm, dn, do, gz, gA, gB, gC, gD, gE, ak int32
	var gF, gG, gH, bG, gI, dp, dq, dr, al, gJ, ds, dt, bH, du, bI, gK int32
	var dv, gL, bJ, aW, bK, dw, gM, gN, gO, bL, gP, gQ, dx, aX, G, gR int32
	var bM, dy, dz, gS, gT, u, v, w, x, y, z, A, B, C, gU, gV int32
	var gW, gX, gY, gZ, p, g0, g1, g2 int32
	var bN, g3, g4, g5, bO, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	H = 0
	dA = m.G1
	if dA == 2 {
		goto k
	}
	b = l0
	q = l1
	l = l2
	aY = l3
	aZ = H
	N = H
	am = H
	a0 = H
	r = H
l:
	dO = m.G1
	if dO == 2 {
		goto m
	}
	n = H
n:
	dV = m.G1
	if dV != 0 {
		goto o
	}
	an = base.B2i32(aY == 0)
p:
	dW = m.G1
	if dW == 0 {
		goto q
	}
	ap = an
	aq = aZ
r:
	dZ = m.G1
	bP = 0
	if base.B2i32(dZ == bP)|base.B2i32(n == bP) != 0 {
		goto s
	}
	bQ = ap
t:
	d2 = m.G1
	if d2 == 0 {
		goto u
	}
	as = bQ
	at = aq
	au = N
b:
	d6 = m.G1
	if d6 == 0 {
		goto v
	}
	a2 = q
	d = l
	e = as
	av = at
	s = au
	h = a0
w:
	ec = m.G1
	if ec == 0 {
		goto x
	}
	a3 = a2
	P = av
	I = am
y:
	ee = m.G1
	if ee == 0 {
		goto z
	}
	Q = a3
	ax = P
A:
	eg = m.G1
	if eg|ax == 0 {
		goto B
	}
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(n == 1) != 0 {
		goto C
	}
	b1 = Q
D:
	i = b1
	b2 = ax
E:
	ek = m.G1
	if ek == 0 {
		goto F
	}
	a4 = i
	b7 = b2
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	R = a4
	ay = b7
	az = s
I:
	en = m.G1
	if en|az == 0 {
		goto J
	}
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
	cb = R
L:
	j = cb
	cc = az
M:
	er = m.G1
	if er == 0 {
		goto N
	}
	ch = cc
	ci = I
O:
	a6 = j
	cj = ay
	ck = ch
	cl = ci
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
R:
	cm = a6
	a7 = cj
	a8 = ck
	a9 = cl
S:
	ex = m.G1
	if ex != 0 {
		goto T
	}
	aA = base.B2i32(4096 < uint32(d))
U:
	ey = m.G1
	if ey == 0 {
		goto V
	}
	ba = aA
	bb = a7
	aB = a8
	S = a9
W:
	eA = m.G1
	if eA == 0 {
		goto X
	}
	T = ba
	aC = bb
Y:
	eB = m.G1
	if eB|aC == 0 {
		goto Z
	}
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(n == 3) != 0 {
		goto aa
	}
	cK = T
ab:
	cL = aC
	cM = aB
	ab = cK
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	bl = ab
	bm = cL
	bn = cM
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	bo = bl
	bp = bm
	bq = bn
	br = S
ag:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	bs = bo
ai:
	fn = m.G1
	if fn == 0 {
		goto aj
	}
	cR = bq
ak:
	o = bs
	bt = bp
	aH = cR
	bu = br
g:
	fp = m.G1
	if fp == 0 {
		goto al
	}
	cT = o
	cU = bt
	K = aH
	E = bu
am:
	fr = m.G1
	if fr == 0 {
		goto an
	}
	aI = cT
	t = cU
ao:
	fs = m.G1
	if fs == 0 {
		goto ap
	}
	ac = aI
	bv = r
aq:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(n == 5) != 0 {
		goto ar
	}
	aM = K
as:
	fX = m.G1
	if fX == 0 {
		goto at
	}
	c1 = ac
	bw = aM
	bx = bv
au:
	fY = m.G1
	if fY != 0 {
		goto av
	}
	aN = base.B2i32(4096 < uint32(t))
aw:
	fZ = m.G1
	if fZ == 0 {
		goto ax
	}
	by = aN
	aO = t
	aP = bw
	aQ = bx
ay:
	f1 = m.G1
	if f1 == 0 {
		goto az
	}
	ad = by
	aR = aO
aA:
	f2 = m.G1
	if f2|aR == 0 {
		goto aB
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(n == 6) != 0 {
		goto aC
	}
	dp = aP
aD:
	dq = ad
	dr = aR
	al = dp
aE:
	gJ = m.G1
	if gJ == 0 {
		goto aF
	}
	bH = dq
	du = dr
	bI = al
aG:
	gK = m.G1
	if gK == 0 {
		goto aH
	}
	bJ = bH
	aW = du
	bK = bI
	dw = aQ
aI:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
	bL = bK
aK:
	gP = m.G1
	if gP == 0 {
		goto aL
	}
	dx = bJ
aM:
	aX = dx
	G = bL
c:
	gR = m.G1
	if gR == 0 {
		goto aN
	}
d:
	m.StepsLeft = c
	return
k:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 36
	dE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = dF
	q = dN
	l = dG
	aY = dH
	aZ = dI
	N = dJ
	am = dK
	a0 = dL
	r = dM
	goto l
a:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = C
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = B
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 36
	m.StepsLeft = c
	return
m:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	n = dU
	goto n
o:
	an = aY
	goto p
q:
	if an != 0 {
		as = an
		at = aZ
		au = N
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dX = base.B2i32(ao == 2)
	if ao == 2 {
		as = ao
		at = dX
		au = N
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = ao
	aq = dY
	goto r
s:
	m.StepsLeft = c - 1
	d0 = Fn1345(m, b, ap, aq)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		u = q
		v = l
		w = ap
		x = aq
		y = N
		z = am
		A = a0
		B = r
		C = 0
		goto a
	}
	bQ = d0
	goto t
u:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = d3 - a1
	d4 = base.B2i32(uint32(ar) < uint32(l))
	if uint32(ar) < uint32(l) {
		as = ar
		at = a1
		au = d4
		goto b
	}
	if q == 0 {
		goto d
	}
	if l != 0 {
		goto aO
	}
aP:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + d5
	m.StepsLeft = c
	return
aO:
	base.MemoryCopy(m, a1, q, l)
	goto aP
v:
	if q == 0 {
		goto aQ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = d8 - bR
	if O != 0 {
		goto aR
	}
aS:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = d9 + O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = l - O
	bU = bS
	bV = q + O
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = eb
	d = bT
	e = b + 8
	av = bU
	s = ea
	h = bV
	goto w
aQ:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = l
	bU = d7
	bV = 0
	goto aT
aR:
	base.MemoryCopy(m, bR, q, O)
	goto aS
x:
	if a2 == 0 {
		goto aU
	}
	bW = am
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = bX
	P = base.B2i32(e != bX)
	I = bW
	goto y
aU:
	aw = av - s
	ed = base.B2i32(4096 < uint32(aw))
	if 4096 < uint32(aw) {
		cT = ed
		cU = av
		K = s
		E = aw
		goto am
	}
	bW = aw
	goto aV
z:
	if P != 0 {
		a4 = a3
		b7 = P
		goto G
	}
	ef = base.B2i32(s == 0)
	if s == 0 {
		cm = ef
		a7 = P
		a8 = s
		a9 = I
		goto S
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = bY
	ax = base.B2i32(bY == 0)
	goto A
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	i = Q
	b2 = bZ
	goto E
C:
	m.StepsLeft = c - 1
	ei = Fn4485(m, 24)
	a = m.M
	c = m.StepsLeft
	b0 = 1
	ej = m.G1
	if ej == b0 {
		u = Q
		v = d
		w = e
		x = ax
		y = s
		z = I
		A = h
		B = r
		C = b0
		goto a
	}
	b1 = ei
	goto D
F:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(i))) = bN
	g3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = g5
	b3 = b + 16
	el = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b4 = base.B2i32(b3 != el)
	if b4 == 0 {
		goto aW
	}
	b6 = b4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	a6 = i
	cj = b6
	ck = b3
	cl = I
	goto P
aW:
	b5 = i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = b5
	goto aX
H:
	a5 = a4
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if e != b8 {
		a5 = b8
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = b9
	ay = a5
	az = base.B2i32(b9 == 0)
	goto I
J:
	ca = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	j = R
	cc = ca
	goto M
K:
	m.StepsLeft = c - 1
	ep = Fn4485(m, 24)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		u = R
		v = d
		w = e
		x = ay
		y = az
		z = I
		A = h
		B = r
		C = 2
		goto a
	}
	cb = ep
	goto L
N:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(j))) = bO
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if es == et {
		goto aZ
	}
a0:
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = g8
	cd = b + 16
	ev = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ce = base.B2i32(cd != ev)
	if ce == 0 {
		goto a1
	}
	cg = ce
a2:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = j
	ch = cg
	ci = cd
	goto O
aZ:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eu
	goto a0
a1:
	cf = j + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = cf
	goto a2
Q:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = e
	goto R
T:
	aA = cm
	goto U
V:
	if aA != 0 {
		bo = aA
		bp = a7
		bq = a8
		br = a9
		goto ag
	}
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ez)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cp = cn - co
	ba = co
	bb = cn
	aB = cp
	S = base.B2i32(uint32(d) <= uint32(cp))
	goto W
X:
	if S != 0 {
		bl = ba
		bm = bb
		bn = aB
		goto ae
	}
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	T = cq
	aC = base.B2i32(cq == 0)
	goto Y
Z:
	cr = base.I32_ctz(T)
	cs = base.I32_rotl(int32(-2), cr)
	*(*int32)(unsafe.Add(a, _consts[6])) = cs & T
	ct = cr << 12
	eC = *(*int32)(unsafe.Add(a, _consts[7]))
	cL = ct
	cM = cs
	ab = ct + eC
	goto ac
aa:
	U = 0
	eE = m.G1
	if eE == 2 {
		goto a3
	}
	f = 18702648
	cu = U
	cv = U
	cw = U
	cx = U
a4:
	eO = m.G1
	if eO == 2 {
		goto a5
	}
	bc = U
a6:
	eV = m.G1
	if eV == 0 {
		goto a7
	}
	W = cu
	aF = cv
	X = cw
	J = cx
a8:
	eY = m.G1
	if eY == 0 {
		goto a9
	}
	bg = W
	Y = aF
ba:
	eZ = m.G1
	cA = 0
	if base.B2i32(eZ == cA)|base.B2i32(bc == cA) != 0 {
		goto bb
	}
	Z = bg
bc:
	e2 = m.G1
	if e2 == 0 {
		goto bd
	}
	cB = X
be:
	cC = Z
	cD = Y
	aG = cB
bf:
	e3 = m.G1
	if e3 == 0 {
		goto bg
	}
	bh = cC
bh:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(bc == 1) != 0 {
		goto bi
	}
	bi = bh
bj:
	e7 = m.G1
	if e7 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fh = m.G1
	if fh == 1 {
		u = T
		v = d
		w = e
		x = aC
		y = aB
		z = S
		A = h
		B = r
		C = 3
		goto a
	}
	cK = bj
	goto ab
a3:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)))
	eK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f = eJ
	cu = eN
	cv = eK
	cw = eL
	cx = eM
	goto a4
h:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cJ
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = J
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	bj = 0
	goto e
a5:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bc = eU
	goto a6
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aD != aE {
		goto bl
	}
	be = aD
bm:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = be
	aF = base.B2i32(eX != be)
	X = aE
	J = aD
	goto a8
bl:
	D = aD
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if bd != 0 {
		goto bo
	}
	cz = D + 8
	if aE != cz {
		D = cz
		goto bn
	}
	be = aE
	goto bm
bo:
	cy = base.I32_ctz(bd)
	*(*int32)(unsafe.Add(a, uint32(D))) = base.I32_rotl(int32(-2), cy) & bd
	eW = *(*int32)(unsafe.Add(a, uint32(D+4)))
	g9 = *(*int64)(unsafe.Add(a, uint32(f)))
	ha = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ha
	*(*int64)(unsafe.Add(a, uint32(D))) = g9
	bj = eW + cy<<12
	goto e
a9:
	if aF != 0 {
		cC = W
		cD = aF
		aG = X
		goto bf
	}
	if W == J {
		goto bp
	}
	bf = int32(uint32(W-J) >> 2)
bq:
	bg = bf
	Y = bf << 3
	goto ba
bp:
	bf = 8
	goto bq
bb:
	m.StepsLeft = c - 1
	e0 = Fn4503(m, J, Y)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		cG = bg
		cH = Y
		cI = X
		cJ = 0
		goto h
	}
	Z = e0
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z + Y
	cB = X - J + Z
	goto be
bg:
	cE = aG + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hb
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967294
	bh = cE
	goto bh
bi:
	m.StepsLeft = c - 1
	e5 = Fn4485(m, 131072)
	a = m.M
	c = m.StepsLeft
	cF = 1
	e6 = m.G1
	if e6 == cF {
		cG = bh
		cH = cD
		cI = aG
		cJ = cF
		goto h
	}
	bi = e5
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bi
	bj = bi
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	cN = 4096
	bk = ab + cN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	o = ab
	bt = bk
	aH = cN
	bu = S
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cQ = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	o = bl
	bt = cQ
	aH = bn
	bu = cP
	goto g
ah:
	m.StepsLeft = c - 1
	fl = Fn4485(m, d)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		u = bo
		v = d
		w = e
		x = bp
		y = bq
		z = br
		A = h
		B = r
		C = 4
		goto a
	}
	bs = fl
	goto ai
aj:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	cR = d
	goto ak
al:
	if h != 0 {
		goto br
	}
	cS = o
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + aH
	fq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != fq {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	m.StepsLeft = c
	return
br:
	if d != 0 {
		goto bt
	}
bu:
	cS = o + d
	goto bs
bt:
	base.MemoryCopy(m, o, h, d)
	goto bu
an:
	aI = base.B2i32(K == 0)
	t = d + E
	goto ao
ap:
	if aI != 0 {
		c1 = aI
		bw = K
		bx = r
		goto au
	}
	cV = E
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = cV << 1
	ft = base.B2i32(uint32(aJ) < uint32(t))
	if uint32(aJ) < uint32(t) {
		cV = aJ
		goto bv
	}
	ac = aJ
	bv = ft
	goto aq
ar:
	fv = m.G1
	if fv == 2 {
		goto bw
	}
	aK = K
	aL = ac
bx:
	fC = m.G1
	fD = m.G1
	if fD == 2 {
		goto by
	}
	cX = 0
bz:
	if base.B2i32(fC == 0)|base.B2i32(cX == 0) != 0 {
		goto bA
	}
	cY = aK
bB:
	fM = m.G1
	if fM == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fW = m.G1
	if fW == 1 {
		u = ac
		v = d
		w = e
		x = t
		y = K
		z = E
		A = h
		B = bv
		C = 5
		goto a
	}
	aM = c0
	goto as
bw:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cW)))
	fB = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aK = fA
	aL = fB
	goto bx
bD:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aK
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aL
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	c0 = 0
	goto i
by:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cX = fJ
	goto bz
bA:
	m.StepsLeft = c - 1
	fK = Fn4501(m, aK, aL, aL)
	a = m.M
	c = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bD
	}
	cY = fK
	goto bB
bC:
	c0 = cY
	goto i
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aX = ac
	G = aM
	goto c
av:
	aN = c1
	goto aw
ax:
	if aN != 0 {
		bJ = aN
		aW = t
		bK = bw
		dw = bx
		goto aI
	}
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f0)
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c4 = c2 - c3
	by = c4
	aO = base.B2i32(uint32(t) <= uint32(c4))
	aP = c3
	aQ = c2
	goto ay
az:
	if aO != 0 {
		bH = by
		du = aO
		bI = aP
		goto aG
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = c5
	aR = base.B2i32(c5 == 0)
	goto aA
aB:
	c6 = base.I32_ctz(ad)
	*(*int32)(unsafe.Add(a, _consts[6])) = base.I32_rotl(int32(-2), c6) & ad
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	c8 = c6 << 12
	dq = c7
	dr = c8
	al = c7 + c8
	goto aE
aC:
	ae = 0
	f4 = m.G1
	if f4 == 2 {
		goto bE
	}
	g = 18702648
	c9 = ae
	da = ae
	db = ae
	dc = ae
bF:
	ge = m.G1
	if ge == 2 {
		goto bG
	}
	bz = ae
bH:
	gl = m.G1
	if gl == 0 {
		goto bI
	}
	ag = c9
	aU = da
	ah = db
	L = dc
bJ:
	gp = m.G1
	if gp == 0 {
		goto bK
	}
	bD = ag
	ai = aU
bL:
	gq = m.G1
	df = 0
	if base.B2i32(gq == df)|base.B2i32(bz == df) != 0 {
		goto bM
	}
	aj = bD
bN:
	gt = m.G1
	if gt == 0 {
		goto bO
	}
	dg = ah
bP:
	dh = aj
	di = ai
	aV = dg
bQ:
	gu = m.G1
	if gu == 0 {
		goto bR
	}
	bE = dh
bS:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(bz == 1) != 0 {
		goto bT
	}
	bF = bE
bU:
	gy = m.G1
	if gy == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gI = m.G1
	if gI == 1 {
		u = ad
		v = d
		w = e
		x = aR
		y = aP
		z = E
		A = h
		B = aQ
		C = 6
		goto a
	}
	dp = bG
	goto aD
bE:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 20
	f8 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	g = f9
	c9 = gd
	da = ga
	db = gb
	dc = gc
	goto bF
j:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = do
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = L
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 20
	bG = 0
	goto f
bG:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bz = gk
	goto bH
bI:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aS != aT {
		goto bW
	}
	bB = aS
bX:
	gn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = bB
	aU = base.B2i32(gn != bB)
	ah = aT
	L = aS
	goto bJ
bW:
	F = aS
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if bA != 0 {
		goto bZ
	}
	de = F + 8
	if aT != de {
		F = de
		goto bY
	}
	bB = aT
	goto bX
bZ:
	dd = base.I32_ctz(bA)
	*(*int32)(unsafe.Add(a, uint32(F))) = base.I32_rotl(int32(-2), dd) & bA
	gm = *(*int32)(unsafe.Add(a, uint32(F+4)))
	hc = *(*int64)(unsafe.Add(a, uint32(g)))
	hd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(g))) = hd
	*(*int64)(unsafe.Add(a, uint32(F))) = hc
	bG = gm + dd<<12
	goto f
bK:
	if aU != 0 {
		dh = ag
		di = aU
		aV = ah
		goto bQ
	}
	if ag == L {
		goto b0
	}
	bC = int32(uint32(ag-L) >> 2)
b1:
	bD = bC
	ai = bC << 3
	goto bL
b0:
	bC = 8
	goto b1
bM:
	m.StepsLeft = c - 1
	gr = Fn4503(m, L, ai)
	a = m.M
	c = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		dl = bD
		dm = ai
		dn = ah
		do = 0
		goto j
	}
	aj = gr
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj + ai
	dg = ah - L + aj
	goto bP
bR:
	dj = aV + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dj
	he = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = he
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967294
	bE = dj
	goto bS
bT:
	m.StepsLeft = c - 1
	gw = Fn4485(m, 131072)
	a = m.M
	c = m.StepsLeft
	dk = 1
	gx = m.G1
	if gx == dk {
		dl = bE
		dm = di
		dn = aV
		do = dk
		goto j
	}
	bF = gw
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bF
	bG = bF
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	ds = 4096
	dt = al + ds
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	aX = ds
	G = al
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	dv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gL = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gL
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 16
	aX = bH
	G = bI
	goto c
aJ:
	m.StepsLeft = c - 1
	gN = Fn4485(m, aW)
	a = m.M
	c = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		u = bJ
		v = d
		w = e
		x = aW
		y = bK
		z = E
		A = h
		B = dw
		C = 7
		goto a
	}
	bL = gN
	goto aK
aL:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	dx = aW
	goto aM
aN:
	bM = G + E
	if h != 0 {
		goto b2
	}
	dy = bM
b3:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dz == e {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + G
	goto d
b2:
	if d != 0 {
		goto b6
	}
b7:
	dy = d + bM
	goto b3
b6:
	base.MemoryCopy(m, bM, h, d)
	goto b7
b4:
	gS = *(*int32)(unsafe.Add(a, uint32(b)))
	gT = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G + (gS - gT)
	goto b5
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cD, cE, cF, cG, cH, k, cI, cJ, cK, cL, cM, cN, cO, cP, c int32
	var af, S, i, aI, aJ, aK, aL, cQ, cR, cS, cT, cU, cV, cW, l, cX int32
	var cY, ag, cZ, bl, c0, bm, c1, c2, c3, c4, d, c5, aM, E, bn, aN int32
	var c6, ah, c7, ai, c8, bo, aj, c9, aO, J, bp, bq, br, bs, aP, bt int32
	var bu, bv, aQ, bw, bx, da, T, by, ak, db, dc, bz, bA, bB, U, V int32
	var z, n, e, h, dd, al, de, am, df, an, dg, dh, di, bC, dj, bD int32
	var bE, bF, ao, dk, bG, dl, dm, aR, dn, do, ap, dp, dq, aq, dr, ds int32
	var dt, aS, du, dv, dw, dx, dy, bH, bI, bJ, ar, dz, dA, W, dB, dC int32
	var dD, aT, aU, dE, dF, F, G, dG, dH, as, dI, bK, dJ, dK, dL, dM int32
	var dN, dO, bL, bM, at, bN, dP, g, K, A, dQ, au, dR, bO, dS, av int32
	var aw, dT, bP, dU, bQ, dV, dW, dX, aV, dY, dZ, bR, X, bS, d0, ax int32
	var Y, bT, d1, d2, aW, d3, bU, bV, aX, d4, d5, bW, d6, ay, d7, bX int32
	var B, az, d8, bY, d9, ea, bZ, b0, b1, aY, eb, aA, aZ, ec, ed, ee int32
	var b2, a0, aB, ef, aC, b3, eg, a1, b4, b5, Z, aa, ab, L, eh, b6 int32
	var H, b7, b8, a2, b9, ca, a3, cb, a4, ei, a5, ej, ek, el, em, en int32
	var a6, eo, ep, eq, f, cc, cd, er, es, et, eu, ev, ew, ex, a7, ey int32
	var ce, I, a8, ez, aD, eA, eB, eC, cf, cg, ch, aE, aF, eD, ci, cj int32
	var eE, eF, a9, eG, ck, eH, eI, eJ, eK, eL, cl, cm, ac, ba, eM, eN int32
	var eO, eP, eQ, eR, cn, eS, aG, eT, eU, co, aH, eV, eW, cp, bb, eX int32
	var cq, cr, cs, eY, eZ, e0, e1, e2, e3, bc, e4, e5, e6, ct, e7, bd int32
	var e8, e9, be, cu, fa, fb, bf, fc, fd, fe, ff, cv, C, fg, p, q int32
	var r, s, t, u, v, w, fh, fi, fj, fk, fl, fm, o, fn, fo, fp int32
	var cw, fq, fr, fs, ad, bg, bh, ft, N, bi, bj, cx, O, j, D, cy int64
	var cz, cA, bk, cB, cC, P, Q, ae, x, y int64
	_, _ = dv, dx
	R = 0
	cw = 0
	cD = m.G1
	if cD == 2 {
		goto q
	}
	c = l0
	af = l1
	ad = l2
	S = l3
	i = l4
	aI = R
	aJ = R
	aK = R
	aL = R
	bg = cw
	bh = cw
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	l = R
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	ag = af
v:
	cZ = m.G1
	if ag != 0 {
		goto w
	}
	bl = 1
x:
	if bl != 0 {
		goto y
	}
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	d = ag
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	z = aI
	n = aJ
	e = aK
	h = aL
	j = bg
	D = bh
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	al = S
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	am = al
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	an = am
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	ao = an
L:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
N:
	dm = m.G1
	if dm == 0 {
		F = ao
		G = n
		goto c
	}
	aR = ao
i:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	ap = aR
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	aq = ap
R:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	aS = n
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	bI = aq
V:
	bJ = bI
	ar = aS
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	W = bJ
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	dD = m.G1
	if dD == 0 {
		F = W
		G = ar
		goto c
	}
	aT = W
	aU = ar
ab:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 4) != 0 {
		goto ac
	}
ad:
	F = aT
	G = aU
c:
	dG = m.G1
	if dG == 0 {
		goto ae
	}
	as = d
af:
	dI = m.G1
	if as != 0 {
		goto ag
	}
	bK = 1
ah:
	if bK != 0 {
		goto ai
	}
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
j:
	dO = m.G1
	if dO == 0 {
		goto al
	}
	g = as
	K = F
	A = G
am:
	dQ = m.G1
	if dQ != 0 {
		goto an
	}
	au = base.B2i32(i != -1)
ao:
	dR = m.G1
	if dR == 0 {
		goto ap
	}
	av = i
	aw = au
	P = D
aq:
	dT = m.G1
	if dT|aw == 0 {
		goto ar
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(l == 6) != 0 {
		goto as
	}
	aV = av
at:
	dY = m.G1
	if dY == 0 {
		goto au
	}
	bR = aV
av:
	X = bR
	bS = aw
aw:
	d0 = m.G1
	if d0 == 0 {
		goto ax
	}
	Y = X
	bT = bS
	Q = P
ay:
	d1 = m.G1
	if d1 == 0 {
		goto az
	}
	aW = bT
aA:
	d3 = m.G1
	if d3|aW == 0 {
		goto aB
	}
	aX = aW
aC:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(l == 7) != 0 {
		goto aD
	}
aE:
	bW = aX
aF:
	d6 = m.G1
	if d6 == 0 {
		goto aG
	}
	ay = bW
aH:
	d7 = m.G1
	if d7 == 0 {
		goto aI
	}
	B = Y
	az = ay
aJ:
	d8 = m.G1
	if d8 == 0 {
		goto aK
	}
	aA = B
	aZ = az
aL:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(l == 8) != 0 {
		goto aM
	}
	b2 = aZ
aN:
	a0 = aA
	aB = b2
aO:
	ef = m.G1
	if ef == 0 {
		goto aP
	}
	aC = a0
	b3 = aB
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	b4 = g
	b5 = h
aS:
	Z = b4
	aa = aC
	ab = b3
	L = b5
	ae = Q
d:
	eh = m.G1
	if eh == 0 {
		goto aT
	}
	a3 = Z
	cb = aa
	a4 = A
aU:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(l == 9) != 0 {
		goto aV
	}
	bd = a3
aW:
	e8 = m.G1
	if e8 == 0 {
		goto aX
	}
	cv = bd
aY:
	C = cv
b:
	fg = m.G1
	if fg == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 56
	cH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	fq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+32))
	fr = *(*int64)(unsafe.Add(a, uint32(k)+36))
	fs = *(*int64)(unsafe.Add(a, uint32(k)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = cI
	af = cP
	ad = fq
	S = cJ
	i = cK
	aI = cL
	aJ = cM
	aK = cN
	aL = cO
	bg = fr
	bh = fs
	goto r
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = w
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(o)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = v
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 56
	m.StepsLeft = b
	return 0
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	l = cW
	goto t
u:
	if af != 0 {
		d = af
		goto B
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ag = base.B2i32(cY&144 == 0)
	goto v
w:
	bl = cZ
	goto x
y:
	c0 = m.G1
	bm = 0
	if base.B2i32(c0 == bm)|base.B2i32(l == bm) != 0 {
		goto a0
	}
a1:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	goto z
a0:
	m.StepsLeft = b - 1
	Fn1649(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		p = ag
		q = S
		r = i
		s = aI
		t = aJ
		u = aK
		v = aL
		x = bg
		y = bh
		w = 0
		goto a
	}
	goto a1
a2:
	m.StepsLeft = b
	return 0
A:
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(c4)
	m.StepsLeft = b
	return 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aM != 0 {
		goto a3
	}
	N = 1000000000
a4:
	E = S & 31
	if ad < 0 {
		goto a5
	}
	if E != 0 {
		goto a6
	}
	bz = 16
a7:
	bA = 1
	if uint32(E) <= uint32(bA) {
		goto a8
	}
	bB = E
a9:
	U = bB
	V = bz
	O = ad
e:
	z = base.B2i32(O <= N)
	n = U
	e = aM
	h = V
	j = O
	D = N
	goto D
a3:
	ft = int64(*(*int32)(unsafe.Add(a, uint32(aM)+128)))
	N = ft
	goto a4
a5:
	bn = 1
	if E != bn {
		goto ba
	}
	if d&3 == 0 {
		J = d
		goto f
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c6 == 0 {
		goto bb
	}
	ah = d + 1
	if ah&3 == 0 {
		J = ah
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if c7 == 0 {
		T = ah
		goto g
	}
	ai = d + 2
	if ai&3 == 0 {
		J = ai
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if c8 == 0 {
		T = ai
		goto g
	}
	bo = 3
	aj = d + bo
	if aj&bo == 0 {
		J = aj
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c9 == 0 {
		T = aj
		goto g
	}
	aO = d + 4
	if aO&3 != 0 {
		T = aO
		goto g
	}
	J = aO
f:
	bp = J - 5
	bq = J - 4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = bp + br
	aP = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = aP
		goto bc
	}
	bv = bs
	aQ = aP
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	bx = bv + bw
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if da != 0 {
		bv = bx
		aQ = aQ + bw
		goto bd
	}
	T = bx
g:
	by = T - d
be:
	U = bn
	V = 514
	O = base.I64_extend_i32_u(by)
	goto e
bf:
	ak = d
	bj = bi
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if db|dc == 0 {
		goto bh
	}
	cx = bj + 2
	if cx <= N {
		ak = ak + 2
		bj = cx
		goto bg
	}
	U = E
	V = aN
	O = N&9223372036854775806 + 2
	goto e
ba:
	bi = 0
	aN = 514
	if bi <= N {
		goto bf
	}
	U = E
	V = aN
	O = bi
	goto e
bb:
	by = 0
	goto be
bh:
	U = E
	V = aN
	O = bj
	goto e
a6:
	bz = 2
	goto a7
a8:
	bB = bA
	goto a9
E:
	if z != 0 {
		g = d
		K = S
		A = n
		goto am
	}
	al = base.B2i32(4294967293 < uint32(i-1))
	goto F
G:
	if al != 0 {
		F = al
		G = n
		goto c
	}
	am = base.B2i32(i != 1080)
	goto H
I:
	if am != 0 {
		aT = am
		aU = n
		goto ab
	}
	an = base.B2i32(e == 0)
	goto J
K:
	if an != 0 {
		aR = an
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(dh) <= uint32(d) {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(di) <= uint32(d) {
		goto bj
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(d) < uint32(dj)) {
		bD = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bD
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = d
		F = bD
		G = n
		goto c
	}
bi:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+552))
	bF = base.B2i32(bE == 0)
	if bE == 0 {
		aR = bF
		goto i
	}
	ao = bF
	goto L
bj:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = d
	F = bC
	G = n
	goto c
M:
	m.StepsLeft = b - 1
	Fn1582(m, e, d)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dl = m.G1
	if dl == bG {
		p = d
		q = ao
		r = i
		s = z
		t = n
		u = e
		v = h
		x = j
		y = D
		w = bG
		goto a
	}
	goto N
O:
	do = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = base.B2i32(do == 0)
	goto P
Q:
	if ap != 0 {
		bJ = ap
		ar = n
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = dq
	goto R
S:
	m.StepsLeft = b - 1
	ds = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		p = d
		q = aq
		r = i
		s = z
		t = n
		u = e
		v = h
		x = j
		y = D
		w = 2
		goto a
	}
	aS = ds
	goto T
U:
	dv = 18703064
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = dw - aS
	dx = 18703100
	dy = *(*int32)(unsafe.Add(a, _consts[11]))
	bH = dy - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = bH
	bI = bH
	goto V
X:
	dA = *(*int32)(unsafe.Add(a, _consts[12]))
	W = dA
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = d
		q = W
		r = i
		s = z
		t = ar
		u = e
		v = h
		x = j
		y = D
		w = 3
		goto a
	}
	goto aa
ac:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		p = d
		q = aT
		r = i
		s = z
		t = aU
		u = e
		v = h
		x = j
		y = D
		w = 4
		goto a
	}
	goto ad
ae:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	as = base.B2i32(dH&144 == 0)
	goto af
ag:
	bK = dI
	goto ah
ai:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 5) != 0 {
		goto bk
	}
bl:
	dL = m.G1
	if dL == 0 {
		goto j
	}
	goto aj
bk:
	m.StepsLeft = b - 1
	Fn1649(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		p = as
		q = F
		r = i
		s = z
		t = G
		u = e
		v = h
		x = j
		y = D
		w = 5
		goto a
	}
	goto bl
ak:
	dN = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dN)
	goto j
al:
	bL = 18
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bM == 0 {
		C = bL
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(bM)+288))
	if at == 0 {
		C = bL
		goto b
	}
	bN = 18
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bN
	dP = *(*int32)(unsafe.Add(a, uint32(at)+40))
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = dP + 1
	m.StepsLeft = b
	return bN
an:
	au = z
	goto ao
ap:
	if au != 0 {
		Y = i
		bT = au
		Q = D
		goto ay
	}
	if A == 1 {
		goto bm
	}
	cy = 2
bn:
	cz = 0
	if ad < cz {
		goto bo
	}
	cA = cz
bp:
	bk = j + cA
	cB = 32
	if cB < bk {
		goto bq
	}
	cC = cB
br:
	bO = base.I32_wrap_i64(cC)
	dS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = bO
	aw = base.B2i32(dS < bO)
	P = bk
	goto aq
bm:
	cy = 1
	goto bn
bo:
	cA = cy
	goto bp
bq:
	cC = bk
	goto br
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bQ = dU & 45
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bQ)
	X = bP
	bS = bQ
	goto aw
as:
	m.StepsLeft = b - 1
	dW = Fn1645(m, c, av, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = g
		q = K
		r = av
		s = aw
		t = A
		u = e
		v = h
		x = j
		y = P
		w = 6
		goto a
	}
	aV = dW
	goto at
au:
	if aV == 0 {
		dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
		bR = dZ
		goto av
	}
	m.StepsLeft = b
	return 7
ax:
	ax = base.I32_wrap_i64(P)
	if ax == 0 {
		Z = g
		aa = X
		ab = ax
		L = h
		ae = P
		goto d
	}
	base.MemoryCopy(m, X, g, ax)
	Z = g
	aa = X
	ab = ax
	L = h
	ae = P
	goto d
az:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	aW = d2 & 144
	goto aA
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bV = base.B2i32(bU == 0)
	if bU == 0 {
		bW = bV
		goto aF
	}
	aX = bV
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1708(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		p = g
		q = K
		r = Y
		s = aX
		t = A
		u = e
		v = h
		x = j
		y = Q
		w = 7
		goto a
	}
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ay = base.B2i32(Y != 1080)
	goto aH
aI:
	if ay != 0 {
		aC = Y
		b3 = ay
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = bX
	az = base.B2i32(bX == 0)
	goto aJ
aK:
	if az != 0 {
		aY = az
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+384))
	d9 = base.B2i32(uint32(bY) <= uint32(g))
	if uint32(bY) <= uint32(g) {
		aY = d9
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)+372))
	if uint32(ea) <= uint32(g) {
		a0 = B
		aB = 128
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+376))
	b0 = base.B2i32(uint32(g) < uint32(bZ))
	if uint32(g) < uint32(bZ) {
		aY = b0
		goto h
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+334)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b1
	Z = b1
	aa = B
	ab = b0
	L = h
	ae = Q
	goto d
h:
	eb = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = eb
	aZ = aY
	goto aL
aM:
	m.StepsLeft = b - 1
	ed = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = g
		q = K
		r = aA
		s = aZ
		t = A
		u = e
		v = h
		x = j
		y = Q
		w = 8
		goto a
	}
	b2 = ed
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	Z = g
	aa = a0
	ab = aB
	L = h
	ae = Q
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	if aC != 0 {
		goto bs
	}
	a1 = 8192
bt:
	b4 = a1
	b5 = h | a1
	goto aS
bs:
	a1 = 4096
	goto bt
aT:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(L)
	b6 = base.I32_wrap_i64(j) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	H = 0
	if base.I32_extend8_s(K) < H {
		C = H
		goto b
	}
	if uint32(A) < 2 {
		C = H
		goto b
	}
	if uint32(b6) < 2 {
		C = H
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if a2 != 255 {
		goto k
	}
	if b8&255 != 254 {
		goto k
	}
	ca = 2
bu:
	a3 = H
	cb = a2
	a4 = ca
	goto aU
k:
	if a2 != 254 {
		C = H
		goto b
	}
	b9 = 255
	if b8&b9 != b9 {
		C = H
		goto b
	}
	ca = 3
	goto bu
aV:
	a5 = 0
	ej = m.G1
	if ej == 2 {
		goto bv
	}
	f = c
	cc = a5
	cd = a5
bw:
	er = m.G1
	if er == 2 {
		goto bx
	}
	a7 = a5
by:
	ey = m.G1
	if ey == 0 {
		goto bz
	}
	I = cc
	a8 = cd
bA:
	ez = m.G1
	if ez == 0 {
		goto bB
	}
	aD = a8
bC:
	eA = m.G1
	if eA == 0 {
		goto bD
	}
	aE = I
	aF = aD
bE:
	eD = m.G1
	ci = 0
	if base.B2i32(eD == ci)|base.B2i32(a7 == ci) != 0 {
		goto bF
	}
	a9 = aF
bG:
	eG = m.G1
	if eG == 0 {
		goto bH
	}
	cm = aE
bI:
	ac = cm
	ba = a9
l:
	eM = m.G1
	if eM == 0 {
		goto bJ
	}
bK:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(a7 == 1) != 0 {
		goto bL
	}
	aG = ac
bM:
	eT = m.G1
	if eT == 0 {
		goto bN
	}
	co = aG
bO:
	aH = co
m:
	eV = m.G1
	if eV == 0 {
		goto bP
	}
	cp = aH
bQ:
	bb = cp
n:
	eX = m.G1
	if eX == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e7 = m.G1
	if e7 == 1 {
		p = a3
		q = K
		r = cb
		s = ab
		t = a4
		u = e
		v = L
		x = j
		y = ae
		w = 9
		goto a
	}
	bd = ct
	goto aW
bv:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	ep = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	f = eo
	cc = eq
	cd = ep
	goto bw
p:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cs
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = f
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cr
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	ct = 0
	goto o
bx:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a7 = ex
	goto by
bz:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	I = ce
	a8 = base.B2i32(ce&18 == 0)
	goto bA
bB:
	if a8 != 0 {
		aH = I
		goto m
	}
	aD = base.B2i32(I&1024 == 0)
	goto bC
bD:
	if aD != 0 {
		ac = I
		ba = aD
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	eC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = eB + eC
	if cf <= 0 {
		goto bS
	}
	ch = cf
bT:
	aE = 7
	aF = ch
	goto bE
bS:
	cg = 1
	if I&16 == 0 {
		ac = I
		ba = cg
		goto l
	}
	ch = cg
	goto bT
bF:
	cj = 1
	m.StepsLeft = b - 1
	eE = Fn1645(m, f, aF, cj)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == cj {
		cq = aE
		cr = aF
		cs = 0
		goto p
	}
	a9 = eE
	goto bG
bH:
	if a9 != 0 {
		bb = aE
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if ck != 0 {
		goto bU
	}
bV:
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eJ + eK
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	cl = eL & -1537
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cl)
	cm = cl
	goto bI
bU:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryFill(m, eH+eI, int32(0), ck)
	goto bV
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eN != 0 {
		goto bW
	}
bX:
	goto bK
bW:
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if eO == eP {
		aH = ac
		goto m
	}
	goto bX
bL:
	m.StepsLeft = b - 1
	eR = Fn1718(m, f)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eS = m.G1
	if eS == cn {
		cq = ac
		cr = ba
		cs = cn
		goto p
	}
	aG = eR
	goto bM
bN:
	if aG != 0 {
		bb = aG
		goto n
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	co = eU
	goto bO
bP:
	eW = aH & 49151
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(eW)
	cp = 0
	goto bQ
bR:
	ct = bb
	goto o
aX:
	if bd != 0 {
		goto bY
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = e9 - 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	if be != 0 {
		goto bZ
	}
b0:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(fa+fb))) = uint8(bf)
	fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(fc+fd+1))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(a4)
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ff = fe | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ff)
	cv = bf
	goto aY
bY:
	m.StepsLeft = b
	return 7
bZ:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, cu, cu+2, be)
	goto b0
aZ:
	m.StepsLeft = b
	return C
}
func Fn1794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, fM, fN, fO, fP, fQ, E, fR, fS, fT, fU, fV, fW, fX, fY, h int32
	var V, c5, c6, c7, c8, L, F, fZ, f0, f1, f2, f3, f4, f5, l, f6 int32
	var f7, ag, e, c, ah, f8, c9, bo, f9, da, ga, gb, bp, gc, gd, ge int32
	var db, aD, dc, gf, dd, gg, gh, gi, gj, gk, de, gl, df, gm, dg, dh int32
	var gn, gp, gq, bq, br, gr, bs, di, bt, gs, dj, dk, bu, gt, bv, aE int32
	var dl, gu, gv, dm, gw, gx, bw, dn, gy, gz, gA, do, dp, dq, aF, bx int32
	var gB, gC, gD, by, bz, gE, gF, dr, ds, gG, gH, dt, bA, du, gI, bB int32
	var bC, gJ, gK, bD, gL, gM, aG, aH, ai, dv, dw, dx, gN, dy, bE, aj int32
	var bF, bG, dz, bH, bI, dA, bJ, dB, ak, dC, dD, dE, gO, bK, bL, al int32
	var gP, bM, gQ, gR, dF, bN, gS, aI, g, aJ, bO, gT, f, d, am, gU int32
	var dG, bP, gV, dH, gW, gX, bQ, gY, gZ, g0, dI, aK, dJ, g1, dK, g2 int32
	var g3, g4, g5, g6, dL, g7, dM, g8, dN, dO, g9, ha, hb, bR, bS, hc int32
	var bT, dP, bU, hd, dQ, dR, bV, he, bW, aL, dS, hf, hg, dT, hh, hi int32
	var bX, dU, hj, hk, hl, dV, dW, dX, aM, bY, hm, hn, ho, bZ, b0, hp int32
	var hq, dY, dZ, hr, hs, d0, b1, d1, ht, b2, b3, hu, hv, b4, hw, hx int32
	var aN, aO, an, d2, d3, d4, hy, d5, b5, ao, b6, b7, d6, b8, b9, d7 int32
	var ca, d8, ap, d9, ea, eb, hz, cb, cc, aq, hA, cd, hB, hC, ar, ec int32
	var hD, ed, aP, aQ, as, hE, ee, ef, eg, W, X, at, hF, eh, hG, hH int32
	var hI, ei, hJ, hK, hL, hM, hN, au, C, ej, hO, hP, ek, ce, hQ, hR int32
	var cf, N, k, hS, aR, hT, hU, hV, hW, el, cg, hX, hY, hZ, em, av int32
	var u, h0, h1, h2, aS, h3, h4, aT, ch, h5, ci, h6, en, aU, aV, y int32
	var h7, eo, h8, h9, ia, ep, ib, ic, aw, id, ie, ig, ih, ii, eq, cj int32
	var ij, ik, aW, ax, er, es, aX, aY, aZ, il, et, eu, A, im, ev, ew int32
	var a0, a1, B, in, ex, io, ip, v, iq, ir, is, ey, it, ez, iu, ay int32
	var D, iv, eA, iw, ix, iy, iz, iA, a2, iB, iC, a3, iD, iE, iF, ck int32
	var iG, iH, iI, iJ, iK, eB, eC, eD, iL, iM, a4, iN, iO, Y, Z, w int32
	var z, iP, eE, eF, a5, O, iQ, iR, az, iS, eG, iT, iU, iV, eH, cl int32
	var iW, iX, eI, iY, eJ, a6, G, iZ, eK, i0, a7, eL, cm, i1, i2, cn int32
	var i3, aA, i4, i5, i6, co, i7, eM, cp, i8, cq, i9, ja, jb, jc, jd int32
	var eN, je, jf, x, a8, jg, jh, ji, jj, jk, jl, jm, eO, jn, jo, a9 int32
	var eP, jp, jq, eQ, ba, jr, eR, js, cr, cs, ct, jt, eS, ju, jv, eT int32
	var jw, jx, jy, jz, jA, jB, jC, jD, eU, jE, jF, jG, cu, jH, cv, jI int32
	var cw, cx, cy, cz, cA, cB, jJ, cC, jK, eV, jL, bb, jM, n, o, p int32
	var q, r, s, t, jN, jO, jP, jQ, jR, jS, H, jT, jU, jV int32
	var bc, aB, eW, eX, cD, eY, bd, eZ, e0, cE, be, e1, cF, e2, cG, cH int64
	var e3, e4, e5, P, aa, cI, e6, e7, e8, cJ, cK, bf, cL, e9, fa, I int64
	var jW, jX, jY, jZ, fb, fc, fd, bg, fe, cM, ff, fg, Q, fh, fi, bh int64
	var cN, cO, fj, cP, ab, cQ, R, fk, fl, ac, i, bi, aC, fm, fn, cR int64
	var fo, bj, fp, fq, cS, bk, fr, cT, fs, cU, cV, ft, fu, fv, S, ad int64
	var cW, fw, fx, fy, cX, cY, bl, cZ, fz, fA, J, j0, j1, j2, j3, fB int64
	var fC, fD, bm, fE, c0, fF, fG, T, fH, fI, bn, c1, c2, fJ, c3, ae int64
	var c4, U, fK, fL, af, j int64
	_, _ = iH, iJ
	K = 0
	fM = m.G1
	if fM == 2 {
		goto ab
	}
	h = l0
	V = l1
	c5 = K
	c6 = K
	c7 = K
	c8 = K
	L = K
	F = K
ac:
	fZ = m.G1
	if fZ == 2 {
		goto ad
	}
	l = K
ae:
	f6 = m.G1
	if f6 == 0 {
		goto af
	}
	aI = c5
	g = c6
	aJ = c7
	bO = c8
ag:
	gT = m.G1
	if gT == 0 {
		goto ah
	}
	aP = aI
	aQ = aJ
	as = bO
ai:
	hE = m.G1
	if hE == 0 {
		goto aj
	}
	W = V
	X = aP
	at = aQ
ak:
	hF = m.G1
	eh = 0
	if base.B2i32(hF == eh)|base.B2i32(l == eh) != 0 {
		goto al
	}
am:
	hH = m.G1
	if hH == 0 {
		goto an
	}
ao:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(l == 1) != 0 {
		goto ap
	}
aq:
	hK = m.G1
	if hK == 0 {
		goto ar
	}
as:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(l == 2) != 0 {
		goto at
	}
au:
	hN = m.G1
	if hN == 0 {
		bb = X
		goto o
	}
	au = W
	C = X
	ej = at
av:
	hO = m.G1
	if hO == 0 {
		goto aw
	}
	cf = ej
	N = as
	k = L
ax:
	hS = m.G1
	if hS == 0 {
		goto ay
	}
	aR = cf
az:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(l == 3) != 0 {
		goto aA
	}
aB:
	hV = m.G1
	if hV == 0 {
		goto aC
	}
	el = aR
aD:
	cg = el
aE:
	hX = m.G1
	if hX == 0 {
		goto aF
	}
	av = cg
	u = F
aG:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(l == 4) != 0 {
		goto aH
	}
	aS = au
aI:
	h3 = m.G1
	if h3 == 0 {
		goto aJ
	}
	aT = aS
	ch = av
aK:
	h5 = m.G1
	if h5 == 0 {
		goto aL
	}
	aU = aT
	aV = ch
	y = N
aM:
	h7 = m.G1
	if aU != 0 {
		goto aN
	}
	eo = 1
aO:
	if eo != 0 {
		goto aP
	}
aQ:
	ia = m.G1
	if ia == 0 {
		goto aR
	}
	er = aU
	es = aV
aS:
	aX = er
	aY = es
	aZ = y
u:
	il = m.G1
	if il == 0 {
		goto aT
	}
	et = aX
	eu = aY
	A = aZ
aU:
	im = m.G1
	if im == 0 {
		goto aV
	}
	a0 = et
	a1 = C
	B = eu
aW:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(l == 6) != 0 {
		goto aX
	}
aY:
	ip = m.G1
	if ip == 0 {
		goto aZ
	}
	ay = a0
	D = a1
a0:
	iv = m.G1
	if ay != 0 {
		goto a1
	}
	eA = 1
a2:
	if eA != 0 {
		goto a3
	}
a4:
	iz = m.G1
	if iz == 0 {
		goto a5
	}
	a2 = ay
a6:
	iB = m.G1
	if iB == 0 {
		goto a7
	}
	a3 = a2
a8:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(l == 8) != 0 {
		goto a9
	}
	ck = a3
ba:
	iG = m.G1
	if iG == 0 {
		goto bb
	}
	eC = ck
bc:
	eD = eC
bd:
	iL = m.G1
	if iL == 0 {
		goto be
	}
	a4 = eD
bf:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(l == 9) != 0 {
		goto bg
	}
bh:
	Y = a4
	Z = D
	w = B
	z = A
h:
	iP = m.G1
	if iP == 0 {
		goto bi
	}
	a5 = Y
	O = Z
bj:
	iQ = m.G1
	if iQ == 0 {
		goto bk
	}
	az = a5
bl:
	iS = m.G1
	if az != 0 {
		goto bm
	}
	eG = 1
bn:
	if eG != 0 {
		goto bo
	}
	cl = az
bp:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(l == 11) != 0 {
		goto bq
	}
br:
	eI = cl
bs:
	iY = m.G1
	if iY == 0 {
		goto bt
	}
	a6 = eI
	G = O
bu:
	iZ = m.G1
	if iZ == 0 {
		goto bv
	}
	cm = a6
bw:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(l == 12) != 0 {
		goto bx
	}
by:
	cn = cm
v:
	i3 = m.G1
	if i3 != 0 {
		goto bz
	}
	aA = g + 48
bA:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(l == 13) != 0 {
		goto bB
	}
bC:
	i6 = m.G1
	if i6 == 0 {
		goto bD
	}
	cp = G
bE:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(l == 14) != 0 {
		goto bF
	}
	cv = cp
bG:
	jI = m.G1
	if jI == 0 {
		bb = cv
		goto o
	}
	cw = aA
	cx = cv
	cy = w
	cz = z
	cA = k
	cB = u
w:
	jJ = m.G1
	if jJ != 0 {
		goto bH
	}
	cC = 1
bI:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(l == 15) != 0 {
		goto bJ
	}
bK:
	bb = cC
o:
	jM = m.G1
	if jM == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 32
	fQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = fR
	V = fY
	c5 = fS
	c6 = fT
	c7 = fU
	c8 = fV
	L = fW
	F = fX
	goto ac
c:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = t
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = s
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 32
	m.StepsLeft = b
	return 0
ad:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	l = f5
	goto ae
af:
	f7 = m.G0
	ag = f7 - 352
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = 0
	e = V
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = ag + 48
	bc = 0
	aB = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[13]))))
	switch f8 {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2, 27:
		Q = aB
		goto f
	case 3:
		goto x
	case 4, 5:
		goto bP
	case 6:
		goto bQ
	case 7:
		goto bR
	case 8:
		goto bS
	case 9:
		goto bT
	case 10:
		goto bU
	case 11:
		goto bV
	case 12:
		goto bW
	case 13:
		goto bX
	case 14:
		goto bY
	case 15:
		goto bZ
	case 16:
		goto b0
	case 17:
		goto b1
	case 18:
		goto b2
	case 19:
		goto b3
	case 20:
		goto b4
	case 21:
		goto b5
	case 22:
		goto b6
	case 23:
		goto b7
	case 24:
		goto b8
	case 25:
		goto b9
	case 26:
		goto ca
	default:
	case 29:
		goto cb
	case 30:
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
d:
	ac = 1
i:
	i = ac
a:
	dF = e + base.I32_wrap_i64(i)
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	gS = base.B2i32(bN&-2 == 184)
	if bN&-2 == 184 {
		e = dF
		goto bM
	}
	aI = dF
	g = ag
	aJ = base.B2i32(bN != 17)
	bO = gS
	goto ag
j:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(al&255)+uint32(_consts[14]))))
	if gP&70 == 0 {
		ac = R
		goto i
	}
	bM = base.I32_wrap_i64(R) + e + 1
	fk = R
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	fl = fk + 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+uint32(_consts[14]))))
	if gR&70 != 0 {
		bM = bM + 1
		fk = fl
		goto cd
	}
	ac = fl
	goto i
p:
	aG = 0
	aH = dh
	ai = dg
	bh = bc
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aH-58)&255) <= 245 {
		goto cf
	}
	dx = ai
cg:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aG+(e+1)))))
	aG = aG + 1
	aH = gN
	ai = dx
	bh = bh + 1
	goto ce
f:
	bD = e + base.I32_wrap_i64(Q)
	fh = Q - 1
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = fh + 1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[14]))))
	if gM&70 != 0 {
		bD = bD + 1
		fh = fi
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	i = fi
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto d
cb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = 0
	goto a
cc:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gJ != 187 {
		Q = aB
		goto f
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gK != 191 {
		Q = aB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	i = 3
	goto a
bN:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gH != 39 {
		Q = aB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	dt = e + 1
	fd = 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = fd + 1
	bA = dt + 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[14]))))
	if gI&8 != 0 {
		dt = bA
		fd = bg
		goto ci
	}
	if du == 39 {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	bB = bA
	cM = bg
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC == 0 {
		goto z
	}
	if bC == 39 {
		goto z
	}
	bB = bB + 1
	cM = cM + 1
	goto cl
bO:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[13]))))
	if 2 < uint32(gx) {
		Q = aB
		goto f
	}
	bw = e + 2
	fa = 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = fa + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[13]))))
	if uint32(gy) < 3 {
		bw = bw + 1
		fa = I
		goto cm
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[14]))))
	if gz&70 != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(I)-1))))
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(gA)+uint32(_consts[15]))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(do)+uint32(_consts[15]))))
	jY = base.I64_rem_s(I^(jW*3^jX<<2), int64(127))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(jY))+uint32(_consts[16]))))
	if dp != 0 {
		goto co
	}
A:
	i = I
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dj == 0 {
		goto cp
	}
	dk = dj
	P = 1
	aa = bc
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = dk & 255
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[14]))))
	if gt&70 != 0 {
		goto cr
	}
	if bu != 40 {
		goto B
	}
	if aa <= 0 {
		goto B
	}
	bv = e + base.I32_wrap_i64(P) + 1
	cI = P + 1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if aE == 0 {
		goto ct
	}
	e6 = cI + 1
	if aE != 41 {
		goto cu
	}
cv:
	if aE == 41 {
		ac = e6
		goto i
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = cI
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	bt = e + 1
	e4 = bc
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = e4 + 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 246 <= uint32((gs-58)&255) {
		bt = bt + 1
		e4 = e5
		goto cw
	}
	ac = e5
	goto i
cx:
	bs = e + 1
	cH = 1
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if di == 0 {
		goto cz
	}
	e3 = cH + 1
	if di != 93 {
		bs = bs + 1
		cH = e3
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	i = e3
	goto a
x:
	dg = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dh != 48 {
		goto p
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gn|32 != 120 {
		goto p
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[14]))))
	if gq&8 == 0 {
		goto p
	}
	bq = e + 3
	cG = 3
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[14]))))
	if gr&8 == 0 {
		goto cB
	}
cC:
	bq = bq + 1
	cG = cG + 1
	goto cA
ca:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((gm-58)&255) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto d
cD:
	if ah == 39 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	i = be
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = e2
	goto a
cF:
	de = c9
	cE = 1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == de&255 {
		goto cH
	}
	e1 = cE
cI:
	cF = e1 + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(cF)))))
	if df != 0 {
		de = df
		cE = cF
		goto cG
	}
	e2 = cF
	goto C
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto d
b8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto d
b7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto d
bU:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gk != 124 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	i = 2
	goto a
bZ:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gj != 61 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	i = 2
	goto a
bX:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch gi - 61 {
	case 0:
		goto cL
	case 1:
		goto cM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto d
bW:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch gh - 60 {
	case 0:
		goto cN
	case 1:
		goto cO
	case 2:
		goto cP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto d
bY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gg == 61 {
		goto cQ
	}
	e0 = 1
cR:
	i = e0
	goto a
b6:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto d
b0:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ge != 42 {
		goto y
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if db == 0 {
		goto y
	}
	aD = e + 3
	dc = db
	bd = 3
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc&255 == 42 {
		goto cT
	}
cU:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dd == 0 {
		eZ = bd
		goto D
	}
	aD = aD + 1
	dc = dd
	bd = bd + 1
	goto cS
b5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto d
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto d
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto d
bV:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch gb - 45 {
	case 0:
		goto cV
	default:
	case 17:
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto d
bR:
	bo = e + 1
	eW = bc
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = eW + 1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	da = 1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[14]))))
	if ga&da != 0 {
		bo = bo + da
		eW = eX
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	i = eX
	goto a
bS:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c9 != 0 {
		goto cF
	}
	e2 = 1
	goto C
bT:
	if ah != 93 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	i = 1
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gd == 62 {
		goto cY
	}
	eY = 2
cZ:
	i = eY
	goto a
cV:
	bp = e + 2
	cD = 2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	switch gc {
	case 0, 10:
		goto c1
	default:
	}
	bp = bp + 1
	cD = cD + 1
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	i = cD
	goto a
cY:
	eY = 3
	goto cZ
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	i = eZ
	goto a
c2:
	eZ = bd + 1
	goto D
cT:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gf == 47 {
		goto c2
	}
	goto cU
cQ:
	e0 = 2
	goto cR
cN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	i = 2
	goto a
cP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	i = 2
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	i = 2
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	i = 2
	goto a
cL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	i = 2
	goto a
cK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto d
cJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto d
cH:
	be = cE + 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(be)))))
	if gl != ah {
		goto cD
	}
	e1 = be
	goto cI
cE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	i = be
	goto a
cB:
	if br != 95 {
		al = br
		R = cG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto cC
cz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = cH
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = e9
	goto a
cp:
	e9 = 1
	goto E
c3:
	if cL != 0 {
		ac = bf
		goto i
	}
	e9 = bf
	goto E
q:
	goto c3
F:
	cK = e8 + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(cK)))))
	if dm != 0 {
		dk = dm
		P = cK
		aa = cJ
		goto cq
	}
	bf = cK
	cL = cJ
	goto q
cr:
	e8 = P
	cJ = aa + 1
	goto F
B:
	if bu != 58 {
		bf = P
		cL = aa
		goto q
	}
	e7 = P + 1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(e7)))))
	if gv != 58 {
		bf = P
		cL = aa
		goto q
	}
	e8 = e7
	cJ = aa
	goto F
cu:
	dl = 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[14]))))
	if gu&dl == 0 {
		bv = bv + dl
		cI = e6
		goto cs
	}
	goto cv
cn:
	Q = I + 1
	goto f
G:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = gG
	goto A
co:
	dq = dp
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = dq & 255
	jZ = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[18]))))
	if I != jZ {
		goto m
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[19]))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[20]))))
	if do&223 != gB {
		goto m
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[21]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gC != gD&223 {
		goto m
	}
	if I < 3 {
		goto G
	}
	by = e + 2
	bz = bx + 17922050
	fb = I - 2
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gE != gF&223 {
		goto m
	}
	dr = 1
	fc = fb - 1
	if fc != 0 {
		by = by + dr
		bz = bz + dr
		fb = fc
		goto c5
	}
	goto G
m:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[22]))))
	if ds != 0 {
		dq = ds
		goto c4
	}
	goto A
H:
	i = fg + ff
	goto a
cj:
	fe = 1
	if bg&fe == 0 {
		ff = bg
		fg = fe
		goto H
	}
	goto ck
c6:
	ff = cM
	fg = base.I64_extend_i32_u(base.B2i32(bC != 0))
	goto H
z:
	goto c6
I:
	if (ak|32)&255 != 101 {
		al = ak
		R = ab
		goto j
	}
	dD = e + dB
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+1))))
	if uint32((dE-58)&255) <= 245 {
		goto c7
	}
c8:
	if dC == 156 {
		goto c9
	}
da:
	bK = base.I32_wrap_i64(ab) + e + 2
	cQ = ab + 2
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if uint32((bL-58)&255) <= 245 {
		goto dc
	}
dd:
	bK = bK + 1
	cQ = cQ + 1
	goto db
J:
	aj = dy
	bG = 154
	bH = ai
	cO = bh
	bE = aj
	bF = bG
	dz = bH
	cN = cO
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE == 0 {
		goto de
	}
	bI = base.I32_wrap_i64(cN)
	fj = cN
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = bI + 1
	cP = fj + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+(e+1)))))
	if 245 < uint32((bJ-58)&255) {
		bI = dA
		fj = cP
		goto df
	}
	if bJ&255 != 95 {
		dB = dA
		ak = bJ
		dC = dz
		ab = cP
		goto I
	}
	aj = 0
	bG = 183
	cO = cP
	bE = aj
	bF = bG
	cN = cO
	goto K
dg:
	dy = 1
	goto J
cf:
	dv = aH & 255
	if dv == 95 {
		dw = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = dw
		dx = dw
		goto cg
	}
	if dv != 46 {
		dB = aG
		ak = aH
		dC = ai
		ab = bh
		goto I
	}
	if ai != 156 {
		goto dg
	}
	dy = 0
	goto J
de:
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	aj = 1
	bH = bF
	bE = aj
	dz = bH
	goto K
c7:
	switch dE - 43 {
	case 0, 2:
	default:
		al = ak
		R = ab
		goto j
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dD+2))))
	if uint32((gO-58)&255) < 246 {
		al = ak
		R = ab
		goto j
	}
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto da
dc:
	if bL&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto dd
	}
	al = bL
	R = cQ
	goto j
ah:
	if aJ != 0 {
		cw = V
		cx = aI
		cy = aJ
		cz = bO
		cA = L
		cB = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	f = aI
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = g + 48
	bi = 0
	aC = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[13]))))
	switch gU {
	case 0:
		goto di
	case 1:
		goto dj
	case 2, 27:
		T = aC
		goto g
	case 3:
		goto L
	case 4, 5:
		goto dk
	case 6:
		goto dl
	case 7:
		goto dm
	case 8:
		goto dn
	case 9:
		goto do
	case 10:
		goto dp
	case 11:
		goto dq
	case 12:
		goto dr
	case 13:
		goto ds
	case 14:
		goto dt
	case 15:
		goto du
	case 16:
		goto dv
	case 17:
		goto dw
	case 18:
		goto dx
	case 19:
		goto dy
	case 20:
		goto dz
	case 21:
		goto dA
	case 22:
		goto dB
	case 23:
		goto dC
	case 24:
		goto dD
	case 25:
		goto dE
	case 26:
		goto dF
	default:
	case 29:
		goto dG
	case 30:
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
e:
	af = 1
k:
	j = af
b:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ec = base.B2i32(ar&-2 == 184)
	if ar&-2 == 184 {
		f = f + base.I32_wrap_i64(j)
		goto dh
	}
	hD = base.B2i32(ar != 16)
	if ar != 16 {
		cw = V
		cx = hD
		cy = ar
		cz = ec
		cA = L
		cB = F
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)+428))
	aP = ed
	aQ = base.B2i32(ed == 0)
	as = ec
	goto ai
l:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(aq&255)+uint32(_consts[14]))))
	if hA&70 == 0 {
		af = U
		goto k
	}
	cd = base.I32_wrap_i64(U) + f + 1
	fK = U
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	fL = fK + 1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[14]))))
	if hC&70 != 0 {
		cd = cd + 1
		fK = fL
		goto dI
	}
	af = fL
	goto k
r:
	aN = 0
	aO = dO
	an = dN
	bn = bi
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aO-58)&255) <= 245 {
		goto dK
	}
	d4 = an
dL:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aN+(f+1)))))
	aN = aN + 1
	aO = hy
	an = d4
	bn = bn + 1
	goto dJ
g:
	b4 = f + base.I32_wrap_i64(T)
	fH = T - 1
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = fH + 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[14]))))
	if hx&70 != 0 {
		b4 = b4 + 1
		fH = fI
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = fI
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto e
dG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = 0
	goto b
dH:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hu != 187 {
		T = aC
		goto g
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if hv != 191 {
		T = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	j = 3
	goto b
di:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hs != 39 {
		T = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	d0 = f + 1
	fD = 1
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = fD + 1
	b1 = d0 + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[14]))))
	if ht&8 != 0 {
		d0 = b1
		fD = bm
		goto dN
	}
	if d1 == 39 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	b2 = b1
	c0 = bm
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if b3 == 0 {
		goto N
	}
	if b3 == 39 {
		goto N
	}
	b2 = b2 + 1
	c0 = c0 + 1
	goto dQ
dj:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[13]))))
	if 2 < uint32(hi) {
		T = aC
		goto g
	}
	bX = f + 2
	fA = 1
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = fA + 1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[13]))))
	if uint32(hj) < 3 {
		bX = bX + 1
		fA = J
		goto dR
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[14]))))
	if hk&70 != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(J)-1))))
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[15]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j1 = int64(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[15]))))
	j2 = base.I64_rem_s(J^(j0*3^j1<<2), int64(127))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(j2))+uint32(_consts[16]))))
	if dW != 0 {
		goto dT
	}
O:
	j = J
	goto b
dk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dQ == 0 {
		goto dU
	}
	dR = dQ
	S = 1
	ad = bi
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = dR & 255
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[14]))))
	if he&70 != 0 {
		goto dW
	}
	if bV != 40 {
		goto P
	}
	if ad <= 0 {
		goto P
	}
	bW = f + base.I32_wrap_i64(S) + 1
	cW = S + 1
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if aL == 0 {
		goto dY
	}
	fw = cW + 1
	if aL != 41 {
		goto dZ
	}
d0:
	if aL == 41 {
		af = fw
		goto k
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = cW
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	bU = f + 1
	fu = bi
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = fu + 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 246 <= uint32((hd-58)&255) {
		bU = bU + 1
		fu = fv
		goto d1
	}
	af = fv
	goto k
d2:
	bT = f + 1
	cV = 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if dP == 0 {
		goto d4
	}
	ft = cV + 1
	if dP != 93 {
		bT = bT + 1
		cV = ft
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = ft
	goto b
L:
	dN = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dO != 48 {
		goto r
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if g9|32 != 120 {
		goto r
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[14]))))
	if hb&8 == 0 {
		goto r
	}
	bR = f + 3
	cU = 3
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[14]))))
	if hc&8 == 0 {
		goto d6
	}
d7:
	bR = bR + 1
	cU = cU + 1
	goto d5
dF:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 245 < uint32((g8-58)&255) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto e
d8:
	if am == 39 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = bk
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = fs
	goto b
ea:
	dL = dG
	cS = 1
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == dL&255 {
		goto ec
	}
	fr = cS
ed:
	cT = fr + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(cT)))))
	if dM != 0 {
		dL = dM
		cS = cT
		goto eb
	}
	fs = cT
	goto Q
dE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto e
dD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto e
dC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto e
dp:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if g6 != 124 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	j = 2
	goto b
du:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if g5 != 61 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	j = 2
	goto b
ds:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch g4 - 61 {
	case 0:
		goto eg
	case 1:
		goto eh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto e
dr:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch g3 - 60 {
	case 0:
		goto ei
	case 1:
		goto ej
	case 2:
		goto ek
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto e
dt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if g2 == 61 {
		goto el
	}
	fq = 1
em:
	j = fq
	goto b
dB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto e
dv:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if g0 != 42 {
		goto M
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if dI == 0 {
		goto M
	}
	aK = f + 3
	dJ = dI
	bj = 3
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dJ&255 == 42 {
		goto eo
	}
ep:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dK == 0 {
		fp = bj
		goto R
	}
	aK = aK + 1
	dJ = dK
	bj = bj + 1
	goto en
dA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto e
dz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto e
dy:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
dx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto e
dq:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch gX - 45 {
	case 0:
		goto eq
	default:
	case 17:
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto e
dm:
	bP = f + 1
	fm = bi
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = fm + 1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	dH = 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[14]))))
	if gW&dH != 0 {
		bP = bP + dH
		fm = fn
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	j = fn
	goto b
dn:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dG != 0 {
		goto ea
	}
	fs = 1
	goto Q
do:
	if am != 93 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = 1
	goto b
er:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if gZ == 62 {
		goto et
	}
	fo = 2
eu:
	j = fo
	goto b
eq:
	bQ = f + 2
	cR = 2
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch gY {
	case 0, 10:
		goto ew
	default:
	}
	bQ = bQ + 1
	cR = cR + 1
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	j = cR
	goto b
et:
	fo = 3
	goto eu
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	j = fp
	goto b
ex:
	fp = bj + 1
	goto R
eo:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if g1 == 47 {
		goto ex
	}
	goto ep
el:
	fq = 2
	goto em
ei:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	j = 2
	goto b
ek:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	j = 2
	goto b
ej:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	j = 2
	goto b
eh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	j = 2
	goto b
eg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	j = 2
	goto b
ef:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto e
ee:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto e
ec:
	bk = cS + 1
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(bk)))))
	if g7 != am {
		goto d8
	}
	fr = bk
	goto ed
d9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	j = bk
	goto b
d6:
	if bS != 95 {
		aq = bS
		U = cU
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto d7
d4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = cV
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = fz
	goto b
dU:
	fz = 1
	goto S
ey:
	if cZ != 0 {
		af = bl
		goto k
	}
	fz = bl
	goto S
s:
	goto ey
T:
	cY = fy + 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(cY)))))
	if dT != 0 {
		dR = dT
		S = cY
		ad = cX
		goto dV
	}
	bl = cY
	cZ = cX
	goto s
dW:
	fy = S
	cX = ad + 1
	goto T
P:
	if bV != 58 {
		bl = S
		cZ = ad
		goto s
	}
	fx = S + 1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(fx)))))
	if hg != 58 {
		bl = S
		cZ = ad
		goto s
	}
	fy = fx
	cX = ad
	goto T
dZ:
	dS = 1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[14]))))
	if hf&dS == 0 {
		bW = bW + dS
		cW = fw
		goto dX
	}
	goto d0
dS:
	T = J + 1
	goto g
U:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = hr
	goto O
dT:
	dX = dW
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = dX & 255
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[18]))))
	if J != j3 {
		goto n
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[19]))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[20]))))
	if dV&223 != hm {
		goto n
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[21]))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hn != ho&223 {
		goto n
	}
	if J < 3 {
		goto U
	}
	bZ = f + 2
	b0 = bY + 17922050
	fB = J - 2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if hp != hq&223 {
		goto n
	}
	dY = 1
	fC = fB - 1
	if fC != 0 {
		bZ = bZ + dY
		b0 = b0 + dY
		fB = fC
		goto eA
	}
	goto U
n:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))))
	if dZ != 0 {
		dX = dZ
		goto ez
	}
	goto O
V:
	j = fG + fF
	goto b
dO:
	fE = 1
	if bm&fE == 0 {
		fF = bm
		fG = fE
		goto V
	}
	goto dP
eB:
	fF = c0
	fG = base.I64_extend_i32_u(base.B2i32(b3 != 0))
	goto V
N:
	goto eB
W:
	if (ap|32)&255 != 101 {
		aq = ap
		U = ae
		goto l
	}
	ea = f + d8
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea+1))))
	if uint32((eb-58)&255) <= 245 {
		goto eC
	}
eD:
	if d9 == 156 {
		goto eE
	}
eF:
	cb = base.I32_wrap_i64(ae) + f + 2
	c4 = ae + 2
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if uint32((cc-58)&255) <= 245 {
		goto eH
	}
eI:
	cb = cb + 1
	c4 = c4 + 1
	goto eG
X:
	ao = d5
	b7 = 154
	b8 = an
	c2 = bn
	b5 = ao
	b6 = b7
	d6 = b8
	c1 = c2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 0 {
		goto eJ
	}
	b9 = base.I32_wrap_i64(c1)
	fJ = c1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = b9 + 1
	c3 = fJ + 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+(f+1)))))
	if 245 < uint32((ca-58)&255) {
		b9 = d7
		fJ = c3
		goto eK
	}
	if ca&255 != 95 {
		d8 = d7
		ap = ca
		d9 = d6
		ae = c3
		goto W
	}
	ao = 0
	b7 = 183
	c2 = c3
	b5 = ao
	b6 = b7
	c1 = c2
	goto Y
eL:
	d5 = 1
	goto X
dK:
	d2 = aO & 255
	if d2 == 95 {
		d3 = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = d3
		d4 = d3
		goto dL
	}
	if d2 != 46 {
		d8 = aN
		ap = aO
		d9 = an
		ae = bn
		goto W
	}
	if an != 156 {
		goto eL
	}
	d5 = 0
	goto X
eJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	ao = 1
	b8 = b6
	b5 = ao
	d6 = b8
	goto Y
eC:
	switch eb - 43 {
	case 0, 2:
	default:
		aq = ap
		U = ae
		goto l
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ea+2))))
	if uint32((hz-58)&255) < 246 {
		aq = ap
		U = ae
		goto l
	}
	goto eD
eE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto eF
eH:
	if cc&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto eI
	}
	aq = cc
	U = c4
	goto l
aj:
	if aQ == 0 {
		goto eM
	}
	eg = aQ
eN:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 167136
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16870143
	W = g + 16
	X = 21
	at = eg
	goto ak
eM:
	ee = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ef = base.B2i32(ee == 0)
	if ee == 0 {
		au = V
		C = aP
		ej = ef
		goto av
	}
	eg = ef
	goto eN
al:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16911088, W)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		n = W
		o = X
		p = at
		q = as
		r = L
		s = F
		t = 0
		goto c
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 21
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1651(m, h, 21)
	a = m.M
	b = m.StepsLeft
	ei = 1
	hJ = m.G1
	if hJ == ei {
		n = W
		o = X
		p = at
		q = as
		r = L
		s = F
		t = ei
		goto c
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 167138
	*(*int32)(unsafe.Add(a, uint32(g))) = 16870143
	goto as
at:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16911088, g)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		n = W
		o = X
		p = at
		q = as
		r = L
		s = F
		t = 2
		goto c
	}
	goto au
aw:
	hP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ek = g + 48
	ce = 0
	base.MemoryFill(m, ek|4, ce, int32(128))
	base.MemoryFill(m, g+252, ce, int32(100))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = h
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = hQ
	*(*int32)(unsafe.Add(a, uint32(h)+288)) = ek
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	cf = 1
	N = base.B2i32(hR == ce)
	k = hP
	goto ax
ay:
	if N != 0 {
		cg = cf
		goto aE
	}
	aR = g + 48
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1644(m, aR, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		n = au
		o = C
		p = aR
		q = N
		r = k
		s = F
		t = 3
		goto c
	}
	goto aB
aC:
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+75)))
	el = hW | 1
	goto aD
aF:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+201)))
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+201)) = uint8(hZ)
	*(*uint16)(unsafe.Add(a, uint32(g)+75)) = uint16(cg)
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+290)) = uint8(em)
	*(*uint16)(unsafe.Add(a, uint32(g)+64)) = uint16(em)
	av = g + 48
	u = hY
	goto aG
aH:
	m.StepsLeft = b - 1
	h1 = Fn1795(m, av, au)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		n = au
		o = C
		p = av
		q = N
		r = k
		s = u
		t = 4
		goto c
	}
	aS = h1
	goto aI
aJ:
	if aS != 0 {
		et = aS
		eu = av
		A = N
		goto aU
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = h4
	ch = 0
	goto aK
aL:
	if aT != 0 {
		aX = aT
		aY = ch
		aZ = N
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+316))
	h6 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h6
	en = *(*int32)(unsafe.Add(a, uint32(ci)+52))
	aU = base.B2i32(en == 0)
	aV = en
	y = ci
	goto aM
aN:
	eo = h7
	goto aO
aP:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(l == 5) != 0 {
		goto eO
	}
eP:
	goto aQ
eO:
	m.StepsLeft = b - 1
	Fn1783(m, h, aV)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		n = aU
		o = C
		p = aV
		q = y
		r = k
		s = u
		t = 5
		goto c
	}
	goto eP
aR:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(y)+34)))
	*(*uint16)(unsafe.Add(a, uint32(k)+34)) = uint16(ep)
	*(*uint16)(unsafe.Add(a, uint32(k)+36)) = uint16(ep)
	ib = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ic = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ib | ic&640
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aw
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(aw)
	id = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if id&128 == aw {
		aW = aw
		goto Z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(C)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+52))
	if ii == 0 {
		aW = aw
		goto Z
	}
	eq = y + 8
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(eq)))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+55)))
	if ij&3 != 2 {
		eq = cj + 20
		goto eQ
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+50)))
	aW = base.B2i32(ik != 1)
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ax == 0 {
		aX = ax
		aY = aW
		aZ = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	er = ax
	es = aW
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1
	Y = aX
	Z = C
	w = aY
	z = aZ
	goto h
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ev
	if ev != 0 {
		goto eR
	}
	ew = 0
eS:
	a0 = ew
	a1 = g + 32
	B = 1
	goto aW
eR:
	ew = 16819180
	goto eS
aX:
	ex = 1
	m.StepsLeft = b - 1
	Fn1656(m, h, ex, a0, a1)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == ex {
		n = a0
		o = a1
		p = B
		q = A
		r = k
		s = u
		t = 6
		goto c
	}
	goto aY
aZ:
	v = *(*int32)(unsafe.Add(a, uint32(g)+52))
	iq = base.B2i32(v == 0)
	if v == 0 {
		Y = iq
		Z = v
		w = B
		z = A
		goto h
	}
	ir = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(ir) <= uint32(v) {
		goto eT
	}
	is = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(is) <= uint32(v) {
		goto eU
	}
	it = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(v) < uint32(it)) {
		ez = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(v))) = ez
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = v
		Y = ez
		Z = v
		w = B
		z = A
		goto h
	}
eT:
	iu = *(*int32)(unsafe.Add(a, uint32(h)+552))
	ay = base.B2i32(iu == 0)
	D = v
	goto a0
eU:
	ey = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = v
	Y = ey
	Z = v
	w = B
	z = A
	goto h
a1:
	eA = iv
	goto a2
a3:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(l == 7) != 0 {
		goto eV
	}
eW:
	iy = m.G1
	if iy == 0 {
		Y = ay
		Z = D
		w = B
		z = A
		goto h
	}
	goto a4
eV:
	m.StepsLeft = b - 1
	Fn1582(m, h, D)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		n = ay
		o = D
		p = B
		q = A
		r = k
		s = u
		t = 7
		goto c
	}
	goto eW
a5:
	iA = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = base.B2i32(iA == 0)
	goto a6
a7:
	if a2 != 0 {
		eD = a2
		goto bd
	}
	iC = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = iC
	goto a8
a9:
	m.StepsLeft = b - 1
	iE = m.T0[a3].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		n = a3
		o = D
		p = B
		q = A
		r = k
		s = u
		t = 8
		goto c
	}
	ck = iE
	goto ba
bb:
	iH = 18703064
	iI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = iI - ck
	iJ = 18703100
	iK = *(*int32)(unsafe.Add(a, _consts[11]))
	eB = iK - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = eB
	eC = eB
	goto bc
be:
	iM = *(*int32)(unsafe.Add(a, _consts[12]))
	a4 = iM
	goto bf
bg:
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		n = a4
		o = D
		p = B
		q = A
		r = k
		s = u
		t = 9
		goto c
	}
	goto bh
bi:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+290)) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(g)+56))
	a5 = base.B2i32(eF == eE)
	O = eF
	goto bj
bk:
	if a5 != 0 {
		eI = a5
		goto bs
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+151)))
	az = base.B2i32(iR == 0)
	goto bl
bm:
	eG = iS
	goto bn
bo:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(l == 10) != 0 {
		goto eX
	}
	eH = az
eY:
	cl = eH
	goto bp
eX:
	m.StepsLeft = b - 1
	iU = Fn1642(m, O)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		n = az
		o = O
		p = w
		q = z
		r = k
		s = u
		t = 10
		goto c
	}
	eH = iU
	goto eY
bq:
	m.StepsLeft = b - 1
	Fn1580(m, O)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		n = cl
		o = O
		p = w
		q = z
		r = k
		s = u
		t = 11
		goto c
	}
	goto br
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+316))
	a6 = base.B2i32(eJ == 0)
	G = eJ
	goto bu
bv:
	if a6 != 0 {
		cn = a6
		goto v
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+552))
	if eK == 0 {
		goto eZ
	}
	eL = eK
e0:
	cm = eL
	goto bw
eZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	a7 = i0 - 1
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = a7
	if a7 != 0 {
		cn = a7
		goto v
	}
	eL = a7
	goto e0
bx:
	m.StepsLeft = b - 1
	Fn1579(m, h, G)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		n = cm
		o = G
		p = w
		q = z
		r = k
		s = u
		t = 12
		goto c
	}
	goto by
bz:
	aA = cn
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1662(m, aA)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		n = aA
		o = G
		p = w
		q = z
		r = k
		s = u
		t = 13
		goto c
	}
	goto bC
bD:
	*(*uint8)(unsafe.Add(a, uint32(h)+201)) = uint8(u)
	if w == 0 {
		goto e1
	}
	eM = G
e2:
	cp = eM
	goto bE
e1:
	co = 0
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if i7 == co {
		bb = co
		goto o
	}
	eM = co
	goto e2
bF:
	cq = 0
	i9 = m.G1
	if i9 == 2 {
		goto e3
	}
	x = h
	a8 = w
e4:
	jg = m.G1
	if jg == 2 {
		goto e5
	}
	eO = cq
e6:
	jn = m.G1
	if jn == 0 {
		goto e7
	}
	a9 = cq
	eP = cq
e8:
	jp = m.G1
	if jp == 0 {
		goto e9
	}
	ct = a8
fa:
	jt = m.G1
	eS = 0
	if base.B2i32(jt == eS)|base.B2i32(eO == eS) != 0 {
		goto fb
	}
fc:
	jv = m.G1
	if jv == 0 {
		goto fd
	}
	eT = ct
fe:
	jw = m.G1
	if jw == 0 {
		goto ff
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jH = m.G1
	if jH == 1 {
		n = aA
		o = cp
		p = w
		q = z
		r = k
		s = u
		t = 14
		goto c
	}
	cv = cu
	goto bG
e3:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 8
	jd = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(eN)))
	jf = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	x = je
	a8 = jf
	goto e4
fg:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = 0
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = x
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = ct
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 8
	cu = 0
	goto t
e5:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	eO = jm
	goto e6
e7:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	a9 = jo
	eP = base.B2i32(a8 == 3082)
	goto e8
e9:
	if eP|a9&255 == 0 {
		eT = a8
		goto fe
	}
	jq = base.B2i32(a9&255 == 0)
	if a9&255 == 0 {
		cs = jq
		goto aa
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)+220))
	if eQ != 0 {
		cs = eQ
		goto aa
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(x)+320)) = ba
	*(*uint8)(unsafe.Add(a, uint32(x)+83)) = uint8(ba)
	jr = *(*int32)(unsafe.Add(a, uint32(x)+328))
	eR = jr - 1
	*(*int32)(unsafe.Add(a, uint32(x)+328)) = eR
	if eR == ba {
		goto fh
	}
	cr = ba
fi:
	*(*uint16)(unsafe.Add(a, uint32(x)+332)) = uint16(cr)
	cs = cr
aa:
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = 7
	ct = cs
	goto fa
fh:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(x)+334)))
	cr = js
	goto fi
fb:
	m.StepsLeft = b - 1
	Fn1651(m, x, 7)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		goto fg
	}
	goto fc
fd:
	cu = 7
	goto t
ff:
	jx = *(*int32)(unsafe.Add(a, uint32(x)+72))
	cu = eT & jx
	goto t
bH:
	cC = cx
	goto bI
bJ:
	eV = 1
	m.StepsLeft = b - 1
	Fn1656(m, h, eV, 16823629, 0)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == eV {
		n = cw
		o = cC
		p = cy
		q = cz
		r = cA
		s = cB
		t = 15
		goto c
	}
	goto bK
bL:
	m.G0 = g + 352
	m.StepsLeft = b
	return bb
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, eK, eL, eM, eN, eO, bT, eP, eQ, eR, bU, o, p, eS, eT, eU int32
	var eV, eW, eX, eY, q, eZ, bV, e0, e1, de, r, df, dg, bW, e2, dh int32
	var e3, e4, e5, e6, e7, e8, e9, d, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, s, av, di, bX, B, c int32
	var Y, C, h, bY, dj, Z, t, aw, aa, ab, ac, ad, fs, ft, fu, fv int32
	var fw, fx, fy, u, fz, fA, dk, aS, k, fB, aT, fC, dl, fD, fE, aU int32
	var fF, aV, ax, fG, dm, fH, bZ, aW, fI, dn, do, fJ, dp, dq, dr, l int32
	var ae, b0, fK, ay, af, b1, aX, aY, ds, b2, dt, fL, du, dv, dw, dx int32
	var aZ, az, b3, a0, b4, b5, dy, fM, dz, b6, b7, dA, fN, dB, b8, b9 int32
	var ca, cb, cc, cd, ce, a1, a2, a3, a4, a5, a6, aA, a7, a8, fO, cf int32
	var fP, fQ, ag, aB, ah, aC, ai, aj, aD, i, ak, fR, cg, dC, a9, ch int32
	var ci, fS, dD, dE, v, D, dF, dG, al, cj, E, ck, am, an, ba, w int32
	var x, y, fT, cl, fU, dH, cm, bb, aE, bc, fV, bd, cn, dI, dJ, dK int32
	var fW, co, j, be, z, fX, dL, dM, dN, bf, cp, fY, cq, fZ, f0, dO int32
	var f1, bg, dP, dQ, dR, dS, bh, dT, f2, f3, dU, f4, f5, f6, f7, bi int32
	var bj, bk, bl, bm, f8, f9, ga, dV, n, aF, aG, aH, aI, aJ, aK, gb int32
	var gc, dW, gd, dX, dY, dZ, d0, d1, d2, d3, cr, A, aL, F, ao, G int32
	var ap, aq, ar, as, at, ge, cs, d4, d5, d6, d7, d8, aM, aN, aO, aP int32
	var gf, d9, bn, gg, gh, gi, au, gj, ct, ea, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, gk, cG, gl, eb, bo, aQ, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, gm, gn, gp, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, gq, eq, bB, aR, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, gr, cH, gs, er, cI, bO, cJ int32
	var bP, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, gt, cV, gu, gv int32
	var gw, gx, gy, es, gz, gA, g, bQ, gB, gC, gD, gE, gF, gG, gH, et int32
	var gI, gJ, bR, eu, gK, gL, ev, bS, gM, ew, gN, cW, cX, cY, gO, ex int32
	var gP, gQ, ey, gR, gS, gT, gU, gV, gW, gX, gY, ez, gZ, g0, g1, cZ int32
	var g2, eA, c0, g3, g4, c1, c2, c3, c4, c5, g5, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, g6, g7, g8, g9, ha int32
	var hb, e, hc, hd, he, eB, c6, c7, eC, eD, eE, hf, eF, eG, eH, eI int32
	var hg, eJ, c8, hh, hi, hj, c9, da, db, dc, hk, hl, hm, hn, ho, hp int32
	var dd, hq, hr, hs int32
	f = 0
	eK = m.G1
	if eK == 2 {
		goto p
	}
	bU = l0
	o = l1
	p = l2
q:
	eS = m.G1
	if eS == 2 {
		goto r
	}
	q = f
s:
	eZ = m.G1
	if eZ != 0 {
		goto t
	}
	bV = base.B2i32(l3 < bU)
u:
	e0 = m.G1
	e1 = m.G1
	if e1 != 0 {
		goto v
	}
	if bV != 0 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, _consts[23]))
	r = de
	df = base.B2i32(de == 0)
w:
	if df != 0 {
		goto x
	}
	dg = 1
y:
	bW = 0
	e2 = m.G1
	if base.B2i32(e2 == bW)|base.B2i32(q == bW) != 0 {
		goto z
	}
	dh = bW
A:
	if dh != 0 {
		goto B
	}
C:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
	eF = r
	eG = o
	eH = p
	eI = q
E:
	hg = m.G1
	if hg == 0 {
		goto F
	}
	c8 = eF
G:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(eI == 2) != 0 {
		goto H
	}
d:
	hj = m.G1
	if hj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bT)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = eP
	o = eQ
	p = eR
	goto q
e:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = dc
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = db
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	m.StepsLeft = b
	return 0
r:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	q = eY
	goto s
t:
	bV = bU
	goto u
v:
	r = bV
	df = l3
	goto w
x:
	dg = e0
	goto y
z:
	dh = dg
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		c9 = r
		da = o
		db = p
		dc = 0
		goto e
	}
	goto C
D:
	e5 = m.G1
	if e5 == 2 {
		goto J
	}
	s = 0
	av = f
	di = f
	bX = f
	B = f
	c = o
	Y = f
	C = f
	h = p
	bY = f
	dj = f
	Z = f
	t = f
	aw = f
	aa = f
	ab = f
	ac = f
	ad = f
K:
	fs = m.G1
	if fs == 2 {
		goto L
	}
	u = f
M:
	fz = m.G1
	if fz == 0 {
		goto N
	}
	aS = di
	k = dj
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	aT = bX
Q:
	fC = m.G1
	dl = 0
	if base.B2i32(fC == dl)|base.B2i32(u == dl) != 0 {
		goto R
	}
S:
	fE = m.G1
	if fE == 0 {
		c1 = r
		c2 = o
		c3 = p
		c4 = aT
		c5 = q
		goto h
	}
	aU = aT
T:
	fF = m.G1
	if fF == 0 {
		goto U
	}
	aV = aS
	ax = bY
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	a1 = av
	a2 = aV
	a3 = aU
	a4 = B
	a5 = Y
	a6 = C
	aA = h
	a7 = ax
	a8 = Z
X:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(u == 1) != 0 {
		goto Y
	}
Z:
	fQ = m.G1
	if fQ == 0 {
		cI = s
		bO = a1
		cJ = a2
		bP = a3
		cK = a4
		cL = a5
		cM = a6
		cN = aA
		cO = a7
		cP = a8
		cQ = t
		cR = aa
		cS = ab
		cT = ac
		cU = ad
		goto i
	}
	ag = a1
	aB = a2
	ah = a3
	aC = a4
	ai = a5
	aj = a6
	aD = aA
	i = a7
	ak = a8
b:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	a9 = aB
	ch = aC
	ci = aD
ab:
	fS = m.G1
	if fS == 0 {
		goto ac
	}
	dD = ah
	dE = ai
	v = ak
ad:
	D = s
	dF = ag
	dG = a9
	al = dD
	cj = ch
	E = dE
	ck = aj
	am = ci
	an = t
	ba = aa
	w = ab
	x = ac
	y = ad
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = m.G1
	if fT == 0 {
		goto af
	}
	cm = dF
	bb = dG
	aE = cj
	bc = ck
ag:
	fV = m.G1
	if fV == 0 {
		goto ah
	}
	co = cm
	j = aE
	be = bc
	z = ba
ai:
	fX = m.G1
	if fX == 0 {
		goto aj
	}
	bf = co
	cp = be
ak:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(u == 2) != 0 {
		goto al
	}
	dO = cp
am:
	f1 = m.G1
	if f1 == 0 {
		goto an
	}
	dQ = dO
	dR = w
ao:
	dS = bf
	bh = dQ
	dT = dR
ap:
	f2 = m.G1
	if f2 == 0 {
		goto aq
	}
	bi = dS
	bj = j
	bk = dT
	bl = x
	bm = y
ar:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(u == 3) != 0 {
		goto as
	}
	dV = bi
at:
	n = dV
	aF = bj
	aG = bh
	aH = z
	aI = bk
	aJ = bl
	aK = bm
c:
	gb = m.G1
	if gb == 0 {
		goto au
	}
	dZ = D
	d0 = n
	d1 = aF
	d2 = am
	d3 = an
av:
	cr = dZ
	A = d0
	aL = bb
	F = d1
	ao = aG
	G = d2
	ap = d3
	aq = aH
	ar = aI
	as = aJ
	at = aK
aw:
	ge = m.G1
	if ge == 0 {
		goto ax
	}
	aM = cr
	aN = aL
	aO = al
	aP = E
ay:
	gf = m.G1
	if gf == 0 {
		goto az
	}
	bn = A
aA:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(u == 4) != 0 {
		goto aB
	}
aC:
	gi = m.G1
	if gi == 0 {
		bB = aM
		aR = bn
		bC = aN
		bD = aO
		bE = F
		bF = aP
		bG = ao
		bH = G
		bI = v
		bJ = ap
		bK = aq
		bL = ar
		bM = as
		bN = at
		goto j
	}
	au = bn
k:
	gj = m.G1
	if gj == 0 {
		goto aD
	}
aE:
	ct = aM
	ea = au
	cu = aN
	cv = aO
	cw = F
	cx = aP
	cy = ao
	cz = G
	cA = v
	cB = ap
	cC = aq
	cD = ar
	cE = as
	cF = at
aF:
	gk = m.G1
	if gk == 0 {
		goto aG
	}
	eb = ea
aH:
	bo = ct
	aQ = eb
	bp = cu
	bq = cv
	br = cw
	bs = cx
	bt = cy
	bu = cz
	bv = cA
	bw = cB
	bx = cC
	by = cD
	bz = cE
	bA = cF
aI:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(u == 5) != 0 {
		goto aJ
	}
aK:
	gp = m.G1
	if gp == 0 {
		bB = bo
		aR = aQ
		bC = bp
		bD = bq
		bE = br
		bF = bs
		bG = bt
		bH = bu
		bI = bv
		bJ = bw
		bK = bx
		bL = by
		bM = bz
		bN = bA
		goto j
	}
	ec = bo
	ed = aQ
	ee = bp
	ef = bq
	eg = br
	eh = bs
	ei = bt
	ej = bu
	ek = bv
	el = bw
	em = bx
	en = by
	eo = bz
	ep = bA
aL:
	gq = m.G1
	if gq == 0 {
		goto aM
	}
	eq = ed
aN:
	bB = ec
	aR = eq
	bC = ee
	bD = ef
	bE = eg
	bF = eh
	bG = ei
	bH = ej
	bI = ek
	bJ = el
	bK = em
	bL = en
	bM = eo
	bN = ep
j:
	gr = m.G1
	if gr == 0 {
		goto aO
	}
	er = bD
aP:
	cI = bB
	bO = aR
	cJ = bC
	bP = er
	cK = bE
	cL = bF
	cM = bG
	cN = bH
	cO = i
	cP = bI
	cQ = bJ
	cR = bK
	cS = bL
	cT = bM
	cU = bN
i:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(u == 6) != 0 {
		goto aQ
	}
	eA = bP
aR:
	c0 = eA
aS:
	g3 = m.G1
	if g3 == 0 {
		goto aT
	}
aU:
	c1 = r
	c2 = o
	c3 = p
	c4 = c0
	c5 = q
h:
	g5 = m.G1
	if g5 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eE = 1
	hf = m.G1
	if hf == eE {
		c9 = eB
		da = c6
		db = c7
		dc = eE
		goto e
	}
	eF = eD
	eG = c6
	eH = c7
	eI = eC
	goto E
J:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 72
	e9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+64))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+68))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = fr
	av = fd
	di = fe
	bX = ff
	B = fg
	c = fa
	Y = fh
	C = fi
	h = fq
	bY = fj
	dj = fk
	Z = fl
	t = fc
	aw = fb
	aa = fm
	ab = fn
	ac = fo
	ad = fp
	goto K
a:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = X
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = W
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 72
	eB = r
	c6 = o
	c7 = p
	eC = q
	eD = 0
	goto l
L:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	u = fy
	goto M
N:
	fA = m.G0
	dk = fA - 32
	m.G0 = dk
	if s != 0 {
		goto aW
	}
aX:
	if t != 0 {
		goto aY
	}
aZ:
	aS = base.B2i32(4294967290 < uint32(aw-4))
	k = dk
	goto O
aW:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	goto aZ
P:
	if aS != 0 {
		aU = bX
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 195229
	*(*int32)(unsafe.Add(a, uint32(k))) = 16870143
	aT = 21
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16911088, k)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		H = s
		I = av
		J = aS
		K = aT
		L = B
		N = Y
		O = C
		P = h
		Q = bY
		R = Z
		S = t
		T = aa
		U = ab
		V = ac
		W = ad
		X = 0
		goto a
	}
	goto S
U:
	aV = base.B2i32(h == 0)
	ax = 12
	goto V
W:
	if aV != 0 {
		ag = av
		aB = aV
		ah = aU
		aC = B
		ai = Y
		aj = C
		aD = h
		i = ax
		ak = Z
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	fH = base.B2i32(dm == 0)
	if dm == 0 {
		ag = av
		aB = fH
		ah = aU
		aC = B
		ai = Y
		aj = C
		aD = h
		i = ax
		ak = Z
		goto b
	}
	bZ = 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fI = base.B2i32(aW <= 0)
	if aW <= 0 {
		b8 = fI
		b9 = aW
		ca = B
		cb = Y
		cc = C
		cd = ax
		ce = Z
		goto f
	}
	dn = aW - 1
	do = dn << 4
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = B
	dq = do
	dr = C
	l = dn
	ae = do + fJ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	fK = base.B2i32(b0 == 0)
	if b0 == 0 {
		dv = fK
		dw = dp
		dx = dq
		aZ = dr
		goto m
	}
	ay = b0
	af = h
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aY = base.B2i32(b1 != aX)
	if aY == 0 {
		goto a2
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[15]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[15]))))
	fL = base.B2i32(b2 != dt)
	if b2 != dt {
		dv = fL
		dw = b2
		dx = af
		aZ = aY
		goto m
	}
a3:
	du = 1
	ay = ay + du
	af = af + du
	goto a1
f:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	a1 = bZ
	a2 = b8
	a3 = b9
	a4 = ca
	a5 = cb
	a6 = cc
	aA = k + 16
	a7 = cd
	a8 = ce
	goto X
a4:
	b8 = dz
	b9 = fN
	ca = b6
	cb = b7
	cc = aZ
	cd = dB
	ce = dA
	goto f
m:
	if l != 0 {
		dz = dv
		b6 = dw
		b7 = dx
		goto n
	}
	az = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(az+h))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[24]))))
	b4 = base.B2i32(b3 != a0)
	if b4 == 0 {
		goto a6
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[15]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[15]))))
	fM = base.B2i32(b5 != dy)
	if b5 != dy {
		dz = fM
		b6 = b4
		b7 = b5
		goto n
	}
a7:
	az = az + 1
	goto a5
a2:
	if b1 != 0 {
		goto a3
	}
	ds = base.B2i32(l < 0)
	if l < 0 {
		b8 = ds
		b9 = ay
		ca = aX
		cb = af
		cc = aY
		cd = l
		ce = ae
		goto f
	}
	ag = bZ
	aB = ds
	ah = ay
	aC = aX
	ai = af
	aj = aY
	aD = h
	i = l
	ak = ae
	goto b
n:
	dA = ae - 16
	fN = base.B2i32(0 < l)
	dB = l - 1
	if 0 < l {
		dp = b6
		dq = b7
		dr = aZ
		l = dB
		ae = dA
		goto a0
	}
	goto a4
a6:
	if a0 != 0 {
		goto a7
	}
	ag = bZ
	aB = b3
	ah = az
	aC = b4
	ai = a0
	aj = aZ
	aD = h
	i = 0
	ak = ae
	goto b
Y:
	cf = 1
	m.StepsLeft = b - 1
	Fn1656(m, c, cf, 16816762, aA)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == cf {
		H = s
		I = a1
		J = a2
		K = a3
		L = a4
		N = a5
		O = a6
		P = aA
		Q = a7
		R = a8
		S = t
		T = aa
		U = ab
		V = ac
		W = ad
		X = cf
		goto a
	}
	goto Z
aa:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = cg
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = base.B2i32(cg < dC)
	ch = dC
	ci = cg
	goto ab
ac:
	if a9 != 0 {
		dD = 0
		dE = 4
		v = base.B2i32(i == 12)
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	ct = s
	ea = ag
	cu = a9
	cv = ah
	cw = ch
	cx = ai
	cy = aj
	cz = ci
	cA = ak
	cB = t
	cC = aa
	cD = ab
	cE = ac
	cF = ad
	goto aF
af:
	if v != 0 {
		goto a8
	}
	if al != i {
		cr = D
		A = 0
		aL = D
		F = cj
		ao = ck
		G = am
		ap = an
		aq = ba
		ar = w
		as = x
		at = y
		goto aw
	}
a8:
	cl = 0
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(E+fU)))
	cm = cl
	bb = cl
	aE = dH
	bc = base.B2i32(dH == cl)
	goto ag
ah:
	if bc != 0 {
		n = cm
		aF = aE
		aG = bc
		aH = ba
		aI = w
		aJ = x
		aK = y
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cn
	dI = 6
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+20)))
	if dJ != 0 {
		n = dI
		aF = dJ
		aG = bd
		aH = cn
		aI = w
		aJ = x
		aK = y
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bd)))
	fW = *(*int32)(unsafe.Add(a, uint32(dK)+232))
	co = dI
	j = dK
	be = fW
	z = cn
	goto ai
aj:
	if be != 0 {
		dS = co
		bh = be
		dT = w
		goto ap
	}
	dL = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	dN = base.B2i32(dM != 5)
	if dM != 5 {
		n = dL
		aF = j
		aG = dN
		aH = z
		aI = w
		aJ = x
		aK = y
		goto c
	}
	bf = dL
	cp = dN
	goto ak
al:
	cq = 0
	m.StepsLeft = b - 1
	fZ = Fn1636(m, z, 16786599, cq, cq, cq)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		H = D
		I = bf
		J = bb
		K = al
		L = j
		N = E
		O = cp
		P = am
		Q = i
		R = v
		S = an
		T = z
		U = w
		V = x
		W = y
		X = 2
		goto a
	}
	dO = fZ
	goto am
an:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+232))
	dP = base.B2i32(bg == 0)
	if bg == 0 {
		n = bf
		aF = j
		aG = bg
		aH = z
		aI = dP
		aJ = x
		aK = y
		goto c
	}
	dQ = bg
	dR = dP
	goto ao
aq:
	if aw <= 0 {
		goto a9
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+192))
	dU = f3
ba:
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	f6 = *(*int32)(unsafe.Add(a, uint32(j)+168))
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+224))
	bi = dU
	bj = f7
	bk = f4
	bl = f5
	bm = f6
	goto ar
a9:
	dU = 0
	goto ba
as:
	m.StepsLeft = b - 1
	f9 = Fn1819(m, bh, z, aw, bi, bk, bl, bm, bj, D, an)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		H = D
		I = bi
		J = bb
		K = al
		L = bj
		N = E
		O = bh
		P = am
		Q = i
		R = v
		S = an
		T = z
		U = bk
		V = bl
		W = bm
		X = 3
		goto a
	}
	dV = f9
	goto at
au:
	gc = base.B2i32(n == 5)
	if n == 5 {
		goto bb
	}
	dW = am
bc:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = 0
	if n == 5 {
		goto bd
	}
	dY = n
be:
	dZ = gc
	d0 = dY
	d1 = gd
	d2 = dW
	d3 = dX
	goto av
bb:
	dW = 1
	goto bc
bd:
	dY = dX
	goto be
ax:
	cs = al + 1
	if cs < F {
		goto bf
	}
	d6 = cr
	d7 = aL
	d8 = E
bg:
	aM = d6
	aN = d7
	aO = cs
	aP = d8
	goto ay
bf:
	d4 = E + 16
	d5 = base.B2i32(A == 0)
	if A == 0 {
		D = aL
		dF = A
		dG = d5
		al = cs
		cj = F
		E = d4
		ck = ao
		am = G
		an = ap
		ba = aq
		w = ar
		x = as
		y = at
		goto ae
	}
	d6 = aL
	d7 = d5
	d8 = d4
	goto bg
az:
	if A != 0 {
		au = A
		goto k
	}
	if G == 0 {
		au = A
		goto k
	}
	d9 = 5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d9
	bn = d9
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1651(m, c, 5)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		H = aM
		I = bn
		J = aN
		K = aO
		L = F
		N = aP
		O = ao
		P = G
		Q = i
		R = v
		S = ap
		T = aq
		U = ar
		V = as
		W = at
		X = 4
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = au
	if au != 0 {
		bo = aM
		aQ = au
		bp = aN
		bq = aO
		br = F
		bs = aP
		bt = ao
		bu = G
		bv = v
		bw = ap
		bx = aq
		by = ar
		bz = as
		bA = at
		goto aI
	}
	goto aE
aG:
	cG = 0
	gl = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if gl == cG {
		ec = ct
		ed = cG
		ee = cu
		ef = cv
		eg = cw
		eh = cx
		ei = cy
		ej = cz
		ek = cA
		el = cB
		em = cC
		en = cD
		eo = cE
		ep = cF
		goto aL
	}
	eb = cG
	goto aH
aJ:
	m.StepsLeft = b - 1
	Fn1651(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		H = bo
		I = aQ
		J = bp
		K = bq
		L = br
		N = bs
		O = bt
		P = bu
		Q = i
		R = bv
		S = bw
		T = bx
		U = by
		V = bz
		W = bA
		X = 5
		goto a
	}
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	eq = 0
	goto aN
aO:
	if aR != 0 {
		cI = bB
		bO = aR
		cJ = bC
		bP = bD
		cK = bE
		cL = bF
		cM = bG
		cN = bH
		cO = i
		cP = bI
		cQ = bJ
		cR = bK
		cS = bL
		cT = bM
		cU = bN
		goto i
	}
	cH = 0
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if gs == cH {
		c0 = cH
		goto aS
	}
	er = cH
	goto aP
aQ:
	cV = 0
	gu = m.G1
	if gu == 2 {
		goto bh
	}
	g = c
	bQ = bO
bi:
	gB = m.G1
	if gB == 2 {
		goto bj
	}
	et = cV
bk:
	gI = m.G1
	if gI == 0 {
		goto bl
	}
	bR = cV
	eu = cV
bm:
	gK = m.G1
	if gK == 0 {
		goto bn
	}
	cY = bQ
bo:
	gO = m.G1
	ex = 0
	if base.B2i32(gO == ex)|base.B2i32(et == ex) != 0 {
		goto bp
	}
bq:
	gQ = m.G1
	if gQ == 0 {
		goto br
	}
	ey = cY
bs:
	gR = m.G1
	if gR == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g2 = m.G1
	if g2 == 1 {
		H = cI
		I = bO
		J = cJ
		K = bP
		L = cK
		N = cL
		O = cM
		P = cN
		Q = cO
		R = cP
		S = cQ
		T = cR
		U = cS
		V = cT
		W = cU
		X = 6
		goto a
	}
	eA = cZ
	goto aR
bh:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 8
	gy = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(es)))
	gA = *(*int32)(unsafe.Add(a, uint32(es)+4))
	g = gz
	bQ = gA
	goto bi
bu:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = g
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = cY
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 8
	cZ = 0
	goto g
bj:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	et = gH
	goto bk
bl:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	bR = gJ
	eu = base.B2i32(bQ == 3082)
	goto bm
bn:
	if eu|bR&255 == 0 {
		ey = bQ
		goto bs
	}
	gL = base.B2i32(bR&255 == 0)
	if bR&255 == 0 {
		cX = gL
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if ev != 0 {
		cX = ev
		goto o
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = bS
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(bS)
	gM = *(*int32)(unsafe.Add(a, uint32(g)+328))
	ew = gM - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = ew
	if ew == bS {
		goto bv
	}
	cW = bS
bw:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(cW)
	cX = cW
o:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 7
	cY = cX
	goto bo
bv:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	cW = gN
	goto bw
bp:
	m.StepsLeft = b - 1
	Fn1651(m, g, 7)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto bu
	}
	goto bq
br:
	cZ = 7
	goto g
bt:
	gS = *(*int32)(unsafe.Add(a, uint32(g)+72))
	cZ = ey & gS
	goto g
aT:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if g4 != 0 {
		c1 = r
		c2 = o
		c3 = p
		c4 = c0
		c5 = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	goto aU
aV:
	m.G0 = k + 32
	eB = c1
	c6 = c2
	c7 = c3
	eC = c5
	eD = c4
	goto l
F:
	eJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if eJ == 0 {
		goto d
	}
	c8 = eJ
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[c8].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		c9 = c8
		da = eG
		db = eH
		dc = 2
		goto e
	}
	goto d
I:
	m.StepsLeft = b
	return 0
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cb, cc, cd, ce, cf, i, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, d, f, ac, g, S, ad, bg, bh, C, aO, bi int32
	var aP, aQ, D, cu, cv, cw, cx, cy, cz, cA, l, cB, cC, bj, cD, cE int32
	var ae, e, j, cF, bk, cG, bl, bm, aR, cH, bn, cI, cJ, af, cK, cL int32
	var bo, bp, c, cM, cN, bq, br, bs, ag, ah, ai, h, cO, cP, aj, z int32
	var cQ, aS, cR, cS, cT, bt, bu, aT, aU, cU, aV, cV, aW, ak, cW, al int32
	var cX, bv, T, aX, cY, cZ, c0, bw, bx, c1, by, c2, am, an, c3, ao int32
	var c4, c5, c6, aY, c7, ap, bz, c8, aZ, bA, N, bB, aq, a0, c9, ar int32
	var da, db, dc, dd, bC, bD, as, at, A, n, de, df, bE, au, av, dg int32
	var dh, U, aw, di, a1, dj, dk, dl, bF, bG, a2, a3, dm, bH, dn, a4 int32
	var F, do, V, dp, dq, W, dr, ds, dt, X, du, dv, bI, dw, O, bJ int32
	var bK, dx, dy, dz, a5, dA, a6, dB, dC, P, bL, bM, ax, G, H, dD int32
	var dE, bN, ay, az, dF, dG, aA, Y, dH, dI, dJ, dK, bO, bP, a7, dL int32
	var bQ, dM, a8, dN, I, dO, bR, aB, dP, dQ, dR, Q, dS, bS, dT, aC int32
	var Z, dU, bT, dV, dW, dX, a9, dY, aD, dZ, bU, R, bV, bW, bX, aE int32
	var aa, aF, aG, d0, d1, bY, d2, aH, bZ, b0, d3, ba, d4, d5, d6, d7 int32
	var d8, J, d9, ea, eb, ec, ed, ee, ef, E, aI, aJ, aK, aL, bb, b1 int32
	var eg, eh, ei, ej, ek, el, em, b2, en, eo, b3, ep, aM, b4, b5, eq int32
	var b6, er, es, bc, et, aN, eu, ev, K, bd, be, ew, ex, ey, ez, b7 int32
	var eA, eB, eC, eD, eE, eF, eG, L, eH, eI, eJ, b8, eK, b9, eL, bf int32
	var eM, eN, ab, eO, ca, eP, eQ, o, p, q, r, s, t, u, v, w int32
	var x, y, eR, eS, eT, eU, eV, eW, k, eX, eY, eZ int32
	B = 0
	cb = m.G1
	if cb == 2 {
		goto k
	}
	d = l0
	f = l1
	ac = l2
	g = l3
	S = l4
	ad = B
	bg = B
	bh = B
	C = B
	aO = B
	bi = B
	aP = B
	aQ = B
	D = B
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	l = B
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	ae = bg
	e = bh
	j = bi
p:
	cF = m.G1
	if cF == 0 {
		goto q
	}
	aR = ae
r:
	cH = m.G1
	bn = 0
	if base.B2i32(cH == bn)|base.B2i32(l == bn) != 0 {
		goto s
	}
	af = aR
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	bo = ad
v:
	bp = bo
	c = af
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	ag = bp
	ah = aO
	ai = aP
	h = aQ
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	aj = ag
	z = ai
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	aT = aj
	aU = ah
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
E:
	aW = aT
	ak = aU
f:
	cW = m.G1
	if cW != 0 {
		goto F
	}
	al = base.B2i32(g == 0)
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	T = al
	aX = ak
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	bw = T
	bx = aX
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	am = bw
	an = bx
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	ao = an
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aY = am
S:
	c7 = m.G1
	if c7 == 0 {
		as = aY
		at = C
		A = ao
		n = z
		goto b
	}
	ap = aY
	bz = ao
T:
	c8 = m.G1
	if c8 == 0 {
		goto U
	}
	bB = ap
	aq = bz
	a0 = z
V:
	c9 = m.G1
	if c9 == 0 {
		goto W
	}
	ar = bB
X:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 4) != 0 {
		goto Y
	}
Z:
	dc = m.G1
	if dc == 0 {
		goto aa
	}
	bC = aq
	bD = a0
ab:
	as = ar
	at = C
	A = bC
	n = bD
b:
	de = m.G1
	if de == 0 {
		goto ac
	}
	au = as
	av = at
ad:
	dg = m.G1
	if dg == 0 {
		goto ae
	}
	U = au
	aw = av
af:
	di = m.G1
	if di == 0 {
		goto ag
	}
	a2 = aw
	a3 = D
ah:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 5) != 0 {
		goto ai
	}
aj:
	a4 = a2
	F = a3
g:
	do = m.G1
	if do != 0 {
		goto ak
	}
	V = base.B2i32(g == 0)
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
	W = U
an:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	dt = m.G1
	if dt == 0 {
		ax = W
		G = V
		H = F
		goto c
	}
	X = W
aq:
	du = m.G1
	dv = m.G1
	if dv != 0 {
		goto ar
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	O = bI
	bJ = base.B2i32(bI < dw)
as:
	if bJ != 0 {
		goto at
	}
	bK = 1
au:
	if bK != 0 {
		goto av
	}
	a6 = X
aw:
	dB = m.G1
	if dB == 0 {
		goto ax
	}
	bM = O
ay:
	ax = a6
	G = bM
	H = F
c:
	dD = m.G1
	if dD == 0 {
		goto az
	}
	ay = ax
	az = j
aA:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
	aA = ay
	Y = az
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	a7 = aA
aE:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(l == 8) != 0 {
		goto aF
	}
aG:
	a8 = a7
h:
	dN = m.G1
	if dN != 0 {
		goto aH
	}
	I = base.B2i32(g == 0)
aI:
	dO = m.G1
	if dO == 0 {
		goto aJ
	}
	aB = Y
aK:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(l == 9) != 0 {
		goto aL
	}
aM:
	dR = m.G1
	if dR == 0 {
		aE = d
		aa = g
		aF = I
		aG = aB
		goto d
	}
	Q = aB
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	aC = d
	Z = g
aP:
	dU = m.G1
	if Z != 0 {
		goto aQ
	}
	bT = 1
aR:
	if bT != 0 {
		goto aS
	}
	aD = aC
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	bW = aD
	bX = Z
aV:
	aE = bW
	aa = bX
	aF = I
	aG = Q
d:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto aW
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aH = bY
	bZ = base.B2i32(bY < d2)
aX:
	if bZ != 0 {
		goto aY
	}
	b0 = 1
aZ:
	if b0 != 0 {
		goto a0
	}
	bf = aH
a1:
	eM = m.G1
	if eM == 0 {
		goto a2
	}
i:
	eO = m.G1
	if eO == 0 {
		goto a3
	}
e:
	eQ = m.G1
	if eQ == 0 {
		goto a4
	}
a5:
	m.StepsLeft = b
	return
k:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 56
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+32))
	co = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = cg
	f = ct
	ac = ch
	g = ci
	S = cj
	ad = ck
	bg = cl
	bh = cm
	C = cn
	aO = co
	bi = cp
	aP = cq
	aQ = cr
	D = cs
	goto l
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = y
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = x
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 56
	m.StepsLeft = b
	return
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	l = cA
	goto n
o:
	cC = m.G0
	bj = cC + -64
	m.G0 = bj
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = cE
	e = bj
	j = cD
	goto p
q:
	if ae != 0 {
		bp = ad
		c = ae
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bk == 0 {
		goto a6
	}
	bm = bk
a7:
	aR = bm
	goto r
a6:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	bl = cG | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(bl)
	bm = bl
	goto a7
s:
	m.StepsLeft = b - 1
	cI = Fn1764(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		o = d
		p = g
		q = ad
		r = aR
		s = C
		t = aO
		u = j
		v = aP
		w = aQ
		x = D
		y = 0
		goto a
	}
	af = cI
	goto t
u:
	cL = base.B2i32(af == 0)
	if af == 0 {
		goto e
	}
	bo = cL
	goto v
x:
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bq = cN + f<<4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	bs = Fn1771(m, j, 16946209, br)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(bs == 0)
	ah = br
	ai = bs
	h = bq
	goto y
z:
	if ag != 0 {
		bB = ag
		aq = ah
		a0 = ai
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aj = base.B2i32(f == 1)
	z = cP
	goto A
B:
	if aj != 0 {
		aW = aj
		ak = ah
		goto f
	}
	aS = f << 4
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aS+cS)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+9)))
	bu = base.B2i32(bt == 0)
	if bt == 0 {
		aW = bu
		ak = aS
		goto f
	}
	aT = bu
	aU = aS
	goto C
D:
	aV = 1
	m.StepsLeft = b - 1
	Fn2377(m, d, f, z, aV, 16946209)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aV {
		o = d
		p = g
		q = aT
		r = c
		s = C
		t = aU
		u = j
		v = z
		w = h
		x = D
		y = aV
		goto a
	}
	goto E
F:
	al = aW
	goto G
H:
	if al != 0 {
		bw = al
		bx = ak
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 16946209
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bv
	T = e + 48
	aX = bv
	goto I
J:
	m.StepsLeft = b - 1
	Fn2227(m, d, 16919786, T)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		o = d
		p = g
		q = T
		r = c
		s = C
		t = aX
		u = j
		v = z
		w = h
		x = D
		y = 2
		goto a
	}
	goto K
L:
	as = T
	at = C
	A = 0
	n = z
	goto b
N:
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	am = by
	an = base.B2i32(by < c2)
	goto O
P:
	if an != 0 {
		ap = am
		bz = an
		goto T
	}
	ao = 0
	goto Q
R:
	m.StepsLeft = b - 1
	c5 = Fn1777(m, c, 149, z, f, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		o = d
		p = g
		q = am
		r = c
		s = C
		t = ao
		u = j
		v = z
		w = h
		x = D
		y = 3
		goto a
	}
	aY = c5
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ap + 1
	aZ = 0
	bA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	N = bA + ap*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(N))) = 149
	as = N
	at = bA
	A = aZ
	n = z
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 16798520
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 16946209
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	ar = e + 32
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2227(m, d, 16959077, ar)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		o = d
		p = g
		q = ar
		r = c
		s = C
		t = aq
		u = j
		v = a0
		w = h
		x = D
		y = 4
		goto a
	}
	goto Z
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+184))
	bC = 16
	bD = dd
	goto ab
ac:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bE = Fn1771(m, j, 16944419, df)
	a = m.M
	b = m.StepsLeft
	au = bE
	av = base.B2i32(bE == 0)
	goto ad
ae:
	if av != 0 {
		ax = au
		G = av
		H = D
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)+20))
	U = dh
	aw = base.B2i32(f == 1)
	goto af
ag:
	if aw != 0 {
		a4 = aw
		F = D
		goto g
	}
	a1 = f << 4
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(a1+dk)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+9)))
	bG = base.B2i32(bF == 0)
	if bF == 0 {
		a4 = bG
		F = a1
		goto g
	}
	a2 = bG
	a3 = a1
	goto ah
ai:
	bH = 1
	m.StepsLeft = b - 1
	Fn2377(m, d, f, U, bH, 16944419)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bH {
		o = d
		p = g
		q = U
		r = c
		s = a2
		t = A
		u = j
		v = n
		w = h
		x = a3
		y = 5
		goto a
	}
	goto aj
ak:
	V = a4
	goto al
am:
	if V != 0 {
		X = U
		goto aq
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16944419
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dq
	W = e + 16
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2227(m, d, 16919786, W)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		o = d
		p = g
		q = W
		r = c
		s = V
		t = A
		u = j
		v = n
		w = h
		x = F
		y = 6
		goto a
	}
	goto ap
ar:
	O = V
	bJ = F
	goto as
at:
	bK = du
	goto au
av:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(l == 7) != 0 {
		goto a8
	}
	a5 = X
a9:
	dA = m.G1
	if dA == 0 {
		ax = a5
		G = O
		H = F
		goto c
	}
	a6 = a5
	goto aw
a8:
	m.StepsLeft = b - 1
	dy = Fn1777(m, c, 149, X, f, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		o = d
		p = g
		q = X
		r = c
		s = O
		t = A
		u = j
		v = n
		w = h
		x = F
		y = 7
		goto a
	}
	a5 = dy
	goto a9
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = O + 1
	dC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	P = dC + O*20
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(P))) = 149
	bM = P
	goto ay
az:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bN = Fn1771(m, j, 16944904, dE)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(bN == 0)
	az = bN
	goto aA
aB:
	if ay != 0 {
		aE = d
		aa = g
		aF = ay
		aG = az
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aA = base.B2i32(f == 1)
	Y = dG
	goto aC
aD:
	if aA != 0 {
		a8 = aA
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+f<<4)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+9)))
	bP = base.B2i32(bO == 0)
	if bO == 0 {
		a8 = bP
		goto h
	}
	a7 = bP
	goto aE
aF:
	bQ = 1
	m.StepsLeft = b - 1
	Fn2377(m, d, f, Y, bQ, 16944904)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bQ {
		o = d
		p = g
		q = a7
		r = c
		s = G
		t = A
		u = Y
		v = n
		w = h
		x = H
		y = 8
		goto a
	}
	goto aG
aH:
	I = a8
	goto aI
aJ:
	if I != 0 {
		Q = Y
		goto aN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16944904
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	aB = bR
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2227(m, d, 16919786, e)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = d
		p = g
		q = I
		r = c
		s = G
		t = A
		u = aB
		v = n
		w = h
		x = H
		y = 9
		goto a
	}
	goto aM
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aC = bS
	Z = base.B2i32(bS < dT)
	goto aP
aQ:
	bT = dU
	goto aR
aS:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(l == 10) != 0 {
		goto ba
	}
	a9 = aC
bb:
	dY = m.G1
	if dY == 0 {
		aE = a9
		aa = Z
		aF = I
		aG = Q
		goto d
	}
	aD = a9
	goto aT
ba:
	m.StepsLeft = b - 1
	dW = Fn1777(m, c, 149, Q, f, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		o = aC
		p = Z
		q = I
		r = c
		s = G
		t = A
		u = Q
		v = n
		w = h
		x = H
		y = 10
		goto a
	}
	a9 = dW
	goto bb
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aD + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	R = bU + aD*20
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = 149
	bW = R
	bX = bU
	goto aV
aW:
	aH = aE
	bZ = aa
	goto aX
aY:
	b0 = d0
	goto aZ
a0:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 11) != 0 {
		goto bc
	}
	b9 = aH
bd:
	eL = m.G1
	if eL == 0 {
		goto i
	}
	bf = b9
	goto a1
bc:
	ba = 0
	d4 = m.G1
	if d4 == 2 {
		goto be
	}
	E = c
	aI = 114
	aJ = ac
	aK = n
	aL = f
	bb = 3
	b1 = ba
bf:
	eg = m.G1
	if eg == 2 {
		goto bg
	}
	b2 = ba
bh:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto bi
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+112))
	aM = b3
	b4 = base.B2i32(b3 < ep)
bj:
	if b4 != 0 {
		goto bk
	}
	b5 = 1
bl:
	if b5 != 0 {
		goto bm
	}
	aN = aM
bn:
	eu = m.G1
	if eu == 0 {
		goto bo
	}
bp:
	be = aN
bq:
	ew = m.G1
	if ew == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		o = aH
		p = aa
		q = aF
		r = c
		s = G
		t = A
		u = aG
		v = n
		w = h
		x = H
		y = 11
		goto a
	}
	b9 = b8
	goto bd
be:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 28
	d8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(J)+24))
	E = d9
	aI = ea
	aJ = eb
	aK = ec
	aL = ed
	bb = ee
	b1 = ef
	goto bf
bs:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(L))) = E
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = aM
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 28
	b8 = 0
	goto j
bg:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	b2 = em
	goto bh
bi:
	aM = b1
	b4 = ba
	goto bj
bk:
	b5 = en
	goto bl
bm:
	eq = m.G1
	b6 = 0
	if base.B2i32(eq == b6)|base.B2i32(b2 == b6) != 0 {
		goto bt
	}
	bc = aM
bu:
	et = m.G1
	if et == 0 {
		be = bc
		goto bq
	}
	aN = bc
	goto bn
bt:
	m.StepsLeft = b - 1
	er = Fn1777(m, E, aI, aJ, aK, aL)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto bs
	}
	bc = er
	goto bu
bo:
	*(*int32)(unsafe.Add(a, uint32(E)+108)) = aN + 1
	ev = *(*int32)(unsafe.Add(a, uint32(E)+104))
	K = ev + aN*20
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(bd)
	goto bp
br:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+83)))
	if ey == 0 {
		goto bv
	}
bw:
	b8 = be
	goto j
bv:
	ez = *(*int32)(unsafe.Add(a, uint32(E)+104))
	b7 = ez + be*20
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = bb
	eA = 253
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(eA)
	goto bw
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bf + 1
	eN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ab = eN + bf*20
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = 64882
	goto i
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ca <= 0 {
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(eP+ca*20-18))) = uint16(A)
	goto e
a4:
	m.G0 = e - -64
	goto a5
}
func Fn2584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cB, cC, cD, cE, cF, u, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, v, bk, z, bl, bm, bn, ah, bo, bp, ai, cQ, cR, cS, cT, cU int32
	var cV, cW, d, cX, cY, bq, cZ, c0, aJ, br, F, aj, aK, e, L, A int32
	var c1, aL, bs, c2, c3, bt, aM, aN, aO, c4, bu, bv, c5, c6, bw, ak int32
	var s, c7, bx, G, al, c8, am, an, c9, by, bz, da, aP, aQ, aR, aS int32
	var db, aT, dc, dd, bA, ao, ap, f, de, aU, bB, N, aV, H, aq, df int32
	var T, bC, dg, dh, bD, aW, aX, di, bE, dj, dk, bF, w, g, dl, bG int32
	var I, ar, dm, aY, bH, dn, do, aZ, a0, dp, bI, dq, dr, bJ, h, as int32
	var ds, dt, bK, a1, r, du, dv, a2, dw, bL, dx, dy, dz, dA, dB, at int32
	var dC, dD, dE, dF, a3, a4, U, bM, dG, dH, dI, dJ, dK, dL, dM, bN int32
	var dN, dO, a5, a6, dP, bO, dQ, dR, bP, dS, dT, dU, dV, dW, dX, dY int32
	var au, dZ, d0, d1, bQ, d2, c, d3, bR, d4, bS, d5, d6, d7, d8, d9 int32
	var bT, ea, eb, O, a7, ec, ed, ee, ef, eg, eh, ei, a8, ej, ek, bU int32
	var el, V, bV, bW, em, bX, en, eo, ep, eq, er, a9, es, bY, et, t int32
	var ba, eu, ev, ew, ex, bZ, ey, b0, bb, ez, b1, eA, eB, b2, b3, W int32
	var eC, b4, b5, b6, b7, eD, eE, eF, eG, eH, eI, b8, eJ, eK, eL, eM int32
	var eN, eO, av, eP, b9, eQ, eR, x, eS, eT, X, eU, eV, eW, eX, eY int32
	var eZ, Y, e0, ca, e1, e2, e3, e4, e5, aw, e6, e7, ax, e8, e9, fa int32
	var bc, fb, fc, cb, fd, fe, cc, cd, ce, cf, bd, ff, fg, ay, fh, fi int32
	var B, Z, fj, fk, C, fl, fm, fn, be, fo, fp, aa, cg, fq, fr, fs int32
	var ab, ft, fu, az, aA, aB, aC, ch, ci, fv, cj, ck, cl, cm, fw, J int32
	var ac, aD, aE, fx, cn, fy, co, fz, fA, fB, fC, fD, cp, fE, P, fF int32
	var fG, fH, fI, fJ, fK, fL, cq, fM, fN, fO, cr, cs, bf, fP, ct, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, cu, fZ, f0, f1, f2, f3, f4, f5 int32
	var ad, ae, af, ag, f6, f7, f8, aF, f9, ga, cv, bg, bh, aG, E, aH int32
	var gb, gc, gd, aI, ge, gf, K, gg, cw, gh, gi, cx, gj, gk, gl, cy int32
	var Q, gm, R, S, bi, cz, gn, cA, gp, gq, gr, i, j, k, l, n int32
	var o, p, q, gs, gt, gu, gv, gw, gx, y, gy, gz, gA int32
	var gB, bj int64
	_, _ = fc, fd
	D = 0
	cB = m.G1
	if cB == 2 {
		goto q
	}
	v = l0
	bk = l1
	z = l2
	bl = D
	bm = D
	bn = D
	ah = D
	bo = D
	bp = D
	ai = D
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	d = D
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	F = bk
	aj = bl
	aK = bm
	e = bn
	L = bo
	A = bp
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	aN = aj
	aO = aK
x:
	c4 = m.G1
	bu = 0
	if base.B2i32(c4 == bu)|base.B2i32(d == bu) != 0 {
		goto y
	}
	bw = aO
z:
	ak = aN
	s = bw
e:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	G = F
	al = ak
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	aR = al
	aS = ah
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	bA = L
F:
	ao = aR
	ap = aS
	f = bA
f:
	de = m.G1
	if de == 0 {
		goto G
	}
	N = G
	aV = ao
	H = ap
	aq = ai
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	aW = aV
	aX = aq
J:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	bF = aW
L:
	w = bF
	g = aX
g:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	I = z
	ar = H
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	a0 = ar
P:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bJ = N
R:
	h = bJ
	as = a0
h:
	ds = m.G1
	if ds == 0 {
		goto S
	}
	a1 = I
	r = as
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	a2 = a1
V:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	c = a2
X:
	d3 = m.G1
	if c != 0 {
		goto Y
	}
	bR = 1
Z:
	if bR != 0 {
		goto aa
	}
ab:
	eO = m.G1
	if eO != 0 {
		goto ac
	}
	av = A + 12
ad:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	x = av
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	X = w
ah:
	eU = m.G1
	if eU == 0 {
		goto ai
	}
	Y = X
aj:
	e0 = m.G1
	if Y != 0 {
		goto ak
	}
	ca = 1
al:
	if ca != 0 {
		goto am
	}
an:
	e4 = m.G1
	if e4 == 0 {
		goto ao
	}
	aw = Y
ap:
	e6 = m.G1
	if e6 == 0 {
		goto aq
	}
	ax = aw
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	bc = ax
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	cd = bc
	ce = f
av:
	cf = cd
	bd = ce
aw:
	ff = m.G1
	if ff == 0 {
		goto ax
	}
	ay = cf
ay:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
aA:
	B = ay
	Z = bd
i:
	fj = m.G1
	if fj == 0 {
		goto aB
	}
	C = Z
aC:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
	be = c
aE:
	fo = m.G1
	fp = m.G1
	if fp != 0 {
		goto aF
	}
	aa = base.B2i32(be != 100)
aG:
	if aa != 0 {
		goto aH
	}
	cg = 1
aI:
	if cg == 0 {
		ad = h
		ae = aa
		af = B
		ag = x
		goto j
	}
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	ab = aa
aK:
	ft = m.G1
	if ft == 0 {
		goto aL
	}
	J = h
	ac = ab
	aD = B
	aE = x
aM:
	fx = m.G1
	if ac != 0 {
		goto aN
	}
	cn = 1
aO:
	if cn != 0 {
		goto aP
	}
aQ:
	f4 = m.G1
	if f4 == 0 {
		goto aR
	}
aS:
	ad = J
	ae = ac
	af = aD
	ag = aE
j:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
	aF = ag
aU:
	f9 = m.G1
	if f9 == 0 {
		goto aV
	}
	cv = ad
aW:
	bg = cv
	bh = ae
	aG = af
	E = aF
	aH = C
aX:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	aI = bg
aZ:
	ge = m.G1
	if ge == 0 {
		goto a0
	}
	K = bh
a1:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	cx = aI
a3:
	gj = m.G1
	if gj == 0 {
		goto a4
	}
	bi = cx
	cz = K
a5:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 16) != 0 {
		goto a6
	}
k:
	gq = m.G1
	if gq == 0 {
		goto a7
	}
b:
	gr = m.G1
	if gr == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 40
	cF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = cG
	bk = cP
	z = cH
	bl = cI
	bm = cJ
	bn = cK
	ah = cL
	bo = cM
	bp = cN
	ai = cO
	goto r
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = q
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 40
	m.StepsLeft = b
	return
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	d = cW
	goto t
u:
	cY = m.G0
	bq = cY - 16
	m.G0 = bq
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	aJ = 0
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	F = br
	aj = base.B2i32(br == aJ)
	aK = aJ
	e = c0
	L = aJ
	A = bq
	goto v
w:
	if aj != 0 {
		ak = aj
		s = aK
		goto e
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	bs = 514
	if aL&bs != bs {
		goto ba
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	if c2 == 1 {
		c3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
		ak = aL
		s = c3
		goto e
	}
ba:
	bt = 0
	aM = aL & 1
	if aM != 0 {
		ak = aM
		s = bt
		goto e
	}
	aN = aM
	aO = bt
	goto x
y:
	bv = 1
	m.StepsLeft = b - 1
	c5 = Fn1596(m, F, bv)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == bv {
		i = F
		j = z
		k = aN
		l = aO
		n = ah
		o = L
		p = ai
		q = 0
		goto a
	}
	bw = c5
	goto z
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	G = bx
	al = base.B2i32(bx == 0)
	goto B
C:
	if al != 0 {
		ao = al
		ap = ah
		f = L
		goto f
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	an = 514
	c9 = base.B2i32(am&an != an)
	if am&an != an {
		aP = c9
		goto l
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	bz = base.B2i32(by != 1)
	if by != 1 {
		aP = bz
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ao = am
	ap = bz
	f = da
	goto f
l:
	aQ = am & 1
	if aQ != 0 {
		ao = aQ
		ap = aP
		f = L
		goto f
	}
	aR = aQ
	aS = aP
	goto D
E:
	aT = 1
	m.StepsLeft = b - 1
	dc = Fn1596(m, G, aT)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aT {
		i = G
		j = z
		k = aR
		l = s
		n = aS
		o = L
		p = ai
		q = aT
		goto a
	}
	bA = dc
	goto F
G:
	aU = 0
	bB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	N = aU
	aV = aU
	H = bB
	aq = base.B2i32(bB == aU)
	goto H
I:
	if aq != 0 {
		w = aV
		g = aq
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	bC = 514
	if T&bC != bC {
		goto bb
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if dg == 1 {
		dh = *(*int32)(unsafe.Add(a, uint32(H)+8))
		w = dh
		g = T
		goto g
	}
bb:
	bD = 0
	if T&1 != 0 {
		w = bD
		g = T
		goto g
	}
	aW = bD
	aX = T
	goto J
K:
	bE = 1
	m.StepsLeft = b - 1
	dj = Fn1596(m, H, bE)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bE {
		i = N
		j = z
		k = aW
		l = s
		n = H
		o = f
		p = aX
		q = 2
		goto a
	}
	bF = dj
	goto L
M:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	I = bG
	ar = base.B2i32(bG == 0)
	goto N
O:
	if ar != 0 {
		h = N
		as = ar
		goto h
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	bH = 514
	if aY&bH != bH {
		goto bc
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(I)+18)))
	if dn == 1 {
		do = *(*int32)(unsafe.Add(a, uint32(I)+8))
		h = do
		as = aY
		goto h
	}
bc:
	aZ = aY & 1
	if aZ != 0 {
		h = N
		as = aZ
		goto h
	}
	a0 = aZ
	goto P
Q:
	bI = 1
	m.StepsLeft = b - 1
	dq = Fn1596(m, I, bI)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bI {
		i = N
		j = I
		k = w
		l = s
		n = a0
		o = f
		p = g
		q = 3
		goto a
	}
	bJ = dq
	goto R
S:
	dt = *(*int32)(unsafe.Add(a, uint32(e)+388))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = bK
	a1 = base.B2i32(s == bK)
	r = dt
	goto T
U:
	if a1 != 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	dv = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	a2 = dv
	goto V
W:
	bL = 0
	dx = m.G1
	if dx == 2 {
		goto bd
	}
	a3 = e
	a4 = 16946881
	U = A
	bM = bL
be:
	dG = m.G1
	if dG == 2 {
		goto bf
	}
	bN = bL
bg:
	dN = m.G1
	if dN == 0 {
		goto bh
	}
	a6 = bM
bi:
	dP = m.G1
	bO = 0
	if base.B2i32(dP == bO)|base.B2i32(bN == bO) != 0 {
		goto bj
	}
	bP = U
bk:
	dS = m.G1
	if dS == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d2 = m.G1
	if d2 == 1 {
		i = h
		j = a2
		k = w
		l = s
		n = r
		o = f
		p = g
		q = 4
		goto a
	}
	c = bQ
	goto X
bd:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	dD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = dC
	a4 = dD
	U = dE
	bM = dF
	goto be
bm:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a6
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	bQ = 0
	goto m
bf:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bN = dM
	goto bg
bh:
	dO = m.G0
	a5 = dO - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = U
	a6 = a5
	goto bi
bj:
	m.StepsLeft = b - 1
	dQ = Fn1659(m, a3, a4, U)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto bm
	}
	bP = dQ
	goto bk
bl:
	m.G0 = a6 + 16
	bQ = bP
	goto m
Y:
	bR = d3
	goto Z
aa:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 5) != 0 {
		goto bn
	}
bo:
	eN = m.G1
	if eN == 0 {
		goto b
	}
	goto ab
bn:
	bS = 0
	d5 = m.G1
	if d5 == 2 {
		goto bp
	}
	O = v
	a7 = bS
bq:
	ec = m.G1
	if ec == 2 {
		goto br
	}
	a8 = bS
bs:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bt
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+17)))
	V = bU
	bV = base.B2i32(el&144 == 0)
bu:
	if bV != 0 {
		goto bv
	}
	bW = 1
bw:
	if bW != 0 {
		goto bx
	}
by:
	eq = m.G1
	if eq == 0 {
		goto bz
	}
bA:
	a9 = V
bB:
	es = m.G1
	if es == 0 {
		goto bC
	}
	t = O
	ba = a9
bD:
	eu = m.G1
	if eu == 0 {
		goto bE
	}
	bb = ba
bF:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(a8 == 1) != 0 {
		goto bG
	}
bH:
	eB = m.G1
	if eB == 0 {
		goto bI
	}
c:
	eM = m.G1
	if eM == 1 {
		i = h
		j = c
		k = w
		l = s
		n = r
		o = f
		p = g
		q = 5
		goto a
	}
	goto bo
bp:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bT)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	O = ea
	a7 = eb
	goto bq
n:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b7
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	goto c
br:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	a8 = ei
	goto bs
bt:
	V = a7
	bV = a7
	goto bu
bv:
	bW = ej
	goto bw
bx:
	em = m.G1
	bX = 0
	if base.B2i32(em == bX)|base.B2i32(a8 == bX) != 0 {
		goto bJ
	}
bK:
	eo = m.G1
	if eo == 0 {
		goto bL
	}
	goto by
bJ:
	m.StepsLeft = b - 1
	Fn1649(m, V)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		b5 = O
		b6 = V
		b7 = 0
		goto n
	}
	goto bK
bL:
	ep = *(*int32)(unsafe.Add(a, uint32(O)))
	a9 = ep
	goto bB
bz:
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(er)
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 7
	bY = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+83)))
	t = bY
	ba = et
	goto bD
bE:
	if ba != 0 {
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	if ev != 0 {
		goto c
	}
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+83)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(t)+220))
	if 0 < ex {
		goto bM
	}
bN:
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+332)) = uint16(bZ)
	ey = *(*int32)(unsafe.Add(a, uint32(t)+328))
	*(*int32)(unsafe.Add(a, uint32(t)+328)) = ey + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	if b0 == bZ {
		goto c
	}
	bb = b0
	goto bF
bM:
	*(*int32)(unsafe.Add(a, uint32(t)+320)) = 1
	goto bN
bG:
	m.StepsLeft = b - 1
	Fn1644(m, bb, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eA = m.G1
	if eA == b1 {
		b5 = t
		b6 = bb
		b7 = b1
		goto n
	}
	goto bH
bI:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = 7
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+164))
	if b3 == 0 {
		goto c
	}
	W = b3
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 7
	eC = *(*int32)(unsafe.Add(a, uint32(W)+40))
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = eC + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+164))
	if b4 != 0 {
		W = b4
		goto bO
	}
	goto c
ac:
	av = s
	goto ad
ae:
	b9 = 0
	m.StepsLeft = b - 1
	eQ = Fn1632(m, e, c, -1, 128, b9, av, b9)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = h
		j = c
		k = w
		l = av
		n = r
		o = f
		p = g
		q = 6
		goto a
	}
	x = eQ
	goto af
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+380))
	X = base.B2i32(uint32(eT) <= uint32(c))
	goto ah
ai:
	if X != 0 {
		goto bP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(eV) <= uint32(c) {
		goto bQ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(c) < uint32(eX)) {
		eY = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = eY
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = c
		B = X
		Z = f
		goto i
	}
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+552))
	Y = base.B2i32(eZ == 0)
	goto aj
bQ:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = c
	B = X
	Z = f
	goto i
ak:
	ca = e0
	goto al
am:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 7) != 0 {
		goto bR
	}
bS:
	e3 = m.G1
	if e3 == 0 {
		B = Y
		Z = f
		goto i
	}
	goto an
bR:
	m.StepsLeft = b - 1
	Fn1582(m, e, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = h
		j = c
		k = Y
		l = x
		n = r
		o = f
		p = g
		q = 7
		goto a
	}
	goto bS
ao:
	e5 = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = base.B2i32(e5 == 0)
	goto ap
aq:
	if aw != 0 {
		cf = aw
		bd = f
		goto aw
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = e7
	goto ar
as:
	m.StepsLeft = b - 1
	e9 = m.T0[ax].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = h
		j = c
		k = ax
		l = x
		n = r
		o = f
		p = g
		q = 8
		goto a
	}
	bc = e9
	goto at
au:
	fc = 18703064
	cb = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = cb - bc
	fd = 18703100
	fe = *(*int32)(unsafe.Add(a, _consts[11]))
	cc = fe - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = cc
	cd = cc
	ce = cb
	goto av
ax:
	fg = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = fg
	goto ay
az:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = h
		j = c
		k = ay
		l = x
		n = r
		o = bd
		p = g
		q = 9
		goto a
	}
	goto aA
aB:
	if x != 0 {
		bg = h
		bh = c
		aG = B
		E = x
		aH = Z
		goto aX
	}
	fk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = fk
	goto aC
aD:
	m.StepsLeft = b - 1
	fm = Fn1633(m, C)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = h
		j = c
		k = B
		l = x
		n = r
		o = C
		p = g
		q = 10
		goto a
	}
	be = fm
	goto aE
aF:
	aa = be
	goto aG
aH:
	cg = fo
	goto aI
aJ:
	m.StepsLeft = b - 1
	fr = Fn1653(m, C, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = h
		j = aa
		k = B
		l = x
		n = r
		o = C
		p = g
		q = 11
		goto a
	}
	ab = fr
	goto aK
aL:
	fu = base.B2i32(ab == 0)
	if ab == 0 {
		ck = B
		cl = fu
		goto o
	}
	az = h
	aA = ab
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB == aC {
		goto bU
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[15]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[15]))))
	fv = base.B2i32(ch != ci)
	if ch != ci {
		ck = aB
		cl = fv
		goto o
	}
bV:
	cj = 1
	az = az + cj
	aA = aA + cj
	goto bT
o:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+17)))
	J = cm
	ac = base.B2i32(fw&144 == 0)
	aD = ck
	aE = cl
	goto aM
bU:
	if aC != 0 {
		goto bV
	}
	ad = az
	ae = aA
	af = aB
	ag = aC
	goto j
aN:
	cn = fx
	goto aO
aP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 12) != 0 {
		goto bW
	}
bX:
	f3 = m.G1
	if f3 == 0 {
		ad = J
		ae = ac
		af = aD
		ag = aE
		goto j
	}
	goto aQ
bW:
	co = 0
	fz = m.G1
	if fz == 2 {
		goto bY
	}
	P = J
	bj = 1
bZ:
	fF = m.G1
	if fF == 2 {
		goto b0
	}
	cq = co
b1:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto b2
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	cr = base.B2i32(fO&144 == 0)
b3:
	if cr != 0 {
		goto b4
	}
	cs = 1
b5:
	bf = 0
	fP = m.G1
	if base.B2i32(fP == bf)|base.B2i32(cq == bf) != 0 {
		goto b6
	}
	ct = bf
b7:
	if ct != 0 {
		goto b8
	}
b9:
	fR = m.G1
	if fR == 0 {
		goto ca
	}
p:
	f2 = m.G1
	if f2 == 1 {
		i = J
		j = ac
		k = aD
		l = aE
		n = r
		o = C
		p = g
		q = 12
		goto a
	}
	goto bX
bY:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cp)))
	gB = *(*int64)(unsafe.Add(a, uint32(cp)+4))
	P = fE
	bj = gB
	goto bZ
cb:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = P
	*(*int64)(unsafe.Add(a, uint32(cu)+4)) = bj
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	goto p
b0:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cq = fL
	goto b1
b2:
	cr = co
	goto b3
b4:
	cs = fM
	goto b5
b6:
	ct = cs
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1649(m, P)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto cb
	}
	goto b9
ca:
	fS = 4
	*(*uint16)(unsafe.Add(a, uint32(P)+16)) = uint16(fS)
	*(*int64)(unsafe.Add(a, uint32(P))) = bj
	goto p
aR:
	f5 = 4
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(f5)
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	goto aS
aT:
	m.StepsLeft = b - 1
	f7 = Fn1639(m, C)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = ad
		j = ae
		k = af
		l = ag
		n = r
		o = C
		p = g
		q = 13
		goto a
	}
	aF = f7
	goto aU
aV:
	ga = base.B2i32(aF == 0)
	if aF == 0 {
		goto k
	}
	cv = ga
	goto aW
aY:
	m.StepsLeft = b - 1
	gc = Fn1654(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		i = bg
		j = bh
		k = aG
		l = E
		n = r
		o = aH
		p = g
		q = 14
		goto a
	}
	aI = gc
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 1
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	K = gf
	goto a1
a2:
	cw = 1
	m.StepsLeft = b - 1
	gh = Fn1648(m, K, aI, -1, cw, -1)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == cw {
		i = aI
		j = K
		k = aG
		l = E
		n = r
		o = aH
		p = g
		q = 15
		goto a
	}
	cx = gh
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = E
	gk = *(*int32)(unsafe.Add(a, uint32(v)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+16)))
	if gl&1 == 0 {
		goto k
	}
	switch E - 100 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	}
	if E == 516 {
		R = 16924375
		S = K
		goto d
	}
	cy = 16823752
	Q = E & 255
	if 28 < uint32(Q) {
		R = cy
		S = Q
		goto d
	}
	if int32(1)<<(uint(Q)%32)&21037060 != 0 {
		R = cy
		S = Q
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[26])))
	R = gm
	S = Q
d:
	bi = R
	cz = S
	goto a5
cd:
	R = 16879979
	S = K
	goto d
cc:
	R = 16879957
	S = K
	goto d
a6:
	cA = 1
	m.StepsLeft = b - 1
	Fn1719(m, v, bi, -1, cA, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == cA {
		i = bi
		j = cz
		k = aG
		l = E
		n = r
		o = aH
		p = g
		q = 16
		goto a
	}
	goto k
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = r
	goto b
a8:
	m.G0 = A + 16
	goto a9
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, db, dc, dd, de, df, e, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, v, h, aK, aL, bX, bY, ag, bZ, R, b0, B, C int32
	var z, dt, du, dv, dw, dx, dy, dz, f, dA, dB, ah, b1, b2, D, b3 int32
	var dC, aM, dD, aN, dE, b4, aO, dF, bp, S, b5, b6, b7, b8, bq, b9 int32
	var ca, cb, br, cc, cd, dG, ai, ce, cf, dH, F, aj, H, w, A, dI int32
	var cg, dJ, ch, dK, dL, aP, dM, ci, ak, dN, dO, dP, cj, dQ, c, dR int32
	var ck, bs, al, aQ, bt, dS, I, aR, bu, aS, bv, cl, dT, cm, bw, cn int32
	var co, cp, bx, aT, by, bz, dU, bA, bB, bC, bD, dV, aU, dW, aV, dX int32
	var cq, aW, dY, bE, T, cr, cs, ct, cu, bF, cv, cw, cx, bG, cy, cz int32
	var dZ, am, cA, d0, an, aX, E, aY, ao, ap, d1, cB, d2, d3, d4, aZ int32
	var d5, cC, cD, d6, cE, cF, aq, a0, ar, d7, d8, d9, as, at, au, ea int32
	var eb, ec, bH, ed, a1, cG, cH, cI, ee, ef, eg, eh, ei, ej, a2, a3 int32
	var a4, a5, a6, ek, el, em, cJ, J, bI, K, L, N, O, en, eo, a7 int32
	var ep, eq, a8, er, es, et, bJ, eu, ev, ew, ex, ey, cK, cL, cM, av int32
	var ez, eA, U, eB, eC, eD, bK, cN, V, aw, ax, ay, az, aA, aB, aC int32
	var eE, eF, a9, eG, eH, cO, eI, d, bL, W, ba, X, Y, Z, aa, ab int32
	var eJ, cP, bb, P, eK, eL, eM, aD, Q, eN, cQ, eO, eP, eQ, bc, eR int32
	var cR, cS, eS, cT, bM, eT, eU, eV, ac, eW, cU, eX, cV, cW, cX, bN int32
	var cY, eY, cZ, c0, bO, c1, ad, eZ, e0, bd, e1, e2, be, ae, e3, e4 int32
	var aE, e5, c2, e6, e7, e8, bf, e9, c3, bg, fa, fb, fc, bh, fd, c4 int32
	var bP, c5, fe, c6, c7, G, ff, bQ, bi, fg, bR, aF, fh, bj, c8, bk int32
	var aG, bl, fi, fj, fk, fl, bS, bm, bT, fm, fn, bU, fo, fp, fq, c9 int32
	var bV, fr, i, j, k, l, n, o, p, q, r, s, t, fs, ft, fu int32
	var fv, fw, fx, g, fy, fz, fA int32
	var fB, bn, x, aH, af, aI, da, bo, aJ, bW, u int64
	_, _ = ev, ex
	y = 0
	db = m.G1
	if db == 2 {
		goto o
	}
	v = l0
	h = l1
	aK = l2
	aL = l3
	bX = y
	bY = y
	ag = y
	bZ = y
	R = y
	b0 = y
	B = y
	C = y
	z = y
	bn = 0
p:
	dt = m.G1
	if dt == 2 {
		goto q
	}
	f = y
r:
	dA = m.G1
	if dA == 0 {
		goto s
	}
	F = aK
	aj = bX
	H = bY
	w = bZ
	A = b0
t:
	dI = m.G1
	if aj != 0 {
		goto u
	}
	cg = 1
v:
	if cg == 0 {
		ak = aj
		goto h
	}
	dJ = m.G1
	ch = 0
	if base.B2i32(dJ == ch)|base.B2i32(f == ch) != 0 {
		goto w
	}
	aP = aj
x:
	dM = m.G1
	if dM == 0 {
		goto y
	}
	ak = aP
h:
	dN = m.G1
	if dN != 0 {
		goto z
	}
	x = base.I64_extend_i32_s(F) + 1
A:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = ag
C:
	dR = m.G1
	if dR == 0 {
		goto D
	}
	an = F
	aX = ak
	E = H
	aY = R
	ao = B
	ap = C
E:
	d1 = m.G1
	if an != 0 {
		goto F
	}
	cB = 1
G:
	if cB != 0 {
		goto H
	}
	cD = an
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	aq = cD
	a0 = aX
	ar = aY
K:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	as = a0
	at = ao
	au = ap
M:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	bH = aq
O:
	ed = m.G1
	if ed == 0 {
		J = bH
		bI = as
		K = ar
		L = at
		N = au
		O = z
		goto i
	}
	a1 = bH
	cG = as
	cH = at
	cI = au
P:
	ee = m.G1
	if ee == 0 {
		goto Q
	}
	a2 = cG
	a3 = ar
	a4 = cH
	a5 = cI
	a6 = z
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	cJ = a1
T:
	J = cJ
	bI = a2
	K = a3
	L = a4
	N = a5
	O = a6
i:
	en = m.G1
	if en == 0 {
		goto U
	}
	a7 = bI
V:
	ep = m.G1
	if ep == 0 {
		goto W
	}
	a8 = a7
X:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	bJ = E
Z:
	eu = m.G1
	if eu == 0 {
		goto aa
	}
	cL = a8
ab:
	cM = cL
	av = bJ
ac:
	ez = m.G1
	if ez == 0 {
		goto ad
	}
	U = cM
ae:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
ag:
	eD = m.G1
	if eD == 0 {
		goto ah
	}
	cN = J
ai:
	V = cN
	aw = U
	ax = av
	ay = c
	az = K
	aA = L
	aB = N
	aC = O
	aH = x
f:
	eE = m.G1
	if eE == 0 {
		goto aj
	}
	a9 = v
ak:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	cO = 0
	eI = m.G1
	if eI == cO {
		bV = cO
		goto j
	}
	d = a9
	bL = V
	W = aw
	ba = ax
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	af = aH
an:
	eJ = m.G1
	if eJ == 0 {
		goto ao
	}
	bb = h
	P = bL
ap:
	eK = m.G1
	if eK == 0 {
		goto aq
	}
	aD = bb
	Q = ba
ar:
	eN = m.G1
	if aD != 0 {
		goto as
	}
	cQ = 1
at:
	if cQ != 0 {
		goto au
	}
	cS = aD
av:
	eS = m.G1
	if eS == 0 {
		goto aw
	}
	bM = cS
	aI = af
ax:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 9) != 0 {
		goto ay
	}
	ac = P
az:
	eW = m.G1
	if eW == 0 {
		goto aA
	}
	cV = bM
	cW = ac
aB:
	cX = cV
	bN = cW
	cY = Q
	da = aI
aC:
	eY = m.G1
	if eY == 0 {
		goto aD
	}
	c0 = cX
aE:
	bO = c0
	c1 = bN
	ad = cY
	bo = da
aF:
	eZ = m.G1
	if eZ == 0 {
		goto aG
	}
	bd = c1
aH:
	e1 = m.G1
	if e1 == 0 {
		goto aI
	}
	be = bO
	ae = bd
aJ:
	e3 = m.G1
	if e3 == 0 {
		goto aK
	}
	aE = be
aL:
	e5 = m.G1
	if aE != 0 {
		goto aM
	}
	c2 = 1
aN:
	if c2 != 0 {
		goto aO
	}
	bg = aE
aP:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 11) != 0 {
		goto aQ
	}
	bh = ae
aR:
	fd = m.G1
	if bh != 0 {
		goto aS
	}
	c4 = 1
aT:
	if c4 == 0 {
		c7 = bg
		G = bh
		goto aU
	}
	bP = bg
	c5 = bh
aV:
	fe = m.G1
	if fe == 0 {
		goto aW
	}
	c7 = bP
	G = c5
aU:
	ff = m.G1
	if ff == 0 {
		goto aX
	}
aY:
	bQ = c7
	bi = G
aZ:
	fg = m.G1
	if fg == 0 {
		goto a0
	}
	bR = bQ
	aF = bi
a1:
	fh = m.G1
	if fh == 0 {
		goto a2
	}
	c8 = ad
a3:
	bk = bR
	aG = aF
	bl = c8
g:
	fi = m.G1
	if fi == 0 {
		goto a4
	}
	bS = bk
	bm = aG
	bT = bl
	bW = bo
k:
	fm = m.G1
	if fm == 0 {
		goto a5
	}
	bU = d
a6:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 12) != 0 {
		goto a7
	}
a8:
	fq = m.G1
	if fq != 0 {
		goto a9
	}
	c9 = 0
ba:
	bV = c9
j:
	fr = m.G1
	if fr == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 60
	df = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	do = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fB = *(*int64)(unsafe.Add(a, uint32(e)+44))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = dg
	h = ds
	aK = dh
	aL = di
	bX = dj
	bY = dk
	ag = dl
	bZ = dm
	R = dn
	b0 = do
	B = dp
	C = dq
	z = dr
	bn = fB
	goto p
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = t
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = s
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 60
	m.StepsLeft = b
	return 0
q:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	f = dz
	goto r
s:
	dB = m.G0
	ah = dB - 16
	m.G0 = ah
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b2
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if b3 < b2 {
		goto bc
	}
	cf = b3
bd:
	dH = *(*int32)(unsafe.Add(a, _consts[27]))
	F = cf
	aj = dH
	H = D
	w = ah
	A = b1
	goto t
bc:
	if D&3 == 0 {
		S = D
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dC == 0 {
		goto be
	}
	aM = D + 1
	if aM&3 == 0 {
		S = aM
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dD == 0 {
		ai = aM
		goto c
	}
	aN = D + 2
	if aN&3 == 0 {
		S = aN
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dE == 0 {
		ai = aN
		goto c
	}
	b4 = 3
	aO = D + b4
	if aO&b4 == 0 {
		S = aO
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if dF == 0 {
		ai = aO
		goto c
	}
	bp = D + 4
	if bp&3 != 0 {
		ai = bp
		goto c
	}
	S = bp
b:
	b5 = S - 5
	b6 = S - 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	b8 = b5 + b7
	bq = b6 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	ca = -2139062144
	if (16843008-b9|b9)&ca == ca {
		b5 = b8
		b6 = bq
		goto bf
	}
	cb = b8
	br = bq
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 1
	cd = cb + cc
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dG != 0 {
		cb = cd
		br = br + cc
		goto bg
	}
	ai = cd
c:
	ce = ai - D
bh:
	cf = ce
	goto bd
be:
	ce = 0
	goto bh
u:
	cg = dI
	goto v
w:
	m.StepsLeft = b - 1
	dK = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = v
		j = h
		k = F
		l = aj
		n = H
		o = ag
		p = R
		q = B
		r = C
		s = z
		u = bn
		t = 0
		goto a
	}
	aP = dK
	goto x
y:
	ci = base.B2i32(aP == 0)
	if aP == 0 {
		ak = ci
		goto h
	}
	V = 7
	aw = ci
	ax = H
	ay = ag
	az = R
	aA = B
	aB = C
	aC = z
	aH = bn
	goto f
z:
	x = bn
	goto A
B:
	m.StepsLeft = b - 1
	dP = Fn1588(m, x)
	a = m.M
	b = m.StepsLeft
	cj = 1
	dQ = m.G1
	if dQ == cj {
		i = v
		j = h
		k = F
		l = ak
		n = H
		o = ag
		p = R
		q = B
		r = C
		s = z
		u = x
		t = cj
		goto a
	}
	c = dP
	goto C
D:
	if c == 0 {
		goto bi
	}
	ck = 0
	bs = base.B2i32(F == ck)
	if bs == ck {
		goto bj
	}
bk:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(F+c))) = uint8(al)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aQ - 34 {
	case 0, 5:
		goto l
	case 1, 2, 3, 4:
		bA = bs
		bB = al
		bC = B
		bD = C
		goto m
	default:
	}
	switch aQ - 91 {
	case 0, 5:
		goto l
	default:
		bA = bs
		bB = al
		bC = B
		bD = C
	}
m:
	if c&3 == 0 {
		T = c
		goto d
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dV == 0 {
		goto bl
	}
	aU = c + 1
	if aU&3 == 0 {
		T = aU
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dW == 0 {
		am = aU
		goto e
	}
	aV = c + 2
	if aV&3 == 0 {
		T = aV
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dX == 0 {
		am = aV
		goto e
	}
	cq = 3
	aW = c + cq
	if aW&cq == 0 {
		T = aW
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dY == 0 {
		am = aW
		goto e
	}
	bE = c + 4
	if bE&3 != 0 {
		am = bE
		goto e
	}
	T = bE
d:
	cr = T - 5
	cs = T - 4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 4
	cu = cr + ct
	bF = cs + ct
	cv = *(*int32)(unsafe.Add(a, uint32(bF)))
	cw = -2139062144
	if (16843008-cv|cv)&cw == cw {
		cr = cu
		cs = bF
		goto bm
	}
	cx = cu
	bG = bF
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = 1
	cz = cx + cy
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dZ != 0 {
		cx = cz
		bG = bG + cy
		goto bn
	}
	am = cz
e:
	cA = am - c
bo:
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+76))
	an = d0
	aX = bA
	E = cA
	aY = bB
	ao = bC
	ap = bD
	goto E
bi:
	V = 7
	aw = ak
	ax = H
	ay = c
	az = R
	aA = B
	aB = C
	aC = z
	aH = x
	goto f
bj:
	base.MemoryCopy(m, c, H, F)
	goto bk
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dS = base.B2i32(bt == 0)
	if bt == 0 {
		bx = dS
		aT = al
		by = B
		bz = C
		goto n
	}
	if aQ == 91 {
		goto bp
	}
	I = aQ
bq:
	aR = bt
	bu = 1
	aS = al
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + 1
	cl = base.B2i32(aR&255 == I)
	if aR&255 == I {
		goto bs
	}
	cm = aR
	bw = bv
bt:
	cn = c + aS
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(cm)
	co = aS + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bw+c))))
	if cp != 0 {
		aR = cp
		bu = bw
		aS = co
		goto br
	}
	bx = cn
	aT = co
	by = I
	bz = cl
n:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aT))) = uint8(dU)
	bA = bx
	bB = aT
	bC = by
	bD = bz
	goto m
bp:
	I = 93
	goto bq
bs:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bv+c))))
	if I != dT {
		bx = bv
		aT = aS
		by = I
		bz = cl
		goto n
	}
	cm = I
	bw = bu + 2
	goto bt
bl:
	cA = 0
	goto bo
F:
	cB = d1
	goto G
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto bu
	}
	aZ = an
bv:
	d5 = m.G1
	if aZ != 0 {
		goto bw
	}
	cC = 1
bx:
	if cC == 0 {
		J = aZ
		bI = aX
		K = aY
		L = ao
		N = ap
		O = z
		goto i
	}
	cD = aZ
	goto I
bu:
	m.StepsLeft = b - 1
	d3 = Fn2759(m, A)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		i = v
		j = h
		k = an
		l = aX
		n = E
		o = c
		p = aY
		q = ao
		r = ap
		s = z
		u = x
		t = 2
		goto a
	}
	aZ = d3
	goto bv
bw:
	cC = d5
	goto bx
J:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if aL != 0 {
		goto by
	}
	cF = 1
bz:
	aq = cF
	a0 = base.B2i32(cE == 0)
	ar = cE
	goto K
by:
	cF = 3
	goto bz
L:
	if a0 != 0 {
		a1 = aq
		cG = a0
		cH = ao
		cI = ap
		goto P
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+76))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = d9
	at = w + 4
	au = d8
	goto M
N:
	m.StepsLeft = b - 1
	eb = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, au, at, aq, c, E, 1219)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		i = v
		j = h
		k = aq
		l = as
		n = E
		o = c
		p = ar
		q = at
		r = au
		s = z
		u = x
		t = 3
		goto a
	}
	bH = eb
	goto O
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(A)+76))
	eg = *(*int32)(unsafe.Add(a, uint32(A)+100))
	eh = *(*int32)(unsafe.Add(a, uint32(A)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(A)+80))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	a2 = ej
	a3 = w + 4
	a4 = eh
	a5 = eg
	a6 = ef
	goto R
S:
	m.StepsLeft = b - 1
	el = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, a6, a3, a1, c, E, a5, a4, 1219)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		i = v
		j = h
		k = a1
		l = a2
		n = E
		o = c
		p = a3
		q = a4
		r = a5
		s = a6
		u = x
		t = 4
		goto a
	}
	cJ = el
	goto T
U:
	eo = *(*int32)(unsafe.Add(a, _consts[8]))
	a7 = base.B2i32(eo == 0)
	goto V
W:
	if a7 != 0 {
		cM = a7
		av = E
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, _consts[9]))
	a8 = eq
	goto X
Y:
	m.StepsLeft = b - 1
	es = m.T0[a8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = v
		j = h
		k = J
		l = a8
		n = E
		o = c
		p = K
		q = L
		r = N
		s = O
		u = x
		t = 5
		goto a
	}
	bJ = es
	goto Z
aa:
	ev = 18703064
	ew = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ew - bJ
	ex = 18703100
	ey = *(*int32)(unsafe.Add(a, _consts[11]))
	cK = ey - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = cK
	cL = cK
	goto ab
ad:
	eA = *(*int32)(unsafe.Add(a, _consts[12]))
	U = eA
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = v
		j = h
		k = J
		l = U
		n = av
		o = c
		p = K
		q = L
		r = N
		s = O
		u = x
		t = 6
		goto a
	}
	goto ag
ah:
	if J != 0 {
		V = J
		aw = U
		ax = av
		ay = c
		az = K
		aA = L
		aB = N
		aC = O
		aH = x
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bK == 0 {
		d = v
		bL = bK
		W = U
		ba = av
		X = c
		Y = K
		Z = L
		aa = N
		ab = O
		af = x
		goto an
	}
	cN = bK
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a9 = eF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2794(m, a9)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = a9
		j = h
		k = V
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		u = aH
		t = 7
		goto a
	}
	goto am
ao:
	if h != 0 {
		bO = h
		c1 = bL
		ad = ba
		bo = af
		goto aF
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cP & 7
	P = cP
	goto ap
aq:
	if bb != 0 {
		cX = bb
		bN = P
		cY = ba
		da = af
		goto aC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eM = *(*int32)(unsafe.Add(a, _consts[27]))
	aD = eM
	Q = eL
	goto ar
as:
	cQ = eN
	goto at
au:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 8) != 0 {
		goto bA
	}
	bc = aD
bB:
	eR = m.G1
	if bc != 0 {
		goto bC
	}
	cR = 1
bD:
	if cR == 0 {
		bS = bc
		bm = P
		bT = Q
		bW = af
		goto k
	}
	cS = bc
	goto av
bA:
	m.StepsLeft = b - 1
	eP = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = d
		j = aD
		k = P
		l = W
		n = Q
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		u = af
		t = 8
		goto a
	}
	bc = eP
	goto bB
bC:
	cR = eR
	goto bD
aw:
	cT = P<<2 + 32
	bM = cT
	aI = base.I64_extend_i32_u(cT)
	goto ax
ay:
	m.StepsLeft = b - 1
	eU = Fn1591(m, Q, aI)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = d
		j = bM
		k = P
		l = W
		n = Q
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		u = aI
		t = 9
		goto a
	}
	ac = eU
	goto az
aA:
	cU = base.B2i32(ac == 0)
	if ac == 0 {
		bS = cU
		bm = ac
		bT = Q
		bW = aI
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cV = cU
	cW = eX
	goto aB
aD:
	cZ = bN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	c0 = cZ
	goto aE
aG:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bd = e0
	goto aH
aI:
	if bd != 0 {
		bR = bO
		aF = bd
		goto a1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = e2
	ae = 0
	goto aJ
aK:
	if be != 0 {
		bQ = be
		bi = ae
		goto aZ
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[27]))
	aE = e4
	goto aL
aM:
	c2 = e5
	goto aN
aO:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto bE
	}
	bf = aE
bF:
	e9 = m.G1
	if bf != 0 {
		goto bG
	}
	c3 = 1
bH:
	if c3 == 0 {
		bP = bf
		c5 = ae
		goto aV
	}
	bg = bf
	goto aP
bE:
	m.StepsLeft = b - 1
	e7 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		i = d
		j = aE
		k = ae
		l = W
		n = ad
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		u = bo
		t = 10
		goto a
	}
	bf = e7
	goto bF
bG:
	c3 = e9
	goto bH
aQ:
	m.StepsLeft = b - 1
	fb = Fn1588(m, 44)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		i = d
		j = bg
		k = ae
		l = W
		n = ad
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		u = bo
		t = 11
		goto a
	}
	bh = fb
	goto aR
aS:
	c4 = fd
	goto aT
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c6
	bk = bP
	aG = c6
	bl = ad
	goto g
aX:
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 0
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(G))) = aJ
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bi
	bk = bQ
	aG = bi
	bl = ad
	goto g
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if bj == 0 {
		bk = bR
		aG = aF
		bl = bj
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(aF+bj*24-4))) = uint8(aL)
	c8 = bj
	goto a3
a4:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fj+fk<<2-4))) = aG
	fl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = fl
	goto j
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	fn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bU = fn
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2794(m, bU)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = bU
		j = bS
		k = bm
		l = W
		n = bT
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		u = bW
		t = 12
		goto a
	}
	goto a8
a9:
	c9 = bm
	goto ba
bb:
	m.G0 = w + 16
	m.StepsLeft = b
	return bV
}
func Fn3099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eP, eQ, eR, eS, eT, z, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, al, af, aF, cy, cz, bG, cA, aG, g, k, d, e int32
	var f, e7, e8, e9, fa, fb, fc, fd, j, fe, ff, aZ, E, aH, G, fg int32
	var fh, cB, fi, fj, cC, h, fk, fl, cD, bH, cE, fm, fn, a0, fo, cF int32
	var fp, bI, cG, fq, cH, fr, fs, a1, ft, cI, aI, aJ, fu, cJ, fv, fw int32
	var fx, fy, fz, am, fA, fB, fC, fD, fE, fF, a2, bJ, bK, bL, bM, cK int32
	var fG, fH, fI, fJ, fK, fL, fM, cL, fN, fO, bN, fP, cM, fQ, fR, cN int32
	var fS, fT, fU, fV, fW, fX, fY, an, fZ, f0, f1, cO, cP, f2, bO, f3 int32
	var c, cQ, aK, f4, a3, f5, bP, cR, a4, O, I, f6, f7, aL, ao, f8 int32
	var cS, f9, a5, ga, gb, gc, gd, ge, ap, gf, gg, gh, gi, gj, gk, aq int32
	var a6, a7, cT, cU, cV, gl, gm, gn, gp, gq, gr, gs, bQ, gt, gu, a8 int32
	var cW, cX, gv, gw, gx, a9, aM, bR, gy, cY, cZ, gz, gA, P, gB, gC int32
	var c0, ar, bS, ba, bT, gD, c1, c2, c3, c4, gE, c5, c6, c7, c8, c9 int32
	var gF, da, gG, gH, db, dc, dd, de, df, gI, gJ, gK, gL, gM, gN, as int32
	var gO, gP, gQ, dg, gR, bb, gS, gT, gU, bU, gV, bc, gW, dh, ag, gX int32
	var bV, gY, gZ, g0, g1, g2, at, g3, g4, g5, g6, g7, g8, bW, bd, be int32
	var bf, di, dj, g9, ha, hb, hc, hd, he, hf, bX, hg, hh, bY, dk, hi int32
	var hj, hk, bg, bh, bZ, hl, dl, dm, hm, hn, Q, ho, hp, dn, bi, bj int32
	var b0, hq, do, dp, dq, hr, dr, ds, dt, du, hs, dv, ht, hu, dw, dx int32
	var dy, dz, hv, hw, hx, hy, hz, hA, au, hB, hC, hD, dA, hE, ah, hF int32
	var dB, dC, av, aw, hG, hH, hI, aN, hJ, hK, hL, hM, b1, hN, dD, dE int32
	var dF, dG, dH, hO, dI, dJ, dK, ai, J, K, ax, R, b2, dL, hP, bk int32
	var hQ, hR, b3, dM, b4, aO, aP, hS, dN, hT, hU, bl, hV, hW, hX, dO int32
	var hY, hZ, b5, ay, az, aQ, i, A, aA, h0, bm, h1, dP, dQ, bn, bo int32
	var h2, aR, h3, h4, h5, h6, h7, aj, h8, h9, ia, ib, ic, id, ie, b6 int32
	var aS, b7, dR, dS, bp, bq, ig, ih, ii, ij, ik, il, im, br, in, io int32
	var dT, bs, bt, ip, iq, bu, ir, dU, dV, is, it, aT, iu, dW, bv, iv int32
	var dX, iw, dY, ix, aB, iy, dZ, iz, d0, b8, b9, iA, iB, iC, ca, iD int32
	var cb, cc, cd, ce, cf, iE, iF, iG, iH, iI, iJ, ak, iK, iL, iM, d1 int32
	var iN, d2, iO, iP, d3, d4, aU, cg, F, iQ, iR, d5, ch, bw, iS, d6 int32
	var iT, iU, aC, iV, d7, d8, S, aV, aW, aX, B, L, ci, d9, iW, cj int32
	var ea, eb, ck, ec, ed, ee, cl, ef, eg, H, eh, ei, ej, cm, cn, bx int32
	var co, T, iX, ek, el, aD, aE, cp, iY, iZ, i0, i1, by, i2, bz, em int32
	var i3, i4, bA, i5, i6, i7, bB, bC, cq, cr, i8, en, eo, aY, ep, bD int32
	var i9, bE, eq, cs, er, es, et, eu, ja, ct, jb, ev, ew, ex, jc, jd int32
	var N, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, je, ey, ez, eA int32
	var eB, eC, cu, eD, eE, eF, eG, eH, eI, jf, eJ, jg, jh, ji, jj, jk int32
	var eK, jl, jm, cv, eL, jn, jo, jp, jq, jr, js, jt, eM, ju, jv, bF int32
	var jw, cw, cx, jx, eN, jy, jz, jA, jB, jC, jD, jE, jF, eO, jG, jH int32
	var jI, jJ, jK, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var jL, jM, jN, jO, jP, jQ, C, jR, jS, jT int32
	D = 0
	eP = m.G1
	if eP == 2 {
		goto o
	}
	al = l0
	af = l1
	aF = D
	cy = D
	cz = D
	bG = D
	cA = D
	aG = D
	g = D
	k = D
	d = D
	e = D
	f = D
p:
	e7 = m.G1
	if e7 == 2 {
		goto q
	}
	j = D
r:
	fe = m.G1
	if fe == 0 {
		goto s
	}
	E = cy
	aH = cz
	G = cA
t:
	fg = m.G1
	if fg|aH != 0 {
		goto u
	}
	h = af >> 1
v:
	fk = m.G1
	if fk == 0 {
		goto w
	}
	a0 = af
x:
	fo = m.G1
	if fo == 0 {
		goto y
	}
	aI = a0
	aJ = aH
z:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	bO = al
B:
	f3 = m.G1
	if f3 == 0 {
		N = bO
		U = aI
		V = aF
		W = E
		X = aJ
		Y = h
		Z = aG
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	c = bO
	cQ = aI
	aK = aJ
C:
	f4 = m.G1
	if f4 == 0 {
		goto D
	}
	a4 = cQ
	O = aF
	I = aG
E:
	f6 = m.G1
	if f6 == 0 {
		goto F
	}
	aL = a4
	ao = aK
G:
	f8 = m.G1
	if ao != 0 {
		goto H
	}
	cS = 1
I:
	if cS != 0 {
		goto J
	}
	bc = aL
K:
	gW = m.G1
	if gW == 0 {
		goto L
	}
	ag = ao
M:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	ah = bc
O:
	hF = m.G1
	if hF == 0 {
		goto P
	}
	av = O
	aw = E
Q:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
	aN = I
S:
	hJ = m.G1
	if hJ == 0 {
		goto T
	}
U:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(j == 6) != 0 {
		goto V
	}
	b1 = ah
W:
	hN = m.G1
	if hN == 0 {
		N = c
		U = b1
		V = av
		W = aw
		X = ag
		Y = h
		Z = aN
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	dD = b1
	dE = av
	dF = aw
	dG = ag
	dH = aN
X:
	hO = m.G1
	if hO == 0 {
		goto Y
	}
	dJ = dD
	dK = dF
	ai = dG
	J = h
Z:
	K = dJ
	ax = dE
	R = dK
	b2 = dH
	dL = k
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP == 0 {
		goto ab
	}
	b4 = ax
	aO = b2
	aP = dL
ac:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	bl = b4
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(j == 8) != 0 {
		goto af
	}
	dO = bl
ag:
	hY = m.G1
	if hY == 0 {
		goto ah
	}
	b5 = K
	ay = dO
	az = R
	aQ = ai
	i = J
	A = aO
	aA = aP
ai:
	h0 = m.G1
	if h0 == 0 {
		goto aj
	}
	bm = b5
ak:
	h1 = m.G1
	if h1 == 0 {
		goto al
	}
	bn = bm
	bo = aQ
am:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 9) != 0 {
		goto an
	}
	d2 = g
ao:
	iO = m.G1
	if iO == 0 {
		goto ap
	}
	d3 = ay
aq:
	d4 = bn
	aU = d3
	cg = bo
	F = d2
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	ch = d4
	bw = az
at:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(j == 10) != 0 {
		goto au
	}
	aC = d
av:
	iV = m.G1
	if iV == 0 {
		goto aw
	}
	d8 = aU
	S = aA
	aV = e
	aW = f
ax:
	aX = c
	B = ch
	L = d8
	ci = bw
	d9 = cg
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = m.G1
	if iW == 0 {
		goto az
	}
	bx = L
	co = ci
	T = d9
aA:
	iX = m.G1
	if iX == 0 {
		goto aB
	}
	el = bx
	aD = co
aC:
	aE = B
	cp = el
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = m.G1
	if iY == 0 {
		goto aE
	}
aF:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(j == 11) != 0 {
		goto aG
	}
	by = cp
aH:
	i2 = m.G1
	if i2 == 0 {
		goto aI
	}
aJ:
	i3 = m.G1
	if i3 == 0 {
		goto aK
	}
	bA = aX
aL:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(j == 12) != 0 {
		goto aM
	}
aN:
	i7 = m.G1
	if i7 == 0 {
		goto aO
	}
	bB = bA
	bC = aE
	cq = by
	cr = aD
f:
	i8 = m.G1
	if i8 == 0 {
		goto aP
	}
	er = bC
	es = cq
	et = cr
	eu = T
aQ:
	ja = m.G1
	if ja == 0 {
		goto aR
	}
aS:
	N = bB
	U = er
	V = es
	W = et
	X = eu
	Y = i
	Z = A
	aa = F
	ab = S
	ac = aC
	ad = aV
	ae = aW
b:
	je = m.G1
	if je == 0 {
		goto aT
	}
	ey = N
	ez = U
	eA = V
	eB = W
	eC = X
	cu = Y
	eD = Z
	eE = aa
	eF = ab
	eG = ac
	eH = ad
	eI = ae
aU:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(j == 13) != 0 {
		goto aV
	}
aW:
	jK = m.G1
	if jK == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 52
	eT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	eV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	e0 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e1 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	al = eU
	af = e6
	aF = eV
	cy = eW
	cz = eX
	bG = eY
	cA = eZ
	aG = e0
	g = e1
	k = e2
	d = e3
	e = e4
	f = e5
	goto p
a:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = y
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = x
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 52
	m.StepsLeft = b
	return 0
q:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	j = fd
	goto r
s:
	ff = m.G0
	aZ = ff - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = af
	E = aZ
	aH = base.B2i32(af&1 == 0)
	G = aZ
	goto t
u:
	fh = m.G1
	cB = 0
	if base.B2i32(fh == cB)|base.B2i32(j == cB) != 0 {
		goto aY
	}
	cC = bG
aZ:
	h = cC
	goto v
aY:
	m.StepsLeft = b - 1
	fi = Fn5792(m, af)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		l = al
		n = af
		o = aF
		p = E
		q = aH
		r = bG
		s = aG
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 0
		goto a
	}
	cC = fi
	goto aZ
w:
	fl = m.G0
	cD = 16
	bH = fl - cD
	m.G0 = bH
	cE = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cE
	fm = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	m.StepsLeft = b - 1
	fn = Fn8479(m, fm)
	a = m.M
	b = m.StepsLeft
	m.G0 = bH + cD
	a0 = base.B2i32(fn != 0)
	goto x
y:
	if a0 != 0 {
		c = al
		cQ = a0
		aK = aH
		goto C
	}
	cF = 8
	fp = m.G0
	bI = fp - 16
	m.G0 = bI
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = cG
	fq = *(*int32)(unsafe.Add(a, uint32(cG+cF)))
	m.StepsLeft = b - 1
	cH = Fn8496(m, fq)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto a0
	}
	a1 = 0
a1:
	m.G0 = bI + 16
	if a1&1 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	ft = Fn7835(m, a1)
	a = m.M
	b = m.StepsLeft
	cI = ft
a3:
	aI = cI
	aJ = G + cF
	goto z
a0:
	fr = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+32)))
	a1 = fs
	goto a1
a2:
	cI = a1<<8 | 14
	goto a3
A:
	cJ = 0
	fv = m.G1
	if fv == 2 {
		goto a4
	}
	a2 = al
	bJ = aI
	bK = 1
	bL = aJ
	bM = 1672
	cK = cJ
a5:
	fG = m.G1
	if fG == 2 {
		goto a6
	}
	cL = cJ
a7:
	fN = m.G1
	if fN == 0 {
		goto a8
	}
	bN = cK
a9:
	fP = m.G1
	cM = 0
	if base.B2i32(fP == cM)|base.B2i32(cL == cM) != 0 {
		goto ba
	}
	cN = a2
bb:
	fS = m.G1
	if fS == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = 1
	f2 = m.G1
	if f2 == cP {
		l = al
		n = aI
		o = aF
		p = E
		q = aJ
		r = h
		s = aG
		t = g
		u = k
		v = d
		w = e
		x = f
		y = cP
		goto a
	}
	bO = cO
	goto B
a4:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 24
	fz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(am)))
	fB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(am)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(am)+20))
	a2 = fA
	bJ = fB
	bK = fC
	bL = fD
	bM = fE
	cK = fF
	goto a5
bd:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = bN
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 24
	cO = 0
	goto g
a6:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cL = fM
	goto a7
a8:
	m.StepsLeft = b - 1
	fO = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	bN = fO
	goto a9
ba:
	m.StepsLeft = b - 1
	fQ = Fn3737(m, a2, bJ, bK, bL, bM, bN)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bd
	}
	cN = fQ
	goto bb
bc:
	cO = cN
	goto g
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&8192 != 0 {
		goto be
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bP = f5
bf:
	cR = base.B2i32(h < 0)
	if h < 0 {
		N = c
		U = cR
		V = a3
		W = E
		X = aK
		Y = h
		Z = bP
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	a4 = cR
	O = a3
	I = bP
	goto E
be:
	bP = int32(uint32(a3)>>15) & 127
	goto bf
F:
	switch h {
	case 0:
	case 1:
		dD = a4
		dE = O
		dF = E
		dG = aK
		dH = I
		goto X
	default:
		b5 = a4
		ay = O
		az = E
		aQ = aK
		i = h
		A = I
		aA = k
		goto ai
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = f7
	ao = 0
	goto G
H:
	cS = f8
	goto I
J:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto bg
	}
	bb = aL
bh:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(j == 3) != 0 {
		goto bi
	}
	bU = bb
bj:
	gV = m.G1
	if gV == 0 {
		N = c
		U = bU
		V = O
		W = E
		X = ao
		Y = h
		Z = I
		aa = g
		ab = k
		ac = d
		ad = e
		ae = f
		goto b
	}
	bc = bU
	goto K
bg:
	a5 = 0
	ga = m.G1
	if ga == 2 {
		goto bk
	}
	aq = aL
	a6 = 8199
	a7 = 24
	cT = a5
	cU = a5
	cV = a5
bl:
	gl = m.G1
	if gl == 2 {
		goto bm
	}
	bQ = a5
bn:
	gt = m.G1
	if gt == 0 {
		goto bo
	}
	a9 = cT
	aM = cU
	bR = cV
bp:
	gy = m.G1
	cY = 0
	if base.B2i32(gy == cY)|base.B2i32(bQ == cY) != 0 {
		goto bq
	}
	P = a7
br:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if P&3 != 0 {
		bS = aq
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar&31 != 26 {
		bS = ar
		goto c
	}
	if ar&127002 == 53274 {
		bS = ar
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar & -131078
	c2 = ar
	c3 = c0
	c4 = aM
bt:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	c5 = c2
	c6 = c3
	c7 = c4
	c8 = base.B2i32(gE&64 == 0)
bu:
	if c8 != 0 {
		goto bv
	}
	c9 = 1
bw:
	if c9 != 0 {
		goto bx
	}
by:
	gH = m.G1
	if gH == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gR = m.G1
	if gR == 1 {
		l = c
		n = aL
		o = O
		p = E
		q = ao
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 2
		goto a
	}
	bb = dg
	goto bh
bk:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 24
	ge = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	gg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = gf
	a6 = gk
	a7 = gg
	cT = gh
	cU = gi
	cV = gj
	goto bl
i:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = df
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = db
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bR
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	dg = 0
	goto h
bm:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	bQ = gs
	goto bn
bo:
	gu = m.G0
	a8 = gu - 16
	m.G0 = a8
	cW = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cW
	cX = 12
	gv = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+cX)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+328)))
	a9 = a8
	aM = gx
	bR = a8 + cX
	goto bp
bq:
	cZ = 1
	m.StepsLeft = b - 1
	gz = Fn4354(m, aM, aq, a6, cZ, a7, bR)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cZ {
		db = aq
		dc = a6
		dd = a7
		de = aM
		df = 0
		goto i
	}
	P = gz
	goto br
bs:
	c5 = aq
	c6 = a6
	c7 = aM
	c8 = aq
	goto bu
c:
	ba = int32(uint32(c0-12) >> 2)
	bT = 127
	gD = base.B2i32(uint32(ba) < uint32(bT))
	if uint32(ba) < uint32(bT) {
		goto bA
	}
	c1 = bT
bB:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = c1<<19 | 1610612736
	c2 = bS
	c3 = ba
	c4 = gD
	goto bt
bA:
	c1 = ba
	goto bB
bv:
	c9 = gB
	goto bw
bx:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bQ == 1) != 0 {
		goto bC
	}
bD:
	goto by
bC:
	m.StepsLeft = b - 1
	Fn4355(m, P)
	a = m.M
	b = m.StepsLeft
	da = 1
	gG = m.G1
	if gG == da {
		db = c5
		dc = c6
		dd = P
		de = c7
		df = da
		goto i
	}
	goto bD
bz:
	m.G0 = a9 + 16
	dg = P
	goto h
bi:
	m.StepsLeft = b - 1
	gT = Fn8668(m, bb)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		l = c
		n = bb
		o = O
		p = E
		q = ao
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 3
		goto a
	}
	bU = gT
	goto bj
L:
	dh = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dh
	ag = dh
	goto M
N:
	bV = 0
	gY = m.G1
	if gY == 2 {
		goto bE
	}
	bW = ag
	bd = bc
	be = 7
	bf = 24
	di = bV
	dj = bV
bF:
	g9 = m.G1
	if g9 == 2 {
		goto bG
	}
	bX = bV
bH:
	hg = m.G1
	if hg == 0 {
		goto bI
	}
	bg = bW
	bh = di
	bZ = dj
bJ:
	hl = m.G1
	dl = 0
	if base.B2i32(hl == dl)|base.B2i32(bX == dl) != 0 {
		goto bK
	}
	Q = bg
bL:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto bM
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if Q&3 != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bi&31 != 26 {
		goto d
	}
	if bi&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi & -131078
	dp = bi
	dq = dn
bN:
	hr = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	dr = dp
	ds = dq
	dt = base.B2i32(hr&64 == 0)
bO:
	if dt != 0 {
		goto bP
	}
	du = 1
bQ:
	if du != 0 {
		goto bR
	}
bS:
	hu = m.G1
	if hu == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hE = m.G1
	if hE == 1 {
		l = c
		n = bc
		o = O
		p = E
		q = ag
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 4
		goto a
	}
	ah = dA
	goto O
bE:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 24
	g2 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(at)))
	g4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bW = g3
	bd = g8
	be = g4
	bf = g5
	di = g6
	dj = g7
	goto bF
k:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dz
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dw
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = bZ
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dA = 0
	goto j
bG:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bX = hf
	goto bH
bI:
	hh = m.G0
	bY = hh - 16
	m.G0 = bY
	dk = 12
	hi = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+dk)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj+328)))
	bg = hk
	bh = bY
	bZ = bY + dk
	goto bJ
bK:
	dm = 1
	m.StepsLeft = b - 1
	hm = Fn4354(m, bg, bd, be, dm, bf, bZ)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == dm {
		dw = bg
		dx = be
		dy = bf
		dz = 0
		goto k
	}
	Q = hm
	goto bL
bM:
	dr = be
	ds = bf
	dt = bd
	goto bO
d:
	bj = int32(uint32(dn-12) >> 2)
	b0 = 127
	hq = base.B2i32(uint32(bj) < uint32(b0))
	if uint32(bj) < uint32(b0) {
		goto bU
	}
	do = b0
bV:
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = do<<19 | 1610612736
	dp = hq
	dq = bj
	goto bN
bU:
	do = bj
	goto bV
bP:
	du = ho
	goto bQ
bR:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bX == 1) != 0 {
		goto bW
	}
bX:
	goto bS
bW:
	m.StepsLeft = b - 1
	Fn4355(m, Q)
	a = m.M
	b = m.StepsLeft
	dv = 1
	ht = m.G1
	if ht == dv {
		dw = Q
		dx = dr
		dy = ds
		dz = dv
		goto k
	}
	goto bX
bT:
	m.G0 = bh + 16
	dA = Q
	goto j
P:
	dB = ah + 20
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = ah + 12
	*(*int64)(unsafe.Add(a, uint32(dC))) = 0
	av = dC
	aw = dB
	goto Q
R:
	m.StepsLeft = b - 1
	hH = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		l = c
		n = ah
		o = av
		p = aw
		q = ag
		r = h
		s = I
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 5
		goto a
	}
	aN = hH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = aN
	goto U
V:
	m.StepsLeft = b - 1
	hL = Fn8668(m, ah)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		l = c
		n = ah
		o = av
		p = aw
		q = ag
		r = h
		s = aN
		t = g
		u = k
		v = d
		w = e
		x = f
		y = 6
		goto a
	}
	b1 = hL
	goto W
Y:
	dI = 0
	dJ = dI
	dK = dI
	ai = c + 20
	J = c + 12
	goto Z
ab:
	bk = ax & 8192
	if bk == 0 {
		goto bY
	}
	if uint32(int32(uint32(ax)>>15)&127) <= uint32(K) {
		N = c
		U = K
		V = ax
		W = R
		X = ai
		Y = J
		Z = J
		aa = g
		ab = bk
		ac = d
		ad = e
		ae = f
		goto b
	}
	b3 = J
bZ:
	dM = *(*int32)(unsafe.Add(a, uint32(R+b3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	b4 = dM
	aO = b3
	aP = bk
	goto ac
bY:
	hQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if hQ <= K {
		N = c
		U = K
		V = ax
		W = R
		X = ai
		Y = J
		Z = b2
		aa = g
		ab = bk
		ac = d
		ad = e
		ae = f
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	b3 = hR
	goto bZ
ad:
	dN = 1
	m.StepsLeft = b - 1
	hT = Fn2960(m, dN, G)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == dN {
		l = c
		n = K
		o = b4
		p = R
		q = ai
		r = J
		s = aO
		t = g
		u = aP
		v = d
		w = e
		x = f
		y = 7
		goto a
	}
	bl = hT
	goto ae
af:
	m.StepsLeft = b - 1
	hW = Fn8668(m, bl)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		l = c
		n = K
		o = bl
		p = R
		q = ai
		r = J
		s = aO
		t = g
		u = aP
		v = d
		w = e
		x = f
		y = 8
		goto a
	}
	dO = hW
	goto ag
ah:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	K = K + 1
	ax = hZ
	R = R + 4
	b2 = aO
	dL = aP
	goto aa
aj:
	if A == 0 {
		N = c
		U = b5
		V = ay
		W = az
		X = aQ
		Y = i
		Z = A
		aa = g
		ab = aA
		ac = d
		ad = e
		ae = f
		goto b
	}
	bm = base.B2i32(255 < uint32(i))
	goto ak
al:
	if bm == 0 {
		goto b0
	}
	if 1073741824 <= uint32(i) {
		ey = c
		ez = bm
		eA = ay
		eB = az
		eC = aQ
		cu = i
		eD = A
		eE = g
		eF = aA
		eG = d
		eH = e
		eI = f
		goto aU
	}
	bn = G + 12
	bo = i << 2
	goto am
b0:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	dP = (i<<2 + 15) & -16
	dQ = az - dP
	m.G0 = dQ
	d4 = dP
	aU = ay
	cg = aQ
	F = dQ
	goto ar
an:
	aR = 0
	h3 = m.G1
	if h3 == 2 {
		goto b1
	}
	b6 = bn
	aS = bo
	b7 = 1
	dR = aR
	dS = aR
	bp = aR
	bq = aR
b2:
	ig = m.G1
	if ig == 2 {
		goto b3
	}
	br = aR
b4:
	in = m.G1
	if in == 0 {
		goto b5
	}
	bs = dR
	bt = dS
b6:
	ip = m.G1
	if ip == 0 {
		goto b7
	}
	bu = b6
b8:
	ir = m.G1
	dU = 0
	if base.B2i32(ir == dU)|base.B2i32(br == dU) != 0 {
		goto b9
	}
ca:
	it = m.G1
	if it == 0 {
		goto cb
	}
	aT = bu
cc:
	iu = m.G1
	if iu == 0 {
		goto cd
	}
	bv = bs
ce:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(br == 1) != 0 {
		goto cf
	}
	aB = bv
cg:
	iy = m.G1
	if iy == 0 {
		goto ch
	}
	b8 = bp
	b9 = bq
ci:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(br == 2) != 0 {
		goto cj
	}
	ca = aT
ck:
	iD = m.G1
	if iD == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iN = m.G1
	if iN == 1 {
		l = c
		n = bn
		o = ay
		p = az
		q = bo
		r = i
		s = A
		t = g
		u = aA
		v = d
		w = e
		x = f
		y = 9
		goto a
	}
	d2 = d1
	goto ao
b1:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 28
	h7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	id = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b6 = h8
	aS = ie
	b7 = h9
	dR = ia
	dS = ib
	bp = ic
	bq = id
	goto b2
e:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = cf
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = ce
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 28
	d1 = 0
	goto l
b3:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	br = im
	goto b4
b5:
	io = m.G0
	dT = io - 16
	m.G0 = dT
	bs = base.B2i32(0 <= aS)
	bt = dT
	goto b6
b7:
	if bs != 0 {
		aT = b6
		goto cc
	}
	iq = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = iq
	goto b8
b9:
	dV = 0
	m.StepsLeft = b - 1
	Fn3887(m, bu, 16963171, dV)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		cb = bu
		cc = bs
		cd = bp
		ce = bq
		cf = dV
		goto e
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = dW
	bv = dW
	goto ce
cf:
	dX = 0
	m.StepsLeft = b - 1
	iw = Fn4353(m, bv, dX, 32794, 1610612736, dX, 16)
	a = m.M
	b = m.StepsLeft
	dY = 1
	ix = m.G1
	if ix == dY {
		cb = aT
		cc = bv
		cd = bp
		ce = bq
		cf = dY
		goto e
	}
	aB = iw
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	dZ = aB + 12
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(iz)
	d0 = aB + 4
	*(*int64)(unsafe.Add(a, uint32(d0))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = aB
	b8 = dZ
	b9 = d0
	goto ci
cj:
	m.StepsLeft = b - 1
	iB = Fn4485(m, aS)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		cb = aT
		cc = aB
		cd = b8
		ce = b9
		cf = 2
		goto e
	}
	ca = iB
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(b7)
	m.G0 = bt + 16
	d1 = ca
	goto l
ap:
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = iP
	goto aq
as:
	if aU&8192 != 0 {
		goto cm
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d5 = iR
cn:
	ch = 0
	bw = d5
	goto at
cm:
	d5 = int32(uint32(aU)>>15) & 127
	goto cn
au:
	d6 = 0
	m.StepsLeft = b - 1
	iT = Fn2984(m, c, d6, d6, bw)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		l = c
		n = ch
		o = aU
		p = bw
		q = cg
		r = i
		s = A
		t = F
		u = aA
		v = d
		w = e
		x = f
		y = 10
		goto a
	}
	aC = iT
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	d7 = 1
	d8 = d7
	S = i - d7
	aV = F - 4
	aW = i - 2
	goto ax
az:
	if S <= L {
		cm = ci
		cn = L
		goto m
	}
	cj = (i + (L ^ -1)) & 7
	ea = 0
	eb = base.B2i32(cj == ea)
	if eb == ea {
		goto co
	}
	cl = L
	ef = eb
cp:
	if uint32(aW-L) < 7 {
		cm = ef
		cn = S
		goto m
	}
	eg = S - cl
	H = F + cl<<2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = B
	*(*int32)(unsafe.Add(a, uint32(H+28))) = B
	*(*int32)(unsafe.Add(a, uint32(H+24))) = B
	*(*int32)(unsafe.Add(a, uint32(H+20))) = B
	*(*int32)(unsafe.Add(a, uint32(H+16))) = B
	*(*int32)(unsafe.Add(a, uint32(H+12))) = B
	eh = 8
	*(*int32)(unsafe.Add(a, uint32(H+eh))) = B
	*(*int32)(unsafe.Add(a, uint32(H+4))) = B
	ei = H + 32
	ej = eg - eh
	if ej != 0 {
		eg = ej
		H = ei
		goto cq
	}
	cm = ei
	cn = S
m:
	bx = base.B2i32(A <= B)
	co = cm
	T = cn
	goto aA
co:
	ck = F + L<<2
	ec = cj
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = B
	ed = ck + 4
	ee = ec - 1
	if ee != 0 {
		ck = ed
		ec = ee
		goto cr
	}
	cl = L + cj
	ef = ed
	goto cp
aB:
	if bx != 0 {
		bB = aX
		bC = B
		cq = bx
		cr = co
		goto f
	}
	ek = T << 2
	el = ek
	aD = F + ek
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	goto aF
aG:
	m.StepsLeft = b - 1
	i0 = Fn3127(m, aC, i, F)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		l = aX
		n = aE
		o = cp
		p = aD
		q = T
		r = i
		s = A
		t = F
		u = S
		v = aC
		w = aV
		x = aW
		y = 11
		goto a
	}
	by = i0
	goto aH
aI:
	if by == 0 {
		goto aJ
	}
	bz = aE + 1
	em = base.B2i32(A == bz)
	if A == bz {
		bB = aX
		bC = bz
		cq = em
		cr = aD
		goto f
	}
	aE = bz
	cp = em
	goto aD
aK:
	i4 = *(*int32)(unsafe.Add(a, _consts[31]))
	bA = i4
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3887(m, bA, 16898047, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		l = bA
		n = aE
		o = by
		p = aD
		q = T
		r = i
		s = A
		t = F
		u = S
		v = aC
		w = aV
		x = aW
		y = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	en = bC
	eo = T + 1
	aY = aV + T<<2
	ep = T
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = eo - 1
	if !(0 < bD) {
		er = en
		es = bD
		et = aY
		eu = ep
		goto aQ
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	bE = i9 + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE
	eq = aY - 4
	cs = base.B2i32(bE < A)
	if cs == 0 {
		en = bE
		eo = bD
		aY = eq
		ep = cs
		goto cs
	}
	aX = bB
	B = bE
	L = bD
	ci = eq
	d9 = cs
	goto ay
aR:
	ct = G + 12
	jb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if jb == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ct)))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = ew
	if ev == ew {
		goto n
	}
	ex = ev + 4
	jc = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(ex))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, jc)
	a = m.M
	b = m.StepsLeft
n:
	jd = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = jd
	goto aS
aT:
	m.G0 = G + 16
	m.StepsLeft = b
	return N
aV:
	eJ = 0
	jg = m.G1
	if jg == 2 {
		goto ct
	}
	cv = cu
	eL = eJ
cu:
	jn = m.G1
	if jn == 2 {
		goto cv
	}
	eM = eJ
cw:
	ju = m.G1
	if ju == 0 {
		goto cx
	}
	cw = cv
	cx = eL
cy:
	jx = m.G1
	eN = 0
	if base.B2i32(jx == eN)|base.B2i32(eM == eN) != 0 {
		goto cz
	}
cA:
	jz = m.G1
	if jz == 0 {
		goto cB
	}
cC:
	jJ = m.G1
	if jJ == 1 {
		l = ey
		n = ez
		o = eA
		p = eB
		q = eC
		r = cu
		s = eD
		t = eE
		u = eF
		v = eG
		w = eH
		x = eI
		y = 13
		goto a
	}
	goto aW
ct:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 8
	jk = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(eK)))
	jm = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	cv = jl
	eL = jm
	goto cu
cD:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cw
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cx
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 8
	goto cC
cv:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	eM = jt
	goto cw
cx:
	jv = m.G0
	bF = jv - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = cv
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 4
	jw = *(*int32)(unsafe.Add(a, _consts[5]))
	cw = jw
	cx = bF
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn3887(m, cw, 16956367, cx)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		goto cD
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, ex, ey, ez, eA, eB, t, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var G, aq, B, C, bA, cn, co, H, r, eL, eM, eN, eO, eP, eQ, eR int32
	var f, eS, eT, cp, D, d, eU, eV, cq, cr, cs, bB, e, eW, ct, bC int32
	var eX, eY, eZ, e0, e1, cu, e2, e3, bD, bE, e4, e5, e6, e7, e8, e9 int32
	var fa, bF, fb, cv, fc, fd, bG, fe, ff, cw, fg, I, fh, cx, cy, fi int32
	var fj, fk, fl, fm, fn, cz, fo, fp, fq, cA, fr, bH, fs, ar, ft, as int32
	var fu, cB, cC, g, cD, Z, E, fv, bI, bJ, fw, at, aa, fx, cE, fy int32
	var fz, fA, au, fB, bK, bL, cF, cG, bM, J, fC, bN, fD, fE, fF, fG int32
	var fH, cH, fI, fJ, cI, cJ, fK, fL, fM, fN, fO, fP, fQ, cK, fR, fS int32
	var cL, fT, av, aw, fU, fV, cM, ax, fW, cN, fX, fY, cO, bO, fZ, f0 int32
	var f1, f2, f3, f4, f5, cP, f6, f7, f8, cQ, f9, u, ga, gb, cR, gc int32
	var cS, K, ay, gd, az, ge, gf, aA, ab, ac, gg, gh, gi, aB, gj, cT int32
	var gk, cU, cV, L, aC, aD, aE, cW, gl, cX, bP, aF, aG, aH, aI, gm int32
	var bQ, bR, cY, cZ, c0, c1, c2, c3, c4, gn, c5, bS, c, N, O, z int32
	var gp, aJ, gq, gr, bT, gs, c6, bU, gt, bV, gu, gv, gw, gx, gy, c7 int32
	var gz, gA, c8, c9, gB, gC, gD, gE, gF, gG, gH, da, gI, gJ, db, gK int32
	var aK, aL, gL, gM, dc, aM, gN, dd, gO, gP, de, bW, gQ, gR, gS, gT int32
	var gU, gV, gW, df, gX, gY, gZ, dg, g0, v, g1, g2, g3, g4, dh, P int32
	var aN, g5, aO, g6, g7, aP, ad, ae, g8, g9, ha, aQ, hb, di, hc, dj int32
	var dk, Q, aR, aS, aT, hd, dl, dm, dn, do, R, S, A, aU, he, hf int32
	var dp, hg, aV, hh, bX, dq, bY, hi, bZ, hj, hk, hl, hm, hn, dr, ho int32
	var hp, ds, dt, hq, hr, hs, ht, hu, hv, hw, du, hx, hy, dv, hz, aW int32
	var aX, hA, hB, dw, aY, hC, dx, hD, hE, dy, b0, hF, hG, hH, hI, hJ int32
	var hK, hL, dz, hM, hN, hO, dA, hP, w, hQ, hR, dB, hS, dC, T, aZ int32
	var hT, a0, hU, hV, a1, af, ag, hW, hX, hY, a2, hZ, dD, h0, dE, dF int32
	var U, a3, a4, a5, dG, h1, dH, b1, b2, b3, b4, a6, h2, dI, h3, dJ int32
	var dK, dL, b5, ah, a7, s, a8, h4, h5, a9, dM, dN, q, ba, ai, F int32
	var h6, bb, h7, h8, h9, bc, dO, dP, bd, be, ia, b6, b7, dQ, dR, b8 int32
	var V, ib, b9, ic, id, ie, ig, ih, dS, ii, ij, dT, dU, ik, il, im int32
	var in, io, ip, iq, dV, ir, is, dW, it, bf, bg, iu, iv, dX, bh, iw int32
	var dY, ix, iy, dZ, ca, iz, iA, iB, iC, iD, iE, iF, d0, iG, iH, iI int32
	var d1, iJ, x, iK, iL, d2, iM, d3, W, bi, iN, bj, iO, iP, bk, aj int32
	var ak, iQ, iR, iS, bl, iT, d4, iU, d5, d6, X, bm, bn, bo, d7, iV int32
	var d8, cb, bp, bq, br, bs, iW, cc, cd, d9, ea, ce, bt, al, am, an int32
	var iX, iY, iZ, bu, i0, eb, i1, i2, i3, i4, i5, ec, i6, i7, bv, ed int32
	var i8, i9, ja, jb, jc, jd, je, ee, jf, jg, cf, jh, ef, ji, jj, eg int32
	var jk, jl, jm, jn, jo, jp, jq, eh, jr, js, jt, ei, ju, ao, jv, jw int32
	var bw, jx, ej, jy, jz, jA, jB, jC, bx, jD, jE, jF, jG, cg, ch, by int32
	var ek, jH, jI, jJ, jK, jL, jM, jN, el, jO, jP, ap, ci, cj, jQ, em int32
	var ck, jR, jS, en, jT, jU, jV, jW, jX, jY, jZ, bz, j0, j1, j2, eo int32
	var j3, ep, j4, cl, j5, j6, cm, eq, er, es, et, eu, ev, j7, ew, j8 int32
	var j9, h, i, j, k, l, n, o, p, ka, kb, kc, kd, ke, kf, y int32
	var kg, kh, ki int32
	Y = 0
	ex = m.G1
	if ex == 2 {
		goto C
	}
	G = l0
	aq = l1
	B = l2
	C = l3
	bA = l4
	cn = Y
	co = Y
	H = Y
	r = Y
D:
	eL = m.G1
	if eL == 2 {
		goto E
	}
	f = Y
F:
	eS = m.G1
	if eS == 0 {
		goto G
	}
	D = cn
	d = co
H:
	eU = m.G1
	if eU == 0 {
		goto I
	}
	bB = G
	e = aq
J:
	eW = m.G1
	ct = 0
	if base.B2i32(eW == ct)|base.B2i32(f == ct) != 0 {
		goto K
	}
	bH = bB
L:
	fs = m.G1
	if fs == 0 {
		goto M
	}
	ar = bH
N:
	ft = m.G1
	if ft == 0 {
		goto O
	}
	as = ar
P:
	fu = m.G1
	if as != 0 {
		goto Q
	}
	cB = 1
R:
	if cB != 0 {
		goto S
	}
	c0 = as
	c1 = B
	c2 = C
	c3 = D
	c4 = H
T:
	gn = m.G1
	if gn != 0 {
		goto U
	}
	c5 = 0
V:
	bS = c0
	c = c5
	N = c2
	O = c3
	z = c4
f:
	gp = m.G1
	if gp != 0 {
		goto W
	}
	aJ = base.B2i32(e == 0)
X:
	gq = m.G1
	if gq == 0 {
		goto Y
	}
	bT = aJ
Z:
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bU = bT
ab:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
	v = N
ad:
	g1 = m.G1
	if g1 == 0 {
		goto ae
	}
	P = bU
	aN = O
af:
	g5 = m.G1
	if g5 == 0 {
		goto ag
	}
	aP = v
	ad = aN
	ae = z
ah:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 5) != 0 {
		goto ai
	}
	aQ = aP
aj:
	hb = m.G1
	if hb == 0 {
		goto ak
	}
	dj = P
	dk = aQ
al:
	Q = dj
	aR = dk
	aS = ad
	aT = ae
b:
	hd = m.G1
	if hd != 0 {
		goto am
	}
	dl = c + 16
	if Q != 0 {
		goto an
	}
	dm = dl
ao:
	dn = dl
	do = dm
ap:
	R = dn
	S = aS
	A = aT
	aU = do
g:
	he = m.G1
	if he == 0 {
		goto aq
	}
	aV = aU
ar:
	hh = m.G1
	if hh == 0 {
		goto as
	}
	bY = aV
at:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 6) != 0 {
		goto au
	}
	w = R
av:
	hQ = m.G1
	if hQ == 0 {
		goto aw
	}
	T = bY
	aZ = S
ax:
	hT = m.G1
	if hT == 0 {
		goto ay
	}
	a1 = w
	af = aZ
	ag = A
az:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(f == 7) != 0 {
		goto aA
	}
	a2 = a1
aB:
	hZ = m.G1
	if hZ == 0 {
		goto aC
	}
	dE = T
	dF = a2
aD:
	U = dE
	a3 = dF
	a4 = af
	a5 = ag
c:
	if U != 0 {
		goto aE
	}
	dG = c + 16
aF:
	h1 = m.G1
	if h1 != 0 {
		goto aG
	}
	dH = dG
aH:
	b1 = U
	b2 = a3
	b3 = a4
	b4 = a5
	a6 = dH
h:
	h2 = m.G1
	if h2 == 0 {
		goto aI
	}
	dJ = b1
	dK = a6
	dL = b3
aJ:
	b5 = dJ
	ah = dK
	a7 = b2
	s = dL
	a8 = b4
i:
	h4 = m.G1
	h5 = m.G1
	if h5 != 0 {
		goto aK
	}
	a9 = base.B2i32(ah == 0)
aL:
	if a9 != 0 {
		goto aM
	}
	dM = 1
aN:
	if dM == 0 {
		ce = a9
		bt = ah
		al = a7
		am = a8
		an = r
		goto j
	}
	dN = a9
	q = ah
	ba = a7
	ai = a8
	F = r
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = m.G1
	if h6 != 0 {
		goto aP
	}
	bb = d + 4
aQ:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 8) != 0 {
		goto aR
	}
aS:
	h9 = m.G1
	if h9 == 0 {
		goto aT
	}
	bd = bb
	be = ba
aU:
	ia = m.G1
	if ia == 0 {
		goto aV
	}
	b8 = bd
	V = ai
aW:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 9) != 0 {
		goto aX
	}
	x = be
aY:
	iK = m.G1
	if iK == 0 {
		goto aZ
	}
	W = b8
	bi = F
a0:
	iN = m.G1
	if iN == 0 {
		goto a1
	}
	bk = x
	aj = V
	ak = bi
a2:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 10) != 0 {
		goto a3
	}
	bl = bk
a4:
	iT = m.G1
	if iT == 0 {
		goto a5
	}
	d5 = W
	d6 = bl
a6:
	X = d5
	bm = d6
	bn = aj
	bo = ak
d:
	if X != 0 {
		goto a7
	}
	d7 = q + 16
a8:
	iV = m.G1
	if iV != 0 {
		goto a9
	}
	d8 = d7
ba:
	cb = X
	bp = bm
	bq = bn
	br = bo
	bs = d8
k:
	iW = m.G1
	if iW == 0 {
		goto bb
	}
	d9 = cb
	ea = bs
bc:
	ce = d9
	bt = ea
	al = bp
	am = bq
	an = br
j:
	iX = m.G1
	if iX == 0 {
		goto bd
	}
	bu = ce
be:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(f == 11) != 0 {
		goto bf
	}
	ao = bt
bg:
	jv = m.G1
	if jv == 0 {
		goto bh
	}
	bw = bu
bi:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(f == 12) != 0 {
		goto bj
	}
	ep = bw
bk:
	j4 = m.G1
	if j4 == 0 {
		goto bl
	}
	cm = ep
	eq = e
	er = ao
	es = al
	et = s
	eu = am
	ev = an
bm:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(f == 13) != 0 {
		goto bn
	}
bo:
	j9 = m.G1
	if j9 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 36
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(t)))
	eD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = eC
	aq = eK
	B = eD
	C = eE
	bA = eF
	cn = eG
	co = eH
	H = eI
	r = eJ
	goto D
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = p
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = o
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 36
	m.StepsLeft = b
	return 0
E:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	f = eR
	goto F
G:
	eT = m.G0
	cp = eT - 16
	m.G0 = cp
	D = base.B2i32(2 <= uint32(G))
	d = cp
	goto H
I:
	if D != 0 {
		cm = G
		eq = aq
		er = B
		es = C
		et = D
		eu = H
		ev = r
		goto bm
	}
	if G != 0 {
		goto bq
	}
	cr = G
	cs = 1
br:
	bB = cr
	e = cs
	goto J
bq:
	eV = *(*int32)(unsafe.Add(a, uint32(aq)))
	cq = eV & -3
	cr = cq
	cs = base.B2i32(cq != 0)
	goto br
K:
	bC = 0
	eX = m.G1
	if eX == 2 {
		goto bs
	}
	bD = bC
	bE = bC
bt:
	e4 = m.G1
	if e4 == 2 {
		goto bu
	}
	bF = bC
bv:
	fb = m.G1
	cv = 0
	if base.B2i32(fb == cv)|base.B2i32(bF == cv) != 0 {
		goto bw
	}
	bG = bE
bx:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(bF == 1) != 0 {
		goto by
	}
	I = bD
bz:
	fh = m.G1
	if fh == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fr = m.G1
	if fr == 1 {
		h = bB
		i = e
		j = B
		k = C
		l = D
		n = H
		o = r
		p = 0
		goto a
	}
	bH = cA
	goto L
bs:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	bD = e2
	bE = e3
	goto bt
m:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cy
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bD
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	cA = 0
	goto l
bu:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bF = fa
	goto bv
bw:
	m.StepsLeft = b - 1
	fc = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		cx = bE
		cy = 0
		goto m
	}
	bG = fc
	goto bx
by:
	m.StepsLeft = b - 1
	ff = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fg = m.G1
	if fg == cw {
		cx = bG
		cy = cw
		goto m
	}
	I = ff
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(I))) = 770
	cA = I
	goto l
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	ar = base.B2i32(C == 0)
	goto N
O:
	if ar != 0 {
		bS = ar
		c = B
		N = C
		O = D
		z = H
		goto f
	}
	as = base.B2i32(B == 0)
	goto P
Q:
	cB = fu
	goto R
S:
	cC = as
	g = B
	cD = C
	Z = D
	E = H
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto bC
	}
	at = cC
	aa = cD
bD:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 1) != 0 {
		goto bE
	}
bF:
	fz = m.G1
	if fz == 0 {
		goto bG
	}
	au = at
bH:
	fB = m.G1
	if fB == 0 {
		goto bI
	}
	bM = au
	J = Z
bJ:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 2) != 0 {
		goto bK
	}
	u = aa
bL:
	ga = m.G1
	if ga == 0 {
		goto bM
	}
	K = bM
	ay = E
bN:
	gd = m.G1
	if gd == 0 {
		goto bO
	}
	aA = u
	ab = J
	ac = ay
bP:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 3) != 0 {
		goto bQ
	}
	aB = aA
bR:
	gj = m.G1
	if gj == 0 {
		goto bS
	}
	cU = K
	cV = aB
bT:
	L = cU
	aC = cV
	aD = ab
	aE = ac
e:
	if L != 0 {
		goto bU
	}
	cW = g + 16
bV:
	gl = m.G1
	if gl != 0 {
		goto bW
	}
	cX = cW
bX:
	bP = L
	aF = aC
	aG = aD
	aH = aE
	aI = cX
n:
	gm = m.G1
	if gm == 0 {
		goto bY
	}
	cY = bP
	cZ = aI
bZ:
	c0 = cY
	c1 = cZ
	c2 = aF
	c3 = aG
	c4 = aH
	goto T
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = base.B2i32(bI&8223 == 8194)
	if bJ == 0 {
		goto b0
	}
b1:
	at = d + 4
	aa = bJ
	goto bD
b0:
	fw = base.B2i32(bI&31 != 28)
	if bI&31 != 28 {
		bS = fw
		c = g
		N = bJ
		O = Z
		z = E
		goto f
	}
	goto b1
bE:
	m.StepsLeft = b - 1
	Fn3346(m, g, at)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fy = m.G1
	if fy == cE {
		h = at
		i = e
		j = g
		k = aa
		l = Z
		n = E
		o = r
		p = cE
		goto a
	}
	goto bF
bG:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	au = base.B2i32(fA&1 == 0)
	goto bH
bI:
	if au == 0 {
		goto b2
	}
	cF = au
	cG = Z
b3:
	bP = cF
	aF = aa
	aG = cG
	aH = E
	aI = g + 16
	goto n
b4:
	bM = bL
	J = bK
	goto bJ
b2:
	bK = g + 96
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL != 0 {
		goto b4
	}
	cF = bL
	cG = bK
	goto b3
bK:
	bN = 0
	fD = m.G1
	if fD == 2 {
		goto b5
	}
	cI = bN
	cJ = bN
b6:
	fK = m.G1
	if fK == 2 {
		goto b7
	}
	cK = bN
b8:
	fR = m.G1
	if fR == 0 {
		goto b9
	}
	av = cI
	aw = cJ
ca:
	fU = m.G1
	if fU == 0 {
		goto cb
	}
	ax = av
cc:
	fW = m.G1
	cN = 0
	if base.B2i32(fW == cN)|base.B2i32(cK == cN) != 0 {
		goto cd
	}
	cO = ax
ce:
	bO = cO
o:
	fZ = m.G1
	if fZ == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f9 = m.G1
	if f9 == 1 {
		h = bM
		i = e
		j = g
		k = aa
		l = J
		n = E
		o = r
		p = 2
		goto a
	}
	u = cQ
	goto bL
b5:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(cH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = fI
	cJ = fJ
	goto b6
cg:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aw
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	cQ = 0
	goto p
b7:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cK = fQ
	goto b8
b9:
	fS = m.G0
	cL = fS - 16
	m.G0 = cL
	fT = *(*int32)(unsafe.Add(a, _consts[32]))
	av = fT
	aw = cL
	goto ca
cb:
	if av == 0 {
		goto ch
	}
	fV = *(*int32)(unsafe.Add(a, _consts[33]))
	if fV == 0 {
		bO = av
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cM
	ax = cM
	goto cc
ch:
	bO = 18712896
	goto o
cd:
	m.StepsLeft = b - 1
	fX = Fn8755(m, ax)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto cg
	}
	cO = fX
	goto ce
cf:
	m.G0 = aw + 16
	cQ = bO
	goto p
bM:
	if u == 0 {
		goto q
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if gb != 0 {
		goto q
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if cR == 0 {
		bP = cR
		aF = u
		aG = J
		aH = E
		aI = g + 16
		goto n
	}
q:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cS = 0
	K = cS
	ay = base.B2i32(gc&1 == cS)
	goto bN
bO:
	if ay != 0 {
		L = K
		aC = u
		aD = J
		aE = ay
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	ge = base.B2i32(az == 0)
	if az == 0 {
		L = K
		aC = u
		aD = az
		aE = ge
		goto e
	}
	gf = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = gf
	ab = az
	ac = d + 12
	goto bP
bQ:
	m.StepsLeft = b - 1
	gh = Fn7354(m, ab, aA, ac)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		h = K
		i = e
		j = g
		k = aA
		l = ab
		n = ac
		o = r
		p = 3
		goto a
	}
	aB = gh
	goto bR
bS:
	cT = base.B2i32(aB == 0)
	if aB == 0 {
		L = K
		aC = cT
		aD = ab
		aE = ac
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = gk
	cV = cT
	goto bT
bU:
	cW = L
	goto bV
bW:
	cX = g
	goto bX
bY:
	bQ = aI + 4
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		cC = bQ
		g = bR
		cD = aF
		Z = aG
		E = aH
		goto bB
	}
	cY = bQ
	cZ = bR
	goto bZ
U:
	c5 = c1
	goto V
W:
	aJ = bS
	goto X
Y:
	if aJ != 0 {
		gr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bT = base.B2i32(gr&1 == 0)
		goto Z
	}
	b5 = aJ
	ah = c
	a7 = N
	s = 1
	a8 = z
	goto i
aa:
	if bT == 0 {
		goto ci
	}
cj:
	R = N
	S = O
	A = z
	aU = c + 16
	goto g
ck:
	bU = c6
	goto ab
ci:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if c6 != 0 {
		goto ck
	}
	goto cj
ac:
	bV = 0
	gu = m.G1
	if gu == 2 {
		goto cl
	}
	c8 = bV
	c9 = bV
cm:
	gB = m.G1
	if gB == 2 {
		goto cn
	}
	da = bV
co:
	gI = m.G1
	if gI == 0 {
		goto cp
	}
	aK = c8
	aL = c9
cq:
	gL = m.G1
	if gL == 0 {
		goto cr
	}
	aM = aK
cs:
	gN = m.G1
	dd = 0
	if base.B2i32(gN == dd)|base.B2i32(da == dd) != 0 {
		goto ct
	}
	de = aM
cu:
	bW = de
r:
	gQ = m.G1
	if gQ == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g0 = m.G1
	if g0 == 1 {
		h = bU
		i = e
		j = c
		k = N
		l = O
		n = z
		o = r
		p = 4
		goto a
	}
	v = dg
	goto ad
cl:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 8
	gy = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(c7)))
	gA = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c8 = gz
	c9 = gA
	goto cm
cw:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aM
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = aL
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 8
	dg = 0
	goto s
cn:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	da = gH
	goto co
cp:
	gJ = m.G0
	db = gJ - 16
	m.G0 = db
	gK = *(*int32)(unsafe.Add(a, _consts[32]))
	aK = gK
	aL = db
	goto cq
cr:
	if aK == 0 {
		goto cx
	}
	gM = *(*int32)(unsafe.Add(a, _consts[33]))
	if gM == 0 {
		bW = aK
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dc
	aM = dc
	goto cs
cx:
	bW = 18712896
	goto r
ct:
	m.StepsLeft = b - 1
	gO = Fn8755(m, aM)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto cw
	}
	de = gO
	goto cu
cv:
	m.G0 = aL + 16
	dg = bW
	goto s
ae:
	if v == 0 {
		goto t
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+72))))
	if g2 != 0 {
		goto t
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if g3 == 0 {
		R = v
		S = O
		A = z
		aU = c + 16
		goto g
	}
t:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dh = 0
	P = dh
	aN = base.B2i32(g4&1 == dh)
	goto af
ag:
	if aN != 0 {
		Q = P
		aR = v
		aS = aN
		aT = z
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+96)))
	g6 = base.B2i32(aO == 0)
	if aO == 0 {
		Q = P
		aR = v
		aS = aO
		aT = g6
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(v)))
	aP = g7
	ad = aO
	ae = d + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	g9 = Fn7354(m, ad, aP, ae)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		h = P
		i = e
		j = c
		k = aP
		l = ad
		n = ae
		o = r
		p = 5
		goto a
	}
	aQ = g9
	goto aj
ak:
	di = base.B2i32(aQ == 0)
	if aQ == 0 {
		Q = P
		aR = di
		aS = ad
		aT = ae
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dj = hc
	dk = di
	goto al
am:
	dn = aR
	do = Q
	goto ap
an:
	dm = Q
	goto ao
aq:
	hf = *(*int32)(unsafe.Add(a, uint32(aU+44)))
	dp = base.B2i32(c != hf)
	if dp != 0 {
		hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		aV = base.B2i32(hg&1 == 0)
		goto ar
	}
	b5 = dp
	ah = c
	a7 = R
	s = 1
	a8 = A
	goto i
as:
	if aV == 0 {
		goto cy
	}
	dq = aV
cz:
	b1 = dq
	b2 = R
	b3 = S
	b4 = A
	a6 = c + 16
	goto h
cA:
	bY = bX
	goto at
cy:
	bX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bX != 0 {
		goto cA
	}
	dq = bX
	goto cz
au:
	bZ = 0
	hj = m.G1
	if hj == 2 {
		goto cB
	}
	ds = bZ
	dt = bZ
cC:
	hq = m.G1
	if hq == 2 {
		goto cD
	}
	du = bZ
cE:
	hx = m.G1
	if hx == 0 {
		goto cF
	}
	aW = ds
	aX = dt
cG:
	hA = m.G1
	if hA == 0 {
		goto cH
	}
	aY = aW
cI:
	hC = m.G1
	dx = 0
	if base.B2i32(hC == dx)|base.B2i32(du == dx) != 0 {
		goto cJ
	}
	dy = aY
cK:
	b0 = dy
u:
	hF = m.G1
	if hF == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hP = m.G1
	if hP == 1 {
		h = bY
		i = e
		j = c
		k = R
		l = S
		n = A
		o = r
		p = 6
		goto a
	}
	w = dA
	goto av
cB:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 8
	hn = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(dr)))
	hp = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ds = ho
	dt = hp
	goto cC
cM:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aY
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aX
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 8
	dA = 0
	goto v
cD:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	du = hw
	goto cE
cF:
	hy = m.G0
	dv = hy - 16
	m.G0 = dv
	hz = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = hz
	aX = dv
	goto cG
cH:
	if aW == 0 {
		goto cN
	}
	hB = *(*int32)(unsafe.Add(a, _consts[33]))
	if hB == 0 {
		b0 = aW
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dw
	aY = dw
	goto cI
cN:
	b0 = 18712896
	goto u
cJ:
	m.StepsLeft = b - 1
	hD = Fn8755(m, aY)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cM
	}
	dy = hD
	goto cK
cL:
	m.G0 = aX + 16
	dA = b0
	goto v
aw:
	if w == 0 {
		goto w
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if hR != 0 {
		goto w
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if dB == 0 {
		b1 = dB
		b2 = w
		b3 = S
		b4 = A
		a6 = c + 16
		goto h
	}
w:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dC = 0
	T = dC
	aZ = base.B2i32(hS&1 == dC)
	goto ax
ay:
	if aZ != 0 {
		U = T
		a3 = w
		a4 = aZ
		a5 = A
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	hU = base.B2i32(a0 == 0)
	if a0 == 0 {
		U = T
		a3 = w
		a4 = a0
		a5 = hU
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = hV
	af = a0
	ag = d + 12
	goto az
aA:
	m.StepsLeft = b - 1
	hX = Fn7354(m, af, a1, ag)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		h = T
		i = e
		j = c
		k = a1
		l = af
		n = ag
		o = r
		p = 7
		goto a
	}
	a2 = hX
	goto aB
aC:
	dD = base.B2i32(a2 == 0)
	if a2 == 0 {
		U = T
		a3 = dD
		a4 = af
		a5 = ag
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dE = h0
	dF = dD
	goto aD
aE:
	dG = U
	goto aF
aG:
	dH = c
	goto aH
aI:
	dI = a6 + 44
	h3 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = dI
	dK = h3
	dL = 0
	goto aJ
aK:
	a9 = b5
	goto aL
aM:
	dM = h4
	goto aN
aP:
	bb = dN
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3346(m, q, bb)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		h = bb
		i = e
		j = q
		k = ba
		l = s
		n = ai
		o = F
		p = 8
		goto a
	}
	goto aS
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 0 {
		goto cO
	}
	dP = ba
cP:
	bd = base.B2i32(bc&65536 == 0)
	be = dP
	goto aU
cO:
	dO = base.B2i32(s&base.B2i32(bc&31 == 28) == 0)
	if s&base.B2i32(bc&31 == 28) == 0 {
		ce = bc
		bt = q
		al = dO
		am = ai
		an = F
		goto j
	}
	dP = dO
	goto cP
aV:
	if bd == 0 {
		goto cQ
	}
	dQ = bd
	dR = ai
cR:
	cb = dQ
	bp = be
	bq = dR
	br = F
	bs = q + 16
	goto k
cS:
	b8 = b7
	V = b6
	goto aW
cQ:
	b6 = q + 96
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 0 {
		goto cS
	}
	dQ = b7
	dR = b6
	goto cR
aX:
	b9 = 0
	ic = m.G1
	if ic == 2 {
		goto cT
	}
	dT = b9
	dU = b9
cU:
	ik = m.G1
	if ik == 2 {
		goto cV
	}
	dV = b9
cW:
	ir = m.G1
	if ir == 0 {
		goto cX
	}
	bf = dT
	bg = dU
cY:
	iu = m.G1
	if iu == 0 {
		goto cZ
	}
	bh = bf
c0:
	iw = m.G1
	dY = 0
	if base.B2i32(iw == dY)|base.B2i32(dV == dY) != 0 {
		goto c1
	}
	dZ = bh
c2:
	ca = dZ
x:
	iz = m.G1
	if iz == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iJ = m.G1
	if iJ == 1 {
		h = b8
		i = e
		j = q
		k = be
		l = s
		n = V
		o = F
		p = 9
		goto a
	}
	x = d1
	goto aY
cT:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(dS)))
	ij = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	dT = ii
	dU = ij
	goto cU
c4:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bh
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = bg
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 8
	d1 = 0
	goto y
cV:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dV = iq
	goto cW
cX:
	is = m.G0
	dW = is - 16
	m.G0 = dW
	it = *(*int32)(unsafe.Add(a, _consts[32]))
	bf = it
	bg = dW
	goto cY
cZ:
	if bf == 0 {
		goto c5
	}
	iv = *(*int32)(unsafe.Add(a, _consts[33]))
	if iv == 0 {
		ca = bf
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = dX
	bh = dX
	goto c0
c5:
	ca = 18712896
	goto x
c1:
	m.StepsLeft = b - 1
	ix = Fn8755(m, bh)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto c4
	}
	dZ = ix
	goto c2
c3:
	m.G0 = bg + 16
	d1 = ca
	goto y
aZ:
	if x == 0 {
		goto z
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if iL != 0 {
		goto z
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if d2 == 0 {
		cb = d2
		bp = x
		bq = V
		br = F
		bs = q + 16
		goto k
	}
z:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	d3 = 0
	W = d3
	bi = base.B2i32(iM&1 == d3)
	goto a0
a1:
	if bi != 0 {
		X = W
		bm = x
		bn = V
		bo = bi
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	iO = base.B2i32(bj == 0)
	if bj == 0 {
		X = W
		bm = x
		bn = bj
		bo = iO
		goto d
	}
	iP = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = iP
	aj = bj
	ak = d + 12
	goto a2
a3:
	m.StepsLeft = b - 1
	iR = Fn7354(m, aj, bk, ak)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		h = W
		i = e
		j = q
		k = bk
		l = s
		n = aj
		o = ak
		p = 10
		goto a
	}
	bl = iR
	goto a4
a5:
	d4 = base.B2i32(bl == 0)
	if bl == 0 {
		X = W
		bm = d4
		bn = aj
		bo = ak
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = iU
	d6 = d4
	goto a6
a7:
	d7 = X
	goto a8
a9:
	d8 = q
	goto ba
bb:
	cc = bs + 4
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd != 0 {
		dN = cc
		q = cd
		ba = bp
		ai = bq
		F = br
		goto aO
	}
	d9 = cc
	ea = cd
	goto bc
bd:
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY+12)))
	bu = iZ
	goto be
bf:
	eb = 0
	i1 = m.G1
	if i1 == 2 {
		goto c6
	}
	bv = bu
	ed = eb
c7:
	i8 = m.G1
	if i8 == 2 {
		goto c8
	}
	ee = eb
c9:
	jf = m.G1
	if jf == 0 {
		goto da
	}
	cf = ed
db:
	jh = m.G1
	ef = 0
	if base.B2i32(jh == ef)|base.B2i32(ee == ef) != 0 {
		goto dc
	}
	eg = bv
dd:
	jk = m.G1
	if jk == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ju = m.G1
	if ju == 1 {
		h = bu
		i = e
		j = bt
		k = al
		l = s
		n = am
		o = an
		p = 11
		goto a
	}
	ao = ei
	goto bg
c6:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 8
	i5 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	bv = i6
	ed = i7
	goto c7
df:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bv
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = cf
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	ei = 0
	goto A
c8:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	ee = je
	goto c9
da:
	jg = *(*int32)(unsafe.Add(a, _consts[29]))
	cf = jg
	goto db
dc:
	m.StepsLeft = b - 1
	ji = Fn2958(m, cf, bv)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto df
	}
	eg = ji
	goto dd
de:
	ei = eg
	goto A
bh:
	jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = jw
	goto bi
bj:
	ej = 0
	jy = m.G1
	if jy == 2 {
		goto dg
	}
	cg = bw
	ch = bA
	by = ao
	ek = ej
dh:
	jH = m.G1
	if jH == 2 {
		goto di
	}
	el = ej
dj:
	jO = m.G1
	if jO == 0 {
		goto dk
	}
	ci = ch
	cj = ek
dl:
	jQ = m.G1
	em = 0
	if base.B2i32(jQ == em)|base.B2i32(el == em) != 0 {
		goto dm
	}
	en = by
dn:
	jT = m.G1
	if jT == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	j3 = m.G1
	if j3 == 1 {
		h = bw
		i = e
		j = ao
		k = al
		l = s
		n = am
		o = an
		p = 12
		goto a
	}
	ep = eo
	goto bk
dg:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 16
	jC = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(bx)))
	jE = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	cg = jD
	ch = jE
	by = jF
	ek = jG
	goto dh
dp:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = ck
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cg
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = cj
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 16
	eo = 0
	goto B
di:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	el = jN
	goto dj
dk:
	jP = m.G0
	ap = jP - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ch
	ci = ap + 8
	cj = ap
	goto dl
dm:
	ck = 0
	m.StepsLeft = b - 1
	jR = Fn7369(m, cg, 4075, ck, ci, ck)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		goto dp
	}
	en = jR
	goto dn
do:
	m.G0 = cj + 16
	eo = en
	goto B
bl:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(cl+20)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if !(5 <= uint32(j6)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, j5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, cl)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return ao
bn:
	ew = 1
	m.StepsLeft = b - 1
	Fn8492(m, cm, 0, ew)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == ew {
		h = cm
		i = eq
		j = er
		k = es
		l = et
		n = eu
		o = ev
		p = 13
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e3, e4, e5, e6, e7, bH, e8, e9, fa, cQ, n, aA, fb, fc, fd int32
	var fe, ff, fg, fh, d, fi, fj, aB, c, cR, fk, fl, fm, I, fn, cS int32
	var fo, cT, fp, fq, bI, fr, J, fs, bJ, ft, fu, fv, fw, fx, K, fy int32
	var fz, fA, fB, fC, aC, bK, bL, bM, bN, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, cU, cV, fL, fM, cW, fN, fO, fP, fQ, fR, fS, fT, L, fU, fV int32
	var fW, cX, cY, fX, bO, fY, aD, fZ, bP, f0, f1, f2, f3, f4, cZ, f5 int32
	var f6, aE, c0, f7, f8, f9, ga, gb, gc, gd, c1, ge, c2, s, c3, gf int32
	var gg, gh, c4, gi, gj, bQ, gk, c5, gl, gm, gn, gp, gq, gr, gs, c6 int32
	var gt, gu, gv, c7, gw, c8, gx, gy, gz, c9, da, aF, g, gA, aG, gB int32
	var gC, gD, gE, gF, aH, gG, gH, gI, gJ, e, db, dc, N, gK, gL, gM int32
	var gN, gO, gP, gQ, y, gR, gS, dd, de, aI, bR, gT, df, bS, gU, dg int32
	var gV, gW, p, gX, aJ, gY, aK, dh, di, O, bT, gZ, g0, dj, g1, P int32
	var g2, g3, g4, aL, aM, g5, g6, g7, dk, t, z, A, B, g8, g9, ha int32
	var aN, hb, hc, hd, dl, he, Q, R, S, T, U, hf, hg, hh, hi, hj int32
	var hk, aO, hl, hm, hn, dm, ho, bU, hp, dn, bV, hq, do, hr, hs, V int32
	var ht, dp, hu, hv, hw, bW, hx, aP, hy, bX, hz, hA, hB, hC, hD, W int32
	var hE, hF, hG, hH, hI, aQ, bY, bZ, b0, b1, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, dq, dr, hR, hS, ds, hT, hU, hV, hW, hX, hY, hZ, X, h0 int32
	var h1, h2, dt, h3, b2, h4, aR, h5, b3, h6, h7, h8, h9, ia, du, ib int32
	var ic, aS, dv, id, ie, ig, ih, ii, ij, ik, dw, il, dx, u, dy, im int32
	var in, io, dz, ip, iq, b4, ir, dA, is, it, iu, iv, iw, ix, iy, dB int32
	var iz, iA, iB, dC, iC, dD, iD, iE, dE, b5, aT, iF, aU, iG, iH, iI int32
	var iJ, iK, aV, iL, iM, iN, iO, f, dF, dG, Y, iP, iQ, iR, iS, iT int32
	var iU, iV, C, iW, iX, dH, dI, aW, b6, iY, dJ, b7, iZ, dK, i0, i1 int32
	var q, i2, aX, i3, aY, dL, dM, Z, b8, i4, i5, dN, i6, aa, i7, i8 int32
	var i9, aZ, a0, ja, jb, jc, dO, v, D, E, F, jd, je, jf, a1, jg int32
	var jh, ji, dP, jj, ab, ac, ad, ae, af, jk, jl, jm, jn, jo, jp, a2 int32
	var jq, jr, js, dQ, jt, a3, ju, dR, a4, jv, a5, jw, jx, jy, jz, jA int32
	var b9, jB, jC, jD, ag, dS, dT, jE, jF, jG, jH, jI, jJ, jK, ah, jL int32
	var jM, dU, dV, w, dW, ai, jN, jO, jP, dX, jQ, jR, ca, jS, a6, jT int32
	var aj, jU, jV, dY, jW, a7, jX, dZ, jY, a8, jZ, j0, j1, cb, j2, cc int32
	var j3, j4, j5, a9, ba, bb, j6, j7, j8, j9, ka, kb, cd, kc, kd, ke int32
	var d0, kf, ak, kg, bc, kh, bd, ki, kj, kk, kl, km, ce, kn, ko, kp int32
	var al, d1, d2, kq, kr, ks, kt, ku, kv, kw, am, kx, ky, d3, d4, x int32
	var d5, an, kz, kA, kB, d6, kC, kD, cf, kE, be, kF, ao, kG, kH, d7 int32
	var kI, bf, kJ, d8, kK, bg, kL, kM, kN, cg, kO, ch, kP, kQ, kR, bh int32
	var bi, bj, kS, kT, kU, kV, kW, kX, ci, kY, kZ, k0, d9, k1, bk, k2 int32
	var k3, k4, k5, k6, k7, ap, k8, k9, la, lb, lc, ea, aq, eb, bl, cj int32
	var ld, le, lf, lg, lh, li, lj, bm, lk, ll, ec, bn, ar, lm, as, ln int32
	var ed, ee, lo, lp, ck, lq, ef, bo, lr, ls, bp, bq, lt, eg, lu, lv int32
	var lw, lx, ly, at, lz, lA, lB, lC, lD, br, bs, bt, cl, eh, lE, lF int32
	var lG, lH, lI, lJ, lK, cm, lL, lM, cn, bu, bv, lN, bw, lO, ei, ej int32
	var lP, lQ, co, lR, cp, lS, lT, ek, lU, el, em, lV, en, eo, lW, lX int32
	var lY, lZ, l3, l4, au, l5, l6, l7, ep, eq, l8, er, es, bx, et, l9 int32
	var eu, cq, cr, ma, mb, by, mc, md, me, mf, mg, mh, cs, mi, mj, mk int32
	var bz, ct, cu, ml, mm, mn, mo, mp, mq, mr, ms, ev, mt, mu, mv, mw int32
	var mx, av, my, mz, mA, mB, mC, h, ew, ex, o, cv, mD, mE, mF, mG int32
	var mH, mI, mJ, ey, mK, mL, bA, mM, bB, mN, ez, bC, mO, cw, G, eA int32
	var eB, eC, eD, cx, eE, eF, eG, cy, eH, eI, mP, aw, eJ, mQ, bD, mR int32
	var bE, mS, eK, bF, mT, cz, H, eL, eM, eN, eO, cA, eP, eQ, eR, cB int32
	var eS, eT, mU, ax, eU, cC, cD, mV, eV, mW, mX, eW, mY, mZ, m0, m1 int32
	var m2, m3, m4, ay, m5, m6, m7, eX, m8, cE, m9, eY, na, nb, nc, nd int32
	var ne, nf, cF, ng, nh, ni, cG, nj, eZ, e0, nk, cH, cI, cJ, cK, nl int32
	var nm, nn, no, np, nq, az, nr, ns, nt, e1, nu, cL, nv, cM, nw, nx int32
	var ny, nz, bG, cN, cO, nA, nB, nC, e2, nD, i, j, k, l, nE, nF int32
	var nG, nH, nI, nJ, cP, nK, nL, nM int32
	r = 0
	e3 = m.G1
	if e3 == 2 {
		goto F
	}
	cQ = l0
	n = l1
	aA = l2
G:
	fb = m.G1
	if fb == 2 {
		goto H
	}
	d = r
I:
	fi = m.G1
	if fi == 0 {
		goto J
	}
	c = cQ
	cR = r
K:
	fk = m.G1
	if fk == 0 {
		goto L
	}
	I = aA
M:
	fn = m.G1
	if I != 0 {
		goto N
	}
	cS = 1
O:
	if cS != 0 {
		goto P
	}
	J = I
Q:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	bO = n
S:
	fY = m.G1
	if fY == 0 {
		goto T
	}
	aD = bO
U:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	c8 = aD
W:
	gx = m.G1
	if gx == 0 {
		goto X
	}
	c9 = c8
	da = J
Y:
	aF = c9
	g = da
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	bU = aF
ab:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	bV = bU
ad:
	hq = m.G1
	if hq == 0 {
		goto ae
	}
	V = bV
af:
	ht = m.G1
	if V != 0 {
		goto ag
	}
	dp = 1
ah:
	if dp != 0 {
		goto ai
	}
	aP = V
aj:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	b2 = aP
al:
	h4 = m.G1
	if h4 == 0 {
		goto am
	}
	aR = b2
an:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
	dD = aR
ap:
	iD = m.G1
	if iD == 0 {
		goto aq
	}
	dE = g
ar:
	b5 = dD
	aT = dE
as:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
	a3 = aT
au:
	ju = m.G1
	if ju == 0 {
		goto av
	}
	a4 = b5
aw:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
	ak = a4
ay:
	kg = m.G1
	if kg != 0 {
		goto az
	}
	bc = c + 4
aA:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(d == 9) != 0 {
		goto aB
	}
	bk = bc
aC:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
	cL = ak
aE:
	nv = m.G1
	if nv != 0 {
		goto aF
	}
	cM = base.B2i32(0 <= cL)
aG:
	nw = m.G1
	if nw == 0 {
		goto aH
	}
	bG = c
	cN = cM
	cO = bk
aI:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	nC = m.G1
	if nC == 0 {
		goto aL
	}
	e2 = bG
aM:
	nD = m.G1
	if nD == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	cQ = e8
	n = e9
	aA = fa
	goto G
a:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = l
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = i
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = k
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 12
	m.StepsLeft = b
	return 0
H:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	d = fh
	goto I
J:
	fj = m.G0
	aB = fj - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = n
	c = aB
	cR = base.B2i32(n == 0)
	goto K
L:
	if cR != 0 {
		goto n
	}
	if n&3 != 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(n)))
	if fl&31 == 5 {
		aF = n
		g = aA
		goto Z
	}
n:
	fm = *(*int32)(unsafe.Add(a, _consts[34]))
	I = fm
	goto M
N:
	cS = fn
	goto O
P:
	fo = m.G1
	cT = 0
	if base.B2i32(fo == cT)|base.B2i32(d == cT) != 0 {
		goto aO
	}
	bI = I
aP:
	fr = m.G1
	if fr == 0 {
		goto aQ
	}
aR:
	J = bI
	goto Q
aO:
	m.StepsLeft = b - 1
	fp = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = c
		j = n
		k = I
		l = 0
		goto a
	}
	bI = fp
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[34])) = bI
	goto aR
R:
	bJ = 0
	ft = m.G1
	if ft == 2 {
		goto aS
	}
	aC = n
	bK = J
	bL = bJ
	bM = bJ
	bN = n
aT:
	fD = m.G1
	fE = m.G1
	if fE == 2 {
		goto aU
	}
	cU = bJ
aV:
	if base.B2i32(fD == 0)|base.B2i32(cU == 0) != 0 {
		goto aW
	}
	cW = aC
aX:
	fN = m.G1
	if fN == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cY = 1
	fX = m.G1
	if fX == cY {
		i = c
		j = n
		k = J
		l = cY
		goto a
	}
	bO = cX
	goto S
aS:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 20
	fx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(K)))
	fz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aC = fy
	bK = fz
	bL = fA
	bM = fB
	bN = fC
	goto aT
aZ:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = cV
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bN
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	cX = 0
	goto o
aU:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cU = fK
	goto aV
aW:
	cV = 0
	m.StepsLeft = b - 1
	fL = Fn8528(m, aC, bK, bL, bM, bN, cV)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto aZ
	}
	cW = fL
	goto aX
aY:
	cX = cW
	goto o
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bO
	aD = c + 12
	goto U
V:
	bP = 0
	f0 = m.G1
	if f0 == 2 {
		goto a0
	}
	aE = aD
	c0 = bP
a1:
	f7 = m.G1
	if f7 == 2 {
		goto a2
	}
	c1 = bP
a3:
	ge = m.G1
	if ge == 0 {
		goto a4
	}
	s = c0
	c3 = bP
a5:
	gf = m.G1
	if gf == 0 {
		goto a6
	}
a7:
	gh = m.G1
	c4 = 0
	if base.B2i32(gh == c4)|base.B2i32(c1 == c4) != 0 {
		goto a8
	}
	bQ = s
a9:
	gk = m.G1
	if gk == 0 {
		goto ba
	}
bb:
	c5 = bQ
bc:
	gl = m.G1
	if gl == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gw = m.G1
	if gw == 1 {
		i = c
		j = aD
		k = J
		l = 2
		goto a
	}
	c8 = c7
	goto W
a0:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aE = f5
	c0 = f6
	goto a1
be:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aE
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = s
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	c7 = 0
	goto p
a2:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	c1 = gd
	goto a3
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	s = c2
	c3 = base.B2i32(c2 == 0)
	goto a5
a6:
	if c3 != 0 {
		goto q
	}
	if s&3 != 0 {
		goto q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(s)))
	if gg&31 == 5 {
		c5 = s
		goto bc
	}
q:
	goto a7
a8:
	m.StepsLeft = b - 1
	gi = Fn5985(m, s, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto be
	}
	bQ = gi
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bQ
	goto bb
bd:
	c7 = c5
	goto p
X:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c9 = gz
	da = gy
	goto Y
aa:
	aG = 0
	gB = m.G1
	if gB == 2 {
		goto bf
	}
	e = aF
	db = aG
	dc = aG
	N = aG
bg:
	gK = m.G1
	if gK == 2 {
		goto bh
	}
	y = aG
bi:
	gR = m.G1
	if gR == 0 {
		goto bj
	}
	aI = db
	bR = dc
bk:
	gT = m.G1
	if aI != 0 {
		goto bl
	}
	df = 1
bm:
	bS = 0
	gU = m.G1
	if base.B2i32(gU == bS)|base.B2i32(y == bS) != 0 {
		goto bn
	}
	dg = bS
bo:
	if dg != 0 {
		goto bp
	}
	p = bR
bq:
	gX = m.G1
	if gX != 0 {
		goto br
	}
	aJ = base.B2i32(p&-3 == 0)
bs:
	gY = m.G1
	if gY == 0 {
		goto bt
	}
	O = aJ
	bT = N
bu:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(y == 1) != 0 {
		goto bv
	}
	P = bT
bw:
	g2 = m.G1
	if g2 == 0 {
		goto bx
	}
	aL = O
	aM = p
by:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(y == 2) != 0 {
		goto bz
	}
	dk = e
bA:
	t = dk
	z = aL
	A = aM
	B = P
d:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(y == 3) != 0 {
		goto bB
	}
	aN = t
bC:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(y == 4) != 0 {
		goto bD
	}
	dl = aN
bE:
	he = m.G1
	if he == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ho = m.G1
	if ho == 1 {
		i = c
		j = aF
		k = g
		l = 3
		goto a
	}
	bU = dm
	goto ab
bf:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aH)))
	gH = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	e = gG
	db = gH
	dc = gJ
	N = gI
	goto bg
b:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = U
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Q
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = T
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	dm = 0
	goto r
bh:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	y = gQ
	goto bi
bj:
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = 127
	de = int32(uint32(gS)>>22) & dd
	aI = base.B2i32(de != dd)
	bR = de
	goto bk
bl:
	df = gT
	goto bm
bn:
	dg = df
	goto bo
bp:
	m.StepsLeft = b - 1
	gV = Fn3462(m, e)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		Q = e
		R = aI
		S = bR
		T = N
		U = 0
		goto b
	}
	p = gV
	goto bq
br:
	aJ = aI
	goto bs
bt:
	if aJ != 0 {
		t = e
		z = aJ
		A = p
		B = N
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	if aK == p {
		t = e
		z = aK
		A = p
		B = N
		goto d
	}
	m.StepsLeft = b - 1
	dh = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	di = base.B2i32(dh == 0)
	if dh == 0 {
		t = e
		z = aK
		A = p
		B = di
		goto d
	}
	O = aK
	bT = di
	goto bu
bv:
	m.StepsLeft = b - 1
	g0 = Fn7432(m, e)
	a = m.M
	b = m.StepsLeft
	dj = 1
	g1 = m.G1
	if g1 == dj {
		Q = e
		R = O
		S = p
		T = bT
		U = dj
		goto b
	}
	P = g0
	goto bw
bx:
	if P != 0 {
		t = e
		z = O
		A = p
		B = P
		goto d
	}
	m.StepsLeft = b - 1
	g3 = Fn3469(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g4 = Fn3469(m, O)
	a = m.M
	b = m.StepsLeft
	aL = g4
	aM = g3
	goto by
bz:
	m.StepsLeft = b - 1
	g6 = Fn7456(m, e, aM, aL)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		Q = e
		R = aL
		S = aM
		T = P
		U = 2
		goto b
	}
	dk = g6
	goto bA
bB:
	m.StepsLeft = b - 1
	g9 = Fn4178(m, t)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		Q = t
		R = z
		S = A
		T = B
		U = 3
		goto b
	}
	aN = g9
	goto bC
bD:
	m.StepsLeft = b - 1
	hc = Fn7462(m, aN)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		Q = aN
		R = z
		S = A
		T = B
		U = 4
		goto b
	}
	dl = hc
	goto bE
bF:
	dm = dl
	goto r
ac:
	dn = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(dn))) = bU
	bV = base.B2i32(g == 0)
	goto ad
ae:
	if bV != 0 {
		goto s
	}
	if g&3 != 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	hr = base.B2i32(do&31 == 5)
	if do&31 == 5 {
		b5 = hr
		aT = g
		goto as
	}
s:
	hs = *(*int32)(unsafe.Add(a, _consts[34]))
	V = hs
	goto af
ag:
	dp = ht
	goto ah
ai:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(d == 4) != 0 {
		goto bG
	}
	bW = V
bH:
	hx = m.G1
	if hx == 0 {
		goto bI
	}
bJ:
	aP = bW
	goto aj
bG:
	m.StepsLeft = b - 1
	hv = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		i = c
		j = V
		k = g
		l = 4
		goto a
	}
	bW = hv
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[34])) = bW
	goto bJ
ak:
	bX = 0
	hz = m.G1
	if hz == 2 {
		goto bK
	}
	aQ = g
	bY = aP
	bZ = bX
	b0 = bX
	b1 = g
bL:
	hJ = m.G1
	hK = m.G1
	if hK == 2 {
		goto bM
	}
	dq = bX
bN:
	if base.B2i32(hJ == 0)|base.B2i32(dq == 0) != 0 {
		goto bO
	}
	ds = aQ
bP:
	hT = m.G1
	if hT == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h3 = m.G1
	if h3 == 1 {
		i = c
		j = aP
		k = g
		l = 5
		goto a
	}
	b2 = dt
	goto al
bK:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 20
	hD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	hF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aQ = hE
	bY = hF
	bZ = hG
	b0 = hH
	b1 = hI
	goto bL
bR:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dr
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = b1
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 20
	dt = 0
	goto t
bM:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	dq = hQ
	goto bN
bO:
	dr = 0
	m.StepsLeft = b - 1
	hR = Fn8528(m, aQ, bY, bZ, b0, b1, dr)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto bR
	}
	ds = hR
	goto bP
bQ:
	dt = ds
	goto t
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	aR = c + 12
	goto an
ao:
	b3 = 0
	h6 = m.G1
	if h6 == 2 {
		goto bS
	}
	aS = aR
	dv = b3
bT:
	id = m.G1
	if id == 2 {
		goto bU
	}
	dw = b3
bV:
	il = m.G1
	if il == 0 {
		goto bW
	}
	u = dv
	dy = b3
bX:
	im = m.G1
	if im == 0 {
		goto bY
	}
bZ:
	io = m.G1
	dz = 0
	if base.B2i32(io == dz)|base.B2i32(dw == dz) != 0 {
		goto b0
	}
	b4 = u
b1:
	ir = m.G1
	if ir == 0 {
		goto b2
	}
b3:
	dA = b4
b4:
	is = m.G1
	if is == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iC = m.G1
	if iC == 1 {
		i = c
		j = aR
		k = g
		l = 6
		goto a
	}
	dD = dC
	goto ap
bS:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 8
	ia = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(du)))
	ic = *(*int32)(unsafe.Add(a, uint32(du)+4))
	aS = ib
	dv = ic
	goto bT
b6:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aS
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = u
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 8
	dC = 0
	goto u
bU:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	dw = ik
	goto bV
bW:
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	u = dx
	dy = base.B2i32(dx == 0)
	goto bX
bY:
	if dy != 0 {
		goto v
	}
	if u&3 != 0 {
		goto v
	}
	in = *(*int32)(unsafe.Add(a, uint32(u)))
	if in&31 == 5 {
		dA = u
		goto b4
	}
v:
	goto bZ
b0:
	m.StepsLeft = b - 1
	ip = Fn5985(m, u, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto b6
	}
	b4 = ip
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(aS))) = b4
	goto b3
b5:
	dC = dA
	goto u
aq:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = iE
	goto ar
at:
	aU = 0
	iG = m.G1
	if iG == 2 {
		goto b7
	}
	f = aT
	dF = aU
	dG = aU
	Y = aU
b8:
	iP = m.G1
	if iP == 2 {
		goto b9
	}
	C = aU
ca:
	iW = m.G1
	if iW == 0 {
		goto cb
	}
	aW = dF
	b6 = dG
cc:
	iY = m.G1
	if aW != 0 {
		goto cd
	}
	dJ = 1
ce:
	b7 = 0
	iZ = m.G1
	if base.B2i32(iZ == b7)|base.B2i32(C == b7) != 0 {
		goto cf
	}
	dK = b7
cg:
	if dK != 0 {
		goto ch
	}
	q = b6
ci:
	i2 = m.G1
	if i2 != 0 {
		goto cj
	}
	aX = base.B2i32(q&-3 == 0)
ck:
	i3 = m.G1
	if i3 == 0 {
		goto cl
	}
	Z = aX
	b8 = Y
cm:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(C == 1) != 0 {
		goto cn
	}
	aa = b8
co:
	i7 = m.G1
	if i7 == 0 {
		goto cp
	}
	aZ = Z
	a0 = q
cq:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(C == 2) != 0 {
		goto cr
	}
	dO = f
cs:
	v = dO
	D = aZ
	E = a0
	F = aa
e:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(C == 3) != 0 {
		goto ct
	}
	a1 = v
cu:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(C == 4) != 0 {
		goto cv
	}
	dP = a1
cw:
	jj = m.G1
	if jj == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jt = m.G1
	if jt == 1 {
		i = c
		j = b5
		k = aT
		l = 7
		goto a
	}
	a3 = dQ
	goto au
b7:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 16
	iK = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(aV)))
	iM = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	f = iL
	dF = iM
	dG = iO
	Y = iN
	goto b8
c:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = af
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ae
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 16
	dQ = 0
	goto w
b9:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	C = iV
	goto ca
cb:
	iX = *(*int32)(unsafe.Add(a, uint32(f)))
	dH = 127
	dI = int32(uint32(iX)>>22) & dH
	aW = base.B2i32(dI != dH)
	b6 = dI
	goto cc
cd:
	dJ = iY
	goto ce
cf:
	dK = dJ
	goto cg
ch:
	m.StepsLeft = b - 1
	i0 = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		ab = f
		ac = aW
		ad = b6
		ae = Y
		af = 0
		goto c
	}
	q = i0
	goto ci
cj:
	aX = aW
	goto ck
cl:
	if aX != 0 {
		v = f
		D = aX
		E = q
		F = Y
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	if aY == q {
		v = f
		D = aY
		E = q
		F = Y
		goto e
	}
	m.StepsLeft = b - 1
	dL = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	dM = base.B2i32(dL == 0)
	if dL == 0 {
		v = f
		D = aY
		E = q
		F = dM
		goto e
	}
	Z = aY
	b8 = dM
	goto cm
cn:
	m.StepsLeft = b - 1
	i5 = Fn7432(m, f)
	a = m.M
	b = m.StepsLeft
	dN = 1
	i6 = m.G1
	if i6 == dN {
		ab = f
		ac = Z
		ad = q
		ae = b8
		af = dN
		goto c
	}
	aa = i5
	goto co
cp:
	if aa != 0 {
		v = f
		D = Z
		E = q
		F = aa
		goto e
	}
	m.StepsLeft = b - 1
	i8 = Fn3469(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i9 = Fn3469(m, Z)
	a = m.M
	b = m.StepsLeft
	aZ = i9
	a0 = i8
	goto cq
cr:
	m.StepsLeft = b - 1
	jb = Fn7456(m, f, a0, aZ)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		ab = f
		ac = aZ
		ad = a0
		ae = aa
		af = 2
		goto c
	}
	dO = jb
	goto cs
ct:
	m.StepsLeft = b - 1
	je = Fn4178(m, v)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		ab = v
		ac = D
		ad = E
		ae = F
		af = 3
		goto c
	}
	a1 = je
	goto cu
cv:
	m.StepsLeft = b - 1
	jh = Fn7462(m, a1)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		ab = a1
		ac = D
		ad = E
		ae = F
		af = 4
		goto c
	}
	dP = jh
	goto cw
cx:
	dQ = dP
	goto w
av:
	dR = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(dR))) = a3
	a4 = c + 8
	goto aw
ax:
	a5 = 0
	jw = m.G1
	if jw == 2 {
		goto cy
	}
	ag = a4
	dS = a5
	dT = a5
cz:
	jE = m.G1
	if jE == 2 {
		goto cA
	}
	ah = a5
cB:
	jL = m.G1
	if jL == 0 {
		goto cC
	}
	w = dS
	dW = a5
	ai = dT
cD:
	jN = m.G1
	if jN == 0 {
		goto cE
	}
cF:
	jP = m.G1
	dX = 0
	if base.B2i32(jP == dX)|base.B2i32(ah == dX) != 0 {
		goto cG
	}
	ca = w
cH:
	jS = m.G1
	if jS == 0 {
		goto cI
	}
cJ:
	a6 = ca
cK:
	jT = m.G1
	if jT != 0 {
		goto cL
	}
	aj = ai + 12
cM:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(ah == 1) != 0 {
		goto cN
	}
	a7 = a6
cO:
	jX = m.G1
	if jX == 0 {
		goto cP
	}
	a8 = a7
cQ:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(ah == 2) != 0 {
		goto cR
	}
cS:
	j1 = m.G1
	if j1 == 0 {
		goto cT
	}
	cb = a8
cU:
	j2 = m.G1
	if j2 == 0 {
		goto cV
	}
	cc = cb
cW:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(ah == 3) != 0 {
		goto cX
	}
cY:
	j5 = m.G1
	if j5 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kf = m.G1
	if kf == 1 {
		i = c
		j = a4
		k = a3
		l = 8
		goto a
	}
	ak = d0
	goto ay
cy:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 12
	jA = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(b9)))
	jC = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ag = jB
	dS = jC
	dT = jD
	goto cz
f:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = bb
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = a9
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ai
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 12
	d0 = 0
	goto x
cA:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ah = jK
	goto cB
cC:
	jM = m.G0
	dU = jM - 16
	m.G0 = dU
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = dV
	dW = base.B2i32(dV == 0)
	ai = dU
	goto cD
cE:
	if dW != 0 {
		goto y
	}
	if w&3 != 0 {
		goto y
	}
	jO = *(*int32)(unsafe.Add(a, uint32(w)))
	if jO&31 == 5 {
		a6 = w
		goto cK
	}
y:
	goto cF
cG:
	m.StepsLeft = b - 1
	jQ = Fn5985(m, w, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		a9 = ag
		ba = w
		bb = 0
		goto f
	}
	ca = jQ
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca
	goto cJ
cL:
	aj = ag
	goto cM
cN:
	m.StepsLeft = b - 1
	jV = Fn7504(m, a6, aj)
	a = m.M
	b = m.StepsLeft
	dY = 1
	jW = m.G1
	if jW == dY {
		a9 = aj
		ba = a6
		bb = dY
		goto f
	}
	a7 = jV
	goto cO
cP:
	if a7 != 0 {
		cb = a7
		goto cU
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[5]))
	jY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if jY != 0 {
		cc = dZ
		goto cW
	}
	a8 = dZ
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn3887(m, a8, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		a9 = aj
		ba = a8
		bb = 2
		goto f
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.G0 = ai + 16
	d0 = cb
	goto x
cX:
	m.StepsLeft = b - 1
	Fn3887(m, cc, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		a9 = aj
		ba = cc
		bb = 3
		goto f
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bc = a3
	goto aA
aB:
	bd = 0
	ki = m.G1
	if ki == 2 {
		goto c0
	}
	al = bc
	d1 = bd
	d2 = bd
c1:
	kq = m.G1
	if kq == 2 {
		goto c2
	}
	am = bd
c3:
	kx = m.G1
	if kx == 0 {
		goto c4
	}
	x = d1
	d5 = bd
	an = d2
c5:
	kz = m.G1
	if kz == 0 {
		goto c6
	}
c7:
	kB = m.G1
	d6 = 0
	if base.B2i32(kB == d6)|base.B2i32(am == d6) != 0 {
		goto c8
	}
	cf = x
c9:
	kE = m.G1
	if kE == 0 {
		goto da
	}
db:
	be = cf
dc:
	kF = m.G1
	if kF != 0 {
		goto dd
	}
	ao = an + 12
de:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(am == 1) != 0 {
		goto df
	}
	bf = be
dg:
	kJ = m.G1
	if kJ == 0 {
		goto dh
	}
	bg = bf
di:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(am == 2) != 0 {
		goto dj
	}
dk:
	kN = m.G1
	if kN == 0 {
		goto dl
	}
	cg = bg
dm:
	kO = m.G1
	if kO == 0 {
		goto dn
	}
	ch = cg
do:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(am == 3) != 0 {
		goto dp
	}
dq:
	kR = m.G1
	if kR == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k1 = m.G1
	if k1 == 1 {
		i = c
		j = ak
		k = bc
		l = 9
		goto a
	}
	bk = d9
	goto aC
c0:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 12
	km = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(ce)))
	ko = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	al = kn
	d1 = ko
	d2 = kp
	goto c1
g:
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = bj
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 4
	kX = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bh
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = an
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 12
	d9 = 0
	goto z
c2:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	am = kw
	goto c3
c4:
	ky = m.G0
	d3 = ky - 16
	m.G0 = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(al)))
	x = d4
	d5 = base.B2i32(d4 == 0)
	an = d3
	goto c5
c6:
	if d5 != 0 {
		goto A
	}
	if x&3 != 0 {
		goto A
	}
	kA = *(*int32)(unsafe.Add(a, uint32(x)))
	if kA&31 == 5 {
		be = x
		goto dc
	}
A:
	goto c7
c8:
	m.StepsLeft = b - 1
	kC = Fn5985(m, x, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		bh = al
		bi = x
		bj = 0
		goto g
	}
	cf = kC
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	goto db
dd:
	ao = al
	goto de
df:
	m.StepsLeft = b - 1
	kH = Fn7504(m, be, ao)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	kI = m.G1
	if kI == d7 {
		bh = ao
		bi = be
		bj = d7
		goto g
	}
	bf = kH
	goto dg
dh:
	if bf != 0 {
		cg = bf
		goto dm
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[5]))
	kK = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if kK != 0 {
		ch = d8
		goto do
	}
	bg = d8
	goto di
dj:
	m.StepsLeft = b - 1
	Fn3887(m, bg, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		bh = ao
		bi = bg
		bj = 2
		goto g
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	m.G0 = an + 16
	d9 = cg
	goto z
dp:
	m.StepsLeft = b - 1
	Fn3887(m, ch, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		bh = ao
		bi = ch
		bj = 3
		goto g
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	k3 = m.G1
	if k3 == 2 {
		goto ds
	}
	ea = r
	aq = bk
	eb = r
	bl = r
	cj = ak
dt:
	ld = m.G1
	if ld == 2 {
		goto du
	}
	bm = r
dv:
	lk = m.G1
	if lk == 0 {
		goto dw
	}
	bn = ea
	ar = eb
dx:
	lm = m.G1
	if lm == 0 {
		goto dy
	}
	as = bn
dz:
	ln = m.G1
	ed = 0
	if base.B2i32(ln == ed)|base.B2i32(bm == ed) != 0 {
		goto dA
	}
	ck = aq
dB:
	lq = m.G1
	if lq == 0 {
		es = as
		bx = ck
		et = bl
		goto dC
	}
	ef = as
	bo = ck
dD:
	lr = m.G1
	if lr == 0 {
		goto dE
	}
	bp = ef
	bq = bl
dF:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(bm == 1) != 0 {
		goto dG
	}
	er = bo
dH:
	es = bp
	bx = er
	et = bq
dC:
	l9 = m.G1
	if l9 == 0 {
		goto dI
	}
	cq = es
	cr = et
dJ:
	ma = m.G1
	if ma == 0 {
		goto dK
	}
	by = cq
dL:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(bm == 2) != 0 {
		goto dM
	}
	eZ = by
dN:
	e0 = eZ
dO:
	nk = m.G1
	if nk == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nu = m.G1
	if nu == 1 {
		i = c
		j = ak
		k = bk
		l = 10
		goto a
	}
	cL = e1
	goto aE
ds:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 20
	k7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	k9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	la = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ea = k9
	aq = lc
	eb = la
	bl = lb
	cj = k8
	goto dt
l:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = cK
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cj
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = cJ
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 20
	e1 = 0
	goto B
du:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	bm = lj
	goto dv
dw:
	ll = m.G0
	ec = ll - 16
	m.G0 = ec
	bn = 0
	ar = ec
	goto dx
dy:
	if bn != 0 {
		ef = bn
		bo = aq
		goto dD
	}
	as = ar + 12
	goto dz
dA:
	ee = 1
	m.StepsLeft = b - 1
	lo = Fn9616(m, aq, as, 18893972, 18893976, ee)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == ee {
		cH = as
		cI = aq
		cJ = bl
		cK = 0
		goto l
	}
	ck = lo
	goto dB
dE:
	ls = *(*int32)(unsafe.Add(a, _consts[36]))
	bp = ar + 12
	bq = ls
	goto dF
dG:
	eg = 0
	lu = m.G1
	if lu == 2 {
		goto dQ
	}
	br = bo
	bs = bp
	bt = 18893972
	cl = bq
	eh = eg
dR:
	lE = m.G1
	if lE == 2 {
		goto dS
	}
	cm = eg
dT:
	lL = m.G1
	if lL == 0 {
		goto dU
	}
	bu = cl
	bv = eh
dV:
	lN = m.G1
	if lN == 0 {
		goto dW
	}
	bw = bu
dX:
	lO = m.G1
	ei = 0
	if base.B2i32(lO == ei)|base.B2i32(cm == ei) != 0 {
		goto dY
	}
	co = bw
dZ:
	lR = m.G1
	if lR == 0 {
		em = co
		goto d0
	}
	cp = co
d1:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(cm == 1) != 0 {
		goto d2
	}
	el = cp
d3:
	em = el
d0:
	lV = m.G1
	if lV == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eq = 1
	l8 = m.G1
	if l8 == eq {
		cH = bp
		cI = bo
		cJ = bq
		cK = eq
		goto l
	}
	er = ep
	goto dH
dQ:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 20
	ly = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(at)))
	lA = *(*int32)(unsafe.Add(a, uint32(at)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(at)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(at)+16))
	lD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	br = lz
	bs = lD
	bt = lA
	cl = lB
	eh = lC
	goto dR
D:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = eo
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 + 4
	l4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bv
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 20
	ep = 0
	goto C
dS:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	cm = lK
	goto dT
dU:
	lM = m.G0
	cn = lM - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = cl
	bu = 0
	bv = cn
	goto dV
dW:
	if bu != 0 {
		cp = bu
		goto d1
	}
	bw = bv + 12
	goto dX
dY:
	ej = 0
	m.StepsLeft = b - 1
	lP = Fn9616(m, br, bs, bt, bw, ej)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		en = bw
		eo = ej
		goto D
	}
	co = lP
	goto dZ
d2:
	m.StepsLeft = b - 1
	lT = Fn9636(m, br, bs, bt)
	a = m.M
	b = m.StepsLeft
	ek = 1
	lU = m.G1
	if lU == ek {
		en = cp
		eo = ek
		goto D
	}
	el = lT
	goto d3
d4:
	m.G0 = bv + 16
	ep = em
	goto C
dI:
	eu = -1
	cq = eu
	cr = base.B2i32(bx != eu)
	goto dJ
dK:
	if cr != 0 {
		mb = *(*int32)(unsafe.Add(a, _consts[37]))
		by = mb
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 44
	e0 = cq
	goto dO
dM:
	md = m.G1
	if md == 2 {
		goto d5
	}
	bz = by
	ct = bx
	cu = cj
d6:
	ml = m.G1
	mm = m.G1
	if mm == 2 {
		goto d7
	}
	ev = 0
d8:
	if base.B2i32(ml == 0)|base.B2i32(ev == 0) != 0 {
		goto d9
	}
	cE = bz
ea:
	m9 = m.G1
	if m9 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	nj = m.G1
	if nj == 1 {
		cH = by
		cI = bx
		cJ = cr
		cK = 2
		goto l
	}
	eZ = cG
	goto dN
d5:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 12
	mh = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(cs)))
	mj = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	bz = mk
	ct = mj
	cu = mi
	goto d6
ec:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = 0
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cu
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = bz
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 12
	cG = 0
	goto m
d7:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	ev = ms
	goto d8
d9:
	mt = m.G1
	if mt == 2 {
		goto ed
	}
	h = cu
	ew = r
	ex = r
	o = bz
	cv = ct
ee:
	mD = m.G1
	if mD == 2 {
		goto ef
	}
	ey = r
eg:
	mK = m.G1
	if mK == 0 {
		goto eh
	}
	cC = ew
	cD = ex
ei:
	mV = m.G1
	eV = 0
	if base.B2i32(mV == eV)|base.B2i32(ey == eV) != 0 {
		goto ej
	}
	eW = h
ek:
	mY = m.G1
	if mY == 0 {
		eX = eW & 65535
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m8 = m.G1
	if m8 == 1 {
		goto ec
	}
	cE = eX
	goto ea
ed:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 20
	mx = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(av)))
	mz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(av)+16))
	h = my
	ew = mC
	ex = mB
	o = mA
	cv = mz
	goto ee
el:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = 0
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = h
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = cC
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 20
	eX = 0
	goto E
ef:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	ey = mJ
	goto eg
eh:
	if h&3 == 0 {
		G = h
		goto h
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if mL == 0 {
		goto em
	}
	bA = h + 1
	if bA&3 == 0 {
		G = bA
		goto h
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if mM == 0 {
		aw = bA
		goto i
	}
	bB = h + 2
	if bB&3 == 0 {
		G = bB
		goto h
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if mN == 0 {
		aw = bB
		goto i
	}
	ez = 3
	bC = h + ez
	if bC&ez == 0 {
		G = bC
		goto h
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if mO == 0 {
		aw = bC
		goto i
	}
	cw = h + 4
	if cw&3 != 0 {
		aw = cw
		goto i
	}
	G = cw
h:
	eA = G - 5
	eB = G - 4
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = 4
	eD = eA + eC
	cx = eB + eC
	eE = *(*int32)(unsafe.Add(a, uint32(cx)))
	eF = -2139062144
	if (16843008-eE|eE)&eF == eF {
		eA = eD
		eB = cx
		goto en
	}
	eG = eD
	cy = cx
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = 1
	eI = eG + eH
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if mP != 0 {
		eG = eI
		cy = cy + eH
		goto eo
	}
	aw = eI
i:
	eJ = aw - h
ep:
	if o&3 == 0 {
		H = o
		goto j
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mQ == 0 {
		goto eq
	}
	bD = o + 1
	if bD&3 == 0 {
		H = bD
		goto j
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if mR == 0 {
		ax = bD
		goto k
	}
	bE = o + 2
	if bE&3 == 0 {
		H = bE
		goto j
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if mS == 0 {
		ax = bE
		goto k
	}
	eK = 3
	bF = o + eK
	if bF&eK == 0 {
		H = bF
		goto j
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if mT == 0 {
		ax = bF
		goto k
	}
	cz = o + 4
	if cz&3 != 0 {
		ax = cz
		goto k
	}
	H = cz
j:
	eL = H - 5
	eM = H - 4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 4
	eO = eL + eN
	cA = eM + eN
	eP = *(*int32)(unsafe.Add(a, uint32(cA)))
	eQ = -2139062144
	if (16843008-eP|eP)&eQ == eQ {
		eL = eO
		eM = cA
		goto er
	}
	eR = eO
	cB = cA
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 1
	eT = eR + eS
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if mU != 0 {
		eR = eT
		cB = cB + eS
		goto es
	}
	ax = eT
k:
	eU = ax - o
et:
	cC = eJ
	cD = eU
	goto ei
em:
	eJ = 0
	goto ep
eq:
	eU = 0
	goto et
ej:
	m.StepsLeft = b - 1
	mW = m.Wasi_snapshot_preview1.Path_symlink(m, h, cC, cv, o, cD)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		goto el
	}
	eW = mW
	goto ek
eb:
	eY = 0
	if cE == eY {
		cG = eY
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cE
	cG = -1
	goto m
dP:
	m.G0 = ar + 16
	e1 = e0
	goto B
aF:
	cM = cL
	goto aG
aH:
	if cM != 0 {
		e2 = c
		goto aM
	}
	nx = *(*int32)(unsafe.Add(a, _consts[38]))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = nz
	cN = nx
	cO = ny
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4323(m, 16851670, cN, cO, bG)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		i = bG
		j = cN
		k = cO
		l = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.G0 = e2 + 16
	m.StepsLeft = b
	return 1
}
func Fn4405(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ch, ci, cj, ck, cl, v, cm, cn, co, cp, cq, cr, d, b, aP int32
	var ac, ad, aQ, cs, ct, cu, cv, cw, cx, cy, j, cz, cA, aR, cB, ae int32
	var k, cC, cD, cE, aS, cF, cG, aT, cH, cI, K, aU, cJ, aV, cK, cL int32
	var aW, aX, cM, cN, cO, aY, L, aZ, cP, cQ, cR, cS, a0, a1, cT, af int32
	var B, cU, a2, ag, a3, a4, ah, a5, a6, e, ai, a7, l, g, a8, a9 int32
	var cV, cW, cX, aj, ba, bb, cY, ak, bc, bd, cZ, be, bf, bg, c0, bh int32
	var c1, C, bi, N, c2, bj, O, c3, bk, bl, c4, bm, c5, bn, c6, bo int32
	var al, bp, bq, c7, w, br, bs, bt, am, c8, x, bu, D, bv, c9, an int32
	var bw, da, E, bx, P, db, by, bz, Q, dc, bA, bB, dd, bC, de, bD int32
	var df, dg, bE, dh, bF, bG, di, bH, dj, bI, dk, R, dl, bJ, dm, dn int32
	var F, do, dp, S, G, dq, dr, bK, ds, T, dt, du, dv, dw, U, ao int32
	var V, dx, dy, bL, dz, dA, H, I, y, dB, dC, ap, dD, bM, h, f int32
	var aq, dE, dF, ar, dG, bN, bO, dH, dI, bP, bQ, z, as, bR, bS, W int32
	var dJ, n, at, bT, o, dK, bU, bV, J, bW, bX, dL, bY, bZ, X, au int32
	var av, dM, dN, aw, ax, ay, az, aA, dO, aB, aC, aD, Y, aE, dP, b0 int32
	var dQ, dR, dS, dT, dU, b1, dV, dW, aF, b2, dX, dY, dZ, d0, d1, d2 int32
	var d3, b3, d4, d5, Z, d6, aG, aH, d7, b4, d8, d9, ea, eb, ec, ed int32
	var ee, ef, b5, eg, eh, ei, ej, ek, aI, aJ, aa, aK, aL, el, b6, em int32
	var en, eo, ep, eq, b7, er, es, aM, b8, et, eu, ev, ew, ex, ey, ez int32
	var b9, eA, eB, ab, eC, aN, aO, eD, ca, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, cb, eM, eN, eO, eP, eQ, cc, cd, ce, cf, cg, eR, eS, eT, p int32
	var q, r, s, t, u, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	i = 0
	ch = m.G1
	if ch == 2 {
		goto k
	}
	d = l0
	b = l1
	aP = i
	ac = i
	ad = i
	aQ = i
l:
	cs = m.G1
	if cs == 2 {
		goto m
	}
	j = i
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	ae = aP
	k = aQ
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	e = ae
	ai = i
	a7 = i
	l = ac
	g = ad
	a8 = i
	a9 = i
r:
	cV = m.G1
	if cV == 0 {
		goto s
	}
	R = e
t:
	dl = m.G1
	bJ = 0
	if base.B2i32(dl == bJ)|base.B2i32(j == bJ) != 0 {
		goto u
	}
	F = b
v:
	do = m.G1
	if do == 0 {
		goto w
	}
	S = d
	G = R
x:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	T = S
z:
	dt = m.G1
	if dt == 0 {
		goto A
	}
B:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	U = T
	ao = F
	V = G
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
H:
	H = U
	I = ao
	y = V
b:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	bM = y
J:
	h = H
	f = I
	aq = bM
d:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	X = h
	au = aq
	av = l
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	aw = X
	ax = f
	ay = au
	az = av
	aA = g
e:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	aB = aw
	aC = ax
	aD = ay
	Y = az
	aE = aA
P:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	aI = aB
	aJ = aC
	aa = aD
	aK = Y
	aL = aE
T:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	cc = aI
	cd = aJ
	ce = aa
	cf = aK
	cg = aL
X:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	eT = m.G1
	if eT == 0 {
		goto aa
	}
	m.StepsLeft = c
	return
k:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+20))
	d = cm
	b = cn
	aP = co
	ac = cp
	ad = cr
	aQ = cq
	goto l
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = u
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 24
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
	j = cy
	goto n
o:
	cA = m.G0
	aR = cA - 528
	m.G0 = aR
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ae = base.B2i32(cB == 0)
	k = aR
	goto p
q:
	if ae != 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+36)))
	if cE == d {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	cF = base.B2i32(aS&128 == 0)
	if aS&128 == 0 {
		aw = d
		ax = b
		ay = cF
		az = ac
		aA = ad
		goto e
	}
f:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cG&128 == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+780)))
	switch aT {
	case 0, 10:
		goto c
	default:
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if cH&1 == 0 {
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cI&1 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aU = K + 28
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = 8
	cK = cJ | aV
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cK)
	e3 = *(*int64)(unsafe.Add(a, uint32(K+aV)))
	cL = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aW = base.I32_wrap_i64(int64(uint64(e3*base.I64_extend_i32_u(b-cL)) >> 48))
	aX = int32(uint32(aW)>>3)&8188 + K + 1596
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = int32(int64(cM) | int64(int32(1)<<(uint(aW)%32)))
c:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d+776))))
	if cN != 1 {
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cO&32 != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+780)))
	L = *(*int32)(unsafe.Add(a, uint32(aY&-65536)))
	aZ = L + 28
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cQ = cP | 2
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cQ)
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(d+776))) = uint8(cR)
	e4 = *(*int64)(unsafe.Add(a, uint32(L+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(L+4)))
	a0 = base.I32_wrap_i64(int64(uint64(e4*base.I64_extend_i32_u(aY-cS)) >> 48))
	a1 = int32(uint32(a0)>>3)&8188 + L + 1084
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(cT) | int64(int32(1)<<(uint(a0)%32)))
g:
	af = b & -65536
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	e5 = *(*int64)(unsafe.Add(a, uint32(B+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(B+4)))
	a2 = base.I32_wrap_i64(int64(uint64(e5*base.I64_extend_i32_u(b-cU)) >> 48))
	ag = int32(1) << (uint(a2) % 32)
	a3 = int32(uint32(a2) >> 5)
	a4 = a3<<2 + B + 316
	ah = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ag&ah != 0 {
		aw = d
		ax = b
		ay = B
		az = ah
		aA = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = int32(int64(ag) | int64(ah))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = a5 & 31
	e = B
	ai = a5
	a7 = ag
	l = a6
	g = af
	a8 = a3
	a9 = base.B2i32(a6 == 0)
	goto r
s:
	if a9 != 0 {
		R = k + 272
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a8<<2+e+60)))
	if cW&a7 != 0 {
		U = d
		ao = b
		V = e
		goto F
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if cX == 0 {
		h = d
		f = b
		aq = e
		goto d
	}
	if ai&32 == 0 {
		goto ab
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if dg&8 != 0 {
		H = d
		I = b
		y = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	fa = *(*int64)(unsafe.Add(a, uint32(bE+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = base.I32_wrap_i64(int64(uint64(fa*base.I64_extend_i32_u(b-dh)) >> 48))
	bG = e + int32(uint32(bF)>>3)&8188 + 572
	di = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = int32(int64(di) | int64(bH<<(uint(bF)%32)))
	dj = *(*int32)(unsafe.Add(a, uint32(e+36)))
	bI = dj + 804
	dk = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dk + bH
	H = d
	I = b
	y = e
	goto b
ab:
	if base.B2i32(ai&30 != 2)&base.B2i32(l != 28) == 0 {
		goto ac
	}
	bo = b & -65536
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = al + 2108
	e8 = *(*int64)(unsafe.Add(a, uint32(al+8)))
	bq = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(al+bq)))
	w = base.I32_wrap_i64(int64(uint64(e8*base.I64_extend_i32_u(b-c7)) >> 48))
	br = 2
	bs = int32(uint32(w) >> (uint(br) % 32))
	bt = bp + bs&16376
	am = bp + (bs|bq)&16380
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	x = 1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	D = int32(uint32(c8)>>(uint(w)%32))<<(uint(x)%32)&br | int32(uint32(bu)>>(uint(w)%32))&x + x
	bv = base.I32_rotl(int32(-2), w)
	*(*int32)(unsafe.Add(a, uint32(bt))) = int32(int64(D&x<<(uint(w)%32)) | int64(bu&bv))
	c9 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(c9&bv) | int64(int32(uint32(D)>>(uint(x)%32))&x<<(uint(w)%32)))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an&256 != 0 {
		goto ad
	}
	if D == 3 {
		goto ae
	}
	bz = an & -289
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
h:
	if D == 3 {
		goto ag
	}
ah:
	H = d
	I = b
	y = e
	goto b
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	ba = aj + 2108
	e6 = *(*int64)(unsafe.Add(a, uint32(aj+8)))
	bb = 4
	cY = *(*int32)(unsafe.Add(a, uint32(aj+bb)))
	ak = base.I32_wrap_i64(int64(uint64(e6*base.I64_extend_i32_u(b-cY)) >> 48))
	bc = int32(uint32(ak) >> 2)
	bd = ba + bc&16376
	cZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = base.I32_rotl(int32(-2), ak)
	bf = int32(1) << (uint(ak) % 32)
	*(*int32)(unsafe.Add(a, uint32(bd))) = int32(int64(cZ&be) | int64(bf))
	bg = ba + (bc|bb)&16380
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = int32(int64(c0&be) | int64(bf))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh&256 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bh | 32
i:
	O = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	e7 = *(*int64)(unsafe.Add(a, uint32(O+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bk = base.I32_wrap_i64(int64(uint64(e7*base.I64_extend_i32_u(b-c3)) >> 48))
	bl = O + int32(uint32(bk)>>3)&8188 + 572
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = int32(int64(c4) | int64(bm<<(uint(bk)%32)))
	c5 = *(*int32)(unsafe.Add(a, uint32(O+36)))
	bn = c5 + 804
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = c6 + bm
	H = d
	I = b
	y = e
	goto b
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	C = c1
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bi = C&-33 | 32
	if bi == C {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	c2 = base.B2i32(N == C)
	if N == C {
		goto ak
	}
	bj = N
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	if c2 == 0 {
		C = N
		goto aj
	}
	goto i
ak:
	bj = bi
	goto al
ad:
	if D == 3 {
		goto am
	}
	bw = 0
an:
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	E = da
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = E&-33 | bw
	if bx == E {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	db = base.B2i32(E == P)
	if E == P {
		goto ap
	}
	by = P
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	if db == 0 {
		E = P
		goto ao
	}
	goto h
am:
	bw = 32
	goto an
ap:
	by = bx
	goto aq
ae:
	bz = an | 32
	goto af
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(bo)))
	e9 = *(*int64)(unsafe.Add(a, uint32(Q+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bA = base.I32_wrap_i64(int64(uint64(e9*base.I64_extend_i32_u(b-dc)) >> 48))
	bB = Q + int32(uint32(bA)>>3)&8188 + 572
	dd = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = int32(int64(dd) | int64(bC<<(uint(bA)%32)))
	de = *(*int32)(unsafe.Add(a, uint32(Q+36)))
	bD = de + 804
	df = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = df + bC
	goto ah
u:
	m.StepsLeft = c - 1
	dm = Fn4494(m, R, 256, b)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		p = d
		q = b
		r = R
		s = l
		t = g
		u = 0
		goto a
	}
	F = dm
	goto v
w:
	dp = *(*int32)(unsafe.Add(a, uint32(d+780)))
	S = dp
	G = k + 16
	goto x
y:
	m.StepsLeft = c - 1
	dr = Fn4494(m, G, 256, S)
	a = m.M
	c = m.StepsLeft
	bK = 1
	ds = m.G1
	if ds == bK {
		p = S
		q = F
		r = G
		s = l
		t = g
		u = bK
		goto a
	}
	T = dr
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	goto B
C:
	m.StepsLeft = c - 1
	Fn3907(m, 16959938, k)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = T
		q = F
		r = G
		s = l
		t = g
		u = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dy = *(*int32)(unsafe.Add(a, uint32(V+36)))
	bL = dy + 800
	dz = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dz + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U+12))))
	if dA == 0 {
		h = U
		f = ao
		aq = V
		goto d
	}
	goto H
I:
	dC = *(*int32)(unsafe.Add(a, uint32(y+36)))
	ap = dC + 504
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD + 1
	bM = ap
	goto J
K:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1400))))
	if dF == 1 {
		goto ar
	}
as:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bP = 0
	bQ = base.B2i32(dI&2 == bP)
	if bQ == bP {
		goto at
	}
	bY = bQ
	bZ = l
au:
	X = h + 480
	au = bY
	av = bZ
	goto L
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	fb = *(*int64)(unsafe.Add(a, uint32(ar+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	bN = base.I32_wrap_i64(int64(uint64(fb*base.I64_extend_i32_u(f-dG)) >> 48))
	bO = ar + int32(uint32(bN)>>3)&8188 + 828
	dH = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = int32(int64(dH) | int64(int32(1)<<(uint(bN)%32)))
	goto as
at:
	z = *(*int32)(unsafe.Add(a, uint32(h+1328)))
	if z == 0 {
		goto av
	}
	as = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = base.B2i32(uint32(as) <= uint32(bR))
	if bS == 0 {
		goto aw
	}
	if as == 0 {
		n = 1
		goto j
	}
	W = as << 1
	dJ = base.B2i32(1073741824 <= uint32(W))
	if 1073741824 <= uint32(W) {
		aB = h
		aC = f
		aD = dJ
		Y = W
		aE = g
		goto P
	}
	n = W
j:
	at = n << 2
	bT = at + 8
	if uint32(bT) < uint32(at) {
		aI = h
		aJ = f
		aa = at
		aK = n
		aL = g
		goto T
	}
	m.StepsLeft = c - 1
	o = Fn9754(m, z, bT)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		cc = h
		cd = f
		ce = o
		cf = n
		cg = g
		goto X
	}
	if z != 0 {
		goto ax
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	bV = bU
ay:
	*(*int32)(unsafe.Add(a, uint32(h+1328))) = o
	*(*int32)(unsafe.Add(a, uint32(o+4))) = n
	J = o
	bW = bV
	bX = n
az:
	*(*int32)(unsafe.Add(a, uint32(bW<<2+J+8))) = f
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = dL + 1
	bY = J
	bZ = bX
	goto au
av:
	n = 1
	goto j
aw:
	J = z
	bW = bR
	bX = bS
	goto az
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	bV = dK
	goto ay
M:
	m.StepsLeft = c - 1
	Fn4438(m, X, f)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = X
		q = f
		r = au
		s = av
		t = g
		u = 3
		goto a
	}
	goto N
O:
	m.G0 = k + 528
	m.StepsLeft = c
	return
Q:
	b0 = 0
	dQ = m.G1
	if dQ == 2 {
		goto aA
	}
	aF = Y
	b2 = b0
aB:
	dX = m.G1
	if dX == 2 {
		goto aC
	}
	b3 = b0
aD:
	d4 = m.G1
	if d4 == 0 {
		goto aE
	}
	aG = aF
	aH = b2
aF:
	d7 = m.G1
	b4 = 0
	if base.B2i32(d7 == b4)|base.B2i32(b3 == b4) != 0 {
		goto aG
	}
aH:
	d9 = m.G1
	if d9 == 0 {
		goto aI
	}
aJ:
	ej = m.G1
	if ej == 1 {
		p = aB
		q = aC
		r = aD
		s = Y
		t = aE
		u = 4
		goto a
	}
	goto R
aA:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(b1)))
	dW = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aF = dV
	b2 = dW
	goto aB
aK:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aG
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aH
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	goto aJ
aC:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	b3 = d3
	goto aD
aE:
	d5 = m.G0
	Z = d5 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 4
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = d6
	aH = Z
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn3887(m, aG, 16956367, aH)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b6 = 0
	em = m.G1
	if em == 2 {
		goto aL
	}
	aM = aa
	b8 = b6
aM:
	et = m.G1
	if et == 2 {
		goto aN
	}
	b9 = b6
aO:
	eA = m.G1
	if eA == 0 {
		goto aP
	}
	aN = aM
	aO = b8
aQ:
	eD = m.G1
	ca = 0
	if base.B2i32(eD == ca)|base.B2i32(b9 == ca) != 0 {
		goto aR
	}
aS:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
aU:
	eP = m.G1
	if eP == 1 {
		p = aI
		q = aJ
		r = aa
		s = aK
		t = aL
		u = 5
		goto a
	}
	goto V
aL:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(b7)))
	es = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aM = er
	b8 = es
	goto aM
aV:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = aO
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	goto aU
aN:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b9 = ez
	goto aO
aP:
	eB = m.G0
	ab = eB - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 8
	eC = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = eC
	aO = ab
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn3887(m, aN, 16956323, aO)
	a = m.M
	c = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = c - 1
	Fn3907(m, 16899415, 0)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		p = cc
		q = cd
		r = ce
		s = cf
		t = cg
		u = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4695(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ft, fu, fv, fw, fx, am, fy, fz, fA, fB, q, r, cv, cw, fC int32
	var fD, fE, fF, fG, fH, fI, g, fJ, fK, cx, e, an, fL, fM, ao, fN int32
	var ap, fO, cy, H, fP, fQ, fR, fS, fT, aq, fU, fV, fW, fX, ar, cz int32
	var cA, cB, fY, fZ, f0, f1, f2, f3, f4, cC, f5, f6, bg, cD, cE, cF int32
	var cG, cH, f7, as, f8, cI, at, cJ, au, f9, cK, ga, cL, cM, cN, cO int32
	var cP, gb, bh, bi, gc, cQ, gd, ge, gf, gg, gh, gi, gj, gk, av, gl int32
	var gm, gn, gp, I, gq, gr, gs, gt, gu, gv, aw, gw, gx, gy, gz, c int32
	var J, cR, f, gA, gB, gC, gD, gE, gF, gG, bj, gH, cS, K, cT, L int32
	var cU, cV, N, cW, s, bk, cX, bl, cY, cZ, c0, bm, bn, c1, bo, c2 int32
	var ax, c3, i, ay, c4, gI, t, gJ, c5, gK, c6, O, gL, gM, gN, gO int32
	var gP, gQ, gR, u, gS, gT, gU, gV, gW, gX, gY, gZ, c7, g0, g1, c8 int32
	var bp, g2, bq, c9, br, bs, g3, da, g4, db, P, g5, g6, g7, g8, g9 int32
	var dc, ha, hb, hc, hd, he, bt, hf, az, hg, hh, bu, hi, hj, aA, hk int32
	var aB, hl, dd, aC, hm, bv, y, de, df, dg, dh, bw, di, dj, dk, bx int32
	var dl, dm, hn, Q, by, aD, bz, ho, dn, do, dp, bA, aE, hp, hq, hr int32
	var hs, ht, hu, bB, hv, hw, hx, bC, z, j, hy, hz, hA, hB, hC, hD int32
	var hE, hF, dq, hG, hH, hI, hJ, hK, hL, hM, dr, hN, hO, hP, ds, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, R, dt, du, bD, S, dv, dw, dx, bE int32
	var A, bF, T, dy, bG, dz, dA, aF, aG, dB, dC, hY, dD, aH, hZ, B int32
	var U, dE, dF, aI, dG, bH, h0, dH, bI, dI, dJ, dK, V, bJ, dL, bK int32
	var dM, bL, aJ, dN, dO, aK, h1, C, W, dP, dQ, aL, dR, bM, h2, dS int32
	var bN, dT, h3, h4, h5, h6, h7, h8, bO, h9, ia, ib, aM, dU, ic, dV int32
	var id, dW, dX, dY, ie, ig, ih, ii, ij, ik, aN, il, im, in, X, dZ int32
	var io, bP, ip, iq, aO, ir, is, bQ, it, d0, iu, iv, aP, Y, iw, aQ int32
	var ix, iy, iz, iA, iB, Z, iC, iD, iE, iF, iG, bR, aR, d1, bS, d2 int32
	var iH, iI, iJ, iK, iL, iM, iN, bT, iO, d3, bU, bV, bW, iP, d4, iQ int32
	var iR, D, iS, d5, iT, iU, d6, bX, iV, d7, iW, iX, d8, d9, ea, iY int32
	var iZ, i0, i1, i2, i3, aa, i4, i5, i6, eb, i7, aS, i8, i9, ja, jb int32
	var jc, jd, ec, je, jf, aT, bY, jg, jh, ji, jj, jk, jl, jm, bZ, jn int32
	var ed, jo, jp, b0, jq, ee, jr, js, ef, eg, jt, ju, jv, jw, jx, jy int32
	var eh, jz, jA, jB, jC, jD, v, ei, ab, jE, jF, aU, jG, aV, jH, ac int32
	var jI, jJ, jK, jL, jM, aW, jN, jO, jP, jQ, aX, ej, ek, el, jR, jS int32
	var jT, jU, jV, jW, jX, em, jY, jZ, b1, en, eo, ep, eq, er, j0, aY int32
	var j1, es, aZ, et, a0, j2, eu, j3, ev, ew, ex, ey, ez, j4, b2, b3 int32
	var j5, eA, j6, j7, j8, j9, ka, kb, kc, kd, a1, ke, kf, kg, kh, b4 int32
	var ki, eB, kj, kk, kl, km, kn, eC, ko, kp, d, eD, kq, kr, ks, kt int32
	var ku, kv, kw, eE, kx, eF, ad, eG, ae, eH, eI, af, eJ, w, b5, eK int32
	var b6, eL, eM, eN, b7, b8, eO, b9, eP, a2, eQ, k, a3, eR, ky, ag int32
	var kz, eS, kA, kB, kC, kD, kE, kF, kG, eT, kH, kI, kJ, eU, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, a4, eV, ah, x, ca, eW, eX, cb, E, cc int32
	var ai, eY, cd, eZ, e0, a5, a6, e1, e2, kS, e3, kT, e4, a7, kU, F int32
	var aj, e5, e6, a8, e7, ce, kV, e8, cf, a9, cg, e9, kW, kX, kY, kZ int32
	var k0, k1, fa, k2, k3, k4, ch, k5, ci, k6, k7, ba, k8, k9, cj, la int32
	var fb, lb, lc, bb, ld, bc, le, lf, lg, lh, li, ak, lj, lk, ll, lm int32
	var ln, ck, bd, fc, cl, fd, lo, lp, lq, lr, ls, lt, lu, cm, lv, fe int32
	var cn, co, cp, lw, ff, lx, ly, G, lz, fg, lA, lB, fh, cq, lC, fi int32
	var lD, lE, fj, fk, fl, lF, lG, lH, lI, lJ, lK, al, lL, lM, lN, fm int32
	var lO, cr, lP, lQ, lR, lS, lT, lU, fn, lV, lW, be, cs, lX, lY, lZ int32
	var l2, l3, l4, l5, ct, l6, fo, l7, l8, cu, l9, fp, ma, mb, fq, fr int32
	var mc, md, me, mf, mg, mh, fs, mi, mj, mk, ml, mm, mn, l, n, o int32
	var p, mo, mp, mq, mr, ms, mt, bf, mu, mv, mw int32
	h = 0
	ft = m.G1
	if ft == 2 {
		goto X
	}
	q = l0
	r = l1
	cv = h
	cw = h
Y:
	fC = m.G1
	if fC == 2 {
		goto Z
	}
	g = h
aa:
	fJ = m.G1
	if fJ == 0 {
		goto ab
	}
	e = cv
	an = cw
ac:
	fL = m.G1
	if fL == 0 {
		goto ad
	}
	ao = an
ae:
	fN = m.G1
	if fN == 0 {
		goto af
	}
	ap = ao
ag:
	fO = m.G1
	cy = 0
	if base.B2i32(fO == cy)|base.B2i32(g == cy) != 0 {
		goto ah
	}
ai:
	I = ap
aj:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(g == 1) != 0 {
		goto ak
	}
	bP = r
al:
	ip = m.G1
	if ip == 0 {
		goto am
	}
	aP = q
	Y = bP
an:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	aS = aP
ap:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 3) != 0 {
		goto aq
	}
ar:
	jD = m.G1
	if jD == 0 {
		goto as
	}
	v = aS
	ei = Y
	ab = I
at:
	jE = m.G1
	if jE == 0 {
		goto au
	}
	aU = ei
av:
	jG = m.G1
	if jG == 0 {
		goto aw
	}
	aV = aU
ax:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
az:
	b4 = aV
aA:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(g == 5) != 0 {
		goto aB
	}
	ci = b4
aC:
	k6 = m.G1
	if k6 == 0 {
		goto aD
	}
	bb = ci
aE:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(g == 6) != 0 {
		goto aF
	}
	cr = v
aG:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 7) != 0 {
		goto aH
	}
aI:
	mm = m.G1
	if mm == 0 {
		goto aJ
	}
u:
	mn = m.G1
	if mn == 0 {
		goto aK
	}
aL:
	m.StepsLeft = b
	return
X:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(am)))
	fz = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	q = fy
	r = fB
	cv = fz
	cw = fA
	goto Y
a:
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = p
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 4
	mt = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = l
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = o
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 16
	m.StepsLeft = b
	return
Z:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	g = fI
	goto aa
ab:
	fK = m.G0
	cx = fK - 32
	m.G0 = cx
	e = cx
	an = base.B2i32(r == 0)
	goto ac
ad:
	if an != 0 {
		v = q
		ei = r
		ab = an
		goto at
	}
	fM = *(*int32)(unsafe.Add(a, _consts[40]))
	ao = fM
	goto ae
af:
	if ao != 0 {
		I = ao
		goto aj
	}
	ap = e + 28
	goto ag
ah:
	H = 0
	fP = m.G1
	if fP == 2 {
		goto aM
	}
	ar = ap
	cz = H
	cA = H
	cB = H
aN:
	fY = m.G1
	if fY == 2 {
		goto aO
	}
	cC = H
aP:
	f5 = m.G1
	if f5 == 0 {
		goto aQ
	}
	cI = H
	at = cz
	cJ = cA
	au = cB
aR:
	f9 = m.G1
	if f9 == 0 {
		goto aS
	}
	bi = cJ
aT:
	gc = m.G1
	cQ = 0
	if base.B2i32(gc == cQ)|base.B2i32(cC == cQ) != 0 {
		goto aU
	}
v:
	ge = m.G1
	if ge == 0 {
		goto aV
	}
w:
	gp = m.G1
	if gp == 1 {
		l = q
		n = r
		o = ap
		p = 0
		goto a
	}
	goto ai
aM:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 16
	fT = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	fV = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = fU
	cz = fX
	cA = fV
	cB = fW
	goto aN
aW:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	goto w
aO:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cC = f4
	goto aP
aQ:
	f6 = m.G0
	bg = f6 - 16
	m.G0 = bg
	cD = *(*int32)(unsafe.Add(a, _consts[41]))
	cE = *(*int32)(unsafe.Add(a, _consts[40]))
	if cE != 0 {
		as = cE
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cF
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	if cH == cG {
		as = cG
		goto x
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	as = f7
x:
	f8 = *(*int32)(unsafe.Add(a, uint32(cD+44)))
	cI = base.B2i32(as != f8)
	at = bg
	cJ = as
	au = cD
	goto aR
aS:
	if cI == 0 {
		goto aX
	}
	cM = *(*int32)(unsafe.Add(a, _consts[40]))
	if cM != 0 {
		bh = cM
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cN
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	if cP == cO {
		bh = cO
		goto y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	bh = gb
y:
	bi = bh
	goto aT
aX:
	cK = au + 48
	ga = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = ga + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	*(*int32)(unsafe.Add(a, uint32(ar))) = cL
	goto v
aU:
	m.StepsLeft = b - 1
	Fn8976(m, bi, au, ar)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto aW
	}
	goto v
aV:
	m.G0 = at + 16
	goto w
ak:
	gr = m.G1
	if gr == 2 {
		goto aY
	}
	c = q
	J = 1
	cR = h
	f = r
aZ:
	gA = m.G1
	if gA == 2 {
		goto a0
	}
	bj = h
a1:
	gH = m.G1
	if gH == 0 {
		goto a2
	}
	t = cR
a3:
	gJ = m.G1
	if J != 0 {
		goto a4
	}
	c5 = 1
a5:
	if c5 == 0 {
		bu = J
		goto z
	}
	gK = m.G1
	c6 = 0
	if base.B2i32(gK == c6)|base.B2i32(bj == c6) != 0 {
		goto a6
	}
	az = J
a7:
	hg = m.G1
	if hg == 0 {
		goto a8
	}
	bu = az
z:
	hi = m.G1
	if hi == 0 {
		goto a9
	}
	bA = c
	aE = bu
ba:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(bj == 1) != 0 {
		goto bb
	}
	dV = bA
bc:
	id = m.G1
	if id == 0 {
		X = dV
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dZ = 1
	io = m.G1
	if io == dZ {
		l = q
		n = r
		o = I
		p = dZ
		goto a
	}
	bP = X
	goto al
aY:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 16
	gv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(aw)))
	gx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	c = gw
	J = gz
	cR = gx
	f = gy
	goto aZ
A:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = dY
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = t
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 16
	X = 0
	goto d
a0:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bj = gG
	goto a1
a2:
	if c == 0 {
		goto B
	}
	if c&3 == 0 {
		s = c
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cS == 0 {
		goto bd
	}
	if cS != 61 {
		goto be
	}
	ay = c
C:
	if ay == c {
		goto B
	}
	c4 = ay - c
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c4+c))))
	if gI == 0 {
		goto bf
	}
B:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	X = -1
	goto d
bf:
	t = c4
	goto a3
b:
	ay = i
	goto C
e:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	cX = -2139062144
	if (16843008-bk|bk)&cX != cX {
		bo = s
		goto D
	}
	bl = s
	cY = bk
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = cY ^ 1027423549
	c0 = -2139062144
	if (16843008-cZ|cZ)&c0 != c0 {
		bo = bl
		goto D
	}
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	c1 = -2139062144
	if (16843008-bn|bn)&c1 == c1 {
		bl = bm
		cY = bn
		goto bg
	}
	bo = bm
D:
	c2 = bo - 1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = c2 + 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c3 == 0 {
		i = ax
		goto b
	}
	if c3 != 61 {
		c2 = ax
		goto bh
	}
	i = ax
	goto b
be:
	K = c + 1
	if K&3 == 0 {
		goto bi
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cT == 0 {
		i = K
		goto b
	}
	if cT == 61 {
		i = K
		goto b
	}
	L = c + 2
	if L&3 == 0 {
		goto bj
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cU == 0 {
		i = L
		goto b
	}
	if cU == 61 {
		i = L
		goto b
	}
	cV = 3
	N = c + cV
	if N&cV == 0 {
		goto bk
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cW == 0 {
		i = N
		goto b
	}
	if cW == 61 {
		i = N
		goto b
	}
	s = c + 4
	goto e
bd:
	ay = c
	goto C
bi:
	s = K
	goto e
bj:
	s = L
	goto e
bk:
	s = N
	goto e
a4:
	c5 = gJ
	goto a5
a6:
	O = 0
	gL = m.G1
	if gL == 2 {
		goto bl
	}
	u = c
bm:
	gS = m.G1
	gT = m.G1
	if gT == 2 {
		goto bn
	}
	c7 = O
bo:
	if base.B2i32(gS == 0)|base.B2i32(c7 == 0) != 0 {
		goto bp
	}
bq:
	g1 = m.G1
	if g1 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hf = m.G1
	if hf == 1 {
		dW = c
		dX = J
		dY = 0
		goto A
	}
	az = bt
	goto a7
bl:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	u = gR
	goto bm
bs:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + dc
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = u
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + dc
	bt = 0
	goto k
bn:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	c7 = gZ
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn9617(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bs
	}
	goto bq
br:
	m.StepsLeft = b - 1
	c8 = Fn9737(m, u, 61)
	a = m.M
	b = m.StepsLeft
	if u == c8 {
		goto bt
	}
	bp = c8 - u
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+u))))
	if g2 != 0 {
		P = O
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, _consts[42]))
	if bq == 0 {
		P = O
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if c9 == 0 {
		P = O
		goto g
	}
	br = c9
	bs = bq + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g3 = Fn9745(m, u, br, bp)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		goto bv
	}
bw:
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if db != 0 {
		br = db
		bs = bs + 4
		goto bu
	}
	P = O
g:
	bt = P
	goto k
bt:
	bt = 0
	goto k
bx:
	P = da + 1
	goto g
bv:
	da = br + bp
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if g4 == 61 {
		goto bx
	}
	goto bw
a8:
	hh = base.B2i32(az == 0)
	if az == 0 {
		bu = hh
		goto z
	}
	X = 0
	goto d
a9:
	if f&3 == 0 {
		y = f
		goto h
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hj == 0 {
		goto by
	}
	aA = f + 1
	if aA&3 == 0 {
		y = aA
		goto h
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if hk == 0 {
		Q = aA
		goto i
	}
	aB = f + 2
	if aB&3 == 0 {
		y = aB
		goto h
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if hl == 0 {
		Q = aB
		goto i
	}
	dd = 3
	aC = f + dd
	if aC&dd == 0 {
		y = aC
		goto h
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if hm == 0 {
		Q = aC
		goto i
	}
	bv = f + 4
	if bv&3 != 0 {
		Q = bv
		goto i
	}
	y = bv
h:
	de = y - 5
	df = y - 4
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 4
	dh = de + dg
	bw = df + dg
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	dj = -2139062144
	if (16843008-di|di)&dj == dj {
		de = dh
		df = bw
		goto bz
	}
	dk = dh
	bx = bw
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 1
	dm = dk + dl
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if hn != 0 {
		dk = dm
		bx = bx + dl
		goto bA
	}
	Q = dm
i:
	by = Q - f
bB:
	m.StepsLeft = b - 1
	aD = Fn9751(m, t+by+2)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		X = -1
		goto d
	}
	if t != 0 {
		goto bC
	}
bD:
	bz = aD + t
	ho = 61
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(ho)
	dn = by + 1
	if dn != 0 {
		goto bE
	}
	dp = bz
bF:
	bA = dp
	aE = aD
	goto ba
by:
	by = 0
	goto bB
bC:
	base.MemoryCopy(m, aD, c, t)
	goto bD
bE:
	do = bz + 1
	base.MemoryCopy(m, do, f, dn)
	dp = do
	goto bF
bb:
	hq = m.G1
	if hq == 2 {
		goto bG
	}
	bC = t
	z = aE
	j = aE
bH:
	hy = m.G1
	hz = m.G1
	if hz == 2 {
		goto bI
	}
	dq = 0
bJ:
	if base.B2i32(hy == 0)|base.B2i32(dq == 0) != 0 {
		goto bK
	}
bL:
	hX = m.G1
	if hX == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = 1
	ic = m.G1
	if ic == dU {
		dW = bA
		dX = aE
		dY = dU
		goto A
	}
	dV = aM
	goto bc
bG:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bB)))
	hw = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bC = hw
	z = hv
	j = hx
	goto bH
bN:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = z
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = j
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 12
	aM = 0
	goto j
bI:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	dq = hF
	goto bJ
bK:
	hG = m.G1
	if hG == 2 {
		goto bO
	}
	dr = 0
bP:
	hN = m.G1
	if hN == 0 {
		goto bQ
	}
bR:
	hP = m.G1
	ds = 0
	if base.B2i32(hP == ds)|base.B2i32(dr == ds) != 0 {
		goto bS
	}
l:
	hW = m.G1
	if hW == 1 {
		goto bN
	}
	goto bL
bT:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	goto l
bO:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dr = hM
	goto bP
bQ:
	hO = *(*int32)(unsafe.Add(a, _consts[42]))
	if hO != -1 {
		goto l
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn9618(m)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto bT
	}
	goto l
bM:
	R = *(*int32)(unsafe.Add(a, _consts[42]))
	if R == 0 {
		V = h
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if dt == 0 {
		V = h
		goto E
	}
	du = bC + 1
	bD = R
	S = dt
	dv = h
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto bV
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dw == 0 {
		goto bW
	}
	dx = 1
	bE = z + dx
	A = S
	bF = du - dx
	T = dw
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T != dy {
		aF = A
		aG = T
		goto m
	}
	if dy == 0 {
		aF = A
		aG = T
		goto m
	}
	if bF == 0 {
		aF = A
		aG = T
		goto m
	}
	bG = 1
	dz = A + bG
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dA != 0 {
		bE = bE + bG
		A = dz
		bF = bF - bG
		T = dA
		goto bX
	}
	aF = dz
	aG = 0
m:
	dB = aF
	dC = aG
bY:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	dD = dC - hY
bZ:
	if dD == 0 {
		goto b0
	}
	dI = dv + 1
	dJ = bD + 4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK != 0 {
		bD = dJ
		S = dK
		dv = dI
		goto bU
	}
	V = dI
E:
	bJ = V << 2
	dL = bJ + 8
	bK = *(*int32)(unsafe.Add(a, _consts[43]))
	if bK == R {
		goto b1
	}
	m.StepsLeft = b - 1
	bL = Fn9751(m, dL)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto F
	}
	if V == 0 {
		goto G
	}
	if bJ == 0 {
		goto G
	}
	base.MemoryCopy(m, bL, R, bJ)
G:
	m.StepsLeft = b - 1
	Fn9752(m, bK)
	a = m.M
	b = m.StepsLeft
	aJ = bL
b2:
	*(*int32)(unsafe.Add(a, _consts[43])) = aJ
	*(*int32)(unsafe.Add(a, _consts[42])) = aJ
	dN = V<<2 + aJ
	*(*int32)(unsafe.Add(a, uint32(dN))) = z
	*(*int32)(unsafe.Add(a, uint32(dN+4))) = 0
	if j != 0 {
		goto b3
	}
	dT = 0
b4:
	aM = dT
	goto j
bV:
	dD = 0
	goto bZ
bW:
	dB = S
	dC = 0
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(bD))) = z
	aH = *(*int32)(unsafe.Add(a, _consts[44]))
	if aH != 0 {
		goto b5
	}
	bH = j
b6:
	if bH == 0 {
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[45]))
	dH = aH << 2
	m.StepsLeft = b - 1
	bI = Fn9754(m, h0, dH+4)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = bI
	*(*int32)(unsafe.Add(a, _consts[44])) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(bI+dH))) = bH
n:
	aM = 0
	goto j
b5:
	hZ = *(*int32)(unsafe.Add(a, _consts[45]))
	B = j
	U = hZ
	dE = aH
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if S == dF {
		goto b8
	}
	if dF != 0 {
		aI = B
		goto H
	}
	if B == 0 {
		aI = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	aI = 0
H:
	dG = dE - 1
	if dG != 0 {
		B = aI
		U = U + 4
		dE = dG
		goto b7
	}
	bH = aI
	goto b6
b8:
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	m.StepsLeft = b - 1
	Fn9752(m, S)
	a = m.M
	b = m.StepsLeft
	goto n
F:
	m.StepsLeft = b - 1
	Fn9752(m, j)
	a = m.M
	b = m.StepsLeft
	aM = -1
	goto j
b1:
	m.StepsLeft = b - 1
	dM = Fn9754(m, bK, dL)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		aJ = dM
		goto b2
	}
	goto F
b3:
	dO = 0
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	if aK != 0 {
		goto b9
	}
	bM = j
ca:
	if bM == 0 {
		goto o
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[45]))
	dS = aK << 2
	m.StepsLeft = b - 1
	bN = Fn9754(m, h2, dS+4)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = bN
	*(*int32)(unsafe.Add(a, _consts[44])) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(bN+dS))) = bM
o:
	dT = 0
	goto b4
b9:
	h1 = *(*int32)(unsafe.Add(a, _consts[45]))
	C = j
	W = h1
	dP = aK
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if dO == dQ {
		goto cc
	}
	if dQ != 0 {
		aL = C
		goto I
	}
	if C == 0 {
		aL = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	aL = 0
I:
	dR = dP - 1
	if dR != 0 {
		C = aL
		W = W + 4
		dP = dR
		goto cb
	}
	bM = aL
	goto ca
cc:
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	m.StepsLeft = b - 1
	Fn9752(m, dO)
	a = m.M
	b = m.StepsLeft
	goto o
am:
	iq = *(*int32)(unsafe.Add(a, _consts[40]))
	if iq == 0 {
		goto cd
	}
ce:
	if bP == 0 {
		goto u
	}
	iv = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	aP = e + 16
	Y = iv
	goto an
cd:
	aO = *(*int32)(unsafe.Add(a, _consts[41]))
	ir = *(*int32)(unsafe.Add(a, uint32(aO+184)))
	is = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	if ir == is {
	}
	bQ = aO + 48
	it = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d0 = it - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d0
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d0
	iu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iu == 0 {
		goto cf
	}
cg:
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(aO+44))) = 0
	goto cg
ao:
	aQ = 0
	ix = m.G1
	if ix == 2 {
		goto ch
	}
	bR = 16959066
	aR = aP
	d1 = aQ
	bS = aQ
	d2 = aQ
ci:
	iH = m.G1
	if iH == 2 {
		goto cj
	}
	bT = aQ
ck:
	iO = m.G1
	if iO == 0 {
		goto cl
	}
	bV = d1
	bW = d2
cm:
	iP = m.G1
	d4 = 0
	if base.B2i32(iP == d4)|base.B2i32(bT == d4) != 0 {
		goto cn
	}
	D = bV
co:
	iS = m.G1
	if iS == 0 {
		goto cp
	}
	bX = bS
cq:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(bT == 1) != 0 {
		goto cr
	}
cs:
	iX = m.G1
	if iX == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	i7 = m.G1
	if i7 == 1 {
		l = aP
		n = Y
		o = I
		p = 2
		goto a
	}
	aS = eb
	goto ap
ch:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 20
	iB = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(Z)))
	iD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bR = iC
	aR = iG
	d1 = iD
	bS = iE
	d2 = iF
	goto ci
K:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ea
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bW
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 20
	eb = 0
	goto J
cj:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	bT = iN
	goto ck
cl:
	d3 = m.G0
	bU = d3 - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = aR
	bV = d3
	bW = bU
	goto cm
cn:
	m.StepsLeft = b - 1
	iQ = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		d8 = bV
		d9 = bS
		ea = 0
		goto K
	}
	D = iQ
	goto co
cp:
	d5 = D + 16
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if iT&32 != 0 {
		goto cu
	}
	d6 = d5
cv:
	bX = d6
	goto cq
cu:
	iU = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = iU
	goto cv
cr:
	m.StepsLeft = b - 1
	Fn7335(m, D, bX, bR, aR)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	iW = m.G1
	if iW == d7 {
		d8 = D
		d9 = bX
		ea = d7
		goto K
	}
	goto cs
ct:
	m.G0 = bW + 16
	eb = D
	goto J
aq:
	i9 = m.G1
	if i9 == 2 {
		goto cw
	}
	aT = Y
	bY = aS
cx:
	jg = m.G1
	if jg == 2 {
		goto cy
	}
	bZ = 0
cz:
	jn = m.G1
	ed = 0
	if base.B2i32(jn == ed)|base.B2i32(bZ == ed) != 0 {
		goto cA
	}
	b0 = aT
cB:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(bZ == 1) != 0 {
		goto cC
	}
cD:
	js = m.G1
	if js == 0 {
		goto cE
	}
cF:
	jC = m.G1
	if jC == 1 {
		l = aS
		n = Y
		o = I
		p = 3
		goto a
	}
	goto ar
cw:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 8
	jd = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(ec)))
	jf = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	aT = je
	bY = jf
	goto cx
L:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = eg
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ef
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = bY
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 8
	goto cF
cy:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	bZ = jm
	goto cz
cA:
	m.StepsLeft = b - 1
	jo = Fn3988(m, aT, bY)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		ef = aT
		eg = 0
		goto L
	}
	b0 = jo
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4016(m, b0)
	a = m.M
	b = m.StepsLeft
	ee = 1
	jr = m.G1
	if jr == ee {
		ef = b0
		eg = ee
		goto L
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	jF = *(*int32)(unsafe.Add(a, _consts[40]))
	aU = jF
	goto av
aw:
	if aU != 0 {
		b4 = aU
		goto aA
	}
	aV = e + 28
	goto ax
ay:
	ac = 0
	jI = m.G1
	if jI == 2 {
		goto cG
	}
	aX = aV
	ej = ac
	ek = ac
	el = ac
cH:
	jR = m.G1
	if jR == 2 {
		goto cI
	}
	em = ac
cJ:
	jY = m.G1
	if jY == 0 {
		goto cK
	}
	es = ac
	aZ = ej
	et = ek
	a0 = el
cL:
	j2 = m.G1
	if j2 == 0 {
		goto cM
	}
	b3 = et
cN:
	j5 = m.G1
	eA = 0
	if base.B2i32(j5 == eA)|base.B2i32(em == eA) != 0 {
		goto cO
	}
M:
	j7 = m.G1
	if j7 == 0 {
		goto cP
	}
N:
	kh = m.G1
	if kh == 1 {
		l = v
		n = aV
		o = ab
		p = 4
		goto a
	}
	goto az
cG:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 16
	jM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(aW)))
	jO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = jN
	ej = jQ
	ek = jO
	el = jP
	goto cH
cQ:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = 0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aX
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aZ
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 16
	goto N
cI:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	em = jX
	goto cJ
cK:
	jZ = m.G0
	b1 = jZ - 16
	m.G0 = b1
	en = *(*int32)(unsafe.Add(a, _consts[41]))
	eo = *(*int32)(unsafe.Add(a, _consts[40]))
	if eo != 0 {
		aY = eo
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = ep
	eq = 0
	er = *(*int32)(unsafe.Add(a, uint32(ep+28)))
	if er == eq {
		aY = eq
		goto O
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(er+12)))
	aY = j0
O:
	j1 = *(*int32)(unsafe.Add(a, uint32(en+44)))
	es = base.B2i32(aY != j1)
	aZ = b1
	et = aY
	a0 = en
	goto cL
cM:
	if es == 0 {
		goto cR
	}
	ew = *(*int32)(unsafe.Add(a, _consts[40]))
	if ew != 0 {
		b2 = ew
		goto P
	}
	ex = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ex
	ey = 0
	ez = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	if ez == ey {
		b2 = ey
		goto P
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ez+12)))
	b2 = j4
P:
	b3 = b2
	goto cN
cR:
	eu = a0 + 48
	j3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = j3 + 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	*(*int32)(unsafe.Add(a, uint32(aX))) = ev
	goto M
cO:
	m.StepsLeft = b - 1
	Fn8976(m, b3, a0, aX)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto cQ
	}
	goto M
cP:
	m.G0 = aZ + 16
	goto N
aB:
	eB = 0
	kj = m.G1
	if kj == 2 {
		goto cS
	}
	d = v
	eD = eB
cT:
	kq = m.G1
	if kq == 2 {
		goto cU
	}
	eE = eB
cV:
	kx = m.G1
	if kx == 0 {
		goto cW
	}
	ag = eD
cX:
	kz = m.G1
	eS = 0
	if base.B2i32(kz == eS)|base.B2i32(eE == eS) != 0 {
		goto cY
	}
cZ:
	kR = m.G1
	if kR == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k5 = m.G1
	if k5 == 1 {
		l = v
		n = b4
		o = ab
		p = 5
		goto a
	}
	ci = ch
	goto aC
cS:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 8
	kn = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(eC)))
	kp = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	d = ko
	eD = kp
	goto cT
c1:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = 0
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = d
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = ag
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 8
	ch = 0
	goto p
cU:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eE = kw
	goto cV
cW:
	if d&3 == 0 {
		w = d
		goto f
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eF == 0 {
		goto c2
	}
	if eF != 61 {
		goto c3
	}
	a3 = d
Q:
	if d != a3 {
		goto c4
	}
c5:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	ch = -1
	goto p
c6:
	ag = eR
	goto cX
c:
	a3 = k
	goto Q
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	eK = -2139062144
	if (16843008-b5|b5)&eK != eK {
		b9 = w
		goto R
	}
	b6 = w
	eL = b5
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = eL ^ 1027423549
	eN = -2139062144
	if (16843008-eM|eM)&eN != eN {
		b9 = b6
		goto R
	}
	b7 = b6 + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	eO = -2139062144
	if (16843008-b8|b8)&eO == eO {
		b6 = b7
		eL = b8
		goto c7
	}
	b9 = b7
R:
	eP = b9 - 1
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = eP + 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if eQ == 0 {
		k = a2
		goto c
	}
	if eQ != 61 {
		eP = a2
		goto c8
	}
	k = a2
	goto c
c3:
	ad = d + 1
	if ad&3 == 0 {
		goto c9
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if eG == 0 {
		k = ad
		goto c
	}
	if eG == 61 {
		k = ad
		goto c
	}
	ae = d + 2
	if ae&3 == 0 {
		goto da
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eH == 0 {
		k = ae
		goto c
	}
	if eH == 61 {
		k = ae
		goto c
	}
	eI = 3
	af = d + eI
	if af&eI == 0 {
		goto db
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eJ == 0 {
		k = af
		goto c
	}
	if eJ == 61 {
		k = af
		goto c
	}
	w = d + 4
	goto f
c2:
	a3 = d
	goto Q
c9:
	w = ad
	goto f
da:
	w = ae
	goto f
db:
	w = af
	goto f
c4:
	eR = a3 - d
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(eR+d))))
	if ky == 0 {
		goto c6
	}
	goto c5
cY:
	kA = m.G1
	if kA == 2 {
		goto dc
	}
	eT = 0
dd:
	kH = m.G1
	if kH == 0 {
		goto de
	}
df:
	kJ = m.G1
	eU = 0
	if base.B2i32(kJ == eU)|base.B2i32(eT == eU) != 0 {
		goto dg
	}
q:
	kQ = m.G1
	if kQ == 1 {
		goto c1
	}
	goto cZ
dh:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	goto q
dc:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	eT = kG
	goto dd
de:
	kI = *(*int32)(unsafe.Add(a, _consts[42]))
	if kI != -1 {
		goto q
	}
	goto df
dg:
	m.StepsLeft = b - 1
	Fn9618(m)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto dh
	}
	goto q
c0:
	a4 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a4 == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eV == 0 {
		goto r
	}
	ah = a4
	x = eV
	ca = a4
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto dj
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eW == 0 {
		goto dk
	}
	eX = 1
	cb = d + eX
	E = x
	cc = ag - eX
	ai = eW
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ai != eY {
		a5 = E
		a6 = ai
		goto s
	}
	if eY == 0 {
		a5 = E
		a6 = ai
		goto s
	}
	if cc == 0 {
		a5 = E
		a6 = ai
		goto s
	}
	cd = 1
	eZ = E + cd
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if e0 != 0 {
		cb = cb + cd
		E = eZ
		cc = cc - cd
		ai = e0
		goto dl
	}
	a5 = eZ
	a6 = 0
s:
	e1 = a5
	e2 = a6
dm:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	e3 = e2 - kS
dn:
	if e3 != 0 {
		goto S
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(ag+x))))
	if kT != 61 {
		goto S
	}
	e4 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a7 != 0 {
		goto do
	}
	ce = e4
dp:
	if ce == 0 {
		goto t
	}
	kV = *(*int32)(unsafe.Add(a, _consts[45]))
	e8 = a7 << 2
	m.StepsLeft = b - 1
	cf = Fn9754(m, kV, e8+4)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = cf
	*(*int32)(unsafe.Add(a, _consts[44])) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(cf+e8))) = ce
t:
	a9 = ah
dq:
	cg = ca + 4
	e9 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if e9 != 0 {
		ah = a9
		x = e9
		ca = cg
		goto di
	}
	if a9 == cg {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
r:
	ch = 0
	goto p
S:
	if ah != ca {
		goto dr
	}
ds:
	a9 = ah + 4
	goto dq
dj:
	e3 = 0
	goto dn
dk:
	e1 = x
	e2 = 0
	goto dm
do:
	kU = *(*int32)(unsafe.Add(a, _consts[45]))
	F = e4
	aj = kU
	e5 = a7
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if x == e6 {
		goto du
	}
	if e6 != 0 {
		a8 = F
		goto T
	}
	if F == 0 {
		a8 = F
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = F
	a8 = 0
T:
	e7 = e5 - 1
	if e7 != 0 {
		F = a8
		aj = aj + 4
		e5 = e7
		goto dt
	}
	ce = a8
	goto dp
du:
	*(*int32)(unsafe.Add(a, uint32(aj))) = F
	m.StepsLeft = b - 1
	Fn9752(m, x)
	a = m.M
	b = m.StepsLeft
	goto t
dr:
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	goto ds
aD:
	k7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if k7 == 0 {
		goto dv
	}
dw:
	if ci == 0 {
		goto u
	}
	lc = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	bb = lc
	goto aE
dv:
	ba = *(*int32)(unsafe.Add(a, _consts[41]))
	k8 = *(*int32)(unsafe.Add(a, uint32(ba+184)))
	k9 = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	if k8 == k9 {
	}
	cj = ba + 48
	la = *(*int32)(unsafe.Add(a, uint32(cj)))
	fb = la - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fb
	*(*int32)(unsafe.Add(a, uint32(e+28))) = fb
	lb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if lb == 0 {
		goto dx
	}
dy:
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(ba+44))) = 0
	goto dy
aF:
	bc = 0
	le = m.G1
	if le == 2 {
		goto dz
	}
	ck = 16959064
	bd = e
	fc = bc
	cl = bc
	fd = bc
dA:
	lo = m.G1
	if lo == 2 {
		goto dB
	}
	cm = bc
dC:
	lv = m.G1
	if lv == 0 {
		goto dD
	}
	co = fc
	cp = fd
dE:
	lw = m.G1
	ff = 0
	if base.B2i32(lw == ff)|base.B2i32(cm == ff) != 0 {
		goto dF
	}
	G = co
dG:
	lz = m.G1
	if lz == 0 {
		goto dH
	}
	cq = cl
dI:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(cm == 1) != 0 {
		goto dJ
	}
dK:
	lE = m.G1
	if lE == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	lO = m.G1
	if lO == 1 {
		l = v
		n = bb
		o = ab
		p = 6
		goto a
	}
	cr = fm
	goto aG
dz:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 20
	li = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(ak)))
	lk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ck = lj
	bd = ln
	fc = lk
	cl = ll
	fd = lm
	goto dA
V:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = fl
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ck
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cp
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 20
	fm = 0
	goto U
dB:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	cm = lu
	goto dC
dD:
	fe = m.G0
	cn = fe - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = bd
	co = fe
	cp = cn
	goto dE
dF:
	m.StepsLeft = b - 1
	lx = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		fj = co
		fk = cl
		fl = 0
		goto V
	}
	G = lx
	goto dG
dH:
	fg = G + 16
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if lA&32 != 0 {
		goto dM
	}
	fh = fg
dN:
	cq = fh
	goto dI
dM:
	lB = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = lB
	goto dN
dJ:
	m.StepsLeft = b - 1
	Fn7335(m, G, cq, ck, bd)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lD = m.G1
	if lD == fi {
		fj = G
		fk = cq
		fl = fi
		goto V
	}
	goto dK
dL:
	m.G0 = cp + 16
	fm = G
	goto U
aH:
	lQ = m.G1
	if lQ == 2 {
		goto dO
	}
	be = bb
	cs = cr
dP:
	lX = m.G1
	if lX == 2 {
		goto dQ
	}
	ct = 0
dR:
	l6 = m.G1
	fo = 0
	if base.B2i32(l6 == fo)|base.B2i32(ct == fo) != 0 {
		goto dS
	}
	cu = be
dT:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(ct == 1) != 0 {
		goto dU
	}
dV:
	mb = m.G1
	if mb == 0 {
		goto dW
	}
dX:
	ml = m.G1
	if ml == 1 {
		l = cr
		n = bb
		o = ab
		p = 7
		goto a
	}
	goto aI
dO:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 8
	lU = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(fn)))
	lW = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	be = lV
	cs = lW
	goto dP
W:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = fr
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fq
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = cs
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 8
	goto dX
dQ:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ct = l5
	goto dR
dS:
	m.StepsLeft = b - 1
	l7 = Fn3988(m, be, cs)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		fq = be
		fr = 0
		goto W
	}
	cu = l7
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn4016(m, cu)
	a = m.M
	b = m.StepsLeft
	fp = 1
	ma = m.G1
	if ma == fp {
		fq = cu
		fr = fp
		goto W
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.G0 = e + 32
	goto aL
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cs, ct, cu, cv, cw, t, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var d, v, c, G, bg, H, bh, aA, B, cG, cH, cI, cJ, cK, cL, cM int32
	var e, cN, cO, bi, X, f, cP, Y, Z, cQ, bj, bk, cR, cS, aB, cT int32
	var aC, aa, cU, cV, cW, cX, cY, cZ, aD, c0, c1, c2, w, I, bl, c3 int32
	var c4, c5, c6, c7, c8, c9, aE, da, C, db, dc, bm, bn, bo, ab, ac int32
	var dd, aF, bp, de, bq, df, dg, dh, br, di, bs, ad, ae, dj, bt, dk int32
	var dl, bu, bv, bw, dm, dn, do, dp, dq, dr, aG, ds, dt, du, bx, by int32
	var dv, g, dw, af, dx, J, bz, ag, ah, ai, dy, aj, dz, dA, dB, dC int32
	var dD, aH, dE, dF, dG, K, bA, bB, dH, dI, dJ, dK, dL, dM, dN, L int32
	var dO, dP, bC, bD, x, bE, N, dQ, dR, dS, bF, dT, dU, aI, dV, ak int32
	var dW, O, dX, dY, bG, dZ, al, d0, bH, d1, am, d2, d3, d4, aJ, d5 int32
	var aK, d6, d7, d8, an, ao, ap, d9, ea, eb, ec, ed, ee, aL, ef, eg int32
	var eh, bI, ei, bJ, ej, bK, bL, bM, ek, bN, bO, aM, aN, P, el, Q int32
	var R, em, en, eo, aq, ep, aO, eq, er, es, et, eu, aP, ev, ew, ex int32
	var bP, D, bQ, ey, ez, eA, eB, eC, eD, eE, ar, eF, eG, aQ, as, S int32
	var eH, bR, eI, eJ, at, eK, eL, eM, bS, bT, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, aR, eV, eW, eX, eY, eZ, e0, e1, e2, bU, e3, e4, e5, e6 int32
	var e7, e8, e9, bV, fa, fb, fc, fd, fe, bW, ff, fg, fh, aS, fi, aT int32
	var fj, fk, fl, fm, fn, bX, fo, fp, T, bY, fq, fr, fs, ft, fu, fv int32
	var fw, aU, fx, fy, bZ, U, b0, fz, fA, b1, fB, fC, fD, fE, aV, fF int32
	var b2, fG, fH, b3, b4, fI, fJ, fK, fL, fM, fN, b5, fO, fP, fQ, fR int32
	var fS, fT, aW, aX, aY, fU, fV, fW, fX, fY, fZ, aZ, f0, f1, f2, f3 int32
	var f4, au, f5, b6, f6, f7, b7, y, b8, E, z, f8, b9, V, h, f9 int32
	var ca, ga, gb, gc, gd, ge, gf, gg, gh, a0, gi, gj, gk, gl, gm, gn int32
	var gp, gq, cb, gr, gs, gt, gu, gv, gw, gx, cc, gy, gz, gA, gB, gC int32
	var gD, gE, av, gF, a1, gG, gH, cd, ce, gI, aw, gJ, cf, cg, gK, ch int32
	var ax, ay, F, gL, gM, gN, A, gO, ci, a2, gP, gQ, gR, i, gS, a3 int32
	var gT, cj, a4, a5, a6, a7, gU, gV, gW, W, gX, gY, gZ, ck, a8, cl int32
	var cm, cn, g0, g1, a9, g2, g3, g4, g5, g6, g7, ba, g8, g9, ha, az int32
	var bb, bc, hb, hc, hd, he, hf, hg, hh, bd, hi, co, hj, hk, be, hl int32
	var cp, hm, hn, cq, cr, ho, hp, hq, hr, hs, ht, bf, hu, hv, hw, hx int32
	var hy, j, k, l, n, o, p, q, r, hz, hA, hB, hC, hD, hE, u int32
	var hF, hG, hH int32
	var hI, hJ int64
	_, _, _ = e3, gr, gY
	s = 0
	cs = m.G1
	if cs == 2 {
		goto p
	}
	d = l0
	v = l1
	c = l2
	G = l3
	bg = s
	H = s
	bh = s
	aA = s
	B = s
q:
	cG = m.G1
	if cG == 2 {
		goto r
	}
	e = s
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	X = bg
	f = bh
u:
	cP = m.G1
	if cP == 0 {
		goto v
	}
	Y = X
	Z = aA
w:
	cQ = m.G1
	bj = 0
	if base.B2i32(cQ == bj)|base.B2i32(e == bj) != 0 {
		goto x
	}
	aB = Y
y:
	cT = m.G1
	if cT == 0 {
		y = aB
		b8 = H
		E = Z
		z = B
		goto z
	}
	aC = aB
	aa = Z
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	g = H
C:
	dw = m.G1
	if dw != 0 {
		goto D
	}
	af = base.B2i32(g == 0)
E:
	dx = m.G1
	if dx == 0 {
		goto F
	}
	ag = af
	ah = aa
	ai = B
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	bJ = ag
I:
	ej = m.G1
	if ej == 0 {
		aM = ah
		aN = ai
		P = g
		goto e
	}
	bK = bJ
	bL = ah
	bM = ai
J:
	ek = m.G1
	if ek != 0 {
		goto K
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = bN
	bO = bN
L:
	aM = bL
	aN = bM
	P = bO
e:
	el = m.G1
	if el == 0 {
		goto M
	}
	Q = aM
	R = aN
N:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	aq = P
P:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	f4 = m.G1
	if f4 != 0 {
		goto S
	}
	au = f + 8
T:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	b7 = g
V:
	y = aq
	b8 = b7
	E = Q
	z = au
z:
	f8 = m.G1
	if f8 == 0 {
		goto W
	}
	V = v
	h = b8
X:
	f9 = m.G1
	if E != 0 {
		goto Y
	}
	ca = 1
Z:
	if ca != 0 {
		goto aa
	}
	ce = d
ab:
	gI = m.G1
	if gI != 0 {
		goto ac
	}
	aw = base.B2i32(h == 0)
ad:
	gJ = m.G1
	if gJ == 0 {
		goto ae
	}
	ax = aw
	ay = V
	F = E
af:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	A = ay
ah:
	gO = m.G1
	if gO == 0 {
		goto ai
	}
	a2 = ax
aj:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
	i = a2
al:
	gS = m.G1
	if gS == 0 {
		goto am
	}
	a6 = c
	a7 = h
an:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
	W = a7
ap:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	ck = i
	a8 = A
	cl = a6
	cm = W
	cn = F
ar:
	g0 = m.G1
	if g0 == 0 {
		goto as
	}
	a9 = ck
at:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 11) != 0 {
		goto au
	}
av:
	hy = m.G1
	if hy == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 36
	cw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = cx
	v = cF
	c = cy
	G = cz
	bg = cA
	H = cB
	bh = cC
	aA = cD
	B = cE
	goto q
a:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = r
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = q
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 36
	m.StepsLeft = b
	return 0
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	e = cM
	goto s
t:
	cO = m.G0
	bi = cO - 112
	m.G0 = bi
	X = base.B2i32(d != 2)
	f = bi
	goto u
v:
	if X != 0 {
		aC = X
		aa = aA
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	Y = f + 104
	Z = 1
	goto w
x:
	bk = 0
	m.StepsLeft = b - 1
	cR = Fn6454(m, bk, Y)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = d
		k = v
		l = c
		n = Y
		o = H
		p = Z
		q = B
		r = bk
		goto a
	}
	aB = cR
	goto y
B:
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	w = d
	I = s
	bl = s
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	aE = s
aA:
	da = m.G1
	if da != 0 {
		goto aB
	}
	C = base.B2i32(w == 0)
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	bo = s
	ab = I
	ac = C
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
aG:
	de = m.G1
	bq = 0
	if base.B2i32(de == bq)|base.B2i32(aE == bq) != 0 {
		goto aH
	}
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
	ad = ab
	ae = ac
c:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aE == 1) != 0 {
		goto aM
	}
aN:
	dl = m.G1
	if dl == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = 1
	dv = m.G1
	if dv == by {
		j = d
		k = v
		l = c
		n = aC
		o = H
		p = aa
		q = B
		r = by
		goto a
	}
	g = bx
	goto C
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	w = c0
	I = c2
	bl = c1
	goto ay
g:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bw
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = w
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bu
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bx = 0
	goto f
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aA
aB:
	C = bl
	goto aC
aD:
	if C != 0 {
		ad = I
		ae = C
		goto c
	}
	if w&3 != 0 {
		ad = I
		ae = C
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if dc&31 != 12 {
		ad = I
		ae = C
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bn = bm & -2
	bo = bn
	ab = bm
	ac = bn
	goto aE
aF:
	aF = bo
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 18066108 {
		goto aK
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if bp != 0 {
		aF = bp
		goto aP
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3913(m, ac, 18066108)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bu = ab
		bv = ac
		bw = 0
		goto g
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	br = w + 20
	if ab&1 != 0 {
		goto aQ
	}
	di = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = di
aR:
	bx = bs
	goto f
aQ:
	bs = br
	goto aR
aM:
	m.StepsLeft = b - 1
	Fn3914(m, w, 16857599)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dk = m.G1
	if dk == bt {
		bu = ad
		bv = ae
		bw = bt
		goto g
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	af = aC
	goto E
F:
	if af != 0 {
		bK = af
		bL = aa
		bM = B
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = J
	bz = base.B2i32(J == 0)
	if J == 0 {
		aM = J
		aN = bz
		P = g
		goto e
	}
	ag = f + 104
	ah = J
	ai = bz
	goto G
H:
	aj = 0
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	K = ag
	bA = aj
	bB = aj
aT:
	dH = m.G1
	if dH == 2 {
		goto aU
	}
	L = aj
aV:
	dO = m.G1
	if dO == 0 {
		goto aW
	}
	x = bA
	bE = aj
	N = bB
aX:
	dQ = m.G1
	if dQ == 0 {
		goto aY
	}
aZ:
	dS = m.G1
	bF = 0
	if base.B2i32(dS == bF)|base.B2i32(L == bF) != 0 {
		goto a0
	}
	aI = x
a1:
	dV = m.G1
	if dV == 0 {
		goto a2
	}
a3:
	ak = aI
a4:
	dW = m.G1
	if dW != 0 {
		goto a5
	}
	O = N + 12
a6:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(L == 1) != 0 {
		goto a7
	}
	al = ak
a8:
	d0 = m.G1
	if d0 == 0 {
		goto a9
	}
	am = al
ba:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(L == 2) != 0 {
		goto bb
	}
bc:
	d4 = m.G1
	if d4 == 0 {
		goto bd
	}
	aJ = am
be:
	d5 = m.G1
	if d5 == 0 {
		goto bf
	}
	aK = aJ
bg:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(L == 3) != 0 {
		goto bh
	}
bi:
	d8 = m.G1
	if d8 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		j = d
		k = v
		l = c
		n = ag
		o = g
		p = ah
		q = ai
		r = 2
		goto a
	}
	bJ = bI
	goto I
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aH)))
	dF = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	K = dE
	bA = dF
	bB = dG
	goto aT
b:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ap
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = an
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = N
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	bI = 0
	goto h
aU:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	L = dN
	goto aV
aW:
	dP = m.G0
	bC = dP - 16
	m.G0 = bC
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	x = bD
	bE = base.B2i32(bD == 0)
	N = bC
	goto aX
aY:
	if bE != 0 {
		goto i
	}
	if x&3 != 0 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	if dR&31 == 5 {
		ak = x
		goto a4
	}
i:
	goto aZ
a0:
	m.StepsLeft = b - 1
	dT = Fn5985(m, x, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		an = K
		ao = x
		ap = 0
		goto b
	}
	aI = dT
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	goto a3
a5:
	O = K
	goto a6
a7:
	m.StepsLeft = b - 1
	dY = Fn7504(m, ak, O)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dZ = m.G1
	if dZ == bG {
		an = O
		ao = ak
		ap = bG
		goto b
	}
	al = dY
	goto a8
a9:
	if al != 0 {
		aJ = al
		goto be
	}
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if d1 != 0 {
		aK = bH
		goto bg
	}
	am = bH
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3887(m, am, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		an = O
		ao = am
		ap = 2
		goto b
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.G0 = N + 16
	bI = aJ
	goto h
bh:
	m.StepsLeft = b - 1
	Fn3887(m, aK, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		an = O
		ao = aK
		ap = 3
		goto b
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bO = bK
	goto L
M:
	Q = base.B2i32(g == 0)
	R = f + 104
	goto N
O:
	m.StepsLeft = b - 1
	en = Fn6454(m, P, R)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = d
		k = v
		l = c
		n = P
		o = g
		p = Q
		q = R
		r = 3
		goto a
	}
	aq = en
	goto P
Q:
	aO = 0
	eq = m.G1
	if eq == 2 {
		goto bk
	}
	bP = aO
	D = d
	bQ = aO
bl:
	ey = m.G1
	if ey == 2 {
		goto bm
	}
	ar = aO
bn:
	eF = m.G1
	if eF == 0 {
		goto bo
	}
	as = bP
	S = bQ
bp:
	eH = m.G1
	bR = 0
	if base.B2i32(eH == bR)|base.B2i32(ar == bR) != 0 {
		goto bq
	}
	at = as
br:
	eK = m.G1
	eL = m.G1
	if eL != 0 {
		goto bs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bS = base.B2i32(eM == 0)
bt:
	if bS != 0 {
		goto bu
	}
	bT = 1
bv:
	if bT != 0 {
		goto bw
	}
bx:
	fT = m.G1
	if fT == 0 {
		goto by
	}
j:
	f3 = m.G1
	if f3 == 1 {
		j = d
		k = v
		l = c
		n = aq
		o = g
		p = Q
		q = R
		r = 4
		goto a
	}
	goto R
bk:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aP)))
	ew = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	bP = ex
	D = ev
	bQ = ew
	goto bl
d:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = aY
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	goto j
bm:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ar = eE
	goto bn
bo:
	eG = m.G0
	aQ = eG - 16
	m.G0 = aQ
	as = aQ + 12
	S = aQ
	goto bp
bq:
	m.StepsLeft = b - 1
	eI = Fn4042(m, 3553, D, as)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aW = as
		aX = D
		aY = 0
		goto d
	}
	at = eI
	goto br
bs:
	bS = at
	goto bt
bu:
	bT = eK
	goto bv
bw:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(ar == 1) != 0 {
		goto bz
	}
bA:
	fg = m.G1
	if fg == 0 {
		goto bB
	}
	aS = D
bC:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(ar == 2) != 0 {
		goto bD
	}
bE:
	fS = m.G1
	if fS == 0 {
		goto bF
	}
	goto bx
bz:
	eO = m.G1
	if eO == 2 {
		goto bG
	}
	aR = D
bH:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bI
	}
	bU = 0
bJ:
	if base.B2i32(eV == 0)|base.B2i32(bU == 0) != 0 {
		goto bK
	}
k:
	bW = 1
	ff = m.G1
	if ff == bW {
		aW = at
		aX = D
		aY = bW
		goto d
	}
	goto bA
bG:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aR = eU
	goto bH
bL:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + bV
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = aR
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + bV
	goto k
bI:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bU = e2
	goto bJ
bK:
	m.StepsLeft = b - 1
	e3 = Fn6445(m, aR)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bL
	}
	goto k
bB:
	fh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aS = fh
	goto bC
bD:
	aT = 0
	fj = m.G1
	if fj == 2 {
		goto bM
	}
	T = aS
	bY = aT
bN:
	fq = m.G1
	if fq == 2 {
		goto bO
	}
	aU = aT
bP:
	fx = m.G1
	if fx == 0 {
		goto bQ
	}
	U = bY
	b0 = aT
bR:
	fz = m.G1
	if fz == 0 {
		goto bS
	}
bT:
	fA = m.G1
	b1 = 0
	if base.B2i32(fA == b1)|base.B2i32(aU == b1) != 0 {
		goto bU
	}
bV:
	fC = m.G1
	if fC == 0 {
		goto bW
	}
bX:
	fD = m.G1
	if fD == 0 {
		goto bY
	}
	aV = U
bZ:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aU == 1) != 0 {
		goto b0
	}
b1:
	fH = m.G1
	if fH == 0 {
		goto b2
	}
b3:
	fR = m.G1
	if fR == 1 {
		aW = at
		aX = aS
		aY = 2
		goto d
	}
	goto bE
bM:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 8
	fn = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bX)))
	fp = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	T = fo
	bY = fp
	goto bN
l:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = b4
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 8
	goto b3
bO:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aU = fw
	goto bP
bQ:
	fy = m.G0
	bZ = fy - 16
	m.G0 = bZ
	U = bZ
	b0 = base.B2i32(4294967287 < uint32(T-9))
	goto bR
bS:
	if b0 != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn3907(m, 16903464, U)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		b3 = U
		b4 = 0
		goto l
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	fE = Fn4021(m)
	a = m.M
	b = m.StepsLeft
	aV = fE
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4036(m, aV, T)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fG = m.G1
	if fG == b2 {
		b3 = aV
		b4 = b2
		goto l
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.G0 = S + 16
	goto j
S:
	au = R
	goto T
U:
	b6 = 0
	m.StepsLeft = b - 1
	f6 = Fn6447(m, g, au, b6, b6)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = d
		k = v
		l = c
		n = aq
		o = g
		p = Q
		q = au
		r = 5
		goto a
	}
	b7 = f6
	goto V
W:
	b9 = 58
	*(*int32)(unsafe.Add(a, _consts[38])) = b9
	V = b9
	h = 0
	goto X
Y:
	ca = f9
	goto Z
aa:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(e == 6) != 0 {
		goto b4
	}
b5:
	gE = m.G1
	if gE != 0 {
		goto b6
	}
	av = f + 8
b7:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 7) != 0 {
		goto b8
	}
	cd = av
b9:
	ce = cd
	goto ab
b4:
	gb = m.G1
	if gb == 2 {
		goto ca
	}
	a0 = d
cb:
	gi = m.G1
	gj = m.G1
	if gj == 2 {
		goto cc
	}
	cb = 0
cd:
	if base.B2i32(gi == 0)|base.B2i32(cb == 0) != 0 {
		goto ce
	}
m:
	gD = m.G1
	if gD == 1 {
		j = d
		k = V
		l = c
		n = y
		o = h
		p = E
		q = z
		r = 6
		goto a
	}
	goto b5
ca:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	a0 = gh
	goto cb
cf:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + cc
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = a0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + cc
	goto m
cc:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cb = gq
	goto cd
ce:
	m.StepsLeft = b - 1
	gr = Fn6445(m, a0)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto cf
	}
	goto m
b6:
	av = d
	goto b7
b8:
	a1 = 0
	m.StepsLeft = b - 1
	gG = Fn6447(m, av, a1, a1, a1)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		j = av
		k = V
		l = c
		n = y
		o = h
		p = E
		q = z
		r = 7
		goto a
	}
	cd = gG
	goto b9
ac:
	aw = ce
	goto ad
ae:
	if aw != 0 {
		ck = aw
		a8 = V
		cl = c
		cm = h
		cn = E
		goto ar
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if cf < 0 {
		goto cg
	}
	cg = cf
ch:
	gK = *(*int32)(unsafe.Add(a, _consts[46]))
	ch = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ch
	ax = gK
	ay = ch
	F = cg
	goto af
cg:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	cg = -1
	goto ch
ag:
	m.StepsLeft = b - 1
	gM = Fn4353(m, ay, ax, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		j = ax
		k = ay
		l = c
		n = y
		o = h
		p = F
		q = z
		r = 8
		goto a
	}
	A = gM
	goto ah
ai:
	ci = A + 12
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	a2 = ci
	goto aj
ak:
	m.StepsLeft = b - 1
	gQ = Fn4966(m, A)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		j = a2
		k = A
		l = c
		n = y
		o = h
		p = F
		q = z
		r = 9
		goto a
	}
	i = gQ
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c | 40
	*(*int32)(unsafe.Add(a, uint32(i+4))) = h
	*(*int32)(unsafe.Add(a, uint32(i+8))) = F
	if G != 0 {
		goto ci
	}
	if c&4096 == 0 {
		a4 = c
		a5 = h
		goto n
	}
	a3 = i + 76
	gT = *(*int32)(unsafe.Add(a, uint32(a3)))
	cj = gT | 256
	*(*int32)(unsafe.Add(a, uint32(a3))) = cj
	a4 = cj
	a5 = a3
n:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 2745
	*(*int32)(unsafe.Add(a, uint32(i+16))) = 0
	a6 = a4
	a7 = a5
	goto an
ci:
	hI = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(i+76))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i+68))) = hJ
	a4 = c
	a5 = h
	goto n
ao:
	m.StepsLeft = b - 1
	gV = Fn4485(m, 8)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		j = i
		k = A
		l = a6
		n = y
		o = a7
		p = F
		q = z
		r = 10
		goto a
	}
	W = gV
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	gY = 18725248
	gZ = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = gZ
	m.G0 = f + 112
	m.StepsLeft = b
	return A
as:
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	a9 = g1
	goto at
au:
	g3 = m.G1
	if g3 == 2 {
		goto cj
	}
	az = 16845659
	bb = a8
	bc = a9
ck:
	hb = m.G1
	if hb == 2 {
		goto cl
	}
	bd = 0
cm:
	hi = m.G1
	co = 0
	if base.B2i32(hi == co)|base.B2i32(bd == co) != 0 {
		goto cn
	}
	be = az
co:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(bd == 1) != 0 {
		goto cp
	}
cq:
	hn = m.G1
	if hn == 0 {
		goto cr
	}
cs:
	hx = m.G1
	if hx == 1 {
		j = a9
		k = a8
		l = cl
		n = y
		o = cm
		p = cn
		q = z
		r = 11
		goto a
	}
	goto av
cj:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 12
	g7 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	g9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	az = g8
	bb = g9
	bc = ha
	goto ck
o:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = cr
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cq
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 12
	goto cs
cl:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bd = hh
	goto cm
cn:
	m.StepsLeft = b - 1
	hj = Fn3993(m, az, bb, bc)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		cq = az
		cr = 0
		goto o
	}
	be = hj
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4016(m, be)
	a = m.M
	b = m.StepsLeft
	cp = 1
	hm = m.G1
	if hm == cp {
		cq = be
		cr = cp
		goto o
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, fY, fZ, f0, f1, f2, z, f3, f4, f5, f6, f7, f8, f9, ga, p int32
	var K, o, e, dq, dr, P, ds, gb, gc, gd, ge, gf, gg, gh, f, gi int32
	var gj, dt, gk, ak, c, d, gl, du, gm, dv, gn, gp, q, gq, aV, gr int32
	var aW, gs, gt, gu, gv, gw, al, gx, gy, gz, gA, gB, am, Q, dw, dx int32
	var bM, gC, gD, gE, gF, gG, gH, gI, aX, gJ, gK, dy, gL, gM, bN, A int32
	var gN, aY, gO, dz, gP, gQ, aZ, gR, gS, a0, gT, gU, dA, gV, bO, gW int32
	var gX, gY, bP, bQ, bR, gZ, dB, g0, g1, g2, bS, bT, bU, bV, bW, g3 int32
	var g4, g5, g6, g7, g8, an, g9, ha, hb, dC, hc, bX, hd, he, dD, hf int32
	var hg, hh, hi, hj, hk, hl, B, hm, hn, ho, hp, hq, hr, hs, dE, ht int32
	var dF, hu, hv, hw, dG, hx, hy, dH, dI, hz, hA, hB, hC, hD, hE, dJ int32
	var hF, hG, hH, hI, hJ, dK, hK, v, hL, a1, hM, hN, a2, hO, dL, hP int32
	var hQ, bY, dM, dN, dO, dP, a3, bZ, hR, hS, hT, ao, hU, a4, hV, a5 int32
	var hW, hX, hY, hZ, h0, ap, h1, h2, h3, h4, h5, aq, R, dQ, dR, b0 int32
	var h6, h7, h8, h9, ia, ib, ic, a6, id, ie, dS, ig, ih, b1, C, ii int32
	var a7, ij, dT, ik, il, a8, im, in, a9, io, ip, dU, iq, b2, ir, is int32
	var it, b3, b4, b5, iu, dV, iv, iw, ix, b6, b7, b8, b9, ca, iy, iz int32
	var iA, iB, iC, iD, ar, iE, iF, iG, iH, cb, S, T, iI, cc, cd, D int32
	var as, iJ, iK, iL, w, iM, ba, iN, bb, iO, iP, iQ, iR, iS, at, iT int32
	var iU, iV, iW, iX, au, U, dW, dX, ce, iY, iZ, i0, i1, i2, i3, i4 int32
	var bc, i5, i6, dY, i7, i8, cf, E, i9, bd, ja, dZ, jb, jc, be, jd int32
	var je, bf, jf, jg, d0, jh, cg, ji, jj, jk, ch, ci, cj, jl, d1, jm int32
	var jn, jo, ck, cl, cm, cn, co, jp, jq, jr, js, jt, ju, av, jv, jw int32
	var jx, jy, d2, jz, d3, d4, d5, d6, V, d7, bg, aw, jA, jB, d8, s int32
	var d9, bh, L, jC, jD, ax, ea, jE, cp, jF, jG, jH, jI, jJ, eb, jK int32
	var jL, ec, ed, jM, jN, jO, jP, jQ, jR, jS, ee, jT, jU, bi, jV, cq int32
	var ef, jW, jX, cr, cs, bj, jY, eg, jZ, j0, ct, j1, eh, j2, j3, ei int32
	var bk, j4, j5, j6, j7, j8, j9, ka, ej, kb, kc, kd, cu, ke, F, kf int32
	var kg, cv, ek, el, kh, ki, cw, cx, ay, em, cy, cz, cA, kj, en, kk int32
	var kl, km, kn, ko, kp, kq, G, kr, ks, kt, ku, kv, kw, kx, eo, ky int32
	var ep, kz, kA, kB, eq, kC, kD, er, es, kE, kF, kG, kH, kI, kJ, et int32
	var kK, kL, kM, kN, kO, eu, kP, r, kQ, az, kR, ev, kS, ew, kT, kU int32
	var kV, kW, kX, ex, kY, kZ, bl, ey, k0, cB, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, ez, k9, la, cC, lb, eA, lc, ld, cD, le, lf, lg, lh, li int32
	var lj, eB, lk, ll, lm, eC, ln, x, lo, eD, lp, lq, eE, eF, lr, ls int32
	var eG, bm, bn, aA, lt, lu, lv, lw, lx, y, N, aB, aC, ly, lz, lA int32
	var W, lB, X, lC, lD, bo, lE, lF, lG, lH, lI, aD, lJ, lK, lL, lM int32
	var lN, aE, Y, eH, eI, cE, lO, lP, lQ, lR, lS, lT, lU, bp, lV, lW int32
	var eJ, lX, lY, cF, H, lZ, bq, l4, eK, l5, l6, br, l7, l8, bs, l9 int32
	var ma, eL, mb, cG, mc, md, me, cH, cI, cJ, mf, eM, mg, mh, mi, cK int32
	var cL, cM, cN, cO, mj, mk, ml, mm, mn, mo, aF, mp, mq, mr, ms, mt int32
	var cP, mu, mv, mw, mx, my, eN, mz, mA, eO, eP, mB, mC, mD, mE, mF int32
	var mG, mH, eQ, mI, mJ, bt, mK, cQ, eR, mL, mM, cR, cS, bu, mN, eS int32
	var mO, mP, cT, mQ, eT, mR, mS, eU, bv, mT, mU, mV, mW, mX, mY, mZ int32
	var eV, m0, m1, m2, cU, m3, eW, I, m4, m5, cV, eX, eY, m6, m7, cW int32
	var cX, aG, eZ, e0, cY, cZ, e1, e2, bw, bx, e3, by, m8, aH, m9, na int32
	var nb, c0, nc, e4, e5, e6, e7, e8, nd, e9, ne, fa, fb, bz, bA, c1 int32
	var bB, aI, nf, bC, ng, nh, ni, fc, Z, aa, aJ, aK, ab, nj, aL, nk int32
	var c2, nl, nm, nn, no, np, aM, nq, nr, ns, nt, nu, O, aN, ac, fd int32
	var fe, nv, nw, nx, ny, nz, nA, nB, bD, nC, ff, bE, aO, nD, nE, fg int32
	var c3, nF, fh, nG, nH, aP, nI, nJ, fi, fj, nK, bF, c4, nL, fk, nM int32
	var nN, aQ, c5, nO, c6, fl, bG, aR, nP, fm, fn, fo, nQ, nR, c7, nS int32
	var nT, nU, c8, c9, da, nV, nW, nX, nY, nZ, n0, aS, n1, n2, n3, n4 int32
	var n5, n6, fp, fq, bH, bI, bJ, n7, fr, n8, ad, n9, oa, ob, oc, od int32
	var ae, oe, of, og, oh, oi, oj, t, fs, db, ft, fu, fv, ok, ol, om int32
	var on, oo, op, oq, fw, or, os, ot, ou, fx, fy, ov, dc, fz, dd, ow int32
	var fA, fB, bK, aT, de, fC, ox, oy, oz, df, oA, fD, oB, oC, oD, oE int32
	var dg, fE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, af, oP, oQ, oR int32
	var oS, oT, oU, fF, fG, fH, fI, fJ, dh, di, dj, oV, fK, oW, ag, oX int32
	var oY, oZ, o0, o1, ah, o2, o3, o4, o5, o6, o7, u, fL, dk, fM, fN int32
	var fO, o8, o9, pa, pb, pc, pd, pe, fP, pf, pg, ph, pi, fQ, fR, pj int32
	var dl, fS, dm, pk, fT, fU, bL, aU, dn, fV, pl, pm, pn, do, po, fW int32
	var pp, pq, pr, ps, dp, fX, pt, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var ai, pD, pE, pF, pG, pH, pI, g, h, i, j, k, l, n, pJ, pK int32
	var pL, pM, pN, pO, J, pP, pQ, pR int32
	_, _, _, _ = g0, iv, jm, mg
	aj = 0
	fY = m.G1
	if fY == 2 {
		goto Q
	}
	p = l0
	K = l1
	o = l2
	e = l3
	dq = aj
	dr = aj
	P = aj
	ds = aj
R:
	gb = m.G1
	if gb == 2 {
		goto S
	}
	f = aj
T:
	gi = m.G1
	if gi == 0 {
		goto U
	}
	ak = dq
	c = dr
	d = ds
V:
	gl = m.G1
	if ak != 0 {
		goto W
	}
	du = 1
X:
	if du != 0 {
		goto Y
	}
	s = K
	d9 = o
	bh = ak
	L = P
Z:
	jC = m.G1
	jD = m.G1
	if jD != 0 {
		goto aa
	}
	ax = base.B2i32(s != 2)
ab:
	if ax != 0 {
		goto ac
	}
	ea = 1
ad:
	if ea != 0 {
		goto ae
	}
	cA = bh
af:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	r = ax
ah:
	kQ = m.G1
	if kQ == 0 {
		goto ai
	}
	az = cA
aj:
	kR = m.G1
	if az != 0 {
		goto ak
	}
	ev = 1
al:
	if ev == 0 {
		y = s
		N = r
		aB = az
		aC = L
		goto b
	}
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	x = az
an:
	lo = m.G1
	if lo == 0 {
		goto ao
	}
	bm = s
	bn = r
	aA = L
ap:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(f == 10) != 0 {
		goto aq
	}
ar:
	lv = m.G1
	if lv == 0 {
		goto as
	}
	y = bm
	N = bn
	aB = x
	aC = aA
b:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(f == 11) != 0 {
		goto at
	}
	W = aC
au:
	lB = m.G1
	if lB != 0 {
		goto av
	}
	X = W
aw:
	lC = m.G1
	if lC == 0 {
		goto ax
	}
ay:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(f == 12) != 0 {
		goto az
	}
aA:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(f == 13) != 0 {
		goto aB
	}
	eW = X
aC:
	I = eW
aD:
	m4 = m.G1
	if m4 == 0 {
		goto aE
	}
	e1 = y
	e2 = N
aF:
	bw = e1
	bx = e2
	e3 = I
	by = W
aG:
	m8 = m.G1
	if m8 != 0 {
		goto aH
	}
	aH = c + 68
aI:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(f == 14) != 0 {
		goto aJ
	}
	c0 = d
aK:
	nc = m.G1
	if nc == 0 {
		Z = bw
		aa = bx
		aJ = aH
		aK = by
		ab = c0
		goto l
	}
	e4 = bw
	e5 = bx
	e6 = aH
	e7 = by
	e8 = c0
aL:
	nd = m.G1
	if nd == 0 {
		goto aM
	}
	fa = e5
	fb = e6
aN:
	bz = e4
	bA = fa
	c1 = fb
	bB = e7
	aI = e8
m:
	nf = m.G1
	if nf != 0 {
		goto aO
	}
	bC = c + 68
aP:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(f == 15) != 0 {
		goto aQ
	}
	fc = aI
aR:
	Z = bz
	aa = bA
	aJ = bC
	aK = bB
	ab = fc
l:
	nj = m.G1
	if nj != 0 {
		goto aS
	}
	aL = p + 12
aT:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
aV:
	n5 = m.G1
	if n5 == 0 {
		goto aW
	}
	bH = Z
	bI = aa
	bJ = ab
aX:
	n7 = m.G1
	if bI != 0 {
		goto aY
	}
	fr = 1
aZ:
	if fr != 0 {
		goto a0
	}
a1:
	oU = m.G1
	if oU == 0 {
		goto a2
	}
	dh = bH
	di = bI
	dj = bJ
a3:
	oV = m.G1
	if di != 0 {
		goto a4
	}
	fK = 1
a5:
	if fK != 0 {
		goto a6
	}
a7:
	pI = m.G1
	if pI == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
Q:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 32
	f2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ga = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p = f3
	K = ga
	o = f4
	e = f5
	dq = f6
	dr = f7
	P = f8
	ds = f9
	goto R
a:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = n
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = l
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 32
	m.StepsLeft = b
	return
S:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	f = gh
	goto T
U:
	gj = m.G0
	dt = gj - 80
	m.G0 = dt
	gk = *(*int32)(unsafe.Add(a, uint32(p+76)))
	ak = base.B2i32(o == 2)
	c = dt
	d = gk
	goto V
W:
	du = gl
	goto X
Y:
	gm = m.G1
	dv = 0
	if base.B2i32(gm == dv)|base.B2i32(f == dv) != 0 {
		goto ba
	}
	q = ak
bb:
	gq = m.G1
	if gq == 0 {
		goto bc
	}
	aV = K
bd:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 1) != 0 {
		goto be
	}
bf:
	bX = aV
bg:
	hd = m.G1
	if hd == 0 {
		goto bh
	}
bi:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 2) != 0 {
		goto bj
	}
	v = bX
bk:
	hL = m.G1
	if hL == 0 {
		goto bl
	}
	a1 = P
bm:
	hM = m.G1
	if hM == 0 {
		goto bn
	}
	a2 = a1
bo:
	hO = m.G1
	if hO == 0 {
		goto bp
	}
	a3 = v
	bZ = a2
bq:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	ao = bZ
bs:
	hU = m.G1
	if hU == 0 {
		goto bt
	}
	a4 = a3
bu:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 4) != 0 {
		goto bv
	}
bw:
	cb = a4
	S = q
	T = ao
n:
	iI = m.G1
	if iI == 0 {
		goto bx
	}
	cd = cb
	D = S
	as = T
by:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 5) != 0 {
		goto bz
	}
	w = cd
bA:
	iM = m.G1
	if iM == 0 {
		goto bB
	}
	ba = o
bC:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 6) != 0 {
		goto bD
	}
bE:
	d2 = ba
bF:
	jz = m.G1
	if jz == 0 {
		goto bG
	}
	d4 = w
	d5 = d2
	d6 = as
bH:
	V = d4
	d7 = d5
	bg = D
	aw = d6
bI:
	jA = m.G1
	if jA == 0 {
		goto bJ
	}
	s = V
	d9 = d7
	bh = bg
	L = aw
	goto Z
ba:
	m.StepsLeft = b - 1
	gn = Fn3468(m, K)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = K
		h = o
		i = e
		j = ak
		k = P
		l = d
		n = 0
		goto a
	}
	q = gn
	goto bb
bc:
	if q != 0 {
		bX = K
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	aV = c + 48
	goto bd
be:
	aW = 0
	gs = m.G1
	if gs == 2 {
		goto bK
	}
	am = 16897718
	Q = aV
	dw = aW
	dx = aW
	bM = aW
bL:
	gC = m.G1
	if gC == 2 {
		goto bM
	}
	aX = aW
bN:
	gJ = m.G1
	if gJ == 0 {
		goto bO
	}
	bN = dw
	A = dx
bP:
	gN = m.G1
	if gN == 0 {
		goto bQ
	}
	aY = bN
bR:
	gO = m.G1
	dz = 0
	if base.B2i32(gO == dz)|base.B2i32(aX == dz) != 0 {
		goto bS
	}
	aZ = aY
bT:
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	a0 = bM
bV:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(aX == 1) != 0 {
		goto bW
	}
	bO = Q
bX:
	gW = m.G1
	if gW == 0 {
		goto bY
	}
	bP = am
	bQ = bO
	bR = aZ
bZ:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aX == 2) != 0 {
		goto b0
	}
o:
	g2 = m.G1
	if g2 == 0 {
		goto b1
	}
p:
	dC = 1
	hc = m.G1
	if hc == dC {
		g = aV
		h = o
		i = e
		j = q
		k = P
		l = d
		n = dC
		goto a
	}
	goto bf
bK:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 20
	gw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(al)))
	gy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = gx
	Q = gB
	dw = gy
	dx = gz
	bM = gA
	goto bL
c:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bW
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bS
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bV
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 20
	goto p
bM:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	aX = gI
	goto bN
bO:
	gK = m.G0
	dy = gK - 16
	m.G0 = dy
	m.StepsLeft = b - 1
	gL = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	bN = base.B2i32(gM == 2)
	A = dy
	goto bP
bQ:
	if bN != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	aY = A + 8
	goto bR
bS:
	m.StepsLeft = b - 1
	gP = Fn8720(m, aY)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		bS = am
		bT = Q
		bU = aY
		bV = bM
		bW = 0
		goto c
	}
	aZ = gP
	goto bT
bU:
	gS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a0 = gS
	goto bV
bW:
	m.StepsLeft = b - 1
	gU = Fn3894(m, 0, aZ, a0, am, Q)
	a = m.M
	b = m.StepsLeft
	dA = 1
	gV = m.G1
	if gV == dA {
		bS = am
		bT = Q
		bU = aZ
		bV = a0
		bW = dA
		goto c
	}
	bO = gU
	goto bX
bY:
	gX = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bO
	gY = *(*int32)(unsafe.Add(a, _consts[49]))
	bP = gX
	bQ = gY
	bR = A + 12
	goto bZ
b0:
	dB = 1
	m.StepsLeft = b - 1
	g0 = Fn8603(m, bP, bQ, dB, bR)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == dB {
		bS = bP
		bT = bQ
		bU = bR
		bV = a0
		bW = 2
		goto c
	}
	goto o
b1:
	m.G0 = A + 16
	goto p
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	goto bi
bj:
	dD = 0
	hf = m.G1
	if hf == 2 {
		goto b2
	}
	B = o
b3:
	hm = m.G1
	if hm == 2 {
		goto b4
	}
	dE = dD
b5:
	ht = m.G1
	if ht != 0 {
		goto b6
	}
	dF = base.B2i32(B == 0)
b7:
	hu = m.G1
	if hu == 0 {
		goto b8
	}
b9:
	hw = m.G1
	dG = 0
	if base.B2i32(hw == dG)|base.B2i32(dE == dG) != 0 {
		goto ca
	}
	dH = B
cb:
	dI = dH
cc:
	hz = m.G1
	if hz == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hK = m.G1
	if hK == 1 {
		g = bX
		h = o
		i = e
		j = q
		k = P
		l = d
		n = 2
		goto a
	}
	v = dK
	goto bk
b2:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	B = hl
	goto b3
ce:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + dJ
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = B
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + dJ
	dK = 0
	goto q
b4:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	dE = hs
	goto b5
b6:
	dF = dD
	goto b7
b8:
	if dF != 0 {
		goto r
	}
	if B&3 != 0 {
		goto r
	}
	hv = *(*int32)(unsafe.Add(a, uint32(B)))
	if hv&31 == 5 {
		dI = B
		goto cc
	}
r:
	goto b9
ca:
	m.StepsLeft = b - 1
	hx = Fn5987(m, B, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto ce
	}
	dH = hx
	goto cb
cd:
	dK = dI
	goto q
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	a1 = base.B2i32(v == 2)
	goto bm
bn:
	if a1 != 0 {
		cd = v
		D = q
		as = a1
		goto by
	}
	hN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a2 = base.B2i32(hN != 1)
	goto bo
bp:
	if a2 != 0 {
		dO = v
		dP = a2
		goto s
	}
	dL = v + 16
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if hP&32 != 0 {
		goto cf
	}
	bY = dL
cg:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	dN = base.B2i32(dM != 45)
	if dM != 45 {
		dO = dN
		dP = bY
		goto s
	}
	cb = dN
	S = 0
	T = q
	goto n
s:
	a3 = dO
	bZ = dP
	goto bq
cf:
	hQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	bY = hQ
	goto cg
br:
	m.StepsLeft = b - 1
	hS = Fn3468(m, o)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		g = a3
		h = o
		i = e
		j = q
		k = bZ
		l = d
		n = 3
		goto a
	}
	ao = hS
	goto bs
bt:
	if ao != 0 {
		cb = a3
		S = q
		T = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	a4 = c + 32
	goto bu
bv:
	a5 = 0
	hW = m.G1
	if hW == 2 {
		goto ch
	}
	aq = 16897718
	R = a4
	dQ = a5
	dR = a5
	b0 = a5
ci:
	h6 = m.G1
	if h6 == 2 {
		goto cj
	}
	a6 = a5
ck:
	id = m.G1
	if id == 0 {
		goto cl
	}
	b1 = dQ
	C = dR
cm:
	ii = m.G1
	if ii == 0 {
		goto cn
	}
	a7 = b1
co:
	ij = m.G1
	dT = 0
	if base.B2i32(ij == dT)|base.B2i32(a6 == dT) != 0 {
		goto cp
	}
	a8 = a7
cq:
	im = m.G1
	if im == 0 {
		goto cr
	}
	a9 = b0
cs:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(a6 == 1) != 0 {
		goto ct
	}
	b2 = R
cu:
	ir = m.G1
	if ir == 0 {
		goto cv
	}
	b3 = aq
	b4 = b2
	b5 = a8
cw:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(a6 == 2) != 0 {
		goto cx
	}
t:
	ix = m.G1
	if ix == 0 {
		goto cy
	}
u:
	iH = m.G1
	if iH == 1 {
		g = a4
		h = o
		i = e
		j = q
		k = ao
		l = d
		n = 4
		goto a
	}
	goto bw
ch:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 20
	h0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = h1
	R = h5
	dQ = h2
	dR = h3
	b0 = h4
	goto ci
d:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ca
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = b6
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = b9
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 20
	goto u
cj:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	a6 = ic
	goto ck
cl:
	ie = m.G0
	dS = ie - 16
	m.G0 = dS
	m.StepsLeft = b - 1
	ig = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	b1 = base.B2i32(ih == 2)
	C = dS
	goto cm
cn:
	if b1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = R
	a7 = C + 8
	goto co
cp:
	m.StepsLeft = b - 1
	ik = Fn8720(m, a7)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		b6 = aq
		b7 = R
		b8 = a7
		b9 = b0
		ca = 0
		goto d
	}
	a8 = ik
	goto cq
cr:
	in = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a9 = in
	goto cs
ct:
	m.StepsLeft = b - 1
	ip = Fn3894(m, 0, a8, a9, aq, R)
	a = m.M
	b = m.StepsLeft
	dU = 1
	iq = m.G1
	if iq == dU {
		b6 = aq
		b7 = R
		b8 = a8
		b9 = a9
		ca = dU
		goto d
	}
	b2 = ip
	goto cu
cv:
	is = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b2
	it = *(*int32)(unsafe.Add(a, _consts[49]))
	b3 = is
	b4 = it
	b5 = C + 12
	goto cw
cx:
	dV = 1
	m.StepsLeft = b - 1
	iv = Fn8603(m, b3, b4, dV, b5)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == dV {
		b6 = b3
		b7 = b4
		b8 = b5
		b9 = a9
		ca = 2
		goto d
	}
	goto t
cy:
	m.G0 = C + 16
	goto u
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	if S != T {
		goto cz
	}
	cc = 0
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cc
	V = cc
	d7 = o
	bg = S
	aw = T
	goto bI
cz:
	cc = S
	goto cA
bz:
	m.StepsLeft = b - 1
	iK = Fn3468(m, o)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		g = cd
		h = o
		i = e
		j = D
		k = as
		l = d
		n = 5
		goto a
	}
	w = iK
	goto bA
bB:
	if w != 0 {
		d2 = o
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	ba = c + 16
	goto bC
bD:
	bb = 0
	iO = m.G1
	if iO == 2 {
		goto cB
	}
	au = 16897718
	U = ba
	dW = bb
	dX = bb
	ce = bb
cC:
	iY = m.G1
	if iY == 2 {
		goto cD
	}
	bc = bb
cE:
	i5 = m.G1
	if i5 == 0 {
		goto cF
	}
	cf = dW
	E = dX
cG:
	i9 = m.G1
	if i9 == 0 {
		goto cH
	}
	bd = cf
cI:
	ja = m.G1
	dZ = 0
	if base.B2i32(ja == dZ)|base.B2i32(bc == dZ) != 0 {
		goto cJ
	}
	be = bd
cK:
	jd = m.G1
	if jd == 0 {
		goto cL
	}
	bf = ce
cM:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(bc == 1) != 0 {
		goto cN
	}
	cg = U
cO:
	ji = m.G1
	if ji == 0 {
		goto cP
	}
	ch = au
	ci = cg
	cj = be
cQ:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(bc == 2) != 0 {
		goto cR
	}
v:
	jo = m.G1
	if jo == 0 {
		goto cS
	}
w:
	jy = m.G1
	if jy == 1 {
		g = w
		h = ba
		i = e
		j = D
		k = as
		l = d
		n = 6
		goto a
	}
	goto bE
cB:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 20
	iS = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(at)))
	iU = *(*int32)(unsafe.Add(a, uint32(at)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(at)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(at)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = iT
	U = iX
	dW = iU
	dX = iV
	ce = iW
	goto cC
e:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = co
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ck
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cn
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	goto w
cD:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	bc = i4
	goto cE
cF:
	i6 = m.G0
	dY = i6 - 16
	m.G0 = dY
	m.StepsLeft = b - 1
	i7 = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cf = base.B2i32(i8 == 2)
	E = dY
	goto cG
cH:
	if cf != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	bd = E + 8
	goto cI
cJ:
	m.StepsLeft = b - 1
	jb = Fn8720(m, bd)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		ck = au
		cl = U
		cm = bd
		cn = ce
		co = 0
		goto e
	}
	be = jb
	goto cK
cL:
	je = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bf = je
	goto cM
cN:
	m.StepsLeft = b - 1
	jg = Fn3894(m, 0, be, bf, au, U)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	jh = m.G1
	if jh == d0 {
		ck = au
		cl = U
		cm = be
		cn = bf
		co = d0
		goto e
	}
	cg = jg
	goto cO
cP:
	jj = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cg
	jk = *(*int32)(unsafe.Add(a, _consts[49]))
	ch = jj
	ci = jk
	cj = E + 12
	goto cQ
cR:
	d1 = 1
	m.StepsLeft = b - 1
	jm = Fn8603(m, ch, ci, d1, cj)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == d1 {
		ck = ch
		cl = ci
		cm = cj
		cn = bf
		co = 2
		goto e
	}
	goto v
cS:
	m.G0 = E + 16
	goto w
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w
	d3 = base.B2i32(w == D)
	if w == D {
		e4 = w
		e5 = d3
		e6 = D
		e7 = as
		e8 = d
		goto aL
	}
	d4 = D
	d5 = d3
	d6 = w
	goto bH
bJ:
	jB = *(*int32)(unsafe.Add(a, _consts[4]))
	if V == jB {
		d8 = 0
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = d8
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
		bz = V
		bA = d8
		c1 = bg
		bB = aw
		aI = d
		goto m
	}
	bz = aw
	bA = V
	c1 = bg
	bB = aw
	aI = d
	goto m
aa:
	ax = d9
	goto ab
ac:
	ea = jC
	goto ad
ae:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 7) != 0 {
		goto cT
	}
	F = bh
cU:
	kf = m.G1
	if kf == 0 {
		goto cV
	}
	cA = F
	goto af
cT:
	cp = 0
	jF = m.G1
	if jF == 2 {
		goto cW
	}
	ec = cp
	ed = cp
cX:
	jM = m.G1
	if jM == 2 {
		goto cY
	}
	ee = cp
cZ:
	jT = m.G1
	if jT == 0 {
		goto c0
	}
	bi = ed
c1:
	jV = m.G1
	if jV == 0 {
		goto c2
	}
	cs = ec
	bj = bi
c3:
	jY = m.G1
	eg = 0
	if base.B2i32(jY == eg)|base.B2i32(ee == eg) != 0 {
		goto c4
	}
	ct = cs
c5:
	j1 = m.G1
	if j1 == 0 {
		goto c6
	}
	ei = bj
c7:
	bk = ei
f:
	j4 = m.G1
	if j4 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ke = m.G1
	if ke == 1 {
		g = s
		h = ax
		i = e
		j = bh
		k = L
		l = d
		n = 7
		goto a
	}
	F = cu
	goto cU
cW:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 8
	jJ = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(eb)))
	jL = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ec = jL
	ed = jK
	goto cX
c9:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bj
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = cs
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 8
	cu = 0
	goto g
cY:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	ee = jS
	goto cZ
c0:
	jU = *(*int32)(unsafe.Add(a, _consts[50]))
	bi = jU
	goto c1
c2:
	if bi != 0 {
		bk = bi
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, _consts[51]))
	if !(0 <= cq) {
		cs = cq
		bj = 0
		goto c3
	}
	ef = cq & 16777215
	jW = *(*int32)(unsafe.Add(a, _consts[2]))
	if ef < jW {
		goto da
	}
	cr = 0
db:
	*(*int32)(unsafe.Add(a, _consts[50])) = cr
	cu = cr
	goto g
da:
	jX = *(*int32)(unsafe.Add(a, uint32(ef<<4)+uint32(_consts[3])))
	cr = jX
	goto db
c4:
	m.StepsLeft = b - 1
	jZ = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		goto c9
	}
	ct = jZ
	goto c5
c6:
	if ct < 0 {
		bk = bj
		goto f
	}
	eh = ct & 16777215
	j2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if j2 <= eh {
		bk = 0
		goto f
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eh<<4)+uint32(_consts[3])))
	ei = j3
	goto c7
c8:
	cu = bk
	goto g
cV:
	kg = *(*int32)(unsafe.Add(a, _consts[4]))
	if F == kg {
		goto dc
	}
	cv = *(*int32)(unsafe.Add(a, _consts[52]))
	if cv != 0 {
		cx = cv
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, _consts[53]))
	if ek < 0 {
		cx = cv
		goto x
	}
	el = ek & 16777215
	kh = *(*int32)(unsafe.Add(a, _consts[2]))
	if el < kh {
		goto dd
	}
	cw = 0
de:
	*(*int32)(unsafe.Add(a, _consts[52])) = cw
	cx = cw
x:
	ay = cx
df:
	switch ay {
	case 0, 2:
		goto y
	default:
	}
	if ay == F {
		goto y
	}
	cy = ay
	cz = F
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	Z = cy
	aa = cz
	aJ = F
	aK = L
	ab = d
	goto l
y:
	if ay == F {
		goto dh
	}
	em = 0
di:
	cy = em
	cz = 0
	goto dg
dc:
	ay = 0
	goto df
dd:
	ki = *(*int32)(unsafe.Add(a, uint32(el<<4)+uint32(_consts[3])))
	cw = ki
	goto de
dh:
	em = F
	goto di
ag:
	en = 0
	kk = m.G1
	if kk == 2 {
		goto dj
	}
	G = s
dk:
	kr = m.G1
	if kr == 2 {
		goto dl
	}
	eo = en
dm:
	ky = m.G1
	if ky != 0 {
		goto dn
	}
	ep = base.B2i32(G == 0)
do:
	kz = m.G1
	if kz == 0 {
		goto dp
	}
dq:
	kB = m.G1
	eq = 0
	if base.B2i32(kB == eq)|base.B2i32(eo == eq) != 0 {
		goto dr
	}
	er = G
ds:
	es = er
dt:
	kE = m.G1
	if kE == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kP = m.G1
	if kP == 1 {
		g = s
		h = ax
		i = e
		j = cA
		k = L
		l = d
		n = 8
		goto a
	}
	r = eu
	goto ah
dj:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	G = kq
	goto dk
dv:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = 0
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	et = 4
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + et
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = G
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + et
	eu = 0
	goto z
dl:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	eo = kx
	goto dm
dn:
	ep = en
	goto do
dp:
	if ep != 0 {
		goto A
	}
	if G&3 != 0 {
		goto A
	}
	kA = *(*int32)(unsafe.Add(a, uint32(G)))
	if kA&31 == 5 {
		es = G
		goto dt
	}
A:
	goto dq
dr:
	m.StepsLeft = b - 1
	kC = Fn5987(m, G, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		goto dv
	}
	er = kC
	goto ds
du:
	eu = es
	goto z
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	az = base.B2i32(r == 2)
	goto aj
ak:
	ev = kR
	goto al
am:
	ew = 0
	kT = m.G1
	if kT == 2 {
		goto dw
	}
	bl = r
	ey = ew
dx:
	k0 = m.G1
	if k0 != 0 {
		goto dy
	}
	cB = 0
dz:
	k1 = m.G1
	k2 = m.G1
	if k2 == 2 {
		goto dA
	}
	ez = ew
dB:
	if base.B2i32(k1 == 0)|base.B2i32(ez == 0) != 0 {
		goto dC
	}
	cC = bl
dD:
	lb = m.G1
	if lb == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ln = m.G1
	if ln == 1 {
		g = s
		h = r
		i = e
		j = az
		k = L
		l = d
		n = 9
		goto a
	}
	x = eC
	goto an
dF:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bl
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cB
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 8
	eC = 0
	goto B
dw:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 8
	kX = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(ex)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	bl = kY
	ey = kZ
	goto dx
dy:
	cB = ey
	goto dz
dA:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	ez = k8
	goto dB
dC:
	m.StepsLeft = b - 1
	k9 = Fn3462(m, bl)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		goto dF
	}
	cC = k9
	goto dD
dE:
	if cC < 0 {
		cD = cB
		goto C
	}
	eA = cC & 16777215
	lc = *(*int32)(unsafe.Add(a, _consts[2]))
	if lc <= eA {
		cD = 0
		goto C
	}
	ld = *(*int32)(unsafe.Add(a, uint32(eA<<4)+uint32(_consts[3])))
	cD = ld
C:
	eC = cD
	goto B
ao:
	eD = *(*int32)(unsafe.Add(a, uint32(x+12)))
	lp = base.B2i32(eD != 1)
	if eD != 1 {
		y = s
		N = r
		aB = x
		aC = lp
		goto b
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	eE = lq & 1
	if eE != 0 {
		y = s
		N = r
		aB = x
		aC = eE
		goto b
	}
	eF = r + 16
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if lr&32 != 0 {
		goto dG
	}
	eG = eF
dH:
	bm = eG
	bn = c + 76
	aA = c + 72
	goto ap
dG:
	ls = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = ls
	goto dH
aq:
	m.StepsLeft = b - 1
	Fn4957(m, bm, x, bn, aA, 0)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		g = bm
		h = bn
		i = e
		j = x
		k = aA
		l = d
		n = 10
		goto a
	}
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c - -64
	lw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = lx
	bx = lw
	e3 = x
	by = aA
	goto aG
at:
	m.StepsLeft = b - 1
	lz = Fn3468(m, y)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = y
		h = N
		i = e
		j = aB
		k = aC
		l = d
		n = 11
		goto a
	}
	W = lz
	goto au
av:
	X = aB
	goto aw
ax:
	if X != 0 {
		I = X
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto ay
az:
	bo = 0
	lE = m.G1
	if lE == 2 {
		goto dI
	}
	aE = 16897718
	Y = c
	eH = bo
	eI = bo
	cE = bo
dJ:
	lO = m.G1
	if lO == 2 {
		goto dK
	}
	bp = bo
dL:
	lV = m.G1
	if lV == 0 {
		goto dM
	}
	cF = eH
	H = eI
dN:
	lZ = m.G1
	if lZ == 0 {
		goto dO
	}
	bq = cF
dP:
	l4 = m.G1
	eK = 0
	if base.B2i32(l4 == eK)|base.B2i32(bp == eK) != 0 {
		goto dQ
	}
	br = bq
dR:
	l7 = m.G1
	if l7 == 0 {
		goto dS
	}
	bs = cE
dT:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(bp == 1) != 0 {
		goto dU
	}
	cG = Y
dV:
	mc = m.G1
	if mc == 0 {
		goto dW
	}
	cH = aE
	cI = cG
	cJ = br
dX:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(bp == 2) != 0 {
		goto dY
	}
D:
	mi = m.G1
	if mi == 0 {
		goto dZ
	}
E:
	ms = m.G1
	if ms == 1 {
		g = y
		h = N
		i = e
		j = X
		k = W
		l = d
		n = 12
		goto a
	}
	goto aA
dI:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 20
	lI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	lK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = lJ
	Y = lN
	eH = lK
	eI = lL
	cE = lM
	goto dJ
h:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = cO
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cK
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cN
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 20
	goto E
dK:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	bp = lU
	goto dL
dM:
	lW = m.G0
	eJ = lW - 16
	m.G0 = eJ
	m.StepsLeft = b - 1
	lX = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	cF = base.B2i32(lY == 2)
	H = eJ
	goto dN
dO:
	if cF != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Y
	bq = H + 8
	goto dP
dQ:
	m.StepsLeft = b - 1
	l5 = Fn8720(m, bq)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		cK = aE
		cL = Y
		cM = bq
		cN = cE
		cO = 0
		goto h
	}
	br = l5
	goto dR
dS:
	l8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bs = l8
	goto dT
dU:
	m.StepsLeft = b - 1
	ma = Fn3894(m, 0, br, bs, aE, Y)
	a = m.M
	b = m.StepsLeft
	eL = 1
	mb = m.G1
	if mb == eL {
		cK = aE
		cL = Y
		cM = br
		cN = bs
		cO = eL
		goto h
	}
	cG = ma
	goto dV
dW:
	md = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cG
	me = *(*int32)(unsafe.Add(a, _consts[49]))
	cH = md
	cI = me
	cJ = H + 12
	goto dX
dY:
	eM = 1
	m.StepsLeft = b - 1
	mg = Fn8603(m, cH, cI, eM, cJ)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == eM {
		cK = cH
		cL = cI
		cM = cJ
		cN = bs
		cO = 2
		goto h
	}
	goto D
dZ:
	m.G0 = H + 16
	goto E
aB:
	cP = 0
	mu = m.G1
	if mu == 2 {
		goto d0
	}
	eO = cP
	eP = cP
d1:
	mB = m.G1
	if mB == 2 {
		goto d2
	}
	eQ = cP
d3:
	mI = m.G1
	if mI == 0 {
		goto d4
	}
	bt = eP
d5:
	mK = m.G1
	if mK == 0 {
		goto d6
	}
	cS = eO
	bu = bt
d7:
	mN = m.G1
	eS = 0
	if base.B2i32(mN == eS)|base.B2i32(eQ == eS) != 0 {
		goto d8
	}
	cT = cS
d9:
	mQ = m.G1
	if mQ == 0 {
		goto ea
	}
	eU = bu
eb:
	bv = eU
i:
	mT = m.G1
	if mT == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m3 = m.G1
	if m3 == 1 {
		g = y
		h = N
		i = e
		j = X
		k = W
		l = d
		n = 13
		goto a
	}
	eW = cU
	goto aC
d0:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 8
	my = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(eN)))
	mA = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = mA
	eP = mz
	goto d1
ed:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = 0
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bu
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = cS
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 8
	cU = 0
	goto j
d2:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	eQ = mH
	goto d3
d4:
	mJ = *(*int32)(unsafe.Add(a, _consts[50]))
	bt = mJ
	goto d5
d6:
	if bt != 0 {
		bv = bt
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if !(0 <= cQ) {
		cS = cQ
		bu = 0
		goto d7
	}
	eR = cQ & 16777215
	mL = *(*int32)(unsafe.Add(a, _consts[2]))
	if eR < mL {
		goto ee
	}
	cR = 0
ef:
	*(*int32)(unsafe.Add(a, _consts[50])) = cR
	cU = cR
	goto j
ee:
	mM = *(*int32)(unsafe.Add(a, uint32(eR<<4)+uint32(_consts[3])))
	cR = mM
	goto ef
d8:
	m.StepsLeft = b - 1
	mO = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto ed
	}
	cT = mO
	goto d9
ea:
	if cT < 0 {
		bv = bu
		goto i
	}
	eT = cT & 16777215
	mR = *(*int32)(unsafe.Add(a, _consts[2]))
	if mR <= eT {
		bv = 0
		goto i
	}
	mS = *(*int32)(unsafe.Add(a, uint32(eT<<4)+uint32(_consts[3])))
	eU = mS
	goto eb
ec:
	cU = bv
	goto j
aE:
	m5 = *(*int32)(unsafe.Add(a, _consts[4]))
	if I == m5 {
		goto eg
	}
	cV = *(*int32)(unsafe.Add(a, _consts[52]))
	if cV != 0 {
		cX = cV
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, _consts[53]))
	if eX < 0 {
		cX = cV
		goto F
	}
	eY = eX & 16777215
	m6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if eY < m6 {
		goto eh
	}
	cW = 0
ei:
	*(*int32)(unsafe.Add(a, _consts[52])) = cW
	cX = cW
F:
	aG = cX
ej:
	switch aG {
	case 0, 2:
		goto G
	default:
	}
	if aG == I {
		goto G
	}
	cY = aG
	cZ = I
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cY
	e1 = cY
	e2 = cZ
	goto aF
G:
	if aG == I {
		goto el
	}
	eZ = 0
em:
	if W != 0 {
		goto en
	}
	e0 = eZ
eo:
	cY = e0
	cZ = 0
	goto ek
eg:
	aG = 0
	goto ej
eh:
	m7 = *(*int32)(unsafe.Add(a, uint32(eY<<4)+uint32(_consts[3])))
	cW = m7
	goto ei
el:
	eZ = I
	goto em
en:
	e0 = I
	goto eo
aH:
	aH = e3
	goto aI
aJ:
	m.StepsLeft = b - 1
	na = Fn8249(m, e, aH, d)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		g = bw
		h = bx
		i = e
		j = aH
		k = by
		l = d
		n = 14
		goto a
	}
	c0 = na
	goto aK
aM:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e9
	ne = *(*int32)(unsafe.Add(a, _consts[4]))
	fa = e9
	fb = ne
	goto aN
aO:
	bC = c1
	goto aP
aQ:
	m.StepsLeft = b - 1
	nh = Fn8249(m, e, bC, aI)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		g = bz
		h = bA
		i = e
		j = bC
		k = bB
		l = aI
		n = 15
		goto a
	}
	fc = nh
	goto aR
aS:
	aL = e
	goto aT
aU:
	c2 = 0
	nl = m.G1
	if nl == 2 {
		goto ep
	}
	O = aL
	aN = ab
	ac = Z
	fd = c2
	fe = c2
eq:
	nv = m.G1
	if nv == 2 {
		goto er
	}
	bD = c2
es:
	nC = m.G1
	if nC == 0 {
		goto et
	}
	bE = fd
	aO = fe
eu:
	nD = m.G1
	if nD == 0 {
		goto ev
	}
ew:
	nE = m.G1
	if ac != 0 {
		goto ex
	}
	fg = 1
ey:
	c3 = 0
	nF = m.G1
	if base.B2i32(nF == c3)|base.B2i32(bD == c3) != 0 {
		goto ez
	}
	fh = c3
eA:
	if fh != 0 {
		goto eB
	}
	aP = ac
eC:
	nI = m.G1
	if nI == 0 {
		goto eD
	}
	bF = O
	c4 = aP
eE:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(bD == 1) != 0 {
		goto eF
	}
eG:
	nN = m.G1
	if nN == 0 {
		goto eH
	}
	aQ = bF
	c5 = c4
H:
	nO = m.G1
	if nO == 0 {
		goto eI
	}
	fl = c5
eJ:
	bG = aQ
	aR = fl
I:
	nP = m.G1
	if nP == 0 {
		goto eK
	}
	fn = bG
	fo = aR
eL:
	nQ = m.G1
	if nQ == 0 {
		goto eM
	}
	c7 = fn
eN:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(bD == 2) != 0 {
		goto eO
	}
eP:
	nU = m.G1
	if nU == 0 {
		goto eQ
	}
J:
	n4 = m.G1
	if n4 == 1 {
		g = Z
		h = aa
		i = aL
		j = aJ
		k = aK
		l = ab
		n = 16
		goto a
	}
	goto aV
ep:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 20
	np = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(aM)))
	nr = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	O = nq
	aN = nr
	ac = ns
	fd = nu
	fe = nt
	goto eq
k:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = da
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = c8
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = bE
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 20
	goto J
er:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	bD = nB
	goto es
et:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = ff & 4
	aO = ff
	goto eu
ev:
	if aa != 0 {
		aQ = O
		c5 = ac
		goto H
	}
	if aO&5 != 1 {
		aQ = O
		c5 = ac
		goto H
	}
	goto ew
ex:
	fg = nE
	goto ey
ez:
	fh = fg
	goto eA
eB:
	m.StepsLeft = b - 1
	nG = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		c8 = O
		c9 = ac
		da = 0
		goto k
	}
	aP = nG
	goto eC
eD:
	nJ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if nJ != 1 {
		fj = aP
		goto K
	}
	m.StepsLeft = b - 1
	fi = Fn3459(m, aP)
	a = m.M
	b = m.StepsLeft
	if fi != 0 {
		fj = fi
		goto K
	}
	bG = O
	aR = base.B2i32(aN&32512 == 0)
	goto I
K:
	nK = *(*int32)(unsafe.Add(a, _consts[5]))
	bF = nK
	c4 = fj
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn3887(m, bF, 16883849, 0)
	a = m.M
	b = m.StepsLeft
	fk = 1
	nM = m.G1
	if nM == fk {
		c8 = bF
		c9 = c4
		da = fk
		goto k
	}
	goto eG
eH:
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	c6 = base.B2i32(aN&32512 == 0)
	if aN&32512 == 0 {
		bG = aQ
		aR = c6
		goto I
	}
	if bE != 0 {
		fn = aQ
		fo = c6
		goto eL
	}
	fl = c6
	goto eJ
eK:
	if aR != 0 {
		goto L
	}
	if bE != 0 {
		goto L
	}
	fm = aO | 4096
eR:
	*(*int32)(unsafe.Add(a, uint32(bG))) = fm
eS:
	goto J
L:
	if aR == 0 {
		goto eS
	}
	fm = aO & -4097
	goto eR
eM:
	nR = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = nR
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn3887(m, c7, 16884058, 0)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		c8 = c7
		c9 = fo
		da = 2
		goto k
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(p+76))) = ab
	*(*int32)(unsafe.Add(a, uint32(p+72))) = aa
	*(*int32)(unsafe.Add(a, uint32(p+68))) = Z
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(p+80))) = n6
	fp = p + 84
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bH = fp
	bI = base.B2i32(fq == 0)
	bJ = fq
	goto aX
aY:
	fr = n7
	goto aZ
a0:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(f == 17) != 0 {
		goto eT
	}
eU:
	oT = m.G1
	if oT == 0 {
		goto eV
	}
eW:
	goto a1
eT:
	ad = 0
	n9 = m.G1
	if n9 == 2 {
		goto eX
	}
	t = bJ
	fs = ad
	db = ad
	ft = ad
	fu = ad
	fv = ad
eY:
	ok = m.G1
	if ok == 2 {
		goto eZ
	}
	fw = ad
e0:
	or = m.G1
	if or == 0 {
		goto e1
	}
	dc = fs
	fz = db
	dd = fv
e2:
	ow = m.G1
	if ow == 0 {
		goto e3
	}
	fA = dc
	fB = fz
	bK = fu
e4:
	aT = fA
	de = fB
	fC = ft
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = m.G1
	if ox == 0 {
		goto e6
	}
	df = fC
e7:
	oA = m.G1
	fD = 0
	if base.B2i32(oA == fD)|base.B2i32(fw == fD) != 0 {
		goto e8
	}
e9:
	oC = m.G1
	if oC == 0 {
		goto fa
	}
M:
	oG = m.G1
	if oG == 0 {
		goto fb
	}
N:
	oS = m.G1
	if oS == 1 {
		g = bH
		h = bI
		i = aL
		j = aJ
		k = aK
		l = bJ
		n = 17
		goto a
	}
	goto eU
eX:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 24
	od = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(ae)))
	of = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	og = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	oi = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	oj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = oe
	fs = oj
	db = of
	ft = og
	fu = oh
	fv = oi
	goto eY
fc:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = 0
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(af))) = t
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dd
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 24
	goto N
eZ:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	fw = oq
	goto e0
e1:
	os = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if os != 0 {
		goto fd
	}
	fx = db
fe:
	fy = t + 60
	ov = *(*int32)(unsafe.Add(a, uint32(fy)))
	dc = base.B2i32(ov <= 0)
	fz = fx
	dd = fy
	goto e2
fd:
	ot = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ou = *(*int32)(unsafe.Add(a, uint32(t+24)))
	m.StepsLeft = b - 1
	Fn4506(m, ot)
	a = m.M
	b = m.StepsLeft
	fx = ou
	goto fe
e3:
	if dc != 0 {
		goto M
	}
	fA = 16
	fB = 0
	bK = t + 48
	goto e4
e6:
	oy = *(*int32)(unsafe.Add(a, uint32(bK)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+aT-16)))
	df = oz
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn8232(m, df)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		goto fc
	}
	goto e9
fa:
	oD = *(*int32)(unsafe.Add(a, uint32(bK)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD+aT-12)))
	m.StepsLeft = b - 1
	Fn4506(m, oE)
	a = m.M
	b = m.StepsLeft
	dg = de + 1
	fE = *(*int32)(unsafe.Add(a, uint32(dd)))
	oF = base.B2i32(dg < fE)
	if dg < fE {
		aT = aT + 24
		de = dg
		fC = oF
		goto e5
	}
	goto M
fb:
	oH = *(*int32)(unsafe.Add(a, uint32(t+32)))
	m.StepsLeft = b - 1
	Fn4506(m, oH)
	a = m.M
	b = m.StepsLeft
	oI = *(*int32)(unsafe.Add(a, uint32(t+48)))
	m.StepsLeft = b - 1
	Fn4506(m, oI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, t)
	a = m.M
	b = m.StepsLeft
	goto N
eV:
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	goto eW
a2:
	fF = p + 88
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != 0 {
		goto ff
	}
fg:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(p+100))) = fH
	*(*int64)(unsafe.Add(a, uint32(p+92))) = 0
	fI = p + 104
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	dh = fI
	di = base.B2i32(fJ == fH)
	dj = fJ
	goto a3
ff:
	m.StepsLeft = b - 1
	Fn4506(m, fG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	goto fg
a4:
	fK = oV
	goto a5
a6:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(f == 18) != 0 {
		goto fh
	}
fi:
	pH = m.G1
	if pH == 0 {
		goto fj
	}
fk:
	goto a7
fh:
	ag = 0
	oX = m.G1
	if oX == 2 {
		goto fl
	}
	u = dj
	fL = ag
	dk = ag
	fM = ag
	fN = ag
	fO = ag
fm:
	o8 = m.G1
	if o8 == 2 {
		goto fn
	}
	fP = ag
fo:
	pf = m.G1
	if pf == 0 {
		goto fp
	}
	dl = fL
	fS = dk
	dm = fO
fq:
	pk = m.G1
	if pk == 0 {
		goto fr
	}
	fT = dl
	fU = fS
	bL = fN
fs:
	aU = fT
	dn = fU
	fV = fM
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = m.G1
	if pl == 0 {
		goto fu
	}
	do = fV
fv:
	po = m.G1
	fW = 0
	if base.B2i32(po == fW)|base.B2i32(fP == fW) != 0 {
		goto fw
	}
fx:
	pq = m.G1
	if pq == 0 {
		goto fy
	}
O:
	pu = m.G1
	if pu == 0 {
		goto fz
	}
P:
	pG = m.G1
	if pG == 1 {
		g = dh
		h = di
		i = aL
		j = aJ
		k = aK
		l = dj
		n = 18
		goto a
	}
	goto fi
fl:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 24
	o1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	o3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	o6 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	o7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	u = o2
	fL = o7
	dk = o3
	fM = o4
	fN = o5
	fO = o6
	goto fm
fA:
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(py))) = 0
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 4
	pC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = u
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = dm
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 24
	goto P
fn:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	fP = pe
	goto fo
fp:
	pg = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if pg != 0 {
		goto fB
	}
	fQ = dk
fC:
	fR = u + 60
	pj = *(*int32)(unsafe.Add(a, uint32(fR)))
	dl = base.B2i32(pj <= 0)
	fS = fQ
	dm = fR
	goto fq
fB:
	ph = *(*int32)(unsafe.Add(a, uint32(u+16)))
	pi = *(*int32)(unsafe.Add(a, uint32(u+24)))
	m.StepsLeft = b - 1
	Fn4506(m, ph)
	a = m.M
	b = m.StepsLeft
	fQ = pi
	goto fC
fr:
	if dl != 0 {
		goto O
	}
	fT = 16
	fU = 0
	bL = u + 48
	goto fs
fu:
	pm = *(*int32)(unsafe.Add(a, uint32(bL)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+aU-16)))
	do = pn
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn8232(m, do)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		goto fA
	}
	goto fx
fy:
	pr = *(*int32)(unsafe.Add(a, uint32(bL)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr+aU-12)))
	m.StepsLeft = b - 1
	Fn4506(m, ps)
	a = m.M
	b = m.StepsLeft
	dp = dn + 1
	fX = *(*int32)(unsafe.Add(a, uint32(dm)))
	pt = base.B2i32(dp < fX)
	if dp < fX {
		aU = aU + 24
		dn = dp
		fV = pt
		goto ft
	}
	goto O
fz:
	pv = *(*int32)(unsafe.Add(a, uint32(u+32)))
	m.StepsLeft = b - 1
	Fn4506(m, pv)
	a = m.M
	b = m.StepsLeft
	pw = *(*int32)(unsafe.Add(a, uint32(u+48)))
	m.StepsLeft = b - 1
	Fn4506(m, pw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, u)
	a = m.M
	b = m.StepsLeft
	goto P
fj:
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	goto fk
a8:
	*(*int32)(unsafe.Add(a, uint32(p+112))) = 0
	m.G0 = c + 80
	goto a9
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, dH, dI, dJ, dK, dL, w, dM, dN, dO, dP, dQ, dR, dS, dT, e int32
	var B, aH, q, bO, bP, bQ, bR, dU, dV, dW, dX, dY, dZ, d0, f, d1 int32
	var d2, C, aa, g, x, v, r, d3, bS, bT, d4, d5, ab, d6, d7, d8 int32
	var bU, d9, bV, d, ea, eb, T, bW, ec, ed, ee, y, ef, ac, eg, ad int32
	var bX, U, ae, eh, bY, ei, ej, aI, ek, bZ, el, b0, em, V, b1, en int32
	var b2, b3, D, aJ, aK, eo, aL, E, ep, b4, b5, aM, b6, b7, b8, b9 int32
	var af, F, W, G, eq, er, ag, es, et, eu, ah, ev, ew, ex, z, ey int32
	var aN, aO, ez, ai, aj, ak, eA, aP, eB, eC, eD, eE, eF, ca, eG, eH int32
	var al, cb, eI, eJ, eK, eL, eM, eN, eO, cc, eP, cd, H, ce, eQ, eR int32
	var eS, cf, eT, eU, aQ, eV, cg, eW, eX, eY, eZ, e0, e1, e2, ch, e3 int32
	var e4, e5, ci, e6, cj, e7, e8, am, e9, ck, fa, fb, fc, fd, fe, cl int32
	var ff, fg, I, cm, fh, fi, fj, fk, fl, fm, fn, cn, fo, fp, aR, fq int32
	var fr, aS, fs, co, cp, ft, fu, cq, cr, fv, fw, fx, fy, fz, fA, fB int32
	var cs, fC, fD, fE, ct, fF, aT, fG, an, ao, s, ap, fH, fI, fJ, c int32
	var fK, aU, cu, fL, cv, fM, cw, cx, aq, ar, as, fN, cy, fO, J, fP int32
	var fQ, fR, fS, fT, K, fU, fV, fW, fX, fY, fZ, t, cz, aV, cA, cB int32
	var cC, f0, f1, f2, f3, f4, f5, f6, cD, f7, f8, f9, ga, cE, cF, gb int32
	var aW, cG, aX, gc, cH, cI, at, X, aY, cJ, gd, ge, gf, aZ, gg, cK int32
	var gh, gi, gj, gk, a0, cL, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var L, gw, gx, gy, gz, gA, gB, cM, cN, cO, cP, cQ, au, N, O, gC int32
	var cR, gD, P, gE, gF, gG, gH, gI, Q, gJ, gK, gL, gM, gN, gO, u int32
	var cS, a1, cT, cU, cV, gP, gQ, gR, gS, gT, gU, gV, cW, gW, gX, gY int32
	var gZ, cX, cY, g0, a2, cZ, a3, g1, c0, c1, av, Y, a4, c2, g2, g3 int32
	var g4, a5, g5, c3, g6, g7, g8, g9, a6, c4, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, R, hk, hl, hm, hn, ho, hp, hq, aw, hr, a7, hs int32
	var ht, hu, hv, hw, a8, hx, hy, hz, ax, c5, c6, hA, hB, hC, hD, hE int32
	var hF, hG, c7, hH, hI, a9, ba, Z, hJ, c8, hK, hL, bb, hM, c9, hN int32
	var hO, bc, da, hP, hQ, hR, hS, hT, hU, bd, hV, hW, hX, db, hY, be int32
	var hZ, dc, h0, dd, de, df, dg, dh, di, dj, dk, bf, dl, dm, ay, dn int32
	var az, bg, bh, h1, do, h2, h3, h4, dp, dq, h5, bi, bj, bk, bl, bm int32
	var bn, h6, h7, aA, h8, h9, ia, dr, bo, bp, bq, br, bs, bt, ib, ic int32
	var aB, id, ds, ie, ig, ih, ii, ij, dt, ik, il, aC, bu, im, in, io int32
	var ip, iq, ir, is, bv, it, du, iu, iv, bw, iw, dv, ix, iy, dw, dx int32
	var iz, iA, iB, iC, iD, iE, dy, iF, iG, iH, iI, iJ, bx, by, aD, bz int32
	var bA, bB, bC, iK, iL, iM, iN, dz, dA, bD, bE, bF, bG, bH, iO, iP int32
	var aE, aF, iQ, iR, iS, iT, iU, iV, bI, iW, iX, iY, aG, bJ, bK, iZ int32
	var i0, i1, i2, i3, i4, i5, i6, dB, dC, i7, i8, dD, i9, ja, jb, jc int32
	var jd, je, jf, bL, jg, jh, ji, dE, jj, bM, jk, jl, jm, jn, jo, jp int32
	var jq, jr, bN, js, jt, ju, jv, jw, jx, jy, jz, dF, jA, jB, jC, jD int32
	var jE, jF, jG, dG, jH, jI, jJ, jK, jL, jM, jN, h, i, j, k, l int32
	var n, o, p, jO, jP, jQ, jR, jS, jT, A, jU, jV, jW int32
	var jX, jY, jZ int64
	_ = em
	S = 0
	dH = m.G1
	if dH == 2 {
		goto q
	}
	e = l0
	B = l1
	aH = l2
	q = l3
	bO = S
	bP = S
	bQ = S
	bR = S
r:
	dU = m.G1
	if dU == 2 {
		goto s
	}
	f = S
t:
	d1 = m.G1
	if d1 == 0 {
		goto u
	}
	aa = aH
	g = bO
	x = bP
	v = bQ
	r = bR
v:
	d3 = m.G1
	bS = 0
	if base.B2i32(d3 == bS)|base.B2i32(f == bS) != 0 {
		goto w
	}
x:
	d5 = m.G1
	if d5 != 0 {
		goto y
	}
	ab = base.B2i32(B&1 == 0)
z:
	d6 = m.G1
	if ab|d6 != 0 {
		goto A
	}
	d = B >> 1
B:
	ea = m.G1
	eb = m.G1
	if eb != 0 {
		goto C
	}
	T = 0
D:
	if T != 0 {
		goto E
	}
	bW = 1
F:
	if bW != 0 {
		goto G
	}
	bi = T
	bj = d
	bk = q
	bl = x
	bm = v
	bn = r
H:
	h6 = m.G1
	if h6 == 0 {
		goto I
	}
	aA = e
J:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 13) != 0 {
		goto K
	}
L:
	ia = m.G1
	if ia == 0 {
		goto M
	}
	dr = aA
	bo = bi
	bp = bj
	bq = bk
	br = bl
	bs = bm
	bt = bn
N:
	ib = m.G1
	if ib == 0 {
		goto O
	}
	aB = dr
P:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(f == 14) != 0 {
		goto Q
	}
R:
	iJ = m.G1
	if iJ == 0 {
		goto S
	}
	bx = aB
	by = bo
	aD = bp
	bz = bq
	bA = br
	bB = bs
	bC = bt
T:
	iK = m.G1
	if iK == 0 {
		goto U
	}
V:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(f == 15) != 0 {
		goto W
	}
X:
	iN = m.G1
	if iN == 0 {
		goto Y
	}
	dz = bx
	dA = by
	bD = aD
	bE = bz
	bF = bA
	bG = bB
	bH = bC
Z:
	iO = m.G1
	if iO == 0 {
		goto aa
	}
	aE = dz
	aF = dA
ab:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 16) != 0 {
		goto ac
	}
	bM = aE
ad:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(f == 17) != 0 {
		goto ae
	}
af:
	jN = m.G1
	if jN == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 32
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	dN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = dM
	B = dT
	aH = dN
	q = dO
	bO = dP
	bP = dQ
	bQ = dR
	bR = dS
	goto r
a:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = p
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = o
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 32
	m.StepsLeft = b
	return 0
s:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	f = d0
	goto t
u:
	d2 = m.G0
	C = d2 - 48
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = aH
	aa = C + 44
	g = C
	x = C + 40
	v = C + 36
	r = C + 20
	goto v
w:
	bT = 0
	m.StepsLeft = b - 1
	Fn4958(m, aa, bT, q, x, v, r)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		h = e
		i = B
		j = aa
		k = q
		l = x
		n = v
		o = r
		p = bT
		goto a
	}
	goto x
y:
	ab = aa
	goto z
A:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 1) != 0 {
		goto ah
	}
	bV = ab
ai:
	d = bV
	goto B
ah:
	m.StepsLeft = b - 1
	d8 = Fn5792(m, B)
	a = m.M
	b = m.StepsLeft
	bU = 1
	d9 = m.G1
	if d9 == bU {
		h = e
		i = B
		j = ab
		k = q
		l = x
		n = v
		o = r
		p = bU
		goto a
	}
	bV = d8
	goto ai
C:
	T = B
	goto D
E:
	bW = ea
	goto F
G:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 2) != 0 {
		goto aj
	}
	y = T
ak:
	ef = m.G1
	if ef == 0 {
		goto al
	}
	ac = x
am:
	eg = m.G1
	if eg == 0 {
		goto an
	}
	U = ac
	ae = v
ao:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 3) != 0 {
		goto ap
	}
	aI = y
aq:
	ek = m.G1
	if ek == 0 {
		goto ar
	}
	b2 = aI
	b3 = U
as:
	D = b2
	aJ = b3
	aK = ae
d:
	eo = m.G1
	if eo == 0 {
		goto at
	}
	af = D
	F = aJ
	W = aK
	G = r
au:
	eq = m.G1
	if eq == 0 {
		goto av
	}
	ag = af
aw:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 4) != 0 {
		goto ax
	}
	ah = ag
ay:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
	z = q
aA:
	ey = m.G1
	if ey == 0 {
		goto aB
	}
	ai = ah
	aj = F
	ak = W
aC:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 6) != 0 {
		goto aD
	}
	cj = ai
aE:
	e7 = m.G1
	if e7 == 0 {
		goto aF
	}
	am = cj
aG:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 7) != 0 {
		goto aH
	}
	aT = am
aI:
	fG = m.G1
	if fG == 0 {
		goto aJ
	}
aK:
	an = aT
	ao = z
	s = aj
	ap = ak
e:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 8) != 0 {
		goto aL
	}
	c = an
aM:
	fK = m.G1
	if fK == 0 {
		goto aN
	}
	aq = ao
	ar = ap
	as = G
aO:
	fN = m.G1
	if as != 0 {
		goto aP
	}
	cy = 1
aQ:
	if cy != 0 {
		goto aR
	}
aS:
	gB = m.G1
	if gB == 0 {
		goto aT
	}
	au = aq
	N = ar
	O = as
aU:
	gC = m.G1
	if O != 0 {
		goto aV
	}
	cR = 1
aW:
	if cR != 0 {
		goto aX
	}
aY:
	hp = m.G1
	if hp == 0 {
		goto aZ
	}
	aw = au
a0:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(f == 11) != 0 {
		goto a1
	}
	be = aw
a2:
	hZ = m.G1
	if hZ == 0 {
		goto a3
	}
	az = d
	bg = be
	bh = N
a4:
	h1 = m.G1
	if az != 0 {
		goto a5
	}
	do = 1
a6:
	if do != 0 {
		goto a7
	}
	dq = c
a8:
	h5 = m.G1
	if h5 == 0 {
		goto a9
	}
	bi = dq
	bj = az
	bk = bg
	bl = s
	bm = bh
	bn = O
	goto H
aj:
	m.StepsLeft = b - 1
	ed = Fn9574(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		h = e
		i = T
		j = d
		k = q
		l = x
		n = v
		o = r
		p = 2
		goto a
	}
	y = ed
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	if y == -1 {
		dr = e
		bo = y
		bp = d
		bq = q
		br = x
		bs = v
		bt = r
		goto N
	}
	ac = base.B2i32(d < 0)
	goto am
an:
	if ac != 0 {
		D = y
		aJ = ac
		aK = v
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	bX = base.B2i32(uint32(d) <= uint32(ad))
	if uint32(d) <= uint32(ad) {
		D = y
		aJ = ad
		aK = bX
		goto d
	}
	U = ad
	ae = bX
	goto ao
ap:
	bY = 3
	m.StepsLeft = b - 1
	ei = Fn9574(m, d, bY, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		h = e
		i = y
		j = d
		k = q
		l = U
		n = ae
		o = r
		p = bY
		goto a
	}
	aI = ei
	goto aq
ar:
	if aI == -1 {
		goto ba
	}
bb:
	b0 = U
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 18695352
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	if b0 == V {
		goto bd
	}
	b1 = V
be:
	*(*int32)(unsafe.Add(a, _consts[54])) = b1
	if uint32(V) < uint32(d) {
		b0 = V
		goto bc
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b2 = en
	b3 = V
	goto as
ba:
	bZ = *(*int32)(unsafe.Add(a, _consts[38]))
	el = base.B2i32(bZ == 8)
	if bZ == 8 {
		bx = e
		by = el
		aD = d
		bz = q
		bA = U
		bB = ae
		bC = r
		goto T
	}
	goto bb
bd:
	b1 = d
	goto be
at:
	aL = D & 503316480
	if aL != 335544320 {
		goto bf
	}
	E = 3
b:
	ep = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if ep == 2 {
		goto bg
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b6 = aM & (E ^ 3)
	if b6 != 0 {
		dz = e
		dA = b6
		bD = d
		bE = q
		bF = aM
		bG = E
		bH = r
		goto Z
	}
	b7 = aM
	b8 = r
bh:
	b9 = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b9
	af = base.B2i32(q == b9)
	F = b7
	W = E
	G = b8
	goto au
bf:
	if aL == 268435456 {
		E = 2
		goto b
	}
	if aL != 67108864 {
		E = 0
		goto b
	}
	E = 1
	goto b
bg:
	b4 = int32(uint32(D) >> 4)
	b5 = b4&2048 | D<<6&64
	b7 = E | (b5 | int32(uint32(D)>>5)&128 | b4&1024)
	b8 = b5
	goto bh
av:
	if af != 0 {
		an = af
		ao = q
		s = F
		ap = W
		goto e
	}
	er = *(*int32)(unsafe.Add(a, _consts[55]))
	ag = er
	goto aw
ax:
	m.StepsLeft = b - 1
	et = Fn4652(m, q, ag)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		h = e
		i = ag
		j = d
		k = q
		l = F
		n = W
		o = G
		p = 4
		goto a
	}
	ah = et
	goto ay
az:
	m.StepsLeft = b - 1
	ew = Fn4652(m, q, 971022)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		h = e
		i = ah
		j = d
		k = q
		l = F
		n = W
		o = G
		p = 5
		goto a
	}
	z = ew
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	aN = F | 65536
	if ah != 0 {
		goto bi
	}
	aO = aN
bj:
	ez = base.B2i32(z == 2)
	if z == 2 {
		an = ez
		ao = z
		s = aO
		ap = aN
		goto e
	}
	ai = g + 16
	aj = aO
	ak = aN
	goto aC
bi:
	aO = F
	goto bj
aD:
	aP = 0
	eB = m.G1
	if eB == 2 {
		goto bk
	}
	al = ai
	cb = aP
bl:
	eI = m.G1
	if eI == 2 {
		goto bm
	}
	cc = aP
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	H = cb
	ce = aP
bp:
	eQ = m.G1
	if eQ == 0 {
		goto bq
	}
br:
	eS = m.G1
	cf = 0
	if base.B2i32(eS == cf)|base.B2i32(cc == cf) != 0 {
		goto bs
	}
	aQ = H
bt:
	eV = m.G1
	if eV == 0 {
		goto bu
	}
bv:
	cg = aQ
bw:
	eW = m.G1
	if eW == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e6 = m.G1
	if e6 == 1 {
		h = e
		i = ai
		j = d
		k = z
		l = aj
		n = ak
		o = G
		p = 6
		goto a
	}
	cj = ci
	goto aE
bk:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(ca)))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	al = eG
	cb = eH
	goto bl
by:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = al
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = H
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	ci = 0
	goto f
bm:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	cc = eO
	goto bn
bo:
	cd = *(*int32)(unsafe.Add(a, uint32(al)))
	H = cd
	ce = base.B2i32(cd == 0)
	goto bp
bq:
	if ce != 0 {
		goto g
	}
	if H&3 != 0 {
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	if eR&31 == 5 {
		cg = H
		goto bw
	}
g:
	goto br
bs:
	m.StepsLeft = b - 1
	eT = Fn5985(m, H, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto by
	}
	aQ = eT
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ
	goto bv
bx:
	ci = cg
	goto f
aF:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = e8
	goto aG
aH:
	ck = 0
	fa = m.G1
	if fa == 2 {
		goto bz
	}
	I = am
	cm = ck
bA:
	fh = m.G1
	if fh == 2 {
		goto bB
	}
	cn = ck
bC:
	fo = m.G1
	if fo == 0 {
		goto bD
	}
	aR = cm
bE:
	fq = m.G1
	if fq == 0 {
		goto bF
	}
	aS = aR
bG:
	fs = m.G1
	co = 0
	if base.B2i32(fs == co)|base.B2i32(cn == co) != 0 {
		goto bH
	}
	cq = I
bI:
	cr = cq
bJ:
	fv = m.G1
	if fv == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fF = m.G1
	if fF == 1 {
		h = e
		i = am
		j = d
		k = z
		l = aj
		n = ak
		o = G
		p = 7
		goto a
	}
	aT = ct
	goto aI
bz:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cl)))
	fg = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	I = ff
	cm = fg
	goto bA
bL:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = I
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aS
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 8
	ct = 0
	goto h
bB:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cn = fn
	goto bC
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = base.B2i32(fp&18432 == 2048)
	goto bE
bF:
	if aR != 0 {
		cr = I
		goto bJ
	}
	m.StepsLeft = b - 1
	fr = Fn5948(m, I)
	a = m.M
	b = m.StepsLeft
	aS = fr
	goto bG
bH:
	cp = 1
	m.StepsLeft = b - 1
	ft = Fn7422(m, aS, I, cp)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cp {
		goto bL
	}
	cq = ft
	goto bI
bK:
	ct = cr
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aT
	goto aK
aL:
	m.StepsLeft = b - 1
	fI = Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = e
		i = an
		j = d
		k = ao
		l = s
		n = ap
		o = G
		p = 8
		goto a
	}
	c = fI
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	jX = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c+68))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(c+76))) = jY
	*(*int32)(unsafe.Add(a, uint32(c+12))) = s
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	aU = c + 132
	*(*int32)(unsafe.Add(a, uint32(c+136))) = aU
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(c+140))) = cu
	fL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = fL
	cv = 2
	*(*int32)(unsafe.Add(a, uint32(c+144))) = cv
	*(*int32)(unsafe.Add(a, uint32(c+128))) = cv
	fM = *(*int32)(unsafe.Add(a, _consts[41]))
	jZ = *(*int64)(unsafe.Add(a, uint32(fM+192)))
	*(*int64)(unsafe.Add(a, uint32(c+152))) = jZ
	*(*int32)(unsafe.Add(a, uint32(aU))) = aU
	cw = c + 84
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = cw
	ar = cx
	as = base.B2i32(cx == cu)
	goto aO
aP:
	cy = fN
	goto aQ
aR:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 9) != 0 {
		goto bM
	}
bN:
	gA = m.G1
	if gA == 0 {
		goto bO
	}
bP:
	goto aS
bM:
	J = 0
	fP = m.G1
	if fP == 2 {
		goto bQ
	}
	t = ar
	cz = J
	aV = J
	cA = J
	cB = J
	cC = J
bR:
	f0 = m.G1
	if f0 == 2 {
		goto bS
	}
	cD = J
bT:
	f7 = m.G1
	if f7 == 0 {
		goto bU
	}
	aW = cz
	cG = aV
	aX = cC
bV:
	gc = m.G1
	if gc == 0 {
		goto bW
	}
	cH = aW
	cI = cG
	at = cB
bX:
	X = cH
	aY = cI
	cJ = cA
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	if gd == 0 {
		goto bZ
	}
	aZ = cJ
b0:
	gg = m.G1
	cK = 0
	if base.B2i32(gg == cK)|base.B2i32(cD == cK) != 0 {
		goto b1
	}
b2:
	gi = m.G1
	if gi == 0 {
		goto b3
	}
i:
	gm = m.G1
	if gm == 0 {
		goto b4
	}
j:
	gz = m.G1
	if gz == 1 {
		h = e
		i = c
		j = d
		k = aq
		l = s
		n = ar
		o = as
		p = 9
		goto a
	}
	goto bN
bQ:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 24
	fT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(K)))
	fV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	t = fU
	cz = fZ
	aV = fV
	cA = fW
	cB = fX
	cC = fY
	goto bR
b5:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = 0
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aX
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 24
	goto j
bS:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cD = f6
	goto bT
bU:
	f8 = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if f8 != 0 {
		goto b6
	}
	cE = aV
b7:
	cF = t + 60
	gb = *(*int32)(unsafe.Add(a, uint32(cF)))
	aW = base.B2i32(gb <= 0)
	cG = cE
	aX = cF
	goto bV
b6:
	f9 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ga = *(*int32)(unsafe.Add(a, uint32(t+24)))
	m.StepsLeft = b - 1
	Fn4506(m, f9)
	a = m.M
	b = m.StepsLeft
	cE = ga
	goto b7
bW:
	if aW != 0 {
		goto i
	}
	cH = 16
	cI = 0
	at = t + 48
	goto bX
bZ:
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge+X-16)))
	aZ = gf
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn8232(m, aZ)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto b5
	}
	goto b2
b3:
	gj = *(*int32)(unsafe.Add(a, uint32(at)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+X-12)))
	m.StepsLeft = b - 1
	Fn4506(m, gk)
	a = m.M
	b = m.StepsLeft
	a0 = aY + 1
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	gl = base.B2i32(a0 < cL)
	if a0 < cL {
		X = X + 24
		aY = a0
		cJ = gl
		goto bY
	}
	goto i
b4:
	gn = *(*int32)(unsafe.Add(a, uint32(t+32)))
	m.StepsLeft = b - 1
	Fn4506(m, gn)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(t+48)))
	m.StepsLeft = b - 1
	Fn4506(m, gp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, t)
	a = m.M
	b = m.StepsLeft
	goto j
bO:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto bP
aT:
	cM = c + 88
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN != 0 {
		goto b8
	}
b9:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = cO
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	cP = c + 104
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	au = cP
	N = cQ
	O = base.B2i32(cQ == cO)
	goto aU
b8:
	m.StepsLeft = b - 1
	Fn4506(m, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	goto b9
aV:
	cR = gC
	goto aW
aX:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 10) != 0 {
		goto ca
	}
cb:
	ho = m.G1
	if ho == 0 {
		goto cc
	}
cd:
	goto aY
ca:
	P = 0
	gE = m.G1
	if gE == 2 {
		goto ce
	}
	u = N
	cS = P
	a1 = P
	cT = P
	cU = P
	cV = P
cf:
	gP = m.G1
	if gP == 2 {
		goto cg
	}
	cW = P
ch:
	gW = m.G1
	if gW == 0 {
		goto ci
	}
	a2 = cS
	cZ = a1
	a3 = cV
cj:
	g1 = m.G1
	if g1 == 0 {
		goto ck
	}
	c0 = a2
	c1 = cZ
	av = cU
cl:
	Y = c0
	a4 = c1
	c2 = cT
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if g2 == 0 {
		goto cn
	}
	a5 = c2
co:
	g5 = m.G1
	c3 = 0
	if base.B2i32(g5 == c3)|base.B2i32(cW == c3) != 0 {
		goto cp
	}
cq:
	g7 = m.G1
	if g7 == 0 {
		goto cr
	}
k:
	hb = m.G1
	if hb == 0 {
		goto cs
	}
l:
	hn = m.G1
	if hn == 1 {
		h = e
		i = c
		j = d
		k = au
		l = s
		n = N
		o = O
		p = 10
		goto a
	}
	goto cb
ce:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 24
	gI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	u = gJ
	cS = gO
	a1 = gK
	cT = gL
	cU = gM
	cV = gN
	goto cf
ct:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(R))) = u
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = a3
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 24
	goto l
cg:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cW = gV
	goto ch
ci:
	gX = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if gX != 0 {
		goto cu
	}
	cX = a1
cv:
	cY = u + 60
	g0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	a2 = base.B2i32(g0 <= 0)
	cZ = cX
	a3 = cY
	goto cj
cu:
	gY = *(*int32)(unsafe.Add(a, uint32(u+16)))
	gZ = *(*int32)(unsafe.Add(a, uint32(u+24)))
	m.StepsLeft = b - 1
	Fn4506(m, gY)
	a = m.M
	b = m.StepsLeft
	cX = gZ
	goto cv
ck:
	if a2 != 0 {
		goto k
	}
	c0 = 16
	c1 = 0
	av = u + 48
	goto cl
cn:
	g3 = *(*int32)(unsafe.Add(a, uint32(av)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+Y-16)))
	a5 = g4
	goto co
cp:
	m.StepsLeft = b - 1
	Fn8232(m, a5)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto ct
	}
	goto cq
cr:
	g8 = *(*int32)(unsafe.Add(a, uint32(av)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+Y-12)))
	m.StepsLeft = b - 1
	Fn4506(m, g9)
	a = m.M
	b = m.StepsLeft
	a6 = a4 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ha = base.B2i32(a6 < c4)
	if a6 < c4 {
		Y = Y + 24
		a4 = a6
		c2 = ha
		goto cm
	}
	goto k
cs:
	hc = *(*int32)(unsafe.Add(a, uint32(u+32)))
	m.StepsLeft = b - 1
	Fn4506(m, hc)
	a = m.M
	b = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(u+48)))
	m.StepsLeft = b - 1
	Fn4506(m, hd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, u)
	a = m.M
	b = m.StepsLeft
	goto l
cc:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	goto cd
aZ:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = hq
	goto a0
a1:
	a7 = 0
	hs = m.G1
	if hs == 2 {
		goto cw
	}
	ax = aw
	c5 = a7
	c6 = a7
cx:
	hA = m.G1
	if hA == 2 {
		goto cy
	}
	c7 = a7
cz:
	hH = m.G1
	if hH == 0 {
		goto cA
	}
	ba = c5
	Z = c6
cB:
	hJ = m.G1
	c8 = 0
	if base.B2i32(hJ == c8)|base.B2i32(c7 == c8) != 0 {
		goto cC
	}
	bb = ax
cD:
	hM = m.G1
	if hM == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hY = m.G1
	if hY == 1 {
		h = e
		i = c
		j = d
		k = aw
		l = s
		n = N
		o = O
		p = 11
		goto a
	}
	be = db
	goto a2
cw:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 12
	hw = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(a8)))
	hy = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ax = hx
	c5 = hz
	c6 = hy
	goto cx
cF:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ax
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	db = 0
	goto m
cy:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	c7 = hG
	goto cz
cA:
	hI = m.G0
	a9 = hI - 32
	m.G0 = a9
	ba = a9 + 8
	Z = a9
	goto cB
cC:
	m.StepsLeft = b - 1
	hK = Fn9598(m, ax, ba)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto cF
	}
	bb = hK
	goto cD
cE:
	if bb != 0 {
		bc = bb
		goto c
	}
	c9 = 59
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if hN != 2 {
		bc = c9
		goto c
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if hO&36 != 0 {
		bc = c9
		goto c
	}
	da = 1
cG:
	m.G0 = Z + 32
	db = da
	goto m
c:
	*(*int32)(unsafe.Add(a, _consts[38])) = bc
	da = 0
	goto cG
a3:
	if be != 0 {
		goto cH
	}
	de = N
cI:
	df = *(*int32)(unsafe.Add(a, _consts[56]))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+56))
	if dg < 0 {
		goto cJ
	}
	dh = dg
cK:
	if dh == d {
		ay = df
		goto n
	}
	di = *(*int32)(unsafe.Add(a, _consts[57]))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+56))
	if dj < 0 {
		goto cL
	}
	dk = dj
cM:
	if dk == d {
		ay = di
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, _consts[58]))
	dl = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if dl < 0 {
		goto cN
	}
	dm = dl
cO:
	if dm != d {
		dn = bf
		goto cP
	}
	ay = bf
n:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ay
	dn = ay
cP:
	az = base.B2i32(s&1048576 == 0)
	bg = dn
	bh = de
	goto a4
cH:
	dc = c + 12
	h0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = h0 | 48
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	de = dd
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	dh = -1
	goto cK
cL:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	dk = -1
	goto cM
cN:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	dm = -1
	goto cO
a5:
	do = h1
	goto a6
a7:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 12) != 0 {
		goto cQ
	}
	dp = c
cR:
	dq = dp
	goto a8
cQ:
	m.StepsLeft = b - 1
	h3 = Fn5165(m, c)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		h = e
		i = c
		j = az
		k = bg
		l = s
		n = bh
		o = O
		p = 12
		goto a
	}
	dp = h3
	goto cR
a9:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
I:
	h7 = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = h7
	goto J
K:
	m.StepsLeft = b - 1
	Fn3887(m, aA, 16794638, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		h = aA
		i = bi
		j = bj
		k = bk
		l = bl
		n = bm
		o = bn
		p = 13
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ic = *(*int32)(unsafe.Add(a, _consts[38]))
	aB = ic
	goto P
Q:
	ds = 0
	ie = m.G1
	if ie == 2 {
		goto cS
	}
	aC = aB
	bu = ds
cT:
	im = m.G1
	if im == 2 {
		goto cU
	}
	bv = ds
cV:
	it = m.G1
	du = 0
	if base.B2i32(it == du)|base.B2i32(bv == du) != 0 {
		goto cW
	}
	bw = aC
cX:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(bv == 1) != 0 {
		goto cY
	}
cZ:
	iy = m.G1
	if iy == 0 {
		goto c0
	}
c1:
	iI = m.G1
	if iI == 1 {
		h = aB
		i = bo
		j = bp
		k = bq
		l = br
		n = bs
		o = bt
		p = 14
		goto a
	}
	goto R
cS:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 8
	ij = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(dt)))
	il = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	aC = ik
	bu = il
	goto cT
o:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = dx
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dw
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = bu
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 8
	goto c1
cU:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bv = is
	goto cV
cW:
	m.StepsLeft = b - 1
	iu = Fn3986(m, aC, bu)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		dw = aC
		dx = 0
		goto o
	}
	bw = iu
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4016(m, bw)
	a = m.M
	b = m.StepsLeft
	dv = 1
	ix = m.G1
	if ix == dv {
		dw = bw
		dx = dv
		goto o
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	goto V
W:
	m.StepsLeft = b - 1
	Fn3907(m, 16951662, g)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		h = bx
		i = by
		j = aD
		k = bz
		l = bA
		n = bB
		o = bC
		p = 15
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	iP = *(*int32)(unsafe.Add(a, _consts[59]))
	aE = g + 16
	aF = iP
	goto ab
ac:
	iR = m.G1
	if iR == 2 {
		goto c2
	}
	aG = 1
	bJ = aE
	bK = aF
c3:
	iZ = m.G1
	i0 = m.G1
	if i0 == 2 {
		goto c4
	}
	dB = 0
c5:
	if base.B2i32(iZ == 0)|base.B2i32(dB == 0) != 0 {
		goto c6
	}
	dD = aG
c7:
	i9 = m.G1
	if i9 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jj = m.G1
	if jj == 1 {
		h = aE
		i = aF
		j = bD
		k = bE
		l = bF
		n = bG
		o = bH
		p = 16
		goto a
	}
	bM = dE
	goto ad
c2:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 12
	iV = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(bI)))
	iX = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	aG = iW
	bJ = iX
	bK = iY
	goto c3
c9:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = dC
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aG
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bK
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	dE = 0
	goto p
c4:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	dB = i6
	goto c5
c6:
	dC = 0
	m.StepsLeft = b - 1
	i7 = Fn5977(m, aG, bJ, bK, dC)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		goto c9
	}
	dD = i7
	goto c7
c8:
	dE = dD
	goto p
ae:
	jl = m.G1
	if jl == 2 {
		goto da
	}
	bN = bM
db:
	js = m.G1
	jt = m.G1
	if jt == 2 {
		goto dc
	}
	dF = 0
dd:
	if base.B2i32(js == 0)|base.B2i32(dF == 0) != 0 {
		goto de
	}
df:
	jB = m.G1
	if jB == 0 {
		goto dg
	}
dh:
	jM = m.G1
	if jM == 1 {
		h = bM
		i = aF
		j = bD
		k = bE
		l = bF
		n = bG
		o = bH
		p = 17
		goto a
	}
	goto af
da:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	bN = jr
	goto db
di:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	dG = 4
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + dG
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = bN
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + dG
	goto dh
dc:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dF = jz
	goto dd
de:
	m.StepsLeft = b - 1
	Fn4028(m, bN, 6, 10)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto di
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5229(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cK, cL, cM, cN, cO, y, cP, cQ, cR, cS, cT, cU, cV, p, d int32
	var bQ, I, J, bR, K, cW, cX, cY, cZ, c0, c1, c2, f, c3, c4, bS int32
	var E, e, c5, c6, bT, bU, aN, am, s, c7, L, bV, aO, aP, aQ, c8 int32
	var bW, c9, da, bX, z, db, bY, dc, aR, dd, c, v, de, r, df, bZ int32
	var b0, an, aS, ao, t, dg, ap, aT, aU, dh, b1, di, dj, b2, dk, b3 int32
	var dl, b4, aq, N, w, dm, dn, do, ar, dp, dq, as, F, dr, b5, q int32
	var b6, b7, x, ds, at, A, dt, du, dv, au, dw, av, dx, dy, aV, u int32
	var dz, dA, b8, O, dB, dC, dD, B, dE, P, dF, b9, ca, dG, dH, cb int32
	var Q, aW, aw, ax, aX, cc, dI, cd, ay, R, S, dJ, dK, dL, az, T int32
	var aY, aZ, a0, U, ce, V, W, aA, cf, dM, cg, ch, dN, dO, aB, aC int32
	var aD, aE, ci, cj, ck, cl, cm, cn, X, Y, Z, aa, ab, dP, G, ac int32
	var ad, ae, af, ag, dQ, dR, dS, co, a1, a2, a3, a4, a5, dT, dU, aF int32
	var dV, dW, dX, H, ah, ai, aj, ak, al, dY, dZ, d0, cp, a6, a7, a8 int32
	var a9, ba, bb, bc, d1, d2, aG, d3, d4, d5, cq, bd, be, bf, bg, bh int32
	var bi, bj, d6, d7, aH, d8, d9, ea, cr, bk, bl, bm, bn, bo, bp, bq int32
	var eb, ec, aI, ed, ee, ef, cs, br, bs, bt, bu, bv, bw, bx, eg, eh int32
	var aJ, ei, ej, ek, ct, by, bz, bA, bB, bC, bD, bE, el, em, aK, en int32
	var eo, ep, cu, bF, bG, bH, bI, bJ, bK, bL, eq, er, aL, es, et, eu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, ev, ew, bM, ex, ey, ez, eA, eB int32
	var eC, cD, eD, eE, aM, bN, eF, eG, eH, eI, eJ, eK, eL, bO, eM, cE int32
	var eN, eO, bP, eP, cF, eQ, eR, cG, cH, eS, eT, eU, eV, eW, eX, cI int32
	var eY, eZ, e0, e1, e2, g, h, i, j, k, l, n, o, e3, e4, e5 int32
	var e6, e7, e8, C, e9, fa, fb int32
	var cJ, fc, fd int64
	D = 0
	cK = m.G1
	if cK == 2 {
		goto i
	}
	p = l0
	d = l1
	bQ = D
	I = D
	J = D
	bR = D
	K = D
j:
	cW = m.G1
	if cW == 2 {
		goto k
	}
	f = D
l:
	c3 = m.G1
	if c3 == 0 {
		goto m
	}
	E = bQ
	e = bR
n:
	c5 = m.G1
	if c5 == 0 {
		goto o
	}
	aN = E
	am = I
	s = J
p:
	c7 = m.G1
	if c7 == 0 {
		goto q
	}
	aP = aN
	aQ = K
r:
	c8 = m.G1
	bW = 0
	if base.B2i32(c8 == bW)|base.B2i32(f == bW) != 0 {
		goto s
	}
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	bX = aP
	z = aQ
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	c = bX
	v = am
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	an = p
	aS = v
	ao = s
	t = z
z:
	dg = m.G1
	if dg == 0 {
		goto A
	}
	aU = aS
B:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	b2 = aU
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	aq = an
	N = b2
	w = ao
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ar = aq
J:
	dp = m.G1
	if dp == 0 {
		goto K
	}
	q = ar
	b6 = N
	b7 = w
	x = t
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	at = b6
	A = b7
N:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	au = at
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	aV = au
	u = A
R:
	dz = m.G1
	if dz == 0 {
		goto S
	}
	O = aV
T:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	dD = m.G1
	if dD == 0 {
		X = q
		Y = d
		Z = O
		aa = u
		ab = x
		goto b
	}
	B = O
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	ay = B
	R = u
	S = x
Y:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
aa:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
	cj = q
	ck = d
	cl = ay
	cm = R
	cn = S
ac:
	X = cj
	Y = ck
	Z = cl
	aa = cm
	ab = cn
b:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	G = X
	ac = Y
	ad = c
	ae = Z
	af = aa
	ag = ab
c:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	dS = m.G1
	if dS == 0 {
		goto ag
	}
	co = G
	a1 = ac
	a2 = ad
	a3 = ae
	a4 = af
	a5 = ag
ah:
	dT = m.G1
	if dT == 0 {
		goto ai
	}
	aF = co
aj:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	dX = m.G1
	if dX == 0 {
		goto am
	}
	H = aF
	ah = a1
	ai = a2
	aj = a3
	ak = a4
	al = a5
d:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	d0 = m.G1
	if d0 == 0 {
		goto ap
	}
	cp = H
	a6 = ah
	a7 = ai
	a8 = aj
	a9 = ak
	ba = e
	bb = f
	bc = al
aq:
	d1 = m.G1
	if d1 == 0 {
		goto ar
	}
	aG = cp
as:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(bb == 9) != 0 {
		goto at
	}
au:
	d5 = m.G1
	if d5 == 0 {
		goto av
	}
	cq = aG
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
aw:
	d6 = m.G1
	if d6 == 0 {
		goto ax
	}
	aH = cq
ay:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(bi == 10) != 0 {
		goto az
	}
aA:
	ea = m.G1
	if ea == 0 {
		goto aB
	}
	cr = aH
	bk = bd
	bl = be
	bm = bf
	bn = bg
	bo = bh
	bp = bi
	bq = bj
aC:
	eb = m.G1
	if eb == 0 {
		goto aD
	}
	aI = cr
aE:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(bp == 11) != 0 {
		goto aF
	}
aG:
	ef = m.G1
	if ef == 0 {
		goto aH
	}
	cs = aI
	br = bk
	bs = bl
	bt = bm
	bu = bn
	bv = bo
	bw = bp
	bx = bq
aI:
	eg = m.G1
	if eg == 0 {
		goto aJ
	}
	aJ = cs
aK:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(bw == 12) != 0 {
		goto aL
	}
aM:
	ek = m.G1
	if ek == 0 {
		goto aN
	}
	ct = aJ
	by = br
	bz = bs
	bA = bt
	bB = bu
	bC = bv
	bD = bw
	bE = bx
aO:
	el = m.G1
	if el == 0 {
		goto aP
	}
	aK = ct
aQ:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(bD == 13) != 0 {
		goto aR
	}
aS:
	ep = m.G1
	if ep == 0 {
		goto aT
	}
	cu = aK
	bF = by
	bG = bz
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
	bL = bE
aU:
	eq = m.G1
	if eq == 0 {
		goto aV
	}
	aL = cu
aW:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bK == 14) != 0 {
		goto aX
	}
aY:
	eu = m.G1
	if eu == 0 {
		goto aZ
	}
	cv = aL
	cw = bF
	cx = bG
	cy = bH
	cz = bI
	cA = bJ
	cB = bK
	cC = bL
a0:
	ev = m.G1
	if ev == 0 {
		goto a1
	}
	bM = cv
a2:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(cB == 15) != 0 {
		goto a3
	}
a4:
	e2 = m.G1
	if e2 == 0 {
		goto a5
	}
	m.StepsLeft = b
	return
i:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 28
	cO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = cP
	d = cV
	bQ = cQ
	I = cR
	J = cS
	bR = cT
	K = cU
	goto j
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = o
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 28
	m.StepsLeft = b
	return
k:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	f = c2
	goto l
m:
	c4 = m.G0
	bS = c4 - 32
	m.G0 = bS
	E = base.B2i32(p == 0)
	e = bS
	goto n
o:
	if E != 0 {
		G = p
		ac = d
		ad = E
		ae = I
		af = J
		ag = K
		goto c
	}
	if p&3 != 0 {
		G = p
		ac = d
		ad = E
		ae = I
		af = J
		ag = K
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6&31 != 12 {
		G = p
		ac = d
		ad = E
		ae = I
		af = J
		ag = K
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bU = bT & -2
	aN = bU
	am = bT
	s = bU
	goto p
q:
	L = aN
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.B2i32(L == 17960768)
	if L == 17960768 {
		bX = L
		z = bV
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aO != 0 {
		L = aO
		goto a6
	}
	aP = aO
	aQ = bV
	goto r
s:
	m.StepsLeft = b - 1
	Fn3913(m, s, 17960768)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = p
		h = d
		i = aP
		j = am
		k = s
		l = e
		n = aQ
		o = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bY = p + 20
	if am&1 == 0 {
		goto a7
	}
	aR = bY
a8:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aR+9))))
	c = aR
	v = base.B2i32(dd&2 == 0)
	goto x
a7:
	dc = *(*int32)(unsafe.Add(a, uint32(bY)))
	aR = dc
	goto a8
y:
	if v != 0 {
		q = p
		b6 = v
		b7 = s
		x = z
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if r == 2 {
		co = r
		a1 = d
		a2 = c
		a3 = v
		a4 = s
		a5 = z
		goto ah
	}
	if r == 0 {
		H = r
		ah = d
		ai = c
		aj = v
		ak = s
		al = z
		goto d
	}
	if r&3 != 0 {
		H = r
		ah = d
		ai = c
		aj = v
		ak = s
		al = z
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if df&31 != 12 {
		H = r
		ah = d
		ai = c
		aj = v
		ak = s
		al = z
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	b0 = bZ & -2
	an = r
	aS = b0
	ao = bZ
	t = b0
	goto z
A:
	ap = aS
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17960768 {
		b2 = ap
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aT != 0 {
		ap = aT
		goto a9
	}
	aU = aT
	goto B
C:
	m.StepsLeft = b - 1
	Fn3913(m, t, 17960768)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	di = m.G1
	if di == b1 {
		g = an
		h = d
		i = c
		j = aU
		k = ao
		l = e
		n = t
		o = b1
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b3 = an + 20
	if ao&1 == 0 {
		goto ba
	}
	b4 = b3
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	aq = b4
	N = e + 8
	w = e + 4
	goto H
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = dl
	goto bb
I:
	m.StepsLeft = b - 1
	dn = Fn5215(m, aq, N, w)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = aq
		h = d
		i = c
		j = N
		k = w
		l = e
		n = t
		o = 2
		goto a
	}
	ar = dn
	goto J
K:
	dq = base.B2i32(ar == 0)
	if ar == 0 {
		cp = dq
		a6 = d
		a7 = c
		a8 = N
		a9 = w
		ba = e
		bb = f
		bc = t
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(as) < uint32(F) {
		cq = as
		bd = d
		be = c
		bf = F
		bg = w
		bh = e
		bi = f
		bj = t
		goto aw
	}
	dr = base.B2i32(uint32(as-F) < uint32(d))
	if uint32(as-F) < uint32(d) {
		cr = dr
		bk = d
		bl = c
		bm = F
		bn = w
		bo = e
		bp = f
		bq = t
		goto aC
	}
	b5 = c + 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = d
	X = b5
	Y = d
	Z = F
	aa = w
	ab = t
	goto b
M:
	at = e + 8
	A = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	du = Fn5215(m, c, at, A)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = q
		h = d
		i = c
		j = at
		k = A
		l = e
		n = x
		o = 3
		goto a
	}
	au = du
	goto P
Q:
	if au == 0 {
		cs = q
		br = d
		bs = c
		bt = au
		bu = A
		bv = e
		bw = f
		bx = x
		goto aI
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av&1 != 0 {
		ct = q
		by = d
		bz = c
		bA = av
		bB = A
		bC = e
		bD = f
		bE = x
		goto aO
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dx != 0 {
		cu = q
		bF = d
		bG = c
		bH = av
		bI = A
		bJ = e
		bK = f
		bL = x
		goto aU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = av
	u = dy
	goto R
S:
	if u != 0 {
		B = aV
		goto W
	}
	dA = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(d) < uint32(dA) {
		goto bc
	}
	b8 = 4
bd:
	O = b8
	goto T
bc:
	b8 = 2
	goto bd
U:
	m.StepsLeft = b - 1
	Fn5208(m, q, c, 0, d, O, 2)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = q
		h = d
		i = c
		j = O
		k = u
		l = e
		n = x
		o = 4
		goto a
	}
	goto V
X:
	P = B & 2
	if d == 0 {
		goto be
	}
	if P != 0 {
		goto bf
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cJ
	dI = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(d) < uint32(dI) {
		goto bg
	}
	cd = 4
bh:
	ay = B&128 | cd
	R = cc
	S = e + 8
	goto Y
be:
	if P != 0 {
		goto bi
	}
	b9 = B
bj:
	if b9&4 != 0 {
		goto bk
	}
bl:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	cb = c + 8
	*(*int64)(unsafe.Add(a, uint32(cb))) = 8589934592
	X = cb
	Y = d
	Z = B
	aa = u
	ab = P
	goto b
bi:
	m.StepsLeft = b - 1
	Fn9752(m, u)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b9 = dF
	goto bj
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	dG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dH = *(*int32)(unsafe.Add(a, uint32(ca-8)))
	if dG != dH {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn9752(m, ca-24)
	a = m.M
	b = m.StepsLeft
bn:
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	goto bn
bf:
	m.StepsLeft = b - 1
	Q = Fn9754(m, u, d)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		cv = Q
		cw = d
		cx = c
		cy = B
		cz = u
		cA = e
		cB = f
		cC = P
		goto a0
	}
	aW = c + 4
	aw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(d) <= uint32(aw) {
		aX = P
		goto f
	}
	ax = d - aw
	if ax == 0 {
		aX = ax
		goto f
	}
	base.MemoryFill(m, Q+aw, int32(0), ax)
	aX = ax
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(aW))) = d
	X = Q
	Y = d
	Z = aW
	aa = aw
	ab = aX
	goto b
bg:
	cd = 2
	goto bh
Z:
	m.StepsLeft = b - 1
	Fn5208(m, q, S, 0, d, ay, 2)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = q
		h = d
		i = c
		j = ay
		k = R
		l = e
		n = S
		o = 5
		goto a
	}
	goto aa
ab:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		aB = d
		aC = az
		aD = R
		aE = S
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aY != 0 {
		goto bo
	}
	U = R
bp:
	ce = d - U
	if ce == 0 {
		V = U
		goto g
	}
	base.MemoryFill(m, U+T, int32(0), ce)
	V = U
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		aB = W
		aC = az
		aD = V
		aE = T
		goto e
	}
	aA = c + 8
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cf&2 != 0 {
		goto bq
	}
	cg = cf
br:
	if cg&4 == 0 {
		aB = W
		aC = aA
		aD = V
		aE = T
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(ch-8)))
	if dN != dO {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn9752(m, ch-24)
	a = m.M
	b = m.StepsLeft
bt:
	aB = W
	aC = aA
	aD = V
	aE = T
e:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ci
	fc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = fd
	cj = ci
	ck = aB
	cl = aC
	cm = aD
	cn = aE
	goto ac
bo:
	if uint32(aY) < uint32(d) {
		goto bu
	}
	aZ = d
bv:
	if aZ != 0 {
		goto bw
	}
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(d) <= uint32(a0) {
		V = a0
		goto g
	}
	U = a0
	goto bp
bu:
	aZ = aY
	goto bv
bw:
	base.MemoryCopy(m, T, az, aZ)
	goto bx
bq:
	m.StepsLeft = b - 1
	Fn9752(m, W)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	cg = dM
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	goto bt
ad:
	m.G0 = e + 32
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	Fn3914(m, G, 16829325)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = G
		h = ac
		i = ad
		j = ae
		k = af
		l = e
		n = ag
		o = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dU = *(*int32)(unsafe.Add(a, _consts[61]))
	aF = dU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3887(m, aF, 16982714, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		g = aF
		h = a1
		i = a2
		j = a3
		k = a4
		l = e
		n = a5
		o = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn3914(m, H, 16829325)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = H
		h = ah
		i = ai
		j = aj
		k = ak
		l = e
		n = al
		o = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	d2 = *(*int32)(unsafe.Add(a, _consts[61]))
	aG = d2
	goto as
at:
	m.StepsLeft = b - 1
	Fn3887(m, aG, 16982808, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = aG
		h = a6
		i = a7
		j = a8
		k = a9
		l = ba
		n = bc
		o = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	d7 = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = d7
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3887(m, aH, 16982808, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = aH
		h = bd
		i = be
		j = bf
		k = bg
		l = bh
		n = bj
		o = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ec = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = ec
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3887(m, aI, 16981214, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = aI
		h = bk
		i = bl
		j = bm
		k = bn
		l = bo
		n = bq
		o = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eh = *(*int32)(unsafe.Add(a, _consts[61]))
	aJ = eh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3887(m, aJ, 16982903, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		g = aJ
		h = br
		i = bs
		j = bt
		k = bu
		l = bv
		n = bx
		o = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	em = *(*int32)(unsafe.Add(a, _consts[62]))
	aK = em
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3887(m, aK, 16981123, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		g = aK
		h = by
		i = bz
		j = bA
		k = bB
		l = bC
		n = bE
		o = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	er = *(*int32)(unsafe.Add(a, _consts[63]))
	aL = er
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16981393, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = aL
		h = bF
		i = bG
		j = bH
		k = bI
		l = bJ
		n = bL
		o = 14
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ew = *(*int32)(unsafe.Add(a, _consts[38]))
	bM = ew
	goto a2
a3:
	ey = m.G1
	if ey == 2 {
		goto by
	}
	aM = bM
	bN = 16905905
bz:
	eF = m.G1
	if eF == 2 {
		goto bA
	}
	bO = 0
bB:
	eM = m.G1
	cE = 0
	if base.B2i32(eM == cE)|base.B2i32(bO == cE) != 0 {
		goto bC
	}
	bP = aM
bD:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(bO == 1) != 0 {
		goto bE
	}
bF:
	eR = m.G1
	if eR == 0 {
		goto bG
	}
bH:
	e1 = m.G1
	if e1 == 1 {
		g = bM
		h = cw
		i = cx
		j = cy
		k = cz
		l = cA
		n = cC
		o = 15
		goto a
	}
	goto a4
by:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(cD)))
	eE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aM = eD
	bN = eE
	goto bz
h:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cH
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = bN
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	goto bH
bA:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bO = eL
	goto bB
bC:
	m.StepsLeft = b - 1
	eN = Fn3986(m, aM, bN)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		cG = aM
		cH = 0
		goto h
	}
	bP = eN
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4016(m, bP)
	a = m.M
	b = m.StepsLeft
	cF = 1
	eQ = m.G1
	if eQ == cF {
		cG = bP
		cH = cF
		goto h
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dh, di, dj, dk, dl, c, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, h, d, R, t int32
	var S, i, O, bK, bL, bM, bN, bO, bP, bQ, bR, bS, a1, T, a2, a3 int32
	var a4, dH, dI, dJ, dK, dL, dM, dN, u, dO, dP, av, v, bT, j, U int32
	var V, r, bU, dQ, a5, aw, dR, P, ax, W, X, a6, a7, bV, bW, a8 int32
	var dS, bX, Y, ay, a9, dT, ba, bY, dU, bb, bc, bd, az, dV, bZ, aA int32
	var be, aB, aC, dW, aD, bf, b0, dX, b1, Z, aa, ab, ac, b2, bg, ad int32
	var bh, aE, aF, f, bi, ae, aG, af, dY, dZ, b3, aH, d0, d1, aI, b4 int32
	var b5, d2, bj, b6, b7, aJ, ag, s, n, l, o, p, d3, b8, d4, d5 int32
	var ah, d6, b9, ca, cb, cc, bk, cd, d7, q, aK, bl, k, bm, w, d8 int32
	var ce, cf, cg, ch, aL, ai, aj, aM, bn, d9, ea, eb, aN, ec, ci, ed int32
	var ee, cj, ck, cl, bo, bp, cm, cn, co, cp, cq, bq, br, ak, Q, ef int32
	var aO, eg, cr, eh, al, aP, am, ei, cs, aQ, ej, ct, ek, el, an, em int32
	var cu, bs, cv, cw, cx, cy, cz, bt, bu, bv, bw, en, eo, cA, ao, ap int32
	var aq, ar, ep, aR, eq, aS, er, es, cB, cC, bx, et, eu, ev, as, ew int32
	var cD, cE, by, cF, cG, cH, cI, cJ, cK, cL, bz, ex, bA, aT, ey, cM int32
	var cN, cO, aU, cP, aV, cQ, at, au, aW, aX, ez, eA, eB, aY, eC, eD int32
	var eE, cR, cS, cT, aZ, a0, cU, cV, cW, cX, cY, cZ, bB, bC, bD, bE int32
	var bF, bG, bH, eF, c0, c1, bI, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, eG, dd, de, eH, df, bJ, eI, eJ, eK, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, eL, eM, eN, eO, eP int32
	var eQ, e, eR, eS, eT int32
	var dg int64
	_ = dW
	g = 0
	dh = m.G1
	if dh == 2 {
		goto f
	}
	h = l0
	d = l1
	R = l2
	t = l3
	S = l4
	i = l5
	O = l6
	bK = g
	bL = g
	bM = g
	bN = g
	bO = g
	bP = g
	bQ = g
	bR = g
	bS = g
	a1 = g
	T = g
	a2 = g
	a3 = g
	a4 = g
g:
	dH = m.G1
	if dH == 2 {
		goto h
	}
	u = g
i:
	dO = m.G1
	if dO == 0 {
		goto j
	}
	bg = bK
	ad = bL
	bh = bM
	aE = bN
	aF = bO
	f = bP
	bi = bQ
	ae = bR
	aG = bS
	af = T
k:
	dY = m.G1
	if dY == 0 {
		goto l
	}
	aJ = bg
	ag = bh
	s = bi
	n = a1
	l = a2
	o = a3
	p = a4
m:
	d3 = m.G1
	b8 = 0
	if base.B2i32(d3 == b8)|base.B2i32(u == b8) != 0 {
		goto n
	}
	ah = aJ
o:
	d6 = m.G1
	if d6 == 0 {
		goto p
	}
	q = O
	aK = ah
	bl = ad
	k = aE
	bm = aF
	w = aG
q:
	d8 = m.G1
	if d8 == 0 {
		goto r
	}
	cf = aK
	cg = bl
	ch = ag
	aL = af
s:
	ai = cf
	aj = cg
	aM = ch
	bn = bm
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto u
	}
	aN = bn
v:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	ee = m.G1
	if ee == 0 {
		goto y
	}
	cm = ai
	cn = aj
	co = aM
	cp = aN
z:
	cq = cm
	bq = cn
	br = co
	ak = cp
	Q = aL
A:
	ef = m.G1
	if ef != 0 {
		goto B
	}
	aO = base.B2i32(o == 0)
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	al = aO
	aP = bq
	am = br
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	aQ = aP
G:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(u == 2) != 0 {
		goto H
	}
	an = aQ
I:
	em = m.G1
	if em == 0 {
		goto J
	}
	cx = am
	cy = ak
	cz = s
K:
	bt = an
	bu = cx
	bv = cy
	bw = cz
L:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(u == 3) != 0 {
		goto M
	}
N:
	cA = al
	ao = bt
	ap = bu
	aq = bv
	ar = bw
O:
	ep = m.G1
	if ep != 0 {
		goto P
	}
	aR = base.B2i32(p == 0)
Q:
	eq = m.G1
	if eq == 0 {
		goto R
	}
	aS = aR
S:
	er = m.G1
	if er == 0 {
		goto T
	}
	bx = aS
U:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(u == 4) != 0 {
		goto V
	}
	as = bx
W:
	ew = m.G1
	if ew == 0 {
		goto X
	}
	cG = ao
	cH = ap
	cI = aq
Y:
	cJ = as
	cK = cG
	cL = cH
	bz = cI
Z:
	ex = m.G1
	if ex == 0 {
		goto aa
	}
	cN = cJ
	cO = cK
	aU = cL
	cP = bz
	aV = ar
ab:
	cQ = d
	at = q
	au = cN
	aW = cO
	aX = cP
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = m.G1
	if ez == 0 {
		goto ad
	}
	aY = cQ
ae:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(u == 5) != 0 {
		goto af
	}
ag:
	eE = m.G1
	if eE == 0 {
		goto ah
	}
	cV = aY
	cW = at
	cX = au
	cY = aW
	cZ = aX
ai:
	bB = cV
	bC = cW
	bD = cX
	bE = cY
	bF = aU
	bG = cZ
	bH = aV
d:
	eF = m.G1
	if eF == 0 {
		goto aj
	}
	c0 = bB
	c1 = bC
	bI = bD
	c2 = bE
	c3 = bF
	c4 = k
	c5 = bG
	c6 = bH
	c7 = w
	c8 = n
	c9 = Q
	da = l
	db = o
	dc = p
ak:
	eG = m.G1
	if eG == 0 {
		goto al
	}
	bJ = h
am:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(u == 6) != 0 {
		goto an
	}
ao:
	eK = m.G1
	if eK == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
f:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 84
	dl = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	du = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = dm
	d = dG
	R = dn
	t = do
	S = dp
	i = dq
	O = dr
	bK = ds
	bL = dt
	bM = du
	bN = dv
	bO = dw
	bP = dx
	bQ = dy
	bR = dz
	bS = dA
	a1 = dB
	T = dC
	a2 = dD
	a3 = dE
	a4 = dF
	goto g
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = N
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = L
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 84
	m.StepsLeft = b
	return
h:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	u = dN
	goto i
j:
	dP = m.G0
	av = dP - 80
	m.G0 = av
	v = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	bT = 8
	j = *(*int32)(unsafe.Add(a, uint32(d+bT)))
	U = *(*int32)(unsafe.Add(a, uint32(i+60)))
	V = *(*int32)(unsafe.Add(a, uint32(U+bT)))
	r = *(*int32)(unsafe.Add(a, uint32(i+112)))
	bU = V + r<<2
	dQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(dQ) <= uint32(j) {
		goto aq
	}
	bX = r - 8
	if uint32(r) < uint32(bX) {
		goto ar
	}
	Y = bX
as:
	ay = r
	a9 = bU - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = base.B2i32(uint32(ay) <= uint32(Y))
	if uint32(ay) <= uint32(Y) {
		bb = Y
		bc = dT
		bd = T
		goto c
	}
	ba = ay - 1
	bY = *(*int32)(unsafe.Add(a, uint32(a9)))
	dU = base.B2i32(uint32(j) < uint32(bY))
	if uint32(j) < uint32(bY) {
		ay = ba
		a9 = a9 - 4
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i+112))) = ba
	Z = Y
	aa = dU
	ab = ba + v
	ac = T
b:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bg = b2
	ad = base.B2i32(2 <= uint32((b2-105)&65535))
	bh = Z
	aE = aa
	aF = j
	f = av
	bi = v
	ae = ab
	aG = U
	af = ac
	goto k
c:
	az = av - -64
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aA = 0
	be = dV - 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(uint32(be-aA)>>1) + aA
	aC = *(*int32)(unsafe.Add(a, uint32(bZ+aB<<2)))
	if j == aC {
		goto av
	}
	dW = base.B2i32(uint32(aC) < uint32(j))
	if uint32(aC) < uint32(j) {
		goto aw
	}
	aD = aA
ax:
	if uint32(aC) < uint32(j) {
		goto ay
	}
	bf = aB - 1
az:
	if uint32(aD) <= uint32(bf) {
		aA = aD
		be = bf
		goto au
	}
	b0 = aD - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = b0 + v
	dX = *(*int32)(unsafe.Add(a, uint32(bZ+b0<<2)))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = j - dX
aA:
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+64))
	*(*int32)(unsafe.Add(a, uint32(i+112))) = b1 - v
	Z = bb
	aa = bc
	ab = b1
	ac = bd
	goto b
aq:
	a5 = r + 1
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a5) < uint32(aw) {
		goto aB
	}
aC:
	Z = aw
	aa = V
	ab = r + v
	ac = T
	goto b
aD:
	P = r + 9
	if uint32(P) < uint32(aw) {
		goto aE
	}
	ax = aw
aF:
	if uint32(ax) <= uint32(a5) {
		bb = ax
		bc = V
		bd = P
		goto c
	}
	W = ax - 1
	X = r
	a6 = V + r<<2 + 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(j) < uint32(a7) {
		goto aH
	}
	bV = base.B2i32(a7 != j)
	if bV == 0 {
		goto aI
	}
	a8 = X + 1
	dS = base.B2i32(W != a8)
	if W != a8 {
		X = a8
		a6 = a6 + 4
		goto aG
	}
	bb = W
	bc = dS
	bd = P
	goto c
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(a5<<2+V)))
	if uint32(dR) <= uint32(j) {
		goto aD
	}
	goto aC
aE:
	ax = P
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(i+112))) = X
	Z = W
	aa = a7
	ab = X + v
	ac = P
	goto b
aI:
	bW = X + 1
	*(*int32)(unsafe.Add(a, uint32(i+112))) = bW
	Z = W
	aa = bV
	ab = bW + v
	ac = P
	goto b
ar:
	Y = 0
	goto as
av:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = v + aB
	goto aA
aw:
	aD = aB + 1
	goto ax
ay:
	bf = be
	goto az
l:
	if ad != 0 {
		c0 = d
		c1 = O
		bI = bg
		c2 = ad
		c3 = bh
		c4 = aE
		c5 = aF
		c6 = bi
		c7 = aG
		c8 = a1
		c9 = af
		da = a2
		db = a3
		dc = a4
		goto ak
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b3 = 0
	aH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if aH == b3 {
		aI = b3
		goto e
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if d0 != 140 {
		aI = 0
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	aI = base.B2i32(d1 != 0)
e:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	b5 = d + 16
	d2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d2<<(uint(bj)%32) | bj
	b6 = aI | base.B2i32(b4 != 0)
	if b6 != 0 {
		goto aJ
	}
	b7 = bj
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = b7
	aJ = f + 32
	ag = b6
	s = b5
	n = aH
	l = dZ
	o = aI
	p = b4
	goto m
aJ:
	b7 = 3
	goto aK
n:
	m.StepsLeft = b - 1
	d4 = Fn5308(m, h, ae, l, 49, 2, aJ)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		x = h
		y = d
		z = O
		A = aJ
		B = ad
		C = ag
		D = aE
		E = aF
		F = s
		G = aG
		H = n
		I = af
		J = l
		K = o
		L = p
		N = 0
		goto a
	}
	ah = d4
	goto o
p:
	b9 = t + 12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah
	cb = ca + 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = ah
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dg
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dg
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if O != 0 {
		goto aL
	}
	bk = f - -64
aM:
	cd = bk + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	q = d7
	aK = base.B2i32(cc == 0)
	bl = cb
	k = bk
	bm = cc
	w = cd
	goto q
aL:
	bk = O
	goto aM
r:
	if aK != 0 {
		cq = aK
		bq = bl
		br = ag
		ak = bm
		Q = af
		goto A
	}
	ce = 0
	cf = q + ag
	cg = ce
	ch = ce
	aL = d + 20
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + bn
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+aj)))
	aN = eb
	goto v
w:
	m.StepsLeft = b - 1
	Fn5512(m, h, aN, R, t, S, i, k)
	a = m.M
	b = m.StepsLeft
	ci = 1
	ed = m.G1
	if ed == ci {
		x = h
		y = d
		z = q
		A = ai
		B = aj
		C = aM
		D = k
		E = aN
		F = s
		G = w
		H = n
		I = aL
		J = l
		K = o
		L = p
		N = ci
		goto a
	}
	goto x
y:
	cj = aj + 4
	ck = 1
	cl = ai - ck
	bo = aM + ck
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bo) < uint32(bp) {
		ai = cl
		aj = cj
		aM = bo
		bn = bp
		goto t
	}
	cm = cl
	cn = cj
	co = bo
	cp = bp
	goto z
B:
	aO = cq
	goto C
D:
	if aO != 0 {
		cA = aO
		ao = bq
		ap = br
		aq = ak
		ar = s
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = cr + q + 1
	eh = *(*int32)(unsafe.Add(a, uint32(n+24)))
	al = eh
	aP = cr
	am = base.B2i32(p == 0)
	goto E
F:
	if am != 0 {
		bt = aP
		bu = am
		bv = ak
		bw = s
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 7
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aP<<(uint(cs)%32) | cs
	aQ = f + 16
	goto G
H:
	ct = 2
	m.StepsLeft = b - 1
	ek = Fn5308(m, h, ae, l, 49, ct, aQ)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		x = h
		y = d
		z = q
		A = al
		B = aQ
		C = am
		D = k
		E = ak
		F = s
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = ct
		goto a
	}
	an = ek
	goto I
J:
	cu = an + 8
	bs = t + 12
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	*(*int32)(unsafe.Add(a, uint32(bs))) = an
	cw = cv + 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = an
	cx = cw
	cy = bs
	cz = cu
	goto K
M:
	m.StepsLeft = b - 1
	Fn5512(m, h, al, R, t, S, i, k)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		x = h
		y = d
		z = q
		A = al
		B = bt
		C = bu
		D = k
		E = bv
		F = bw
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = 3
		goto a
	}
	goto N
P:
	aR = cA
	goto Q
R:
	if aR != 0 {
		bB = d
		bC = q
		bD = aR
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		goto d
	}
	aS = o | base.B2i32(n == 0)
	goto S
T:
	if aS != 0 {
		cJ = aS
		cK = ao
		cL = ap
		bz = aq
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	cB = 1
	cC = es<<(uint(cB)%32) | cB
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	bx = cC
	goto U
V:
	m.StepsLeft = b - 1
	eu = Fn5308(m, h, ae, l, 49, 2, f)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		x = h
		y = d
		z = q
		A = bx
		B = ao
		C = ap
		D = k
		E = aq
		F = ar
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = 4
		goto a
	}
	as = eu
	goto W
X:
	cD = as + 8
	cE = t + 12
	by = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = by
	*(*int32)(unsafe.Add(a, uint32(cE))) = as
	cF = by + 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = as
	cG = cF
	cH = cD
	cI = by
	goto Y
aa:
	bA = d + 28
	aT = *(*int32)(unsafe.Add(a, uint32(bA)))
	ey = base.B2i32(aT == 0)
	if aT == 0 {
		bB = d
		bC = q
		bD = ey
		bE = aT
		bF = bA
		bG = bz
		bH = ar
		goto d
	}
	cM = 0
	cN = cM
	cO = aT
	aU = bA
	cP = cM
	aV = d + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = at + aW
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	eB = *(*int32)(unsafe.Add(a, uint32(au+eA)))
	aY = eB
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5512(m, h, aY, R, t, S, i, k)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		x = h
		y = aY
		z = at
		A = au
		B = aW
		C = aU
		D = k
		E = aX
		F = aV
		G = w
		H = n
		I = Q
		J = l
		K = o
		L = p
		N = 5
		goto a
	}
	goto ag
ah:
	cR = au + 4
	cS = 1
	cT = at - cS
	aZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	a0 = aX + cS
	cU = base.B2i32(uint32(a0) < uint32(aZ))
	if uint32(a0) < uint32(aZ) {
		cQ = cU
		at = cT
		au = cR
		aW = aZ
		aX = a0
		goto ac
	}
	cV = cU
	cW = cT
	cX = cR
	cY = aZ
	cZ = a0
	goto ai
aj:
	m.G0 = f + 80
	m.StepsLeft = b
	return
al:
	dd = 65535
	de = (bI&dd - 1) & dd
	if uint32(de) <= 151 {
		goto aN
	}
	df = 17010062
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = df
	bJ = f + 48
	goto am
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(de<<2)+uint32(_consts[64])))
	df = eH
	goto aO
an:
	m.StepsLeft = b - 1
	Fn3907(m, 16814161, bJ)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		x = bJ
		y = c0
		z = c1
		A = bI
		B = c2
		C = c3
		D = c4
		E = c5
		F = c6
		G = c7
		H = c8
		I = c9
		J = da
		K = db
		L = dc
		N = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ew, ex, ey, ez, eA, i, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, c, cU, F, cV, cW, aj, cX, C, cY, j, k, eM, eN, eO int32
	var eP, eQ, eR, eS, e, eT, cZ, c0, c1, c2, D, Q, R, g, ak, eU int32
	var al, N, bl, bm, c3, c4, c5, am, bn, an, c6, c7, c8, c9, da, db int32
	var dc, bo, dd, de, eV, df, dg, dh, bp, bq, ao, br, bs, bt, bu, ap int32
	var X, aq, S, Y, ar, E, eW, bv, G, as, T, at, au, di, dj, dk int32
	var av, bw, aw, dl, dm, dn, do, eX, dp, dq, bx, dr, ds, dt, du, dv int32
	var dw, dx, by, bz, bA, bB, bC, bD, bE, ax, Z, aa, ab, ac, d, eY int32
	var dy, bF, eZ, e0, e1, e2, e3, ay, e4, e5, e6, e7, bG, bH, bI, bJ int32
	var e8, e9, fa, fb, fc, fd, fe, bK, ff, dz, dA, fg, fh, ad, fi, bL int32
	var fj, fk, dB, fl, fm, dC, dD, dE, fn, fo, fp, fq, fr, fs, az, ft int32
	var fu, fv, dF, fw, f, fx, fy, fz, fA, fB, fC, fD, fE, aA, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, dG, fN, fO, fP, fQ, fR, fS, fT, dH, fU int32
	var fV, fW, fX, fY, dI, dJ, fZ, dK, f0, dL, dM, dN, l, n, dO, dP int32
	var dQ, ae, H, B, f1, af, aB, dR, O, aC, ag, bM, bN, dS, dT, dU int32
	var bO, bP, bQ, dV, dW, dX, dY, dZ, bR, d0, d1, f2, d2, d3, bS, U int32
	var ah, bT, V, d4, I, W, aD, aE, d5, d6, d7, bU, bV, aF, d8, d9 int32
	var ea, eb, ec, bW, ed, ee, f3, ef, eg, eh, bX, bY, bZ, b0, b1, b2 int32
	var aG, J, K, P, f4, f5, f6, L, f7, f8, f9, ei, ga, aH, gb, b3 int32
	var b4, gc, gd, ai, ge, aI, ej, b5, b6, gf, aJ, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, gg, gh, gi, gj, gk, gl, gm, gn, ek, gp, gq, gr int32
	var gs, gt, gu, gv, el, gw, gx, cg, gy, em, en, gz, gA, gB, gC, gD int32
	var gE, gF, eo, gG, gH, gI, gJ, gK, gL, ep, gM, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, gN, eq, gO, gP, gQ, gR, gS, gT, gU, cs int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, er, es, g3, g4, ct, g5, g6, g7 int32
	var g8, g9, ha, et, hb, hc, hd, he, hf, eu, hg, ev, cu, cv, cw, cx int32
	var cy, cz, cA, aK, cB, cC, cD, hh, cE, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, hi, hj, aW, hk, hl, hm, cF, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, hn, ho, a8, hp, hq, hr, cG, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, hs, ht, bk, hu, hv, hw, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, hx, hy, cT, hz, hA, hB int32
	var o, p, q, r, s, t, u, v, w, x, y, z, hC, hD, hE, hF int32
	var hG, hH, A, hI, hJ, hK int32
	_ = fk
	h = 0
	ew = m.G1
	if ew == 2 {
		goto p
	}
	c = l0
	cU = l1
	F = l2
	cV = h
	cW = h
	aj = h
	cX = h
	C = h
	cY = h
	j = h
	k = h
q:
	eM = m.G1
	if eM == 2 {
		goto r
	}
	e = h
s:
	eT = m.G1
	if eT == 0 {
		goto t
	}
	D = cU
	Q = cV
	R = cW
	g = cY
	ak = h
u:
	eU = m.G1
	if eU == 0 {
		goto v
	}
	ap = D
	X = F
	aq = Q
	S = R
	Y = h
	ar = aj
	E = cX
w:
	eW = m.G1
	if eW == 0 {
		goto x
	}
	ax = ap
	Z = X
	aa = aq
	ab = S
	ac = ar
	d = E
y:
	eY = m.G1
	dy = 0
	if base.B2i32(eY == dy)|base.B2i32(e == dy) != 0 {
		goto z
	}
	f = C
A:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	dK = ax
C:
	f0 = m.G1
	if f0 == 0 {
		goto D
	}
	dM = dK
	dN = g
	l = j
	n = k
E:
	dO = dM
	dP = Z
	dQ = aa
	ae = ab
	H = ac
	B = dN
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto G
	}
	b2 = dO
	aG = dP
	J = dQ
	K = ae
	P = H
H:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	L = b2
J:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	ei = aG
L:
	ga = m.G1
	if ga != 0 {
		goto M
	}
	aH = base.B2i32(L == 0)
N:
	gb = m.G1
	if gb == 0 {
		goto O
	}
	b4 = aH
P:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	ai = b4
b:
	ge = m.G1
	if ge == 0 {
		goto S
	}
	b5 = L
	b6 = B
T:
	gf = m.G1
	if gf == 0 {
		cu = c
		cv = b5
		cw = ai
		cx = J
		cy = K
		cz = P
		cA = d
		aK = f
		cB = b6
		cC = l
		cD = n
		goto c
	}
	aJ = b5
	b7 = ai
	b8 = J
	b9 = K
	ca = P
	cb = d
	cc = f
	cd = b6
	ce = l
	cf = n
U:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	ep = c
W:
	gM = m.G1
	if gM == 0 {
		goto X
	}
	ch = ep
	ci = aJ
	cj = b7
	ck = b8
	cl = b9
	cm = ca
	cn = cb
	co = cc
	cp = cd
	cq = ce
	cr = cf
Y:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	ev = co
aa:
	cu = ch
	cv = ci
	cw = cj
	cx = ck
	cy = cl
	cz = cm
	cA = cn
	aK = ev
	cB = cp
	cC = cq
	cD = cr
c:
	hh = m.G1
	if hh == 0 {
		goto ab
	}
	cE = cu
	aL = cv
	aM = cw
	aN = cx
	aO = cy
	aP = cz
	aQ = cA
	aR = e
	aS = aK
	aT = cB
	aU = cC
	aV = cD
d:
	hi = m.G1
	if hi == 0 {
		goto ac
	}
	aW = cE
ad:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aR == 7) != 0 {
		goto ae
	}
af:
	hm = m.G1
	if hm == 0 {
		goto ag
	}
	cF = aW
	aX = aL
	aY = aM
	aZ = aN
	a0 = aO
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
e:
	hn = m.G1
	if hn == 0 {
		goto ah
	}
	a8 = cF
ai:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(a3 == 8) != 0 {
		goto aj
	}
ak:
	hr = m.G1
	if hr == 0 {
		goto al
	}
	cG = a8
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	bd = a1
	be = a2
	bf = a3
	bg = a4
	bh = a5
	bi = a6
	bj = a7
f:
	hs = m.G1
	if hs == 0 {
		goto am
	}
	bk = cG
an:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bf == 9) != 0 {
		goto ao
	}
ap:
	hw = m.G1
	if hw == 0 {
		goto aq
	}
	cH = bk
	cI = a9
	cJ = ba
	cK = bb
	cL = bc
	cM = bd
	cN = be
	cO = bf
	cP = bg
	cQ = bh
	cR = bi
	cS = bj
g:
	hx = m.G1
	if hx == 0 {
		goto ar
	}
	cT = cH
as:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(cO == 10) != 0 {
		goto at
	}
au:
	hB = m.G1
	if hB == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 44
	eA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	eC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eK = *(*int32)(unsafe.Add(a, uint32(i)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = eB
	cU = eL
	F = eC
	cV = eD
	cW = eE
	aj = eF
	cX = eG
	C = eI
	cY = eH
	j = eJ
	k = eK
	goto q
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = z
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = y
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 44
	m.StepsLeft = b
	return 0
r:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	e = eS
	goto s
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = c0 + F
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	D = c2
	Q = cZ
	R = c2 & 1
	g = c1
	ak = c0
	goto u
v:
	if R == 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	c3 = F + 1
	if uint32(bm) < uint32(c3) {
		cH = c
		cI = D
		cJ = F
		cK = Q
		cL = R
		cM = aj
		cN = bm
		cO = e
		cP = C
		cQ = g
		cR = j
		cS = k
		goto g
	}
	bq = D
	ao = int32(uint32(D) >> 1)
	br = R
	bs = c3
	bt = aj
	bu = bm
h:
	ap = bq
	X = ao - 15
	aq = ao
	S = br
	Y = bs
	ar = bt
	E = bu
	goto w
ax:
	c4 = N - 1
	c5 = 3
	am = c4 & c5
	if uint32(N-2) < uint32(c5) {
		goto ay
	}
	bn = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bn + 4
	if c4&-4 != an {
		bn = an
		goto az
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an+g-3)))
	c7 = 16711935
	c8 = base.I32_rotr(c6&c7, int32(8)) | base.I32_rotr(c6, int32(24))&c7
	c9 = base.B2i32(am == 0)
	if am == 0 {
		bq = an
		ao = c8
		br = am
		bs = bl
		bt = c9
		bu = al
		goto h
	}
	da = c8
	db = c9
	dc = bn + 5
aA:
	bo = ak + (dc + F)
	dd = da
	de = am
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	df = eV | dd<<8
	dg = 1
	dh = bo + dg
	bp = de - dg
	if bp != 0 {
		bo = dh
		dd = df
		de = bp
		goto aB
	}
	bq = dh
	ao = df
	br = bp
	bs = bl
	bt = db
	bu = al
	goto h
aw:
	al = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if D != 0 {
		goto aC
	}
	N = 9
aD:
	bl = N + F
	if uint32(bl) <= uint32(al) {
		goto ax
	}
	cH = c
	cI = D
	cJ = F
	cK = Q
	cL = R
	cM = N
	cN = al
	cO = e
	cP = C
	cQ = g
	cR = j
	cS = k
	goto g
aC:
	N = base.I32_ctz(D) + 1
	goto aD
ay:
	da = int32(uint32(D) >> (uint(N) % 32))
	db = N
	dc = 1
	goto aA
x:
	switch X {
	case 0:
	case 1:
		ch = c
		ci = ap
		cj = X
		ck = aq
		cl = S
		cm = ar
		cn = E
		co = C
		cp = g
		cq = j
		cr = k
		goto Y
	default:
		aJ = ap
		b7 = X
		b8 = aq
		b9 = S
		ca = ar
		cb = E
		cc = C
		cd = g
		ce = j
		cf = k
		goto U
	}
	bv = Y + ak
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	as = G & 1
	if as == 0 {
		goto aE
	}
	au = Y + 1
	di = base.B2i32(uint32(E) < uint32(au))
	if uint32(E) < uint32(au) {
		cG = c
		a9 = G
		ba = di
		bb = as
		bc = S
		bd = au
		be = E
		bf = e
		bg = C
		bh = g
		bi = j
		bj = k
		goto f
	}
	bz = G
	bA = di
	bB = as
	bC = S
	bD = au
	bE = int32(uint32(G) >> 1)
i:
	ax = bz
	Z = bA
	aa = bB
	ab = bC
	ac = bD
	d = bE
	goto y
aF:
	dj = T - 1
	dk = 3
	av = dj & dk
	if uint32(T-2) < uint32(dk) {
		goto aG
	}
	bw = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bw + 4
	if dj&-4 != aw {
		bw = aw
		goto aH
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw+bv-3)))
	dm = 16711935
	dn = base.I32_rotr(dl, int32(24)) & dm
	do = base.I32_rotr(dl&dm, int32(8)) | dn
	eX = base.B2i32(av == 0)
	if av == 0 {
		bz = aw
		bA = eX
		bB = av
		bC = dn
		bD = at
		bE = do
		goto i
	}
	dp = do
	dq = bw + 5
aI:
	bx = ak + (dq + Y)
	dr = av
	ds = dp
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = ds << 8
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dv = dt | du
	dw = 1
	dx = bx + dw
	by = dr - dw
	if by != 0 {
		bx = dx
		dr = by
		ds = dv
		goto aJ
	}
	bz = dx
	bA = dt
	bB = by
	bC = du
	bD = at
	bE = dv
	goto i
aE:
	if G != 0 {
		goto aK
	}
	T = 9
aL:
	at = Y + T
	if uint32(at) <= uint32(E) {
		goto aF
	}
	cG = c
	a9 = G
	ba = bv
	bb = as
	bc = T
	bd = at
	be = E
	bf = e
	bg = C
	bh = g
	bi = j
	bj = k
	goto f
aK:
	T = base.I32_ctz(G) + 1
	goto aL
aG:
	dp = int32(uint32(G) >> (uint(T) % 32))
	dq = 1
	goto aI
z:
	bF = 0
	eZ = m.G1
	if eZ == 2 {
		goto aM
	}
	bG = d
	bH = bF
	bI = bF
	bJ = 17961204
aN:
	e8 = m.G1
	if e8 == 2 {
		goto aO
	}
	bK = bF
aP:
	ff = m.G1
	dz = 0
	if base.B2i32(ff == dz)|base.B2i32(bK == dz) != 0 {
		goto aQ
	}
	ad = bH
aR:
	fi = m.G1
	if fi == 0 {
		goto aS
	}
	bL = bI
aT:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(bK == 1) != 0 {
		goto aU
	}
aV:
	fm = m.G1
	if fm == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fw = m.G1
	if fw == 1 {
		o = c
		p = ax
		q = Z
		r = aa
		s = ab
		t = ac
		u = d
		v = C
		w = g
		x = j
		y = k
		z = 0
		goto a
	}
	f = dF
	goto A
aM:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bG = e4
	bH = e7
	bI = e5
	bJ = e6
	goto aN
k:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = dE
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bG
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = dD
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	dF = 0
	goto j
aO:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bK = fe
	goto aP
aQ:
	dA = 0
	m.StepsLeft = b - 1
	fg = Fn4357(m, dA, 61466, 28)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		dC = bH
		dD = bI
		dE = dA
		goto k
	}
	ad = fg
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = 0
	bL = ad + 4
	goto aT
aU:
	m.StepsLeft = b - 1
	fk = Fn7340(m, bL, bJ, bG)
	a = m.M
	b = m.StepsLeft
	dB = 1
	fl = m.G1
	if fl == dB {
		dC = ad
		dD = bL
		dE = dB
		goto k
	}
	goto aV
aW:
	dF = ad
	goto j
B:
	fy = m.G1
	if fy == 2 {
		goto aX
	}
	aA = f
aY:
	fF = m.G1
	fG = m.G1
	if fG == 2 {
		goto aZ
	}
	dG = 0
a0:
	if base.B2i32(fF == 0)|base.B2i32(dG == 0) != 0 {
		goto a1
	}
a2:
	fO = m.G1
	if fO == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dJ = 1
	fZ = m.G1
	if fZ == dJ {
		o = c
		p = ax
		q = Z
		r = aa
		s = ab
		t = ac
		u = d
		v = f
		w = g
		x = j
		y = k
		z = dJ
		goto a
	}
	dK = dI
	goto C
aX:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aA = fE
	goto aY
a4:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + dH
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = aA
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + dH
	dI = 0
	goto l
aZ:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	dG = fM
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn6521(m, aA)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto a4
	}
	goto a2
a3:
	dI = aA
	goto l
D:
	dL = base.B2i32(d <= 0)
	if d <= 0 {
		cu = c
		cv = dL
		cw = Z
		cx = aa
		cy = ab
		cz = ac
		cA = d
		aK = f
		cB = g
		cC = j
		cD = k
		goto c
	}
	dM = dL
	dN = 0
	l = f + 4
	n = c - -64
	goto E
G:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	dR = aB + H
	O = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if O&1 == 0 {
		goto a5
	}
	bN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	dS = H + 1
	if uint32(bN) < uint32(dS) {
		cF = c
		aX = O
		aY = bN
		aZ = af
		a0 = ae
		a1 = H
		a2 = d
		a3 = e
		a4 = f
		a5 = B
		a6 = l
		a7 = n
		goto e
	}
	U = bN
	ah = int32(uint32(O) >> 1)
	bT = ae
	V = dS
m:
	d4 = V + aB
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if I&1 == 0 {
		goto a6
	}
	aE = V + 1
	d5 = base.B2i32(uint32(U) < uint32(aE))
	if uint32(U) < uint32(aE) {
		cE = c
		aL = I
		aM = d5
		aN = ah
		aO = bT
		aP = aE
		aQ = d
		aR = e
		aS = f
		aT = B
		aU = l
		aV = n
		goto d
	}
	bY = I
	bZ = d5
	b0 = int32(uint32(I) >> 1)
	b1 = aE
n:
	b2 = bY
	aG = bZ
	J = ah
	K = b0
	P = b1
	goto H
a7:
	dT = ag - 1
	dU = 3
	bO = dT & dU
	if uint32(ag-2) < uint32(dU) {
		goto a8
	}
	bP = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = bP + 4
	if dT&-4 != bQ {
		bP = bQ
		goto a9
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bQ+dR-3)))
	dW = 16711935
	dX = base.I32_rotr(dV&dW, int32(8)) | base.I32_rotr(dV, int32(24))&dW
	if bO == 0 {
		U = aC
		ah = dX
		bT = bO
		V = bM
		goto m
	}
	dY = dX
	dZ = bP + 5
ba:
	bR = aB + (dZ + H)
	d0 = dY
	d1 = bO
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	d2 = f2 | d0<<8
	d3 = 1
	bS = d1 - d3
	if bS != 0 {
		bR = bR + d3
		d0 = d2
		d1 = bS
		goto bb
	}
	U = aC
	ah = d2
	bT = bS
	V = bM
	goto m
a5:
	aC = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if O != 0 {
		goto bc
	}
	ag = 9
bd:
	bM = H + ag
	if uint32(bM) <= uint32(aC) {
		goto a7
	}
	cF = c
	aX = O
	aY = aC
	aZ = af
	a0 = ae
	a1 = H
	a2 = d
	a3 = e
	a4 = f
	a5 = B
	a6 = l
	a7 = n
	goto e
bc:
	ag = base.I32_ctz(O) + 1
	goto bd
a8:
	dY = int32(uint32(O) >> (uint(ag) % 32))
	dZ = 1
	goto ba
be:
	d6 = W - 1
	d7 = 3
	bU = d6 & d7
	if uint32(W-2) < uint32(d7) {
		goto bf
	}
	bV = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bV + 4
	if d6&-4 != aF {
		bV = aF
		goto bg
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aF+d4-3)))
	d9 = 16711935
	ea = base.I32_rotr(d8&d9, int32(8)) | base.I32_rotr(d8, int32(24))&d9
	if bU == 0 {
		bY = aF
		bZ = bU
		b0 = ea
		b1 = aD
		goto n
	}
	eb = ea
	ec = bV + 5
bh:
	bW = aB + (ec + V)
	ed = bU
	ee = eb
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	ef = f3 | ee<<8
	eg = 1
	eh = bW + eg
	bX = ed - eg
	if bX != 0 {
		bW = eh
		ed = bX
		ee = ef
		goto bi
	}
	bY = eh
	bZ = bX
	b0 = ef
	b1 = aD
	goto n
a6:
	if I != 0 {
		goto bj
	}
	W = 9
bk:
	aD = V + W
	if uint32(aD) <= uint32(U) {
		goto be
	}
	cE = c
	aL = I
	aM = U
	aN = ah
	aO = W
	aP = aD
	aQ = d
	aR = e
	aS = f
	aT = B
	aU = l
	aV = n
	goto d
bj:
	W = base.I32_ctz(I) + 1
	goto bk
bf:
	eb = int32(uint32(I) >> (uint(W) % 32))
	ec = 1
	goto bh
I:
	m.StepsLeft = b - 1
	f5 = Fn5326(m, c, J)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		o = c
		p = b2
		q = aG
		r = J
		s = K
		t = P
		u = d
		v = f
		w = B
		x = l
		y = n
		z = 2
		goto a
	}
	L = f5
	goto J
K:
	m.StepsLeft = b - 1
	f8 = Fn7357(m, l, L, K)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		o = c
		p = L
		q = aG
		r = J
		s = K
		t = P
		u = d
		v = f
		w = B
		x = l
		y = n
		z = 3
		goto a
	}
	ei = f8
	goto L
M:
	aH = ei
	goto N
O:
	if aH != 0 {
		ai = aH
		goto b
	}
	b3 = L & 3
	if b3 != 0 {
		ai = b3
		goto b
	}
	b4 = b3
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4361(m, f, L)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		o = c
		p = L
		q = b4
		r = J
		s = K
		t = P
		u = d
		v = f
		w = B
		x = l
		y = n
		z = 4
		goto a
	}
	goto R
S:
	aI = B + 1
	ej = base.B2i32(aI != d)
	if aI != d {
		dO = ej
		dP = ai
		dQ = J
		ae = K
		H = P
		B = aI
		goto F
	}
	b5 = ej
	b6 = aI
	goto T
V:
	gh = m.G1
	if gh == 2 {
		goto bl
	}
	ek = aJ
bm:
	gp = m.G1
	if gp == 2 {
		goto bn
	}
	el = 0
bo:
	gw = m.G1
	if gw == 0 {
		goto bp
	}
	cg = ek
bq:
	gy = m.G1
	em = 0
	if base.B2i32(gy == em)|base.B2i32(el == em) != 0 {
		goto br
	}
bs:
	gA = m.G1
	if gA == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gL = m.G1
	if gL == 1 {
		o = c
		p = aJ
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 5
		goto a
	}
	ep = 0
	goto W
bl:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	ek = gn
	goto bm
bv:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = en
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + eo
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cg
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + eo
	goto bu
bn:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	el = gv
	goto bo
bp:
	gx = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = gx
	goto bq
br:
	en = 0
	m.StepsLeft = b - 1
	Fn3887(m, cg, 16895028, en)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eq = 0
	gO = m.G1
	if gO == 2 {
		goto bw
	}
	cs = eq
bx:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto by
	}
	er = eq
bz:
	if base.B2i32(gV == 0)|base.B2i32(er == 0) != 0 {
		goto bA
	}
	ct = cs
bB:
	g5 = m.G1
	if g5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hg = m.G1
	if hg == 1 {
		o = ch
		p = ci
		q = cj
		r = ck
		s = cl
		t = cm
		u = cn
		v = co
		w = cp
		x = cq
		y = cr
		z = 6
		goto a
	}
	ev = eu
	goto aa
bw:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cs = gU
	goto bx
bD:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = es
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	et = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + et
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cs
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + et
	eu = 0
	goto o
by:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	er = g2
	goto bz
bA:
	es = 0
	m.StepsLeft = b - 1
	g3 = Fn4357(m, es, 65818, 12)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bD
	}
	ct = g3
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(ct+4))) = 2
	eu = ct
	goto o
ab:
	m.StepsLeft = b
	return aK
ac:
	hj = *(*int32)(unsafe.Add(a, _consts[31]))
	aW = hj
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3887(m, aW, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		o = aW
		p = aL
		q = aM
		r = aN
		s = aO
		t = aP
		u = aQ
		v = aS
		w = aT
		x = aU
		y = aV
		z = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ho = *(*int32)(unsafe.Add(a, _consts[31]))
	a8 = ho
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3887(m, a8, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		o = a8
		p = aX
		q = aY
		r = aZ
		s = a0
		t = a1
		u = a2
		v = a4
		w = a5
		x = a6
		y = a7
		z = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ht = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = ht
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3887(m, bk, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		o = bk
		p = a9
		q = ba
		r = bb
		s = bc
		t = bd
		u = be
		v = bg
		w = bh
		x = bi
		y = bj
		z = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	hy = *(*int32)(unsafe.Add(a, _consts[31]))
	cT = hy
	goto as
at:
	m.StepsLeft = b - 1
	Fn3887(m, cT, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		o = cT
		p = cI
		q = cJ
		r = cK
		s = cL
		t = cM
		u = cN
		v = cP
		w = cQ
		x = cR
		y = cS
		z = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, f, t, G, ai, aj, ak, aO, aP, aQ, aR, aS, aT, bX int32
	var bY, bZ, b0, b1, b2, b3, h, b4, b5, aU, O, w, aV, s, P, al int32
	var u, aW, b6, Q, am, b7, aX, R, S, H, an, aY, aZ, a0, a1, T int32
	var ao, ap, aq, b8, ar, U, b9, a2, V, as, W, X, ca, Y, at, a3 int32
	var cb, a4, I, J, cc, cd, ce, au, Z, aa, av, g, i, e, aw, cf int32
	var a5, cg, ch, d, ci, cj, a6, a7, a8, ax, ck, a9, ay, az, aA, cl int32
	var ba, cm, bb, cn, x, co, bc, aB, bd, ab, aC, c, cp, be, cq, cr int32
	var K, cs, bf, bg, aD, ct, ac, aE, aF, cu, bh, cv, cw, y, cx, bi int32
	var bj, ad, aG, cy, bk, cz, cA, z, cB, bl, bm, ae, aH, cC, bn, cD int32
	var cE, A, cF, bo, bp, bq, aI, aJ, cG, br, bs, cH, cI, B, cJ, bt int32
	var bu, C, af, cK, bv, cL, cM, D, cN, bw, ag, cO, bx, cP, cQ, E int32
	var cR, aK, ah, cS, by, cT, cU, F, cV, aL, aM, cW, bz, cX, cY, L int32
	var cZ, aN, bA, c0, bB, c1, c2, N, c3, bC, bD, bE, k, l, n, o int32
	var p, q, c4, c5, c6, c7, c8, c9, r, da, db, dc int32
	var bF int64
	_ = ca
	v = 0
	bG = m.G1
	if bG == 2 {
		goto d
	}
	f = l0
	t = l1
	G = l2
	ai = l3
	aj = l4
	ak = l5
	aO = v
	aP = v
	aQ = v
	aR = v
	aS = v
	aT = v
e:
	bX = m.G1
	if bX == 2 {
		goto f
	}
	h = v
g:
	b4 = m.G1
	if b4 == 0 {
		goto h
	}
	Z = t
	aa = aO
	av = aP
	g = aQ
	i = aR
	e = aS
	aw = aT
i:
	cf = m.G1
	a5 = 0
	if base.B2i32(cf == a5)|base.B2i32(h == a5) != 0 {
		goto j
	}
	d = aw
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	ay = Z
	az = G
	aA = av
m:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	x = aa
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	ab = ay
	aC = az
	c = aA
q:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	K = x
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	ac = ab
	aE = aC
	aF = K
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
	y = aF
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
	ad = ac
	aG = aE
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto z
	}
	z = y
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	ae = ad
	aH = aG
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 5) != 0 {
		goto D
	}
	A = z
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	aI = ae
	aJ = aH
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 6) != 0 {
		goto H
	}
	B = A
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	C = aI
	af = aJ
K:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 7) != 0 {
		goto L
	}
	D = B
M:
	cN = m.G1
	if cN == 0 {
		goto N
	}
	ag = af
O:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 8) != 0 {
		goto P
	}
	E = D
Q:
	cR = m.G1
	if cR == 0 {
		goto R
	}
	ah = ag
S:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 9) != 0 {
		goto T
	}
	F = E
U:
	cV = m.G1
	if cV == 0 {
		goto V
	}
	aM = C
W:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 10) != 0 {
		goto X
	}
	L = F
Y:
	cZ = m.G1
	if cZ == 0 {
		goto Z
	}
	bA = aM
aa:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 11) != 0 {
		goto ab
	}
	N = g
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
d:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 48
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = bL
	t = bW
	G = bM
	ai = bN
	aj = bO
	ak = bP
	aO = bQ
	aP = bR
	aQ = bS
	aR = bT
	aS = bU
	aT = bV
	goto e
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = q
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = p
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 48
	m.StepsLeft = b
	return
f:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	h = b3
	goto g
h:
	b5 = m.G0
	aU = 112
	O = b5 - aU
	m.G0 = O
	w = *(*int32)(unsafe.Add(a, uint32(t - -64)))
	aV = 8
	s = *(*int32)(unsafe.Add(a, uint32(G+aV)))
	P = *(*int32)(unsafe.Add(a, uint32(t+60)))
	al = *(*int32)(unsafe.Add(a, uint32(P+aV)))
	u = *(*int32)(unsafe.Add(a, uint32(t+aU)))
	aW = al + u<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(b6) <= uint32(s) {
		goto af
	}
	a1 = u - 8
	if uint32(u) < uint32(a1) {
		goto ag
	}
	T = a1
ah:
	ao = u
	ap = aW - 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) <= uint32(T) {
		ar = T
		goto c
	}
	aq = ao - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(s) < uint32(b8) {
		ao = aq
		ap = ap - 4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t+112))) = aq
	I = T
	J = w + aq
b:
	cc = *(*int32)(unsafe.Add(a, uint32(G+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cd&16 != 0 {
		goto aj
	}
	au = 0
ak:
	Z = au + 44
	aa = I
	av = au
	g = J
	i = cc
	e = O
	aw = s
	goto i
c:
	U = O + 104
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	V = 0
	as = b9 - 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(uint32(as-V)>>1) + V
	X = *(*int32)(unsafe.Add(a, uint32(a2+W<<2)))
	if s == X {
		goto am
	}
	ca = base.B2i32(uint32(X) < uint32(s))
	if uint32(X) < uint32(s) {
		goto an
	}
	Y = V
ao:
	if uint32(X) < uint32(s) {
		goto ap
	}
	at = W - 1
aq:
	if uint32(Y) <= uint32(at) {
		V = Y
		as = at
		goto al
	}
	a3 = Y - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3 + w
	cb = *(*int32)(unsafe.Add(a, uint32(a2+a3<<2)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = s - cb
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+104))
	*(*int32)(unsafe.Add(a, uint32(t+112))) = a4 - w
	I = ar
	J = a4
	goto b
af:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	am = u + 1
	if uint32(am) < uint32(Q) {
		goto as
	}
at:
	I = Q
	J = w + u
	goto b
au:
	aX = u + 9
	if uint32(aX) < uint32(Q) {
		goto av
	}
	R = Q
aw:
	if uint32(R) <= uint32(am) {
		ar = R
		goto c
	}
	S = R - 1
	H = u
	an = al + u<<2 + 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(s) < uint32(aY) {
		goto ay
	}
	if aY == s {
		goto az
	}
	a0 = H + 1
	if S != a0 {
		H = a0
		an = an + 4
		goto ax
	}
	ar = S
	goto c
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(am<<2+al)))
	if uint32(b7) <= uint32(s) {
		goto au
	}
	goto at
av:
	R = aX
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(t+112))) = H
	I = S
	J = w + H
	goto b
az:
	aZ = H + 1
	*(*int32)(unsafe.Add(a, uint32(t+112))) = aZ
	I = S
	J = w + aZ
	goto b
ag:
	T = 0
	goto ah
am:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = w + W
	goto ar
an:
	Y = W + 1
	goto ao
ap:
	at = as
	goto aq
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	au = ce
	goto ak
j:
	m.StepsLeft = b - 1
	cg = Fn5309(m, Z, 36)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = Z
		l = G
		n = aa
		o = av
		p = aw
		q = 0
		goto a
	}
	d = cg
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a6 = cj + 68
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8
	bF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bF
	*(*int64)(unsafe.Add(a, uint32(d+16))) = bF
	*(*int32)(unsafe.Add(a, uint32(d+12))) = a7
	ax = d + 32
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	a9 = ck & 192
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(a9)
	ay = a9
	az = a8
	aA = ax
	goto m
n:
	ba = 0
	m.StepsLeft = b - 1
	cm = Fn5305(m, f, g, i, 18, ba, ba)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cn = m.G1
	if cn == bb {
		k = ay
		l = az
		n = aa
		o = aA
		p = d
		q = bb
		goto a
	}
	x = cm
	goto o
p:
	bc = x + 8
	aB = ai + 12
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*int32)(unsafe.Add(a, uint32(aB))) = x
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = d
	ab = e + 96
	aC = bc
	c = aB
	goto q
r:
	be = 1
	m.StepsLeft = b - 1
	cq = Fn5308(m, f, g, i, 21, be, ab)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == be {
		k = ab
		l = aC
		n = x
		o = c
		p = d
		q = 2
		goto a
	}
	K = cq
	goto s
t:
	bf = K + 8
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = K
	aD = d + 28
	ct = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ct + 1
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 3
	ac = e + 80
	aE = bf
	aF = aD
	goto u
v:
	bh = 1
	m.StepsLeft = b - 1
	cv = Fn5308(m, f, g, i, 16, bh, ac)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == bh {
		k = ac
		l = aE
		n = aF
		o = c
		p = d
		q = 3
		goto a
	}
	y = cv
	goto w
x:
	bi = y + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aj
	ad = e - -64
	aG = bi
	goto y
z:
	bk = 1
	m.StepsLeft = b - 1
	cz = Fn5308(m, f, g, i, 7, bk, ad)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == bk {
		k = ad
		l = aG
		n = y
		o = c
		p = d
		q = 4
		goto a
	}
	z = cz
	goto A
B:
	bl = z + 8
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 7
	ae = e + 48
	aH = bl
	goto C
D:
	bn = 1
	m.StepsLeft = b - 1
	cD = Fn5308(m, f, g, i, 59, bn, ae)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == bn {
		k = ae
		l = aH
		n = z
		o = c
		p = d
		q = 5
		goto a
	}
	A = cD
	goto E
F:
	bo = A + 8
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	bq = bp + 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = A
	aI = bq
	aJ = bo
	goto G
H:
	br = 0
	bs = 1
	m.StepsLeft = b - 1
	cH = Fn5346(m, f, g, i, 173, 5, br, bs, br)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == bs {
		k = aI
		l = aJ
		n = A
		o = c
		p = d
		q = 6
		goto a
	}
	B = cH
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(bt+4))) = B
	bu = ak << 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bu + 5
	C = bu
	af = e + 32
	goto K
L:
	bv = 1
	m.StepsLeft = b - 1
	cL = Fn5308(m, f, g, i, 60, bv, af)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == bv {
		k = C
		l = af
		n = B
		o = c
		p = d
		q = 7
		goto a
	}
	D = cL
	goto M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ag = e + 16
	goto O
P:
	bx = 1
	m.StepsLeft = b - 1
	cP = Fn5308(m, f, g, i, 7, bx, ag)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bx {
		k = C
		l = ag
		n = D
		o = c
		p = d
		q = 8
		goto a
	}
	E = cP
	goto Q
R:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 9
	ah = aK
	goto S
T:
	by = 1
	m.StepsLeft = b - 1
	cT = Fn5308(m, f, g, i, 60, by, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == by {
		k = C
		l = ah
		n = E
		o = c
		p = d
		q = 9
		goto a
	}
	F = cT
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = F
	aM = aL
	goto W
X:
	bz = 0
	m.StepsLeft = b - 1
	cX = Fn5305(m, f, g, i, 9, bz, bz)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = aM
		l = ah
		n = F
		o = c
		p = d
		q = 10
		goto a
	}
	L = cX
	goto Y
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = L
	bA = aN
	goto aa
ab:
	bB = 0
	m.StepsLeft = b - 1
	c1 = Fn5305(m, f, g, i, 9, bB, bB)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = bA
		l = ah
		n = L
		o = c
		p = d
		q = 11
		goto a
	}
	N = c1
	goto ac
ad:
	bC = 8
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+bC))) = bD
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(bD+bE))) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d+bC))) = N
	*(*int32)(unsafe.Add(a, uint32(N+bE))) = d
	m.G0 = e + 112
	goto ae
}
func Fn5572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, eb, ec, ed, ee, ef, c, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, t, aa, j, b7, av int32
	var b8, aw, a6, b9, ax, ay, ca, cb, az, cc, cd, a7, a8, a9, ba, eA int32
	var eB, eC, eD, eE, eF, eG, u, eH, eI, ce, eJ, cf, bb, eK, cg, aA int32
	var ag, g, G, aB, aC, bc, eL, aD, eM, ch, ci, aE, cj, aF, ah, aG int32
	var ai, aH, ck, cl, eN, cm, aI, aj, eO, cn, eP, co, eQ, eR, cp, eS int32
	var cq, cr, bd, ak, eT, cs, aJ, ct, cu, cv, cw, be, bf, bg, bh, bi int32
	var bj, bk, bl, eU, cx, v, w, x, y, z, A, cy, bm, aK, bn, bo int32
	var al, k, f, eV, eW, eX, eY, eZ, cz, aL, e0, cA, cB, e1, H, aM int32
	var l, ab, e2, e3, aN, am, e4, e5, cC, e6, aO, e7, cD, e8, cE, cF int32
	var cG, cH, h, e9, an, I, ac, fa, cI, cJ, fb, cK, cL, cM, cN, cO int32
	var B, C, ad, bp, i, fc, fd, cP, ae, fe, ff, ao, fg, cQ, fh, fi int32
	var fj, bq, fk, D, fl, br, bs, aP, cR, cS, cT, cU, cV, bt, cW, cX int32
	var bu, cY, cZ, bv, c0, c1, fm, bw, c2, c3, bx, c4, aQ, fn, fo, fp int32
	var fq, fr, fs, by, ft, fu, fv, bz, ap, bA, fw, fx, fy, fz, fA, fB int32
	var fC, c5, fD, c6, bB, fE, c7, fF, fG, fH, fI, fJ, fK, fL, fM, bC int32
	var fN, fO, fP, c8, fQ, bD, fR, bE, c9, fS, da, aR, fT, fU, aS, db int32
	var dc, dd, aq, fV, bF, aT, fW, de, df, dg, dh, ar, aU, bG, fX, J int32
	var aV, fY, af, fZ, f0, f1, bH, aW, bI, f2, f3, aX, aY, f4, di, dj int32
	var bJ, bK, bL, bM, f5, dk, dl, dm, dn, do, f6, dp, dq, dr, aZ, E int32
	var a0, as, n, f7, ds, bN, dt, du, dv, f8, f9, a1, ga, gb, a2, dw int32
	var dx, dy, dz, gc, gd, dA, bO, bP, dB, dC, ge, dD, gf, bQ, at, bR int32
	var bS, a3, dE, dF, dG, dH, dI, bT, dJ, dK, bU, dL, dM, bV, dN, dO int32
	var gg, bW, dP, dQ, dR, a4, dS, dT, a5, bX, bY, bZ, b0, gh, gi, gj int32
	var gk, gl, gm, b1, gn, gp, gq, b2, au, b3, gr, gs, gt, gu, gv, gw int32
	var gx, dU, gy, dV, b4, gz, dW, gA, gB, gC, gD, gE, gF, gG, gH, b5 int32
	var gI, gJ, gK, gL, F, o, p, q, r, s, gM, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, gN, d5, d6, d7, d8, b6, d9, ea, gO, gP, gQ, gR, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, gS, gT int32
	var gU, gV, gW, gX, d, gY, gZ, g0 int32
	e = 0
	eb = m.G1
	if eb == 2 {
		goto l
	}
	t = l0
	aa = l1
	j = l2
	b7 = e
	av = e
	b8 = e
	aw = e
	a6 = e
	b9 = e
	ax = e
	ay = e
	ca = e
	cb = e
	az = e
	cc = e
	cd = e
	a7 = e
	a8 = e
	a9 = e
	ba = e
m:
	eA = m.G1
	if eA == 2 {
		goto n
	}
	u = e
o:
	eH = m.G1
	if eH == 0 {
		goto p
	}
	aA = b7
	ag = b8
	g = b9
	G = ca
	aB = cb
	aC = cc
	bc = cd
q:
	eL = m.G1
	if eL == 0 {
		goto r
	}
	ch = aA
	ci = av
	aE = aw
	cj = a6
	aF = ax
s:
	ah = ch
	aG = ci
	ai = ag
	aH = cj
	ck = ay
	cl = az
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto u
	}
	aI = ck
	aj = cl
v:
	eO = m.G1
	if aj != 0 {
		goto w
	}
	cn = 1
x:
	if cn != 0 {
		goto y
	}
	bd = ai
	ak = aH
z:
	eT = m.G1
	if eT == 0 {
		goto A
	}
	cu = ah
	cv = aG
	cw = aI
B:
	be = cu
	bf = cv
	bg = bd
	bh = aE
	bi = ak
	bj = aF
	bk = cw
	bl = aj
d:
	eU = m.G1
	if eU == 0 {
		goto C
	}
	cx = bk
	v = aB
	w = bl
	x = a7
	y = a8
	z = a9
	A = ba
D:
	cy = be
	bm = bf
	aK = bg
	bn = bh
	bo = bi
	al = bj
	k = cx
	f = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = m.G1
	if eV == 0 {
		goto F
	}
	aL = cy
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	H = aL
	aM = bm
	l = bn
	ab = bo
I:
	e2 = m.G1
	if e2 == 0 {
		goto J
	}
	aN = aM
	am = aK
K:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(u == 1) != 0 {
		goto L
	}
	aO = aN
M:
	e7 = m.G1
	if e7 == 0 {
		goto N
	}
	cE = aO
	cF = ab
O:
	cG = cE
	cH = am
	h = cF
P:
	e9 = m.G1
	if e9 == 0 {
		goto Q
	}
	an = cG
	I = cH
	ac = al
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	cM = H
	cN = an
	cO = I
	B = l
	C = ac
T:
	ad = cM
	bp = cN
	i = cO
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = m.G1
	if fc == 0 {
		goto U
	}
	ae = bp
V:
	fe = m.G1
	if fe == 0 {
		goto W
	}
	ao = ad
X:
	fg = m.G1
	if ao != 0 {
		goto Y
	}
	cQ = 1
Z:
	if cQ != 0 {
		goto aa
	}
	D = ao
ab:
	fl = m.G1
	if fl == 0 {
		goto ac
	}
	aQ = ae
ad:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(u == 3) != 0 {
		goto ae
	}
	bD = D
af:
	fR = m.G1
	if fR == 0 {
		F = bD
		o = aQ
		p = i
		q = B
		r = C
		s = f
		goto a
	}
	bE = bD
	c9 = aQ
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
	aS = bE
	db = c9
	dc = i
	dd = B
	aq = C
ai:
	fV = m.G1
	if fV == 0 {
		goto aj
	}
	de = db
	df = dc
	dg = dd
ak:
	dh = aS
	ar = de
	aU = df
	bG = dg
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = m.G1
	if fX == 0 {
		goto am
	}
	J = dh
	aV = bG
an:
	fY = m.G1
	if fY == 0 {
		goto ao
	}
	aW = aU
	bI = aV
ap:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(u == 4) != 0 {
		goto aq
	}
ar:
	aX = aW
	aY = bI
c:
	f4 = m.G1
	if f4 == 0 {
		goto as
	}
	bK = ar
	bL = aX
	bM = aY
at:
	f5 = m.G1
	if f5 == 0 {
		F = J
		o = bK
		p = bL
		q = bM
		r = aq
		s = f
		goto a
	}
	dk = J
	dl = bK
	dm = bL
	dn = bM
	do = aq
au:
	f6 = m.G1
	if f6 == 0 {
		goto av
	}
	dq = dl
	dr = do
aw:
	aZ = dk
	E = dq
	a0 = dm
	as = dn
	n = dr
f:
	f7 = m.G1
	if f7 == 0 {
		goto ax
	}
	a5 = aZ
	bX = E
	bY = a0
	bZ = as
	b0 = f
ay:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(u == 5) != 0 {
		goto az
	}
aA:
	F = a5
	o = bX
	p = bY
	q = bZ
	r = n
	s = b0
a:
	gM = m.G1
	if gM == 0 {
		goto aB
	}
	dY = F
	dZ = o
	d0 = p
	d1 = q
	d2 = h
	d3 = r
	d4 = s
aC:
	gN = m.G1
	if gN == 0 {
		goto aD
	}
	d5 = dY
	d6 = dZ
	d7 = d0
	d8 = d1
	b6 = d2
	d9 = d3
	ea = d4
aE:
	gO = m.G1
	if gO == 0 {
		goto aF
	}
aG:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(u == 6) != 0 {
		goto aH
	}
aI:
	gR = m.G1
	if gR == 0 {
		goto aJ
	}
	m.StepsLeft = b
	return
l:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 80
	ef = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+20))
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = *(*int32)(unsafe.Add(a, uint32(c)+28))
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(c)+48))
	es = *(*int32)(unsafe.Add(a, uint32(c)+52))
	et = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = eg
	aa = ez
	j = eh
	b7 = ei
	av = ej
	b8 = ek
	aw = el
	a6 = em
	b9 = en
	ax = eo
	ay = ep
	ca = eq
	cb = er
	az = es
	cc = et
	cd = eu
	a7 = ev
	a8 = ew
	a9 = ex
	ba = ey
	goto m
b:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = Z
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Y
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 80
	m.StepsLeft = b
	return
n:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	u = eG
	goto o
p:
	eI = m.G0
	ce = eI - 16
	m.G0 = ce
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = t + 4
	bb = *(*int32)(unsafe.Add(a, uint32(cf)))
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	cg = *(*int32)(unsafe.Add(a, uint32(bb+68)))
	aA = base.B2i32(cg == 0)
	ag = cg
	g = ce
	G = bb
	aB = eJ
	aC = eK
	bc = cf
	goto q
r:
	if aA != 0 {
		be = aA
		bf = av
		bg = ag
		bh = aw
		bi = a6
		bj = ax
		bk = ay
		bl = az
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	eM = base.B2i32(aD == 0)
	if aD == 0 {
		be = eM
		bf = av
		bg = ag
		bh = aw
		bi = aD
		bj = ax
		bk = ay
		bl = az
		goto d
	}
	ch = 8
	ci = 0
	aE = aa + 1
	cj = aD
	aF = G + 68
	goto s
u:
	cm = *(*int32)(unsafe.Add(a, uint32(ah+ai)))
	aI = cm
	aj = base.B2i32(cm == 0)
	goto v
w:
	cn = eO
	goto x
y:
	eP = m.G1
	co = 0
	if base.B2i32(eP == co)|base.B2i32(u == co) != 0 {
		goto aK
	}
aL:
	eR = m.G1
	if eR != 0 {
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aF)))
	eS = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = cp
	cr = eS
aN:
	bd = cq
	ak = cr
	goto z
aK:
	m.StepsLeft = b - 1
	Fn5572(m, aI, aE, j)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		K = ah
		L = aG
		N = ai
		O = aE
		P = aH
		Q = aF
		R = aI
		S = G
		T = aB
		U = aj
		V = a7
		W = a8
		X = a9
		Y = ba
		Z = 0
		goto b
	}
	goto aL
aM:
	cq = ai
	cr = aH
	goto aN
A:
	cs = ah + 24
	aJ = aG + 1
	ct = base.B2i32(uint32(aJ) < uint32(ak))
	if uint32(aJ) < uint32(ak) {
		ah = cs
		aG = aJ
		ai = bd
		aH = ak
		ck = ct
		cl = aj
		goto t
	}
	cu = cs
	cv = aJ
	cw = ct
	goto B
C:
	cx = 0
	v = G + 86
	w = aB & 2097152
	x = aC + 4
	y = aa + 1
	z = G + 88
	A = G + 80
	goto D
F:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eW&128 == 0 {
		goto aO
	}
	eY = *(*int32)(unsafe.Add(a, uint32(A)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+24)))
	cz = eZ
aP:
	aL = base.B2i32(uint32(cz) <= uint32(k))
	goto G
aO:
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	cz = eX & 8191
	goto aP
H:
	if aL != 0 {
		dY = aL
		dZ = bm
		d0 = aK
		d1 = bn
		d2 = bo
		d3 = al
		d4 = f
		goto aC
	}
	cA = k << 2
	cB = aC + cA
	e1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	H = cA
	aM = base.B2i32(w == 0)
	l = cB
	ab = e1
	goto I
J:
	if aM != 0 {
		cG = aM
		cH = aK
		h = ab
		goto P
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[65]))
	aN = e3
	am = g + 12
	goto K
L:
	m.StepsLeft = b - 1
	e5 = Fn7354(m, aN, ab, am)
	a = m.M
	b = m.StepsLeft
	cC = 1
	e6 = m.G1
	if e6 == cC {
		K = H
		L = aN
		N = am
		O = l
		P = ab
		Q = al
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = cC
		goto b
	}
	aO = e5
	goto M
N:
	if aO == 0 {
		d5 = H
		d6 = aO
		d7 = am
		d8 = l
		b6 = ab
		d9 = al
		ea = f
		goto aE
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD
	cF = e8
	goto O
Q:
	an = h
	I = h - 1
	ac = 0
	goto R
S:
	switch I {
	case 0:
		aZ = H
		E = an
		a0 = I
		as = l
		n = ac
		goto f
	default:
		aS = H
		db = an
		dc = I
		dd = l
		aq = ac
		goto ai
	case 2:
		dk = H
		dl = an
		dm = I
		dn = l
		do = ac
		goto au
	case 27, 29, 31:
		cI = ac
		goto g
	case 28, 30:
		goto aQ
	case 79:
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bc)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK+86))))
	cM = t
	cN = cL
	cO = 0
	B = cL & 32
	C = cK + 108
	goto T
g:
	cJ = l + 8
	fb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aZ = cJ
	E = fb
	a0 = I
	as = l
	n = cI
	goto f
aQ:
	cI = 1
	goto g
U:
	if B != 0 {
		goto aR
	}
	cP = t
aS:
	ae = base.B2i32(cP != ad)
	goto V
aR:
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	cP = fd
	goto aS
W:
	if ae != 0 {
		bE = ad
		c9 = ae
		goto ag
	}
	if uint32(i) <= uint32(aa) {
		F = ad
		o = ae
		p = i
		q = B
		r = C
		s = f
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, _consts[66]))
	ao = ff
	goto X
Y:
	cQ = fg
	goto Z
aa:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(u == 2) != 0 {
		goto aT
	}
	bq = ao
aU:
	fk = m.G1
	if fk == 0 {
		goto aV
	}
aW:
	D = bq
	goto ab
aT:
	m.StepsLeft = b - 1
	fi = Fn7829(m, 16891999, 5)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		K = ao
		L = ae
		N = i
		O = B
		P = h
		Q = C
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 2
		goto b
	}
	bq = fi
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[66])) = bq
	goto aW
ac:
	br = 0
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= br {
		bw = br
		goto h
	}
	if 174 < uint32(D) {
		goto aX
	}
	aP = D
aY:
	cR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cS = 2
	cT = cR + bs<<(uint(cS)%32)
	cU = 1
	cV = bs - cU
	bt = aP & cV
	cW = *(*int32)(unsafe.Add(a, uint32(cT+bt<<(uint(cS)%32))))
	if aP != int32(uint32(cW)>>(uint(cU)%32)) {
		goto aZ
	}
	c1 = bt
a0:
	fm = *(*int32)(unsafe.Add(a, uint32(cR+c1<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = fm
	bw = 1
h:
	c2 = 0
	c3 = base.B2i32(bw == c2)
	if c3 == c2 {
		goto a1
	}
	c4 = c3
a2:
	aQ = c4
	goto ad
aX:
	aP = int32(uint32(D) >> 4)
	goto aY
aZ:
	cX = bt
	bu = 1
	cY = cW
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY&1 == 0 {
		bw = br
		goto h
	}
	cZ = 1
	bv = (cX + bu) & cV
	c0 = *(*int32)(unsafe.Add(a, uint32(cT+bv<<2)))
	if aP != int32(uint32(c0)>>(uint(cZ)%32)) {
		cX = bv
		bu = bu + cZ
		cY = c0
		goto a3
	}
	c1 = bv
	goto a0
a1:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bx != 0 {
		F = D
		o = bx
		p = i
		q = B
		r = C
		s = f
		goto a
	}
	c4 = bx
	goto a2
ae:
	fo = m.G1
	if fo == 2 {
		goto a4
	}
	bz = j
	ap = D
	bA = 1
a5:
	fw = m.G1
	if fw == 2 {
		goto a6
	}
	c5 = 0
a7:
	fD = m.G1
	if fD == 0 {
		goto a8
	}
	bB = ap
a9:
	fE = m.G1
	c7 = 0
	if base.B2i32(fE == c7)|base.B2i32(c5 == c7) != 0 {
		goto ba
	}
bb:
	fG = m.G1
	if fG == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fQ = m.G1
	if fQ == 1 {
		K = D
		L = aQ
		N = i
		O = B
		P = h
		Q = C
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 3
		goto b
	}
	bD = c8
	goto af
a4:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(by)))
	fu = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = ft
	ap = fu
	bA = fv
	goto a5
bd:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bz
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bA
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	c8 = 0
	goto i
a6:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	c5 = fC
	goto a7
a8:
	if 174 < uint32(ap) {
		goto be
	}
	c6 = ap
bf:
	bB = c6
	goto a9
be:
	c6 = int32(uint32(ap) >> 4)
	goto bf
ba:
	m.StepsLeft = b - 1
	Fn7866(m, bz, bB, bA)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bd
	}
	goto bb
bc:
	c8 = 1
	goto i
ah:
	da = 0
	aR = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+86))))
	if fT&32 != da {
		fU = *(*int32)(unsafe.Add(a, uint32(aR+104)))
		ad = fU
		bp = aR
		i = i + 1
		goto e
	}
	ad = da
	bp = aR
	i = i + 1
	goto e
aj:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[67]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[68]))))
	fW = base.B2i32(aT == 0)
	if aT == 0 {
		F = aS
		o = fW
		p = aT
		q = bF + 17965744
		r = aq
		s = f
		goto a
	}
	de = aS + x
	df = aT
	dg = bF + 17965745
	goto ak
am:
	J = bG
	aV = base.B2i32(aU&255 != 83)
	goto an
ao:
	if aV != 0 {
		aX = aU
		aY = aV
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ar)))
	fZ = base.B2i32(af == 0)
	if af == 0 {
		aX = af
		aY = fZ
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+84))))
	bH = f1&31 - 1
	switch bH {
	case 0, 2:
		aX = af
		aY = bH
		goto c
	default:
	}
	aW = af
	bI = bH
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5572(m, aW, y, j)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		K = J
		L = ar
		N = aW
		O = bI
		P = h
		Q = aq
		R = k
		S = f
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 4
		goto b
	}
	goto ar
as:
	di = ar + 4
	dj = J + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bJ != 0 {
		dh = J
		ar = di
		aU = bJ
		bG = dj
		goto al
	}
	bK = di
	bL = bJ
	bM = dj
	goto at
av:
	dp = 1
	dq = dp
	dr = dp
	goto aw
ax:
	if uint32(E) <= uint32(aa) {
		F = aZ
		o = E
		p = a0
		q = as
		r = n
		s = f
		goto a
	}
	ds = base.B2i32(E == 1)
	if ds == 0 {
		goto bg
	}
	dx = t
	dy = ds
	dz = f
bh:
	gc = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+104)))
	dA = gd
	bO = dy
	bP = dz
bi:
	dB = 4
	dC = *(*int32)(unsafe.Add(a, uint32(dA+dB)))
	ge = *(*int32)(unsafe.Add(a, uint32(dC+24)))
	dD = 8
	gf = *(*int32)(unsafe.Add(a, uint32(dC+dD)))
	bQ = *(*int32)(unsafe.Add(a, uint32(as+dB)))
	at = *(*int32)(unsafe.Add(a, uint32(ge+(gf-bQ)<<2+dD)))
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if bS <= bR {
		bW = bR
		goto j
	}
	if 174 < uint32(at) {
		goto bj
	}
	a3 = at
bk:
	dE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dF = 2
	dG = dE + bS<<(uint(dF)%32)
	dH = 1
	dI = bS - dH
	bT = a3 & dI
	dJ = *(*int32)(unsafe.Add(a, uint32(dG+bT<<(uint(dF)%32))))
	if a3 != int32(uint32(dJ)>>(uint(dH)%32)) {
		goto bl
	}
	dO = bT
bm:
	gg = *(*int32)(unsafe.Add(a, uint32(dE+dO<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = gg
	bW = 1
j:
	dP = 0
	dQ = base.B2i32(bW == dP)
	if dQ == dP {
		goto bn
	}
	dT = dQ
bo:
	a5 = at
	bX = dT
	bY = bO
	bZ = bQ
	b0 = bP
	goto ay
bg:
	bN = E & 1
	dt = t
	du = E & -2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(dt+dv)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+104)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f9+dv)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(a1+86))))
	if ga&32 != 0 {
		goto bq
	}
	a2 = 0
br:
	dw = du - 2
	if dw != 0 {
		dt = a2
		du = dw
		goto bp
	}
	if bN == 0 {
		dA = a2
		bO = a1
		bP = bN
		goto bi
	}
	dx = a2
	dy = a1
	dz = bN
	goto bh
bq:
	gb = *(*int32)(unsafe.Add(a, uint32(a1+104)))
	a2 = gb
	goto br
bj:
	a3 = int32(uint32(at) >> 4)
	goto bk
bl:
	dK = bT
	bU = 1
	dL = dJ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dL&1 == 0 {
		bW = bR
		goto j
	}
	dM = 1
	bV = (dK + bU) & dI
	dN = *(*int32)(unsafe.Add(a, uint32(dG+bV<<2)))
	if a3 != int32(uint32(dN)>>(uint(dM)%32)) {
		dK = bV
		bU = bU + dM
		dL = dN
		goto bs
	}
	dO = bV
	goto bm
bn:
	dR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = 0
	dS = base.B2i32(n&base.B2i32(dR == a4) == a4)
	if n&base.B2i32(dR == a4) == a4 {
		F = at
		o = dS
		p = bO
		q = bQ
		r = n
		s = bP
		goto a
	}
	dT = dS
	goto bo
az:
	gi = m.G1
	if gi == 2 {
		goto bt
	}
	b2 = j
	au = a5
	b3 = n
bu:
	gr = m.G1
	if gr == 2 {
		goto bv
	}
	dU = 0
bw:
	gy = m.G1
	if gy == 0 {
		goto bx
	}
	b4 = au
by:
	gz = m.G1
	dW = 0
	if base.B2i32(gz == dW)|base.B2i32(dU == dW) != 0 {
		goto bz
	}
bA:
	gB = m.G1
	if gB == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gL = m.G1
	if gL == 1 {
		K = a5
		L = bX
		N = bY
		O = bZ
		P = h
		Q = n
		R = k
		S = b0
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 5
		goto b
	}
	goto aA
bt:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 12
	gm = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(b1)))
	gp = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b2 = gn
	au = gp
	b3 = gq
	goto bu
bB:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b3
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 12
	goto k
bv:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	dU = gx
	goto bw
bx:
	if 174 < uint32(au) {
		goto bC
	}
	dV = au
bD:
	b4 = dV
	goto by
bC:
	dV = int32(uint32(au) >> 4)
	goto bD
bz:
	m.StepsLeft = b - 1
	Fn7866(m, b2, b4, b3)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bB
	}
	goto bA
aB:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[69]))))
	cy = dX
	bm = o
	aK = p
	bn = q
	bo = h
	al = r
	k = k + dX
	f = s
	goto E
aD:
	m.G0 = g + 16
	m.StepsLeft = b
	return
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3907(m, 16834531, g)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		K = d5
		L = d6
		N = d7
		O = d8
		P = b6
		Q = d9
		R = k
		S = ea
		T = v
		U = w
		V = x
		W = y
		X = z
		Y = A
		Z = 6
		goto b
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5627(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, gn, gp, gq, gr, gs, E, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, d, I, dX, aO, T, ap, F, x, bX, B, z, t, gF int32
	var gG, gH, gI, gJ, gK, gL, f, gM, gN, dY, c, gO, dZ, gP, gQ, e int32
	var gR, gS, gT, gU, gV, gW, aq, gX, gY, gZ, g0, g1, d0, bY, d1, d2 int32
	var bZ, g2, g3, g4, g5, g6, g7, g8, aP, g9, ha, b0, hb, hc, ar, U int32
	var as, aQ, hd, d3, he, d4, hf, hg, b1, hh, aR, hi, aS, hj, hk, hl int32
	var hm, hn, ho, aT, hp, hq, hr, hs, aU, b2, b3, b4, ht, hu, hv, hw int32
	var hx, hy, hz, hA, d5, d6, hB, hC, d7, hD, hE, hF, hG, hH, hI, hJ int32
	var aV, hK, hL, hM, d8, d9, hN, V, hO, b5, hP, ea, hQ, hR, b6, hS int32
	var hT, hU, eb, aW, hV, b7, b8, b9, ca, cb, hW, hX, hY, hZ, h0, h1 int32
	var at, h2, h3, h4, ec, ed, h5, aX, h6, cc, cd, u, h7, au, h8, h9 int32
	var ia, ib, ic, W, id, ie, ig, ih, ii, ij, aY, aZ, ce, cf, cg, ch int32
	var ik, il, im, in, io, ip, iq, ci, ir, ee, is, it, a0, iu, iv, ef int32
	var cj, eg, eh, ei, O, av, a1, ck, ej, ek, iw, el, ix, iy, iz, em int32
	var cl, iA, en, eo, ep, eq, er, es, et, iB, iC, iD, iE, iF, iG, X int32
	var iH, iI, iJ, eu, iK, cm, iL, iM, iN, aw, a2, iO, cn, a3, Y, iP int32
	var Z, iQ, iR, iS, iT, iU, aa, iV, iW, iX, iY, iZ, i0, ab, co, ev int32
	var ew, a4, a5, i1, i2, i3, i4, i5, i6, i7, a6, i8, i9, ex, ey, a7 int32
	var ax, ja, ez, jb, jc, a8, jd, ay, je, jf, eA, jg, a9, jh, eB, cp int32
	var cq, ji, jj, jk, jl, jm, eC, eD, jn, jo, jp, cr, cs, ct, cu, cv int32
	var jq, jr, js, jt, ju, jv, ac, jw, jx, jy, jz, jA, eE, ba, az, jB int32
	var cw, jC, jD, jE, jF, jG, ad, jH, jI, jJ, jK, jL, jM, cx, cy, cz int32
	var bb, eF, eG, jN, jO, jP, jQ, jR, jS, jT, eH, jU, jV, cA, eI, cB int32
	var cC, jW, eJ, jX, jY, eK, jZ, j0, j1, j2, j3, j4, j5, ae, j6, j7 int32
	var j8, eL, j9, eM, ka, eN, eO, kb, v, A, cD, kc, kd, ke, K, kf int32
	var af, kg, kh, ki, kj, kk, aA, kl, km, kn, ko, kp, L, cE, cF, aB int32
	var eP, kq, kr, ks, kt, ku, kv, kw, cG, kx, ag, ky, kz, eQ, eR, eS int32
	var bc, bd, kA, cH, eT, kB, eU, kC, kD, kE, eV, kF, eW, eX, eY, be int32
	var bf, kG, eZ, kH, kI, e0, e1, e2, kJ, kK, kL, kM, kN, kO, aC, kP int32
	var kQ, kR, e3, kS, cI, kT, cJ, kU, kV, kW, kX, kY, bg, kZ, k0, k1 int32
	var k2, bh, aD, e4, cK, k3, k4, k5, k6, k7, k8, k9, cL, la, lb, e5 int32
	var y, lc, e6, ld, le, cM, lf, e7, cN, e8, lg, lh, e9, cO, bi, li int32
	var lj, fa, lk, fb, ll, fc, fd, fe, ff, lm, ln, lo, lp, lq, lr, bj int32
	var ls, lt, lu, fg, lv, G, lw, bk, lx, ly, lz, lA, lB, bl, lC, lD int32
	var lE, lF, C, fh, ah, fi, lG, lH, lI, lJ, lK, lL, lM, cP, lN, ai int32
	var R, lO, lP, fj, fk, cQ, aE, aF, lQ, bm, cR, cS, lR, fl, lS, lT int32
	var fm, lU, fn, cT, lV, fo, fp, cU, bn, cV, cW, lW, aG, bo, bp, bq int32
	var lX, fq, lY, lZ, fr, fs, ft, fu, fv, l2, l3, l4, l5, l6, l7, br int32
	var l8, l9, ma, fw, mb, J, mc, fx, md, me, mf, mg, mh, cX, mi, mj int32
	var mk, bs, S, fy, ml, mm, mn, mo, mp, mq, mr, bt, ms, mt, cY, D int32
	var mu, fz, cZ, mv, fA, mw, mx, bu, my, mz, mA, bv, mB, mC, fB, mD int32
	var c0, mE, bw, c1, mF, mG, mH, fC, mI, c2, c3, c4, mJ, mK, mL, mM int32
	var mN, mO, c5, mP, mQ, mR, fD, mS, N, mT, mU, mV, aH, mW, mX, aj int32
	var fE, mY, fF, fG, mZ, m0, m1, m2, m3, bx, m4, m5, m6, m7, by, bz int32
	var bA, c6, m8, m9, na, nb, nc, nd, ne, c7, nf, fH, ng, nh, c8, fI int32
	var ni, c9, nj, nk, fJ, nl, fK, nm, fL, fM, fN, nn, no, np, nq, nr int32
	var ns, bB, nt, nu, nv, fO, nw, ak, nx, ny, nz, aI, nA, nB, nC, bC int32
	var nD, nE, nF, fP, da, bD, db, dc, nG, aJ, nH, nI, nJ, nK, nL, P int32
	var nM, nN, nO, nP, nQ, nR, nS, nT, aK, dd, bE, de, df, dg, dh, di int32
	var nU, nV, nW, nX, nY, nZ, n0, aL, n1, fQ, n2, n3, dj, n4, fR, n5 int32
	var aM, al, aN, n6, n7, fS, bF, n8, n9, fT, oa, bG, ob, oc, od, dk int32
	var oe, dl, of, og, fU, oh, bH, bI, bJ, bK, oi, oj, ok, ol, om, on int32
	var Q, oo, op, oq, fV, or, fW, os, dm, dn, do, dp, dq, dr, ds, dt int32
	var ot, bL, ou, ov, ow, ox, oy, du, oz, oA, oB, am, fX, fY, oC, oD int32
	var oE, oF, oG, oH, oI, fZ, oJ, oK, oL, f0, oM, dv, dw, f1, oN, oO int32
	var dx, oP, f2, f3, oQ, oR, oS, oT, oU, oV, oW, oX, oY, dy, oZ, o0 int32
	var o1, o2, o3, f4, o4, f5, f6, an, f7, dz, bM, bN, bO, bP, bQ, o5 int32
	var o6, f8, o7, bR, bS, o8, f9, dA, ga, gb, bT, bU, dB, dC, o9, pa int32
	var dD, dE, dF, dG, pb, pc, pd, gc, pe, dH, dI, dJ, dK, bV, dL, dM int32
	var dN, dO, dP, pf, bW, pg, ph, pi, pj, pk, dQ, pl, pm, pn, ao, gd int32
	var ge, po, pp, pq, pr, ps, pt, pu, gf, pv, pw, px, gg, py, dR, dS int32
	var gh, pz, pA, dT, pB, gi, gj, pC, pD, pE, pF, pG, pH, pI, pJ, pK int32
	var dU, pL, pM, pN, pO, pP, pQ, dV, pR, pS, pT, pU, pV, pW, pX, pY int32
	var dW, pZ, p0, p1, p2, p3, p4, p5, p6, gk, p7, p8, p9, qa, qb, qc int32
	var qd, gl, qe, qf, qg, qh, qi, qj, qk, g, h, i, j, k, l, n int32
	var o, p, q, r, s, ql, qm, qn, qo, qp, qq, H, qr, qs, qt int32
	var gm int64
	_, _, _ = oc, oQ, pC
	w = 0
	gn = m.G1
	if gn == 2 {
		goto G
	}
	d = l0
	I = l1
	dX = w
	aO = w
	T = w
	ap = w
	F = w
	x = w
	bX = w
	B = w
	z = w
	t = w
H:
	gF = m.G1
	if gF == 2 {
		goto I
	}
	f = w
J:
	gM = m.G1
	if gM == 0 {
		goto K
	}
	c = dX
L:
	gO = m.G1
	dZ = 0
	if base.B2i32(gO == dZ)|base.B2i32(f == dZ) != 0 {
		goto M
	}
	e = bX
N:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	aX = aO
P:
	h6 = m.G1
	if h6 == 0 {
		goto Q
	}
	cd = aX
	u = ap
R:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
	cm = cd
T:
	iL = m.G1
	if iL == 0 {
		goto U
	}
	aw = cm
	a2 = T
V:
	iO = m.G1
	if iO == 0 {
		goto W
	}
	a3 = I
	Y = a2
X:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
Z:
	jA = m.G1
	if jA == 0 {
		goto aa
	}
	ba = a3
	az = aw
ab:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
	eM = ba
ad:
	ka = m.G1
	if ka == 0 {
		goto ae
	}
	v = eM
	A = az
	cD = Y
af:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
	K = cD
ah:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	cI = F
aj:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	G = cI
al:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
	J = B
an:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
	N = z
ap:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 10) != 0 {
		goto aq
	}
	aH = K
ar:
	mW = m.G1
	mX = m.G1
	if mX != 0 {
		goto as
	}
	aj = aH & -3
at:
	if aj != 0 {
		goto au
	}
	fE = 1
av:
	if fE != 0 {
		goto aw
	}
	da = A
	bD = aH
	db = aj
	dc = t
ax:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(f == 15) != 0 {
		goto ay
	}
	fW = da
az:
	os = m.G1
	if os == 0 {
		goto aA
	}
aB:
	dm = v
	dn = fW
	do = bD
	dp = G
	dq = db
	dr = J
	ds = N
	dt = dc
aC:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(f == 16) != 0 {
		goto aD
	}
aE:
	o3 = m.G1
	if o3 == 0 {
		goto aF
	}
	f5 = dm
aG:
	f6 = f5
	an = dn
	f7 = do
	dz = u
	bM = dp
	bN = dq
	bO = dr
	bP = ds
	bQ = dt
aH:
	o5 = m.G1
	if o5 == 0 {
		goto aI
	}
	bR = f6
	bS = f7
aJ:
	o8 = m.G1
	if o8 == 0 {
		goto aK
	}
	bT = d
	bU = bR
	dB = bS
	dC = dz
aL:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(f == 17) != 0 {
		goto aM
	}
aN:
	dD = bT
	dE = bU
	dF = dB
	dG = dC
aO:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(f == 18) != 0 {
		goto aP
	}
	gc = dD
aQ:
	pe = m.G1
	if pe == 0 {
		goto aR
	}
	dH = gc
	dI = dE
	dJ = an
	dK = dF
	bV = dG
	dL = bM
	dM = bN
	dN = bO
	dO = bP
	dP = bQ
aS:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(f == 19) != 0 {
		goto aT
	}
aU:
	pP = m.G1
	if pP == 0 {
		goto aV
	}
	dV = dH
aW:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(f == 20) != 0 {
		goto aX
	}
aY:
	qk = m.G1
	if qk == 0 {
		goto aZ
	}
	m.StepsLeft = b
	return
G:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 48
	gs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(E)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(E)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(E)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(E)+44))
	gE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = gt
	I = gE
	dX = gu
	aO = gw
	T = gv
	ap = gx
	F = gy
	x = gz
	bX = gA
	B = gB
	z = gC
	t = gD
	goto H
a:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = s
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = r
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 48
	m.StepsLeft = b
	return
I:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	f = gL
	goto J
K:
	gN = m.G0
	dY = gN - 192
	m.G0 = dY
	c = dY
	goto L
M:
	m.StepsLeft = b - 1
	gP = Fn3250(m)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		g = d
		h = I
		i = aO
		j = T
		k = ap
		l = F
		n = x
		o = bX
		p = B
		q = z
		r = t
		s = 0
		goto a
	}
	e = gP
	goto N
O:
	gS = m.G1
	if gS == 2 {
		goto a0
	}
	d0 = w
	bY = I
	d1 = w
	d2 = w
	bZ = w
a1:
	g2 = m.G1
	if g2 == 2 {
		goto a2
	}
	aP = w
a3:
	g9 = m.G1
	if g9 == 0 {
		goto a4
	}
	ar = d0
	U = bY
	as = d1
	aQ = d2
a5:
	hd = m.G1
	if ar != 0 {
		goto a6
	}
	d3 = 1
a7:
	if d3 != 0 {
		goto a8
	}
	aR = ar
a9:
	hi = m.G1
	if hi != 0 {
		goto ba
	}
	aS = aQ + 12
bb:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(aP == 1) != 0 {
		goto bc
	}
	V = aR
bd:
	hO = m.G1
	if hO != 0 {
		goto be
	}
	b5 = base.B2i32(V == 0)
bf:
	hP = m.G1
	if hP == 0 {
		goto bg
	}
	b6 = U
bh:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(aP == 2) != 0 {
		goto bi
	}
	eb = b6
bj:
	aW = eb
c:
	hV = m.G1
	if hV == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = 1
	h5 = m.G1
	if h5 == ed {
		g = d
		h = I
		i = aO
		j = T
		k = ap
		l = F
		n = x
		o = e
		p = B
		q = z
		r = t
		s = ed
		goto a
	}
	aX = ec
	goto P
a0:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 20
	gW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(aq)))
	gY = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d0 = g1
	bY = gX
	d1 = gY
	d2 = gZ
	bZ = g0
	goto a1
d:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = cb
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b8
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ca
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 20
	ec = 0
	goto i
a2:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	aP = g8
	goto a3
a4:
	ha = m.G0
	b0 = ha - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bY
	hb = *(*int32)(unsafe.Add(a, _consts[70]))
	hc = *(*int32)(unsafe.Add(a, _consts[71]))
	ar = hc
	U = 0
	as = hb
	aQ = b0
	goto a5
a6:
	d3 = hd
	goto a7
a8:
	he = m.G1
	d4 = 0
	if base.B2i32(he == d4)|base.B2i32(aP == d4) != 0 {
		goto bl
	}
	b1 = ar
bm:
	hh = m.G1
	if hh == 0 {
		goto bn
	}
bo:
	aR = b1
	goto a9
bl:
	m.StepsLeft = b - 1
	hf = Fn7829(m, 16831463, 9)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		b7 = ar
		b8 = U
		b9 = as
		ca = bZ
		cb = 0
		goto d
	}
	b1 = hf
	goto bm
bn:
	*(*int32)(unsafe.Add(a, _consts[71])) = b1
	goto bo
ba:
	aS = bZ
	goto bb
bc:
	hk = m.G1
	if hk == 2 {
		goto bp
	}
	aU = as
	b2 = aR
	b3 = 1
	b4 = aS
bq:
	ht = m.G1
	hu = m.G1
	if hu == 2 {
		goto br
	}
	d5 = 0
bs:
	if base.B2i32(ht == 0)|base.B2i32(d5 == 0) != 0 {
		goto bt
	}
	d7 = aU
bu:
	hD = m.G1
	if hD == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d9 = 1
	hN = m.G1
	if hN == d9 {
		b7 = aR
		b8 = U
		b9 = as
		ca = aS
		cb = d9
		goto d
	}
	V = d8
	goto bd
bp:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 16
	ho = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	hq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = hp
	b2 = hq
	b3 = hr
	b4 = hs
	goto bq
bw:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = d6
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = b4
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 16
	d8 = 0
	goto j
br:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	d5 = hA
	goto bs
bt:
	d6 = 0
	m.StepsLeft = b - 1
	hB = Fn8528(m, aU, b2, b3, b4, 10, d6)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto bw
	}
	d7 = hB
	goto bu
bv:
	d8 = d7
	goto j
be:
	b5 = as
	goto bf
bg:
	if b5 != 0 {
		aW = U
		goto c
	}
	if V&3 != 0 {
		aW = U
		goto c
	}
	ea = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(V+4)))
	hR = *(*int32)(unsafe.Add(a, _consts[70]))
	if hQ != hR {
		aW = ea
		goto c
	}
	b6 = ea
	goto bh
bi:
	m.StepsLeft = b - 1
	hT = Fn5554(m, V)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		b7 = V
		b8 = b6
		b9 = b5
		ca = aS
		cb = 2
		goto d
	}
	eb = hT
	goto bj
bk:
	m.G0 = aQ + 16
	ec = aW
	goto i
Q:
	if aX != 0 {
		f6 = I
		an = aX
		f7 = T
		dz = ap
		bM = F
		bN = x
		bO = B
		bP = z
		bQ = t
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc
	cd = cc
	u = cc
	goto R
S:
	au = 0
	h8 = m.G1
	if h8 == 2 {
		goto bx
	}
	aY = u
	aZ = I
	ce = au
	cf = au
	cg = au
	ch = au
by:
	ik = m.G1
	if ik == 2 {
		goto bz
	}
	ci = au
bA:
	ir = m.G1
	ee = 0
	if base.B2i32(ir == ee)|base.B2i32(ci == ee) != 0 {
		goto bB
	}
	a0 = cf
bC:
	iu = m.G1
	iv = m.G1
	if iv != 0 {
		goto bD
	}
	ef = aY + 8
	cj = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = 28
	eh = cj - eg
	ei = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	O = cj
	av = ei
	a1 = eh
	ck = ef
	ej = base.B2i32(uint32(ei+eg) < uint32(eh))
bE:
	if ej != 0 {
		goto bF
	}
	ek = 1
bG:
	if ek != 0 {
		goto bH
	}
bI:
	iz = m.G1
	if iz == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iK = m.G1
	if iK == 1 {
		g = d
		h = I
		i = cd
		j = T
		k = u
		l = F
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 2
		goto a
	}
	cm = eu
	goto T
bx:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 24
	ic = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(W)))
	ie = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aY = id
	aZ = ij
	ce = ie
	cf = ig
	cg = ih
	ch = ii
	goto by
l:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = et
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eo
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = es
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 24
	eu = 0
	goto k
bz:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ci = iq
	goto bA
bB:
	m.StepsLeft = b - 1
	is = Fn5541(m, aZ)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		eo = aY
		ep = aZ
		eq = ce
		er = cf
		es = ch
		et = 0
		goto l
	}
	a0 = is
	goto bC
bD:
	O = aY
	av = aZ
	a1 = ce
	ck = ch
	ej = cg
	goto bE
bF:
	ek = iu
	goto bG
bH:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(ci == 1) != 0 {
		goto bK
	}
bL:
	iy = m.G1
	if iy == 0 {
		goto bM
	}
	goto bI
bK:
	m.StepsLeft = b - 1
	Fn8490(m)
	a = m.M
	b = m.StepsLeft
	el = 1
	ix = m.G1
	if ix == el {
		eo = O
		ep = av
		eq = a1
		er = a0
		es = ck
		et = el
		goto l
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	em = 8
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(O-em))) = gm
	cl = 12
	iA = *(*int32)(unsafe.Add(a, uint32(O+cl)))
	en = av + em
	*(*int32)(unsafe.Add(a, uint32(en))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(av))) = gm
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	*(*int32)(unsafe.Add(a, uint32(O-cl))) = en
	*(*int32)(unsafe.Add(a, uint32(O-20))) = a0
	*(*int32)(unsafe.Add(a, uint32(O-24))) = av + cl
	*(*int32)(unsafe.Add(a, uint32(ck))) = a1
	*(*int32)(unsafe.Add(a, uint32(O-16))) = iA
	eu = a0
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cm
	iM = *(*int32)(unsafe.Add(a, _consts[72]))
	iN = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aw = iN
	a2 = base.B2i32(iM != 1)
	goto V
W:
	if a2 != 0 {
		v = I
		A = aw
		cD = a2
		goto af
	}
	cn = c + 8
	base.MemoryFill(m, cn, int32(0), int32(176))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 2
	a3 = cn
	Y = cn
	goto X
Y:
	Z = 0
	iQ = m.G1
	if iQ == 2 {
		goto bN
	}
	ab = a3
	co = Z
	ev = Z
	ew = Z
	a4 = Z
	a5 = Z
bO:
	i1 = m.G1
	if i1 == 2 {
		goto bP
	}
	a6 = Z
bQ:
	i8 = m.G1
	if i8 == 0 {
		goto bR
	}
	a7 = ev
	ax = ew
bS:
	ja = m.G1
	ez = 0
	if base.B2i32(ja == ez)|base.B2i32(a6 == ez) != 0 {
		goto bT
	}
	a8 = co
bU:
	jd = m.G1
	if jd == 0 {
		goto bV
	}
	ay = ab
bW:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(a6 == 1) != 0 {
		goto bX
	}
	a9 = a8
bY:
	jh = m.G1
	if jh == 0 {
		goto bZ
	}
	cp = a4
	cq = a5
b0:
	ji = m.G1
	if ji == 0 {
		goto b1
	}
b2:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(a6 == 2) != 0 {
		goto b3
	}
b4:
	jl = m.G1
	if jl == 0 {
		goto b5
	}
b6:
	jm = m.G1
	if jm != 0 {
		goto b7
	}
	eC = 1
b8:
	eD = eC
b9:
	jn = m.G1
	if jn == 0 {
		goto ca
	}
m:
	jo = m.G1
	if jo == 0 {
		goto cb
	}
n:
	jz = m.G1
	if jz == 1 {
		g = d
		h = a3
		i = aw
		j = Y
		k = u
		l = F
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 3
		goto a
	}
	goto Z
bN:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 24
	iU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(aa)))
	iW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = iV
	co = i0
	ev = iW
	ew = iX
	a4 = iY
	a5 = iZ
	goto bO
e:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = cv
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cu
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 24
	goto n
bP:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	a6 = i7
	goto bQ
bR:
	i9 = m.G0
	ex = i9 - 16
	m.G0 = ex
	ey = 0
	base.MemoryFill(m, ab, ey, int32(160))
	a7 = ey
	ax = ex
	goto bS
bT:
	m.StepsLeft = b - 1
	jb = Fn9070(m)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		cr = ab
		cs = co
		ct = a4
		cu = a5
		cv = 0
		goto e
	}
	a8 = jb
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8
	ay = ab + 8
	goto bW
bX:
	m.StepsLeft = b - 1
	jf = Fn9186(m)
	a = m.M
	b = m.StepsLeft
	eA = 1
	jg = m.G1
	if jg == eA {
		cr = ay
		cs = a8
		ct = a4
		cu = a5
		cv = eA
		goto e
	}
	a9 = jf
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9
	m.StepsLeft = b - 1
	eB = Fn5545(m)
	a = m.M
	b = m.StepsLeft
	cp = eB + 1
	cq = eB
	goto b0
b1:
	switch cp {
	case 0:
		goto m
	case 1:
		eD = a7
		goto b9
	case 2:
		goto b6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cq
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3907(m, 16902517, ax)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		cr = ay
		cs = a9
		ct = cp
		cu = cq
		cv = 2
		goto e
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	eC = a7
	goto b8
ca:
	m.StepsLeft = b - 1
	Fn9193(m, a9, eD)
	a = m.M
	b = m.StepsLeft
	goto m
cb:
	jp = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	Fn9192(m, jp, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + 16
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 1
	eE = c + 8
	ba = eE
	az = eE
	goto ab
ac:
	cw = 0
	jC = m.G1
	if jC == 2 {
		goto cc
	}
	cx = 3130
	cy = ba
	cz = 3131
	bb = az
	eF = cw
	eG = cw
cd:
	jN = m.G1
	if jN == 2 {
		goto ce
	}
	eH = cw
cf:
	jU = m.G1
	if jU == 0 {
		goto cg
	}
	cB = eF
	cC = eG
ch:
	jW = m.G1
	eJ = 0
	if base.B2i32(jW == eJ)|base.B2i32(eH == eJ) != 0 {
		goto ci
	}
	eK = bb
cj:
	jZ = m.G1
	if jZ == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j9 = m.G1
	if j9 == 1 {
		g = d
		h = ba
		i = az
		j = Y
		k = u
		l = F
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 4
		goto a
	}
	eM = eL
	goto ad
cc:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 24
	jG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(ad)))
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	cx = jH
	cy = jI
	cz = jJ
	bb = jK
	eF = jM
	eG = jL
	goto cd
cl:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cB
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 24
	eL = 0
	goto o
ce:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	eH = jT
	goto cf
cg:
	jV = m.G0
	cA = jV - 16
	m.G0 = cA
	eI = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = eI
	cB = eI
	cC = cA
	goto ch
ci:
	m.StepsLeft = b - 1
	jX = Fn4043(m, cB, cx, cy, cz, bb)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		goto cl
	}
	eK = jX
	goto cj
ck:
	m.G0 = cC + 16
	eL = eK
	goto o
ae:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+180))
	eO = base.B2i32(eN != 2)
	if eN != 2 {
		dH = d
		dI = eO
		dJ = az
		dK = Y
		bV = u
		dL = F
		dM = x
		dN = B
		dO = z
		dP = t
		goto aS
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c)+176))
	dm = eO
	dn = kb
	do = Y
	dp = F
	dq = x
	dr = B
	ds = z
	dt = t
	goto aC
ag:
	m.StepsLeft = b - 1
	kd = Fn7125(m)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		g = d
		h = v
		i = A
		j = cD
		k = u
		l = F
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 5
		goto a
	}
	K = kd
	goto ah
ai:
	af = 0
	kg = m.G1
	if kg == 2 {
		goto cm
	}
	L = K
	cE = af
	cF = af
	aB = af
	eP = af
cn:
	kq = m.G1
	if kq == 2 {
		goto co
	}
	cG = af
cp:
	kx = m.G1
	if kx != 0 {
		goto cq
	}
	ag = base.B2i32(L == 0)
cr:
	ky = m.G1
	if ky == 0 {
		goto cs
	}
	eS = af
	bc = aB
	bd = ag
ct:
	kA = m.G1
	if kA == 0 {
		goto cu
	}
cv:
	kB = m.G1
	eU = 0
	if base.B2i32(kB == eU)|base.B2i32(cG == eU) != 0 {
		goto cw
	}
cx:
	kD = m.G1
	if kD == 0 {
		goto cy
	}
cz:
	kE = m.G1
	if kE == 0 {
		goto cA
	}
	be = bc
	bf = bd
f:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(cG == 1) != 0 {
		goto cB
	}
cC:
	kI = m.G1
	if kI == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kS = m.G1
	if kS == 1 {
		g = d
		h = v
		i = A
		j = K
		k = u
		l = F
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 6
		goto a
	}
	cI = e3
	goto aj
cm:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 20
	kk = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(aA)))
	km = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	L = kl
	cE = km
	cF = kn
	aB = kp
	eP = ko
	goto cn
q:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = e2
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = e0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 20
	e3 = 0
	goto p
co:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	cG = kw
	goto cp
cq:
	ag = eP
	goto cr
cs:
	if ag != 0 {
		be = aB
		bf = ag
		goto f
	}
	if L&3 != 0 {
		be = aB
		bf = ag
		goto f
	}
	kz = *(*int32)(unsafe.Add(a, uint32(L)))
	if kz&31 != 12 {
		be = aB
		bf = ag
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eR = eQ & -2
	eS = eR
	bc = eQ
	bd = eR
	goto ct
cu:
	cH = eS
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 18072140 {
		goto cz
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cH+52)))
	if eT != 0 {
		cH = eT
		goto cE
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3913(m, bd, 18072140)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		e0 = bc
		e1 = bd
		e2 = 0
		goto q
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	eV = L + 20
	if bc&1 != 0 {
		goto cF
	}
	kF = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = kF
cG:
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX+236))) = cE
	if cF != 0 {
		goto cH
	}
	eY = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(eX+260))) = eY
	e3 = L
	goto p
cF:
	eW = eV
	goto cG
cH:
	eY = 0
	goto cI
cB:
	m.StepsLeft = b - 1
	Fn3914(m, L, 16827742)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	kH = m.G1
	if kH == eZ {
		e0 = be
		e1 = bf
		e2 = eZ
		goto q
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cJ = 0
	kU = m.G1
	if kU == 2 {
		goto cJ
	}
	bh = K
	aD = v
	e4 = cJ
	cK = cJ
cK:
	k3 = m.G1
	if k3 == 2 {
		goto cL
	}
	cL = cJ
cM:
	la = m.G1
	if la == 0 {
		goto cN
	}
	y = e4
cO:
	lc = m.G1
	e6 = 0
	if base.B2i32(lc == e6)|base.B2i32(cL == e6) != 0 {
		goto cP
	}
	cM = cK
cQ:
	lf = m.G1
	if lf == 0 {
		goto cR
	}
	cO = bh
	bi = aD
cS:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(cL == 1) != 0 {
		goto cT
	}
	fb = bi
cU:
	ll = m.G1
	if ll == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lv = m.G1
	if lv == 1 {
		g = d
		h = v
		i = A
		j = K
		k = u
		l = cI
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 7
		goto a
	}
	G = fg
	goto al
cJ:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 16
	kY = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = kZ
	aD = k2
	e4 = k0
	cK = k1
	goto cK
s:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = ff
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = fc
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = fe
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 16
	fg = 0
	goto r
cL:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	cL = k9
	goto cM
cN:
	lb = m.G0
	e5 = lb - 96
	m.G0 = e5
	y = e5
	goto cO
cP:
	m.StepsLeft = b - 1
	ld = Fn7092(m, aD)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		fc = bh
		fd = aD
		fe = cK
		ff = 0
		goto s
	}
	cM = ld
	goto cQ
cR:
	e7 = y + 4
	cN = 0
	base.MemoryFill(m, e7, cN, int32(72))
	*(*int64)(unsafe.Add(a, uint32(y)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = 30
	e8 = -1
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = e8
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = e8
	lg = *(*int32)(unsafe.Add(a, _consts[41]))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+540)))
	*(*uint16)(unsafe.Add(a, uint32(y)+72)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = lh
	*(*int32)(unsafe.Add(a, uint32(y)+92)) = cM
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = aD
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = bh
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = e7
	e9 = y + 76
	cO = e9
	bi = e9
	goto cS
cT:
	m.StepsLeft = b - 1
	lj = Fn4044(m, 3920, cO, 3921, bi)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lk = m.G1
	if lk == fa {
		fc = cO
		fd = bi
		fe = cM
		ff = fa
		goto s
	}
	fb = lj
	goto cU
cV:
	m.G0 = y + 96
	fg = fb
	goto r
am:
	bk = 0
	lx = m.G1
	if lx == 2 {
		goto cW
	}
	C = G
	fh = bk
	ah = bk
	fi = bk
cX:
	lG = m.G1
	if lG == 2 {
		goto cY
	}
	cP = bk
cZ:
	lN = m.G1
	if lN == 0 {
		goto c0
	}
	ai = fh
	R = fi
c1:
	lO = m.G1
	if lO == 0 {
		goto c2
	}
	cQ = ai
	aE = ah
	aF = R
c3:
	lQ = m.G1
	if lQ == 0 {
		goto c4
	}
	cS = cQ
c5:
	lR = m.G1
	fl = 0
	if base.B2i32(lR == fl)|base.B2i32(cP == fl) != 0 {
		goto c6
	}
c7:
	lT = m.G1
	if lT == 0 {
		goto c8
	}
	fm = cS
c9:
	lU = m.G1
	if lU == 0 {
		goto da
	}
	fo = C
	fp = fm
db:
	cU = fo
	bn = fp
	cV = aE
	cW = aF
t:
	lW = m.G1
	if lW == 0 {
		goto dc
	}
	aG = cU
	bo = bn
	bp = cV
	bq = cW
g:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(cP == 1) != 0 {
		goto dd
	}
de:
	lZ = m.G1
	if lZ == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mb = m.G1
	if mb == 1 {
		g = d
		h = v
		i = A
		j = K
		k = u
		l = G
		n = x
		o = e
		p = B
		q = z
		r = t
		s = 8
		goto a
	}
	J = fw
	goto an
cW:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 16
	lB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(bl)))
	lD = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	C = lC
	fh = lD
	ah = lF
	fi = lE
	goto cX
v:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fv
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(br))) = fr
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fu
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ft
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 16
	fw = 0
	goto u
cY:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	cP = lM
	goto cZ
c0:
	ai = 0
	R = base.B2i32(C == 2)
	goto c1
c2:
	if R != 0 {
		cU = C
		bn = ai
		cV = ah
		cW = R
		goto t
	}
	if C == 0 {
		aG = C
		bo = ai
		bp = ah
		bq = R
		goto g
	}
	if C&3 != 0 {
		aG = C
		bo = ai
		bp = ah
		bq = R
		goto g
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if lP&31 != 12 {
		aG = C
		bo = ai
		bp = ah
		bq = R
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(C+16)))
	fk = fj & -2
	cQ = fk
	aE = fj
	aF = fk
	goto c3
c4:
	bm = cQ
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 18072204 {
		fm = bm
		goto c9
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cR != 0 {
		bm = cR
		goto dg
	}
	cS = cR
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3913(m, aF, 18072204)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		fr = C
		fs = cS
		ft = aE
		fu = aF
		fv = 0
		goto v
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	fn = C + 20
	cT = aE & 1
	if cT != 0 {
		cU = cT
		bn = fn
		cV = aE
		cW = aF
		goto t
	}
	lV = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = cT
	fp = lV
	goto db
dc:
	fw = bn
	goto u
dd:
	m.StepsLeft = b - 1
	Fn3914(m, aG, 16913965)
	a = m.M
	b = m.StepsLeft
	fq = 1
	lY = m.G1
	if lY == fq {
		fr = aG
		fs = bo
		ft = bp
		fu = bq
		fv = fq
		goto v
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fx = 0
	md = m.G1
	if md == 2 {
		goto dh
	}
	bs = 16938793
	S = 16
	fy = fx
di:
	ml = m.G1
	if ml == 2 {
		goto dj
	}
	bt = fx
dk:
	ms = m.G1
	if ms == 0 {
		goto dl
	}
	D = fy
dm:
	mu = m.G1
	if mu == 0 {
		goto dn
	}
	cZ = bs
do:
	mv = m.G1
	fA = 0
	if base.B2i32(mv == fA)|base.B2i32(bt == fA) != 0 {
		goto dp
	}
dq:
	mx = m.G1
	if mx == 0 {
		goto dr
	}
	bu = cZ
w:
	my = m.G1
	if my == 0 {
		goto ds
	}
	bv = bu
dt:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(bt == 1) != 0 {
		goto du
	}
	c0 = bv
dv:
	mE = m.G1
	if mE == 0 {
		goto dw
	}
	bw = c0
	c1 = S
dx:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(bt == 2) != 0 {
		goto dy
	}
	fC = bw
dz:
	mI = m.G1
	if mI == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mS = m.G1
	if mS == 1 {
		g = d
		h = v
		i = A
		j = K
		k = u
		l = G
		n = x
		o = e
		p = J
		q = z
		r = t
		s = 9
		goto a
	}
	N = fD
	goto ap
dh:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 12
	mh = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(cX)))
	mj = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	bs = mi
	S = mk
	fy = mj
	goto di
h:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = c4
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c2
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = D
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 12
	fD = 0
	goto x
dj:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	bt = mr
	goto dk
dl:
	mt = m.G0
	cY = mt - 32
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = 1610612736
	D = cY
	goto dm
dn:
	if bs != 0 {
		bu = bs
		goto w
	}
	fz = 17010062
	if S == 0 {
		bu = fz
		goto w
	}
	cZ = fz
	goto do
dp:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		c2 = cZ
		c3 = S
		c4 = 0
		goto h
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = S
	mz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = mz
	mA = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+30)) = uint16(mA)
	bv = D + 4
	goto dt
du:
	m.StepsLeft = b - 1
	mC = Fn7419(m, bv)
	a = m.M
	b = m.StepsLeft
	fB = 1
	mD = m.G1
	if mD == fB {
		c2 = bv
		c3 = S
		c4 = fB
		goto h
	}
	c0 = mC
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = c0
	bw = D + 4
	c1 = D + 30
	goto dx
dy:
	m.StepsLeft = b - 1
	mG = Fn7403(m, 18730032, bw, c1)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		c2 = bw
		c3 = c1
		c4 = 2
		goto h
	}
	fC = mG
	goto dz
dA:
	m.G0 = D + 32
	fD = fC
	goto x
aq:
	m.StepsLeft = b - 1
	mU = Fn4652(m, A, v)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		g = d
		h = v
		i = A
		j = K
		k = u
		l = G
		n = x
		o = e
		p = J
		q = N
		r = t
		s = 10
		goto a
	}
	aH = mU
	goto ar
as:
	aj = x
	goto at
au:
	fE = mW
	goto av
aw:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(f == 11) != 0 {
		goto dB
	}
	ak = aH
dC:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(f == 12) != 0 {
		goto dD
	}
	aI = aj
dE:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 13) != 0 {
		goto dF
	}
	bC = t
dG:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(f == 14) != 0 {
		goto dH
	}
	fP = A
dI:
	da = fP
	bD = ak
	db = aI
	dc = bC
	goto ax
dB:
	fF = 0
	fG = 2
	mZ = m.G1
	if mZ == fG {
		goto dJ
	}
	by = v
	bz = 1
	bA = fG
	c6 = fF
dK:
	m8 = m.G1
	if m8 == 2 {
		goto dL
	}
	c7 = fF
dM:
	nf = m.G1
	fH = 0
	if base.B2i32(nf == fH)|base.B2i32(c7 == fH) != 0 {
		goto dN
	}
	c8 = c6
dO:
	if bz != 0 {
		goto dP
	}
	fI = 1
dQ:
	ni = m.G1
	if ni != 0 {
		goto dR
	}
	c9 = fI
dS:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(c7 == 1) != 0 {
		goto dT
	}
	fK = bA
dU:
	nm = m.G1
	if nm == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nw = m.G1
	if nw == 1 {
		g = d
		h = v
		i = A
		j = aH
		k = u
		l = G
		n = aj
		o = e
		p = J
		q = N
		r = t
		s = 11
		goto a
	}
	ak = fO
	goto dC
dJ:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 16
	m3 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	m5 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = m7
	bz = m5
	bA = m4
	c6 = m6
	goto dK
z:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = fN
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = fM
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 16
	fO = 0
	goto y
dL:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	c7 = ne
	goto dM
dN:
	m.StepsLeft = b - 1
	ng = Fn3464(m, by)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		fL = bz
		fM = c6
		fN = 0
		goto z
	}
	c8 = ng
	goto dO
dP:
	fI = 2
	goto dQ
dR:
	c9 = bz
	goto dS
dT:
	m.StepsLeft = b - 1
	nk = Fn4201(m, bA, by, c8, c9)
	a = m.M
	b = m.StepsLeft
	fJ = 1
	nl = m.G1
	if nl == fJ {
		fL = c9
		fM = c8
		fN = fJ
		goto z
	}
	fK = nk
	goto dU
dV:
	fO = fK
	goto y
dD:
	m.StepsLeft = b - 1
	ny = Fn7416(m, v)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		g = d
		h = v
		i = A
		j = ak
		k = u
		l = G
		n = aj
		o = e
		p = J
		q = N
		r = t
		s = 12
		goto a
	}
	aI = ny
	goto dE
dF:
	m.StepsLeft = b - 1
	nB = Fn7416(m, ak)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		g = d
		h = v
		i = A
		j = ak
		k = u
		l = G
		n = aI
		o = e
		p = J
		q = N
		r = t
		s = 13
		goto a
	}
	bC = nB
	goto dG
dH:
	m.StepsLeft = b - 1
	nE = Fn4667(m, A, aI, bC)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		g = d
		h = v
		i = A
		j = ak
		k = u
		l = G
		n = aI
		o = e
		p = J
		q = N
		r = bC
		s = 14
		goto a
	}
	fP = nE
	goto dI
ay:
	aJ = 0
	nH = m.G1
	if nH == 2 {
		goto dW
	}
	aK = G
	dd = N
	bE = v
	de = bD
	df = aJ
	dg = aJ
	dh = aJ
	di = aJ
dX:
	nU = m.G1
	if nU == 2 {
		goto dY
	}
	aL = aJ
dZ:
	n1 = m.G1
	fQ = 0
	if base.B2i32(n1 == fQ)|base.B2i32(aL == fQ) != 0 {
		goto d0
	}
	dj = df
d1:
	n4 = m.G1
	if n4 == 0 {
		goto d2
	}
	aM = dj
	al = dg
	aN = di
d3:
	n6 = m.G1
	if n6 == 0 {
		goto d4
	}
	bF = aM
d5:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(aL == 1) != 0 {
		goto d6
	}
	bG = bF
d7:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(aL == 2) != 0 {
		goto d8
	}
d9:
	dk = bG
A:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(aL == 3) != 0 {
		goto ea
	}
	fU = aK
eb:
	oh = m.G1
	if oh == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	or = m.G1
	if or == 1 {
		g = d
		h = v
		i = da
		j = bD
		k = u
		l = G
		n = db
		o = e
		p = J
		q = N
		r = dc
		s = 15
		goto a
	}
	fW = fV
	goto az
dW:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 32
	nL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = *(*int32)(unsafe.Add(a, uint32(P)))
	nN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	nP = *(*int32)(unsafe.Add(a, uint32(P)+16))
	nQ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	nR = *(*int32)(unsafe.Add(a, uint32(P)+24))
	nS = *(*int32)(unsafe.Add(a, uint32(P)+28))
	nT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aK = nM
	dd = nT
	bE = nN
	de = nO
	df = nQ
	dg = nR
	dh = nP
	di = nS
	goto dX
b:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = bK
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = bJ
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 32
	fV = 0
	goto B
dY:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	aL = n0
	goto dZ
d0:
	m.StepsLeft = b - 1
	n2 = Fn7156(m, aK)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		bH = df
		bI = dg
		bJ = di
		bK = 0
		goto b
	}
	dj = n2
	goto d1
d2:
	fR = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	m.StepsLeft = b - 1
	n5 = Fn8015(m)
	a = m.M
	b = m.StepsLeft
	aM = fR
	al = n5
	aN = base.B2i32(fR < 0)
	goto d3
d4:
	if aN != 0 {
		dk = aM
		goto A
	}
	if al&-3 == 0 {
		dk = aM
		goto A
	}
	m.StepsLeft = b - 1
	n7 = Fn8082(m)
	a = m.M
	b = m.StepsLeft
	if n7&8 != 0 {
		goto ed
	}
	fS = aM
ee:
	bF = fS
	goto d5
ed:
	fS = 0
	goto ee
d6:
	m.StepsLeft = b - 1
	n9 = Fn8083(m, bF)
	a = m.M
	b = m.StepsLeft
	fT = 1
	oa = m.G1
	if oa == fT {
		bH = bF
		bI = al
		bJ = aN
		bK = fT
		goto b
	}
	bG = n9
	goto d7
d8:
	m.StepsLeft = b - 1
	oc = Fn4667(m, al, bE, bG)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		bH = bG
		bI = al
		bJ = aN
		bK = 2
		goto b
	}
	goto d9
ea:
	dl = 0
	m.StepsLeft = b - 1
	of = Fn5547(m, aK, dd, bE, de, dl, dh, dl, dl, 18695360, 2)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		bH = dk
		bI = al
		bJ = aN
		bK = 3
		goto b
	}
	fU = of
	goto eb
ec:
	fV = fU
	goto B
aA:
	m.StepsLeft = b - 1
	Fn5764(m, J)
	a = m.M
	b = m.StepsLeft
	goto aB
aD:
	bL = 0
	ou = m.G1
	if ou == 2 {
		goto ef
	}
	am = u
	fX = bL
	fY = bL
eg:
	oC = m.G1
	if oC == 2 {
		goto eh
	}
	fZ = bL
ei:
	oJ = m.G1
	if oJ == 0 {
		goto ej
	}
	dv = fX
	dw = fY
	f1 = bL
ek:
	oN = m.G1
	if oN == 0 {
		goto el
	}
	dx = am
em:
	oP = m.G1
	f2 = 0
	if base.B2i32(oP == f2)|base.B2i32(fZ == f2) != 0 {
		goto en
	}
C:
	oS = m.G1
	if oS == 0 {
		goto eo
	}
D:
	o2 = m.G1
	if o2 == 1 {
		g = d
		h = dm
		i = dn
		j = do
		k = u
		l = dp
		n = dq
		o = e
		p = dr
		q = ds
		r = dt
		s = 16
		goto a
	}
	goto aE
ef:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 12
	oy = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(du)))
	oA = *(*int32)(unsafe.Add(a, uint32(du)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(du)+8))
	am = oz
	fX = oB
	fY = oA
	goto eg
ep:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = f3
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dx
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = dv
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	goto D
eh:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	fZ = oI
	goto ei
ej:
	oK = *(*int32)(unsafe.Add(a, uint32(am+16)))
	oL = *(*int32)(unsafe.Add(a, uint32(am+20)))
	f0 = am + 8
	oM = *(*int32)(unsafe.Add(a, uint32(f0)))
	dv = oM
	dw = f0
	f1 = base.B2i32(oK&(oL^-1) == 0)
	goto ek
el:
	if f1 != 0 {
		goto C
	}
	oO = *(*int32)(unsafe.Add(a, uint32(am+28)))
	dx = oO
	goto em
en:
	f3 = 0
	m.StepsLeft = b - 1
	oQ = Fn7903(m, dx, f3)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		goto ep
	}
	goto C
eo:
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 28
	goto D
aF:
	f4 = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f4
	o4 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = o4
	goto aG
aI:
	o6 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	f8 = *(*int32)(unsafe.Add(a, uint32(o6+12)))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+22))))
	bR = f8
	bS = base.B2i32(o7&16 == 0)
	goto aJ
aK:
	if bS != 0 {
		dD = d
		dE = bR
		dF = bS
		dG = dz
		goto aO
	}
	f9 = 8
	dA = *(*int32)(unsafe.Add(a, uint32(d+f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(dA+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gb
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gb
	bT = c + f9
	bU = bR + 16
	dB = ga
	dC = dA
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn8990(m, bT, bU, 0)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g = bT
		h = bU
		i = an
		j = dB
		k = dC
		l = bM
		n = bN
		o = e
		p = bO
		q = bP
		r = bQ
		s = 17
		goto a
	}
	goto aN
aP:
	m.StepsLeft = b - 1
	pc = Fn8751(m, an, e)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		g = dD
		h = dE
		i = an
		j = dF
		k = dG
		l = bM
		n = bN
		o = e
		p = bO
		q = bP
		r = bQ
		s = 18
		goto a
	}
	gc = pc
	goto aQ
aR:
	m.G0 = c + 192
	m.StepsLeft = b
	return
aT:
	bW = 0
	pg = m.G1
	if pg == 2 {
		goto eq
	}
	ao = bV
	gd = bW
	ge = bW
er:
	po = m.G1
	if po == 2 {
		goto es
	}
	gf = bW
et:
	pv = m.G1
	if pv == 0 {
		goto eu
	}
	dR = gd
	dS = ge
	gh = bW
ev:
	pz = m.G1
	if pz == 0 {
		goto ew
	}
	dT = ao
ex:
	pB = m.G1
	gi = 0
	if base.B2i32(pB == gi)|base.B2i32(gf == gi) != 0 {
		goto ey
	}
E:
	pE = m.G1
	if pE == 0 {
		goto ez
	}
F:
	pO = m.G1
	if pO == 1 {
		g = dH
		h = dI
		i = dJ
		j = dK
		k = bV
		l = dL
		n = dM
		o = e
		p = dN
		q = dO
		r = dP
		s = 19
		goto a
	}
	goto aU
eq:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 12
	pk = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	pm = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	ao = pl
	gd = pn
	ge = pm
	goto er
eA:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = gj
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = dR
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 12
	goto F
es:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 4
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	gf = pu
	goto et
eu:
	pw = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	px = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	gg = ao + 8
	py = *(*int32)(unsafe.Add(a, uint32(gg)))
	dR = py
	dS = gg
	gh = base.B2i32(pw&(px^-1) == 0)
	goto ev
ew:
	if gh != 0 {
		goto E
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dT = pA
	goto ex
ey:
	gj = 0
	m.StepsLeft = b - 1
	pC = Fn7903(m, dT, gj)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		goto eA
	}
	goto E
ez:
	*(*int32)(unsafe.Add(a, uint32(dS))) = dR + 28
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 188
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	dV = pQ
	goto aW
aX:
	pS = m.G1
	if pS == 2 {
		goto eB
	}
	dW = dV
eC:
	pZ = m.G1
	p0 = m.G1
	if p0 == 2 {
		goto eD
	}
	gk = 0
eE:
	if base.B2i32(pZ == 0)|base.B2i32(gk == 0) != 0 {
		goto eF
	}
eG:
	p8 = m.G1
	if p8 == 0 {
		goto eH
	}
eI:
	qj = m.G1
	if qj == 1 {
		g = dV
		h = dI
		i = dJ
		j = dK
		k = bV
		l = dL
		n = dM
		o = e
		p = dN
		q = dO
		r = dP
		s = 20
		goto a
	}
	goto aY
eB:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	dW = pY
	goto eC
eJ:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = 0
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	gl = 4
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + gl
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = dW
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + gl
	goto eI
eD:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	gk = p6
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn4028(m, dW, 6, 10)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		goto eJ
	}
	goto eG
eH:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dq, dr, ds, dt, du, i, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, c, o, bT, bU, bV, af, u, v, bW, j, f, dG, dH, dI int32
	var dJ, dK, dL, dM, p, dN, bX, bY, bZ, a0, dO, az, ag, R, e, dP int32
	var a1, dQ, a2, a3, dR, b0, dS, aA, dT, dU, b1, dV, S, aB, aC, ah int32
	var dW, b2, dX, dY, h, dZ, d0, d1, b3, b4, aD, a4, b5, a5, aE, a6 int32
	var b6, a7, b7, b8, b9, ca, a8, cb, cc, aF, ai, aG, a9, T, d2, aH int32
	var ba, d3, d4, cd, d5, N, d6, ce, d7, cf, cg, ch, ci, aI, cj, U int32
	var aJ, d8, ck, bb, cl, aK, d9, cm, cn, co, cp, ea, aL, bc, bd, be int32
	var eb, ec, ed, K, aj, V, W, X, Y, Z, ee, ef, bf, eg, cq, k int32
	var ak, cr, g, O, aa, L, eh, ei, al, ej, am, ek, el, cs, bg, aM int32
	var bh, em, ab, q, bi, en, ct, eo, ep, w, eq, an, er, cu, es, et int32
	var r, eu, ev, ao, bj, cv, cw, ew, x, aN, P, ap, aO, ex, cx, ac int32
	var cy, ey, aq, aP, ar, s, ez, eA, eB, eC, eD, eE, cz, eF, eG, aQ int32
	var aR, eH, eI, eJ, eK, eL, eM, eN, eO, cA, eP, eQ, cB, eR, eS, eT int32
	var eU, eV, eW, eX, cC, eY, eZ, e0, cD, e1, bk, e2, t, aS, bl, cE int32
	var cF, e3, bm, as, cG, e4, ad, cH, bn, at, e5, aT, e6, e7, e8, cI int32
	var bo, cJ, cK, cL, cM, cN, au, Q, av, aw, ax, e9, cO, fa, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, fb, bp, fc, c0, c1, c2, d int32
	var c3, bq, c4, ae, br, bs, bt, bu, bv, fd, fe, ff, aU, aV, fg, fh int32
	var fi, c5, c6, fj, c7, c8, ay, c9, fk, da, db, dc, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, aW, fl, bF, bG, aX, bH, bI, bJ, bK, bL, bM int32
	var bN, fm, fn, fo, fp, dd, de, bO, df, dg, dh, di, dj, aY, dk, dl int32
	var fq, bP, fr, fs, ft, y, z, A, B, C, D, E, F, G, H, I int32
	var J, fu, fv, fw, fx, fy, fz, l, fA, fB, fC int32
	var bQ, dm, fD, aZ, fE, fF, fG, bR, dn, do, fH, dp, bS, fI int64
	n = 0
	dq = m.G1
	if dq == 2 {
		goto i
	}
	c = l0
	o = l1
	bT = n
	bU = n
	bV = n
	af = n
	u = n
	v = n
	bW = n
	j = n
	f = n
j:
	dG = m.G1
	if dG == 2 {
		goto k
	}
	p = n
l:
	dN = m.G1
	if dN == 0 {
		goto m
	}
	az = bT
	ag = bU
	R = bV
	e = bW
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	S = az
	aB = ag
	aC = R
	ah = af
p:
	dW = m.G1
	b2 = 0
	if base.B2i32(dW == b2)|base.B2i32(p == b2) != 0 {
		goto q
	}
	h = aC
r:
	dZ = m.G1
	if dZ == 0 {
		goto s
	}
	aF = S
	ai = aB
	aG = ah
	a9 = u
	T = v
t:
	d2 = m.G1
	if d2 == 0 {
		goto u
	}
	aH = aG
	ba = a9
v:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	N = aF
x:
	d6 = m.G1
	if d6 == 0 {
		goto y
	}
	ch = aH
	ci = T
z:
	aI = N
	cj = ch
	U = ba
	aJ = ci
A:
	d8 = m.G1
	if d8 == 0 {
		goto B
	}
	aL = c
	bc = aI
	bd = ai
	be = cj
C:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	K = aL
	aj = bc
	V = bd
	W = h
	X = be
	Y = U
	Z = aJ
b:
	ee = m.G1
	if ee == 0 {
		goto G
	}
	k = K
	ak = aj
	cr = V
	g = W
	O = X
	aa = Y
	L = Z
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
	al = cr
J:
	ej = m.G1
	if ej == 0 {
		goto K
	}
	ab = o
	q = ak
	bi = al
L:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
	w = j
N:
	eq = m.G1
	if eq != 0 {
		goto O
	}
	an = q + 1
P:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(p == 4) != 0 {
		goto Q
	}
	r = aa
R:
	eu = m.G1
	if eu == 0 {
		goto S
	}
	x = ab
	aN = q
	P = an
	ap = O
	aO = f
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	aq = aN
	aP = P
	ar = ap
	s = L
V:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(p == 5) != 0 {
		goto W
	}
	bk = aP
X:
	e2 = m.G1
	if e2 == 0 {
		goto Y
	}
	cJ = aq
	cK = bk
	cL = ar
	cM = r
	cN = s
Z:
	au = cJ
	Q = cK
	av = cL
	aw = cM
	ax = cN
c:
	e9 = m.G1
	if e9 == 0 {
		goto aa
	}
	cQ = x
	cR = Q
ab:
	cS = cQ
	cT = au
	cU = cR
	cV = av
	cW = aw
	cX = ax
	cY = w
	cZ = aO
ac:
	fb = m.G1
	if fb == 0 {
		goto ad
	}
	c1 = cS
	c2 = cT
ae:
	d = k
	c3 = c1
	bq = c2
	c4 = cU
	ae = g
	br = cV
	bs = cW
	bt = cX
	bu = cY
	bv = cZ
af:
	fd = m.G1
	if fd == 0 {
		goto ag
	}
	aU = c3
	aV = c4
ah:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 6) != 0 {
		goto ai
	}
aj:
	fi = m.G1
	if fi != 0 {
		goto ak
	}
	c5 = d + 112
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 <= 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c7 = c6
am:
	*(*int32)(unsafe.Add(a, uint32(d+144))) = c7 + 1
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d+52))) = c8
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ae
	ay = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+48))) = ay
	c9 = d + 44
	fk = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fk + ay
	da = c9
	db = ay
	dc = c8
an:
	bw = da
	bx = db
	by = aV
	bz = ae
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	aW = dc
e:
	fl = m.G1
	if fl == 0 {
		goto ao
	}
	bF = bw
	bG = bx
	aX = aW
	bH = by
	bI = bz
	bJ = bA
	bK = bB
	bL = bC
	bM = bD
	bN = bE
ap:
	fm = m.G1
	if fm == 0 {
		goto aq
	}
ar:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(p == 7) != 0 {
		goto as
	}
at:
	fp = m.G1
	if fp == 0 {
		goto au
	}
	dd = bF
	de = bG
	bO = aX
	df = bH
	dg = bI
	dh = bJ
	di = bK
	dj = bL
	aY = e
	dk = bM
	dl = bN
av:
	fq = m.G1
	if fq == 0 {
		goto aw
	}
	bP = dd
ax:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(p == 8) != 0 {
		goto ay
	}
az:
	ft = m.G1
	if ft == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 44
	du = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = dv
	o = dF
	bT = dw
	bU = dx
	bV = dz
	af = dy
	u = dA
	v = dB
	bW = dC
	j = dD
	f = dE
	goto j
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = J
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = I
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 44
	m.StepsLeft = b
	return 0
k:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	p = dM
	goto l
m:
	bX = m.G0
	bY = 32
	bZ = bX - bY
	m.G0 = bZ
	a0 = c + bY
	dO = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	az = a0
	ag = bX
	R = dO
	e = bZ
	goto n
o:
	switch R {
	case 0:
	case 1:
		K = c
		aj = az
		V = ag
		W = R
		X = af
		Y = u
		Z = v
		goto b
	default:
		d = c
		c3 = o
		bq = az
		c4 = ag
		ae = R
		br = af
		bs = u
		bt = v
		bu = j
		bv = f
		goto af
	}
	a1 = -1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	if dQ&64 != 0 {
		bw = c
		bx = o
		by = ag
		bz = R
		bA = af
		bB = u
		bC = v
		bD = j
		bE = f
		aW = a1
		goto e
	}
	a2 = c + 44
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	dR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(dR) < uint32(a3) {
		goto aB
	}
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dT = base.B2i32(aA == 0)
	if aA == 0 {
		K = c
		aj = a1
		V = dT
		W = aA
		X = a2
		Y = u
		Z = v
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b1 = c + 140
	dV = *(*int32)(unsafe.Add(a, uint32(b1)))
	S = b1
	aB = dV
	aC = aA
	ah = dU
	goto p
aB:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-1))))
	dS = base.B2i32(b0 != 10)
	if b0 != 10 {
		K = c
		aj = a1
		V = dS
		W = a3
		X = a2
		Y = u
		Z = v
		goto b
	}
	goto aC
q:
	m.StepsLeft = b - 1
	dX = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, aB)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		y = c
		z = o
		A = S
		B = aB
		C = aC
		D = ah
		E = u
		F = v
		G = e
		H = j
		I = f
		J = 0
		goto a
	}
	h = dX
	goto r
s:
	d0 = base.B2i32(h == 0)
	if h == 0 {
		K = c
		aj = S
		V = d0
		W = h
		X = ah
		Y = u
		Z = v
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d1 + 1
	b3 = c + 248
	b4 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	a4 = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(b3)))
	if aD == a4 {
		bS = bQ
		goto f
	}
	b5 = aD & 3
	if 4 <= uint32(aD) {
		goto aD
	}
	dn = bQ
	b6 = a4
aE:
	a7 = b4 + b6
	do = dn
	b7 = b5
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dp = (do ^ fH) * 1099511628211
	b8 = 1
	b9 = b7 - b8
	if b9 != 0 {
		a7 = a7 + b8
		do = dp
		b7 = b9
		goto aF
	}
	bS = dp
f:
	*(*int64)(unsafe.Add(a, uint32(b3))) = bS
	ca = c + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	aF = a8
	ai = ca
	aG = base.B2i32(cb < cc)
	a9 = cb
	T = cc
	goto t
aD:
	dm = bQ
	a5 = a4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = b4 + a5
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aZ = 1099511628211
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(aE+1))))
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(aE+2))))
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aE+3))))
	bR = ((((dm^fD)*aZ^fE)*aZ^fF)*aZ ^ fG) * aZ
	a6 = a5 + 4
	if aD&-4 != a6 {
		dm = bR
		a5 = a6
		goto aG
	}
	if b5 == 0 {
		bS = bR
		goto f
	}
	dn = bR
	b6 = a6
	goto aE
u:
	if aG != 0 {
		aI = aF
		cj = aG
		U = a9
		aJ = T
		goto A
	}
	aH = T<<3 + 12
	ba = 0
	goto v
w:
	m.StepsLeft = b - 1
	d4 = Fn4485(m, aH)
	a = m.M
	b = m.StepsLeft
	cd = 1
	d5 = m.G1
	if d5 == cd {
		y = c
		z = o
		A = aF
		B = ai
		C = h
		D = aH
		E = ba
		F = T
		G = e
		H = j
		I = f
		J = cd
		goto a
	}
	N = d4
	goto x
y:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = N
	*(*int32)(unsafe.Add(a, uint32(N+8))) = ce
	cf = N + 4
	cg = T << 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	ch = cf
	ci = cg
	goto z
B:
	ck = 1
	bb = U + ck
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = bb
	cl = 12
	*(*int32)(unsafe.Add(a, uint32(aI+U<<2+cl))) = h
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK+cl)))
	cm = base.B2i32(d9 != ck)
	if cm == 0 {
		goto aH
	}
	cp = cm
aI:
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = ea
	bc = aK
	bd = cp
	be = bb
	goto C
aH:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aK+71))))
	co = base.B2i32(cn&1 == 0)
	if cn&1 == 0 {
		k = c
		ak = aK
		cr = co
		g = h
		O = bb
		aa = U
		L = aJ
		goto H
	}
	cp = co
	goto aI
D:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16861017, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		y = aL
		z = o
		A = bc
		B = bd
		C = h
		D = be
		E = U
		F = aJ
		G = e
		H = j
		I = f
		J = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ef = *(*int32)(unsafe.Add(a, uint32(K+44)))
	*(*int32)(unsafe.Add(a, uint32(K+40))) = ef
	bf = K + 240
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	cq = eg | 64
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(cq)
	bw = bf
	bx = cq
	by = V
	bz = W
	bA = X
	bB = Y
	bC = Z
	bD = j
	bE = f
	aW = -1
	goto e
I:
	ei = *(*int32)(unsafe.Add(a, uint32(k+264)))
	al = base.B2i32(ei == 0)
	goto J
K:
	if al != 0 {
		cS = o
		cT = ak
		cU = al
		cV = O
		cW = aa
		cX = L
		cY = j
		cZ = f
		goto ac
	}
	if o == 0 {
		bg = o
		aM = al
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+156)))
	ek = base.B2i32(ak == am)
	if ak == am {
		bg = am
		aM = ek
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if el != 1 {
		goto aJ
	}
aK:
	cs = g + 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = am
	bg = am
	aM = cs
g:
	bh = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bh < 0 {
		bF = k
		bG = bg
		aX = bh
		bH = aM
		bI = g
		bJ = O
		bK = aa
		bL = L
		bM = j
		bN = f
		goto ap
	}
	em = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ab = em
	q = bh
	bi = aM
	goto L
aJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto aK
M:
	ct = 1
	m.StepsLeft = b - 1
	eo = Fn4369(m, ct, 16)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == ct {
		y = k
		z = ab
		A = q
		B = bi
		C = g
		D = O
		E = aa
		F = L
		G = e
		H = j
		I = f
		J = 3
		goto a
	}
	w = eo
	goto N
O:
	an = bi
	goto P
Q:
	cu = 1
	m.StepsLeft = b - 1
	es = Fn4369(m, an, cu)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == cu {
		y = k
		z = ab
		A = q
		B = an
		C = g
		D = O
		E = aa
		F = L
		G = e
		H = w
		I = f
		J = 4
		goto a
	}
	r = es
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	if ab == 0 {
		goto d
	}
	if q == 0 {
		goto d
	}
	if q == 0 {
		goto d
	}
	base.MemoryCopy(m, r, ab, q)
d:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(q+r))) = uint8(ev)
	fI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fI
	ao = *(*int32)(unsafe.Add(a, uint32(k+264)))
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bj != 2 {
		dd = k
		de = ao
		bO = bj
		df = an
		dg = g
		dh = O
		di = r
		dj = L
		aY = e
		dk = w
		dl = f
		goto av
	}
	cv = ao + 8
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ew = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	x = ao
	aN = bj
	P = cw
	ap = base.B2i32(cw != ew)
	aO = cv
	goto T
U:
	if ap != 0 {
		au = aN
		Q = P
		av = ap
		aw = r
		ax = L
		goto c
	}
	cx = 1
	if P != 0 {
		goto aL
	}
	ac = cx
aM:
	if ac <= P {
		au = aN
		Q = P
		av = ap
		aw = r
		ax = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x+12))) = ac
	cy = x + 4
	ey = *(*int32)(unsafe.Add(a, uint32(cy)))
	aq = cy
	aP = ey
	ar = ac << 2
	s = ac
	goto V
aL:
	ac = P << (uint(cx) % 32)
	goto aM
W:
	eA = m.G1
	if eA == 2 {
		goto aN
	}
	aQ = aP
	aR = ar
aO:
	eH = m.G1
	eI = m.G1
	if eI == 2 {
		goto aP
	}
	cA = 0
aQ:
	if base.B2i32(eH == 0)|base.B2i32(cA == 0) != 0 {
		goto aR
	}
	cB = aQ
aS:
	eR = m.G1
	if eR == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e1 = m.G1
	if e1 == 1 {
		y = k
		z = x
		A = aq
		B = aP
		C = g
		D = ar
		E = r
		F = s
		G = e
		H = w
		I = aO
		J = 5
		goto a
	}
	bk = cD
	goto X
aN:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(cz)))
	eG = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aQ = eF
	aR = eG
	goto aO
aU:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = aR
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	cD = 0
	goto h
aP:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	cA = eO
	goto aQ
aR:
	m.StepsLeft = b - 1
	eP = Fn4501(m, aQ, aR, aR)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto aU
	}
	cB = eP
	goto aS
aT:
	cD = cB
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if s <= t {
		au = aq
		Q = t
		av = ar
		aw = r
		ax = s
		goto c
	}
	aS = (s - t) & 3
	if aS != 0 {
		goto aV
	}
	as = t
	cG = aS
aW:
	e4 = base.B2i32(4294967292 < uint32(t-s))
	if 4294967292 < uint32(t-s) {
		au = e4
		Q = t
		av = as
		aw = cG
		ax = s
		goto c
	}
	ad = as << 2
	cH = s - as
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 4
	at = x + bn
	e5 = *(*int32)(unsafe.Add(a, uint32(at)))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e5+ad))) = aT
	e6 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e6+ad+bn))) = aT
	e7 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e7+ad+8))) = aT
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e8+ad+12))) = aT
	cI = ad + 16
	bo = cH - bn
	if bo != 0 {
		ad = cI
		cH = bo
		goto aX
	}
	cJ = cI
	cK = t
	cL = as
	cM = at
	cN = bo
	goto Z
aV:
	bl = t << 2
	cE = aS
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(x+cF)))
	*(*int32)(unsafe.Add(a, uint32(e3+bl))) = 0
	bm = cE - 1
	if bm != 0 {
		bl = bl + cF
		cE = bm
		goto aY
	}
	as = t + aS
	cG = bm
	goto aW
aa:
	*(*int32)(unsafe.Add(a, uint32(aO))) = Q + 1
	cO = Q << 2
	fa = *(*int32)(unsafe.Add(a, uint32(x+4)))
	cP = cO + fa
	*(*int32)(unsafe.Add(a, uint32(cP))) = w
	cQ = cP
	cR = cO
	goto ab
ad:
	bp = k + 240
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	c0 = fc & 57343
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(c0)
	c1 = c0
	c2 = bp
	goto ae
ag:
	fe = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ff = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aU = ff
	aV = fe
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6259(m, d, aU, aV, 8001)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		y = d
		z = aU
		A = bq
		B = aV
		C = ae
		D = br
		E = bs
		F = bt
		G = e
		H = bu
		I = bv
		J = 6
		goto a
	}
	goto aj
ak:
	da = d
	db = aU
	dc = bq
	goto an
al:
	fj = *(*int32)(unsafe.Add(a, uint32(d+144)))
	c7 = fj
	goto am
ao:
	m.G0 = e + 32
	m.StepsLeft = b
	return aW
aq:
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3907(m, 16892945, e)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		y = bF
		z = bG
		A = aX
		B = bH
		C = bI
		D = bJ
		E = bK
		F = bL
		G = e
		H = bM
		I = bN
		J = 7
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = bO
	bP = aY + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3907(m, 16904790, bP)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		y = bP
		z = de
		A = bO
		B = df
		C = dg
		D = dh
		E = di
		F = dj
		G = aY
		H = dk
		I = dl
		J = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6525(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cW, cX, cY, cZ, c0, h, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, dc, dd, de int32
	var df, dg, dh, di, n, dj, G, aI, bE, bF, bG, bH, dk, ab, bI, c int32
	var bJ, Q, R, ac, ad, ae, aJ, aK, aL, aM, bK, dl, i, S, dm, dn int32
	var aN, do, bL, bM, dp, bN, p, af, d, aO, k, dq, dr, ag, H, ds int32
	var bO, dt, du, bP, dv, dw, ah, dx, bQ, dy, bR, aP, dz, dA, dB, dC int32
	var dD, aQ, dE, dF, dG, w, bS, bT, dH, dI, dJ, dK, dL, dM, dN, aR int32
	var dO, dP, bU, aS, ai, dQ, dR, aj, dS, bV, dT, dU, aT, dV, dW, ak int32
	var dX, bW, dY, dZ, aU, d0, bX, bY, bZ, b0, d1, d2, d3, d4, d5, d6 int32
	var aV, d7, d8, d9, b1, ea, eb, b2, ec, T, aW, b3, b4, b5, b6, b7 int32
	var b8, U, ed, e, ee, b9, ca, ef, I, J, eg, cb, eh, ei, cc, cd int32
	var al, am, aX, aY, ej, ek, el, aZ, em, K, x, y, z, en, eo, ce int32
	var cf, L, o, ep, eq, an, ao, er, es, et, ap, eu, ev, V, ew, cg int32
	var ex, ch, a0, ey, ez, eA, eB, eC, a1, eD, eE, eF, A, ci, cj, eG int32
	var eH, eI, eJ, eK, eL, eM, a2, eN, eO, ck, a3, aq, eP, eQ, ar, eR int32
	var cl, eS, eT, a4, eU, eV, as, eW, cm, eX, eY, a5, eZ, cn, co, cp int32
	var cq, e0, e1, e2, e3, e4, e5, a6, e6, e7, e8, e9, fa, cr, cs, ct int32
	var fb, a7, fc, cu, a8, W, f, fd, cv, cw, fe, N, O, ff, cx, fg int32
	var fh, cy, cz, at, au, a9, ba, fi, fj, fk, bb, fl, B, C, D, E int32
	var fm, fn, cA, cB, cC, P, cD, fo, bc, av, cE, bd, X, aw, fp, Y int32
	var be, fq, fr, fs, cF, ft, cG, ax, ay, Z, az, fu, fv, fw, aA, aB int32
	var l, aa, fx, cH, F, aC, fy, aD, bf, bg, cI, fz, aE, bh, bi, fA int32
	var bj, aF, cJ, aG, aH, bk, fB, fC, fD, bl, bm, bn, fE, cK, cL, cM int32
	var fF, cN, cO, cP, cQ, cR, cS, cT, bo, bp, bq, br, fG, cU, fH, fI int32
	var q, r, s, t, u, v, fJ, fK, fL, fM, fN, fO, j, fP, fQ, fR int32
	var fS, bs, cV int64
	g = 0
	cW = m.G1
	if cW == 2 {
		goto r
	}
	bt = l0
	bu = g
	bv = g
	bw = g
	bx = g
	by = g
	bz = g
	bA = g
	bB = g
	bC = g
	bD = g
s:
	dc = m.G1
	if dc == 2 {
		goto t
	}
	n = g
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	bI = bt
	c = bv
	bJ = bw
	Q = bz
	R = bA
	ac = bB
	ad = bC
	ae = bD
w:
	aJ = bI
	aK = bu
	aL = bJ
	aM = bx
	bK = by
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto x
	}
	p = aJ
	af = aK
	d = aL
	aO = aM
	k = bK
y:
	dq = m.G1
	if dq == 0 {
		goto z
	}
	ag = af
	H = aO
A:
	ds = m.G1
	bO = 0
	if base.B2i32(ds == bO)|base.B2i32(n == bO) != 0 {
		goto B
	}
	bP = ag
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	ah = bP
E:
	dx = m.G1
	if ah != 0 {
		goto F
	}
	bQ = 1
G:
	if bQ != 0 {
		goto H
	}
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	b4 = p
	b5 = ah
	b6 = H
K:
	b7 = b4
	b8 = b5
	U = b6
L:
	ed = m.G1
	if ed == 0 {
		goto M
	}
	al = b7
	am = b8
	aX = U
	aY = k
N:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	aZ = al
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
R:
	K = aZ
	x = am
	y = aX
	z = aY
c:
	en = m.G1
	if en == 0 {
		goto S
	}
	ce = K
	cf = x
	L = y
	o = z
T:
	ep = m.G1
	if ep == 0 {
		goto U
	}
	an = ce
	ao = cf
V:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	ap = an
X:
	eu = m.G1
	if eu == 0 {
		goto Y
	}
	V = ao
Z:
	ew = m.G1
	if V != 0 {
		goto aa
	}
	cg = 1
ab:
	if cg == 0 {
		a7 = V
		goto e
	}
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(n == 4) != 0 {
		goto ac
	}
ad:
	fa = m.G1
	if fa == 0 {
		goto ae
	}
	a7 = V
e:
	fc = m.G1
	if fc == 0 {
		goto af
	}
	at = ap
	au = a7
	a9 = L
	ba = o
ag:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 5) != 0 {
		goto ah
	}
	bb = at
ai:
	fl = m.G1
	if fl == 0 {
		goto aj
	}
ak:
	B = bb
	C = au
	D = a9
	E = ba
b:
	fm = m.G1
	if fm != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	cA = fn
am:
	cB = C
	cC = D
	P = E
	cD = cA
an:
	fo = m.G1
	if fo == 0 {
		goto ao
	}
	bd = cD
	X = cB
	aw = cC
ap:
	fp = m.G1
	if fp == 0 {
		goto aq
	}
	ax = bd
	ay = X
	Z = d
	az = aw
ar:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(n == 6) != 0 {
		goto as
	}
at:
	fw = m.G1
	if fw == 0 {
		bo = ay
		bp = Z
		bq = az
		br = P
		goto f
	}
	aA = ax
	aB = ay
	l = Z
	aa = az
g:
	fx = m.G1
	if fx == 0 {
		goto au
	}
	F = aA
	aC = aB
av:
	fy = m.G1
	if fy == 0 {
		goto aw
	}
	aE = aC
	bh = aa
	bi = P
ax:
	fA = m.G1
	if fA == 0 {
		goto ay
	}
	aG = aE
	aH = bh
	bk = bi
az:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 7) != 0 {
		goto aA
	}
aB:
	fD = m.G1
	if fD == 0 {
		goto aC
	}
aD:
	bl = aG
	bm = aH
	bn = bk
h:
	fE = m.G1
	if fE == 0 {
		goto aE
	}
aF:
	cK = bl
	cL = bm
	cM = bn
aG:
	fF = m.G1
	if fF == 0 {
		goto aH
	}
	cT = cK
aI:
	bo = cT
	bp = l
	bq = cL
	br = cM
f:
	fG = m.G1
	if fG == 0 {
		goto aJ
	}
aK:
	fI = m.G1
	if fI == 0 {
		goto aL
	}
aM:
	m.StepsLeft = b
	return
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 44
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	da = *(*int32)(unsafe.Add(a, uint32(h)+40))
	db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = c1
	bu = db
	bv = c2
	bw = c3
	bx = c4
	by = c5
	bz = c6
	bA = c7
	bB = c8
	bC = c9
	bD = da
	goto s
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = v
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ae
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 44
	m.StepsLeft = b
	return
t:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	n = di
	goto u
v:
	G = m.G0
	aI = G + -64
	m.G0 = aI
	bE = *(*int32)(unsafe.Add(a, _consts[40]))
	if bE != 0 {
		ab = bE
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		ab = bG
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ab = dk
i:
	bI = G + -52
	c = aI
	bJ = ab
	Q = ab + 248
	R = G + -36
	ac = G + -44
	ad = G + -48
	ae = G + -32
	goto w
x:
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(i) < 2 {
		goto aK
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	dm = base.B2i32(i == S)
	dn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if i == S {
		goto aN
	}
	aN = S
aO:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN
	do = base.B2i32(S != i)
	if S != i {
		aJ = do
		aK = aN
		aL = i
		aM = dm
		goto d
	}
	bL = i + 12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bM
	dp = *(*int32)(unsafe.Add(a, uint32(i+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dp
	bN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	p = bL
	af = bN
	d = i
	aO = bM
	k = base.B2i32(bN == 0)
	goto y
aN:
	aN = dn
	goto aO
z:
	if k != 0 {
		ce = p
		cf = af
		L = aO
		o = k
		goto T
	}
	fS = *(*int64)(unsafe.Add(a, uint32(d+20)))
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = bs
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(dr)
	ag = c + 12
	H = c + 52
	goto A
B:
	m.StepsLeft = b - 1
	dt = Fn4042(m, 3627, ag, H)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		q = p
		r = ag
		s = d
		t = H
		u = k
		v = 0
		goto a
	}
	bP = dt
	goto C
D:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ah = base.B2i32(dw == 0)
	goto E
F:
	bQ = dx
	goto G
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 1) != 0 {
		goto aP
	}
aQ:
	eb = m.G1
	if eb == 0 {
		goto aR
	}
	goto I
aP:
	bR = 2
	aP = 0
	dz = m.G1
	if dz == bR {
		goto aS
	}
	w = bR
	bS = aP
	bT = aP
aT:
	dH = m.G1
	if dH == 2 {
		goto aU
	}
	aR = aP
aV:
	dO = m.G1
	if dO == 0 {
		goto aW
	}
	aS = bS
	ai = bT
aX:
	dQ = m.G1
	if dQ == 0 {
		goto aY
	}
	aj = aS
aZ:
	dS = m.G1
	bV = 0
	if base.B2i32(dS == bV)|base.B2i32(aR == bV) != 0 {
		goto a0
	}
	aT = aj
a1:
	dV = m.G1
	if dV == 0 {
		goto a2
	}
	ak = w
a3:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aR == 1) != 0 {
		goto a4
	}
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	aU = ak
j:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
k:
	b1 = 1
	ea = m.G1
	if ea == b1 {
		q = p
		r = ah
		s = d
		t = H
		u = k
		v = b1
		goto a
	}
	goto aQ
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	w = dE
	bS = dG
	bT = dF
	goto aT
l:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bY
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ai
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto k
aU:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aR = dN
	goto aV
aW:
	dP = m.G0
	bU = dP - 16
	m.G0 = bU
	aS = base.B2i32(w == 2)
	ai = bU
	goto aX
aY:
	if aS != 0 {
		aU = w
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, _consts[73]))
	aj = dR
	goto aZ
a0:
	m.StepsLeft = b - 1
	dT = Fn5966(m, w, aj)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bY = w
		bZ = aj
		b0 = 0
		goto l
	}
	aT = dT
	goto a1
a2:
	if aT != 0 {
		aU = w
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, _consts[74]))
	ak = dW
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3887(m, ak, 16983267, 0)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dY = m.G1
	if dY == bW {
		bY = ak
		bZ = aT
		b0 = bW
		goto l
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(bX+76))) = aU
	m.G0 = ai + 16
	goto k
aR:
	b2 = d + 28
	*(*int32)(unsafe.Add(a, uint32(b2))) = 2
	*(*int32)(unsafe.Add(a, uint32(p))) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8589934602
	b7 = p
	b8 = b2
	U = H
	goto L
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = T
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	b3 = base.B2i32(T != 2)
	if T != 2 {
		K = b3
		x = T
		y = aW
		z = k
		goto c
	}
	b4 = b3
	b5 = T
	b6 = aW
	goto K
M:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ee = base.B2i32(e == 0)
	if e == 0 {
		K = e
		x = ee
		y = U
		z = k
		goto c
	}
	b9 = e & 3
	if b9 != 0 {
		K = e
		x = b9
		y = U
		z = k
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = base.B2i32(ca&31 != 5)
	if ca&31 != 5 {
		K = e
		x = ef
		y = U
		z = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	J = Fn9751(m, I)
	a = m.M
	b = m.StepsLeft
	eg = base.B2i32(J == 0)
	if J == 0 {
		K = e
		x = I
		y = J
		z = eg
		goto c
	}
	cb = e + 16
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eh&32 != 0 {
		goto a8
	}
	cc = cb
a9:
	if I == 0 {
		goto m
	}
	if I == 0 {
		goto m
	}
	base.MemoryCopy(m, J, cc, I)
m:
	cd = d + 52
	*(*int32)(unsafe.Add(a, uint32(cd))) = I
	*(*int32)(unsafe.Add(a, uint32(d+48))) = J
	al = e
	am = d + 56
	aX = J
	aY = cd
	goto N
a8:
	ei = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = ei
	goto a9
O:
	m.StepsLeft = b - 1
	ek = Fn3462(m, al)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		q = al
		r = am
		s = d
		t = aX
		u = aY
		v = 2
		goto a
	}
	aZ = ek
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	cB = x
	cC = y
	P = z
	cD = eo
	goto an
U:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(ac))) = cV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(eq)
	an = c + 12
	ao = c + 52
	goto V
W:
	m.StepsLeft = b - 1
	es = Fn4042(m, 3628, an, ao)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		q = an
		r = ao
		s = d
		t = L
		u = o
		v = 3
		goto a
	}
	ap = es
	goto X
Y:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+52))
	V = base.B2i32(ev == 0)
	goto Z
aa:
	cg = ew
	goto ab
ac:
	ch = 2
	a0 = 0
	ey = m.G1
	if ey == ch {
		goto ba
	}
	A = ch
	ci = a0
	cj = a0
bb:
	eG = m.G1
	if eG == 2 {
		goto bc
	}
	a2 = a0
bd:
	eN = m.G1
	if eN == 0 {
		goto be
	}
	a3 = ci
	aq = cj
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
	ar = a3
bh:
	eR = m.G1
	cl = 0
	if base.B2i32(eR == cl)|base.B2i32(a2 == cl) != 0 {
		goto bi
	}
	a4 = ar
bj:
	eU = m.G1
	if eU == 0 {
		goto bk
	}
	as = A
bl:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(a2 == 1) != 0 {
		goto bm
	}
bn:
	eY = m.G1
	if eY == 0 {
		goto bo
	}
	a5 = as
n:
	eZ = m.G1
	if eZ == 0 {
		goto bp
	}
o:
	e9 = m.G1
	if e9 == 1 {
		q = ap
		r = V
		s = d
		t = L
		u = o
		v = 4
		goto a
	}
	goto ad
ba:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(a1)))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	A = eD
	ci = eF
	cj = eE
	goto bb
p:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cq
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = co
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aq
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto o
bc:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a2 = eM
	goto bd
be:
	eO = m.G0
	ck = eO - 16
	m.G0 = ck
	a3 = base.B2i32(A == 2)
	aq = ck
	goto bf
bg:
	if a3 != 0 {
		a5 = A
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[73]))
	ar = eQ
	goto bh
bi:
	m.StepsLeft = b - 1
	eS = Fn5966(m, A, ar)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		co = A
		cp = ar
		cq = 0
		goto p
	}
	a4 = eS
	goto bj
bk:
	if a4 != 0 {
		a5 = A
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, _consts[74]))
	as = eV
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3887(m, as, 16983267, 0)
	a = m.M
	b = m.StepsLeft
	cm = 1
	eX = m.G1
	if eX == cm {
		co = as
		cp = a4
		cq = cm
		goto p
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cn = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(cn+76))) = a5
	m.G0 = aq + 16
	goto o
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		a7 = cs
		goto e
	}
	ct = d + 44
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(fb)
	B = ct
	C = cs
	D = L
	E = o
	goto b
af:
	cu = d + 44
	a8 = ap & -3
	W = base.B2i32(a8 != 0)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(W)
	if a8 != 0 {
		B = a8
		C = cu
		D = W
		E = o
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fd = base.B2i32(f == 0)
	if f == 0 {
		B = f
		C = fd
		D = W
		E = o
		goto b
	}
	cv = f & 3
	if cv != 0 {
		B = f
		C = cv
		D = W
		E = o
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	fe = base.B2i32(cw&31 != 5)
	if cw&31 != 5 {
		B = f
		C = fe
		D = W
		E = o
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+12)))
	m.StepsLeft = b - 1
	O = Fn9751(m, N)
	a = m.M
	b = m.StepsLeft
	ff = base.B2i32(O == 0)
	if O == 0 {
		B = f
		C = N
		D = O
		E = ff
		goto b
	}
	cx = f + 16
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fg&32 != 0 {
		goto bq
	}
	cy = cx
br:
	if N == 0 {
		goto q
	}
	if N == 0 {
		goto q
	}
	base.MemoryCopy(m, O, cy, N)
q:
	cz = d + 52
	*(*int32)(unsafe.Add(a, uint32(cz))) = N
	*(*int32)(unsafe.Add(a, uint32(d+48))) = O
	at = f
	au = d + 56
	a9 = O
	ba = cz
	goto ag
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fh
	goto br
ah:
	m.StepsLeft = b - 1
	fj = Fn3462(m, at)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		q = at
		r = au
		s = d
		t = a9
		u = ba
		v = 5
		goto a
	}
	bb = fj
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(au))) = bb
	goto ak
al:
	cA = B
	goto am
ao:
	bc = d + 60
	av = *(*int32)(unsafe.Add(a, uint32(bc)))
	if av != 0 {
		goto bs
	}
	cE = 1
bt:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cE
	bd = av
	X = bc
	aw = base.B2i32(av != 2)
	goto ap
bs:
	cE = av
	goto bt
aq:
	if aw != 0 {
		aA = bd
		aB = X
		l = d
		aa = aw
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 2 {
		goto bu
	}
	be = Y
bv:
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	fq = base.B2i32(Y != 2)
	if Y != 2 {
		aA = Y
		aB = fq
		l = d
		aa = be
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d+36)))
	fs = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cF
	ft = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(ft+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cG
	ax = c + 12
	ay = cG
	Z = fs
	az = cF
	goto ar
bu:
	be = 1
	goto bv
as:
	m.StepsLeft = b - 1
	Fn6524(m, ax, Z, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		q = ax
		r = ay
		s = Z
		t = az
		u = P
		v = 6
		goto a
	}
	goto at
au:
	if aA != 3 {
		bo = aB
		bp = l
		bq = aa
		br = P
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l+40)))
	F = cH
	aC = base.B2i32(cH == 0)
	goto av
aw:
	if aC != 0 {
		cK = aC
		cL = aa
		cM = P
		goto aG
	}
	aD = F + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	bg = F + 16
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = aD
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(F+21))))
	aE = base.B2i32(fz != 1)
	bh = bf
	bi = bg
	goto ax
ay:
	if aE != 0 {
		bl = aE
		bm = bh
		bn = bi
		goto h
	}
	bj = F + 8
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	cJ = base.B2i32(aF == 0)
	if aF == 0 {
		bl = bj
		bm = aF
		bn = cJ
		goto h
	}
	aG = bj
	aH = aF
	bk = cJ
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6519(m, aH)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		q = F
		r = aG
		s = l
		t = aH
		u = bk
		v = 7
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4506(m, F)
	a = m.M
	b = m.StepsLeft
	goto aF
aH:
	cN = 4
	cO = *(*int32)(unsafe.Add(a, uint32(l+cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	*(*int32)(unsafe.Add(a, uint32(cP+cN))) = cO
	cQ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	cR = 0
	cS = base.B2i32(cQ == cR)
	if cS == cR {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn9752(m, l)
	a = m.M
	b = m.StepsLeft
	cT = cS
	goto aI
bw:
	m.StepsLeft = b - 1
	Fn9752(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto bx
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 60
	cU = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	fH = *(*int32)(unsafe.Add(a, uint32(cU)))
	aJ = fH
	aK = bo
	aL = bp
	aM = bq
	bK = br
	goto d
aL:
	m.G0 = c - -64
	goto aM
}
func Fn6550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, fX, fY, fZ, f0, f1, z, f2, f3, f4, f5, f6, f7, f8, o, q int32
	var dj, dk, dl, aj, f, f9, ga, gb, gc, gd, ge, gf, e, gg, gh, dm int32
	var ak, c, br, gi, bs, gj, dn, u, bt, gk, do, bu, gl, gm, bv, gn int32
	var K, gp, bw, dp, bx, dq, gq, al, gr, by, gs, gt, dr, ds, gu, gv int32
	var gw, am, an, gx, dt, x, E, gy, gz, L, gA, ao, gB, gC, gD, gE int32
	var gF, N, gG, gH, gI, gJ, gK, bz, ap, du, bA, dv, gL, gM, gN, gO int32
	var gP, gQ, gR, bB, gS, dw, bC, bD, bE, gT, dx, gU, gV, F, gW, dy int32
	var gX, gY, dz, bF, gZ, dA, g0, g1, dB, dC, dD, g2, g3, g4, g5, g6 int32
	var g7, O, g8, g9, ha, dE, dF, hb, aq, hc, dG, hd, he, hf, hg, hh int32
	var bG, hi, hj, hk, bH, bI, dH, hl, hm, hn, ho, hp, hq, hr, bJ, hs int32
	var ht, P, hu, ar, as, hv, dI, hw, hx, dJ, hy, at, hz, bK, hA, hB int32
	var dK, hC, dL, dM, hD, hE, hF, hG, hH, hI, bL, hJ, hK, hL, dN, hM int32
	var bM, hN, dO, dP, au, dQ, hO, bN, hP, dR, dS, dT, dU, A, dV, Q int32
	var hQ, av, hR, aw, hS, dW, hT, hU, hV, hW, hX, R, hY, hZ, h0, h1 int32
	var h2, bO, bP, bQ, ax, dX, h3, h4, h5, h6, h7, h8, h9, dY, ia, ib int32
	var ay, ic, az, id, dZ, ie, ig, d0, ih, ii, ij, ik, il, im, in, S int32
	var io, ip, iq, d1, ir, bR, is, d2, d3, it, d4, aA, aB, iu, iv, aC int32
	var iw, d5, ix, iy, iz, iA, iB, aD, iC, iD, iE, iF, bS, aE, aF, d6 int32
	var iG, iH, iI, iJ, iK, iL, iM, bT, iN, iO, d7, T, iP, d8, iQ, iR int32
	var bU, iS, bV, iT, bW, iU, iV, d9, iW, ea, eb, iX, iY, iZ, i0, i1 int32
	var i2, aG, i3, i4, i5, ec, i6, bX, i7, ed, ee, ef, i8, eg, eh, ei int32
	var ej, aH, bY, bZ, b0, i9, b1, ja, jb, jc, jd, je, b2, jf, jg, jh int32
	var v, b3, ek, ji, jj, jk, jl, jm, jn, jo, b4, jp, jq, jr, js, aI int32
	var jt, b5, el, ju, aJ, b6, b7, G, jv, em, jw, jx, b8, jy, jz, en int32
	var jA, b9, ca, eo, ep, eq, cb, cc, jB, jC, er, jD, es, et, eu, jE int32
	var jF, jG, jH, jI, jJ, cd, jK, jL, jM, jN, jO, ev, ce, cf, cg, ch int32
	var jP, jQ, aK, jR, jS, jT, p, r, ci, s, t, jU, jV, jW, aL, jX int32
	var jY, cj, jZ, ew, ex, ey, ez, j0, ck, j1, aM, j2, U, j3, j4, j5 int32
	var j6, j7, j8, cl, j9, ka, kb, cm, cn, co, kc, kd, ke, kf, kg, kh int32
	var ki, kj, eA, eB, kk, kl, km, kn, ko, kp, kq, cp, kr, ks, kt, ku int32
	var kv, eC, kw, aN, kx, cq, ky, kz, kA, kB, kC, aO, kD, kE, kF, kG int32
	var B, cr, cs, eD, kH, kI, kJ, kK, kL, kM, kN, ct, kO, kP, eE, eF int32
	var H, kQ, cu, eG, cv, eH, kR, aP, kS, cw, kT, kU, eI, kV, kW, kX int32
	var kY, eJ, eK, kZ, k0, k1, k2, k3, eL, k4, k5, eM, k6, k7, k8, k9 int32
	var la, lb, aQ, lc, ld, le, lf, eN, lg, lh, aR, li, lj, aS, lk, aT int32
	var ll, eO, lm, ln, lo, lp, lq, V, lr, ls, lt, lu, lv, cx, cy, cz int32
	var aU, eP, lw, lx, ly, lz, lA, lB, lC, eQ, lD, lE, aV, lF, aW, lG int32
	var eR, lH, lI, eS, lJ, lK, lL, lM, lN, lO, lP, W, lQ, lR, lS, eT int32
	var lT, aX, lU, aY, lV, lW, lX, cA, lY, aZ, cB, lZ, eU, l2, l3, l4 int32
	var l5, l6, a0, l7, l8, l9, ma, cC, a1, a2, eV, mb, mc, md, me, mf int32
	var mg, mh, cD, mi, mj, eW, X, mk, eX, ml, mm, cE, mn, cF, mo, cG int32
	var mp, mq, eY, mr, eZ, e0, ms, mt, mu, mv, mw, mx, a3, my, mz, mA int32
	var e1, mB, a4, mC, Y, e2, e3, e4, cH, cI, cJ, mD, Z, a5, a6, mE int32
	var mF, mG, cK, aa, e5, mH, mI, ab, a7, mJ, a8, mK, mL, mM, mN, mO int32
	var ac, mP, mQ, mR, mS, mT, cL, a9, e6, cM, e7, mU, mV, mW, mX, mY int32
	var mZ, m0, cN, m1, e8, cO, cP, cQ, m2, e9, m3, m4, I, m5, fa, m6 int32
	var m7, fb, cR, m8, fc, m9, na, fd, fe, ff, nb, nc, nd, ne, nf, ng int32
	var ad, nh, ni, nj, fg, nk, ba, nl, fh, nm, nn, no, np, nq, cS, nr int32
	var ns, nt, cT, cU, fi, nu, nv, nw, nx, ny, nz, nA, cV, nB, nC, ae int32
	var nD, bb, bc, nE, fj, nF, nG, fk, nH, bd, nI, cW, nJ, nK, fl, nL int32
	var fm, fn, nM, nN, nO, nP, nQ, nR, cX, nS, nT, nU, fo, nV, cY, nW int32
	var fp, fq, w, y, fr, nX, nY, nZ, cZ, fs, ft, be, n0, bf, n1, fu int32
	var n2, fv, bg, bh, bi, bj, n3, n4, n5, c0, n6, c1, fw, fx, fy, n7 int32
	var c2, fz, c3, c4, c5, n8, n9, af, bk, oa, bl, ob, oc, od, oe, of int32
	var ag, og, oh, oi, oj, ok, c6, bm, fA, c7, fB, ol, om, on, oo, op int32
	var oq, or, c8, os, fC, c9, da, db, ot, fD, ou, ov, J, ow, fE, ox int32
	var oy, fF, dc, oz, fG, oA, oB, fH, fI, fJ, oC, oD, oE, oF, oG, oH int32
	var ah, oI, oJ, oK, fK, oL, bn, oM, fL, oN, oO, oP, oQ, oR, dd, oS int32
	var oT, oU, de, df, fM, oV, oW, oX, oY, oZ, o0, o1, dg, o2, o3, ai int32
	var o4, bo, bp, o5, fN, o6, o7, fO, o8, bq, o9, dh, pa, pb, fP, pc int32
	var fQ, fR, pd, pe, pf, pg, ph, pi, di, pj, pk, pl, fS, pm, fT, pn int32
	var fU, fV, fW, d, po, g, h, i, j, k, l, n, pp, pq, pr, ps int32
	var pt, pu, C, pv, pw, px int32
	var py int64
	_ = jC
	D = 0
	fX = m.G1
	if fX == 2 {
		goto K
	}
	o = l0
	q = l1
	dj = D
	dk = D
	dl = D
	aj = D
	f = D
L:
	f9 = m.G1
	if f9 == 2 {
		goto M
	}
	e = D
N:
	gg = m.G1
	if gg == 0 {
		goto O
	}
	ak = dj
	c = dk
	br = dl
P:
	gi = m.G1
	if gi == 0 {
		goto Q
	}
	u = ak
	bt = br
R:
	gk = m.G1
	do = 0
	if base.B2i32(gk == do)|base.B2i32(e == do) != 0 {
		goto S
	}
	bv = bt
T:
	gn = m.G1
	if gn == 0 {
		goto U
	}
	an = bv
V:
	gx = m.G1
	if gx == 0 {
		goto W
	}
	x = an
	E = aj
X:
	gy = m.G1
	if gy == 0 {
		goto Y
	}
	L = o
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	aq = u
ab:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	bM = L
ad:
	hN = m.G1
	if hN == 0 {
		goto ae
	}
	au = bM
	dQ = aq
af:
	hO = m.G1
	if hO == 0 {
		goto ag
	}
	dT = dQ
	dU = E
ah:
	A = au
	dV = dT
	Q = dU
ai:
	hQ = m.G1
	if hQ != 0 {
		goto aj
	}
	av = x & 2048
ak:
	hR = m.G1
	if hR == 0 {
		goto al
	}
	aw = av
am:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 3) != 0 {
		goto an
	}
	bR = aw
ao:
	is = m.G1
	if is == 0 {
		goto ap
	}
	aA = bR
	aB = x
aq:
	iu = m.G1
	if iu == 0 {
		goto ar
	}
	aC = A
as:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
	bX = aC
au:
	i7 = m.G1
	if i7 == 0 {
		goto av
	}
	ef = bX
aw:
	i8 = m.G1
	if i8 == 0 {
		goto ax
	}
	ei = q
	ej = aA
ay:
	aH = ef
	bY = ei
	bZ = ej
	b0 = aB
az:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 5) != 0 {
		goto aA
	}
aB:
	jO = m.G1
	if jO == 0 {
		goto aC
	}
	ev = aH
	ce = bY
	cf = bZ
	cg = b0
	ch = Q
aD:
	jP = m.G1
	if jP == 0 {
		goto aE
	}
	aK = ev
aF:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 6) != 0 {
		goto aG
	}
aH:
	jT = m.G1
	if jT == 0 {
		goto aI
	}
	p = aK
	r = ce
	ci = cf
	s = cg
	t = ch
aJ:
	jU = m.G1
	if jU == 0 {
		goto aK
	}
	aL = ci
aL:
	jX = m.G1
	if jX == 0 {
		goto aM
	}
	aM = aL
aN:
	j2 = m.G1
	if j2 == 0 {
		goto aO
	}
	U = aM
aP:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(e == 7) != 0 {
		goto aQ
	}
aR:
	kv = m.G1
	if kv == 0 {
		eN = U
		goto aS
	}
	eC = U
aT:
	kw = m.G1
	if kw != 0 {
		goto aU
	}
	aN = c + 44
aV:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 8) != 0 {
		goto aW
	}
aX:
	eN = aN
aS:
	lg = m.G1
	if lg == 0 {
		goto aY
	}
	aR = eN
aZ:
	li = m.G1
	if li == 0 {
		goto a0
	}
	aS = aR
a1:
	lk = m.G1
	if lk == 0 {
		goto a2
	}
	aT = aS
a3:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(e == 9) != 0 {
		goto a4
	}
	aX = aT
a5:
	lU = m.G1
	if lU == 0 {
		goto a6
	}
	aZ = p
	cB = aX
a7:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(e == 10) != 0 {
		goto a8
	}
	a4 = aZ
a9:
	mC = m.G1
	if mC == 0 {
		goto ba
	}
	e3 = r
	e4 = cB
bb:
	cH = a4
	cI = e3
	cJ = e4
h:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	Z = cH
	a5 = cI
	a6 = cJ
i:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(e == 11) != 0 {
		goto bd
	}
be:
	mG = m.G1
	if mG == 0 {
		goto bf
	}
	cK = Z
	aa = a5
	e5 = a6
bg:
	mH = m.G1
	if mH == 0 {
		goto bh
	}
	ab = cK
	a7 = e5
bi:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 12) != 0 {
		goto bj
	}
	ba = a7
bk:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(e == 13) != 0 {
		goto bl
	}
	cY = ab
bm:
	nW = m.G1
	if nW == 0 {
		goto bn
	}
	w = cY
	y = aa
	fr = ba
bo:
	nX = m.G1
	if nX == 0 {
		goto bp
	}
	be = fr
bq:
	n0 = m.G1
	if n0 == 0 {
		goto br
	}
	bg = be
	bh = s
	bi = t
	bj = f
bs:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(e == 14) != 0 {
		goto bt
	}
	c0 = w
bu:
	n6 = m.G1
	if n6 == 0 {
		goto bv
	}
	c2 = c0
	fz = bg
	c3 = bh
	c4 = bi
	c5 = bj
bw:
	n8 = m.G1
	if n8 == 0 {
		goto bx
	}
	af = c2
	bk = fz
by:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(e == 15) != 0 {
		goto bz
	}
	bn = bk
bA:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(e == 16) != 0 {
		goto bB
	}
	fT = af
bC:
	pn = m.G1
	if pn == 0 {
		goto bD
	}
	fW = bn
bE:
	d = fW
a:
	po = m.G1
	if po == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 28
	f1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = f2
	q = f8
	dj = f3
	dk = f4
	dl = f5
	aj = f6
	f = f7
	goto L
b:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = n
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 28
	m.StepsLeft = b
	return 0
M:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	e = gf
	goto N
O:
	gh = m.G0
	dm = gh + -64
	m.G0 = dm
	ak = 1
	c = dm
	br = base.B2i32(o == 0)
	goto P
Q:
	if br != 0 {
		d = ak
		goto a
	}
	if o&3 != 0 {
		d = ak
		goto a
	}
	bs = 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	dn = gj & bs
	if dn != 0 {
		d = bs
		goto a
	}
	u = bs
	bt = dn
	goto R
S:
	bu = 0
	m.StepsLeft = b - 1
	gl = Fn6551(m, o, 3633, bu, bu)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		g = o
		h = q
		i = u
		j = bt
		k = aj
		l = f
		n = bu
		goto b
	}
	bv = gl
	goto T
U:
	if bv == 0 {
		d = u
		goto a
	}
	K = 0
	gp = m.G0
	bw = gp - 16
	m.G0 = bw
	if o == K {
		am = K
		goto e
	}
	if o&3 != 0 {
		am = K
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, _consts[40]))
	if dp == 0 {
		goto bG
	}
	al = dp
bH:
	if al != 0 {
		goto bI
	}
bJ:
	by = al
j:
	m.StepsLeft = b - 1
	gs = Fn4342(m, by)
	a = m.M
	b = m.StepsLeft
	dr = gs
bK:
	ds = 0
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if gu == ds {
		am = ds
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+36)))
	am = base.B2i32(dr != gw)
e:
	m.G0 = bw + 16
	an = am
	goto V
bL:
	gt = *(*int32)(unsafe.Add(a, uint32(al+328)))
	dr = gt
	goto bK
bG:
	bx = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bx
	if bx == 0 {
		by = K
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	if dq == 0 {
		by = K
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	al = gq
	goto bH
bI:
	gr = *(*int32)(unsafe.Add(a, _consts[75]))
	if gr == 0 {
		goto bL
	}
	goto bJ
W:
	if an != 0 {
		ev = o
		ce = q
		cf = u
		cg = an
		ch = aj
		goto aD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	x = dt
	E = dt&31 - 11
	goto X
Y:
	switch E {
	case 0:
	case 1:
		au = o
		dQ = u
		goto af
	default:
		A = o
		dV = u
		Q = E
		goto ai
	case 15:
		d = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	gz = *(*int32)(unsafe.Add(a, _consts[76]))
	L = gz
	goto Z
aa:
	ao = 0
	gB = m.G1
	if gB == 2 {
		goto bM
	}
	bz = 16990607
	ap = c
	du = ao
	bA = ao
	dv = ao
bN:
	gL = m.G1
	if gL == 2 {
		goto bO
	}
	bB = ao
bP:
	gS = m.G1
	if gS == 0 {
		goto bQ
	}
	bD = du
	bE = dv
bR:
	gT = m.G1
	dx = 0
	if base.B2i32(gT == dx)|base.B2i32(bB == dx) != 0 {
		goto bS
	}
	F = bD
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	bF = bA
bV:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bB == 1) != 0 {
		goto bW
	}
bX:
	g1 = m.G1
	if g1 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = 1
	hb = m.G1
	if hb == dF {
		g = L
		h = q
		i = u
		j = x
		k = E
		l = f
		n = dF
		goto b
	}
	aq = dE
	goto ab
bM:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 20
	gF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(N)))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bz = gG
	ap = gK
	du = gH
	bA = gI
	dv = gJ
	goto bN
l:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = dD
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bE
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 20
	dE = 0
	goto k
bO:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bB = gR
	goto bP
bQ:
	dw = m.G0
	bC = dw - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = ap
	bD = dw
	bE = bC
	goto bR
bS:
	m.StepsLeft = b - 1
	gU = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		dB = bD
		dC = bA
		dD = 0
		goto l
	}
	F = gU
	goto bT
bU:
	dy = F + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if gX&32 != 0 {
		goto bZ
	}
	dz = dy
b0:
	bF = dz
	goto bV
bZ:
	gY = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = gY
	goto b0
bW:
	m.StepsLeft = b - 1
	Fn7335(m, F, bF, bz, ap)
	a = m.M
	b = m.StepsLeft
	dA = 1
	g0 = m.G1
	if g0 == dA {
		dB = F
		dC = bF
		dD = dA
		goto l
	}
	goto bX
bY:
	m.G0 = bE + 16
	dE = F
	goto k
ac:
	dG = 0
	hd = m.G1
	if hd == 2 {
		goto b1
	}
	bH = L
	bI = aq
	dH = dG
b2:
	hl = m.G1
	if hl == 2 {
		goto b3
	}
	bJ = dG
b4:
	hs = m.G1
	if hs == 0 {
		goto b5
	}
	ar = bI
	as = dH
b6:
	hv = m.G1
	dI = 0
	if base.B2i32(hv == dI)|base.B2i32(bJ == dI) != 0 {
		goto b7
	}
	dJ = ar
b8:
	hy = m.G1
	if hy != 0 {
		goto b9
	}
	at = as + 8
ca:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bJ == 1) != 0 {
		goto cb
	}
	dK = at
cc:
	hC = m.G1
	if hC == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hM = m.G1
	if hM == 1 {
		g = L
		h = q
		i = aq
		j = x
		k = E
		l = f
		n = 2
		goto b
	}
	bM = dN
	goto ad
b1:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bG)))
	hj = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = hi
	bI = hk
	dH = hj
	goto b2
n:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = dM
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = as
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 12
	dN = 0
	goto m
b3:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bJ = hr
	goto b4
b5:
	ht = m.G0
	P = ht - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bI
	hu = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = hu
	ar = P + 8
	as = P
	goto b6
b7:
	m.StepsLeft = b - 1
	hw = Fn7496(m, ar)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		dL = ar
		dM = 0
		goto n
	}
	dJ = hw
	goto b8
b9:
	at = dJ
	goto ca
cb:
	bK = 1
	m.StepsLeft = b - 1
	hA = Fn5978(m, bK, at, bH)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == bK {
		dL = at
		dM = bK
		goto n
	}
	dK = hA
	goto cc
cd:
	m.G0 = as + 16
	dN = dK
	goto m
ae:
	dO = 2
	dP = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if dP == 0 {
		d = dO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = bM
	d = dO
	goto a
ag:
	bN = au + 16
	hP = *(*int32)(unsafe.Add(a, uint32(bN)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(hP&-2+61))))
	dS = base.B2i32(dR&1 == 0)
	if dR&1 == 0 {
		p = au
		r = q
		ci = bN
		s = x
		t = dS
		goto aJ
	}
	dT = bN
	dU = dS
	goto ah
aj:
	av = dV
	goto ak
al:
	if av != 0 {
		aH = A
		bY = q
		bZ = av
		b0 = x
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aw = c + 44
	goto am
an:
	dW = 0
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	bO = 3635
	bP = A
	bQ = 3636
	ax = aw
	dX = dW
cf:
	h3 = m.G1
	if h3 == 2 {
		goto cg
	}
	dY = dW
ch:
	ia = m.G1
	if ia == 0 {
		goto ci
	}
	az = dX
cj:
	id = m.G1
	dZ = 0
	if base.B2i32(id == dZ)|base.B2i32(dY == dZ) != 0 {
		goto ck
	}
	d0 = ax
cl:
	ih = m.G1
	if ih == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ir = m.G1
	if ir == 1 {
		g = A
		h = q
		i = aw
		j = x
		k = Q
		l = f
		n = 3
		goto b
	}
	bR = d1
	goto ao
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(R)))
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bO = hY
	bP = hZ
	bQ = h0
	ax = h1
	dX = h2
	goto cf
cn:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bO
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = az
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 20
	d1 = 0
	goto o
cg:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	dY = h9
	goto ch
ci:
	ib = m.G0
	ay = ib - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 0
	ic = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ic
	az = ay
	goto cj
ck:
	m.StepsLeft = b - 1
	ie = Fn4040(m, bO, bP, bQ, ax, az)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cn
	}
	d0 = ie
	goto cl
cm:
	m.G0 = az + 16
	d1 = d0
	goto o
ap:
	if bR != 0 {
		d4 = *(*int32)(unsafe.Add(a, uint32(A)))
		aA = d4 & 2048
		aB = d4
		goto aq
	}
	d2 = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if d3 == 0 {
		d = d2
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d3))) = it
	d = d2
	goto a
ar:
	if aA != 0 {
		ef = A
		goto aw
	}
	iv = *(*int32)(unsafe.Add(a, _consts[76]))
	aC = iv
	goto as
at:
	d5 = 0
	ix = m.G1
	if ix == 2 {
		goto co
	}
	bS = aC
	aE = 16779752
	aF = 40
	d6 = d5
cp:
	iG = m.G1
	if iG == 2 {
		goto cq
	}
	bT = d5
cr:
	iN = m.G1
	if iN == 0 {
		goto cs
	}
	T = d6
ct:
	iP = m.G1
	d8 = 0
	if base.B2i32(iP == d8)|base.B2i32(bT == d8) != 0 {
		goto cu
	}
	bU = aE
cv:
	iS = m.G1
	if iS == 0 {
		goto cw
	}
	bV = bU
cx:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(bT == 1) != 0 {
		goto cy
	}
	d9 = aF
cz:
	iW = m.G1
	if iW == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i6 = m.G1
	if i6 == 1 {
		g = aC
		h = q
		i = aA
		j = aB
		k = Q
		l = f
		n = 4
		goto b
	}
	bX = ec
	goto au
co:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aD)))
	iD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bS = iC
	aE = iF
	aF = iD
	d6 = iE
	goto cp
q:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = eb
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bS
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = T
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	ec = 0
	goto p
cq:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	bT = iM
	goto cr
cs:
	iO = m.G0
	d7 = iO - 16
	m.G0 = d7
	T = d7
	goto ct
cu:
	m.StepsLeft = b - 1
	iQ = Fn7433(m, aE, aF)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		ea = aE
		eb = 0
		goto q
	}
	bU = iQ
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bU
	bV = T + 12
	goto cx
cy:
	bW = 1
	m.StepsLeft = b - 1
	iU = Fn5978(m, bW, bV, bS)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == bW {
		ea = bV
		eb = bW
		goto q
	}
	d9 = iU
	goto cz
cA:
	m.G0 = T + 16
	ec = d9
	goto p
av:
	ed = 2
	ee = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if ee == 0 {
		d = ed
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = bX
	d = ed
	goto a
ax:
	eg = 1
	eh = aB & 256
	if eh != 0 {
		d = eg
		goto a
	}
	ei = eh
	ej = eg
	goto ay
aA:
	b1 = 0
	ja = m.G1
	if ja == 2 {
		goto cB
	}
	v = aH
	b3 = b1
	ek = b1
cC:
	ji = m.G1
	if ji == 2 {
		goto cD
	}
	b4 = b1
cE:
	jp = m.G1
	if jp == 0 {
		goto cF
	}
	aI = ek
cG:
	jt = m.G1
	if jt == 0 {
		goto cH
	}
	b7 = b3
	G = aI
cI:
	jv = m.G1
	em = 0
	if base.B2i32(jv == em)|base.B2i32(b4 == em) != 0 {
		goto cJ
	}
	b8 = b7
cK:
	jy = m.G1
	if jy == 0 {
		goto cL
	}
	ep = b8
	eq = G
cM:
	cb = ep
	cc = eq
r:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(b4 == 1) != 0 {
		goto cN
	}
c:
	jN = m.G1
	if jN == 1 {
		g = aH
		h = bY
		i = bZ
		j = b0
		k = Q
		l = f
		n = 5
		goto b
	}
	goto aB
cB:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 12
	je = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(b2)))
	jg = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	v = jf
	b3 = jh
	ek = jg
	goto cC
s:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = eu
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = v
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = es
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 12
	goto c
cD:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	b4 = jo
	goto cE
cF:
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	if jq&31 != 1 {
		goto c
	}
	jr = *(*int32)(unsafe.Add(a, _consts[40]))
	if jr != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	js = Fn4384(m, v)
	a = m.M
	b = m.StepsLeft
	aI = base.B2i32(js == 0)
	goto cG
cH:
	if aI != 0 {
		cb = b3
		cc = aI
		goto r
	}
	if v == 0 {
		goto d
	}
	if v&3 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b5&31 != 26 {
		goto d
	}
	if b5&127002 == 53274 {
		goto d
	}
	if b5&131072 != 0 {
		goto cO
	}
	el = 1610612736
cP:
	aJ = el
cQ:
	b6 = aJ & 335544320
	if b6 != 0 {
		cb = b6
		cc = aJ
		goto r
	}
	b7 = b6
	G = aJ
	goto cI
d:
	ju = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aJ = ju
	goto cQ
cO:
	el = 1879048193
	goto cP
cJ:
	m.StepsLeft = b - 1
	jw = Fn7290(m, G)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		es = b7
		et = G
		eu = 0
		goto s
	}
	b8 = jw
	goto cK
cL:
	if b8&67108864 != 0 {
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, _consts[78]))
	en = jz + G&524287*20
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(en+16))))
	b9 = int32(uint32(G)>>19) & 255
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(en+17))))
	if uint32(ca) < uint32(b9) {
		goto cR
	}
	eo = ca
cS:
	if uint32(eo) <= uint32(jA) {
		goto c
	}
	ep = ca
	eq = b9
	goto cM
cR:
	eo = b9
	goto cS
cN:
	m.StepsLeft = b - 1
	jC = Fn4374(m, v)
	a = m.M
	b = m.StepsLeft
	er = 1
	jD = m.G1
	if jD == er {
		es = cb
		et = cc
		eu = er
		goto s
	}
	goto c
aC:
	d = 0
	goto a
aE:
	jQ = *(*int32)(unsafe.Add(a, _consts[79]))
	aK = jQ
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3887(m, aK, 16820804, 0)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		g = aK
		h = ce
		i = cf
		j = cg
		k = ch
		l = f
		n = 6
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	jV = *(*int32)(unsafe.Add(a, uint32(ci)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(jV&-2+60))))
	aL = base.B2i32(jW&128 == 0)
	goto aL
aM:
	if aL != 0 {
		w = p
		y = r
		fr = aL
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	jY = m.G0
	cj = jY - 16
	m.G0 = cj
	jZ = *(*int32)(unsafe.Add(a, _consts[41]))
	ew = *(*int32)(unsafe.Add(a, _consts[40]))
	if ew != 0 {
		ck = ew
		goto t
	}
	ex = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ex
	ey = 0
	ez = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	if ez == ey {
		ck = ey
		goto t
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ez+12)))
	ck = j0
t:
	j1 = *(*int32)(unsafe.Add(a, uint32(jZ+44)))
	m.G0 = cj + 16
	aM = base.B2i32(base.B2i32(j1 == ck) == 0)
	goto aN
aO:
	if aM != 0 {
		eC = aM
		goto aT
	}
	U = c + 44
	goto aP
aQ:
	j4 = m.G1
	if j4 == 2 {
		goto cT
	}
	cm = p
	cn = 3637
	co = U
cU:
	kc = m.G1
	kd = m.G1
	if kd == 2 {
		goto cV
	}
	eA = 0
cW:
	if base.B2i32(kc == 0)|base.B2i32(eA == 0) != 0 {
		goto cX
	}
u:
	ku = m.G1
	if ku == 1 {
		g = p
		h = r
		i = U
		j = s
		k = t
		l = f
		n = 7
		goto b
	}
	goto aR
cT:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 12
	j8 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	ka = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	cm = j9
	cn = ka
	co = kb
	goto cU
cY:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cm
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = co
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	goto u
cV:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	eA = kj
	goto cW
cX:
	eB = 1
	m.StepsLeft = b - 1
	Fn4484(m, cm, cn, co, eB)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == eB {
		goto cY
	}
	goto u
aU:
	aN = eC
	goto aV
aW:
	cq = 0
	ky = m.G1
	if ky == 2 {
		goto cZ
	}
	B = p
	cr = 3637
	cs = aN
	eD = cq
c0:
	kH = m.G1
	if kH == 2 {
		goto c1
	}
	ct = cq
c2:
	kO = m.G1
	if kO == 0 {
		goto c3
	}
	eF = cq
	H = eD
c4:
	kQ = m.G1
	if kQ == 0 {
		goto c5
	}
c6:
	kY = m.G1
	eJ = 0
	if base.B2i32(kY == eJ)|base.B2i32(ct == eJ) != 0 {
		goto c7
	}
c8:
	k0 = m.G1
	if k0 == 0 {
		goto c9
	}
da:
	k1 = m.G1
	if k1 == 0 {
		goto db
	}
dc:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(ct == 1) != 0 {
		goto dd
	}
de:
	k5 = m.G1
	if k5 == 0 {
		goto df
	}
v:
	lf = m.G1
	if lf == 1 {
		g = p
		h = r
		i = aN
		j = s
		k = t
		l = f
		n = 8
		goto b
	}
	goto aX
cZ:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 16
	kC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(aO)))
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	B = kD
	cr = kG
	cs = kE
	eD = kF
	goto c0
w:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = eM
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = H
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	goto v
c1:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	ct = kN
	goto c2
c3:
	kP = m.G0
	eE = kP - 16
	m.G0 = eE
	eF = base.B2i32(B == 0)
	H = eE
	goto c4
c5:
	if eF != 0 {
		goto f
	}
	if B&3 != 0 {
		goto f
	}
	cu = 0
	eG = *(*int32)(unsafe.Add(a, _consts[40]))
	if eG == cu {
		goto dg
	}
	aP = eG
dh:
	if aP != 0 {
		goto di
	}
dj:
	cw = aP
x:
	m.StepsLeft = b - 1
	kT = Fn4342(m, cw)
	a = m.M
	b = m.StepsLeft
	eI = kT
dk:
	kV = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if kV == 0 {
		goto f
	}
	kW = *(*int32)(unsafe.Add(a, uint32(B&-65536)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW+36)))
	if eI != kX {
		goto da
	}
f:
	goto c6
dl:
	kU = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	eI = kU
	goto dk
dg:
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cv
	if cv == 0 {
		cw = cu
		goto x
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	if eH == 0 {
		cw = cu
		goto x
	}
	kR = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	aP = kR
	goto dh
di:
	kS = *(*int32)(unsafe.Add(a, _consts[75]))
	if kS == 0 {
		goto dl
	}
	goto dj
c7:
	eK = 1
	m.StepsLeft = b - 1
	Fn4484(m, B, cr, cs, eK)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == eK {
		eM = 0
		goto w
	}
	goto c8
c9:
	m.G0 = H + 16
	goto v
db:
	m.StepsLeft = b - 1
	k2 = Fn4488(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H))) = k2
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn3907(m, 16820861, H)
	a = m.M
	b = m.StepsLeft
	eL = 1
	k4 = m.G1
	if k4 == eL {
		eM = eL
		goto w
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	lh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = lh
	goto aZ
a0:
	if aR != 0 {
		cK = p
		aa = r
		e5 = aR
		goto bg
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aS = lj & 8
	goto a1
a2:
	if aS != 0 {
		Z = p
		a5 = r
		a6 = aS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aT = c + 44
	goto a3
a4:
	eO = 0
	lm = m.G1
	if lm == 2 {
		goto dm
	}
	cx = 3635
	cy = p
	cz = 3636
	aU = aT
	eP = eO
dn:
	lw = m.G1
	if lw == 2 {
		goto do
	}
	eQ = eO
dp:
	lD = m.G1
	if lD == 0 {
		goto dq
	}
	aW = eP
dr:
	lG = m.G1
	eR = 0
	if base.B2i32(lG == eR)|base.B2i32(eQ == eR) != 0 {
		goto ds
	}
	eS = aU
dt:
	lJ = m.G1
	if lJ == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lT = m.G1
	if lT == 1 {
		g = p
		h = r
		i = aT
		j = s
		k = t
		l = f
		n = 9
		goto b
	}
	aX = eT
	goto a5
dm:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 20
	lq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(V)))
	ls = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cx = lr
	cy = ls
	cz = lt
	aU = lu
	eP = lv
	goto dn
dv:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aW
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	eT = 0
	goto y
do:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	eQ = lC
	goto dp
dq:
	lE = m.G0
	aV = lE - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 0
	lF = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(aV))) = lF
	aW = aV
	goto dr
ds:
	m.StepsLeft = b - 1
	lH = Fn4040(m, cx, cy, cz, aU, aW)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto dv
	}
	eS = lH
	goto dt
du:
	m.G0 = aW + 16
	eT = eS
	goto y
a6:
	if aX == 0 {
		goto dw
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	cA = lX & 8
	if cA != 0 {
		Z = p
		a5 = r
		a6 = cA
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, _consts[76]))
	aZ = lY
	cB = cA
	goto a7
dw:
	aY = *(*int32)(unsafe.Add(a, uint32(r+20)))
	lV = base.B2i32(aY == 0)
	if aY == 0 {
		cH = aY
		cI = lV
		cJ = aX
		goto h
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lW
	d = 2
	goto a
a8:
	eU = 0
	l2 = m.G1
	if l2 == 2 {
		goto dx
	}
	cC = aZ
	a1 = 16779752
	a2 = 40
	eV = eU
dy:
	mb = m.G1
	if mb == 2 {
		goto dz
	}
	cD = eU
dA:
	mi = m.G1
	if mi == 0 {
		goto dB
	}
	X = eV
dC:
	mk = m.G1
	eX = 0
	if base.B2i32(mk == eX)|base.B2i32(cD == eX) != 0 {
		goto dD
	}
	cE = a1
dE:
	mn = m.G1
	if mn == 0 {
		goto dF
	}
	cF = cE
dG:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(cD == 1) != 0 {
		goto dH
	}
	eY = a2
dI:
	mr = m.G1
	if mr == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mB = m.G1
	if mB == 1 {
		g = aZ
		h = r
		i = cB
		j = s
		k = t
		l = f
		n = 10
		goto b
	}
	a4 = e1
	goto a9
dx:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 16
	l6 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cC = l7
	a1 = ma
	a2 = l8
	eV = l9
	goto dy
A:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = e0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = X
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 16
	e1 = 0
	goto z
dz:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	cD = mh
	goto dA
dB:
	mj = m.G0
	eW = mj - 16
	m.G0 = eW
	X = eW
	goto dC
dD:
	m.StepsLeft = b - 1
	ml = Fn7433(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		eZ = a1
		e0 = 0
		goto A
	}
	cE = ml
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cE
	cF = X + 12
	goto dG
dH:
	cG = 1
	m.StepsLeft = b - 1
	mp = Fn5978(m, cG, cF, cC)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == cG {
		eZ = cF
		e0 = cG
		goto A
	}
	eY = mp
	goto dI
dJ:
	m.G0 = X + 16
	e1 = eY
	goto z
ba:
	Y = *(*int32)(unsafe.Add(a, uint32(r+20)))
	e2 = base.B2i32(Y == 0)
	if Y == 0 {
		cH = a4
		cI = e2
		cJ = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	e3 = e2
	e4 = Y
	goto bb
bc:
	d = 2
	goto a
bd:
	m.StepsLeft = b - 1
	Fn6521(m, Z)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		g = Z
		h = a5
		i = a6
		j = s
		k = t
		l = f
		n = 11
		goto b
	}
	goto be
bf:
	d = 1
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cK
	mI = *(*int32)(unsafe.Add(a, _consts[76]))
	ab = mI
	a7 = c + 32
	goto bi
bj:
	a8 = 0
	mK = m.G1
	if mK == 2 {
		goto dK
	}
	cL = 16801860
	a9 = a7
	e6 = a8
	cM = a8
	e7 = a8
dL:
	mU = m.G1
	if mU == 2 {
		goto dM
	}
	cN = a8
dN:
	m1 = m.G1
	if m1 == 0 {
		goto dO
	}
	cP = e6
	cQ = e7
dP:
	m2 = m.G1
	e9 = 0
	if base.B2i32(m2 == e9)|base.B2i32(cN == e9) != 0 {
		goto dQ
	}
	I = cP
dR:
	m5 = m.G1
	if m5 == 0 {
		goto dS
	}
	cR = cM
dT:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(cN == 1) != 0 {
		goto dU
	}
dV:
	na = m.G1
	if na == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nk = m.G1
	if nk == 1 {
		g = ab
		h = aa
		i = a7
		j = s
		k = t
		l = f
		n = 12
		goto b
	}
	ba = fg
	goto bk
dK:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 20
	mO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(ac)))
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cL = mP
	a9 = mT
	e6 = mQ
	cM = mR
	e7 = mS
	goto dL
C:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ff
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cQ
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 20
	fg = 0
	goto B
dM:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	cN = m0
	goto dN
dO:
	e8 = m.G0
	cO = e8 - 16
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = a9
	cP = e8
	cQ = cO
	goto dP
dQ:
	m.StepsLeft = b - 1
	m3 = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		fd = cP
		fe = cM
		ff = 0
		goto C
	}
	I = m3
	goto dR
dS:
	fa = I + 16
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if m6&32 != 0 {
		goto dX
	}
	fb = fa
dY:
	cR = fb
	goto dT
dX:
	m7 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = m7
	goto dY
dU:
	m.StepsLeft = b - 1
	Fn7335(m, I, cR, cL, a9)
	a = m.M
	b = m.StepsLeft
	fc = 1
	m9 = m.G1
	if m9 == fc {
		fd = I
		fe = cR
		ff = fc
		goto C
	}
	goto dV
dW:
	m.G0 = cQ + 16
	fg = I
	goto B
bl:
	fh = 0
	nm = m.G1
	if nm == 2 {
		goto dZ
	}
	cT = ab
	cU = ba
	fi = fh
d0:
	nu = m.G1
	if nu == 2 {
		goto d1
	}
	cV = fh
d2:
	nB = m.G1
	if nB == 0 {
		goto d3
	}
	bb = cU
	bc = fi
d4:
	nE = m.G1
	fj = 0
	if base.B2i32(nE == fj)|base.B2i32(cV == fj) != 0 {
		goto d5
	}
	fk = bb
d6:
	nH = m.G1
	if nH != 0 {
		goto d7
	}
	bd = bc + 8
d8:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(cV == 1) != 0 {
		goto d9
	}
	fl = bd
ea:
	nL = m.G1
	if nL == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nV = m.G1
	if nV == 1 {
		g = ab
		h = aa
		i = ba
		j = s
		k = t
		l = f
		n = 13
		goto b
	}
	cY = fo
	goto bm
dZ:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 12
	nq = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(cS)))
	ns = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = nr
	cU = nt
	fi = ns
	goto d0
E:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = fn
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cT
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = bc
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 12
	fo = 0
	goto D
d1:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	cV = nA
	goto d2
d3:
	nC = m.G0
	ae = nC - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cU
	nD = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = nD
	bb = ae + 8
	bc = ae
	goto d4
d5:
	m.StepsLeft = b - 1
	nF = Fn7496(m, bb)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		fm = bb
		fn = 0
		goto E
	}
	fk = nF
	goto d6
d7:
	bd = fk
	goto d8
d9:
	cW = 1
	m.StepsLeft = b - 1
	nJ = Fn5978(m, cW, bd, cT)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == cW {
		fm = bd
		fn = cW
		goto E
	}
	fl = nJ
	goto ea
eb:
	m.G0 = bc + 16
	fo = fl
	goto D
bn:
	fp = 2
	fq = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	if fq == 0 {
		d = fp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = cY
	d = fp
	goto a
bp:
	if w == 0 {
		goto g
	}
	if w&3 != 0 {
		goto g
	}
	nY = *(*int32)(unsafe.Add(a, uint32(w)))
	if nY&31 != 12 {
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cZ = nZ & -2
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cZ == 18065712 {
		ft = 6
		goto ed
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cZ+52)))
	if fs != 0 {
		cZ = fs
		goto ec
	}
g:
	ft = 0
ed:
	be = base.B2i32(ft == 0)
	goto bq
br:
	if be != 0 {
		c2 = w
		fz = be
		c3 = s
		c4 = t
		c5 = f
		goto bw
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	n1 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bf
	fu = y + 16
	n2 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if n2 != 0 {
		goto ee
	}
	fv = bf
ef:
	bg = 0
	bh = fu
	bi = fv
	bj = c + 40
	goto bs
ee:
	fv = c + 44
	goto ef
bt:
	m.StepsLeft = b - 1
	n4 = Fn8726(m, w, 10, bi, bj)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		g = w
		h = y
		i = bg
		j = bh
		k = bi
		l = bj
		n = 14
		goto b
	}
	c0 = n4
	goto bu
bv:
	if c0 != 0 {
		d = bg
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c1 == 0 {
		goto F
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fw == 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fw
	py = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c1+4))) = py
F:
	fx = 2
	fy = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if fy == 0 {
		d = fx
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(fy))) = n7
	d = fx
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c2
	n9 = *(*int32)(unsafe.Add(a, _consts[76]))
	af = n9
	bk = c + 16
	goto by
bz:
	bl = 0
	ob = m.G1
	if ob == 2 {
		goto eg
	}
	c6 = 16990607
	bm = bk
	fA = bl
	c7 = bl
	fB = bl
eh:
	ol = m.G1
	if ol == 2 {
		goto ei
	}
	c8 = bl
ej:
	os = m.G1
	if os == 0 {
		goto ek
	}
	da = fA
	db = fB
el:
	ot = m.G1
	fD = 0
	if base.B2i32(ot == fD)|base.B2i32(c8 == fD) != 0 {
		goto em
	}
	J = da
en:
	ow = m.G1
	if ow == 0 {
		goto eo
	}
	dc = c7
ep:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c8 == 1) != 0 {
		goto eq
	}
er:
	oB = m.G1
	if oB == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oL = m.G1
	if oL == 1 {
		g = af
		h = y
		i = bk
		j = c3
		k = c4
		l = c5
		n = 15
		goto b
	}
	bn = fK
	goto bA
eg:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 20
	of = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(ag)))
	oh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ok = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c6 = og
	bm = ok
	fA = oh
	c7 = oi
	fB = oj
	goto eh
H:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = fJ
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = fI
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = db
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 20
	fK = 0
	goto G
ei:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	c8 = or
	goto ej
ek:
	fC = m.G0
	c9 = fC - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = bm
	da = fC
	db = c9
	goto el
em:
	m.StepsLeft = b - 1
	ou = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		fH = da
		fI = c7
		fJ = 0
		goto H
	}
	J = ou
	goto en
eo:
	fE = J + 16
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ox&32 != 0 {
		goto et
	}
	fF = fE
eu:
	dc = fF
	goto ep
et:
	oy = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = oy
	goto eu
eq:
	m.StepsLeft = b - 1
	Fn7335(m, J, dc, c6, bm)
	a = m.M
	b = m.StepsLeft
	fG = 1
	oA = m.G1
	if oA == fG {
		fH = J
		fI = dc
		fJ = fG
		goto H
	}
	goto er
es:
	m.G0 = db + 16
	fK = J
	goto G
bB:
	fL = 0
	oN = m.G1
	if oN == 2 {
		goto ev
	}
	de = af
	df = bn
	fM = fL
ew:
	oV = m.G1
	if oV == 2 {
		goto ex
	}
	dg = fL
ey:
	o2 = m.G1
	if o2 == 0 {
		goto ez
	}
	bo = df
	bp = fM
eA:
	o5 = m.G1
	fN = 0
	if base.B2i32(o5 == fN)|base.B2i32(dg == fN) != 0 {
		goto eB
	}
	fO = bo
eC:
	o8 = m.G1
	if o8 != 0 {
		goto eD
	}
	bq = bp + 8
eE:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(dg == 1) != 0 {
		goto eF
	}
	fP = bq
eG:
	pc = m.G1
	if pc == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pm = m.G1
	if pm == 1 {
		g = af
		h = y
		i = bn
		j = c3
		k = c4
		l = c5
		n = 16
		goto b
	}
	fT = fS
	goto bC
ev:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 12
	oR = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(dd)))
	oT = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = oS
	df = oU
	fM = oT
	goto ew
J:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = fR
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bp
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	fS = 0
	goto I
ex:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	dg = o1
	goto ey
ez:
	o3 = m.G0
	ai = o3 - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = df
	o4 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = o4
	bo = ai + 8
	bp = ai
	goto eA
eB:
	m.StepsLeft = b - 1
	o6 = Fn7496(m, bo)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		fQ = bo
		fR = 0
		goto J
	}
	fO = o6
	goto eC
eD:
	bq = fO
	goto eE
eF:
	dh = 1
	m.StepsLeft = b - 1
	pa = Fn5978(m, dh, bq, de)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == dh {
		fQ = bq
		fR = dh
		goto J
	}
	fP = pa
	goto eG
eH:
	m.G0 = bp + 16
	fS = fP
	goto I
bD:
	fU = 2
	fV = *(*int32)(unsafe.Add(a, uint32(y+20)))
	if fV == 0 {
		d = fU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = fT
	fW = fU
	goto bE
bF:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
}
func Fn6704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, fV, fW, fX, fY, fZ, i, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, a1, bE, aF, k, a2, dp, dq, ah, R, w, n, gb, gc, gd int32
	var ge, gf, gg, gh, o, gi, gj, bF, p, ai, gk, a3, gl, dr, gm, gn int32
	var d, gp, ds, a4, aG, gq, dt, du, a5, a6, gr, aH, gs, gt, gu, gv int32
	var gw, S, gx, gy, gz, gA, gB, gC, gD, bG, aI, bH, dv, dw, a7, a8 int32
	var gE, gF, gG, gH, gI, gJ, gK, a9, gL, gM, dx, ba, bb, gN, gO, bc int32
	var gP, dy, dz, gQ, gR, aJ, gS, dA, bd, gT, dB, gU, dC, gV, aj, gW int32
	var dD, gX, dE, bI, bJ, gY, gZ, g0, bK, g1, bL, bM, bN, bO, bP, g2 int32
	var g3, g4, g5, g6, g7, T, g8, g9, ha, dF, dG, hb, dH, dI, bQ, l int32
	var hc, hd, aK, aL, he, aM, hf, hg, hh, hi, hj, q, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, aN, bR, bS, bT, bU, bV, dJ, bW, bX, ht, hu int32
	var hv, hw, hx, hy, hz, bY, hA, hB, bZ, x, hC, dK, hD, hE, b0, hF int32
	var dL, dM, U, dN, b1, b2, b3, hG, hH, b4, b5, b6, be, b7, b8, hI int32
	var hJ, dO, hK, dP, hL, dQ, dR, dS, dT, hM, hN, hO, hP, hQ, hR, r int32
	var hS, hT, hU, dU, hV, dV, hW, dW, g, y, hX, hY, hZ, dX, h0, dY int32
	var dZ, bf, b9, ak, h1, d0, ca, cb, V, cc, h2, d1, d2, d3, bg, z int32
	var W, h3, d4, h4, h5, h6, d5, h7, h8, d6, bh, h9, ia, bi, d7, d8 int32
	var d9, aO, aP, aQ, aR, ib, ic, id, cd, ie, ce, ig, ea, eb, ec, ih int32
	var bj, bk, bl, cf, cg, ch, ci, cj, ck, ii, ij, ik, il, im, in, e int32
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, A int32
	var B, ed, ee, cl, cm, aS, aT, X, ef, Y, al, Z, aa, cn, iD, iE int32
	var iF, iG, iH, iI, iJ, ab, iK, eg, co, cp, s, aU, iL, eh, ei, iM int32
	var iN, h, iO, ej, bm, ac, iP, ek, el, bn, bo, iQ, aV, iR, iS, iT int32
	var iU, iV, ad, iW, iX, iY, iZ, i0, i1, i2, cq, aW, cr, em, en, bp int32
	var bq, i3, i4, i5, i6, i7, i8, i9, br, ja, jb, eo, bs, bt, jc, jd int32
	var bu, je, ep, eq, jf, jg, aX, jh, er, bv, ji, es, jj, et, jk, am int32
	var jl, eu, jm, ev, cs, ct, jn, jo, jp, cu, jq, cv, cw, cx, cy, cz int32
	var jr, js, jt, ju, jv, jw, ae, jx, jy, jz, ew, ex, jA, ey, bw, C int32
	var cA, jB, aY, jC, jD, jE, jF, jG, t, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, aZ, cB, cC, cD, cE, cF, ez, cG, cH, jQ, jR, jS, jT, jU int32
	var jV, jW, cI, jX, jY, cJ, D, jZ, eA, j0, j1, cK, j2, eB, eC, af int32
	var eD, cL, cM, cN, j3, j4, cO, cP, cQ, bx, cR, cS, j5, j6, eE, j7 int32
	var eF, j8, eG, eH, eI, eJ, j9, ka, kb, kc, kd, ke, u, kf, kg, kh int32
	var eK, ki, eL, kj, eM, by, ag, an, kk, eN, eO, eP, bz, cT, cU, E int32
	var cV, cW, a0, ao, cX, kl, eQ, eR, km, cY, eS, v, F, ap, kn, eT int32
	var eU, eV, eW, cZ, eX, eY, ko, aq, bA, kp, kq, kr, c0, ks, bB, eZ int32
	var e0, e1, e2, e3, e4, e5, c1, e6, c2, c3, kt, c4, e7, e8, e9, fa int32
	var fb, c5, c6, c7, c8, c9, da, db, dc, dd, ku, fc, kv, kw, de, kx int32
	var df, ky, fd, fe, ff, kz, fg, fh, fi, fj, dg, fk, fl, fm, fn, fo int32
	var fp, fq, kA, fr, kB, kC, kD, kE, kF, fs, kG, kH, dh, ft, kI, kJ int32
	var kK, kL, kM, kN, kO, fu, kP, kQ, bC, kR, di, dj, kS, fv, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, fw, k1, k2, k3, k4, k5, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, k6, k7, k8, k9, la, lb int32
	var f, lc, ld, le, fx, lf, fy, fz, dk, fA, fB, fC, fD, fE, fF, fG int32
	var lg, fH, dl, fI, fJ, fK, fL, fM, fN, fO, lh, fP, li, lj, lk, ll int32
	var lm, fQ, ln, lo, dm, fR, lp, lq, lr, ls, lt, lu, lv, fS, lw, lx int32
	var bD, ly, dn, do, lz, fT, lA, lB, lC, lD, lE, lF, lG, lH, fU, lI int32
	var lJ, lK, lL, lM, G, H, I, J, K, L, N, O, P, Q, lN, lO int32
	var lP, lQ, lR, lS, j, lT, lU, lV int32
	c = 0
	fV = m.G1
	if fV == 2 {
		goto t
	}
	a1 = l0
	bE = l1
	aF = l2
	k = l3
	a2 = c
	dp = c
	dq = c
	ah = c
	R = c
	w = c
	n = c
u:
	gb = m.G1
	if gb == 2 {
		goto v
	}
	o = c
w:
	gi = m.G1
	if gi == 0 {
		goto x
	}
	p = dp
	ai = dq
y:
	gk = m.G1
	if gk == 0 {
		goto z
	}
	a3 = bE
A:
	gl = m.G1
	dr = 0
	if base.B2i32(gl == dr)|base.B2i32(o == dr) != 0 {
		goto B
	}
	d = a2
C:
	gp = m.G1
	if gp == 0 {
		goto D
	}
	a4 = a3
	aG = aF
E:
	gq = m.G1
	if gq == 0 {
		goto F
	}
	a5 = a4
	a6 = aG
G:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
	dH = ah
I:
	dI = a5
	bQ = a6
	l = dH
J:
	hc = m.G1
	if hc == 0 {
		goto K
	}
	aK = dI
	aL = ai
L:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(o == 2) != 0 {
		goto M
	}
	dV = bQ
N:
	hW = m.G1
	if hW == 0 {
		goto O
	}
	g = dV
	y = R
P:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(o == 3) != 0 {
		goto Q
	}
	dX = k
R:
	h0 = m.G1
	if h0 == 0 {
		goto S
	}
	bf = aK
	b9 = dX
	ak = w
T:
	h1 = m.G1
	if bf != 0 {
		goto U
	}
	d0 = 1
V:
	if d0 == 0 {
		aO = bf
		aP = b9
		aQ = aL
		aR = n
		goto e
	}
	ca = bf
	cb = b9
	V = aL
	cc = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = m.G1
	if h2 == 0 {
		goto W
	}
	bg = ca
	z = cb
	W = cc
X:
	h3 = m.G1
	d4 = 0
	if W&base.B2i32(h3 == d4) == d4 {
		goto Y
	}
	bh = bg
Z:
	h9 = m.G1
	if h9 == 0 {
		goto aa
	}
	d8 = bh
	d9 = V
ab:
	aO = d8
	aP = z
	aQ = d9
	aR = W
e:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(o == 5) != 0 {
		goto ac
	}
	cd = g
ad:
	ie = m.G1
	if ie == 0 {
		goto ae
	}
	bj = aO
	bk = cd
	bl = aP
	cf = d
	cg = aQ
	ch = l
	ci = y
	cj = ak
	ck = aR
af:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(o == 6) != 0 {
		goto ag
	}
	fy = bk
ah:
	fz = bj
	dk = fy
	fA = bl
	fB = cf
	fC = cg
	fD = ch
	fE = ci
	fF = cj
	fG = ck
ai:
	lg = m.G1
	if lg == 0 {
		goto aj
	}
	fH = fz
	dl = dk
	fI = fA
	fJ = fB
	fK = fC
	fL = fD
	fM = fE
	fN = fF
	fO = fG
ak:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(o == 7) != 0 {
		goto al
	}
am:
	lM = m.G1
	if lM == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 44
	fZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(i)))
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = f0
	bE = ga
	aF = f1
	k = f2
	a2 = f3
	dp = f4
	dq = f5
	ah = f6
	R = f7
	w = f8
	n = f9
	goto u
a:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = Q
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = P
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 44
	m.StepsLeft = b
	return 0
v:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	o = gh
	goto w
x:
	gj = m.G0
	bF = gj - 16
	m.G0 = bF
	p = bF
	ai = bF
	goto y
z:
	if aF != 0 {
		bj = bE
		bk = aF
		bl = k
		cf = a2
		cg = ai
		ch = ah
		ci = R
		cj = w
		ck = n
		goto af
	}
	a3 = p + 8
	goto A
B:
	m.StepsLeft = b - 1
	gm = Fn3173(m, k, 32, a3)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		G = a3
		H = aF
		I = k
		J = a2
		K = ai
		L = ah
		N = R
		O = w
		P = n
		Q = 0
		goto a
	}
	d = gm
	goto C
D:
	ds = d << 1
	a4 = base.B2i32(255 < uint32(ds))
	aG = ds
	goto E
F:
	if a4 == 0 {
		goto ao
	}
	if 1073741824 <= uint32(aG) {
		fH = a4
		dl = aG
		fI = k
		fJ = d
		fK = ai
		fL = ah
		fM = R
		fN = w
		fO = n
		goto ak
	}
	a5 = d << 3
	a6 = p + 12
	goto G
ao:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	dt = (d<<3 + 15) & -16
	du = p - dt
	m.G0 = du
	dI = dt
	bQ = aG
	l = du
	goto J
H:
	aH = 0
	gs = m.G1
	if gs == 2 {
		goto ap
	}
	bG = a6
	aI = a5
	bH = 1
	dv = aH
	dw = aH
	a7 = aH
	a8 = aH
aq:
	gE = m.G1
	if gE == 2 {
		goto ar
	}
	a9 = aH
as:
	gL = m.G1
	if gL == 0 {
		goto at
	}
	ba = dv
	bb = dw
au:
	gN = m.G1
	if gN == 0 {
		goto av
	}
	bc = bG
aw:
	gP = m.G1
	dy = 0
	if base.B2i32(gP == dy)|base.B2i32(a9 == dy) != 0 {
		goto ax
	}
ay:
	gR = m.G1
	if gR == 0 {
		goto az
	}
	aJ = bc
aA:
	gS = m.G1
	if gS == 0 {
		goto aB
	}
	bd = ba
aC:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(a9 == 1) != 0 {
		goto aD
	}
	aj = bd
aE:
	gW = m.G1
	if gW == 0 {
		goto aF
	}
	bI = a7
	bJ = a8
aG:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(a9 == 2) != 0 {
		goto aH
	}
	bK = aJ
aI:
	g1 = m.G1
	if g1 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = 1
	hb = m.G1
	if hb == dG {
		G = a5
		H = a6
		I = k
		J = d
		K = ai
		L = ah
		N = R
		O = w
		P = n
		Q = dG
		goto a
	}
	dH = dF
	goto I
ap:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 28
	gw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(S)))
	gy = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(S)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bG = gx
	aI = gD
	bH = gy
	dv = gz
	dw = gA
	a7 = gB
	a8 = gC
	goto aq
c:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = bP
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = bO
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 28
	dF = 0
	goto g
ar:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	a9 = gK
	goto as
at:
	gM = m.G0
	dx = gM - 16
	m.G0 = dx
	ba = base.B2i32(0 <= aI)
	bb = dx
	goto au
av:
	if ba != 0 {
		aJ = bG
		goto aA
	}
	gO = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = gO
	goto aw
ax:
	dz = 0
	m.StepsLeft = b - 1
	Fn3887(m, bc, 16963171, dz)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		bL = bc
		bM = ba
		bN = a7
		bO = a8
		bP = dz
		goto c
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dA = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dA
	bd = dA
	goto aC
aD:
	dB = 0
	m.StepsLeft = b - 1
	gU = Fn4353(m, bd, dB, 32794, 1610612736, dB, 16)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gV = m.G1
	if gV == dC {
		bL = aJ
		bM = bd
		bN = a7
		bO = a8
		bP = dC
		goto c
	}
	aj = gU
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	dD = aj + 12
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(gX)
	dE = aj + 4
	*(*int64)(unsafe.Add(a, uint32(dE))) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aj
	bI = dD
	bJ = dE
	goto aG
aH:
	m.StepsLeft = b - 1
	gZ = Fn4485(m, aI)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		bL = aJ
		bM = aj
		bN = bI
		bO = bJ
		bP = 2
		goto c
	}
	bK = gZ
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bH)
	m.G0 = bb + 16
	dF = bK
	goto g
K:
	hd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = hd
	aL = 0
	goto L
M:
	aM = 0
	hf = m.G1
	if hf == 2 {
		goto aK
	}
	aN = k
	bR = l
	bS = d
	bT = 4
	bU = aM
	bV = 65
	dJ = aM
	bW = aM
	bX = aM
aL:
	ht = m.G1
	if ht == 2 {
		goto aM
	}
	bY = aM
aN:
	hA = m.G1
	if hA == 0 {
		goto aO
	}
	x = dJ
aP:
	hC = m.G1
	dK = 0
	if base.B2i32(hC == dK)|base.B2i32(bY == dK) != 0 {
		goto aQ
	}
	b0 = aN
aR:
	hF = m.G1
	if hF == 0 {
		goto aS
	}
	be = b0
	b7 = bW
	b8 = bX
aT:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bY == 1) != 0 {
		goto aU
	}
	dP = be
aV:
	hL = m.G1
	if hL == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hV = m.G1
	if hV == 1 {
		G = aK
		H = bQ
		I = k
		J = d
		K = aL
		L = l
		N = R
		O = w
		P = n
		Q = 2
		goto a
	}
	dV = dU
	goto N
aK:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 36
	hj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	hl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(q)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(q)+24))
	hq = *(*int32)(unsafe.Add(a, uint32(q)+28))
	hr = *(*int32)(unsafe.Add(a, uint32(q)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = hk
	bR = hs
	bS = hl
	bT = hm
	bU = hn
	bV = ho
	dJ = hp
	bW = hq
	bX = hr
	goto aL
i:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = dT
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = dR
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = dS
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 36
	dU = 0
	goto h
aM:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	bY = hz
	goto aN
aO:
	hB = m.G0
	bZ = hB - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aN
	x = bZ
	goto aP
aQ:
	m.StepsLeft = b - 1
	hD = Fn5989(m, aN)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		dQ = aN
		dR = bW
		dS = bX
		dT = 0
		goto i
	}
	b0 = hD
	goto aR
aS:
	dL = x + 12
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(dL))) = b0
	dM = 1
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if U&dM != 0 {
		goto aX
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b2&8192 != 0 {
		goto aY
	}
	b3 = -1
aZ:
	if b2&16384 == 0 {
		goto a0
	}
	b4 = int32(uint32(b2)>>15) & 511
	b5 = b3
	b6 = U + 12
j:
	be = b6
	b7 = b4
	b8 = b5
	goto aT
aX:
	dN = 1
	b1 = U >> 31
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = U>>(uint(dN)%32) ^ b1 - b1
	b4 = dM
	b5 = b1 | dN
	b6 = x + 8
	goto j
aY:
	b3 = 1
	goto aZ
a0:
	hG = *(*int32)(unsafe.Add(a, uint32(U+12)))
	hH = *(*int32)(unsafe.Add(a, uint32(U+16)))
	b4 = hG
	b5 = b3
	b6 = hH
	goto j
aU:
	m.StepsLeft = b - 1
	hJ = Fn3167(m, b8, be, b7, bR, bS, bT, bU, bV)
	a = m.M
	b = m.StepsLeft
	dO = 1
	hK = m.G1
	if hK == dO {
		dQ = be
		dR = b7
		dS = b8
		dT = dO
		goto i
	}
	dP = hJ
	goto aV
aW:
	m.G0 = x + 16
	dU = dP
	goto h
O:
	dW = d << 2
	g = dW + l
	y = dW
	goto P
Q:
	m.StepsLeft = b - 1
	hY = Fn6668(m, a1, g, y)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		G = aK
		H = g
		I = k
		J = d
		K = aL
		L = l
		N = y
		O = w
		P = n
		Q = 3
		goto a
	}
	dX = hY
	goto R
S:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	dZ = int32(base.Ui32(int32(-1)) >> (uint(aK) % 32))
	*(*int32)(unsafe.Add(a, uint32(g))) = dY & dZ
	bf = base.B2i32(d == 0)
	b9 = dY
	ak = dZ
	goto T
U:
	d0 = h1
	goto V
W:
	d1 = V << 2
	d2 = *(*int32)(unsafe.Add(a, uint32(l+d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(g+d1)))
	bg = d2
	z = d3
	W = base.B2i32(uint32(d3) <= uint32(d2))
	goto X
Y:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(o == 4) != 0 {
		goto a1
	}
	d5 = bg
a2:
	h7 = m.G1
	if h7 == 0 {
		goto a3
	}
	bh = d5
	goto Z
a1:
	m.StepsLeft = b - 1
	h5 = Fn6668(m, a1, g, y)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		G = bg
		H = g
		I = z
		J = d
		K = V
		L = l
		N = y
		O = ak
		P = W
		Q = 4
		goto a
	}
	d5 = h5
	goto a2
a3:
	h8 = *(*int32)(unsafe.Add(a, uint32(g)))
	d6 = ak & h8
	*(*int32)(unsafe.Add(a, uint32(g))) = d6
	ca = d6
	cb = z
	V = 0
	cc = W
	goto f
aa:
	ia = base.B2i32(uint32(z) < uint32(bh))
	if uint32(z) < uint32(bh) {
		aO = ia
		aP = z
		aQ = V
		aR = W
		goto e
	}
	bi = V + 1
	d7 = base.B2i32(uint32(bi) < uint32(d))
	if uint32(bi) < uint32(d) {
		ca = d7
		cb = z
		V = bi
		cc = W
		goto f
	}
	d8 = d7
	d9 = bi
	goto ab
ac:
	m.StepsLeft = b - 1
	ic = Fn3169(m, g, d, 4, 0, 65)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		G = aO
		H = g
		I = aP
		J = d
		K = aQ
		L = l
		N = y
		O = ak
		P = aR
		Q = 5
		goto a
	}
	cd = ic
	goto ad
ae:
	ce = p + 12
	ig = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ig == 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ce)))
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb
	if ea == eb {
		goto k
	}
	ec = ea + 4
	ih = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(ec))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, ih)
	a = m.M
	b = m.StepsLeft
k:
	fz = aO
	dk = cd
	fA = aP
	fB = d
	fC = aQ
	fD = l
	fE = y
	fF = ak
	fG = aR
	goto ai
ag:
	ij = m.G1
	if ij == 2 {
		goto a4
	}
	A = bl
	B = bj
	ed = c
	ee = c
	cl = c
	cm = c
	aS = c
	aT = c
	X = c
	ef = c
	Y = c
	al = c
	Z = c
	aa = c
	cn = bk
a5:
	iD = m.G1
	if iD == 2 {
		goto a6
	}
	ab = c
a7:
	iK = m.G1
	if iK == 0 {
		goto a8
	}
	cp = ed
	s = ee
	aU = ef
a9:
	iL = m.G1
	eh = 0
	if base.B2i32(iL == eh)|base.B2i32(ab == eh) != 0 {
		goto ba
	}
	h = cl
bb:
	iO = m.G1
	if iO == 0 {
		goto bc
	}
	bm = cp
	ac = cm
bd:
	iP = m.G1
	if iP == 0 {
		goto be
	}
	bn = bm
	bo = aT
bf:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(ab == 1) != 0 {
		goto bg
	}
	ey = aS
bh:
	bw = bn
	C = ey
	cA = bo
bi:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(ab == 2) != 0 {
		goto bj
	}
	eL = A
bk:
	kj = m.G1
	if kj == 0 {
		goto bl
	}
	by = eL
	ag = cA
	an = al
bm:
	kk = m.G1
	if kk == 0 {
		goto bn
	}
	eN = bw
	eO = X
	eP = Y
	bz = Z
bo:
	cT = by
	cU = B
	E = eN
	cV = s
	cW = ac
	a0 = eO
	ao = eP
	cX = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = m.G1
	if kl == 0 {
		goto bp
	}
	cY = cT
	eS = cU
	v = cV
	F = cW
	ap = cX
bq:
	kn = m.G1
	if kn == 0 {
		goto br
	}
	aq = cY
	bA = eS
bs:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(ab == 3) != 0 {
		goto bt
	}
	c0 = bA
bu:
	ks = m.G1
	if ks != 0 {
		goto bv
	}
	bB = aq & c0
	if ao != 0 {
		goto bw
	}
	eZ = E
	e0 = 0
bx:
	e1 = bB
	e2 = eZ
	e3 = e0
	e4 = aq
by:
	e5 = aq
	c1 = e1
	e6 = e2
	c2 = e3
	c3 = e4
bz:
	kt = m.G1
	if kt == 0 {
		goto bA
	}
	e9 = e5
	fa = c1
	fb = e6
bB:
	c5 = e9
	c6 = fa
	c7 = fb
	c8 = v
	c9 = F
	da = c3
	db = c2
	dc = bz
	dd = ap
bC:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(ab == 4) != 0 {
		goto bD
	}
	de = c5
bE:
	kx = m.G1
	if kx == 0 {
		goto bF
	}
	fg = de
	fh = c6
	fi = c7
	fj = c8
	dg = c9
	fk = C
	fl = ag
	fm = da
	fn = db
	fo = an
	fp = dc
	fq = dd
bG:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(ab == 5) != 0 {
		goto bH
	}
bI:
	k5 = m.G1
	if k5 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lf = m.G1
	if lf == 1 {
		G = bj
		H = bk
		I = bl
		J = cf
		K = cg
		L = ch
		N = ci
		O = cj
		P = ck
		Q = 6
		goto a
	}
	fy = fx
	goto ah
a4:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 60
	in = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(e)))
	ip = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(e)+20))
	is = *(*int32)(unsafe.Add(a, uint32(e)+24))
	it = *(*int32)(unsafe.Add(a, uint32(e)+28))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	iv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	iw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ix = *(*int32)(unsafe.Add(a, uint32(e)+44))
	iy = *(*int32)(unsafe.Add(a, uint32(e)+48))
	iz = *(*int32)(unsafe.Add(a, uint32(e)+52))
	iA = *(*int32)(unsafe.Add(a, uint32(e)+56))
	iB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = iC
	B = io
	ed = ip
	ee = iq
	cl = ir
	cm = is
	aS = it
	aT = iu
	X = iv
	ef = iw
	Y = ix
	al = iy
	Z = iz
	aa = iA
	cn = iB
	goto a5
b:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = aE
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aD
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 60
	fx = 0
	goto m
a6:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	ab = iJ
	goto a7
a8:
	eg = m.G0
	co = eg - 16
	m.G0 = co
	cp = eg
	s = co
	aU = co
	goto a9
ba:
	ei = 0
	m.StepsLeft = b - 1
	iM = Fn3173(m, A, 32, ei)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		ar = A
		as = B
		at = cp
		au = s
		av = cl
		aw = cm
		ax = aS
		ay = aT
		az = X
		aA = Y
		aB = al
		aC = Z
		aD = aa
		aE = ei
		goto b
	}
	h = iM
	goto bb
bc:
	ej = h << 1
	bm = base.B2i32(255 < uint32(ej))
	ac = ej
	goto bd
be:
	if bm == 0 {
		goto bK
	}
	if 1073741824 <= uint32(ac) {
		fg = A
		fh = B
		fi = bm
		fj = s
		dg = ac
		fk = aS
		fl = aT
		fm = X
		fn = Y
		fo = al
		fp = Z
		fq = aa
		goto bG
	}
	bn = aU + 12
	bo = h << 3
	goto bf
bK:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ek = (h<<3 + 15) & -16
	el = s - ek
	m.G0 = el
	bw = ek
	C = el
	cA = aT
	goto bi
bg:
	aV = 0
	iR = m.G1
	if iR == 2 {
		goto bL
	}
	cq = bn
	aW = bo
	cr = 1
	em = aV
	en = aV
	bp = aV
	bq = aV
bM:
	i3 = m.G1
	if i3 == 2 {
		goto bN
	}
	br = aV
bO:
	ja = m.G1
	if ja == 0 {
		goto bP
	}
	bs = em
	bt = en
bQ:
	jc = m.G1
	if jc == 0 {
		goto bR
	}
	bu = cq
bS:
	je = m.G1
	ep = 0
	if base.B2i32(je == ep)|base.B2i32(br == ep) != 0 {
		goto bT
	}
bU:
	jg = m.G1
	if jg == 0 {
		goto bV
	}
	aX = bu
bW:
	jh = m.G1
	if jh == 0 {
		goto bX
	}
	bv = bs
bY:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(br == 1) != 0 {
		goto bZ
	}
	am = bv
b0:
	jl = m.G1
	if jl == 0 {
		goto b1
	}
	cs = bp
	ct = bq
b2:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(br == 2) != 0 {
		goto b3
	}
	cu = aX
b4:
	jq = m.G1
	if jq == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ex = 1
	jA = m.G1
	if jA == ex {
		ar = A
		as = B
		at = bn
		au = s
		av = h
		aw = ac
		ax = aS
		ay = bo
		az = X
		aA = Y
		aB = al
		aC = Z
		aD = aa
		aE = ex
		goto b
	}
	ey = ew
	goto bh
bL:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 28
	iV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(ad)))
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	i2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cq = iW
	aW = i2
	cr = iX
	em = iY
	en = iZ
	bp = i0
	bq = i1
	goto bM
d:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = cz
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = cy
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 28
	ew = 0
	goto n
bN:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	br = i9
	goto bO
bP:
	jb = m.G0
	eo = jb - 16
	m.G0 = eo
	bs = base.B2i32(0 <= aW)
	bt = eo
	goto bQ
bR:
	if bs != 0 {
		aX = cq
		goto bW
	}
	jd = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = jd
	goto bS
bT:
	eq = 0
	m.StepsLeft = b - 1
	Fn3887(m, bu, 16963171, eq)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		cv = bu
		cw = bs
		cx = bp
		cy = bq
		cz = eq
		goto d
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	er = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = er
	bv = er
	goto bY
bZ:
	es = 0
	m.StepsLeft = b - 1
	jj = Fn4353(m, bv, es, 32794, 1610612736, es, 16)
	a = m.M
	b = m.StepsLeft
	et = 1
	jk = m.G1
	if jk == et {
		cv = aX
		cw = bv
		cx = bp
		cy = bq
		cz = et
		goto d
	}
	am = jj
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	eu = am + 12
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(jm)
	ev = am + 4
	*(*int64)(unsafe.Add(a, uint32(ev))) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = am
	cs = eu
	ct = ev
	goto b2
b3:
	m.StepsLeft = b - 1
	jo = Fn4485(m, aW)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		cv = aX
		cw = am
		cx = cs
		cy = ct
		cz = 2
		goto d
	}
	cu = jo
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(am+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(cr)
	m.G0 = bt + 16
	ew = cu
	goto n
bj:
	aY = 0
	jC = m.G1
	if jC == 2 {
		goto b6
	}
	aZ = A
	cB = C
	cC = h
	cD = 4
	cE = aY
	cF = 66
	ez = aY
	cG = aY
	cH = aY
b7:
	jQ = m.G1
	if jQ == 2 {
		goto b8
	}
	cI = aY
b9:
	jX = m.G1
	if jX == 0 {
		goto ca
	}
	D = ez
cb:
	jZ = m.G1
	eA = 0
	if base.B2i32(jZ == eA)|base.B2i32(cI == eA) != 0 {
		goto cc
	}
	cK = aZ
cd:
	j2 = m.G1
	if j2 == 0 {
		goto ce
	}
	bx = cK
	cR = cG
	cS = cH
cf:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(cI == 1) != 0 {
		goto cg
	}
	eF = bx
ch:
	j8 = m.G1
	if j8 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ki = m.G1
	if ki == 1 {
		ar = A
		as = B
		at = bw
		au = s
		av = h
		aw = ac
		ax = C
		ay = cA
		az = X
		aA = Y
		aB = al
		aC = Z
		aD = aa
		aE = 2
		goto b
	}
	eL = eK
	goto bk
b6:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 36
	jG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(t)))
	jI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jL = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jM = *(*int32)(unsafe.Add(a, uint32(t)+24))
	jN = *(*int32)(unsafe.Add(a, uint32(t)+28))
	jO = *(*int32)(unsafe.Add(a, uint32(t)+32))
	jP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = jH
	cB = jP
	cC = jI
	cD = jJ
	cE = jK
	cF = jL
	ez = jM
	cG = jN
	cH = jO
	goto b7
p:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = eJ
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = eH
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = eI
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 36
	eK = 0
	goto o
b8:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	cI = jW
	goto b9
ca:
	jY = m.G0
	cJ = jY - 16
	m.G0 = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = aZ
	D = cJ
	goto cb
cc:
	m.StepsLeft = b - 1
	j0 = Fn5989(m, aZ)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		eG = aZ
		eH = cG
		eI = cH
		eJ = 0
		goto p
	}
	cK = j0
	goto cd
ce:
	eB = D + 12
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(eB))) = cK
	eC = 1
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if af&eC != 0 {
		goto cj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if cM&8192 != 0 {
		goto ck
	}
	cN = -1
cl:
	if cM&16384 == 0 {
		goto cm
	}
	cO = int32(uint32(cM)>>15) & 511
	cP = cN
	cQ = af + 12
q:
	bx = cQ
	cR = cO
	cS = cP
	goto cf
cj:
	eD = 1
	cL = af >> 31
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = af>>(uint(eD)%32) ^ cL - cL
	cO = eC
	cP = cL | eD
	cQ = D + 8
	goto q
ck:
	cN = 1
	goto cl
cm:
	j3 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	j4 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	cO = j3
	cP = cN
	cQ = j4
	goto q
cg:
	m.StepsLeft = b - 1
	j6 = Fn3167(m, cS, bx, cR, cB, cC, cD, cE, cF)
	a = m.M
	b = m.StepsLeft
	eE = 1
	j7 = m.G1
	if j7 == eE {
		eG = bx
		eH = cR
		eI = cS
		eJ = eE
		goto p
	}
	eF = j6
	goto ch
ci:
	m.G0 = D + 16
	eK = eF
	goto o
bl:
	eM = h - 1
	by = base.B2i32(eM < 0)
	ag = eM
	an = C + h<<2
	goto bm
bn:
	if by != 0 {
		c5 = by
		c6 = B
		c7 = bw
		c8 = s
		c9 = ac
		da = X
		db = Y
		dc = Z
		dd = aa
		goto bC
	}
	eN = ag
	eO = 0
	eP = 1
	bz = B + 16
	goto bo
bp:
	eQ = E << 2
	eR = eQ + C
	km = *(*int32)(unsafe.Add(a, uint32(eR)))
	cY = -1
	eS = eR
	v = km
	F = E
	ap = eQ
	goto bq
br:
	if a0 != 0 {
		eY = cY
		goto r
	}
	eT = v | int32(uint32(v)>>1)
	eU = int32(uint32(eT)>>2) | eT
	eV = int32(uint32(eU)>>4) | eU
	eW = int32(uint32(eV)>>8) | eV
	cZ = int32(uint32(eW)>>16) | eW
	if cZ != 0 {
		eY = cZ
		goto r
	}
	eX = 0
	e5 = cZ
	c1 = eX
	e6 = E
	c2 = ao
	c3 = eX
	goto bz
r:
	ko = *(*int32)(unsafe.Add(a, uint32(bz)))
	aq = eY
	bA = ko
	goto bs
bt:
	m.StepsLeft = b - 1
	kq = m.T0[bA].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		ar = aq
		as = bA
		at = E
		au = v
		av = h
		aw = F
		ax = C
		ay = ag
		az = a0
		aA = ao
		aB = an
		aC = bz
		aD = ap
		aE = 3
		goto b
	}
	c0 = kq
	goto bu
bv:
	e1 = c0
	e2 = E
	e3 = ao
	e4 = a0
	goto by
bw:
	if uint32(v) < uint32(bB) {
		cT = aq
		cU = bB
		E = ag
		cV = v
		cW = F
		a0 = 0
		ao = 1
		cX = ap
		goto l
	}
	eZ = ag
	e0 = base.B2i32(uint32(v) <= uint32(bB))
	goto bx
bA:
	c4 = an + ap
	*(*int32)(unsafe.Add(a, uint32(c4))) = c1
	e7 = F - 1
	e8 = base.B2i32(0 < F)
	if 0 < F {
		cT = c4
		cU = e8
		E = e7
		cV = v
		cW = F
		a0 = c3
		ao = c2
		cX = ap
		goto l
	}
	e9 = c4
	fa = e8
	fb = e7
	goto bB
bD:
	fc = 4
	m.StepsLeft = b - 1
	kv = Fn3169(m, an, h, fc, 0, 66)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		ar = c5
		as = c6
		at = c7
		au = c8
		av = h
		aw = c9
		ax = C
		ay = ag
		az = da
		aA = db
		aB = an
		aC = dc
		aD = dd
		aE = fc
		goto b
	}
	de = kv
	goto bE
bF:
	df = aU + 12
	ky = *(*int32)(unsafe.Add(a, uint32(df)))
	if ky == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(df)))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(df))) = fe
	if fd == fe {
		goto s
	}
	ff = fd + 4
	kz = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(ff))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, kz)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = aU + 16
	fx = de
	goto m
bH:
	fr = 0
	kB = m.G1
	if kB == 2 {
		goto cn
	}
	dh = dg
	ft = fr
co:
	kI = m.G1
	if kI == 2 {
		goto cp
	}
	fu = fr
cq:
	kP = m.G1
	if kP == 0 {
		goto cr
	}
	di = dh
	dj = ft
cs:
	kS = m.G1
	fv = 0
	if base.B2i32(kS == fv)|base.B2i32(fu == fv) != 0 {
		goto ct
	}
cu:
	kU = m.G1
	if kU == 0 {
		goto cv
	}
cw:
	k4 = m.G1
	if k4 == 1 {
		ar = fg
		as = fh
		at = fi
		au = fj
		av = h
		aw = dg
		ax = fk
		ay = fl
		az = fm
		aA = fn
		aB = fo
		aC = fp
		aD = fq
		aE = 5
		goto b
	}
	goto bI
cn:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 8
	kF = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(fs)))
	kH = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	dh = kG
	ft = kH
	goto co
cx:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = di
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = dj
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 8
	goto cw
cp:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	fu = kO
	goto cq
cr:
	kQ = m.G0
	bC = kQ - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC))) = dh
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 4
	kR = *(*int32)(unsafe.Add(a, _consts[5]))
	di = kR
	dj = bC
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn3887(m, di, 16956367, dj)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		goto cx
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.G0 = p + 16
	m.StepsLeft = b
	return dk
al:
	fP = 0
	li = m.G1
	if li == 2 {
		goto cy
	}
	dm = dl
	fR = fP
cz:
	lp = m.G1
	if lp == 2 {
		goto cA
	}
	fS = fP
cB:
	lw = m.G1
	if lw == 0 {
		goto cC
	}
	dn = dm
	do = fR
cD:
	lz = m.G1
	fT = 0
	if base.B2i32(lz == fT)|base.B2i32(fS == fT) != 0 {
		goto cE
	}
cF:
	lB = m.G1
	if lB == 0 {
		goto cG
	}
cH:
	lL = m.G1
	if lL == 1 {
		G = fH
		H = dl
		I = fI
		J = fJ
		K = fK
		L = fL
		N = fM
		O = fN
		P = fO
		Q = 7
		goto a
	}
	goto am
cy:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 8
	lm = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = *(*int32)(unsafe.Add(a, uint32(fQ)))
	lo = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	dm = ln
	fR = lo
	goto cz
cI:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = 0
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 4
	lH = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = dn
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = do
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 8
	goto cH
cA:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	fS = lv
	goto cB
cC:
	lx = m.G0
	bD = lx - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD))) = dm
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 4
	ly = *(*int32)(unsafe.Add(a, _consts[5]))
	dn = ly
	do = bD
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3887(m, dn, 16956367, do)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		goto cI
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 127 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[80]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn7078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ce, cf, cg, ch, ci, e, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, t, u, k, l, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, cw, cx, cy, cz, cA, cB, cC, a0, cD, a1, cE, a2, cF, p, a3 int32
	var g, j, cG, h, a4, a5, a6, af, ag, cH, a7, a8, ah, ai, cI, aj int32
	var a9, ba, bb, cJ, bc, bd, be, G, H, n, I, ak, al, bf, bg, bh int32
	var am, cK, J, an, v, K, ao, ap, bi, bj, bk, aq, cL, L, ar, N int32
	var O, as, at, P, au, bl, av, bm, w, o, Q, c, x, aw, R, ax int32
	var S, T, cM, bn, y, cN, bo, bp, cO, cP, cQ, bq, br, bs, bt, cR int32
	var ay, cS, cT, cU, bu, bv, cV, bw, bx, cW, cX, by, U, q, bz, V int32
	var bA, az, bB, bC, aA, cY, bD, bE, cZ, bF, c0, bG, bH, bI, bJ, aB int32
	var W, bK, X, aC, c1, Y, aD, z, aE, c2, bL, bM, bN, Z, c3, bO int32
	var aF, aG, aH, bP, c4, bQ, A, B, C, c5, r, aa, s, ab, bR, bS int32
	var D, bT, E, c6, bU, ac, F, c7, bV, bW, bX, ad, c8, bY, aI, aJ int32
	var bZ, b0, b1, c9, aK, da, b2, b3, b4, ae, db, b5, aL, aM, b6, b7 int32
	var dc, aN, dd, b8, b9, aO, aP, de, aQ, ca, cb, cc, df, cd, d, dg int32
	var dh, di, dj, dk, dl, dm, f, dn, do, dp int32
	_, _ = cK, cL
	i = 0
	ce = m.G1
	if ce == 2 {
		goto g
	}
	t = l0
	u = l1
	k = l2
	l = l3
	aR = i
	aS = i
	aT = i
	aU = i
	aV = i
	aW = i
	aX = i
	aY = i
	aZ = i
h:
	cw = m.G1
	if cw == 2 {
		goto i
	}
	a0 = i
j:
	cD = m.G1
	if cD == 0 {
		goto k
	}
	p = aR
	a3 = aS
	g = aX
	j = aZ
l:
	cG = m.G1
	if cG == 0 {
		goto m
	}
	w = t
	o = k
	Q = l
	c = p
	x = a3
	aw = aT
	R = aU
	ax = aV
	S = aW
	T = aY
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	bn = l4
	y = R
p:
	cN = m.G1
	if cN == 0 {
		goto q
	}
r:
	cV = m.G1
	bw = 0
	if base.B2i32(cV == bw)|base.B2i32(a0 == bw) != 0 {
		goto s
	}
b:
	cX = m.G1
	if cX == 0 {
		goto t
	}
	bF = y
u:
	c0 = m.G1
	if c0 != 0 {
		goto v
	}
	bG = 3
	bH = 4
	bI = o<<(uint(bG)%32) | bH
	bJ = w<<(uint(bG)%32) | bH
w:
	aB = bF
	W = g
	bK = bI
	X = j
	aC = bJ
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	bQ = aB
z:
	A = bQ
	B = W
	C = X
c:
	c5 = m.G1
	if c5 == 0 {
		goto A
	}
	cd = A
B:
	d = cd
a:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 52
	ci = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	co = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	t = cj
	u = ck
	k = cl
	l = cm
	aR = cn
	aS = co
	aT = cp
	aU = cq
	aV = cv
	aW = cr
	aX = cs
	aY = ct
	aZ = cu
	goto h
D:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bx
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ax
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 52
	m.StepsLeft = b
	return 0
i:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a0 = cC
	goto j
k:
	if uint32(k) < uint32(l) {
		goto E
	}
	a1 = l
F:
	cE = base.B2i32(uint32(l) < uint32(k))
	if uint32(l) < uint32(k) {
		goto G
	}
	a2 = l
H:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	p = cF
	a3 = cE
	g = a1
	j = a2
	goto l
E:
	a1 = k
	goto F
G:
	a2 = k
	goto H
m:
	if p == 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = G + 4
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	I = 0
	if g == I {
		v = I
		goto d
	}
	if n == 0 {
		v = I
		goto d
	}
	ak = n
	al = I
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = ak + al
	bg = 1
	bh = int32(uint32(bf) >> (uint(bg) % 32))
	am = *(*int32)(unsafe.Add(a, uint32(H+(bf<<2|4))))
	cK = base.B2i32(uint32(am) < uint32(g-1))
	if uint32(am) < uint32(g-1) {
		goto K
	}
	J = al
L:
	if uint32(am) < uint32(g-1) {
		goto M
	}
	an = bh
N:
	if uint32(J) < uint32(an) {
		ak = an
		al = J
		goto J
	}
	v = J
d:
	if j == -1 {
		goto O
	}
	K = v
P:
	if uint32(n) <= uint32(K) {
		N = K
		O = v
		as = p
		at = H
		P = n
		au = G
		goto e
	}
	ao = n
	ap = K
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = ao + ap
	bj = 1
	bk = int32(uint32(bi) >> (uint(bj) % 32))
	aq = *(*int32)(unsafe.Add(a, uint32(bi&1073741822<<2+H)))
	cL = base.B2i32(uint32(j+1) < uint32(aq))
	if uint32(j+1) < uint32(aq) {
		goto R
	}
	L = bk + bj
S:
	if uint32(j+1) < uint32(aq) {
		goto T
	}
	ar = ao
U:
	if uint32(L) < uint32(ar) {
		ao = ar
		ap = L
		goto Q
	}
	N = L
	O = v
	as = p
	at = H
	P = n
	au = G
e:
	bl = O + 1
	av = bl - N
	bm = P + av
	if 10000 < bm {
		d = -205
		goto a
	}
	w = bl
	o = N
	Q = O
	c = as
	x = at
	aw = av
	R = base.B2i32(av == 1)
	ax = bm
	S = P
	T = au
	goto n
I:
	m.StepsLeft = b - 1
	h = Fn9751(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if h == 0 {
		d = -5
		goto a
	}
	a4 = 20
	m.StepsLeft = b - 1
	a5 = Fn9751(m, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto V
	}
	af = -5
W:
	if af != 0 {
		d = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 4 <= uint32(ag) {
		goto X
	}
	a7 = 1
	if uint32(ag) <= uint32(a7) {
		goto Y
	}
	a8 = ag
Z:
	ah = a8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = ah << 1
	if uint32(ah) < 2 {
		ah = ai
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	aj = Fn9754(m, cI, ai)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		d = -5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ai
	a9 = aj
ab:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	bb = h + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(cJ) <= 3 {
		goto ac
	}
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = 0
	N = be
	O = ba
	as = bc
	at = bd + 4
	P = be
	au = bd
	goto e
V:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a6
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a4
	af = a6
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = cH
	goto ab
Y:
	a8 = a7
	goto Z
ac:
	*(*int32)(unsafe.Add(a, uint32(bb))) = 4
	goto ad
K:
	J = bh + bg
	goto L
M:
	an = ak
	goto N
O:
	K = n
	goto P
R:
	L = ap
	goto S
T:
	ar = bk
	goto U
o:
	if R != 0 {
		bF = R
		goto u
	}
	bn = base.B2i32(l4 == 0)
	y = Q << 3
	goto p
q:
	if bn != 0 {
		goto b
	}
	bo = x + y
	bp = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if uint32(bp) < uint32(g) {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if base.B2i32(uint32(j) < uint32(bp))&base.B2i32(uint32(g) < uint32(cO)) != 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, _consts[81]))
	if cP == 3916 {
		goto b
	}
	cQ = m.G0
	bq = *(*int32)(unsafe.Add(a, _consts[40]))
	if bq != 0 {
		ay = bq
		goto f
	}
	br = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(cQ-16)+12)) = br
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(br+28)))
	if bt == bs {
		ay = bs
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	ay = cR
f:
	cS = *(*int32)(unsafe.Add(a, uint32(ay+312)))
	if cS&-3 == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+11))))
	if cU&4 == 0 {
		goto b
	}
	bu = u + 116
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv&67108864 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv | 67108864
	goto r
s:
	bx = 0
	m.StepsLeft = b - 1
	Fn7066(m, u, 16882909, bx)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto D
	}
	goto b
t:
	by = *(*int32)(unsafe.Add(a, uint32(x+y)))
	if uint32(g) < uint32(by) {
		goto ae
	}
	U = by
af:
	q = o << 3
	bz = *(*int32)(unsafe.Add(a, uint32(T+q)))
	if uint32(bz) < uint32(j) {
		goto ag
	}
	V = bz
ah:
	if w == o {
		A = q
		B = U
		C = V
		goto c
	}
	bA = 4
	az = q | bA
	bB = w << 3
	bC = bB | bA
	if 0 < aw {
		aB = q
		W = U
		bK = az
		X = V
		aC = bC
		goto x
	}
	aA = c + 4
	cY = *(*int32)(unsafe.Add(a, uint32(aA)))
	bD = cY - az
	if bD != 0 {
		goto ai
	}
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cZ + (bB - q)
	A = q
	B = U
	C = V
	goto c
ae:
	U = g
	goto af
ag:
	V = j
	goto ah
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, bE+bC, bE+az, bD)
	goto aj
v:
	bI = T
	bJ = x
	goto w
y:
	if uint32(S) <= uint32(o) {
		A = aB
		B = W
		C = X
		goto c
	}
	Y = -5
	aD = (S - o) << 3
	z = aD + aC
	if z < 0 {
		d = Y
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(z) <= uint32(aE) {
		goto ak
	}
	bL = 1
	if uint32(aE) <= uint32(bL) {
		goto al
	}
	bM = aE
am:
	bN = bM
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = bN << 1
	if uint32(Z) < uint32(z) {
		bN = Z
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = 2147483647
	if uint32(bO) <= uint32(Z) {
		goto ao
	}
	aF = Z
ap:
	m.StepsLeft = b - 1
	aG = Fn9754(m, c3, aF)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		d = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aF
	aH = aG
aq:
	if aD != 0 {
		goto ar
	}
as:
	bP = c + 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(z) <= uint32(c4) {
		A = Y
		B = W
		C = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = z
	bQ = Y
	goto z
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = c2
	goto aq
al:
	bM = bL
	goto am
ao:
	aF = bO
	goto ap
ar:
	base.MemoryCopy(m, aH+aC, aH+bK, aD)
	goto as
A:
	r = -5
	aa = Q << 3
	s = aa + 12
	if s < 0 {
		d = r
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bR = 1
	if uint32(bR) < uint32(ab) {
		goto at
	}
	bS = bR
au:
	D = bS
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) < uint32(s) {
		D = D << 1
		goto av
	}
	bT = 2147483647
	if uint32(bT) <= uint32(D) {
		goto aw
	}
	E = D
ax:
	if E != ab {
		goto ay
	}
	ac = ab
az:
	if aa < -8 {
		d = r
		goto a
	}
	F = aa + 8
	if uint32(F) <= uint32(ac) {
		goto aA
	}
	bV = 1
	if uint32(ac) <= uint32(bV) {
		goto aB
	}
	bW = ac
aC:
	bX = bW
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = bX << 1
	if uint32(ad) < uint32(F) {
		bX = ad
		goto aD
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = 2147483647
	if uint32(bY) <= uint32(ad) {
		goto aE
	}
	aI = ad
aF:
	m.StepsLeft = b - 1
	aJ = Fn9754(m, c8, aI)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aI
	bZ = aJ
aG:
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(bZ+aa+b0))) = B
	b1 = c + b0
	c9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if uint32(c9) < uint32(F) {
		goto aH
	}
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(s) <= uint32(aK) {
		goto aJ
	}
	b2 = 1
	if uint32(aK) <= uint32(b2) {
		goto aK
	}
	b3 = aK
aL:
	b4 = b3
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = b4 << 1
	if uint32(ae) < uint32(s) {
		b4 = ae
		goto aM
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = 2147483647
	if uint32(b5) <= uint32(ae) {
		goto aN
	}
	aL = ae
aO:
	m.StepsLeft = b - 1
	aM = Fn9754(m, db, aL)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aL
	b6 = aM
aP:
	*(*int32)(unsafe.Add(a, uint32(F+b6))) = C
	b7 = c + 4
	dc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(dc) < uint32(s) {
		goto aQ
	}
aR:
	aN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 4 <= uint32(aN) {
		goto aS
	}
	b8 = 1
	if uint32(aN) <= uint32(b8) {
		goto aT
	}
	b9 = aN
aU:
	aO = b9
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO << 1
	if uint32(aO) < 2 {
		aO = aP
		goto aV
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn9754(m, de, aP)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aP
	ca = aQ
aW:
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax
	cb = 0
	cc = c + 4
	df = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 3 < uint32(df) {
		d = cb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = 4
	cd = cb
	goto B
at:
	bS = ab
	goto au
aw:
	E = bT
	goto ax
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bU = Fn9754(m, c6, E)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	*(*int32)(unsafe.Add(a, uint32(c+8))) = E
	ac = E
	goto az
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = c7
	goto aG
aB:
	bW = bV
	goto aC
aE:
	aI = bY
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(b1))) = F
	goto aI
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = da
	goto aP
aK:
	b3 = b2
	goto aL
aN:
	aL = b5
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	goto aR
aS:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = dd
	goto aW
aT:
	b9 = b8
	goto aU
C:
	m.StepsLeft = b
	return d
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, eO, eP, eQ, eR, eS, aa, eT, eU, eV, eW, eX, eY, s, ab, a3 int32
	var a4, cZ, bD, eZ, e0, e1, e2, e3, e4, e5, d, e6, e7, c0, c, e8 int32
	var c1, e9, fa, q, fb, bE, a5, p, fc, c2, fd, fe, c3, ff, fg, k int32
	var c4, c5, fh, c6, c7, c8, l, bF, fi, bG, fj, fk, fl, fm, fn, bH int32
	var fo, fp, fq, a6, aj, c9, fr, fs, ft, fu, fv, fw, fx, da, fy, fz int32
	var db, ak, fA, dc, fB, fC, O, fD, dd, de, fE, fF, bI, df, a7, bJ int32
	var at, bK, dg, dh, fG, bL, fH, di, bM, fI, fJ, fK, fL, fM, fN, bN int32
	var fO, fP, fQ, dj, dk, fR, a8, fS, fT, a9, fU, au, fV, fW, fX, fY int32
	var fZ, z, f0, f1, f2, f3, f4, f5, f6, f7, f8, av, bO, bP, bQ, bR int32
	var bS, dl, bT, bU, f9, ga, gb, gc, gd, ge, gf, bV, gg, gh, bW, P int32
	var gi, dm, gj, gk, bX, gl, dn, do, ac, dp, bY, bZ, b0, gm, gn, b1 int32
	var b2, b3, ba, b4, b5, gp, gq, dq, gr, dr, gs, ds, dt, du, dv, gt int32
	var gu, gv, gw, gx, gy, A, gz, gA, gB, dw, gC, al, gD, ad, dx, gE int32
	var dy, t, B, C, gF, aw, ax, ay, gG, bb, bc, am, gH, gI, gJ, az int32
	var aA, gK, gL, gM, gN, b6, gO, gP, gQ, gR, gS, aB, gT, gU, gV, gW int32
	var gX, b7, b8, bd, dz, dA, gY, gZ, g0, g1, g2, g3, g4, dB, g5, g6 int32
	var b9, dC, g7, g8, g9, ca, cb, ha, dD, hb, hc, dE, hd, he, hf, hg int32
	var hh, hi, hj, aC, hk, hl, hm, dF, hn, u, ho, be, an, hp, hq, bf int32
	var dG, hr, hs, ht, hu, cc, dH, hv, cd, ae, ce, bg, aD, bh, hw, hx int32
	var hy, Q, R, dI, r, hz, hA, dJ, hB, hC, n, dK, dL, hD, dM, dN int32
	var dO, o, cf, hE, cg, hF, hG, hH, hI, hJ, ch, hK, hL, hM, bi, ao int32
	var dP, hN, hO, hP, hQ, hR, hS, hT, dQ, hU, hV, dR, ap, hW, dS, hX int32
	var hY, S, hZ, dT, dU, h0, h1, ci, dV, bj, cj, aE, ck, dW, dX, h2 int32
	var cl, h3, dY, cm, h4, h5, h6, h7, h8, h9, cn, ia, ib, ic, dZ, id int32
	var bk, ie, ig, bl, ih, aF, ii, ij, ik, il, im, D, in, io, ip, iq int32
	var ir, is, it, iu, iv, aG, co, cp, cq, cr, cs, d0, ct, cu, iw, ix int32
	var iy, iz, iA, iB, iC, cv, iD, iE, cw, T, iF, d1, iG, iH, cx, iI int32
	var d2, d3, af, d4, cy, cz, cA, iJ, iK, cB, cC, cD, bm, cE, cF, iL int32
	var iM, d5, iN, d6, iO, d7, d8, d9, ea, iP, iQ, iR, iS, iT, iU, E int32
	var iV, iW, iX, eb, iY, aq, iZ, ag, ec, i0, ed, v, F, G, i1, aH int32
	var aI, aJ, i2, bn, bo, bp, i3, i4, i5, aK, aL, aM, i6, i7, i8, i9 int32
	var cG, ja, jb, jc, jd, je, aN, jf, jg, jh, ji, jj, cH, cI, bq, ee int32
	var ef, jk, jl, jm, jn, jo, jp, jq, eg, jr, js, cJ, eh, jt, ju, jv int32
	var cK, cL, jw, ei, jx, jy, ej, jz, jA, jB, jC, jD, jE, jF, aO, jG int32
	var jH, jI, ek, jJ, H, jK, br, ar, jL, jM, bs, el, jN, jO, jP, jQ int32
	var cM, em, jR, aP, ah, cN, bt, cO, jS, jT, U, w, I, V, jU, aQ int32
	var jV, jW, jX, jY, jZ, aR, j0, j1, j2, j3, j4, J, aS, aT, en, eo int32
	var j5, j6, j7, j8, j9, ka, kb, bu, kc, kd, ep, as, aU, ke, kf, eq int32
	var er, cP, aV, aW, kg, bv, cQ, cR, kh, es, ki, kj, et, kk, eu, kl int32
	var bw, km, aX, aY, aZ, kn, ev, ko, kp, ew, ex, ey, kq, kr, ks, cS int32
	var kt, ku, kv, cT, cU, cV, cW, kw, kx, ky, kz, kA, kB, a0, kC, kD int32
	var kE, ez, kF, bx, kG, eA, kH, eB, kI, kJ, eC, kK, eD, kL, e, f int32
	var g, h, i, kM, kN, kO, kP, kQ, kR, ai, kS, kT, kU int32
	var kV, x, a1, by, eE, bz, eF, K, eG, W, eH, kW, eI, cX, kX, y int64
	var X, a2, bA, eJ, bB, eK, L, eL, Y, eM, kY, eN, cY, kZ, N, Z int64
	var j int64
	bC = 0
	eO = m.G1
	if eO == 2 {
		goto x
	}
	s = l0
	ab = l1
	a3 = l2
	a4 = l3
	cZ = bC
	bD = bC
	x = 0
y:
	eZ = m.G1
	if eZ == 2 {
		goto z
	}
	d = bC
A:
	e6 = m.G1
	if e6 == 0 {
		goto B
	}
	c = cZ
C:
	e8 = m.G1
	c1 = 0
	if base.B2i32(e8 == c1)|base.B2i32(d == c1) != 0 {
		goto D
	}
	q = a3
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	a5 = a4
	p = bD
G:
	fc = m.G1
	if a5 != 0 {
		goto H
	}
	c2 = 1
I:
	if c2 != 0 {
		goto J
	}
	Q = s
	R = q
	dI = a5
	r = p
	X = x
K:
	hz = m.G1
	if hz == 0 {
		goto L
	}
	o = R
	cf = dI
M:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
	bk = cf
O:
	ie = m.G1
	if ie == 0 {
		goto P
	}
	bl = bk
	a2 = X
Q:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 8) != 0 {
		goto R
	}
	aq = bl
S:
	iZ = m.G1
	if iZ == 0 {
		goto T
	}
	v = o
	F = aq
	G = r
	L = a2
b:
	i1 = m.G1
	if i1 != 0 {
		goto U
	}
	eL = base.I64_extend_i32_u(v)
V:
	aH = v
	aI = F
	aJ = G
	Y = eL
e:
	i2 = m.G1
	if i2 == 0 {
		goto W
	}
	bn = aH
	bo = aI
	bp = aJ
X:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(d == 9) != 0 {
		goto Y
	}
Z:
	i5 = m.G1
	if i5 == 0 {
		goto aa
	}
	aK = bn
	aL = bo
	aM = bp
	cY = Y
ab:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(d == 10) != 0 {
		goto ac
	}
ad:
	i8 = m.G1
	if i8 == 0 {
		goto ae
	}
	N = cY
af:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 11) != 0 {
		goto ag
	}
	H = aK
ah:
	jK = m.G1
	if jK == 0 {
		goto ai
	}
	cN = Q
	bt = aL
	cO = aM
aj:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
al:
	U = cN
	w = H
	I = bt
	V = cO
	Z = N
d:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 13) != 0 {
		goto am
	}
	bx = I
an:
	kG = m.G1
	if kG == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 32
	eS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	kV = *(*int64)(unsafe.Add(a, uint32(aa)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = eT
	ab = eY
	a3 = eU
	a4 = eV
	cZ = eW
	bD = eX
	x = kV
	goto y
a:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = i
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(ai)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = h
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 32
	m.StepsLeft = b
	return 0
z:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	d = e5
	goto A
B:
	e7 = m.G0
	c0 = e7 - 112
	m.G0 = c0
	c = c0
	goto C
D:
	m.StepsLeft = b - 1
	e9 = Fn8117(m, a3)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = s
		f = a3
		g = a4
		h = bD
		j = x
		i = 0
		goto a
	}
	q = e9
	goto E
F:
	bE = 0
	a5 = base.B2i32(bE <= a4)
	p = base.B2i32(q == bE) | base.B2i32(q&3 != bE)
	goto G
H:
	c2 = fc
	goto I
J:
	fd = m.G1
	if fd == 0 {
		goto ap
	}
	l = q
	bF = a5
aq:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 1) != 0 {
		goto ar
	}
	a8 = bF
as:
	fS = m.G1
	if fS == 0 {
		goto at
	}
	a9 = a8
	a1 = x
au:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 2) != 0 {
		goto av
	}
	al = a9
aw:
	gD = m.G1
	if gD == 0 {
		goto ax
	}
	t = l
	B = al
	C = p
	K = a1
c:
	gF = m.G1
	if gF != 0 {
		goto ay
	}
	eG = base.I64_extend_i32_u(t)
az:
	aw = t
	ax = B
	ay = C
	W = eG
f:
	gG = m.G1
	if gG == 0 {
		goto aA
	}
	bb = aw
	bc = ax
	am = ay
aB:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
aD:
	gJ = m.G1
	if gJ == 0 {
		goto aE
	}
	az = bb
	aA = bc
	cX = W
aF:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 4) != 0 {
		goto aG
	}
aH:
	gM = m.G1
	if gM == 0 {
		goto aI
	}
	y = cX
aJ:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(d == 5) != 0 {
		goto aK
	}
	u = az
aL:
	ho = m.G1
	if ho == 0 {
		goto aM
	}
	bg = s
	aD = aA
	bh = am
aN:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
aP:
	hy = m.G1
	if hy == 0 {
		U = bg
		w = u
		I = aD
		V = bh
		Z = y
		goto d
	}
	Q = bg
	R = u
	dI = aD
	r = bh
	X = y
	goto K
ap:
	if p != 0 {
		k = q
		goto i
	}
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if fe&31 != 15 {
		k = q
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	ff = base.B2i32(c3 != 3)
	if c3 != 3 {
		t = q
		B = ff
		C = p
		K = x
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q+12)))
	k = fg
i:
	c4 = 0
	c5 = base.B2i32(k&1 == c4)
	if c5 == c4 {
		goto aQ
	}
	fh = base.B2i32(k == 0)
	if k == 0 {
		t = k
		B = fh
		C = p
		K = x
		goto c
	}
	c6 = k & 2
	if c6 != 0 {
		t = k
		B = c6
		C = p
		K = x
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	c8 = base.B2i32(c7&31 != 10)
	if c7&31 != 10 {
		t = k
		B = c8
		C = p
		K = x
		goto c
	}
	l = k
	bF = c8
	goto aq
aQ:
	aw = k
	ax = c5
	ay = p
	W = base.I64_extend_i32_s(k)
	goto f
ar:
	bG = 0
	fj = m.G1
	if fj == 2 {
		goto aR
	}
	a6 = l
	aj = bG
	c9 = bG
aS:
	fr = m.G1
	if fr == 2 {
		goto aT
	}
	da = bG
aU:
	fy = m.G1
	if fy == 0 {
		goto aV
	}
	ak = c9
aW:
	fA = m.G1
	dc = 0
	if base.B2i32(fA == dc)|base.B2i32(da == dc) != 0 {
		goto aX
	}
	O = a6
aY:
	fD = m.G1
	if fD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dk = 1
	fR = m.G1
	if fR == dk {
		e = s
		f = l
		g = bF
		h = p
		j = x
		i = dk
		goto a
	}
	a8 = dj
	goto as
aR:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bH)))
	fp = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	a6 = fo
	aj = fq
	c9 = fp
	goto aS
a0:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = a6
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = ak
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 12
	dj = 0
	goto j
aT:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	da = fx
	goto aU
aV:
	fz = m.G0
	db = fz - 16
	m.G0 = db
	ak = db
	goto aW
aX:
	m.StepsLeft = b - 1
	fB = Fn5989(m, a6)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto a0
	}
	O = fB
	goto aY
aZ:
	if O&1 != 0 {
		goto a1
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if de&16384 == 0 {
		goto a2
	}
	bI = O + 12
	df = int32(uint32(de)>>15) & 511
a3:
	a7 = bI
	bJ = df<<2 + bI
a4:
	at = bJ
	bK = a7 - bJ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(a7) {
		goto a6
	}
	dg = 4
	dh = at - dg
	fG = *(*int32)(unsafe.Add(a, uint32(dh)))
	if fG == 0 {
		at = dh
		bK = bK + dg
		goto a5
	}
a6:
	if at == a7 {
		goto a7
	}
	fH = *(*int32)(unsafe.Add(a, uint32(at-4)))
	di = base.I32_clz(fH)
	if aj != 0 {
		goto a8
	}
a9:
	bM = 0 - (bK + int32(uint32(di)>>3))
k:
	m.G0 = ak + 16
	dj = bM
	goto j
a1:
	dd = O >> 31
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = O>>1 ^ dd - dd
	a7 = ak + 12
	bJ = ak + 16
	goto a4
a2:
	fE = *(*int32)(unsafe.Add(a, uint32(O+16)))
	fF = *(*int32)(unsafe.Add(a, uint32(O+12)))
	bI = fE
	df = fF
	goto a3
a7:
	bL = 0
	if aj == bL {
		bM = bL
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	bM = bL
	goto k
a8:
	*(*int32)(unsafe.Add(a, uint32(aj))) = di & 7
	goto a9
at:
	fT = base.B2i32(8 < uint32(a8))
	if 8 < uint32(a8) {
		t = l
		B = fT
		C = p
		K = x
		goto c
	}
	a9 = c + 104
	a1 = 1
	goto au
av:
	au = 0
	fV = m.G1
	if fV == 2 {
		goto ba
	}
	av = l
	bO = a9
	bP = 1
	bQ = 8
	bR = au
	bS = 64
	dl = au
	bT = au
	bU = au
bb:
	f9 = m.G1
	if f9 == 2 {
		goto bc
	}
	bV = au
bd:
	gg = m.G1
	if gg == 0 {
		goto be
	}
	P = dl
bf:
	gi = m.G1
	dm = 0
	if base.B2i32(gi == dm)|base.B2i32(bV == dm) != 0 {
		goto bg
	}
	bX = av
bh:
	gl = m.G1
	if gl == 0 {
		goto bi
	}
	ba = bX
	b4 = bT
	b5 = bU
bj:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(bV == 1) != 0 {
		goto bk
	}
	dr = ba
bl:
	gs = m.G1
	if gs == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gC = m.G1
	if gC == 1 {
		e = s
		f = l
		g = a9
		h = p
		j = a1
		i = 2
		goto a
	}
	al = dw
	goto aw
ba:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 36
	fZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	av = f0
	bO = f8
	bP = f1
	bQ = f2
	bR = f3
	bS = f4
	dl = f5
	bT = f6
	bU = f7
	goto bb
m:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = dv
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ds
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = dt
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = du
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 36
	dw = 0
	goto l
bc:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bV = gf
	goto bd
be:
	gh = m.G0
	bW = gh - 16
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = av
	P = bW
	goto bf
bg:
	m.StepsLeft = b - 1
	gj = Fn5989(m, av)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ds = av
		dt = bT
		du = bU
		dv = 0
		goto m
	}
	bX = gj
	goto bh
bi:
	dn = P + 12
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dn))) = bX
	do = 1
	ac = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ac&do != 0 {
		goto bn
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bZ&8192 != 0 {
		goto bo
	}
	b0 = -1
bp:
	if bZ&16384 == 0 {
		goto bq
	}
	b1 = int32(uint32(bZ)>>15) & 511
	b2 = b0
	b3 = ac + 12
n:
	ba = b3
	b4 = b1
	b5 = b2
	goto bj
bn:
	dp = 1
	bY = ac >> 31
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ac>>(uint(dp)%32) ^ bY - bY
	b1 = do
	b2 = bY | dp
	b3 = P + 8
	goto n
bo:
	b0 = 1
	goto bp
bq:
	gm = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	gn = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	b1 = gm
	b2 = b0
	b3 = gn
	goto n
bk:
	m.StepsLeft = b - 1
	gq = Fn3167(m, b5, ba, b4, bO, bP, bQ, bR, bS)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gr = m.G1
	if gr == dq {
		ds = ba
		dt = b4
		du = b5
		dv = dq
		goto m
	}
	dr = gq
	goto bl
bm:
	m.G0 = P + 16
	dw = dr
	goto l
ax:
	ad = al + 1
	switch ad {
	case 0:
		goto br
	case 1:
		aw = l
		ax = al
		ay = ad
		W = a1
		goto f
	default:
	}
	gE = base.B2i32(al != 1)
	if al != 1 {
		t = l
		B = gE
		C = ad
		K = a1
		goto c
	}
	bz = *(*int64)(unsafe.Add(a, uint32(c)+104))
	dy = base.B2i32(4611686018427387903 < uint64(bz))
	if 4611686018427387903 < uint64(bz) {
		t = l
		B = dy
		C = ad
		K = bz
		goto c
	}
	eF = 1
	aw = l
	ax = dy
	ay = ad
	W = bz<<(uint(eF)%64) | eF
	goto f
br:
	by = *(*int64)(unsafe.Add(a, uint32(c)+104))
	dx = base.B2i32(4611686018427387904 < uint64(by))
	if 4611686018427387904 < uint64(by) {
		t = l
		B = dx
		C = ad
		K = by
		goto c
	}
	eE = 1
	aw = l
	ax = dx
	ay = ad
	W = eE - by<<(uint(eE)%64)
	goto f
ay:
	eG = K
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	eH = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eH
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = eH
	bb = c + 80
	bc = c + 24
	am = c + 16
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn8102(m, bb, bc, am)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		e = s
		f = bb
		g = bc
		h = am
		j = W
		i = 3
		goto a
	}
	goto aD
aE:
	kW = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kW
	eI = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = eI
	az = c + 88
	aA = c + 8
	cX = eI
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8125(m, az, aA, c)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		e = s
		f = az
		g = aA
		h = am
		j = cX
		i = 4
		goto a
	}
	goto aH
aI:
	kX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	y = kX
	goto aJ
aK:
	b6 = 0
	gO = m.G1
	if gO == 2 {
		goto bs
	}
	b7 = s
	b8 = 32
	bd = 18076992
	dz = b6
	dA = b6
bt:
	gY = m.G1
	if gY == 2 {
		goto bu
	}
	dB = b6
bv:
	g5 = m.G1
	if g5 == 0 {
		goto bw
	}
	ca = dz
	cb = dA
bx:
	ha = m.G1
	dD = 0
	if base.B2i32(ha == dD)|base.B2i32(dB == dD) != 0 {
		goto by
	}
	dE = bd
bz:
	hd = m.G1
	if hd == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hn = m.G1
	if hn == 1 {
		e = s
		f = az
		g = aA
		h = am
		j = y
		i = 5
		goto a
	}
	u = dF
	goto aL
bs:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 20
	gS = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	gU = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	b7 = gT
	b8 = gU
	bd = gV
	dz = gX
	dA = gW
	goto bt
bB:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b7
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = ca
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	dF = 0
	goto o
bu:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	dB = g4
	goto bv
bw:
	g6 = m.G0
	b9 = g6 - 16
	m.G0 = b9
	dC = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dC
	g7 = *(*int32)(unsafe.Add(a, uint32(dC+28)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+12)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+328)))
	ca = g9
	cb = b9
	goto bx
by:
	m.StepsLeft = b - 1
	hb = Fn4368(m, ca, b7, b8, bd)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		goto bB
	}
	dE = hb
	goto bz
bA:
	m.G0 = cb + 16
	dF = dE
	goto o
aM:
	be = u + 20
	an = u + 16
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if hp&1 == 0 {
		goto bC
	}
	bf = be
bD:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 1
	*(*int32)(unsafe.Add(a, uint32(bf+20))) = 2
	dG = bf + 28
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	hs = hr&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(hs)
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ht&1 == 0 {
		goto bE
	}
	cc = be
bF:
	*(*int64)(unsafe.Add(a, uint32(cc))) = y
	dH = cc + 28
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(dH))))
	cd = hv & 51199
	*(*uint16)(unsafe.Add(a, uint32(dH))) = uint16(cd)
	ae = base.I32_wrap_i64(y)
	if ae&1 != 0 {
		U = cd
		w = u
		I = ae
		V = an
		Z = y
		goto d
	}
	if ae == 0 {
		U = cd
		w = u
		I = ae
		V = an
		Z = y
		goto d
	}
	ce = ae & 2
	if ce != 0 {
		U = ce
		w = u
		I = ae
		V = an
		Z = y
		goto d
	}
	bg = ce
	aD = ae
	bh = an
	goto aN
bC:
	hq = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = hq
	goto bD
bE:
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	cc = hu
	goto bF
aO:
	m.StepsLeft = b - 1
	Fn4361(m, u, aD)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		e = bg
		f = u
		g = aD
		h = bh
		j = y
		i = 6
		goto a
	}
	goto aP
L:
	if r != 0 {
		n = R
		goto p
	}
	hA = *(*int32)(unsafe.Add(a, uint32(R)))
	if hA&31 != 15 {
		n = R
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(R+16)))
	hB = base.B2i32(dJ != 3)
	if dJ != 3 {
		v = R
		F = hB
		G = r
		L = X
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(R+12)))
	n = hC
p:
	dK = 0
	dL = base.B2i32(n&1 == dK)
	if dL == dK {
		goto bG
	}
	hD = base.B2i32(n == 0)
	if n == 0 {
		v = n
		F = hD
		G = r
		L = X
		goto b
	}
	dM = n & 2
	if dM != 0 {
		v = n
		F = dM
		G = r
		L = X
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	dO = base.B2i32(dN&31 != 10)
	if dN&31 != 10 {
		v = n
		F = dO
		G = r
		L = X
		goto b
	}
	o = n
	cf = dO
	goto M
bG:
	aH = n
	aI = dL
	aJ = r
	Y = base.I64_extend_i32_s(n)
	goto e
N:
	cg = 0
	hF = m.G1
	if hF == 2 {
		goto bH
	}
	bi = o
	ao = cg
	dP = cg
bI:
	hN = m.G1
	if hN == 2 {
		goto bJ
	}
	dQ = cg
bK:
	hU = m.G1
	if hU == 0 {
		goto bL
	}
	ap = dP
bM:
	hW = m.G1
	dS = 0
	if base.B2i32(hW == dS)|base.B2i32(dQ == dS) != 0 {
		goto bN
	}
	S = bi
bO:
	hZ = m.G1
	if hZ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	id = m.G1
	if id == 1 {
		e = Q
		f = o
		g = cf
		h = r
		j = X
		i = 7
		goto a
	}
	bk = dZ
	goto O
bH:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 12
	hJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(ch)))
	hL = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	bi = hK
	ao = hM
	dP = hL
	goto bI
bQ:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bi
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ap
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	dZ = 0
	goto q
bJ:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	dQ = hT
	goto bK
bL:
	hV = m.G0
	dR = hV - 16
	m.G0 = dR
	ap = dR
	goto bM
bN:
	m.StepsLeft = b - 1
	hX = Fn5989(m, bi)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto bQ
	}
	S = hX
	goto bO
bP:
	if S&1 != 0 {
		goto bR
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S)))
	if dU&16384 == 0 {
		goto bS
	}
	ci = S + 12
	dV = int32(uint32(dU)>>15) & 511
bT:
	bj = ci
	cj = dV<<2 + ci
bU:
	aE = cj
	ck = bj - cj
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) <= uint32(bj) {
		goto bW
	}
	dW = 4
	dX = aE - dW
	h2 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if h2 == 0 {
		aE = dX
		ck = ck + dW
		goto bV
	}
bW:
	if aE == bj {
		goto bX
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aE-4)))
	dY = base.I32_clz(h3)
	if ao != 0 {
		goto bY
	}
bZ:
	cm = 0 - (ck + int32(uint32(dY)>>3))
r:
	m.G0 = ap + 16
	dZ = cm
	goto q
bR:
	dT = S >> 31
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = S>>1 ^ dT - dT
	bj = ap + 12
	cj = ap + 16
	goto bU
bS:
	h0 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	h1 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	ci = h0
	dV = h1
	goto bT
bX:
	cl = 0
	if ao == cl {
		cm = cl
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	cm = cl
	goto r
bY:
	*(*int32)(unsafe.Add(a, uint32(ao))) = dY & 7
	goto bZ
P:
	ig = base.B2i32(8 < uint32(bk))
	if 8 < uint32(bk) {
		v = o
		F = ig
		G = r
		L = X
		goto b
	}
	bl = c + 104
	a2 = 1
	goto Q
R:
	aF = 0
	ii = m.G1
	if ii == 2 {
		goto b0
	}
	aG = o
	co = bl
	cp = 1
	cq = 8
	cr = aF
	cs = 64
	d0 = aF
	ct = aF
	cu = aF
b1:
	iw = m.G1
	if iw == 2 {
		goto b2
	}
	cv = aF
b3:
	iD = m.G1
	if iD == 0 {
		goto b4
	}
	T = d0
b5:
	iF = m.G1
	d1 = 0
	if base.B2i32(iF == d1)|base.B2i32(cv == d1) != 0 {
		goto b6
	}
	cx = aG
b7:
	iI = m.G1
	if iI == 0 {
		goto b8
	}
	bm = cx
	cE = ct
	cF = cu
b9:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(cv == 1) != 0 {
		goto ca
	}
	d6 = bm
cb:
	iO = m.G1
	if iO == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iY = m.G1
	if iY == 1 {
		e = Q
		f = o
		g = bl
		h = r
		j = a2
		i = 8
		goto a
	}
	aq = eb
	goto S
b0:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 36
	im = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(D)))
	io = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(D)+20))
	is = *(*int32)(unsafe.Add(a, uint32(D)+24))
	it = *(*int32)(unsafe.Add(a, uint32(D)+28))
	iu = *(*int32)(unsafe.Add(a, uint32(D)+32))
	iv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aG = in
	co = iv
	cp = io
	cq = ip
	cr = iq
	cs = ir
	d0 = is
	ct = it
	cu = iu
	goto b1
t:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ea
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = d8
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = d9
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 36
	eb = 0
	goto s
b2:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	cv = iC
	goto b3
b4:
	iE = m.G0
	cw = iE - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = aG
	T = cw
	goto b5
b6:
	m.StepsLeft = b - 1
	iG = Fn5989(m, aG)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		d7 = aG
		d8 = ct
		d9 = cu
		ea = 0
		goto t
	}
	cx = iG
	goto b7
b8:
	d2 = T + 12
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(d2))) = cx
	d3 = 1
	af = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if af&d3 != 0 {
		goto cd
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if cz&8192 != 0 {
		goto ce
	}
	cA = -1
cf:
	if cz&16384 == 0 {
		goto cg
	}
	cB = int32(uint32(cz)>>15) & 511
	cC = cA
	cD = af + 12
u:
	bm = cD
	cE = cB
	cF = cC
	goto b9
cd:
	d4 = 1
	cy = af >> 31
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = af>>(uint(d4)%32) ^ cy - cy
	cB = d3
	cC = cy | d4
	cD = T + 8
	goto u
ce:
	cA = 1
	goto cf
cg:
	iJ = *(*int32)(unsafe.Add(a, uint32(af+12)))
	iK = *(*int32)(unsafe.Add(a, uint32(af+16)))
	cB = iJ
	cC = cA
	cD = iK
	goto u
ca:
	m.StepsLeft = b - 1
	iM = Fn3167(m, cF, bm, cE, co, cp, cq, cr, cs)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	iN = m.G1
	if iN == d5 {
		d7 = bm
		d8 = cE
		d9 = cF
		ea = d5
		goto t
	}
	d6 = iM
	goto cb
cc:
	m.G0 = T + 16
	eb = d6
	goto s
T:
	ag = aq + 1
	switch ag {
	case 0:
		goto ch
	case 1:
		aH = o
		aI = aq
		aJ = ag
		Y = a2
		goto e
	default:
	}
	i0 = base.B2i32(aq != 1)
	if aq != 1 {
		v = o
		F = i0
		G = ag
		L = a2
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(c)+104))
	ed = base.B2i32(4611686018427387903 < uint64(bB))
	if 4611686018427387903 < uint64(bB) {
		v = o
		F = ed
		G = ag
		L = bB
		goto b
	}
	eK = 1
	aH = o
	aI = ed
	aJ = ag
	Y = bB<<(uint(eK)%64) | eK
	goto e
ch:
	bA = *(*int64)(unsafe.Add(a, uint32(c)+104))
	ec = base.B2i32(4611686018427387904 < uint64(bA))
	if 4611686018427387904 < uint64(bA) {
		v = o
		F = ec
		G = ag
		L = bA
		goto b
	}
	eJ = 1
	aH = o
	aI = ec
	aJ = ag
	Y = eJ - bA<<(uint(eJ)%64)
	goto e
U:
	eL = L
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	eM = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = eM
	bn = c - -64
	bo = c + 56
	bp = c + 48
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8102(m, bn, bo, bp)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = Q
		f = bn
		g = bo
		h = bp
		j = Y
		i = 9
		goto a
	}
	goto Z
aa:
	kY = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = kY
	eN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	aK = c + 72
	aL = c + 40
	aM = c + 32
	cY = eN
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8103(m, aK, aL, aM)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		e = Q
		f = aK
		g = aL
		h = aM
		j = cY
		i = 10
		goto a
	}
	goto ad
ae:
	kZ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	N = kZ
	goto af
ag:
	cG = 0
	ja = m.G1
	if ja == 2 {
		goto ci
	}
	cH = Q
	cI = 32
	bq = 18076992
	ee = cG
	ef = cG
cj:
	jk = m.G1
	if jk == 2 {
		goto ck
	}
	eg = cG
cl:
	jr = m.G1
	if jr == 0 {
		goto cm
	}
	cK = ee
	cL = ef
cn:
	jw = m.G1
	ei = 0
	if base.B2i32(jw == ei)|base.B2i32(eg == ei) != 0 {
		goto co
	}
	ej = bq
cp:
	jz = m.G1
	if jz == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jJ = m.G1
	if jJ == 1 {
		e = Q
		f = aK
		g = aL
		h = aM
		j = N
		i = 11
		goto a
	}
	H = ek
	goto ah
ci:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 20
	je = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(aN)))
	jg = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	cH = jf
	cI = jg
	bq = jh
	ee = jj
	ef = ji
	goto cj
cr:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cH
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = cK
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 20
	ek = 0
	goto v
ck:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	eg = jq
	goto cl
cm:
	js = m.G0
	cJ = js - 16
	m.G0 = cJ
	eh = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = eh
	jt = *(*int32)(unsafe.Add(a, uint32(eh+28)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt+12)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+328)))
	cK = jv
	cL = cJ
	goto cn
co:
	m.StepsLeft = b - 1
	jx = Fn4368(m, cK, cH, cI, bq)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		goto cr
	}
	ej = jx
	goto cp
cq:
	m.G0 = cL + 16
	ek = ej
	goto v
ai:
	br = H + 20
	ar = H + 16
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jL&1 == 0 {
		goto cs
	}
	bs = br
ct:
	*(*int64)(unsafe.Add(a, uint32(bs))) = 1
	*(*int32)(unsafe.Add(a, uint32(bs+20))) = 2
	el = bs + 28
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	jO = jN&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(el))) = uint16(jO)
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jP&1 == 0 {
		goto cu
	}
	cM = br
cv:
	*(*int64)(unsafe.Add(a, uint32(cM))) = N
	em = cM + 28
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	aP = jR & 51199
	*(*uint16)(unsafe.Add(a, uint32(em))) = uint16(aP)
	ah = base.I32_wrap_i64(N)
	if ah&1 != 0 {
		U = aP
		w = H
		I = ah
		V = ar
		Z = N
		goto d
	}
	if ah == 0 {
		U = aP
		w = H
		I = ah
		V = ar
		Z = N
		goto d
	}
	if ah&2 != 0 {
		U = aP
		w = H
		I = ah
		V = ar
		Z = N
		goto d
	}
	cN = aP
	bt = ah
	cO = ar
	goto aj
cs:
	jM = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = jM
	goto ct
cu:
	jQ = *(*int32)(unsafe.Add(a, uint32(br)))
	cM = jQ
	goto cv
ak:
	m.StepsLeft = b - 1
	Fn4361(m, H, bt)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		e = cN
		f = H
		g = bt
		h = cO
		j = N
		i = 12
		goto a
	}
	goto al
am:
	aQ = 0
	jV = m.G1
	if jV == 2 {
		goto cw
	}
	J = w
	aS = aQ
	aT = aQ
	en = aQ
	eo = aQ
cx:
	j5 = m.G1
	if j5 == 2 {
		goto cy
	}
	bu = aQ
cz:
	kc = m.G1
	if kc == 0 {
		goto cA
	}
	as = en
	aU = eo
cB:
	ke = m.G1
	if ke == 0 {
		goto cC
	}
	cP = aS
	aV = aT
	aW = as
cD:
	kg = m.G1
	if kg == 0 {
		goto cE
	}
	cR = cP
cF:
	kh = m.G1
	es = 0
	if base.B2i32(kh == es)|base.B2i32(bu == es) != 0 {
		goto cG
	}
cH:
	kj = m.G1
	if kj == 0 {
		goto cI
	}
	et = cR
cJ:
	kk = m.G1
	if kk == 0 {
		goto cK
	}
	aX = et
	aY = aV
	aZ = aW
g:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(bu == 1) != 0 {
		goto cL
	}
cM:
	kp = m.G1
	if kp == 0 {
		goto cN
	}
	ew = aX
	ex = aY
	ey = aZ
cO:
	kq = m.G1
	if kq == 0 {
		goto cP
	}
	cS = ew
cQ:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(bu == 2) != 0 {
		goto cR
	}
cS:
	kv = m.G1
	if kv == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kF = m.G1
	if kF == 1 {
		e = U
		f = w
		g = I
		h = V
		j = Z
		i = 13
		goto a
	}
	bx = ez
	goto an
cw:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 20
	jZ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	j1 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	J = j0
	aS = j1
	aT = j4
	en = j2
	eo = j3
	goto cx
h:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = cW
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cU
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 20
	ez = 0
	goto w
cy:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	bu = kb
	goto cz
cA:
	kd = m.G0
	ep = kd - 16
	m.G0 = ep
	as = base.B2i32(J == 0)
	aU = ep
	goto cB
cC:
	if as != 0 {
		aX = aS
		aY = aT
		aZ = as
		goto g
	}
	if J&3 != 0 {
		aX = aS
		aY = aT
		aZ = as
		goto g
	}
	kf = *(*int32)(unsafe.Add(a, uint32(J)))
	if kf&31 != 12 {
		aX = aS
		aY = aT
		aZ = as
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(J+16)))
	er = eq & -2
	cP = er
	aV = eq
	aW = er
	goto cD
cE:
	bv = cP
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 18076992 {
		et = bv
		goto cJ
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bv+52)))
	if cQ != 0 {
		bv = cQ
		goto cU
	}
	cR = cQ
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn3913(m, aW, 18076992)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		cT = cR
		cU = aV
		cV = aW
		cW = 0
		goto h
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	eu = J + 20
	if aV&1 == 0 {
		goto cV
	}
	bw = eu
cW:
	km = int32(*(*uint16)(unsafe.Add(a, uint32(bw+28))))
	if km&14336 == 6144 {
		ew = bw
		ex = aV
		ey = aW
		goto cO
	}
	m.G0 = aU + 16
	ez = bw
	goto w
cV:
	kl = *(*int32)(unsafe.Add(a, uint32(eu)))
	bw = kl
	goto cW
cL:
	m.StepsLeft = b - 1
	Fn3914(m, J, 16875815)
	a = m.M
	b = m.StepsLeft
	ev = 1
	ko = m.G1
	if ko == ev {
		cT = aX
		cU = aY
		cV = aZ
		cW = ev
		goto h
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	kr = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	ks = Fn5948(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU))) = ks
	cS = kr
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn3887(m, cS, 16992442, aU)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		cT = cS
		cU = ex
		cV = ey
		cW = 2
		goto h
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eA = 28
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(ab+eA))))
	eB = bx + eA
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	kJ = kH&14336 | kI&51199
	*(*uint16)(unsafe.Add(a, uint32(eB))) = uint16(kJ)
	eC = 16
	kK = *(*int32)(unsafe.Add(a, uint32(ab+eC)))
	*(*int32)(unsafe.Add(a, uint32(bx+eC))) = kK
	eD = 20
	kL = *(*int32)(unsafe.Add(a, uint32(ab+eD)))
	*(*int32)(unsafe.Add(a, uint32(bx+eD))) = kL
	m.G0 = c + 112
	m.StepsLeft = b
	return w
}
func Fn8468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dm, dn, do, dp, dq, A, dr, ds, dt, du, dv, dw, dx, c, h int32
	var bK, n, J, o, p, dy, dz, dA, dB, dC, dD, dE, i, dF, O, dG int32
	var dH, dI, aU, aV, bL, bM, dJ, dK, dL, dM, aW, bN, bO, dN, dO, bP int32
	var dP, P, dQ, dR, bQ, aX, dS, dT, dU, dV, dW, bR, dX, dY, bS, bT int32
	var dZ, d0, d1, d2, d3, d4, d5, bU, d6, d7, bV, d8, ag, ah, d9, ea int32
	var bW, ai, eb, bX, ec, ed, bY, aY, ee, ef, eg, eh, ei, ej, ek, bZ int32
	var el, em, en, b0, eo, j, ep, eq, b1, aZ, a0, a1, er, es, b2, et int32
	var b3, a2, Q, aj, eu, b4, R, S, ev, b5, ew, ex, ey, e, ez, b6 int32
	var b7, T, U, b8, b9, a3, ca, a4, cb, a5, a6, a7, eA, ak, al, B int32
	var C, D, eB, eC, a8, eD, eE, eF, eG, eH, cc, eI, eJ, cd, ce, eK int32
	var eL, eM, eN, eO, eP, eQ, cf, eR, eS, cg, eT, am, an, eU, eV, ch int32
	var ao, eW, ci, eX, eY, cj, a9, eZ, e0, e1, e2, e3, e4, e5, ck, e6 int32
	var e7, e8, cl, e9, q, fa, fb, cm, ba, bb, bc, fc, fd, fe, cn, bd int32
	var r, ff, co, fg, k, fh, cp, fi, fj, fk, cq, cr, be, fl, bf, cs int32
	var bg, ct, fm, ap, fn, bh, fo, fp, cu, V, fq, fr, fs, cv, cw, cx int32
	var cy, ft, cz, cA, bi, bj, fu, W, fv, fw, fx, fy, fz, X, fA, fB int32
	var fC, fD, fE, bk, Y, cB, cC, cD, fF, fG, fH, fI, fJ, fK, fL, aq int32
	var fM, fN, cE, fO, E, bl, fP, Z, fQ, bm, cF, fR, bn, bo, ar, cG int32
	var fS, as, aa, fT, cH, fU, fV, bp, fW, at, cI, fX, au, fY, fZ, cJ int32
	var f0, cK, cL, f1, f2, f3, f4, f5, f6, bq, br, bs, f7, f8, f9, ga int32
	var gb, gc, ab, gd, ge, gf, gg, gh, av, bt, gi, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, gj, aw, ax, bu, bv, bw, bx, by, gk, gl, gm int32
	var gn, gp, gq, F, gr, gs, gt, gu, gv, gw, gx, cW, ay, d, cX, K int32
	var ac, G, gy, gz, gA, gB, gC, gD, gE, ad, gF, gG, cY, gH, bz, f int32
	var gI, cZ, bA, gJ, c0, bB, gK, gL, gM, gN, gO, c1, gP, gQ, c2, c3 int32
	var gR, gS, gT, gU, gV, gW, gX, c4, gY, gZ, c5, g0, az, aA, g1, g2 int32
	var c6, aB, g3, c7, g4, g5, c8, bC, g6, g7, g8, g9, ha, hb, hc, c9 int32
	var hd, he, hf, da, hg, l, hh, hi, hj, hk, db, L, aC, hl, bD, hm int32
	var aD, ae, af, hn, ho, dc, hp, aE, hq, hr, dd, N, aF, aG, aH, de int32
	var hs, df, aI, aJ, aK, aL, ht, dg, aM, hu, hv, hw, dh, bE, di, hx int32
	var aN, hy, dj, hz, bF, bG, hA, hB, hC, bH, hD, bI, hE, bJ, hF, hG int32
	var hH, hI, aO, aP, aQ, aR, aS, aT, hJ, hK, hL, hM, hN, hO, H, hP int32
	var hQ, hR, hS, s, t, u, v, w, x, y, z, hT, hU, hV, hW, hX int32
	var hY, I, hZ, h0, h1 int32
	var dk, dl, h2, h3 int64
	_, _ = fZ, f4
	g = 0
	dm = m.G1
	if dm == 2 {
		goto G
	}
	c = l0
	h = l1
	bK = g
	n = g
	J = g
	o = g
	p = g
H:
	dy = m.G1
	if dy == 2 {
		goto I
	}
	i = g
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	O = bK
	dl = 0
L:
	dG = m.G1
	if dG == 0 {
		goto M
	}
	P = O
N:
	dQ = m.G1
	if dQ|P == 0 {
		a2 = P
		Q = J
		aj = h + 16
		goto m
	}
	dR = m.G1
	bQ = 0
	if base.B2i32(dR == bQ)|base.B2i32(i == bQ) != 0 {
		goto O
	}
	j = P
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
	a1 = J
R:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	b3 = h
T:
	a2 = j
	Q = a1
	aj = b3
m:
	eu = m.G1
	if eu == 0 {
		goto U
	}
	R = aj
	S = a2
V:
	ev = m.G1
	if S != 0 {
		goto W
	}
	b5 = 1
X:
	if b5 != 0 {
		goto Y
	}
	cP = c
	cQ = R
	cR = S
	cS = n
	cT = Q
	cU = o
	cV = p
Z:
	gj = m.G1
	if gj == 0 {
		goto aa
	}
	aw = cP
	ax = cQ
	bu = cR
	bv = cS
	bw = cT
	bx = cU
	by = cV
n:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
G:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 28
	dq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+12))
	du = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dr
	h = dx
	bK = ds
	n = dt
	J = du
	o = dv
	p = dw
	goto H
a:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = z
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = y
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 28
	m.StepsLeft = b
	return
I:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	i = dE
	goto J
K:
	dk = *(*int64)(unsafe.Add(a, uint32(h+80)))
	O = base.B2i32(dk != 0)
	dl = dk
	goto L
M:
	if O == 0 {
		goto ad
	}
	dM = m.G0
	aW = dM - 16
	m.G0 = aW
	bN = *(*int32)(unsafe.Add(a, _consts[40]))
	if bN != 0 {
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bO
	dN = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	bP = dO
af:
	h2 = *(*int64)(unsafe.Add(a, uint32(bP+8)))
	m.G0 = aW + 16
	if base.B2i32(dl == h2) == 0 {
		aw = c
		ax = h
		bu = O
		bv = n
		bw = J
		bx = o
		by = p
		goto n
	}
o:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	P = base.B2i32(dP&64 == 0)
	goto N
ad:
	dH = *(*int32)(unsafe.Add(a, _consts[40]))
	if dH != 0 {
		goto o
	}
	dI = m.G0
	aU = 16
	aV = dI - aU
	m.G0 = aV
	bL = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(bM+aU)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+32)))
	m.G0 = aV + aU
	if dL == dJ {
		goto o
	}
	aw = c
	ax = h
	bu = O
	bv = n
	bw = J
	bx = o
	by = p
	goto n
ae:
	bP = bN
	goto af
O:
	aX = 0
	dS = m.G1
	if dS == 2 {
		goto ag
	}
	bS = aX
	bT = aX
ah:
	dZ = m.G1
	if dZ == 2 {
		goto ai
	}
	bU = aX
aj:
	d6 = m.G1
	if d6 == 0 {
		goto ak
	}
	ag = bS
	ah = bT
al:
	d9 = m.G1
	if d9 == 0 {
		goto am
	}
	ai = ag
an:
	eb = m.G1
	bX = 0
	if base.B2i32(eb == bX)|base.B2i32(bU == bX) != 0 {
		goto ao
	}
	bY = ai
ap:
	aY = bY
p:
	ee = m.G1
	if ee == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eo = m.G1
	if eo == 1 {
		s = c
		t = h
		u = P
		v = n
		w = J
		x = o
		y = p
		z = 0
		goto a
	}
	j = b0
	goto P
ag:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bR)))
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bS = dX
	bT = dY
	goto ah
ar:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ai
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ah
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	b0 = 0
	goto q
ai:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bU = d5
	goto aj
ak:
	d7 = m.G0
	bV = d7 - 16
	m.G0 = bV
	d8 = *(*int32)(unsafe.Add(a, _consts[32]))
	ag = d8
	ah = bV
	goto al
am:
	if ag == 0 {
		goto as
	}
	ea = *(*int32)(unsafe.Add(a, _consts[33]))
	if ea == 0 {
		aY = ag
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bW
	ai = bW
	goto an
as:
	aY = 18712896
	goto p
ao:
	m.StepsLeft = b - 1
	ec = Fn8755(m, ai)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto ar
	}
	bY = ec
	goto ap
aq:
	m.G0 = ah + 16
	b0 = aY
	goto q
Q:
	eq = base.B2i32(j == 0)
	if j == 0 {
		a0 = eq
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if b1 != 0 {
		a0 = b1
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if aZ != 0 {
		a0 = aZ
		goto e
	}
	a2 = j
	Q = aZ
	aj = h + 16
	goto m
e:
	a1 = a0
	goto R
S:
	m.StepsLeft = b - 1
	es = Fn3287(m, h, j)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	et = m.G1
	if et == b2 {
		s = c
		t = h
		u = j
		v = n
		w = a1
		x = o
		y = p
		z = b2
		goto a
	}
	b3 = es
	goto T
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	R = b4
	S = base.B2i32(b4 == 0)
	goto V
W:
	b5 = ev
	goto X
Y:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 2) != 0 {
		goto at
	}
	e = R
au:
	ez = m.G1
	if ez == 0 {
		goto av
	}
	ak = S
	al = n
	B = Q
	C = o
	D = p
aw:
	eB = m.G1
	if eB|ak == 0 {
		bd = al
		r = c + 16
		goto r
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 3) != 0 {
		goto ax
	}
	q = ak
ay:
	fa = m.G1
	if fa == 0 {
		goto az
	}
	bc = al
aA:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(i == 4) != 0 {
		goto aB
	}
	cn = q
aC:
	bd = bc
	r = cn
r:
	ff = m.G1
	if ff == 0 {
		goto aD
	}
	k = bd
aE:
	fh = m.G1
	cp = 0
	if D&base.B2i32(fh == cp) == cp {
		goto aF
	}
aG:
	fk = m.G1
	if fk == 0 {
		goto aH
	}
	bj = e
aI:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(i == 6) != 0 {
		goto aJ
	}
aK:
	gh = m.G1
	if gh == 0 {
		goto aL
	}
	cN = c
	cO = bj
aM:
	cP = cN
	cQ = cO
	cR = r
	cS = k
	cT = B
	cU = C
	cV = D
	goto Z
at:
	m.StepsLeft = b - 1
	ex = Fn4850(m, R)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		s = c
		t = R
		u = S
		v = n
		w = Q
		x = o
		y = p
		z = 2
		goto a
	}
	e = ex
	goto au
av:
	b6 = 0
	b7 = base.B2i32(e == b6) | base.B2i32(e&3 != b6)
	if b7 != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&31 != 26 {
		goto f
	}
	if T&127002 == 53274 {
		goto f
	}
	if T&131072 != 0 {
		goto aN
	}
	U = 1610612736
aO:
	b8 = U & 268435457
	b9 = 0
	a3 = base.B2i32(U&268435456 == b9)
	if a3 == b9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T & -131078
	a5 = a3
	a6 = U
	a7 = b8
s:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ak = base.B2i32(eA&64 == 0)
	al = a5
	B = a6
	C = a7
	D = b7
	goto aw
f:
	ca = e + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = a4 & -134217729
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	a5 = cb
	a6 = a4
	a7 = a4 & -1811415041
	goto s
aN:
	U = 1879048193
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(e))) = T | 131072
	a5 = a3
	a6 = U
	a7 = b8
	goto s
ax:
	a8 = 0
	eD = m.G1
	if eD == 2 {
		goto aQ
	}
	cd = a8
	ce = a8
aR:
	eK = m.G1
	if eK == 2 {
		goto aS
	}
	cf = a8
aT:
	eR = m.G1
	if eR == 0 {
		goto aU
	}
	am = cd
	an = ce
aV:
	eU = m.G1
	if eU == 0 {
		goto aW
	}
	ao = am
aX:
	eW = m.G1
	ci = 0
	if base.B2i32(eW == ci)|base.B2i32(cf == ci) != 0 {
		goto aY
	}
	cj = ao
aZ:
	a9 = cj
t:
	eZ = m.G1
	if eZ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e9 = m.G1
	if e9 == 1 {
		s = c
		t = e
		u = ak
		v = al
		w = B
		x = C
		y = D
		z = 3
		goto a
	}
	q = cl
	goto ay
aQ:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 8
	eH = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(cc)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = eI
	ce = eJ
	goto aR
a1:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ao
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = an
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 8
	cl = 0
	goto u
aS:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cf = eQ
	goto aT
aU:
	eS = m.G0
	cg = eS - 16
	m.G0 = cg
	eT = *(*int32)(unsafe.Add(a, _consts[32]))
	am = eT
	an = cg
	goto aV
aW:
	if am == 0 {
		goto a2
	}
	eV = *(*int32)(unsafe.Add(a, _consts[33]))
	if eV == 0 {
		a9 = am
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ch
	ao = ch
	goto aX
a2:
	a9 = 18712896
	goto t
aY:
	m.StepsLeft = b - 1
	eX = Fn8755(m, ao)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto a1
	}
	cj = eX
	goto aZ
a0:
	m.G0 = an + 16
	cl = a9
	goto u
az:
	fb = base.B2i32(q == 0)
	if q == 0 {
		bb = fb
		goto g
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if cm != 0 {
		bb = cm
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if ba != 0 {
		bb = ba
		goto g
	}
	bd = ba
	r = c + 16
	goto r
g:
	bc = bb
	goto aA
aB:
	m.StepsLeft = b - 1
	fd = Fn3287(m, c, q)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		s = c
		t = e
		u = q
		v = bc
		w = B
		x = C
		y = D
		z = 4
		goto a
	}
	cn = fd
	goto aC
aD:
	co = r + 8
	fg = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = e
	k = fg
	goto aE
aF:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(i == 5) != 0 {
		goto a3
	}
a4:
	goto aG
a3:
	m.StepsLeft = b - 1
	Fn4361(m, c, e)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		s = c
		t = e
		u = r
		v = k
		w = B
		x = C
		y = D
		z = 5
		goto a
	}
	goto a4
aH:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cq
	if k == cq {
		bi = e
		goto v
	}
	cr = base.B2i32(e == k)
	if e == k {
		bi = cr
		goto v
	}
	be = 0
	fl = m.G0
	bf = fl - 16
	m.G0 = bf
	cs = *(*int32)(unsafe.Add(a, _consts[40]))
	if cs == be {
		goto a5
	}
	ap = cs
a6:
	if ap != 0 {
		goto a7
	}
a8:
	bh = ap
w:
	m.StepsLeft = b - 1
	fo = Fn4342(m, bh)
	a = m.M
	b = m.StepsLeft
	cu = fo
a9:
	V = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if fq != 0 {
		goto ba
	}
bb:
	h3 = *(*int64)(unsafe.Add(a, uint32(V+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cv = base.I32_wrap_i64(int64(uint64(h3*base.I64_extend_i32_u(k-fs)) >> 48))
	cw = int32(1) << (uint(cv) % 32)
	cx = V + int32(uint32(cv)>>3)&8188 + 1596
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cw&cy == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy & int32(int64(cw)^int64(int32(-1)))
	ft = *(*int32)(unsafe.Add(a, uint32(V+36)))
	cz = ft + 512
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA - 1
h:
	m.G0 = bf + 16
	bi = cr
v:
	bj = bi
	goto aI
bc:
	fp = *(*int32)(unsafe.Add(a, uint32(ap+328)))
	cu = fp
	goto a9
a5:
	bg = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	if bg == 0 {
		bh = be
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	if ct == 0 {
		bh = be
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	ap = fm
	goto a6
a7:
	fn = *(*int32)(unsafe.Add(a, _consts[75]))
	if fn == 0 {
		goto bc
	}
	goto a8
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(V+36)))
	if fr != cu {
		goto h
	}
	goto bb
aJ:
	W = 0
	fv = m.G1
	if fv == 2 {
		goto bd
	}
	bk = c
	Y = r
	cB = W
	cC = W
	cD = W
be:
	fF = m.G1
	if fF == 2 {
		goto bf
	}
	aq = W
bg:
	fM = m.G1
	if fM == 0 {
		goto bh
	}
	E = cB
	bl = cC
bi:
	fP = m.G1
	if fP == 0 {
		goto bj
	}
	bo = bl
	ar = cD
	cG = W
bk:
	fS = m.G1
	if fS == 0 {
		goto bl
	}
	as = bo
	aa = ar
bm:
	fT = m.G1
	cH = 0
	if base.B2i32(fT == cH)|base.B2i32(aq == cH) != 0 {
		goto bn
	}
	bp = as
bo:
	fW = m.G1
	if fW == 0 {
		cK = bp
		cL = aa
		goto bp
	}
	at = bp
	cI = aa
bq:
	fX = m.G1
	if fX != 0 {
		goto br
	}
	au = E + 15
bs:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(aq == 1) != 0 {
		goto bt
	}
bu:
	cK = at
	cL = au
bp:
	f1 = m.G1
	if f1 == 0 {
		goto bv
	}
bw:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aq == 2) != 0 {
		goto bx
	}
b:
	f6 = m.G1
	if f6 == 0 {
		goto by
	}
x:
	gg = m.G1
	if gg == 1 {
		s = c
		t = bj
		u = r
		v = k
		w = B
		x = C
		y = D
		z = 6
		goto a
	}
	goto aK
bd:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 20
	fz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	fB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bk = fA
	Y = fB
	cB = fE
	cC = fC
	cD = fD
	goto be
i:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = bs
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bk
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = E
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	goto x
bf:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	aq = fL
	goto bg
bh:
	fN = m.G0
	cE = fN - 16
	m.G0 = cE
	fO = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	E = cE
	bl = fO
	goto bi
bj:
	if bl != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if Z == 0 {
		goto b
	}
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(fQ)
	if Z&3 != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bm&31 != 26 {
		goto j
	}
	if bm&127002 == 53274 {
		goto j
	}
	if bm&131072 != 0 {
		goto bz
	}
	cF = 1610612736
bA:
	bn = cF
bB:
	bo = bn
	ar = Z
	cG = base.B2i32(bn&67108864 == 0)
	goto bk
j:
	fR = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	bn = fR
	goto bB
bz:
	cF = 1879048193
	goto bA
bl:
	if cG != 0 {
		at = bo
		cI = ar
		goto bq
	}
	as = ar + 12
	aa = E + 15
	goto bm
bn:
	m.StepsLeft = b - 1
	fU = Fn7370(m, as, 4583, aa)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bq = as
		br = aa
		bs = 0
		goto i
	}
	bp = fU
	goto bo
br:
	au = cI
	goto bs
bt:
	m.StepsLeft = b - 1
	fZ = Fn7302(m, at, 4584, au)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f0 = m.G1
	if f0 == cJ {
		bq = at
		br = au
		bs = cJ
		goto i
	}
	goto bu
bv:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+15)))
	if f2 != 1 {
		goto b
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	f4 = Fn8361(m, bk, Y)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		bq = cK
		br = cL
		bs = 2
		goto i
	}
	goto b
by:
	m.G0 = E + 16
	goto x
aL:
	if c&3 != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 26 {
		goto k
	}
	if av&127002 == 53274 {
		goto k
	}
	if B&268435456 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av & -131078
	m.StepsLeft = b
	return
k:
	bt = c + 8
	gi = *(*int32)(unsafe.Add(a, uint32(bt)))
	cM = C | gi&1677197312
	*(*int32)(unsafe.Add(a, uint32(bt))) = cM
	cN = bt
	cO = cM
	goto aM
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = av | 131072
	m.StepsLeft = b
	return
aa:
	m.StepsLeft = b
	return
ab:
	gl = m.G1
	if gl == 2 {
		goto bD
	}
	cW = g
	ay = 0
	d = ax
	cX = g
	K = aw
	ac = g
	G = g
bE:
	gy = m.G1
	if gy == 2 {
		goto bF
	}
	ad = g
bG:
	gF = m.G1
	if gF == 0 {
		goto bH
	}
	bz = cW
	f = cX
bI:
	gI = m.G1
	if gI == 0 {
		goto bJ
	}
	bA = bz
bK:
	gJ = m.G1
	c0 = 0
	if base.B2i32(gJ == c0)|base.B2i32(ad == c0) != 0 {
		goto bL
	}
	l = ay
bM:
	hh = m.G1
	if hh == 0 {
		goto bN
	}
	L = bA
	aC = ac
bO:
	hl = m.G1
	if hl == 0 {
		goto bP
	}
	aD = l
	ae = aC
	af = G
bQ:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(ad == 1) != 0 {
		goto bR
	}
	aE = aD
bS:
	hq = m.G1
	if hq == 0 {
		goto bT
	}
	dd = L
bU:
	N = dd
	aF = aE
	aG = ae
	aH = af
l:
	if N != 0 {
		goto bV
	}
	de = d + 16
bW:
	hs = m.G1
	if hs != 0 {
		goto bX
	}
	df = de
bY:
	aI = aF
	aJ = aG
	aK = aH
	aL = df
y:
	ht = m.G1
	if ht == 0 {
		goto bZ
	}
	aM = aL
b0:
	hu = m.G1
	if hu == 0 {
		goto b1
	}
	bG = aM
b2:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(ad == 2) != 0 {
		goto b3
	}
	bH = bG
b4:
	hD = m.G1
	if hD == 0 {
		goto b5
	}
b6:
	bI = bH
b7:
	hE = m.G1
	if hE == 0 {
		goto b8
	}
	bJ = K
b9:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(ad == 3) != 0 {
		goto ca
	}
cb:
	hH = m.G1
	if hH == 0 {
		goto cc
	}
z:
	hI = m.G1
	if hI == 0 {
		goto cd
	}
A:
	hS = m.G1
	if hS == 1 {
		s = aw
		t = ax
		u = bu
		v = bv
		w = bw
		x = bx
		y = by
		z = 7
		goto a
	}
	goto ac
bD:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 28
	gq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	gs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gv = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cW = gs
	ay = gx
	d = gw
	cX = gt
	K = gr
	ac = gu
	G = gv
	goto bE
c:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = aT
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = aS
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 28
	goto A
bF:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ad = gE
	goto bG
bH:
	gG = m.G0
	cY = gG - 16
	m.G0 = cY
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bz = base.B2i32(gH&1 == 0)
	f = cY
	goto bI
bJ:
	if bz == 0 {
		goto ce
	}
cf:
	aI = ay
	aJ = ac
	aK = G
	aL = d + 16
	goto y
cg:
	bA = cZ
	goto bK
ce:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cZ != 0 {
		goto cg
	}
	goto cf
bL:
	bB = 0
	gK = m.G1
	if gK == 2 {
		goto ch
	}
	c2 = bB
	c3 = bB
ci:
	gR = m.G1
	if gR == 2 {
		goto cj
	}
	c4 = bB
ck:
	gY = m.G1
	if gY == 0 {
		goto cl
	}
	az = c2
	aA = c3
cm:
	g1 = m.G1
	if g1 == 0 {
		goto cn
	}
	aB = az
co:
	g3 = m.G1
	c7 = 0
	if base.B2i32(g3 == c7)|base.B2i32(c4 == c7) != 0 {
		goto cp
	}
	c8 = aB
cq:
	bC = c8
B:
	g6 = m.G1
	if g6 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	hg = m.G1
	if hg == 1 {
		aO = bA
		aP = ay
		aQ = K
		aR = ac
		aS = G
		aT = 0
		goto c
	}
	l = da
	goto bM
ch:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(c1)))
	gQ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	c2 = gP
	c3 = gQ
	goto ci
cs:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aB
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = aA
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 8
	da = 0
	goto C
cj:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c4 = gX
	goto ck
cl:
	gZ = m.G0
	c5 = gZ - 16
	m.G0 = c5
	g0 = *(*int32)(unsafe.Add(a, _consts[32]))
	az = g0
	aA = c5
	goto cm
cn:
	if az == 0 {
		goto ct
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if g2 == 0 {
		bC = az
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c6
	aB = c6
	goto co
ct:
	bC = 18712896
	goto B
cp:
	m.StepsLeft = b - 1
	g4 = Fn8755(m, aB)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto cs
	}
	c8 = g4
	goto cq
cr:
	m.G0 = aA + 16
	da = bC
	goto C
bN:
	if l == 0 {
		goto D
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if hi != 0 {
		goto D
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if hj == 0 {
		aI = l
		aJ = ac
		aK = G
		aL = d + 16
		goto y
	}
D:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	db = 0
	L = db
	aC = base.B2i32(hk&1 == db)
	goto bO
bP:
	if aC != 0 {
		N = L
		aF = l
		aG = aC
		aH = G
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bD == 0 {
		N = L
		aF = l
		aG = bD
		aH = G
		goto l
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = hm
	ae = bD
	af = f + 4
	goto bQ
bR:
	m.StepsLeft = b - 1
	ho = Fn7354(m, ae, aD, af)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hp = m.G1
	if hp == dc {
		aO = L
		aP = aD
		aQ = K
		aR = ae
		aS = af
		aT = dc
		goto c
	}
	aE = ho
	goto bS
bT:
	if aE == 0 {
		N = L
		aF = aE
		aG = ae
		aH = af
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = hr
	goto bU
bV:
	de = N
	goto bW
bX:
	df = N
	goto bY
bZ:
	dg = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dg
	aM = dg
	goto b0
b1:
	if aM != 0 {
		bI = aM
		goto b7
	}
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if hv != 1 {
		goto E
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hw&1 == 0 {
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if dh != 0 {
		bF = dh
		goto F
	}
E:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 26 {
		goto d
	}
	if bE&127002 == 53274 {
		goto d
	}
	if bE&131072 != 0 {
		goto cu
	}
	di = 1610612736
cv:
	aN = di
cw:
	if aN&67108864 != 0 {
		bF = aN
		goto F
	}
	hy = *(*int32)(unsafe.Add(a, _consts[78]))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(hy+aN&524287*20+16))))
	hz = base.B2i32(dj == 0)
	if dj == 0 {
		goto z
	}
	bF = hz
F:
	bG = bF
	goto b2
d:
	hx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aN = hx
	goto cw
cu:
	di = 1879048193
	goto cv
b3:
	m.StepsLeft = b - 1
	hB = Fn8370(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		aO = bG
		aP = aI
		aQ = K
		aR = aJ
		aS = aK
		aT = 2
		goto c
	}
	bH = hB
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	goto b6
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	bJ = f + 4
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn8384(m, bI, 4601, bJ, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aO = bI
		aP = aI
		aQ = bJ
		aR = aJ
		aS = aK
		aT = 3
		goto c
	}
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	goto z
cd:
	m.G0 = f + 16
	goto A
}
func Fn8549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ec, ed, ee, ef, eg, E, eh, ei, ej, ek, el, em, en, eo, ep int32
	var f, V, g, h, j, cc, cd, ce, cf, eq, er, es, et, eu, ev, ew int32
	var o, ex, ey, cg, ch, ez, eA, ci, cj, a7, ak, ab, c, eB, al, am int32
	var eC, ck, eD, a8, an, eE, cl, eF, cm, eG, a9, eH, cn, N, ac, eI int32
	var co, eJ, eK, ao, eL, cp, eM, eN, F, W, ba, ad, i, eO, ap, eP int32
	var cq, eQ, eR, eS, eT, eU, eV, eW, aq, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, cr, cs, e5, e6, ct, e7, e8, e9, fa, fb, fc, cu, fd, fe, ff int32
	var fg, fh, cv, fi, bb, fj, cw, ar, fk, fl, fm, ae, af, fn, cx, fo int32
	var fp, fq, fr, fs, ft, fu, fv, as, fw, fx, fy, fz, fA, fB, fC, fD int32
	var cy, cz, fE, fF, cA, fG, fH, fI, fJ, fK, fL, cB, fM, fN, fO, fP int32
	var fQ, cC, cD, fR, cE, bc, fS, fT, fU, fV, fW, fX, fY, fZ, cF, f0 int32
	var bd, be, cG, cH, bf, cI, cJ, bg, cK, bh, bi, f1, f2, bj, f3, cL int32
	var O, at, cM, bk, f4, bl, cN, f5, cO, cP, f6, I, f7, cQ, cR, f8 int32
	var f9, ga, gb, gc, gd, ge, cS, gf, cT, bm, d, J, gg, au, gh, gi int32
	var gj, s, gk, P, cU, gl, gm, av, bn, gn, gp, gq, gr, gs, gt, k int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, cV, aw, X, cW int32
	var bo, bp, ax, ay, az, aA, aB, ag, gG, gH, gI, gJ, gK, gL, gM, ah int32
	var gN, gO, Y, aC, p, gP, cX, bq, gQ, gR, gS, gT, gU, br, gV, gW int32
	var gX, l, cY, Q, gY, gZ, g0, g1, g2, g3, g4, bs, g5, aD, g6, cZ int32
	var c0, aE, c1, g7, c2, g8, g9, c3, c4, c5, aF, bt, ha, c6, hb, hc int32
	var aG, hd, bu, c7, he, c8, hf, c9, da, hg, hh, bv, hi, db, hj, hk int32
	var dc, dd, de, df, hl, hm, hn, ho, hp, hq, bw, hr, hs, ht, dg, hu int32
	var dh, hv, aH, di, hw, hx, hy, dj, bx, aI, G, hz, hA, dk, R, S int32
	var T, U, by, bz, t, bA, aJ, hB, hC, hD, hE, bB, hF, dl, hG, hH int32
	var Z, aK, aa, hI, hJ, aL, ai, hK, hL, dm, hM, aM, hN, dn, hO, hP int32
	var do, dp, aj, dq, bC, hQ, aN, hR, dr, hS, aO, aP, bD, hT, hU, hV int32
	var ds, bE, bF, bG, hW, hX, hY, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var hZ, dt, du, h0, dv, h1, h2, aQ, h3, bQ, h4, h5, dw, dx, bR, dy int32
	var dz, dA, dB, dC, dD, dE, dF, h6, h7, h8, h9, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, ia, ib, ic, id, ie, ig, n, ih, ii, ij int32
	var dG, ik, bS, il, q, r, im, dH, in, io, ip, iq, ir, is, it, iu int32
	var dI, iv, bT, bU, dJ, dK, bV, dL, dM, bW, dN, bX, bY, iw, ix, bZ int32
	var iy, dO, K, a2, dP, b0, iz, b1, dQ, iA, dR, dS, iB, L, iC, dT int32
	var dU, iD, iE, iF, iG, iH, iI, iJ, dV, iK, a3, iL, dW, b2, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, a4, iU, iV, iW, iX, iY, iZ, i0, i1, dX int32
	var dY, i2, i3, dZ, i4, i5, i6, i7, i8, i9, d0, ja, jb, jc, jd, je int32
	var d1, jf, a5, jg, a6, jh, d2, ji, b3, b4, jj, b5, b6, b7, b8, b9 int32
	var jk, jl, jm, d3, d4, d5, d6, d7, d8, d9, ea, eb, jn, jo, ca, jp int32
	var jq, jr, u, v, w, x, y, z, A, B, C, D, js, jt, ju, jv int32
	var jw, jx, H, jy, jz, jA int32
	var cb int64
	e = 0
	ec = m.G1
	if ec == 2 {
		goto z
	}
	f = l0
	V = l1
	g = l2
	h = l3
	j = l4
	cc = e
	cd = e
	ce = e
	cf = e
A:
	eq = m.G1
	if eq == 2 {
		goto B
	}
	o = e
C:
	ex = m.G1
	if ex == 0 {
		goto D
	}
	cj = e
	a7 = cc
	ak = cd
	ab = ce
	c = cf
E:
	eB = m.G1
	if eB == 0 {
		goto F
	}
	ad = a7
	i = ak
G:
	eO = m.G1
	if eO == 0 {
		goto H
	}
	ap = ab
I:
	eP = m.G1
	cq = 0
	if base.B2i32(eP == cq)|base.B2i32(o == cq) != 0 {
		goto J
	}
	bb = ad
K:
	fj = m.G1
	if fj == 0 {
		bm = V
		d = bb
		J = ap
		goto L
	}
	cw = bb
	ar = ap
M:
	fk = m.G1
	if fk == 0 {
		goto N
	}
	ae = V
	af = cw
O:
	fn = m.G1
	if ae != 0 {
		goto P
	}
	cx = 1
Q:
	if cx != 0 {
		goto R
	}
	bc = af
S:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(o == 2) != 0 {
		goto T
	}
	cT = ar
U:
	bm = ae
	d = bc
	J = cT
L:
	gg = m.G1
	if gg == 0 {
		goto V
	}
	au = bm
W:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
Y:
	gj = m.G1
	if gj != 0 {
		goto Z
	}
	s = base.B2i32(g != 3281)
aa:
	gk = m.G1
	if gk == 0 {
		goto ab
	}
	av = s
	bn = J
ac:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(o == 4) != 0 {
		goto ad
	}
	bS = bn
ae:
	il = m.G1
	if il == 0 {
		goto af
	}
ag:
	q = av
	r = bS
c:
	im = m.G1
	if j != 0 {
		goto ah
	}
	dH = 1
ai:
	if dH == 0 {
		b3 = f
		b4 = d
		goto l
	}
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(o == 5) != 0 {
		goto aj
	}
	a3 = f
ak:
	iL = m.G1
	if iL == 0 {
		goto al
	}
	b2 = a3
am:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(o == 6) != 0 {
		goto an
	}
	a5 = d
ao:
	jg = m.G1
	if jg == 0 {
		goto ap
	}
	a6 = b2
aq:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(o == 7) != 0 {
		goto ar
	}
as:
	b3 = a6
	b4 = a5
l:
	jj = m.G1
	if jj == 0 {
		goto at
	}
	b5 = b3
	b6 = q
	b7 = b4
	b8 = i
	b9 = r
au:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(o == 8) != 0 {
		goto av
	}
aw:
	jm = m.G1
	if jm == 0 {
		goto ax
	}
	d3 = b5
	d4 = b6
	d5 = g
	d6 = h
	d7 = j
	d8 = b7
	d9 = b8
	ea = b9
	eb = c
ay:
	jn = m.G1
	if jn == 0 {
		goto az
	}
	ca = d3
aA:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(o == 9) != 0 {
		goto aB
	}
aC:
	jr = m.G1
	if jr == 0 {
		goto aD
	}
	m.StepsLeft = b
	return
z:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 36
	eg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+12))
	el = *(*int32)(unsafe.Add(a, uint32(E)+16))
	em = *(*int32)(unsafe.Add(a, uint32(E)+20))
	en = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+32))
	f = eh
	V = ei
	g = ej
	h = ek
	j = el
	cc = em
	cd = ep
	ce = eo
	cf = en
	goto A
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = D
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = A
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 36
	m.StepsLeft = b
	return
B:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	o = ew
	goto C
D:
	ey = m.G0
	cg = ey - 16
	m.G0 = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	eA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ci = ez + eA<<2
	cj = base.B2i32(uint32(ci) <= uint32(ch))
	a7 = ch
	ak = 0
	ab = ci
	c = cg
	goto E
F:
	if cj != 0 {
		ba = ak
		goto m
	}
	al = a7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+16)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eC&128 == 0 {
		goto aF
	}
	ck = al + 28
	if uint32(ck) < uint32(ab) {
		al = ck
		goto aE
	}
	ba = ak
m:
	ad = base.B2i32(j == 0)
	i = ba
	goto G
aF:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eD&2 == 0 {
		goto aG
	}
	cn = am
aH:
	N = 0
	ac = *(*int32)(unsafe.Add(a, uint32(cn-8)))
	if ac == N {
		F = N
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	switch int32(uint32(eI)>>12)&31 - 1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		F = N
	case 5:
		goto aK
	}
b:
	W = F
g:
	if W == 0 {
		b5 = f
		b6 = V
		b7 = al
		b8 = W
		b9 = ab
		goto au
	}
	ba = W
	goto m
aG:
	a8 = am
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(a8-8)))
	if an == 0 {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	switch int32(uint32(eE)>>12)&31 - 1 {
	case 0:
		F = an
		goto b
	default:
	case 5:
		goto aM
	}
h:
	eG = *(*int32)(unsafe.Add(a, uint32(a8-4)))
	a9 = eG & -4
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if eH&2 == 0 {
		a8 = a9
		goto aL
	}
	cn = a9
	goto aH
aM:
	cl = *(*int32)(unsafe.Add(a, uint32(an+8)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if eF&15 != 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	if cm != 0 {
		F = cm
		goto b
	}
	goto h
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if ao == 0 {
		F = N
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch int32(uint32(eL)>>12)&31 - 1 {
	case 0:
		goto aN
	default:
		F = N
		goto b
	case 5:
		goto aO
	}
aI:
	W = ac
	goto g
aK:
	co = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if eJ&15 != 0 {
		F = N
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(co+12)))
	W = eK
	goto g
aN:
	F = ao
	goto b
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if eM&15 != 0 {
		F = N
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	W = eN
	goto g
H:
	if ad != 0 {
		cw = ad
		ar = ab
		goto M
	}
	ap = 1
	goto I
J:
	eQ = m.G1
	if eQ == 2 {
		goto aP
	}
	aq = V
aQ:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto aR
	}
	cr = 0
aS:
	if base.B2i32(eX == 0)|base.B2i32(cr == 0) != 0 {
		goto aT
	}
	ct = aq
aU:
	e7 = m.G1
	if e7 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fi = m.G1
	if fi == 1 {
		u = f
		v = V
		w = g
		x = h
		y = j
		z = ad
		A = i
		B = ap
		C = c
		D = 0
		goto a
	}
	bb = cv
	goto K
aP:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	aq = eW
	goto aQ
aW:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + cu
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aq
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + cu
	cv = 0
	goto n
aR:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cr = e4
	goto aS
aT:
	cs = 1
	m.StepsLeft = b - 1
	e5 = Fn3327(m, aq, cs, 10)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == cs {
		goto aW
	}
	ct = e5
	goto aU
aV:
	cv = ct
	goto n
N:
	fl = *(*int32)(unsafe.Add(a, uint32(i+8)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ae = base.B2i32(fm&32 == 0)
	af = fl
	goto O
P:
	cx = fn
	goto Q
R:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(o == 1) != 0 {
		goto aX
	}
	cE = af
aY:
	bc = cE
	goto S
aX:
	fp = m.G1
	if fp == 2 {
		goto aZ
	}
	as = af
a0:
	fw = m.G1
	fx = m.G1
	if fx == 2 {
		goto a1
	}
	cy = 0
a2:
	if base.B2i32(fw == 0)|base.B2i32(cy == 0) != 0 {
		goto a3
	}
	cA = as
a4:
	fG = m.G1
	if fG == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = 1
	fR = m.G1
	if fR == cD {
		u = f
		v = ae
		w = g
		x = h
		y = j
		z = af
		A = i
		B = ar
		C = c
		D = cD
		goto a
	}
	cE = cC
	goto aY
aZ:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	as = fv
	goto a0
a6:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cB
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = as
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + cB
	cC = 0
	goto o
a1:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	cy = fD
	goto a2
a3:
	cz = 1
	m.StepsLeft = b - 1
	fE = Fn3327(m, as, cz, 10)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cz {
		goto a6
	}
	cA = fE
	goto a4
a5:
	cC = cA
	goto o
T:
	fT = m.G1
	if fT == 2 {
		goto a7
	}
	cF = 0
a8:
	f0 = m.G1
	if f0 == 0 {
		goto a9
	}
ba:
	f7 = m.G1
	cQ = 0
	if base.B2i32(f7 == cQ)|base.B2i32(cF == cQ) != 0 {
		goto bb
	}
bc:
	f9 = m.G1
	if f9 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gf = m.G1
	if gf == 1 {
		u = f
		v = ae
		w = g
		x = h
		y = j
		z = bc
		A = i
		B = ar
		C = c
		D = 2
		goto a
	}
	cT = cS
	goto U
be:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = cR
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	cS = 0
	goto p
a7:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cF = fZ
	goto a8
a9:
	bd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	cG = *(*int32)(unsafe.Add(a, uint32(be)))
	cH = cG & 128
	if cH != 0 {
		goto bf
	}
	bg = be
	cK = cG
bg:
	if cK&2 == 0 {
		goto bh
	}
	cL = bg
bi:
	O = 1
	at = *(*int32)(unsafe.Add(a, uint32(cL-8)))
	if at == 0 {
		I = O
		goto d
	}
	if at&3 != 0 {
		I = O
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(at)))
	if cM&31 != 26 {
		I = O
		goto d
	}
	switch int32(uint32(cM)>>12)&31 - 1 {
	case 0:
		goto i
	case 1:
		goto bj
	default:
		I = O
	}
d:
	cS = I
	goto p
bf:
	bf = bd + 44
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bf)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ&128 != 0 {
		bf = bf + 28
		goto bk
	}
	bg = cI
	cK = cJ
	goto bg
i:
	if cH != 0 {
		goto bl
	}
	cO = be
bm:
	m.StepsLeft = b - 1
	cP = Fn8498(m, cO)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto ba
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cP+16))))
	I = f6 & 7
	goto d
bh:
	bh = bg
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	if bi == 0 {
		goto q
	}
	if bi&3 != 0 {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if f1&127007 == 4122 {
		goto i
	}
q:
	f2 = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	bj = f2 & -4
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if f3&2 == 0 {
		bh = bj
		goto bn
	}
	cL = bj
	goto bi
bj:
	bk = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if bk == 0 {
		I = O
		goto d
	}
	if bk&3 != 0 {
		I = O
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if f4&127007 != 4122 {
		I = O
		goto d
	}
	goto i
bl:
	bl = bd + 44
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bl)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if f5&128 != 0 {
		bl = bl + 28
		goto bo
	}
	cO = cN
	goto bm
bb:
	cR = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16881001, cR)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto be
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if d == 2 {
		d3 = f
		d4 = bm
		d5 = g
		d6 = h
		d7 = j
		d8 = d
		d9 = i
		ea = J
		eb = c
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	au = c + 4
	goto W
X:
	m.StepsLeft = b - 1
	Fn8574(m, d, g, 0, au, J)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		u = f
		v = au
		w = g
		x = h
		y = j
		z = d
		A = i
		B = J
		C = c
		D = 3
		goto a
	}
	goto Y
Z:
	s = au
	goto aa
ab:
	if s != 0 {
		q = s
		r = J
		goto c
	}
	if d == 0 {
		q = s
		r = J
		goto c
	}
	if d&3 != 0 {
		q = s
		r = J
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P&31 != 2 {
		q = s
		r = P
		goto c
	}
	cU = 8194
	if P&cU == cU {
		q = s
		r = P
		goto c
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if gl&16 != 0 {
		q = s
		r = P
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d+68)))
	if gm != 1741 {
		q = s
		r = P
		goto c
	}
	av = d + 90
	bn = P
	goto ac
ad:
	gp = m.G1
	if gp == 2 {
		goto bp
	}
	cV = e
	aw = e
	X = h
	cW = e
	bo = e
	bp = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	ag = d
bq:
	gG = m.G1
	if gG == 2 {
		goto br
	}
	ah = e
bs:
	gN = m.G1
	if gN == 0 {
		goto bt
	}
	aC = cV
	p = cW
bu:
	gP = m.G1
	cX = 0
	if base.B2i32(gP == cX)|base.B2i32(ah == cX) != 0 {
		goto bv
	}
	dh = aC
bw:
	hv = m.G1
	if hv == 0 {
		goto bx
	}
	bx = dh
	aI = bo
	G = bp
by:
	hz = m.G1
	if hz == 0 {
		goto bz
	}
	dk = X
	R = ay
	S = az
	T = aA
	U = aB
bA:
	by = bx
	bz = aw
	t = dk
	bA = aI
	aJ = ax
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = m.G1
	if hB == 0 {
		goto bC
	}
	Z = by
	aK = bz
	aa = bA
bD:
	hI = m.G1
	if hI == 0 {
		goto bE
	}
	aL = aK
	ai = aJ
bF:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(ah == 1) != 0 {
		goto bG
	}
	aM = aL
bH:
	hN = m.G1
	if hN == 0 {
		goto bI
	}
	do = Z
	dp = aM
bJ:
	aj = do
	dq = dp
	bC = ai
bK:
	hQ = m.G1
	if hQ != 0 {
		goto bL
	}
	aN = base.B2i32(aj != 24)
bM:
	hR = m.G1
	if hR == 0 {
		goto bN
	}
	aO = aN
	aP = aa
	bD = bC
bO:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ah == 2) != 0 {
		goto bP
	}
	ds = aP
bQ:
	bE = aO
	bF = ds
	bG = bD
bR:
	hW = m.G1
	if hW == 0 {
		goto bS
	}
	bH = aj
	bI = bE
	bJ = t
	bK = bF
	bL = bG
	bM = R
	bN = S
	bO = T
	bP = U
r:
	hZ = m.G1
	if hZ == 0 {
		goto bT
	}
	bR = bH
	dy = bI
	dz = bJ
	dA = bK
	dB = bL
	dC = bM
	dD = bN
	dE = bO
	dF = bP
bU:
	h6 = m.G1
	if h6 == 0 {
		goto bV
	}
bW:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ah == 3) != 0 {
		goto bX
	}
bY:
	h9 = m.G1
	if h9 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ik = m.G1
	if ik == 1 {
		u = f
		v = av
		w = g
		x = h
		y = j
		z = d
		A = i
		B = bn
		C = c
		D = 4
		goto a
	}
	bS = dG
	goto ae
bp:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 48
	gt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(k)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(k)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(k)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cV = gF
	aw = gw
	X = gE
	cW = gv
	bo = gx
	bp = gy
	ax = gz
	ay = gA
	az = gB
	aA = gC
	aB = gD
	ag = gu
	goto bq
f:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = a1
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = a0
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 48
	dG = 0
	goto s
br:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	ah = gM
	goto bs
bt:
	gO = m.G0
	Y = gO - 48
	m.G0 = Y
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = cb
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = cb
	aC = Y + 16
	p = Y
	goto bu
bv:
	bq = 0
	gQ = m.G1
	if gQ == 2 {
		goto b0
	}
	l = aC
	cY = bq
	Q = bq
b1:
	gY = m.G1
	if gY == 2 {
		goto b2
	}
	bs = bq
b3:
	g5 = m.G1
	if g5 != 0 {
		goto b4
	}
	aD = base.B2i32(134217728 <= uint32(Q))
b5:
	g6 = m.G1
	if g6 == 0 {
		goto b6
	}
	aF = aD
	bt = Q
b7:
	ha = m.G1
	c6 = 0
	if base.B2i32(ha == c6)|base.B2i32(bs == c6) != 0 {
		goto b8
	}
	aG = bt
b9:
	hd = m.G1
	if hd == 0 {
		goto ca
	}
	c9 = aF
	da = aG
cb:
	hg = m.G1
	if hg == 0 {
		goto cc
	}
	bv = l
cd:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(bs == 1) != 0 {
		goto ce
	}
cf:
	hk = m.G1
	if hk == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hu = m.G1
	if hu == 1 {
		aR = aC
		aS = aw
		aT = X
		aU = bo
		aV = bp
		aW = ax
		aX = ay
		aY = az
		aZ = aA
		a0 = aB
		a1 = 0
		goto f
	}
	dh = dg
	goto bw
b0:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 12
	gU = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(br)))
	gW = *(*int32)(unsafe.Add(a, uint32(br)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	l = gV
	cY = gW
	Q = gX
	goto b1
u:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = df
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dc
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = dd
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	dg = 0
	goto t
b2:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	bs = g4
	goto b3
b4:
	aD = cY
	goto b5
b6:
	if aD != 0 {
		c9 = aD
		da = Q
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 18073952
	cZ = 32 - base.I32_clz(Q)
	c0 = 2
	if uint32(c0) < uint32(cZ) {
		goto ch
	}
	aE = c0
ci:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aE)
	c1 = aE << 3
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+uint32(_consts[83]))))
	*(*uint16)(unsafe.Add(a, uint32(l+1))) = uint16(g7)
	c2 = int32(8) << (uint(aE) % 32)
	g8 = base.B2i32(uint32(Q) < 16)
	if uint32(Q) < 16 {
		goto cj
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[84])))
	c3 = g9 << 2
	c4 = c3
	c5 = int32(int64(c2) + int64(c3))
ck:
	aF = c5
	bt = c4
	goto b7
ch:
	aE = cZ
	goto ci
cj:
	c4 = g8
	c5 = c2
	goto ck
b8:
	m.StepsLeft = b - 1
	hb = Fn4485(m, aF)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		dc = l
		dd = aF
		de = bt
		df = 0
		goto u
	}
	aG = hb
	goto b9
ca:
	*(*int64)(unsafe.Add(a, uint32(l+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(bu) < 5 {
		goto j
	}
	c7 = int32(int64(int32(8)<<(uint(bu)%32)) + int64(aG))
	if c7 == 0 {
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(bu<<3)+uint32(_consts[84])))
	c8 = he << 2
	if c8 == 0 {
		goto j
	}
	base.MemoryFill(m, c7, int32(0), c8)
j:
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(hf)
	dg = l
	goto t
cc:
	hh = *(*int32)(unsafe.Add(a, _consts[31]))
	bv = hh
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn3887(m, bv, 16861563, 0)
	a = m.M
	b = m.StepsLeft
	db = 1
	hj = m.G1
	if hj == db {
		dc = bv
		dd = c9
		de = da
		df = db
		goto u
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	aH = *(*int32)(unsafe.Add(a, uint32(X+4)))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(aH+86))))
	if di&128 == 0 {
		goto cl
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aH+80)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+32)))
	dj = hy
cm:
	bx = di
	aI = base.B2i32(dj == 0)
	G = aH
	goto by
cl:
	hw = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	dj = int32(uint32(hw)>>13) & 127
	goto cm
bz:
	if aI != 0 {
		bH = bx
		bI = aw
		bJ = X
		bK = aI
		bL = ax
		bM = ay
		bN = az
		bO = aA
		bP = aB
		goto r
	}
	hA = *(*int32)(unsafe.Add(a, uint32(X)))
	dk = 0
	R = hA & 2097152
	S = G + 88
	T = G + 86
	U = G + 80
	goto bA
bC:
	if by&128 == 0 {
		goto cn
	}
	hD = *(*int32)(unsafe.Add(a, uint32(U)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+24)))
	bB = hE
co:
	hF = base.B2i32(uint32(bB) <= uint32(t))
	if uint32(bB) <= uint32(t) {
		bH = hF
		bI = bz
		bJ = t
		bK = bA
		bL = aJ
		bM = R
		bN = S
		bO = T
		bP = U
		goto r
	}
	dl = t << 2
	hG = *(*int32)(unsafe.Add(a, uint32(G)))
	hH = *(*int32)(unsafe.Add(a, uint32(dl+hG)))
	Z = hH
	aK = base.B2i32(R == 0)
	aa = dl
	goto bD
cn:
	hC = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = hC & 8191
	goto co
bE:
	if aK != 0 {
		aj = Z
		dq = aK
		bC = aJ
		goto bK
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[65]))
	aL = hJ
	ai = p + 44
	goto bF
bG:
	m.StepsLeft = b - 1
	hL = Fn7354(m, aL, Z, ai)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hM = m.G1
	if hM == dm {
		aR = Z
		aS = aL
		aT = t
		aU = aa
		aV = G
		aW = ai
		aX = R
		aY = S
		aZ = T
		a0 = U
		a1 = dm
		goto f
	}
	aM = hL
	goto bH
bI:
	dn = base.B2i32(aM == 0)
	if aM == 0 {
		bR = Z
		dy = dn
		dz = t
		dA = aa
		dB = ai
		dC = R
		dD = S
		dE = T
		dF = U
		goto bU
	}
	hO = *(*int32)(unsafe.Add(a, uint32(p)+44))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	do = hP
	dp = dn
	goto bJ
bL:
	aN = dq
	goto bM
bN:
	if aN != 0 {
		bE = aN
		bF = aa
		bG = bC
		goto bR
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	hS = *(*int32)(unsafe.Add(a, uint32(dr+aa+4)))
	aO = p + 16
	aP = hS
	bD = dr
	goto bO
bP:
	m.StepsLeft = b - 1
	hU = Fn7390(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		aR = aj
		aS = aO
		aT = t
		aU = aP
		aV = G
		aW = bD
		aX = R
		aY = S
		aZ = T
		a0 = U
		a1 = 2
		goto f
	}
	ds = hU
	goto bQ
bS:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[69]))))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	by = hY
	bz = bE
	t = hX + t
	bA = bF
	aJ = bG
	goto bB
bT:
	dt = *(*int32)(unsafe.Add(a, uint32(p)+28))
	du = 2
	h0 = *(*int32)(unsafe.Add(a, _consts[85]))
	if ag == h0 {
		aQ = du
		goto v
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ag+88))))
	if dv == 0 {
		aQ = du
		goto v
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+dv<<2-4)))
	aQ = h2
v:
	if aQ != 2 {
		goto cp
	}
	bQ = dt
cq:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	h5 = *(*int32)(unsafe.Add(a, uint32(p+36)))
	if !(5 <= uint32(h4)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, h5)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + 48
	dw = 255
	if uint32(dw) <= uint32(bQ) {
		goto cr
	}
	dx = bQ
cs:
	dG = dx
	goto s
cp:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+90))))
	bQ = dt + h3
	goto cq
cr:
	dx = dw
	goto cs
bV:
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn3907(m, 16834531, p)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		aR = bR
		aS = dy
		aT = dz
		aU = dA
		aV = G
		aW = dB
		aX = dC
		aY = dD
		aZ = dE
		a0 = dF
		a1 = 3
		goto f
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bS)
	goto ag
ah:
	dH = im
	goto ai
aj:
	io = m.G1
	if io == 2 {
		goto ct
	}
	dI = 0
cu:
	iv = m.G1
	if iv == 0 {
		goto cv
	}
cw:
	iC = m.G1
	dT = 0
	if base.B2i32(iC == dT)|base.B2i32(dI == dT) != 0 {
		goto cx
	}
cy:
	iE = m.G1
	if iE == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iK = m.G1
	if iK == 1 {
		u = f
		v = q
		w = g
		x = h
		y = j
		z = d
		A = i
		B = r
		C = c
		D = 5
		goto a
	}
	a3 = dV
	goto ak
cA:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = dU
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	dV = 0
	goto w
ct:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	dI = iu
	goto cu
cv:
	bT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	dK = dJ & 128
	if dK != 0 {
		goto cB
	}
	bW = bU
	dN = dJ
cC:
	if dN&2 == 0 {
		goto cD
	}
	dO = bW
cE:
	K = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(dO-8)))
	if a2 == K {
		L = K
		goto e
	}
	if a2&3 != 0 {
		L = K
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dP&31 != 26 {
		L = K
		goto e
	}
	switch int32(uint32(dP)>>12)&31 - 1 {
	case 0:
		goto k
	case 1:
		goto cF
	default:
		L = K
	}
e:
	dV = L
	goto w
cB:
	bV = bT + 44
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bV)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM&128 != 0 {
		bV = bV + 28
		goto cG
	}
	bW = dL
	dN = dM
	goto cC
k:
	if dK != 0 {
		goto cH
	}
	dR = bU
cI:
	m.StepsLeft = b - 1
	dS = Fn8498(m, dR)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto cw
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(dS+16))))
	L = int32(uint32(iB)>>3) & 1
	goto e
cD:
	bX = bW
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX-8)))
	if bY == 0 {
		goto x
	}
	if bY&3 != 0 {
		goto x
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bY)))
	if iw&127007 == 4122 {
		goto k
	}
x:
	ix = *(*int32)(unsafe.Add(a, uint32(bX-4)))
	bZ = ix & -4
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if iy&2 == 0 {
		bX = bZ
		goto cJ
	}
	dO = bZ
	goto cE
cF:
	b0 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if b0 == 0 {
		L = K
		goto e
	}
	if b0&3 != 0 {
		L = K
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if iz&127007 != 4122 {
		L = K
		goto e
	}
	goto k
cH:
	b1 = bT + 44
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if iA&128 != 0 {
		b1 = b1 + 28
		goto cK
	}
	dR = dQ
	goto cI
cx:
	dU = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16881001, dU)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto cA
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dW = base.B2i32(a3 == 0)
	if a3 == 0 {
		b3 = dW
		b4 = d
		goto l
	}
	b2 = dW
	goto am
an:
	iN = m.G1
	if iN == 2 {
		goto cL
	}
	a4 = d
cM:
	iU = m.G1
	iV = m.G1
	if iV == 2 {
		goto cN
	}
	dX = 0
cO:
	if base.B2i32(iU == 0)|base.B2i32(dX == 0) != 0 {
		goto cP
	}
	dZ = a4
cQ:
	i4 = m.G1
	if i4 == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jf = m.G1
	if jf == 1 {
		u = b2
		v = q
		w = g
		x = h
		y = j
		z = d
		A = i
		B = r
		C = c
		D = 6
		goto a
	}
	a5 = d1
	goto ao
cL:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	a4 = iT
	goto cM
cS:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	d0 = 4
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + d0
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = a4
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + d0
	d1 = 0
	goto y
cN:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	dX = i1
	goto cO
cP:
	dY = 1
	m.StepsLeft = b - 1
	i2 = Fn3327(m, a4, dY, 10)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == dY {
		goto cS
	}
	dZ = i2
	goto cQ
cR:
	d1 = dZ
	goto y
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	a6 = c + 4
	goto aq
ar:
	d2 = 1
	m.StepsLeft = b - 1
	Fn8574(m, a5, g, 0, a6, d2)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == d2 {
		u = a6
		v = q
		w = g
		x = h
		y = j
		z = a5
		A = i
		B = r
		C = c
		D = 7
		goto a
	}
	goto as
at:
	m.G0 = c + 16
	m.StepsLeft = b
	return
av:
	m.StepsLeft = b - 1
	Fn3907(m, 16881001, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		u = b5
		v = b6
		w = g
		x = h
		y = j
		z = b7
		A = b8
		B = b9
		C = c
		D = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jo = *(*int32)(unsafe.Add(a, _consts[74]))
	ca = jo
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3887(m, ca, 16890522, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		u = ca
		v = d4
		w = d5
		x = d6
		y = d7
		z = d8
		A = d9
		B = ea
		C = eb
		D = 9
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fl, fm, fn, fo, fp, i, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, c, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, fG, fH, fI, fJ, fK, fL, fM, r, fN int32
	var dp, dq, dr, d, j, l, n, o, e, f, t, aI, aJ, g, u, v int32
	var h, w, fO, ds, W, ax, fP, dt, aK, du, dv, dw, dx, aL, aM, fQ int32
	var dy, fR, fS, bU, fT, aN, dz, aO, fU, aP, dA, dB, dC, bV, dD, dE int32
	var fV, dF, bW, bX, dG, dH, dI, bY, aQ, s, x, X, q, y, fW, aR int32
	var aS, fX, bZ, fY, fZ, f0, f1, f2, aj, f3, f4, f5, f6, f7, f8, f9 int32
	var ay, az, aq, A, b0, dJ, b1, ga, gb, gc, gd, ge, gf, gg, aA, gh int32
	var gi, gj, aT, gk, dK, gl, gm, ak, gn, gp, aB, gq, gr, dL, gs, aU int32
	var gt, gu, dM, dN, gv, gw, gx, b2, gy, b3, gz, gA, gB, gC, gD, dO int32
	var dP, gE, aV, aW, aX, aY, aZ, gF, gG, gH, gI, gJ, gK, al, gL, gM int32
	var gN, dQ, dR, gO, dS, gP, gQ, dT, dU, p, ar, gR, aC, a0, dV, b4 int32
	var gS, a1, b5, gT, dW, aD, b6, gU, aE, a2, dX, Y, gV, b7, gW, a3 int32
	var gX, a4, a5, a6, a7, a8, b8, b9, ca, gY, gZ, g0, dY, g1, g2, dZ int32
	var B, a9, ba, Z, g3, bb, g4, as, d0, C, d1, aF, d2, cb, bc, d3 int32
	var am, g5, d4, d5, g6, cc, cd, d6, at, d7, d8, bd, ce, d9, cf, ea int32
	var cg, ch, ci, eb, ec, ed, ee, ef, eg, eh, cj, be, bf, bg, bh, bi int32
	var bj, bk, bl, g7, g8, g9, ck, ha, aa, ab, ac, ad, D, bm, bn, ae int32
	var af, ag, ah, ai, hb, ei, hc, hd, cl, he, au, an, hf, ej, hg, bo int32
	var hh, hi, hj, hk, hl, cm, hm, hn, ho, ao, ek, el, hp, hq, hr, hs int32
	var ht, hu, hv, cn, hw, em, en, hx, hy, co, hz, cp, aG, eo, hA, hB int32
	var hC, bp, hD, ep, cq, hE, eq, hF, hG, hH, cr, hI, hJ, er, hK, bq int32
	var hL, hM, hN, es, hO, et, eu, hP, ev, ew, hQ, hR, hS, hT, hU, hV int32
	var cs, hW, hX, hY, ex, hZ, ey, aH, h0, h1, ez, eA, br, av, h2, ct int32
	var bs, bt, bu, eB, cu, cv, cw, bv, cx, cy, cz, cA, h3, eC, h4, bw int32
	var bx, h5, eD, h6, h7, eE, by, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, h8, eF, eG, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, h9, cY, ia, eH, cZ, c0, ib, c1, ic, id, ie, ig, ih, eI, ii int32
	var ij, ap, aw, ik, il, im, in, io, ip, iq, bz, ir, is, eJ, it, bA int32
	var iu, eK, iv, iw, c2, ix, eL, iy, iz, eM, iA, iB, iC, iD, iE, iF int32
	var iG, iH, c3, c4, iI, iJ, iK, iL, iM, iN, eN, iO, iP, iQ, iR, iS int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, iT, eO, iU, iV, iW, iX, iY, iZ, i0, eP, i1, i2, i3, i4, i5 int32
	var i6, i7, eQ, i8, i9, eR, eS, c5, ja, eT, eU, jb, jc, jd, je, jf int32
	var jg, jh, eV, ji, jj, jk, jl, jm, jn, jo, eW, eX, c6, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, jp, fc, jq, jr, js int32
	var jt, ju, fd, jv, jw, c7, fe, jx, jy, jz, jA, jB, jC, jD, ff, jE int32
	var jF, bS, jG, c8, c9, jH, fg, jI, jJ, jK, jL, jM, jN, jO, jP, fh int32
	var jQ, jR, jS, jT, jU, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, jV, jW, jX, jY, jZ, j0, k, j1, j2, j3 int32
	var fi, fj, fk, bT int64
	z = 0
	fl = m.G1
	if fl == 2 {
		goto p
	}
	c = l0
	da = l1
	db = l2
	dc = l3
	dd = l4
	de = l5
	df = l6
	dg = l7
	dh = z
	di = z
	dj = z
	dk = z
	dl = z
	dm = z
	dn = z
	do = z
q:
	fG = m.G1
	if fG == 2 {
		goto r
	}
	r = z
s:
	fN = m.G1
	if fN == 0 {
		goto t
	}
	dr = dh
	d = dk
u:
	j = da
	l = db
	n = dc
	o = dd
	e = de
	f = df
	t = dg
	aI = dr
	aJ = di
	g = dj
	u = dl
	v = dm
	h = dn
	w = do
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = m.G1
	if fO == 0 {
		goto v
	}
	W = aI
	ax = aJ
w:
	fP = m.G1
	if fP == 0 {
		goto x
	}
	aL = W
	aM = ax
y:
	fQ = m.G1
	dy = 0
	if base.B2i32(fQ == dy)|base.B2i32(r == dy) != 0 {
		goto z
	}
	bU = j
A:
	fT = m.G1
	if fT == 0 {
		by = bU
		cB = l
		cC = n
		cD = o
		cE = e
		cF = t
		cG = aL
		cH = aM
		cI = g
		cJ = u
		cK = v
		cL = h
		cM = w
		goto h
	}
	aN = bU
	dz = aL
	aO = aM
B:
	fU = m.G1
	if fU == 0 {
		goto C
	}
	aQ = aN
	s = t
	x = dz
	X = u
	q = v
	y = w
D:
	fW = m.G1
	if fW == 0 {
		goto E
	}
	aR = aQ
	aS = l
F:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
	dS = n
H:
	gP = m.G1
	if gP == 0 {
		goto I
	}
	dT = aS
J:
	dU = aR
	p = dT
	ar = dS
K:
	gR = m.G1
	if gR == 0 {
		goto L
	}
	dW = dU
	aD = o
	b6 = aO
M:
	gU = m.G1
	if gU == 0 {
		goto N
	}
	a8 = dW
	b8 = ar
	b9 = b6
	ca = h
O:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
	dY = ca
Q:
	g1 = m.G1
	if g1 == 0 {
		goto R
	}
	dZ = a8
S:
	B = dZ
	a9 = b8
	ba = b9
	Z = dY
d:
	g3 = m.G1
	if g3 == 0 {
		goto T
	}
	cj = B
	be = p
	bf = a9
	bg = aD
	bh = s
	bi = x
	bj = ba
	bk = g
	bl = X
U:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(r == 3) != 0 {
		goto V
	}
	ck = cj
W:
	ha = m.G1
	if ha == 0 {
		by = ck
		cB = be
		cC = bf
		cD = bg
		cE = e
		cF = bh
		cG = bi
		cH = bj
		cI = bk
		cJ = bl
		cK = q
		cL = Z
		cM = y
		goto h
	}
	aa = ck
	ab = be
	ac = bf
	ad = bg
	D = bh
	bm = bi
	bn = bj
	ae = bk
	af = bl
	ag = q
	ah = Z
	ai = y
e:
	hb = m.G1
	if hb == 0 {
		goto X
	}
	au = bm
	an = bn
Y:
	hf = m.G1
	if an != 0 {
		goto Z
	}
	ej = 1
aa:
	if ej != 0 {
		goto ab
	}
	aH = e
ac:
	h0 = m.G1
	if h0 == 0 {
		goto ad
	}
	ct = aa
	bs = ab
	bt = ac
	bu = ad
	eB = aH
	cu = D
	cv = au
	cw = an
	bv = ae
	cx = af
	cy = ag
	cz = ah
	cA = ai
ae:
	h3 = m.G1
	if h3 == 0 {
		goto af
	}
	bw = ct
	bx = eB
ag:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(r == 5) != 0 {
		goto ah
	}
	eE = bw
ai:
	by = eE
	cB = bs
	cC = bt
	cD = bu
	cE = bx
	cF = cu
	cG = cv
	cH = cw
	cI = bv
	cJ = cx
	cK = cy
	cL = cz
	cM = cA
h:
	h8 = m.G1
	if h8 == 0 {
		goto aj
	}
	eF = by
	eG = cB
	cN = cC
	cO = cD
	cP = cE
	cQ = cF
	cR = cG
	cS = cH
	cT = cI
	cU = cJ
	cV = cK
	cW = cL
	cX = cM
ak:
	h9 = m.G1
	if h9 == 0 {
		goto al
	}
	cZ = eF
	c0 = eG
am:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(r == 6) != 0 {
		goto an
	}
ao:
	iS = m.G1
	if iS == 0 {
		goto ap
	}
	bB = c
	bC = cZ
	bD = c0
	bE = cN
	bF = cO
	bG = cP
	bH = f
	bI = cQ
	bJ = cR
	bK = cS
	bL = cT
	bM = d
	bN = r
	bO = cU
	bP = cV
	bQ = cW
	bR = cX
i:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(bN == 7) != 0 {
		goto aq
	}
ar:
	jo = m.G1
	if jo == 0 {
		goto as
	}
	eW = bB
	eX = bC
	c6 = bD
	eY = bE
	eZ = bF
	e0 = bG
	e1 = bH
	e2 = bI
	e3 = bJ
	e4 = bK
	e5 = bL
	e6 = bM
	e7 = bN
	e8 = bO
	e9 = bP
	fa = bQ
	fb = bR
at:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(e7 == 8) != 0 {
		goto au
	}
av:
	jU = m.G1
	if jU == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + -64
	fp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(i)))
	fr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(i)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(i)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(i)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+60))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = fq
	da = fF
	db = fr
	dc = fs
	dd = ft
	de = fv
	df = fw
	dg = fx
	dh = fy
	di = fz
	dj = fu
	dk = fA
	dl = fB
	dm = fC
	dn = fD
	do = fE
	goto q
a:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = V
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = U
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - -64
	m.StepsLeft = b
	return 0
r:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	r = fM
	goto s
t:
	dp = m.G0
	dq = dp - 16
	m.G0 = dq
	dr = dp
	d = dq
	goto u
v:
	ds = j & 3
	W = ds
	ax = ds - 1
	goto w
x:
	switch ax {
	case 0:
		aN = j
		dz = W
		aO = ax
		goto B
	default:
	case 2:
		ct = j
		bs = l
		bt = n
		bu = o
		eB = e
		cu = t
		cv = W
		cw = ax
		bv = g
		cx = u
		cy = v
		cz = h
		cA = w
		goto ae
	}
	dt = base.B2i32(j&255 == 14)
	if dt == 0 {
		goto ax
	}
	dw = W
	dx = dt
ay:
	aL = dw
	aM = dx
	goto y
ax:
	aK = base.B2i32(j == 0)
	if j == 0 {
		aa = j
		ab = l
		ac = n
		ad = o
		D = t
		bm = W
		bn = aK
		ae = g
		af = u
		ag = v
		ah = h
		ai = w
		goto e
	}
	if W != 0 {
		aa = j
		ab = l
		ac = n
		ad = o
		D = t
		bm = W
		bn = aK
		ae = g
		af = u
		ag = v
		ah = h
		ai = w
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	dv = base.B2i32(du&31 != 20)
	if du&31 != 20 {
		aa = j
		ab = l
		ac = n
		ad = o
		D = t
		bm = dv
		bn = aK
		ae = g
		af = u
		ag = v
		ah = h
		ai = w
		goto e
	}
	dw = dv
	dx = aK
	goto ay
z:
	m.StepsLeft = b - 1
	fR = Fn8734(m, c, j, l, n, o, g)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		E = c
		F = j
		G = l
		H = n
		I = o
		J = e
		K = f
		L = t
		N = aL
		O = aM
		P = g
		Q = d
		R = u
		S = v
		T = h
		U = w
		V = 0
		goto a
	}
	bU = fR
	goto A
C:
	aP = aN & -4
	dA = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	dB = 8
	dC = *(*int32)(unsafe.Add(a, uint32(aP+dB)))
	bV = *(*int32)(unsafe.Add(a, uint32(c+dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	if o != 0 {
		goto az
	}
	dE = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dE
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if fV&2 == 0 {
		goto aB
	}
aC:
	aQ = base.B2i32(l < 129)
	s = bV
	x = dD
	X = aP
	q = dC
	y = dA
	goto D
az:
	dE = 64
	goto aA
aB:
	dF = c + 104
	m.StepsLeft = b - 1
	Fn7981(m, dF)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(dF)))
	bX = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if uint32(bW) < uint32(bX) {
		goto aD
	}
	dG = (bW-bX)>>2 + 1
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(c+108)))
	dI = int32(uint32(dH) >> 2)
	if dI == 0 {
		goto aF
	}
	if uint32(dH) < 8196 {
		goto aG
	}
	bY = base.B2i32(uint32(dI-2048) < uint32(dG))
j:
	if bY != 0 {
		eF = aN
		eG = l
		cN = n
		cO = o
		cP = e
		cQ = bV
		cR = dD
		cS = aO
		cT = g
		cU = aP
		cV = dC
		cW = h
		cX = dA
		goto ak
	}
	goto aC
aD:
	dG = (bX - bW) >> 2
	goto aE
aF:
	bY = 0
	goto j
aG:
	bY = 1
	goto j
E:
	if aQ != 0 {
		dU = aQ
		p = l
		ar = n
		goto K
	}
	aR = d + 8
	aS = d + 12
	goto F
G:
	bZ = 0
	fY = m.G1
	if fY == 2 {
		goto aH
	}
	ay = d
	az = n
	aq = aR
	A = aS
	b0 = o
	dJ = bZ
	b1 = bZ
aI:
	ga = m.G1
	if ga == 2 {
		goto aJ
	}
	aA = bZ
aK:
	gh = m.G1
	if gh == 0 {
		goto aL
	}
	aT = dJ
aM:
	gk = m.G1
	dK = 0
	if base.B2i32(gk == dK)|base.B2i32(aA == dK) != 0 {
		goto aN
	}
	ak = aT
aO:
	gn = m.G1
	if gn == 0 {
		goto aP
	}
	aB = b1
aQ:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aA == 1) != 0 {
		goto aR
	}
	aU = az
aS:
	gt = m.G1
	gu = m.G1
	if gu != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ak
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	dM = base.B2i32(b0 == 0)
aU:
	if dM != 0 {
		goto aV
	}
	dN = 1
aW:
	if dN != 0 {
		goto aX
	}
	b3 = A
aY:
	gz = m.G1
	if gz == 0 {
		goto aZ
	}
a0:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(aA == 3) != 0 {
		goto a1
	}
	dO = b3
a2:
	dP = dO
a3:
	gE = m.G1
	if gE == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dR = 1
	gO = m.G1
	if gO == dR {
		E = c
		F = aR
		G = aS
		H = n
		I = o
		J = e
		K = f
		L = s
		N = x
		O = aO
		P = g
		Q = d
		R = X
		S = q
		T = h
		U = y
		V = dR
		goto a
	}
	dS = dQ
	goto H
aH:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 28
	f2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ay = f3
	az = f9
	aq = f4
	A = f5
	b0 = f6
	dJ = f7
	b1 = f8
	goto aI
b:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = aZ
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ay
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = aY
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 28
	dQ = 0
	goto k
aJ:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	aA = gg
	goto aK
aL:
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi | 1
	gj = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = gj
	goto aM
aN:
	m.StepsLeft = b - 1
	gl = Fn2964(m, aT)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		aV = az
		aW = A
		aX = aT
		aY = b1
		aZ = 0
		goto b
	}
	ak = gl
	goto aO
aP:
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = gp
	goto aQ
aR:
	m.StepsLeft = b - 1
	gr = Fn2974(m, ak, az, aB)
	a = m.M
	b = m.StepsLeft
	dL = 1
	gs = m.G1
	if gs == dL {
		aV = az
		aW = A
		aX = ak
		aY = aB
		aZ = dL
		goto b
	}
	aU = gr
	goto aS
aT:
	dM = aU
	goto aU
aV:
	dN = gt
	goto aW
aX:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(aA == 2) != 0 {
		goto a5
	}
	b2 = A
a6:
	gy = m.G1
	if gy == 0 {
		dP = b2
		goto a3
	}
	b3 = b2
	goto aY
a5:
	m.StepsLeft = b - 1
	gw = Fn2975(m, ak)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		aV = aU
		aW = A
		aX = ak
		aY = aB
		aZ = 2
		goto b
	}
	b2 = gw
	goto a6
aZ:
	gA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = gA | 64
	goto a0
a1:
	m.StepsLeft = b - 1
	gC = Fn4634(m)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		aV = aU
		aW = b3
		aX = ak
		aY = aB
		aZ = 3
		goto b
	}
	dO = gC
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = dP
	dQ = ay
	goto k
I:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dT = gQ
	goto J
L:
	aC = p << 2
	a0 = s + 4
	dV = *(*int32)(unsafe.Add(a, uint32(a0)))
	b4 = base.B2i32(uint32(s) <= uint32(aC+dV+32))
	if uint32(s) <= uint32(aC+dV+32) {
		bB = c
		bC = a0
		bD = p
		bE = ar
		bF = aC
		bG = e
		bH = f
		bI = s
		bJ = x
		bK = b4
		bL = g
		bM = d
		bN = r
		bO = X
		bP = q
		bQ = h
		bR = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = aC + x
	if 1073741824 <= uint32(p) {
		eW = c
		eX = a0
		c6 = p
		eY = ar
		eZ = aC
		e0 = e
		e1 = f
		e2 = s
		e3 = x
		e4 = b4
		e5 = g
		e6 = d
		e7 = r
		e8 = X
		e9 = q
		fa = h
		fb = y
		goto at
	}
	gS = base.B2i32(p == 0)
	if p == 0 {
		b5 = gS
		goto l
	}
	a1 = p << 2
	if a1 == 0 {
		b5 = a1
		goto l
	}
	base.MemoryCopy(m, x, ar, a1)
	b5 = a1
l:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dW = b5
	aD = gT
	b6 = b4
	goto M
N:
	if aD != 0 {
		a5 = ar
		a6 = b6
		a7 = h
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q+4)))
	fi = *(*int64)(unsafe.Add(a, uint32(aE+16)))
	a2 = base.I32_wrap_i64(fi)
	fj = fi & 1
	if fj == 0 {
		goto a7
	}
	dX = aE + 17
a8:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	if Y&24958 != 0 {
		a5 = a2
		a6 = Y
		a7 = h
		goto f
	}
	if base.I32_wrap_i64(fj) == 0 {
		goto a9
	}
	b7 = int32(uint32(a2) >> 24)
ba:
	gW = base.B2i32(b7 != p)
	if b7 != p {
		a5 = gW
		a6 = Y
		a7 = h
		goto f
	}
	a3 = 0
	gX = base.B2i32(p != 1)
	if p != 1 {
		B = aE
		a9 = gX
		ba = Y
		Z = a3
		goto d
	}
	a4 = Y & 128
	if a4 != 0 {
		B = aE
		a9 = a4
		ba = Y
		Z = a3
		goto d
	}
	if f != 0 {
		B = aE
		a9 = a4
		ba = Y
		Z = a3
		goto d
	}
	a5 = a4
	a6 = Y
	a7 = a3
f:
	a8 = base.B2i32(f == 0)
	b8 = a5
	b9 = a6
	ca = a7
	goto O
a7:
	dX = a2
	goto a8
a9:
	gV = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	b7 = gV
	goto ba
P:
	m.StepsLeft = b - 1
	gZ = Fn8733(m, c, q, p, x, aD, g, a8)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		E = c
		F = a8
		G = p
		H = b8
		I = aD
		J = e
		K = f
		L = s
		N = x
		O = b9
		P = g
		Q = d
		R = X
		S = q
		T = ca
		U = y
		V = 2
		goto a
	}
	dY = gZ
	goto Q
R:
	g2 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dZ = g2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = x
	fk = *(*int64)(unsafe.Add(a, uint32(B+16)))
	bb = base.I32_wrap_i64(fk)
	if bb&1 == 0 {
		goto bb
	}
	as = base.I32_wrap_i64(int64(uint64(fk)>>40)) & 255
bc:
	d0 = 8
	C = *(*int32)(unsafe.Add(a, uint32(c+d0)))
	d1 = 28
	aF = C - d1
	d2 = 4
	cb = *(*int32)(unsafe.Add(a, uint32(C+d2)))
	bc = *(*int32)(unsafe.Add(a, uint32(B+d0)))
	d3 = 2
	am = cb + bc<<(uint(d3)%32)
	g5 = *(*int32)(unsafe.Add(a, uint32(B+d2)))
	if uint32(aF) <= uint32(am+g5<<(uint(d3)%32)+d1) {
		bB = c
		bC = B
		bD = bc
		bE = as
		bF = C
		bG = e
		bH = f
		bI = s
		bJ = bb
		bK = aF
		bL = am
		bM = d
		bN = r
		bO = X
		bP = q
		bQ = Z
		bR = y
		goto i
	}
	d4 = X + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(B)))
	cc = bc - as
	if cc <= 0 {
		ch = d4
		ci = bb
		goto m
	}
	cd = cc & 7
	d6 = 0
	if uint32(as-bc) <= 4294967288 {
		goto bd
	}
	ce = d6
be:
	d9 = 2
	cf = cb + (as<<(uint(d9)%32) + ce<<(uint(d9)%32))
	ea = cd
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 2
	cg = ea - 1
	if cg != 0 {
		cf = cf + 4
		ea = cg
		goto bf
	}
	ch = ce
	ci = cg
m:
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	eb = am + 8
	if f != 0 {
		goto bg
	}
	ec = 572653601
bh:
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ed = d5 | 1
	*(*int32)(unsafe.Add(a, uint32(am+4))) = ed
	ee = 8
	*(*int64)(unsafe.Add(a, uint32(C-ee))) = 0
	ef = 12
	*(*int32)(unsafe.Add(a, uint32(C-ef))) = eb
	*(*int32)(unsafe.Add(a, uint32(C-20))) = q
	eg = am + ef
	*(*int32)(unsafe.Add(a, uint32(C-24))) = eg
	*(*int32)(unsafe.Add(a, uint32(aF))) = g6 + Z<<2
	*(*int32)(unsafe.Add(a, uint32(C-16))) = y
	eh = c + ee
	*(*int32)(unsafe.Add(a, uint32(eh))) = aF
	cj = eh
	be = eg
	bf = ed
	bg = C
	bh = ch
	bi = ci
	bj = aF
	bk = am
	bl = d5
	goto U
bb:
	g4 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	as = g4
	goto bc
bd:
	at = cb + as<<2
	d7 = d6
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 8589934594
	*(*int64)(unsafe.Add(a, uint32(at))) = bT
	*(*int64)(unsafe.Add(a, uint32(at+24))) = bT
	*(*int64)(unsafe.Add(a, uint32(at+16))) = bT
	d8 = 8
	*(*int64)(unsafe.Add(a, uint32(at+d8))) = bT
	bd = d7 + d8
	if bd != cc&2147483640 {
		at = at + 32
		d7 = bd
		goto bi
	}
	if cd == 0 {
		ch = bd
		ci = cd
		goto m
	}
	ce = bd
	goto be
bg:
	ec = 572653857
	goto bh
V:
	m.StepsLeft = b - 1
	g8 = Fn8532(m, c)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		E = c
		F = cj
		G = be
		H = bf
		I = bg
		J = e
		K = f
		L = bh
		N = bi
		O = bj
		P = bk
		Q = d
		R = bl
		S = q
		T = Z
		U = y
		V = 3
		goto a
	}
	ck = g8
	goto W
X:
	ei = aa + 20
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if hc&1 == 0 {
		goto bj
	}
	cl = ei
bk:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	au = cl
	an = base.B2i32(he&8 == 0)
	goto Y
bj:
	hd = *(*int32)(unsafe.Add(a, uint32(ei)))
	cl = hd
	goto bk
Z:
	ej = hf
	goto aa
ab:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(r == 4) != 0 {
		goto bl
	}
	ey = e
bm:
	aH = ey
	goto ac
bl:
	bo = 0
	hh = m.G1
	if hh == 2 {
		goto bn
	}
	ao = aa
	ek = bo
	el = bo
bo:
	hp = m.G1
	if hp == 2 {
		goto bp
	}
	cn = bo
bq:
	hw = m.G1
	if hw == 0 {
		goto br
	}
	cp = ek
	aG = el
	eo = bo
bs:
	hA = m.G1
	if hA == 0 {
		goto bt
	}
	bp = cp
bu:
	hD = m.G1
	if bp != 0 {
		goto bv
	}
	ep = 1
bw:
	cq = 0
	hE = m.G1
	if base.B2i32(hE == cq)|base.B2i32(cn == cq) != 0 {
		goto bx
	}
	eq = cq
by:
	if eq != 0 {
		goto bz
	}
bA:
	hG = m.G1
	if hG == 0 {
		goto bB
	}
	cr = aG
bC:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(cn == 1) != 0 {
		goto bD
	}
	bq = ao
bE:
	hL = m.G1
	if hL == 0 {
		goto bF
	}
	et = bp
bG:
	eu = et
bH:
	hP = m.G1
	if hP == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hZ = m.G1
	if hZ == 1 {
		E = c
		F = aa
		G = ab
		H = ac
		I = ad
		J = e
		K = f
		L = D
		N = au
		O = an
		P = ae
		Q = d
		R = af
		S = ag
		T = ah
		U = ai
		V = 4
		goto a
	}
	ey = ex
	goto bm
bn:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(cm)))
	hn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	ao = hm
	ek = ho
	el = hn
	goto bo
o:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = ew
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ao
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = bp
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 12
	ex = 0
	goto n
bp:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cn = hv
	goto bq
br:
	em = ao + 20
	en = 0
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if hx&1 == en {
		goto bJ
	}
	co = em
bK:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	cp = en
	aG = co
	eo = base.B2i32(hz&8 == 0)
	goto bs
bJ:
	hy = *(*int32)(unsafe.Add(a, uint32(em)))
	co = hy
	goto bK
bt:
	if eo != 0 {
		eu = cp
		goto bH
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+2)))
	bp = hC & 64
	goto bu
bv:
	ep = hD
	goto bw
bx:
	eq = ep
	goto by
bz:
	m.StepsLeft = b - 1
	Fn6298(m, ao, aG)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		ev = aG
		ew = 0
		goto o
	}
	goto bA
bB:
	hH = *(*int32)(unsafe.Add(a, _consts[86]))
	cr = hH
	goto bC
bD:
	m.StepsLeft = b - 1
	hJ = Fn8378(m, ao, cr)
	a = m.M
	b = m.StepsLeft
	er = 1
	hK = m.G1
	if hK == er {
		ev = cr
		ew = er
		goto o
	}
	bq = hJ
	goto bE
bF:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if hM&32 != 0 {
		goto bL
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	es = hN
bM:
	hO = *(*int32)(unsafe.Add(a, uint32(es+4)))
	et = hO
	goto bG
bL:
	es = bq + 12
	goto bM
bI:
	ex = eu
	goto n
ad:
	if D != 0 {
		goto bN
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	eA = ez
	br = int32(uint32(ez)>>9) & 1
bO:
	av = au + 4
	switch eA&255 - 1 {
	case 0:
		goto bP
	case 1, 2:
		goto bQ
	default:
	}
	j = av | 1
	l = ab
	n = ac
	o = ad
	e = aH
	f = br
	t = D
	aI = av
	aJ = an
	g = ae
	u = af
	v = ag
	h = ah
	w = ai
	goto c
bN:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	eA = h1
	br = f
	goto bO
bQ:
	h2 = *(*int32)(unsafe.Add(a, uint32(av)))
	j = h2
	l = ab
	n = ac
	o = ad
	e = aH
	f = br
	t = D
	aI = av
	aJ = an
	g = ae
	u = af
	v = ag
	h = ah
	w = ai
	goto c
bP:
	j = av | 3
	l = ab
	n = ac
	o = ad
	e = aH
	f = br
	t = D
	aI = av
	aJ = an
	g = ae
	u = af
	v = ag
	h = ah
	w = ai
	goto c
af:
	eC = ct & -4
	h4 = *(*int32)(unsafe.Add(a, uint32(eC)))
	bw = eC
	bx = h4
	goto ag
ah:
	eD = 0
	m.StepsLeft = b - 1
	h6 = Fn8525(m, c, bw, bx, bs, bt, bu, bv, eD, eD)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		E = c
		F = bw
		G = bs
		H = bt
		I = bu
		J = bx
		K = f
		L = cu
		N = cv
		O = cw
		P = bv
		Q = d
		R = cx
		S = cy
		T = cz
		U = cA
		V = 5
		goto a
	}
	eE = h6
	goto ai
aj:
	m.G0 = d + 16
	m.StepsLeft = b
	return by
al:
	cY = c + 84
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	eH = ia | 2
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(eH)
	cZ = cY
	c0 = eH
	goto am
an:
	c1 = 0
	ic = m.G1
	if ic == 2 {
		goto bR
	}
	ap = c
	aw = c1
bS:
	ik = m.G1
	if ik == 2 {
		goto bT
	}
	bz = c1
bU:
	ir = m.G1
	if ir == 0 {
		goto bV
	}
	eJ = c1
bW:
	it = m.G1
	if it == 0 {
		goto bX
	}
	bA = aw
bY:
	iu = m.G1
	eK = 0
	if base.B2i32(iu == eK)|base.B2i32(bz == eK) != 0 {
		goto bZ
	}
b0:
	iw = m.G1
	if iw == 0 {
		goto b1
	}
	c2 = bA
b2:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(bz == 1) != 0 {
		goto b3
	}
b4:
	iz = m.G1
	if iz == 0 {
		goto b5
	}
	eM = c2
b6:
	iA = m.G1
	if iA == 0 {
		goto b7
	}
b8:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(bz == 2) != 0 {
		goto b9
	}
ca:
	iH = m.G1
	if iH == 0 {
		goto cb
	}
cc:
	iR = m.G1
	if iR == 1 {
		E = c
		F = cZ
		G = c0
		H = cN
		I = cO
		J = cP
		K = f
		L = cQ
		N = cR
		O = cS
		P = cT
		Q = d
		R = cU
		S = cV
		T = cW
		U = cX
		V = 6
		goto a
	}
	goto ao
bR:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(eI)))
	ij = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	ap = ii
	aw = ij
	goto bS
g:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = c4
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = ap
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = c3
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 8
	goto cc
bT:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bz = iq
	goto bU
bV:
	m.StepsLeft = b - 1
	is = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	eJ = is
	goto bW
bX:
	if eJ != 0 {
		c2 = aw
		goto b2
	}
	if 2 <= uint32(aw) {
		eM = aw
		goto b6
	}
	bA = aw ^ 1
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn8488(m, ap, bA)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		c3 = bA
		c4 = 0
		goto g
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	Fn3907(m, 16936128, 0)
	a = m.M
	b = m.StepsLeft
	eL = 1
	iy = m.G1
	if iy == eL {
		c3 = c2
		c4 = eL
		goto g
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	iB = 2
	*(*uint8)(unsafe.Add(a, uint32(ap+84))) = uint8(iB)
	iC = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+16)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD+216)))
	*(*int32)(unsafe.Add(a, uint32(ap+76))) = iE
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4036(m, ap, 6)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		c3 = eM
		c4 = 2
		goto g
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eO = 0
	iU = m.G1
	if iU == 2 {
		goto cd
	}
	eP = eO
ce:
	i1 = m.G1
	if i1 == 2 {
		goto cf
	}
	eQ = eO
cg:
	i8 = m.G1
	if i8 == 0 {
		goto ch
	}
	c5 = eP
ci:
	ja = m.G1
	eT = 0
	if base.B2i32(ja == eT)|base.B2i32(eQ == eT) != 0 {
		goto cj
	}
ck:
	jc = m.G1
	if jc == 0 {
		goto cl
	}
cm:
	jn = m.G1
	if jn == 1 {
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bI
		N = bJ
		O = bK
		P = bL
		Q = bM
		R = bO
		S = bP
		T = bQ
		U = bR
		V = 7
		goto a
	}
	goto ar
cd:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	eP = i0
	goto ce
cn:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + eV
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = c5
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + eV
	goto cm
cf:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	eQ = i7
	goto cg
ch:
	i9 = m.G0
	eR = i9 - 16
	m.G0 = eR
	eS = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = eS
	c5 = eS
	goto ci
cj:
	eU = 1
	m.StepsLeft = b - 1
	Fn8488(m, c5, eU)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == eU {
		goto cn
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fc = 0
	jq = m.G1
	if jq == 2 {
		goto co
	}
	c7 = 4
	fe = fc
cp:
	jx = m.G1
	if jx == 2 {
		goto cq
	}
	ff = fc
cr:
	jE = m.G1
	if jE == 0 {
		goto cs
	}
	c8 = c7
	c9 = fe
ct:
	jH = m.G1
	fg = 0
	if base.B2i32(jH == fg)|base.B2i32(ff == fg) != 0 {
		goto cu
	}
cv:
	jJ = m.G1
	if jJ == 0 {
		goto cw
	}
cx:
	jT = m.G1
	if jT == 1 {
		E = eW
		F = eX
		G = c6
		H = eY
		I = eZ
		J = e0
		K = e1
		L = e2
		N = e3
		O = e4
		P = e5
		Q = e6
		R = e8
		S = e9
		T = fa
		U = fb
		V = 8
		goto a
	}
	goto av
co:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 8
	ju = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(fd)))
	jw = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	c7 = jv
	fe = jw
	goto cp
cy:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = 0
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = c8
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = c9
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	goto cx
cq:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	ff = jD
	goto cr
cs:
	jF = m.G0
	bS = jF - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS))) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = c6
	jG = *(*int32)(unsafe.Add(a, _consts[5]))
	c8 = jG
	c9 = bS
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn3887(m, c8, 16956367, c9)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8764(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bZ, b0, b1, b2, b3, w, b4, b5, b6, b7, b8, b9, ca, cb, d int32
	var c, a1, aD, aE, a2, aF, J, cc, cd, ce, cf, cg, ch, ci, e, cj int32
	var a3, E, X, ck, a4, cl, a5, a6, cm, a7, aG, Y, F, p, cn, a8 int32
	var K, Z, a9, co, cp, L, cq, ba, cr, cs, bb, aH, bc, bd, be, aI int32
	var aJ, ct, bf, bg, bh, bi, N, r, G, cu, cv, cw, f, aa, cx, bj int32
	var cy, cz, cA, ab, cB, cC, cD, cE, ac, cF, cG, cH, bk, z, ad, cI int32
	var aK, bl, cJ, cK, A, cL, bm, bn, cM, ae, aL, aM, cN, cO, cP, cQ int32
	var bo, x, O, H, cR, af, cS, bp, cT, bq, cU, B, C, cV, cW, ag int32
	var cX, cY, cZ, c0, br, ah, c1, c2, c3, P, c4, c5, c6, c7, ai, c8 int32
	var c9, aN, aj, ak, al, da, am, bs, bt, bu, aO, s, t, I, u, v int32
	var db, dc, an, dd, bv, de, df, ao, bw, aP, bx, dg, ap, dh, aq, di int32
	var dj, by, dk, dl, dm, dn, bz, do, bA, dp, aQ, dq, dr, bB, aR, bC int32
	var aS, ds, dt, du, dv, dw, dx, Q, dy, dz, dA, dB, dC, R, bD, bE int32
	var bF, ar, dD, dE, dF, dG, dH, dI, dJ, aT, dK, S, T, dL, aU, aV int32
	var as, at, aW, bG, dM, bH, au, U, bI, dN, dO, V, dP, bJ, dQ, dR int32
	var bK, aX, bL, bM, bN, bO, bP, dS, bQ, bR, av, dT, dU, aY, dV, bS int32
	var dW, dX, aZ, dY, bT, bU, bV, bW, dZ, d0, d1, d2, d3, d4, W, d5 int32
	var d6, d7, d8, aw, d9, ea, ax, eb, ec, ed, ee, ay, ef, eg, eh, bX int32
	var az, D, ei, bY, ej, ek, el, em, aA, en, eo, ep, eq, aB, er, es int32
	var et, eu, aC, ev, ew, ex, ey, a0, ez, eA, g, h, i, j, k, l int32
	var n, o, eB, eC, eD, eE, eF, eG, y, eH, eI, eJ int32
	q = 0
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	d = l0
	c = l1
	a1 = q
	aD = q
	aE = q
	a2 = q
	aF = q
	J = q
k:
	cc = m.G1
	if cc == 2 {
		goto l
	}
	e = q
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	E = a1
	X = a2
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	aG = aD
	Y = aE
	F = X
	p = aF
q:
	cn = m.G1
	if Y != 0 {
		goto r
	}
	a8 = 1
s:
	if a8 != 0 {
		goto t
	}
	be = E
	aI = aG
	aJ = Y
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	bg = be
w:
	bh = bg
	bi = aI
	N = aJ
	r = F
	G = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto y
	}
	f = bh
	aa = bi
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	ab = aa
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	ac = ab
H:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	cH = m.G1
	if cH == 0 {
		goto K
	}
	z = ac
	ad = N
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	ae = z
	aL = ad
	aM = G
N:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	cP = m.G1
	if cP == 0 {
		goto Q
	}
	bo = ae
R:
	x = bo
	O = aL
	H = aM
b:
	cR = m.G1
	if cR != 0 {
		goto S
	}
	af = x & 2
T:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	B = af
	C = H
V:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	ag = x
X:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	br = ag
ab:
	ah = br
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	P = ah
ae:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
ag:
	c6 = m.G1
	if c6 == 0 {
		goto ah
	}
	ai = f
ai:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	aN = ai
	aj = P
	ak = B
	al = C
d:
	da = m.G1
	if da == 0 {
		goto al
	}
	bt = aN
	bu = r
am:
	aO = bt
	s = aj
	t = ak
	I = bu
	u = p
	v = al
e:
	db = m.G1
	if db == 0 {
		goto an
	}
	an = aO
ao:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	aS = an
aq:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	aw = aS
c:
	d9 = m.G1
	if d9 == 0 {
		goto at
	}
	ax = aw
au:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	ay = ax
ay:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
aA:
	eh = m.G1
	if eh == 0 {
		goto aB
	}
	az = ay
	D = I
aC:
	ei = m.G1
	if az != 0 {
		goto aD
	}
	bY = 1
aE:
	if bY != 0 {
		goto aF
	}
aG:
	el = m.G1
	if el == 0 {
		goto aH
	}
	aA = az
aI:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	ep = m.G1
	if ep == 0 {
		goto aL
	}
	aB = aA
aM:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 13) != 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 0 {
		goto aP
	}
	aC = aB
aQ:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 14) != 0 {
		goto aR
	}
aS:
	ex = m.G1
	if ex == 0 {
		goto aT
	}
	a0 = c
aU:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 15) != 0 {
		goto aV
	}
f:
	m.StepsLeft = b
	return
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 32
	b3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+28))
	d = b4
	c = b5
	a1 = b6
	aD = b7
	aE = b8
	a2 = b9
	aF = cb
	J = ca
	goto k
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = o
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 32
	m.StepsLeft = b
	return
l:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto m
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = a3
	X = base.B2i32(a3 == 0)
	goto o
p:
	if X != 0 {
		aO = E
		s = aD
		t = aE
		I = X
		u = aF
		v = J
		goto e
	}
	a4 = 4
	cl = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	a5 = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(a6+a4)))
	a7 = (cm - E) >> (uint(a5) % 32)
	aG = a7
	Y = base.B2i32(a7 <= 0)
	F = a6
	p = cl<<(uint(a5)%32) + E
	goto q
r:
	a8 = cn
	goto s
t:
	K = E
	Z = aG
	a9 = Y
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto aX
	}
	L = a9
aY:
	cq = m.G1
	ba = 0
	if base.B2i32(cq == ba)|base.B2i32(e == ba) != 0 {
		goto aZ
	}
a0:
	cs = m.G1
	if cs == 0 {
		goto a1
	}
	bc = K
	bd = Z
a2:
	be = bc
	aI = bd
	aJ = L
	goto u
aX:
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	L = cp
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4406(m, d, L)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = c
		h = K
		i = Z
		j = L
		k = F
		l = p
		n = J
		o = 0
		goto a
	}
	goto a0
a1:
	bb = K + 4
	aH = Z - 1
	if aH != 0 {
		K = bb
		Z = aH
		a9 = L
		goto aW
	}
	bc = bb
	bd = aH
	goto a2
v:
	bf = base.B2i32(F == p)
	if F == p {
		aO = bf
		s = aI
		t = aJ
		I = F
		u = p
		v = J
		goto e
	}
	bg = bf
	goto w
y:
	cv = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(r+16)))
	f = cw
	aa = cv
	goto z
A:
	m.StepsLeft = b - 1
	Fn4406(m, d, aa)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cy = m.G1
	if cy == bj {
		g = c
		h = f
		i = aa
		j = N
		k = r
		l = p
		n = G
		o = bj
		goto a
	}
	goto B
C:
	cA = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ab = cA
	goto D
E:
	m.StepsLeft = b - 1
	Fn4406(m, d, ab)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = c
		h = f
		i = ab
		j = N
		k = r
		l = p
		n = G
		o = 2
		goto a
	}
	goto F
G:
	cE = *(*int32)(unsafe.Add(a, uint32(r+20)))
	ac = cE
	goto H
I:
	m.StepsLeft = b - 1
	Fn4406(m, d, ac)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = c
		h = f
		i = ac
		j = N
		k = r
		l = p
		n = G
		o = 3
		goto a
	}
	goto J
K:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bk
	ad = base.B2i32(bk&2 == 0)
	goto L
M:
	if ad != 0 {
		x = z
		O = ad
		H = G
		goto b
	}
	aK = z & 2147418113
	bl = base.B2i32(aK == 1145307137)
	if bl == 0 {
		goto a3
	}
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(f-4)))
	A = cK & -4
	cL = base.B2i32(A == 0)
	if A == 0 {
		x = z
		O = A
		H = cL
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(A+73))))
	bn = base.B2i32(bm != 1)
	if bm != 1 {
		x = z
		O = A
		H = bn
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = cM
	aL = A
	aM = bn
	goto N
a3:
	cJ = base.B2i32(aK != 858980353)
	if aK != 858980353 {
		x = z
		O = cJ
		H = bl
		goto b
	}
	goto a4
O:
	m.StepsLeft = b - 1
	Fn4406(m, d, ae)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = c
		h = f
		i = ae
		j = aL
		k = r
		l = p
		n = aM
		o = 4
		goto a
	}
	goto P
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = cQ
	goto R
S:
	af = O
	goto T
U:
	if af != 0 {
		aN = f
		aj = x
		ak = af
		al = H
		goto d
	}
	bp = 4
	cT = *(*int32)(unsafe.Add(a, uint32(f-bp)))
	bq = cT & -4
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	B = bq
	C = base.B2i32(cU&bp == 0)
	goto V
W:
	if C != 0 {
		ah = x
		goto ac
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ag = cW
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4406(m, d, ag)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = c
		h = f
		i = ag
		j = B
		k = r
		l = p
		n = C
		o = 5
		goto a
	}
	goto Z
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = c0
	goto ab
ad:
	c2 = base.B2i32(ah&4 == 0)
	if ah&4 == 0 {
		aN = f
		aj = c2
		ak = B
		al = C
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	P = c3
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4406(m, d, P)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = c
		h = f
		i = P
		j = B
		k = r
		l = p
		n = C
		o = 6
		goto a
	}
	goto ag
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ai = c7
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4408(m, d, ai)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = c
		h = ai
		i = P
		j = B
		k = r
		l = p
		n = C
		o = 7
		goto a
	}
	goto ak
al:
	am = r + 28
	bs = base.B2i32(p != am)
	if p != am {
		bh = bs
		bi = aj
		N = ak
		r = am
		G = al
		goto x
	}
	bt = bs
	bu = am
	goto am
an:
	dc = *(*int32)(unsafe.Add(a, uint32(c+100)))
	an = base.B2i32(dc == 0)
	goto ao
ap:
	if an != 0 {
		aw = an
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+104)))
	de = base.B2i32(bv == 0)
	if bv == 0 {
		aw = de
		goto c
	}
	df = m.G0
	ao = df - 16
	m.G0 = ao
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
	if bw == 0 {
		goto a5
	}
	ap = bw
a6:
	if ap != 0 {
		goto a7
	}
a8:
	aq = ap
g:
	di = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if di == 1 {
		goto a9
	}
ba:
	if aq == 0 {
		goto bb
	}
	bz = aq + 328
bc:
	do = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = do
bd:
	aQ = bA
be:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if dq&64 != 0 {
		goto bf
	}
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bB
	aR = bB
bg:
	m.G0 = ao + 16
	bC = base.B2i32(c == aR)
	if c == aR {
		aw = bC
		goto c
	}
	aS = bC
	goto aq
bh:
	dp = *(*int32)(unsafe.Add(a, uint32(ap+328)))
	aQ = dp
	goto be
a5:
	aP = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aP
	if aP == 0 {
		aq = q
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if bx == 0 {
		aq = q
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	ap = dg
	goto a6
a7:
	dh = *(*int32)(unsafe.Add(a, _consts[75]))
	if dh == 0 {
		goto bh
	}
	goto a8
a9:
	dj = *(*int32)(unsafe.Add(a, _consts[41]))
	by = dj + 616
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	if dk != 0 {
		bz = by
		goto bc
	}
	goto ba
bb:
	dl = *(*int32)(unsafe.Add(a, _consts[41]))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+32)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+328)))
	bA = dn
	goto bd
bf:
	dr = *(*int32)(unsafe.Add(a, uint32(aQ+1348)))
	aR = dr
	goto bg
ar:
	dt = m.G1
	if dt == 2 {
		goto bi
	}
	R = c
	bD = q
	bE = q
	bF = q
	ar = d
bj:
	dD = m.G1
	if dD == 2 {
		goto bk
	}
	aT = q
bl:
	dK = m.G1
	if dK == 0 {
		goto bm
	}
	as = bD
	at = bE
	aW = bF
	bG = q
bn:
	dM = m.G1
	if dM == 0 {
		goto bo
	}
	bH = as
bp:
	au = bH
	U = at
	bI = aW
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto br
	}
	V = bI
bs:
	dP = m.G1
	bJ = 0
	if base.B2i32(dP == bJ)|base.B2i32(aT == bJ) != 0 {
		goto bt
	}
bu:
	dR = m.G1
	if dR == 0 {
		goto bv
	}
	bL = au
	bM = U
bw:
	bN = bL
	bO = bM
	bP = V
bx:
	dS = m.G1
	if dS != 0 {
		goto by
	}
	bQ = 112
bz:
	bR = bN
	av = bQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = m.G1
	if dT == 0 {
		goto bB
	}
	aY = bR
bC:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aT == 1) != 0 {
		goto bD
	}
bE:
	dX = m.G1
	if dX == 0 {
		goto bF
	}
h:
	d8 = m.G1
	if d8 == 1 {
		g = c
		h = aS
		i = s
		j = t
		k = I
		l = u
		n = v
		o = 8
		goto a
	}
	goto as
bi:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = dz
	bD = dA
	bE = dB
	bF = dC
	ar = dy
	goto bj
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bW
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bV
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto h
bk:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aT = dJ
	goto bl
bm:
	S = *(*int32)(unsafe.Add(a, uint32(R+104)))
	T = *(*int32)(unsafe.Add(a, uint32(R+100)))
	dL = base.B2i32(uint32(S) < uint32(T))
	if uint32(S) < uint32(T) {
		goto bG
	}
	aU = S
bH:
	if uint32(S) < uint32(T) {
		goto bI
	}
	aV = T
bJ:
	as = base.B2i32(uint32(aU) <= uint32(aV))
	at = aV
	aW = dL
	bG = aU
	goto bn
bG:
	aU = T
	goto bH
bI:
	aV = S
	goto bJ
bo:
	if as != 0 {
		bN = as
		bO = at
		bP = aW
		goto bx
	}
	bH = (bG - at) >> 2
	goto bp
br:
	dO = *(*int32)(unsafe.Add(a, uint32(U)))
	V = dO
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4410(m, ar, V)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bT = au
		bU = U
		bV = V
		bW = 0
		goto i
	}
	goto bu
bv:
	bK = U + 4
	aX = au - 1
	if aX != 0 {
		au = aX
		U = bK
		bI = V
		goto bq
	}
	bL = aX
	bM = bK
	goto bw
by:
	bQ = bO
	goto bz
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(R+av)))
	aY = dU
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4410(m, ar, aY)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dW = m.G1
	if dW == bS {
		bT = aY
		bU = av
		bV = bP
		bW = bS
		goto i
	}
	goto bE
bF:
	aZ = av + 4
	dY = base.B2i32(aZ != 24712)
	if aZ != 24712 {
		bR = dY
		av = aZ
		goto bA
	}
	goto h
at:
	ea = *(*int32)(unsafe.Add(a, uint32(c+76)))
	ax = ea
	goto au
av:
	m.StepsLeft = b - 1
	Fn4408(m, d, ax)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		g = c
		h = ax
		i = s
		j = t
		k = I
		l = u
		n = v
		o = 9
		goto a
	}
	goto aw
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ay = ee
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4408(m, d, ay)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = c
		h = ay
		i = s
		j = t
		k = I
		l = u
		n = v
		o = 10
		goto a
	}
	goto aA
aB:
	bX = *(*int32)(unsafe.Add(a, uint32(c+48)))
	az = base.B2i32(bX == 0)
	D = bX
	goto aC
aD:
	bY = ei
	goto aE
aF:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 11) != 0 {
		goto bK
	}
bL:
	goto aG
bK:
	m.StepsLeft = b - 1
	Fn7869(m, D, 4684, d)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		g = c
		h = az
		i = s
		j = t
		k = D
		l = u
		n = v
		o = 11
		goto a
	}
	goto bL
aH:
	em = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aA = em
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4408(m, d, aA)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		g = c
		h = aA
		i = s
		j = t
		k = D
		l = u
		n = v
		o = 12
		goto a
	}
	goto aK
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(c+56)))
	aB = eq
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4408(m, d, aB)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = c
		h = aB
		i = s
		j = t
		k = D
		l = u
		n = v
		o = 13
		goto a
	}
	goto aO
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(c+88)))
	aC = eu
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4408(m, d, aC)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = c
		h = aC
		i = s
		j = t
		k = D
		l = u
		n = v
		o = 14
		goto a
	}
	goto aS
aT:
	ey = *(*int32)(unsafe.Add(a, uint32(c+60)))
	a0 = ey
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4406(m, d, a0)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = a0
		h = aC
		i = s
		j = t
		k = D
		l = u
		n = v
		o = 15
		goto a
	}
	goto f
	goto f
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var J, ap, aq, ar, as, at, au, av, K, aw, ax, ay, az, aA, aB, aC int32
	var L, aD, aE, N, d, aF, aG, aH, B, O, P, aI, aJ, C, Q, aK int32
	var aL, aM, aN, j, aO, h, D, aP, E, k, R, S, T, e, aQ, f int32
	var aR, aS, U, u, aT, v, aU, w, aV, aW, r, aX, aY, V, W, X int32
	var s, aZ, Y, F, Z, x, a0, y, a1, aa, l, a2, a3, n, a4, a5 int32
	var ab, ac, z, a6, ad, ae, o, a7, a8, G, H, A, af, t, a9, ba int32
	var ag, p, bb, g, bc, ah, ai, bd, be, bf, bg, bh, bi, bj, aj, bk int32
	var bl, bm, bn, bo, bp, bq, ak, br, bs, q, I, bt, al, bu, bv, bw int32
	var bx, by, bz, bA, bB, am, bC, bD, bE, bF, bG, bH, bI, c, bJ, an int32
	var b, bK, bL, bM, bN, bO, bP, ao, bQ, bR, bS, bT, bU int32
	_ = bu
	J = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	K = J
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	L = J
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	N = l0
	d = K
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
j:
	bc = m.G1
	ah = 0
	if base.B2i32(bc == ah)|base.B2i32(L == ah) != 0 {
		goto k
	}
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	c = d
b:
	bJ = m.G1
	if bJ != 0 {
		goto n
	}
	an = 0
o:
	b = an
a:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	K = av
	goto d
q:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ao
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = d
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ao
	m.StepsLeft = i
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	L = aC
	goto f
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	N = aE
	d = 0
	goto h
i:
	switch N {
	case 0, 1:
		b = d
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	default:
	}
	goto j
B:
	if l2 <= 0 {
		c = d
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = base.I32_extend8_s(ag)
	bb = base.B2i32(0 <= p)
	if 0 <= p {
		c = bb
		goto b
	}
	g = 1
	if l2 == g {
		goto C
	}
D:
	if l2 != 1 {
		c = g
		goto b
	}
	if uint32((p+80)&255) < 72 {
		b = g
		goto a
	}
	if uint32((p+127)&255) < 32 {
		b = g
		goto a
	}
	if uint32((p+88)&255) < 87 {
		b = g
		goto a
	}
	switch ag - 161 {
	case 0, 1, 2, 3, 4, 5, 6, 87, 88, 89, 90, 91, 92, 93:
		b = g
		goto a
	default:
		c = g
		goto b
	}
A:
	if l2 <= 0 {
		c = d
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= G {
		c = G
		goto b
	}
	H = G + 127
	A = 1
	if base.B2i32(l2 == A)&base.B2i32(uint32(H&255) < 126) != 0 {
		b = A
		goto a
	}
	if l2 == 1 {
		goto E
	}
	af = base.B2i32(3 < uint32(l2))
	if 3 < uint32(l2) {
		c = af
		goto b
	}
	if 125 < uint32(H&255) {
		c = af
		goto b
	}
	t = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if 9 < uint32((a9-48)&255) {
		c = t
		goto b
	}
	if l2 != 3 {
		b = t
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if 126 <= uint32((ba+127)&255) {
		c = t
		goto b
	}
	b = t
	goto a
z:
	if l2 <= 0 {
		c = d
		goto b
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	a6 = base.B2i32(0 <= z)
	if 0 <= z {
		c = a6
		goto b
	}
	ad = 1
	if l2 == ad {
		goto F
	}
G:
	ae = base.B2i32(3 < uint32(l2))
	if 3 < uint32(l2) {
		c = ae
		goto b
	}
	if z != -114 {
		c = ae
		goto b
	}
	o = 1
	if l2 == o {
		b = o
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 15 < uint32((a7+95)&255) {
		c = o
		goto b
	}
	if l2 != 3 {
		b = o
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if 94 <= uint32((a8+95)&255) {
		c = o
		goto b
	}
	b = o
	goto a
y:
	if l2 <= 0 {
		c = d
		goto b
	}
	ab = 0
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if ab <= ac {
		b = ab
		goto a
	}
	b = base.B2i32(l2 == 1) & base.B2i32(uint32((ac+95)&255) < 94)
	goto a
x:
	if l2 <= 0 {
		c = d
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = base.I32_extend8_s(X)
	aZ = base.B2i32(0 <= s)
	if 0 <= s {
		c = aZ
		goto b
	}
	Y = 1
	if l2 == Y {
		goto H
	}
I:
	F = base.B2i32(2 < uint32(l2))
	if F == 0 {
		goto J
	}
	if l2 != 3 {
		c = F
		goto b
	}
	aa = F
K:
	switch X - 156 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		c = aa
		goto b
	}
w:
	if l2 <= 0 {
		c = d
		goto b
	}
	V = 0
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if V <= W {
		b = V
		goto a
	}
	b = base.B2i32(l2 == 1) & base.B2i32(uint32((W+127)&255) < 126)
	goto a
v:
	if l2 <= 0 {
		c = d
		goto b
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aQ = base.B2i32(0 <= e)
	if 0 <= e {
		c = aQ
		goto b
	}
	f = 1
	if l2 == f {
		goto N
	}
O:
	if uint32(l2) <= 2 {
		goto P
	}
	w = base.B2i32(5 < uint32(l2))
	if 5 < uint32(l2) {
		c = w
		goto b
	}
	if e != -19 {
		c = w
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if aV&240 != 160 {
		c = w
		goto b
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+2))))
	if -65 < aW {
		c = w
		goto b
	}
	r = 1
	if l2 == 3 {
		b = r
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aX != 237 {
		c = r
		goto b
	}
	if l2 != 5 {
		b = r
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if aY&240 != 176 {
		c = r
		goto b
	}
	b = r
	goto a
u:
	if l2 <= 0 {
		c = d
		goto b
	}
	S = 0
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if S <= T {
		b = S
		goto a
	}
	b = base.B2i32(l2 == 1) & base.B2i32(uint32((T+95)&255) < 94)
	goto a
t:
	if l2 <= 0 {
		c = d
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= E {
		c = d
		goto b
	}
	k = 1
	R = E + 127
	if base.B2i32(l2 == k)&base.B2i32(uint32(R&255) < 31) != 0 {
		b = k
		goto a
	}
	if l2 != 1 {
		c = k
		goto b
	}
	if uint32(R&255) < 31 {
		b = k
		goto a
	}
	if 29 <= uint32((E+32)&255) {
		c = k
		goto b
	}
	b = k
	goto a
s:
	if l2 <= 0 {
		c = d
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.I32_extend8_s(aN)
	aO = base.B2i32(0 <= j)
	if 0 <= j {
		c = aO
		goto b
	}
	h = 1
	if base.B2i32(l2 == h)&base.B2i32(j == -114) != 0 {
		b = h
		goto a
	}
	if l2 == 1 {
		goto Q
	}
	if 2 < uint32(l2) {
		c = h
		goto b
	}
	if j != -113 {
		c = h
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32((aP+95)&255) < 94 {
		b = h
		goto a
	}
	c = h
	goto b
r:
	if uint32(l2-4) < 4294967293 {
		b = 0
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[88]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[89]))))
	O = base.B2i32(1 < uint32(B))
	if uint32(B) < 2 {
		b = O
		goto a
	}
	if l2 == 1 {
		b = O
		goto a
	}
	P = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+P))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[88]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+B<<4)+uint32(_consts[89]))))
	Q = base.B2i32(uint32(P) < uint32(C))
	if uint32(C) < 2 {
		b = Q
		goto a
	}
	if l2 == 2 {
		b = Q
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[88]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+C<<4)+uint32(_consts[89]))))
	b = base.B2i32(1 < uint32(aM))
	goto a
Q:
	if uint32((j+95)&255) < 94 {
		b = h
		goto a
	}
	D = j + 113
	if 25 <= uint32(D&255) {
		c = D
		goto b
	}
	b = int32(base.Ui32(int32(26214401)) >> (uint(D) % 32))
	goto a
N:
	if uint32((e+62)&255) < 30 {
		b = f
		goto a
	}
	goto O
P:
	if e == -32 {
		goto R
	}
	if uint32((e+31)&255) <= 11 {
		goto S
	}
	U = base.B2i32(e != -19)
	if U == 0 {
		goto T
	}
	if e&-2 != -18 {
		c = U
		goto b
	}
	v = 1
	if l2 == v {
		b = v
		goto a
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l1+1))))
	if -64 <= aU {
		c = v
		goto b
	}
	b = v
	goto a
R:
	if l2 == 1 {
		b = f
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if aR&224 != 160 {
		c = f
		goto b
	}
	b = f
	goto a
S:
	if l2 == 1 {
		b = f
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(l1+1))))
	if -64 <= aS {
		c = f
		goto b
	}
	b = f
	goto a
T:
	u = 1
	if l2 == u {
		b = u
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l1+1))))
	if -80 <= aT {
		c = u
		goto b
	}
	b = u
	goto a
H:
	if uint32((s+127)&255) < 15 {
		b = Y
		goto a
	}
	goto I
J:
	Z = base.B2i32(9 < uint32((s+112)&255))
	if Z == 0 {
		goto U
	}
	if s&-2 != -102 {
		aa = Z
		goto K
	}
	y = 1
	if l2 == y {
		b = y
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if a1&240 != 224 {
		c = y
		goto b
	}
	b = y
	goto a
U:
	x = 1
	if l2 == x {
		b = x
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(a0) <= 159 {
		c = x
		goto b
	}
	b = x
	goto a
M:
	n = 1
	if l2 == n {
		b = n
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 9 < uint32((a4+11)&255) {
		c = n
		goto b
	}
	if uint32(l2) < 3 {
		b = n
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if uint32(a5) <= 159 {
		c = n
		goto b
	}
	b = n
	goto a
L:
	l = 1
	if l2 == l {
		b = l
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 4 < uint32((a2+16)&255) {
		c = l
		goto b
	}
	if uint32(l2) < 3 {
		b = l
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if uint32(a3) <= 159 {
		c = l
		goto b
	}
	b = l
	goto a
F:
	if uint32((z+95)&255) < 94 {
		b = ad
		goto a
	}
	goto G
E:
	if 126 <= uint32(H&255) {
		c = A
		goto b
	}
	b = A
	goto a
C:
	if uint32((p+95)&255) < 9 {
		b = g
		goto a
	}
	goto D
k:
	ai = 0
	bd = m.G1
	if bd == 2 {
		goto V
	}
	aj = ai
W:
	bk = m.G1
	if bk == 2 {
		goto X
	}
	ak = ai
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	I = aj
aa:
	bt = m.G1
	al = 0
	if base.B2i32(bt == al)|base.B2i32(ak == al) != 0 {
		goto ab
	}
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
ae:
	bH = m.G1
	if bH == 1 {
		goto q
	}
	goto l
V:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto W
af:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + am
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = I
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + am
	goto ae
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ak = bq
	goto Y
Z:
	bs = m.G0
	q = bs - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 995
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16833794
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16906952
	*(*int32)(unsafe.Add(a, uint32(q))) = 16979541
	I = q
	goto aa
ab:
	m.StepsLeft = i - 1
	bu = Fn9710(m, 18698112, 17008085, I)
	a = m.M
	i = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	an = c
	goto o
p:
	m.StepsLeft = i
	return b & 1
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, b, g, F, a6, a7, a8, a9, aB, aC, ba, aD, G int32
	var aE, cc, cd, ce, cf, cg, ch, ci, j, cj, ck, R, bb, cl, cm, bc int32
	var cn, co, c, Y, Z, aF, k, cp, bd, be, cq, bf, aa, ab, ac, ad int32
	var ae, aG, cr, bg, cs, bh, aH, S, T, U, E, ct, cu, cv, i, l int32
	var cw, bi, cx, cy, cz, af, cA, bj, cB, cC, cD, cE, cF, bk, cG, ag int32
	var ah, ai, aj, cH, cI, cJ, bl, bm, n, bn, bo, V, cK, bp, cL, ak int32
	var N, H, cM, cN, cO, I, cP, cQ, W, cR, bq, cS, cT, cU, cV, cW int32
	var al, am, an, ao, cX, cY, cZ, br, bs, bt, bu, aI, ap, aJ, aK, aL int32
	var c0, c1, c2, aM, c3, bv, bw, aN, aO, bx, c4, X, aq, ar, as, at int32
	var au, av, aP, c5, c6, c7, c8, c9, da, C, db, dc, dd, de, df, dg int32
	var dh, di, dj, aQ, by, aw, aR, aS, aT, aU, aV, aW, dk, dl, dm, dn int32
	var do, dp, dq, bz, dr, bA, J, bB, ds, dt, aX, bC, bD, ax, du, bE int32
	var dv, dw, bF, o, dx, dy, dz, dA, dB, dC, dD, dE, D, dF, dG, dH int32
	var bG, dI, O, dJ, dK, bH, dL, bI, aY, aZ, a0, dM, ay, dN, dO, dP int32
	var dQ, dR, P, dS, dT, dU, dV, dW, dX, az, a1, a2, a3, bJ, a4, dY int32
	var dZ, d0, d1, d2, d3, d4, bK, d5, bL, K, bM, d6, d7, a5, bN, bO int32
	var aA, d8, bP, d9, ea, bQ, L, eb, ec, ed, ee, ef, eg, eh, ei, Q int32
	var ej, ek, el, bR, em, bS, bT, en, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, eo, ep, eq, er, es, et, h, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	e = 0
	bU = m.G1
	if bU == 2 {
		goto f
	}
	b = l0
	g = l1
	F = l2
	a6 = e
	a7 = e
	a8 = e
	a9 = e
	aB = e
	aC = e
	ba = e
	aD = e
	G = e
	aE = e
g:
	cc = m.G1
	if cc == 2 {
		goto h
	}
	j = e
i:
	cj = m.G1
	if cj == 0 {
		goto j
	}
	c = a6
	Y = a7
	Z = a8
	aF = a9
	k = ba
k:
	cp = m.G1
	if cp == 0 {
		goto l
	}
	aa = Y
	ab = Z
	ac = aF
	ad = aB
	ae = aC
	aG = aD
m:
	cr = m.G1
	bg = 0
	if base.B2i32(cr == bg)|base.B2i32(j == bg) != 0 {
		goto n
	}
o:
	bh = aa
	aH = ab
	S = ac
	T = ad
	U = ae
	E = aG
p:
	ct = m.G1
	if ct == 0 {
		goto q
	}
	i = bh
	l = aE
r:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	cy = m.G1
	if cy == 0 {
		goto u
	}
	af = aH
v:
	cA = m.G1
	if af != 0 {
		goto w
	}
	bj = 1
x:
	if bj != 0 {
		goto y
	}
z:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	ag = af
	ah = S
	ai = T
	aj = U
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	bm = ah
F:
	n = ag
	bn = bm
	bo = ai
	V = aj
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	ak = F
	N = bn
	H = bo
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	I = G
K:
	cP = m.G1
	if cP == 0 {
		goto L
	}
	W = ak
M:
	cR = m.G1
	if W != 0 {
		goto N
	}
	bq = 1
O:
	if bq != 0 {
		goto P
	}
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	al = W
	am = N
	an = V
	ao = E
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	cZ = m.G1
	if cZ == 0 {
		goto V
	}
	bt = al
	bu = H
W:
	aI = bt
	ap = am
	aJ = bu
	aK = an
	aL = ao
X:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 7) != 0 {
		goto Y
	}
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
	X = aI
	aq = i
	ar = n
	as = ap
	at = aJ
	au = aK
	av = k
	aP = aL
ab:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(j == 8) != 0 {
		goto ac
	}
	O = aq
ad:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
	aY = b
	aZ = g
	a0 = ar
af:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(j == 9) != 0 {
		goto ag
	}
	bS = O
ah:
	bT = bS
ai:
	en = m.G1
	if en == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 52
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bZ
	g = cb
	F = b0
	a6 = b1
	a7 = b3
	a8 = b2
	a9 = b4
	aB = b5
	aC = b6
	ba = b7
	aD = b8
	G = ca
	aE = b9
	goto g
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = B
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = z
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 52
	m.StepsLeft = d
	return 0
h:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	j = ci
	goto i
j:
	ck = m.G0
	R = ck - 96
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = 0
	bb = b + 460
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = R + 48
	cm = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bc = cm << 3
	cn = *(*int32)(unsafe.Add(a, uint32(b+316)))
	co = *(*int32)(unsafe.Add(a, uint32(bc+cn)))
	c = R
	Y = 34
	Z = co - 22
	aF = bc
	k = cl
	goto k
l:
	switch Z {
	case 0, 6:
		goto ak
	default:
		bd = Y
	}
al:
	be = *(*int32)(unsafe.Add(a, uint32(b+200)))
	cq = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aa = bd
	ab = bf - be
	ac = b + 4
	ad = b + 276
	ae = be - cq
	aG = bf
	goto m
ak:
	if g != 0 {
		bh = Y
		aH = Z
		S = aF
		T = aB
		U = aC
		E = aD
		goto p
	}
	bd = 268
	goto al
n:
	m.StepsLeft = d - 1
	Fn9114(m, ac, ad, ae, ab, aa)
	a = m.M
	d = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		p = b
		q = g
		r = F
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = k
		y = aG
		z = G
		A = aE
		B = 0
		goto a
	}
	goto o
q:
	cu = *(*int32)(unsafe.Add(a, uint32(b+204)))
	cv = *(*int32)(unsafe.Add(a, uint32(b+200)))
	i = cv
	l = cu
	goto r
s:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	bi = 1
	cx = m.G1
	if cx == bi {
		p = b
		q = g
		r = F
		s = i
		t = aH
		u = S
		v = T
		w = U
		x = k
		y = E
		z = G
		A = l
		B = bi
		goto a
	}
	goto t
u:
	cz = *(*int32)(unsafe.Add(a, uint32(b+196)))
	af = base.B2i32(cz != 30)
	goto v
w:
	bj = cA
	goto x
y:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 2) != 0 {
		goto am
	}
an:
	cD = m.G1
	if cD == 0 {
		goto ao
	}
	goto z
am:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = b
		q = g
		r = F
		s = i
		t = af
		u = S
		v = T
		w = U
		x = k
		y = E
		z = G
		A = l
		B = 2
		goto a
	}
	goto an
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(b+188)))
	n = cE
	bn = S
	bo = T
	V = U
	goto G
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b+192)))
	cG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ag = bk
	ah = b + 4
	ai = b + 276
	aj = bk - cG
	goto B
C:
	m.StepsLeft = d - 1
	Fn9114(m, ah, ai, aj, 0, 32)
	a = m.M
	d = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = b
		q = g
		r = F
		s = i
		t = ag
		u = ah
		v = ai
		w = aj
		x = k
		y = E
		z = G
		A = l
		B = 3
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	bl = b + 188
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = bl
	goto F
H:
	bp = b + 192
	cL = *(*int32)(unsafe.Add(a, uint32(bp)))
	ak = (F + 1) & 65535
	N = cL
	H = bp
	goto I
J:
	m.StepsLeft = d - 1
	cN = Fn9259(m, b, 28, ak)
	a = m.M
	d = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = b
		q = g
		r = ak
		s = i
		t = n
		u = N
		v = H
		w = V
		x = k
		y = E
		z = G
		A = l
		B = 4
		goto a
	}
	I = cN
	goto K
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	W = base.B2i32(cQ != 2)
	goto M
N:
	bq = cR
	goto O
P:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
aq:
	cU = m.G1
	if cU == 0 {
		goto ar
	}
	goto Q
ap:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		p = b
		q = g
		r = W
		s = i
		t = n
		u = N
		v = H
		w = V
		x = k
		y = E
		z = I
		A = l
		B = 5
		goto a
	}
	goto aq
ar:
	aI = W
	ap = N - n
	aJ = H
	aK = V
	aL = E
	goto X
R:
	cW = *(*int32)(unsafe.Add(a, uint32(b+172)))
	al = b + 4
	am = N - n
	an = b + 276
	ao = n - cW
	goto S
T:
	m.StepsLeft = d - 1
	Fn9114(m, al, an, ao, am, 33)
	a = m.M
	d = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		p = b
		q = g
		r = al
		s = i
		t = n
		u = am
		v = H
		w = an
		x = k
		y = ao
		z = I
		A = l
		B = 6
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	br = b + 188
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = br
	bu = bs
	goto W
Y:
	m.StepsLeft = d - 1
	Fn9262(m, b, k)
	a = m.M
	d = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		p = b
		q = g
		r = aI
		s = i
		t = n
		u = ap
		v = aJ
		w = aK
		x = k
		y = aL
		z = I
		A = l
		B = 7
		goto a
	}
	goto Z
aa:
	aM = b + 28
	c3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	bv = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bw - i
	aN = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aO = i - aN
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l - i
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n - aN
	bx = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bw - bx
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bx - aN
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	ex = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eA
	X = aM
	aq = c4
	ar = c + 40
	as = c + 32
	at = bv
	au = c + 16
	av = c + 24
	aP = aO
	goto ab
ac:
	c6 = m.G1
	if c6 == 2 {
		goto as
	}
	aQ = au
	by = e
	aw = aq
	aR = at
	aS = ar
	aT = I
	aU = as
	aV = av
	aW = e
at:
	dk = m.G1
	if dk == 2 {
		goto au
	}
	bz = e
av:
	dr = m.G1
	if dr == 0 {
		goto aw
	}
	J = by
	bB = e
ax:
	ds = m.G1
	if ds == 0 {
		goto ay
	}
az:
	du = m.G1
	bE = 0
	if base.B2i32(du == bE)|base.B2i32(bz == bE) != 0 {
		goto aA
	}
	bF = J
aB:
	o = bF
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dI = m.G1
	if dI == 1 {
		p = b
		q = g
		r = X
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = av
		y = aP
		z = I
		A = l
		B = 8
		goto a
	}
	O = bG
	goto ad
as:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 36
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	de = *(*int32)(unsafe.Add(a, uint32(C)+16))
	df = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+32))
	di = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+28))
	aQ = dj
	by = dh
	aw = db
	aR = di
	aS = dd
	aT = de
	aU = df
	aV = dg
	aW = dc
	goto at
aE:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = J
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 36
	bG = 0
	goto b
au:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bz = dq
	goto av
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	J = bA
	bB = base.B2i32(bA == 0)
	goto ax
ay:
	if bB != 0 {
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(J+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bC = dt - aX
	bD = J + aX
	ax = (-12 - bD) & 3
	if uint32(bC) < uint32(ax) {
		goto c
	}
	if !(uint32(bC-ax) < 44) {
		*(*int32)(unsafe.Add(a, uint32(J+8))) = ax + aX + 44
		o = ax + (bD + 12)
		goto aC
	}
c:
	goto az
aA:
	m.StepsLeft = d - 1
	dv = Fn9069(m, aw, 44, 4)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aE
	}
	bF = dv
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aR
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aW)
	dy = 121
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dy)
	eB = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eE
	bG = o
	goto b
ae:
	if g != 0 {
		bT = O
		goto ai
	}
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	bH = dK + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	bI = 8
	eF = *(*int64)(unsafe.Add(a, uint32(O+bI)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eF
	aY = dL
	aZ = c + bI
	a0 = bH
	goto af
ag:
	ay = 0
	dN = m.G1
	if dN == 2 {
		goto aF
	}
	az = aY
	a1 = a0
	a2 = aZ
	a3 = O
	bJ = ay
	a4 = ay
aG:
	dY = m.G1
	if dY == 2 {
		goto aH
	}
	bK = ay
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	K = bJ
	bM = ay
aK:
	d6 = m.G1
	if d6 == 0 {
		goto aL
	}
aM:
	d8 = m.G1
	bP = 0
	if base.B2i32(d8 == bP)|base.B2i32(bK == bP) != 0 {
		goto aN
	}
	bQ = K
aO:
	L = bQ
aP:
	eb = m.G1
	if eb == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		p = aY
		q = aZ
		r = X
		s = O
		t = a0
		u = as
		v = at
		w = au
		x = av
		y = aP
		z = I
		A = l
		B = 9
		goto a
	}
	bS = bR
	goto ah
aF:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 24
	dR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	dT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	az = dS
	a1 = dX
	a2 = dU
	a3 = dV
	bJ = dW
	a4 = dT
	goto aG
aR:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = K
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bR = 0
	goto d
aH:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bK = d4
	goto aI
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	K = bL
	bM = base.B2i32(bL == 0)
	goto aK
aL:
	if bM != 0 {
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bN = d7 - a5
	bO = K + a5
	aA = (-12 - bO) & 3
	if uint32(bN) < uint32(aA) {
		goto e
	}
	if !(uint32(bN-aA) < 20) {
		*(*int32)(unsafe.Add(a, uint32(K+8))) = aA + a5 + 20
		L = aA + (bO + 12)
		goto aP
	}
e:
	goto aM
aN:
	m.StepsLeft = d - 1
	d9 = Fn9069(m, az, 20, 4)
	a = m.M
	d = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aR
	}
	bQ = d9
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(a4)
	ec = 51
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ec)
	eG = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = eG
	bR = L
	goto d
aj:
	m.G0 = c + 96
	m.StepsLeft = d
	return bT
}
func Fn9339(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cM, cN, cO, cP, cQ, B, cR, cS, cT, cU, cV, cW, cX, cY, d int32
	var e, by, bz, g, h, i, j, cZ, c0, c1, c2, c3, c4, c5, k, c6 int32
	var c7, bA, H, c, c8, a6, ai, c9, da, db, dc, Q, aj, ak, R, S int32
	var dd, bB, bC, de, df, dg, dh, di, bD, dj, dk, al, am, dl, dm, dn int32
	var do, dp, dq, dr, bE, ds, dt, bF, bG, du, bH, dv, dw, dx, bI, dy int32
	var bJ, dz, dA, dB, dC, dD, dE, bK, dF, dG, dH, dI, dJ, an, ao, ap int32
	var aq, dK, bL, dL, dM, l, I, a7, a8, a9, ba, dN, dO, dP, dQ, dR int32
	var T, ar, as, at, U, dS, bM, dT, dU, dV, dW, dX, bN, dY, dZ, au int32
	var av, d0, d1, d2, d3, d4, d5, d6, bO, d7, d8, bP, bQ, d9, bR, ea int32
	var eb, ec, bS, ed, bT, ee, ef, eg, eh, ei, ej, bU, ek, el, em, en int32
	var eo, aw, ax, ay, az, aA, ep, eq, er, q, bV, bW, bX, bY, bZ, b0 int32
	var es, et, eu, ev, b1, ew, V, aB, aC, aD, aE, W, ex, b2, ey, ez int32
	var eA, eB, eC, b3, eD, eE, aF, aG, eF, eG, eH, eI, eJ, eK, eL, b4 int32
	var eM, eN, b5, b6, eO, b7, eP, eQ, eR, b8, eS, b9, eT, eU, eV, eW int32
	var eX, eY, ca, eZ, e0, e1, e2, e3, e4, e5, aH, aI, aJ, X, aK, aL int32
	var e6, e7, e8, e9, fa, fb, C, fc, fd, fe, ff, fg, fh, fi, r, Y int32
	var cb, J, G, bb, bc, fj, fk, fl, fm, fn, fo, fp, K, fq, fr, bd int32
	var cc, n, fs, aM, aN, ft, cd, fu, fv, ce, aO, D, fw, fx, L, cf int32
	var cg, aP, be, bf, fy, fz, ch, fA, ci, bg, f, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, cj, fK, ck, cl, fL, fM, fN, cm, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, bh, bi, bj, fX, cn, fY, fZ, f0, f1, f2, f3 int32
	var f4, co, f5, f6, f7, f8, f9, ga, gb, cp, gc, gd, N, bk, ge, cq int32
	var gf, gg, gh, gi, gj, gk, gl, gm, cr, gn, gp, gq, gr, gs, gt, gu int32
	var cs, ct, cu, gv, cv, gw, gx, gy, gz, gA, gB, gC, cw, gD, gE, gF int32
	var gG, gH, gI, gJ, cx, gK, gL, O, bl, gM, cy, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, cz, gV, gW, gX, gY, gZ, g0, g1, Z, aa, ab, ac, g2 int32
	var g3, g4, g5, g6, g7, E, g8, g9, ha, hb, hc, o, P, bm, bn, bo int32
	var bp, bq, hd, he, hf, hg, hh, ad, aQ, aR, aS, ae, hi, cA, hj, hk int32
	var hl, hm, hn, cB, ho, hp, aT, aU, hq, hr, hs, ht, hu, hv, hw, cC int32
	var hx, hy, cD, cE, hz, cF, hA, hB, hC, cG, hD, cH, hE, hF, hG, hH int32
	var hI, hJ, cI, hK, hL, hM, hN, hO, aV, aW, aX, aY, aZ, hP, hQ, hR int32
	var s, af, a0, a1, a2, a3, a4, hS, br, hT, hU, bs, cJ, bt, bu, bv int32
	var hV, hW, hX, t, u, v, w, x, y, z, A, hY, hZ, h0, h1, h2 int32
	var h3, F, h4, h5, h6 int32
	var h7, h8, h9, ia, a5, cK, bw, ib, ag, bx, cL, ah, ic int64
	_, _ = gf, gN
	p = 0
	cM = m.G1
	if cM == 2 {
		goto n
	}
	d = l0
	e = l1
	by = p
	bz = p
	g = p
	h = p
	i = p
	j = p
o:
	cZ = m.G1
	if cZ == 2 {
		goto p
	}
	k = p
q:
	c6 = m.G1
	if c6 == 0 {
		goto r
	}
	H = by
	c = bz
s:
	c8 = m.G1
	if c8 == 0 {
		goto t
	}
	Q = e
	aj = H
	ak = g
	R = h
	S = i
u:
	dd = m.G1
	bB = 0
	if base.B2i32(dd == bB)|base.B2i32(k == bB) != 0 {
		goto v
	}
w:
	dJ = m.G1
	if dJ == 0 {
		goto x
	}
	an = d
	ao = Q
	ap = aj
	aq = ak
y:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	dM = m.G1
	if dM == 0 {
		goto b
	}
	l = an
	I = ao
	a7 = ap
	a8 = aq
	a9 = R
	ba = S
f:
	dN = m.G1
	if dN == 0 {
		goto B
	}
	T = a7
	ar = a8
	as = a9
	at = ba
	U = j
C:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	aw = l
	ax = T
	ay = ar
	az = as
	aA = at
G:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	er = m.G1
	if er == 0 {
		goto b
	}
	q = aw
	bV = I
	bW = ax
	bX = ay
	bY = az
	bZ = aA
	b0 = U
J:
	es = m.G1
	if es == 0 {
		goto K
	}
	V = bV
	aB = bW
	aC = bX
	aD = bY
	aE = bZ
	W = b0
L:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	e3 = m.G1
	if e3 == 0 {
		goto O
	}
	aH = q
	aI = V
	aJ = aB
	X = aC
	aK = aD
	aL = aE
P:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	hc = m.G1
	if hc == 0 {
		goto b
	}
	o = aH
	P = aI
	bm = aJ
	bn = X
	bo = aK
	bp = aL
	bq = W
g:
	hd = m.G1
	if hd == 0 {
		goto S
	}
	ad = bm
	aQ = bn
	aR = bo
	aS = bp
	ae = bq
T:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(k == 6) != 0 {
		goto U
	}
V:
	hO = m.G1
	if hO == 0 {
		goto W
	}
	aV = o
	aW = ad
	aX = aQ
	aY = aR
	aZ = aS
X:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(k == 7) != 0 {
		goto Y
	}
Z:
	hR = m.G1
	if hR == 0 {
		goto b
	}
	s = aV
	af = P
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = ae
d:
	hS = m.G1
	if hS == 0 {
		goto aa
	}
	bs = s
	cJ = a0
	bt = a1
	bu = a2
	bv = a3
ab:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(k == 8) != 0 {
		goto ac
	}
b:
	hX = m.G1
	if hX == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
n:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 32
	cQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+28))
	d = cR
	e = cS
	by = cT
	bz = cU
	g = cV
	h = cW
	i = cX
	j = cY
	goto o
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = A
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = z
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 32
	m.StepsLeft = b
	return
p:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	k = c5
	goto q
r:
	c7 = m.G0
	bA = c7 - 48
	m.G0 = bA
	H = e - 90
	c = bA
	goto s
t:
	switch H {
	case 0:
		o = d
		P = e
		bm = H
		bn = g
		bo = h
		bp = i
		bq = j
		goto g
	case 1, 2, 3, 4, 5, 6:
		s = d
		af = e
		a0 = H
		a1 = g
		a2 = h
		a3 = i
		a4 = j
		goto d
	case 7:
		l = d
		I = e
		a7 = H
		a8 = g
		a9 = h
		ba = i
		goto f
	default:
	}
	a6 = e - 132
	switch a6 {
	case 0:
		goto af
	case 1, 2:
		s = d
		af = e
		a0 = a6
		a1 = g
		a2 = h
		a3 = i
		a4 = j
		goto d
	case 3:
		l = d
		I = e
		a7 = a6
		a8 = g
		a9 = h
		ba = i
		goto f
	default:
	}
	ai = e - 281
	switch ai {
	case 0:
		o = d
		P = e
		bm = ai
		bn = g
		bo = h
		bp = i
		bq = j
		goto g
	case 1:
		q = d
		bV = e
		bW = ai
		bX = g
		bY = h
		bZ = i
		b0 = j
		goto J
	default:
		s = d
		af = e
		a0 = ai
		a1 = g
		a2 = h
		a3 = i
		a4 = j
		goto d
	}
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	da = *(*int32)(unsafe.Add(a, uint32(d+192)))
	db = *(*int32)(unsafe.Add(a, uint32(d+184)))
	dc = *(*int32)(unsafe.Add(a, uint32(d+188)))
	Q = dc
	aj = c9
	ak = c + 40
	R = da
	S = db
	goto u
v:
	bC = 0
	de = m.G1
	if de == 2 {
		goto ag
	}
	al = ak
	am = S
ah:
	dl = m.G1
	if dl == 2 {
		goto ai
	}
	bE = bC
aj:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto ak
	}
	bF = base.B2i32(4294967125 < uint32(am-171))
al:
	if bF != 0 {
		goto am
	}
	bG = 1
an:
	if bG != 0 {
		goto ao
	}
ap:
	dx = m.G1
	if dx == 0 {
		goto aq
	}
h:
	dI = m.G1
	if dI == 1 {
		t = d
		u = Q
		v = aj
		w = ak
		x = R
		y = S
		z = j
		A = 0
		goto a
	}
	goto w
ag:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bD)))
	dk = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	al = dj
	am = dk
	goto ah
ar:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = al
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = am
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto h
ai:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bE = dr
	goto aj
ak:
	bF = bC
	goto al
am:
	bG = ds
	goto an
ao:
	du = m.G1
	bH = 0
	if base.B2i32(du == bH)|base.B2i32(bE == bH) != 0 {
		goto as
	}
at:
	dw = m.G1
	if dw == 0 {
		goto au
	}
	goto ap
as:
	m.StepsLeft = b - 1
	Fn9640(m, 16979541, 16906655, 723, 16858389)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto ar
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bI = am << 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+uint32(_consts[90]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+uint32(_consts[91]))))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dy - bJ
	*(*int32)(unsafe.Add(a, uint32(al))) = bJ + 18098688
	goto h
x:
	h7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = h7
	an = d + 276
	ao = R - Q
	ap = Q - aj
	aq = d + 4
	goto y
z:
	m.StepsLeft = b - 1
	Fn9118(m, aq, an, ap, ao, 132, c)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dL = m.G1
	if dL == bL {
		t = an
		u = ao
		v = ap
		w = aq
		x = R
		y = S
		z = j
		A = bL
		goto a
	}
	goto A
B:
	dO = *(*int32)(unsafe.Add(a, uint32(l+172)))
	dP = *(*int32)(unsafe.Add(a, uint32(l+204)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l+196)))
	dR = *(*int32)(unsafe.Add(a, uint32(l+200)))
	T = dR
	ar = dP
	as = dO
	at = c + 40
	U = dQ
	goto C
D:
	bM = 0
	dT = m.G1
	if dT == 2 {
		goto av
	}
	au = at
	av = U
aw:
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	bO = bM
ay:
	d7 = m.G1
	d8 = m.G1
	if d8 != 0 {
		goto az
	}
	bP = base.B2i32(4294967125 < uint32(av-171))
aA:
	if bP != 0 {
		goto aB
	}
	bQ = 1
aC:
	if bQ != 0 {
		goto aD
	}
aE:
	ec = m.G1
	if ec == 0 {
		goto aF
	}
i:
	en = m.G1
	if en == 1 {
		t = l
		u = I
		v = T
		w = ar
		x = as
		y = at
		z = U
		A = 2
		goto a
	}
	goto E
av:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 8
	dX = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	au = dY
	av = dZ
	goto aw
aG:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = av
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	goto i
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bO = d6
	goto ay
az:
	bP = bM
	goto aA
aB:
	bQ = d7
	goto aC
aD:
	d9 = m.G1
	bR = 0
	if base.B2i32(d9 == bR)|base.B2i32(bO == bR) != 0 {
		goto aH
	}
aI:
	eb = m.G1
	if eb == 0 {
		goto aJ
	}
	goto aE
aH:
	m.StepsLeft = b - 1
	Fn9640(m, 16979541, 16906655, 723, 16858389)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aG
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bS = av << 1
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+uint32(_consts[90]))))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+uint32(_consts[91]))))
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ed - bT
	*(*int32)(unsafe.Add(a, uint32(au))) = bT + 18098688
	goto i
F:
	h8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h8
	aw = l + 276
	ax = ar - T
	ay = c + 8
	az = T - as
	aA = l + 4
	goto G
H:
	m.StepsLeft = b - 1
	Fn9118(m, aA, aw, az, ax, I, ay)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		t = aw
		u = I
		v = ax
		w = ay
		x = az
		y = aA
		z = U
		A = 3
		goto a
	}
	goto I
K:
	et = *(*int32)(unsafe.Add(a, uint32(q+172)))
	eu = *(*int32)(unsafe.Add(a, uint32(q+192)))
	ev = *(*int32)(unsafe.Add(a, uint32(q+196)))
	b1 = q + 188
	ew = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = ew
	aB = et
	aC = b1
	aD = eu
	aE = c + 32
	W = ev
	goto L
M:
	b2 = 0
	ey = m.G1
	if ey == 2 {
		goto aK
	}
	aF = aE
	aG = W
aL:
	eF = m.G1
	if eF == 2 {
		goto aM
	}
	b4 = b2
aN:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto aO
	}
	b5 = base.B2i32(4294967125 < uint32(aG-171))
aP:
	if b5 != 0 {
		goto aQ
	}
	b6 = 1
aR:
	if b6 != 0 {
		goto aS
	}
aT:
	eR = m.G1
	if eR == 0 {
		goto aU
	}
j:
	e2 = m.G1
	if e2 == 1 {
		t = q
		u = V
		v = aB
		w = aC
		x = aD
		y = aE
		z = W
		A = 4
		goto a
	}
	goto N
aK:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(b3)))
	eE = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aF = eD
	aG = eE
	goto aL
aV:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aF
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = aG
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 8
	goto j
aM:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	b4 = eL
	goto aN
aO:
	b5 = b2
	goto aP
aQ:
	b6 = eM
	goto aR
aS:
	eO = m.G1
	b7 = 0
	if base.B2i32(eO == b7)|base.B2i32(b4 == b7) != 0 {
		goto aW
	}
aX:
	eQ = m.G1
	if eQ == 0 {
		goto aY
	}
	goto aT
aW:
	m.StepsLeft = b - 1
	Fn9640(m, 16979541, 16906655, 723, 16858389)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto aV
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	b8 = aG << 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+uint32(_consts[90]))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+uint32(_consts[91]))))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eS - b9
	*(*int32)(unsafe.Add(a, uint32(aF))) = b9 + 18098688
	goto j
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	h9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h9
	aH = q + 276
	aI = aD - V
	aJ = V - aB
	X = e5
	aK = c + 16
	aL = q + 4
	goto P
Q:
	e7 = m.G1
	if e7 == 2 {
		goto aZ
	}
	r = aL
	Y = aK
	cb = p
	J = 282
	G = aH
	bb = aJ
	bc = aI
	a5 = 0
a0:
	fj = m.G1
	if fj == 2 {
		goto a1
	}
	K = p
a2:
	fq = m.G1
	if fq == 0 {
		goto a3
	}
	cc = X
	n = cb
a4:
	fs = m.G1
	if fs == 0 {
		goto a5
	}
	aM = Y
	aN = J
	bw = a5
a6:
	ft = m.G1
	cd = 0
	if base.B2i32(ft == cd)|base.B2i32(K == cd) != 0 {
		goto a7
	}
a8:
	fv = m.G1
	if fv == 0 {
		goto a9
	}
	aO = aM
	D = aN
	ag = bw
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	bf = aO
bc:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(K == 1) != 0 {
		goto bd
	}
	ci = r
be:
	bg = bf
	f = ci
bf:
	fB = m.G1
	if fB == 0 {
		goto bg
	}
bh:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(K == 2) != 0 {
		goto bi
	}
bj:
	fW = m.G1
	if fW == 0 {
		goto bk
	}
	bh = f
	bi = bg
	bj = D
	bx = ag
bl:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(K == 3) != 0 {
		goto bm
	}
bn:
	gu = m.G1
	if gu == 0 {
		goto bo
	}
	cs = bh
	ct = bi
	cu = bj
	cL = bx
bp:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(K == 4) != 0 {
		goto bq
	}
br:
	g1 = m.G1
	if g1 == 0 {
		goto bs
	}
k:
	hb = m.G1
	if hb == 1 {
		t = aH
		u = aI
		v = aJ
		w = X
		x = aK
		y = aL
		z = W
		A = 5
		goto a
	}
	goto R
aZ:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 36
	fb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	fd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ia = *(*int64)(unsafe.Add(a, uint32(C)+28))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+20))
	r = fc
	Y = fi
	cb = fg
	J = ff
	G = fh
	bb = fd
	bc = fe
	a5 = ia
	goto a0
c:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = ac
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(E)+28)) = ah
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 36
	goto k
a1:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	K = fp
	goto a2
a3:
	fr = m.G0
	bd = fr - 48
	m.G0 = bd
	*(*uint8)(unsafe.Add(a, uint32(bd)+47)) = uint8(X)
	cc = base.B2i32(331 <= uint32(J))
	n = bd
	goto a4
a5:
	if cc != 0 {
		bh = r
		bi = Y
		bj = J
		bx = a5
		goto bl
	}
	if J != 282 {
		cs = r
		ct = Y
		cu = J
		cL = a5
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 1
	cK = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 47
	aM = n + 16
	aN = n + 8
	bw = cK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn9116(m, aN, r, 18086904, aM, 2)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		Z = r
		aa = aM
		ab = aN
		ah = bw
		ac = 0
		goto c
	}
	goto a8
a9:
	ib = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = base.B2i32(ce == 0)
	D = ce
	ag = ib
	goto ba
bb:
	if aO != 0 {
		be = aO
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(D+4)))
	L = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cf = fx - L
	cg = L + D
	aP = (-12 - cg) & 3
	if uint32(cf) < uint32(aP) {
		be = L
		goto e
	}
	if uint32(cf-aP) < 24 {
		be = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aP + L + 24
	bg = L
	f = aP + (cg + 12)
	goto bf
e:
	bf = be
	goto bc
bd:
	m.StepsLeft = b - 1
	fz = Fn9069(m, r, 24, 4)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fA = m.G1
	if fA == ch {
		Z = r
		aa = bf
		ab = D
		ah = ag
		ac = ch
		goto c
	}
	ci = fz
	goto be
bg:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 282
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto bh
bi:
	fD = m.G1
	if fD == 2 {
		goto bt
	}
	cj = 0
bu:
	fK = m.G1
	if fK == 0 {
		goto bv
	}
bw:
	fN = m.G1
	cm = 0
	if base.B2i32(fN == cm)|base.B2i32(cj == cm) != 0 {
		goto bx
	}
by:
	fP = m.G1
	if fP == 0 {
		goto bz
	}
l:
	fV = m.G1
	if fV == 1 {
		Z = f
		aa = bg
		ab = D
		ah = ag
		ac = 2
		goto c
	}
	goto bj
bA:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	goto l
bt:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cj = fJ
	goto bu
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if ck == -1 {
		goto bw
	}
	cl = G + 4
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fL == 0 {
		goto bB
	}
	fM = *(*int32)(unsafe.Add(a, uint32(G+8)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = f
bC:
	*(*int32)(unsafe.Add(a, uint32(G))) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = f
	goto l
bB:
	*(*int32)(unsafe.Add(a, uint32(cl))) = f
	goto bC
bx:
	m.StepsLeft = b - 1
	Fn9068(m)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bA
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = n + 48
	goto k
bm:
	cn = 0
	fY = m.G1
	if fY == 2 {
		goto bD
	}
	co = cn
bE:
	f5 = m.G1
	if f5 == 2 {
		goto bF
	}
	cp = cn
bG:
	gc = m.G1
	if gc == 0 {
		goto bH
	}
	bk = co
bI:
	ge = m.G1
	cq = 0
	if base.B2i32(ge == cq)|base.B2i32(cp == cq) != 0 {
		goto bJ
	}
bK:
	gh = m.G1
	if gh == 0 {
		goto bL
	}
bM:
	gt = m.G1
	if gt == 1 {
		Z = bh
		aa = bi
		ab = bj
		ah = bx
		ac = 3
		goto c
	}
	goto bn
bD:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	co = f4
	goto bE
bN:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + cr
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bk
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + cr
	goto bM
bF:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cp = gb
	goto bG
bH:
	gd = m.G0
	N = gd - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 16838749
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 16907007
	*(*int32)(unsafe.Add(a, uint32(N))) = 16946479
	bk = N
	goto bI
bJ:
	m.StepsLeft = b - 1
	gf = Fn9710(m, 18698112, 17008085, bk)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bN
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	cv = 0
	gw = m.G1
	if gw == 2 {
		goto bO
	}
	cw = cv
bP:
	gD = m.G1
	if gD == 2 {
		goto bQ
	}
	cx = cv
bR:
	gK = m.G1
	if gK == 0 {
		goto bS
	}
	bl = cw
bT:
	gM = m.G1
	cy = 0
	if base.B2i32(gM == cy)|base.B2i32(cx == cy) != 0 {
		goto bU
	}
bV:
	gP = m.G1
	if gP == 0 {
		goto bW
	}
bX:
	g0 = m.G1
	if g0 == 1 {
		Z = cs
		aa = ct
		ab = cu
		ah = cL
		ac = 4
		goto c
	}
	goto br
bO:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cw = gC
	goto bP
bY:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + cz
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = bl
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + cz
	goto bX
bQ:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cx = gJ
	goto bR
bS:
	gL = m.G0
	O = gL - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 16838749
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 16907007
	*(*int32)(unsafe.Add(a, uint32(O))) = 16872555
	bl = O
	goto bT
bU:
	m.StepsLeft = b - 1
	gN = Fn9710(m, 18698112, 17008085, bl)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto bY
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	he = *(*int32)(unsafe.Add(a, uint32(o+172)))
	hf = *(*int32)(unsafe.Add(a, uint32(o+204)))
	hg = *(*int32)(unsafe.Add(a, uint32(o+196)))
	hh = *(*int32)(unsafe.Add(a, uint32(o+200)))
	ad = hh
	aQ = hf
	aR = he
	aS = c + 40
	ae = hg
	goto T
U:
	cA = 0
	hj = m.G1
	if hj == 2 {
		goto bZ
	}
	aT = aS
	aU = ae
b0:
	hq = m.G1
	if hq == 2 {
		goto b1
	}
	cC = cA
b2:
	hx = m.G1
	hy = m.G1
	if hy != 0 {
		goto b3
	}
	cD = base.B2i32(4294967125 < uint32(aU-171))
b4:
	if cD != 0 {
		goto b5
	}
	cE = 1
b6:
	if cE != 0 {
		goto b7
	}
b8:
	hC = m.G1
	if hC == 0 {
		goto b9
	}
m:
	hN = m.G1
	if hN == 1 {
		t = o
		u = P
		v = ad
		w = aQ
		x = aR
		y = aS
		z = ae
		A = 6
		goto a
	}
	goto V
bZ:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 8
	hn = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(cB)))
	hp = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aT = ho
	aU = hp
	goto b0
ca:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aT
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aU
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 8
	goto m
b1:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	cC = hw
	goto b2
b3:
	cD = cA
	goto b4
b5:
	cE = hx
	goto b6
b7:
	hz = m.G1
	cF = 0
	if base.B2i32(hz == cF)|base.B2i32(cC == cF) != 0 {
		goto cb
	}
cc:
	hB = m.G1
	if hB == 0 {
		goto cd
	}
	goto b8
cb:
	m.StepsLeft = b - 1
	Fn9640(m, 16979541, 16906655, 723, 16858389)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto ca
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	cG = aU << 1
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+uint32(_consts[90]))))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+uint32(_consts[91]))))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = hD - cH
	*(*int32)(unsafe.Add(a, uint32(aT))) = cH + 18098688
	goto m
W:
	ic = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ic
	aV = o + 276
	aW = aQ - ad
	aX = c + 24
	aY = ad - aR
	aZ = o + 4
	goto X
Y:
	m.StepsLeft = b - 1
	Fn9118(m, aZ, aV, aY, aW, P, aX)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		t = aV
		u = P
		v = aW
		w = aX
		x = aY
		y = aZ
		z = ae
		A = 7
		goto a
	}
	goto Z
aa:
	br = *(*int32)(unsafe.Add(a, uint32(s+188)))
	hT = *(*int32)(unsafe.Add(a, uint32(s+172)))
	hU = *(*int32)(unsafe.Add(a, uint32(s+192)))
	bs = hU - br
	cJ = br
	bt = s + 4
	bu = s + 276
	bv = br - hT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn9114(m, bt, bu, bv, bs, af)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		t = bs
		u = af
		v = cJ
		w = bt
		x = bu
		y = bv
		z = a4
		A = 8
		goto a
	}
	goto b
ad:
	m.G0 = c + 48
	goto ae
}
