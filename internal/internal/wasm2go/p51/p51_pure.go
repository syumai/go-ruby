package p51

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p41"
	"unsafe"
)

func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, e, h, f, l, n, c, o, i, g, p, q, r, j int32
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = (k - e) << (uint(d) % 32)
	if uint32(h) <= uint32(d) {
		f = d
	} else {
		f = h
	}
	if e != 0 {
		m.StepsLeft = b - 1
		l = Fn8130(m, e, f)
		a = m.M
		b = m.StepsLeft
		c = l
	} else {
		m.StepsLeft = b - 1
		n = Fn8127(m, f)
		a = m.M
		b = m.StepsLeft
		c = n
	}
	if c == 0 {
		m.StepsLeft = b
		return 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = o - i
	if g != 0 {
		base.MemoryFill(m, c+g, int32(0), g)
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + (p - i)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + (q-r)<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b
	return j
}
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
	hT = Fn6212(m, 16804811, 4)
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
	hX = Fn6899(m, J, bF, eQ, eQ)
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
	ix = Fn5801(m, dm, bX, dl, dn)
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
	Fn2269(m, cl, 16934528, fH)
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
	jt = Fn2735(m, cm, fJ, 32794, 1610612736, fJ, 16)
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
	Fn2745(m)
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
	jy = Fn2867(m, aY)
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
	j8 = Fn1558(m, co, -1, dM, fU, cp, 7)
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
	Fn2317(m, co)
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
	Fn2888(m, ks)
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
	kw = Fn6212(m, 16820936, 4)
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
	kA = Fn6218(m, dQ)
	a = m.M
	b = m.StepsLeft
	cq = kA
	goto aD
aE:
	m.StepsLeft = b - 1
	kC = Fn3049(m, X, cq, a6)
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
	kJ = Fn6212(m, 16884915, 3)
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
	kN = Fn6218(m, dS)
	a = m.M
	b = m.StepsLeft
	ct = kN
	goto aP
aQ:
	m.StepsLeft = b - 1
	kP = Fn3049(m, X, ct, 6)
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
	Fn2269(m, cH, 16934528, gj)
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
	lt = Fn2735(m, cI, gl, 32794, 1610612736, gl, 16)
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
	Fn2745(m)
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
	ly = Fn2867(m, bc)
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
	md = Fn1558(m, cK, -1, ec, gA, cL, 7)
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
	Fn2317(m, cK)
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
	Fn2888(m, mx)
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
	mB = Fn6212(m, 16826108, 3)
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
	mF = Fn6218(m, eg)
	a = m.M
	b = m.StepsLeft
	cM = mF
	goto bd
be:
	m.StepsLeft = b - 1
	mH = Fn3049(m, X, cM, bk)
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
	Fn2269(m, c1, 16934528, gY)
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
	nj = Fn2735(m, c2, g0, 32794, 1610612736, g0, 16)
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
	Fn2745(m)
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
	no = Fn2867(m, bo)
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
	nY = Fn1558(m, c4, -1, ez, hb, c5, 7)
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
	Fn2317(m, c4)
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
	Fn2888(m, oi)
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
	om = Fn6212(m, 16780987, 4)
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
	oq = Fn6218(m, eD)
	a = m.M
	b = m.StepsLeft
	c6 = oq
	goto bA
bB:
	m.StepsLeft = b - 1
	os = Fn3049(m, X, c6, bv)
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
	oz = Fn6212(m, 16822390, 5)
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
	oD = Fn6218(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = oD
	goto bM
bN:
	m.StepsLeft = b - 1
	oF = Fn3049(m, X, eG, q)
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
	fF = base.B2i32(a7 == 17178776)
	if a7 == 17178776 {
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
	Fn2295(m, aq, 17178776)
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
	jZ = Fn4175(m, ba)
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
	j4 = Fn4175(m, ar)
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
	kb = Fn2751(m, k, 8)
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
	kG = Fn4368(m, at, 5, 16845228, 3377)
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
	le = Fn4368(m, au, 5, 16845228, 3377)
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
	lO = Fn1843(m, aD)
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
	lR = Fn1850(m, d9)
	a = m.M
	b = m.StepsLeft
	ea = lR
	goto cH
cI:
	m.StepsLeft = b - 1
	lT = Fn5830(m, aD, ea, d4, 0, 2)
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
	mt = Fn1843(m, aE)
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
	mw = Fn1850(m, ej)
	a = m.M
	b = m.StepsLeft
	ek = mw
	goto cY
cZ:
	m.StepsLeft = b - 1
	my = Fn5830(m, aE, ek, ee, 0, 2)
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
	m7 = Fn4368(m, av, 5, 16845228, 3377)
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
	nc = Fn5888(m, cx, bi)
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
	Fn2269(m, cz, 16851166, 0)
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
	Fn2269(m, eq, 16820888, 0)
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
	nT = Fn4368(m, aw, 5, 16845228, 3377)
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
	nY = Fn5888(m, cG, bm)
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
	Fn2269(m, cI, 16851166, 0)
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
	Fn2269(m, ew, 16820888, 0)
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
	eB = Fn8127(m, 8)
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
	cR = Fn8127(m, 128)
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
	o0 = Fn8120(m, S)
	a = m.M
	b = m.StepsLeft
	eR = o0 + 1
	m.StepsLeft = b - 1
	ao = Fn8127(m, eR)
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
	o1 = Fn8120(m, L)
	a = m.M
	b = m.StepsLeft
	eS = o1 + 1
	m.StepsLeft = b - 1
	am = Fn8127(m, eS)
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
	cZ = Fn8130(m, W, ik)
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
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16848646
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16787615
	eX = aQ
	goto fq
fr:
	m.StepsLeft = b - 1
	pk = Fn8087(m, 18620688, 16972695, eX)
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
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16848646
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16936121
	e0 = aR
	goto fB
fC:
	m.StepsLeft = b - 1
	pR = Fn8087(m, 18620688, 16972695, e0)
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
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16848646
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16861282
	e6 = aS
	goto fM
fN:
	m.StepsLeft = b - 1
	qo = Fn8087(m, 18620688, 16972695, e6)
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
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 16848646
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(aT))) = 16781630
	fc = aT
	goto fX
fY:
	m.StepsLeft = b - 1
	qV = Fn8087(m, 18620688, 16972695, fc)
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
	Fn8128(m, aU)
	a = m.M
	b = m.StepsLeft
	iR = fd
	goto ep
f3:
	m.StepsLeft = b - 1
	Fn8128(m, aW)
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
	Fn8128(m, iQ)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn8128(m, iP)
	a = m.M
	b = m.StepsLeft
	goto gf
f7:
	m.StepsLeft = b - 1
	Fn8128(m, ap)
	a = m.M
	b = m.StepsLeft
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn8128(m, aV)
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
	Fn2296(m, aY, 16815982)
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
	Fn2272(m, aZ, 7)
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
	Fn2272(m, b2, 7)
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
	Fn2272(m, a0, 7)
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
	Fn2269(m, dK, 16919329, 0)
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
	Fn2269(m, dL, 16787204, 0)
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
	Fn2269(m, fv, 16809877, dM)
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
	iF = Fn1843(m, bZ)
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
	jk = Fn1843(m, b3)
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
	jA = Fn5379(m, b4, k, a0, J)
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
	j4 = Fn1839(m, dt)
	a = m.M
	b = m.StepsLeft
	du = j4
	dv = j3
	goto cu
cv:
	m.StepsLeft = b - 1
	j6 = Fn5826(m, dv, b9, ds, du)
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
	kP = Fn1843(m, ch)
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
	k5 = Fn5379(m, ba, aF, a9, l)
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
	lH = Fn1839(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = lH
	dU = lG
	goto c6
c7:
	m.StepsLeft = b - 1
	lJ = Fn5826(m, dU, cu, dR, dT)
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
	mh = Fn5379(m, d, H, G, ad)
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
	mM = Fn1839(m, d6)
	a = m.M
	b = m.StepsLeft
	d7 = mM
	d8 = mL
	goto ds
dt:
	m.StepsLeft = b - 1
	mO = Fn5826(m, d8, cI, d5, d7)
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
	nj = Fn5384(m, d, L, aa, o)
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
	nF = Fn5379(m, d, V, bG, o)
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
	n7 = Fn1839(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = n7
	eA = n6
	goto d1
d2:
	m.StepsLeft = b - 1
	n9 = Fn5826(m, eA, c1, ex, ez)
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
func Fn3530(m *base.Module, l0 int32, l1 int32) int32 {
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
	jE = *(*int32)(unsafe.Add(a, _consts[14]))
	be = jE
	goto cz
cA:
	if be != 0 {
		bg = be
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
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
	*(*int32)(unsafe.Add(a, _consts[14])) = cL
	cO = cL
	goto f
cI:
	jH = *(*int32)(unsafe.Add(a, uint32(eN<<4)+uint32(_consts[13])))
	cL = jH
	goto cJ
cC:
	m.StepsLeft = b - 1
	jJ = Fn1889(m)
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
	Fn3320(m, c, 0)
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
	j6 = Fn1884(m, bk, bj, s)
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
	kb = Fn3309(m, c, 262144)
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
	Fn2888(m, kD)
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
	Fn6615(m, cZ)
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
	Fn2888(m, kO)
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
	Fn2888(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(E+48)))
	m.StepsLeft = b - 1
	Fn2888(m, kS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, E)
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
	Fn2888(m, fm)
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
	lr = Fn5801(m, c4, bt, c2, c3)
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
	Fn2888(m, l6)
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
	Fn6615(m, da)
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
	Fn2888(m, mh)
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
	Fn2888(m, mk)
	a = m.M
	b = m.StepsLeft
	ml = *(*int32)(unsafe.Add(a, uint32(F+48)))
	m.StepsLeft = b - 1
	Fn2888(m, ml)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, F)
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
	Fn2888(m, fQ)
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
	mG = Fn1883(m, au, bD, s)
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
	m5 = Fn5801(m, dg, bG, df, dh)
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
	nB = Fn1872(m, aO, gl)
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
	nH = Fn1872(m, bJ, dk)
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
	oi = Fn5801(m, dq, bN, dp, dr)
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
	oO = Fn1872(m, aR, gH)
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
	oU = Fn1872(m, bQ, du)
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
	pA = *(*int32)(unsafe.Add(a, _consts[14]))
	bS = pA
	goto eI
eJ:
	if bS != 0 {
		bU = bS
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, _consts[15]))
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
	*(*int32)(unsafe.Add(a, _consts[14])) = dA
	dD = dA
	goto j
eR:
	pD = *(*int32)(unsafe.Add(a, uint32(g9<<4)+uint32(_consts[13])))
	dA = pD
	goto eS
eL:
	m.StepsLeft = b - 1
	pF = Fn1889(m)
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
	qc = Fn1872(m, aW, hi)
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
	qi = Fn1872(m, bW, dG)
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
	qy = Fn3308(m, d)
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
	q0 = Fn5801(m, dP, b2, dO, dQ)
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
	rk = Fn1884(m, aj, b7, S)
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
	rL = Fn5801(m, dW, ca, dV, dX)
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
	sr = Fn5801(m, d4, cg, d3, d5)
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
	sG = Fn3308(m, d)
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
	sM = Fn5839(m, A, ck, hW)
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
	sV = Fn1884(m, cl, cm, T)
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
	to = Fn5801(m, ee, cw, ed, ef)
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
	tY = *(*int32)(unsafe.Add(a, _consts[14]))
	cA = tY
	goto fY
fZ:
	if cA != 0 {
		cC = cA
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, _consts[15]))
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
	*(*int32)(unsafe.Add(a, _consts[14])) = ej
	em = ej
	goto m
f7:
	t1 = *(*int32)(unsafe.Add(a, uint32(iu<<4)+uint32(_consts[13])))
	ej = t1
	goto f8
f1:
	m.StepsLeft = b - 1
	t3 = Fn1889(m)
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
	uA = Fn1872(m, a8, iD)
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
	uG = Fn1872(m, cE, ep)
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
	uW = *(*int32)(unsafe.Add(a, _consts[16]))
	cF = uW
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn2269(m, cF, 16817563, 0)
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
	Fn2410(m, eB, 6, 10)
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
func Fn3797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	el = Fn3819(m, d, t, aJ, cw, u)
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
	es = Fn3691(m, d, aK, aL, 23, bH, aM)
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
	ez = Fn3692(m, aN, 36)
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
	eH = Fn3819(m, d, N, aO, G, 0)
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
	eN = Fn3691(m, d, aQ, aS, 23, cL, aP)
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
	eU = Fn3692(m, aU, 36)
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
	e2 = Fn3691(m, d, a1, aY, 23, cX, aZ)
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
	e9 = Fn3691(m, d, a7, a4, 23, c4, a5)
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
	ff = Fn3695(m, d, R, S, c9)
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
	fk = Fn3691(m, d, ba, a8, 23, db, a9)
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
	fp = Fn3795(m, d, bb, bc, df, bd, be)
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
	ft = Fn3795(m, d, bf, bg, 0, bh, bi)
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
	fy = Fn3695(m, d, bl, C, 0)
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
	fL = Fn3691(m, d, V, au, 23, dr, bp)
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
	fR = Fn3691(m, d, V, br, 23, dw, bs)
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
	Fn3794(m, d, W, az, 0, aA)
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
	f6 = Fn3691(m, d, bB, bD, 15, dI, bC)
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
	gd = Fn3691(m, d, bF, cj, 23, dN, c)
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
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	eq = Fn3691(m, x, aC, aD, 59, cr, aE)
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
	ew = Fn3691(m, x, aF, aG, 82, bD, J)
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
	eD = Fn3691(m, x, aI, aH, 59, cv, aJ)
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
	eJ = Fn3691(m, x, aK, aL, 15, cx, aM)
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
	eQ = Fn3688(m, x, aN, aO, 9, cB, cB)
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
	eW = Fn3691(m, x, U, aP, 59, cD, V)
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
	e2 = Fn3691(m, x, aR, aQ, 23, cE, ai)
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
	e9 = Fn3691(m, x, aT, aV, 23, cJ, aU)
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
	fh = Fn3688(m, x, aW, aY, 18, cU, cU)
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
	fm = *(*int32)(unsafe.Add(a, _consts[17]))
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
	fp = Fn6212(m, 16793979, 11)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = bP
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
	fu = Fn6218(m, X)
	a = m.M
	b = m.StepsLeft
	cY = fu
	goto bj
ag:
	cZ = 1
	m.StepsLeft = b - 1
	fw = Fn3691(m, x, a1, am, 7, cZ, a0)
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
	fC = Fn3729(m, x, a2, a3, 157, 3, c2, c3, c2)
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
	fJ = Fn3691(m, x, a6, a5, 60, c6, a7)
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
	ba = 16793955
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
	de = 16974672
	if R == 0 {
		bc = de
		goto c
	}
	bW = de
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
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
	ge = Fn5803(m, bd)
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
	gi = Fn5787(m, 18651696, be, bY)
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
	Fn3826(m, x, d, c, bf, bg)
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
	gD = Fn3691(m, x, bh, bj, dm, dn, bi)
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
	gI = *(*int32)(unsafe.Add(a, _consts[18]))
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
	gM = Fn6212(m, 16793979, 11)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = b4
	goto bN
aL:
	b5 = 1
	ds = 0
	m.StepsLeft = b - 1
	gQ = Fn3729(m, x, at, P, bm, b5, ds, b5, ds)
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
	gW = Fn3691(m, x, bp, bo, 60, dw, bq)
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
	g3 = Fn3688(m, x, br, bs, 18, dF, dF)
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
	g8 = Fn3691(m, x, bt, bv, 66, dJ, bu)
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
	he = Fn3691(m, x, bw, ch, 15, dL, e)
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
func Fn3890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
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
	ed = Fn3691(m, o, p, q, 59, cw, aH)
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
	eh = Fn3691(m, o, p, q, 82, bm, aI)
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
	em = Fn3691(m, o, p, q, 59, cA, aJ)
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
	eq = Fn3691(m, o, p, q, 15, cB, aK)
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
	ev = Fn3688(m, o, p, q, 9, cE, cE)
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
	ez = Fn3691(m, o, p, q, 59, cF, aL)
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
	eD = Fn3691(m, o, p, q, 23, cH, aM)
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
	eI = Fn3691(m, o, p, q, 23, cJ, aN)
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
	eO = Fn3688(m, o, p, q, 18, cS, cS)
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
	eR = *(*int32)(unsafe.Add(a, _consts[19]))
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
	eU = Fn6212(m, 16793979, 11)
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
	*(*int32)(unsafe.Add(a, _consts[19])) = bD
	goto bw
ag:
	if al&1 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	eY = Fn6218(m, al)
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
	e0 = Fn3691(m, o, p, q, 7, cV, aP)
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
	e4 = Fn3729(m, o, p, q, 157, 3, cX, cY, cX)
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
	e9 = Fn3691(m, o, p, q, 60, cZ, aS)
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
	aT = 16793955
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
	c7 = 16974672
	if O == 0 {
		aV = c7
		goto e
	}
	bO = c7
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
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
	fE = Fn5803(m, aW)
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
	fI = Fn5787(m, 18651696, aX, bQ)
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
	Fn3894(m, o, d, X, A, aY, aZ)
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
	f0 = Fn3691(m, o, p, q, dc, dd, a0)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	f7 = Fn6212(m, 16793979, 11)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = bX
	goto b2
aN:
	bY = 1
	dh = 0
	m.StepsLeft = b - 1
	gb = Fn3729(m, o, p, q, a3, bY, dh, bY, dh)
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
	gg = Fn3691(m, o, p, q, 60, dj, a6)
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
	gk = Fn3688(m, o, p, q, 18, do, do)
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
	gp = Fn3691(m, o, p, q, 66, dp, a7)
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
	gt = Fn3691(m, o, p, q, 15, dr, c)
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
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, g2, g3, g4, g5, g6, y, g7, g8, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, b, am, C, S, ew, cZ, c0 int32
	var c1, c2, c3, c4, ex, I, J, K, L, N, O, hp, hq, hr, hs, ht int32
	var hu, hv, e, hw, hx, ey, bK, an, hy, bL, ez, c5, hz, hA, eA, eB int32
	var eC, hB, bi, aK, c6, ay, bM, aL, aM, hC, eD, bN, hD, eE, hE, hF int32
	var hG, hH, hI, c7, hJ, hK, hL, bO, c8, c9, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, eF, eG, hU, hV, eH, hW, hX, hY, hZ, h0, h1, h2, da, h3 int32
	var h4, h5, eI, h6, db, h7, h8, eJ, dc, bj, h9, dd, ia, eK, bP, ib int32
	var eL, eM, ic, bQ, bR, bS, de, id, ie, ig, ih, ii, ij, df, ik, il int32
	var im, bT, dg, dh, in, io, ip, iq, ir, is, it, iu, eN, eO, iv, iw int32
	var eP, ix, iy, iz, iA, iB, iC, iD, di, iE, iF, iG, eQ, eR, iH, dj int32
	var iI, dk, dl, dm, ao, ap, aq, ar, iJ, eS, eT, bU, az, aN, iK, eU int32
	var iL, bV, iM, eV, iN, eW, iO, dn, eX, eY, iP, iQ, iR, eZ, e0, bW int32
	var bk, bX, bY, iS, e1, iT, bZ, b0, iU, iV, iW, iX, iY, iZ, do, i0 int32
	var i1, i2, b1, dp, dq, i3, i4, i5, i6, i7, i8, i9, ja, e2, e3, jb int32
	var jc, e4, jd, je, jf, jg, jh, ji, jj, dr, jk, jl, jm, e5, jn, ds int32
	var jo, e6, e7, jp, dt, jq, du, e8, e9, fa, fb, fc, fd, as, aO, at int32
	var dv, aP, dw, fe, b2, ff, jr, fg, dx, b3, js, dy, fh, fi, jt, ju int32
	var jv, fj, fk, b4, bl, b5, b6, jw, fl, jx, b7, b8, jy, jz, jA, jB int32
	var jC, jD, dz, jE, jF, jG, b9, dA, dB, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, fm, fn, jP, jQ, fo, jR, jS, jT, jU, jV, jW, jX, dC, jY, jZ int32
	var j0, fp, j1, dD, j2, fq, fr, j3, fs, j4, aA, W, bm, aQ, j5, ca int32
	var j6, cb, j7, ft, j8, j9, fu, ka, cc, cd, dE, kb, fv, kc, ce, cf int32
	var kd, ke, kf, kg, kh, ki, dF, kj, kk, kl, cg, dG, dH, km, kn, ko int32
	var kp, kq, kr, ks, kt, fw, fx, ku, kv, fy, kw, kx, ky, kz, kA, kB int32
	var kC, dI, kD, kE, kF, fz, kG, dJ, kH, fA, fB, kI, fC, dK, kJ, fD int32
	var fE, fF, dL, bn, bo, bp, kK, fG, dM, kL, kM, kN, fH, kO, ch, ci int32
	var fI, fJ, fK, fL, kP, X, Y, dN, bq, br, Z, bs, aa, ab, kQ, kR int32
	var dO, kS, fM, fN, dP, kT, fO, kU, kV, cj, kW, fP, fQ, fR, fS, fT int32
	var fU, fV, aB, au, fW, kX, av, fX, kY, dQ, kZ, fY, fZ, bt, bu, ck int32
	var bv, cl, cm, cn, co, cp, k0, cq, k1, k2, k3, dR, k4, k5, dS, dT int32
	var dU, cr, dV, dW, dX, dY, dZ, d0, k6, f0, f1, P, A, D, cs, aC int32
	var V, bw, aR, aS, aT, k7, ct, k8, cu, k9, aD, aE, f2, cv, d1, d2 int32
	var d3, f3, f4, f5, G, f6, E, F, H, Q, R, cw, aw, cx, ac, aF int32
	var aU, ad, la, lb, cy, lc, f7, ld, cz, f8, le, f9, lf, cA, cB, lg int32
	var lh, li, lj, lk, ll, d4, lm, ln, lo, cC, d5, d6, lp, lq, lr, ls int32
	var lt, lu, lv, lw, ga, gb, lx, ly, gc, lz, lA, lB, lC, lD, lE, lF int32
	var d7, lG, lH, lI, gd, lJ, d8, lK, cD, bx, lL, lM, lN, cE, lO, lP int32
	var d9, aV, cF, ge, by, bz, lQ, cG, bA, ea, cH, cI, eb, bB, cJ, aG int32
	var aW, aX, aY, T, lR, lS, gf, gg, ec, aH, lT, lU, lV, gh, gi, ed int32
	var cK, lW, gj, lX, lY, lZ, l4, l5, ee, l6, l7, l8, aI, ef, gk, l9 int32
	var ma, mb, mc, md, me, mf, gl, mg, mh, aZ, gm, mi, gn, mj, cL, mk int32
	var gp, ml, mm, mn, mo, mp, mq, mr, ms, eg, mt, mu, mv, mw, mx, gq int32
	var gr, cM, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, my int32
	var mz, bC, gs, mA, gt, eh, mB, mC, mD, mE, mF, ei, mG, mH, mI, bD int32
	var gu, gv, mJ, mK, mL, mM, mN, mO, mP, gw, mQ, ej, gx, gy, mR, mS int32
	var gz, gA, ek, gB, cN, el, mT, gC, mU, cO, em, mV, gD, gE, mW, mX int32
	var gF, mY, mZ, m0, m1, m2, m3, m4, en, m5, m6, m7, m8, m9, eo, na int32
	var nb, nc, nd, ne, cP, nf, ng, nh, ni, U, gG, gH, cQ, nj, nk, nl int32
	var nm, nn, no, np, gI, nq, gJ, nr, cR, ep, ns, nt, gK, nu, cS, nv int32
	var gL, nw, nx, gM, ny, nz, gN, cT, gO, nA, eq, gP, nB, nC, gQ, cU int32
	var nD, nE, nF, nG, nH, nI, nJ, cV, nK, nL, nM, er, nN, gR, nO, d int32
	var bE, bF, bd, bG, be, bf, ae, af, ag, ah, ai, aj, ak, al, nP, nQ int32
	var gS, ax, aJ, bg, nR, nS, gT, nT, gU, gV, gW, bH, bh, bI, bJ, gX int32
	var gY, nU, gZ, nV, nW, nX, nY, nZ, n0, n1, n2, n3, cW, es, cX, cY int32
	var n4, n5, n6, g0, g1, et, n7, eu, ev, n8, n9, oa, ob, oc, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var od, oe, of, og, oh, oi, z, oj, ok, ol int32
	B = 0
	g2 = m.G1
	if g2 == 2 {
		goto z
	}
	b = l0
	am = l1
	C = l2
	S = l3
	ew = B
	cZ = B
	c0 = B
	c1 = B
	c2 = B
	c3 = B
	c4 = B
	ex = B
	I = B
	J = B
	K = B
	L = B
	N = B
	O = B
A:
	hp = m.G1
	if hp == 2 {
		goto B
	}
	e = B
C:
	hw = m.G1
	if hw == 0 {
		goto D
	}
	bK = ew
	an = ex
E:
	hy = m.G1
	if hy == 0 {
		goto F
	}
	bi = bK
	aK = cZ
	c6 = c0
	ay = c1
	bM = c2
	aL = c3
	aM = c4
G:
	hC = m.G1
	if hC == 0 {
		goto H
	}
	bN = c6
I:
	hD = m.G1
	eE = 0
	if base.B2i32(hD == eE)|base.B2i32(e == eE) != 0 {
		goto J
	}
	db = bi
K:
	h7 = m.G1
	if h7 == 0 {
		goto L
	}
	eJ = bN
M:
	dc = db
	bj = eJ
N:
	h9 = m.G1
	if h9 == 0 {
		goto O
	}
	bQ = dc
	bR = aK
	bS = bj
	de = bM
P:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	dj = bQ
R:
	iI = m.G1
	if iI == 0 {
		goto S
	}
T:
	dk = dj
	dl = bR
	dm = bS
	ao = ay
	ap = de
	aq = aL
	ar = aM
j:
	iJ = m.G1
	if iJ == 0 {
		goto U
	}
	bU = dk
	az = dl
	aN = dm
V:
	iK = m.G1
	if iK == 0 {
		goto W
	}
	bV = bU
X:
	iM = m.G1
	if iM == 0 {
		goto Y
	}
	bW = am
	bk = bV
	bX = az
	bY = aN
Z:
	iS = m.G1
	if iS == 0 {
		goto aa
	}
	bZ = bW
	b0 = bY
ab:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	ds = bZ
ad:
	jo = m.G1
	if jo == 0 {
		goto ae
	}
af:
	e6 = ds
	e7 = b0
ag:
	jp = m.G1
	if jp == 0 {
		goto ah
	}
	fa = e6
	fb = S
	fc = bk
	fd = e7
	as = ao
	aO = ap
	at = ar
ai:
	dv = fa
	aP = fb
	dw = fc
	fe = bX
	b2 = fd
	ff = aq
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jr = m.G1
	if jr == 0 {
		goto ak
	}
	dx = fe
	b3 = ff
al:
	js = m.G1
	if js == 0 {
		goto am
	}
	b4 = dv
	bl = dw
	b5 = dx
	b6 = b2
an:
	jw = m.G1
	if jw == 0 {
		goto ao
	}
	b7 = b4
	b8 = b6
ap:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	dD = b7
ar:
	j2 = m.G1
	if j2 == 0 {
		goto as
	}
at:
	fq = dD
	fr = b8
au:
	j3 = m.G1
	if j3 == 0 {
		goto av
	}
	aA = fq
	W = bl
	bm = b5
	aQ = fr
aw:
	j5 = m.G1
	if j5 == 0 {
		goto ax
	}
	ca = b3
ay:
	j6 = m.G1
	if j6 == 0 {
		goto az
	}
	cc = aP
	cd = bm
	dE = ca
aA:
	kb = m.G1
	if kb == 0 {
		goto aB
	}
	ce = cc
	cf = cd
aC:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(e == 4) != 0 {
		goto aD
	}
	dJ = ce
aE:
	kH = m.G1
	if kH == 0 {
		goto aF
	}
aG:
	fA = dJ
	fB = cf
aH:
	kI = m.G1
	if kI == 0 {
		goto aI
	}
	fD = fA
	fE = fB
	fF = aQ
aJ:
	dL = fD
	bn = fE
	bo = fF
	bp = dE
k:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	dM = dL
aL:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 5) != 0 {
		goto aM
	}
	fH = dM
aN:
	kO = m.G1
	if kO == 0 {
		goto aO
	}
	fJ = fH
	fK = bn
	fL = bo
aP:
	kP = m.G1
	if kP == 0 {
		goto b
	}
	X = aA
	Y = fJ
	dN = W
	bq = fK
	br = fL
	Z = as
	bs = aO
	aa = bp
	ab = at
l:
	kQ = m.G1
	if kQ == 0 {
		goto aQ
	}
	dO = dN
aR:
	kS = m.G1
	if kS|dO == 0 {
		goto aS
	}
	dP = dO
aT:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(e == 6) != 0 {
		goto aU
	}
	cj = dP
aV:
	kW = m.G1
	if kW == 0 {
		goto aW
	}
	fS = bq
	fT = br
	fU = bs
aX:
	fV = cj
	aB = fS
	au = fT
	fW = fU
aY:
	kX = m.G1
	if kX == 0 {
		goto aZ
	}
	bt = X
	bu = Y
	ck = fV
	bv = aB
	cl = au
	cm = Z
	cn = fW
	co = aa
	cp = ab
m:
	k0 = m.G1
	if k0 != 0 {
		goto a0
	}
	cq = bv - 2
a1:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(e == 7) != 0 {
		goto a2
	}
	dR = bt
a3:
	k4 = m.G1
	if k4 == 0 {
		goto a4
	}
	dS = dR
	dT = cq
	dU = bu
	cr = ck
	dV = bv
	dW = cl
	dX = cm
	dY = cn
	dZ = co
	d0 = cp
n:
	k6 = m.G1
	if k6 == 0 {
		goto a5
	}
	f0 = dV
	f1 = dY
a6:
	P = dS
	A = dT
	D = dU
	cs = cr
	aC = f0
	V = dW
	bw = dX
	aR = f1
	aS = dZ
	aT = d0
d:
	k7 = m.G1
	if k7 != 0 {
		goto a7
	}
	ct = base.B2i32(uint32(V) <= uint32(aC))
a8:
	k8 = m.G1
	if k8 == 0 {
		goto a9
	}
	cu = bw
ba:
	k9 = m.G1
	if k9 == 0 {
		goto bb
	}
	f3 = ct
	f4 = aC
	f5 = V
	G = cu
	f6 = I
	E = J
	F = K
	H = L
	Q = N
	R = O
bc:
	cw = f3
	aw = f4
	cx = f5
	ac = aR
	aF = aS
	aU = aT
	ad = f6
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	la = m.G1
	if la == 0 {
		goto be
	}
	cy = cw
bf:
	lc = m.G1
	if lc == 0 {
		goto bg
	}
	cA = cy
	cB = cx
bh:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 8) != 0 {
		goto bi
	}
	d8 = cA
bj:
	lK = m.G1
	if lK == 0 {
		goto bk
	}
bl:
	cD = d8
	bx = cB
o:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 9) != 0 {
		goto bm
	}
	cE = cD
bn:
	lO = m.G1
	if lO == 0 {
		goto bo
	}
	bB = cE
	cJ = aw
	aG = bx
	aW = ac
	aX = aF
	aY = aU
	T = ad
bp:
	lR = m.G1
	if lR == 0 {
		goto bq
	}
	ec = P
	aH = cJ
br:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(e == 10) != 0 {
		goto bs
	}
bt:
	lV = m.G1
	if lV == 0 {
		goto bu
	}
	ed = ec
	cK = bB
bv:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(e == 11) != 0 {
		goto bw
	}
bx:
	mx = m.G1
	if mx == 0 {
		goto by
	}
	gr = ed
bz:
	cM = gr
	a0 = cK
	a1 = aH
	a2 = aG
	a3 = G
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = T
	a8 = E
	a9 = F
	ba = H
	bb = Q
	bc = R
e:
	my = m.G1
	mz = m.G1
	if mz != 0 {
		goto bA
	}
	bC = base.B2i32(D == 0)
bB:
	if bC != 0 {
		goto bC
	}
	gs = 1
bD:
	if gs != 0 {
		goto bE
	}
bF:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e == 13) != 0 {
		goto bG
	}
	gR = b
bH:
	nO = m.G1
	if nO == 0 {
		goto b
	}
	d = gR
	bE = bC
	bF = a0
	bd = a1
	bG = a2
	be = a3
	bf = a4
	ae = a5
	af = a6
	ag = a7
	ah = a8
	ai = a9
	aj = ba
	ak = bb
	al = bc
c:
	nP = m.G1
	if nP == 0 {
		goto bI
	}
	ax = bE
	aJ = bF
	bg = bG
bJ:
	nR = m.G1
	nS = m.G1
	if nS != 0 {
		goto bK
	}
	if ax != 0 {
		cW = D
		es = bd
		cX = be
		cY = bf
		goto bL
	}
	gT = d + 40
	nT = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = d + 48
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = nT - gV
	bH = gU
	bh = gT
	bI = gW
	bJ = gV
	gX = base.B2i32(gW <= 0)
bM:
	if gX != 0 {
		goto bN
	}
	gY = 1
bO:
	if gY != 0 {
		goto bP
	}
bQ:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(e == 15) != 0 {
		goto bR
	}
bS:
	n2 = m.G1
	if n2 == 0 {
		goto bT
	}
bU:
	cW = bH
	es = bh
	cX = bI
	cY = bJ
bL:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(e == 16) != 0 {
		goto bV
	}
bW:
	n6 = m.G1
	if n6 == 0 {
		goto bX
	}
	eu = es
	ev = bg
bY:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(e == 17) != 0 {
		goto bZ
	}
b0:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(e == 18) != 0 {
		goto b1
	}
b:
	oc = m.G1
	if oc == 0 {
		goto b2
	}
b3:
	m.StepsLeft = c
	return
z:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 72
	g6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(y)))
	g8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hc = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+28))
	he = *(*int32)(unsafe.Add(a, uint32(y)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(y)+36))
	hg = *(*int32)(unsafe.Add(a, uint32(y)+40))
	hh = *(*int32)(unsafe.Add(a, uint32(y)+44))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+48))
	hj = *(*int32)(unsafe.Add(a, uint32(y)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(y)+56))
	hl = *(*int32)(unsafe.Add(a, uint32(y)+60))
	hm = *(*int32)(unsafe.Add(a, uint32(y)+64))
	hn = *(*int32)(unsafe.Add(a, uint32(y)+68))
	ho = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = g7
	am = ho
	C = g8
	S = g9
	ew = ha
	cZ = hb
	c0 = hc
	c1 = he
	c2 = hd
	c3 = hf
	c4 = hg
	ex = hh
	I = hi
	J = hj
	K = hk
	L = hl
	N = hm
	O = hn
	goto A
a:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = x
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = w
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 72
	m.StepsLeft = c
	return
B:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	e = hv
	goto C
D:
	hx = m.G0
	ey = hx - 16
	m.G0 = ey
	bK = base.B2i32(S == 0)
	an = ey
	goto E
F:
	if bK != 0 {
		dk = bK
		dl = cZ
		dm = c0
		ao = c1
		ap = c2
		aq = c3
		ar = c4
		goto j
	}
	bL = b + 104
	ez = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ez + 1
	c5 = b + 124
	hz = *(*int32)(unsafe.Add(a, uint32(c5)))
	hA = 92
	*(*uint8)(unsafe.Add(a, uint32(ez+hz))) = uint8(hA)
	eA = *(*int32)(unsafe.Add(a, uint32(bL)))
	eB = b + 108
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	hB = *(*int32)(unsafe.Add(a, uint32(c5)))
	bi = hB
	aK = bL
	c6 = eA
	ay = eB
	bM = c5
	aL = base.B2i32(eA < eC)
	aM = eC
	goto G
H:
	if aL != 0 {
		dc = bi
		bj = c6
		goto N
	}
	eD = aM << 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eD
	bN = eD
	goto I
J:
	hE = m.G1
	if hE == 2 {
		goto b4
	}
	bO = bi
	c8 = bN
	c9 = 1
b5:
	hM = m.G1
	hN = m.G1
	if hN == 2 {
		goto b6
	}
	eF = 0
b7:
	if base.B2i32(hM == 0)|base.B2i32(eF == 0) != 0 {
		goto b8
	}
	eH = bO
b9:
	hW = m.G1
	if hW == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h6 = m.G1
	if h6 == 1 {
		f = b
		g = am
		h = C
		i = S
		j = bi
		k = aK
		l = bN
		n = ay
		o = bM
		p = aL
		q = aM
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 0
		goto a
	}
	db = eI
	goto K
b4:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	hK = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	bO = hJ
	c8 = hK
	c9 = hL
	goto b5
cb:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = eG
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bO
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 12
	eI = 0
	goto p
b6:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	eF = hT
	goto b7
b8:
	eG = 0
	m.StepsLeft = c - 1
	hU = Fn2886(m, bO, c8, c9, eG)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cb
	}
	eH = hU
	goto b9
ca:
	eI = eH
	goto p
L:
	*(*int32)(unsafe.Add(a, uint32(bM))) = db
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	eJ = h8
	goto M
O:
	dd = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dd
	ia = 117
	*(*uint8)(unsafe.Add(a, uint32(dc+bj))) = uint8(ia)
	eK = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	ib = base.B2i32(eK < bP)
	if eK < bP {
		dk = ib
		dl = bP
		dm = bj
		ao = ay
		ap = dd
		aq = aL
		ar = aM
		goto j
	}
	eL = bP << 1
	*(*int32)(unsafe.Add(a, uint32(b+108))) = eL
	eM = b + 124
	ic = *(*int32)(unsafe.Add(a, uint32(eM)))
	bQ = ic
	bR = eM
	bS = eL
	de = dd
	goto P
Q:
	ie = m.G1
	if ie == 2 {
		goto cc
	}
	bT = bQ
	dg = bS
	dh = 1
cd:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto ce
	}
	eN = 0
cf:
	if base.B2i32(in == 0)|base.B2i32(eN == 0) != 0 {
		goto cg
	}
	eP = bT
ch:
	ix = m.G1
	if ix == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eR = 1
	iH = m.G1
	if iH == eR {
		f = b
		g = am
		h = C
		i = S
		j = bQ
		k = bR
		l = bS
		n = ay
		o = de
		p = aL
		q = aM
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = eR
		goto a
	}
	dj = eQ
	goto R
cc:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(df)))
	il = *(*int32)(unsafe.Add(a, uint32(df)+4))
	im = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bT = ik
	dg = il
	dh = im
	goto cd
cj:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = eO
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bT
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dh
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	eQ = 0
	goto q
ce:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	eN = iu
	goto cf
cg:
	eO = 0
	m.StepsLeft = c - 1
	iv = Fn2886(m, bT, dg, dh, eO)
	a = m.M
	c = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cj
	}
	eP = iv
	goto ch
ci:
	eQ = eP
	goto q
S:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dj
	goto T
U:
	eS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eT = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bU = base.B2i32(uint32(eT) <= uint32(eS))
	az = eS
	aN = eT
	goto V
W:
	if bU != 0 {
		bt = am
		bu = S
		ck = bU
		bv = az
		cl = aN
		cm = ao
		cn = ap
		co = aq
		cp = ar
		goto m
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	iL = base.B2i32(eU != 123)
	if eU != 123 {
		bt = am
		bu = S
		ck = iL
		bv = az
		cl = aN
		cm = ao
		cn = ap
		co = aq
		cp = ar
		goto m
	}
	bV = base.B2i32(S == 0)
	goto X
Y:
	if bV != 0 {
		X = am
		Y = S
		dN = bV
		bq = az
		br = aN
		Z = ao
		bs = ap
		aa = aq
		ab = ar
		goto l
	}
	eV = 8
	iN = *(*int32)(unsafe.Add(a, uint32(b+eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(iN+eV)))
	iO = base.B2i32(eW != 7)
	if eW != 7 {
		X = am
		Y = S
		dN = iO
		bq = az
		br = aN
		Z = ao
		bs = ap
		aa = aq
		ab = ar
		goto l
	}
	dn = b + 104
	eX = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = eX + 1
	eY = b + 124
	iP = *(*int32)(unsafe.Add(a, uint32(eY)))
	iQ = 123
	*(*uint8)(unsafe.Add(a, uint32(eX+iP))) = uint8(iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(dn)))
	eZ = b + 108
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bW = base.B2i32(iR < e0)
	bk = eY
	bX = eZ
	bY = e0
	goto Z
aa:
	if bW != 0 {
		e6 = bW
		e7 = bY
		goto ag
	}
	e1 = bY << 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e1
	iT = *(*int32)(unsafe.Add(a, uint32(bk)))
	bZ = iT
	b0 = e1
	goto ab
ac:
	iV = m.G1
	if iV == 2 {
		goto ck
	}
	b1 = bZ
	dp = b0
	dq = 1
cl:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto cm
	}
	e2 = 0
cn:
	if base.B2i32(i3 == 0)|base.B2i32(e2 == 0) != 0 {
		goto co
	}
	e4 = b1
cp:
	jd = m.G1
	if jd == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jn = m.G1
	if jn == 1 {
		f = b
		g = bZ
		h = C
		i = S
		j = bk
		k = bX
		l = b0
		n = ao
		o = ap
		p = aq
		q = ar
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 2
		goto a
	}
	ds = e5
	goto ad
ck:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(do)))
	i1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	b1 = i0
	dp = i1
	dq = i2
	goto cl
cr:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = e3
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = b1
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = dq
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 12
	e5 = 0
	goto r
cm:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	e2 = ja
	goto cn
co:
	e3 = 0
	m.StepsLeft = c - 1
	jb = Fn2886(m, b1, dp, dq, e3)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cr
	}
	e4 = jb
	goto cp
cq:
	e5 = e4
	goto r
ae:
	*(*int32)(unsafe.Add(a, uint32(bk))) = ds
	goto af
ah:
	dt = b + 40
	jq = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = jq + 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	e8 = b + 44
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if uint32(e9) <= uint32(du) {
		goto b
	}
	fa = b + 108
	fb = e9
	fc = dt
	fd = du
	as = b + 104
	aO = e8
	at = b + 124
	goto ai
ak:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	dx = fg
	b3 = base.B2i32(fg != 125)
	goto al
am:
	if b3 != 0 {
		aA = dv
		W = dw
		bm = dx
		aQ = b2
		goto aw
	}
	dy = b + 104
	fh = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = fh + 1
	fi = b + 124
	jt = *(*int32)(unsafe.Add(a, uint32(fi)))
	ju = 125
	*(*uint8)(unsafe.Add(a, uint32(fh+jt))) = uint8(ju)
	jv = *(*int32)(unsafe.Add(a, uint32(dy)))
	fj = b + 108
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b4 = base.B2i32(jv < fk)
	bl = fi
	b5 = fj
	b6 = fk
	goto an
ao:
	if b4 != 0 {
		fq = b4
		fr = b6
		goto au
	}
	fl = b6 << 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fl
	jx = *(*int32)(unsafe.Add(a, uint32(bl)))
	b7 = jx
	b8 = fl
	goto ap
aq:
	jz = m.G1
	if jz == 2 {
		goto cs
	}
	b9 = b7
	dA = b8
	dB = 1
ct:
	jH = m.G1
	jI = m.G1
	if jI == 2 {
		goto cu
	}
	fm = 0
cv:
	if base.B2i32(jH == 0)|base.B2i32(fm == 0) != 0 {
		goto cw
	}
	fo = b9
cx:
	jR = m.G1
	if jR == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j1 = m.G1
	if j1 == 1 {
		f = b
		g = b7
		h = C
		i = aP
		j = bl
		k = b5
		l = b8
		n = as
		o = aO
		p = b3
		q = at
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 3
		goto a
	}
	dD = fp
	goto ar
cs:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 12
	jD = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(dz)))
	jF = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	b9 = jE
	dA = jF
	dB = jG
	goto ct
cz:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = fn
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = b9
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dB
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 12
	fp = 0
	goto s
cu:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fm = jO
	goto cv
cw:
	fn = 0
	m.StepsLeft = c - 1
	jP = Fn2886(m, b9, dA, dB, fn)
	a = m.M
	c = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		goto cz
	}
	fo = jP
	goto cx
cy:
	fp = fo
	goto s
as:
	*(*int32)(unsafe.Add(a, uint32(bl))) = dD
	goto at
av:
	fs = b + 40
	j4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = j4 + 1
	goto b
ax:
	if C == bm {
		goto b
	}
	ca = base.B2i32(bm != 92)
	goto ay
az:
	if ca != 0 {
		dL = aP
		bn = bm
		bo = aQ
		bp = ca
		goto k
	}
	cb = aQ + 1
	j7 = base.B2i32(uint32(aP) <= uint32(cb))
	if uint32(aP) <= uint32(cb) {
		dL = j7
		bn = 92
		bo = aQ
		bp = cb
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ft + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	j9 = 92
	*(*uint8)(unsafe.Add(a, uint32(ft+j8))) = uint8(j9)
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	ka = *(*int32)(unsafe.Add(a, uint32(as)))
	cc = base.B2i32(ka < fu)
	cd = fu
	dE = cb
	goto aA
aB:
	if cc != 0 {
		fA = cc
		fB = cd
		goto aH
	}
	fv = cd << 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fv
	kc = *(*int32)(unsafe.Add(a, uint32(at)))
	ce = kc
	cf = fv
	goto aC
aD:
	ke = m.G1
	if ke == 2 {
		goto cA
	}
	cg = ce
	dG = cf
	dH = 1
cB:
	km = m.G1
	kn = m.G1
	if kn == 2 {
		goto cC
	}
	fw = 0
cD:
	if base.B2i32(km == 0)|base.B2i32(fw == 0) != 0 {
		goto cE
	}
	fy = cg
cF:
	kw = m.G1
	if kw == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kG = m.G1
	if kG == 1 {
		f = b
		g = aA
		h = C
		i = ce
		j = W
		k = cf
		l = aQ
		n = as
		o = aO
		p = dE
		q = at
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 4
		goto a
	}
	dJ = fz
	goto aE
cA:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(dF)))
	kk = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	cg = kj
	dG = kk
	dH = kl
	goto cB
cH:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = fx
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = cg
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = dH
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 12
	fz = 0
	goto t
cC:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	fw = kt
	goto cD
cE:
	fx = 0
	m.StepsLeft = c - 1
	ku = Fn2886(m, cg, dG, dH, fx)
	a = m.M
	c = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		goto cH
	}
	fy = ku
	goto cF
cG:
	fz = fy
	goto t
aF:
	*(*int32)(unsafe.Add(a, uint32(at))) = dJ
	goto aG
aI:
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	dK = fC + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	fD = fC
	fE = kJ
	fF = dK
	goto aJ
aK:
	fG = bo + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	dM = fG
	goto aL
aM:
	m.StepsLeft = c - 1
	kM = Fn4654(m, b, bn)
	a = m.M
	c = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		f = b
		g = aA
		h = C
		i = dM
		j = W
		k = bn
		l = bo
		n = as
		o = aO
		p = bp
		q = at
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	fH = kM
	goto aN
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	fI = base.B2i32(uint32(ci) < uint32(ch))
	if uint32(ci) < uint32(ch) {
		dv = aA
		aP = ch
		dw = W
		fe = fI
		b2 = ci
		ff = bp
		goto aj
	}
	fJ = ch
	fK = fI
	fL = ci
	goto aP
aQ:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	dO = kR & 64
	goto aR
aS:
	fM = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fN = base.B2i32(uint32(fM) < 2)
	if uint32(fM) < 2 {
		fV = fN
		aB = bq
		au = br
		fW = bs
		goto aY
	}
	dP = fN
	goto aT
aU:
	fO = 1
	m.StepsLeft = c - 1
	kU = Fn4639(m, b, fO)
	a = m.M
	c = m.StepsLeft
	kV = m.G1
	if kV == fO {
		f = b
		g = X
		h = C
		i = Y
		j = dP
		k = bq
		l = br
		n = Z
		o = bs
		p = aa
		q = ab
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 6
		goto a
	}
	cj = kU
	goto aV
aW:
	fP = *(*int32)(unsafe.Add(a, uint32(b+44)))
	fQ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	fR = -1
	if cj != 0 {
		P = X
		A = C
		D = Y
		cs = cj
		aC = fQ
		V = fP
		bw = Z
		aR = fR
		aS = aa
		aT = ab
		goto d
	}
	fS = fQ
	fT = fP
	fU = fR
	goto aX
aZ:
	av = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = av
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if fX != 13 {
		goto cI
	}
	kY = base.B2i32(uint32(au) <= uint32(av))
	if uint32(au) <= uint32(av) {
		dS = X
		dT = C
		dU = Y
		cr = av
		dV = aB
		dW = au
		dX = Z
		dY = kY
		dZ = aa
		d0 = ab
		goto n
	}
	dQ = 10
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kZ != dQ {
		dS = X
		dT = C
		dU = Y
		cr = av
		dV = aB
		dW = au
		dX = Z
		dY = dQ
		dZ = aa
		d0 = ab
		goto n
	}
	fY = b + 40
	fZ = aB + 2
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	P = X
	A = C
	D = Y
	cs = fY
	aC = fZ
	V = au
	bw = Z
	aR = dQ
	aS = aa
	aT = ab
	goto d
cI:
	P = X
	A = C
	D = Y
	cs = av
	aC = av
	V = au
	bw = Z
	aR = fX
	aS = aa
	aT = ab
	goto d
a0:
	cq = C
	goto a1
a2:
	m.StepsLeft = c - 1
	k2 = Fn4662(m, b, bt, bu, cq)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		f = b
		g = bt
		h = cq
		i = bu
		j = ck
		k = bv
		l = cl
		n = cm
		o = cn
		p = co
		q = cp
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 7
		goto a
	}
	dR = k2
	goto a3
a4:
	if dR != 0 {
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k5
	goto b
a5:
	f0 = cr
	f1 = 13
	goto a6
a7:
	ct = cs
	goto a8
a9:
	if ct != 0 {
		d = b
		bE = P
		bF = ct
		bd = aC
		bG = V
		be = bw
		bf = aR
		ae = aS
		af = aT
		ag = I
		ah = J
		ai = K
		aj = L
		ak = N
		al = O
		goto c
	}
	cu = b + 40
	goto ba
bb:
	aD = aC
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(V) <= uint32(aD) {
		goto cK
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if uint32(aE-9) < 5 {
		goto u
	}
	if aE == 32 {
		goto u
	}
	f2 = base.B2i32(aE != 125)
	if aE != 125 {
		d1 = aE
		d2 = aD
		d3 = f2
		goto f
	}
	cM = P
	a0 = aE
	a1 = aD
	a2 = f2
	a3 = cu
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = I
	a8 = J
	a9 = K
	ba = L
	bb = N
	bc = O
	goto e
cL:
	f3 = d1
	f4 = d2
	f5 = d3
	G = b + 40
	f6 = 0
	E = b + 104
	F = b + 124
	H = b + 108
	Q = base.B2i32(A != -1)
	R = b + 44
	goto bc
f:
	goto cL
cK:
	d1 = -1
	d2 = aD
	d3 = V
	goto f
u:
	cv = aD + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if uint32(cv) < uint32(V) {
		aD = cv
		goto cJ
	}
	d1 = aE
	d2 = cv
	d3 = V
	goto f
be:
	lb = base.B2i32(A == cw)
	if A == cw {
		d = b
		bE = P
		bF = lb
		bd = aw
		bG = cx
		be = G
		bf = ac
		ae = aF
		af = aU
		ag = ad
		ah = E
		ai = F
		aj = H
		ak = Q
		al = R
		goto c
	}
	cy = base.B2i32(D == 0)
	goto bf
bg:
	if cy != 0 {
		cD = cy
		bx = cx
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f7 + 1
	ld = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*uint8)(unsafe.Add(a, uint32(f7+ld))) = uint8(ac)
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	f8 = *(*int32)(unsafe.Add(a, uint32(E)))
	le = base.B2i32(f8 < cz)
	if f8 < cz {
		cD = le
		bx = cz
		goto o
	}
	f9 = cz << 1
	*(*int32)(unsafe.Add(a, uint32(H))) = f9
	lf = *(*int32)(unsafe.Add(a, uint32(F)))
	cA = lf
	cB = f9
	goto bh
bi:
	lh = m.G1
	if lh == 2 {
		goto cM
	}
	cC = cA
	d5 = cB
	d6 = 1
cN:
	lp = m.G1
	lq = m.G1
	if lq == 2 {
		goto cO
	}
	ga = 0
cP:
	if base.B2i32(lp == 0)|base.B2i32(ga == 0) != 0 {
		goto cQ
	}
	gc = cC
cR:
	lz = m.G1
	if lz == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lJ = m.G1
	if lJ == 1 {
		f = b
		g = P
		h = A
		i = D
		j = cA
		k = aw
		l = cB
		n = G
		o = ac
		p = aF
		q = aU
		r = ad
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 8
		goto a
	}
	d8 = gd
	goto bj
cM:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 12
	ll = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(d4)))
	ln = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	cC = lm
	d5 = ln
	d6 = lo
	goto cN
cT:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = gb
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = cC
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d6
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 12
	gd = 0
	goto v
cO:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	ga = lw
	goto cP
cQ:
	gb = 0
	m.StepsLeft = c - 1
	lx = Fn2886(m, cC, d5, d6, gb)
	a = m.M
	c = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		goto cT
	}
	gc = lx
	goto cR
cS:
	gd = gc
	goto v
bk:
	*(*int32)(unsafe.Add(a, uint32(F))) = d8
	goto bl
bm:
	m.StepsLeft = c - 1
	lM = Fn4662(m, b, P, D, 0)
	a = m.M
	c = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		f = b
		g = P
		h = A
		i = D
		j = cD
		k = aw
		l = bx
		n = G
		o = ac
		p = aF
		q = aU
		r = ad
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 9
		goto a
	}
	cE = lM
	goto bn
bo:
	lP = base.B2i32(cE == 0)
	if cE == 0 {
		d = b
		bE = P
		bF = lP
		bd = aw
		bG = bx
		be = G
		bf = ac
		ae = aF
		af = aU
		ag = ad
		ah = E
		ai = F
		aj = H
		ak = Q
		al = R
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aV) <= uint32(d9) {
		cG = -1
		bA = d9
		ea = ac
		goto w
	}
	cF = d9
	ge = ac
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if base.B2i32(5 <= uint32(by-9))&base.B2i32(by != 32) != 0 {
		cG = by
		bA = cF
		ea = ge
		goto w
	}
	bz = cF + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	lQ = base.B2i32(uint32(bz) < uint32(aV))
	if uint32(bz) < uint32(aV) {
		cF = bz
		ge = by
		goto cU
	}
	d = b
	bE = P
	bF = lQ
	bd = aw
	bG = bz
	be = G
	bf = by
	ae = aF
	af = aV
	ag = ad
	ah = E
	ai = F
	aj = H
	ak = Q
	al = R
	goto c
w:
	if ad == 17993984 {
		goto cV
	}
	cH = ad
cW:
	if cH != 0 {
		goto cX
	}
	cI = 17993984
cY:
	if Q != 0 {
		goto cZ
	}
	eb = cI
c0:
	if cG != 125 {
		cw = cG
		aw = bA
		cx = bA
		ac = ea
		aF = cI
		aU = aV
		ad = eb
		goto bd
	}
	bB = cG
	cJ = bA
	aG = bA
	aW = ea
	aX = cI
	aY = aV
	T = eb
	goto bp
cV:
	cH = aw
	goto cW
cX:
	cI = cH
	goto cY
cZ:
	eb = cH
	goto c0
bq:
	lS = base.B2i32(T == 0)
	if T == 0 {
		cM = lS
		a0 = bB
		a1 = cJ
		a2 = aG
		a3 = G
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = T
		a8 = E
		a9 = F
		ba = H
		bb = Q
		bc = R
		goto e
	}
	gf = base.B2i32(T == 17993984)
	if T == 17993984 {
		cM = gf
		a0 = bB
		a1 = cJ
		a2 = aG
		a3 = G
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = T
		a8 = E
		a9 = F
		ba = H
		bb = Q
		bc = R
		goto e
	}
	gg = b + 40
	*(*int32)(unsafe.Add(a, uint32(gg))) = T
	ec = gf
	aH = gg
	goto br
bs:
	m.StepsLeft = c - 1
	Fn4481(m, b, 321, 8304)
	a = m.M
	c = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		f = b
		g = ec
		h = A
		i = D
		j = bB
		k = aH
		l = aG
		n = G
		o = aW
		p = aX
		q = aY
		r = T
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 10
		goto a
	}
	goto bt
bu:
	gh = b + 48
	gi = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	ed = gi
	cK = gh
	goto bv
bw:
	gj = 0
	lX = m.G1
	if lX == 2 {
		goto c1
	}
	aI = b
	ef = 17993984
	gk = gj
c2:
	l9 = m.G1
	if l9 == 2 {
		goto c3
	}
	gl = gj
c4:
	mg = m.G1
	if mg == 0 {
		goto c5
	}
	cL = gk
c6:
	mk = m.G1
	gp = 0
	if base.B2i32(mk == gp)|base.B2i32(gl == gp) != 0 {
		goto c7
	}
c8:
	mm = m.G1
	if mm == 0 {
		goto c9
	}
x:
	mw = m.G1
	if mw == 1 {
		f = b
		g = ed
		h = A
		i = D
		j = cK
		k = aH
		l = aG
		n = G
		o = aW
		p = aX
		q = aY
		r = T
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 11
		goto a
	}
	goto bx
c1:
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 - 12
	l5 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	aI = l6
	ef = l7
	gk = l8
	goto c2
da:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = 0
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aI
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = cL
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	goto x
c3:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	gl = mf
	goto c4
c5:
	mh = m.G0
	aZ = mh - 16
	m.G0 = aZ
	gm = *(*int32)(unsafe.Add(a, uint32(aI+144)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gm
	mi = *(*int32)(unsafe.Add(a, uint32(aI+40)))
	gn = *(*int32)(unsafe.Add(a, uint32(aI+36)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = mi - gn
	mj = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = mj - gn
	cL = aZ
	goto c6
c7:
	m.StepsLeft = c - 1
	Fn4493(m, aI, cL, ef)
	a = m.M
	c = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		goto da
	}
	goto c8
c9:
	m.G0 = cL + 16
	goto x
by:
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = gq
	gr = gq
	goto bz
bA:
	bC = cM
	goto bB
bC:
	gs = my
	goto bD
bE:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(e == 12) != 0 {
		goto db
	}
dc:
	goto bF
db:
	gt = 125
	eh = 0
	mB = m.G1
	if mB == 2 {
		goto dd
	}
	bD = b
	gu = eh
	gv = eh
de:
	mJ = m.G1
	if mJ == 2 {
		goto df
	}
	gw = eh
dg:
	mQ = m.G1
	if mQ == 0 {
		goto dh
	}
	ek = bD
	gB = gt
	cN = gu
	el = gv
di:
	mT = m.G1
	if mT == 0 {
		goto dj
	}
	cO = ek
	em = el
dk:
	mV = m.G1
	gD = 0
	if base.B2i32(mV == gD)|base.B2i32(gw == gD) != 0 {
		goto dl
	}
	gF = cO
dm:
	mY = m.G1
	if mY == 0 {
		goto dn
	}
g:
	m8 = m.G1
	if m8 == 1 {
		f = b
		g = bC
		h = A
		i = D
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = bc
		x = 12
		goto a
	}
	goto dc
dd:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 12
	mF = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(ei)))
	mH = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	bD = mG
	gu = mI
	gv = mH
	goto de
do:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = 0
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(en))) = cO
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = cN
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 12
	goto g
df:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gw = mP
	goto dg
dh:
	ej = bD + 104
	gx = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = gx + 1
	gy = bD + 124
	mR = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*uint8)(unsafe.Add(a, uint32(mR+gx))) = uint8(gt)
	mS = *(*int32)(unsafe.Add(a, uint32(ej)))
	gz = bD + 108
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	ek = gz
	gB = base.B2i32(mS < gA)
	cN = gy
	el = gA
	goto di
dj:
	if gB != 0 {
		goto g
	}
	gC = el << 1
	*(*int32)(unsafe.Add(a, uint32(ek))) = gC
	mU = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = mU
	em = gC
	goto dk
dl:
	gE = 1
	m.StepsLeft = c - 1
	mW = Fn2887(m, cO, em, gE)
	a = m.M
	c = m.StepsLeft
	mX = m.G1
	if mX == gE {
		goto do
	}
	gF = mW
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(cN))) = gF
	goto g
bG:
	eo = 0
	na = m.G1
	if na == 2 {
		goto dp
	}
	U = b
	gG = eo
	gH = eo
	cQ = 1
dq:
	nj = m.G1
	if nj == 2 {
		goto dr
	}
	gI = eo
ds:
	nq = m.G1
	if nq == 0 {
		goto dt
	}
	cR = gG
	ep = gH
du:
	ns = m.G1
	if ns == 0 {
		goto dv
	}
	cS = ep
dw:
	nv = m.G1
	gL = 0
	if base.B2i32(nv == gL)|base.B2i32(gI == gL) != 0 {
		goto dx
	}
	gM = cQ
dy:
	ny = m.G1
	if ny == 0 {
		goto dz
	}
	gN = cR
dA:
	cT = gN
	gO = cS
dB:
	nA = m.G1
	if nA == 0 {
		goto dC
	}
	gQ = gO
dD:
	cU = gQ
h:
	nD = m.G1
	if nD == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	nN = m.G1
	if nN == 1 {
		f = b
		g = bC
		h = A
		i = D
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = bc
		x = 13
		goto a
	}
	gR = er
	goto bH
dp:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 16
	ne = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(cP)))
	ng = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	U = nf
	gG = ni
	gH = nh
	cQ = ng
	goto dq
dF:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = U
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = cR
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 16
	er = 0
	goto i
dr:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	gI = np
	goto ds
dt:
	gJ = *(*int32)(unsafe.Add(a, uint32(U+40)))
	nr = *(*int32)(unsafe.Add(a, uint32(U+44)))
	cR = gJ
	ep = base.B2i32(uint32(nr) <= uint32(gJ))
	goto du
dv:
	if ep != 0 {
		goto y
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(U+240))))
	if nt&64 != 0 {
		goto y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(U+32)))
	nu = base.B2i32(uint32(gK) < 2)
	if uint32(gK) < 2 {
		cT = cR
		gO = nu
		goto dB
	}
y:
	cS = -1
	goto dw
dx:
	m.StepsLeft = c - 1
	nw = Fn4639(m, U, cQ)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto dF
	}
	gM = nw
	goto dy
dz:
	if gM != 0 {
		cU = cS
		goto h
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U+40)))
	gN = nz
	goto dA
dC:
	eq = cT + 1
	*(*int32)(unsafe.Add(a, uint32(U+40))) = eq
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gP != 13 {
		cU = gP
		goto h
	}
	nB = *(*int32)(unsafe.Add(a, uint32(U+44)))
	if uint32(nB) <= uint32(eq) {
		goto dG
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if nC != 10 {
		cU = 13
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(U+40))) = cT + 2
	gQ = 10
	goto dD
dG:
	er = 13
	goto i
dE:
	er = cU
	goto i
bI:
	nQ = *(*int32)(unsafe.Add(a, _consts[10]))
	gS = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ax = base.B2i32(gS == 0)
	aJ = gS
	bg = nQ
	goto bJ
bK:
	bH = D
	bh = bd
	bI = be
	bJ = bf
	gX = ax
	goto bM
bN:
	gY = nR
	goto bO
bP:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(e == 14) != 0 {
		goto dH
	}
dI:
	nW = m.G1
	if nW == 0 {
		goto dJ
	}
dK:
	goto bQ
dH:
	gZ = 0
	m.StepsLeft = c - 1
	Fn4644(m, d, aJ, bJ, bI, bg, gZ, gZ)
	a = m.M
	c = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = d
		g = ax
		h = A
		i = bH
		j = aJ
		k = bh
		l = bg
		n = bI
		o = bJ
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 14
		goto a
	}
	goto dI
dJ:
	nX = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(d+196))) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(bh)))
	nZ = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(d+200))) = nY - nZ
	goto dK
bR:
	m.StepsLeft = c - 1
	Fn4480(m, d, 321, 8863)
	a = m.M
	c = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		f = d
		g = ax
		h = A
		i = bH
		j = aJ
		k = bh
		l = bg
		n = bI
		o = bJ
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 15
		goto a
	}
	goto bS
bT:
	n3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = n3
	goto bU
bV:
	m.StepsLeft = c - 1
	Fn4481(m, d, 321, 8866)
	a = m.M
	c = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		f = d
		g = ax
		h = A
		i = cW
		j = aJ
		k = es
		l = bg
		n = cX
		o = cY
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 16
		goto a
	}
	goto bW
bX:
	g0 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	g1 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	et = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = g0 - et
	n7 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = n7 - et
	eu = g0
	ev = et
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn4493(m, d, an, 16857445)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		f = d
		g = ax
		h = A
		i = cW
		j = aJ
		k = eu
		l = ev
		n = cX
		o = cY
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 17
		goto a
	}
	goto b0
b1:
	m.StepsLeft = c - 1
	Fn4481(m, d, 321, 8298)
	a = m.M
	c = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		f = d
		g = ax
		h = A
		i = cW
		j = aJ
		k = eu
		l = ev
		n = cX
		o = cY
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 18
		goto a
	}
	goto b
b2:
	m.G0 = an + 16
	goto b3
}
func Fn4721(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, gH, gI, gJ, gK, gL, O, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, a6, eq, er, W, ab, ac, E, F, es, ai, z, A int32
	var B, gZ, g0, g1, g2, g3, g4, g5, d, g6, g7, et, eu, ev, g8, g9 int32
	var bY, ew, a7, a8, a9, c, ha, ex, X, aD, ey, ez, eA, hb, hc, bZ int32
	var hd, eB, he, hf, hg, eC, hh, b0, eD, eE, hi, x, b1, ad, hj, eF int32
	var eG, hk, hl, hm, hn, ho, b2, hp, hq, hr, ba, ao, eH, hs, ht, hu int32
	var hv, hw, hx, hy, bb, hz, hA, b3, P, hB, eI, b4, hC, eJ, hD, hE int32
	var bc, hF, hG, hH, bd, hI, hJ, eK, hK, b5, hL, be, b6, hM, hN, hO int32
	var eL, hP, b7, b8, b9, hQ, hR, hS, hT, hU, hV, ca, hW, hX, hY, eM int32
	var hZ, t, h0, bf, h1, eN, eO, h2, eP, eQ, cb, bg, bh, h3, aE, eR int32
	var cc, cd, ce, h4, eS, h5, h6, eT, eU, h7, cf, eV, h8, cg, h9, ch int32
	var ap, y, ci, ia, ib, ic, C, id, ie, bi, ig, ih, ii, eW, eX, bj int32
	var cj, ck, bk, ij, aF, eY, cl, cm, cn, ik, il, im, eZ, e0, in, io int32
	var co, e1, ip, e2, e3, e4, e5, ag, cp, e6, bl, aG, aH, aI, aJ, iq int32
	var e7, ir, e8, bm, bn, at, is, e9, it, cq, cr, cs, ct, iu, au, iv int32
	var iw, ix, iy, iz, aK, iA, iB, iC, iD, iE, fa, fb, fc, fd, cu, iF int32
	var iG, iH, iI, iJ, iK, iL, bo, iM, iN, cv, cw, iO, cx, ae, cy, bp int32
	var iP, fe, ff, iQ, iR, iS, iT, iU, cz, iV, iW, iX, cA, cB, cC, iY int32
	var iZ, i0, i1, i2, i3, i4, fg, i5, bq, i6, fh, i7, i8, fi, i9, ja int32
	var jb, jc, jd, je, jf, cD, jg, jh, ji, fj, jj, Y, jk, br, jl, jm int32
	var fk, jn, jo, jp, fl, fm, cE, jq, jr, js, fn, jt, fo, cF, fp, fq int32
	var ju, fr, cG, jv, jw, fs, ft, jx, cH, cI, cJ, cK, jy, jz, jA, jB int32
	var jC, jD, aL, jE, jF, jG, fu, jH, fv, fw, S, jI, fx, jJ, bs, aq int32
	var jK, jL, jM, aj, jN, fy, jO, jP, jQ, fz, jR, aM, cL, ah, T, U int32
	var V, jS, fA, jT, jU, jV, jW, jX, cM, jY, jZ, j0, cN, cO, cP, j1 int32
	var j2, j3, j4, j5, j6, j7, fB, j8, bt, j9, fC, ka, kb, fD, kc, kd int32
	var ke, kf, kg, kh, ki, cQ, kj, kk, kl, fE, km, u, kn, ko, kp, kq int32
	var kr, ks, kt, ku, bu, kv, kw, kx, ky, kz, kA, kB, fF, kC, kD, kE int32
	var fG, kF, kG, kH, kI, kJ, kK, fH, kL, kM, kN, kO, kP, kQ, kR, aN int32
	var av, kS, aO, kT, fI, cR, cS, fJ, bv, ak, al, am, kU, cT, cU, kV int32
	var kW, cV, kX, bw, kY, cW, cX, kZ, k0, k1, k2, k3, aw, k4, k5, k6 int32
	var k7, k8, k9, bx, cY, cZ, c0, c1, c2, la, lb, lc, ld, le, lf, lg int32
	var lh, fK, c3, li, lj, fL, lk, ll, lm, ln, lo, lp, lq, ax, lr, ls int32
	var lt, fM, lu, Z, lv, lw, c4, by, lx, ly, lz, fN, c5, c6, c7, c8 int32
	var c9, da, db, dc, lA, fO, lB, dd, de, df, dg, bz, dh, di, dj, dk int32
	var lC, fP, lD, lE, lF, lG, lH, fQ, lI, lJ, dl, fR, lK, lL, lM, lN int32
	var lO, lP, lQ, fS, lR, lS, bA, lT, dm, dn, lU, fT, lV, lW, lX, lY int32
	var lZ, l1, l2, l3, fU, l4, l5, l6, l7, l8, bB, do, dp, dq, dr, ds int32
	var dt, du, dv, l9, ma, mb, ay, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, mc, md, me, fV, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var mf, mg, bC, mh, mi, mj, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, mk, f8, f9, ga, gb, aZ, af, az, aA, aa, D, G, H, I int32
	var J, K, L, ml, mm, bD, mn, dH, mo, mp, mq, mr, ms, a0, mt, mu int32
	var mv, mw, mx, dI, dJ, bE, gc, gd, my, mz, mA, mB, mC, mD, mE, ge int32
	var mF, mG, dK, gf, mH, mI, mJ, dL, dM, mK, gg, mL, mM, gh, mN, mO int32
	var mP, mQ, mR, mS, mT, a1, mU, mV, mW, gi, mX, v, mY, gj, mZ, m0 int32
	var dN, w, bF, m1, dO, dP, m2, m3, dQ, m4, dR, bG, an, m5, dS, dT int32
	var m6, m7, dU, m8, gk, m9, bH, bI, na, nb, nc, nd, ne, nf, gl, ng int32
	var nh, dV, bJ, ni, nj, nk, nl, nm, nn, no, gm, np, gn, gp, bK, nq int32
	var nr, gq, ns, nt, nu, nv, nw, nx, ny, gr, nz, nA, nB, nC, nD, nE int32
	var gs, a2, bL, nF, dW, dX, nG, nH, bM, nI, bN, nJ, gt, dY, a3, bO int32
	var a4, nK, dZ, d0, nL, nM, nN, nO, gu, aB, bP, nP, gv, nQ, nR, d1 int32
	var d2, a5, nS, aC, nT, gw, nU, nV, nW, nX, nY, d3, nZ, n0, n1, bQ int32
	var ar, gx, n2, n3, n4, n5, n6, n7, n8, bR, n9, oa, d4, Q, ob, gy int32
	var d5, oc, gz, od, oe, bS, of, og, oh, bT, oi, oj, gA, ok, d6, ol int32
	var bU, d7, om, on, oo, gB, op, d8, d9, ea, oq, or, os, ot, ou, ov int32
	var eb, ow, ox, oy, gC, oz, bV, oA, bW, oB, oC, oD, as, oE, bX, oF int32
	var oG, oH, oI, oJ, gD, gE, gF, gG, oK, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, oL, oM, ep, oN, oO, oP, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, oQ, oR, oS, oT, oU, oV int32
	var R, oW, oX, oY int32
	N = 0
	gH = m.G1
	if gH == 2 {
		goto A
	}
	a6 = l0
	eq = N
	er = N
	W = N
	ab = N
	ac = N
	E = N
	F = N
	es = N
	ai = N
	z = N
	A = N
	B = N
B:
	gZ = m.G1
	if gZ == 2 {
		goto C
	}
	d = N
D:
	g6 = m.G1
	if g6 == 0 {
		goto E
	}
	a7 = a6
	a8 = eq
	a9 = er
	c = es
F:
	ha = m.G1
	if ha == 0 {
		goto G
	}
	x = a7
	b1 = a8
	ad = a9
H:
	hj = m.G1
	eF = 0
	if base.B2i32(hj == eF)|base.B2i32(d == eF) != 0 {
		goto I
	}
	t = ai
J:
	h0 = m.G1
	if h0 != 0 {
		goto K
	}
	bf = base.B2i32(x == 0)
L:
	h1 = m.G1
	if h1 == 0 {
		goto M
	}
	cb = bf
	bg = ab
	bh = ac
N:
	h3 = m.G1
	if h3 == 0 {
		goto O
	}
	cd = cb
	ce = W
P:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
R:
	h6 = m.G1
	if h6 == 0 {
		goto S
	}
	eT = cd
	eU = ce
T:
	h7 = m.G1
	if h7 == 0 {
		goto U
	}
	ch = eT
	ap = eU
	y = bg
	ci = bh
V:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 2) != 0 {
		goto W
	}
	C = ci
X:
	id = m.G1
	if id == 0 {
		goto Y
	}
	bi = ch
Z:
	ig = m.G1
	if ig == 0 {
		goto aa
	}
	bj = x
	cj = bi
	ck = ad
	bk = E
ab:
	ij = m.G1
	if ij == 0 {
		goto ac
	}
	cm = ck
	cn = F
ad:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 3) != 0 {
		goto ae
	}
af:
	im = m.G1
	if im == 0 {
		goto ag
	}
	eZ = cm
	e0 = cn
ah:
	in = m.G1
	if in == 0 {
		goto ai
	}
	e2 = bj
	e3 = eZ
	e4 = ap
aj:
	e5 = e2
	ag = cj
	cp = e3
	e6 = e4
	bl = bk
	aG = e0
	aH = z
	aI = A
	aJ = B
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = m.G1
	if iq == 0 {
		goto al
	}
	bm = e5
	bn = cp
	at = e6
am:
	is = m.G1
	if at != 0 {
		goto an
	}
	e9 = 1
ao:
	if e9 != 0 {
		goto ap
	}
	fN = bm
	c5 = ag
	c6 = bn
	c7 = at
	c8 = bl
	c9 = aG
	da = aH
	db = aI
	dc = aJ
aq:
	lA = m.G1
	if lA == 0 {
		goto ar
	}
	dd = fN
	de = c5
	df = c6
	dg = c7
	bz = c8
	dh = c9
	di = da
	dj = db
	dk = dc
as:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(d == 11) != 0 {
		goto at
	}
au:
	l8 = m.G1
	if l8 == 0 {
		goto av
	}
	bB = dd
	do = de
	dp = df
	dq = dg
	dr = bz
	ds = dh
	dt = di
	du = dj
	dv = dk
aw:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 12) != 0 {
		goto ax
	}
ay:
	mb = m.G1
	if mb == 0 {
		goto az
	}
	ay = bB
	aP = do
	aQ = dp
	aR = dq
	aS = y
	aT = C
	aU = dr
	aV = ds
	aW = dt
	aX = du
	aY = dv
e:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 13) != 0 {
		goto aA
	}
aB:
	me = m.G1
	if me == 0 {
		goto aC
	}
	fV = ay
	dw = aP
	dx = aQ
	dy = aR
	dz = aS
	dA = aT
	dB = aU
	dC = aV
	dD = t
	dE = aW
	dF = aX
	dG = aY
aD:
	mf = m.G1
	if mf == 0 {
		goto aE
	}
	bC = fV
aF:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(d == 14) != 0 {
		goto aG
	}
aH:
	mj = m.G1
	if mj == 0 {
		goto aI
	}
	fW = bC
	fX = dw
	fY = dx
	fZ = dy
	f0 = dz
	f1 = dA
	f2 = dB
	f3 = dC
	f4 = dD
	f5 = dE
	f6 = dF
	f7 = dG
aJ:
	mk = m.G1
	if mk == 0 {
		goto aK
	}
	f9 = fX
	ga = f0
	gb = f1
aL:
	aZ = fW
	af = f9
	az = fY
	aA = fZ
	aa = ga
	D = gb
	G = f2
	H = f3
	I = f4
	J = f5
	K = f6
	L = f7
c:
	ml = m.G1
	if ml == 0 {
		goto aM
	}
	bD = aZ
aN:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(d == 15) != 0 {
		goto aO
	}
	v = bD
aP:
	mY = m.G1
	if mY == 0 {
		goto aQ
	}
	w = az
	bF = aA
aR:
	m1 = m.G1
	if m1 == 0 {
		goto aS
	}
	dP = bF
aT:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(d == 16) != 0 {
		goto aU
	}
aV:
	dQ = dP
j:
	m4 = m.G1
	if m4 == 0 {
		goto aW
	}
	bG = dQ
	an = aa
aX:
	m5 = m.G1
	if m5 == 0 {
		goto aY
	}
	dT = bG
aZ:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 17) != 0 {
		goto a0
	}
a1:
	dU = dT
k:
	m8 = m.G1
	if m8 == 0 {
		goto a2
	}
	bH = af
	bI = dU
a3:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
a5:
	nD = m.G1
	if nD == 0 {
		goto a6
	}
	a2 = bH
	bL = bI
a7:
	nF = m.G1
	if nF == 0 {
		goto a8
	}
	dX = bL
a9:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 19) != 0 {
		goto ba
	}
bb:
	bM = dX
l:
	nI = m.G1
	if nI != 0 {
		goto bc
	}
	bN = base.B2i32(D == 0)
bd:
	nJ = m.G1
	if nJ == 0 {
		goto be
	}
	a3 = bN
	bO = bM
	a4 = an
bf:
	nK = m.G1
	if nK == 0 {
		goto bg
	}
	d0 = bO
bh:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 20) != 0 {
		goto bi
	}
bj:
	nN = m.G1
	if nN == 0 {
		goto bk
	}
	gu = a3
bl:
	aB = gu
	bP = d0
m:
	nP = m.G1
	if nP == 0 {
		goto bm
	}
	d1 = aB
	d2 = bP
	a5 = a4
bn:
	nS = m.G1
	if nS != 0 {
		goto bo
	}
	aC = w + 16
bp:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(d == 21) != 0 {
		goto bq
	}
	bV = d2
br:
	oA = m.G1
	if oA != 0 {
		goto bs
	}
	bW = c + 15
bt:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(d == 22) != 0 {
		goto bu
	}
	as = bW
bv:
	oE = m.G1
	if oE == 0 {
		goto bw
	}
	bX = bV
bx:
	oF = m.G1
	if oF == 0 {
		goto by
	}
bz:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(d == 23) != 0 {
		goto bA
	}
f:
	oI = m.G1
	if oI == 0 {
		goto bB
	}
bC:
	gD = as
	gE = bX
	gF = a5
	gG = aC
bD:
	oK = m.G1
	if oK == 0 {
		goto bE
	}
	ec = v
	ed = gD
	ee = w
	ef = gE
	eg = gF
	eh = gG
	ei = G
	ej = H
	ek = c
	el = I
	em = J
	en = K
	eo = L
n:
	oL = m.G1
	if oL == 0 {
		goto bF
	}
	ep = ec
bG:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(d == 24) != 0 {
		goto bH
	}
bI:
	oP = m.G1
	if oP == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 52
	gL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(O)))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gR = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gT = *(*int32)(unsafe.Add(a, uint32(O)+32))
	gU = *(*int32)(unsafe.Add(a, uint32(O)+36))
	gV = *(*int32)(unsafe.Add(a, uint32(O)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(O)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(O)+48))
	gY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a6 = gM
	eq = gY
	er = gN
	W = gO
	ab = gP
	ac = gQ
	E = gR
	F = gS
	es = gT
	ai = gU
	z = gV
	A = gW
	B = gX
	goto B
a:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = s
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = r
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 52
	m.StepsLeft = b
	return 0
C:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	d = g5
	goto D
E:
	g7 = m.G0
	et = 16
	eu = g7 - et
	m.G0 = eu
	ev = a6 + 20
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+et))))
	if g8&1 == 0 {
		goto bK
	}
	bY = ev
bL:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	a7 = ew
	a8 = ew & 1024
	a9 = bY
	c = eu
	goto F
bK:
	g9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	bY = g9
	goto bL
G:
	if a8 != 0 {
		fV = a7
		dw = a8
		dx = a9
		dy = W
		dz = ab
		dA = ac
		dB = E
		dC = F
		dD = ai
		dE = z
		dF = A
		dG = B
		goto aD
	}
	ex = a7
	X = a9
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = ex & 255
	ey = base.B2i32(aD == 3)
	if aD == 3 {
		goto bN
	}
	switch aD {
	case 0:
		goto bO
	case 1:
	case 2:
		ec = aD
		ed = ey
		ee = X
		ef = W
		eg = ab
		eh = ac
		ei = E
		ej = F
		ek = c
		el = ai
		em = z
		en = A
		eo = B
		goto n
	default:
		fW = aD
		fX = ey
		fY = X
		fZ = W
		f0 = ab
		f1 = ac
		f2 = E
		f3 = F
		f4 = ai
		f5 = z
		f6 = A
		f7 = B
		goto aJ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	eD = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	eE = base.B2i32(eD != 2797)
	if eD != 2797 {
		ec = b0
		ed = eE
		ee = X
		ef = W
		eg = ab
		eh = ac
		ei = E
		ej = F
		ek = c
		el = ai
		em = z
		en = A
		eo = B
		goto n
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	x = hi
	b1 = eE
	ad = X
	goto H
bN:
	ez = *(*int32)(unsafe.Add(a, uint32(X+4)))
	eA = ez + 20
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ez+16))))
	if hb&1 == 0 {
		goto bP
	}
	bZ = eA
bQ:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ex = hd
	X = bZ
	goto bM
bP:
	hc = *(*int32)(unsafe.Add(a, uint32(eA)))
	bZ = hc
	goto bQ
bO:
	eB = 4
	he = *(*int32)(unsafe.Add(a, uint32(X+eB)))
	hf = *(*int32)(unsafe.Add(a, uint32(X+12)))
	hg = *(*int32)(unsafe.Add(a, uint32(X+8)))
	eC = hg + eB
	hh = *(*int32)(unsafe.Add(a, uint32(eC)))
	aZ = eC
	af = hh
	az = X
	aA = W
	aa = he
	D = hf
	G = E
	H = F
	I = ai
	J = z
	K = A
	L = B
	goto c
I:
	eG = 0
	hk = m.G1
	if hk == 2 {
		goto bR
	}
	ba = 16912560
	ao = 12
	eH = eG
bS:
	hs = m.G1
	if hs == 2 {
		goto bT
	}
	bb = eG
bU:
	hz = m.G1
	if hz == 0 {
		goto bV
	}
	P = eH
bW:
	hB = m.G1
	if hB == 0 {
		goto bX
	}
	b4 = ba
bY:
	hC = m.G1
	eJ = 0
	if base.B2i32(hC == eJ)|base.B2i32(bb == eJ) != 0 {
		goto bZ
	}
b0:
	hE = m.G1
	if hE == 0 {
		goto b1
	}
	bc = b4
o:
	hF = m.G1
	if hF == 0 {
		goto b2
	}
	bd = bc
b3:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bb == 1) != 0 {
		goto b4
	}
	b5 = bd
b5:
	hL = m.G1
	if hL == 0 {
		goto b6
	}
	be = b5
	b6 = ao
b7:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bb == 2) != 0 {
		goto b8
	}
	eL = be
b9:
	hP = m.G1
	if hP == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hZ = m.G1
	if hZ == 1 {
		e = x
		f = b1
		g = ad
		h = W
		i = ab
		j = ac
		k = E
		l = F
		n = c
		o = ai
		p = z
		q = A
		r = B
		s = 0
		goto a
	}
	t = eM
	goto J
bR:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(b2)))
	hq = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ba = hp
	ao = hr
	eH = hq
	goto bS
g:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = b9
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = P
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 12
	eM = 0
	goto p
bT:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bb = hy
	goto bU
bV:
	hA = m.G0
	b3 = hA - 32
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 1610612736
	P = b3
	goto bW
bX:
	if ba != 0 {
		bc = ba
		goto o
	}
	eI = 16974672
	if ao == 0 {
		bc = eI
		goto o
	}
	b4 = eI
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		b7 = b4
		b8 = ao
		b9 = 0
		goto g
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ao
	hG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hG
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+30)) = uint16(hH)
	bd = P + 4
	goto b3
b4:
	m.StepsLeft = b - 1
	hJ = Fn5803(m, bd)
	a = m.M
	b = m.StepsLeft
	eK = 1
	hK = m.G1
	if hK == eK {
		b7 = bd
		b8 = ao
		b9 = eK
		goto g
	}
	b5 = hJ
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = b5
	be = P + 4
	b6 = P + 30
	goto b7
b8:
	m.StepsLeft = b - 1
	hN = Fn5787(m, 18651696, be, b6)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		b7 = be
		b8 = b6
		b9 = 2
		goto g
	}
	eL = hN
	goto b9
ca:
	m.G0 = P + 32
	eM = eL
	goto p
K:
	bf = b1
	goto L
M:
	if bf != 0 {
		ay = x
		aP = bf
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eN = x & 3
	if eN != 0 {
		ay = x
		aP = eN
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	h2 = base.B2i32(eO&31 != 12)
	if eO&31 != 12 {
		ay = x
		aP = h2
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eQ = eP & -2
	cb = eQ
	bg = eP
	bh = eQ
	goto N
O:
	aE = cb
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = base.B2i32(aE == 17995360)
	if aE == 17995360 {
		eT = aE
		eU = eR
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if cc != 0 {
		aE = cc
		goto cb
	}
	cd = cc
	ce = eR
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2295(m, bh, 17995360)
	a = m.M
	b = m.StepsLeft
	eS = 1
	h5 = m.G1
	if h5 == eS {
		e = x
		f = cd
		g = ad
		h = ce
		i = bg
		j = bh
		k = E
		l = F
		n = c
		o = t
		p = z
		q = A
		r = B
		s = eS
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cf = x + 20
	eV = bg & 1
	if eV == 0 {
		goto cc
	}
	cg = cf
cd:
	h9 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ap = cf
	y = h9
	ci = eV
	goto V
cc:
	h8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = h8
	goto cd
W:
	m.StepsLeft = b - 1
	ib = Fn4705(m, x)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		e = x
		f = ch
		g = ad
		h = ap
		i = y
		j = ci
		k = E
		l = F
		n = c
		o = t
		p = z
		q = A
		r = B
		s = 2
		goto a
	}
	C = ib
	goto X
Y:
	ie = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = base.B2i32(ie&31 != 12)
	goto Z
aa:
	if bi != 0 {
		bB = x
		do = bi
		dp = ad
		dq = ap
		dr = E
		ds = F
		dt = z
		du = A
		dv = B
		goto aw
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+4)))
	eW = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eX = eW & -2
	bj = eW
	cj = ii
	ck = eX
	bk = eX
	goto ab
ac:
	aF = ck
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = base.B2i32(aF == 17995360)
	if aF == 17995360 {
		eZ = aF
		e0 = eY
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if cl != 0 {
		aF = cl
		goto ce
	}
	cm = cl
	cn = eY
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2295(m, bk, 17995360)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		e = bj
		f = cj
		g = cm
		h = ap
		i = y
		j = C
		k = bk
		l = cn
		n = c
		o = t
		p = z
		q = A
		r = B
		s = 3
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if bj&1 == 0 {
		goto cf
	}
	co = ap
cg:
	e1 = co + 16
	ip = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = e1
	e3 = ip
	e4 = co
	goto aj
cf:
	io = *(*int32)(unsafe.Add(a, uint32(ap)))
	co = io
	goto cg
al:
	e7 = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	e8 = ir & 15
	bm = e8
	bn = e7
	at = base.B2i32(e8 == 6)
	goto am
an:
	e9 = is
	goto ao
ap:
	it = m.G1
	if it|bm == 0 {
		goto ch
	}
	cs = bm
	ct = bn
ci:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 4) != 0 {
		goto cj
	}
	fv = ct
ck:
	fw = cs
	S = fv
cl:
	jI = m.G1
	if jI == 0 {
		goto cm
	}
	bs = fw
	aq = bl
cn:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 5) != 0 {
		goto co
	}
	aj = at
cp:
	jN = m.G1
	if jN == 0 {
		goto cq
	}
	aM = bs
	cL = ag
	ah = aG
	T = aH
	U = aI
	V = aJ
cr:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(d == 6) != 0 {
		goto cs
	}
	u = cL
ct:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 7) != 0 {
		goto cu
	}
cv:
	kR = m.G1
	if kR == 0 {
		goto cw
	}
	bv = aM
	ak = aj
	al = aq
	am = ah
cx:
	kU = m.G1
	if kU == 0 {
		goto cy
	}
	cU = bv
cz:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 8) != 0 {
		goto cA
	}
cB:
	cV = cU
q:
	kX = m.G1
	if kX != 0 {
		goto cC
	}
	bw = u + 4
cD:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 9) != 0 {
		goto cE
	}
	Z = S
cF:
	lv = m.G1
	if lv == 0 {
		goto cG
	}
	by = bw
cH:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 10) != 0 {
		goto cI
	}
cJ:
	lz = m.G1
	if lz == 0 {
		aZ = by
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	fN = by
	c5 = u
	c6 = Z
	c7 = ak
	c8 = al
	c9 = am
	da = T
	db = U
	dc = V
	goto aq
ch:
	cq = bn + 12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr != 0 {
		fw = cq
		S = cr
		goto cl
	}
	cs = cq
	ct = cr
	goto ci
cj:
	au = 0
	iv = m.G1
	if iv == 2 {
		goto cK
	}
	fa = au
	fb = au
	fc = au
	fd = au
	cu = au
cL:
	iF = m.G1
	if iF == 2 {
		goto cM
	}
	bo = au
cN:
	iM = m.G1
	if iM == 0 {
		goto cO
	}
	cx = fa
	ae = fb
	cy = fc
	bp = fd
cP:
	iP = m.G1
	fe = 0
	if base.B2i32(iP == fe)|base.B2i32(bo == fe) != 0 {
		goto cQ
	}
	Y = cx
cR:
	jk = m.G1
	if jk != 0 {
		goto cS
	}
	br = base.B2i32(ae == 0)
cT:
	jl = m.G1
	if jl == 0 {
		goto cU
	}
cV:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(bo == 1) != 0 {
		goto cW
	}
cX:
	jo = m.G1
	if jo == 0 {
		cE = ae
		goto r
	}
cY:
	jp = m.G1
	if jp == 0 {
		goto cZ
	}
	fm = ae
c0:
	cE = fm
r:
	jq = m.G1
	jr = m.G1
	if jr != 0 {
		goto c1
	}
	js = 2
	*(*uint8)(unsafe.Add(a, uint32(Y+16))) = uint8(js)
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fn
	jt = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	fo = *(*int32)(unsafe.Add(a, uint32(jt+156)))
	cF = fo
	fp = base.B2i32(fo == fn)
c2:
	if fp != 0 {
		goto c3
	}
	fq = 1
c4:
	if fq != 0 {
		goto c5
	}
	ft = Y
c6:
	jx = m.G1
	if jx == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jH = m.G1
	if jH == 1 {
		e = cs
		f = ag
		g = ct
		h = at
		i = y
		j = C
		k = bl
		l = aG
		n = c
		o = t
		p = aH
		q = aI
		r = aJ
		s = 4
		goto a
	}
	fv = fu
	goto ck
cK:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 20
	iz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	iB = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	iE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fa = iA
	fb = iE
	fc = iB
	fd = iC
	cu = iD
	goto cL
h:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = cK
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cJ
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	fu = 0
	goto s
cM:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	bo = iL
	goto cN
cO:
	iN = m.G0
	cv = iN - 16
	m.G0 = cv
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = cw
	iO = *(*int32)(unsafe.Add(a, _consts[21]))
	cx = cw
	ae = iO
	cy = cv
	bp = cw
	goto cP
cQ:
	ff = 2
	iQ = m.G1
	if iQ == ff {
		goto c8
	}
	cA = 1
	cB = ff
	cC = 20
c9:
	iY = m.G1
	if iY == 2 {
		goto da
	}
	fg = 0
db:
	i5 = m.G1
	if i5 == 0 {
		goto dc
	}
	bq = cA
dd:
	i6 = m.G1
	fh = 0
	if base.B2i32(i6 == fh)|base.B2i32(fg == fh) != 0 {
		goto de
	}
	fi = bq
df:
	i9 = m.G1
	if i9 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jj = m.G1
	if jj == 1 {
		cH = cx
		cI = ae
		cJ = cu
		cK = 0
		goto h
	}
	Y = fj
	goto cR
c8:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(cz)))
	iW = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = iV
	cB = iW
	cC = iX
	goto c9
dh:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = 0
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bq
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cC
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	fj = 0
	goto t
da:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	fg = i4
	goto db
dc:
	bq = cA<<12 | 0 | 26
	goto dd
de:
	m.StepsLeft = b - 1
	i7 = Fn2739(m, cB, bq, cC)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		goto dh
	}
	fi = i7
	goto df
dg:
	fj = fi
	goto t
cS:
	br = cu
	goto cT
cU:
	if br != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = ae
	if ae&3 != 0 {
		cE = ae
		goto r
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2743(m, Y, ae)
	a = m.M
	b = m.StepsLeft
	fk = 1
	jn = m.G1
	if jn == fk {
		cH = Y
		cI = ae
		cJ = br
		cK = fk
		goto h
	}
	goto cX
cZ:
	fl = Y + 8
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = fl
	goto c0
c1:
	cF = cE
	fp = bp
	goto c2
c3:
	fq = jq
	goto c4
c5:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bo == 2) != 0 {
		goto di
	}
	fs = Y
dj:
	ft = fs
	goto c6
di:
	fr = 2
	cG = 0
	m.StepsLeft = b - 1
	jv = Fn6864(m, cF, fr, cG, Y, cG, cG)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		cH = Y
		cI = cF
		cJ = br
		cK = fr
		goto h
	}
	fs = jv
	goto dj
c7:
	m.G0 = cy + 16
	fu = ft
	goto s
cm:
	fx = ag + 16
	jJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	bs = jJ
	aq = fx
	goto cn
co:
	m.StepsLeft = b - 1
	jL = Fn2812(m, bs, 4)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		e = bs
		f = ag
		g = S
		h = at
		i = y
		j = C
		k = aq
		l = aG
		n = c
		o = t
		p = aH
		q = aI
		r = aJ
		s = 5
		goto a
	}
	aj = jL
	goto cp
cq:
	fy = ag + 12
	jO = *(*int32)(unsafe.Add(a, uint32(fy)))
	jP = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	jQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	fz = ag + 4
	jR = *(*int32)(unsafe.Add(a, uint32(fz)))
	aM = jO
	cL = fz
	ah = jR
	T = fy
	U = jP
	V = jQ
	goto cr
cs:
	fA = 0
	jT = m.G1
	if jT == 2 {
		goto dk
	}
	cN = fA
	cO = ah
	cP = 20
dl:
	j1 = m.G1
	if j1 == 2 {
		goto dm
	}
	fB = fA
dn:
	j8 = m.G1
	if j8 == 0 {
		goto do
	}
	bt = cN
dp:
	j9 = m.G1
	fC = 0
	if base.B2i32(j9 == fC)|base.B2i32(fB == fC) != 0 {
		goto dq
	}
	fD = bt
dr:
	kc = m.G1
	if kc == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	km = m.G1
	if km == 1 {
		e = aM
		f = cL
		g = S
		h = aj
		i = y
		j = C
		k = aq
		l = ah
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 6
		goto a
	}
	u = fE
	goto ct
dk:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 12
	jX = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(cM)))
	jZ = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	cN = jY
	cO = jZ
	cP = j0
	goto dl
dt:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bt
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cP
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	fE = 0
	goto u
dm:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fB = j7
	goto dn
do:
	bt = cN<<12 | 0 | 26
	goto dp
dq:
	m.StepsLeft = b - 1
	ka = Fn2739(m, cO, bt, cP)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto dt
	}
	fD = ka
	goto dr
ds:
	fE = fD
	goto u
cu:
	ko = m.G1
	if ko == 2 {
		goto du
	}
	bu = u
dv:
	kv = m.G1
	if kv == 2 {
		goto dw
	}
	fF = 0
dx:
	kC = m.G1
	if kC == 0 {
		goto dy
	}
dz:
	kE = m.G1
	fG = 0
	if base.B2i32(kE == fG)|base.B2i32(fF == fG) != 0 {
		goto dA
	}
b:
	kQ = m.G1
	if kQ == 1 {
		e = aM
		f = u
		g = S
		h = aj
		i = y
		j = C
		k = aq
		l = ah
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 7
		goto a
	}
	goto cv
du:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	bu = ku
	goto dv
dB:
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = 0
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	fH = 4
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + fH
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = bu
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + fH
	goto b
dw:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	fF = kB
	goto dx
dy:
	if ah == 0 {
		goto b
	}
	if bu == ah {
		goto b
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	if kD&2 == 0 {
		goto b
	}
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn2753(m, bu)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto dB
	}
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = V
	*(*int32)(unsafe.Add(a, uint32(u+12))) = aj
	aN = aj + (U - aM)
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = u
	av = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741824 <= uint32(av) {
		dd = aN
		de = u
		df = S
		dg = aj
		bz = av
		dh = ah
		di = T
		dj = U
		dk = V
		goto as
	}
	kS = base.B2i32(av == 0)
	if av == 0 {
		cR = av
		cS = kS
		goto v
	}
	aO = av << 2
	kT = base.B2i32(aO == 0)
	if aO == 0 {
		cR = aO
		cS = kT
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	base.MemoryCopy(m, aj, fI, aO)
	cR = aO
	cS = fI
v:
	fJ = aN - 8
	*(*int32)(unsafe.Add(a, uint32(fJ))) = S
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = u
	bv = base.B2i32(S == 0)
	ak = fJ
	al = cR
	am = cS
	goto cx
cy:
	if bv != 0 {
		cV = bv
		goto q
	}
	cT = S & 3
	if cT != 0 {
		cV = cT
		goto q
	}
	cU = cT
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn2743(m, u, S)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		e = cU
		f = u
		g = S
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 8
		goto a
	}
	goto cB
cC:
	bw = cV
	goto cD
cE:
	cW = 2
	cX = 0
	kZ = m.G1
	if kZ == cW {
		goto dC
	}
	bx = cW
	cY = t
	cZ = t
	c0 = cW
	c1 = cX
	c2 = cX
dD:
	la = m.G1
	lb = m.G1
	if lb == 2 {
		goto dE
	}
	fK = cX
dF:
	if base.B2i32(la == 0)|base.B2i32(fK == 0) != 0 {
		goto dG
	}
	fL = bx
dH:
	lk = m.G1
	if lk == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lu = m.G1
	if lu == 1 {
		e = bw
		f = u
		g = S
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 9
		goto a
	}
	Z = fM
	goto cF
dC:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 24
	k3 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bx = k4
	cY = k5
	cZ = k6
	c0 = k7
	c1 = k8
	c2 = k9
	goto dD
dJ:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = c3
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = c2
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 24
	fM = 0
	goto w
dE:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	fK = lh
	goto dF
dG:
	c3 = 0
	m.StepsLeft = b - 1
	li = Fn3930(m, bx, cY, cZ, c0, c3, c1, c3, c2, 18617928, 2)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto dJ
	}
	fL = li
	goto dH
dI:
	fM = fL
	goto w
cG:
	*(*int32)(unsafe.Add(a, uint32(bw))) = Z
	lw = base.B2i32(Z == 0)
	if Z == 0 {
		aZ = lw
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	c4 = Z & 3
	if c4 != 0 {
		aZ = c4
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	by = c4
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn2743(m, u, Z)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = by
		f = u
		g = Z
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 10
		goto a
	}
	goto cJ
ar:
	fO = c6 + 8
	lB = *(*int32)(unsafe.Add(a, uint32(fO)))
	e5 = fO
	ag = c5
	cp = lB
	e6 = c7
	bl = c8
	aG = c9
	aH = da
	aI = db
	aJ = dc
	goto ak
at:
	fP = 0
	lD = m.G1
	if lD == 2 {
		goto dK
	}
	dl = 4
	fR = fP
dL:
	lK = m.G1
	if lK == 2 {
		goto dM
	}
	fS = fP
dN:
	lR = m.G1
	if lR == 0 {
		goto dO
	}
	dm = dl
	dn = fR
dP:
	lU = m.G1
	fT = 0
	if base.B2i32(lU == fT)|base.B2i32(fS == fT) != 0 {
		goto dQ
	}
dR:
	lW = m.G1
	if lW == 0 {
		goto dS
	}
dT:
	l7 = m.G1
	if l7 == 1 {
		e = dd
		f = de
		g = df
		h = dg
		i = y
		j = C
		k = bz
		l = dh
		n = c
		o = t
		p = di
		q = dj
		r = dk
		s = 11
		goto a
	}
	goto au
dK:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 8
	lH = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(fQ)))
	lJ = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	dl = lI
	fR = lJ
	goto dL
dU:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l2 + 4
	l3 = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = dm
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = dn
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 8
	goto dT
dM:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	fS = lQ
	goto dN
dO:
	lS = m.G0
	bA = lS - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA))) = dl
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bz
	lT = *(*int32)(unsafe.Add(a, _consts[3]))
	dm = lT
	dn = bA
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn2269(m, dm, 16928276, dn)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		goto dU
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn2296(m, bB, 16871837)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		e = bB
		f = do
		g = dp
		h = dq
		i = y
		j = C
		k = dr
		l = ds
		n = c
		o = t
		p = dt
		q = du
		r = dv
		s = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn2296(m, ay, 16871837)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		e = ay
		f = aP
		g = aQ
		h = aR
		i = aS
		j = aT
		k = aU
		l = aV
		n = c
		o = t
		p = aW
		q = aX
		r = aY
		s = 13
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	mg = *(*int32)(unsafe.Add(a, _consts[3]))
	bC = mg
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2269(m, bC, 16883992, 0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		e = bC
		f = dw
		g = dx
		h = dy
		i = dz
		j = dA
		k = dB
		l = dC
		n = c
		o = dD
		p = dE
		q = dF
		r = dG
		s = 14
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	f8 = 0
	f9 = f8
	ga = 10
	gb = f8
	goto aL
aM:
	mm = *(*int32)(unsafe.Add(a, _consts[22]))
	bD = mm
	goto aN
aO:
	dH = 0
	mo = m.G1
	if mo == 2 {
		goto dV
	}
	dI = bD
	dJ = 28
	bE = 17995296
	gc = dH
	gd = dH
dW:
	my = m.G1
	if my == 2 {
		goto dX
	}
	ge = dH
dY:
	mF = m.G1
	if mF == 0 {
		goto dZ
	}
	dL = gc
	dM = gd
d0:
	mK = m.G1
	gg = 0
	if base.B2i32(mK == gg)|base.B2i32(ge == gg) != 0 {
		goto d1
	}
	gh = bE
d2:
	mN = m.G1
	if mN == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mX = m.G1
	if mX == 1 {
		e = bD
		f = af
		g = az
		h = aA
		i = aa
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 15
		goto a
	}
	v = gi
	goto aP
dV:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 20
	ms = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(a0)))
	mu = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	dI = mt
	dJ = mu
	bE = mv
	gc = mx
	gd = mw
	goto dW
d4:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = 0
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dL
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 20
	gi = 0
	goto x
dX:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	ge = mE
	goto dY
dZ:
	mG = m.G0
	dK = mG - 16
	m.G0 = dK
	gf = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = gf
	mH = *(*int32)(unsafe.Add(a, uint32(gf+28)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH+12)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI+328)))
	dL = mJ
	dM = dK
	goto d0
d1:
	m.StepsLeft = b - 1
	mL = Fn2750(m, dL, dI, dJ, bE)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		goto d4
	}
	gh = mL
	goto d2
d3:
	m.G0 = dM + 16
	gi = gh
	goto x
aQ:
	gj = v + 20
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if mZ&1 == 0 {
		goto d5
	}
	dN = gj
d6:
	*(*int32)(unsafe.Add(a, uint32(dN+4))) = aa
	w = dN
	bF = base.B2i32(aa == 0)
	goto aR
d5:
	m0 = *(*int32)(unsafe.Add(a, uint32(gj)))
	dN = m0
	goto d6
aS:
	if bF != 0 {
		dQ = bF
		goto j
	}
	dO = aa & 3
	if dO != 0 {
		dQ = dO
		goto j
	}
	dP = dO
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2743(m, v, aa)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		e = v
		f = af
		g = w
		h = dP
		i = aa
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 16
		goto a
	}
	goto aV
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(af+4)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dR
	bG = base.B2i32(dR == 0)
	an = dR
	goto aX
aY:
	if bG != 0 {
		dU = bG
		goto k
	}
	dS = an & 3
	if dS != 0 {
		dU = dS
		goto k
	}
	dT = dS
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2743(m, v, an)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		e = v
		f = af
		g = w
		h = dT
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 17
		goto a
	}
	goto a1
a2:
	gk = af + 8
	m9 = *(*int32)(unsafe.Add(a, uint32(gk)))
	bH = gk
	bI = m9
	goto a3
a4:
	nb = m.G1
	if nb == 2 {
		goto d7
	}
	dV = v
	bJ = bI
d8:
	ni = m.G1
	if ni == 2 {
		goto d9
	}
	gm = 0
ea:
	np = m.G1
	if np == 0 {
		goto eb
	}
	gp = w
	bK = bJ
ec:
	nq = m.G1
	if nq == 0 {
		goto ed
	}
ee:
	nr = m.G1
	gq = 0
	if base.B2i32(nr == gq)|base.B2i32(gm == gq) != 0 {
		goto ef
	}
d:
	nC = m.G1
	if nC == 1 {
		e = v
		f = bH
		g = w
		h = bI
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 18
		goto a
	}
	goto a5
d7:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 8
	nf = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(gl)))
	nh = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	dV = ng
	bJ = nh
	goto d8
eg:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dV
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = bK
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 8
	goto d
d9:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	gm = no
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = bJ
	gn = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	gp = base.B2i32(gn == 0)
	bK = gn
	goto ec
ed:
	if gp != 0 {
		goto d
	}
	if bK&3 != 0 {
		goto d
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn2743(m, dV, bK)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		goto eg
	}
	goto d
a6:
	nE = *(*int32)(unsafe.Add(a, uint32(bH)))
	gs = *(*int32)(unsafe.Add(a, uint32(nE+4)))
	a2 = gs
	bL = base.B2i32(gs == 0)
	goto a7
a8:
	if bL != 0 {
		bM = bL
		goto l
	}
	dW = a2 & 3
	if dW != 0 {
		bM = dW
		goto l
	}
	dX = dW
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2743(m, v, a2)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		e = v
		f = a2
		g = w
		h = dX
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 19
		goto a
	}
	goto bb
bc:
	bN = a2
	goto bd
be:
	if bN != 0 {
		d1 = bN
		d2 = bM
		a5 = an
		goto bn
	}
	gt = *(*int32)(unsafe.Add(a, uint32(D+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(gt+28)))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = dY
	a3 = gt
	bO = base.B2i32(dY == 0)
	a4 = dY
	goto bf
bg:
	if bO != 0 {
		aB = a3
		bP = bO
		goto m
	}
	dZ = a4 & 3
	if dZ != 0 {
		aB = a3
		bP = dZ
		goto m
	}
	d0 = dZ
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2743(m, v, a4)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		e = v
		f = a3
		g = w
		h = d0
		i = a4
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 20
		goto a
	}
	goto bj
bk:
	nO = *(*int32)(unsafe.Add(a, uint32(D+4)))
	gu = nO
	goto bl
bm:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aB+84))))
	nQ = *(*int32)(unsafe.Add(a, uint32(aB+36)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = nQ
	nR = int32(uint32(gv)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(w+24))) = uint8(nR)
	gD = aB
	gE = bP
	gF = gv
	gG = D
	goto bD
bo:
	aC = D
	goto bp
bq:
	gw = 0
	nU = m.G1
	if nU == 2 {
		goto eh
	}
	bQ = 16934480
	ar = 9
	gx = gw
ei:
	n2 = m.G1
	if n2 == 2 {
		goto ej
	}
	bR = gw
ek:
	n9 = m.G1
	if n9 == 0 {
		goto el
	}
	Q = gx
em:
	ob = m.G1
	if ob == 0 {
		goto en
	}
	d5 = bQ
eo:
	oc = m.G1
	gz = 0
	if base.B2i32(oc == gz)|base.B2i32(bR == gz) != 0 {
		goto ep
	}
eq:
	oe = m.G1
	if oe == 0 {
		goto er
	}
	bS = d5
y:
	of = m.G1
	if of == 0 {
		goto es
	}
	bT = bS
et:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(bR == 1) != 0 {
		goto eu
	}
	d6 = bT
ev:
	ol = m.G1
	if ol == 0 {
		goto ew
	}
	bU = d6
	d7 = ar
ex:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(bR == 2) != 0 {
		goto ey
	}
	gB = bU
ez:
	op = m.G1
	if op == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oz = m.G1
	if oz == 1 {
		e = v
		f = d1
		g = w
		h = d2
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 21
		goto a
	}
	bV = gC
	goto br
eh:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 12
	nY = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	n0 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	bQ = nZ
	ar = n1
	gx = n0
	goto ei
i:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ea
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = d8
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = Q
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 12
	gC = 0
	goto z
ej:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	bR = n8
	goto ek
el:
	oa = m.G0
	d4 = oa - 32
	m.G0 = d4
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = 1610612736
	Q = d4
	goto em
en:
	if bQ != 0 {
		bS = bQ
		goto y
	}
	gy = 16974672
	if ar == 0 {
		bS = gy
		goto y
	}
	d5 = gy
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		d8 = d5
		d9 = ar
		ea = 0
		goto i
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ar
	og = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = og
	oh = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+30)) = uint16(oh)
	bT = Q + 4
	goto et
eu:
	m.StepsLeft = b - 1
	oj = Fn5803(m, bT)
	a = m.M
	b = m.StepsLeft
	gA = 1
	ok = m.G1
	if ok == gA {
		d8 = bT
		d9 = ar
		ea = gA
		goto i
	}
	d6 = oj
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = d6
	bU = Q + 4
	d7 = Q + 30
	goto ex
ey:
	m.StepsLeft = b - 1
	on = Fn5787(m, 18651696, bU, d7)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		d8 = bU
		d9 = d7
		ea = 2
		goto i
	}
	gB = on
	goto ez
eA:
	m.G0 = Q + 32
	gC = gB
	goto z
bs:
	bW = d1
	goto bt
bu:
	m.StepsLeft = b - 1
	oC = Fn3922(m, bV, 2, bW)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		e = v
		f = bW
		g = w
		h = bV
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 22
		goto a
	}
	as = oC
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	bX = base.B2i32(as == 0)
	goto bx
by:
	if bX != 0 {
		goto f
	}
	if as&3 != 0 {
		goto f
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2743(m, v, as)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		e = v
		f = as
		g = w
		h = bX
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 23
		goto a
	}
	goto f
bB:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = 1
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(w+24))) = uint8(oJ)
	goto bC
bE:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
bF:
	oM = *(*int32)(unsafe.Add(a, _consts[3]))
	ep = oM
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2269(m, ep, 16883925, 0)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		e = ep
		f = ed
		g = ee
		h = ef
		i = eg
		j = eh
		k = ei
		l = ej
		n = ek
		o = el
		p = em
		q = en
		r = eo
		s = 24
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5274(m *base.Module, l0 int32, l1 int32) int32 {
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
	iG = Fn4370(m, ac, 7, 16780906, 3361)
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
	a8 = 16940349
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
	jG = Fn5826(m, cC, a8, cB, eK)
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
	jU = *(*int32)(unsafe.Add(a, _consts[23]))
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
	kc = Fn4360(m, a9, cG, cH, eO)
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
	kv = Fn4369(m, t, 6, 16821413, 16821150)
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
	kF = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(kF) <= uint32(bc) {
		cR = aK
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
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
	k3 = Fn4368(m, be, 5, 16845228, 3377)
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
	li = Fn5257(m, aL)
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
	ll = *(*int32)(unsafe.Add(a, _consts[23]))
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
	lQ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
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
	lL = Fn2736(m, bl, bi, bj, fc, bk, cZ)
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
	Fn2737(m, ae)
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
	l8 = Fn5244(m, aj, ad, c1, bp, c1, c1)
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
	Fn5245(m, ad, 0, br)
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
	mA = Fn2854(m, c3)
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
	mE = Fn2738(m, by, bx, 5, aO)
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
	mJ = Fn2738(m, bz, bx, 8197, 24)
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
	mN = Fn2890(m, aC, fH)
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
	na = Fn5906(m, s, 16777336)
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
	nf = Fn4369(m, bD, 6, 16821413, 16821150)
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
	nB = Fn1843(m, bH)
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
	Fn2269(m, bK, 16806999, bJ)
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
	n3 = Fn5319(m, bL, -1)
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
	oq = Fn4368(m, aq, 5, 16845228, 3377)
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
	oX = Fn1843(m, bQ)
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
	Fn2269(m, bT, 16806999, bS)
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
	pn = Fn5816(m, bU)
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
	px = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(px) <= uint32(bX) {
		dw = aW
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, _consts[25]))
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
	pV = Fn4368(m, bZ, 5, 16845228, 3377)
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
	qa = Fn5257(m, aX)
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
	qv = Fn1843(m, b3)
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
	qy = Fn1872(m, dC, dE)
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
	q7 = Fn4368(m, ab, 5, 16845228, 3377)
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
	rb = Fn5907(m, dH, b6)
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
	rJ = Fn1872(m, a2, hn)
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
	rP = Fn1872(m, cc, dO)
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
	r3 = *(*int32)(unsafe.Add(a, _consts[23]))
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
	sl = Fn4360(m, cf, dR, dS, hw)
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
	Fn2269(m, cp, 16806999, co)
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
	Fn2269(m, cs, 16806999, cr)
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
	Fn2269(m, cv, 16808292, cu)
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
	Fn2269(m, ed, 16806999, c)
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
func Fn5319(m *base.Module, l0 int32, l1 int32) int32 {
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
	hB = Fn2854(m, cI)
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
	hF = Fn2738(m, bC, bB, 5, a2)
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
	hK = Fn2738(m, bD, bB, 8197, 24)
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
	hO = Fn2890(m, aw, el)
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
	h4 = Fn5839(m, a6, 16912353, 2)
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
	iq = Fn1843(m, bE)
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
	i0 = Fn1843(m, bG)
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
	i3 = Fn1872(m, cU, cW)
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
	eW = *(*int32)(unsafe.Add(a, _consts[27]))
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
	jz = Fn5224(m, Z, aI, c, aH, bO, Y)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	jJ = *(*int32)(unsafe.Add(a, _consts[28]))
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
	jL = Fn5371(m, aL, bQ, aK, Y, c, bR, 0)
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
	Fn5334(m, bh)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c3
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn8128(m, bh)
	a = m.M
	b = m.StepsLeft
	goto c7
av:
	kk = m.G0
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn2269(m, bZ, 16831490, fD)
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
	kV = Fn8120(m, bo)
	a = m.M
	b = m.StepsLeft
	dj = kV
	goto dr
ds:
	m.StepsLeft = b - 1
	kX = Fn5839(m, b0, bo, dj)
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
	le = Fn5839(m, e, b2, fM)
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
	Fn2269(m, b6, 16831490, fS)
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
	lK = Fn8120(m, bp)
	a = m.M
	b = m.StepsLeft
	ds = lK
	goto dM
dN:
	m.StepsLeft = b - 1
	lM = Fn5839(m, b7, bp, ds)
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
	l2 = Fn5839(m, e, 16916452, f0)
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
	l9 = Fn5332(m, f, h, c, g)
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
	Fn5329(m, e, f, N, c, 0, B)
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
	Fn5329(m, e, br, bq, c, 0, B)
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
	mi = Fn5839(m, e, 16974669, f2)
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
	ml = Fn5839(m, e, 16941362, f4)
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
	mp = Fn5839(m, e, 16941362, f5)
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
	ms = *(*int32)(unsafe.Add(a, _consts[29]))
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
	mK = Fn1872(m, bs, ga)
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
	mQ = Fn1872(m, cf, dA)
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
	nm = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	dE = Fn1363(m, nm, dD)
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
	Fn2289(m, 16792301, bu)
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
	nX = Fn6636(m, gw, ck, dK, cj, dI)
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
	n2 = Fn6637(m, dM, bv, dL)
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
	ok = Fn5384(m, c, cn, cm, aa)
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
	oq = Fn5802(m, E, co)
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
	ot = Fn5332(m, f, h, c, g)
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
	Fn5329(m, E, f, U, c, 0, H)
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
	Fn5329(m, E, bw, cr, c, 0, H)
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
	oD = *(*int32)(unsafe.Add(a, _consts[29]))
	cs = oD
	ct = oC
	goto bL
bM:
	gH = 1
	m.StepsLeft = b - 1
	oF = Fn5836(m, E, ct, 16974669, gH, cs)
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
	oI = Fn5839(m, E, ac, ab)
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
	o0 = Fn1843(m, cu)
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
	o3 = Fn1872(m, d0, d2)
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
	ph = *(*int32)(unsafe.Add(a, _consts[31]))
	d3 = ph
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2269(m, d3, 16821399, 0)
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
func Fn5361(m *base.Module, l0 int32, l1 int32) int32 {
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
	fV = Fn5361(m, bh, e)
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
	f3 = Fn5361(m, bj, e)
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
	gd = Fn5377(m, aU, aT, Y)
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
	gn = Fn5377(m, ae, bs, Y)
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
	gz = Fn5361(m, at, by)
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
	gI = Fn5361(m, a1, o)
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
	gU = Fn5361(m, bG, o)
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
	gZ = Fn5361(m, bI, o)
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
	ha = Fn5361(m, a6, aC)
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
	hi = Fn5361(m, bL, bK)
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
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, gD, gE, gF, gG, gH, d, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, h, X, l, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, gX, gY, gZ, g0, g1, g2, g3, t, g4, g5, y int32
	var d2, d3, d4, g6, d5, d6, cf, g7, cg, a4, a5, a6, g8, a7, g9, ha int32
	var hb, hc, hd, he, hf, d7, an, d8, a8, a9, ba, hg, bb, hh, hi, hj int32
	var hk, hl, hm, hn, d9, ch, ho, hp, bc, bd, ea, eb, hq, ao, hr, hs int32
	var ec, ht, ed, hu, hv, ee, hw, ef, hx, hy, eg, hz, ci, hA, hB, eh int32
	var be, ap, aq, hC, hD, hE, ei, hF, ej, ek, el, em, cj, bf, en, hG int32
	var bg, hH, eo, hI, hJ, ck, hK, hL, ep, hM, hN, cl, eq, er, hO, cm int32
	var Y, z, A, k, B, C, D, n, u, p, o, q, hP, bh, hQ, hR int32
	var bi, hS, es, cn, hT, hU, co, hV, cp, E, hW, F, hX, hY, hZ, h0 int32
	var h1, h2, e, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, G, et, H, bj, r, ar, bk, v, bl, as, at, au, av, aw int32
	var ax, ij, ik, il, im, in, io, ip, bm, iq, eu, I, ir, is, cq, J int32
	var cr, ev, ew, ay, it, az, cs, ex, ey, ez, iu, ct, eA, iv, bn, cu int32
	var bo, cv, iw, eB, eC, eD, eE, eF, eG, Z, aA, aB, aC, aD, eH, eI int32
	var eJ, cw, cx, eK, aa, cy, ix, cz, iy, eL, iz, cA, cB, cC, cD, iA int32
	var eM, eN, K, i, eO, aE, eP, L, eQ, iB, eR, iC, w, ab, aF, iD int32
	var eS, eT, ac, eU, eV, bp, cE, iE, eW, eX, iF, iG, bq, iH, eY, cF int32
	var cG, cH, iI, eZ, ad, br, ae, bs, iJ, e0, e1, cI, cJ, cK, cL, cM int32
	var iK, e2, cN, e3, e4, aG, N, cO, aH, aI, O, aJ, iL, iM, bt, e5 int32
	var iN, cP, iO, iP, bu, iQ, e6, bv, iR, bw, e7, e8, e9, iS, cQ, fa int32
	var fb, af, fc, fd, fe, ff, fg, fh, fi, fj, fk, iT, bx, fl, fm, by int32
	var fn, fo, bz, fp, fq, bA, fr, fs, ft, fu, fv, fw, fx, fy, fz, iU int32
	var fA, aK, iV, iW, cR, bB, fB, fC, fD, fE, bC, ag, fF, fG, fH, fI int32
	var fJ, iX, iY, fK, fL, cS, fM, cT, cU, cV, fN, cW, cX, cY, cZ, bD int32
	var iZ, c0, i0, fO, i1, i2, fP, P, Q, fQ, R, fR, aL, fS, c1, i3 int32
	var bE, i4, fT, aM, ah, bF, i5, i6, fU, fV, bG, bH, c2, i7, fW, i8 int32
	var i9, bI, ja, fX, c3, c4, c5, jb, fY, c6, fZ, f0, c7, c8, c9, da int32
	var db, dc, jc, f1, dd, jd, de, je, x, jf, f2, s, jg, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, jh, ji, jj, jk, jl int32
	var jm, f, jn, jo, jp, aN, aO, aP, bJ, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, bK, a0, bL, f3, jq, ai, f4, a1, S, dt, bM, j, bN int32
	var bO, f5, aj, a2, bP, du, dv, dw, jr, f6, f7, bQ, T, js, dx, dy int32
	var f8, jt, f9, ga, gb, gc, gd, bR, ak, al, ge, gf, gg, ju, jv, gh int32
	var jw, U, bS, am, jx, bT, jy, gi, jz, jA, bU, jB, gj, gk, gl, jC int32
	var dz, gm, gn, gp, dA, dB, dC, dD, dE, jD, dF, dG, dH, dI, dJ, dK int32
	var jE, gq, jF, gr, gs, gt, gu, bV, gv, gw, gx, gy, jG, dL, jH, gz int32
	var jI, jJ, gA, dM, jK, jL, jM, bW, V, W, a3, jN, dN, dO, gB, dP int32
	var jO, gC, bX, bY, jP, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, jQ, jR, jS, jT, jU, jV, g, jW, jX, jY int32
	c = 0
	gD = m.G1
	if gD == 2 {
		goto q
	}
	h = l0
	X = l1
	l = l2
	dQ = c
	dR = c
	dS = c
	dT = c
	dU = c
	dV = c
	dW = c
	dX = c
	dY = c
	dZ = c
	d0 = c
	d1 = c
r:
	gX = m.G1
	if gX == 2 {
		goto s
	}
	t = c
t:
	g4 = m.G1
	if g4 == 0 {
		goto u
	}
	cm = X
	Y = dQ
	z = dR
	A = dS
	k = dT
	B = dU
	C = dV
	D = dW
	n = dX
	u = dY
	p = dZ
	o = d0
	q = d1
v:
	hP = m.G1
	if hP == 0 {
		goto w
	}
	bh = cm
x:
	hQ = m.G1
	if hQ == 0 {
		goto y
	}
	bi = bh
z:
	hS = m.G1
	es = 0
	if base.B2i32(hS == es)|base.B2i32(t == es) != 0 {
		goto A
	}
	co = Y
B:
	hV = m.G1
	if hV == 0 {
		bW = h
		V = co
		W = k
		a3 = n
		goto e
	}
	cp = bi
	E = co
h:
	hW = m.G1
	if hW != 0 {
		goto C
	}
	F = k + 92
D:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(t == 1) != 0 {
		goto E
	}
	ai = h
	f4 = F
	a1 = l
	S = E
	dt = z
	bM = A
	j = k
	bN = B
	bO = C
	f5 = D
	aj = n
	a2 = u
	bP = p
	du = o
	dv = t
	dw = q
F:
	jr = m.G1
	if jr == 0 {
		goto G
	}
	bQ = f4
	T = f5
H:
	js = m.G1
	if js == 0 {
		goto I
	}
	ga = bQ
	gb = S
	gc = dt
	gd = bN
J:
	bR = ga
	ak = gb
	al = gc
	ge = bM
	gf = gd
	gg = bO
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = m.G1
	if ju == 0 {
		goto L
	}
	U = ge
	bS = gf
	am = gg
M:
	jx = m.G1
	if jx == 0 {
		goto N
	}
	bT = bS
O:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(dv == 2) != 0 {
		goto P
	}
	bU = ak
Q:
	jB = m.G1
	if bU != 0 {
		goto R
	}
	gj = 1
S:
	if gj == 0 {
		dM = bU
		goto i
	}
	gk = bU
	gl = bT
T:
	jC = m.G1
	if jC == 0 {
		goto U
	}
	dB = bR
	dC = gk
	dD = al
	dE = gl
V:
	jD = m.G1
	if jD == 0 {
		gu = dB
		bV = dC
		gv = dD
		gw = U
		gx = dE
		gy = am
		goto W
	}
	dF = dB
	dG = dC
	dH = dD
	dI = U
	dJ = dE
	dK = am
j:
	jE = m.G1
	if jE == 0 {
		goto X
	}
	gs = dF
	gt = dG
Y:
	gu = gs
	bV = gt
	gv = dH
	gw = dI
	gx = dJ
	gy = dK
W:
	jG = m.G1
	if jG != 0 {
		goto Z
	}
	dL = j + 12
aa:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(dv == 3) != 0 {
		goto ab
	}
	gA = bV
ac:
	dM = gA
i:
	jK = m.G1
	if jK == 0 {
		goto ad
	}
ae:
	bW = ai
	V = dM
	W = j
	a3 = aj
e:
	jN = m.G1
	if jN == 0 {
		goto af
	}
	gC = V
ag:
	bX = gC
	bY = W
f:
	jP = m.G1
	if jP == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 60
	gH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = gI
	X = gW
	l = gJ
	dQ = gK
	dR = gL
	dS = gM
	dT = gN
	dU = gO
	dV = gP
	dW = gQ
	dX = gR
	dY = gS
	dZ = gT
	d0 = gU
	d1 = gV
	goto r
c:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = ce
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ca
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cd
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 60
	m.StepsLeft = b
	return 0
s:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	t = g3
	goto t
u:
	g5 = m.G0
	y = g5 - 96
	m.G0 = y
	d2 = 8
	d3 = *(*int32)(unsafe.Add(a, uint32(l+d2)))
	*(*int32)(unsafe.Add(a, uint32(y)+92)) = 0
	d4 = 4
	g6 = *(*int32)(unsafe.Add(a, uint32(X+d4)))
	d5 = 1
	d6 = g6 & d5
	cf = h + d2
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d4)))
	cg = g7 & d5
	if cg != 0 {
		goto ai
	}
	an = cf
aj:
	d8 = 40
	if d6 != 0 {
		goto ak
	}
	ch = X + 8
al:
	ho = *(*int32)(unsafe.Add(a, uint32(X+d8)))
	hp = *(*int32)(unsafe.Add(a, uint32(h+d8)))
	bc = -32
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = bc + an
	ea = 32
	eb = bd + ea
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ao = bc + ch
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ea))))
	hs = hq & hr
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(hs)
	ec = 33
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ec))))
	ed = bd + ec
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	hv = ht & hu
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(hv)
	ee = 34
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ee))))
	ef = bd + ee
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	hy = hw & hx
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(hy)
	eg = 35
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ao+eg))))
	ci = bd + eg
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	hB = hz & hA
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(hB)
	eh = bc + 4
	if eh != 0 {
		bc = eh
		goto am
	}
	if cf != an {
		goto an
	}
	ek = ci
	el = ao
	em = cf
ao:
	if cg != 0 {
		goto ap
	}
	eq = ek
	er = el
aq:
	hO = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	cm = base.B2i32(hO == 1)
	Y = 0
	z = eq
	A = er
	k = y
	B = em
	C = an
	D = ch
	n = hp
	u = d3
	p = cg
	o = d6
	q = ho
	goto v
ai:
	a4 = -32
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = y + 48 + a4
	a6 = h + a4
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+40))))
	a7 = -1
	g9 = g8 ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+32))) = uint8(g9)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(a6+41))))
	hb = ha ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+33))) = uint8(hb)
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(a6+42))))
	hd = hc ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+34))) = uint8(hd)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(a6+43))))
	hf = he ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+35))) = uint8(hf)
	d7 = a4 + 4
	if d7 != 0 {
		a4 = d7
		goto ar
	}
	an = y + 48
	goto aj
ak:
	a8 = -32
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = y + 16 + a8
	ba = X + a8
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(ba+40))))
	bb = -1
	hh = hg ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+32))) = uint8(hh)
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ba+41))))
	hj = hi ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+33))) = uint8(hj)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ba+42))))
	hl = hk ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+34))) = uint8(hl)
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ba+43))))
	hn = hm ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+35))) = uint8(hn)
	d9 = a8 + 4
	if d9 != 0 {
		a8 = d9
		goto as
	}
	ch = y + 16
	goto al
an:
	be = -32
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = h + be
	aq = be + an
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aq+32))))
	*(*uint8)(unsafe.Add(a, uint32(ap+40))) = uint8(hC)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aq+33))))
	*(*uint8)(unsafe.Add(a, uint32(ap+41))) = uint8(hD)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(aq+34))))
	*(*uint8)(unsafe.Add(a, uint32(ap+42))) = uint8(hE)
	ei = ap + 43
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aq+35))))
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(hF)
	ej = be + 4
	if ej != 0 {
		be = ej
		goto at
	}
	ek = ap
	el = aq
	em = ei
	goto ao
ap:
	cj = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = h + cj
	en = bf + 8
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	bg = -1
	hH = hG ^ bg
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(hH)
	eo = bf + 9
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	hJ = hI ^ bg
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(hJ)
	ck = bf + 10
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	hL = hK ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(hL)
	ep = bf + 11
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	hN = hM ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(hN)
	cl = cj + 4
	if cl != 32 {
		cj = cl
		goto au
	}
	eq = cl
	er = ck
	goto aq
w:
	if cm != 0 {
		bX = Y
		bY = k
		goto f
	}
	bh = base.B2i32(p == 0)
	goto x
y:
	if bh != 0 {
		cp = bh
		E = Y
		goto h
	}
	hR = base.B2i32(o == 0)
	if o == 0 {
		cp = hR
		E = Y
		goto h
	}
	bi = k + 92
	goto z
A:
	cn = 0
	m.StepsLeft = b - 1
	hT = Fn5474(m, u, n, cn, q, cn, bi, l)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bZ = h
		b0 = bi
		b1 = l
		b2 = Y
		b3 = z
		b4 = A
		b5 = k
		b6 = B
		b7 = C
		b8 = D
		b9 = n
		ca = u
		cb = p
		cc = o
		cd = q
		ce = cn
		goto c
	}
	co = hT
	goto B
C:
	F = cp
	goto D
E:
	hY = m.G1
	if hY == 2 {
		goto av
	}
	G = q
	et = c
	H = n
	bj = p
	r = o
	ar = c
	bk = c
	v = F
	bl = c
	as = c
	at = c
	au = c
	av = c
	aw = l
	ax = c
aw:
	ij = m.G1
	if ij == 2 {
		goto ax
	}
	bm = c
ay:
	iq = m.G1
	if iq == 0 {
		goto az
	}
	I = et
aA:
	ir = m.G1
	if ir == 0 {
		goto aB
	}
	eC = G
	eD = I
	eE = H
	eF = bj
	eG = bk
	Z = bl
	aA = as
	aB = at
	aC = au
	aD = ax
aC:
	eH = eC
	eI = eD
	eJ = eE
	cw = eF
	cx = r
	eK = ar
	aa = eG
	cy = av
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = m.G1
	if ix == 0 {
		goto aE
	}
	cA = eH
	cB = eI
	cC = eJ
	cD = eK
aF:
	iA = m.G1
	if iA == 0 {
		goto aG
	}
	eM = cA
	eN = cw
aH:
	K = eM
	i = cB
	eO = cC
	aE = eN
	eP = cx
	L = cD
	eQ = cy
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = m.G1
	if iB == 0 {
		goto aJ
	}
	w = eO
	ab = eP
	aF = eQ
aK:
	iD = m.G1
	if iD == 0 {
		goto aL
	}
	bp = ab
	cE = aF
aM:
	iE = m.G1
	eW = 0
	if base.B2i32(iE == eW)|base.B2i32(bm == eW) != 0 {
		goto aN
	}
	bq = i
aO:
	iH = m.G1
	if bq != 0 {
		goto aP
	}
	eY = 1
aQ:
	if eY == 0 {
		s = bq
		goto a
	}
	cF = bq
	cG = bp
	cH = cE
k:
	iI = m.G1
	if iI != 0 {
		goto aR
	}
	eZ = w + 1
aS:
	ad = eZ
	br = cG
	ae = L
	bs = cH
l:
	iJ = m.G1
	if iJ == 0 {
		goto aT
	}
	e1 = w
aU:
	cI = ad
	cJ = e1
	cK = br
	cL = ae
	cM = bs
aV:
	iK = m.G1
	if iK == 0 {
		goto aW
	}
	e3 = K
	e4 = aE
aX:
	aG = e3
	N = cI
	cO = cJ
	aH = e4
	aI = cK
	O = cL
	aJ = cM
m:
	iL = m.G1
	iM = m.G1
	if iM != 0 {
		goto aY
	}
	bt = base.B2i32(uint32(O) < uint32(N))
aZ:
	if bt != 0 {
		goto a0
	}
	e5 = 1
a1:
	if e5 != 0 {
		goto a2
	}
	bv = N
a3:
	iR = m.G1
	if iR == 0 {
		goto a4
	}
	e8 = bt
	e9 = aa
a5:
	iS = m.G1
	if iS == 0 {
		x = bv
		goto b
	}
	cQ = aG
	fa = bv
	fb = e8
	af = aH
	fc = aI
	fd = O
	fe = e9
	ff = Z
	fg = aA
	fh = aB
	fi = aC
	fj = aJ
	fk = aD
a6:
	iT = m.G1
	if iT == 0 {
		goto a7
	}
	fn = fa
	fo = fb
a8:
	bz = cQ
	fp = fn
	fq = fo
	bA = af
	fr = fc
	fs = fd
	ft = fe
	fu = ff
	fv = fg
	fw = fh
	fx = fi
	fy = fj
	fz = fk
a9:
	iU = m.G1
	if iU == 0 {
		goto ba
	}
	cR = bz
	bB = fp
	fB = fq
	fC = bA
	fD = fr
	fE = fs
	bC = ft
	ag = fu
	fF = fv
	fG = fw
	fH = fx
	fI = fy
	fJ = fz
bb:
	iX = m.G1
	if iX == 0 {
		goto bc
	}
	fL = fB
	cS = fF
	fM = fH
	cT = fJ
bd:
	cU = cR
	cV = bB
	fN = fL
	cW = fC
	cX = fD
	cY = fE
	cZ = fG
	bD = fM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ != 0 {
		goto bf
	}
	c0 = base.B2i32(bC == 0)
bg:
	i0 = m.G1
	if i0 == 0 {
		goto bh
	}
	fP = cU
	P = c0
	Q = cW
	fQ = cX
bi:
	R = fP
	fR = cV
	aL = fQ
	fS = cY
	c1 = cZ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto bk
	}
	aM = fR
	ah = fS
	bF = c1
bl:
	i5 = m.G1
	if i5 == 0 {
		goto bm
	}
	bG = aM
	bH = ah
	c2 = bF
bn:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bm == 2) != 0 {
		goto bo
	}
	bI = bG
bp:
	ja = m.G1
	if bI != 0 {
		goto bq
	}
	fX = 1
br:
	if fX == 0 {
		s = bI
		goto a
	}
	c3 = bI
	c4 = bH
	c5 = c2
bs:
	jb = m.G1
	if jb == 0 {
		goto bt
	}
	fZ = R
	f0 = aL
bu:
	c7 = fZ
	c8 = c3
	c9 = Q
	da = f0
	db = c4
	dc = c5
n:
	jc = m.G1
	if jc == 0 {
		goto bv
	}
	de = c8
bw:
	je = m.G1
	if je == 0 {
		s = de
		goto a
	}
	x = de
b:
	jf = m.G1
	if jf != 0 {
		goto bx
	}
	f2 = 0
by:
	s = f2
a:
	jg = m.G1
	if jg == 0 {
		aN = h
		aO = F
		aP = l
		bJ = E
		aQ = z
		aR = A
		aS = k
		aT = B
		aU = C
		aV = D
		aW = n
		aX = u
		aY = p
		aZ = o
		bK = t
		a0 = q
		bL = s
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f3 = 1
	jq = m.G1
	if jq == f3 {
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = bJ
		b3 = aQ
		b4 = aR
		b5 = aS
		b6 = aT
		b7 = aU
		b8 = aV
		b9 = aW
		ca = aX
		cb = aY
		cc = aZ
		cd = a0
		ce = f3
		goto c
	}
	ai = aN
	f4 = aO
	a1 = aP
	S = bL
	dt = aQ
	bM = aR
	j = aS
	bN = aT
	bO = aU
	f5 = aV
	aj = aW
	a2 = aX
	bP = aY
	du = aZ
	dv = bK
	dw = a0
	goto F
av:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 60
	h2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+44))
	id = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ie = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ig = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = ii
	et = h7
	H = h3
	bj = ih
	r = h4
	ar = h8
	bk = h9
	v = h5
	bl = ia
	as = ib
	at = ic
	au = id
	av = ie
	aw = h6
	ax = ig
	goto aw
g:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = ds
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dl
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dm
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dn
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = do
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dp
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = dr
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 60
	aN = h
	aO = F
	aP = l
	bJ = E
	aQ = z
	aR = A
	aS = k
	aT = B
	aU = C
	aV = D
	aW = n
	aX = u
	aY = p
	aZ = o
	bK = t
	a0 = q
	bL = 0
	goto d
ax:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	bm = ip
	goto ay
az:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	I = eu
	goto aA
aB:
	if H == 0 {
		goto bz
	}
	if G == 0 {
		goto bA
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	cs = *(*int32)(unsafe.Add(a, uint32(az)))
	ex = 0
	ey = base.B2i32(bj == ex)
	if ey == ex {
		goto bB
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	eA = *(*int32)(unsafe.Add(a, uint32(ct)))
	iv = base.B2i32(r == 0)
	if r == 0 {
		cR = az
		bB = ct
		fB = iv
		fC = ey
		fD = r
		fE = ar
		bC = cs
		ag = eA
		fF = as
		fG = at
		fH = au
		fI = av
		fJ = ax
		goto bb
	}
	bn = ct
	cu = az
	bo = eA
	cv = cs
bC:
	iw = base.B2i32(bo == 0)
	if bo == 0 {
		x = bn
		goto b
	}
	eB = 0
	eC = az
	eD = bn
	eE = cu
	eF = iw
	eG = eB
	Z = bo
	aA = cv
	aB = cu + 8
	aC = bn + 4
	aD = base.B2i32(cv <= eB)
	goto aC
bz:
	if bj == 0 {
		s = I
		goto a
	}
	is = base.B2i32(G == 0)
	if G == 0 {
		s = I
		goto a
	}
	m.StepsLeft = b - 1
	cq = Fn8127(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		cQ = G
		fa = I
		fb = is
		af = cq
		fc = r
		fd = ar
		fe = bk
		ff = bl
		fg = as
		fh = at
		fi = au
		fj = av
		fk = ax
		goto a6
	}
	aN = h
	aO = F
	aP = l
	bJ = E
	aQ = z
	aR = A
	aS = k
	aT = B
	aU = C
	aV = D
	aW = n
	aX = u
	aY = p
	aZ = o
	bK = t
	a0 = q
	bL = -5
	goto d
bA:
	if r == 0 {
		x = I
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn8127(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J == 0 {
		aN = h
		aO = F
		aP = l
		bJ = E
		aQ = z
		aR = A
		aS = k
		aT = B
		aU = C
		aV = D
		aW = n
		aX = u
		aY = p
		aZ = o
		bK = t
		a0 = q
		bL = -5
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if cr == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	ev = Fn8127(m, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = ev
	if ev != 0 {
		goto o
	}
	ay = -5
bE:
	it = base.B2i32(ay == 0)
	if ay == 0 {
		bz = H
		fp = ay
		fq = it
		bA = J
		fr = r
		fs = ar
		ft = bk
		fu = bl
		fv = as
		fw = at
		fx = au
		fy = av
		fz = ax
		goto a9
	}
	s = ay
	goto a
o:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(J+4))) = ew
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cr
	ay = ew
	goto bE
bD:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto o
bB:
	if r != 0 {
		x = I
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	iu = *(*int32)(unsafe.Add(a, uint32(ez)))
	bn = az
	cu = ez
	bo = cs
	cv = iu
	goto bC
aE:
	cz = aC + aa<<3
	iy = *(*int32)(unsafe.Add(a, uint32(cz)))
	eL = cz + 4
	iz = *(*int32)(unsafe.Add(a, uint32(eL)))
	cA = cz
	cB = iy
	cC = eL
	cD = iz
	goto aF
aG:
	if aD != 0 {
		aG = cA
		N = cB
		cO = cC
		aH = cw
		aI = cx
		O = cD
		aJ = cy
		goto m
	}
	eM = aB
	eN = aA
	goto aH
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(K-4)))
	iC = *(*int32)(unsafe.Add(a, uint32(K)))
	w = iC
	ab = eR
	aF = base.B2i32(uint32(i) <= uint32(eR))
	goto aK
aL:
	if aF == 0 {
		goto bF
	}
	eT = base.B2i32(uint32(ab) <= uint32(L))
	if eT == 0 {
		goto bG
	}
	ac = ab - 1
	eU = base.B2i32(uint32(w) < uint32(L))
	if eU == 0 {
		goto bH
	}
	eV = base.B2i32(uint32(ac) < uint32(i))
	if uint32(ac) < uint32(i) {
		cF = i
		cG = ac
		cH = eV
		goto k
	}
	bp = ac
	cE = eV
	goto aM
bF:
	eS = base.B2i32(uint32(i) <= uint32(w))
	if uint32(i) <= uint32(w) {
		cF = i
		cG = eS
		cH = aF
		goto k
	}
	cI = i
	cJ = w
	cK = eS
	cL = L
	cM = aF
	goto aV
bG:
	ad = ab
	br = ab
	ae = L
	bs = eT
	goto l
bH:
	ad = i
	br = ac
	ae = ac
	bs = eU
	goto l
aN:
	eX = 1
	m.StepsLeft = b - 1
	iF = Fn5462(m, v, aw, i, bp, eX)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == eX {
		df = K
		dg = i
		dh = w
		di = aE
		dj = bp
		dk = L
		dl = aa
		dm = Z
		dn = aA
		do = aB
		dp = aC
		dq = cE
		dr = aD
		ds = 0
		goto g
	}
	bq = iF
	goto aO
aP:
	eY = iH
	goto aQ
aR:
	eZ = cF
	goto aS
aT:
	e0 = base.B2i32(uint32(ae) < uint32(ad))
	if uint32(ae) < uint32(ad) {
		aG = K
		N = ad
		cO = e0
		aH = aE
		aI = br
		O = ae
		aJ = bs
		goto m
	}
	e1 = e0
	goto aU
aW:
	e2 = K + 8
	cN = aE - 1
	if cN != 0 {
		K = e2
		i = cI
		eO = cJ
		aE = cN
		eP = cK
		L = cL
		eQ = cM
		goto aI
	}
	e3 = e2
	e4 = cN
	goto aX
aY:
	bt = cO
	goto aZ
a0:
	e5 = iL
	goto a1
a2:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bm == 1) != 0 {
		goto bI
	}
	bu = N
bJ:
	iQ = m.G1
	if bu != 0 {
		goto bK
	}
	e6 = 1
bL:
	if e6 == 0 {
		s = bu
		goto a
	}
	bv = bu
	goto a3
bI:
	cP = 1
	m.StepsLeft = b - 1
	iO = Fn5462(m, v, aw, N, O, cP)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == cP {
		df = aG
		dg = N
		dh = bt
		di = aH
		dj = aI
		dk = O
		dl = aa
		dm = Z
		dn = aA
		do = aB
		dp = aC
		dq = aJ
		dr = aD
		ds = cP
		goto g
	}
	bu = iO
	goto bJ
bK:
	e6 = iQ
	goto bL
a4:
	bw = aa + 1
	e7 = base.B2i32(Z != bw)
	if Z != bw {
		eH = aG
		eI = bv
		eJ = e7
		cw = aH
		cx = aI
		eK = O
		aa = bw
		cy = aJ
		goto aD
	}
	e8 = e7
	e9 = bw
	goto a5
a7:
	bx = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	if bx == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	fl = Fn8127(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af))) = fl
	if fl != 0 {
		goto p
	}
	by = -5
bN:
	if by != 0 {
		s = by
		goto a
	}
	fn = by
	fo = bx
	goto a8
p:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(af+4))) = fm
	*(*int32)(unsafe.Add(a, uint32(af+8))) = bx
	by = fm
	goto bN
bM:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto p
ba:
	fA = 4
	aK = *(*int32)(unsafe.Add(a, uint32(bz+fA)))
	*(*int32)(unsafe.Add(a, uint32(bA+fA))) = aK
	if aK == 0 {
		x = aK
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bA)))
	iW = *(*int32)(unsafe.Add(a, uint32(bz)))
	base.MemoryCopy(m, iV, iW, aK)
	x = aK
	goto b
bc:
	iY = base.B2i32(ag == 0)
	if ag == 0 {
		x = bB
		goto b
	}
	fK = 4
	fL = iY
	cS = bB + fK
	fM = 0
	cT = cR + fK
	goto bd
bf:
	c0 = fN
	goto bg
bh:
	if c0 != 0 {
		c7 = cU
		c8 = cV
		c9 = cW
		da = cX
		db = cY
		dc = cZ
		goto n
	}
	fO = cS + bD<<3
	i1 = *(*int32)(unsafe.Add(a, uint32(fO)))
	i2 = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	fP = cT
	P = i2
	Q = i1
	fQ = bC
	goto bi
bk:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	i4 = base.B2i32(uint32(P) < uint32(bE))
	if uint32(P) < uint32(bE) {
		c7 = R
		c8 = bE
		c9 = Q
		da = aL
		db = i4
		dc = c1
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aM = bE
	ah = fT
	bF = base.B2i32(uint32(fT) < uint32(Q))
	goto bl
bm:
	if bF != 0 {
		c3 = aM
		c4 = ah
		c5 = bF
		goto bs
	}
	i6 = base.B2i32(uint32(P) < uint32(ah))
	if uint32(P) < uint32(ah) {
		goto bO
	}
	fU = ah
bP:
	if uint32(aM) < uint32(Q) {
		goto bQ
	}
	fV = aM
bR:
	bG = fV
	bH = fU
	c2 = i6
	goto bn
bO:
	fU = P
	goto bP
bQ:
	fV = Q
	goto bR
bo:
	fW = 1
	m.StepsLeft = b - 1
	i8 = Fn5462(m, v, aw, bG, bH, fW)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == fW {
		df = R
		dg = bG
		dh = P
		di = Q
		dj = aL
		dk = bH
		dl = bC
		dm = ag
		dn = cS
		do = c2
		dp = bD
		dq = fI
		dr = cT
		ds = 2
		goto g
	}
	bI = i8
	goto bp
bq:
	fX = ja
	goto br
bt:
	fY = R + 8
	c6 = aL - 1
	if c6 != 0 {
		R = fY
		fR = c3
		aL = c6
		fS = c4
		c1 = c5
		goto bj
	}
	fZ = fY
	f0 = c6
	goto bu
bv:
	f1 = 0
	dd = bD + 1
	jd = base.B2i32(ag != dd)
	if ag != dd {
		cU = c7
		cV = f1
		fN = jd
		cW = c9
		cX = da
		cY = db
		cZ = dc
		bD = dd
		goto be
	}
	de = f1
	goto bw
bx:
	f2 = x
	goto by
G:
	if bP == 0 {
		bW = ai
		V = S
		W = j
		a3 = aj
		goto e
	}
	if S != 0 {
		bW = ai
		V = S
		W = j
		a3 = aj
		goto e
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bQ = base.B2i32(f7 == f6)
	T = f7
	goto H
I:
	if bQ != 0 {
		dF = bQ
		dG = S
		dH = dt
		dI = bM
		dJ = bN
		dK = bO
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy <= 0 {
		dF = dy
		dG = S
		dH = dx
		dI = bM
		dJ = bN
		dK = bO
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	jt = base.B2i32(1 < f8)
	if 1 < f8 {
		goto bS
	}
	f9 = 128
bT:
	ga = dy
	gb = f9
	gc = dx + 8
	gd = jt
	goto J
bS:
	f9 = 0
	goto bT
L:
	jv = *(*int32)(unsafe.Add(a, uint32(al-4)))
	gh = jv - 1
	jw = *(*int32)(unsafe.Add(a, uint32(al)))
	U = jw
	bS = base.B2i32(uint32(gh) < uint32(ak))
	am = gh
	goto M
N:
	if bS != 0 {
		gk = ak
		gl = bS
		goto T
	}
	bT = j + 12
	goto O
P:
	gi = 1
	m.StepsLeft = b - 1
	jz = Fn5462(m, bT, a1, ak, am, gi)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == gi {
		bZ = ai
		b0 = bR
		b1 = a1
		b2 = ak
		b3 = al
		b4 = U
		b5 = j
		b6 = bT
		b7 = am
		b8 = T
		b9 = aj
		ca = a2
		cb = bP
		cc = du
		cd = dw
		ce = 2
		goto c
	}
	bU = jz
	goto Q
R:
	gj = jB
	goto S
U:
	dz = base.B2i32(U != -1)
	if dz == 0 {
		goto bU
	}
	gm = al + 8
	gn = 1
	gp = U + gn
	dA = bR - gn
	if dA != 0 {
		bR = dA
		ak = gp
		al = gm
		ge = U
		gf = dz
		gg = am
		goto K
	}
	dB = dA
	dC = gp
	dD = gm
	dE = dz
	goto V
bU:
	dM = 0
	goto i
X:
	gq = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	jF = base.B2i32(1 < gq)
	if 1 < gq {
		goto bV
	}
	gr = 128
bW:
	gs = jF
	gt = gr
	goto Y
bV:
	gr = 0
	goto bW
Z:
	dL = gu
	goto aa
ab:
	gz = 1
	m.StepsLeft = b - 1
	jI = Fn5462(m, dL, a1, bV, -1, gz)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == gz {
		bZ = ai
		b0 = dL
		b1 = a1
		b2 = bV
		b3 = gv
		b4 = gw
		b5 = j
		b6 = gx
		b7 = gy
		b8 = T
		b9 = aj
		ca = a2
		cb = bP
		cc = du
		cd = dw
		ce = 3
		goto c
	}
	gA = jI
	goto ac
ad:
	if T != 0 {
		goto bX
	}
bY:
	jM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = jM
	goto ae
bX:
	jL = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn8128(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8128(m, T)
	a = m.M
	b = m.StepsLeft
	goto bY
af:
	dN = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if V != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW+40))) = dN
	dO = 0
	if a3 == dO {
		bX = dO
		bY = W
		goto f
	}
	gB = dO
	dP = a3
b0:
	jO = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.StepsLeft = b - 1
	Fn8128(m, jO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8128(m, dP)
	a = m.M
	b = m.StepsLeft
	gC = gB
	goto ag
bZ:
	if dN != 0 {
		gB = V
		dP = dN
		goto b0
	}
	bX = V
	bY = W
	goto f
ah:
	m.G0 = bY + 96
	m.StepsLeft = b
	return bX
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5805(m, H)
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
	iC = Fn1843(m, H)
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
	iF = Fn1850(m, cE)
	a = m.M
	b = m.StepsLeft
	eH = iF + 12
	iG = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = eH
	eJ = iG
	goto cw
cy:
	m.StepsLeft = b - 1
	Fn5795(m, H, bl, 0, cG)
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
	Fn2269(m, bu, 16934528, eQ)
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
	js = Fn2735(m, bv, eS, 32794, 1610612736, eS, 16)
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
	Fn2745(m)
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
	jx = Fn2867(m, aG)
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
	Fn2269(m, c4, 16928276, c5)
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
	km = *(*int32)(unsafe.Add(a, _consts[31]))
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
	fg = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[32])))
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
		aK = 18650180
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
	fk = 18651740
do:
	aK = fk
	goto d
dm:
	aK = 18650176
	goto d
dl:
	aK = 18650172
	goto d
dn:
	fk = 18650108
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
	Fn2269(m, bD, 16931910, W)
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
	Fn5805(m, I)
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
	kW = Fn1843(m, I)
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
	kZ = Fn1850(m, dt)
	a = m.M
	b = m.StepsLeft
	fH = kZ + 12
	k0 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = fH
	fJ = k0
	goto dJ
dL:
	m.StepsLeft = b - 1
	Fn5795(m, I, bJ, 0, dv)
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
	lk = Fn1843(m, c)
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
	lW = Fn2726(m)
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
	Fn2727(m, dK, 16870788, N)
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
	l4 = Fn2867(m, b4)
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
	Fn2728(m)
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
	mx = Fn1843(m, c)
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
	mF = Fn2883(m, a1, ca, cb)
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
	mQ = Fn4234(m, av, 511)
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
	mV = Fn4175(m, af)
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
	Fn2269(m, ci, 16846775, 0)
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
	Fn2289(m, 16877064, 0)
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
	ni = Fn1843(m, c)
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
	ny = Fn4175(m, V)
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
	Fn2289(m, 16877064, 0)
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
	Fn2888(m, nM)
	a = m.M
	b = m.StepsLeft
F:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
}
func Fn5922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	iq = *(*int32)(unsafe.Add(a, _consts[33]))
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
	it = Fn6212(m, 16884883, 4)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = c4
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
	iz = Fn4368(m, T, 5, 16845228, 3377)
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
	iD = Fn1877(m, q, bb)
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
	iJ = Fn1843(m, q)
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
	iS = Fn5814(m, bh, bi, bj)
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
	i1 = Fn1843(m, F)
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
	ja = Fn5814(m, bq, bp, br)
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
	jq = Fn5801(m, bu, bv, fE, E)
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
	ka = Fn5880(m, bG)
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
	Fn5884(m, bH)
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
	kl = Fn1558(m, bJ, bI, bK, 0, au, 7)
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
	Fn1563(m, bL)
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
	k0 = Fn5880(m, bW)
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
	Fn5884(m, bX)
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
	lb = Fn1558(m, bZ, bY, b0, 0, ax, 7)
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
	Fn1563(m, b1)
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
	lx = *(*int32)(unsafe.Add(a, _consts[29]))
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
	dC = 16873436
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
	lV = Fn5713(m, dB, dC, aT)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16881727
	mj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mj
	mk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(mk)
	cf = c + 52
	goto bj
bk:
	m.StepsLeft = b - 1
	mm = Fn5803(m, cf)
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
	mq = Fn5787(m, 18651696, ch, cg)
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
	mu = Fn6899(m, ab, J, gD, ci)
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
	mQ = Fn5709(m, cl, dJ, dK, gI)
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
	np = Fn6923(m, cp, dN, dO, dP, gN)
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
	nE = Fn6899(m, aU, J, gQ, cr)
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
	nJ = Fn5914(m, q, r)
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
	n5 = Fn6923(m, cv, dS, dT, dU, gW)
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
	ol = Fn5831(m, cx, q)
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
	oJ = Fn7008(m, y, 3377)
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
	oN = Fn1399(m, y, af)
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
	oT = Fn5913(m, aA, y)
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
	o0 = Fn7927(m, d3, d4, d2)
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
	pA = Fn7008(m, z, 3377)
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
	pE = Fn1399(m, z, ag)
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
	pK = Fn5913(m, aB, z)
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
	pR = Fn7927(m, eh, ei, eg)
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
	qm = Fn6923(m, cQ, er, es, et, hz)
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
	qF = Fn4368(m, ai, 5, 16845228, 3377)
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
	q6 = Fn7008(m, A, 3377)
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
	ra = Fn1399(m, A, aj)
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
	rg = Fn5913(m, aC, A)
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
	rn = Fn7927(m, eF, eG, eE)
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
func Fn6100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g3 = Fn6861(m, g2)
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
	hn = Fn3019(m, aN, bC)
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
	ht = Fn3019(m, a5, cZ)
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
	hK = *(*int32)(unsafe.Add(a, _consts[34]))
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
	hO = Fn6212(m, 16784711, 9)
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
	*(*int32)(unsafe.Add(a, _consts[34])) = c3
	goto cj
K:
	bF = eT
	goto L
M:
	eU = 1
	m.StepsLeft = b - 1
	hT = Fn1752(m, as, 18651748, eU, bF)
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
	bI = 16784711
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
	Fn2282(m, 17898176, at)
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
	Fn2269(m, c6, 17898176, c7)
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
	iD = *(*int32)(unsafe.Add(a, _consts[35]))
	bL = iD
	goto V
W:
	m.StepsLeft = b - 1
	iF = Fn4349(m, K, bL)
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
	Fn6098(m, aP, K, 10)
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
	Fn6875(m, aQ, fd, 2)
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
	Fn5838(m, B)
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
	Fn5838(m, B)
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
	ja = Fn5092(m, h, bP, bQ, bi)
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
	Fn6098(m, bT, bR, h)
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
	Fn6098(m, bU, bj, h)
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
	Fn6098(m, bm, h, 10)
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
	lG = Fn6099(m, bl)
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
	Fn5838(m, B)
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
	jX = Fn5092(m, X, bY, dl, dm)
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
	j2 = Fn6136(m, bZ)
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
	j8 = Fn6136(m, b1)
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
	kb = *(*int32)(unsafe.Add(a, _consts[36]))
	b2 = kb
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn2269(m, b2, 16844632, aV)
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
	kg = *(*int32)(unsafe.Add(a, _consts[36]))
	dq = kg
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn2269(m, dq, 16844555, 0)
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
	Fn5838(m, B)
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
	kW = *(*int32)(unsafe.Add(a, _consts[36]))
	ca = kW
	cb = e + 32
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2269(m, ca, 16844457, cb)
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
	Fn2269(m, cc, 16864864, 0)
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
	k6 = *(*int32)(unsafe.Add(a, _consts[36]))
	cd = k6
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn2269(m, cd, 16844457, e)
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
	lb = *(*int32)(unsafe.Add(a, _consts[36]))
	ce = lb
	cf = e + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2269(m, ce, 16844487, cf)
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
	Fn2379(m, B)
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
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, eV, eW, eX, eY, eZ, F, e0, e1, e2, e3, e4, e5, e6, e7, d int32
	var i, g, j, cJ, cK, cL, cM, e8, e9, fa, fb, fc, fd, fe, k, ff int32
	var fg, fh, fi, cN, t, q, e, u, fj, cO, aV, aW, aC, fk, cP, fl int32
	var fm, fn, fo, fp, aD, fq, fr, fs, ft, fu, aX, J, cQ, K, cR, fv int32
	var fw, fx, fy, fz, fA, fB, cS, fC, aE, bP, fD, cT, af, bQ, fE, fF int32
	var cU, fG, aY, bR, aF, aG, bS, aZ, fH, cV, fI, fJ, cW, fK, bT, bU int32
	var bV, fL, ag, cX, cY, a0, cZ, c0, c1, aH, ah, fM, c2, c3, a1, fN int32
	var fO, fP, fQ, fR, fS, fT, aI, fU, fV, fW, c4, fX, a2, fY, c5, c6 int32
	var aJ, aK, fZ, bW, f0, bX, c7, f1, c8, c9, bY, bZ, f2, da, db, f3 int32
	var dc, ai, dd, de, b0, b1, b2, a3, a4, df, dg, dh, di, b3, f4, a5 int32
	var f5, dj, dk, f6, dl, a6, dm, dn, do, dp, b4, b5, b6, dq, dr, ds int32
	var dt, du, f7, dv, f8, dw, a7, dx, dy, dz, dA, b7, b8, b9, dB, dC int32
	var dD, dE, dF, f9, dG, ga, dH, aj, ca, cb, cc, dI, a8, a9, dJ, dK int32
	var dL, dM, dN, cd, gb, gc, dO, gd, dP, L, ak, al, G, dQ, dR, am int32
	var ba, dS, dT, dU, dV, an, ge, dW, bb, gf, dX, dY, dZ, aL, aM, aN int32
	var bc, d0, bd, be, ce, d1, d2, d3, d4, bf, gg, bg, gh, cf, gi, gj int32
	var gk, gl, gm, B, gn, gp, gq, gr, gs, gt, gu, gv, gw, x, cg, d5 int32
	var h, ch, d6, d7, bh, bi, gx, gy, gz, gA, gB, gC, gD, H, gE, gF int32
	var d8, d9, ci, bj, N, gG, O, z, gH, ea, gI, gJ, y, gK, cj, gL int32
	var gM, bk, gN, gO, eb, gP, C, gQ, ec, gR, bl, P, gS, gT, gU, ao int32
	var gV, gW, bm, gX, gY, gZ, bn, g0, g1, aO, g2, g3, bo, g4, g5, bp int32
	var g6, g7, g8, ck, g9, bq, ha, hb, aP, br, hc, hd, he, cl, hf, bs int32
	var ed, cm, hg, hh, cn, ap, co, hi, hj, hk, cp, hl, cq, cr, ee, hm int32
	var hn, ef, cs, eg, eh, aq, ho, ei, aQ, hp, Q, R, S, T, U, V int32
	var W, X, hq, hr, hs, ht, hu, hv, D, hw, hx, hy, ej, ek, hz, ct int32
	var hA, el, cu, cv, cw, cx, cy, cz, cA, cB, cC, hB, em, Y, ar, as int32
	var at, Z, aa, ab, ac, au, hC, cD, en, eo, ep, eq, er, es, et, eu int32
	var hD, cE, hE, ev, ew, ex, ey, r, v, w, E, av, aR, f, s, aw int32
	var hF, ez, ax, bt, hG, ay, eA, eB, bu, az, hH, eC, eD, aS, bv, hI int32
	var hJ, hK, aA, hL, hM, eE, eF, eG, eH, bw, bx, by, bz, bA, hN, bB int32
	var bC, aT, bD, A, eI, ad, hO, aB, cF, hP, hQ, hR, cG, hS, bE, eJ int32
	var eK, cH, hT, eL, ae, hU, eM, bF, cI, hV, eN, eO, eP, eQ, eR, eS int32
	var l, n, o, p, eT, hW, eU, aU, hX, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, hY, hZ, h0, h1, h2, h3, I, h4, h5, h6 int32
	_ = hE
	c = 0
	eV = m.G1
	if eV == 2 {
		goto t
	}
	d = l0
	i = l1
	g = l2
	j = l3
	cJ = c
	cK = c
	cL = c
	cM = c
u:
	e8 = m.G1
	if e8 == 2 {
		goto v
	}
	k = c
w:
	ff = m.G1
	if ff == 0 {
		goto x
	}
	cN = c
	t = cJ
	q = cK
	e = cL
	u = cM
y:
	fj = m.G1
	if fj == 0 {
		goto z
	}
	aV = t
	aW = q
	aC = u
A:
	fk = m.G1
	cP = 0
	if base.B2i32(fk == cP)|base.B2i32(k == cP) != 0 {
		goto B
	}
	a2 = aW
C:
	fY = m.G1
	if fY == 0 {
		goto D
	}
	c6 = aV
	aJ = a2
	aK = aC
E:
	fZ = m.G1
	if fZ == 0 {
		goto F
	}
	c9 = c6
	bY = aJ
	bZ = aK
G:
	f2 = m.G1
	if f2 == 0 {
		goto H
	}
	ai = d
	dd = i
	de = g
	b0 = j
	b1 = c9
	b2 = bY
	a3 = e
	a4 = bZ
	df = c
	dg = c
	dh = c
	di = c
	b3 = k
I:
	f4 = m.G1
	if f4 == 0 {
		goto J
	}
	a6 = ai
	dm = dd
	dn = de
	do = b0
	dp = b1
	b4 = b2
	b5 = a3
	b6 = a4
	dq = df
	dr = dg
	ds = dh
	dt = di
	du = b3
K:
	f7 = m.G1
	if f7 == 0 {
		goto L
	}
	a7 = a6
	dx = dm
	dy = dn
	dz = do
	dA = dp
	b7 = b4
	b8 = b5
	b9 = b6
	dB = dq
	dC = dr
	dD = ds
	dE = dt
	dF = du
M:
	f9 = m.G1
	if f9 == 0 {
		goto N
	}
	aj = a7
	ca = dx
	cb = dy
	cc = dz
	dI = dA
	a8 = b7
	a9 = b8
	dJ = b9
	dK = dB
	dL = dC
	dM = dD
	dN = dE
	cd = dF
O:
	gb = m.G1
	if gb == 0 {
		goto P
	}
	L = aj
	ak = ca
	al = cb
	G = cc
	dQ = dI
	dR = a8
	am = a9
	ba = dJ
	dS = dK
	dT = dL
	dU = dM
	dV = dN
	an = cd
Q:
	ge = m.G1
	if ge == 0 {
		goto R
	}
	aL = L
	aM = ak
	aN = al
	bc = G
	d0 = dQ
	bd = dR
	be = am
	ce = ba
	d1 = dS
	d2 = dT
	d3 = dU
	d4 = dV
	bf = an
S:
	gg = m.G1
	if gg != 0 {
		goto T
	}
	bg = 0
U:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bf == 1) != 0 {
		goto V
	}
	ct = ce
W:
	hA = m.G1
	if hA == 0 {
		goto X
	}
	cu = aL
	cv = aM
	cw = aN
	cx = bc
	cy = bg
	cz = bd
	cA = be
	cB = ct
	cC = bf
o:
	hB = m.G1
	if hB != 0 {
		goto Y
	}
	em = 2
Z:
	Y = cu
	ar = cv
	as = cw
	at = cx
	Z = em
	aa = cz
	ab = cA
	ac = cB
	au = cC
c:
	hC = m.G1
	if hC == 0 {
		goto aa
	}
	cD = Y
	en = ar
	eo = as
	ep = at
	eq = Z
	er = aa
	es = ab
	et = ac
	eu = au
ab:
	hD = m.G1
	if hD == 0 {
		goto ac
	}
	ex = eq
	ey = et
ad:
	r = cD
	v = en
	w = eo
	E = ep
	av = ex
	aR = er
	f = es
	s = ey
	aw = eu
e:
	hF = m.G1
	if hF == 0 {
		goto ae
	}
	ax = av
	bt = aR
af:
	hG = m.G1
	if hG == 0 {
		goto ag
	}
	bu = ax
	az = bt
ah:
	hH = m.G1
	if hH == 0 {
		goto ai
	}
	aS = v
	bv = bu
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(aw == 2) != 0 {
		goto ak
	}
	aA = w
al:
	hL = m.G1
	if hL == 0 {
		goto am
	}
	eG = r
	eH = az
an:
	bw = eG
	bx = aS
	by = aA
	bz = bv
	bA = eH
j:
	hN = m.G1
	if hN == 0 {
		goto ao
	}
	bB = bw
	bC = bx
	aT = by
	bD = bz
	A = bA
k:
	eI = bB
	ad = bD
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto aq
	}
	cF = eI
ar:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(aw == 3) != 0 {
		goto as
	}
	cG = cF
at:
	hS = m.G1
	if hS == 0 {
		goto au
	}
	eK = cG
	cH = ad
av:
	hT = m.G1
	if hT == 0 {
		l = cH
		n = A
		o = f
		p = s
		goto a
	}
	eL = eK
	ae = cH
aw:
	hU = m.G1
	if hU == 0 {
		goto ax
	}
	eQ = ae
	eR = A
	eS = s
ay:
	l = eQ
	n = eR
	o = f
	p = eS
a:
	if l != o {
		goto az
	}
	eT = p
aA:
	hW = m.G1
	if hW != 0 {
		goto aB
	}
	eU = eT
aC:
	aU = eU
f:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 32
	eZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	d = e0
	i = e1
	g = e2
	j = e3
	cJ = e4
	cK = e5
	cL = e7
	cM = e6
	goto u
g:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bO
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = bM
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 32
	m.StepsLeft = b
	return 0
v:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	k = fe
	goto w
x:
	fg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if fg != 1 {
		goto aE
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if i <= 0 {
		goto aF
	}
	if d == 0 {
		goto aG
	}
	if fh&1 != 0 {
		goto aH
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cN = fi
	t = 1
	q = -1
	e = d + i
	u = 14
	goto y
aE:
	m.StepsLeft = b
	return -1
aF:
	m.StepsLeft = b
	return -1
aG:
	m.StepsLeft = b
	return -1
aH:
	m.StepsLeft = b
	return -1
z:
	switch cN {
	case 0:
		aU = q
		goto f
	default:
		aL = d
		aM = i
		aN = g
		bc = j
		d0 = t
		bd = q
		be = e
		ce = u
		d1 = c
		d2 = c
		d3 = c
		d4 = c
		bf = k
		goto S
	case 33:
		L = d
		ak = i
		al = g
		G = j
		dQ = t
		dR = q
		am = e
		ba = u
		dS = c
		dT = c
		dU = c
		dV = c
		an = k
		goto Q
	case 36:
	case 37, 38, 47, 94, 96, 124, 126:
		Y = d
		ar = i
		as = g
		at = j
		Z = t
		aa = q
		ab = e
		ac = u
		au = k
		goto c
	case 42:
		a6 = d
		dm = i
		dn = g
		do = j
		dp = t
		b4 = q
		b5 = e
		b6 = u
		dq = c
		dr = c
		ds = c
		dt = c
		du = k
		goto K
	case 43, 45:
		a7 = d
		dx = i
		dy = g
		dz = j
		dA = t
		b7 = q
		b8 = e
		b9 = u
		dB = c
		dC = c
		dD = c
		dE = c
		dF = k
		goto M
	case 60:
		c6 = t
		aJ = q
		aK = u
		goto E
	case 61:
		ai = d
		dd = i
		de = g
		b0 = j
		b1 = t
		b2 = q
		a3 = e
		a4 = u
		df = c
		dg = c
		dh = c
		di = c
		b3 = k
		goto I
	case 62:
		c9 = t
		bY = q
		bZ = u
		goto G
	case 64:
		cD = d
		en = i
		eo = g
		ep = j
		eq = t
		er = q
		es = e
		et = u
		eu = k
		goto ab
	case 91:
		aj = d
		ca = i
		cb = g
		cc = j
		dI = t
		a8 = q
		a9 = e
		dJ = u
		dK = c
		dL = c
		dM = c
		dN = c
		cd = k
		goto O
	}
	cO = 1
	aV = cO
	aW = d + cO
	aC = 6
	goto A
B:
	fl = m.G1
	if fl == 2 {
		goto aI
	}
	aX = g
	J = aW
	cQ = c
	K = e
	cR = c
aJ:
	fv = m.G1
	if fv == 2 {
		goto aK
	}
	cS = c
aL:
	fC = m.G1
	if fC == 0 {
		goto aM
	}
	aE = cQ
	bP = cR
aN:
	fD = m.G1
	if fD == 0 {
		goto aO
	}
	af = bP
	bQ = c
aP:
	fE = m.G1
	if fE == 0 {
		goto aQ
	}
	cU = bQ
aR:
	fG = m.G1
	if fG == 0 {
		goto aS
	}
	aG = J
	bS = aE
	aZ = af
aT:
	fH = m.G1
	cV = 0
	if base.B2i32(fH == cV)|base.B2i32(cS == cV) != 0 {
		goto aU
	}
	cW = aX
aV:
	fK = m.G1
	if fK == 0 {
		goto aW
	}
	bT = aG
	bU = bS
	bV = aZ
aX:
	fL = m.G1
	if fL == 0 {
		goto aY
	}
	c0 = bT
	c1 = bU
aZ:
	aH = c0
	ah = c1
h:
	fM = m.G1
	if fM == 0 {
		goto a0
	}
	c3 = ah
a1:
	a1 = c3
l:
	fN = m.G1
	if fN == 0 {
		c4 = a1
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fX = m.G1
	if fX == 1 {
		bG = d
		bH = i
		bI = g
		bJ = j
		bK = aV
		bL = aW
		bM = e
		bN = aC
		bO = 0
		goto g
	}
	a2 = c4
	goto C
aI:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 20
	fp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(aD)))
	fr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aX = fs
	J = fq
	cQ = fu
	K = fr
	cR = ft
	goto aJ
a2:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = bS
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	c4 = 0
	goto p
aK:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cS = fB
	goto aL
aM:
	aE = 0
	bP = base.B2i32(uint32(K) <= uint32(J))
	goto aN
aO:
	if bP != 0 {
		a1 = aE
		goto l
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	af = cT
	bQ = base.B2i32(uint32(cT-127) < 4294967202)
	goto aP
aQ:
	if bQ != 0 {
		goto a3
	}
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af-32)>>3)&536870908)+uint32(_consts[37])))
	if int32(uint32(fF)>>(uint(af)%32))&1 != 0 {
		aH = J + 1
		ah = 0
		goto h
	}
a3:
	cU = base.B2i32(af != 45)
	goto aR
aS:
	if cU != 0 {
		bT = J
		bU = aE
		bV = af
		goto aX
	}
	aY = J + 1
	if uint32(K) <= uint32(aY) {
		a1 = aE
		goto l
	}
	bR = 0
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if aF < bR {
		goto m
	}
	if aF == 95 {
		goto m
	}
	if uint32((aF-48)&255) < 10 {
		goto m
	}
	if 25 < uint32((aF&-33-65)&255) {
		aH = aY
		ah = bR
		goto h
	}
m:
	aG = aY
	bS = bR
	aZ = aF
	goto aT
aU:
	m.StepsLeft = b - 1
	fI = Fn1883(m, aG, K, aX)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto a2
	}
	cW = fI
	goto aV
aW:
	aH = cW + aG
	ah = int32(uint32(aZ&128) >> 7)
	goto h
aY:
	if uint32(bV-58) < 4294967286 {
		a1 = bU
		goto l
	}
	ag = bT + 1
	cX = 0
	cY = bV
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(cY) < 0 {
		goto a5
	}
	a0 = cX
a6:
	if uint32(K) <= uint32(ag) {
		aH = ag
		ah = a0
		goto h
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if 4294967285 < uint32(cZ-58) {
		ag = ag + 1
		cX = a0
		cY = cZ
		goto a4
	}
	c0 = ag
	c1 = a0
	goto aZ
a5:
	a0 = 1
	goto a6
a0:
	if aH == K {
		goto a7
	}
	c2 = 0
a8:
	c3 = c2
	goto a1
a7:
	c2 = ah + 1
	goto a8
D:
	c5 = base.B2i32(a2 == 0)
	if a2 == 0 {
		r = d
		v = i
		w = g
		E = j
		av = aV
		aR = c5
		f = e
		s = aC
		aw = k
		goto e
	}
	l = d + i
	n = c5
	o = e
	p = aC
	goto a
F:
	bW = 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bW))))
	bX = f0 - 60
	switch bX {
	case 0:
		cu = d
		cv = bX
		cw = g
		cx = j
		cy = bW
		cz = aJ
		cA = e
		cB = aK
		cC = k
		goto o
	case 1:
	default:
		Y = d
		ar = bX
		as = g
		at = j
		Z = bW
		aa = aJ
		ab = e
		ac = aK
		au = k
		goto c
	}
	c7 = 2
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+c7))))
	if f1 == 62 {
		goto a9
	}
	c8 = c7
ba:
	l = c8 + d
	n = aJ
	o = e
	p = aK
	goto a
a9:
	c8 = 3
	goto ba
H:
	da = 2
	db = 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+db))))
	if uint32((f3-61)&255) < uint32(da) {
		goto bb
	}
	dc = db
bc:
	l = dc + d
	n = bY
	o = e
	p = bZ
	goto a
bb:
	dc = da
	goto bc
J:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	f5 = base.B2i32(a5 == 126)
	if a5 == 126 {
		cu = ai
		cv = f5
		cw = a5
		cx = b0
		cy = b1
		cz = b2
		cA = a3
		cB = a4
		cC = b3
		goto o
	}
	dj = -1
	if a5 != 61 {
		aU = dj
		goto f
	}
	dk = 2
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+dk))))
	if f6 == 61 {
		goto bd
	}
	dl = dk
be:
	l = dl + ai
	n = dj
	o = a3
	p = a4
	goto a
bd:
	dl = 3
	goto be
L:
	dv = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+dv))))
	if f8 == 42 {
		goto bf
	}
	dw = dv
bg:
	l = dw + a6
	n = b4
	o = b5
	p = b6
	goto a
bf:
	dw = 2
	goto bg
N:
	dG = 1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(a7+dG))))
	if ga == 64 {
		goto bh
	}
	dH = dG
bi:
	l = dH + a7
	n = b7
	o = b8
	p = b9
	goto a
bh:
	dH = 2
	goto bi
P:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if gc != 93 {
		goto bj
	}
	dO = 2
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aj+dO))))
	if gd == 61 {
		goto bk
	}
	dP = dO
bl:
	l = dP + aj
	n = a8
	o = a9
	p = 14
	goto a
bj:
	r = aj
	v = ca
	w = cb
	E = cc
	av = 0
	aR = a8
	f = a9
	s = 14
	aw = cd
	goto e
bk:
	dP = 3
	goto bl
R:
	dW = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if bb == 61 {
		Y = L
		ar = ak
		as = al
		at = G
		Z = dW
		aa = bb
		ab = am
		ac = ba
		au = an
		goto c
	}
	gf = base.B2i32(bb == 126)
	if bb == 126 {
		Y = L
		ar = ak
		as = al
		at = G
		Z = dW
		aa = gf
		ab = am
		ac = ba
		au = an
		goto c
	}
	dX = 14
	dY = 1
	dZ = base.B2i32(G&16384 == 0)
	if G&16384 == 0 {
		Y = L
		ar = ak
		as = al
		at = G
		Z = dY
		aa = dZ
		ab = am
		ac = dX
		au = an
		goto c
	}
	r = L
	v = ak
	w = al
	E = G
	av = dY
	aR = dZ
	f = am
	s = dX
	aw = an
	goto e
T:
	bg = d0
	goto U
V:
	cf = 0
	gi = m.G1
	if gi == 2 {
		goto bm
	}
	x = aL
	cg = cf
	d5 = cf
	h = aN
	ch = aM
	d6 = cf
	d7 = d2
	bh = d3
	bi = d4
bn:
	gx = m.G1
	if gx == 2 {
		goto bo
	}
	H = d1
bp:
	gE = m.G1
	if gE == 0 {
		goto bq
	}
	ci = d5
	bj = d6
	N = d7
br:
	gG = m.G1
	if gG == 0 {
		goto bs
	}
	O = ci
	z = ch
bt:
	gH = m.G1
	ea = 0
	if base.B2i32(gH == ea)|base.B2i32(H == ea) != 0 {
		goto bu
	}
	y = bj
bv:
	gK = m.G1
	if gK != 0 {
		goto bw
	}
	cj = base.B2i32(y <= 0)
bx:
	gL = m.G1
	if gL == 0 {
		goto by
	}
	bk = cj
bz:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(H == 1) != 0 {
		goto bA
	}
	C = bk
bB:
	gQ = m.G1
	if gQ == 0 {
		goto bC
	}
	bl = bh
	P = bi
bD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(H == 2) != 0 {
		goto bE
	}
	ao = bl
bF:
	gV = m.G1
	if gV == 0 {
		goto bG
	}
	bm = O
bH:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(H == 3) != 0 {
		goto bI
	}
	bn = bm
bJ:
	g0 = m.G1
	if g0 == 0 {
		goto bK
	}
	aO = bn
bL:
	g2 = m.G1
	if g2 == 0 {
		goto bM
	}
	bo = x
bN:
	g4 = m.G1
	if g4 == 0 {
		goto bO
	}
	bp = bo
bP:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(H == 4) != 0 {
		goto bQ
	}
	ck = bp
bR:
	g9 = m.G1
	if g9 == 0 {
		goto bS
	}
bT:
	bq = ck
bU:
	ha = m.G1
	if ha == 0 {
		goto bV
	}
	aP = aO
	br = z
bW:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(H == 5) != 0 {
		goto bX
	}
	cl = bq
bY:
	hf = m.G1
	if hf == 0 {
		goto bZ
	}
	bs = cl
	ed = aP
	cm = br
b0:
	hg = m.G1
	if hg == 0 {
		goto b1
	}
	cn = C
	ap = ed
	co = P
b2:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(H == 6) != 0 {
		goto b3
	}
	cp = h
b4:
	hl = m.G1
	if hl == 0 {
		goto b5
	}
	aq = ap
d:
	ho = m.G1
	if ho != 0 {
		goto b6
	}
	ei = 0
b7:
	aQ = ei
i:
	hp = m.G1
	if hp == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ek = 1
	hz = m.G1
	if hz == ek {
		bG = aL
		bH = aM
		bI = aN
		bJ = bc
		bK = bg
		bL = bd
		bM = be
		bN = ce
		bO = ek
		goto g
	}
	ct = ej
	goto W
bm:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 36
	gm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gt = *(*int32)(unsafe.Add(a, uint32(B)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(B)+32))
	gv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	x = gn
	cg = gq
	d5 = gp
	h = gw
	ch = gv
	d6 = gr
	d7 = gs
	bh = gt
	bi = gu
	goto bn
b:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = X
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = W
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 36
	ej = 0
	goto q
bo:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	H = gD
	goto bp
bq:
	gF = m.G0
	d8 = gF - 32
	m.G0 = d8
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	ci = d9
	bj = base.B2i32(d9 < 0)
	N = d8
	goto br
bs:
	if bj != 0 {
		O = 1
		z = x + ch
		goto bt
	}
	aQ = base.B2i32(uint32((ci-65)&255) < 26)
	goto i
bu:
	m.StepsLeft = b - 1
	gI = Fn1884(m, x, z, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		Q = x
		R = cg
		S = O
		T = z
		U = bj
		V = bh
		W = bi
		X = 0
		goto b
	}
	y = gI
	goto bv
bw:
	cj = cg
	goto bx
by:
	if cj != 0 {
		aq = O
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bk = gM
	goto bz
bA:
	m.StepsLeft = b - 1
	gO = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, x, z, h)
	a = m.M
	b = m.StepsLeft
	eb = 1
	gP = m.G1
	if gP == eb {
		Q = x
		R = bk
		S = O
		T = z
		U = y
		V = bh
		W = bi
		X = eb
		goto b
	}
	C = gO
	goto bB
bC:
	ec = h + 48
	gR = *(*int32)(unsafe.Add(a, uint32(ec)))
	bl = gR
	P = ec
	goto bD
bE:
	m.StepsLeft = b - 1
	gT = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, C, 10, h)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		Q = x
		R = C
		S = O
		T = z
		U = y
		V = bl
		W = P
		X = 2
		goto b
	}
	ao = gT
	goto bF
bG:
	if ao != 0 {
		aQ = O
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(P)))
	bm = gW
	goto bH
bI:
	m.StepsLeft = b - 1
	gY = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, C, 6, h)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		Q = x
		R = C
		S = bm
		T = z
		U = y
		V = ao
		W = P
		X = 3
		goto b
	}
	bn = gY
	goto bJ
bK:
	if bn != 0 {
		aq = bn
		goto d
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	aO = base.B2i32(g1&1 == 0)
	goto bL
bM:
	if aO != 0 {
		bs = x
		ed = aO
		cm = z
		goto b0
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[38]))
	bo = g3
	goto bN
bO:
	if bo != 0 {
		bq = bo
		goto bU
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+44)))
	bp = g5
	goto bP
bQ:
	m.StepsLeft = b - 1
	g7 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, h, 18005168, 18005183)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		Q = bp
		R = C
		S = aO
		T = z
		U = y
		V = ao
		W = P
		X = 4
		goto b
	}
	ck = g7
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[38])) = ck
	goto bT
bV:
	hb = *(*int32)(unsafe.Add(a, uint32(h+48)))
	aP = 1
	br = hb
	goto bW
bX:
	m.StepsLeft = b - 1
	hd = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, C, bq, h)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		Q = bq
		R = C
		S = aP
		T = br
		U = y
		V = ao
		W = P
		X = 5
		goto b
	}
	cl = hd
	goto bY
bZ:
	if cl != 0 {
		aQ = aP
		goto i
	}
	aq = aP
	goto d
b1:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bs
	hh = *(*int32)(unsafe.Add(a, uint32(h+32)))
	cn = N + 19
	ap = N + 12
	co = hh
	goto b2
b3:
	m.StepsLeft = b - 1
	hj = m.T0[co].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 524288, ap, cm, cn, h)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		Q = bs
		R = cn
		S = ap
		T = cm
		U = y
		V = ao
		W = co
		X = 6
		goto b
	}
	cp = hj
	goto b4
b5:
	if cp <= 0 {
		aq = ap
		goto d
	}
	if cp == y {
		goto b9
	}
ca:
	aQ = 1
	goto i
b9:
	if y != 0 {
		goto cb
	}
cc:
	eh = 0
cd:
	if eh == 0 {
		aq = ap
		goto d
	}
	goto ca
cb:
	cq = N + 19
	cr = bs
	ee = y
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ef = hm - hn
	if ef != 0 {
		eh = ef
		goto cd
	}
	cs = 1
	eg = ee - cs
	if eg != 0 {
		cq = cq + cs
		cr = cr + cs
		ee = eg
		goto ce
	}
	goto cc
b6:
	ei = aq
	goto b7
b8:
	m.G0 = N + 32
	ej = aQ
	goto q
X:
	if ct != 0 {
		goto cf
	}
	el = 0
cg:
	r = aL
	v = aM
	w = aN
	E = bc
	av = bg
	aR = bd
	f = be
	s = el
	aw = bf
	goto e
cf:
	el = 10
	goto cg
Y:
	em = cy
	goto Z
aa:
	l = Y + Z
	n = aa
	o = ab
	p = ac
	goto a
ac:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	hE = base.B2i32(cE == 64)
	if cE == 64 {
		goto ch
	}
	ev = 2
ci:
	if cE == 64 {
		goto cj
	}
	ew = 1
ck:
	ex = ew
	ey = ev
	goto ad
ch:
	ev = 12
	goto ci
cj:
	ew = 2
	goto ck
ae:
	ez = r + av
	ax = ez
	bt = base.B2i32(uint32(f) <= uint32(ez))
	goto af
ag:
	if bt == 0 {
		goto cl
	}
	eB = bt
cm:
	bu = base.B2i32(uint32(v) < 2)
	az = eB
	goto ah
cl:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if ay == 95 {
		bB = r
		bC = v
		aT = w
		bD = ax
		A = ay
		goto k
	}
	if ay < 0 {
		bB = r
		bC = v
		aT = w
		bD = ax
		A = ay
		goto k
	}
	eA = base.B2i32(uint32(ay&-33-65) <= 25)
	if uint32(ay&-33-65) <= 25 {
		bB = r
		bC = v
		aT = w
		bD = ax
		A = eA
		goto k
	}
	eB = eA
	goto cm
ai:
	if bu != 0 {
		bw = r
		bx = v
		by = w
		bz = bu
		bA = az
		goto j
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	eD = base.B2i32(eC != 61)
	if eC != 61 {
		bw = r
		bx = v
		by = w
		bz = eD
		bA = az
		goto j
	}
	aS = v - 1
	bv = eD
	goto aj
ak:
	m.StepsLeft = b - 1
	hJ = Fn6208(m, r, aS, w, E)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bG = r
		bH = aS
		bI = w
		bJ = E
		bK = bv
		bL = az
		bM = f
		bN = s
		bO = 2
		goto g
	}
	aA = hJ
	goto al
am:
	hM = base.B2i32(aA == -1)
	if aA == -1 {
		bw = hM
		bx = aS
		by = aA
		bz = bv
		bA = az
		goto j
	}
	eE = 8
	eF = int32(uint32(E)>>(uint(aA)%32)) & 1
	if eF != 0 {
		aU = eE
		goto f
	}
	eG = eF
	eH = eE
	goto an
ao:
	m.StepsLeft = b
	return -1
aq:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if aB < 0 {
		goto n
	}
	if aB == 95 {
		goto n
	}
	if uint32((aB-48)&255) < 10 {
		goto n
	}
	if 25 < uint32((aB&-33-65)&255) {
		eL = aB
		ae = ad
		goto aw
	}
n:
	cF = aB
	goto ar
as:
	m.StepsLeft = b - 1
	hQ = Fn1883(m, ad, f, aT)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bG = cF
		bH = bC
		bI = aT
		bJ = E
		bK = ad
		bL = A
		bM = f
		bN = s
		bO = 3
		goto g
	}
	cG = hQ
	goto at
au:
	bE = cG + ad
	eJ = base.B2i32(uint32(bE) < uint32(f))
	if uint32(bE) < uint32(f) {
		eI = eJ
		ad = bE
		goto ap
	}
	eK = eJ
	cH = bE
	goto av
ax:
	eM = eL & 255
	switch eM - 61 {
	case 0:
		eN = ae
		eO = s
		goto r
	case 1:
		l = ae
		n = A
		o = f
		p = s
		goto a
	case 2:
		goto cn
	default:
	}
	if eM != 33 {
		l = ae
		n = A
		o = f
		p = s
		goto a
	}
cn:
	if 12 < uint32(s) {
		goto s
	}
	if int32(1)<<(uint(s)%32)&4164 == 0 {
		goto s
	}
	m.StepsLeft = b
	return -1
r:
	eP = -1
	if int32(uint32(E)>>(uint(eO)%32))&1 == 0 {
		aU = eP
		goto f
	}
	eQ = eN + 1
	eR = eP
	eS = 8
	goto ay
s:
	bF = ae + 1
	cI = 14
	if uint32(ae+2) < uint32(f) {
		goto co
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if hV != 61 {
		l = bF
		n = A
		o = f
		p = cI
		goto a
	}
	eN = bF
	eO = cI
	goto r
co:
	l = bF
	n = A
	o = f
	p = cI
	goto a
az:
	eT = -1
	goto aA
aB:
	eU = n
	goto aC
aD:
	m.StepsLeft = b
	return aU
}
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, jt, ju, jv, jw, jx, E, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, ax, fG, e, J, fH, R, F, ay, ah, bi, jI, jJ, jK, jL, jM int32
	var jN, jO, g, jP, jQ, fI, az, c, jR, fJ, jS, fK, aA, jT, jU, jV int32
	var jW, jX, aB, jY, jZ, j0, j1, j2, K, aC, aD, fL, fM, j3, j4, j5 int32
	var j6, j7, j8, j9, bj, ka, kb, fN, ai, aE, kc, kd, fO, fP, da, aF int32
	var aG, ke, bk, db, dc, kf, fQ, kg, kh, fR, ki, fS, kj, bl, kk, aH int32
	var aI, aJ, kl, fT, km, kn, fU, fV, fW, ko, kp, kq, dd, kr, ks, kt int32
	var de, df, dg, dh, ku, kv, kw, kx, ky, kz, aK, kA, kB, kC, fX, kD int32
	var d, kE, bm, aL, kF, kG, fY, kH, fZ, kI, f0, bn, w, kJ, W, f1 int32
	var di, dj, f2, f3, f4, f5, bo, bp, aM, dk, kK, dl, kL, kM, kN, kO int32
	var kP, dm, kQ, kR, kS, aN, f6, f7, kT, kU, kV, kW, kX, kY, kZ, f8 int32
	var k0, f9, k1, bq, br, k2, ga, dn, k3, k4, X, k5, do, gb, k6, gc int32
	var gd, k7, k8, k9, la, lb, lc, dp, ld, le, lf, ge, lg, dq, lh, dr int32
	var bs, aj, aO, li, lj, lk, ll, lm, ln, lo, lp, Y, lq, lr, ls, lt int32
	var lu, lv, lw, gf, lx, gg, ly, ds, lz, gh, gi, lA, lB, lC, lD, lE int32
	var lF, lG, gj, lH, lI, lJ, lK, lL, dt, lM, du, lN, ak, lO, bt, lP int32
	var dv, lQ, lR, lS, lT, lU, bu, lV, lW, lX, lY, al, Z, gk, gl, lZ int32
	var l3, l4, l5, l6, l7, l8, aP, l9, ma, gm, A, bv, mb, gn, mc, gp int32
	var md, me, dw, mf, G, mg, aQ, mh, mi, mj, mk, gq, ml, dx, mm, aR int32
	var mn, bw, bx, mo, mp, mq, mr, ms, by, mt, gr, mu, mv, gs, dy, mw int32
	var bz, bA, bB, bC, mx, my, mz, mA, mB, mC, bD, mD, mE, mF, gt, mG int32
	var dz, mH, gu, dA, mI, dB, mJ, dC, mK, mL, mM, mN, mO, bE, mP, mQ int32
	var mR, mS, am, aa, gv, gw, mT, mU, mV, mW, mX, mY, mZ, aS, m0, m1 int32
	var gx, B, bF, m2, gy, m3, gz, m4, m5, dD, m6, H, m7, aT, m8, m9 int32
	var na, nb, gA, nc, dE, nd, aU, ne, bG, bH, nf, ng, nh, ni, nj, bI int32
	var nk, gB, nl, nm, gC, dF, nn, bJ, bK, bL, bM, no, np, nq, nr, ns int32
	var nt, bN, nu, nv, nw, gD, nx, gE, an, x, ao, f, ny, nz, bO, bP int32
	var bQ, nA, nB, nC, nD, gF, gG, gH, gI, gJ, ab, bR, u, bS, nE, dG int32
	var gK, gL, gM, gN, aV, dH, nF, dI, nG, nH, nI, nJ, nK, dJ, nL, nM int32
	var nN, aW, gO, gP, nO, nP, nQ, nR, nS, nT, nU, gQ, nV, gR, nW, bT int32
	var bU, nX, gS, dK, nY, nZ, ac, n0, dL, gT, n1, gU, gV, n2, n3, n4 int32
	var n5, n6, n7, dM, n8, n9, oa, gW, ob, dN, oc, dO, gX, od, gY, bV int32
	var bW, oe, gZ, of, og, g0, dP, t, oh, oi, bX, g1, g2, oj, ok, ol int32
	var g3, om, on, g4, dQ, oo, g5, op, aX, bY, oq, g6, or, dR, os, ot int32
	var ou, ov, ow, dS, ox, oy, oz, bZ, ap, g7, oA, oB, oC, oD, oE, oF int32
	var oG, g8, oH, oI, g9, aq, oJ, ha, oK, oL, S, oM, hb, hc, oN, oO int32
	var dT, hd, b0, dU, aY, dV, he, hf, oP, dW, oQ, hg, dX, oR, oS, oT int32
	var oU, oV, oW, dY, oX, oY, oZ, hh, o0, v, o1, o2, b1, o3, o4, dZ int32
	var hi, o5, hj, hk, hl, hm, hn, aZ, a0, ho, hp, ar, hq, b2, T, o6 int32
	var b3, o7, o8, o9, pa, pb, b4, pc, pd, pe, pf, b5, d0, hr, hs, pg int32
	var ph, pi, pj, pk, pl, pm, ht, pn, po, pp, d1, d2, pq, hu, pr, ps int32
	var hv, pt, pu, pv, pw, px, py, pz, b6, pA, pB, pC, hw, pD, as, pE int32
	var hx, pF, pG, d3, b7, pH, a1, pI, pJ, pK, pL, pM, L, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, a2, d4, d5, d6, d7, d8, hy, d9, ea, pW int32
	var pX, pY, pZ, p0, p1, p2, eb, p3, p4, ec, U, p5, hz, p6, p7, ed int32
	var p8, hA, hB, ad, hC, ee, ef, eg, p9, qa, eh, ei, ej, b8, ek, el int32
	var qb, qc, hD, qd, hE, qe, hF, hG, hH, hI, qf, qg, qh, qi, qj, qk int32
	var N, ql, qm, qn, hJ, qo, em, qp, hK, en, eo, ep, qq, b9, qr, eq int32
	var qs, qt, qu, qv, qw, ca, qx, qy, qz, qA, cb, er, hL, hM, qB, qC int32
	var qD, qE, qF, qG, qH, hN, qI, qJ, qK, es, et, qL, hO, qM, qN, hP int32
	var qO, qP, qQ, qR, qS, qT, qU, cc, qV, qW, qX, hQ, qY, hR, s, cd int32
	var V, O, qZ, q0, q1, q2, q3, q4, q5, q6, hS, q7, q8, ce, eu, q9 int32
	var ra, rb, rc, rd, re, rf, rg, hT, rh, ri, hU, rj, rk, rl, rm, rn int32
	var ro, rp, hV, rq, rr, rs, hW, rt, cf, ru, cg, rv, hX, hY, rw, rx int32
	var ry, ch, ci, rz, rA, rB, rC, rD, rE, ev, rF, rG, rH, cj, ew, ck int32
	var rI, rJ, rK, rL, rM, rN, rO, ex, rP, hZ, rQ, rR, rS, h0, rT, rU int32
	var h1, rV, rW, rX, rY, rZ, r0, ey, r1, r2, r3, h2, r4, h3, r5, r6 int32
	var r7, cl, a3, r8, r9, sa, sb, sc, sd, ez, se, sf, sg, cm, eA, cn int32
	var sh, si, sj, sk, sl, sm, sn, eB, so, h4, sp, sq, sr, h5, ss, st int32
	var h6, su, sv, sw, sx, sy, sz, eC, sA, sB, sC, h7, sD, eD, sE, co int32
	var at, sF, sG, cp, sH, sI, sJ, sK, sL, sM, eE, sN, sO, sP, cq, eF int32
	var cr, sQ, sR, sS, sT, sU, sV, sW, eG, sX, h8, sY, sZ, s0, h9, s1 int32
	var s2, ia, s3, s4, s5, s6, s7, s8, eH, s9, ta, tb, ib, tc, ic, td int32
	var te, cs, tf, tg, th, ti, tj, tk, eI, tl, tm, tn, ct, eJ, cu, to int32
	var tp, tq, tr, ts, tt, tu, eK, tv, id, tw, tx, ty, ie, tz, tA, ig int32
	var tB, tC, tD, tE, tF, tG, eL, tH, tI, tJ, ih, tK, ii, eM, cv, tL int32
	var cw, tM, ij, tN, ik, eN, il, im, tO, in, io, tP, a4, cx, a5, cy int32
	var tQ, eO, tR, tS, tT, tU, tV, cz, tW, tX, tY, tZ, cA, eP, ip, iq int32
	var t0, t1, t2, t3, t4, t5, t6, ir, t7, t8, t9, eQ, eR, ua, is, ub int32
	var uc, it, ud, ue, uf, ug, uh, ui, uj, cB, uk, ul, um, iu, un, cC int32
	var uo, up, uq, ur, us, ut, eS, uu, uv, uw, cD, eT, cE, ux, uy, uz int32
	var uA, uB, uC, uD, eU, uE, iv, uF, uG, uH, iw, uI, uJ, ix, uK, uL int32
	var uM, uN, uO, uP, eV, uQ, uR, uS, iy, uT, iz, iA, cF, eW, y, uU int32
	var uV, a6, uW, ae, uX, a7, uY, uZ, u0, u1, u2, a8, u3, u4, u5, u6 int32
	var u7, P, a9, ba, iB, iC, u8, u9, va, vb, vc, vd, ve, cG, vf, vg int32
	var iD, au, bb, vh, vi, iE, iF, eX, bc, bd, vj, cH, eY, eZ, vk, iG int32
	var vl, vm, iH, vn, iI, vo, cI, vp, be, bf, bg, vq, iJ, vr, vs, iK int32
	var iL, iM, vt, vu, vv, e0, vw, vx, vy, e1, e2, e3, e4, vz, vA, vB int32
	var vC, vD, vE, bh, vF, vG, vH, iN, vI, C, vJ, iO, cJ, D, vK, cK int32
	var vL, av, vM, vN, vO, vP, e5, vQ, e6, vR, vS, vT, e7, vU, e8, vV int32
	var vW, vX, iP, cL, vY, iQ, vZ, iR, iS, iT, af, v0, cM, ag, v1, v2 int32
	var v3, v4, cN, v5, v6, v7, v8, v9, wa, iU, wb, wc, cO, e9, wd, we int32
	var wf, wg, wh, wi, wj, wk, iV, wl, wm, iW, wn, wo, wp, wq, wr, ws int32
	var wt, iX, wu, wv, ww, iY, wx, fa, wy, cP, wz, wA, cQ, wB, wC, wD int32
	var wE, wF, wG, wH, wI, cR, wJ, wK, wL, wM, wN, wO, wP, wQ, iZ, i0 int32
	var i1, wR, wS, i2, wT, wU, wV, wW, wX, wY, i3, wZ, w0, w1, w2, w3 int32
	var i4, w4, i5, i6, cS, w5, w6, cT, w7, w8, w9, xa, xb, xc, fb, xd int32
	var xe, xf, cU, fc, cV, xg, xh, xi, xj, xk, xl, xm, fd, xn, i7, xo int32
	var xp, xq, i8, xr, xs, i9, xt, xu, xv, xw, xx, xy, fe, xz, xA, xB int32
	var ja, xC, jb, jc, cW, cX, jd, cY, xD, je, cZ, z, xE, jf, xF, jg int32
	var xG, ff, fg, fh, xH, fi, xI, xJ, xK, xL, xM, c0, xN, xO, xP, xQ int32
	var c1, fj, fk, fl, xR, xS, xT, xU, xV, xW, xX, xY, jh, ji, xZ, x0 int32
	var jj, x1, x2, x3, x4, x5, x6, x7, c2, x8, x9, ya, jk, yb, jl, c3 int32
	var aw, yc, yd, c4, ye, yf, yg, yh, yi, yj, fm, yk, yl, ym, c5, fn int32
	var c6, yn, yo, yp, yq, yr, ys, yt, fo, yu, jm, yv, yw, yx, jn, yy int32
	var yz, jo, yA, yB, yC, yD, yE, yF, fp, yG, yH, yI, jp, yJ, jq, yK int32
	var c7, fq, fr, fs, ft, fu, fv, fw, fx, yL, jr, yM, yN, fy, c8, fz int32
	var fA, fB, fC, c9, fD, fE, yO, js, yP, fF, yQ, yR, yS, h, i, j int32
	var k, l, n, o, p, q, r, yT, yU, yV, yW, yX, yY, I, yZ, y0 int32
	var y1 int32
	var y2 int64
	_, _, _, _, _, _, _ = rS, sr, s0, ty, uH, xq, yx
	Q = 0
	jt = m.G1
	if jt == 2 {
		goto af
	}
	ax = l0
	fG = l1
	e = l2
	J = Q
	fH = Q
	R = Q
	F = Q
	ay = Q
	ah = Q
	bi = Q
ag:
	jI = m.G1
	if jI == 2 {
		goto ah
	}
	g = Q
ai:
	jP = m.G1
	if jP == 0 {
		goto aj
	}
	az = fG
	c = fH
ak:
	jR = m.G1
	if az != 0 {
		goto al
	}
	fJ = 1
am:
	if fJ != 0 {
		goto an
	}
	c7 = ax
	fq = az
	fr = e
	fs = J
	ft = R
	fu = F
	fv = ay
	fw = ah
	fx = bi
ao:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(g == 31) != 0 {
		goto ap
	}
aq:
	yN = m.G1
	if yN == 0 {
		goto ar
	}
	fy = c7
	c8 = fq
	fz = fr
	fA = fs
	fB = ft
	fC = fu
	c9 = fv
	fD = fw
	fE = fx
s:
	yO = m.G1
	if yO == 0 {
		goto as
	}
	fF = fy
at:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(g == 32) != 0 {
		goto au
	}
av:
	yS = m.G1
	if yS == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 40
	jx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(E)))
	jz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(E)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(E)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(E)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(E)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(E)+36))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = jy
	fG = jH
	e = jz
	J = jA
	fH = jB
	R = jC
	F = jD
	ay = jE
	ah = jF
	bi = jG
	goto ag
a:
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = r
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 4
	yY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = q
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 + 40
	m.StepsLeft = b
	return 0
ah:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	g = jO
	goto ai
aj:
	jQ = m.G0
	fI = jQ - 96
	m.G0 = fI
	az = base.B2i32(2 <= uint32(ax))
	c = fI
	goto ak
al:
	fJ = jR
	goto am
an:
	jS = m.G1
	fK = 0
	if base.B2i32(jS == fK)|base.B2i32(g == fK) != 0 {
		goto ax
	}
	d = bi
ay:
	kE = m.G1
	if kE == 0 {
		goto az
	}
	bm = ax
	aL = az
aA:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(g == 1) != 0 {
		goto aB
	}
	fZ = bm
aC:
	kI = m.G1
	if kI == 0 {
		goto aD
	}
	bn = fZ
	w = ay
aE:
	kJ = m.G1
	if kJ == 0 {
		goto aF
	}
	bo = bn
	bp = aL
	aM = R
	dk = ah
aG:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(g == 2) != 0 {
		goto aH
	}
	dq = dk
aI:
	lh = m.G1
	if lh == 0 {
		an = bo
		x = bp
		ao = aM
		f = dq
		goto b
	}
	dr = bo
	bs = bp
	aj = aM
	aO = dq
aJ:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 3) != 0 {
		goto aK
	}
	du = dr
aL:
	lN = m.G1
	if lN != 0 {
		goto aM
	}
	ak = base.B2i32(du == 0)
aN:
	lO = m.G1
	if lO == 0 {
		goto aO
	}
	bt = bs
aP:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 4) != 0 {
		goto aQ
	}
	dz = aO
aR:
	mH = m.G1
	if mH == 0 {
		an = ak
		x = bt
		ao = aj
		f = dz
		goto b
	}
	gu = bt
	dA = dz
aS:
	mI = m.G1
	if mI != 0 {
		goto aT
	}
	dB = 1900
aU:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 5) != 0 {
		goto aV
	}
	gE = dA
aW:
	an = ak
	x = dB
	ao = aj
	f = gE
b:
	ny = m.G1
	if ny == 0 {
		goto aX
	}
	bO = an
	bP = J
	bQ = ao
aY:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(g == 6) != 0 {
		goto aZ
	}
a0:
	nC = m.G1
	if nC == 0 {
		goto a1
	}
	ab = bO
	bR = bP
	u = bQ
	bS = F
a2:
	nE = m.G1
	if nE == 0 {
		goto a3
	}
	aV = bR
	dH = bS
a4:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 7) != 0 {
		goto a5
	}
	dN = dH
a6:
	oc = m.G1
	if oc == 0 {
		dP = aV
		t = dN
		goto t
	}
	dO = aV
	gX = dN
a7:
	od = m.G1
	if od == 0 {
		goto a8
	}
	bV = dO
	bW = gX
a9:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(g == 8) != 0 {
		goto ba
	}
	g0 = bW
bb:
	dP = bV
	t = g0
t:
	oh = m.G1
	if oh == 0 {
		goto bc
	}
	aX = ab
	bY = dP
bd:
	oq = m.G1
	if aX != 0 {
		goto be
	}
	g6 = 1
bf:
	if g6 != 0 {
		goto bg
	}
	hK = aX
	en = x
	eo = bY
	ep = w
bh:
	qq = m.G1
	if qq != 0 {
		goto bi
	}
	b9 = c + 83
bj:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(g == 12) != 0 {
		goto bk
	}
	hR = b9
bl:
	s = hR
	cd = en
	V = eo
	O = ep
bm:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(g == 13) != 0 {
		goto bn
	}
bo:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(g == 14) != 0 {
		goto bp
	}
	cf = cd
bq:
	ru = m.G1
	if ru == 0 {
		goto br
	}
	cg = cf
bs:
	rv = m.G1
	if rv == 0 {
		goto bt
	}
	ch = cg
	ci = V
bu:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(g == 15) != 0 {
		goto bv
	}
	h3 = ch
bw:
	r5 = m.G1
	if r5 == 0 {
		goto bx
	}
	cl = h3
	a3 = ci
by:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(g == 16) != 0 {
		goto bz
	}
	eD = cl
bA:
	sE = m.G1
	if sE == 0 {
		eM = eD
		cv = a3
		goto u
	}
	co = eD
	at = a3
g:
	sF = m.G1
	if sF == 0 {
		goto bB
	}
	cp = co
bC:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(g == 17) != 0 {
		goto bD
	}
	ic = cp
bE:
	td = m.G1
	if td == 0 {
		goto bF
	}
	cs = ic
bG:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(g == 18) != 0 {
		goto bH
	}
	ii = cs
bI:
	eM = ii
	cv = at
u:
	tL = m.G1
	if tL != 0 {
		goto bJ
	}
	cw = base.B2i32(u == 0)
bK:
	tM = m.G1
	if tM == 0 {
		goto bL
	}
	a4 = cw
	cx = cv
	a5 = u
	cy = O
bM:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(g == 19) != 0 {
		goto bN
	}
	cC = cx
bO:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(g == 20) != 0 {
		goto bP
	}
	iz = a4
bQ:
	iA = iz
	cF = cC
	eW = a5
	y = cy
bR:
	uU = m.G1
	if uU == 0 {
		goto bS
	}
	a6 = iA
bT:
	uW = m.G1
	if uW == 0 {
		goto bU
	}
	ae = eW
bV:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(g == 21) != 0 {
		goto bW
	}
	C = t
bX:
	vJ = m.G1
	if vJ == 0 {
		goto bY
	}
	cJ = a6
	D = cF
bZ:
	vK = m.G1
	if vK == 0 {
		goto b0
	}
	cK = cJ
b1:
	vL = m.G1
	if vL == 0 {
		goto b2
	}
	av = cK
b3:
	vM = m.G1
	if vM == 0 {
		goto b4
	}
b5:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(g == 22) != 0 {
		goto b6
	}
	e5 = av
b7:
	vQ = m.G1
	if vQ == 0 {
		cL = e5
		goto h
	}
	e6 = e5
b8:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(g == 23) != 0 {
		goto b9
	}
	e7 = e6
ca:
	vU = m.G1
	if vU == 0 {
		cL = e7
		goto h
	}
	e8 = e7
cb:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(g == 24) != 0 {
		goto cc
	}
	iP = e8
cd:
	cL = iP
h:
	vY = m.G1
	if vY == 0 {
		goto ce
	}
	iR = cL
	iS = ae
cf:
	iT = iR
	af = iS
cg:
	v0 = m.G1
	if v0 == 0 {
		goto ch
	}
	cM = iT
	ag = e
ci:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(g == 25) != 0 {
		goto cj
	}
ck:
	v3 = m.G1
	if v3 == 0 {
		goto cl
	}
	cN = cM
cm:
	v5 = m.G1
	if base.B2i32(v5 == 0)|base.B2i32(g == 26) != 0 {
		goto cn
	}
	fa = cN
co:
	wy = m.G1
	if wy != 0 {
		goto cp
	}
	cP = base.B2i32(fa == 0)
cq:
	wz = m.G1
	if wz == 0 {
		goto cr
	}
	cQ = cP
cs:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(g == 27) != 0 {
		goto ct
	}
	i5 = af
cu:
	i6 = cQ
	cS = i5
cv:
	w5 = m.G1
	if w5 == 0 {
		goto cw
	}
	cT = i6
cx:
	w7 = m.G1
	if base.B2i32(w7 == 0)|base.B2i32(g == 28) != 0 {
		goto cy
	}
	jb = cT
cz:
	jc = jb
	cW = ag
	cX = D
	jd = cS
	cY = C
cA:
	xD = m.G1
	if xD == 0 {
		goto cB
	}
	cZ = jc
	z = jd
cC:
	xE = m.G1
	if xE == 0 {
		goto cD
	}
	fh = cZ
cE:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(g == 29) != 0 {
		goto cF
	}
	jl = z
cG:
	c3 = fh
	aw = jl
i:
	yc = m.G1
	if yc == 0 {
		goto cH
	}
	c4 = c3
cI:
	ye = m.G1
	if base.B2i32(ye == 0)|base.B2i32(g == 30) != 0 {
		goto cJ
	}
	jq = c4
cK:
	yK = m.G1
	if yK == 0 {
		goto cL
	}
	c7 = s
	fq = jq
	fr = cW
	fs = cX
	ft = aw
	fu = cY
	fv = y
	fw = f
	fx = d
	goto ao
ax:
	aA = 0
	jT = m.G1
	if jT == 2 {
		goto cM
	}
	K = e
	aC = aA
	aD = aA
	fL = aA
	fM = aA
cN:
	j3 = m.G1
	if j3 == 2 {
		goto cO
	}
	bj = aA
cP:
	ka = m.G1
	if ka == 0 {
		goto cQ
	}
	ai = fL
	aE = fM
cR:
	kc = m.G1
	if kc == 0 {
		goto cS
	}
	da = aC
	aF = aD
	aG = ai
cT:
	ke = m.G1
	if ke == 0 {
		goto cU
	}
	dc = da
cV:
	kf = m.G1
	fQ = 0
	if base.B2i32(kf == fQ)|base.B2i32(bj == fQ) != 0 {
		goto cW
	}
cX:
	kh = m.G1
	if kh == 0 {
		goto cY
	}
	fR = dc
cZ:
	ki = m.G1
	if ki == 0 {
		goto c0
	}
	aH = fR
	aI = aF
	aJ = aG
j:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(bj == 1) != 0 {
		goto c1
	}
c2:
	kn = m.G1
	if kn == 0 {
		goto c3
	}
	fU = aH
	fV = aI
	fW = aJ
c4:
	ko = m.G1
	if ko == 0 {
		goto c5
	}
	dd = fU
c6:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bj == 2) != 0 {
		goto c7
	}
c8:
	kt = m.G1
	if kt == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kD = m.G1
	if kD == 1 {
		h = ax
		i = az
		j = e
		k = J
		l = R
		n = F
		o = ay
		p = ah
		q = bi
		r = 0
		goto a
	}
	d = fX
	goto ay
cM:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 20
	jX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	K = jY
	aC = jZ
	aD = j2
	fL = j0
	fM = j1
	goto cN
k:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = dh
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = df
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 20
	fX = 0
	goto v
cO:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	bj = j9
	goto cP
cQ:
	kb = m.G0
	fN = kb - 16
	m.G0 = fN
	ai = base.B2i32(K == 0)
	aE = fN
	goto cR
cS:
	if ai != 0 {
		aH = aC
		aI = aD
		aJ = ai
		goto j
	}
	if K&3 != 0 {
		aH = aC
		aI = aD
		aJ = ai
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)))
	if kd&31 != 12 {
		aH = aC
		aI = aD
		aJ = ai
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(K+16)))
	fP = fO & -2
	da = fP
	aF = fO
	aG = fP
	goto cT
cU:
	bk = da
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 18006512 {
		fR = bk
		goto cZ
	}
	db = *(*int32)(unsafe.Add(a, uint32(bk+52)))
	if db != 0 {
		bk = db
		goto da
	}
	dc = db
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2295(m, aG, 18006512)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		de = dc
		df = aF
		dg = aG
		dh = 0
		goto k
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	fS = K + 20
	if aF&1 == 0 {
		goto db
	}
	bl = fS
dc:
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(bl+28))))
	if kk&14336 == 6144 {
		fU = bl
		fV = aF
		fW = aG
		goto c4
	}
	m.G0 = aE + 16
	fX = bl
	goto v
db:
	kj = *(*int32)(unsafe.Add(a, uint32(fS)))
	bl = kj
	goto dc
c1:
	m.StepsLeft = b - 1
	Fn2296(m, K, 16858794)
	a = m.M
	b = m.StepsLeft
	fT = 1
	km = m.G1
	if km == fT {
		de = aH
		df = aI
		dg = aJ
		dh = fT
		goto k
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	kp = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	kq = Fn4331(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE))) = kq
	dd = kp
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2269(m, dd, 16957079, aE)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		de = dd
		df = fV
		dg = fW
		dh = 2
		goto k
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	y2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y2
	bm = c + 32
	aL = c + 56
	goto aA
aB:
	m.StepsLeft = b - 1
	kG = Fn6496(m, bm, aL)
	a = m.M
	b = m.StepsLeft
	fY = 1
	kH = m.G1
	if kH == fY {
		h = bm
		i = aL
		j = e
		k = J
		l = R
		n = F
		o = ay
		p = ah
		q = d
		r = fY
		goto a
	}
	fZ = kG
	goto aC
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bn = base.B2i32(f0&1 == 0)
	w = f0
	goto aE
aF:
	if bn != 0 {
		dr = bn
		bs = aL
		aj = R
		aO = ah
		goto aJ
	}
	W = w >> 1
	if 67436 <= W {
		goto dd
	}
	f1 = 2
	if 1899 < W {
		goto de
	}
	di = 1900
	dj = di - W
	f2 = 0
	f3 = base.B2i32(f2 <= W-1073743725)
	if f3 == f2 {
		goto df
	}
	bo = f3
	bp = di
	aM = dj
	dk = f1
	goto aG
dd:
	an = W
	x = 67435
	ao = R
	f = w - 134870
	goto b
de:
	an = W
	x = W
	ao = R
	f = f1
	goto b
df:
	f4 = 1
	f5 = dj << (uint(f4) % 32)
	an = f5
	x = di
	ao = dj
	f = f5 | f4
	goto b
aH:
	dl = 0
	kL = m.G1
	if kL == 2 {
		goto dg
	}
	aN = aM
	f6 = dl
	f7 = dl
dh:
	kT = m.G1
	if kT == 2 {
		goto di
	}
	f8 = dl
dj:
	k0 = m.G1
	if k0 == 0 {
		goto dk
	}
	bq = f6
	br = f7
dl:
	k2 = m.G1
	ga = 0
	if base.B2i32(k2 == ga)|base.B2i32(f8 == ga) != 0 {
		goto dm
	}
	X = bq
dn:
	k5 = m.G1
	if k5 == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lg = m.G1
	if lg == 1 {
		h = bo
		i = bp
		j = e
		k = J
		l = aM
		n = F
		o = w
		p = dk
		q = d
		r = 2
		goto a
	}
	dq = ge
	goto aI
dg:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 12
	kP = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(dm)))
	kR = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	aN = kQ
	f6 = kR
	f7 = kS
	goto dh
dp:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = 0
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aN
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = br
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 12
	ge = 0
	goto w
di:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	f8 = kZ
	goto dj
dk:
	f9 = aN >> 31
	k1 = *(*int32)(unsafe.Add(a, _consts[39]))
	bq = k1
	br = f9 ^ aN - f9
	goto dl
dm:
	dn = 1
	m.StepsLeft = b - 1
	k3 = Fn1529(m, bq, dn, dn)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == dn {
		goto dp
	}
	X = k3
	goto dn
do:
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if do&16384 != 0 {
		goto dq
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = br
	gc = do
	gd = 1
dr:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = gd
	if aN < 0 {
		goto ds
	}
dt:
	ge = X
	goto w
dq:
	gb = do&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(X))) = gb
	gc = gb
	gd = br
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(X))) = gc & -8193
	goto dt
aK:
	lj = m.G1
	if lj == 2 {
		goto du
	}
	Y = w
dv:
	lq = m.G1
	if lq == 2 {
		goto dw
	}
	gf = 0
dx:
	lx = m.G1
	if lx == 0 {
		goto dy
	}
	ds = Y
dz:
	lz = m.G1
	gh = 0
	if base.B2i32(lz == gh)|base.B2i32(gf == gh) != 0 {
		goto dA
	}
dB:
	lB = m.G1
	if lB == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lM = m.G1
	if lM == 1 {
		h = dr
		i = bs
		j = e
		k = J
		l = aj
		n = F
		o = w
		p = aO
		q = d
		r = 3
		goto a
	}
	du = dt
	goto aL
du:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	Y = lp
	goto dv
dD:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = gi
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	gj = 4
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + gj
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = ds
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + gj
	dt = 0
	goto l
dw:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	gf = lw
	goto dx
dy:
	if Y&1 != 0 {
		goto dE
	}
	if Y == 0 {
		goto m
	}
	if Y&2 != 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gg&31 != 10 {
		goto m
	}
	dt = int32(uint32(gg&8192) >> 13)
	goto l
dE:
	dt = base.B2i32(1 < Y)
	goto l
m:
	ly = *(*int32)(unsafe.Add(a, _consts[31]))
	ds = ly
	goto dz
dA:
	gi = 0
	m.StepsLeft = b - 1
	Fn2269(m, ds, 16818956, gi)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		goto dD
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ak = du
	goto aN
aO:
	if ak != 0 {
		gu = bs
		dA = aO
		goto aS
	}
	bt = 67435
	goto aP
aQ:
	dv = 0
	lQ = m.G1
	if lQ == 2 {
		goto dF
	}
	al = w
	Z = 134871
	gk = dv
	gl = dv
dG:
	lZ = m.G1
	if lZ == 2 {
		goto dH
	}
	aP = dv
dI:
	l9 = m.G1
	if l9 == 0 {
		goto dJ
	}
	A = gk
	bv = gl
dK:
	mb = m.G1
	if bv != 0 {
		goto dL
	}
	gn = 1
dM:
	if gn != 0 {
		goto dN
	}
	G = al
dO:
	mg = m.G1
	if mg != 0 {
		goto dP
	}
	aQ = base.B2i32(G == 0)
dQ:
	mh = m.G1
	if mh == 0 {
		goto dR
	}
dS:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(aP == 1) != 0 {
		goto dT
	}
	dx = G
dU:
	mm = m.G1
	if mm == 0 {
		dy = dx
		goto x
	}
	aR = dx
n:
	mn = m.G1
	if mn == 0 {
		goto dV
	}
	bw = aR
	bx = Z
dW:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(aP == 2) != 0 {
		goto dX
	}
dY:
	mq = m.G1
	if mq == 0 {
		goto dZ
	}
	by = bw
d0:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(aP == 3) != 0 {
		goto d1
	}
	gs = by
d2:
	dy = gs
x:
	mw = m.G1
	if mw == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mG = m.G1
	if mG == 1 {
		h = ak
		i = bt
		j = e
		k = J
		l = aj
		n = F
		o = w
		p = aO
		q = d
		r = 4
		goto a
	}
	dz = gt
	goto aR
dF:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 16
	lU = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(bu)))
	lW = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	al = lV
	Z = lY
	gk = lW
	gl = lX
	goto dG
c:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = bC
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bB
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 16
	gt = 0
	goto y
dH:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	aP = l8
	goto dI
dJ:
	ma = m.G0
	gm = ma - 16
	m.G0 = gm
	A = gm
	bv = base.B2i32(al&1 == 0)
	goto dK
dL:
	gn = mb
	goto dM
dN:
	mc = m.G1
	gp = 0
	if base.B2i32(mc == gp)|base.B2i32(aP == gp) != 0 {
		goto d4
	}
	dw = al
d5:
	mf = m.G1
	if mf == 0 {
		dy = dw
		goto x
	}
	G = dw
	goto dO
d4:
	m.StepsLeft = b - 1
	md = Fn4193(m, al, Z)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		bz = al
		bA = Z
		bB = bv
		bC = 0
		goto c
	}
	dw = md
	goto d5
dP:
	aQ = bv
	goto dQ
dR:
	if aQ != 0 {
		aR = G
		goto n
	}
	if G&2 != 0 {
		aR = G
		goto n
	}
	mi = *(*int32)(unsafe.Add(a, uint32(G)))
	if mi&31 != 10 {
		aR = G
		goto n
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	mk = Fn1589(m, G, Z)
	a = m.M
	b = m.StepsLeft
	gq = 1
	ml = m.G1
	if ml == gq {
		bz = G
		bA = Z
		bB = aQ
		bC = gq
		goto c
	}
	dx = mk
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Z
	bw = A + 12
	bx = A + 8
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn4157(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		bz = bw
		bA = bx
		bB = aQ
		bC = 2
		goto c
	}
	goto dY
dZ:
	mr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(A)+12))
	by = ms
	goto d0
d1:
	gr = 1
	m.StepsLeft = b - 1
	mu = Fn6899(m, by, 45, gr, A)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == gr {
		bz = by
		bA = bx
		bB = aQ
		bC = 3
		goto c
	}
	gs = mu
	goto d2
d3:
	m.G0 = A + 16
	gt = dy
	goto y
aT:
	dB = gu
	goto aU
aV:
	dC = 0
	mK = m.G1
	if mK == 2 {
		goto d6
	}
	am = 3801
	aa = w
	gv = dC
	gw = dC
d7:
	mT = m.G1
	if mT == 2 {
		goto d8
	}
	aS = dC
d9:
	m0 = m.G1
	if m0 == 0 {
		goto ea
	}
	B = gv
	bF = gw
eb:
	m2 = m.G1
	if bF != 0 {
		goto ec
	}
	gy = 1
ed:
	if gy != 0 {
		goto ee
	}
	H = am
ef:
	m7 = m.G1
	if m7 != 0 {
		goto eg
	}
	aT = base.B2i32(H == 0)
eh:
	m8 = m.G1
	if m8 == 0 {
		goto ei
	}
ej:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(aS == 1) != 0 {
		goto ek
	}
	dE = H
el:
	nd = m.G1
	if nd == 0 {
		dF = dE
		goto z
	}
	aU = dE
o:
	ne = m.G1
	if ne == 0 {
		goto em
	}
	bG = aU
	bH = aa
en:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(aS == 2) != 0 {
		goto eo
	}
ep:
	nh = m.G1
	if nh == 0 {
		goto eq
	}
	bI = bG
er:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(aS == 3) != 0 {
		goto es
	}
	gC = bI
et:
	dF = gC
z:
	nn = m.G1
	if nn == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nx = m.G1
	if nx == 1 {
		h = ak
		i = dB
		j = e
		k = J
		l = aj
		n = F
		o = w
		p = dA
		q = d
		r = 5
		goto a
	}
	gE = gD
	goto aW
d6:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 16
	mO = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(bE)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	am = mP
	aa = mS
	gv = mQ
	gw = mR
	goto d7
d:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = bM
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bL
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 16
	gD = 0
	goto A
d8:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	aS = mZ
	goto d9
ea:
	m1 = m.G0
	gx = m1 - 16
	m.G0 = gx
	B = gx
	bF = base.B2i32(am&1 == 0)
	goto eb
ec:
	gy = m2
	goto ed
ee:
	m3 = m.G1
	gz = 0
	if base.B2i32(m3 == gz)|base.B2i32(aS == gz) != 0 {
		goto ev
	}
	dD = am
ew:
	m6 = m.G1
	if m6 == 0 {
		dF = dD
		goto z
	}
	H = dD
	goto ef
ev:
	m.StepsLeft = b - 1
	m4 = Fn4193(m, am, aa)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		bJ = am
		bK = aa
		bL = bF
		bM = 0
		goto d
	}
	dD = m4
	goto ew
eg:
	aT = bF
	goto eh
ei:
	if aT != 0 {
		aU = H
		goto o
	}
	if H&2 != 0 {
		aU = H
		goto o
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if m9&31 != 10 {
		aU = H
		goto o
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	nb = Fn1589(m, H, aa)
	a = m.M
	b = m.StepsLeft
	gA = 1
	nc = m.G1
	if nc == gA {
		bJ = H
		bK = aa
		bL = aT
		bM = gA
		goto d
	}
	dE = nb
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	bG = B + 12
	bH = B + 8
	goto en
eo:
	m.StepsLeft = b - 1
	Fn4157(m, bG, bH)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		bJ = bG
		bK = bH
		bL = aT
		bM = 2
		goto d
	}
	goto ep
eq:
	ni = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bI = nj
	goto er
es:
	gB = 1
	m.StepsLeft = b - 1
	nl = Fn6899(m, bI, 45, gB, B)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == gB {
		bJ = bI
		bK = bH
		bL = aT
		bM = 3
		goto d
	}
	gC = nl
	goto et
eu:
	m.G0 = B + 16
	gD = dF
	goto A
aX:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bO = nz
	bP = c + 48
	bQ = c + 52
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6574(m, bO, 3, bP, bQ)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		h = bO
		i = x
		j = e
		k = bP
		l = bQ
		n = F
		o = w
		p = f
		q = d
		r = 6
		goto a
	}
	goto a0
a1:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gF = 1
	gG = nD >> (uint(gF) % 32)
	gH = 1000
	gI = base.I32_div_s(gG, gH)
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ab = gI
	bR = gJ
	u = gG - gI*gH
	bS = base.B2i32(gJ&gF == 0)
	goto a2
a3:
	if bS != 0 {
		dO = bR
		gX = bS
		goto a7
	}
	dG = u + bR>>1
	gK = 0
	gL = base.B2i32(dG+1073741824 < gK)
	if gL != gK {
		aV = dG
		dH = gL
		goto a4
	}
	gM = 1
	gN = dG << (uint(gM) % 32)
	dP = gN
	t = gN | gM
	goto t
a5:
	dI = 0
	nG = m.G1
	if nG == 2 {
		goto ex
	}
	aW = aV
	gO = dI
	gP = dI
ey:
	nO = m.G1
	if nO == 2 {
		goto ez
	}
	gQ = dI
eA:
	nV = m.G1
	if nV == 0 {
		goto eB
	}
	bT = gO
	bU = gP
eC:
	nX = m.G1
	gS = 0
	if base.B2i32(nX == gS)|base.B2i32(gQ == gS) != 0 {
		goto eD
	}
	ac = bT
eE:
	n0 = m.G1
	if n0 == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ob = m.G1
	if ob == 1 {
		h = ab
		i = x
		j = e
		k = aV
		l = u
		n = dH
		o = w
		p = f
		q = d
		r = 7
		goto a
	}
	dN = gW
	goto a6
ex:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 12
	nK = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	nM = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	aW = nL
	gO = nM
	gP = nN
	goto ey
eG:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = 0
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aW
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = bU
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 12
	gW = 0
	goto B
ez:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	gQ = nU
	goto eA
eB:
	gR = aW >> 31
	nW = *(*int32)(unsafe.Add(a, _consts[39]))
	bT = nW
	bU = gR ^ aW - gR
	goto eC
eD:
	dK = 1
	m.StepsLeft = b - 1
	nY = Fn1529(m, bT, dK, dK)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == dK {
		goto eG
	}
	ac = nY
	goto eE
eF:
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dL&16384 != 0 {
		goto eH
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = bU
	gU = dL
	gV = 1
eI:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = gV
	if aW < 0 {
		goto eJ
	}
eK:
	gW = ac
	goto B
eH:
	gT = dL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ac))) = gT
	gU = gT
	gV = bU
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, uint32(ac))) = gU & -8193
	goto eK
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dO
	gY = 1
	bV = u<<(uint(gY)%32) | gY
	bW = c + 16
	goto a9
ba:
	gZ = 1
	m.StepsLeft = b - 1
	of = Fn6899(m, bV, 43, gZ, bW)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == gZ {
		h = ab
		i = x
		j = e
		k = bV
		l = u
		n = bW
		o = w
		p = f
		q = d
		r = 8
		goto a
	}
	g0 = of
	goto bb
bc:
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g1 = 8
	g2 = int32(uint32(bX)>>(uint(g1)%32)) & 992
	oj = g2 | int32(uint32(bX)>>18)&31
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(oj)
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(ab)
	ok = int32(uint32(ab) >> (uint(g1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ok)
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	g3 = bX<<3&-67108864 | ol&63<<20 | ab
	om = int32(uint32(g3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(om)
	on = int32(uint32(g3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(on)
	if oi&14336 == 2048 {
		goto eL
	}
	g4 = -2147483648
eM:
	dQ = bX<<1&15360 - 1024 | (x<<14 - 31129600 | g4)
	oo = int32(uint32(dQ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+86)) = uint8(oo)
	g5 = int32(uint32(dQ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+85)) = uint8(g5)
	op = int32(uint32(dQ|g2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(op)
	aX = base.B2i32(f == 2)
	bY = g5
	goto bd
eL:
	g4 = -1073741824
	goto eM
be:
	g6 = oq
	goto bf
bg:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(g == 9) != 0 {
		goto eN
	}
	v = bY
eO:
	o1 = m.G1
	if o1 == 0 {
		goto eP
	}
	b2 = aX
	T = w
eQ:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(g == 10) != 0 {
		goto eR
	}
	as = b2
eS:
	pE = m.G1
	if pE == 0 {
		goto eT
	}
	b7 = x
eU:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(g == 11) != 0 {
		goto eV
	}
	em = b7
eW:
	qp = m.G1
	if qp == 0 {
		s = as
		cd = em
		V = v
		O = T
		goto bm
	}
	hK = as
	en = em
	eo = v
	ep = T
	goto bh
eN:
	dR = 0
	os = m.G1
	if os == 2 {
		goto eX
	}
	bZ = f
	ap = dR
	g7 = dR
eY:
	oA = m.G1
	if oA == 2 {
		goto eZ
	}
	g8 = dR
e0:
	oH = m.G1
	if oH == 0 {
		goto e1
	}
	aq = g7
e2:
	oJ = m.G1
	ha = 0
	if base.B2i32(oJ == ha)|base.B2i32(g8 == ha) != 0 {
		goto e3
	}
	S = bZ
e4:
	oM = m.G1
	if oM == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	o0 = m.G1
	if o0 == 1 {
		h = aX
		i = x
		j = e
		k = bY
		l = u
		n = t
		o = w
		p = f
		q = d
		r = 9
		goto a
	}
	v = hh
	goto eO
eX:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 12
	ow = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = *(*int32)(unsafe.Add(a, uint32(dS)))
	oy = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	bZ = ox
	ap = oz
	g7 = oy
	goto eY
e6:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = 0
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bZ
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = aq
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 12
	hh = 0
	goto C
eZ:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	g8 = oG
	goto e0
e1:
	oI = m.G0
	g9 = oI - 16
	m.G0 = g9
	aq = g9
	goto e2
e3:
	m.StepsLeft = b - 1
	oK = Fn4372(m, bZ)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		goto e6
	}
	S = oK
	goto e4
e5:
	if S&1 != 0 {
		goto e7
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)))
	if hc&16384 == 0 {
		goto e8
	}
	dT = S + 12
	hd = int32(uint32(hc)>>15) & 511
e9:
	b0 = dT
	dU = hd<<2 + dT
fa:
	aY = dU
	dV = b0 - dU
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) <= uint32(b0) {
		goto fc
	}
	he = 4
	hf = aY - he
	oP = *(*int32)(unsafe.Add(a, uint32(hf)))
	if oP == 0 {
		aY = hf
		dV = dV + he
		goto fb
	}
fc:
	if aY == b0 {
		goto fd
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	hg = base.I32_clz(oQ)
	if ap != 0 {
		goto fe
	}
ff:
	dX = 0 - (dV + int32(uint32(hg)>>3))
D:
	m.G0 = aq + 16
	hh = dX
	goto C
e7:
	hb = S >> 31
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = S>>1 ^ hb - hb
	b0 = aq + 12
	dU = aq + 16
	goto fa
e8:
	oN = *(*int32)(unsafe.Add(a, uint32(S+16)))
	oO = *(*int32)(unsafe.Add(a, uint32(S+12)))
	dT = oN
	hd = oO
	goto e9
fd:
	dW = 0
	if ap == dW {
		dX = dW
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	dX = dW
	goto D
fe:
	*(*int32)(unsafe.Add(a, uint32(ap))) = hg & 7
	goto ff
eP:
	o2 = base.B2i32(v < 0)
	if v < 0 {
		fy = o2
		c8 = x
		fz = e
		fA = v
		fB = u
		fC = t
		c9 = w
		fD = f
		fE = d
		goto s
	}
	b1 = c + 91
	if v == 0 {
		goto fg
	}
	if uint32(v) <= 122 {
		goto fh
	}
	if uint32(v) <= 4294967172 {
		goto fi
	}
	o5 = v - 5
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(o5)
	ar = 1
p:
	if ar < 0 {
		fy = ar
		c8 = x
		fz = e
		fA = v
		fB = u
		fC = t
		c9 = w
		fD = f
		fE = d
		goto s
	}
	hq = ar + 8
	b2 = hq + v
	T = hq
	goto eQ
fg:
	o3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(o3)
	ar = 1
	goto p
fh:
	o4 = v + 5
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(o4)
	ar = 1
	goto p
E:
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(hp)
	ar = ho + 1
	goto p
e:
	ho = a0
	hp = 0 - a0
	goto E
f:
	ho = aZ
	hp = aZ
	goto E
fj:
	hj = 2
	*(*uint8)(unsafe.Add(a, uint32(c+93))) = uint8(hi)
	hk = v >> 16
	switch hk + 1 {
	case 0:
		a0 = hj
		goto e
	case 1:
		aZ = hj
		goto f
	default:
	}
	hl = 3
	*(*uint8)(unsafe.Add(a, uint32(c+94))) = uint8(hk)
	hm = v >> 24
	switch hm + 1 {
	case 0:
		a0 = hl
		goto e
	case 1:
		aZ = hl
		goto f
	default:
	}
	hn = 4
	*(*uint8)(unsafe.Add(a, uint32(c+95))) = uint8(hm)
	if v < 0 {
		a0 = hn
		goto e
	}
	aZ = hn
	goto f
fi:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c+92))) = uint8(v)
	hi = v >> 8
	switch hi + dZ {
	case 0:
		a0 = dZ
		goto e
	case 1:
		aZ = dZ
		goto f
	default:
		goto fj
	}
eR:
	b3 = 0
	o7 = m.G1
	if o7 == 2 {
		goto fk
	}
	b5 = b3
	d0 = b2
	hr = b3
	hs = b3
fl:
	pg = m.G1
	if pg == 2 {
		goto fm
	}
	ht = b3
fn:
	pn = m.G1
	if pn == 0 {
		goto fo
	}
	d1 = hr
	d2 = hs
fp:
	pq = m.G1
	hu = 0
	if base.B2i32(pq == hu)|base.B2i32(ht == hu) != 0 {
		goto fq
	}
	hv = b5
fr:
	pt = m.G1
	if pt == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pD = m.G1
	if pD == 1 {
		h = b2
		i = x
		j = e
		k = v
		l = u
		n = t
		o = T
		p = f
		q = d
		r = 10
		goto a
	}
	as = hw
	goto eS
fk:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 16
	pb = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(b4)))
	pd = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = pc
	d0 = pd
	hr = pf
	hs = pe
	goto fl
ft:
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = 0
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 4
	pz = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = d1
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 16
	hw = 0
	goto F
fm:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	ht = pm
	goto fn
fo:
	po = *(*int32)(unsafe.Add(a, _consts[1]))
	pp = *(*int32)(unsafe.Add(a, _consts[2]))
	d1 = pp
	d2 = po
	goto fp
fq:
	m.StepsLeft = b - 1
	pr = Fn5801(m, d1, b5, d0, d2)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		goto ft
	}
	hv = pr
	goto fr
fs:
	hw = hv
	goto F
eT:
	hx = as + 16
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if pF&32 != 0 {
		goto fu
	}
	d3 = hx
fv:
	if T != 0 {
		goto fw
	}
fx:
	b7 = d3 + T
	goto eU
fu:
	pG = *(*int32)(unsafe.Add(a, uint32(hx)))
	d3 = pG
	goto fv
fw:
	base.MemoryCopy(m, d3, c+83, T)
	goto fx
eV:
	a1 = 0
	pI = m.G1
	if pI == 2 {
		goto fy
	}
	a2 = f
	d4 = b7
	d5 = v
	d6 = 1
	d7 = a1
	d8 = 34
	hy = a1
	d9 = a1
	ea = a1
fz:
	pW = m.G1
	if pW == 2 {
		goto fA
	}
	eb = a1
fB:
	p3 = m.G1
	if p3 == 0 {
		goto fC
	}
	U = hy
fD:
	p5 = m.G1
	hz = 0
	if base.B2i32(p5 == hz)|base.B2i32(eb == hz) != 0 {
		goto fE
	}
	ed = a2
fF:
	p8 = m.G1
	if p8 == 0 {
		goto fG
	}
	b8 = ed
	ek = d9
	el = ea
fH:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(eb == 1) != 0 {
		goto fI
	}
	hE = b8
fJ:
	qe = m.G1
	if qe == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qo = m.G1
	if qo == 1 {
		h = as
		i = b7
		j = e
		k = v
		l = u
		n = t
		o = T
		p = f
		q = d
		r = 11
		goto a
	}
	em = hJ
	goto eW
fy:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 36
	pM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(L)))
	pO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(L)+20))
	pS = *(*int32)(unsafe.Add(a, uint32(L)+24))
	pT = *(*int32)(unsafe.Add(a, uint32(L)+28))
	pU = *(*int32)(unsafe.Add(a, uint32(L)+32))
	pV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a2 = pN
	d4 = pV
	d5 = pO
	d6 = pP
	d7 = pQ
	d8 = pR
	hy = pS
	d9 = pT
	ea = pU
	goto fz
H:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = hI
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(N))) = hF
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = hG
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = hH
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 36
	hJ = 0
	goto G
fA:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 4
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	eb = p2
	goto fB
fC:
	p4 = m.G0
	ec = p4 - 16
	m.G0 = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = a2
	U = ec
	goto fD
fE:
	m.StepsLeft = b - 1
	p6 = Fn4372(m, a2)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		hF = a2
		hG = d9
		hH = ea
		hI = 0
		goto H
	}
	ed = p6
	goto fF
fG:
	hA = U + 12
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(hA))) = ed
	hB = 1
	ad = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ad&hB != 0 {
		goto fL
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ef&8192 != 0 {
		goto fM
	}
	eg = -1
fN:
	if ef&16384 == 0 {
		goto fO
	}
	eh = int32(uint32(ef)>>15) & 511
	ei = eg
	ej = ad + 12
I:
	b8 = ej
	ek = eh
	el = ei
	goto fH
fL:
	hC = 1
	ee = ad >> 31
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ad>>(uint(hC)%32) ^ ee - ee
	eh = hB
	ei = ee | hC
	ej = U + 8
	goto I
fM:
	eg = 1
	goto fN
fO:
	p9 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	qa = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	eh = p9
	ei = eg
	ej = qa
	goto I
fI:
	m.StepsLeft = b - 1
	qc = Fn1549(m, el, b8, ek, d4, d5, d6, d7, d8)
	a = m.M
	b = m.StepsLeft
	hD = 1
	qd = m.G1
	if qd == hD {
		hF = b8
		hG = ek
		hH = el
		hI = hD
		goto H
	}
	hE = qc
	goto fJ
fK:
	m.G0 = U + 16
	hJ = hE
	goto G
bi:
	b9 = hK
	goto bj
bk:
	eq = 0
	qs = m.G1
	if qs == 2 {
		goto fP
	}
	cb = b9
	er = 8
	hL = eq
	hM = eq
fQ:
	qB = m.G1
	if qB == 2 {
		goto fR
	}
	hN = eq
fS:
	qI = m.G1
	if qI == 0 {
		goto fT
	}
	es = hL
	et = hM
fU:
	qL = m.G1
	hO = 0
	if base.B2i32(qL == hO)|base.B2i32(hN == hO) != 0 {
		goto fV
	}
	hP = cb
fW:
	qO = m.G1
	if qO == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qY = m.G1
	if qY == 1 {
		h = b9
		i = en
		j = e
		k = eo
		l = u
		n = t
		o = ep
		p = f
		q = d
		r = 12
		goto a
	}
	hR = hQ
	goto bl
fP:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 16
	qw = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = *(*int32)(unsafe.Add(a, uint32(ca)))
	qy = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = qx
	er = qy
	hL = qA
	hM = qz
	goto fQ
fY:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = 0
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = es
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 16
	hQ = 0
	goto J
fR:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	hN = qH
	goto fS
fT:
	qJ = *(*int32)(unsafe.Add(a, _consts[1]))
	qK = *(*int32)(unsafe.Add(a, _consts[2]))
	es = qK
	et = qJ
	goto fU
fV:
	m.StepsLeft = b - 1
	qM = Fn5801(m, es, cb, er, et)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		goto fY
	}
	hP = qM
	goto fW
fX:
	hQ = hP
	goto J
bn:
	m.StepsLeft = b - 1
	Fn6783(m, s, e)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		h = s
		i = cd
		j = e
		k = V
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 13
		goto a
	}
	goto bo
bp:
	q2 = m.G1
	if q2 == 2 {
		goto fZ
	}
	ce = t
	eu = 1
f0:
	q9 = m.G1
	ra = m.G1
	if ra == 2 {
		goto f1
	}
	hT = 0
f2:
	if base.B2i32(q9 == 0)|base.B2i32(hT == 0) != 0 {
		goto f3
	}
	hU = ce
f4:
	rj = m.G1
	if rj == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rt = m.G1
	if rt == 1 {
		h = s
		i = cd
		j = e
		k = V
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 14
		goto a
	}
	cf = hW
	goto bq
fZ:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(hS)))
	q8 = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	ce = q7
	eu = q8
	goto f0
f6:
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = 0
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 4
	rp = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = ce
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = eu
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 8
	hW = 0
	goto K
f1:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	hT = rg
	goto f2
f3:
	m.StepsLeft = b - 1
	rh = Fn1399(m, ce, eu)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		goto f6
	}
	hU = rh
	goto f4
f5:
	hW = hU
	goto K
br:
	if cf != 0 {
		eM = cf
		cv = V
		goto u
	}
	cg = base.B2i32(t == 0)
	goto bs
bt:
	if cg != 0 {
		co = cg
		at = V
		goto g
	}
	hX = t & 3
	if hX != 0 {
		co = hX
		at = V
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	rw = base.B2i32(hY&31 != 15)
	if hY&31 != 15 {
		co = rw
		at = V
		goto g
	}
	rx = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ry = *(*int32)(unsafe.Add(a, _consts[40]))
	ch = ry
	ci = rx
	goto bu
bv:
	rA = m.G1
	if rA == 2 {
		goto f7
	}
	cj = s
	ew = ch
	ck = ci
f8:
	rI = m.G1
	if rI == 2 {
		goto f9
	}
	ex = 0
ga:
	rP = m.G1
	hZ = 0
	if base.B2i32(rP == hZ)|base.B2i32(ex == hZ) != 0 {
		goto gb
	}
gc:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(ex == 1) != 0 {
		goto gd
	}
ge:
	rU = m.G1
	if rU == 0 {
		goto gf
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r4 = m.G1
	if r4 == 1 {
		h = s
		i = ch
		j = e
		k = ci
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 15
		goto a
	}
	h3 = h2
	goto bw
f7:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 12
	rE = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = *(*int32)(unsafe.Add(a, uint32(ev)))
	rG = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	cj = rF
	ew = rG
	ck = rH
	goto f8
M:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = h1
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = cj
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ck
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 12
	h2 = 0
	goto L
f9:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	ex = rO
	goto ga
gb:
	m.StepsLeft = b - 1
	Fn6772(m, cj)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		h1 = 0
		goto M
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	rS = Fn6775(m, cj, ew, ck)
	a = m.M
	b = m.StepsLeft
	h0 = 1
	rT = m.G1
	if rT == h0 {
		h1 = h0
		goto M
	}
	goto ge
gf:
	h2 = ck
	goto L
bx:
	r6 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	r7 = *(*int32)(unsafe.Add(a, _consts[41]))
	cl = r7
	a3 = r6
	goto by
bz:
	r9 = m.G1
	if r9 == 2 {
		goto gg
	}
	cm = s
	eA = cl
	cn = a3
gh:
	sh = m.G1
	if sh == 2 {
		goto gi
	}
	eB = 0
gj:
	so = m.G1
	h4 = 0
	if base.B2i32(so == h4)|base.B2i32(eB == h4) != 0 {
		goto gk
	}
gl:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(eB == 1) != 0 {
		goto gm
	}
gn:
	st = m.G1
	if st == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sD = m.G1
	if sD == 1 {
		h = s
		i = cl
		j = e
		k = a3
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 16
		goto a
	}
	eD = h7
	goto bA
gg:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 12
	sd = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(sd)))
	se = *(*int32)(unsafe.Add(a, uint32(ez)))
	sf = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	cm = se
	eA = sf
	cn = sg
	goto gh
O:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = h6
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cm
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = cn
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 12
	h7 = 0
	goto N
gi:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 4
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	eB = sn
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn6772(m, cm)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		h6 = 0
		goto O
	}
	goto gl
gm:
	m.StepsLeft = b - 1
	sr = Fn6775(m, cm, eA, cn)
	a = m.M
	b = m.StepsLeft
	h5 = 1
	ss = m.G1
	if ss == h5 {
		h6 = h5
		goto O
	}
	goto gn
gp:
	h7 = cn
	goto N
bB:
	sG = *(*int32)(unsafe.Add(a, _consts[40]))
	cp = sG
	goto bC
bD:
	sI = m.G1
	if sI == 2 {
		goto gq
	}
	cq = s
	eF = cp
	cr = t
gr:
	sQ = m.G1
	if sQ == 2 {
		goto gs
	}
	eG = 0
gt:
	sX = m.G1
	h8 = 0
	if base.B2i32(sX == h8)|base.B2i32(eG == h8) != 0 {
		goto gu
	}
gv:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(eG == 1) != 0 {
		goto gw
	}
gx:
	s2 = m.G1
	if s2 == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tc = m.G1
	if tc == 1 {
		h = s
		i = cp
		j = e
		k = at
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 17
		goto a
	}
	ic = ib
	goto bE
gq:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 12
	sM = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(sM)))
	sN = *(*int32)(unsafe.Add(a, uint32(eE)))
	sO = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	cq = sN
	eF = sO
	cr = sP
	goto gr
Q:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = ia
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = cq
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = cr
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 12
	ib = 0
	goto P
gs:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 4
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	eG = sW
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn6772(m, cq)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		ia = 0
		goto Q
	}
	goto gv
gw:
	m.StepsLeft = b - 1
	s0 = Fn6775(m, cq, eF, cr)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	s1 = m.G1
	if s1 == h9 {
		ia = h9
		goto Q
	}
	goto gx
gy:
	ib = cr
	goto P
bF:
	te = *(*int32)(unsafe.Add(a, _consts[41]))
	cs = te
	goto bG
bH:
	tg = m.G1
	if tg == 2 {
		goto gz
	}
	ct = s
	eJ = cs
	cu = 3
gA:
	to = m.G1
	if to == 2 {
		goto gB
	}
	eK = 0
gC:
	tv = m.G1
	id = 0
	if base.B2i32(tv == id)|base.B2i32(eK == id) != 0 {
		goto gD
	}
gE:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(eK == 1) != 0 {
		goto gF
	}
gG:
	tA = m.G1
	if tA == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	tK = m.G1
	if tK == 1 {
		h = s
		i = cs
		j = e
		k = at
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 18
		goto a
	}
	ii = ih
	goto bI
gz:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(eI)))
	tm = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	ct = tl
	eJ = tm
	cu = tn
	goto gA
S:
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = ig
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 4
	tG = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ct
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = cu
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 12
	ih = 0
	goto R
gB:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	eK = tu
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn6772(m, ct)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == 1 {
		ig = 0
		goto S
	}
	goto gE
gF:
	m.StepsLeft = b - 1
	ty = Fn6775(m, ct, eJ, cu)
	a = m.M
	b = m.StepsLeft
	ie = 1
	tz = m.G1
	if tz == ie {
		ig = ie
		goto S
	}
	goto gG
gH:
	ih = cu
	goto R
bJ:
	cw = eM
	goto bK
bL:
	if cw != 0 {
		iA = cw
		cF = cv
		eW = u
		y = O
		goto bR
	}
	ij = base.I32_extend16_s(u)
	tN = base.I32_div_s(ij, int32(100))
	ik = 4
	eN = 10
	il = base.I32_div_s(ij, eN)
	im = base.I32_rem_s(base.I32_extend8_s(il), eN)
	tO = tN<<(uint(ik)%32) | im
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(tO)
	in = (u - il*eN) << (uint(ik) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(in)
	if in&240 != 0 {
		goto gI
	}
	io = 1
gJ:
	tP = *(*int32)(unsafe.Add(a, _consts[42]))
	a4 = tP
	cx = c + 44
	a5 = io
	cy = im
	goto bM
gI:
	io = 2
	goto gJ
bN:
	eO = 0
	tR = m.G1
	if tR == 2 {
		goto gK
	}
	cA = cx
	eP = a5
	ip = eO
	iq = eO
gL:
	t0 = m.G1
	if t0 == 2 {
		goto gM
	}
	ir = eO
gN:
	t7 = m.G1
	if t7 == 0 {
		goto gO
	}
	eQ = ip
	eR = iq
gP:
	ua = m.G1
	is = 0
	if base.B2i32(ua == is)|base.B2i32(ir == is) != 0 {
		goto gQ
	}
	it = cA
gR:
	ud = m.G1
	if ud == 0 {
		goto gS
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	un = m.G1
	if un == 1 {
		h = s
		i = a4
		j = e
		k = cx
		l = a5
		n = t
		o = cy
		p = f
		q = d
		r = 19
		goto a
	}
	cC = iu
	goto bO
gK:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 16
	tV = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = *(*int32)(unsafe.Add(a, uint32(cz)))
	tX = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = tW
	eP = tX
	ip = tZ
	iq = tY
	goto gL
gT:
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = 0
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 4
	uj = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = eQ
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 16
	iu = 0
	goto T
gM:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 4
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	ir = t6
	goto gN
gO:
	t8 = *(*int32)(unsafe.Add(a, _consts[1]))
	t9 = *(*int32)(unsafe.Add(a, _consts[2]))
	eQ = t9
	eR = t8
	goto gP
gQ:
	m.StepsLeft = b - 1
	ub = Fn5801(m, eQ, cA, eP, eR)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		goto gT
	}
	it = ub
	goto gR
gS:
	iu = it
	goto T
bP:
	up = m.G1
	if up == 2 {
		goto gU
	}
	cD = s
	eT = a4
	cE = cC
gV:
	ux = m.G1
	if ux == 2 {
		goto gW
	}
	eU = 0
gX:
	uE = m.G1
	iv = 0
	if base.B2i32(uE == iv)|base.B2i32(eU == iv) != 0 {
		goto gY
	}
gZ:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(eU == 1) != 0 {
		goto g0
	}
g1:
	uJ = m.G1
	if uJ == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	uT = m.G1
	if uT == 1 {
		h = s
		i = a4
		j = e
		k = cC
		l = a5
		n = t
		o = cy
		p = f
		q = d
		r = 20
		goto a
	}
	iz = iy
	goto bQ
gU:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 12
	ut = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(ut)))
	uu = *(*int32)(unsafe.Add(a, uint32(eS)))
	uv = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	uw = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	cD = uu
	eT = uv
	cE = uw
	goto gV
V:
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = ix
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + 4
	uP = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = cD
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = cE
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 12
	iy = 0
	goto U
gW:
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA - 4
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	eU = uD
	goto gX
gY:
	m.StepsLeft = b - 1
	Fn6772(m, cD)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		ix = 0
		goto V
	}
	goto gZ
g0:
	m.StepsLeft = b - 1
	uH = Fn6775(m, cD, eT, cE)
	a = m.M
	b = m.StepsLeft
	iw = 1
	uI = m.G1
	if uI == iw {
		ix = iw
		goto V
	}
	goto g1
g2:
	iy = cE
	goto U
bS:
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	a6 = base.B2i32(uV&14336 == 2048)
	goto bT
bU:
	if a6 != 0 {
		jc = a6
		cW = e
		cX = cF
		jd = eW
		cY = t
		goto cA
	}
	ae = 1
	goto bV
bW:
	a7 = 0
	uY = m.G1
	if uY == 2 {
		goto g3
	}
	P = e
	a9 = a7
	ba = a7
	iB = a7
	iC = a7
g4:
	u8 = m.G1
	if u8 == 2 {
		goto g5
	}
	cG = a7
g6:
	vf = m.G1
	if vf == 0 {
		goto g7
	}
	au = iB
	bb = iC
g8:
	vh = m.G1
	if vh == 0 {
		goto g9
	}
	eX = a9
	bc = ba
	bd = au
ha:
	vj = m.G1
	if vj == 0 {
		goto hb
	}
	eZ = eX
hc:
	vk = m.G1
	iG = 0
	if base.B2i32(vk == iG)|base.B2i32(cG == iG) != 0 {
		goto hd
	}
he:
	vm = m.G1
	if vm == 0 {
		goto hf
	}
	iH = eZ
hg:
	vn = m.G1
	if vn == 0 {
		goto hh
	}
	be = iH
	bf = bc
	bg = bd
q:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(cG == 1) != 0 {
		goto hi
	}
hj:
	vs = m.G1
	if vs == 0 {
		goto hk
	}
	iK = be
	iL = bf
	iM = bg
hl:
	vt = m.G1
	if vt == 0 {
		goto hm
	}
	e0 = iK
hn:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(cG == 2) != 0 {
		goto ho
	}
hp:
	vy = m.G1
	if vy == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	vI = m.G1
	if vI == 1 {
		h = s
		i = a6
		j = e
		k = cF
		l = ae
		n = t
		o = y
		p = f
		q = d
		r = 21
		goto a
	}
	C = iN
	goto bX
g3:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 20
	u2 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	u4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	u6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	u7 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	P = u3
	a9 = u4
	ba = u7
	iB = u5
	iC = u6
	goto g4
r:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = e4
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 4
	vE = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = P
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = e2
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 20
	iN = 0
	goto W
g5:
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb - 4
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	cG = ve
	goto g6
g7:
	vg = m.G0
	iD = vg - 16
	m.G0 = iD
	au = base.B2i32(P == 0)
	bb = iD
	goto g8
g9:
	if au != 0 {
		be = a9
		bf = ba
		bg = au
		goto q
	}
	if P&3 != 0 {
		be = a9
		bf = ba
		bg = au
		goto q
	}
	vi = *(*int32)(unsafe.Add(a, uint32(P)))
	if vi&31 != 12 {
		be = a9
		bf = ba
		bg = au
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P+16)))
	iF = iE & -2
	eX = iF
	bc = iE
	bd = iF
	goto ha
hb:
	cH = eX
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 18006512 {
		iH = cH
		goto hg
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cH+52)))
	if eY != 0 {
		cH = eY
		goto hr
	}
	eZ = eY
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn2295(m, bd, 18006512)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		e1 = eZ
		e2 = bc
		e3 = bd
		e4 = 0
		goto r
	}
	goto he
hf:
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	iI = P + 20
	if bc&1 == 0 {
		goto hs
	}
	cI = iI
ht:
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(cI+28))))
	if vp&14336 == 6144 {
		iK = cI
		iL = bc
		iM = bd
		goto hl
	}
	m.G0 = bb + 16
	iN = cI
	goto W
hs:
	vo = *(*int32)(unsafe.Add(a, uint32(iI)))
	cI = vo
	goto ht
hi:
	m.StepsLeft = b - 1
	Fn2296(m, P, 16858794)
	a = m.M
	b = m.StepsLeft
	iJ = 1
	vr = m.G1
	if vr == iJ {
		e1 = be
		e2 = bf
		e3 = bg
		e4 = iJ
		goto r
	}
	goto hj
hk:
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	vu = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	vv = Fn4331(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb))) = vv
	e0 = vu
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn2269(m, e0, 16957079, bb)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		e1 = e0
		e2 = iL
		e3 = iM
		e4 = 2
		goto r
	}
	goto hp
hq:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(C+28))))
	cJ = base.B2i32(iO&14336 == 2048)
	D = iO
	goto bZ
b0:
	if cJ != 0 {
		iT = cJ
		af = ae
		goto cg
	}
	cK = D & 16384
	goto b1
b2:
	if cK != 0 {
		cL = cK
		goto h
	}
	av = int32(uint32(D)>>11)&7 - 1
	goto b3
b4:
	switch av {
	case 0:
	case 1:
		e6 = av
		goto b8
	default:
		e8 = av
		goto cb
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	vO = Fn6489(m, e)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		h = s
		i = av
		j = e
		k = D
		l = ae
		n = C
		o = y
		p = f
		q = d
		r = 22
		goto a
	}
	e5 = vO
	goto b7
b9:
	m.StepsLeft = b - 1
	vS = Fn6506(m, e)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		h = s
		i = e6
		j = e
		k = D
		l = ae
		n = C
		o = y
		p = f
		q = d
		r = 23
		goto a
	}
	e7 = vS
	goto ca
cc:
	m.StepsLeft = b - 1
	vW = Fn6507(m, e)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		h = s
		i = e8
		j = e
		k = D
		l = ae
		n = C
		o = y
		p = f
		q = d
		r = 24
		goto a
	}
	iP = vW
	goto cd
ce:
	iQ = C + 16
	vZ = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = iQ
	iS = vZ
	goto cf
ch:
	cM = c + 44
	ag = c + 40
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn6574(m, af, 3, cM, ag)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		h = s
		i = cM
		j = ag
		k = D
		l = af
		n = C
		o = y
		p = f
		q = d
		r = 25
		goto a
	}
	goto ck
cl:
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cN = v4
	goto cm
cn:
	v6 = m.G1
	if v6 == 2 {
		goto hu
	}
	cO = cN
	e9 = 1
hv:
	wd = m.G1
	we = m.G1
	if we == 2 {
		goto hw
	}
	iV = 0
hx:
	if base.B2i32(wd == 0)|base.B2i32(iV == 0) != 0 {
		goto hy
	}
	iW = cO
hz:
	wn = m.G1
	if wn == 0 {
		goto hA
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wx = m.G1
	if wx == 1 {
		h = s
		i = cN
		j = ag
		k = D
		l = af
		n = C
		o = y
		p = f
		q = d
		r = 26
		goto a
	}
	fa = iY
	goto co
hu:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 8
	wa = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(wa)))
	wb = *(*int32)(unsafe.Add(a, uint32(iU)))
	wc = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	cO = wb
	e9 = wc
	goto hv
hB:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = 0
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 4
	wt = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = cO
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = e9
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 8
	iY = 0
	goto X
hw:
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh - 4
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	iV = wk
	goto hx
hy:
	m.StepsLeft = b - 1
	wl = Fn1399(m, cO, e9)
	a = m.M
	b = m.StepsLeft
	wm = m.G1
	if wm == 1 {
		goto hB
	}
	iW = wl
	goto hz
hA:
	iY = iW
	goto X
cp:
	cP = fa
	goto cq
cr:
	if cP != 0 {
		i6 = cP
		cS = af
		goto cv
	}
	wA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cQ = wA
	goto cs
ct:
	wC = m.G1
	if wC == 2 {
		goto hC
	}
	cR = cQ
hD:
	wJ = m.G1
	wK = m.G1
	if wK == 2 {
		goto hE
	}
	iZ = 0
hF:
	if base.B2i32(wJ == 0)|base.B2i32(iZ == 0) != 0 {
		goto hG
	}
	i2 = cR
hH:
	wT = m.G1
	if wT == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	w4 = m.G1
	if w4 == 1 {
		h = s
		i = cQ
		j = ag
		k = D
		l = af
		n = C
		o = y
		p = f
		q = d
		r = 27
		goto a
	}
	i5 = i4
	goto cu
hC:
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 4
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	cR = wI
	goto hD
hJ:
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = i0
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	i3 = 4
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + i3
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = cR
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + i3
	i4 = 0
	goto Y
hE:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 4
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	iZ = wQ
	goto hF
hG:
	i0 = 0
	i1 = 1
	m.StepsLeft = b - 1
	wR = Fn4375(m, cR, i0, i1)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == i1 {
		goto hJ
	}
	i2 = wR
	goto hH
hI:
	i4 = i2
	goto Y
cw:
	w6 = *(*int32)(unsafe.Add(a, _consts[43]))
	cT = w6
	goto cx
cy:
	w8 = m.G1
	if w8 == 2 {
		goto hK
	}
	cU = s
	fc = cT
	cV = cS
hL:
	xg = m.G1
	if xg == 2 {
		goto hM
	}
	fd = 0
hN:
	xn = m.G1
	i7 = 0
	if base.B2i32(xn == i7)|base.B2i32(fd == i7) != 0 {
		goto hO
	}
hP:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(fd == 1) != 0 {
		goto hQ
	}
hR:
	xs = m.G1
	if xs == 0 {
		goto hS
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	xC = m.G1
	if xC == 1 {
		h = s
		i = cT
		j = ag
		k = D
		l = cS
		n = C
		o = y
		p = f
		q = d
		r = 28
		goto a
	}
	jb = ja
	goto cz
hK:
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb - 12
	xc = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(xc)))
	xd = *(*int32)(unsafe.Add(a, uint32(fb)))
	xe = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	cU = xd
	fc = xe
	cV = xf
	goto hL
aa:
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = i9
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 4
	xy = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cU
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = cV
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB + 12
	ja = 0
	goto Z
hM:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	fd = xm
	goto hN
hO:
	m.StepsLeft = b - 1
	Fn6772(m, cU)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		i9 = 0
		goto aa
	}
	goto hP
hQ:
	m.StepsLeft = b - 1
	xq = Fn6775(m, cU, fc, cV)
	a = m.M
	b = m.StepsLeft
	i8 = 1
	xr = m.G1
	if xr == i8 {
		i9 = i8
		goto aa
	}
	goto hR
hS:
	ja = cV
	goto Z
cB:
	je = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cZ = base.B2i32(je == 2)
	z = je
	goto cC
cD:
	if cZ != 0 {
		c3 = cZ
		aw = z
		goto i
	}
	jf = z & 1
	if jf != 0 {
		c3 = jf
		aw = z
		goto i
	}
	xF = base.B2i32(z == 0)
	if z == 0 {
		fg = xF
		goto ab
	}
	jg = z & 2
	if jg != 0 {
		fg = jg
		goto ab
	}
	xG = *(*int32)(unsafe.Add(a, uint32(z)))
	ff = xG&31 - 5
	switch ff {
	case 0, 5:
		c3 = ff
		aw = z
		goto i
	default:
		fg = ff
	}
ab:
	fh = fg
	goto cE
cF:
	fi = 0
	xI = m.G1
	if xI == 2 {
		goto hT
	}
	c1 = z
	fj = 3761
	fk = fi
	fl = fi
hU:
	xR = m.G1
	xS = m.G1
	if xS == 2 {
		goto hV
	}
	jh = fi
hW:
	if base.B2i32(xR == 0)|base.B2i32(jh == 0) != 0 {
		goto hX
	}
	jj = c1
hY:
	x1 = m.G1
	if x1 == 0 {
		goto hZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	yb = m.G1
	if yb == 1 {
		h = s
		i = fh
		j = cW
		k = cX
		l = z
		n = cY
		o = y
		p = f
		q = d
		r = 29
		goto a
	}
	jl = jk
	goto cG
hT:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 16
	xM = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = *(*int32)(unsafe.Add(a, uint32(c0)))
	xO = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	xQ = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = xN
	fj = xO
	fk = xP
	fl = xQ
	goto hU
h0:
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = 0
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 4
	x7 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = fl
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 16
	jk = 0
	goto ac
hV:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 4
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	jh = xY
	goto hW
hX:
	ji = 1
	m.StepsLeft = b - 1
	xZ = Fn6923(m, c1, fj, fk, fl, ji)
	a = m.M
	b = m.StepsLeft
	x0 = m.G1
	if x0 == ji {
		goto h0
	}
	jj = xZ
	goto hY
hZ:
	jk = jj
	goto ac
cH:
	yd = *(*int32)(unsafe.Add(a, _consts[44]))
	c4 = yd
	goto cI
cJ:
	yf = m.G1
	if yf == 2 {
		goto h1
	}
	c5 = s
	fn = c4
	c6 = aw
h2:
	yn = m.G1
	if yn == 2 {
		goto h3
	}
	fo = 0
h4:
	yu = m.G1
	jm = 0
	if base.B2i32(yu == jm)|base.B2i32(fo == jm) != 0 {
		goto h5
	}
h6:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(fo == 1) != 0 {
		goto h7
	}
h8:
	yz = m.G1
	if yz == 0 {
		goto h9
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	yJ = m.G1
	if yJ == 1 {
		h = s
		i = c4
		j = cW
		k = cX
		l = aw
		n = cY
		o = y
		p = f
		q = d
		r = 30
		goto a
	}
	jq = jp
	goto cK
h1:
	yg = m.G2
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = yi - 12
	yj = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(yj)))
	yk = *(*int32)(unsafe.Add(a, uint32(fm)))
	yl = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	ym = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	c5 = yk
	fn = yl
	c6 = ym
	goto h2
ae:
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = jo
	yC = m.G2
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = yE + 4
	yF = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = c5
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = c6
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI + 12
	jp = 0
	goto ad
h3:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 4
	yr = m.G2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	fo = yt
	goto h4
h5:
	m.StepsLeft = b - 1
	Fn6772(m, c5)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == 1 {
		jo = 0
		goto ae
	}
	goto h6
h7:
	m.StepsLeft = b - 1
	yx = Fn6775(m, c5, fn, c6)
	a = m.M
	b = m.StepsLeft
	jn = 1
	yy = m.G1
	if yy == jn {
		jo = jn
		goto ae
	}
	goto h8
h9:
	jp = c6
	goto ad
cL:
	m.G0 = c + 96
	m.StepsLeft = b
	return s
ap:
	jr = 1
	m.StepsLeft = b - 1
	Fn6875(m, c7, 0, jr)
	a = m.M
	b = m.StepsLeft
	yM = m.G1
	if yM == jr {
		h = c7
		i = fq
		j = fr
		k = fs
		l = ft
		n = fu
		o = fv
		p = fw
		q = fx
		r = 31
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c9
	if c8 == 1900 {
		goto ia
	}
	js = 16847028
ib:
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	yP = *(*int32)(unsafe.Add(a, _consts[3]))
	fF = yP
	goto at
ia:
	js = 16834898
	goto ib
au:
	m.StepsLeft = b - 1
	Fn2269(m, fF, 16909242, c)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		h = fF
		i = c8
		j = fz
		k = fA
		l = fB
		n = fC
		o = c9
		p = fD
		q = fE
		r = 32
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6561(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	fU = *(*int32)(unsafe.Add(a, _consts[45]))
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
	jJ = Fn5880(m, bA)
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
	Fn5884(m, bB)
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
	jU = Fn1558(m, bD, bC, bE, 0, an, 7)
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
	Fn1563(m, bF)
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
	kf = Fn4372(m, V)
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
	kk = Fn6586(m, ab)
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
	kN = Fn5880(m, bT)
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
	Fn5884(m, bU)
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
	kY = Fn1558(m, bW, bV, bX, 0, ar, 7)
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
	Fn1563(m, bY)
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
	lk = Fn4175(m, W)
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
	Fn6601(m, w)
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
	lQ = Fn5880(m, cd)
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
	Fn5884(m, ce)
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
	l4 = Fn1558(m, cg, cf, ch, 0, aw, 7)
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
	Fn1563(m, ci)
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
	mq = Fn4175(m, Q)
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
	mT = Fn5880(m, cx)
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
	Fn5884(m, cy)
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
	m4 = Fn1558(m, cA, cz, cB, 0, aA, 7)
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
	Fn1563(m, cC)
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
	nq = Fn4175(m, R)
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
	nV = Fn5880(m, cR)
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
	Fn5884(m, cS)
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
	n6 = Fn1558(m, cU, cT, cV, 0, aE, 7)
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
	Fn1563(m, cW)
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
	os = Fn4175(m, S)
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
	oV = Fn5880(m, dc)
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
	Fn5884(m, dd)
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
	o6 = Fn1558(m, df, de, dg, 0, aH, 7)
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
	Fn1563(m, dh)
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
	pq = Fn6500(m, I)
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
		pJ = *(*int32)(unsafe.Add(a, _consts[39]))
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
	pL = Fn1529(m, do, 2, hV)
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
	p4 = Fn1590(m, O, 2000000001)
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
	p9 = Fn6899(m, aK, 42, h3, L)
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
	qy = Fn1780(m, J, Z)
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
	qF = Fn6986(m, J, 3729, e7, dz)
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
	qJ = Fn4366(m, J, 15, 16837081, 16820955)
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
	qM = Fn5154(m, e9, aj)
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
	q6 = Fn6587(m, ak, dF)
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
	Fn6596(m, w)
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
	Fn6875(m, bn, io, 8)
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
	Fn2269(m, dU, 16864343, 0)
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
	Fn2269(m, dV, 16864343, 0)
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
	Fn2269(m, dW, 16864343, 0)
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
	Fn2269(m, fI, 16864343, 0)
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
func Fn6584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, en, eo, ep, eq, er, G, es, et, eu, ev, ew, ex, ey, ez, o int32
	var d, c, bL, cU, cV, w, cW, eA, eB, eC, eD, eE, eF, eG, e, eH int32
	var eI, cX, bM, eJ, eK, H, aT, q, eL, eM, X, eN, cY, eO, cZ, eP int32
	var eQ, bN, eR, Y, eS, eT, bO, c0, eU, eV, eW, Z, bP, eX, c1, eY int32
	var eZ, c2, e0, bQ, e1, aa, e2, e3, S, e4, e5, aU, e6, bR, c3, c4 int32
	var bS, bT, aV, e7, e8, e9, T, fa, bU, c5, ab, fb, fc, aW, aX, aY int32
	var ac, fd, c6, fe, ff, fg, fh, fi, ad, fj, fk, fl, fm, fn, aZ, bV int32
	var bW, bX, bY, fo, fp, fq, fr, fs, ft, fu, fv, c7, c8, fw, fx, c9 int32
	var fy, fz, fA, fB, fC, fD, fE, ae, fF, fG, fH, da, fI, af, fJ, db int32
	var dc, x, u, n, y, fK, fL, fM, fN, fO, bZ, b0, ag, a0, fP, dd int32
	var fQ, fR, fS, ah, fT, fU, fV, fW, fX, ai, fY, fZ, f0, f1, f2, C int32
	var aj, ak, de, df, f3, f4, f5, f6, f7, f8, f9, a1, ga, gb, dg, U int32
	var al, gc, gd, dh, di, b1, am, an, ge, a2, b2, b3, gf, dj, gg, gh int32
	var dk, gi, dl, gj, a3, gk, ao, ap, aq, gl, dm, gm, gn, dn, do, dp int32
	var gp, gq, gr, b4, gs, gt, gu, b5, b6, b7, b8, gv, gw, gx, gy, gz int32
	var gA, ar, gB, gC, gD, dq, gE, r, gF, dr, a4, b9, gG, gH, gI, ds int32
	var K, a5, gJ, gK, ca, cb, gL, gM, a6, gN, dt, du, a7, a8, gO, a9 int32
	var gP, dv, gQ, dw, gR, dx, as, ba, gS, cc, cd, gT, gU, ce, gV, dy int32
	var at, bb, gW, cf, cg, gX, gY, ch, gZ, dz, au, bc, g0, ci, cj, g1 int32
	var g2, ck, g3, dA, av, bd, g4, g5, g6, g7, cl, g8, dB, cm, z, g9 int32
	var ha, hb, aw, hc, dC, hd, he, hf, I, hg, hh, hi, be, L, bf, hj int32
	var dD, hk, hl, hm, hn, ho, ax, hp, hq, hr, hs, ht, bg, cn, co, cp int32
	var cq, hu, hv, hw, hx, hy, hz, hA, hB, dE, dF, hC, hD, dG, hE, hF int32
	var hG, hH, hI, hJ, hK, ay, hL, hM, hN, dH, hO, N, hP, dI, bh, hQ int32
	var hR, hS, bi, hT, dJ, bj, bk, bl, bm, bn, hU, dK, hV, hW, hX, hY int32
	var hZ, dL, h0, h1, cr, dM, h2, h3, h4, h5, h6, h7, h8, dN, h9, ia int32
	var cs, ib, ct, cu, ic, dO, id, ie, ig, ih, ii, ij, ik, il, dP, im int32
	var in, io, ip, iq, bo, cv, az, cw, cx, ir, cy, bp, is, it, iu, dQ int32
	var v, dR, p, s, bq, t, iv, br, iw, bs, ix, iy, iz, dS, O, bt int32
	var iA, iB, cz, cA, iC, iD, bu, iE, iF, iG, dT, dU, bv, D, iH, dV int32
	var cB, iI, dW, iJ, dX, iK, dY, aA, bw, iL, cC, cD, iM, iN, cE, iO int32
	var dZ, aB, bx, iP, cF, cG, iQ, iR, cH, iS, d0, aC, by, iT, cI, cJ int32
	var iU, iV, cK, iW, d1, aD, bz, iX, cL, cM, iY, iZ, cN, i0, cO, i1 int32
	var d2, E, d3, d4, i2, d5, i3, i4, d6, A, aE, i5, d7, i6, i7, i8 int32
	var bA, i9, ja, jb, d8, P, V, jc, jd, je, jf, d9, jg, jh, ji, jj int32
	var jk, cP, jl, jm, jn, B, bB, cQ, jo, jp, jq, jr, js, jt, ju, W int32
	var jv, ea, jw, jx, F, jy, aF, jz, cR, aG, jA, eb, jB, ec, jC, jD int32
	var jE, jF, aH, jG, ed, jH, jI, bC, jJ, jK, jL, jM, bD, jN, jO, jP int32
	var aI, aJ, aK, jQ, jR, jS, jT, jU, jV, cS, jW, jX, jY, ee, jZ, cT int32
	var j0, bE, aL, j1, j2, j3, ef, Q, aM, j4, j5, j6, j7, j8, j9, aN int32
	var aO, aP, aQ, aR, aS, ka, bF, bG, bH, bI, bJ, bK, kb, kc, kd, f int32
	var g, h, i, j, k, l, ke, kf, kg, kh, ki, kj, J, kk, kl, km int32
	var eg, eh, kn, ko, kp, kq, ei, ej, kr, ks, ek, el, em int64
	_ = j8
	R = 0
	en = m.G1
	if en == 2 {
		goto D
	}
	o = l0
	d = l1
	c = l2
	bL = R
	cU = R
	cV = R
	w = R
	cW = R
E:
	eA = m.G1
	if eA == 2 {
		goto F
	}
	e = R
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	H = cU
	aT = cV
	q = cW
I:
	eL = m.G1
	if eL == 0 {
		goto J
	}
	X = bL
K:
	eN = m.G1
	if X != 0 {
		goto L
	}
	cY = 1
M:
	if cY != 0 {
		goto N
	}
	Y = X
O:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	Z = Y
	bP = aT
Q:
	eX = m.G1
	if Z != 0 {
		goto R
	}
	c1 = 1
S:
	if c1 != 0 {
		goto T
	}
	aa = Z
U:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	bS = aa
	bT = H
	aV = bP
W:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	T = bT
Y:
	fa = m.G1
	if fa == 0 {
		goto Z
	}
	aW = bS
	aX = T
	aY = aV
	ac = w
aa:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
	af = aY
ac:
	fJ = m.G1
	if fJ == 0 {
		goto ad
	}
	dc = aW
ae:
	x = dc
	u = aX
	n = af
	y = ac
b:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
ai:
	fO = m.G1
	if fO == 0 {
		goto aj
	}
	ag = x
	a0 = y
ak:
	fP = m.G1
	if ag != 0 {
		goto al
	}
	dd = 1
am:
	if dd != 0 {
		goto an
	}
ao:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	r = ag
aq:
	gF = m.G1
	if gF == 0 {
		goto ar
	}
	a4 = u
	b9 = a0
as:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	gI = m.G1
	if gI == 0 {
		goto av
	}
	K = a4
	a5 = b9
aw:
	gJ = m.G1
	if gJ == 0 {
		goto ax
	}
	cb = a5
ay:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
aA:
	a6 = cb
h:
	gN = m.G1
	if gN == 0 {
		goto aB
	}
	a7 = K
	a8 = a6
aC:
	gO = m.G1
	if gO == 0 {
		goto aD
	}
	a9 = a7
aE:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
aG:
	dw = a9
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	as = dw
	ba = a8
aJ:
	gS = m.G1
	if gS == 0 {
		goto aK
	}
	cd = ba
aL:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
aN:
	ce = cd
p:
	gV = m.G1
	if gV == 0 {
		goto aO
	}
	at = as
	bb = ce
aP:
	gW = m.G1
	if gW == 0 {
		goto aQ
	}
	cg = bb
aR:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
aT:
	ch = cg
q:
	gZ = m.G1
	if gZ == 0 {
		goto aU
	}
	au = at
	bc = ch
aV:
	g0 = m.G1
	if g0 == 0 {
		goto aW
	}
	cj = bc
aX:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 13) != 0 {
		goto aY
	}
aZ:
	ck = cj
r:
	g3 = m.G1
	if g3 == 0 {
		goto a0
	}
	av = au
	bd = ck
a1:
	g4 = m.G1
	if g4 == 0 {
		goto a2
	}
a3:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 14) != 0 {
		goto a4
	}
i:
	g7 = m.G1
	if g7 == 0 {
		goto a5
	}
	cm = av
	z = bd
a6:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 15) != 0 {
		goto a7
	}
	aw = cm
a8:
	hc = m.G1
	if aw != 0 {
		goto a9
	}
	dC = 1
ba:
	if dC == 0 {
		aN = d
		aO = c
		aP = r
		aQ = aw
		aR = n
		aS = z
		goto d
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 16) != 0 {
		goto bb
	}
	I = aw
bc:
	hg = m.G1
	if hg == 0 {
		goto bd
	}
	be = d
	L = r
	bf = n
be:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 17) != 0 {
		goto bf
	}
	N = be
bg:
	hP = m.G1
	if hP == 0 {
		goto bh
	}
	bh = bf
bi:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(e == 18) != 0 {
		goto bj
	}
	bi = N
bk:
	hT = m.G1
	if bi != 0 {
		goto bl
	}
	dJ = 1
bm:
	if dJ == 0 {
		aN = bi
		aO = c
		aP = L
		aQ = I
		aR = bh
		aS = z
		goto d
	}
	bj = bi
	bk = L
	bl = I
	bm = bh
	bn = z
s:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 19) != 0 {
		goto bn
	}
bo:
	iq = m.G1
	if iq == 0 {
		goto bp
	}
	bo = bj
	cv = bk
	az = bl
	cw = bm
	cx = bn
bq:
	ir = m.G1
	if ir == 0 {
		goto br
	}
	bp = c
bs:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	dQ = bp
bu:
	v = bo
	dR = dQ
	p = cv
	s = az
	bq = cw
	t = cx
bv:
	iv = m.G1
	if iv != 0 {
		goto bw
	}
	br = base.B2i32(s != 10)
bx:
	iw = m.G1
	if iw == 0 {
		goto by
	}
	bs = br
bz:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 21) != 0 {
		goto bA
	}
bB:
	iz = m.G1
	if iz == 0 {
		goto bC
	}
	O = bs
	bt = bq
bD:
	iA = m.G1
	if iA == 0 {
		goto bE
	}
	cA = bt
bF:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(e == 22) != 0 {
		goto bG
	}
bH:
	bu = cA
j:
	iE = m.G1
	if iE == 0 {
		goto bI
	}
	bv = O
	D = bu
bJ:
	iH = m.G1
	if iH == 0 {
		goto bK
	}
	cB = bv
bL:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 23) != 0 {
		goto bM
	}
bN:
	dX = cB
bO:
	iK = m.G1
	if iK == 0 {
		goto bP
	}
	aA = v
	bw = dX
bQ:
	iL = m.G1
	if iL == 0 {
		goto bR
	}
	cD = bw
bS:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 24) != 0 {
		goto bT
	}
bU:
	cE = cD
t:
	iO = m.G1
	if iO == 0 {
		goto bV
	}
	aB = aA
	bx = cE
bW:
	iP = m.G1
	if iP == 0 {
		goto bX
	}
	cG = bx
bY:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 25) != 0 {
		goto bZ
	}
b0:
	cH = cG
u:
	iS = m.G1
	if iS == 0 {
		goto b1
	}
	aC = aB
	by = cH
b2:
	iT = m.G1
	if iT == 0 {
		goto b3
	}
	cJ = by
b4:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 26) != 0 {
		goto b5
	}
b6:
	cK = cJ
v:
	iW = m.G1
	if iW == 0 {
		goto b7
	}
	aD = aC
	bz = cK
b8:
	iX = m.G1
	if iX == 0 {
		goto b9
	}
	cM = bz
ca:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 27) != 0 {
		goto cb
	}
cc:
	cN = cM
w:
	i0 = m.G1
	if i0 == 0 {
		goto cd
	}
	E = aD
	d3 = cN
	d4 = D
ce:
	i2 = m.G1
	if i2 == 0 {
		goto cf
	}
	A = d3
	aE = d4
cg:
	i5 = m.G1
	if aE != 0 {
		goto ch
	}
	d7 = 1
ci:
	if d7 != 0 {
		goto cj
	}
	bE = E
	aL = aE
ck:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 32) != 0 {
		goto cl
	}
cm:
	j3 = m.G1
	if j3 == 0 {
		goto cn
	}
	Q = bE
	aM = A
co:
	j4 = m.G1
	if j4 == 0 {
		goto cp
	}
cq:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 33) != 0 {
		goto cr
	}
e:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 34) != 0 {
		goto cs
	}
ct:
	aN = Q
	aO = aM
	aP = p
	aQ = s
	aR = aL
	aS = t
d:
	ka = m.G1
	if ka == 0 {
		goto cu
	}
	bF = aN
	bG = aO
	bH = aP
	bI = aQ
	bJ = aR
	bK = aS
k:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 35) != 0 {
		goto cv
	}
cw:
	kd = m.G1
	if kd == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 32
	er = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	et = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = es
	d = ez
	c = et
	bL = eu
	cU = ew
	cV = ev
	w = ex
	cW = ey
	goto E
a:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = l
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(J))) = o
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = q
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 32
	m.StepsLeft = b
	return 0
F:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	e = eG
	goto G
H:
	eI = m.G0
	cX = eI + -64
	m.G0 = cX
	bM = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	eK = eJ | 1536
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(eK)
	H = bM
	aT = base.B2i32(c != bM)
	q = cX
	goto I
J:
	if aT != 0 {
		eM = *(*int32)(unsafe.Add(a, _consts[46]))
		X = eM
		goto K
	}
	x = bL
	u = H
	n = 2
	y = w
	goto b
L:
	cY = eN
	goto M
N:
	eO = m.G1
	cZ = 0
	if base.B2i32(eO == cZ)|base.B2i32(e == cZ) != 0 {
		goto cy
	}
	bN = X
cz:
	eR = m.G1
	if eR == 0 {
		goto cA
	}
cB:
	Y = bN
	goto O
cy:
	m.StepsLeft = b - 1
	eP = Fn6212(m, 16785803, 3)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = d
		g = c
		h = X
		i = H
		j = aT
		k = w
		l = 0
		goto a
	}
	bN = eP
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[46])) = bN
	goto cB
P:
	if Y&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	eT = Fn6218(m, Y)
	a = m.M
	b = m.StepsLeft
	bO = eT
cD:
	c0 = base.B2i32(bO != c)
	if c0 == 0 {
		goto cE
	}
	eW = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = eW
	bP = c0
	goto Q
cC:
	bO = Y<<8 | 14
	goto cD
cE:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	eV = eU&63999 | 512
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(eV)
	x = bO
	u = H
	n = 2
	y = w
	goto b
R:
	c1 = eX
	goto S
T:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 1) != 0 {
		goto cF
	}
	bQ = Z
cG:
	e1 = m.G1
	if e1 == 0 {
		goto cH
	}
cI:
	aa = bQ
	goto U
cF:
	m.StepsLeft = b - 1
	eZ = Fn6212(m, 16871022, 3)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	e0 = m.G1
	if e0 == c2 {
		f = d
		g = c
		h = Z
		i = H
		j = bP
		k = w
		l = c2
		goto a
	}
	bQ = eZ
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[47])) = bQ
	goto cI
V:
	if aa&1 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e3 = Fn6218(m, aa)
	a = m.M
	b = m.StepsLeft
	S = e3
cK:
	if c == S {
		goto cL
	}
	if c&1 != 0 {
		c3 = S
		c4 = H
		goto x
	}
	aU = 2
	if c == 0 {
		goto cM
	}
	if c&2 != 0 {
		goto cN
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = e6&31 - 5
	switch bR {
	case 0, 5:
		c3 = bR
		c4 = aU
		goto x
	default:
		x = bR
		u = aU
		n = c
		y = w
		goto b
	}
cJ:
	S = aa<<8 | 14
	goto cK
cL:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	e5 = e4 & 63999
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(e5)
	x = S
	u = H
	n = 2
	y = w
	goto b
x:
	bS = c3
	bT = c4
	aV = 2
	goto W
cM:
	x = S
	u = aU
	n = c
	y = w
	goto b
cN:
	x = S
	u = aU
	n = c
	y = w
	goto b
X:
	m.StepsLeft = b - 1
	e8 = Fn6491(m, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = d
		g = c
		h = bS
		i = bT
		j = aV
		k = w
		l = 2
		goto a
	}
	T = e8
	goto Y
Z:
	if T != 2 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = c
	if o == 0 {
		goto y
	}
	if o&3 != 0 {
		goto y
	}
	ab = o + 4
f:
	fb = *(*int32)(unsafe.Add(a, uint32(ab)))
	fc = *(*int32)(unsafe.Add(a, _consts[48]))
	aW = fc
	aX = 2
	aY = fb
	ac = q + 60
	goto aa
cO:
	if T == 10 {
		goto cP
	}
	bU = T
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bU
	x = bU
	u = T
	n = aV
	y = w
	goto b
cP:
	bU = 1
	goto cQ
y:
	switch o {
	case 0:
		ab = 18650180
		goto f
	default:
	case 2:
		goto cR
	case 6:
		goto cS
	}
	if o&1 != 0 {
		goto cT
	}
	c5 = 18651740
cU:
	ab = c5
	goto f
cS:
	ab = 18650176
	goto f
cR:
	ab = 18650172
	goto f
cT:
	c5 = 18650108
	goto cU
ab:
	c6 = 2
	fe = m.G1
	if fe == c6 {
		goto cV
	}
	aZ = aY
	bV = aW
	bW = 1
	bX = ac
	bY = c6
cW:
	fo = m.G1
	fp = m.G1
	if fp == 2 {
		goto cX
	}
	c7 = 0
cY:
	if base.B2i32(fo == 0)|base.B2i32(c7 == 0) != 0 {
		goto cZ
	}
	c9 = aZ
c0:
	fy = m.G1
	if fy == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fI = m.G1
	if fI == 1 {
		f = d
		g = c
		h = aW
		i = aX
		j = aY
		k = ac
		l = 3
		goto a
	}
	af = da
	goto ac
cV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 20
	fi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	fk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aZ = fj
	bV = fk
	bW = fl
	bX = fm
	bY = fn
	goto cW
c2:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = c8
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bY
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	da = 0
	goto z
cX:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	c7 = fv
	goto cY
cZ:
	c8 = 0
	m.StepsLeft = b - 1
	fw = Fn6911(m, aZ, bV, bW, bX, bY, c8)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto c2
	}
	c9 = fw
	goto c0
c1:
	da = c9
	goto z
ad:
	db = base.B2i32(af == 2)
	if af == 2 {
		bj = d
		bk = db
		bl = aX
		bm = af
		bn = ac
		goto s
	}
	dc = db
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6596(m, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = d
		g = c
		h = x
		i = u
		j = n
		k = y
		l = 4
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn6601(m, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = d
		g = c
		h = x
		i = u
		j = n
		k = y
		l = 5
		goto a
	}
	goto ai
aj:
	if o == 0 {
		bF = d
		bG = c
		bH = x
		bI = u
		bJ = n
		bK = y
		goto k
	}
	if o&3 != 0 {
		bF = d
		bG = c
		bH = x
		bI = u
		bJ = n
		bK = y
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = bZ & 2048
	if b0 != 0 {
		bF = d
		bG = c
		bH = bZ
		bI = u
		bJ = n
		bK = b0
		goto k
	}
	ag = base.B2i32(bZ&16415 != 16389)
	a0 = b0
	goto ak
al:
	dd = fP
	goto am
an:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 6) != 0 {
		goto c3
	}
c4:
	goto ao
c3:
	m.StepsLeft = b - 1
	Fn5838(m, o)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = d
		g = c
		h = ag
		i = u
		j = n
		k = a0
		l = 6
		goto a
	}
	goto c4
ap:
	ah = 0
	fT = m.G1
	if fT == 2 {
		goto c5
	}
	C = o
	aj = ah
	ak = ah
	de = ah
	df = ah
c6:
	f3 = m.G1
	if f3 == 2 {
		goto c7
	}
	a1 = ah
c8:
	ga = m.G1
	if ga == 0 {
		goto c9
	}
	U = de
	al = df
da:
	gc = m.G1
	if gc == 0 {
		goto db
	}
	b1 = aj
	am = ak
	an = U
dc:
	ge = m.G1
	if ge == 0 {
		goto dd
	}
	b3 = b1
de:
	gf = m.G1
	dj = 0
	if base.B2i32(gf == dj)|base.B2i32(a1 == dj) != 0 {
		goto df
	}
dg:
	gh = m.G1
	if gh == 0 {
		goto dh
	}
	dk = b3
di:
	gi = m.G1
	if gi == 0 {
		goto dj
	}
	ao = dk
	ap = am
	aq = an
l:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(a1 == 1) != 0 {
		goto dk
	}
dl:
	gn = m.G1
	if gn == 0 {
		goto dm
	}
	dn = ao
	do = ap
	dp = aq
dn:
	gp = m.G1
	if gp == 0 {
		goto do
	}
	b4 = dn
dp:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(a1 == 2) != 0 {
		goto dq
	}
dr:
	gu = m.G1
	if gu == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gE = m.G1
	if gE == 1 {
		f = d
		g = c
		h = ag
		i = u
		j = n
		k = a0
		l = 7
		goto a
	}
	r = dq
	goto aq
c5:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 20
	fX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	C = fY
	aj = fZ
	ak = f2
	de = f0
	df = f1
	goto c6
m:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = b8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = b6
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	dq = 0
	goto A
c7:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a1 = f9
	goto c8
c9:
	gb = m.G0
	dg = gb - 16
	m.G0 = dg
	U = base.B2i32(C == 0)
	al = dg
	goto da
db:
	if U != 0 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	if C&3 != 0 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(C)))
	if gd&31 != 12 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C+16)))
	di = dh & -2
	b1 = di
	am = dh
	an = di
	goto dc
dd:
	a2 = b1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 18006512 {
		dk = a2
		goto di
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if b2 != 0 {
		a2 = b2
		goto dt
	}
	b3 = b2
	goto de
df:
	m.StepsLeft = b - 1
	Fn2295(m, an, 18006512)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		b5 = b3
		b6 = am
		b7 = an
		b8 = 0
		goto m
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	dl = C + 20
	if am&1 == 0 {
		goto du
	}
	a3 = dl
dv:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(a3+28))))
	if gk&14336 != 6144 {
		dn = a3
		do = am
		dp = an
		goto dn
	}
	m.G0 = al + 16
	dq = a3
	goto A
du:
	gj = *(*int32)(unsafe.Add(a, uint32(dl)))
	a3 = gj
	goto dv
dk:
	m.StepsLeft = b - 1
	Fn2296(m, C, 16858794)
	a = m.M
	b = m.StepsLeft
	dm = 1
	gm = m.G1
	if gm == dm {
		b5 = ao
		b6 = ap
		b7 = aq
		b8 = dm
		goto m
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	gq = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	gr = Fn4331(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	b4 = gq
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn2269(m, b4, 16957098, al)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		b5 = b4
		b6 = do
		b7 = dp
		b8 = 2
		goto m
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dr = base.B2i32(n == 2)
	if n == 2 {
		v = d
		dR = c
		p = r
		s = u
		bq = n
		t = dr
		goto bv
	}
	a4 = q + 48
	b9 = dr
	goto as
at:
	m.StepsLeft = b - 1
	Fn6562(m, a4, d)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		f = d
		g = c
		h = r
		i = a4
		j = n
		k = b9
		l = 8
		goto a
	}
	goto au
av:
	eg = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = eg
	ds = base.I32_wrap_i64(eg)
	K = ds
	a5 = ds & 1
	goto aw
ax:
	if a5 != 0 {
		a6 = a5
		goto h
	}
	gK = base.B2i32(K == 0)
	if K == 0 {
		a6 = gK
		goto h
	}
	ca = K & 2
	if ca != 0 {
		a6 = ca
		goto h
	}
	cb = ca
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2743(m, o, K)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		f = d
		g = c
		h = r
		i = K
		j = n
		k = cb
		l = 9
		goto a
	}
	goto aA
aB:
	eh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eh
	kn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ko
	dt = base.I32_wrap_i64(eh)
	du = 6291456
	a7 = dt
	a8 = base.B2i32(dt&du != du)
	goto aC
aD:
	if a8 != 0 {
		dw = a7
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = a7 & -8126465
	a9 = q + 24
	goto aE
aF:
	dv = 1
	m.StepsLeft = b - 1
	Fn6595(m, a9, dv)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dv {
		f = d
		g = c
		h = r
		i = a9
		j = n
		k = a8
		l = 10
		goto a
	}
	goto aG
aI:
	kp = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(r+24))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = kq
	ei = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = ei
	dx = base.I32_wrap_i64(ei)
	as = dx
	ba = base.B2i32(dx == 0)
	goto aJ
aK:
	if ba != 0 {
		ce = ba
		goto p
	}
	cc = as & 3
	if cc != 0 {
		ce = cc
		goto p
	}
	cd = cc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2743(m, o, as)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		f = d
		g = c
		h = r
		i = as
		j = n
		k = cd
		l = 11
		goto a
	}
	goto aN
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(r+12)))
	at = dy
	bb = base.B2i32(dy == 0)
	goto aP
aQ:
	if bb != 0 {
		ch = bb
		goto q
	}
	cf = at & 3
	if cf != 0 {
		ch = cf
		goto q
	}
	cg = cf
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2743(m, o, at)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		f = d
		g = c
		h = r
		i = at
		j = n
		k = cg
		l = 12
		goto a
	}
	goto aT
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(r+16)))
	au = dz
	bc = base.B2i32(dz == 0)
	goto aV
aW:
	if bc != 0 {
		ck = bc
		goto r
	}
	ci = au & 3
	if ci != 0 {
		ck = ci
		goto r
	}
	cj = ci
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2743(m, o, au)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		f = d
		g = c
		h = r
		i = au
		j = n
		k = cj
		l = 13
		goto a
	}
	goto aZ
a0:
	dA = *(*int32)(unsafe.Add(a, uint32(r+20)))
	av = dA
	bd = base.B2i32(dA == 0)
	goto a1
a2:
	if bd != 0 {
		goto i
	}
	if av&3 != 0 {
		goto i
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2743(m, o, av)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = d
		g = c
		h = r
		i = av
		j = n
		k = bd
		l = 14
		goto a
	}
	goto i
a5:
	cl = r + 28
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	dB = g8&34815 | 16384
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(dB)
	cm = cl
	z = dB
	goto a6
a7:
	m.StepsLeft = b - 1
	ha = Fn6490(m, n, o)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = d
		g = c
		h = r
		i = cm
		j = n
		k = z
		l = 15
		goto a
	}
	aw = ha
	goto a8
a9:
	dC = hc
	goto ba
bb:
	m.StepsLeft = b - 1
	he = Fn6491(m, n)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		f = d
		g = c
		h = r
		i = aw
		j = n
		k = z
		l = 16
		goto a
	}
	I = he
	goto bc
bd:
	if I != 2 {
		bo = d
		cv = r
		az = I
		cw = n
		cx = z
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = n
	hh = *(*int32)(unsafe.Add(a, _consts[48]))
	hi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	be = hi
	L = q + 60
	bf = hh
	goto be
bf:
	dD = 2
	hk = m.G1
	if hk == dD {
		goto dw
	}
	bg = be
	cn = bf
	co = 1
	cp = L
	cq = dD
dx:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto dy
	}
	dE = 0
dz:
	if base.B2i32(hu == 0)|base.B2i32(dE == 0) != 0 {
		goto dA
	}
	dG = bg
dB:
	hE = m.G1
	if hE == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hO = m.G1
	if hO == 1 {
		f = be
		g = c
		h = L
		i = I
		j = bf
		k = z
		l = 17
		goto a
	}
	N = dH
	goto bg
dw:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 20
	ho = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ax)))
	hq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bg = hp
	cn = hq
	co = hr
	cp = hs
	cq = ht
	goto dx
dD:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = dF
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = cq
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 20
	dH = 0
	goto B
dy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	dE = hB
	goto dz
dA:
	dF = 0
	m.StepsLeft = b - 1
	hC = Fn6911(m, bg, cn, co, cp, cq, dF)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto dD
	}
	dG = hC
	goto dB
dC:
	dH = dG
	goto B
bh:
	dI = base.B2i32(N == 2)
	if N == 2 {
		bj = N
		bk = L
		bl = I
		bm = dI
		bn = z
		goto s
	}
	bh = dI
	goto bi
bj:
	m.StepsLeft = b - 1
	hR = Fn6490(m, N, o)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = N
		g = c
		h = L
		i = I
		j = bh
		k = z
		l = 18
		goto a
	}
	bi = hR
	goto bk
bl:
	dJ = hT
	goto bm
bn:
	dK = 0
	hV = m.G1
	if hV == 2 {
		goto dE
	}
	cr = c
	dM = dK
dF:
	h2 = m.G1
	if h2 == 2 {
		goto dG
	}
	dN = dK
dH:
	h9 = m.G1
	if h9 == 0 {
		goto dI
	}
	ct = cr
	cu = dM
dJ:
	ic = m.G1
	dO = 0
	if base.B2i32(ic == dO)|base.B2i32(dN == dO) != 0 {
		goto dK
	}
dL:
	ie = m.G1
	if ie == 0 {
		goto dM
	}
dN:
	ip = m.G1
	if ip == 1 {
		f = bj
		g = c
		h = bk
		i = bl
		j = bm
		k = bn
		l = 19
		goto a
	}
	goto bo
dE:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 8
	hZ = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	cr = h0
	dM = h1
	goto dF
dO:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ct
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = cu
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 8
	goto dN
dG:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dN = h8
	goto dH
dI:
	ia = m.G0
	cs = ia - 16
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr
	ib = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = ib
	cu = cs
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn2269(m, ct, 16957420, cu)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto dO
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if az == 10 {
		goto dP
	}
	cy = az
dQ:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cy
	bp = cy
	goto bs
dP:
	cy = 1
	goto dQ
bt:
	m.StepsLeft = b - 1
	it = Fn6493(m, bp)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		f = bo
		g = bp
		h = cv
		i = az
		j = cw
		k = cx
		l = 20
		goto a
	}
	dQ = it
	goto bu
bw:
	br = dR
	goto bx
by:
	if br != 0 {
		E = v
		d3 = br
		d4 = bq
		goto ce
	}
	bs = q + 16
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn6562(m, bs, v)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = v
		g = bs
		h = p
		i = s
		j = bq
		k = t
		l = 21
		goto a
	}
	goto bB
bC:
	ej = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = ej
	dS = base.I32_wrap_i64(ej)
	O = dS
	bt = dS & 1
	goto bD
bE:
	if bt != 0 {
		bu = bt
		goto j
	}
	iB = base.B2i32(O == 0)
	if O == 0 {
		bu = iB
		goto j
	}
	cz = O & 2
	if cz != 0 {
		bu = cz
		goto j
	}
	cA = cz
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2743(m, o, O)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = v
		g = O
		h = p
		i = s
		j = cA
		k = t
		l = 22
		goto a
	}
	goto bH
bI:
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(v)+20)))
	iG = iF & 63999
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(iG)
	dT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dU = 6291456
	bv = dT
	D = base.B2i32(dT&dU != dU)
	goto bJ
bK:
	if D != 0 {
		dX = bv
		goto bO
	}
	dV = bv & -8126465
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dV
	cB = dV
	goto bL
bM:
	dW = 1
	m.StepsLeft = b - 1
	Fn6595(m, v, dW)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == dW {
		f = v
		g = cB
		h = p
		i = s
		j = D
		k = t
		l = 23
		goto a
	}
	goto bN
bP:
	kr = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(p+24))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ks
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = ek
	dY = base.I32_wrap_i64(ek)
	aA = dY
	bw = base.B2i32(dY == 0)
	goto bQ
bR:
	if bw != 0 {
		cE = bw
		goto t
	}
	cC = aA & 3
	if cC != 0 {
		cE = cC
		goto t
	}
	cD = cC
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2743(m, o, aA)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		f = aA
		g = cD
		h = p
		i = s
		j = D
		k = t
		l = 24
		goto a
	}
	goto bU
bV:
	dZ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aB = dZ
	bx = base.B2i32(dZ == 0)
	goto bW
bX:
	if bx != 0 {
		cH = bx
		goto u
	}
	cF = aB & 3
	if cF != 0 {
		cH = cF
		goto u
	}
	cG = cF
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2743(m, o, aB)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = aB
		g = cG
		h = p
		i = s
		j = D
		k = t
		l = 25
		goto a
	}
	goto b0
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aC = d0
	by = base.B2i32(d0 == 0)
	goto b2
b3:
	if by != 0 {
		cK = by
		goto v
	}
	cI = aC & 3
	if cI != 0 {
		cK = cI
		goto v
	}
	cJ = cI
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2743(m, o, aC)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = aC
		g = cJ
		h = p
		i = s
		j = D
		k = t
		l = 26
		goto a
	}
	goto b6
b7:
	d1 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aD = d1
	bz = base.B2i32(d1 == 0)
	goto b8
b9:
	if bz != 0 {
		cN = bz
		goto w
	}
	cL = aD & 3
	if cL != 0 {
		cN = cL
		goto w
	}
	cM = cL
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2743(m, o, aD)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		f = aD
		g = cM
		h = p
		i = s
		j = D
		k = t
		l = 27
		goto a
	}
	goto cc
cd:
	cO = p + 28
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	d2 = i1&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(d2)
	aN = cO
	aO = d2
	aP = p
	aQ = s
	aR = D
	aS = t
	goto d
cf:
	d5 = p + 28
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	i4 = i3 & 34815
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(i4)
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	A = d6
	aE = base.B2i32(d6 == 2)
	goto cg
ch:
	d7 = i5
	goto ci
cj:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 28) != 0 {
		goto dR
	}
dS:
	i8 = m.G1
	if i8 == 0 {
		goto dT
	}
	bA = aE
dU:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 29) != 0 {
		goto dV
	}
dW:
	jb = m.G1
	if jb == 0 {
		goto dX
	}
	P = E
	V = bA
dY:
	jc = m.G1
	if jc == 0 {
		goto dZ
	}
d0:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 30) != 0 {
		goto d1
	}
g:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 31) != 0 {
		goto d2
	}
	cT = P
d3:
	j0 = m.G1
	if j0 == 0 {
		aN = cT
		aO = A
		aP = p
		aQ = s
		aR = V
		aS = t
		goto d
	}
	bE = cT
	aL = V
	goto ck
dR:
	m.StepsLeft = b - 1
	Fn6593(m, E, A, -1)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = E
		g = A
		h = p
		i = s
		j = aE
		k = t
		l = 28
		goto a
	}
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 2
	bA = q + 8
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn6562(m, bA, E)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		f = E
		g = A
		h = p
		i = s
		j = bA
		k = t
		l = 29
		goto a
	}
	goto dW
dX:
	el = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = el
	d8 = base.I32_wrap_i64(el)
	P = d8
	V = d8 & 1
	goto dY
dZ:
	if V != 0 {
		goto g
	}
	if P == 0 {
		goto g
	}
	if P&2 != 0 {
		goto g
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn2743(m, o, P)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		f = P
		g = A
		h = p
		i = s
		j = V
		k = t
		l = 30
		goto a
	}
	goto g
d2:
	d9 = 0
	jg = m.G1
	if jg == 2 {
		goto d4
	}
	B = o
	bB = A
	cQ = d9
d5:
	jo = m.G1
	if jo == 2 {
		goto d6
	}
	W = d9
d7:
	jv = m.G1
	ea = 0
	if base.B2i32(jv == ea)|base.B2i32(W == ea) != 0 {
		goto d8
	}
	F = bB
d9:
	jy = m.G1
	if jy != 0 {
		goto ea
	}
	aF = base.B2i32(B == 0)
eb:
	jz = m.G1
	if jz == 0 {
		goto ec
	}
	aG = aF
ed:
	jA = m.G1
	if aG != 0 {
		goto ee
	}
	eb = 1
ef:
	if eb != 0 {
		goto eg
	}
eh:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(W == 2) != 0 {
		goto ei
	}
	aH = aG
ej:
	jG = m.G1
	if jG == 0 {
		goto ek
	}
	bC = aH
el:
	jJ = m.G1
	if jJ == 0 {
		goto em
	}
en:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(W == 3) != 0 {
		goto eo
	}
n:
	jM = m.G1
	if jM == 0 {
		goto ep
	}
	bD = bC
o:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(W == 4) != 0 {
		goto eq
	}
er:
	jP = m.G1
	if jP == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jZ = m.G1
	if jZ == 1 {
		f = P
		g = A
		h = p
		i = s
		j = V
		k = t
		l = 31
		goto a
	}
	cT = ee
	goto d3
d4:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 12
	jk = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(cP)))
	jm = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	B = jl
	bB = jn
	cQ = jm
	goto d5
c:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = aK
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = B
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = aJ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	ee = 0
	goto C
d6:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	W = ju
	goto d7
d8:
	m.StepsLeft = b - 1
	jw = Fn6500(m, bB)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		aI = bB
		aJ = cQ
		aK = 0
		goto c
	}
	F = jw
	goto d9
ea:
	aF = cQ
	goto eb
ec:
	if aF != 0 {
		bD = aF
		goto o
	}
	if B&3 != 0 {
		bD = aF
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if cR&2048 != 0 {
		bD = cR
		goto o
	}
	aG = base.B2i32(cR&16415 != 16389)
	goto ed
ee:
	eb = jA
	goto ef
eg:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(W == 1) != 0 {
		goto et
	}
eu:
	goto eh
et:
	m.StepsLeft = b - 1
	Fn5838(m, B)
	a = m.M
	b = m.StepsLeft
	ec = 1
	jC = m.G1
	if jC == ec {
		aI = F
		aJ = aG
		aK = ec
		goto c
	}
	goto eu
ei:
	m.StepsLeft = b - 1
	jE = Fn6488(m, B)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		aI = F
		aJ = aG
		aK = 2
		goto c
	}
	aH = jE
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(aH+16))) = F
	ed = aH + 28
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	jI = jH&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(jI)
	bC = base.B2i32(F == 0)
	goto el
em:
	if bC != 0 {
		goto n
	}
	if F&3 != 0 {
		goto n
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn2743(m, B, F)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		aI = F
		aJ = bC
		aK = 3
		goto c
	}
	goto n
ep:
	ee = B
	goto C
eq:
	m.StepsLeft = b - 1
	Fn2379(m, B)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		aI = F
		aJ = bD
		aK = 4
		goto c
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn6563(m, q, bE)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		f = bE
		g = A
		h = p
		i = s
		j = aL
		k = t
		l = 32
		goto a
	}
	goto cm
cn:
	em = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = em
	ef = base.I32_wrap_i64(em)
	Q = ef
	aM = ef & 1
	goto co
cp:
	if aM != 0 {
		goto e
	}
	if Q == 0 {
		goto e
	}
	if Q&2 != 0 {
		goto e
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn2743(m, o, Q)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		f = Q
		g = aM
		h = p
		i = s
		j = aL
		k = t
		l = 33
		goto a
	}
	goto e
cs:
	m.StepsLeft = b - 1
	j8 = Fn6507(m, o)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = Q
		g = aM
		h = p
		i = s
		j = aL
		k = t
		l = 34
		goto a
	}
	goto ct
cu:
	m.G0 = q - -64
	m.StepsLeft = b
	return o
cv:
	m.StepsLeft = b - 1
	Fn2379(m, o)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		f = bF
		g = bG
		h = bH
		i = bI
		j = bJ
		k = bK
		l = 35
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ga = Fn6912(m, a8)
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
	gi = Fn4349(m, g, aS)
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
	gw = *(*int32)(unsafe.Add(a, _consts[49]))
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
	gQ = Fn2739(m, ca, bf, cb)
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
	g4 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dN = *(*int32)(unsafe.Add(a, _consts[49]))
	dO = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dW = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn7358(m, cf, bm, bj)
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
	hK = Fn5751(m, aW, ac, 3956, bo)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d4 != 0 {
		cj = d4
		Q = ch
		az = aW
		aA = ay
		aB = al
		goto l
	}
	d5 = e + 8
	bp = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn2743(m, f, Q)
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
	ih = Fn2739(m, co, bq, cp)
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
	Fn2753(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(B+12))) = 3952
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
	Fn2743(m, f, B)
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
	bv = 18009952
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
	iL = Fn6890(m, ad, h)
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
	Fn2743(m, T, U)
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
	*(*int32)(unsafe.Add(a, uint32(ep))) = 18009976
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
	iW = Fn6892(m, h, d, 0)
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
	jj = Fn2739(m, cA, bB, cB)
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
	Fn2753(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 3957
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
	Fn2743(m, f, i)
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
	eC = 18009976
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
	*(*int32)(unsafe.Add(a, uint32(eG))) = 3957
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
	j9 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	kc = Fn6212(m, 16888719, 17)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = cJ
	goto dc
c6:
	m.StepsLeft = b - 1
	kg = Fn6761(m, bN, cK)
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
	kw = Fn4349(m, g, H)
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
	kQ = *(*int32)(unsafe.Add(a, _consts[51]))
	cM = kQ
	goto di
dj:
	e7 = 0
	m.StepsLeft = b - 1
	Fn2269(m, cM, 16871758, e7)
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
	lp = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	lq = Fn4331(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bS))) = lq
	cV = lp
	cW = bS
	goto dt
du:
	m.StepsLeft = b - 1
	Fn2269(m, cV, 16941260, cW)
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
	Fn2269(m, bT, 16921765, 0)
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
	l4 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	l5 = Fn4331(m, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bU))) = l5
	dd = l4
	de = bU
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn2269(m, dd, 16941260, de)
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
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ib = Fn7732(m, d, aq, e)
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
	ii = Fn7732(m, d, bq, e)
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
	is = Fn7732(m, d, aS, e)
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
	iz = Fn7732(m, d, bs, e)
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
	Fn7522(m, cG, ax, fF)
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
	ji = Fn7732(m, d, bv, e)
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
	jr = Fn7732(m, d, bx, e)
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
	jC = Fn7732(m, d, bA, e)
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
	jP = Fn7732(m, d, bD, e)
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
	j5 = Fn7732(m, aF, bG, 0)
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
	kc = Fn7732(m, bd, bR, be)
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
	kj = Fn7732(m, bg, b0, bh)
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
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 16793717
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16815329
	dV = aN
	goto cF
cG:
	m.StepsLeft = b - 1
	k3 = Fn8087(m, 18620688, 16972695, dV)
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
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 16881520
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(aO))) = 16928483
	dW = aO
	goto cQ
cR:
	m.StepsLeft = b - 1
	lA = Fn8087(m, 18620688, 16972695, dW)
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
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 16829278
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(aP))) = 16939378
	ea = aP
	goto c3
c4:
	m.StepsLeft = b - 1
	mj = Fn8087(m, 18620688, 16972695, ea)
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
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16829278
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16939320
	eo = aQ
	goto de
df:
	m.StepsLeft = b - 1
	mQ = Fn8087(m, 18620688, 16972695, eo)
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
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16829278
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16840763
	eC = aR
	goto dp
dq:
	m.StepsLeft = b - 1
	nn = Fn8087(m, 18620688, 16972695, eC)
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
