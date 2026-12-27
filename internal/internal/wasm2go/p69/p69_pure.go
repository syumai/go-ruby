package p69

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p59"
	"unsafe"
)

func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ho, hp, hq, hr, hs, w, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, X, I, J, A, x, da, eH, bB, am, P, eI, K int32
	var eJ, hG, hH, hI, hJ, hK, hL, hM, c, hN, hO, bC, eK, bD, z, D int32
	var hP, eL, eM, eN, db, hQ, aK, bE, hR, eO, hS, eP, hT, hU, dc, hV int32
	var bF, hW, eQ, hX, eR, hY, eS, Q, bG, eT, hZ, eU, dd, aL, h0, bH int32
	var h1, an, E, eV, eW, aM, bI, eX, h2, h3, bJ, eY, h4, bK, bL, bM int32
	var Y, eZ, e0, h5, h6, e1, bN, ao, aN, de, bO, ap, aO, h7, aq, Z int32
	var aP, e2, e3, e4, e5, df, e6, ar, e7, h8, aQ, bP, e8, h9, dg, ia int32
	var dh, bQ, bR, di, e9, fa, bS, aR, bT, dj, bU, bV, ib, dk, ic, id int32
	var ie, ig, ih, bW, ii, ij, ik, il, bX, dl, fb, fc, im, in, io, ip int32
	var iq, ir, is, fd, it, iu, iv, dm, dn, iw, fe, ix, iy, ff, iz, iA int32
	var iB, iC, iD, iE, iF, bY, iG, iH, iI, fg, iJ, do, iK, bZ, b0, b1 int32
	var b2, b3, b4, iL, fh, fi, fj, B, aS, R, as, S, at, T, aT, U int32
	var iM, fk, fl, fm, iN, fn, iO, iP, dp, b5, dq, dr, aa, F, ds, r int32
	var b6, iQ, fo, iR, b7, iS, fp, iT, iU, fq, fr, fs, iV, aU, b8, b9 int32
	var ft, iW, aV, dt, aW, au, ca, fu, fv, fw, cb, iX, du, av, fx, cc int32
	var iY, fy, dv, fz, dw, fA, fB, fC, aw, cd, aX, ab, V, ac, ax, ce int32
	var iZ, dx, cf, i0, ay, i1, i2, i3, i4, i5, ad, i6, i7, i8, i9, ja int32
	var jb, jc, dy, aY, dz, fD, fE, cg, ch, jd, je, jf, jg, jh, ji, jj int32
	var ci, jk, jl, fF, cj, ck, jm, jn, cl, jo, fG, fH, jp, jq, aZ, jr int32
	var fI, cm, js, fJ, jt, fK, ju, az, jv, fL, jw, fM, dA, dB, jx, jy int32
	var jz, dC, jA, dD, dE, dF, dG, dH, jB, jC, jD, jE, jF, jG, ae, jH int32
	var jI, jJ, fN, jK, fO, aA, a0, a1, jL, fP, jM, dI, jN, cn, jO, jP int32
	var jQ, jR, jS, a2, jT, jU, jV, jW, jX, co, cp, a3, fQ, fR, jY, jZ int32
	var j0, j1, j2, j3, j4, dJ, j5, j6, dK, fS, dL, dM, j7, fT, fU, j8 int32
	var j9, a4, ka, dN, kb, kc, fV, kd, ke, kf, fW, fX, fY, fZ, kg, kh int32
	var ki, kj, kk, kl, a5, km, kn, ko, f0, kp, a6, kq, dO, kr, f1, f2 int32
	var f3, ks, kt, a7, ku, f4, kv, kw, kx, dP, ky, dQ, kz, kA, cq, kB int32
	var kC, kD, f5, s, cr, af, W, t, u, q, v, C, kE, cs, kF, kG int32
	var a8, kH, f6, kI, kJ, kK, dR, kL, dS, kM, kN, ct, kO, kP, kQ, f7 int32
	var f8, kR, cu, kS, f9, kT, kU, cv, a9, kV, dT, ba, cw, kW, ga, gb int32
	var cx, kX, cy, dU, kY, gc, dV, dW, gd, ge, cz, bb, cA, L, aB, kZ int32
	var dX, cB, k0, aC, k1, k2, k3, k4, k5, ag, k6, k7, k8, k9, la, lb int32
	var lc, dY, bc, dZ, gf, gg, cC, cD, ld, le, lf, lg, lh, li, lj, cE int32
	var lk, ll, gh, cF, cG, lm, ln, cH, lo, gi, gj, lp, lq, bd, lr, gk int32
	var cI, ls, gl, lt, gm, lu, aD, lv, gn, lw, gp, d0, d1, lx, ly, lz int32
	var d2, lA, d3, d4, d5, d6, d7, lB, lC, lD, lE, lF, lG, ah, lH, lI int32
	var lJ, gq, lK, gr, aE, gs, be, lL, gt, gu, gv, lM, d8, bf, lN, cJ int32
	var lO, lP, lQ, lR, lS, bg, lT, lU, lV, lW, lX, cK, cL, bh, gw, gx int32
	var lY, lZ, l5, l6, l7, l8, l9, d9, ma, mb, ea, gy, eb, ec, mc, gz int32
	var gA, md, me, bi, mf, ed, mg, mh, gB, mi, mj, mk, gC, gD, gE, gF int32
	var ml, mm, mn, mo, mp, mq, bj, mr, ms, mt, gG, mu, bk, mv, ee, mw int32
	var gH, gI, gJ, mx, my, bl, mz, gK, mA, mB, mC, ef, mD, eg, mE, mF int32
	var cM, mG, mH, mI, gL, cN, aF, ai, aj, N, G, mJ, cO, mK, gM, mL int32
	var mM, cP, cQ, gN, cR, bm, mN, gO, gP, eh, cS, ei, mO, gQ, ej, ek int32
	var gR, gS, bn, cT, O, cU, aG, mP, gT, cV, mQ, aH, mR, mS, mT, mU int32
	var mV, ak, mW, mX, mY, mZ, m0, m1, m2, el, bo, em, gU, gV, cW, cX int32
	var m3, m4, m5, m6, m7, m8, m9, cY, na, nb, gW, cZ, c0, nc, nd, c1 int32
	var ne, gX, gY, nf, ng, bp, nh, gZ, c2, ni, g0, nj, g1, nk, aI, nl int32
	var g2, nm, g3, en, eo, nn, no, np, ep, nq, eq, er, es, et, eu, nr int32
	var ns, nt, nu, nv, nw, al, nx, ny, nz, g4, nA, g5, aJ, bq, nB, g6 int32
	var nC, ev, nD, c3, nE, nF, nG, nH, nI, br, nJ, nK, nL, nM, nN, c4 int32
	var c5, bs, g7, g8, nO, nP, nQ, nR, nS, nT, nU, ew, nV, nW, ex, g9 int32
	var ey, ez, nX, ha, hb, nY, nZ, bt, n0, eA, n1, n2, hc, n3, n4, n5 int32
	var hd, he, hf, hg, n6, n7, n8, n9, oa, ob, bu, oc, od, oe, hh, of int32
	var bv, og, eB, oh, hi, hj, hk, oi, oj, bw, ok, hl, ol, om, on, eC int32
	var oo, eD, op, oq, c6, or, os, ot, hm, c7, c8, bx, by, bz, ou, c9 int32
	var ov, ow, bA, ox, hn, oy, oz, oA, eE, oB, eF, oC, oD, eG, oE, oF int32
	var oG, oH, d, e, f, g, h, i, j, k, l, n, o, p, oI, oJ int32
	var oK, oL, oM, oN, y, oO, oP, oQ int32
	_ = oF
	H = 0
	ho = m.G1
	if ho == 2 {
		goto J
	}
	X = l0
	I = l1
	J = l2
	A = l3
	x = l4
	da = H
	eH = H
	bB = H
	am = H
	P = H
	eI = H
	K = H
	eJ = H
K:
	hG = m.G1
	if hG == 2 {
		goto L
	}
	c = H
M:
	hN = m.G1
	if hN == 0 {
		goto N
	}
	bD = eH
	z = eI
	D = eJ
O:
	hP = m.G1
	if hP == 0 {
		goto P
	}
	aK = da
	bE = bD
Q:
	hR = m.G1
	if aK != 0 {
		goto R
	}
	eO = 1
S:
	if eO != 0 {
		goto T
	}
	bF = aK
U:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(c == 1) != 0 {
		goto V
	}
	eS = J
W:
	Q = eS
	bG = bF
	eT = bE
X:
	hZ = m.G1
	if hZ == 0 {
		goto Y
	}
	dd = eT
	aL = bB
Z:
	h0 = m.G1
	if h0 == 0 {
		goto aa
	}
	bN = I
	ao = Q
	aN = A
	de = bG
	bO = dd
	ap = aL
	aO = am
ab:
	h7 = m.G1
	if h7 == 0 {
		goto ac
	}
	bS = bN
	aR = ao
	bT = de
	dj = bO
	bU = P
	bV = K
ad:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(c == 2) != 0 {
		goto ae
	}
	do = dj
af:
	iK = m.G1
	if iK == 0 {
		goto ag
	}
	bZ = bS
	b0 = aR
	b1 = bT
	b2 = do
	b3 = bU
	b4 = bV
c:
	iL = m.G1
	if iL == 0 {
		goto ah
	}
	fh = bZ
	fi = aN
	fj = b2
ai:
	B = fh
	aS = b0
	R = fi
	as = b1
	S = fj
	at = ap
	T = aO
	aT = b3
	U = b4
b:
	iM = m.G1
	if iM == 0 {
		goto aj
	}
	aa = B
	F = aS
	ds = R
	r = S
	b6 = at
ak:
	iQ = m.G1
	if iQ == 0 {
		goto al
	}
	aw = aa
	cd = F
	aX = ds
	ab = as
	V = b6
	ac = T
	ax = aT
	ce = U
am:
	iZ = m.G1
	if iZ == 0 {
		goto an
	}
	cf = ce
ao:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 3) != 0 {
		goto ap
	}
	fO = aX
aq:
	aA = fO
	a0 = cf
	a1 = D
ar:
	jL = m.G1
	if jL == 0 {
		goto as
	}
	dI = cd
at:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(c == 4) != 0 {
		goto au
	}
	a6 = aA
av:
	kq = m.G1
	if kq == 0 {
		goto aw
	}
	a7 = dI
ax:
	ku = m.G1
	if a7 != 0 {
		goto ay
	}
	f4 = 1
az:
	if f4 != 0 {
		goto aA
	}
	dQ = a7
aB:
	kz = m.G1
	if kz == 0 {
		goto aC
	}
	cq = dQ
aD:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 6) != 0 {
		goto aE
	}
	f5 = cq
aF:
	s = aw
	cr = f5
	af = a6
	W = ab
	t = V
	u = ac
	q = ax
	v = a0
	C = a1
d:
	kE = m.G1
	if kE != 0 {
		goto aG
	}
	cs = base.B2i32(x == 0)
aH:
	kF = m.G1
	if kF == 0 {
		goto aI
	}
	a8 = cs
aJ:
	kH = m.G1
	if a8 != 0 {
		goto aK
	}
	f6 = 1
aL:
	if f6 != 0 {
		goto aM
	}
	dS = a8
aN:
	kM = m.G1
	if kM == 0 {
		goto aO
	}
	ct = dS
aP:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(c == 8) != 0 {
		goto aQ
	}
	f7 = ct
aR:
	f8 = f7
aS:
	kR = m.G1
	if kR != 0 {
		goto aT
	}
	cu = base.B2i32(r == 2)
aU:
	kS = m.G1
	if kS == 0 {
		goto aV
	}
	cz = cu
	bb = af
	cA = x
	L = W
	aB = r
aW:
	kZ = m.G1
	if kZ == 0 {
		goto aX
	}
	cB = cA
aY:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(c == 9) != 0 {
		goto aZ
	}
	gr = bb
a0:
	aE = gr
	gs = cB
	be = C
a1:
	lL = m.G1
	if lL == 0 {
		goto a2
	}
	d8 = cz
	bf = gs
a3:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(c == 10) != 0 {
		goto a4
	}
	bk = aE
a5:
	mv = m.G1
	if mv == 0 {
		goto a6
	}
	bl = d8
a7:
	mz = m.G1
	if bl != 0 {
		goto a8
	}
	gK = 1
a9:
	if gK != 0 {
		goto ba
	}
	eg = bl
bb:
	mE = m.G1
	if mE == 0 {
		goto bc
	}
	cM = eg
bd:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(c == 12) != 0 {
		goto be
	}
	gL = cM
bf:
	cN = gL
	aF = bk
	ai = bf
	aj = L
	N = aB
	G = be
e:
	mJ = m.G1
	if mJ != 0 {
		goto bg
	}
	cO = base.B2i32(s == 2)
bh:
	mK = m.G1
	if mK == 0 {
		goto bi
	}
	bn = s
	cT = cO
	O = aF
	cU = ai
	aG = aj
bj:
	mP = m.G1
	if mP == 0 {
		goto bk
	}
	cV = cU
bl:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(c == 13) != 0 {
		goto bm
	}
	g5 = bn
bn:
	aJ = g5
	bq = cV
bo:
	nB = m.G1
	if nB == 0 {
		goto bp
	}
	ev = cT
bq:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(c == 14) != 0 {
		goto br
	}
	bv = aJ
bs:
	og = m.G1
	if og == 0 {
		goto bt
	}
	bw = ev
bu:
	ok = m.G1
	if bw != 0 {
		goto bv
	}
	hl = 1
bw:
	if hl != 0 {
		goto bx
	}
	eD = bw
by:
	op = m.G1
	if op == 0 {
		goto bz
	}
	c6 = eD
bA:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(c == 16) != 0 {
		goto bB
	}
	hm = bv
bC:
	c7 = hm
	c8 = c6
	bx = O
	by = bq
	bz = aG
f:
	ou = m.G1
	if ou != 0 {
		goto bD
	}
	c9 = base.B2i32(q == 2)
bE:
	ov = m.G1
	if ov == 0 {
		goto bF
	}
	bA = c8
bG:
	ox = m.G1
	if bA != 0 {
		goto bH
	}
	hn = 1
bI:
	if hn != 0 {
		goto bJ
	}
	eF = bA
bK:
	oC = m.G1
	if oC == 0 {
		goto bL
	}
	eG = c9
bM:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(c == 18) != 0 {
		goto bN
	}
k:
	oH = m.G1
	if oH == 0 {
		goto bO
	}
bP:
	m.StepsLeft = b
	return
J:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 52
	hs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	hu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hz = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(w)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+40))
	hD = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hE = *(*int32)(unsafe.Add(a, uint32(w)+48))
	hF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = ht
	I = hF
	J = hu
	A = hv
	x = hw
	da = hx
	eH = hy
	bB = hz
	am = hA
	P = hB
	eI = hC
	K = hD
	eJ = hE
	goto K
a:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = p
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = o
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 52
	m.StepsLeft = b
	return
L:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	c = hM
	goto M
N:
	hO = m.G0
	bC = hO - 16
	m.G0 = bC
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = eK
	bD = base.B2i32(J == eK)
	z = bC
	D = bC
	goto O
P:
	if bD != 0 {
		db = bD
		goto l
	}
	eL = J & 3
	if eL != 0 {
		db = eL
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	eN = base.B2i32(eM&31 == 5)
	if eM&31 == 5 {
		Q = J
		bG = da
		eT = eN
		goto X
	}
	db = eN
l:
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = hQ
	bE = db
	goto Q
R:
	eO = hR
	goto S
T:
	hS = m.G1
	eP = 0
	if base.B2i32(hS == eP)|base.B2i32(c == eP) != 0 {
		goto bQ
	}
	dc = aK
bR:
	hV = m.G1
	if hV == 0 {
		goto bS
	}
bT:
	bF = dc
	goto U
bQ:
	m.StepsLeft = b - 1
	hT = Fn7829(m, 16810721, 4)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		d = I
		e = J
		f = A
		g = x
		h = aK
		i = bE
		j = bB
		k = am
		l = P
		n = K
		o = D
		p = 0
		goto a
	}
	dc = hT
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[0])) = dc
	goto bT
V:
	eQ = 0
	m.StepsLeft = b - 1
	hX = Fn8516(m, J, bF, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	eR = 1
	hY = m.G1
	if hY == eR {
		d = I
		e = J
		f = A
		g = x
		h = bF
		i = bE
		j = bB
		k = am
		l = P
		n = K
		o = D
		p = eR
		goto a
	}
	eS = hX
	goto W
Y:
	eU = 2
	dd = base.B2i32(I == eU)
	aL = eU
	goto Z
aa:
	if dd == 0 {
		goto bU
	}
	bH = 2
	h1 = base.B2i32(A == bH)
	if A == bH {
		B = Q
		aS = A
		R = bH
		as = h1
		S = bH
		at = aL
		T = am
		aT = P
		U = K
		goto b
	}
	an = Q
	E = A
	eV = aL
	eW = am
bV:
	aM = 2
	bI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aM < bI {
		goto bW
	}
	if bI <= 0 {
		goto bX
	}
	eX = E + 16
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if h2&32 != 0 {
		goto bY
	}
	bJ = eX
bZ:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	h4 = base.B2i32(eY != 39)
	if eY != 39 {
		B = an
		aS = h4
		R = aM
		as = bJ
		S = E
		at = an
		T = E
		aT = P
		U = K
		goto b
	}
	bK = aM
	bL = bJ
	bM = an
	Y = E
g:
	eZ = Y + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if h5&32 != 0 {
		goto b0
	}
	e1 = eZ
b1:
	bN = e0
	ao = e1
	aN = bK
	de = bL
	bO = base.B2i32(e0 <= 0)
	ap = bM
	aO = Y
	goto ab
bU:
	if Q == 2 {
		goto b2
	}
	if A == 2 {
		an = I
		E = Q
		eV = Q
		eW = I
		goto bV
	}
	bK = A
	bL = bG
	bM = Q
	Y = I
	goto g
b2:
	bK = A
	bL = bG
	bM = aL
	Y = I
	goto g
bW:
	bK = aM
	bL = bI
	bM = an
	Y = E
	goto g
bX:
	B = an
	aS = E
	R = aM
	as = bI
	S = E
	at = eV
	T = eW
	aT = P
	U = K
	goto b
bY:
	h3 = *(*int32)(unsafe.Add(a, uint32(eX)))
	bJ = h3
	goto bZ
b0:
	h6 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = h6
	goto b1
ac:
	if bO != 0 {
		bZ = bN
		b0 = ao
		b1 = de
		b2 = bO
		b3 = P
		b4 = K
		goto c
	}
	aq = bN + ao
	Z = ao
	aP = ao
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e3 = e2 - 43
	switch e3 {
	case 0, 2:
		goto b4
	default:
	}
	if 245 < uint32((e2-58)&255) {
		ar = Z
		goto m
	}
	e4 = 1
	e5 = aP + e4
	df = Z + e4
	e6 = base.B2i32(uint32(aq) <= uint32(df))
	if e6 == 0 {
		Z = df
		aP = e5
		goto b3
	}
	bZ = e6
	b0 = df
	b1 = e5
	b2 = e3
	b3 = aq
	b4 = K
	goto c
m:
	e7 = 0
	h8 = base.B2i32(uint32(aq) <= uint32(ar))
	if uint32(aq) <= uint32(ar) {
		dh = e7
		bQ = aq
		bR = h8
		goto n
	}
	aQ = aq - ar
	bP = e7
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bP+ar))))
	h9 = base.B2i32(9 < uint32((e8-48)&255))
	if 9 < uint32((e8-48)&255) {
		dh = bP
		bQ = aQ
		bR = h9
		goto n
	}
	dg = bP + 1
	ia = base.B2i32(aQ != dg)
	if aQ != dg {
		bP = dg
		goto b5
	}
	dh = aQ
	bQ = aQ
	bR = ia
n:
	di = dh + ar
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	fa = base.B2i32(e9 == 0)
	if e9 == 0 {
		bZ = di
		b0 = Z
		b1 = aP
		b2 = fa
		b3 = bQ
		b4 = bR
		goto c
	}
	bS = di - aP
	aR = Z
	bT = aP
	dj = fa
	bU = bQ
	bV = bR
	goto ad
b4:
	ar = Z + 1
	goto m
ae:
	dk = 0
	ic = m.G1
	if ic == 2 {
		goto b6
	}
	bX = aR
	dl = bS
	fb = dk
	fc = dk
b7:
	im = m.G1
	if im == 2 {
		goto b8
	}
	fd = dk
b9:
	it = m.G1
	if it == 0 {
		goto ca
	}
	dm = fb
	dn = fc
cb:
	iw = m.G1
	fe = 0
	if base.B2i32(iw == fe)|base.B2i32(fd == fe) != 0 {
		goto cc
	}
	ff = bX
cd:
	iz = m.G1
	if iz == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iJ = m.G1
	if iJ == 1 {
		d = bS
		e = aR
		f = aN
		g = x
		h = bT
		i = dj
		j = ap
		k = aO
		l = bU
		n = bV
		o = D
		p = 2
		goto a
	}
	do = fg
	goto af
b6:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 16
	ih = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bW)))
	ij = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = ii
	dl = ij
	fb = il
	fc = ik
	goto b7
cf:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dm
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 16
	fg = 0
	goto o
b8:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	fd = is
	goto b9
ca:
	iu = *(*int32)(unsafe.Add(a, _consts[1]))
	iv = *(*int32)(unsafe.Add(a, _consts[2]))
	dm = iv
	dn = iu
	goto cb
cc:
	m.StepsLeft = b - 1
	ix = Fn7417(m, dm, bX, dl, dn)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cf
	}
	ff = ix
	goto cd
ce:
	fg = ff
	goto o
ag:
	B = ap
	aS = aR
	R = aN
	as = bT
	S = do
	at = ap
	T = aO
	aT = bU
	U = bV
	goto b
ah:
	fh = ap
	fi = aO
	fj = aN
	goto ai
aj:
	if B == 2 {
		goto cg
	}
	fk = B + 16
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	fm = base.B2i32(fl&32 == 0)
	if fl&32 == 0 {
		goto ch
	}
	iN = *(*int32)(unsafe.Add(a, uint32(fk)))
	fn = iN
ci:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if iO == 39 {
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 3 <= iP {
		goto p
	}
	dp = R
	b5 = S
	dq = B
	dr = fm
q:
	aa = dp
	F = b5
	ds = base.B2i32(b5 == 2)
	r = dq
	b6 = dr
	goto ak
cg:
	dp = R
	b5 = S
	dq = 2
	dr = at
	goto q
p:
	dp = B
	b5 = R
	dq = S
	dr = fm
	goto q
ch:
	fn = fk
	goto ci
al:
	if ds != 0 {
		fq = as
		goto r
	}
	fo = F + 16
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	b7 = iR & 8192
	if b7 != 0 {
		goto cj
	}
	fp = fo
ck:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if iT == 39 {
		goto cl
	}
	iU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iU <= 2 {
		fq = b7
		goto r
	}
	aU = aa
	b8 = F
	b9 = b7
s:
	ft = b8 + 16
	if b9 != 0 {
		goto cm
	}
	aV = ft
cn:
	dt = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if dt <= 0 {
		goto co
	}
	aW = aV + dt
	au = aV
	ca = 0 - aV
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch fu - 43 {
	case 0, 2:
		goto cq
	default:
	}
	if 245 < uint32((fu-58)&255) {
		goto cr
	}
	fv = 1
	fw = ca - fv
	cb = au + fv
	iX = base.B2i32(uint32(cb) < uint32(aW))
	if uint32(cb) < uint32(aW) {
		au = cb
		ca = fw
		goto cp
	}
	s = aU
	cr = cb
	af = iX
	W = fw
	t = aW
	u = T
	q = 2
	v = U
	C = D
	goto d
r:
	fr = 2
	fs = base.B2i32(aa != fr)
	if fs == 0 {
		goto cs
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = F
	b8 = aa
	b9 = iV & 8192
	goto s
cj:
	iS = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = iS
	goto ck
cl:
	aU = aa
	b8 = F
	b9 = b7
	goto s
cs:
	s = F
	cr = F
	af = fs
	W = fq
	t = b6
	u = T
	q = fr
	v = U
	C = D
	goto d
cm:
	iW = *(*int32)(unsafe.Add(a, uint32(ft)))
	aV = iW
	goto cn
co:
	s = aU
	cr = aV
	af = dt
	W = b9
	t = b6
	u = T
	q = 2
	v = U
	C = D
	goto d
t:
	if uint32(av) < uint32(aW) {
		goto ct
	}
	dw = av
	fA = du
cu:
	fB = ca + dw
	fC = fB + 1
	aw = aU
	cd = au
	aX = fC
	ab = ca
	V = fB
	ac = dw
	ax = fA
	ce = base.B2i32(1023 < uint32(fC))
	goto am
cq:
	du = 0
	av = au + 1
	goto t
cr:
	du = 2
	av = au
	goto t
ct:
	fx = aW - av
	cc = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(cc+av))))
	if 9 < uint32((iY-48)&255) {
		dv = cc
		goto cw
	}
	fy = cc + 1
	if fx != fy {
		cc = fy
		goto cv
	}
	dv = fx
cw:
	if uint32(dv) <= 2 {
		goto cx
	}
	fz = 0
cy:
	dw = dv + av
	fA = fz
	goto cu
cx:
	fz = du
	goto cy
an:
	if ce != 0 {
		cf = z + 12
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	dx = D - (aX+15)&-16
	m.G0 = dx
	aA = dx
	a0 = ce
	a1 = dx
	goto ar
ap:
	ay = 0
	i1 = m.G1
	if i1 == 2 {
		goto cz
	}
	dy = cf
	aY = aX
	dz = ay
	fD = ay
	fE = ay
	cg = ay
	ch = ay
cA:
	jd = m.G1
	if jd == 2 {
		goto cB
	}
	ci = ay
cC:
	jk = m.G1
	if jk == 0 {
		goto cD
	}
	cj = fD
	ck = fE
cE:
	jm = m.G1
	if jm == 0 {
		goto cF
	}
	cl = dy
cG:
	jo = m.G1
	fG = 0
	if base.B2i32(jo == fG)|base.B2i32(ci == fG) != 0 {
		goto cH
	}
cI:
	jq = m.G1
	if jq == 0 {
		goto cJ
	}
	aZ = cl
cK:
	jr = m.G1
	if jr == 0 {
		goto cL
	}
	cm = cj
cM:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(ci == 1) != 0 {
		goto cN
	}
	az = cm
cO:
	jv = m.G1
	if jv == 0 {
		goto cP
	}
	dA = cg
	dB = ch
cQ:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(ci == 2) != 0 {
		goto cR
	}
	dC = aZ
cS:
	jA = m.G1
	if jA == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jK = m.G1
	if jK == 1 {
		d = aw
		e = cd
		f = aX
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = cf
		o = D
		p = 3
		goto a
	}
	fO = fN
	goto aq
cz:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 28
	i5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	jc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dy = i6
	aY = jc
	dz = i7
	fD = i8
	fE = i9
	cg = ja
	ch = jb
	goto cA
h:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = dH
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dD
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = dF
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = dG
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 28
	fN = 0
	goto u
cB:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	ci = jj
	goto cC
cD:
	jl = m.G0
	fF = jl - 16
	m.G0 = fF
	cj = base.B2i32(0 <= aY)
	ck = fF
	goto cE
cF:
	if cj != 0 {
		aZ = dy
		goto cK
	}
	jn = *(*int32)(unsafe.Add(a, _consts[3]))
	cl = jn
	goto cG
cH:
	fH = 0
	m.StepsLeft = b - 1
	Fn3887(m, cl, 16963171, fH)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		dD = cl
		dE = cj
		dF = cg
		dG = ch
		dH = fH
		goto h
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	fI = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = fI
	cm = fI
	goto cM
cN:
	fJ = 0
	m.StepsLeft = b - 1
	jt = Fn4353(m, cm, fJ, 32794, 1610612736, fJ, 16)
	a = m.M
	b = m.StepsLeft
	fK = 1
	ju = m.G1
	if ju == fK {
		dD = aZ
		dE = cm
		dF = cg
		dG = ch
		dH = fK
		goto h
	}
	az = jt
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	fL = az + 12
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(jw)
	fM = az + 4
	*(*int64)(unsafe.Add(a, uint32(fM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = az
	dA = fL
	dB = fM
	goto cQ
cR:
	m.StepsLeft = b - 1
	jy = Fn4485(m, aY)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		dD = aZ
		dE = az
		dF = dA
		dG = dB
		dH = 2
		goto h
	}
	dC = jy
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(az+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(dz)
	m.G0 = ck + 16
	fN = dC
	goto u
as:
	if V != 0 {
		goto cU
	}
cV:
	fP = ab + (aA + ac)
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(jM)
	dI = fP
	goto at
cU:
	base.MemoryCopy(m, aA, cd, V)
	goto cV
au:
	cn = 0
	jO = m.G1
	if jO == 2 {
		goto cW
	}
	co = aA
	cp = 10
	a3 = cn
	fQ = cn
	fR = cn
cX:
	jY = m.G1
	if jY == 2 {
		goto cY
	}
	dJ = cn
cZ:
	j5 = m.G1
	if j5 == 0 {
		goto c0
	}
	dL = fQ
	dM = fR
c1:
	j7 = m.G1
	fT = 0
	if base.B2i32(j7 == fT)|base.B2i32(dJ == fT) != 0 {
		goto c2
	}
	a4 = cp
c3:
	ka = m.G1
	if ka != 0 {
		goto c4
	}
	dN = base.B2i32(a3 == 0)
c5:
	kb = m.G1
	if kb == 0 {
		goto c6
	}
c7:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(dJ == 1) != 0 {
		goto c8
	}
c9:
	ke = m.G1
	if ke == 0 {
		goto da
	}
v:
	kf = m.G1
	if kf == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kp = m.G1
	if kp == 1 {
		d = aw
		e = dI
		f = aA
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = a0
		o = a1
		p = 4
		goto a
	}
	a6 = f0
	goto av
cW:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 20
	jS = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(a2)))
	jU = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	co = jT
	cp = jX
	a3 = jU
	fQ = jV
	fR = jW
	goto cX
x:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = fZ
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = co
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dM
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	f0 = 0
	goto w
cY:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	dJ = j4
	goto cZ
c0:
	j6 = m.G0
	dK = j6 - 16
	m.G0 = dK
	if a3 != 0 {
		goto dc
	}
	fS = dK + 12
dd:
	dL = dK
	dM = fS
	goto c1
dc:
	fS = 0
	goto dd
c2:
	fU = 0
	m.StepsLeft = b - 1
	j8 = Fn3176(m, co, -1, dM, fU, cp, 7)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		fX = cp
		fY = a3
		fZ = fU
		goto x
	}
	a4 = j8
	goto c3
c4:
	dN = a3
	goto c5
c6:
	if dN != 0 {
		goto v
	}
	if a4 != 2 {
		goto v
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn3935(m, co)
	a = m.M
	b = m.StepsLeft
	fV = 1
	kd = m.G1
	if kd == fV {
		fX = a4
		fY = dN
		fZ = fV
		goto x
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	m.G0 = dL + 16
	if a4 == 2 {
		goto de
	}
	fW = a4
df:
	f0 = fW
	goto w
de:
	fW = 1
	goto df
aw:
	dO = z + 12
	kr = *(*int32)(unsafe.Add(a, uint32(dO)))
	if kr == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = f2
	if f1 == f2 {
		goto y
	}
	f3 = f1 + 4
	ks = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int64)(unsafe.Add(a, uint32(f3))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, ks)
	a = m.M
	b = m.StepsLeft
y:
	kt = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = kt
	goto ax
ay:
	f4 = ku
	goto az
aA:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c == 5) != 0 {
		goto dg
	}
	dP = a7
dh:
	ky = m.G1
	if ky == 0 {
		goto di
	}
dj:
	dQ = dP
	goto aB
dg:
	m.StepsLeft = b - 1
	kw = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		d = aw
		e = a7
		f = a6
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = a0
		o = a1
		p = 5
		goto a
	}
	dP = kw
	goto dh
di:
	*(*int32)(unsafe.Add(a, _consts[5])) = dP
	goto dj
aC:
	m.StepsLeft = b - 1
	kA = Fn7835(m, dQ)
	a = m.M
	b = m.StepsLeft
	cq = kA
	goto aD
aE:
	m.StepsLeft = b - 1
	kC = Fn4667(m, X, cq, a6)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		d = aw
		e = cq
		f = a6
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = a0
		o = a1
		p = 6
		goto a
	}
	f5 = kC
	goto aF
aG:
	cs = cr
	goto aH
aI:
	if cs != 0 {
		f8 = cs
		goto aS
	}
	kG = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = kG
	goto aJ
aK:
	f6 = kH
	goto aL
aM:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(c == 7) != 0 {
		goto dk
	}
	dR = a8
dl:
	kL = m.G1
	if kL == 0 {
		goto dm
	}
dn:
	dS = dR
	goto aN
dk:
	m.StepsLeft = b - 1
	kJ = Fn7829(m, 16906543, 3)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		d = s
		e = a8
		f = af
		g = x
		h = W
		i = r
		j = t
		k = u
		l = q
		n = v
		o = C
		p = 7
		goto a
	}
	dR = kJ
	goto dl
dm:
	*(*int32)(unsafe.Add(a, _consts[6])) = dR
	goto dn
aO:
	m.StepsLeft = b - 1
	kN = Fn7835(m, dS)
	a = m.M
	b = m.StepsLeft
	ct = kN
	goto aP
aQ:
	m.StepsLeft = b - 1
	kP = Fn4667(m, X, ct, 6)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		d = s
		e = ct
		f = af
		g = x
		h = W
		i = r
		j = t
		k = u
		l = q
		n = v
		o = C
		p = 8
		goto a
	}
	f7 = kP
	goto aR
aT:
	cu = f8
	goto aU
aV:
	if cu != 0 {
		cN = cu
		aF = af
		ai = x
		aj = W
		N = r
		G = C
		goto e
	}
	f9 = r + 16
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if kT&32 != 0 {
		goto do
	}
	cv = f9
dp:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kV = base.B2i32(a9 <= 0)
	if a9 <= 0 {
		cN = cv
		aF = a9
		ai = kV
		aj = W
		N = r
		G = C
		goto e
	}
	dT = cv + a9
	ba = cv
	cw = a9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 245 < uint32((kW-58)&255) {
		goto dr
	}
	ga = 1
	gb = cw - ga
	cx = ba + ga
	kX = base.B2i32(uint32(cx) < uint32(dT))
	if uint32(cx) < uint32(dT) {
		ba = cx
		cw = gb
		goto dq
	}
	cN = cx
	aF = gb
	ai = kX
	aj = dT
	N = r
	G = C
	goto e
do:
	kU = *(*int32)(unsafe.Add(a, uint32(f9)))
	cv = kU
	goto dp
dr:
	cy = 0
	dU = cw
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+cy))))
	if 9 < uint32((kY-48)&255) {
		dW = cy
		gd = dU
		goto dt
	}
	gc = 1
	dV = dU - gc
	if dV != 0 {
		cy = cy + gc
		dU = dV
		goto ds
	}
	dW = cw
	gd = dV
dt:
	ge = dW + 1
	cz = ba
	bb = ge
	cA = base.B2i32(1023 < uint32(ge))
	L = dW
	aB = gd
	goto aW
aX:
	if cA != 0 {
		cB = z + 12
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	dX = C - (bb+15)&-16
	m.G0 = dX
	aE = dX
	gs = cA
	be = dX
	goto a1
aZ:
	aC = 0
	k1 = m.G1
	if k1 == 2 {
		goto du
	}
	dY = cB
	bc = bb
	dZ = aC
	gf = aC
	gg = aC
	cC = aC
	cD = aC
dv:
	ld = m.G1
	if ld == 2 {
		goto dw
	}
	cE = aC
dx:
	lk = m.G1
	if lk == 0 {
		goto dy
	}
	cF = gf
	cG = gg
dz:
	lm = m.G1
	if lm == 0 {
		goto dA
	}
	cH = dY
dB:
	lo = m.G1
	gi = 0
	if base.B2i32(lo == gi)|base.B2i32(cE == gi) != 0 {
		goto dC
	}
dD:
	lq = m.G1
	if lq == 0 {
		goto dE
	}
	bd = cH
dF:
	lr = m.G1
	if lr == 0 {
		goto dG
	}
	cI = cF
dH:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(cE == 1) != 0 {
		goto dI
	}
	aD = cI
dJ:
	lv = m.G1
	if lv == 0 {
		goto dK
	}
	d0 = cC
	d1 = cD
dL:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(cE == 2) != 0 {
		goto dM
	}
	d2 = bd
dN:
	lA = m.G1
	if lA == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lK = m.G1
	if lK == 1 {
		d = s
		e = cz
		f = bb
		g = cB
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = C
		p = 9
		goto a
	}
	gr = gq
	goto a0
du:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 28
	k5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	la = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dY = k6
	bc = lc
	dZ = k7
	gf = k8
	gg = k9
	cC = la
	cD = lb
	goto dv
i:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = d7
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = d6
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 28
	gq = 0
	goto z
dw:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	cE = lj
	goto dx
dy:
	ll = m.G0
	gh = ll - 16
	m.G0 = gh
	cF = base.B2i32(0 <= bc)
	cG = gh
	goto dz
dA:
	if cF != 0 {
		bd = dY
		goto dF
	}
	ln = *(*int32)(unsafe.Add(a, _consts[3]))
	cH = ln
	goto dB
dC:
	gj = 0
	m.StepsLeft = b - 1
	Fn3887(m, cH, 16963171, gj)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		d3 = cH
		d4 = cF
		d5 = cC
		d6 = cD
		d7 = gj
		goto i
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	gk = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = gk
	cI = gk
	goto dH
dI:
	gl = 0
	m.StepsLeft = b - 1
	lt = Fn4353(m, cI, gl, 32794, 1610612736, gl, 16)
	a = m.M
	b = m.StepsLeft
	gm = 1
	lu = m.G1
	if lu == gm {
		d3 = bd
		d4 = cI
		d5 = cC
		d6 = cD
		d7 = gm
		goto i
	}
	aD = lt
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	gn = aD + 12
	lw = 0
	*(*uint8)(unsafe.Add(a, uint32(gn))) = uint8(lw)
	gp = aD + 4
	*(*int64)(unsafe.Add(a, uint32(gp))) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = aD
	d0 = gn
	d1 = gp
	goto dL
dM:
	m.StepsLeft = b - 1
	ly = Fn4485(m, bc)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		d3 = bd
		d4 = aD
		d5 = d0
		d6 = d1
		d7 = 2
		goto i
	}
	d2 = ly
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(dZ)
	m.G0 = cG + 16
	gq = d2
	goto z
a2:
	gt = 0
	gu = base.B2i32(L == gt)
	if gu == gt {
		goto dP
	}
dQ:
	gv = aE + L
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(gv))) = uint8(lM)
	d8 = gv
	bf = gu
	goto a3
dP:
	base.MemoryCopy(m, aE, cz, L)
	goto dQ
a4:
	cJ = 0
	lO = m.G1
	if lO == 2 {
		goto dR
	}
	cK = aE
	cL = 10
	bh = cJ
	gw = cJ
	gx = cJ
dS:
	lY = m.G1
	if lY == 2 {
		goto dT
	}
	d9 = cJ
dU:
	ma = m.G1
	if ma == 0 {
		goto dV
	}
	eb = gw
	ec = gx
dW:
	mc = m.G1
	gz = 0
	if base.B2i32(mc == gz)|base.B2i32(d9 == gz) != 0 {
		goto dX
	}
	bi = cL
dY:
	mf = m.G1
	if mf != 0 {
		goto dZ
	}
	ed = base.B2i32(bh == 0)
d0:
	mg = m.G1
	if mg == 0 {
		goto d1
	}
d2:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(d9 == 1) != 0 {
		goto d3
	}
d4:
	mj = m.G1
	if mj == 0 {
		goto d5
	}
A:
	mk = m.G1
	if mk == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mu = m.G1
	if mu == 1 {
		d = s
		e = d8
		f = aE
		g = bf
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = be
		p = 10
		goto a
	}
	bk = gG
	goto a5
dR:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 20
	lS = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(bg)))
	lU = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	lX = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cK = lT
	cL = lX
	bh = lU
	gw = lV
	gx = lW
	goto dS
C:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = gF
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cK
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = ec
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 20
	gG = 0
	goto B
dT:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	d9 = l9
	goto dU
dV:
	mb = m.G0
	ea = mb - 16
	m.G0 = ea
	if bh != 0 {
		goto d7
	}
	gy = ea + 12
d8:
	eb = ea
	ec = gy
	goto dW
d7:
	gy = 0
	goto d8
dX:
	gA = 0
	m.StepsLeft = b - 1
	md = Fn3176(m, cK, -1, ec, gA, cL, 7)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		gD = cL
		gE = bh
		gF = gA
		goto C
	}
	bi = md
	goto dY
dZ:
	ed = bh
	goto d0
d1:
	if ed != 0 {
		goto A
	}
	if bi != 2 {
		goto A
	}
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn3935(m, cK)
	a = m.M
	b = m.StepsLeft
	gB = 1
	mi = m.G1
	if mi == gB {
		gD = bi
		gE = ed
		gF = gB
		goto C
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	m.G0 = eb + 16
	if bi == 2 {
		goto d9
	}
	gC = bi
ea:
	gG = gC
	goto B
d9:
	gC = 1
	goto ea
a6:
	ee = z + 12
	mw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if mw == 0 {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ee)))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(ee))) = gI
	if gH == gI {
		goto D
	}
	gJ = gH + 4
	mx = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, mx)
	a = m.M
	b = m.StepsLeft
D:
	my = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = my
	goto a7
a8:
	gK = mz
	goto a9
ba:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(c == 11) != 0 {
		goto eb
	}
	ef = bl
ec:
	mD = m.G1
	if mD == 0 {
		goto ed
	}
ee:
	eg = ef
	goto bb
eb:
	m.StepsLeft = b - 1
	mB = Fn7829(m, 16837257, 3)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		d = s
		e = bl
		f = bk
		g = bf
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = be
		p = 11
		goto a
	}
	ef = mB
	goto ec
ed:
	*(*int32)(unsafe.Add(a, _consts[7])) = ef
	goto ee
bc:
	m.StepsLeft = b - 1
	mF = Fn7835(m, eg)
	a = m.M
	b = m.StepsLeft
	cM = mF
	goto bd
be:
	m.StepsLeft = b - 1
	mH = Fn4667(m, X, cM, bk)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		d = s
		e = cM
		f = bk
		g = bf
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = be
		p = 12
		goto a
	}
	gL = mH
	goto bf
bg:
	cO = cN
	goto bh
bi:
	if cO != 0 {
		c7 = s
		c8 = cO
		bx = aF
		by = ai
		bz = aj
		goto f
	}
	gM = s + 16
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if mL&32 != 0 {
		goto ef
	}
	cP = gM
eg:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cQ <= 0 {
		c7 = cQ
		c8 = cP
		bx = aF
		by = ai
		bz = aj
		goto f
	}
	gN = cQ + cP
	cR = cQ
	bm = cP
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if 245 < uint32((mN-58)&255) {
		goto ei
	}
	gO = 1
	gP = cR - gO
	eh = bm + gO
	if uint32(eh) < uint32(gN) {
		cR = gP
		bm = eh
		goto eh
	}
	c7 = gP
	c8 = eh
	bx = gN
	by = ai
	bz = aj
	goto f
ef:
	mM = *(*int32)(unsafe.Add(a, uint32(gM)))
	cP = mM
	goto eg
ei:
	cS = 0
	ei = cR
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(bm+cS))))
	if 9 < uint32((mO-48)&255) {
		ek = cS
		gR = ei
		goto ek
	}
	gQ = 1
	ej = ei - gQ
	if ej != 0 {
		cS = cS + gQ
		ei = ej
		goto ej
	}
	ek = cR
	gR = ej
ek:
	gS = ek + 1
	bn = gS
	cT = bm
	O = ek
	cU = base.B2i32(1023 < uint32(gS))
	aG = gR
	goto bj
bk:
	if cU != 0 {
		cV = z + 12
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	gT = G - (bn+15)&-16
	m.G0 = gT
	aJ = gT
	bq = cU
	goto bo
bm:
	aH = 0
	mR = m.G1
	if mR == 2 {
		goto el
	}
	el = cV
	bo = bn
	em = aH
	gU = aH
	gV = aH
	cW = aH
	cX = aH
em:
	m3 = m.G1
	if m3 == 2 {
		goto en
	}
	cY = aH
eo:
	na = m.G1
	if na == 0 {
		goto ep
	}
	cZ = gU
	c0 = gV
eq:
	nc = m.G1
	if nc == 0 {
		goto er
	}
	c1 = el
es:
	ne = m.G1
	gX = 0
	if base.B2i32(ne == gX)|base.B2i32(cY == gX) != 0 {
		goto et
	}
eu:
	ng = m.G1
	if ng == 0 {
		goto ev
	}
	bp = c1
ew:
	nh = m.G1
	if nh == 0 {
		goto ex
	}
	c2 = cZ
ey:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(cY == 1) != 0 {
		goto ez
	}
	aI = c2
eA:
	nl = m.G1
	if nl == 0 {
		goto eB
	}
	en = cW
	eo = cX
eC:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(cY == 2) != 0 {
		goto eD
	}
	ep = bp
eE:
	nq = m.G1
	if nq == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nA = m.G1
	if nA == 1 {
		d = bn
		e = cT
		f = O
		g = cV
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 13
		goto a
	}
	g5 = g4
	goto bn
el:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 28
	mV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(ak)))
	mX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	m0 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	m1 = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	el = mW
	bo = m2
	em = mX
	gU = mY
	gV = mZ
	cW = m0
	cX = m1
	goto em
j:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = eu
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eq
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = et
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 28
	g4 = 0
	goto E
en:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	cY = m9
	goto eo
ep:
	nb = m.G0
	gW = nb - 16
	m.G0 = gW
	cZ = base.B2i32(0 <= bo)
	c0 = gW
	goto eq
er:
	if cZ != 0 {
		bp = el
		goto ew
	}
	nd = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = nd
	goto es
et:
	gY = 0
	m.StepsLeft = b - 1
	Fn3887(m, c1, 16963171, gY)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		eq = c1
		er = cZ
		es = cW
		et = cX
		eu = gY
		goto j
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	gZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = gZ
	c2 = gZ
	goto ey
ez:
	g0 = 0
	m.StepsLeft = b - 1
	nj = Fn4353(m, c2, g0, 32794, 1610612736, g0, 16)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	nk = m.G1
	if nk == g1 {
		eq = bp
		er = c2
		es = cW
		et = cX
		eu = g1
		goto j
	}
	aI = nj
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	g2 = aI + 12
	nm = 0
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(nm)
	g3 = aI + 4
	*(*int64)(unsafe.Add(a, uint32(g3))) = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = aI
	en = g2
	eo = g3
	goto eC
eD:
	m.StepsLeft = b - 1
	no = Fn4485(m, bo)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		eq = bp
		er = aI
		es = en
		et = eo
		eu = 2
		goto j
	}
	ep = no
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(em)
	m.G0 = c0 + 16
	g4 = ep
	goto E
bp:
	if O != 0 {
		goto eG
	}
eH:
	g6 = aJ + O
	nC = 0
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(nC)
	ev = g6
	goto bq
eG:
	base.MemoryCopy(m, aJ, cT, O)
	goto eH
br:
	c3 = 0
	nE = m.G1
	if nE == 2 {
		goto eI
	}
	c4 = aJ
	c5 = 10
	bs = c3
	g7 = c3
	g8 = c3
eJ:
	nO = m.G1
	if nO == 2 {
		goto eK
	}
	ew = c3
eL:
	nV = m.G1
	if nV == 0 {
		goto eM
	}
	ey = g7
	ez = g8
eN:
	nX = m.G1
	ha = 0
	if base.B2i32(nX == ha)|base.B2i32(ew == ha) != 0 {
		goto eO
	}
	bt = c5
eP:
	n0 = m.G1
	if n0 != 0 {
		goto eQ
	}
	eA = base.B2i32(bs == 0)
eR:
	n1 = m.G1
	if n1 == 0 {
		goto eS
	}
eT:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(ew == 1) != 0 {
		goto eU
	}
eV:
	n4 = m.G1
	if n4 == 0 {
		goto eW
	}
F:
	n5 = m.G1
	if n5 == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	of = m.G1
	if of == 1 {
		d = aJ
		e = ev
		f = O
		g = bq
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 14
		goto a
	}
	bv = hh
	goto bs
eI:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 20
	nI = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(nI)))
	nJ = *(*int32)(unsafe.Add(a, uint32(br)))
	nK = *(*int32)(unsafe.Add(a, uint32(br)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(br)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(br)+16))
	nN = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c4 = nJ
	c5 = nN
	bs = nK
	g7 = nL
	g8 = nM
	goto eJ
H:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = hg
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = c4
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = ez
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 20
	hh = 0
	goto G
eK:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	ew = nU
	goto eL
eM:
	nW = m.G0
	ex = nW - 16
	m.G0 = ex
	if bs != 0 {
		goto eY
	}
	g9 = ex + 12
eZ:
	ey = ex
	ez = g9
	goto eN
eY:
	g9 = 0
	goto eZ
eO:
	hb = 0
	m.StepsLeft = b - 1
	nY = Fn3176(m, c4, -1, ez, hb, c5, 7)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		he = c5
		hf = bs
		hg = hb
		goto H
	}
	bt = nY
	goto eP
eQ:
	eA = bs
	goto eR
eS:
	if eA != 0 {
		goto F
	}
	if bt != 2 {
		goto F
	}
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn3935(m, c4)
	a = m.M
	b = m.StepsLeft
	hc = 1
	n3 = m.G1
	if n3 == hc {
		he = bt
		hf = eA
		hg = hc
		goto H
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.G0 = ey + 16
	if bt == 2 {
		goto e0
	}
	hd = bt
e1:
	hh = hd
	goto G
e0:
	hd = 1
	goto e1
bt:
	eB = z + 12
	oh = *(*int32)(unsafe.Add(a, uint32(eB)))
	if oh == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(eB)))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(eB))) = hj
	if hi == hj {
		goto I
	}
	hk = hi + 4
	oi = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, oi)
	a = m.M
	b = m.StepsLeft
I:
	oj = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = oj
	goto bu
bv:
	hl = ok
	goto bw
bx:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(c == 15) != 0 {
		goto e2
	}
	eC = bw
e3:
	oo = m.G1
	if oo == 0 {
		goto e4
	}
e5:
	eD = eC
	goto by
e2:
	m.StepsLeft = b - 1
	om = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		d = bv
		e = bw
		f = O
		g = bq
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 15
		goto a
	}
	eC = om
	goto e3
e4:
	*(*int32)(unsafe.Add(a, _consts[8])) = eC
	goto e5
bz:
	m.StepsLeft = b - 1
	oq = Fn7835(m, eD)
	a = m.M
	b = m.StepsLeft
	c6 = oq
	goto bA
bB:
	m.StepsLeft = b - 1
	os = Fn4667(m, X, c6, bv)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		d = bv
		e = c6
		f = O
		g = bq
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 16
		goto a
	}
	hm = os
	goto bC
bD:
	c9 = c7
	goto bE
bF:
	if c9 != 0 {
		goto k
	}
	ow = *(*int32)(unsafe.Add(a, _consts[9]))
	bA = ow
	goto bG
bH:
	hn = ox
	goto bI
bJ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(c == 17) != 0 {
		goto e6
	}
	eE = bA
e7:
	oB = m.G1
	if oB == 0 {
		goto e8
	}
e9:
	eF = eE
	goto bK
e6:
	m.StepsLeft = b - 1
	oz = Fn7829(m, 16832958, 5)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		d = c9
		e = bA
		f = bx
		g = by
		h = bz
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 17
		goto a
	}
	eE = oz
	goto e7
e8:
	*(*int32)(unsafe.Add(a, _consts[9])) = eE
	goto e9
bL:
	m.StepsLeft = b - 1
	oD = Fn7835(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = oD
	goto bM
bN:
	m.StepsLeft = b - 1
	oF = Fn4667(m, X, eG, q)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		d = eG
		e = eF
		f = bx
		g = by
		h = bz
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 18
		goto a
	}
	goto k
bO:
	m.G0 = z + 16
	goto bP
}
func Fn660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i9, ja, jb, jc, jd, N, je, jf, jg, jh, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, g, fw, fx, a1, a2, J, a3, a4, fy, a5 int32
	var aA, P, K, T, a6, jt, ju, jv, jw, jx, jy, jz, h, jA, jB, fz int32
	var fA, ci, c, e, jC, fB, fC, jD, jE, jF, jG, fD, fE, dN, an, aq int32
	var d, f, i, jH, a7, fF, dO, dP, dQ, jI, fG, jJ, jK, fH, U, jL int32
	var fI, jM, a8, jN, fJ, a9, jO, jP, fK, cj, dR, j, jQ, fL, jR, jS int32
	var fM, dS, fN, jT, ck, fO, fP, jU, jV, fQ, dT, fR, jW, dU, ba, ar int32
	var bb, jX, jY, jZ, fS, j0, fT, dV, j1, cl, j2, j3, j4, j5, fU, dW int32
	var j6, fV, bc, bd, j7, cm, j8, dX, fW, be, fX, fY, fZ, j9, f0, f1 int32
	var dY, cn, k, n, ka, kb, kc, co, kd, f2, f3, f4, f5, F, f6, f7 int32
	var G, o, f8, I, ke, aB, f9, kf, kg, ga, Q, aC, kh, ki, gb, kj int32
	var gc, kk, kl, gd, km, cp, as, kn, dZ, ko, kp, kq, kr, ks, ge, kt int32
	var ku, cq, gf, kv, kw, kx, ky, kz, kA, kB, gg, kC, gh, at, gi, kD int32
	var kE, kF, gj, kG, kH, d0, kI, gk, kJ, kK, kL, kM, kN, kO, kP, gl int32
	var kQ, kR, kS, gm, kT, gn, kU, cr, kV, d1, kW, kX, kY, kZ, k0, gp int32
	var k1, k2, cs, gq, k3, k4, k5, k6, k7, k8, k9, gr, la, gs, au, gt int32
	var lb, lc, ld, gu, le, lf, d2, lg, gv, lh, li, lj, lk, ll, lm, ln int32
	var gw, lo, lp, lq, gx, lr, gy, ls, lt, ct, lu, gz, lv, lw, lx, ly int32
	var lz, d3, lA, lB, lC, aD, d4, d5, lD, lE, lF, lG, lH, lI, lJ, d6 int32
	var lK, lL, lM, gA, gB, d7, gC, gD, d8, lN, gE, lO, lP, d9, lQ, lR int32
	var ea, lS, lT, gF, lU, gG, lV, gH, gI, lW, lX, lY, lZ, l1, l2, eb int32
	var l3, l4, l5, gJ, l6, ec, l7, l8, cu, l9, gK, ma, mb, mc, md, me int32
	var ed, mf, mg, mh, aE, ee, ef, mi, mj, mk, ml, mm, mn, mo, eg, mp int32
	var mq, mr, gL, gM, eh, gN, gO, ei, ms, gP, mt, mu, ej, mv, mw, ek int32
	var mx, my, gQ, mz, gR, mA, gS, gT, mB, mC, mD, mE, mF, mG, el, mH int32
	var mI, mJ, gU, mK, em, mL, cv, mM, cw, mN, mO, mP, mQ, mR, en, mS int32
	var mT, mU, bf, gV, gW, mV, mW, mX, mY, mZ, m0, m1, bg, m2, m3, gX int32
	var gY, av, gZ, bh, m4, m5, m6, g0, m7, m8, eo, m9, cx, na, bi, nb int32
	var nc, g1, nd, cy, ne, g2, nf, cz, ng, nh, ni, ep, nj, eq, nk, nl int32
	var nm, cA, cB, cC, nn, no, np, nq, nr, ns, er, nt, nu, nv, g3, nw int32
	var es, nx, cD, cE, ny, cF, nz, nA, nB, nC, nD, et, nE, nF, nG, bj int32
	var g4, g5, nH, nI, nJ, nK, nL, nM, nN, bk, nO, nP, g6, g7, aw, g8 int32
	var bl, nQ, nR, nS, g9, nT, nU, eu, nV, cG, nW, bm, nX, nY, ha, nZ int32
	var cH, n0, hb, n1, cI, n2, n3, n4, ev, n5, ew, n6, n7, n8, cJ, cK int32
	var cL, n9, oa, ob, oc, od, oe, ex, of, og, oh, hc, oi, cM, oj, hd int32
	var he, cN, hf, hg, hh, hi, hj, bn, R, bo, ae, bp, af, ag, ah, ok int32
	var hk, ol, hl, hm, om, aF, ax, H, ay, on, oo, op, oq, or, os, aG int32
	var ot, ou, ov, ow, ox, oy, aH, ey, aI, hn, ho, cO, oz, oA, oB, oC int32
	var oD, oE, oF, bq, oG, oH, cP, hp, cQ, br, oI, hq, bs, ez, oJ, eA int32
	var eB, X, hr, aJ, cR, V, cS, W, hs, eC, S, L, oK, cT, oL, cU int32
	var oM, ht, cV, oN, eD, aK, hu, hv, hw, hx, eE, hy, hz, hA, eF, hB int32
	var hC, oO, bt, eG, eH, Y, hD, Z, oP, hE, oQ, eI, hF, hG, ai, hH int32
	var aj, bu, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, oR, hR, hS, aL, aM int32
	var aa, eJ, oS, cW, oT, cX, oU, hT, cY, oV, eK, aN, hU, hV, hW, hX int32
	var eL, hY, hZ, h0, eM, h1, h2, oW, bv, eN, eO, ab, h3, ac, oX, h4 int32
	var oY, eP, h5, h6, ak, h7, al, bw, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, oZ, ii, ij, aO, aP, ad, eQ, o0, eR, ao, o1, eS, am, eT, eU int32
	var eV, ik, cZ, c0, eW, il, im, in, io, ip, iq, ir, o2, is, it, o3 int32
	var o4, o5, o6, o7, o8, o9, iu, pa, pb, pc, pd, pe, pf, pg, iv, ph int32
	var pi, aQ, eX, pj, iw, pk, pl, pm, pn, po, pp, pq, pr, ix, ps, pt int32
	var pu, pv, pw, px, py, eY, eZ, pz, iy, pA, pB, pC, pD, pE, pF, pG int32
	var iz, pH, pI, pJ, pK, pL, pM, pN, iA, pO, pP, aR, e0, pQ, iB, pR int32
	var pS, pT, pU, pV, pW, pX, pY, iC, pZ, p0, p1, p2, p3, iD, p4, p5 int32
	var e1, e2, e3, e4, e5, p6, iE, p7, p8, p9, qa, qb, qc, qd, iF, qe int32
	var qf, qg, qh, qi, qj, qk, iG, ql, qm, aS, e6, qn, iH, qo, qp, qq int32
	var qr, qs, qt, qu, qv, iI, qw, qx, qy, qz, qA, qB, qC, e7, e8, e9 int32
	var fa, fb, qD, iJ, qE, qF, qG, qH, qI, qJ, qK, iK, qL, qM, qN, qO int32
	var qP, qQ, qR, iL, qS, qT, aT, fc, qU, iM, qV, qW, qX, qY, qZ, q0 int32
	var q1, q2, iN, q3, q4, q5, q6, q7, q8, q9, c1, c2, c3, c4, c5, ra int32
	var iO, az, ap, aU, aV, aW, rb, bx, iP, iQ, fd, iR, c6, rc, c7, c8 int32
	var c9, da, db, dc, rd, re, rf, rg, rh, ri, aX, rj, rk, rl, iS, rm int32
	var dd, rn, ro, de, rp, rq, rr, df, rs, rt, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, aY, bH, bI, bJ, bK, bL, bM, ru, rv, rw, bN, bO, bP int32
	var bQ, bR, bS, bT, aZ, bU, bV, bW, bX, bY, bZ, b0, b1, rx, ry, rz int32
	var dg, dh, di, dj, dk, dl, dm, dn, b2, do, dp, dq, dr, ds, dt, du int32
	var rA, rB, rC, b3, a0, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, rD, rE, rF, fe, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, rG, rH, dK, rI, rJ, rK, iT, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, rL, rM, dL, rN int32
	var rO, rP, iU, iV, dM, iW, iX, iY, iZ, i0, i1, i2, i3, fu, i4, i5 int32
	var i6, i7, rQ, rR, rS, fv, rT, rU, rV, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, rW, rX, rY, rZ, r0, r1, O int32
	var r2, r3, r4 int32
	var r5, i8 int64
	_, _, _, _, _, _, _, _ = oP, oQ, oX, oY, pk, pR, qo, qV
	l = 0
	i9 = m.G1
	if i9 == 2 {
		goto S
	}
	g = l0
	fw = l
	fx = l
	a1 = l
	a2 = l
	J = l
	a3 = l
	a4 = l
	fy = l
	a5 = l
	aA = l
	P = l
	K = l
	T = l
	a6 = l
T:
	jt = m.G1
	if jt == 2 {
		goto U
	}
	h = l
V:
	jA = m.G1
	if jA == 0 {
		goto W
	}
	ci = fw
	c = fx
	e = fy
X:
	jC = m.G1
	if jC == 0 {
		goto Y
	}
	dN = ci
	an = a1
	aq = a2
	d = a3
	f = a4
	i = a6
Z:
	jH = m.G1
	if jH == 0 {
		goto aa
	}
	dP = dN
	dQ = a5
ab:
	jI = m.G1
	fG = 0
	if base.B2i32(jI == fG)|base.B2i32(h == fG) != 0 {
		goto ac
	}
ad:
	jK = m.G1
	if jK == 0 {
		goto ae
	}
	fH = dP
	U = dQ
af:
	jL = m.G1
	if jL == 0 {
		goto ag
	}
	cj = fH
	dR = aq
	j = aA
ah:
	jQ = m.G1
	if jQ == 0 {
		goto ai
	}
	ba = cj
	ar = an
	bb = dR
aj:
	jX = m.G1
	if jX|bb != 0 {
		goto ak
	}
	dV = ba >> 1
al:
	j1 = m.G1
	if j1 == 0 {
		goto am
	}
	cl = dV
an:
	j2 = m.G1
	if j2|cl != 0 {
		goto ao
	}
	dW = ar >> 1
ap:
	j6 = m.G1
	if j6 == 0 {
		goto aq
	}
ar:
	fV = dW
	bc = ar
	bd = bb
as:
	j7 = m.G1
	if j7 != 0 {
		goto at
	}
	cm = f & -3
au:
	j8 = m.G1
	if j8 == 0 {
		goto av
	}
	dY = cm
	cn = bd
	k = P
	n = T
aw:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(h == 3) != 0 {
		goto ax
	}
	co = bc
ay:
	kd = m.G1
	if kd == 0 {
		goto az
	}
	f4 = dY
	f5 = cn
	F = U
	f6 = K
aA:
	f7 = f4
	G = co
	o = f5
	f8 = J
	I = f6
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = m.G1
	if ke == 0 {
		goto aC
	}
	cp = f7
	as = f8
aD:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(h == 4) != 0 {
		goto aE
	}
	gn = cp
aF:
	kU = m.G1
	if kU != 0 {
		goto aG
	}
	cr = c + 12
aH:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(h == 5) != 0 {
		goto aI
	}
	gy = cr
aJ:
	ls = m.G1
	if ls == 0 {
		goto aK
	}
	ct = gy
aL:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(h == 6) != 0 {
		goto aM
	}
	ec = ct
aN:
	l7 = m.G1
	if l7 == 0 {
		goto aO
	}
	cu = ec
aP:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(h == 7) != 0 {
		goto aQ
	}
	em = cu
aR:
	mL = m.G1
	if mL == 0 {
		goto aS
	}
	cv = em
aT:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(h == 8) != 0 {
		goto aU
	}
	es = cv
aV:
	nx = m.G1
	if nx == 0 {
		goto aW
	}
	cD = es
	cE = as
aX:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(h == 9) != 0 {
		goto aY
	}
	cM = cE
aZ:
	oj = m.G1
	if oj == 0 {
		goto a0
	}
	hg = cD
	hh = G
	hi = o
	hj = I
a1:
	bn = hg
	R = hh
	bo = hi
	ae = cM
	bp = F
	af = k
	ag = hj
	ah = n
f:
	ok = m.G1
	if ok == 0 {
		goto a2
	}
	aF = g
	ax = bn
	H = bo
	ay = bp
a3:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(h == 10) != 0 {
		goto a4
	}
	dd = aF
a5:
	rn = m.G1
	if rn == 0 {
		goto a6
	}
	de = dd
a7:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(h == 11) != 0 {
		goto a8
	}
	df = de
a9:
	rs = m.G1
	if rs == 0 {
		goto ba
	}
	by = df
	bz = ax
	bA = c
	bB = h
	bC = R
	bD = H
	bE = ae
	bF = d
	bG = f
	aY = e
	bH = ay
	bI = j
	bJ = af
	bK = ag
	bL = ah
	bM = i
o:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(bB == 12) != 0 {
		goto bb
	}
bc:
	rw = m.G1
	if rw == 0 {
		goto bd
	}
	bN = by
	bO = bz
	bP = bA
	bQ = bB
	bR = bC
	bS = bD
	bT = bE
	aZ = bF
	bU = bG
	bV = aY
	bW = bH
	bX = bI
	bY = bJ
	bZ = bK
	b0 = bL
	b1 = bM
p:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(bQ == 13) != 0 {
		goto be
	}
bf:
	rz = m.G1
	if rz == 0 {
		goto bg
	}
	dg = bN
	dh = bO
	di = bP
	dj = bQ
	dk = bR
	dl = bS
	dm = bT
	dn = aZ
	b2 = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
v:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(dj == 14) != 0 {
		goto bh
	}
bi:
	rC = m.G1
	if rC == 0 {
		goto bj
	}
	b3 = dg
	a0 = dh
	b4 = di
	b5 = dj
	b6 = dk
	b7 = dl
	b8 = dm
	b9 = dn
	ca = b2
	cb = do
	cc = dp
	cd = dq
	ce = dr
	cf = ds
	cg = dt
	ch = du
q:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(b5 == 15) != 0 {
		goto bk
	}
bl:
	rF = m.G1
	if rF == 0 {
		goto bm
	}
	fe = b3
	dv = a0
	dw = b4
	dx = b5
	dy = b6
	dz = b7
	dA = b8
	dB = b9
	dC = ca
	dD = cb
	dE = cc
	dF = cd
	dG = ce
	dH = cf
	dI = cg
	dJ = ch
w:
	rG = m.G1
	if rG == 0 {
		goto bn
	}
	dK = fe
bo:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(dx == 16) != 0 {
		goto bp
	}
bq:
	rK = m.G1
	if rK == 0 {
		goto br
	}
	iT = dK
	ff = dv
	fg = dw
	fh = dx
	fi = dy
	fj = dz
	fk = dA
	fl = dB
	fm = dC
	fn = dD
	fo = dE
	fp = dF
	fq = dG
	fr = dH
	fs = dI
	ft = dJ
bs:
	rL = m.G1
	if rL == 0 {
		goto bt
	}
	dL = iT
bu:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(fh == 17) != 0 {
		goto bv
	}
bw:
	rP = m.G1
	if rP == 0 {
		goto bx
	}
	iU = dL
	iV = ff
	dM = fg
	iW = fh
	iX = fi
	iY = fj
	iZ = fk
	i0 = fl
	i1 = fm
	i2 = fn
	i3 = fo
	fu = fp
	i4 = fq
	i5 = fr
	i6 = fs
	i7 = ft
by:
	rQ = m.G1
	if rQ == 0 {
		goto bz
	}
	fv = iU
bA:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(iW == 18) != 0 {
		goto bB
	}
bC:
	rV = m.G1
	if rV == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 60
	jd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(N)))
	jf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(N)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(N)+24))
	jk = *(*int32)(unsafe.Add(a, uint32(N)+28))
	jl = *(*int32)(unsafe.Add(a, uint32(N)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(N)+36))
	jn = *(*int32)(unsafe.Add(a, uint32(N)+40))
	jo = *(*int32)(unsafe.Add(a, uint32(N)+44))
	jp = *(*int32)(unsafe.Add(a, uint32(N)+48))
	jq = *(*int32)(unsafe.Add(a, uint32(N)+52))
	jr = *(*int32)(unsafe.Add(a, uint32(N)+56))
	js = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = je
	fw = js
	fx = jf
	a1 = jg
	a2 = jh
	J = jj
	a3 = ji
	a4 = jk
	fy = jl
	a5 = jm
	aA = jn
	P = jo
	K = jp
	T = jq
	a6 = jr
	goto T
a:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = E
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = D
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 60
	m.StepsLeft = b
	return 0
U:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	h = jz
	goto V
W:
	jB = m.G0
	fz = jB - 80
	m.G0 = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	ci = base.B2i32(fA == 0)
	c = fz
	e = fA
	goto X
Y:
	if ci != 0 {
		by = g
		bz = ci
		bA = c
		bB = h
		bC = a1
		bD = a2
		bE = J
		bF = a3
		bG = a4
		aY = e
		bH = a5
		bI = aA
		bJ = P
		bK = K
		bL = T
		bM = a6
		goto o
	}
	fB = e & 3
	if fB != 0 {
		by = g
		bz = fB
		bA = c
		bB = h
		bC = a1
		bD = a2
		bE = J
		bF = a3
		bG = a4
		aY = e
		bH = a5
		bI = aA
		bJ = P
		bK = K
		bL = T
		bM = a6
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	jD = base.B2i32(fC&31 != 12)
	if fC&31 != 12 {
		by = g
		bz = jD
		bA = c
		bB = h
		bC = a1
		bD = a2
		bE = J
		bF = a3
		bG = a4
		aY = e
		bH = a5
		bI = aA
		bJ = P
		bK = K
		bL = T
		bM = a6
		goto o
	}
	jE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fE = fD & -2
	dN = fE
	an = fD
	aq = fE
	d = jG
	f = jF
	i = jE
	goto Z
aa:
	a7 = dN
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = base.B2i32(a7 == 17214152)
	if a7 == 17214152 {
		fH = a7
		U = fF
		goto af
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	if dO != 0 {
		a7 = dO
		goto bE
	}
	dP = dO
	dQ = fF
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3913(m, aq, 17214152)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		p = g
		q = dP
		r = c
		s = an
		t = aq
		u = J
		v = d
		w = f
		x = e
		y = dQ
		z = aA
		A = P
		B = K
		C = T
		D = i
		E = 0
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fI = e + 20
	if an&1 == 0 {
		goto bF
	}
	a8 = fI
bG:
	jN = base.B2i32(d == 0)
	if d == 0 {
		bN = g
		bO = jN
		bP = c
		bQ = h
		bR = an
		bS = aq
		bT = J
		aZ = d
		bU = f
		bV = e
		bW = U
		bX = a8
		bY = P
		bZ = K
		b0 = T
		b1 = i
		goto p
	}
	fJ = d & 3
	if fJ != 0 {
		bN = g
		bO = fJ
		bP = c
		bQ = h
		bR = an
		bS = aq
		bT = J
		aZ = d
		bU = f
		bV = e
		bW = U
		bX = a8
		bY = P
		bZ = K
		b0 = T
		b1 = i
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9&31 != 7 {
		bN = g
		bO = a9
		bP = c
		bQ = h
		bR = an
		bS = aq
		bT = J
		aZ = d
		bU = f
		bV = e
		bW = U
		bX = a8
		bY = P
		bZ = K
		b0 = T
		b1 = i
		goto p
	}
	jO = base.B2i32(a9&8192 == 0)
	if a9&8192 == 0 {
		goto bH
	}
	fK = int32(uint32(a9)>>15) & 127
bI:
	cj = base.B2i32(fK <= 0)
	dR = jO
	j = a8
	goto ah
bF:
	jM = *(*int32)(unsafe.Add(a, uint32(fI)))
	a8 = jM
	goto bG
bH:
	jP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fK = jP
	goto bI
ai:
	if cj != 0 {
		fV = cj
		bc = an
		bd = dR
		goto as
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if fL&8192 != 0 {
		goto bJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fM = jR
	dS = jS
bK:
	fN = 2
	if dS == 0 {
		ck = fN
		goto x
	}
	if dS <= 0 {
		ck = fN
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(fM+0)))
	ck = jT
x:
	fO = 1
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if fP&8192 != 0 {
		goto bL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fQ = jU
	dT = jV
bM:
	fR = 2
	if dT == 0 {
		dU = fR
		goto y
	}
	if dT <= fO {
		dU = fR
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(fQ+4)))
	dU = jW
y:
	ba = ck
	ar = dU
	bb = base.B2i32(ck&fO == 0)
	goto aj
bJ:
	fM = d + 12
	dS = int32(uint32(fL)>>15) & 127
	goto bK
bL:
	fQ = d + 12
	dT = int32(uint32(fP)>>15) & 127
	goto bM
ak:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 1) != 0 {
		goto bN
	}
	fT = ba
bO:
	dV = fT
	goto al
bN:
	m.StepsLeft = b - 1
	jZ = Fn5792(m, ba)
	a = m.M
	b = m.StepsLeft
	fS = 1
	j0 = m.G1
	if j0 == fS {
		p = g
		q = ba
		r = c
		s = ar
		t = bb
		u = J
		v = d
		w = f
		x = e
		y = U
		z = j
		A = P
		B = K
		C = T
		D = i
		E = fS
		goto a
	}
	fT = jZ
	goto bO
am:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dV
	cl = base.B2i32(ar&1 == 0)
	goto an
ao:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 2) != 0 {
		goto bP
	}
	fU = cl
bQ:
	dW = fU
	goto ap
bP:
	m.StepsLeft = b - 1
	j4 = Fn5792(m, ar)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		p = g
		q = cl
		r = c
		s = ar
		t = bb
		u = J
		v = d
		w = f
		x = e
		y = U
		z = j
		A = P
		B = K
		C = T
		D = i
		E = 2
		goto a
	}
	fU = j4
	goto bQ
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dW
	goto ar
at:
	cm = fV
	goto au
av:
	if cm == 0 {
		goto bR
	}
	dX = *(*int32)(unsafe.Add(a, _consts[10]))
	fW = f & 3
	if fW != 0 {
		dg = g
		dh = fW
		di = c
		dj = h
		dk = bc
		dl = bd
		dm = J
		dn = d
		b2 = f
		do = e
		dp = U
		dq = j
		dr = P
		ds = K
		dt = dX
		du = i
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be&31 != 7 {
		dg = g
		dh = be
		di = c
		dj = h
		dk = bc
		dl = bd
		dm = J
		dn = d
		b2 = f
		do = e
		dp = U
		dq = j
		dr = P
		ds = K
		dt = dX
		du = i
		goto v
	}
	fX = 0
	fY = base.B2i32(be&8192 == fX)
	if fY == fX {
		goto bS
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f0 = be
	f1 = j9
bT:
	dY = f0
	cn = fY
	k = f1
	n = dX
	goto aw
bR:
	bn = cm
	R = 0
	bo = bd
	ae = J
	bp = U
	af = P
	ag = K
	ah = T
	goto f
bS:
	fZ = int32(uint32(be) >> 15)
	f0 = fZ
	f1 = fZ & 127
	goto bT
ax:
	m.StepsLeft = b - 1
	kb = Fn4369(m, k, 8)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		p = g
		q = dY
		r = c
		s = bc
		t = cn
		u = J
		v = d
		w = f
		x = e
		y = U
		z = j
		A = k
		B = K
		C = n
		D = i
		E = 3
		goto a
	}
	co = kb
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = co
	f2 = base.B2i32(k <= 0)
	if k <= 0 {
		bn = f2
		R = co
		bo = cn
		ae = J
		bp = U
		af = k
		ag = K
		ah = n
		goto f
	}
	f3 = 0
	f4 = f2
	f5 = f3
	F = f + 12
	f6 = f3
	goto aA
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&8192 == 0 {
		goto bU
	}
	if uint32(int32(uint32(aB)>>15)&127) <= uint32(o) {
		bn = F
		R = G
		bo = o
		ae = aB
		bp = F
		af = k
		ag = I
		ah = n
		goto f
	}
	ga = F
bV:
	Q = *(*int32)(unsafe.Add(a, uint32(ga+I)))
	if Q == 0 {
		b3 = g
		a0 = Q
		b4 = c
		b5 = h
		b6 = G
		b7 = o
		b8 = aB
		b9 = d
		ca = f
		cb = e
		cc = F
		cd = j
		ce = k
		cf = I
		cg = n
		ch = i
		goto q
	}
	if Q&3 != 0 {
		b3 = g
		a0 = Q
		b4 = c
		b5 = h
		b6 = G
		b7 = o
		b8 = aB
		b9 = d
		ca = f
		cb = e
		cc = F
		cd = j
		ce = k
		cf = I
		cg = n
		ch = i
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aC&31 != 7 {
		b3 = g
		a0 = Q
		b4 = c
		b5 = h
		b6 = G
		b7 = o
		b8 = aC
		b9 = d
		ca = f
		cb = e
		cc = F
		cd = j
		ce = k
		cf = I
		cg = n
		ch = i
		goto q
	}
	if aC&8192 == 0 {
		goto bW
	}
	if aC&4128768 == 0 {
		fe = g
		dv = Q
		dw = c
		dx = h
		dy = G
		dz = o
		dA = aC
		dB = d
		dC = f
		dD = e
		dE = F
		dF = j
		dG = k
		dH = I
		dI = n
		dJ = i
		goto w
	}
	gb = Q + 12
bX:
	kj = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kj
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	kk = base.B2i32(gc&32 == 0)
	if gc&32 == 0 {
		goto bY
	}
	gd = Q + 12
bZ:
	km = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = km
	cp = c + 24
	as = kk
	goto aD
bU:
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	kf = base.B2i32(f9 <= o)
	if f9 <= o {
		bn = kf
		R = G
		bo = o
		ae = aB
		bp = F
		af = k
		ag = I
		ah = n
		goto f
	}
	kg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ga = kg
	goto bV
bW:
	kh = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if kh < 2 {
		fe = g
		dv = Q
		dw = c
		dx = h
		dy = G
		dz = o
		dA = aC
		dB = d
		dC = f
		dD = e
		dE = F
		dF = j
		dG = k
		dH = I
		dI = n
		dJ = i
		goto w
	}
	ki = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gb = ki
	goto bX
bY:
	kl = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gd = kl
	goto bZ
aE:
	dZ = 0
	ko = m.G1
	if ko == 2 {
		goto b0
	}
	cq = cp
	gf = dZ
b1:
	kv = m.G1
	if kv == 2 {
		goto b2
	}
	gg = dZ
b3:
	kC = m.G1
	if kC == 0 {
		goto b4
	}
	at = gf
	gi = dZ
b5:
	kD = m.G1
	if kD == 0 {
		goto b6
	}
b7:
	kF = m.G1
	gj = 0
	if base.B2i32(kF == gj)|base.B2i32(gg == gj) != 0 {
		goto b8
	}
	d0 = at
b9:
	kI = m.G1
	if kI == 0 {
		goto ca
	}
cb:
	gk = d0
cc:
	kJ = m.G1
	if kJ == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kT = m.G1
	if kT == 1 {
		p = g
		q = cp
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 4
		goto a
	}
	gn = gm
	goto aF
b0:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 8
	ks = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ge)))
	ku = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	cq = kt
	gf = ku
	goto b1
ce:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = 0
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cq
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = at
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 8
	gm = 0
	goto z
b2:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	gg = kB
	goto b3
b4:
	gh = *(*int32)(unsafe.Add(a, uint32(cq)))
	at = gh
	gi = base.B2i32(gh == 0)
	goto b5
b6:
	if gi != 0 {
		goto A
	}
	if at&3 != 0 {
		goto A
	}
	kE = *(*int32)(unsafe.Add(a, uint32(at)))
	if kE&31 == 5 {
		gk = at
		goto cc
	}
A:
	goto b7
b8:
	m.StepsLeft = b - 1
	kG = Fn5985(m, at, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto ce
	}
	d0 = kG
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(cq))) = d0
	goto cb
cd:
	gm = gk
	goto z
aG:
	cr = gn
	goto aH
aI:
	d1 = 0
	kW = m.G1
	if kW == 2 {
		goto cf
	}
	cs = cr
	gq = d1
cg:
	k3 = m.G1
	if k3 == 2 {
		goto ch
	}
	gr = d1
ci:
	la = m.G1
	if la == 0 {
		goto cj
	}
	au = gq
	gt = d1
ck:
	lb = m.G1
	if lb == 0 {
		goto cl
	}
cm:
	ld = m.G1
	gu = 0
	if base.B2i32(ld == gu)|base.B2i32(gr == gu) != 0 {
		goto cn
	}
	d2 = au
co:
	lg = m.G1
	if lg == 0 {
		goto cp
	}
cq:
	gv = d2
cr:
	lh = m.G1
	if lh == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lr = m.G1
	if lr == 1 {
		p = g
		q = cr
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 5
		goto a
	}
	gy = gx
	goto aJ
cf:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 8
	k0 = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(gp)))
	k2 = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	cs = k1
	gq = k2
	goto cg
ct:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = 0
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = cs
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = au
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 8
	gx = 0
	goto B
ch:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	gr = k9
	goto ci
cj:
	gs = *(*int32)(unsafe.Add(a, uint32(cs)))
	au = gs
	gt = base.B2i32(gs == 0)
	goto ck
cl:
	if gt != 0 {
		goto C
	}
	if au&3 != 0 {
		goto C
	}
	lc = *(*int32)(unsafe.Add(a, uint32(au)))
	if lc&31 == 5 {
		gv = au
		goto cr
	}
C:
	goto cm
cn:
	m.StepsLeft = b - 1
	le = Fn5985(m, au, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		goto ct
	}
	d2 = le
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2
	goto cq
cs:
	gx = gv
	goto B
aK:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ct = lt
	goto aL
aM:
	gz = 0
	lv = m.G1
	if lv == 2 {
		goto cu
	}
	aD = ct
	d4 = n
	d5 = gz
cv:
	lD = m.G1
	if lD == 2 {
		goto cw
	}
	d6 = gz
cx:
	lK = m.G1
	lL = m.G1
	if lL != 0 {
		goto cy
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aD)))
	gA = 127
	gB = int32(uint32(lM)>>22) & gA
	d7 = gB
	gC = base.B2i32(gB != gA)
cz:
	if gC != 0 {
		goto cA
	}
	gD = 1
cB:
	d8 = 0
	lN = m.G1
	if base.B2i32(lN == d8)|base.B2i32(d6 == d8) != 0 {
		goto cC
	}
	gE = d8
cD:
	if gE != 0 {
		goto cE
	}
	d9 = d7
cF:
	lQ = m.G1
	if lQ == 0 {
		goto cG
	}
	ea = d9
cH:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(d6 == 1) != 0 {
		goto cI
	}
	gG = aD
cJ:
	lV = m.G1
	if lV == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	l6 = m.G1
	if l6 == 1 {
		p = g
		q = ct
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 6
		goto a
	}
	ec = gJ
	goto aN
cu:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 12
	lz = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(d3)))
	lB = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	aD = lA
	d4 = lC
	d5 = lB
	goto cv
E:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = gI
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 + 4
	l2 = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aD
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = gH
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 12
	gJ = 0
	goto D
cw:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	d6 = lJ
	goto cx
cy:
	d7 = d5
	gC = d5
	goto cz
cA:
	gD = lK
	goto cB
cC:
	gE = gD
	goto cD
cE:
	m.StepsLeft = b - 1
	lO = Fn3462(m, aD)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		gH = d7
		gI = 0
		goto E
	}
	d9 = lO
	goto cF
cG:
	m.StepsLeft = b - 1
	lR = Fn3469(m, d9)
	a = m.M
	b = m.StepsLeft
	ea = lR
	goto cH
cI:
	m.StepsLeft = b - 1
	lT = Fn7446(m, aD, ea, d4, 0, 2)
	a = m.M
	b = m.StepsLeft
	gF = 1
	lU = m.G1
	if lU == gF {
		gH = ea
		gI = gF
		goto E
	}
	gG = lT
	goto cJ
cK:
	gJ = gG
	goto D
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ec
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = l8
	goto aP
aQ:
	gK = 0
	ma = m.G1
	if ma == 2 {
		goto cL
	}
	aE = cu
	ee = n
	ef = gK
cM:
	mi = m.G1
	if mi == 2 {
		goto cN
	}
	eg = gK
cO:
	mp = m.G1
	mq = m.G1
	if mq != 0 {
		goto cP
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aE)))
	gL = 127
	gM = int32(uint32(mr)>>22) & gL
	eh = gM
	gN = base.B2i32(gM != gL)
cQ:
	if gN != 0 {
		goto cR
	}
	gO = 1
cS:
	ei = 0
	ms = m.G1
	if base.B2i32(ms == ei)|base.B2i32(eg == ei) != 0 {
		goto cT
	}
	gP = ei
cU:
	if gP != 0 {
		goto cV
	}
	ej = eh
cW:
	mv = m.G1
	if mv == 0 {
		goto cX
	}
	ek = ej
cY:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(eg == 1) != 0 {
		goto cZ
	}
	gR = aE
c0:
	mA = m.G1
	if mA == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mK = m.G1
	if mK == 1 {
		p = g
		q = cu
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 7
		goto a
	}
	em = gU
	goto aR
cL:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 12
	me = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(ed)))
	mg = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	aE = mf
	ee = mh
	ef = mg
	goto cM
G:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = gT
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aE
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = gS
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 12
	gU = 0
	goto F
cN:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	eg = mo
	goto cO
cP:
	eh = ef
	gN = ef
	goto cQ
cR:
	gO = mp
	goto cS
cT:
	gP = gO
	goto cU
cV:
	m.StepsLeft = b - 1
	mt = Fn3462(m, aE)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		gS = eh
		gT = 0
		goto G
	}
	ej = mt
	goto cW
cX:
	m.StepsLeft = b - 1
	mw = Fn3469(m, ej)
	a = m.M
	b = m.StepsLeft
	ek = mw
	goto cY
cZ:
	m.StepsLeft = b - 1
	my = Fn7446(m, aE, ek, ee, 0, 2)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	mz = m.G1
	if mz == gQ {
		gS = ek
		gT = gQ
		goto G
	}
	gR = my
	goto c0
c1:
	gU = gR
	goto F
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	cv = c + 24
	goto aT
aU:
	cw = 0
	mN = m.G1
	if mN == 2 {
		goto c2
	}
	bf = cv
	gV = cw
	gW = cw
c3:
	mV = m.G1
	if mV == 2 {
		goto c4
	}
	bg = cw
c5:
	m2 = m.G1
	if m2 == 0 {
		goto c6
	}
	av = gV
	gZ = cw
	bh = gW
c7:
	m4 = m.G1
	if m4 == 0 {
		goto c8
	}
c9:
	m6 = m.G1
	g0 = 0
	if base.B2i32(m6 == g0)|base.B2i32(bg == g0) != 0 {
		goto da
	}
	eo = av
db:
	m9 = m.G1
	if m9 == 0 {
		goto dc
	}
dd:
	cx = eo
de:
	na = m.G1
	if na != 0 {
		goto df
	}
	bi = bh + 12
dg:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(bg == 1) != 0 {
		goto dh
	}
	cy = cx
di:
	ne = m.G1
	if ne == 0 {
		goto dj
	}
	cz = cy
dk:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(bg == 2) != 0 {
		goto dl
	}
dm:
	ni = m.G1
	if ni == 0 {
		goto dn
	}
	ep = cz
do:
	nj = m.G1
	if nj == 0 {
		goto dp
	}
	eq = ep
dq:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(bg == 3) != 0 {
		goto dr
	}
ds:
	nm = m.G1
	if nm == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nw = m.G1
	if nw == 1 {
		p = g
		q = cv
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 8
		goto a
	}
	es = g3
	goto aV
c2:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 12
	mR = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(mR)))
	mS = *(*int32)(unsafe.Add(a, uint32(en)))
	mT = *(*int32)(unsafe.Add(a, uint32(en)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(en)+8))
	bf = mS
	gV = mT
	gW = mU
	goto c3
g:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = cC
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(er))) = cA
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = bh
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 12
	g3 = 0
	goto H
c4:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	bg = m1
	goto c5
c6:
	m3 = m.G0
	gX = m3 - 16
	m.G0 = gX
	gY = *(*int32)(unsafe.Add(a, uint32(bf)))
	av = gY
	gZ = base.B2i32(gY == 0)
	bh = gX
	goto c7
c8:
	if gZ != 0 {
		goto I
	}
	if av&3 != 0 {
		goto I
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if m5&31 == 5 {
		cx = av
		goto de
	}
I:
	goto c9
da:
	m.StepsLeft = b - 1
	m7 = Fn5985(m, av, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		cA = bf
		cB = av
		cC = 0
		goto g
	}
	eo = m7
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(bf))) = eo
	goto dd
df:
	bi = bf
	goto dg
dh:
	m.StepsLeft = b - 1
	nc = Fn7504(m, cx, bi)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	nd = m.G1
	if nd == g1 {
		cA = bi
		cB = cx
		cC = g1
		goto g
	}
	cy = nc
	goto di
dj:
	if cy != 0 {
		ep = cy
		goto do
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[3]))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if nf != 0 {
		eq = g2
		goto dq
	}
	cz = g2
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn3887(m, cz, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		cA = bi
		cB = cz
		cC = 2
		goto g
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.G0 = bh + 16
	g3 = ep
	goto H
dr:
	m.StepsLeft = b - 1
	Fn3887(m, eq, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		cA = bi
		cB = eq
		cC = 3
		goto g
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	cD = G + 4
	cE = c + 12
	goto aX
aY:
	cF = 0
	nz = m.G1
	if nz == 2 {
		goto du
	}
	bj = cE
	g4 = cF
	g5 = cF
dv:
	nH = m.G1
	if nH == 2 {
		goto dw
	}
	bk = cF
dx:
	nO = m.G1
	if nO == 0 {
		goto dy
	}
	aw = g4
	g8 = cF
	bl = g5
dz:
	nQ = m.G1
	if nQ == 0 {
		goto dA
	}
dB:
	nS = m.G1
	g9 = 0
	if base.B2i32(nS == g9)|base.B2i32(bk == g9) != 0 {
		goto dC
	}
	eu = aw
dD:
	nV = m.G1
	if nV == 0 {
		goto dE
	}
dF:
	cG = eu
dG:
	nW = m.G1
	if nW != 0 {
		goto dH
	}
	bm = bl + 12
dI:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(bk == 1) != 0 {
		goto dJ
	}
	cH = cG
dK:
	n0 = m.G1
	if n0 == 0 {
		goto dL
	}
	cI = cH
dM:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(bk == 2) != 0 {
		goto dN
	}
dO:
	n4 = m.G1
	if n4 == 0 {
		goto dP
	}
	ev = cI
dQ:
	n5 = m.G1
	if n5 == 0 {
		goto dR
	}
	ew = ev
dS:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(bk == 3) != 0 {
		goto dT
	}
dU:
	n8 = m.G1
	if n8 == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oi = m.G1
	if oi == 1 {
		p = g
		q = cD
		r = c
		s = G
		t = o
		u = cE
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 9
		goto a
	}
	cM = hc
	goto aZ
du:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 12
	nD = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(et)))
	nF = *(*int32)(unsafe.Add(a, uint32(et)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(et)+8))
	bj = nE
	g4 = nF
	g5 = nG
	goto dv
h:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = cL
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = bl
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 12
	hc = 0
	goto J
dw:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	bk = nN
	goto dx
dy:
	nP = m.G0
	g6 = nP - 16
	m.G0 = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	aw = g7
	g8 = base.B2i32(g7 == 0)
	bl = g6
	goto dz
dA:
	if g8 != 0 {
		goto K
	}
	if aw&3 != 0 {
		goto K
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if nR&31 == 5 {
		cG = aw
		goto dG
	}
K:
	goto dB
dC:
	m.StepsLeft = b - 1
	nT = Fn5985(m, aw, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		cJ = bj
		cK = aw
		cL = 0
		goto h
	}
	eu = nT
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(bj))) = eu
	goto dF
dH:
	bm = bj
	goto dI
dJ:
	m.StepsLeft = b - 1
	nY = Fn7504(m, cG, bm)
	a = m.M
	b = m.StepsLeft
	ha = 1
	nZ = m.G1
	if nZ == ha {
		cJ = bm
		cK = cG
		cL = ha
		goto h
	}
	cH = nY
	goto dK
dL:
	if cH != 0 {
		ev = cH
		goto dQ
	}
	hb = *(*int32)(unsafe.Add(a, _consts[3]))
	n1 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if n1 != 0 {
		ew = hb
		goto dS
	}
	cI = hb
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn3887(m, cI, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		cJ = bm
		cK = cI
		cL = 2
		goto h
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	m.G0 = bl + 16
	hc = ev
	goto J
dT:
	m.StepsLeft = b - 1
	Fn3887(m, ew, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		cJ = bm
		cK = ew
		cL = 3
		goto h
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cM
	hd = I + 4
	he = G + 8
	cN = o + 1
	hf = base.B2i32(k != cN)
	if k != cN {
		f7 = hf
		G = he
		o = cN
		f8 = cM
		I = hd
		goto aB
	}
	hg = hf
	hh = he
	hi = cN
	hj = hd
	goto a1
a2:
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if hk&8192 != 0 {
		goto dW
	}
	ol = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hl = ol
dX:
	if 0 < hl {
		goto dY
	}
	hm = 0
dZ:
	om = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = om
	ax = hm
	H = c + 24
	ay = base.B2i32(i != 0)
	goto a3
dW:
	hl = int32(uint32(hk)>>15) & 127
	goto dX
dY:
	hm = c + 16
	goto dZ
a4:
	oo = m.G1
	if oo == 2 {
		goto d0
	}
	aH = ax
	ey = l
	aI = l
	hn = l
	ho = l
	cO = l
d1:
	oz = m.G1
	if oz == 2 {
		goto d2
	}
	bq = l
d3:
	oG = m.G1
	if oG == 0 {
		goto d4
	}
	cQ = hn
	br = ho
d5:
	oI = m.G1
	if oI|cQ == 0 {
		goto d6
	}
	o2 = m.G1
	is = 0
	if base.B2i32(o2 == is)|base.B2i32(bq == is) != 0 {
		goto d7
	}
d8:
	py = m.G1
	if py == 0 {
		goto d9
	}
	eY = ey
	eZ = cQ
ea:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(bq == 1) != 0 {
		goto eb
	}
ec:
	p5 = m.G1
	if p5 == 0 {
		goto ed
	}
	e1 = aH
	e2 = eY
	e3 = aI
	e4 = eZ
	e5 = cO
ee:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(bq == 2) != 0 {
		goto ef
	}
eg:
	qC = m.G1
	if qC == 0 {
		goto eh
	}
	e7 = e1
	e8 = e2
	e9 = e3
	fa = e4
	fb = e5
ei:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(bq == 3) != 0 {
		goto ej
	}
ek:
	q9 = m.G1
	if q9 == 0 {
		goto el
	}
	c1 = e7
	c2 = e8
	c3 = e9
	c4 = fa
	c5 = fb
r:
	ra = m.G1
	if ra != 0 {
		goto em
	}
	iO = 0
en:
	az = c1
	ap = c2
	aU = iO
	aV = c4
	aW = c5
i:
	rb = m.G1
	if rb == 0 {
		goto eo
	}
	iR = az
ep:
	c6 = iR
s:
	rc = m.G1
	if rc == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	rm = m.G1
	if rm == 1 {
		p = aF
		q = ax
		r = c
		s = R
		t = H
		u = ae
		v = d
		w = f
		x = e
		y = ay
		z = j
		A = af
		B = ag
		C = ah
		D = i
		E = 10
		goto a
	}
	dd = iS
	goto a5
d0:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 24
	os = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(aG)))
	ou = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	oy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = ot
	ey = ou
	aI = ov
	hn = oy
	ho = ow
	cO = ox
	goto d1
j:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = dc
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c7
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = db
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 24
	iS = 0
	goto L
d2:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	bq = oF
	goto d3
d4:
	oH = m.G0
	cP = oH - 16
	m.G0 = cP
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = hp
	*(*int64)(unsafe.Add(a, uint32(cP))) = 0
	cQ = base.B2i32(H == hp)
	br = cP
	goto d5
d6:
	hq = base.B2i32(R == aF)
	if hq == 0 {
		goto er
	}
es:
	eA = 0
	if aH != 0 {
		goto et
	}
	X = eA
eu:
	hr = 0
	if hq == hr {
		goto ev
	}
	ip = hr
	iq = eA
ew:
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	i8 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = i8
	ir = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = ir
	*(*int64)(unsafe.Add(a, uint32(H)+44)) = i8
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = ir
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ip
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	c6 = 1
	goto s
er:
	bs = 0
	ez = base.B2i32(aF != bs)
	oJ = base.B2i32(ez&base.B2i32(R != bs) == bs)
	if ez&base.B2i32(R != bs) == bs {
		eY = ez
		eZ = oJ
		goto ea
	}
	goto es
et:
	m.StepsLeft = b - 1
	eB = Fn9751(m, 8)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		r5 = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(eB))) = r5
		X = eB
		goto eu
	}
	c6 = 0
	goto s
ev:
	aJ = 0
	m.StepsLeft = b - 1
	cR = Fn9751(m, 128)
	a = m.M
	b = m.StepsLeft
	if cR == aJ {
		goto ex
	}
	V = cR
	cS = aF
	W = cR
	hs = aI
	eC = cR + 128
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	if S == 0 {
		e1 = V
		e2 = W
		e3 = hs
		e4 = aJ
		e5 = X
		goto ee
	}
	L = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	if L == 0 {
		e7 = V
		e8 = W
		e9 = L
		fa = aJ
		fb = X
		goto ei
	}
	if S&3 == 0 {
		aK = S
		goto k
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if oK == 0 {
		goto ez
	}
	cT = S + 1
	if cT&3 == 0 {
		aK = cT
		goto k
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if oL == 0 {
		bt = cT
		goto l
	}
	cU = S + 2
	if cU&3 == 0 {
		aK = cU
		goto k
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if oM == 0 {
		bt = cU
		goto l
	}
	ht = 3
	cV = S + ht
	if cV&ht == 0 {
		aK = cV
		goto k
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if oN == 0 {
		bt = cV
		goto l
	}
	eD = S + 4
	if eD&3 != 0 {
		bt = eD
		goto l
	}
	aK = eD
k:
	hu = aK - 5
	hv = aK - 4
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = 4
	hx = hu + hw
	eE = hv + hw
	hy = *(*int32)(unsafe.Add(a, uint32(eE)))
	hz = -2139062144
	if (16843008-hy|hy)&hz == hz {
		hu = hx
		hv = eE
		goto eA
	}
	hA = hx
	eF = eE
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = 1
	hC = hA + hB
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if oO != 0 {
		hA = hC
		eF = eF + hB
		goto eB
	}
	bt = hC
l:
	eG = bt - S
eC:
	if eG != 0 {
		goto eD
	}
eE:
	aa = 1
b:
	eJ = aa
M:
	if eJ == 0 {
		c1 = V
		c2 = W
		c3 = L
		c4 = aJ
		c5 = X
		goto r
	}
	if L&3 == 0 {
		aN = L
		goto m
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if oS == 0 {
		goto eF
	}
	cW = L + 1
	if cW&3 == 0 {
		aN = cW
		goto m
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if oT == 0 {
		bv = cW
		goto n
	}
	cX = L + 2
	if cX&3 == 0 {
		aN = cX
		goto m
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if oU == 0 {
		bv = cX
		goto n
	}
	hT = 3
	cY = L + hT
	if cY&hT == 0 {
		aN = cY
		goto m
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if oV == 0 {
		bv = cY
		goto n
	}
	eK = L + 4
	if eK&3 != 0 {
		bv = eK
		goto n
	}
	aN = eK
m:
	hU = aN - 5
	hV = aN - 4
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = 4
	hX = hU + hW
	eL = hV + hW
	hY = *(*int32)(unsafe.Add(a, uint32(eL)))
	hZ = -2139062144
	if (16843008-hY|hY)&hZ == hZ {
		hU = hX
		hV = eL
		goto eG
	}
	h0 = hX
	eM = eL
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = 1
	h2 = h0 + h1
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if oW != 0 {
		h0 = h2
		eM = eM + h1
		goto eH
	}
	bv = h2
n:
	eN = bv - L
eI:
	if eN != 0 {
		goto eJ
	}
eK:
	ad = 1
c:
	eQ = ad
N:
	if eQ == 0 {
		c1 = V
		c2 = W
		c3 = L
		c4 = aJ
		c5 = X
		goto r
	}
	m.StepsLeft = b - 1
	o0 = Fn9743(m, S)
	a = m.M
	b = m.StepsLeft
	eR = o0 + 1
	m.StepsLeft = b - 1
	ao = Fn9751(m, eR)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto O
	}
	if eR == 0 {
		goto O
	}
	base.MemoryCopy(m, ao, S, eR)
O:
	m.StepsLeft = b - 1
	o1 = Fn9743(m, L)
	a = m.M
	b = m.StepsLeft
	eS = o1 + 1
	m.StepsLeft = b - 1
	am = Fn9751(m, eS)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto P
	}
	if eS == 0 {
		goto P
	}
	base.MemoryCopy(m, am, L, eS)
P:
	if ao == 0 {
		goto eL
	}
	if am == 0 {
		goto eM
	}
	if V == eC {
		goto eN
	}
	c0 = V
	eW = W
	il = eC
eO:
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(c0))) = ao
	im = 8
	in = c0 + im
	io = cS + im
	if R != io {
		V = in
		cS = io
		W = eW
		hs = am
		eC = il
		goto ey
	}
	ip = in
	iq = eW
	goto ew
ex:
	c1 = 0
	c2 = eA
	c3 = aI
	c4 = aJ
	c5 = X
	goto r
ez:
	eG = 0
	goto eC
eD:
	eH = S + eG
	Y = S
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if hD < 0 {
		goto eQ
	}
	hI = Y + 1
	if uint32(hI) <= uint32(eH) {
		aM = hI
		goto d
	}
	eJ = 0
	goto M
d:
	if uint32(aM) < uint32(eH) {
		Y = aM
		goto eP
	}
	goto eE
eR:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if hJ&192 != 128 {
		aa = aj
		goto b
	}
	hK = hH << 6
	if ai == 2 {
		aL = hK
		goto t
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if hL&192 != 128 {
		aa = aj
		goto b
	}
	hM = (hJ&63 | hK) << 6
	if ai == 3 {
		aL = hM
		goto t
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	if hN&192 != 128 {
		aa = aj
		goto b
	}
	hO = (hL&63 | hM) << 6
	if ai == 4 {
		aL = hO
		goto t
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hP&192 != 128 {
		aa = aj
		goto b
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if hQ&192 != 128 {
		aa = aj
		goto b
	}
	oR = int32(*(*int8)(unsafe.Add(a, uint32(Y)+6)))
	if -65 < oR {
		aa = aj
		goto b
	}
	hR = 63
	hS = 6
	aL = (hQ&hR | (hP<<(uint(hS)%32)&4032 | (hN&hR|hO)<<12)) << (uint(hS) % 32)
t:
	if ai != 2 {
		goto Q
	}
	if uint32(aL) <= 127 {
		goto Q
	}
	aM = bu
	goto d
eQ:
	Z = hD & 255
	if Z&224 != 192 {
		goto eS
	}
	ai = 2
	hH = Z & 31
eT:
	aj = 0
	bu = Y + ai
	if uint32(eH) < uint32(bu) {
		aa = aj
		goto b
	}
	if 2 <= uint32(ai) {
		goto eR
	}
	aM = bu
	goto d
eS:
	oP = base.B2i32(Z&248 == 240)
	if Z&248 == 240 {
		goto eU
	}
	hE = 0
eV:
	oQ = base.B2i32(Z&240 == 224)
	if Z&240 == 224 {
		goto eW
	}
	eI = hE
eX:
	if Z&240 == 224 {
		goto eY
	}
	if Z&248 == 240 {
		goto eZ
	}
	hF = 0
e0:
	hG = hF
e1:
	if eI != 0 {
		ai = eI
		hH = hG
		goto eT
	}
	eJ = 0
	goto M
eU:
	hE = 4
	goto eV
eW:
	eI = 3
	goto eX
eY:
	hG = Z & 15
	goto e1
eZ:
	hF = Z & 7
	goto e0
Q:
	if ai != 3 {
		goto e2
	}
	if !(uint32(aL) <= 2047) {
		aM = bu
		goto d
	}
e2:
	if ai != 4 {
		aa = aj
		goto b
	}
	if uint32(aL) < 65536 {
		aa = aj
		goto b
	}
	aM = bu
	goto d
eF:
	eN = 0
	goto eI
eJ:
	eO = L + eN
	ab = L
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if h3 < 0 {
		goto e4
	}
	h8 = ab + 1
	if uint32(h8) <= uint32(eO) {
		aP = h8
		goto e
	}
	eQ = 0
	goto N
e:
	if uint32(aP) < uint32(eO) {
		ab = aP
		goto e3
	}
	goto eK
e5:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if h9&192 != 128 {
		ad = al
		goto c
	}
	ia = h7 << 6
	if ak == 2 {
		aO = ia
		goto u
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if ib&192 != 128 {
		ad = al
		goto c
	}
	ic = (h9&63 | ia) << 6
	if ak == 3 {
		aO = ic
		goto u
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if id&192 != 128 {
		ad = al
		goto c
	}
	ie = (ib&63 | ic) << 6
	if ak == 4 {
		aO = ie
		goto u
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if ig&192 != 128 {
		ad = al
		goto c
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if ih&192 != 128 {
		ad = al
		goto c
	}
	oZ = int32(*(*int8)(unsafe.Add(a, uint32(ab)+6)))
	if -65 < oZ {
		ad = al
		goto c
	}
	ii = 63
	ij = 6
	aO = (ih&ii | (ig<<(uint(ij)%32)&4032 | (id&ii|ie)<<12)) << (uint(ij) % 32)
u:
	if ak != 2 {
		goto R
	}
	if uint32(aO) <= 127 {
		goto R
	}
	aP = bw
	goto e
e4:
	ac = h3 & 255
	if ac&224 != 192 {
		goto e6
	}
	ak = 2
	h7 = ac & 31
e7:
	al = 0
	bw = ab + ak
	if uint32(eO) < uint32(bw) {
		ad = al
		goto c
	}
	if 2 <= uint32(ak) {
		goto e5
	}
	aP = bw
	goto e
e6:
	oX = base.B2i32(ac&248 == 240)
	if ac&248 == 240 {
		goto e8
	}
	h4 = 0
e9:
	oY = base.B2i32(ac&240 == 224)
	if ac&240 == 224 {
		goto fa
	}
	eP = h4
fb:
	if ac&240 == 224 {
		goto fc
	}
	if ac&248 == 240 {
		goto fd
	}
	h5 = 0
fe:
	h6 = h5
ff:
	if eP != 0 {
		ak = eP
		h7 = h6
		goto e7
	}
	eQ = 0
	goto N
e8:
	h4 = 4
	goto e9
fa:
	eP = 3
	goto fb
fc:
	h6 = ac & 15
	goto ff
fd:
	h5 = ac & 7
	goto fe
R:
	if ak != 3 {
		goto fg
	}
	if !(uint32(aO) <= 2047) {
		aP = bw
		goto e
	}
fg:
	if ak != 4 {
		ad = al
		goto c
	}
	if uint32(aO) < 65536 {
		ad = al
		goto c
	}
	aP = bw
	goto e
eL:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
eM:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
eN:
	eT = V - W
	if 1073741822 < eT {
		goto fh
	}
	eU = 1
	eV = eT << (uint(eU) % 32)
	if uint32(eU) < uint32(eV) {
		goto fi
	}
	ik = eU
fj:
	m.StepsLeft = b - 1
	cZ = Fn9754(m, W, ik)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto fk
	}
	c0 = eT + cZ
	eW = cZ
	il = eV + cZ
	goto eO
fh:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
fi:
	ik = eV
	goto fj
fk:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
d7:
	it = 0
	o3 = m.G1
	if o3 == 2 {
		goto fl
	}
	iu = it
fm:
	pa = m.G1
	if pa == 2 {
		goto fn
	}
	iv = it
fo:
	ph = m.G1
	if ph == 0 {
		goto fp
	}
	eX = iu
fq:
	pj = m.G1
	iw = 0
	if base.B2i32(pj == iw)|base.B2i32(iv == iw) != 0 {
		goto fr
	}
fs:
	pm = m.G1
	if pm == 0 {
		goto ft
	}
fu:
	px = m.G1
	if px == 1 {
		c7 = aH
		c8 = ey
		c9 = aI
		da = cQ
		db = cO
		dc = 0
		goto j
	}
	goto d8
fl:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 4
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	iu = o9
	goto fm
fv:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ix = 4
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + ix
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = eX
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + ix
	goto fu
fn:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	iv = pg
	goto fo
fp:
	pi = m.G0
	aQ = pi - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 720
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16863596
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16789706
	eX = aQ
	goto fq
fr:
	m.StepsLeft = b - 1
	pk = Fn9710(m, 18698112, 17008085, eX)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto fv
	}
	goto fs
ft:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	iy = 0
	pA = m.G1
	if pA == 2 {
		goto fw
	}
	iz = iy
fx:
	pH = m.G1
	if pH == 2 {
		goto fy
	}
	iA = iy
fz:
	pO = m.G1
	if pO == 0 {
		goto fA
	}
	e0 = iz
fB:
	pQ = m.G1
	iB = 0
	if base.B2i32(pQ == iB)|base.B2i32(iA == iB) != 0 {
		goto fC
	}
fD:
	pT = m.G1
	if pT == 0 {
		goto fE
	}
fF:
	iD = 1
	p4 = m.G1
	if p4 == iD {
		c7 = aH
		c8 = eY
		c9 = aI
		da = eZ
		db = cO
		dc = iD
		goto j
	}
	goto ec
fw:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	iz = pG
	goto fx
fG:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	iC = 4
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + iC
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = e0
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + iC
	goto fF
fy:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	iA = pN
	goto fz
fA:
	pP = m.G0
	aR = pP - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 722
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16863596
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16964938
	e0 = aR
	goto fB
fC:
	m.StepsLeft = b - 1
	pR = Fn9710(m, 18698112, 17008085, e0)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto fG
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	iE = 0
	p7 = m.G1
	if p7 == 2 {
		goto fH
	}
	iF = iE
fI:
	qe = m.G1
	if qe == 2 {
		goto fJ
	}
	iG = iE
fK:
	ql = m.G1
	if ql == 0 {
		goto fL
	}
	e6 = iF
fM:
	qn = m.G1
	iH = 0
	if base.B2i32(qn == iH)|base.B2i32(iG == iH) != 0 {
		goto fN
	}
fO:
	qq = m.G1
	if qq == 0 {
		goto fP
	}
fQ:
	qB = m.G1
	if qB == 1 {
		c7 = e1
		c8 = e2
		c9 = e3
		da = e4
		db = e5
		dc = 2
		goto j
	}
	goto eg
fH:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	iF = qd
	goto fI
fR:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	iI = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + iI
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = e6
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + iI
	goto fQ
fJ:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	iG = qk
	goto fK
fL:
	qm = m.G0
	aS = qm - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 738
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16863596
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16878521
	e6 = aS
	goto fM
fN:
	m.StepsLeft = b - 1
	qo = Fn9710(m, 18698112, 17008085, e6)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		goto fR
	}
	goto fO
fP:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	iJ = 0
	qE = m.G1
	if qE == 2 {
		goto fS
	}
	iK = iJ
fT:
	qL = m.G1
	if qL == 2 {
		goto fU
	}
	iL = iJ
fV:
	qS = m.G1
	if qS == 0 {
		goto fW
	}
	fc = iK
fX:
	qU = m.G1
	iM = 0
	if base.B2i32(qU == iM)|base.B2i32(iL == iM) != 0 {
		goto fY
	}
fZ:
	qX = m.G1
	if qX == 0 {
		goto f0
	}
f1:
	q8 = m.G1
	if q8 == 1 {
		c7 = e7
		c8 = e8
		c9 = e9
		da = fa
		db = fb
		dc = 3
		goto j
	}
	goto ek
fS:
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH - 4
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	iK = qK
	goto fT
f2:
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = 0
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	iN = 4
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + iN
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = fc
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + iN
	goto f1
fU:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 4
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	iL = qR
	goto fV
fW:
	qT = m.G0
	aT = qT - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 739
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 16863596
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(aT))) = 16782133
	fc = aT
	goto fX
fY:
	m.StepsLeft = b - 1
	qV = Fn9710(m, 18698112, 17008085, fc)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		goto f2
	}
	goto fZ
f0:
	base.Wasm_trap_unreachable()
	for {
	}
el:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	iO = c3
	goto en
eo:
	if aW != 0 {
		goto f3
	}
f4:
	if az != ap {
		goto f5
	}
f6:
	if ap != 0 {
		goto f7
	}
f8:
	if aV != 0 {
		goto f9
	}
ga:
	fd = 0
	if aU == fd {
		c6 = fd
		goto s
	}
	m.StepsLeft = b - 1
	Fn9752(m, aU)
	a = m.M
	b = m.StepsLeft
	iR = fd
	goto ep
f3:
	m.StepsLeft = b - 1
	Fn9752(m, aW)
	a = m.M
	b = m.StepsLeft
	goto f4
f5:
	bx = az - 8
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if iQ != 0 {
		goto gc
	}
gd:
	if iP != 0 {
		goto ge
	}
gf:
	if bx != ap {
		bx = bx - 8
		goto gb
	}
	goto f6
gc:
	m.StepsLeft = b - 1
	Fn9752(m, iQ)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn9752(m, iP)
	a = m.M
	b = m.StepsLeft
	goto gf
f7:
	m.StepsLeft = b - 1
	Fn9752(m, ap)
	a = m.M
	b = m.StepsLeft
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn9752(m, aV)
	a = m.M
	b = m.StepsLeft
	goto ga
eq:
	m.G0 = br + 16
	iS = c6
	goto L
a6:
	ro = base.B2i32(dd == 0)
	if dd == 0 {
		iT = ro
		ff = ax
		fg = c
		fh = h
		fi = R
		fj = H
		fk = ae
		fl = d
		fm = f
		fn = e
		fo = ay
		fp = j
		fq = af
		fr = ag
		fs = ah
		ft = i
		goto bs
	}
	de = c + 24
	goto a7
a8:
	m.StepsLeft = b - 1
	rq = Fn581(m, j, de)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		p = de
		q = ax
		r = c
		s = R
		t = H
		u = ae
		v = d
		w = f
		x = e
		y = ay
		z = j
		A = af
		B = ag
		C = ah
		D = i
		E = 11
		goto a
	}
	df = rq
	goto a9
ba:
	rt = base.B2i32(df == 0)
	if df == 0 {
		iU = rt
		iV = ax
		dM = c
		iW = h
		iX = R
		iY = H
		iZ = ae
		i0 = d
		i1 = f
		i2 = e
		i3 = ay
		fu = j
		i4 = af
		i5 = ag
		i6 = ah
		i7 = i
		goto by
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return e
bb:
	m.StepsLeft = b - 1
	Fn3914(m, aY, 16825577)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		p = by
		q = bz
		r = bA
		s = bC
		t = bD
		u = bE
		v = bF
		w = bG
		x = aY
		y = bH
		z = bI
		A = bJ
		B = bK
		C = bL
		D = bM
		E = 12
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn3890(m, aZ, 7)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		p = bN
		q = bO
		r = bP
		s = bR
		t = bS
		u = bT
		v = aZ
		w = bU
		x = bV
		y = bW
		z = bX
		A = bY
		B = bZ
		C = b0
		D = b1
		E = 13
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn3890(m, b2, 7)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		p = dg
		q = dh
		r = di
		s = dk
		t = dl
		u = dm
		v = dn
		w = b2
		x = do
		y = dp
		z = dq
		A = dr
		B = ds
		C = dt
		D = du
		E = 14
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	Fn3890(m, a0, 7)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		p = b3
		q = a0
		r = b4
		s = b6
		t = b7
		u = b8
		v = b9
		w = ca
		x = cb
		y = cc
		z = cd
		A = ce
		B = cf
		C = cg
		D = ch
		E = 15
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	rH = *(*int32)(unsafe.Add(a, _consts[11]))
	dK = rH
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3887(m, dK, 16946017, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		p = dK
		q = dv
		r = dw
		s = dy
		t = dz
		u = dA
		v = dB
		w = dC
		x = dD
		y = dE
		z = dF
		A = dG
		B = dH
		C = dI
		D = dJ
		E = 16
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	rM = *(*int32)(unsafe.Add(a, _consts[11]))
	dL = rM
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3887(m, dL, 16789295, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		p = dL
		q = ff
		r = fg
		s = fi
		t = fj
		u = fk
		v = fl
		w = fm
		x = fn
		y = fo
		z = fp
		A = fq
		B = fr
		C = fs
		D = ft
		E = 17
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	rR = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	*(*int32)(unsafe.Add(a, uint32(dM))) = rR
	rS = *(*int32)(unsafe.Add(a, _consts[11]))
	fv = rS
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3887(m, fv, 16819180, dM)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		p = fv
		q = iV
		r = dM
		s = iX
		t = iY
		u = iZ
		v = i0
		w = i1
		x = i2
		y = i3
		z = fu
		A = i4
		B = i5
		C = i6
		D = i7
		E = 18
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, hP, hQ, hR, hS, hT, n, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, W, e, c4, c5, eC, c6, eD, c7, eE int32
	var c8, eF, c9, eG, da, ab, I, ia, ib, ic, id, ie, ig, ih, j, ii int32
	var eH, eI, ij, ik, il, N, db, h, aY, X, im, bX, dc, in, dd, bY int32
	var de, io, eJ, eK, ip, iq, ir, is, it, eL, iu, iv, bZ, eM, iw, df int32
	var ix, iy, iz, iA, iB, iC, iD, iE, eN, iF, iG, dg, iH, eO, iI, iJ int32
	var dh, iK, iL, iM, iN, iO, iP, eP, iQ, iR, iS, eQ, iT, eR, eS, eT int32
	var eU, d, iU, di, aZ, dj, dk, eV, iV, iW, b0, dl, ax, J, k, g int32
	var i, f, iX, eW, iY, b1, b2, iZ, i0, i1, a0, a1, i2, eX, i3, eY int32
	var i4, i5, i6, i7, i8, eZ, i9, ja, b3, e0, jb, dm, jc, jd, je, jf int32
	var jg, jh, ji, jj, e1, jk, jl, dn, jm, e2, jn, jo, do, jp, jq, jr int32
	var js, jt, ju, e3, jv, jw, jx, e4, e5, jy, e6, b4, jz, jA, jB, a2 int32
	var jC, jD, e7, e8, e9, dp, K, jE, jF, fa, jG, fb, jH, jI, a3, fc int32
	var fd, jJ, fe, dq, dr, a4, b5, a5, b6, a6, jK, ff, jL, b7, jM, jN int32
	var jO, jP, jQ, b8, jR, jS, jT, jU, b9, ds, dt, fg, jV, jW, jX, jY int32
	var jZ, j0, j1, fh, j2, j3, j4, du, dv, j5, fi, j6, j7, fj, j8, j9 int32
	var ka, kb, kc, kd, ke, ca, kf, kg, kh, fk, ki, dw, kj, cb, kk, kl int32
	var km, dx, kn, ak, a7, dy, aE, l, ac, ko, kp, a8, kq, cc, fl, kr int32
	var fm, fn, fo, ks, kt, fp, O, cd, aF, P, ku, kv, kw, ce, a9, kx int32
	var fq, cf, fr, dz, cg, dA, ky, fs, kz, kA, kB, kC, kD, ft, kE, kF int32
	var ch, fu, kG, dB, kH, kI, kJ, kK, kL, kM, kN, kO, fv, kP, kQ, dC int32
	var kR, fw, kS, kT, dD, kU, kV, kW, kX, kY, kZ, fx, k0, k1, k2, fy int32
	var k3, fz, ba, ci, cj, k4, k5, k6, bb, k7, k8, fA, fB, fC, dE, ay int32
	var dF, dG, bc, k9, Y, ck, al, la, fD, bd, fE, fF, be, lb, fG, bf int32
	var fH, fI, bg, lc, dH, bh, fJ, fK, bi, ld, fL, fM, Q, R, am, le int32
	var cl, dI, lf, fN, fO, fP, fQ, dJ, dK, cm, aG, aH, cn, fR, lg, fS int32
	var fT, co, dL, lh, fU, li, cp, dM, cq, fV, lj, lk, dN, dO, ll, dP int32
	var lm, dQ, bj, bk, bl, an, bm, cr, ln, fW, lo, cs, lp, lq, lr, ls int32
	var lt, ct, lu, lv, lw, lx, cu, dR, dS, fX, ly, lz, lA, lB, lC, lD int32
	var lE, fY, lF, lG, lH, dT, dU, lI, fZ, lJ, lK, f0, lL, lM, lN, lO int32
	var lP, lQ, lR, cv, lS, lT, lU, f1, lV, dV, lW, cw, lX, cx, lY, lZ int32
	var l2, f2, f3, bn, l3, f4, f5, cy, l4, f6, f7, aI, f8, f9, bo, ad int32
	var ae, ga, bp, bq, l5, gb, az, H, gc, gd, l6, l7, l8, ge, af, ao int32
	var gf, l9, gg, br, gh, gi, bs, ma, gj, bt, gk, gl, bu, mb, dW, bv int32
	var gm, gn, bw, mc, gp, gq, S, T, ap, md, cz, dX, me, gr, gs, gt int32
	var gu, dY, dZ, cA, aJ, aK, cB, gv, mf, gw, gx, cC, G, d0, mg, mh int32
	var mi, aA, mj, mk, gy, d1, gz, ml, cD, mm, gA, d2, gB, mn, gC, mo int32
	var gD, mp, gE, gF, gG, gH, bx, by, Z, bz, aL, mq, gI, gJ, mr, gK int32
	var d3, d4, bA, cE, bB, cF, bC, ms, gL, mt, cG, mu, mv, mw, mx, my int32
	var cH, mz, mA, mB, mC, cI, d5, d6, gM, mD, mE, mF, mG, mH, mI, mJ int32
	var gN, mK, mL, mM, d7, d8, mN, gO, mO, mP, gP, mQ, mR, mS, mT, mU int32
	var mV, mW, cJ, mX, mY, mZ, gQ, m0, d9, m1, cK, m2, m3, m4, ea, m5 int32
	var ag, gR, c, U, o, gS, L, bD, aB, bE, m6, gT, m7, aq, cL, m8 int32
	var eb, m9, na, nb, gU, aC, aa, gV, gW, nc, gX, nd, ne, gY, ec, ed int32
	var gZ, nf, ng, g0, ee, g1, g2, bF, aM, nh, g3, ni, nj, nk, cM, nl int32
	var g4, nm, g5, ef, nn, cN, g6, eg, eh, no, g7, g8, g9, ha, np, hb int32
	var nq, nr, cO, ei, ar, hc, hd, cP, he, ej, ek, hf, ns, el, hg, hh int32
	var hi, em, en, aN, aO, nt, aP, hj, nu, nv, hk, nw, hl, hm, eo, hn int32
	var ho, hp, hq, hr, hs, as, ht, aQ, at, au, hu, cQ, V, cR, hv, nx int32
	var av, ny, aR, ep, cS, nz, nA, hw, eq, nB, nC, cT, nD, cU, er, es int32
	var bG, bH, bI, bJ, nE, nF, nG, aw, nH, hx, nI, hy, hz, hA, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, nJ, hB, bT, bU, bV, ah, aS, aT, aU int32
	var aD, aV, aW, aX, nK, nL, et, hC, nM, hD, cV, nN, eu, cW, cX, cY int32
	var ev, ew, hE, hF, nO, cZ, nP, nQ, nR, nS, nT, c0, nU, nV, nW, nX int32
	var c1, ex, ey, hG, nY, nZ, n0, n1, n2, n3, n4, hH, n5, n6, n7, ez int32
	var eA, n8, hI, n9, oa, hJ, ob, oc, od, oe, of, og, oh, c2, oi, oj int32
	var ok, hK, ol, eB, om, c3, on, oo, op, hL, ai, aj, oq, hM, hN, or int32
	var os, hO, ot, bW, ou, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, ov, ow, ox, oy, oz, oA, E, oB, oC, oD int32
	F = 0
	hP = m.G1
	if hP == 2 {
		goto H
	}
	W = l0
	e = l1
	c4 = F
	c5 = F
	eC = F
	c6 = F
	eD = F
	c7 = F
	eE = F
	c8 = F
	eF = F
	c9 = F
	eG = F
	da = F
	ab = F
	I = F
I:
	ia = m.G1
	if ia == 2 {
		goto J
	}
	j = F
K:
	ii = m.G1
	if ii == 0 {
		goto L
	}
	N = eC
	db = eD
	h = eE
	aY = eF
	X = eG
M:
	im = m.G1
	if im == 0 {
		goto N
	}
	dd = c4
	bY = c6
	de = db
O:
	io = m.G1
	eJ = 0
	if base.B2i32(io == eJ)|base.B2i32(j == eJ) != 0 {
		goto P
	}
	eR = aY
Q:
	eS = dd
	eT = bY
	eU = de
	d = eR
R:
	iU = m.G1
	if iU == 0 {
		goto S
	}
	dl = eS
	ax = c5
	J = eU
	k = c7
	g = c8
	i = c9
	f = da
T:
	iX = m.G1
	if iX == 0 {
		goto U
	}
	b1 = dl
	b2 = eT
V:
	iZ = m.G1
	if iZ == 0 {
		goto W
	}
	a0 = b1
	a1 = b2
X:
	i2 = m.G1
	if a1 != 0 {
		goto Y
	}
	eX = 1
Z:
	if eX != 0 {
		goto aa
	}
	b4 = a1
ab:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	a2 = b4
ad:
	jC = m.G1
	if jC == 0 {
		goto ae
	}
	e8 = a0
	e9 = a2
af:
	dp = e8
	K = e9
l:
	jE = m.G1
	if jE == 0 {
		goto ag
	}
	a4 = W
	b5 = dp
	a5 = ax
	b6 = N
	a6 = J
ah:
	jK = m.G1
	if a6 != 0 {
		goto ai
	}
	ff = 1
aj:
	if ff != 0 {
		goto ak
	}
	cb = b5
al:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 4) != 0 {
		goto am
	}
	dx = cb
an:
	kn = m.G1
	if kn == 0 {
		ai = dx
		aj = K
		goto b
	}
	ak = a4
	a7 = dx
	dy = a5
	aE = b6
	l = K
	ac = a6
m:
	ko = m.G1
	if ko == 0 {
		goto ao
	}
	a8 = dy
ap:
	kq = m.G1
	if kq == 0 {
		goto aq
	}
	O = a7
	cd = a8
	aF = aE
	P = ab
ar:
	ku = m.G1
	if ku == 0 {
		goto as
	}
	ce = cd
	a9 = k
at:
	kx = m.G1
	if kx == 0 {
		goto au
	}
	dz = ce
	cg = h
	dA = I
av:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(j == 5) != 0 {
		goto aw
	}
	fz = dz
ax:
	ba = fz
	ci = cg
	cj = dA
n:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	bb = ba
az:
	k7 = m.G1
	if k7 == 0 {
		goto aA
	}
	fB = l
	fC = a9
aB:
	dE = bb
	ay = fB
	dF = fC
	dG = ci
	bc = cj
o:
	k9 = m.G1
	if k9 == 0 {
		goto aC
	}
	bj = ak
	bk = dE
	bl = aF
	an = ay
	bm = dF
	cr = dG
aD:
	ln = m.G1
	if bm != 0 {
		goto aE
	}
	fW = 1
aF:
	if fW != 0 {
		goto aG
	}
	cw = O
aH:
	lX = m.G1
	if lX != 0 {
		goto aI
	}
	cx = cw + (P - bj)
aJ:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(j == 8) != 0 {
		goto aK
	}
	f2 = cw
aL:
	f3 = cx
	bn = f2
aM:
	l3 = m.G1
	if l3 == 0 {
		goto aN
	}
	aI = f3
	f8 = bn
	f9 = bk
	bo = bl
	ad = an
	ae = bm
	ga = cr
	bp = P
	bq = bc
aO:
	l5 = m.G1
	if l5 == 0 {
		goto aP
	}
	gb = f8
	az = ga
aQ:
	H = gb
	gc = f9
	gd = ac
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = m.G1
	if l6 == 0 {
		goto aS
	}
	G = gc
	d0 = gd
aT:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(j == 9) != 0 {
		goto aU
	}
	aA = H
aV:
	mj = m.G1
	if mj == 0 {
		goto aW
	}
	d1 = d0
aX:
	gz = 0
	ml = m.G1
	if ml == gz {
		bx = aI
		by = G
		Z = ad
		bz = d1
		aL = gz
		goto g
	}
	cD = d1
aY:
	mm = m.G1
	if mm != 0 {
		goto aZ
	}
	gA = 1
	d2 = G + gA
	gB = 0
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	gC = mn & gA
	if gC == gB {
		bx = gC
		by = G
		Z = d2
		bz = cD
		aL = gB
		goto g
	}
	mo = base.B2i32(uint32(G) <= uint32(ae))
	if uint32(G) <= uint32(ae) {
		bx = mo
		by = G
		Z = d2
		bz = cD
		aL = -1
		goto g
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(G-1))))
	mp = base.B2i32(gD == 13)
	if gD == 13 {
		goto a0
	}
	gE = -1
a1:
	gF = mp
	gG = d2
	gH = gE
a2:
	bx = gF
	by = G
	Z = gG
	bz = cD
	aL = gH
g:
	mq = m.G1
	if mq == 0 {
		goto a3
	}
	bA = bx
	cE = aL
	bB = by
	cF = bo
	bC = bz
a4:
	ms = m.G1
	if bC != 0 {
		goto a5
	}
	gL = 1
a6:
	if gL != 0 {
		goto a7
	}
	cK = cE
a8:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(j == 11) != 0 {
		goto a9
	}
	ea = cK
ba:
	m5 = m.G1
	if m5 == 0 {
		ai = ea
		aj = Z
		goto b
	}
	ag = bA
	gR = ea
	c = bB
	U = cF
	o = Z
	gS = bC
	L = ae
	bD = az
	aB = bp
	bE = bq
bb:
	m6 = m.G1
	if m6 == 0 {
		goto bc
	}
	aq = gR
	cL = gS
bd:
	m8 = m.G1
	if m8 == 0 {
		goto be
	}
	eb = cL
bf:
	m9 = m.G1
	if m9 == 0 {
		goto bg
	}
	gU = aq
	aC = eb
bh:
	aa = gU
	gV = bD
	gW = bE
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = m.G1
	if nc == 0 {
		goto bj
	}
	bF = gV
	aM = gW
bk:
	nh = m.G1
	if bF != 0 {
		goto bl
	}
	g3 = 1
bm:
	if g3 == 0 {
		ef = bF
		goto p
	}
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(j == 12) != 0 {
		goto bn
	}
	cM = bF
bo:
	nl = m.G1
	if nl == 0 {
		goto bp
	}
	ef = cM
p:
	nn = m.G1
	if nn == 0 {
		goto bq
	}
	eg = aa
	eh = ef
br:
	no = m.G1
	if no == 0 {
		bK = eg
		bL = U
		bM = aC
		bN = eh
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = aM
		goto h
	}
	g7 = eg
	g8 = aC
	g9 = eh
	ha = aM
bs:
	np = m.G1
	if np == 0 {
		goto bt
	}
	hq = g7
	hr = U
	hs = g8
	as = g9
	ht = g
	aQ = i
	at = aB
	au = ha
bu:
	hu = hq
	cQ = hr
	V = hs
	cR = ht
	hv = f
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = m.G1
	if nx == 0 {
		goto bw
	}
	bG = hu
	bH = cQ
	bI = cR
	bJ = hv
bx:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(j == 13) != 0 {
		goto by
	}
	aw = V
bz:
	nH = m.G1
	if nH == 0 {
		goto bA
	}
	hA = bG
bB:
	bK = hA
	bL = bH
	bM = aw
	bN = as
	bO = bI
	bP = aQ
	bQ = bJ
	bR = at
	bS = au
h:
	nJ = m.G1
	if nJ != 0 {
		goto bC
	}
	hB = 0
bD:
	bT = ag
	bU = bK
	bV = bL
	ah = o
	aS = bM
	aT = bN
	aU = bO
	aD = hB
	aV = bQ
	aW = bR
	aX = bS
i:
	nK = m.G1
	nL = m.G1
	if nL != 0 {
		goto bE
	}
	et = ah - (L + aD)
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	nM = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cV = nM - hD
	nN = base.B2i32(et < cV)
	if et < cV {
		goto bF
	}
	eu = cV
bG:
	cW = hC
	cX = eu
	cY = hD
	ev = cV
	ew = nN
	hE = base.B2i32(0 < eu)
bH:
	if hE != 0 {
		goto bI
	}
	hF = 1
bJ:
	if hF != 0 {
		goto bK
	}
	c3 = cX
bL:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(j == 15) != 0 {
		goto bM
	}
	hL = c3
bN:
	ai = hL
	aj = ah
b:
	oq = m.G1
	if oq == 0 {
		goto bO
	}
bP:
	bW = ai
j:
	ou = m.G1
	if ou == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + -64
	hT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(n)))
	hV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	h1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	h2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	h3 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	h4 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	h5 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = hU
	e = h9
	c4 = hV
	c5 = hW
	eC = hX
	c6 = hZ
	eD = hY
	c7 = h0
	eE = h1
	c8 = h2
	eF = h3
	c9 = h4
	eG = h5
	da = h6
	ab = h7
	I = h8
	goto I
a:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = D
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = C
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - -64
	m.StepsLeft = b
	return 0
J:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	j = ih
	goto K
L:
	eH = m.G0
	eI = eH - 1024
	m.G0 = eI
	ij = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(W)+4))
	il = *(*int32)(unsafe.Add(a, uint32(W)))
	N = il
	db = eH
	h = ik
	aY = ij
	X = eI
	goto M
N:
	if aY != 0 {
		eS = c4
		eT = c6
		eU = db
		d = aY
		goto R
	}
	bX = 2
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	in = base.B2i32(dc == bX)
	if dc == bX {
		bW = bX
		goto j
	}
	dd = bX
	bY = dc
	de = in
	goto O
P:
	eK = 0
	ip = m.G1
	if ip == 2 {
		goto bR
	}
	bZ = bY
	eM = eK
bS:
	iw = m.G1
	if iw != 0 {
		goto bT
	}
	df = 0
bU:
	ix = m.G1
	iy = m.G1
	if iy == 2 {
		goto bV
	}
	eN = eK
bW:
	if base.B2i32(ix == 0)|base.B2i32(eN == 0) != 0 {
		goto bX
	}
	dg = bZ
bY:
	iH = m.G1
	if iH == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iT = m.G1
	if iT == 1 {
		p = W
		q = dd
		r = c5
		s = N
		t = bY
		u = de
		v = c7
		w = h
		x = c8
		y = aY
		z = c9
		A = da
		B = ab
		C = I
		D = 0
		goto a
	}
	eR = eQ
	goto Q
b0:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bZ
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = df
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	eQ = 0
	goto q
bR:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 8
	it = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(eL)))
	iv = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bZ = iu
	eM = iv
	goto bS
bT:
	df = eM
	goto bU
bV:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	eN = iE
	goto bW
bX:
	m.StepsLeft = b - 1
	iF = Fn3462(m, bZ)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto b0
	}
	dg = iF
	goto bY
bZ:
	if dg < 0 {
		dh = df
		goto r
	}
	eO = dg & 16777215
	iI = *(*int32)(unsafe.Add(a, _consts[12]))
	if iI <= eO {
		dh = 0
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eO<<4)+uint32(_consts[13])))
	dh = iJ
r:
	eQ = dh
	goto q
S:
	di = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ == di {
		bW = di
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dj <= dk {
		bW = di
		goto j
	}
	eV = aZ + 16
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if iV&32 != 0 {
		goto b1
	}
	b0 = eV
b2:
	dl = base.B2i32(N == 2)
	ax = aZ
	J = b0 + dj
	k = b0 + dk
	g = b0
	i = dj
	f = dk
	goto T
b1:
	iW = *(*int32)(unsafe.Add(a, uint32(eV)))
	b0 = iW
	goto b2
U:
	if dl == 0 {
		goto b3
	}
b4:
	b1 = base.B2i32(h <= 0)
	b2 = J
	goto V
b3:
	eW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iY = base.B2i32(eW == 0)
	if eW == 0 {
		ak = W
		a7 = iY
		dy = ax
		aE = N
		l = J
		ac = J
		goto m
	}
	goto b4
W:
	if b1 != 0 {
		dp = b1
		K = b2
		goto l
	}
	i0 = base.B2i32(uint32(i-f) <= uint32(h))
	if uint32(i-f) <= uint32(h) {
		dp = i0
		K = b2
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = k + h
	a1 = i1
	goto X
Y:
	eX = i2
	goto Z
aa:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(j == 1) != 0 {
		goto b5
	}
	e6 = a1
b6:
	b4 = e6
	goto ab
b5:
	eY = 0
	i4 = m.G1
	if i4 == 2 {
		goto b7
	}
	b3 = ax
	e0 = eY
b8:
	jb = m.G1
	if jb != 0 {
		goto b9
	}
	dm = 0
ca:
	jc = m.G1
	jd = m.G1
	if jd == 2 {
		goto cb
	}
	e1 = eY
cc:
	if base.B2i32(jc == 0)|base.B2i32(e1 == 0) != 0 {
		goto cd
	}
	dn = b3
ce:
	jm = m.G1
	if jm == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e5 = 1
	jy = m.G1
	if jy == e5 {
		p = W
		q = a0
		r = ax
		s = N
		t = a1
		u = J
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = e5
		goto a
	}
	e6 = e4
	goto b6
cg:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b3
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = dm
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	e4 = 0
	goto s
b7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 8
	i8 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	b3 = i9
	e0 = ja
	goto b8
b9:
	dm = e0
	goto ca
cb:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	e1 = jj
	goto cc
cd:
	m.StepsLeft = b - 1
	jk = Fn3462(m, b3)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto cg
	}
	dn = jk
	goto ce
cf:
	if dn < 0 {
		do = dm
		goto t
	}
	e2 = dn & 16777215
	jn = *(*int32)(unsafe.Add(a, _consts[12]))
	if jn <= e2 {
		do = 0
		goto t
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e2<<4)+uint32(_consts[13])))
	do = jo
t:
	e4 = do
	goto s
ac:
	m.StepsLeft = b - 1
	jA = Fn6995(m, b4, k, a0, J)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		p = W
		q = a0
		r = ax
		s = N
		t = b4
		u = J
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 2
		goto a
	}
	a2 = jA
	goto ad
ae:
	jD = base.B2i32(uint32(J) < uint32(a2))
	if uint32(J) < uint32(a2) {
		goto ch
	}
	e7 = a2
ci:
	e8 = jD
	e9 = e7
	goto af
ch:
	e7 = J
	goto ci
ag:
	jF = base.B2i32(N != 2)
	if N != 2 {
		ak = W
		a7 = jF
		dy = ax
		aE = N
		l = K
		ac = J
		goto m
	}
	fa = 0
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if jG&1 == fa {
		a3 = fa
		goto k
	}
	if uint32(K) <= uint32(k) {
		a3 = 0
		goto k
	}
	fb = K - 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if jH != 10 {
		a3 = 0
		goto k
	}
	if uint32(k) < uint32(fb) {
		goto cj
	}
ck:
	a3 = -1
k:
	fc = a3 + (K - k)
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	jJ = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = jJ - fe
	if fc < dq {
		goto cl
	}
	dr = dq
cm:
	a4 = fd
	b5 = dr
	a5 = fe
	b6 = dq
	a6 = base.B2i32(0 < dr)
	goto ah
cj:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	if jI == 13 {
		a3 = -2
		goto k
	}
	goto ck
cl:
	dr = fc
	goto cm
ai:
	ff = jK
	goto aj
ak:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(j == 3) != 0 {
		goto cn
	}
	dw = b5
co:
	kj = m.G1
	if kj == 0 {
		ai = dw
		aj = K
		goto b
	}
	cb = dw
	goto al
cn:
	b7 = 0
	jM = m.G1
	if jM == 2 {
		goto cp
	}
	b9 = b7
	ds = b7
	dt = d
	fg = b7
cq:
	jV = m.G1
	if jV == 2 {
		goto cr
	}
	fh = b7
cs:
	j2 = m.G1
	if j2 == 0 {
		goto ct
	}
	du = dt
	dv = fg
cu:
	j5 = m.G1
	fi = 0
	if base.B2i32(j5 == fi)|base.B2i32(fh == fi) != 0 {
		goto cv
	}
	fj = b9
cw:
	j8 = m.G1
	if j8 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ki = m.G1
	if ki == 1 {
		p = a4
		q = b5
		r = a5
		s = b6
		t = K
		u = a6
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 3
		goto a
	}
	dw = fk
	goto co
cp:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 16
	jQ = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(b8)))
	jS = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = jR
	ds = jS
	dt = jT
	fg = jU
	goto cq
cy:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dv
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 16
	fk = 0
	goto u
cr:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	fh = j1
	goto cs
ct:
	j3 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	j4 = Fn3458(m, dt)
	a = m.M
	b = m.StepsLeft
	du = j4
	dv = j3
	goto cu
cv:
	m.StepsLeft = b - 1
	j6 = Fn7442(m, dv, b9, ds, du)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cy
	}
	fj = j6
	goto cw
cx:
	fk = fj
	goto u
am:
	m.StepsLeft = b - 1
	kl = Fn994(m, a4, a5, cb, d)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		p = a4
		q = cb
		r = a5
		s = b6
		t = K
		u = a6
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 4
		goto a
	}
	dx = kl
	goto an
ao:
	kp = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	a8 = kp
	goto ap
aq:
	switch a8 {
	case 0:
	case 1:
		aI = ak
		f8 = a7
		f9 = a8
		bo = aE
		ad = l
		ae = k
		ga = h
		bp = ab
		bq = I
		goto aO
	default:
		ag = ak
		gR = a7
		c = a8
		U = aE
		o = l
		gS = ac
		L = k
		bD = h
		aB = ab
		bE = I
		goto bb
	}
	cc = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = cc + k
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if kr != 10 {
		goto cA
	}
	fm = cc + 1
	if l != k+fm {
		cc = fm
		goto cz
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	fo = fn + 16
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+1)))
	if ks&32 != 0 {
		goto cB
	}
	fp = fo
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l - fp
	bW = 2
	goto j
cA:
	O = cc
	cd = base.B2i32(h <= 0)
	aF = fl
	P = g + f
	goto ar
cB:
	kt = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = kt
	goto cC
as:
	if cd != 0 {
		dE = cd
		ay = l
		dF = k
		dG = h
		bc = I
		goto o
	}
	kv = base.B2i32(uint32(l-P-O) <= uint32(h))
	if uint32(l-P-O) <= uint32(h) {
		dE = kv
		ay = l
		dF = k
		dG = h
		bc = I
		goto o
	}
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = kw
	a9 = g + (h + f) + O
	goto at
au:
	if ce != 0 {
		ba = ce
		ci = h
		cj = I
		goto n
	}
	fq = 0
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	fr = base.B2i32(cf == 2)
	if cf == 2 {
		ba = fq
		ci = cf
		cj = fr
		goto n
	}
	dz = fq
	cg = cf
	dA = fr
	goto av
aw:
	fs = 0
	kz = m.G1
	if kz == 2 {
		goto cD
	}
	ch = cg
	fu = fs
cE:
	kG = m.G1
	if kG != 0 {
		goto cF
	}
	dB = 0
cG:
	kH = m.G1
	kI = m.G1
	if kI == 2 {
		goto cH
	}
	fv = fs
cI:
	if base.B2i32(kH == 0)|base.B2i32(fv == 0) != 0 {
		goto cJ
	}
	dC = ch
cK:
	kR = m.G1
	if kR == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k3 = m.G1
	if k3 == 1 {
		p = ak
		q = O
		r = dz
		s = aF
		t = l
		u = ac
		v = a9
		w = cg
		x = g
		y = d
		z = i
		A = f
		B = P
		C = dA
		D = 5
		goto a
	}
	fz = fy
	goto ax
cM:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ch
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = dB
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 8
	fy = 0
	goto v
cD:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 8
	kD = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(ft)))
	kF = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	ch = kE
	fu = kF
	goto cE
cF:
	dB = fu
	goto cG
cH:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	fv = kO
	goto cI
cJ:
	m.StepsLeft = b - 1
	kP = Fn3462(m, ch)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		goto cM
	}
	dC = kP
	goto cK
cL:
	if dC < 0 {
		dD = dB
		goto w
	}
	fw = dC & 16777215
	kS = *(*int32)(unsafe.Add(a, _consts[12]))
	if kS <= fw {
		dD = 0
		goto w
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fw<<4)+uint32(_consts[13])))
	dD = kT
w:
	fy = dD
	goto v
ay:
	m.StepsLeft = b - 1
	k5 = Fn6995(m, ba, aF, a9, l)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		p = ak
		q = O
		r = ba
		s = aF
		t = l
		u = ac
		v = a9
		w = ci
		x = g
		y = d
		z = i
		A = f
		B = P
		C = cj
		D = 6
		goto a
	}
	bb = k5
	goto az
aA:
	k8 = base.B2i32(uint32(l) < uint32(bb))
	if uint32(l) < uint32(bb) {
		goto cN
	}
	fA = bb
cO:
	fB = fA
	fC = k8
	goto aB
cN:
	fA = l
	goto cO
aC:
	Y = aF
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = 0
	al = ay - Y
	if Y&3 == ck {
		goto x
	}
	if al == 0 {
		goto x
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if la == 10 {
		goto cQ
	}
	fD = 1
	bd = al - fD
	fE = 0
	fF = base.B2i32(bd != fE)
	be = Y + fD
	if be&3 == fE {
		Q = be
		R = bd
		am = fF
		goto c
	}
	if bd == 0 {
		Q = be
		R = bd
		am = fF
		goto c
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if lb == 10 {
		aG = be
		aH = bd
		goto e
	}
	fG = 2
	bf = al - fG
	fH = 0
	fI = base.B2i32(bf != fH)
	bg = Y + fG
	if bg&3 == fH {
		Q = bg
		R = bf
		am = fI
		goto c
	}
	if bf == 0 {
		Q = bg
		R = bf
		am = fI
		goto c
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if lc == 10 {
		aG = bg
		aH = bf
		goto e
	}
	dH = 3
	bh = al - dH
	fJ = 0
	fK = base.B2i32(bh != fJ)
	bi = Y + dH
	if bi&dH == fJ {
		Q = bi
		R = bh
		am = fK
		goto c
	}
	if bh == 0 {
		Q = bi
		R = bh
		am = fK
		goto c
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ld == 10 {
		aG = bi
		aH = bh
		goto e
	}
	fL = 4
	fM = al - fL
	Q = Y + fL
	R = fM
	am = base.B2i32(fM != 0)
c:
	if am == 0 {
		goto y
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if le == 10 {
		dK = Q
		cm = R
		goto z
	}
	if uint32(R) < 4 {
		dK = Q
		cm = R
		goto z
	}
	cl = Q
	dI = R
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cl)))
	fN = lf ^ 168430090
	fO = -2139062144
	if (16843008-fN|fN)&fO != fO {
		aG = cl
		aH = dI
		goto e
	}
	fP = 4
	fQ = cl + fP
	dJ = dI - fP
	if 3 < uint32(dJ) {
		cl = fQ
		dI = dJ
		goto cR
	}
	dK = fQ
	cm = dJ
z:
	if cm == 0 {
		goto y
	}
	aG = dK
	aH = cm
e:
	cn = aG
	fR = aH
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if 10 == lg {
		goto cT
	}
	fS = 1
	fT = fR - fS
	if fT != 0 {
		cn = cn + fS
		fR = fT
		goto cS
	}
y:
	co = 0
cU:
	if co == 0 {
		cp = ay
		dM = ck
		goto A
	}
	dL = co + 1
	if uint32(ay) <= uint32(dL) {
		cp = ay
		dM = ck
		goto A
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if lh != 10 {
		Y = dL
		goto cP
	}
	fU = 2
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	cp = co + fU
	dM = li << 1 & fU
A:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = cq + 16
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	if lj&32 != 0 {
		goto cV
	}
	dN = fV
cW:
	dO = cp - dM - P - O
	ll = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	dP = ll + dN - P - O
	lm = base.B2i32(dO < dP)
	if dO < dP {
		goto cX
	}
	dQ = dP
cY:
	bj = dN
	bk = dQ
	bl = cq
	an = cp
	bm = base.B2i32(0 < dQ)
	cr = lm
	goto aD
x:
	Q = Y
	R = al
	am = base.B2i32(al != ck)
	goto c
cQ:
	aG = Y
	aH = al
	goto e
cT:
	co = cn
	goto cU
cV:
	lk = *(*int32)(unsafe.Add(a, uint32(fV)))
	dN = lk
	goto cW
cX:
	dQ = dO
	goto cY
aE:
	fW = ln
	goto aF
aG:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(j == 7) != 0 {
		goto cZ
	}
	dV = O
c0:
	lW = m.G1
	if lW == 0 {
		f3 = bj
		bn = dV
		goto aM
	}
	cw = dV
	goto aH
cZ:
	cs = 0
	lp = m.G1
	if lp == 2 {
		goto c1
	}
	cu = cs
	dR = cs
	dS = d
	fX = cs
c2:
	ly = m.G1
	if ly == 2 {
		goto c3
	}
	fY = cs
c4:
	lF = m.G1
	if lF == 0 {
		goto c5
	}
	dT = dS
	dU = fX
c6:
	lI = m.G1
	fZ = 0
	if base.B2i32(lI == fZ)|base.B2i32(fY == fZ) != 0 {
		goto c7
	}
	f0 = cu
c8:
	lL = m.G1
	if lL == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lV = m.G1
	if lV == 1 {
		p = bj
		q = O
		r = bk
		s = bl
		t = an
		u = ac
		v = bm
		w = cr
		x = g
		y = d
		z = i
		A = f
		B = P
		C = bc
		D = 7
		goto a
	}
	dV = f1
	goto c0
c1:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 16
	lt = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(ct)))
	lv = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = lu
	dR = lv
	dS = lw
	fX = lx
	goto c2
da:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = dU
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	f1 = 0
	goto B
c3:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	fY = lE
	goto c4
c5:
	lG = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	lH = Fn3458(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = lH
	dU = lG
	goto c6
c7:
	m.StepsLeft = b - 1
	lJ = Fn7442(m, dU, cu, dR, dT)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto da
	}
	f0 = lJ
	goto c8
c9:
	f1 = f0
	goto B
aI:
	cx = bj
	goto aJ
aK:
	m.StepsLeft = b - 1
	lZ = Fn994(m, bl, cx, bk, d)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		p = cx
		q = cw
		r = bk
		s = bl
		t = an
		u = ac
		v = bm
		w = cr
		x = g
		y = d
		z = i
		A = f
		B = P
		C = bc
		D = 8
		goto a
	}
	f2 = lZ
	goto aL
aN:
	if uint32(ac) <= uint32(an) {
		ai = bn
		aj = an
		goto b
	}
	f4 = g + i
	f5 = f4 - an
	cy = an
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if l4 != 10 {
		ai = bn
		aj = cy
		goto b
	}
	f6 = 1
	f7 = f5 - f6
	if f7 != 0 {
		f5 = f7
		cy = cy + f6
		goto db
	}
	ai = bn
	aj = f4
	goto b
aP:
	gb = ae
	az = bo + 16
	goto aQ
aS:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if l7&32 != 0 {
		goto dc
	}
	ge = az
dd:
	af = int32(*(*int8)(unsafe.Add(a, uint32(ge))))
	ao = ad - H
	gf = 0
	if H&3 == gf {
		goto C
	}
	if ao == 0 {
		goto C
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l9 == af&255 {
		goto de
	}
	gg = 1
	br = ao - gg
	gh = 0
	gi = base.B2i32(br != gh)
	bs = H + gg
	if bs&3 == gh {
		S = bs
		T = br
		ap = gi
		goto d
	}
	if br == 0 {
		S = bs
		T = br
		ap = gi
		goto d
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ma == af&255 {
		aJ = bs
		aK = br
		goto f
	}
	gj = 2
	bt = ao - gj
	gk = 0
	gl = base.B2i32(bt != gk)
	bu = H + gj
	if bu&3 == gk {
		S = bu
		T = bt
		ap = gl
		goto d
	}
	if bt == 0 {
		S = bu
		T = bt
		ap = gl
		goto d
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if mb == af&255 {
		aJ = bu
		aK = bt
		goto f
	}
	dW = 3
	bv = ao - dW
	gm = 0
	gn = base.B2i32(bv != gm)
	bw = H + dW
	if bw&dW == gm {
		S = bw
		T = bv
		ap = gn
		goto d
	}
	if bv == 0 {
		S = bw
		T = bv
		ap = gn
		goto d
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if mc == af&255 {
		aJ = bw
		aK = bv
		goto f
	}
	gp = 4
	gq = ao - gp
	S = H + gp
	T = gq
	ap = base.B2i32(gq != 0)
d:
	if ap == 0 {
		goto D
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if md == af&255 {
		dZ = S
		cA = T
		goto E
	}
	if uint32(T) < 4 {
		dZ = S
		cA = T
		goto E
	}
	cz = S
	dX = T
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(cz)))
	gr = me ^ af&255*16843009
	gs = -2139062144
	if (16843008-gr|gr)&gs != gs {
		aJ = cz
		aK = dX
		goto f
	}
	gt = 4
	gu = cz + gt
	dY = dX - gt
	if 3 < uint32(dY) {
		cz = gu
		dX = dY
		goto df
	}
	dZ = gu
	cA = dY
E:
	if cA == 0 {
		goto D
	}
	aJ = dZ
	aK = cA
f:
	cB = aJ
	gv = aK
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if af&255 == mf {
		goto dh
	}
	gw = 1
	gx = gv - gw
	if gx != 0 {
		cB = cB + gw
		gv = gx
		goto dg
	}
D:
	cC = 0
di:
	if cC == 0 {
		bx = aI
		by = cC
		Z = ad
		bz = af
		aL = 0
		goto g
	}
	G = cC
	d0 = af
	goto aT
dc:
	l8 = *(*int32)(unsafe.Add(a, uint32(az)))
	ge = l8
	goto dd
C:
	S = H
	T = ao
	ap = base.B2i32(ao != gf)
	goto d
de:
	aJ = H
	aK = ao
	goto f
dh:
	cC = cB
	goto di
aU:
	m.StepsLeft = b - 1
	mh = Fn6995(m, d, H, G, ad)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		p = aI
		q = H
		r = G
		s = bo
		t = ad
		u = d0
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 9
		goto a
	}
	aA = mh
	goto aV
aW:
	mk = base.B2i32(aA == G)
	if aA == G {
		cD = mk
		goto aY
	}
	gy = base.B2i32(uint32(aA) < uint32(ad))
	if uint32(aA) < uint32(ad) {
		H = aA
		gc = G
		gd = gy
		goto aR
	}
	d1 = gy
	goto aX
aZ:
	gF = aI
	gG = ad
	gH = aA
	goto a2
a0:
	gE = -2
	goto a1
a3:
	gI = Z + (aL - ae)
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	mr = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = mr - gK
	if gI < d3 {
		goto dj
	}
	d4 = d3
dk:
	bA = gJ
	cE = d4
	bB = gK
	cF = d3
	bC = base.B2i32(0 < d4)
	goto a4
dj:
	d4 = gI
	goto dk
a5:
	gL = ms
	goto a6
a7:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(j == 10) != 0 {
		goto dl
	}
	d9 = cE
dm:
	m1 = m.G1
	if m1 == 0 {
		ai = d9
		aj = Z
		goto b
	}
	cK = d9
	goto a8
dl:
	cG = 0
	mu = m.G1
	if mu == 2 {
		goto dn
	}
	cI = cG
	d5 = cG
	d6 = d
	gM = cG
do:
	mD = m.G1
	if mD == 2 {
		goto dp
	}
	gN = cG
dq:
	mK = m.G1
	if mK == 0 {
		goto dr
	}
	d7 = d6
	d8 = gM
ds:
	mN = m.G1
	gO = 0
	if base.B2i32(mN == gO)|base.B2i32(gN == gO) != 0 {
		goto dt
	}
	gP = cI
du:
	mQ = m.G1
	if mQ == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m0 = m.G1
	if m0 == 1 {
		p = bA
		q = cE
		r = bB
		s = cF
		t = Z
		u = bC
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 10
		goto a
	}
	d9 = gQ
	goto dm
dn:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 16
	my = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(cH)))
	mA = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = mz
	d5 = mA
	d6 = mB
	gM = mC
	goto do
dw:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = 0
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = d8
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	gQ = 0
	goto F
dp:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	gN = mJ
	goto dq
dr:
	mL = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mM = Fn3458(m, d6)
	a = m.M
	b = m.StepsLeft
	d7 = mM
	d8 = mL
	goto ds
dt:
	m.StepsLeft = b - 1
	mO = Fn7442(m, d8, cI, d5, d7)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto dw
	}
	gP = mO
	goto du
dv:
	gQ = gP
	goto F
a9:
	m.StepsLeft = b - 1
	m3 = Fn994(m, bA, bB, cK, d)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		p = bA
		q = cK
		r = bB
		s = cF
		t = Z
		u = bC
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 11
		goto a
	}
	ea = m3
	goto ba
bc:
	gT = o - L
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	aq = gT
	cL = base.B2i32(gT+m7&1 <= c)
	goto bd
be:
	if cL != 0 {
		bK = aq
		bL = U
		bM = cL
		bN = bD
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = bE
		goto h
	}
	eb = base.B2i32(aq < 1024)
	goto bf
bg:
	if eb == 0 {
		goto dx
	}
dy:
	nb = base.B2i32(uint32(o) < uint32(c+L))
	if uint32(o) < uint32(c+L) {
		bK = aq
		bL = U
		bM = nb
		bN = bD
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = bE
		goto h
	}
	gU = L
	aC = U + 16
	goto bh
dx:
	na = base.B2i32(aq != c)
	if aq != c {
		g7 = aq
		g8 = na
		g9 = bD
		ha = bE
		goto bs
	}
	goto dy
bj:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	nd = base.B2i32(gX&32 == 0)
	if gX&32 == 0 {
		goto dz
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aC)))
	gY = ne
dA:
	if c != 0 {
		goto dB
	}
dC:
	g2 = 0
dD:
	bF = g2
	aM = nd
	goto bk
dz:
	gY = aC
	goto dA
dB:
	ec = aa
	ed = gY
	gZ = c
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	g0 = nf - ng
	if g0 != 0 {
		g2 = g0
		goto dD
	}
	ee = 1
	g1 = gZ - ee
	if g1 != 0 {
		ec = ec + ee
		ed = ed + ee
		gZ = g1
		goto dE
	}
	goto dC
bl:
	g3 = nh
	goto bm
bn:
	m.StepsLeft = b - 1
	nj = Fn7000(m, d, L, aa, o)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		p = ag
		q = aa
		r = c
		s = U
		t = o
		u = aC
		v = L
		w = bF
		x = g
		y = d
		z = i
		A = f
		B = aB
		C = aM
		D = 12
		goto a
	}
	cM = nj
	goto bo
bp:
	g4 = base.B2i32(aa != cM)
	if aa != cM {
		ef = g4
		goto p
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	g5 = 0 - nm&1
	bT = g5
	bU = aa
	bV = U
	ah = aa + c
	aS = aC
	aT = g4
	aU = g
	aD = c & g5
	aV = f
	aW = aB
	aX = aM
	goto i
bq:
	cN = aa + 1
	g6 = base.B2i32(uint32(c+cN) <= uint32(o))
	if uint32(c+cN) <= uint32(o) {
		aa = cN
		gV = g6
		gW = aM
		goto bi
	}
	eg = cN
	eh = g6
	goto br
bt:
	hb = U + 16
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if nq&32 != 0 {
		goto dF
	}
	cO = hb
dG:
	ei = -1024
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = ei + X
	*(*int32)(unsafe.Add(a, uint32(ar+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1024))) = c
	hc = ei + 32
	if hc != 0 {
		ei = hc
		goto dH
	}
	hd = c - 2
	cP = c - 1
	he = cP & 3
	if he != 0 {
		goto dI
	}
	em = cP
	en = cO
dJ:
	if 3 <= uint32(hd) {
		goto dK
	}
	hn = em
	ho = en
dL:
	hp = 0
	hq = hn
	hr = ho
	hs = L
	as = cO - 1
	ht = hd
	aQ = hp
	at = base.B2i32(c <= hp)
	au = cP
	goto bu
dF:
	nr = *(*int32)(unsafe.Add(a, uint32(hb)))
	cO = nr
	goto dG
dI:
	ej = cP
	ek = cO
	hf = he
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(X+ns<<2))) = ej
	el = 1
	hg = ej - el
	hh = ek + el
	hi = hf - el
	if hi != 0 {
		ej = hg
		ek = hh
		hf = hi
		goto dM
	}
	em = hg
	en = hh
	goto dJ
dK:
	aN = em
	aO = en
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 2
	*(*int32)(unsafe.Add(a, uint32(X+nt<<(uint(aP)%32)))) = aN
	hj = 1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hj))))
	*(*int32)(unsafe.Add(a, uint32(X+nu<<(uint(aP)%32)))) = aN - hj
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	*(*int32)(unsafe.Add(a, uint32(X+nv<<(uint(aP)%32)))) = aN - aP
	hk = 3
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hk))))
	*(*int32)(unsafe.Add(a, uint32(X+nw<<(uint(aP)%32)))) = aN - hk
	hl = 4
	hm = aO + hl
	eo = aN - hl
	if eo != 0 {
		aN = eo
		aO = hm
		goto dN
	}
	hn = eo
	ho = hm
	goto dL
bw:
	av = o - V
	ny = base.B2i32(av < c)
	if av < c {
		bT = ag
		bU = ny
		bV = cQ
		ah = o
		aS = V
		aT = as
		aU = cR
		aD = aQ
		aV = av
		aW = at
		aX = au
		goto i
	}
	if at != 0 {
		cU = c
		er = cQ
		es = cR
		goto dO
	}
	aR = au
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = V + aR
	cS = c
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(cS+as))))
	if nz != nA {
		goto dR
	}
	hw = 1
	eq = cS - hw
	if 0 < eq {
		ep = ep - hw
		cS = eq
		goto dQ
	}
	cU = aR - c + 1
	er = eq
	es = aR
dO:
	if cU < 0 {
		bK = cU
		bL = er
		bM = V
		bN = as
		bO = es
		bP = aQ
		bQ = av
		bR = at
		bS = au
		goto h
	}
	bG = cU + V
	bH = er
	bI = es
	bJ = av
	goto bx
dS:
	bT = ag
	bU = nD
	bV = cS
	ah = o
	aS = V
	aT = as
	aU = cT
	aD = aQ
	aV = av
	aW = at
	aX = au
	goto i
dR:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(V+aR))))
	nC = *(*int32)(unsafe.Add(a, uint32(X+nB<<2)))
	cT = aR + nC
	nD = base.B2i32(cT < av)
	if cT < av {
		aR = cT
		goto dP
	}
	goto dS
by:
	m.StepsLeft = b - 1
	nF = Fn6995(m, d, V, bG, o)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		p = ag
		q = bG
		r = c
		s = bH
		t = o
		u = V
		v = L
		w = as
		x = bI
		y = d
		z = aQ
		A = bJ
		B = at
		C = au
		D = 13
		goto a
	}
	aw = nF
	goto bz
bA:
	hx = base.B2i32(bG != aw)
	if hx == 0 {
		goto dT
	}
	hz = base.B2i32(uint32(aw) < uint32(o))
	if uint32(aw) < uint32(o) {
		hu = hz
		cQ = bH
		V = aw
		cR = bI
		hv = bJ
		goto bv
	}
	hA = hz
	goto bB
dT:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	hy = 0 - nI&1
	bT = hy
	bU = hx
	bV = bH
	ah = c + aw
	aS = aw
	aT = as
	aU = bI
	aD = c & hy
	aV = bJ
	aW = at
	aX = au
	goto i
bC:
	hB = bP
	goto bD
bE:
	cW = bT
	cX = bU
	cY = c
	ev = bV
	ew = aS
	hE = aS
	goto bH
bF:
	eu = et
	goto bG
bI:
	hF = nK
	goto bJ
bK:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(j == 14) != 0 {
		goto dU
	}
	eB = cX
dV:
	om = m.G1
	if om == 0 {
		ai = eB
		aj = ah
		goto b
	}
	c3 = eB
	goto bL
dU:
	cZ = 0
	nP = m.G1
	if nP == 2 {
		goto dW
	}
	c1 = cZ
	ex = cZ
	ey = d
	hG = cZ
dX:
	nY = m.G1
	if nY == 2 {
		goto dY
	}
	hH = cZ
dZ:
	n5 = m.G1
	if n5 == 0 {
		goto d0
	}
	ez = ey
	eA = hG
d1:
	n8 = m.G1
	hI = 0
	if base.B2i32(n8 == hI)|base.B2i32(hH == hI) != 0 {
		goto d2
	}
	hJ = c1
d3:
	ob = m.G1
	if ob == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ol = m.G1
	if ol == 1 {
		p = cW
		q = cX
		r = cY
		s = ev
		t = ah
		u = ew
		v = L
		w = aT
		x = aU
		y = d
		z = aD
		A = aV
		B = aW
		C = aX
		D = 14
		goto a
	}
	eB = hK
	goto dV
dW:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 16
	nT = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(c0)))
	nV = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = nU
	ex = nV
	ey = nW
	hG = nX
	goto dX
d5:
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = 0
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 4
	oh = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = eA
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 16
	hK = 0
	goto G
dY:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hH = n4
	goto dZ
d0:
	n6 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	n7 = Fn3458(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = n7
	eA = n6
	goto d1
d2:
	m.StepsLeft = b - 1
	n9 = Fn7442(m, eA, c1, ex, ez)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		goto d5
	}
	hJ = n9
	goto d3
d4:
	hK = hJ
	goto G
bM:
	m.StepsLeft = b - 1
	oo = Fn994(m, cW, cY, c3, d)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		p = cW
		q = c3
		r = cY
		s = ev
		t = ah
		u = ew
		v = L
		w = aT
		x = aU
		y = d
		z = aD
		A = aV
		B = aW
		C = aX
		D = 15
		goto a
	}
	hL = oo
	goto bN
bO:
	hM = *(*int32)(unsafe.Add(a, uint32(e)))
	hN = hM + 16
	or = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+1)))
	if or&32 != 0 {
		goto d6
	}
	hO = hN
d7:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj - hO
	ot = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ot + 1
	goto bP
d6:
	os = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = os
	goto d7
bQ:
	m.G0 = X + 1024
	m.StepsLeft = b
	return bW
}
func Fn1674(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eg, eh, ei, ej, ek, t, el, em, en, eo, ep, eq, er, es, et int32
	var k, b4, cI, cJ, ae, v, l, cK, w, eu, ev, ew, ex, ey, ez, eA int32
	var x, eB, cL, cM, a2, c, o, eC, b5, eD, af, a3, eE, cN, eF, eG int32
	var eH, a4, n, eI, cO, eJ, eK, a5, eL, cP, eM, f, a6, eN, eO, b6 int32
	var eP, eQ, a7, S, C, eR, eS, eT, eU, eV, eW, ag, eX, eY, eZ, e0 int32
	var e1, ah, cQ, cR, cS, cT, e2, e3, e4, e5, e6, e7, e8, cU, e9, fa int32
	var b7, cV, fb, ai, D, b8, fc, fd, cW, cX, fe, a8, b9, ca, ff, cY int32
	var fg, fh, aj, fi, fj, cZ, c0, c1, ak, fk, fl, fm, fn, fo, fp, fq int32
	var al, fr, fs, ft, c2, c3, fu, a9, fv, cb, c4, p, ba, fw, bb, bc int32
	var cc, bd, be, fx, fy, fz, c5, am, bf, bg, bh, bi, fA, y, cd, an int32
	var c6, ce, fB, cf, c7, ao, ap, T, U, V, W, fC, c8, fD, fE, fF int32
	var aq, fG, c9, da, bj, cg, ch, ci, cj, ck, fH, fI, bk, fJ, fK, fL int32
	var bl, bm, bn, bo, bp, bq, br, bs, fM, db, dc, e, dd, de, bt, bu int32
	var df, ar, as, fN, at, cl, bv, q, X, fO, fP, fQ, au, av, aw, dg int32
	var ax, z, cm, bw, r, fR, dh, cn, fS, Y, s, co, Z, bx, di, dj int32
	var fT, ay, cp, dk, by, cq, cr, dl, fU, cs, dm, bz, dn, fV, do, az int32
	var aA, aB, aC, fW, aD, bA, bB, bC, bD, fX, dp, fY, bE, fZ, f0, f1 int32
	var f2, f3, i, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, dq, dr, h int32
	var ds, dt, du, dv, dw, dx, ct, ge, gf, gg, gh, gi, gj, gk, aa, gl int32
	var gm, bF, cu, aE, cv, dy, cw, bG, dz, dA, cx, dB, dC, dD, gn, dE int32
	var dF, dG, cy, bH, dH, bI, dI, gp, gq, gr, gs, dJ, dK, cz, cA, gt int32
	var cB, gu, dL, cC, dM, gv, gw, bJ, bK, ab, aF, g, bL, A, E, ac int32
	var gx, dN, gy, gz, bM, gA, gB, dO, gC, gD, bN, bO, bP, gE, gF, dP int32
	var gG, bQ, gH, dQ, dR, gI, gJ, bR, bS, aG, gK, gL, gM, bT, gN, gO int32
	var gP, gQ, bU, bV, gR, gS, gT, aH, gU, dS, dT, gV, bW, dU, dV, dW int32
	var dX, dY, cD, dZ, bX, bY, aI, gW, gX, d0, gY, cE, bZ, gZ, g0, b0 int32
	var g1, g2, g3, d1, g4, g5, d2, d3, b1, cF, g6, cG, g7, g8, d4, aJ int32
	var g9, aK, aL, aM, aN, aO, aP, aQ, aR, aS, ha, hb, hc, hd, he, hf int32
	var j, hg, hh, hi, d5, hj, aT, hk, hl, d6, hm, hn, d7, d8, d9, ad int32
	var F, aU, aV, aW, aX, ho, hp, hq, ea, hr, hs, ht, hu, eb, cH, hv int32
	var ec, hw, b2, hx, G, H, I, J, K, L, N, O, P, hy, hz, hA int32
	var hB, hC, hD, u, hE, hF, hG int32
	var ed, Q, B, ee, hH, hI, ef, b3, hJ, aY, R, hK, aZ, hL, hM, a0 int64
	var a1 int64
	d = 0
	ed = 0
	eg = m.G1
	if eg == 2 {
		goto o
	}
	k = l0
	b4 = d
	cI = d
	cJ = d
	ae = d
	v = d
	l = d
	cK = d
	w = d
p:
	eu = m.G1
	if eu == 2 {
		goto q
	}
	x = d
r:
	eB = m.G1
	if eB == 0 {
		goto s
	}
	a2 = cI
	c = cJ
	o = cK
t:
	eC = m.G1
	if eC == 0 {
		goto u
	}
	af = b4
	a3 = a2
v:
	eE = m.G1
	if eE == 0 {
		goto w
	}
	a4 = a3
	n = ae
x:
	eI = m.G1
	cO = 0
	if base.B2i32(eI == cO)|base.B2i32(x == cO) != 0 {
		goto y
	}
	a5 = af
z:
	eL = m.G1
	if eL == 0 {
		goto A
	}
	f = a5
	a6 = a4
B:
	eN = m.G1
	if eN == 0 {
		goto C
	}
	a7 = a6
	S = v
	C = w
D:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(x == 1) != 0 {
		goto E
	}
	a9 = f
F:
	fv = m.G1
	if fv == 0 {
		goto G
	}
	bb = a9
	bc = a7
	cc = S
	bd = l
	be = o
H:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(x == 2) != 0 {
		goto I
	}
	c5 = bb
J:
	am = c5
	bf = bc
	bg = cc
	bh = bd
	bi = be
K:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	y = am
	cd = bf
	an = bg
	c6 = bh
	ce = bi
M:
	fB = m.G1
	if fB == 0 {
		goto N
	}
	c7 = cd
O:
	ao = y
	ap = c7
	T = an
	U = c6
	V = ce
	W = C
h:
	fC = m.G1
	if fC == 0 {
		goto P
	}
Q:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(x == 3) != 0 {
		goto R
	}
	aq = ao
S:
	fG = m.G1
	if fG == 0 {
		goto T
	}
	da = ap
U:
	bj = aq
	cg = da
	ch = T
	ci = U
	cj = V
	ck = W
V:
	fH = m.G1
	if fH == 0 {
		goto W
	}
	bk = k
X:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(x == 4) != 0 {
		goto Y
	}
Z:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	bl = bk
	bm = bj
	bn = cg
	bo = n
	bp = ch
	bq = ci
	br = cj
	bs = ck
i:
	fM = m.G1
	if fM == 0 {
		goto ab
	}
	dc = br
ac:
	e = bl
	dd = bm
	de = bn
	bt = bo
	bu = bp
	df = bq
	ar = dc
	as = bs
ad:
	fN = m.G1
	if fN == 0 {
		goto ae
	}
	ax = dd
	z = de
	cm = bt
	bw = bu
	r = df
af:
	fR = m.G1
	if fR == 0 {
		goto ag
	}
	aD = ax
	bA = cm
	bB = bw
	bC = r
	bD = as
ah:
	fX = m.G1
	if aD != 0 {
		goto ai
	}
	dp = 1
aj:
	if dp != 0 {
		goto ak
	}
	d6 = aD
al:
	hm = m.G1
	if hm == 0 {
		goto am
	}
	d8 = d6
	d9 = z
an:
	ad = d8
	F = d9
	aU = bA
	aV = bB
	aW = bC
	aX = bD
c:
	ho = m.G1
	if ho != 0 {
		goto ao
	}
	hp = F | 4
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ea = base.B2i32(0 < hq)
ap:
	hr = m.G1
	if ea|hr != 0 {
		goto aq
	}
	cH = 0
ar:
	hv = m.G1
	if hv == 0 {
		goto as
	}
at:
	b2 = cH
j:
	hx = m.G1
	if hx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 36
	ek = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	en = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+24))
	er = *(*int32)(unsafe.Add(a, uint32(t)+28))
	es = *(*int32)(unsafe.Add(a, uint32(t)+32))
	et = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = el
	b4 = et
	cI = em
	cJ = en
	ae = eo
	v = ep
	l = eq
	cK = er
	w = es
	goto p
a:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = P
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = O
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 36
	m.StepsLeft = b
	return 0
q:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	x = eA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+17)))
	a2 = base.B2i32(cM != 2)
	c = cL
	o = cM
	goto t
u:
	if a2 != 0 {
		e = k
		dd = b4
		de = a2
		bt = ae
		bu = v
		df = l
		ar = o
		as = w
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b5 != 0 {
		b2 = b5
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+232))
	af = b5
	a3 = eD
	goto v
w:
	if a3 != 0 {
		bl = k
		bm = af
		bn = a3
		bo = ae
		bp = v
		bq = l
		br = o
		bs = w
		goto i
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	eF = base.B2i32(cN == 2)
	if cN == 2 {
		bl = k
		bm = af
		bn = eF
		bo = ae
		bp = v
		bq = l
		br = o
		bs = w
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = eH
	n = eG
	goto x
y:
	m.StepsLeft = b - 1
	eJ = Fn1836(m, a4)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		G = k
		H = af
		I = a4
		J = n
		K = v
		L = l
		N = o
		O = w
		P = 0
		goto a
	}
	a5 = eJ
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a5
	if a5 != 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(c)+68))
		eM = *(*int32)(unsafe.Add(a, uint32(cP)))
		f = cP
		a6 = eM
		goto B
	}
	m.StepsLeft = b
	return 7
C:
	if a6 != 0 {
		ao = f
		ap = a6
		T = v
		U = l
		V = o
		W = w
		goto h
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	b6 = base.B2i32(eO != 4)
	if b6 != 0 {
		eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		eQ = *(*int32)(unsafe.Add(a, _consts[14]))
		a7 = b6
		S = eP
		C = eQ
		goto D
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1020
	*(*int32)(unsafe.Add(a, uint32(f))) = 17924776
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	ao = f
	ap = b6
	T = v
	U = l
	V = o
	W = w
	goto h
E:
	eS = m.G1
	if eS == 2 {
		goto av
	}
	ah = c
	cQ = d
	cR = d
	cS = d
	cT = d
aw:
	e2 = m.G1
	if e2 == 2 {
		goto ax
	}
	cU = d
ay:
	e9 = m.G1
	if e9 == 0 {
		goto az
	}
	ai = cQ
	D = cR
	b8 = cT
aA:
	fc = m.G1
	if fc == 0 {
		goto aB
	}
	a8 = ah
	b9 = cS
	ca = b8
aC:
	ff = m.G1
	cY = 0
	if base.B2i32(ff == cY)|base.B2i32(cU == cY) != 0 {
		goto aD
	}
	aj = a8
aE:
	fi = m.G1
	if fi == 0 {
		goto aF
	}
	c1 = D
aG:
	ak = c1
d:
	fk = m.G1
	if fk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = 1
	fu = m.G1
	if fu == c3 {
		G = k
		H = f
		I = a7
		J = n
		K = S
		L = l
		N = o
		O = C
		P = c3
		goto a
	}
	a9 = c2
	goto F
av:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 20
	eW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ah = eX
	cQ = eZ
	cR = e0
	cS = e1
	cT = eY
	goto aw
aI:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = b9
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	c2 = 0
	goto k
ax:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cU = e8
	goto ay
az:
	fa = m.G0
	b7 = fa - 16
	m.G0 = b7
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = cV
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	ai = b7
	D = cV
	b8 = fb
	goto aA
aB:
	if b8 != 0 {
		ak = D
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if fd == 0 {
		ak = D
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+64))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX == 0 {
		ak = D
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	a8 = cW
	b9 = ai + 12
	ca = fe
	goto aC
aD:
	m.StepsLeft = b - 1
	fg = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, a8, 20, b9)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto aI
	}
	aj = fg
	goto aE
aF:
	if aj == 12 {
		ak = D
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if fj != 0 {
		goto aJ
	}
	cZ = aj
aK:
	if aj != 0 {
		goto aL
	}
	c0 = cZ
aM:
	c1 = c0
	goto aG
aJ:
	cZ = 1032
	goto aK
aL:
	c0 = aj
	goto aM
aH:
	m.G0 = ai + 16
	c2 = ak
	goto k
G:
	if a9 != 0 {
		am = a9
		bf = a7
		bg = S
		bh = l
		bi = o
		goto K
	}
	if S != 0 {
		goto aN
	}
	cb = 2054
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(p))) = B
	if S != 0 {
		goto aP
	}
	ba = 0
aQ:
	if ba != 0 {
		y = p
		cd = cb
		an = ba
		c6 = l
		ce = c4
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = p
	bc = cb
	cc = ba
	bd = fw
	be = c4
	goto H
aN:
	cb = 4126
	goto aO
aP:
	ba = C
	goto aQ
I:
	m.StepsLeft = b - 1
	fy = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, be, bb, bc, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		G = k
		H = bb
		I = bc
		J = n
		K = cc
		L = bd
		N = be
		O = C
		P = 2
		goto a
	}
	c5 = fy
	goto J
L:
	if am != 0 {
		bj = am
		cg = bf
		ch = bg
		ci = bh
		cj = bi
		ck = C
		goto V
	}
	ao = am
	ap = bf
	T = bg
	U = bh
	V = bi
	W = C
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = ce
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = cd
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(y))) = 17924776
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = n
	if an <= 0 {
		goto aR
	}
	cf = an
aS:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cf
	c7 = cf
	goto O
aR:
	cf = 1020
	goto aS
P:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ee
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c8
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ee
	goto Q
R:
	m.StepsLeft = b - 1
	fE = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		G = k
		H = ao
		I = ap
		J = n
		K = T
		L = U
		N = V
		O = W
		P = 3
		goto a
	}
	aq = fE
	goto S
T:
	c9 = base.B2i32(aq == 0)
	if aq == 0 {
		bl = k
		bm = aq
		bn = c9
		bo = n
		bp = T
		bq = U
		br = V
		bs = W
		goto i
	}
	da = c9
	goto U
W:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bk = fI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1692(m, bk)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		G = bk
		H = bj
		I = cg
		J = n
		K = ch
		L = ci
		N = cj
		O = ck
		P = 4
		goto a
	}
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b
	return bj
ab:
	db = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(db)
	dc = db
	goto ac
ae:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	if at&17 == 0 {
		goto aT
	}
	cl = at & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(cl)
	if at&1 == 0 {
		au = cl
		av = bt
		aw = bu
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	bv = cl ^ 3
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(bv)
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = X
	if X != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if fO == 0 {
		goto l
	}
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+41)) = uint8(fP)
l:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	if at&8 != 0 {
		au = bv
		av = q
		aw = X
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if fQ != 0 {
		au = bv
		av = q
		aw = X
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	au = bv
	av = q
	aw = X
e:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ax = dg
	z = au
	cm = av
	bw = aw
	r = base.B2i32(dg == 0)
	goto af
aT:
	au = at
	av = bt
	aw = bu
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = e
	goto l
ag:
	if r != 0 {
		ad = ax
		F = z
		aU = cm
		aV = bw
		aW = r
		aX = as
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = dh - 1
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(fS) <= uint32(cn) {
		az = cn
		aA = bw
		aB = r
		aC = as
		goto f
	}
	Y = ax
	s = cn
	co = as
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == 0 {
		goto aW
	}
	bx = base.I32_div_u_s(s, Z)
	di = s - bx*Z
	dj = *(*int32)(unsafe.Add(a, uint32(bx<<2+Y)+12))
	if dj != 0 {
		Y = dj
		s = di
		co = bx
		goto aV
	}
	az = di
	aA = Z
	aB = r
	aC = bx
f:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = base.B2i32(uint32(fW) < uint32(dh))
	bA = az
	bB = aA
	bC = aB
	bD = aC
	goto ah
aW:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 4001 <= uint32(fT) {
		goto aX
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>3)+Y)+12)))
	do = int32(uint32(fV)>>(uint(s&7)%32)) & 1
	if do != 0 {
		ad = do
		F = z
		aU = s
		aV = Z
		aW = r
		aX = co
		goto c
	}
	az = s
	aA = Z
	aB = r
	aC = co
	goto f
aX:
	ay = Y + 12
	cp = base.I32_rem_u_s(s, int32(125))
	dk = *(*int32)(unsafe.Add(a, uint32(ay+cp<<2)))
	if dk == 0 {
		az = s
		aA = cp
		aB = r
		aC = ay
		goto f
	}
	by = s + 1
	cq = dk
	cr = cp
	dl = r
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = base.B2i32(cq == by)
	if cq == by {
		ad = fU
		F = z
		aU = by
		aV = cr
		aW = dl
		aX = ay
		goto c
	}
	cs = cr + 1
	dm = base.B2i32(cs == 125)
	if cs == 125 {
		goto aZ
	}
	bz = cs
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(ay+bz<<2)))
	if dn != 0 {
		cq = dn
		cr = bz
		dl = dm
		goto aY
	}
	az = by
	aA = bz
	aB = dm
	aC = ay
	goto f
aZ:
	bz = 0
	goto a0
ai:
	dp = fX
	goto aj
ak:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(x == 5) != 0 {
		goto a1
	}
	aT = aD
a2:
	hk = m.G1
	if hk == 0 {
		goto a3
	}
	d6 = aT
	goto al
a1:
	bE = 0
	fZ = m.G1
	if fZ == 2 {
		goto a4
	}
	dq = bE
	dr = bE
	h = e
	ds = d
	dt = bE
	du = d
	dv = d
	dw = d
	dx = d
	ct = d
	ef = ed
	b3 = ed
a5:
	ge = m.G1
	if ge == 2 {
		goto a6
	}
	aa = bE
a7:
	gl = m.G1
	if gl == 0 {
		goto a8
	}
	bJ = dq
	bK = dr
	ab = ds
	aF = dt
	g = du
	bL = dv
	A = dw
	E = dx
	ac = ct
	aY = ef
a9:
	gx = m.G1
	dN = 0
	if base.B2i32(gx == dN)|base.B2i32(aa == dN) != 0 {
		goto ba
	}
	bM = bJ
bb:
	gA = m.G1
	if gA == 0 {
		goto bc
	}
	bN = bM
	bO = bK
	bP = bL
	R = aY
bd:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(aa == 1) != 0 {
		goto be
	}
	bQ = bN
bf:
	gH = m.G1
	if gH == 0 {
		goto bg
	}
	bR = bQ
	bS = bO
	aG = bP
	aZ = b3
bh:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(aa == 2) != 0 {
		goto bi
	}
	bT = bR
bj:
	gN = m.G1
	if gN == 0 {
		goto bk
	}
	bU = bT
	bV = bS
bl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(aa == 3) != 0 {
		goto bm
	}
	aH = bU
bn:
	gU = m.G1
	if gU == 0 {
		goto bo
	}
	bW = bV
	dU = ab
	dV = A
	dW = E
	dX = ac
bp:
	dY = h
	cD = dU
	dZ = aG
	bX = dV
	bY = dW
	aI = dX
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto br
	}
	cE = dY
	bZ = dZ
bs:
	gZ = m.G1
	if gZ == 0 {
		goto bt
	}
	b0 = cE
bu:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aa == 4) != 0 {
		goto bv
	}
	d1 = b0
bw:
	g4 = m.G1
	if g4 == 0 {
		goto bx
	}
	d2 = bY
	d3 = aI
by:
	b1 = d2
	cF = d3
bz:
	g6 = m.G1
	if g6 == 0 {
		goto bA
	}
bB:
	g8 = m.G1
	if g8 != 0 {
		goto bC
	}
	d4 = aH | cF
bD:
	aJ = d4
g:
	g9 = m.G1
	if g9 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hj = m.G1
	if hj == 1 {
		G = e
		H = aD
		I = z
		J = bA
		K = bB
		L = bC
		N = ar
		O = bD
		P = 5
		goto a
	}
	aT = d5
	goto a2
a4:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 56
	f3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(i)+36))
	hH = *(*int64)(unsafe.Add(a, uint32(i)+40))
	hI = *(*int64)(unsafe.Add(a, uint32(i)+48))
	gd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = gd
	dr = f7
	h = f4
	ds = f5
	dt = gc
	du = f6
	dv = f8
	dw = f9
	dx = ga
	ct = gb
	ef = hH
	b3 = hI
	goto a5
b:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = aS
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aF
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = a1
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 56
	d5 = 0
	goto m
a6:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	aa = gk
	goto a7
a8:
	gm = m.G0
	bF = gm - 16
	m.G0 = bF
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	hJ = *(*int64)(unsafe.Add(a, uint32(aE)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(aE)+168))
	cw = dy - 200
	if cw <= 0 {
		cz = cv
		cA = ct
		goto n
	}
	bG = dy - 201
	dz = base.I32_div_u_s(bG, int32(200))
	dA = 3
	if dz&dA != dA {
		goto bF
	}
	dG = cw
	cy = cv
bG:
	if uint32(bG) < 600 {
		cz = cy
		cA = bG
		goto n
	}
	bH = dG - 600
	dH = cy
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH + cu
	dI = 600
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bI+dI))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bI+200))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(bI+400))))
	dJ = gq + (gr + (dH + gp + gs))
	dK = 800
	if dK < bH+dI {
		bH = bH - dK
		dH = dJ
		goto bH
	}
	cz = dJ
	cA = bG
n:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	cB = 8
	gu = gt | cB
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(gu)
	dL = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dM = 16711935
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = base.I32_rotr(cC&dM, cB) | base.I32_rotr(cC, int32(24))&dM
	gv = *(*int32)(unsafe.Add(a, uint32(dL)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	bJ = dL
	bK = gw
	ab = cC
	aF = bF
	g = aE
	bL = bF + cB
	A = cz
	E = cu
	ac = cA
	aY = hJ
	goto a9
bF:
	cx = cw
	dB = (dz + 1) & 3
	dC = cv
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = cx - 200
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cx+cu))))
	dE = dC + gn
	dF = dB - 1
	if dF != 0 {
		cx = dD
		dB = dF
		dC = dE
		goto bI
	}
	dG = dD
	cy = dE
	goto bG
ba:
	m.StepsLeft = b - 1
	gy = m.T0[bK].(func(*base.Module, int32, int32, int32, int64) int32)(m, bJ, bL, 4, aY)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aK = bJ
		aL = bK
		aM = h
		aN = ab
		aO = bL
		aP = A
		aQ = E
		aR = ac
		a0 = aY
		a1 = b3
		aS = 0
		goto b
	}
	bM = gy
	goto bb
bc:
	if bM != 0 {
		aJ = bM
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(g)+168))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+68))
	gC = *(*int32)(unsafe.Add(a, uint32(dO)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	bN = dO
	bO = gD
	bP = gB
	R = aY + 4
	goto bd
be:
	m.StepsLeft = b - 1
	gF = m.T0[bO].(func(*base.Module, int32, int32, int32, int64) int32)(m, bN, E, bP, R)
	a = m.M
	b = m.StepsLeft
	dP = 1
	gG = m.G1
	if gG == dP {
		aK = bN
		aL = bO
		aM = h
		aN = ab
		aO = bP
		aP = A
		aQ = E
		aR = ac
		a0 = R
		a1 = b3
		aS = dP
		goto b
	}
	bQ = gF
	goto bf
bg:
	if bQ != 0 {
		aJ = bQ
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	hK = *(*int64)(unsafe.Add(a, uint32(g)+168))
	dR = 16711935
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = base.I32_rotr(A, int32(24))&dR | base.I32_rotr(A&dR, int32(8))
	gI = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	bR = dQ
	bS = gJ
	aG = aF + 12
	aZ = R + hK
	goto bh
bi:
	m.StepsLeft = b - 1
	gL = m.T0[bS].(func(*base.Module, int32, int32, int32, int64) int32)(m, bR, aG, 4, aZ)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		aK = bR
		aL = bS
		aM = h
		aN = ab
		aO = aG
		aP = A
		aQ = E
		aR = ac
		a0 = R
		a1 = aZ
		aS = 2
		goto b
	}
	bT = gL
	goto bj
bk:
	if bT != 0 {
		aJ = bT
		goto g
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gO + 1
	hL = *(*int64)(unsafe.Add(a, uint32(g)+80))
	hM = *(*int64)(unsafe.Add(a, uint32(g)+168))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = hL + hM + 8
	gP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bU = gQ
	bV = gP
	goto bl
bm:
	m.StepsLeft = b - 1
	gS = Fn1837(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		aK = bU
		aL = bV
		aM = h
		aN = ab
		aO = aG
		aP = A
		aQ = E
		aR = ac
		a0 = R
		a1 = aZ
		aS = 3
		goto b
	}
	aH = gS
	goto bn
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if dS <= 0 {
		aJ = aH
		goto g
	}
	dT = 0
	gV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bW = gV
	dU = dT
	dV = 16
	dW = dS
	dX = dT
	goto bp
br:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+100))
	d0 = bX + gX
	gY = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	cE = d0
	bZ = base.B2i32(uint32(gY) < uint32(bW))
	goto bs
bt:
	if bZ != 0 {
		b1 = bY
		cF = aI
		goto bz
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	b0 = g0
	goto bu
bv:
	m.StepsLeft = b - 1
	g2 = Fn1837(m, b0, bW)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aK = aH
		aL = bW
		aM = b0
		aN = cD
		aO = bZ
		aP = bX
		aQ = bY
		aR = aI
		a0 = R
		a1 = aZ
		aS = 4
		goto b
	}
	d1 = g2
	goto bw
bx:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	d2 = g5
	d3 = d1 | aI
	goto by
bA:
	cG = cD + 1
	g7 = base.B2i32(cG < b1)
	if cG < b1 {
		dY = g7
		cD = cG
		dZ = bZ
		bX = bX + 48
		bY = b1
		aI = cF
		goto bq
	}
	goto bB
bC:
	d4 = aH
	goto bD
bE:
	m.G0 = aF + 16
	d5 = aJ
	goto m
a3:
	if aT != 0 {
		b2 = aT
		goto j
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	ad = aT
	F = hl
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	goto c
am:
	hn = base.B2i32(ar == 4)
	if ar == 4 {
		goto bJ
	}
	d7 = z | 8
bK:
	d8 = hn
	d9 = d7
	goto an
bJ:
	d7 = z
	goto bK
ao:
	ea = F
	goto ap
aq:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(x == 6) != 0 {
		goto bL
	}
	eb = ad
bM:
	cH = eb
	goto ar
bL:
	m.StepsLeft = b - 1
	ht = Fn1672(m, e)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		G = e
		H = ad
		I = F
		J = aU
		K = aV
		L = aW
		N = ar
		O = aX
		P = 6
		goto a
	}
	eb = ht
	goto bM
as:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ec) <= uint32(hw) {
		b2 = cH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ec
	goto at
au:
	m.StepsLeft = b
	return b2
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, gy, gz, gA, gB, gC, I, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, aN, c3, c, f, e, ei, ej, ek, bX, bg, bh, el, gP int32
	var gQ, gR, gS, gT, gU, gV, h, gW, gX, c4, bi, em, gY, gZ, c5, en int32
	var aO, aP, bY, bZ, d, g0, c6, c7, eo, ak, ep, bj, c8, g1, J, eq int32
	var er, es, aB, aQ, et, c9, da, db, dc, dd, de, df, g2, b0, bk, bl int32
	var aR, dg, bm, bn, g3, eu, g4, g5, aS, g6, ev, b1, b2, g7, g8, ew int32
	var g9, ex, ha, hb, b3, b4, hc, hd, he, aT, dh, b5, ey, ez, aU, di int32
	var aV, hf, at, aW, eA, b6, hg, eB, bo, eC, hh, eD, eE, eF, eG, eH int32
	var eI, eJ, ab, y, b7, i, z, b8, b9, B, hi, ah, aX, dj, ae, ca int32
	var hj, hk, hl, g, hm, hn, aY, ho, eK, eL, cb, hp, eM, hq, hr, hs int32
	var ht, hu, eN, hv, aZ, hw, hx, hy, hz, hA, hB, hC, eO, hD, hE, hF int32
	var eP, eQ, dk, hG, eR, hH, hI, hJ, hK, hL, hM, hN, hO, hP, eS, hQ int32
	var hR, hS, hT, hU, cc, hV, cd, hW, al, ce, hX, hY, dl, eT, bp, dm int32
	var hZ, dn, do, dp, dq, eU, h0, eV, eW, h1, h2, eX, h3, h4, eY, cf int32
	var h5, a0, bq, br, h6, eZ, h7, e0, h8, h9, ia, ib, ic, e1, id, a1 int32
	var ie, ig, ih, ii, ij, ik, il, e2, im, in, io, e3, e4, dr, ip, e5 int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, e6, iz, iA, iB, iC, iD, iE int32
	var iF, aC, au, av, iG, e7, ds, iH, e8, iI, iJ, iK, iL, iM, cg, iN int32
	var iO, iP, iQ, dt, du, bs, e9, iR, iS, iT, iU, iV, iW, iX, fa, iY int32
	var iZ, dv, dw, i0, fb, i1, i2, fc, i3, i4, i5, i6, i7, i8, i9, ch int32
	var ja, jb, jc, fd, jd, am, je, fe, bt, jf, ff, jg, jh, fg, ji, jj int32
	var jk, jl, jm, fh, fi, fj, fk, fl, jn, jo, a2, aw, K, L, N, jp int32
	var ci, jq, jr, cj, fm, ck, C, js, fn, cl, jt, fo, ju, jv, fp, jw int32
	var fq, jx, fr, jy, fs, ft, dx, jz, cm, jA, fu, jB, ai, aj, jC, dy int32
	var fv, a3, cn, jD, fw, fx, fy, co, cp, dz, jE, jF, jG, dA, jH, a4 int32
	var bu, cq, an, dB, dC, ao, ap, jI, aq, ax, jJ, jK, jL, a5, jM, bv int32
	var fz, dD, D, jN, dE, jO, jP, jQ, jR, jS, dF, jT, jU, jV, ac, dG int32
	var fA, jW, jX, jY, jZ, j0, j1, j2, fB, j3, j4, j5, fC, fD, cr, bw int32
	var fE, fF, j6, fG, j7, j8, dH, j9, ka, kb, kc, kd, fH, dI, ke, fI int32
	var fJ, kf, kg, kh, ki, kj, kk, kl, km, dJ, kn, ko, kp, kq, kr, dK int32
	var ks, bx, cs, kt, ku, kv, by, dL, dM, aD, aE, bz, aF, aG, kw, kx int32
	var ky, af, kz, fK, kA, a6, bA, kB, fL, kC, kD, kE, kF, kG, aH, bB int32
	var dN, ct, aI, bC, cu, bD, kH, kI, kJ, ar, kK, a7, cv, kL, cw, kM int32
	var cx, kN, cy, kO, dO, a8, fM, fN, fO, fP, dP, fQ, fR, fS, dQ, fT int32
	var fU, kP, bE, fV, fW, fX, fY, fZ, cz, a9, aJ, ba, kQ, kR, kS, ay int32
	var kT, f0, f1, f2, dR, dS, f3, f4, dT, f5, f6, f7, dU, kU, f8, dV int32
	var dW, f9, ga, gb, kV, gc, gd, ge, gf, dX, cA, cB, cC, cD, kW, kX int32
	var kY, dY, kZ, bF, bb, bc, bd, bG, dZ, bH, bI, gg, bJ, bK, bL, bM int32
	var k0, bN, k1, k2, k3, aK, k4, k5, k6, k7, cE, k8, k9, O, P, Q int32
	var R, E, F, S, T, G, U, V, W, H, la, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, lb, gh, X, gi, d0, d1, d2, cS int32
	var d3, d4, cT, d5, d6, d7, cU, lc, ld, bO, le, lf, lg, lh, gj, li int32
	var d8, cV, lj, lk, ll, gk, d9, bP, lm, ea, gl, bQ, ln, lo, lp, gm int32
	var cW, cX, lq, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var lr, ls, lt, lu, lv, lw, Y, lx, ly, lz, gn int32
	var lA, be, cY, gp, ad, lB, gq, bR, lC, eb, bS, gr, gs, gt, gu, lD int64
	var aL, lE, ec, az, ed, Z, gv, ag, gw, A, aA, lF, bf, ee, ef, gx int64
	var eg, cZ, aM, c0, c1, bT, bU, aa, c2, eh, x int64
	var bV, bW, lG float64
	as = 0
	gy = m.G1
	if gy == 2 {
		goto B
	}
	aN = l0
	c3 = l1
	c = l2
	f = l3
	e = l4
	ei = as
	ej = as
	ek = as
	bX = as
	bg = as
	bh = as
	el = as
	be = 0
C:
	gP = m.G1
	if gP == 2 {
		goto D
	}
	h = as
E:
	gW = m.G1
	if gW == 0 {
		goto F
	}
	aO = c3
	aP = ei
	bY = ej
	bZ = ek
	d = el
G:
	g0 = m.G1
	if g0 == 0 {
		goto H
	}
	b0 = aO
	bk = aP
	bl = bY
	aR = bZ
	dg = bX
	bm = bg
	bn = bh
I:
	g3 = m.G1
	eu = 0
	if base.B2i32(g3 == eu)|base.B2i32(h == eu) != 0 {
		goto J
	}
	aS = dg
K:
	g6 = m.G1
	if g6 == 0 {
		goto L
	}
	b1 = aN
	b2 = b0
M:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
	ex = b1
O:
	ha = m.G1
	if ha == 0 {
		goto P
	}
	b3 = ex
	b4 = b2
Q:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 2) != 0 {
		goto R
	}
S:
	he = m.G1
	if he == 0 {
		cW = aS
		cX = d
		goto i
	}
	aT = b3
	dh = b4
	b5 = bk
	ey = bl
	ez = aR
	aU = aS
	di = bm
	aV = bn
T:
	hf = m.G1
	if hf == 0 {
		goto U
	}
	eF = dh
	eG = b5
	eH = ey
	eI = ez
	eJ = di
	gp = be
V:
	ab = aT
	y = eF
	b7 = eG
	i = eH
	z = eI
	b8 = aU
	b9 = eJ
	B = aV
	ad = gp
j:
	hi = m.G1
	if hi == 0 {
		goto W
	}
	dj = b7
	ae = b8
	ca = b9
X:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	g = dj
Z:
	hm = m.G1
	if hm == 0 {
		goto aa
	}
	aY = ca
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	cb = ab
	bR = ad
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
af:
	hU = m.G1
	if hU == 0 {
		a2 = cb
		aw = y
		K = z
		L = aY
		N = B
		Z = bR
		goto d
	}
	cc = cb
	bS = bR
ag:
	hV = m.G1
	if hV != 0 {
		goto ah
	}
	cd = base.B2i32(i&255 != 156)
ai:
	hW = m.G1
	if hW == 0 {
		goto aj
	}
	a0 = cc
	bq = cd
	br = B
	aL = bS
ak:
	h6 = m.G1
	if a0 != 0 {
		goto al
	}
	eZ = 1
am:
	if eZ != 0 {
		goto an
	}
ao:
	iE = m.G1
	if iE == 0 {
		goto ap
	}
	aC = a0
	au = bq
	av = br
	az = aL
l:
	iG = m.G1
	if iG == 0 {
		goto aq
	}
	ds = y
ar:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	am = ds
at:
	je = m.G1
	if je == 0 {
		goto au
	}
	bt = z
av:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
	fg = aC
ax:
	ji = m.G1
	if ji == 0 {
		goto ay
	}
	fh = fg
	fi = am
	fj = bt
	fk = au
	fl = av
	ed = az
az:
	jn = m.G1
	if jn == 0 {
		goto aA
	}
aB:
	a2 = fh
	aw = fi
	K = fj
	L = fk
	N = fl
	Z = ed
d:
	jp = m.G1
	if jp != 0 {
		goto aC
	}
	ci = base.B2i32(f != 65)
aD:
	jq = m.G1
	if jq == 0 {
		goto aE
	}
	ck = ci
	C = aw
aF:
	js = m.G1
	if js == 0 {
		goto aG
	}
	cl = ck
aH:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 8) != 0 {
		goto aI
	}
aJ:
	jv = m.G1
	if jv == 0 {
		ai = cl
		aj = C
		A = Z
		goto c
	}
	fp = cl
aK:
	jw = m.G1
	if jw == 0 {
		goto aL
	}
	ft = fp
	dx = C
aM:
	jz = m.G1
	if jz != 0 {
		goto aN
	}
	cm = base.I32_extend8_s(f)
aO:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 9) != 0 {
		goto aP
	}
aQ:
	ai = cm
	aj = dx
	A = Z
c:
	jC = m.G1
	if jC == 0 {
		goto aR
	}
	co = ai
	cp = aj
	dz = ae
aS:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 10) != 0 {
		goto aT
	}
	dA = dz
aU:
	jH = m.G1
	if jH == 0 {
		O = co
		P = cp
		Q = c
		R = f
		E = e
		F = g
		S = i
		T = K
		G = dA
		U = h
		V = L
		W = N
		H = d
		aa = A
		goto b
	}
	a4 = co
	bu = cp
	cq = g
	an = i
	dB = K
	dC = dA
	ao = L
	ap = N
	aA = A
m:
	jI = m.G1
	if jI == 0 {
		goto aV
	}
	aq = dB
	ax = dC
aW:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 11) != 0 {
		goto aX
	}
	a5 = bu
aY:
	jM = m.G1
	if jM == 0 {
		goto aZ
	}
	dD = a4
	D = cq
a0:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 12) != 0 {
		goto a1
	}
a2:
	kr = m.G1
	if kr == 0 {
		goto a3
	}
	bx = dD
	cs = a5
	cZ = aA
a4:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(h == 13) != 0 {
		goto a5
	}
a6:
	kv = m.G1
	if kv == 0 {
		O = bx
		P = cs
		Q = c
		R = f
		E = e
		F = D
		S = an
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		aa = cZ
		goto b
	}
	by = bx
	dL = cs
	dM = D
	aD = an
	aE = aq
	bz = ax
	aF = ao
	aG = ap
	aM = cZ
a7:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(h == 14) != 0 {
		goto a8
	}
	af = dM
a9:
	kz = m.G1
	if kz == 0 {
		goto ba
	}
	a6 = by
	bA = dL
bb:
	kB = m.G1
	if a6 != 0 {
		goto bc
	}
	fL = 1
bd:
	if fL != 0 {
		goto be
	}
bf:
	kF = m.G1
	if kF == 0 {
		goto bg
	}
	aH = a6
	bB = bA
	dN = af
	ct = aD
	aI = aE
	bC = bz
	cu = aF
	bD = aG
	c0 = aM
bh:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(h == 16) != 0 {
		goto bi
	}
	ar = dN
bj:
	kK = m.G1
	if kK == 0 {
		goto bk
	}
	cz = bB
	a9 = f
	aJ = ct
	ba = cu
	c1 = c0
bl:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(h == 17) != 0 {
		goto bm
	}
	ay = bD
bn:
	kT = m.G1
	if kT == 0 {
		goto bo
	}
	dX = aH
	cA = cz
	cB = aJ
	cC = aI
	cD = bC
	bT = c1
bp:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(h == 18) != 0 {
		goto bq
	}
	dY = dX
br:
	kZ = m.G1
	if kZ == 0 {
		goto bs
	}
	bF = dY
	bb = cA
	bc = c
	bd = a9
	bG = e
	dZ = ar
	bH = cB
	bI = cC
	gg = cD
	bJ = h
	bK = ba
	bL = ay
	bM = d
	bU = bT
bt:
	k0 = m.G1
	if k0 != 0 {
		goto bu
	}
	bN = 0
bv:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(bJ == 19) != 0 {
		goto bw
	}
	aK = dZ
bx:
	k4 = m.G1
	if k4 == 0 {
		goto by
	}
	cE = bF
bz:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(bJ == 20) != 0 {
		goto bA
	}
bB:
	O = cE
	P = bb
	Q = bc
	R = bd
	E = bG
	F = aK
	S = bH
	T = bI
	G = bN
	U = bJ
	V = bK
	W = bL
	H = bM
	aa = bU
b:
	la = m.G1
	if la == 0 {
		goto bC
	}
	cF = O
	cG = P
	cH = Q
	cI = R
	cJ = E
	cK = F
	cL = S
	cM = T
	cN = G
	cO = U
	cP = V
	cQ = W
	cR = H
	c2 = aa
k:
	lb = m.G1
	if lb != 0 {
		goto bD
	}
	gh = 0
bE:
	X = cF
	gi = cG
	d0 = cH
	d1 = cI
	d2 = cJ
	cS = gh
	d3 = cL
	d4 = cM
	cT = cN
	d5 = cO
	d6 = cP
	d7 = cQ
	cU = cR
	eh = c2
bF:
	lc = m.G1
	if lc == 0 {
		goto bG
	}
	bO = gi
bH:
	le = m.G1
	if le == 0 {
		goto bI
	}
	cV = bO
bJ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d5 == 21) != 0 {
		goto bK
	}
bL:
	ll = m.G1
	if ll == 0 {
		goto bM
	}
	gl = cV
bN:
	bQ = gl
f:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d5 == 22) != 0 {
		goto bO
	}
bP:
	lp = m.G1
	if lp != 0 {
		goto bQ
	}
	gm = 7
bR:
	cW = gm
	cX = cU
i:
	lq = m.G1
	if lq == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 56
	gC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	gE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lA = *(*int64)(unsafe.Add(a, uint32(I)+28))
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(I)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(I)+52))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aN = gD
	c3 = gO
	c = gE
	f = gF
	e = gG
	ei = gH
	ej = gI
	ek = gJ
	bX = gK
	bg = gL
	bh = gN
	el = gM
	be = lA
	goto C
a:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = w
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(Y)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = u
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 56
	m.StepsLeft = b
	return 0
D:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	h = gV
	goto E
F:
	gX = m.G0
	c4 = gX - 32
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = 0
	bi = c3
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	switch em - 173 {
	case 0, 8:
		goto bU
	default:
		c5 = em
	case 3:
		goto bV
	}
bW:
	en = c5 & 255
	aO = bi
	aP = en
	bY = c5
	bZ = base.B2i32(en == 174)
	d = c4
	goto G
bV:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+2)))
	c5 = gZ
	goto bW
bU:
	gY = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bi = gY
	goto bT
H:
	if bZ != 0 {
		aT = aN
		dh = aO
		b5 = aP
		ey = bY
		ez = bZ
		aU = bX
		di = bg
		aV = bh
		goto T
	}
	if aP != 36 {
		goto bX
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if c7 == 0 {
		goto bY
	}
	eo = 0
	ak = 67
	ep = c7
	bj = c6 + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 66
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ep&255)+uint32(_consts[15]))))
	J = g1 | eo<<8
	if J <= 1668050785 {
		goto b0
	}
	if J == 1668050786 {
		aB = c8
		aQ = ak
		goto e
	}
	if J == 1952807028 {
		aB = c8
		aQ = ak
		goto e
	}
n:
	eq = base.B2i32(J != 1718382433)
	er = eq & base.B2i32(J != 1919246700)
	if er&base.B2i32(J != 1685026146) != 0 {
		goto o
	}
	if ak&255 != 67 {
		goto o
	}
	aB = 69
	aQ = ak
e:
	et = bj + 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c9 != 0 {
		eo = J
		ak = aB
		ep = c9
		bj = et
		goto bZ
	}
	da = bj
	db = J
	dc = aB
	dd = c9
	de = aQ
	df = et
p:
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	b0 = g2
	bk = da
	bl = db
	aR = dc
	dg = dd
	bm = de
	bn = df
	goto I
bX:
	ab = aN
	y = aO
	b7 = aP
	i = bY
	z = 17010062
	b8 = bX
	b9 = bg
	B = bh
	ad = 1
	goto j
bY:
	da = aP
	db = c6
	dc = 67
	dd = c7
	de = bg
	df = bh
	goto p
b1:
	switch ak&255 - 67 {
	case 0, 2:
		aB = 65
		aQ = ak
		goto e
	default:
		goto n
	}
b0:
	if J == 1651273570 {
		goto b1
	}
	if J != 1667785074 {
		goto n
	}
	aB = c8
	aQ = ak
	goto e
o:
	es = base.B2i32(J&16777215 != 6909556)
	if J&16777215 != 6909556 {
		aB = ak
		aQ = es
		goto e
	}
	da = bj
	db = J
	dc = 68
	dd = eq
	de = es
	df = er
	goto p
J:
	m.StepsLeft = b - 1
	g4 = Fn1802(m, aN, b0, c, 65, e)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		j = aN
		k = b0
		l = c
		n = f
		o = e
		p = bk
		q = bl
		r = aR
		s = dg
		t = bm
		u = bn
		v = d
		x = be
		w = 0
		goto a
	}
	aS = g4
	goto K
L:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if ev == 0 {
		cW = aS
		cX = d
		goto i
	}
	b1 = aR & 255
	b2 = ev
	goto M
N:
	m.StepsLeft = b - 1
	g8 = Fn1964(m, b2, b1, c)
	a = m.M
	b = m.StepsLeft
	ew = 1
	g9 = m.G1
	if g9 == ew {
		j = b1
		k = b2
		l = c
		n = f
		o = e
		p = bk
		q = bl
		r = aR
		s = aS
		t = bm
		u = bn
		v = d
		x = be
		w = ew
		goto a
	}
	ex = g8
	goto O
P:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = hb
	b4 = base.I32_extend8_s(f)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1963(m, b3, b4, c)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = b3
		k = b4
		l = c
		n = f
		o = e
		p = bk
		q = bl
		r = aR
		s = aS
		t = bm
		u = bn
		v = d
		x = be
		w = 2
		goto a
	}
	goto S
U:
	at = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	eA = aW - 154
	switch eA {
	case 0, 2:
	default:
		a4 = aT
		bu = at
		cq = b5
		an = aW
		dB = eA
		dC = aU
		ao = di
		ap = aV
		aA = be
		goto m
	}
	b6 = 16955341
	cY = -1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	eB = hg & 8
	if eB != 0 {
		ab = aT
		y = at
		b7 = b5
		i = aW
		z = b6
		b8 = aU
		b9 = eB
		B = aV
		ad = cY
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hh = base.B2i32(eC != 48)
	if eC != 48 {
		ab = aT
		y = at
		b7 = bo
		i = aW
		z = b6
		b8 = aU
		b9 = hh
		B = aV
		ad = cY
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	eE = base.B2i32(eD&223 == 88)
	if eD&223 == 88 {
		a4 = aT
		bu = at
		cq = bo
		an = aW
		dB = b6
		dC = aU
		ao = eE
		ap = aV
		aA = cY
		goto m
	}
	eF = at
	eG = bo
	eH = aW
	eI = b6
	eJ = eE
	gp = cY
	goto V
W:
	ah = 0
	aX = i&255 - 118
	switch aX {
	case 0, 36, 38:
	default:
		O = ab
		P = y
		Q = c
		R = f
		E = e
		F = ah
		S = i
		T = z
		G = ah
		U = h
		V = aX
		W = B
		H = d
		aa = ad
		goto b
	case 4:
		by = ab
		dL = y
		dM = ah
		aD = i
		aE = z
		bz = ah
		aF = aX
		aG = B
		aM = ad
		goto a7
	case 37:
		aH = ab
		bB = y
		dN = ah
		ct = i
		aI = z
		bC = ah
		cu = aX
		bD = B
		c0 = ad
		goto bh
	case 53:
		bF = ab
		bb = y
		bc = c
		bd = f
		bG = e
		dZ = ah
		bH = i
		bI = z
		gg = ah
		bJ = h
		bK = aX
		bL = B
		bM = d
		bU = ad
		goto bt
	}
	dj = ah
	ae = ah
	ca = aX
	goto X
Y:
	m.StepsLeft = b - 1
	hk = Fn1658(m, ab)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = ab
		k = y
		l = c
		n = f
		o = e
		p = dj
		q = i
		r = z
		s = ae
		t = ca
		u = B
		v = d
		x = ad
		w = 3
		goto a
	}
	g = hk
	goto Z
aa:
	if g == 0 {
		cF = ab
		cG = y
		cH = c
		cI = f
		cJ = e
		cK = g
		cL = i
		cM = z
		cN = ae
		cO = h
		cP = ca
		cQ = B
		cR = d
		c2 = ad
		goto k
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	aY = base.B2i32(hn&8 == 0)
	goto ab
ac:
	if aY != 0 {
		cc = ab
		bS = ad
		goto ag
	}
	lB = int64(*(*int32)(unsafe.Add(a, uint32(y)+8)))
	gq = lB * ad
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	eL = base.B2i32(eK&144 == 0)
	if eK&144 == 0 {
		fh = eL
		fi = y
		fj = z
		fk = aY
		fl = B
		ed = gq
		goto az
	}
	cb = eL
	bR = gq
	goto ad
ae:
	eM = 0
	hq = m.G1
	if hq == 2 {
		goto b2
	}
	aZ = g
	eb = bR
b3:
	hw = m.G1
	if hw == 2 {
		goto b4
	}
	eO = eM
b5:
	hD = m.G1
	hE = m.G1
	if hE != 0 {
		goto b6
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+17)))
	eP = base.B2i32(hF&144 == 0)
b7:
	if eP != 0 {
		goto b8
	}
	eQ = 1
b9:
	dk = 0
	hG = m.G1
	if base.B2i32(hG == dk)|base.B2i32(eO == dk) != 0 {
		goto ca
	}
	eR = dk
cb:
	if eR != 0 {
		goto cc
	}
cd:
	hI = m.G1
	if hI == 0 {
		goto ce
	}
q:
	hT = m.G1
	if hT == 1 {
		j = cb
		k = y
		l = c
		n = f
		o = e
		p = g
		q = i
		r = z
		s = ae
		t = aY
		u = B
		v = d
		x = bR
		w = 4
		goto a
	}
	goto af
b2:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(eN)))
	lC = *(*int64)(unsafe.Add(a, uint32(eN)+4))
	aZ = hv
	eb = lC
	goto b3
cf:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aZ
	*(*int64)(unsafe.Add(a, uint32(eS)+4)) = eb
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	goto q
b4:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	eO = hC
	goto b5
b6:
	eP = eM
	goto b7
b8:
	eQ = hD
	goto b9
ca:
	eR = eQ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1649(m, aZ)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cf
	}
	goto cd
ce:
	hJ = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(hJ)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eb
	goto q
ah:
	cd = aY
	goto ai
aj:
	if cd != 0 {
		aC = cc
		au = cd
		av = B
		az = bS
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ce = d + 16
	gr = 0
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if hX != 48 {
		goto r
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hY|32 != 120 {
		goto r
	}
	dl = 1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	bp = dl + eT
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(al+dl+eT))))
	if dm == 48 {
		dl = bp
		goto cg
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[16]))))
	if hZ&8 == 0 {
		goto ch
	}
	dn = dm
	do = bp
	gs = gr
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 1
	gt = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(dn<<(uint(dp)%32)))>>7)&9+dn)&15) | gs<<4
	dq = do + dp
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(al+do+dp))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[16]))))
	if h0&8 != 0 {
		dn = eU
		do = dq
		gs = gt
		goto ci
	}
	eV = dq
	gu = gt
	eW = al + dq
cj:
	*(*int64)(unsafe.Add(a, uint32(ce))) = gu
	if 16 < eV-bp {
		eY = 2
		goto s
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	cf = base.B2i32(h1 != 0)
ck:
	if cf != 0 {
		aC = cc
		au = cf
		av = ce
		az = bS
		goto l
	}
	lD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	a0 = base.B2i32(h5&144 == 0)
	bq = cf
	br = ce
	aL = lD * bS
	goto ak
s:
	cf = eY
	goto ck
r:
	m.StepsLeft = b - 1
	h2 = Fn9748(m, al, 16942953)
	a = m.M
	b = m.StepsLeft
	eX = h2 & 1073741823
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(al+eX))))
	m.StepsLeft = b - 1
	h4 = Fn1757(m, al, ce, eX+base.B2i32(h3 != 0), 1)
	a = m.M
	b = m.StepsLeft
	eY = h4
	goto s
ch:
	eV = bp
	gu = gr
	eW = al + bp
	goto cj
al:
	eZ = h6
	goto am
an:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(h == 5) != 0 {
		goto cl
	}
cm:
	iD = m.G1
	if iD == 0 {
		a2 = a0
		aw = y
		K = z
		L = bq
		N = br
		Z = aL
		goto d
	}
	goto ao
cl:
	e0 = 0
	h8 = m.G1
	if h8 == 2 {
		goto cn
	}
	a1 = g
	ec = aL
co:
	ie = m.G1
	if ie == 2 {
		goto cp
	}
	e2 = e0
cq:
	im = m.G1
	in = m.G1
	if in != 0 {
		goto cr
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+17)))
	e3 = base.B2i32(io&144 == 0)
cs:
	if e3 != 0 {
		goto ct
	}
	e4 = 1
cu:
	dr = 0
	ip = m.G1
	if base.B2i32(ip == dr)|base.B2i32(e2 == dr) != 0 {
		goto cv
	}
	e5 = dr
cw:
	if e5 != 0 {
		goto cx
	}
cy:
	ir = m.G1
	if ir == 0 {
		goto cz
	}
t:
	iC = m.G1
	if iC == 1 {
		j = a0
		k = y
		l = c
		n = f
		o = e
		p = g
		q = i
		r = z
		s = ae
		t = bq
		u = br
		v = d
		x = aL
		w = 5
		goto a
	}
	goto cm
cn:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(e1)))
	lE = *(*int64)(unsafe.Add(a, uint32(e1)+4))
	a1 = id
	ec = lE
	goto co
cA:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a1
	*(*int64)(unsafe.Add(a, uint32(e6)+4)) = ec
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	goto t
cp:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	e2 = il
	goto cq
cr:
	e3 = e0
	goto cs
ct:
	e4 = im
	goto cu
cv:
	e5 = e4
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn1649(m, a1)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cA
	}
	goto cy
cz:
	is = 4
	*(*uint16)(unsafe.Add(a, uint32(a1)+16)) = uint16(is)
	*(*int64)(unsafe.Add(a, uint32(a1))) = ec
	goto t
ap:
	iF = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(iF)
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a2 = a0
	aw = y
	K = z
	L = bq
	N = br
	Z = aL
	goto d
aq:
	e7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	ds = e7
	goto ar
as:
	e8 = 0
	iI = m.G1
	if iI == 2 {
		goto cB
	}
	dt = aC
	du = 16811275
	bs = d
	e9 = e8
cC:
	iR = m.G1
	if iR == 2 {
		goto cD
	}
	fa = e8
cE:
	iY = m.G1
	if iY == 0 {
		goto cF
	}
	dw = e9
cG:
	i0 = m.G1
	fb = 0
	if base.B2i32(i0 == fb)|base.B2i32(fa == fb) != 0 {
		goto cH
	}
	fc = bs
cI:
	i3 = m.G1
	if i3 == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jd = m.G1
	if jd == 1 {
		j = aC
		k = ds
		l = c
		n = f
		o = e
		p = g
		q = i
		r = z
		s = ae
		t = au
		u = av
		v = d
		x = az
		w = 6
		goto a
	}
	am = fd
	goto at
cB:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(cg)))
	iO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	dt = iN
	du = iO
	bs = iP
	e9 = iQ
	goto cC
cK:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dw
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 16
	fd = 0
	goto u
cD:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	fa = iX
	goto cE
cF:
	iZ = m.G0
	dv = iZ - 16
	m.G0 = dv
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = bs
	dw = dv
	goto cG
cH:
	m.StepsLeft = b - 1
	i1 = Fn1659(m, dt, du, bs)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto cK
	}
	fc = i1
	goto cI
cJ:
	m.G0 = dw + 16
	fd = fc
	goto u
au:
	fe = base.B2i32(am == 0)
	if am == 0 {
		X = aC
		gi = am
		d0 = c
		d1 = f
		d2 = e
		cS = g
		d3 = i
		d4 = fe
		cT = ae
		d5 = h
		d6 = au
		d7 = av
		cU = d
		eh = az
		goto bF
	}
	bt = fe
	goto av
aw:
	ff = 1
	m.StepsLeft = b - 1
	jg = Fn1648(m, g, am, -1, ff, 1080)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == ff {
		j = aC
		k = am
		l = c
		n = f
		o = e
		p = g
		q = i
		r = bt
		s = ae
		t = au
		u = av
		v = d
		x = az
		w = 7
		goto a
	}
	fg = jg
	goto ax
ay:
	jj = base.B2i32(i&255 != 154)
	if i&255 != 154 {
		a2 = jj
		aw = am
		K = bt
		L = au
		N = av
		Z = az
		goto d
	}
	jk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	jl = Fn1838(m, jk, g)
	a = m.M
	b = m.StepsLeft
	jm = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(jm)
	a2 = jl
	aw = am
	K = bt
	L = au
	N = av
	Z = az
	goto d
aA:
	jo = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(jo)
	*(*int64)(unsafe.Add(a, uint32(g))) = ed
	goto aB
aC:
	ci = a2
	goto aD
aE:
	if ci != 0 {
		ft = ci
		dx = aw
		goto aM
	}
	jr = base.B2i32(i&255 != 156)
	if i&255 != 156 {
		ai = jr
		aj = aw
		A = Z
		goto c
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	fm = cj & 4
	if fm != 0 {
		ai = fm
		aj = cj
		A = Z
		goto c
	}
	ck = cj & 40
	C = cj
	goto aF
aG:
	if ck != 0 {
		fp = ck
		goto aK
	}
	fn = base.B2i32(C&2 == 0)
	if C&2 == 0 {
		ai = fn
		aj = C
		A = Z
		goto c
	}
	cl = fn
	goto aH
aI:
	fo = 1
	m.StepsLeft = b - 1
	Fn1755(m, g, fo)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == fo {
		j = cl
		k = C
		l = c
		n = f
		o = e
		p = g
		q = i
		r = K
		s = ae
		t = L
		u = N
		v = d
		x = Z
		w = 8
		goto a
	}
	goto aJ
aL:
	if C&32 == 0 {
		goto cL
	}
	gw = Z
cM:
	fs = C&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fs)
	ai = fs
	aj = C
	A = gw
	goto c
cL:
	gv = int64(-9223372036854775807 - 1)
	bV = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(bV, float64(-9.223372036854775e+18)) == 0 {
		goto cN
	}
	ag = gv
cO:
	jx = base.B2i32(ag == 9223372036854775807)
	if ag == 9223372036854775807 {
		ai = jx
		aj = C
		A = ag
		goto c
	}
	fr = base.F64_ne(base.F64_convert_i64_s(ag), bV)
	if fr != 0 {
		ai = fr
		aj = C
		A = ag
		goto c
	}
	if base.I64_reinterpret_f64(bV) < 0 {
		goto cP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	gw = ag
	goto cM
cN:
	fq = base.F64_gt(bV, float64(9.223372036854775e+18))
	if fq != 0 {
		ai = fq
		aj = C
		A = gv
		goto c
	}
	ag = base.I64_trunc_sat_f64_s(bV)
	goto cO
cP:
	jy = base.B2i32(ag == 0)
	if ag == 0 {
		ai = jy
		aj = C
		A = ag
		goto c
	}
	goto cQ
aN:
	cm = ft
	goto aO
aP:
	fu = 1
	m.StepsLeft = b - 1
	Fn1963(m, g, cm, fu)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == fu {
		j = cm
		k = dx
		l = c
		n = f
		o = e
		p = g
		q = i
		r = K
		s = ae
		t = L
		u = N
		v = d
		x = Z
		w = 9
		goto a
	}
	goto aQ
aR:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if dy&44 != 0 {
		goto cR
	}
	a3 = dy
cS:
	cn = 0
	jD = base.B2i32(c == 1)
	if c == 1 {
		O = jD
		P = a3
		Q = c
		R = f
		E = e
		F = g
		S = i
		T = K
		G = cn
		U = h
		V = L
		W = N
		H = d
		aa = A
		goto b
	}
	fw = a3 & 2
	if fw == 0 {
		goto cT
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	fy = base.B2i32(c == fx)
	if c == fx {
		O = fy
		P = a3
		Q = c
		R = f
		E = e
		F = g
		S = i
		T = K
		G = cn
		U = h
		V = L
		W = N
		H = d
		aa = A
		goto b
	}
	co = fy
	cp = a3
	dz = cn
	goto aS
cR:
	fv = dy & 65533
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fv)
	a3 = fv
	goto cS
cT:
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(c)
	O = fw
	P = a3
	Q = c
	R = f
	E = e
	F = g
	S = i
	T = K
	G = cn
	U = h
	V = L
	W = N
	H = d
	aa = A
	goto b
aT:
	m.StepsLeft = b - 1
	jF = Fn1722(m, g, c)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		j = co
		k = cp
		l = c
		n = f
		o = e
		p = g
		q = i
		r = K
		s = dz
		t = L
		u = N
		v = d
		x = A
		w = 10
		goto a
	}
	dA = jF
	goto aU
aV:
	aq = d + 28
	ax = 0
	goto aW
aX:
	m.StepsLeft = b - 1
	jK = Fn1802(m, a4, bu, c, f, aq)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		j = a4
		k = bu
		l = c
		n = f
		o = e
		p = cq
		q = an
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		x = aA
		w = 11
		goto a
	}
	a5 = jK
	goto aY
aZ:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a5 != 0 {
		O = a4
		P = a5
		Q = c
		R = f
		E = e
		F = bv
		S = an
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		aa = aA
		goto b
	}
	fz = base.B2i32(bv == 0)
	if bv == 0 {
		O = fz
		P = a5
		Q = c
		R = f
		E = e
		F = bv
		S = an
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		aa = aA
		goto b
	}
	dD = fz
	D = bv
	goto a0
a1:
	dE = 0
	jO = m.G1
	if jO == 2 {
		goto cU
	}
	ac = D
	dG = dE
	fA = dE
cV:
	jW = m.G1
	if jW == 2 {
		goto cW
	}
	fB = dE
cX:
	j3 = m.G1
	j4 = m.G1
	if j4 != 0 {
		goto cY
	}
	j5 = m.G0
	fC = j5 - 16
	m.G0 = fC
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	cr = fD
	bw = fC
	fE = fD & 45
cZ:
	if fE != 0 {
		goto c0
	}
	fF = 1
c1:
	if fF != 0 {
		goto c2
	}
	fJ = cr
c3:
	kf = m.G1
	if kf == 0 {
		goto c4
	}
v:
	kq = m.G1
	if kq == 1 {
		j = dD
		k = a5
		l = c
		n = f
		o = e
		p = D
		q = an
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		x = aA
		w = 12
		goto a
	}
	goto a2
cU:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 12
	jS = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(dF)))
	jU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	ac = jT
	dG = jU
	fA = jV
	goto cV
c5:
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = 0
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 4
	km = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ac
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = bw
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 12
	goto v
cW:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	fB = j2
	goto cX
cY:
	cr = dG
	bw = fA
	fE = dG
	goto cZ
c0:
	fF = j3
	goto c1
c2:
	j6 = m.G1
	fG = 0
	if base.B2i32(j6 == fG)|base.B2i32(fB == fG) != 0 {
		goto c6
	}
	dH = cr
c7:
	j9 = m.G1
	if j9 != 0 {
		goto c8
	}
	if dH&2 != 0 {
		goto w
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	m.StepsLeft = b - 1
	kd = Fn1757(m, ka, bw+8, kb, kc)
	a = m.M
	b = m.StepsLeft
	if 1 < kd {
		goto w
	}
	lF = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	ee = lF
x:
	*(*int64)(unsafe.Add(a, uint32(ac))) = ee
	dI = 4
y:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	fI = ke&-3520 | dI
c9:
	fJ = fI
	goto c3
c6:
	m.StepsLeft = b - 1
	j7 = Fn1756(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto c5
	}
	dH = j7
	goto c7
c8:
	fI = dH
	goto c9
w:
	bW = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(bW, float64(-9.223372036854775e+18)) != 0 {
		bf = int64(-9223372036854775807 - 1)
		goto z
	}
	if base.F64_gt(bW, float64(9.223372036854775e+18)) != 0 {
		bf = 9223372036854775807
		goto z
	}
	bf = base.I64_trunc_sat_f64_s(bW)
z:
	if base.F64_eq(bW, float64(0)) != 0 {
		ee = bf
		goto x
	}
	fH = 8
	if uint64(bf-2251799813685248) < 18442240474082181120 {
		dI = fH
		goto y
	}
	if base.I64_reinterpret_f64(bW) != base.I64_reinterpret_f64(base.F64_convert_i64_s(bf)) {
		dI = fH
		goto y
	}
	ee = bf
	goto x
c4:
	kg = fJ & 64493
	*(*uint16)(unsafe.Add(a, uint32(ac)+16)) = uint16(kg)
	m.G0 = bw + 16
	goto v
a3:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if dK&8 != 0 {
		goto da
	}
	ef = *(*int64)(unsafe.Add(a, uint32(D)))
	if ef == int64(-9223372036854775807-1) {
		goto db
	}
	gx = 0 - ef
	*(*int64)(unsafe.Add(a, uint32(D))) = gx
	eg = gx
A:
	bx = base.I32_extend8_s(f)
	cs = dK
	cZ = eg
	goto a4
da:
	lG = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_neg(lG)
	eg = aA
	goto A
db:
	*(*int64)(unsafe.Add(a, uint32(D))) = 4890909195324358656
	ks = dK&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(ks)
	eg = ef
	goto A
a5:
	m.StepsLeft = b - 1
	Fn1963(m, D, bx, c)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		j = bx
		k = cs
		l = c
		n = f
		o = e
		p = D
		q = an
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		x = cZ
		w = 13
		goto a
	}
	goto a6
a8:
	m.StepsLeft = b - 1
	kx = Fn1658(m, by)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		j = by
		k = dL
		l = c
		n = f
		o = e
		p = dM
		q = aD
		r = aE
		s = bz
		t = aF
		u = aG
		v = d
		x = aM
		w = 14
		goto a
	}
	af = kx
	goto a9
ba:
	fK = base.B2i32(af == 0)
	if af == 0 {
		cF = by
		cG = fK
		cH = c
		cI = f
		cJ = e
		cK = af
		cL = aD
		cM = aE
		cN = bz
		cO = h
		cP = aF
		cQ = aG
		cR = d
		c2 = aM
		goto k
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	a6 = base.B2i32(kA&144 == 0)
	bA = fK
	goto bb
bc:
	fL = kB
	goto bd
be:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 15) != 0 {
		goto dc
	}
dd:
	kE = m.G1
	if kE == 0 {
		goto de
	}
	goto bf
dc:
	m.StepsLeft = b - 1
	Fn1649(m, af)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		j = a6
		k = bA
		l = c
		n = f
		o = e
		p = af
		q = aD
		r = aE
		s = bz
		t = aF
		u = aG
		v = d
		x = aM
		w = 15
		goto a
	}
	goto dd
de:
	O = a6
	P = bA
	Q = c
	R = f
	E = e
	F = af
	S = aD
	T = aE
	G = 0
	U = h
	V = aF
	W = aG
	H = d
	aa = aM
	goto b
bg:
	kG = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(kG)
	O = a6
	P = bA
	Q = c
	R = f
	E = e
	F = af
	S = aD
	T = aE
	G = 0
	U = h
	V = aF
	W = aG
	H = d
	aa = aM
	goto b
bi:
	m.StepsLeft = b - 1
	kI = Fn1658(m, aH)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		j = aH
		k = bB
		l = c
		n = f
		o = e
		p = dN
		q = ct
		r = aI
		s = bC
		t = cu
		u = bD
		v = d
		x = c0
		w = 16
		goto a
	}
	ar = kI
	goto bj
bk:
	if ar == 0 {
		cF = aH
		cG = bB
		cH = c
		cI = f
		cJ = e
		cK = ar
		cL = ct
		cM = aI
		cN = bC
		cO = h
		cP = cu
		cQ = bD
		cR = d
		c2 = c0
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	cv = a7 + 2
	if cv&3 == 0 {
		a8 = cv
		goto g
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if kL == 0 {
		goto df
	}
	gn = 3
	cw = a7 + gn
	if cw&gn == 0 {
		a8 = cw
		goto g
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if kM == 0 {
		bE = cw
		goto h
	}
	cx = a7 + 4
	if cx&3 == 0 {
		a8 = cx
		goto g
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if kN == 0 {
		bE = cx
		goto h
	}
	cy = a7 + 5
	if cy&3 == 0 {
		a8 = cy
		goto g
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if kO == 0 {
		bE = cy
		goto h
	}
	dO = a7 + 6
	if dO&3 != 0 {
		bE = dO
		goto h
	}
	a8 = dO
g:
	fM = a8 - 5
	fN = a8 - 4
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 4
	fP = fM + fO
	dP = fN + fO
	fQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	fR = -2139062144
	if (16843008-fQ|fQ)&fR == fR {
		fM = fP
		fN = dP
		goto dg
	}
	fS = fP
	dQ = dP
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	fU = fS + fT
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if kP != 0 {
		fS = fU
		dQ = dQ + fT
		goto dh
	}
	bE = fU
h:
	fV = bE - cv
di:
	fW = fV & 1073741823
	fX = 1
	fY = base.I32_div_s(fW-fX, int32(2))
	fZ = fY + fX
	cz = fZ
	a9 = fY
	aJ = fW
	ba = a7
	c1 = base.I64_extend_i32_u(fZ)
	goto bl
df:
	fV = 0
	goto di
bm:
	m.StepsLeft = b - 1
	kR = Fn1603(m, aH, c1)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		j = aH
		k = cz
		l = c
		n = a9
		o = e
		p = ar
		q = aJ
		r = aI
		s = bC
		t = ba
		u = bD
		v = d
		x = c1
		w = 17
		goto a
	}
	ay = kR
	goto bn
bo:
	f0 = 0
	f1 = base.B2i32(ay == f0)
	if f1 == f0 {
		goto dj
	}
	gc = f1
	gd = cz
	ge = aJ
	gf = aI
dk:
	dX = gc
	cA = gd
	cB = ge
	cC = gf
	cD = 0
	bT = base.I64_extend_i32_u(a9)
	goto bp
dj:
	f2 = 0
	if 3 <= uint32(aJ) {
		goto dl
	}
	dW = f2
	f9 = aJ
	ga = aI
dm:
	gb = dW + ay
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(gb))) = uint8(kV)
	gc = gb
	gd = dW
	ge = f9
	gf = ga
	goto dk
dl:
	dR = f2
	dS = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = dS + ba
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+3))))
	dT = 1
	f5 = 7
	f6 = 9
	f7 = 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f3+f7))))
	kU = (int32(uint32(base.I32_extend8_s(f4<<(uint(dT)%32)))>>(uint(f5)%32))&f6+f4)&15 | (int32(uint32(base.I32_extend8_s(dU<<(uint(dT)%32)))>>(uint(f5)%32))&f6+dU)<<4
	*(*uint8)(unsafe.Add(a, uint32(dR+ay))) = uint8(kU)
	f8 = dR + dT
	dV = dS + f7
	if dV < aJ-2 {
		dR = f8
		dS = dV
		goto dn
	}
	dW = f8
	f9 = dV
	ga = dU
	goto dm
bq:
	m.StepsLeft = b - 1
	kX = Fn1648(m, ar, ay, bT, 0, 1080)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		j = dX
		k = cA
		l = c
		n = a9
		o = e
		p = ar
		q = cB
		r = cC
		s = cD
		t = ba
		u = ay
		v = d
		x = bT
		w = 18
		goto a
	}
	dY = kX
	goto br
bs:
	*(*uint8)(unsafe.Add(a, uint32(ar)+18)) = uint8(c)
	O = dY
	P = cA
	Q = c
	R = a9
	E = e
	F = ar
	S = cB
	T = cC
	G = cD
	U = h
	V = ba
	W = ay
	H = d
	aa = bT
	goto b
bu:
	bN = gg
	goto bv
bw:
	m.StepsLeft = b - 1
	k2 = Fn1658(m, bF)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		j = bF
		k = bb
		l = bc
		n = bd
		o = bG
		p = dZ
		q = bH
		r = bI
		s = bN
		t = bK
		u = bL
		v = bM
		x = bU
		w = 19
		goto a
	}
	aK = k2
	goto bx
by:
	if aK != 0 {
		k5 = 4
		*(*uint16)(unsafe.Add(a, uint32(aK)+16)) = uint16(k5)
		k6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
		k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+4)))
		*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(base.B2i32(k7 == 0))
		cE = base.I32_extend8_s(bd)
		goto bz
	}
	O = bF
	P = bb
	Q = bc
	R = bd
	E = bG
	F = 0
	S = bH
	T = bI
	G = bN
	U = bJ
	V = bK
	W = bL
	H = bM
	aa = bU
	goto b
bA:
	m.StepsLeft = b - 1
	Fn1963(m, aK, cE, bc)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		j = cE
		k = bb
		l = bc
		n = bd
		o = bG
		p = aK
		q = bH
		r = bI
		s = bN
		t = bK
		u = bL
		v = bM
		x = bU
		w = 20
		goto a
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	cW = G
	cX = H
	goto i
bD:
	gh = cK
	goto bE
bG:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	bO = ld
	goto bH
bI:
	if bO != 0 {
		bQ = bO
		goto f
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(X)+84)))
	if lf != 0 {
		bQ = bO
		goto f
	}
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+83)) = uint8(lg)
	lh = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if 0 < lh {
		goto do
	}
dp:
	gj = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+332)) = uint16(gj)
	li = *(*int32)(unsafe.Add(a, uint32(X)+328))
	*(*int32)(unsafe.Add(a, uint32(X)+328)) = li + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+288))
	if d8 == gj {
		bQ = d8
		goto f
	}
	cV = d8
	goto bJ
do:
	*(*int32)(unsafe.Add(a, uint32(X)+320)) = 1
	goto dp
bK:
	m.StepsLeft = b - 1
	Fn1644(m, cV, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		j = X
		k = cV
		l = d0
		n = d1
		o = d2
		p = cS
		q = d3
		r = d4
		s = cT
		t = d6
		u = d7
		v = cU
		x = eh
		w = 21
		goto a
	}
	goto bL
bM:
	gk = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(gk)+12)) = 7
	d9 = *(*int32)(unsafe.Add(a, uint32(gk)+164))
	if d9 == 0 {
		bQ = d9
		goto f
	}
	bP = d9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = 7
	lm = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	*(*int32)(unsafe.Add(a, uint32(bP)+40)) = lm + 1
	ea = *(*int32)(unsafe.Add(a, uint32(bP)+164))
	if ea != 0 {
		bP = ea
		goto dq
	}
	gl = ea
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1706(m, cS)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		j = X
		k = bQ
		l = d0
		n = d1
		o = d2
		p = cS
		q = d3
		r = d4
		s = cT
		t = d6
		u = d7
		v = cU
		x = eh
		w = 22
		goto a
	}
	goto bP
bQ:
	gm = cT
	goto bR
bS:
	m.G0 = cX + 32
	m.StepsLeft = b
	return cW
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, fr, fs, ft, fu, fv, G, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, B, y, H, C, dh, di, dj, bV, bW, bX, bY, fH, fI, fJ int32
	var fK, fL, fM, fN, i, fO, fP, dk, fQ, dl, dm, f, c, L, fR, a0 int32
	var dn, ax, an, bZ, b0, fS, fT, b1, bj, b2, do, fU, dp, Y, a1, dq int32
	var dr, fV, ds, dt, b3, fW, fX, fY, du, dv, dw, ao, fZ, dx, f0, dy int32
	var f1, dz, f2, f3, f4, f5, b4, b5, a2, f6, b6, f7, b7, b8, dA, Z int32
	var bk, bl, bm, bn, bo, bp, bq, b9, ca, cb, cc, cd, ce, cf, f8, dB int32
	var dC, f9, ga, dD, gb, cg, D, E, h, d, g, e, gc, J, gd, ge int32
	var gf, br, gg, dE, gh, dF, gi, gj, gk, gl, ch, gm, gn, gp, bs, gq int32
	var dG, gr, dH, gs, gt, gu, gv, gw, dI, gx, ay, gy, gz, gA, gB, gC int32
	var gD, gE, dJ, gF, gG, gH, dK, dL, ci, gI, dM, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, dN, gS, gT, gU, gV, gW, gX, gY, cj, gZ, g0, g1 int32
	var bt, g2, dO, g3, dP, g4, g5, g6, g7, g8, dQ, g9, az, ha, hb, hc int32
	var hd, he, hf, hg, dR, hh, hi, hj, dS, dT, ck, hk, dU, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, dV, hu, hv, hw, hx, hy, hz, hA, dW, hB int32
	var a3, aA, dX, bu, a4, a5, dY, dZ, hC, hD, cl, cm, hE, d0, d1, cn int32
	var d2, hF, d3, d4, hG, bv, co, bw, N, a6, bx, hH, hI, by, hJ, d5 int32
	var hK, d6, hL, hM, hN, hO, hP, d7, hQ, aB, hR, hS, hT, hU, hV, hW int32
	var hX, d8, hY, hZ, h0, d9, ea, cp, h1, eb, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, ec, ib, ic, id, ie, ig, ih, ii, V, ij, ed, ee, ik int32
	var bz, ap, il, ef, eg, eh, bA, im, in, io, W, ip, ei, ej, iq, ir int32
	var cq, cr, is, it, iu, iv, ek, el, cs, aa, iw, ix, bB, iy, em, iz int32
	var iA, iB, iC, iD, iE, iF, ct, en, aC, cu, O, iG, a7, bC, eo, cv int32
	var aq, P, iH, iI, iJ, w, iK, ep, iL, ab, bD, iM, iN, iO, eq, iP int32
	var er, es, et, bE, iQ, iR, iS, cw, iT, iU, bF, iV, iW, bG, iX, iY int32
	var iZ, cx, i0, i1, i2, i3, i4, eu, ev, ew, cy, i5, i6, bH, i7, i8 int32
	var aD, bI, i9, cz, ja, bJ, ar, jb, ex, jc, jd, je, jf, jg, jh, ji int32
	var ey, ez, cA, cB, cC, jj, jk, bK, bL, jl, eA, jm, jn, eB, a8, bM int32
	var eC, aE, jo, eD, aF, R, jp, eE, jq, jr, js, cD, jt, cE, ju, jv int32
	var jw, eF, K, jx, eG, eH, F, aG, eI, aH, cF, cG, cH, z, eJ, eK int32
	var eL, jy, cI, eM, eN, eO, jz, jA, bN, cJ, cK, jB, jC, eP, jD, as int32
	var at, cL, eQ, eR, cM, cN, eS, cO, eT, eU, eV, eW, eX, jE, bO, cP int32
	var cQ, cR, cS, cT, jF, eY, jG, jH, cU, cV, aI, a9, ba, bb, au, av int32
	var jI, jJ, eZ, jK, jL, bP, jM, jN, jO, cW, jP, jQ, jR, bQ, bc, jS int32
	var jT, jU, e0, jV, bR, jW, e1, jX, jY, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, jZ, e2, j0, j1, j2, j3, j4, e3, j5, j6, aR, cX, j7, j8, j9 int32
	var ka, kb, kc, kd, cY, ke, kf, e4, kg, bd, e5, e6, kh, e7, ki, kj int32
	var kk, kl, km, cZ, kn, e8, ko, Q, c0, kp, kq, kr, ks, e9, kt, fa int32
	var c1, ku, fb, kv, kw, fc, fd, be, kx, fe, ff, fg, fh, ky, kz, kA int32
	var kB, kC, kD, fi, kE, kF, kG, kH, kI, ac, ad, ae, X, af, ag, ah int32
	var ai, kJ, kK, fj, kL, kM, kN, j, k, l, n, o, p, q, r, s int32
	var t, kO, kP, kQ, kR, kS, kT, I, kU, kV, kW int32
	var kX, aS, bf, fk, bS, c2, A, kY, c3, kZ, c4, fl, bT, c5, aT, c6 int64
	var aj, fm, fn, k0, bg, k1, c7, c8, aU, c9, bU, S, da, fo, ak, bh int64
	var aw, aV, al, u int64
	var k2, x, db, dc, dd, de, df, fp, fq, k3, aW, T, k4, aX, dg, aY float64
	var bi, aZ, am, v float64
	_, _, _, _ = hF, i1, i3, kL
	U = 0
	fr = m.G1
	if fr == 2 {
		goto A
	}
	B = l0
	y = l1
	H = l2
	C = l3
	dh = U
	di = U
	dj = U
	bV = U
	bW = U
	bX = U
	bY = U
	aS = 0
	x = float64(0)
B:
	fH = m.G1
	if fH == 2 {
		goto C
	}
	i = U
D:
	fO = m.G1
	if fO == 0 {
		goto E
	}
	dm = U
	f = dh
	c = di
	L = dj
F:
	fR = m.G1
	if fR == 0 {
		goto G
	}
	b9 = B
	ca = y
	cb = L
	cc = bV
	cd = bW
	ce = bX
	cf = bY
	c2 = aS
H:
	f8 = m.G1
	dB = 0
	if base.B2i32(f8 == dB)|base.B2i32(i == dB) != 0 {
		goto I
	}
	dD = b9
J:
	gb = m.G1
	if gb == 0 {
		goto b
	}
	cg = dD
	D = ca
	E = cb
	h = cc
	d = cd
	g = ce
	e = cf
	A = c2
n:
	gc = m.G1
	if gc != 0 {
		goto K
	}
	J = h & 15
L:
	gd = m.G1
	if gd == 0 {
		goto M
	}
	br = J
N:
	gg = m.G1
	if br != 0 {
		goto O
	}
	dE = 1
P:
	if dE != 0 {
		goto Q
	}
R:
	gk = m.G1
	if gk == 0 {
		goto S
	}
	ch = br
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	bs = ch
V:
	gq = m.G1
	if bs != 0 {
		goto W
	}
	dG = 1
X:
	if dG != 0 {
		goto Y
	}
Z:
	gX = m.G1
	if gX == 0 {
		goto aa
	}
	cj = bs
ab:
	gZ = m.G1
	if gZ == 0 {
		goto ac
	}
	bt = cj
ad:
	g2 = m.G1
	if bt != 0 {
		goto ae
	}
	dO = 1
af:
	if dO != 0 {
		goto ag
	}
ah:
	hz = m.G1
	if hz == 0 {
		goto ai
	}
	dW = bt
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	bw = dW
	N = D
	a6 = C
	bx = E
al:
	hH = m.G1
	if hH == 0 {
		goto am
	}
	by = bw
	bg = A
an:
	hJ = m.G1
	if by != 0 {
		goto ao
	}
	d5 = 1
ap:
	if d5 != 0 {
		goto aq
	}
ar:
	ih = m.G1
	if ih == 0 {
		goto as
	}
	V = by
	c8 = bg
at:
	ij = m.G1
	if ij == 0 {
		goto au
	}
	bz = a6
	ap = bx
av:
	il = m.G1
	if il == 0 {
		goto aw
	}
	bA = bz
	aU = c8
ax:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(i == 5) != 0 {
		goto ay
	}
	W = f
az:
	ip = m.G1
	if ip == 0 {
		goto aA
	}
	cq = V
	cr = bA
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(i == 6) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	ek = W
aF:
	el = cq
	cs = cr
	aa = ek
	c9 = aU
aG:
	iw = m.G1
	if iw == 0 {
		goto aH
	}
	bB = el
	aW = x
aI:
	iy = m.G1
	if bB != 0 {
		goto aJ
	}
	em = 1
aK:
	if em != 0 {
		goto aL
	}
aM:
	iC = m.G1
	if iC == 0 {
		goto aN
	}
o:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	ct = bB
	en = N
	aC = cs
	cu = aa
	O = ap
	bU = c9
	T = aW
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	cv = ct
	aq = en
	P = cu
	S = bU
aR:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(i == 8) != 0 {
		goto aS
	}
	w = cv
aT:
	iK = m.G1
	if iK == 0 {
		goto aU
	}
	ab = aq
	bD = aC
aV:
	iM = m.G1
	if iM == 0 {
		goto aW
	}
	bE = bD
aX:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(i == 9) != 0 {
		goto aY
	}
aZ:
	iS = m.G1
	if iS == 0 {
		aD = bE
		bI = P
		goto j
	}
	cw = bE
p:
	iT = m.G1
	if iT == 0 {
		goto a0
	}
	bF = cw
a1:
	iV = m.G1
	if iV == 0 {
		goto a2
	}
	bG = bF
a3:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(i == 10) != 0 {
		goto a4
	}
	cx = P
a5:
	i0 = m.G1
	if i0 == 0 {
		goto a6
	}
	ev = bG
a7:
	ew = ev
	cy = cx
a8:
	i5 = m.G1
	if i5 == 0 {
		goto a9
	}
	bH = ew
ba:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(i == 11) != 0 {
		goto bb
	}
bc:
	aD = bH
	bI = cy
j:
	i9 = m.G1
	if i9 == 0 {
		goto bd
	}
	bJ = w
	ar = bI
	aX = T
be:
	jb = m.G1
	if bJ != 0 {
		goto bf
	}
	ex = 1
bg:
	if ex != 0 {
		goto bh
	}
bi:
	jf = m.G1
	if jf == 0 {
		goto bj
	}
q:
	jh = m.G1
	if jh == 0 {
		goto bk
	}
	ey = bJ
	ez = ab
	cA = aD
	cB = ar
	cC = O
	da = S
	dg = aX
bl:
	jj = m.G1
	if jj == 0 {
		goto bm
	}
	bK = ey
	bL = ez
bn:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(i == 13) != 0 {
		goto bo
	}
bp:
	jn = m.G1
	if jn == 0 {
		goto b
	}
	eB = bK
	a8 = bL
	bM = cA
	eC = cB
	aE = cC
	fo = da
	aY = dg
bq:
	jo = m.G1
	if jo == 0 {
		goto br
	}
	aF = eB
	R = eC
	ak = fo
bs:
	jp = m.G1
	if aF != 0 {
		goto bt
	}
	eE = 1
bu:
	if eE != 0 {
		goto bv
	}
	cE = bM
bw:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 15) != 0 {
		goto bx
	}
	eF = cE
by:
	K = eF
bz:
	jx = m.G1
	if jx == 0 {
		goto bA
	}
	bO = aF
	cP = a8
	cQ = aE
	cR = h
	cS = g
	cT = e
bB:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 16) != 0 {
		goto bC
	}
bD:
	jH = m.G1
	if jH == 0 {
		goto b
	}
	cU = bO
	cV = cP
	aI = K
	a9 = R
	ba = cQ
	bb = cR
	au = cS
	av = cT
	bh = ak
	bi = aY
bE:
	jI = m.G1
	if jI == 0 {
		goto bF
	}
	bP = cU
bG:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(i == 17) != 0 {
		goto bH
	}
bI:
	jO = m.G1
	if jO == 0 {
		goto b
	}
	cW = bP
r:
	jP = m.G1
	if jP == 0 {
		goto bJ
	}
	bQ = cW
	bc = cV
bK:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 18) != 0 {
		goto bL
	}
	e0 = bQ
bM:
	jV = m.G1
	if jV != 0 {
		goto bN
	}
	bR = c + 16
bO:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(i == 19) != 0 {
		goto bP
	}
bQ:
	jY = m.G1
	if jY == 0 {
		goto b
	}
	aJ = bR
	aK = bc
	aL = aI
	aM = a9
	aN = ba
	aO = bb
	aP = au
	aQ = av
	aV = bh
	aZ = bi
g:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(i == 20) != 0 {
		goto bR
	}
bS:
	kI = m.G1
	if kI == 0 {
		goto b
	}
	ac = aJ
	ad = aK
	ae = aL
	X = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	al = aV
	am = aZ
c:
	kJ = m.G1
	if kJ == 0 {
		goto bT
	}
bU:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(i == 21) != 0 {
		goto bV
	}
b:
	kN = m.G1
	if kN == 0 {
		goto bW
	}
bX:
	m.StepsLeft = b
	return
A:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 60
	fv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	fx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kX = *(*int64)(unsafe.Add(a, uint32(G)+32))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	k2 = *(*float64)(unsafe.Add(a, uint32(G)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(G)+56))
	B = fw
	y = fx
	H = fy
	C = fz
	dh = fA
	di = fB
	dj = fC
	bV = fG
	bW = fD
	bX = fE
	bY = fF
	aS = kX
	x = k2
	goto B
a:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = t
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = s
	*(*float64)(unsafe.Add(a, uint32(I)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = p
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 60
	m.StepsLeft = b
	return
C:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	i = fN
	goto D
E:
	fP = m.G0
	dk = fP - 208
	m.G0 = dk
	fQ = *(*int32)(unsafe.Add(a, uint32(H)))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dm = base.B2i32(uint32(dl) <= uint32(y))
	f = fQ
	c = dk
	L = dl
	goto F
G:
	if dm != 0 {
		bk = B
		bl = y
		bm = L
		bn = bV
		bo = bW
		bp = bX
		bq = bY
		bS = aS
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = dn + y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bZ = int32(uint32(an) >> 4)
	if 192 <= uint32(an) {
		goto bY
	}
	b1 = bZ
	bj = 1
bZ:
	bf = base.I64_extend_i32_u(bj) + (base.I64_extend_i32_u(y) + base.I64_extend_i32_u(b1)&255)
	b2 = base.B2i32(uint64(bf) <= uint64(base.I64_extend_i32_u(L)))
	if b2 == 0 {
		goto b0
	}
b1:
	dp = b1 & 255
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dp
	cg = dp
	D = b2
	E = L
	h = an
	d = a0
	g = bj
	e = ax
	A = bf
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	b9 = bk
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	ce = bp
	cf = bq
	c2 = bS
	goto H
b2:
	Y = c + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	switch bZ - 13 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	du = y + 8
	if uint32(a1) <= uint32(du) {
		goto b5
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = dw + y
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if fZ != 0 {
		goto b6
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+2))))
	if f0 != 0 {
		goto b7
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	if f1 != 0 {
		goto b8
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	if f2 != 0 {
		b7 = 0
		b8 = 0
		goto s
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+7))))
	b4 = f3<<16 | f4<<24 | f5<<8
	b5 = du + dw
	a2 = 9
t:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = b4 | f6
	fk = base.I64_extend_i32_u(a2) + (base.I64_extend_i32_u(b6) + base.I64_extend_i32_u(y))
	if uint64(fk) <= uint64(base.I64_extend_i32_u(a1)) {
		b7 = a2
		b8 = b6
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if uint64(base.I64_extend_i32_u(a1-f7)) < uint64(fk) {
		goto k
	}
	b7 = a2
	b8 = b6
s:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	Z = b7
f:
	if Z != 0 {
		cg = B
		D = y
		E = Y
		h = an
		d = a0
		g = Z
		e = ax
		A = aS
		goto n
	}
	bk = B
	bl = y
	bm = Y
	bn = an
	bo = a0
	bp = Z
	bq = ax
	bS = aS
	goto h
bY:
	if bZ != 12 {
		goto b2
	}
	b0 = y + 1
	fS = base.B2i32(uint32(L) <= uint32(b0))
	if uint32(L) <= uint32(b0) {
		bk = B
		bl = y
		bm = L
		bn = an
		bo = a0
		bp = fS
		bq = ax
		bS = aS
		goto h
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b0+dn))))
	b1 = fT
	bj = 2
	goto bZ
b0:
	do = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fU = base.B2i32(uint64(base.I64_extend_i32_u(L-do)) < uint64(bf))
	if uint64(base.I64_extend_i32_u(L-do)) < uint64(bf) {
		bk = fU
		bl = b2
		bm = L
		bn = an
		bo = a0
		bp = bj
		bq = ax
		bS = bf
		goto h
	}
	goto b1
k:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	Z = dA
	goto f
b4:
	ds = y + 4
	if uint32(a1) <= uint32(ds) {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = dt + y
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b3+2))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b3+1))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b3+3))))
	b4 = fW<<16 | fX<<24 | fY<<8
	b5 = ds + dt
	a2 = 5
	goto t
b3:
	dq = y + 2
	if uint32(a1) <= uint32(dq) {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(y+dr+1))))
	b4 = fV << 8
	b5 = dr + dq
	a2 = 3
	goto t
b5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
	Z = dv
	goto f
b6:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx
	Z = dx
	goto f
b7:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	Z = dy
	goto f
b8:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dz
	Z = dz
	goto f
I:
	dC = 1
	m.StepsLeft = b - 1
	f9 = Fn1648(m, f, 16921507, -1, dC, -1)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == dC {
		j = b9
		k = ca
		l = C
		n = f
		o = cb
		p = cc
		q = cd
		r = ce
		s = cf
		u = c2
		v = x
		t = 0
		goto a
	}
	dD = f9
	goto J
K:
	J = cg
	goto L
M:
	switch J {
	case 0:
	case 1:
		ch = J
		goto T
	case 2:
		cj = J
		goto ab
	case 3, 4:
		dW = J
		goto aj
	case 5, 6:
		ct = J
		en = D
		aC = C
		cu = f
		O = E
		bU = A
		T = x
		goto aP
	case 7, 10:
		ey = J
		ez = D
		cA = C
		cB = f
		cC = E
		da = A
		dg = x
		goto bl
	case 8, 9:
		eB = J
		a8 = D
		bM = C
		eC = f
		aE = E
		fo = A
		aY = x
		goto bq
	case 11, 12:
		cU = J
		cV = D
		aI = C
		a9 = f
		ba = E
		bb = h
		au = g
		av = e
		bh = A
		bi = x
		goto bE
	default:
		ac = J
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ge != 0 {
		ac = J
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	br = base.B2i32(gf&144 == 0)
	goto N
O:
	dE = gg
	goto P
Q:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 1) != 0 {
		goto b9
	}
ca:
	gj = m.G1
	if gj == 0 {
		goto b
	}
	goto R
b9:
	m.StepsLeft = b - 1
	Fn1649(m, f)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gi = m.G1
	if gi == dF {
		j = br
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		r = g
		s = e
		u = A
		v = x
		t = dF
		goto a
	}
	goto ca
S:
	gl = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gl)
	goto b
U:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gn != 0 {
		ac = ch
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bs = base.B2i32(gp&144 == 0)
	goto V
W:
	dG = gq
	goto X
Y:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(i == 2) != 0 {
		goto cb
	}
cc:
	gW = m.G1
	if gW == 0 {
		goto b
	}
	goto Z
cb:
	dH = 0
	gs = m.G1
	if gs == 2 {
		goto cd
	}
	ay = f
	c3 = 1
ce:
	gy = m.G1
	if gy == 2 {
		goto cf
	}
	dJ = dH
cg:
	gF = m.G1
	gG = m.G1
	if gG != 0 {
		goto ch
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+17)))
	dK = base.B2i32(gH&144 == 0)
ci:
	if dK != 0 {
		goto cj
	}
	dL = 1
ck:
	ci = 0
	gI = m.G1
	if base.B2i32(gI == ci)|base.B2i32(dJ == ci) != 0 {
		goto cl
	}
	dM = ci
cm:
	if dM != 0 {
		goto cn
	}
co:
	gK = m.G1
	if gK == 0 {
		goto cp
	}
u:
	gV = m.G1
	if gV == 1 {
		j = bs
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		r = g
		s = e
		u = A
		v = x
		t = 2
		goto a
	}
	goto cc
cd:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(dI)))
	kY = *(*int64)(unsafe.Add(a, uint32(dI)+4))
	ay = gx
	c3 = kY
	goto ce
cq:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ay
	*(*int64)(unsafe.Add(a, uint32(dN)+4)) = c3
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	goto u
cf:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dJ = gE
	goto cg
ch:
	dK = dH
	goto ci
cj:
	dL = gF
	goto ck
cl:
	dM = dL
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1649(m, ay)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cq
	}
	goto co
cp:
	gL = 4
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(gL)
	*(*int64)(unsafe.Add(a, uint32(ay))) = c3
	goto u
aa:
	gY = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gY)
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	goto b
ac:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g0 != 0 {
		ac = cj
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bt = base.B2i32(g1&144 == 0)
	goto ad
ae:
	dO = g2
	goto af
ag:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(i == 3) != 0 {
		goto cr
	}
cs:
	hy = m.G1
	if hy == 0 {
		goto b
	}
	goto ah
cr:
	dP = 0
	g4 = m.G1
	if g4 == 2 {
		goto ct
	}
	az = f
	c4 = 0
cu:
	ha = m.G1
	if ha == 2 {
		goto cv
	}
	dR = dP
cw:
	hh = m.G1
	hi = m.G1
	if hi != 0 {
		goto cx
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	dS = base.B2i32(hj&144 == 0)
cy:
	if dS != 0 {
		goto cz
	}
	dT = 1
cA:
	ck = 0
	hk = m.G1
	if base.B2i32(hk == ck)|base.B2i32(dR == ck) != 0 {
		goto cB
	}
	dU = ck
cC:
	if dU != 0 {
		goto cD
	}
cE:
	hm = m.G1
	if hm == 0 {
		goto cF
	}
v:
	hx = m.G1
	if hx == 1 {
		j = bt
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		r = g
		s = e
		u = A
		v = x
		t = 3
		goto a
	}
	goto cs
ct:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 12
	g8 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kZ = *(*int64)(unsafe.Add(a, uint32(dQ)+4))
	az = g9
	c4 = kZ
	goto cu
cG:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = az
	*(*int64)(unsafe.Add(a, uint32(dV)+4)) = c4
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 12
	goto v
cv:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dR = hg
	goto cw
cx:
	dS = dP
	goto cy
cz:
	dT = hh
	goto cA
cB:
	dU = dT
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1649(m, az)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cG
	}
	goto cE
cF:
	hn = 4
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(hn)
	*(*int64)(unsafe.Add(a, uint32(az))) = c4
	goto v
ai:
	hA = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(hA)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto b
ak:
	a3 = g + e
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = c + 144
	fl = 0
	if aA == 0 {
		goto cH
	}
	bu = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = base.B2i32(a4 == 43) | base.B2i32(a4 == 45)
	dY = a5 | bu
	if uint32(aA) <= uint32(dY) {
		goto l
	}
	dZ = a3 + a5
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if hC != 48 {
		goto l
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+1)))
	if hD|32 != 120 {
		goto l
	}
	bT = fl
	cl = dY
	db = float64(1)
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a3+cl))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[16]))))
	if hE&8 == 0 {
		bv = bu
		goto i
	}
	if 1152921504606846976 <= uint64(bT) {
		goto cJ
	}
	c5 = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(cm<<1))>>7)&9+cm)&15) | bT<<4
	dc = db
cK:
	d0 = cl + 1
	if uint32(d0) < uint32(aA) {
		bT = c5
		cl = d0
		db = dc
		goto cI
	}
	aj = c5
	df = dc
cL:
	if base.F64_gt(df, float64(1)) == 0 {
		goto cM
	}
cN:
	fp = base.F64_mul(df, base.F64_convert_i64_u(aj))
	if a4 != 45 {
		goto cO
	}
	fq = base.F64_neg(fp)
cP:
	*(*float64)(unsafe.Add(a, uint32(dX))) = fq
	co = 1
w:
	bw = aA
	N = a3
	a6 = co
	bx = dX
	goto al
cH:
	co = 2
	goto w
i:
	co = bv
	goto w
l:
	if uint32(aA) <= uint32(a5) {
		bv = bu
		goto i
	}
	d1 = aA - a5
	aT = fl
	cn = a3 + a5
	dd = float64(1)
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if uint32((d2-58)&255) < 246 {
		bv = bu
		goto i
	}
	hF = base.B2i32(uint64(aT) < 1152921504606846976)
	if uint64(aT) < 1152921504606846976 {
		goto cR
	}
	de = base.F64_mul(dd, float64(10))
cS:
	if uint64(aT) < 1152921504606846976 {
		goto cT
	}
	c6 = aT
cU:
	d3 = 1
	d4 = d1 - d3
	if d4 != 0 {
		d1 = d4
		aT = c6
		cn = cn + d3
		dd = de
		goto cQ
	}
	aj = c6
	df = de
	goto cL
cJ:
	c5 = bT
	dc = base.F64_mul(db, float64(16))
	goto cK
cR:
	de = dd
	goto cS
cT:
	c6 = aT*10 + base.I64_extend_i32_u(d2)&255 - 48
	goto cU
x:
	if aj == int64(-9223372036854775807-1) {
		goto cV
	}
	fm = 0 - aj
cW:
	if a4 != 45 {
		goto cX
	}
	fn = fm
cY:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = fn
	bv = 0
	goto i
cM:
	hG = base.B2i32(a4 != 45)
	if 0 <= aj {
		goto x
	}
	if hG|base.B2i32(aj != int64(-9223372036854775807-1)) == 0 {
		goto x
	}
	goto cN
cO:
	fq = fp
	goto cP
cV:
	fm = aj
	goto cW
cX:
	fn = aj
	goto cY
am:
	switch a6 {
	case 0:
	case 1:
		V = bw
		c8 = A
		goto at
	default:
		ac = bw
		ad = N
		ae = a6
		X = f
		af = bx
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	by = base.B2i32(hI&144 == 0)
	bg = k0
	goto an
ao:
	d5 = hJ
	goto ap
aq:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 4) != 0 {
		goto cZ
	}
c0:
	ig = m.G1
	if ig == 0 {
		goto b
	}
	goto ar
cZ:
	d6 = 0
	hL = m.G1
	if hL == 2 {
		goto c1
	}
	aB = f
	c7 = bg
c2:
	hR = m.G1
	if hR == 2 {
		goto c3
	}
	d8 = d6
c4:
	hY = m.G1
	hZ = m.G1
	if hZ != 0 {
		goto c5
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	d9 = base.B2i32(h0&144 == 0)
c6:
	if d9 != 0 {
		goto c7
	}
	ea = 1
c8:
	cp = 0
	h1 = m.G1
	if base.B2i32(h1 == cp)|base.B2i32(d8 == cp) != 0 {
		goto c9
	}
	eb = cp
da:
	if eb != 0 {
		goto db
	}
dc:
	h3 = m.G1
	if h3 == 0 {
		goto dd
	}
y:
	ie = m.G1
	if ie == 1 {
		j = by
		k = N
		l = a6
		n = f
		o = bx
		p = h
		q = d
		r = g
		s = e
		u = bg
		v = x
		t = 4
		goto a
	}
	goto c0
c1:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	k1 = *(*int64)(unsafe.Add(a, uint32(d7)+4))
	aB = hQ
	c7 = k1
	goto c2
de:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aB
	*(*int64)(unsafe.Add(a, uint32(ec)+4)) = c7
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto y
c3:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	d8 = hX
	goto c4
c5:
	d9 = d6
	goto c6
c7:
	ea = hY
	goto c8
c9:
	eb = ea
	goto da
db:
	m.StepsLeft = b - 1
	Fn1649(m, aB)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto de
	}
	goto dc
dd:
	h4 = 4
	*(*uint16)(unsafe.Add(a, uint32(aB)+16)) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(aB))) = c7
	goto y
as:
	ii = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ii)
	*(*int64)(unsafe.Add(a, uint32(f))) = bg
	goto b
au:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ee = base.B2i32(ed == 45) | base.B2i32(ed == 43) + N
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	bz = base.B2i32(ik != 48)
	ap = ee
	goto av
aw:
	if bz == 0 {
		goto df
	}
	eh = bz
dg:
	bA = eh
	aU = base.I64_extend_i32_s(V) + 1
	goto ax
df:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	eg = base.B2i32(ef|32 == 120)
	if ef|32 == 120 {
		el = V
		cs = eg
		aa = f
		c9 = c8
		goto aG
	}
	eh = eg
	goto dg
ay:
	m.StepsLeft = b - 1
	in = Fn1603(m, d, aU)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		j = V
		k = N
		l = bA
		n = f
		o = ap
		p = h
		q = d
		r = g
		s = e
		u = aU
		v = x
		t = 5
		goto a
	}
	W = in
	goto az
aA:
	if W == 0 {
		aJ = V
		aK = N
		aL = bA
		aM = W
		aN = ap
		aO = h
		aP = g
		aQ = e
		aV = aU
		aZ = x
		goto g
	}
	ei = 0
	ej = base.B2i32(V == ei)
	if ej == ei {
		goto dh
	}
di:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(iq)
	m.StepsLeft = b - 1
	ir = Fn1838(m, W, c+144)
	a = m.M
	b = m.StepsLeft
	cq = ir
	cr = ej
	goto aB
dh:
	base.MemoryCopy(m, W, N, V)
	goto di
aC:
	m.StepsLeft = b - 1
	Fn1605(m, d, W)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		j = cq
		k = N
		l = cr
		n = W
		o = ap
		p = h
		q = d
		r = g
		s = e
		u = aU
		v = x
		t = 6
		goto a
	}
	goto aD
aE:
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	ek = iv
	goto aF
aH:
	k3 = *(*float64)(unsafe.Add(a, uint32(c)+144))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	bB = base.B2i32(ix&144 == 0)
	aW = k3
	goto aI
aJ:
	em = iy
	goto aK
aL:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(i == 7) != 0 {
		goto dj
	}
dk:
	iB = m.G1
	if iB == 0 {
		goto o
	}
	goto aM
dj:
	m.StepsLeft = b - 1
	Fn1649(m, aa)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		j = bB
		k = N
		l = cs
		n = aa
		o = ap
		p = h
		q = d
		r = g
		s = e
		u = c9
		v = aW
		t = 7
		goto a
	}
	goto dk
aN:
	iD = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(iD)
	goto o
aO:
	if base.F64_ne(aW, aW) != 0 {
		goto b
	}
	iF = 8
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(iF)
	*(*float64)(unsafe.Add(a, uint32(aa))) = aW
	goto b
aQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		ac = ct
		ad = a7
		ae = aC
		X = cu
		af = O
		ag = h
		ah = g
		ai = e
		al = bU
		am = T
		goto c
	}
	bC = g + e
	eo = base.B2i32(bC == 0)
	if bC == 0 {
		aJ = eo
		aK = a7
		aL = aC
		aM = bC
		aN = O
		aO = h
		aP = g
		aQ = e
		aV = bU
		aZ = T
		goto g
	}
	cv = eo
	aq = a7
	P = bC
	S = base.I64_extend_i32_s(a7) + 1
	goto aR
aS:
	m.StepsLeft = b - 1
	iI = Fn1603(m, d, S)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		j = cv
		k = aq
		l = aC
		n = P
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 8
		goto a
	}
	w = iI
	goto aT
aU:
	if w == 0 {
		aJ = w
		aK = aq
		aL = aC
		aM = P
		aN = O
		aO = h
		aP = g
		aQ = e
		aV = S
		aZ = T
		goto g
	}
	if aq != 0 {
		goto dl
	}
dm:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aq))) = uint8(ep)
	m.StepsLeft = b - 1
	iL = Fn1838(m, w, c+16)
	a = m.M
	b = m.StepsLeft
	ab = iL
	bD = base.B2i32(d == ep)
	goto aV
dl:
	base.MemoryCopy(m, w, P, aq)
	goto dm
aW:
	if bD != 0 {
		cw = bD
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(iN) <= uint32(w) {
		goto dn
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(iO) <= uint32(w) {
		goto do
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(w) < uint32(iP)) {
		er = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(w))) = er
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = w
		aD = er
		bI = P
		goto j
	}
dn:
	es = *(*int32)(unsafe.Add(a, uint32(d)+552))
	et = base.B2i32(es == 0)
	if es == 0 {
		cw = et
		goto p
	}
	bE = et
	goto aX
do:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	aD = eq
	bI = P
	goto j
aY:
	m.StepsLeft = b - 1
	Fn1582(m, d, w)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		j = w
		k = ab
		l = bE
		n = P
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 9
		goto a
	}
	goto aZ
a0:
	iU = *(*int32)(unsafe.Add(a, _consts[17]))
	bF = base.B2i32(iU == 0)
	goto a1
a2:
	if bF != 0 {
		ew = bF
		cy = P
		goto a8
	}
	iW = *(*int32)(unsafe.Add(a, _consts[18]))
	bG = iW
	goto a3
a4:
	m.StepsLeft = b - 1
	iY = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		j = w
		k = ab
		l = bG
		n = P
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 10
		goto a
	}
	cx = iY
	goto a5
a6:
	i1 = 18703064
	i2 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = i2 - cx
	i3 = 18703100
	i4 = *(*int32)(unsafe.Add(a, _consts[20]))
	eu = i4 - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = eu
	ev = eu
	goto a7
a9:
	i6 = *(*int32)(unsafe.Add(a, _consts[21]))
	bH = i6
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = w
		k = ab
		l = bH
		n = cy
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 11
		goto a
	}
	goto bc
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab <= 0 {
		ac = w
		ad = ab
		ae = aD
		X = cz
		af = O
		ag = h
		ah = g
		ai = e
		al = S
		am = T
		goto c
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+17)))
	bJ = base.B2i32(ja&144 == 0)
	ar = cz
	aX = k4
	goto be
bf:
	ex = jb
	goto bg
bh:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(i == 12) != 0 {
		goto dp
	}
dq:
	je = m.G1
	if je == 0 {
		goto q
	}
	goto bi
dp:
	m.StepsLeft = b - 1
	Fn1649(m, ar)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		j = bJ
		k = ab
		l = aD
		n = ar
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = aX
		t = 12
		goto a
	}
	goto dq
bj:
	jg = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(jg)
	goto q
bk:
	if base.F64_ne(aX, aX) != 0 {
		goto b
	}
	ji = 8
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(ji)
	*(*float64)(unsafe.Add(a, uint32(ar))) = aX
	goto b
bm:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = g + e
	bL = jk
	goto bn
bo:
	eA = 1
	m.StepsLeft = b - 1
	Fn1719(m, H, bK, bL, eA, -1)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == eA {
		j = bK
		k = bL
		l = cA
		n = cB
		o = cC
		p = h
		q = d
		r = g
		s = e
		u = da
		v = dg
		t = 13
		goto a
	}
	goto bp
br:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = base.B2i32(d == 0)
	R = eD
	ak = base.I64_extend_i32_u(eD) + 1
	goto bs
bt:
	eE = jp
	goto bu
bv:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(i == 14) != 0 {
		goto dr
	}
	cD = bM
ds:
	jt = m.G1
	if jt == 0 {
		K = cD
		goto bz
	}
	cE = cD
	goto bw
dr:
	m.StepsLeft = b - 1
	jr = Fn1603(m, d, ak)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		j = aF
		k = a8
		l = bM
		n = R
		o = aE
		p = h
		q = d
		r = g
		s = e
		u = ak
		v = aY
		t = 14
		goto a
	}
	cD = jr
	goto ds
bx:
	m.StepsLeft = b - 1
	jv = Fn1588(m, ak)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		j = aF
		k = a8
		l = cE
		n = R
		o = aE
		p = h
		q = d
		r = g
		s = e
		u = ak
		v = aY
		t = 15
		goto a
	}
	eF = jv
	goto by
bA:
	if K == 0 {
		aJ = aF
		aK = a8
		aL = K
		aM = R
		aN = aE
		aO = h
		aP = g
		aQ = e
		aV = ak
		aZ = aY
		goto g
	}
	eG = 0
	if R != 0 {
		goto dt
	}
	cO = eG
	eT = aE
	eU = h
	eV = g
	eW = e
du:
	eX = cO + K
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(jE)
	bO = cO
	cP = eX
	cQ = eT
	cR = eU
	cS = eV
	cT = eW
	goto bB
dt:
	eH = g + e
	F = eG
	aG = 0
	eI = h
	aH = e
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = aG + eH
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == 92 {
		goto dw
	}
	*(*uint8)(unsafe.Add(a, uint32(F+K))) = uint8(cG)
	cL = F + 1
	eQ = aG
	eR = cG
	cM = eI
	cN = aH
dx:
	eS = eQ + 1
	if uint32(eS) < uint32(R) {
		F = cL
		aG = eS
		eI = cM
		aH = cN
		goto dv
	}
	cO = cL
	eT = eR
	eU = cM
	eV = eH
	eW = cN
	goto du
dw:
	m.StepsLeft = b - 1
	cH = Fn2124(m, cF, R-aG, c+16)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		goto dy
	}
	if 127 < uint32(z) {
		goto dz
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(F+K))) = uint8(z)
	as = F + 1
	at = aH
d:
	cL = as
	eQ = aG + cH - 1
	eR = z
	cM = cH
	cN = at
	goto dx
dz:
	if uint32(z) <= 2047 {
		goto dA
	}
	if uint32(z) <= 65535 {
		goto dB
	}
	if z == 629145 {
		as = F
		at = aH
		goto d
	}
	bN = F + K
	cJ = 63
	cK = 128
	jB = z&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+3))) = uint8(jB)
	jC = int32(uint32(z)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(jC)
	eP = int32(uint32(z)>>6)&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+2))) = uint8(eP)
	jD = int32(uint32(z)>>12)&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+1))) = uint8(jD)
	as = F + 4
	at = eP
	goto d
dy:
	if aG+cH != R {
		goto m
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	switch eJ - 10 {
	case 0, 3:
		as = F
		at = aH
		goto d
	case 1, 2:
		goto m
	default:
	}
	if eJ != 226 {
		goto m
	}
	as = F
	at = aH
	goto d
dA:
	eK = F + K
	eL = z&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eK+1))) = uint8(eL)
	jy = int32(uint32(z)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(jy)
	as = F + 2
	at = eL
	goto d
dB:
	cI = F + K
	eM = 63
	eN = 128
	eO = z&eM | eN
	*(*uint8)(unsafe.Add(a, uint32(cI+2))) = uint8(eO)
	jz = int32(uint32(z)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(jz)
	jA = int32(uint32(z)>>6)&eM | eN
	*(*uint8)(unsafe.Add(a, uint32(cI+1))) = uint8(jA)
	as = F + 3
	at = eO
	goto d
bC:
	eY = 1
	m.StepsLeft = b - 1
	Fn1719(m, H, K, bO, eY, 1080)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == eY {
		j = bO
		k = cP
		l = K
		n = R
		o = cQ
		p = cR
		q = d
		r = cS
		s = cT
		u = ak
		v = aY
		t = 16
		goto a
	}
	goto bD
bF:
	switch aI {
	case 0:
		goto dC
	default:
		cW = cU
		goto r
	case 2:
	}
dD:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = au + jL
	goto bG
dC:
	jJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+8)))
	jK = base.B2i32(eZ&16 == 0)
	if eZ&16 == 0 {
		cW = jK
		goto r
	}
	goto dD
bH:
	m.StepsLeft = b - 1
	Fn1719(m, H, av, bP, 0, -1)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		j = bP
		k = cV
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		r = au
		s = av
		u = bh
		v = bi
		t = 17
		goto a
	}
	goto bI
bJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jQ + au
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	jR = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(jR)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 42
	bQ = c + 144
	bc = c + 16
	goto bK
bL:
	m.StepsLeft = b - 1
	jT = Fn2134(m, bQ, 0, bc)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		j = bQ
		k = bc
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		r = au
		s = av
		u = bh
		v = bi
		t = 18
		goto a
	}
	e0 = jT
	goto bM
bN:
	bR = e0
	goto bO
bP:
	e1 = 0
	m.StepsLeft = b - 1
	Fn2135(m, bR, e1, e1)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		j = bR
		k = bc
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		r = au
		s = av
		u = bh
		v = bi
		t = 19
		goto a
	}
	goto bQ
bR:
	e2 = 0
	j0 = m.G1
	if j0 == 2 {
		goto dE
	}
	aR = H
	cX = e2
dF:
	j7 = m.G1
	if j7 == 2 {
		goto dG
	}
	cY = e2
dH:
	ke = m.G1
	kf = m.G1
	if kf != 0 {
		goto dI
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+17)))
	bd = e4
	e5 = base.B2i32(kg&144 == 0)
dJ:
	if e5 != 0 {
		goto dK
	}
	e6 = 1
dL:
	if e6 != 0 {
		goto dM
	}
dN:
	kl = m.G1
	if kl == 0 {
		goto dO
	}
dP:
	cZ = bd
dQ:
	kn = m.G1
	if kn == 0 {
		goto dR
	}
	Q = aR
	c0 = cZ
dS:
	kp = m.G1
	if kp == 0 {
		goto dT
	}
	c1 = c0
dU:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(cY == 1) != 0 {
		goto dV
	}
dW:
	kw = m.G1
	if kw == 0 {
		goto dX
	}
e:
	kH = m.G1
	if kH == 1 {
		j = aJ
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = d
		r = aP
		s = aQ
		u = aV
		v = aZ
		t = 20
		goto a
	}
	goto bS
dE:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 8
	j4 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	aR = j5
	cX = j6
	goto dF
z:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = fh
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ff
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = fg
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 8
	goto e
dG:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	cY = kd
	goto dH
dI:
	bd = cX
	e5 = cX
	goto dJ
dK:
	e6 = ke
	goto dL
dM:
	kh = m.G1
	e7 = 0
	if base.B2i32(kh == e7)|base.B2i32(cY == e7) != 0 {
		goto dY
	}
dZ:
	kj = m.G1
	if kj == 0 {
		goto d0
	}
	goto dN
dY:
	m.StepsLeft = b - 1
	Fn1649(m, bd)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		ff = aR
		fg = bd
		fh = 0
		goto z
	}
	goto dZ
d0:
	kk = *(*int32)(unsafe.Add(a, uint32(aR)))
	cZ = kk
	goto dQ
dO:
	km = 1
	*(*uint16)(unsafe.Add(a, uint32(bd)+16)) = uint16(km)
	goto dP
dR:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = 7
	e8 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+83)))
	Q = e8
	c0 = ko
	goto dS
dT:
	if c0 != 0 {
		goto e
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+84)))
	if kq != 0 {
		goto e
	}
	kr = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+83)) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(Q)+220))
	if 0 < ks {
		goto d1
	}
d2:
	e9 = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+332)) = uint16(e9)
	kt = *(*int32)(unsafe.Add(a, uint32(Q)+328))
	*(*int32)(unsafe.Add(a, uint32(Q)+328)) = kt + 1
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	if fa == e9 {
		goto e
	}
	c1 = fa
	goto dU
d1:
	*(*int32)(unsafe.Add(a, uint32(Q)+320)) = 1
	goto d2
dV:
	m.StepsLeft = b - 1
	Fn1644(m, c1, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	fb = 1
	kv = m.G1
	if kv == fb {
		ff = Q
		fg = c1
		fh = fb
		goto z
	}
	goto dW
dX:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = 7
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+164))
	if fd == 0 {
		goto e
	}
	be = fd
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 7
	kx = *(*int32)(unsafe.Add(a, uint32(be)+40))
	*(*int32)(unsafe.Add(a, uint32(be)+40)) = kx + 1
	fe = *(*int32)(unsafe.Add(a, uint32(be)+164))
	if fe != 0 {
		be = fe
		goto d3
	}
	goto e
bT:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	goto bU
bV:
	fj = 1
	m.StepsLeft = b - 1
	kL = Fn1648(m, X, 16921507, -1, fj, -1)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == fj {
		j = ac
		k = ad
		l = ae
		n = X
		o = af
		p = ag
		q = d
		r = ah
		s = ai
		u = al
		v = am
		t = 21
		goto a
	}
	goto b
bW:
	m.G0 = c + 208
	goto bX
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hY, hZ, h0, h1, h2, d, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, f, i, W, du, fh int32
	var ay, fi, aV, dv, l, dw, n, O, X, o, P, fj, p, Q, R, io int32
	var ip, iq, ir, is, it, iu, S, iv, iw, fk, fl, ix, b3, c, g, iy int32
	var iz, dx, iA, iB, iC, b4, aW, ad, ah, iD, fm, iE, fn, dy, iF, iG int32
	var b5, iH, fo, dz, iI, fp, aX, b6, iJ, fq, fr, fs, ft, fu, az, aA int32
	var fv, b7, iK, iL, iM, iN, b8, iO, aY, iP, iQ, fw, iR, b9, iS, fx int32
	var fy, dA, iT, fz, ca, fA, fB, fC, fD, dB, fE, dC, dD, iU, iV, fF int32
	var iW, iX, fG, fH, aZ, cb, a0, T, U, Y, iY, a1, dE, iZ, fI, fJ int32
	var fK, i0, cc, aB, a2, i1, i2, i3, V, i4, dF, fL, cd, fM, i5, an int32
	var ce, a3, fN, dG, fO, i6, fP, fQ, fR, i7, ao, fS, fT, a4, i8, i9 int32
	var ja, ai, cf, jb, jc, a5, jd, fU, je, jf, jg, jh, ji, jj, aC, jk int32
	var fV, dH, jl, jm, jn, fW, fX, jo, jp, fY, fZ, a6, f0, a7, jq, dI int32
	var jr, f1, aD, cg, dJ, js, jt, ju, Z, jv, ch, ci, jw, aE, cj, ck int32
	var f2, dK, f3, jx, f4, f5, f6, jy, dL, dM, dN, f7, dO, jz, dP, dQ int32
	var f8, f9, ga, gb, gc, gd, ge, gf, dR, dS, cl, aF, a8, dT, a9, ba int32
	var bb, bc, jA, aG, dU, bd, cm, gg, cn, gh, jB, gi, dV, dW, dX, dY int32
	var co, dZ, d0, d1, d2, d3, d4, jC, jD, d5, d6, cp, aa, d7, aH, d8 int32
	var aI, d9, be, ea, jE, gj, gk, eb, gl, gm, gn, gp, ec, ap, gq, gr int32
	var jF, jG, gs, gt, gu, gv, ed, jH, gw, gx, gy, gz, cq, gA, jI, jJ int32
	var ee, bf, cr, gB, ef, gC, gD, jK, gE, gF, eg, eh, gG, ei, bg, cs int32
	var bh, aJ, aK, ct, cu, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cv, cw, cx, aj, bi, cy, aq, cz, cA, cB, cC, cD, ej, cE, jL, ek int32
	var gS, gT, jM, bj, gU, gV, cF, jN, el, em, en, gW, jO, jP, gX, cG int32
	var eo, gY, jQ, jR, gZ, g0, ep, g1, g2, g3, eq, g4, jS, jT, g5, g6 int32
	var g7, g8, g9, ha, hb, cH, jU, jV, er, es, et, hc, jW, jX, hd, he int32
	var eu, hf, hg, cI, ev, ew, hh, hi, hj, hk, hl, hm, hn, ho, ex, ey int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, jY, cV, hp, jZ int32
	var hq, hr, hs, ht, ae, ar, hu, cW, cX, aL, as, cY, cZ, at, aM, c0 int32
	var af, c1, ak, ag, au, aN, av, aO, ez, j0, c2, j1, j2, c3, hv, hw int32
	var aw, hx, hy, hz, c4, eA, c5, c6, aP, j3, hA, j4, c7, aQ, j5, c8 int32
	var j6, hB, hC, hD, hE, hF, bk, hG, c9, da, ab, aR, j7, eB, j8, j9 int32
	var ka, db, kb, kc, eC, kd, dc, dd, eD, de, ke, kf, hH, eE, kg, eF int32
	var hI, eG, hJ, df, al, bl, dg, kh, hK, eH, ki, kj, kk, hL, eI, kl int32
	var km, hM, eJ, kn, ko, bm, bn, bo, bp, kp, eK, hN, dh, di, dj, dk int32
	var dl, dm, kq, eL, hO, kr, ks, hP, bq, br, eM, ax, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, kt, hQ, dn, hR, eN int32
	var eO, eP, ku, do, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, kv, kw, fa, bH, bI, aS, bJ, j int32
	var k, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, kx int32
	var dp, ky, kz, kA, kB, kC, kD, hS, hT, fb, kE, kF, kG, fc, kH, kI int32
	var dq, kJ, kK, dr, kL, kM, kN, fd, kO, kP, kQ, kR, kS, hU, hV, hW int32
	var hX, kT, kU, fe, kV, kW, N, kX, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, kY, kZ, k0 int32
	var k1, k2, k3, e, k4, k5, k6 int32
	var k7, am, aT, bX, bY, bZ, ff, b0, ds, dt, aU, b1, fg, b2, L int64
	_, _ = kP, kR
	h = 0
	hY = m.G1
	if hY == 2 {
		goto v
	}
	f = l0
	i = l1
	W = l2
	du = h
	fh = h
	ay = h
	fi = h
	aV = h
	dv = h
	l = h
	dw = h
	n = h
	O = h
	X = h
	o = h
	P = h
	fj = h
	p = h
	Q = h
	R = h
	am = 0
w:
	io = m.G1
	if io == 2 {
		goto x
	}
	S = h
y:
	iv = m.G1
	if iv == 0 {
		goto z
	}
	b3 = fh
	c = fi
	g = fj
A:
	iy = m.G1
	if iy == 0 {
		goto B
	}
	b4 = du
	aW = b3
	ad = dv
	ah = dw
C:
	iD = m.G1
	if aW != 0 {
		goto D
	}
	fm = 1
E:
	if fm != 0 {
		goto F
	}
	dz = aV
G:
	iI = m.G1
	if iI == 0 {
		goto H
	}
	aX = b4
	b6 = aW
I:
	iJ = m.G1
	if iJ == 0 {
		goto J
	}
	fs = aX
	ft = b6
	fu = ay
K:
	az = fs
	aA = ft
	fv = fu
	b7 = dz
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = m.G1
	if iK == 0 {
		goto M
	}
	b8 = fv
N:
	iO = m.G1
	if iO == 0 {
		goto O
	}
	aY = b8
P:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(S == 1) != 0 {
		goto Q
	}
	b9 = b7
R:
	iS = m.G1
	if b9 != 0 {
		goto S
	}
	fx = 1
T:
	if fx == 0 {
		dV = W
		dW = az
		dX = aA
		dY = aY
		co = b9
		dZ = ad
		d0 = l
		d1 = ah
		d2 = n
		d3 = X
		d4 = p
		ff = am
		goto i
	}
	fy = aY
	dA = b9
U:
	iT = m.G1
	if iT == 0 {
		goto V
	}
	fB = az
	fC = aA
	fD = fy
W:
	dB = fB
	fE = fC
	dC = fD
	dD = dA
X:
	iU = m.G1
	if iU == 0 {
		goto Y
	}
	fH = fE
Z:
	aZ = dB
	cb = fH
	a0 = dC
	T = dD
	U = ad
	Y = ah
j:
	iY = m.G1
	if iY == 0 {
		goto aa
	}
	dE = cb
ab:
	iZ = m.G1
	if iZ == 0 {
		goto ac
	}
	cc = W
	aB = aZ
	a2 = dE
	aT = am
ad:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(S == 2) != 0 {
		goto ae
	}
	V = a0
af:
	i4 = m.G1
	if i4 == 0 {
		goto ag
	}
	ao = cc
	fS = aB
	fT = a2
	a4 = V
	bX = aT
ah:
	i8 = m.G1
	if i8 == 0 {
		goto ai
	}
	ai = fS
	cf = fT
aj:
	jb = m.G1
	if jb == 0 {
		goto ak
	}
	a5 = cf
al:
	jd = m.G1
	if a5 != 0 {
		goto am
	}
	fU = 1
an:
	if fU != 0 {
		goto ao
	}
ap:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(S == 4) != 0 {
		goto aq
	}
	aC = X
ar:
	jk = m.G1
	if jk == 0 {
		goto as
	}
	dH = a5
at:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(S == 5) != 0 {
		goto au
	}
av:
	jn = m.G1
	if jn == 0 {
		N = g
		goto b
	}
	fW = dH
	fX = aC
aw:
	jo = m.G1
	if jo == 0 {
		goto ax
	}
	fY = ao
	fZ = fX
ay:
	a6 = fY
	f0 = fW
	a7 = fZ
az:
	jq = m.G1
	if jq == 0 {
		goto aA
	}
	aD = ai
	cg = f0
	dJ = a4
	bY = bX
aB:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(S == 6) != 0 {
		goto aC
	}
	Z = dJ
aD:
	jv = m.G1
	if jv == 0 {
		goto aE
	}
	f8 = a6
	f9 = aD
	ga = cg
	gb = T
	gc = U
	gd = l
	ge = n
	gf = p
aF:
	dR = f8
	dS = f9
	cl = ga
	aF = Z
	a8 = gb
	dT = gc
	a9 = gd
	ba = ge
	bb = a7
	bc = gf
	bZ = bY
k:
	jA = m.G1
	if jA == 0 {
		goto aG
	}
	dV = dR
	dW = dS
	dX = cl
	dY = aF
	co = a8
	dZ = dT
	d0 = a9
	d1 = Y
	d2 = ba
	d3 = bb
	d4 = bc
	ff = bZ
i:
	jC = m.G1
	if jC == 0 {
		goto aH
	}
	d5 = dV
	d6 = dW
	cp = dX
	aa = dY
	d7 = co
	aH = dZ
	d8 = d0
	aI = d1
	d9 = d2
	be = d3
	ea = d4
	b0 = ff
l:
	jE = m.G1
	if jE == 0 {
		goto aI
	}
	gI = d5
	gJ = d6
	gK = cp
	gL = d7
	gM = d8
	gN = d9
	gO = O
	gP = o
	gQ = P
	gR = ea
aJ:
	cv = gI
	cw = gJ
	cx = gK
	aj = aa
	bi = gL
	cy = aH
	aq = gM
	cz = aI
	cA = gN
	cB = gO
	cC = be
	cD = gP
	ej = gQ
	cE = gR
	ds = b0
m:
	jL = m.G1
	if jL != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	ek = Fn1771(m, c, aj, aq)
	a = m.M
	b = m.StepsLeft
	gS = 0
	gT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gS < gT {
		goto aL
	}
aM:
	cI = 0
aN:
	if cI == 0 {
		goto aO
	}
	hh = cv
	hi = cx
	hj = cI
aP:
	hk = hh
	hl = hi
	hm = hj
	hn = ek
	ho = 0
aQ:
	ex = hk
	ey = cw
	cJ = hl
	cK = aj
	cL = bi
	cM = cy
	cN = hm
	cO = cz
	cP = cB
	cQ = cC
	cR = cD
	cS = hn
	cT = cE
	dt = ds
	cU = ho
n:
	jY = m.G1
	if jY == 0 {
		goto aR
	}
	hq = ex
	hr = ey
	hs = cR
	ht = Q
aS:
	ae = f
	ar = i
	hu = hq
	cW = hr
	cX = cJ
	aL = cK
	as = c
	cY = cL
	cZ = cM
	at = cN
	aM = S
	c0 = cO
	af = cU
	c1 = cP
	ak = cQ
	ag = hs
	au = cS
	aN = g
	av = cT
	aO = ht
	ez = R
	aU = dt
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 != 0 {
		goto aU
	}
	c2 = base.B2i32(ak < 0)
aV:
	j1 = m.G1
	if j1 == 0 {
		goto aW
	}
	hw = c2
	aw = c0
	hx = ez
aX:
	hy = hw
	hz = cW
	c4 = cX
	eA = cY
	c5 = cZ
	c6 = c1
	aP = hx
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = m.G1
	if j3 == 0 {
		goto aZ
	}
	c7 = hy
	aQ = hz
a0:
	j5 = m.G1
	if j5 == 0 {
		goto a1
	}
	hD = c7
	hE = c4
	hF = eA
	bk = c6
a2:
	hG = hD
	c9 = aQ
	da = hE
	ab = hF
	aR = c5
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = m.G1
	if j7 != 0 {
		goto a4
	}
	eB = bk | base.B2i32(ab == at)
a5:
	j8 = m.G1
	if j8 == 0 {
		goto a6
	}
	df = eB
	al = c9
	bl = da
	dg = aR
a7:
	kh = m.G1
	if kh == 0 {
		goto a8
	}
	eH = df
a9:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(aM == 7) != 0 {
		goto ba
	}
	hL = eH
bb:
	eI = hL
o:
	kl = m.G1
	if kl == 0 {
		goto bc
	}
	eJ = eI
bd:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(aM == 8) != 0 {
		goto be
	}
bf:
	bm = eJ
	bn = al
	bo = bl
	bp = dg
c:
	kp = m.G1
	if kp == 0 {
		goto bg
	}
	hN = ab
bh:
	dh = bm
	di = bn
	dj = bo
	dk = hN
	dl = bp
	dm = bk
p:
	kq = m.G1
	if kq == 0 {
		goto bi
	}
	hO = aP
bj:
	kr = m.G1
	if kr == 0 {
		goto bk
	}
	hP = di
bl:
	bq = ae
	br = ar
	eM = dh
	ax = hP
	bs = dj
	bt = aL
	bu = as
	bv = dk
	bw = dl
	bx = at
	by = aM
	bz = aw
	bA = af
	bB = dm
	bC = ak
	bD = au
	bE = aN
	bF = av
	bG = hO
	b1 = aU
q:
	kt = m.G1
	if kt == 0 {
		goto bm
	}
	eN = eM
	eO = ag
	eP = aO
bn:
	ku = m.G1
	if ku == 0 {
		fa = bq
		bH = br
		bI = eN
		aS = ax
		bJ = bs
		j = bt
		k = bu
		bK = bv
		bL = bw
		bM = bx
		bN = by
		bO = bz
		bP = bA
		bQ = bB
		bR = bC
		bS = eO
		bT = bD
		ac = bE
		bU = bF
		bV = eP
		bW = bG
		b2 = b1
		goto r
	}
	do = bq
	eQ = br
	eR = eN
	eS = ax
	eT = bs
	eU = bt
	eV = bu
	eW = bv
	eX = bw
	eY = bx
	eZ = by
	e0 = bz
	e1 = bA
	e2 = bB
	e3 = bC
	e4 = eO
	e5 = bD
	e6 = bE
	e7 = bF
	e8 = eP
	e9 = bG
	fg = b1
bo:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(eZ == 9) != 0 {
		goto bp
	}
bq:
	fa = do
	bH = eQ
	bI = eR
	aS = eS
	bJ = eT
	j = eU
	k = eV
	bK = eW
	bL = eX
	bM = eY
	bN = eZ
	bO = e0
	bP = e1
	bQ = e2
	bR = e3
	bS = e4
	bT = e5
	ac = e6
	bU = e7
	bV = e8
	bW = e9
	b2 = fg
r:
	kx = m.G1
	if kx == 0 {
		goto br
	}
	dp = fa
bs:
	ky = m.G1
	if ky == 0 {
		goto bt
	}
	fb = dp
bu:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bN == 10) != 0 {
		goto bv
	}
bw:
	kG = m.G1
	if kG == 0 {
		N = ac
		goto b
	}
	fc = fb
s:
	kH = m.G1
	if kH == 0 {
		goto bx
	}
	dq = fc
by:
	kJ = m.G1
	if kJ == 0 {
		goto bz
	}
	dr = dq
bA:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(bN == 11) != 0 {
		goto bB
	}
	fd = aS
bC:
	kO = m.G1
	if kO == 0 {
		goto bD
	}
	hV = dr
bE:
	hW = hV
	hX = fd
bF:
	kT = m.G1
	if kT == 0 {
		goto bG
	}
	fe = hW
bH:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bN == 12) != 0 {
		goto bI
	}
bJ:
	N = ac
b:
	kX = m.G1
	if kX == 0 {
		goto bK
	}
bL:
	m.StepsLeft = b
	return
v:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 88
	h2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+40))
	id = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(d)+60))
	k7 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+76))
	il = *(*int32)(unsafe.Add(a, uint32(d)+80))
	im = *(*int32)(unsafe.Add(a, uint32(d)+84))
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = h3
	i = in
	W = h4
	du = h5
	fh = h6
	ay = h7
	fi = h8
	aV = h9
	dv = ia
	l = ib
	dw = ic
	n = id
	O = ie
	X = ig
	o = ih
	P = ii
	fj = ij
	p = ik
	Q = il
	R = im
	am = k7
	goto w
a:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = K
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = J
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 88
	m.StepsLeft = b
	return
x:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	S = iu
	goto y
z:
	iw = m.G0
	fk = iw - 16
	m.G0 = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+201)))
	b3 = ix
	c = fl
	g = fk
	goto A
B:
	if b3 != 0 {
		aZ = du
		cb = b3
		a0 = ay
		T = aV
		U = dv
		Y = dw
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(iA)
	iB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+78)))
	b4 = dx
	aW = iC & 1
	ad = f + 4
	ah = iB
	goto C
D:
	fm = iD
	goto E
F:
	iE = m.G1
	fn = 0
	if base.B2i32(iE == fn)|base.B2i32(S == fn) != 0 {
		goto bM
	}
	b5 = aV
bN:
	iH = m.G1
	if b5 != 0 {
		goto bO
	}
	fo = 1
bP:
	if fo == 0 {
		dV = W
		dW = b4
		dX = aW
		dY = ay
		co = b5
		dZ = ad
		d0 = l
		d1 = ah
		d2 = n
		d3 = X
		d4 = p
		ff = am
		goto i
	}
	dz = b5
	goto G
bM:
	dy = 0
	m.StepsLeft = b - 1
	iF = Fn1770(m, c, dy, ad, dy)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		q = f
		r = i
		s = W
		t = b4
		u = aW
		v = ay
		w = c
		x = aV
		y = ad
		z = l
		A = ah
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = am
		K = dy
		goto a
	}
	b5 = iF
	goto bN
bO:
	fo = iH
	goto bP
H:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = fp
	b6 = base.B2i32(fp < 2)
	goto I
J:
	if b6 != 0 {
		dB = aX
		fE = b6
		dC = ay
		dD = dz
		goto X
	}
	fq = 4
	fr = aX << (uint(fq) % 32)
	fs = fr - fq
	ft = aX + 1
	fu = fr
	goto K
M:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+az)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+78)))
	b8 = iN & 1
	goto N
O:
	if b8 != 0 {
		fy = b8
		dA = b7
		goto U
	}
	aY = aA - 2
	goto P
Q:
	m.StepsLeft = b - 1
	iQ = Fn1770(m, c, aY, ad, 0)
	a = m.M
	b = m.StepsLeft
	fw = 1
	iR = m.G1
	if iR == fw {
		q = f
		r = i
		s = W
		t = az
		u = aA
		v = aY
		w = c
		x = b7
		y = ad
		z = l
		A = ah
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = am
		K = fw
		goto a
	}
	b9 = iQ
	goto R
S:
	fx = iS
	goto T
V:
	fz = az - 16
	ca = aA - 1
	fA = base.B2i32(2 < uint32(ca))
	if 2 < uint32(ca) {
		az = fz
		aA = ca
		fv = fA
		b7 = dA
		goto L
	}
	fB = fz
	fC = ca
	fD = fA
	goto W
Y:
	if ah&1 == 0 {
		goto bQ
	}
bR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	iW = base.B2i32(fF == 0)
	if fF == 0 {
		aZ = dB
		cb = iW
		a0 = dC
		T = dD
		U = ad
		Y = ah
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fG = iX | 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fG
	fH = fG
	goto Z
bQ:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iV & -2
	goto bR
aa:
	if i != 0 {
		dE = base.B2i32(W == 0)
		goto ab
	}
	a1 = 0
	ex = W
	ey = aZ
	cJ = cb
	cK = a1
	cL = T
	cM = U
	cN = a1
	cO = Y
	cP = O
	cQ = -1
	cR = o
	cS = a1
	cT = a1
	dt = am
	cU = a1
	goto n
ac:
	if dE == 0 {
		goto bS
	}
bT:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if fJ == 0 {
		N = g
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = i0
	aB = fK
	a2 = fJ
	aT = base.I64_extend_i32_u(fK) + 1
	goto ad
bS:
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if fI != 0 {
		ao = W
		fS = aZ
		fT = fI
		a4 = a0
		bX = am
		goto ah
	}
	goto bT
ae:
	m.StepsLeft = b - 1
	i2 = Fn1603(m, cc, aT)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		q = f
		r = i
		s = cc
		t = aB
		u = a2
		v = a0
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = aT
		K = 2
		goto a
	}
	V = i2
	goto af
ag:
	if V == 0 {
		N = g
		goto b
	}
	if aB != 0 {
		goto bU
	}
bV:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+V))) = uint8(dF)
	fL = -1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(cd)+uint32(_consts[16]))))
	i5 = base.B2i32(dF <= fM)
	if dF <= fM {
		dR = i5
		dS = cd
		cl = a2
		aF = V
		a8 = T
		dT = U
		a9 = l
		ba = n
		bb = fL
		bc = p
		bZ = aT
		goto k
	}
	if cd == 91 {
		goto bW
	}
	an = cd
bX:
	ce = 1
	a3 = V
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ce+V))))
	if fN == an {
		goto bZ
	}
	fP = fN
	fQ = ce
b0:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fP)
	fR = 1
	ce = fQ + fR
	a3 = a3 + fR
	goto bY
bU:
	base.MemoryCopy(m, V, a2, aB)
	goto bV
bW:
	an = 93
	goto bX
b1:
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(i7)
	dR = an
	dS = dG
	cl = a3
	aF = V
	a8 = T
	dT = an
	a9 = l
	ba = i6
	bb = fL
	bc = p
	bZ = aT
	goto k
bZ:
	dG = ce + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(V+dG))))
	i6 = base.B2i32(an != fO)
	if an != fO {
		goto b1
	}
	fP = an
	fQ = dG
	goto b0
ai:
	i9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ja = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ai = i9
	cf = base.B2i32(ja == 0)
	goto aj
ak:
	if cf != 0 {
		fW = cf
		fX = X
		goto aw
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+201)))
	a5 = base.B2i32(jc == 0)
	goto al
am:
	fU = jd
	goto an
ao:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(S == 3) != 0 {
		goto b2
	}
b3:
	jg = m.G1
	if jg == 0 {
		N = g
		goto b
	}
	goto ap
b2:
	m.StepsLeft = b - 1
	Fn1644(m, f, 16872097, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = a5
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bX
		K = 3
		goto a
	}
	goto b3
aq:
	m.StepsLeft = b - 1
	ji = Fn2212(m, ai, i)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = a5
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bX
		K = 4
		goto a
	}
	aC = ji
	goto ar
as:
	fV = base.B2i32(0 <= aC)
	if 0 <= aC {
		a6 = ao
		f0 = fV
		a7 = aC
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	dH = fV
	goto at
au:
	m.StepsLeft = b - 1
	Fn1644(m, f, 16915491, g)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = dH
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = aC
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bX
		K = 5
		goto a
	}
	goto av
ax:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+200)))
	fY = i
	fZ = jp
	goto ay
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(a6)))
	jr = base.B2i32(dI == 0)
	if dI == 0 {
		N = g
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aD = f1
	cg = dI
	dJ = jr
	bY = base.I64_extend_i32_u(f1) + 1
	goto aB
aC:
	m.StepsLeft = b - 1
	jt = Fn1603(m, c, bY)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		q = f
		r = i
		s = a6
		t = aD
		u = cg
		v = dJ
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = a7
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bY
		K = 6
		goto a
	}
	Z = jt
	goto aD
aE:
	if Z == 0 {
		N = g
		goto b
	}
	if aD != 0 {
		goto b4
	}
b5:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+Z))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	jw = int32(*(*int8)(unsafe.Add(a, uint32(ci)+uint32(_consts[16]))))
	if jw < ch {
		goto b6
	}
	dL = ci
	dM = U
	dN = n
b7:
	f7 = 0
	dO = a7 << 4
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dP = dO + jz
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != 0 {
		cv = dP
		cw = dL
		cx = dO
		aj = Z
		bi = ch
		cy = dM
		aq = dQ
		cz = Y
		cA = dN
		cB = O
		cC = a7
		cD = o
		ej = P
		cE = f7
		ds = bY
		goto m
	}
	f8 = dP
	f9 = dL
	ga = dO
	gb = ch
	gc = dM
	gd = dQ
	ge = dN
	gf = f7
	goto aF
b4:
	base.MemoryCopy(m, Z, cg, aD)
	goto b5
b6:
	if ci == 91 {
		goto b8
	}
	aE = ci
b9:
	cj = 1
	ck = Z
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+Z))))
	if f2 == aE {
		goto cb
	}
	f4 = f2
	f5 = cj
cc:
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(f4)
	f6 = 1
	cj = f5 + f6
	ck = ck + f6
	goto ca
b8:
	aE = 93
	goto b9
cd:
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(jy)
	dL = dK
	dM = aE
	dN = jx
	goto b7
cb:
	dK = cj + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+dK))))
	jx = base.B2i32(aE != f3)
	if aE != f3 {
		goto cd
	}
	f4 = aE
	f5 = dK
	goto cc
aG:
	aG = 0
	dU = cl
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aF))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[22]))))
	gg = base.B2i32(bd != cm)
	if gg == 0 {
		goto cf
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[15]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[15]))))
	jB = base.B2i32(cn != gh)
	if cn != gh {
		d5 = jB
		d6 = aG
		cp = cn
		aa = aF
		d7 = a8
		aH = bd
		d8 = a9
		aI = cm
		d9 = ba
		be = bb
		ea = bc
		b0 = bZ
		goto l
	}
	gi = cn
cg:
	aG = aG + 1
	dU = gi
	goto ce
cf:
	if bd != 0 {
		gi = dU
		goto cg
	}
	d5 = gg
	d6 = aG
	cp = dU
	aa = aF
	d7 = a8
	aH = bd
	d8 = a9
	aI = cm
	d9 = ba
	be = bb
	ea = bc
	b0 = bZ
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = co
	jD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = jD + 1
	N = g
	goto b
aI:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if gj == 0 {
		goto ch
	}
	gk = gj
	eb = aa + 1
	gl = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = (gl + gk&223) * -1640531535
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	gp = eb + 1
	if gn != 0 {
		gk = gn
		eb = gp
		gl = gm
		goto ci
	}
	ec = gp
	ap = gm
cj:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if gr != 0 {
		goto ck
	}
	gt = c + 460
	gu = c + 464
cl:
	gv = 18703460
	ed = *(*int32)(unsafe.Add(a, uint32(gt)))
	jH = base.B2i32(ed == 0)
	if ed == 0 {
		ei = jH
		bg = ec
		cs = gv
		bh = o
		goto d
	}
	gw = ed
	gx = ec
	gy = gu
	gz = o
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	jI = base.B2i32(ap != gA)
	if ap != gA {
		gF = jI
		eg = gx
		eh = gz
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ee = jJ
	bf = aa
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ef = base.B2i32(cr != gB)
	if ef == 0 {
		goto co
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[15]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[15]))))
	jK = base.B2i32(gC != gD)
	if gC != gD {
		gF = jK
		eg = bf
		eh = ef
		goto t
	}
cp:
	gE = 1
	ee = ee + gE
	bf = bf + gE
	goto cn
ch:
	ec = cp
	ap = 0
	goto cj
ck:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jG = base.I32_rem_u_s(ap, jF)
	gs = gr + jG<<3
	gt = gs
	gu = gs + 4
	goto cl
d:
	aJ = base.B2i32(aH == aI)
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if aK == 0 {
		goto cq
	}
	ct = 0
	cu = 20
	gH = base.B2i32(aK+gq*cu != cu)
	if aK+gq*cu != cu {
		ex = gH
		ey = aK
		cJ = bg
		cK = aa
		cL = aJ
		cM = aH
		cN = ct
		cO = aI
		cP = ap
		cQ = be
		cR = bh
		cS = ct
		cT = aJ
		dt = b0
		cU = aa
		goto n
	}
	gI = gH
	gJ = aK
	gK = bg
	gL = aJ
	gM = ct
	gN = aa
	gO = ap
	gP = bh
	gQ = ct
	gR = aJ
	goto aJ
cr:
	ei = gF
	bg = eg
	cs = gv
	bh = eh
	goto d
t:
	gG = gw - 1
	if gG != 0 {
		gw = gG
		gx = eg
		gy = cq
		gz = eh
		goto cm
	}
	goto cr
co:
	if cr != 0 {
		goto cp
	}
	ei = cr
	bg = bf
	cs = cq
	bh = ef
	goto d
cq:
	cv = ei
	cw = aK
	cx = bg
	aj = aa
	bi = aJ
	cy = aH
	aq = 0
	cz = aI
	cA = cs
	cB = ap
	cC = be
	cD = bh
	ej = P
	cE = aJ
	ds = b0
	goto m
aK:
	hk = cv
	hl = cx
	hm = aq
	hn = ej
	ho = cA
	goto aQ
aL:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = gS
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = base.B2i32(uint32(bj) < 2)
	gV = jM + (bj^gU)<<4
	cF = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	if aq == 0 {
		goto e
	}
	jN = *(*int32)(unsafe.Add(a, uint32(gV)))
	el = jN
	em = aq
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en == gW {
		goto cu
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[15]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[15]))))
	if jO != jP {
		goto cv
	}
cw:
	gX = 1
	el = el + gX
	em = em + gX
	goto ct
f:
	hg = bj + 1
	if hg != gT {
		bj = hg
		goto cs
	}
	goto aM
e:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gZ == 0 {
		goto cx
	}
	g0 = gZ
	ep = aj + 1
	g1 = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = (g1 + g0&223) * -1640531535
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if g3 != 0 {
		g0 = g3
		ep = ep + 1
		g1 = g2
		goto cy
	}
	eq = g2
cz:
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	if g4 != 0 {
		goto cA
	}
	g6 = cF + 28
	g7 = cF + 32
cB:
	g8 = 18703460
	g9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g9 == 0 {
		eu = g8
		goto g
	}
	ha = g7
	hb = g9
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ha)))
	jU = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	if eq != jU {
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	er = jV
	es = aj
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if et == hc {
		goto cE
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[15]))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+uint32(_consts[15]))))
	if jW != jX {
		goto u
	}
cF:
	hd = 1
	er = er + hd
	es = es + hd
	goto cD
cv:
	if gU != bj {
		goto f
	}
	cG = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[23]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(cG+aq))))
	if eo == gY {
		goto cH
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[15]))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+uint32(_consts[15]))))
	if jQ != jR {
		goto f
	}
cI:
	cG = cG + 1
	goto cG
cu:
	if en != 0 {
		goto cw
	}
	goto e
cH:
	if eo != 0 {
		goto cI
	}
	goto e
cx:
	eq = 0
	goto cz
cA:
	jS = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	jT = base.I32_rem_u_s(eq, jS)
	g5 = g4 + jT<<3
	g6 = g5
	g7 = g5 + 4
	goto cB
g:
	hf = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if hf != 0 {
		cI = hf
		goto aN
	}
	goto f
cJ:
	eu = g8
	goto g
u:
	he = hb - 1
	if he != 0 {
		ha = cH
		hb = he
		goto cC
	}
	goto cJ
cE:
	if et != 0 {
		goto cF
	}
	eu = cH
	goto g
aO:
	ev = bi ^ 1
	ew = ev & base.B2i32(ek == 0)
	if ew != 0 {
		do = f
		eQ = i
		eR = ew
		eS = cw
		eT = ev
		eU = aj
		eV = c
		eW = bi
		eX = cy
		eY = cI
		eZ = S
		e0 = cz
		e1 = cA
		e2 = cB
		e3 = cC
		e4 = cD
		e5 = ek
		e6 = g
		e7 = cE
		e8 = Q
		e9 = R
		fg = ds
		goto bo
	}
	hh = ew
	hi = ev
	hj = 0
	goto aP
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hp = base.B2i32(cV <= 0)
	if cV <= 0 {
		fa = f
		bH = i
		bI = hp
		aS = cV
		bJ = cJ
		j = cK
		k = c
		bK = cL
		bL = cM
		bM = cN
		bN = S
		bO = cO
		bP = cU
		bQ = cP
		bR = cQ
		bS = cR
		bT = cS
		ac = g
		bU = cT
		bV = Q
		bW = R
		b2 = dt
		goto r
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hq = hp
	hr = cV
	hs = 0
	ht = jZ
	goto aS
aU:
	c2 = hu
	goto aV
aW:
	if base.B2i32(c2 == 0)&base.B2i32(ak != ag) != 0 {
		bq = ae
		br = ar
		eM = c2
		ax = cW
		bs = cX
		bt = aL
		bu = as
		bv = cY
		bw = cZ
		bx = at
		by = aM
		bz = c0
		bA = af
		bB = c1
		bC = ak
		bD = au
		bE = aN
		bF = av
		bG = ez
		b1 = aU
		goto q
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(j2)+16))
	hv = base.B2i32(c3 == 0)
	if c3 == 0 {
		bq = ae
		br = ar
		eM = hv
		ax = cW
		bs = cX
		bt = aL
		bu = as
		bv = cY
		bw = cZ
		bx = at
		by = aM
		bz = c0
		bA = af
		bB = c1
		bC = ak
		bD = au
		bE = aN
		bF = av
		bG = c3
		b1 = aU
		goto q
	}
	hw = hv
	aw = int32(1) << (uint(ag) % 32)
	hx = c3
	goto aX
aZ:
	hA = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+43)))
	c7 = base.B2i32(j4 == 1)
	aQ = hA
	goto a0
a1:
	if c7 != 0 {
		dh = c7
		di = aQ
		dj = c4
		dk = eA
		dl = c5
		dm = c6
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j6 = base.B2i32(c8 == 0)
	if c8 == 0 {
		dh = j6
		di = aQ
		dj = c4
		dk = c8
		dl = c5
		dm = c6
		goto p
	}
	hB = base.B2i32(aQ == au)
	hC = base.B2i32(ar == 0)
	hD = hB
	hE = hC
	hF = c8
	bk = hB | hC
	goto a2
a4:
	eB = hG
	goto a5
a6:
	if eB != 0 {
		eF = aR
		goto h
	}
	if av != 0 {
		goto cK
	}
cL:
	ka = base.B2i32(af == 0)
	if af == 0 {
		bm = ka
		bn = c9
		bo = da
		bp = aR
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+52)))
	kb = base.B2i32(db == 0)
	if db == 0 {
		bm = kb
		bn = c9
		bo = da
		bp = aR
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	eC = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc+eC<<2)))
	dc = kd
	dd = af
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if eD == de {
		goto cO
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[15]))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[15]))))
	if ke != kf {
		goto cP
	}
cQ:
	hH = 1
	dc = dc + hH
	dd = dd + hH
	goto cN
h:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if hI != 0 {
		goto cR
	}
	eG = ae
cS:
	hJ = *(*int32)(unsafe.Add(a, uint32(eG)+92))
	df = aw & hJ
	al = eG
	bl = hJ
	dg = eF
	goto a7
cK:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+56)))
	if j9&8 != 0 {
		eF = aR
		goto h
	}
	goto cL
cT:
	bm = kg
	bn = dc
	bo = dd
	bp = de
	goto c
cP:
	eE = eC + 1
	kg = base.B2i32(db != eE)
	if db != eE {
		eC = eE
		goto cM
	}
	goto cT
cO:
	if eD != 0 {
		goto cQ
	}
	eF = de
	goto h
cR:
	eG = hI
	goto cS
a8:
	if df != 0 {
		eI = df
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(al)+92)) = bl | aw
	hK = base.B2i32(ag != 1)
	if ag != 1 {
		eI = hK
		goto o
	}
	eH = hK
	goto a9
ba:
	m.StepsLeft = b - 1
	kj = Fn1661(m, al)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		q = ae
		r = ar
		s = eH
		t = al
		u = bl
		v = aL
		w = as
		x = ab
		y = dg
		z = at
		A = aw
		B = af
		C = bk
		D = ak
		E = ag
		F = au
		G = aN
		H = av
		I = aO
		J = aP
		L = aU
		K = 7
		goto a
	}
	hL = kj
	goto bb
bc:
	km = *(*int32)(unsafe.Add(a, uint32(al)+88))
	hM = aw | km
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = hM
	eJ = hM
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2240(m, ae, ab, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		q = ae
		r = ar
		s = eJ
		t = al
		u = bl
		v = aL
		w = as
		x = ab
		y = dg
		z = at
		A = aw
		B = af
		C = bk
		D = ak
		E = ag
		F = au
		G = aN
		H = av
		I = aO
		J = aP
		L = aU
		K = 8
		goto a
	}
	goto bf
bg:
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if eK != 0 {
		hG = bm
		c9 = bn
		da = bo
		ab = eK
		aR = bp
		goto a3
	}
	hN = eK
	goto bh
bi:
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eL != 0 {
		hy = dh
		hz = di
		c4 = dj
		eA = dk
		c5 = dl
		c6 = dm
		aP = eL
		goto aY
	}
	hO = eL
	goto bj
bk:
	ks = *(*int32)(unsafe.Add(a, uint32(as)+20))
	hP = ks
	goto bl
bm:
	hQ = aO + 16
	dn = ag + 1
	hR = base.B2i32(dn < ax)
	if dn < ax {
		ae = bq
		ar = br
		hu = hR
		cW = ax
		cX = bs
		aL = bt
		as = bu
		cY = bv
		cZ = bw
		at = bx
		aM = by
		c0 = bz
		af = bA
		c1 = bB
		ak = bC
		ag = dn
		au = bD
		aN = bE
		av = bF
		aO = hQ
		ez = bG
		aU = b1
		goto aT
	}
	eN = hR
	eO = dn
	eP = hQ
	goto bn
bp:
	m.StepsLeft = b - 1
	Fn1644(m, do, 16894262, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		q = do
		r = eQ
		s = eR
		t = eS
		u = eT
		v = eU
		w = eV
		x = eW
		y = eX
		z = eY
		A = e0
		B = e1
		C = e2
		D = e3
		E = e4
		F = e5
		G = e6
		H = e7
		I = e8
		J = e9
		L = fg
		K = 9
		goto a
	}
	goto bq
br:
	if j == 0 {
		N = ac
		goto b
	}
	dp = base.B2i32(k == 0)
	goto bs
bt:
	if dp != 0 {
		fc = dp
		goto s
	}
	kz = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(kz) <= uint32(j) {
		goto cU
	}
	kA = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(kA) <= uint32(j) {
		goto cV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(j) < uint32(kC)) {
		kD = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(j))) = kD
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = j
		N = ac
		goto b
	}
cU:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+552))
	hT = base.B2i32(hS == 0)
	if hS == 0 {
		fc = hT
		goto s
	}
	fb = hT
	goto bu
cV:
	kB = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(j))) = kB
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = j
	N = ac
	goto b
bv:
	m.StepsLeft = b - 1
	Fn1582(m, k, j)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		q = fb
		r = bH
		s = bI
		t = aS
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = ac
		H = bU
		I = bV
		J = bW
		L = b2
		K = 10
		goto a
	}
	goto bw
bx:
	kI = *(*int32)(unsafe.Add(a, _consts[17]))
	dq = base.B2i32(kI == 0)
	goto by
bz:
	if dq != 0 {
		hW = dq
		hX = aS
		goto bF
	}
	kK = *(*int32)(unsafe.Add(a, _consts[18]))
	dr = kK
	goto bA
bB:
	m.StepsLeft = b - 1
	kM = m.T0[dr].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		q = dr
		r = bH
		s = bI
		t = aS
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = ac
		H = bU
		I = bV
		J = bW
		L = b2
		K = 11
		goto a
	}
	fd = kM
	goto bC
bD:
	kP = 18703064
	kQ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = kQ - fd
	kR = 18703100
	kS = *(*int32)(unsafe.Add(a, _consts[20]))
	hU = kS - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = hU
	hV = hU
	goto bE
bG:
	kU = *(*int32)(unsafe.Add(a, _consts[21]))
	fe = kU
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[fe].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		q = fe
		r = bH
		s = bI
		t = hX
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = ac
		H = bU
		I = bV
		J = bW
		L = b2
		K = 12
		goto a
	}
	goto bJ
bK:
	m.G0 = N + 16
	goto bL
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, hf, hg, hh, hi, hj, A, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, y, cN, bs, aT, en, U, bt, cO, V, H, I int32
	var Y, eo, ep, hy, hz, hA, hB, hC, hD, hE, e, hF, hG, eq, er, hH int32
	var W, N, Z, hI, ac, bu, es, hJ, hK, et, aU, hL, hM, hN, hO, hP int32
	var bv, bw, ag, hQ, eu, hR, hS, J, hT, hU, t, hV, hW, ev, hX, cP int32
	var hY, ew, hZ, h0, cQ, h1, h2, h3, ex, h4, bx, h5, h6, ah, aa, h7 int32
	var ey, h8, h9, ia, ib, ic, aq, id, cR, ie, ig, ez, eA, eB, cS, ih int32
	var cT, ii, ij, ik, il, im, eC, in, io, C, by, ip, iq, ir, is, it int32
	var iu, iv, eD, iw, ix, bz, eE, iy, iz, eF, bA, iA, eG, iB, cU, cV int32
	var cW, iC, eH, iD, iE, eI, iF, iG, iH, iI, iJ, iK, iL, iM, eJ, iN int32
	var iO, iP, cX, iQ, bB, iR, eK, cY, cZ, c0, c1, c2, iS, iT, iU, c3 int32
	var v, aV, c4, aW, iV, eL, bC, aX, aY, iW, iX, iY, ar, iZ, eM, bD int32
	var c, i0, eN, bE, c5, i1, c6, eO, eP, eQ, aZ, bF, as, eR, eS, eT int32
	var a0, i2, i3, c7, eU, eV, eW, c8, a1, a2, c9, bG, i4, eX, eY, da int32
	var i5, i6, i7, i8, eZ, a3, db, i9, e0, e1, bH, e2, e3, e4, e5, e6 int32
	var e7, e8, dc, dd, de, bI, ja, df, dg, bJ, e9, jb, fa, fb, fc, dh int32
	var bK, bL, bM, bN, bO, bP, jc, jd, bQ, je, fd, jf, jg, fe, jh, ff int32
	var u, fg, bR, a4, di, d, ai, aj, dj, ji, jj, bS, jk, bT, jl, dk int32
	var jm, fh, jn, fi, bU, bV, a5, O, jo, a6, jp, fj, dl, bW, P, jq int32
	var a7, fk, jr, fl, fm, fn, fo, bX, dm, dn, js, jt, ju, fp, fq, fr int32
	var Q, jv, fs, jw, jx, jy, a8, ak, jz, bY, ft, fu, do, dp, jA, dq int32
	var jB, jC, jD, jE, jF, fv, jG, jH, D, bZ, jI, jJ, jK, jL, jM, jN int32
	var jO, fw, jP, jQ, b0, fx, jR, jS, fy, b1, jT, fz, jU, dr, ds, dt int32
	var jV, fA, jW, jX, fB, jY, jZ, j0, j1, j2, j3, j4, j5, fC, j6, j7 int32
	var j8, du, j9, fD, a9, ba, ka, fE, kb, fF, kc, fG, b2, E, b3, ad int32
	var kd, b4, ke, b5, fH, fI, fJ, fK, fL, fM, b6, dv, dw, kf, kg, dx int32
	var dy, ab, b7, kh, fN, fO, fP, ki, b8, dz, kj, kk, kl, bb, bc, km int32
	var dA, kn, dB, ko, dC, kp, kq, kr, ks, kt, fQ, ku, kv, F, b9, kw int32
	var kx, ky, kz, kA, kB, kC, fR, kD, kE, ca, fS, kF, kG, fT, cb, kH int32
	var fU, kI, dD, dE, dF, kJ, fV, kK, kL, fW, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, fX, kU, kV, kW, dG, kX, fY, dH, kY, dI, cc, cd, kZ, k0 int32
	var k1, dJ, k2, w, ce, at, R, au, av, K, k3, bd, k4, k5, k6, k7 int32
	var k8, aw, k9, la, lb, lc, ld, le, dK, X, fZ, f0, dL, dM, lf, lg int32
	var lh, li, lj, lk, ll, dN, lm, cf, ax, ln, f1, lo, f2, lp, lq, cg int32
	var lr, f3, dO, be, ls, lt, lu, f4, lv, f5, dP, lw, dQ, lx, ly, f6 int32
	var ch, lz, f7, f8, ci, lA, f9, ga, gb, gc, lB, lC, lD, lE, lF, lG int32
	var ay, lH, lI, lJ, gd, lK, cj, lL, ge, dR, lM, bf, lN, lO, lP, lQ int32
	var lR, bg, lS, lT, lU, lV, lW, x, gf, gg, dS, ck, lX, lY, lZ, l4 int32
	var l5, l6, l7, dT, l8, gh, ae, cl, l9, ma, az, cm, mb, dU, mc, gi int32
	var gj, gk, cn, co, md, gl, gm, me, mf, dV, mg, gn, mh, mi, mj, mk int32
	var gp, ml, gq, gr, cp, cq, dW, dX, mm, mn, mo, cr, gs, gt, dY, mp int32
	var gu, mq, mr, ms, dZ, mt, mu, gv, gw, mv, gx, gy, gz, gA, gB, mw int32
	var mx, my, mz, mA, mB, bh, mC, mD, mE, aA, mF, S, mG, gC, d0, al int32
	var mH, gD, mI, mJ, gE, gF, gG, gH, d1, d2, d3, mK, mL, mM, mN, mO int32
	var mP, gI, mQ, mR, cs, ct, mS, mT, mU, mV, mW, mX, mY, mZ, gJ, m0 int32
	var m1, gK, m2, m3, m4, m5, m6, m7, m8, m9, gL, na, nb, nc, d4, nd int32
	var gM, bi, bj, T, ne, nf, cu, gN, ng, cv, gO, cw, cx, cy, nh, gP int32
	var ni, nj, gQ, nk, gR, gS, gT, nl, d5, bk, bl, nm, gU, nn, no, gV int32
	var np, d6, aB, aC, cz, aD, aE, aF, nq, nr, ns, gW, nt, nu, aG, af int32
	var nv, gX, nw, nx, ny, bm, nz, nA, nB, bn, nC, d7, nD, nE, gY, nF int32
	var gZ, d8, nG, d9, nH, nI, nJ, nK, nL, g0, nM, nN, G, cA, nO, nP int32
	var nQ, nR, nS, nT, nU, g1, nV, nW, cB, g2, nX, nY, g3, cC, nZ, g4 int32
	var n0, ea, eb, ec, n1, g5, n2, n3, g6, n4, n5, n6, n7, n8, n9, oa int32
	var ob, g7, oc, od, oe, ed, of, ee, og, aH, aI, aJ, aK, aL, am, aM int32
	var aN, aO, oh, oi, oj, g8, cD, cE, cF, an, cG, cH, cI, cJ, ok, ol int32
	var aP, om, on, aQ, oo, f, g, h, i, j, k, l, n, o, p, q int32
	var r, op, oq, or, os, ot, ou, B, ov, ow, ox int32
	var oy, ef, g9, oz, ha, oA, ao, ap, hb, aR, hc, eg, oB, bo, eh, ei int64
	var ej, cK, ek, cL, z, oC, oD, oE, oF, oG, bp, bq, el, hd, br, he int64
	var aS, cM, oH, s int64
	var em float64
	_ = hO
	L = 0
	hf = m.G1
	if hf == 2 {
		goto E
	}
	y = l0
	cN = l1
	bs = l2
	aT = l3
	en = L
	U = L
	bt = L
	cO = L
	V = L
	H = L
	I = L
	Y = L
	eo = L
	ep = L
	ef = 0
F:
	hy = m.G1
	if hy == 2 {
		goto G
	}
	e = L
H:
	hF = m.G1
	if hF == 0 {
		goto I
	}
	W = en
	N = eo
	Z = ep
J:
	hI = m.G1
	if hI == 0 {
		goto K
	}
	bv = cN
	bw = bs
	ag = cO
	ap = ef
L:
	hQ = m.G1
	eu = 0
	if base.B2i32(hQ == eu)|base.B2i32(e == eu) != 0 {
		goto M
	}
	J = bt
N:
	hT = m.G1
	if hT == 0 {
		goto O
	}
	t = bv
P:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	cP = bw
R:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	cQ = cP
T:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	ex = cQ
V:
	h4 = m.G1
	if h4 != 0 {
		goto W
	}
	bx = base.B2i32(t == 0)
X:
	h5 = m.G1
	if h5 == 0 {
		goto Y
	}
	ah = bx
	aa = ag
	aR = ap
Z:
	h7 = m.G1
	if ah != 0 {
		goto aa
	}
	ey = 1
ab:
	if ey != 0 {
		goto ac
	}
ad:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	aq = U
af:
	id = m.G1
	if id == 0 {
		goto ag
	}
	cS = t
ah:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	bB = J
aj:
	iR = m.G1
	if bB != 0 {
		goto ak
	}
	eK = 1
al:
	if eK == 0 {
		aQ = bB
		goto d
	}
	cY = cS
	cZ = ah
	c0 = aq
	c1 = bB
	c2 = aa
	eg = aR
p:
	iS = m.G1
	if iS == 0 {
		goto am
	}
	c3 = cY
	v = cZ
	aV = c0
	c4 = c1
	aW = c2
	bo = eg
an:
	iV = m.G1
	if iV == 0 {
		goto ao
	}
	bC = c3
	aX = W
	aY = Y
ap:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	ar = c4
ar:
	iZ = m.G1
	if iZ == 0 {
		goto as
	}
	bD = bC
	c = V
at:
	i0 = m.G1
	if i0 == 0 {
		goto au
	}
	bE = bD
	c5 = aX
av:
	i1 = m.G1
	if i1 == 0 {
		goto aw
	}
	eO = bE
	eP = aV
	eQ = aY
ax:
	aZ = eO
	bF = c5
	as = eP
	eR = aW
	eS = H
	eT = I
	a0 = eQ
	eh = bo
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = m.G1
	if i2 == 0 {
		goto az
	}
	a1 = eR
	a2 = eS
	c9 = eT
	bG = a0
	cK = eh
aA:
	i4 = m.G1
	if i4|c9 == 0 {
		goto aB
	}
	da = c9
aC:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 8) != 0 {
		goto aD
	}
aE:
	i7 = m.G1
	if i7 == 0 {
		goto aF
	}
	eZ = bF
aG:
	a3 = eZ
	db = da
aH:
	i9 = m.G1
	if i9 == 0 {
		goto aI
	}
	e3 = aZ
	e4 = as
	e5 = a1
aJ:
	e6 = e3
	e7 = a3
	e8 = e4
	dc = e5
	dd = a2
	de = db
	bI = bG
	ek = cK
aK:
	ja = m.G1
	if ja == 0 {
		goto aL
	}
	fa = e6
	fb = e7
	fc = e8
aM:
	dh = fa
	bK = fb
	bL = fc
	bM = dc
	bN = dd
	bO = de
	bP = bI
	cL = ek
q:
	jc = m.G1
	if jc == 0 {
		goto aN
	}
	bQ = dh
aO:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(e == 9) != 0 {
		goto aP
	}
	fe = bQ
aQ:
	jh = m.G1
	if jh == 0 {
		goto aR
	}
	ff = bM
aS:
	u = y
	fg = fe
	bR = bK
	a4 = bL
	di = ar
	d = ff
	ai = bN
	aj = bO
	dj = bP
	z = cL
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if ji == 0 {
		goto aU
	}
	bS = fg
aV:
	jk = m.G1
	if jk == 0 {
		goto aW
	}
	bU = bS
	bV = bR
	a5 = di
	O = dj
aX:
	jo = m.G1
	if jo == 0 {
		goto aY
	}
	dl = bU
	bW = bV
	P = a4
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	bX = dl
	dm = bW
	dn = ai
a1:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 10) != 0 {
		goto a2
	}
a3:
	ju = m.G1
	if ju != 0 {
		goto a4
	}
	fp = 17926056
a5:
	fq = dm
	fr = dn
	Q = fp
a6:
	jv = m.G1
	if jv == 0 {
		goto a7
	}
	a8 = fq
	ak = fr
a8:
	jz = m.G1
	if jz|a8 == 0 {
		goto a9
	}
	do = a5
	dp = aj
ba:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 11) != 0 {
		goto bb
	}
	fD = dp
bc:
	a9 = do
	ba = fD
bd:
	ka = m.G1
	if ka == 0 {
		goto be
	}
	b2 = a8
	E = P
	b3 = ak
	ad = ba
bf:
	kd = m.G1
	if kd == 0 {
		goto bg
	}
	b6 = b2
	dv = a9
	dw = O
bh:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 12) != 0 {
		goto bi
	}
bj:
	dx = b6
	dy = dv
	ab = b3
	b7 = dw
r:
	kh = m.G1
	if kh == 0 {
		goto bk
	}
	b8 = dx
	dz = dy
bl:
	kj = m.G1
	if kj == 0 {
		goto bm
	}
	bb = b8
	bc = b7
bn:
	km = m.G1
	if km|bc == 0 {
		goto bo
	}
	dB = dz
bp:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 13) != 0 {
		goto bq
	}
	fY = dB
br:
	dH = fY
bs:
	kY = m.G1
	if kY == 0 {
		goto bt
	}
bu:
	dI = bb
	cc = dH
	cd = bc
bv:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(e == 14) != 0 {
		goto bw
	}
	dJ = dI
bx:
	k2 = m.G1
	if k2 == 0 {
		aH = u
		aI = Q
		aJ = dJ
		aK = E
		aL = cc
		am = d
		aM = ab
		aN = ad
		aO = cd
		aS = z
		goto f
	}
	w = Q
	ce = dJ
	at = E
	R = cc
	au = ab
	av = ad
	K = cd
s:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 15) != 0 {
		goto by
	}
	cj = ce
bz:
	lL = m.G1
	if lL == 0 {
		goto bA
	}
	dR = cj
bB:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(e == 16) != 0 {
		goto bC
	}
	S = au
bD:
	mG = m.G1
	if mG == 0 {
		goto bE
	}
	d0 = dR
	al = at
bF:
	mH = m.G1
	if mH == 0 {
		goto bG
	}
	d2 = d0
	d3 = av
bH:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 17) != 0 {
		goto bI
	}
	gM = d3
bJ:
	bi = w
	bj = d2
	T = gM
g:
	ne = m.G1
	if ne == 0 {
		goto bK
	}
	cw = bi
	cx = bj
	cy = al
	bp = z
bL:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 18) != 0 {
		goto bM
	}
	gQ = cx
bN:
	nk = m.G1
	if nk == 0 {
		goto bO
	}
	d5 = cw
	bk = gQ
	bl = cy
	bq = bp
bP:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(e == 19) != 0 {
		goto bQ
	}
	gV = d5
bR:
	np = m.G1
	if np == 0 {
		cD = u
		cE = bk
		cF = bl
		an = R
		cG = d
		cH = S
		cI = T
		cJ = K
		cM = bq
		goto h
	}
	d6 = gV
	aB = bk
	aC = bl
	cz = R
	aD = S
	aE = T
	aF = K
	el = bq
bS:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(e == 20) != 0 {
		goto bT
	}
	gW = u
bU:
	nt = m.G1
	if nt == 0 {
		goto bV
	}
	aG = gW
	af = d6
	br = el
bW:
	nv = m.G1
	if aG != 0 {
		goto bX
	}
	gX = 1
bY:
	if gX != 0 {
		goto bZ
	}
b0:
	ny = m.G1
	if ny != 0 {
		goto b1
	}
	bm = 0
b2:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 22) != 0 {
		goto b3
	}
	bn = d
b4:
	nC = m.G1
	if nC == 0 {
		goto b5
	}
	d8 = aG
b6:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(e == 23) != 0 {
		goto b7
	}
	ee = bm
b8:
	og = m.G1
	if og == 0 {
		aP = ee
		goto e
	}
	aH = d8
	aI = af
	aJ = aB
	aK = aC
	aL = ee
	am = bn
	aM = aD
	aN = aE
	aO = aF
	aS = br
f:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(e == 24) != 0 {
		goto b9
	}
	g8 = aL
ca:
	cD = aH
	cE = aJ
	cF = aK
	an = g8
	cG = am
	cH = aM
	cI = aN
	cJ = aO
	cM = aS
h:
	ok = m.G1
	if ok == 0 {
		goto cb
	}
cc:
	aP = an
e:
	om = m.G1
	if om == 0 {
		goto cd
	}
ce:
	aQ = aP
d:
	oo = m.G1
	if oo == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + -64
	hj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(A)))
	hl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hq = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hr = *(*int32)(unsafe.Add(a, uint32(A)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ht = *(*int32)(unsafe.Add(a, uint32(A)+40))
	oy = *(*int64)(unsafe.Add(a, uint32(A)+44))
	hu = *(*int32)(unsafe.Add(a, uint32(A)+52))
	hv = *(*int32)(unsafe.Add(a, uint32(A)+56))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	y = hk
	cN = hx
	bs = hl
	aT = hm
	en = hn
	U = ho
	bt = hq
	cO = hp
	V = hr
	H = hs
	I = ht
	Y = hu
	eo = hv
	ep = hw
	ef = oy
	goto F
a:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = r
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = Z
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - -64
	m.StepsLeft = b
	return 0
G:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	e = hE
	goto H
I:
	hG = m.G0
	eq = hG - 16
	m.G0 = eq
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	hH = *(*int32)(unsafe.Add(a, uint32(er)+36))
	W = hH
	N = er
	Z = eq
	goto J
K:
	switch W {
	case 0, 3:
		c3 = cN
		v = bs
		aV = U
		c4 = bt
		aW = cO
		bo = ef
		goto an
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	g9 = int64(1) << (uint(base.I64_extend_i32_u(bu)) % 64) & 1347440720
	es = base.B2i32(g9 == 0)
	if es == 0 {
		goto cg
	}
	hP = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if hP == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0
	bv = Z + 12
	bw = es
	ag = ac
	ap = g9
	goto L
cg:
	if bu&36 != 0 {
		goto ci
	}
	if bu&8 != 0 {
		goto cj
	}
	ha = 0
	if bu&18 == 0 {
		ao = ha
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if hJ == 0 {
		ao = ha
		goto b
	}
	hK = m.G0
	et = 16
	aU = hK - et
	m.G0 = aU
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	m.StepsLeft = b - 1
	hO = Fn1757(m, hL, aU+8, hM, hN)
	a = m.M
	b = m.StepsLeft
	oA = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	m.G0 = aU + et
	ao = oA
b:
	*(*int64)(unsafe.Add(a, uint32(aT))) = ao
	aQ = 0
	goto d
ci:
	oz = *(*int64)(unsafe.Add(a, uint32(ac)))
	ao = oz
	goto b
cj:
	em = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(em, float64(-9.223372036854775e+18)) != 0 {
		goto ck
	}
	if base.F64_gt(em, float64(9.223372036854775e+18)) != 0 {
		goto cl
	}
	ao = base.I64_trunc_sat_f64_s(em)
	goto b
ck:
	ao = int64(-9223372036854775807 - 1)
	goto b
cl:
	ao = 9223372036854775807
	goto b
ch:
	aQ = 20
	goto d
M:
	m.StepsLeft = b - 1
	hR = Fn2733(m, y, 7, bv)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = y
		g = bv
		h = bw
		i = W
		j = U
		k = bt
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = 0
		goto a
	}
	J = hR
	goto N
O:
	if J != 0 {
		aQ = J
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = hU
	goto P
Q:
	m.StepsLeft = b - 1
	hW = Fn1744(m, t, 0)
	a = m.M
	b = m.StepsLeft
	ev = 1
	hX = m.G1
	if hX == ev {
		f = y
		g = t
		h = bw
		i = W
		j = U
		k = J
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = ev
		goto a
	}
	cP = hW
	goto R
S:
	ew = 1
	m.StepsLeft = b - 1
	hZ = Fn1744(m, t, ew)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == ew {
		f = y
		g = t
		h = cP
		i = W
		j = U
		k = J
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = 2
		goto a
	}
	cQ = hZ
	goto T
U:
	m.StepsLeft = b - 1
	h2 = Fn1633(m, t)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		f = y
		g = t
		h = cQ
		i = W
		j = U
		k = J
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = 3
		goto a
	}
	ex = h2
	goto V
W:
	bx = ex
	goto X
Y:
	if bx != 0 {
		cY = t
		cZ = bx
		c0 = U
		c1 = J
		c2 = ag
		eg = ap
		goto p
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	hb = *(*int64)(unsafe.Add(a, uint32(t)+136))
	ah = base.B2i32(hb <= 0)
	aa = h6
	aR = hb
	goto Z
aa:
	ey = h7
	goto ab
ac:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 4) != 0 {
		goto cm
	}
cn:
	goto ad
cm:
	m.StepsLeft = b - 1
	Fn1641(m, aa, t)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		f = y
		g = t
		h = ah
		i = W
		j = U
		k = J
		l = aa
		n = V
		o = H
		p = I
		q = Y
		s = aR
		r = 4
		goto a
	}
	goto cn
ae:
	m.StepsLeft = b - 1
	ib = Fn1642(m, t)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		f = y
		g = t
		h = ah
		i = W
		j = U
		k = J
		l = aa
		n = V
		o = H
		p = I
		q = Y
		s = aR
		r = 5
		goto a
	}
	aq = ib
	goto af
ag:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = cR
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+151)) = uint8(ie)
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = hc
	ig = 65282
	*(*uint16)(unsafe.Add(a, uint32(t)+148)) = uint16(ig)
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = hc
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = cR
	if aq == cR {
		goto co
	}
	eB = t
cp:
	cS = eB
	goto ah
co:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+83)))
	eA = base.B2i32(ez == 0)
	if ez == 0 {
		cY = eA
		cZ = ah
		c0 = aq
		c1 = J
		c2 = aa
		eg = aR
		goto p
	}
	eB = eA
	goto cp
ai:
	cT = 0
	ii = m.G1
	if ii == 2 {
		goto cq
	}
	C = aa
	by = aq
cr:
	ip = m.G1
	if ip == 2 {
		goto cs
	}
	eD = cT
ct:
	iw = m.G1
	if iw == 0 {
		goto cu
	}
	bz = cT
	eE = cT
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	cW = by
cx:
	iC = m.G1
	eH = 0
	if base.B2i32(iC == eH)|base.B2i32(eD == eH) != 0 {
		goto cy
	}
cz:
	iE = m.G1
	if iE == 0 {
		goto cA
	}
	eI = cW
cB:
	iF = m.G1
	if iF == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iQ = m.G1
	if iQ == 1 {
		f = y
		g = cS
		h = ah
		i = W
		j = aq
		k = J
		l = aa
		n = V
		o = H
		p = I
		q = Y
		s = aR
		r = 6
		goto a
	}
	bB = cX
	goto aj
cq:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(eC)))
	io = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	C = in
	by = io
	goto cr
cD:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = C
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = cW
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 8
	cX = 0
	goto i
cs:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	eD = iv
	goto ct
cu:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(C)+83)))
	bz = ix
	eE = base.B2i32(by == 3082)
	goto cv
cw:
	if eE|bz&255 == 0 {
		eI = by
		goto cB
	}
	iz = base.B2i32(bz&255 == 0)
	if bz&255 == 0 {
		cV = iz
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)+220))
	if eF != 0 {
		cV = eF
		goto t
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(C)+320)) = bA
	*(*uint8)(unsafe.Add(a, uint32(C)+83)) = uint8(bA)
	iA = *(*int32)(unsafe.Add(a, uint32(C)+328))
	eG = iA - 1
	*(*int32)(unsafe.Add(a, uint32(C)+328)) = eG
	if eG == bA {
		goto cE
	}
	cU = bA
cF:
	*(*uint16)(unsafe.Add(a, uint32(C)+332)) = uint16(cU)
	cV = cU
t:
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = 7
	cW = cV
	goto cx
cE:
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(C)+334)))
	cU = iB
	goto cF
cy:
	m.StepsLeft = b - 1
	Fn1651(m, C, 7)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto cD
	}
	goto cz
cA:
	cX = 7
	goto i
cC:
	iG = *(*int32)(unsafe.Add(a, uint32(C)+72))
	cX = eI & iG
	goto i
ak:
	eK = iR
	goto al
am:
	iT = *(*int32)(unsafe.Add(a, uint32(y)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	oB = *(*int64)(unsafe.Add(a, uint32(iU)+40))
	*(*int64)(unsafe.Add(a, uint32(aT))) = oB
	aQ = 0
	goto d
ao:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eL
	bC = c3 | 4
	aX = Z + 8
	aY = eL
	goto ap
aq:
	m.StepsLeft = b - 1
	iX = Fn2733(m, y, bC, aX)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		f = y
		g = bC
		h = v
		i = aX
		j = aV
		k = c4
		l = aW
		n = V
		o = H
		p = I
		q = aY
		s = bo
		r = 7
		goto a
	}
	ar = iX
	goto ar
as:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bD = base.B2i32(eM == 0)
	c = eM
	goto at
au:
	if bD != 0 {
		dh = bD
		bK = aX
		bL = aV
		bM = aW
		bN = H
		bO = I
		bP = aY
		cL = bo
		goto q
	}
	eN = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	bE = base.B2i32(eN <= 0)
	c5 = eN
	goto av
aw:
	if bE != 0 {
		e6 = bE
		e7 = c5
		e8 = aV
		dc = aW
		dd = H
		de = I
		bI = aY
		ek = bo
		goto aK
	}
	c6 = 0
	eO = c6
	eP = c6
	eQ = c6
	goto ax
az:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c7 = i3 + aZ
	eU = c7 + 16
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if eV&4 == 0 {
		c8 = a0
		ej = eh
		goto u
	}
	ei = *(*int64)(unsafe.Add(a, uint32(c7)))
	if 1 < uint64(ei) {
		c8 = a0
		ej = ei
		goto u
	}
	if 30 < uint32(as) {
		goto cG
	}
	eW = int32(1) << (uint(as) % 32)
cH:
	c8 = eW | a0
	ej = ei
u:
	a1 = c7
	a2 = eU
	c9 = eV & 36864
	bG = c8
	cK = ej
	goto aA
cG:
	eW = -2147483648
	goto cH
aB:
	eX = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	eY = base.B2i32(eX == 0)
	if eX == 0 {
		a3 = bF
		db = eY
		goto aH
	}
	da = eY
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1708(m, a1)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		f = y
		g = aZ
		h = v
		i = bF
		j = as
		k = ar
		l = a1
		n = c
		o = a2
		p = da
		q = bG
		s = cK
		r = 8
		goto a
	}
	goto aE
aF:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	eZ = i8
	goto aG
aI:
	e0 = 1
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(e0)
	e1 = aZ + 40
	bH = as + e0
	e2 = base.B2i32(bH < base.I32_extend16_s(a3))
	if bH < base.I32_extend16_s(a3) {
		aZ = e1
		bF = a3
		as = bH
		eR = e2
		eS = a2
		eT = db
		a0 = bG
		eh = cK
		goto ay
	}
	e3 = e1
	e4 = bH
	e5 = e2
	goto aJ
aL:
	df = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+220))
	bJ = df & (bI ^ dg)
	e9 = base.B2i32(dg^bJ == 0)
	if dg^bJ == 0 {
		dh = e9
		bK = bJ
		bL = df
		bM = dc
		bN = dd
		bO = de
		bP = bI
		cL = ek
		goto q
	}
	jb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(jb)
	fa = e9
	fb = bJ
	fc = df
	goto aM
aN:
	jd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = jd
	goto aO
aP:
	fd = 1
	m.StepsLeft = b - 1
	jf = Fn1747(m, c, fd, bQ)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == fd {
		f = y
		g = bQ
		h = v
		i = bK
		j = bL
		k = ar
		l = bM
		n = c
		o = bN
		p = bO
		q = bP
		s = cL
		r = 9
		goto a
	}
	fe = jf
	goto aQ
aR:
	if ar != 0 {
		aP = ar
		goto e
	}
	ff = 2
	goto aS
aU:
	jj = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bS = base.B2i32(jj+1 < d)
	goto aV
aW:
	if bS != 0 {
		d6 = bS
		aB = bR
		aC = a4
		cz = di
		aD = ai
		aE = aj
		aF = dj
		el = z
		goto bS
	}
	bT = 0
	jl = *(*int32)(unsafe.Add(a, uint32(N)+24))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d+jl-2))))
	jm = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if base.B2i32(dk == bT)&base.B2i32(jm != bT) != 0 {
		cD = u
		cE = bR
		cF = a4
		an = bT
		cG = d
		cH = ai
		cI = aj
		cJ = dk
		cM = z
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(fh)+16)))
	fi = 1025
	bU = fh
	bV = base.B2i32(jn&fi != fi)
	a5 = bT
	O = dk
	goto aX
aY:
	if bV != 0 {
		w = bU
		ce = bV
		at = a4
		R = a5
		au = ai
		av = aj
		K = O
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jp = base.B2i32(a6 == 0)
	if a6 == 0 {
		w = bU
		ce = jp
		at = a6
		R = a5
		au = ai
		av = aj
		K = O
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a6)+120))
	dl = fj
	bW = base.B2i32(fj == 0)
	P = a6
	goto aZ
a0:
	if bW != 0 {
		fm = bW
		fn = ai
		goto v
	}
	a7 = d - 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(P)+144)))
	jr = base.B2i32(uint32(fk) <= uint32(a7))
	if uint32(fk) <= uint32(a7) {
		fm = jr
		fn = a7
		goto v
	}
	fl = a7 * 40
	fq = fl
	fr = a7
	Q = fl + dl
	goto a6
v:
	fo = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(fo)+64)) = 25
	bX = fo
	dm = fm
	dn = fn
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1651(m, bX, 25)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		f = u
		g = bX
		h = v
		i = dm
		j = P
		k = a5
		l = d
		n = c
		o = dn
		p = aj
		q = O
		s = z
		r = 10
		goto a
	}
	goto a3
a4:
	fp = bX
	goto a5
a7:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+16)))
	if fs&8192 != 0 {
		goto cI
	}
cJ:
	jx = *(*int32)(unsafe.Add(a, uint32(P)))
	jy = *(*int32)(unsafe.Add(a, uint32(P)+36))
	a8 = jy
	ak = jx
	goto a8
cI:
	jw = fs&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(Q)+16)) = uint16(jw)
	goto cJ
a9:
	bY = 0
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+83)))
	fu = base.B2i32(ft == bY)
	if ft == bY {
		a9 = fu
		ba = bY
		goto bd
	}
	do = fu
	dp = bY
	goto ba
bb:
	dq = 0
	jB = m.G1
	if jB == 2 {
		goto cK
	}
	D = ak
	bZ = a8
cL:
	jI = m.G1
	if jI == 2 {
		goto cM
	}
	fw = dq
cN:
	jP = m.G1
	if jP == 0 {
		goto cO
	}
	b0 = dq
	fx = dq
cP:
	jR = m.G1
	if jR == 0 {
		goto cQ
	}
	dt = bZ
cR:
	jV = m.G1
	fA = 0
	if base.B2i32(jV == fA)|base.B2i32(fw == fA) != 0 {
		goto cS
	}
cT:
	jX = m.G1
	if jX == 0 {
		goto cU
	}
	fB = dt
cV:
	jY = m.G1
	if jY == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j9 = m.G1
	if j9 == 1 {
		f = u
		g = Q
		h = v
		i = a8
		j = P
		k = do
		l = d
		n = c
		o = ak
		p = dp
		q = O
		s = z
		r = 11
		goto a
	}
	fD = du
	goto bc
cK:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 8
	jF = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(fv)))
	jH = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	D = jG
	bZ = jH
	goto cL
cX:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = D
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = dt
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 8
	du = 0
	goto j
cM:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fw = jO
	goto cN
cO:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+83)))
	b0 = jQ
	fx = base.B2i32(bZ == 3082)
	goto cP
cQ:
	if fx|b0&255 == 0 {
		fB = bZ
		goto cV
	}
	jS = base.B2i32(b0&255 == 0)
	if b0&255 == 0 {
		ds = jS
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(D)+220))
	if fy != 0 {
		ds = fy
		goto w
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+320)) = b1
	*(*uint8)(unsafe.Add(a, uint32(D)+83)) = uint8(b1)
	jT = *(*int32)(unsafe.Add(a, uint32(D)+328))
	fz = jT - 1
	*(*int32)(unsafe.Add(a, uint32(D)+328)) = fz
	if fz == b1 {
		goto cY
	}
	dr = b1
cZ:
	*(*uint16)(unsafe.Add(a, uint32(D)+332)) = uint16(dr)
	ds = dr
w:
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = 7
	dt = ds
	goto cR
cY:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(D)+334)))
	dr = jU
	goto cZ
cS:
	m.StepsLeft = b - 1
	Fn1651(m, D, 7)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto cX
	}
	goto cT
cU:
	du = 7
	goto j
cW:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)+72))
	du = fB & jZ
	goto j
be:
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = ba
	fE = *(*int32)(unsafe.Add(a, uint32(N)+64))
	kb = base.B2i32(fE == 0)
	if fE == 0 {
		aH = u
		aI = Q
		aJ = kb
		aK = P
		aL = a9
		am = d
		aM = ak
		aN = ba
		aO = O
		aS = z
		goto f
	}
	fF = O & 255
	if fF != 0 {
		aH = u
		aI = Q
		aJ = fF
		aK = P
		aL = a9
		am = d
		aM = ak
		aN = ba
		aO = O
		aS = z
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	b2 = base.B2i32(fG == 0)
	E = fG
	b3 = 17926056
	ad = d + kc
	goto bf
bg:
	if b2 != 0 {
		dx = b2
		dy = a9
		ab = b3
		b7 = O
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+120))
	ke = base.B2i32(b4 == 0)
	if b4 == 0 {
		fK = ke
		fL = O
		goto x
	}
	b5 = ad - 1
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(E)+144)))
	fI = base.B2i32(uint32(fH) <= uint32(b5))
	if uint32(fH) <= uint32(b5) {
		fK = b5
		fL = fI
		goto x
	}
	fJ = b5 * 40
	dx = b4
	dy = fJ
	ab = fJ + b4
	b7 = fI
	goto r
x:
	fM = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(fM)+64)) = 25
	b6 = fM
	dv = fK
	dw = fL
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1651(m, b6, 25)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		f = u
		g = Q
		h = v
		i = b6
		j = E
		k = dv
		l = d
		n = c
		o = b3
		p = ad
		q = dw
		s = z
		r = 12
		goto a
	}
	goto bj
bk:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+16)))
	fO = 0
	fP = base.B2i32(fN&8192 == fO)
	if fP == fO {
		goto c0
	}
c1:
	b8 = base.B2i32(E == 0)
	dz = fP
	goto bl
c0:
	ki = fN&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(ki)
	goto c1
bm:
	if b8 != 0 {
		dI = b8
		cc = dz
		cd = b7
		goto bv
	}
	kk = *(*int32)(unsafe.Add(a, uint32(E)+36))
	kl = *(*int32)(unsafe.Add(a, uint32(E)))
	bb = kl
	bc = kk
	goto bn
bo:
	dA = 0
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+83)))
	if kn == dA {
		dH = dA
		goto bs
	}
	dB = dA
	goto bp
bq:
	dC = 0
	kp = m.G1
	if kp == 2 {
		goto c2
	}
	F = bb
	b9 = bc
c3:
	kw = m.G1
	if kw == 2 {
		goto c4
	}
	fR = dC
c5:
	kD = m.G1
	if kD == 0 {
		goto c6
	}
	ca = dC
	fS = dC
c7:
	kF = m.G1
	if kF == 0 {
		goto c8
	}
	dF = b9
c9:
	kJ = m.G1
	fV = 0
	if base.B2i32(kJ == fV)|base.B2i32(fR == fV) != 0 {
		goto da
	}
db:
	kL = m.G1
	if kL == 0 {
		goto dc
	}
	fW = dF
dd:
	kM = m.G1
	if kM == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kX = m.G1
	if kX == 1 {
		f = u
		g = Q
		h = v
		i = bb
		j = E
		k = dB
		l = d
		n = c
		o = ab
		p = ad
		q = bc
		s = z
		r = 13
		goto a
	}
	fY = dG
	goto br
c2:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 8
	kt = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(fQ)))
	kv = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	F = ku
	b9 = kv
	goto c3
df:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = 0
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = F
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = dF
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 8
	dG = 0
	goto k
c4:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fR = kC
	goto c5
c6:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+83)))
	ca = kE
	fS = base.B2i32(b9 == 3082)
	goto c7
c8:
	if fS|ca&255 == 0 {
		fW = b9
		goto dd
	}
	kG = base.B2i32(ca&255 == 0)
	if ca&255 == 0 {
		dE = kG
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(F)+220))
	if fT != 0 {
		dE = fT
		goto y
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(F)+320)) = cb
	*(*uint8)(unsafe.Add(a, uint32(F)+83)) = uint8(cb)
	kH = *(*int32)(unsafe.Add(a, uint32(F)+328))
	fU = kH - 1
	*(*int32)(unsafe.Add(a, uint32(F)+328)) = fU
	if fU == cb {
		goto dg
	}
	dD = cb
dh:
	*(*uint16)(unsafe.Add(a, uint32(F)+332)) = uint16(dD)
	dE = dD
y:
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = 7
	dF = dE
	goto c9
dg:
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(F)+334)))
	dD = kI
	goto dh
da:
	m.StepsLeft = b - 1
	Fn1651(m, F, 7)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto df
	}
	goto db
dc:
	dG = 7
	goto k
de:
	kN = *(*int32)(unsafe.Add(a, uint32(F)+72))
	dG = fW & kN
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = dH
	goto bu
bw:
	m.StepsLeft = b - 1
	k0 = Fn1747(m, c, ad, ab)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		f = u
		g = Q
		h = v
		i = dI
		j = E
		k = cc
		l = d
		n = c
		o = ab
		p = ad
		q = cd
		s = z
		r = 14
		goto a
	}
	dJ = k0
	goto bx
by:
	bd = 0
	k4 = m.G1
	if k4 == 2 {
		goto di
	}
	dK = N
	X = w
	fZ = bd
	f0 = bd
	dL = bd
	dM = bd
dj:
	lf = m.G1
	if lf == 2 {
		goto dk
	}
	dN = bd
dl:
	lm = m.G1
	if lm == 0 {
		goto dm
	}
	cf = fZ
	ax = f0
dn:
	ln = m.G1
	if cf != 0 {
		goto do
	}
	f1 = 1
dp:
	if f1 == 0 {
		ci = ax
		goto l
	}
	lo = m.G1
	f2 = 0
	if base.B2i32(lo == f2)|base.B2i32(dN == f2) != 0 {
		goto dq
	}
	cg = dM
dr:
	lr = m.G1
	if lr == 0 {
		goto ds
	}
	dO = cf
	be = dL
dt:
	ls = m.G1
	if ls == 0 {
		goto du
	}
	dP = dO
dv:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(dN == 1) != 0 {
		goto dw
	}
	f6 = dP
dx:
	ch = f6
m:
	lz = m.G1
	if lz == 0 {
		goto dy
	}
	f8 = ax
dz:
	ci = f8
l:
	lA = m.G1
	if lA == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lK = m.G1
	if lK == 1 {
		f = u
		g = w
		h = v
		i = ce
		j = at
		k = R
		l = d
		n = c
		o = au
		p = av
		q = K
		s = z
		r = 15
		goto a
	}
	cj = gd
	goto bz
di:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 24
	k8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	la = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	le = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dK = k9
	X = le
	fZ = la
	f0 = lb
	dL = lc
	dM = ld
	goto dj
A:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = gc
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = gb
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 24
	gd = 0
	goto z
dk:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	dN = ll
	goto dl
dm:
	oC = int64(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	cf = base.B2i32(int64(1)<<(uint(oC)%64)&281474976776193 == 0)
	ax = 0
	goto dn
do:
	f1 = ln
	goto dp
dq:
	m.StepsLeft = b - 1
	lp = Fn1709(m, X)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f9 = cf
		ga = dL
		gb = dM
		gc = 0
		goto A
	}
	cg = lp
	goto dr
ds:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	dO = base.B2i32(f3&2 == 0)
	be = f3
	goto dt
du:
	if dO != 0 {
		goto dB
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(X)+18)))
	if lt == 1 {
		lu = *(*int32)(unsafe.Add(a, uint32(X)+12))
		ch = lu
		goto m
	}
dB:
	if be&16 != 0 {
		goto dC
	}
	f5 = be & 1
	if f5 != 0 {
		ci = ax
		goto l
	}
	dP = f5
	goto dv
dC:
	f4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if be&1024 == 0 {
		ch = f4
		goto m
	}
	lv = *(*int32)(unsafe.Add(a, uint32(X)))
	ch = f4 + lv
	goto m
dw:
	dQ = 1
	m.StepsLeft = b - 1
	lx = Fn1713(m, X, dQ)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == dQ {
		f9 = dP
		ga = be
		gb = cg
		gc = dQ
		goto A
	}
	f6 = lx
	goto dx
dy:
	if ch < 17 {
		ci = ax
		goto l
	}
	oD = *(*int64)(unsafe.Add(a, uint32(cg)))
	f7 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	oE = *(*int64)(unsafe.Add(a, uint32(f7)+56))
	oF = *(*int64)(unsafe.Add(a, uint32(cg+8)))
	oG = *(*int64)(unsafe.Add(a, uint32(f7 - -64)))
	f8 = base.B2i32(oD^oE|(oF^oG) == 0)
	goto dz
dA:
	gd = ci
	goto z
bA:
	ge = base.B2i32(cj == 0)
	if cj == 0 {
		aH = u
		aI = w
		aJ = ge
		aK = at
		aL = R
		am = d
		aM = au
		aN = av
		aO = K
		aS = z
		goto f
	}
	dR = ge
	goto bB
bC:
	bf = 0
	lN = m.G1
	if lN == 2 {
		goto dD
	}
	x = w
	gf = bf
	gg = bf
	dS = bf
	ck = bf
dE:
	lX = m.G1
	if lX == 2 {
		goto dF
	}
	dT = bf
dG:
	l8 = m.G1
	if l8 == 0 {
		goto dH
	}
	ae = gf
	cl = gg
dI:
	l9 = m.G1
	if l9 == 0 {
		goto dJ
	}
	az = cl
	cm = dS
dK:
	mb = m.G1
	if mb == 0 {
		goto dL
	}
	cn = cm
	co = ck
dM:
	md = m.G1
	gl = 0
	if base.B2i32(md == gl)|base.B2i32(dT == gl) != 0 {
		goto dN
	}
	dV = ae
dO:
	mg = m.G1
	if mg == 0 {
		goto dP
	}
	gq = dV
	gr = az
dQ:
	cp = gq
	cq = gr
	dW = cn
	dX = co
B:
	mm = m.G1
	if mm == 0 {
		goto dR
	}
	cr = cp
	gs = cq
	gt = dW
	dY = dX
dS:
	mp = m.G1
	if mp == 0 {
		goto dT
	}
dU:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(dT == 1) != 0 {
		goto dV
	}
	gv = dY
dW:
	gw = gv
dX:
	mv = m.G1
	if mv == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	mF = m.G1
	if mF == 1 {
		f = u
		g = w
		h = v
		i = dR
		j = at
		k = R
		l = d
		n = c
		o = au
		p = av
		q = K
		s = z
		r = 16
		goto a
	}
	S = aA
	goto bD
dD:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 20
	lR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bg)))
	lT = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	x = lS
	gf = lW
	gg = lT
	dS = lU
	ck = lV
	goto dE
C:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = gB
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = x
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = gA
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 20
	aA = 0
	goto c
dF:
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	dT = l7
	goto dG
dH:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	ae = gh
	cl = base.B2i32(gh&18 == 0)
	goto dI
dJ:
	if cl != 0 {
		cr = ae
		gs = cl
		gt = dS
		dY = ck
		goto dS
	}
	ma = *(*int32)(unsafe.Add(a, uint32(x)+12))
	az = ma
	cm = base.B2i32(ae&1024 == 0)
	goto dK
dL:
	if cm != 0 {
		cp = ae
		cq = az
		dW = cm
		dX = ck
		goto B
	}
	dU = 0
	mc = *(*int32)(unsafe.Add(a, uint32(x)))
	gi = mc + az
	if gi <= dU {
		goto dZ
	}
	gk = gi
d0:
	cn = gk
	co = dU
	goto dM
dZ:
	gj = 1
	if ae&16 == 0 {
		cp = ae
		cq = az
		dW = gj
		dX = dU
		goto B
	}
	gk = gj
	goto d0
dN:
	gm = 1
	m.StepsLeft = b - 1
	me = Fn1645(m, x, cn, gm)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == gm {
		gx = ae
		gy = az
		gz = cn
		gA = co
		gB = 0
		goto C
	}
	dV = me
	goto dO
dP:
	if dV != 0 {
		gw = co
		goto dX
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if gn != 0 {
		goto d1
	}
d2:
	mj = *(*int32)(unsafe.Add(a, uint32(x)))
	mk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gp = mj + mk
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = gp
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	gq = ml & -1537
	gr = gp
	goto dQ
d1:
	mh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryFill(m, mh+mi, int32(0), gn)
	goto d2
dR:
	mn = cp | 16
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(mn)
	if cq != 0 {
		mo = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aA = mo
		goto c
	}
	aA = 0
	goto c
dT:
	gu = 514
	if cr&gu != gu {
		goto d3
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if mq == 1 {
		mr = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aA = mr
		goto c
	}
d3:
	if cr&1 == 0 {
		goto dU
	}
	aA = 0
	goto c
dV:
	dZ = 1
	m.StepsLeft = b - 1
	mt = Fn1596(m, x, dZ)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == dZ {
		gx = cr
		gy = gs
		gz = gt
		gA = dY
		gB = dZ
		goto C
	}
	gv = mt
	goto dW
dY:
	aA = gw
	goto c
bE:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	d0 = base.B2i32(gC&2 == 0)
	al = gC
	goto bF
bG:
	if d0 != 0 {
		goto d4
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	mI = base.B2i32(gD != 1)
	if gD == 1 {
		mJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
		bi = w
		bj = mI
		T = mJ
		goto g
	}
d4:
	if al&16 != 0 {
		goto d5
	}
	gH = 0
	d1 = al & 1
	if d1 != 0 {
		bi = w
		bj = d1
		T = gH
		goto g
	}
	d2 = d1
	d3 = gH
	goto bH
d5:
	gE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gF = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		bi = w
		bj = gF
		T = gE
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = gG
	bj = gF
	T = gE + gG
	goto g
bI:
	mL = m.G1
	if mL == 2 {
		goto d6
	}
	cs = w
	ct = 1
d7:
	mS = m.G1
	mT = m.G1
	if mT == 2 {
		goto d8
	}
	gJ = 0
d9:
	if base.B2i32(mS == 0)|base.B2i32(gJ == 0) != 0 {
		goto ea
	}
	gK = ct
eb:
	m2 = m.G1
	if m2 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nd = m.G1
	if nd == 1 {
		f = u
		g = w
		h = v
		i = d2
		j = al
		k = R
		l = d
		n = c
		o = S
		p = d3
		q = K
		s = z
		r = 17
		goto a
	}
	gM = d4
	goto bJ
d6:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 8
	mP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	mR = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	cs = mQ
	ct = mR
	goto d7
ed:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cs
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = ct
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 8
	d4 = 0
	goto n
d8:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	gJ = mZ
	goto d9
ea:
	m.StepsLeft = b - 1
	m0 = Fn1596(m, cs, ct)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		goto ed
	}
	gK = m0
	goto eb
ec:
	if gK != 0 {
		m3 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
		d4 = m3
		goto n
	}
	d4 = 0
	goto n
bK:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if nf != 0 {
		goto ee
	}
	cv = 16
ef:
	gO = T + (cv ^ -1)
	cw = cv
	cx = cv + S + 1
	cy = gO
	bp = base.I64_extend_i32_s(gO)
	goto bL
ee:
	cu = 17
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu == T {
		goto eh
	}
	gN = cu + 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(cu+S))))
	if ng != 0 {
		cu = gN
		goto eg
	}
	cv = gN - 1
	goto ef
eh:
	aP = 20
	goto e
bM:
	gP = 1
	m.StepsLeft = b - 1
	ni = Fn1745(m, c, d, cx, bp, -1, gP)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == gP {
		f = u
		g = cw
		h = v
		i = cx
		j = cy
		k = R
		l = d
		n = c
		o = S
		p = T
		q = K
		s = bp
		r = 18
		goto a
	}
	gQ = ni
	goto bN
bO:
	gR = K & 255
	if gR != 0 {
		cD = u
		cE = gR
		cF = cy
		an = R
		cG = d
		cH = S
		cI = T
		cJ = K
		cM = bp
		goto h
	}
	gS = 16
	gT = cw - gS
	nl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d5 = gT
	bk = d + nl
	bl = S + gS
	bq = base.I64_extend_i32_s(gT)
	goto bP
bQ:
	gU = 1
	m.StepsLeft = b - 1
	nn = Fn1745(m, c, bk, bl, bq, -1, gU)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == gU {
		f = u
		g = d5
		h = v
		i = bk
		j = bl
		k = R
		l = d
		n = c
		o = S
		p = T
		q = K
		s = bq
		r = 19
		goto a
	}
	gV = nn
	goto bR
bT:
	m.StepsLeft = b - 1
	nr = Fn1633(m, c)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		f = u
		g = d6
		h = v
		i = aB
		j = aC
		k = cz
		l = d
		n = c
		o = aD
		p = aE
		q = aF
		s = el
		r = 20
		goto a
	}
	gW = nr
	goto bU
bV:
	if c != 0 {
		nu = *(*int32)(unsafe.Add(a, uint32(c)))
		hd = *(*int64)(unsafe.Add(a, uint32(c)+136))
		aG = base.B2i32(hd <= 0)
		af = nu
		br = hd
		goto bW
	}
	aP = 0
	goto e
bX:
	gX = nv
	goto bY
bZ:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(e == 21) != 0 {
		goto ei
	}
ej:
	goto b0
ei:
	m.StepsLeft = b - 1
	Fn1641(m, af, c)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		f = aG
		g = af
		h = v
		i = aB
		j = aC
		k = cz
		l = d
		n = c
		o = aD
		p = aE
		q = aF
		s = br
		r = 21
		goto a
	}
	goto ej
b1:
	bm = cz
	goto b2
b3:
	m.StepsLeft = b - 1
	nA = Fn1642(m, c)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		f = aG
		g = af
		h = v
		i = aB
		j = aC
		k = bm
		l = d
		n = c
		o = aD
		p = aE
		q = aF
		s = br
		r = 22
		goto a
	}
	bn = nA
	goto b4
b5:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d7
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(nD)
	he = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = he
	nE = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(nE)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = he
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d7
	if bn == d7 {
		goto ek
	}
	gZ = aG
el:
	d8 = gZ
	goto b6
ek:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	nF = base.B2i32(gY == 0)
	if gY == 0 {
		aP = bm
		goto e
	}
	gZ = nF
	goto el
b7:
	d9 = 0
	nH = m.G1
	if nH == 2 {
		goto em
	}
	G = af
	cA = bn
en:
	nO = m.G1
	if nO == 2 {
		goto eo
	}
	g1 = d9
ep:
	nV = m.G1
	if nV == 0 {
		goto eq
	}
	cB = d9
	g2 = d9
er:
	nX = m.G1
	if nX == 0 {
		goto es
	}
	ec = cA
et:
	n1 = m.G1
	g5 = 0
	if base.B2i32(n1 == g5)|base.B2i32(g1 == g5) != 0 {
		goto eu
	}
ev:
	n3 = m.G1
	if n3 == 0 {
		goto ew
	}
	g6 = ec
ex:
	n4 = m.G1
	if n4 == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	of = m.G1
	if of == 1 {
		f = d8
		g = af
		h = v
		i = aB
		j = aC
		k = bm
		l = bn
		n = c
		o = aD
		p = aE
		q = aF
		s = br
		r = 23
		goto a
	}
	ee = ed
	goto b8
em:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 8
	nL = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = *(*int32)(unsafe.Add(a, uint32(g0)))
	nN = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	G = nM
	cA = nN
	goto en
ez:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = G
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = ec
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	ed = 0
	goto o
eo:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	g1 = nU
	goto ep
eq:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+83)))
	cB = nW
	g2 = base.B2i32(cA == 3082)
	goto er
es:
	if g2|cB&255 == 0 {
		g6 = cA
		goto ex
	}
	nY = base.B2i32(cB&255 == 0)
	if cB&255 == 0 {
		eb = nY
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+220))
	if g3 != 0 {
		eb = g3
		goto D
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(G)+320)) = cC
	*(*uint8)(unsafe.Add(a, uint32(G)+83)) = uint8(cC)
	nZ = *(*int32)(unsafe.Add(a, uint32(G)+328))
	g4 = nZ - 1
	*(*int32)(unsafe.Add(a, uint32(G)+328)) = g4
	if g4 == cC {
		goto eA
	}
	ea = cC
eB:
	*(*uint16)(unsafe.Add(a, uint32(G)+332)) = uint16(ea)
	eb = ea
D:
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = 7
	ec = eb
	goto et
eA:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+334)))
	ea = n0
	goto eB
eu:
	m.StepsLeft = b - 1
	Fn1651(m, G, 7)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ez
	}
	goto ev
ew:
	ed = 7
	goto o
ey:
	n5 = *(*int32)(unsafe.Add(a, uint32(G)+72))
	ed = g6 & n5
	goto o
b9:
	m.StepsLeft = b - 1
	oi = Fn1747(m, c, am, aI)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		f = aH
		g = aI
		h = v
		i = aJ
		j = aK
		k = aL
		l = am
		n = c
		o = aM
		p = aN
		q = aO
		s = aS
		r = 24
		goto a
	}
	g8 = oi
	goto ca
cb:
	ol = base.B2i32(an == 0)
	if an == 0 {
		u = cD
		fg = ol
		bR = cE
		a4 = cF
		di = an
		d = cG + 1
		ai = cH
		aj = cI
		dj = cJ
		z = cM
		goto aT
	}
	goto cc
cd:
	on = *(*int32)(unsafe.Add(a, uint32(N)))
	oH = *(*int64)(unsafe.Add(a, uint32(on)+40))
	*(*int64)(unsafe.Add(a, uint32(aT))) = oH
	goto ce
cf:
	m.G0 = Z + 16
	m.StepsLeft = b
	return aQ
}
func Fn2915(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, gS, gT, gU, gV, gW, f, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, j, F, G, y, r, e, dW int32
	var dX, dY, b6, dZ, d0, bd, d1, at, d2, d3, au, hf, hg, hh, hi, hj int32
	var hk, hl, H, hm, hn, d4, b7, d5, b8, b9, d6, be, aL, ho, d7, hp int32
	var d8, hq, ca, d9, cb, ea, eb, ec, ed, ee, ef, cc, cd, eg, hr, eh int32
	var ei, ce, bf, cf, cg, ej, ek, el, em, en, bg, ch, bh, z, u, s int32
	var av, w, I, v, hs, aw, eo, ht, ep, hu, ci, cj, eq, hv, hw, er int32
	var ck, es, cl, et, cm, eu, ev, hx, J, aM, hy, hz, aN, hA, ew, hB int32
	var ex, hC, hD, bi, hE, hF, bj, hG, ey, K, hH, hI, ez, hJ, L, hK int32
	var eA, cn, aq, aO, hL, eB, eC, eD, co, eE, bk, cp, bl, N, hM, ar int32
	var bm, eF, eG, cq, cr, bn, hN, bo, eH, hO, eI, hP, hQ, eJ, cs, ct int32
	var hR, eK, eL, cu, cv, eM, hS, eN, eO, eP, cw, cx, cy, cz, hT, cA int32
	var hU, eQ, hV, eR, eS, eT, eU, hW, bp, bq, br, bs, bt, hX, hY, bu int32
	var hZ, h0, h1, cB, h2, h3, h4, h5, h6, eV, eW, cC, eX, h7, h8, bv int32
	var h9, ia, cD, eY, eZ, cE, bw, ib, bx, e0, cF, cG, e1, by, aP, ic int32
	var e2, id, e3, cH, ie, ig, e4, cI, e5, e6, e7, ih, e8, e9, fa, cJ int32
	var cK, fb, ii, fc, fd, fe, cL, cM, aQ, cN, cO, ij, ff, fg, fh, fi int32
	var fj, x, ax, ay, aR, aS, O, cP, fk, aT, cQ, bz, bA, bB, bC, az int32
	var bD, aA, bE, bF, ik, il, aU, im, fl, in, io, ip, bG, iq, ir, cR int32
	var is, bH, cS, it, cT, cU, cV, bI, iu, iv, iw, d, ix, fm, iy, iz int32
	var fn, iA, fo, iB, l, fp, iC, iD, iE, aV, aW, cW, bJ, iF, cX, cY int32
	var iG, iH, fq, fr, aB, cZ, bK, fs, iI, ft, fu, iJ, iK, iL, fv, bL int32
	var fw, fx, c0, c1, fy, iM, c2, fz, c3, P, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, fA, c4, iV, bM, fB, fC, fD, A, aC, aD, fE, c5, c6, fF int32
	var B, bN, fG, c7, c8, c9, da, db, dc, aX, dd, de, iW, fH, fI, df int32
	var aY, aZ, iX, iY, a0, iZ, fJ, i0, i1, i2, bO, i3, dg, i4, i5, i6 int32
	var i7, aE, i8, i9, dh, fK, ja, fL, c, bP, jb, di, a1, as, jc, jd int32
	var fM, fN, je, jf, jg, a2, Q, fO, dj, fP, jh, ji, fQ, jj, fR, jk int32
	var jl, fS, a3, fT, jm, n, fU, jn, jo, jp, a4, a5, dk, bQ, jq, dl int32
	var dm, jr, js, fV, fW, aF, dn, bR, fX, jt, fY, fZ, ju, jv, jw, f0 int32
	var bS, f1, f2, do, dp, f3, jx, dq, f4, dr, R, jy, jz, jA, jB, jC int32
	var jD, jE, jF, f5, ds, jG, bT, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, dt, gg, gh, du, jH, a6, o, bU, g, bV, C, bW, jI, gi, jJ int32
	var jK, dv, jL, p, jM, jN, jO, a7, a8, dw, bX, jP, dx, dy, jQ, jR int32
	var gj, gk, aG, dz, bY, gl, jS, gm, gn, jT, jU, jV, gp, bZ, gq, gr int32
	var dA, dB, gs, jW, dC, gt, dD, S, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var gu, dE, j5, gv, dF, j6, dG, gw, q, j7, aH, j8, j9, ka, a9, ba int32
	var dH, b0, kb, dI, dJ, kc, kd, gx, gy, aI, dK, b1, gz, ke, gA, gB int32
	var kf, kg, kh, gC, b2, gD, gE, dL, dM, gF, ki, dN, gG, dO, T, kj int32
	var kk, kl, km, kn, ko, kp, kq, gH, dP, kr, gI, b3, gJ, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var ks, kt, ku, kv, kw, kx, h, ky, kz, kA int32
	var kB, kC, an, bb, aJ, i, dQ, b4, bc, dR, gK, aK, dS, b5, gL, t int64
	var dT, gM, D, dU, gN, E, dV, gO, kD, gP, gQ, gR, ao, ap int64
	_, _, _ = h3, h5, ji
	k = 0
	gS = m.G1
	if gS == 2 {
		goto q
	}
	j = l0
	an = l1
	F = l2
	G = l3
	y = l4
	r = l5
	e = l6
	dW = k
	dX = k
	dY = k
	b6 = k
	dZ = k
	d0 = k
	bd = k
	d1 = k
	at = k
	d2 = k
	d3 = k
	au = k
	bb = 0
r:
	hf = m.G1
	if hf == 2 {
		goto s
	}
	H = k
t:
	hm = m.G1
	if hm == 0 {
		goto u
	}
	bg = dW
	ch = dX
	bh = dY
	z = b6
	u = dZ
	s = d0
	av = bd
	w = d1
	I = d2
	v = d3
v:
	hs = m.G1
	if hs == 0 {
		goto w
	}
	J = bg
	aM = ch
x:
	hy = m.G1
	if hy == 0 {
		goto y
	}
	aN = bh
z:
	hA = m.G1
	if aN != 0 {
		goto A
	}
	ew = 1
B:
	if ew == 0 {
		bj = aN
		goto e
	}
	hB = m.G1
	ex = 0
	if base.B2i32(hB == ex)|base.B2i32(H == ex) != 0 {
		goto C
	}
	bi = aN
D:
	hE = m.G1
	if hE == 0 {
		goto E
	}
	bj = bi
e:
	hG = m.G1
	if hG == 0 {
		goto F
	}
	K = aM
	aJ = bb
G:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(H == 1) != 0 {
		goto H
	}
	L = av
I:
	hK = m.G1
	if hK == 0 {
		goto J
	}
	cn = bj
	aq = at
	aO = au
K:
	hL = m.G1
	if hL == 0 {
		goto L
	}
	bp = J
	bq = K
	br = cn
	bs = z
	bt = u
M:
	hX = m.G1
	if hX == 0 {
		goto N
	}
	bu = br
O:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(H == 2) != 0 {
		goto P
	}
	cB = bq
Q:
	h2 = m.G1
	if h2 == 0 {
		goto R
	}
	eW = bu
S:
	cC = cB
	eX = eW
T:
	h7 = m.G1
	if h7 == 0 {
		goto U
	}
	bv = eX
V:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(H == 3) != 0 {
		goto W
	}
X:
	cD = bp
	eY = cC
	eZ = bv
	cE = bs
	bw = bt
Y:
	ib = m.G1
	if ib == 0 {
		goto Z
	}
	ff = cD
	fg = eY
	fh = eZ
	fi = cE
	fj = bw
aa:
	x = j
	i = an
	ax = F
	ay = G
	aR = y
	aS = r
	O = e
	cP = ff
	fk = fg
	aT = fh
	cQ = fi
	bz = fj
	bA = s
	bB = H
	bC = L
	az = w
	bD = aq
	aA = I
	bE = v
	bF = aO
	dQ = aJ
ab:
	ik = m.G1
	if ik == 0 {
		goto ac
	}
	aU = fk
ad:
	im = m.G1
	if aU != 0 {
		goto ae
	}
	fl = 1
af:
	if fl == 0 {
		cR = aU
		goto f
	}
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bB == 4) != 0 {
		goto ag
	}
	bG = aU
ah:
	iq = m.G1
	if iq == 0 {
		goto ai
	}
	cR = bG
f:
	is = m.G1
	if is == 0 {
		goto aj
	}
	cU = cP
	cV = cR
	bI = cQ
	b4 = dQ
ak:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(bB == 5) != 0 {
		goto al
	}
	d = cU
am:
	ix = m.G1
	if ix == 0 {
		goto an
	}
	A = x
	aK = i
	aC = ax
	aD = ay
	fE = aR
	c5 = aS
	c6 = O
	fF = d
	B = cV
	bN = aT
	fG = bI
	c7 = bz
	c8 = bA
	c9 = bB
	da = bC
	db = az
	dc = bD
	aX = aA
	dd = bE
	de = bF
	dS = b4
ao:
	iW = m.G1
	if iW == 0 {
		goto ap
	}
	df = fE
	aY = fF
	aZ = fG
aq:
	iX = m.G1
	if iX == 0 {
		goto ar
	}
	a0 = df
as:
	iZ = m.G1
	if a0 != 0 {
		goto at
	}
	fJ = 1
au:
	if fJ == 0 {
		dg = a0
		goto g
	}
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c9 == 6) != 0 {
		goto av
	}
	bO = a0
aw:
	i3 = m.G1
	if i3 == 0 {
		goto ax
	}
	dg = bO
g:
	i4 = m.G1
	if i4 != 0 {
		goto ay
	}
	b5 = base.I64_extend_i32_s(aY) << 1
az:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(c9 == 7) != 0 {
		goto aA
	}
	aE = aY
aB:
	i8 = m.G1
	if i8 == 0 {
		goto aC
	}
	fL = aZ
aD:
	c = aE
	bP = fL
aE:
	jb = m.G1
	if jb != 0 {
		goto aF
	}
	di = 0 - bP
	gL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if gL == aK {
		a6 = A
		o = aC
		bU = aD
		g = c
		bV = di
		C = bP
		bW = aX
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 == 0 {
		goto aG
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(A)))
	if jc == 1 {
		goto aH
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	a2 = as + (a1 ^ -1)
	Q = jg + a2<<1
	if Q <= 127 {
		goto aI
	}
	if 16384 <= uint32(Q) {
		goto aJ
	}
	if a2 != 0 {
		goto aK
	}
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = c + jj
	jk = Q & 127
	*(*uint8)(unsafe.Add(a, uint32(fR)+1)) = uint8(jk)
	jl = int32(uint32(Q)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(jl)
	fS = 2
aM:
	a3 = as + fS - 1
b:
	fT = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
aG:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = c + jm
	t = aK - gL
	if uint64(t) <= 127 {
		goto aN
	}
	if uint64(t) <= 16383 {
		goto aO
	}
	if uint64(t) <= 72057594037927935 {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(t)
	dr = base.I32_wrap_i64(t)
	R = 128
	jy = int32(uint32(dr)>>8) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(jy)
	jz = int32(uint32(dr)>>15) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(jz)
	jA = int32(uint32(dr)>>22) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(jA)
	jB = base.I32_wrap_i64(int64(uint64(t)>>29)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(jB)
	jC = base.I32_wrap_i64(int64(uint64(t)>>36)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(jC)
	jD = base.I32_wrap_i64(int64(uint64(t)>>43)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(jD)
	jE = base.I32_wrap_i64(int64(uint64(t)>>50)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(jE)
	jF = base.I32_wrap_i64(int64(uint64(t)>>57)) | R
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(jF)
	f5 = 9
aQ:
	ds = f5
h:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aK
	jG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = ds + jG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f7 == 1 {
		a6 = A
		o = aC
		bU = aD
		g = c
		bV = di
		C = bT
		bW = f6
		goto c
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f8
	if f7 != 0 {
		goto aR
	}
	f9 = f8
aS:
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(f9)
	ga = di
	gb = f6
	gc = bT + 1
aT:
	gd = A
	ge = aC
	gf = aD
	dt = c
	gg = ga
	gh = gb
	du = gc
aU:
	jH = m.G1
	if jH == 0 {
		goto aV
	}
aW:
	a6 = gd
	o = ge
	bU = gf
	g = dt
	bV = gg
	C = du
	bW = gh
c:
	jI = m.G1
	if jI == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 88
	gW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(f)))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	kB = *(*int64)(unsafe.Add(a, uint32(f)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ha = *(*int32)(unsafe.Add(a, uint32(f)+68))
	hb = *(*int32)(unsafe.Add(a, uint32(f)+72))
	hc = *(*int32)(unsafe.Add(a, uint32(f)+76))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+80))
	he = *(*int32)(unsafe.Add(a, uint32(f)+84))
	kC = *(*int64)(unsafe.Add(a, uint32(f)+4))
	j = gX
	an = kC
	F = gY
	G = gZ
	y = g0
	r = g1
	e = g2
	dW = g3
	dX = g4
	dY = g6
	b6 = g5
	dZ = g7
	d0 = g8
	bd = g9
	d1 = ha
	at = hb
	d2 = hc
	d3 = hd
	au = he
	bb = kB
	goto r
a:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = am
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = al
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 88
	m.StepsLeft = b
	return 0
s:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	H = hl
	goto t
u:
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e <= 0 {
		goto aY
	}
	b7 = e & 3
	d5 = 13
	if 4 <= uint32(e) {
		goto aZ
	}
	ed = d5
	ee = e
	ef = bd
a0:
	cc = r + ee - 1
	cd = ed
	eg = b7
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eh = cd ^ (hr ^ cd<<3)
	ei = 1
	ce = eg - ei
	if ce != 0 {
		cc = cc - ei
		cd = eh
		eg = ce
		goto a1
	}
	bf = eh
	cf = ce
	cg = ef
i:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(j)+20))
	el = y & 255
	em = base.I32_rem_u_s(bf^(el^bf<<3), d4)
	en = *(*int32)(unsafe.Add(a, uint32(ek+em<<2)))
	bg = base.B2i32(en == ej)
	ch = en
	bh = em
	z = cf
	u = d4
	s = ek
	av = cg
	w = e + 1
	I = base.B2i32(hn != ej)
	v = el
	goto v
aY:
	bf = 13
	cf = b6
	cg = bd
	goto i
aZ:
	b8 = d5
	b9 = e
	d6 = e & 2147483644
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = b9 + (r - 4)
	aL = 3
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(be+aL))))
	d7 = ho ^ b8<<(uint(aL)%32) ^ b8
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(be+2))))
	d8 = hp ^ d7<<(uint(aL)%32) ^ d7
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	d9 = ca ^ d8<<(uint(aL)%32) ^ d8
	cb = hq ^ d9<<(uint(aL)%32) ^ d9
	ea = 4
	eb = b9 - ea
	ec = d6 - ea
	if ec != 0 {
		b8 = cb
		b9 = eb
		d6 = ec
		goto a2
	}
	if b7 == 0 {
		bf = cb
		cf = b7
		cg = ca
		goto i
	}
	ed = cb
	ee = eb
	ef = ca
	goto a0
w:
	if bg == 0 {
		goto a3
	}
	ev = bg
a4:
	hx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = ev
	aM = base.B2i32(hx<<1 < u)
	goto x
a3:
	aw = ch
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+40)))
	ht = base.B2i32(v != eo)
	if v != eo {
		cm = ht
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	hu = base.B2i32(w != ep)
	if w != ep {
		cm = hu
		goto j
	}
	if e != 0 {
		goto a6
	}
a7:
	cl = 0
a8:
	et = base.B2i32(cl == 0)
	if cl == 0 {
		A = j
		aK = an
		aC = F
		aD = G
		fE = y
		c5 = r
		c6 = e
		fF = et
		B = aw
		bN = bh
		fG = z
		c7 = u
		c8 = s
		c9 = H
		da = av
		db = w
		dc = at
		aX = I
		dd = v
		de = au
		dS = bb
		goto ao
	}
	cm = et
j:
	eu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eu != 0 {
		aw = eu
		goto a5
	}
	ev = cm
	goto a4
a6:
	ci = aw + 41
	cj = r
	eq = e
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	er = hv - hw
	if er != 0 {
		cl = er
		goto a8
	}
	ck = 1
	es = eq - ck
	if es != 0 {
		ci = ci + ck
		cj = cj + ck
		eq = es
		goto a9
	}
	goto a7
y:
	if aM != 0 {
		x = j
		i = an
		ax = F
		ay = G
		aR = y
		aS = r
		O = e
		cP = J
		fk = aM
		aT = bh
		cQ = z
		bz = u
		bA = s
		bB = H
		bC = av
		az = w
		bD = at
		aA = I
		bE = v
		bF = au
		dQ = bb
		goto ab
	}
	hz = *(*int32)(unsafe.Add(a, _consts[24]))
	aN = hz
	goto z
A:
	ew = hA
	goto B
C:
	m.StepsLeft = b - 1
	hC = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = J
		ab = aM
		ac = aN
		ad = z
		ae = u
		af = s
		ag = av
		ah = w
		ai = at
		aj = I
		ak = v
		al = au
		ap = bb
		am = 0
		goto a
	}
	bi = hC
	goto D
E:
	hF = base.B2i32(bi == 0)
	if bi == 0 {
		bj = hF
		goto e
	}
	m.StepsLeft = b
	return 7
F:
	ey = u << 3
	K = ey
	aJ = base.I64_extend_i32_u(ey)
	goto G
H:
	m.StepsLeft = b - 1
	hI = Fn1588(m, aJ)
	a = m.M
	b = m.StepsLeft
	ez = 1
	hJ = m.G1
	if hJ == ez {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = J
		ab = K
		ac = bj
		ad = z
		ae = u
		af = s
		ag = av
		ah = w
		ai = at
		aj = I
		ak = v
		al = au
		ap = aJ
		am = ez
		goto a
	}
	L = hI
	goto I
J:
	if L == 0 {
		goto ba
	}
	if K != 0 {
		goto bb
	}
bc:
	eA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = base.B2i32(eA <= 0)
	aq = u << 1
	aO = eA
	goto K
ba:
	m.StepsLeft = b
	return 7
bb:
	base.MemoryFill(m, L, int32(0), K)
	goto bc
L:
	if cn == 0 {
		goto bd
	}
	hV = base.B2i32(s == 0)
	if s == 0 {
		cD = J
		eY = K
		eZ = hV
		cE = z
		bw = u
		goto Y
	}
	eR = J
	eS = K
	eT = z
	eU = u
be:
	hW = *(*int32)(unsafe.Add(a, _consts[17]))
	bp = eR
	bq = eS
	br = base.B2i32(hW == 0)
	bs = eT
	bt = eU
	goto M
bd:
	eB = J
	eC = K
	eD = z
	co = k
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = s + co<<2
	bk = eB
	cp = eC
	bl = eD
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(eE)))
	if N != 0 {
		goto bh
	}
	eQ = co + 1
	if aO != eQ {
		eB = bk
		eC = cp
		eD = bl
		co = eQ
		goto bf
	}
	eR = bk
	eS = cp
	eT = bl
	eU = N
	goto be
bh:
	hM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = hM
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ar <= 0 {
		goto bi
	}
	bm = ar & 3
	eF = 13
	if 4 <= uint32(ar) {
		goto bj
	}
	eK = eF
	eL = ar
bk:
	cu = eL + N + 39
	cv = eK
	eM = bm
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eN = cv ^ (hS ^ cv<<3)
	eO = 1
	eP = cu - eO
	cw = eM - eO
	if cw != 0 {
		cu = eP
		cv = eN
		eM = cw
		goto bl
	}
	cx = eP
	cy = eN
	cz = cw
k:
	hT = base.I32_rem_u_s(cy, aq)
	cA = L + hT<<2
	hU = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = hU
	*(*int32)(unsafe.Add(a, uint32(cA))) = N
	bk = cx
	cp = cA
	bl = cz
	goto bg
bi:
	cx = bk
	cy = 13
	cz = bl
	goto k
bj:
	eG = 0
	cq = eF
	cr = eG
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = cr + (ar + N)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bn+39))))
	bo = 3
	eH = hN ^ cq<<(uint(bo)%32) ^ cq
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bn+38))))
	eI = hO ^ eH<<(uint(bo)%32) ^ eH
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bn+36))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bn+37))))
	eJ = hQ ^ eI<<(uint(bo)%32) ^ eI
	cs = hP ^ eJ<<(uint(bo)%32) ^ eJ
	ct = cr - 4
	if eG-ar&2147483644 != ct {
		cq = cs
		cr = ct
		goto bm
	}
	hR = base.B2i32(bm == 0)
	if bm == 0 {
		cx = hR
		cy = cs
		cz = bm
		goto k
	}
	eK = cs
	eL = ar + ct
	goto bk
N:
	if br != 0 {
		cC = bq
		eX = br
		goto T
	}
	hY = *(*int32)(unsafe.Add(a, _consts[18]))
	bu = hY
	goto O
P:
	m.StepsLeft = b - 1
	h0 = m.T0[bu].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = bp
		ab = bq
		ac = bu
		ad = bs
		ae = bt
		af = s
		ag = L
		ah = w
		ai = aq
		aj = I
		ak = v
		al = aO
		ap = aJ
		am = 2
		goto a
	}
	cB = h0
	goto Q
R:
	h3 = 18703064
	h4 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = h4 - cB
	h5 = 18703100
	h6 = *(*int32)(unsafe.Add(a, _consts[20]))
	eV = h6 - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = eV
	eW = eV
	goto S
U:
	h8 = *(*int32)(unsafe.Add(a, _consts[21]))
	bv = h8
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = bp
		ab = cC
		ac = bv
		ad = bs
		ae = bt
		af = s
		ag = L
		ah = w
		ai = aq
		aj = I
		ak = v
		al = aO
		ap = aJ
		am = 3
		goto a
	}
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	if e <= 0 {
		goto bn
	}
	bx = e & 3
	e0 = 13
	if 4 <= uint32(e) {
		goto bo
	}
	e8 = e0
	e9 = e
	fa = bw
bp:
	cJ = r + e9 - 1
	cK = e8
	fb = bx
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	fc = cK ^ (ii ^ cK<<3)
	fd = 1
	fe = cJ - fd
	cL = fb - fd
	if cL != 0 {
		cJ = fe
		cK = fc
		fb = cL
		goto bq
	}
	cM = fe
	aQ = fc
	cN = cL
	cO = fa
l:
	ij = base.I32_rem_u_s(aQ^(v^aQ<<3), aq)
	ff = cM
	fg = aQ
	fh = ij
	fi = cN
	fj = cO
	goto aa
bn:
	cM = cD
	aQ = 13
	cN = cE
	cO = bw
	goto l
bo:
	cF = e0
	cG = e
	e1 = e & 2147483644
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = cG + (r - 4)
	aP = 3
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(by+aP))))
	e2 = ic ^ cF<<(uint(aP)%32) ^ cF
	id = int32(*(*uint8)(unsafe.Add(a, uint32(by+2))))
	e3 = id ^ e2<<(uint(aP)%32) ^ e2
	cH = e3 << (uint(aP) % 32)
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	e4 = ig ^ cH ^ e3
	cI = ie ^ e4<<(uint(aP)%32) ^ e4
	e5 = 4
	e6 = cG - e5
	e7 = e1 - e5
	if e7 != 0 {
		cF = cI
		cG = e6
		e1 = e7
		goto br
	}
	ih = base.B2i32(bx == 0)
	if bx == 0 {
		cM = ih
		aQ = cI
		cN = bx
		cO = cH
		goto l
	}
	e8 = cI
	e9 = e6
	fa = cH
	goto bp
ac:
	il = *(*int32)(unsafe.Add(a, _consts[24]))
	aU = il
	goto ad
ae:
	fl = im
	goto af
ag:
	m.StepsLeft = b - 1
	io = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		U = x
		ao = i
		V = ax
		W = ay
		X = aR
		Y = aS
		Z = O
		aa = cP
		ab = aU
		ac = aT
		ad = cQ
		ae = bz
		af = bA
		ag = bC
		ah = az
		ai = bD
		aj = aA
		ak = bE
		al = bF
		ap = dQ
		am = 4
		goto a
	}
	bG = io
	goto ah
ai:
	ir = base.B2i32(bG == 0)
	if bG == 0 {
		cR = ir
		goto f
	}
	m.StepsLeft = b
	return 7
aj:
	bH = O + 106
	cS = 128
	it = base.B2i32(uint32(cS) < uint32(bH))
	if uint32(cS) < uint32(bH) {
		goto bs
	}
	cT = cS
bt:
	cU = it
	cV = bH
	bI = cT
	b4 = base.I64_extend_i32_u(cT)
	goto ak
bs:
	cT = bH
	goto bt
al:
	m.StepsLeft = b - 1
	iv = Fn1588(m, b4)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		U = x
		ao = i
		V = ax
		W = ay
		X = aR
		Y = aS
		Z = O
		aa = cU
		ab = cV
		ac = aT
		ad = bI
		ae = bz
		af = bA
		ag = bC
		ah = az
		ai = bD
		aj = aA
		ak = bE
		al = bF
		ap = b4
		am = 5
		goto a
	}
	d = iv
	goto am
an:
	if d == 0 {
		goto bu
	}
	fm = O + 41
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI
	if O != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(az+(d+40)))) = uint8(iy)
	iz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fn = iz + aT<<2
	iA = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = iA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fm
	fo = 1
	iB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = iB + fo
	*(*int32)(unsafe.Add(a, uint32(fn))) = d
	l = d + fm
	if uint64(i) <= 127 {
		goto bx
	}
	if uint64(i) <= 16383 {
		goto by
	}
	if uint64(i) <= 72057594037927935 {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(i)
	c3 = base.I32_wrap_i64(i)
	P = 128
	iN = int32(uint32(c3)>>8) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(iN)
	iO = int32(uint32(c3)>>15) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(iO)
	iP = int32(uint32(c3)>>22) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(iP)
	iQ = base.I32_wrap_i64(int64(uint64(i)>>29)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(iQ)
	iR = base.I32_wrap_i64(int64(uint64(i)>>36)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(iR)
	iS = base.I32_wrap_i64(int64(uint64(i)>>43)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(iS)
	iT = base.I32_wrap_i64(int64(uint64(i)>>50)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(iT)
	iU = base.I32_wrap_i64(int64(uint64(i)>>57)) | P
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iU)
	fA = 9
bA:
	c4 = fA
m:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	iV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = c4 + iV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bM
	fB = 0
	fC = *(*int32)(unsafe.Add(a, uint32(x)))
	if fC == 1 {
		a6 = x
		o = ax
		bU = ay
		g = d
		bV = fB
		C = bM
		bW = aA
		goto c
	}
	if fC != 0 {
		goto bB
	}
	fD = 0
bC:
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(fD)
	gd = x
	ge = ax
	gf = ay
	dt = d
	gg = fB
	gh = aA
	du = bM + 1
	goto aU
bu:
	m.StepsLeft = b
	return 7
bv:
	base.MemoryCopy(m, d+41, aS, O)
	goto bw
bx:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(i)
	c4 = fo
	goto m
by:
	fp = base.I32_wrap_i64(i)
	iC = fp & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(iC)
	iD = int32(uint32(fp)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iD)
	c4 = 2
	goto m
bz:
	iE = m.G0
	aV = iE - 16
	dR = i
	aW = 1
	cW = aV + 3
	bJ = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = base.I32_wrap_i64(dR) | 128
	*(*uint8)(unsafe.Add(a, uint32(bJ+(aV+6)))) = uint8(iF)
	cX = 1
	cY = bJ + cX
	gK = int64(uint64(dR) >> 7)
	if gK != 0 {
		dR = gK
		aW = aW + cX
		cW = cW + cX
		bJ = cY
		goto bD
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+6)))
	iH = iG & 127
	*(*uint8)(unsafe.Add(a, uint32(aV)+6)) = uint8(iH)
	fq = aW & 3
	fr = 0
	if 4 <= uint32(aW) {
		goto bE
	}
	fw = bJ
	fx = fr
bF:
	c0 = l + fx
	c1 = aV + 6 + fw
	fy = fq
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(iM)
	c2 = 1
	fz = fy - c2
	if fz != 0 {
		c0 = c0 + c2
		c1 = c1 - c2
		fy = fz
		goto bG
	}
bH:
	fA = cY
	goto bA
bE:
	aB = cW
	cZ = fr
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = l + cZ
	fs = 3
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aB+fs))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(iI)
	ft = 1
	fu = 2
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB+fu))))
	*(*uint8)(unsafe.Add(a, uint32(bK+ft))) = uint8(iJ)
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ft))))
	*(*uint8)(unsafe.Add(a, uint32(bK+fu))) = uint8(iK)
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(bK+fs))) = uint8(iL)
	fv = 4
	bL = cZ + fv
	if aW&-4 != bL {
		aB = aB - fv
		cZ = bL
		goto bI
	}
	if fq == 0 {
		goto bH
	}
	fw = bL ^ -1 + cY
	fx = bL
	goto bF
bB:
	fD = -1
	goto bC
ap:
	fH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	df = base.B2i32(fH-fI <= 22)
	aY = fH
	aZ = fI
	goto aq
ar:
	if df != 0 {
		iY = *(*int32)(unsafe.Add(a, _consts[24]))
		a0 = iY
		goto as
	}
	c = B
	bP = aZ
	goto aE
at:
	fJ = iZ
	goto au
av:
	m.StepsLeft = b - 1
	i1 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		U = A
		ao = aK
		V = aC
		W = aD
		X = a0
		Y = c5
		Z = c6
		aa = aY
		ab = B
		ac = bN
		ad = aZ
		ae = c7
		af = c8
		ag = da
		ah = db
		ai = dc
		aj = aX
		ak = dd
		al = de
		ap = dS
		am = 6
		goto a
	}
	bO = i1
	goto aw
ax:
	if bO == 0 {
		dg = bO
		goto g
	}
	m.StepsLeft = b
	return 7
ay:
	b5 = dS
	goto az
aA:
	m.StepsLeft = b - 1
	i6 = Fn1591(m, B, b5)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		U = A
		ao = aK
		V = aC
		W = aD
		X = dg
		Y = c5
		Z = c6
		aa = aY
		ab = B
		ac = bN
		ad = aZ
		ae = c7
		af = c8
		ag = da
		ah = db
		ai = dc
		aj = aX
		ak = dd
		al = de
		ap = b5
		am = 7
		goto a
	}
	aE = i6
	goto aB
aC:
	if aE == 0 {
		goto bJ
	}
	*(*uint32)(unsafe.Add(a, uint32(aE)+8)) = uint32(b5)
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dh = i9 + bN<<2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if fK != B {
		dh = fK
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = aE
	ja = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	fL = ja
	goto aD
bJ:
	m.StepsLeft = b
	return 7
aF:
	ga = B
	gb = aX
	gc = bP
	goto aT
aH:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if jd == 0 {
		a3 = as
		goto b
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(as+c))) = uint8(fM)
	fN = as + 1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if je != fM {
		jf = 0
		*(*uint8)(unsafe.Add(a, uint32(fN+c))) = uint8(jf)
		a3 = as + 2
		goto b
	}
	a3 = fN
	goto b
aI:
	*(*uint8)(unsafe.Add(a, uint32(a1+c))) = uint8(Q)
	a3 = as
	goto b
aJ:
	if uint32(Q) < 268435456 {
		goto bL
	}
	fO = 5
bM:
	if uint32(Q) < 2097152 {
		goto bN
	}
	dj = fO
bO:
	if a2 != 0 {
		goto bP
	}
bQ:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ji = Fn1999(m, c+jh, base.I64_extend_i32_u(Q))
	a = m.M
	b = m.StepsLeft
	fS = dj
	goto aM
bL:
	fO = 4
	goto bM
bN:
	dj = 3
	goto bO
bP:
	fP = a1 + c
	base.MemoryCopy(m, fP+dj, fP+1, a2)
	goto bQ
aK:
	fQ = a1 + c
	base.MemoryCopy(m, fQ+2, fQ+1, a2)
	goto aL
aN:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(t)
	ds = 1
	goto h
aO:
	fU = base.I32_wrap_i64(t)
	jn = fU & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(jn)
	jo = int32(uint32(fU)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(jo)
	ds = 2
	goto h
aP:
	jp = m.G0
	a4 = jp - 16
	dT = t
	a5 = 1
	dk = a4 + 3
	bQ = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = base.I32_wrap_i64(dT) | 128
	*(*uint8)(unsafe.Add(a, uint32(bQ+(a4+6)))) = uint8(jq)
	dl = 1
	dm = bQ + dl
	gM = int64(uint64(dT) >> 7)
	if gM != 0 {
		dT = gM
		a5 = a5 + dl
		dk = dk + dl
		bQ = dm
		goto bR
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+6)))
	js = jr & 127
	*(*uint8)(unsafe.Add(a, uint32(a4)+6)) = uint8(js)
	fV = a5 & 3
	fW = 0
	if 4 <= uint32(a5) {
		goto bS
	}
	f1 = bQ
	f2 = fW
bT:
	do = n + f2
	dp = a4 + 6 + f1
	f3 = fV
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(jx)
	dq = 1
	f4 = f3 - dq
	if f4 != 0 {
		do = do + dq
		dp = dp - dq
		f3 = f4
		goto bU
	}
bV:
	f5 = dm
	goto aQ
bS:
	aF = dk
	dn = fW
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = n + dn
	fX = 3
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fX))))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(jt)
	fY = 1
	fZ = 2
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fZ))))
	*(*uint8)(unsafe.Add(a, uint32(bR+fY))) = uint8(ju)
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fY))))
	*(*uint8)(unsafe.Add(a, uint32(bR+fZ))) = uint8(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(bR+fX))) = uint8(jw)
	f0 = 4
	bS = dn + f0
	if a5&-4 != bS {
		aF = aF - f0
		dn = bS
		goto bW
	}
	if fV == 0 {
		goto bV
	}
	f1 = bS ^ -1 + dm
	f2 = bS
	goto bT
aR:
	f9 = -1
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = du
	goto aW
aX:
	if 0 <= o {
		goto bX
	}
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(j6)
	b3 = C
d:
	gJ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kD = int64(*(*int32)(unsafe.Add(a, uint32(gJ))))
	gP = kD + base.I64_extend_i32_s(bV+b3)
	gQ = 2147483647
	if gP < gQ {
		goto bY
	}
	gR = gQ
bZ:
	*(*uint32)(unsafe.Add(a, uint32(gJ))) = uint32(gR)
	m.StepsLeft = b
	return 0
n:
	q = g + gw
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aH = dG - j7 + 2
	if uint32(aH) <= 127 {
		goto b0
	}
	if uint32(aH) <= 16383 {
		goto b1
	}
	E = base.I64_extend_i32_s(aH)
	if uint64(E) <= 72057594037927935 {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(E)
	dO = base.I32_wrap_i64(E)
	T = 128
	kj = int32(uint32(dO)>>8) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+7)) = uint8(kj)
	kk = int32(uint32(dO)>>15) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+6)) = uint8(kk)
	kl = int32(uint32(dO)>>22) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+5)) = uint8(kl)
	km = base.I32_wrap_i64(int64(uint64(E)>>29)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(km)
	kn = base.I32_wrap_i64(int64(uint64(E)>>36)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(kn)
	ko = base.I32_wrap_i64(int64(uint64(E)>>43)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ko)
	kp = base.I32_wrap_i64(int64(uint64(E)>>50)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(kp)
	kq = base.I32_wrap_i64(int64(uint64(E)>>57)) | T
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kq)
	gH = 9
b3:
	dP = gH
o:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dG
	kr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gI = dP + kr
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gI
	b3 = gI
	goto d
b4:
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(o)
	dG = o
	gw = C
	goto n
bX:
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if gi == 1 {
		goto b5
	}
	jK = int32(*(*int16)(unsafe.Add(a, uint32(g)+26)))
	if o != jK {
		goto b6
	}
	dF = C
b7:
	if bW != 0 {
		b3 = dF
		goto d
	}
	dG = bU
	gw = dF
	goto n
b5:
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(jJ)
	b3 = C
	goto d
b6:
	if gi != 0 {
		goto b4
	}
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C + dv
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(dv)
	jL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = g + jL
	if uint32(o) <= 127 {
		goto b8
	}
	if uint32(o) <= 16383 {
		goto b9
	}
	D = base.I64_extend_i32_u(o)
	if uint64(D) <= 72057594037927935 {
		goto ca
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(D)
	dD = base.I32_wrap_i64(D)
	S = 128
	jX = int32(uint32(dD)>>8) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(jX)
	jY = int32(uint32(dD)>>15) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(jY)
	jZ = int32(uint32(dD)>>22) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(jZ)
	j0 = base.I32_wrap_i64(int64(uint64(D)>>29)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(j0)
	j1 = base.I32_wrap_i64(int64(uint64(D)>>36)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(j1)
	j2 = base.I32_wrap_i64(int64(uint64(D)>>43)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(j2)
	j3 = base.I32_wrap_i64(int64(uint64(D)>>50)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(j3)
	j4 = base.I32_wrap_i64(int64(uint64(D)>>57)) | S
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(j4)
	gu = 9
cb:
	dE = gu
p:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(o)
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gv = dE + j5
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gv
	dF = gv
	goto b7
b8:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	dE = dv
	goto p
b9:
	jM = o & 127
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(jM)
	jN = int32(uint32(o)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(jN)
	dE = 2
	goto p
ca:
	jO = m.G0
	a7 = jO - 16
	dU = D
	a8 = 1
	dw = a7 + 3
	bX = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = base.I32_wrap_i64(dU) | 128
	*(*uint8)(unsafe.Add(a, uint32(bX+(a7+6)))) = uint8(jP)
	dx = 1
	dy = bX + dx
	gN = int64(uint64(dU) >> 7)
	if gN != 0 {
		dU = gN
		a8 = a8 + dx
		dw = dw + dx
		bX = dy
		goto cc
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+6)))
	jR = jQ & 127
	*(*uint8)(unsafe.Add(a, uint32(a7)+6)) = uint8(jR)
	gj = a8 & 3
	gk = 0
	if 4 <= uint32(a8) {
		goto cd
	}
	gq = bX
	gr = gk
ce:
	dA = p + gr
	dB = a7 + 6 + gq
	gs = gj
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(jW)
	dC = 1
	gt = gs - dC
	if gt != 0 {
		dA = dA + dC
		dB = dB - dC
		gs = gt
		goto cf
	}
cg:
	gu = dy
	goto cb
cd:
	aG = dw
	dz = gk
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = p + dz
	gl = 3
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aG+gl))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(jS)
	gm = 1
	gn = 2
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aG+gn))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gm))) = uint8(jT)
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(aG+gm))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gn))) = uint8(jU)
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gl))) = uint8(jV)
	gp = 4
	bZ = dz + gp
	if a8&-4 != bZ {
		aG = aG - gp
		dz = bZ
		goto ch
	}
	if gj == 0 {
		goto cg
	}
	gq = bZ ^ -1 + dy
	gr = bZ
	goto ce
b0:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aH)
	dP = 1
	goto o
b1:
	j8 = aH & 127
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(j8)
	j9 = int32(uint32(aH)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j9)
	dP = 2
	goto o
b2:
	ka = m.G0
	a9 = ka - 16
	dV = E
	ba = 1
	dH = a9 + 3
	b0 = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = base.I32_wrap_i64(dV) | 128
	*(*uint8)(unsafe.Add(a, uint32(b0+(a9+6)))) = uint8(kb)
	dI = 1
	dJ = b0 + dI
	gO = int64(uint64(dV) >> 7)
	if gO != 0 {
		dV = gO
		ba = ba + dI
		dH = dH + dI
		b0 = dJ
		goto ci
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+6)))
	kd = kc & 127
	*(*uint8)(unsafe.Add(a, uint32(a9)+6)) = uint8(kd)
	gx = ba & 3
	gy = 0
	if 4 <= uint32(ba) {
		goto cj
	}
	gD = b0
	gE = gy
ck:
	dL = q + gE
	dM = a9 + 6 + gD
	gF = gx
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(ki)
	dN = 1
	gG = gF - dN
	if gG != 0 {
		dL = dL + dN
		dM = dM - dN
		gF = gG
		goto cl
	}
cm:
	gH = dJ
	goto b3
cj:
	aI = dH
	dK = gy
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = q + dK
	gz = 3
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(aI+gz))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(ke)
	gA = 1
	gB = 2
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(aI+gB))))
	*(*uint8)(unsafe.Add(a, uint32(b1+gA))) = uint8(kf)
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aI+gA))))
	*(*uint8)(unsafe.Add(a, uint32(b1+gB))) = uint8(kg)
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(b1+gz))) = uint8(kh)
	gC = 4
	b2 = dK + gC
	if ba&-4 != b2 {
		aI = aI - gC
		dK = b2
		goto cn
	}
	if gx == 0 {
		goto cm
	}
	gD = b2 ^ -1 + dJ
	gE = b2
	goto ck
bY:
	gR = gP
	goto bZ
}
func Fn5147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, iX, iY, iZ, i0, i1, B, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, c, cG, eC, aE, aF, aG, cH, aH, f, aI, jc, jd, je, jf, jg int32
	var jh, ji, e, jj, jk, ba, jl, eD, eE, eF, eG, jm, bb, bc, bd, jn int32
	var eH, cI, jo, eI, cJ, jp, jq, jr, js, jt, eJ, ju, jv, eK, eL, jw int32
	var jx, jy, jz, jA, jB, jC, eM, jD, jE, be, jF, cK, eN, jG, jH, cL int32
	var cM, bf, jI, eO, jJ, jK, cN, jL, eP, jM, jN, eQ, bg, jO, jP, jQ int32
	var jR, jS, jT, jU, eR, jV, jW, jX, cO, jY, s, jZ, eS, j0, j1, L int32
	var N, C, D, eT, eU, cP, j2, eV, bh, bi, j3, eW, j4, eX, bj, bk int32
	var aJ, j5, j6, j7, aK, j8, j9, bl, eY, eZ, e0, e1, cQ, cR, W, ka int32
	var kb, kc, af, kd, cS, e2, e3, cT, ke, e4, kf, bm, cU, kg, e5, e6 int32
	var bn, bo, bp, kh, e7, ki, am, kj, kk, kl, km, kn, an, ko, kp, kq int32
	var kr, ks, kt, E, e8, cV, e9, fa, fb, ku, kv, kw, kx, ky, kz, kA int32
	var fc, kB, kC, kD, kE, fd, fe, kF, cW, ff, cX, kG, fg, fh, bq, aL int32
	var cY, fi, kH, kI, kJ, cZ, kK, fj, kL, kM, kN, kO, c0, fk, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, ao, kZ, k0, k1, k2, k3, k4, fl int32
	var fm, fn, fo, ap, k5, fp, fq, k6, br, aM, c1, k7, fr, k8, k9, la int32
	var lb, lc, bs, ld, le, lf, lg, bt, c2, c3, fs, lh, li, lj, lk, ll int32
	var lm, ln, ft, lo, lp, c4, lq, fu, lr, ls, fv, lt, lu, lv, lw, lx int32
	var ly, lz, bu, lA, lB, lC, fw, lD, aq, lE, lF, fx, fy, lG, fz, bv int32
	var c5, lH, fA, fB, bw, bx, by, lI, fC, lJ, ar, lK, lL, lM, lN, lO int32
	var as, lP, lQ, lR, lS, lT, lU, F, fD, c6, fE, fF, fG, lV, lW, lX int32
	var lY, lZ, l2, l3, fH, l4, l5, l6, l7, fI, fJ, l8, c7, fK, c8, l9 int32
	var fL, fM, bz, aN, c9, fN, ma, mb, mc, da, md, fO, me, mf, mg, mh int32
	var db, fP, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, at, ms, mt, mu int32
	var mv, mw, mx, dc, fQ, fR, fS, my, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, mz, mA, t, bA, f4, f5, f6, O, mB, f7, f8, f9, mC int32
	var u, au, bB, bC, X, mD, ga, mE, bD, P, mF, mG, mH, Y, mI, gb int32
	var mJ, dd, bE, mK, de, mL, mM, mN, mO, mP, bF, mQ, mR, mS, mT, bG int32
	var df, gc, gd, mU, mV, mW, mX, mY, mZ, m0, ge, m1, m2, m3, dg, dh int32
	var m4, gf, m5, m6, gg, m7, m8, m9, na, nb, nc, nd, bH, ne, nf, ng int32
	var gh, nh, av, ni, nj, bI, nk, nl, nm, nn, no, np, gi, nq, nr, aO int32
	var aP, ns, nt, nu, nv, nw, nx, ny, di, nz, gj, nA, gk, gl, nB, nC int32
	var dj, nD, bJ, nE, nF, dk, nG, nH, gm, nI, gn, nJ, gp, gq, gr, nK int32
	var nL, nM, nN, nO, nP, gs, nQ, nR, nS, dl, nT, gt, nU, dm, aw, gu int32
	var aQ, nV, gv, nW, gw, gx, G, bK, dn, bL, nX, do, nY, nZ, n0, n1 int32
	var n2, bM, n3, n4, n5, n6, bN, dp, gy, gz, n7, n8, n9, oa, ob, oc int32
	var od, gA, oe, of, og, dq, dr, oh, gB, oi, oj, gC, ok, ol, om, on int32
	var oo, op, oq, bO, or, os, ot, gD, ou, Q, ov, ow, bP, ox, oy, oz int32
	var oA, oB, oC, gE, oD, oE, aR, aS, oF, oG, oH, oI, oJ, oK, oL, ds int32
	var oM, gF, oN, gG, gH, oO, oP, dt, oQ, bQ, oR, oS, du, oT, oU, gI int32
	var oV, gJ, oW, gK, gL, gM, oX, oY, oZ, o0, o1, o2, gN, o3, o4, o5 int32
	var dv, o6, gO, o7, o8, ag, aT, gP, ah, o9, pa, gQ, gR, dw, aU, dx int32
	var pb, gS, pc, pd, gT, gU, pe, pf, gV, gW, pg, gX, gY, gZ, g0, g1 int32
	var g2, ax, R, v, Z, aa, ab, ac, ph, g3, pi, bR, aV, pj, g4, pk int32
	var dy, pl, pm, pn, po, pp, g5, pq, pr, g6, g7, ps, pt, pu, pv, pw int32
	var px, py, g8, pz, pA, bS, pB, dz, g9, pC, pD, dA, dB, bT, pE, ha int32
	var pF, pG, dC, pH, hb, pI, pJ, hc, bU, pK, pL, pM, pN, pO, pP, pQ int32
	var hd, pR, pS, pT, dD, pU, he, bV, pV, pW, pX, pY, pZ, p0, hf, p1 int32
	var p2, aW, aX, p3, p4, p5, p6, p7, p8, p9, dE, qa, hg, qb, hh, hi int32
	var qc, qd, dF, qe, bW, qf, qg, dG, qh, qi, hj, qj, hk, qk, hl, hm int32
	var hn, ql, qm, qn, qo, qp, qq, ho, qr, qs, qt, dH, qu, hp, qv, qw int32
	var d, S, dI, aY, aZ, a0, a1, H, x, qx, qy, qz, dJ, qA, qB, bX int32
	var qC, qD, hq, dK, dL, qE, dM, hr, hs, a2, bY, bZ, b0, qF, dN, qG int32
	var qH, qI, qJ, qK, b1, qL, qM, qN, qO, b2, dO, ht, hu, qP, qQ, qR int32
	var qS, qT, qU, qV, hv, qW, qX, qY, dP, dQ, qZ, hw, q0, q1, hx, q2 int32
	var q3, q4, q5, q6, q7, q8, b3, q9, ra, rb, hy, rc, dR, rd, re, hz int32
	var dS, rf, b4, b5, b6, ai, rg, hA, rh, hB, hC, ri, b7, aj, dT, ad int32
	var rj, rk, rl, w, rm, a3, rn, hD, ro, hE, hF, rp, a4, a5, b8, rq int32
	var dU, rr, rs, rt, ru, rv, b9, rw, rx, ry, rz, ca, dV, hG, hH, rA int32
	var rB, rC, rD, rE, rF, rG, hI, rH, rI, rJ, dW, dX, rK, hJ, rL, rM int32
	var hK, rN, rO, rP, rQ, rR, rS, rT, cb, rU, rV, rW, hL, rX, dY, rY int32
	var rZ, dZ, r0, T, cc, d0, d1, r1, r2, hM, r3, hN, r4, hO, r5, cd int32
	var ce, U, y, z, r6, d2, r7, r8, r9, sa, sb, cf, sc, sd, se, sf int32
	var cg, d3, hP, hQ, sg, sh, si, sj, sk, sl, sm, hR, sn, so, sp, d4 int32
	var d5, sq, hS, sr, ss, hT, st, su, sv, sw, sx, sy, sz, ch, sA, sB int32
	var sC, hU, sD, A, sE, V, ae, d6, ci, sF, sG, sH, cj, sI, sJ, hV int32
	var sK, ck, d7, sL, hW, sM, sN, hX, sO, sP, hY, sQ, sR, sS, d8, sT int32
	var cl, cm, sU, sV, sW, ak, sX, hZ, d9, sY, sZ, h0, ea, eb, cn, co int32
	var cp, cq, cr, cs, ct, s0, s1, h1, s2, a6, cu, s3, ec, s4, s5, s6 int32
	var s7, s8, cv, s9, ta, tb, tc, cw, ed, h2, h3, td, te, tf, tg, th int32
	var ti, tj, h4, tk, tl, tm, ee, ef, tn, h5, to, tp, h6, tq, tr, ts int32
	var tt, tu, tv, tw, cx, tx, ty, tz, h7, tA, h8, tB, tC, h9, eg, tD int32
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, tE, in, cy, I int32
	var ay, az, aA, aB, aC, aD, al, tF, io, tG, cz, a7, tH, ip, tI, eh int32
	var tJ, tK, tL, tM, tN, iq, tO, tP, ir, is, tQ, tR, tS, tT, tU, tV int32
	var tW, it, tX, tY, cA, tZ, ei, iu, t0, t1, ej, ek, cB, t2, iv, t3 int32
	var t4, el, t5, iw, t6, t7, ix, cC, t8, t9, ua, ub, uc, ud, ue, iy int32
	var uf, ug, uh, em, ui, iz, cD, uj, uk, ul, um, un, uo, iA, up, uq int32
	var a8, a9, ur, us, ut, uu, uv, uw, ux, en, uy, iB, uz, iC, iD, uA int32
	var uB, eo, uC, cE, uD, uE, ep, uF, uG, iE, uH, iF, uI, iG, iH, iI int32
	var uJ, uK, uL, uM, uN, uO, iJ, uP, uQ, uR, eq, uS, iK, uT, uU, iL int32
	var er, es, et, eu, ev, ew, ex, ey, ez, uV, uW, cF, uX, uY, uZ, iM int32
	var eA, iN, iO, iP, iQ, iR, iS, iT, iU, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, eB, u8, u9, va, vb, vc, vd, ve, vf, iV, vg, vh, vi, vj, vk int32
	var vl, vm, iW, vn, vo, vp, vq, vr, vs, vt, g, h, i, j, k, l int32
	var n, o, p, q, r, vu, vv, vw, vx, vy, vz, J, vA, vB, vC int32
	K = 0
	iX = m.G1
	if iX == 2 {
		goto G
	}
	c = l0
	cG = l1
	eC = K
	aE = K
	aF = K
	aG = K
	cH = K
	aH = K
	f = K
	aI = K
H:
	jc = m.G1
	if jc == 2 {
		goto I
	}
	e = K
J:
	jj = m.G1
	if jj == 0 {
		goto K
	}
	ba = eC
L:
	jl = m.G1
	if jl == 0 {
		goto M
	}
	bb = cG
	bc = ba
	bd = cH
N:
	jn = m.G1
	if bd != 0 {
		goto O
	}
	eH = 1
P:
	cI = 0
	jo = m.G1
	if base.B2i32(jo == cI)|base.B2i32(e == cI) != 0 {
		goto Q
	}
	eI = cI
R:
	if eI != 0 {
		goto S
	}
	s = bd
T:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	j1 = m.G1
	if j1 == 0 {
		goto W
	}
	L = aE
	N = aF
	C = aG
	D = aH
X:
	eT = bb
	eU = bc
	cP = aI
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = m.G1
	if j2 == 0 {
		goto Z
	}
	bh = eT
	bi = eU
aa:
	j3 = m.G1
	if j3 == 0 {
		goto ab
	}
	bj = bh
	bk = bi
	aJ = cP
ac:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 2) != 0 {
		goto ad
	}
	aK = bj
ae:
	j8 = m.G1
	if j8 == 0 {
		goto af
	}
	e0 = aK
	e1 = bk
ag:
	cQ = e0
	cR = e1
	W = aJ
ah:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	af = cQ
aj:
	kd = m.G1
	if kd == 0 {
		goto ak
	}
	e3 = af
	cT = cR
al:
	ke = m.G1
	if ke == 0 {
		goto am
	}
	bm = e3
	cU = L
an:
	kg = m.G1
	if kg == 0 {
		goto ao
	}
	bn = bm
	bo = cT
	bp = cU
ap:
	kh = m.G1
	if bo != 0 {
		goto aq
	}
	e7 = 1
ar:
	if e7 != 0 {
		goto as
	}
at:
	k4 = m.G1
	if k4 == 0 {
		goto au
	}
	fn = bn
	fo = bo
	ap = bp
av:
	k5 = m.G1
	if k5 == 0 {
		goto aw
	}
	br = fn
	aM = fo
	c1 = N
ax:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 5) != 0 {
		goto ay
	}
	aq = br
az:
	lE = m.G1
	if lE == 0 {
		goto aA
	}
	bv = aM
	c5 = c1
aB:
	lH = m.G1
	if lH == 0 {
		goto aC
	}
	bw = bv
	bx = ap
	by = c5
aD:
	lI = m.G1
	if by != 0 {
		goto aE
	}
	fC = 1
aF:
	if fC != 0 {
		goto aG
	}
aH:
	mx = m.G1
	if mx == 0 {
		goto aI
	}
	fW = c
	fX = bw
	fY = bx
	fZ = by
aJ:
	f0 = fW
	f1 = fX
	f2 = fY
	f3 = fZ
aK:
	mz = m.G1
	if mz == 0 {
		goto aL
	}
	t = f0
	bA = aq
	f4 = f1
	f5 = f2
	f6 = f3
	O = W
aM:
	mB = m.G1
	if mB == 0 {
		goto aN
	}
	u = f4
	au = f5
	bB = f6
	bC = C
	X = D
aO:
	mD = m.G1
	if mD == 0 {
		goto aP
	}
	bD = bA
	P = bB
aQ:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(e == 7) != 0 {
		goto aR
	}
	Y = bD
aS:
	mI = m.G1
	if mI == 0 {
		goto aT
	}
	dd = au
	bE = bC
aU:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 8) != 0 {
		goto aV
	}
	av = dd
aW:
	ni = m.G1
	if ni == 0 {
		goto aX
	}
	bI = bE
aY:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	gt = bI
a0:
	nU = m.G1
	if nU == 0 {
		goto a1
	}
	G = Y
	bK = av
	dn = P
	bL = gt
a2:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(e == 10) != 0 {
		goto a3
	}
	Q = bK
a4:
	ov = m.G1
	if ov == 0 {
		goto a5
	}
	bP = dn
a6:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(e == 11) != 0 {
		goto a7
	}
	gO = bP
a8:
	o7 = m.G1
	if o7 == 0 {
		goto a9
	}
	gY = G
	gZ = u
	g0 = gO
	g1 = bL
	g2 = X
ba:
	ax = gY
	R = gZ
	v = Q
	Z = g0
	aa = g1
	ab = s
	ac = g2
b:
	ph = m.G1
	if ph == 0 {
		goto bb
	}
	bR = t
	aV = ax
bc:
	pj = m.G1
	if aV != 0 {
		goto bd
	}
	g4 = 1
be:
	if g4 != 0 {
		goto bf
	}
	bV = aV
bg:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(e == 13) != 0 {
		goto bh
	}
	hp = bR
bi:
	qv = m.G1
	if qv == 0 {
		goto bj
	}
	d = hp
	S = bV
	dI = R
	aY = v
	aZ = Z
	a0 = aa
	a1 = ab
	H = ac
	x = O
bk:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 14) != 0 {
		goto bl
	}
	dJ = dI
bm:
	qA = m.G1
	if qA == 0 {
		goto bn
	}
	bX = dJ
bo:
	qC = m.G1
	if qC == 0 {
		goto bp
	}
	a2 = bX
	bY = aY
	bZ = aZ
	b0 = a0
bq:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(e == 15) != 0 {
		goto br
	}
	dR = bY
bs:
	rd = m.G1
	if rd == 0 {
		goto bt
	}
	b4 = a2
	b5 = dR
	b6 = bZ
	ai = b0
c:
	rg = m.G1
	if rg == 0 {
		goto bu
	}
	b7 = b4
	aj = b5
	dT = b6
	ad = a1
bv:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(e == 16) != 0 {
		goto bw
	}
	w = b7
bx:
	rm = m.G1
	if rm != 0 {
		goto by
	}
	a3 = base.B2i32(w <= 0)
bz:
	rn = m.G1
	if rn == 0 {
		goto bA
	}
	a4 = S
	a5 = a3
	b8 = ai
bB:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
	dY = aj
bD:
	rY = m.G1
	if rY == 0 {
		goto bE
	}
	T = a4
	cc = dY
	d0 = a5
	d1 = b8
bF:
	r1 = m.G1
	if r1 == 0 {
		goto bG
	}
	cd = w
	ce = d0
	U = d1
	y = ad
	z = H
bH:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(e == 18) != 0 {
		goto bI
	}
	A = cc
bJ:
	sE = m.G1
	if sE == 0 {
		goto bK
	}
	V = ce
	ae = x
bL:
	d6 = cd
	ci = f
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(e == 19) != 0 {
		goto bN
	}
	cj = d6
bO:
	sI = m.G1
	if sI == 0 {
		goto bP
	}
	ck = cj
	d7 = ci
bQ:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(e == 20) != 0 {
		goto bR
	}
	hX = ck
bS:
	sO = m.G1
	if sO == 0 {
		goto bT
	}
	cl = hX
	cm = d7
bU:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(e == 21) != 0 {
		goto bV
	}
	ak = cl
bW:
	sX = m.G1
	if sX == 0 {
		goto bX
	}
	d9 = cm
bY:
	sY = m.G1
	if sY == 0 {
		goto bZ
	}
	ea = T
	eb = ak
	cn = A
	co = V
	cp = U
	cq = y
	cr = z
	cs = d9
	ct = ae
o:
	s0 = m.G1
	if s0 == 0 {
		goto b0
	}
	a6 = ea
	cu = eb
b1:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(e == 22) != 0 {
		goto b2
	}
	h8 = cn
b3:
	tB = m.G1
	if tB == 0 {
		goto b4
	}
	ib = a6
	ic = cu
b5:
	id = ib
	ie = ic
	ig = h8
	ih = co
	ii = cp
	ij = cq
	ik = cr
	il = cs
	im = ct
b6:
	tE = m.G1
	if tE != 0 {
		goto b7
	}
	in = 3145728
b8:
	cy = id
	I = ig
	ay = ih
	az = ii
	aA = ij
	aB = ik
	aC = il
	aD = im
	al = in
d:
	tF = m.G1
	if tF == 0 {
		goto b9
	}
	cz = d
	a7 = cy
ca:
	tH = m.G1
	if a7 != 0 {
		goto cb
	}
	ip = 1
cc:
	if ip != 0 {
		goto cd
	}
	cD = a7
ce:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(e == 24) != 0 {
		goto cf
	}
	iK = cz
cg:
	uT = m.G1
	if uT == 0 {
		goto ch
	}
	iL = iK
	er = cD
	es = al
	et = I
	eu = ay
	ev = az
	ew = aA
	ex = aB
	ey = aC
	ez = aD
ci:
	uV = m.G1
	if uV == 0 {
		goto cj
	}
	cF = iL
ck:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(e == 25) != 0 {
		goto cl
	}
cm:
	uZ = m.G1
	if uZ == 0 {
		goto cn
	}
	iM = cF
	eA = er
	iN = es
	iO = et
	iP = eu
	iQ = ev
	iR = ew
	iS = ex
	iT = ey
	iU = ez
co:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(e == 26) != 0 {
		goto cp
	}
cq:
	vt = m.G1
	if vt == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 40
	i1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(B)))
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(B)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = i2
	cG = jb
	eC = i3
	aE = i4
	aF = i5
	aG = i6
	cH = i7
	aH = i8
	f = i9
	aI = ja
	goto H
a:
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = r
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy + 4
	vz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = q
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC + 40
	m.StepsLeft = b
	return 0
I:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	e = ji
	goto J
K:
	jk = *(*int32)(unsafe.Add(a, uint32(c+72)))
	ba = jk
	goto L
M:
	if ba == 0 {
		goto cs
	}
	eF = ba
ct:
	eG = c + 68
	jm = *(*int32)(unsafe.Add(a, uint32(eG)))
	bb = eG
	bc = eF
	bd = jm
	goto N
cs:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	eE = base.B2i32(eD&16 == 0)
	if eD&16 == 0 {
		d = c
		S = cG
		dI = eE
		aY = aE
		aZ = aF
		a0 = aG
		a1 = cH
		H = aH
		x = aI
		goto bk
	}
	eF = eE
	goto ct
O:
	eH = jn
	goto P
Q:
	eI = eH
	goto R
S:
	cJ = 0
	jp = m.G1
	if jp == 2 {
		goto cu
	}
	eK = cJ
	eL = cJ
cv:
	jw = m.G1
	if jw == 2 {
		goto cw
	}
	eM = cJ
cx:
	jD = m.G1
	if jD == 0 {
		goto cy
	}
	be = eL
cz:
	jF = m.G1
	if jF == 0 {
		goto cA
	}
	cM = eK
	bf = be
cB:
	jI = m.G1
	eO = 0
	if base.B2i32(jI == eO)|base.B2i32(eM == eO) != 0 {
		goto cC
	}
	cN = cM
cD:
	jL = m.G1
	if jL == 0 {
		goto cE
	}
	eQ = bf
cF:
	bg = eQ
e:
	jO = m.G1
	if jO == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jY = m.G1
	if jY == 1 {
		g = c
		h = bb
		i = bc
		j = aE
		k = aF
		l = aG
		n = bd
		o = aH
		p = f
		q = aI
		r = 0
		goto a
	}
	s = cO
	goto T
cu:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jv = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = jv
	eL = ju
	goto cv
cH:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = 0
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bf
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = cM
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 8
	cO = 0
	goto f
cw:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	eM = jC
	goto cx
cy:
	jE = *(*int32)(unsafe.Add(a, _consts[25]))
	be = jE
	goto cz
cA:
	if be != 0 {
		bg = be
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(0 <= cK) {
		cM = cK
		bf = 0
		goto cB
	}
	eN = cK & 16777215
	jG = *(*int32)(unsafe.Add(a, _consts[12]))
	if eN < jG {
		goto cI
	}
	cL = 0
cJ:
	*(*int32)(unsafe.Add(a, _consts[25])) = cL
	cO = cL
	goto f
cI:
	jH = *(*int32)(unsafe.Add(a, uint32(eN<<4)+uint32(_consts[13])))
	cL = jH
	goto cJ
cC:
	m.StepsLeft = b - 1
	jJ = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		goto cH
	}
	cN = jJ
	goto cD
cE:
	if cN < 0 {
		bg = bf
		goto e
	}
	eP = cN & 16777215
	jM = *(*int32)(unsafe.Add(a, _consts[12]))
	if jM <= eP {
		bg = 0
		goto e
	}
	jN = *(*int32)(unsafe.Add(a, uint32(eP<<4)+uint32(_consts[13])))
	eQ = jN
	goto cF
cG:
	cO = bg
	goto f
U:
	m.StepsLeft = b - 1
	Fn4938(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eS = 1
	j0 = m.G1
	if j0 == eS {
		g = c
		h = bb
		i = bc
		j = aE
		k = aF
		l = aG
		n = s
		o = aH
		p = f
		q = aI
		r = eS
		goto a
	}
	goto V
W:
	L = c + 96
	N = c + 88
	C = c + 100
	D = c + 92
	goto X
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = eV
	bi = base.B2i32(eV == 0)
	goto aa
ab:
	if bi != 0 {
		cQ = bh
		cR = bi
		W = cP
		goto ah
	}
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	j4 = *(*int32)(unsafe.Add(a, uint32(N)))
	eX = eW + j4
	bj = eX + bh
	bk = eX
	aJ = eW
	goto ac
ad:
	m.StepsLeft = b - 1
	j6 = Fn3503(m, bk, bj, s)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		g = c
		h = bj
		i = bk
		j = L
		k = N
		l = C
		n = s
		o = D
		p = f
		q = aJ
		r = 2
		goto a
	}
	aK = j6
	goto ae
af:
	j9 = base.B2i32(-2 < aK)
	if -2 < aK {
		t = c
		bA = aK
		f4 = j9
		f5 = L
		f6 = N
		O = aJ
		goto aM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	eY = *(*int32)(unsafe.Add(a, uint32(L)))
	eZ = base.B2i32(bl == eY)
	if bl == eY {
		iL = c
		er = eZ
		es = bl
		et = L
		eu = N
		ev = C
		ew = s
		ex = D
		ey = f
		ez = aJ
		goto ci
	}
	e0 = eZ
	e1 = bl
	goto ag
ai:
	m.StepsLeft = b - 1
	kb = Fn4927(m, c, 262144)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = c
		h = cQ
		i = cR
		j = L
		k = N
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 3
		goto a
	}
	af = kb
	goto aj
ak:
	cS = base.B2i32(af&-5 != 2)
	if af&-5 != 2 {
		iM = c
		eA = af
		iN = cS
		iO = L
		iP = N
		iQ = C
		iR = s
		iS = D
		iT = f
		iU = W
		goto co
	}
	e2 = base.B2i32(af != 2)
	if af != 2 {
		eT = e2
		eU = cS
		cP = W
		goto Y
	}
	e3 = e2
	cT = cS
	goto al
am:
	e4 = c + 96
	kf = *(*int32)(unsafe.Add(a, uint32(e4)))
	bm = kf
	cU = e4
	goto an
ao:
	if bm != 0 {
		fn = bm
		fo = cT
		ap = cU
		goto av
	}
	e5 = c + 84
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bn = e5
	bo = base.B2i32(e6 == 0)
	bp = e6
	goto ap
aq:
	e7 = kh
	goto ar
as:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(e == 4) != 0 {
		goto cK
	}
cL:
	k3 = m.G1
	if k3 == 0 {
		goto cM
	}
cN:
	goto at
cK:
	am = 0
	kj = m.G1
	if kj == 2 {
		goto cO
	}
	E = bp
	e8 = am
	cV = am
	e9 = am
	fa = am
	fb = am
cP:
	ku = m.G1
	if ku == 2 {
		goto cQ
	}
	fc = am
cR:
	kB = m.G1
	if kB == 0 {
		goto cS
	}
	cW = e8
	ff = cV
	cX = fb
cT:
	kG = m.G1
	if kG == 0 {
		goto cU
	}
	fg = cW
	fh = ff
	bq = fa
cV:
	aL = fg
	cY = fh
	fi = e9
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = m.G1
	if kH == 0 {
		goto cX
	}
	cZ = fi
cY:
	kK = m.G1
	fj = 0
	if base.B2i32(kK == fj)|base.B2i32(fc == fj) != 0 {
		goto cZ
	}
c0:
	kM = m.G1
	if kM == 0 {
		goto c1
	}
p:
	kQ = m.G1
	if kQ == 0 {
		goto c2
	}
q:
	k2 = m.G1
	if k2 == 1 {
		g = c
		h = bn
		i = bo
		j = bp
		k = N
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 4
		goto a
	}
	goto cL
cO:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 24
	kn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(an)))
	kp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(an)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(an)+4))
	E = ko
	e8 = kt
	cV = kp
	e9 = kq
	fa = kr
	fb = ks
	goto cP
c3:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = 0
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = cX
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 24
	goto q
cQ:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	fc = kA
	goto cR
cS:
	kC = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if kC != 0 {
		goto c4
	}
	fd = cV
c5:
	fe = E + 60
	kF = *(*int32)(unsafe.Add(a, uint32(fe)))
	cW = base.B2i32(kF <= 0)
	ff = fd
	cX = fe
	goto cT
c4:
	kD = *(*int32)(unsafe.Add(a, uint32(E+16)))
	kE = *(*int32)(unsafe.Add(a, uint32(E+24)))
	m.StepsLeft = b - 1
	Fn4506(m, kD)
	a = m.M
	b = m.StepsLeft
	fd = kE
	goto c5
cU:
	if cW != 0 {
		goto p
	}
	fg = 16
	fh = 0
	bq = E + 48
	goto cV
cX:
	kI = *(*int32)(unsafe.Add(a, uint32(bq)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI+aL-16)))
	cZ = kJ
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn8232(m, cZ)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto c3
	}
	goto c0
c1:
	kN = *(*int32)(unsafe.Add(a, uint32(bq)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+aL-12)))
	m.StepsLeft = b - 1
	Fn4506(m, kO)
	a = m.M
	b = m.StepsLeft
	c0 = cY + 1
	fk = *(*int32)(unsafe.Add(a, uint32(cX)))
	kP = base.B2i32(c0 < fk)
	if c0 < fk {
		aL = aL + 24
		cY = c0
		fi = kP
		goto cW
	}
	goto p
c2:
	kR = *(*int32)(unsafe.Add(a, uint32(E+32)))
	m.StepsLeft = b - 1
	Fn4506(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(E+48)))
	m.StepsLeft = b - 1
	Fn4506(m, kS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, E)
	a = m.M
	b = m.StepsLeft
	goto q
cM:
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	goto cN
au:
	fl = c + 88
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if fm != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	m.StepsLeft = b
	return 2
c6:
	m.StepsLeft = b - 1
	Fn4506(m, fm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	goto c7
aw:
	fp = c + 92
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	br = fq + k6
	aM = fp
	c1 = fq
	goto ax
ay:
	fr = 0
	k8 = m.G1
	if k8 == 2 {
		goto c8
	}
	bt = br
	c2 = 1
	c3 = s
	fs = fr
c9:
	lh = m.G1
	if lh == 2 {
		goto da
	}
	ft = fr
db:
	lo = m.G1
	if lo == 0 {
		goto dc
	}
	c4 = fs
dd:
	lq = m.G1
	fu = 0
	if base.B2i32(lq == fu)|base.B2i32(ft == fu) != 0 {
		goto de
	}
	fv = bt
df:
	lt = m.G1
	if lt == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lD = m.G1
	if lD == 1 {
		g = c
		h = br
		i = aM
		j = ap
		k = c1
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 5
		goto a
	}
	aq = fw
	goto az
c8:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 16
	lc = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(bs)))
	le = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = ld
	c2 = le
	c3 = lf
	fs = lg
	goto c9
dh:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = c4
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 16
	fw = 0
	goto r
da:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	ft = ln
	goto db
dc:
	lp = *(*int32)(unsafe.Add(a, _consts[2]))
	c4 = lp
	goto dd
de:
	m.StepsLeft = b - 1
	lr = Fn7417(m, c4, bt, c2, c3)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto dh
	}
	fv = lr
	goto df
dg:
	fw = fv
	goto r
aA:
	lF = *(*int32)(unsafe.Add(a, uint32(aM)))
	fx = 1
	fy = lF + fx
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	lG = *(*int32)(unsafe.Add(a, uint32(ap)))
	fz = lG - fx
	*(*int32)(unsafe.Add(a, uint32(ap))) = fz
	bv = fz
	c5 = fy
	goto aB
aC:
	if bv != 0 {
		f0 = c
		f1 = bv
		f2 = ap
		f3 = c5
		goto aK
	}
	fA = c + 84
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	bw = fB
	bx = fA
	by = base.B2i32(fB == 0)
	goto aD
aE:
	fC = lI
	goto aF
aG:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(e == 6) != 0 {
		goto di
	}
dj:
	mw = m.G1
	if mw == 0 {
		goto dk
	}
dl:
	goto aH
di:
	ar = 0
	lK = m.G1
	if lK == 2 {
		goto dm
	}
	F = bw
	fD = ar
	c6 = ar
	fE = ar
	fF = ar
	fG = ar
dn:
	lV = m.G1
	if lV == 2 {
		goto do
	}
	fH = ar
dp:
	l4 = m.G1
	if l4 == 0 {
		goto dq
	}
	c7 = fD
	fK = c6
	c8 = fG
dr:
	l9 = m.G1
	if l9 == 0 {
		goto ds
	}
	fL = c7
	fM = fK
	bz = fF
dt:
	aN = fL
	c9 = fM
	fN = fE
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = m.G1
	if ma == 0 {
		goto dv
	}
	da = fN
dw:
	md = m.G1
	fO = 0
	if base.B2i32(md == fO)|base.B2i32(fH == fO) != 0 {
		goto dx
	}
dy:
	mf = m.G1
	if mf == 0 {
		goto dz
	}
s:
	mj = m.G1
	if mj == 0 {
		goto dA
	}
t:
	mv = m.G1
	if mv == 1 {
		g = c
		h = aq
		i = bw
		j = bx
		k = by
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 6
		goto a
	}
	goto dj
dm:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 24
	lO = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(as)))
	lQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(as)+16))
	lT = *(*int32)(unsafe.Add(a, uint32(as)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	F = lP
	fD = lU
	c6 = lQ
	fE = lR
	fF = lS
	fG = lT
	goto dn
dB:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = c8
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 24
	goto t
do:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	fH = l3
	goto dp
dq:
	l5 = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if l5 != 0 {
		goto dC
	}
	fI = c6
dD:
	fJ = F + 60
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	c7 = base.B2i32(l8 <= 0)
	fK = fI
	c8 = fJ
	goto dr
dC:
	l6 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	l7 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	m.StepsLeft = b - 1
	Fn4506(m, l6)
	a = m.M
	b = m.StepsLeft
	fI = l7
	goto dD
ds:
	if c7 != 0 {
		goto s
	}
	fL = 16
	fM = 0
	bz = F + 48
	goto dt
dv:
	mb = *(*int32)(unsafe.Add(a, uint32(bz)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+aN-16)))
	da = mc
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn8232(m, da)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dB
	}
	goto dy
dz:
	mg = *(*int32)(unsafe.Add(a, uint32(bz)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+aN-12)))
	m.StepsLeft = b - 1
	Fn4506(m, mh)
	a = m.M
	b = m.StepsLeft
	db = c9 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(c8)))
	mi = base.B2i32(db < fP)
	if db < fP {
		aN = aN + 24
		c9 = db
		fN = mi
		goto du
	}
	goto s
dA:
	mk = *(*int32)(unsafe.Add(a, uint32(F+32)))
	m.StepsLeft = b - 1
	Fn4506(m, mk)
	a = m.M
	b = m.StepsLeft
	ml = *(*int32)(unsafe.Add(a, uint32(F+48)))
	m.StepsLeft = b - 1
	Fn4506(m, ml)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, F)
	a = m.M
	b = m.StepsLeft
	goto t
dk:
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	goto dl
aI:
	dc = c + 88
	fQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	fR = 0
	fS = base.B2i32(fQ == fR)
	if fS == fR {
		goto dE
	}
	fT = fS
dF:
	fU = c + 100
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = c + 92
	*(*int64)(unsafe.Add(a, uint32(fV))) = 0
	fW = fV
	fX = fU
	fY = dc
	fZ = fT
	goto aJ
dE:
	my = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn4506(m, fQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	fT = my
	goto dF
aL:
	mA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = mA | 3145728
	m.StepsLeft = b
	return aq
aN:
	f7 = t + 92
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = t + 88
	mC = *(*int32)(unsafe.Add(a, uint32(f9)))
	u = f7
	au = f8 + mC
	bB = base.B2i32(bA != -1)
	bC = f8
	X = f9
	goto aO
aP:
	if bB != 0 {
		G = bA
		bK = au
		dn = bB
		bL = bC
		goto a2
	}
	ga = t + 96
	mE = *(*int32)(unsafe.Add(a, uint32(ga)))
	bD = au + mE
	P = ga
	goto aQ
aR:
	m.StepsLeft = b - 1
	mG = Fn3502(m, au, bD, s)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = t
		h = bD
		i = u
		j = au
		k = P
		l = bC
		n = s
		o = X
		p = f
		q = O
		r = 7
		goto a
	}
	Y = mG
	goto aS
aT:
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	mJ = *(*int32)(unsafe.Add(a, uint32(X)))
	dd = gb
	bE = gb + mJ
	goto aU
aV:
	de = 0
	mL = m.G1
	if mL == 2 {
		goto dG
	}
	bG = bE
	df = Y
	gc = de
	gd = de
dH:
	mU = m.G1
	if mU == 2 {
		goto dI
	}
	ge = de
dJ:
	m1 = m.G1
	if m1 == 0 {
		goto dK
	}
	dg = gc
	dh = gd
dL:
	m4 = m.G1
	gf = 0
	if base.B2i32(m4 == gf)|base.B2i32(ge == gf) != 0 {
		goto dM
	}
	gg = bG
dN:
	m7 = m.G1
	if m7 == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nh = m.G1
	if nh == 1 {
		g = t
		h = Y
		i = u
		j = dd
		k = P
		l = bE
		n = s
		o = X
		p = f
		q = O
		r = 8
		goto a
	}
	av = gh
	goto aW
dG:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 16
	mP = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	mR = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = mQ
	df = mR
	gc = mT
	gd = mS
	goto dH
dP:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = 0
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 4
	nd = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dg
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 16
	gh = 0
	goto u
dI:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	ge = m0
	goto dJ
dK:
	m2 = *(*int32)(unsafe.Add(a, _consts[1]))
	m3 = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = m3
	dh = m2
	goto dL
dM:
	m.StepsLeft = b - 1
	m5 = Fn7417(m, dg, bG, df, dh)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto dP
	}
	gg = m5
	goto dN
dO:
	gh = gg
	goto u
aX:
	nj = *(*int32)(unsafe.Add(a, uint32(t+68)))
	bI = nj
	goto aY
aZ:
	nl = m.G1
	if nl == 2 {
		goto dQ
	}
	aO = av
	aP = bI
dR:
	ns = m.G1
	if ns == 2 {
		goto dS
	}
	di = 0
dT:
	nz = m.G1
	if aP != 0 {
		goto dU
	}
	gj = 1
dV:
	if gj != 0 {
		goto dW
	}
	bJ = aO
dX:
	nE = m.G1
	if nE == 0 {
		goto dY
	}
	dk = aP
dZ:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(di == 1) != 0 {
		goto d0
	}
	gn = bJ
d1:
	nJ = m.G1
	if nJ == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	nT = m.G1
	if nT == 1 {
		g = t
		h = Y
		i = u
		j = av
		k = P
		l = bI
		n = s
		o = X
		p = f
		q = O
		r = 9
		goto a
	}
	gt = dl
	goto a0
dQ:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 8
	np = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(gi)))
	nr = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	aO = nq
	aP = nr
	goto dR
v:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = gr
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gp
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 8
	dl = 0
	goto g
dS:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	di = ny
	goto dT
dU:
	gj = nz
	goto dV
dW:
	nA = m.G1
	gk = 0
	if base.B2i32(nA == gk)|base.B2i32(di == gk) != 0 {
		goto d3
	}
	dj = aO
d4:
	nD = m.G1
	if nD == 0 {
		goto d5
	}
	bJ = dj
	goto dX
d3:
	gl = 0
	m.StepsLeft = b - 1
	nB = Fn3491(m, aO, gl)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		gp = aO
		gq = aP
		gr = gl
		goto v
	}
	dj = nB
	goto d4
d5:
	dl = dj
	goto g
dY:
	nF = *(*int32)(unsafe.Add(a, uint32(aP+68)))
	dk = nF & 16777215
	goto dZ
d0:
	m.StepsLeft = b - 1
	nH = Fn3491(m, bJ, dk)
	a = m.M
	b = m.StepsLeft
	gm = 1
	nI = m.G1
	if nI == gm {
		gp = bJ
		gq = dk
		gr = gm
		goto v
	}
	gn = nH
	goto d1
d2:
	dl = gn
	goto g
a1:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = dm + Y
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = gu - Y
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	if Y == gu {
		goto w
	}
	nV = *(*int32)(unsafe.Add(a, uint32(t+100)))
	gv = base.I32_div_s(nV, int32(2))
	nW = base.B2i32(aw <= gv)
	if aw <= gv {
		ax = nW
		R = 3145728
		v = av
		Z = P
		aa = dm
		ab = aw
		ac = aQ
		goto b
	}
	if aQ == 0 {
		goto w
	}
	gw = *(*int32)(unsafe.Add(a, uint32(t+88)))
	base.MemoryCopy(m, gw, aw+gw, aQ)
w:
	gx = t + 92
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	ax = gx
	R = 3145728
	v = av
	Z = P
	aa = dm
	ab = aw
	ac = aQ
	goto b
a3:
	do = 0
	nY = m.G1
	if nY == 2 {
		goto d6
	}
	bN = bK
	dp = G
	gy = do
	gz = do
d7:
	n7 = m.G1
	if n7 == 2 {
		goto d8
	}
	gA = do
d9:
	oe = m.G1
	if oe == 0 {
		goto ea
	}
	dq = gy
	dr = gz
eb:
	oh = m.G1
	gB = 0
	if base.B2i32(oh == gB)|base.B2i32(gA == gB) != 0 {
		goto ec
	}
	gC = bN
ed:
	ok = m.G1
	if ok == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ou = m.G1
	if ou == 1 {
		g = t
		h = G
		i = u
		j = bK
		k = dn
		l = bL
		n = s
		o = X
		p = f
		q = O
		r = 10
		goto a
	}
	Q = gD
	goto a4
d6:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 16
	n2 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	n4 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = n3
	dp = n4
	gy = n6
	gz = n5
	goto d7
ef:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = 0
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dq
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 16
	gD = 0
	goto x
d8:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 4
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	gA = od
	goto d9
ea:
	of = *(*int32)(unsafe.Add(a, _consts[1]))
	og = *(*int32)(unsafe.Add(a, _consts[2]))
	dq = og
	dr = of
	goto eb
ec:
	m.StepsLeft = b - 1
	oi = Fn7417(m, dq, bN, dp, dr)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		goto ef
	}
	gC = oi
	goto ed
ee:
	gD = gC
	goto x
a5:
	ow = *(*int32)(unsafe.Add(a, uint32(t+68)))
	bP = ow
	goto a6
a7:
	oy = m.G1
	if oy == 2 {
		goto eg
	}
	aR = Q
	aS = bP
eh:
	oF = m.G1
	if oF == 2 {
		goto ei
	}
	ds = 0
ej:
	oM = m.G1
	if aS != 0 {
		goto ek
	}
	gF = 1
el:
	if gF != 0 {
		goto em
	}
	bQ = aR
en:
	oR = m.G1
	if oR == 0 {
		goto eo
	}
	du = aS
ep:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(ds == 1) != 0 {
		goto eq
	}
	gJ = bQ
er:
	oW = m.G1
	if oW == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o6 = m.G1
	if o6 == 1 {
		g = t
		h = G
		i = u
		j = Q
		k = bP
		l = bL
		n = s
		o = X
		p = f
		q = O
		r = 11
		goto a
	}
	gO = dv
	goto a8
eg:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 8
	oC = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(gE)))
	oE = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	aR = oD
	aS = oE
	goto eh
y:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = gM
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 8
	dv = 0
	goto h
ei:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 4
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	ds = oL
	goto ej
ek:
	gF = oM
	goto el
em:
	oN = m.G1
	gG = 0
	if base.B2i32(oN == gG)|base.B2i32(ds == gG) != 0 {
		goto et
	}
	dt = aR
eu:
	oQ = m.G1
	if oQ == 0 {
		goto ev
	}
	bQ = dt
	goto en
et:
	gH = 0
	m.StepsLeft = b - 1
	oO = Fn3491(m, aR, gH)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		gK = aR
		gL = aS
		gM = gH
		goto y
	}
	dt = oO
	goto eu
ev:
	dv = dt
	goto h
eo:
	oS = *(*int32)(unsafe.Add(a, uint32(aS+68)))
	du = oS & 16777215
	goto ep
eq:
	m.StepsLeft = b - 1
	oU = Fn3491(m, bQ, du)
	a = m.M
	b = m.StepsLeft
	gI = 1
	oV = m.G1
	if oV == gI {
		gK = bQ
		gL = du
		gM = gI
		goto y
	}
	gJ = oU
	goto er
es:
	dv = gJ
	goto h
a9:
	o8 = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = o8 + G
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	aT = t + 96
	gP = *(*int32)(unsafe.Add(a, uint32(aT)))
	ah = gP - G
	*(*int32)(unsafe.Add(a, uint32(aT))) = ah
	if G == gP {
		dw = aT
		goto z
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(t+100)))
	pa = base.I32_div_s(o9, int32(2))
	if ag <= pa {
		aU = aT
		goto ew
	}
	if ah == 0 {
		dw = aT
		goto z
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(t+88)))
	gR = ag + gQ
	base.MemoryCopy(m, gQ, gR, ah)
	dw = gR
z:
	*(*int32)(unsafe.Add(a, uint32(t+92))) = 0
	aU = dw
ew:
	dx = 2097152
	pb = base.B2i32(G != 1)
	if G != 1 {
		ax = pb
		R = dx
		v = Q
		Z = ah
		aa = aU
		ab = s
		ac = ag
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	pc = base.B2i32(gS != 1)
	if gS != 1 {
		ax = pc
		R = dx
		v = Q
		Z = ah
		aa = aU
		ab = s
		ac = ag
		goto b
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(s+71))))
	gT = pd & 1
	if gT != 0 {
		ax = gT
		R = dx
		v = Q
		Z = ah
		aa = aU
		ab = s
		ac = ag
		goto b
	}
	gU = Q + 16
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if pe&32 != 0 {
		goto ex
	}
	gV = gU
ey:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(gV))))
	pg = base.B2i32(gW < 0)
	if gW < 0 {
		goto ez
	}
	gX = 1048576
eA:
	gY = pg
	gZ = gX
	g0 = ah
	g1 = aU
	g2 = ag
	goto ba
ex:
	pf = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = pf
	goto ey
ez:
	gX = 2097152
	goto eA
bb:
	g3 = t + 68
	pi = *(*int32)(unsafe.Add(a, uint32(g3)))
	bR = g3
	aV = pi
	goto bc
bd:
	g4 = pj
	goto be
bf:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(e == 12) != 0 {
		goto eB
	}
	he = aV
eC:
	bV = he
	goto bg
eB:
	dy = 0
	pl = m.G1
	if pl == 2 {
		goto eD
	}
	g6 = dy
	g7 = dy
eE:
	ps = m.G1
	if ps == 2 {
		goto eF
	}
	g8 = dy
eG:
	pz = m.G1
	if pz == 0 {
		goto eH
	}
	bS = g7
eI:
	pB = m.G1
	if pB == 0 {
		goto eJ
	}
	dB = g6
	bT = bS
eK:
	pE = m.G1
	ha = 0
	if base.B2i32(pE == ha)|base.B2i32(g8 == ha) != 0 {
		goto eL
	}
	dC = dB
eM:
	pH = m.G1
	if pH == 0 {
		goto eN
	}
	hc = bT
eO:
	bU = hc
i:
	pK = m.G1
	if pK == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pU = m.G1
	if pU == 1 {
		g = bR
		h = aV
		i = R
		j = v
		k = Z
		l = aa
		n = ab
		o = ac
		p = f
		q = O
		r = 12
		goto a
	}
	he = dD
	goto eC
eD:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 8
	pp = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = *(*int32)(unsafe.Add(a, uint32(g5)))
	pr = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g6 = pr
	g7 = pq
	goto eE
eQ:
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = 0
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 4
	pQ = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = bT
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = dB
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 8
	dD = 0
	goto j
eF:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	g8 = py
	goto eG
eH:
	pA = *(*int32)(unsafe.Add(a, _consts[25]))
	bS = pA
	goto eI
eJ:
	if bS != 0 {
		bU = bS
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(0 <= dz) {
		dB = dz
		bT = 0
		goto eK
	}
	g9 = dz & 16777215
	pC = *(*int32)(unsafe.Add(a, _consts[12]))
	if g9 < pC {
		goto eR
	}
	dA = 0
eS:
	*(*int32)(unsafe.Add(a, _consts[25])) = dA
	dD = dA
	goto j
eR:
	pD = *(*int32)(unsafe.Add(a, uint32(g9<<4)+uint32(_consts[13])))
	dA = pD
	goto eS
eL:
	m.StepsLeft = b - 1
	pF = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		goto eQ
	}
	dC = pF
	goto eM
eN:
	if dC < 0 {
		bU = bT
		goto i
	}
	hb = dC & 16777215
	pI = *(*int32)(unsafe.Add(a, _consts[12]))
	if pI <= hb {
		bU = 0
		goto i
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(hb<<4)+uint32(_consts[13])))
	hc = pJ
	goto eO
eP:
	dD = bU
	goto j
bh:
	pW = m.G1
	if pW == 2 {
		goto eT
	}
	aW = v
	aX = bV
eU:
	p3 = m.G1
	if p3 == 2 {
		goto eV
	}
	dE = 0
eW:
	qa = m.G1
	if aX != 0 {
		goto eX
	}
	hg = 1
eY:
	if hg != 0 {
		goto eZ
	}
	bW = aW
e0:
	qf = m.G1
	if qf == 0 {
		goto e1
	}
	dG = aX
e2:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(dE == 1) != 0 {
		goto e3
	}
	hk = bW
e4:
	qk = m.G1
	if qk == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qu = m.G1
	if qu == 1 {
		g = bR
		h = bV
		i = R
		j = v
		k = Z
		l = aa
		n = ab
		o = ac
		p = f
		q = O
		r = 13
		goto a
	}
	hp = dH
	goto bi
eT:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 8
	p0 = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(hf)))
	p2 = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	aW = p1
	aX = p2
	goto eU
A:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = hn
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hl
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = hm
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 8
	dH = 0
	goto k
eV:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	dE = p9
	goto eW
eX:
	hg = qa
	goto eY
eZ:
	qb = m.G1
	hh = 0
	if base.B2i32(qb == hh)|base.B2i32(dE == hh) != 0 {
		goto e6
	}
	dF = aW
e7:
	qe = m.G1
	if qe == 0 {
		goto e8
	}
	bW = dF
	goto e0
e6:
	hi = 0
	m.StepsLeft = b - 1
	qc = Fn3491(m, aW, hi)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		hl = aW
		hm = aX
		hn = hi
		goto A
	}
	dF = qc
	goto e7
e8:
	dH = dF
	goto k
e1:
	qg = *(*int32)(unsafe.Add(a, uint32(aX+68)))
	dG = qg & 16777215
	goto e2
e3:
	m.StepsLeft = b - 1
	qi = Fn3491(m, bW, dG)
	a = m.M
	b = m.StepsLeft
	hj = 1
	qj = m.G1
	if qj == hj {
		hl = bW
		hm = dG
		hn = hj
		goto A
	}
	hk = qi
	goto e4
e5:
	dH = hk
	goto k
bj:
	qw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R | qw&-3145729
	m.StepsLeft = b
	return v
bl:
	m.StepsLeft = b - 1
	qy = Fn4926(m, d)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		g = d
		h = S
		i = dI
		j = aY
		k = aZ
		l = a0
		n = a1
		o = H
		p = f
		q = x
		r = 14
		goto a
	}
	dJ = qy
	goto bm
bn:
	if !(dJ < 0) {
		qB = *(*int32)(unsafe.Add(a, uint32(S+12)))
		bX = base.B2i32(qB != 1)
		goto bo
	}
	m.StepsLeft = b
	return 2
bp:
	if bX != 0 {
		b4 = bX
		b5 = aY
		b6 = aZ
		ai = a0
		goto c
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	hq = qD & 1
	if hq != 0 {
		b4 = hq
		b5 = aY
		b6 = aZ
		ai = a0
		goto c
	}
	dK = d + 52
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	qE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	dM = dL + qE
	hr = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	hs = base.B2i32(hr < 0)
	if hr < 0 {
		b4 = dK
		b5 = dM
		b6 = hs
		ai = dL
		goto c
	}
	a2 = dK
	bY = dM
	bZ = hs
	b0 = dL
	goto bq
br:
	dN = 0
	qG = m.G1
	if qG == 2 {
		goto e9
	}
	b2 = bY
	dO = 1
	ht = dN
	hu = dN
fa:
	qP = m.G1
	if qP == 2 {
		goto fb
	}
	hv = dN
fc:
	qW = m.G1
	if qW == 0 {
		goto fd
	}
	dP = ht
	dQ = hu
fe:
	qZ = m.G1
	hw = 0
	if base.B2i32(qZ == hw)|base.B2i32(hv == hw) != 0 {
		goto ff
	}
	hx = b2
fg:
	q2 = m.G1
	if q2 == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rc = m.G1
	if rc == 1 {
		g = d
		h = S
		i = a2
		j = bY
		k = bZ
		l = b0
		n = a1
		o = H
		p = f
		q = x
		r = 15
		goto a
	}
	dR = hy
	goto bs
e9:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 16
	qK = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(b1)))
	qM = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = qL
	dO = qM
	ht = qO
	hu = qN
	goto fa
fi:
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = 0
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 4
	q8 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = dP
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 16
	hy = 0
	goto B
fb:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	hv = qV
	goto fc
fd:
	qX = *(*int32)(unsafe.Add(a, _consts[1]))
	qY = *(*int32)(unsafe.Add(a, _consts[2]))
	dP = qY
	dQ = qX
	goto fe
ff:
	m.StepsLeft = b - 1
	q0 = Fn7417(m, dP, b2, dO, dQ)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		goto fi
	}
	hx = q0
	goto fg
fh:
	hy = hx
	goto B
bt:
	re = *(*int32)(unsafe.Add(a, uint32(a2)))
	hz = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = re + hz
	dS = d + 56
	rf = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = rf - hz
	cy = dS
	I = dR
	ay = bZ
	az = b0
	aA = a1
	aB = H
	aC = f
	aD = x
	al = 1048576
	goto d
bu:
	hA = *(*int32)(unsafe.Add(a, uint32(d+52)))
	rh = *(*int32)(unsafe.Add(a, uint32(d+48)))
	hB = hA + rh
	hC = d + 56
	ri = *(*int32)(unsafe.Add(a, uint32(hC)))
	b7 = hB + ri
	aj = hB
	dT = hA
	ad = hC
	goto bv
bw:
	m.StepsLeft = b - 1
	rk = Fn3503(m, aj, b7, S)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		g = d
		h = S
		i = b7
		j = aj
		k = dT
		l = ai
		n = ad
		o = H
		p = f
		q = x
		r = 16
		goto a
	}
	w = rk
	goto bx
by:
	a3 = dT
	goto bz
bA:
	if a3 != 0 {
		T = S
		cc = aj
		d0 = a3
		d1 = ai
		goto bF
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ad)))
	ro = base.B2i32(hD < w)
	if hD < w {
		ea = ro
		eb = w
		cn = aj
		co = a3
		cp = ai
		cq = ad
		cr = H
		cs = f
		ct = x
		goto o
	}
	hE = d + 52
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	rp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a4 = hE
	a5 = hF + rp
	b8 = hF
	goto bB
bC:
	dU = 0
	rr = m.G1
	if rr == 2 {
		goto fj
	}
	ca = a5
	dV = w
	hG = dU
	hH = dU
fk:
	rA = m.G1
	if rA == 2 {
		goto fl
	}
	hI = dU
fm:
	rH = m.G1
	if rH == 0 {
		goto fn
	}
	dW = hG
	dX = hH
fo:
	rK = m.G1
	hJ = 0
	if base.B2i32(rK == hJ)|base.B2i32(hI == hJ) != 0 {
		goto fp
	}
	hK = ca
fq:
	rN = m.G1
	if rN == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	rX = m.G1
	if rX == 1 {
		g = d
		h = a4
		i = w
		j = aj
		k = a5
		l = b8
		n = ad
		o = H
		p = f
		q = x
		r = 17
		goto a
	}
	dY = hL
	goto bD
fj:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 16
	rv = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(b9)))
	rx = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = rw
	dV = rx
	hG = rz
	hH = ry
	goto fk
fs:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = 0
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dW
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 16
	hL = 0
	goto C
fl:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	hI = rG
	goto fm
fn:
	rI = *(*int32)(unsafe.Add(a, _consts[1]))
	rJ = *(*int32)(unsafe.Add(a, _consts[2]))
	dW = rJ
	dX = rI
	goto fo
fp:
	m.StepsLeft = b - 1
	rL = Fn7417(m, dW, ca, dV, dX)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		goto fs
	}
	hK = rL
	goto fq
fr:
	hL = hK
	goto C
bE:
	rZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = rZ + w
	dZ = d + 56
	r0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r0 - w
	cy = dZ
	I = dY
	ay = a5
	az = b8
	aA = ad
	aB = H
	aC = f
	aD = x
	al = 2097152
	goto d
bG:
	r2 = base.B2i32(-2 < w)
	if -2 < w {
		ea = T
		eb = r2
		cn = cc
		co = d0
		cp = d1
		cq = ad
		cr = H
		cs = f
		ct = x
		goto o
	}
	hM = d + 56
	r3 = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = d + 48
	r4 = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = d + 52
	r5 = *(*int32)(unsafe.Add(a, uint32(hO)))
	cd = r4 + r5
	ce = r3
	U = hN
	y = hO
	z = hM
	goto bH
bI:
	d2 = 0
	r7 = m.G1
	if r7 == 2 {
		goto ft
	}
	cg = cd
	d3 = ce
	hP = d2
	hQ = d2
fu:
	sg = m.G1
	if sg == 2 {
		goto fv
	}
	hR = d2
fw:
	sn = m.G1
	if sn == 0 {
		goto fx
	}
	d4 = hP
	d5 = hQ
fy:
	sq = m.G1
	hS = 0
	if base.B2i32(sq == hS)|base.B2i32(hR == hS) != 0 {
		goto fz
	}
	hT = cg
fA:
	st = m.G1
	if st == 0 {
		goto fB
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sD = m.G1
	if sD == 1 {
		g = d
		h = T
		i = cd
		j = cc
		k = ce
		l = U
		n = y
		o = z
		p = f
		q = x
		r = 18
		goto a
	}
	A = hU
	goto bJ
ft:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 16
	sb = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(sb)))
	sc = *(*int32)(unsafe.Add(a, uint32(cf)))
	sd = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	se = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	sf = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = sc
	d3 = sd
	hP = sf
	hQ = se
	goto fu
fC:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = 0
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = d4
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 16
	hU = 0
	goto D
fv:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 4
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	hR = sm
	goto fw
fx:
	so = *(*int32)(unsafe.Add(a, _consts[1]))
	sp = *(*int32)(unsafe.Add(a, _consts[2]))
	d4 = sp
	d5 = so
	goto fy
fz:
	m.StepsLeft = b - 1
	sr = Fn7417(m, d4, cg, d3, d5)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		goto fC
	}
	hT = sr
	goto fA
fB:
	hU = hT
	goto D
bK:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	V = A + 16
	ae = A + 12
	goto bL
bN:
	m.StepsLeft = b - 1
	sG = Fn4926(m, d)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		g = d
		h = T
		i = d6
		j = A
		k = V
		l = U
		n = y
		o = z
		p = ci
		q = ae
		r = 19
		goto a
	}
	cj = sG
	goto bO
bP:
	sJ = base.B2i32(cj == -1)
	if cj == -1 {
		id = T
		ie = sJ
		ig = A
		ih = V
		ii = U
		ij = y
		ik = z
		il = ci
		im = ae
		goto b6
	}
	hV = *(*int32)(unsafe.Add(a, uint32(y)))
	sK = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = hV + sK
	d7 = hV
	goto bQ
bR:
	hW = 1
	m.StepsLeft = b - 1
	sM = Fn7455(m, A, ck, hW)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == hW {
		g = d
		h = T
		i = ck
		j = A
		k = V
		l = U
		n = y
		o = z
		p = d7
		q = ae
		r = 20
		goto a
	}
	hX = sM
	goto bS
bT:
	sP = *(*int32)(unsafe.Add(a, uint32(y)))
	hY = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = sP + hY
	sQ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = sQ - hY
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if sR&32 != 0 {
		goto fD
	}
	d8 = V
fE:
	sT = *(*int32)(unsafe.Add(a, uint32(ae)))
	cl = d8
	cm = sT + d8
	goto bU
fD:
	sS = *(*int32)(unsafe.Add(a, uint32(V)))
	d8 = sS
	goto fE
bV:
	m.StepsLeft = b - 1
	sV = Fn3503(m, cl, cm, T)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		g = d
		h = T
		i = cl
		j = A
		k = V
		l = U
		n = y
		o = z
		p = cm
		q = ae
		r = 21
		goto a
	}
	ak = sV
	goto bW
bX:
	hZ = base.B2i32(ak < -1)
	if ak < -1 {
		d6 = ak
		ci = hZ
		goto bM
	}
	d9 = hZ
	goto bY
bZ:
	sZ = base.B2i32(0 < ak)
	if 0 < ak {
		goto fF
	}
	h0 = 3145728
fG:
	cy = sZ
	I = A
	ay = V
	az = U
	aA = y
	aB = z
	aC = d9
	aD = ae
	al = h0
	goto d
fF:
	h0 = 2097152
	goto fG
b0:
	s1 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	h1 = d + 52
	s2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	a6 = h1
	cu = s1 + s2
	goto b1
b2:
	ec = 0
	s4 = m.G1
	if s4 == 2 {
		goto fH
	}
	cw = cu
	ed = 1
	h2 = ec
	h3 = ec
fI:
	td = m.G1
	if td == 2 {
		goto fJ
	}
	h4 = ec
fK:
	tk = m.G1
	if tk == 0 {
		goto fL
	}
	ee = h2
	ef = h3
fM:
	tn = m.G1
	h5 = 0
	if base.B2i32(tn == h5)|base.B2i32(h4 == h5) != 0 {
		goto fN
	}
	h6 = cw
fO:
	tq = m.G1
	if tq == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tA = m.G1
	if tA == 1 {
		g = d
		h = a6
		i = cu
		j = cn
		k = co
		l = cp
		n = cq
		o = cr
		p = cs
		q = ct
		r = 22
		goto a
	}
	h8 = h7
	goto b3
fH:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 16
	s8 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	ta = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = s9
	ed = ta
	h2 = tc
	h3 = tb
	goto fI
fQ:
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = 0
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 4
	tw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = ee
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz + 16
	h7 = 0
	goto E
fJ:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 4
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	h4 = tj
	goto fK
fL:
	tl = *(*int32)(unsafe.Add(a, _consts[1]))
	tm = *(*int32)(unsafe.Add(a, _consts[2]))
	ee = tm
	ef = tl
	goto fM
fN:
	m.StepsLeft = b - 1
	to = Fn7417(m, ee, cw, ed, ef)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		goto fQ
	}
	h6 = to
	goto fO
fP:
	h7 = h6
	goto E
b4:
	tC = *(*int32)(unsafe.Add(a, uint32(a6)))
	h9 = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = tC + h9
	eg = d + 56
	tD = *(*int32)(unsafe.Add(a, uint32(eg)))
	ia = tD - h9
	*(*int32)(unsafe.Add(a, uint32(eg))) = ia
	ib = eg
	ic = ia
	goto b5
b7:
	in = ie
	goto b8
b9:
	io = d + 68
	tG = *(*int32)(unsafe.Add(a, uint32(io)))
	cz = io
	a7 = tG
	goto ca
cb:
	ip = tH
	goto cc
cd:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(e == 23) != 0 {
		goto fR
	}
	iz = a7
fS:
	cD = iz
	goto ce
fR:
	eh = 0
	tJ = m.G1
	if tJ == 2 {
		goto fT
	}
	ir = eh
	is = eh
fU:
	tQ = m.G1
	if tQ == 2 {
		goto fV
	}
	it = eh
fW:
	tX = m.G1
	if tX == 0 {
		goto fX
	}
	cA = is
fY:
	tZ = m.G1
	if tZ == 0 {
		goto fZ
	}
	ek = ir
	cB = cA
f0:
	t2 = m.G1
	iv = 0
	if base.B2i32(t2 == iv)|base.B2i32(it == iv) != 0 {
		goto f1
	}
	el = ek
f2:
	t5 = m.G1
	if t5 == 0 {
		goto f3
	}
	ix = cB
f4:
	cC = ix
l:
	t8 = m.G1
	if t8 == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ui = m.G1
	if ui == 1 {
		g = cz
		h = a7
		i = al
		j = I
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = 23
		goto a
	}
	iz = em
	goto fS
fT:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 8
	tN = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(iq)))
	tP = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	ir = tP
	is = tO
	goto fU
f6:
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = 0
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + 4
	ue = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = cB
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = ek
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 8
	em = 0
	goto m
fV:
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT - 4
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	it = tW
	goto fW
fX:
	tY = *(*int32)(unsafe.Add(a, _consts[25]))
	cA = tY
	goto fY
fZ:
	if cA != 0 {
		cC = cA
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(0 <= ei) {
		ek = ei
		cB = 0
		goto f0
	}
	iu = ei & 16777215
	t0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if iu < t0 {
		goto f7
	}
	ej = 0
f8:
	*(*int32)(unsafe.Add(a, _consts[25])) = ej
	em = ej
	goto m
f7:
	t1 = *(*int32)(unsafe.Add(a, uint32(iu<<4)+uint32(_consts[13])))
	ej = t1
	goto f8
f1:
	m.StepsLeft = b - 1
	t3 = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		goto f6
	}
	el = t3
	goto f2
f3:
	if el < 0 {
		cC = cB
		goto l
	}
	iw = el & 16777215
	t6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if t6 <= iw {
		cC = 0
		goto l
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(iw<<4)+uint32(_consts[13])))
	ix = t7
	goto f4
f5:
	em = cC
	goto m
cf:
	uk = m.G1
	if uk == 2 {
		goto f9
	}
	a8 = I
	a9 = cD
ga:
	ur = m.G1
	if ur == 2 {
		goto gb
	}
	en = 0
gc:
	uy = m.G1
	if a9 != 0 {
		goto gd
	}
	iB = 1
ge:
	if iB != 0 {
		goto gf
	}
	cE = a8
gg:
	uD = m.G1
	if uD == 0 {
		goto gh
	}
	ep = a9
gi:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(en == 1) != 0 {
		goto gj
	}
	iF = cE
gk:
	uI = m.G1
	if uI == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	uS = m.G1
	if uS == 1 {
		g = cz
		h = cD
		i = al
		j = I
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = 24
		goto a
	}
	iK = eq
	goto cg
f9:
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un - 8
	uo = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(uo)))
	up = *(*int32)(unsafe.Add(a, uint32(iA)))
	uq = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	a8 = up
	a9 = uq
	goto ga
F:
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = iI
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN + 4
	uO = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iG
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = iH
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR + 8
	eq = 0
	goto n
gb:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 4
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	en = ux
	goto gc
gd:
	iB = uy
	goto ge
gf:
	uz = m.G1
	iC = 0
	if base.B2i32(uz == iC)|base.B2i32(en == iC) != 0 {
		goto gm
	}
	eo = a8
gn:
	uC = m.G1
	if uC == 0 {
		goto gp
	}
	cE = eo
	goto gg
gm:
	iD = 0
	m.StepsLeft = b - 1
	uA = Fn3491(m, a8, iD)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		iG = a8
		iH = a9
		iI = iD
		goto F
	}
	eo = uA
	goto gn
gp:
	eq = eo
	goto n
gh:
	uE = *(*int32)(unsafe.Add(a, uint32(a9+68)))
	ep = uE & 16777215
	goto gi
gj:
	m.StepsLeft = b - 1
	uG = Fn3491(m, cE, ep)
	a = m.M
	b = m.StepsLeft
	iE = 1
	uH = m.G1
	if uH == iE {
		iG = cE
		iH = ep
		iI = iE
		goto F
	}
	iF = uG
	goto gk
gl:
	eq = iF
	goto n
ch:
	uU = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = al | uU&-3145729
	m.StepsLeft = b
	return I
cj:
	uW = *(*int32)(unsafe.Add(a, _consts[27]))
	cF = uW
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn3887(m, cF, 16827305, 0)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		g = cF
		h = er
		i = es
		j = et
		k = eu
		l = ev
		n = ew
		o = ex
		p = ey
		q = ez
		r = 25
		goto a
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	u1 = m.G1
	if u1 == 2 {
		goto gq
	}
	eB = eA
gr:
	u8 = m.G1
	u9 = m.G1
	if u9 == 2 {
		goto gs
	}
	iV = 0
gt:
	if base.B2i32(u8 == 0)|base.B2i32(iV == 0) != 0 {
		goto gu
	}
gv:
	vh = m.G1
	if vh == 0 {
		goto gw
	}
gx:
	vs = m.G1
	if vs == 1 {
		g = iM
		h = eA
		i = iN
		j = iO
		k = iP
		l = iQ
		n = iR
		o = iS
		p = iT
		q = iU
		r = 26
		goto a
	}
	goto cq
gq:
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 - 4
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	eB = u7
	goto gr
gy:
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = 0
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	iW = 4
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + iW
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = eB
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + iW
	goto gx
gs:
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc - 4
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	iV = vf
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn4028(m, eB, 6, 10)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		goto gy
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dS, dT, dU, dV, dW, z, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d, ck, cl, cm, cn, co, cp, cq, cr, r, f, d8, d9, ea int32
	var eb, ec, ed, ee, e, ef, eg, P, cs, c, ct, t, s, v, u, w int32
	var ab, ac, eh, cu, A, B, ei, ej, ad, aJ, ek, cv, cw, el, em, H int32
	var en, ae, eo, ep, cx, eq, af, aK, aL, aM, er, bH, es, et, ag, eu int32
	var cy, bI, cz, ev, cA, ew, cB, ex, bJ, aN, bK, bL, bM, ey, ez, eA int32
	var J, eB, eC, cC, cD, cE, cF, eD, cG, N, ah, G, cH, cI, bN, eE int32
	var eF, ai, aO, eG, eH, eI, Q, eJ, aj, cJ, eK, cK, eL, ak, aP, aQ int32
	var aR, aS, eM, cL, eN, eO, al, eP, cM, bO, cN, eQ, aT, bP, eR, eS int32
	var cO, aU, bQ, bR, aV, eT, eU, eV, K, eW, eX, cP, cQ, cR, cS, eY int32
	var cT, aW, bS, am, cU, cV, cW, aX, eZ, e0, aY, aZ, a0, a1, e1, cX int32
	var e2, e3, an, e4, cY, cZ, c0, e5, a2, bT, c1, ao, c2, c3, a3, e6 int32
	var e7, a4, a5, a6, a7, e8, c4, e9, fa, ap, fb, c5, c6, c7, fc, R int32
	var S, T, bU, c8, bV, bW, fd, aq, fe, c9, ff, fg, bX, fh, da, fi int32
	var a8, a9, ba, bY, fj, db, fk, fl, ar, fm, dc, dd, de, fn, bb, bc int32
	var bd, be, bZ, b0, b1, fo, df, fp, fq, b2, fr, bf, bg, bh, bi, b3 int32
	var b4, b5, fs, ft, fu, b6, fv, x, C, D, I, dg, dh, bj, fw, di int32
	var dj, bk, bl, fx, fy, fz, b7, fA, E, fB, b8, bm, as, fC, bn, dk int32
	var fD, dl, dm, dn, b9, do, U, at, fE, dp, dq, fF, fG, fH, fI, au int32
	var ca, av, V, bo, fJ, bp, bq, fK, dr, fL, fM, aw, fN, ds, dt, du int32
	var fO, br, ax, dv, fP, bs, bt, fQ, dw, fR, fS, ay, fT, dx, dy, dz int32
	var fU, W, az, bu, bv, bw, dA, bx, by, fV, aA, fW, fX, fY, X, aB int32
	var aC, aD, aE, Y, aF, aG, fZ, cb, cc, dB, f0, f1, dC, dD, dE, dF int32
	var dG, aH, O, Z, aa, cd, ce, cf, cg, f2, f3, dH, f4, bz, bA, bB int32
	var bC, bD, f5, dI, f6, f7, aI, f8, ch, ci, dJ, f9, dK, ga, gb, bE int32
	var bF, dL, cj, dM, gc, dN, gd, ge, bG, gf, dO, dP, gg, y, gh, g int32
	var h, i, j, k, l, n, o, p, q, gi, gj, gk, gl, gm, gn, F int32
	var gp, gq, gr int32
	var dQ, dR int64
	L = 0
	dS = m.G1
	if dS == 2 {
		goto f
	}
	d = l0
	ck = l1
	cl = l2
	cm = l3
	cn = l4
	co = L
	cp = L
	cq = L
	cr = L
	r = L
	f = L
g:
	d8 = m.G1
	if d8 == 2 {
		goto h
	}
	e = L
i:
	ef = m.G1
	if ef == 0 {
		goto j
	}
	c = cp
	ct = cq
k:
	t = ck
	s = cl
	v = cm
	u = cn
	w = co
	ab = ct
	ac = cr
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto l
	}
	A = ab
	B = ac
m:
	ei = m.G1
	if ei == 0 {
		goto n
	}
	ad = w
	aJ = A
o:
	ek = m.G1
	cv = 0
	if base.B2i32(ek == cv)|base.B2i32(e == cv) != 0 {
		goto p
	}
	H = B
q:
	en = m.G1
	if en == 0 {
		goto r
	}
	af = s
	aK = v
	aL = ad
	aM = aJ
s:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ag = aK
u:
	eu = m.G1
	if eu == 0 {
		goto v
	}
	aN = t
	bK = ag
	bL = aL
	bM = aM
w:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	J = bK
y:
	eB = m.G1
	if eB == 0 {
		goto z
	}
	N = aN
	ah = af
	G = J
	cH = bL
	cI = bM
	bN = H
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
	ai = cH
	aO = cI
C:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	Q = bN
E:
	eJ = m.G1
	if eJ == 0 {
		goto F
	}
	ak = ah
	aP = u
	aQ = ai
	aR = aO
	aS = Q
G:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	al = aQ
I:
	eP = m.G1
	if eP == 0 {
		goto J
	}
	aU = N
	bQ = aP
	bR = al
	aV = aS
K:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	K = bQ
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	aW = aU
	bS = ak
	am = G
	cU = K
	cV = bR
	cW = aR
	aX = aV
O:
	eZ = m.G1
	if eZ == 0 {
		goto P
	}
	aY = bS
	aZ = cU
	a0 = cV
	a1 = cW
Q:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	an = aY
S:
	e4 = m.G1
	if e4 == 0 {
		goto T
	}
	a2 = aW
	bT = an
	c1 = am
	ao = aZ
	c2 = a0
	c3 = a1
	a3 = aX
U:
	e6 = m.G1
	if e6 == 0 {
		goto V
	}
	a4 = bT
	a5 = c1
	a6 = c2
	a7 = c3
W:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	ap = a4
Y:
	fb = m.G1
	if fb == 0 {
		goto Z
	}
	R = a2
	S = ap
	T = a5
	bU = ao
	c8 = a6
	bV = a7
	bW = a3
aa:
	fd = m.G1
	if fd != 0 {
		goto ab
	}
	aq = 1
ac:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	bX = bU
ae:
	fh = m.G1
	if fh == 0 {
		goto af
	}
	a8 = S
	a9 = bX
	ba = bV
	bY = bW
ag:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
	ar = a8
ai:
	fm = m.G1
	if fm == 0 {
		goto aj
	}
	bb = R
	bc = ar
	bd = T
	be = a9
	bZ = aq
	b0 = ba
	b1 = bY
ak:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 10) != 0 {
		goto al
	}
	b2 = bZ
am:
	fr = m.G1
	if fr == 0 {
		y = b2
		goto b
	}
	bf = bb
	bg = bc
	bh = bd
	bi = be
	b3 = b2
	b4 = b0
	b5 = b1
an:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 11) != 0 {
		goto ao
	}
	b6 = b3
ap:
	fv = m.G1
	if fv == 0 {
		y = b6
		goto b
	}
	x = bf
	C = bg
	D = bh
	I = bi
	dg = b6
	dh = b4
	bj = b5
aq:
	fw = m.G1
	if fw == 0 {
		goto ar
	}
	bk = dg
	bl = dh
as:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 12) != 0 {
		goto at
	}
	b7 = bl
au:
	fA = m.G1
	if fA == 0 {
		goto av
	}
	au = C
	ca = bk
	av = b7
	V = bj
	bo = r
aw:
	fJ = m.G1
	if fJ == 0 {
		goto ax
	}
	bp = I
	bq = ca
ay:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 13) != 0 {
		goto az
	}
	aw = au
aA:
	fN = m.G1
	if fN == 0 {
		goto aB
	}
	br = aw
	ax = bp
	dv = bq
aC:
	fP = m.G1
	if fP == 0 {
		goto aD
	}
	bs = D
	bt = dv
aE:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 14) != 0 {
		goto aF
	}
	ay = br
aG:
	fT = m.G1
	if fT == 0 {
		goto aH
	}
	W = x
	az = ay
	bu = bs
	bv = ax
	bw = bt
	dA = av
	bx = V
	by = bo
aI:
	fV = m.G1
	if fV != 0 {
		goto aJ
	}
	aA = base.B2i32(c+160 == W)
aK:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 15) != 0 {
		goto aL
	}
aM:
	fY = m.G1
	if fY == 0 {
		aH = W
		O = az
		Z = bu
		aa = bv
		cd = bw
		ce = aA
		cf = bx
		cg = by
		goto e
	}
	X = W
	aB = az
	aC = bu
	aD = bv
	aE = bw
	Y = aA
	aF = bx
	aG = by
d:
	fZ = m.G1
	if fZ == 0 {
		goto aN
	}
	dD = aE
	dE = Y
	dF = aF
	dG = aG
aO:
	aH = X
	O = aB
	Z = aC
	aa = aD
	cd = dD
	ce = dE
	cf = dF
	cg = dG
e:
	f2 = m.G1
	if f2 == 0 {
		goto aP
	}
	bz = cd
	bA = ce
	bB = cf
	bC = cg
	bD = f
aQ:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 16) != 0 {
		goto aR
	}
	aI = bB
aS:
	f8 = m.G1
	if f8 == 0 {
		goto aT
	}
	bE = aH
	bF = O
	dL = aa
	cj = aI
	dM = bD
aU:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 17) != 0 {
		goto aV
	}
	bG = bF
aW:
	gf = m.G1
	if gf == 0 {
		goto aX
	}
aY:
	y = bz
b:
	gh = m.G1
	if gh == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 44
	dW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	d7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = dX
	ck = d7
	cl = dY
	cm = dZ
	cn = d0
	co = d1
	cp = d2
	cq = d3
	cr = d4
	r = d5
	f = d6
	goto g
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = q
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = p
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 44
	m.StepsLeft = b
	return 0
h:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	e = ee
	goto i
j:
	eg = m.G0
	P = eg - 176
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+160)) = 0
	cs = P + 160
	*(*int32)(unsafe.Add(a, uint32(P)+172)) = cs
	c = P
	ct = cs
	goto k
l:
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	A = int32(uint32(cu)>>8)&127 - 22
	B = cu
	goto m
n:
	switch A {
	case 0:
	case 1:
		N = t
		ah = s
		G = v
		cH = w
		cI = A
		bN = B
		goto A
	default:
		x = t
		C = s
		D = v
		I = u
		dg = w
		dh = A
		bj = B
		goto aq
	case 21, 42, 47, 54:
		R = t
		S = s
		T = v
		bU = u
		c8 = w
		bV = A
		bW = B
		goto aa
	case 22, 37, 38, 39, 40, 41, 46, 74, 79, 82, 87, 88, 89:
		aW = t
		bS = s
		am = v
		cU = u
		cV = w
		cW = A
		aX = B
		goto O
	case 70:
		bb = t
		bc = s
		bd = v
		be = u
		bZ = w
		b0 = A
		b1 = B
		goto ak
	case 71:
		bf = t
		bg = s
		bh = v
		bi = u
		b3 = w
		b4 = A
		b5 = B
		goto an
	case 73, 75:
		a2 = t
		bT = s
		c1 = v
		ao = u
		c2 = w
		c3 = A
		a3 = B
		goto U
	case 77:
		W = t
		az = s
		bu = v
		bv = u
		bw = w
		dA = A
		bx = B
		by = r
		goto aI
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s+24)))
	ad = 0
	aJ = ej
	goto o
p:
	cw = 0
	m.StepsLeft = b - 1
	el = Fn5436(m, d, t, aJ, cw, u)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = t
		h = s
		i = v
		j = u
		k = ad
		l = aJ
		n = B
		o = r
		p = f
		q = cw
		goto a
	}
	H = el
	goto q
r:
	if H == 0 {
		y = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s+28)))
	eo = base.B2i32(H != 2)
	if H != 2 {
		s = ae
		w = ad
		ab = eo
		ac = H
		goto c
	}
	if ae != 0 {
		goto a0
	}
	cx = -1
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	af = ae
	aK = cx
	aL = eq
	aM = c - -64
	goto s
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(ae)))
	cx = ep >> 15
	goto a1
t:
	bH = 1
	m.StepsLeft = b - 1
	es = Fn5308(m, d, aK, aL, 23, bH, aM)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bH {
		g = t
		h = af
		i = aK
		j = u
		k = aL
		l = aM
		n = H
		o = r
		p = f
		q = bH
		goto a
	}
	ag = es
	goto u
v:
	cy = t + 12
	bI = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(bI+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bI
	*(*int32)(unsafe.Add(a, uint32(cy))) = ag
	cz = u + 28
	ev = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ev + 1
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cA
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cB = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cB
	if ew&16 != 0 {
		goto a2
	}
	bJ = cA
a3:
	aN = bJ + 44
	bK = bJ
	bL = bI
	bM = cB
	goto w
a2:
	ex = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bJ = ex
	goto a3
x:
	m.StepsLeft = b - 1
	ez = Fn5309(m, aN, 36)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = aN
		h = af
		i = bK
		j = u
		k = bL
		l = bM
		n = H
		o = r
		p = f
		q = 2
		goto a
	}
	J = ez
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	eC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cC = eC + 68
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE
	dQ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(J+24))) = dQ
	*(*int64)(unsafe.Add(a, uint32(J+16))) = dQ
	*(*int32)(unsafe.Add(a, uint32(J+12))) = cD
	cF = J + 32
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	cG = eD & 192
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(cG)
	t = c + 160
	s = af
	v = J
	w = cE
	ab = cG
	ac = H
	goto c
B:
	eF = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	ai = 0
	aO = eF
	goto C
D:
	m.StepsLeft = b - 1
	eH = Fn5436(m, d, N, aO, G, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = N
		h = ah
		i = G
		j = u
		k = ai
		l = aO
		n = bN
		o = r
		p = f
		q = 3
		goto a
	}
	Q = eH
	goto E
F:
	if Q == 0 {
		y = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	cJ = base.B2i32(Q != 2)
	if Q != 2 {
		t = N
		s = aj
		v = G
		w = ai
		ab = cJ
		ac = Q
		goto c
	}
	if aj != 0 {
		goto a4
	}
	cK = -1
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = G
	ak = aj
	aP = c + 80
	aQ = cK
	aR = cJ
	aS = eL
	goto G
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	cK = eK >> 15
	goto a5
H:
	cL = 1
	m.StepsLeft = b - 1
	eN = Fn5308(m, d, aQ, aS, 23, cL, aP)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cL {
		g = N
		h = ak
		i = G
		j = aP
		k = aQ
		l = aR
		n = aS
		o = r
		p = f
		q = 4
		goto a
	}
	al = eN
	goto I
J:
	cM = N + 12
	bO = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(bO+4))) = al
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(cM))) = al
	cN = G + 28
	eQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = eQ + 1
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aT
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 160
	eR = base.B2i32(bP&16 == aT)
	if bP&16 == aT {
		goto a6
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cO = eS
a7:
	aU = cO + 44
	bQ = eR
	bR = bP
	aV = bO
	goto K
a6:
	cO = aT
	goto a7
L:
	m.StepsLeft = b - 1
	eU = Fn5309(m, aU, 36)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		g = aU
		h = ak
		i = G
		j = bQ
		k = bR
		l = aR
		n = aV
		o = r
		p = f
		q = 5
		goto a
	}
	K = eU
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(K))) = 1
	eX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cP = eX + 68
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR
	dR = 4294967295
	*(*int64)(unsafe.Add(a, uint32(K+24))) = dR
	*(*int64)(unsafe.Add(a, uint32(K+16))) = dR
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cQ
	cS = K + 32
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = eY & 192
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	t = c + 160
	s = ak
	v = G
	u = K
	w = cR
	ab = cT
	ac = aV
	goto c
P:
	e0 = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	aY = e0
	aZ = c + 96
	a0 = 1
	a1 = aX >> 15
	goto Q
R:
	cX = 1
	m.StepsLeft = b - 1
	e2 = Fn5308(m, d, a1, aY, 23, cX, aZ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cX {
		g = aW
		h = aY
		i = am
		j = aZ
		k = a0
		l = a1
		n = aX
		o = r
		p = f
		q = 6
		goto a
	}
	an = e2
	goto S
T:
	cY = aW + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(cY))) = an
	*(*int32)(unsafe.Add(a, uint32(cZ+4))) = an
	c0 = am + 28
	e5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = e5 + 1
	y = a0
	goto b
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(bT+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ao
	a4 = e7
	a5 = c + 112
	a6 = 1
	a7 = a3 >> 15
	goto W
X:
	c4 = 1
	m.StepsLeft = b - 1
	e9 = Fn5308(m, d, a7, a4, 23, c4, a5)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == c4 {
		g = a2
		h = a4
		i = a5
		j = ao
		k = a6
		l = a7
		n = a3
		o = r
		p = f
		q = 7
		goto a
	}
	ap = e9
	goto Y
Z:
	c5 = a2 + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = c6
	*(*int32)(unsafe.Add(a, uint32(c5))) = ap
	*(*int32)(unsafe.Add(a, uint32(c6+4))) = ap
	c7 = ao + 28
	fc = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fc + 1
	y = a6
	goto b
ab:
	aq = c8
	goto ac
ad:
	c9 = 1
	m.StepsLeft = b - 1
	ff = Fn5312(m, d, R, S, c9)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == c9 {
		g = R
		h = S
		i = T
		j = bU
		k = aq
		l = bV
		n = bW
		o = r
		p = f
		q = 8
		goto a
	}
	bX = ff
	goto ae
af:
	if bX != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(S)))
		fi = *(*int32)(unsafe.Add(a, uint32(S+20)))
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = T
		a8 = fi
		a9 = c + 128
		ba = da >> 15
		bY = da
		goto ag
	}
	y = 0
	goto b
ah:
	db = 1
	m.StepsLeft = b - 1
	fk = Fn5308(m, d, ba, a8, 23, db, a9)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == db {
		g = R
		h = a8
		i = T
		j = a9
		k = aq
		l = ba
		n = bY
		o = r
		p = f
		q = 9
		goto a
	}
	ar = fk
	goto ai
aj:
	dc = R + 12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(dc))) = ar
	*(*int32)(unsafe.Add(a, uint32(dd+4))) = ar
	de = T + 28
	fn = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = fn + 1
	y = aq
	goto b
al:
	df = 1
	m.StepsLeft = b - 1
	fp = Fn5412(m, d, bb, bc, df, bd, be)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == df {
		g = bb
		h = bc
		i = bd
		j = be
		k = bZ
		l = b0
		n = b1
		o = r
		p = f
		q = 10
		goto a
	}
	b2 = fp
	goto am
ao:
	m.StepsLeft = b - 1
	ft = Fn5412(m, d, bf, bg, 0, bh, bi)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		g = bf
		h = bg
		i = bh
		j = bi
		k = b3
		l = b4
		n = b5
		o = r
		p = f
		q = 11
		goto a
	}
	b6 = ft
	goto ap
ar:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = di
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	dj = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = dj
	bk = di
	bl = dj
	goto as
at:
	m.StepsLeft = b - 1
	fy = Fn5312(m, d, bl, C, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = x
		h = C
		i = D
		j = I
		k = bk
		l = bl
		n = bj
		o = r
		p = f
		q = 12
		goto a
	}
	b7 = fy
	goto au
av:
	if b7 == 0 {
		y = bk
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+148))
	fB = base.B2i32(E == 0)
	if E == 0 {
		aH = x
		O = C
		Z = D
		aa = I
		cd = fB
		ce = E
		cf = bj
		cg = r
		goto e
	}
	b8 = E
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	fC = base.B2i32(bm&-2 == 2)
	if bm&-2 == 2 {
		goto a9
	}
	if as != 0 {
		b8 = as
		goto a8
	}
	X = x
	aB = C
	aC = D
	aD = I
	aE = as
	Y = E
	aF = bm
	aG = fC
	goto d
a9:
	if as != 0 {
		goto ba
	}
bb:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if dm&-2 != 2 {
		goto bc
	}
	U = E
	at = dm
bd:
	fE = base.B2i32(at != 2)
	if at != 2 {
		X = x
		aB = C
		aC = D
		aD = I
		aE = U
		Y = E
		aF = at
		aG = fE
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dq = base.B2i32(dp != 7)
	if dp != 7 {
		X = x
		aB = C
		aC = D
		aD = I
		aE = U
		Y = E
		aF = at
		aG = dq
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)))
	fG = *(*int32)(unsafe.Add(a, uint32(U+24)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(C+20)))
	au = fI
	ca = U
	av = base.B2i32(fH&-3 == 0)
	V = fF >> 15
	bo = dq
	goto aw
ba:
	bn = as
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bn)))
	fD = base.B2i32(dk&-2 == 2)
	if dk&-2 == 2 {
		X = x
		aB = C
		aC = D
		aD = I
		aE = bn
		Y = E
		aF = bm
		aG = fD
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if dl != 0 {
		bn = dl
		goto be
	}
	goto bb
bc:
	dn = E
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	do = *(*int32)(unsafe.Add(a, uint32(b9)))
	if do&-2 != 2 {
		dn = b9
		goto bf
	}
	U = b9
	at = do
	goto bd
ax:
	if av != 0 {
		br = au
		ax = I
		dv = ca
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	bp = c + 48
	bq = 1
	goto ay
az:
	dr = 1
	m.StepsLeft = b - 1
	fL = Fn5308(m, d, V, au, 23, dr, bp)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == dr {
		g = x
		h = au
		i = D
		j = bp
		k = bq
		l = av
		n = V
		o = bo
		p = f
		q = 13
		goto a
	}
	aw = fL
	goto aA
aB:
	ds = x + 12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = dt
	*(*int32)(unsafe.Add(a, uint32(ds))) = aw
	*(*int32)(unsafe.Add(a, uint32(dt+4))) = aw
	du = D + 28
	fO = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = fO + 1
	y = bq
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	bs = c + 32
	bt = 1
	goto aE
aF:
	dw = 1
	m.StepsLeft = b - 1
	fR = Fn5308(m, d, V, br, 23, dw, bs)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == dw {
		g = x
		h = br
		i = bs
		j = ax
		k = bt
		l = av
		n = V
		o = bo
		p = f
		q = 14
		goto a
	}
	ay = fR
	goto aG
aH:
	dx = x + 12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = ay
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = ay
	dz = ax + 28
	fU = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = fU + 1
	y = bt
	goto b
aJ:
	aA = dA
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5411(m, d, W, az, 0, aA)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		g = W
		h = az
		i = bu
		j = bv
		k = bw
		l = aA
		n = bx
		o = by
		p = f
		q = 15
		goto a
	}
	goto aM
aN:
	cb = X + 12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	dB = cc + 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = Y
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(cb))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dC = f1 + 8
	*(*int32)(unsafe.Add(a, uint32(dC))) = cc
	dD = cb
	dE = dC
	dF = cc
	dG = dB
	goto aO
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	dH = O + 20
	f4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	bz = 1
	bA = dH
	bB = f3 >> 15
	bC = c + 16
	bD = f4
	goto aQ
aR:
	dI = 1
	m.StepsLeft = b - 1
	f6 = Fn5308(m, d, bB, bD, 15, dI, bC)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == dI {
		g = aH
		h = O
		i = Z
		j = aa
		k = bz
		l = bA
		n = bB
		o = bC
		p = bD
		q = 16
		goto a
	}
	aI = f6
	goto aS
aT:
	ch = aH + 12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = ci
	*(*int32)(unsafe.Add(a, uint32(ch))) = aI
	*(*int32)(unsafe.Add(a, uint32(ci+4))) = aI
	dJ = aa + 28
	f9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = f9 + 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	ga = *(*int32)(unsafe.Add(a, uint32(O)))
	gb = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	bE = ch
	bF = ga >> 15
	dL = dK
	cj = gb
	dM = ci
	goto aU
aV:
	dN = 1
	m.StepsLeft = b - 1
	gd = Fn5308(m, d, bF, cj, 23, dN, c)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == dN {
		g = bE
		h = bF
		i = Z
		j = dL
		k = bz
		l = bA
		n = cj
		o = bC
		p = dM
		q = 17
		goto a
	}
	bG = gd
	goto aW
aX:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = dO
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG
	*(*int32)(unsafe.Add(a, uint32(dO+4))) = bG
	dP = Z + 28
	gg = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gg + 1
	goto aY
aZ:
	m.G0 = c + 176
	m.StepsLeft = b
	return y
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dQ, dR, dS, dT, dU, y, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, x, d, c, B, Q, h, az int32
	var z, T, f, bx, ci, by, cj, bz, bA, bB, aA, ed, ee, ef, eg, eh int32
	var ei, ej, g, ek, el, ck, aB, e, em, en, cl, cm, eo, cn, co, cp int32
	var aC, aD, H, ab, aE, N, ep, cq, cr, eq, er, ac, es, bC, cs, et int32
	var eu, C, aF, aG, J, ev, bD, ew, ex, ad, ey, ct, cu, ez, eA, eB int32
	var aH, aI, aJ, eC, cv, eD, eE, ae, eF, cw, eG, eH, aK, aL, aM, eI int32
	var cx, eJ, eK, af, eL, cy, cz, cA, eM, eN, eO, aN, aO, bE, eP, cB int32
	var eQ, eR, ag, eS, cC, eT, eU, aP, U, V, eV, cD, eW, eX, ah, eY int32
	var bF, eZ, e0, aQ, aR, ai, aS, e1, cE, e2, e3, bG, e4, cF, cG, cH int32
	var bH, bI, bJ, bK, e5, e6, cI, e7, aT, aU, aV, e8, cJ, e9, fa, cK int32
	var fb, cL, W, cM, cN, D, cO, E, bL, fc, cP, bM, bN, cQ, cR, fd int32
	var cS, cT, fe, ff, aW, aX, aY, aj, F, G, fg, cU, fh, fi, ak, fj int32
	var cV, cW, fk, fl, fm, al, am, bO, aZ, fn, cX, fo, fp, fq, bP, fr int32
	var X, fs, ft, fu, cY, a0, bQ, a1, fv, cZ, fw, fx, an, fy, bR, c0 int32
	var c1, fz, fA, O, a2, ao, a3, fB, c2, c3, fC, fD, ap, fE, c4, c5 int32
	var a4, bS, fF, fG, fH, a5, a6, a7, fI, c6, fJ, fK, aq, fL, bT, c7 int32
	var c8, c9, da, a8, K, a9, fM, fN, ar, db, fO, dc, fP, fQ, fR, fS int32
	var fT, bU, fU, fV, fW, ba, R, dd, fX, fY, fZ, f0, f1, f2, f3, bb int32
	var f4, f5, bV, I, f6, de, bW, f7, df, f8, f9, bc, ga, gb, gc, bd int32
	var gd, ge, dg, gf, bX, gg, be, bY, gh, gi, gj, dh, gk, bZ, b0, b1 int32
	var gl, gm, gn, gp, gq, gr, b2, gs, gt, gu, di, gv, bf, gw, bg, gx int32
	var gy, dj, dk, gz, gA, dl, gB, bh, bi, bj, bk, gC, dm, dn, gD, gE int32
	var as, gF, b3, do, dp, dq, gG, gH, gI, gJ, Y, at, bl, au, P, gK int32
	var dr, gL, gM, gN, b4, gO, bm, gP, b5, ds, gQ, gR, Z, gS, dt, b6 int32
	var bn, b7, b8, gT, gU, du, dv, bo, bp, bq, b9, gV, dw, gW, gX, av int32
	var gY, ca, cb, dx, dy, dz, dA, dB, dC, dD, cc, cd, gZ, dE, g0, g1 int32
	var aa, br, bs, g2, dF, g3, g4, aw, g5, ce, dG, g6, dH, dI, S, bt int32
	var bu, cf, bv, g7, dJ, g8, g9, ax, ha, cg, hb, hc, bw, ch, dK, hd int32
	var dL, he, hf, ay, hg, dM, dN, dO, dP, hh, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, hi, hj, hk, hl, hm, hn, A, ho int32
	var hp, hq int32
	L = 0
	dQ = m.G1
	if dQ == 2 {
		goto e
	}
	x = l0
	d = l1
	c = l2
	B = l3
	Q = l4
	h = l5
	az = l6
	z = l7
	T = l8
	f = l9
	bx = L
	ci = L
	by = L
	cj = L
	bz = L
	bA = L
	bB = L
	aA = L
f:
	ed = m.G1
	if ed == 2 {
		goto g
	}
	g = L
h:
	ek = m.G1
	if ek == 0 {
		goto i
	}
	aB = ci
	e = cj
j:
	em = m.G1
	if em == 0 {
		goto k
	}
	aC = bx
	aD = aB
	H = by
	ab = bz
	aE = bA
	N = bB
l:
	ep = m.G1
	cq = 0
	if base.B2i32(ep == cq)|base.B2i32(g == cq) != 0 {
		goto m
	}
	ac = aD
n:
	es = m.G1
	if es == 0 {
		goto o
	}
	C = aC
	aF = ac
	aG = aE
	J = aA
p:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	ad = aF
r:
	ey = m.G1
	if ey == 0 {
		goto s
	}
	aH = ad
	aI = ab
	aJ = aG
t:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ae = aH
v:
	eF = m.G1
	if eF == 0 {
		goto w
	}
	aK = ae
	aL = aI
	aM = aJ
x:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	af = aK
z:
	eL = m.G1
	if eL == 0 {
		goto A
	}
	aN = af
	aO = aL
	bE = aM
B:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	ag = aN
D:
	eS = m.G1
	if eS == 0 {
		goto E
	}
	aP = ag
	U = aO
	V = bE
F:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	ah = aP
H:
	eY = m.G1
	if eY == 0 {
		goto I
	}
	aQ = C
	aR = ah
	ai = H
	aS = N
J:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	bG = aQ
L:
	e4 = m.G1
	if e4 == 0 {
		W = bG
		cM = ai
		cN = U
		D = V
		cO = aS
		E = J
		bL = Q
		goto M
	}
	cF = bG
	cG = aR
	cH = ai
	bH = U
	bI = V
	bJ = aS
	bK = J
N:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	aT = cF
	aU = cG
	aV = cH
P:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 7) != 0 {
		goto Q
	}
	cK = aT
R:
	fb = m.G1
	if fb != 0 {
		goto S
	}
	cL = B
T:
	W = cK
	cM = aV
	cN = bH
	D = bI
	cO = bJ
	E = bK
	bL = cL
M:
	fc = m.G1
	if fc == 0 {
		goto U
	}
	aW = B
	aX = W
	aY = bL
	aj = cM
	F = cN
	G = cO
V:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 8) != 0 {
		goto W
	}
	ak = aW
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	al = ak
	am = aX
	bO = aY
	aZ = aj
Z:
	fn = m.G1
	if al != 0 {
		goto aa
	}
	cX = 1
ab:
	if cX != 0 {
		goto ac
	}
	X = al
ad:
	fs = m.G1
	if fs == 0 {
		goto ae
	}
	a0 = X
	bQ = bO
	a1 = aZ
af:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 10) != 0 {
		goto ag
	}
	an = am
ah:
	fy = m.G1
	if fy == 0 {
		goto ai
	}
	O = a0
	a2 = an
	ao = bQ
	a3 = a1
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 11) != 0 {
		goto ak
	}
	ap = a2
al:
	fE = m.G1
	if fE == 0 {
		goto am
	}
	a4 = ap
	bS = a3
an:
	fF = m.G1
	if fF == 0 {
		goto ao
	}
	a5 = a4
	a6 = ao
	a7 = bS
ap:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
	aq = a5
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
	c8 = O
	c9 = a7
at:
	da = c8
	a8 = aq
	K = a6
	a9 = c9
au:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto av
	}
	ar = base.B2i32(z == 0)
aw:
	if ar != 0 {
		goto ax
	}
	db = 1
ay:
	if db != 0 {
		goto az
	}
	dj = ar
	dk = z
aA:
	gz = m.G1
	if gz == 0 {
		goto aB
	}
	bh = dj
	bi = dk
	bj = a8
	bk = a9
aC:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 15) != 0 {
		goto aD
	}
	as = bj
aE:
	gF = m.G1
	if gF == 0 {
		goto aF
	}
	Y = bh
	at = h
	bl = bi
	au = as
	P = bk
aG:
	gK = m.G1
	if au != 0 {
		goto aH
	}
	dr = 1
aI:
	if dr != 0 {
		goto aJ
	}
	bm = au
aK:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 17) != 0 {
		goto aL
	}
	Z = bm
aM:
	gS = m.G1
	if gS == 0 {
		goto aN
	}
	bn = Y
	b7 = at
	b8 = bl
aO:
	gT = m.G1
	if gT == 0 {
		goto aP
	}
	bo = bn
	bp = b7
	bq = b8
	b9 = Z
aQ:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 18) != 0 {
		goto aR
	}
	av = bo
aS:
	gY = m.G1
	if gY == 0 {
		goto aT
	}
	dy = bp
	dz = f
	dA = b9
aU:
	dB = av
	dC = dy
	dD = bq
	cc = dz
	cd = dA
aV:
	gZ = m.G1
	if gZ == 0 {
		goto aW
	}
	aa = dB
	br = dC
	bs = dD
aX:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 19) != 0 {
		goto aY
	}
	aw = cd
aZ:
	g5 = m.G1
	if g5 == 0 {
		goto a0
	}
	S = d
	bt = br
	bu = bs
	cf = cc
	bv = aw
a1:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 20) != 0 {
		goto a2
	}
	ax = bv
a3:
	ha = m.G1
	if ha == 0 {
		goto a4
	}
	bw = c
	ch = aa
	dK = cf
a5:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 21) != 0 {
		goto a6
	}
	ay = bw
a7:
	hg = m.G1
	if hg == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
e:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 72
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	x = dV
	d = ec
	c = dW
	B = dX
	Q = dY
	h = dZ
	az = d0
	z = d1
	T = d2
	f = d3
	bx = d4
	ci = d5
	by = d6
	cj = d7
	bz = d8
	bA = d9
	bB = ea
	aA = eb
	goto f
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 72
	m.StepsLeft = b
	return
g:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	g = ej
	goto h
i:
	el = m.G0
	ck = el - 208
	m.G0 = ck
	aB = base.B2i32(f == 0)
	e = ck
	goto j
k:
	if aB != 0 {
		cF = bx
		cG = aB
		cH = by
		bH = bz
		bI = bA
		bJ = bB
		bK = aA
		goto N
	}
	if c != 0 {
		goto ba
	}
	cl = -1
bb:
	cm = c + 20
	eo = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = 1
	co = T << (uint(cn) % 32)
	cp = co | cn
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cp
	aC = cl
	aD = eo
	H = cm
	ab = cp
	aE = e + 176
	N = co
	goto l
ba:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = en >> 15
	goto bb
m:
	cr = 1
	m.StepsLeft = b - 1
	eq = Fn5308(m, x, aC, aD, 59, cr, aE)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cr {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aC
		q = aD
		r = H
		s = ab
		t = aE
		u = N
		v = aA
		w = 0
		goto a
	}
	ac = eq
	goto n
o:
	bC = d + 12
	cs = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = cs
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = ac
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = B
	C = bC
	aF = et >> 15
	aG = eu
	J = e + 160
	goto p
q:
	bD = 1
	m.StepsLeft = b - 1
	ew = Fn5308(m, x, aF, aG, 82, bD, J)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bD {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aF
		r = H
		s = ab
		t = aG
		u = N
		v = J
		w = bD
		goto a
	}
	ad = ew
	goto r
s:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = ct
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = ad
	cu = B + 28
	ez = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ez + 1
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ab
	aH = eA
	aI = eB >> 15
	aJ = e + 144
	goto t
u:
	cv = 1
	m.StepsLeft = b - 1
	eD = Fn5308(m, x, aI, aH, 59, cv, aJ)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == cv {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aH
		r = H
		s = aI
		t = aJ
		u = N
		v = J
		w = 2
		goto a
	}
	ae = eD
	goto v
w:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cw
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = ae
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = h
	aK = eG >> 15
	aL = eH
	aM = e + 128
	goto x
y:
	cx = 1
	m.StepsLeft = b - 1
	eJ = Fn5308(m, x, aK, aL, 15, cx, aM)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cx {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aK
		r = H
		s = aL
		t = aM
		u = N
		v = J
		w = 3
		goto a
	}
	af = eJ
	goto z
A:
	cy = af + 8
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = af
	cA = h + 28
	eM = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM + 1
	eN = *(*int32)(unsafe.Add(a, uint32(H)))
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = eO >> 15
	aO = eN
	bE = cy
	goto B
C:
	cB = 0
	m.StepsLeft = b - 1
	eQ = Fn5305(m, x, aN, aO, 9, cB, cB)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aN
		r = H
		s = aO
		t = bE
		u = N
		v = J
		w = 4
		goto a
	}
	ag = eQ
	goto D
E:
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ag
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = N - 1
	aP = eT
	U = eU >> 15
	V = e + 112
	goto F
G:
	cD = 1
	m.StepsLeft = b - 1
	eW = Fn5308(m, x, U, aP, 59, cD, V)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cD {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aP
		r = H
		s = U
		t = V
		u = N
		v = J
		w = 5
		goto a
	}
	ah = eW
	goto H
I:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = ah
	eZ = *(*int32)(unsafe.Add(a, uint32(H)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = Q
	aQ = eZ
	aR = e0 >> 15
	ai = e + 96
	aS = bF
	goto J
K:
	cE = 1
	m.StepsLeft = b - 1
	e2 = Fn5308(m, x, aR, aQ, 23, cE, ai)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cE {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aQ
		q = aR
		r = ai
		s = U
		t = V
		u = aS
		v = J
		w = 6
		goto a
	}
	bG = e2
	goto L
O:
	if c != 0 {
		goto bc
	}
	cI = -1
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = B
	aT = cI
	aU = e + 192
	aV = e7
	goto P
bc:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = e6 >> 15
	goto bd
Q:
	cJ = 1
	m.StepsLeft = b - 1
	e9 = Fn5308(m, x, aT, aV, 23, cJ, aU)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cJ {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aT
		q = aU
		r = aV
		s = bH
		t = bI
		u = bJ
		v = bK
		w = 7
		goto a
	}
	cK = e9
	goto R
S:
	cL = aU
	goto T
U:
	cP = 8
	bM = d + 12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(W+cP))) = bN
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(bN+cQ))) = W
	*(*int32)(unsafe.Add(a, uint32(bM))) = B
	*(*int32)(unsafe.Add(a, uint32(B+cP))) = W
	cR = bL + 28
	fd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fd + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	*(*int32)(unsafe.Add(a, uint32(W+cQ))) = B
	cT = c + 20
	fe = *(*int32)(unsafe.Add(a, uint32(cT)))
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = ff >> 15
	aX = cT
	aY = fe
	aj = bM
	F = cS
	G = bN
	goto V
W:
	cU = 0
	m.StepsLeft = b - 1
	fh = Fn5305(m, x, aW, aY, 18, cU, cU)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = d
		j = c
		k = aW
		l = h
		n = z
		o = f
		p = aX
		q = aY
		r = aj
		s = F
		t = D
		u = G
		v = E
		w = 8
		goto a
	}
	ak = fh
	goto X
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = cV
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	cW = cV + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = ak
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	fl = *(*int32)(unsafe.Add(a, uint32(aX)))
	fm = *(*int32)(unsafe.Add(a, _consts[28]))
	al = fm
	am = fl
	bO = cW
	aZ = fk
	goto Z
aa:
	cX = fn
	goto ab
ac:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 9) != 0 {
		goto be
	}
	bP = al
bf:
	fr = m.G1
	if fr == 0 {
		goto bg
	}
bh:
	X = bP
	goto ad
be:
	m.StepsLeft = b - 1
	fp = Fn7829(m, 16796779, 11)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = d
		j = c
		k = al
		l = h
		n = z
		o = f
		p = am
		q = bO
		r = aZ
		s = F
		t = D
		u = G
		v = E
		w = 9
		goto a
	}
	bP = fp
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[28])) = bP
	goto bh
ae:
	ft = base.B2i32(X&1 == 0)
	if X&1 == 0 {
		goto bi
	}
	cY = X<<8 | 14
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cY
	a0 = e + 80
	bQ = ft
	a1 = aZ >> 15
	goto af
bi:
	m.StepsLeft = b - 1
	fu = Fn7835(m, X)
	a = m.M
	b = m.StepsLeft
	cY = fu
	goto bj
ag:
	cZ = 1
	m.StepsLeft = b - 1
	fw = Fn5308(m, x, a1, am, 7, cZ, a0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == cZ {
		i = d
		j = c
		k = a0
		l = h
		n = z
		o = f
		p = am
		q = bQ
		r = a1
		s = F
		t = D
		u = G
		v = E
		w = 10
		goto a
	}
	an = fw
	goto ah
ai:
	bR = d + 12
	c0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = c0
	*(*int32)(unsafe.Add(a, uint32(bR))) = an
	*(*int32)(unsafe.Add(a, uint32(c0+4))) = an
	c1 = c + 20
	fz = *(*int32)(unsafe.Add(a, uint32(c1)))
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bR
	a2 = fA >> 15
	ao = c1
	a3 = fz
	goto aj
ak:
	c2 = 0
	c3 = 1
	m.StepsLeft = b - 1
	fC = Fn5346(m, x, a2, a3, 157, 3, c2, c3, c2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == c3 {
		i = d
		j = c
		k = O
		l = h
		n = z
		o = f
		p = a2
		q = ao
		r = a3
		s = F
		t = D
		u = G
		v = E
		w = 11
		goto a
	}
	ap = fC
	goto al
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = c4
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	c5 = c4 + 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = ap
	a4 = base.B2i32(f == 0)
	bS = c5
	goto an
ao:
	if a4 != 0 {
		da = O
		a8 = a4
		K = ao
		a9 = bS
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T<<1 + 3
	a5 = fG
	a6 = fH >> 15
	a7 = e - -64
	goto ap
aq:
	c6 = 1
	m.StepsLeft = b - 1
	fJ = Fn5308(m, x, a6, a5, 60, c6, a7)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == c6 {
		i = d
		j = c
		k = O
		l = h
		n = z
		o = f
		p = a5
		q = a6
		r = a7
		s = F
		t = D
		u = G
		v = E
		w = 12
		goto a
	}
	aq = fJ
	goto ar
as:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	c7 = bT + 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = aq
	c8 = c7
	c9 = bT
	goto at
av:
	ar = da
	goto aw
ax:
	db = fM
	goto ay
az:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 13) != 0 {
		goto bk
	}
	bf = ar
bl:
	gw = m.G1
	if gw != 0 {
		goto bm
	}
	bg = T + 1
bn:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
bp:
	dj = bf
	dk = bg
	goto aA
bk:
	dc = 0
	fP = m.G1
	if fP == 2 {
		goto bq
	}
	ba = 16796755
	R = 35
	dd = dc
br:
	fX = m.G1
	if fX == 2 {
		goto bs
	}
	bb = dc
bt:
	f4 = m.G1
	if f4 == 0 {
		goto bu
	}
	I = dd
bv:
	f6 = m.G1
	if f6 == 0 {
		goto bw
	}
	bW = ba
bx:
	f7 = m.G1
	df = 0
	if base.B2i32(f7 == df)|base.B2i32(bb == df) != 0 {
		goto by
	}
bz:
	f9 = m.G1
	if f9 == 0 {
		goto bA
	}
	bc = bW
c:
	ga = m.G1
	if ga == 0 {
		goto bB
	}
	bd = bc
bC:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bb == 1) != 0 {
		goto bD
	}
	bX = bd
bE:
	gg = m.G1
	if gg == 0 {
		goto bF
	}
	be = bX
	bY = R
bG:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bb == 2) != 0 {
		goto bH
	}
	dh = be
bI:
	gk = m.G1
	if gk == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gv = m.G1
	if gv == 1 {
		i = d
		j = c
		k = ar
		l = h
		n = z
		o = f
		p = a8
		q = K
		r = a9
		s = F
		t = D
		u = G
		v = E
		w = 13
		goto a
	}
	bf = di
	goto bl
bq:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(bU)))
	fV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ba = fU
	R = fW
	dd = fV
	goto br
b:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = b1
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = I
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	di = 0
	goto d
bs:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bb = f3
	goto bt
bu:
	f5 = m.G0
	bV = f5 - 32
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 1610612736
	I = bV
	goto bv
bw:
	if ba != 0 {
		bc = ba
		goto c
	}
	de = 17010062
	if R == 0 {
		bc = de
		goto c
	}
	bW = de
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bZ = bW
		b0 = R
		b1 = 0
		goto b
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = R
	gb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gb
	gc = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+30)) = uint16(gc)
	bd = I + 4
	goto bC
bD:
	m.StepsLeft = b - 1
	ge = Fn7419(m, bd)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gf = m.G1
	if gf == dg {
		bZ = bd
		b0 = R
		b1 = dg
		goto b
	}
	bX = ge
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bX
	be = I + 4
	bY = I + 30
	goto bG
bH:
	m.StepsLeft = b - 1
	gi = Fn7403(m, 18730032, be, bY)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bZ = be
		b0 = bY
		b1 = 2
		goto b
	}
	dh = gi
	goto bI
bJ:
	m.G0 = I + 32
	di = dh
	goto d
bm:
	bg = z
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5443(m, x, d, c, bf, bg)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		i = d
		j = c
		k = bf
		l = h
		n = bg
		o = f
		p = a8
		q = K
		r = a9
		s = F
		t = D
		u = G
		v = E
		w = 14
		goto a
	}
	goto bp
aB:
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = c + 20
	gB = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h
	bh = gA >> 15
	bi = e + 48
	bj = gB
	bk = dl
	goto aC
aD:
	dm = 15
	dn = 1
	m.StepsLeft = b - 1
	gD = Fn5308(m, x, bh, bj, dm, dn, bi)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dn {
		i = d
		j = c
		k = bh
		l = h
		n = bi
		o = f
		p = bj
		q = K
		r = bk
		s = F
		t = D
		u = G
		v = E
		w = dm
		goto a
	}
	as = gD
	goto aE
aF:
	b3 = d + 12
	do = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = do
	*(*int32)(unsafe.Add(a, uint32(b3))) = as
	dp = do + 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = as
	dq = h + 28
	gG = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gG + 1
	gH = *(*int32)(unsafe.Add(a, uint32(bk)))
	gI = *(*int32)(unsafe.Add(a, _consts[29]))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b3
	at = gJ >> 15
	bl = dp
	au = gI
	P = gH
	goto aG
aH:
	dr = gK
	goto aI
aJ:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 16) != 0 {
		goto bK
	}
	b4 = au
bL:
	gO = m.G1
	if gO == 0 {
		goto bM
	}
bN:
	bm = b4
	goto aK
bK:
	m.StepsLeft = b - 1
	gM = Fn7829(m, 16796779, 11)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = d
		j = c
		k = Y
		l = at
		n = bl
		o = f
		p = au
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 16
		goto a
	}
	b4 = gM
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[29])) = b4
	goto bN
aL:
	b5 = 1
	ds = 0
	m.StepsLeft = b - 1
	gQ = Fn5346(m, x, at, P, bm, b5, ds, b5, ds)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == b5 {
		i = d
		j = c
		k = Y
		l = at
		n = bl
		o = f
		p = bm
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 17
		goto a
	}
	Z = gQ
	goto aM
aN:
	dt = Z + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = b6
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = Z
	bn = base.B2i32(f == 0)
	b7 = b6
	b8 = dt
	goto aO
aP:
	if bn != 0 {
		dB = bn
		dC = b7
		dD = b8
		cc = f
		cd = Z
		goto aV
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = T<<(uint(dv)%32) | dv
	bo = gU
	bp = du >> 15
	bq = e + 32
	b9 = du
	goto aQ
aR:
	dw = 1
	m.StepsLeft = b - 1
	gW = Fn5308(m, x, bp, bo, 60, dw, bq)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == dw {
		i = d
		j = c
		k = bo
		l = bp
		n = bq
		o = f
		p = b9
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 18
		goto a
	}
	av = gW
	goto aS
aT:
	ca = d + 12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = cb
	*(*int32)(unsafe.Add(a, uint32(ca))) = av
	dx = cb + 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = av
	dy = dx
	dz = cb
	dA = ca
	goto aU
aW:
	dE = c + 20
	g0 = *(*int32)(unsafe.Add(a, uint32(dE)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = dE
	br = g1 >> 15
	bs = g0
	goto aX
aY:
	dF = 0
	m.StepsLeft = b - 1
	g3 = Fn5305(m, x, br, bs, 18, dF, dF)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		i = d
		j = c
		k = aa
		l = br
		n = bs
		o = cc
		p = cd
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 19
		goto a
	}
	aw = g3
	goto aZ
a0:
	ce = d + 12
	dG = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = aw
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = 15
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dI
	S = ce
	bt = dH >> (uint(dI) % 32)
	bu = e + 16
	cf = dH
	bv = g6
	goto a1
a2:
	dJ = 1
	m.StepsLeft = b - 1
	g8 = Fn5308(m, x, bt, bv, 66, dJ, bu)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == dJ {
		i = S
		j = c
		k = aa
		l = bt
		n = bu
		o = cf
		p = bv
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 20
		goto a
	}
	ax = g8
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = cg
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = ax
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	hc = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	bw = hb >> 15
	ch = hc
	dK = cg
	goto a5
a6:
	dL = 1
	m.StepsLeft = b - 1
	he = Fn5308(m, x, bw, ch, 15, dL, e)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dL {
		i = S
		j = bw
		k = ch
		l = bt
		n = bu
		o = dK
		p = ax
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 21
		goto a
	}
	ay = he
	goto a7
a8:
	dM = 8
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ay+dM))) = dN
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(dN+dO))) = ay
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q+dM))) = ay
	dP = az + 28
	hh = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = hh + 1
	*(*int32)(unsafe.Add(a, uint32(ay+dO))) = Q
	m.G0 = e + 208
	goto a9
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dw, dx, dy, dz, dA, r, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, o, d, X, A, s, R, I int32
	var av, t, Y, S, ca, cb, cc, cd, ce, cf, cg, dT, dU, dV, dW, dX int32
	var dY, dZ, e, d0, d1, aw, D, ch, w, ax, Z, B, ci, d2, a8, a9 int32
	var d3, cj, ay, aa, ba, bb, ck, cl, bc, d4, cm, bd, az, be, d5, bf int32
	var cn, d6, bg, aA, d7, co, aB, bh, aC, aD, d8, aE, bi, cp, d9, cq int32
	var cr, ab, ac, ad, ea, bj, aF, aG, p, q, c, bk, eb, cs, ct, cu int32
	var aH, E, T, ec, cv, cw, ed, ee, ae, ef, bl, cx, aI, u, eg, bm int32
	var eh, ei, af, ej, cy, cz, ek, aJ, el, cA, em, en, ag, eo, bn, aK int32
	var bo, ep, cB, eq, er, ah, es, cC, bp, et, cD, bq, br, eu, cE, ev int32
	var ew, U, ex, bs, aL, ai, ey, cF, ez, eA, J, eB, cG, aM, eC, cH int32
	var eD, eE, bt, eF, bu, bv, cI, bw, eG, aN, eH, cJ, eI, eJ, cK, eK int32
	var cL, cM, K, cN, bx, eL, cO, by, cP, cQ, bz, eM, cR, L, bA, x int32
	var eN, cS, eO, eP, aj, eQ, bB, cT, eR, bC, ak, aO, eS, cU, eT, eU int32
	var eV, bD, eW, al, eX, eY, bE, aP, bF, eZ, cV, e0, e1, V, e2, bG int32
	var bH, cW, bI, z, bJ, e3, cX, cY, e4, e5, N, e6, bK, aQ, aR, e7 int32
	var aS, e8, cZ, e9, fa, am, fb, bL, c0, c1, c2, c3, an, ao, fc, fd int32
	var ap, c4, fe, c5, ff, fg, fh, fi, fj, bM, fk, fl, fm, aT, O, c6 int32
	var fn, fo, fp, fq, fr, fs, ft, aU, fu, fv, bN, y, fw, c7, bO, fx int32
	var c8, fy, fz, aV, fA, fB, fC, aW, fD, fE, c9, fF, bP, fG, aX, bQ int32
	var fH, fI, fJ, da, fK, bR, bS, bT, fL, fM, fN, fO, fP, fQ, bU, fR int32
	var fS, fT, db, fU, aY, fV, aZ, fW, fX, F, G, fY, a0, fZ, dc, dd int32
	var f0, f1, aq, f2, bV, bW, de, f3, df, f4, a1, ar, H, a2, f5, dg int32
	var f6, f7, f8, bX, f9, a3, ga, bY, dh, gb, gc, P, gd, bZ, a4, a5 int32
	var ge, di, a6, gf, dj, gg, gh, as, gi, b0, b1, dk, dl, dm, dn, b2 int32
	var b3, b4, b5, gj, do, gk, gl, W, gm, b6, b7, a7, Q, b8, gn, dp int32
	var gp, gq, at, gr, b9, dq, gs, dr, gt, gu, au, gv, ds, dt, du, dv int32
	var gw, f, g, h, i, j, k, l, n, gx, gy, gz, gA, gB, gC, v int32
	var gD, gE, gF int32
	_ = d8
	C = 0
	dw = m.G1
	if dw == 2 {
		goto g
	}
	o = l0
	d = l1
	X = l2
	A = l3
	s = l4
	R = l5
	I = l6
	av = l7
	t = l8
	Y = l9
	S = l10
	ca = C
	cb = C
	cc = C
	cd = C
	ce = C
	cf = C
	cg = C
h:
	dT = m.G1
	if dT == 2 {
		goto i
	}
	e = C
j:
	d0 = m.G1
	if d0 == 0 {
		goto k
	}
	bj = ca
	aF = cb
	aG = cc
	p = cd
	q = ce
	c = cf
	bk = cg
l:
	eb = m.G1
	if eb == 0 {
		goto m
	}
	aH = bj
	E = aG
	T = bk
n:
	ec = m.G1
	cv = 0
	if base.B2i32(ec == cv)|base.B2i32(e == cv) != 0 {
		goto o
	}
	ae = aH
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	aI = ae
	u = aF
r:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	af = aI
t:
	ej = m.G1
	if ej == 0 {
		goto u
	}
	aJ = af
v:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	ag = aJ
x:
	eo = m.G1
	if eo == 0 {
		goto y
	}
	aK = ag
	bo = T
z:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	ah = aK
B:
	es = m.G1
	if es == 0 {
		goto C
	}
	bq = ah
	br = bo
D:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	U = bq
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	aL = E
	ai = br
H:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	J = U
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	aM = aL
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
	bt = u
N:
	eF = m.G1
	if eF == 0 {
		cM = J
		K = bt
		cN = ai
		bx = I
		goto O
	}
	bu = J
	bv = bt
	cI = aM
	bw = ai
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	aN = cI
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	cK = bv
T:
	eK = m.G1
	if eK != 0 {
		goto U
	}
	cL = s
V:
	cM = bu
	K = cK
	cN = bw
	bx = cL
O:
	eL = m.G1
	if eL == 0 {
		goto W
	}
	L = cM
	bA = bx
	x = cN
X:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
	aj = K
Z:
	eQ = m.G1
	if eQ == 0 {
		goto aa
	}
	bC = s
	ak = aj
	aO = bA
ab:
	eS = m.G1
	if ak != 0 {
		goto ac
	}
	cU = 1
ad:
	if cU != 0 {
		goto ae
	}
	al = ak
af:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
	aP = bC
	bF = al
ah:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 10) != 0 {
		goto ai
	}
	V = L
aj:
	e2 = m.G1
	if e2 == 0 {
		goto ak
	}
	bI = aP
	z = bF
	bJ = aO
al:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
	N = V
an:
	e6 = m.G1
	if e6 == 0 {
		goto ao
	}
	aQ = bI
	aR = bJ
ap:
	e7 = m.G1
	if e7 == 0 {
		goto aq
	}
	aS = aQ
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 12) != 0 {
		goto as
	}
	am = N
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	c1 = aS
	c2 = aR
av:
	c3 = c1
	an = am
	ao = c2
aw:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto ax
	}
	ap = base.B2i32(t == 0)
ay:
	if ap != 0 {
		goto az
	}
	c4 = 1
aA:
	if c4 != 0 {
		goto aB
	}
	F = ap
	G = t
aC:
	fY = m.G1
	if fY == 0 {
		goto aD
	}
	a0 = d
aE:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 15) != 0 {
		goto aF
	}
	aq = an
aG:
	f2 = m.G1
	if f2 == 0 {
		goto aH
	}
	a1 = a0
	ar = aq
	H = z
	a2 = ao
aI:
	f5 = m.G1
	if ar != 0 {
		goto aJ
	}
	dg = 1
aK:
	if dg != 0 {
		goto aL
	}
	a3 = ar
aM:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(e == 17) != 0 {
		goto aN
	}
	P = a3
aO:
	gd = m.G1
	if gd == 0 {
		goto aP
	}
	a4 = a1
	a5 = a2
aQ:
	ge = m.G1
	if ge == 0 {
		goto aR
	}
	a6 = a4
aS:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 18) != 0 {
		goto aT
	}
	as = H
aU:
	gi = m.G1
	if gi == 0 {
		goto aV
	}
	dl = a6
	dm = P
	dn = a5
aW:
	b2 = dl
	b3 = dm
	b4 = as
	b5 = dn
aX:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 19) != 0 {
		goto aY
	}
	W = b3
aZ:
	gm = m.G1
	if gm == 0 {
		goto a0
	}
	a7 = b2
	Q = b4
	b8 = b5
a1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 20) != 0 {
		goto a2
	}
	at = W
a3:
	gr = m.G1
	if gr == 0 {
		goto a4
	}
	dq = b8
a5:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 21) != 0 {
		goto a6
	}
	au = p
a7:
	gv = m.G1
	if gv == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
g:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 72
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(r)+40))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+44))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+48))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+60))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+64))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+68))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = dB
	d = dS
	X = dC
	A = dD
	s = dE
	R = dF
	I = dG
	av = dH
	t = dI
	Y = dJ
	S = dK
	ca = dL
	cb = dM
	cc = dN
	cd = dO
	ce = dP
	cf = dQ
	cg = dR
	goto h
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = n
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = l
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 72
	m.StepsLeft = b
	return
i:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	e = dZ
	goto j
k:
	d1 = m.G0
	aw = d1 - 208
	m.G0 = aw
	D = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	ch = 8
	w = *(*int32)(unsafe.Add(a, uint32(X+ch)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+60)))
	Z = *(*int32)(unsafe.Add(a, uint32(ax+ch)))
	B = *(*int32)(unsafe.Add(a, uint32(d+112)))
	ci = Z + B<<2
	d2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(d2) <= uint32(w) {
		goto ba
	}
	cm = B - 8
	if uint32(B) < uint32(cm) {
		goto bb
	}
	bd = cm
bc:
	az = B
	be = ci - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = base.B2i32(uint32(az) <= uint32(bd))
	if uint32(az) <= uint32(bd) {
		bg = d5
		goto c
	}
	bf = az - 1
	cn = *(*int32)(unsafe.Add(a, uint32(be)))
	d6 = base.B2i32(uint32(w) < uint32(cn))
	if uint32(w) < uint32(cn) {
		az = bf
		be = be - 4
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bf
	ab = w
	ac = d6
	ad = bf + D
b:
	ea = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bj = ab
	aF = ac
	aG = base.B2i32(Y == 0)
	p = ad
	q = ea
	c = aw
	bk = D
	goto l
c:
	aA = aw + 200
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	aB = 0
	bh = d7 - 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(uint32(bh-aB)>>1) + aB
	aD = *(*int32)(unsafe.Add(a, uint32(co+aC<<2)))
	if w == aD {
		goto bf
	}
	d8 = base.B2i32(uint32(aD) < uint32(w))
	if uint32(aD) < uint32(w) {
		goto bg
	}
	aE = aB
bh:
	if uint32(aD) < uint32(w) {
		goto bi
	}
	bi = aC - 1
bj:
	if uint32(aE) <= uint32(bi) {
		aB = aE
		bh = bi
		goto be
	}
	cp = aE - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + D
	d9 = *(*int32)(unsafe.Add(a, uint32(co+cp<<2)))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = w - d9
bk:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+200))
	cr = cq - D
	*(*int32)(unsafe.Add(a, uint32(d+112))) = cr
	ab = cr
	ac = bg
	ad = cq
	goto b
ba:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a9 = B + 1
	if uint32(a9) < uint32(a8) {
		goto bl
	}
bm:
	ab = w
	ac = Z
	ad = B + D
	goto b
bn:
	cj = B + 9
	if uint32(cj) < uint32(a8) {
		goto bo
	}
	ay = a8
bp:
	if uint32(ay) <= uint32(a9) {
		bg = Z
		goto c
	}
	aa = B
	ba = B<<2 + Z + 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(w) < uint32(bb) {
		goto br
	}
	ck = base.B2i32(w != bb)
	if ck == 0 {
		goto bs
	}
	bc = aa + 1
	d4 = base.B2i32(bc != ay-1)
	if bc != ay-1 {
		aa = bc
		ba = ba + 4
		goto bq
	}
	bg = d4
	goto c
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(a9<<2+Z)))
	if uint32(d3) <= uint32(w) {
		goto bn
	}
	goto bm
bo:
	ay = cj
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aa
	ab = w
	ac = bb
	ad = aa + D
	goto b
bs:
	cl = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = cl
	ab = w
	ac = ck
	ad = cl + D
	goto b
bb:
	bd = 0
	goto bc
bf:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = D + aC
	goto bk
bg:
	aE = aC + 1
	goto bh
bi:
	bi = bh
	goto bj
m:
	if aG != 0 {
		bu = bj
		bv = aF
		cI = aG
		bw = bk
		goto P
	}
	cs = 1
	ct = S << (uint(cs) % 32)
	cu = ct | cs
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = cu
	aH = c + 176
	E = ct
	T = cu
	goto n
o:
	cw = 1
	m.StepsLeft = b - 1
	ed = Fn5308(m, o, p, q, 59, cw, aH)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == cw {
		f = d
		g = s
		h = t
		i = aH
		j = aF
		k = E
		l = T
		n = 0
		goto a
	}
	ae = ed
	goto p
q:
	bl = A + 12
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cx
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = s
	aI = c + 160
	u = bl
	goto r
s:
	bm = 1
	m.StepsLeft = b - 1
	eh = Fn5308(m, o, p, q, 82, bm, aI)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == bm {
		f = d
		g = s
		h = t
		i = aI
		j = u
		k = E
		l = T
		n = bm
		goto a
	}
	af = eh
	goto t
u:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = cy
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	*(*int32)(unsafe.Add(a, uint32(cy+4))) = af
	cz = s + 28
	ek = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ek + 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = T
	aJ = c + 144
	goto v
w:
	cA = 1
	m.StepsLeft = b - 1
	em = Fn5308(m, o, p, q, 59, cA, aJ)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == cA {
		f = d
		g = s
		h = t
		i = aJ
		j = u
		k = E
		l = T
		n = 2
		goto a
	}
	ag = em
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = R
	aK = c + 128
	bo = bn
	goto z
A:
	cB = 1
	m.StepsLeft = b - 1
	eq = Fn5308(m, o, p, q, 15, cB, aK)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cB {
		f = d
		g = s
		h = t
		i = aK
		j = u
		k = E
		l = bo
		n = 3
		goto a
	}
	ah = eq
	goto B
C:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ah
	bp = R + 28
	et = *(*int32)(unsafe.Add(a, uint32(bp)))
	cD = et + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cD
	bq = bp
	br = cD
	goto D
E:
	cE = 0
	m.StepsLeft = b - 1
	ev = Fn5305(m, o, p, q, 9, cE, cE)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = d
		g = s
		h = t
		i = bq
		j = u
		k = E
		l = br
		n = 4
		goto a
	}
	U = ev
	goto F
G:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = bs
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E - 1
	aL = c + 112
	ai = bs
	goto H
I:
	cF = 1
	m.StepsLeft = b - 1
	ez = Fn5308(m, o, p, q, 59, cF, aL)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cF {
		f = d
		g = s
		h = t
		i = U
		j = u
		k = aL
		l = ai
		n = 5
		goto a
	}
	J = ez
	goto J
K:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cG
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(cG+4))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	aM = c + 96
	goto L
M:
	cH = 1
	m.StepsLeft = b - 1
	eD = Fn5308(m, o, p, q, 23, cH, aM)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == cH {
		f = d
		g = s
		h = t
		i = J
		j = u
		k = aM
		l = ai
		n = 6
		goto a
	}
	bt = eD
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	aN = c + 192
	goto R
S:
	cJ = 1
	m.StepsLeft = b - 1
	eI = Fn5308(m, o, p, q, 23, cJ, aN)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == cJ {
		f = d
		g = s
		h = t
		i = bu
		j = bv
		k = aN
		l = bw
		n = 7
		goto a
	}
	cK = eI
	goto T
U:
	cL = aN
	goto V
W:
	cO = 8
	by = A + 12
	cP = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(K+cO))) = cP
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(cP+cQ))) = K
	*(*int32)(unsafe.Add(a, uint32(by))) = s
	*(*int32)(unsafe.Add(a, uint32(s+cO))) = K
	bz = bx + 28
	eM = *(*int32)(unsafe.Add(a, uint32(bz)))
	cR = eM + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = cR
	*(*int32)(unsafe.Add(a, uint32(K+cQ))) = s
	L = by
	bA = bz
	x = cR
	goto X
Y:
	cS = 0
	m.StepsLeft = b - 1
	eO = Fn5305(m, o, p, q, 18, cS, cS)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = d
		g = s
		h = t
		i = L
		j = K
		k = bA
		l = x
		n = 8
		goto a
	}
	aj = eO
	goto Z
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = bB
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	cT = bB + 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = aj
	eR = *(*int32)(unsafe.Add(a, _consts[30]))
	bC = cT
	ak = eR
	aO = bB
	goto ab
ac:
	cU = eS
	goto ad
ae:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 9) != 0 {
		goto bt
	}
	bD = ak
bu:
	eW = m.G1
	if eW == 0 {
		goto bv
	}
bw:
	al = bD
	goto af
bt:
	m.StepsLeft = b - 1
	eU = Fn7829(m, 16796779, 11)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = d
		g = bC
		h = t
		i = L
		j = ak
		k = aO
		l = x
		n = 9
		goto a
	}
	bD = eU
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[30])) = bD
	goto bw
ag:
	if al&1 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	eY = Fn7835(m, al)
	a = m.M
	b = m.StepsLeft
	bE = eY
by:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bE
	aP = c + 80
	bF = bE
	goto ah
bx:
	bE = al<<8 | 14
	goto by
ai:
	cV = 1
	m.StepsLeft = b - 1
	e0 = Fn5308(m, o, p, q, 7, cV, aP)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cV {
		f = d
		g = aP
		h = t
		i = L
		j = bF
		k = aO
		l = x
		n = 10
		goto a
	}
	V = e0
	goto aj
ak:
	bG = A + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = V
	cW = bH + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = V
	bI = cW
	z = bG
	bJ = bH
	goto al
am:
	cX = 0
	cY = 1
	m.StepsLeft = b - 1
	e4 = Fn5346(m, o, p, q, 157, 3, cX, cY, cX)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == cY {
		f = d
		g = bI
		h = t
		i = V
		j = z
		k = bJ
		l = x
		n = 11
		goto a
	}
	N = e4
	goto an
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = N
	aQ = base.B2i32(Y == 0)
	aR = bK
	goto ap
aq:
	if aQ != 0 {
		c3 = aQ
		an = N
		ao = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S<<1 + 3
	aS = c - -64
	goto ar
as:
	cZ = 1
	m.StepsLeft = b - 1
	e9 = Fn5308(m, o, p, q, 60, cZ, aS)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cZ {
		f = d
		g = aS
		h = t
		i = N
		j = z
		k = aR
		l = x
		n = 12
		goto a
	}
	am = e9
	goto at
au:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = bL
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	c0 = bL + 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = am
	c1 = c0
	c2 = bL
	goto av
ax:
	ap = c3
	goto ay
az:
	c4 = fc
	goto aA
aB:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 13) != 0 {
		goto bz
	}
	aY = ap
bA:
	fV = m.G1
	if fV != 0 {
		goto bB
	}
	aZ = S + 1
bC:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 14) != 0 {
		goto bD
	}
bE:
	F = aY
	G = aZ
	goto aC
bz:
	c5 = 0
	ff = m.G1
	if ff == 2 {
		goto bF
	}
	aT = 16796755
	O = 35
	c6 = c5
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	aU = c5
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	y = c6
bK:
	fw = m.G1
	if fw == 0 {
		goto bL
	}
	bO = aT
bM:
	fx = m.G1
	c8 = 0
	if base.B2i32(fx == c8)|base.B2i32(aU == c8) != 0 {
		goto bN
	}
bO:
	fz = m.G1
	if fz == 0 {
		goto bP
	}
	aV = bO
e:
	fA = m.G1
	if fA == 0 {
		goto bQ
	}
	aW = aV
bR:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(aU == 1) != 0 {
		goto bS
	}
	bP = aW
bT:
	fG = m.G1
	if fG == 0 {
		goto bU
	}
	aX = bP
	bQ = O
bV:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aU == 2) != 0 {
		goto bW
	}
	da = aX
bX:
	fK = m.G1
	if fK == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fU = m.G1
	if fU == 1 {
		f = d
		g = ap
		h = t
		i = an
		j = z
		k = ao
		l = x
		n = 13
		goto a
	}
	aY = db
	goto bA
bF:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	fl = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aT = fk
	O = fm
	c6 = fl
	goto bG
d:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bT
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = y
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	db = 0
	goto f
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aU = ft
	goto bI
bJ:
	fv = m.G0
	bN = fv - 32
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 1610612736
	y = bN
	goto bK
bL:
	if aT != 0 {
		aV = aT
		goto e
	}
	c7 = 17010062
	if O == 0 {
		aV = c7
		goto e
	}
	bO = c7
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bR = bO
		bS = O
		bT = 0
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = O
	fB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fB
	fC = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+30)) = uint16(fC)
	aW = y + 4
	goto bR
bS:
	m.StepsLeft = b - 1
	fE = Fn7419(m, aW)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fF = m.G1
	if fF == c9 {
		bR = aW
		bS = O
		bT = c9
		goto d
	}
	bP = fE
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bP
	aX = y + 4
	bQ = y + 30
	goto bV
bW:
	m.StepsLeft = b - 1
	fI = Fn7403(m, 18730032, aX, bQ)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bR = aX
		bS = bQ
		bT = 2
		goto d
	}
	da = fI
	goto bX
bY:
	m.G0 = y + 32
	db = da
	goto f
bB:
	aZ = t
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5511(m, o, d, X, A, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		f = d
		g = aY
		h = aZ
		i = an
		j = z
		k = ao
		l = x
		n = 14
		goto a
	}
	goto bE
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	a0 = c + 48
	goto aE
aF:
	dc = 15
	dd = 1
	m.StepsLeft = b - 1
	f0 = Fn5308(m, o, p, q, dc, dd, a0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == dd {
		f = a0
		g = F
		h = G
		i = an
		j = z
		k = ao
		l = x
		n = dc
		goto a
	}
	aq = f0
	goto aG
aH:
	bV = A + 12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = aq
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = aq
	de = R + 28
	f3 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	f4 = *(*int32)(unsafe.Add(a, _consts[31]))
	a1 = df
	ar = f4
	H = bV
	a2 = bW
	goto aI
aJ:
	dg = f5
	goto aK
aL:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 16) != 0 {
		goto bZ
	}
	bX = ar
b0:
	f9 = m.G1
	if f9 == 0 {
		goto b1
	}
b2:
	a3 = bX
	goto aM
bZ:
	m.StepsLeft = b - 1
	f7 = Fn7829(m, 16796779, 11)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = a1
		g = F
		h = G
		i = ar
		j = H
		k = a2
		l = x
		n = 16
		goto a
	}
	bX = f7
	goto b0
b1:
	*(*int32)(unsafe.Add(a, _consts[31])) = bX
	goto b2
aN:
	bY = 1
	dh = 0
	m.StepsLeft = b - 1
	gb = Fn5346(m, o, p, q, a3, bY, dh, bY, dh)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bY {
		f = a1
		g = F
		h = G
		i = a3
		j = H
		k = a2
		l = x
		n = 17
		goto a
	}
	P = gb
	goto aO
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bZ
	*(*int32)(unsafe.Add(a, uint32(H))) = P
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = P
	a4 = base.B2i32(Y == 0)
	a5 = bZ
	goto aQ
aR:
	if a4 != 0 {
		b2 = a4
		b3 = P
		b4 = H
		b5 = a5
		goto aX
	}
	di = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S<<(uint(di)%32) | di
	a6 = c + 32
	goto aS
aT:
	dj = 1
	m.StepsLeft = b - 1
	gg = Fn5308(m, o, p, q, 60, dj, a6)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == dj {
		f = a6
		g = F
		h = G
		i = P
		j = H
		k = a5
		l = x
		n = 18
		goto a
	}
	as = gg
	goto aU
aV:
	b0 = A + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = b1
	*(*int32)(unsafe.Add(a, uint32(b0))) = as
	dk = b1 + 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = as
	dl = dk
	dm = b0
	dn = b1
	goto aW
aY:
	do = 0
	m.StepsLeft = b - 1
	gk = Fn5305(m, o, p, q, 18, do, do)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = b2
		g = F
		h = G
		i = b3
		j = b4
		k = b5
		l = x
		n = 19
		goto a
	}
	W = gk
	goto aZ
a0:
	b6 = A + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(b6))) = W
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15
	a7 = c + 16
	Q = b6
	b8 = b7
	goto a1
a2:
	dp = 1
	m.StepsLeft = b - 1
	gp = Fn5308(m, o, p, q, 66, dp, a7)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == dp {
		f = a7
		g = F
		h = G
		i = W
		j = Q
		k = b8
		l = x
		n = 20
		goto a
	}
	at = gp
	goto a3
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = b9
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	dq = b9
	goto a5
a6:
	dr = 1
	m.StepsLeft = b - 1
	gt = Fn5308(m, o, p, q, 15, dr, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == dr {
		f = a7
		g = F
		h = G
		i = at
		j = Q
		k = dq
		l = x
		n = 21
		goto a
	}
	au = gt
	goto a7
a8:
	ds = 8
	dt = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(au+ds))) = dt
	du = 4
	*(*int32)(unsafe.Add(a, uint32(dt+du))) = au
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	*(*int32)(unsafe.Add(a, uint32(I+ds))) = au
	dv = av + 28
	gw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gw + 1
	*(*int32)(unsafe.Add(a, uint32(au+du))) = I
	m.G0 = c + 208
	goto a9
}
func Fn6890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h2, h3, h4, h5, h6, ee, h7, h8, ef, d, h9, ia, ib, ic, id int32
	var ie, ig, cw, ih, eg, ii, eh, a5, ij, ei, ik, il, ej, cx, ek, im int32
	var cy, a6, in, el, em, io, ip, iq, ir, is, it, iu, ac, iv, iw, ix int32
	var iy, iz, iA, iB, en, iC, eo, iD, iE, iF, ep, iG, iH, eq, er, iI int32
	var iJ, iK, iL, iM, iN, es, iO, iP, iQ, iR, iS, et, iT, a7, iU, eu int32
	var iV, ev, e, iW, iX, iY, iZ, i0, i1, K, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, ew, ag, ex, aw, ey, w, x, A, y, ez, jc, jd int32
	var je, jf, jg, jh, ji, f, jj, jk, eA, cz, eB, eC, jl, eD, eE, aH int32
	var c, ax, ay, jm, jn, eF, eG, jo, jp, jq, jr, js, cA, jt, ju, jv int32
	var a8, cB, eH, jw, jx, jy, jz, jA, jB, jC, eI, jD, jE, cC, jF, eJ int32
	var eK, jG, jH, eL, jI, jJ, jK, jL, jM, jN, jO, cD, jP, jQ, jR, eM int32
	var jS, cE, jT, jU, aI, aJ, jV, jW, jX, jY, jZ, j0, cF, j1, j2, j3 int32
	var a9, cG, cH, j4, j5, j6, j7, j8, j9, ka, kb, eN, eO, kc, kd, eP int32
	var ke, kf, kg, kh, ki, kj, kk, cI, kl, km, kn, eQ, eR, ko, cJ, kp int32
	var L, ah, cK, kq, eS, kr, ks, eT, cL, eU, kt, cM, t, ku, kv, kw int32
	var ai, kx, ky, ba, kz, kA, eV, kB, bb, eW, aK, kC, cN, kD, kE, eX int32
	var bc, kF, cO, eY, kG, kH, cP, eZ, kI, kJ, cQ, e0, kK, kL, e1, bd int32
	var kM, cR, cS, cT, cU, kN, kO, kP, kQ, kR, kS, kT, kU, be, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, e2, k3, k4, e3, k5, k6, k7, k8, k9, la int32
	var e4, lb, lc, ld, le, lf, e5, lg, e6, bf, aL, lh, li, lj, ad, lk int32
	var ll, e7, bg, bh, lm, cV, ln, lo, lp, lq, lr, az, ls, lt, lu, lv int32
	var lw, lx, cW, bi, bj, bk, e8, e9, ly, lz, lA, lB, lC, lD, lE, cX int32
	var lF, lG, cY, fa, lH, lI, lJ, bl, bm, cZ, lK, fb, fc, lL, lM, ae int32
	var lN, lO, fd, bn, bo, c0, lP, fe, ff, fg, lQ, fh, fi, fj, fk, lR int32
	var fl, lS, lT, fm, fn, fo, fp, lU, lV, lW, lX, lY, lZ, aA, l2, l3 int32
	var l4, fq, l5, aj, l6, fr, fs, bp, l7, c1, l8, l9, bq, ma, mb, br int32
	var mc, md, me, c2, bs, ft, bt, mf, bu, mg, aB, mh, mi, mj, mk, ml int32
	var aM, mm, mn, mo, mp, mq, bv, fu, fv, fw, fx, mr, ms, mt, mu, mv int32
	var mw, mx, bw, my, mz, fy, fz, fA, c3, mA, mB, aN, aO, aP, bx, mC int32
	var fB, by, mD, fC, mE, mF, aQ, mG, fD, aC, fE, mH, fF, bz, mI, mJ int32
	var fG, mK, aD, mL, c4, mM, fH, mN, mO, c5, mP, mQ, fI, mR, c6, c7 int32
	var c8, c9, mS, mT, mU, mV, mW, mX, aR, mY, mZ, m0, fJ, m1, s, m2 int32
	var bA, m3, da, fK, fL, fM, fN, D, u, B, fO, v, G, m4, fP, m5 int32
	var m6, fQ, bB, db, fR, fS, m7, aS, bC, ak, m8, fT, m9, na, nb, fU int32
	var nc, nd, fV, bD, ne, nf, ng, bE, nh, bF, ni, nj, bG, nk, fW, nl int32
	var nm, nn, no, np, fX, nq, nr, bH, fY, ns, dc, nt, nu, nv, nw, nx int32
	var ny, nz, nA, fZ, nB, nC, dd, nD, f0, nE, nF, de, nG, nH, nI, nJ int32
	var nK, nL, f1, nM, nN, nO, f2, nP, H, nQ, nR, bI, nS, f3, f4, f5 int32
	var f6, f7, f8, nT, nU, bJ, bK, df, dg, nV, nW, nX, N, al, am, f9 int32
	var nY, aT, nZ, dh, ga, gb, an, S, T, U, V, W, X, n0, n1, bL int32
	var n2, n3, n4, di, n5, gc, ao, C, ap, bM, E, O, n6, bN, n7, dj int32
	var n8, n9, oa, ob, oc, gd, od, oe, bO, ge, of, og, oh, oi, oj, ok int32
	var ol, gf, om, gg, aq, gh, on, oo, op, gi, oq, or, dk, os, gj, ot int32
	var ou, ov, ow, ox, oy, oz, gk, oA, oB, oC, gl, oD, gm, oE, oF, bP int32
	var oG, gn, oH, oI, oJ, oK, oL, gp, oM, oN, bQ, gq, oO, dl, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, gr, oX, oY, dm, oZ, gs, o0, o1, dn, o2 int32
	var o3, o4, o5, o6, o7, gt, o8, o9, pa, gu, pb, I, pc, pd, bR, pe int32
	var gv, gw, gx, gy, gz, gA, pf, pg, bS, bT, do, dp, ph, pi, pj, Y int32
	var aE, aF, gB, pk, pl, bU, pm, pn, po, dq, pp, gC, dr, gD, gE, aU int32
	var ar, as, at, aV, au, av, pq, gF, z, bV, pr, ps, gG, pt, bW, gH int32
	var aW, pu, ds, pv, pw, gI, bX, px, dt, gJ, py, pz, du, gK, pA, pB int32
	var dv, gL, pC, pD, gM, bY, pE, dw, dx, dy, dz, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, bZ, pN, pO, pP, pQ, pR, pS, pT, pU, gN, pV, pW, gO int32
	var pX, pY, pZ, p0, p1, p2, gP, p3, p4, p5, p6, p7, gQ, p8, gR, aX int32
	var b0, p9, qa, qb, gS, dA, Z, P, af, aa, F, Q, qc, gT, b1, dB int32
	var qd, qe, b2, qf, qg, qh, qi, qj, qk, gU, ql, qm, dC, b3, qn, qo int32
	var qp, qq, qr, qs, qt, dD, qu, gV, qv, qw, dE, qx, qy, gW, qz, gX int32
	var gY, qA, qB, qC, qD, qE, qF, gZ, qG, qH, qI, qJ, g0, qK, qL, b4 int32
	var qM, dF, qN, qO, qP, qQ, qR, dG, qS, qT, qU, dH, ab, g1, qV, qW int32
	var qX, qY, qZ, q0, q1, dI, q2, q3, dJ, g2, b5, q4, q5, q6, g3, q7 int32
	var q8, dK, q9, b6, ra, rb, g4, rc, g5, rd, g6, g7, re, rf, rg, rh int32
	var ri, rj, dL, rk, rl, rm, g8, rn, g9, ro, b7, ha, b8, b9, rp, hb int32
	var hc, hd, he, hf, hg, hh, hi, rq, rr, hj, ca, cb, aG, aY, aZ, a0 int32
	var a1, rs, rt, ru, rv, rw, rx, hk, ry, rz, a2, a3, rA, rB, rC, rD int32
	var rE, rF, rG, dM, rH, hl, rI, hm, hn, rJ, rK, dN, rL, cc, rM, rN int32
	var dO, rO, rP, ho, rQ, hp, rR, hq, hr, hs, rS, rT, rU, rV, rW, rX int32
	var ht, rY, rZ, r0, dP, r1, hu, r2, r3, cd, ce, r4, r5, r6, r7, r8 int32
	var r9, dQ, sa, sb, sc, cf, dR, dS, sd, se, sf, sg, sh, si, sj, sk int32
	var hv, hw, sl, sm, hx, sn, so, sp, sq, sr, ss, st, dT, su, sv, sw int32
	var hy, sx, hz, cg, ch, ci, a4, cj, ck, cl, cm, sy, dU, hA, dV, hB int32
	var dW, cn, dX, dY, sz, hC, hD, sA, sB, co, cp, dZ, sC, sD, sE, d0 int32
	var hE, d1, hF, d2, cq, d3, d4, sF, hG, hH, sG, sH, cr, cs, d5, sI int32
	var sJ, sK, hI, hJ, ct, d6, d7, d8, d9, ea, sL, sM, sN, cu, cv, sO int32
	var sP, sQ, hK, hL, eb, hM, hN, ec, hO, hP, sR, hQ, hR, sS, sT, ed int32
	var hS, sU, sV, sW, g, h, i, j, k, l, n, o, p, q, r, sX int32
	var sY, sZ, s0, s1, s2, R, s3, s4, s5, hT, hU, hV, hW, s6, hX, s7 int32
	var hY, hZ, h0, s8, s9, ta, tb, tc, td, h1, te, tf, tg int32
	_ = qy
	J = 0
	h2 = m.G1
	if h2 == 2 {
		goto X
	}
	ef = l0
	d = l1
Y:
	h9 = m.G1
	if h9 == 2 {
		goto Z
	}
	cw = J
aa:
	ih = m.G1
	if ih == 0 {
		goto ab
	}
	a5 = ef
ac:
	ij = m.G1
	if ij == 0 {
		goto ad
	}
	a6 = a5
ae:
	in = m.G1
	el = 0
	if base.B2i32(in == el)|base.B2i32(cw == el) != 0 {
		goto af
	}
	a7 = a6
ag:
	iU = m.G1
	if base.B2i32(iU == 0)&base.B2i32(a7 != 2) != 0 {
		e = a7
		goto ah
	}
	eu = a7
ai:
	iV = m.G1
	if iV != 0 {
		goto aj
	}
	ev = d
ak:
	e = ev
ah:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(cw == 1) != 0 {
		goto al
	}
	hX = e
am:
	s7 = m.G1
	if s7 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ee)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ef = h7
	d = h8
	goto Y
k:
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = h0
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + 4
	td = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = hY
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = hZ
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 8
	m.StepsLeft = b
	return 0
Z:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	cw = ig
	goto aa
ab:
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if eg&8192 != 0 {
		goto ao
	}
	ii = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eh = ii
ap:
	a5 = base.B2i32(eh != 1)
	goto ac
ao:
	eh = int32(uint32(eg)>>15) & 127
	goto ap
ad:
	if a5 != 0 {
		eu = a5
		goto ai
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if ei&8192 != 0 {
		goto aq
	}
	ik = *(*int32)(unsafe.Add(a, uint32(d+20)))
	il = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ej = ik
	cx = il
ar:
	ek = 2
	if cx == 0 {
		cy = ek
		goto l
	}
	if cx <= 0 {
		cy = ek
		goto l
	}
	im = *(*int32)(unsafe.Add(a, uint32(ej+0)))
	cy = im
l:
	a6 = cy
	goto ae
aq:
	ej = d + 12
	cx = int32(uint32(ei)>>15) & 127
	goto ar
af:
	em = 0
	io = m.G1
	if io == 2 {
		goto as
	}
	ac = a6
at:
	iv = m.G1
	if iv == 2 {
		goto au
	}
	en = em
av:
	iC = m.G1
	if iC != 0 {
		goto aw
	}
	eo = base.B2i32(ac == 0)
ax:
	iD = m.G1
	if iD == 0 {
		goto ay
	}
az:
	iF = m.G1
	ep = 0
	if base.B2i32(iF == ep)|base.B2i32(en == ep) != 0 {
		goto aA
	}
	eq = ac
aB:
	er = eq
aC:
	iI = m.G1
	if iI == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iT = m.G1
	if iT == 1 {
		hY = a6
		hZ = d
		h0 = 0
		goto k
	}
	a7 = et
	goto ag
as:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	ac = iu
	goto at
aE:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = 0
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	es = 4
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + es
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = ac
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + es
	et = 0
	goto m
au:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	en = iB
	goto av
aw:
	eo = em
	goto ax
ay:
	if eo != 0 {
		goto n
	}
	if ac&3 != 0 {
		goto n
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if iE&31 == 7 {
		er = ac
		goto aC
	}
n:
	goto az
aA:
	m.StepsLeft = b - 1
	iG = Fn5987(m, ac, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		goto aE
	}
	eq = iG
	goto aB
aD:
	et = er
	goto m
aj:
	ev = eu
	goto ak
al:
	iX = m.G1
	if iX == 2 {
		goto aF
	}
	ew = 0
	ag = e
	ex = J
	aw = J
	ey = J
	w = J
	x = J
	A = J
	y = J
	ez = J
aG:
	jc = m.G1
	if jc == 2 {
		goto aH
	}
	f = J
aI:
	jj = m.G1
	if jj == 0 {
		goto aJ
	}
	aH = ew
	c = ex
	ax = ey
	ay = ez
aK:
	jm = m.G1
	if jm == 0 {
		goto aL
	}
aM:
	jn = m.G1
	eF = 0
	if base.B2i32(jn == eF)|base.B2i32(f == eF) != 0 {
		goto aN
	}
	cE = ag
aO:
	jT = m.G1
	if jT == 0 {
		goto aP
	}
	aI = aH
	aJ = cE
aQ:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 1) != 0 {
		goto aR
	}
	cJ = ax
aS:
	kp = m.G1
	if kp == 0 {
		cg = aI
		ch = aJ
		ci = aw
		a4 = cJ
		cj = w
		ck = x
		cl = A
		cm = y
		goto d
	}
	L = aI
	ah = aJ
	cK = cJ
aT:
	kq = m.G1
	if kq == 0 {
		goto aU
	}
	t = aw
aV:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(f == 2) != 0 {
		goto aW
	}
	ai = cK
aX:
	kx = m.G1
	if kx == 0 {
		goto aY
	}
	ba = ah
aZ:
	kz = m.G1
	if kz == 0 {
		goto a0
	}
	cU = ba
a1:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 3) != 0 {
		goto a2
	}
	e6 = t
a3:
	bf = cU
	aL = e6
o:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(f == 4) != 0 {
		goto a4
	}
	ad = aL
a5:
	lk = m.G1
	if lk == 0 {
		goto a6
	}
	bg = bf
	bh = ai
a7:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(f == 5) != 0 {
		goto a8
	}
	aj = bh
a9:
	l6 = m.G1
	if l6 == 0 {
		goto ba
	}
	bp = bg
bb:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(f == 6) != 0 {
		goto bc
	}
	bq = bp
bd:
	ma = m.G1
	if ma == 0 {
		goto be
	}
	br = bq
bf:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 7) != 0 {
		goto bg
	}
bh:
	me = m.G1
	if me == 0 {
		goto bi
	}
	c2 = L
	bs = br
	ft = ad
	bt = aj
bj:
	mf = m.G1
	if mf != 0 {
		goto bk
	}
	bu = 0
bl:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(f == 8) != 0 {
		goto bm
	}
	s = A
bn:
	m2 = m.G1
	if m2 == 0 {
		goto bo
	}
	bA = c2
bp:
	m3 = m.G1
	if m3 == 0 {
		goto bq
	}
	fK = bt
	fL = x
	fM = y
br:
	fN = bA
	D = bs
	u = bu
	B = fK
	fO = w
	v = fL
	G = fM
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = m.G1
	if m4 == 0 {
		goto bt
	}
	bC = fN
	ak = fO
bu:
	m8 = m.G1
	if ak != 0 {
		goto bv
	}
	fT = 1
bw:
	if fT != 0 {
		goto bx
	}
	bD = bC
by:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(f == 10) != 0 {
		goto bz
	}
	bE = bD
bA:
	nh = m.G1
	if nh == 0 {
		goto bB
	}
	bF = bE
bC:
	ni = m.G1
	if ni == 0 {
		goto bD
	}
	bG = bF
bE:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(f == 11) != 0 {
		goto bF
	}
	H = bG
bG:
	nQ = m.G1
	if nQ == 0 {
		goto bH
	}
	bI = ak
bI:
	nS = m.G1
	if nS == 0 {
		goto bJ
	}
	bJ = H
	bK = D
	df = B
	dg = bI
bK:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(f == 12) != 0 {
		goto bL
	}
bM:
	nX = m.G1
	if nX == 0 {
		goto bN
	}
	N = bJ
	al = bK
	am = df
	f9 = dg
bO:
	nY = m.G1
	if nY == 0 {
		goto bP
	}
	gb = f9
bQ:
	an = N
	S = al
	T = u
	U = am
	V = gb
	W = v
	X = G
b:
	n0 = m.G1
	if n0 == 0 {
		goto bR
	}
	bL = an
bS:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(f == 13) != 0 {
		goto bT
	}
	di = bL
bU:
	n5 = m.G1
	if n5 == 0 {
		dA = di
		Z = S
		P = T
		af = U
		aa = V
		F = W
		Q = X
		goto bV
	}
	gc = di
	ao = S
	C = T
	ap = U
	bM = V
	E = W
	O = X
bW:
	n6 = m.G1
	if n6 != 0 {
		goto bX
	}
	bN = c + 88
bY:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(f == 14) != 0 {
		goto bZ
	}
	gm = bN
b0:
	oE = m.G1
	if oE == 0 {
		goto b1
	}
	bP = gm
b2:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(f == 15) != 0 {
		goto b3
	}
	I = bP
b4:
	pc = m.G1
	if pc == 0 {
		goto b5
	}
	bR = bM
b6:
	pe = m.G1
	if pe == 0 {
		goto b7
	}
	bS = I
	bT = ao
	do = ap
	dp = bR
b8:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(f == 16) != 0 {
		goto b9
	}
ca:
	pj = m.G1
	if pj == 0 {
		goto cb
	}
	Y = bS
	aE = bT
	aF = do
	gB = dp
cc:
	pk = m.G1
	if pk == 0 {
		goto cd
	}
	bU = gB
ce:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(f == 17) != 0 {
		goto cf
	}
	dq = bU
cg:
	pp = m.G1
	if pp == 0 {
		goto ch
	}
	gE = dq
ci:
	aU = Y
	ar = aE
	as = C
	at = aF
	aV = gE
	au = E
	av = O
c:
	pq = m.G1
	if pq == 0 {
		goto cj
	}
	z = aU
	bV = aV
ck:
	pr = m.G1
	if pr == 0 {
		goto cl
	}
	dz = bV
cm:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(f == 18) != 0 {
		goto cn
	}
	gR = z
co:
	aX = gR
	b0 = dz
p:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(f == 19) != 0 {
		goto cp
	}
	gS = aX
cq:
	dA = gS
	Z = ar
	P = as
	af = at
	aa = b0
	F = au
	Q = av
bV:
	qc = m.G1
	if qc == 0 {
		goto cr
	}
	dB = dA
cs:
	qd = m.G1
	if qd == 0 {
		goto ct
	}
	b2 = dB
cu:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(f == 20) != 0 {
		goto cv
	}
cw:
	g0 = b2
cx:
	qK = m.G1
	if qK == 0 {
		goto cy
	}
	b4 = g0
cz:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(f == 21) != 0 {
		goto cA
	}
	g9 = b4
cB:
	ro = m.G1
	if ro == 0 {
		goto cC
	}
	b8 = g9
	b9 = af
cD:
	rp = m.G1
	if rp == 0 {
		goto cE
	}
	hb = P
cF:
	hc = b8
	hd = Z
	he = hb
	hf = b9
	hg = aa
	hh = F
	hi = Q
cG:
	rq = m.G1
	if rq == 0 {
		goto cH
	}
	hj = he
cI:
	ca = hc
	cb = hd
	aG = hj
	aY = hf
	aZ = hg
	a0 = hh
	a1 = hi
q:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(f == 22) != 0 {
		goto cJ
	}
	hu = cb
cK:
	r2 = m.G1
	if r2 == 0 {
		goto cL
	}
	cd = ca
	ce = hu
cM:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(f == 23) != 0 {
		goto cN
	}
	hz = aY
cO:
	cg = cd
	ch = ce
	ci = aG
	a4 = hz
	cj = aZ
	ck = a0
	cl = s
	cm = a1
d:
	sy = m.G1
	if sy == 0 {
		goto cP
	}
	dU = cg
	hA = ch
	dV = ci
	hB = a4
	dW = cj
	cn = ck
	dX = cl
	dY = cm
cQ:
	sz = m.G1
	if sz == 0 {
		goto cR
	}
	co = dU
	cp = hA
	dZ = hB
cS:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(f == 24) != 0 {
		goto cT
	}
cU:
	sE = m.G1
	if sE == 0 {
		goto cV
	}
	d0 = co
	hE = cp
	d1 = dV
	hF = dZ
	d2 = dW
	cq = cn
	d3 = dX
	d4 = dY
cW:
	sF = m.G1
	if sF == 0 {
		goto cX
	}
	cr = d0
	cs = hE
	d5 = hF
cY:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(f == 25) != 0 {
		goto cZ
	}
c0:
	sK = m.G1
	if sK == 0 {
		goto c1
	}
	hI = cr
	hJ = cs
	ct = d1
	d6 = d5
	d7 = d2
	d8 = cq
	d9 = d3
	ea = d4
c2:
	sL = m.G1
	if sL == 0 {
		goto c3
	}
	cu = hI
	cv = hJ
c4:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(f == 26) != 0 {
		goto c5
	}
c6:
	sQ = m.G1
	if sQ == 0 {
		goto c7
	}
	hK = cu
	hL = cv
	eb = ct
	hM = d6
	hN = d7
	ec = d8
	hO = d9
	hP = ea
c8:
	sR = m.G1
	if sR == 0 {
		goto c9
	}
	ed = hL
	hS = hM
da:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(f == 27) != 0 {
		goto db
	}
dc:
	sW = m.G1
	if sW == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hW = 1
	s6 = m.G1
	if s6 == hW {
		hY = hT
		hZ = hU
		h0 = hW
		goto k
	}
	hX = hV
	goto am
aF:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 40
	i1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(K)))
	i3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(K)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = jb
	ag = i2
	ex = i3
	aw = i4
	ey = i6
	w = i5
	x = i7
	A = i8
	y = i9
	ez = ja
	goto aG
a:
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = r
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 4
	s2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = ay
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 40
	hT = g
	hU = h
	hV = 0
	goto r
aH:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	f = ji
	goto aI
aJ:
	jk = m.G0
	eA = jk - 192
	m.G0 = eA
	cz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cz&8192 != 0 {
		goto de
	}
	eC = ag + 12
	jl = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = eC
	eE = jl
df:
	aH = eD
	c = eA
	ax = cz
	ay = eE
	goto aK
de:
	eB = int32(uint32(cz) >> 15)
	eD = eB
	eE = eB & 127
	goto df
aL:
	switch ay {
	case 0:
	case 1:
		L = aH
		ah = ag
		cK = ax
		goto aT
	default:
		c2 = aH
		bs = ag
		ft = aw
		bt = ax
		goto bj
	}
	goto aM
aN:
	eG = 0
	jo = m.G1
	if jo == 2 {
		goto dg
	}
	a8 = 16972360
	cB = 4
	eH = eG
dh:
	jw = m.G1
	if jw == 2 {
		goto di
	}
	eI = eG
dj:
	jD = m.G1
	if jD == 0 {
		goto dk
	}
	cC = eH
dl:
	jF = m.G1
	eJ = 0
	if base.B2i32(jF == eJ)|base.B2i32(eI == eJ) != 0 {
		goto dm
	}
	eL = a8
dn:
	jI = m.G1
	if jI == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jS = m.G1
	if jS == 1 {
		g = e
		h = d
		i = aH
		j = ag
		k = aw
		l = ax
		n = w
		o = x
		p = A
		q = y
		r = 0
		goto a
	}
	cE = eM
	goto aO
dg:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(cA)))
	ju = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	a8 = jt
	cB = ju
	eH = jv
	goto dh
dp:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = eK
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a8
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cC
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 12
	eM = 0
	goto s
di:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	eI = jC
	goto dj
dk:
	jE = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = jE
	goto dl
dm:
	eK = 0
	m.StepsLeft = b - 1
	jG = Fn7442(m, cC, a8, cB, eK)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		goto dp
	}
	eL = jG
	goto dn
do:
	eM = eL
	goto s
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cE
	jU = *(*int32)(unsafe.Add(a, _consts[32]))
	aI = jU
	aJ = c + 96
	goto aQ
aR:
	jW = m.G1
	if jW == 2 {
		goto dq
	}
	a9 = 1
	cG = aJ
	cH = aI
dr:
	j4 = m.G1
	j5 = m.G1
	if j5 == 2 {
		goto ds
	}
	eN = 0
dt:
	if base.B2i32(j4 == 0)|base.B2i32(eN == 0) != 0 {
		goto du
	}
	eP = a9
dv:
	ke = m.G1
	if ke == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eR = 1
	ko = m.G1
	if ko == eR {
		g = e
		h = d
		i = aI
		j = aJ
		k = aw
		l = ax
		n = w
		o = x
		p = A
		q = y
		r = eR
		goto a
	}
	cJ = eQ
	goto aS
dq:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 12
	j0 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	j2 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	a9 = j1
	cG = j2
	cH = j3
	goto dr
dx:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = eO
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a9
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cH
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 12
	eQ = 0
	goto t
ds:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	eN = kb
	goto dt
du:
	eO = 0
	m.StepsLeft = b - 1
	kc = Fn5977(m, a9, cG, cH, eO)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto dx
	}
	eP = kc
	goto dv
dw:
	eQ = eP
	goto t
aU:
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eS&8192 != 0 {
		goto dy
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	ks = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	eT = kr
	cL = ks
dz:
	eU = 2
	if cL == 0 {
		cM = eU
		goto u
	}
	if cL <= 0 {
		cM = eU
		goto u
	}
	kt = *(*int32)(unsafe.Add(a, uint32(eT+0)))
	cM = kt
u:
	t = cM
	goto aV
dy:
	eT = ah + 12
	cL = int32(uint32(eS)>>15) & 127
	goto dz
aW:
	m.StepsLeft = b - 1
	kv = Fn5986(m, t, 6, 16831902, 16831639)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		g = e
		h = d
		i = L
		j = ah
		k = t
		l = cK
		n = w
		o = x
		p = A
		q = y
		r = 2
		goto a
	}
	ai = kv
	goto aX
aY:
	ky = base.B2i32(ai != 2)
	if ai != 2 {
		cg = L
		ch = ky
		ci = t
		a4 = ai
		cj = w
		ck = x
		cl = A
		cm = y
		goto d
	}
	ba = base.B2i32(t&255 == 14)
	goto aZ
a0:
	if ba != 0 {
		eW = ba
		goto v
	}
	kA = base.B2i32(t == 0)
	if t == 0 {
		cT = kA
		goto w
	}
	eV = t & 3
	if eV != 0 {
		cT = eV
		goto w
	}
	kB = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = kB&31 - 5
	switch bb {
	case 0:
		bf = bb
		aL = t
		goto o
	default:
		cT = bb
	case 15:
		eW = bb
		goto v
	}
w:
	cU = cT
	goto a1
v:
	aK = 0
	kC = m.G0
	cN = kC - 16
	if t == aK {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(t)))
	if kD&31 != 20 {
		goto e
	}
	kE = *(*int32)(unsafe.Add(a, uint32(t+16)))
	cS = kE
x:
	bf = eW
	aL = cS
	goto o
e:
	if 44799 < uint32(t) {
		goto dA
	}
	eX = 8
dB:
	bc = int32(uint32(t) >> (uint(eX) % 32))
	if bc == 0 {
		cR = aK
		goto y
	}
	kF = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(kF) <= uint32(bc) {
		cR = aK
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cO
	eY = cO + 20
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(cO+16))))
	if kG&1 == 0 {
		goto dC
	}
	cP = eY
dD:
	eZ = int32(uint32(bc) >> 9)
	kI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if uint32(kI) <= uint32(eZ) {
		bd = aK
		goto z
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(kJ+eZ<<2)))
	if cQ == 0 {
		bd = aK
		goto z
	}
	e0 = cQ + 20
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+16))))
	if kK&1 != 0 {
		goto dE
	}
	kL = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = kL
dF:
	bd = e1 + bc&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cN + 12
	if bd == 0 {
		goto dG
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	cR = kM
y:
	cS = cR
	goto x
dA:
	eX = 12
	goto dB
dC:
	kH = *(*int32)(unsafe.Add(a, uint32(eY)))
	cP = kH
	goto dD
dE:
	e1 = e0
	goto dF
dG:
	cS = 0
	goto x
a2:
	kO = m.G1
	if kO == 2 {
		goto dH
	}
	be = t
dI:
	kV = m.G1
	kW = m.G1
	if kW == 2 {
		goto dJ
	}
	e2 = 0
dK:
	if base.B2i32(kV == 0)|base.B2i32(e2 == 0) != 0 {
		goto dL
	}
	e3 = be
dM:
	k5 = m.G1
	if k5 == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lg = m.G1
	if lg == 1 {
		g = e
		h = d
		i = L
		j = cU
		k = t
		l = ai
		n = w
		o = x
		p = A
		q = y
		r = 3
		goto a
	}
	e6 = e5
	goto a3
dH:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	be = kU
	goto dI
dO:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	e4 = 4
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + e4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = be
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + e4
	e5 = 0
	goto A
dJ:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	e2 = k2
	goto dK
dL:
	m.StepsLeft = b - 1
	k3 = Fn5985(m, be, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dO
	}
	e3 = k3
	goto dM
dN:
	e5 = e3
	goto A
a4:
	m.StepsLeft = b - 1
	li = Fn6873(m, aL)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		g = e
		h = d
		i = L
		j = bf
		k = aL
		l = ai
		n = w
		o = x
		p = A
		q = y
		r = 4
		goto a
	}
	ad = li
	goto a5
a6:
	ll = *(*int32)(unsafe.Add(a, _consts[32]))
	e7 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e7
	bg = e7
	bh = ll
	goto a7
a8:
	cV = 0
	ln = m.G1
	if ln == 2 {
		goto dP
	}
	cW = bg
	bi = bh
	bj = 6
	bk = 424
	e8 = cV
	e9 = cV
dQ:
	ly = m.G1
	if ly == 2 {
		goto dR
	}
	cX = cV
dS:
	lF = m.G1
	if lF == 0 {
		goto dT
	}
	bl = cW
	bm = e8
	cZ = e9
dU:
	lK = m.G1
	fb = 0
	if base.B2i32(lK == fb)|base.B2i32(cX == fb) != 0 {
		goto dV
	}
	ae = bl
dW:
	lN = m.G1
	lO = m.G1
	if lO != 0 {
		goto dX
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if ae&3 != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bn&31 != 26 {
		goto f
	}
	if bn&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn & -131078
	ff = bn
	fg = fd
dY:
	lQ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fh = ff
	fi = fg
	fj = base.B2i32(lQ&64 == 0)
dZ:
	if fj != 0 {
		goto d0
	}
	fk = 1
d1:
	if fk != 0 {
		goto d2
	}
d3:
	lT = m.G1
	if lT == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l5 = m.G1
	if l5 == 1 {
		g = e
		h = d
		i = L
		j = bg
		k = ad
		l = bh
		n = w
		o = x
		p = A
		q = y
		r = 5
		goto a
	}
	aj = fq
	goto a9
dP:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 24
	lr = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(az)))
	lt = *(*int32)(unsafe.Add(a, uint32(az)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(az)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(az)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(az)+20))
	lx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cW = ls
	bi = lx
	bj = lt
	bk = lu
	e8 = lv
	e9 = lw
	goto dQ
C:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = fp
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = fm
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fn
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fo
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = cZ
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 24
	fq = 0
	goto B
dR:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cX = lE
	goto dS
dT:
	lG = m.G0
	cY = lG - 16
	m.G0 = cY
	fa = 12
	lH = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH+fa)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI+328)))
	bl = lJ
	bm = cY
	cZ = cY + fa
	goto dU
dV:
	fc = 1
	m.StepsLeft = b - 1
	lL = Fn4354(m, bl, bi, bj, fc, bk, cZ)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == fc {
		fm = bl
		fn = bj
		fo = bk
		fp = 0
		goto C
	}
	ae = lL
	goto dW
dX:
	fh = bj
	fi = bk
	fj = bi
	goto dZ
f:
	bo = int32(uint32(fd-12) >> 2)
	c0 = 127
	lP = base.B2i32(uint32(bo) < uint32(c0))
	if uint32(bo) < uint32(c0) {
		goto d5
	}
	fe = c0
d6:
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = fe<<19 | 1610612736
	ff = lP
	fg = bo
	goto dY
d5:
	fe = bo
	goto d6
d0:
	fk = lN
	goto d1
d2:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(cX == 1) != 0 {
		goto d7
	}
d8:
	goto d3
d7:
	m.StepsLeft = b - 1
	Fn4355(m, ae)
	a = m.M
	b = m.StepsLeft
	fl = 1
	lS = m.G1
	if lS == fl {
		fm = ae
		fn = fh
		fo = fi
		fp = fl
		goto C
	}
	goto d8
d4:
	m.G0 = bm + 16
	fq = ae
	goto B
ba:
	fr = 0
	base.MemoryFill(m, aj+12, fr, int32(408))
	fs = c + 96
	base.MemoryFill(m, fs, fr, int32(90))
	bp = fs
	goto bb
bc:
	c1 = 0
	m.StepsLeft = b - 1
	l8 = Fn6860(m, aj, ad, c1, bp, c1, c1)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		g = e
		h = d
		i = L
		j = bp
		k = ad
		l = aj
		n = w
		o = x
		p = A
		q = y
		r = 6
		goto a
	}
	bq = l8
	goto bd
be:
	mb = base.B2i32(bq == 0)
	if bq == 0 {
		cg = L
		ch = mb
		ci = ad
		a4 = aj
		cj = w
		ck = x
		cl = A
		cm = y
		goto d
	}
	br = c + 96
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn6861(m, ad, 0, br)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		g = e
		h = d
		i = L
		j = br
		k = ad
		l = aj
		n = w
		o = x
		p = A
		q = y
		r = 7
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bu = ft
	goto bl
bm:
	aB = 0
	mh = m.G1
	if mh == 2 {
		goto d9
	}
	bv = aB
	fu = aB
	fv = aB
	fw = aB
	fx = aB
ea:
	mr = m.G1
	if mr == 2 {
		goto eb
	}
	bw = aB
ec:
	my = m.G1
	if my == 0 {
		goto ed
	}
	aN = fu
	aO = fv
	aP = fw
	bx = fx
ee:
	mC = m.G1
	if mC == 0 {
		goto ef
	}
	by = bv
eg:
	mD = m.G1
	fC = 0
	if base.B2i32(mD == fC)|base.B2i32(bw == fC) != 0 {
		goto eh
	}
	aQ = aN
ei:
	mG = m.G1
	if mG == 0 {
		goto ej
	}
	aC = by
	fE = aQ
ek:
	mH = m.G1
	if mH == 0 {
		goto el
	}
	bz = fE
em:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(bw == 1) != 0 {
		goto en
	}
	aD = bz
eo:
	mL = m.G1
	if mL == 0 {
		goto ep
	}
	c4 = aO
eq:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(bw == 2) != 0 {
		goto er
	}
	c5 = aC
es:
	mP = m.G1
	if mP == 0 {
		goto et
	}
eu:
	fI = aD
ev:
	mR = m.G1
	if mR == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m1 = m.G1
	if m1 == 1 {
		g = e
		h = d
		i = c2
		j = bs
		k = bu
		l = bt
		n = w
		o = x
		p = A
		q = y
		r = 8
		goto a
	}
	s = fJ
	goto bn
d9:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(aM)))
	mn = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	mp = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bv = mm
	fu = mq
	fv = mn
	fw = mo
	fx = mp
	goto ea
g:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = c9
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = c6
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bx
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 20
	fJ = 0
	goto D
eb:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 4
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	bw = mx
	goto ec
ed:
	mz = m.G0
	fy = mz - 16
	m.G0 = fy
	fz = bv + 17
	fA = 24
	if uint32(fA) < uint32(fz) {
		goto ex
	}
	c3 = fA
ey:
	m.StepsLeft = b - 1
	mA = Fn4472(m, c3)
	a = m.M
	b = m.StepsLeft
	mB = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = base.B2i32(mA == 0)
	aO = c3
	aP = fy
	bx = mB
	goto ee
ex:
	c3 = fz
	goto ey
ef:
	if aN != 0 {
		aC = bv
		fE = aN
		goto ek
	}
	fB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = fB
	by = fB
	goto eg
eh:
	m.StepsLeft = b - 1
	mE = Fn4356(m, by, bx, 5, aO)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		c6 = by
		c7 = aN
		c8 = aO
		c9 = 0
		goto g
	}
	aQ = mE
	goto ei
ej:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+16))) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(aQ+12))) = fD
	fI = aQ
	goto ev
el:
	fF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = fF
	bz = fF
	goto em
en:
	m.StepsLeft = b - 1
	mJ = Fn4356(m, bz, bx, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fG = 1
	mK = m.G1
	if mK == fG {
		c6 = aC
		c7 = bz
		c8 = aO
		c9 = fG
		goto g
	}
	aD = mJ
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(aD+20))) = aC
	*(*int64)(unsafe.Add(a, uint32(aD+12))) = 0
	c4 = aD + 16
	goto eq
er:
	fH = 1
	m.StepsLeft = b - 1
	mN = Fn4508(m, aC, fH)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == fH {
		c6 = aC
		c7 = aD
		c8 = c4
		c9 = 2
		goto g
	}
	c5 = mN
	goto es
et:
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	mQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(mQ)
	goto eu
ew:
	m.G0 = aP + 16
	fJ = fI
	goto D
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	bA = base.B2i32(ay <= 0)
	goto bp
bq:
	if bA != 0 {
		hc = bA
		hd = bs
		he = bu
		hf = bt
		hg = w
		hh = x
		hi = y
		goto cG
	}
	da = 0
	fK = da
	fL = da
	fM = da
	goto br
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(D)))
	if fP&8192 != 0 {
		goto ez
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(D+20)))
	m6 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	fQ = m5
	bB = m6
eA:
	db = 2
	if bB == 0 {
		aS = db
		goto h
	}
	if B < 0 {
		goto eB
	}
	if bB <= B {
		aS = db
		goto h
	}
	fS = B
eC:
	m7 = *(*int32)(unsafe.Add(a, uint32(fQ+fS<<2)))
	aS = m7
h:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aS
	bC = aS
	ak = base.B2i32(B == 0)
	goto bu
ez:
	fQ = D + 12
	bB = int32(uint32(fP)>>15) & 127
	goto eA
eB:
	fR = bB + B
	if 0 <= fR {
		fS = fR
		goto eC
	}
	aS = db
	goto h
bv:
	fT = m8
	goto bw
bx:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(f == 9) != 0 {
		goto eD
	}
	fU = bC
eE:
	nc = m.G1
	if nc != 0 {
		goto eF
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fV = nd
eG:
	bD = fV
	goto by
eD:
	m.StepsLeft = b - 1
	na = Fn7522(m, s, 16777336)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		g = e
		h = d
		i = bC
		j = D
		k = u
		l = B
		n = ak
		o = v
		p = s
		q = G
		r = 9
		goto a
	}
	fU = na
	goto eE
eF:
	fV = fU
	goto eG
bz:
	m.StepsLeft = b - 1
	nf = Fn5986(m, bD, 6, 16831902, 16831639)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		g = e
		h = d
		i = bD
		j = D
		k = u
		l = B
		n = ak
		o = v
		p = s
		q = G
		r = 10
		goto a
	}
	bE = nf
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bE
	bF = base.B2i32(bE == 2)
	goto bC
bD:
	if bF != 0 {
		gc = bF
		ao = D
		C = u
		ap = B
		bM = ak
		E = v
		O = G
		goto bW
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bG = nj
	goto bE
bF:
	fW = 0
	nl = m.G1
	if nl == 2 {
		goto eH
	}
	bH = bG
	fY = fW
eI:
	ns = m.G1
	if ns != 0 {
		goto eJ
	}
	dc = 0
eK:
	nt = m.G1
	nu = m.G1
	if nu == 2 {
		goto eL
	}
	fZ = fW
eM:
	if base.B2i32(nt == 0)|base.B2i32(fZ == 0) != 0 {
		goto eN
	}
	dd = bH
eO:
	nD = m.G1
	if nD == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nP = m.G1
	if nP == 1 {
		g = e
		h = d
		i = bG
		j = D
		k = u
		l = B
		n = ak
		o = v
		p = s
		q = G
		r = 11
		goto a
	}
	H = f2
	goto bG
eQ:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = 0
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bH
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = dc
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 8
	f2 = 0
	goto E
eH:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 8
	np = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(fX)))
	nr = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	bH = nq
	fY = nr
	goto eI
eJ:
	dc = fY
	goto eK
eL:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	fZ = nA
	goto eM
eN:
	m.StepsLeft = b - 1
	nB = Fn3462(m, bH)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		goto eQ
	}
	dd = nB
	goto eO
eP:
	if dd < 0 {
		de = dc
		goto F
	}
	f0 = dd & 16777215
	nE = *(*int32)(unsafe.Add(a, _consts[12]))
	if nE <= f0 {
		de = 0
		goto F
	}
	nF = *(*int32)(unsafe.Add(a, uint32(f0<<4)+uint32(_consts[13])))
	de = nF
F:
	f2 = de
	goto E
bH:
	nR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bI = base.B2i32(nR != 1)
	goto bI
bJ:
	if bI == 0 {
		goto eR
	}
	f5 = bI
eS:
	if u == 0 {
		goto eT
	}
	f6 = base.B2i32(H == u)
	if H == u {
		an = H
		S = D
		T = u
		U = B
		V = f6
		W = v
		X = G
		goto b
	}
	f7 = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(H+f7)))
	nT = *(*int32)(unsafe.Add(a, uint32(u+f7)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nT
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f8
	nU = *(*int32)(unsafe.Add(a, _consts[3]))
	bJ = c + 80
	bK = nU
	df = f8
	dg = f6
	goto bK
eR:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+71))))
	f4 = base.B2i32(f3&1 == 0)
	if f3&1 == 0 {
		N = H
		al = D
		am = B
		f9 = f4
		goto bO
	}
	f5 = f4
	goto eS
eT:
	an = H
	S = D
	T = H
	U = B
	V = f5
	W = v
	X = G
	goto b
bL:
	m.StepsLeft = b - 1
	Fn3887(m, bK, 16814248, bJ)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		g = e
		h = d
		i = bJ
		j = bK
		k = u
		l = df
		n = dg
		o = v
		p = s
		q = G
		r = 12
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aT == 0 {
		goto eU
	}
	if aT&3 != 0 {
		goto eV
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	dh = nZ & 65536
	if dh == 0 {
		goto eW
	}
	if v == 0 {
		goto eX
	}
	ga = base.B2i32(N != v)
	if N != v {
		dU = N
		hA = al
		dV = u
		hB = am
		dW = ga
		cn = v
		dX = s
		dY = G
		goto cQ
	}
	gb = ga
	goto bQ
eU:
	an = N
	S = al
	T = u
	U = am
	V = aT
	W = v
	X = 1
	goto b
eV:
	an = N
	S = al
	T = u
	U = am
	V = aT
	W = v
	X = 1
	goto b
eW:
	an = N
	S = al
	T = u
	U = am
	V = dh
	W = v
	X = 1
	goto b
eX:
	an = N
	S = al
	T = u
	U = am
	V = dh
	W = N
	X = G
	goto b
bR:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bL = n1
	goto bS
bT:
	m.StepsLeft = b - 1
	n3 = Fn6935(m, bL, -1)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		g = e
		h = d
		i = bL
		j = S
		k = T
		l = U
		n = V
		o = W
		p = s
		q = X
		r = 13
		goto a
	}
	di = n3
	goto bU
bX:
	bN = gc
	goto bY
bZ:
	dj = 0
	n8 = m.G1
	if n8 == 2 {
		goto eY
	}
	bO = bN
	ge = dj
eZ:
	of = m.G1
	if of == 2 {
		goto e0
	}
	gf = dj
e1:
	om = m.G1
	if om == 0 {
		goto e2
	}
	aq = ge
	gh = dj
e3:
	on = m.G1
	if on == 0 {
		goto e4
	}
e5:
	op = m.G1
	gi = 0
	if base.B2i32(op == gi)|base.B2i32(gf == gi) != 0 {
		goto e6
	}
	dk = aq
e7:
	os = m.G1
	if os == 0 {
		goto e8
	}
e9:
	gj = dk
fa:
	ot = m.G1
	if ot == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oD = m.G1
	if oD == 1 {
		g = e
		h = d
		i = bN
		j = ao
		k = C
		l = ap
		n = bM
		o = E
		p = s
		q = O
		r = 14
		goto a
	}
	gm = gl
	goto b0
eY:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 8
	oc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(gd)))
	oe = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	bO = od
	ge = oe
	goto eZ
fc:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = bO
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = aq
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	gl = 0
	goto G
e0:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	gf = ol
	goto e1
e2:
	gg = *(*int32)(unsafe.Add(a, uint32(bO)))
	aq = gg
	gh = base.B2i32(gg == 0)
	goto e3
e4:
	if gh != 0 {
		goto H
	}
	if aq&3 != 0 {
		goto H
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if oo&31 == 5 {
		gj = aq
		goto fa
	}
H:
	goto e5
e6:
	m.StepsLeft = b - 1
	oq = Fn5985(m, aq, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		goto fc
	}
	dk = oq
	goto e7
e8:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dk
	goto e9
fb:
	gl = gj
	goto G
b1:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bP = oF
	goto b2
b3:
	gn = 0
	oH = m.G1
	if oH == 2 {
		goto fd
	}
	bQ = bP
	gq = gn
fe:
	oO = m.G1
	if oO != 0 {
		goto ff
	}
	dl = 0
fg:
	oP = m.G1
	oQ = m.G1
	if oQ == 2 {
		goto fh
	}
	gr = gn
fi:
	if base.B2i32(oP == 0)|base.B2i32(gr == 0) != 0 {
		goto fj
	}
	dm = bQ
fk:
	oZ = m.G1
	if oZ == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pb = m.G1
	if pb == 1 {
		g = e
		h = d
		i = bP
		j = ao
		k = C
		l = ap
		n = bM
		o = E
		p = s
		q = O
		r = 15
		goto a
	}
	I = gu
	goto b4
fm:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = 0
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bQ
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = dl
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 8
	gu = 0
	goto I
fd:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 8
	oL = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = *(*int32)(unsafe.Add(a, uint32(gp)))
	oN = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	bQ = oM
	gq = oN
	goto fe
ff:
	dl = gq
	goto fg
fh:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 4
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	gr = oW
	goto fi
fj:
	m.StepsLeft = b - 1
	oX = Fn3462(m, bQ)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto fm
	}
	dm = oX
	goto fk
fl:
	if dm < 0 {
		dn = dl
		goto J
	}
	gs = dm & 16777215
	o0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if o0 <= gs {
		dn = 0
		goto J
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(gs<<4)+uint32(_consts[13])))
	dn = o1
J:
	gu = dn
	goto I
b5:
	pd = *(*int32)(unsafe.Add(a, uint32(I+12)))
	bR = base.B2i32(pd != 1)
	goto b6
b7:
	if bR == 0 {
		goto fn
	}
	gx = bR
fo:
	if C == 0 {
		goto fp
	}
	gy = base.B2i32(I == C)
	if I == C {
		aU = I
		ar = ao
		as = C
		at = ap
		aV = gy
		au = E
		av = O
		goto c
	}
	gz = 4
	gA = *(*int32)(unsafe.Add(a, uint32(I+gz)))
	pf = *(*int32)(unsafe.Add(a, uint32(C+gz)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gA
	pg = *(*int32)(unsafe.Add(a, _consts[3]))
	bS = c + 48
	bT = pg
	do = gA
	dp = gy
	goto b8
fn:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(I+71))))
	gw = base.B2i32(gv&1 == 0)
	if gv&1 == 0 {
		Y = I
		aE = ao
		aF = ap
		gB = gw
		goto cc
	}
	gx = gw
	goto fo
fp:
	aU = I
	ar = ao
	as = I
	at = ap
	aV = gx
	au = E
	av = O
	goto c
b9:
	m.StepsLeft = b - 1
	Fn3887(m, bT, 16814248, bS)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		g = e
		h = d
		i = bS
		j = bT
		k = C
		l = do
		n = dp
		o = E
		p = s
		q = O
		r = 16
		goto a
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	pl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bU = pl
	goto ce
cf:
	m.StepsLeft = b - 1
	pn = Fn7432(m, bU)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		g = e
		h = d
		i = Y
		j = aE
		k = C
		l = aF
		n = bU
		o = E
		p = s
		q = O
		r = 17
		goto a
	}
	dq = pn
	goto cg
ch:
	gC = 0
	dr = base.B2i32(dq == gC)
	if dr == gC {
		goto fq
	}
	if E == 0 {
		goto fr
	}
	gD = base.B2i32(Y != E)
	if Y != E {
		d0 = Y
		hE = aE
		d1 = C
		hF = aF
		d2 = gD
		cq = E
		d3 = s
		d4 = O
		goto cW
	}
	gE = gD
	goto ci
fq:
	aU = Y
	ar = aE
	as = C
	at = aF
	aV = dr
	au = E
	av = 1
	goto c
fr:
	aU = Y
	ar = aE
	as = C
	at = aF
	aV = dr
	au = Y
	av = O
	goto c
cj:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	z = gF
	bV = base.B2i32(gF&255 == 14)
	goto ck
cl:
	if bV != 0 {
		gH = bV
		goto K
	}
	ps = base.B2i32(z == 0)
	if z == 0 {
		dy = ps
		goto L
	}
	gG = z & 3
	if gG != 0 {
		dy = gG
		goto L
	}
	pt = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = pt&31 - 5
	switch bW {
	case 0:
		aX = z
		b0 = bW
		goto p
	default:
		dy = bW
	case 15:
		gH = bW
		goto K
	}
L:
	dz = dy
	goto cm
K:
	aW = 0
	pu = m.G0
	ds = pu - 16
	if z == aW {
		goto i
	}
	if z&3 != 0 {
		goto i
	}
	pv = *(*int32)(unsafe.Add(a, uint32(z)))
	if pv&31 != 20 {
		goto i
	}
	pw = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dx = pw
M:
	aX = dx
	b0 = gH
	goto p
i:
	if 44799 < uint32(z) {
		goto fs
	}
	gI = 8
ft:
	bX = int32(uint32(z) >> (uint(gI) % 32))
	if bX == 0 {
		dw = aW
		goto N
	}
	px = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(px) <= uint32(bX) {
		dw = aW
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = dt
	gJ = dt + 20
	py = int32(*(*uint8)(unsafe.Add(a, uint32(dt+16))))
	if py&1 == 0 {
		goto fu
	}
	du = gJ
fv:
	gK = int32(uint32(bX) >> 9)
	pA = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(pA) <= uint32(gK) {
		bY = aW
		goto O
	}
	pB = *(*int32)(unsafe.Add(a, uint32(du+4)))
	dv = *(*int32)(unsafe.Add(a, uint32(pB+gK<<2)))
	if dv == 0 {
		bY = aW
		goto O
	}
	gL = dv + 20
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(dv+16))))
	if pC&1 != 0 {
		goto fw
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = pD
fx:
	bY = gM + bX&511<<3 + 8
O:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = ds + 12
	if bY == 0 {
		goto fy
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	dw = pE
N:
	dx = dw
	goto M
fs:
	gI = 12
	goto ft
fu:
	pz = *(*int32)(unsafe.Add(a, uint32(gJ)))
	du = pz
	goto fv
fw:
	gM = gL
	goto fx
fy:
	dx = 0
	goto M
cn:
	pG = m.G1
	if pG == 2 {
		goto fz
	}
	bZ = z
fA:
	pN = m.G1
	pO = m.G1
	if pO == 2 {
		goto fB
	}
	gN = 0
fC:
	if base.B2i32(pN == 0)|base.B2i32(gN == 0) != 0 {
		goto fD
	}
	gO = bZ
fE:
	pX = m.G1
	if pX == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	p8 = m.G1
	if p8 == 1 {
		g = e
		h = d
		i = z
		j = ar
		k = as
		l = at
		n = dz
		o = au
		p = s
		q = av
		r = 18
		goto a
	}
	gR = gQ
	goto co
fz:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	bZ = pM
	goto fA
fG:
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = 0
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	gP = 4
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + gP
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = bZ
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + gP
	gQ = 0
	goto P
fB:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	gN = pU
	goto fC
fD:
	m.StepsLeft = b - 1
	pV = Fn5985(m, bZ, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		goto fG
	}
	gO = pV
	goto fE
fF:
	gQ = gO
	goto P
cp:
	m.StepsLeft = b - 1
	qa = Fn6873(m, aX)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		g = e
		h = d
		i = aX
		j = ar
		k = as
		l = at
		n = b0
		o = au
		p = s
		q = av
		r = 19
		goto a
	}
	gS = qa
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dA
	gT = 0
	b1 = base.B2i32(P == gT)
	if b1 == gT {
		goto fH
	}
fI:
	dB = b1
	goto cs
fH:
	if Q != 0 {
		hI = b1
		hJ = Z
		ct = P
		d6 = af
		d7 = aa
		d8 = F
		d9 = s
		ea = Q
		goto c2
	}
	if F != 0 {
		hK = b1
		hL = Z
		eb = P
		hM = af
		hN = aa
		ec = F
		hO = s
		hP = Q
		goto c8
	}
	goto fI
ct:
	if af != 0 {
		g0 = dB
		goto cx
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = qe
	goto cu
cv:
	qg = m.G1
	if qg == 2 {
		goto fJ
	}
	dC = s
	b3 = b2
fK:
	qn = m.G1
	if qn == 2 {
		goto fL
	}
	dD = 0
fM:
	qu = m.G1
	gV = 0
	if base.B2i32(qu == gV)|base.B2i32(dD == gV) != 0 {
		goto fN
	}
	dE = b3
fO:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(dD == 1) != 0 {
		goto fP
	}
Q:
	qJ = m.G1
	if qJ == 1 {
		g = e
		h = d
		i = b2
		j = Z
		k = P
		l = af
		n = aa
		o = F
		p = s
		q = Q
		r = 20
		goto a
	}
	goto cw
fJ:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 8
	qk = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(gU)))
	qm = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	dC = ql
	b3 = qm
	goto fK
R:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = gY
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = dC
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = gX
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 8
	goto Q
fL:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	dD = qt
	goto fM
fN:
	m.StepsLeft = b - 1
	qv = Fn3462(m, b3)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		gX = b3
		gY = 0
		goto R
	}
	dE = qv
	goto fO
fP:
	m.StepsLeft = b - 1
	qy = Fn3491(m, dC, dE)
	a = m.M
	b = m.StepsLeft
	gW = 1
	qz = m.G1
	if qz == gW {
		gX = dE
		gY = gW
		goto R
	}
	goto Q
cy:
	qL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b4 = qL
	goto cz
cA:
	dF = 0
	qN = m.G1
	if qN == 2 {
		goto fQ
	}
	dH = s
	ab = b4
	g1 = dF
fR:
	qV = m.G1
	if qV == 2 {
		goto fS
	}
	dI = dF
fT:
	q2 = m.G1
	if q2 == 0 {
		goto fU
	}
	g2 = dF
	b5 = g1
fV:
	q4 = m.G1
	if q4 == 0 {
		goto fW
	}
fX:
	q6 = m.G1
	g3 = 0
	if base.B2i32(q6 == g3)|base.B2i32(dI == g3) != 0 {
		goto fY
	}
	dK = ab
fZ:
	q9 = m.G1
	if q9 == 0 {
		goto f0
	}
f1:
	b6 = dK
f2:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(dI == 1) != 0 {
		goto f3
	}
	g5 = b6
f4:
	rd = m.G1
	if rd == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	rn = m.G1
	if rn == 1 {
		g = e
		h = d
		i = b4
		j = Z
		k = P
		l = af
		n = aa
		o = F
		p = s
		q = Q
		r = 21
		goto a
	}
	g9 = g8
	goto cB
fQ:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 12
	qR = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(qR)))
	qS = *(*int32)(unsafe.Add(a, uint32(dG)))
	qT = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	dH = qS
	ab = qT
	g1 = qU
	goto fR
T:
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = g7
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 4
	rj = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dH
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = b5
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 12
	g8 = 0
	goto S
fS:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	dI = q1
	goto fT
fU:
	q3 = m.G0
	dJ = q3 - 16
	m.G0 = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = ab
	g2 = base.B2i32(ab == 0)
	b5 = dJ
	goto fV
fW:
	if g2 != 0 {
		goto U
	}
	if ab&3 != 0 {
		goto U
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if q5&31 == 5 {
		b6 = ab
		goto f2
	}
U:
	goto fX
fY:
	m.StepsLeft = b - 1
	q7 = Fn5985(m, ab, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		g6 = ab
		g7 = 0
		goto T
	}
	dK = q7
	goto fZ
f0:
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dK
	goto f1
f3:
	m.StepsLeft = b - 1
	rb = Fn7523(m, dH, b6)
	a = m.M
	b = m.StepsLeft
	g4 = 1
	rc = m.G1
	if rc == g4 {
		g6 = b6
		g7 = g4
		goto T
	}
	g5 = rb
	goto f4
f5:
	m.G0 = b5 + 16
	g8 = g5
	goto S
cC:
	b7 = af + 1
	ha = base.B2i32(ay != b7)
	if ay != b7 {
		fN = ha
		D = Z
		u = P
		B = b7
		fO = aa
		v = F
		G = Q
		goto bs
	}
	b8 = ha
	b9 = b7
	goto cD
cE:
	if P != 0 {
		ca = b8
		cb = Z
		aG = P
		aY = b9
		aZ = aa
		a0 = F
		a1 = Q
		goto q
	}
	if F != 0 {
		ca = b8
		cb = Z
		aG = F
		aY = b9
		aZ = aa
		a0 = F
		a1 = Q
		goto q
	}
	hb = F
	goto cF
cH:
	rr = *(*int32)(unsafe.Add(a, _consts[1]))
	hj = rr
	goto cI
cJ:
	rt = m.G1
	if rt == 2 {
		goto f6
	}
	a2 = s
	a3 = aG
f7:
	rA = m.G1
	if rA == 2 {
		goto f8
	}
	dM = 0
f9:
	rH = m.G1
	if a3 != 0 {
		goto ga
	}
	hl = 1
gb:
	if hl != 0 {
		goto gc
	}
	cc = a2
gd:
	rM = m.G1
	if rM == 0 {
		goto ge
	}
	dO = a3
gf:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(dM == 1) != 0 {
		goto gg
	}
	hp = cc
gh:
	rR = m.G1
	if rR == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r1 = m.G1
	if r1 == 1 {
		g = e
		h = d
		i = ca
		j = cb
		k = aG
		l = aY
		n = aZ
		o = a0
		p = s
		q = a1
		r = 22
		goto a
	}
	hu = dP
	goto cK
f6:
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw - 8
	rx = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(rx)))
	ry = *(*int32)(unsafe.Add(a, uint32(hk)))
	rz = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	a2 = ry
	a3 = rz
	goto f7
V:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = hs
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hq
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = hr
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 8
	dP = 0
	goto j
f8:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	dM = rG
	goto f9
ga:
	hl = rH
	goto gb
gc:
	rI = m.G1
	hm = 0
	if base.B2i32(rI == hm)|base.B2i32(dM == hm) != 0 {
		goto gj
	}
	dN = a2
gk:
	rL = m.G1
	if rL == 0 {
		goto gl
	}
	cc = dN
	goto gd
gj:
	hn = 0
	m.StepsLeft = b - 1
	rJ = Fn3491(m, a2, hn)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		hq = a2
		hr = a3
		hs = hn
		goto V
	}
	dN = rJ
	goto gk
gl:
	dP = dN
	goto j
ge:
	rN = *(*int32)(unsafe.Add(a, uint32(a3+68)))
	dO = rN & 16777215
	goto gf
gg:
	m.StepsLeft = b - 1
	rP = Fn3491(m, cc, dO)
	a = m.M
	b = m.StepsLeft
	ho = 1
	rQ = m.G1
	if rQ == ho {
		hq = cc
		hr = dO
		hs = ho
		goto V
	}
	hp = rP
	goto gh
gi:
	dP = hp
	goto j
cL:
	r3 = *(*int32)(unsafe.Add(a, _consts[32]))
	cd = r3
	ce = c + 96
	goto cM
cN:
	r5 = m.G1
	if r5 == 2 {
		goto gm
	}
	cf = 1
	dR = ce
	dS = cd
gn:
	sd = m.G1
	se = m.G1
	if se == 2 {
		goto gp
	}
	hv = 0
gq:
	if base.B2i32(sd == 0)|base.B2i32(hv == 0) != 0 {
		goto gr
	}
	hx = cf
gs:
	sn = m.G1
	if sn == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	sx = m.G1
	if sx == 1 {
		g = e
		h = d
		i = cd
		j = ce
		k = aG
		l = aY
		n = aZ
		o = a0
		p = s
		q = a1
		r = 23
		goto a
	}
	hz = hy
	goto cO
gm:
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 - 12
	r9 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = *(*int32)(unsafe.Add(a, uint32(dQ)))
	sb = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	cf = sa
	dR = sb
	dS = sc
	goto gn
gu:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = hw
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 4
	st = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = cf
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = dS
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 12
	hy = 0
	goto W
gp:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	hv = sk
	goto gq
gr:
	hw = 0
	m.StepsLeft = b - 1
	sl = Fn5977(m, cf, dR, dS, hw)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		goto gu
	}
	hx = sl
	goto gs
gt:
	hy = hx
	goto W
cP:
	m.G0 = c + 192
	hT = e
	hU = d
	hV = a4
	goto r
cR:
	hC = 4
	hD = *(*int32)(unsafe.Add(a, uint32(dU+hC)))
	sA = *(*int32)(unsafe.Add(a, uint32(cn+hC)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sA
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hD
	sB = *(*int32)(unsafe.Add(a, _consts[3]))
	co = c - -64
	cp = sB
	dZ = hD
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn3887(m, cp, 16814248, co)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		g = e
		h = d
		i = co
		j = cp
		k = dV
		l = dZ
		n = dW
		o = cn
		p = dX
		q = dY
		r = 24
		goto a
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	hG = 4
	hH = *(*int32)(unsafe.Add(a, uint32(d0+hG)))
	sG = *(*int32)(unsafe.Add(a, uint32(cq+hG)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hH
	sH = *(*int32)(unsafe.Add(a, _consts[3]))
	cr = c + 32
	cs = sH
	d5 = hH
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3887(m, cs, 16814248, cr)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		g = e
		h = d
		i = cr
		j = cs
		k = d1
		l = d5
		n = d2
		o = cq
		p = d3
		q = d4
		r = 25
		goto a
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	sM = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sM
	sN = *(*int32)(unsafe.Add(a, _consts[3]))
	cu = c + 16
	cv = sN
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn3887(m, cv, 16816460, cu)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		g = e
		h = d
		i = cu
		j = cv
		k = ct
		l = d6
		n = d7
		o = d8
		p = d9
		q = ea
		r = 26
		goto a
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	hQ = 4
	hR = *(*int32)(unsafe.Add(a, uint32(ec+hQ)))
	sS = *(*int32)(unsafe.Add(a, uint32(eb+hQ)))
	*(*int32)(unsafe.Add(a, uint32(c))) = sS
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hR
	sT = *(*int32)(unsafe.Add(a, _consts[3]))
	ed = sT
	hS = hR
	goto da
db:
	m.StepsLeft = b - 1
	Fn3887(m, ed, 16814248, c)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		g = e
		h = d
		i = hK
		j = ed
		k = eb
		l = hS
		n = hN
		o = ec
		p = hO
		q = hP
		r = 27
		goto a
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b
	return hX
}
func Fn6935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, gO, gP, gQ, gR, gS, G, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, d, B, cH, av, ao, d4, O, by, V, aY int32
	var W, X, P, Q, R, g8, g9, ha, hb, hc, hd, he, j, hf, hg, d5 int32
	var i, hh, d6, d7, aZ, hi, hj, hk, hl, hm, a0, hn, ho, hp, hq, hr int32
	var bz, d8, d9, ea, eb, hs, ht, hu, hv, hw, hx, hy, bA, hz, hA, ec int32
	var ed, ee, cI, hB, hC, a1, a2, a3, bB, hD, ef, bC, hE, eg, hF, hG int32
	var a4, hH, eh, aw, ei, hI, ej, bD, hJ, hK, ek, hL, ax, hM, cJ, hN int32
	var el, hO, hP, cK, hQ, hR, em, hS, cL, cM, cN, cO, hT, hU, hV, hW int32
	var hX, hY, a5, hZ, h0, h1, en, h2, a6, h3, h4, eo, h5, e, h6, h7 int32
	var h8, ep, h9, ia, ib, ic, id, eq, ie, ig, bE, er, ih, cP, ii, ij int32
	var ik, il, im, in, io, ip, es, iq, ir, cQ, is, et, it, iu, cR, iv int32
	var iw, ix, iy, iz, iA, eu, iB, iC, iD, ev, iE, c, iF, iG, a7, iH int32
	var ay, ew, iI, iJ, a8, ex, cS, cT, bF, iK, iL, iM, iN, iO, iP, ey int32
	var iQ, iR, cU, bG, iS, iT, iU, iV, iW, iX, iY, cV, iZ, ez, i0, i1 int32
	var cW, i2, i3, eA, i4, eB, eC, i5, i6, i7, i8, i9, ja, eD, jb, jc int32
	var jd, je, jf, jg, a9, eE, jh, ji, eF, eG, bH, cX, cY, cZ, c0, jj int32
	var eH, eI, az, aA, aB, K, ap, L, aC, aD, S, jk, eJ, jl, eK, jm int32
	var eL, jn, jo, eM, eN, c1, ba, aE, aq, bb, bI, eO, bJ, bc, eP, c2 int32
	var jp, jq, eQ, bK, c3, bL, eR, c4, eS, eT, c5, jr, bd, be, bf, aF int32
	var bg, eU, bM, ad, ar, aG, Y, ae, af, js, bN, jt, eV, ju, jv, eW int32
	var eX, eY, eZ, jw, c6, jx, e0, e1, e2, e3, ag, bO, aH, Z, ah, aI int32
	var jy, jz, jA, aJ, jB, jC, bP, jD, jE, e4, e5, e6, e7, jF, c7, c8 int32
	var e8, jG, jH, c9, jI, jJ, bQ, bR, aK, aL, jK, jL, jM, aM, jN, jO int32
	var bS, jP, jQ, jR, jS, jT, jU, jV, jW, bh, jX, jY, jZ, j0, j1, j2 int32
	var j3, e9, j4, j5, fa, j6, j7, j8, j9, ka, kb, kc, fb, kd, ke, kf int32
	var kg, kh, ki, kj, kk, fc, fd, fe, ff, kl, da, db, fg, fh, fi, bi int32
	var bj, bk, aN, bl, bm, aO, km, bT, fj, fk, kn, ko, fl, kp, kq, fm int32
	var kr, fn, aP, bU, dc, fo, fp, dd, ks, fq, fr, fs, ft, fu, fv, fw int32
	var ai, aj, ak, al, f, g, h, C, am, k, kt, fx, ku, bV, fy, kv int32
	var bW, fz, kw, de, fA, kx, aQ, bn, as, bX, D, ky, bY, kz, fB, kA int32
	var kB, kC, kD, kE, df, kF, kG, kH, dg, bo, dh, kI, kJ, kK, kL, kM int32
	var kN, kO, di, kP, kQ, bZ, kR, fC, fD, kS, kT, b0, kU, kV, dj, kW int32
	var kX, fE, kY, fF, kZ, fG, fH, fI, k0, k1, k2, k3, k4, k5, dk, k6 int32
	var k7, k8, fJ, k9, fK, fL, la, lb, b1, lc, b2, ld, fM, le, lf, fN int32
	var fO, fP, lg, F, lh, li, lj, lk, b3, ll, b4, lm, dl, ln, b5, dm int32
	var dn, lo, fQ, lp, lq, lr, ls, lt, do, lu, lv, lw, dp, bp, dq, lx int32
	var ly, lz, lA, lB, lC, lD, dr, lE, lF, b6, lG, fR, fS, lH, lI, b7 int32
	var lJ, lK, ds, lL, lM, fT, lN, fU, lO, fV, fW, fX, lP, lQ, lR, lS int32
	var lT, lU, dt, lV, lW, lX, fY, lY, fZ, du, aR, an, lZ, f0, l2, l3 int32
	var f1, l4, l5, b8, l6, l7, dv, b9, l8, l9, ma, N, mb, mc, md, ca int32
	var me, bq, br, mf, mg, mh, f2, mi, mj, f3, dw, cb, cc, mk, f4, ml int32
	var mm, dx, mn, H, cd, at, au, mo, f5, mp, mq, f6, mr, ms, ce, mt int32
	var mu, mv, mw, mx, my, f7, mz, mA, bs, bt, mB, mC, mD, mE, mF, mG int32
	var mH, dy, mI, f8, mJ, f9, ga, mK, mL, dz, mM, cf, mN, mO, dA, mP int32
	var mQ, gb, mR, gc, mS, gd, ge, gf, mT, mU, mV, mW, mX, mY, gg, mZ int32
	var m0, m1, dB, m2, dC, m3, gh, m4, m5, m6, m7, m8, gi, m9, na, cg int32
	var gj, nb, nc, nd, ne, nf, ng, nh, gk, ni, nj, gl, bu, nk, nl, dD int32
	var gm, nm, dE, gn, dF, nn, gp, no, np, dG, nq, nr, ns, nt, nu, nv int32
	var nw, gq, nx, ny, nz, gr, nA, ch, nB, ci, gs, nC, nD, nE, nF, nG int32
	var aS, nH, nI, nJ, nK, nL, nM, bv, dH, cj, dI, gt, gu, nN, nO, nP int32
	var nQ, nR, nS, nT, dJ, nU, nV, aT, ck, cl, dK, nW, gv, gw, nX, nY int32
	var dL, nZ, n0, dM, n1, n2, gx, n3, gy, n4, gz, gA, gB, n5, n6, n7 int32
	var n8, n9, oa, aU, ob, oc, od, gC, oe, E, of, gD, og, oh, dN, gE int32
	var oi, gF, cm, aa, cn, T, oj, ok, ol, aV, om, aW, dO, on, gG, dP int32
	var oo, co, ab, aX, ac, op, oq, or, cp, os, ot, ou, U, ov, ow, ox int32
	var cq, oy, cr, bw, oz, oA, oB, oC, oD, cs, ct, oE, gH, oF, oG, dQ int32
	var dR, dS, oH, oI, oJ, dT, dU, dV, dW, dX, bx, dY, dZ, oK, oL, oM int32
	var oN, oO, oP, gI, oQ, oR, d0, cu, oS, oT, oU, oV, oW, oX, oY, d1 int32
	var oZ, gJ, o0, o1, d2, o2, o3, gK, o4, gL, gM, o5, o6, o7, o8, o9 int32
	var pa, gN, pb, pc, pd, pe, pf, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, pg, ph, d3, pi, pj, pk, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, pl, pm, pn, po, pp, pq, I, pr int32
	var ps, pt int32
	_, _, _, _ = i3, oF, oI, o3
	J = 0
	gO = m.G1
	if gO == 2 {
		goto G
	}
	d = l0
	B = l1
	cH = J
	av = J
	ao = J
	d4 = J
	O = J
	by = J
	V = J
	aY = J
	W = J
	X = J
	P = J
	Q = J
	R = J
H:
	g8 = m.G1
	if g8 == 2 {
		goto I
	}
	j = J
J:
	hf = m.G1
	if hf == 0 {
		goto K
	}
	i = d4
L:
	hh = m.G1
	d6 = 0
	if base.B2i32(hh == d6)|base.B2i32(j == d6) != 0 {
		goto M
	}
	a6 = cH
N:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	e = by
P:
	h6 = m.G1
	if h6 == 0 {
		goto Q
	}
R:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
	c = aY
T:
	iF = m.G1
	if iF == 0 {
		goto U
	}
	a7 = a6
V:
	iH = m.G1
	if iH == 0 {
		goto W
	}
	cS = a7
	cT = av
	bF = ao
X:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(j == 3) != 0 {
		goto Y
	}
Z:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	bH = cS
	cX = cT
	cY = V
	cZ = W
	c0 = X
ab:
	jj = m.G1
	if jj == 0 {
		goto ac
	}
	eH = R
ad:
	eI = bH
	az = cX
	aA = bF
	aB = O
	K = cY
	ap = cZ
	L = c0
	aC = P
	aD = Q
	S = eH
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = m.G1
	if jk == 0 {
		goto af
	}
	bM = eI
	ad = az
	ar = aA
	aG = aB
	Y = ap
	ae = aC
	af = aD
ag:
	js = m.G1
	if js == 0 {
		goto ah
	}
	bN = bM
ai:
	jt = m.G1
	if jt == 0 {
		goto aj
	}
	ag = bN
	bO = ar
	aH = aG
	Z = K
	ah = L
	aI = S
ak:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 4) != 0 {
		goto al
	}
	aJ = ad
am:
	jB = m.G1
	if jB == 0 {
		goto an
	}
	bQ = aJ
	bR = bO
	aK = aH
	aL = aI
ao:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	aM = bQ
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	bS = bR
as:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(j == 6) != 0 {
		goto at
	}
au:
	kj = m.G1
	if kj == 0 {
		goto av
	}
	fh = ag
	fi = bS
aw:
	bi = fh
	bj = aM
	bk = fi
	aN = aK
	bl = Z
	bm = ah
	aO = aL
c:
	km = m.G1
	if km == 0 {
		goto ax
	}
	fn = bi
	aP = bj
	bU = bk
	dc = aN
	fo = bl
	fp = bm
	dd = aO
ay:
	ks = m.G1
	if ks == 0 {
		goto az
	}
	fu = fn
	fv = fo
	fw = fp
aA:
	ai = fu
	aj = aP
	ak = bU
	al = dc
	f = fv
	g = Y
	h = fw
	C = ae
	am = af
	k = dd
b:
	kt = m.G1
	if kt == 0 {
		goto aB
	}
	aQ = ai
	bn = aj
	as = ak
	bX = al
	D = am
aC:
	ky = m.G1
	if ky == 0 {
		goto aD
	}
	bY = bX
aE:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(j == 7) != 0 {
		goto aF
	}
	fK = bY
aG:
	fL = fK
aH:
	la = m.G1
	if la == 0 {
		goto aI
	}
	b1 = fL
aJ:
	lc = m.G1
	if lc == 0 {
		goto aK
	}
	b2 = b1
aL:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(j == 8) != 0 {
		goto aM
	}
	fN = b2
aN:
	fO = fN
aO:
	fP = 7
	lg = m.G1
	if lg != 0 {
		goto aP
	}
	F = base.B2i32(g&fP == fP)
aQ:
	lh = m.G1
	if lh == 0 {
		goto aR
	}
	b5 = aQ
	dm = bn
	dn = as
aS:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	fZ = b5
aU:
	du = fZ
	aR = dm
	an = dn
aV:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(j == 10) != 0 {
		goto aW
	}
	f1 = du
aX:
	l4 = m.G1
	if l4 == 0 {
		goto aY
	}
	b8 = f1
aZ:
	l6 = m.G1
	if l6 == 0 {
		goto a0
	}
	b9 = b8
a1:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(j == 11) != 0 {
		goto a2
	}
	N = aR
a3:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(j == 12) != 0 {
		goto a4
	}
a5:
	md = m.G1
	if md != 0 {
		goto a6
	}
	ca = base.B2i32(h <= N)
a7:
	me = m.G1
	if me == 0 {
		goto a8
	}
	bq = ca
	br = an
a9:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
bb:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(j == 14) != 0 {
		goto bc
	}
	f3 = B
bd:
	dw = f3
	cb = bq
	cc = br
be:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(j == 15) != 0 {
		goto bf
	}
	dx = dw
bg:
	mn = m.G1
	if mn == 0 {
		dT = dx
		dU = cb
		dV = N
		dW = cc
		dX = F
		bx = e
		dY = C
		dZ = D
		goto bh
	}
	H = dx
	cd = cb
	at = N
	au = cc
j:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(j == 16) != 0 {
		goto bi
	}
	f6 = cd
bj:
	mr = m.G1
	if mr == 0 {
		goto bk
	}
	ce = f6
bl:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(j == 17) != 0 {
		goto bm
	}
	dC = ce
bn:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(j == 18) != 0 {
		goto bo
	}
	ch = dC
bp:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(j == 19) != 0 {
		goto bq
	}
	E = e
br:
	of = m.G1
	if of == 0 {
		goto bs
	}
	cm = ch
	aa = at
	cn = au
	T = C
bt:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(j == 20) != 0 {
		goto bu
	}
	aV = cm
bv:
	om = m.G1
	if om == 0 {
		goto bw
	}
	co = aV
	ab = cn
	aX = F
	ac = D
bx:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(j == 21) != 0 {
		goto by
	}
	cp = co
bz:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(j == 22) != 0 {
		goto bA
	}
	U = aa
bB:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(j == 23) != 0 {
		goto bC
	}
bD:
	ox = m.G1
	if ox != 0 {
		goto bE
	}
	cq = base.B2i32(h <= U)
bF:
	oy = m.G1
	if oy == 0 {
		goto bG
	}
	cr = cq
	bw = aX
bH:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(j == 24) != 0 {
		goto bI
	}
bJ:
	oB = m.G1
	if oB == 0 {
		goto bK
	}
	cs = H
	ct = cr
bL:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(j == 25) != 0 {
		goto bM
	}
bN:
	dQ = cs
	dR = ct
	dS = bw
bO:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(j == 26) != 0 {
		goto bP
	}
bQ:
	dT = dQ
	dU = dR
	dV = U
	dW = ab
	dX = dS
	bx = E
	dY = T
	dZ = ac
bh:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(j == 27) != 0 {
		goto bR
	}
bS:
	pf = m.G1
	if pf == 0 {
		goto bT
	}
	cv = dT
	cw = dU
	cx = dV
	cy = dW
	cz = dX
	cA = bx
	cB = f
	cC = g
	cD = h
	cE = dY
	cF = dZ
	cG = k
e:
	pg = m.G1
	if pg == 0 {
		goto bU
	}
	d3 = d
bV:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(j == 28) != 0 {
		goto bW
	}
bX:
	pk = m.G1
	if pk == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 60
	gS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(G)))
	gU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = gT
	B = g7
	cH = gU
	av = gV
	ao = gW
	d4 = gX
	O = gY
	by = gZ
	V = g0
	aY = g1
	W = g2
	X = g3
	P = g4
	Q = g5
	R = g6
	goto H
a:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = A
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = z
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 60
	m.StepsLeft = b
	return 0
I:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	j = he
	goto J
K:
	hg = m.G0
	d5 = hg - 128
	m.G0 = d5
	i = d5
	goto L
M:
	d7 = 2
	aZ = 0
	hi = m.G1
	if hi == d7 {
		goto bZ
	}
	bz = d7
	d8 = aZ
	d9 = aZ
	ea = aZ
	eb = aZ
b0:
	hs = m.G1
	if hs == 2 {
		goto b1
	}
	bA = aZ
b2:
	hz = m.G1
	if hz == 0 {
		goto b3
	}
	a1 = d8
	a2 = d9
	a3 = ea
	bB = eb
b4:
	hD = m.G1
	if hD == 0 {
		goto b5
	}
	bC = bz
b6:
	hE = m.G1
	eg = 0
	if base.B2i32(hE == eg)|base.B2i32(bA == eg) != 0 {
		goto b7
	}
	a4 = a1
b8:
	hH = m.G1
	if hH == 0 {
		goto b9
	}
	aw = bC
	ei = a4
ca:
	hI = m.G1
	if hI == 0 {
		goto cb
	}
	bD = ei
cc:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bA == 1) != 0 {
		goto cd
	}
	ax = bD
ce:
	hM = m.G1
	if hM == 0 {
		goto cf
	}
	cJ = a2
cg:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(bA == 2) != 0 {
		goto ch
	}
	cK = aw
ci:
	hQ = m.G1
	if hQ == 0 {
		goto cj
	}
ck:
	em = ax
cl:
	hS = m.G1
	if hS == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h2 = m.G1
	if h2 == 1 {
		l = d
		n = B
		o = cH
		p = av
		q = ao
		r = O
		s = by
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 0
		goto a
	}
	a6 = en
	goto N
bZ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 20
	hm = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)))
	ho = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	hr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bz = hn
	d8 = hr
	d9 = ho
	ea = hp
	eb = hq
	goto b0
f:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cO
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cL
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = bB
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 20
	en = 0
	goto k
b1:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bA = hy
	goto b2
b3:
	hA = m.G0
	ec = hA - 16
	m.G0 = ec
	ed = bz + 17
	ee = 24
	if uint32(ee) < uint32(ed) {
		goto cn
	}
	cI = ee
co:
	m.StepsLeft = b - 1
	hB = Fn4472(m, cI)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = base.B2i32(hB == 0)
	a2 = cI
	a3 = ec
	bB = hC
	goto b4
cn:
	cI = ed
	goto co
b5:
	if a1 != 0 {
		aw = bz
		ei = a1
		goto ca
	}
	ef = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ef
	bC = ef
	goto b6
b7:
	m.StepsLeft = b - 1
	hF = Fn4356(m, bC, bB, 5, a2)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		cL = bC
		cM = a1
		cN = a2
		cO = 0
		goto f
	}
	a4 = hF
	goto b8
b9:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+16))) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = eh
	em = a4
	goto cl
cb:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ej
	bD = ej
	goto cc
cd:
	m.StepsLeft = b - 1
	hK = Fn4356(m, bD, bB, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ek = 1
	hL = m.G1
	if hL == ek {
		cL = aw
		cM = bD
		cN = a2
		cO = ek
		goto f
	}
	ax = hK
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	cJ = ax + 16
	goto cg
ch:
	el = 1
	m.StepsLeft = b - 1
	hO = Fn4508(m, aw, el)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == el {
		cL = aw
		cM = ax
		cN = cJ
		cO = 2
		goto f
	}
	cK = hO
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	hR = 0
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(hR)
	goto ck
cm:
	m.G0 = a3 + 16
	en = em
	goto k
O:
	m.StepsLeft = b - 1
	h4 = Fn7455(m, a6, 16937932, 2)
	a = m.M
	b = m.StepsLeft
	eo = 1
	h5 = m.G1
	if h5 == eo {
		l = d
		n = B
		o = a6
		p = av
		q = ao
		r = O
		s = by
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = eo
		goto a
	}
	e = h4
	goto P
Q:
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(h7)
	goto R
S:
	ep = 0
	h9 = m.G1
	if h9 == 2 {
		goto cp
	}
	bE = d
	er = ep
cq:
	ih = m.G1
	if ih != 0 {
		goto cr
	}
	cP = 0
cs:
	ii = m.G1
	ij = m.G1
	if ij == 2 {
		goto ct
	}
	es = ep
cu:
	if base.B2i32(ii == 0)|base.B2i32(es == 0) != 0 {
		goto cv
	}
	cQ = bE
cw:
	is = m.G1
	if is == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iE = m.G1
	if iE == 1 {
		l = d
		n = B
		o = a6
		p = av
		q = ao
		r = O
		s = e
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 2
		goto a
	}
	c = ev
	goto T
cy:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = cP
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	ev = 0
	goto l
cp:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 8
	id = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(eq)))
	ig = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bE = ie
	er = ig
	goto cq
cr:
	cP = er
	goto cs
ct:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	es = ip
	goto cu
cv:
	m.StepsLeft = b - 1
	iq = Fn3462(m, bE)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		goto cy
	}
	cQ = iq
	goto cw
cx:
	if cQ < 0 {
		cR = cP
		goto m
	}
	et = cQ & 16777215
	it = *(*int32)(unsafe.Add(a, _consts[12]))
	if it <= et {
		cR = 0
		goto m
	}
	iu = *(*int32)(unsafe.Add(a, uint32(et<<4)+uint32(_consts[13])))
	cR = iu
m:
	ev = cR
	goto l
U:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a7 = base.B2i32(iG&2 == 0)
	goto V
W:
	if a7 != 0 {
		cv = B
		cw = a7
		cx = av
		cy = ao
		cz = O
		cA = e
		cB = V
		cC = W
		cD = X
		cE = P
		cF = Q
		cG = R
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		cv = B
		cw = a7
		cx = ay
		cy = ao
		cz = O
		cA = e
		cB = V
		cC = W
		cD = X
		cE = P
		cF = Q
		cG = R
		goto e
	}
	ew = ay + 16
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if iI&32 != 0 {
		goto cz
	}
	a8 = ew
cA:
	ex = base.B2i32(a8 == 0)
	if a8 == 0 {
		cv = B
		cw = ex
		cx = ay
		cy = a8
		cz = O
		cA = e
		cB = V
		cC = W
		cD = X
		cE = P
		cF = Q
		cG = R
		goto e
	}
	cS = ex
	cT = ay
	bF = a8
	goto X
cz:
	iJ = *(*int32)(unsafe.Add(a, uint32(ew)))
	a8 = iJ
	goto cA
Y:
	iL = m.G1
	if iL == 2 {
		goto cB
	}
	cU = e
	bG = d
cC:
	iS = m.G1
	if iS == 2 {
		goto cD
	}
	cV = 0
cE:
	iZ = m.G1
	ez = 0
	if base.B2i32(iZ == ez)|base.B2i32(cV == ez) != 0 {
		goto cF
	}
	cW = bG
cG:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cV == 1) != 0 {
		goto cH
	}
n:
	je = m.G1
	if je == 1 {
		l = d
		n = B
		o = cS
		p = cT
		q = bF
		r = O
		s = e
		t = V
		u = c
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 3
		goto a
	}
	goto Z
cB:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	iR = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	cU = iQ
	bG = iR
	goto cC
o:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = eC
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cU
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = eB
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	goto n
cD:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	cV = iY
	goto cE
cF:
	m.StepsLeft = b - 1
	i0 = Fn3462(m, bG)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		eB = bG
		eC = 0
		goto o
	}
	cW = i0
	goto cG
cH:
	m.StepsLeft = b - 1
	i3 = Fn3491(m, cU, cW)
	a = m.M
	b = m.StepsLeft
	eA = 1
	i4 = m.G1
	if i4 == eA {
		eB = cW
		eC = eA
		goto o
	}
	goto n
aa:
	jg = *(*int32)(unsafe.Add(a, uint32(d+72)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = a9
	eE = a9 + 16
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if jh&32 != 0 {
		goto cI
	}
	eF = eE
cJ:
	eG = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bH = base.B2i32(eG < 4)
	cX = a9
	cY = eF
	cZ = jg
	c0 = eG
	goto ab
cI:
	ji = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = ji
	goto cJ
ac:
	if bH != 0 {
		ai = bH
		aj = cX
		ak = bF
		al = O
		f = cY
		g = cZ
		h = c0
		C = P
		am = Q
		k = R
		goto b
	}
	eH = c + 12
	goto ad
af:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	jl = base.B2i32(eJ != 40)
	if eJ != 40 {
		ai = jl
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	jm = base.B2i32(eK != 63)
	if eK != 63 {
		ai = jm
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(S)))
	jn = base.B2i32(eL != 1)
	if eL != 1 {
		ai = jn
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	eM = jo & 1
	if eM != 0 {
		ai = eM
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eN = 2
	c1 = K + 3
	ba = L - eN
	aE = K + eN
	aq = ap
	bb = L - 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch bI - 97 {
	case 0, 3, 20:
		goto cL
	default:
	case 8:
		eO = 1
		goto p
	case 12:
		goto cM
	case 23:
		goto cN
	}
	if uint32(ba) < 2 {
		goto cO
	}
	if bI != 45 {
		bd = ba
		be = aE
		bf = aq
		aF = bI
		bg = bb
		goto d
	}
	eQ = K + L
	bK = c1
	c3 = aq
	bL = bb
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	switch eR - 105 {
	case 0:
		c4 = -2
		goto g
	default:
	case 4:
		goto cQ
	case 15:
		goto cR
	}
	bd = bL - 2
	be = bK
	bf = c3
	aF = eR
	bg = bL
d:
	eU = aF & 255
	bM = eU
	ad = bd
	ar = be
	aG = base.B2i32(eU == 41)
	Y = bf
	ae = aF
	af = bg
	goto ag
cS:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	bd = 0
	be = c2
	bf = bJ
	aF = jp
	bg = eP
	goto d
h:
	bc = 1
	eP = bb - bc
	c2 = aE + bc
	if bc < ba {
		c1 = c1 + bc
		ba = ba - bc
		aE = c2
		aq = bJ
		bb = eP
		goto cK
	}
	goto cS
cL:
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(bI)
	bJ = aq
	goto h
p:
	bJ = eO | aq
	goto h
cM:
	eO = 4
	goto p
cN:
	bJ = aq | 2
	goto h
cO:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bd = 1
	be = aE
	bf = aq
	aF = jq
	bg = bb
	goto d
cT:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	bd = 0
	be = eQ
	bf = eT
	aF = jr
	bg = c5
	goto d
g:
	eS = 1
	eT = c4 & c3
	c5 = bL - eS
	if 2 < uint32(c5) {
		bK = bK + eS
		c3 = eT
		bL = c5
		goto cP
	}
	goto cT
cQ:
	c4 = -5
	goto g
cR:
	c4 = -3
	goto g
ah:
	if aG != 0 {
		fn = bM
		aP = ad
		bU = ar
		dc = aG
		fo = K
		fp = L
		dd = S
		goto ay
	}
	bN = base.B2i32(bM != 58)
	goto ai
aj:
	if bN != 0 {
		bi = bN
		bj = ad
		bk = ar
		aN = aG
		bl = K
		bm = L
		aO = S
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ar-1))))
	ju = base.B2i32(eV != 41)
	if eV != 41 {
		bi = ju
		bj = ad
		bk = ar
		aN = aG
		bl = K
		bm = L
		aO = S
		goto c
	}
	jv = m.G0
	eW = *(*int32)(unsafe.Add(a, _consts[36]))
	if eW != 0 {
		c6 = eW
		goto q
	}
	eX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(jv-16)+12)) = eX
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(eX+28)))
	if eZ == eY {
		c6 = eY
		goto q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	c6 = jw
q:
	jx = *(*int32)(unsafe.Add(a, uint32(c6+312)))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = e0
	e1 = i + 16
	base.MemoryFill(m, e1, e0, int32(90))
	e2 = ar + 1
	e3 = ad - 2
	ag = jx
	bO = e1
	aH = i + 112
	Z = e2
	ah = e3
	aI = e2 + e3
	goto ak
al:
	m.StepsLeft = b - 1
	jz = Fn6840(m, Z, aI, c, aH, bO, Y)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		l = d
		n = B
		o = ag
		p = ad
		q = bO
		r = aH
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aI
		A = 4
		goto a
	}
	aJ = jz
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aJ
	jC = base.B2i32(aJ == 2)
	if aJ == 2 {
		bi = ag
		bj = aJ
		bk = jC
		aN = aH
		bl = Z
		bm = ah
		aO = aI
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bP != 0 {
		goto cU
	}
cV:
	jE = m.G0
	e4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e4 != 0 {
		c7 = e4
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(jE-16)+12)) = e5
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	if e7 == e6 {
		c7 = e6
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	c7 = jF
r:
	*(*int32)(unsafe.Add(a, uint32(c7+312))) = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e8 = c8 + 16
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if jG&32 != 0 {
		goto cW
	}
	c9 = e8
cX:
	jI = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	jJ = *(*int32)(unsafe.Add(a, _consts[37]))
	bQ = c9
	bR = jJ
	aK = jI + c9
	aL = i + 116
	goto ao
cU:
	jD = base.B2i32(bP != c)
	if bP != c {
		bi = ag
		bj = bP
		bk = jD
		aN = aH
		bl = Z
		bm = ah
		aO = aI
		goto c
	}
	goto cV
cW:
	jH = *(*int32)(unsafe.Add(a, uint32(e8)))
	c9 = jH
	goto cX
ap:
	m.StepsLeft = b - 1
	jL = Fn6987(m, aL, bQ, aK, Y, c, bR, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		l = d
		n = B
		o = ag
		p = bQ
		q = bR
		r = aK
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aL
		A = 5
		goto a
	}
	aM = jL
	goto aq
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(i)+116))
	bS = jO
	goto as
at:
	jQ = m.G1
	if jQ == 2 {
		goto cY
	}
	bh = bS
cZ:
	jX = m.G1
	if jX == 2 {
		goto c0
	}
	e9 = 0
c1:
	j4 = m.G1
	if j4|bh != 0 {
		goto c2
	}
s:
	ki = m.G1
	if ki == 1 {
		l = d
		n = B
		o = ag
		p = aM
		q = bS
		r = aK
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aL
		A = 6
		goto a
	}
	goto au
cY:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	bh = jW
	goto cZ
c3:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = 0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fb = 4
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + fb
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = bh
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + fb
	goto s
c0:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	e9 = j3
	goto c1
c2:
	j5 = m.G1
	fa = 0
	if base.B2i32(j5 == fa)|base.B2i32(e9 == fa) != 0 {
		goto c4
	}
c5:
	j7 = m.G1
	if j7 == 0 {
		goto c6
	}
c7:
	goto s
c4:
	m.StepsLeft = b - 1
	Fn6950(m, bh)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c3
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn9752(m, bh)
	a = m.M
	b = m.StepsLeft
	goto c7
av:
	kk = m.G0
	fc = *(*int32)(unsafe.Add(a, _consts[36]))
	if fc != 0 {
		da = fc
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(kk-16)+12)) = fd
	fe = 0
	ff = *(*int32)(unsafe.Add(a, uint32(fd+28)))
	if ff == fe {
		da = fe
		goto t
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ff+12)))
	da = kl
t:
	db = da + 312
	*(*int32)(unsafe.Add(a, uint32(db))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	fg = base.B2i32(aM == 0)
	if aM == 0 {
		ai = fg
		aj = aM
		ak = db
		al = aK
		f = Z
		g = Y
		h = ah
		C = ae
		am = af
		k = aL
		goto b
	}
	fh = fg
	fi = db
	goto aw
ax:
	bT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fj = bT + 16
	fk = d + 72
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	if kn&32 != 0 {
		goto c8
	}
	fl = fj
c9:
	kp = *(*int32)(unsafe.Add(a, uint32(fk)))
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(kq)
	fm = bT + 12
	kr = *(*int32)(unsafe.Add(a, uint32(fm)))
	ai = fm
	aj = bT
	ak = fk
	al = aN
	f = fl
	g = kp
	h = kr
	C = ae
	am = af
	k = aO
	goto b
c8:
	ko = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = ko
	goto c9
az:
	fq = 1
	fr = bU + fq
	fs = aP - fq
	ft = base.B2i32(4 < aP)
	if 4 < aP {
		eI = ft
		az = aP
		aA = bU
		aB = dc
		K = fr
		ap = Y
		L = fs
		aC = ae
		aD = af
		S = dd
		goto ae
	}
	fu = ft
	fv = fr
	fw = fs
	goto aA
aB:
	fx = g & 4
	if fx != 0 {
		goto da
	}
	bV = i + 16
db:
	fy = g & 1
	if fy != 0 {
		goto dc
	}
	bW = bV
dd:
	fz = g & 2
	if fz != 0 {
		goto de
	}
	de = bW
df:
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(fA)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aQ = fy
	bn = de
	as = fx
	bX = base.B2i32(kx == fA)
	D = fz
	goto aC
da:
	ku = 109
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ku)
	bV = i + 17
	goto db
dc:
	kv = 105
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(kv)
	bW = bV + 1
	goto dd
de:
	kw = 120
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(kw)
	de = bW + 1
	goto df
aD:
	if bX != 0 {
		fL = bX
		goto aH
	}
	bY = i + 16
	goto aE
aF:
	fB = 0
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	dg = e
	bo = bY
	dh = fB
dh:
	kI = m.G1
	if kI == 2 {
		goto di
	}
	di = fB
dj:
	kP = m.G1
	if kP == 0 {
		goto dk
	}
	bZ = dg
dl:
	kR = m.G1
	fC = 0
	if base.B2i32(kR == fC)|base.B2i32(di == fC) != 0 {
		goto dm
	}
dn:
	kT = m.G1
	if kT == 0 {
		goto do
	}
	b0 = bZ
dp:
	kU = m.G1
	if kU == 0 {
		goto dq
	}
	dj = dh
dr:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(di == 1) != 0 {
		goto ds
	}
	fF = b0
dt:
	kZ = m.G1
	if kZ == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k9 = m.G1
	if k9 == 1 {
		l = d
		n = B
		o = aQ
		p = bn
		q = as
		r = bY
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 7
		goto a
	}
	fK = fJ
	goto aG
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(df)))
	kG = *(*int32)(unsafe.Add(a, uint32(df)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = kF
	bo = kG
	dh = kH
	goto dh
v:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = fI
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = fG
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fH
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 12
	fJ = 0
	goto u
di:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	di = kO
	goto dj
dk:
	if bo != 0 {
		b0 = dg
		goto dp
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[3]))
	bZ = kQ
	goto dl
dm:
	fD = 0
	m.StepsLeft = b - 1
	Fn3887(m, bZ, 16844581, fD)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		fG = bZ
		fH = dh
		fI = fD
		goto v
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.StepsLeft = b - 1
	kV = Fn9743(m, bo)
	a = m.M
	b = m.StepsLeft
	dj = kV
	goto dr
ds:
	m.StepsLeft = b - 1
	kX = Fn7455(m, b0, bo, dj)
	a = m.M
	b = m.StepsLeft
	fE = 1
	kY = m.G1
	if kY == fE {
		fG = b0
		fH = dj
		fI = fE
		goto v
	}
	fF = kX
	goto dt
du:
	fJ = fF
	goto u
aI:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+127)))
	b1 = base.B2i32(lb == 0)
	goto aJ
aK:
	if b1 != 0 {
		fO = b1
		goto aO
	}
	b2 = i + 127
	goto aL
aM:
	fM = 1
	m.StepsLeft = b - 1
	le = Fn7455(m, e, b2, fM)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == fM {
		l = d
		n = B
		o = aQ
		p = bn
		q = as
		r = b2
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 8
		goto a
	}
	fN = le
	goto aN
aP:
	F = fO
	goto aQ
aR:
	if F != 0 {
		du = aQ
		aR = bn
		an = as
		goto aV
	}
	li = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(li)
	lj = base.B2i32(as == 0)
	if as == 0 {
		goto dv
	}
	b3 = i + 17
dw:
	if aQ == 0 {
		goto dx
	}
	b4 = b3
dy:
	if D == 0 {
		goto dz
	}
	dl = b4
dA:
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(ln)
	b5 = i + 16
	dm = dl
	dn = lj
	goto aS
dv:
	lk = 109
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(lk)
	b3 = i + 18
	goto dw
dx:
	ll = 105
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(ll)
	b4 = b3 + 1
	goto dy
dz:
	lm = 120
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(lm)
	dl = b4 + 1
	goto dA
aT:
	fQ = 0
	lp = m.G1
	if lp == 2 {
		goto dB
	}
	dp = e
	bp = b5
	dq = fQ
dC:
	lx = m.G1
	if lx == 2 {
		goto dD
	}
	dr = fQ
dE:
	lE = m.G1
	if lE == 0 {
		goto dF
	}
	b6 = dp
dG:
	lG = m.G1
	fR = 0
	if base.B2i32(lG == fR)|base.B2i32(dr == fR) != 0 {
		goto dH
	}
dI:
	lI = m.G1
	if lI == 0 {
		goto dJ
	}
	b7 = b6
dK:
	lJ = m.G1
	if lJ == 0 {
		goto dL
	}
	ds = dq
dM:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(dr == 1) != 0 {
		goto dN
	}
	fU = b7
dO:
	lO = m.G1
	if lO == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lY = m.G1
	if lY == 1 {
		l = d
		n = B
		o = b5
		p = dm
		q = dn
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 9
		goto a
	}
	fZ = fY
	goto aU
dB:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 12
	lt = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(do)))
	lv = *(*int32)(unsafe.Add(a, uint32(do)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(do)+8))
	dp = lu
	bp = lv
	dq = lw
	goto dC
x:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = fX
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = fV
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = fW
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 12
	fY = 0
	goto w
dD:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	dr = lD
	goto dE
dF:
	if bp != 0 {
		b7 = dp
		goto dK
	}
	lF = *(*int32)(unsafe.Add(a, _consts[3]))
	b6 = lF
	goto dG
dH:
	fS = 0
	m.StepsLeft = b - 1
	Fn3887(m, b6, 16844581, fS)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		fV = b6
		fW = dq
		fX = fS
		goto x
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	lK = Fn9743(m, bp)
	a = m.M
	b = m.StepsLeft
	ds = lK
	goto dM
dN:
	m.StepsLeft = b - 1
	lM = Fn7455(m, b7, bp, ds)
	a = m.M
	b = m.StepsLeft
	fT = 1
	lN = m.G1
	if lN == fT {
		fV = b7
		fW = ds
		fX = fT
		goto x
	}
	fU = lM
	goto dO
dP:
	fY = fU
	goto w
aW:
	f0 = 1
	m.StepsLeft = b - 1
	l2 = Fn7455(m, e, 16942521, f0)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == f0 {
		l = d
		n = B
		o = du
		p = aR
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 10
		goto a
	}
	f1 = l2
	goto aX
aY:
	l5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = base.B2i32(l5 != 1)
	goto aZ
a0:
	if b8 != 0 {
		H = B
		cd = b8
		at = aR
		au = an
		goto j
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	dv = l7 & 1
	if dv != 0 {
		H = B
		cd = dv
		at = aR
		au = an
		goto j
	}
	b9 = dv
	goto a1
a2:
	m.StepsLeft = b - 1
	l9 = Fn6948(m, f, h, c, g)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		l = d
		n = B
		o = b9
		p = aR
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 11
		goto a
	}
	N = l9
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn6945(m, e, f, N, c, 0, B)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		l = d
		n = B
		o = b9
		p = N
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 12
		goto a
	}
	goto a5
a6:
	ca = b9
	goto a7
a8:
	if ca != 0 {
		dw = B
		cb = ca
		cc = an
		goto be
	}
	bq = h - N
	br = N + f
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn6945(m, e, br, bq, c, 0, B)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		l = d
		n = B
		o = bq
		p = N
		q = br
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 13
		goto a
	}
	goto bb
bc:
	f2 = 1
	m.StepsLeft = b - 1
	mi = Fn7455(m, e, 17010059, f2)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == f2 {
		l = d
		n = B
		o = bq
		p = N
		q = br
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 14
		goto a
	}
	f3 = mi
	goto bd
bf:
	f4 = 1
	m.StepsLeft = b - 1
	ml = Fn7455(m, e, 16973376, f4)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == f4 {
		l = d
		n = dw
		o = cb
		p = N
		q = cc
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 15
		goto a
	}
	dx = ml
	goto bg
bi:
	f5 = 1
	m.StepsLeft = b - 1
	mp = Fn7455(m, e, 16973376, f5)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == f5 {
		l = d
		n = H
		o = cd
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 16
		goto a
	}
	f6 = mp
	goto bj
bk:
	ms = *(*int32)(unsafe.Add(a, _consts[38]))
	ce = ms
	goto bl
bm:
	mu = m.G1
	if mu == 2 {
		goto dQ
	}
	bs = e
	bt = ce
dR:
	mB = m.G1
	if mB == 2 {
		goto dS
	}
	dy = 0
dT:
	mI = m.G1
	if bt != 0 {
		goto dU
	}
	f8 = 1
dV:
	if f8 != 0 {
		goto dW
	}
	cf = bs
dX:
	mN = m.G1
	if mN == 0 {
		goto dY
	}
	dA = bt
dZ:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(dy == 1) != 0 {
		goto d0
	}
	gc = cf
d1:
	mS = m.G1
	if mS == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m2 = m.G1
	if m2 == 1 {
		l = d
		n = H
		o = ce
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 17
		goto a
	}
	dC = dB
	goto bn
dQ:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 8
	my = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(f7)))
	mA = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	bs = mz
	bt = mA
	goto dR
y:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gf
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gd
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = ge
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 8
	dB = 0
	goto i
dS:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	dy = mH
	goto dT
dU:
	f8 = mI
	goto dV
dW:
	mJ = m.G1
	f9 = 0
	if base.B2i32(mJ == f9)|base.B2i32(dy == f9) != 0 {
		goto d3
	}
	dz = bs
d4:
	mM = m.G1
	if mM == 0 {
		goto d5
	}
	cf = dz
	goto dX
d3:
	ga = 0
	m.StepsLeft = b - 1
	mK = Fn3491(m, bs, ga)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		gd = bs
		ge = bt
		gf = ga
		goto y
	}
	dz = mK
	goto d4
d5:
	dB = dz
	goto i
dY:
	mO = *(*int32)(unsafe.Add(a, uint32(bt+68)))
	dA = mO & 16777215
	goto dZ
d0:
	m.StepsLeft = b - 1
	mQ = Fn3491(m, cf, dA)
	a = m.M
	b = m.StepsLeft
	gb = 1
	mR = m.G1
	if mR == gb {
		gd = cf
		ge = dA
		gf = gb
		goto y
	}
	gc = mQ
	goto d1
d2:
	dB = gc
	goto i
bo:
	gh = 0
	m4 = m.G1
	if m4 == 2 {
		goto d6
	}
	cg = c
	gj = gh
d7:
	nb = m.G1
	if nb == 2 {
		goto d8
	}
	gk = gh
d9:
	ni = m.G1
	if ni == 0 {
		goto ea
	}
	bu = gj
eb:
	nk = m.G1
	if nk == 0 {
		goto ec
	}
	dF = cg
ed:
	nn = m.G1
	gp = 0
	if base.B2i32(nn == gp)|base.B2i32(gk == gp) != 0 {
		goto ee
	}
ef:
	np = m.G1
	if np == 0 {
		goto eg
	}
	dG = dF
z:
	nq = m.G1
	if nq == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nA = m.G1
	if nA == 1 {
		l = d
		n = H
		o = dC
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 18
		goto a
	}
	ch = gr
	goto bp
d6:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(gi)))
	na = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	cg = m9
	gj = na
	goto d7
ei:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = 0
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dF
	*(*int32)(unsafe.Add(a, uint32(gq)+4)) = bu
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 8
	gr = 0
	goto A
d8:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	gk = nh
	goto d9
ea:
	nj = m.G0
	gl = nj - 16
	m.G0 = gl
	bu = gl
	goto eb
ec:
	if cg == 0 {
		goto ej
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cg+68)))
	dD = nl & 16777215
	gm = base.B2i32(255 < uint32(dD))
	if gm == 0 {
		goto ek
	}
	gn = gm
el:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dD
	dF = gn
	goto ed
ej:
	dG = 2
	goto z
ek:
	nm = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	dE = Fn2982(m, nm, dD)
	a = m.M
	b = m.StepsLeft
	if dE != 2 {
		dG = dE
		goto z
	}
	gn = dE
	goto el
ee:
	m.StepsLeft = b - 1
	Fn3907(m, 16794929, bu)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto ei
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	m.G0 = bu + 16
	gr = dG
	goto A
bq:
	ci = 0
	gs = 2
	nC = m.G1
	if nC == gs {
		goto em
	}
	bv = e
	dH = ch
	cj = ci
	dI = gs
	gt = ci
	gu = ci
en:
	nN = m.G1
	if nN == 2 {
		goto eo
	}
	dJ = ci
ep:
	nU = m.G1
	if nU == 0 {
		goto eq
	}
	ck = dH
	cl = gt
	dK = gu
er:
	nW = m.G1
	gv = 0
	if base.B2i32(nW == gv)|base.B2i32(dJ == gv) != 0 {
		goto es
	}
	dL = ck
et:
	nZ = m.G1
	if nZ == 0 {
		goto eu
	}
	dM = cj
ev:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(dJ == 1) != 0 {
		goto ew
	}
	gy = bv
ex:
	n4 = m.G1
	if n4 == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oe = m.G1
	if oe == 1 {
		l = d
		n = H
		o = ch
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 19
		goto a
	}
	E = gC
	goto br
em:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 24
	nG = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(aS)))
	nI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	nM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bv = nH
	dH = nM
	cj = nI
	dI = nJ
	gt = nK
	gu = nL
	goto en
C:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = gB
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = dK
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 24
	gC = 0
	goto B
eo:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dJ = nT
	goto ep
eq:
	nV = m.G0
	aT = nV - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bv
	ck = aT + 12
	cl = aT
	dK = aT + 8
	goto er
es:
	gw = 1
	m.StepsLeft = b - 1
	nX = Fn8253(m, gw, ck, dK, cj, dI)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == gw {
		gz = ck
		gA = cj
		gB = 0
		goto C
	}
	dL = nX
	goto et
eu:
	n0 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	dM = n0
	goto ev
ew:
	m.StepsLeft = b - 1
	n2 = Fn8254(m, dM, bv, dL)
	a = m.M
	b = m.StepsLeft
	gx = 1
	n3 = m.G1
	if n3 == gx {
		gz = dL
		gA = dM
		gB = gx
		goto C
	}
	gy = n2
	goto ex
ey:
	m.G0 = cl + 16
	gC = gy
	goto B
bs:
	gD = E + 16
	og = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if og&32 != 0 {
		goto ez
	}
	dN = gD
eA:
	gE = E + 12
	oi = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = dN + oi
	cm = gF - 1
	aa = gF
	cn = dN
	T = gE
	goto bt
ez:
	oh = *(*int32)(unsafe.Add(a, uint32(gD)))
	dN = oh
	goto eA
bu:
	m.StepsLeft = b - 1
	ok = Fn7000(m, c, cn, cm, aa)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		l = d
		n = H
		o = cm
		p = aa
		q = cn
		r = F
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = D
		z = k
		A = 20
		goto a
	}
	aV = ok
	goto bv
bw:
	aW = aa - aV
	dO = i - (aW+15)&-16
	m.G0 = dO
	on = base.B2i32(aV == aa)
	if aV == aa {
		dP = on
		goto D
	}
	gG = base.B2i32(aW == 0)
	if aW == 0 {
		dP = gG
		goto D
	}
	base.MemoryCopy(m, dO, aV, aW)
	dP = gG
D:
	oo = *(*int32)(unsafe.Add(a, uint32(T)))
	co = oo - aW
	ab = aW
	aX = dP
	ac = dO
	goto bx
by:
	m.StepsLeft = b - 1
	oq = Fn7418(m, E, co)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		l = d
		n = H
		o = co
		p = aa
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 21
		goto a
	}
	cp = oq
	goto bz
bA:
	m.StepsLeft = b - 1
	ot = Fn6948(m, f, h, c, g)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		l = d
		n = H
		o = cp
		p = aa
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 22
		goto a
	}
	U = ot
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn6945(m, E, f, U, c, 0, H)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		l = d
		n = H
		o = cp
		p = U
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 23
		goto a
	}
	goto bD
bE:
	cq = cp
	goto bF
bG:
	if cq != 0 {
		dQ = H
		dR = cq
		dS = aX
		goto bO
	}
	cr = h - U
	bw = U + f
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn6945(m, E, bw, cr, c, 0, H)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		l = d
		n = H
		o = cr
		p = U
		q = ab
		r = bw
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 24
		goto a
	}
	goto bJ
bK:
	oC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	oD = *(*int32)(unsafe.Add(a, _consts[38]))
	cs = oD
	ct = oC
	goto bL
bM:
	gH = 1
	m.StepsLeft = b - 1
	oF = Fn7452(m, E, ct, 17010059, gH, cs)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == gH {
		l = d
		n = cs
		o = ct
		p = U
		q = ab
		r = bw
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 25
		goto a
	}
	goto bN
bP:
	m.StepsLeft = b - 1
	oI = Fn7455(m, E, ac, ab)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		l = d
		n = dQ
		o = dR
		p = U
		q = ab
		r = dS
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 26
		goto a
	}
	goto bQ
bR:
	oL = m.G1
	if oL == 2 {
		goto eB
	}
	d0 = bx
	cu = d
eC:
	oS = m.G1
	if oS == 2 {
		goto eD
	}
	d1 = 0
eE:
	oZ = m.G1
	gJ = 0
	if base.B2i32(oZ == gJ)|base.B2i32(d1 == gJ) != 0 {
		goto eF
	}
	d2 = cu
eG:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d1 == 1) != 0 {
		goto eH
	}
E:
	pe = m.G1
	if pe == 1 {
		l = d
		n = dT
		o = dU
		p = dV
		q = dW
		r = dX
		s = bx
		t = f
		u = c
		v = g
		w = h
		x = dY
		y = dZ
		z = k
		A = 27
		goto a
	}
	goto bS
eB:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 8
	oP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	oR = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	d0 = oQ
	cu = oR
	goto eC
F:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = gM
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = d0
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 8
	goto E
eD:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	d1 = oY
	goto eE
eF:
	m.StepsLeft = b - 1
	o0 = Fn3462(m, cu)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		gL = cu
		gM = 0
		goto F
	}
	d2 = o0
	goto eG
eH:
	m.StepsLeft = b - 1
	o3 = Fn3491(m, d0, d2)
	a = m.M
	b = m.StepsLeft
	gK = 1
	o4 = m.G1
	if o4 == gK {
		gL = d2
		gM = gK
		goto F
	}
	goto E
bT:
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = i + 120
	m.G0 = i + 128
	m.StepsLeft = b
	return bx
bU:
	ph = *(*int32)(unsafe.Add(a, _consts[40]))
	d3 = ph
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3887(m, d3, 16831888, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		l = d3
		n = cv
		o = cw
		p = cx
		q = cy
		r = cz
		s = cA
		t = cB
		u = c
		v = cC
		w = cD
		x = cE
		y = cF
		z = cG
		A = 28
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fr, fs, ft, fu, fv, u, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, q, e, cK, cL, X, E, z, h, V, F, A, B, fI int32
	var fJ, fK, fL, fM, fN, fO, C, fP, fQ, v, r, fR, cM, aM, bg, cN int32
	var bT, fS, fT, bh, fU, cO, fV, fW, aN, fX, cP, bU, bV, bW, bX, bY int32
	var bZ, b0, cQ, fY, cR, cS, cT, cU, fZ, cV, al, b1, aO, cW, bi, f0 int32
	var f1, bj, f2, f3, cX, f4, aP, f5, bk, b2, bl, aQ, cY, cZ, c0, c1 int32
	var c2, b3, c3, c4, b4, f6, c5, s, c6, c7, b5, c8, f7, c9, bm, aR int32
	var f8, b6, da, b7, f9, db, dc, b8, dd, ga, aS, aT, bn, aU, Y, gb int32
	var de, gc, gd, ge, df, gf, dg, gg, dh, di, dj, bo, am, gh, dk, bp int32
	var b9, ca, aV, gi, dl, dm, bq, br, dn, bs, Z, ad, ae, do, an, gj int32
	var dp, gk, bt, aW, gl, dq, gm, gn, gp, dr, G, gq, ds, dt, du, dv int32
	var bu, dw, cb, dx, ao, ap, dy, dz, dA, dB, bv, gr, cc, cd, ce, cf int32
	var bw, bx, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, D, aX, dM, dN int32
	var W, dO, dP, gs, aY, dQ, dR, dS, cg, aZ, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, gt, ch, ci, cj, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, gu, aq, by, ej, ek, ck, ar, cl int32
	var as, cm, cn, co, cp, gv, el, gw, at, bz, gx, gy, gz, gA, af, gB int32
	var em, en, eo, aa, ep, eq, gC, bA, bB, er, es, t, o, ag, et, eu int32
	var cq, au, w, av, aw, ax, ay, gD, ev, a0, bC, gE, ew, gF, cr, a1 int32
	var gG, gH, gI, gJ, bD, gK, gL, ex, az, p, gM, gN, a2, aA, gO, gP int32
	var ey, cs, a3, ez, ct, eA, gQ, eB, bE, eC, gR, gS, bF, a4, bG, gT int32
	var gU, gV, ab, gW, bH, gX, a5, bI, gY, gZ, g0, aB, g1, g2, g3, eD int32
	var eE, eF, eG, g4, cu, cv, cw, cx, cy, g5, bJ, aC, cz, eH, eI, eJ int32
	var g6, cA, g7, eK, g8, a6, a7, cB, a8, g9, ha, hb, cC, hc, d, bK int32
	var eL, eM, eN, eO, eP, ah, eQ, eR, eS, eT, hd, he, eU, hf, hg, bL int32
	var aD, cD, a9, hh, hi, hj, f, hk, hl, hm, hn, ho, hp, eV, hq, ai int32
	var bM, hr, eW, eX, bN, hs, ht, eY, hu, aE, hv, hw, eZ, hx, e0, i int32
	var j, g, k, l, n, hy, aF, aG, aj, ba, bO, aH, hz, hA, e1, e2 int32
	var bb, aI, bc, bd, be, hB, e3, e4, e5, e6, e7, hC, bf, cE, e8, e9 int32
	var fa, hD, cF, hE, hF, fb, hG, fc, bP, fd, fe, ff, fg, hH, fh, hI int32
	var hJ, cG, bQ, bR, hK, hL, hM, hN, fi, aJ, hO, bS, cH, cI, cJ, hP int32
	var fj, fk, ac, ak, aK, aL, hQ, fl, fm, fn, fo, fp, c, hR, fq, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, hS, hT, hU, hV int32
	var hW, hX, x, hY, hZ, h0 int32
	y = 0
	fr = m.G1
	if fr == 2 {
		goto m
	}
	q = l0
	e = l1
	cK = y
	cL = y
	X = y
	E = y
	z = y
	h = y
	V = y
	F = y
	A = y
	B = y
n:
	fI = m.G1
	if fI == 2 {
		goto o
	}
	C = y
p:
	fP = m.G1
	if fP == 0 {
		goto q
	}
	v = cK
	r = cL
r:
	fR = m.G1
	if fR == 0 {
		goto s
	}
	cM = v
t:
	aM = q
	bg = cM
	cN = r
	bT = X
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = m.G1
	if fS == 0 {
		goto v
	}
	bh = cN
w:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(C == cO) != 0 {
		goto x
	}
	aN = bh
y:
	fX = m.G1
	if fX == 0 {
		goto z
	}
	bY = aM
	bZ = bg
	b0 = aN
	cQ = bT
A:
	fY = m.G1
	if fY == 0 {
		i = bY
		j = e
		g = bZ
		k = b0
		l = E
		n = h
		goto b
	}
	cR = bY
	cS = bZ
	cT = b0
	cU = cQ
B:
	fZ = m.G1
	if fZ != 0 {
		goto C
	}
	cV = 0
D:
	al = cR
	b1 = cS
	aO = cV
	cW = cU
	bi = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	bj = cW
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(C == 1) != 0 {
		goto H
	}
	aP = b1
I:
	f5 = m.G1
	if f5 == 0 {
		goto J
	}
	c2 = al
	b3 = aP
	c3 = aO
	c4 = bj
	b4 = bi
K:
	f6 = m.G1
	if f6 == 0 {
		goto L
	}
	s = c2
	c6 = b3
	c7 = c3
	b5 = c4
	c8 = b4
M:
	f7 = m.G1
	if f7 == 0 {
		goto N
	}
	bm = c7
	aR = c8
O:
	f8 = m.G1
	if f8 == 0 {
		goto P
	}
	aS = e
	aT = c6
	bn = bm
	aU = b5
	Y = V
Q:
	gb = m.G1
	if aS != 0 {
		goto R
	}
	de = 1
S:
	if de != 0 {
		goto T
	}
	dj = aS
	bo = aT
	am = bn
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	bp = dj
	b9 = aR
	ca = h
	aV = F
W:
	gi = m.G1
	if gi == 0 {
		goto X
	}
	dl = aU
	dm = ca
	bq = A
	br = B
Y:
	dn = bp
	bs = bo
	Z = am
	ad = dl
	ae = b9
	do = z
	an = dm
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = m.G1
	if gj == 0 {
		goto aa
	}
	bt = dn
	aW = do
ab:
	gl = m.G1
	if aW != 0 {
		goto ac
	}
	dq = 1
ad:
	if dq != 0 {
		goto ae
	}
	G = bt
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	dD = G
	dE = bs
	dF = Z
	dG = ad
	dH = ae
	dI = aW
	dJ = an
ah:
	dK = dD
	dL = dE
	D = dF
	aX = dG
	dM = dH
	dN = dI
	W = dJ
	dO = bq
	dP = br
ai:
	gs = m.G1
	if gs == 0 {
		goto aj
	}
	aZ = s
	dT = dK
	dU = dL
	dV = D
	dW = aX
	dX = dM
	dY = dN
	dZ = W
	d0 = Y
	d1 = aV
	d2 = dO
	d3 = dP
ak:
	gt = m.G1
	if gt == 0 {
		goto al
	}
	d7 = aZ
	d8 = dT
	d9 = dU
	ea = dV
	eb = dW
	ec = dX
	ed = dY
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
am:
	gu = m.G1
	if gu == 0 {
		goto an
	}
	aq = d7
	by = d8
	ej = d9
	ek = ea
	ck = eb
	ar = ec
	cl = ed
	as = ee
	cm = ef
	cn = eg
	co = eh
	cp = ei
ao:
	gv = m.G1
	if gv == 0 {
		goto ap
	}
	at = ej
	bz = ek
aq:
	gx = m.G1
	if gx|at == 0 {
		goto ar
	}
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 4) != 0 {
		goto as
	}
	af = at
at:
	gB = m.G1
	if gB == 0 {
		goto au
	}
	en = by
	eo = bz
av:
	aa = en
	ep = af
	eq = eo
aw:
	gC = m.G1
	if gC == 0 {
		goto ax
	}
	t = aq
	o = aa
	ag = ep
	et = eq
	eu = ck
	cq = ar
	au = cl
	w = as
	av = cm
	aw = cn
	ax = co
	ay = cp
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	a0 = et
	bC = eu
aA:
	gE = m.G1
	if gE == 0 {
		goto aB
	}
	cr = bC
	a1 = cq
aC:
	gG = m.G1
	if gG|a1 == 0 {
		goto aD
	}
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(C == 5) != 0 {
		goto aE
	}
	bD = a1
aF:
	gK = m.G1
	if gK == 0 {
		goto aG
	}
	ex = a0
aH:
	az = ex
	p = bD
aI:
	gM = m.G1
	if gM == 0 {
		goto aJ
	}
	a2 = az
	aA = cr
aK:
	gO = m.G1
	if gO == 0 {
		goto aL
	}
	bF = t
	a4 = ag
	bG = a2
aM:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(C == 6) != 0 {
		goto aN
	}
	ab = bG
aO:
	gW = m.G1
	if gW == 0 {
		goto aP
	}
	a5 = bF
	bI = aA
aQ:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(C == 7) != 0 {
		goto aR
	}
	aB = a4
aS:
	g1 = m.G1
	if g1 == 0 {
		goto aT
	}
	eD = a5
	eE = aB
	eF = ab
	eG = bI
aU:
	g4 = m.G1
	if g4 == 0 {
		c = p + 7
		goto a
	}
	cu = eD
	cv = o
	cw = eE
	cx = eF
	cy = eG
i:
	g5 = m.G1
	if g5 == 0 {
		c = p + 17
		goto a
	}
	bJ = cu
	aC = cv
	cz = cw
	eH = cx
	eI = cy
	eJ = p
aV:
	g6 = m.G1
	if g6 == 0 {
		goto aW
	}
	a6 = bJ
	a7 = eH
	cB = eI
	a8 = eJ
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(C == 8) != 0 {
		goto aY
	}
	cC = cz
aZ:
	hc = m.G1
	if hc == 0 {
		goto a0
	}
	d = a6
	bK = aC
	eL = cC
	eM = a7
	eN = cB
	eO = a8
	eP = au
	ah = w
	eQ = av
	eR = aw
	eS = ax
	eT = ay
a1:
	hd = m.G1
	if hd == 0 {
		goto a2
	}
	bL = eL
	aD = eM
	cD = eN
	a9 = eO
a3:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(C == 9) != 0 {
		goto a4
	}
	f = bL
a5:
	hk = m.G1
	if hk == 0 {
		goto a6
	}
	i = d
	j = bK
	g = f
	k = aD
	l = a9
	n = ah
b:
	hy = m.G1
	if hy == 0 {
		goto a7
	}
	aF = i
	aG = j
	aj = g
	ba = k
	bO = l
	aH = n
j:
	hz = m.G1
	if hz == 0 {
		goto a8
	}
	bb = aF
	aI = aG
	bc = aj
	bd = ba
	be = aH
f:
	hB = m.G1
	if hB == 0 {
		c = aI + 10
		goto a
	}
	e3 = bb
	e4 = aI
	e5 = bc
	e6 = bd
	e7 = be
a9:
	hC = m.G1
	if hC == 0 {
		goto ba
	}
	bf = e3
	cE = e4
	e8 = e5
	e9 = e6
	fa = e7
bb:
	hD = m.G1
	if hD == 0 {
		goto bc
	}
	bP = bf
	fd = cE
	fe = e8
	ff = e9
	fg = fa
bd:
	hH = m.G1
	if hH == 0 {
		goto be
	}
	bS = bP
	cH = fe
	cI = ff
	cJ = fg
k:
	hP = m.G1
	if hP == 0 {
		goto bf
	}
	fk = cH
bg:
	ac = bS
	ak = fk
	aK = cI
	aL = cJ
d:
	hQ = m.G1
	if hQ != 0 {
		goto bh
	}
	fl = ak + 4
	if uint32(ac-11) < 3 {
		goto bi
	}
	fm = ak
bj:
	fn = 7
	if ac&fn == fn {
		goto bk
	}
	fo = fm
bl:
	fp = aK + aL + fo
bm:
	c = fp
a:
	hR = m.G1
	if hR == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 48
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	fx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(u)+24))
	fC = *(*int32)(unsafe.Add(a, uint32(u)+28))
	fD = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fE = *(*int32)(unsafe.Add(a, uint32(u)+36))
	fF = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fG = *(*int32)(unsafe.Add(a, uint32(u)+44))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = fw
	e = fH
	cK = fx
	cL = fy
	X = fz
	E = fA
	z = fB
	h = fC
	V = fD
	F = fE
	A = fF
	B = fG
	goto n
c:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = U
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = T
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 48
	m.StepsLeft = b
	return 0
o:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	C = fO
	goto p
q:
	fQ = *(*int32)(unsafe.Add(a, uint32(q)))
	v = -6
	r = fQ
	goto r
s:
	switch r {
	case 0:
		s = q
		c6 = v
		c7 = r
		b5 = X
		c8 = E
		goto M
	case 1:
		bP = q
		fd = e
		fe = v
		ff = r
		fg = h
		goto bd
	case 2, 3:
		d7 = q
		d8 = e
		d9 = v
		ea = r
		eb = X
		ec = E
		ed = z
		ee = h
		ef = V
		eg = F
		eh = A
		ei = B
		goto am
	case 4:
		bf = q
		cE = e
		e8 = v
		e9 = r
		fa = h
		goto bb
	case 5:
		d = q
		bK = e
		eL = v
		eM = r
		eN = X
		eO = E
		eP = z
		ah = h
		eQ = V
		eR = F
		eS = A
		eT = B
		goto a1
	case 6:
		t = q
		o = e
		ag = v
		et = r
		eu = X
		cq = E
		au = z
		w = h
		av = V
		aw = F
		ax = A
		ay = B
		goto ay
	case 7:
		aq = q
		by = e
		ej = v
		ek = r
		ck = X
		ar = E
		cl = z
		as = h
		cm = V
		cn = F
		co = A
		cp = B
		goto ao
	case 8:
	case 9:
		cR = q
		cS = v
		cT = r
		cU = X
		goto B
	case 10:
		e3 = q
		e4 = e
		e5 = v
		e6 = r
		e7 = h
		goto a9
	default:
		i = q
		j = e
		g = v
		k = r
		l = E
		n = h
		goto b
	}
	cM = 0
	goto t
v:
	fT = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	bh = fT
	goto w
x:
	m.StepsLeft = b - 1
	fV = Fn6977(m, bh, e)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		H = aM
		I = e
		J = bg
		K = bh
		L = bT
		N = E
		O = z
		P = h
		Q = V
		R = F
		S = A
		T = B
		U = 0
		goto c
	}
	aN = fV
	goto y
z:
	cP = 0
	bU = base.B2i32(cP <= aN)
	if bU == cP {
		goto bo
	}
	bV = bg + aN
	bW = base.B2i32(bV <= 536870911)
	if bW == 0 {
		goto bp
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if bX != 0 {
		aM = bX
		bg = bV
		cN = bW
		bT = bU
		goto u
	}
	bY = bX
	bZ = bV
	b0 = bW
	cQ = bU
	goto A
bo:
	m.StepsLeft = b
	return aN
bp:
	m.StepsLeft = b
	return -226
C:
	cV = cT
	goto D
F:
	f1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bj = f1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn6977(m, bj, e)
	a = m.M
	b = m.StepsLeft
	cX = 1
	f4 = m.G1
	if f4 == cX {
		H = al
		I = e
		J = b1
		K = aO
		L = bj
		N = bi
		O = z
		P = h
		Q = V
		R = F
		S = A
		T = B
		U = cX
		goto c
	}
	aP = f3
	goto I
J:
	if aP < 0 {
		i = al
		j = e
		g = aP
		k = aO
		l = bi
		n = h
		goto b
	}
	bk = aP + aO
	b2 = bk + 10
	bl = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bl != 0 {
		goto bq
	}
	aQ = bk
br:
	cY = 0
	cZ = base.B2i32(bl == cY)
	if cZ == cY {
		goto bs
	}
	c1 = cZ
bt:
	c2 = bl
	b3 = bk
	c3 = b2
	c4 = c1
	b4 = aQ
	goto K
bq:
	aQ = b2
	goto br
bs:
	c0 = base.B2i32(aQ <= 536870911)
	if aQ <= 536870911 {
		al = bl
		b1 = bk
		aO = b2
		cW = c0
		bi = aQ
		goto E
	}
	c1 = c0
	goto bt
L:
	if 536870911 < b4 {
		goto bu
	}
	c5 = b3
bv:
	m.StepsLeft = b
	return c5
bu:
	c5 = -226
	goto bv
N:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bm = base.B2i32(c9&1 == 0)
	aR = c9
	goto O
P:
	if bm == 0 {
		goto bw
	}
	db = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if uint32(dc) <= uint32(db) {
		goto bx
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+60)))
	dd = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	ga = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aS = base.B2i32(dd == ga)
	aT = dc
	bn = dd
	aU = db
	Y = b8
	goto Q
bw:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	da = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(b6) <= uint32(da) {
		goto by
	}
	b7 = b6 - da
	f9 = base.B2i32(uint32(b7) <= 536870911)
	if uint32(b7) <= 536870911 {
		aZ = b7
		dT = f9
		dU = b6
		dV = bm
		dW = b5
		dX = aR
		dY = z
		dZ = h
		d0 = V
		d1 = F
		d2 = A
		d3 = B
		goto ak
	}
	m.StepsLeft = b
	return -226
by:
	m.StepsLeft = b
	return 0
bx:
	m.StepsLeft = b
	return 0
R:
	de = gb
	goto S
T:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(C == 2) != 0 {
		goto bz
	}
	df = bn
bA:
	gf = m.G1
	if gf != 0 {
		goto bB
	}
	dg = s + 8
	gg = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = dg
	di = gg
bC:
	dj = dh
	bo = di
	am = df
	goto U
bz:
	m.StepsLeft = b - 1
	gd = Fn6993(m, aU, aT, Y)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		H = s
		I = aS
		J = aT
		K = bn
		L = aU
		N = aR
		O = z
		P = h
		Q = Y
		R = F
		S = A
		T = B
		U = 2
		goto c
	}
	df = gd
	goto bA
bB:
	dh = aS
	di = aT
	goto bC
V:
	dk = am + aU
	bp = base.B2i32(uint32(dk) < uint32(bo))
	b9 = dk
	ca = 0
	aV = aR & 2
	goto W
X:
	if bp != 0 {
		dl = am
		dm = 0
		bq = Y + 12
		br = Y + 8
		goto Y
	}
	dK = bp
	dL = bo
	D = am
	aX = am
	dM = b9
	dN = z
	W = ca
	dO = A
	dP = B
	goto ai
aa:
	dp = *(*int32)(unsafe.Add(a, uint32(br)))
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = dp
	aW = base.B2i32(dp == gk)
	goto ab
ac:
	dq = gl
	goto ad
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(C == 3) != 0 {
		goto bD
	}
	dr = bt
bE:
	G = dr
	goto af
bD:
	m.StepsLeft = b - 1
	gn = Fn6993(m, ae, bs, Y)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		H = s
		I = bt
		J = bs
		K = Z
		L = ad
		N = ae
		O = aW
		P = an
		Q = Y
		R = aV
		S = bq
		T = br
		U = 3
		goto c
	}
	dr = gn
	goto bE
ag:
	ds = 0
	if base.B2i32(aV == ds)&base.B2i32(G != ad) == ds {
		goto bF
	}
	du = -226
	if 536870911 < uint32(Z) {
		i = s
		j = G
		g = du
		k = Z
		l = ae
		n = an
		goto b
	}
	dv = ad - 1
	bu = base.I32_div_u_s(dv+Z, ad)
	switch dv {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
		ao = 5
		ap = 13
	}
g:
	dy = ao + 4
	if uint32(ap-11) < 3 {
		goto bJ
	}
	dz = ao
bK:
	dA = 7
	if ap&dA == dA {
		goto bL
	}
	dB = dz
bM:
	bv = Z + an + dB
	gr = base.B2i32(536870911 < bv)
	if 536870911 < bv {
		i = s
		j = G
		g = du
		k = G
		l = ae
		n = bv
		goto b
	}
	cc = G
	cd = G
	ce = gr
	cf = bv
bN:
	bw = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bx = G + ae
	dC = base.B2i32(uint32(bx) < uint32(bw))
	if uint32(bx) < uint32(bw) {
		dn = dC
		bs = bw
		Z = cc
		ad = cd
		ae = bx
		do = ce
		an = cf
		goto Z
	}
	dD = dC
	dE = bw
	dF = cc
	dG = cd
	dH = bx
	dI = ce
	dJ = cf
	goto ah
bF:
	dt = G + Z
	if dt <= 536870911 {
		cc = dt
		cd = ad
		ce = aW
		cf = an
		goto bN
	}
	m.StepsLeft = b
	return -226
l:
	if cb == 13 {
		goto bO
	}
	dx = 1
bP:
	ao = dx
	ap = cb
	goto g
bI:
	ao = 1
	ap = 12
	goto g
bH:
	if uint32(bu-1) < 3 {
		goto bQ
	}
	ao = 1
	ap = 11
	goto g
bG:
	dw = 1
	if !(uint32(bu-dw) < 5) {
		ao = dw
		ap = 7
		goto g
	}
	cb = bu + 1
	goto l
bQ:
	cb = bu + 7
	goto l
bO:
	dx = 5
	goto bP
bJ:
	dz = dy
	goto bK
bL:
	dB = dy
	goto bM
aj:
	if 536870911 < uint32(D) {
		goto bR
	}
	aY = base.I32_div_u_s(D+aX-1, aX)
	if aV != 0 {
		goto bS
	}
	dS = 5
	switch aX - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		ac = 13
		ak = dS
		aK = D
		aL = W
		goto d
	}
bR:
	m.StepsLeft = b
	return -226
bS:
	dQ = 1
	if aY == dQ {
		goto bW
	}
	dR = 15
bX:
	ac = dR
	ak = dQ
	aK = D
	aL = W
	goto d
bW:
	dR = 14
	goto bX
bV:
	ac = 12
	ak = 1
	aK = D
	aL = W
	goto d
bU:
	if uint32(aY-1) < 3 {
		goto bY
	}
	ac = 11
	ak = 1
	aK = D
	aL = W
	goto d
bT:
	cg = 1
	if !(uint32(aY-cg) < 5) {
		ac = 7
		ak = cg
		aK = D
		aL = W
		goto d
	}
	bS = aY + 1
	cH = cg
	cI = D
	cJ = W
	goto k
bY:
	bS = aY + 7
	cH = dS
	cI = D
	cJ = W
	goto k
al:
	ch = 5
	ci = 1
	if uint32(ch) <= uint32(aZ-ci) {
		goto bZ
	}
	cj = aZ + ci
b0:
	if uint32(cj-11) < 3 {
		goto b1
	}
	d4 = ci
b2:
	d5 = 7
	if cj&d5 == d5 {
		goto b3
	}
	d6 = d4
b4:
	c = d6 + aZ
	goto a
bZ:
	cj = 7
	goto b0
b1:
	d4 = ch
	goto b2
b3:
	d6 = ch
	goto b4
an:
	m.StepsLeft = b
	return 1
ap:
	el = aq + 8
	gw = *(*int32)(unsafe.Add(a, uint32(el)))
	at = gw
	bz = el
	goto aq
ar:
	aa = 0
	ep = at
	eq = bz
	goto aw
as:
	m.StepsLeft = b - 1
	gz = Fn6977(m, at, by)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		H = aq
		I = by
		J = at
		K = bz
		L = ck
		N = ar
		O = cl
		P = as
		Q = cm
		R = cn
		S = co
		T = cp
		U = 4
		goto c
	}
	af = gz
	goto at
au:
	em = base.B2i32(af < 0)
	if af < 0 {
		i = aq
		j = af
		g = af
		k = em
		l = ar
		n = as
		goto b
	}
	en = af
	eo = em
	goto av
ax:
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	er = base.B2i32(base.I32_popcnt(bB) != bA)
	if base.I32_popcnt(bB) != bA {
		i = bB
		j = aa
		g = bA
		k = er
		l = ar
		n = as
		goto b
	}
	es = base.I32_ctz(bB) - 10
	switch es {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
	default:
		i = es
		j = aa
		g = bA
		k = er
		l = ar
		n = as
		goto b
	}
	c = aa + 10
	goto a
b7:
	c = aa + 5
	goto a
b6:
	c = aa + 6
	goto a
b5:
	c = aa + 2
	goto a
az:
	ev = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a0 = ev
	bC = base.B2i32(ev == 2)
	goto aA
aB:
	if bC != 0 {
		bJ = t
		aC = o
		cz = ag
		eH = a0
		eI = bC
		eJ = cq
		goto aV
	}
	ew = t + 24
	gF = *(*int32)(unsafe.Add(a, uint32(ew)))
	cr = ew
	a1 = gF
	goto aC
aD:
	az = a0
	p = 0
	goto aI
aE:
	m.StepsLeft = b - 1
	gI = Fn6977(m, a1, o)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		H = t
		I = o
		J = ag
		K = a0
		L = cr
		N = a1
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 5
		goto c
	}
	bD = gI
	goto aF
aG:
	if !(bD < 0) {
		gL = *(*int32)(unsafe.Add(a, uint32(t+8)))
		ex = gL
		goto aH
	}
	m.StepsLeft = b
	return bD
aJ:
	gN = base.B2i32(base.I32_popcnt(az) != 1)
	if base.I32_popcnt(az) != 1 {
		i = t
		j = o
		g = ag
		k = az
		l = p
		n = w
		goto b
	}
	a2 = base.I32_ctz(az)
	aA = gN
	goto aK
aL:
	switch a2 {
	case 0:
		goto b8
	default:
		i = t
		j = o
		g = ag
		k = a2
		l = p
		n = w
		goto b
	case 2:
		goto b9
	case 3:
	case 4:
		eD = t
		eE = ag
		eF = a2
		eG = aA
		goto aU
	}
	eB = -11
	bE = *(*int32)(unsafe.Add(a, uint32(t+24)))
	eC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gR = base.B2i32(eC != 9)
	if eC != 9 {
		i = bE
		j = o
		g = eB
		k = gR
		l = p
		n = w
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = bE
	a4 = eB
	bG = gS
	goto aM
b9:
	c = p + 2
	goto a
b8:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	ey = 0
	cs = base.B2i32(gP&1 == ey)
	if cs != ey {
		c = p + 6
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o+40)))
	ez = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ct = base.B2i32(31 < ez)
	if ct == 0 {
		goto ca
	}
	gQ = base.B2i32(a3&1 == 0)
	if a3&1 == 0 {
		cu = gQ
		cv = ct
		cw = a3
		cx = cs
		cy = aA
		goto i
	}
cb:
	c = p + 17
	goto a
ca:
	eA = int32(uint32(a3)>>(uint(ez)%32)) & 1
	if eA != 0 {
		goto cb
	}
	cu = eA
	cv = ct
	cw = a3
	cx = cs
	cy = aA
	goto i
aN:
	m.StepsLeft = b - 1
	gU = Fn6977(m, bG, o)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		H = bF
		I = o
		J = a4
		K = bG
		L = aA
		N = p
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 6
		goto c
	}
	ab = gU
	goto aO
aP:
	if ab < 0 {
		goto cc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	if bH == 0 {
		i = bH
		j = o
		g = a4
		k = ab
		l = p
		n = w
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	a5 = bH
	bI = gX
	goto aQ
cc:
	m.StepsLeft = b
	return ab
aR:
	m.StepsLeft = b - 1
	gZ = Fn6977(m, bI, o)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		H = a5
		I = o
		J = a4
		K = ab
		L = bI
		N = p
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 7
		goto c
	}
	aB = gZ
	goto aS
aT:
	g2 = base.B2i32(aB < 0)
	if aB < 0 {
		i = a5
		j = g2
		g = aB
		k = ab
		l = p
		n = w
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if g3 == 0 {
		c = aB + (ab + 12)
		goto a
	}
	m.StepsLeft = b
	return -124
aW:
	cA = aC + 52
	g7 = *(*int32)(unsafe.Add(a, uint32(cA)))
	eK = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eK
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	a6 = g8
	a7 = cA
	cB = eK
	a8 = g7
	goto aX
aY:
	m.StepsLeft = b - 1
	ha = Fn6977(m, a6, aC)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		H = a6
		I = aC
		J = cz
		K = a7
		L = cB
		N = a8
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 8
		goto c
	}
	cC = ha
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	i = a6
	j = aC
	g = cC
	k = a7
	l = a8
	n = w
	goto b
a2:
	he = *(*int32)(unsafe.Add(a, uint32(d+24)))
	eU = d + 8
	hf = *(*int32)(unsafe.Add(a, uint32(eU)))
	hg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bL = hf
	aD = hg
	cD = he
	a9 = eU
	goto a3
a4:
	m.StepsLeft = b - 1
	hi = Fn6977(m, bL, bK)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		H = d
		I = bK
		J = bL
		K = aD
		L = cD
		N = a9
		O = eP
		P = ah
		Q = eQ
		R = eR
		S = eS
		T = eT
		U = 9
		goto c
	}
	f = hi
	goto a5
a6:
	hl = base.B2i32(f < 0)
	if f < 0 {
		i = d
		j = hl
		g = f
		k = aD
		l = a9
		n = ah
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a9)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if hn != 3 {
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ho == 0 {
		goto h
	}
	if aD != -1 {
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eV = f * hp
	hq = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if hq != 0 {
		c = eV + 2
		goto a
	}
	c = eV + 1
	goto a
h:
	if cD != 0 {
		goto cd
	}
	ai = f
ce:
	if aD == -1 {
		goto cf
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aE != 0 {
		goto cg
	}
ch:
	hv = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if hv == 0 {
		goto ci
	}
	c = f + 5
	goto a
cd:
	ai = f + 6
	goto ce
cg:
	hw = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if hw == 0 {
		goto cj
	}
	eZ = f + 5
	if 2 <= aE {
		goto ck
	}
cl:
	e0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = eZ*(aE-e0) + e0*f
	goto a
cf:
	bM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 <= bM {
		goto cm
	}
cn:
	eW = f * bM
	if bM == 1 {
		goto co
	}
	eX = eW
cp:
	if 50 < uint32(f) {
		goto cq
	}
	bN = eW
cr:
	hs = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if hs != 0 {
		goto cs
	}
	c = ai + bN + 10
	goto a
ct:
	eY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if eY == 0 {
		goto ch
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aF = d
	aG = ai
	aj = f
	ba = eY
	bO = base.B2i32(hu == 0)
	aH = ah
	goto j
cm:
	hr = base.I32_div_u_s(int32(50), bM)
	if uint32(hr) < uint32(f) {
		goto ct
	}
	goto cn
co:
	eX = 5
	goto cp
cq:
	bN = eX
	goto cr
cs:
	ht = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ht != 0 {
		c = ai + bN + 11
		goto a
	}
	c = ai + bN + 10
	goto a
ci:
	m.StepsLeft = b
	return 0
cj:
	aF = d
	aG = ai
	aj = f
	ba = aE
	bO = 1
	aH = ah
	goto j
ck:
	hx = base.I32_div_u_s(int32(50), aE)
	if uint32(hx) < uint32(eZ) {
		bb = d
		aI = ai
		bc = f
		bd = aE
		be = ah
		goto f
	}
	goto cl
a7:
	m.StepsLeft = b
	return g
a8:
	hA = base.B2i32(ba != 1)
	if ba != 1 {
		bb = aF
		aI = aG
		bc = aj
		bd = hA
		be = aH
		goto f
	}
	e1 = base.B2i32(bO == 0)
	if bO == 0 {
		bb = aF
		aI = aG
		bc = aj
		bd = e1
		be = aH
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if e2 != 0 {
		bb = e2
		aI = aG
		bc = aj
		bd = e1
		be = aH
		goto f
	}
	c = aj + 10
	goto a
ba:
	m.StepsLeft = b
	return 5
bc:
	cF = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bf+5))))
	if hE&32 != 0 {
		c = cF<<1 + 13
		goto a
	}
	if cF != 1 {
		c = cF<<1 + 5
		goto a
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+52))))
	if hF&1 != 0 {
		goto cu
	}
	fb = 3
	hG = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	if hG < fb {
		goto cv
	}
	fc = fb
cw:
	m.StepsLeft = b
	return fc
cu:
	m.StepsLeft = b
	return 3
cv:
	fc = 1
	goto cw
be:
	fh = *(*int32)(unsafe.Add(a, uint32(bP+40)))
	if fh == 0 {
		goto cx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(fd+60)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+12)))
	if 1 < hJ {
		goto cy
	}
	cG = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 40
	bR = bP + cG
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bR+8))))
	if hK != 0 {
		aJ = bQ
		goto e
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bR+9))))
	if hL != 0 {
		aJ = bQ
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+10))))
	if hM != 0 {
		aJ = bQ
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bR+11))))
	if hN != 0 {
		aJ = bQ
		goto e
	}
	fi = cG + 4
	if fi != 32 {
		cG = fi
		goto cz
	}
	aJ = 8
e:
	hO = *(*int32)(unsafe.Add(a, uint32(fh+4)))
	c = aJ + hO
	goto a
cx:
	m.StepsLeft = b
	return 33
cy:
	aJ = 8
	goto e
bf:
	if bS == 13 {
		goto cA
	}
	fj = 1
cB:
	fk = fj
	goto bg
cA:
	fj = 5
	goto cB
bh:
	fp = ac
	goto bm
bi:
	fm = fl
	goto bj
bk:
	fo = fl
	goto bl
bn:
	if 536870911 < c {
		goto cC
	}
	fq = c
cD:
	m.StepsLeft = b
	return fq
cC:
	fq = -226
	goto cD
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, hG, hH, hI, hJ, hK, f, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, z, ah, c, cz, eu, ai, aj, L, ak int32
	var az, al, G, ev, am, A, B, h1, h2, h3, h4, h5, h6, h7, d, h8 int32
	var h9, cA, an, W, ia, ew, aA, ib, ic, id, ie, ig, aB, ih, ii, ij int32
	var ik, il, H, ex, ey, cB, cC, im, in, io, ip, iq, ir, is, bg, it int32
	var ez, bh, bi, iu, eA, iv, eB, iw, ix, Q, iy, bj, cD, bk, bl, iz int32
	var eC, eD, bm, bn, iA, eE, iB, iC, eF, iD, eG, cE, iE, iF, eH, iG int32
	var eI, eJ, cF, cG, iH, iI, iJ, iK, eK, X, iL, eL, cH, cI, cJ, cK int32
	var cL, iM, iN, iO, iP, iQ, iR, aC, iS, iT, iU, iV, iW, bo, iX, iY int32
	var aD, aE, iZ, aF, i0, i1, i2, i3, i4, Y, i5, i6, i7, i8, i9, ja int32
	var jb, cM, aG, cN, eM, eN, bp, bq, jc, jd, je, jf, jg, jh, ji, br int32
	var jj, jk, eO, bs, bt, jl, jm, bu, jn, eP, eQ, jo, jp, aH, jq, eR int32
	var bv, jr, eS, js, eT, jt, ao, ju, eU, jv, eV, cO, cP, jw, jx, jy int32
	var cQ, jz, cR, cS, cT, cU, cV, jA, jB, jC, jD, jE, jF, Z, jG, jH int32
	var jI, eW, eX, jJ, cW, jK, eY, aI, eZ, jL, cX, cY, cZ, c0, c1, c2 int32
	var jM, e0, jN, jO, jP, jQ, jR, e1, jS, jT, c3, e2, jU, jV, jW, jX int32
	var jY, jZ, j0, e3, j1, j2, bw, j3, c4, c5, j4, e4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, e5, kd, ke, kf, kg, kh, c6, c7, ap, bx, ki, e6 int32
	var e7, e8, e9, by, aq, fa, aa, bz, fb, fc, aJ, kj, fd, C, c8, kk int32
	var kl, bA, fe, ar, bB, ff, fg, fh, fi, fj, km, fk, aK, bC, kn, fl int32
	var c9, ko, fm, da, db, dc, bD, dd, de, kp, kq, kr, fn, fo, fp, fq int32
	var fr, ks, fs, df, dg, dh, di, dj, dk, dl, kt, ft, dm, fu, fv, ku int32
	var fw, D, E, dn, do, aL, dp, aM, g, F, e, kv, aN, kw, kx, ky int32
	var kz, kA, aO, kB, kC, kD, kE, kF, I, fx, fy, dq, dr, kG, kH, kI int32
	var kJ, kK, kL, kM, bE, kN, fz, bF, bG, kO, fA, kP, fB, kQ, kR, R int32
	var kS, bH, ds, bI, bJ, kT, fC, fD, bK, bL, kU, fE, kV, kW, fF, kX int32
	var fG, dt, kY, kZ, fH, k0, fI, fJ, du, dv, k1, k2, k3, k4, fK, ab int32
	var k5, fL, dw, dx, dy, dz, dA, k6, k7, k8, k9, la, lb, aP, lc, ld int32
	var le, lf, lg, fM, bM, bN, bO, lh, fN, fO, bP, bQ, li, fP, lj, lk int32
	var ll, fQ, bR, lm, fR, fS, ln, lo, dB, fT, lp, fU, fV, fW, fX, J int32
	var lq, fY, bS, aQ, lr, fZ, aR, f0, f1, ls, dC, f2, lt, lu, f3, lv int32
	var bT, ac, bU, bV, bW, lw, bX, f4, dD, f5, f6, as, K, bY, lx, dE int32
	var f7, dF, dG, f8, ly, dH, f9, lz, lA, dI, ga, dJ, bZ, aS, aT, lB int32
	var b0, lC, lD, lE, lF, lG, b1, lH, lI, lJ, lK, ad, gb, gc, gd, lL int32
	var lM, lN, lO, lP, lQ, lR, b2, lS, lT, ge, lU, dK, N, lV, gf, b3 int32
	var lW, gg, dL, lX, gh, lY, lZ, b4, l3, l4, gi, l5, dM, l6, gj, gk int32
	var l7, l8, l9, dN, dO, dP, ma, mb, mc, md, me, mf, b5, mg, mh, mi int32
	var gl, mj, aU, mk, b6, ml, dQ, gm, mm, dR, gn, gp, mn, mo, gq, aV int32
	var mp, gr, dS, mq, gs, aW, gt, aX, gu, gv, mr, gw, ms, gx, mt, dT int32
	var aY, aZ, a0, a1, a2, mu, gy, gz, b7, b8, mv, gA, mw, mx, my, gB int32
	var b9, mz, gC, gD, mA, mB, dU, gE, mC, gF, gG, gH, dV, mD, ca, cb int32
	var mE, mF, mG, dW, mH, cc, cd, ce, cf, a3, a4, cg, O, P, mI, gI int32
	var gJ, mJ, gK, dX, dY, gL, mK, gM, gN, gO, gP, gQ, at, ae, S, gR int32
	var T, gS, au, mL, mM, mN, av, aw, mO, mP, mQ, mR, af, mS, a5, mT int32
	var mU, mV, mW, gT, dZ, mX, a6, gU, mY, gV, mZ, m0, a7, ax, gW, gX int32
	var a8, ay, m1, gY, gZ, g0, g1, ch, g2, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, m2, m3, ci, m4, m5, m6, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, m7, m8, m9, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, na int32
	var hd, nb, nc, he, hf, hg, ej, a9, hh, cj, ag, ck, cl, ba, cm, cn int32
	var nd, co, ne, nf, hi, hj, cp, cq, ng, hk, nh, ni, nj, hl, cr, nk int32
	var hm, hn, nl, nm, ek, U, nn, no, ho, hp, hq, cs, ct, np, hr, hs int32
	var el, bb, cu, nq, nr, ht, cv, bc, hu, hv, bd, ns, nt, nu, be, V int32
	var nv, bf, nw, nx, ny, nz, hw, cw, nA, hx, em, en, nB, hy, hz, eo int32
	var ep, nC, nD, nE, eq, cx, nF, hA, hB, er, nG, nH, es, nI, cy, nJ int32
	var nK, et, nL, hC, hD, hE, nM, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, nN, nO, nP, nQ, nR, nS, x, nT, nU, nV int32
	var hF int64
	y = 0
	hG = m.G1
	if hG == 2 {
		goto G
	}
	z = l0
	ah = l1
	c = l2
	cz = y
	eu = y
	ai = y
	aj = y
	L = y
	ak = y
	az = y
	al = y
	G = y
	ev = y
	am = y
	A = y
	B = y
H:
	h1 = m.G1
	if h1 == 2 {
		goto I
	}
	d = y
J:
	h8 = m.G1
	if h8 == 0 {
		goto K
	}
	an = eu
	W = ev
L:
	ia = m.G1
	ew = 0
	if base.B2i32(ia == ew)|base.B2i32(d == ew) != 0 {
		goto M
	}
N:
	iW = m.G1
	if iW != 0 {
		goto O
	}
	bo = base.B2i32(uint32(z) < 256)
P:
	iX = m.G1
	if iX == 0 {
		goto Q
	}
	aD = bo
	aE = an
R:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	cW = al
T:
	jK = m.G1
	if jK == 0 {
		c6 = aD
		c7 = aE
		ap = cW
		bx = am
		goto p
	}
	eY = aD
	aI = aE
	eZ = cW
U:
	jL = m.G1
	if jL == 0 {
		goto V
	}
	c0 = eY
	c1 = aI
	c2 = eZ
W:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 2) != 0 {
		goto X
	}
Y:
	kh = m.G1
	if kh == 0 {
		goto Z
	}
	c6 = c0
	c7 = c1
	ap = c2
	bx = am
p:
	ki = m.G1
	if ki == 0 {
		goto aa
	}
	e7 = c7
	e8 = ai
	e9 = az
ab:
	by = z
	aq = ah
	fa = c6
	aa = e7
	bz = e8
	fb = aj
	fc = ak
	aJ = e9
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = m.G1
	if kj == 0 {
		goto ad
	}
	C = fa
	c8 = fc
ae:
	kk = m.G1
	if kk == 0 {
		goto af
	}
	db = by
	dc = aq
	bD = aa
	dd = fb
	de = c8
ag:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 3) != 0 {
		goto ah
	}
ai:
	kr = m.G1
	if kr == 0 {
		goto aj
	}
	fn = db
	fo = dc
	fp = bD
	fq = dd
	fr = de
ak:
	ks = m.G1
	if ks != 0 {
		goto al
	}
	fs = aJ + 1
am:
	df = fn
	dg = fo
	dh = C
	di = fp
	dj = fq
	dk = fr
	dl = fs
an:
	kt = m.G1
	if kt == 0 {
		goto ao
	}
	fu = di
	fv = bz
ap:
	ku = m.G1
	if ku != 0 {
		goto aq
	}
	fw = 1
ar:
	D = df
	E = dg
	dn = dh
	do = fu
	aL = fv
	dp = dj
	aM = dk
	g = dl
	F = ap
	e = fw
as:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(d == 4) != 0 {
		goto at
	}
au:
	lg = m.G1
	if lg == 0 {
		goto av
	}
	bM = dn
	bN = do
	bO = dp
aw:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	bP = bM
	bQ = bN
ay:
	li = m.G1
	if bP != 0 {
		goto az
	}
	fP = 1
aA:
	if fP != 0 {
		goto aB
	}
	bR = bQ
aC:
	lm = m.G1
	if lm == 0 {
		goto aD
	}
	fU = bR
	fV = bO
aE:
	fW = bP
	fX = fU
	J = fV
aF:
	lq = m.G1
	if lq == 0 {
		goto aG
	}
	bS = fW
	aQ = fX
aH:
	lr = m.G1
	if lr == 0 {
		goto aI
	}
	ac = bS
	bU = aQ
	bV = aL
	bW = aM
aJ:
	lw = m.G1
	if lw == 0 {
		goto aK
	}
	as = ac
	K = bU
	bY = bV
aL:
	lx = m.G1
	if lx == 0 {
		goto aM
	}
	dJ = as
	bZ = bY
	aS = L
	aT = bW
aN:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
	aU = J
aP:
	mk = m.G1
	if mk == 0 {
		goto aQ
	}
	aW = dJ
	gt = bZ
	aX = aU
	gu = aS
	gv = aT
aR:
	mr = m.G1
	if mr == 0 {
		goto aS
	}
	dT = gt
	aY = gu
	aZ = gv
	a0 = G
	a1 = A
	a2 = B
aT:
	mu = m.G1
	if mu == 0 {
		goto aU
	}
	b7 = aW
	b8 = dT
aV:
	mv = m.G1
	if b8 != 0 {
		goto aW
	}
	gA = 1
aX:
	if gA != 0 {
		goto aY
	}
	b9 = b7
aZ:
	mz = m.G1
	if mz == 0 {
		goto a0
	}
	gF = b9
	gG = b8
a1:
	gH = gF
	dV = gG
a2:
	mD = m.G1
	if mD == 0 {
		goto a3
	}
	ca = gH
	cb = dV
a4:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 8) != 0 {
		goto a5
	}
	dW = ca
a6:
	mH = m.G1
	if mH == 0 {
		goto a7
	}
a8:
	cc = dW
	cd = K
	ce = cb
	cf = aX
	a3 = aY
	a4 = aZ
	cg = a0
	O = a1
	P = a2
f:
	mI = m.G1
	if mI == 0 {
		goto a9
	}
	gM = cc
	gN = cd
	gO = ce
	gP = cf
	gQ = a4
	at = cg
ba:
	ae = gM
	S = gN
	gR = gO
	T = gP
	gS = a3
	au = gQ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = m.G1
	if mL == 0 {
		goto bc
	}
	av = gR
	aw = gS
bd:
	mO = m.G1
	if mO == 0 {
		goto be
	}
bf:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 9) != 0 {
		goto bg
	}
	af = av
bh:
	mS = m.G1
	if mS == 0 {
		goto bi
	}
	a5 = aw
bj:
	mT = m.G1
	if mT|a5 != 0 {
		goto bk
	}
	dZ = af >> 1
bl:
	mX = m.G1
	if mX == 0 {
		goto bm
	}
	a6 = dZ
	gU = a5
bn:
	mY = m.G1
	if mY == 0 {
		goto bo
	}
	gW = a6
	gX = gU
bp:
	a8 = gW
	ay = gX
g:
	m1 = m.G1
	if m1 == 0 {
		goto bq
	}
	d0 = ae
	d1 = S
	d2 = a8
	d3 = T
	d4 = ay
	d5 = au
	d6 = at
	d7 = O
	d8 = P
br:
	m2 = m.G1
	if m2 == 0 {
		goto bs
	}
	ci = D
bt:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(d == 11) != 0 {
		goto bu
	}
bv:
	m6 = m.G1
	if m6 == 0 {
		goto bw
	}
	d9 = ci
	ea = d0
	eb = d1
	ec = d2
	ed = d3
	ee = d4
	ef = d5
	eg = d6
	eh = d7
	ei = d8
bx:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 12) != 0 {
		goto by
	}
bz:
	m9 = m.G1
	if m9 == 0 {
		goto bA
	}
	g3 = d9
	g4 = ea
	g5 = eb
	g6 = ec
	g7 = ed
	g8 = ee
	g9 = ef
	ha = eg
	hb = eh
	hc = ei
bB:
	na = m.G1
	if na == 0 {
		goto bC
	}
	he = g4
	hf = g5
	hg = g6
bD:
	ej = g3
	a9 = he
	hh = hf
	cj = hg
	ag = g7
	ck = g8
	cl = g9
	ba = ha
	cm = hb
	cn = hc
bE:
	nd = m.G1
	if nd == 0 {
		goto bF
	}
	co = hh
bG:
	ne = m.G1
	if ne == 0 {
		goto bH
	}
	cp = a9
	cq = co
bI:
	ng = m.G1
	if cp != 0 {
		goto bJ
	}
	hk = 1
bK:
	if hk != 0 {
		goto bL
	}
	cr = cq
bM:
	nk = m.G1
	if nk == 0 {
		goto bN
	}
	hp = cp
	hq = cr
bO:
	cs = hp
	ct = hq
h:
	np = m.G1
	if np == 0 {
		goto bP
	}
	el = cs
	bb = ct
	cu = cj
bQ:
	nq = m.G1
	if nq == 0 {
		goto bR
	}
	ht = el
bS:
	cv = ej
	bc = E
	hu = ht
	hv = bb
	bd = F
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = m.G1
	if ns == 0 {
		goto bU
	}
	be = hu
	V = hv
bV:
	nv = m.G1
	if nv == 0 {
		goto bW
	}
	bf = be
bX:
	nw = m.G1
	if nw|bf != 0 {
		goto bY
	}
	cw = V >> 1
bZ:
	nA = m.G1
	if nA == 0 {
		goto b0
	}
	em = bf
	en = cw
b1:
	nB = m.G1
	if nB == 0 {
		goto b2
	}
	eo = em
	ep = en
b3:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(d == 15) != 0 {
		goto b4
	}
b5:
	nE = m.G1
	if nE == 0 {
		goto b6
	}
	eq = eo
	cx = ep
q:
	nF = m.G1
	if nF == 0 {
		goto b7
	}
b8:
	er = cx
r:
	nG = m.G1
	if nG == 0 {
		goto b9
	}
	es = er
ca:
	nI = m.G1
	if nI|es&532676608 == 0 {
		goto s
	}
	cy = es
i:
	nJ = m.G1
	if nJ == 0 {
		goto cb
	}
s:
	nK = m.G1
	if nK == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + -64
	hK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(f)))
	hM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+40))
	hV = *(*int32)(unsafe.Add(a, uint32(f)+44))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+48))
	hX = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(f)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = hL
	ah = h0
	c = hM
	cz = hN
	eu = hO
	ai = hP
	aj = hQ
	L = hR
	ak = hS
	az = hT
	al = hU
	G = hV
	ev = hW
	am = hX
	A = hY
	B = hZ
	goto H
a:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = w
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = v
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - -64
	m.StepsLeft = b
	return 0
I:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	d = h7
	goto J
K:
	h9 = m.G0
	cA = h9 - 16
	m.G0 = cA
	an = cA
	W = cA
	goto L
M:
	aA = 0
	ib = m.G1
	if ib == 2 {
		goto cd
	}
	H = c
	ex = aA
	ey = aA
	cB = aA
	cC = aA
ce:
	im = m.G1
	if im == 2 {
		goto cf
	}
	bg = aA
cg:
	it = m.G1
	if it == 0 {
		goto ch
	}
	bh = ex
	bi = ey
ci:
	iu = m.G1
	if bi != 0 {
		goto cj
	}
	eA = 1
ck:
	if eA == 0 {
		X = bh
		goto b
	}
	iv = m.G1
	eB = 0
	if base.B2i32(iv == eB)|base.B2i32(bg == eB) != 0 {
		goto cl
	}
cm:
	ix = m.G1
	if ix == 0 {
		goto cn
	}
	bj = bh
	cD = bi
	bk = cB
	bl = cC
co:
	iz = m.G1
	if iz == 0 {
		goto cp
	}
	bm = bj
	bn = cD
cq:
	iA = m.G1
	if bn != 0 {
		goto cr
	}
	eE = 1
cs:
	if eE != 0 {
		goto ct
	}
	cE = bm
cu:
	iE = m.G1
	if iE == 0 {
		goto cv
	}
	eI = cE
	eJ = bn
cw:
	cF = eI
	cG = eJ
cx:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bg == 2) != 0 {
		goto cy
	}
cz:
	iJ = m.G1
	if iJ == 0 {
		goto cA
	}
	eK = cF
cB:
	X = eK
b:
	iL = m.G1
	eL = 3145728
	if base.B2i32(iL == 0)&base.B2i32(X&eL == eL) != 0 {
		goto cC
	}
t:
	iV = m.G1
	if iV == 1 {
		h = z
		i = ah
		j = cz
		k = an
		l = ai
		n = aj
		o = L
		p = ak
		q = az
		r = al
		s = G
		t = am
		u = A
		v = B
		w = 0
		goto a
	}
	goto N
cd:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 20
	ig = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(aB)))
	ii = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	il = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	H = ih
	ex = il
	ey = ii
	cB = ik
	cC = ij
	goto ce
j:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = cL
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cJ
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 20
	goto t
cf:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bg = is
	goto cg
ch:
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	bh = ez
	bi = base.B2i32(ez&1074288640 == 0)
	goto ci
cj:
	eA = iu
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn7421(m, H)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		cH = bh
		cI = bi
		cJ = cB
		cK = cC
		cL = 0
		goto j
	}
	goto cm
cn:
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if Q&8192 == 0 {
		X = Q
		goto b
	}
	if H == 0 {
		X = Q
		goto b
	}
	if H&3 != 0 {
		X = Q
		goto b
	}
	if Q&1073745920 == 0 {
		X = Q
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bj = Q
	cD = 1
	bk = base.B2i32(uint32(Q&532676608) < 12582912)
	bl = iy
	goto co
cp:
	if bk != 0 {
		cF = bj
		cG = cD
		goto cx
	}
	eC = 127
	eD = int32(uint32(bj)>>22) & eC
	bm = eD
	bn = base.B2i32(eD != eC)
	goto cq
cr:
	eE = iA
	goto cs
ct:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bg == 1) != 0 {
		goto cD
	}
	eG = bm
cE:
	cE = eG
	goto cu
cD:
	m.StepsLeft = b - 1
	iC = Fn3462(m, H)
	a = m.M
	b = m.StepsLeft
	eF = 1
	iD = m.G1
	if iD == eF {
		cH = bm
		cI = bn
		cJ = bk
		cK = bl
		cL = eF
		goto j
	}
	eG = iC
	goto cE
cv:
	m.StepsLeft = b - 1
	iF = Fn3469(m, cE)
	a = m.M
	b = m.StepsLeft
	eH = iF + 12
	iG = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = eH
	eJ = iG
	goto cw
cy:
	m.StepsLeft = b - 1
	Fn7411(m, H, bl, 0, cG)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		cH = cF
		cI = cG
		cJ = bk
		cK = bl
		cL = 2
		goto j
	}
	goto cz
cA:
	iK = *(*int32)(unsafe.Add(a, uint32(H)))
	eK = iK
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(H))) = X & -3145729
	goto t
O:
	bo = cz
	goto P
Q:
	if bo != 0 {
		eY = bo
		aI = an
		eZ = al
		goto U
	}
	iY = base.B2i32(1073741824 <= uint32(z))
	if 1073741824 <= uint32(z) {
		c0 = iY
		c1 = an
		c2 = al
		goto W
	}
	aD = z << 2
	aE = an + 12
	goto R
S:
	aF = 0
	i0 = m.G1
	if i0 == 2 {
		goto cF
	}
	cM = aE
	aG = aD
	cN = 1
	eM = aF
	eN = aF
	bp = aF
	bq = aF
cG:
	jc = m.G1
	if jc == 2 {
		goto cH
	}
	br = aF
cI:
	jj = m.G1
	if jj == 0 {
		goto cJ
	}
	bs = eM
	bt = eN
cK:
	jl = m.G1
	if jl == 0 {
		goto cL
	}
	bu = cM
cM:
	jn = m.G1
	eP = 0
	if base.B2i32(jn == eP)|base.B2i32(br == eP) != 0 {
		goto cN
	}
cO:
	jp = m.G1
	if jp == 0 {
		goto cP
	}
	aH = bu
cQ:
	jq = m.G1
	if jq == 0 {
		goto cR
	}
	bv = bs
cS:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(br == 1) != 0 {
		goto cT
	}
	ao = bv
cU:
	ju = m.G1
	if ju == 0 {
		goto cV
	}
	cO = bp
	cP = bq
cW:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(br == 2) != 0 {
		goto cX
	}
	cQ = aH
cY:
	jz = m.G1
	if jz == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eX = 1
	jJ = m.G1
	if jJ == eX {
		h = z
		i = ah
		j = aD
		k = aE
		l = ai
		n = aj
		o = L
		p = ak
		q = az
		r = al
		s = G
		t = am
		u = A
		v = B
		w = eX
		goto a
	}
	cW = eW
	goto T
cF:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 28
	i4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	i6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	jb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cM = i5
	aG = jb
	cN = i6
	eM = i7
	eN = i8
	bp = i9
	bq = ja
	goto cG
k:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = cV
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = cU
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 28
	eW = 0
	goto u
cH:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	br = ji
	goto cI
cJ:
	jk = m.G0
	eO = jk - 16
	m.G0 = eO
	bs = base.B2i32(0 <= aG)
	bt = eO
	goto cK
cL:
	if bs != 0 {
		aH = cM
		goto cQ
	}
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = jm
	goto cM
cN:
	eQ = 0
	m.StepsLeft = b - 1
	Fn3887(m, bu, 16963171, eQ)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		cR = bu
		cS = bs
		cT = bp
		cU = bq
		cV = eQ
		goto k
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	eR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eR
	bv = eR
	goto cS
cT:
	eS = 0
	m.StepsLeft = b - 1
	js = Fn4353(m, bv, eS, 32794, 1610612736, eS, 16)
	a = m.M
	b = m.StepsLeft
	eT = 1
	jt = m.G1
	if jt == eT {
		cR = aH
		cS = bv
		cT = bp
		cU = bq
		cV = eT
		goto k
	}
	ao = js
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	eU = ao + 12
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(jv)
	eV = ao + 4
	*(*int64)(unsafe.Add(a, uint32(eV))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = ao
	cO = eU
	cP = eV
	goto cW
cX:
	m.StepsLeft = b - 1
	jx = Fn4485(m, aG)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		cR = aH
		cS = ao
		cT = cO
		cU = cP
		cV = 2
		goto k
	}
	cQ = jx
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(cN)
	m.G0 = bt + 16
	eW = cQ
	goto u
V:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cX
	cY = (z<<2 + 15) & -16
	cZ = aI - cY
	m.G0 = cZ
	if z != 0 {
		c6 = cY
		c7 = aI
		ap = cZ
		bx = cX
		goto p
	}
	D = z
	E = ah
	dn = cY
	do = aI
	aL = ai
	dp = aj
	aM = ak
	g = 0
	F = cZ
	e = cX
	goto as
X:
	e0 = 0
	jN = m.G1
	if jN == 2 {
		goto c0
	}
	c3 = z
	e2 = e0
c1:
	jU = m.G1
	if jU == 2 {
		goto c2
	}
	e3 = e0
c3:
	j1 = m.G1
	if j1 == 0 {
		goto c4
	}
	c4 = c3
	c5 = e2
c5:
	j4 = m.G1
	e4 = 0
	if base.B2i32(j4 == e4)|base.B2i32(e3 == e4) != 0 {
		goto c6
	}
c7:
	j6 = m.G1
	if j6 == 0 {
		goto c8
	}
c9:
	kg = m.G1
	if kg == 1 {
		h = z
		i = ah
		j = c0
		k = c1
		l = ai
		n = aj
		o = L
		p = ak
		q = az
		r = c2
		s = G
		t = am
		u = A
		v = B
		w = 2
		goto a
	}
	goto Y
c0:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 8
	jR = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(e1)))
	jT = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	c3 = jS
	e2 = jT
	goto c1
da:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = 0
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = c4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = c5
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 8
	goto c9
c2:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	e3 = j0
	goto c3
c4:
	j2 = m.G0
	bw = j2 - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw))) = c3
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 4
	j3 = *(*int32)(unsafe.Add(a, _consts[3]))
	c4 = j3
	c5 = bw
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3887(m, c4, 16956367, c5)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		goto da
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	e6 = 0
	e7 = e6
	e8 = z
	e9 = e6
	goto ab
ad:
	fd = *(*int32)(unsafe.Add(a, uint32(aq+aa)))
	C = fd
	c8 = base.B2i32(fd == 0)
	goto ae
af:
	if c8 != 0 {
		goto v
	}
	if C&3 != 0 {
		goto v
	}
	kl = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = kl & 31
db:
	*(*int32)(unsafe.Add(a, uint32(aa+ap))) = ar
	bB = ar - 5
	switch bB {
	case 0:
		goto dc
	default:
		fh = aq
		fi = ar
		fj = bB
	case 5, 16:
		fn = by
		fo = aq
		fp = aa
		fq = ar
		fr = bB
		goto ak
	}
dd:
	km = *(*int32)(unsafe.Add(a, _consts[40]))
	if C == 0 {
		goto w
	}
	if C&3 != 0 {
		goto w
	}
	aK = C + 4
d:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bC == 0 {
		goto de
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if kn&8220 != 0 {
		goto df
	}
	fm = bC
dg:
	da = fm
dh:
	*(*int32)(unsafe.Add(a, uint32(W))) = da
	db = da
	dc = fh
	bD = km
	dd = fi
	de = fj
	goto ag
di:
	fg = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(aa+ap))) = fg
	fh = fg
	fi = bA
	fj = fe
	goto dd
v:
	bA = base.I32_rotl(C, int32(31))
	if uint32(bA) <= 5 {
		goto dj
	}
dk:
	ar = C&1 | 20
	goto db
dj:
	fe = int32(base.Ui32(int32(43))>>(uint(bA)%32)) & 1
	if fe != 0 {
		goto di
	}
	goto dk
dc:
	ff = *(*int32)(unsafe.Add(a, uint32(C+12)))
	df = by
	dg = aq
	dh = ff
	di = aa
	dj = ar
	dk = bB
	dl = aJ + ff
	goto an
w:
	switch C {
	case 0:
		aK = 18728596
		goto d
	default:
	case 2:
		goto dl
	case 6:
		goto dm
	}
	if C&1 != 0 {
		goto dn
	}
	fk = 18730076
do:
	aK = fk
	goto d
dm:
	aK = 18728592
	goto d
dl:
	aK = 18728588
	goto d
dn:
	fk = 18728524
	goto do
de:
	da = 0
	goto dh
df:
	fl = bC
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(fl+20)))
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if ko&8220 != 0 {
		fl = c9
		goto dp
	}
	fm = c9
	goto dg
ah:
	m.StepsLeft = b - 1
	Fn3887(m, bD, 16960417, W)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = db
		i = dc
		j = C
		k = bD
		l = bz
		n = dd
		o = L
		p = de
		q = aJ
		r = ap
		s = G
		t = bx
		u = A
		v = B
		w = 3
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fs = aJ
	goto am
ao:
	ft = di + 4
	dm = bz - 1
	if dm != 0 {
		by = df
		aq = dg
		fa = dh
		aa = ft
		bz = dm
		fb = dj
		fc = dk
		aJ = dl
		goto ac
	}
	fu = ft
	fv = dm
	goto ap
aq:
	fw = bx
	goto ar
at:
	aN = 0
	kw = m.G1
	if kw == 2 {
		goto dq
	}
	I = c
	fx = aN
	fy = aN
	dq = aN
	dr = aN
dr:
	kG = m.G1
	if kG == 2 {
		goto ds
	}
	bE = aN
dt:
	kN = m.G1
	if kN == 0 {
		goto du
	}
	bF = fx
	bG = fy
dv:
	kO = m.G1
	if bG != 0 {
		goto dw
	}
	fA = 1
dx:
	if fA == 0 {
		ab = bF
		goto c
	}
	kP = m.G1
	fB = 0
	if base.B2i32(kP == fB)|base.B2i32(bE == fB) != 0 {
		goto dy
	}
dz:
	kR = m.G1
	if kR == 0 {
		goto dA
	}
	bH = bF
	ds = bG
	bI = dq
	bJ = dr
dB:
	kT = m.G1
	if kT == 0 {
		goto dC
	}
	bK = bH
	bL = ds
dD:
	kU = m.G1
	if bL != 0 {
		goto dE
	}
	fE = 1
dF:
	if fE != 0 {
		goto dG
	}
	dt = bK
dH:
	kY = m.G1
	if kY == 0 {
		goto dI
	}
	fI = dt
	fJ = bL
dJ:
	du = fI
	dv = fJ
dK:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(bE == 2) != 0 {
		goto dL
	}
dM:
	k3 = m.G1
	if k3 == 0 {
		goto dN
	}
	fK = du
dO:
	ab = fK
c:
	k5 = m.G1
	fL = 3145728
	if base.B2i32(k5 == 0)&base.B2i32(ab&fL == fL) != 0 {
		goto dP
	}
x:
	lf = m.G1
	if lf == 1 {
		h = D
		i = E
		j = dn
		k = do
		l = aL
		n = dp
		o = L
		p = aM
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 4
		goto a
	}
	goto au
dq:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 20
	kA = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(aO)))
	kC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	I = kB
	fx = kF
	fy = kC
	dq = kE
	dr = kD
	goto dr
l:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = dA
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = dy
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 20
	goto x
ds:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bE = kM
	goto dt
du:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	bF = fz
	bG = base.B2i32(fz&1074288640 == 0)
	goto dv
dw:
	fA = kO
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn7421(m, I)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		dw = bF
		dx = bG
		dy = dq
		dz = dr
		dA = 0
		goto l
	}
	goto dz
dA:
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if R&8192 == 0 {
		ab = R
		goto c
	}
	if I == 0 {
		ab = R
		goto c
	}
	if I&3 != 0 {
		ab = R
		goto c
	}
	if R&1073745920 == 0 {
		ab = R
		goto c
	}
	kS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	bH = R
	ds = 1
	bI = base.B2i32(uint32(R&532676608) < 12582912)
	bJ = kS
	goto dB
dC:
	if bI != 0 {
		du = bH
		dv = ds
		goto dK
	}
	fC = 127
	fD = int32(uint32(bH)>>22) & fC
	bK = fD
	bL = base.B2i32(fD != fC)
	goto dD
dE:
	fE = kU
	goto dF
dG:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bE == 1) != 0 {
		goto dQ
	}
	fG = bK
dR:
	dt = fG
	goto dH
dQ:
	m.StepsLeft = b - 1
	kW = Fn3462(m, I)
	a = m.M
	b = m.StepsLeft
	fF = 1
	kX = m.G1
	if kX == fF {
		dw = bK
		dx = bL
		dy = bI
		dz = bJ
		dA = fF
		goto l
	}
	fG = kW
	goto dR
dI:
	m.StepsLeft = b - 1
	kZ = Fn3469(m, dt)
	a = m.M
	b = m.StepsLeft
	fH = kZ + 12
	k0 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = fH
	fJ = k0
	goto dJ
dL:
	m.StepsLeft = b - 1
	Fn7411(m, I, bJ, 0, dv)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		dw = du
		dx = dv
		dy = bI
		dz = bJ
		dA = 2
		goto l
	}
	goto dM
dN:
	k4 = *(*int32)(unsafe.Add(a, uint32(I)))
	fK = k4
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(I))) = ab & -3145729
	goto x
av:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(uint32(fM&532676608) < 12582912)
	bN = fM
	bO = 1
	goto aw
ax:
	if bM != 0 {
		fW = bM
		fX = bN
		J = bO
		goto aF
	}
	fN = 127
	fO = int32(uint32(bN)>>22) & fN
	bP = base.B2i32(fO != fN)
	bQ = fO
	goto ay
az:
	fP = li
	goto aA
aB:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 5) != 0 {
		goto dS
	}
	fQ = bQ
dT:
	bR = fQ
	goto aC
dS:
	m.StepsLeft = b - 1
	lk = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		h = D
		i = E
		j = bP
		k = bQ
		l = aL
		n = bO
		o = L
		p = aM
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 5
		goto a
	}
	fQ = lk
	goto dT
aD:
	fR = 0
	if bR < fR {
		dB = fR
		goto y
	}
	fS = bR & 16777215
	ln = *(*int32)(unsafe.Add(a, _consts[12]))
	if ln <= fS {
		dB = 0
		goto y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fS<<4)+uint32(_consts[13])))
	dB = lo
y:
	fT = dB + 12
	lp = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = fT
	fV = lp
	goto aE
aG:
	fY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bS = base.B2i32(g^2147483647 < fY)
	aQ = fY
	goto aH
aI:
	if bS != 0 {
		d0 = bS
		d1 = aQ
		d2 = aL
		d3 = J
		d4 = L
		d5 = aM
		d6 = G
		d7 = A
		d8 = B
		goto br
	}
	fZ = aQ + g
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	f0 = aR & 8192
	if f0 == 0 {
		goto dU
	}
	if aR&1073745920 != 0 {
		bT = aQ
		goto z
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bT = lv
z:
	ac = fZ
	bU = bT
	bV = base.B2i32(fZ <= bT)
	bW = f0
	goto aJ
dU:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	if aR&31 != 26 {
		goto e
	}
	if aR&118810 == 53274 {
		goto e
	}
	if aR&131072 != 0 {
		goto dV
	}
	f1 = 1610612736
dW:
	dC = f1
dX:
	f2 = 66584576
	if dC&f2 != f2 {
		goto dY
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(lt+16))))
	f3 = lu
dZ:
	bT = f3 - J - 16
	goto z
e:
	ls = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dC = ls
	goto dX
dV:
	f1 = 1879048193
	goto dW
dY:
	f3 = int32(uint32(dC)>>17)&508 + 12
	goto dZ
aK:
	if bV != 0 {
		cc = ac
		cd = bU
		ce = bV
		cf = J
		a3 = L
		a4 = bW
		cg = G
		O = A
		P = B
		goto f
	}
	if 1073741822 < ac {
		goto d0
	}
	bX = bU
d1:
	if bX < ac {
		goto d2
	}
	f5 = bX
d3:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	as = f6
	K = f5
	bY = f6 & 8192
	goto aL
d0:
	bX = ac
	goto d1
d2:
	f4 = bX
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = J + f4<<1
	if dD < ac {
		f4 = dD
		goto d4
	}
	f5 = dD
	goto d3
aM:
	if bY != 0 {
		aW = as
		gt = bY
		aX = J
		gu = L
		gv = bW
		goto aR
	}
	dE = K + J
	f7 = 0
	dF = c & 3
	dG = base.B2i32(c == f7) | base.B2i32(dF != f7)
	if dG != 0 {
		goto m
	}
	if as&31 != 26 {
		goto m
	}
	if as&118810 == 53274 {
		goto m
	}
	if as&131072 != 0 {
		goto d5
	}
	f8 = 1610612736
d6:
	dH = f8
d7:
	f9 = 66584576
	if dH&f9 != f9 {
		goto d8
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(lz+16))))
	dI = lA
d9:
	ga = base.B2i32(dE <= dI-16)
	if dE <= dI-16 {
		cc = ga
		cd = K
		ce = dG
		cf = J
		a3 = dE
		a4 = dF
		cg = G
		O = A
		P = B
		goto f
	}
	dJ = ga
	bZ = dG
	aS = c + 16
	aT = dF
	goto aN
m:
	ly = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dH = ly
	goto d7
d5:
	f8 = 1879048193
	goto d6
d8:
	dI = int32(uint32(dH)>>17)&508 + 12
	goto d9
aO:
	b0 = 0
	lC = m.G1
	if lC == 2 {
		goto ea
	}
	ad = K
	gb = b0
	gc = b0
	gd = b0
eb:
	lL = m.G1
	if lL == 2 {
		goto ec
	}
	b2 = b0
ed:
	lS = m.G1
	if lS == 0 {
		goto ee
	}
	dK = gb
	N = gc
	hF = 0
ef:
	lV = m.G1
	if lV == 0 {
		goto eg
	}
	dL = gd
eh:
	lX = m.G1
	gh = 0
	if base.B2i32(lX == gh)|base.B2i32(b2 == gh) != 0 {
		goto ei
	}
ej:
	lZ = m.G1
	if lZ == 0 {
		goto ek
	}
	b4 = dL
el:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(b2 == 1) != 0 {
		goto em
	}
	dM = ad
en:
	l6 = m.G1
	if l6 == 0 {
		goto eo
	}
	gj = dM
	gk = b4
ep:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(b2 == 2) != 0 {
		goto eq
	}
er:
	l9 = m.G1
	if l9 == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mj = m.G1
	if mj == 1 {
		h = D
		i = E
		j = dJ
		k = K
		l = bZ
		n = J
		o = aS
		p = aT
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 6
		goto a
	}
	aU = gl
	goto aP
ea:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 16
	lG = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(b1)))
	lI = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ad = lH
	gb = lK
	gc = lI
	gd = lJ
	goto eb
n:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = dP
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dN
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dK
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 16
	gl = 0
	goto A
ec:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	b2 = lR
	goto ed
ee:
	lT = m.G0
	ge = lT - 32
	m.G0 = ge
	lU = *(*int32)(unsafe.Add(a, _consts[3]))
	dK = lU
	N = ge
	hF = base.I64_extend_i32_u(ad)
	goto ef
eg:
	gf = base.I32_wrap_i64(hF)
	b3 = J + gf
	if uint32(gf) <= uint32(b3) {
		b4 = b3
		goto el
	}
	m.StepsLeft = b - 1
	lW = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	if lW != 0 {
		gj = ad
		gk = b3
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(N+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = J
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(N))) = gg
	dL = b3
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4345(m, dK, 16889450, N)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		dN = ad
		dO = dL
		dP = 0
		goto n
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	m.StepsLeft = b - 1
	l4 = Fn4485(m, b4)
	a = m.M
	b = m.StepsLeft
	gi = 1
	l5 = m.G1
	if l5 == gi {
		dN = ad
		dO = b4
		dP = gi
		goto n
	}
	dM = l4
	goto en
eo:
	m.G0 = N + 32
	gl = dM
	goto A
eq:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		dN = gj
		dO = gk
		dP = 2
		goto n
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&8192 != 0 {
		goto et
	}
	dQ = aS
eu:
	if bZ != 0 {
		goto o
	}
	if b6&31 != 26 {
		goto o
	}
	if b6&127002 == 53274 {
		goto o
	}
	if b6&131072 != 0 {
		goto ev
	}
	gm = 1610612736
ew:
	dR = gm
ex:
	gn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gp = 66584576
	if dR&gp != gp {
		goto ey
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(mn+16))))
	gq = mo
ez:
	aV = gq - 16
	mp = base.B2i32(aV == 0)
	if aV == 0 {
		dS = mp
		goto B
	}
	gr = base.B2i32(aV == 0)
	if aV == 0 {
		dS = gr
		goto B
	}
	base.MemoryCopy(m, aU, dQ, aV)
	dS = gr
B:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = gn
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aU
	if c == 0 {
		goto C
	}
	if aT != 0 {
		goto C
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mq&-405505 | 8192
C:
	gs = c + 20
	*(*int32)(unsafe.Add(a, uint32(gs))) = K
	cc = gs
	cd = K
	ce = gn
	cf = aU
	a3 = dQ
	a4 = aT
	cg = dS
	O = A
	P = B
	goto f
et:
	ml = *(*int32)(unsafe.Add(a, uint32(aS)))
	dQ = ml
	goto eu
o:
	mm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dR = mm
	goto ex
ev:
	gm = 1879048193
	goto ew
ey:
	gq = int32(uint32(dR)>>17)&508 + 12
	goto ez
aS:
	gw = c + 20
	ms = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = c + 16
	mt = *(*int32)(unsafe.Add(a, uint32(gx)))
	dT = 1
	aY = ms
	aZ = gw
	a0 = gx
	a1 = mt
	a2 = base.B2i32(uint32(aW&532676608) < 12582912)
	goto aT
aU:
	if a2 != 0 {
		gH = aW
		dV = dT
		goto a2
	}
	gy = 127
	gz = int32(uint32(aW)>>22) & gy
	b7 = gz
	b8 = base.B2i32(gz != gy)
	goto aV
aW:
	gA = mv
	goto aX
aY:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 7) != 0 {
		goto eA
	}
	gB = b7
eB:
	b9 = gB
	goto aZ
eA:
	m.StepsLeft = b - 1
	mx = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		h = D
		i = E
		j = b7
		k = K
		l = b8
		n = aX
		o = aY
		p = aZ
		q = g
		r = F
		s = a0
		t = e
		u = a1
		v = a2
		w = 7
		goto a
	}
	gB = mx
	goto eB
a0:
	gC = 0
	if b9 < gC {
		dU = gC
		goto D
	}
	gD = b9 & 16777215
	mA = *(*int32)(unsafe.Add(a, _consts[12]))
	if mA <= gD {
		dU = 0
		goto D
	}
	mB = *(*int32)(unsafe.Add(a, uint32(gD<<4)+uint32(_consts[13])))
	dU = mB
D:
	gE = dU + 12
	mC = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = gE
	gG = mC
	goto a1
a3:
	ca = K + aX
	cb = dV + aY
	goto a4
a5:
	m.StepsLeft = b - 1
	mF = Fn4501(m, a1, ca, cb)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		h = D
		i = E
		j = ca
		k = K
		l = cb
		n = aX
		o = aY
		p = aZ
		q = g
		r = F
		s = a0
		t = e
		u = a1
		v = a2
		w = 8
		goto a
	}
	dW = mF
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = K
	*(*int32)(unsafe.Add(a, uint32(a0))) = dW
	goto a8
a9:
	gI = c + 16
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gJ&8192 != 0 {
		goto eC
	}
	gK = gI
eD:
	dX = c + 12
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	gL = gK + dY
	mK = base.B2i32(e == 0)
	if e == 0 {
		ej = D
		a9 = gJ
		hh = mK
		cj = dY
		ag = gL
		ck = a3
		cl = a4
		ba = dX
		cm = O
		cn = P
		goto bE
	}
	gM = F
	gN = E
	gO = dY
	gP = gL
	gQ = D
	at = dX
	goto ba
eC:
	mJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = mJ
	goto eD
bc:
	mM = *(*int32)(unsafe.Add(a, uint32(ae)))
	mN = *(*int32)(unsafe.Add(a, uint32(S)))
	av = mN
	aw = mM - 5
	goto bd
be:
	switch aw {
	case 0:
		a6 = av
		gU = aw
		goto bn
	default:
		d9 = D
		ea = ae
		eb = S
		ec = av
		ed = T
		ee = aw
		ef = au
		eg = at
		eh = O
		ei = P
		goto bx
	case 5, 16:
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	mQ = Fn5851(m, av, 511)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		h = D
		i = E
		j = ae
		k = S
		l = av
		n = T
		o = aw
		p = au
		q = g
		r = F
		s = at
		t = e
		u = O
		v = P
		w = 9
		goto a
	}
	af = mQ
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(S))) = af
	a5 = base.B2i32(af&1 == 0)
	goto bj
bk:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 10) != 0 {
		goto eE
	}
	gT = af
eF:
	dZ = gT
	goto bl
eE:
	m.StepsLeft = b - 1
	mV = Fn5792(m, af)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		h = D
		i = E
		j = ae
		k = S
		l = af
		n = T
		o = a5
		p = au
		q = g
		r = F
		s = at
		t = e
		u = O
		v = P
		w = 10
		goto a
	}
	gT = mV
	goto eF
bm:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dZ)
	a8 = 1
	ay = a5
	goto g
bo:
	gV = a6 + 16
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if mZ&32 != 0 {
		goto eG
	}
	a7 = gV
eH:
	ax = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if ax == 0 {
		a8 = ax
		ay = a7
		goto g
	}
	if ax == 0 {
		a8 = ax
		ay = a7
		goto g
	}
	base.MemoryCopy(m, T, a7, ax)
	gW = ax
	gX = a7
	goto bp
eG:
	m0 = *(*int32)(unsafe.Add(a, uint32(gV)))
	a7 = m0
	goto eH
bq:
	gY = 4
	gZ = S + gY
	g0 = ae + gY
	g1 = a8 + T
	ch = au - 1
	g2 = base.B2i32(ch == 0)
	if ch == 0 {
		g3 = D
		g4 = g0
		g5 = gZ
		g6 = g2
		g7 = g1
		g8 = ay
		g9 = ch
		ha = at
		hb = O
		hc = P
		goto bB
	}
	ae = g0
	S = gZ
	gR = g2
	T = g1
	gS = ay
	au = ch
	goto bb
bs:
	m3 = *(*int32)(unsafe.Add(a, _consts[3]))
	ci = m3
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3887(m, ci, 16861403, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		h = ci
		i = E
		j = d0
		k = d1
		l = d2
		n = d3
		o = d4
		p = d5
		q = g
		r = F
		s = d6
		t = e
		u = d7
		v = d8
		w = 11
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = b - 1
	Fn3907(m, 16896502, 0)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		h = d9
		i = E
		j = ea
		k = eb
		l = ec
		n = ed
		o = ee
		p = ef
		q = g
		r = F
		s = eg
		t = e
		u = eh
		v = ei
		w = 12
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	hd = c + 12
	nb = *(*int32)(unsafe.Add(a, uint32(hd)))
	nc = *(*int32)(unsafe.Add(a, uint32(c)))
	he = nc
	hf = hd
	hg = nb
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + g
	co = base.B2i32(12582911 < uint32(a9&532676608))
	goto bG
bH:
	if co != 0 {
		hi = 127
		hj = int32(uint32(a9)>>22) & hi
		cp = base.B2i32(hj != hi)
		cq = hj
		goto bI
	}
	nf = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(nf)
	cs = a9
	ct = co
	goto h
bJ:
	hk = ng
	goto bK
bL:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d == 13) != 0 {
		goto eI
	}
	hl = cq
eJ:
	cr = hl
	goto bM
eI:
	m.StepsLeft = b - 1
	ni = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		h = ej
		i = E
		j = cp
		k = cq
		l = cj
		n = ag
		o = ck
		p = cl
		q = g
		r = F
		s = ba
		t = e
		u = cm
		v = cn
		w = 13
		goto a
	}
	hl = ni
	goto eJ
bN:
	hm = 0
	if cr < hm {
		ek = hm
		goto E
	}
	hn = cr & 16777215
	nl = *(*int32)(unsafe.Add(a, _consts[12]))
	if nl <= hn {
		ek = 0
		goto E
	}
	nm = *(*int32)(unsafe.Add(a, uint32(hn<<4)+uint32(_consts[13])))
	ek = nm
E:
	U = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	nn = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(nn)
	no = base.B2i32(U < 2)
	if U < 2 {
		cs = no
		ct = U
		goto h
	}
	ho = base.B2i32(U == 0)
	if U == 0 {
		cs = ho
		ct = U
		goto h
	}
	base.MemoryFill(m, ag, int32(0), U)
	hp = ho
	hq = U
	goto bO
bP:
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	hs = hr & 3145728
	el = hs
	bb = hr
	cu = base.B2i32(hs == 2097152)
	goto bQ
bR:
	if cu != 0 {
		es = bb
		goto ca
	}
	if el != 1048576 {
		cy = bb
		goto i
	}
	nr = base.B2i32(e == 0)
	if e == 0 {
		cy = bb
		goto i
	}
	ht = nr
	goto bS
bU:
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	nu = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = nu - 5
	V = nt
	goto bV
bW:
	switch be {
	case 0:
		em = be
		en = V
		goto b1
	default:
		eo = be
		ep = V
		goto b3
	case 5, 16:
	}
	bf = base.B2i32(V&1 == 0)
	goto bX
bY:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 14) != 0 {
		goto eK
	}
	hw = V
eL:
	cw = hw
	goto bZ
eK:
	m.StepsLeft = b - 1
	ny = Fn5792(m, V)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		h = cv
		i = bc
		j = bf
		k = V
		l = cu
		n = ag
		o = ck
		p = cl
		q = g
		r = bd
		s = ba
		t = e
		u = cm
		v = cn
		w = 14
		goto a
	}
	hw = ny
	goto eL
b0:
	hx = base.B2i32(127 < uint32(cw))
	if 127 < uint32(cw) {
		er = hx
		goto r
	}
	eq = bf
	cx = hx
	goto q
b2:
	hy = *(*int32)(unsafe.Add(a, uint32(en)))
	hz = base.B2i32(hy&3145728 == 1048576)
	if hy&3145728 == 1048576 {
		eq = em
		cx = hz
		goto q
	}
	er = hz
	goto r
b4:
	m.StepsLeft = b - 1
	Fn3907(m, 16896502, 0)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		h = cv
		i = bc
		j = eo
		k = ep
		l = cu
		n = ag
		o = ck
		p = cl
		q = g
		r = bd
		s = ba
		t = e
		u = cm
		v = cn
		w = 15
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	hA = 4
	hB = cv - 1
	if hB != 0 {
		cv = hB
		bc = bc + hA
		hu = eq
		hv = cx
		bd = bd + hA
		goto bT
	}
	goto b8
b9:
	nH = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = nH
	goto i
cb:
	*(*int32)(unsafe.Add(a, uint32(c))) = cy & -3145729
	goto s
cc:
	et = W + 12
	nL = *(*int32)(unsafe.Add(a, uint32(et)))
	if nL == 0 {
		goto F
	}
	hC = *(*int32)(unsafe.Add(a, uint32(et)))
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(et))) = hD
	if hC == hD {
		goto F
	}
	hE = hC + 4
	nM = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(hE))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, nM)
	a = m.M
	b = m.StepsLeft
F:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
}
func Fn7538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, h0, h1, h2, h3, h4, v, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, q, a9, o, ak, al, S, eO, aD, eP, eQ, O, H, ii int32
	var ij, ik, il, im, in, io, d, ip, eR, c2, iq, c3, c, aE, ir, eS int32
	var is, eT, it, iu, c4, iv, D, iw, eU, T, ba, ix, eV, eW, eX, c5 int32
	var c6, iy, iz, eY, iA, c7, iB, bb, c8, iC, iD, iE, E, iF, eZ, bc int32
	var bd, iG, e0, e1, be, bf, iH, e2, iI, iJ, iK, e3, bg, iL, e4, e5 int32
	var e6, iM, iN, c9, iO, iP, iQ, e7, bh, bi, bj, iR, iS, iT, da, iU int32
	var iV, e8, e9, fa, fb, bk, iW, db, aF, iX, fc, fd, F, aG, bl, iY int32
	var fe, ff, bm, bn, iZ, fg, i0, i1, i2, fh, bo, i3, fi, fj, fk, i4 int32
	var i5, dc, i6, i7, fl, i8, bp, bq, br, i9, ja, jb, dd, jc, jd, fm int32
	var fn, fo, de, fp, je, fq, am, fr, df, aH, jf, fs, bs, p, jg, bt int32
	var ft, jh, fu, ji, jj, fv, aI, fw, jk, jl, fx, aJ, fy, fz, jm, fA int32
	var fB, fC, fD, U, V, dg, dh, jn, jo, bu, bv, jp, fE, jq, jr, an int32
	var js, jt, fF, di, ju, jv, jw, dj, jx, bw, ao, jy, fG, fH, fI, fJ int32
	var jz, aK, bx, dk, w, jA, jB, ap, P, jC, aq, jD, jE, fK, fL, jF int32
	var ar, jG, fM, jH, fN, fO, jI, jJ, fP, by, dl, fQ, jK, fR, dm, dn int32
	var jL, do, dp, fS, fT, dq, bz, fU, jM, fV, fW, bA, jN, fX, fY, fZ int32
	var dr, as, bB, aL, u, jO, aM, jP, jQ, jR, jS, jT, at, jU, jV, jW int32
	var jX, jY, jZ, ds, au, bC, f0, bD, bE, j0, j1, j2, j3, j4, j5, j6 int32
	var aN, j7, j8, bF, bG, W, j9, f1, ka, kb, f2, kc, kd, bH, ke, f3 int32
	var kf, kg, dt, f4, kh, ki, f5, f6, kj, bI, bJ, bK, kk, kl, km, aO int32
	var kn, du, ko, kp, bL, kq, kr, ks, bM, kt, f7, bN, bO, bP, bQ, bR int32
	var ku, kv, kw, kx, ky, kz, av, kA, kB, kC, f8, kD, X, kE, aP, kF int32
	var kG, kH, kI, kJ, aw, kK, kL, kM, kN, kO, kP, dv, ax, bS, f9, bT int32
	var bU, kQ, kR, kS, kT, kU, kV, kW, aQ, kX, kY, bV, bW, Y, kZ, ga int32
	var k0, k1, gb, k2, k3, bX, k4, gc, k5, k6, dw, gd, k7, k8, ge, gf int32
	var k9, bY, bZ, b0, la, lb, lc, aR, ld, dx, le, lf, b1, lg, lh, li int32
	var b2, lj, gg, b3, b4, b5, b6, b7, lk, ll, lm, ln, lo, lp, ay, lq int32
	var lr, ls, gh, lt, Z, lu, b8, lv, lw, lx, gi, dy, dz, ly, gj, gk int32
	var aa, aS, I, gl, b9, lz, gm, gn, lA, gp, dA, lB, gq, lC, lD, lE int32
	var lF, lG, ca, lH, lI, lJ, lK, dB, dC, aT, gr, lL, lM, lN, lO, lP int32
	var lQ, lR, gs, lS, lT, dD, dE, lU, gt, lV, lW, gu, lX, lY, lZ, l5 int32
	var l6, l7, l8, cb, l9, ma, mb, gv, mc, cc, md, me, mf, dF, mg, cd int32
	var gw, gx, gy, gz, gA, mh, ab, ce, dG, x, C, mi, mj, mk, cf, ml int32
	var mm, mn, dH, mo, cg, ch, mp, mq, mr, Q, ms, gB, gC, J, ci, mt int32
	var gD, mu, mv, cj, mw, mx, gE, ac, gF, my, ck, mz, gG, mA, mB, mC int32
	var mD, mE, dI, mF, mG, mH, cl, dJ, dK, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, gH, gI, mQ, mR, gJ, mS, mT, mU, mV, mW, mX, mY, dL, mZ, m0 int32
	var m1, gK, m2, cm, m3, m4, m5, cn, m6, gL, m7, dM, m8, m9, na, nb int32
	var nc, co, nd, ne, nf, ng, cp, dN, dO, dP, nh, ni, nj, nk, nl, nm int32
	var nn, no, gM, gN, np, nq, gO, nr, ns, nt, nu, nv, nw, nx, cq, ny int32
	var nz, nA, gP, nB, aU, nC, cr, nD, gQ, nE, nF, cs, nG, gR, nH, ad int32
	var s, K, ae, r, t, R, nI, nJ, nK, az, nL, gS, gT, nM, gU, dQ int32
	var ct, nN, dR, nO, nP, nQ, nR, nS, cu, nT, nU, nV, nW, cv, dS, dT int32
	var dU, nX, nY, nZ, n0, n1, n2, n3, n4, gV, gW, n5, n6, gX, n7, n8 int32
	var n9, oa, ob, oc, od, cw, oe, of, og, gY, oh, L, oi, oj, cx, ok int32
	var ol, om, gZ, G, aV, dV, on, cy, oo, op, oq, or, os, aW, ot, ou int32
	var ov, ow, ox, af, y, g0, g1, cz, oy, oz, oA, oB, oC, oD, oE, cA int32
	var oF, dW, aX, oG, cB, oH, g2, g3, g4, dX, dY, oI, g5, oJ, oK, cC int32
	var oL, oM, oN, g6, oO, dZ, oP, aA, g7, oQ, g8, g9, d0, ha, oR, cD int32
	var d1, d2, oS, oT, oU, hb, oV, hc, oW, oX, d3, hd, oY, oZ, d4, o0 int32
	var he, hf, aY, o1, d5, d6, d7, d8, d9, o2, o3, o4, o5, o6, o7, aZ int32
	var o8, o9, pa, cE, pb, cF, pc, hg, pd, cG, pe, cH, pf, pg, ph, pi int32
	var pj, a0, pk, pl, pm, pn, po, ag, z, hh, hi, cI, pp, pq, pr, ps int32
	var pt, pu, pv, cJ, pw, ea, a1, px, cK, py, hj, hk, hl, eb, ec, pz int32
	var hm, pA, pB, cL, pC, pD, pE, hn, pF, ed, pG, aB, ho, pH, hp, hq int32
	var ee, hr, pI, cM, ef, eg, pJ, pK, pL, hs, pM, ht, pN, pO, eh, hu int32
	var pP, pQ, ei, pR, hv, hw, a2, pS, ej, ek, el, em, en, pT, pU, pV int32
	var pW, pX, pY, a3, pZ, p0, p1, cN, p2, cO, p3, hx, eo, ep, p4, eq int32
	var p5, p6, p7, p8, p9, cP, qa, qb, qc, qd, cQ, er, es, et, qe, qf int32
	var qg, qh, qi, qj, qk, ql, hy, hz, qm, qn, hA, qo, qp, qq, qr, qs int32
	var qt, qu, cR, qv, qw, qx, hB, qy, hC, cS, ah, qz, qA, qB, eu, qC int32
	var ai, cT, qD, hD, hE, hF, ev, ew, qE, qF, qG, ex, qH, a4, hG, qI int32
	var qJ, cU, hH, qK, cV, qL, qM, qN, qO, qP, a5, qQ, qR, qS, qT, qU int32
	var aj, A, hI, hJ, cW, qV, qW, qX, qY, qZ, q0, q1, cX, q2, ey, a6 int32
	var q3, cY, q4, hK, hL, hM, ez, eA, q5, hN, q6, q7, cZ, q8, q9, ra int32
	var hO, rb, eB, rc, aC, hP, rd, hQ, hR, eC, hS, re, c0, eD, eE, rf int32
	var rg, rh, hT, ri, hU, rj, rk, eF, hV, rl, rm, eG, rn, hW, hX, a7 int32
	var ro, eH, eI, eJ, eK, eL, rp, rq, rr, rs, rt, ru, a8, rv, rw, rx int32
	var c1, ry, hY, rz, hZ, rA, eM, eN, rB, rC, e, f, g, h, i, j int32
	var k, l, n, rD, rE, rF, rG, rH, rI, B, rJ, rK, rL int32
	N = 0
	h0 = m.G1
	if h0 == 2 {
		goto H
	}
	q = l0
	a9 = l1
	o = l2
	ak = l3
	al = l4
	S = N
	eO = N
	aD = N
	eP = N
	eQ = N
	O = N
	H = N
I:
	ii = m.G1
	if ii == 2 {
		goto J
	}
	d = N
K:
	ip = m.G1
	if ip == 0 {
		goto L
	}
	c3 = eO
	c = eP
	aE = eQ
M:
	ir = m.G1
	if aE != 0 {
		goto N
	}
	eS = 1
O:
	if eS != 0 {
		goto P
	}
	D = aE
Q:
	iw = m.G1
	if iw == 0 {
		goto R
	}
	T = a9
	ba = c3
S:
	ix = m.G1
	if ix == 0 {
		goto T
	}
	c6 = ba
U:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 1) != 0 {
		goto V
	}
	c7 = T
W:
	iB = m.G1
	if iB == 0 {
		goto X
	}
Y:
	bb = c7
	c8 = c6
Z:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(d == 2) != 0 {
		goto aa
	}
	E = c8
ab:
	iF = m.G1
	if iF == 0 {
		goto ac
	}
	bc = bb
	bd = aD
ad:
	iG = m.G1
	if iG == 0 {
		goto ae
	}
	be = bc
	bf = bd
af:
	iH = m.G1
	if be != 0 {
		goto ag
	}
	e2 = 1
ah:
	if e2 != 0 {
		goto ai
	}
	bg = bf
aj:
	iL = m.G1
	if iL == 0 {
		goto ak
	}
	bh = be
	bi = S
	bj = bg
al:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	da = bj
an:
	iU = m.G1
	if iU == 0 {
		goto ao
	}
	e9 = bh
ap:
	fa = e9
	fb = bi
	bk = da
aq:
	iW = m.G1
	if iW == 0 {
		goto ar
	}
	db = fa
	aF = fb
as:
	iX = m.G1
	if iX == 0 {
		goto at
	}
	F = db
	aG = bk
	bl = O
au:
	iY = m.G1
	if iY == 0 {
		goto av
	}
	bm = aF
	bn = bl
aw:
	iZ = m.G1
	if bm != 0 {
		goto ax
	}
	fg = 1
ay:
	if fg != 0 {
		goto az
	}
	bo = bn
aA:
	i3 = m.G1
	if i3 == 0 {
		goto aB
	}
	bp = bm
	bq = aG
	br = bo
aC:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 6) != 0 {
		goto aD
	}
	dd = bq
aE:
	jc = m.G1
	if jc == 0 {
		goto aF
	}
	fn = bp
aG:
	fo = fn
	de = dd
	fp = br
aH:
	je = m.G1
	if je != 0 {
		goto aI
	}
	fq = base.B2i32(de == 1048576)
aJ:
	am = fq
	fr = fo
	df = de
	aH = fp
aK:
	jf = m.G1
	if jf == 0 {
		goto aL
	}
	bs = fr
	p = H
aM:
	jg = m.G1
	if jg == 0 {
		goto aN
	}
	fB = am
	fC = bs
	fD = df
	U = D
aO:
	V = fB
	dg = fC
	dh = fD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn == 0 {
		goto aP
	}
	bu = dg
	bv = dh
aQ:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 7) != 0 {
		goto aR
	}
	an = bv
aS:
	js = m.G1
	if js == 0 {
		goto aT
	}
	di = bu
aU:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 8) != 0 {
		goto aV
	}
	dj = di
aW:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	fH = V
	fI = dj
	fJ = an
aY:
	jz = m.G1
	if jz == 0 {
		goto b
	}
	aK = fH
	bx = fI
	dk = fJ
	w = U
p:
	jA = m.G1
	if jA == 0 {
		goto aZ
	}
	dr = aK
	as = bx
	bB = E
	aL = dk
	u = aH
a0:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(d == 9) != 0 {
		goto a1
	}
	X = dr
a2:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 10) != 0 {
		goto a3
	}
	Z = aL
a4:
	lu = m.G1
	if lu != 0 {
		goto a5
	}
	b8 = base.B2i32(X&1 == 0)
a6:
	lv = m.G1
	if lv == 0 {
		goto a7
	}
	gj = X
	gk = as
	aa = b8
	aS = w
a8:
	I = gj
	gl = gk
	b9 = Z
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = m.G1
	if lz == 0 {
		goto ba
	}
	dA = gl
bb:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(d == 11) != 0 {
		goto bc
	}
	cc = dA
bd:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(d == 12) != 0 {
		goto be
	}
	dF = cc
bf:
	mg = m.G1
	if mg == 0 {
		goto bg
	}
	gy = I
	gz = dF
	gA = b9
bh:
	mh = m.G1
	if mh == 0 {
		goto b
	}
	ab = gy
	ce = gz
	dG = aa
	x = gA
	C = aS
q:
	mi = m.G1
	if mi == 0 {
		goto bi
	}
	cf = dG
bj:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(d == 13) != 0 {
		goto bk
	}
	dH = cf
bl:
	mo = m.G1
	if mo == 0 {
		goto bm
	}
	cg = ce
	ch = dH
bn:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(d == 14) != 0 {
		goto bo
	}
	Q = ch
bp:
	ms = m.G1
	if ms == 0 {
		goto bq
	}
	J = o
	ci = cg
br:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 15) != 0 {
		goto bs
	}
	cj = ci
bt:
	mw = m.G1
	if mw == 0 {
		goto bu
	}
	gE = cj
bv:
	ac = ab
	gF = gE
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = m.G1
	if my == 0 {
		goto bx
	}
	ck = gF
by:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(d == 16) != 0 {
		goto bz
	}
	cm = ck
bA:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 17) != 0 {
		goto bB
	}
	cn = cm
bC:
	m6 = m.G1
	if cn != 0 {
		goto bD
	}
	gL = 1
bE:
	if gL == 0 {
		goto b
	}
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 18) != 0 {
		goto bF
	}
	aU = ac
bG:
	nC = m.G1
	if nC == 0 {
		goto bH
	}
	cr = cn
bI:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(d == 19) != 0 {
		goto bJ
	}
	cs = cr
bK:
	nG = m.G1
	if cs != 0 {
		goto bL
	}
	gR = 1
bM:
	if gR == 0 {
		ac = aU
		gF = cs
		goto bw
	}
	nH = m.G1
	if nH == 0 {
		goto b
	}
	ad = aU
	s = J
	K = cs
	ae = Q
	r = x
	t = C
	R = u
c:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 20) != 0 {
		goto bN
	}
	az = ad
bO:
	nL = m.G1
	if nL == 0 {
		goto bP
	}
	dQ = az
	ct = ae
bQ:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(d == 21) != 0 {
		goto bR
	}
	L = R
bS:
	oi = m.G1
	if oi == 0 {
		goto bT
	}
	cx = dQ
bU:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(d == 22) != 0 {
		goto bV
	}
	gZ = cx
bW:
	G = gZ
	aV = K
	dV = ct
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(d == 23) != 0 {
		goto bY
	}
	cF = dV
bZ:
	pc = m.G1
	if cF != 0 {
		goto b0
	}
	hg = 1
b1:
	if hg == 0 {
		goto b
	}
	pd = m.G1
	if pd == 0 {
		goto b2
	}
	cG = cF
b3:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 24) != 0 {
		goto b4
	}
	cO = aV
b5:
	p3 = m.G1
	if cO != 0 {
		goto b6
	}
	hx = 1
b7:
	if hx == 0 {
		cS = cO
		ah = cG
		goto b8
	}
	eo = cO
	ep = cG
b9:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(d == 25) != 0 {
		goto ca
	}
	hC = ep
cb:
	cS = eo
	ah = hC
b8:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(d == 26) != 0 {
		goto cc
	}
	eu = G
cd:
	qC = m.G1
	if qC == 0 {
		goto ce
	}
	ai = eu
	cT = ah
cf:
	qD = m.G1
	if qD == 0 {
		goto cg
	}
	ew = cT
ch:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(d == 27) != 0 {
		goto ci
	}
	ex = ai
cj:
	qH = m.G1
	if qH == 0 {
		goto ck
	}
cl:
	a4 = ex
	hG = ew
cm:
	qI = m.G1
	qJ = m.G1
	if qJ != 0 {
		goto cn
	}
	cU = base.B2i32(s == 0)
co:
	if cU != 0 {
		goto cp
	}
	hH = 1
cq:
	if hH != 0 {
		goto cr
	}
cs:
	rA = m.G1
	if rA == 0 {
		goto ct
	}
b:
	rC = m.G1
	if rC == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 48
	h4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(v)))
	h6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ic = *(*int32)(unsafe.Add(a, uint32(v)+32))
	id = *(*int32)(unsafe.Add(a, uint32(v)+36))
	ie = *(*int32)(unsafe.Add(a, uint32(v)+40))
	ig = *(*int32)(unsafe.Add(a, uint32(v)+44))
	ih = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q = h5
	a9 = ih
	o = h6
	ak = h7
	al = h8
	S = h9
	eO = ia
	aD = ib
	eP = ic
	eQ = id
	O = ie
	H = ig
	goto I
a:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = n
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = l
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 48
	m.StepsLeft = b
	return 0
J:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	d = io
	goto K
L:
	eR = m.G0
	c2 = eR - 80
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+48)) = a9
	iq = *(*int32)(unsafe.Add(a, _consts[42]))
	c3 = eR
	c = c2
	aE = iq
	goto M
N:
	eS = ir
	goto O
P:
	is = m.G1
	eT = 0
	if base.B2i32(is == eT)|base.B2i32(d == eT) != 0 {
		goto cv
	}
	c4 = aE
cw:
	iv = m.G1
	if iv == 0 {
		goto cx
	}
cy:
	D = c4
	goto Q
cv:
	m.StepsLeft = b - 1
	it = Fn7829(m, 16906511, 4)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = a9
		f = o
		g = S
		h = c3
		i = aD
		j = aE
		k = O
		l = H
		n = 0
		goto a
	}
	c4 = it
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[42])) = c4
	goto cy
R:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = eU
	ba = base.B2i32(eU == 0)
	goto S
T:
	if ba != 0 {
		c5 = ba
		goto r
	}
	eV = T & 3
	if eV != 0 {
		c5 = eV
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	eX = base.B2i32(eW&31 == 5)
	if eW&31 == 5 {
		bb = T
		c8 = eX
		goto Z
	}
	c5 = eX
r:
	c6 = c5
	goto U
V:
	m.StepsLeft = b - 1
	iz = Fn5985(m, T, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	eY = 1
	iA = m.G1
	if iA == eY {
		e = T
		f = o
		g = S
		h = c6
		i = aD
		j = D
		k = O
		l = H
		n = eY
		goto a
	}
	c7 = iz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c7
	goto Y
aa:
	m.StepsLeft = b - 1
	iD = Fn3496(m, q, bb)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		e = bb
		f = o
		g = S
		h = c8
		i = aD
		j = D
		k = O
		l = H
		n = 2
		goto a
	}
	E = iD
	goto ab
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = eZ
	bd = eZ & 3145728
	goto ad
ae:
	if bd != 0 {
		fa = bc
		fb = S
		bk = bd
		goto aq
	}
	e0 = 127
	e1 = int32(uint32(bc)>>22) & e0
	be = base.B2i32(e1 != e0)
	bf = e1
	goto af
ag:
	e2 = iH
	goto ah
ai:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 3) != 0 {
		goto cz
	}
	e3 = bf
cA:
	bg = e3
	goto aj
cz:
	m.StepsLeft = b - 1
	iJ = Fn3462(m, q)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		e = be
		f = o
		g = S
		h = E
		i = bf
		j = D
		k = O
		l = H
		n = 3
		goto a
	}
	e3 = iJ
	goto cA
ak:
	e4 = q + 16
	e5 = 0
	if bg < e5 {
		c9 = e5
		goto s
	}
	e6 = bg & 16777215
	iM = *(*int32)(unsafe.Add(a, _consts[12]))
	if iM <= e6 {
		c9 = 0
		goto s
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[13])))
	c9 = iN
s:
	iO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if iP&32 != 0 {
		goto cB
	}
	e7 = e4
cC:
	bh = e7
	bi = iO
	bj = c9
	goto al
cB:
	iQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e7 = iQ
	goto cC
am:
	m.StepsLeft = b - 1
	iS = Fn7430(m, bh, bi, bj)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		e = bh
		f = o
		g = bi
		h = E
		i = bj
		j = D
		k = O
		l = H
		n = 4
		goto a
	}
	da = iS
	goto an
ao:
	iV = *(*int32)(unsafe.Add(a, uint32(q)))
	e8 = da | iV&-3145729
	*(*int32)(unsafe.Add(a, uint32(q))) = e8
	e9 = e8
	goto ap
ar:
	db = 0
	aF = base.B2i32(bk != 1048576)
	goto as
at:
	if aF != 0 {
		am = db
		fr = aF
		df = bk
		aH = O
		goto aK
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	F = fc
	aG = fd & 3145728
	bl = fd
	goto au
av:
	if aG != 0 {
		fo = aF
		de = aG
		fp = bl
		goto aH
	}
	fe = 127
	ff = int32(uint32(bl)>>22) & fe
	bm = base.B2i32(ff != fe)
	bn = ff
	goto aw
ax:
	fg = iZ
	goto ay
az:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 5) != 0 {
		goto cD
	}
	fh = bn
cE:
	bo = fh
	goto aA
cD:
	m.StepsLeft = b - 1
	i1 = Fn3462(m, F)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		e = F
		f = o
		g = bm
		h = E
		i = aG
		j = D
		k = bn
		l = H
		n = 5
		goto a
	}
	fh = i1
	goto cE
aB:
	fi = F + 16
	fj = 0
	if bo < fj {
		dc = fj
		goto t
	}
	fk = bo & 16777215
	i4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if i4 <= fk {
		dc = 0
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(fk<<4)+uint32(_consts[13])))
	dc = i5
t:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if i6&32 != 0 {
		goto cF
	}
	fl = fi
cG:
	i8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bp = i8
	bq = fl
	br = dc
	goto aC
cF:
	i7 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fl = i7
	goto cG
aD:
	m.StepsLeft = b - 1
	ja = Fn7430(m, bq, bp, br)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		e = F
		f = o
		g = bp
		h = E
		i = bq
		j = D
		k = br
		l = H
		n = 6
		goto a
	}
	dd = ja
	goto aE
aF:
	jd = *(*int32)(unsafe.Add(a, uint32(F)))
	fm = dd | jd&-3145729
	*(*int32)(unsafe.Add(a, uint32(F))) = fm
	fn = fm
	goto aG
aI:
	fq = F
	goto aJ
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bs = base.B2i32(fs != 1)
	p = fs
	goto aM
aN:
	if bs != 0 {
		aK = am
		bx = bs
		dk = df
		w = D
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	jh = base.B2i32(base.B2i32(ft == 1)&am == 0)
	if base.B2i32(ft == 1)&am == 0 {
		aK = am
		bx = jh
		dk = bt
		w = D
		goto p
	}
	fu = q + 16
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ji&32 != 0 {
		goto cH
	}
	fv = fu
cI:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(fv))))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(aI)
	fw = bt + 16
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	if jk&32 != 0 {
		goto cJ
	}
	fx = fw
cK:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(fx))))
	if aJ < aI {
		goto b
	}
	fy = 0
	fz = base.B2i32(o == fy)
	if fz == fy {
		goto cL
	}
	fA = fz
cM:
	fB = aI
	fC = fA
	fD = aJ
	U = aJ & 255
	goto aO
cH:
	jj = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = jj
	goto cI
cJ:
	jl = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = jl
	goto cK
cL:
	jm = base.B2i32(aI == aJ)
	if aI == aJ {
		goto b
	}
	fA = jm
	goto cM
aP:
	jo = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = jo
	bv = c + 52
	goto aQ
aR:
	fE = 1
	m.StepsLeft = b - 1
	jq = Fn7417(m, bu, bv, fE, E)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == fE {
		e = V
		f = o
		g = bu
		h = E
		i = bv
		j = U
		k = aH
		l = p
		n = 7
		goto a
	}
	an = jq
	goto aS
aT:
	jt = *(*int32)(unsafe.Add(a, uint32(an)))
	fF = jt&-3145729 | 1048576
	*(*int32)(unsafe.Add(a, uint32(an))) = fF
	di = fF
	goto aU
aV:
	m.StepsLeft = b - 1
	jv = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, an, al)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		e = V
		f = o
		g = di
		h = E
		i = an
		j = U
		k = aH
		l = p
		n = 8
		goto a
	}
	dj = jv
	goto aW
aX:
	if dj != 0 {
		goto b
	}
	bw = base.B2i32(U == V&255)
	if bw&base.B2i32(o == 0) != 0 {
		goto b
	}
	ao = V + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ao)
	jy = base.B2i32(o == 0)
	if o == 0 {
		V = ao
		dg = jy
		dh = bw
		goto o
	}
	fG = base.B2i32(U != ao&255)
	if U != ao&255 {
		V = ao
		dg = fG
		dh = bw
		goto o
	}
	fH = ao
	fI = fG
	fJ = bw
	goto aY
aZ:
	if aK == 0 {
		goto cN
	}
	ap = q + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jC = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = jC & 8192
	jD = base.B2i32(aq == 0)
	if aq == 0 {
		goto cO
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ap)))
	fK = jE
cP:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(fK))))
	jF = base.B2i32(uint32(fL-58) < 4294967286)
	if uint32(fL-58) < 4294967286 {
		ad = ap
		s = o
		K = jD
		ae = jF
		r = P
		t = w
		R = aq
		goto c
	}
	ar = P + 16
	jG = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = jG & 8192
	if fM != 0 {
		goto cQ
	}
	fN = ar
cR:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(fN))))
	jI = base.B2i32(uint32(fO-58) < 4294967286)
	if uint32(fO-58) < 4294967286 {
		ad = ap
		s = o
		K = jI
		ae = ar
		r = P
		t = w
		R = aq
		goto c
	}
	if aq != 0 {
		goto cS
	}
	fP = ap
cT:
	if 0 < p {
		goto cU
	}
	dn = aq
cV:
	if fM != 0 {
		goto cW
	}
	do = ar
cX:
	dp = *(*int32)(unsafe.Add(a, uint32(P+12)))
	fS = 0
	fT = base.B2i32(dp <= fS)
	if fT == fS {
		goto cY
	}
	fX = dp
	fY = fT
	fZ = do
cZ:
	dr = fX
	as = fY
	bB = fZ
	aL = P
	u = dn
	goto a0
cN:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = aK
	s = o
	K = bx
	ae = E
	r = jB
	t = w
	R = aH
	goto c
cO:
	fK = ap
	goto cP
cQ:
	jH = *(*int32)(unsafe.Add(a, uint32(ar)))
	fN = jH
	goto cR
cS:
	jJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	fP = jJ
	goto cT
cU:
	by = fP
	dl = p + 1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	jK = base.B2i32(uint32(fQ-58) < 4294967286)
	if uint32(fQ-58) < 4294967286 {
		ad = by
		s = o
		K = jK
		ae = ar
		r = P
		t = w
		R = dl
		goto c
	}
	fR = 1
	dm = dl - fR
	if 2 <= dm {
		by = by + fR
		dl = dm
		goto c0
	}
	dn = dm
	goto cV
cW:
	jL = *(*int32)(unsafe.Add(a, uint32(ar)))
	do = jL
	goto cX
cY:
	dq = dp + 1
	bz = do
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	jM = base.B2i32(uint32(fU-58) < 4294967286)
	if uint32(fU-58) < 4294967286 {
		ad = dq
		s = o
		K = jM
		ae = bz
		r = P
		t = w
		R = dn
		goto c
	}
	fV = 1
	fW = bz + fV
	bA = dq - fV
	jN = base.B2i32(2 <= bA)
	if 2 <= bA {
		dq = bA
		bz = fW
		goto c1
	}
	fX = bA
	fY = jN
	fZ = fW
	goto cZ
a1:
	aM = 0
	jP = m.G1
	if jP == 2 {
		goto c2
	}
	ds = q
	au = 10
	bC = aM
	f0 = aM
	bD = aM
	bE = aM
c3:
	j0 = m.G1
	if j0 == 2 {
		goto c4
	}
	aN = aM
c5:
	j7 = m.G1
	if j7 == 0 {
		goto c6
	}
	bG = ds
	W = f0
c7:
	j9 = m.G1
	f1 = 0
	if base.B2i32(j9 == f1)|base.B2i32(aN == f1) != 0 {
		goto c8
	}
	f2 = bG
c9:
	kc = m.G1
	if kc == 0 {
		goto da
	}
	bH = f2
db:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(aN == 1) != 0 {
		goto dc
	}
dd:
	kg = m.G1
	if kg == 0 {
		goto de
	}
	bI = bH
	bJ = bD
	bK = bE
df:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(aN == 2) != 0 {
		goto dg
	}
	aO = bI
dh:
	kn = m.G1
	if kn != 0 {
		goto di
	}
	du = base.B2i32(bC == 0)
dj:
	ko = m.G1
	if ko == 0 {
		goto dk
	}
	bL = aO
dl:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aN == 3) != 0 {
		goto dm
	}
dn:
	ks = m.G1
	if ks == 0 {
		goto do
	}
	bM = bL
u:
	kt = m.G1
	if kt == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kD = m.G1
	if kD == 1 {
		e = dr
		f = o
		g = as
		h = bB
		i = aL
		j = w
		k = u
		l = p
		n = 9
		goto a
	}
	X = f8
	goto a2
c2:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 24
	jT = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(at)))
	jV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(at)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ds = jU
	au = jZ
	bC = jV
	f0 = jW
	bD = jX
	bE = jY
	goto c3
d:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = bR
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bN
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bQ
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 24
	f8 = 0
	goto v
c4:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	aN = j6
	goto c5
c6:
	j8 = m.G0
	bF = j8 - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ds
	bG = bF + 12
	W = bF
	goto c7
c8:
	m.StepsLeft = b - 1
	ka = Fn7496(m, bG)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		bN = bG
		bO = au
		bP = bD
		bQ = bE
		bR = 0
		goto d
	}
	f2 = ka
	goto c9
da:
	kd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bH = kd
	goto db
dc:
	m.StepsLeft = b - 1
	Fn7500(m, bH)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	kf = m.G1
	if kf == f3 {
		bN = bH
		bO = au
		bP = bD
		bQ = bE
		bR = f3
		goto d
	}
	goto dd
de:
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f4 = dt + 16
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1)))
	if kh&32 != 0 {
		goto dq
	}
	f5 = f4
dr:
	if bC != 0 {
		goto ds
	}
	f6 = W + 8
dt:
	kj = *(*int32)(unsafe.Add(a, uint32(dt+12)))
	bI = kj
	bJ = f5
	bK = f6
	goto df
dq:
	ki = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = ki
	goto dr
ds:
	f6 = 0
	goto dt
dg:
	m.StepsLeft = b - 1
	kl = Fn3176(m, bJ, bI, bK, 0, au, 7)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		bN = bI
		bO = au
		bP = bJ
		bQ = bK
		bR = 2
		goto d
	}
	aO = kl
	goto dh
di:
	du = au
	goto dj
dk:
	if du != 0 {
		bM = aO
		goto u
	}
	if aO != 2 {
		bM = aO
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bL = kp
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn3181(m, bL)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		bN = bL
		bO = du
		bP = bJ
		bQ = bK
		bR = 3
		goto d
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.G0 = W + 16
	if bM == 2 {
		goto du
	}
	f7 = bM
dv:
	f8 = f7
	goto v
du:
	f7 = 1
	goto dv
a3:
	aP = 0
	kF = m.G1
	if kF == 2 {
		goto dw
	}
	dv = aL
	ax = 10
	bS = aP
	f9 = aP
	bT = aP
	bU = aP
dx:
	kQ = m.G1
	if kQ == 2 {
		goto dy
	}
	aQ = aP
dz:
	kX = m.G1
	if kX == 0 {
		goto dA
	}
	bW = dv
	Y = f9
dB:
	kZ = m.G1
	ga = 0
	if base.B2i32(kZ == ga)|base.B2i32(aQ == ga) != 0 {
		goto dC
	}
	gb = bW
dD:
	k2 = m.G1
	if k2 == 0 {
		goto dE
	}
	bX = gb
dF:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(aQ == 1) != 0 {
		goto dG
	}
dH:
	k6 = m.G1
	if k6 == 0 {
		goto dI
	}
	bY = bX
	bZ = bT
	b0 = bU
dJ:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(aQ == 2) != 0 {
		goto dK
	}
	aR = bY
dL:
	ld = m.G1
	if ld != 0 {
		goto dM
	}
	dx = base.B2i32(bS == 0)
dN:
	le = m.G1
	if le == 0 {
		goto dO
	}
	b1 = aR
dP:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(aQ == 3) != 0 {
		goto dQ
	}
dR:
	li = m.G1
	if li == 0 {
		goto dS
	}
	b2 = b1
w:
	lj = m.G1
	if lj == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lt = m.G1
	if lt == 1 {
		e = X
		f = o
		g = as
		h = bB
		i = aL
		j = w
		k = u
		l = p
		n = 10
		goto a
	}
	Z = gh
	goto a4
dw:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 24
	kJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(aw)))
	kL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dv = kK
	ax = kP
	bS = kL
	f9 = kM
	bT = kN
	bU = kO
	goto dx
e:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = b7
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = b6
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 24
	gh = 0
	goto x
dy:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	aQ = kW
	goto dz
dA:
	kY = m.G0
	bV = kY - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dv
	bW = bV + 12
	Y = bV
	goto dB
dC:
	m.StepsLeft = b - 1
	k0 = Fn7496(m, bW)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		b3 = bW
		b4 = ax
		b5 = bT
		b6 = bU
		b7 = 0
		goto e
	}
	gb = k0
	goto dD
dE:
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bX = k3
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn7500(m, bX)
	a = m.M
	b = m.StepsLeft
	gc = 1
	k5 = m.G1
	if k5 == gc {
		b3 = bX
		b4 = ax
		b5 = bT
		b6 = bU
		b7 = gc
		goto e
	}
	goto dH
dI:
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gd = dw + 16
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+1)))
	if k7&32 != 0 {
		goto dU
	}
	ge = gd
dV:
	if bS != 0 {
		goto dW
	}
	gf = Y + 8
dX:
	k9 = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	bY = k9
	bZ = ge
	b0 = gf
	goto dJ
dU:
	k8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = k8
	goto dV
dW:
	gf = 0
	goto dX
dK:
	m.StepsLeft = b - 1
	lb = Fn3176(m, bZ, bY, b0, 0, ax, 7)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		b3 = bY
		b4 = ax
		b5 = bZ
		b6 = b0
		b7 = 2
		goto e
	}
	aR = lb
	goto dL
dM:
	dx = ax
	goto dN
dO:
	if dx != 0 {
		b2 = aR
		goto w
	}
	if aR != 2 {
		b2 = aR
		goto w
	}
	lf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	b1 = lf
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3181(m, b1)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		b3 = b1
		b4 = dx
		b5 = bZ
		b6 = b0
		b7 = 3
		goto e
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	m.G0 = Y + 16
	if b2 == 2 {
		goto dY
	}
	gg = b2
dZ:
	gh = gg
	goto x
dY:
	gg = 1
	goto dZ
a5:
	b8 = bB
	goto a6
a7:
	if b8 != 0 {
		ab = X
		ce = as
		dG = b8
		x = Z
		C = w
		goto q
	}
	lw = base.B2i32(Z&1 == 0)
	if Z&1 == 0 {
		ab = X
		ce = as
		dG = lw
		x = Z
		C = w
		goto q
	}
	lx = *(*int32)(unsafe.Add(a, _consts[38]))
	gi = 1
	dy = X >> (uint(gi) % 32)
	dz = Z >> (uint(gi) % 32)
	ly = base.B2i32(dz < dy)
	if dz < dy {
		goto b
	}
	gj = dy
	gk = ly
	aa = dz
	aS = lx
	goto a8
ba:
	gm = 0
	gn = base.B2i32(o == gm)
	if gn == gm {
		goto d0
	}
	gp = gn
d1:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	dA = gp
	goto bb
d0:
	lA = base.B2i32(I == aa)
	if I == aa {
		goto b
	}
	gp = lA
	goto d1
bc:
	gq = 0
	lC = m.G1
	if lC == 2 {
		goto d2
	}
	dB = aS
	dC = 16892286
	aT = c
	gr = gq
d3:
	lL = m.G1
	if lL == 2 {
		goto d4
	}
	gs = gq
d5:
	lS = m.G1
	if lS == 0 {
		goto d6
	}
	dE = gr
d7:
	lU = m.G1
	gt = 0
	if base.B2i32(lU == gt)|base.B2i32(gs == gt) != 0 {
		goto d8
	}
	gu = aT
d9:
	lX = m.G1
	if lX == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mc = m.G1
	if mc == 1 {
		e = I
		f = o
		g = dA
		h = aa
		i = b9
		j = aS
		k = u
		l = p
		n = 11
		goto a
	}
	cc = gv
	goto bd
d2:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 16
	lG = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(ca)))
	lI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	dB = lH
	dC = lI
	aT = lJ
	gr = lK
	goto d3
eb:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 4
	l8 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = dB
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dE
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 16
	gv = 0
	goto y
d4:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	gs = lR
	goto d5
d6:
	lT = m.G0
	dD = lT - 16
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = aT
	dE = dD
	goto d7
d8:
	m.StepsLeft = b - 1
	lV = Fn7329(m, dB, dC, aT)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		goto eb
	}
	gu = lV
	goto d9
ea:
	m.G0 = dE + 16
	gv = gu
	goto y
be:
	m.StepsLeft = b - 1
	me = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, cc, al)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		e = I
		f = o
		g = cc
		h = aa
		i = b9
		j = aS
		k = u
		l = p
		n = 12
		goto a
	}
	dF = me
	goto bf
bg:
	if dF != 0 {
		goto b
	}
	cd = base.B2i32(I == aa)
	gw = I + 1
	gx = base.B2i32(cd == 0)
	if cd == 0 {
		I = gw
		gl = gx
		b9 = cd
		goto a9
	}
	gy = gw
	gz = gx
	gA = cd
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1065345019
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 18790481920
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16902323
	mj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mj
	mk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(mk)
	cf = c + 52
	goto bj
bk:
	m.StepsLeft = b - 1
	mm = Fn7419(m, cf)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		e = ab
		f = o
		g = ce
		h = cf
		i = x
		j = C
		k = u
		l = p
		n = 13
		goto a
	}
	dH = mm
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dH
	cg = c + 78
	ch = c + 52
	goto bn
bo:
	m.StepsLeft = b - 1
	mq = Fn7403(m, 18730032, ch, cg)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		e = ab
		f = o
		g = cg
		h = ch
		i = x
		j = C
		k = u
		l = p
		n = 14
		goto a
	}
	Q = mq
	goto bp
bq:
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p<<(uint(gB)%32) | gB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	if o != 0 {
		goto ec
	}
	gC = 138
ed:
	J = gC
	ci = c + 32
	goto br
ec:
	gC = 60
	goto ed
bs:
	gD = 1
	m.StepsLeft = b - 1
	mu = Fn8516(m, ab, J, gD, ci)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == gD {
		e = ab
		f = J
		g = ci
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 15
		goto a
	}
	cj = mu
	goto bt
bu:
	mx = base.B2i32(cj == 0)
	if cj == 0 {
		goto b
	}
	gE = mx
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	ck = c + 40
	goto by
bz:
	gG = 2
	mA = m.G1
	if mA == gG {
		goto ee
	}
	cl = gG
	dJ = ck
	dK = Q
ef:
	mI = m.G1
	mJ = m.G1
	if mJ == 2 {
		goto eg
	}
	gH = 0
eh:
	if base.B2i32(mI == 0)|base.B2i32(gH == 0) != 0 {
		goto ei
	}
	gJ = cl
ej:
	mS = m.G1
	if mS == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m2 = m.G1
	if m2 == 1 {
		e = ac
		f = J
		g = ck
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 16
		goto a
	}
	cm = gK
	goto bA
ee:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 12
	mE = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(dI)))
	mG = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	cl = mF
	dJ = mG
	dK = mH
	goto ef
el:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gI
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = cl
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = dK
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	gK = 0
	goto z
eg:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gH = mP
	goto eh
ei:
	gI = 0
	m.StepsLeft = b - 1
	mQ = Fn7325(m, cl, dJ, dK, gI)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto el
	}
	gJ = mQ
	goto ej
ek:
	gK = gJ
	goto z
bB:
	m.StepsLeft = b - 1
	m4 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, cm, al)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		e = ac
		f = J
		g = cm
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 17
		goto a
	}
	cn = m4
	goto bC
bD:
	gL = m6
	goto bE
bF:
	dM = 0
	m8 = m.G1
	if m8 == 2 {
		goto em
	}
	cp = ac
	dN = C
	dO = dM
	dP = dM
en:
	nh = m.G1
	ni = m.G1
	if ni == 2 {
		goto eo
	}
	gM = dM
ep:
	if base.B2i32(nh == 0)|base.B2i32(gM == 0) != 0 {
		goto eq
	}
	gO = cp
er:
	nr = m.G1
	if nr == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nB = m.G1
	if nB == 1 {
		e = ac
		f = J
		g = cn
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 18
		goto a
	}
	aU = gP
	goto bG
em:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 16
	nc = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	ne = *(*int32)(unsafe.Add(a, uint32(co)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = nd
	dN = ne
	dO = nf
	dP = ng
	goto en
et:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dP
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 16
	gP = 0
	goto A
eo:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	gM = no
	goto ep
eq:
	gN = 1
	m.StepsLeft = b - 1
	np = Fn8540(m, cp, dN, dO, dP, gN)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == gN {
		goto et
	}
	gO = np
	goto er
es:
	gP = gO
	goto A
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	cr = c + 16
	goto bI
bJ:
	gQ = 1
	m.StepsLeft = b - 1
	nE = Fn8516(m, aU, J, gQ, cr)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == gQ {
		e = aU
		f = J
		g = cr
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 19
		goto a
	}
	cs = nE
	goto bK
bL:
	gR = nG
	goto bM
bN:
	m.StepsLeft = b - 1
	nJ = Fn7530(m, q, r)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		e = ad
		f = s
		g = K
		h = ae
		i = r
		j = t
		k = R
		l = p
		n = 20
		goto a
	}
	az = nJ
	goto bO
bP:
	if 0 < az {
		goto b
	}
	gS = 0
	gT = base.B2i32(s == gS)
	if gT == gS {
		goto eu
	}
	gU = az
ev:
	dQ = gU
	ct = gT
	goto bQ
eu:
	nM = base.B2i32(az == 0)
	if az == 0 {
		goto b
	}
	gU = nM
	goto ev
bR:
	dR = 0
	nO = m.G1
	if nO == 2 {
		goto ew
	}
	cv = r
	dS = t
	dT = dR
	dU = dR
ex:
	nX = m.G1
	nY = m.G1
	if nY == 2 {
		goto ey
	}
	gV = dR
ez:
	if base.B2i32(nX == 0)|base.B2i32(gV == 0) != 0 {
		goto eA
	}
	gX = cv
eB:
	n7 = m.G1
	if n7 == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oh = m.G1
	if oh == 1 {
		e = dQ
		f = s
		g = K
		h = ct
		i = r
		j = t
		k = R
		l = p
		n = 21
		goto a
	}
	L = gY
	goto bS
ew:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 16
	nS = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(cu)))
	nU = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = nT
	dS = nU
	dT = nV
	dU = nW
	goto ex
eD:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = 0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = dU
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 16
	gY = 0
	goto B
ey:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	gV = n4
	goto ez
eA:
	gW = 1
	m.StepsLeft = b - 1
	n5 = Fn8540(m, cv, dS, dT, dU, gW)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == gW {
		goto eD
	}
	gX = n5
	goto eB
eC:
	gY = gX
	goto B
bT:
	oj = *(*int32)(unsafe.Add(a, _consts[2]))
	cx = oj
	goto bU
bV:
	m.StepsLeft = b - 1
	ol = Fn7447(m, cx, q)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		e = cx
		f = s
		g = K
		h = ct
		i = r
		j = t
		k = L
		l = p
		n = 22
		goto a
	}
	gZ = ol
	goto bW
bY:
	cy = 0
	oo = m.G1
	if oo == 2 {
		goto eE
	}
	af = G
	y = L
	g0 = cy
	g1 = cy
	cz = cy
eF:
	oy = m.G1
	if oy == 2 {
		goto eG
	}
	cA = cy
eH:
	oF = m.G1
	if oF == 0 {
		goto eI
	}
	dW = g0
	aX = g1
eJ:
	oG = m.G1
	if oG == 0 {
		goto eK
	}
	cB = dW
eL:
	oH = m.G1
	if oH == 0 {
		goto eM
	}
	dY = cB
eN:
	oI = m.G1
	g5 = 0
	if base.B2i32(oI == g5)|base.B2i32(cA == g5) != 0 {
		goto eO
	}
	cC = dY
eP:
	oL = m.G1
	if oL|cC == 0 {
		goto eQ
	}
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(cA == 1) != 0 {
		goto eR
	}
	dZ = af
eS:
	oP = m.G1
	if oP == 0 {
		goto eT
	}
	aA = dZ
	g7 = cC
eU:
	oQ = m.G1
	if oQ == 0 {
		goto eV
	}
	cD = g7
	d1 = aX
	d2 = cz
eW:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(cA == 2) != 0 {
		goto eX
	}
	hb = d1
eY:
	oV = m.G1
	if oV == 0 {
		goto eZ
	}
	hf = cD
e0:
	aY = hf
f:
	o1 = m.G1
	if o1 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	pb = m.G1
	if pb == 1 {
		e = G
		f = s
		g = aV
		h = dV
		i = r
		j = t
		k = L
		l = p
		n = 23
		goto a
	}
	cF = cE
	goto bZ
eE:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 20
	os = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(aW)))
	ou = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ow = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	af = ot
	y = ox
	g0 = ou
	g1 = ov
	cz = ow
	goto eF
l:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = d9
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d5
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = d8
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 20
	cE = 0
	goto g
eG:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	cA = oE
	goto eH
eI:
	dW = 6
	aX = base.B2i32(af == y)
	goto eJ
eK:
	if aX != 0 {
		aY = dW
		goto f
	}
	cB = base.B2i32(y == 0)
	goto eL
eM:
	if cB != 0 {
		dX = cB
		goto C
	}
	g2 = y & 3
	if g2 != 0 {
		dX = g2
		goto C
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(y)))
	g4 = base.B2i32(g3&31 == 5)
	if g3&31 == 5 {
		aA = af
		g7 = g4
		goto eU
	}
	dX = g4
C:
	dY = dX
	goto eN
eO:
	m.StepsLeft = b - 1
	oJ = Fn8625(m, y, 3377)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		d5 = af
		d6 = dY
		d7 = aX
		d8 = cz
		d9 = 0
		goto l
	}
	cC = oJ
	goto eP
eQ:
	cE = 0
	goto g
eR:
	m.StepsLeft = b - 1
	oN = Fn3018(m, y, af)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	oO = m.G1
	if oO == g6 {
		d5 = af
		d6 = cC
		d7 = aX
		d8 = cz
		d9 = g6
		goto l
	}
	dZ = oN
	goto eS
eT:
	cE = dZ
	goto g
eV:
	g8 = 0
	g9 = 12
	d0 = *(*int32)(unsafe.Add(a, uint32(aA+g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(y+g9)))
	oR = base.B2i32(d0 != ha)
	if d0 != ha {
		aY = g8
		goto f
	}
	cD = g8
	d1 = oR
	d2 = d0
	goto eW
eX:
	m.StepsLeft = b - 1
	oT = Fn7529(m, aA, y)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		d5 = aA
		d6 = cD
		d7 = d1
		d8 = d2
		d9 = 2
		goto l
	}
	hb = oT
	goto eY
eZ:
	if hb == 0 {
		aY = cD
		goto f
	}
	hc = aA + 16
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if oW&32 != 0 {
		goto e2
	}
	d3 = hc
e3:
	hd = y + 16
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if oY&32 != 0 {
		goto e4
	}
	d4 = hd
e5:
	if d4 == d3 {
		aY = 6
		goto f
	}
	m.StepsLeft = b - 1
	o0 = Fn9544(m, d3, d4, d2)
	a = m.M
	b = m.StepsLeft
	if o0 != 0 {
		goto e6
	}
	he = 6
e7:
	hf = he
	goto e0
e2:
	oX = *(*int32)(unsafe.Add(a, uint32(hc)))
	d3 = oX
	goto e3
e4:
	oZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	d4 = oZ
	goto e5
e6:
	he = 0
	goto e7
e1:
	cE = aY
	goto g
b0:
	hg = pc
	goto b1
b2:
	if s != 0 {
		eo = aV
		ep = cF
		goto b9
	}
	cG = 2
	goto b3
b4:
	cH = 0
	pf = m.G1
	if pf == 2 {
		goto e8
	}
	ag = G
	z = r
	hh = cH
	hi = cH
	cI = cH
e9:
	pp = m.G1
	if pp == 2 {
		goto fa
	}
	cJ = cH
fb:
	pw = m.G1
	if pw == 0 {
		goto fc
	}
	ea = hh
	a1 = hi
fd:
	px = m.G1
	if px == 0 {
		goto fe
	}
	cK = ea
ff:
	py = m.G1
	if py == 0 {
		goto fg
	}
	ec = cK
fh:
	pz = m.G1
	hm = 0
	if base.B2i32(pz == hm)|base.B2i32(cJ == hm) != 0 {
		goto fi
	}
	cL = ec
fj:
	pC = m.G1
	if pC|cL == 0 {
		goto fk
	}
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(cJ == 1) != 0 {
		goto fl
	}
	ed = ag
fm:
	pG = m.G1
	if pG == 0 {
		goto fn
	}
	aB = ed
	ho = cL
fo:
	pH = m.G1
	if pH == 0 {
		goto fp
	}
	cM = ho
	ef = a1
	eg = cI
fq:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(cJ == 2) != 0 {
		goto fr
	}
	hs = ef
fs:
	pM = m.G1
	if pM == 0 {
		goto ft
	}
	hw = cM
fu:
	a2 = hw
h:
	pS = m.G1
	if pS == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p2 = m.G1
	if p2 == 1 {
		e = G
		f = s
		g = aV
		h = cG
		i = r
		j = t
		k = L
		l = p
		n = 24
		goto a
	}
	cO = cN
	goto b5
e8:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 20
	pj = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(a0)))
	pl = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	po = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ag = pk
	z = po
	hh = pl
	hi = pm
	cI = pn
	goto e9
m:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = en
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ej
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = em
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 20
	cN = 0
	goto i
fa:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	cJ = pv
	goto fb
fc:
	ea = 6
	a1 = base.B2i32(ag == z)
	goto fd
fe:
	if a1 != 0 {
		a2 = ea
		goto h
	}
	cK = base.B2i32(z == 0)
	goto ff
fg:
	if cK != 0 {
		eb = cK
		goto D
	}
	hj = z & 3
	if hj != 0 {
		eb = hj
		goto D
	}
	hk = *(*int32)(unsafe.Add(a, uint32(z)))
	hl = base.B2i32(hk&31 == 5)
	if hk&31 == 5 {
		aB = ag
		ho = hl
		goto fo
	}
	eb = hl
D:
	ec = eb
	goto fh
fi:
	m.StepsLeft = b - 1
	pA = Fn8625(m, z, 3377)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		ej = ag
		ek = ec
		el = a1
		em = cI
		en = 0
		goto m
	}
	cL = pA
	goto fj
fk:
	cN = 0
	goto i
fl:
	m.StepsLeft = b - 1
	pE = Fn3018(m, z, ag)
	a = m.M
	b = m.StepsLeft
	hn = 1
	pF = m.G1
	if pF == hn {
		ej = ag
		ek = cL
		el = a1
		em = cI
		en = hn
		goto m
	}
	ed = pE
	goto fm
fn:
	cN = ed
	goto i
fp:
	hp = 0
	hq = 12
	ee = *(*int32)(unsafe.Add(a, uint32(aB+hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(z+hq)))
	pI = base.B2i32(ee != hr)
	if ee != hr {
		a2 = hp
		goto h
	}
	cM = hp
	ef = pI
	eg = ee
	goto fq
fr:
	m.StepsLeft = b - 1
	pK = Fn7529(m, aB, z)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		ej = aB
		ek = cM
		el = ef
		em = eg
		en = 2
		goto m
	}
	hs = pK
	goto fs
ft:
	if hs == 0 {
		a2 = cM
		goto h
	}
	ht = aB + 16
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if pN&32 != 0 {
		goto fw
	}
	eh = ht
fx:
	hu = z + 16
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if pP&32 != 0 {
		goto fy
	}
	ei = hu
fz:
	if ei == eh {
		a2 = 6
		goto h
	}
	m.StepsLeft = b - 1
	pR = Fn9544(m, eh, ei, eg)
	a = m.M
	b = m.StepsLeft
	if pR != 0 {
		goto fA
	}
	hv = 6
fB:
	hw = hv
	goto fu
fw:
	pO = *(*int32)(unsafe.Add(a, uint32(ht)))
	eh = pO
	goto fx
fy:
	pQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	ei = pQ
	goto fz
fA:
	hv = 0
	goto fB
fv:
	cN = a2
	goto i
b6:
	hx = p3
	goto b7
ca:
	eq = 0
	p5 = m.G1
	if p5 == 2 {
		goto fC
	}
	cQ = G
	er = t
	es = eq
	et = eq
fD:
	qe = m.G1
	qf = m.G1
	if qf == 2 {
		goto fE
	}
	hy = eq
fF:
	if base.B2i32(qe == 0)|base.B2i32(hy == 0) != 0 {
		goto fG
	}
	hA = cQ
fH:
	qo = m.G1
	if qo == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qy = m.G1
	if qy == 1 {
		e = G
		f = s
		g = eo
		h = ep
		i = r
		j = t
		k = L
		l = p
		n = 25
		goto a
	}
	hC = hB
	goto cb
fC:
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 - 16
	p9 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(p9)))
	qa = *(*int32)(unsafe.Add(a, uint32(cP)))
	qb = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	qd = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = qa
	er = qb
	es = qc
	et = qd
	goto fD
fJ:
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = 0
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 4
	qu = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = et
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 16
	hB = 0
	goto E
fE:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 4
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	hy = ql
	goto fF
fG:
	hz = 1
	m.StepsLeft = b - 1
	qm = Fn8540(m, cQ, er, es, et, hz)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == hz {
		goto fJ
	}
	hA = qm
	goto fH
fI:
	hB = hA
	goto E
cc:
	m.StepsLeft = b - 1
	qA = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, G, al)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		e = G
		f = s
		g = cS
		h = ah
		i = r
		j = t
		k = L
		l = p
		n = 26
		goto a
	}
	eu = qA
	goto cd
ce:
	if eu != 0 {
		goto b
	}
	if ah == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	ai = ah
	cT = base.B2i32(ah == 0)
	goto cf
cg:
	if cT != 0 {
		ev = cT
		goto F
	}
	hD = ai & 3
	if hD != 0 {
		ev = hD
		goto F
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ai)))
	hF = base.B2i32(hE&31 == 5)
	if hE&31 == 5 {
		a4 = ai
		hG = hF
		goto cm
	}
	ev = hF
F:
	ew = ev
	goto ch
ci:
	m.StepsLeft = b - 1
	qF = Fn5985(m, ai, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		e = ai
		f = s
		g = cS
		h = ew
		i = r
		j = t
		k = L
		l = p
		n = 27
		goto a
	}
	ex = qF
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ex
	goto cl
cn:
	cU = hG
	goto co
cp:
	hH = qI
	goto cq
cr:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(d == 28) != 0 {
		goto fK
	}
	hY = cU
fL:
	rz = m.G1
	if hY != 0 {
		goto fM
	}
	hZ = 1
fN:
	if hZ == 0 {
		goto b
	}
	goto cs
fK:
	cV = 0
	qL = m.G1
	if qL == 2 {
		goto fO
	}
	aj = a4
	A = r
	hI = cV
	hJ = cV
	cW = cV
fP:
	qV = m.G1
	if qV == 2 {
		goto fQ
	}
	cX = cV
fR:
	q2 = m.G1
	if q2 == 0 {
		goto fS
	}
	ey = hI
	a6 = hJ
fT:
	q3 = m.G1
	if q3 == 0 {
		goto fU
	}
	cY = ey
fV:
	q4 = m.G1
	if q4 == 0 {
		goto fW
	}
	eA = cY
fX:
	q5 = m.G1
	hN = 0
	if base.B2i32(q5 == hN)|base.B2i32(cX == hN) != 0 {
		goto fY
	}
	cZ = eA
fZ:
	q8 = m.G1
	if q8|cZ == 0 {
		goto f0
	}
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(cX == 1) != 0 {
		goto f1
	}
	eB = aj
f2:
	rc = m.G1
	if rc == 0 {
		goto f3
	}
	aC = eB
	hP = cZ
f4:
	rd = m.G1
	if rd == 0 {
		goto f5
	}
	c0 = hP
	eD = a6
	eE = cW
f6:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(cX == 2) != 0 {
		goto f7
	}
	hT = eD
f8:
	ri = m.G1
	if ri == 0 {
		goto f9
	}
	hX = c0
ga:
	a7 = hX
j:
	ro = m.G1
	if ro == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ry = m.G1
	if ry == 1 {
		e = a4
		f = s
		g = cS
		h = cU
		i = r
		j = t
		k = L
		l = p
		n = 28
		goto a
	}
	hY = c1
	goto fL
fO:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 20
	qP = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	qR = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	qS = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	qT = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aj = qQ
	A = qU
	hI = qR
	hJ = qS
	cW = qT
	goto fP
n:
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = eL
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 4
	ru = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = eH
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = eK
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 20
	c1 = 0
	goto k
fQ:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	cX = q1
	goto fR
fS:
	ey = 6
	a6 = base.B2i32(aj == A)
	goto fT
fU:
	if a6 != 0 {
		a7 = ey
		goto j
	}
	cY = base.B2i32(A == 0)
	goto fV
fW:
	if cY != 0 {
		ez = cY
		goto G
	}
	hK = A & 3
	if hK != 0 {
		ez = hK
		goto G
	}
	hL = *(*int32)(unsafe.Add(a, uint32(A)))
	hM = base.B2i32(hL&31 == 5)
	if hL&31 == 5 {
		aC = aj
		hP = hM
		goto f4
	}
	ez = hM
G:
	eA = ez
	goto fX
fY:
	m.StepsLeft = b - 1
	q6 = Fn8625(m, A, 3377)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		eH = aj
		eI = eA
		eJ = a6
		eK = cW
		eL = 0
		goto n
	}
	cZ = q6
	goto fZ
f0:
	c1 = 0
	goto k
f1:
	m.StepsLeft = b - 1
	ra = Fn3018(m, A, aj)
	a = m.M
	b = m.StepsLeft
	hO = 1
	rb = m.G1
	if rb == hO {
		eH = aj
		eI = cZ
		eJ = a6
		eK = cW
		eL = hO
		goto n
	}
	eB = ra
	goto f2
f3:
	c1 = eB
	goto k
f5:
	hQ = 0
	hR = 12
	eC = *(*int32)(unsafe.Add(a, uint32(aC+hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(A+hR)))
	re = base.B2i32(eC != hS)
	if eC != hS {
		a7 = hQ
		goto j
	}
	c0 = hQ
	eD = re
	eE = eC
	goto f6
f7:
	m.StepsLeft = b - 1
	rg = Fn7529(m, aC, A)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		eH = aC
		eI = c0
		eJ = eD
		eK = eE
		eL = 2
		goto n
	}
	hT = rg
	goto f8
f9:
	if hT == 0 {
		a7 = c0
		goto j
	}
	hU = aC + 16
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if rj&32 != 0 {
		goto gc
	}
	eF = hU
gd:
	hV = A + 16
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if rl&32 != 0 {
		goto ge
	}
	eG = hV
gf:
	if eG == eF {
		a7 = 6
		goto j
	}
	m.StepsLeft = b - 1
	rn = Fn9544(m, eF, eG, eE)
	a = m.M
	b = m.StepsLeft
	if rn != 0 {
		goto gg
	}
	hW = 6
gh:
	hX = hW
	goto ga
gc:
	rk = *(*int32)(unsafe.Add(a, uint32(hU)))
	eF = rk
	goto gd
ge:
	rm = *(*int32)(unsafe.Add(a, uint32(hV)))
	eG = rm
	goto gf
gg:
	hW = 0
	goto gh
gb:
	c1 = a7
	goto k
fM:
	hZ = rz
	goto fN
ct:
	eM = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if eM == 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r+12)))
	rB = base.B2i32(eM <= eN)
	if eM <= eN {
		G = a4
		aV = eN
		dV = rB
		goto bX
	}
	goto b
cu:
	m.G0 = c + 80
	m.StepsLeft = b
	return q
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, gC, gD, gE, gF, gG, I, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var aa, V, B, c, ew, cT, ex, a2, cU, gQ, gR, gS, gT, gU, gV, gW int32
	var j, gX, gY, ey, bz, e, gZ, ez, g0, g1, eA, cV, eB, g2, g3, a3 int32
	var a4, bA, g4, g5, eC, cW, g6, g7, g8, g9, ha, eD, hb, hc, aN, eE int32
	var hd, he, hf, hg, hh, hi, hj, cX, hk, eF, bB, eG, hl, bC, hm, eH int32
	var hn, ho, cY, hp, a5, eI, hq, hr, cZ, hs, ht, eJ, hu, eK, hv, eL int32
	var eM, eN, hw, hx, hy, hz, hA, hB, eO, hC, hD, hE, c0, hF, bD, hG int32
	var eP, C, as, hH, eQ, hI, c1, c2, hJ, hK, hL, K, a6, L, bE, hM int32
	var eR, hN, hO, eS, hP, c3, hQ, eT, hR, bF, hS, eU, hT, hU, eV, hV int32
	var eW, a7, a8, bG, hW, eX, hX, c4, hY, hZ, h0, h1, h2, bH, h3, h4 int32
	var h5, h6, aO, bI, eY, eZ, h7, h8, h9, ia, ib, ic, id, c5, ie, ig int32
	var e0, a9, at, ih, ii, e1, ij, ik, e2, bJ, il, e3, im, in, c6, c7 int32
	var io, e4, ip, iq, e5, e6, e7, e8, ir, is, it, iu, iv, iw, bK, ix int32
	var iy, iz, e9, iA, c8, iB, fa, fb, S, iC, iD, bL, iE, iF, iG, T int32
	var iH, c9, aP, au, iI, iJ, iK, bM, fc, aQ, ba, bb, bc, bd, be, iL int32
	var fd, iM, iN, da, bf, aR, ab, ac, U, iO, iP, bN, fe, iQ, iR, iS int32
	var ff, db, iT, iU, iV, fg, iW, fh, fi, dc, iX, fj, bO, fk, iY, iZ int32
	var fl, W, fm, aS, i0, i1, i2, i3, i4, i5, aT, h, f, bg, dd, d int32
	var i6, bh, i7, i8, bP, bQ, bi, i9, ja, jb, fn, jc, fo, bR, bS, jd int32
	var bT, je, jf, jg, de, jh, fp, bj, bk, ji, bU, jj, jk, jl, fq, jm int32
	var jn, fr, fs, df, dg, jo, ft, bl, dh, jp, bm, jq, jr, js, di, jt int32
	var ju, jv, bV, Q, P, jw, dj, bW, jx, fu, jy, jz, jA, bX, jB, fv int32
	var fw, fx, dk, jC, bn, jD, jE, jF, jG, jH, bo, jI, jJ, jK, jL, jM int32
	var X, fy, fz, fA, fB, jN, jO, jP, jQ, jR, jS, jT, aU, jU, jV, bp int32
	var bY, aV, dl, dm, jW, fC, jX, jY, fD, jZ, j0, bZ, j1, j2, fE, j3 int32
	var dn, j4, b0, j5, j6, b1, j7, j8, j9, bq, ka, kb, b2, kc, kd, ke int32
	var do, dp, kf, kg, dq, kh, ki, kj, br, bs, bt, kk, kl, km, kn, ko int32
	var kp, bu, kq, kr, ks, kt, ku, fF, kv, kw, fG, fH, fI, kx, fJ, dr int32
	var ky, kz, kA, fK, b3, kB, kC, D, bv, z, aW, av, fL, fM, aw, kD int32
	var kE, kF, kG, kH, kI, fN, b4, kJ, kK, kL, ds, ax, fO, fP, fQ, fR int32
	var fS, dt, b5, fT, kM, b6, kN, fU, kO, kP, fV, kQ, kR, fW, fX, kS int32
	var du, b7, fY, dv, b8, fZ, kT, kU, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, b9, dw, gf, gg, dx, dy, dz, dA, kV int32
	var kW, ca, cb, kX, kY, kZ, gh, dB, dC, dD, dE, dF, k0, k1, cc, k2 int32
	var k3, k4, gi, dG, dH, dI, dJ, dK, k5, k6, cd, k7, k8, k9, gj, gk int32
	var dL, dM, dN, dO, la, lb, ce, cf, lc, ld, le, bw, cg, ch, ci, cj int32
	var ck, lf, lg, bx, cl, cm, cn, co, cp, lh, li, cq, cr, dP, dQ, dR int32
	var dS, dT, lj, lk, gl, cs, dU, dV, dW, dX, dY, ct, ll, ad, ae, af int32
	var ag, ah, ai, aj, lm, ay, az, aA, aB, aC, aD, aE, ln, lo, lp, l int32
	var n, o, p, q, r, s, t, lq, lr, ls, lt, lu, lv, J, lw, lx int32
	var ly int32
	var by, lz, lA, lB, lC, lD, F, i, G, H, g, dZ, cu, cv, aX, aY int64
	var aZ, cw, cx, a0, aF, Y, cy, lE, gm, ak, cz, gn, cA, gp, gq, gr int64
	var gs, d0, d1, cB, cC, lF, d2, d3, lG, gt, gu, N, al, A, am, gv int64
	var gw, k, cD, gx, cE, gy, gz, d4, d5, a1, Z, gA, aG, E, O, gB int64
	var R, cF, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, cG, ei int64
	var ej, cH, ek, cI, el, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, an, ao, ap, aq, ar, aH, aI int64
	var aJ, aK, aL, u, v, w, x, y int64
	aM = 0
	by = 0
	gC = m.G1
	if gC == 2 {
		goto s
	}
	aa = l0
	V = l1
	B = l2
	c = l3
	ew = aM
	cT = aM
	ex = aM
	a2 = aM
	cU = aM
	F = by
	i = by
	G = by
	H = by
	g = by
t:
	gQ = m.G1
	if gQ == 2 {
		goto u
	}
	j = aM
v:
	gX = m.G1
	if gX == 0 {
		goto w
	}
	bz = ew
	e = ex
x:
	gZ = m.G1
	if gZ == 0 {
		goto y
	}
	a3 = bz
	a4 = cT
	bA = cU
z:
	g4 = m.G1
	if g4|bA == 0 {
		goto A
	}
	g5 = m.G1
	eC = 0
	if base.B2i32(g5 == eC)|base.B2i32(j == eC) != 0 {
		goto B
	}
	bD = bA
C:
	hG = m.G1
	if hG == 0 {
		goto D
	}
	C = aa
	as = bD
g:
	hH = m.G1
	if hH == 0 {
		goto E
	}
	K = V
	a6 = a3
	L = a4
	bE = a2
F:
	hM = m.G1
	if a6 != 0 {
		goto G
	}
	eR = 1
H:
	if eR != 0 {
		goto I
	}
	eT = a6
J:
	hR = m.G1
	if hR != 0 {
		goto K
	}
	bF = e + 48
L:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	eV = bF
N:
	hV = m.G1
	if hV == 0 {
		goto O
	}
	a7 = eV
	a8 = bE
	bG = as
P:
	hW = m.G1
	if a8 != 0 {
		goto Q
	}
	eX = 1
R:
	if eX != 0 {
		goto S
	}
	fb = a7
	S = bG
T:
	iC = m.G1
	if iC == 0 {
		goto U
	}
	bL = fb
V:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
	T = bL
X:
	iH = m.G1
	if iH == 0 {
		goto Y
	}
	aP = C
	au = a8
Z:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	iK = m.G1
	if iK == 0 {
		goto ac
	}
	aQ = aP
	ba = K
	bb = T
	bc = L
	bd = au
	be = S
e:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(j == 6) != 0 {
		goto ad
	}
ae:
	iN = m.G1
	if iN == 0 {
		goto af
	}
	da = aQ
	bf = ba
	aR = bb
	ab = bc
	ac = bd
	U = be
ag:
	iO = m.G1
	iP = m.G1
	if iP != 0 {
		goto ah
	}
	bN = base.B2i32(da&16415 != 16389)
ai:
	if bN != 0 {
		goto aj
	}
	fe = 1
ak:
	if fe != 0 {
		goto al
	}
am:
	iS = m.G1
	if iS == 0 {
		goto an
	}
	db = bN
	aX = F
	aY = G
	aZ = H
ao:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(j == 8) != 0 {
		goto ap
	}
aq:
	iV = m.G1
	if iV == 0 {
		goto ar
	}
	aT = db
	h = bf
	f = aR
	bg = ab
	dd = ac
	d = U
	a0 = aX
	aF = aY
	Y = aZ
h:
	i6 = m.G1
	if i6 != 0 {
		goto as
	}
	bh = base.B2i32(f == 0)
at:
	i7 = m.G1
	if i7 == 0 {
		goto au
	}
	bP = aT
	bQ = bg
	bi = bh
av:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(j == 9) != 0 {
		goto aw
	}
	fn = bP
ax:
	jc = m.G1
	if jc == 0 {
		goto ay
	}
	bR = fn
	bS = bQ
	cy = a0
az:
	jd = m.G1
	if jd == 0 {
		goto aA
	}
	bT = bS
aB:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(j == 10) != 0 {
		goto aC
	}
aD:
	jg = m.G1
	if jg == 0 {
		goto aE
	}
	gm = cy
aF:
	de = bT
	ak = gm
aG:
	jh = m.G1
	if jh == 0 {
		goto aH
	}
	bj = bR
	bk = bi
	cz = aF
aI:
	ji = m.G1
	if ji == 0 {
		goto aJ
	}
	bU = de
aK:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(j == 11) != 0 {
		goto aL
	}
aM:
	jl = m.G1
	if jl == 0 {
		goto aN
	}
	fr = bj
	fs = bU
	gq = i
	gr = cz
aO:
	df = fr
	dg = fs
	gs = gq
	d0 = gr
aP:
	jo = m.G1
	if jo == 0 {
		goto aQ
	}
	ft = df
	bl = dg
	dh = bk
	d1 = ak
	cB = gs
	cC = d0
aR:
	jp = m.G1
	if jp != 0 {
		goto aS
	}
	bm = e + 48
aT:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(j == 12) != 0 {
		goto aU
	}
aV:
	js = m.G1
	if js == 0 {
		goto aW
	}
	di = dh
	d2 = d1
	d3 = Y
aX:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(j == 13) != 0 {
		goto aY
	}
	gt = cB
aZ:
	jv = m.G1
	if jv != 0 {
		goto a0
	}
	gu = 0
a1:
	bV = bm
	Q = bl
	P = di
	N = d2
	al = gt
	A = gu
	am = d3
a2:
	jw = m.G1
	if jw == 0 {
		goto a3
	}
	bW = bV
a4:
	jx = m.G1
	if bW != 0 {
		goto a5
	}
	fu = 1
a6:
	if fu != 0 {
		goto a7
	}
a8:
	jA = m.G1
	if jA == 0 {
		goto a9
	}
	bX = bW
	k = g
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	dk = bX
	d4 = al
	d5 = am
bc:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(j == 15) != 0 {
		goto bd
	}
be:
	ku = m.G1
	if ku == 0 {
		goto bf
	}
	fF = dk
	a1 = d4
	Z = d5
bg:
	kv = m.G1
	if kv == 0 {
		goto bh
	}
	fH = fF
	gA = N
bi:
	fI = fH
	aG = gA
	E = a1
	O = Z
bj:
	kx = m.G1
	if kx == 0 {
		goto bk
	}
	dr = fI
bl:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(j == 16) != 0 {
		goto bm
	}
bn:
	kA = m.G1
	if kA == 0 {
		goto bo
	}
	gf = dr
	gg = h
	dx = f
	dy = Q
	dz = P
	dA = d
	cF = aG
	d6 = E
	d7 = A
	d8 = O
	d9 = k
bp:
	kV = m.G1
	if kV == 0 {
		goto bq
	}
	ca = gf
	cb = gg
br:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(j == 17) != 0 {
		goto bs
	}
bt:
	kZ = m.G1
	if kZ == 0 {
		goto bu
	}
	gh = ca
	dB = cb
	dC = dx
	dD = dy
	dE = dz
	dF = dA
	ea = cF
	eb = d6
	ec = d7
	ed = d8
	ee = d9
bv:
	k0 = m.G1
	if k0 == 0 {
		goto bw
	}
	cc = gh
bx:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(j == 18) != 0 {
		goto by
	}
bz:
	k4 = m.G1
	if k4 == 0 {
		goto bA
	}
	gi = cc
	dG = dB
	dH = dC
	dI = dD
	dJ = dE
	dK = dF
	ef = ea
	eg = eb
	eh = ec
	cG = ed
	ei = ee
bB:
	k5 = m.G1
	if k5 == 0 {
		goto bC
	}
	cd = gi
bD:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(j == 19) != 0 {
		goto bE
	}
bF:
	k9 = m.G1
	if k9 == 0 {
		goto bG
	}
	gj = cd
	gk = dG
	dL = dH
	dM = dI
	dN = dJ
	dO = dK
	ej = ef
	cH = eg
	ek = eh
	cI = cG
	el = ei
bH:
	la = m.G1
	if la == 0 {
		goto bI
	}
	ce = gj
	cf = gk
bJ:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(j == 20) != 0 {
		goto bK
	}
bL:
	le = m.G1
	if le == 0 {
		goto bM
	}
	bw = ce
	cg = cf
	ch = dL
	ci = dM
	cj = dN
	ck = dO
	cJ = ej
	cK = cH
	cL = ek
	cM = cI
	cN = el
i:
	lf = m.G1
	if lf == 0 {
		goto bN
	}
	bx = bw
	cl = cg
	cm = ch
	cn = ci
	co = cj
	cp = ck
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	cS = cN
j:
	lh = m.G1
	if lh == 0 {
		goto bO
	}
	cq = bx
	cr = cl
	dP = c
	dQ = cm
	dR = cn
	dS = co
	dT = cp
	em = cO
	en = cP
	eo = cQ
	ep = cR
	eq = cS
k:
	lj = m.G1
	if lj != 0 {
		goto bP
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	gl = lk ^ cr
bQ:
	cs = cq
	dU = dP
	dV = dQ
	dW = dR
	dX = dS
	dY = dT
	er = em
	es = en
	et = eo
	eu = ep
	ev = eq
	ct = gl
l:
	ll = m.G1
	if ll == 0 {
		goto bR
	}
bS:
	ad = cs
	ae = ct
	af = dU
	ag = dV
	ah = dW
	ai = dX
	aj = dY
	an = er
	ao = es
	ap = et
	aq = eu
	ar = ev
b:
	lm = m.G1
	if lm == 0 {
		goto bT
	}
	ay = ad
	az = ae
	aA = af
	aB = ag
	aC = ah
	aD = ai
	aE = aj
	aH = an
	aI = ao
	aJ = ap
	aK = aq
	aL = ar
c:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(j == 21) != 0 {
		goto bU
	}
bV:
	lp = m.G1
	if lp == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 76
	gG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(I)))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lz = *(*int64)(unsafe.Add(a, uint32(I)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+40))
	lA = *(*int64)(unsafe.Add(a, uint32(I)+44))
	lB = *(*int64)(unsafe.Add(a, uint32(I)+52))
	lC = *(*int64)(unsafe.Add(a, uint32(I)+60))
	lD = *(*int64)(unsafe.Add(a, uint32(I)+68))
	gP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = gH
	V = gP
	B = gI
	c = gJ
	ew = gK
	cT = gL
	ex = gM
	a2 = gN
	cU = gO
	F = lz
	i = lA
	G = lB
	H = lC
	g = lD
	goto t
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = t
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(J)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(J)+52)) = w
	*(*int64)(unsafe.Add(a, uint32(J)+60)) = x
	*(*int64)(unsafe.Add(a, uint32(J)+68)) = y
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 76
	m.StepsLeft = b
	return 0
u:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	j = gW
	goto v
w:
	gY = m.G0
	ey = gY - 80
	m.G0 = ey
	bz = base.B2i32(aa <= 0)
	e = ey
	goto x
y:
	if bz != 0 {
		aQ = aa
		ba = V
		bb = bz
		bc = cT
		bd = a2
		be = cU
		goto e
	}
	ez = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(aa<<(uint(ez)%32)+V-4)))
	g1 = m.G0
	eA = 16
	cV = g1 - eA
	m.G0 = cV
	eB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = eB
	g2 = *(*int32)(unsafe.Add(a, uint32(eB+8)))
	m.StepsLeft = b - 1
	g3 = Fn8478(m, g2)
	a = m.M
	b = m.StepsLeft
	m.G0 = cV + eA
	a3 = g0
	a4 = ez
	bA = g3
	goto z
A:
	C = aa
	as = 2
	goto g
B:
	cW = 0
	g6 = m.G1
	if g6 == 2 {
		goto bX
	}
	aN = a3
	eE = cW
bY:
	hd = m.G1
	if hd == 2 {
		goto bZ
	}
	cX = cW
b0:
	hk = m.G1
	if hk == 0 {
		goto b1
	}
	bB = eE
	eG = cW
b2:
	hl = m.G1
	if hl == 0 {
		goto b3
	}
	bC = bB
b4:
	hm = m.G1
	eH = 0
	if base.B2i32(hm == eH)|base.B2i32(cX == eH) != 0 {
		goto b5
	}
	cY = aN
b6:
	hp = m.G1
	if hp == 0 {
		goto b7
	}
	a5 = cY
	eI = bC
b8:
	hq = m.G1
	if hq == 0 {
		goto b9
	}
	cZ = eI
ca:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(cX == 1) != 0 {
		goto cb
	}
	eK = a5
cc:
	hv = m.G1
	if hv == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hF = m.G1
	if hF == 1 {
		l = aa
		n = V
		o = c
		p = a3
		q = a4
		r = a2
		s = bA
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 0
		goto a
	}
	bD = c0
	goto C
bX:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 8
	ha = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(eD)))
	hc = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aN = hb
	eE = hc
	goto bY
m:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = eN
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eL
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	c0 = 0
	goto f
bZ:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cX = hj
	goto b0
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	bB = eF
	eG = eF & 32768
	goto b2
b3:
	if eG != 0 {
		a5 = aN
		eI = bB
		goto b8
	}
	bC = int32(uint32(bB)>>16) & 15
	goto b4
b5:
	m.StepsLeft = b - 1
	hn = Fn4637(m, aN, bC)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		eL = aN
		eM = bC
		eN = 0
		goto m
	}
	cY = hn
	goto b6
b7:
	c0 = cY
	goto f
b9:
	hr = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	cZ = hr
	goto ca
cb:
	m.StepsLeft = b - 1
	ht = Fn4637(m, a5, cZ)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	hu = m.G1
	if hu == eJ {
		eL = a5
		eM = cZ
		eN = eJ
		goto m
	}
	eK = ht
	goto cc
cd:
	c0 = eK
	goto f
D:
	eP = aa - 1
	if eP != 0 {
		C = eP
		as = bD
		goto g
	}
	aQ = 0
	ba = V
	bb = a3
	bc = a4
	bd = a2
	be = bD
	goto e
E:
	eQ = base.B2i32(uint32(C) < 2)
	if uint32(C) < 2 {
		goto ce
	}
	hI = *(*int32)(unsafe.Add(a, uint32(V+4)))
	c1 = hI
	c2 = 2
cf:
	hJ = base.B2i32(c2 != C)
	if c2 != C {
		aQ = C
		ba = V
		bb = hJ
		bc = c1
		bd = eQ
		be = as
		goto e
	}
	hK = *(*int32)(unsafe.Add(a, _consts[43]))
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	K = hL
	a6 = hK
	L = c1
	bE = eQ
	goto F
ce:
	c1 = a4
	c2 = 1
	goto cf
G:
	eR = hM
	goto H
I:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(j == 1) != 0 {
		goto cg
	}
	c3 = a6
ch:
	hQ = m.G1
	if hQ == 0 {
		goto ci
	}
cj:
	eT = c3
	goto J
cg:
	m.StepsLeft = b - 1
	hO = Fn7829(m, 16786025, 9)
	a = m.M
	b = m.StepsLeft
	eS = 1
	hP = m.G1
	if hP == eS {
		l = C
		n = K
		o = c
		p = a6
		q = L
		r = bE
		s = as
		u = F
		v = i
		w = G
		x = H
		y = g
		t = eS
		goto a
	}
	c3 = hO
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[43])) = c3
	goto cj
K:
	bF = eT
	goto L
M:
	eU = 1
	m.StepsLeft = b - 1
	hT = Fn3371(m, as, 18730084, eU, bF)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == eU {
		l = C
		n = K
		o = c
		p = bF
		q = L
		r = bE
		s = as
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 2
		goto a
	}
	eV = hT
	goto N
O:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a7 = eW
	a8 = base.B2i32(eW == 10)
	bG = 1
	goto P
Q:
	eX = hW
	goto R
S:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(j == 3) != 0 {
		goto ck
	}
	c8 = a7
cl:
	iB = m.G1
	if iB != 0 {
		goto cm
	}
	fa = base.B2i32(c8 != 0)
cn:
	fb = c8
	S = fa
	goto T
ck:
	c4 = 0
	hY = m.G1
	if hY == 2 {
		goto co
	}
	aO = a7
	bI = 16786025
	eY = c4
	eZ = c4
cp:
	h7 = m.G1
	if h7 == 2 {
		goto cq
	}
	c5 = c4
cr:
	ie = m.G1
	if ie == 0 {
		goto cs
	}
	a9 = eY
	at = eZ
ct:
	ih = m.G1
	if ih == 0 {
		goto cu
	}
	ii = m.G1
	e1 = 0
	if base.B2i32(ii == e1)|base.B2i32(c5 == e1) != 0 {
		goto cv
	}
cw:
	ik = m.G1
	if ik != 0 {
		goto cx
	}
	e2 = base.B2i32(aO != 2)
cy:
	bJ = e2
n:
	il = m.G1
	if il == 0 {
		goto cz
	}
	e3 = bJ
cA:
	im = m.G1
	if im == 0 {
		goto cB
	}
	c6 = aO
	c7 = bI
cC:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c5 == 1) != 0 {
		goto cD
	}
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iA = m.G1
	if iA == 1 {
		l = C
		n = K
		o = c
		p = a7
		q = L
		r = a8
		s = bG
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 3
		goto a
	}
	c8 = e9
	goto cl
co:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 16
	h2 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aO = h3
	bI = h4
	eY = h6
	eZ = h5
	goto cp
p:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = e8
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = e5
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = e7
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	e9 = 0
	goto o
cq:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	c5 = id
	goto cr
cs:
	ig = m.G0
	e0 = ig - 32
	m.G0 = e0
	a9 = 1
	at = e0
	goto ct
cu:
	switch aO {
	case 0:
		goto cG
	default:
	case 6:
		bJ = a9
		goto n
	}
	e3 = a9
	goto cA
cG:
	bJ = 0
	goto n
cv:
	m.StepsLeft = b - 1
	Fn3900(m, 17968656, at)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		e5 = aO
		e6 = bI
		e7 = a9
		e8 = 0
		goto p
	}
	goto cw
cx:
	e2 = a9
	goto cy
cz:
	m.G0 = at + 32
	e9 = bJ
	goto o
cB:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = aO
	in = *(*int32)(unsafe.Add(a, _consts[3]))
	c6 = in
	c7 = at + 16
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn3887(m, c6, 17968656, c7)
	a = m.M
	b = m.StepsLeft
	e4 = 1
	ip = m.G1
	if ip == e4 {
		e5 = c6
		e6 = c7
		e7 = e3
		e8 = e4
		goto p
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	fa = bG
	goto cn
U:
	iD = *(*int32)(unsafe.Add(a, _consts[44]))
	bL = iD
	goto V
W:
	m.StepsLeft = b - 1
	iF = Fn5966(m, K, bL)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		l = C
		n = K
		o = c
		p = bL
		q = L
		r = a8
		s = S
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 4
		goto a
	}
	T = iF
	goto X
Y:
	c9 = base.B2i32(C != 1)
	if C != 1 {
		aT = C
		h = K
		f = T
		bg = L
		dd = c9
		d = S
		a0 = F
		aF = G
		Y = H
		goto h
	}
	if T != 0 {
		aT = C
		h = K
		f = T
		bg = L
		dd = c9
		d = S
		a0 = F
		aF = G
		Y = H
		goto h
	}
	aP = e + 48
	au = c9
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn7714(m, aP, K, 10)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		l = aP
		n = K
		o = c
		p = T
		q = L
		r = au
		s = S
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 5
		goto a
	}
	goto ab
ac:
	if B == 0 {
		ay = aP
		az = K
		aA = c
		aB = T
		aC = L
		aD = au
		aE = S
		aH = F
		aI = i
		aJ = G
		aK = H
		aL = g
		goto c
	}
	if B&3 != 0 {
		ay = aP
		az = K
		aA = c
		aB = T
		aC = L
		aD = au
		aE = S
		aH = F
		aI = i
		aJ = G
		aK = H
		aL = g
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	fc = base.B2i32(bM&2048 == 0)
	if bM&2048 == 0 {
		da = bM
		bf = fc
		aR = T
		ab = L
		ac = au
		U = S
		goto ag
	}
	ay = bM
	az = fc
	aA = c
	aB = T
	aC = L
	aD = au
	aE = S
	aH = F
	aI = i
	aJ = G
	aK = H
	aL = g
	goto c
ad:
	fd = 1
	m.StepsLeft = b - 1
	Fn8492(m, aQ, fd, 2)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == fd {
		l = aQ
		n = ba
		o = c
		p = bb
		q = bc
		r = bd
		s = be
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bN = da
	goto ai
aj:
	fe = iO
	goto ak
al:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(j == 7) != 0 {
		goto cH
	}
cI:
	goto am
cH:
	m.StepsLeft = b - 1
	Fn7454(m, B)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = bN
		n = bf
		o = c
		p = aR
		q = ab
		r = ac
		s = U
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 7
		goto a
	}
	goto cI
an:
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	cu = int64(uint64(dZ) >> 3)
	cv = int64(*(*int32)(unsafe.Add(a, uint32(B+12))))
	ff = base.B2i32(uint64(cv) <= uint64(cu))
	if uint64(cv) <= uint64(cu) {
		gf = ff
		gg = bf
		dx = aR
		dy = ab
		dz = ac
		dA = U
		cF = dZ
		d6 = i
		d7 = cv
		d8 = cu
		d9 = g
		goto bp
	}
	db = ff
	aX = dZ
	aY = cv
	aZ = cu
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7454(m, B)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		l = db
		n = bf
		o = c
		p = aR
		q = ab
		r = ac
		s = U
		u = aX
		v = i
		w = aY
		x = aZ
		y = g
		t = 8
		goto a
	}
	goto aq
ar:
	fg = B + 16
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if iW == 1 {
		goto cJ
	}
	if U != 0 {
		goto cK
	}
	cw = aX ^ 7
cL:
	fj = base.I32_wrap_i64(cw)
	bO = aR
	cx = cw
	fk = base.I32_wrap_i64(int64(uint64(cw) >> 3))
cM:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if iY&32 != 0 {
		goto cN
	}
	fl = fg
cO:
	W = fk + fl
	fm = 1
	aS = fm << (uint(fj&7) % 32)
	switch c - fm {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	i1 = int32(int64(i0) | int64(aS))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(i1)
	ad = W
	ae = aS
	af = c
	ag = bO
	ah = ab
	ai = ac
	aj = U
	an = cx
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
cJ:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fi = fh ^ 7
	if U != 0 {
		goto cR
	}
	dc = fi
cS:
	iX = base.I32_div_s(dc, int32(8))
	fj = dc
	bO = fi
	cx = aX
	fk = iX
	goto cM
cR:
	dc = fh
	goto cS
cK:
	cw = aX
	goto cL
cN:
	iZ = *(*int32)(unsafe.Add(a, uint32(fg)))
	fl = iZ
	goto cO
cQ:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	i5 = int32(int64(i4) ^ int64(aS))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(i5)
	ad = W
	ae = aS
	af = c
	ag = bO
	ah = ab
	ai = ac
	aj = U
	an = cx
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
cP:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	i3 = i2 & int32(int64(aS)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(i3)
	ad = W
	ae = aS
	af = c
	ag = bO
	ah = ab
	ai = ac
	aj = U
	an = cx
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
as:
	bh = dd
	goto at
au:
	if bh != 0 {
		ft = aT
		bl = bg
		dh = bh
		d1 = a0
		cB = i
		cC = aF
		goto aR
	}
	i8 = base.B2i32(aT == 2)
	if aT == 2 {
		gh = i8
		dB = h
		dC = f
		dD = bg
		dE = bh
		dF = d
		ea = a0
		eb = i
		ec = aF
		ed = Y
		ee = g
		goto bv
	}
	bP = e + 76
	bQ = e + 72
	bi = e + 68
	goto av
aw:
	m.StepsLeft = b - 1
	ja = Fn6708(m, h, bP, bQ, bi)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		l = bP
		n = h
		o = c
		p = f
		q = bQ
		r = bi
		s = d
		u = a0
		v = i
		w = aF
		x = Y
		y = g
		t = 9
		goto a
	}
	fn = ja
	goto ax
ay:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bR = fo
	bS = base.B2i32(fo == 2)
	cy = 0
	goto az
aA:
	if bS != 0 {
		de = bS
		ak = cy
		goto aG
	}
	bT = e + 48
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7714(m, bT, bR, h)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		l = bR
		n = h
		o = c
		p = f
		q = bT
		r = bi
		s = d
		u = cy
		v = i
		w = aF
		x = Y
		y = g
		t = 10
		goto a
	}
	goto aD
aE:
	lE = *(*int64)(unsafe.Add(a, uint32(e)+48))
	gm = lE
	goto aF
aH:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bj = fp
	bk = base.B2i32(fp == 2)
	cz = ak
	goto aI
aJ:
	if bk != 0 {
		df = bj
		dg = de
		gs = i
		d0 = cz
		goto aP
	}
	bU = e + 48
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn7714(m, bU, bj, h)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		l = bj
		n = h
		o = c
		p = f
		q = bU
		r = bk
		s = d
		u = ak
		v = i
		w = cz
		x = Y
		y = g
		t = 11
		goto a
	}
	goto aM
aN:
	gn = *(*int64)(unsafe.Add(a, uint32(e)+48))
	fq = base.B2i32(gn != -1)
	jm = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cA = gn + base.I64_extend_i32_u(fq&base.B2i32(jm == 0))
	jn = base.B2i32(uint64(ak) < uint64(cA))
	if uint64(ak) < uint64(cA) {
		goto cT
	}
	gp = ak
cU:
	fr = jn
	fs = fq
	gq = cA
	gr = gp
	goto aO
cT:
	gp = cA
	goto cU
aQ:
	bV = df
	Q = dg
	P = bk
	N = ak
	al = 0
	A = d0
	am = Y
	goto a2
aS:
	bm = ft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn7714(m, bm, h, 10)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		l = bm
		n = h
		o = c
		p = f
		q = bl
		r = dh
		s = d
		u = d1
		v = cB
		w = cC
		x = Y
		y = g
		t = 12
		goto a
	}
	goto aV
aW:
	lF = *(*int64)(unsafe.Add(a, uint32(e)+48))
	di = 0
	d2 = 0
	d3 = lF
	goto aX
aY:
	m.StepsLeft = b - 1
	lG = Fn7715(m, bl)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		l = bm
		n = h
		o = c
		p = f
		q = bl
		r = di
		s = d
		u = d2
		v = cB
		w = cC
		x = d3
		y = g
		t = 13
		goto a
	}
	gt = lG
	goto aZ
a0:
	gu = cC
	goto a1
a3:
	if B == 0 {
		ay = bV
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aE = d
		aH = N
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	if B&3 != 0 {
		ay = bV
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aE = d
		aH = N
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if dj&2048 != 0 {
		ay = dj
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aE = d
		aH = N
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	bW = base.B2i32(dj&16415 != 16389)
	goto a4
a5:
	fu = jx
	goto a6
a7:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 14) != 0 {
		goto cV
	}
cW:
	goto a8
cV:
	m.StepsLeft = b - 1
	Fn7454(m, B)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		l = bW
		n = h
		o = c
		p = f
		q = Q
		r = P
		s = d
		u = N
		v = al
		w = A
		x = am
		y = g
		t = 14
		goto a
	}
	goto cW
a9:
	gv = int64(*(*int32)(unsafe.Add(a, uint32(B+12))))
	if gv < 0 {
		goto cX
	}
	gw = gv << 3
cY:
	bX = base.B2i32(f == 0)
	k = gw
	goto ba
cX:
	gw = -1
	goto cY
bb:
	if bX != 0 {
		fF = bX
		a1 = al
		Z = am
		goto bg
	}
	fv = base.B2i32(uint64(k) < uint64(N))
	if fv == 0 {
		goto cZ
	}
	fx = fv
	gy = al
	gz = am
c0:
	dk = fx
	d4 = gy
	d5 = gz
	goto bc
cZ:
	cD = k - N
	if P != 0 {
		goto c1
	}
	gx = A
c2:
	cE = gx - N
	fw = base.B2i32(uint64(cE) <= uint64(cD))
	if uint64(cE) <= uint64(cD) {
		fI = fw
		aG = N
		E = cE
		O = cD
		goto bj
	}
	fx = fw
	gy = cE
	gz = cD
	goto c0
c1:
	gx = k
	goto c2
bd:
	bn = 0
	jD = m.G1
	if jD == 2 {
		goto c3
	}
	X = h
	fy = bn
	fz = bn
	fA = bn
	fB = bn
c4:
	jN = m.G1
	if jN == 2 {
		goto c5
	}
	aU = bn
c6:
	jU = m.G1
	if jU == 0 {
		goto c7
	}
	bY = fy
	aV = fz
	dl = fA
	dm = fB
c8:
	jW = m.G1
	fC = 0
	if base.B2i32(jW == fC)|base.B2i32(aU == fC) != 0 {
		goto c9
	}
	fD = bY
da:
	jZ = m.G1
	if jZ == 0 {
		goto db
	}
	bZ = fD
dc:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(aU == 1) != 0 {
		goto dd
	}
	dn = bZ
de:
	j4 = m.G1
	if j4 != 0 {
		goto df
	}
	b0 = base.B2i32(dn == 0)
dg:
	j5 = m.G1
	if j5 == 0 {
		goto dh
	}
	b1 = b0
di:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aU == 2) != 0 {
		goto dj
	}
	bq = b1
dk:
	ka = m.G1
	if ka == 0 {
		goto dl
	}
	b2 = X
dm:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aU == 3) != 0 {
		goto dn
	}
do:
	ke = m.G1
	if ke == 0 {
		goto dp
	}
	do = b2
	dp = bq
q:
	kf = m.G1
	if kf == 0 {
		goto dq
	}
	dq = do
dr:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(aU == 4) != 0 {
		goto ds
	}
dt:
	kj = m.G1
	if kj == 0 {
		goto du
	}
dv:
	kt = m.G1
	if kt == 1 {
		l = dk
		n = h
		o = c
		p = f
		q = Q
		r = P
		s = d
		u = N
		v = d4
		w = A
		x = d5
		y = k
		t = 15
		goto a
	}
	goto be
c3:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 20
	jH = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(bo)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	X = jI
	fy = jM
	fz = jJ
	fA = jK
	fB = jL
	goto c4
d:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = bt
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = dm
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 20
	goto dv
c5:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	aU = jT
	goto c6
c7:
	jV = m.G0
	bp = jV - 16
	m.G0 = bp
	bY = bp + 12
	aV = bp
	dl = bp + 8
	dm = bp + 4
	goto c8
c9:
	m.StepsLeft = b - 1
	jX = Fn6708(m, X, bY, dl, dm)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		br = X
		bs = bY
		bt = 0
		goto d
	}
	fD = jX
	goto da
db:
	j0 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bZ = j0
	goto dc
dd:
	m.StepsLeft = b - 1
	j2 = Fn7752(m, bZ)
	a = m.M
	b = m.StepsLeft
	fE = 1
	j3 = m.G1
	if j3 == fE {
		br = X
		bs = bZ
		bt = fE
		goto d
	}
	dn = j2
	goto de
df:
	b0 = dn
	goto dg
dh:
	if b0 != 0 {
		do = X
		dp = b0
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	b1 = j6
	goto di
dj:
	m.StepsLeft = b - 1
	j8 = Fn7752(m, b1)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		br = X
		bs = b1
		bt = 2
		goto d
	}
	bq = j8
	goto dk
dl:
	if bq == 0 {
		do = X
		dp = bq
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = X
	kb = *(*int32)(unsafe.Add(a, _consts[45]))
	b2 = kb
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3887(m, b2, 16859037, aV)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		br = b2
		bs = bq
		bt = 3
		goto d
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	kg = *(*int32)(unsafe.Add(a, _consts[45]))
	dq = kg
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn3887(m, dq, 16858960, 0)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		br = dq
		bs = dp
		bt = 4
		goto d
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	kw = base.B2i32(uint64(k) < uint64(Z))
	if uint64(k) < uint64(Z) {
		gi = kw
		dG = h
		dH = f
		dI = Q
		dJ = P
		dK = d
		ef = N
		eg = a1
		eh = A
		cG = Z
		ei = k
		goto bB
	}
	fG = base.B2i32(uint64(k-Z) < uint64(a1))
	if uint64(k-Z) < uint64(a1) {
		gj = fG
		gk = h
		dL = f
		dM = Q
		dN = P
		dO = d
		ej = N
		cH = a1
		ek = A
		cI = Z
		el = k
		goto bH
	}
	fH = fG
	gA = Z
	goto bi
bk:
	fJ = base.B2i32(E == 0)
	if E == 0 {
		ad = fJ
		ae = h
		af = c
		ag = f
		ah = Q
		ai = P
		aj = d
		an = aG
		ao = E
		ap = A
		aq = O
		ar = k
		goto b
	}
	dr = fJ
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn7454(m, B)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		l = dr
		n = h
		o = c
		p = f
		q = Q
		r = P
		s = d
		u = aG
		v = E
		w = A
		x = O
		y = k
		t = 16
		goto a
	}
	goto bn
bo:
	fK = B + 16
	b3 = base.I32_wrap_i64(aG) & 7
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if kB&32 != 0 {
		goto dw
	}
	D = fK
dx:
	gB = 3
	bv = base.I32_wrap_i64(int64(uint64(aG) >> (uint(gB) % 64)))
	z = bv + D
	R = aG + E - 1
	aW = base.I32_wrap_i64(R) & 7
	av = base.I32_wrap_i64(int64(uint64(R) >> (uint(gB) % 64)))
	if av == bv {
		goto dy
	}
	fN = 255
	if d != 0 {
		goto dz
	}
	b4 = int32(uint32(fN) >> (uint(b3) % 32))
dA:
	switch c - 1 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ds = kJ | b4
r:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ds)
	ax = av + (bv ^ -1)
	if 0 < ax {
		goto dD
	}
	gd = 255
	ge = aW ^ 7
	if d != 0 {
		goto dE
	}
	b9 = gd << (uint(ge) % 32)
dF:
	dw = D + av
	switch c - 1 {
	case 0:
		bw = dw
		cg = b9
		ch = f
		ci = z
		cj = D
		ck = d
		cJ = R
		cK = E
		cL = A
		cM = O
		cN = k
		goto i
	case 1:
		cq = dw
		cr = b9
		dP = c
		dQ = f
		dR = z
		dS = D
		dT = d
		em = R
		en = E
		eo = A
		ep = O
		eq = k
		goto k
	default:
		bx = dw
		cl = b9
		cm = f
		cn = z
		co = D
		cp = d
		cO = R
		cP = E
		cQ = A
		cR = O
		cS = k
		goto j
	}
dw:
	kC = *(*int32)(unsafe.Add(a, uint32(fK)))
	D = kC
	goto dx
dy:
	if d != 0 {
		goto dG
	}
	fM = 255
	aw = fM << (uint(aW^7) % 32) & int32(uint32(fM)>>(uint(b3)%32))
dH:
	switch c - 1 {
	case 0:
		goto dI
	case 1:
		goto dJ
	default:
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kE = kD | aw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kE)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	aj = d
	an = R
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dG:
	fL = 255
	aw = fL << (uint(b3) % 32) & int32(uint32(fL)>>(uint(aW^7)%32))
	goto dH
dJ:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kI = kH ^ aw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kI)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	aj = d
	an = R
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dI:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kG = kF & (aw ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kG)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	aj = d
	an = R
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dz:
	b4 = fN << (uint(b3) % 32)
	goto dA
dC:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ds = kL ^ b4
	goto r
dB:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ds = kK & (b4 ^ -1)
	goto r
dD:
	fO = 1
	fP = z + fO
	switch c - fO {
	case 0:
		goto dK
	case 1:
		goto dL
	default:
	}
	if ax != 0 {
		goto dM
	}
dN:
	f7 = 255
	f8 = aW ^ 7
	if d != 0 {
		goto dO
	}
	f9 = f7 << (uint(f8) % 32)
dP:
	bx = D + av
	cl = f9
	cm = f
	cn = z
	co = D
	cp = d
	cO = R
	cP = E
	cQ = A
	cR = O
	cS = k
	goto j
dK:
	if ax != 0 {
		goto dQ
	}
dR:
	ga = 255
	gb = aW ^ 7
	if d != 0 {
		goto dS
	}
	gc = ga << (uint(gb) % 32)
dT:
	bw = D + av
	cg = gc
	ch = f
	ci = z
	cj = D
	ck = d
	cJ = R
	cK = E
	cL = A
	cM = O
	cN = k
	goto i
dL:
	fQ = 3
	fR = ax & fQ
	fS = 0
	if uint32(fQ) <= uint32(av-bv-2) {
		goto dU
	}
	fY = c
	dv = fS
dV:
	b8 = D + (dv + bv) + 1
	fZ = fR
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	kU = kT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(kU)
	f0 = 1
	f1 = fZ - f0
	if f1 != 0 {
		b8 = b8 + f0
		fZ = f1
		goto dW
	}
	f2 = fY
	f3 = dv
dX:
	f4 = 255
	f5 = aW ^ 7
	if d != 0 {
		goto dY
	}
	f6 = f4 << (uint(f5) % 32)
dZ:
	cq = D + av
	cr = f6
	dP = f2
	dQ = f3
	dR = z
	dS = D
	dT = d
	em = R
	en = E
	eo = A
	ep = O
	eq = k
	goto k
dU:
	dt = fS
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = dt + z
	fT = b5 + 1
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	b6 = -1
	kN = kM ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(kN)
	fU = b5 + 2
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	kP = kO ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(kP)
	fV = b5 + 3
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	kR = kQ ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(kR)
	fW = 4
	fX = b5 + fW
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	du = kS ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(du)
	b7 = dt + fW
	if ax&2147483644 != b7 {
		dt = b7
		goto d0
	}
	if fR == 0 {
		f2 = du
		f3 = b7
		goto dX
	}
	fY = du
	dv = b7
	goto dV
dY:
	f6 = int32(uint32(f4) >> (uint(f5) % 32))
	goto dZ
dM:
	base.MemoryFill(m, fP, int32(255), ax)
	goto dN
dO:
	f9 = int32(uint32(f7) >> (uint(f8) % 32))
	goto dP
dQ:
	base.MemoryFill(m, fP, int32(0), ax)
	goto dR
dS:
	gc = int32(uint32(ga) >> (uint(gb) % 32))
	goto dT
dE:
	b9 = int32(uint32(gd) >> (uint(ge) % 32))
	goto dF
bq:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cF
	kW = *(*int32)(unsafe.Add(a, _consts[45]))
	ca = kW
	cb = e + 32
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3887(m, ca, 16858862, cb)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		l = ca
		n = cb
		o = c
		p = dx
		q = dy
		r = dz
		s = dA
		u = cF
		v = d6
		w = d7
		x = d8
		y = d9
		t = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	k1 = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = k1
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3887(m, cc, 16882970, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		l = cc
		n = dB
		o = c
		p = dC
		q = dD
		r = dE
		s = dF
		u = ea
		v = eb
		w = ec
		x = ed
		y = ee
		t = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(e))) = cG
	k6 = *(*int32)(unsafe.Add(a, _consts[45]))
	cd = k6
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3887(m, cd, 16858862, e)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		l = cd
		n = dG
		o = c
		p = dH
		q = dI
		r = dJ
		s = dK
		u = ef
		v = eg
		w = eh
		x = cG
		y = ei
		t = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cH
	lb = *(*int32)(unsafe.Add(a, _consts[45]))
	ce = lb
	cf = e + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3887(m, ce, 16858892, cf)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		l = ce
		n = cf
		o = c
		p = dL
		q = dM
		r = dN
		s = dO
		u = ej
		v = cH
		w = ek
		x = cI
		y = el
		t = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	cs = bw
	dU = c
	dV = ch
	dW = ci
	dX = cj
	dY = ck
	er = cJ
	es = cK
	et = cL
	eu = cM
	ev = cN
	ct = lg & (cg ^ -1)
	goto l
bO:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	cs = bx
	dU = c
	dV = cm
	dW = cn
	dX = co
	dY = cp
	er = cO
	es = cP
	et = cQ
	eu = cR
	ev = cS
	ct = li | cl
	goto l
bP:
	gl = cr
	goto bQ
bR:
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ct)
	goto bS
bT:
	m.G0 = e + 80
	m.StepsLeft = b
	return B
bU:
	m.StepsLeft = b - 1
	Fn3997(m, B)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aC
		r = aD
		s = aE
		u = aH
		v = aI
		w = aJ
		x = aK
		y = aL
		t = 21
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, iF, iG, iH, iI, iJ, E, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, d, y, w, fM, fN, d0, fO, d1, d2, br, fP, d3, iW int32
	var iX, iY, iZ, i0, i1, i2, f, i3, i4, fQ, d4, fR, fS, i5, d5, i6 int32
	var fT, fU, bs, d6, d7, L, d8, i7, i8, fV, i9, ja, jb, jc, jd, je int32
	var fW, fX, jf, aN, d9, jg, ea, aO, jh, eb, aP, ji, ec, aQ, jj, ed int32
	var aR, jk, ee, bt, ef, jl, fY, fZ, f0, f1, f2, f3, f4, f5, eg, bu int32
	var V, B, u, c, e, x, aS, ab, jm, f6, f7, f8, eh, jn, f9, bv int32
	var jo, jp, jq, jr, js, am, jt, ju, jv, jw, jx, jy, ei, an, bw, ga int32
	var bx, by, jz, jA, jB, jC, jD, jE, jF, aT, jG, jH, bz, bA, ac, jI int32
	var gb, jJ, jK, gc, jL, jM, bB, jN, gd, jO, jP, ej, ge, jQ, jR, gf int32
	var gg, jS, bC, bD, bE, jT, jU, jV, aU, jW, ek, jX, jY, bF, jZ, j0 int32
	var j1, bG, j2, gh, bH, bI, bJ, bK, bL, j3, j4, j5, j6, j7, j8, ao int32
	var j9, ka, kb, gi, kc, el, kd, aV, ke, kf, gj, kg, gk, em, kh, aW int32
	var bM, ki, gl, kj, kk, kl, en, km, gm, gn, gp, gq, eo, kn, ep, ko int32
	var gr, ad, eq, N, ap, kp, bN, kq, gs, gt, gu, er, kr, bO, ks, kt int32
	var ku, kv, kw, aq, kx, ky, kz, kA, kB, kC, es, ar, bP, gv, bQ, bR int32
	var kD, kE, kF, kG, kH, kI, kJ, aX, kK, kL, bS, bT, ae, kM, gw, kN int32
	var kO, gx, kP, kQ, bU, kR, gy, kS, kT, et, gz, kU, kV, gA, gB, kW int32
	var bV, bW, bX, kX, kY, kZ, aY, k0, eu, k1, k2, bY, k3, k4, k5, bZ int32
	var k6, gC, b0, b1, b2, b3, b4, k7, k8, k9, la, lb, lc, as, ld, le int32
	var lf, gD, lg, gE, b5, W, lh, aZ, li, lj, lk, ll, gF, a0, lm, ln int32
	var gG, gH, ev, ew, v, lo, gI, ex, lp, lq, lr, gJ, b6, at, au, ls int32
	var b7, lt, gK, gL, gM, ey, lu, b8, lv, lw, lx, ly, lz, av, lA, lB int32
	var lC, lD, lE, lF, ez, aw, b9, gN, ca, cb, lG, lH, lI, lJ, lK, lL int32
	var lM, a1, lN, lO, cc, cd, af, lP, gO, lQ, lR, gP, lS, lT, ce, lU int32
	var gQ, lV, lW, eA, gR, lX, lY, gS, gT, lZ, cf, cg, ch, l3, l4, l5 int32
	var a2, l6, eB, l7, l8, ci, l9, ma, mb, cj, mc, gU, ck, cl, cm, cn int32
	var co, md, me, mf, mg, mh, mi, ax, mj, mk, ml, gV, mm, gW, cp, Q int32
	var mn, cq, mo, mp, mq, mr, gX, ay, ms, gY, gZ, g0, g1, eC, A, g2 int32
	var mt, eD, mu, g3, X, a3, z, mv, cr, mw, g4, g5, g6, eE, mx, cs int32
	var my, mz, mA, mB, mC, az, mD, mE, mF, mG, mH, mI, eF, aA, ct, g7 int32
	var cu, cv, mJ, mK, mL, mM, mN, mO, mP, a4, mQ, mR, cw, cx, ag, mS int32
	var g8, mT, mU, g9, mV, mW, cy, mX, ha, mY, mZ, eG, hb, m0, m1, hc int32
	var hd, m2, cz, cA, cB, m3, m4, m5, a5, m6, eH, m7, m8, cC, m9, na int32
	var nb, cD, nc, he, cE, cF, cG, cH, cI, nd, ne, nf, ng, nh, ni, aB int32
	var nj, nk, nl, hf, nm, hg, cJ, R, nn, a6, no, np, nq, nr, hh, a7 int32
	var ns, nt, hi, hj, C, D, F, nu, cK, nv, nw, eI, aC, nx, cL, ny int32
	var hk, hl, hm, eJ, nz, cM, nA, nB, nC, nD, nE, aD, nF, nG, nH, nI int32
	var nJ, nK, eK, aE, cN, hn, cO, cP, nL, nM, nN, nO, nP, nQ, nR, a8 int32
	var nS, nT, cQ, cR, ah, nU, ho, nV, nW, hp, nX, nY, cS, nZ, hq, n0 int32
	var n1, eL, hr, n2, n3, hs, ht, n4, cT, cU, cV, n5, n6, n7, a9, n8 int32
	var eM, n9, oa, cW, ob, oc, od, cX, oe, hu, cY, cZ, c0, c1, c2, of int32
	var og, oh, oi, oj, ok, aF, ol, om, on, hv, oo, hw, c3, S, op, c4 int32
	var oq, or, os, ot, hx, ba, ou, hy, hz, eN, hA, T, ov, eO, ow, ox int32
	var c5, c6, oy, hB, hC, hD, eP, oz, c7, oA, oB, oC, oD, oE, aG, oF int32
	var oG, oH, oI, oJ, oK, eQ, aH, c8, hE, c9, da, oL, oM, oN, oO, oP int32
	var oQ, oR, bb, oS, oT, db, dc, ai, oU, hF, oV, oW, hG, oX, oY, dd int32
	var oZ, hH, o0, o1, eR, hI, o2, o3, hJ, hK, o4, de, df, dg, o5, o6 int32
	var o7, bc, o8, eS, o9, pa, dh, pb, pc, pd, di, pe, hL, dj, dk, dl int32
	var dm, dn, pf, pg, ph, pi, pj, pk, aI, pl, pm, pn, hM, po, hN, bd int32
	var I, pp, pq, pr, be, ps, aJ, pt, hO, hP, eT, pu, hQ, pv, pw, px int32
	var py, pz, eU, pA, hR, pB, pC, pD, pE, pF, pG, pH, hS, pI, hT, pJ int32
	var do, pK, hU, hV, pL, pM, U, pN, hW, hX, hY, pO, hZ, pP, pQ, pR int32
	var pS, pT, pU, pV, eV, pW, pX, pY, eW, pZ, eX, p0, O, p1, dp, p2 int32
	var h0, h1, h2, dq, p3, p4, p5, eY, p6, aK, bf, p7, p8, h3, p9, qa int32
	var h4, Y, dr, qb, ds, qc, eZ, h5, dt, du, h6, h7, h8, h9, ia, e0 int32
	var e1, e2, qd, e3, qe, qf, qg, qh, qi, dv, qj, qk, ql, qm, J, Z int32
	var ib, ic, qn, qo, qp, qq, qr, qs, qt, bg, qu, qv, e4, dw, dx, qw int32
	var id, ie, ig, e5, qx, ih, qy, qz, e6, qA, P, dy, qB, bh, qC, qD int32
	var dz, qE, e7, qF, qG, e8, qH, aj, qI, qJ, qK, e9, qL, qM, qN, ii int32
	var fa, qO, dA, dB, dC, dD, qP, qQ, qR, qS, qT, qU, dE, qV, qW, qX int32
	var ij, qY, ik, fb, fc, fd, K, qZ, q0, q1, q2, aL, fe, ff, bi, bj int32
	var bk, ak, q3, il, q4, im, bl, dF, q5, q6, q7, fg, q8, q9, ra, rb int32
	var in, bm, dG, dH, dI, dJ, dK, rc, rd, re, rf, bn, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, rg, io, rh, ri, ip, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, rj, rk, dU, rl, rm, rn, iq, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, ro, rp, dV, rq, rr, rs, ir, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, rt, ru, dW, rv, rw, rx, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, ry, rz, fI, rA, rB, rC, g, h, i, j, k, l, n int32
	var o, p, q, r, rD, rE, rF, rG, rH, rI, G, rJ, rK, rL int32
	var rM, s, dX, bo, rN, rO, al, iC, iD, aa, bp, aM, bq, dY, dZ, fJ int64
	var fK, fL, iE, t int64
	H = 0
	iF = m.G1
	if iF == 2 {
		goto M
	}
	d = l0
	y = l1
	w = l2
	fM = H
	fN = H
	d0 = H
	fO = H
	d1 = H
	d2 = H
	br = H
	fP = H
	d3 = H
	s = 0
N:
	iW = m.G1
	if iW == 2 {
		goto O
	}
	f = H
P:
	i3 = m.G1
	if i3 == 0 {
		goto Q
	}
	bs = fM
	d6 = fN
	d7 = fO
	L = fP
	d8 = H
R:
	i7 = m.G1
	if i7 == 0 {
		goto S
	}
	bu = y
	V = bs
	B = d6
	u = d0
	c = d7
	e = d1
	x = d2
	aS = br
	ab = d3
T:
	jm = m.G1
	if jm == 0 {
		goto U
	}
	eh = bu
V:
	jn = m.G1
	f9 = 0
	if base.B2i32(jn == f9)|base.B2i32(f == f9) != 0 {
		goto W
	}
	el = eh
X:
	kd = m.G1
	if kd == 0 {
		em = el
		goto Y
	}
	aV = el
j:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	gk = aV
aa:
	em = gk
Y:
	kh = m.G1
	if kh == 0 {
		goto ab
	}
	aW = em
	bM = V
ac:
	ki = m.G1
	if aW != 0 {
		goto ad
	}
	gl = 1
ae:
	if gl != 0 {
		goto af
	}
	gq = aW
	eo = bM
ag:
	kn = m.G1
	if kn == 0 {
		goto ah
	}
	ad = gq
	eq = eo
	N = aS
	ap = ab
ai:
	kp = m.G1
	if kp == 0 {
		goto aj
	}
	bN = eq
ak:
	kq = m.G1
	if kq == 0 {
		goto al
	}
	er = bN
am:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 3) != 0 {
		goto an
	}
	gE = B
ao:
	b5 = er
	W = gE
k:
	lh = m.G1
	if lh != 0 {
		goto ap
	}
	aZ = base.B2i32(W&1 == 0)
aq:
	li = m.G1
	if aZ|li != 0 {
		goto ar
	}
	a0 = W >> 1
as:
	lm = m.G1
	if lm == 0 {
		goto at
	}
	gG = aZ
	gH = ap
au:
	ev = gG
	ew = a0
	v = gH
av:
	lo = m.G1
	if lo == 0 {
		goto aw
	}
	ex = ev
ax:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(f == 5) != 0 {
		goto ay
	}
az:
	lr = m.G1
	if lr == 0 {
		goto aA
	}
	b6 = ad
	at = ex
	au = ew
aB:
	ls = m.G1
	if ls == 0 {
		goto aC
	}
	b7 = b6
aD:
	lt = m.G1
	if lt == 0 {
		goto aE
	}
	ey = b7
aF:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(f == 6) != 0 {
		goto aG
	}
	gW = x
aH:
	cp = ey
	Q = gW
l:
	mn = m.G1
	if mn != 0 {
		goto aI
	}
	cq = base.B2i32(Q&1 == 0)
aJ:
	mo = m.G1
	if cq|mo != 0 {
		goto aK
	}
	ay = Q >> 1
aL:
	ms = m.G1
	if ms == 0 {
		goto aM
	}
	gZ = au
	g0 = N
aN:
	g1 = ay
	eC = gZ
	A = Q
	g2 = g0
aO:
	mt = m.G1
	if mt == 0 {
		goto aP
	}
	X = g1
	a3 = eC
	z = g2
aQ:
	mv = m.G1
	if mv == 0 {
		goto aR
	}
	cr = at
aS:
	mw = m.G1
	if mw == 0 {
		goto aT
	}
	eE = cr
aU:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
	hg = u
aW:
	cJ = eE
	R = hg
m:
	nn = m.G1
	if nn != 0 {
		goto aX
	}
	a6 = base.B2i32(R&1 == 0)
aY:
	no = m.G1
	if a6|no != 0 {
		goto aZ
	}
	a7 = R >> 1
a0:
	ns = m.G1
	if ns == 0 {
		goto a1
	}
	hi = a6
	hj = a7
a2:
	C = hi
	D = hj
	F = R
a3:
	nu = m.G1
	if nu == 0 {
		goto a4
	}
	cK = d
a5:
	nv = m.G1
	if nv == 0 {
		goto a6
	}
	eI = cK
	aC = X
a7:
	nx = m.G1
	if nx == 0 {
		goto a8
	}
	cL = eI
a9:
	ny = m.G1
	if ny == 0 {
		goto ba
	}
	eJ = cL
bb:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
	hw = e
bd:
	c3 = eJ
	S = hw
n:
	op = m.G1
	if op != 0 {
		goto be
	}
	c4 = base.B2i32(S&1 == 0)
bf:
	oq = m.G1
	if c4|oq != 0 {
		goto bg
	}
	ba = S >> 1
bh:
	ou = m.G1
	if ou == 0 {
		goto bi
	}
	hz = aC
bj:
	eN = ba
	hA = hz
	T = S
bk:
	ov = m.G1
	if ov == 0 {
		goto bl
	}
	c5 = eN
	c6 = hA
bm:
	oy = m.G1
	if oy == 0 {
		goto bn
	}
	eP = c5
bo:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(f == 12) != 0 {
		goto bp
	}
	hN = c
bq:
	bd = eP
	I = hN
o:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(f == 13) != 0 {
		goto br
	}
	be = bd
bs:
	ps = m.G1
	if ps != 0 {
		goto bt
	}
	aJ = base.B2i32(be&1 == 0)
bu:
	pt = m.G1
	if pt == 0 {
		goto bv
	}
	eT = be
	bo = s
bw:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(f == 14) != 0 {
		goto bx
	}
	eX = eT
by:
	p0 = m.G1
	if p0 == 0 {
		Y = eX
		dr = aJ
		aM = bo
		goto p
	}
	O = eX
	bp = bo
bz:
	p1 = m.G1
	if p1 != 0 {
		goto bA
	}
	dp = base.B2i32(O == 0)
bB:
	p2 = m.G1
	if p2 == 0 {
		goto bC
	}
	dq = dp
bD:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(f == 15) != 0 {
		goto bE
	}
	eY = O
bF:
	p6 = m.G1
	if p6 == 0 {
		Y = eY
		dr = dq
		aM = bp
		goto p
	}
	aK = eY
	bf = dq
q:
	p7 = m.G1
	if p7 == 0 {
		goto bG
	}
bH:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(f == 16) != 0 {
		goto bI
	}
	h4 = aK
bJ:
	Y = h4
	dr = bf
	aM = bp
p:
	qb = m.G1
	if qb != 0 {
		goto bK
	}
	ds = base.B2i32(Y&1 == 0)
bL:
	qc = m.G1
	if qc == 0 {
		goto bM
	}
	e0 = ds
	e1 = C
	e2 = D
bN:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(f == 17) != 0 {
		goto bO
	}
	ik = Y
bP:
	fb = e0
	fc = e1
	fd = e2
	K = ik
bQ:
	qZ = m.G1
	if qZ == 0 {
		goto bR
	}
	fe = K
	ff = fb
	bi = fc
	bj = fd
	bk = I
	ak = T
	bq = aM
u:
	q3 = m.G1
	if q3 == 0 {
		goto bS
	}
	bl = fe
	dF = ff
bT:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(f == 18) != 0 {
		goto bU
	}
	fg = dF
bV:
	q8 = m.G1
	if q8 == 0 {
		goto bW
	}
	in = bl
bX:
	bm = in
	dG = fg
	dH = bi
	dI = bj
	dJ = bk
	dK = ak
	dY = bq
v:
	rc = m.G1
	if rc == 0 {
		goto bY
	}
bZ:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(f == 19) != 0 {
		goto b0
	}
b1:
	rf = m.G1
	if rf == 0 {
		goto b2
	}
	bn = bm
	dL = dG
	dM = dH
	dN = dI
	dO = F
	dP = dJ
	dQ = dK
	dR = A
	dS = z
	dT = v
	dZ = dY
w:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(f == 20) != 0 {
		goto b3
	}
b4:
	ri = m.G1
	if ri == 0 {
		goto b5
	}
	ip = bn
	fh = dL
	fi = dM
	fj = dN
	fk = dO
	fl = dP
	fm = dQ
	fn = dR
	fo = dS
	fp = dT
	fJ = dZ
b6:
	rj = m.G1
	if rj == 0 {
		goto b7
	}
	dU = ip
b8:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(f == 21) != 0 {
		goto b9
	}
ca:
	rn = m.G1
	if rn == 0 {
		goto cb
	}
	iq = dU
	fq = fh
	fr = fi
	fs = fj
	ft = fk
	fu = fl
	fv = fm
	fw = fn
	fx = fo
	fy = fp
	fK = fJ
cc:
	ro = m.G1
	if ro == 0 {
		goto cd
	}
	dV = iq
ce:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(f == 22) != 0 {
		goto cf
	}
cg:
	rs = m.G1
	if rs == 0 {
		goto ch
	}
	ir = dV
	fz = fq
	fA = fr
	fB = fs
	fC = ft
	fD = fu
	fE = fv
	fF = fw
	fG = fx
	fH = fy
	fL = fK
ci:
	rt = m.G1
	if rt == 0 {
		goto cj
	}
	dW = ir
ck:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(f == 23) != 0 {
		goto cl
	}
cm:
	rx = m.G1
	if rx == 0 {
		goto cn
	}
	is = dW
	it = fz
	iu = fA
	iv = fB
	iw = fC
	ix = fD
	iy = fE
	iz = fF
	iA = fG
	iB = fH
	iE = fL
co:
	ry = m.G1
	if ry == 0 {
		goto cp
	}
	fI = is
cq:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(f == 24) != 0 {
		goto cr
	}
cs:
	rC = m.G1
	if rC == 0 {
		goto ct
	}
	m.StepsLeft = b
	return
M:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 56
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iT = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iU = *(*int32)(unsafe.Add(a, uint32(E)+44))
	rM = *(*int64)(unsafe.Add(a, uint32(E)+48))
	iV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = iK
	y = iV
	w = iL
	fM = iM
	fN = iN
	d0 = iO
	fO = iP
	d1 = iQ
	d2 = iR
	br = iS
	fP = iT
	d3 = iU
	s = rM
	goto N
a:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = r
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = t
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 56
	m.StepsLeft = b
	return
O:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	f = i2
	goto P
Q:
	i4 = m.G0
	fQ = 16
	d4 = i4 - fQ
	m.G0 = d4
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fR
	fS = w + fQ
	i5 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = i5 & -536870912
	d5 = w + 20
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	fT = i6 & -2048
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(fT)
	*(*int64)(unsafe.Add(a, uint32(w+4))) = 8589934593
	fU = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = fU
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = fR
	bs = base.B2i32(d != 10)
	d6 = d5
	d7 = fU
	L = d4
	d8 = fT
	goto R
S:
	if bs == 0 {
		goto cu
	}
	if d <= 0 {
		bn = d
		dL = y
		dM = bs
		dN = d6
		dO = d0
		dP = d7
		dQ = d1
		dR = d2
		dS = br
		dT = d3
		dZ = s
		goto w
	}
	fW = 1
	fX = 2
	if d != fW {
		goto cv
	}
	aN = fW
	d9 = fX
cw:
	if uint32(d) <= uint32(aN) {
		ea = fX
		aO = aN
		goto cx
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aN<<2+y)))
	ea = jg
	aO = aN + 1
cx:
	if uint32(d) <= uint32(aO) {
		goto cy
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aO<<2+y)))
	eb = jh
	aP = aO + 1
cz:
	if uint32(d) <= uint32(aP) {
		goto cA
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aP<<2+y)))
	ec = ji
	aQ = aP + 1
cB:
	if uint32(d) <= uint32(aQ) {
		goto cC
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aQ<<2+y)))
	ed = jj
	aR = aQ + 1
cD:
	if uint32(d) <= uint32(aR) {
		goto cE
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aR<<2+y)))
	ee = jk
	bt = aR + 1
cF:
	ef = base.B2i32(uint32(bt) < uint32(d))
	if bt+ef != d {
		bn = d
		dL = y
		dM = bt
		dN = ea
		dO = ec
		dP = ee
		dQ = ed
		dR = eb
		dS = ef
		dT = d9
		dZ = s
		goto w
	}
	jl = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = ea
	fZ = ec
	f0 = ee
	f1 = ed
	f2 = eb
	f3 = ef
	f4 = d9
	f5 = d8 | 1984
	eg = jl
cG:
	*(*uint16)(unsafe.Add(a, uint32(w+20))) = uint16(f5)
	bu = base.B2i32(eg == 0)
	V = eg
	B = fY
	u = fZ
	c = f0
	e = f1
	x = f2
	aS = f3
	ab = f4
	goto T
cu:
	i8 = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if i8&-3 != 0 {
		goto cH
	}
	fV = 0
cI:
	i9 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(y+8)))
	jb = *(*int32)(unsafe.Add(a, uint32(y+12)))
	jc = *(*int32)(unsafe.Add(a, uint32(y+16)))
	jd = *(*int32)(unsafe.Add(a, uint32(y)))
	je = *(*int32)(unsafe.Add(a, uint32(y+20)))
	fY = jb
	fZ = i9
	f0 = 2
	f1 = jd
	f2 = ja
	f3 = br
	f4 = jc
	f5 = d8 | fV
	eg = je
	goto cG
cH:
	fV = 512
	goto cI
cv:
	jf = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aN = 2
	d9 = jf
	goto cw
cy:
	eb = 2
	aP = aO
	goto cz
cA:
	ec = 2
	aQ = aP
	goto cB
cC:
	ed = 2
	aR = aQ
	goto cD
cE:
	ee = 2
	bt = aR
	goto cF
U:
	if bu != 0 {
		aV = bu
		goto j
	}
	f6 = V & 3
	if f6 != 0 {
		aV = f6
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(V)))
	f8 = base.B2i32(f7&31 != 5)
	if f7&31 != 5 {
		aV = f8
		goto j
	}
	eh = f8
	goto V
W:
	bv = 0
	jo = m.G1
	if jo == 2 {
		goto cJ
	}
	ei = V
	an = 10
	bw = 1
	ga = bv
	bx = bv
	by = bv
cK:
	jz = m.G1
	if jz == 2 {
		goto cL
	}
	aT = bv
cM:
	jG = m.G1
	if jG == 0 {
		goto cN
	}
	bA = ei
	ac = ga
cO:
	jI = m.G1
	gb = 0
	if base.B2i32(jI == gb)|base.B2i32(aT == gb) != 0 {
		goto cP
	}
	gc = bA
cQ:
	jL = m.G1
	if jL == 0 {
		goto cR
	}
	bB = gc
cS:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(aT == 1) != 0 {
		goto cT
	}
cU:
	jP = m.G1
	if jP == 0 {
		goto cV
	}
	bC = bB
	bD = bx
	bE = by
cW:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(aT == 2) != 0 {
		goto cX
	}
	aU = bC
cY:
	jW = m.G1
	if jW != 0 {
		goto cZ
	}
	ek = base.B2i32(bw == 0)
c0:
	jX = m.G1
	if jX == 0 {
		goto c1
	}
	bF = aU
c2:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(aT == 3) != 0 {
		goto c3
	}
c4:
	j1 = m.G1
	if j1 == 0 {
		goto c5
	}
	bG = bF
x:
	j2 = m.G1
	if j2 == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kc = m.G1
	if kc == 1 {
		g = d
		h = eh
		i = V
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = 0
		goto a
	}
	el = gi
	goto X
cJ:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 24
	js = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(am)))
	ju = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(am)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ei = jt
	an = jy
	bw = ju
	ga = jv
	bx = jw
	by = jx
	goto cK
b:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = bL
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bK
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 24
	gi = 0
	goto y
cL:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aT = jF
	goto cM
cN:
	jH = m.G0
	bz = jH - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ei
	bA = bz + 12
	ac = bz
	goto cO
cP:
	m.StepsLeft = b - 1
	jJ = Fn7496(m, bA)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bH = bA
		bI = an
		bJ = bx
		bK = by
		bL = 0
		goto b
	}
	gc = jJ
	goto cQ
cR:
	jM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bB = jM
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn7500(m, bB)
	a = m.M
	b = m.StepsLeft
	gd = 1
	jO = m.G1
	if jO == gd {
		bH = bB
		bI = an
		bJ = bx
		bK = by
		bL = gd
		goto b
	}
	goto cU
cV:
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ge = ej + 16
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+1)))
	if jQ&32 != 0 {
		goto c7
	}
	gf = ge
c8:
	if bw != 0 {
		goto c9
	}
	gg = ac + 8
da:
	jS = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	bC = jS
	bD = gf
	bE = gg
	goto cW
c7:
	jR = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = jR
	goto c8
c9:
	gg = 0
	goto da
cX:
	m.StepsLeft = b - 1
	jU = Fn3176(m, bD, bC, bE, 0, an, 7)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		bH = bC
		bI = an
		bJ = bD
		bK = bE
		bL = 2
		goto b
	}
	aU = jU
	goto cY
cZ:
	ek = an
	goto c0
c1:
	if ek != 0 {
		bG = aU
		goto x
	}
	if aU != 2 {
		bG = aU
		goto x
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bF = jY
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3181(m, bF)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		bH = bF
		bI = ek
		bJ = bD
		bK = bE
		bL = 3
		goto b
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = ac + 16
	if bG == 2 {
		goto db
	}
	gh = bG
dc:
	gi = gh
	goto y
db:
	gh = 1
	goto dc
Z:
	m.StepsLeft = b - 1
	kf = Fn5989(m, V)
	a = m.M
	b = m.StepsLeft
	gj = 1
	kg = m.G1
	if kg == gj {
		g = d
		h = aV
		i = V
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = gj
		goto a
	}
	gk = kf
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	aW = base.B2i32(ab == 2)
	bM = 512
	goto ac
ad:
	gl = ki
	goto ae
af:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(f == 2) != 0 {
		goto dd
	}
	en = aW
de:
	km = m.G1
	if km != 0 {
		goto df
	}
	gm = en << 9
	gn = gm
	gp = gm & 7680
dg:
	gq = gn
	eo = gp
	goto ag
dd:
	m.StepsLeft = b - 1
	kk = Fn8203(m, ab)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		g = d
		h = aW
		i = bM
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = 2
		goto a
	}
	en = kk
	goto de
df:
	gn = en
	gp = bM
	goto dg
ah:
	ep = w + 16
	ko = *(*int32)(unsafe.Add(a, uint32(ep)))
	gr = ko&-7681 | eo
	*(*int32)(unsafe.Add(a, uint32(ep))) = gr
	ad = ep
	eq = gr
	N = base.B2i32(B == 2)
	ap = 8192
	goto ai
aj:
	if N != 0 {
		ev = eq
		ew = B
		v = ap
		goto av
	}
	bN = base.B2i32(B == 0)
	goto ak
al:
	if bN != 0 {
		b5 = bN
		W = B
		goto k
	}
	gs = B & 3
	if gs != 0 {
		b5 = gs
		W = B
		goto k
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)))
	gu = base.B2i32(gt&31 != 5)
	if gt&31 != 5 {
		b5 = gu
		W = B
		goto k
	}
	er = gu
	goto am
an:
	bO = 0
	ks = m.G1
	if ks == 2 {
		goto dh
	}
	es = B
	ar = 10
	bP = 1
	gv = bO
	bQ = bO
	bR = bO
di:
	kD = m.G1
	if kD == 2 {
		goto dj
	}
	aX = bO
dk:
	kK = m.G1
	if kK == 0 {
		goto dl
	}
	bT = es
	ae = gv
dm:
	kM = m.G1
	gw = 0
	if base.B2i32(kM == gw)|base.B2i32(aX == gw) != 0 {
		goto dn
	}
	gx = bT
do:
	kP = m.G1
	if kP == 0 {
		goto dp
	}
	bU = gx
dq:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(aX == 1) != 0 {
		goto dr
	}
ds:
	kT = m.G1
	if kT == 0 {
		goto dt
	}
	bV = bU
	bW = bQ
	bX = bR
du:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(aX == 2) != 0 {
		goto dv
	}
	aY = bV
dw:
	k0 = m.G1
	if k0 != 0 {
		goto dx
	}
	eu = base.B2i32(bP == 0)
dy:
	k1 = m.G1
	if k1 == 0 {
		goto dz
	}
	bY = aY
dA:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(aX == 3) != 0 {
		goto dB
	}
dC:
	k5 = m.G1
	if k5 == 0 {
		goto dD
	}
	bZ = bY
z:
	k6 = m.G1
	if k6 == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lg = m.G1
	if lg == 1 {
		g = d
		h = ad
		i = er
		j = B
		k = u
		l = c
		n = e
		o = x
		p = N
		q = ap
		t = s
		r = 3
		goto a
	}
	gE = gD
	goto ao
dh:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 24
	kw = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(aq)))
	ky = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	kC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	es = kx
	ar = kC
	bP = ky
	gv = kz
	bQ = kA
	bR = kB
	goto di
c:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = b4
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(as))) = b0
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = b3
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 24
	gD = 0
	goto A
dj:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aX = kJ
	goto dk
dl:
	kL = m.G0
	bS = kL - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = es
	bT = bS + 12
	ae = bS
	goto dm
dn:
	m.StepsLeft = b - 1
	kN = Fn7496(m, bT)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		b0 = bT
		b1 = ar
		b2 = bQ
		b3 = bR
		b4 = 0
		goto c
	}
	gx = kN
	goto do
dp:
	kQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bU = kQ
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn7500(m, bU)
	a = m.M
	b = m.StepsLeft
	gy = 1
	kS = m.G1
	if kS == gy {
		b0 = bU
		b1 = ar
		b2 = bQ
		b3 = bR
		b4 = gy
		goto c
	}
	goto ds
dt:
	et = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gz = et + 16
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(et)+1)))
	if kU&32 != 0 {
		goto dF
	}
	gA = gz
dG:
	if bP != 0 {
		goto dH
	}
	gB = ae + 8
dI:
	kW = *(*int32)(unsafe.Add(a, uint32(et+12)))
	bV = kW
	bW = gA
	bX = gB
	goto du
dF:
	kV = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = kV
	goto dG
dH:
	gB = 0
	goto dI
dv:
	m.StepsLeft = b - 1
	kY = Fn3176(m, bW, bV, bX, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		b0 = bV
		b1 = ar
		b2 = bW
		b3 = bX
		b4 = 2
		goto c
	}
	aY = kY
	goto dw
dx:
	eu = ar
	goto dy
dz:
	if eu != 0 {
		bZ = aY
		goto z
	}
	if aY != 2 {
		bZ = aY
		goto z
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bY = k2
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn3181(m, bY)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		b0 = bY
		b1 = eu
		b2 = bW
		b3 = bX
		b4 = 3
		goto c
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.G0 = ae + 16
	if bZ == 2 {
		goto dJ
	}
	gC = bZ
dK:
	gD = gC
	goto A
dJ:
	gC = 1
	goto dK
ap:
	aZ = b5
	goto aq
ar:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 4) != 0 {
		goto dL
	}
	gF = W
dM:
	a0 = gF
	goto as
dL:
	m.StepsLeft = b - 1
	lk = Fn5792(m, W)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		g = d
		h = ad
		i = aZ
		j = W
		k = u
		l = c
		n = e
		o = x
		p = N
		q = ap
		t = s
		r = 4
		goto a
	}
	gF = lk
	goto dM
at:
	if 32 <= uint32(a0) {
		ip = d
		fh = ad
		fi = aZ
		fj = a0
		fk = u
		fl = c
		fm = e
		fn = x
		fo = N
		fp = ap
		fJ = s
		goto b6
	}
	ln = *(*int32)(unsafe.Add(a, uint32(w+16)))
	gG = ln
	gH = a0 << 13
	goto au
aw:
	gI = v | ev&-253953
	*(*int32)(unsafe.Add(a, uint32(ad))) = gI
	ex = gI
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn8218(m, w)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		g = d
		h = ad
		i = ex
		j = ew
		k = u
		l = c
		n = e
		o = x
		p = N
		q = v
		t = s
		r = 5
		goto a
	}
	goto az
aA:
	gJ = 0
	b6 = base.B2i32(x == 2)
	at = gJ
	au = gJ
	goto aB
aC:
	if b6 != 0 {
		g1 = b6
		eC = au
		A = x
		g2 = N
		goto aO
	}
	b7 = base.B2i32(x == 0)
	goto aD
aE:
	if b7 != 0 {
		cp = b7
		Q = x
		goto l
	}
	gK = x & 3
	if gK != 0 {
		cp = gK
		Q = x
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(x)))
	gM = base.B2i32(gL&31 != 5)
	if gL&31 != 5 {
		cp = gM
		Q = x
		goto l
	}
	ey = gM
	goto aF
aG:
	b8 = 0
	lv = m.G1
	if lv == 2 {
		goto dN
	}
	ez = x
	aw = 10
	b9 = 1
	gN = b8
	ca = b8
	cb = b8
dO:
	lG = m.G1
	if lG == 2 {
		goto dP
	}
	a1 = b8
dQ:
	lN = m.G1
	if lN == 0 {
		goto dR
	}
	cd = ez
	af = gN
dS:
	lP = m.G1
	gO = 0
	if base.B2i32(lP == gO)|base.B2i32(a1 == gO) != 0 {
		goto dT
	}
	gP = cd
dU:
	lS = m.G1
	if lS == 0 {
		goto dV
	}
	ce = gP
dW:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(a1 == 1) != 0 {
		goto dX
	}
dY:
	lW = m.G1
	if lW == 0 {
		goto dZ
	}
	cf = ce
	cg = ca
	ch = cb
d0:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(a1 == 2) != 0 {
		goto d1
	}
	a2 = cf
d2:
	l6 = m.G1
	if l6 != 0 {
		goto d3
	}
	eB = base.B2i32(b9 == 0)
d4:
	l7 = m.G1
	if l7 == 0 {
		goto d5
	}
	ci = a2
d6:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(a1 == 3) != 0 {
		goto d7
	}
d8:
	mb = m.G1
	if mb == 0 {
		goto d9
	}
	cj = ci
B:
	mc = m.G1
	if mc == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mm = m.G1
	if mm == 1 {
		g = d
		h = ey
		i = at
		j = au
		k = u
		l = c
		n = e
		o = x
		p = N
		q = v
		t = s
		r = 6
		goto a
	}
	gW = gV
	goto aH
dN:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 24
	lz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(av)))
	lB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(av)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(av)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(av)+20))
	lF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ez = lA
	aw = lF
	b9 = lB
	gN = lC
	ca = lD
	cb = lE
	goto dO
d:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = co
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cn
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 24
	gV = 0
	goto C
dP:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	a1 = lM
	goto dQ
dR:
	lO = m.G0
	cc = lO - 16
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = ez
	cd = cc + 12
	af = cc
	goto dS
dT:
	m.StepsLeft = b - 1
	lQ = Fn7496(m, cd)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		ck = cd
		cl = aw
		cm = ca
		cn = cb
		co = 0
		goto d
	}
	gP = lQ
	goto dU
dV:
	lT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ce = lT
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn7500(m, ce)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	lV = m.G1
	if lV == gQ {
		ck = ce
		cl = aw
		cm = ca
		cn = cb
		co = gQ
		goto d
	}
	goto dY
dZ:
	eA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gR = eA + 16
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+1)))
	if lX&32 != 0 {
		goto eb
	}
	gS = gR
ec:
	if b9 != 0 {
		goto ed
	}
	gT = af + 8
ee:
	lZ = *(*int32)(unsafe.Add(a, uint32(eA+12)))
	cf = lZ
	cg = gS
	ch = gT
	goto d0
eb:
	lY = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = lY
	goto ec
ed:
	gT = 0
	goto ee
d1:
	m.StepsLeft = b - 1
	l4 = Fn3176(m, cg, cf, ch, 0, aw, 7)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		ck = cf
		cl = aw
		cm = cg
		cn = ch
		co = 2
		goto d
	}
	a2 = l4
	goto d2
d3:
	eB = aw
	goto d4
d5:
	if eB != 0 {
		cj = a2
		goto B
	}
	if a2 != 2 {
		cj = a2
		goto B
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ci = l8
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn3181(m, ci)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		ck = ci
		cl = eB
		cm = cg
		cn = ch
		co = 3
		goto d
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	m.G0 = af + 16
	if cj == 2 {
		goto ef
	}
	gU = cj
eg:
	gV = gU
	goto C
ef:
	gU = 1
	goto eg
aI:
	cq = cp
	goto aJ
aK:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(f == 7) != 0 {
		goto eh
	}
	gX = cq
ei:
	ay = gX
	goto aL
eh:
	m.StepsLeft = b - 1
	mq = Fn5792(m, Q)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		g = d
		h = cq
		i = at
		j = au
		k = u
		l = c
		n = e
		o = Q
		p = N
		q = v
		t = s
		r = 7
		goto a
	}
	gX = mq
	goto ei
aM:
	gY = base.B2i32(32 <= uint32(ay))
	if 32 <= uint32(ay) {
		iq = d
		fq = ay
		fr = at
		fs = au
		ft = u
		fu = c
		fv = e
		fw = Q
		fx = gY
		fy = v
		fK = s
		goto cc
	}
	gZ = ay << 18
	g0 = gY
	goto aN
aP:
	eD = w + 16
	mu = *(*int32)(unsafe.Add(a, uint32(eD)))
	g3 = mu&-8126465 | eC
	*(*int32)(unsafe.Add(a, uint32(eD))) = g3
	X = eD
	a3 = g3
	z = base.B2i32(u == 2)
	goto aQ
aR:
	if z != 0 {
		C = at
		D = a3
		F = u
		goto a3
	}
	cr = base.B2i32(u == 0)
	goto aS
aT:
	if cr != 0 {
		cJ = cr
		R = u
		goto m
	}
	g4 = u & 3
	if g4 != 0 {
		cJ = g4
		R = u
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(u)))
	g6 = base.B2i32(g5&31 != 5)
	if g5&31 != 5 {
		cJ = g6
		R = u
		goto m
	}
	eE = g6
	goto aU
aV:
	cs = 0
	my = m.G1
	if my == 2 {
		goto ej
	}
	eF = u
	aA = 10
	ct = 1
	g7 = cs
	cu = cs
	cv = cs
ek:
	mJ = m.G1
	if mJ == 2 {
		goto el
	}
	a4 = cs
em:
	mQ = m.G1
	if mQ == 0 {
		goto en
	}
	cx = eF
	ag = g7
eo:
	mS = m.G1
	g8 = 0
	if base.B2i32(mS == g8)|base.B2i32(a4 == g8) != 0 {
		goto ep
	}
	g9 = cx
eq:
	mV = m.G1
	if mV == 0 {
		goto er
	}
	cy = g9
es:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(a4 == 1) != 0 {
		goto et
	}
eu:
	mZ = m.G1
	if mZ == 0 {
		goto ev
	}
	cz = cy
	cA = cu
	cB = cv
ew:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(a4 == 2) != 0 {
		goto ex
	}
	a5 = cz
ey:
	m6 = m.G1
	if m6 != 0 {
		goto ez
	}
	eH = base.B2i32(ct == 0)
eA:
	m7 = m.G1
	if m7 == 0 {
		goto eB
	}
	cC = a5
eC:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(a4 == 3) != 0 {
		goto eD
	}
eE:
	nb = m.G1
	if nb == 0 {
		goto eF
	}
	cD = cC
D:
	nc = m.G1
	if nc == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nm = m.G1
	if nm == 1 {
		g = d
		h = X
		i = eE
		j = a3
		k = u
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 8
		goto a
	}
	hg = hf
	goto aW
ej:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 24
	mC = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(az)))
	mE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(az)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(az)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eF = mD
	aA = mI
	ct = mE
	g7 = mF
	cu = mG
	cv = mH
	goto ek
e:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = cI
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cE
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = cH
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 24
	hf = 0
	goto E
el:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	a4 = mP
	goto em
en:
	mR = m.G0
	cw = mR - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = eF
	cx = cw + 12
	ag = cw
	goto eo
ep:
	m.StepsLeft = b - 1
	mT = Fn7496(m, cx)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		cE = cx
		cF = aA
		cG = cu
		cH = cv
		cI = 0
		goto e
	}
	g9 = mT
	goto eq
er:
	mW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cy = mW
	goto es
et:
	m.StepsLeft = b - 1
	Fn7500(m, cy)
	a = m.M
	b = m.StepsLeft
	ha = 1
	mY = m.G1
	if mY == ha {
		cE = cy
		cF = aA
		cG = cu
		cH = cv
		cI = ha
		goto e
	}
	goto eu
ev:
	eG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hb = eG + 16
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if m0&32 != 0 {
		goto eH
	}
	hc = hb
eI:
	if ct != 0 {
		goto eJ
	}
	hd = ag + 8
eK:
	m2 = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	cz = m2
	cA = hc
	cB = hd
	goto ew
eH:
	m1 = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = m1
	goto eI
eJ:
	hd = 0
	goto eK
ex:
	m.StepsLeft = b - 1
	m4 = Fn3176(m, cA, cz, cB, 0, aA, 7)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		cE = cz
		cF = aA
		cG = cA
		cH = cB
		cI = 2
		goto e
	}
	a5 = m4
	goto ey
ez:
	eH = aA
	goto eA
eB:
	if eH != 0 {
		cD = a5
		goto D
	}
	if a5 != 2 {
		cD = a5
		goto D
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cC = m8
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn3181(m, cC)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		cE = cC
		cF = eH
		cG = cA
		cH = cB
		cI = 3
		goto e
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	m.G0 = ag + 16
	if cD == 2 {
		goto eL
	}
	he = cD
eM:
	hf = he
	goto E
eL:
	he = 1
	goto eM
aX:
	a6 = cJ
	goto aY
aZ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(f == 9) != 0 {
		goto eN
	}
	hh = a3
eO:
	a7 = hh
	goto a0
eN:
	m.StepsLeft = b - 1
	nq = Fn5792(m, R)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		g = d
		h = X
		i = a6
		j = a3
		k = R
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 9
		goto a
	}
	hh = nq
	goto eO
a1:
	if 64 <= uint32(a7) {
		ir = d
		fz = X
		fA = a6
		fB = a7
		fC = R
		fD = c
		fE = e
		fF = A
		fG = z
		fH = v
		fL = s
		goto ci
	}
	nt = *(*int32)(unsafe.Add(a, uint32(w+16)))
	hi = a7 << 23
	hj = nt
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(X))) = D&-528482305 | C
	cK = base.B2i32(d != 7)
	goto a5
a6:
	if cK != 0 {
		fe = cK
		ff = X
		bi = C
		bj = D
		bk = c
		ak = e
		bq = s
		goto u
	}
	nw = base.B2i32(c == 2)
	if c == 2 {
		fe = nw
		ff = X
		bi = C
		bj = D
		bk = c
		ak = e
		bq = s
		goto u
	}
	eI = 0
	aC = base.B2i32(e == 2)
	goto a7
a8:
	if aC != 0 {
		eN = eI
		hA = aC
		T = e
		goto bk
	}
	cL = base.B2i32(e == 0)
	goto a9
ba:
	if cL != 0 {
		c3 = cL
		S = e
		goto n
	}
	hk = e & 3
	if hk != 0 {
		c3 = hk
		S = e
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	hm = base.B2i32(hl&31 != 5)
	if hl&31 != 5 {
		c3 = hm
		S = e
		goto n
	}
	eJ = hm
	goto bb
bc:
	cM = 0
	nA = m.G1
	if nA == 2 {
		goto eP
	}
	eK = e
	aE = 10
	cN = 1
	hn = cM
	cO = cM
	cP = cM
eQ:
	nL = m.G1
	if nL == 2 {
		goto eR
	}
	a8 = cM
eS:
	nS = m.G1
	if nS == 0 {
		goto eT
	}
	cR = eK
	ah = hn
eU:
	nU = m.G1
	ho = 0
	if base.B2i32(nU == ho)|base.B2i32(a8 == ho) != 0 {
		goto eV
	}
	hp = cR
eW:
	nX = m.G1
	if nX == 0 {
		goto eX
	}
	cS = hp
eY:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(a8 == 1) != 0 {
		goto eZ
	}
e0:
	n1 = m.G1
	if n1 == 0 {
		goto e1
	}
	cT = cS
	cU = cO
	cV = cP
e2:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(a8 == 2) != 0 {
		goto e3
	}
	a9 = cT
e4:
	n8 = m.G1
	if n8 != 0 {
		goto e5
	}
	eM = base.B2i32(cN == 0)
e6:
	n9 = m.G1
	if n9 == 0 {
		goto e7
	}
	cW = a9
e8:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(a8 == 3) != 0 {
		goto e9
	}
fa:
	od = m.G1
	if od == 0 {
		goto fb
	}
	cX = cW
F:
	oe = m.G1
	if oe == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oo = m.G1
	if oo == 1 {
		g = eJ
		h = aC
		i = C
		j = D
		k = F
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 10
		goto a
	}
	hw = hv
	goto bd
eP:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 24
	nE = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(aD)))
	nG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	nI = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	nJ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eK = nF
	aE = nK
	cN = nG
	hn = nH
	cO = nI
	cP = nJ
	goto eQ
f:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = c2
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cY
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = c1
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 24
	hv = 0
	goto G
eR:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	a8 = nR
	goto eS
eT:
	nT = m.G0
	cQ = nT - 16
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = eK
	cR = cQ + 12
	ah = cQ
	goto eU
eV:
	m.StepsLeft = b - 1
	nV = Fn7496(m, cR)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		cY = cR
		cZ = aE
		c0 = cO
		c1 = cP
		c2 = 0
		goto f
	}
	hp = nV
	goto eW
eX:
	nY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cS = nY
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn7500(m, cS)
	a = m.M
	b = m.StepsLeft
	hq = 1
	n0 = m.G1
	if n0 == hq {
		cY = cS
		cZ = aE
		c0 = cO
		c1 = cP
		c2 = hq
		goto f
	}
	goto e0
e1:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hr = eL + 16
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	if n2&32 != 0 {
		goto fd
	}
	hs = hr
fe:
	if cN != 0 {
		goto ff
	}
	ht = ah + 8
fg:
	n4 = *(*int32)(unsafe.Add(a, uint32(eL+12)))
	cT = n4
	cU = hs
	cV = ht
	goto e2
fd:
	n3 = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = n3
	goto fe
ff:
	ht = 0
	goto fg
e3:
	m.StepsLeft = b - 1
	n6 = Fn3176(m, cU, cT, cV, 0, aE, 7)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		cY = cT
		cZ = aE
		c0 = cU
		c1 = cV
		c2 = 2
		goto f
	}
	a9 = n6
	goto e4
e5:
	eM = aE
	goto e6
e7:
	if eM != 0 {
		cX = a9
		goto F
	}
	if a9 != 2 {
		cX = a9
		goto F
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cW = oa
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn3181(m, cW)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		cY = cW
		cZ = eM
		c0 = cU
		c1 = cV
		c2 = 3
		goto f
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	m.G0 = ah + 16
	if cX == 2 {
		goto fh
	}
	hu = cX
fi:
	hv = hu
	goto G
fh:
	hu = 1
	goto fi
be:
	c4 = c3
	goto bf
bg:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(f == 11) != 0 {
		goto fj
	}
	hx = c4
fk:
	ba = hx
	goto bh
fj:
	m.StepsLeft = b - 1
	os = Fn5792(m, S)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		g = c4
		h = aC
		i = C
		j = D
		k = F
		l = c
		n = S
		o = A
		p = z
		q = v
		t = s
		r = 11
		goto a
	}
	hx = os
	goto fk
bi:
	hy = base.B2i32(64 <= uint32(ba))
	if 64 <= uint32(ba) {
		is = ba
		it = hy
		iu = C
		iv = D
		iw = F
		ix = c
		iy = S
		iz = A
		iA = z
		iB = v
		iE = s
		goto co
	}
	hz = hy
	goto bj
bl:
	eO = w + 20
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	ox = ow&65472 | eN
	*(*uint16)(unsafe.Add(a, uint32(eO))) = uint16(ox)
	c5 = base.B2i32(c == 0)
	c6 = eO
	goto bm
bn:
	if c5 != 0 {
		bd = c5
		I = c
		goto o
	}
	hB = c & 3
	if hB != 0 {
		bd = hB
		I = c
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	hD = base.B2i32(hC&31 != 5)
	if hC&31 != 5 {
		bd = hD
		I = c
		goto o
	}
	eP = hD
	goto bo
bp:
	c7 = 0
	oA = m.G1
	if oA == 2 {
		goto fl
	}
	eQ = c
	aH = 10
	c8 = 1
	hE = c7
	c9 = c7
	da = c7
fm:
	oL = m.G1
	if oL == 2 {
		goto fn
	}
	bb = c7
fo:
	oS = m.G1
	if oS == 0 {
		goto fp
	}
	dc = eQ
	ai = hE
fq:
	oU = m.G1
	hF = 0
	if base.B2i32(oU == hF)|base.B2i32(bb == hF) != 0 {
		goto fr
	}
	hG = dc
fs:
	oX = m.G1
	if oX == 0 {
		goto ft
	}
	dd = hG
fu:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(bb == 1) != 0 {
		goto fv
	}
fw:
	o1 = m.G1
	if o1 == 0 {
		goto fx
	}
	de = dd
	df = c9
	dg = da
fy:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(bb == 2) != 0 {
		goto fz
	}
	bc = de
fA:
	o8 = m.G1
	if o8 != 0 {
		goto fB
	}
	eS = base.B2i32(c8 == 0)
fC:
	o9 = m.G1
	if o9 == 0 {
		goto fD
	}
	dh = bc
fE:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(bb == 3) != 0 {
		goto fF
	}
fG:
	pd = m.G1
	if pd == 0 {
		goto fH
	}
	di = dh
H:
	pe = m.G1
	if pe == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	po = m.G1
	if po == 1 {
		g = eP
		h = c6
		i = C
		j = D
		k = F
		l = c
		n = T
		o = A
		p = z
		q = v
		t = s
		r = 12
		goto a
	}
	hN = hM
	goto bq
fl:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 24
	oE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = *(*int32)(unsafe.Add(a, uint32(aG)))
	oG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	oI = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	oJ = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	oK = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eQ = oF
	aH = oK
	c8 = oG
	hE = oH
	c9 = oI
	da = oJ
	goto fm
g:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = dn
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dj
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = dm
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 24
	hM = 0
	goto I
fn:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	bb = oR
	goto fo
fp:
	oT = m.G0
	db = oT - 16
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = eQ
	dc = db + 12
	ai = db
	goto fq
fr:
	m.StepsLeft = b - 1
	oV = Fn7496(m, dc)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		dj = dc
		dk = aH
		dl = c9
		dm = da
		dn = 0
		goto g
	}
	hG = oV
	goto fs
ft:
	oY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dd = oY
	goto fu
fv:
	m.StepsLeft = b - 1
	Fn7500(m, dd)
	a = m.M
	b = m.StepsLeft
	hH = 1
	o0 = m.G1
	if o0 == hH {
		dj = dd
		dk = aH
		dl = c9
		dm = da
		dn = hH
		goto g
	}
	goto fw
fx:
	eR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	hI = eR + 16
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+1)))
	if o2&32 != 0 {
		goto fJ
	}
	hJ = hI
fK:
	if c8 != 0 {
		goto fL
	}
	hK = ai + 8
fM:
	o4 = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	de = o4
	df = hJ
	dg = hK
	goto fy
fJ:
	o3 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = o3
	goto fK
fL:
	hK = 0
	goto fM
fz:
	m.StepsLeft = b - 1
	o6 = Fn3176(m, df, de, dg, 0, aH, 7)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		dj = de
		dk = aH
		dl = df
		dm = dg
		dn = 2
		goto g
	}
	bc = o6
	goto fA
fB:
	eS = aH
	goto fC
fD:
	if eS != 0 {
		di = bc
		goto H
	}
	if bc != 2 {
		di = bc
		goto H
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dh = pa
	goto fE
fF:
	m.StepsLeft = b - 1
	Fn3181(m, dh)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		dj = dh
		dk = eS
		dl = df
		dm = dg
		dn = 3
		goto g
	}
	goto fG
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	m.G0 = ai + 16
	if di == 2 {
		goto fN
	}
	hL = di
fO:
	hM = hL
	goto I
fN:
	hL = 1
	goto fO
br:
	m.StepsLeft = b - 1
	pq = Fn8117(m, I)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		g = bd
		h = c6
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = s
		r = 13
		goto a
	}
	be = pq
	goto bs
bt:
	aJ = c6
	goto bu
bv:
	if aJ != 0 {
		O = be
		bp = s
		goto bz
	}
	dX = base.I64_extend_i32_s(be>>1) * 1000000000
	hO = base.B2i32(2147483647 < uint64(dX+1073741824))
	if hO != 0 {
		eT = hO
		bo = dX
		goto bw
	}
	hP = 1
	Y = base.I32_wrap_i64(dX)<<(uint(hP)%32) | hP
	dr = aJ
	aM = dX
	goto p
bx:
	hQ = 0
	pv = m.G1
	if pv == 2 {
		goto fP
	}
	al = bo
	hR = hQ
	iC = 0
fQ:
	pB = m.G1
	if pB == 2 {
		goto fR
	}
	hS = hQ
fS:
	pI = m.G1
	if pI == 0 {
		goto fT
	}
	do = hR
	aa = iC
fU:
	pK = m.G1
	hU = 0
	if base.B2i32(pK == hU)|base.B2i32(hS == hU) != 0 {
		goto fV
	}
	U = do
fW:
	pN = m.G1
	if pN == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pZ = m.G1
	if pZ == 1 {
		g = eT
		h = aJ
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bo
		r = 14
		goto a
	}
	eX = eW
	goto by
fP:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 20
	pz = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(pz)))
	rN = *(*int64)(unsafe.Add(a, uint32(eU)))
	rO = *(*int64)(unsafe.Add(a, uint32(eU)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	al = rN
	hR = pA
	iC = rO
	goto fQ
fY:
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = 0
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 4
	pV = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int64)(unsafe.Add(a, uint32(eV))) = al
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(eV)+12)) = aa
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 20
	eW = 0
	goto r
fR:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	hS = pH
	goto fS
fT:
	if !(uint64(al+1073741824) <= 2147483647) {
		iD = al >> 63
		pJ = *(*int32)(unsafe.Add(a, _consts[47]))
		do = pJ
		aa = iD ^ al - iD
		goto fU
	}
	hT = 1
	eW = base.I32_wrap_i64(al)<<(uint(hT)%32) | hT
	goto r
fV:
	hV = 1
	m.StepsLeft = b - 1
	pL = Fn3147(m, do, 2, hV)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == hV {
		goto fY
	}
	U = pL
	goto fW
fX:
	hW = *(*int32)(unsafe.Add(a, uint32(U)))
	if hW&16384 != 0 {
		goto fZ
	}
	pO = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(pO))) = aa
	if 4294967296 <= uint64(aa) {
		goto f0
	}
	hZ = base.B2i32(base.I32_wrap_i64(aa) != 0)
f1:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = hZ
f2:
	if al < 0 {
		goto f3
	}
f4:
	eW = U
	goto r
fZ:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = aa
	if base.I32_wrap_i64(aa) != 0 {
		goto f5
	}
	hX = 0
f6:
	if 4294967296 <= uint64(aa) {
		goto f7
	}
	hY = hX
f8:
	*(*int32)(unsafe.Add(a, uint32(U))) = hW&-16744449 | hY
	goto f2
f5:
	hX = 32768
	goto f6
f7:
	hY = 65536
	goto f8
f0:
	hZ = 2
	goto f1
f3:
	pP = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = pP & -8193
	goto f4
bA:
	dp = aJ
	goto bB
bC:
	if dp != 0 {
		aK = O
		bf = dp
		goto q
	}
	h0 = O & 2
	if h0 != 0 {
		aK = O
		bf = h0
		goto q
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(O)))
	h2 = base.B2i32(h1&31 != 10)
	if h1&31 != 10 {
		aK = O
		bf = h2
		goto q
	}
	dq = h2
	goto bD
bE:
	m.StepsLeft = b - 1
	p4 = Fn3210(m, O, 2000000001)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g = O
		h = dq
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bp
		r = 15
		goto a
	}
	eY = p4
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(L))) = 2000000001
	goto bH
bI:
	h3 = 1
	m.StepsLeft = b - 1
	p9 = Fn8516(m, aK, 42, h3, L)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == h3 {
		g = aK
		h = bf
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bp
		r = 16
		goto a
	}
	h4 = p9
	goto bJ
bK:
	ds = dr
	goto bL
bM:
	if ds != 0 {
		h8 = ds
		h9 = C
		ia = D
		goto J
	}
	eZ = Y >> 1
	h5 = 1000000
	dt = base.I32_div_s(eZ, h5)
	du = dt * h5
	h6 = base.B2i32(eZ != du)
	if eZ != du {
		h8 = h6
		h9 = du
		ia = dt
		goto J
	}
	h7 = 1
	fb = h6
	fc = du
	fd = dt
	K = dt<<(uint(h7)%32) | h7
	goto bQ
J:
	e0 = h8
	e1 = h9
	e2 = ia
	goto bN
bO:
	e3 = 0
	qe = m.G1
	if qe == 2 {
		goto f9
	}
	J = Y
	Z = 2000001
	ib = e3
	ic = e3
ga:
	qn = m.G1
	if qn == 2 {
		goto gb
	}
	bg = e3
gc:
	qu = m.G1
	if qu == 0 {
		goto gd
	}
	dw = ib
	dx = ic
ge:
	qw = m.G1
	if qw == 0 {
		goto gf
	}
	e5 = dw
gg:
	qx = m.G1
	ih = 0
	if base.B2i32(qx == ih)|base.B2i32(bg == ih) != 0 {
		goto gh
	}
	e6 = Z
gi:
	qA = m.G1
	if qA == 0 {
		fa = e6
		goto K
	}
	P = e6
	dy = e5
s:
	qB = m.G1
	if qB != 0 {
		goto gj
	}
	bh = base.B2i32(P == 0)
gk:
	qC = m.G1
	if qC == 0 {
		goto gl
	}
	dz = P
gm:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(bg == 1) != 0 {
		goto gn
	}
	e8 = dz
gp:
	qH = m.G1
	if qH == 0 {
		fa = e8
		goto K
	}
	aj = e8
t:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(bg == 2) != 0 {
		goto gq
	}
	e9 = J
gr:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(bg == 3) != 0 {
		goto gs
	}
	ii = aj
gt:
	fa = ii
K:
	qO = m.G1
	if qO == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qY = m.G1
	if qY == 1 {
		g = Y
		h = e0
		i = e1
		j = e2
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = aM
		r = 17
		goto a
	}
	ik = ij
	goto bP
f9:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 16
	qi = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(dv)))
	qk = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	J = qj
	Z = qm
	ib = qk
	ic = ql
	goto ga
h:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = dD
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dA
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = dx
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 16
	ij = 0
	goto L
gb:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	bg = qt
	goto gc
gd:
	qv = m.G0
	e4 = qv - 16
	m.G0 = e4
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = Z
	dw = base.B2i32(J == 0)
	dx = e4
	goto ge
gf:
	if dw != 0 {
		P = Z
		dy = dw
		goto s
	}
	id = J & 3
	if id != 0 {
		P = Z
		dy = id
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(J)))
	ig = base.B2i32(ie&31 != 14)
	if ie&31 != 14 {
		P = Z
		dy = ig
		goto s
	}
	e5 = ig
	goto gg
gh:
	m.StepsLeft = b - 1
	qy = Fn3399(m, J, Z)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		dA = J
		dB = Z
		dC = e5
		dD = 0
		goto h
	}
	e6 = qy
	goto gi
gj:
	bh = dy
	goto gk
gl:
	if bh != 0 {
		aj = P
		goto t
	}
	if P&3 != 0 {
		aj = P
		goto t
	}
	qD = *(*int32)(unsafe.Add(a, uint32(P)))
	if qD&31 != 4 {
		aj = P
		goto t
	}
	dz = dx + 12
	goto gm
gn:
	e7 = 1
	m.StepsLeft = b - 1
	qF = Fn8603(m, J, 3729, e7, dz)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == e7 {
		dA = J
		dB = dz
		dC = bh
		dD = e7
		goto h
	}
	e8 = qF
	goto gp
gq:
	m.StepsLeft = b - 1
	qJ = Fn5983(m, J, 15, 16850819, 16831423)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		dA = J
		dB = aj
		dC = bh
		dD = 2
		goto h
	}
	e9 = qJ
	goto gr
gs:
	m.StepsLeft = b - 1
	qM = Fn6770(m, e9, aj)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		dA = e9
		dB = aj
		dC = bh
		dD = 3
		goto h
	}
	ii = qM
	goto gt
gu:
	m.G0 = dx + 16
	ij = fa
	goto L
bR:
	if K == 0 {
		aL = K
		goto i
	}
	if K&3 != 0 {
		aL = K
		goto i
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if q0&31 != 15 {
		aL = K
		goto i
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if q1 != 3 {
		aL = K
		goto i
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aL = q2
i:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aL
	bm = aL
	dG = fb
	dH = fc
	dI = fd
	dJ = I
	dK = T
	dY = aM
	goto v
bS:
	if ak != 2 {
		bl = w + 20
		dF = L + 12
		goto bT
	}
	il = w + 20
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	im = q4 & 65472
	*(*uint16)(unsafe.Add(a, uint32(il))) = uint16(im)
	bm = 1
	dG = im
	dH = bi
	dI = bj
	dJ = bk
	dK = ak
	dY = bq
	goto v
bU:
	m.StepsLeft = b - 1
	q6 = Fn8204(m, ak, dF)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		g = bl
		h = dF
		i = bi
		j = bj
		k = F
		l = bk
		n = ak
		o = A
		p = z
		q = v
		t = bq
		r = 18
		goto a
	}
	fg = q6
	goto bV
bW:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	ra = q9&65472 | fg
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(ra)
	rb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	in = rb
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bm
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn8213(m, w)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		g = bm
		h = dG
		i = dH
		j = dI
		k = F
		l = dJ
		n = dK
		o = A
		p = z
		q = v
		t = dY
		r = 19
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = L + 12
	m.G0 = L + 16
	m.StepsLeft = b
	return
b3:
	io = 1
	m.StepsLeft = b - 1
	Fn8492(m, bn, io, 8)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == io {
		g = bn
		h = dL
		i = dM
		j = dN
		k = dO
		l = dP
		n = dQ
		o = dR
		p = dS
		q = dT
		t = dZ
		r = 20
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	rk = *(*int32)(unsafe.Add(a, _consts[3]))
	dU = rk
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3887(m, dU, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		g = dU
		h = fh
		i = fi
		j = fj
		k = fk
		l = fl
		n = fm
		o = fn
		p = fo
		q = fp
		t = fJ
		r = 21
		goto a
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	rp = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = rp
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3887(m, dV, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		g = dV
		h = fq
		i = fr
		j = fs
		k = ft
		l = fu
		n = fv
		o = fw
		p = fx
		q = fy
		t = fK
		r = 22
		goto a
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	ru = *(*int32)(unsafe.Add(a, _consts[3]))
	dW = ru
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn3887(m, dW, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		g = dW
		h = fz
		i = fA
		j = fB
		k = fC
		l = fD
		n = fE
		o = fF
		p = fG
		q = fH
		t = fL
		r = 23
		goto a
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	rz = *(*int32)(unsafe.Add(a, _consts[3]))
	fI = rz
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3887(m, fI, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		g = fI
		h = it
		i = iu
		j = iv
		k = iw
		l = ix
		n = iy
		o = iz
		p = iA
		q = iB
		t = iE
		r = 24
		goto a
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fz, fA, fB, fC, fD, I, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, A, c, g, df, dg, at, aa, dh, ag, ab, di, ah int32
	var O, fR, fS, fT, fU, fV, fW, fX, j, fY, fZ, dj, dk, f0, dl, f1 int32
	var bV, a5, e, f, f2, bW, bX, f3, f4, bY, f5, au, av, f6, aR, f7 int32
	var a6, dm, f8, ai, a7, a8, f9, dn, ga, gb, h, gc, do, gd, dp, aS int32
	var a9, k, ge, ba, gf, bZ, gg, b0, dq, b1, bb, bc, gh, gi, dr, gj int32
	var bd, gk, ds, dt, b2, be, aT, gl, aw, b3, gm, du, gn, dv, b4, dw int32
	var gp, b5, P, b6, d, gq, gr, dx, gs, gt, gu, dy, dz, dA, aj, ak int32
	var ax, aU, gv, dB, dC, dD, gw, b7, gx, dE, ay, al, gy, gz, gA, gB int32
	var gC, gD, b8, gE, gF, gG, b9, ca, cb, gH, gI, gJ, gK, gL, gM, gN int32
	var dF, gO, bf, gP, dG, gQ, gR, dH, gS, gT, gU, gV, gW, gX, gY, cc int32
	var gZ, g0, g1, dI, g2, ac, g3, g4, bg, g5, bh, g6, aV, g7, g8, g9 int32
	var ha, hb, bi, hc, hd, he, hf, bj, dJ, dK, dL, hg, hh, hi, hj, hk int32
	var hl, hm, dM, hn, ho, cd, dN, dO, dP, dQ, dR, hp, bk, hq, dS, bl int32
	var dT, bm, hr, dU, hs, dV, dW, dX, dY, dZ, ht, ce, cf, hu, d0, hv int32
	var hw, hx, hy, hz, hA, hB, hC, bn, hD, hE, hF, hG, d1, hH, aW, d2 int32
	var hI, bo, hJ, hK, hL, d3, hM, cg, ch, hN, d4, d5, bp, hO, hP, ci int32
	var hQ, d6, hR, hS, d7, d8, cj, Q, az, aA, aB, hT, hU, ck, cl, hV int32
	var hW, am, aC, an, C, D, hX, d9, hY, hZ, h0, h1, h2, h3, cm, h4 int32
	var h5, h6, cn, co, cp, h7, h8, h9, ia, ib, ic, id, ea, ie, bq, ig int32
	var eb, ih, ii, ec, ij, ik, il, im, in, io, ip, cq, iq, ir, is, ed int32
	var it, B, iu, iv, iw, ee, ix, cr, cs, ef, eg, aX, eh, ei, br, iy int32
	var ct, bs, bt, bu, iz, iA, iB, aY, ej, ek, el, iC, em, en, iD, ao int32
	var aZ, iE, iF, iG, bv, iH, iI, iJ, bw, T, cu, ad, iK, iL, iM, U int32
	var iN, iO, iP, eo, cv, cw, iQ, iR, aD, aE, R, F, iS, bx, ep, iT int32
	var a0, by, iU, eq, iV, iW, iX, G, iY, bz, iZ, aF, i0, er, es, bA int32
	var cx, i1, i2, i3, i4, i5, i6, cy, i7, i8, i9, cz, cA, cB, ja, jb int32
	var jc, jd, je, jf, jg, et, jh, bB, ji, eu, jj, jk, ev, jl, jm, jn int32
	var jo, jp, jq, jr, cC, js, jt, ju, ew, jv, i, jw, jx, jy, ex, ae int32
	var jz, jA, jB, aG, ey, bC, ap, jC, ez, jD, aq, eA, cD, af, eB, jE int32
	var W, X, Y, jF, cE, bD, bE, bF, bG, jG, jH, jI, bH, a1, bI, a2 int32
	var a3, jJ, eC, eD, eE, bJ, bK, cF, cG, jK, jL, eF, jM, eG, eH, V int32
	var S, E, J, K, jN, bL, jO, aH, jP, jQ, eI, jR, eJ, bM, Z, jS int32
	var eK, eL, eM, cH, jT, eN, jU, jV, jW, jX, jY, eO, jZ, j0, bN, eP int32
	var j1, j2, j3, j4, j5, j6, j7, cI, j8, j9, a4, ka, eQ, kb, eR, kc int32
	var kd, cJ, ke, cK, kf, kg, eS, kh, eT, ki, eU, eV, kj, kk, kl, km int32
	var kn, ko, eW, kp, kq, kr, eX, ks, eY, bO, H, kt, ku, eZ, e0, e1 int32
	var cL, kv, kw, kx, bP, ky, e2, e3, ar, as, kz, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, kA, kB, kC, kD, kE, kF, kG, kH, e4, kI, kJ, kK int32
	var kL, kM, kN, kO, e5, kP, kQ, cM, kR, e6, e7, kS, kT, kU, kV, kW int32
	var kX, kY, e8, kZ, k0, k1, k2, k3, k4, k5, e9, bQ, cN, cO, cP, cQ int32
	var cR, cS, cT, k6, k7, bR, k8, cU, k9, la, lb, lc, ld, fa, le, lf int32
	var fb, fc, lg, lh, li, lj, lk, ll, lm, fd, ln, lo, bS, lp, lq, cV int32
	var cW, lr, fe, ls, lt, lu, lv, lw, lx, ly, lz, ff, lA, lB, lC, lD int32
	var lE, fg, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, lF int32
	var lG, bT, lH, lI, lJ, fh, fi, da, db, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, lK, dc, lL, lM, lN, lO, lP, ft, lQ, lR, fu, fv, lS int32
	var lT, lU, lV, lW, lX, lY, fw, lZ, l3, bU, l4, l5, dd, de, l6, fx int32
	var l7, l8, l9, ma, mb, mc, md, me, fy, mf, mg, mh, mi, mj, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, mk, ml, mm, mn int32
	var mo, mp, L, mq, mr, ms int32
	N = 0
	fz = m.G1
	if fz == 2 {
		goto x
	}
	A = l0
	c = l1
	g = l2
	df = N
	dg = N
	at = N
	aa = N
	dh = N
	ag = N
	ab = N
	di = N
	ah = N
	O = N
y:
	fR = m.G1
	if fR == 2 {
		goto z
	}
	j = N
A:
	fY = m.G1
	if fY == 0 {
		goto B
	}
	bV = df
	a5 = dg
	e = dh
	f = di
C:
	f2 = m.G1
	if f2 == 0 {
		goto D
	}
	ai = bV
	a7 = a5
	a8 = at
E:
	f9 = m.G1
	dn = 0
	if base.B2i32(f9 == dn)|base.B2i32(j == dn) != 0 {
		goto F
	}
	h = ag
G:
	gc = m.G1
	if gc == 0 {
		goto H
	}
	aS = a7
	a9 = a8
	k = ah
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	b1 = a9
	bb = aa
	bc = ab
K:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	bd = b1
M:
	gk = m.G1
	if gk == 0 {
		goto N
	}
	dt = bd
O:
	b2 = dt
	be = bb
	aT = bc
k:
	gl = m.G1
	if gl == 0 {
		goto P
	}
	b5 = ai
	P = aS
	b6 = b2
	d = be
Q:
	gq = m.G1
	if gq == 0 {
		goto R
	}
	aj = b5
	ak = P
	ax = b6
	aU = aT
S:
	gv = m.G1
	if gv == 0 {
		goto T
	}
	ay = aU
	al = O
U:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(j == 2) != 0 {
		goto V
	}
	ac = aj
W:
	g3 = m.G1
	if g3 == 0 {
		goto X
	}
	bg = ax
Y:
	g5 = m.G1
	if g5 == 0 {
		goto Z
	}
	bh = bg
aa:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(j == 3) != 0 {
		goto ab
	}
ac:
	d1 = bh
ad:
	hH = m.G1
	if hH != 0 {
		goto ae
	}
	aW = al + 628
af:
	d2 = ak
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = m.G1
	if hI != 0 {
		goto ah
	}
	bo = e + 12
ai:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(j == 4) != 0 {
		goto aj
	}
	d3 = bo
ak:
	hM = m.G1
	if hM == 0 {
		goto al
	}
	ch = d3
am:
	hN = m.G1
	if hN == 0 {
		goto an
	}
	d7 = ac
	d8 = ch
ao:
	cj = d7
	Q = d8
	az = aW
	aA = ay
	aB = al
l:
	hT = m.G1
	if hT == 0 {
		goto ap
	}
	cl = cj
aq:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(j == 5) != 0 {
		goto ar
	}
as:
	am = cl
	aC = Q
	an = az
	C = aA
	D = aB
g:
	hX = m.G1
	if h != 0 {
		goto at
	}
	d9 = 1
au:
	if d9 != 0 {
		goto av
	}
	aY = A
	ej = am
	ek = aC
	el = an
aw:
	iC = m.G1
	if iC == 0 {
		goto ax
	}
	ao = ej
	aZ = el
ay:
	iE = m.G1
	if iE == 0 {
		goto az
	}
	bw = aY
	T = ao
	cu = ek
	ad = aZ
aA:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(j == 9) != 0 {
		goto aB
	}
	U = cu
aC:
	iN = m.G1
	if iN == 0 {
		goto aD
	}
	cw = bw
aE:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(j == 10) != 0 {
		goto aF
	}
aG:
	aD = cw
	aE = T
	R = U
	F = ad
e:
	iS = m.G1
	if iS == 0 {
		goto aH
	}
	a0 = aD
	by = aE
aI:
	iU = m.G1
	if a0 != 0 {
		goto aJ
	}
	eq = 1
aK:
	if eq != 0 {
		goto aL
	}
	eE = a0
	bJ = by
	bK = R
	cF = F
	cG = d
aM:
	jK = m.G1
	if jK == 0 {
		goto aN
	}
	eH = eE
aO:
	V = eH
	S = bJ
	E = bK
	J = cF
	K = cG
b:
	jN = m.G1
	if jN != 0 {
		goto aP
	}
	bL = base.B2i32(k != 28)
aQ:
	jO = m.G1
	if jO == 0 {
		goto aR
	}
	bM = bL
	Z = S
aS:
	jS = m.G1
	if jS == 0 {
		goto aT
	}
	cH = bM
aU:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(j == 15) != 0 {
		goto aV
	}
	eY = Z
aW:
	bO = cH
	H = eY
h:
	kt = m.G1
	if kt == 0 {
		goto aX
	}
	cL = bO
aY:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(j == 16) != 0 {
		goto aZ
	}
	bP = cL
a0:
	ky = m.G1
	if ky == 0 {
		goto a1
	}
	e3 = bP
a2:
	ar = e3
	as = H
c:
	kz = m.G1
	if kz == 0 {
		goto a3
	}
	aI = ar
	aJ = as
	aK = E
	aL = J
	aM = K
	aN = h
	aO = C
	aP = k
	aQ = D
f:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(j == 17) != 0 {
		goto a4
	}
a5:
	k5 = m.G1
	if k5 == 0 {
		goto a6
	}
	e9 = aI
	bQ = aJ
	cN = aK
	cO = aL
	cP = aM
	cQ = aN
	cR = aO
	cS = aP
	cT = aQ
a7:
	k6 = m.G1
	if k6 == 0 {
		goto a8
	}
	bR = e9
a9:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(j == 18) != 0 {
		goto ba
	}
bb:
	lE = m.G1
	if lE == 0 {
		goto bc
	}
	fg = bR
	cX = c
	cY = g
	cZ = bQ
	c0 = cN
	c1 = cO
	c2 = j
	c3 = cP
	c4 = e
	c5 = cQ
	c6 = cR
	c7 = f
	c8 = cS
	c9 = cT
bd:
	lF = m.G1
	if lF == 0 {
		goto be
	}
	bT = fg
bf:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(c2 == 19) != 0 {
		goto bg
	}
bh:
	lJ = m.G1
	if lJ == 0 {
		goto bi
	}
	fh = bT
	fi = cX
	da = cY
	db = cZ
	fj = c0
	fk = c1
	fl = c2
	fm = c3
	fn = c4
	fo = c5
	fp = c6
	fq = c7
	fr = c8
	fs = c9
bj:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(fl == 20) != 0 {
		goto bk
	}
bl:
	mj = m.G1
	if mj == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 52
	fD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(I)))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(I)+36))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(I)+44))
	fP = *(*int32)(unsafe.Add(a, uint32(I)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	A = fE
	c = fQ
	g = fF
	df = fG
	dg = fH
	at = fI
	aa = fJ
	dh = fK
	ag = fL
	ab = fM
	di = fN
	ah = fO
	O = fP
	goto y
a:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = z
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = y
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 52
	m.StepsLeft = b
	return 0
z:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	j = fX
	goto A
B:
	fZ = m.G0
	dj = 16
	dk = fZ - dj
	m.G0 = dk
	f0 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(A+dj)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	bV = f1 & 2
	a5 = dl
	e = dk
	f = f0
	goto C
D:
	if bV == 0 {
		goto bn
	}
	au = a5
bo:
	av = *(*int32)(unsafe.Add(a, uint32(au-8)))
	if av == 0 {
		aI = A
		aJ = av
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(av)))
	switch int32(uint32(f6)>>12)&31 - 2 {
	case 0:
		goto bp
	default:
		aI = A
		aJ = av
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	case 4:
		a6 = av
	}
m:
	dm = a6 + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	ai = a6
	a7 = dm
	a8 = f8
	goto E
bn:
	bW = a5
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW-8)))
	if bX != 0 {
		goto br
	}
bs:
	f4 = *(*int32)(unsafe.Add(a, uint32(bW-4)))
	bY = f4 & -4
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if f5&2 == 0 {
		bW = bY
		goto bq
	}
	au = bY
	goto bo
br:
	f3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if f3&126976 == 24576 {
		a6 = bX
		goto m
	}
	goto bs
bp:
	aR = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if aR == 0 {
		aI = A
		aJ = aR
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if f7&126976 != 24576 {
		aI = A
		aJ = aR
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	}
	a6 = aR
	goto m
F:
	m.StepsLeft = b - 1
	ga = Fn8529(m, a8)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		l = A
		n = c
		o = g
		p = ai
		q = a7
		r = a8
		s = aa
		t = e
		u = ag
		v = ab
		w = f
		x = ah
		y = O
		z = 0
		goto a
	}
	h = ga
	goto G
H:
	do = *(*int32)(unsafe.Add(a, uint32(a7)))
	gd = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = gd & 31
	aS = do
	a9 = base.B2i32(dp != 2)
	k = dp
	goto I
J:
	if a9 != 0 {
		b2 = a9
		be = aa
		aT = ab
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bZ = gf & 15
	if bZ != 0 {
		goto bt
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	b0 = gg
bu:
	dq = base.B2i32(b0 == f)
	if b0 == f {
		b2 = dq
		be = ba
		aT = bZ
		goto k
	}
	b1 = dq
	bb = ba
	bc = bZ
	goto K
bt:
	b0 = 0
	goto bu
L:
	m.StepsLeft = b - 1
	gi = Fn5966(m, g, aS)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gj = m.G1
	if gj == dr {
		l = A
		n = c
		o = g
		p = ai
		q = aS
		r = b1
		s = bb
		t = e
		u = h
		v = bc
		w = f
		x = k
		y = O
		z = dr
		goto a
	}
	bd = gi
	goto M
N:
	ds = base.B2i32(bd == 0)
	if bd == 0 {
		e9 = A
		bQ = ai
		cN = aS
		cO = ds
		cP = bb
		cQ = h
		cR = bc
		cS = k
		cT = O
		goto a7
	}
	dt = ds
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	du = base.B2i32(gm&15 != 4)
	if du == 0 {
		goto bv
	}
	dw = du
bw:
	gp = *(*int32)(unsafe.Add(a, uint32(b3+32)))
	b5 = base.B2i32(aw == 0)
	P = aw
	b6 = dw
	d = gp
	goto Q
bv:
	if aw&1 != 0 {
		goto bx
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	dv = gn
by:
	b4 = dv & 512
	if b4 != 0 {
		fg = A
		cX = c
		cY = g
		cZ = b3
		c0 = aw
		c1 = b4
		c2 = j
		c3 = be
		c4 = e
		c5 = h
		c6 = aT
		c7 = f
		c8 = k
		c9 = O
		goto bd
	}
	dw = b4
	goto bw
bx:
	dv = int32(uint32(aw) >> 4)
	goto by
R:
	if b5 == 0 {
		goto bz
	}
bA:
	dx = P + 8
	*(*int32)(unsafe.Add(a, uint32(dx))) = d
	am = dx
	aC = P
	an = b6
	C = aT
	D = O
	goto g
n:
	aj = dy
	ak = dA
	ax = dz
	aU = base.B2i32(32767 < uint32(d))
	goto S
bB:
	gs = *(*int32)(unsafe.Add(a, uint32(P+4)))
	gt = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gu = *(*int32)(unsafe.Add(a, uint32(P+12)))
	dy = gs
	dz = gt
	dA = gu
	goto n
bC:
	dy = 0
	dz = int32(uint32(P)>>1) & 7
	dA = int32(uint32(P)>>4) & 8191
	goto n
bz:
	if P&1 != 0 {
		goto bC
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if gr&4 == 0 {
		goto bB
	}
	goto bA
T:
	if aU != 0 {
		goto i
	}
	if 8191 < uint32(ak) {
		goto i
	}
	if 7 < uint32(ax) {
		goto i
	}
	if aj == 0 {
		dB = 1
		dC = ax << (uint(dB) % 32)
		dD = dC | (ak<<4 | d<<17)
		cj = dD
		Q = dD | dB
		az = dC
		aA = aU
		aB = O
		goto l
	}
i:
	gw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if aj != 0 {
		goto bD
	}
	dE = aU
bE:
	ay = dE
	al = gw
	goto U
bD:
	b7 = aj + 4
	gx = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = gx + 1
	dE = b7
	goto bE
V:
	gz = m.G1
	if gz == 2 {
		goto bF
	}
	b9 = 10
	ca = aj
	cb = 20
bG:
	gH = m.G1
	if gH == 2 {
		goto bH
	}
	dF = 0
bI:
	gO = m.G1
	if gO == 0 {
		goto bJ
	}
	bf = b9
bK:
	gP = m.G1
	dG = 0
	if base.B2i32(gP == dG)|base.B2i32(dF == dG) != 0 {
		goto bL
	}
	dH = bf
bM:
	gS = m.G1
	if gS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g2 = m.G1
	if g2 == 1 {
		l = A
		n = c
		o = g
		p = aj
		q = ak
		r = ax
		s = d
		t = e
		u = h
		v = ay
		w = f
		x = k
		y = al
		z = 2
		goto a
	}
	ac = dI
	goto W
bF:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(b8)))
	gF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = gE
	ca = gF
	cb = gG
	goto bG
bO:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = bf
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = cb
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 12
	dI = 0
	goto o
bH:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	dF = gN
	goto bI
bJ:
	bf = b9<<12 | 256 | 26
	goto bK
bL:
	m.StepsLeft = b - 1
	gQ = Fn4357(m, ca, bf, cb)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bO
	}
	dH = gQ
	goto bM
bN:
	dI = dH
	goto o
X:
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = d
	g4 = *(*int32)(unsafe.Add(a, _consts[36]))
	bg = g4
	goto Y
Z:
	if bg != 0 {
		d1 = bg
		goto ad
	}
	bh = e + 8
	goto aa
ab:
	aV = 0
	g7 = m.G1
	if g7 == 2 {
		goto bP
	}
	bj = bh
	dJ = aV
	dK = aV
	dL = aV
bQ:
	hg = m.G1
	if hg == 2 {
		goto bR
	}
	dM = aV
bS:
	hn = m.G1
	if hn == 0 {
		goto bT
	}
	dS = aV
	bl = dJ
	dT = dK
	bm = dL
bU:
	hr = m.G1
	if hr == 0 {
		goto bV
	}
	cf = dT
bW:
	hu = m.G1
	d0 = 0
	if base.B2i32(hu == d0)|base.B2i32(dM == d0) != 0 {
		goto bX
	}
p:
	hw = m.G1
	if hw == 0 {
		goto bY
	}
q:
	hG = m.G1
	if hG == 1 {
		l = A
		n = c
		o = g
		p = ac
		q = ak
		r = bh
		s = d
		t = e
		u = h
		v = ay
		w = f
		x = k
		y = al
		z = 3
		goto a
	}
	goto ac
bP:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 16
	hb = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bi)))
	hd = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	he = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = hc
	dJ = hf
	dK = hd
	dL = he
	goto bQ
bZ:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bj
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bl
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	goto q
bR:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dM = hm
	goto bS
bT:
	ho = m.G0
	cd = ho - 16
	m.G0 = cd
	dN = *(*int32)(unsafe.Add(a, _consts[48]))
	dO = *(*int32)(unsafe.Add(a, _consts[36]))
	if dO != 0 {
		bk = dO
		goto r
	}
	dP = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = dP
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(dP+28)))
	if dR == dQ {
		bk = dQ
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	bk = hp
r:
	hq = *(*int32)(unsafe.Add(a, uint32(dN+44)))
	dS = base.B2i32(bk != hq)
	bl = cd
	dT = bk
	bm = dN
	goto bU
bV:
	if dS == 0 {
		goto b0
	}
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	if dW != 0 {
		ce = dW
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dX
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	if dZ == dY {
		ce = dY
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	ce = ht
s:
	cf = ce
	goto bW
b0:
	dU = bm + 48
	hs = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = hs + 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	*(*int32)(unsafe.Add(a, uint32(bj))) = dV
	goto p
bX:
	m.StepsLeft = b - 1
	Fn8976(m, cf, bm, bj)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto bZ
	}
	goto p
bY:
	m.G0 = bl + 16
	goto q
ae:
	aW = d1
	goto af
ah:
	bo = d2
	goto ai
aj:
	m.StepsLeft = b - 1
	hK = Fn7367(m, aW, ac, 4621, bo)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		l = A
		n = c
		o = g
		p = ac
		q = bo
		r = aW
		s = d
		t = e
		u = h
		v = ay
		w = f
		x = k
		y = al
		z = 4
		goto a
	}
	d3 = hK
	goto ak
al:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cg == 0 {
		d2 = cg
		goto ag
	}
	ch = cg
	goto am
an:
	d4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d4 != 0 {
		cj = d4
		Q = ch
		az = aW
		aA = ay
		aB = al
		goto l
	}
	d5 = e + 8
	bp = *(*int32)(unsafe.Add(a, _consts[48]))
	hO = *(*int32)(unsafe.Add(a, uint32(bp+184)))
	hP = *(*int32)(unsafe.Add(a, uint32(bp+44)))
	if hO == hP {
	}
	ci = bp + 48
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	d6 = hQ - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = d6
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	hR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if hR == 0 {
		goto b1
	}
b2:
	hS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d7 = d5
	d8 = hS
	goto ao
b1:
	*(*int32)(unsafe.Add(a, uint32(bp+44))) = 0
	goto b2
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	hU = base.B2i32(Q == 0)
	if Q == 0 {
		am = hU
		aC = Q
		an = az
		C = aA
		D = aB
		goto g
	}
	ck = Q & 3
	if ck != 0 {
		am = ck
		aC = Q
		an = az
		C = aA
		D = aB
		goto g
	}
	cl = ck
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4361(m, f, Q)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		l = A
		n = c
		o = g
		p = cl
		q = Q
		r = az
		s = d
		t = e
		u = h
		v = aA
		w = f
		x = k
		y = aB
		z = 5
		goto a
	}
	goto as
at:
	d9 = hX
	goto au
av:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(j == 6) != 0 {
		goto b3
	}
	B = aC
b4:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(j == 7) != 0 {
		goto b5
	}
b6:
	iw = m.G1
	if iw == 0 {
		goto b7
	}
	bs = A
	bt = am
	bu = an
b8:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(j == 8) != 0 {
		goto b9
	}
ca:
	iB = m.G1
	if iB == 0 {
		V = bs
		S = bt
		E = B
		J = bu
		K = d
		goto b
	}
	aY = bs
	ej = bt
	ek = B
	el = bu
	goto aw
b3:
	hZ = m.G1
	if hZ == 2 {
		goto cb
	}
	cn = 11
	co = 10
	cp = 24
cc:
	h7 = m.G1
	if h7 == 2 {
		goto cd
	}
	ea = 0
ce:
	ie = m.G1
	if ie == 0 {
		goto cf
	}
	bq = cn
cg:
	ig = m.G1
	eb = 0
	if base.B2i32(ig == eb)|base.B2i32(ea == eb) != 0 {
		goto ch
	}
	ec = bq
ci:
	ij = m.G1
	if ij == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	it = m.G1
	if it == 1 {
		l = A
		n = c
		o = g
		p = am
		q = aC
		r = an
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 6
		goto a
	}
	B = ed
	goto b4
cb:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	cn = h4
	co = h5
	cp = h6
	goto cc
ck:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = cp
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	ed = 0
	goto t
cd:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ea = id
	goto ce
cf:
	bq = cn<<12 | 256 | 26
	goto cg
ch:
	m.StepsLeft = b - 1
	ih = Fn4357(m, co, bq, cp)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto ck
	}
	ec = ih
	goto ci
cj:
	ed = ec
	goto t
b5:
	m.StepsLeft = b - 1
	Fn4371(m, B)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		l = A
		n = c
		o = g
		p = am
		q = B
		r = an
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 7
		goto a
	}
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = 4617
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ee
	ix = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ix | 17825792
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr&1 == ee {
		goto cl
	}
	ef = int32(uint32(cr) >> 4)
	eg = ef
	aX = ef & 12
cm:
	eh = 16
	ei = 4
	br = aX | int32(uint32(eg)>>(uint(ei)%32))&eh
	*(*int32)(unsafe.Add(a, uint32(B+eh))) = br
	*(*int32)(unsafe.Add(a, uint32(c+ei))) = B
	iy = base.B2i32(B == 0)
	if B == 0 {
		V = iy
		S = br
		E = B
		J = aX
		K = d
		goto b
	}
	ct = B & 3
	if ct != 0 {
		V = ct
		S = br
		E = B
		J = aX
		K = d
		goto b
	}
	bs = ct
	bt = br
	bu = aX
	goto b8
cl:
	cs = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	eg = cs
	aX = (int32(uint32(cs^-1)>>10)&8 | 4) & cs
	goto cm
b9:
	m.StepsLeft = b - 1
	Fn4361(m, f, B)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		l = bs
		n = c
		o = g
		p = bt
		q = B
		r = bu
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 8
		goto a
	}
	goto ca
ax:
	em = 4
	en = *(*int32)(unsafe.Add(a, uint32(c+em)))
	iD = *(*int32)(unsafe.Add(a, uint32(en+em)))
	ao = en
	aZ = base.B2i32(h != iD)
	goto ay
az:
	if aZ != 0 {
		goto cn
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+2)))
	if iG&128 == 0 {
		aD = aY
		aE = ao
		R = ao
		F = aZ
		goto e
	}
cn:
	bv = 18080432
	iH = base.B2i32(ao == bv)
	if ao == bv {
		aD = aY
		aE = iH
		R = bv
		F = aZ
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = c + 4
	T = iI
	cu = bv
	ad = iJ
	goto aA
aB:
	m.StepsLeft = b - 1
	iL = Fn8507(m, ad, h)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		l = bw
		n = c
		o = g
		p = T
		q = cu
		r = ad
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 9
		goto a
	}
	U = iL
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	iO = base.B2i32(T == 0)
	if T == 0 {
		aD = iO
		aE = T
		R = U
		F = ad
		goto e
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	eo = iP & 64
	if eo != 0 {
		aD = eo
		aE = T
		R = U
		F = ad
		goto e
	}
	cv = U & 3
	if cv != 0 {
		aD = cv
		aE = T
		R = U
		F = ad
		goto e
	}
	cw = cv
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4361(m, T, U)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = cw
		n = c
		o = g
		p = T
		q = U
		r = ad
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 10
		goto a
	}
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if bx != 0 {
		iT = *(*int32)(unsafe.Add(a, uint32(bx+12)))
		a0 = base.B2i32(d == iT)
		by = bx
		goto aI
	}
	ep = c + 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = 18080456
	V = ep
	S = bx
	E = R
	J = F
	K = d
	goto b
aJ:
	eq = iU
	goto aK
aL:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(j == 11) != 0 {
		goto co
	}
	G = by
cp:
	iY = m.G1
	if iY != 0 {
		goto cq
	}
	bz = base.B2i32(G == 0)
cr:
	iZ = m.G1
	if iZ == 0 {
		goto cs
	}
	bA = bz
	cx = R
ct:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(j == 12) != 0 {
		goto cu
	}
	i = cx
cv:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(j == 13) != 0 {
		goto cw
	}
cx:
	jy = m.G1
	if jy == 0 {
		goto cy
	}
	bD = bA
	bE = G
	bF = F
	bG = d
cz:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(j == 14) != 0 {
		goto cA
	}
cB:
	jI = m.G1
	if jI == 0 {
		V = bD
		S = bE
		E = i
		J = bF
		K = bG
		goto b
	}
	bH = bD
	a1 = bE
	bI = i
	a2 = bF
	a3 = bG
j:
	jJ = m.G1
	if jJ == 0 {
		goto cC
	}
	eE = bH
	bJ = a1
	bK = bI
	cF = a2
	cG = a3
	goto aM
co:
	m.StepsLeft = b - 1
	iW = Fn8509(m, h, d, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		l = a0
		n = c
		o = g
		p = by
		q = R
		r = F
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 11
		goto a
	}
	G = iW
	goto cp
cq:
	bz = a0
	goto cr
cs:
	if bz != 0 {
		bH = bz
		a1 = G
		bI = R
		a2 = F
		a3 = d
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	i0 = base.B2i32(aF == 0)
	if aF == 0 {
		bH = i0
		a1 = G
		bI = aF
		a2 = F
		a3 = d
		goto j
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	es = base.B2i32(er&15 == 7)
	if er&15 == 7 {
		bH = es
		a1 = G
		bI = aF
		a2 = F
		a3 = d
		goto j
	}
	bA = es
	cx = aF
	goto ct
cu:
	i2 = m.G1
	if i2 == 2 {
		goto cD
	}
	cz = 11
	cA = h
	cB = 24
cE:
	ja = m.G1
	if ja == 2 {
		goto cF
	}
	et = 0
cG:
	jh = m.G1
	if jh == 0 {
		goto cH
	}
	bB = cz
cI:
	ji = m.G1
	eu = 0
	if base.B2i32(ji == eu)|base.B2i32(et == eu) != 0 {
		goto cJ
	}
	ev = bB
cK:
	jl = m.G1
	if jl == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jv = m.G1
	if jv == 1 {
		l = bA
		n = c
		o = g
		p = G
		q = cx
		r = F
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 12
		goto a
	}
	i = ew
	goto cv
cD:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	cz = i7
	cA = i8
	cB = i9
	goto cE
cM:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = bB
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = cB
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 12
	ew = 0
	goto u
cF:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	et = jg
	goto cG
cH:
	bB = cz<<12 | 256 | 26
	goto cI
cJ:
	m.StepsLeft = b - 1
	jj = Fn4357(m, cA, bB, cB)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cM
	}
	ev = jj
	goto cK
cL:
	ew = ev
	goto u
cw:
	m.StepsLeft = b - 1
	Fn4371(m, i)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		l = bA
		n = c
		o = g
		p = G
		q = i
		r = F
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 13
		goto a
	}
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 4622
	ex = 8
	*(*int32)(unsafe.Add(a, uint32(i+ex))) = G
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae | 1048576
	jz = *(*int32)(unsafe.Add(a, uint32(G+ex)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	switch jA&15 - 2 {
	case 0:
		goto cN
	case 1:
		goto cO
	default:
		W = G
		X = ae
		Y = d
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i
	jF = base.B2i32(i == 0)
	if i == 0 {
		V = jF
		S = W
		E = i
		J = X
		K = Y
		goto b
	}
	cE = i & 3
	if cE != 0 {
		V = cE
		S = W
		E = i
		J = X
		K = Y
		goto b
	}
	bD = cE
	bE = W
	bF = X
	bG = Y
	goto cz
cO:
	if ae&4194304 != 0 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 255
	jD = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = jD
	eA = ae
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = aq | 262144
	if cD == aq {
		W = aq
		X = eA
		Y = cD
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == aq {
		goto cR
	}
	eB = af
cS:
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	jE = base.B2i32(aq != af)
	if aq != af {
		aq = af
		eA = af
		goto cQ
	}
	W = af
	X = af
	Y = jE
	goto d
cN:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = -1
	if ae&4194304 != 0 {
		W = G
		X = ae
		Y = d
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = jB
	ey = ae
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = aG | 262144
	if bC == aG {
		W = aG
		X = ey
		Y = bC
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	jC = base.B2i32(ap == aG)
	if ap == aG {
		goto cU
	}
	ez = ap
cV:
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if jC == 0 {
		aG = ap
		ey = ap
		goto cT
	}
	W = ap
	X = ap
	Y = bC
	goto d
cU:
	ez = bC
	goto cV
cP:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = -1
	W = G
	X = ae
	Y = d
	goto d
cR:
	eB = cD
	goto cS
cA:
	m.StepsLeft = b - 1
	Fn4361(m, f, i)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		l = bD
		n = c
		o = g
		p = bE
		q = i
		r = bF
		s = bG
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 14
		goto a
	}
	goto cB
cC:
	eC = 18080456
	eD = c + 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC
	V = eD
	S = a1
	E = eC
	J = a2
	K = a3
	goto b
aN:
	jL = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(jL))))
	jM = base.B2i32(eF&15 != 11)
	if eF&15 != 11 {
		V = jM
		S = bJ
		E = bK
		J = cF
		K = cG
		goto b
	}
	eG = bK + 12
	*(*int32)(unsafe.Add(a, uint32(eG))) = 4622
	eH = eG
	goto aO
aP:
	bL = V
	goto aQ
aR:
	if bL != 0 {
		ar = bL
		as = S
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E+8)))
	jP = base.B2i32(aH == 0)
	if aH == 0 {
		ar = jP
		as = aH
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	jR = base.B2i32(eI&15 == 11)
	if eI&15 == 11 {
		ar = jR
		as = aH
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	bM = base.B2i32(eJ == 0)
	Z = eJ
	goto aS
aT:
	if bM != 0 {
		bO = bM
		H = Z
		goto h
	}
	eK = Z & 3
	if eK != 0 {
		bO = eK
		H = Z
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	eM = base.B2i32(eL&8223 != 8195)
	if eL&8223 != 8195 {
		bO = eM
		H = Z
		goto h
	}
	cH = eM
	goto aU
aV:
	eN = 0
	jU = m.G1
	if jU == 2 {
		goto cW
	}
	bN = Z
	eP = eN
cX:
	j1 = m.G1
	if j1 == 2 {
		goto cY
	}
	cI = eN
cZ:
	j8 = m.G1
	if j8 == 0 {
		goto c0
	}
	a4 = eP
c1:
	ka = m.G1
	if a4 != 0 {
		goto c2
	}
	eQ = 1
c3:
	if eQ != 0 {
		goto c4
	}
	cK = a4
c5:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cI == 1) != 0 {
		goto c6
	}
	eT = bN
c7:
	ki = m.G1
	if ki == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ks = m.G1
	if ks == 1 {
		l = cH
		n = c
		o = g
		p = Z
		q = E
		r = J
		s = K
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 15
		goto a
	}
	eY = eX
	goto aW
cW:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 8
	jY = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	j0 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	bN = jZ
	eP = j0
	goto cX
w:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = eV
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bN
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = eU
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 8
	eX = 0
	goto v
cY:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	cI = j7
	goto cZ
c0:
	j9 = *(*int32)(unsafe.Add(a, _consts[49]))
	a4 = j9
	goto c1
c2:
	eQ = ka
	goto c3
c4:
	kb = m.G1
	eR = 0
	if base.B2i32(kb == eR)|base.B2i32(cI == eR) != 0 {
		goto c9
	}
	cJ = a4
da:
	ke = m.G1
	if ke == 0 {
		goto db
	}
dc:
	cK = cJ
	goto c5
c9:
	m.StepsLeft = b - 1
	kc = Fn7829(m, 16910577, 17)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		eU = a4
		eV = 0
		goto w
	}
	cJ = kc
	goto da
db:
	*(*int32)(unsafe.Add(a, _consts[49])) = cJ
	goto dc
c6:
	m.StepsLeft = b - 1
	kg = Fn8378(m, bN, cK)
	a = m.M
	b = m.StepsLeft
	eS = 1
	kh = m.G1
	if kh == eS {
		eU = cK
		eV = eS
		goto w
	}
	eT = kg
	goto c7
c8:
	eX = eT
	goto v
aX:
	ku = base.B2i32(H == 0)
	if H == 0 {
		ar = ku
		as = H
		goto c
	}
	eZ = H & 3
	if eZ != 0 {
		ar = eZ
		as = H
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	e1 = base.B2i32(e0&31 != 2)
	if e0&31 != 2 {
		ar = e1
		as = H
		goto c
	}
	cL = e1
	goto aY
aZ:
	m.StepsLeft = b - 1
	kw = Fn5966(m, g, H)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		l = cL
		n = c
		o = g
		p = H
		q = E
		r = J
		s = K
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 16
		goto a
	}
	bP = kw
	goto a0
a1:
	e2 = base.B2i32(bP == 0)
	if bP == 0 {
		fh = e2
		fi = c
		da = g
		db = H
		fj = E
		fk = J
		fl = j
		fm = K
		fn = e
		fo = h
		fp = C
		fq = f
		fr = k
		fs = D
		goto bj
	}
	e3 = e2
	goto a2
a3:
	m.G0 = e + 16
	m.StepsLeft = b
	return E
a4:
	kB = m.G1
	if kB == 2 {
		goto dd
	}
	e4 = 0
de:
	kI = m.G1
	if kI == 2 {
		goto df
	}
	e5 = N
dg:
	kP = m.G1
	if kP == 0 {
		goto dh
	}
	cM = e4
di:
	kR = m.G1
	e6 = 0
	if base.B2i32(kR == e6)|base.B2i32(e5 == e6) != 0 {
		goto dj
	}
dk:
	kT = m.G1
	if kT == 0 {
		goto dl
	}
dm:
	k4 = m.G1
	if k4 == 1 {
		l = aI
		n = c
		o = g
		p = aJ
		q = aK
		r = aL
		s = aM
		t = e
		u = aN
		v = aO
		w = f
		x = aP
		y = aQ
		z = 17
		goto a
	}
	goto a5
dd:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	e4 = kH
	goto de
dn:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = e7
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	e8 = 4
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + e8
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = cM
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + e8
	goto dm
df:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	e5 = kO
	goto dg
dh:
	kQ = *(*int32)(unsafe.Add(a, _consts[50]))
	cM = kQ
	goto di
dj:
	e7 = 0
	m.StepsLeft = b - 1
	Fn3887(m, cM, 16890466, e7)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		goto dn
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	k7 = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = k7
	goto a9
ba:
	cU = 0
	k9 = m.G1
	if k9 == 2 {
		goto do
	}
	fb = cU
	fc = cU
dp:
	lg = m.G1
	if lg == 2 {
		goto dq
	}
	fd = cU
dr:
	ln = m.G1
	if ln == 0 {
		goto ds
	}
	cV = fb
	cW = fc
dt:
	lr = m.G1
	fe = 0
	if base.B2i32(lr == fe)|base.B2i32(fd == fe) != 0 {
		goto du
	}
dv:
	lt = m.G1
	if lt == 0 {
		goto dw
	}
dx:
	lD = m.G1
	if lD == 1 {
		l = bR
		n = c
		o = g
		p = bQ
		q = cN
		r = cO
		s = cP
		t = e
		u = cQ
		v = cR
		w = f
		x = cS
		y = cT
		z = 18
		goto a
	}
	goto bb
do:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 8
	ld = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(fa)))
	lf = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	fb = lf
	fc = le
	goto dp
dy:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cW
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = cV
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 8
	goto dx
dq:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	fd = lm
	goto dr
ds:
	lo = m.G0
	bS = lo - 16
	m.G0 = bS
	lp = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	lq = Fn5948(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bS))) = lq
	cV = lp
	cW = bS
	goto dt
du:
	m.StepsLeft = b - 1
	Fn3887(m, cV, 16973271, cW)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto dy
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	lG = *(*int32)(unsafe.Add(a, _consts[11]))
	bT = lG
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3887(m, bT, 16949752, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		l = bT
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c3
		t = c4
		u = c5
		v = c6
		w = c7
		x = c8
		y = c9
		z = 19
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	dc = 0
	lL = m.G1
	if lL == 2 {
		goto dz
	}
	fu = dc
	fv = dc
dA:
	lS = m.G1
	if lS == 2 {
		goto dB
	}
	fw = dc
dC:
	lZ = m.G1
	if lZ == 0 {
		goto dD
	}
	dd = fu
	de = fv
dE:
	l6 = m.G1
	fx = 0
	if base.B2i32(l6 == fx)|base.B2i32(fw == fx) != 0 {
		goto dF
	}
dG:
	l8 = m.G1
	if l8 == 0 {
		goto dH
	}
dI:
	mi = m.G1
	if mi == 1 {
		l = fh
		n = fi
		o = da
		p = db
		q = fj
		r = fk
		s = fm
		t = fn
		u = fo
		v = fp
		w = fq
		x = fr
		y = fs
		z = 20
		goto a
	}
	goto bl
dz:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 8
	lP = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(ft)))
	lR = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = lR
	fv = lQ
	goto dA
dJ:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = 0
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = de
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = dd
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	goto dI
dB:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	fw = lY
	goto dC
dD:
	l3 = m.G0
	bU = l3 - 16
	m.G0 = bU
	l4 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	l5 = Fn5948(m, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bU))) = l5
	dd = l4
	de = bU
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn3887(m, dd, 16973271, de)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		goto dJ
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, hA, hB, hC, hD, hE, R, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, bm, cn, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, hR int32
	var hS, hT, hU, hV, hW, hX, eY, hY, hZ, eZ, bn, co, h0, e0, e1, e2 int32
	var d, j, e, e3, e4, S, h, T, i, c, U, f, g, h1, h2, P int32
	var Q, h3, e5, e6, e7, e8, h4, O, ap, bo, ac, cp, h5, e9, h6, bp int32
	var aa, h7, fa, h8, fb, h9, aq, cq, ia, fc, ib, ic, ar, id, fd, cr int32
	var cs, as, fe, at, ie, ig, bq, ih, ii, ff, ij, br, ik, il, ct, cu int32
	var cv, fg, fh, im, fi, cw, in, io, fj, fk, fl, cx, ab, ad, ip, fm int32
	var aS, au, iq, fn, ir, is, it, aT, iu, iv, fo, iw, fp, cy, aU, aV int32
	var aW, av, ix, fq, fr, bs, cz, iy, iz, iA, aX, iB, iC, ae, fs, ft int32
	var cA, cB, cC, iD, fu, iE, fv, iF, bt, cD, iG, fw, fx, aY, fy, fz int32
	var cE, iH, fA, iI, iJ, aZ, bu, aw, iK, fB, iL, fC, fD, iM, iN, iO int32
	var iP, iQ, iR, cF, iS, iT, iU, cG, ax, cH, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, fE, fF, i3, i4, fG, i5, i6, i7, i8, i9, ja, jb, cI, jc int32
	var jd, je, jf, fH, cJ, cK, jg, cL, fI, fJ, fK, fL, cM, bv, bw, cN int32
	var ay, jh, ji, jj, ag, jk, jl, a0, jm, fM, fN, a1, a2, fO, jn, jo int32
	var jp, bx, jq, jr, js, cO, jt, fP, by, fQ, ah, fR, fS, fT, cP, fU int32
	var ju, fV, jv, cQ, bz, jw, cR, cS, fW, fX, fY, az, fZ, aA, f0, ai int32
	var aj, aB, jx, jy, a3, jz, jA, bA, jB, jC, jD, a4, jE, f1, cT, bB int32
	var f2, f3, f4, f5, f6, f7, cU, cV, cW, cX, jF, jG, ak, f8, f9, ga int32
	var cY, cZ, gb, jH, gc, jI, c0, bC, jJ, c1, c2, gd, ge, gf, aC, gg int32
	var aD, gh, al, am, aE, jK, jL, a5, jM, jN, bD, jO, jP, jQ, a6, jR int32
	var gi, c3, bE, gj, gk, gl, gm, gn, gp, c4, c5, c6, c7, jS, jT, c8 int32
	var c9, da, db, dc, dd, de, jU, jV, df, dg, dh, di, dj, dk, dl, jW int32
	var jX, aF, af, a7, gq, dm, dn, a8, do, a9, aG, ba, aH, bb, jY, jZ int32
	var gr, j0, gs, gt, gu, gv, gw, bc, gx, dp, j1, dq, bF, gy, j2, j3 int32
	var bG, bH, dr, bI, j4, j5, j6, aI, j7, gz, gA, j8, bd, bJ, be, gB int32
	var gC, bK, bf, bL, bM, an, bN, bO, bP, j9, ds, ka, gD, gE, gF, bQ int32
	var dt, bR, kb, kc, kd, aJ, ke, gG, gH, kf, bg, bS, bh, gI, gJ, bT int32
	var bi, bU, bV, ao, bW, bX, bY, kg, du, kh, gK, gL, gM, bZ, dv, b0 int32
	var ki, kj, kk, aK, kl, gN, gO, km, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, kn, ko, V, b1, dJ, gP, gQ, gR, gS, b2, b3 int32
	var aL, b4, b5, b6, kp, gT, b7, kq, kr, ks, b8, dK, kt, dL, gU, ku int32
	var gV, dM, dN, bj, gW, gX, dO, aM, b9, dP, dQ, dR, kv, dS, kw, kx int32
	var ky, kz, kA, kB, kC, dT, kD, kE, kF, kG, dU, kH, kI, gY, gZ, kJ int32
	var kK, g0, g1, kL, g2, g3, kM, kN, kO, kP, kQ, kR, kS, g4, kT, kU int32
	var kV, kW, kX, kY, kZ, g5, k0, k1, aN, dV, k2, g6, k3, k4, k5, k6 int32
	var k7, k8, k9, la, g7, lb, lc, ld, le, lf, lg, lh, li, g8, lj, lk int32
	var ll, lm, ln, lo, lp, g9, lq, lr, ls, lt, lu, lv, lw, ha, lx, ly int32
	var aO, dW, lz, hb, lA, lB, lC, lD, lE, lF, lG, lH, hc, lI, lJ, lK int32
	var lL, lM, hd, lN, lO, he, lP, lQ, lR, lS, lT, lU, lV, ca, cb, cc int32
	var cd, ce, cf, bk, bl, cg, ch, ci, cj, ck, lW, hf, lX, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, lY, hg, lZ, l3, l4, l5 int32
	var l6, l7, l8, hh, l9, ma, mb, mc, md, me, mf, hi, mg, mh, aP, ea int32
	var mi, hj, mj, mk, ml, mm, mn, mo, mp, mq, hk, mr, ms, mt, mu, mv int32
	var mw, mx, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, my int32
	var hl, mz, mA, mB, mC, mD, mE, mF, hm, mG, mH, mI, mJ, mK, mL, mM int32
	var hn, mN, mO, aQ, eo, mP, ho, mQ, mR, mS, mT, mU, mV, mW, mX, hp int32
	var mY, mZ, m0, m1, m2, m3, m4, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, m5, hq, m6, m7, m8, m9, na, nb, nc, hr, nd, ne int32
	var nf, ng, nh, ni, nj, hs, nk, nl, aR, eC, nm, ht, nn, no, np, nq int32
	var nr, ns, nt, nu, hu, nv, nw, nx, ny, nz, nA, nB, eD, cl, eE, cm int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, nC, hv, nD, nE, hw, hx, q int32
	var r, k, s, t, u, v, w, l, x, y, z, n, nF, hy, o, p int32
	var nG, hz, X, Y, nH, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, nI, nJ, nK, nL, nM, nN, W, nO, nP, nQ int32
	_, _, _, _, _ = k3, lA, mj, mQ, nn
	Z = 0
	hA = m.G1
	if hA == 2 {
		goto l
	}
	bm = l0
	cn = l1
	eO = l2
	eP = Z
	eQ = Z
	eR = Z
	eS = Z
	eT = Z
	eU = Z
	eV = Z
	eW = Z
	eX = Z
m:
	hR = m.G1
	if hR == 2 {
		goto n
	}
	eY = Z
o:
	hY = m.G1
	if hY == 0 {
		goto p
	}
	bn = eP
	co = eU
q:
	h0 = m.G1
	if h0 == 0 {
		goto r
	}
	e0 = eS
	e1 = eW
	e2 = eX
s:
	d = bm
	j = cn
	e = eO
	e3 = bn
	e4 = eQ
	S = eR
	h = e0
	T = eT
	i = eY
	c = co
	U = eV
	f = e1
	g = e2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto u
	}
	P = e3
	Q = e4
v:
	h3 = m.G1
	if h3 == 0 {
		goto w
	}
	O = P
	ap = Q
	bo = S
	ac = T
	cp = U
x:
	h5 = m.G1
	if h5 == 0 {
		goto y
	}
	bp = bo
	aa = cp
z:
	h7 = m.G1
	if h7 == 0 {
		goto A
	}
	aq = j
	cq = bp
B:
	ia = m.G1
	fc = 0
	if base.B2i32(ia == fc)|base.B2i32(i == fc) != 0 {
		goto C
	}
	ar = cq
D:
	id = m.G1
	if id == 0 {
		goto E
	}
	cr = aq
	cs = ap
	as = ar
e:
	fe = cr
	at = cs
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	if ie == 0 {
		goto G
	}
	bq = fe
H:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	br = bq
J:
	ik = m.G1
	if ik == 0 {
		goto K
	}
	cv = br
	fg = at
L:
	fh = 0
	im = m.G1
	if im == fh {
		cx = cv
		ab = as
		ad = fh
		goto f
	}
	fi = cv
	cw = fg
M:
	in = m.G1
	if in != 0 {
		goto N
	}
	io = *(*int32)(unsafe.Add(a, uint32(f)))
	fj = base.B2i32(uint32(io) <= 3)
	if fj == 0 {
		q = d
		r = e
		k = O
		s = cw
		t = as
		u = h
		v = ac
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	fk = fj
	fl = 1
O:
	cx = fk
	ab = as
	ad = fl
f:
	ip = m.G1
	if ip == 0 {
		goto P
	}
	aS = cx
	au = ac
Q:
	iq = m.G1
	if au != 0 {
		goto R
	}
	fn = 1
S:
	if fn != 0 {
		goto T
	}
	fo = aS
U:
	iw = m.G1
	if iw == 0 {
		goto V
	}
	cy = fo
	aU = ad
	aV = ab
	aW = au
	av = aa
W:
	ix = m.G1
	if ix == 0 {
		goto X
	}
	bs = cy
	cz = O
Y:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	aX = cz
aa:
	iB = m.G1
	if iB == 0 {
		goto ab
	}
	ae = bs
	fs = aX
	ft = aU
	cA = aV
	cB = aW
	cC = av
ac:
	iD = m.G1
	if iD == 0 {
		goto ad
	}
	bt = fs
	cD = ft
ae:
	iG = m.G1
	if bt != 0 {
		goto af
	}
	fw = 1
ag:
	if fw != 0 {
		goto ah
	}
	cM = bt
	bv = cD
	bw = cA
	cN = cB
	ay = cC
ai:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	ag = cN
ak:
	jk = m.G1
	if jk == 0 {
		goto al
	}
	fM = cM
	fN = bv
am:
	a1 = fM
	a2 = fN
	fO = bw
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn == 0 {
		goto ao
	}
	bx = fO
ap:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
	cO = bx
ar:
	jt = m.G1
	if jt == 0 {
		goto as
	}
	ah = ae
	fR = a1
	fS = a2
	fT = cO
	cP = ag
	fU = ay
at:
	ju = m.G1
	if ju == 0 {
		goto au
	}
	fX = fR
	fY = fS
	az = fT
	fZ = cP
	aA = fU
av:
	f0 = fX
	ai = fY
	aj = h
	aB = fZ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto ax
	}
	bA = f0
ay:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(i == 7) != 0 {
		goto az
	}
	a4 = bA
aA:
	jE = m.G1
	if jE == 0 {
		goto aB
	}
	f4 = a4
	f5 = ai
	f6 = aj
	f7 = aB
aC:
	cU = f4
	cV = f5
	cW = f6
	cX = f7
aD:
	jF = m.G1
	if jF == 0 {
		goto aE
	}
	ak = ah
	f8 = cU
	f9 = cV
	ga = az
	cY = cW
	cZ = cX
	gb = aA
aF:
	jH = m.G1
	if jH == 0 {
		goto aG
	}
	ge = f8
	gf = f9
	aC = ga
	gg = cZ
	aD = gb
aH:
	gh = ge
	al = gf
	am = cY
	aE = gg
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = m.G1
	if jK == 0 {
		goto aJ
	}
	bD = gh
aK:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(i == 8) != 0 {
		goto aL
	}
	a6 = bD
aM:
	jR = m.G1
	if jR == 0 {
		goto aN
	}
	gl = a6
	gm = al
	gn = am
	gp = aE
aO:
	c4 = gl
	c5 = gm
	c6 = gn
	c7 = gp
aP:
	jS = m.G1
	if jS == 0 {
		goto aQ
	}
	c8 = ak
	c9 = c4
	da = c5
	db = aC
	dc = c6
	dd = c7
	de = aD
aR:
	jU = m.G1
	if jU == 0 {
		goto aS
	}
	df = c8
	dg = c9
	dh = da
	di = db
	dj = dc
	dk = dd
	dl = de
aT:
	jW = m.G1
	if jW == 0 {
		goto aU
	}
	aF = d
	af = df
	a7 = e
	gq = dg
	dm = dh
	dn = di
	a8 = dj
	do = dk
	a9 = i
	aG = c
	ba = dl
	aH = f
	bb = g
aV:
	jY = m.G1
	if jY == 0 {
		goto aW
	}
	gt = gq
	gu = dm
	gv = do
aX:
	gw = gt
	bc = gu
	gx = dn
	dp = gv
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = m.G1
	if j1 == 0 {
		goto aZ
	}
	bG = gw
	bH = bc
	dr = gx
	bI = dp
a0:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(a9 == 9) != 0 {
		goto a1
	}
	aI = bG
a2:
	j7 = m.G1
	if j7 == 0 {
		goto a3
	}
	gA = dr
a4:
	j8 = m.G1
	if j8 == 0 {
		X = aI
		Y = aG
		goto d
	}
	bd = aF
	bJ = af
	be = a7
	gB = aI
	gC = bH
	bK = gA
	bf = a8
	bL = bI
	bM = a9
	an = aG
	bN = ba
	bO = aH
	bP = bb
a5:
	j9 = m.G1
	if j9 == 0 {
		goto a6
	}
	bQ = bJ
	dt = gB
	bR = gC
a7:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(bM == 10) != 0 {
		goto a8
	}
	aJ = bR
a9:
	ke = m.G1
	if ke == 0 {
		goto ba
	}
	bg = bd
	bS = bQ
	bh = be
	gI = dt
	gJ = aJ
	bT = bK
	bi = bf
	bU = bL
	bV = bM
	ao = an
	bW = bN
	bX = bO
	bY = bP
bb:
	kg = m.G1
	if kg == 0 {
		goto bc
	}
	bZ = bS
	dv = gI
	b0 = gJ
bd:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(bV == 11) != 0 {
		goto be
	}
	aK = b0
bf:
	kl = m.G1
	if kl == 0 {
		goto bg
	}
	dw = bg
	dx = bZ
	dy = bh
	dz = dv
	dA = aK
	dB = bT
	dC = bi
	dD = bU
	dE = bV
	dF = ao
	dG = bW
	dH = bX
	dI = bY
bh:
	kn = m.G1
	if kn == 0 {
		goto bi
	}
	V = dw
	b1 = dx
	dJ = dy
	gP = dz
	gQ = dA
	gR = dB
	gS = dC
	b2 = dD
	b3 = dE
	aL = dF
	b4 = dG
	b5 = dH
	b6 = dI
bj:
	kp = m.G1
	if kp == 0 {
		goto bk
	}
	dO = b1
	aM = dJ
	b9 = gP
	dP = gQ
	dQ = gR
	dR = gS
bl:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(b3 == 12) != 0 {
		goto bm
	}
bn:
	lV = m.G1
	if lV == 0 {
		o = b9
		p = aL
		goto a
	}
	ca = V
	cb = dO
	cc = aM
	cd = b9
	ce = dP
	cf = dQ
	bk = dR
	bl = b2
	cg = b3
	ch = aL
	ci = b4
	cj = b5
	ck = b6
g:
	lW = m.G1
	if lW == 0 {
		goto bo
	}
	dX = ca
	dY = cb
	dZ = cc
	d0 = cd
	d1 = ce
	d2 = cf
	d3 = bk
	d4 = bl
	d5 = cg
	d6 = ch
	d7 = ci
	d8 = cj
	d9 = ck
bp:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(d5 == 13) != 0 {
		goto bq
	}
br:
	mx = m.G1
	if mx == 0 {
		goto bs
	}
	eb = dX
	ec = dY
	ed = dZ
	ee = d0
	ef = d1
	eg = d2
	eh = d3
	ei = d4
	ej = d5
	ek = d6
	el = d7
	em = d8
	en = d9
bt:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(ej == 14) != 0 {
		goto bu
	}
bv:
	m4 = m.G1
	if m4 == 0 {
		goto bw
	}
	ep = eb
	eq = ec
	er = ed
	es = ee
	et = ef
	eu = eg
	ev = eh
	ew = ei
	ex = ej
	ey = ek
	ez = el
	eA = em
	eB = en
bx:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(ex == 15) != 0 {
		goto by
	}
bz:
	nB = m.G1
	if nB == 0 {
		goto bA
	}
	eD = ep
	cl = eq
	eE = er
	cm = es
	eF = et
	eG = eu
	eH = ev
	eI = ew
	eJ = ex
	eK = ey
	eL = ez
	eM = eA
	eN = eB
h:
	nC = m.G1
	if nC != 0 {
		goto bB
	}
	hv = cm << 2
	nD = *(*int32)(unsafe.Add(a, uint32(cl+20)))
	nE = *(*int32)(unsafe.Add(a, uint32(hv+nD-4)))
	hw = hv
	hx = nE
bC:
	q = eD
	r = eE
	k = hw
	s = eF
	t = eG
	u = eH
	v = eI
	w = eJ
	l = eK
	x = eL
	y = eM
	z = eN
	n = hx
b:
	nF = m.G1
	if n != 0 {
		goto bD
	}
	hy = 1
bE:
	if hy == 0 {
		d = q
		j = n
		e = r
		e3 = k
		e4 = s
		S = t
		h = u
		T = v
		i = w
		c = l
		U = x
		f = y
		g = z
		goto t
	}
	o = k
	p = l
a:
	nG = m.G1
	if nG != 0 {
		goto bF
	}
	hz = 0
bG:
	X = hz
	Y = p
d:
	nH = m.G1
	if nH == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 48
	hE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(R)))
	hG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hM = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hN = *(*int32)(unsafe.Add(a, uint32(R)+36))
	hO = *(*int32)(unsafe.Add(a, uint32(R)+40))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+44))
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bm = hF
	cn = hQ
	eO = hG
	eP = hH
	eQ = hI
	eR = hJ
	eS = hK
	eT = hL
	eU = hM
	eV = hN
	eW = hO
	eX = hP
	goto m
c:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = N
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = L
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 48
	m.StepsLeft = b
	return 0
n:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	eY = hX
	goto o
p:
	hZ = m.G0
	eZ = hZ - 16
	m.G0 = eZ
	bn = base.B2i32(cn == 0)
	co = eZ
	goto q
r:
	if bn != 0 {
		o = bn
		p = co
		goto a
	}
	e0 = 0
	e1 = bm + 472
	e2 = bm + 16
	goto s
u:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	P = 0
	Q = h2 - 11
	goto v
w:
	switch Q {
	case 0:
	default:
		X = P
		Y = c
		goto d
	case 6, 91, 96, 114, 121, 122:
		goto bI
	case 13:
		ak = j
		f8 = P
		f9 = Q
		ga = S
		cY = h
		cZ = T
		gb = U
		goto aF
	case 14:
		ah = j
		fR = P
		fS = Q
		fT = S
		cP = T
		fU = U
		goto at
	case 36:
		dw = d
		dx = j
		dy = e
		dz = P
		dA = Q
		dB = S
		dC = h
		dD = T
		dE = i
		dF = c
		dG = U
		dH = f
		dI = g
		goto bh
	case 39:
		c8 = j
		c9 = P
		da = Q
		db = S
		dc = h
		dd = T
		de = U
		goto aR
	case 57:
		bd = d
		bJ = j
		be = e
		gB = P
		gC = Q
		bK = S
		bf = h
		bL = T
		bM = i
		an = c
		bN = U
		bO = f
		bP = g
		goto a5
	case 88:
		V = d
		b1 = j
		dJ = e
		gP = P
		gQ = Q
		gR = S
		gS = h
		b2 = T
		b3 = i
		aL = c
		b4 = U
		b5 = f
		b6 = g
		goto bj
	case 106:
		df = j
		dg = P
		dh = Q
		di = S
		dj = h
		dk = T
		dl = U
		goto aT
	case 118:
		ae = j
		fs = P
		ft = Q
		cA = S
		cB = T
		cC = U
		goto ac
	case 130:
		aF = d
		af = j
		a7 = e
		gq = P
		dm = Q
		dn = S
		a8 = h
		do = T
		a9 = i
		aG = c
		ba = U
		aH = f
		bb = g
		goto aV
	case 136:
		bg = d
		bS = j
		bh = e
		gI = P
		gJ = Q
		bT = S
		bi = h
		bU = T
		bV = i
		ao = c
		bW = U
		bX = f
		bY = g
		goto bb
	}
	e6 = j + 28
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = j + 36
	h4 = *(*int32)(unsafe.Add(a, uint32(e8)))
	O = h4
	ap = e7
	bo = base.B2i32(e7 == 0)
	ac = e6
	cp = e8
	goto x
bI:
	if h != 0 {
		goto bJ
	}
	e5 = j
bK:
	X = e5
	Y = c
	goto d
bJ:
	e5 = h
	goto bK
y:
	if bo != 0 {
		cy = j
		aU = ap
		aV = bo
		aW = ac
		av = cp
		goto W
	}
	e9 = j + 32
	h6 = *(*int32)(unsafe.Add(a, uint32(e9)))
	bp = base.B2i32(h6 == 0)
	aa = e9
	goto z
A:
	if bp == 0 {
		goto bL
	}
	fb = bp
bM:
	h9 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aq = h9
	cq = fb
	goto B
bL:
	fa = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 3 < uint32(h8) {
		cr = j
		cs = ap
		as = fa
		goto e
	}
	fb = fa
	goto bM
C:
	m.StepsLeft = b - 1
	ib = Fn9349(m, d, aq, e)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		A = d
		B = aq
		C = e
		D = O
		E = ap
		F = cq
		G = h
		H = ac
		I = c
		J = aa
		K = f
		L = g
		N = 0
		goto c
	}
	ar = ib
	goto D
E:
	if ar == 0 {
		q = d
		r = e
		k = O
		s = ap
		t = ar
		u = h
		v = ac
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fd != 0 {
		cr = aq
		cs = fd
		as = ar
		goto e
	}
	cx = aq
	ab = ar
	ad = 0
	goto f
G:
	ig = *(*int32)(unsafe.Add(a, uint32(at+52)))
	bq = ig
	goto H
I:
	m.StepsLeft = b - 1
	ii = Fn9349(m, d, bq, e)
	a = m.M
	b = m.StepsLeft
	ff = 1
	ij = m.G1
	if ij == ff {
		A = d
		B = bq
		C = e
		D = O
		E = at
		F = as
		G = h
		H = ac
		I = c
		J = aa
		K = f
		L = g
		N = ff
		goto c
	}
	br = ii
	goto J
K:
	il = base.B2i32(br == 0)
	if br == 0 {
		fi = il
		cw = at
		goto M
	}
	ct = at + 56
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu != 0 {
		fe = ct
		at = cu
		goto F
	}
	cv = ct
	fg = cu
	goto L
N:
	fk = fi
	fl = cw
	goto O
P:
	fm = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = fm
	au = base.B2i32(fm == 0)
	goto Q
R:
	fn = iq
	goto S
T:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(i == 2) != 0 {
		goto bN
	}
	aT = aS
bO:
	iu = m.G1
	if iu == 0 {
		goto bP
	}
	fo = aT
	goto U
bN:
	m.StepsLeft = b - 1
	is = Fn9349(m, d, aS, e)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		A = d
		B = aS
		C = e
		D = O
		E = ad
		F = ab
		G = h
		H = au
		I = c
		J = aa
		K = f
		L = g
		N = 2
		goto c
	}
	aT = is
	goto bO
bP:
	if aT == 0 {
		q = d
		r = e
		k = O
		s = ad
		t = ab
		u = h
		v = au
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d+472)))
	if ad|base.B2i32(3 < uint32(iv)) != 0 {
		goto bQ
	}
	if h != 0 {
		X = h
		Y = c
		goto d
	}
	if ab != 0 {
		X = ab
		Y = c
		goto d
	}
	X = aT
	Y = c
	goto d
bQ:
	X = aT
	Y = c
	goto d
V:
	if ad|base.B2i32(ab == 0) != 0 {
		q = d
		r = e
		k = O
		s = ad
		t = ab
		u = h
		v = au
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	if h != 0 {
		goto bR
	}
	fp = ab
bS:
	X = fp
	Y = c
	goto d
bR:
	fp = h
	goto bS
X:
	fq = *(*int32)(unsafe.Add(a, uint32(cy+24)))
	fr = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = e
		k = fr
		s = aU
		t = aV
		u = h
		v = aW
		w = i
		l = c
		x = av
		y = f
		z = g
		n = fq
		goto b
	}
	bs = fq
	cz = fr
	goto Y
Z:
	m.StepsLeft = b - 1
	iz = Fn9349(m, d, bs, e)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		A = d
		B = bs
		C = e
		D = cz
		E = aU
		F = aV
		G = h
		H = aW
		I = c
		J = av
		K = f
		L = g
		N = 3
		goto c
	}
	aX = iz
	goto aa
ab:
	if aX != 0 {
		X = aX
		Y = c
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(av)))
	q = d
	r = e
	k = aX
	s = aU
	t = aV
	u = h
	v = aW
	w = i
	l = c
	x = av
	y = f
	z = g
	n = iC
	goto b
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	iE = base.B2i32(uint32(fu) < 2)
	if uint32(fu) < 2 {
		o = iE
		p = c
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(fv))))
	bt = base.B2i32(iF != 129)
	cD = fv
	goto ae
af:
	fw = iG
	goto ag
ah:
	fx = bt
	aY = cD
	fy = cA
	fz = cB
	cE = cC
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto bU
	}
	aZ = fx
	bu = fy
	aw = fz
bV:
	iK = m.G1
	if iK|bu == 0 {
		goto bW
	}
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 4) != 0 {
		goto bX
	}
bY:
	fH = aZ
	cJ = bu
	cK = cE
bZ:
	jg = m.G1
	if jg == 0 {
		goto b0
	}
	fK = fH
	fL = aY
b1:
	cM = fK
	bv = fL
	bw = cJ
	cN = aw
	ay = cK
	goto ai
bU:
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	aZ = iJ
	bu = base.B2i32(uint32(iI) <= uint32(fA))
	aw = fA
	goto bV
bW:
	fB = aw << 2
	iL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fC = fB + iL
	*(*int32)(unsafe.Add(a, uint32(fC))) = aZ
	fD = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	fH = fD
	cJ = fC
	cK = fB
	goto bZ
bX:
	iN = m.G1
	if iN == 2 {
		goto b2
	}
	cG = g
	ax = c
	cH = aZ
b3:
	iV = m.G1
	iW = m.G1
	if iW == 2 {
		goto b4
	}
	fE = 0
b5:
	if base.B2i32(iV == 0)|base.B2i32(fE == 0) != 0 {
		goto b6
	}
b7:
	i4 = m.G1
	if i4 == 0 {
		goto b8
	}
i:
	jf = m.G1
	if jf == 1 {
		A = d
		B = ae
		C = e
		D = aZ
		E = aY
		F = bu
		G = h
		H = aw
		I = c
		J = cE
		K = f
		L = g
		N = 4
		goto c
	}
	goto bY
b2:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 12
	iR = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(cF)))
	iT = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	cG = iS
	ax = iT
	cH = iU
	goto b3
b9:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cH
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 12
	goto i
b4:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	fE = i2
	goto b5
b6:
	fF = 1
	m.StepsLeft = b - 1
	Fn9139(m, cG, ax, fF)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == fF {
		goto b9
	}
	goto b7
b8:
	fG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fG + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	*(*int32)(unsafe.Add(a, uint32(i5+fG<<2))) = cH
	goto i
b0:
	cL = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	fJ = base.B2i32(fI == 129)
	if fI == 129 {
		fx = fJ
		aY = cL
		fy = cJ
		fz = aw
		cE = cK
		goto bT
	}
	fK = fJ
	fL = cL
	goto b1
aj:
	m.StepsLeft = b - 1
	ji = Fn9349(m, d, bv, e)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		A = d
		B = ae
		C = e
		D = cM
		E = bv
		F = bw
		G = h
		H = cN
		I = c
		J = ay
		K = f
		L = g
		N = 5
		goto c
	}
	ag = ji
	goto ak
al:
	jl = base.B2i32(ag == 0)
	if ag == 0 {
		o = jl
		p = c
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	jm = base.B2i32(a0 == 0)
	if a0 == 0 {
		ca = d
		cb = ae
		cc = e
		cd = a0
		ce = jm
		cf = bw
		bk = h
		bl = ag
		cg = i
		ch = c
		ci = ay
		cj = f
		ck = g
		goto g
	}
	fM = a0
	fN = a0<<2 - 4
	goto am
ao:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+a2)))
	bx = jp
	goto ap
aq:
	m.StepsLeft = b - 1
	jr = Fn9349(m, d, bx, e)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		A = d
		B = ae
		C = e
		D = a1
		E = a2
		F = bx
		G = h
		H = ag
		I = c
		J = ay
		K = f
		L = g
		N = 6
		goto c
	}
	cO = jr
	goto ar
as:
	if cO == 0 {
		o = a1
		p = c
		goto a
	}
	fP = a2 - 4
	by = a1 - 1
	fQ = base.B2i32(by == 0)
	if by == 0 {
		ca = d
		cb = ae
		cc = e
		cd = by
		ce = fP
		cf = fQ
		bk = h
		bl = ag
		cg = i
		ch = c
		ci = ay
		cj = f
		ck = g
		goto g
	}
	a1 = by
	a2 = fP
	fO = fQ
	goto an
au:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	jv = base.B2i32(uint32(fV) < 4)
	if uint32(fV) < 4 {
		o = jv
		p = c
		goto a
	}
	cQ = ah + 28
	bz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jw = base.B2i32(bz == 0)
	if bz == 0 {
		o = jw
		p = c
		goto a
	}
	cR = ah + 20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 0 {
		q = d
		r = e
		k = cS
		s = bz
		t = cQ
		u = h
		v = cP
		w = i
		l = c
		x = cR
		y = f
		z = g
		n = bz
		goto b
	}
	fW = 0
	fX = cS
	fY = fW
	az = cQ
	fZ = fW
	aA = cR
	goto av
ax:
	jy = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai+jy)))
	if a3 == 0 {
		cU = a3
		cV = ai
		cW = aj
		cX = aB
		goto aD
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if jz != 149 {
		dX = d
		dY = ah
		dZ = e
		d0 = a3
		d1 = ai
		d2 = az
		d3 = aj
		d4 = aB
		d5 = i
		d6 = c
		d7 = aA
		d8 = f
		d9 = g
		goto bp
	}
	jA = *(*int32)(unsafe.Add(a, uint32(a3+40)))
	bA = jA
	goto ay
az:
	m.StepsLeft = b - 1
	jC = Fn9349(m, d, bA, e)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		A = d
		B = ah
		C = e
		D = bA
		E = ai
		F = az
		G = aj
		H = aB
		I = c
		J = aA
		K = f
		L = g
		N = 7
		goto c
	}
	a4 = jC
	goto aA
aB:
	if a4 == 0 {
		o = a4
		p = c
		goto a
	}
	f1 = ai + 4
	if aj != 0 {
		goto ca
	}
	cT = a4
cb:
	bB = aB + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	f3 = base.B2i32(uint32(bB) < uint32(f2))
	if uint32(bB) < uint32(f2) {
		f0 = f3
		ai = f1
		aj = cT
		aB = bB
		goto aw
	}
	f4 = f3
	f5 = f1
	f6 = cT
	f7 = bB
	goto aC
ca:
	cT = aj
	goto cb
aE:
	jG = *(*int32)(unsafe.Add(a, uint32(az)))
	q = d
	r = e
	k = cU
	s = cV
	t = az
	u = cW
	v = cX
	w = i
	l = c
	x = aA
	y = f
	z = g
	n = jG
	goto b
aG:
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	jI = base.B2i32(uint32(gc) < 4)
	if uint32(gc) < 4 {
		o = jI
		p = c
		goto a
	}
	c0 = ak + 28
	bC = *(*int32)(unsafe.Add(a, uint32(c0)))
	jJ = base.B2i32(bC == 0)
	if bC == 0 {
		o = jJ
		p = c
		goto a
	}
	c1 = ak + 20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 == 0 {
		q = d
		r = e
		k = c2
		s = bC
		t = c0
		u = cY
		v = cZ
		w = i
		l = c
		x = c1
		y = f
		z = g
		n = bC
		goto b
	}
	gd = 0
	ge = c2
	gf = gd
	aC = c0
	gg = gd
	aD = c1
	goto aH
aJ:
	jL = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al+jL)))
	if a5 == 0 {
		c4 = a5
		c5 = al
		c6 = am
		c7 = aE
		goto aP
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if jM != 72 {
		eb = d
		ec = ak
		ed = e
		ee = a5
		ef = al
		eg = aC
		eh = am
		ei = aE
		ej = i
		ek = c
		el = aD
		em = f
		en = g
		goto bt
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	bD = jN
	goto aK
aL:
	m.StepsLeft = b - 1
	jP = Fn9349(m, d, bD, e)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		A = d
		B = ak
		C = e
		D = bD
		E = al
		F = aC
		G = am
		H = aE
		I = c
		J = aD
		K = f
		L = g
		N = 8
		goto c
	}
	a6 = jP
	goto aM
aN:
	if a6 == 0 {
		o = a6
		p = c
		goto a
	}
	gi = al + 4
	if am != 0 {
		goto cc
	}
	c3 = a6
cd:
	bE = aE + 1
	gj = *(*int32)(unsafe.Add(a, uint32(aD)))
	gk = base.B2i32(uint32(bE) < uint32(gj))
	if uint32(bE) < uint32(gj) {
		gh = gk
		al = gi
		am = c3
		aE = bE
		goto aI
	}
	gl = gk
	gm = gi
	gn = c3
	gp = bE
	goto aO
cc:
	c3 = am
	goto cd
aQ:
	jT = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = d
	r = e
	k = c4
	s = c5
	t = aC
	u = c6
	v = c7
	w = i
	l = c
	x = aD
	y = f
	z = g
	n = jT
	goto b
aS:
	jV = *(*int32)(unsafe.Add(a, uint32(c8+24)))
	q = d
	r = e
	k = c9
	s = da
	t = db
	u = dc
	v = dd
	w = i
	l = c
	x = de
	y = f
	z = g
	n = jV
	goto b
aU:
	jX = *(*int32)(unsafe.Add(a, uint32(df+16)))
	q = d
	r = e
	k = dg
	s = dh
	t = di
	u = dj
	v = dk
	w = i
	l = c
	x = dl
	y = f
	z = g
	n = jX
	goto b
aW:
	jZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	gr = base.B2i32(3 < uint32(jZ))
	if gr != 0 {
		gs = 0
		gt = gr
		gu = gs
		gv = gs
		goto aX
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	eD = aF
	cl = af
	eE = a7
	cm = j0
	eF = dm
	eG = dn
	eH = a8
	eI = do
	eJ = a9
	eK = aG
	eL = ba
	eM = aH
	eN = bb
	goto h
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bF = dp + 1
	gy = base.B2i32(uint32(dq) <= uint32(bF))
	if uint32(dq) <= uint32(bF) {
		eD = aF
		cl = af
		eE = a7
		cm = dq
		eF = bc
		eG = gy
		eH = a8
		eI = bF
		eJ = a9
		eK = aG
		eL = ba
		eM = aH
		eN = bb
		goto h
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(af+20)))
	j3 = *(*int32)(unsafe.Add(a, uint32(bc+j2)))
	bG = j3
	bH = bc + 4
	dr = gy
	bI = bF
	goto a0
a1:
	m.StepsLeft = b - 1
	j5 = Fn9349(m, aF, bG, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		A = aF
		B = af
		C = a7
		D = bG
		E = bH
		F = dr
		G = a8
		H = bI
		I = aG
		J = ba
		K = aH
		L = bb
		N = 9
		goto c
	}
	aI = j5
	goto a2
a3:
	gz = base.B2i32(aI == 0)
	if aI == 0 {
		gw = aI
		bc = bH
		gx = gz
		dp = bI
		goto aY
	}
	gA = gz
	goto a4
a6:
	ds = *(*int32)(unsafe.Add(a, uint32(bJ+36)))
	ka = base.B2i32(ds == 0)
	if ds == 0 {
		o = ka
		p = an
		goto a
	}
	gD = bJ + 40
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = base.B2i32(gE == 0)
	if gE == 0 {
		o = gF
		p = an
		goto a
	}
	bQ = gD
	dt = gF
	bR = ds
	goto a7
a8:
	m.StepsLeft = b - 1
	kc = Fn9349(m, bd, bR, be)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		A = bd
		B = bQ
		C = be
		D = dt
		E = bR
		F = bK
		G = bf
		H = bL
		I = an
		J = bN
		K = bO
		L = bP
		N = 10
		goto c
	}
	aJ = kc
	goto a9
ba:
	gG = base.B2i32(aJ == 0)
	if aJ == 0 {
		o = gG
		p = an
		goto a
	}
	if bf != 0 {
		goto ce
	}
	gH = aJ
cf:
	kf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	q = bd
	r = be
	k = gG
	s = aJ
	t = bK
	u = gH
	v = bL
	w = bM
	l = an
	x = bN
	y = bO
	z = bP
	n = kf
	goto b
ce:
	gH = bf
	goto cf
bc:
	du = *(*int32)(unsafe.Add(a, uint32(bS+36)))
	kh = base.B2i32(du == 0)
	if du == 0 {
		o = kh
		p = ao
		goto a
	}
	gK = bS + 40
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = base.B2i32(gL == 0)
	if gL == 0 {
		o = gM
		p = ao
		goto a
	}
	bZ = gK
	dv = gM
	b0 = du
	goto bd
be:
	m.StepsLeft = b - 1
	kj = Fn9349(m, bg, b0, bh)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		A = bg
		B = bZ
		C = bh
		D = dv
		E = b0
		F = bT
		G = bi
		H = bU
		I = ao
		J = bW
		K = bX
		L = bY
		N = 11
		goto c
	}
	aK = kj
	goto bf
bg:
	gN = base.B2i32(aK == 0)
	if aK == 0 {
		o = gN
		p = ao
		goto a
	}
	if bi != 0 {
		goto cg
	}
	gO = aK
ch:
	km = *(*int32)(unsafe.Add(a, uint32(bZ)))
	q = bg
	r = bh
	k = gN
	s = aK
	t = bT
	u = gO
	v = bU
	w = bV
	l = ao
	x = bW
	y = bX
	z = bY
	n = km
	goto b
cg:
	gO = bi
	goto ch
bi:
	ko = *(*int32)(unsafe.Add(a, uint32(dx+24)))
	q = dw
	r = dy
	k = dz
	s = dA
	t = dB
	u = dC
	v = dD
	w = dE
	l = dF
	x = dG
	y = dH
	z = dI
	n = ko
	goto b
bk:
	gT = 0
	if dJ == gT {
		X = gT
		Y = aL
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	kq = *(*int32)(unsafe.Add(a, uint32(V+308)))
	if uint32(b7) < uint32(kq) {
		goto ci
	}
	b8 = 0
cj:
	dK = *(*int32)(unsafe.Add(a, uint32(V+288)))
	kt = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	dL = base.B2i32(uint32(b8) < uint32(kt))
	if dL == 0 {
		goto ck
	}
	dM = dK
	dN = b8
	bj = -1
cl:
	gW = *(*int32)(unsafe.Add(a, uint32(b1+20)))
	gX = base.B2i32(bj != gW)
	if bj != gW {
		ep = V
		eq = gX
		er = b7
		es = dM
		et = dN
		eu = dL
		ev = bj
		ew = b2
		ex = b3
		ey = aL
		ez = b4
		eA = b5
		eB = b6
		goto bx
	}
	dO = gX
	aM = b7
	b9 = dM
	dP = dN
	dQ = dL
	dR = bj
	goto bl
ci:
	kr = *(*int32)(unsafe.Add(a, uint32(V+304)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+b7<<2)))
	b8 = ks
	goto cj
ck:
	gU = *(*int32)(unsafe.Add(a, uint32(dK+8)))
	ku = *(*int32)(unsafe.Add(a, uint32(V+292)))
	gV = *(*int32)(unsafe.Add(a, uint32(ku+b8*24+16)))
	dM = gU
	dN = gV
	bj = gU - gV
	goto cl
bm:
	dS = 0
	kw = m.G1
	if kw == 2 {
		goto cm
	}
	dT = dS
cn:
	kD = m.G1
	if kD != 0 {
		goto co
	}
	kE = *(*int32)(unsafe.Add(a, uint32(V+308)))
	if uint32(aM) < uint32(kE) {
		goto cp
	}
	dU = dS
cq:
	kH = *(*int32)(unsafe.Add(a, uint32(V+288)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+12)))
	gY = dU
	gZ = base.B2i32(uint32(dU) < uint32(kI))
cr:
	kJ = m.G1
	if gZ|kJ == 0 {
		goto cs
	}
	kL = m.G1
	g2 = 0
	if base.B2i32(kL == g2)|base.B2i32(dT == g2) != 0 {
		goto ct
	}
cu:
	lh = m.G1
	if lh == 0 {
		goto cv
	}
cw:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(dT == 1) != 0 {
		goto cx
	}
cy:
	lO = m.G1
	if lO == 0 {
		goto cz
	}
j:
	lU = m.G1
	if lU == 1 {
		A = V
		B = dO
		C = aM
		D = b9
		E = dP
		F = dQ
		G = dR
		H = b2
		I = aL
		J = b4
		K = b5
		L = b6
		N = 12
		goto c
	}
	goto bn
k:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = he
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	goto j
cm:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	dT = kC
	goto cn
co:
	gY = dS
	gZ = aM
	goto cr
cp:
	kF = *(*int32)(unsafe.Add(a, uint32(V+304)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF+aM<<2)))
	dU = kG
	goto cq
cs:
	kK = *(*int32)(unsafe.Add(a, uint32(V+292)))
	g0 = kK + gY*24
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+12)))
	if g1 == -1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(g0+12))) = g1 + 1
	goto j
ct:
	g3 = 0
	kM = m.G1
	if kM == 2 {
		goto cA
	}
	g4 = g3
cB:
	kT = m.G1
	if kT == 2 {
		goto cC
	}
	g5 = g3
cD:
	k0 = m.G1
	if k0 == 0 {
		goto cE
	}
	dV = g4
cF:
	k2 = m.G1
	g6 = 0
	if base.B2i32(k2 == g6)|base.B2i32(g5 == g6) != 0 {
		goto cG
	}
cH:
	k5 = m.G1
	if k5 == 0 {
		goto cI
	}
cJ:
	lg = m.G1
	if lg == 1 {
		he = 0
		goto k
	}
	goto cu
cA:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	g4 = kS
	goto cB
cK:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	g7 = 4
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + g7
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = dV
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + g7
	goto cJ
cC:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	g5 = kZ
	goto cD
cE:
	k1 = m.G0
	aN = k1 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 947
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 16796492
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16824902
	dV = aN
	goto cF
cG:
	m.StepsLeft = b - 1
	k3 = Fn9710(m, 18698112, 17008085, dV)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto cK
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	g8 = 0
	lj = m.G1
	if lj == 2 {
		goto cL
	}
	g9 = g8
cM:
	lq = m.G1
	if lq == 2 {
		goto cN
	}
	ha = g8
cO:
	lx = m.G1
	if lx == 0 {
		goto cP
	}
	dW = g9
cQ:
	lz = m.G1
	hb = 0
	if base.B2i32(lz == hb)|base.B2i32(ha == hb) != 0 {
		goto cR
	}
cS:
	lC = m.G1
	if lC == 0 {
		goto cT
	}
cU:
	hd = 1
	lN = m.G1
	if lN == hd {
		he = hd
		goto k
	}
	goto cy
cL:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	g9 = lp
	goto cM
cV:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = 0
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + hc
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = dW
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + hc
	goto cU
cN:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	ha = lw
	goto cO
cP:
	ly = m.G0
	aO = ly - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 959
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 16902024
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aO))) = 16956574
	dW = aO
	goto cQ
cR:
	m.StepsLeft = b - 1
	lA = Fn9710(m, 18698112, 17008085, dW)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		goto cV
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if bk != 0 {
		goto cW
	}
	hf = bl
cX:
	lX = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	q = ca
	r = cc
	k = cd
	s = ce
	t = cf
	u = hf
	v = bl
	w = cg
	l = ch
	x = ci
	y = cj
	z = ck
	n = lX
	goto b
cW:
	hf = bk
	goto cX
bq:
	hg = 0
	lZ = m.G1
	if lZ == 2 {
		goto cY
	}
	hh = hg
cZ:
	l9 = m.G1
	if l9 == 2 {
		goto c0
	}
	hi = hg
c1:
	mg = m.G1
	if mg == 0 {
		goto c2
	}
	ea = hh
c3:
	mi = m.G1
	hj = 0
	if base.B2i32(mi == hj)|base.B2i32(hi == hj) != 0 {
		goto c4
	}
c5:
	ml = m.G1
	if ml == 0 {
		goto c6
	}
c7:
	mw = m.G1
	if mw == 1 {
		A = dX
		B = dY
		C = dZ
		D = d0
		E = d1
		F = d2
		G = d3
		H = d4
		I = d6
		J = d7
		K = d8
		L = d9
		N = 13
		goto c
	}
	goto br
cY:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	hh = l8
	goto cZ
c8:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hk = 4
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + hk
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = ea
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + hk
	goto c7
c0:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	hi = mf
	goto c1
c2:
	mh = m.G0
	aP = mh - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 1176
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 16841851
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aP))) = 16969690
	ea = aP
	goto c3
c4:
	m.StepsLeft = b - 1
	mj = Fn9710(m, 18698112, 17008085, ea)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto c8
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	hl = 0
	mz = m.G1
	if mz == 2 {
		goto c9
	}
	hm = hl
da:
	mG = m.G1
	if mG == 2 {
		goto db
	}
	hn = hl
dc:
	mN = m.G1
	if mN == 0 {
		goto dd
	}
	eo = hm
de:
	mP = m.G1
	ho = 0
	if base.B2i32(mP == ho)|base.B2i32(hn == ho) != 0 {
		goto df
	}
dg:
	mS = m.G1
	if mS == 0 {
		goto dh
	}
di:
	m3 = m.G1
	if m3 == 1 {
		A = eb
		B = ec
		C = ed
		D = ee
		E = ef
		F = eg
		G = eh
		H = ei
		I = ek
		J = el
		K = em
		L = en
		N = 14
		goto c
	}
	goto bv
c9:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	hm = mF
	goto da
dj:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	hp = 4
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + hp
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = eo
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + hp
	goto di
db:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	hn = mM
	goto dc
dd:
	mO = m.G0
	aQ = mO - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 1198
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16841851
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16969632
	eo = aQ
	goto de
df:
	m.StepsLeft = b - 1
	mQ = Fn9710(m, 18698112, 17008085, eo)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto dj
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	hq = 0
	m6 = m.G1
	if m6 == 2 {
		goto dk
	}
	hr = hq
dl:
	nd = m.G1
	if nd == 2 {
		goto dm
	}
	hs = hq
dn:
	nk = m.G1
	if nk == 0 {
		goto do
	}
	eC = hr
dp:
	nm = m.G1
	ht = 0
	if base.B2i32(nm == ht)|base.B2i32(hs == ht) != 0 {
		goto dq
	}
dr:
	np = m.G1
	if np == 0 {
		goto ds
	}
dt:
	nA = m.G1
	if nA == 1 {
		A = ep
		B = eq
		C = er
		D = es
		E = et
		F = eu
		G = ev
		H = ew
		I = ey
		J = ez
		K = eA
		L = eB
		N = 15
		goto c
	}
	goto bz
dk:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	hr = nc
	goto dl
du:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = 0
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	hu = 4
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + hu
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = eC
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + hu
	goto dt
dm:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	hs = nj
	goto dn
do:
	nl = m.G0
	aR = nl - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 1281
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16841851
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16854793
	eC = aR
	goto dp
dq:
	m.StepsLeft = b - 1
	nn = Fn9710(m, 18698112, 17008085, eC)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto du
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hw = cm
	hx = cl
	goto bC
bD:
	hy = nF
	goto bE
bF:
	hz = o
	goto bG
bH:
	m.G0 = Y + 16
	m.StepsLeft = b
	return X
}
func Fn9723(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, d, h, i, j, w, k, l, n, o, p, e, q, r, s int32
	var t, x, u, f, v int32
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = c + 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	h = d & 255
	if h == 32 {
		c = b
		goto a
	}
	if 4294967290 < uint32(d-14) {
		c = b
		goto a
	}
	i = 1
	switch h - 43 {
	case 0:
		j = i
		goto b
	default:
	case 2:
		goto c
	}
	k = b - 1
	l = d
	n = i
d:
	o = 0
	p = l - 48
	if uint32(p) <= 9 {
		goto e
	}
	f = o
f:
	if n != 0 {
		goto g
	}
	v = f
h:
	m.StepsLeft = a
	return v
b:
	w = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	k = b
	l = w
	n = j
	goto d
c:
	j = 0
	goto b
e:
	e = k + 1
	q = p
	r = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 10
	t = r*s - q
	x = int32(*(*int8)(unsafe.Add(g, uint32(e))))
	u = x - 48
	if uint32(u) < uint32(s) {
		e = e + 1
		q = u
		r = t
		goto i
	}
	f = t
	goto f
g:
	v = 0 - f
	goto h
}
