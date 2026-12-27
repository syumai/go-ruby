package p33

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p23"
	"unsafe"
)

func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, jJ, jK, jL, jM, jN, H, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, aD, V, z, eG, bk, W, A, v, cK, eH, C, jZ, j0, j1 int32
	var j2, j3, j4, j5, f, j6, eI, eJ, L, E, j7, eK, cL, j8, j9, ka int32
	var kb, kc, eL, kd, ke, eM, eN, kf, kg, kh, ki, kj, kk, kl, eO, km int32
	var kn, ko, bl, cM, kp, eP, kq, kr, cN, ks, kt, ku, kv, kw, kx, ky int32
	var eQ, kz, kA, kB, eR, kC, c, kD, kE, eS, kF, d, kG, bm, kH, kI int32
	var aE, kJ, kK, kL, bn, kM, kN, kO, eT, kP, eU, kQ, ab, bo, aF, kR int32
	var cO, kS, cP, aG, kT, kU, kV, kW, cQ, eV, eW, cR, cS, kX, kY, cT int32
	var X, bp, kZ, k0, bq, k1, k2, k3, eX, k4, eY, k5, ac, br, aH, k6 int32
	var cU, k7, cV, aI, k8, k9, la, lb, cW, eZ, e0, cX, cY, lc, ld, cZ int32
	var Y, Z, le, lf, aJ, lg, lh, li, e1, lj, lk, aK, ll, lm, ln, c0 int32
	var e2, lo, aL, lp, lq, lr, e3, ls, lt, aM, lu, lv, lw, aN, lx, ly int32
	var lz, c1, e4, bs, bt, c2, lA, lB, lC, e5, lD, lE, ad, lF, e6, lG int32
	var lH, ae, e7, lI, e8, c3, e9, fa, fb, fc, c4, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, bu, c5, c6, bv, c7, aO, lJ, lK, lL int32
	var fp, lM, lN, aP, lO, fq, fr, lP, lQ, af, fs, lR, ft, c8, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var bw, c9, aQ, bx, by, G, aR, lS, lT, lU, fM, lV, lW, ag, lX, fN int32
	var fO, lY, lZ, ah, fP, l3, fQ, da, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, bz, ai, I, db int32
	var bA, J, l4, l5, l6, gb, l7, l8, l9, dc, N, gc, ma, bB, gd, dd int32
	var aS, mb, ge, mc, md, me, mf, mg, de, mh, mi, mj, bC, df, gf, mk int32
	var ml, mm, mn, mo, mp, mq, gg, mr, ms, dg, mt, gh, mu, mv, gi, mw int32
	var mx, my, mz, mA, mB, mC, dh, mD, mE, mF, gj, mG, di, mH, gk, aT int32
	var mI, mJ, bD, mK, gl, dj, dk, mL, mM, mN, aj, mO, gm, gn, bE, gp int32
	var mP, bF, mQ, gq, mR, mS, gr, bG, dl, ak, mT, mU, mV, gs, mW, mX int32
	var mY, al, aU, mZ, gt, m0, gu, m1, m2, m3, m4, m5, dm, m6, m7, m8 int32
	var bH, dn, gv, m9, na, nb, nc, nd, ne, nf, gw, ng, nh, do, ni, gx int32
	var nj, nk, gy, nl, nm, nn, no, np, nq, nr, dp, ns, nt, nu, gz, nv int32
	var bI, nw, nx, ny, gA, nz, am, dq, nA, nB, nC, nD, dr, gB, gC, ds int32
	var gD, dt, gE, du, bJ, bK, aV, nE, bL, nF, nG, nH, nI, nJ, an, nK int32
	var nL, nM, nN, nO, nP, Q, dv, bM, dw, gF, dx, nQ, nR, nS, nT, nU int32
	var nV, nW, aW, nX, nY, dy, aX, nZ, gG, n0, n1, R, n2, aY, n3, n4 int32
	var n5, n6, gH, n7, gI, gJ, n8, gK, n9, oa, gL, bN, ob, oc, od, dz int32
	var oe, of, og, dA, oh, oi, oj, bO, bP, bQ, bR, ok, ol, om, on, oo int32
	var op, ao, oq, or, os, gM, ot, bS, ou, ov, ow, gN, ox, gO, u, y int32
	var bT, e, aZ, a0, a1, oy, bU, oz, gP, bV, gQ, gR, gS, gT, x, bW int32
	var gU, w, gV, F, oA, oB, oC, gW, gX, gY, t, a2, a3, oD, gZ, oE int32
	var oF, oG, bX, oH, oI, oJ, g0, g1, oK, oL, bY, oM, g2, bZ, ap, oN int32
	var g3, oO, a4, oP, oQ, oR, oS, g4, g5, g6, dB, oT, oU, dC, b0, oV int32
	var oW, b1, oX, oY, oZ, g7, g8, dD, o0, o1, b2, o2, g9, b3, aq, o3 int32
	var ha, o4, a5, o5, o6, o7, o8, hb, hc, hd, dE, o9, pa, dF, b4, pb int32
	var pc, b5, pd, pe, pf, he, hf, ar, pg, ph, a6, pi, hg, pj, pk, pl int32
	var dG, hh, pm, b6, pn, po, pp, hi, hj, pq, pr, a7, ps, hk, pt, pu int32
	var pv, as, pw, px, py, pz, hl, hm, b7, dH, pA, pB, pC, hn, b8, ho int32
	var pD, b9, pE, pF, ca, pG, at, pH, hp, hq, pI, pJ, a8, hr, hs, dI int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, cb, dJ int32
	var dK, pK, pL, pM, hH, hI, dL, dM, pN, pO, cc, pP, au, pQ, hJ, hK int32
	var pR, pS, a9, hL, hM, dN, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, cd, dO, dP, pT, pU, pV, h1, h2, dQ, dR, pW, pX int32
	var ce, pY, av, pZ, h3, h4, p0, p1, ba, h5, h6, dS, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, cf, dT, dU, p2, p3 int32
	var p4, in, io, dV, aw, p5, p6, cg, p7, p8, dW, ip, p9, ch, iq, dX int32
	var bb, qa, ir, qb, qc, qd, qe, qf, dY, qg, qh, qi, ci, dZ, is, qj int32
	var qk, ql, qm, qn, qo, qp, it, qq, qr, d0, qs, iu, qt, qu, iv, qv int32
	var qw, qx, qy, qz, qA, qB, d1, qC, qD, qE, iw, qF, d2, qG, ix, bc int32
	var qH, qI, cj, qJ, iy, d3, d4, qK, qL, qM, ax, qN, iz, iA, ck, iB int32
	var qO, cl, qP, iC, qQ, qR, iD, cm, d5, d6, qS, qT, qU, iE, iF, ay int32
	var az, qV, iG, qW, qX, bd, qY, iH, qZ, iI, q0, q1, q2, q3, q4, d7 int32
	var q5, q6, q7, cn, d8, iJ, q8, q9, ra, rb, rc, rd, re, iK, rf, rg int32
	var d9, rh, iL, ri, rj, iM, rk, rl, rm, rn, ro, rp, rq, ea, rr, rs int32
	var rt, iN, ru, eb, rv, ec, rw, rx, ry, rz, ed, iO, iP, iQ, iR, iS int32
	var iT, rA, co, cp, ee, rB, cq, rC, rD, rE, rF, rG, aA, rH, rI, rJ int32
	var rK, rL, rM, S, ef, cr, eg, iU, eh, rN, rO, rP, rQ, rR, rS, rT int32
	var be, rU, rV, ei, bf, rW, iV, rX, rY, T, rZ, bg, r0, r1, r2, r3 int32
	var iW, r4, iX, iY, r5, iZ, r6, r7, i0, cs, r8, r9, sa, ej, sb, sc int32
	var sd, ek, se, sf, sg, ct, cu, cv, cw, sh, si, sj, sk, sl, sm, aB int32
	var sn, so, sp, i1, sq, i2, cx, el, em, sr, ss, st, i3, en, cy, cz int32
	var cA, su, sv, cB, cC, cD, cE, cF, cG, sw, sx, i4, bh, i5, bi, i6 int32
	var i7, i8, eo, ep, sy, sz, sA, sB, g, h, i, j, k, l, n, o int32
	var p, q, r, sC, sD, sE, sF, sG, sH, K, sI, sJ, sK int32
	var sL, O, sM, eq, er, i9, ja, jb, jc, jd, je, es, jf, jg, jh, et float64
	var aa, sN, eu, ev, ji, jj, jk, jl, jm, jn, ew, jo, jp, jq, ex, B float64
	var bj, U, sO, ey, ez, jr, js, jt, ju, jv, jw, eA, jx, jy, jz, eB float64
	var cH, aC, sP, eC, eD, jA, jB, jC, jD, jE, jF, eE, jG, jH, jI, eF float64
	var cI, D, cJ, s float64
	P = 0
	jJ = m.G1
	if jJ == 2 {
		goto t
	}
	aD = l0
	V = l1
	z = l2
	eG = P
	bk = P
	W = P
	A = P
	v = P
	cK = P
	eH = P
	C = P
	O = float64(0)
u:
	jZ = m.G1
	if jZ == 2 {
		goto v
	}
	f = P
w:
	j6 = m.G1
	if j6 == 0 {
		goto x
	}
	L = eG
	E = eH
y:
	j7 = m.G1
	eK = 0
	if base.B2i32(j7 == eK)|base.B2i32(f == eK) != 0 {
		goto z
	}
	c = cK
A:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	d = bk
C:
	kG = m.G1
	if kG != 0 {
		goto D
	}
	bm = base.B2i32(V != 2)
E:
	kH = m.G1
	if kH == 0 {
		goto F
	}
	aE = bm
G:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bn = V
I:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	eT = aE
K:
	kP = m.G1
	if kP == 0 {
		goto L
	}
	ab = eT
	bo = bn
	aF = W
M:
	kR = m.G1
	if kR == 0 {
		goto N
	}
	cP = bo
	aG = aF
O:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	eq = O
Q:
	kV = m.G1
	if kV == 0 {
		goto R
	}
	cR = cP
	cS = aG
	et = eq
S:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	cT = cR
	X = L
	bp = cS
	aa = et
g:
	kZ = m.G1
	if kZ == 0 {
		goto V
	}
	bq = cT
W:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
	eX = ab
Y:
	k4 = m.G1
	if k4 == 0 {
		goto Z
	}
	ac = eX
	br = bq
	aH = bp
aa:
	k6 = m.G1
	if k6 == 0 {
		goto ab
	}
	cV = br
	aI = aH
ac:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	eu = aa
ae:
	la = m.G1
	if la == 0 {
		goto af
	}
	cX = cV
	cY = aI
	ex = eu
ag:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	cZ = cX
	Y = X
	Z = cY
	B = ex
h:
	le = m.G1
	if le == 0 {
		goto aj
	}
	aJ = cZ
ak:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
	e1 = ac
am:
	lj = m.G1
	if lj == 0 {
		goto an
	}
	aK = e1
ao:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
	c0 = aJ
aq:
	e2 = 1
	lo = m.G1
	if lo != 0 {
		goto ar
	}
	aL = c0<<(uint(e2)%32) | e2
as:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(f == 11) != 0 {
		goto at
	}
	e3 = aK
au:
	ls = m.G1
	if ls == 0 {
		goto av
	}
	aM = e3
aw:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
	aN = Z
ay:
	lx = m.G1
	if lx == 0 {
		goto az
	}
	bs = aL
	bt = Y
	c2 = aN
aA:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(f == 13) != 0 {
		goto aB
	}
	e5 = aM
aC:
	lD = m.G1
	if lD == 0 {
		goto aD
	}
	bu = e5
	c5 = bs
	c6 = z
	bv = bt
	c7 = c2
	aO = C
aE:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(f == 14) != 0 {
		goto aF
	}
	fp = bu
aG:
	lM = m.G1
	if lM == 0 {
		goto aH
	}
	bw = fp
	c9 = c5
	aQ = c6
	bx = bv
	by = c7
	G = A
	aR = aO
aI:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(f == 15) != 0 {
		goto aJ
	}
	fM = c9
aK:
	lV = m.G1
	if lV == 0 {
		goto aL
	}
	bz = bw
	ai = fM
	I = aQ
	db = bx
	bA = by
	J = aR
aM:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(f == 16) != 0 {
		goto aN
	}
	gb = bz
aO:
	l7 = m.G1
	if l7 == 0 {
		goto aP
	}
	dc = gb
	N = db
	gc = bA
aQ:
	ma = m.G1
	if ma|dc == 0 {
		goto aR
	}
	dd = dc
	aS = gc
aS:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(f == 17) != 0 {
		goto aT
	}
	di = dd
aU:
	mH = m.G1
	if mH == 0 {
		bG = di
		dl = ai
		ak = aS
		goto aV
	}
	gk = di
	aT = aS
aW:
	mI = m.G1
	if mI == 0 {
		goto aX
	}
	bD = gk
aY:
	mK = m.G1
	if bD != 0 {
		goto aZ
	}
	gl = 1
a0:
	if gl != 0 {
		goto a1
	}
	bE = bD
	gp = ai
a2:
	mP = m.G1
	if mP == 0 {
		goto a3
	}
	bF = gp
a4:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(f == 19) != 0 {
		goto a5
	}
	gr = bE
a6:
	bG = gr
	dl = bF
	ak = aT
aV:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 20) != 0 {
		goto a7
	}
	gs = bG
a8:
	mW = m.G1
	if mW == 0 {
		goto a9
	}
	al = gs
	aU = dl
ba:
	mZ = m.G1
	if aU != 0 {
		goto bb
	}
	gt = 1
bc:
	if gt != 0 {
		goto bd
	}
	am = al
	dq = aU
be:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 23) != 0 {
		goto bf
	}
bg:
	nC = m.G1
	if nC == 0 {
		goto bh
	}
	du = dq
	bJ = N
	bK = d
	aV = ak
bi:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(f == 24) != 0 {
		goto bj
	}
	bS = du
bk:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(f == 25) != 0 {
		goto bl
	}
	gN = am
bm:
	ox = m.G1
	if ox == 0 {
		goto b
	}
	gO = gN
	u = bS
	y = I
	bT = bJ
	e = bK
	aZ = aV
	a0 = G
	a1 = J
	bj = B
bn:
	oy = m.G1
	if oy != 0 {
		goto bo
	}
	bU = base.B2i32(u == 0)
bp:
	oz = m.G1
	if oz == 0 {
		goto bq
	}
	gR = bU
	gS = bT
	gT = aZ
	x = a1
br:
	bW = gR
	gU = gS
	w = gT
	gV = a0
	F = v
	U = bj
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = m.G1
	if oA == 0 {
		goto bt
	}
	t = bW
	a2 = gU
	a3 = gV
bu:
	oD = m.G1
	if a2 != 0 {
		goto bv
	}
	gZ = 1
bw:
	if gZ != 0 {
		goto bx
	}
	g1 = a2
by:
	oK = m.G1
	if oK == 0 {
		goto bz
	}
	bY = g1
bA:
	oM = m.G1
	if oM == 0 {
		goto bB
	}
	bZ = bY
	ap = a3
bC:
	oN = m.G1
	if oN == 0 {
		goto bD
	}
	a4 = bZ
bE:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(f == 28) != 0 {
		goto bF
	}
	ey = U
bG:
	oR = m.G1
	if oR == 0 {
		goto bH
	}
	dB = a4
	eB = ey
bI:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(f == 29) != 0 {
		goto bJ
	}
bK:
	dC = dB
	b0 = ap
	cH = eB
i:
	oV = m.G1
	if oV == 0 {
		goto bL
	}
	b1 = dC
bM:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(f == 30) != 0 {
		goto bN
	}
	g7 = b1
bO:
	g8 = g7
	dD = b0
	aC = cH
bP:
	o0 = m.G1
	if o0 == 0 {
		goto bQ
	}
	b2 = g8
bR:
	o2 = m.G1
	if o2 == 0 {
		goto bS
	}
	b3 = b2
	aq = dD
bT:
	o3 = m.G1
	if o3 == 0 {
		goto bU
	}
	a5 = b3
bV:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(f == 31) != 0 {
		goto bW
	}
	eC = aC
bX:
	o7 = m.G1
	if o7 == 0 {
		goto bY
	}
	dE = a5
	eF = eC
bZ:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(f == 32) != 0 {
		goto b0
	}
b1:
	dF = dE
	b4 = aq
	cI = eF
j:
	pb = m.G1
	if pb == 0 {
		goto b2
	}
	b5 = dF
b3:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(f == 33) != 0 {
		goto b4
	}
	he = b5
b5:
	hf = he
	ar = b4
	D = cI
b6:
	pg = m.G1
	if pg == 0 {
		goto b7
	}
	a6 = hf
b8:
	pi = m.G1
	if a6 != 0 {
		goto b9
	}
	hg = 1
ca:
	if hg != 0 {
		goto cb
	}
	hj = a6
cc:
	pq = m.G1
	if pq == 0 {
		goto cd
	}
	a7 = hj
ce:
	ps = m.G1
	if a7 != 0 {
		goto cf
	}
	hk = 1
cg:
	if hk != 0 {
		goto ch
	}
	b8 = ar
	ho = a7
ci:
	pD = m.G1
	if pD != 0 {
		goto cj
	}
	b9 = base.B2i32(y == 0)
ck:
	pE = m.G1
	if pE == 0 {
		goto cl
	}
	ca = b9
cm:
	pG = m.G1
	if pG == 0 {
		goto cn
	}
	cb = ca
	dJ = b8
	dK = F
co:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(f == 38) != 0 {
		goto cp
	}
	hH = cb
cq:
	hI = hH
	dL = dJ
	dM = dK
cr:
	pN = m.G1
	if pN == 0 {
		goto cs
	}
	cc = hI
ct:
	pP = m.G1
	if pP == 0 {
		goto cu
	}
	cd = cc
	dO = dL
	dP = dM
cv:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(f == 39) != 0 {
		goto cw
	}
	h1 = cd
cx:
	h2 = h1
	dQ = dO
	dR = dP
cy:
	pW = m.G1
	if pW == 0 {
		goto cz
	}
	ce = h2
cA:
	pY = m.G1
	if pY == 0 {
		goto cB
	}
	cf = ce
	dT = dQ
	dU = dR
cC:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(f == 40) != 0 {
		goto cD
	}
	in = cf
cE:
	io = in
	dV = dT
	aw = dU
cF:
	p5 = m.G1
	if p5 == 0 {
		goto cG
	}
	cg = io
cH:
	p7 = m.G1
	if p7 == 0 {
		goto cI
	}
	dW = cg
	ip = dV
cJ:
	p9 = m.G1
	if p9|dW == 0 {
		goto cK
	}
	dX = dW
	bb = ip
cL:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(f == 41) != 0 {
		goto cM
	}
	d2 = dX
cN:
	qG = m.G1
	if qG == 0 {
		cm = d2
		d5 = bb
		d6 = aw
		goto cO
	}
	ix = d2
	bc = bb
cP:
	qH = m.G1
	if qH == 0 {
		goto cQ
	}
	cj = ix
cR:
	qJ = m.G1
	if cj != 0 {
		goto cS
	}
	iy = 1
cT:
	if iy != 0 {
		goto cU
	}
	ck = cj
	iB = aw
cV:
	qO = m.G1
	if qO == 0 {
		goto cW
	}
	cl = iB
cX:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(f == 43) != 0 {
		goto cY
	}
	iD = ck
cZ:
	cm = iD
	d5 = bc
	d6 = cl
cO:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(f == 44) != 0 {
		goto c0
	}
	iE = cm
c1:
	iF = iE
	ay = d5
	az = d6
c2:
	qV = m.G1
	if qV == 0 {
		goto c3
	}
	bd = iF
c4:
	qY = m.G1
	if bd != 0 {
		goto c5
	}
	iH = 1
c6:
	if iH != 0 {
		goto c7
	}
	ec = bd
c8:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(f == 46) != 0 {
		goto c9
	}
da:
	ry = m.G1
	if ry == 0 {
		goto db
	}
	co = ec
	cp = ay
	ee = az
dc:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(f == 47) != 0 {
		goto dd
	}
	i2 = co
de:
	cx = i2
	el = cp
	em = ee
df:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(f == 48) != 0 {
		goto dg
	}
	i3 = t
dh:
	en = i3
	cy = cx
	cz = el
	cA = em
k:
	su = m.G1
	if su == 0 {
		goto di
	}
	cB = en
	cC = cy
	cD = w
	cE = cz
	cF = cA
	cG = x
	cJ = D
f:
	sw = m.G1
	if sw == 0 {
		goto dj
	}
	eo = cB
	ep = u
dk:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(f == 49) != 0 {
		goto dl
	}
dm:
	sA = m.G1
	if sA == 0 {
		goto dn
	}
b:
	sB = m.G1
	if sB == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 52
	jN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(H)))
	jP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(H)+20))
	jT = *(*int32)(unsafe.Add(a, uint32(H)+24))
	sL = *(*float64)(unsafe.Add(a, uint32(H)+28))
	jU = *(*int32)(unsafe.Add(a, uint32(H)+36))
	jV = *(*int32)(unsafe.Add(a, uint32(H)+40))
	jW = *(*int32)(unsafe.Add(a, uint32(H)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(H)+48))
	jY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aD = jO
	V = jY
	z = jP
	eG = jQ
	bk = jR
	W = jS
	A = jT
	v = jU
	cK = jV
	eH = jW
	C = jX
	O = sL
	goto u
a:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = r
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(K)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = q
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 52
	m.StepsLeft = b
	return 0
v:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	f = j5
	goto w
x:
	eI = m.G0
	eJ = eI - 80
	m.G0 = eJ
	L = eI
	E = eJ
	goto y
z:
	cL = 0
	j8 = m.G1
	if j8 == 2 {
		goto dp
	}
	eM = cL
	eN = cL
dq:
	kf = m.G1
	if kf == 2 {
		goto dr
	}
	eO = cL
ds:
	km = m.G1
	if km == 0 {
		goto dt
	}
	bl = eM
	cM = eN
du:
	kp = m.G1
	eP = 0
	if base.B2i32(kp == eP)|base.B2i32(eO == eP) != 0 {
		goto dv
	}
	cN = bl
dw:
	ks = m.G1
	if ks == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kC = m.G1
	if kC == 1 {
		g = aD
		h = V
		i = z
		j = L
		k = bk
		l = W
		n = A
		o = v
		p = cK
		q = C
		s = O
		r = 0
		goto a
	}
	c = eR
	goto A
dp:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 8
	kc = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(eL)))
	ke = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	eM = kd
	eN = ke
	goto dq
dy:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = 0
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bl
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = cM
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 8
	eR = 0
	goto l
dr:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	eO = kl
	goto ds
dt:
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	ko = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = ko
	cM = kn
	goto du
dv:
	m.StepsLeft = b - 1
	kq = Fn2662(m, bl, cM, 8, 48)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto dy
	}
	cN = kq
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(cN+8))) = 2
	eR = cN
	goto l
B:
	m.StepsLeft = b - 1
	kE = Fn2338(m, aD, 17127700)
	a = m.M
	b = m.StepsLeft
	eS = 1
	kF = m.G1
	if kF == eS {
		g = aD
		h = V
		i = z
		j = L
		k = bk
		l = W
		n = A
		o = v
		p = c
		q = C
		s = O
		r = eS
		goto a
	}
	d = kE
	goto C
D:
	bm = aD
	goto E
F:
	if bm != 0 {
		gO = bm
		u = V
		y = z
		bT = L
		e = d
		aZ = W
		a0 = A
		a1 = C
		bj = O
		goto bn
	}
	kI = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = kI
	goto G
H:
	m.StepsLeft = b - 1
	kK = Fn318(m, d)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		g = aE
		h = V
		i = z
		j = L
		k = d
		l = W
		n = A
		o = v
		p = c
		q = C
		s = O
		r = 2
		goto a
	}
	bn = kK
	goto I
J:
	m.StepsLeft = b - 1
	kN = Fn2883(m, c, aE, bn)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		g = aE
		h = bn
		i = z
		j = L
		k = d
		l = W
		n = A
		o = v
		p = c
		q = C
		s = O
		r = 3
		goto a
	}
	eT = kN
	goto K
L:
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	kQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = kQ
	bo = eU & 128
	aF = eU
	goto M
N:
	if bo != 0 {
		cR = bo
		cS = aF
		et = O
		goto S
	}
	cO = aF & 4
	if cO != 0 {
		cT = cO
		X = L
		bp = aF
		aa = O
		goto g
	}
	kS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = cO
	aG = kS
	goto O
P:
	m.StepsLeft = b - 1
	sM = Fn320(m, d)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = ab
		h = cP
		i = z
		j = L
		k = d
		l = aG
		n = A
		o = v
		p = c
		q = C
		s = O
		r = 4
		goto a
	}
	eq = sM
	goto Q
R:
	kW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = kW | 4
	er = base.F64_convert_i32_s(aG)
	if base.F64_lt(er, eq) != 0 {
		goto dz
	}
	i9 = base.F64_floor(base.F64_div(base.F64_add(er, float64(-1.86721625e+06)), float64(36524.25)))
	ja = base.F64_sub(base.F64_add(i9, base.F64_convert_i32_s(aG+1)), base.F64_floor(base.F64_mul(i9, float64(0.25))))
dA:
	jb = base.F64_add(ja, float64(1524))
	jc = float64(365.25)
	jd = base.F64_floor(base.F64_div(base.F64_add(jb, float64(-122.1)), jc))
	je = base.F64_sub(jb, base.F64_floor(base.F64_mul(jd, jc)))
	es = base.F64_floor(base.F64_div(je, float64(30.6001)))
	cQ = base.F64_le(es, float64(13))
	if cQ != 0 {
		goto dB
	}
	jf = float64(-4715)
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(jd, jf))
	jg = base.F64_sub(je, base.F64_floor(base.F64_mul(es, float64(30.6001))))
	eV = base.I32_trunc_sat_f64_s(jg) << 17
	if cQ != 0 {
		goto dD
	}
	jh = float64(-13)
dE:
	eW = eV | base.I32_trunc_sat_f64_s(base.F64_add(es, jh))<<22
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eW
	cT = eW
	X = eV
	bp = cQ
	aa = jg
	goto g
dz:
	ja = er
	goto dA
dB:
	jf = float64(-4716)
	goto dC
dD:
	jh = float64(-1)
	goto dE
T:
	m.StepsLeft = b - 1
	Fn315(m, d)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		g = ab
		h = cR
		i = z
		j = L
		k = d
		l = cS
		n = A
		o = v
		p = c
		q = C
		s = et
		r = 5
		goto a
	}
	goto U
V:
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bq = int32(uint32(k0)>>21)&30 | 1
	goto W
X:
	m.StepsLeft = b - 1
	k2 = Fn2883(m, c, ab, bq)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = ab
		h = bq
		i = z
		j = X
		k = d
		l = bp
		n = A
		o = v
		p = c
		q = C
		s = aa
		r = 6
		goto a
	}
	eX = k2
	goto Y
Z:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	k5 = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = k5
	br = eY & 128
	aH = eY
	goto aa
ab:
	if br != 0 {
		cX = br
		cY = aH
		ex = aa
		goto ag
	}
	cU = aH & 4
	if cU != 0 {
		cZ = cU
		Y = X
		Z = aH
		B = aa
		goto h
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = cU
	aI = k7
	goto ac
ad:
	m.StepsLeft = b - 1
	sN = Fn320(m, d)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		g = ac
		h = cV
		i = z
		j = X
		k = d
		l = aI
		n = A
		o = v
		p = c
		q = C
		s = aa
		r = 7
		goto a
	}
	eu = sN
	goto ae
af:
	lb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = lb | 4
	ev = base.F64_convert_i32_s(aI)
	if base.F64_lt(ev, eu) != 0 {
		goto dF
	}
	ji = base.F64_floor(base.F64_div(base.F64_add(ev, float64(-1.86721625e+06)), float64(36524.25)))
	jj = base.F64_sub(base.F64_add(ji, base.F64_convert_i32_s(aI+1)), base.F64_floor(base.F64_mul(ji, float64(0.25))))
dG:
	jk = base.F64_add(jj, float64(1524))
	jl = float64(365.25)
	jm = base.F64_floor(base.F64_div(base.F64_add(jk, float64(-122.1)), jl))
	jn = base.F64_sub(jk, base.F64_floor(base.F64_mul(jm, jl)))
	ew = base.F64_floor(base.F64_div(jn, float64(30.6001)))
	cW = base.F64_le(ew, float64(13))
	if cW != 0 {
		goto dH
	}
	jo = float64(-4715)
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(jm, jo))
	jp = base.F64_sub(jn, base.F64_floor(base.F64_mul(ew, float64(30.6001))))
	eZ = base.I32_trunc_sat_f64_s(jp) << 17
	if cW != 0 {
		goto dJ
	}
	jq = float64(-13)
dK:
	e0 = eZ | base.I32_trunc_sat_f64_s(base.F64_add(ew, jq))<<22
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e0
	cZ = e0
	Y = eZ
	Z = cW
	B = jp
	goto h
dF:
	jj = ev
	goto dG
dH:
	jo = float64(-4716)
	goto dI
dJ:
	jq = float64(-1)
	goto dK
ah:
	m.StepsLeft = b - 1
	Fn315(m, d)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		g = ac
		h = cX
		i = z
		j = X
		k = d
		l = cY
		n = A
		o = v
		p = c
		q = C
		s = ex
		r = 8
		goto a
	}
	goto ai
aj:
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	aJ = lf&62 | 1
	goto ak
al:
	m.StepsLeft = b - 1
	lh = Fn2883(m, c, ac, aJ)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		g = ac
		h = aJ
		i = z
		j = Y
		k = d
		l = Z
		n = A
		o = v
		p = c
		q = C
		s = B
		r = 9
		goto a
	}
	e1 = lh
	goto am
an:
	lk = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = lk
	goto ao
ap:
	m.StepsLeft = b - 1
	lm = Fn319(m, d)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		g = aK
		h = aJ
		i = z
		j = Y
		k = d
		l = Z
		n = A
		o = v
		p = c
		q = C
		s = B
		r = 10
		goto a
	}
	c0 = lm
	goto aq
ar:
	aL = c0
	goto as
at:
	m.StepsLeft = b - 1
	lq = Fn2883(m, c, aK, aL)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		g = aK
		h = aL
		i = z
		j = Y
		k = d
		l = Z
		n = A
		o = v
		p = c
		q = C
		s = B
		r = 11
		goto a
	}
	e3 = lq
	goto au
av:
	lt = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = lt
	goto aw
ax:
	m.StepsLeft = b - 1
	lv = Fn316(m, d)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		g = aM
		h = aL
		i = z
		j = Y
		k = d
		l = Z
		n = A
		o = v
		p = c
		q = C
		s = B
		r = 12
		goto a
	}
	aN = lv
	goto ay
az:
	if aN <= -2 {
		goto dL
	}
	lz = base.I32_rem_u_s(aN+1, int32(7))
	c1 = lz
dM:
	e4 = 1
	bs = c1<<(uint(e4)%32) | e4
	bt = 1
	c2 = c1
	goto aA
dL:
	ly = base.I32_rem_u_s(-2-aN, int32(7))
	c1 = 6 - ly
	goto dM
aB:
	m.StepsLeft = b - 1
	lB = Fn2883(m, c, aM, bs)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		g = aM
		h = bs
		i = z
		j = bt
		k = d
		l = c2
		n = A
		o = v
		p = c
		q = C
		s = B
		r = 13
		goto a
	}
	e5 = lB
	goto aC
aD:
	if z == 0 {
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	lF = base.B2i32(ad&128 == 0)
	if ad&128 == 0 {
		goto dN
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad&8 == 0 {
		goto dO
	}
	ff = z
	fg = e6
	fh = ad
	fi = C
dP:
	fj = int32(uint32(fg)>>11) & 62
	fk = fj
	fl = ff
	fm = fh
	fn = fi
	fo = fj | 1
dQ:
	bu = lE
	c5 = fk
	c6 = fl
	bv = fo
	c7 = fm
	aO = fn
	goto aE
dN:
	fk = lF
	fl = z
	fm = ad
	fn = C
	fo = bt
	goto dQ
dO:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad | 8
	lG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = lG + lH
	e7 = 86400
	lI = base.B2i32(86399 < uint32(ae))
	if 86399 < uint32(ae) {
		goto dR
	}
	e8 = ae
dS:
	if ae < 0 {
		goto dT
	}
	c3 = e8
dU:
	e9 = 3600
	fa = base.I32_div_s(c3, e9)
	fb = c3 - fa*e9
	fc = 60
	c4 = base.I32_div_s(base.I32_extend16_s(fb), fc)
	fd = base.I32_extend16_s(c4) << 6
	fe = e6&66977792 | fa<<12 | base.I32_extend16_s(fb-c4*fc) | fd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fe
	ff = fd
	fg = fe
	fh = c4
	fi = lI
	goto dP
dR:
	e8 = ae - e7
	goto dS
dT:
	c3 = ae + e7
	goto dU
aF:
	m.StepsLeft = b - 1
	lK = Fn2883(m, c, bu, bv)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		g = bu
		h = c5
		i = c6
		j = bv
		k = d
		l = c7
		n = A
		o = v
		p = c
		q = aO
		s = B
		r = 14
		goto a
	}
	fp = lK
	goto aG
aH:
	lN = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	lO = base.B2i32(aP&128 == 0)
	if aP&128 == 0 {
		goto dV
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fr = aP & 8
	if fr == 0 {
		goto dW
	}
	fC = fr
	fD = fq
	fE = A
	fF = aO
dX:
	fG = int32(uint32(fD)>>5) & 126
	fH = fG
	fI = fC
	fJ = fE
	fK = fF
	fL = fG | 1
dY:
	bw = 1
	c9 = fH
	aQ = fI
	bx = lN
	by = fL
	G = fJ
	aR = fK
	goto aI
dV:
	fH = aP
	fI = lO
	fJ = A
	fK = aO
	fL = 1
	goto dY
dW:
	*(*int32)(unsafe.Add(a, uint32(d))) = aP | 8
	lP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = lP + lQ
	fs = 86400
	lR = base.B2i32(86399 < uint32(af))
	if 86399 < uint32(af) {
		goto dZ
	}
	ft = af
d0:
	if af < 0 {
		goto d1
	}
	c8 = ft
d2:
	fu = 3600
	fv = base.I32_div_s(c8, fu)
	fw = fq&66977792 | fv<<12
	fx = c8 - fv*fu
	fy = 60
	fz = base.I32_div_s(base.I32_extend16_s(fx), fy)
	fA = base.I32_extend16_s(fz) << 6
	fB = fw | base.I32_extend16_s(fx-fz*fy) | fA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fB
	fC = fA
	fD = fB
	fE = lR
	fF = fw
	goto dX
dZ:
	ft = af - fs
	goto d0
d1:
	c8 = af + fs
	goto d2
aJ:
	m.StepsLeft = b - 1
	lT = Fn2883(m, c, bx, by)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		g = bw
		h = c9
		i = aQ
		j = bx
		k = d
		l = by
		n = G
		o = v
		p = c
		q = aR
		s = B
		r = 15
		goto a
	}
	fM = lT
	goto aK
aL:
	lW = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	lX = base.B2i32(ag&128 == 0)
	if ag&128 == 0 {
		goto d3
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fO = ag & 8
	if fO == 0 {
		goto d4
	}
	f0 = fN
	f1 = fO
	f2 = aQ
	f3 = ag
	f4 = aR
d5:
	f5 = 1
	f6 = f1
	f7 = f2
	f8 = f3
	f9 = f4
	ga = f0<<(uint(f5)%32)&126 | f5
d6:
	bz = ga
	ai = f6
	I = f7
	db = f8
	bA = lW
	J = f9
	goto aM
d3:
	f6 = lX
	f7 = aQ
	f8 = ag
	f9 = aR
	ga = bw
	goto d6
d4:
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | 8
	lY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = lY + lZ
	fP = 86400
	l3 = base.B2i32(86399 < uint32(ah))
	if 86399 < uint32(ah) {
		goto d7
	}
	fQ = ah
d8:
	if ah < 0 {
		goto d9
	}
	da = fQ
ea:
	fR = 3600
	fS = base.I32_div_s(da, fR)
	fT = fN&66977792 | fS<<12
	fU = da - fS*fR
	fV = 60
	fW = base.I32_div_s(base.I32_extend16_s(fU), fV)
	fX = fW * fV
	fY = fT | base.I32_extend16_s(fU-fX)
	fZ = fY | base.I32_extend16_s(fW)<<6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fZ
	f0 = fZ
	f1 = fY
	f2 = fT
	f3 = fX
	f4 = l3
	goto d5
d7:
	fQ = ah - fP
	goto d8
d9:
	da = ah + fP
	goto ea
aN:
	m.StepsLeft = b - 1
	l5 = Fn2883(m, c, bA, bz)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		g = bz
		h = ai
		i = I
		j = db
		k = d
		l = bA
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 16
		goto a
	}
	gb = l5
	goto aO
aP:
	l8 = *(*int32)(unsafe.Add(a, _consts[10]))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dc = base.B2i32(l9&128 == 0)
	N = l8
	gc = 1
	goto aQ
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gd = base.B2i32(bB&1 == 0)
	if bB&1 == 0 {
		gk = gd
		aT = bB
		goto aW
	}
	dd = gd
	aS = bB
	goto aS
aT:
	ge = 0
	mc = m.G1
	if mc == 2 {
		goto eb
	}
	bC = aS
	df = 2000000001
	gf = ge
ec:
	mk = m.G1
	if mk == 2 {
		goto ed
	}
	gg = ge
ee:
	mr = m.G1
	if mr == 0 {
		goto ef
	}
	dg = gf
eg:
	mt = m.G1
	gh = 0
	if base.B2i32(mt == gh)|base.B2i32(gg == gh) != 0 {
		goto eh
	}
	gi = bC
ei:
	mw = m.G1
	if mw == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mG = m.G1
	if mG == 1 {
		g = dd
		h = ai
		i = I
		j = N
		k = d
		l = aS
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 17
		goto a
	}
	di = gj
	goto aU
eb:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(de)))
	mi = *(*int32)(unsafe.Add(a, uint32(de)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(de)+8))
	bC = mh
	df = mi
	gf = mj
	goto ec
ek:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bC
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = dg
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 12
	gj = 0
	goto m
ed:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	gg = mq
	goto ee
ef:
	ms = *(*int32)(unsafe.Add(a, _consts[11]))
	dg = ms
	goto eg
eh:
	m.StepsLeft = b - 1
	mu = Fn4730(m, dg, bC, df)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		goto ek
	}
	gi = mu
	goto ei
ej:
	gj = gi
	goto m
aX:
	mJ = *(*int32)(unsafe.Add(a, _consts[12]))
	bD = mJ
	goto aY
aZ:
	gl = mK
	goto a0
a1:
	dj = bD
	dk = ai
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(f == 18) != 0 {
		goto em
	}
	aj = dj
en:
	mO = m.G1
	if mO == 0 {
		goto eo
	}
	gn = dk
ep:
	bE = aj
	gp = gn
	goto a2
em:
	m.StepsLeft = b - 1
	mM = Fn5582(m, 16819397, 3)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		g = dj
		h = dk
		i = I
		j = N
		k = d
		l = aT
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 18
		goto a
	}
	aj = mM
	goto en
eo:
	*(*int32)(unsafe.Add(a, _consts[12])) = aj
	gm = base.B2i32(aj == 0)
	if aj == 0 {
		dj = aj
		dk = gm
		goto el
	}
	gn = gm
	goto ep
a3:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 2000000001
	bF = E + 16
	goto a4
a5:
	gq = 1
	m.StepsLeft = b - 1
	mR = Fn6295(m, aT, bE, gq, bF)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == gq {
		g = bE
		h = bF
		i = I
		j = N
		k = d
		l = aT
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 19
		goto a
	}
	gr = mR
	goto a6
a7:
	m.StepsLeft = b - 1
	mU = Fn2883(m, c, N, bG)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		g = bG
		h = dl
		i = I
		j = N
		k = d
		l = ak
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 20
		goto a
	}
	gs = mU
	goto a8
a9:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	mY = *(*int32)(unsafe.Add(a, _consts[13]))
	al = mY
	aU = mX & 128
	goto ba
bb:
	gt = mZ
	goto bc
bd:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(f == 21) != 0 {
		goto eq
	}
	bI = aU
er:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(f == 22) != 0 {
		goto es
	}
	gA = al
et:
	nz = m.G1
	if nz == 0 {
		goto b
	}
	am = gA
	dq = bI
	goto be
eq:
	gu = 0
	m1 = m.G1
	if m1 == 2 {
		goto eu
	}
	bH = 16909249
	dn = 6
	gv = gu
ev:
	m9 = m.G1
	if m9 == 2 {
		goto ew
	}
	gw = gu
ex:
	ng = m.G1
	if ng == 0 {
		goto ey
	}
	do = gv
ez:
	ni = m.G1
	gx = 0
	if base.B2i32(ni == gx)|base.B2i32(gw == gx) != 0 {
		goto eA
	}
	gy = bH
eB:
	nl = m.G1
	if nl == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nv = m.G1
	if nv == 1 {
		g = al
		h = aU
		i = I
		j = N
		k = d
		l = ak
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 21
		goto a
	}
	bI = gz
	goto er
eu:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 12
	m5 = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	m7 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	bH = m6
	dn = m7
	gv = m8
	goto ev
eD:
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = 0
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 4
	nr = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bH
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = do
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 12
	gz = 0
	goto n
ew:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	gw = nf
	goto ex
ey:
	nh = *(*int32)(unsafe.Add(a, _consts[14]))
	do = nh
	goto ez
eA:
	m.StepsLeft = b - 1
	nj = Fn5245(m, do, bH, dn, 2)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		goto eD
	}
	gy = nj
	goto eB
eC:
	gz = gy
	goto n
es:
	m.StepsLeft = b - 1
	nx = Fn2883(m, c, al, bI)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		g = al
		h = bI
		i = I
		j = N
		k = d
		l = ak
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 22
		goto a
	}
	gA = nx
	goto et
bf:
	m.StepsLeft = b - 1
	Fn324(m, d)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		g = am
		h = dq
		i = I
		j = N
		k = d
		l = ak
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 23
		goto a
	}
	goto bg
bh:
	nD = *(*int32)(unsafe.Add(a, _consts[15]))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dr < 0 {
		goto eE
	}
	gB = 43
eF:
	*(*int32)(unsafe.Add(a, uint32(E))) = gB
	gC = dr >> 31
	ds = dr ^ gC - gC
	gD = 3600
	dt = base.I32_div_u_s(ds, gD)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dt
	gE = base.I32_div_u_s((ds-dt*gD)&65535, int32(60))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = gE
	du = gE
	bJ = dt
	bK = ds
	aV = nD
	goto bi
eE:
	gB = 45
	goto eF
bj:
	bL = 0
	nF = m.G1
	if nF == 2 {
		goto eG
	}
	Q = aV
	dv = 16872780
	bM = E
	dw = bL
	gF = bL
	dx = bL
eH:
	nQ = m.G1
	if nQ == 2 {
		goto eI
	}
	aW = bL
eJ:
	nX = m.G1
	if nX == 0 {
		goto eK
	}
	aX = gF
eL:
	nZ = m.G1
	gG = 0
	if base.B2i32(nZ == gG)|base.B2i32(aW == gG) != 0 {
		goto eM
	}
	R = dw
eN:
	n2 = m.G1
	if n2 != 0 {
		goto eO
	}
	aY = base.B2i32(Q == 0)
eP:
	n3 = m.G1
	if n3 == 0 {
		goto eQ
	}
eR:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(aW == 1) != 0 {
		goto eS
	}
	gI = Q
eT:
	gJ = gI
eU:
	n8 = m.G1
	if n8 == 0 {
		goto eV
	}
	bN = gJ
eW:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(aW == 2) != 0 {
		goto eX
	}
eY:
	od = m.G1
	if od == 0 {
		goto eZ
	}
	dz = bN
e0:
	oe = m.G1
	if oe == 0 {
		goto e1
	}
	dA = dz
e2:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(aW == 3) != 0 {
		goto e3
	}
e4:
	oj = m.G1
	if oj == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ot = m.G1
	if ot == 1 {
		g = am
		h = du
		i = I
		j = bJ
		k = bK
		l = aV
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 24
		goto a
	}
	bS = gM
	goto bk
eG:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 24
	nJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(an)))
	nL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(an)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(an)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Q = nK
	dv = nP
	bM = nL
	dw = nM
	gF = nN
	dx = nO
	goto eH
c:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = bR
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bO
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bQ
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 24
	gM = 0
	goto o
eI:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 4
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	aW = nW
	goto eJ
eK:
	nY = m.G0
	dy = nY - 16
	m.G0 = dy
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = bM
	aX = dy
	goto eL
eM:
	m.StepsLeft = b - 1
	n0 = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		bO = Q
		bP = dw
		bQ = dx
		bR = 0
		goto c
	}
	R = n0
	goto eN
eO:
	aY = dx
	goto eP
eQ:
	if aY != 0 {
		gJ = Q
		goto eU
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if 2 <= n4 {
		dz = Q
		goto e0
	}
	goto eR
eS:
	m.StepsLeft = b - 1
	n6 = Fn1972(m, R, Q)
	a = m.M
	b = m.StepsLeft
	gH = 1
	n7 = m.G1
	if n7 == gH {
		bO = Q
		bP = R
		bQ = aY
		bR = gH
		goto c
	}
	gI = n6
	goto eT
eV:
	gK = R + 12
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if n9&32 != 0 {
		goto e6
	}
	gL = gK
e7:
	bN = gL
	goto eW
e6:
	oa = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = oa
	goto e7
eX:
	m.StepsLeft = b - 1
	Fn5161(m, R, bN, dv, bM)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		bO = bN
		bP = R
		bQ = aY
		bR = 2
		goto c
	}
	goto eY
eZ:
	m.G0 = aX + 16
	gM = R
	goto o
e1:
	of = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = of
	og = *(*int32)(unsafe.Add(a, _consts[16]))
	dA = og
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn2311(m, dA, 16805555, aX)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		bO = dA
		bP = R
		bQ = aY
		bR = 3
		goto c
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	ov = Fn2883(m, c, am, bS)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		g = am
		h = bS
		i = I
		j = bJ
		k = bK
		l = aV
		n = G
		o = v
		p = c
		q = J
		s = B
		r = 25
		goto a
	}
	gN = ov
	goto bm
bo:
	bU = gO
	goto bp
bq:
	if bU != 0 {
		cB = bU
		cC = bT
		cD = aZ
		cE = a0
		cF = v
		cG = a1
		cJ = bj
		goto f
	}
	gP = u & 3
	if gP != 0 {
		cB = gP
		cC = bT
		cD = aZ
		cE = a0
		cF = v
		cG = a1
		cJ = bj
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	gQ = base.B2i32(bV&31 != 7)
	if bV&31 != 7 {
		cB = bV
		cC = gQ
		cD = aZ
		cE = a0
		cF = v
		cG = a1
		cJ = bj
		goto f
	}
	gR = bV
	gS = gQ
	gT = 0
	x = u + 8
	goto br
bt:
	if bW&8192 == 0 {
		goto e8
	}
	if uint32(int32(uint32(bW)>>15)&127) <= uint32(w) {
		goto b
	}
	gW = x
e9:
	gX = *(*int32)(unsafe.Add(a, uint32(gW+w<<2)))
	gY = *(*int32)(unsafe.Add(a, _consts[2]))
	t = gX
	a2 = base.B2i32(gX != gY)
	a3 = gY
	goto bu
e8:
	oB = *(*int32)(unsafe.Add(a, uint32(x)))
	if oB <= w {
		goto b
	}
	oC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gW = oC
	goto e9
bv:
	gZ = oD
	goto bw
bx:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(f == 26) != 0 {
		goto fa
	}
	bX = a2
fb:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(f == 27) != 0 {
		goto fc
	}
	g0 = bX
fd:
	g1 = g0
	goto by
fa:
	m.StepsLeft = b - 1
	oF = Fn318(m, e)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		g = t
		h = u
		i = y
		j = a2
		k = e
		l = w
		n = a3
		o = F
		p = c
		q = x
		s = U
		r = 26
		goto a
	}
	bX = oF
	goto fb
fc:
	m.StepsLeft = b - 1
	oI = Fn2883(m, c, t, bX)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		g = t
		h = u
		i = y
		j = bX
		k = e
		l = w
		n = a3
		o = F
		p = c
		q = x
		s = U
		r = 27
		goto a
	}
	g0 = oI
	goto fd
bz:
	oL = *(*int32)(unsafe.Add(a, _consts[3]))
	bY = base.B2i32(oL != t)
	goto bA
bB:
	if bY != 0 {
		g8 = bY
		dD = a3
		aC = U
		goto bP
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = g2
	ap = g2 & 128
	goto bC
bD:
	if ap != 0 {
		dB = bZ
		eB = U
		goto bI
	}
	g3 = bZ & 4
	if g3 != 0 {
		dC = g3
		b0 = ap
		cH = U
		goto i
	}
	oO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = oO
	goto bE
bF:
	m.StepsLeft = b - 1
	sO = Fn320(m, e)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		g = t
		h = u
		i = y
		j = a4
		k = e
		l = w
		n = ap
		o = F
		p = c
		q = x
		s = U
		r = 28
		goto a
	}
	ey = sO
	goto bG
bH:
	oS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = oS | 4
	ez = base.F64_convert_i32_s(a4)
	if base.F64_lt(ez, ey) != 0 {
		goto fe
	}
	jr = base.F64_floor(base.F64_div(base.F64_add(ez, float64(-1.86721625e+06)), float64(36524.25)))
	js = base.F64_sub(base.F64_add(jr, base.F64_convert_i32_s(a4+1)), base.F64_floor(base.F64_mul(jr, float64(0.25))))
ff:
	jt = base.F64_add(js, float64(1524))
	ju = float64(365.25)
	jv = base.F64_floor(base.F64_div(base.F64_add(jt, float64(-122.1)), ju))
	jw = base.F64_sub(jt, base.F64_floor(base.F64_mul(jv, ju)))
	eA = base.F64_floor(base.F64_div(jw, float64(30.6001)))
	g4 = base.F64_le(eA, float64(13))
	if g4 != 0 {
		goto fg
	}
	jx = float64(-4715)
fh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(jv, jx))
	jy = base.F64_sub(jw, base.F64_floor(base.F64_mul(eA, float64(30.6001))))
	g5 = base.I32_trunc_sat_f64_s(jy) << 17
	if g4 != 0 {
		goto fi
	}
	jz = float64(-13)
fj:
	g6 = g5 | base.I32_trunc_sat_f64_s(base.F64_add(eA, jz))<<22
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g6
	dC = g6
	b0 = g5
	cH = jy
	goto i
fe:
	js = ez
	goto ff
fg:
	jx = float64(-4716)
	goto fh
fi:
	jz = float64(-1)
	goto fj
bJ:
	m.StepsLeft = b - 1
	Fn315(m, e)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		g = t
		h = u
		i = y
		j = dB
		k = e
		l = w
		n = ap
		o = F
		p = c
		q = x
		s = eB
		r = 29
		goto a
	}
	goto bK
bL:
	oW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = int32(uint32(oW)>>21)&30 | 1
	goto bM
bN:
	m.StepsLeft = b - 1
	oY = Fn2883(m, c, t, b1)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		g = t
		h = u
		i = y
		j = b1
		k = e
		l = w
		n = b0
		o = F
		p = c
		q = x
		s = cH
		r = 30
		goto a
	}
	g7 = oY
	goto bO
bQ:
	o1 = *(*int32)(unsafe.Add(a, _consts[4]))
	b2 = base.B2i32(o1 != t)
	goto bR
bS:
	if b2 != 0 {
		hf = b2
		ar = dD
		D = aC
		goto b6
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = g9
	aq = g9 & 128
	goto bT
bU:
	if aq != 0 {
		dE = b3
		eF = aC
		goto bZ
	}
	ha = b3 & 4
	if ha != 0 {
		dF = ha
		b4 = aq
		cI = aC
		goto j
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = o4
	goto bV
bW:
	m.StepsLeft = b - 1
	sP = Fn320(m, e)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		g = t
		h = u
		i = y
		j = a5
		k = e
		l = w
		n = aq
		o = F
		p = c
		q = x
		s = aC
		r = 31
		goto a
	}
	eC = sP
	goto bX
bY:
	o8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o8 | 4
	eD = base.F64_convert_i32_s(a5)
	if base.F64_lt(eD, eC) != 0 {
		goto fk
	}
	jA = base.F64_floor(base.F64_div(base.F64_add(eD, float64(-1.86721625e+06)), float64(36524.25)))
	jB = base.F64_sub(base.F64_add(jA, base.F64_convert_i32_s(a5+1)), base.F64_floor(base.F64_mul(jA, float64(0.25))))
fl:
	jC = base.F64_add(jB, float64(1524))
	jD = float64(365.25)
	jE = base.F64_floor(base.F64_div(base.F64_add(jC, float64(-122.1)), jD))
	jF = base.F64_sub(jC, base.F64_floor(base.F64_mul(jE, jD)))
	eE = base.F64_floor(base.F64_div(jF, float64(30.6001)))
	hb = base.F64_le(eE, float64(13))
	if hb != 0 {
		goto fm
	}
	jG = float64(-4715)
fn:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(jE, jG))
	jH = base.F64_sub(jF, base.F64_floor(base.F64_mul(eE, float64(30.6001))))
	hc = base.I32_trunc_sat_f64_s(jH) << 17
	if hb != 0 {
		goto fo
	}
	jI = float64(-13)
fp:
	hd = hc | base.I32_trunc_sat_f64_s(base.F64_add(eE, jI))<<22
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hd
	dF = hd
	b4 = hc
	cI = jH
	goto j
fk:
	jB = eD
	goto fl
fm:
	jG = float64(-4716)
	goto fn
fo:
	jI = float64(-1)
	goto fp
b0:
	m.StepsLeft = b - 1
	Fn315(m, e)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g = t
		h = u
		i = y
		j = dE
		k = e
		l = w
		n = aq
		o = F
		p = c
		q = x
		s = eF
		r = 32
		goto a
	}
	goto b1
b2:
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	b5 = pc&62 | 1
	goto b3
b4:
	m.StepsLeft = b - 1
	pe = Fn2883(m, c, t, b5)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		g = t
		h = u
		i = y
		j = b5
		k = e
		l = w
		n = b4
		o = F
		p = c
		q = x
		s = cI
		r = 33
		goto a
	}
	he = pe
	goto b5
b7:
	ph = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = base.B2i32(ph != t)
	goto b8
b9:
	hg = pi
	goto ca
cb:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(f == 34) != 0 {
		goto fq
	}
	dG = a6
fr:
	hh = 1
	pm = m.G1
	if pm != 0 {
		goto fs
	}
	b6 = dG<<(uint(hh)%32) | hh
ft:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(f == 35) != 0 {
		goto fu
	}
	hi = b6
fv:
	hj = hi
	goto cc
fq:
	m.StepsLeft = b - 1
	pk = Fn319(m, e)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		g = t
		h = u
		i = y
		j = a6
		k = e
		l = w
		n = ar
		o = F
		p = c
		q = x
		s = D
		r = 34
		goto a
	}
	dG = pk
	goto fr
fs:
	b6 = dG
	goto ft
fu:
	m.StepsLeft = b - 1
	po = Fn2883(m, c, t, b6)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		g = t
		h = u
		i = y
		j = b6
		k = e
		l = w
		n = ar
		o = F
		p = c
		q = x
		s = D
		r = 35
		goto a
	}
	hi = po
	goto fv
cd:
	pr = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = base.B2i32(pr != t)
	goto ce
cf:
	hk = ps
	goto cg
ch:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(f == 36) != 0 {
		goto fw
	}
	as = a7
fx:
	pw = m.G1
	if pw == 0 {
		goto fy
	}
	b7 = as
	dH = ar
fz:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(f == 37) != 0 {
		goto fA
	}
	hn = b7
fB:
	b8 = dH
	ho = hn
	goto ci
fw:
	m.StepsLeft = b - 1
	pu = Fn316(m, e)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		g = t
		h = u
		i = y
		j = a7
		k = e
		l = w
		n = ar
		o = F
		p = c
		q = x
		s = D
		r = 36
		goto a
	}
	as = pu
	goto fx
fy:
	px = base.B2i32(-2 < as)
	if -2 < as {
		goto fC
	}
	pz = base.I32_rem_u_s(-2-as, int32(7))
	hl = 6 - pz
fD:
	hm = 1
	b7 = hl<<(uint(hm)%32) | hm
	dH = px
	goto fz
fC:
	py = base.I32_rem_u_s(as+1, int32(7))
	hl = py
	goto fD
fA:
	m.StepsLeft = b - 1
	pB = Fn2883(m, c, t, b7)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		g = t
		h = u
		i = y
		j = b7
		k = e
		l = w
		n = dH
		o = F
		p = c
		q = x
		s = D
		r = 37
		goto a
	}
	hn = pB
	goto fB
cj:
	b9 = ho
	goto ck
cl:
	if b9 != 0 {
		en = t
		cy = b9
		cz = b8
		cA = F
		goto k
	}
	pF = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = base.B2i32(pF != t)
	goto cm
cn:
	if ca != 0 {
		hI = ca
		dL = b8
		dM = F
		goto cr
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	pH = base.B2i32(at&128 == 0)
	if at&128 == 0 {
		goto fE
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hq = at & 8
	if hq == 0 {
		goto fF
	}
	hB = hp
	hC = at
	hD = hq
fG:
	hE = hC
	hF = hD
	hG = int32(uint32(hB)>>11)&62 | 1
fH:
	cb = hG
	dJ = hE
	dK = hF
	goto co
fE:
	hE = at
	hF = pH
	hG = 1
	goto fH
fF:
	*(*int32)(unsafe.Add(a, uint32(e))) = at | 8
	pI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = pI + pJ
	hr = 86400
	if 86399 < uint32(a8) {
		goto fI
	}
	hs = a8
fJ:
	if a8 < 0 {
		goto fK
	}
	dI = hs
fL:
	ht = 3600
	hu = base.I32_div_s(dI, ht)
	hv = dI - hu*ht
	hw = 60
	hx = base.I32_div_s(base.I32_extend16_s(hv), hw)
	hy = hx * hw
	hz = hp&66977792 | hu<<12 | base.I32_extend16_s(hv-hy)
	hA = hz | base.I32_extend16_s(hx)<<6
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hA
	hB = hA
	hC = hz
	hD = hy
	goto fG
fI:
	hs = a8 - hr
	goto fJ
fK:
	dI = a8 + hr
	goto fL
cp:
	m.StepsLeft = b - 1
	pL = Fn2883(m, c, t, cb)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		g = t
		h = u
		i = y
		j = cb
		k = e
		l = w
		n = dJ
		o = dK
		p = c
		q = x
		s = D
		r = 38
		goto a
	}
	hH = pL
	goto cq
cs:
	pO = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = base.B2i32(pO != t)
	goto ct
cu:
	if cc != 0 {
		h2 = cc
		dQ = dL
		dR = dM
		goto cy
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	pQ = base.B2i32(au&128 == 0)
	if au&128 == 0 {
		goto fM
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hK = au & 8
	if hK == 0 {
		goto fN
	}
	hV = hJ
	hW = au
	hX = hK
fO:
	hY = hW
	hZ = hX
	h0 = int32(uint32(hV)>>5)&126 | 1
fP:
	cd = h0
	dO = hY
	dP = hZ
	goto cv
fM:
	hY = au
	hZ = pQ
	h0 = 1
	goto fP
fN:
	*(*int32)(unsafe.Add(a, uint32(e))) = au | 8
	pR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	pS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = pR + pS
	hL = 86400
	if 86399 < uint32(a9) {
		goto fQ
	}
	hM = a9
fR:
	if a9 < 0 {
		goto fS
	}
	dN = hM
fT:
	hN = 3600
	hO = base.I32_div_s(dN, hN)
	hP = dN - hO*hN
	hQ = 60
	hR = base.I32_div_s(base.I32_extend16_s(hP), hQ)
	hS = hR * hQ
	hT = hJ&66977792 | hO<<12 | base.I32_extend16_s(hP-hS)
	hU = hT | base.I32_extend16_s(hR)<<6
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hU
	hV = hU
	hW = hT
	hX = hS
	goto fO
fQ:
	hM = a9 - hL
	goto fR
fS:
	dN = a9 + hL
	goto fT
cw:
	m.StepsLeft = b - 1
	pU = Fn2883(m, c, t, cd)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		g = t
		h = u
		i = y
		j = cd
		k = e
		l = w
		n = dO
		o = dP
		p = c
		q = x
		s = D
		r = 39
		goto a
	}
	h1 = pU
	goto cx
cz:
	pX = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = base.B2i32(pX != t)
	goto cA
cB:
	if ce != 0 {
		io = ce
		dV = dQ
		aw = dR
		goto cF
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	pZ = base.B2i32(av&128 == 0)
	if av&128 == 0 {
		goto fU
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h4 = av & 8
	if h4 == 0 {
		goto fV
	}
	ig = h3
	ih = av
	ii = h4
fW:
	ij = 1
	ik = ih
	il = ii
	im = ig<<(uint(ij)%32)&126 | ij
fX:
	cf = im
	dT = ik
	dU = il
	goto cC
fU:
	ik = av
	il = pZ
	im = 1
	goto fX
fV:
	*(*int32)(unsafe.Add(a, uint32(e))) = av | 8
	p0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = p0 + p1
	h5 = 86400
	if 86399 < uint32(ba) {
		goto fY
	}
	h6 = ba
fZ:
	if ba < 0 {
		goto f0
	}
	dS = h6
f1:
	h7 = 3600
	h8 = base.I32_div_s(dS, h7)
	h9 = dS - h8*h7
	ia = 60
	ib = base.I32_div_s(base.I32_extend16_s(h9), ia)
	ic = ib * ia
	id = h3&66977792 | h8<<12 | base.I32_extend16_s(h9-ic)
	ie = id | base.I32_extend16_s(ib)<<6
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ie
	ig = ie
	ih = id
	ii = ic
	goto fW
fY:
	h6 = ba - h5
	goto fZ
f0:
	dS = ba + h5
	goto f1
cD:
	m.StepsLeft = b - 1
	p3 = Fn2883(m, c, t, cf)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		g = t
		h = u
		i = y
		j = cf
		k = e
		l = w
		n = dT
		o = dU
		p = c
		q = x
		s = D
		r = 40
		goto a
	}
	in = p3
	goto cE
cG:
	p6 = *(*int32)(unsafe.Add(a, _consts[10]))
	cg = base.B2i32(p6 != t)
	goto cH
cI:
	if cg != 0 {
		iF = cg
		ay = dV
		az = aw
		goto c2
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dW = base.B2i32(p8&128 == 0)
	ip = 1
	goto cJ
cK:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+32))
	iq = base.B2i32(ch&1 == 0)
	if ch&1 == 0 {
		ix = iq
		bc = ch
		goto cP
	}
	dX = iq
	bb = ch
	goto cL
cM:
	ir = 0
	qb = m.G1
	if qb == 2 {
		goto f2
	}
	ci = bb
	dZ = 2000000001
	is = ir
f3:
	qj = m.G1
	if qj == 2 {
		goto f4
	}
	it = ir
f5:
	qq = m.G1
	if qq == 0 {
		goto f6
	}
	d0 = is
f7:
	qs = m.G1
	iu = 0
	if base.B2i32(qs == iu)|base.B2i32(it == iu) != 0 {
		goto f8
	}
	iv = ci
f9:
	qv = m.G1
	if qv == 0 {
		goto ga
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	qF = m.G1
	if qF == 1 {
		g = t
		h = u
		i = y
		j = dX
		k = e
		l = w
		n = bb
		o = aw
		p = c
		q = x
		s = D
		r = 41
		goto a
	}
	d2 = iw
	goto cN
f2:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 12
	qf = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(dY)))
	qh = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	ci = qg
	dZ = qh
	is = qi
	goto f3
gb:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = 0
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ci
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = d0
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 12
	iw = 0
	goto p
f4:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 4
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	it = qp
	goto f5
f6:
	qr = *(*int32)(unsafe.Add(a, _consts[11]))
	d0 = qr
	goto f7
f8:
	m.StepsLeft = b - 1
	qt = Fn4730(m, d0, ci, dZ)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		goto gb
	}
	iv = qt
	goto f9
ga:
	iw = iv
	goto p
cQ:
	qI = *(*int32)(unsafe.Add(a, _consts[12]))
	cj = qI
	goto cR
cS:
	iy = qJ
	goto cT
cU:
	d3 = cj
	d4 = aw
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(f == 42) != 0 {
		goto gd
	}
	ax = d3
ge:
	qN = m.G1
	if qN == 0 {
		goto gf
	}
	iA = d4
gg:
	ck = ax
	iB = iA
	goto cV
gd:
	m.StepsLeft = b - 1
	qL = Fn5582(m, 16819397, 3)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		g = t
		h = u
		i = y
		j = d3
		k = e
		l = w
		n = bc
		o = d4
		p = c
		q = x
		s = D
		r = 42
		goto a
	}
	ax = qL
	goto ge
gf:
	*(*int32)(unsafe.Add(a, _consts[12])) = ax
	iz = base.B2i32(ax == 0)
	if ax == 0 {
		d3 = ax
		d4 = iz
		goto gc
	}
	iA = iz
	goto gg
cW:
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = 2000000001
	cl = E - -64
	goto cX
cY:
	iC = 1
	m.StepsLeft = b - 1
	qQ = Fn6295(m, bc, ck, iC, cl)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == iC {
		g = t
		h = u
		i = y
		j = ck
		k = e
		l = w
		n = bc
		o = cl
		p = c
		q = x
		s = D
		r = 43
		goto a
	}
	iD = qQ
	goto cZ
c0:
	m.StepsLeft = b - 1
	qT = Fn2883(m, c, t, cm)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		g = t
		h = u
		i = y
		j = cm
		k = e
		l = w
		n = d5
		o = d6
		p = c
		q = x
		s = D
		r = 44
		goto a
	}
	iE = qT
	goto c1
c3:
	iG = *(*int32)(unsafe.Add(a, _consts[13]))
	qW = base.B2i32(iG != t)
	if iG != t {
		en = t
		cy = qW
		cz = ay
		cA = az
		goto k
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bd = qX & 128
	goto c4
c5:
	iH = qY
	goto c6
c7:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(f == 45) != 0 {
		goto gh
	}
	eb = bd
gi:
	rv = m.G1
	if rv == 0 {
		cx = eb
		el = ay
		em = az
		goto df
	}
	ec = eb
	goto c8
gh:
	iI = 0
	q0 = m.G1
	if q0 == 2 {
		goto gj
	}
	cn = 16909249
	d8 = 6
	iJ = iI
gk:
	q8 = m.G1
	if q8 == 2 {
		goto gl
	}
	iK = iI
gm:
	rf = m.G1
	if rf == 0 {
		goto gn
	}
	d9 = iJ
gp:
	rh = m.G1
	iL = 0
	if base.B2i32(rh == iL)|base.B2i32(iK == iL) != 0 {
		goto gq
	}
	iM = cn
gr:
	rk = m.G1
	if rk == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ru = m.G1
	if ru == 1 {
		g = t
		h = u
		i = y
		j = bd
		k = e
		l = w
		n = ay
		o = az
		p = c
		q = x
		s = D
		r = 45
		goto a
	}
	eb = iN
	goto gi
gj:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 12
	q4 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	q6 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	cn = q5
	d8 = q6
	iJ = q7
	goto gk
gt:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = cn
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = d9
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 12
	iN = 0
	goto q
gl:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	iK = re
	goto gm
gn:
	rg = *(*int32)(unsafe.Add(a, _consts[14]))
	d9 = rg
	goto gp
gq:
	m.StepsLeft = b - 1
	ri = Fn5245(m, d9, cn, d8, 2)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		goto gt
	}
	iM = ri
	goto gr
gs:
	iN = iM
	goto q
c9:
	m.StepsLeft = b - 1
	Fn324(m, e)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		g = t
		h = u
		i = y
		j = ec
		k = e
		l = w
		n = ay
		o = az
		p = c
		q = x
		s = D
		r = 46
		goto a
	}
	goto da
db:
	rz = *(*int32)(unsafe.Add(a, _consts[15]))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ed < 0 {
		goto gu
	}
	iO = 43
gv:
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = iO
	iP = ed >> 31
	iQ = iP ^ ed - iP
	iR = 3600
	iS = base.I32_div_u_s(iQ, iR)
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = iS
	iT = iS * iR
	rA = base.I32_div_u_s((iQ-iT)&65535, int32(60))
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = rA
	co = E + 48
	cp = rz
	ee = iT
	goto dc
gu:
	iO = 45
	goto gv
dd:
	cq = 0
	rC = m.G1
	if rC == 2 {
		goto gw
	}
	S = cp
	ef = 16872780
	cr = co
	eg = cq
	iU = cq
	eh = cq
gx:
	rN = m.G1
	if rN == 2 {
		goto gy
	}
	be = cq
gz:
	rU = m.G1
	if rU == 0 {
		goto gA
	}
	bf = iU
gB:
	rW = m.G1
	iV = 0
	if base.B2i32(rW == iV)|base.B2i32(be == iV) != 0 {
		goto gC
	}
	T = eg
gD:
	rZ = m.G1
	if rZ != 0 {
		goto gE
	}
	bg = base.B2i32(S == 0)
gF:
	r0 = m.G1
	if r0 == 0 {
		goto gG
	}
gH:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(be == 1) != 0 {
		goto gI
	}
	iX = S
gJ:
	iY = iX
gK:
	r5 = m.G1
	if r5 == 0 {
		goto gL
	}
	cs = iY
gM:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(be == 2) != 0 {
		goto gN
	}
gO:
	sa = m.G1
	if sa == 0 {
		goto gP
	}
	ej = cs
gQ:
	sb = m.G1
	if sb == 0 {
		goto gR
	}
	ek = ej
gS:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(be == 3) != 0 {
		goto gT
	}
gU:
	sg = m.G1
	if sg == 0 {
		goto gV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	sq = m.G1
	if sq == 1 {
		g = t
		h = u
		i = y
		j = co
		k = e
		l = w
		n = cp
		o = ee
		p = c
		q = x
		s = D
		r = 47
		goto a
	}
	i2 = i1
	goto de
gw:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 24
	rG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(rG)))
	rH = *(*int32)(unsafe.Add(a, uint32(aA)))
	rI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	rK = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	rM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	S = rH
	ef = rM
	cr = rI
	eg = rJ
	iU = rK
	eh = rL
	goto gx
d:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = cw
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ct
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = cv
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 24
	i1 = 0
	goto r
gy:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 4
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	be = rT
	goto gz
gA:
	rV = m.G0
	ei = rV - 16
	m.G0 = ei
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = cr
	bf = ei
	goto gB
gC:
	m.StepsLeft = b - 1
	rX = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		ct = S
		cu = eg
		cv = eh
		cw = 0
		goto d
	}
	T = rX
	goto gD
gE:
	bg = eh
	goto gF
gG:
	if bg != 0 {
		iY = S
		goto gK
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if 2 <= r1 {
		ej = S
		goto gQ
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	r3 = Fn1972(m, T, S)
	a = m.M
	b = m.StepsLeft
	iW = 1
	r4 = m.G1
	if r4 == iW {
		ct = S
		cu = T
		cv = bg
		cw = iW
		goto d
	}
	iX = r3
	goto gJ
gL:
	iZ = T + 12
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if r6&32 != 0 {
		goto gW
	}
	i0 = iZ
gX:
	cs = i0
	goto gM
gW:
	r7 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = r7
	goto gX
gN:
	m.StepsLeft = b - 1
	Fn5161(m, T, cs, ef, cr)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		ct = cs
		cu = T
		cv = bg
		cw = 2
		goto d
	}
	goto gO
gP:
	m.G0 = bf + 16
	i1 = T
	goto r
gR:
	sc = *(*int32)(unsafe.Add(a, uint32(ej+4)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = sc
	sd = *(*int32)(unsafe.Add(a, _consts[16]))
	ek = sd
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn2311(m, ek, 16805555, bf)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		ct = ek
		cu = T
		cv = bg
		cw = 3
		goto d
	}
	goto gU
gV:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	m.StepsLeft = b - 1
	ss = Fn2883(m, c, t, cx)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		g = t
		h = u
		i = y
		j = cx
		k = e
		l = w
		n = el
		o = em
		p = c
		q = x
		s = D
		r = 48
		goto a
	}
	i3 = ss
	goto dh
di:
	sv = *(*int32)(unsafe.Add(a, uint32(u)))
	bW = sv
	gU = cy
	w = w + 1
	gV = cz
	F = cA
	U = D
	goto bs
dj:
	sx = *(*int32)(unsafe.Add(a, _consts[17]))
	if u == 0 {
		goto s
	}
	if u&3 != 0 {
		goto s
	}
	bh = u + 4
e:
	i5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if i5 != 0 {
		goto gY
	}
gZ:
	i8 = 0
g0:
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = i8
	eo = sx
	ep = E + 32
	goto dk
s:
	switch u {
	case 0:
		bh = 18598476
		goto e
	default:
	case 2:
		goto g1
	case 6:
		goto g2
	}
	if u&1 != 0 {
		goto g3
	}
	i4 = 18599684
g4:
	bh = i4
	goto e
g2:
	bh = 18598472
	goto e
g1:
	bh = 18598468
	goto e
g3:
	i4 = 18598396
	goto g4
gY:
	bi = i5
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(bi&3 == 0)&base.B2i32(i6&8223 == 8194) != 0 {
		goto g6
	}
	if i6&31 != 28 {
		i8 = bi
		goto g0
	}
g6:
	i7 = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	if i7 != 0 {
		bi = i7
		goto g5
	}
	goto gZ
dl:
	m.StepsLeft = b - 1
	Fn2311(m, eo, 16920777, ep)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == 1 {
		g = eo
		h = ep
		i = y
		j = cC
		k = e
		l = cD
		n = cE
		o = cF
		p = c
		q = cG
		s = cJ
		r = 49
		goto a
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	m.G0 = E + 80
	m.StepsLeft = b
	return c
}
func Fn392(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, y1, y2, y3, y4, y5, U, y6, y7, y8, y9, za, zb, zc, zd, ze int32
	var zf, zg, zh, V, pK, ln, lo, aN, Q, pL, P, ab, O, N, pM, zi int32
	var zj, zk, zl, zm, zn, zo, d, zp, pN, pO, cP, zq, aO, zr, zs, zt int32
	var zu, pP, zv, zw, lp, zx, pQ, zy, lq, zz, zA, pR, fq, zB, pS, pT int32
	var lr, zC, zD, aP, pU, ls, aj, lt, zE, pV, lu, zF, zG, zH, zI, zJ int32
	var pW, zK, zL, pX, pY, zM, zN, zO, zP, zQ, zR, zS, pZ, zT, zU, zV int32
	var fr, lv, zW, p0, zX, zY, lw, zZ, z0, z1, z2, z3, z4, z5, p1, z6 int32
	var z7, z8, p2, z9, c, Aa, p3, a9, fs, Ab, p4, Ac, lx, Ad, Ae, aQ int32
	var Af, Ag, Ah, ly, Ai, lz, Aj, Ak, Al, Am, An, lA, Ao, Ap, Aq, ac int32
	var p5, p6, Ar, As, At, Au, Av, Aw, Ax, lB, Ay, Az, lC, AA, AB, AC int32
	var lD, AD, p7, ft, fu, AE, p8, AF, AG, fv, AH, fw, p9, qa, lE, qb int32
	var lF, AI, AJ, qc, qd, AK, qe, AL, qf, qg, qh, AM, AN, AO, AP, AQ int32
	var AR, lG, AS, AT, AU, AV, AW, qi, cQ, AX, AY, fx, AZ, qj, lH, lI int32
	var A0, A1, A2, ba, A3, qk, ql, fy, qm, A4, aL, A5, qn, A6, A7, t int32
	var A8, A9, W, qo, Ba, lJ, Bb, Bc, Bd, Be, Bf, lK, Bg, Bh, Bi, ak int32
	var qp, qq, Bj, Bk, Bl, Bm, Bn, Bo, Bp, lL, Bq, qr, bb, cR, Br, Bs int32
	var fz, lM, fA, qs, Bt, fB, Bu, Bv, Bw, fC, fD, fE, Bx, qt, By, Bz int32
	var qu, cS, bc, cT, BA, qv, qw, qx, BB, BC, lN, BD, qy, BE, BF, qz int32
	var qA, qB, qC, BG, BH, BI, BJ, BK, BL, lO, BM, BN, BO, qD, BP, R int32
	var BQ, qE, lP, BR, BS, BT, BU, BV, lQ, BW, BX, BY, al, qF, qG, BZ int32
	var B0, B1, B2, B3, B4, B5, lR, B6, qH, bd, cU, B7, B8, fF, lS, fG int32
	var qI, B9, fH, Ca, Cb, Cc, fI, fJ, fK, Cd, qJ, Ce, Cf, qK, cV, be int32
	var cW, Cg, qL, qM, qN, Ch, Ci, lT, Cj, qO, Ck, Cl, qP, qQ, qR, qS int32
	var Cm, Cn, Co, Cp, Cq, Cr, lU, Cs, Ct, Cu, qT, Cv, K, Cw, lV, Cx int32
	var Cy, Cz, CA, CB, lW, CC, CD, CE, am, qU, qV, CF, CG, CH, CI, CJ int32
	var CK, CL, lX, CM, qW, bf, cX, CN, CO, fL, lY, fM, qX, CP, fN, CQ int32
	var CR, CS, fO, fP, fQ, CT, qY, CU, CV, qZ, cY, bg, cZ, CW, q0, q1 int32
	var q2, CX, CY, lZ, CZ, q3, C0, C1, q4, q5, q6, q7, C2, C3, C4, C5 int32
	var C6, C7, l1, C8, C9, Da, q8, Db, u, Dc, l2, Dd, De, Df, Dg, Dh int32
	var l3, Di, Dj, Dk, an, q9, ra, Dl, Dm, Dn, Do, Dp, Dq, Dr, l4, Ds int32
	var rb, bh, c0, Dt, Du, fR, l5, fS, rc, Dv, fT, Dw, Dx, Dy, fU, fV int32
	var fW, Dz, rd, DA, DB, re, c1, bi, c2, DC, rf, rg, rh, DD, DE, l6 int32
	var DF, ri, DG, DH, rj, rk, rl, rm, DI, DJ, DK, DL, DM, DN, l7, DO int32
	var DP, DQ, rn, DR, v, DS, l8, DT, DU, DV, DW, DX, l9, DY, DZ, D0 int32
	var ao, ro, rp, D1, D2, D3, D4, D5, D6, D7, ma, D8, rq, bj, c3, D9 int32
	var Ea, fX, mb, fY, rr, Eb, fZ, Ec, Ed, Ee, f0, f1, f2, Ef, rs, Eg int32
	var Eh, rt, c4, bk, c5, Ei, ru, rv, rw, Ej, Ek, mc, El, rx, Em, En int32
	var ry, rz, rA, rB, Eo, Ep, Eq, Er, Es, Et, md, Eu, Ev, Ew, rC, Ex int32
	var w, Ey, me, Ez, EA, EB, EC, ED, mf, EE, EF, EG, ap, rD, rE, EH int32
	var EI, EJ, EK, EL, EM, EN, mg, EO, rF, bl, c6, EP, EQ, f3, mh, f4 int32
	var rG, ER, f5, ES, ET, EU, f6, f7, f8, EV, rH, EW, EX, rI, c7, bm int32
	var c8, EY, rJ, rK, rL, EZ, E0, mi, E1, rM, E2, E3, rN, rO, rP, rQ int32
	var E4, E5, E6, E7, E8, E9, mj, Fa, Fb, Fc, rR, Fd, x, Fe, mk, Ff int32
	var Fg, Fh, Fi, Fj, ml, Fk, Fl, Fm, aq, rS, rT, Fn, Fo, Fp, Fq, Fr int32
	var Fs, Ft, mm, Fu, rU, bn, c9, Fv, Fw, f9, mn, ga, rV, Fx, gb, Fy int32
	var Fz, FA, gc, gd, ge, FB, rW, FC, FD, rX, da, bo, db, FE, rY, rZ int32
	var r0, FF, FG, mo, FH, r1, FI, FJ, r2, r3, r4, r5, FK, FL, FM, FN int32
	var FO, FP, mp, FQ, FR, FS, r6, FT, y, FU, mq, FV, FW, FX, FY, FZ int32
	var mr, F0, F1, F2, ar, r7, r8, F3, F4, F5, F6, F7, F8, F9, ms, Ga int32
	var r9, bp, dc, Gb, Gc, gf, mt, gg, sa, Gd, gh, Ge, Gf, Gg, gi, gj int32
	var gk, Gh, sb, Gi, Gj, sc, dd, bq, de, Gk, sd, se, sf, Gl, Gm, mu int32
	var Gn, sg, Go, Gp, sh, si, sj, sk, Gq, Gr, Gs, Gt, Gu, Gv, mv, Gw int32
	var Gx, Gy, sl, Gz, z, GA, GB, gl, GC, sm, mw, GD, GE, GF, df, GG int32
	var gm, GH, GI, GJ, dg, GK, dh, GL, GM, GN, GO, GP, br, GQ, GR, GS int32
	var GT, GU, GV, mx, bs, gn, sn, gp, gq, GW, GX, GY, GZ, G3, G4, G5 int32
	var di, G6, G7, gr, gs, aR, G8, so, G9, Ha, sp, Hb, Hc, gt, Hd, sq int32
	var He, Hf, my, sr, Hg, Hh, ss, st, Hi, gu, gv, gw, Hj, Hk, Hl, dj int32
	var Hm, mz, Hn, Ho, gx, Hp, Hq, Hr, gy, Hs, su, gz, gA, gB, gC, gD int32
	var Ht, Hu, Hv, Hw, Hx, Hy, bt, Hz, HA, HB, sv, HC, B, HD, HE, HF int32
	var sw, HG, gE, HH, HI, gF, HJ, sx, mA, HK, HL, HM, dk, HN, gG, HO int32
	var HP, HQ, dl, HR, dm, HS, HT, HU, HV, HW, bu, HX, HY, HZ, H0, H1 int32
	var H2, mB, bv, gH, sy, gI, gJ, H3, H4, H5, H6, H7, H8, H9, dn, Ia int32
	var Ib, gK, gL, aS, Ic, sz, Id, Ie, sA, If, Ig, gM, Ih, sB, Ii, Ij int32
	var mC, sC, Ik, Il, sD, sE, Im, gN, gO, gP, In, Io, Ip, do, Iq, mD int32
	var Ir, Is, gQ, It, Iu, Iv, gR, Iw, sF, gS, gT, gU, gV, gW, Ix, Iy int32
	var Iz, IA, IB, IC, bw, ID, IE, IF, sG, IG, gX, IH, II, IJ, sH, sI int32
	var mE, IK, dp, IL, IM, gY, IN, sJ, mF, mG, IO, IP, IQ, bx, IR, sK int32
	var sL, mH, dq, IS, IT, IU, dr, IV, ds, IW, IX, IY, IZ, I0, by, I1 int32
	var I2, I3, I4, I5, I6, mI, bz, gZ, sM, g0, g1, I7, I8, I9, Ja, Jb int32
	var Jc, Jd, dt, Je, Jf, g2, g3, aT, Jg, sN, Jh, Ji, sO, Jj, Jk, g4 int32
	var Jl, sP, Jm, Jn, mJ, sQ, Jo, Jp, sR, sS, Jq, g5, g6, g7, Jr, Js int32
	var Jt, du, Ju, mK, Jv, Jw, g8, Jx, Jy, Jz, g9, JA, sT, ha, hb, hc int32
	var hd, he, JB, JC, JD, JE, JF, JG, bA, JH, JI, JJ, sU, JK, hf, JL int32
	var JM, JN, sV, sW, mL, JO, dv, JP, JQ, hg, JR, sX, mM, mN, JS, JT int32
	var JU, bB, JV, sY, sZ, mO, dw, JW, JX, JY, dx, JZ, dy, J0, J1, J2 int32
	var J3, J4, bC, J5, J6, J7, J8, J9, Ka, mP, bD, hh, s0, hi, hj, Kb int32
	var Kc, Kd, Ke, Kf, Kg, Kh, dz, Ki, Kj, hk, hl, aU, Kk, s1, Kl, Km int32
	var s2, Kn, Ko, hm, Kp, s3, Kq, Kr, mQ, s4, Ks, Kt, s5, s6, Ku, hn int32
	var ho, hp, Kv, Kw, Kx, dA, Ky, mR, Kz, KA, hq, KB, KC, KD, hr, KE int32
	var s7, hs, ht, hu, hv, hw, KF, KG, KH, KI, KJ, KK, bE, KL, KM, KN int32
	var s8, KO, hx, KP, KQ, KR, s9, ta, mS, KS, dB, KT, KU, hy, KV, tb int32
	var mT, mU, KW, KX, KY, bF, KZ, tc, td, mV, dC, K0, K1, K2, dD, K3 int32
	var dE, K4, K5, K6, K7, K8, bG, K9, La, Lb, Lc, Ld, Le, mW, bH, hz int32
	var te, hA, hB, Lf, Lg, Lh, Li, Lj, Lk, Ll, dF, Lm, Ln, hC, hD, aV int32
	var Lo, tf, Lp, Lq, tg, Lr, Ls, hE, Lt, th, Lu, Lv, mX, ti, Lw, Lx int32
	var tj, tk, Ly, hF, hG, hH, Lz, LA, LB, dG, LC, mY, LD, LE, hI, LF int32
	var LG, LH, hJ, LI, tl, hK, hL, hM, hN, hO, LJ, LK, LL, LM, LN, LO int32
	var bI, LP, LQ, LR, tm, LS, hP, LT, LU, LV, tn, to, mZ, LW, dH, LX int32
	var LY, hQ, LZ, tp, m0, m1, L0, L2, L6, bJ, L9, tq, tr, m2, dI, Ma int32
	var Mb, Mc, dJ, Md, dK, Me, Mf, Mg, Mh, Mi, bK, Mj, Mk, Ml, Mm, Mn int32
	var Mo, m3, bL, hR, ts, hS, hT, Mp, Mq, Mr, Ms, Mt, Mu, Mv, dL, Mw int32
	var Mx, hU, hV, aW, My, tt, Mz, MA, tu, MB, MC, hW, MD, tv, ME, MF int32
	var m4, tw, MG, MH, tx, ty, MI, hX, hY, hZ, MJ, MK, ML, dM, MM, m5 int32
	var MN, MO, h0, MP, MQ, MR, h1, MS, tz, h2, h3, h4, h5, h6, MT, MU int32
	var MV, MW, MX, MY, bM, MZ, M0, M1, tA, M2, h7, M3, M4, M5, tB, tC int32
	var m6, M6, dN, M7, M8, h8, M9, tD, m7, m8, Na, Nb, Nc, bN, Nd, tE int32
	var tF, m9, dO, Ne, Nf, Ng, dP, Nh, dQ, Ni, Nj, Nk, Nl, Nm, dR, Nn int32
	var No, Np, Nq, Nr, bO, tG, tH, na, h9, Ns, Nt, Nu, Nv, Nw, Nx, Ny int32
	var bP, Nz, tI, tJ, nb, dS, NA, tK, tL, NB, NC, bQ, ND, NE, ia, NF int32
	var tM, nc, nd, NG, NH, tN, NI, bR, NJ, tO, tP, bS, dT, NK, tQ, dU int32
	var tR, NL, tS, NM, NN, NO, tT, ib, NP, NQ, tU, NR, NS, ne, NT, NU int32
	var NV, tV, NW, dV, dW, dX, dY, dZ, NX, NY, NZ, N0, N1, N2, d0, N3 int32
	var N4, N5, tW, N6, ic, N7, N8, N9, tX, tY, nf, Oa, tZ, Ob, ng, id int32
	var Oc, t0, nh, ni, Od, Oe, Of, bT, Og, t1, t2, nj, d1, Oh, Oi, Oj int32
	var ie, Ok, Ol, Om, nk, On, nl, t3, nm, nn, Oo, Op, Oq, aX, Or, t4 int32
	var no, Os, X, t5, t6, bU, as, ad, q, r, s, Ot, t7, bV, ig, Ou int32
	var t8, Ov, t9, Ow, Ox, aY, Oy, Oz, OA, np, OB, nq, OC, OD, OE, OF int32
	var OG, nr, OH, OI, OJ, ae, ua, ub, OK, OL, OM, ON, OO, OP, OQ, ns int32
	var OR, OS, nt, OT, OU, OV, nu, OW, uc, ih, ii, OX, ud, OY, OZ, ij int32
	var O0, ik, ue, uf, nv, ug, nw, O1, O2, uh, ui, O3, uj, O4, uk, ul int32
	var um, O5, O6, O7, O8, O9, Pa, nx, Pb, Pc, Pd, Pe, Pf, un, d2, Pg int32
	var Ph, il, Pi, uo, ny, nz, Pj, Pk, Pl, bW, Pm, up, uq, im, ur, Pn int32
	var at, Po, us, Pp, Pq, A, Pr, Ps, au, ut, Pt, nA, Pu, Pv, Pw, Px int32
	var Py, nB, Pz, PA, PB, av, uu, uv, PC, PD, PE, PF, PG, PH, PI, nC int32
	var PJ, uw, bX, d3, PK, PL, in, nD, io, ux, PM, ip, PN, PO, PP, iq int32
	var ir, is, PQ, uy, PR, PS, uz, d4, bY, d5, PT, uA, uB, uC, PU, PV int32
	var nE, PW, uD, PX, PY, uE, uF, uG, uH, PZ, P0, P1, P2, P3, P4, nF int32
	var P5, P6, P7, uI, P8, af, P9, uJ, nG, Qa, Qb, Qc, Qd, Qe, nH, Qf int32
	var Qg, Qh, aw, uK, uL, Qi, Qj, Qk, Ql, Qm, Qn, Qo, nI, Qp, uM, bZ int32
	var d6, Qq, Qr, it, nJ, iu, uN, Qs, iv, Qt, Qu, Qv, iw, ix, iy, Qw int32
	var uO, Qx, Qy, uP, d7, b0, d8, Qz, uQ, uR, uS, QA, QB, nK, QC, uT int32
	var QD, QE, uU, uV, uW, uX, QF, QG, QH, QI, QJ, QK, nL, QL, QM, QN int32
	var uY, QO, E, QP, nM, QQ, QR, QS, QT, QU, nN, QV, QW, QX, ax, uZ int32
	var u0, QY, QZ, Q0, Q1, Q2, Q3, Q4, nO, Q5, u1, b1, d9, Q6, Q7, iz int32
	var nP, iA, u2, Q8, iB, Q9, Ra, Rb, iC, iD, iE, Rc, u3, Rd, Re, u4 int32
	var ea, b2, eb, Rf, u5, u6, u7, Rg, Rh, nQ, Ri, u8, Rj, Rk, u9, va int32
	var vb, vc, Rl, Rm, Rn, Ro, Rp, Rq, nR, Rr, Rs, Rt, vd, Ru, L, Rv int32
	var nS, Rw, Rx, Ry, Rz, RA, nT, RB, RC, RD, ay, ve, vf, RE, RF, RG int32
	var RH, RI, RJ, RK, nU, RL, vg, b3, ec, RM, RN, iF, nV, iG, vh, RO int32
	var iH, RP, RQ, RR, iI, iJ, iK, RS, vi, RT, RU, vj, ed, b4, ee, RV int32
	var vk, vl, vm, RW, RX, nW, RY, vn, RZ, R0, vo, vp, vq, vr, R1, R2 int32
	var R3, R4, R5, R6, nX, R7, R8, R9, vs, Sa, F, Sb, nY, Sc, Sd, Se int32
	var Sf, Sg, nZ, Sh, Si, Sj, az, vt, vu, Sk, Sl, Sm, Sn, So, Sp, Sq int32
	var n0, Sr, vv, b5, ef, Ss, St, iL, n1, iM, vw, Su, iN, Sv, Sw, Sx int32
	var iO, iP, iQ, Sy, vx, Sz, SA, vy, eg, b6, eh, SB, vz, vA, vB, SC int32
	var SD, n2, SE, vC, SF, SG, vD, vE, vF, vG, SH, SI, SJ, SK, SL, SM int32
	var n3, SN, SO, SP, vH, SQ, G, SR, SS, iR, ST, vI, n4, SU, SV, SW int32
	var ei, SX, iS, SY, SZ, S0, ej, S1, ek, S2, S3, S4, S5, S6, b7, S7 int32
	var S8, S9, Ta, Tb, Tc, n5, b8, iT, vJ, iU, iV, Td, Te, Tf, Tg, Th int32
	var Ti, Tj, el, Tk, Tl, iW, iX, aZ, Tm, vK, Tn, To, vL, Tp, Tq, iY int32
	var Tr, vM, Ts, Tt, n6, vN, Tu, Tv, vO, vP, Tw, iZ, i0, i1, Tx, Ty int32
	var Tz, em, TA, n7, TB, TC, i2, TD, TE, TF, i3, TG, vQ, i4, i5, i6 int32
	var i7, i8, TH, TI, TJ, TK, TL, TM, b9, TN, TO, TP, vR, TQ, en, TR int32
	var TS, TT, vS, TU, TV, i9, TW, vT, n8, n9, TX, TY, TZ, ca, T0, vU int32
	var vV, ja, jb, T1, T2, T3, eo, T4, ep, T5, T6, T7, T8, T9, cb, Ua int32
	var Ub, Uc, Ud, Ue, Uf, oa, cc, jc, vW, jd, je, Ug, Uh, Ui, Uj, Uk int32
	var Ul, Um, eq, Un, Uo, jf, jg, a0, Up, vX, Uq, Ur, vY, Us, Ut, jh int32
	var Uu, vZ, Uv, Uw, ob, v0, Ux, Uy, v1, v2, Uz, ji, jj, jk, UA, UB int32
	var UC, er, UD, oc, UE, UF, jl, UG, UH, UI, jm, UJ, v3, jn, jo, jp int32
	var jq, jr, UK, UL, UM, UN, UO, UP, cd, UQ, UR, US, v4, UT, ce, UU int32
	var UV, UW, v5, UX, js, UY, UZ, jt, U0, v6, od, oe, U1, U2, U3, cf int32
	var U4, v7, v8, ju, es, U5, U6, U7, et, U8, eu, U9, Va, Vb, Vc, Vd int32
	var cg, Ve, Vf, Vg, Vh, Vi, Vj, of, ch, jv, v9, jw, jx, Vk, Vl, Vm int32
	var Vn, Vo, Vp, Vq, ev, Vr, Vs, jy, jz, a1, Vt, wa, Vu, Vv, wb, Vw int32
	var Vx, jA, Vy, wc, Vz, VA, og, wd, VB, VC, we, wf, VD, jB, jC, jD int32
	var VE, VF, VG, ew, VH, oh, VI, VJ, jE, VK, VL, VM, jF, VN, wg, jG int32
	var jH, jI, jJ, jK, VO, VP, VQ, VR, VS, VT, ci, VU, VV, VW, wh, VX int32
	var jL, VY, VZ, V0, wi, wj, oi, S, V1, ex, V2, V3, jM, V4, wk, oj int32
	var ok, V5, V6, V7, cj, V8, wl, wm, ol, ey, V9, Wa, Wb, ez, Wc, eA int32
	var Wd, We, Wf, Wg, Wh, eB, Wi, Wj, Wk, Wl, Wm, ck, wn, wo, om, jN int32
	var Wn, Wo, Wp, Wq, Wr, Ws, Wt, cl, Wu, wp, wq, on, eC, Wv, wr, ws int32
	var Ww, Wx, cm, Wy, Wz, jO, WA, wt, oo, op, WB, WC, wu, WD, cn, WE int32
	var wv, ww, co, eD, WF, wx, eE, wy, WG, wz, WH, WI, WJ, wA, jP, WK int32
	var WL, wB, WM, WN, oq, WO, WP, WQ, wC, WR, eF, eG, eH, eI, eJ, WS int32
	var WT, WU, WV, WW, WX, eK, WY, WZ, W0, wD, W1, jQ, W2, W3, W4, wE int32
	var wF, or, W5, wG, W6, os, jR, W7, wH, ot, ou, W8, W9, Xa, cp, Xb int32
	var wI, wJ, ov, eL, Xc, Xd, Xe, jS, Xf, Xg, Xh, ow, Xi, ox, wK, oy int32
	var oz, Xj, Xk, Xl, a2, Xm, wL, oA, Xn, aM, wM, wN, cq, Z, D, Xo int32
	var wO, cr, jT, Xp, wP, Xq, wQ, Xr, Xs, a3, Xt, Xu, Xv, oB, Xw, oC int32
	var Xx, Xy, Xz, XA, XB, oD, XC, XD, XE, ag, wR, wS, XF, XG, XH, XI int32
	var XJ, XK, XL, oE, XM, XN, oF, XO, XP, XQ, oG, XR, wT, jU, jV, XS int32
	var wU, XT, XU, jW, XV, jX, wV, wW, oH, wX, oI, XW, XX, wY, wZ, XY int32
	var w0, XZ, w1, w2, w3, X0, X1, X2, X3, X4, X5, oJ, X6, X7, X8, X9 int32
	var Ya, w4, ah, Yb, Yc, jY, Yd, w5, oK, oL, Ye, Yf, Yg, cs, Yh, w6 int32
	var w7, jZ, ct, Yi, Yj, w8, Yk, Yl, C, Ym, w9, oM, Yn, oN, Yo, Yp int32
	var Yq, Yr, Ys, oO, Yt, Yu, Yv, aA, xa, xb, Yw, Yx, Yy, Yz, YA, YB int32
	var YC, oP, YD, xc, cu, eM, YE, YF, j0, oQ, j1, xd, YG, j2, YH, YI int32
	var YJ, j3, j4, j5, YK, xe, YL, YM, xf, eN, cv, eO, YN, xg, xh, xi int32
	var YO, YP, oR, YQ, xj, YR, YS, xk, xl, xm, xn, YT, YU, YV, YW, YX int32
	var YY, oS, YZ, Y0, Y1, xo, Y2, aa, Y3, xp, oT, Y4, Y5, Y6, Y7, Y8 int32
	var oU, Y9, Za, Zb, aB, xq, xr, Zc, Zd, Ze, Zf, Zg, Zh, Zi, oV, Zj int32
	var xs, cw, eP, Zk, Zl, j6, oW, j7, xt, Zm, j8, Zn, Zo, Zp, j9, ka int32
	var kb, Zq, xu, Zr, Zs, xv, eQ, cx, eR, Zt, xw, xx, xy, Zu, Zv, oX int32
	var Zw, xz, Zx, Zy, xA, xB, xC, xD, Zz, ZA, ZB, ZC, ZD, ZE, oY, ZF int32
	var ZG, ZH, xE, ZI, H, ZJ, oZ, ZK, ZL, ZM, ZN, ZO, o0, ZP, ZQ, ZR int32
	var aC, xF, xG, ZS, ZT, ZU, ZV, ZW, ZX, ZY, o1, ZZ, xH, cy, eS, Z0 int32
	var Z1, kc, o2, kd, xI, Z2, ke, Z3, Z4, Z5, kf, kg, kh, Z6, xJ, Z7 int32
	var Z8, xK, eT, cz, eU, Z9, xL, xM, xN, aaa, aab, o3, aac, xO, aad, aae int32
	var xP, xQ, xR, xS, aaf, aag, aah, aai, aaj, aak, o4, aal, aam, aan, xT, aao int32
	var I, aap, o5, aaq, aar, aas, aat, aau, o6, aav, aaw, aax, aD, xU, xV, aay int32
	var aaz, aaA, aaB, aaC, aaD, aaE, o7, aaF, xW, cA, eV, aaG, aaH, ki, o8, kj int32
	var xX, aaI, kk, aaJ, aaK, aaL, kl, km, kn, aaM, xY, aaN, aaO, xZ, eW, cB int32
	var eX, aaP, x0, x1, x2, aaQ, aaR, o9, aaS, x3, aaT, aaU, x4, x5, x6, x7 int32
	var aaV, aaW, aaX, aaY, aaZ, aa0, pa, aa1, aa2, aa3, x8, aa4, J, aa5, ko, aa6 int32
	var aa7, kp, aa8, x9, pb, aa9, aba, abb, eY, abc, kq, abd, abe, abf, eZ, abg int32
	var e0, abh, abi, abj, abk, abl, cC, abm, abn, abo, abp, abq, abr, pc, cD, kr int32
	var ya, ks, kt, abs, abt, abu, abv, abw, abx, aby, e1, abz, abA, ku, kv, a4 int32
	var abB, yb, abC, abD, yc, abE, abF, kw, abG, yd, abH, abI, pd, ye, abJ, abK int32
	var yf, yg, abL, kx, ky, kz, abM, abN, abO, e2, abP, pe, abQ, abR, kA, abS int32
	var abT, abU, kB, abV, yh, kC, kD, kE, kF, kG, abW, abX, abY, abZ, ab0, ab1 int32
	var cE, ab2, ab3, ab4, yi, ab5, kH, ab6, ab7, ab8, yj, yk, pf, ab9, e3, aca int32
	var acb, kI, acc, yl, pg, ph, acd, ace, acf, cF, acg, ym, yn, pi, e4, ach int32
	var aci, acj, e5, ack, e6, acl, acm, acn, aco, acp, cG, acq, acr, acs, act, acu int32
	var acv, pj, cH, kJ, yo, kK, kL, acw, acx, acy, acz, acA, acB, acC, e7, acD int32
	var acE, kM, kN, a5, acF, yp, acG, acH, yq, acI, acJ, kO, acK, yr, acL, acM int32
	var pk, ys, acN, acO, yt, yu, acP, kP, kQ, kR, acQ, acR, acS, e8, acT, pl int32
	var acU, acV, kS, acW, acX, acY, kT, acZ, yv, kU, kV, kW, kX, kY, ac0, ac1 int32
	var ac2, ac3, ac4, ac5, cI, ac6, ac7, ac8, yw, ac9, kZ, ada, adb, adc, yx, yy int32
	var pm, add, e9, ade, adf, k0, adg, yz, pn, po, adh, adi, adj, cJ, adk, yA int32
	var yB, pp, fa, adl, adm, adn, fb, ado, fc, adp, adq, adr, ads, adt, cK, adu int32
	var adv, adw, adx, ady, adz, pq, cL, k1, yC, k2, k3, adA, adB, adC, adD, adE int32
	var adF, adG, fd, adH, adI, k4, k5, a6, adJ, yD, adK, adL, yE, adM, adN, k6 int32
	var adO, yF, adP, adQ, pr, yG, adR, adS, yH, yI, adT, k7, k8, k9, adU, adV int32
	var adW, fe, adX, ps, adY, adZ, la, ad0, ad1, ad2, lb, ad3, yJ, lc, ld, le int32
	var lf, lg, ad4, ad5, ad6, ad7, ad8, ad9, cM, aea, aeb, aec, yK, aed, lh, aee int32
	var aef, aeg, yL, yM, pt, aeh, yN, aei, pu, li, aej, yO, pv, pw, aek, ael int32
	var aem, cN, aen, yP, yQ, px, ff, aeo, aep, aeq, lj, aer, aes, aet, py, aeu int32
	var pz, yR, pA, pB, aev, aew, aex, cO, aey, yS, yT, a7, aE, ai, aF, aG int32
	var aH, aI, aJ, aK, aez, aeA, aeB, fg, aeC, aeD, aeE, lk, aeF, aeG, aeH, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, aeI, pC, aeJ, aeK, aeL, aeM, aeN, pD int32
	var aeO, aeP, aeQ, pE, yU, yV, aeR, aeS, aeT, aeU, aeV, aeW, aeX, yW, aeY, ll int32
	var aeZ, a8, ae0, ae1, ae2, ae3, ae4, ae5, yX, ae6, ae7, pF, ae8, yY, ae9, pG int32
	var afa, lm, pH, pI, afb, yZ, y0, afc, afd, afe, aff, afg, afh, afi, pJ, afj int32
	var afk, afl, afm, afn, e, f, g, h, i, j, k, l, n, o, p, afo int32
	var afp, afq, afr, afs, aft, Y, afu, afv, afw int32
	_ = aeG
	T = 0
	y1 = m.G1
	if y1 == 2 {
		goto a3
	}
	V = l0
	pK = T
	ln = T
	lo = T
	aN = T
	Q = T
	pL = T
	P = T
	ab = T
	O = T
	N = T
	pM = T
a4:
	zi = m.G1
	if zi == 2 {
		goto a5
	}
	d = T
a6:
	zp = m.G1
	if zp == 0 {
		goto a7
	}
	ls = pK
	aj = pL
	lt = pM
a8:
	zE = m.G1
	pV = 0
	if base.B2i32(zE == pV)|base.B2i32(d == pV) != 0 {
		goto a9
	}
	c = lo
ba:
	Aa = m.G1
	if Aa == 0 {
		goto bb
	}
	a9 = ls
	fs = ln
bc:
	Ab = m.G1
	if a9 != 0 {
		goto bd
	}
	p4 = 1
be:
	if p4 != 0 {
		goto bf
	}
	qi = a9
	cQ = fs
bg:
	AX = m.G1
	if AX == 0 {
		goto bh
	}
	fx = qi
bi:
	AZ = m.G1
	if fx != 0 {
		goto bj
	}
	qj = 1
bk:
	if qj != 0 {
		goto bl
	}
	fy = fx
	qm = aN
bm:
	A4 = m.G1
	if A4 == 0 {
		goto bn
	}
	aL = qm
bo:
	A5 = m.G1
	if base.B2i32(A5 == 0)|base.B2i32(d == 5) != 0 {
		goto bp
	}
	t = fy
bq:
	A8 = m.G1
	A9 = m.G1
	if A9 != 0 {
		goto br
	}
	W = base.B2i32(t == 2)
bs:
	if W != 0 {
		goto bt
	}
	qo = 1
bu:
	if qo != 0 {
		goto bv
	}
	X = V
	t5 = t
	t6 = W
	bU = aL
	as = Q
	ad = P
	q = ab
	r = O
	s = N
bw:
	Ot = m.G1
	if Ot == 0 {
		goto bx
	}
	bV = t5
	ig = t6
by:
	Ou = m.G1
	if bV != 0 {
		goto bz
	}
	t8 = 1
bA:
	if t8 != 0 {
		goto bB
	}
	un = bV
	d2 = ig
bC:
	Pg = m.G1
	if Pg == 0 {
		goto bD
	}
	il = un
bE:
	Pi = m.G1
	if il != 0 {
		goto bF
	}
	uo = 1
bG:
	if uo != 0 {
		goto bH
	}
	im = il
	ur = bU
bI:
	Pn = m.G1
	if Pn == 0 {
		goto bJ
	}
	at = ur
bK:
	Po = m.G1
	if base.B2i32(Po == 0)|base.B2i32(d == 50) != 0 {
		goto bL
	}
	A = im
bM:
	Pr = m.G1
	Ps = m.G1
	if Ps != 0 {
		goto bN
	}
	au = base.B2i32(A == 2)
bO:
	if au != 0 {
		goto bP
	}
	ut = 1
bQ:
	if ut != 0 {
		goto bR
	}
	aM = X
	wM = A
	wN = au
	cq = at
	Z = as
	D = ad
bS:
	Xo = m.G1
	if Xo == 0 {
		goto bT
	}
	cr = wM
	jT = wN
bU:
	Xp = m.G1
	if cr != 0 {
		goto bV
	}
	wP = 1
bW:
	if wP != 0 {
		goto bX
	}
	w4 = cr
	ah = jT
bY:
	Yb = m.G1
	if Yb == 0 {
		goto bZ
	}
	jY = w4
b0:
	Yd = m.G1
	if jY != 0 {
		goto b1
	}
	w5 = 1
b2:
	if w5 != 0 {
		goto b3
	}
	jZ = jY
	ct = cq
b4:
	Yi = m.G1
	if Yi == 0 {
		goto b5
	}
b6:
	Yj = m.G1
	if base.B2i32(Yj == 0)|base.B2i32(d == 80) != 0 {
		goto b7
	}
	C = jZ
b8:
	Ym = m.G1
	if Ym == 0 {
		goto b9
	}
	oM = aM
ca:
	Yn = m.G1
	if base.B2i32(Yn == 0)|base.B2i32(d == 81) != 0 {
		goto cb
	}
	aa = oM
cc:
	Y3 = m.G1
	if base.B2i32(Y3 == 0)|base.B2i32(d == 82) != 0 {
		goto cd
	}
	H = ct
ce:
	ZJ = m.G1
	if base.B2i32(ZJ == 0)|base.B2i32(d == 83) != 0 {
		goto cf
	}
	I = Z
cg:
	aap = m.G1
	if base.B2i32(aap == 0)|base.B2i32(d == 84) != 0 {
		goto ch
	}
	J = ah
ci:
	aa5 = m.G1
	if aa5 != 0 {
		goto cj
	}
	ko = base.B2i32(aa == 2)
ck:
	aa6 = m.G1
	if aa6 == 0 {
		goto cl
	}
	kp = ko
cm:
	aa8 = m.G1
	if kp != 0 {
		goto cn
	}
	x9 = 1
co:
	if x9 != 0 {
		goto cp
	}
	kq = kp
cq:
	abd = m.G1
	if base.B2i32(abd == 0)|base.B2i32(d == 86) != 0 {
		goto cr
	}
	eZ = kq
cs:
	abg = m.G1
	if base.B2i32(abg == 0)|base.B2i32(d == 87) != 0 {
		goto ct
	}
	kH = aa
cu:
	ab6 = m.G1
	if base.B2i32(ab6 == 0)|base.B2i32(d == 88) != 0 {
		goto cv
	}
	yj = kH
cw:
	yk = yj
	pf = eZ
cx:
	ab9 = m.G1
	if ab9 != 0 {
		goto cy
	}
	e3 = base.B2i32(H == 2)
cz:
	aca = m.G1
	if aca == 0 {
		goto cA
	}
	kI = pf
cB:
	acc = m.G1
	if kI != 0 {
		goto cC
	}
	yl = 1
cD:
	if yl != 0 {
		goto cE
	}
	pi = e3
	e4 = kI
cF:
	ach = m.G1
	if base.B2i32(ach == 0)|base.B2i32(d == 90) != 0 {
		goto cG
	}
	e5 = pi
cH:
	ack = m.G1
	if base.B2i32(ack == 0)|base.B2i32(d == 91) != 0 {
		goto cI
	}
	kZ = e4
cJ:
	ada = m.G1
	if base.B2i32(ada == 0)|base.B2i32(d == 92) != 0 {
		goto cK
	}
	yx = e5
cL:
	yy = yx
	pm = kZ
cM:
	add = m.G1
	if add != 0 {
		goto cN
	}
	e9 = base.B2i32(I == 2)
cO:
	ade = m.G1
	if ade == 0 {
		goto cP
	}
	k0 = pm
cQ:
	adg = m.G1
	if k0 != 0 {
		goto cR
	}
	yz = 1
cS:
	if yz != 0 {
		goto cT
	}
	pp = e9
	fa = k0
cU:
	adl = m.G1
	if base.B2i32(adl == 0)|base.B2i32(d == 94) != 0 {
		goto cV
	}
	fb = pp
cW:
	ado = m.G1
	if base.B2i32(ado == 0)|base.B2i32(d == 95) != 0 {
		goto cX
	}
	lh = fa
cY:
	aee = m.G1
	if base.B2i32(aee == 0)|base.B2i32(d == 96) != 0 {
		goto cZ
	}
	yL = fb
c0:
	yM = yL
	pt = lh
c1:
	aeh = m.G1
	if aeh == 0 {
		goto c2
	}
	pu = yM
	li = pt
c3:
	aej = m.G1
	if li != 0 {
		goto c4
	}
	yO = 1
c5:
	if yO != 0 {
		goto c6
	}
	px = pu
	ff = li
c7:
	aeo = m.G1
	if base.B2i32(aeo == 0)|base.B2i32(d == 98) != 0 {
		goto c8
	}
	lj = px
c9:
	aer = m.G1
	if base.B2i32(aer == 0)|base.B2i32(d == 99) != 0 {
		goto da
	}
	py = lj
db:
	aeu = m.G1
	if aeu == 0 {
		goto dc
	}
	yR = ff
dd:
	pA = py
	pB = yR
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aev = m.G1
	if base.B2i32(aev == 0)|base.B2i32(d == 100) != 0 {
		goto df
	}
	cO = pB
dg:
	aey = m.G1
	if aey == 0 {
		goto dh
	}
	yT = pA
di:
	a7 = yT
	aE = cO
	ai = J
	aF = H
	aG = I
	aH = D
	aI = q
	aJ = r
	aK = s
e:
	aez = m.G1
	if base.B2i32(aez == 0)|base.B2i32(d == 101) != 0 {
		goto dj
	}
	fg = a7
dk:
	aeC = m.G1
	if base.B2i32(aeC == 0)|base.B2i32(d == 102) != 0 {
		goto dl
	}
	lk = aE
dm:
	aeF = m.G1
	if base.B2i32(aeF == 0)|base.B2i32(d == 103) != 0 {
		goto dn
	}
do:
	fh = fg
	fi = lk
	fj = ai
	fk = aF
	fl = aG
	fm = aH
	fn = aI
	fo = aJ
	fp = aK
h:
	aeI = m.G1
	if base.B2i32(aeI == 0)|base.B2i32(d == 104) != 0 {
		goto dp
	}
dq:
	afn = m.G1
	if afn == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 48
	y5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(U)))
	y7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	y8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	za = *(*int32)(unsafe.Add(a, uint32(U)+20))
	zb = *(*int32)(unsafe.Add(a, uint32(U)+24))
	zc = *(*int32)(unsafe.Add(a, uint32(U)+28))
	zd = *(*int32)(unsafe.Add(a, uint32(U)+32))
	ze = *(*int32)(unsafe.Add(a, uint32(U)+36))
	zf = *(*int32)(unsafe.Add(a, uint32(U)+40))
	zg = *(*int32)(unsafe.Add(a, uint32(U)+44))
	zh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = y6
	pK = zh
	ln = y7
	lo = y8
	aN = y9
	Q = za
	pL = zb
	P = zc
	ab = zd
	O = ze
	N = zf
	pM = zg
	goto a4
a:
	afo = m.G2
	afp = *(*int32)(unsafe.Add(a, uint32(afo)))
	*(*int32)(unsafe.Add(a, uint32(afp))) = p
	afq = m.G2
	afr = m.G2
	afs = *(*int32)(unsafe.Add(a, uint32(afr)))
	*(*int32)(unsafe.Add(a, uint32(afq))) = afs + 4
	aft = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aft)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = e
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = lt
	afu = m.G2
	afv = m.G2
	afw = *(*int32)(unsafe.Add(a, uint32(afv)))
	*(*int32)(unsafe.Add(a, uint32(afu))) = afw + 48
	m.StepsLeft = b
	return 0
a5:
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl - 4
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	d = zo
	goto a6
a7:
	pN = m.G0
	pO = pN - 48
	m.G0 = pO
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	zq = *(*int32)(unsafe.Add(a, uint32(cP+8)))
	aO = zq
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if zr != 0 {
		goto dt
	}
du:
	zt = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	if zu&2147418113 == 1717960705 {
		goto dv
	}
	pP = aO + 28
	zv = *(*int32)(unsafe.Add(a, uint32(cP)))
	zw = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	if uint32(pP) < uint32(zv+zw<<2) {
		aO = pP
		goto ds
	}
O:
	pS = cP + 52
dw:
	pT = 2
	lr = *(*int32)(unsafe.Add(a, uint32(pS)))
	if lr == 0 {
		aP = pT
		goto P
	}
	zC = *(*int32)(unsafe.Add(a, uint32(lr)))
	if zC&61440 != 8192 {
		aP = pT
		goto P
	}
	zD = *(*int32)(unsafe.Add(a, uint32(lr+12)))
	aP = zD
P:
	if aP == 0 {
		goto L
	}
	if aP&3 != 0 {
		goto L
	}
	pU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if pU&31 == 27 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = pU | 16384
L:
	ls = pN
	aj = pO
	lt = aP
	goto a8
M:
	zB = *(*int32)(unsafe.Add(a, uint32(cP+48)))
	if zB == fq {
		goto O
	}
	pS = fq - 8
	goto dw
dv:
	zA = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	pR = *(*int32)(unsafe.Add(a, uint32(zA+4)))
	if pR == 0 {
		goto O
	}
	fq = pR
	goto M
dx:
	lp = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	if zx&2 != 0 {
		fq = lp
		goto M
	}
	pQ = lp
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = *(*int32)(unsafe.Add(a, uint32(pQ-4)))
	lq = zy & -4
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	if zz&2 == 0 {
		pQ = lq
		goto dy
	}
	fq = lq
	goto M
dt:
	zs = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if zs != 0 {
		goto dx
	}
	goto du
a9:
	lu = 0
	zF = m.G1
	if zF == 2 {
		goto dz
	}
	pX = lu
	pY = lu
dA:
	zM = m.G1
	if zM == 2 {
		goto dB
	}
	pZ = lu
dC:
	zT = m.G1
	if zT == 0 {
		goto dD
	}
	fr = pX
	lv = pY
dE:
	zW = m.G1
	p0 = 0
	if base.B2i32(zW == p0)|base.B2i32(pZ == p0) != 0 {
		goto dF
	}
	lw = fr
dG:
	zZ = m.G1
	if zZ == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	z9 = m.G1
	if z9 == 1 {
		e = V
		f = ls
		g = ln
		h = lo
		i = aN
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = 0
		goto a
	}
	c = p2
	goto ba
dz:
	zG = m.G2
	zH = m.G2
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	*(*int32)(unsafe.Add(a, uint32(zG))) = zI - 8
	zJ = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(zJ)))
	zK = *(*int32)(unsafe.Add(a, uint32(pW)))
	zL = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	pX = zK
	pY = zL
	goto dA
dI:
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = 0
	z2 = m.G2
	z3 = m.G2
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(z2))) = z4 + 4
	z5 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = fr
	*(*int32)(unsafe.Add(a, uint32(p1)+4)) = lv
	z6 = m.G2
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = z8 + 8
	p2 = 0
	goto Q
dB:
	zN = m.G2
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zN))) = zP - 4
	zQ = m.G2
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	pZ = zS
	goto dC
dD:
	zU = *(*int32)(unsafe.Add(a, _consts[0]))
	zV = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = zV
	lv = zU
	goto dE
dF:
	m.StepsLeft = b - 1
	zX = Fn2662(m, fr, lv, 8, 48)
	a = m.M
	b = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		goto dI
	}
	lw = zX
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(lw+8))) = 2
	p2 = lw
	goto Q
bb:
	p3 = *(*int32)(unsafe.Add(a, _consts[18]))
	a9 = base.B2i32(p3 != 2)
	fs = p3
	goto bc
bd:
	p4 = Ab
	goto be
bf:
	Ac = m.G1
	if base.B2i32(Ac == 0)|base.B2i32(d == 1) != 0 {
		goto dJ
	}
	aQ = fs
dK:
	Af = m.G1
	if base.B2i32(Af == 0)|base.B2i32(d == 2) != 0 {
		goto dL
	}
	ly = a9
dM:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(d == 3) != 0 {
		goto dN
	}
dO:
	AW = m.G1
	if AW == 0 {
		goto dP
	}
dQ:
	qi = ly
	cQ = aQ
	goto bg
dJ:
	lx = 1
	m.StepsLeft = b - 1
	Ad = Fn4824(m, 17137872, 107, lx)
	a = m.M
	b = m.StepsLeft
	Ae = m.G1
	if Ae == lx {
		e = V
		f = a9
		g = fs
		h = c
		i = aN
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = lx
		goto a
	}
	aQ = Ad
	goto dK
dL:
	m.StepsLeft = b - 1
	Ag = Fn4038(m, aQ)
	a = m.M
	b = m.StepsLeft
	Ah = m.G1
	if Ah == 1 {
		e = V
		f = a9
		g = aQ
		h = c
		i = aN
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = 2
		goto a
	}
	ly = Ag
	goto dM
dN:
	lz = 0
	Aj = m.G1
	if Aj == 2 {
		goto dR
	}
	ac = aQ
	p5 = lz
	p6 = lz
dS:
	Ar = m.G1
	if Ar == 2 {
		goto dT
	}
	lB = lz
dU:
	Ay = m.G1
	if Ay == 0 {
		goto dV
	}
	ft = p5
	fu = p6
dW:
	AE = m.G1
	p8 = 0
	if base.B2i32(AE == p8)|base.B2i32(lB == p8) != 0 {
		goto dX
	}
	fv = ft
dY:
	AH = m.G1
	if AH == 0 {
		goto dZ
	}
	qc = fv
	qd = fu
d0:
	AK = m.G1
	if base.B2i32(AK == 0)|base.B2i32(lB == 1) != 0 {
		goto d1
	}
b:
	AV = m.G1
	if AV == 1 {
		e = V
		f = ly
		g = aQ
		h = c
		i = aN
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = 3
		goto a
	}
	goto dO
dR:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 12
	An = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(An)))
	Ao = *(*int32)(unsafe.Add(a, uint32(lA)))
	Ap = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	Aq = *(*int32)(unsafe.Add(a, uint32(lA)+4))
	ac = Ao
	p5 = Aq
	p6 = Ap
	goto dS
R:
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = qh
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ + 4
	AR = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = ac
	*(*int32)(unsafe.Add(a, uint32(lG)+4)) = qf
	*(*int32)(unsafe.Add(a, uint32(lG)+8)) = qg
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU + 12
	goto b
dT:
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au - 4
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	lB = Ax
	goto dU
dV:
	Az = *(*int32)(unsafe.Add(a, _consts[19]))
	lC = *(*int32)(unsafe.Add(a, uint32(Az+552)))
	AA = *(*int32)(unsafe.Add(a, uint32(lC+444)))
	if uint32(ac) < uint32(AA) {
		goto b
	}
	AB = base.I32_rem_u_s(ac, int32(20))
	if AB != 0 {
		goto b
	}
	AC = *(*int32)(unsafe.Add(a, uint32(lC+448)))
	if uint32(AC) < uint32(ac) {
		goto b
	}
	lD = *(*int32)(unsafe.Add(a, uint32(lC+432)))
	if lD != 0 {
		goto d2
	}
	p7 = 0
d3:
	ft = p7
	fu = lD + 8
	goto dW
d2:
	AD = *(*int32)(unsafe.Add(a, uint32(lD)))
	p7 = AD
	goto d3
dX:
	m.StepsLeft = b - 1
	AF = Fn7274(m, ac, fu, ft, 4, 1822)
	a = m.M
	b = m.StepsLeft
	AG = m.G1
	if AG == 1 {
		qf = ft
		qg = fu
		qh = 0
		goto R
	}
	fv = AF
	goto dY
dZ:
	if fv == 0 {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw == 0 {
		goto b
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(fw+2))))
	if p9 == 0 {
		goto b
	}
	qa = *(*int32)(unsafe.Add(a, uint32(fw+28)))
	if uint32(ac) < uint32(qa) {
		goto b
	}
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	if uint32(qa+lE*p9) <= uint32(ac) {
		goto b
	}
	qb = 65532
	lF = ac & qb
	AI = base.I32_rem_u_s(lF, int32(20))
	AJ = base.I32_rem_u_s((lF-AI)&qb, lE)
	if AJ != 0 {
		goto b
	}
	qc = lE
	qd = lF
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn6386(m, ac)
	a = m.M
	b = m.StepsLeft
	qe = 1
	AL = m.G1
	if AL == qe {
		qf = qc
		qg = qd
		qh = qe
		goto R
	}
	goto b
dP:
	*(*int32)(unsafe.Add(a, _consts[18])) = aQ
	goto dQ
bh:
	AY = *(*int32)(unsafe.Add(a, _consts[20]))
	fx = AY
	goto bi
bj:
	qj = AZ
	goto bk
bl:
	lH = fx
	lI = aN
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(d == 4) != 0 {
		goto d5
	}
	ba = lH
d6:
	A3 = m.G1
	if A3 == 0 {
		goto d7
	}
	ql = lI
d8:
	fy = ba
	qm = ql
	goto bm
d5:
	m.StepsLeft = b - 1
	A1 = Fn5582(m, 16836815, 5)
	a = m.M
	b = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
		e = V
		f = lH
		g = cQ
		h = c
		i = lI
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = 4
		goto a
	}
	ba = A1
	goto d6
d7:
	*(*int32)(unsafe.Add(a, _consts[20])) = ba
	qk = base.B2i32(ba == 0)
	if ba == 0 {
		lH = ba
		lI = qk
		goto d4
	}
	ql = qk
	goto d8
bn:
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = V
	aL = aj + 32
	goto bo
bp:
	qn = 1
	m.StepsLeft = b - 1
	A6 = Fn6295(m, cQ, fy, qn, aL)
	a = m.M
	b = m.StepsLeft
	A7 = m.G1
	if A7 == qn {
		e = V
		f = fy
		g = cQ
		h = c
		i = aL
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = 5
		goto a
	}
	t = A6
	goto bq
br:
	W = cQ
	goto bs
bt:
	qo = A8
	goto bu
bv:
	Ba = m.G1
	if base.B2i32(Ba == 0)|base.B2i32(d == 6) != 0 {
		goto d9
	}
	R = ab
ea:
	BQ = m.G1
	if base.B2i32(BQ == 0)|base.B2i32(d == 7) != 0 {
		goto eb
	}
	K = V
ec:
	Cw = m.G1
	if base.B2i32(Cw == 0)|base.B2i32(d == 8) != 0 {
		goto ed
	}
	u = aL
ee:
	Dc = m.G1
	if base.B2i32(Dc == 0)|base.B2i32(d == 9) != 0 {
		goto ef
	}
	v = Q
eg:
	DS = m.G1
	if base.B2i32(DS == 0)|base.B2i32(d == 10) != 0 {
		goto eh
	}
	w = P
ei:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(d == 11) != 0 {
		goto ej
	}
	x = O
ek:
	Fe = m.G1
	if base.B2i32(Fe == 0)|base.B2i32(d == 12) != 0 {
		goto el
	}
	y = N
em:
	FU = m.G1
	if base.B2i32(FU == 0)|base.B2i32(d == 13) != 0 {
		goto en
	}
	z = W
eo:
	GA = m.G1
	if GA == 0 {
		goto ep
	}
	gl = t
eq:
	GC = m.G1
	if gl != 0 {
		goto er
	}
	sm = 1
es:
	if sm != 0 {
		goto et
	}
	gm = gl
eu:
	GH = m.G1
	if base.B2i32(GH == 0)|base.B2i32(d == 15) != 0 {
		goto ev
	}
	dg = gm
ew:
	GK = m.G1
	if base.B2i32(GK == 0)|base.B2i32(d == 16) != 0 {
		goto ex
	}
	B = R
ey:
	HD = m.G1
	if base.B2i32(HD == 0)|base.B2i32(d == 17) != 0 {
		goto ez
	}
	sw = dg
eA:
	HG = m.G1
	if HG != 0 {
		goto eB
	}
	gE = base.B2i32(K == 2)
eC:
	HH = m.G1
	if HH == 0 {
		goto eD
	}
	gF = gE
eE:
	HJ = m.G1
	if gF != 0 {
		goto eF
	}
	sx = 1
eG:
	if sx != 0 {
		goto eH
	}
	gG = gF
eI:
	HO = m.G1
	if base.B2i32(HO == 0)|base.B2i32(d == 19) != 0 {
		goto eJ
	}
	dl = gG
eK:
	HR = m.G1
	if base.B2i32(HR == 0)|base.B2i32(d == 20) != 0 {
		goto eL
	}
	gX = K
eM:
	IH = m.G1
	if base.B2i32(IH == 0)|base.B2i32(d == 21) != 0 {
		goto eN
	}
	sH = gX
eO:
	sI = sH
	mE = dl
eP:
	IK = m.G1
	if IK != 0 {
		goto eQ
	}
	dp = base.B2i32(u == 2)
eR:
	IL = m.G1
	if IL == 0 {
		goto eS
	}
	gY = mE
eT:
	IN = m.G1
	if gY != 0 {
		goto eU
	}
	sJ = 1
eV:
	if sJ != 0 {
		goto eW
	}
	mH = dp
	dq = gY
eX:
	IS = m.G1
	if base.B2i32(IS == 0)|base.B2i32(d == 23) != 0 {
		goto eY
	}
	dr = mH
eZ:
	IV = m.G1
	if base.B2i32(IV == 0)|base.B2i32(d == 24) != 0 {
		goto e0
	}
	hf = dq
e1:
	JL = m.G1
	if base.B2i32(JL == 0)|base.B2i32(d == 25) != 0 {
		goto e2
	}
	sV = dr
e3:
	sW = sV
	mL = hf
e4:
	JO = m.G1
	if JO != 0 {
		goto e5
	}
	dv = base.B2i32(v == 2)
e6:
	JP = m.G1
	if JP == 0 {
		goto e7
	}
	hg = mL
e8:
	JR = m.G1
	if hg != 0 {
		goto e9
	}
	sX = 1
fa:
	if sX != 0 {
		goto fb
	}
	mO = dv
	dw = hg
fc:
	JW = m.G1
	if base.B2i32(JW == 0)|base.B2i32(d == 27) != 0 {
		goto fd
	}
	dx = mO
fe:
	JZ = m.G1
	if base.B2i32(JZ == 0)|base.B2i32(d == 28) != 0 {
		goto ff
	}
	hx = dw
fg:
	KP = m.G1
	if base.B2i32(KP == 0)|base.B2i32(d == 29) != 0 {
		goto fh
	}
	s9 = dx
fi:
	ta = s9
	mS = hx
fj:
	KS = m.G1
	if KS != 0 {
		goto fk
	}
	dB = base.B2i32(w == 2)
fl:
	KT = m.G1
	if KT == 0 {
		goto fm
	}
	hy = mS
fn:
	KV = m.G1
	if hy != 0 {
		goto fo
	}
	tb = 1
fp:
	if tb != 0 {
		goto fq
	}
	mV = dB
	dC = hy
fr:
	K0 = m.G1
	if base.B2i32(K0 == 0)|base.B2i32(d == 31) != 0 {
		goto fs
	}
	dD = mV
ft:
	K3 = m.G1
	if base.B2i32(K3 == 0)|base.B2i32(d == 32) != 0 {
		goto fu
	}
	hP = dC
fv:
	LT = m.G1
	if base.B2i32(LT == 0)|base.B2i32(d == 33) != 0 {
		goto fw
	}
	tn = dD
fx:
	to = tn
	mZ = hP
fy:
	LW = m.G1
	if LW != 0 {
		goto fz
	}
	dH = base.B2i32(x == 2)
fA:
	LX = m.G1
	if LX == 0 {
		goto fB
	}
	hQ = mZ
fC:
	LZ = m.G1
	if hQ != 0 {
		goto fD
	}
	tp = 1
fE:
	if tp != 0 {
		goto fF
	}
	m2 = dH
	dI = hQ
fG:
	Ma = m.G1
	if base.B2i32(Ma == 0)|base.B2i32(d == 35) != 0 {
		goto fH
	}
	dJ = m2
fI:
	Md = m.G1
	if base.B2i32(Md == 0)|base.B2i32(d == 36) != 0 {
		goto fJ
	}
	h7 = dI
fK:
	M3 = m.G1
	if base.B2i32(M3 == 0)|base.B2i32(d == 37) != 0 {
		goto fL
	}
	tB = dJ
fM:
	tC = tB
	m6 = h7
fN:
	M6 = m.G1
	if M6 != 0 {
		goto fO
	}
	dN = base.B2i32(y == 2)
fP:
	M7 = m.G1
	if M7 == 0 {
		goto fQ
	}
	h8 = m6
fR:
	M9 = m.G1
	if h8 != 0 {
		goto fS
	}
	tD = 1
fT:
	if tD != 0 {
		goto fU
	}
	m9 = dN
	dO = h8
fV:
	Ne = m.G1
	if base.B2i32(Ne == 0)|base.B2i32(d == 39) != 0 {
		goto fW
	}
	dP = m9
fX:
	Nh = m.G1
	if base.B2i32(Nh == 0)|base.B2i32(d == 40) != 0 {
		goto fY
	}
	ic = dO
fZ:
	N7 = m.G1
	if base.B2i32(N7 == 0)|base.B2i32(d == 41) != 0 {
		goto f0
	}
	tX = dP
f1:
	tY = tX
	nf = ic
f2:
	Oa = m.G1
	if Oa == 0 {
		goto f3
	}
	ng = tY
	id = nf
f4:
	Oc = m.G1
	if id != 0 {
		goto f5
	}
	t0 = 1
f6:
	if t0 != 0 {
		goto f7
	}
	nj = ng
	d1 = id
f8:
	Oh = m.G1
	if base.B2i32(Oh == 0)|base.B2i32(d == 43) != 0 {
		goto f9
	}
	ie = nj
ga:
	Ok = m.G1
	if base.B2i32(Ok == 0)|base.B2i32(d == 44) != 0 {
		goto gb
	}
	nk = ie
gc:
	On = m.G1
	if On == 0 {
		goto gd
	}
	t3 = d1
ge:
	nm = nk
	nn = t3
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Oo = m.G1
	if base.B2i32(Oo == 0)|base.B2i32(d == 45) != 0 {
		goto gg
	}
	aX = nn
gh:
	Or = m.G1
	if Or == 0 {
		goto gi
	}
	no = nm
gj:
	Os = m.G1
	if Os == 0 {
		a7 = no
		aE = aX
		ai = z
		aF = u
		aG = v
		aH = w
		aI = B
		aJ = x
		aK = y
		goto e
	}
	X = no
	t5 = aX
	t6 = z
	bU = u
	as = v
	ad = w
	q = B
	r = x
	s = y
	goto bw
d9:
	lJ = 0
	Bb = m.G1
	if Bb == 2 {
		goto gk
	}
	ak = 1
	qp = lJ
	qq = lJ
gl:
	Bj = m.G1
	if Bj == 2 {
		goto gm
	}
	lL = lJ
gn:
	Bq = m.G1
	if Bq == 0 {
		goto gp
	}
	bb = qp
	cR = qq
gq:
	Br = m.G1
	if Br == 0 {
		goto gr
	}
	fC = ak
	fD = bb
	fE = cR
gs:
	Bx = m.G1
	qt = 0
	if base.B2i32(Bx == qt)|base.B2i32(lL == qt) != 0 {
		goto gt
	}
	qu = fD
gu:
	cS = fC
	bc = qu
	cT = fE
i:
	BA = m.G1
	if BA == 0 {
		goto gv
	}
	qv = cS
	qw = bc
	qx = cT
gw:
	BB = m.G1
	if BB == 0 {
		goto gx
	}
	lN = qv
gy:
	BD = m.G1
	if base.B2i32(BD == 0)|base.B2i32(lL == 1) != 0 {
		goto gz
	}
gA:
	BF = m.G1
	if BF == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	BP = m.G1
	if BP == 1 {
		e = V
		f = t
		g = W
		h = c
		i = aL
		j = Q
		k = P
		l = ab
		n = O
		o = N
		p = 6
		goto a
	}
	R = qD
	goto ea
gk:
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be - 12
	Bf = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bg = *(*int32)(unsafe.Add(a, uint32(lK)))
	Bh = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	Bi = *(*int32)(unsafe.Add(a, uint32(lK)+8))
	ak = Bg
	qp = Bi
	qq = Bh
	goto gl
T:
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = qC
	BI = m.G2
	BJ = m.G2
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = BK + 4
	BL = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = qz
	*(*int32)(unsafe.Add(a, uint32(lO)+4)) = qB
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = qA
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO + 12
	qD = 0
	goto S
gm:
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm - 4
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	lL = Bp
	goto gn
gp:
	qr = 2
	bb = qr
	cR = base.B2i32(t == qr)
	goto gq
gr:
	if cR != 0 {
		cS = ak
		bc = bb
		cT = cR
		goto i
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if Bs == 0 {
		qv = ak
		qw = bb
		qx = cR
		goto gw
	}
	fz = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if fz <= ak {
		cS = ak
		bc = bb
		cT = fz
		goto i
	}
	if ak < 0 {
		goto gC
	}
	fA = ak
gD:
	qs = 2
	Bt = *(*int32)(unsafe.Add(a, uint32(t+24)))
	fB = *(*int32)(unsafe.Add(a, uint32(Bt+fA<<(uint(qs)%32))))
	if fB == -1 {
		cS = fA
		bc = qs
		cT = fB
		goto i
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Bv = *(*int32)(unsafe.Add(a, uint32(t+28)))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv+fA<<2)))
	fC = Bw - fB
	fD = Bu
	fE = fB
	goto gs
gC:
	lM = ak + fz
	if lM <= 0 {
		cS = lM
		bc = bb
		cT = fz
		goto i
	}
	fA = lM
	goto gD
gt:
	m.StepsLeft = b - 1
	By = Fn5304(m, fD, fE, fC)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		qz = fC
		qA = fD
		qB = fE
		qC = 0
		goto T
	}
	qu = By
	goto gu
gv:
	qD = bc
	goto S
gx:
	BC = *(*int32)(unsafe.Add(a, _consts[17]))
	lN = BC
	goto gy
gz:
	m.StepsLeft = b - 1
	Fn2311(m, lN, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	qy = 1
	BE = m.G1
	if BE == qy {
		qz = lN
		qA = qw
		qB = qx
		qC = qy
		goto T
	}
	goto gA
gB:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	qE = 2
	lP = 0
	BR = m.G1
	if BR == qE {
		goto gE
	}
	al = qE
	qF = lP
	qG = lP
gF:
	BZ = m.G1
	if BZ == 2 {
		goto gG
	}
	lR = lP
gH:
	B6 = m.G1
	if B6 == 0 {
		goto gI
	}
	bd = qF
	cU = qG
gJ:
	B7 = m.G1
	if B7 == 0 {
		goto gK
	}
	fI = al
	fJ = bd
	fK = cU
gL:
	Cd = m.G1
	qJ = 0
	if base.B2i32(Cd == qJ)|base.B2i32(lR == qJ) != 0 {
		goto gM
	}
	qK = fJ
gN:
	cV = fI
	be = qK
	cW = fK
j:
	Cg = m.G1
	if Cg == 0 {
		goto gO
	}
	qL = cV
	qM = be
	qN = cW
gP:
	Ch = m.G1
	if Ch == 0 {
		goto gQ
	}
	lT = qL
gR:
	Cj = m.G1
	if base.B2i32(Cj == 0)|base.B2i32(lR == 1) != 0 {
		goto gS
	}
gT:
	Cl = m.G1
	if Cl == 0 {
		goto gU
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Cv = m.G1
	if Cv == 1 {
		e = V
		f = t
		g = W
		h = c
		i = aL
		j = Q
		k = P
		l = R
		n = O
		o = N
		p = 7
		goto a
	}
	K = qT
	goto ec
gE:
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU - 12
	BV = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(BV)))
	BW = *(*int32)(unsafe.Add(a, uint32(lQ)))
	BX = *(*int32)(unsafe.Add(a, uint32(lQ)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	al = BW
	qF = BY
	qG = BX
	goto gF
V:
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = qS
	Co = m.G2
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	*(*int32)(unsafe.Add(a, uint32(Co))) = Cq + 4
	Cr = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(Cr)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = qP
	*(*int32)(unsafe.Add(a, uint32(lU)+4)) = qR
	*(*int32)(unsafe.Add(a, uint32(lU)+8)) = qQ
	Cs = m.G2
	Ct = m.G2
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = Cu + 12
	qT = 0
	goto U
gG:
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 - 4
	B3 = m.G2
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	lR = B5
	goto gH
gI:
	qH = 2
	bd = qH
	cU = base.B2i32(t == qH)
	goto gJ
gK:
	if cU != 0 {
		cV = al
		be = bd
		cW = cU
		goto j
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if B8 == 0 {
		qL = al
		qM = bd
		qN = cU
		goto gP
	}
	fF = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if fF <= al {
		cV = al
		be = bd
		cW = fF
		goto j
	}
	if al < 0 {
		goto gV
	}
	fG = al
gW:
	qI = 2
	B9 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	fH = *(*int32)(unsafe.Add(a, uint32(B9+fG<<(uint(qI)%32))))
	if fH == -1 {
		cV = fG
		be = qI
		cW = fH
		goto j
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Cb = *(*int32)(unsafe.Add(a, uint32(t+28)))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb+fG<<2)))
	fI = Cc - fH
	fJ = Ca
	fK = fH
	goto gL
gV:
	lS = al + fF
	if lS <= 0 {
		cV = lS
		be = bd
		cW = fF
		goto j
	}
	fG = lS
	goto gW
gM:
	m.StepsLeft = b - 1
	Ce = Fn5304(m, fJ, fK, fI)
	a = m.M
	b = m.StepsLeft
	Cf = m.G1
	if Cf == 1 {
		qP = fI
		qQ = fJ
		qR = fK
		qS = 0
		goto V
	}
	qK = Ce
	goto gN
gO:
	qT = be
	goto U
gQ:
	Ci = *(*int32)(unsafe.Add(a, _consts[17]))
	lT = Ci
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn2311(m, lT, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	qO = 1
	Ck = m.G1
	if Ck == qO {
		qP = lT
		qQ = qM
		qR = qN
		qS = qO
		goto V
	}
	goto gT
gU:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	lV = 0
	Cx = m.G1
	if Cx == 2 {
		goto gX
	}
	am = 3
	qU = lV
	qV = lV
gY:
	CF = m.G1
	if CF == 2 {
		goto gZ
	}
	lX = lV
g0:
	CM = m.G1
	if CM == 0 {
		goto g1
	}
	bf = qU
	cX = qV
g2:
	CN = m.G1
	if CN == 0 {
		goto g3
	}
	fO = am
	fP = bf
	fQ = cX
g4:
	CT = m.G1
	qY = 0
	if base.B2i32(CT == qY)|base.B2i32(lX == qY) != 0 {
		goto g5
	}
	qZ = fP
g6:
	cY = fO
	bg = qZ
	cZ = fQ
k:
	CW = m.G1
	if CW == 0 {
		goto g7
	}
	q0 = cY
	q1 = bg
	q2 = cZ
g8:
	CX = m.G1
	if CX == 0 {
		goto g9
	}
	lZ = q0
ha:
	CZ = m.G1
	if base.B2i32(CZ == 0)|base.B2i32(lX == 1) != 0 {
		goto hb
	}
hc:
	C1 = m.G1
	if C1 == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Db = m.G1
	if Db == 1 {
		e = K
		f = t
		g = W
		h = c
		i = aL
		j = Q
		k = P
		l = R
		n = O
		o = N
		p = 8
		goto a
	}
	u = q8
	goto ee
gX:
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA - 12
	CB = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(CB)))
	CC = *(*int32)(unsafe.Add(a, uint32(lW)))
	CD = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	CE = *(*int32)(unsafe.Add(a, uint32(lW)+8))
	am = CC
	qU = CE
	qV = CD
	goto gY
X:
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C3))) = q7
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 + 4
	C7 = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q6
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q5
	C8 = m.G2
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = Da + 12
	q8 = 0
	goto W
gZ:
	CG = m.G2
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CG))) = CI - 4
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	lX = CL
	goto g0
g1:
	qW = 2
	bf = qW
	cX = base.B2i32(t == qW)
	goto g2
g3:
	if cX != 0 {
		cY = am
		bg = bf
		cZ = cX
		goto k
	}
	CO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if CO == 0 {
		q0 = am
		q1 = bf
		q2 = cX
		goto g8
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if fL <= am {
		cY = am
		bg = bf
		cZ = fL
		goto k
	}
	if am < 0 {
		goto he
	}
	fM = am
hf:
	qX = 2
	CP = *(*int32)(unsafe.Add(a, uint32(t+24)))
	fN = *(*int32)(unsafe.Add(a, uint32(CP+fM<<(uint(qX)%32))))
	if fN == -1 {
		cY = fM
		bg = qX
		cZ = fN
		goto k
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(t+8)))
	CR = *(*int32)(unsafe.Add(a, uint32(t+28)))
	CS = *(*int32)(unsafe.Add(a, uint32(CR+fM<<2)))
	fO = CS - fN
	fP = CQ
	fQ = fN
	goto g4
he:
	lY = am + fL
	if lY <= 0 {
		cY = lY
		bg = bf
		cZ = fL
		goto k
	}
	fM = lY
	goto hf
g5:
	m.StepsLeft = b - 1
	CU = Fn5304(m, fP, fQ, fO)
	a = m.M
	b = m.StepsLeft
	CV = m.G1
	if CV == 1 {
		q4 = fO
		q5 = fP
		q6 = fQ
		q7 = 0
		goto X
	}
	qZ = CU
	goto g6
g7:
	q8 = bg
	goto W
g9:
	CY = *(*int32)(unsafe.Add(a, _consts[17]))
	lZ = CY
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn2311(m, lZ, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	q3 = 1
	C0 = m.G1
	if C0 == q3 {
		q4 = lZ
		q5 = q1
		q6 = q2
		q7 = q3
		goto X
	}
	goto hc
hd:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	l2 = 0
	Dd = m.G1
	if Dd == 2 {
		goto hg
	}
	an = 4
	q9 = l2
	ra = l2
hh:
	Dl = m.G1
	if Dl == 2 {
		goto hi
	}
	l4 = l2
hj:
	Ds = m.G1
	if Ds == 0 {
		goto hk
	}
	bh = q9
	c0 = ra
hl:
	Dt = m.G1
	if Dt == 0 {
		goto hm
	}
	fU = an
	fV = bh
	fW = c0
hn:
	Dz = m.G1
	rd = 0
	if base.B2i32(Dz == rd)|base.B2i32(l4 == rd) != 0 {
		goto ho
	}
	re = fV
hp:
	c1 = fU
	bi = re
	c2 = fW
l:
	DC = m.G1
	if DC == 0 {
		goto hq
	}
	rf = c1
	rg = bi
	rh = c2
hr:
	DD = m.G1
	if DD == 0 {
		goto hs
	}
	l6 = rf
ht:
	DF = m.G1
	if base.B2i32(DF == 0)|base.B2i32(l4 == 1) != 0 {
		goto hu
	}
hv:
	DH = m.G1
	if DH == 0 {
		goto hw
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	DR = m.G1
	if DR == 1 {
		e = K
		f = t
		g = W
		h = c
		i = u
		j = Q
		k = P
		l = R
		n = O
		o = N
		p = 9
		goto a
	}
	v = rn
	goto eg
hg:
	De = m.G2
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	*(*int32)(unsafe.Add(a, uint32(De))) = Dg - 12
	Dh = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(Dh)))
	Di = *(*int32)(unsafe.Add(a, uint32(l3)))
	Dj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Dk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	an = Di
	q9 = Dk
	ra = Dj
	goto hh
Z:
	DI = m.G2
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = rm
	DK = m.G2
	DL = m.G2
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = DM + 4
	DN = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = rj
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = rl
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = rk
	DO = m.G2
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	*(*int32)(unsafe.Add(a, uint32(DO))) = DQ + 12
	rn = 0
	goto Y
hi:
	Dm = m.G2
	Dn = m.G2
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	*(*int32)(unsafe.Add(a, uint32(Dm))) = Do - 4
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	l4 = Dr
	goto hj
hk:
	rb = 2
	bh = rb
	c0 = base.B2i32(t == rb)
	goto hl
hm:
	if c0 != 0 {
		c1 = an
		bi = bh
		c2 = c0
		goto l
	}
	Du = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if Du == 0 {
		rf = an
		rg = bh
		rh = c0
		goto hr
	}
	fR = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if fR <= an {
		c1 = an
		bi = bh
		c2 = fR
		goto l
	}
	if an < 0 {
		goto hx
	}
	fS = an
hy:
	rc = 2
	Dv = *(*int32)(unsafe.Add(a, uint32(t+24)))
	fT = *(*int32)(unsafe.Add(a, uint32(Dv+fS<<(uint(rc)%32))))
	if fT == -1 {
		c1 = fS
		bi = rc
		c2 = fT
		goto l
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Dx = *(*int32)(unsafe.Add(a, uint32(t+28)))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx+fS<<2)))
	fU = Dy - fT
	fV = Dw
	fW = fT
	goto hn
hx:
	l5 = an + fR
	if l5 <= 0 {
		c1 = l5
		bi = bh
		c2 = fR
		goto l
	}
	fS = l5
	goto hy
ho:
	m.StepsLeft = b - 1
	DA = Fn5304(m, fV, fW, fU)
	a = m.M
	b = m.StepsLeft
	DB = m.G1
	if DB == 1 {
		rj = fU
		rk = fV
		rl = fW
		rm = 0
		goto Z
	}
	re = DA
	goto hp
hq:
	rn = bi
	goto Y
hs:
	DE = *(*int32)(unsafe.Add(a, _consts[17]))
	l6 = DE
	goto ht
hu:
	m.StepsLeft = b - 1
	Fn2311(m, l6, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	ri = 1
	DG = m.G1
	if DG == ri {
		rj = l6
		rk = rg
		rl = rh
		rm = ri
		goto Z
	}
	goto hv
hw:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	l8 = 0
	DT = m.G1
	if DT == 2 {
		goto hz
	}
	ao = 5
	ro = l8
	rp = l8
hA:
	D1 = m.G1
	if D1 == 2 {
		goto hB
	}
	ma = l8
hC:
	D8 = m.G1
	if D8 == 0 {
		goto hD
	}
	bj = ro
	c3 = rp
hE:
	D9 = m.G1
	if D9 == 0 {
		goto hF
	}
	f0 = ao
	f1 = bj
	f2 = c3
hG:
	Ef = m.G1
	rs = 0
	if base.B2i32(Ef == rs)|base.B2i32(ma == rs) != 0 {
		goto hH
	}
	rt = f1
hI:
	c4 = f0
	bk = rt
	c5 = f2
m:
	Ei = m.G1
	if Ei == 0 {
		goto hJ
	}
	ru = c4
	rv = bk
	rw = c5
hK:
	Ej = m.G1
	if Ej == 0 {
		goto hL
	}
	mc = ru
hM:
	El = m.G1
	if base.B2i32(El == 0)|base.B2i32(ma == 1) != 0 {
		goto hN
	}
hO:
	En = m.G1
	if En == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Ex = m.G1
	if Ex == 1 {
		e = K
		f = t
		g = W
		h = c
		i = u
		j = v
		k = P
		l = R
		n = O
		o = N
		p = 10
		goto a
	}
	w = rC
	goto ei
hz:
	DU = m.G2
	DV = m.G2
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	*(*int32)(unsafe.Add(a, uint32(DU))) = DW - 12
	DX = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(DX)))
	DY = *(*int32)(unsafe.Add(a, uint32(l9)))
	DZ = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	D0 = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	ao = DY
	ro = D0
	rp = DZ
	goto hA
ab:
	Eo = m.G2
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)))
	*(*int32)(unsafe.Add(a, uint32(Ep))) = rB
	Eq = m.G2
	Er = m.G2
	Es = *(*int32)(unsafe.Add(a, uint32(Er)))
	*(*int32)(unsafe.Add(a, uint32(Eq))) = Es + 4
	Et = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(md))) = ry
	*(*int32)(unsafe.Add(a, uint32(md)+4)) = rA
	*(*int32)(unsafe.Add(a, uint32(md)+8)) = rz
	Eu = m.G2
	Ev = m.G2
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Eu))) = Ew + 12
	rC = 0
	goto aa
hB:
	D2 = m.G2
	D3 = m.G2
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	*(*int32)(unsafe.Add(a, uint32(D2))) = D4 - 4
	D5 = m.G2
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	ma = D7
	goto hC
hD:
	rq = 2
	bj = rq
	c3 = base.B2i32(t == rq)
	goto hE
hF:
	if c3 != 0 {
		c4 = ao
		bk = bj
		c5 = c3
		goto m
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if Ea == 0 {
		ru = ao
		rv = bj
		rw = c3
		goto hK
	}
	fX = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if fX <= ao {
		c4 = ao
		bk = bj
		c5 = fX
		goto m
	}
	if ao < 0 {
		goto hQ
	}
	fY = ao
hR:
	rr = 2
	Eb = *(*int32)(unsafe.Add(a, uint32(t+24)))
	fZ = *(*int32)(unsafe.Add(a, uint32(Eb+fY<<(uint(rr)%32))))
	if fZ == -1 {
		c4 = fY
		bk = rr
		c5 = fZ
		goto m
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Ed = *(*int32)(unsafe.Add(a, uint32(t+28)))
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed+fY<<2)))
	f0 = Ee - fZ
	f1 = Ec
	f2 = fZ
	goto hG
hQ:
	mb = ao + fX
	if mb <= 0 {
		c4 = mb
		bk = bj
		c5 = fX
		goto m
	}
	fY = mb
	goto hR
hH:
	m.StepsLeft = b - 1
	Eg = Fn5304(m, f1, f2, f0)
	a = m.M
	b = m.StepsLeft
	Eh = m.G1
	if Eh == 1 {
		ry = f0
		rz = f1
		rA = f2
		rB = 0
		goto ab
	}
	rt = Eg
	goto hI
hJ:
	rC = bk
	goto aa
hL:
	Ek = *(*int32)(unsafe.Add(a, _consts[17]))
	mc = Ek
	goto hM
hN:
	m.StepsLeft = b - 1
	Fn2311(m, mc, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	rx = 1
	Em = m.G1
	if Em == rx {
		ry = mc
		rz = rv
		rA = rw
		rB = rx
		goto ab
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	me = 0
	Ez = m.G1
	if Ez == 2 {
		goto hS
	}
	ap = 6
	rD = me
	rE = me
hT:
	EH = m.G1
	if EH == 2 {
		goto hU
	}
	mg = me
hV:
	EO = m.G1
	if EO == 0 {
		goto hW
	}
	bl = rD
	c6 = rE
hX:
	EP = m.G1
	if EP == 0 {
		goto hY
	}
	f6 = ap
	f7 = bl
	f8 = c6
hZ:
	EV = m.G1
	rH = 0
	if base.B2i32(EV == rH)|base.B2i32(mg == rH) != 0 {
		goto h0
	}
	rI = f7
h1:
	c7 = f6
	bm = rI
	c8 = f8
n:
	EY = m.G1
	if EY == 0 {
		goto h2
	}
	rJ = c7
	rK = bm
	rL = c8
h3:
	EZ = m.G1
	if EZ == 0 {
		goto h4
	}
	mi = rJ
h5:
	E1 = m.G1
	if base.B2i32(E1 == 0)|base.B2i32(mg == 1) != 0 {
		goto h6
	}
h7:
	E3 = m.G1
	if E3 == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fd = m.G1
	if Fd == 1 {
		e = K
		f = t
		g = W
		h = c
		i = u
		j = v
		k = w
		l = R
		n = O
		o = N
		p = 11
		goto a
	}
	x = rR
	goto ek
hS:
	EA = m.G2
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	*(*int32)(unsafe.Add(a, uint32(EA))) = EC - 12
	ED = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(ED)))
	EE = *(*int32)(unsafe.Add(a, uint32(mf)))
	EF = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	EG = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	ap = EE
	rD = EG
	rE = EF
	goto hT
ad:
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	*(*int32)(unsafe.Add(a, uint32(E5))) = rQ
	E6 = m.G2
	E7 = m.G2
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)))
	*(*int32)(unsafe.Add(a, uint32(E6))) = E8 + 4
	E9 = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(E9)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = rN
	*(*int32)(unsafe.Add(a, uint32(mj)+4)) = rP
	*(*int32)(unsafe.Add(a, uint32(mj)+8)) = rO
	Fa = m.G2
	Fb = m.G2
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = Fc + 12
	rR = 0
	goto ac
hU:
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK - 4
	EL = m.G2
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	mg = EN
	goto hV
hW:
	rF = 2
	bl = rF
	c6 = base.B2i32(t == rF)
	goto hX
hY:
	if c6 != 0 {
		c7 = ap
		bm = bl
		c8 = c6
		goto n
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if EQ == 0 {
		rJ = ap
		rK = bl
		rL = c6
		goto h3
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if f3 <= ap {
		c7 = ap
		bm = bl
		c8 = f3
		goto n
	}
	if ap < 0 {
		goto h9
	}
	f4 = ap
ia:
	rG = 2
	ER = *(*int32)(unsafe.Add(a, uint32(t+24)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ER+f4<<(uint(rG)%32))))
	if f5 == -1 {
		c7 = f4
		bm = rG
		c8 = f5
		goto n
	}
	ES = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ET = *(*int32)(unsafe.Add(a, uint32(t+28)))
	EU = *(*int32)(unsafe.Add(a, uint32(ET+f4<<2)))
	f6 = EU - f5
	f7 = ES
	f8 = f5
	goto hZ
h9:
	mh = ap + f3
	if mh <= 0 {
		c7 = mh
		bm = bl
		c8 = f3
		goto n
	}
	f4 = mh
	goto ia
h0:
	m.StepsLeft = b - 1
	EW = Fn5304(m, f7, f8, f6)
	a = m.M
	b = m.StepsLeft
	EX = m.G1
	if EX == 1 {
		rN = f6
		rO = f7
		rP = f8
		rQ = 0
		goto ad
	}
	rI = EW
	goto h1
h2:
	rR = bm
	goto ac
h4:
	E0 = *(*int32)(unsafe.Add(a, _consts[17]))
	mi = E0
	goto h5
h6:
	m.StepsLeft = b - 1
	Fn2311(m, mi, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	rM = 1
	E2 = m.G1
	if E2 == rM {
		rN = mi
		rO = rK
		rP = rL
		rQ = rM
		goto ad
	}
	goto h7
h8:
	base.Wasm_trap_unreachable()
	for {
	}
el:
	mk = 0
	Ff = m.G1
	if Ff == 2 {
		goto ib
	}
	aq = 7
	rS = mk
	rT = mk
ic:
	Fn = m.G1
	if Fn == 2 {
		goto id
	}
	mm = mk
ie:
	Fu = m.G1
	if Fu == 0 {
		goto ig
	}
	bn = rS
	c9 = rT
ih:
	Fv = m.G1
	if Fv == 0 {
		goto ii
	}
	gc = aq
	gd = bn
	ge = c9
ij:
	FB = m.G1
	rW = 0
	if base.B2i32(FB == rW)|base.B2i32(mm == rW) != 0 {
		goto ik
	}
	rX = gd
il:
	da = gc
	bo = rX
	db = ge
o:
	FE = m.G1
	if FE == 0 {
		goto im
	}
	rY = da
	rZ = bo
	r0 = db
in:
	FF = m.G1
	if FF == 0 {
		goto io
	}
	mo = rY
ip:
	FH = m.G1
	if base.B2i32(FH == 0)|base.B2i32(mm == 1) != 0 {
		goto iq
	}
ir:
	FJ = m.G1
	if FJ == 0 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	FT = m.G1
	if FT == 1 {
		e = K
		f = t
		g = W
		h = c
		i = u
		j = v
		k = w
		l = R
		n = x
		o = N
		p = 12
		goto a
	}
	y = r6
	goto em
ib:
	Fg = m.G2
	Fh = m.G2
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = Fi - 12
	Fj = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(Fj)))
	Fk = *(*int32)(unsafe.Add(a, uint32(ml)))
	Fl = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	Fm = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	aq = Fk
	rS = Fm
	rT = Fl
	goto ic
af:
	FK = m.G2
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	*(*int32)(unsafe.Add(a, uint32(FL))) = r5
	FM = m.G2
	FN = m.G2
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FO + 4
	FP = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = r2
	*(*int32)(unsafe.Add(a, uint32(mp)+4)) = r4
	*(*int32)(unsafe.Add(a, uint32(mp)+8)) = r3
	FQ = m.G2
	FR = m.G2
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	*(*int32)(unsafe.Add(a, uint32(FQ))) = FS + 12
	r6 = 0
	goto ae
id:
	Fo = m.G2
	Fp = m.G2
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = Fq - 4
	Fr = m.G2
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	mm = Ft
	goto ie
ig:
	rU = 2
	bn = rU
	c9 = base.B2i32(t == rU)
	goto ih
ii:
	if c9 != 0 {
		da = aq
		bo = bn
		db = c9
		goto o
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if Fw == 0 {
		rY = aq
		rZ = bn
		r0 = c9
		goto in
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if f9 <= aq {
		da = aq
		bo = bn
		db = f9
		goto o
	}
	if aq < 0 {
		goto it
	}
	ga = aq
iu:
	rV = 2
	Fx = *(*int32)(unsafe.Add(a, uint32(t+24)))
	gb = *(*int32)(unsafe.Add(a, uint32(Fx+ga<<(uint(rV)%32))))
	if gb == -1 {
		da = ga
		bo = rV
		db = gb
		goto o
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Fz = *(*int32)(unsafe.Add(a, uint32(t+28)))
	FA = *(*int32)(unsafe.Add(a, uint32(Fz+ga<<2)))
	gc = FA - gb
	gd = Fy
	ge = gb
	goto ij
it:
	mn = aq + f9
	if mn <= 0 {
		da = mn
		bo = bn
		db = f9
		goto o
	}
	ga = mn
	goto iu
ik:
	m.StepsLeft = b - 1
	FC = Fn5304(m, gd, ge, gc)
	a = m.M
	b = m.StepsLeft
	FD = m.G1
	if FD == 1 {
		r2 = gc
		r3 = gd
		r4 = ge
		r5 = 0
		goto af
	}
	rX = FC
	goto il
im:
	r6 = bo
	goto ae
io:
	FG = *(*int32)(unsafe.Add(a, _consts[17]))
	mo = FG
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn2311(m, mo, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	r1 = 1
	FI = m.G1
	if FI == r1 {
		r2 = mo
		r3 = rZ
		r4 = r0
		r5 = r1
		goto af
	}
	goto ir
is:
	base.Wasm_trap_unreachable()
	for {
	}
en:
	mq = 0
	FV = m.G1
	if FV == 2 {
		goto iv
	}
	ar = 8
	r7 = mq
	r8 = mq
iw:
	F3 = m.G1
	if F3 == 2 {
		goto ix
	}
	ms = mq
iy:
	Ga = m.G1
	if Ga == 0 {
		goto iz
	}
	bp = r7
	dc = r8
iA:
	Gb = m.G1
	if Gb == 0 {
		goto iB
	}
	gi = ar
	gj = bp
	gk = dc
iC:
	Gh = m.G1
	sb = 0
	if base.B2i32(Gh == sb)|base.B2i32(ms == sb) != 0 {
		goto iD
	}
	sc = gj
iE:
	dd = gi
	bq = sc
	de = gk
p:
	Gk = m.G1
	if Gk == 0 {
		goto iF
	}
	sd = dd
	se = bq
	sf = de
iG:
	Gl = m.G1
	if Gl == 0 {
		goto iH
	}
	mu = sd
iI:
	Gn = m.G1
	if base.B2i32(Gn == 0)|base.B2i32(ms == 1) != 0 {
		goto iJ
	}
iK:
	Gp = m.G1
	if Gp == 0 {
		goto iL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Gz = m.G1
	if Gz == 1 {
		e = K
		f = t
		g = W
		h = c
		i = u
		j = v
		k = w
		l = R
		n = x
		o = y
		p = 13
		goto a
	}
	z = sl
	goto eo
iv:
	FW = m.G2
	FX = m.G2
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	*(*int32)(unsafe.Add(a, uint32(FW))) = FY - 12
	FZ = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(FZ)))
	F0 = *(*int32)(unsafe.Add(a, uint32(mr)))
	F1 = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	F2 = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	ar = F0
	r7 = F2
	r8 = F1
	goto iw
ah:
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = sk
	Gs = m.G2
	Gt = m.G2
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	*(*int32)(unsafe.Add(a, uint32(Gs))) = Gu + 4
	Gv = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(Gv)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = sh
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = sj
	*(*int32)(unsafe.Add(a, uint32(mv)+8)) = si
	Gw = m.G2
	Gx = m.G2
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	*(*int32)(unsafe.Add(a, uint32(Gw))) = Gy + 12
	sl = 0
	goto ag
ix:
	F4 = m.G2
	F5 = m.G2
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	*(*int32)(unsafe.Add(a, uint32(F4))) = F6 - 4
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	ms = F9
	goto iy
iz:
	r9 = 2
	bp = r9
	dc = base.B2i32(t == r9)
	goto iA
iB:
	if dc != 0 {
		dd = ar
		bq = bp
		de = dc
		goto p
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if Gc == 0 {
		sd = ar
		se = bp
		sf = dc
		goto iG
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if gf <= ar {
		dd = ar
		bq = bp
		de = gf
		goto p
	}
	if ar < 0 {
		goto iM
	}
	gg = ar
iN:
	sa = 2
	Gd = *(*int32)(unsafe.Add(a, uint32(t+24)))
	gh = *(*int32)(unsafe.Add(a, uint32(Gd+gg<<(uint(sa)%32))))
	if gh == -1 {
		dd = gg
		bq = sa
		de = gh
		goto p
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(t+8)))
	Gf = *(*int32)(unsafe.Add(a, uint32(t+28)))
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf+gg<<2)))
	gi = Gg - gh
	gj = Ge
	gk = gh
	goto iC
iM:
	mt = ar + gf
	if mt <= 0 {
		dd = mt
		bq = bp
		de = gf
		goto p
	}
	gg = mt
	goto iN
iD:
	m.StepsLeft = b - 1
	Gi = Fn5304(m, gj, gk, gi)
	a = m.M
	b = m.StepsLeft
	Gj = m.G1
	if Gj == 1 {
		sh = gi
		si = gj
		sj = gk
		sk = 0
		goto ah
	}
	sc = Gi
	goto iE
iF:
	sl = bq
	goto ag
iH:
	Gm = *(*int32)(unsafe.Add(a, _consts[17]))
	mu = Gm
	goto iI
iJ:
	m.StepsLeft = b - 1
	Fn2311(m, mu, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	sg = 1
	Go = m.G1
	if Go == sg {
		sh = mu
		si = se
		sj = sf
		sk = sg
		goto ah
	}
	goto iK
iL:
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	GB = *(*int32)(unsafe.Add(a, _consts[21]))
	gl = GB
	goto eq
er:
	sm = GC
	goto es
et:
	mw = gl
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(d == 14) != 0 {
		goto iP
	}
	df = mw
iQ:
	GG = m.G1
	if GG == 0 {
		goto iR
	}
iS:
	gm = df
	goto eu
iP:
	m.StepsLeft = b - 1
	GE = Fn5582(m, 16817073, 4)
	a = m.M
	b = m.StepsLeft
	GF = m.G1
	if GF == 1 {
		e = K
		f = mw
		g = z
		h = c
		i = u
		j = v
		k = w
		l = R
		n = x
		o = y
		p = 14
		goto a
	}
	df = GE
	goto iQ
iR:
	*(*int32)(unsafe.Add(a, _consts[21])) = df
	if df == 0 {
		mw = df
		goto iO
	}
	goto iS
ev:
	m.StepsLeft = b - 1
	GI = Fn5587(m, gm)
	a = m.M
	b = m.StepsLeft
	GJ = m.G1
	if GJ == 1 {
		e = K
		f = gm
		g = z
		h = c
		i = u
		j = v
		k = w
		l = R
		n = x
		o = y
		p = 15
		goto a
	}
	dg = GI
	goto ew
ex:
	dh = 0
	GL = m.G1
	if GL == 2 {
		goto iT
	}
	mx = R
	bs = 10
	gn = dh
	sn = dh
	gp = dh
	gq = dh
iU:
	GW = m.G1
	if GW == 2 {
		goto iV
	}
	di = dh
iW:
	G6 = m.G1
	if G6 == 0 {
		goto iX
	}
	gs = mx
	aR = sn
iY:
	G8 = m.G1
	so = 0
	if base.B2i32(G8 == so)|base.B2i32(di == so) != 0 {
		goto iZ
	}
	sp = gs
i0:
	Hb = m.G1
	if Hb == 0 {
		goto i1
	}
	gt = sp
i2:
	Hd = m.G1
	if base.B2i32(Hd == 0)|base.B2i32(di == 1) != 0 {
		goto i3
	}
i4:
	Hf = m.G1
	if Hf == 0 {
		goto i5
	}
	gu = gt
	gv = gp
	gw = gq
i6:
	Hj = m.G1
	if base.B2i32(Hj == 0)|base.B2i32(di == 2) != 0 {
		goto i7
	}
	dj = gu
i8:
	Hm = m.G1
	if Hm != 0 {
		goto i9
	}
	mz = base.B2i32(gn == 0)
ja:
	Hn = m.G1
	if Hn == 0 {
		goto jb
	}
	gx = dj
jc:
	Hp = m.G1
	if base.B2i32(Hp == 0)|base.B2i32(di == 3) != 0 {
		goto jd
	}
je:
	Hr = m.G1
	if Hr == 0 {
		goto jf
	}
	gy = gx
ai:
	Hs = m.G1
	if Hs == 0 {
		goto jg
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	HC = m.G1
	if HC == 1 {
		e = K
		f = dg
		g = z
		h = c
		i = u
		j = v
		k = w
		l = R
		n = x
		o = y
		p = 16
		goto a
	}
	B = sv
	goto ey
iT:
	GM = m.G2
	GN = m.G2
	GO = *(*int32)(unsafe.Add(a, uint32(GN)))
	*(*int32)(unsafe.Add(a, uint32(GM))) = GO - 24
	GP = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(GP)))
	GQ = *(*int32)(unsafe.Add(a, uint32(br)))
	GR = *(*int32)(unsafe.Add(a, uint32(br)+8))
	GS = *(*int32)(unsafe.Add(a, uint32(br)+12))
	GT = *(*int32)(unsafe.Add(a, uint32(br)+16))
	GU = *(*int32)(unsafe.Add(a, uint32(br)+20))
	GV = *(*int32)(unsafe.Add(a, uint32(br)+4))
	mx = GQ
	bs = GV
	gn = GR
	sn = GS
	gp = GT
	gq = GU
	goto iU
q:
	Ht = m.G2
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	*(*int32)(unsafe.Add(a, uint32(Hu))) = gD
	Hv = m.G2
	Hw = m.G2
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	*(*int32)(unsafe.Add(a, uint32(Hv))) = Hx + 4
	Hy = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(Hy)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = gz
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = gB
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = gC
	Hz = m.G2
	HA = m.G2
	HB = *(*int32)(unsafe.Add(a, uint32(HA)))
	*(*int32)(unsafe.Add(a, uint32(Hz))) = HB + 24
	sv = 0
	goto aj
iV:
	GX = m.G2
	GY = m.G2
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(GX))) = GZ - 4
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	di = G5
	goto iW
iX:
	G7 = m.G0
	gr = G7 - 16
	m.G0 = gr
	*(*int32)(unsafe.Add(a, uint32(gr)+12)) = mx
	gs = gr + 12
	aR = gr
	goto iY
iZ:
	m.StepsLeft = b - 1
	G9 = Fn5289(m, gs)
	a = m.M
	b = m.StepsLeft
	Ha = m.G1
	if Ha == 1 {
		gz = gs
		gA = bs
		gB = gp
		gC = gq
		gD = 0
		goto q
	}
	sp = G9
	goto i0
i1:
	Hc = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	gt = Hc
	goto i2
i3:
	m.StepsLeft = b - 1
	Fn5293(m, gt)
	a = m.M
	b = m.StepsLeft
	sq = 1
	He = m.G1
	if He == sq {
		gz = gt
		gA = bs
		gB = gp
		gC = gq
		gD = sq
		goto q
	}
	goto i4
i5:
	my = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	sr = my + 12
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(my)+1)))
	if Hg&32 != 0 {
		goto jh
	}
	ss = sr
ji:
	if gn != 0 {
		goto jj
	}
	st = aR + 8
jk:
	Hi = *(*int32)(unsafe.Add(a, uint32(my+8)))
	gu = Hi
	gv = ss
	gw = st
	goto i6
jh:
	Hh = *(*int32)(unsafe.Add(a, uint32(sr)))
	ss = Hh
	goto ji
jj:
	st = 0
	goto jk
i7:
	m.StepsLeft = b - 1
	Hk = Fn1589(m, gv, gu, gw, 0, bs, 7)
	a = m.M
	b = m.StepsLeft
	Hl = m.G1
	if Hl == 1 {
		gz = gu
		gA = bs
		gB = gv
		gC = gw
		gD = 2
		goto q
	}
	dj = Hk
	goto i8
i9:
	mz = bs
	goto ja
jb:
	if mz != 0 {
		gy = dj
		goto ai
	}
	if dj != 2 {
		gy = dj
		goto ai
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	gx = Ho
	goto jc
jd:
	m.StepsLeft = b - 1
	Fn1594(m, gx)
	a = m.M
	b = m.StepsLeft
	Hq = m.G1
	if Hq == 1 {
		gz = gx
		gA = mz
		gB = gv
		gC = gw
		gD = 3
		goto q
	}
	goto je
jf:
	base.Wasm_trap_unreachable()
	for {
	}
jg:
	m.G0 = aR + 16
	if gy == 2 {
		goto jl
	}
	su = gy
jm:
	sv = su
	goto aj
jl:
	su = 1
	goto jm
ez:
	m.StepsLeft = b - 1
	HE = Fn2883(m, c, dg, B)
	a = m.M
	b = m.StepsLeft
	HF = m.G1
	if HF == 1 {
		e = K
		f = dg
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 17
		goto a
	}
	sw = HE
	goto eA
eB:
	gE = sw
	goto eC
eD:
	if gE != 0 {
		sI = K
		mE = gE
		goto eP
	}
	HI = *(*int32)(unsafe.Add(a, _consts[22]))
	gF = HI
	goto eE
eF:
	sx = HJ
	goto eG
eH:
	mA = gF
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HK = m.G1
	if base.B2i32(HK == 0)|base.B2i32(d == 18) != 0 {
		goto jo
	}
	dk = mA
jp:
	HN = m.G1
	if HN == 0 {
		goto jq
	}
jr:
	gG = dk
	goto eI
jo:
	m.StepsLeft = b - 1
	HL = Fn5582(m, 16821677, 3)
	a = m.M
	b = m.StepsLeft
	HM = m.G1
	if HM == 1 {
		e = K
		f = mA
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 18
		goto a
	}
	dk = HL
	goto jp
jq:
	*(*int32)(unsafe.Add(a, _consts[22])) = dk
	if dk == 0 {
		mA = dk
		goto jn
	}
	goto jr
eJ:
	m.StepsLeft = b - 1
	HP = Fn5587(m, gG)
	a = m.M
	b = m.StepsLeft
	HQ = m.G1
	if HQ == 1 {
		e = K
		f = gG
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 19
		goto a
	}
	dl = HP
	goto eK
eL:
	dm = 0
	HS = m.G1
	if HS == 2 {
		goto js
	}
	mB = K
	bv = 10
	gH = dm
	sy = dm
	gI = dm
	gJ = dm
jt:
	H3 = m.G1
	if H3 == 2 {
		goto ju
	}
	dn = dm
jv:
	Ia = m.G1
	if Ia == 0 {
		goto jw
	}
	gL = mB
	aS = sy
jx:
	Ic = m.G1
	sz = 0
	if base.B2i32(Ic == sz)|base.B2i32(dn == sz) != 0 {
		goto jy
	}
	sA = gL
jz:
	If = m.G1
	if If == 0 {
		goto jA
	}
	gM = sA
jB:
	Ih = m.G1
	if base.B2i32(Ih == 0)|base.B2i32(dn == 1) != 0 {
		goto jC
	}
jD:
	Ij = m.G1
	if Ij == 0 {
		goto jE
	}
	gN = gM
	gO = gI
	gP = gJ
jF:
	In = m.G1
	if base.B2i32(In == 0)|base.B2i32(dn == 2) != 0 {
		goto jG
	}
	do = gN
jH:
	Iq = m.G1
	if Iq != 0 {
		goto jI
	}
	mD = base.B2i32(gH == 0)
jJ:
	Ir = m.G1
	if Ir == 0 {
		goto jK
	}
	gQ = do
jL:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(dn == 3) != 0 {
		goto jM
	}
jN:
	Iv = m.G1
	if Iv == 0 {
		goto jO
	}
	gR = gQ
ak:
	Iw = m.G1
	if Iw == 0 {
		goto jP
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	IG = m.G1
	if IG == 1 {
		e = K
		f = dl
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 20
		goto a
	}
	gX = sG
	goto eM
js:
	HT = m.G2
	HU = m.G2
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	*(*int32)(unsafe.Add(a, uint32(HT))) = HV - 24
	HW = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(HW)))
	HX = *(*int32)(unsafe.Add(a, uint32(bu)))
	HY = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	HZ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	H0 = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	H1 = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	H2 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	mB = HX
	bv = H2
	gH = HY
	sy = HZ
	gI = H0
	gJ = H1
	goto jt
r:
	Ix = m.G2
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)))
	*(*int32)(unsafe.Add(a, uint32(Iy))) = gW
	Iz = m.G2
	IA = m.G2
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	*(*int32)(unsafe.Add(a, uint32(Iz))) = IB + 4
	IC = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(IC)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = gS
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = gH
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = gU
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = gV
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF + 24
	sG = 0
	goto al
ju:
	H4 = m.G2
	H5 = m.G2
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = H6 - 4
	H7 = m.G2
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	dn = H9
	goto jv
jw:
	Ib = m.G0
	gK = Ib - 16
	m.G0 = gK
	*(*int32)(unsafe.Add(a, uint32(gK)+12)) = mB
	gL = gK + 12
	aS = gK
	goto jx
jy:
	m.StepsLeft = b - 1
	Id = Fn5289(m, gL)
	a = m.M
	b = m.StepsLeft
	Ie = m.G1
	if Ie == 1 {
		gS = gL
		gT = bv
		gU = gI
		gV = gJ
		gW = 0
		goto r
	}
	sA = Id
	goto jz
jA:
	Ig = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	gM = Ig
	goto jB
jC:
	m.StepsLeft = b - 1
	Fn5293(m, gM)
	a = m.M
	b = m.StepsLeft
	sB = 1
	Ii = m.G1
	if Ii == sB {
		gS = gM
		gT = bv
		gU = gI
		gV = gJ
		gW = sB
		goto r
	}
	goto jD
jE:
	mC = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	sC = mC + 12
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+1)))
	if Ik&32 != 0 {
		goto jQ
	}
	sD = sC
jR:
	if gH != 0 {
		goto jS
	}
	sE = aS + 8
jT:
	Im = *(*int32)(unsafe.Add(a, uint32(mC+8)))
	gN = Im
	gO = sD
	gP = sE
	goto jF
jQ:
	Il = *(*int32)(unsafe.Add(a, uint32(sC)))
	sD = Il
	goto jR
jS:
	sE = 0
	goto jT
jG:
	m.StepsLeft = b - 1
	Io = Fn1589(m, gO, gN, gP, 0, bv, 7)
	a = m.M
	b = m.StepsLeft
	Ip = m.G1
	if Ip == 1 {
		gS = gN
		gT = bv
		gU = gO
		gV = gP
		gW = 2
		goto r
	}
	do = Io
	goto jH
jI:
	mD = bv
	goto jJ
jK:
	if mD != 0 {
		gR = do
		goto ak
	}
	if do != 2 {
		gR = do
		goto ak
	}
	Is = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	gQ = Is
	goto jL
jM:
	m.StepsLeft = b - 1
	Fn1594(m, gQ)
	a = m.M
	b = m.StepsLeft
	Iu = m.G1
	if Iu == 1 {
		gS = gQ
		gT = mD
		gU = gO
		gV = gP
		gW = 3
		goto r
	}
	goto jN
jO:
	base.Wasm_trap_unreachable()
	for {
	}
jP:
	m.G0 = aS + 16
	if gR == 2 {
		goto jU
	}
	sF = gR
jV:
	sG = sF
	goto al
jU:
	sF = 1
	goto jV
eN:
	m.StepsLeft = b - 1
	II = Fn2883(m, c, dl, gX)
	a = m.M
	b = m.StepsLeft
	IJ = m.G1
	if IJ == 1 {
		e = gX
		f = dl
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 21
		goto a
	}
	sH = II
	goto eO
eQ:
	dp = sI
	goto eR
eS:
	if dp != 0 {
		sW = dp
		mL = mE
		goto e4
	}
	IM = *(*int32)(unsafe.Add(a, _consts[23]))
	gY = IM
	goto eT
eU:
	sJ = IN
	goto eV
eW:
	mF = dp
	mG = gY
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = m.G1
	if base.B2i32(IO == 0)|base.B2i32(d == 22) != 0 {
		goto jX
	}
	bx = mG
jY:
	IR = m.G1
	if IR == 0 {
		goto jZ
	}
	sL = mF
j0:
	mH = sL
	dq = bx
	goto eX
jX:
	m.StepsLeft = b - 1
	IP = Fn5582(m, 16780213, 4)
	a = m.M
	b = m.StepsLeft
	IQ = m.G1
	if IQ == 1 {
		e = mF
		f = mG
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 22
		goto a
	}
	bx = IP
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, _consts[23])) = bx
	sK = base.B2i32(bx == 0)
	if bx == 0 {
		mF = sK
		mG = bx
		goto jW
	}
	sL = sK
	goto j0
eY:
	m.StepsLeft = b - 1
	IT = Fn5587(m, dq)
	a = m.M
	b = m.StepsLeft
	IU = m.G1
	if IU == 1 {
		e = mH
		f = dq
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 23
		goto a
	}
	dr = IT
	goto eZ
e0:
	ds = 0
	IW = m.G1
	if IW == 2 {
		goto j1
	}
	mI = u
	bz = 10
	gZ = ds
	sM = ds
	g0 = ds
	g1 = ds
j2:
	I7 = m.G1
	if I7 == 2 {
		goto j3
	}
	dt = ds
j4:
	Je = m.G1
	if Je == 0 {
		goto j5
	}
	g3 = mI
	aT = sM
j6:
	Jg = m.G1
	sN = 0
	if base.B2i32(Jg == sN)|base.B2i32(dt == sN) != 0 {
		goto j7
	}
	sO = g3
j8:
	Jj = m.G1
	if Jj == 0 {
		goto j9
	}
	g4 = sO
ka:
	Jl = m.G1
	if base.B2i32(Jl == 0)|base.B2i32(dt == 1) != 0 {
		goto kb
	}
kc:
	Jn = m.G1
	if Jn == 0 {
		goto kd
	}
	g5 = g4
	g6 = g0
	g7 = g1
ke:
	Jr = m.G1
	if base.B2i32(Jr == 0)|base.B2i32(dt == 2) != 0 {
		goto kf
	}
	du = g5
kg:
	Ju = m.G1
	if Ju != 0 {
		goto kh
	}
	mK = base.B2i32(gZ == 0)
ki:
	Jv = m.G1
	if Jv == 0 {
		goto kj
	}
	g8 = du
kk:
	Jx = m.G1
	if base.B2i32(Jx == 0)|base.B2i32(dt == 3) != 0 {
		goto kl
	}
km:
	Jz = m.G1
	if Jz == 0 {
		goto kn
	}
	g9 = g8
am:
	JA = m.G1
	if JA == 0 {
		goto ko
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	JK = m.G1
	if JK == 1 {
		e = dr
		f = dq
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 24
		goto a
	}
	hf = sU
	goto e1
j1:
	IX = m.G2
	IY = m.G2
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IX))) = IZ - 24
	I0 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(I0)))
	I1 = *(*int32)(unsafe.Add(a, uint32(by)))
	I2 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	I3 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	I4 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	I5 = *(*int32)(unsafe.Add(a, uint32(by)+20))
	I6 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	mI = I1
	bz = I6
	gZ = I2
	sM = I3
	g0 = I4
	g1 = I5
	goto j2
s:
	JB = m.G2
	JC = *(*int32)(unsafe.Add(a, uint32(JB)))
	*(*int32)(unsafe.Add(a, uint32(JC))) = he
	JD = m.G2
	JE = m.G2
	JF = *(*int32)(unsafe.Add(a, uint32(JE)))
	*(*int32)(unsafe.Add(a, uint32(JD))) = JF + 4
	JG = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(JG)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ha
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = hc
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = hd
	JH = m.G2
	JI = m.G2
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int32)(unsafe.Add(a, uint32(JH))) = JJ + 24
	sU = 0
	goto an
j3:
	I8 = m.G2
	I9 = m.G2
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)))
	*(*int32)(unsafe.Add(a, uint32(I8))) = Ja - 4
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	dt = Jd
	goto j4
j5:
	Jf = m.G0
	g2 = Jf - 16
	m.G0 = g2
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = mI
	g3 = g2 + 12
	aT = g2
	goto j6
j7:
	m.StepsLeft = b - 1
	Jh = Fn5289(m, g3)
	a = m.M
	b = m.StepsLeft
	Ji = m.G1
	if Ji == 1 {
		ha = g3
		hb = bz
		hc = g0
		hd = g1
		he = 0
		goto s
	}
	sO = Jh
	goto j8
j9:
	Jk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g4 = Jk
	goto ka
kb:
	m.StepsLeft = b - 1
	Fn5293(m, g4)
	a = m.M
	b = m.StepsLeft
	sP = 1
	Jm = m.G1
	if Jm == sP {
		ha = g4
		hb = bz
		hc = g0
		hd = g1
		he = sP
		goto s
	}
	goto kc
kd:
	mJ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	sQ = mJ + 12
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+1)))
	if Jo&32 != 0 {
		goto kp
	}
	sR = sQ
kq:
	if gZ != 0 {
		goto kr
	}
	sS = aT + 8
ks:
	Jq = *(*int32)(unsafe.Add(a, uint32(mJ+8)))
	g5 = Jq
	g6 = sR
	g7 = sS
	goto ke
kp:
	Jp = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sR = Jp
	goto kq
kr:
	sS = 0
	goto ks
kf:
	m.StepsLeft = b - 1
	Js = Fn1589(m, g6, g5, g7, 0, bz, 7)
	a = m.M
	b = m.StepsLeft
	Jt = m.G1
	if Jt == 1 {
		ha = g5
		hb = bz
		hc = g6
		hd = g7
		he = 2
		goto s
	}
	du = Js
	goto kg
kh:
	mK = bz
	goto ki
kj:
	if mK != 0 {
		g9 = du
		goto am
	}
	if du != 2 {
		g9 = du
		goto am
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g8 = Jw
	goto kk
kl:
	m.StepsLeft = b - 1
	Fn1594(m, g8)
	a = m.M
	b = m.StepsLeft
	Jy = m.G1
	if Jy == 1 {
		ha = g8
		hb = mK
		hc = g6
		hd = g7
		he = 3
		goto s
	}
	goto km
kn:
	base.Wasm_trap_unreachable()
	for {
	}
ko:
	m.G0 = aT + 16
	if g9 == 2 {
		goto kt
	}
	sT = g9
ku:
	sU = sT
	goto an
kt:
	sT = 1
	goto ku
e2:
	m.StepsLeft = b - 1
	JM = Fn2883(m, c, dr, hf)
	a = m.M
	b = m.StepsLeft
	JN = m.G1
	if JN == 1 {
		e = dr
		f = hf
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 25
		goto a
	}
	sV = JM
	goto e3
e5:
	dv = sW
	goto e6
e7:
	if dv != 0 {
		ta = dv
		mS = mL
		goto fj
	}
	JQ = *(*int32)(unsafe.Add(a, _consts[24]))
	hg = JQ
	goto e8
e9:
	sX = JR
	goto fa
fb:
	mM = dv
	mN = hg
kv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JS = m.G1
	if base.B2i32(JS == 0)|base.B2i32(d == 26) != 0 {
		goto kw
	}
	bB = mN
kx:
	JV = m.G1
	if JV == 0 {
		goto ky
	}
	sZ = mM
kz:
	mO = sZ
	dw = bB
	goto fc
kw:
	m.StepsLeft = b - 1
	JT = Fn5582(m, 16807856, 4)
	a = m.M
	b = m.StepsLeft
	JU = m.G1
	if JU == 1 {
		e = mM
		f = mN
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 26
		goto a
	}
	bB = JT
	goto kx
ky:
	*(*int32)(unsafe.Add(a, _consts[24])) = bB
	sY = base.B2i32(bB == 0)
	if bB == 0 {
		mM = sY
		mN = bB
		goto kv
	}
	sZ = sY
	goto kz
fd:
	m.StepsLeft = b - 1
	JX = Fn5587(m, dw)
	a = m.M
	b = m.StepsLeft
	JY = m.G1
	if JY == 1 {
		e = mO
		f = dw
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 27
		goto a
	}
	dx = JX
	goto fe
ff:
	dy = 0
	J0 = m.G1
	if J0 == 2 {
		goto kA
	}
	mP = v
	bD = 10
	hh = dy
	s0 = dy
	hi = dy
	hj = dy
kB:
	Kb = m.G1
	if Kb == 2 {
		goto kC
	}
	dz = dy
kD:
	Ki = m.G1
	if Ki == 0 {
		goto kE
	}
	hl = mP
	aU = s0
kF:
	Kk = m.G1
	s1 = 0
	if base.B2i32(Kk == s1)|base.B2i32(dz == s1) != 0 {
		goto kG
	}
	s2 = hl
kH:
	Kn = m.G1
	if Kn == 0 {
		goto kI
	}
	hm = s2
kJ:
	Kp = m.G1
	if base.B2i32(Kp == 0)|base.B2i32(dz == 1) != 0 {
		goto kK
	}
kL:
	Kr = m.G1
	if Kr == 0 {
		goto kM
	}
	hn = hm
	ho = hi
	hp = hj
kN:
	Kv = m.G1
	if base.B2i32(Kv == 0)|base.B2i32(dz == 2) != 0 {
		goto kO
	}
	dA = hn
kP:
	Ky = m.G1
	if Ky != 0 {
		goto kQ
	}
	mR = base.B2i32(hh == 0)
kR:
	Kz = m.G1
	if Kz == 0 {
		goto kS
	}
	hq = dA
kT:
	KB = m.G1
	if base.B2i32(KB == 0)|base.B2i32(dz == 3) != 0 {
		goto kU
	}
kV:
	KD = m.G1
	if KD == 0 {
		goto kW
	}
	hr = hq
ao:
	KE = m.G1
	if KE == 0 {
		goto kX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	KO = m.G1
	if KO == 1 {
		e = dx
		f = dw
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 28
		goto a
	}
	hx = s8
	goto fg
kA:
	J1 = m.G2
	J2 = m.G2
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	*(*int32)(unsafe.Add(a, uint32(J1))) = J3 - 24
	J4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(J4)))
	J5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	J6 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	J7 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	J8 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	J9 = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	Ka = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	mP = J5
	bD = Ka
	hh = J6
	s0 = J7
	hi = J8
	hj = J9
	goto kB
t:
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KG))) = hw
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ + 4
	KK = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(KK)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = hs
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = hu
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = hv
	KL = m.G2
	KM = m.G2
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	*(*int32)(unsafe.Add(a, uint32(KL))) = KN + 24
	s8 = 0
	goto ap
kC:
	Kc = m.G2
	Kd = m.G2
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = Ke - 4
	Kf = m.G2
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)))
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	dz = Kh
	goto kD
kE:
	Kj = m.G0
	hk = Kj - 16
	m.G0 = hk
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = mP
	hl = hk + 12
	aU = hk
	goto kF
kG:
	m.StepsLeft = b - 1
	Kl = Fn5289(m, hl)
	a = m.M
	b = m.StepsLeft
	Km = m.G1
	if Km == 1 {
		hs = hl
		ht = bD
		hu = hi
		hv = hj
		hw = 0
		goto t
	}
	s2 = Kl
	goto kH
kI:
	Ko = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hm = Ko
	goto kJ
kK:
	m.StepsLeft = b - 1
	Fn5293(m, hm)
	a = m.M
	b = m.StepsLeft
	s3 = 1
	Kq = m.G1
	if Kq == s3 {
		hs = hm
		ht = bD
		hu = hi
		hv = hj
		hw = s3
		goto t
	}
	goto kL
kM:
	mQ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	s4 = mQ + 12
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(mQ)+1)))
	if Ks&32 != 0 {
		goto kY
	}
	s5 = s4
kZ:
	if hh != 0 {
		goto k0
	}
	s6 = aU + 8
k1:
	Ku = *(*int32)(unsafe.Add(a, uint32(mQ+8)))
	hn = Ku
	ho = s5
	hp = s6
	goto kN
kY:
	Kt = *(*int32)(unsafe.Add(a, uint32(s4)))
	s5 = Kt
	goto kZ
k0:
	s6 = 0
	goto k1
kO:
	m.StepsLeft = b - 1
	Kw = Fn1589(m, ho, hn, hp, 0, bD, 7)
	a = m.M
	b = m.StepsLeft
	Kx = m.G1
	if Kx == 1 {
		hs = hn
		ht = bD
		hu = ho
		hv = hp
		hw = 2
		goto t
	}
	dA = Kw
	goto kP
kQ:
	mR = bD
	goto kR
kS:
	if mR != 0 {
		hr = dA
		goto ao
	}
	if dA != 2 {
		hr = dA
		goto ao
	}
	KA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hq = KA
	goto kT
kU:
	m.StepsLeft = b - 1
	Fn1594(m, hq)
	a = m.M
	b = m.StepsLeft
	KC = m.G1
	if KC == 1 {
		hs = hq
		ht = mR
		hu = ho
		hv = hp
		hw = 3
		goto t
	}
	goto kV
kW:
	base.Wasm_trap_unreachable()
	for {
	}
kX:
	m.G0 = aU + 16
	if hr == 2 {
		goto k2
	}
	s7 = hr
k3:
	s8 = s7
	goto ap
k2:
	s7 = 1
	goto k3
fh:
	m.StepsLeft = b - 1
	KQ = Fn2883(m, c, dx, hx)
	a = m.M
	b = m.StepsLeft
	KR = m.G1
	if KR == 1 {
		e = dx
		f = hx
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 29
		goto a
	}
	s9 = KQ
	goto fi
fk:
	dB = ta
	goto fl
fm:
	if dB != 0 {
		to = dB
		mZ = mS
		goto fy
	}
	KU = *(*int32)(unsafe.Add(a, _consts[25]))
	hy = KU
	goto fn
fo:
	tb = KV
	goto fp
fq:
	mT = dB
	mU = hy
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KW = m.G1
	if base.B2i32(KW == 0)|base.B2i32(d == 30) != 0 {
		goto k5
	}
	bF = mU
k6:
	KZ = m.G1
	if KZ == 0 {
		goto k7
	}
	td = mT
k8:
	mV = td
	dC = bF
	goto fr
k5:
	m.StepsLeft = b - 1
	KX = Fn5582(m, 16825803, 3)
	a = m.M
	b = m.StepsLeft
	KY = m.G1
	if KY == 1 {
		e = mT
		f = mU
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 30
		goto a
	}
	bF = KX
	goto k6
k7:
	*(*int32)(unsafe.Add(a, _consts[25])) = bF
	tc = base.B2i32(bF == 0)
	if bF == 0 {
		mT = tc
		mU = bF
		goto k4
	}
	td = tc
	goto k8
fs:
	m.StepsLeft = b - 1
	K1 = Fn5587(m, dC)
	a = m.M
	b = m.StepsLeft
	K2 = m.G1
	if K2 == 1 {
		e = mV
		f = dC
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 31
		goto a
	}
	dD = K1
	goto ft
fu:
	dE = 0
	K4 = m.G1
	if K4 == 2 {
		goto k9
	}
	mW = w
	bH = 10
	hz = dE
	te = dE
	hA = dE
	hB = dE
la:
	Lf = m.G1
	if Lf == 2 {
		goto lb
	}
	dF = dE
lc:
	Lm = m.G1
	if Lm == 0 {
		goto ld
	}
	hD = mW
	aV = te
le:
	Lo = m.G1
	tf = 0
	if base.B2i32(Lo == tf)|base.B2i32(dF == tf) != 0 {
		goto lf
	}
	tg = hD
lg:
	Lr = m.G1
	if Lr == 0 {
		goto lh
	}
	hE = tg
li:
	Lt = m.G1
	if base.B2i32(Lt == 0)|base.B2i32(dF == 1) != 0 {
		goto lj
	}
lk:
	Lv = m.G1
	if Lv == 0 {
		goto ll
	}
	hF = hE
	hG = hA
	hH = hB
lm:
	Lz = m.G1
	if base.B2i32(Lz == 0)|base.B2i32(dF == 2) != 0 {
		goto ln
	}
	dG = hF
lo:
	LC = m.G1
	if LC != 0 {
		goto lp
	}
	mY = base.B2i32(hz == 0)
lq:
	LD = m.G1
	if LD == 0 {
		goto lr
	}
	hI = dG
ls:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(dF == 3) != 0 {
		goto lt
	}
lu:
	LH = m.G1
	if LH == 0 {
		goto lv
	}
	hJ = hI
aq:
	LI = m.G1
	if LI == 0 {
		goto lw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	LS = m.G1
	if LS == 1 {
		e = dD
		f = dC
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 32
		goto a
	}
	hP = tm
	goto fv
k9:
	K5 = m.G2
	K6 = m.G2
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)))
	*(*int32)(unsafe.Add(a, uint32(K5))) = K7 - 24
	K8 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(K8)))
	K9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	La = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	Lb = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Lc = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	Ld = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	Le = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	mW = K9
	bH = Le
	hz = La
	te = Lb
	hA = Lc
	hB = Ld
	goto la
u:
	LJ = m.G2
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)))
	*(*int32)(unsafe.Add(a, uint32(LK))) = hO
	LL = m.G2
	LM = m.G2
	LN = *(*int32)(unsafe.Add(a, uint32(LM)))
	*(*int32)(unsafe.Add(a, uint32(LL))) = LN + 4
	LO = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(LO)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = hK
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = hM
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = hN
	LP = m.G2
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LR + 24
	tm = 0
	goto ar
lb:
	Lg = m.G2
	Lh = m.G2
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)))
	*(*int32)(unsafe.Add(a, uint32(Lg))) = Li - 4
	Lj = m.G2
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)))
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)))
	dF = Ll
	goto lc
ld:
	Ln = m.G0
	hC = Ln - 16
	m.G0 = hC
	*(*int32)(unsafe.Add(a, uint32(hC)+12)) = mW
	hD = hC + 12
	aV = hC
	goto le
lf:
	m.StepsLeft = b - 1
	Lp = Fn5289(m, hD)
	a = m.M
	b = m.StepsLeft
	Lq = m.G1
	if Lq == 1 {
		hK = hD
		hL = bH
		hM = hA
		hN = hB
		hO = 0
		goto u
	}
	tg = Lp
	goto lg
lh:
	Ls = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hE = Ls
	goto li
lj:
	m.StepsLeft = b - 1
	Fn5293(m, hE)
	a = m.M
	b = m.StepsLeft
	th = 1
	Lu = m.G1
	if Lu == th {
		hK = hE
		hL = bH
		hM = hA
		hN = hB
		hO = th
		goto u
	}
	goto lk
ll:
	mX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ti = mX + 12
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+1)))
	if Lw&32 != 0 {
		goto lx
	}
	tj = ti
ly:
	if hz != 0 {
		goto lz
	}
	tk = aV + 8
lA:
	Ly = *(*int32)(unsafe.Add(a, uint32(mX+8)))
	hF = Ly
	hG = tj
	hH = tk
	goto lm
lx:
	Lx = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = Lx
	goto ly
lz:
	tk = 0
	goto lA
ln:
	m.StepsLeft = b - 1
	LA = Fn1589(m, hG, hF, hH, 0, bH, 7)
	a = m.M
	b = m.StepsLeft
	LB = m.G1
	if LB == 1 {
		hK = hF
		hL = bH
		hM = hG
		hN = hH
		hO = 2
		goto u
	}
	dG = LA
	goto lo
lp:
	mY = bH
	goto lq
lr:
	if mY != 0 {
		hJ = dG
		goto aq
	}
	if dG != 2 {
		hJ = dG
		goto aq
	}
	LE = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hI = LE
	goto ls
lt:
	m.StepsLeft = b - 1
	Fn1594(m, hI)
	a = m.M
	b = m.StepsLeft
	LG = m.G1
	if LG == 1 {
		hK = hI
		hL = mY
		hM = hG
		hN = hH
		hO = 3
		goto u
	}
	goto lu
lv:
	base.Wasm_trap_unreachable()
	for {
	}
lw:
	m.G0 = aV + 16
	if hJ == 2 {
		goto lB
	}
	tl = hJ
lC:
	tm = tl
	goto ar
lB:
	tl = 1
	goto lC
fw:
	m.StepsLeft = b - 1
	LU = Fn2883(m, c, dD, hP)
	a = m.M
	b = m.StepsLeft
	LV = m.G1
	if LV == 1 {
		e = dD
		f = hP
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 33
		goto a
	}
	tn = LU
	goto fx
fz:
	dH = to
	goto fA
fB:
	if dH != 0 {
		tC = dH
		m6 = mZ
		goto fN
	}
	LY = *(*int32)(unsafe.Add(a, _consts[26]))
	hQ = LY
	goto fC
fD:
	tp = LZ
	goto fE
fF:
	m0 = dH
	m1 = hQ
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L0 = m.G1
	if base.B2i32(L0 == 0)|base.B2i32(d == 34) != 0 {
		goto lE
	}
	bJ = m1
lF:
	L9 = m.G1
	if L9 == 0 {
		goto lG
	}
	tr = m0
lH:
	m2 = tr
	dI = bJ
	goto fG
lE:
	m.StepsLeft = b - 1
	L2 = Fn5582(m, 16875406, 3)
	a = m.M
	b = m.StepsLeft
	L6 = m.G1
	if L6 == 1 {
		e = m0
		f = m1
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 34
		goto a
	}
	bJ = L2
	goto lF
lG:
	*(*int32)(unsafe.Add(a, _consts[26])) = bJ
	tq = base.B2i32(bJ == 0)
	if bJ == 0 {
		m0 = tq
		m1 = bJ
		goto lD
	}
	tr = tq
	goto lH
fH:
	m.StepsLeft = b - 1
	Mb = Fn5587(m, dI)
	a = m.M
	b = m.StepsLeft
	Mc = m.G1
	if Mc == 1 {
		e = m2
		f = dI
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 35
		goto a
	}
	dJ = Mb
	goto fI
fJ:
	dK = 0
	Me = m.G1
	if Me == 2 {
		goto lI
	}
	m3 = x
	bL = 10
	hR = dK
	ts = dK
	hS = dK
	hT = dK
lJ:
	Mp = m.G1
	if Mp == 2 {
		goto lK
	}
	dL = dK
lL:
	Mw = m.G1
	if Mw == 0 {
		goto lM
	}
	hV = m3
	aW = ts
lN:
	My = m.G1
	tt = 0
	if base.B2i32(My == tt)|base.B2i32(dL == tt) != 0 {
		goto lO
	}
	tu = hV
lP:
	MB = m.G1
	if MB == 0 {
		goto lQ
	}
	hW = tu
lR:
	MD = m.G1
	if base.B2i32(MD == 0)|base.B2i32(dL == 1) != 0 {
		goto lS
	}
lT:
	MF = m.G1
	if MF == 0 {
		goto lU
	}
	hX = hW
	hY = hS
	hZ = hT
lV:
	MJ = m.G1
	if base.B2i32(MJ == 0)|base.B2i32(dL == 2) != 0 {
		goto lW
	}
	dM = hX
lX:
	MM = m.G1
	if MM != 0 {
		goto lY
	}
	m5 = base.B2i32(hR == 0)
lZ:
	MN = m.G1
	if MN == 0 {
		goto l0
	}
	h0 = dM
l1:
	MP = m.G1
	if base.B2i32(MP == 0)|base.B2i32(dL == 3) != 0 {
		goto l2
	}
l3:
	MR = m.G1
	if MR == 0 {
		goto l4
	}
	h1 = h0
as:
	MS = m.G1
	if MS == 0 {
		goto l5
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	M2 = m.G1
	if M2 == 1 {
		e = dJ
		f = dI
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 36
		goto a
	}
	h7 = tA
	goto fK
lI:
	Mf = m.G2
	Mg = m.G2
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	*(*int32)(unsafe.Add(a, uint32(Mf))) = Mh - 24
	Mi = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(Mi)))
	Mj = *(*int32)(unsafe.Add(a, uint32(bK)))
	Mk = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	Ml = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Mm = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	Mn = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	Mo = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m3 = Mj
	bL = Mo
	hR = Mk
	ts = Ml
	hS = Mm
	hT = Mn
	goto lJ
v:
	MT = m.G2
	MU = *(*int32)(unsafe.Add(a, uint32(MT)))
	*(*int32)(unsafe.Add(a, uint32(MU))) = h6
	MV = m.G2
	MW = m.G2
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	*(*int32)(unsafe.Add(a, uint32(MV))) = MX + 4
	MY = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(MY)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = h2
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = h3
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = h4
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = h5
	MZ = m.G2
	M0 = m.G2
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)))
	*(*int32)(unsafe.Add(a, uint32(MZ))) = M1 + 24
	tA = 0
	goto at
lK:
	Mq = m.G2
	Mr = m.G2
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = Ms - 4
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)))
	dL = Mv
	goto lL
lM:
	Mx = m.G0
	hU = Mx - 16
	m.G0 = hU
	*(*int32)(unsafe.Add(a, uint32(hU)+12)) = m3
	hV = hU + 12
	aW = hU
	goto lN
lO:
	m.StepsLeft = b - 1
	Mz = Fn5289(m, hV)
	a = m.M
	b = m.StepsLeft
	MA = m.G1
	if MA == 1 {
		h2 = hV
		h3 = bL
		h4 = hS
		h5 = hT
		h6 = 0
		goto v
	}
	tu = Mz
	goto lP
lQ:
	MC = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	hW = MC
	goto lR
lS:
	m.StepsLeft = b - 1
	Fn5293(m, hW)
	a = m.M
	b = m.StepsLeft
	tv = 1
	ME = m.G1
	if ME == tv {
		h2 = hW
		h3 = bL
		h4 = hS
		h5 = hT
		h6 = tv
		goto v
	}
	goto lT
lU:
	m4 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	tw = m4 + 12
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+1)))
	if MG&32 != 0 {
		goto l6
	}
	tx = tw
l7:
	if hR != 0 {
		goto l8
	}
	ty = aW + 8
l9:
	MI = *(*int32)(unsafe.Add(a, uint32(m4+8)))
	hX = MI
	hY = tx
	hZ = ty
	goto lV
l6:
	MH = *(*int32)(unsafe.Add(a, uint32(tw)))
	tx = MH
	goto l7
l8:
	ty = 0
	goto l9
lW:
	m.StepsLeft = b - 1
	MK = Fn1589(m, hY, hX, hZ, 0, bL, 7)
	a = m.M
	b = m.StepsLeft
	ML = m.G1
	if ML == 1 {
		h2 = hX
		h3 = bL
		h4 = hY
		h5 = hZ
		h6 = 2
		goto v
	}
	dM = MK
	goto lX
lY:
	m5 = bL
	goto lZ
l0:
	if m5 != 0 {
		h1 = dM
		goto as
	}
	if dM != 2 {
		h1 = dM
		goto as
	}
	MO = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	h0 = MO
	goto l1
l2:
	m.StepsLeft = b - 1
	Fn1594(m, h0)
	a = m.M
	b = m.StepsLeft
	MQ = m.G1
	if MQ == 1 {
		h2 = h0
		h3 = m5
		h4 = hY
		h5 = hZ
		h6 = 3
		goto v
	}
	goto l3
l4:
	base.Wasm_trap_unreachable()
	for {
	}
l5:
	m.G0 = aW + 16
	if h1 == 2 {
		goto ma
	}
	tz = h1
mb:
	tA = tz
	goto at
ma:
	tz = 1
	goto mb
fL:
	m.StepsLeft = b - 1
	M4 = Fn2883(m, c, dJ, h7)
	a = m.M
	b = m.StepsLeft
	M5 = m.G1
	if M5 == 1 {
		e = dJ
		f = h7
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 37
		goto a
	}
	tB = M4
	goto fM
fO:
	dN = tC
	goto fP
fQ:
	if dN != 0 {
		tY = dN
		nf = m6
		goto f2
	}
	M8 = *(*int32)(unsafe.Add(a, _consts[27]))
	h8 = M8
	goto fR
fS:
	tD = M9
	goto fT
fU:
	m7 = dN
	m8 = h8
mc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Na = m.G1
	if base.B2i32(Na == 0)|base.B2i32(d == 38) != 0 {
		goto md
	}
	bN = m8
me:
	Nd = m.G1
	if Nd == 0 {
		goto mf
	}
	tF = m7
mg:
	m9 = tF
	dO = bN
	goto fV
md:
	m.StepsLeft = b - 1
	Nb = Fn5582(m, 16823271, 12)
	a = m.M
	b = m.StepsLeft
	Nc = m.G1
	if Nc == 1 {
		e = m7
		f = m8
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 38
		goto a
	}
	bN = Nb
	goto me
mf:
	*(*int32)(unsafe.Add(a, _consts[27])) = bN
	tE = base.B2i32(bN == 0)
	if bN == 0 {
		m7 = tE
		m8 = bN
		goto mc
	}
	tF = tE
	goto mg
fW:
	m.StepsLeft = b - 1
	Nf = Fn5587(m, dO)
	a = m.M
	b = m.StepsLeft
	Ng = m.G1
	if Ng == 1 {
		e = m9
		f = dO
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 39
		goto a
	}
	dP = Nf
	goto fX
fY:
	dQ = 0
	Ni = m.G1
	if Ni == 2 {
		goto mh
	}
	bO = y
	tG = dQ
	tH = dQ
	na = dQ
	h9 = dQ
mi:
	Ns = m.G1
	if Ns == 2 {
		goto mj
	}
	bP = dQ
mk:
	Nz = m.G1
	if Nz == 0 {
		goto ml
	}
	nb = tG
	dS = tH
mm:
	NA = m.G1
	tK = 0
	if base.B2i32(NA == tK)|base.B2i32(bP == tK) != 0 {
		goto mn
	}
	bQ = na
mo:
	ND = m.G1
	if ND == 0 {
		goto mp
	}
	ia = nb
mq:
	NF = m.G1
	if ia != 0 {
		goto mr
	}
	tM = 1
ms:
	if tM != 0 {
		goto mt
	}
	bS = ia
	dT = h9
mu:
	NK = m.G1
	if NK != 0 {
		goto mv
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	dU = tQ
	tR = base.B2i32(tQ+1073741824 < 0)
mw:
	NL = m.G1
	if tR|NL == 0 {
		goto mx
	}
	NM = m.G1
	if base.B2i32(NM == 0)|base.B2i32(bP == 2) != 0 {
		goto my
	}
	tT = dU
mz:
	ib = tT
mA:
	NP = m.G1
	if NP == 0 {
		goto mB
	}
mC:
	NQ = m.G1
	if base.B2i32(NQ == 0)|base.B2i32(bP == 3) != 0 {
		goto mD
	}
	ne = ib
mE:
	NT = m.G1
	if base.B2i32(NT == 0)|base.B2i32(bP == 4) != 0 {
		goto mF
	}
	tV = bS
mG:
	NW = m.G1
	if NW == 0 {
		goto mH
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	N6 = m.G1
	if N6 == 1 {
		e = dP
		f = dO
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 40
		goto a
	}
	ic = tW
	goto fZ
mh:
	Nj = m.G2
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(Nj))) = Nl - 20
	Nm = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(Nm)))
	Nn = *(*int32)(unsafe.Add(a, uint32(dR)))
	No = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	Np = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	Nq = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	Nr = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bO = Nn
	tG = Nr
	tH = No
	na = Np
	h9 = Nq
	goto mi
f:
	NX = m.G2
	NY = *(*int32)(unsafe.Add(a, uint32(NX)))
	*(*int32)(unsafe.Add(a, uint32(NY))) = dZ
	NZ = m.G2
	N0 = m.G2
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)))
	*(*int32)(unsafe.Add(a, uint32(NZ))) = N1 + 4
	N2 = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(N2)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = dV
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(d0)+16)) = dY
	N3 = m.G2
	N4 = m.G2
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	*(*int32)(unsafe.Add(a, uint32(N3))) = N5 + 20
	tW = 0
	goto au
mj:
	Nt = m.G2
	Nu = m.G2
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)))
	*(*int32)(unsafe.Add(a, uint32(Nt))) = Nv - 4
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)))
	bP = Ny
	goto mk
ml:
	tI = m.G0
	tJ = tI - 16
	m.G0 = tJ
	nb = tI
	dS = tJ
	goto mm
mn:
	tL = 0
	m.StepsLeft = b - 1
	NB = Fn1595(m, bO, 10, tL)
	a = m.M
	b = m.StepsLeft
	NC = m.G1
	if NC == 1 {
		dV = bO
		dW = nb
		dX = na
		dY = h9
		dZ = tL
		goto f
	}
	bQ = NB
	goto mo
mp:
	NE = *(*int32)(unsafe.Add(a, _consts[28]))
	ia = NE
	goto mq
mr:
	tM = NF
	goto ms
mt:
	nc = ia
	nd = h9
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NG = m.G1
	if base.B2i32(NG == 0)|base.B2i32(bP == 1) != 0 {
		goto mJ
	}
	bR = nc
mK:
	NJ = m.G1
	if NJ == 0 {
		goto mL
	}
	tP = nd
mM:
	bS = bR
	dT = tP
	goto mu
mJ:
	m.StepsLeft = b - 1
	NH = Fn5582(m, 16915466, 2)
	a = m.M
	b = m.StepsLeft
	tN = 1
	NI = m.G1
	if NI == tN {
		dV = bO
		dW = nc
		dX = bQ
		dY = nd
		dZ = tN
		goto f
	}
	bR = NH
	goto mK
mL:
	*(*int32)(unsafe.Add(a, _consts[28])) = bR
	tO = base.B2i32(bR == 0)
	if bR == 0 {
		nc = bR
		nd = tO
		goto mI
	}
	tP = tO
	goto mM
mv:
	dU = bO
	tR = dT
	goto mw
mx:
	tS = 1
	ib = dU<<(uint(tS)%32) | tS
	goto mA
my:
	m.StepsLeft = b - 1
	NN = Fn1576(m, dU)
	a = m.M
	b = m.StepsLeft
	NO = m.G1
	if NO == 1 {
		dV = dU
		dW = bS
		dX = bQ
		dY = dT
		dZ = 2
		goto f
	}
	tT = NN
	goto mz
mB:
	*(*int32)(unsafe.Add(a, uint32(dS))) = ib
	goto mC
mD:
	tU = 1
	m.StepsLeft = b - 1
	NR = Fn6295(m, 21, bS, tU, dS)
	a = m.M
	b = m.StepsLeft
	NS = m.G1
	if NS == tU {
		dV = ib
		dW = bS
		dX = bQ
		dY = dT
		dZ = 3
		goto f
	}
	ne = NR
	goto mE
mF:
	m.StepsLeft = b - 1
	NU = Fn4762(m, bQ, ne)
	a = m.M
	b = m.StepsLeft
	NV = m.G1
	if NV == 1 {
		dV = ne
		dW = bS
		dX = bQ
		dY = dT
		dZ = 4
		goto f
	}
	tV = NU
	goto mG
mH:
	m.G0 = dS + 16
	tW = tV
	goto au
f0:
	m.StepsLeft = b - 1
	N8 = Fn2883(m, c, dP, ic)
	a = m.M
	b = m.StepsLeft
	N9 = m.G1
	if N9 == 1 {
		e = dP
		f = ic
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 41
		goto a
	}
	tX = N8
	goto f1
f3:
	tZ = base.B2i32(z == 2)
	if z == 2 {
		fh = tZ
		fi = nf
		fj = z
		fk = u
		fl = v
		fm = w
		fn = B
		fo = x
		fp = y
		goto h
	}
	Ob = *(*int32)(unsafe.Add(a, _consts[29]))
	ng = tZ
	id = Ob
	goto f4
f5:
	t0 = Oc
	goto f6
f7:
	nh = ng
	ni = id
mN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Od = m.G1
	if base.B2i32(Od == 0)|base.B2i32(d == 42) != 0 {
		goto mO
	}
	bT = ni
mP:
	Og = m.G1
	if Og == 0 {
		goto mQ
	}
	t2 = nh
mR:
	nj = t2
	d1 = bT
	goto f8
mO:
	m.StepsLeft = b - 1
	Oe = Fn5582(m, 16850402, 4)
	a = m.M
	b = m.StepsLeft
	Of = m.G1
	if Of == 1 {
		e = nh
		f = ni
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 42
		goto a
	}
	bT = Oe
	goto mP
mQ:
	*(*int32)(unsafe.Add(a, _consts[29])) = bT
	t1 = base.B2i32(bT == 0)
	if bT == 0 {
		nh = t1
		ni = bT
		goto mN
	}
	t2 = t1
	goto mR
f9:
	m.StepsLeft = b - 1
	Oi = Fn5587(m, d1)
	a = m.M
	b = m.StepsLeft
	Oj = m.G1
	if Oj == 1 {
		e = nj
		f = d1
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 43
		goto a
	}
	ie = Oi
	goto ga
gb:
	m.StepsLeft = b - 1
	Ol = Fn2883(m, c, ie, z)
	a = m.M
	b = m.StepsLeft
	Om = m.G1
	if Om == 1 {
		e = ie
		f = d1
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 44
		goto a
	}
	nk = Ol
	goto gc
gd:
	nl = *(*int32)(unsafe.Add(a, _consts[30]))
	if nl != 0 {
		a7 = nk
		aE = nl
		ai = z
		aF = u
		aG = v
		aH = w
		aI = B
		aJ = x
		aK = y
		goto e
	}
	t3 = nl
	goto ge
gg:
	m.StepsLeft = b - 1
	Op = Fn5582(m, 16791126, 6)
	a = m.M
	b = m.StepsLeft
	Oq = m.G1
	if Oq == 1 {
		e = nm
		f = nn
		g = z
		h = c
		i = u
		j = v
		k = w
		l = B
		n = x
		o = y
		p = 45
		goto a
	}
	aX = Op
	goto gh
gi:
	*(*int32)(unsafe.Add(a, _consts[30])) = aX
	t4 = base.B2i32(aX == 0)
	if aX == 0 {
		nm = t4
		nn = aX
		goto gf
	}
	no = t4
	goto gj
bx:
	t7 = *(*int32)(unsafe.Add(a, _consts[31]))
	bV = base.B2i32(t7 != 2)
	ig = t7
	goto by
bz:
	t8 = Ou
	goto bA
bB:
	Ov = m.G1
	if base.B2i32(Ov == 0)|base.B2i32(d == 46) != 0 {
		goto mS
	}
	aY = ig
mT:
	Oy = m.G1
	if base.B2i32(Oy == 0)|base.B2i32(d == 47) != 0 {
		goto mU
	}
	np = bV
mV:
	OB = m.G1
	if base.B2i32(OB == 0)|base.B2i32(d == 48) != 0 {
		goto mW
	}
mX:
	Pf = m.G1
	if Pf == 0 {
		goto mY
	}
mZ:
	un = np
	d2 = aY
	goto bC
mS:
	t9 = 1
	m.StepsLeft = b - 1
	Ow = Fn4824(m, 17137984, 65, t9)
	a = m.M
	b = m.StepsLeft
	Ox = m.G1
	if Ox == t9 {
		e = X
		f = bV
		g = ig
		h = c
		i = bU
		j = as
		k = ad
		l = q
		n = r
		o = s
		p = 46
		goto a
	}
	aY = Ow
	goto mT
mU:
	m.StepsLeft = b - 1
	Oz = Fn4038(m, aY)
	a = m.M
	b = m.StepsLeft
	OA = m.G1
	if OA == 1 {
		e = X
		f = bV
		g = aY
		h = c
		i = bU
		j = as
		k = ad
		l = q
		n = r
		o = s
		p = 47
		goto a
	}
	np = Oz
	goto mV
mW:
	nq = 0
	OC = m.G1
	if OC == 2 {
		goto m0
	}
	ae = aY
	ua = nq
	ub = nq
m1:
	OK = m.G1
	if OK == 2 {
		goto m2
	}
	ns = nq
m3:
	OR = m.G1
	if OR == 0 {
		goto m4
	}
	ih = ua
	ii = ub
m5:
	OX = m.G1
	ud = 0
	if base.B2i32(OX == ud)|base.B2i32(ns == ud) != 0 {
		goto m6
	}
	ij = ih
m7:
	O0 = m.G1
	if O0 == 0 {
		goto m8
	}
	uh = ij
	ui = ii
m9:
	O3 = m.G1
	if base.B2i32(O3 == 0)|base.B2i32(ns == 1) != 0 {
		goto na
	}
c:
	Pe = m.G1
	if Pe == 1 {
		e = X
		f = np
		g = aY
		h = c
		i = bU
		j = as
		k = ad
		l = q
		n = r
		o = s
		p = 48
		goto a
	}
	goto mX
m0:
	OD = m.G2
	OE = m.G2
	OF = *(*int32)(unsafe.Add(a, uint32(OE)))
	*(*int32)(unsafe.Add(a, uint32(OD))) = OF - 12
	OG = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(OG)))
	OH = *(*int32)(unsafe.Add(a, uint32(nr)))
	OI = *(*int32)(unsafe.Add(a, uint32(nr)+8))
	OJ = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	ae = OH
	ua = OJ
	ub = OI
	goto m1
av:
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O6))) = um
	O7 = m.G2
	O8 = m.G2
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	*(*int32)(unsafe.Add(a, uint32(O7))) = O9 + 4
	Pa = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(Pa)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ae
	*(*int32)(unsafe.Add(a, uint32(nx)+4)) = uk
	*(*int32)(unsafe.Add(a, uint32(nx)+8)) = ul
	Pb = m.G2
	Pc = m.G2
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)))
	*(*int32)(unsafe.Add(a, uint32(Pb))) = Pd + 12
	goto c
m2:
	OL = m.G2
	OM = m.G2
	ON = *(*int32)(unsafe.Add(a, uint32(OM)))
	*(*int32)(unsafe.Add(a, uint32(OL))) = ON - 4
	OO = m.G2
	OP = *(*int32)(unsafe.Add(a, uint32(OO)))
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)))
	ns = OQ
	goto m3
m4:
	OS = *(*int32)(unsafe.Add(a, _consts[19]))
	nt = *(*int32)(unsafe.Add(a, uint32(OS+552)))
	OT = *(*int32)(unsafe.Add(a, uint32(nt+444)))
	if uint32(ae) < uint32(OT) {
		goto c
	}
	OU = base.I32_rem_u_s(ae, int32(20))
	if OU != 0 {
		goto c
	}
	OV = *(*int32)(unsafe.Add(a, uint32(nt+448)))
	if uint32(OV) < uint32(ae) {
		goto c
	}
	nu = *(*int32)(unsafe.Add(a, uint32(nt+432)))
	if nu != 0 {
		goto nb
	}
	uc = 0
nc:
	ih = uc
	ii = nu + 8
	goto m5
nb:
	OW = *(*int32)(unsafe.Add(a, uint32(nu)))
	uc = OW
	goto nc
m6:
	m.StepsLeft = b - 1
	OY = Fn7274(m, ae, ii, ih, 4, 1822)
	a = m.M
	b = m.StepsLeft
	OZ = m.G1
	if OZ == 1 {
		uk = ih
		ul = ii
		um = 0
		goto av
	}
	ij = OY
	goto m7
m8:
	if ij == 0 {
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik == 0 {
		goto c
	}
	ue = int32(*(*uint16)(unsafe.Add(a, uint32(ik+2))))
	if ue == 0 {
		goto c
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ik+28)))
	if uint32(ae) < uint32(uf) {
		goto c
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(ik))))
	if uint32(uf+nv*ue) <= uint32(ae) {
		goto c
	}
	ug = 65532
	nw = ae & ug
	O1 = base.I32_rem_u_s(nw, int32(20))
	O2 = base.I32_rem_u_s((nw-O1)&ug, nv)
	if O2 != 0 {
		goto c
	}
	uh = nv
	ui = nw
	goto m9
na:
	m.StepsLeft = b - 1
	Fn6386(m, ae)
	a = m.M
	b = m.StepsLeft
	uj = 1
	O4 = m.G1
	if O4 == uj {
		uk = uh
		ul = ui
		um = uj
		goto av
	}
	goto c
mY:
	*(*int32)(unsafe.Add(a, _consts[31])) = aY
	goto mZ
bD:
	Ph = *(*int32)(unsafe.Add(a, _consts[20]))
	il = Ph
	goto bE
bF:
	uo = Pi
	goto bG
bH:
	ny = il
	nz = bU
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pj = m.G1
	if base.B2i32(Pj == 0)|base.B2i32(d == 49) != 0 {
		goto ne
	}
	bW = ny
nf:
	Pm = m.G1
	if Pm == 0 {
		goto ng
	}
	uq = nz
nh:
	im = bW
	ur = uq
	goto bI
ne:
	m.StepsLeft = b - 1
	Pk = Fn5582(m, 16836815, 5)
	a = m.M
	b = m.StepsLeft
	Pl = m.G1
	if Pl == 1 {
		e = X
		f = ny
		g = d2
		h = c
		i = nz
		j = as
		k = ad
		l = q
		n = r
		o = s
		p = 49
		goto a
	}
	bW = Pk
	goto nf
ng:
	*(*int32)(unsafe.Add(a, _consts[20])) = bW
	up = base.B2i32(bW == 0)
	if bW == 0 {
		ny = bW
		nz = up
		goto nd
	}
	uq = up
	goto nh
bJ:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = X
	at = aj + 16
	goto bK
bL:
	us = 1
	m.StepsLeft = b - 1
	Pp = Fn6295(m, d2, im, us, at)
	a = m.M
	b = m.StepsLeft
	Pq = m.G1
	if Pq == us {
		e = X
		f = im
		g = d2
		h = c
		i = at
		j = as
		k = ad
		l = q
		n = r
		o = s
		p = 50
		goto a
	}
	A = Pp
	goto bM
bN:
	au = d2
	goto bO
bP:
	ut = Pr
	goto bQ
bR:
	Pt = m.G1
	if base.B2i32(Pt == 0)|base.B2i32(d == 51) != 0 {
		goto ni
	}
	af = as
nj:
	P9 = m.G1
	if base.B2i32(P9 == 0)|base.B2i32(d == 52) != 0 {
		goto nk
	}
	E = ad
nl:
	QP = m.G1
	if base.B2i32(QP == 0)|base.B2i32(d == 53) != 0 {
		goto nm
	}
	L = X
nn:
	Rv = m.G1
	if base.B2i32(Rv == 0)|base.B2i32(d == 54) != 0 {
		goto no
	}
	F = at
np:
	Sb = m.G1
	if base.B2i32(Sb == 0)|base.B2i32(d == 55) != 0 {
		goto nq
	}
	G = au
nr:
	SR = m.G1
	if SR == 0 {
		goto ns
	}
	iR = A
nt:
	ST = m.G1
	if iR != 0 {
		goto nu
	}
	vI = 1
nv:
	if vI != 0 {
		goto nw
	}
	iS = iR
nx:
	SY = m.G1
	if base.B2i32(SY == 0)|base.B2i32(d == 57) != 0 {
		goto ny
	}
	ej = iS
nz:
	S1 = m.G1
	if base.B2i32(S1 == 0)|base.B2i32(d == 58) != 0 {
		goto nA
	}
	en = af
nB:
	TR = m.G1
	if base.B2i32(TR == 0)|base.B2i32(d == 59) != 0 {
		goto nC
	}
	vS = ej
nD:
	TU = m.G1
	if TU == 0 {
		goto nE
	}
	i9 = vS
nF:
	TW = m.G1
	if i9 != 0 {
		goto nG
	}
	vT = 1
nH:
	if vT != 0 {
		goto nI
	}
	ja = i9
	jb = en
nJ:
	T1 = m.G1
	if base.B2i32(T1 == 0)|base.B2i32(d == 61) != 0 {
		goto nK
	}
	eo = ja
nL:
	T4 = m.G1
	if base.B2i32(T4 == 0)|base.B2i32(d == 62) != 0 {
		goto nM
	}
	ce = jb
nN:
	UU = m.G1
	if base.B2i32(UU == 0)|base.B2i32(d == 63) != 0 {
		goto nO
	}
	v5 = eo
nP:
	UX = m.G1
	if UX != 0 {
		goto nQ
	}
	js = base.B2i32(L == 2)
nR:
	UY = m.G1
	if UY == 0 {
		goto nS
	}
	jt = js
nT:
	U0 = m.G1
	if jt != 0 {
		goto nU
	}
	v6 = 1
nV:
	if v6 != 0 {
		goto nW
	}
	ju = jt
	es = ce
nX:
	U5 = m.G1
	if base.B2i32(U5 == 0)|base.B2i32(d == 65) != 0 {
		goto nY
	}
	et = ju
nZ:
	U8 = m.G1
	if base.B2i32(U8 == 0)|base.B2i32(d == 66) != 0 {
		goto n0
	}
	jL = L
n1:
	VY = m.G1
	if base.B2i32(VY == 0)|base.B2i32(d == 67) != 0 {
		goto n2
	}
	wi = jL
n3:
	wj = wi
	oi = et
	S = es
n4:
	V1 = m.G1
	if V1 != 0 {
		goto n5
	}
	ex = base.B2i32(F == 2)
n6:
	V2 = m.G1
	if V2 == 0 {
		goto n7
	}
	jM = oi
n8:
	V4 = m.G1
	if jM != 0 {
		goto n9
	}
	wk = 1
oa:
	if wk != 0 {
		goto ob
	}
	ol = ex
	ey = jM
oc:
	V9 = m.G1
	if base.B2i32(V9 == 0)|base.B2i32(d == 69) != 0 {
		goto od
	}
	ez = ol
oe:
	Wc = m.G1
	if base.B2i32(Wc == 0)|base.B2i32(d == 70) != 0 {
		goto of
	}
	jQ = ey
og:
	W2 = m.G1
	if base.B2i32(W2 == 0)|base.B2i32(d == 71) != 0 {
		goto oh
	}
	wE = ez
oi:
	wF = wE
	or = jQ
oj:
	W5 = m.G1
	if W5 == 0 {
		goto ok
	}
	os = wF
	jR = or
ol:
	W7 = m.G1
	if jR != 0 {
		goto om
	}
	wH = 1
on:
	if wH != 0 {
		goto oo
	}
	ov = os
	eL = jR
op:
	Xc = m.G1
	if base.B2i32(Xc == 0)|base.B2i32(d == 73) != 0 {
		goto oq
	}
	jS = ov
or:
	Xf = m.G1
	if base.B2i32(Xf == 0)|base.B2i32(d == 74) != 0 {
		goto os
	}
	ow = jS
ot:
	Xi = m.G1
	if Xi == 0 {
		goto ou
	}
	wK = eL
ov:
	oy = ow
	oz = wK
ow:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xj = m.G1
	if base.B2i32(Xj == 0)|base.B2i32(d == 75) != 0 {
		goto ox
	}
	a2 = oz
oy:
	Xm = m.G1
	if Xm == 0 {
		goto oz
	}
	oA = oy
oA:
	Xn = m.G1
	if Xn == 0 {
		a7 = oA
		aE = a2
		ai = G
		aF = F
		aG = S
		aH = E
		aI = q
		aJ = r
		aK = s
		goto e
	}
	aM = oA
	wM = a2
	wN = G
	cq = F
	Z = S
	D = E
	goto bS
ni:
	nA = 0
	Pu = m.G1
	if Pu == 2 {
		goto oB
	}
	av = 1
	uu = nA
	uv = nA
oC:
	PC = m.G1
	if PC == 2 {
		goto oD
	}
	nC = nA
oE:
	PJ = m.G1
	if PJ == 0 {
		goto oF
	}
	bX = uu
	d3 = uv
oG:
	PK = m.G1
	if PK == 0 {
		goto oH
	}
	iq = av
	ir = bX
	is = d3
oI:
	PQ = m.G1
	uy = 0
	if base.B2i32(PQ == uy)|base.B2i32(nC == uy) != 0 {
		goto oJ
	}
	uz = ir
oK:
	d4 = iq
	bY = uz
	d5 = is
w:
	PT = m.G1
	if PT == 0 {
		goto oL
	}
	uA = d4
	uB = bY
	uC = d5
oM:
	PU = m.G1
	if PU == 0 {
		goto oN
	}
	nE = uA
oO:
	PW = m.G1
	if base.B2i32(PW == 0)|base.B2i32(nC == 1) != 0 {
		goto oP
	}
oQ:
	PY = m.G1
	if PY == 0 {
		goto oR
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	P8 = m.G1
	if P8 == 1 {
		e = X
		f = A
		g = au
		h = c
		i = at
		j = as
		k = ad
		l = q
		n = r
		o = s
		p = 51
		goto a
	}
	af = uI
	goto nj
oB:
	Pv = m.G2
	Pw = m.G2
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)))
	*(*int32)(unsafe.Add(a, uint32(Pv))) = Px - 12
	Py = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(Py)))
	Pz = *(*int32)(unsafe.Add(a, uint32(nB)))
	PA = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	PB = *(*int32)(unsafe.Add(a, uint32(nB)+8))
	av = Pz
	uu = PB
	uv = PA
	goto oC
ax:
	PZ = m.G2
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)))
	*(*int32)(unsafe.Add(a, uint32(P0))) = uH
	P1 = m.G2
	P2 = m.G2
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)))
	*(*int32)(unsafe.Add(a, uint32(P1))) = P3 + 4
	P4 = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(P4)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = uE
	*(*int32)(unsafe.Add(a, uint32(nF)+4)) = uG
	*(*int32)(unsafe.Add(a, uint32(nF)+8)) = uF
	P5 = m.G2
	P6 = m.G2
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)))
	*(*int32)(unsafe.Add(a, uint32(P5))) = P7 + 12
	uI = 0
	goto aw
oD:
	PD = m.G2
	PE = m.G2
	PF = *(*int32)(unsafe.Add(a, uint32(PE)))
	*(*int32)(unsafe.Add(a, uint32(PD))) = PF - 4
	PG = m.G2
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	PI = *(*int32)(unsafe.Add(a, uint32(PH)))
	nC = PI
	goto oE
oF:
	uw = 2
	bX = uw
	d3 = base.B2i32(A == uw)
	goto oG
oH:
	if d3 != 0 {
		d4 = av
		bY = bX
		d5 = d3
		goto w
	}
	PL = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if PL == 0 {
		uA = av
		uB = bX
		uC = d3
		goto oM
	}
	in = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if in <= av {
		d4 = av
		bY = bX
		d5 = in
		goto w
	}
	if av < 0 {
		goto oS
	}
	io = av
oT:
	ux = 2
	PM = *(*int32)(unsafe.Add(a, uint32(A+24)))
	ip = *(*int32)(unsafe.Add(a, uint32(PM+io<<(uint(ux)%32))))
	if ip == -1 {
		d4 = io
		bY = ux
		d5 = ip
		goto w
	}
	PN = *(*int32)(unsafe.Add(a, uint32(A+8)))
	PO = *(*int32)(unsafe.Add(a, uint32(A+28)))
	PP = *(*int32)(unsafe.Add(a, uint32(PO+io<<2)))
	iq = PP - ip
	ir = PN
	is = ip
	goto oI
oS:
	nD = av + in
	if nD <= 0 {
		d4 = nD
		bY = bX
		d5 = in
		goto w
	}
	io = nD
	goto oT
oJ:
	m.StepsLeft = b - 1
	PR = Fn5304(m, ir, is, iq)
	a = m.M
	b = m.StepsLeft
	PS = m.G1
	if PS == 1 {
		uE = iq
		uF = ir
		uG = is
		uH = 0
		goto ax
	}
	uz = PR
	goto oK
oL:
	uI = bY
	goto aw
oN:
	PV = *(*int32)(unsafe.Add(a, _consts[17]))
	nE = PV
	goto oO
oP:
	m.StepsLeft = b - 1
	Fn2311(m, nE, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	uD = 1
	PX = m.G1
	if PX == uD {
		uE = nE
		uF = uB
		uG = uC
		uH = uD
		goto ax
	}
	goto oQ
oR:
	base.Wasm_trap_unreachable()
	for {
	}
nk:
	uJ = 2
	nG = 0
	Qa = m.G1
	if Qa == uJ {
		goto oU
	}
	aw = uJ
	uK = nG
	uL = nG
oV:
	Qi = m.G1
	if Qi == 2 {
		goto oW
	}
	nI = nG
oX:
	Qp = m.G1
	if Qp == 0 {
		goto oY
	}
	bZ = uK
	d6 = uL
oZ:
	Qq = m.G1
	if Qq == 0 {
		goto o0
	}
	iw = aw
	ix = bZ
	iy = d6
o1:
	Qw = m.G1
	uO = 0
	if base.B2i32(Qw == uO)|base.B2i32(nI == uO) != 0 {
		goto o2
	}
	uP = ix
o3:
	d7 = iw
	b0 = uP
	d8 = iy
x:
	Qz = m.G1
	if Qz == 0 {
		goto o4
	}
	uQ = d7
	uR = b0
	uS = d8
o5:
	QA = m.G1
	if QA == 0 {
		goto o6
	}
	nK = uQ
o7:
	QC = m.G1
	if base.B2i32(QC == 0)|base.B2i32(nI == 1) != 0 {
		goto o8
	}
o9:
	QE = m.G1
	if QE == 0 {
		goto pa
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	QO = m.G1
	if QO == 1 {
		e = X
		f = A
		g = au
		h = c
		i = at
		j = af
		k = ad
		l = q
		n = r
		o = s
		p = 52
		goto a
	}
	E = uY
	goto nl
oU:
	Qb = m.G2
	Qc = m.G2
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)))
	*(*int32)(unsafe.Add(a, uint32(Qb))) = Qd - 12
	Qe = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(Qe)))
	Qf = *(*int32)(unsafe.Add(a, uint32(nH)))
	Qg = *(*int32)(unsafe.Add(a, uint32(nH)+4))
	Qh = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	aw = Qf
	uK = Qh
	uL = Qg
	goto oV
az:
	QF = m.G2
	QG = *(*int32)(unsafe.Add(a, uint32(QF)))
	*(*int32)(unsafe.Add(a, uint32(QG))) = uX
	QH = m.G2
	QI = m.G2
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)))
	*(*int32)(unsafe.Add(a, uint32(QH))) = QJ + 4
	QK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(QK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = uU
	*(*int32)(unsafe.Add(a, uint32(nL)+4)) = uW
	*(*int32)(unsafe.Add(a, uint32(nL)+8)) = uV
	QL = m.G2
	QM = m.G2
	QN = *(*int32)(unsafe.Add(a, uint32(QM)))
	*(*int32)(unsafe.Add(a, uint32(QL))) = QN + 12
	uY = 0
	goto ay
oW:
	Qj = m.G2
	Qk = m.G2
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)))
	*(*int32)(unsafe.Add(a, uint32(Qj))) = Ql - 4
	Qm = m.G2
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)))
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)))
	nI = Qo
	goto oX
oY:
	uM = 2
	bZ = uM
	d6 = base.B2i32(A == uM)
	goto oZ
o0:
	if d6 != 0 {
		d7 = aw
		b0 = bZ
		d8 = d6
		goto x
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if Qr == 0 {
		uQ = aw
		uR = bZ
		uS = d6
		goto o5
	}
	it = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if it <= aw {
		d7 = aw
		b0 = bZ
		d8 = it
		goto x
	}
	if aw < 0 {
		goto pb
	}
	iu = aw
pc:
	uN = 2
	Qs = *(*int32)(unsafe.Add(a, uint32(A+24)))
	iv = *(*int32)(unsafe.Add(a, uint32(Qs+iu<<(uint(uN)%32))))
	if iv == -1 {
		d7 = iu
		b0 = uN
		d8 = iv
		goto x
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(A+8)))
	Qu = *(*int32)(unsafe.Add(a, uint32(A+28)))
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu+iu<<2)))
	iw = Qv - iv
	ix = Qt
	iy = iv
	goto o1
pb:
	nJ = aw + it
	if nJ <= 0 {
		d7 = nJ
		b0 = bZ
		d8 = it
		goto x
	}
	iu = nJ
	goto pc
o2:
	m.StepsLeft = b - 1
	Qx = Fn5304(m, ix, iy, iw)
	a = m.M
	b = m.StepsLeft
	Qy = m.G1
	if Qy == 1 {
		uU = iw
		uV = ix
		uW = iy
		uX = 0
		goto az
	}
	uP = Qx
	goto o3
o4:
	uY = b0
	goto ay
o6:
	QB = *(*int32)(unsafe.Add(a, _consts[17]))
	nK = QB
	goto o7
o8:
	m.StepsLeft = b - 1
	Fn2311(m, nK, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	uT = 1
	QD = m.G1
	if QD == uT {
		uU = nK
		uV = uR
		uW = uS
		uX = uT
		goto az
	}
	goto o9
pa:
	base.Wasm_trap_unreachable()
	for {
	}
nm:
	nM = 0
	QQ = m.G1
	if QQ == 2 {
		goto pd
	}
	ax = 3
	uZ = nM
	u0 = nM
pe:
	QY = m.G1
	if QY == 2 {
		goto pf
	}
	nO = nM
pg:
	Q5 = m.G1
	if Q5 == 0 {
		goto ph
	}
	b1 = uZ
	d9 = u0
pi:
	Q6 = m.G1
	if Q6 == 0 {
		goto pj
	}
	iC = ax
	iD = b1
	iE = d9
pk:
	Rc = m.G1
	u3 = 0
	if base.B2i32(Rc == u3)|base.B2i32(nO == u3) != 0 {
		goto pl
	}
	u4 = iD
pm:
	ea = iC
	b2 = u4
	eb = iE
y:
	Rf = m.G1
	if Rf == 0 {
		goto pn
	}
	u5 = ea
	u6 = b2
	u7 = eb
po:
	Rg = m.G1
	if Rg == 0 {
		goto pp
	}
	nQ = u5
pq:
	Ri = m.G1
	if base.B2i32(Ri == 0)|base.B2i32(nO == 1) != 0 {
		goto pr
	}
ps:
	Rk = m.G1
	if Rk == 0 {
		goto pt
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Ru = m.G1
	if Ru == 1 {
		e = X
		f = A
		g = au
		h = c
		i = at
		j = af
		k = E
		l = q
		n = r
		o = s
		p = 53
		goto a
	}
	L = vd
	goto nn
pd:
	QR = m.G2
	QS = m.G2
	QT = *(*int32)(unsafe.Add(a, uint32(QS)))
	*(*int32)(unsafe.Add(a, uint32(QR))) = QT - 12
	QU = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(QU)))
	QV = *(*int32)(unsafe.Add(a, uint32(nN)))
	QW = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	QX = *(*int32)(unsafe.Add(a, uint32(nN)+8))
	ax = QV
	uZ = QX
	u0 = QW
	goto pe
aB:
	Rl = m.G2
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	*(*int32)(unsafe.Add(a, uint32(Rm))) = vc
	Rn = m.G2
	Ro = m.G2
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	*(*int32)(unsafe.Add(a, uint32(Rn))) = Rp + 4
	Rq = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(Rq)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = u9
	*(*int32)(unsafe.Add(a, uint32(nR)+4)) = vb
	*(*int32)(unsafe.Add(a, uint32(nR)+8)) = va
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt + 12
	vd = 0
	goto aA
pf:
	QZ = m.G2
	Q0 = m.G2
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)))
	*(*int32)(unsafe.Add(a, uint32(QZ))) = Q1 - 4
	Q2 = m.G2
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)))
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)))
	nO = Q4
	goto pg
ph:
	u1 = 2
	b1 = u1
	d9 = base.B2i32(A == u1)
	goto pi
pj:
	if d9 != 0 {
		ea = ax
		b2 = b1
		eb = d9
		goto y
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if Q7 == 0 {
		u5 = ax
		u6 = b1
		u7 = d9
		goto po
	}
	iz = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if iz <= ax {
		ea = ax
		b2 = b1
		eb = iz
		goto y
	}
	if ax < 0 {
		goto pu
	}
	iA = ax
pv:
	u2 = 2
	Q8 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	iB = *(*int32)(unsafe.Add(a, uint32(Q8+iA<<(uint(u2)%32))))
	if iB == -1 {
		ea = iA
		b2 = u2
		eb = iB
		goto y
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	Ra = *(*int32)(unsafe.Add(a, uint32(A+28)))
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra+iA<<2)))
	iC = Rb - iB
	iD = Q9
	iE = iB
	goto pk
pu:
	nP = ax + iz
	if nP <= 0 {
		ea = nP
		b2 = b1
		eb = iz
		goto y
	}
	iA = nP
	goto pv
pl:
	m.StepsLeft = b - 1
	Rd = Fn5304(m, iD, iE, iC)
	a = m.M
	b = m.StepsLeft
	Re = m.G1
	if Re == 1 {
		u9 = iC
		va = iD
		vb = iE
		vc = 0
		goto aB
	}
	u4 = Rd
	goto pm
pn:
	vd = b2
	goto aA
pp:
	Rh = *(*int32)(unsafe.Add(a, _consts[17]))
	nQ = Rh
	goto pq
pr:
	m.StepsLeft = b - 1
	Fn2311(m, nQ, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	u8 = 1
	Rj = m.G1
	if Rj == u8 {
		u9 = nQ
		va = u6
		vb = u7
		vc = u8
		goto aB
	}
	goto ps
pt:
	base.Wasm_trap_unreachable()
	for {
	}
no:
	nS = 0
	Rw = m.G1
	if Rw == 2 {
		goto pw
	}
	ay = 4
	ve = nS
	vf = nS
px:
	RE = m.G1
	if RE == 2 {
		goto py
	}
	nU = nS
pz:
	RL = m.G1
	if RL == 0 {
		goto pA
	}
	b3 = ve
	ec = vf
pB:
	RM = m.G1
	if RM == 0 {
		goto pC
	}
	iI = ay
	iJ = b3
	iK = ec
pD:
	RS = m.G1
	vi = 0
	if base.B2i32(RS == vi)|base.B2i32(nU == vi) != 0 {
		goto pE
	}
	vj = iJ
pF:
	ed = iI
	b4 = vj
	ee = iK
z:
	RV = m.G1
	if RV == 0 {
		goto pG
	}
	vk = ed
	vl = b4
	vm = ee
pH:
	RW = m.G1
	if RW == 0 {
		goto pI
	}
	nW = vk
pJ:
	RY = m.G1
	if base.B2i32(RY == 0)|base.B2i32(nU == 1) != 0 {
		goto pK
	}
pL:
	R0 = m.G1
	if R0 == 0 {
		goto pM
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Sa = m.G1
	if Sa == 1 {
		e = L
		f = A
		g = au
		h = c
		i = at
		j = af
		k = E
		l = q
		n = r
		o = s
		p = 54
		goto a
	}
	F = vs
	goto np
pw:
	Rx = m.G2
	Ry = m.G2
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)))
	*(*int32)(unsafe.Add(a, uint32(Rx))) = Rz - 12
	RA = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(RA)))
	RB = *(*int32)(unsafe.Add(a, uint32(nT)))
	RC = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	RD = *(*int32)(unsafe.Add(a, uint32(nT)+8))
	ay = RB
	ve = RD
	vf = RC
	goto px
aD:
	R1 = m.G2
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)))
	*(*int32)(unsafe.Add(a, uint32(R2))) = vr
	R3 = m.G2
	R4 = m.G2
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)))
	*(*int32)(unsafe.Add(a, uint32(R3))) = R5 + 4
	R6 = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(R6)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = vo
	*(*int32)(unsafe.Add(a, uint32(nX)+4)) = vq
	*(*int32)(unsafe.Add(a, uint32(nX)+8)) = vp
	R7 = m.G2
	R8 = m.G2
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)))
	*(*int32)(unsafe.Add(a, uint32(R7))) = R9 + 12
	vs = 0
	goto aC
py:
	RF = m.G2
	RG = m.G2
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	*(*int32)(unsafe.Add(a, uint32(RF))) = RH - 4
	RI = m.G2
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)))
	nU = RK
	goto pz
pA:
	vg = 2
	b3 = vg
	ec = base.B2i32(A == vg)
	goto pB
pC:
	if ec != 0 {
		ed = ay
		b4 = b3
		ee = ec
		goto z
	}
	RN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if RN == 0 {
		vk = ay
		vl = b3
		vm = ec
		goto pH
	}
	iF = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if iF <= ay {
		ed = ay
		b4 = b3
		ee = iF
		goto z
	}
	if ay < 0 {
		goto pN
	}
	iG = ay
pO:
	vh = 2
	RO = *(*int32)(unsafe.Add(a, uint32(A+24)))
	iH = *(*int32)(unsafe.Add(a, uint32(RO+iG<<(uint(vh)%32))))
	if iH == -1 {
		ed = iG
		b4 = vh
		ee = iH
		goto z
	}
	RP = *(*int32)(unsafe.Add(a, uint32(A+8)))
	RQ = *(*int32)(unsafe.Add(a, uint32(A+28)))
	RR = *(*int32)(unsafe.Add(a, uint32(RQ+iG<<2)))
	iI = RR - iH
	iJ = RP
	iK = iH
	goto pD
pN:
	nV = ay + iF
	if nV <= 0 {
		ed = nV
		b4 = b3
		ee = iF
		goto z
	}
	iG = nV
	goto pO
pE:
	m.StepsLeft = b - 1
	RT = Fn5304(m, iJ, iK, iI)
	a = m.M
	b = m.StepsLeft
	RU = m.G1
	if RU == 1 {
		vo = iI
		vp = iJ
		vq = iK
		vr = 0
		goto aD
	}
	vj = RT
	goto pF
pG:
	vs = b4
	goto aC
pI:
	RX = *(*int32)(unsafe.Add(a, _consts[17]))
	nW = RX
	goto pJ
pK:
	m.StepsLeft = b - 1
	Fn2311(m, nW, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	vn = 1
	RZ = m.G1
	if RZ == vn {
		vo = nW
		vp = vl
		vq = vm
		vr = vn
		goto aD
	}
	goto pL
pM:
	base.Wasm_trap_unreachable()
	for {
	}
nq:
	nY = 0
	Sc = m.G1
	if Sc == 2 {
		goto pP
	}
	az = 5
	vt = nY
	vu = nY
pQ:
	Sk = m.G1
	if Sk == 2 {
		goto pR
	}
	n0 = nY
pS:
	Sr = m.G1
	if Sr == 0 {
		goto pT
	}
	b5 = vt
	ef = vu
pU:
	Ss = m.G1
	if Ss == 0 {
		goto pV
	}
	iO = az
	iP = b5
	iQ = ef
pW:
	Sy = m.G1
	vx = 0
	if base.B2i32(Sy == vx)|base.B2i32(n0 == vx) != 0 {
		goto pX
	}
	vy = iP
pY:
	eg = iO
	b6 = vy
	eh = iQ
A:
	SB = m.G1
	if SB == 0 {
		goto pZ
	}
	vz = eg
	vA = b6
	vB = eh
p0:
	SC = m.G1
	if SC == 0 {
		goto p1
	}
	n2 = vz
p2:
	SE = m.G1
	if base.B2i32(SE == 0)|base.B2i32(n0 == 1) != 0 {
		goto p3
	}
p4:
	SG = m.G1
	if SG == 0 {
		goto p5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	SQ = m.G1
	if SQ == 1 {
		e = L
		f = A
		g = au
		h = c
		i = F
		j = af
		k = E
		l = q
		n = r
		o = s
		p = 55
		goto a
	}
	G = vH
	goto nr
pP:
	Sd = m.G2
	Se = m.G2
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	*(*int32)(unsafe.Add(a, uint32(Sd))) = Sf - 12
	Sg = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(Sg)))
	Sh = *(*int32)(unsafe.Add(a, uint32(nZ)))
	Si = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	Sj = *(*int32)(unsafe.Add(a, uint32(nZ)+8))
	az = Sh
	vt = Sj
	vu = Si
	goto pQ
aF:
	SH = m.G2
	SI = *(*int32)(unsafe.Add(a, uint32(SH)))
	*(*int32)(unsafe.Add(a, uint32(SI))) = vG
	SJ = m.G2
	SK = m.G2
	SL = *(*int32)(unsafe.Add(a, uint32(SK)))
	*(*int32)(unsafe.Add(a, uint32(SJ))) = SL + 4
	SM = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(SM)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = vD
	*(*int32)(unsafe.Add(a, uint32(n3)+4)) = vF
	*(*int32)(unsafe.Add(a, uint32(n3)+8)) = vE
	SN = m.G2
	SO = m.G2
	SP = *(*int32)(unsafe.Add(a, uint32(SO)))
	*(*int32)(unsafe.Add(a, uint32(SN))) = SP + 12
	vH = 0
	goto aE
pR:
	Sl = m.G2
	Sm = m.G2
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)))
	*(*int32)(unsafe.Add(a, uint32(Sl))) = Sn - 4
	So = m.G2
	Sp = *(*int32)(unsafe.Add(a, uint32(So)))
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp)))
	n0 = Sq
	goto pS
pT:
	vv = 2
	b5 = vv
	ef = base.B2i32(A == vv)
	goto pU
pV:
	if ef != 0 {
		eg = az
		b6 = b5
		eh = ef
		goto A
	}
	St = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if St == 0 {
		vz = az
		vA = b5
		vB = ef
		goto p0
	}
	iL = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if iL <= az {
		eg = az
		b6 = b5
		eh = iL
		goto A
	}
	if az < 0 {
		goto p6
	}
	iM = az
p7:
	vw = 2
	Su = *(*int32)(unsafe.Add(a, uint32(A+24)))
	iN = *(*int32)(unsafe.Add(a, uint32(Su+iM<<(uint(vw)%32))))
	if iN == -1 {
		eg = iM
		b6 = vw
		eh = iN
		goto A
	}
	Sv = *(*int32)(unsafe.Add(a, uint32(A+8)))
	Sw = *(*int32)(unsafe.Add(a, uint32(A+28)))
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw+iM<<2)))
	iO = Sx - iN
	iP = Sv
	iQ = iN
	goto pW
p6:
	n1 = az + iL
	if n1 <= 0 {
		eg = n1
		b6 = b5
		eh = iL
		goto A
	}
	iM = n1
	goto p7
pX:
	m.StepsLeft = b - 1
	Sz = Fn5304(m, iP, iQ, iO)
	a = m.M
	b = m.StepsLeft
	SA = m.G1
	if SA == 1 {
		vD = iO
		vE = iP
		vF = iQ
		vG = 0
		goto aF
	}
	vy = Sz
	goto pY
pZ:
	vH = b6
	goto aE
p1:
	SD = *(*int32)(unsafe.Add(a, _consts[17]))
	n2 = SD
	goto p2
p3:
	m.StepsLeft = b - 1
	Fn2311(m, n2, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	vC = 1
	SF = m.G1
	if SF == vC {
		vD = n2
		vE = vA
		vF = vB
		vG = vC
		goto aF
	}
	goto p4
p5:
	base.Wasm_trap_unreachable()
	for {
	}
ns:
	SS = *(*int32)(unsafe.Add(a, _consts[32]))
	iR = SS
	goto nt
nu:
	vI = ST
	goto nv
nw:
	n4 = iR
p8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SU = m.G1
	if base.B2i32(SU == 0)|base.B2i32(d == 56) != 0 {
		goto p9
	}
	ei = n4
qa:
	SX = m.G1
	if SX == 0 {
		goto qb
	}
qc:
	iS = ei
	goto nx
p9:
	m.StepsLeft = b - 1
	SV = Fn5582(m, 16807856, 4)
	a = m.M
	b = m.StepsLeft
	SW = m.G1
	if SW == 1 {
		e = L
		f = n4
		g = G
		h = c
		i = F
		j = af
		k = E
		l = q
		n = r
		o = s
		p = 56
		goto a
	}
	ei = SV
	goto qa
qb:
	*(*int32)(unsafe.Add(a, _consts[32])) = ei
	if ei == 0 {
		n4 = ei
		goto p8
	}
	goto qc
ny:
	m.StepsLeft = b - 1
	SZ = Fn5587(m, iS)
	a = m.M
	b = m.StepsLeft
	S0 = m.G1
	if S0 == 1 {
		e = L
		f = iS
		g = G
		h = c
		i = F
		j = af
		k = E
		l = q
		n = r
		o = s
		p = 57
		goto a
	}
	ej = SZ
	goto nz
nA:
	ek = 0
	S2 = m.G1
	if S2 == 2 {
		goto qd
	}
	n5 = af
	b8 = 10
	iT = ek
	vJ = ek
	iU = ek
	iV = ek
qe:
	Td = m.G1
	if Td == 2 {
		goto qf
	}
	el = ek
qg:
	Tk = m.G1
	if Tk == 0 {
		goto qh
	}
	iX = n5
	aZ = vJ
qi:
	Tm = m.G1
	vK = 0
	if base.B2i32(Tm == vK)|base.B2i32(el == vK) != 0 {
		goto qj
	}
	vL = iX
qk:
	Tp = m.G1
	if Tp == 0 {
		goto ql
	}
	iY = vL
qm:
	Tr = m.G1
	if base.B2i32(Tr == 0)|base.B2i32(el == 1) != 0 {
		goto qn
	}
qo:
	Tt = m.G1
	if Tt == 0 {
		goto qp
	}
	iZ = iY
	i0 = iU
	i1 = iV
qq:
	Tx = m.G1
	if base.B2i32(Tx == 0)|base.B2i32(el == 2) != 0 {
		goto qr
	}
	em = iZ
qs:
	TA = m.G1
	if TA != 0 {
		goto qt
	}
	n7 = base.B2i32(iT == 0)
qu:
	TB = m.G1
	if TB == 0 {
		goto qv
	}
	i2 = em
qw:
	TD = m.G1
	if base.B2i32(TD == 0)|base.B2i32(el == 3) != 0 {
		goto qx
	}
qy:
	TF = m.G1
	if TF == 0 {
		goto qz
	}
	i3 = i2
aG:
	TG = m.G1
	if TG == 0 {
		goto qA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	TQ = m.G1
	if TQ == 1 {
		e = L
		f = ej
		g = G
		h = c
		i = F
		j = af
		k = E
		l = q
		n = r
		o = s
		p = 58
		goto a
	}
	en = vR
	goto nB
qd:
	S3 = m.G2
	S4 = m.G2
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)))
	*(*int32)(unsafe.Add(a, uint32(S3))) = S5 - 24
	S6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(S6)))
	S7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	S8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	S9 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	Ta = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	Tb = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	Tc = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	n5 = S7
	b8 = Tc
	iT = S8
	vJ = S9
	iU = Ta
	iV = Tb
	goto qe
B:
	TH = m.G2
	TI = *(*int32)(unsafe.Add(a, uint32(TH)))
	*(*int32)(unsafe.Add(a, uint32(TI))) = i8
	TJ = m.G2
	TK = m.G2
	TL = *(*int32)(unsafe.Add(a, uint32(TK)))
	*(*int32)(unsafe.Add(a, uint32(TJ))) = TL + 4
	TM = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(TM)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = i4
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = i5
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = i6
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = i7
	TN = m.G2
	TO = m.G2
	TP = *(*int32)(unsafe.Add(a, uint32(TO)))
	*(*int32)(unsafe.Add(a, uint32(TN))) = TP + 24
	vR = 0
	goto aH
qf:
	Te = m.G2
	Tf = m.G2
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)))
	*(*int32)(unsafe.Add(a, uint32(Te))) = Tg - 4
	Th = m.G2
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)))
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)))
	el = Tj
	goto qg
qh:
	Tl = m.G0
	iW = Tl - 16
	m.G0 = iW
	*(*int32)(unsafe.Add(a, uint32(iW)+12)) = n5
	iX = iW + 12
	aZ = iW
	goto qi
qj:
	m.StepsLeft = b - 1
	Tn = Fn5289(m, iX)
	a = m.M
	b = m.StepsLeft
	To = m.G1
	if To == 1 {
		i4 = iX
		i5 = b8
		i6 = iU
		i7 = iV
		i8 = 0
		goto B
	}
	vL = Tn
	goto qk
ql:
	Tq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	iY = Tq
	goto qm
qn:
	m.StepsLeft = b - 1
	Fn5293(m, iY)
	a = m.M
	b = m.StepsLeft
	vM = 1
	Ts = m.G1
	if Ts == vM {
		i4 = iY
		i5 = b8
		i6 = iU
		i7 = iV
		i8 = vM
		goto B
	}
	goto qo
qp:
	n6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	vN = n6 + 12
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(n6)+1)))
	if Tu&32 != 0 {
		goto qB
	}
	vO = vN
qC:
	if iT != 0 {
		goto qD
	}
	vP = aZ + 8
qE:
	Tw = *(*int32)(unsafe.Add(a, uint32(n6+8)))
	iZ = Tw
	i0 = vO
	i1 = vP
	goto qq
qB:
	Tv = *(*int32)(unsafe.Add(a, uint32(vN)))
	vO = Tv
	goto qC
qD:
	vP = 0
	goto qE
qr:
	m.StepsLeft = b - 1
	Ty = Fn1589(m, i0, iZ, i1, 0, b8, 7)
	a = m.M
	b = m.StepsLeft
	Tz = m.G1
	if Tz == 1 {
		i4 = iZ
		i5 = b8
		i6 = i0
		i7 = i1
		i8 = 2
		goto B
	}
	em = Ty
	goto qs
qt:
	n7 = b8
	goto qu
qv:
	if n7 != 0 {
		i3 = em
		goto aG
	}
	if em != 2 {
		i3 = em
		goto aG
	}
	TC = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	i2 = TC
	goto qw
qx:
	m.StepsLeft = b - 1
	Fn1594(m, i2)
	a = m.M
	b = m.StepsLeft
	TE = m.G1
	if TE == 1 {
		i4 = i2
		i5 = n7
		i6 = i0
		i7 = i1
		i8 = 3
		goto B
	}
	goto qy
qz:
	base.Wasm_trap_unreachable()
	for {
	}
qA:
	m.G0 = aZ + 16
	if i3 == 2 {
		goto qF
	}
	vQ = i3
qG:
	vR = vQ
	goto aH
qF:
	vQ = 1
	goto qG
nC:
	m.StepsLeft = b - 1
	TS = Fn2883(m, c, ej, en)
	a = m.M
	b = m.StepsLeft
	TT = m.G1
	if TT == 1 {
		e = L
		f = ej
		g = G
		h = c
		i = F
		j = en
		k = E
		l = q
		n = r
		o = s
		p = 59
		goto a
	}
	vS = TS
	goto nD
nE:
	TV = *(*int32)(unsafe.Add(a, _consts[33]))
	i9 = TV
	goto nF
nG:
	vT = TW
	goto nH
nI:
	n8 = i9
	n9 = en
qH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TX = m.G1
	if base.B2i32(TX == 0)|base.B2i32(d == 60) != 0 {
		goto qI
	}
	ca = n8
qJ:
	T0 = m.G1
	if T0 == 0 {
		goto qK
	}
	vV = n9
qL:
	ja = ca
	jb = vV
	goto nJ
qI:
	m.StepsLeft = b - 1
	TY = Fn5582(m, 16825803, 3)
	a = m.M
	b = m.StepsLeft
	TZ = m.G1
	if TZ == 1 {
		e = L
		f = n8
		g = G
		h = c
		i = F
		j = n9
		k = E
		l = q
		n = r
		o = s
		p = 60
		goto a
	}
	ca = TY
	goto qJ
qK:
	*(*int32)(unsafe.Add(a, _consts[33])) = ca
	vU = base.B2i32(ca == 0)
	if ca == 0 {
		n8 = ca
		n9 = vU
		goto qH
	}
	vV = vU
	goto qL
nK:
	m.StepsLeft = b - 1
	T2 = Fn5587(m, ja)
	a = m.M
	b = m.StepsLeft
	T3 = m.G1
	if T3 == 1 {
		e = L
		f = ja
		g = G
		h = c
		i = F
		j = jb
		k = E
		l = q
		n = r
		o = s
		p = 61
		goto a
	}
	eo = T2
	goto nL
nM:
	ep = 0
	T5 = m.G1
	if T5 == 2 {
		goto qM
	}
	oa = E
	cc = 10
	jc = ep
	vW = ep
	jd = ep
	je = ep
qN:
	Ug = m.G1
	if Ug == 2 {
		goto qO
	}
	eq = ep
qP:
	Un = m.G1
	if Un == 0 {
		goto qQ
	}
	jg = oa
	a0 = vW
qR:
	Up = m.G1
	vX = 0
	if base.B2i32(Up == vX)|base.B2i32(eq == vX) != 0 {
		goto qS
	}
	vY = jg
qT:
	Us = m.G1
	if Us == 0 {
		goto qU
	}
	jh = vY
qV:
	Uu = m.G1
	if base.B2i32(Uu == 0)|base.B2i32(eq == 1) != 0 {
		goto qW
	}
qX:
	Uw = m.G1
	if Uw == 0 {
		goto qY
	}
	ji = jh
	jj = jd
	jk = je
qZ:
	UA = m.G1
	if base.B2i32(UA == 0)|base.B2i32(eq == 2) != 0 {
		goto q0
	}
	er = ji
q1:
	UD = m.G1
	if UD != 0 {
		goto q2
	}
	oc = base.B2i32(jc == 0)
q3:
	UE = m.G1
	if UE == 0 {
		goto q4
	}
	jl = er
q5:
	UG = m.G1
	if base.B2i32(UG == 0)|base.B2i32(eq == 3) != 0 {
		goto q6
	}
q7:
	UI = m.G1
	if UI == 0 {
		goto q8
	}
	jm = jl
aI:
	UJ = m.G1
	if UJ == 0 {
		goto q9
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	UT = m.G1
	if UT == 1 {
		e = L
		f = eo
		g = G
		h = c
		i = F
		j = jb
		k = E
		l = q
		n = r
		o = s
		p = 62
		goto a
	}
	ce = v4
	goto nN
qM:
	T6 = m.G2
	T7 = m.G2
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)))
	*(*int32)(unsafe.Add(a, uint32(T6))) = T8 - 24
	T9 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(T9)))
	Ua = *(*int32)(unsafe.Add(a, uint32(cb)))
	Ub = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	Uc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	Ud = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	Ue = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	Uf = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	oa = Ua
	cc = Uf
	jc = Ub
	vW = Uc
	jd = Ud
	je = Ue
	goto qN
C:
	UK = m.G2
	UL = *(*int32)(unsafe.Add(a, uint32(UK)))
	*(*int32)(unsafe.Add(a, uint32(UL))) = jr
	UM = m.G2
	UN = m.G2
	UO = *(*int32)(unsafe.Add(a, uint32(UN)))
	*(*int32)(unsafe.Add(a, uint32(UM))) = UO + 4
	UP = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(UP)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = jn
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = jo
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = jp
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = jq
	UQ = m.G2
	UR = m.G2
	US = *(*int32)(unsafe.Add(a, uint32(UR)))
	*(*int32)(unsafe.Add(a, uint32(UQ))) = US + 24
	v4 = 0
	goto aJ
qO:
	Uh = m.G2
	Ui = m.G2
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)))
	*(*int32)(unsafe.Add(a, uint32(Uh))) = Uj - 4
	Uk = m.G2
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)))
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)))
	eq = Um
	goto qP
qQ:
	Uo = m.G0
	jf = Uo - 16
	m.G0 = jf
	*(*int32)(unsafe.Add(a, uint32(jf)+12)) = oa
	jg = jf + 12
	a0 = jf
	goto qR
qS:
	m.StepsLeft = b - 1
	Uq = Fn5289(m, jg)
	a = m.M
	b = m.StepsLeft
	Ur = m.G1
	if Ur == 1 {
		jn = jg
		jo = cc
		jp = jd
		jq = je
		jr = 0
		goto C
	}
	vY = Uq
	goto qT
qU:
	Ut = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	jh = Ut
	goto qV
qW:
	m.StepsLeft = b - 1
	Fn5293(m, jh)
	a = m.M
	b = m.StepsLeft
	vZ = 1
	Uv = m.G1
	if Uv == vZ {
		jn = jh
		jo = cc
		jp = jd
		jq = je
		jr = vZ
		goto C
	}
	goto qX
qY:
	ob = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	v0 = ob + 12
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(ob)+1)))
	if Ux&32 != 0 {
		goto ra
	}
	v1 = v0
rb:
	if jc != 0 {
		goto rc
	}
	v2 = a0 + 8
rd:
	Uz = *(*int32)(unsafe.Add(a, uint32(ob+8)))
	ji = Uz
	jj = v1
	jk = v2
	goto qZ
ra:
	Uy = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = Uy
	goto rb
rc:
	v2 = 0
	goto rd
q0:
	m.StepsLeft = b - 1
	UB = Fn1589(m, jj, ji, jk, 0, cc, 7)
	a = m.M
	b = m.StepsLeft
	UC = m.G1
	if UC == 1 {
		jn = ji
		jo = cc
		jp = jj
		jq = jk
		jr = 2
		goto C
	}
	er = UB
	goto q1
q2:
	oc = cc
	goto q3
q4:
	if oc != 0 {
		jm = er
		goto aI
	}
	if er != 2 {
		jm = er
		goto aI
	}
	UF = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	jl = UF
	goto q5
q6:
	m.StepsLeft = b - 1
	Fn1594(m, jl)
	a = m.M
	b = m.StepsLeft
	UH = m.G1
	if UH == 1 {
		jn = jl
		jo = oc
		jp = jj
		jq = jk
		jr = 3
		goto C
	}
	goto q7
q8:
	base.Wasm_trap_unreachable()
	for {
	}
q9:
	m.G0 = a0 + 16
	if jm == 2 {
		goto re
	}
	v3 = jm
rf:
	v4 = v3
	goto aJ
re:
	v3 = 1
	goto rf
nO:
	m.StepsLeft = b - 1
	UV = Fn2883(m, c, eo, ce)
	a = m.M
	b = m.StepsLeft
	UW = m.G1
	if UW == 1 {
		e = L
		f = eo
		g = G
		h = c
		i = F
		j = ce
		k = E
		l = q
		n = r
		o = s
		p = 63
		goto a
	}
	v5 = UV
	goto nP
nQ:
	js = v5
	goto nR
nS:
	if js != 0 {
		wj = L
		oi = js
		S = ce
		goto n4
	}
	UZ = *(*int32)(unsafe.Add(a, _consts[34]))
	jt = UZ
	goto nT
nU:
	v6 = U0
	goto nV
nW:
	od = jt
	oe = ce
rg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U1 = m.G1
	if base.B2i32(U1 == 0)|base.B2i32(d == 64) != 0 {
		goto rh
	}
	cf = od
ri:
	U4 = m.G1
	if U4 == 0 {
		goto rj
	}
	v8 = oe
rk:
	ju = cf
	es = v8
	goto nX
rh:
	m.StepsLeft = b - 1
	U2 = Fn5582(m, 16875406, 3)
	a = m.M
	b = m.StepsLeft
	U3 = m.G1
	if U3 == 1 {
		e = L
		f = od
		g = G
		h = c
		i = F
		j = oe
		k = E
		l = q
		n = r
		o = s
		p = 64
		goto a
	}
	cf = U2
	goto ri
rj:
	*(*int32)(unsafe.Add(a, _consts[34])) = cf
	v7 = base.B2i32(cf == 0)
	if cf == 0 {
		od = cf
		oe = v7
		goto rg
	}
	v8 = v7
	goto rk
nY:
	m.StepsLeft = b - 1
	U6 = Fn5587(m, ju)
	a = m.M
	b = m.StepsLeft
	U7 = m.G1
	if U7 == 1 {
		e = L
		f = ju
		g = G
		h = c
		i = F
		j = es
		k = E
		l = q
		n = r
		o = s
		p = 65
		goto a
	}
	et = U6
	goto nZ
n0:
	eu = 0
	U9 = m.G1
	if U9 == 2 {
		goto rl
	}
	of = L
	ch = 10
	jv = eu
	v9 = eu
	jw = eu
	jx = eu
rm:
	Vk = m.G1
	if Vk == 2 {
		goto rn
	}
	ev = eu
ro:
	Vr = m.G1
	if Vr == 0 {
		goto rp
	}
	jz = of
	a1 = v9
rq:
	Vt = m.G1
	wa = 0
	if base.B2i32(Vt == wa)|base.B2i32(ev == wa) != 0 {
		goto rr
	}
	wb = jz
rs:
	Vw = m.G1
	if Vw == 0 {
		goto rt
	}
	jA = wb
ru:
	Vy = m.G1
	if base.B2i32(Vy == 0)|base.B2i32(ev == 1) != 0 {
		goto rv
	}
rw:
	VA = m.G1
	if VA == 0 {
		goto rx
	}
	jB = jA
	jC = jw
	jD = jx
ry:
	VE = m.G1
	if base.B2i32(VE == 0)|base.B2i32(ev == 2) != 0 {
		goto rz
	}
	ew = jB
rA:
	VH = m.G1
	if VH != 0 {
		goto rB
	}
	oh = base.B2i32(jv == 0)
rC:
	VI = m.G1
	if VI == 0 {
		goto rD
	}
	jE = ew
rE:
	VK = m.G1
	if base.B2i32(VK == 0)|base.B2i32(ev == 3) != 0 {
		goto rF
	}
rG:
	VM = m.G1
	if VM == 0 {
		goto rH
	}
	jF = jE
aK:
	VN = m.G1
	if VN == 0 {
		goto rI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	VX = m.G1
	if VX == 1 {
		e = L
		f = et
		g = G
		h = c
		i = F
		j = es
		k = E
		l = q
		n = r
		o = s
		p = 66
		goto a
	}
	jL = wh
	goto n1
rl:
	Va = m.G2
	Vb = m.G2
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)))
	*(*int32)(unsafe.Add(a, uint32(Va))) = Vc - 24
	Vd = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(Vd)))
	Ve = *(*int32)(unsafe.Add(a, uint32(cg)))
	Vf = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	Vg = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Vh = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	Vi = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	Vj = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	of = Ve
	ch = Vj
	jv = Vf
	v9 = Vg
	jw = Vh
	jx = Vi
	goto rm
D:
	VO = m.G2
	VP = *(*int32)(unsafe.Add(a, uint32(VO)))
	*(*int32)(unsafe.Add(a, uint32(VP))) = jK
	VQ = m.G2
	VR = m.G2
	VS = *(*int32)(unsafe.Add(a, uint32(VR)))
	*(*int32)(unsafe.Add(a, uint32(VQ))) = VS + 4
	VT = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(VT)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = jG
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = jv
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = jI
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = jJ
	VU = m.G2
	VV = m.G2
	VW = *(*int32)(unsafe.Add(a, uint32(VV)))
	*(*int32)(unsafe.Add(a, uint32(VU))) = VW + 24
	wh = 0
	goto aL
rn:
	Vl = m.G2
	Vm = m.G2
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)))
	*(*int32)(unsafe.Add(a, uint32(Vl))) = Vn - 4
	Vo = m.G2
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)))
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)))
	ev = Vq
	goto ro
rp:
	Vs = m.G0
	jy = Vs - 16
	m.G0 = jy
	*(*int32)(unsafe.Add(a, uint32(jy)+12)) = of
	jz = jy + 12
	a1 = jy
	goto rq
rr:
	m.StepsLeft = b - 1
	Vu = Fn5289(m, jz)
	a = m.M
	b = m.StepsLeft
	Vv = m.G1
	if Vv == 1 {
		jG = jz
		jH = ch
		jI = jw
		jJ = jx
		jK = 0
		goto D
	}
	wb = Vu
	goto rs
rt:
	Vx = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jA = Vx
	goto ru
rv:
	m.StepsLeft = b - 1
	Fn5293(m, jA)
	a = m.M
	b = m.StepsLeft
	wc = 1
	Vz = m.G1
	if Vz == wc {
		jG = jA
		jH = ch
		jI = jw
		jJ = jx
		jK = wc
		goto D
	}
	goto rw
rx:
	og = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	wd = og + 12
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(og)+1)))
	if VB&32 != 0 {
		goto rJ
	}
	we = wd
rK:
	if jv != 0 {
		goto rL
	}
	wf = a1 + 8
rM:
	VD = *(*int32)(unsafe.Add(a, uint32(og+8)))
	jB = VD
	jC = we
	jD = wf
	goto ry
rJ:
	VC = *(*int32)(unsafe.Add(a, uint32(wd)))
	we = VC
	goto rK
rL:
	wf = 0
	goto rM
rz:
	m.StepsLeft = b - 1
	VF = Fn1589(m, jC, jB, jD, 0, ch, 7)
	a = m.M
	b = m.StepsLeft
	VG = m.G1
	if VG == 1 {
		jG = jB
		jH = ch
		jI = jC
		jJ = jD
		jK = 2
		goto D
	}
	ew = VF
	goto rA
rB:
	oh = ch
	goto rC
rD:
	if oh != 0 {
		jF = ew
		goto aK
	}
	if ew != 2 {
		jF = ew
		goto aK
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jE = VJ
	goto rE
rF:
	m.StepsLeft = b - 1
	Fn1594(m, jE)
	a = m.M
	b = m.StepsLeft
	VL = m.G1
	if VL == 1 {
		jG = jE
		jH = oh
		jI = jC
		jJ = jD
		jK = 3
		goto D
	}
	goto rG
rH:
	base.Wasm_trap_unreachable()
	for {
	}
rI:
	m.G0 = a1 + 16
	if jF == 2 {
		goto rN
	}
	wg = jF
rO:
	wh = wg
	goto aL
rN:
	wg = 1
	goto rO
n2:
	m.StepsLeft = b - 1
	VZ = Fn2883(m, c, et, jL)
	a = m.M
	b = m.StepsLeft
	V0 = m.G1
	if V0 == 1 {
		e = jL
		f = et
		g = G
		h = c
		i = F
		j = es
		k = E
		l = q
		n = r
		o = s
		p = 67
		goto a
	}
	wi = VZ
	goto n3
n5:
	ex = wj
	goto n6
n7:
	if ex != 0 {
		wF = ex
		or = oi
		goto oj
	}
	V3 = *(*int32)(unsafe.Add(a, _consts[35]))
	jM = V3
	goto n8
n9:
	wk = V4
	goto oa
ob:
	oj = ex
	ok = jM
rP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V5 = m.G1
	if base.B2i32(V5 == 0)|base.B2i32(d == 68) != 0 {
		goto rQ
	}
	cj = ok
rR:
	V8 = m.G1
	if V8 == 0 {
		goto rS
	}
	wm = oj
rT:
	ol = wm
	ey = cj
	goto oc
rQ:
	m.StepsLeft = b - 1
	V6 = Fn5582(m, 16823271, 12)
	a = m.M
	b = m.StepsLeft
	V7 = m.G1
	if V7 == 1 {
		e = oj
		f = ok
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 68
		goto a
	}
	cj = V6
	goto rR
rS:
	*(*int32)(unsafe.Add(a, _consts[35])) = cj
	wl = base.B2i32(cj == 0)
	if cj == 0 {
		oj = wl
		ok = cj
		goto rP
	}
	wm = wl
	goto rT
od:
	m.StepsLeft = b - 1
	Wa = Fn5587(m, ey)
	a = m.M
	b = m.StepsLeft
	Wb = m.G1
	if Wb == 1 {
		e = ol
		f = ey
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 69
		goto a
	}
	ez = Wa
	goto oe
of:
	eA = 0
	Wd = m.G1
	if Wd == 2 {
		goto rU
	}
	ck = F
	wn = eA
	wo = eA
	om = eA
	jN = eA
rV:
	Wn = m.G1
	if Wn == 2 {
		goto rW
	}
	cl = eA
rX:
	Wu = m.G1
	if Wu == 0 {
		goto rY
	}
	on = wn
	eC = wo
rZ:
	Wv = m.G1
	wr = 0
	if base.B2i32(Wv == wr)|base.B2i32(cl == wr) != 0 {
		goto r0
	}
	cm = om
r1:
	Wy = m.G1
	if Wy == 0 {
		goto r2
	}
	jO = on
r3:
	WA = m.G1
	if jO != 0 {
		goto r4
	}
	wt = 1
r5:
	if wt != 0 {
		goto r6
	}
	co = jO
	eD = jN
r7:
	WF = m.G1
	if WF != 0 {
		goto r8
	}
	wx = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	eE = wx
	wy = base.B2i32(wx+1073741824 < 0)
r9:
	WG = m.G1
	if wy|WG == 0 {
		goto sa
	}
	WH = m.G1
	if base.B2i32(WH == 0)|base.B2i32(cl == 2) != 0 {
		goto sb
	}
	wA = eE
sc:
	jP = wA
sd:
	WK = m.G1
	if WK == 0 {
		goto se
	}
sf:
	WL = m.G1
	if base.B2i32(WL == 0)|base.B2i32(cl == 3) != 0 {
		goto sg
	}
	oq = jP
sh:
	WO = m.G1
	if base.B2i32(WO == 0)|base.B2i32(cl == 4) != 0 {
		goto si
	}
	wC = co
sj:
	WR = m.G1
	if WR == 0 {
		goto sk
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	W1 = m.G1
	if W1 == 1 {
		e = ez
		f = ey
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 70
		goto a
	}
	jQ = wD
	goto og
rU:
	We = m.G2
	Wf = m.G2
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)))
	*(*int32)(unsafe.Add(a, uint32(We))) = Wg - 20
	Wh = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(Wh)))
	Wi = *(*int32)(unsafe.Add(a, uint32(eB)))
	Wj = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	Wk = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	Wl = *(*int32)(unsafe.Add(a, uint32(eB)+16))
	Wm = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	ck = Wi
	wn = Wm
	wo = Wj
	om = Wk
	jN = Wl
	goto rV
g:
	WS = m.G2
	WT = *(*int32)(unsafe.Add(a, uint32(WS)))
	*(*int32)(unsafe.Add(a, uint32(WT))) = eJ
	WU = m.G2
	WV = m.G2
	WW = *(*int32)(unsafe.Add(a, uint32(WV)))
	*(*int32)(unsafe.Add(a, uint32(WU))) = WW + 4
	WX = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(WX)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eF
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(eK)+16)) = eI
	WY = m.G2
	WZ = m.G2
	W0 = *(*int32)(unsafe.Add(a, uint32(WZ)))
	*(*int32)(unsafe.Add(a, uint32(WY))) = W0 + 20
	wD = 0
	goto aM
rW:
	Wo = m.G2
	Wp = m.G2
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)))
	*(*int32)(unsafe.Add(a, uint32(Wo))) = Wq - 4
	Wr = m.G2
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)))
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	cl = Wt
	goto rX
rY:
	wp = m.G0
	wq = wp - 16
	m.G0 = wq
	on = wp
	eC = wq
	goto rZ
r0:
	ws = 0
	m.StepsLeft = b - 1
	Ww = Fn1595(m, ck, 10, ws)
	a = m.M
	b = m.StepsLeft
	Wx = m.G1
	if Wx == 1 {
		eF = ck
		eG = on
		eH = om
		eI = jN
		eJ = ws
		goto g
	}
	cm = Ww
	goto r1
r2:
	Wz = *(*int32)(unsafe.Add(a, _consts[28]))
	jO = Wz
	goto r3
r4:
	wt = WA
	goto r5
r6:
	oo = jO
	op = jN
sl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	WB = m.G1
	if base.B2i32(WB == 0)|base.B2i32(cl == 1) != 0 {
		goto sm
	}
	cn = oo
sn:
	WE = m.G1
	if WE == 0 {
		goto so
	}
	ww = op
sp:
	co = cn
	eD = ww
	goto r7
sm:
	m.StepsLeft = b - 1
	WC = Fn5582(m, 16915466, 2)
	a = m.M
	b = m.StepsLeft
	wu = 1
	WD = m.G1
	if WD == wu {
		eF = ck
		eG = oo
		eH = cm
		eI = op
		eJ = wu
		goto g
	}
	cn = WC
	goto sn
so:
	*(*int32)(unsafe.Add(a, _consts[28])) = cn
	wv = base.B2i32(cn == 0)
	if cn == 0 {
		oo = cn
		op = wv
		goto sl
	}
	ww = wv
	goto sp
r8:
	eE = ck
	wy = eD
	goto r9
sa:
	wz = 1
	jP = eE<<(uint(wz)%32) | wz
	goto sd
sb:
	m.StepsLeft = b - 1
	WI = Fn1576(m, eE)
	a = m.M
	b = m.StepsLeft
	WJ = m.G1
	if WJ == 1 {
		eF = eE
		eG = co
		eH = cm
		eI = eD
		eJ = 2
		goto g
	}
	wA = WI
	goto sc
se:
	*(*int32)(unsafe.Add(a, uint32(eC))) = jP
	goto sf
sg:
	wB = 1
	m.StepsLeft = b - 1
	WM = Fn6295(m, 21, co, wB, eC)
	a = m.M
	b = m.StepsLeft
	WN = m.G1
	if WN == wB {
		eF = jP
		eG = co
		eH = cm
		eI = eD
		eJ = 3
		goto g
	}
	oq = WM
	goto sh
si:
	m.StepsLeft = b - 1
	WP = Fn4762(m, cm, oq)
	a = m.M
	b = m.StepsLeft
	WQ = m.G1
	if WQ == 1 {
		eF = oq
		eG = co
		eH = cm
		eI = eD
		eJ = 4
		goto g
	}
	wC = WP
	goto sj
sk:
	m.G0 = eC + 16
	wD = wC
	goto aM
oh:
	m.StepsLeft = b - 1
	W3 = Fn2883(m, c, ez, jQ)
	a = m.M
	b = m.StepsLeft
	W4 = m.G1
	if W4 == 1 {
		e = ez
		f = jQ
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 71
		goto a
	}
	wE = W3
	goto oi
ok:
	wG = base.B2i32(G == 2)
	if G == 2 {
		fh = wG
		fi = or
		fj = G
		fk = F
		fl = S
		fm = E
		fn = q
		fo = r
		fp = s
		goto h
	}
	W6 = *(*int32)(unsafe.Add(a, _consts[36]))
	os = wG
	jR = W6
	goto ol
om:
	wH = W7
	goto on
oo:
	ot = os
	ou = jR
sq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W8 = m.G1
	if base.B2i32(W8 == 0)|base.B2i32(d == 72) != 0 {
		goto sr
	}
	cp = ou
ss:
	Xb = m.G1
	if Xb == 0 {
		goto st
	}
	wJ = ot
su:
	ov = wJ
	eL = cp
	goto op
sr:
	m.StepsLeft = b - 1
	W9 = Fn5582(m, 16850402, 4)
	a = m.M
	b = m.StepsLeft
	Xa = m.G1
	if Xa == 1 {
		e = ot
		f = ou
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 72
		goto a
	}
	cp = W9
	goto ss
st:
	*(*int32)(unsafe.Add(a, _consts[36])) = cp
	wI = base.B2i32(cp == 0)
	if cp == 0 {
		ot = wI
		ou = cp
		goto sq
	}
	wJ = wI
	goto su
oq:
	m.StepsLeft = b - 1
	Xd = Fn5587(m, eL)
	a = m.M
	b = m.StepsLeft
	Xe = m.G1
	if Xe == 1 {
		e = ov
		f = eL
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 73
		goto a
	}
	jS = Xd
	goto or
os:
	m.StepsLeft = b - 1
	Xg = Fn2883(m, c, jS, G)
	a = m.M
	b = m.StepsLeft
	Xh = m.G1
	if Xh == 1 {
		e = jS
		f = eL
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 74
		goto a
	}
	ow = Xg
	goto ot
ou:
	ox = *(*int32)(unsafe.Add(a, _consts[37]))
	if ox != 0 {
		a7 = ow
		aE = ox
		ai = G
		aF = F
		aG = S
		aH = E
		aI = q
		aJ = r
		aK = s
		goto e
	}
	wK = ox
	goto ov
ox:
	m.StepsLeft = b - 1
	Xk = Fn5582(m, 16791126, 6)
	a = m.M
	b = m.StepsLeft
	Xl = m.G1
	if Xl == 1 {
		e = oy
		f = oz
		g = G
		h = c
		i = F
		j = S
		k = E
		l = q
		n = r
		o = s
		p = 75
		goto a
	}
	a2 = Xk
	goto oy
oz:
	*(*int32)(unsafe.Add(a, _consts[37])) = a2
	wL = base.B2i32(a2 == 0)
	if a2 == 0 {
		oy = wL
		oz = a2
		goto ow
	}
	oA = wL
	goto oA
bT:
	wO = *(*int32)(unsafe.Add(a, _consts[38]))
	cr = base.B2i32(wO != 2)
	jT = wO
	goto bU
bV:
	wP = Xp
	goto bW
bX:
	Xq = m.G1
	if base.B2i32(Xq == 0)|base.B2i32(d == 76) != 0 {
		goto sv
	}
	a3 = jT
sw:
	Xt = m.G1
	if base.B2i32(Xt == 0)|base.B2i32(d == 77) != 0 {
		goto sx
	}
	oB = cr
sy:
	Xw = m.G1
	if base.B2i32(Xw == 0)|base.B2i32(d == 78) != 0 {
		goto sz
	}
sA:
	Ya = m.G1
	if Ya == 0 {
		goto sB
	}
sC:
	w4 = oB
	ah = a3
	goto bY
sv:
	wQ = 1
	m.StepsLeft = b - 1
	Xr = Fn4824(m, 17138064, 67, wQ)
	a = m.M
	b = m.StepsLeft
	Xs = m.G1
	if Xs == wQ {
		e = aM
		f = cr
		g = jT
		h = c
		i = cq
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 76
		goto a
	}
	a3 = Xr
	goto sw
sx:
	m.StepsLeft = b - 1
	Xu = Fn4038(m, a3)
	a = m.M
	b = m.StepsLeft
	Xv = m.G1
	if Xv == 1 {
		e = aM
		f = cr
		g = a3
		h = c
		i = cq
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 77
		goto a
	}
	oB = Xu
	goto sy
sz:
	oC = 0
	Xx = m.G1
	if Xx == 2 {
		goto sD
	}
	ag = a3
	wR = oC
	wS = oC
sE:
	XF = m.G1
	if XF == 2 {
		goto sF
	}
	oE = oC
sG:
	XM = m.G1
	if XM == 0 {
		goto sH
	}
	jU = wR
	jV = wS
sI:
	XS = m.G1
	wU = 0
	if base.B2i32(XS == wU)|base.B2i32(oE == wU) != 0 {
		goto sJ
	}
	jW = jU
sK:
	XV = m.G1
	if XV == 0 {
		goto sL
	}
	wY = jW
	wZ = jV
sM:
	XY = m.G1
	if base.B2i32(XY == 0)|base.B2i32(oE == 1) != 0 {
		goto sN
	}
d:
	X9 = m.G1
	if X9 == 1 {
		e = aM
		f = oB
		g = a3
		h = c
		i = cq
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 78
		goto a
	}
	goto sA
sD:
	Xy = m.G2
	Xz = m.G2
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)))
	*(*int32)(unsafe.Add(a, uint32(Xy))) = XA - 12
	XB = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(XB)))
	XC = *(*int32)(unsafe.Add(a, uint32(oD)))
	XD = *(*int32)(unsafe.Add(a, uint32(oD)+8))
	XE = *(*int32)(unsafe.Add(a, uint32(oD)+4))
	ag = XC
	wR = XE
	wS = XD
	goto sE
aN:
	X0 = m.G2
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)))
	*(*int32)(unsafe.Add(a, uint32(X1))) = w3
	X2 = m.G2
	X3 = m.G2
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)))
	*(*int32)(unsafe.Add(a, uint32(X2))) = X4 + 4
	X5 = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(X5)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = ag
	*(*int32)(unsafe.Add(a, uint32(oJ)+4)) = w1
	*(*int32)(unsafe.Add(a, uint32(oJ)+8)) = w2
	X6 = m.G2
	X7 = m.G2
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)))
	*(*int32)(unsafe.Add(a, uint32(X6))) = X8 + 12
	goto d
sF:
	XG = m.G2
	XH = m.G2
	XI = *(*int32)(unsafe.Add(a, uint32(XH)))
	*(*int32)(unsafe.Add(a, uint32(XG))) = XI - 4
	XJ = m.G2
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)))
	XL = *(*int32)(unsafe.Add(a, uint32(XK)))
	oE = XL
	goto sG
sH:
	XN = *(*int32)(unsafe.Add(a, _consts[19]))
	oF = *(*int32)(unsafe.Add(a, uint32(XN+552)))
	XO = *(*int32)(unsafe.Add(a, uint32(oF+444)))
	if uint32(ag) < uint32(XO) {
		goto d
	}
	XP = base.I32_rem_u_s(ag, int32(20))
	if XP != 0 {
		goto d
	}
	XQ = *(*int32)(unsafe.Add(a, uint32(oF+448)))
	if uint32(XQ) < uint32(ag) {
		goto d
	}
	oG = *(*int32)(unsafe.Add(a, uint32(oF+432)))
	if oG != 0 {
		goto sO
	}
	wT = 0
sP:
	jU = wT
	jV = oG + 8
	goto sI
sO:
	XR = *(*int32)(unsafe.Add(a, uint32(oG)))
	wT = XR
	goto sP
sJ:
	m.StepsLeft = b - 1
	XT = Fn7274(m, ag, jV, jU, 4, 1822)
	a = m.M
	b = m.StepsLeft
	XU = m.G1
	if XU == 1 {
		w1 = jU
		w2 = jV
		w3 = 0
		goto aN
	}
	jW = XT
	goto sK
sL:
	if jW == 0 {
		goto d
	}
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	if jX == 0 {
		goto d
	}
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(jX+2))))
	if wV == 0 {
		goto d
	}
	wW = *(*int32)(unsafe.Add(a, uint32(jX+28)))
	if uint32(ag) < uint32(wW) {
		goto d
	}
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(jX))))
	if uint32(wW+oH*wV) <= uint32(ag) {
		goto d
	}
	wX = 65532
	oI = ag & wX
	XW = base.I32_rem_u_s(oI, int32(20))
	XX = base.I32_rem_u_s((oI-XW)&wX, oH)
	if XX != 0 {
		goto d
	}
	wY = oH
	wZ = oI
	goto sM
sN:
	m.StepsLeft = b - 1
	Fn6386(m, ag)
	a = m.M
	b = m.StepsLeft
	w0 = 1
	XZ = m.G1
	if XZ == w0 {
		w1 = wY
		w2 = wZ
		w3 = w0
		goto aN
	}
	goto d
sB:
	*(*int32)(unsafe.Add(a, _consts[38])) = a3
	goto sC
bZ:
	Yc = *(*int32)(unsafe.Add(a, _consts[20]))
	jY = Yc
	goto b0
b1:
	w5 = Yd
	goto b2
b3:
	oK = jY
	oL = cq
sQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ye = m.G1
	if base.B2i32(Ye == 0)|base.B2i32(d == 79) != 0 {
		goto sR
	}
	cs = oK
sS:
	Yh = m.G1
	if Yh == 0 {
		goto sT
	}
	w7 = oL
sU:
	jZ = cs
	ct = w7
	goto b4
sR:
	m.StepsLeft = b - 1
	Yf = Fn5582(m, 16836815, 5)
	a = m.M
	b = m.StepsLeft
	Yg = m.G1
	if Yg == 1 {
		e = aM
		f = oK
		g = ah
		h = c
		i = oL
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 79
		goto a
	}
	cs = Yf
	goto sS
sT:
	*(*int32)(unsafe.Add(a, _consts[20])) = cs
	w6 = base.B2i32(cs == 0)
	if cs == 0 {
		oK = cs
		oL = w6
		goto sQ
	}
	w7 = w6
	goto sU
b5:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM
	goto b6
b7:
	w8 = 1
	m.StepsLeft = b - 1
	Yk = Fn6295(m, ah, jZ, w8, aj)
	a = m.M
	b = m.StepsLeft
	Yl = m.G1
	if Yl == w8 {
		e = aM
		f = jZ
		g = ah
		h = c
		i = ct
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 80
		goto a
	}
	C = Yk
	goto b8
b9:
	w9 = base.B2i32(C == 2)
	if C == 2 {
		fh = w9
		fi = C
		fj = ah
		fk = ct
		fl = Z
		fm = D
		fn = q
		fo = r
		fp = s
		goto h
	}
	oM = w9
	goto ca
cb:
	oN = 0
	Yo = m.G1
	if Yo == 2 {
		goto sV
	}
	aA = 1
	xa = oN
	xb = oN
sW:
	Yw = m.G1
	if Yw == 2 {
		goto sX
	}
	oP = oN
sY:
	YD = m.G1
	if YD == 0 {
		goto sZ
	}
	cu = xa
	eM = xb
s0:
	YE = m.G1
	if YE == 0 {
		goto s1
	}
	j3 = aA
	j4 = cu
	j5 = eM
s2:
	YK = m.G1
	xe = 0
	if base.B2i32(YK == xe)|base.B2i32(oP == xe) != 0 {
		goto s3
	}
	xf = j4
s4:
	eN = j3
	cv = xf
	eO = j5
E:
	YN = m.G1
	if YN == 0 {
		goto s5
	}
	xg = eN
	xh = cv
	xi = eO
s6:
	YO = m.G1
	if YO == 0 {
		goto s7
	}
	oR = xg
s8:
	YQ = m.G1
	if base.B2i32(YQ == 0)|base.B2i32(oP == 1) != 0 {
		goto s9
	}
ta:
	YS = m.G1
	if YS == 0 {
		goto tb
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Y2 = m.G1
	if Y2 == 1 {
		e = oM
		f = C
		g = ah
		h = c
		i = ct
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 81
		goto a
	}
	aa = xo
	goto cc
sV:
	Yp = m.G2
	Yq = m.G2
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	*(*int32)(unsafe.Add(a, uint32(Yp))) = Yr - 12
	Ys = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(Ys)))
	Yt = *(*int32)(unsafe.Add(a, uint32(oO)))
	Yu = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	Yv = *(*int32)(unsafe.Add(a, uint32(oO)+8))
	aA = Yt
	xa = Yv
	xb = Yu
	goto sW
aP:
	YT = m.G2
	YU = *(*int32)(unsafe.Add(a, uint32(YT)))
	*(*int32)(unsafe.Add(a, uint32(YU))) = xn
	YV = m.G2
	YW = m.G2
	YX = *(*int32)(unsafe.Add(a, uint32(YW)))
	*(*int32)(unsafe.Add(a, uint32(YV))) = YX + 4
	YY = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(YY)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = xk
	*(*int32)(unsafe.Add(a, uint32(oS)+4)) = xm
	*(*int32)(unsafe.Add(a, uint32(oS)+8)) = xl
	YZ = m.G2
	Y0 = m.G2
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)))
	*(*int32)(unsafe.Add(a, uint32(YZ))) = Y1 + 12
	xo = 0
	goto aO
sX:
	Yx = m.G2
	Yy = m.G2
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)))
	*(*int32)(unsafe.Add(a, uint32(Yx))) = Yz - 4
	YA = m.G2
	YB = *(*int32)(unsafe.Add(a, uint32(YA)))
	YC = *(*int32)(unsafe.Add(a, uint32(YB)))
	oP = YC
	goto sY
sZ:
	xc = 2
	cu = xc
	eM = base.B2i32(C == xc)
	goto s0
s1:
	if eM != 0 {
		eN = aA
		cv = cu
		eO = eM
		goto E
	}
	YF = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if YF == 0 {
		xg = aA
		xh = cu
		xi = eM
		goto s6
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if j0 <= aA {
		eN = aA
		cv = cu
		eO = j0
		goto E
	}
	if aA < 0 {
		goto tc
	}
	j1 = aA
td:
	xd = 2
	YG = *(*int32)(unsafe.Add(a, uint32(C+24)))
	j2 = *(*int32)(unsafe.Add(a, uint32(YG+j1<<(uint(xd)%32))))
	if j2 == -1 {
		eN = j1
		cv = xd
		eO = j2
		goto E
	}
	YH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	YI = *(*int32)(unsafe.Add(a, uint32(C+28)))
	YJ = *(*int32)(unsafe.Add(a, uint32(YI+j1<<2)))
	j3 = YJ - j2
	j4 = YH
	j5 = j2
	goto s2
tc:
	oQ = aA + j0
	if oQ <= 0 {
		eN = oQ
		cv = cu
		eO = j0
		goto E
	}
	j1 = oQ
	goto td
s3:
	m.StepsLeft = b - 1
	YL = Fn5304(m, j4, j5, j3)
	a = m.M
	b = m.StepsLeft
	YM = m.G1
	if YM == 1 {
		xk = j3
		xl = j4
		xm = j5
		xn = 0
		goto aP
	}
	xf = YL
	goto s4
s5:
	xo = cv
	goto aO
s7:
	YP = *(*int32)(unsafe.Add(a, _consts[17]))
	oR = YP
	goto s8
s9:
	m.StepsLeft = b - 1
	Fn2311(m, oR, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	xj = 1
	YR = m.G1
	if YR == xj {
		xk = oR
		xl = xh
		xm = xi
		xn = xj
		goto aP
	}
	goto ta
tb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	xp = 2
	oT = 0
	Y4 = m.G1
	if Y4 == xp {
		goto te
	}
	aB = xp
	xq = oT
	xr = oT
tf:
	Zc = m.G1
	if Zc == 2 {
		goto tg
	}
	oV = oT
th:
	Zj = m.G1
	if Zj == 0 {
		goto ti
	}
	cw = xq
	eP = xr
tj:
	Zk = m.G1
	if Zk == 0 {
		goto tk
	}
	j9 = aB
	ka = cw
	kb = eP
tl:
	Zq = m.G1
	xu = 0
	if base.B2i32(Zq == xu)|base.B2i32(oV == xu) != 0 {
		goto tm
	}
	xv = ka
tn:
	eQ = j9
	cx = xv
	eR = kb
F:
	Zt = m.G1
	if Zt == 0 {
		goto to
	}
	xw = eQ
	xx = cx
	xy = eR
tp:
	Zu = m.G1
	if Zu == 0 {
		goto tq
	}
	oX = xw
tr:
	Zw = m.G1
	if base.B2i32(Zw == 0)|base.B2i32(oV == 1) != 0 {
		goto ts
	}
tt:
	Zy = m.G1
	if Zy == 0 {
		goto tu
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ZI = m.G1
	if ZI == 1 {
		e = aa
		f = C
		g = ah
		h = c
		i = ct
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 82
		goto a
	}
	H = xE
	goto ce
te:
	Y5 = m.G2
	Y6 = m.G2
	Y7 = *(*int32)(unsafe.Add(a, uint32(Y6)))
	*(*int32)(unsafe.Add(a, uint32(Y5))) = Y7 - 12
	Y8 = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(Y8)))
	Y9 = *(*int32)(unsafe.Add(a, uint32(oU)))
	Za = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	Zb = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	aB = Y9
	xq = Zb
	xr = Za
	goto tf
aR:
	Zz = m.G2
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)))
	*(*int32)(unsafe.Add(a, uint32(ZA))) = xD
	ZB = m.G2
	ZC = m.G2
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)))
	*(*int32)(unsafe.Add(a, uint32(ZB))) = ZD + 4
	ZE = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(ZE)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = xA
	*(*int32)(unsafe.Add(a, uint32(oY)+4)) = xC
	*(*int32)(unsafe.Add(a, uint32(oY)+8)) = xB
	ZF = m.G2
	ZG = m.G2
	ZH = *(*int32)(unsafe.Add(a, uint32(ZG)))
	*(*int32)(unsafe.Add(a, uint32(ZF))) = ZH + 12
	xE = 0
	goto aQ
tg:
	Zd = m.G2
	Ze = m.G2
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)))
	*(*int32)(unsafe.Add(a, uint32(Zd))) = Zf - 4
	Zg = m.G2
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)))
	Zi = *(*int32)(unsafe.Add(a, uint32(Zh)))
	oV = Zi
	goto th
ti:
	xs = 2
	cw = xs
	eP = base.B2i32(C == xs)
	goto tj
tk:
	if eP != 0 {
		eQ = aB
		cx = cw
		eR = eP
		goto F
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if Zl == 0 {
		xw = aB
		xx = cw
		xy = eP
		goto tp
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if j6 <= aB {
		eQ = aB
		cx = cw
		eR = j6
		goto F
	}
	if aB < 0 {
		goto tv
	}
	j7 = aB
tw:
	xt = 2
	Zm = *(*int32)(unsafe.Add(a, uint32(C+24)))
	j8 = *(*int32)(unsafe.Add(a, uint32(Zm+j7<<(uint(xt)%32))))
	if j8 == -1 {
		eQ = j7
		cx = xt
		eR = j8
		goto F
	}
	Zn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	Zo = *(*int32)(unsafe.Add(a, uint32(C+28)))
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo+j7<<2)))
	j9 = Zp - j8
	ka = Zn
	kb = j8
	goto tl
tv:
	oW = aB + j6
	if oW <= 0 {
		eQ = oW
		cx = cw
		eR = j6
		goto F
	}
	j7 = oW
	goto tw
tm:
	m.StepsLeft = b - 1
	Zr = Fn5304(m, ka, kb, j9)
	a = m.M
	b = m.StepsLeft
	Zs = m.G1
	if Zs == 1 {
		xA = j9
		xB = ka
		xC = kb
		xD = 0
		goto aR
	}
	xv = Zr
	goto tn
to:
	xE = cx
	goto aQ
tq:
	Zv = *(*int32)(unsafe.Add(a, _consts[17]))
	oX = Zv
	goto tr
ts:
	m.StepsLeft = b - 1
	Fn2311(m, oX, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	xz = 1
	Zx = m.G1
	if Zx == xz {
		xA = oX
		xB = xx
		xC = xy
		xD = xz
		goto aR
	}
	goto tt
tu:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	oZ = 0
	ZK = m.G1
	if ZK == 2 {
		goto tx
	}
	aC = 3
	xF = oZ
	xG = oZ
ty:
	ZS = m.G1
	if ZS == 2 {
		goto tz
	}
	o1 = oZ
tA:
	ZZ = m.G1
	if ZZ == 0 {
		goto tB
	}
	cy = xF
	eS = xG
tC:
	Z0 = m.G1
	if Z0 == 0 {
		goto tD
	}
	kf = aC
	kg = cy
	kh = eS
tE:
	Z6 = m.G1
	xJ = 0
	if base.B2i32(Z6 == xJ)|base.B2i32(o1 == xJ) != 0 {
		goto tF
	}
	xK = kg
tG:
	eT = kf
	cz = xK
	eU = kh
G:
	Z9 = m.G1
	if Z9 == 0 {
		goto tH
	}
	xL = eT
	xM = cz
	xN = eU
tI:
	aaa = m.G1
	if aaa == 0 {
		goto tJ
	}
	o3 = xL
tK:
	aac = m.G1
	if base.B2i32(aac == 0)|base.B2i32(o1 == 1) != 0 {
		goto tL
	}
tM:
	aae = m.G1
	if aae == 0 {
		goto tN
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aao = m.G1
	if aao == 1 {
		e = aa
		f = C
		g = ah
		h = c
		i = H
		j = Z
		k = D
		l = q
		n = r
		o = s
		p = 83
		goto a
	}
	I = xT
	goto cg
tx:
	ZL = m.G2
	ZM = m.G2
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM)))
	*(*int32)(unsafe.Add(a, uint32(ZL))) = ZN - 12
	ZO = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(ZO)))
	ZP = *(*int32)(unsafe.Add(a, uint32(o0)))
	ZQ = *(*int32)(unsafe.Add(a, uint32(o0)+4))
	ZR = *(*int32)(unsafe.Add(a, uint32(o0)+8))
	aC = ZP
	xF = ZR
	xG = ZQ
	goto ty
aT:
	aaf = m.G2
	aag = *(*int32)(unsafe.Add(a, uint32(aaf)))
	*(*int32)(unsafe.Add(a, uint32(aag))) = xS
	aah = m.G2
	aai = m.G2
	aaj = *(*int32)(unsafe.Add(a, uint32(aai)))
	*(*int32)(unsafe.Add(a, uint32(aah))) = aaj + 4
	aak = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(aak)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = xP
	*(*int32)(unsafe.Add(a, uint32(o4)+4)) = xR
	*(*int32)(unsafe.Add(a, uint32(o4)+8)) = xQ
	aal = m.G2
	aam = m.G2
	aan = *(*int32)(unsafe.Add(a, uint32(aam)))
	*(*int32)(unsafe.Add(a, uint32(aal))) = aan + 12
	xT = 0
	goto aS
tz:
	ZT = m.G2
	ZU = m.G2
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)))
	*(*int32)(unsafe.Add(a, uint32(ZT))) = ZV - 4
	ZW = m.G2
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)))
	ZY = *(*int32)(unsafe.Add(a, uint32(ZX)))
	o1 = ZY
	goto tA
tB:
	xH = 2
	cy = xH
	eS = base.B2i32(C == xH)
	goto tC
tD:
	if eS != 0 {
		eT = aC
		cz = cy
		eU = eS
		goto G
	}
	Z1 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if Z1 == 0 {
		xL = aC
		xM = cy
		xN = eS
		goto tI
	}
	kc = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if kc <= aC {
		eT = aC
		cz = cy
		eU = kc
		goto G
	}
	if aC < 0 {
		goto tO
	}
	kd = aC
tP:
	xI = 2
	Z2 = *(*int32)(unsafe.Add(a, uint32(C+24)))
	ke = *(*int32)(unsafe.Add(a, uint32(Z2+kd<<(uint(xI)%32))))
	if ke == -1 {
		eT = kd
		cz = xI
		eU = ke
		goto G
	}
	Z3 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	Z4 = *(*int32)(unsafe.Add(a, uint32(C+28)))
	Z5 = *(*int32)(unsafe.Add(a, uint32(Z4+kd<<2)))
	kf = Z5 - ke
	kg = Z3
	kh = ke
	goto tE
tO:
	o2 = aC + kc
	if o2 <= 0 {
		eT = o2
		cz = cy
		eU = kc
		goto G
	}
	kd = o2
	goto tP
tF:
	m.StepsLeft = b - 1
	Z7 = Fn5304(m, kg, kh, kf)
	a = m.M
	b = m.StepsLeft
	Z8 = m.G1
	if Z8 == 1 {
		xP = kf
		xQ = kg
		xR = kh
		xS = 0
		goto aT
	}
	xK = Z7
	goto tG
tH:
	xT = cz
	goto aS
tJ:
	aab = *(*int32)(unsafe.Add(a, _consts[17]))
	o3 = aab
	goto tK
tL:
	m.StepsLeft = b - 1
	Fn2311(m, o3, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	xO = 1
	aad = m.G1
	if aad == xO {
		xP = o3
		xQ = xM
		xR = xN
		xS = xO
		goto aT
	}
	goto tM
tN:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	o5 = 0
	aaq = m.G1
	if aaq == 2 {
		goto tQ
	}
	aD = 4
	xU = o5
	xV = o5
tR:
	aay = m.G1
	if aay == 2 {
		goto tS
	}
	o7 = o5
tT:
	aaF = m.G1
	if aaF == 0 {
		goto tU
	}
	cA = xU
	eV = xV
tV:
	aaG = m.G1
	if aaG == 0 {
		goto tW
	}
	kl = aD
	km = cA
	kn = eV
tX:
	aaM = m.G1
	xY = 0
	if base.B2i32(aaM == xY)|base.B2i32(o7 == xY) != 0 {
		goto tY
	}
	xZ = km
tZ:
	eW = kl
	cB = xZ
	eX = kn
H:
	aaP = m.G1
	if aaP == 0 {
		goto t0
	}
	x0 = eW
	x1 = cB
	x2 = eX
t1:
	aaQ = m.G1
	if aaQ == 0 {
		goto t2
	}
	o9 = x0
t3:
	aaS = m.G1
	if base.B2i32(aaS == 0)|base.B2i32(o7 == 1) != 0 {
		goto t4
	}
t5:
	aaU = m.G1
	if aaU == 0 {
		goto t6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aa4 = m.G1
	if aa4 == 1 {
		e = aa
		f = C
		g = ah
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 84
		goto a
	}
	J = x8
	goto ci
tQ:
	aar = m.G2
	aas = m.G2
	aat = *(*int32)(unsafe.Add(a, uint32(aas)))
	*(*int32)(unsafe.Add(a, uint32(aar))) = aat - 12
	aau = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(aau)))
	aav = *(*int32)(unsafe.Add(a, uint32(o6)))
	aaw = *(*int32)(unsafe.Add(a, uint32(o6)+4))
	aax = *(*int32)(unsafe.Add(a, uint32(o6)+8))
	aD = aav
	xU = aax
	xV = aaw
	goto tR
aV:
	aaV = m.G2
	aaW = *(*int32)(unsafe.Add(a, uint32(aaV)))
	*(*int32)(unsafe.Add(a, uint32(aaW))) = x7
	aaX = m.G2
	aaY = m.G2
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)))
	*(*int32)(unsafe.Add(a, uint32(aaX))) = aaZ + 4
	aa0 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(aa0)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = x4
	*(*int32)(unsafe.Add(a, uint32(pa)+4)) = x6
	*(*int32)(unsafe.Add(a, uint32(pa)+8)) = x5
	aa1 = m.G2
	aa2 = m.G2
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)))
	*(*int32)(unsafe.Add(a, uint32(aa1))) = aa3 + 12
	x8 = 0
	goto aU
tS:
	aaz = m.G2
	aaA = m.G2
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA)))
	*(*int32)(unsafe.Add(a, uint32(aaz))) = aaB - 4
	aaC = m.G2
	aaD = *(*int32)(unsafe.Add(a, uint32(aaC)))
	aaE = *(*int32)(unsafe.Add(a, uint32(aaD)))
	o7 = aaE
	goto tT
tU:
	xW = 2
	cA = xW
	eV = base.B2i32(C == xW)
	goto tV
tW:
	if eV != 0 {
		eW = aD
		cB = cA
		eX = eV
		goto H
	}
	aaH = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if aaH == 0 {
		x0 = aD
		x1 = cA
		x2 = eV
		goto t1
	}
	ki = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if ki <= aD {
		eW = aD
		cB = cA
		eX = ki
		goto H
	}
	if aD < 0 {
		goto t7
	}
	kj = aD
t8:
	xX = 2
	aaI = *(*int32)(unsafe.Add(a, uint32(C+24)))
	kk = *(*int32)(unsafe.Add(a, uint32(aaI+kj<<(uint(xX)%32))))
	if kk == -1 {
		eW = kj
		cB = xX
		eX = kk
		goto H
	}
	aaJ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aaK = *(*int32)(unsafe.Add(a, uint32(C+28)))
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK+kj<<2)))
	kl = aaL - kk
	km = aaJ
	kn = kk
	goto tX
t7:
	o8 = aD + ki
	if o8 <= 0 {
		eW = o8
		cB = cA
		eX = ki
		goto H
	}
	kj = o8
	goto t8
tY:
	m.StepsLeft = b - 1
	aaN = Fn5304(m, km, kn, kl)
	a = m.M
	b = m.StepsLeft
	aaO = m.G1
	if aaO == 1 {
		x4 = kl
		x5 = km
		x6 = kn
		x7 = 0
		goto aV
	}
	xZ = aaN
	goto tZ
t0:
	x8 = cB
	goto aU
t2:
	aaR = *(*int32)(unsafe.Add(a, _consts[17]))
	o9 = aaR
	goto t3
t4:
	m.StepsLeft = b - 1
	Fn2311(m, o9, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	x3 = 1
	aaT = m.G1
	if aaT == x3 {
		x4 = o9
		x5 = x1
		x6 = x2
		x7 = x3
		goto aV
	}
	goto t5
t6:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	ko = C
	goto ck
cl:
	if ko != 0 {
		yk = aa
		pf = ko
		goto cx
	}
	aa7 = *(*int32)(unsafe.Add(a, _consts[39]))
	kp = aa7
	goto cm
cn:
	x9 = aa8
	goto co
cp:
	pb = kp
t9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa9 = m.G1
	if base.B2i32(aa9 == 0)|base.B2i32(d == 85) != 0 {
		goto ua
	}
	eY = pb
ub:
	abc = m.G1
	if abc == 0 {
		goto uc
	}
ud:
	kq = eY
	goto cq
ua:
	m.StepsLeft = b - 1
	aba = Fn5582(m, 16821677, 3)
	a = m.M
	b = m.StepsLeft
	abb = m.G1
	if abb == 1 {
		e = aa
		f = pb
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 85
		goto a
	}
	eY = aba
	goto ub
uc:
	*(*int32)(unsafe.Add(a, _consts[39])) = eY
	if eY == 0 {
		pb = eY
		goto t9
	}
	goto ud
cr:
	m.StepsLeft = b - 1
	abe = Fn5587(m, kq)
	a = m.M
	b = m.StepsLeft
	abf = m.G1
	if abf == 1 {
		e = aa
		f = kq
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 86
		goto a
	}
	eZ = abe
	goto cs
ct:
	e0 = 0
	abh = m.G1
	if abh == 2 {
		goto ue
	}
	pc = aa
	cD = 10
	kr = e0
	ya = e0
	ks = e0
	kt = e0
uf:
	abs = m.G1
	if abs == 2 {
		goto ug
	}
	e1 = e0
uh:
	abz = m.G1
	if abz == 0 {
		goto ui
	}
	kv = pc
	a4 = ya
uj:
	abB = m.G1
	yb = 0
	if base.B2i32(abB == yb)|base.B2i32(e1 == yb) != 0 {
		goto uk
	}
	yc = kv
ul:
	abE = m.G1
	if abE == 0 {
		goto um
	}
	kw = yc
un:
	abG = m.G1
	if base.B2i32(abG == 0)|base.B2i32(e1 == 1) != 0 {
		goto uo
	}
up:
	abI = m.G1
	if abI == 0 {
		goto uq
	}
	kx = kw
	ky = ks
	kz = kt
ur:
	abM = m.G1
	if base.B2i32(abM == 0)|base.B2i32(e1 == 2) != 0 {
		goto us
	}
	e2 = kx
ut:
	abP = m.G1
	if abP != 0 {
		goto uu
	}
	pe = base.B2i32(kr == 0)
uv:
	abQ = m.G1
	if abQ == 0 {
		goto uw
	}
	kA = e2
ux:
	abS = m.G1
	if base.B2i32(abS == 0)|base.B2i32(e1 == 3) != 0 {
		goto uy
	}
uz:
	abU = m.G1
	if abU == 0 {
		goto uA
	}
	kB = kA
aW:
	abV = m.G1
	if abV == 0 {
		goto uB
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ab5 = m.G1
	if ab5 == 1 {
		e = aa
		f = eZ
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 87
		goto a
	}
	kH = yi
	goto cu
ue:
	abi = m.G2
	abj = m.G2
	abk = *(*int32)(unsafe.Add(a, uint32(abj)))
	*(*int32)(unsafe.Add(a, uint32(abi))) = abk - 24
	abl = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(abl)))
	abm = *(*int32)(unsafe.Add(a, uint32(cC)))
	abn = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	abo = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	abp = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	abq = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	abr = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	pc = abm
	cD = abr
	kr = abn
	ya = abo
	ks = abp
	kt = abq
	goto uf
I:
	abW = m.G2
	abX = *(*int32)(unsafe.Add(a, uint32(abW)))
	*(*int32)(unsafe.Add(a, uint32(abX))) = kG
	abY = m.G2
	abZ = m.G2
	ab0 = *(*int32)(unsafe.Add(a, uint32(abZ)))
	*(*int32)(unsafe.Add(a, uint32(abY))) = ab0 + 4
	ab1 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(ab1)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = kC
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = kr
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = kE
	*(*int32)(unsafe.Add(a, uint32(cE)+20)) = kF
	ab2 = m.G2
	ab3 = m.G2
	ab4 = *(*int32)(unsafe.Add(a, uint32(ab3)))
	*(*int32)(unsafe.Add(a, uint32(ab2))) = ab4 + 24
	yi = 0
	goto aX
ug:
	abt = m.G2
	abu = m.G2
	abv = *(*int32)(unsafe.Add(a, uint32(abu)))
	*(*int32)(unsafe.Add(a, uint32(abt))) = abv - 4
	abw = m.G2
	abx = *(*int32)(unsafe.Add(a, uint32(abw)))
	aby = *(*int32)(unsafe.Add(a, uint32(abx)))
	e1 = aby
	goto uh
ui:
	abA = m.G0
	ku = abA - 16
	m.G0 = ku
	*(*int32)(unsafe.Add(a, uint32(ku)+12)) = pc
	kv = ku + 12
	a4 = ku
	goto uj
uk:
	m.StepsLeft = b - 1
	abC = Fn5289(m, kv)
	a = m.M
	b = m.StepsLeft
	abD = m.G1
	if abD == 1 {
		kC = kv
		kD = cD
		kE = ks
		kF = kt
		kG = 0
		goto I
	}
	yc = abC
	goto ul
um:
	abF = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kw = abF
	goto un
uo:
	m.StepsLeft = b - 1
	Fn5293(m, kw)
	a = m.M
	b = m.StepsLeft
	yd = 1
	abH = m.G1
	if abH == yd {
		kC = kw
		kD = cD
		kE = ks
		kF = kt
		kG = yd
		goto I
	}
	goto up
uq:
	pd = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ye = pd + 12
	abJ = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+1)))
	if abJ&32 != 0 {
		goto uC
	}
	yf = ye
uD:
	if kr != 0 {
		goto uE
	}
	yg = a4 + 8
uF:
	abL = *(*int32)(unsafe.Add(a, uint32(pd+8)))
	kx = abL
	ky = yf
	kz = yg
	goto ur
uC:
	abK = *(*int32)(unsafe.Add(a, uint32(ye)))
	yf = abK
	goto uD
uE:
	yg = 0
	goto uF
us:
	m.StepsLeft = b - 1
	abN = Fn1589(m, ky, kx, kz, 0, cD, 7)
	a = m.M
	b = m.StepsLeft
	abO = m.G1
	if abO == 1 {
		kC = kx
		kD = cD
		kE = ky
		kF = kz
		kG = 2
		goto I
	}
	e2 = abN
	goto ut
uu:
	pe = cD
	goto uv
uw:
	if pe != 0 {
		kB = e2
		goto aW
	}
	if e2 != 2 {
		kB = e2
		goto aW
	}
	abR = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kA = abR
	goto ux
uy:
	m.StepsLeft = b - 1
	Fn1594(m, kA)
	a = m.M
	b = m.StepsLeft
	abT = m.G1
	if abT == 1 {
		kC = kA
		kD = pe
		kE = ky
		kF = kz
		kG = 3
		goto I
	}
	goto uz
uA:
	base.Wasm_trap_unreachable()
	for {
	}
uB:
	m.G0 = a4 + 16
	if kB == 2 {
		goto uG
	}
	yh = kB
uH:
	yi = yh
	goto aX
uG:
	yh = 1
	goto uH
cv:
	m.StepsLeft = b - 1
	ab7 = Fn2883(m, c, eZ, kH)
	a = m.M
	b = m.StepsLeft
	ab8 = m.G1
	if ab8 == 1 {
		e = kH
		f = eZ
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 88
		goto a
	}
	yj = ab7
	goto cw
cy:
	e3 = yk
	goto cz
cA:
	if e3 != 0 {
		yy = e3
		pm = pf
		goto cM
	}
	acb = *(*int32)(unsafe.Add(a, _consts[40]))
	kI = acb
	goto cB
cC:
	yl = acc
	goto cD
cE:
	pg = e3
	ph = kI
uI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acd = m.G1
	if base.B2i32(acd == 0)|base.B2i32(d == 89) != 0 {
		goto uJ
	}
	cF = ph
uK:
	acg = m.G1
	if acg == 0 {
		goto uL
	}
	yn = pg
uM:
	pi = yn
	e4 = cF
	goto cF
uJ:
	m.StepsLeft = b - 1
	ace = Fn5582(m, 16780213, 4)
	a = m.M
	b = m.StepsLeft
	acf = m.G1
	if acf == 1 {
		e = pg
		f = ph
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 89
		goto a
	}
	cF = ace
	goto uK
uL:
	*(*int32)(unsafe.Add(a, _consts[40])) = cF
	ym = base.B2i32(cF == 0)
	if cF == 0 {
		pg = ym
		ph = cF
		goto uI
	}
	yn = ym
	goto uM
cG:
	m.StepsLeft = b - 1
	aci = Fn5587(m, e4)
	a = m.M
	b = m.StepsLeft
	acj = m.G1
	if acj == 1 {
		e = pi
		f = e4
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 90
		goto a
	}
	e5 = aci
	goto cH
cI:
	e6 = 0
	acl = m.G1
	if acl == 2 {
		goto uN
	}
	pj = H
	cH = 10
	kJ = e6
	yo = e6
	kK = e6
	kL = e6
uO:
	acw = m.G1
	if acw == 2 {
		goto uP
	}
	e7 = e6
uQ:
	acD = m.G1
	if acD == 0 {
		goto uR
	}
	kN = pj
	a5 = yo
uS:
	acF = m.G1
	yp = 0
	if base.B2i32(acF == yp)|base.B2i32(e7 == yp) != 0 {
		goto uT
	}
	yq = kN
uU:
	acI = m.G1
	if acI == 0 {
		goto uV
	}
	kO = yq
uW:
	acK = m.G1
	if base.B2i32(acK == 0)|base.B2i32(e7 == 1) != 0 {
		goto uX
	}
uY:
	acM = m.G1
	if acM == 0 {
		goto uZ
	}
	kP = kO
	kQ = kK
	kR = kL
u0:
	acQ = m.G1
	if base.B2i32(acQ == 0)|base.B2i32(e7 == 2) != 0 {
		goto u1
	}
	e8 = kP
u2:
	acT = m.G1
	if acT != 0 {
		goto u3
	}
	pl = base.B2i32(kJ == 0)
u4:
	acU = m.G1
	if acU == 0 {
		goto u5
	}
	kS = e8
u6:
	acW = m.G1
	if base.B2i32(acW == 0)|base.B2i32(e7 == 3) != 0 {
		goto u7
	}
u8:
	acY = m.G1
	if acY == 0 {
		goto u9
	}
	kT = kS
aY:
	acZ = m.G1
	if acZ == 0 {
		goto va
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ac9 = m.G1
	if ac9 == 1 {
		e = e5
		f = e4
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 91
		goto a
	}
	kZ = yw
	goto cJ
uN:
	acm = m.G2
	acn = m.G2
	aco = *(*int32)(unsafe.Add(a, uint32(acn)))
	*(*int32)(unsafe.Add(a, uint32(acm))) = aco - 24
	acp = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(acp)))
	acq = *(*int32)(unsafe.Add(a, uint32(cG)))
	acr = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	acs = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	act = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	acu = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	acv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	pj = acq
	cH = acv
	kJ = acr
	yo = acs
	kK = act
	kL = acu
	goto uO
J:
	ac0 = m.G2
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)))
	*(*int32)(unsafe.Add(a, uint32(ac1))) = kY
	ac2 = m.G2
	ac3 = m.G2
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)))
	*(*int32)(unsafe.Add(a, uint32(ac2))) = ac4 + 4
	ac5 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(ac5)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = kU
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = kV
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = kJ
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = kW
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = kX
	ac6 = m.G2
	ac7 = m.G2
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7)))
	*(*int32)(unsafe.Add(a, uint32(ac6))) = ac8 + 24
	yw = 0
	goto aZ
uP:
	acx = m.G2
	acy = m.G2
	acz = *(*int32)(unsafe.Add(a, uint32(acy)))
	*(*int32)(unsafe.Add(a, uint32(acx))) = acz - 4
	acA = m.G2
	acB = *(*int32)(unsafe.Add(a, uint32(acA)))
	acC = *(*int32)(unsafe.Add(a, uint32(acB)))
	e7 = acC
	goto uQ
uR:
	acE = m.G0
	kM = acE - 16
	m.G0 = kM
	*(*int32)(unsafe.Add(a, uint32(kM)+12)) = pj
	kN = kM + 12
	a5 = kM
	goto uS
uT:
	m.StepsLeft = b - 1
	acG = Fn5289(m, kN)
	a = m.M
	b = m.StepsLeft
	acH = m.G1
	if acH == 1 {
		kU = kN
		kV = cH
		kW = kK
		kX = kL
		kY = 0
		goto J
	}
	yq = acG
	goto uU
uV:
	acJ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kO = acJ
	goto uW
uX:
	m.StepsLeft = b - 1
	Fn5293(m, kO)
	a = m.M
	b = m.StepsLeft
	yr = 1
	acL = m.G1
	if acL == yr {
		kU = kO
		kV = cH
		kW = kK
		kX = kL
		kY = yr
		goto J
	}
	goto uY
uZ:
	pk = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ys = pk + 12
	acN = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+1)))
	if acN&32 != 0 {
		goto vb
	}
	yt = ys
vc:
	if kJ != 0 {
		goto vd
	}
	yu = a5 + 8
ve:
	acP = *(*int32)(unsafe.Add(a, uint32(pk+8)))
	kP = acP
	kQ = yt
	kR = yu
	goto u0
vb:
	acO = *(*int32)(unsafe.Add(a, uint32(ys)))
	yt = acO
	goto vc
vd:
	yu = 0
	goto ve
u1:
	m.StepsLeft = b - 1
	acR = Fn1589(m, kQ, kP, kR, 0, cH, 7)
	a = m.M
	b = m.StepsLeft
	acS = m.G1
	if acS == 1 {
		kU = kP
		kV = cH
		kW = kQ
		kX = kR
		kY = 2
		goto J
	}
	e8 = acR
	goto u2
u3:
	pl = cH
	goto u4
u5:
	if pl != 0 {
		kT = e8
		goto aY
	}
	if e8 != 2 {
		kT = e8
		goto aY
	}
	acV = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kS = acV
	goto u6
u7:
	m.StepsLeft = b - 1
	Fn1594(m, kS)
	a = m.M
	b = m.StepsLeft
	acX = m.G1
	if acX == 1 {
		kU = kS
		kV = pl
		kW = kQ
		kX = kR
		kY = 3
		goto J
	}
	goto u8
u9:
	base.Wasm_trap_unreachable()
	for {
	}
va:
	m.G0 = a5 + 16
	if kT == 2 {
		goto vf
	}
	yv = kT
vg:
	yw = yv
	goto aZ
vf:
	yv = 1
	goto vg
cK:
	m.StepsLeft = b - 1
	adb = Fn2883(m, c, e5, kZ)
	a = m.M
	b = m.StepsLeft
	adc = m.G1
	if adc == 1 {
		e = e5
		f = kZ
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 92
		goto a
	}
	yx = adb
	goto cL
cN:
	e9 = yy
	goto cO
cP:
	if e9 != 0 {
		yM = e9
		pt = pm
		goto c1
	}
	adf = *(*int32)(unsafe.Add(a, _consts[41]))
	k0 = adf
	goto cQ
cR:
	yz = adg
	goto cS
cT:
	pn = e9
	po = k0
vh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adh = m.G1
	if base.B2i32(adh == 0)|base.B2i32(d == 93) != 0 {
		goto vi
	}
	cJ = po
vj:
	adk = m.G1
	if adk == 0 {
		goto vk
	}
	yB = pn
vl:
	pp = yB
	fa = cJ
	goto cU
vi:
	m.StepsLeft = b - 1
	adi = Fn5582(m, 16780213, 4)
	a = m.M
	b = m.StepsLeft
	adj = m.G1
	if adj == 1 {
		e = pn
		f = po
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 93
		goto a
	}
	cJ = adi
	goto vj
vk:
	*(*int32)(unsafe.Add(a, _consts[41])) = cJ
	yA = base.B2i32(cJ == 0)
	if cJ == 0 {
		pn = yA
		po = cJ
		goto vh
	}
	yB = yA
	goto vl
cV:
	m.StepsLeft = b - 1
	adm = Fn5587(m, fa)
	a = m.M
	b = m.StepsLeft
	adn = m.G1
	if adn == 1 {
		e = pp
		f = fa
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 94
		goto a
	}
	fb = adm
	goto cW
cX:
	fc = 0
	adp = m.G1
	if adp == 2 {
		goto vm
	}
	pq = I
	cL = 10
	k1 = fc
	yC = fc
	k2 = fc
	k3 = fc
vn:
	adA = m.G1
	if adA == 2 {
		goto vo
	}
	fd = fc
vp:
	adH = m.G1
	if adH == 0 {
		goto vq
	}
	k5 = pq
	a6 = yC
vr:
	adJ = m.G1
	yD = 0
	if base.B2i32(adJ == yD)|base.B2i32(fd == yD) != 0 {
		goto vs
	}
	yE = k5
vt:
	adM = m.G1
	if adM == 0 {
		goto vu
	}
	k6 = yE
vv:
	adO = m.G1
	if base.B2i32(adO == 0)|base.B2i32(fd == 1) != 0 {
		goto vw
	}
vx:
	adQ = m.G1
	if adQ == 0 {
		goto vy
	}
	k7 = k6
	k8 = k2
	k9 = k3
vz:
	adU = m.G1
	if base.B2i32(adU == 0)|base.B2i32(fd == 2) != 0 {
		goto vA
	}
	fe = k7
vB:
	adX = m.G1
	if adX != 0 {
		goto vC
	}
	ps = base.B2i32(k1 == 0)
vD:
	adY = m.G1
	if adY == 0 {
		goto vE
	}
	la = fe
vF:
	ad0 = m.G1
	if base.B2i32(ad0 == 0)|base.B2i32(fd == 3) != 0 {
		goto vG
	}
vH:
	ad2 = m.G1
	if ad2 == 0 {
		goto vI
	}
	lb = la
a0:
	ad3 = m.G1
	if ad3 == 0 {
		goto vJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aed = m.G1
	if aed == 1 {
		e = fb
		f = fa
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 95
		goto a
	}
	lh = yK
	goto cY
vm:
	adq = m.G2
	adr = m.G2
	ads = *(*int32)(unsafe.Add(a, uint32(adr)))
	*(*int32)(unsafe.Add(a, uint32(adq))) = ads - 24
	adt = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(adt)))
	adu = *(*int32)(unsafe.Add(a, uint32(cK)))
	adv = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	adw = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	adx = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	ady = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	adz = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	pq = adu
	cL = adz
	k1 = adv
	yC = adw
	k2 = adx
	k3 = ady
	goto vn
K:
	ad4 = m.G2
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)))
	*(*int32)(unsafe.Add(a, uint32(ad5))) = lg
	ad6 = m.G2
	ad7 = m.G2
	ad8 = *(*int32)(unsafe.Add(a, uint32(ad7)))
	*(*int32)(unsafe.Add(a, uint32(ad6))) = ad8 + 4
	ad9 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ad9)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = lc
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = ld
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = k1
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = le
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = lf
	aea = m.G2
	aeb = m.G2
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)))
	*(*int32)(unsafe.Add(a, uint32(aea))) = aec + 24
	yK = 0
	goto a1
vo:
	adB = m.G2
	adC = m.G2
	adD = *(*int32)(unsafe.Add(a, uint32(adC)))
	*(*int32)(unsafe.Add(a, uint32(adB))) = adD - 4
	adE = m.G2
	adF = *(*int32)(unsafe.Add(a, uint32(adE)))
	adG = *(*int32)(unsafe.Add(a, uint32(adF)))
	fd = adG
	goto vp
vq:
	adI = m.G0
	k4 = adI - 16
	m.G0 = k4
	*(*int32)(unsafe.Add(a, uint32(k4)+12)) = pq
	k5 = k4 + 12
	a6 = k4
	goto vr
vs:
	m.StepsLeft = b - 1
	adK = Fn5289(m, k5)
	a = m.M
	b = m.StepsLeft
	adL = m.G1
	if adL == 1 {
		lc = k5
		ld = cL
		le = k2
		lf = k3
		lg = 0
		goto K
	}
	yE = adK
	goto vt
vu:
	adN = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	k6 = adN
	goto vv
vw:
	m.StepsLeft = b - 1
	Fn5293(m, k6)
	a = m.M
	b = m.StepsLeft
	yF = 1
	adP = m.G1
	if adP == yF {
		lc = k6
		ld = cL
		le = k2
		lf = k3
		lg = yF
		goto K
	}
	goto vx
vy:
	pr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	yG = pr + 12
	adR = int32(*(*uint8)(unsafe.Add(a, uint32(pr)+1)))
	if adR&32 != 0 {
		goto vK
	}
	yH = yG
vL:
	if k1 != 0 {
		goto vM
	}
	yI = a6 + 8
vN:
	adT = *(*int32)(unsafe.Add(a, uint32(pr+8)))
	k7 = adT
	k8 = yH
	k9 = yI
	goto vz
vK:
	adS = *(*int32)(unsafe.Add(a, uint32(yG)))
	yH = adS
	goto vL
vM:
	yI = 0
	goto vN
vA:
	m.StepsLeft = b - 1
	adV = Fn1589(m, k8, k7, k9, 0, cL, 7)
	a = m.M
	b = m.StepsLeft
	adW = m.G1
	if adW == 1 {
		lc = k7
		ld = cL
		le = k8
		lf = k9
		lg = 2
		goto K
	}
	fe = adV
	goto vB
vC:
	ps = cL
	goto vD
vE:
	if ps != 0 {
		lb = fe
		goto a0
	}
	if fe != 2 {
		lb = fe
		goto a0
	}
	adZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	la = adZ
	goto vF
vG:
	m.StepsLeft = b - 1
	Fn1594(m, la)
	a = m.M
	b = m.StepsLeft
	ad1 = m.G1
	if ad1 == 1 {
		lc = la
		ld = ps
		le = k8
		lf = k9
		lg = 3
		goto K
	}
	goto vH
vI:
	base.Wasm_trap_unreachable()
	for {
	}
vJ:
	m.G0 = a6 + 16
	if lb == 2 {
		goto vO
	}
	yJ = lb
vP:
	yK = yJ
	goto a1
vO:
	yJ = 1
	goto vP
cZ:
	m.StepsLeft = b - 1
	aef = Fn2883(m, c, fb, lh)
	a = m.M
	b = m.StepsLeft
	aeg = m.G1
	if aeg == 1 {
		e = fb
		f = lh
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 96
		goto a
	}
	yL = aef
	goto c0
c2:
	yN = base.B2i32(J == 2)
	if J == 2 {
		fh = yN
		fi = pt
		fj = J
		fk = H
		fl = I
		fm = D
		fn = q
		fo = r
		fp = s
		goto h
	}
	aei = *(*int32)(unsafe.Add(a, _consts[42]))
	pu = yN
	li = aei
	goto c3
c4:
	yO = aej
	goto c5
c6:
	pv = pu
	pw = li
vQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aek = m.G1
	if base.B2i32(aek == 0)|base.B2i32(d == 97) != 0 {
		goto vR
	}
	cN = pw
vS:
	aen = m.G1
	if aen == 0 {
		goto vT
	}
	yQ = pv
vU:
	px = yQ
	ff = cN
	goto c7
vR:
	m.StepsLeft = b - 1
	ael = Fn5582(m, 16850402, 4)
	a = m.M
	b = m.StepsLeft
	aem = m.G1
	if aem == 1 {
		e = pv
		f = pw
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 97
		goto a
	}
	cN = ael
	goto vS
vT:
	*(*int32)(unsafe.Add(a, _consts[42])) = cN
	yP = base.B2i32(cN == 0)
	if cN == 0 {
		pv = yP
		pw = cN
		goto vQ
	}
	yQ = yP
	goto vU
c8:
	m.StepsLeft = b - 1
	aep = Fn5587(m, ff)
	a = m.M
	b = m.StepsLeft
	aeq = m.G1
	if aeq == 1 {
		e = px
		f = ff
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 98
		goto a
	}
	lj = aep
	goto c9
da:
	m.StepsLeft = b - 1
	aes = Fn2883(m, c, lj, J)
	a = m.M
	b = m.StepsLeft
	aet = m.G1
	if aet == 1 {
		e = lj
		f = ff
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 99
		goto a
	}
	py = aes
	goto db
dc:
	pz = *(*int32)(unsafe.Add(a, _consts[43]))
	if pz != 0 {
		a7 = py
		aE = pz
		ai = J
		aF = H
		aG = I
		aH = D
		aI = q
		aJ = r
		aK = s
		goto e
	}
	yR = pz
	goto dd
df:
	m.StepsLeft = b - 1
	aew = Fn5582(m, 16791126, 6)
	a = m.M
	b = m.StepsLeft
	aex = m.G1
	if aex == 1 {
		e = pA
		f = pB
		g = J
		h = c
		i = H
		j = I
		k = D
		l = q
		n = r
		o = s
		p = 100
		goto a
	}
	cO = aew
	goto dg
dh:
	*(*int32)(unsafe.Add(a, _consts[43])) = cO
	yS = base.B2i32(cO == 0)
	if cO == 0 {
		pA = yS
		pB = cO
		goto de
	}
	yT = yS
	goto di
dj:
	m.StepsLeft = b - 1
	aeA = Fn5587(m, aE)
	a = m.M
	b = m.StepsLeft
	aeB = m.G1
	if aeB == 1 {
		e = a7
		f = aE
		g = ai
		h = c
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = 101
		goto a
	}
	fg = aeA
	goto dk
dl:
	m.StepsLeft = b - 1
	aeD = Fn368(m, ai)
	a = m.M
	b = m.StepsLeft
	aeE = m.G1
	if aeE == 1 {
		e = fg
		f = aE
		g = ai
		h = c
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = 102
		goto a
	}
	lk = aeD
	goto dm
dn:
	m.StepsLeft = b - 1
	aeG = Fn2883(m, c, fg, lk)
	a = m.M
	b = m.StepsLeft
	aeH = m.G1
	if aeH == 1 {
		e = fg
		f = lk
		g = ai
		h = c
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = 103
		goto a
	}
	goto do
dp:
	pC = 0
	aeJ = m.G1
	if aeJ == 2 {
		goto vV
	}
	pE = lt
	yU = pC
	yV = pC
vW:
	aeR = m.G1
	if aeR == 2 {
		goto vX
	}
	yW = pC
vY:
	aeY = m.G1
	if aeY == 0 {
		goto vZ
	}
	pH = yU
	pI = yV
v0:
	afb = m.G1
	yZ = 0
	if base.B2i32(afb == yZ)|base.B2i32(yW == yZ) != 0 {
		goto v1
	}
a2:
	afm = m.G1
	if afm == 1 {
		e = fh
		f = fi
		g = fj
		h = c
		i = fk
		j = fl
		k = fm
		l = fn
		n = fo
		o = fp
		p = 104
		goto a
	}
	goto dq
vV:
	aeK = m.G2
	aeL = m.G2
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)))
	*(*int32)(unsafe.Add(a, uint32(aeK))) = aeM - 12
	aeN = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(aeN)))
	aeO = *(*int32)(unsafe.Add(a, uint32(pD)))
	aeP = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	aeQ = *(*int32)(unsafe.Add(a, uint32(pD)+8))
	pE = aeO
	yU = aeP
	yV = aeQ
	goto vW
v2:
	afd = m.G2
	afe = *(*int32)(unsafe.Add(a, uint32(afd)))
	*(*int32)(unsafe.Add(a, uint32(afe))) = 0
	aff = m.G2
	afg = m.G2
	afh = *(*int32)(unsafe.Add(a, uint32(afg)))
	*(*int32)(unsafe.Add(a, uint32(aff))) = afh + 4
	afi = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(afi)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pE
	*(*int32)(unsafe.Add(a, uint32(pJ)+4)) = pH
	*(*int32)(unsafe.Add(a, uint32(pJ)+8)) = pI
	afj = m.G2
	afk = m.G2
	afl = *(*int32)(unsafe.Add(a, uint32(afk)))
	*(*int32)(unsafe.Add(a, uint32(afj))) = afl + 12
	goto a2
vX:
	aeS = m.G2
	aeT = m.G2
	aeU = *(*int32)(unsafe.Add(a, uint32(aeT)))
	*(*int32)(unsafe.Add(a, uint32(aeS))) = aeU - 4
	aeV = m.G2
	aeW = *(*int32)(unsafe.Add(a, uint32(aeV)))
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)))
	yW = aeX
	goto vY
vZ:
	ll = *(*int32)(unsafe.Add(a, _consts[1]))
	aeZ = *(*int32)(unsafe.Add(a, uint32(ll+8)))
	a8 = aeZ
v3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ae0 != 0 {
		goto v4
	}
v5:
	ae2 = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)))
	if ae3&2147418113 == 1717960705 {
		goto v6
	}
	yX = a8 + 28
	ae6 = *(*int32)(unsafe.Add(a, uint32(ll)))
	ae7 = *(*int32)(unsafe.Add(a, uint32(ll+4)))
	if uint32(yX) < uint32(ae6+ae7<<2) {
		a8 = yX
		goto v3
	}
	lm = 0
N:
	pH = lm
	pI = ll
	goto v0
v7:
	pF = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(pF))))
	if ae8&2 != 0 {
		lm = pF
		goto N
	}
	yY = pF
v8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae9 = *(*int32)(unsafe.Add(a, uint32(yY-4)))
	pG = ae9 & -4
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(pG))))
	if afa&2 == 0 {
		yY = pG
		goto v8
	}
	lm = pG
	goto N
v4:
	ae1 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if ae1 != 0 {
		goto v7
	}
	goto v5
v6:
	ae4 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4+4)))
	lm = ae5
	goto N
v1:
	y0 = 1
	m.StepsLeft = b - 1
	Fn6197(m, pI, pH, y0, pE)
	a = m.M
	b = m.StepsLeft
	afc = m.G1
	if afc == y0 {
		goto v2
	}
	goto a2
dr:
	m.G0 = aj + 48
	m.StepsLeft = b
	return c
}
func Fn949(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, kQ, kR, kS, kT, kU, k, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, b, b3, fs, ft, fu, fv, bs, bt, aB int32
	var aC, am, aD, ad, ae, af, ag, lb, lc, ld, le, lf, lg, lh, q, li int32
	var lj, fw, fx, fy, lk, b4, c, do, b5, ll, fz, lm, fA, ln, lo, fB int32
	var b6, dp, aE, b7, bu, lp, fC, an, lq, fD, ao, lr, ls, b8, fE, lt int32
	var fF, dq, aW, lu, fG, b9, fH, ca, dr, cb, cc, cd, lv, fI, lw, fJ int32
	var fK, lx, ly, ds, lz, lA, fL, aX, lB, fM, ah, ce, p, lC, lD, cf int32
	var lE, lF, fN, cg, lG, dt, fO, du, fP, ch, bv, fQ, ci, dv, bw, cj int32
	var bx, lH, fR, lI, dw, lJ, lK, dx, lL, lM, fS, aY, lN, dy, aZ, lO int32
	var lP, lQ, lR, ck, lS, lT, cl, lU, dz, fT, dA, fU, cm, by, bz, fV int32
	var dB, dC, dD, lV, dE, fW, lW, lX, lY, cn, lZ, l2, fX, co, l3, dF int32
	var fY, dG, fZ, cp, bA, f0, cq, dH, bB, cr, cs, ct, l4, f1, l5, f2 int32
	var l6, l7, dI, l8, l9, f3, a0, ma, f4, cu, f5, mb, cv, mc, md, me int32
	var f6, cw, mf, dJ, f7, dK, f8, cx, bC, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, dL, mg, cy, bD, bE, bF, bG, bH, N int32
	var O, mh, mi, bI, mj, gn, mk, gp, ml, mm, cz, mn, mo, gq, gr, mp int32
	var gs, gt, gu, ap, aq, ar, as, at, au, dM, dN, dO, bJ, mq, bK, dP int32
	var dQ, mr, cA, ms, mt, cB, dR, dS, gv, dT, gw, bL, a1, dU, dV, cC int32
	var cD, cE, mu, gx, mv, mw, cF, mx, gy, my, gz, gA, gB, gC, R, cG int32
	var gD, gE, mz, ai, gF, mA, mB, mC, mD, mE, gG, mF, mG, cH, mH, mI int32
	var gH, dW, dX, gI, dY, gJ, cI, bM, gK, cJ, dZ, bN, cK, mJ, gL, mK int32
	var gM, mL, mM, d0, mN, mO, gN, cL, mP, mQ, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, mR, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, mS, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, mT, av, a2, d1, a3, a4, S, a5, a6, a7, a8, a9, ba int32
	var bb, mU, bc, hr, hs, mV, ht, mW, hu, hv, d2, hw, hx, hy, hz, d3 int32
	var hA, hB, hC, hD, hE, hF, hG, mX, mY, hH, bd, be, cM, P, T, U int32
	var V, W, X, Y, Z, aa, ab, mZ, m0, cN, m1, hI, m2, m3, m4, d4 int32
	var m5, hJ, m6, hK, hL, t, d5, m7, bf, hM, cO, m8, hN, m9, hO, na int32
	var nb, nc, d6, nd, ne, hP, hQ, nf, d7, ng, cP, nh, ni, cQ, cR, d8 int32
	var hR, d9, hS, bO, bP, bg, hT, hU, hV, hW, hX, aF, aG, aH, aI, e int32
	var aj, f, r, s, l, i, j, L, nj, hY, hZ, h0, nk, cS, bQ, bR int32
	var bS, nl, nm, nn, ea, no, np, bT, nq, h1, nr, h2, ns, nt, cT, nu int32
	var nv, h3, h4, nw, h5, eb, ec, aJ, aw, aK, nx, ny, nz, ed, nA, cU int32
	var bU, ee, nB, nC, nD, nE, ef, cV, eg, nF, eh, h6, ei, nG, nH, bh int32
	var nI, h7, ej, nJ, nK, nL, h8, h9, nM, ek, nN, ia, cW, el, em, ib int32
	var ic, id, ie, nO, cX, ig, en, ih, eo, nP, nQ, aL, nR, ii, ep, nS int32
	var nT, nU, nV, ij, ik, il, im, in, eq, io, nW, nX, nY, ip, nZ, bV int32
	var n0, er, cY, es, et, iq, ir, is, it, n1, cZ, iu, eu, iv, ev, n2 int32
	var n3, aM, n4, iw, ew, n5, n6, n7, n8, ix, iy, iz, iA, iB, ex, iC int32
	var n9, oa, ob, iD, ey, oc, iE, iF, ez, iG, iH, iI, iJ, bi, ac, ak int32
	var iK, iL, od, iM, ax, bW, oe, c0, eA, iN, iO, of, iP, iQ, iR, iS int32
	var eB, eC, og, bX, eD, Q, oh, iT, oi, oj, ok, c1, ol, om, iU, iV int32
	var on, oo, op, c2, eE, oq, eF, iW, eG, or, os, bj, ot, iX, eH, ou int32
	var ov, ow, iY, iZ, aN, eI, ox, oy, aO, oz, i0, i1, oA, i2, i3, oB int32
	var i4, i5, eJ, oC, oD, i6, oE, oF, eK, eL, oG, oH, oI, i7, i8, oJ int32
	var oK, eM, eN, i9, ja, jb, oL, oM, oN, bk, oO, c3, bY, bZ, c4, oP int32
	var oQ, oR, c5, oS, ay, az, bl, bm, oT, jc, oU, c6, c7, oV, c8, eO int32
	var oW, eP, jd, eQ, oX, oY, bn, oZ, je, eR, o0, o1, o2, jf, jg, jh int32
	var o3, bo, eS, c9, ji, jj, o4, jk, o5, eT, jl, o6, jm, o7, eU, jn int32
	var o8, jo, o9, eV, jp, pa, eW, jq, jr, js, pb, eX, pc, pd, jt, b0 int32
	var eY, da, pe, ju, pf, jv, pg, ph, eZ, pi, jw, pj, jx, pk, jy, jz int32
	var jA, pl, jB, jC, jD, jE, jF, pm, jG, jH, jI, jJ, jK, pn, jL, jM int32
	var jN, jO, jP, po, e0, e1, e2, e3, bp, pp, db, e4, e5, jQ, jR, jS int32
	var jT, pq, dc, jU, e6, jV, e7, pr, ps, aP, pt, jW, e8, pu, pv, pw int32
	var px, jX, jY, jZ, j0, j1, e9, j2, py, pz, pA, j3, pB, dd, fa, fb int32
	var j4, j5, j6, j7, pC, de, j8, fc, j9, fd, pD, pE, aQ, pF, ka, fe int32
	var pG, pH, pI, pJ, kb, kc, kd, ke, kf, ff, kg, pK, pL, pM, kh, pN int32
	var pO, pP, ki, kj, pQ, kk, kl, al, fg, pR, aR, bq, df, fh, dg, br int32
	var pS, fi, km, fj, pT, pU, aS, pV, pW, pX, pY, pZ, p0, p1, p2, aT int32
	var dh, fk, fl, kn, p3, p4, p5, ko, kp, kq, p6, kr, p7, aU, di, ks int32
	var kt, p8, ku, p9, qa, qb, qc, qd, kv, qe, qf, u, kw, qg, qh, qi int32
	var qj, qk, ql, qm, kx, qn, dj, qo, qp, dk, dl, ky, qq, kz, qr, qs int32
	var b1, qt, kA, kB, kC, qu, qv, qw, qx, qy, qz, qA, qB, kD, qC, qD int32
	var qE, qF, kE, fm, kF, kG, qG, dm, fn, kH, qH, dn, fo, kI, qI, v int32
	var aA, aV, qJ, qK, qL, h, g, qM, kJ, kK, kL, kM, fp, fq, qN, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, qO, qP int32
	var qQ, qR, qS, qT, n, qU, qV, qW int32
	var qX, qY, fr, kN, kO, kP, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, b2, rd, re int64
	o = 0
	kQ = m.G1
	if kQ == 2 {
		goto I
	}
	b = l0
	b3 = l1
	fs = o
	ft = o
	fu = o
	fv = o
	bs = o
	bt = o
	aB = o
	aC = o
	am = o
	aD = o
	ad = o
	ae = o
	af = o
	ag = o
J:
	lb = m.G1
	if lb == 2 {
		goto K
	}
	q = o
L:
	li = m.G1
	if li == 0 {
		goto M
	}
	b4 = fs
	c = ft
	do = fu
	b5 = fv
N:
	ll = m.G1
	if ll == 0 {
		goto O
	}
	aE = b4
	b7 = do
	bu = b5
P:
	lp = m.G1
	if lp == 0 {
		goto Q
	}
	ca = aE
	dr = b7
	cb = bu
	cc = bs
	cd = bt
R:
	lv = m.G1
	if cb != 0 {
		goto S
	}
	fI = 1
T:
	if fI != 0 {
		goto U
	}
	aX = ca
V:
	lB = m.G1
	if lB == 0 {
		goto W
	}
	ah = dr
	ce = cb
	p = aB
X:
	lC = m.G1
	if lC == 0 {
		goto Y
	}
	ci = aX
	dv = ce
	bw = cc
	cj = cd
	bx = aC
Z:
	lH = m.G1
	if bw != 0 {
		goto aa
	}
	fR = 1
ab:
	if fR != 0 {
		goto ac
	}
	aY = ci
ad:
	lN = m.G1
	if lN == 0 {
		goto ae
	}
	bz = aY
	fV = dv
	dB = bw
	dC = cj
	dD = bx
af:
	lV = m.G1
	if lV == 0 {
		goto ag
	}
	cq = bz
	dH = fV
	bB = dB
	cr = dC
	cs = dD
	ct = aD
ah:
	l4 = m.G1
	if bB != 0 {
		goto ai
	}
	f1 = 1
aj:
	if f1 != 0 {
		goto ak
	}
	a0 = cq
al:
	ma = m.G1
	if ma != 0 {
		goto am
	}
	f4 = ah - 48
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	f5 = cu - 43
	switch f5 {
	case 0, 2:
		goto an
	default:
		cy = a0
		bD = cu
		bE = f5
		bF = bB
		bG = cr
		bH = cs
		N = f4
		O = ct
	}
l:
	mh = m.G1
	if mh == 0 {
		goto ao
	}
	bI = cy
ap:
	mj = m.G1
	if bI != 0 {
		goto aq
	}
	gn = 1
ar:
	if gn != 0 {
		goto as
	}
	gr = bI
at:
	mp = m.G1
	if mp == 0 {
		goto au
	}
	gu = gr
	ap = bG
	aq = bH
	ar = ad
	as = ae
	at = af
	au = ag
av:
	dM = gu
	dN = bD
	dO = bE
	bJ = bF
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mq = m.G1
	if mq == 0 {
		goto aw
	}
	dV = dM
	cC = dN
	cD = dO
	cE = bJ
ax:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(q == 4) != 0 {
		goto ay
	}
	cF = dV
az:
	mx = m.G1
	if cF != 0 {
		goto aA
	}
	gy = 1
aB:
	if gy == 0 {
		dM = cF
		dN = cC
		dO = cD
		bJ = cE
		goto u
	}
	my = m.G1
	if my == 0 {
		h = b
		g = c
		goto a
	}
	gz = cF
	gA = cC
	gB = cD
	gC = cE
aC:
	R = gz
	cG = gA
	gD = gB
	gE = gC
aD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mz = m.G1
	if mz == 0 {
		goto aE
	}
	cJ = R
	dZ = cG
	bN = gD
	cK = gE
aF:
	mJ = m.G1
	if bN != 0 {
		goto aG
	}
	gL = 1
aH:
	if gL != 0 {
		goto aI
	}
	cL = cJ
aJ:
	mP = m.G1
	if mP == 0 {
		goto aK
	}
	gO = cL
	gP = dZ
	gQ = bN
	gR = cK
	gS = ap
	gT = p
	gU = aq
	gV = N
	gW = O
	gX = ar
	gY = as
	gZ = at
	g0 = au
aL:
	mR = m.G1
	if mR == 0 {
		goto aM
	}
	g1 = gO
	g2 = gP
	g3 = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	g7 = gU
	g8 = gV
	g9 = gW
	ha = gX
	hb = gY
	hc = gZ
	hd = g0
aN:
	mS = m.G1
	if mS == 0 {
		goto aO
	}
	he = g1
	hf = g2
	hg = g3
	hh = g4
	hi = g5
	hj = g6
	hk = g7
	hl = g8
	hm = g9
	hn = ha
	ho = hb
	hp = hc
	hq = hd
aP:
	mT = m.G1
	if mT == 0 {
		goto aQ
	}
	av = he
	a2 = hf
	d1 = hg
	a3 = hh
	a4 = hi
	S = hj
	a5 = hk
	a6 = hl
	a7 = hm
	a8 = hn
	a9 = ho
	ba = hp
	bb = hq
v:
	mU = m.G1
	if mU == 0 {
		goto aR
	}
	hu = a2
	hv = d1
aS:
	d2 = av
	hw = hu
	hx = hv
	hy = a3
	hz = a4
	d3 = S
	hA = a5
	hB = a6
	hC = a7
	hD = a8
	hE = a9
	hF = ba
	hG = bb
aT:
	mX = m.G1
	if mX == 0 {
		goto aU
	}
	hH = hw
aV:
	bd = d2
	be = hH
	cM = hx
	P = hy
	T = hz
	U = d3
	V = hA
	W = hB
	X = hC
	Y = hD
	Z = hE
	aa = hF
	ab = hG
m:
	mZ = m.G1
	if mZ == 0 {
		goto aW
	}
	cN = cM
aX:
	m1 = m.G1
	if cN != 0 {
		goto aY
	}
	hI = 1
aZ:
	if hI != 0 {
		goto a0
	}
	t = bd
	d5 = be
a1:
	m7 = m.G1
	if m7 == 0 {
		goto a2
	}
	hU = t
	hV = d5
	hW = cN
	hX = P
a3:
	aF = hU
	aG = hV
	aH = hW
	aI = hX
	e = T
	aj = U
	f = V
	r = W
	s = X
	l = Y
	i = Z
	j = aa
	L = ab
c:
	nj = m.G1
	if nj == 0 {
		goto a4
	}
	cS = aF
	bQ = aG
	bR = aH
	bS = aI
a5:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(q == 7) != 0 {
		goto a6
	}
	ea = cS
a7:
	no = m.G1
	if no == 0 {
		goto a8
	}
	bT = ea
a9:
	nq = m.G1
	if bT != 0 {
		goto ba
	}
	h1 = 1
bb:
	if h1 != 0 {
		goto bc
	}
	h4 = bT
bd:
	nw = m.G1
	if nw != 0 {
		goto be
	}
	h5 = 0
bf:
	eb = h4
	ec = bQ
	aJ = bR
	aw = h5
	aK = aj
bg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nx = m.G1
	if nx == 0 {
		goto bh
	}
	iH = eb
	iI = ec
	iJ = aJ
	bi = aw
bi:
	ac = iH
	ak = iI
	iK = iJ
	iL = aK
bj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	od = m.G1
	if od == 0 {
		goto bk
	}
	ax = iK
	bW = iL
bl:
	oe = m.G1
	if oe == 0 {
		goto bm
	}
	bX = ac
	eD = ax
	Q = bW
bn:
	oh = m.G1
	if bX != 0 {
		goto bo
	}
	iT = 1
bp:
	if iT != 0 {
		goto bq
	}
	iV = bX
br:
	on = m.G1
	if on == 0 {
		goto bs
	}
	c3 = iV
	bY = ak
	bZ = eD
	c4 = Q
bt:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(q == 10) != 0 {
		goto bu
	}
	c5 = c3
bv:
	oS = m.G1
	if oS == 0 {
		goto bw
	}
	ay = c5
	az = bY
	bl = bZ
	bm = c4
d:
	oT = m.G1
	if oT == 0 {
		goto bx
	}
	c6 = bl
	c7 = bm
by:
	oV = m.G1
	if oV == 0 {
		goto bz
	}
	b0 = ay
	eY = az
	da = c6
bA:
	pe = m.G1
	if b0 != 0 {
		goto bB
	}
	ju = 1
bC:
	if ju != 0 {
		goto bD
	}
	jw = b0
bE:
	pj = m.G1
	if pj == 0 {
		goto bF
	}
	jy = jw
	jz = eY
	jA = da
bG:
	pl = m.G1
	if pl == 0 {
		goto bH
	}
	jB = jy
	jC = jz
	jD = jA
	jE = bi
	jF = c7
bI:
	pm = m.G1
	if pm == 0 {
		goto bJ
	}
	jG = jB
	jH = jC
	jI = jD
	jJ = jE
	jK = jF
bK:
	pn = m.G1
	if pn == 0 {
		goto bL
	}
	jL = jG
	jM = jH
	jN = jI
	jO = jJ
	jP = jK
bM:
	po = m.G1
	if po == 0 {
		goto bN
	}
	e0 = jL
	e1 = jM
	e2 = jN
	e3 = jO
	bp = jP
w:
	pp = m.G1
	if pp == 0 {
		goto bO
	}
	di = b
	ks = e0
	kt = e1
bP:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(q == 12) != 0 {
		goto bQ
	}
bR:
	kE = di
	fm = c
	kF = bp
bS:
	kG = 0
	qG = m.G1
	if qG == kG {
		fp = fm
		fq = kG
		goto x
	}
	dm = kE
	fn = fm
	kH = kF
bT:
	qH = m.G1
	if qH == 0 {
		goto bU
	}
	dn = dm
	fo = fn
	kI = kH
bV:
	qI = m.G1
	if qI == 0 {
		goto bW
	}
	v = dn
	aA = fo
	aV = kI
e:
	qJ = m.G1
	if qJ == 0 {
		goto bX
	}
bY:
	h = v
	g = aA
a:
	qM = m.G1
	if qM != 0 {
		goto bZ
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if kJ != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if kK != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if kL != 0 {
		goto b4
	}
b5:
	kM = 0
b6:
	fp = g
	fq = kM
x:
	qN = m.G1
	if qN == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + -64
	kU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	kW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	k2 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	k6 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	k7 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	k8 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = kV
	b3 = la
	fs = kW
	ft = kX
	fu = kY
	fv = kZ
	bs = k0
	bt = k1
	aB = k2
	aC = k3
	am = k4
	aD = k5
	ad = k6
	ae = k7
	af = k9
	ag = k8
	goto J
b:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = K
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = I
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - -64
	m.StepsLeft = d
	return 0
K:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	q = lh
	goto L
M:
	lj = m.G0
	fw = lj - 160
	m.G0 = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fy = fx - 24
	lk = *(*int32)(unsafe.Add(a, uint32(fy)))
	b4 = fx
	c = fw
	do = fy
	b5 = base.B2i32(lk == 0)
	goto N
O:
	if b5 != 0 {
		fB = b5
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b4-20)))
	lm = base.B2i32(fz == 0)
	if fz == 0 {
		fB = lm
		goto y
	}
	fA = b4 - 12
	ln = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16779350
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16930128
	qY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qY
	lo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lo
	kE = b
	fm = c
	kF = aB
	goto bS
y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = b6
	fr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b6
	m.StepsLeft = d - 1
	dp = Fn7300(m, 16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dp
	aE = dp
	b7 = base.B2i32(dp == 0)
	bu = fB
	goto P
Q:
	if b7 != 0 {
		gO = aE
		gP = b7
		gQ = bu
		gR = bs
		gS = bt
		gT = aB
		gU = aC
		gV = am
		gW = aD
		gX = ad
		gY = ae
		gZ = af
		g0 = ag
		goto aL
	}
	kN = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = kN
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aE
	fC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aE + fC
	*(*int64)(unsafe.Add(a, uint32(aE))) = kN
	m.StepsLeft = d - 1
	an = Fn7300(m, fC)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = an
	lq = base.B2i32(an == 0)
	if an == 0 {
		g1 = an
		g2 = lq
		g3 = bu
		g4 = bs
		g5 = bt
		g6 = aB
		g7 = aC
		g8 = am
		g9 = aD
		ha = ad
		hb = ae
		hc = af
		hd = ag
		goto aN
	}
	kO = 0
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = kO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = an
	fD = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an + fD
	*(*int64)(unsafe.Add(a, uint32(an))) = kO
	m.StepsLeft = d - 1
	ao = Fn7300(m, fD)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	lr = base.B2i32(ao == 0)
	if ao == 0 {
		he = ao
		hf = lr
		hg = bu
		hh = bs
		hi = bt
		hj = aB
		hk = aC
		hl = am
		hm = aD
		hn = ad
		ho = ae
		hp = af
		hq = ag
		goto aP
	}
	kP = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ao + 16
	*(*int64)(unsafe.Add(a, uint32(ao))) = kP
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ls + b8
	fE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fE + b8
	lt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fF = lt - b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = qZ
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fE
	dq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	lu = base.B2i32(0 <= base.I32_extend8_s(aW))
	if 0 <= base.I32_extend8_s(aW) {
		b9 = b8
		goto n
	}
	if aW&224 == 192 {
		b9 = 2
		goto n
	}
	if aW&240 == 224 {
		b9 = 3
		goto n
	}
	if aW&248 == 240 {
		goto b8
	}
	fG = 0
b9:
	b9 = fG
n:
	fH = b9 + dq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fH
	ca = fH
	dr = dq
	cb = fF
	cc = aW
	cd = lu
	goto R
b8:
	fG = 4
	goto b9
S:
	fI = lv
	goto T
U:
	lw = m.G1
	fJ = 0
	if base.B2i32(lw == fJ)|base.B2i32(q == fJ) != 0 {
		goto ca
	}
	ds = ca
cb:
	lz = m.G1
	if lz != 0 {
		goto cc
	}
	if ds == 0 {
		h = b
		g = c
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fL = lA
cd:
	aX = fL
	goto V
ca:
	fK = 1
	m.StepsLeft = d - 1
	lx = Fn742(m, b, fK)
	a = m.M
	d = m.StepsLeft
	ly = m.G1
	if ly == fK {
		w = b
		x = ca
		y = dr
		z = cb
		A = cc
		B = cd
		C = aB
		D = aC
		E = am
		F = aD
		G = ad
		H = ae
		I = af
		J = ag
		K = 0
		goto b
	}
	ds = lx
	goto cb
cc:
	fL = ds
	goto cd
W:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ah = fM
	ce = fM - 43
	p = b + 112
	goto X
z:
	mg = m.G1
	if mg == 0 {
		goto ce
	}
cf:
	cy = dL
	bD = gg
	bE = gh
	bF = gi
	bG = gj
	bH = gk
	N = gl
	O = gm
	goto l
Y:
	switch ce {
	case 0, 2:
	default:
		bz = aX
		fV = ce
		dB = cc
		dC = cd
		dD = aC
		goto af
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lD + cf
	lE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lE + cf
	lF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fN = lF - cf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fN
	cg = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	lG = base.B2i32(0 <= cg)
	if 0 <= cg {
		ch = cg
		bv = cf
		goto o
	}
	dt = cg & 255
	fO = base.B2i32(dt&224 != 192)
	if fO == 0 {
		ch = fO
		bv = 2
		goto o
	}
	du = base.B2i32(dt&240 != 224)
	if du == 0 {
		ch = du
		bv = 3
		goto o
	}
	if dt&248 == 240 {
		goto cg
	}
	fP = 0
ch:
	ch = du
	bv = fP
o:
	fQ = bv + aX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	ci = fQ
	dv = bv
	bw = fN
	cj = ch
	bx = lG
	goto Z
cg:
	fP = 4
	goto ch
aa:
	fR = lH
	goto ab
ac:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(q == 1) != 0 {
		goto ci
	}
	dx = ci
cj:
	lL = m.G1
	if lL != 0 {
		goto ck
	}
	if dx == 0 {
		h = b
		g = c
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fS = lM
cl:
	aY = fS
	goto ad
ci:
	dw = 1
	m.StepsLeft = d - 1
	lJ = Fn742(m, b, dw)
	a = m.M
	d = m.StepsLeft
	lK = m.G1
	if lK == dw {
		w = b
		x = ci
		y = ah
		z = dv
		A = bw
		B = cj
		C = p
		D = bx
		E = am
		F = aD
		G = ad
		H = ae
		I = af
		J = ag
		K = dw
		goto b
	}
	dx = lJ
	goto cj
ck:
	fS = dx
	goto cl
ae:
	if ah == 43 {
		goto cm
	}
	dy = -1
cn:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	lO = base.B2i32(9 < uint32((aZ-48)&255))
	if 9 < uint32((aZ-48)&255) {
		cy = aY
		bD = aZ
		bE = lO
		bF = bw
		bG = cj
		bH = bx
		N = 0
		O = dy
		goto l
	}
	if aZ == 48 {
		goto co
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lR + ck
	lS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lS + ck
	lT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lT - ck
	cl = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	lU = base.B2i32(0 <= cl)
	if 0 <= cl {
		cm = cl
		by = ck
		goto p
	}
	dz = cl & 255
	fT = base.B2i32(dz&224 != 192)
	if fT == 0 {
		cm = fT
		by = 2
		goto p
	}
	dA = base.B2i32(dz&240 != 224)
	if dA == 0 {
		cm = dA
		by = 3
		goto p
	}
	if dz&248 == 240 {
		goto cp
	}
	fU = 0
cq:
	cm = dA
	by = fU
p:
	gg = aZ
	gh = by
	gi = cm
	gj = lU
	gk = bx
	gl = aZ - 48
	gm = dy
	dL = by + aY
	goto z
cm:
	dy = 1
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16816881
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q0
	lP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16909525
	q1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q1
	lQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lQ
	h = b
	g = c
	goto a
cp:
	fU = 4
	goto cq
ag:
	dE = 0
	fW = base.B2i32(uint32((ah-48)&255) <= 9)
	if fW == dE {
		goto cr
	}
	if ah == 48 {
		goto cs
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lY + cn
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lZ + cn
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = l2 - cn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fX
	co = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	l3 = base.B2i32(0 <= co)
	if 0 <= co {
		cp = co
		bA = cn
		goto q
	}
	dF = co & 255
	fY = base.B2i32(dF&224 != 192)
	if fY == 0 {
		cp = fY
		bA = 2
		goto q
	}
	dG = base.B2i32(dF&240 != 224)
	if dG == 0 {
		cp = dG
		bA = 3
		goto q
	}
	if dF&248 == 240 {
		goto ct
	}
	fZ = 0
cu:
	cp = dG
	bA = fZ
q:
	f0 = bA + bz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f0
	cq = f0
	dH = bA
	bB = fX
	cr = cp
	cs = l3
	ct = dE
	goto ah
cr:
	cy = bz
	bD = ah
	bE = fW
	bF = dB
	bG = dC
	bH = dD
	N = 0
	O = dE
	goto l
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16816881
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q2 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q2
	lW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16909525
	q3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q3
	lX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lX
	h = b
	g = c
	goto a
ct:
	fZ = 4
	goto cu
ai:
	f1 = l4
	goto aj
ak:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(q == 2) != 0 {
		goto cv
	}
	dI = cq
cw:
	l8 = m.G1
	if l8 != 0 {
		goto cx
	}
	if dI == 0 {
		h = b
		g = c
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f3 = l9
cy:
	a0 = f3
	goto al
cv:
	f2 = 1
	m.StepsLeft = d - 1
	l6 = Fn742(m, b, f2)
	a = m.M
	d = m.StepsLeft
	l7 = m.G1
	if l7 == f2 {
		w = b
		x = cq
		y = ah
		z = dH
		A = bB
		B = cr
		C = p
		D = cs
		E = am
		F = ct
		G = ad
		H = ae
		I = af
		J = ag
		K = 2
		goto b
	}
	dI = l6
	goto cw
cx:
	f3 = dI
	goto cy
am:
	f9 = ah
	ga = dH
	gb = bB
	gc = cr
	gd = am
	ge = ct
	gf = a0
cz:
	gg = f9
	gh = ga
	gi = gb
	gj = gc
	gk = cs
	gl = gd
	gm = ge
	dL = gf
	goto z
an:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mb + cv
	mc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mc + cv
	md = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = md - cv
	me = base.B2i32(cu == 43)
	if cu == 43 {
		goto cA
	}
	f6 = -1
cB:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	mf = base.B2i32(0 <= cw)
	if 0 <= cw {
		cx = cw
		bC = 1
		goto r
	}
	dJ = cw & 255
	f7 = base.B2i32(dJ&224 != 192)
	if f7 == 0 {
		cx = f7
		bC = 2
		goto r
	}
	dK = base.B2i32(dJ&240 != 224)
	if dK == 0 {
		cx = dK
		bC = 3
		goto r
	}
	if dJ&248 == 240 {
		goto cC
	}
	f8 = 0
cD:
	cx = dK
	bC = f8
r:
	f9 = bC
	ga = me
	gb = cx
	gc = mf
	gd = f4
	ge = f6
	gf = bC + a0
	goto cz
cA:
	f6 = cv
	goto cB
cC:
	f8 = 4
	goto cD
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	goto cf
ao:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bI = mi
	goto ap
aq:
	gn = mj
	goto ar
as:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(q == 3) != 0 {
		goto cE
	}
	cz = bI
cF:
	mn = m.G1
	if mn == 0 {
		goto cG
	}
	gq = cz
cH:
	gr = gq
	goto at
cE:
	gp = 1
	m.StepsLeft = d - 1
	ml = Fn742(m, b, gp)
	a = m.M
	d = m.StepsLeft
	mm = m.G1
	if mm == gp {
		w = b
		x = bI
		y = bD
		z = bE
		A = bF
		B = bG
		C = p
		D = bH
		E = N
		F = O
		G = ad
		H = ae
		I = af
		J = ag
		K = 3
		goto b
	}
	cz = ml
	goto cF
cG:
	mo = base.B2i32(cz == 0)
	if cz == 0 {
		h = b
		g = c
		goto a
	}
	gq = mo
	goto cH
au:
	gs = 4
	gt = c + 88
	gu = gt
	ap = c + 124
	aq = c + 128
	ar = c + 104 | gs
	as = c + 112
	at = c + 96
	au = gt | gs
	goto av
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dQ = dP - 9
	switch dQ {
	case 0, 23:
	default:
		av = bK
		a2 = dP
		d1 = dQ
		a3 = bJ
		a4 = ap
		S = p
		a5 = aq
		a6 = N
		a7 = O
		a8 = ar
		a9 = as
		ba = at
		bb = au
		goto v
	case 26:
		gz = bK
		gA = dP
		gB = dQ
		gC = bJ
		goto aC
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mr + cA
	ms = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ms + cA
	mt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = mt - cA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	dR = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if 0 <= dR {
		bL = dR
		a1 = cA
		goto s
	}
	dS = dR & 255
	gv = base.B2i32(dS&224 != 192)
	if gv == 0 {
		bL = gv
		a1 = 2
		goto s
	}
	dT = base.B2i32(dS&240 != 224)
	if dT == 0 {
		bL = dT
		a1 = 3
		goto s
	}
	if dS&248 == 240 {
		goto cI
	}
	gw = 0
cJ:
	bL = dT
	a1 = gw
s:
	dU = a1 + bK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dU
	if cB != 0 {
		dM = dU
		dN = a1
		dO = cB
		bJ = bL
		goto u
	}
	dV = dU
	cC = a1
	cD = cB
	cE = bL
	goto ax
cI:
	gw = 4
	goto cJ
ay:
	gx = 1
	m.StepsLeft = d - 1
	mv = Fn742(m, b, gx)
	a = m.M
	d = m.StepsLeft
	mw = m.G1
	if mw == gx {
		w = b
		x = dV
		y = cC
		z = cD
		A = cE
		B = ap
		C = p
		D = aq
		E = N
		F = O
		G = ar
		H = as
		I = at
		J = au
		K = 4
		goto b
	}
	cF = mv
	goto az
aA:
	gy = mx
	goto aB
aE:
	ai = cG & 255
	gF = base.B2i32(ai == 194)
	if gF == 0 {
		goto cK
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if mD == 133 {
		bd = R
		be = 194
		cM = ai
		P = gF
		T = ap
		U = p
		V = aq
		W = N
		X = O
		Y = ar
		Z = as
		aa = at
		ab = au
		goto m
	}
h:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mG + cH
	mH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mH + cH
	mI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gH = mI - cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	dW = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= dW {
		cI = dW
		bM = cH
		goto t
	}
	dX = dW & 255
	gI = base.B2i32(dX&224 != 192)
	if gI == 0 {
		cI = gI
		bM = 2
		goto t
	}
	dY = base.B2i32(dX&240 != 224)
	if dY == 0 {
		cI = dY
		bM = 3
		goto t
	}
	if dX&248 == 240 {
		goto cL
	}
	gJ = 0
cM:
	cI = dY
	bM = gJ
t:
	gK = bM + R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gK
	cJ = gK
	dZ = bM
	bN = gH
	cK = cI
	goto aF
cN:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if mE != 128 {
		goto h
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	mF = base.B2i32(gG&254 == 168)
	if gG&254 == 168 {
		d2 = R
		hw = mF
		hx = ai
		hy = mA
		hz = ap
		d3 = p
		hA = aq
		hB = N
		hC = O
		hD = ar
		hE = as
		hF = at
		hG = au
		goto aT
	}
	goto h
cK:
	mA = base.B2i32(ai == 226)
	if ai == 226 {
		goto cN
	}
	mB = base.B2i32(13 < uint32(ai))
	if 13 < uint32(ai) {
		goto h
	}
	mC = base.B2i32(int32(1)<<(uint(ai)%32)&9217 == 0)
	if int32(1)<<(uint(ai)%32)&9217 == 0 {
		goto h
	}
	av = R
	a2 = cG
	d1 = mC
	a3 = mB
	a4 = ap
	S = p
	a5 = aq
	a6 = N
	a7 = O
	a8 = ar
	a9 = as
	ba = at
	bb = au
	goto v
cL:
	gJ = 4
	goto cM
aG:
	gL = mJ
	goto aH
aI:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(q == 5) != 0 {
		goto cO
	}
	d0 = cJ
cP:
	mN = m.G1
	if mN != 0 {
		goto cQ
	}
	if d0 == 0 {
		h = b
		g = c
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gN = mO
cR:
	cL = gN
	goto aJ
cO:
	gM = 1
	m.StepsLeft = d - 1
	mL = Fn742(m, b, gM)
	a = m.M
	d = m.StepsLeft
	mM = m.G1
	if mM == gM {
		w = b
		x = cJ
		y = dZ
		z = bN
		A = cK
		B = ap
		C = p
		D = aq
		E = N
		F = O
		G = ar
		H = as
		I = at
		J = au
		K = 5
		goto b
	}
	d0 = mL
	goto cP
cQ:
	gN = d0
	goto cR
aK:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	R = cL
	cG = mQ
	gD = bN
	gE = cK
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aR:
	bc = a2 & 255
	switch bc {
	case 0:
		aF = av
		aG = a2
		aH = bc
		aI = a3
		e = a4
		aj = S
		f = a5
		r = a6
		s = a7
		l = a8
		i = a9
		j = ba
		L = bb
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12:
		v = b
		aA = c
		aV = S
		goto e
	case 10, 13:
		bd = av
		be = a2
		cM = bc
		P = a3
		T = a4
		U = S
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		ab = bb
		goto m
	default:
	}
	if bc != 226 {
		goto cS
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	mW = base.B2i32(ht != 128)
	if ht != 128 {
		v = b
		aA = c
		aV = S
		goto e
	}
	hu = mW
	hv = bc
	goto aS
cS:
	hr = 194
	if bc != hr {
		v = b
		aA = c
		aV = S
		goto e
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	mV = base.B2i32(hs == 133)
	if hs == 133 {
		bd = av
		be = hr
		cM = mV
		P = a3
		T = a4
		U = S
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		ab = bb
		goto m
	}
	v = b
	aA = c
	aV = S
	goto e
aU:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+2)))
	if mY&254 != 168 {
		v = b
		aA = c
		aV = d3
		goto e
	}
	hH = 226
	goto aV
aW:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cN = base.B2i32(1 < uint32(m0))
	goto aX
aY:
	hI = m1
	goto aZ
a0:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(q == 6) != 0 {
		goto cT
	}
	d4 = bd
cU:
	m5 = m.G1
	if m5 != 0 {
		goto cV
	}
	if d4 == 0 {
		h = b
		g = c
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	hK = hJ
	hL = m6
cW:
	t = hK
	d5 = hL
	goto a1
cT:
	m.StepsLeft = d - 1
	m3 = Fn742(m, b, 2)
	a = m.M
	d = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		w = b
		x = bd
		y = be
		z = cN
		A = P
		B = T
		C = U
		D = V
		E = W
		F = X
		G = Y
		H = Z
		I = aa
		J = ab
		K = 6
		goto b
	}
	d4 = m3
	goto cU
cV:
	hK = d4
	hL = be
	goto cW
a2:
	bf = d5 & 255
	hM = bf - 10
	switch hM {
	case 0:
		goto i
	case 1, 2:
		aF = t
		aG = bf
		aH = hM
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	case 3:
		goto cX
	default:
	}
	cO = base.B2i32(bf == 194)
	if bf == 194 {
		goto cY
	}
	m8 = base.B2i32(bf != 226)
	if bf != 226 {
		aF = t
		aG = m8
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	m9 = base.B2i32(hN != 128)
	if hN != 128 {
		aF = t
		aG = m9
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	na = base.B2i32(hO&254 == 168)
	if hO&254 == 168 {
		goto i
	}
	aF = t
	aG = na
	aH = cO
	aI = P
	e = T
	aj = U
	f = V
	r = W
	s = X
	l = Y
	i = Z
	j = aa
	L = ab
	goto c
f:
	hT = bg + t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hT
	hU = hT
	hV = bg
	hW = bO
	hX = bP
	goto a3
i:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	ng = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ng + cP
	nh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nh + cP
	ni = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ni - cP
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	cR = base.B2i32(d7 <= cQ)
	if d7 <= cQ {
		bO = cQ
		bP = cR
		bg = cP
		goto f
	}
	d8 = cQ & 255
	hR = base.B2i32(d8&224 != 192)
	if hR == 0 {
		bO = hR
		bP = cR
		bg = 2
		goto f
	}
	d9 = base.B2i32(d8&240 != 224)
	if d9 == 0 {
		bO = d9
		bP = cR
		bg = 3
		goto f
	}
	if d8&248 == 240 {
		goto cZ
	}
	hS = 0
c0:
	bO = d9
	bP = cR
	bg = hS
	goto f
cY:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	nf = base.B2i32(hQ != 133)
	if hQ != 133 {
		aF = t
		aG = nf
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	goto i
cX:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if nb != 10 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d6 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nc + d6
	nd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nd + 1
	ne = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hP = ne - d6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hP
	bO = hP
	bP = P
	bg = d6
	goto f
cZ:
	hS = 4
	goto c0
a4:
	if r != 0 {
		goto c1
	}
c2:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nk
	q4 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q4
	cS = c + 84
	bQ = c + 88
	bR = c + 16
	bS = c + 132
	goto a5
c1:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hZ = 0
	if hZ < hY {
		goto c3
	}
	h0 = hZ
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r + h0
	goto c2
c3:
	h0 = hY
	goto c4
a6:
	m.StepsLeft = d - 1
	nm = Fn954(m, b, cS, bQ, bR, bS)
	a = m.M
	d = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		w = b
		x = cS
		y = bQ
		z = bR
		A = bS
		B = e
		C = aj
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 7
		goto b
	}
	ea = nm
	goto a7
a8:
	if ea == 0 {
		h = b
		g = c
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bT = np
	goto a9
ba:
	h1 = nq
	goto bb
bc:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(q == 8) != 0 {
		goto c5
	}
	cT = bT
c6:
	nu = m.G1
	if nu == 0 {
		goto c7
	}
	h3 = cT
c8:
	h4 = h3
	goto bd
c5:
	h2 = 1
	m.StepsLeft = d - 1
	ns = Fn742(m, b, h2)
	a = m.M
	d = m.StepsLeft
	nt = m.G1
	if nt == h2 {
		w = b
		x = bT
		y = bQ
		z = bR
		A = bS
		B = e
		C = aj
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 8
		goto b
	}
	cT = ns
	goto c6
c7:
	nv = base.B2i32(cT == 0)
	if cT == 0 {
		h = b
		g = c
		goto a
	}
	h3 = nv
	goto c8
be:
	h5 = bS
	goto bf
bh:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ny != nz {
		e0 = eb
		e1 = ec
		e2 = aJ
		e3 = aw
		bp = aK
		goto w
	}
	ed = 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	switch cU {
	case 0:
		e0 = cU
		e1 = ed
		e2 = aJ
		e3 = aw
		bp = aK
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto c9
	case 9:
		bU = ed
		goto A
	default:
	}
	if cU == 32 {
		bU = ed
		goto A
	}
c9:
	bU = 0
A:
	if b3 != 0 {
		ia = cU
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+104))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if (aw|base.B2i32(nB != 10)|bU)&1 != 0 {
		ia = ee
		goto B
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	if nD != 0 {
		bV = ee
		goto da
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(nE) <= uint32(ef+5) {
		goto db
	}
	ek = ef
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ek + 1
	nN = 32
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(nN)
dd:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bV = nZ
da:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bV
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	er = n0 - bV
	if er != 0 {
		goto de
	}
df:
	cY = c + 120
	es = c + 88
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	iq = *(*int32)(unsafe.Add(a, uint32(j)))
	if et != iq {
		goto dg
	}
dh:
	iD = 1
di:
	if iD == 0 {
		jB = bV
		jC = er
		jD = aJ
		jE = aw
		jF = aK
		goto bI
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iE = oc - ey
	if iE != 0 {
		goto dj
	}
dk:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	iG = base.B2i32(ez == 32)
	iH = iF
	iI = ez
	iJ = iG
	bi = iG | base.B2i32(ez == 9)
	goto bi
B:
	cW = c + 120
	el = c + 104
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	if em != ib {
		goto dl
	}
dm:
	ip = 1
dn:
	if ip == 0 {
		jG = ia
		jH = bU
		jI = aJ
		jJ = aw
		jK = aK
		goto bK
	}
	goto dd
db:
	cV = c + 120
	eg = 1
	nF = *(*int32)(unsafe.Add(a, uint32(e)))
	eh = *(*int32)(unsafe.Add(a, uint32(cV)))
	h6 = (nF - eh) << (uint(eg) % 32)
	if uint32(h6) <= uint32(eg) {
		goto do
	}
	ei = h6
dp:
	if eh != 0 {
		goto dq
	}
	m.StepsLeft = d - 1
	nH = Fn7300(m, ei)
	a = m.M
	d = m.StepsLeft
	bh = nH
dr:
	if bh == 0 {
		goto ds
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ej = nI - h7
	if ej != 0 {
		goto dt
	}
du:
	nJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + (nJ - h7)
	nK = *(*int32)(unsafe.Add(a, uint32(e)))
	nL = *(*int32)(unsafe.Add(a, uint32(cV)))
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + (nK-nL)<<(uint(h8)%32)
	*(*int32)(unsafe.Add(a, uint32(cV))) = bh
	h9 = h8
dv:
	if h9 == 0 {
		jL = ef
		jM = bU
		jN = aJ
		jO = aw
		jP = aK
		goto bM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ek = nM
	goto dc
do:
	ei = eg
	goto dp
dq:
	m.StepsLeft = d - 1
	nG = Fn7303(m, eh, ei)
	a = m.M
	d = m.StepsLeft
	bh = nG
	goto dr
ds:
	h9 = 0
	goto dv
dt:
	base.MemoryFill(m, bh+ej, int32(0), ej)
	goto du
dl:
	ic = ib - em
	id = *(*int32)(unsafe.Add(a, uint32(e)))
	ie = *(*int32)(unsafe.Add(a, uint32(f)))
	if id-ie <= ic {
		goto dw
	}
	in = em
	eq = ic
	io = ie
dx:
	if eq != 0 {
		goto dy
	}
dz:
	nW = *(*int32)(unsafe.Add(a, uint32(f)))
	nX = *(*int32)(unsafe.Add(a, uint32(i)))
	nY = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(f))) = nW + (nX - nY)
	goto dm
dw:
	nO = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = nO
	ig = id
dA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	en = 1
	ih = (ig - cX) << (uint(en) % 32)
	if uint32(ih) <= uint32(en) {
		goto dB
	}
	eo = ih
dC:
	if cX != 0 {
		goto dD
	}
	m.StepsLeft = d - 1
	nQ = Fn7300(m, eo)
	a = m.M
	d = m.StepsLeft
	aL = nQ
dE:
	if aL == 0 {
		goto dF
	}
	nR = *(*int32)(unsafe.Add(a, uint32(e)))
	ii = *(*int32)(unsafe.Add(a, uint32(cW)))
	ep = nR - ii
	if ep != 0 {
		goto dG
	}
dH:
	nS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + (nS - ii)
	nT = *(*int32)(unsafe.Add(a, uint32(e)))
	nU = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + (nT-nU)<<1
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL
	nV = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = *(*int32)(unsafe.Add(a, uint32(el)))
	ik = nV - ij
	il = *(*int32)(unsafe.Add(a, uint32(e)))
	im = *(*int32)(unsafe.Add(a, uint32(f)))
	if il-im <= ik {
		cX = aL
		ig = il
		goto dA
	}
	in = ij
	eq = ik
	io = im
	goto dx
dB:
	eo = en
	goto dC
dD:
	m.StepsLeft = d - 1
	nP = Fn7303(m, cX, eo)
	a = m.M
	d = m.StepsLeft
	aL = nP
	goto dE
dF:
	ip = 0
	goto dn
dG:
	base.MemoryFill(m, aL+ep, int32(0), ep)
	goto dH
dy:
	base.MemoryCopy(m, io, in, eq)
	goto dz
de:
	base.MemoryFill(m, bV, int32(0), er)
	goto df
dg:
	ir = iq - et
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if is-it <= ir {
		goto dI
	}
	iB = et
	ex = ir
	iC = it
dJ:
	if ex != 0 {
		goto dK
	}
dL:
	n9 = *(*int32)(unsafe.Add(a, uint32(f)))
	oa = *(*int32)(unsafe.Add(a, uint32(j)))
	ob = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n9 + (oa - ob)
	goto dh
dI:
	n1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = n1
	iu = is
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = 1
	iv = (iu - cZ) << (uint(eu) % 32)
	if uint32(iv) <= uint32(eu) {
		goto dN
	}
	ev = iv
dO:
	if cZ != 0 {
		goto dP
	}
	m.StepsLeft = d - 1
	n3 = Fn7300(m, ev)
	a = m.M
	d = m.StepsLeft
	aM = n3
dQ:
	if aM == 0 {
		goto dR
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	iw = *(*int32)(unsafe.Add(a, uint32(cY)))
	ew = n4 - iw
	if ew != 0 {
		goto dS
	}
dT:
	n5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + (n5 - iw)
	n6 = *(*int32)(unsafe.Add(a, uint32(e)))
	n7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + (n6-n7)<<1
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	n8 = *(*int32)(unsafe.Add(a, uint32(j)))
	ix = *(*int32)(unsafe.Add(a, uint32(es)))
	iy = n8 - ix
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	iA = *(*int32)(unsafe.Add(a, uint32(f)))
	if iz-iA <= iy {
		cZ = aM
		iu = iz
		goto dM
	}
	iB = ix
	ex = iy
	iC = iA
	goto dJ
dN:
	ev = eu
	goto dO
dP:
	m.StepsLeft = d - 1
	n2 = Fn7303(m, cZ, ev)
	a = m.M
	d = m.StepsLeft
	aM = n2
	goto dQ
dR:
	iD = 0
	goto di
dS:
	base.MemoryFill(m, aM+ew, int32(0), ew)
	goto dT
dK:
	base.MemoryCopy(m, iC, iB, ex)
	goto dL
dj:
	base.MemoryFill(m, ey, int32(0), iE)
	goto dk
bk:
	iM = ak & 255
	ax = iM
	bW = base.B2i32(iM == 194)
	goto bl
bm:
	if bW == 0 {
		goto dU
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	iS = base.B2i32(iR != 133)
	if iR != 133 {
		ay = ac
		az = ak
		bl = iS
		bm = bW
		goto d
	}
	eB = iS
	eC = bW
C:
	og = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bX = base.B2i32(1 < uint32(og))
	eD = eB
	Q = eC
	goto bn
dU:
	c0 = base.B2i32(ax == 226)
	if c0 == 0 {
		goto dV
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	of = base.B2i32(iO != 128)
	if iO != 128 {
		ay = ac
		az = ak
		bl = of
		bm = c0
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	iQ = base.B2i32(iP&254 == 168)
	if iP&254 == 168 {
		eB = iQ
		eC = c0
		goto C
	}
	ay = ac
	az = ak
	bl = iQ
	bm = c0
	goto d
dV:
	eA = base.B2i32(13 < uint32(ax))
	if 13 < uint32(ax) {
		ay = ac
		az = ak
		bl = ax
		bm = eA
		goto d
	}
	iN = base.B2i32(int32(1)<<(uint(ax)%32)&9217 == 0)
	if int32(1)<<(uint(ax)%32)&9217 == 0 {
		ay = ac
		az = ak
		bl = iN
		bm = eA
		goto d
	}
	eB = iN
	eC = eA
	goto C
bo:
	iT = oh
	goto bp
bq:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(q == 9) != 0 {
		goto dW
	}
	c1 = bX
dX:
	ol = m.G1
	if ol == 0 {
		goto dY
	}
	iU = c1
dZ:
	iV = iU
	goto br
dW:
	m.StepsLeft = d - 1
	oj = Fn742(m, b, 2)
	a = m.M
	d = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		w = b
		x = bX
		y = ak
		z = eD
		A = bi
		B = e
		C = Q
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 9
		goto b
	}
	c1 = oj
	goto dX
dY:
	om = base.B2i32(c1 == 0)
	if c1 == 0 {
		h = b
		g = c
		goto a
	}
	iU = om
	goto dZ
bs:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	op = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(op+5) < uint32(oo) {
		goto d0
	}
	c2 = c + 104
	eE = 1
	oq = *(*int32)(unsafe.Add(a, uint32(l)))
	eF = *(*int32)(unsafe.Add(a, uint32(c2)))
	iW = (oq - eF) << (uint(eE) % 32)
	if uint32(iW) <= uint32(eE) {
		goto d1
	}
	eG = iW
d2:
	if eF != 0 {
		goto d3
	}
	m.StepsLeft = d - 1
	os = Fn7300(m, eG)
	a = m.M
	d = m.StepsLeft
	bj = os
d4:
	if bj == 0 {
		goto d5
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l)))
	iX = *(*int32)(unsafe.Add(a, uint32(c2)))
	eH = ot - iX
	if eH != 0 {
		goto d6
	}
d7:
	ou = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + (ou - iX)
	ov = *(*int32)(unsafe.Add(a, uint32(l)))
	ow = *(*int32)(unsafe.Add(a, uint32(c2)))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj + (ov-ow)<<(uint(iY)%32)
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj
	iZ = iY
d8:
	if iZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		h = b
		g = c
		goto a
	}
d0:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch eI - 10 {
	case 0:
		goto d9
	case 1, 2:
		bk = Q
		goto g
	case 3:
		goto ea
	default:
	}
	if eI == 194 {
		goto eb
	}
	if eI != 226 {
		bk = Q
		goto g
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if ox != 128 {
		bk = Q
		goto g
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	if oy&254 != 168 {
		bk = Q
		goto g
	}
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + aO
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i0 + aO
	*(*uint8)(unsafe.Add(a, uint32(i0))) = uint8(oz)
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1 + aO
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i2 + aO
	*(*uint8)(unsafe.Add(a, uint32(i2))) = uint8(oA)
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i3 + aO
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	i5 = i4 + aO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i5
	*(*uint8)(unsafe.Add(a, uint32(i4))) = uint8(oB)
	eM = i5
	eN = aO
D:
	i9 = eN
	ja = eM
	jb = -1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i9 + oL
	oM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oM + 1
	oN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oN + jb
	bk = ja
g:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oO
	q5 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c))) = q5
	c3 = c + 84
	bY = c + 88
	bZ = c + 132
	c4 = bk
	goto bt
d1:
	eG = eE
	goto d2
d3:
	m.StepsLeft = d - 1
	or = Fn7303(m, eF, eG)
	a = m.M
	d = m.StepsLeft
	bj = or
	goto d4
d5:
	iZ = 0
	goto d8
d6:
	base.MemoryFill(m, bj+eH, int32(0), eH)
	goto d7
eb:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if oI != 133 {
		bk = Q
		goto g
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	i8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i7 + i8
	oJ = 10
	*(*uint8)(unsafe.Add(a, uint32(i7))) = uint8(oJ)
	oK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oK + 2
	eM = Q
	eN = i8
	goto D
E:
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eK + eL
	oG = 10
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oH + eL
	eM = Q
	eN = eL
	goto D
d9:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eK = oF
	goto E
ea:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if oC != 10 {
		eK = eJ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eJ + 1
	oD = 10
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(oD)
	i6 = 2
	oE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oE + i6
	i9 = i6
	ja = Q
	jb = -2
	goto ec
bu:
	m.StepsLeft = d - 1
	oQ = Fn954(m, b, c3, bY, c, bZ)
	a = m.M
	d = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		w = b
		x = c3
		y = bY
		z = bZ
		A = bi
		B = e
		C = c4
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 10
		goto b
	}
	c5 = oQ
	goto bv
bw:
	if c5 != 0 {
		eb = c5
		ec = bY
		aJ = bZ
		aw = bi
		aK = c4
		goto bg
	}
	h = b
	g = c
	goto a
bx:
	jc = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c6 = base.B2i32(uint32(oU+5) < uint32(jc))
	c7 = jc
	goto by
bz:
	if c6 == 0 {
		goto ed
	}
	bo = ay
	eS = az
ee:
	if base.I32_extend8_s(eS) < 0 {
		goto ef
	}
	eV = bo
eg:
	jp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eV + jp
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jq = eW + jp
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jq
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(pa)
	jr = eW
	js = jq
eh:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pb + eX
	pc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pc + eX
	pd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jt = pd - eX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jt
	b0 = jt
	eY = jr
	da = js
	goto bA
ed:
	c8 = c + 120
	eO = 1
	oW = *(*int32)(unsafe.Add(a, uint32(e)))
	eP = *(*int32)(unsafe.Add(a, uint32(c8)))
	jd = (oW - eP) << (uint(eO) % 32)
	if uint32(jd) <= uint32(eO) {
		goto ei
	}
	eQ = jd
ej:
	if eP != 0 {
		goto ek
	}
	m.StepsLeft = d - 1
	oY = Fn7300(m, eQ)
	a = m.M
	d = m.StepsLeft
	bn = oY
el:
	if bn == 0 {
		goto em
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(e)))
	je = *(*int32)(unsafe.Add(a, uint32(c8)))
	eR = oZ - je
	if eR != 0 {
		goto en
	}
eo:
	o0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + (o0 - je)
	o1 = *(*int32)(unsafe.Add(a, uint32(e)))
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + (o1-o2)<<(uint(jf)%32)
	*(*int32)(unsafe.Add(a, uint32(c8))) = bn
	jg = jf
ep:
	if jg == 0 {
		jy = ay
		jz = az
		jA = c6
		goto bG
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	bo = jh
	eS = o3
	goto ee
ei:
	eQ = eO
	goto ej
ek:
	m.StepsLeft = d - 1
	oX = Fn7303(m, eP, eQ)
	a = m.M
	d = m.StepsLeft
	bn = oX
	goto el
em:
	jg = 0
	goto ep
en:
	base.MemoryFill(m, bn+eR, int32(0), eR)
	goto eo
ef:
	c9 = eS & 255
	if c9&224 != 192 {
		goto eq
	}
	eU = bo
er:
	jn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eU + jn
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jo + jn
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(o8)
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = o9
	goto eg
eq:
	ji = base.B2i32(c9&240 == 224)
	if ji == 0 {
		goto es
	}
	eT = bo
et:
	jl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eT + jl
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jm + jl
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(o6)
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eU = o7
	goto er
es:
	if c9&248 != 240 {
		jr = c9
		js = ji
		goto eh
	}
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo + jj
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jk + jj
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(o4)
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eT = o5
	goto et
bB:
	ju = pe
	goto bC
bD:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(q == 11) != 0 {
		goto eu
	}
	eZ = b0
ev:
	pi = m.G1
	if pi|eZ == 0 {
		h = b
		g = c
		goto a
	}
	jw = eZ
	goto bE
eu:
	jv = 1
	m.StepsLeft = d - 1
	pg = Fn742(m, b, jv)
	a = m.M
	d = m.StepsLeft
	ph = m.G1
	if ph == jv {
		w = b
		x = b0
		y = eY
		z = da
		A = bi
		B = e
		C = c7
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 11
		goto b
	}
	eZ = pg
	goto ev
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	ac = jx
	ak = pk
	iK = da
	iL = c7
	goto bj
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bO:
	if s == -1 {
		goto F
	}
	db = c + 120
	e4 = c + 104
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	jQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if e5 != jQ {
		goto ew
	}
ex:
	j3 = 1
ey:
	if j3 == 0 {
		dm = b
		fn = c
		kH = bp
		goto bT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = pB
	if s != 1 {
		goto F
	}
	dd = c + 120
	fa = c + 88
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb != j4 {
		goto ez
	}
eA:
	kh = 1
eB:
	if kh == 0 {
		dn = b
		fo = c
		kI = bp
		goto bV
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = pN
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 21
	q6 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q6
	pO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pO
	q7 = *(*int64)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = q7
	pP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pP
	ki = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ki
	if b3 != 0 {
		goto eC
	}
	kj = 5
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = kj
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = pQ - ki
	kk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if kk != 0 {
		goto eE
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	kl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if kl != 0 {
		goto eG
	}
eH:
	al = b + 148
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fg == pR {
		goto eI
	}
	aU = fg
eJ:
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 40
	q8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aU))) = rc
	fp = c
	fq = 1
	goto x
ew:
	jR = jQ - e5
	jS = *(*int32)(unsafe.Add(a, uint32(e)))
	jT = *(*int32)(unsafe.Add(a, uint32(f)))
	if jS-jT <= jR {
		goto eK
	}
	j1 = e5
	e9 = jR
	j2 = jT
eL:
	if e9 != 0 {
		goto eM
	}
eN:
	py = *(*int32)(unsafe.Add(a, uint32(f)))
	pz = *(*int32)(unsafe.Add(a, uint32(i)))
	pA = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = py + (pz - pA)
	goto ex
eK:
	pq = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = pq
	jU = jS
eO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e6 = 1
	jV = (jU - dc) << (uint(e6) % 32)
	if uint32(jV) <= uint32(e6) {
		goto eP
	}
	e7 = jV
eQ:
	if dc != 0 {
		goto eR
	}
	m.StepsLeft = d - 1
	ps = Fn7300(m, e7)
	a = m.M
	d = m.StepsLeft
	aP = ps
eS:
	if aP == 0 {
		goto eT
	}
	pt = *(*int32)(unsafe.Add(a, uint32(e)))
	jW = *(*int32)(unsafe.Add(a, uint32(db)))
	e8 = pt - jW
	if e8 != 0 {
		goto eU
	}
eV:
	pu = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + (pu - jW)
	pv = *(*int32)(unsafe.Add(a, uint32(e)))
	pw = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + (pv-pw)<<1
	*(*int32)(unsafe.Add(a, uint32(db))) = aP
	px = *(*int32)(unsafe.Add(a, uint32(i)))
	jX = *(*int32)(unsafe.Add(a, uint32(e4)))
	jY = px - jX
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	j0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if jZ-j0 <= jY {
		dc = aP
		jU = jZ
		goto eO
	}
	j1 = jX
	e9 = jY
	j2 = j0
	goto eL
eP:
	e7 = e6
	goto eQ
eR:
	m.StepsLeft = d - 1
	pr = Fn7303(m, dc, e7)
	a = m.M
	d = m.StepsLeft
	aP = pr
	goto eS
eT:
	j3 = 0
	goto ey
eU:
	base.MemoryFill(m, aP+e8, int32(0), e8)
	goto eV
eM:
	base.MemoryCopy(m, j2, j1, e9)
	goto eN
ez:
	j5 = j4 - fb
	j6 = *(*int32)(unsafe.Add(a, uint32(e)))
	j7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if j6-j7 <= j5 {
		goto eW
	}
	kf = fb
	ff = j5
	kg = j7
eX:
	if ff != 0 {
		goto eY
	}
eZ:
	pK = *(*int32)(unsafe.Add(a, uint32(f)))
	pL = *(*int32)(unsafe.Add(a, uint32(j)))
	pM = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(f))) = pK + (pL - pM)
	goto eA
eW:
	pC = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = pC
	j8 = j6
e0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fc = 1
	j9 = (j8 - de) << (uint(fc) % 32)
	if uint32(j9) <= uint32(fc) {
		goto e1
	}
	fd = j9
e2:
	if de != 0 {
		goto e3
	}
	m.StepsLeft = d - 1
	pE = Fn7300(m, fd)
	a = m.M
	d = m.StepsLeft
	aQ = pE
e4:
	if aQ == 0 {
		goto e5
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)))
	ka = *(*int32)(unsafe.Add(a, uint32(dd)))
	fe = pF - ka
	if fe != 0 {
		goto e6
	}
e7:
	pG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + (pG - ka)
	pH = *(*int32)(unsafe.Add(a, uint32(e)))
	pI = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + (pH-pI)<<1
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	pJ = *(*int32)(unsafe.Add(a, uint32(j)))
	kb = *(*int32)(unsafe.Add(a, uint32(fa)))
	kc = pJ - kb
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	ke = *(*int32)(unsafe.Add(a, uint32(f)))
	if kd-ke <= kc {
		de = aQ
		j8 = kd
		goto e0
	}
	kf = kb
	ff = kc
	kg = ke
	goto eX
e1:
	fd = fc
	goto e2
e3:
	m.StepsLeft = d - 1
	pD = Fn7303(m, de, fd)
	a = m.M
	d = m.StepsLeft
	aQ = pD
	goto e4
e5:
	kh = 0
	goto eB
e6:
	base.MemoryFill(m, aQ+fe, int32(0), fe)
	goto e7
eY:
	base.MemoryCopy(m, kg, kf, ff)
	goto eZ
eC:
	kj = 4
	goto eD
eE:
	m.StepsLeft = d - 1
	Fn7301(m, kk)
	a = m.M
	d = m.StepsLeft
	goto eF
eG:
	m.StepsLeft = d - 1
	Fn7301(m, kl)
	a = m.M
	d = m.StepsLeft
	goto eH
e8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	di = c + 32
	ks = fg
	kt = al
	goto bP
eI:
	aR = b + 136
	bq = b + 144
	df = b + 140
	fh = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	pS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != pS {
		aT = fh
		dh = br
		fk = dg
		goto G
	}
	if fh != dg {
		aT = fh
		dh = br
		fk = dg
		goto G
	}
	fi = 1
	km = (dg - br) << (uint(fi) % 32)
	if uint32(km) <= uint32(fi) {
		goto e9
	}
	fj = km
fa:
	if br != 0 {
		goto fb
	}
	m.StepsLeft = d - 1
	pU = Fn7300(m, fj)
	a = m.M
	d = m.StepsLeft
	aS = pU
fc:
	if aS == 0 {
		goto fd
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bq)))
	pW = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aS + (pV - pW)
	pX = *(*int32)(unsafe.Add(a, uint32(al)))
	pY = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aS + (pX - pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(df)))
	p0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aS + (pZ-p0)<<1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	p1 = *(*int32)(unsafe.Add(a, uint32(df)))
	p2 = *(*int32)(unsafe.Add(a, uint32(al)))
	aT = p1
	dh = aS
	fk = p2
G:
	if aT == fk {
		goto fe
	}
ff:
	kr = 1
fg:
	if kr == 0 {
		goto e8
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(al)))
	aU = p7
	goto eJ
e9:
	fj = fi
	goto fa
fb:
	m.StepsLeft = d - 1
	pT = Fn7303(m, br, fj)
	a = m.M
	d = m.StepsLeft
	aS = pT
	goto fc
fd:
	kr = 0
	goto fg
fe:
	fl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if aT == fl {
		goto fh
	}
	kn = aT - fl
	if kn != 0 {
		goto fi
	}
fj:
	p3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	p4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	p5 = *(*int32)(unsafe.Add(a, uint32(al)))
	ko = p4
	kp = p3
	kq = p5
fk:
	*(*int32)(unsafe.Add(a, uint32(al))) = kq - ko + kp
	p6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = p6
	goto ff
fh:
	ko = aT
	kp = dh
	kq = aT
	goto fk
fi:
	base.MemoryCopy(m, dh, fl, kn)
	goto fj
bQ:
	ku = 0
	p9 = m.G1
	if p9 == 2 {
		goto fl
	}
	u = di
	kw = ku
fm:
	qg = m.G1
	if qg == 2 {
		goto fn
	}
	kx = ku
fo:
	qn = m.G1
	if qn != 0 {
		goto fp
	}
	dj = base.B2i32(u == 0)
fq:
	qo = m.G1
	if dj|qo == 0 {
		goto fr
	}
	qq = m.G1
	kz = 0
	if base.B2i32(qq == kz)|base.B2i32(kx == kz) != 0 {
		goto fs
	}
ft:
	qs = m.G1
	if qs == 0 {
		goto fu
	}
	b1 = dj
j:
	qt = m.G1
	if qt == 0 {
		goto fv
	}
	kB = b1
fw:
	kC = kB
fx:
	qu = m.G1
	if qu == 0 {
		goto fy
	}
k:
	qv = m.G1
	if qv == 0 {
		goto fz
	}
H:
	qF = m.G1
	if qF == 1 {
		w = di
		x = ks
		y = kt
		z = e2
		A = e3
		B = e
		C = bp
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 12
		goto b
	}
	goto bR
fl:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 8
	qd = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(kv)))
	qf = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	u = qe
	kw = qf
	goto fm
fA:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = 0
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = u
	*(*int32)(unsafe.Add(a, uint32(kD)+4)) = dj
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 8
	goto H
fn:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	kx = qm
	goto fo
fp:
	dj = kw
	goto fq
fr:
	qp = *(*int32)(unsafe.Add(a, uint32(u)))
	switch qp - 4 {
	case 0:
		goto fB
	default:
		goto k
	case 14, 15, 17:
	case 16:
		goto fC
	}
	ky = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ky == 0 {
		goto k
	}
	kC = ky
	goto fx
fC:
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dl == 0 {
		b1 = dl
		goto j
	}
	m.StepsLeft = d - 1
	Fn7301(m, dl)
	a = m.M
	d = m.StepsLeft
	b1 = dl
	goto j
fB:
	dk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dk == 0 {
		b1 = dk
		goto j
	}
	m.StepsLeft = d - 1
	Fn7301(m, dk)
	a = m.M
	d = m.StepsLeft
	b1 = dk
	goto j
fs:
	m.StepsLeft = d - 1
	Fn7188(m, 16827600, 16875796, 586, 16844961)
	a = m.M
	d = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto fA
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	kA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kA == 0 {
		goto k
	}
	kB = kA
	goto fw
fy:
	m.StepsLeft = d - 1
	Fn7301(m, kC)
	a = m.M
	d = m.StepsLeft
	goto k
fz:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(u))) = b2
	goto H
bU:
	*(*int32)(unsafe.Add(a, uint32(dm))) = 1
	h = dm
	g = fn
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(dn))) = 1
	h = dn
	g = fo
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 16816881
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	rd = *(*int64)(unsafe.Add(a, uint32(aA)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rd
	qK = *(*int32)(unsafe.Add(a, uint32(aA)+152))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = qK
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16834843
	re = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = re
	qL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = qL
	goto bY
bZ:
	kM = h
	goto b6
b0:
	m.StepsLeft = d - 1
	Fn7301(m, kJ)
	a = m.M
	d = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = d - 1
	Fn7301(m, kK)
	a = m.M
	d = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = d - 1
	Fn7301(m, kL)
	a = m.M
	d = m.StepsLeft
	goto b5
b7:
	m.G0 = fp + 160
	m.StepsLeft = d
	return fq
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, eX, eY, eZ, e0, e1, aG, e2, e3, e4, e5, e6, aH, a8, a9, ba int32
	var bb, e7, e8, e9, fa, fb, fc, fd, fe, cU, ff, fg, fh, fi, fj, p int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, v, cV, k int32
	var bR, N, b, W, X, bS, bc, E, bd, cW, fx, fy, fz, fA, fB, fC int32
	var fD, Y, fE, fF, cX, fG, be, i, fH, cY, fI, fJ, d, fK, cZ, fL int32
	var bf, bg, fM, fN, c0, fO, fP, c1, fQ, c2, c3, e, fR, bT, fS, fT int32
	var fU, fV, c4, c5, F, aI, fW, O, fX, Z, j, fY, fZ, f0, f1, bh int32
	var f2, bi, f3, Q, bj, f4, aJ, c6, f5, bU, c7, G, f6, c8, aK, f7 int32
	var c9, bV, da, aL, f8, aM, f9, bk, db, dc, bW, ga, bl, bm, ao, aN int32
	var gb, gc, gd, dd, de, bn, ge, gf, bX, df, ap, dg, dh, bo, bp, bY int32
	var aO, bZ, b0, bq, H, di, dj, dk, b1, gg, gh, br, dl, dm, b2, bs int32
	var dn, gi, bt, do, B, bu, bv, dp, gj, dq, gk, gl, gm, dr, b3, I int32
	var gn, gp, ds, b4, dt, aP, du, b5, dv, aQ, dw, b6, dx, bw, dy, b7 int32
	var dz, bx, dA, b8, dB, by, dC, b9, dD, bz, dE, ca, dF, bA, dG, dH int32
	var cb, cc, aR, cd, ce, cf, bB, w, dI, dJ, dK, dL, gq, gr, bC, dM int32
	var dN, cg, aS, gs, bD, dO, ch, dP, aq, R, bE, bF, bG, ci, gt, cj int32
	var gu, gv, gw, gx, gy, dQ, dR, gz, bH, gA, gB, gC, g, dS, dT, gD int32
	var ck, dU, gE, gF, cl, aT, dV, gG, cm, dW, gH, gI, cn, aU, dX, gJ int32
	var co, dY, gK, gL, cp, aV, dZ, gM, cq, d0, gN, gO, cr, aW, d1, gP int32
	var cs, d2, gQ, gR, ct, aX, d3, d4, gS, cu, d5, gT, gU, aY, d6, d7 int32
	var d8, gV, cv, d9, gW, aa, ea, gX, gY, gZ, g0, cw, aZ, eb, ar, cx int32
	var g1, ab, P, g2, cy, g3, g4, g5, g6, ec, a0, a1, ac, ad, ae, af int32
	var n, x, q, y, z, ed, g7, l, bI, cz, ag, A, as, at, g8, g9 int32
	var ha, r, hb, hc, hd, he, hf, ee, ef, bJ, a2, hg, hh, hi, S, ah int32
	var eg, hj, ai, bK, cA, eh, ei, hk, hl, hm, ej, a3, hn, T, ek, ho int32
	var el, hp, hq, hr, cB, U, J, aj, hs, ht, cC, hu, em, en, cD, hv int32
	var cE, eo, cF, hw, a4, s, hx, hy, hz, hA, C, K, L, ep, hB, o int32
	var cG, a5, au, cH, bL, hC, hD, hE, t, hF, hG, hH, hI, hJ, cI, cJ int32
	var av, a6, cK, hK, hL, hM, ak, al, am, eq, hN, bM, er, es, et, eu int32
	var hO, hP, hQ, ev, ew, hR, V, bN, bO, bP, cL, hS, cM, hT, hU, hV int32
	var hW, hX, ex, ey, hY, bQ, hZ, h0, h1, h, h2, cN, an, ez, eA, h3 int32
	var eB, h4, cO, eC, h5, eD, h6, cP, eE, h7, eF, h8, cQ, eG, h9, eH int32
	var ia, eI, cR, ib, eJ, ic, eK, cS, id, eL, ie, eM, cT, ig, eN, f int32
	var ih, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, ii, ij, ik, il, im int32
	var in, u, io, ip, iq, eO, eP, eQ, eR, eS, eT, ir, eU, is, it, iu int32
	var iv, iw, ix, iy, a7, iz, iA, iB int32
	var eV, eW int64
	D = 0
	eX = m.G1
	if eX == 2 {
		goto r
	}
	aH = l0
	a8 = l1
	a9 = l2
	ba = l3
	bb = l4
s:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto t
	}
	cU = 0
u:
	if base.B2i32(e7 == 0)|base.B2i32(cU == 0) != 0 {
		goto v
	}
	eU = aH
w:
	is = m.G1
	if is == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = e2
	a8 = e3
	a9 = e4
	ba = e5
	bb = e6
	goto s
y:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = eS
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	m.StepsLeft = c
	return 0
t:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cU = fe
	goto u
v:
	ff = m.G1
	if ff == 2 {
		goto z
	}
	v = a9
	cV = D
	k = bb
	bR = D
	N = a8
	b = ba
	W = D
	X = aH
	bS = D
	bc = D
	E = D
	bd = D
	cW = D
A:
	fx = m.G1
	if fx == 2 {
		goto B
	}
	Y = D
C:
	fE = m.G1
	if fE == 0 {
		goto D
	}
	be = cV
	i = cW
E:
	fH = m.G1
	cY = 0
	if base.B2i32(fH == cY)|base.B2i32(Y == cY) != 0 {
		goto F
	}
	d = bS
G:
	fK = m.G1
	if fK == 0 {
		goto H
	}
	bf = be
	bg = bR
I:
	fM = m.G1
	if fM|bf == 0 {
		goto J
	}
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(Y == 1) != 0 {
		goto K
	}
	c2 = bg
L:
	c3 = bf
	e = c2
M:
	fR = m.G1
	if fR != 0 {
		goto N
	}
	bT = base.B2i32(125152 < uint32(d-65))
O:
	fS = m.G1
	if fS == 0 {
		goto P
	}
	l = bT
	bI = N
	cz = W
	ag = X
	A = bc
	as = E
	at = bd
Q:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(Y == 2) != 0 {
		goto R
	}
	r = bI
S:
	hb = m.G1
	hc = m.G1
	if hc != 0 {
		goto T
	}
	if 125152 < uint32(r-65) {
		S = r
		ah = as
		goto g
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>13)&524286)+uint32(_consts[48]))))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(r&127<<1)+uint32(_consts[49]))))
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&254)+uint32(_consts[50]))))
	ee = hd + (he + hf)
	if 3084 < uint32(ee) {
		S = r
		ah = as
		goto g
	}
	ef = int32(*(*int16)(unsafe.Add(a, uint32(ee<<1)+uint32(_consts[51]))))
	if ef < 0 {
		S = r
		ah = as
		goto g
	}
	bJ = ef * 20
	a2 = bJ + 18357636
	if a2 == 0 {
		S = r
		ah = a2
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[52])))
	if hg != r {
		S = r
		ah = a2
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[53])))
	if hh&7 != 1 {
		S = r
		ah = a2
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[54])))
	S = hi
	ah = a2
g:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	eg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ai = S
	bK = eg
	cA = ah
	eh = base.B2i32(eg == hj)
U:
	if eh != 0 {
		goto V
	}
	ei = 1
W:
	if ei != 0 {
		goto X
	}
	a3 = bK
Y:
	hn = m.G1
	if hn == 0 {
		goto Z
	}
	o = l
	cG = e
	a5 = ai
	au = ag
	cH = d
	bL = cA
aa:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(Y == 4) != 0 {
		goto ab
	}
	t = cG
ac:
	hF = m.G1
	hG = m.G1
	if hG != 0 {
		goto ad
	}
	if 125152 < uint32(t-65) {
		ak = t
		al = au
		am = A
		goto h
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>13)&524286)+uint32(_consts[48]))))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(t&127<<1)+uint32(_consts[49]))))
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&254)+uint32(_consts[50]))))
	cI = hH + (hI + hJ)
	if 3084 < uint32(cI) {
		ak = t
		al = cI
		am = A
		goto h
	}
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[51]))))
	if cJ < 0 {
		ak = t
		al = cJ
		am = A
		goto h
	}
	av = cJ * 20
	a6 = av + 18357636
	if a6 == 0 {
		ak = t
		al = av
		am = a6
		goto h
	}
	cK = av + 18357632
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[52])))
	if t != hK {
		ak = t
		al = cK
		am = a6
		goto h
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[53])))
	if hL&7 != 1 {
		ak = t
		al = cK
		am = a6
		goto h
	}
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54])))
	ak = hM
	al = cK
	am = a6
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	eq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bM = eq
	er = al
	es = am
	et = base.B2i32(eq == hN)
ae:
	if et != 0 {
		goto af
	}
	eu = 1
ag:
	if eu != 0 {
		goto ah
	}
	ew = bM
ai:
	hR = m.G1
	if hR == 0 {
		goto aj
	}
	eN = o
ak:
	f = eN
a:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ir = m.G1
	if ir == 1 {
		goto y
	}
	eU = eT
	goto w
z:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 52
	fj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(p)))
	fl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = fw
	cV = fn
	k = fk
	bR = fo
	N = fl
	b = fm
	W = fp
	X = fv
	bS = fq
	bc = fr
	E = fs
	bd = ft
	cW = fu
	goto A
i:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = aF
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = i
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 52
	eO = aH
	eP = a8
	eQ = a9
	eR = ba
	eS = bb
	eT = 0
	goto m
B:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	Y = fD
	goto C
D:
	fF = m.G0
	cX = fF + -64
	m.G0 = cX
	fG = *(*int32)(unsafe.Add(a, uint32(k+20)))
	be = fG
	i = cX
	goto E
F:
	m.StepsLeft = c - 1
	fI = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, N, v, k)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		aw = be
		ax = bR
		ay = N
		az = W
		aA = X
		aB = bS
		aC = bc
		aD = E
		aE = bd
		aF = 0
		goto i
	}
	d = fI
	goto G
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fL = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bf = base.B2i32(cZ != fL)
	bg = cZ
	goto I
J:
	fN = base.B2i32(uint32(N) < uint32(v))
	if uint32(N) < uint32(v) {
		goto am
	}
	c0 = 0
an:
	c3 = fN
	e = c0
	goto M
am:
	c0 = bg
	goto an
K:
	m.StepsLeft = c - 1
	fP = Fn4948(m, N, v, k)
	a = m.M
	c = m.StepsLeft
	c1 = 1
	fQ = m.G1
	if fQ == c1 {
		aw = bf
		ax = bg
		ay = N
		az = W
		aA = X
		aB = d
		aC = bc
		aD = E
		aE = bd
		aF = c1
		goto i
	}
	c2 = fP
	goto L
N:
	bT = c3
	goto O
P:
	if bT != 0 {
		aa = W
		goto j
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[48]))))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[50]))))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[49]))))
	c4 = fT + (fU + fV)
	if 3084 < uint32(c4) {
		aa = W
		goto j
	}
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(c4<<1)+uint32(_consts[51]))))
	if c5 < 0 {
		aa = W
		goto j
	}
	F = c5 * 20
	aI = F + 18357636
	if aI == 0 {
		aa = aI
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	if d != fW {
		aa = aI
		goto j
	}
	O = 1
	fX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	Z = fX & 7
	if Z == O {
		goto ao
	}
	bW = 0
	ga = base.B2i32(X&1073741824 == bW)
	if X&1073741824 == bW {
		ac = bW
		ad = aI
		ae = Z
		af = ga
		goto f
	}
	bl = 0
	bm = i + 16
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bl+(F+18357640))))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ao
	aN = 1
	if 125154 < uint32(ao-97) {
		ap = aN
		goto k
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>13)&524286)+uint32(_consts[44]))))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>6)&254)+uint32(_consts[46]))))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(ao&127<<1)+uint32(_consts[45]))))
	dd = gb + (gc + gd)
	if 2773 < uint32(dd) {
		ap = aN
		goto k
	}
	de = int32(*(*int16)(unsafe.Add(a, uint32(dd<<1)+uint32(_consts[47]))))
	if de < 0 {
		ap = aN
		goto k
	}
	bn = de * 20
	if bn+17977972 == 0 {
		ap = aN
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[55])))
	if ge != ao {
		ap = aN
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	bX = gf & 7
	if bX == 0 {
		goto n
	}
	df = bX << 2
	if df == 0 {
		goto n
	}
	base.MemoryCopy(m, bm+4, bn+17977976, df)
n:
	ap = bX + 1
k:
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(i+dg+bl))) = ap
	dh = bl + dg
	if Z<<2 != dh {
		bl = dh
		bm = bm + 16
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z != 2 {
		goto aq
	}
	if bo <= 0 {
		goto ar
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bY = 0
	aO = bY
	bZ = bY
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bp <= 0 {
		bt = aO
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i+16+bZ<<2)))
	if bp != 1 {
		goto at
	}
	dm = 0
	b2 = aO
au:
	bs = b + b2*20
	*(*int32)(unsafe.Add(a, uint32(bs))) = e
	*(*int32)(unsafe.Add(a, uint32(bs+8))) = b0
	dn = 2
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = dn
	gi = *(*int32)(unsafe.Add(a, uint32(i+32+dm<<(uint(dn)%32))))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = gi
	bt = b2 + 1
o:
	do = bZ + 1
	if bo != do {
		aO = bt
		bZ = do
		goto as
	}
	B = bt
av:
	bu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	if 7963 < uint32(bu-97) {
		f = B
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	if 7963 < uint32(bv-97) {
		f = B
		goto a
	}
	dp = 7
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(dp)%32)))+uint32(_consts[58]))))
	dq = 127
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bu&dq)+uint32(_consts[58]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(dp)%32)))+uint32(_consts[58]))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bv&dq)+uint32(_consts[58]))))
	dr = gj + (gk + (gl + gm)) + 3
	if 78 < uint32(dr) {
		f = B
		goto a
	}
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[59]))))
	if b3 < 0 {
		f = B
		goto a
	}
	I = b3 & 65535 * 20
	gn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	if gn != bu {
		f = B
		goto a
	}
	if I+18005888 == -8 {
		f = B
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	if bv != gp {
		f = B
		goto a
	}
	eV = base.I64_extend_i32_u(b3) & 65535
	ds = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	if ds != d {
		goto aw
	}
	aP = B
ax:
	if int64(1)<<(uint(eV)%64)&540431957423390527 != 0 {
		f = aP
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	if du != d {
		goto ay
	}
	aQ = aP
az:
	if int64(1)<<(uint(eV)%64)&36028794880032960 != 0 {
		f = aQ
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	if dw != d {
		goto aA
	}
	bw = aQ
aB:
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	if dy != d {
		goto aC
	}
	bx = bw
aD:
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	if dA != d {
		goto aE
	}
	by = bx
aF:
	dC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	if dC != d {
		goto aG
	}
	bz = by
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	if d == dE {
		f = bz
		goto a
	}
	ca = b + bz*20
	*(*int32)(unsafe.Add(a, uint32(ca))) = e
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = dE
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = dF
	f = bz + dF
	goto a
b:
	if X&1073741824 == 0 {
		f = n
		goto a
	}
	ed = e + N
	if uint32(v) <= uint32(ed) {
		f = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	g7 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	l = n
	bI = g7
	cz = x
	ag = ed
	A = q
	as = y
	at = z
	goto Q
f:
	n = ac
	x = ad
	q = d
	y = ae
	z = af
	goto b
j:
	ea = 0
	gX = base.B2i32(125154 < uint32(d-97))
	if 125154 < uint32(d-97) {
		ac = ea
		ad = aa
		ae = E
		af = gX
		goto f
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[44]))))
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[45]))))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[46]))))
	cw = gY + (gZ + g0)
	aZ = base.B2i32(2773 < uint32(cw))
	if 2773 < uint32(cw) {
		ac = ea
		ad = aa
		ae = E
		af = aZ
		goto f
	}
	eb = int32(*(*int16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[47]))))
	if eb < 0 {
		a0 = aa
		a1 = aZ
		goto l
	}
	ar = eb * 20
	cx = ar + 17977972
	if cx == 0 {
		a0 = cx
		a1 = aZ
		goto l
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	if d != g1 {
		a0 = cx
		a1 = aZ
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	if ab&4 != 0 {
		a0 = ab
		a1 = aZ
		goto l
	}
	P = ab & 3
	g2 = base.B2i32(P == 0)
	if P == 0 {
		a0 = ab
		a1 = g2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cy
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g3
	g4 = base.B2i32(P == cy)
	if P == cy {
		ac = P
		ad = ab
		ae = E
		af = g4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g5
	g6 = base.B2i32(P == 2)
	if P == 2 {
		ac = P
		ad = ab
		ae = E
		af = g6
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = e
	ec = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ec
	ac = P
	ad = ab
	ae = E
	af = ec
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	fY = base.B2i32(125154 < uint32(j-97))
	if 125154 < uint32(j-97) {
		n = O
		x = aI
		q = j
		y = Z
		z = fY
		goto b
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>13)&524286)+uint32(_consts[44]))))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(j&127<<1)+uint32(_consts[45]))))
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&254)+uint32(_consts[46]))))
	bh = fZ + (f0 + f1)
	f2 = base.B2i32(2773 < uint32(bh))
	if 2773 < uint32(bh) {
		n = O
		x = bh
		q = j
		y = Z
		z = f2
		goto b
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[47]))))
	f3 = base.B2i32(bi < 0)
	if bi < 0 {
		n = O
		x = bi
		q = j
		y = Z
		z = f3
		goto b
	}
	Q = bi * 20
	bj = Q + 17977972
	f4 = base.B2i32(bj == 0)
	if bj == 0 {
		n = O
		x = Q
		q = j
		y = bj
		z = f4
		goto b
	}
	aJ = Q + 17977968
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	f5 = base.B2i32(j != c6)
	if j != c6 {
		n = O
		x = aJ
		q = j
		y = bj
		z = f5
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	c7 = bU & 4
	if c7 != 0 {
		n = O
		x = aJ
		q = j
		y = bU
		z = c7
		goto b
	}
	G = bU & 3
	f6 = base.B2i32(G == 0)
	if G == 0 {
		n = O
		x = aJ
		q = j
		y = G
		z = f6
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	if d != c8 {
		goto aI
	}
	aK = O
aJ:
	f7 = base.B2i32(G == 1)
	if G == 1 {
		n = aK
		x = aJ
		q = j
		y = G
		z = f7
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[70])))
	if d != c9 {
		goto aK
	}
	aL = aK
aL:
	f8 = base.B2i32(G == 2)
	if G == 2 {
		n = aL
		x = aJ
		q = j
		y = G
		z = f8
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	f9 = base.B2i32(d == aM)
	if d == aM {
		n = aL
		x = aM
		q = j
		y = G
		z = f9
		goto b
	}
	bk = aL*20 + b
	*(*int32)(unsafe.Add(a, uint32(bk))) = e
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = aM
	db = bk + 4
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	n = aL + dc
	x = aM
	q = j
	y = bk
	z = db
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c8
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	aK = 2
	goto aJ
aK:
	bV = aK*20 + b
	*(*int32)(unsafe.Add(a, uint32(bV))) = e
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = c9
	da = 1
	*(*int32)(unsafe.Add(a, uint32(bV+4))) = da
	aL = aK + da
	goto aL
p:
	R = 0
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	if 867 < uint32(bE-102) {
		g = R
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	if 867 < uint32(bF-102) {
		g = R
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	if 867 < uint32(bG-102) {
		g = R
		goto d
	}
	ci = 7
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(ci)%32)))+uint32(_consts[73]))))
	cj = 127
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bE&cj)+uint32(_consts[73]))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(ci)%32)))+uint32(_consts[73]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bF&cj)+uint32(_consts[73]))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bG&cj)+uint32(_consts[73]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(ci)%32)))+uint32(_consts[73]))))
	dQ = gt + (gu + (gv + (gw + (gx + gy))))
	if 25 < uint32(dQ) {
		g = R
		goto d
	}
	dR = dQ + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(dR))%64)&106102737862656 == 0 {
		g = R
		goto d
	}
	gz = int32(*(*int16)(unsafe.Add(a, uint32(dR<<1)+uint32(_consts[74]))))
	bH = gz * 24
	gA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[75])))
	if bE != gA {
		g = R
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[76])))
	if bF != gB {
		g = R
		goto d
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[77])))
	if bG != gC {
		g = R
		goto d
	}
	g = bH + 18007084
d:
	if g == 0 {
		f = aq
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(dS&7-3) < 4294967294 {
		f = aq
		goto a
	}
	dT = g + 4
	gD = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gD != d {
		goto aM
	}
	cl = dS
	aT = aq
aN:
	if cl&6 == 0 {
		f = aT
		goto a
	}
	dV = g + 8
	gG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if gG != d {
		goto aO
	}
	cn = cl
	aU = aT
aP:
	if uint32(cn&7) < 3 {
		f = aU
		goto a
	}
	dX = g + 12
	gJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gJ != d {
		goto aQ
	}
	cp = cn
	aV = aU
aR:
	if cp&4 == 0 {
		f = aV
		goto a
	}
	dZ = g + 16
	gM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if gM != d {
		goto aS
	}
	cr = cp
	aW = aV
aT:
	if uint32(cr&7) < 5 {
		f = aW
		goto a
	}
	d1 = g + 20
	gP = *(*int32)(unsafe.Add(a, uint32(d1)))
	if gP != d {
		goto aU
	}
	ct = cr
	aX = aW
aV:
	d3 = 6
	if ct&d3 != d3 {
		f = aX
		goto a
	}
	d4 = g + 24
	gS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if gS != d {
		goto aW
	}
	aY = aX
	d6 = ct
aX:
	d7 = 7
	if d6&d7 != d7 {
		f = aY
		goto a
	}
	d8 = g + 28
	gV = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d == gV {
		f = aY
		goto a
	}
	cv = b + aY*20
	*(*int32)(unsafe.Add(a, uint32(cv))) = e
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = d9
	gW = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = gW
	f = aY + d9
	goto a
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = dG
	cc = D
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < dH {
		goto a0
	}
	ch = cb
a1:
	dP = cc + 1
	if dP != bo {
		cb = ch
		cc = dP
		goto aZ
	}
	aq = ch
	goto p
aq:
	if 0 < bo {
		goto aY
	}
	aq = 0
	goto p
ar:
	B = 0
	goto av
at:
	bq = i + 36
	H = b + aO*20
	di = 0
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	dj = 8
	*(*int32)(unsafe.Add(a, uint32(H+dj))) = b0
	dk = 4
	b1 = 2
	*(*int32)(unsafe.Add(a, uint32(H+dk))) = b1
	*(*int32)(unsafe.Add(a, uint32(H+28))) = b0
	*(*int32)(unsafe.Add(a, uint32(H+24))) = b1
	*(*int32)(unsafe.Add(a, uint32(H+20))) = e
	gg = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(H+32))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(bq-dk)))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = gh
	br = di - b1
	if bY-bp&2147483646 != br {
		bq = bq + dj
		H = H + 40
		di = br
		goto a2
	}
	dl = aO - br
	if bp&1 == 0 {
		bt = dl
		goto o
	}
	dm = 0 - br
	b2 = dl
	goto au
aw:
	b4 = b + B*20
	*(*int32)(unsafe.Add(a, uint32(b4))) = e
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = ds
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(b4+4))) = dt
	aP = B + dt
	goto ax
ay:
	b5 = b + aP*20
	*(*int32)(unsafe.Add(a, uint32(b5))) = e
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = du
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(b5+4))) = dv
	aQ = aP + dv
	goto az
aA:
	b6 = b + aQ*20
	*(*int32)(unsafe.Add(a, uint32(b6))) = e
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = dw
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = dx
	bw = aQ + dx
	goto aB
aC:
	b7 = b + bw*20
	*(*int32)(unsafe.Add(a, uint32(b7))) = e
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = dy
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = dz
	bx = bw + dz
	goto aD
aE:
	b8 = b + bx*20
	*(*int32)(unsafe.Add(a, uint32(b8))) = e
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = dA
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = dB
	by = bx + dB
	goto aF
aG:
	b9 = b + by*20
	*(*int32)(unsafe.Add(a, uint32(b9))) = e
	*(*int32)(unsafe.Add(a, uint32(b9+8))) = dC
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = dD
	bz = by + dD
	goto aH
a0:
	aR = cb
	cd = 0
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA <= 0 {
		bD = aR
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i+32+cd<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+16+cc<<2)))
	if bA != 1 {
		goto a4
	}
	dN = 0
	cg = aR
a5:
	aS = b + cg*20
	*(*int32)(unsafe.Add(a, uint32(aS))) = e
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = ce
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = cf
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = 3
	gs = *(*int32)(unsafe.Add(a, uint32(i+48+dN<<2)))
	*(*int32)(unsafe.Add(a, uint32(aS+16))) = gs
	bD = cg + 1
q:
	dO = cd + 1
	if dH != dO {
		aR = bD
		cd = dO
		goto a3
	}
	ch = bD
	goto a1
a4:
	bB = i + 52
	w = b + aR*20
	dI = 0
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ce
	dJ = 8
	*(*int32)(unsafe.Add(a, uint32(w+dJ))) = cf
	dK = 4
	dL = 3
	*(*int32)(unsafe.Add(a, uint32(w+dK))) = dL
	*(*int32)(unsafe.Add(a, uint32(w+32))) = ce
	*(*int32)(unsafe.Add(a, uint32(w+28))) = cf
	*(*int32)(unsafe.Add(a, uint32(w+24))) = dL
	*(*int32)(unsafe.Add(a, uint32(w+20))) = e
	gq = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(w+36))) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(bB-dK)))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gr
	bC = dI - 2
	if bC != dG-bA&2147483646 {
		bB = bB + dJ
		w = w + 40
		dI = bC
		goto a6
	}
	dM = aR - bC
	if bA&1 == 0 {
		bD = dM
		goto q
	}
	dN = 0 - bC
	cg = dM
	goto a5
aM:
	ck = b + aq*20
	*(*int32)(unsafe.Add(a, uint32(ck))) = e
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = dU
	gE = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ck+8))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = gF
	aT = aq + dU
	goto aN
aO:
	cm = b + aT*20
	*(*int32)(unsafe.Add(a, uint32(cm))) = e
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = dW
	gH = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(cm+8))) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = gI
	aU = aT + dW
	goto aP
aQ:
	co = b + aU*20
	*(*int32)(unsafe.Add(a, uint32(co))) = e
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(co+4))) = dY
	gK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(co+8))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = gL
	aV = aU + dY
	goto aR
aS:
	cq = b + aV*20
	*(*int32)(unsafe.Add(a, uint32(cq))) = e
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(cq+4))) = d0
	gN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(cq+8))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = gO
	aW = aV + d0
	goto aT
aU:
	cs = b + aW*20
	*(*int32)(unsafe.Add(a, uint32(cs))) = e
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = d2
	gQ = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(cs+8))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = gR
	aX = aW + d2
	goto aV
aW:
	cu = b + aX*20
	*(*int32)(unsafe.Add(a, uint32(cu))) = e
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = d5
	gT = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = aX + d5
	d6 = gU
	goto aX
l:
	ac = 0
	ad = a0
	ae = E
	af = a1
	goto f
R:
	m.StepsLeft = c - 1
	g9 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, ag, v, k)
	a = m.M
	c = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		aw = l
		ax = e
		ay = bI
		az = cz
		aA = ag
		aB = d
		aC = A
		aD = as
		aE = at
		aF = 2
		goto i
	}
	r = g9
	goto S
T:
	ai = r
	bK = cz
	cA = as
	eh = at
	goto U
V:
	ei = hb
	goto W
X:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(Y == 3) != 0 {
		goto a7
	}
	ej = bK
a8:
	a3 = ej
	goto Y
a7:
	m.StepsLeft = c - 1
	hl = Fn4948(m, ag, v, k)
	a = m.M
	c = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		aw = l
		ax = e
		ay = ai
		az = bK
		aA = ag
		aB = d
		aC = A
		aD = cA
		aE = at
		aF = 3
		goto i
	}
	ej = hl
	goto a8
Z:
	T = e + a3
	if 7963 < uint32(A-97) {
		C = l
		K = e
		L = d
		goto c
	}
	if 7963 < uint32(ai-97) {
		C = l
		K = e
		L = d
		goto c
	}
	ek = 7
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(ek)%32)))+uint32(_consts[58]))))
	el = 127
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(A&el)+uint32(_consts[58]))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ek)%32)))+uint32(_consts[58]))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ai&el)+uint32(_consts[58]))))
	cB = ho + (hp + (hq + hr)) + 3
	if 78 < uint32(cB) {
		C = l
		K = cB
		L = d
		goto c
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(cB<<1)+uint32(_consts[59]))))
	if U < 0 {
		C = l
		K = U
		L = d
		goto c
	}
	J = U & 65535 * 20
	aj = J + 18005888
	hs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	if A != hs {
		C = l
		K = U
		L = aj
		goto c
	}
	if aj == -8 {
		C = l
		K = U
		L = aj
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[61])))
	if ht != ai {
		C = l
		K = U
		L = aj
		goto c
	}
	cC = b + l*20
	*(*int32)(unsafe.Add(a, uint32(cC))) = T
	hu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cC+8))) = hu
	em = 1
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = em
	en = l + em
	eW = int64(1) << (uint(base.I64_extend_i32_u(U)) % 64)
	if eW&540431957423390527 != 0 {
		goto a9
	}
	cD = b + en*20
	*(*int32)(unsafe.Add(a, uint32(cD))) = T
	hv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = hv
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = 1
	cE = l + 2
	if eW&36028794880032960 != 0 {
		goto ba
	}
	eo = 20
	cF = b + cE*eo
	*(*int32)(unsafe.Add(a, uint32(cF))) = T
	hw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = hw
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = a4
	s = b + l*eo
	hx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(s+128))) = hx
	*(*int32)(unsafe.Add(a, uint32(s+124))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+120))) = T
	hy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(s+108))) = hy
	*(*int32)(unsafe.Add(a, uint32(s+104))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+100))) = T
	hz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(s+88))) = hz
	*(*int32)(unsafe.Add(a, uint32(s+84))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+80))) = T
	hA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(s+68))) = hA
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+60))) = T
	C = l + 7
	K = s
	L = aj
c:
	ep = a3 + ag
	if uint32(v) <= uint32(ep) {
		f = C
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(k+20)))
	o = C
	cG = K
	a5 = ep
	au = hB
	cH = L
	bL = T
	goto aa
a9:
	C = en
	K = U
	L = aj
	goto c
ba:
	C = cE
	K = cE
	L = aj
	goto c
ab:
	m.StepsLeft = c - 1
	hD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, a5, v, k)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		aw = o
		ax = cG
		ay = a5
		az = a3
		aA = au
		aB = cH
		aC = A
		aD = bL
		aE = at
		aF = 4
		goto i
	}
	t = hD
	goto ac
ad:
	bM = t
	er = au
	es = A
	et = au
	goto ae
af:
	eu = hF
	goto ag
ah:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(Y == 5) != 0 {
		goto bb
	}
	ev = bM
bc:
	ew = ev
	goto ai
bb:
	m.StepsLeft = c - 1
	hP = Fn4948(m, a5, v, k)
	a = m.M
	c = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		aw = o
		ax = bM
		ay = a5
		az = a3
		aA = er
		aB = cH
		aC = es
		aD = bL
		aE = at
		aF = 5
		goto i
	}
	ev = hP
	goto bc
aj:
	V = 0
	bN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if 867 < uint32(bN-102) {
		h = V
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if 867 < uint32(bO-102) {
		h = V
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if 867 < uint32(bP-102) {
		h = V
		goto e
	}
	cL = 7
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(cL)%32)))+uint32(_consts[73]))))
	cM = 127
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bN&cM)+uint32(_consts[73]))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(cL)%32)))+uint32(_consts[73]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bO&cM)+uint32(_consts[73]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bP&cM)+uint32(_consts[73]))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(cL)%32)))+uint32(_consts[73]))))
	ex = hS + (hT + (hU + (hV + (hW + hX))))
	if 25 < uint32(ex) {
		h = V
		goto e
	}
	ey = ex + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(ey))%64)&106102737862656 == 0 {
		h = V
		goto e
	}
	hY = int32(*(*int16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[74]))))
	bQ = hY * 24
	hZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[75])))
	if bN != hZ {
		h = V
		goto e
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[76])))
	if bO != h0 {
		h = V
		goto e
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
	if bP != h1 {
		h = V
		goto e
	}
	h = bQ + 18007084
e:
	if h == 0 {
		f = o
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(h2&7-3) < 4294967294 {
		f = o
		goto a
	}
	cN = b + o*20
	an = ew + bL
	*(*int32)(unsafe.Add(a, uint32(cN))) = an
	ez = 4
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(cN+ez))) = eA
	h3 = *(*int32)(unsafe.Add(a, uint32(h+ez)))
	*(*int32)(unsafe.Add(a, uint32(cN+8))) = h3
	eB = o + eA
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h4&6 == 0 {
		goto bd
	}
	cO = b + eB*20
	*(*int32)(unsafe.Add(a, uint32(cO))) = an
	*(*int32)(unsafe.Add(a, uint32(cO+4))) = 1
	eC = 8
	h5 = *(*int32)(unsafe.Add(a, uint32(h+eC)))
	*(*int32)(unsafe.Add(a, uint32(cO+eC))) = h5
	eD = o + 2
	h6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(h6&7) < 3 {
		goto be
	}
	cP = b + eD*20
	*(*int32)(unsafe.Add(a, uint32(cP))) = an
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(cP+eE))) = 1
	h7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(cP+8))) = h7
	eF = o + 3
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h8&eE == 0 {
		goto bf
	}
	cQ = b + eF*20
	*(*int32)(unsafe.Add(a, uint32(cQ))) = an
	eG = 4
	*(*int32)(unsafe.Add(a, uint32(cQ+eG))) = 1
	h9 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = h9
	eH = o + eG
	ia = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ia&7) < 5 {
		goto bg
	}
	eI = 20
	cR = b + eH*eI
	*(*int32)(unsafe.Add(a, uint32(cR))) = an
	*(*int32)(unsafe.Add(a, uint32(cR+4))) = 1
	ib = *(*int32)(unsafe.Add(a, uint32(h+eI)))
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = ib
	eJ = o + 5
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	eK = 6
	if ic&eK != eK {
		goto bh
	}
	cS = b + eJ*20
	*(*int32)(unsafe.Add(a, uint32(cS))) = an
	*(*int32)(unsafe.Add(a, uint32(cS+4))) = 1
	id = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(cS+8))) = id
	eL = o + 6
	ie = *(*int32)(unsafe.Add(a, uint32(h)))
	eM = 7
	if ie&eM != eM {
		goto bi
	}
	cT = b + eL*20
	*(*int32)(unsafe.Add(a, uint32(cT))) = an
	*(*int32)(unsafe.Add(a, uint32(cT+4))) = 1
	ig = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(cT+8))) = ig
	eN = o + 7
	goto ak
bd:
	f = eB
	goto a
be:
	f = eD
	goto a
bf:
	f = eF
	goto a
bg:
	f = eH
	goto a
bh:
	f = eJ
	goto a
bi:
	f = eL
	goto a
al:
	m.G0 = i - -64
	eO = aH
	eP = a8
	eQ = a9
	eR = ba
	eS = bb
	eT = f
	goto m
x:
	m.StepsLeft = c
	return eU
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, tv, tw, tx, ty, tz, aB, tA, tB, tC, tD, tE, tF, tG, tH, tI int32
	var tJ, tK, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, tL, tM, tN int32
	var tO, tP, tQ, tR, l, tS, mB, mC, mD, c, mE, E, aV, F, mF, mG int32
	var T, aC, J, es, et, tT, tU, hP, eu, tV, mH, mI, tW, hQ, mJ, mK int32
	var tX, tY, mL, mM, tZ, ev, A, dc, hR, t0, mN, hS, t1, t2, t3, t4 int32
	var t5, bQ, t6, t7, t8, t9, ua, ub, be, ew, hT, ex, mO, mP, uc, ud int32
	var ue, uf, ug, uh, ui, mQ, uj, uk, mR, ey, U, ul, mS, mT, um, mU int32
	var hU, hV, hW, un, mV, uo, up, hX, uq, ur, us, hY, ut, uu, uv, uw int32
	var ux, uy, uz, bR, uA, uB, uC, mW, uD, O, uE, ez, uF, eA, dd, de int32
	var uG, hZ, uH, uI, uJ, uK, uL, bS, uM, uN, uO, uP, uQ, uR, bf, eB int32
	var h0, eC, mX, mY, uS, uT, uU, uV, uW, uX, uY, mZ, uZ, u0, m0, eD int32
	var V, u1, m1, m2, u2, m3, h1, h2, h3, u3, m4, u4, u5, h4, u6, u7 int32
	var u8, h5, u9, va, vb, vc, vd, ve, vf, bT, vg, vh, vi, m5, m6, vj int32
	var h6, vk, bU, bg, m7, vl, m8, bV, vm, vn, vo, eE, vp, m9, vq, vr int32
	var vs, vt, vu, na, vv, vw, df, nb, vx, vy, vz, vA, vB, vC, vD, nc int32
	var vE, nd, eF, h7, vF, ne, nf, vG, vH, eG, vI, ng, vJ, vK, h8, vL int32
	var vM, vN, vO, vP, vQ, nh, vR, vS, vT, ni, vU, h9, vV, eH, dg, vW int32
	var ia, vX, vY, vZ, v0, v1, bW, v2, v3, v4, v5, v6, v7, bh, eI, ib int32
	var eJ, nj, nk, v8, v9, wa, wb, wc, wd, we, nl, wf, wg, nm, eK, W int32
	var wh, nn, no, wi, np, ic, id, ie, wj, nq, wk, wl, ig, wm, wn, wo int32
	var ih, wp, wq, wr, ws, wt, wu, wv, bX, ww, wx, wy, nr, wz, ii, wA int32
	var B, w, dh, ns, wB, wC, nt, wD, bi, eL, wE, nu, wF, ij, wG, nv int32
	var eM, eN, wH, wI, wJ, nw, eO, eP, wK, nx, ny, aN, aD, eQ, wL, nz int32
	var eR, aW, wM, nA, di, wN, nB, eS, ik, wO, wP, wQ, aE, nC, wR, a2 int32
	var dj, bY, wS, eT, il, wT, wU, wV, bZ, eU, nD, eV, eW, im, wW, eX int32
	var nE, nF, nG, bj, in, b0, bk, b1, wX, wY, nH, b2, nI, nJ, wZ, w0 int32
	var io, eY, ip, iq, w1, ir, w2, w3, w4, w5, w6, b3, w7, w8, w9, xa int32
	var xb, xc, bl, eZ, is, e0, nK, nL, xd, xe, xf, xg, xh, xi, xj, nM int32
	var xk, xl, nN, e1, X, xm, nO, nP, xn, nQ, it, iu, iv, xo, nR, xp int32
	var xq, iw, xr, xs, xt, ix, xu, xv, xw, xx, xy, xz, xA, b4, xB, xC int32
	var xD, nS, xE, nT, D, aF, y, aG, aH, aI, xF, nU, nV, G, e2, K int32
	var H, xG, aw, e3, iy, xH, xI, xJ, aO, nW, xK, nX, e4, e5, xL, nY int32
	var xM, b5, xN, dk, a3, bm, xO, dl, xP, iz, xQ, xR, xS, xT, xU, b6 int32
	var xV, xW, xX, xY, xZ, x0, bn, e6, iA, e7, nZ, n0, x1, x2, x3, x4 int32
	var x5, x6, x7, n1, x8, x9, n2, e8, Y, ya, n3, n4, yb, n5, iB, iC int32
	var iD, yc, n6, yd, ye, iE, yf, yg, yh, iF, yi, yj, yk, yl, ym, yn int32
	var yo, b7, yp, yq, yr, n7, ys, iG, yt, e9, fa, yu, n8, yv, n9, dm int32
	var fb, yw, iH, yx, yy, yz, yA, yB, b8, yC, yD, yE, yF, yG, yH, bo int32
	var fc, iI, fd, oa, ob, yI, yJ, yK, yL, yM, yN, yO, oc, yP, yQ, od int32
	var fe, Z, yR, oe, of, yS, og, iJ, iK, iL, yT, oh, yU, yV, iM, yW int32
	var yX, yY, iN, yZ, y0, y1, y2, y3, y4, y5, b9, y6, y7, y8, oi, y9 int32
	var iO, za, Q, L, aa, ff, R, oj, aP, ok, zb, fg, zc, zd, fh, ca int32
	var cb, ze, iP, zf, zg, zh, zi, zj, cc, zk, zl, zm, zn, zo, zp, bp int32
	var fi, iQ, fj, ol, om, zq, zr, zs, zt, zu, zv, zw, on, zx, zy, oo int32
	var fk, ab, zz, op, oq, zA, or, iR, iS, iT, zB, os, zC, zD, iU, zE int32
	var zF, zG, iV, zH, zI, zJ, zK, zL, zM, zN, cd, zO, zP, zQ, ot, zR int32
	var iW, zS, fl, ou, fm, fn, fo, zT, ov, ow, ox, zU, fp, iX, zV, fq int32
	var zW, zX, zY, zZ, z0, iY, z1, z2, z3, a4, oy, oz, z4, z5, z6, z7 int32
	var z8, z9, Aa, oA, Ab, oB, fr, iZ, oC, Ac, oD, oE, i0, fs, Ad, oF int32
	var i1, Ae, oG, Af, Ag, i2, Ah, Ai, Aj, Ak, oH, oI, i3, oJ, Al, Am int32
	var An, Ao, Ap, Aq, Ar, As, At, Au, i4, Av, Aw, Ax, ft, Ay, i5, Az int32
	var fu, dn, do, AA, i6, AB, AC, AD, AE, AF, ce, AG, AH, AI, AJ, AK int32
	var AL, bq, fv, i7, fw, oK, oL, AM, AN, AO, AP, AQ, AR, AS, oM, AT int32
	var AU, oN, fx, ac, AV, oO, oP, AW, oQ, i8, i9, ja, AX, oR, AY, AZ int32
	var jb, A0, A1, A2, jc, A3, A4, A5, A6, A7, A8, A9, cf, Ba, Bb, Bc int32
	var oS, Bd, jd, Be, fy, oT, oU, oV, oW, fz, oX, fA, Bf, je, jf, Bg int32
	var jg, Bh, Bi, jh, fB, dp, fC, dq, fD, fE, Bj, ji, Bk, Bl, Bm, Bn int32
	var Bo, cg, Bp, Bq, Br, Bs, Bt, Bu, br, fF, jj, fG, oY, oZ, Bv, Bw int32
	var Bx, By, Bz, BA, BB, o0, BC, BD, o1, fH, ad, BE, o2, o3, BF, o4 int32
	var jk, jl, jm, BG, o5, BH, BI, jn, BJ, BK, BL, jo, BM, BN, BO, BP int32
	var BQ, BR, BS, ch, BT, BU, BV, o6, BW, jp, BX, a5, ci, fI, o7, bs int32
	var fJ, o8, cj, BY, BZ, o9, a6, ck, fK, B0, pa, fL, pb, pc, pd, pe int32
	var B1, pf, fM, dr, ds, fN, fO, B2, jq, B3, B4, B5, B6, B7, cl, B8 int32
	var B9, Ca, Cb, Cc, Cd, bt, fP, jr, fQ, pg, ph, Ce, Cf, Cg, Ch, Ci int32
	var Cj, Ck, pi, Cl, Cm, pj, fR, ae, Cn, pk, pl, Co, pm, js, jt, ju int32
	var Cp, pn, Cq, Cr, jv, Cs, Ct, Cu, jw, Cv, Cw, Cx, Cy, Cz, CA, CB int32
	var cm, CC, CD, CE, po, CF, jx, CG, dt, du, a7, cn, co, CH, fS, dv int32
	var dw, CI, jy, CJ, CK, CL, CM, CN, cp, CO, CP, CQ, CR, CS, CT, bu int32
	var fT, jz, fU, pp, pq, CU, CV, CW, CX, CY, CZ, C0, pr, C1, C2, ps int32
	var fV, af, C3, pt, pu, C4, pv, jA, jB, jC, C5, pw, C6, C7, jD, C8 int32
	var C9, Da, jE, Db, Dc, Dd, De, Df, Dg, Dh, cq, Di, Dj, Dk, px, Dl int32
	var jF, Dm, dx, jG, jH, py, cr, fW, fX, fY, Dn, Do, fZ, dy, dz, Dp int32
	var jI, Dq, Dr, Ds, Dt, Du, cs, Dv, Dw, Dx, Dy, Dz, DA, bv, f0, jJ int32
	var f1, pz, pA, DB, DC, DD, DE, DF, DG, DH, pB, DI, DJ, pC, f2, ag int32
	var DK, pD, pE, DL, pF, jK, jL, jM, DM, pG, DN, DO, jN, DP, DQ, DR int32
	var jO, DS, DT, DU, DV, DW, DX, DY, ct, DZ, D0, D1, pH, D2, jP, D3 int32
	var dA, jQ, jR, cu, f3, pI, pJ, f4, D4, jS, jT, D5, pK, f5, dB, dC int32
	var f6, f7, D6, jU, D7, D8, D9, Ea, Eb, cv, Ec, Ed, Ee, Ef, Eg, Eh int32
	var bw, f8, jV, f9, pL, pM, Ei, Ej, Ek, El, Em, En, Eo, pN, Ep, Eq int32
	var pO, ga, ah, Er, pP, pQ, Es, pR, jW, jX, jY, Et, pS, Eu, Ev, jZ int32
	var Ew, Ex, Ey, j0, Ez, EA, EB, EC, ED, EE, EF, cw, EG, EH, EI, pT int32
	var EJ, j1, EK, a8, gb, j2, pU, dD, cx, cy, cz, EL, pV, j3, dE, gc int32
	var EM, pW, EN, EO, j4, gd, dF, ge, dG, EP, j5, EQ, ER, ES, ET, EU int32
	var cA, EV, EW, EX, EY, EZ, E0, bx, gf, j6, gg, pX, pY, E1, E2, E3 int32
	var E4, E5, E6, E7, pZ, E8, E9, p0, gh, ai, Fa, p1, p2, Fb, p3, j7 int32
	var j8, j9, Fc, p4, Fd, Fe, ka, Ff, Fg, Fh, kb, Fi, Fj, Fk, Fl, Fm int32
	var Fn, Fo, cB, Fp, Fq, Fr, p5, Fs, kc, Ft, dH, kd, gi, cC, Fu, ke int32
	var Fv, Fw, cD, gj, kf, kg, dI, dJ, dK, dL, Fx, Fy, p6, dM, p7, Fz int32
	var FA, kh, gk, dN, gl, dO, FB, ki, FC, FD, FE, FF, FG, cE, FH, FI int32
	var FJ, FK, FL, FM, by, gm, kj, gn, p8, p9, FN, FO, FP, FQ, FR, FS int32
	var FT, qa, FU, FV, qb, gp, aj, FW, qc, qd, FX, qe, kk, kl, km, FY int32
	var qf, FZ, F0, kn, F1, F2, F3, ko, F4, F5, F6, F7, F8, F9, Ga, cF int32
	var Gb, Gc, Gd, qg, Ge, kp, Gf, ax, dP, cG, kq, P, aX, dQ, aY, Gg int32
	var kr, Gh, Gi, Gj, Gk, Gl, qh, Gm, Gn, cH, qi, Go, Gp, Gq, Gr, Gs int32
	var Gt, Gu, qj, Gv, gq, qk, Gw, gr, ks, Gx, ql, Gy, Gz, qm, dR, GA int32
	var GB, GC, GD, GE, GF, GG, qn, GH, GI, GJ, qo, GK, kt, GL, gs, GM int32
	var GN, GO, gt, dS, dT, GP, ku, GQ, GR, GS, GT, GU, cI, GV, GW, GX int32
	var GY, GZ, G3, bz, gu, kv, gv, qp, qq, G4, G5, G6, G7, G8, G9, Ha int32
	var qr, Hb, Hc, qs, gw, ak, Hd, qt, qu, He, qv, kw, kx, ky, Hf, qw int32
	var Hg, Hh, kz, Hi, Hj, Hk, kA, Hl, Hm, Hn, Ho, Hp, Hq, Hr, cJ, Hs int32
	var Ht, Hu, qx, Hv, kB, Hw, gx, dU, qy, Hx, Hy, Hz, HA, HB, HC, gy int32
	var bA, HD, gz, dV, dW, HE, kC, HF, HG, HH, HI, HJ, cK, HK, HL, HM int32
	var HN, HO, HP, bB, gA, kD, gB, qz, qA, HQ, HR, HS, HT, HU, HV, HW int32
	var qB, HX, HY, qC, gC, al, HZ, qD, qE, H0, qF, kE, kF, kG, H1, qG int32
	var H2, H3, kH, H4, H5, H6, kI, H7, H8, H9, Ia, Ib, Ic, Id, cL, Ie int32
	var If, Ig, qH, Ih, kJ, Ii, kK, kL, kM, Ij, Ik, gD, dX, dY, Il, kN int32
	var Im, In, Io, Ip, Iq, cM, Ir, Is, It, Iu, Iv, Iw, bC, gE, kO, gF int32
	var qI, qJ, Ix, Iy, Iz, IA, IB, IC, ID, qK, IE, IF, qL, gG, am, IG int32
	var qM, qN, IH, qO, kP, kQ, kR, II, qP, IJ, IK, kS, IL, IM, IN, kT int32
	var IO, IP, IQ, IR, IS, IT, IU, cN, IV, IW, IX, qQ, IY, kU, IZ, I int32
	var aQ, a9, qR, aJ, kV, aZ, S, I0, I1, qS, gH, I2, cO, I3, qT, a0 int32
	var gI, dZ, I4, gJ, I5, I6, cP, qU, I7, qV, I8, kW, qW, qX, qY, I9 int32
	var Ja, kX, qZ, q0, Jb, Jc, kY, gK, d0, gL, gM, d1, gN, Jd, kZ, Je int32
	var Jf, Jg, Jh, Ji, cQ, Jj, Jk, Jl, Jm, Jn, Jo, bD, gO, k0, gP, q1 int32
	var q2, Jp, Jq, Jr, Js, Jt, Ju, Jv, q3, Jw, Jx, q4, gQ, an, Jy, q5 int32
	var q6, Jz, q7, k1, k2, k3, JA, q8, JB, JC, k4, JD, JE, JF, k5, JG int32
	var JH, JI, JJ, JK, JL, JM, cR, JN, JO, JP, q9, JQ, k6, JR, ba, ay int32
	var d2, N, az, ao, JS, JT, JU, ra, k7, rb, rc, d3, JV, k8, JW, gR int32
	var d4, d5, JX, k9, JY, JZ, J0, J1, J2, cS, J3, J4, J5, J6, J7, J8 int32
	var bE, gS, la, gT, rd, re, J9, Ka, Kb, Kc, Kd, Ke, Kf, rf, Kg, Kh int32
	var rg, gU, ap, Ki, rh, ri, Kj, rj, lb, lc, ld, Kk, rk, Kl, Km, le int32
	var Kn, Ko, Kp, lf, Kq, Kr, Ks, Kt, Ku, Kv, Kw, cT, Kx, Ky, Kz, rl int32
	var KA, lg, KB, d6, gV, gW, KC, KD, KE, lh, gX, d7, d8, KF, li, KG int32
	var KH, KI, KJ, KK, cU, KL, KM, KN, KO, KP, KQ, bF, gY, lj, gZ, rm int32
	var rn, KR, KS, KT, KU, KV, KW, KX, ro, KY, KZ, rp, g0, aq, K0, rq int32
	var rr, K1, rs, lk, ll, lm, K2, rt, K3, K4, ln, K5, K6, K7, lo, K8 int32
	var K9, La, Lb, Lc, Ld, Le, cV, Lf, Lg, Lh, ru, Li, lp, Lj, x, z int32
	var C, lq, bG, lr, aR, ls, Lk, g1, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls int32
	var g2, Lt, Lu, Lv, Lw, Lx, Ly, Lz, rv, LA, rw, LB, rx, LC, ry, rz int32
	var LD, LE, LF, LG, LH, LI, LJ, LK, LL, rA, LM, LN, LO, LP, LQ, rB int32
	var LR, lt, LS, g3, aS, aT, LT, lu, LU, LV, LW, LX, LY, cW, LZ, L0 int32
	var L2, L6, L9, Ma, bH, g4, lv, g5, rC, rD, Mb, Mc, Md, Me, Mf, Mg int32
	var Mh, rE, Mi, Mj, rF, g6, ar, Mk, rG, rH, Ml, rI, lw, lx, ly, Mm int32
	var rJ, Mn, Mo, lz, Mp, Mq, Mr, lA, Ms, Mt, Mu, Mv, Mw, Mx, My, cX int32
	var Mz, MA, MB, rK, MC, g7, MD, lB, ME, bI, aA, MF, MG, g8, MH, rL int32
	var MI, MJ, MK, ML, MM, rM, MN, MO, d9, rN, MP, MQ, MR, MS, MT, MU int32
	var MV, rO, MW, rP, g9, lC, MX, rQ, rR, MY, MZ, ha, M0, rS, M1, M2 int32
	var lD, M3, M4, M5, M6, M7, M8, rT, M9, Na, Nb, rU, Nc, hb, Nd, ea int32
	var rV, lE, lF, Ne, rW, rX, Nf, Ng, lG, rY, rZ, r0, r1, r2, hc, aK int32
	var bb, aU, Nh, lH, Ni, Nj, Nk, Nl, Nm, cY, Nn, No, Np, Nq, Nr, Ns int32
	var bJ, hd, lI, he, r3, r4, Nt, Nu, Nv, Nw, Nx, Ny, Nz, r5, NA, NB int32
	var r6, hf, as, NC, r7, r8, ND, r9, lJ, lK, lL, NE, sa, NF, NG, lM int32
	var NH, NI, NJ, lN, NK, NL, NM, NN, NO, NP, NQ, cZ, NR, NS, NT, sb int32
	var NU, hg, NV, a1, eb, NW, sc, sd, NX, NY, hh, c0, c1, c2, NZ, N0 int32
	var N1, ec, N2, N3, bc, se, bK, ed, ee, bL, N4, ef, N5, hi, N6, N7 int32
	var c3, sf, N8, sg, N9, lO, sh, si, sj, Oa, Ob, sk, sl, sm, Oc, sn int32
	var so, Od, lP, hj, eg, hk, hl, eh, hm, Oe, lQ, Of, Og, Oh, Oi, Oj int32
	var c4, Ok, Ol, Om, On, Oo, Op, bM, hn, lR, ho, sp, sq, Oq, Or, Os int32
	var Ot, Ou, Ov, Ow, sr, Ox, Oy, ss, hp, at, Oz, st, su, OA, sv, lS int32
	var lT, lU, OB, sw, OC, OD, lV, OE, OF, OG, lW, OH, OI, OJ, OK, OL int32
	var OM, ON, c5, OO, OP, OQ, sx, OR, lX, OS, hq, c6, sy, bN, ei, lY int32
	var ej, OT, OU, hr, OV, sz, OW, OX, OY, OZ, O0, sA, O1, O2, ek, sB int32
	var O3, O4, O5, O6, O7, O8, O9, sC, Pa, sD, hs, lZ, Pb, sE, sF, Pc int32
	var Pd, ht, Pe, sG, Pf, Pg, l3, Ph, Pi, Pj, Pk, Pl, Pm, sH, Pn, Po int32
	var Pp, sI, Pq, l4, Pr, sJ, sK, hu, el, em, hv, Ps, l5, Pt, Pu, Pv int32
	var Pw, Px, c7, Py, Pz, PA, PB, PC, PD, bO, hw, l6, hx, sL, sM, PE int32
	var PF, PG, PH, PI, PJ, PK, sN, PL, PM, sO, hy, au, PN, sP, sQ, PO int32
	var sR, l7, l8, l9, PP, sS, PQ, PR, ma, PS, PT, PU, mb, PV, PW, PX int32
	var PY, PZ, P0, P1, c8, P2, P3, P4, sT, P5, mc, P6, md, c9, sU, hz int32
	var me, en, mf, P7, sV, P8, sW, eo, mg, hA, P9, sX, sY, sZ, s0, Qa int32
	var hB, hC, hD, hE, ep, hF, bd, eq, s1, mh, Qb, Qc, hG, Qd, s2, Qe int32
	var Qf, Qg, Qh, Qi, s3, Qj, Qk, er, s4, Ql, Qm, Qn, Qo, Qp, Qq, Qr int32
	var s5, Qs, s6, hH, mi, Qt, s7, s8, Qu, Qv, hI, Qw, s9, Qx, Qy, mj int32
	var Qz, QA, QB, QC, QD, QE, ta, QF, QG, QH, tb, QI, tc, QJ, QK, td int32
	var te, hJ, hK, QL, QM, hL, QN, mk, QO, QP, QQ, QR, QS, da, QT, QU int32
	var QV, QW, QX, QY, bP, hM, ml, hN, tf, tg, QZ, Q0, Q1, Q2, Q3, Q4 int32
	var Q5, th, Q6, Q7, ti, hO, av, Q8, tj, Q9, tk, mm, mn, tl, Ra, tm int32
	var Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, db, Rn, Ro, Rp int32
	var Rq, d, e, f, g, h, i, j, k, Rr, tn, to, tp, tq, tr, ts int32
	var tt, tu, mo, Rs, mp, Rt, Ru, Rv, n, o, p, q, r, s, t, u int32
	var v, Rw, Rx, Ry, Rz, RA, RB, aL, RC, RD, RE int32
	var RF, RG, RH, RI, RJ, RK, RL int64
	_ = Rb
	aM = 0
	tv = m.G1
	if tv == 2 {
		goto aE
	}
	mq = l0
	mr = l1
	ms = l2
	mt = aM
	mu = aM
	mv = aM
	mw = aM
	mx = aM
	my = aM
	mz = aM
	mA = aM
aF:
	tL = m.G1
	if tL == 2 {
		goto aG
	}
	l = aM
aH:
	tS = m.G1
	if tS == 0 {
		goto aI
	}
	mD = mt
	c = mv
	mE = mz
aJ:
	E = mq
	aV = mr
	F = ms
	mF = mD
	mG = mu
	T = mw
	aC = mx
	J = my
	es = mE
	et = mA
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tT = m.G1
	if tT == 0 {
		goto aL
	}
	hP = mF
	eu = mG
aM:
	tV = m.G1
	if tV == 0 {
		goto aN
	}
	dc = hP
	hR = eu
aO:
	t0 = m.G1
	mN = 0
	if base.B2i32(t0 == mN)|base.B2i32(l == mN) != 0 {
		goto aP
	}
	O = hR
aQ:
	uE = m.G1
	if uE == 0 {
		goto aR
	}
	ez = dc
aS:
	uF = m.G1
	if uF == 0 {
		goto aT
	}
	eA = aV
	dd = F
	de = ez
aU:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(l == 1) != 0 {
		goto aV
	}
	h6 = eA
aW:
	vk = m.G1
	if vk == 0 {
		d = E
		e = h6
		f = dd
		g = de
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	bU = h6
	bg = dd
	m7 = de
aX:
	vl = m.G1
	if vl == 0 {
		goto aY
	}
	bV = m7
aZ:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(l == 2) != 0 {
		goto a0
	}
	eE = bg
a1:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(l == 3) != 0 {
		goto a2
	}
	h9 = eE
a3:
	vV = m.G1
	if vV == 0 {
		goto a4
	}
	eH = bU
	dg = h9
a5:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(l == 4) != 0 {
		goto a6
	}
	ii = eH
a7:
	wA = m.G1
	if wA == 0 {
		d = E
		e = ii
		f = dg
		g = bV
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	B = ii
	w = dg
	dh = bV
	ns = O
a8:
	wB = m.G1
	if wB == 0 {
		goto a9
	}
	bi = ns
	eL = aC
ba:
	wE = m.G1
	if wE == 0 {
		goto bb
	}
	eM = dh
	eN = bi
bc:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(l == 5) != 0 {
		goto bd
	}
	nw = eM
be:
	eO = nw
	eP = eN
j:
	wK = m.G1
	if wK == 0 {
		goto bf
	}
	aN = eO
	aD = eP
	eQ = eL
bg:
	wL = m.G1
	if wL == 0 {
		goto bh
	}
	eR = T
	aW = eQ
bi:
	wM = m.G1
	if wM == 0 {
		goto bj
	}
	di = eR
bk:
	wN = m.G1
	if wN == 0 {
		goto bl
	}
	eS = E
	ik = aW
bm:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(l == 6) != 0 {
		goto bn
	}
bo:
	wQ = m.G1
	if wQ == 0 {
		goto bp
	}
	aE = eS
	nC = ik
bq:
	wR = m.G1
	if wR == 0 {
		goto br
	}
	eV = aE
	eW = di
	im = nC
o:
	wW = m.G1
	if wW == 0 {
		goto bs
	}
	nF = aN
	nG = im
bt:
	bj = eV
	in = nF
	b0 = eW
	bk = nG
	b1 = J
p:
	wX = m.G1
	if wX == 0 {
		goto bu
	}
	eY = in
	ip = aD
	iq = bk
bv:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(l == 7) != 0 {
		goto bw
	}
	nT = ip
bx:
	D = bj
	aF = eY
	y = nT
	aG = b0
	aH = iq
	aI = b1
d:
	xF = m.G1
	if xF == 0 {
		goto by
	}
	G = aF
	e2 = aG
	K = aH
	H = aI
bz:
	xG = m.G1
	if xG == 0 {
		goto bA
	}
	e3 = D
	iy = e2
bB:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(l == 8) != 0 {
		goto bC
	}
bD:
	xJ = m.G1
	if xJ == 0 {
		goto bE
	}
	aO = e3
	nW = iy
bF:
	xK = m.G1
	if xK == 0 {
		goto bG
	}
	b5 = nW
bH:
	xN = m.G1
	if xN == 0 {
		goto bI
	}
	dk = B
	a3 = y
	bm = K
bJ:
	xO = m.G1
	if xO == 0 {
		goto bK
	}
	dl = w
bL:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(l == 9) != 0 {
		goto bM
	}
	iG = dk
bN:
	yt = m.G1
	if yt == 0 {
		d = aO
		e = iG
		f = dl
		g = G
		h = a3
		i = b5
		j = bm
		k = H
		goto a
	}
	e9 = iG
	fa = dl
bO:
	yu = m.G1
	if yu == 0 {
		goto bP
	}
	dm = fa
	fb = G
bQ:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(l == 10) != 0 {
		goto bR
	}
	iO = e9
bS:
	za = m.G1
	if za == 0 {
		d = aO
		e = iO
		f = dm
		g = fb
		h = a3
		i = b5
		j = bm
		k = H
		goto a
	}
	Q = aO
	L = iO
	aa = dm
	ff = fb
	R = a3
	oj = b5
	aP = bm
bT:
	ok = 12288
	zb = m.G1
	if zb != 0 {
		goto bU
	}
	fg = base.B2i32(ff&ok != ok)
bV:
	zc = m.G1
	if zc == 0 {
		goto bW
	}
	fh = ff
	ca = fg
	cb = H
bX:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(l == 11) != 0 {
		goto bY
	}
	iW = fh
bZ:
	zS = m.G1
	if zS == 0 {
		goto b0
	}
	fm = iW
	fn = ca
	fo = cb
b1:
	zT = m.G1
	if zT == 0 {
		goto b2
	}
	fp = fm
	iX = fn
b3:
	zV = m.G1
	if base.B2i32(zV == 0)|base.B2i32(l == 12) != 0 {
		goto b4
	}
	i5 = iX
b5:
	Az = m.G1
	if Az == 0 {
		goto b6
	}
	fu = fp
	dn = i5
	do = fo
b7:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(l == 13) != 0 {
		goto b8
	}
	jd = fu
b9:
	Be = m.G1
	if Be == 0 {
		goto ca
	}
	oU = jd
	oV = R
cb:
	oW = oU
	fz = oV
	oX = dn
	fA = do
cc:
	Bf = m.G1
	if Bf == 0 {
		goto cd
	}
	fB = L
	dp = aa
	fC = oW
	dq = fz
	fD = oX
	fE = aP
ce:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(l == 14) != 0 {
		goto cf
	}
	jp = fB
cg:
	BX = m.G1
	if BX == 0 {
		d = Q
		e = jp
		f = dp
		g = fC
		h = dq
		i = fD
		j = fE
		k = fA
		goto a
	}
	a5 = Q
	ci = jp
	fI = dp
	o7 = fC
	bs = dq
	fJ = fD
	o8 = fE
	cj = fA
ch:
	BY = m.G1
	if BY == 0 {
		goto ci
	}
	a6 = fI
	ck = o7
	fK = o8
cj:
	B0 = m.G1
	if B0 == 0 {
		goto ck
	}
	fM = ci
	dr = a6
	ds = bs
	fN = fJ
	fO = fK
cl:
	B2 = m.G1
	if base.B2i32(B2 == 0)|base.B2i32(l == 15) != 0 {
		goto cm
	}
	jx = fM
cn:
	CG = m.G1
	if CG == 0 {
		d = a5
		e = jx
		f = dr
		g = ck
		h = ds
		i = fN
		j = fO
		k = cj
		goto a
	}
	dt = jx
	du = dr
	a7 = ds
	cn = fN
	co = fO
k:
	CH = m.G1
	if CH == 0 {
		goto co
	}
	fS = dt
	dv = du
	dw = ck
cp:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(l == 16) != 0 {
		goto cq
	}
	jF = fS
cr:
	Dm = m.G1
	if Dm == 0 {
		d = a5
		e = jF
		f = dv
		g = dw
		h = a7
		i = cn
		j = co
		k = cj
		goto a
	}
	dx = a5
	jG = jF
	jH = dv
	py = dw
	cr = a7
	fW = cn
	fX = co
	fY = cj
cs:
	Dn = m.G1
	if Dn == 0 {
		goto ct
	}
	fZ = jG
	dy = jH
	dz = py
cu:
	Dp = m.G1
	if base.B2i32(Dp == 0)|base.B2i32(l == 17) != 0 {
		goto cv
	}
	jP = fZ
cw:
	D3 = m.G1
	if D3 == 0 {
		d = dx
		e = jP
		f = dy
		g = dz
		h = cr
		i = fW
		j = fX
		k = fY
		goto a
	}
	dA = dx
	jQ = jP
	jR = dy
	cu = dz
	f3 = cr
	pI = fW
	pJ = fX
	f4 = fY
cx:
	D4 = m.G1
	if D4 == 0 {
		goto cy
	}
	f5 = jQ
	dB = jR
	dC = f3
	f6 = pI
	f7 = pJ
cz:
	D6 = m.G1
	if base.B2i32(D6 == 0)|base.B2i32(l == 18) != 0 {
		goto cA
	}
	j1 = f5
cB:
	EK = m.G1
	if EK == 0 {
		d = dA
		e = j1
		f = dB
		g = cu
		h = dC
		i = f6
		j = f7
		k = f4
		goto a
	}
	a8 = dA
	gb = j1
	j2 = dB
	pU = cu
	dD = dC
	cx = f6
	cy = f7
	cz = f4
cC:
	EL = m.G1
	if EL == 0 {
		goto cD
	}
	dE = j2
	gc = pU
cE:
	EM = m.G1
	if EM == 0 {
		goto cF
	}
	gd = gb
	dF = dE
	ge = gc
	dG = dD
cG:
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(l == 19) != 0 {
		goto cH
	}
	kc = gd
cI:
	Ft = m.G1
	if Ft == 0 {
		d = a8
		e = kc
		f = dF
		g = ge
		h = dG
		i = cx
		j = cy
		k = cz
		goto a
	}
	dH = kc
	kd = dF
	gi = ge
	cC = dG
cJ:
	Fu = m.G1
	if Fu == 0 {
		goto cK
	}
	cD = a8
	gj = dH
	kf = kd
	kg = gi
	dI = cC
	dJ = cx
	dK = cy
	dL = cz
cL:
	Fx = m.G1
	if Fx == 0 {
		goto cM
	}
	gk = gj
	dN = kf
	gl = kg
	dO = dI
cN:
	FB = m.G1
	if base.B2i32(FB == 0)|base.B2i32(l == 20) != 0 {
		goto cO
	}
	kp = gk
cP:
	Gf = m.G1
	if Gf == 0 {
		d = cD
		e = kp
		f = dN
		g = gl
		h = dO
		i = dJ
		j = dK
		k = dL
		goto a
	}
	ax = cD
	dP = kp
	cG = dN
	kq = gl
	P = dO
	aX = dJ
	dQ = dK
	aY = dL
cQ:
	Gg = m.G1
	if base.B2i32(Gg == 0)|base.B2i32(l == 21) != 0 {
		goto cR
	}
	kt = kq
cS:
	GL = m.G1
	if GL != 0 {
		goto cT
	}
	gs = base.B2i32(kt == 0)
cU:
	GM = m.G1
	if GM == 0 {
		goto cV
	}
	gt = dP
	dS = cG
	dT = gs
cW:
	GP = m.G1
	if base.B2i32(GP == 0)|base.B2i32(l == 22) != 0 {
		goto cX
	}
	kB = gt
cY:
	Hw = m.G1
	if Hw == 0 {
		d = ax
		e = kB
		f = dS
		g = dT
		h = P
		i = aX
		j = dQ
		k = aY
		goto a
	}
	gx = kB
	dU = dS
	qy = dT
cZ:
	Hx = m.G1
	if Hx == 0 {
		goto c0
	}
	gy = qy
	bA = dQ
c1:
	HD = m.G1
	if HD == 0 {
		goto c2
	}
	gz = gx
	dV = dU
	dW = gy
c3:
	HE = m.G1
	if base.B2i32(HE == 0)|base.B2i32(l == 23) != 0 {
		goto c4
	}
	kJ = gz
c5:
	Ii = m.G1
	if Ii == 0 {
		d = ax
		e = kJ
		f = dV
		g = dW
		h = P
		i = aX
		j = bA
		k = aY
		goto a
	}
	kK = kJ
	kL = dV
	kM = dW
c6:
	Ij = m.G1
	if Ij == 0 {
		goto c7
	}
	gD = kK
	dX = kL
	dY = kM
c8:
	Il = m.G1
	if base.B2i32(Il == 0)|base.B2i32(l == 24) != 0 {
		goto c9
	}
	kU = gD
da:
	IZ = m.G1
	if IZ == 0 {
		d = ax
		e = kU
		f = dX
		g = dY
		h = P
		i = aX
		j = bA
		k = aY
		goto a
	}
	I = ax
	aQ = kU
	a9 = dX
	qR = dY
	aJ = P
	kV = aX
	aZ = bA
	S = aY
db:
	I0 = m.G1
	if I0 == 0 {
		goto dc
	}
	gH = qR
dd:
	I2 = m.G1
	if I2 == 0 {
		goto de
	}
	gK = aQ
	d0 = a9
	gL = gH
	gM = aJ
	d1 = kV
	gN = aZ
df:
	Jd = m.G1
	if base.B2i32(Jd == 0)|base.B2i32(l == 25) != 0 {
		goto dg
	}
	k6 = gK
dh:
	JR = m.G1
	if JR == 0 {
		d = I
		e = k6
		f = d0
		g = gL
		h = gM
		i = d1
		j = gN
		k = S
		goto a
	}
	ba = k6
	ay = d0
	d2 = gL
	N = gM
	az = d1
	ao = gN
f:
	JS = m.G1
	if JS == 0 {
		goto di
	}
	d3 = d2
dj:
	JV = m.G1
	if JV == 0 {
		goto dk
	}
	gR = ba
	d4 = ay
	d5 = d3
dl:
	JX = m.G1
	if base.B2i32(JX == 0)|base.B2i32(l == 26) != 0 {
		goto dm
	}
	lg = gR
dn:
	KB = m.G1
	if KB == 0 {
		d = I
		e = lg
		f = d4
		g = d5
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	d6 = lg
	gV = d4
	gW = d5
do:
	KC = m.G1
	if KC == 0 {
		goto dp
	}
	gX = d6
	d7 = gV
	d8 = gW
dq:
	KF = m.G1
	if base.B2i32(KF == 0)|base.B2i32(l == 27) != 0 {
		goto dr
	}
	lp = gX
ds:
	Lj = m.G1
	if Lj == 0 {
		d = I
		e = lp
		f = d7
		g = d8
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	x = I
	z = lp
	C = d7
	lq = d8
	bG = N
	lr = az
	aR = ao
	ls = S
dt:
	Lk = m.G1
	if Lk != 0 {
		goto du
	}
	g1 = int32(uint32(lq)>>12) & 15
dv:
	Ll = m.G1
	if base.B2i32(Ll == 0)|base.B2i32(l == 28) != 0 {
		goto dw
	}
	lt = g1
dx:
	LS = m.G1
	if LS == 0 {
		goto dy
	}
	g3 = lt
	aS = lr
	aT = ls
dz:
	LT = m.G1
	if base.B2i32(LT == 0)|base.B2i32(l == 29) != 0 {
		goto dA
	}
	g7 = g3
dB:
	MD = m.G1
	if MD == 0 {
		goto dC
	}
	bI = g7
	aA = bG
dD:
	MF = m.G1
	if MF == 0 {
		goto dE
	}
	g8 = bI
dF:
	MH = m.G1
	if base.B2i32(MH == 0)|base.B2i32(l == 30) != 0 {
		goto dG
	}
	hb = aR
dH:
	Nd = m.G1
	if Nd == 0 {
		goto dI
	}
	hc = g8
	aK = aS
	bb = hb
	aU = aT
dJ:
	Nh = m.G1
	if base.B2i32(Nh == 0)|base.B2i32(l == 31) != 0 {
		goto dK
	}
	hg = hc
dL:
	NV = m.G1
	if NV == 0 {
		goto dM
	}
	hh = C
	c0 = hg
	c1 = aA
	c2 = bb
dN:
	NZ = m.G1
	if base.B2i32(NZ == 0)|base.B2i32(l == 32) != 0 {
		goto dO
	}
	ec = hh
dP:
	N2 = m.G1
	if N2 == 0 {
		goto dQ
	}
	bc = ec
	se = c0
	bK = c1
	ed = aK
	ee = c2
	bL = aU
dR:
	N4 = m.G1
	if N4 == 0 {
		goto dS
	}
	hj = z
	eg = bc
	hk = se
	hl = bK
	eh = ed
	hm = ee
dT:
	Oe = m.G1
	if base.B2i32(Oe == 0)|base.B2i32(l == 33) != 0 {
		goto dU
	}
	lX = hj
dV:
	OS = m.G1
	if OS == 0 {
		d = x
		e = lX
		f = eg
		g = hk
		h = hl
		i = eh
		j = hm
		k = bL
		goto a
	}
	hq = lX
	c6 = eg
	sy = hk
	bN = hl
	ei = eh
	lY = hm
	ej = bL
dW:
	OT = m.G1
	if OT == 0 {
		goto dX
	}
	hr = sy
dY:
	OV = m.G1
	if base.B2i32(OV == 0)|base.B2i32(l == 34) != 0 {
		goto dZ
	}
	l4 = hr
d0:
	Pr = m.G1
	if Pr == 0 {
		goto d1
	}
	hu = hq
	el = c6
	em = l4
	hv = lY
d2:
	Ps = m.G1
	if base.B2i32(Ps == 0)|base.B2i32(l == 35) != 0 {
		goto d3
	}
	mc = hu
d4:
	P6 = m.G1
	if P6 == 0 {
		d = x
		e = mc
		f = el
		g = em
		h = bN
		i = ei
		j = hv
		k = ej
		goto a
	}
	md = mc
	c9 = el
	sU = em
	hz = bN
	me = ei
	en = hv
	mf = ej
d5:
	P7 = m.G1
	if P7 == 0 {
		goto d6
	}
	ep = md
	hF = c9
	bd = sU
	eq = hz
	s1 = me
	mh = mf
d7:
	Qb = m.G1
	if Qb == 0 {
		goto d8
	}
	hG = s1
d9:
	Qd = m.G1
	if base.B2i32(Qd == 0)|base.B2i32(l == 36) != 0 {
		goto ea
	}
	tc = mh
eb:
	QJ = m.G1
	if QJ != 0 {
		goto ec
	}
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	if QK&32 != 0 {
		goto ed
	}
	td = 16957783
ee:
	te = td
ef:
	hJ = tc
	hK = te
eg:
	QL = m.G1
	if QL == 0 {
		goto eh
	}
	hL = hF
ei:
	QN = m.G1
	if base.B2i32(QN == 0)|base.B2i32(l == 37) != 0 {
		goto ej
	}
ek:
	d = x
	e = ep
	f = hL
	g = bd
	h = eq
	i = hK
	j = en
	k = hJ
a:
	Rr = m.G1
	if Rr == 0 {
		goto el
	}
	to = d
	tp = e
	tq = f
	tr = g
	ts = h
	tt = i
	tu = j
	mo = k
em:
	Rs = m.G1
	if Rs == 0 {
		goto en
	}
	mp = to
eo:
	Rt = m.G1
	if base.B2i32(Rt == 0)|base.B2i32(l == 38) != 0 {
		goto ep
	}
eq:
	Rv = m.G1
	if Rv == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 44
	tz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(aB)))
	tB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	tD = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	tE = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	tF = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	tG = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	tH = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	tI = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	tJ = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	tK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mq = tA
	mr = tK
	ms = tB
	mt = tC
	mu = tD
	mv = tE
	mw = tF
	mx = tG
	my = tH
	mz = tI
	mA = tJ
	goto aF
b:
	Rw = m.G2
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)))
	*(*int32)(unsafe.Add(a, uint32(Rx))) = v
	Ry = m.G2
	Rz = m.G2
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)))
	*(*int32)(unsafe.Add(a, uint32(Ry))) = RA + 4
	RB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(RB)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = n
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(aL)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(aL)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(aL)+40)) = et
	RC = m.G2
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	*(*int32)(unsafe.Add(a, uint32(RC))) = RE + 44
	m.StepsLeft = b
	return 0
aG:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	l = tR
	goto aH
aI:
	mB = m.G0
	mC = mB - 528
	m.G0 = mC
	mD = mB
	c = mC
	mE = 0
	goto aJ
aL:
	tU = base.I32_rem_u_s(F, int32(20))
	hP = tU
	eu = base.B2i32(F == 0)
	goto aM
aN:
	if eu == 0 {
		goto es
	}
	mI = eu
et:
	if F == 0 {
		goto q
	}
	if F&3 != 0 {
		goto q
	}
	tW = *(*int32)(unsafe.Add(a, uint32(F)))
	mJ = tW & 31
eu:
	switch mJ {
	case 0:
		ev = 16893420
		goto g
	case 1:
		goto ev
	case 2:
		goto ew
	case 3:
		goto ex
	case 4:
		goto ey
	case 5:
		goto ez
	case 6:
		goto eA
	case 7:
		goto eB
	case 8:
		goto eC
	case 9:
		goto eD
	case 10:
		goto eE
	case 11:
		goto eF
	case 12:
		goto eG
	case 13:
		goto eH
	case 14:
		goto eI
	case 15:
		goto eJ
	default:
	case 17:
		goto eK
	case 18:
		goto eL
	case 19:
		goto eM
	case 20:
		goto eN
	case 21:
		goto eO
	case 22:
		goto eP
	case 26:
		goto eQ
	case 28:
		goto eR
	case 29:
		goto eS
	case 30:
		goto eT
	}
	A = 16820851
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	dc = c + 32
	hR = mI
	goto aO
es:
	mH = base.B2i32(F&3 == 0)
	if F&3 == 0 {
		B = aV
		w = F
		dh = hP
		ns = mH
		goto a8
	}
	mI = mH
	goto et
g:
	A = ev
	goto c
eU:
	tZ = *(*int32)(unsafe.Add(a, uint32(hQ<<2)+uint32(_consts[78])))
	ev = tZ
	goto g
q:
	hQ = base.I32_rotl(F, int32(31))
	if base.B2i32(uint32(hQ) <= 5)&(int32(base.Ui32(int32(43))>>(uint(hQ)%32))&1) != 0 {
		goto eU
	}
	mJ = F&1 | 20
	goto eu
eG:
	mK = 16900460
	if F == 0 {
		ev = mK
		goto g
	}
	tX = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if 2 < uint32(tX-1) {
		ev = mK
		goto g
	}
	tY = *(*int32)(unsafe.Add(a, uint32(F+8)))
	mL = *(*int32)(unsafe.Add(a, uint32(tY)))
	if mL != 0 {
		goto eV
	}
	mM = 16900460
eW:
	A = mM
	goto c
eS:
	A = 16894120
	goto c
eT:
	A = 16899186
	goto c
eR:
	A = 16883824
	goto c
eQ:
	A = 16887199
	goto c
eP:
	A = 16892307
	goto c
eO:
	A = 16889049
	goto c
eN:
	A = 16889231
	goto c
eM:
	A = 16893123
	goto c
eL:
	A = 16892828
	goto c
eK:
	A = 16889595
	goto c
eJ:
	A = 16890203
	goto c
eI:
	A = 16880445
	goto c
eH:
	A = 16890950
	goto c
eF:
	A = 16893828
	goto c
eE:
	A = 16889058
	goto c
eD:
	A = 16883068
	goto c
eC:
	A = 16890902
	goto c
eB:
	A = 16880241
	goto c
eA:
	A = 16886913
	goto c
ez:
	A = 16891606
	goto c
ey:
	A = 16883146
	goto c
ex:
	A = 16893751
	goto c
ew:
	A = 16883768
	goto c
ev:
	A = 16883130
	goto c
eV:
	mM = mL
	goto eW
aP:
	hS = 0
	t1 = m.G1
	if t1 == 2 {
		goto eX
	}
	be = E
	ew = aV
	hT = 16807276
	ex = dc
	mO = hS
	mP = hS
eY:
	uc = m.G1
	if uc == 2 {
		goto eZ
	}
	mQ = hS
e0:
	uj = m.G1
	if uj == 0 {
		goto e1
	}
	ey = mO
	U = mP
e2:
	ul = m.G1
	if ul == 0 {
		goto e3
	}
	hV = ew
	hW = ey
e4:
	un = m.G1
	mV = 0
	if base.B2i32(un == mV)|base.B2i32(mQ == mV) != 0 {
		goto e5
	}
	hX = hW
e6:
	uq = m.G1
	if uq == 0 {
		goto e7
	}
e8:
	hY = hX
r:
	ut = m.G1
	if ut == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	uD = m.G1
	if uD == 1 {
		n = E
		o = aV
		p = F
		q = dc
		r = hR
		s = T
		t = aC
		u = J
		v = 0
		goto b
	}
	O = mW
	goto aQ
eX:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 24
	t5 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	t7 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ua = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	ub = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	be = t6
	ew = t7
	hT = t8
	ex = t9
	mO = ub
	mP = ua
	goto eY
fa:
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = 0
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 4
	uz = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = be
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = hT
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = hW
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 24
	mW = 0
	goto s
eZ:
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf - 4
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	mQ = ui
	goto e0
e1:
	uk = m.G0
	mR = uk - 32
	m.G0 = mR
	ey = base.B2i32(be == 0)
	U = mR
	goto e2
e3:
	if ey == 0 {
		goto fb
	}
	mT = ey
fc:
	*(*int32)(unsafe.Add(a, uint32(U))) = ex
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = be
	um = 520
	*(*uint16)(unsafe.Add(a, uint32(U)+12)) = uint16(um)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 3215
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = mU
	if be != 0 {
		goto fd
	}
	hU = mU
fe:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = hU
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = hU
	hV = U + 4
	hW = mT
	goto e4
fb:
	mS = -1
	if ew <= 0 {
		hY = mS
		goto r
	}
	mT = mS
	goto fc
fd:
	hU = ew - 1
	goto fe
e5:
	m.StepsLeft = b - 1
	uo = Fn5164(m, hV, hT, ex)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		goto fa
	}
	hX = uo
	goto e6
e7:
	if be == 0 {
		hY = hX
		goto r
	}
	ur = *(*int32)(unsafe.Add(a, uint32(U)+4))
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(ur))) = uint8(us)
	goto e8
e9:
	m.G0 = U + 32
	mW = hY
	goto s
aR:
	if uint32(aV) <= uint32(O) {
		d = E
		e = aV
		f = F
		g = dc
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	ez = base.B2i32(F&1 == 0)
	goto aS
aT:
	if ez != 0 {
		bU = aV
		bg = F
		m7 = ez
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F >> 1
	eA = aV - O
	dd = E + O
	de = c + 16
	goto aU
aV:
	hZ = 0
	uH = m.G1
	if uH == 2 {
		goto ff
	}
	bf = dd
	eB = eA
	h0 = 16865486
	eC = de
	mX = hZ
	mY = hZ
fg:
	uS = m.G1
	if uS == 2 {
		goto fh
	}
	mZ = hZ
fi:
	uZ = m.G1
	if uZ == 0 {
		goto fj
	}
	eD = mX
	V = mY
fk:
	u1 = m.G1
	if u1 == 0 {
		goto fl
	}
	h2 = eB
	h3 = eD
fm:
	u3 = m.G1
	m4 = 0
	if base.B2i32(u3 == m4)|base.B2i32(mZ == m4) != 0 {
		goto fn
	}
	h4 = h3
fo:
	u6 = m.G1
	if u6 == 0 {
		goto fp
	}
fq:
	h5 = h4
t:
	u9 = m.G1
	if u9 == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m6 = 1
	vj = m.G1
	if vj == m6 {
		n = E
		o = eA
		p = dd
		q = de
		r = O
		s = T
		t = aC
		u = J
		v = m6
		goto b
	}
	h6 = m5
	goto aW
ff:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 24
	uL = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(uL)))
	uM = *(*int32)(unsafe.Add(a, uint32(bS)))
	uN = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	uQ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	uR = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	bf = uM
	eB = uN
	h0 = uO
	eC = uP
	mX = uR
	mY = uQ
	goto fg
fs:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = 0
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bf
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = h3
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 24
	m5 = 0
	goto u
fh:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	mZ = uY
	goto fi
fj:
	u0 = m.G0
	m0 = u0 - 32
	m.G0 = m0
	eD = base.B2i32(bf == 0)
	V = m0
	goto fk
fl:
	if eD == 0 {
		goto ft
	}
	m2 = eD
fu:
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bf
	u2 = 520
	*(*uint16)(unsafe.Add(a, uint32(V)+12)) = uint16(u2)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 3215
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = m3
	if bf != 0 {
		goto fv
	}
	h1 = m3
fw:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = h1
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h1
	h2 = V + 4
	h3 = m2
	goto fm
ft:
	m1 = -1
	if eB <= 0 {
		h5 = m1
		goto t
	}
	m2 = m1
	goto fu
fv:
	h1 = eB - 1
	goto fw
fn:
	m.StepsLeft = b - 1
	u4 = Fn5164(m, h2, h0, eC)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		goto fs
	}
	h4 = u4
	goto fo
fp:
	if bf == 0 {
		h5 = h4
		goto t
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u8 = 0
	*(*uint8)(unsafe.Add(a, uint32(u7))) = uint8(u8)
	goto fq
fr:
	m.G0 = V + 32
	m5 = h5
	goto u
aY:
	m8 = base.B2i32(bg&254 != 14)
	if bg&254 != 14 {
		d = E
		e = bU
		f = bg
		g = m8
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	bV = m8
	goto aZ
a0:
	m.StepsLeft = b - 1
	vn = Fn5575(m, bg)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		n = E
		o = bU
		p = bg
		q = bV
		r = O
		s = T
		t = aC
		u = J
		v = 2
		goto b
	}
	eE = vn
	goto a1
a2:
	m9 = 0
	vq = m.G1
	if vq == 2 {
		goto fx
	}
	df = eE
	nb = m9
fy:
	vx = m.G1
	if vx == 2 {
		goto fz
	}
	nc = m9
fA:
	vE = m.G1
	if vE == 0 {
		goto fB
	}
	eF = df
	h7 = nb
fC:
	vF = m.G1
	ne = 0
	if base.B2i32(vF == ne)|base.B2i32(nc == ne) != 0 {
		goto fD
	}
	eG = eF
fE:
	vI = m.G1
	if vI == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	vU = m.G1
	if vU == 1 {
		n = E
		o = bU
		p = eE
		q = bV
		r = O
		s = T
		t = aC
		u = J
		v = 3
		goto b
	}
	h9 = ni
	goto a3
fx:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 8
	vu = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(na)))
	vw = *(*int32)(unsafe.Add(a, uint32(na)+4))
	df = vv
	nb = vw
	goto fy
fG:
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = nf
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP + 4
	vQ = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = eF
	*(*int32)(unsafe.Add(a, uint32(nh)+4)) = h7
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT + 8
	ni = 0
	goto v
fz:
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA - 4
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	nc = vD
	goto fA
fB:
	if 170 < uint32(df) {
		goto fH
	}
	nd = df
fI:
	eF = nd
	h7 = 0
	goto fC
fH:
	nd = int32(uint32(df) >> 4)
	goto fI
fD:
	nf = 0
	m.StepsLeft = b - 1
	vG = Fn5573(m, eF, nf)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		goto fG
	}
	eG = vG
	goto fE
fF:
	if eG == 0 {
		h8 = h7
		goto w
	}
	ng = eG + 12
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if vJ&32 == 0 {
		h8 = ng
		goto w
	}
	vK = *(*int32)(unsafe.Add(a, uint32(ng)))
	h8 = vK
w:
	ni = h8
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(c))) = h9
	eH = bU - O
	dg = E + O
	goto a5
a6:
	ia = 0
	vX = m.G1
	if vX == 2 {
		goto fJ
	}
	bh = dg
	eI = eH
	ib = 16807275
	eJ = c
	nj = ia
	nk = ia
fK:
	v8 = m.G1
	if v8 == 2 {
		goto fL
	}
	nl = ia
fM:
	wf = m.G1
	if wf == 0 {
		goto fN
	}
	eK = nj
	W = nk
fO:
	wh = m.G1
	if wh == 0 {
		goto fP
	}
	id = eI
	ie = eK
fQ:
	wj = m.G1
	nq = 0
	if base.B2i32(wj == nq)|base.B2i32(nl == nq) != 0 {
		goto fR
	}
	ig = ie
fS:
	wm = m.G1
	if wm == 0 {
		goto fT
	}
fU:
	ih = ig
x:
	wp = m.G1
	if wp == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wz = m.G1
	if wz == 1 {
		n = E
		o = eH
		p = dg
		q = bV
		r = O
		s = T
		t = aC
		u = J
		v = 4
		goto b
	}
	ii = nr
	goto a7
fJ:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 24
	v1 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	v4 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	v5 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	v6 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	v7 = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	bh = v2
	eI = v3
	ib = v4
	eJ = v5
	nj = v7
	nk = v6
	goto fK
fW:
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = 0
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 4
	wv = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bh
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = ib
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = ie
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + 24
	nr = 0
	goto y
fL:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 4
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	nl = we
	goto fM
fN:
	wg = m.G0
	nm = wg - 32
	m.G0 = nm
	eK = base.B2i32(bh == 0)
	W = nm
	goto fO
fP:
	if eK == 0 {
		goto fX
	}
	no = eK
fY:
	*(*int32)(unsafe.Add(a, uint32(W))) = eJ
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bh
	wi = 520
	*(*uint16)(unsafe.Add(a, uint32(W)+12)) = uint16(wi)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 3215
	np = 0
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = np
	if bh != 0 {
		goto fZ
	}
	ic = np
f0:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ic
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ic
	id = W + 4
	ie = no
	goto fQ
fX:
	nn = -1
	if eI <= 0 {
		ih = nn
		goto x
	}
	no = nn
	goto fY
fZ:
	ic = eI - 1
	goto f0
fR:
	m.StepsLeft = b - 1
	wk = Fn5164(m, id, ib, eJ)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		goto fW
	}
	ig = wk
	goto fS
fT:
	if bh == 0 {
		ih = ig
		goto x
	}
	wn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wo = 0
	*(*uint8)(unsafe.Add(a, uint32(wn))) = uint8(wo)
	goto fU
fV:
	m.G0 = W + 32
	nr = ih
	goto y
a9:
	wC = *(*int32)(unsafe.Add(a, _consts[19]))
	nt = *(*int32)(unsafe.Add(a, uint32(wC+552)))
	wD = *(*int32)(unsafe.Add(a, uint32(nt+444)))
	bi = nt
	eL = base.B2i32(uint32(w) < uint32(wD))
	goto ba
bb:
	if eL != 0 {
		eO = dh
		eP = bi
		goto j
	}
	if dh != 0 {
		eO = dh
		eP = bi
		goto j
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bi+448)))
	wF = base.B2i32(uint32(nu) < uint32(w))
	if uint32(nu) < uint32(w) {
		eO = wF
		eP = bi
		goto j
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi+432)))
	if ij != 0 {
		goto f1
	}
	nv = 0
f2:
	eM = ij + 8
	eN = nv
	goto bc
f1:
	wG = *(*int32)(unsafe.Add(a, uint32(ij)))
	nv = wG
	goto f2
bd:
	m.StepsLeft = b - 1
	wI = Fn7274(m, w, eM, eN, 4, 1822)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		n = E
		o = B
		p = w
		q = eM
		r = eN
		s = T
		t = eL
		u = J
		v = 5
		goto b
	}
	nw = wI
	goto be
bf:
	nx = *(*int32)(unsafe.Add(a, uint32(w)))
	ny = 0
	aN = nx
	aD = ny
	eQ = base.B2i32(nx == ny)
	goto bg
bh:
	if eQ != 0 {
		D = E
		aF = aN
		y = aD
		aG = T
		aH = eQ
		aI = J
		goto d
	}
	nz = aN & 31
	eR = base.B2i32(30 < uint32(nz))
	aW = nz
	goto bi
bj:
	if eR != 0 {
		eV = E
		eW = eR
		im = aW
		goto o
	}
	nA = int32(1) << (uint(aW) % 32) & 1946157057
	if nA != 0 {
		D = E
		aF = aN
		y = aD
		aG = nA
		aH = aW
		aI = J
		goto d
	}
	di = base.B2i32(aW == 2)
	goto bk
bl:
	if di != 0 {
		aE = E
		nC = aW
		goto bq
	}
	nB = base.B2i32(aW != 27)
	if aW != 27 {
		eV = E
		eW = di
		im = nB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 27
	eS = c + 512
	ik = nB
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2330(m, 16780402, eS)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		n = eS
		o = B
		p = w
		q = aN
		r = aD
		s = di
		t = ik
		u = J
		v = 6
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	a2 = w + 4
	dj = *(*int32)(unsafe.Add(a, uint32(a2)))
	bY = base.B2i32(dj == 0)
	if dj == 0 {
		D = aE
		aF = aN
		y = aD
		aG = a2
		aH = dj
		aI = bY
		goto d
	}
	wS = base.B2i32(aN&8192 == 0)
	if aN&8192 == 0 {
		bj = aE
		in = wS
		b0 = a2
		bk = dj
		b1 = bY
		goto p
	}
	eT = 0
	il = *(*int32)(unsafe.Add(a, uint32(w - -64)))
	if il == eT {
		bZ = eT
		goto l
	}
	if il&3 != 0 {
		bZ = eT
		goto l
	}
	wT = *(*int32)(unsafe.Add(a, uint32(il)))
	if wT&31 != 2 {
		bZ = eT
		goto l
	}
	wU = *(*int32)(unsafe.Add(a, uint32(w+4)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU - -64)))
	bZ = base.B2i32(wV != w)
l:
	if bZ != 0 {
		D = aE
		aF = bZ
		y = aD
		aG = a2
		aH = dj
		aI = bY
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eU != 0 {
		bj = aE
		in = bZ
		b0 = a2
		bk = eU
		b1 = bY
		goto p
	}
	nD = base.B2i32(uint32(B) < 21)
	if uint32(B) < 21 {
		D = aE
		aF = nD
		y = aD
		aG = a2
		aH = eU
		aI = bY
		goto d
	}
	RF = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(aE)+13)) = RF
	RG = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = RG
	RH = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(aE))) = RH
	D = aE
	aF = nD
	y = 0
	aG = a2
	aH = eU
	aI = bY
	goto d
bs:
	eX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	nE = base.B2i32(eX == 0)
	if eX == 0 {
		D = eV
		aF = nE
		y = aD
		aG = eW
		aH = eX
		aI = J
		goto d
	}
	nF = nE
	nG = eX
	goto bt
bu:
	wY = base.B2i32(bk&-3 == 0)
	if bk&-3 == 0 {
		D = bj
		aF = wY
		y = aD
		aG = b0
		aH = bk
		aI = b1
		goto d
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bk+76)))
	if nH != 0 {
		goto f3
	}
	b2 = 2
f4:
	nI = base.B2i32(b2 == 2)
	if b2 == 2 {
		D = bj
		aF = b2
		y = aD
		aG = b0
		aH = nI
		aI = b1
		goto d
	}
	nJ = b2 + 12
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	if wZ&32 != 0 {
		goto f5
	}
	io = nJ
f6:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = io
	eY = c + 496
	ip = io
	iq = nI
	goto bv
f3:
	b2 = nH
	goto f4
f5:
	w0 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	io = w0
	goto f6
bw:
	ir = 0
	w2 = m.G1
	if w2 == 2 {
		goto f7
	}
	bl = bj
	eZ = B
	is = 16918829
	e0 = eY
	nK = ir
	nL = ir
f8:
	xd = m.G1
	if xd == 2 {
		goto f9
	}
	nM = ir
ga:
	xk = m.G1
	if xk == 0 {
		goto gb
	}
	e1 = nK
	X = nL
gc:
	xm = m.G1
	if xm == 0 {
		goto gd
	}
	iu = eZ
	iv = e1
ge:
	xo = m.G1
	nR = 0
	if base.B2i32(xo == nR)|base.B2i32(nM == nR) != 0 {
		goto gf
	}
	iw = iv
gg:
	xr = m.G1
	if xr == 0 {
		goto gh
	}
gi:
	ix = iw
z:
	xu = m.G1
	if xu == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	xE = m.G1
	if xE == 1 {
		n = bj
		o = B
		p = w
		q = eY
		r = ip
		s = b0
		t = iq
		u = b1
		v = 7
		goto b
	}
	nT = nS
	goto bx
f7:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 24
	w6 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	w8 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	xb = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	xc = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	bl = w7
	eZ = w8
	is = w9
	e0 = xa
	nK = xc
	nL = xb
	goto f8
gk:
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = 0
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + 4
	xA = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = bl
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = e0
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = iv
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + 24
	nS = 0
	goto A
f9:
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg - 4
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	nM = xj
	goto ga
gb:
	xl = m.G0
	nN = xl - 32
	m.G0 = nN
	e1 = base.B2i32(bl == 0)
	X = nN
	goto gc
gd:
	if e1 == 0 {
		goto gl
	}
	nP = e1
gm:
	*(*int32)(unsafe.Add(a, uint32(X))) = e0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bl
	xn = 520
	*(*uint16)(unsafe.Add(a, uint32(X)+12)) = uint16(xn)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 3215
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = nQ
	if bl != 0 {
		goto gn
	}
	it = nQ
gp:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = it
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = it
	iu = X + 4
	iv = nP
	goto ge
gl:
	nO = -1
	if eZ <= 0 {
		ix = nO
		goto z
	}
	nP = nO
	goto gm
gn:
	it = eZ - 1
	goto gp
gf:
	m.StepsLeft = b - 1
	xp = Fn5164(m, iu, is, e0)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto gk
	}
	iw = xp
	goto gg
gh:
	if bl == 0 {
		ix = iw
		goto z
	}
	xs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	xt = 0
	*(*uint8)(unsafe.Add(a, uint32(xs))) = uint8(xt)
	goto gi
gj:
	m.G0 = X + 32
	nS = ix
	goto A
by:
	if uint32(B) <= uint32(y) {
		d = D
		e = B
		f = w
		g = aF
		h = y
		i = aG
		j = aH
		k = aI
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(w)))
	nV = nU & 31
	G = nU
	e2 = nV
	K = w + 12
	H = base.B2i32(nV == 7)
	goto bz
bA:
	if H != 0 {
		aO = D
		nW = e2
		goto bF
	}
	aw = e2 - 1
	switch aw {
	case 0:
		ax = D
		dP = B
		cG = w
		kq = G
		P = y
		aX = aw
		dQ = K
		aY = H
		goto cQ
	case 1, 2:
		a8 = D
		gb = B
		j2 = w
		pU = G
		dD = y
		cx = aw
		cy = K
		cz = H
		goto cC
	default:
		d = D
		e = B
		f = w
		g = G
		h = y
		i = aw
		j = K
		k = H
		goto a
	case 4:
		Q = D
		L = B
		aa = w
		ff = G
		R = y
		oj = aw
		aP = K
		goto bT
	case 7:
		dA = D
		jQ = B
		jR = w
		cu = G
		f3 = y
		pI = aw
		pJ = K
		f4 = H
		goto cx
	case 11:
		I = D
		aQ = B
		a9 = w
		qR = G
		aJ = y
		kV = aw
		aZ = K
		S = H
		goto db
	case 19:
		a5 = D
		ci = B
		fI = w
		o7 = G
		bs = y
		fJ = aw
		o8 = K
		cj = H
		goto ch
	case 25:
		x = D
		z = B
		C = w
		lq = G
		bG = y
		lr = aw
		aR = K
		ls = H
		goto dt
	case 26:
	case 27:
		cD = D
		gj = B
		kf = w
		kg = G
		dI = y
		dJ = aw
		dK = K
		dL = H
		goto cL
	case 29:
		dx = D
		jG = B
		jH = w
		py = G
		cr = y
		fW = aw
		fX = K
		fY = H
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 27
	e3 = c + 48
	iy = aw
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2330(m, 16780464, e3)
	a = m.M
	b = m.StepsLeft
	xI = m.G1
	if xI == 1 {
		n = e3
		o = B
		p = w
		q = G
		r = y
		s = iy
		t = K
		u = H
		v = 8
		goto b
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	nX = 0
	e4 = base.B2i32(G&4096 == nX)
	if e4 != nX {
		b5 = e4
		goto bH
	}
	if uint32(B) <= uint32(y+10) {
		d = aO
		e = B
		f = w
		g = G
		h = y
		i = e4
		j = K
		k = H
		goto a
	}
	e5 = aO + y
	xL = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(e5)+7)) = xL
	RI = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(e5))) = RI
	if es != 0 {
		goto gq
	}
	nY = aO
gr:
	xM = *(*int32)(unsafe.Add(a, uint32(K)))
	E = e5
	aV = B - y
	F = xM
	mF = e5
	mG = y
	T = e4
	aC = K
	J = H
	es = 1
	et = nY
	goto aK
gq:
	nY = et
	goto gr
bI:
	dk = B - y
	a3 = aO + y
	bm = base.B2i32(G&8192 == 0)
	goto bJ
bK:
	if bm != 0 {
		e9 = dk
		fa = w
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 16940039
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16898386
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = int32(uint32(G)>>15) & 127
	dl = c + 96
	goto bL
bM:
	iz = 0
	xQ = m.G1
	if xQ == 2 {
		goto gs
	}
	bn = a3
	e6 = dk
	iA = 16923880
	e7 = dl
	nZ = iz
	n0 = iz
gt:
	x1 = m.G1
	if x1 == 2 {
		goto gu
	}
	n1 = iz
gv:
	x8 = m.G1
	if x8 == 0 {
		goto gw
	}
	e8 = nZ
	Y = n0
gx:
	ya = m.G1
	if ya == 0 {
		goto gy
	}
	iC = e6
	iD = e8
gz:
	yc = m.G1
	n6 = 0
	if base.B2i32(yc == n6)|base.B2i32(n1 == n6) != 0 {
		goto gA
	}
	iE = iD
gB:
	yf = m.G1
	if yf == 0 {
		goto gC
	}
gD:
	iF = iE
B:
	yi = m.G1
	if yi == 0 {
		goto gE
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ys = m.G1
	if ys == 1 {
		n = aO
		o = dk
		p = dl
		q = G
		r = a3
		s = b5
		t = bm
		u = H
		v = 9
		goto b
	}
	iG = n7
	goto bN
gs:
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT - 24
	xU = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(xU)))
	xV = *(*int32)(unsafe.Add(a, uint32(b6)))
	xW = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	xZ = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	x0 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	bn = xV
	e6 = xW
	iA = xX
	e7 = xY
	nZ = x0
	n0 = xZ
	goto gt
gF:
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = 0
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 4
	yo = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = bn
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = e7
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = iD
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 24
	n7 = 0
	goto C
gu:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	n1 = x7
	goto gv
gw:
	x9 = m.G0
	n2 = x9 - 32
	m.G0 = n2
	e8 = base.B2i32(bn == 0)
	Y = n2
	goto gx
gy:
	if e8 == 0 {
		goto gG
	}
	n4 = e8
gH:
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bn
	yb = 520
	*(*uint16)(unsafe.Add(a, uint32(Y)+12)) = uint16(yb)
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 3215
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = n5
	if bn != 0 {
		goto gI
	}
	iB = n5
gJ:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = iB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = iB
	iC = Y + 4
	iD = n4
	goto gz
gG:
	n3 = -1
	if e6 <= 0 {
		iF = n3
		goto B
	}
	n4 = n3
	goto gH
gI:
	iB = e6 - 1
	goto gJ
gA:
	m.StepsLeft = b - 1
	yd = Fn5164(m, iC, iA, e7)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		goto gF
	}
	iE = yd
	goto gB
gC:
	if bn == 0 {
		iF = iE
		goto B
	}
	yg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	yh = 0
	*(*uint8)(unsafe.Add(a, uint32(yg))) = uint8(yh)
	goto gD
gE:
	m.G0 = Y + 32
	n7 = iF
	goto C
bP:
	RJ = *(*int64)(unsafe.Add(a, uint32(fa+8)))
	n8 = c + 80
	yv = *(*int32)(unsafe.Add(a, uint32(fa+16)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = yv
	n9 = 16940039
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n9
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = RJ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n9
	dm = c - -64
	fb = n8
	goto bQ
bR:
	iH = 0
	yx = m.G1
	if yx == 2 {
		goto gK
	}
	bo = a3
	fc = e9
	iI = 16819033
	fd = dm
	oa = iH
	ob = iH
gL:
	yI = m.G1
	if yI == 2 {
		goto gM
	}
	oc = iH
gN:
	yP = m.G1
	if yP == 0 {
		goto gO
	}
	fe = oa
	Z = ob
gP:
	yR = m.G1
	if yR == 0 {
		goto gQ
	}
	iK = fc
	iL = fe
gR:
	yT = m.G1
	oh = 0
	if base.B2i32(yT == oh)|base.B2i32(oc == oh) != 0 {
		goto gS
	}
	iM = iL
gT:
	yW = m.G1
	if yW == 0 {
		goto gU
	}
gV:
	iN = iM
D:
	yZ = m.G1
	if yZ == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	y9 = m.G1
	if y9 == 1 {
		n = aO
		o = e9
		p = dm
		q = fb
		r = a3
		s = b5
		t = bm
		u = H
		v = 10
		goto b
	}
	iO = oi
	goto bS
gK:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 24
	yB = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(yB)))
	yC = *(*int32)(unsafe.Add(a, uint32(b8)))
	yD = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	yE = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	yF = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	yG = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	yH = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	bo = yC
	fc = yD
	iI = yE
	fd = yF
	oa = yH
	ob = yG
	goto gL
gX:
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = 0
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 + 4
	y5 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = bo
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = iL
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 + 24
	oi = 0
	goto E
gM:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 4
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	oc = yO
	goto gN
gO:
	yQ = m.G0
	od = yQ - 32
	m.G0 = od
	fe = base.B2i32(bo == 0)
	Z = od
	goto gP
gQ:
	if fe == 0 {
		goto gY
	}
	of = fe
gZ:
	*(*int32)(unsafe.Add(a, uint32(Z))) = fd
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bo
	yS = 520
	*(*uint16)(unsafe.Add(a, uint32(Z)+12)) = uint16(yS)
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = 3215
	og = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = og
	if bo != 0 {
		goto g0
	}
	iJ = og
g1:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = iJ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = iJ
	iK = Z + 4
	iL = of
	goto gR
gY:
	oe = -1
	if fc <= 0 {
		iN = oe
		goto D
	}
	of = oe
	goto gZ
g0:
	iJ = fc - 1
	goto g1
gS:
	m.StepsLeft = b - 1
	yU = Fn5164(m, iK, iI, fd)
	a = m.M
	b = m.StepsLeft
	yV = m.G1
	if yV == 1 {
		goto gX
	}
	iM = yU
	goto gT
gU:
	if bo == 0 {
		iN = iM
		goto D
	}
	yX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	yY = 0
	*(*uint8)(unsafe.Add(a, uint32(yX))) = uint8(yY)
	goto gV
gW:
	m.G0 = Z + 32
	oi = iN
	goto E
bU:
	fg = oj
	goto bV
bW:
	if fg != 0 {
		fm = ff
		fn = fg
		fo = H
		goto b1
	}
	zd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = zd
	fh = Q + R
	ca = L - R
	cb = c + 128
	goto bX
bY:
	iP = 0
	zf = m.G1
	if zf == 2 {
		goto g2
	}
	bp = fh
	fi = ca
	iQ = 16865353
	fj = cb
	ol = iP
	om = iP
g3:
	zq = m.G1
	if zq == 2 {
		goto g4
	}
	on = iP
g5:
	zx = m.G1
	if zx == 0 {
		goto g6
	}
	fk = ol
	ab = om
g7:
	zz = m.G1
	if zz == 0 {
		goto g8
	}
	iS = fi
	iT = fk
g9:
	zB = m.G1
	os = 0
	if base.B2i32(zB == os)|base.B2i32(on == os) != 0 {
		goto ha
	}
	iU = iT
hb:
	zE = m.G1
	if zE == 0 {
		goto hc
	}
hd:
	iV = iU
F:
	zH = m.G1
	if zH == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	zR = m.G1
	if zR == 1 {
		n = Q
		o = L
		p = aa
		q = fh
		r = R
		s = ca
		t = aP
		u = cb
		v = 11
		goto b
	}
	iW = ot
	goto bZ
g2:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 24
	zj = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(zj)))
	zk = *(*int32)(unsafe.Add(a, uint32(cc)))
	zl = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	zm = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	zn = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	zo = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	zp = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	bp = zk
	fi = zl
	iQ = zm
	fj = zn
	ol = zp
	om = zo
	goto g3
hf:
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = 0
	zK = m.G2
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zM + 4
	zN = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = bp
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = iS
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = iT
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ + 24
	ot = 0
	goto G
g4:
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt - 4
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	on = zw
	goto g5
g6:
	zy = m.G0
	oo = zy - 32
	m.G0 = oo
	fk = base.B2i32(bp == 0)
	ab = oo
	goto g7
g8:
	if fk == 0 {
		goto hg
	}
	oq = fk
hh:
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bp
	zA = 520
	*(*uint16)(unsafe.Add(a, uint32(ab)+12)) = uint16(zA)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 3215
	or = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = or
	if bp != 0 {
		goto hi
	}
	iR = or
hj:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = iR
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = iR
	iS = ab + 4
	iT = oq
	goto g9
hg:
	op = -1
	if fi <= 0 {
		iV = op
		goto F
	}
	oq = op
	goto hh
hi:
	iR = fi - 1
	goto hj
ha:
	m.StepsLeft = b - 1
	zC = Fn5164(m, iS, iQ, fj)
	a = m.M
	b = m.StepsLeft
	zD = m.G1
	if zD == 1 {
		goto hf
	}
	iU = zC
	goto hb
hc:
	if bp == 0 {
		iV = iU
		goto F
	}
	zF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	zG = 0
	*(*uint8)(unsafe.Add(a, uint32(zF))) = uint8(zG)
	goto hd
he:
	m.G0 = ab + 32
	ot = iV
	goto G
b0:
	fl = iW + R
	ou = base.B2i32(uint32(fl) < uint32(L))
	if uint32(fl) < uint32(L) {
		oW = ou
		fz = fl
		oX = ca
		fA = cb
		goto cc
	}
	d = Q
	e = L
	f = aa
	g = ou
	h = fl
	i = ca
	j = aP
	k = cb
	goto a
b2:
	if fm&8192 == 0 {
		goto hk
	}
	ox = fn
hl:
	zU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	fp = zU
	iX = ox
	goto b3
hk:
	if uint32(L) <= uint32(R+8) {
		d = Q
		e = L
		f = aa
		g = fm
		h = R
		i = fn
		j = aP
		k = fo
		goto a
	}
	ov = Q + R
	ow = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(ov)+8)) = uint8(ow)
	RK = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(ov))) = RK
	ox = ow
	goto hl
b4:
	fq = 0
	zW = m.G1
	if zW == 2 {
		goto hm
	}
	a4 = aa
	oy = fq
	oz = fq
hn:
	z4 = m.G1
	if z4 == 2 {
		goto ho
	}
	oA = fq
hp:
	Ab = m.G1
	if Ab == 0 {
		goto hq
	}
	fr = oy
	iZ = oz
	oC = fq
hr:
	Ac = m.G1
	if Ac == 0 {
		goto hs
	}
	i0 = fr
	fs = iZ
ht:
	Ad = m.G1
	if fs != 0 {
		goto hu
	}
	oF = 1
hv:
	i1 = 0
	Ae = m.G1
	if base.B2i32(Ae == i1)|base.B2i32(oA == i1) != 0 {
		goto hw
	}
	oG = i1
hx:
	if oG != 0 {
		goto hy
	}
	i2 = i0
hz:
	Ah = m.G1
	if Ah == 0 {
		goto hA
	}
	oH = i2
	oI = fs
hB:
	i3 = oH
	oJ = oI
hC:
	Al = m.G1
	if Al == 0 {
		goto hD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Ay = m.G1
	if Ay == 1 {
		n = Q
		o = L
		p = aa
		q = fp
		r = R
		s = iX
		t = aP
		u = fo
		v = 12
		goto b
	}
	i5 = ft
	goto b5
hm:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 12
	z0 = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(z0)))
	z1 = *(*int32)(unsafe.Add(a, uint32(iY)))
	z2 = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	a4 = z1
	oy = z2
	oz = z3
	goto hn
hE:
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = 0
	Ar = m.G2
	As = m.G2
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = At + 4
	Au = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = a4
	*(*int32)(unsafe.Add(a, uint32(i4)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(i4)+8)) = fs
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 12
	ft = 0
	goto h
ho:
	z5 = m.G2
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = z7 - 4
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	oA = Aa
	goto hp
hq:
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	fr = oB
	iZ = -13
	oC = base.B2i32(uint32(oB&532676608) < 12582912)
	goto hr
hs:
	if oC != 0 {
		i3 = fr
		oJ = iZ
		goto hC
	}
	oD = 127
	oE = int32(uint32(fr)>>22) & oD
	i0 = oE
	fs = base.B2i32(oE != oD)
	goto ht
hu:
	oF = Ad
	goto hv
hw:
	oG = oF
	goto hx
hy:
	m.StepsLeft = b - 1
	Af = Fn1944(m, a4)
	a = m.M
	b = m.StepsLeft
	Ag = m.G1
	if Ag == 1 {
		goto hE
	}
	i2 = Af
	goto hz
hA:
	m.StepsLeft = b - 1
	Ai = Fn1951(m, i2)
	a = m.M
	b = m.StepsLeft
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai+12)))
	Ak = *(*int32)(unsafe.Add(a, uint32(a4)))
	oH = Ak
	oI = -12 - Aj
	goto hB
hD:
	if i3&8192 == 0 {
		goto hF
	}
	if i3&1073745920 != 0 {
		goto hG
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	ft = Ao
	goto h
hF:
	m.StepsLeft = b - 1
	Am = Fn2658(m, a4)
	a = m.M
	b = m.StepsLeft
	ft = Am + oJ
	goto h
hG:
	An = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	ft = An
	goto h
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = i5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fp
	fu = Q + R
	dn = L - R
	do = c + 144
	goto b7
b8:
	i6 = 0
	AB = m.G1
	if AB == 2 {
		goto hH
	}
	bq = fu
	fv = dn
	i7 = 16862567
	fw = do
	oK = i6
	oL = i6
hI:
	AM = m.G1
	if AM == 2 {
		goto hJ
	}
	oM = i6
hK:
	AT = m.G1
	if AT == 0 {
		goto hL
	}
	fx = oK
	ac = oL
hM:
	AV = m.G1
	if AV == 0 {
		goto hN
	}
	i9 = fv
	ja = fx
hO:
	AX = m.G1
	oR = 0
	if base.B2i32(AX == oR)|base.B2i32(oM == oR) != 0 {
		goto hP
	}
	jb = ja
hQ:
	A0 = m.G1
	if A0 == 0 {
		goto hR
	}
hS:
	jc = jb
H:
	A3 = m.G1
	if A3 == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Bd = m.G1
	if Bd == 1 {
		n = Q
		o = L
		p = aa
		q = fu
		r = R
		s = dn
		t = aP
		u = do
		v = 13
		goto b
	}
	jd = oS
	goto b9
hH:
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE - 24
	AF = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(AF)))
	AG = *(*int32)(unsafe.Add(a, uint32(ce)))
	AH = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	AI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	AJ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	AK = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	AL = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	bq = AG
	fv = AH
	i7 = AI
	fw = AJ
	oK = AL
	oL = AK
	goto hI
hU:
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A5))) = 0
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + 4
	A9 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = bq
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = i7
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(cf)+20)) = ja
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + 24
	oS = 0
	goto I
hJ:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 4
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	oM = AS
	goto hK
hL:
	AU = m.G0
	oN = AU - 32
	m.G0 = oN
	fx = base.B2i32(bq == 0)
	ac = oN
	goto hM
hN:
	if fx == 0 {
		goto hV
	}
	oP = fx
hW:
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bq
	AW = 520
	*(*uint16)(unsafe.Add(a, uint32(ac)+12)) = uint16(AW)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 3215
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = oQ
	if bq != 0 {
		goto hX
	}
	i8 = oQ
hY:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = i8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i8
	i9 = ac + 4
	ja = oP
	goto hO
hV:
	oO = -1
	if fv <= 0 {
		jc = oO
		goto H
	}
	oP = oO
	goto hW
hX:
	i8 = fv - 1
	goto hY
hP:
	m.StepsLeft = b - 1
	AY = Fn5164(m, i9, i7, fw)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		goto hU
	}
	jb = AY
	goto hQ
hR:
	if bq == 0 {
		jc = jb
		goto H
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	A2 = 0
	*(*uint8)(unsafe.Add(a, uint32(A1))) = uint8(A2)
	goto hS
hT:
	m.G0 = ac + 32
	oS = jc
	goto I
ca:
	fy = jd + R
	oT = base.B2i32(uint32(L) <= uint32(fy))
	if uint32(L) <= uint32(fy) {
		d = Q
		e = L
		f = aa
		g = oT
		h = fy
		i = dn
		j = aP
		k = do
		goto a
	}
	oU = oT
	oV = fy
	goto cb
cd:
	je = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	jf = 0
	Bg = base.B2i32(jf < je)
	if jf < je {
		goto hZ
	}
	jg = jf
h0:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if Bh&32 != 0 {
		goto h1
	}
	jh = aP
h2:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = jh
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jg
	fB = L - fz
	dp = c + 112
	fC = jg
	dq = Q + fz
	fD = Bg
	fE = jh
	goto ce
hZ:
	jg = je
	goto h0
h1:
	Bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	jh = Bi
	goto h2
cf:
	ji = 0
	Bk = m.G1
	if Bk == 2 {
		goto h3
	}
	br = dq
	fF = fB
	jj = 16931108
	fG = dp
	oY = ji
	oZ = ji
h4:
	Bv = m.G1
	if Bv == 2 {
		goto h5
	}
	o0 = ji
h6:
	BC = m.G1
	if BC == 0 {
		goto h7
	}
	fH = oY
	ad = oZ
h8:
	BE = m.G1
	if BE == 0 {
		goto h9
	}
	jl = fF
	jm = fH
ia:
	BG = m.G1
	o5 = 0
	if base.B2i32(BG == o5)|base.B2i32(o0 == o5) != 0 {
		goto ib
	}
	jn = jm
ic:
	BJ = m.G1
	if BJ == 0 {
		goto id
	}
ie:
	jo = jn
J:
	BM = m.G1
	if BM == 0 {
		goto ig
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	BW = m.G1
	if BW == 1 {
		n = Q
		o = fB
		p = dp
		q = fC
		r = dq
		s = fD
		t = fE
		u = fA
		v = 14
		goto b
	}
	jp = o6
	goto cg
h3:
	Bl = m.G2
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bn - 24
	Bo = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(cg)))
	Bq = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	Br = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	Bs = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Bt = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	Bu = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	br = Bp
	fF = Bq
	jj = Br
	fG = Bs
	oY = Bu
	oZ = Bt
	goto h4
ih:
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = 0
	BP = m.G2
	BQ = m.G2
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	*(*int32)(unsafe.Add(a, uint32(BP))) = BR + 4
	BS = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(BS)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = br
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = jj
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(ch)+20)) = jm
	BT = m.G2
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BV + 24
	o6 = 0
	goto K
h5:
	Bw = m.G2
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = By - 4
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	o0 = BB
	goto h6
h7:
	BD = m.G0
	o1 = BD - 32
	m.G0 = o1
	fH = base.B2i32(br == 0)
	ad = o1
	goto h8
h9:
	if fH == 0 {
		goto ii
	}
	o3 = fH
ij:
	*(*int32)(unsafe.Add(a, uint32(ad))) = fG
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = br
	BF = 520
	*(*uint16)(unsafe.Add(a, uint32(ad)+12)) = uint16(BF)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = 3215
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = o4
	if br != 0 {
		goto ik
	}
	jk = o4
il:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = jk
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = jk
	jl = ad + 4
	jm = o3
	goto ia
ii:
	o2 = -1
	if fF <= 0 {
		jo = o2
		goto J
	}
	o3 = o2
	goto ij
ik:
	jk = fF - 1
	goto il
ib:
	m.StepsLeft = b - 1
	BH = Fn5164(m, jl, jj, fG)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		goto ih
	}
	jn = BH
	goto ic
id:
	if br == 0 {
		jo = jn
		goto J
	}
	BK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	BL = 0
	*(*uint8)(unsafe.Add(a, uint32(BK))) = uint8(BL)
	goto ie
ig:
	m.G0 = ad + 32
	o6 = jo
	goto K
ci:
	BZ = *(*int32)(unsafe.Add(a, uint32(fI+16)))
	o9 = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	a6 = o9
	ck = BZ
	fK = base.B2i32(o9 == 0)
	goto cj
ck:
	if fK != 0 {
		dt = ci
		du = a6
		a7 = bs
		cn = fJ
		co = fK
		goto k
	}
	pa = a6 & 3
	if pa != 0 {
		dt = ci
		du = a6
		a7 = bs
		cn = fJ
		co = pa
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a6)))
	pb = base.B2i32(fL&31 != 5)
	if fL&31 != 5 {
		dt = ci
		du = a6
		a7 = bs
		cn = pb
		co = fL
		goto k
	}
	pc = a6 + 12
	pd = 0
	pe = base.B2i32(fL&8192 == pd)
	if pe == pd {
		goto im
	}
	pf = pc
in:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = pf
	fM = ci - bs
	dr = c + 176
	ds = a5 + bs
	fN = pb
	fO = pe
	goto cl
im:
	B1 = *(*int32)(unsafe.Add(a, uint32(pc)))
	pf = B1
	goto in
cm:
	jq = 0
	B3 = m.G1
	if B3 == 2 {
		goto io
	}
	bt = ds
	fP = fM
	jr = 16873062
	fQ = dr
	pg = jq
	ph = jq
ip:
	Ce = m.G1
	if Ce == 2 {
		goto iq
	}
	pi = jq
ir:
	Cl = m.G1
	if Cl == 0 {
		goto is
	}
	fR = pg
	ae = ph
it:
	Cn = m.G1
	if Cn == 0 {
		goto iu
	}
	jt = fP
	ju = fR
iv:
	Cp = m.G1
	pn = 0
	if base.B2i32(Cp == pn)|base.B2i32(pi == pn) != 0 {
		goto iw
	}
	jv = ju
ix:
	Cs = m.G1
	if Cs == 0 {
		goto iy
	}
iz:
	jw = jv
L:
	Cv = m.G1
	if Cv == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	CF = m.G1
	if CF == 1 {
		n = a5
		o = fM
		p = dr
		q = ck
		r = ds
		s = fN
		t = fO
		u = cj
		v = 15
		goto b
	}
	jx = po
	goto cn
io:
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 - 24
	B7 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(B7)))
	B8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	B9 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Ca = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Cb = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Cc = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	Cd = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	bt = B8
	fP = B9
	jr = Ca
	fQ = Cb
	pg = Cd
	ph = Cc
	goto ip
iB:
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = 0
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA + 4
	CB = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = bt
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = jt
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = jr
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = fQ
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(cm)+20)) = ju
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE + 24
	po = 0
	goto M
iq:
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch - 4
	Ci = m.G2
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	pi = Ck
	goto ir
is:
	Cm = m.G0
	pj = Cm - 32
	m.G0 = pj
	fR = base.B2i32(bt == 0)
	ae = pj
	goto it
iu:
	if fR == 0 {
		goto iC
	}
	pl = fR
iD:
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bt
	Co = 520
	*(*uint16)(unsafe.Add(a, uint32(ae)+12)) = uint16(Co)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 3215
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = pm
	if bt != 0 {
		goto iE
	}
	js = pm
iF:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = js
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = js
	jt = ae + 4
	ju = pl
	goto iv
iC:
	pk = -1
	if fP <= 0 {
		jw = pk
		goto L
	}
	pl = pk
	goto iD
iE:
	js = fP - 1
	goto iF
iw:
	m.StepsLeft = b - 1
	Cq = Fn5164(m, jt, jr, fQ)
	a = m.M
	b = m.StepsLeft
	Cr = m.G1
	if Cr == 1 {
		goto iB
	}
	jv = Cq
	goto ix
iy:
	if bt == 0 {
		jw = jv
		goto L
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint32(Ct))) = uint8(Cu)
	goto iz
iA:
	m.G0 = ae + 32
	po = jw
	goto M
co:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = du
	fS = dt - a7
	dv = a5 + a7
	dw = c + 160
	goto cp
cq:
	jy = 0
	CJ = m.G1
	if CJ == 2 {
		goto iG
	}
	bu = dv
	fT = fS
	jz = 16873072
	fU = dw
	pp = jy
	pq = jy
iH:
	CU = m.G1
	if CU == 2 {
		goto iI
	}
	pr = jy
iJ:
	C1 = m.G1
	if C1 == 0 {
		goto iK
	}
	fV = pp
	af = pq
iL:
	C3 = m.G1
	if C3 == 0 {
		goto iM
	}
	jB = fT
	jC = fV
iN:
	C5 = m.G1
	pw = 0
	if base.B2i32(C5 == pw)|base.B2i32(pr == pw) != 0 {
		goto iO
	}
	jD = jC
iP:
	C8 = m.G1
	if C8 == 0 {
		goto iQ
	}
iR:
	jE = jD
N:
	Db = m.G1
	if Db == 0 {
		goto iS
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Dl = m.G1
	if Dl == 1 {
		n = a5
		o = fS
		p = dv
		q = dw
		r = a7
		s = cn
		t = co
		u = cj
		v = 16
		goto b
	}
	jF = px
	goto cr
iG:
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM - 24
	CN = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(CN)))
	CO = *(*int32)(unsafe.Add(a, uint32(cp)))
	CP = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	CR = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	CS = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	CT = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	bu = CO
	fT = CP
	jz = CQ
	fU = CR
	pp = CT
	pq = CS
	goto iH
iT:
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Dd))) = 0
	De = m.G2
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	*(*int32)(unsafe.Add(a, uint32(De))) = Dg + 4
	Dh = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(Dh)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = bu
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = jz
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = jC
	Di = m.G2
	Dj = m.G2
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	*(*int32)(unsafe.Add(a, uint32(Di))) = Dk + 24
	px = 0
	goto O
iI:
	CV = m.G2
	CW = m.G2
	CX = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(CV))) = CX - 4
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	pr = C0
	goto iJ
iK:
	C2 = m.G0
	ps = C2 - 32
	m.G0 = ps
	fV = base.B2i32(bu == 0)
	af = ps
	goto iL
iM:
	if fV == 0 {
		goto iU
	}
	pu = fV
iV:
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bu
	C4 = 520
	*(*uint16)(unsafe.Add(a, uint32(af)+12)) = uint16(C4)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 3215
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = pv
	if bu != 0 {
		goto iW
	}
	jA = pv
iX:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = jA
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = jA
	jB = af + 4
	jC = pu
	goto iN
iU:
	pt = -1
	if fT <= 0 {
		jE = pt
		goto N
	}
	pu = pt
	goto iV
iW:
	jA = fT - 1
	goto iX
iO:
	m.StepsLeft = b - 1
	C6 = Fn5164(m, jB, jz, fU)
	a = m.M
	b = m.StepsLeft
	C7 = m.G1
	if C7 == 1 {
		goto iT
	}
	jD = C6
	goto iP
iQ:
	if bu == 0 {
		jE = jD
		goto N
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Da = 0
	*(*uint8)(unsafe.Add(a, uint32(C9))) = uint8(Da)
	goto iR
iS:
	m.G0 = af + 32
	px = jE
	goto O
ct:
	Do = *(*int32)(unsafe.Add(a, uint32(jH+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Do
	fZ = jG - cr
	dy = dx + cr
	dz = c + 192
	goto cu
cv:
	jI = 0
	Dq = m.G1
	if Dq == 2 {
		goto iY
	}
	bv = dy
	f0 = fZ
	jJ = 16819272
	f1 = dz
	pz = jI
	pA = jI
iZ:
	DB = m.G1
	if DB == 2 {
		goto i0
	}
	pB = jI
i1:
	DI = m.G1
	if DI == 0 {
		goto i2
	}
	f2 = pz
	ag = pA
i3:
	DK = m.G1
	if DK == 0 {
		goto i4
	}
	jL = f0
	jM = f2
i5:
	DM = m.G1
	pG = 0
	if base.B2i32(DM == pG)|base.B2i32(pB == pG) != 0 {
		goto i6
	}
	jN = jM
i7:
	DP = m.G1
	if DP == 0 {
		goto i8
	}
i9:
	jO = jN
P:
	DS = m.G1
	if DS == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	D2 = m.G1
	if D2 == 1 {
		n = dx
		o = fZ
		p = dy
		q = dz
		r = cr
		s = fW
		t = fX
		u = fY
		v = 17
		goto b
	}
	jP = pH
	goto cw
iY:
	Dr = m.G2
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = Dt - 24
	Du = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dv = *(*int32)(unsafe.Add(a, uint32(cs)))
	Dw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Dx = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	Dy = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Dz = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	DA = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	bv = Dv
	f0 = Dw
	jJ = Dx
	f1 = Dy
	pz = DA
	pA = Dz
	goto iZ
jb:
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DU))) = 0
	DV = m.G2
	DW = m.G2
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = DX + 4
	DY = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = bv
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = jL
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = jJ
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(ct)+20)) = jM
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 24
	pH = 0
	goto Q
i0:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 4
	DF = m.G2
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	pB = DH
	goto i1
i2:
	DJ = m.G0
	pC = DJ - 32
	m.G0 = pC
	f2 = base.B2i32(bv == 0)
	ag = pC
	goto i3
i4:
	if f2 == 0 {
		goto jc
	}
	pE = f2
jd:
	*(*int32)(unsafe.Add(a, uint32(ag))) = f1
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bv
	DL = 520
	*(*uint16)(unsafe.Add(a, uint32(ag)+12)) = uint16(DL)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 3215
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = pF
	if bv != 0 {
		goto je
	}
	jK = pF
jf:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = jK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = jK
	jL = ag + 4
	jM = pE
	goto i5
jc:
	pD = -1
	if f0 <= 0 {
		jO = pD
		goto P
	}
	pE = pD
	goto jd
je:
	jK = f0 - 1
	goto jf
i6:
	m.StepsLeft = b - 1
	DN = Fn5164(m, jL, jJ, f1)
	a = m.M
	b = m.StepsLeft
	DO = m.G1
	if DO == 1 {
		goto jb
	}
	jN = DN
	goto i7
i8:
	if bv == 0 {
		jO = jN
		goto P
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	DR = 0
	*(*uint8)(unsafe.Add(a, uint32(DQ))) = uint8(DR)
	goto i9
ja:
	m.G0 = ag + 32
	pH = jO
	goto Q
cy:
	jS = cu & 32768
	if jS != 0 {
		goto jg
	}
	jT = 65
jh:
	if jS != 0 {
		goto ji
	}
	pK = int32(uint32(cu)>>16) & 15
jj:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = pK
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = jT
	f5 = jQ - f3
	dB = c + 208
	dC = dA + f3
	f6 = jT
	f7 = jS
	goto cz
jg:
	jT = 83
	goto jh
ji:
	D5 = *(*int32)(unsafe.Add(a, uint32(jR+24)))
	pK = D5
	goto jj
cA:
	jU = 0
	D7 = m.G1
	if D7 == 2 {
		goto jk
	}
	bw = dC
	f8 = f5
	jV = 16862480
	f9 = dB
	pL = jU
	pM = jU
jl:
	Ei = m.G1
	if Ei == 2 {
		goto jm
	}
	pN = jU
jn:
	Ep = m.G1
	if Ep == 0 {
		goto jo
	}
	ga = pL
	ah = pM
jp:
	Er = m.G1
	if Er == 0 {
		goto jq
	}
	jX = f8
	jY = ga
jr:
	Et = m.G1
	pS = 0
	if base.B2i32(Et == pS)|base.B2i32(pN == pS) != 0 {
		goto js
	}
	jZ = jY
jt:
	Ew = m.G1
	if Ew == 0 {
		goto ju
	}
jv:
	j0 = jZ
R:
	Ez = m.G1
	if Ez == 0 {
		goto jw
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	EJ = m.G1
	if EJ == 1 {
		n = dA
		o = f5
		p = dB
		q = cu
		r = dC
		s = f6
		t = f7
		u = f4
		v = 18
		goto b
	}
	j1 = pT
	goto cB
jk:
	D8 = m.G2
	D9 = m.G2
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	*(*int32)(unsafe.Add(a, uint32(D8))) = Ea - 24
	Eb = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(Eb)))
	Ec = *(*int32)(unsafe.Add(a, uint32(cv)))
	Ed = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	Ee = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	Ef = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Eg = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	Eh = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	bw = Ec
	f8 = Ed
	jV = Ee
	f9 = Ef
	pL = Eh
	pM = Eg
	goto jl
jx:
	EA = m.G2
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	*(*int32)(unsafe.Add(a, uint32(EB))) = 0
	EC = m.G2
	ED = m.G2
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	*(*int32)(unsafe.Add(a, uint32(EC))) = EE + 4
	EF = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bw
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = jX
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = jV
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = f9
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = jY
	EG = m.G2
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(EG))) = EI + 24
	pT = 0
	goto S
jm:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 4
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	pN = Eo
	goto jn
jo:
	Eq = m.G0
	pO = Eq - 32
	m.G0 = pO
	ga = base.B2i32(bw == 0)
	ah = pO
	goto jp
jq:
	if ga == 0 {
		goto jy
	}
	pQ = ga
jz:
	*(*int32)(unsafe.Add(a, uint32(ah))) = f9
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bw
	Es = 520
	*(*uint16)(unsafe.Add(a, uint32(ah)+12)) = uint16(Es)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 3215
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = pR
	if bw != 0 {
		goto jA
	}
	jW = pR
jB:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = jW
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = jW
	jX = ah + 4
	jY = pQ
	goto jr
jy:
	pP = -1
	if f8 <= 0 {
		j0 = pP
		goto R
	}
	pQ = pP
	goto jz
jA:
	jW = f8 - 1
	goto jB
js:
	m.StepsLeft = b - 1
	Eu = Fn5164(m, jX, jV, f9)
	a = m.M
	b = m.StepsLeft
	Ev = m.G1
	if Ev == 1 {
		goto jx
	}
	jZ = Eu
	goto jt
ju:
	if bw == 0 {
		j0 = jZ
		goto R
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Ey = 0
	*(*uint8)(unsafe.Add(a, uint32(Ex))) = uint8(Ey)
	goto jv
jw:
	m.G0 = ah + 32
	pT = j0
	goto S
cD:
	pV = *(*int32)(unsafe.Add(a, uint32(j2+76)))
	if pV != 0 {
		goto jC
	}
	j3 = 2
jD:
	dE = j3
	gc = base.B2i32(j3 == 2)
	goto cE
jC:
	j3 = pV
	goto jD
cF:
	if gc != 0 {
		dH = gb
		kd = dE
		gi = gc
		cC = dD
		goto cJ
	}
	pW = dE + 12
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+1)))
	if EN&32 != 0 {
		goto jE
	}
	j4 = pW
jF:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = j4
	gd = gb - dD
	dF = c + 224
	ge = j4
	dG = a8 + dD
	goto cG
jE:
	EO = *(*int32)(unsafe.Add(a, uint32(pW)))
	j4 = EO
	goto jF
cH:
	j5 = 0
	EQ = m.G1
	if EQ == 2 {
		goto jG
	}
	bx = dG
	gf = gd
	j6 = 16807276
	gg = dF
	pX = j5
	pY = j5
jH:
	E1 = m.G1
	if E1 == 2 {
		goto jI
	}
	pZ = j5
jJ:
	E8 = m.G1
	if E8 == 0 {
		goto jK
	}
	gh = pX
	ai = pY
jL:
	Fa = m.G1
	if Fa == 0 {
		goto jM
	}
	j8 = gf
	j9 = gh
jN:
	Fc = m.G1
	p4 = 0
	if base.B2i32(Fc == p4)|base.B2i32(pZ == p4) != 0 {
		goto jO
	}
	ka = j9
jP:
	Ff = m.G1
	if Ff == 0 {
		goto jQ
	}
jR:
	kb = ka
T:
	Fi = m.G1
	if Fi == 0 {
		goto jS
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fs = m.G1
	if Fs == 1 {
		n = a8
		o = gd
		p = dF
		q = ge
		r = dG
		s = cx
		t = cy
		u = cz
		v = 19
		goto b
	}
	kc = p5
	goto cI
jG:
	ER = m.G2
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ET - 24
	EU = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(EU)))
	EV = *(*int32)(unsafe.Add(a, uint32(cA)))
	EW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	EX = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	EY = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	EZ = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	E0 = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	bx = EV
	gf = EW
	j6 = EX
	gg = EY
	pX = E0
	pY = EZ
	goto jH
jT:
	Fj = m.G2
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	*(*int32)(unsafe.Add(a, uint32(Fk))) = 0
	Fl = m.G2
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn + 4
	Fo = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = bx
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = j6
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = gg
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(cB)+20)) = j9
	Fp = m.G2
	Fq = m.G2
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)))
	*(*int32)(unsafe.Add(a, uint32(Fp))) = Fr + 24
	p5 = 0
	goto U
jI:
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 - 4
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	pZ = E7
	goto jJ
jK:
	E9 = m.G0
	p0 = E9 - 32
	m.G0 = p0
	gh = base.B2i32(bx == 0)
	ai = p0
	goto jL
jM:
	if gh == 0 {
		goto jU
	}
	p2 = gh
jV:
	*(*int32)(unsafe.Add(a, uint32(ai))) = gg
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bx
	Fb = 520
	*(*uint16)(unsafe.Add(a, uint32(ai)+12)) = uint16(Fb)
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = 3215
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = p3
	if bx != 0 {
		goto jW
	}
	j7 = p3
jX:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = j7
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = j7
	j8 = ai + 4
	j9 = p2
	goto jN
jU:
	p1 = -1
	if gf <= 0 {
		kb = p1
		goto T
	}
	p2 = p1
	goto jV
jW:
	j7 = gf - 1
	goto jX
jO:
	m.StepsLeft = b - 1
	Fd = Fn5164(m, j8, j6, gg)
	a = m.M
	b = m.StepsLeft
	Fe = m.G1
	if Fe == 1 {
		goto jT
	}
	ka = Fd
	goto jP
jQ:
	if bx == 0 {
		kb = ka
		goto T
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fh = 0
	*(*uint8)(unsafe.Add(a, uint32(Fg))) = uint8(Fh)
	goto jR
jS:
	m.G0 = ai + 32
	p5 = kb
	goto U
cK:
	if uint32(dH) <= uint32(cC+6) {
		d = a8
		e = dH
		f = kd
		g = gi
		h = cC
		i = cx
		j = cy
		k = cz
		goto a
	}
	ke = a8 + cC
	Fv = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(ke)+3)) = Fv
	Fw = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(ke))) = Fw
	d = a8
	e = dH
	f = ke
	g = gi
	h = cC
	i = cx
	j = cy
	k = cz
	goto a
cM:
	Fy = *(*int32)(unsafe.Add(a, uint32(kf+4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(Fy+76)))
	if p6 != 0 {
		goto jY
	}
	dM = 2
jZ:
	if dM == 2 {
		d = cD
		e = gj
		f = dM
		g = kg
		h = dI
		i = dJ
		j = dK
		k = dL
		goto a
	}
	p7 = dM + 12
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	if Fz&32 != 0 {
		goto j0
	}
	kh = p7
j1:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = kh
	gk = gj - dI
	dN = c + 240
	gl = kh
	dO = cD + dI
	goto cN
jY:
	dM = p6
	goto jZ
j0:
	FA = *(*int32)(unsafe.Add(a, uint32(p7)))
	kh = FA
	goto j1
cO:
	ki = 0
	FC = m.G1
	if FC == 2 {
		goto j2
	}
	by = dO
	gm = gk
	kj = 16803207
	gn = dN
	p8 = ki
	p9 = ki
j3:
	FN = m.G1
	if FN == 2 {
		goto j4
	}
	qa = ki
j5:
	FU = m.G1
	if FU == 0 {
		goto j6
	}
	gp = p8
	aj = p9
j7:
	FW = m.G1
	if FW == 0 {
		goto j8
	}
	kl = gm
	km = gp
j9:
	FY = m.G1
	qf = 0
	if base.B2i32(FY == qf)|base.B2i32(qa == qf) != 0 {
		goto ka
	}
	kn = km
kb:
	F1 = m.G1
	if F1 == 0 {
		goto kc
	}
kd:
	ko = kn
V:
	F4 = m.G1
	if F4 == 0 {
		goto ke
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Ge = m.G1
	if Ge == 1 {
		n = cD
		o = gk
		p = dN
		q = gl
		r = dO
		s = dJ
		t = dK
		u = dL
		v = 20
		goto b
	}
	kp = qg
	goto cP
j2:
	FD = m.G2
	FE = m.G2
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	*(*int32)(unsafe.Add(a, uint32(FD))) = FF - 24
	FG = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(FG)))
	FH = *(*int32)(unsafe.Add(a, uint32(cE)))
	FI = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	FK = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	FL = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	FM = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	by = FH
	gm = FI
	kj = FJ
	gn = FK
	p8 = FM
	p9 = FL
	goto j3
kf:
	F5 = m.G2
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = 0
	F7 = m.G2
	F8 = m.G2
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	*(*int32)(unsafe.Add(a, uint32(F7))) = F9 + 4
	Ga = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(Ga)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = by
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = kl
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(cF)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(cF)+20)) = km
	Gb = m.G2
	Gc = m.G2
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	*(*int32)(unsafe.Add(a, uint32(Gb))) = Gd + 24
	qg = 0
	goto W
j4:
	FO = m.G2
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FQ - 4
	FR = m.G2
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	FT = *(*int32)(unsafe.Add(a, uint32(FS)))
	qa = FT
	goto j5
j6:
	FV = m.G0
	qb = FV - 32
	m.G0 = qb
	gp = base.B2i32(by == 0)
	aj = qb
	goto j7
j8:
	if gp == 0 {
		goto kg
	}
	qd = gp
kh:
	*(*int32)(unsafe.Add(a, uint32(aj))) = gn
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = by
	FX = 520
	*(*uint16)(unsafe.Add(a, uint32(aj)+12)) = uint16(FX)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 3215
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = qe
	if by != 0 {
		goto ki
	}
	kk = qe
kj:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = kk
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = kk
	kl = aj + 4
	km = qd
	goto j9
kg:
	qc = -1
	if gm <= 0 {
		ko = qc
		goto V
	}
	qd = qc
	goto kh
ki:
	kk = gm - 1
	goto kj
ka:
	m.StepsLeft = b - 1
	FZ = Fn5164(m, kl, kj, gn)
	a = m.M
	b = m.StepsLeft
	F0 = m.G1
	if F0 == 1 {
		goto kf
	}
	kn = FZ
	goto kb
kc:
	if by == 0 {
		ko = kn
		goto V
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	F3 = 0
	*(*uint8)(unsafe.Add(a, uint32(F2))) = uint8(F3)
	goto kd
ke:
	m.G0 = aj + 32
	qg = ko
	goto W
cR:
	kr = 0
	Gh = m.G1
	if Gh == 2 {
		goto kk
	}
	cH = cG
	qi = kr
kl:
	Go = m.G1
	if Go == 2 {
		goto km
	}
	qj = kr
kn:
	Gv = m.G1
	if Gv == 0 {
		goto ko
	}
	gq = qi
	qk = kr
kp:
	Gw = m.G1
	if Gw == 0 {
		goto kq
	}
	ks = gq
kr:
	Gx = m.G1
	ql = 0
	if base.B2i32(Gx == ql)|base.B2i32(qj == ql) != 0 {
		goto ks
	}
	qm = ks
kt:
	dR = qm
i:
	GA = m.G1
	if GA == 0 {
		goto ku
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	GK = m.G1
	if GK == 1 {
		n = ax
		o = dP
		p = cG
		q = kq
		r = P
		s = aX
		t = dQ
		u = aY
		v = 21
		goto b
	}
	kt = qo
	goto cS
kk:
	Gi = m.G2
	Gj = m.G2
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)))
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gk - 8
	Gl = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(Gl)))
	Gm = *(*int32)(unsafe.Add(a, uint32(qh)))
	Gn = *(*int32)(unsafe.Add(a, uint32(qh)+4))
	cH = Gm
	qi = Gn
	goto kl
kv:
	GB = m.G2
	GC = *(*int32)(unsafe.Add(a, uint32(GB)))
	*(*int32)(unsafe.Add(a, uint32(GC))) = 0
	GD = m.G2
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GD))) = GF + 4
	GG = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = cH
	*(*int32)(unsafe.Add(a, uint32(qn)+4)) = ks
	GH = m.G2
	GI = m.G2
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	*(*int32)(unsafe.Add(a, uint32(GH))) = GJ + 8
	qo = 0
	goto X
km:
	Gp = m.G2
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr - 4
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	qj = Gu
	goto kn
ko:
	gq = 1
	qk = base.B2i32(cH == 0)
	goto kp
kq:
	if qk != 0 {
		dR = gq
		goto i
	}
	if cH&3 != 0 {
		dR = gq
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cH)))
	switch gr&31 - 1 {
	case 0:
		goto kw
	case 1, 2:
		goto kx
	default:
	}
	ks = gr
	goto kr
kx:
	dR = int32(uint32(gr) >> 16)
	goto i
kw:
	dR = int32(uint32(gr) >> 16)
	goto i
ks:
	m.StepsLeft = b - 1
	Gy = Fn6052(m, cH)
	a = m.M
	b = m.StepsLeft
	Gz = m.G1
	if Gz == 1 {
		goto kv
	}
	qm = Gy
	goto kt
ku:
	qo = base.B2i32(dR == 2)
	goto X
cT:
	gs = kt
	goto cU
cV:
	if gs != 0 {
		gx = dP
		dU = cG
		qy = gs
		goto cZ
	}
	GN = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	GO = *(*int32)(unsafe.Add(a, uint32(GN+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = GO
	gt = dP - P
	dS = ax + P
	dT = c + 256
	goto cW
cX:
	ku = 0
	GQ = m.G1
	if GQ == 2 {
		goto ky
	}
	bz = dS
	gu = gt
	kv = 16782305
	gv = dT
	qp = ku
	qq = ku
kz:
	G4 = m.G1
	if G4 == 2 {
		goto kA
	}
	qr = ku
kB:
	Hb = m.G1
	if Hb == 0 {
		goto kC
	}
	gw = qp
	ak = qq
kD:
	Hd = m.G1
	if Hd == 0 {
		goto kE
	}
	kx = gu
	ky = gw
kF:
	Hf = m.G1
	qw = 0
	if base.B2i32(Hf == qw)|base.B2i32(qr == qw) != 0 {
		goto kG
	}
	kz = ky
kH:
	Hi = m.G1
	if Hi == 0 {
		goto kI
	}
kJ:
	kA = kz
Y:
	Hl = m.G1
	if Hl == 0 {
		goto kK
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Hv = m.G1
	if Hv == 1 {
		n = ax
		o = gt
		p = dS
		q = dT
		r = P
		s = aX
		t = dQ
		u = aY
		v = 22
		goto b
	}
	kB = qx
	goto cY
ky:
	GR = m.G2
	GS = m.G2
	GT = *(*int32)(unsafe.Add(a, uint32(GS)))
	*(*int32)(unsafe.Add(a, uint32(GR))) = GT - 24
	GU = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(GU)))
	GV = *(*int32)(unsafe.Add(a, uint32(cI)))
	GW = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	GY = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	GZ = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	G3 = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	bz = GV
	gu = GW
	kv = GX
	gv = GY
	qp = G3
	qq = GZ
	goto kz
kL:
	Hm = m.G2
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = 0
	Ho = m.G2
	Hp = m.G2
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)))
	*(*int32)(unsafe.Add(a, uint32(Ho))) = Hq + 4
	Hr = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(Hr)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bz
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = kv
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = ky
	Hs = m.G2
	Ht = m.G2
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	*(*int32)(unsafe.Add(a, uint32(Hs))) = Hu + 24
	qx = 0
	goto Z
kA:
	G5 = m.G2
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(G5))) = G7 - 4
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	qr = Ha
	goto kB
kC:
	Hc = m.G0
	qs = Hc - 32
	m.G0 = qs
	gw = base.B2i32(bz == 0)
	ak = qs
	goto kD
kE:
	if gw == 0 {
		goto kM
	}
	qu = gw
kN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bz
	He = 520
	*(*uint16)(unsafe.Add(a, uint32(ak)+12)) = uint16(He)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 3215
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = qv
	if bz != 0 {
		goto kO
	}
	kw = qv
kP:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = kw
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = kw
	kx = ak + 4
	ky = qu
	goto kF
kM:
	qt = -1
	if gu <= 0 {
		kA = qt
		goto Y
	}
	qu = qt
	goto kN
kO:
	kw = gu - 1
	goto kP
kG:
	m.StepsLeft = b - 1
	Hg = Fn5164(m, kx, kv, gv)
	a = m.M
	b = m.StepsLeft
	Hh = m.G1
	if Hh == 1 {
		goto kL
	}
	kz = Hg
	goto kH
kI:
	if bz == 0 {
		kA = kz
		goto Y
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Hk = 0
	*(*uint8)(unsafe.Add(a, uint32(Hj))) = uint8(Hk)
	goto kJ
kK:
	m.G0 = ak + 32
	qx = kA
	goto Z
c0:
	Hy = int32(*(*uint16)(unsafe.Add(a, uint32(dU)+2)))
	Hz = *(*int32)(unsafe.Add(a, _consts[88]))
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	HB = *(*int32)(unsafe.Add(a, uint32(HA+Hy*24+12)))
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+1)))
	gy = HB
	bA = base.B2i32(HC&32 == 0)
	goto c1
c2:
	if bA != 0 {
		kK = gx
		kL = dU
		kM = gy
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = gy
	gz = gx - P
	dV = ax + P
	dW = c + 288
	goto c3
c4:
	kC = 0
	HF = m.G1
	if HF == 2 {
		goto kQ
	}
	bB = dV
	gA = gz
	kD = 16873047
	gB = dW
	qz = kC
	qA = kC
kR:
	HQ = m.G1
	if HQ == 2 {
		goto kS
	}
	qB = kC
kT:
	HX = m.G1
	if HX == 0 {
		goto kU
	}
	gC = qz
	al = qA
kV:
	HZ = m.G1
	if HZ == 0 {
		goto kW
	}
	kF = gA
	kG = gC
kX:
	H1 = m.G1
	qG = 0
	if base.B2i32(H1 == qG)|base.B2i32(qB == qG) != 0 {
		goto kY
	}
	kH = kG
kZ:
	H4 = m.G1
	if H4 == 0 {
		goto k0
	}
k1:
	kI = kH
aa:
	H7 = m.G1
	if H7 == 0 {
		goto k2
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Ih = m.G1
	if Ih == 1 {
		n = ax
		o = gz
		p = dV
		q = dW
		r = P
		s = aX
		t = bA
		u = aY
		v = 23
		goto b
	}
	kJ = qH
	goto c5
kQ:
	HG = m.G2
	HH = m.G2
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	*(*int32)(unsafe.Add(a, uint32(HG))) = HI - 24
	HJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(HJ)))
	HK = *(*int32)(unsafe.Add(a, uint32(cK)))
	HL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	HM = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	HN = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	HO = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	HP = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	bB = HK
	gA = HL
	kD = HM
	gB = HN
	qz = HP
	qA = HO
	goto kR
k3:
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H9))) = 0
	Ia = m.G2
	Ib = m.G2
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	*(*int32)(unsafe.Add(a, uint32(Ia))) = Ic + 4
	Id = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(Id)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bB
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = kF
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = kD
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = kG
	Ie = m.G2
	If = m.G2
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	*(*int32)(unsafe.Add(a, uint32(Ie))) = Ig + 24
	qH = 0
	goto ab
kS:
	HR = m.G2
	HS = m.G2
	HT = *(*int32)(unsafe.Add(a, uint32(HS)))
	*(*int32)(unsafe.Add(a, uint32(HR))) = HT - 4
	HU = m.G2
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	qB = HW
	goto kT
kU:
	HY = m.G0
	qC = HY - 32
	m.G0 = qC
	gC = base.B2i32(bB == 0)
	al = qC
	goto kV
kW:
	if gC == 0 {
		goto k4
	}
	qE = gC
k5:
	*(*int32)(unsafe.Add(a, uint32(al))) = gB
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bB
	H0 = 520
	*(*uint16)(unsafe.Add(a, uint32(al)+12)) = uint16(H0)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 3215
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = qF
	if bB != 0 {
		goto k6
	}
	kE = qF
k7:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = kE
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = kE
	kF = al + 4
	kG = qE
	goto kX
k4:
	qD = -1
	if gA <= 0 {
		kI = qD
		goto aa
	}
	qE = qD
	goto k5
k6:
	kE = gA - 1
	goto k7
kY:
	m.StepsLeft = b - 1
	H2 = Fn5164(m, kF, kD, gB)
	a = m.M
	b = m.StepsLeft
	H3 = m.G1
	if H3 == 1 {
		goto k3
	}
	kH = H2
	goto kZ
k0:
	if bB == 0 {
		kI = kH
		goto aa
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	H6 = 0
	*(*uint8)(unsafe.Add(a, uint32(H5))) = uint8(H6)
	goto k1
k2:
	m.G0 = al + 32
	qH = kI
	goto ab
c7:
	Ik = *(*int32)(unsafe.Add(a, uint32(kL+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Ik
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = kM
	gD = kK - P
	dX = ax + P
	dY = c + 272
	goto c8
c9:
	kN = 0
	Im = m.G1
	if Im == 2 {
		goto k8
	}
	bC = dX
	gE = gD
	kO = 16819066
	gF = dY
	qI = kN
	qJ = kN
k9:
	Ix = m.G1
	if Ix == 2 {
		goto la
	}
	qK = kN
lb:
	IE = m.G1
	if IE == 0 {
		goto lc
	}
	gG = qI
	am = qJ
ld:
	IG = m.G1
	if IG == 0 {
		goto le
	}
	kQ = gE
	kR = gG
lf:
	II = m.G1
	qP = 0
	if base.B2i32(II == qP)|base.B2i32(qK == qP) != 0 {
		goto lg
	}
	kS = kR
lh:
	IL = m.G1
	if IL == 0 {
		goto li
	}
lj:
	kT = kS
ac:
	IO = m.G1
	if IO == 0 {
		goto lk
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	IY = m.G1
	if IY == 1 {
		n = ax
		o = gD
		p = dX
		q = dY
		r = P
		s = aX
		t = bA
		u = aY
		v = 24
		goto b
	}
	kU = qQ
	goto da
k8:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 24
	Iq = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Ir = *(*int32)(unsafe.Add(a, uint32(cM)))
	Is = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	It = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	Iu = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	Iv = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	Iw = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	bC = Ir
	gE = Is
	kO = It
	gF = Iu
	qI = Iw
	qJ = Iv
	goto k9
ll:
	IP = m.G2
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	*(*int32)(unsafe.Add(a, uint32(IQ))) = 0
	IR = m.G2
	IS = m.G2
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	*(*int32)(unsafe.Add(a, uint32(IR))) = IT + 4
	IU = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(IU)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bC
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = kQ
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = kO
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = kR
	IV = m.G2
	IW = m.G2
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = IX + 24
	qQ = 0
	goto ad
la:
	Iy = m.G2
	Iz = m.G2
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	*(*int32)(unsafe.Add(a, uint32(Iy))) = IA - 4
	IB = m.G2
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	qK = ID
	goto lb
lc:
	IF = m.G0
	qL = IF - 32
	m.G0 = qL
	gG = base.B2i32(bC == 0)
	am = qL
	goto ld
le:
	if gG == 0 {
		goto lm
	}
	qN = gG
ln:
	*(*int32)(unsafe.Add(a, uint32(am))) = gF
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bC
	IH = 520
	*(*uint16)(unsafe.Add(a, uint32(am)+12)) = uint16(IH)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 3215
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = qO
	if bC != 0 {
		goto lo
	}
	kP = qO
lp:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = kP
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = kP
	kQ = am + 4
	kR = qN
	goto lf
lm:
	qM = -1
	if gE <= 0 {
		kT = qM
		goto ac
	}
	qN = qM
	goto ln
lo:
	kP = gE - 1
	goto lp
lg:
	m.StepsLeft = b - 1
	IJ = Fn5164(m, kQ, kO, gF)
	a = m.M
	b = m.StepsLeft
	IK = m.G1
	if IK == 1 {
		goto ll
	}
	kS = IJ
	goto lh
li:
	if bC == 0 {
		kT = kS
		goto ac
	}
	IM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	IN = 0
	*(*uint8)(unsafe.Add(a, uint32(IM))) = uint8(IN)
	goto lj
lk:
	m.G0 = am + 32
	qQ = kT
	goto ad
dc:
	m.StepsLeft = b - 1
	I1 = Fn2337(m, a9, 17928832)
	a = m.M
	b = m.StepsLeft
	if I1 != 0 {
		goto lq
	}
	qS = 0
lr:
	gH = base.B2i32(qS == 0)
	goto dd
lq:
	qS = 6
	goto lr
de:
	if gH != 0 {
		ba = aQ
		ay = a9
		d2 = gH
		N = aJ
		az = kV
		ao = aZ
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	I3 = base.B2i32(cO == 0)
	if cO == 0 {
		ba = aQ
		ay = a9
		d2 = cO
		N = aJ
		az = I3
		ao = aZ
		goto f
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	if qT != 0 {
		ba = aQ
		ay = a9
		d2 = cO
		N = aJ
		az = qT
		ao = aZ
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	gI = base.B2i32(a0 == 0)
	if a0 == 0 {
		ba = aQ
		ay = a9
		d2 = a0
		N = aJ
		az = gI
		ao = aZ
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if dZ == 0 {
		d = I
		e = aQ
		f = dZ
		g = a0
		h = aJ
		i = gI
		j = aZ
		k = S
		goto a
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(dZ+60)))
	if I4 == 0 {
		d = I
		e = aQ
		f = dZ
		g = a0
		h = aJ
		i = gI
		j = aZ
		k = S
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dZ+52)))
	if gJ == 0 {
		goto ae
	}
	if gJ&3 != 0 {
		goto ae
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if I5&31 == 30 {
		d = I
		e = aQ
		f = gJ
		g = a0
		h = aJ
		i = gI
		j = aZ
		k = S
		goto a
	}
ae:
	I6 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(I6+52)))
	qU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cP == 0 {
		goto af
	}
	if cP&3 != 0 {
		goto af
	}
	if qU&31 == 5 {
		kW = cP
		goto ls
	}
af:
	if qU&8192 != 0 {
		goto lt
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(cP+16)))
	qV = I7
lu:
	I8 = *(*int32)(unsafe.Add(a, uint32(qV)))
	kW = I8
ls:
	qW = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW+60)))
	qY = qX + 12
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+1)))
	if I9&32 != 0 {
		goto lv
	}
	kX = qY
lw:
	qZ = *(*int32)(unsafe.Add(a, uint32(qW - -64)))
	q0 = kW + 12
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+1)))
	if Jb&32 != 0 {
		goto lx
	}
	kY = q0
ly:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = qZ
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = kY
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = kX
	gK = aQ - aJ
	d0 = c + 336
	gL = kX
	gM = kY
	d1 = I + aJ
	gN = qZ
	goto df
lt:
	qV = cP + 8
	goto lu
lv:
	Ja = *(*int32)(unsafe.Add(a, uint32(qY)))
	kX = Ja
	goto lw
lx:
	Jc = *(*int32)(unsafe.Add(a, uint32(q0)))
	kY = Jc
	goto ly
dg:
	kZ = 0
	Je = m.G1
	if Je == 2 {
		goto lz
	}
	bD = d1
	gO = gK
	k0 = 16873032
	gP = d0
	q1 = kZ
	q2 = kZ
lA:
	Jp = m.G1
	if Jp == 2 {
		goto lB
	}
	q3 = kZ
lC:
	Jw = m.G1
	if Jw == 0 {
		goto lD
	}
	gQ = q1
	an = q2
lE:
	Jy = m.G1
	if Jy == 0 {
		goto lF
	}
	k2 = gO
	k3 = gQ
lG:
	JA = m.G1
	q8 = 0
	if base.B2i32(JA == q8)|base.B2i32(q3 == q8) != 0 {
		goto lH
	}
	k4 = k3
lI:
	JD = m.G1
	if JD == 0 {
		goto lJ
	}
lK:
	k5 = k4
ag:
	JG = m.G1
	if JG == 0 {
		goto lL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	JQ = m.G1
	if JQ == 1 {
		n = I
		o = gK
		p = d0
		q = gL
		r = gM
		s = d1
		t = gN
		u = S
		v = 25
		goto b
	}
	k6 = q9
	goto dh
lz:
	Jf = m.G2
	Jg = m.G2
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	*(*int32)(unsafe.Add(a, uint32(Jf))) = Jh - 24
	Ji = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(Ji)))
	Jj = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Jk = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	Jl = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	Jm = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	Jn = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	Jo = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	bD = Jj
	gO = Jk
	k0 = Jl
	gP = Jm
	q1 = Jo
	q2 = Jn
	goto lA
lM:
	JH = m.G2
	JI = *(*int32)(unsafe.Add(a, uint32(JH)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = 0
	JJ = m.G2
	JK = m.G2
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = JL + 4
	JM = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(JM)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bD
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = k2
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = k0
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = gP
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(cR)+20)) = k3
	JN = m.G2
	JO = m.G2
	JP = *(*int32)(unsafe.Add(a, uint32(JO)))
	*(*int32)(unsafe.Add(a, uint32(JN))) = JP + 24
	q9 = 0
	goto ah
lB:
	Jq = m.G2
	Jr = m.G2
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	*(*int32)(unsafe.Add(a, uint32(Jq))) = Js - 4
	Jt = m.G2
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)))
	q3 = Jv
	goto lC
lD:
	Jx = m.G0
	q4 = Jx - 32
	m.G0 = q4
	gQ = base.B2i32(bD == 0)
	an = q4
	goto lE
lF:
	if gQ == 0 {
		goto lN
	}
	q6 = gQ
lO:
	*(*int32)(unsafe.Add(a, uint32(an))) = gP
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bD
	Jz = 520
	*(*uint16)(unsafe.Add(a, uint32(an)+12)) = uint16(Jz)
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = 3215
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = q7
	if bD != 0 {
		goto lP
	}
	k1 = q7
lQ:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = k1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = k1
	k2 = an + 4
	k3 = q6
	goto lG
lN:
	q5 = -1
	if gO <= 0 {
		k5 = q5
		goto ag
	}
	q6 = q5
	goto lO
lP:
	k1 = gO - 1
	goto lQ
lH:
	m.StepsLeft = b - 1
	JB = Fn5164(m, k2, k0, gP)
	a = m.M
	b = m.StepsLeft
	JC = m.G1
	if JC == 1 {
		goto lM
	}
	k4 = JB
	goto lI
lJ:
	if bD == 0 {
		k5 = k4
		goto ag
	}
	JE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	JF = 0
	*(*uint8)(unsafe.Add(a, uint32(JE))) = uint8(JF)
	goto lK
lL:
	m.G0 = an + 32
	q9 = k5
	goto ah
di:
	if ay == 0 {
		goto e
	}
	if ay&3 != 0 {
		goto e
	}
	JT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if JT&31 != 12 {
		goto e
	}
	JU = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if 2 < uint32(JU-1) {
		goto e
	}
	ra = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if ra == 0 {
		goto e
	}
	k7 = ra
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k7 == 17929416 {
		goto lS
	}
	rb = *(*int32)(unsafe.Add(a, uint32(k7+24)))
	if rb != 0 {
		k7 = rb
		goto lR
	}
e:
	rc = 0
lT:
	d3 = base.B2i32(rc == 0)
	goto dj
lS:
	rc = 1
	goto lT
dk:
	if d3 != 0 {
		d6 = ba
		gV = ay
		gW = d3
		goto do
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	if k8 == 0 {
		d = I
		e = ba
		f = k8
		g = d3
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	JW = *(*int32)(unsafe.Add(a, uint32(k8+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = JW
	gR = ba - N
	d4 = I + N
	d5 = c + 304
	goto dl
dm:
	k9 = 0
	JY = m.G1
	if JY == 2 {
		goto lU
	}
	bE = d4
	gS = gR
	la = 16873042
	gT = d5
	rd = k9
	re = k9
lV:
	J9 = m.G1
	if J9 == 2 {
		goto lW
	}
	rf = k9
lX:
	Kg = m.G1
	if Kg == 0 {
		goto lY
	}
	gU = rd
	ap = re
lZ:
	Ki = m.G1
	if Ki == 0 {
		goto l0
	}
	lc = gS
	ld = gU
l1:
	Kk = m.G1
	rk = 0
	if base.B2i32(Kk == rk)|base.B2i32(rf == rk) != 0 {
		goto l2
	}
	le = ld
l3:
	Kn = m.G1
	if Kn == 0 {
		goto l4
	}
l5:
	lf = le
ai:
	Kq = m.G1
	if Kq == 0 {
		goto l6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	KA = m.G1
	if KA == 1 {
		n = I
		o = gR
		p = d4
		q = d5
		r = N
		s = az
		t = ao
		u = S
		v = 26
		goto b
	}
	lg = rl
	goto dn
lU:
	JZ = m.G2
	J0 = m.G2
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)))
	*(*int32)(unsafe.Add(a, uint32(JZ))) = J1 - 24
	J2 = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(J2)))
	J3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	J4 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	J5 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	J6 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	J7 = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	J8 = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	bE = J3
	gS = J4
	la = J5
	gT = J6
	rd = J8
	re = J7
	goto lV
l7:
	Kr = m.G2
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Ks))) = 0
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv + 4
	Kw = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bE
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = la
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = ld
	Kx = m.G2
	Ky = m.G2
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Kz + 24
	rl = 0
	goto aj
lW:
	Ka = m.G2
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Ka))) = Kc - 4
	Kd = m.G2
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	rf = Kf
	goto lX
lY:
	Kh = m.G0
	rg = Kh - 32
	m.G0 = rg
	gU = base.B2i32(bE == 0)
	ap = rg
	goto lZ
l0:
	if gU == 0 {
		goto l8
	}
	ri = gU
l9:
	*(*int32)(unsafe.Add(a, uint32(ap))) = gT
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bE
	Kj = 520
	*(*uint16)(unsafe.Add(a, uint32(ap)+12)) = uint16(Kj)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 3215
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = rj
	if bE != 0 {
		goto ma
	}
	lb = rj
mb:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = lb
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = lb
	lc = ap + 4
	ld = ri
	goto l1
l8:
	rh = -1
	if gS <= 0 {
		lf = rh
		goto ai
	}
	ri = rh
	goto l9
ma:
	lb = gS - 1
	goto mb
l2:
	m.StepsLeft = b - 1
	Kl = Fn5164(m, lc, la, gT)
	a = m.M
	b = m.StepsLeft
	Km = m.G1
	if Km == 1 {
		goto l7
	}
	le = Kl
	goto l3
l4:
	if bE == 0 {
		lf = le
		goto ai
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Kp = 0
	*(*uint8)(unsafe.Add(a, uint32(Ko))) = uint8(Kp)
	goto l5
l6:
	m.G0 = ap + 32
	rl = lf
	goto aj
dp:
	KD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 2 < uint32(KD-1) {
		d = I
		e = d6
		f = gV
		g = gW
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	KE = *(*int32)(unsafe.Add(a, uint32(gV+8)))
	lh = *(*int32)(unsafe.Add(a, uint32(KE)))
	if lh == 0 {
		d = I
		e = d6
		f = lh
		g = gW
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = lh
	gX = d6 - N
	d7 = I + N
	d8 = c + 320
	goto dq
dr:
	li = 0
	KG = m.G1
	if KG == 2 {
		goto mc
	}
	bF = d7
	gY = gX
	lj = 16807276
	gZ = d8
	rm = li
	rn = li
md:
	KR = m.G1
	if KR == 2 {
		goto me
	}
	ro = li
mf:
	KY = m.G1
	if KY == 0 {
		goto mg
	}
	g0 = rm
	aq = rn
mh:
	K0 = m.G1
	if K0 == 0 {
		goto mi
	}
	ll = gY
	lm = g0
mj:
	K2 = m.G1
	rt = 0
	if base.B2i32(K2 == rt)|base.B2i32(ro == rt) != 0 {
		goto mk
	}
	ln = lm
ml:
	K5 = m.G1
	if K5 == 0 {
		goto mm
	}
mn:
	lo = ln
ak:
	K8 = m.G1
	if K8 == 0 {
		goto mo
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Li = m.G1
	if Li == 1 {
		n = I
		o = gX
		p = d7
		q = d8
		r = N
		s = az
		t = ao
		u = S
		v = 27
		goto b
	}
	lp = ru
	goto ds
mc:
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ - 24
	KK = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(KK)))
	KL = *(*int32)(unsafe.Add(a, uint32(cU)))
	KM = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	KN = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	KO = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	KP = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	KQ = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	bF = KL
	gY = KM
	lj = KN
	gZ = KO
	rm = KQ
	rn = KP
	goto md
mp:
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	*(*int32)(unsafe.Add(a, uint32(La))) = 0
	Lb = m.G2
	Lc = m.G2
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)))
	*(*int32)(unsafe.Add(a, uint32(Lb))) = Ld + 4
	Le = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(Le)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bF
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = ll
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = lj
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = gZ
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = lm
	Lf = m.G2
	Lg = m.G2
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)))
	*(*int32)(unsafe.Add(a, uint32(Lf))) = Lh + 24
	ru = 0
	goto al
me:
	KS = m.G2
	KT = m.G2
	KU = *(*int32)(unsafe.Add(a, uint32(KT)))
	*(*int32)(unsafe.Add(a, uint32(KS))) = KU - 4
	KV = m.G2
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	KX = *(*int32)(unsafe.Add(a, uint32(KW)))
	ro = KX
	goto mf
mg:
	KZ = m.G0
	rp = KZ - 32
	m.G0 = rp
	g0 = base.B2i32(bF == 0)
	aq = rp
	goto mh
mi:
	if g0 == 0 {
		goto mq
	}
	rr = g0
mr:
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bF
	K1 = 520
	*(*uint16)(unsafe.Add(a, uint32(aq)+12)) = uint16(K1)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = 3215
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = rs
	if bF != 0 {
		goto ms
	}
	lk = rs
mt:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = lk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = lk
	ll = aq + 4
	lm = rr
	goto mj
mq:
	rq = -1
	if gY <= 0 {
		lo = rq
		goto ak
	}
	rr = rq
	goto mr
ms:
	lk = gY - 1
	goto mt
mk:
	m.StepsLeft = b - 1
	K3 = Fn5164(m, ll, lj, gZ)
	a = m.M
	b = m.StepsLeft
	K4 = m.G1
	if K4 == 1 {
		goto mp
	}
	ln = K3
	goto ml
mm:
	if bF == 0 {
		lo = ln
		goto ak
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	K7 = 0
	*(*uint8)(unsafe.Add(a, uint32(K6))) = uint8(K7)
	goto mn
mo:
	m.G0 = aq + 32
	ru = lo
	goto al
du:
	g1 = lq
	goto dv
dw:
	Lm = m.G1
	if Lm == 2 {
		goto mu
	}
	g2 = g1
mv:
	Lt = m.G1
	if Lt == 2 {
		goto mw
	}
	rv = aM
mx:
	LA = m.G1
	rw = 0
	LB = m.G1
	if LB != 0 {
		goto my
	}
	rx = base.B2i32(uint32(g2) < 14)
mz:
	if base.B2i32(LA == rw)&rx == 0 {
		goto mA
	}
mB:
	LF = m.G1
	if LF == 0 {
		goto mC
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	LR = m.G1
	if LR == 1 {
		n = x
		o = z
		p = C
		q = g1
		r = bG
		s = lr
		t = aR
		u = ls
		v = 28
		goto b
	}
	lt = rB
	goto dx
mu:
	Ln = m.G2
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Ln))) = Lp - 4
	Lq = m.G2
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	g2 = Ls
	goto mv
mD:
	LH = m.G2
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	*(*int32)(unsafe.Add(a, uint32(LI))) = rz
	LJ = m.G2
	LK = m.G2
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	rA = 4
	*(*int32)(unsafe.Add(a, uint32(LJ))) = LL + rA
	LM = m.G2
	LN = *(*int32)(unsafe.Add(a, uint32(LM)))
	*(*int32)(unsafe.Add(a, uint32(LN))) = g2
	LO = m.G2
	LP = m.G2
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)))
	*(*int32)(unsafe.Add(a, uint32(LO))) = LQ + rA
	rB = 0
	goto am
mw:
	Lu = m.G2
	Lv = m.G2
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = Lw - 4
	Lx = m.G2
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)))
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)))
	rv = Lz
	goto mx
my:
	rx = rw
	goto mz
mA:
	LC = m.G1
	ry = 0
	if base.B2i32(LC == ry)|base.B2i32(rv == ry) != 0 {
		goto mE
	}
mF:
	LE = m.G1
	if LE == 0 {
		goto mG
	}
	goto mB
mE:
	rz = 0
	m.StepsLeft = b - 1
	Fn2330(m, 16855613, rz)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		goto mD
	}
	goto mF
mG:
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	LG = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[89])))
	rB = LG
	goto am
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = lt
	g3 = x + bG
	aS = z - bG
	aT = c + 480
	goto dz
dA:
	lu = 0
	LU = m.G1
	if LU == 2 {
		goto mH
	}
	bH = g3
	g4 = aS
	lv = 16934888
	g5 = aT
	rC = lu
	rD = lu
mI:
	Mb = m.G1
	if Mb == 2 {
		goto mJ
	}
	rE = lu
mK:
	Mi = m.G1
	if Mi == 0 {
		goto mL
	}
	g6 = rC
	ar = rD
mM:
	Mk = m.G1
	if Mk == 0 {
		goto mN
	}
	lx = g4
	ly = g6
mO:
	Mm = m.G1
	rJ = 0
	if base.B2i32(Mm == rJ)|base.B2i32(rE == rJ) != 0 {
		goto mP
	}
	lz = ly
mQ:
	Mp = m.G1
	if Mp == 0 {
		goto mR
	}
mS:
	lA = lz
an:
	Ms = m.G1
	if Ms == 0 {
		goto mT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	MC = m.G1
	if MC == 1 {
		n = x
		o = z
		p = C
		q = g3
		r = bG
		s = aS
		t = aR
		u = aT
		v = 29
		goto b
	}
	g7 = rK
	goto dB
mH:
	LV = m.G2
	LW = m.G2
	LX = *(*int32)(unsafe.Add(a, uint32(LW)))
	*(*int32)(unsafe.Add(a, uint32(LV))) = LX - 24
	LY = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(LY)))
	LZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	L0 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	L2 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	L6 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	L9 = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	Ma = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	bH = LZ
	g4 = L0
	lv = L2
	g5 = L6
	rC = Ma
	rD = L9
	goto mI
mU:
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = 0
	Mv = m.G2
	Mw = m.G2
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	*(*int32)(unsafe.Add(a, uint32(Mv))) = Mx + 4
	My = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(My)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bH
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = lx
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = ly
	Mz = m.G2
	MA = m.G2
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	*(*int32)(unsafe.Add(a, uint32(Mz))) = MB + 24
	rK = 0
	goto ao
mJ:
	Mc = m.G2
	Md = m.G2
	Me = *(*int32)(unsafe.Add(a, uint32(Md)))
	*(*int32)(unsafe.Add(a, uint32(Mc))) = Me - 4
	Mf = m.G2
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	rE = Mh
	goto mK
mL:
	Mj = m.G0
	rF = Mj - 32
	m.G0 = rF
	g6 = base.B2i32(bH == 0)
	ar = rF
	goto mM
mN:
	if g6 == 0 {
		goto mV
	}
	rH = g6
mW:
	*(*int32)(unsafe.Add(a, uint32(ar))) = g5
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bH
	Ml = 520
	*(*uint16)(unsafe.Add(a, uint32(ar)+12)) = uint16(Ml)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 3215
	rI = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = rI
	if bH != 0 {
		goto mX
	}
	lw = rI
mY:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = lw
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = lw
	lx = ar + 4
	ly = rH
	goto mO
mV:
	rG = -1
	if g4 <= 0 {
		lA = rG
		goto an
	}
	rH = rG
	goto mW
mX:
	lw = g4 - 1
	goto mY
mP:
	m.StepsLeft = b - 1
	Mn = Fn5164(m, lx, lv, g5)
	a = m.M
	b = m.StepsLeft
	Mo = m.G1
	if Mo == 1 {
		goto mU
	}
	lz = Mn
	goto mQ
mR:
	if bH == 0 {
		lA = lz
		goto an
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Mr = 0
	*(*uint8)(unsafe.Add(a, uint32(Mq))) = uint8(Mr)
	goto mS
mT:
	m.G0 = ar + 32
	rK = lA
	goto ao
dC:
	lB = g7 + bG
	if uint32(z) <= uint32(lB) {
		d = x
		e = z
		f = C
		g = g7
		h = lB
		i = aS
		j = aR
		k = aT
		goto a
	}
	ME = *(*int32)(unsafe.Add(a, uint32(C)))
	bI = int32(uint32(ME)>>12)&15 - 6
	aA = lB
	goto dD
dE:
	switch bI {
	case 0:
	case 1:
		bc = C
		se = bI
		bK = aA
		ed = aS
		ee = aR
		bL = aT
		goto dR
	default:
		d = x
		e = z
		f = C
		g = bI
		h = aA
		i = aS
		j = aR
		k = aT
		goto a
	case 5:
		hq = z
		c6 = C
		sy = bI
		bN = aA
		ei = aS
		lY = aR
		ej = aT
		goto dW
	case 6:
		md = z
		c9 = C
		sU = bI
		hz = aA
		me = aS
		en = aR
		mf = aT
		goto d5
	}
	MG = *(*int32)(unsafe.Add(a, uint32(C+12)))
	g8 = MG
	goto dF
dG:
	rL = 0
	MI = m.G1
	if MI == 2 {
		goto mZ
	}
	d9 = g8
	rN = rL
m0:
	MP = m.G1
	if MP == 2 {
		goto m1
	}
	rO = rL
m2:
	MW = m.G1
	if MW == 0 {
		goto m3
	}
	g9 = d9
	lC = rN
m4:
	MX = m.G1
	rQ = 0
	if base.B2i32(MX == rQ)|base.B2i32(rO == rQ) != 0 {
		goto m5
	}
	ha = g9
m6:
	M0 = m.G1
	if M0 == 0 {
		goto m7
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Nc = m.G1
	if Nc == 1 {
		n = x
		o = z
		p = C
		q = g8
		r = aA
		s = aS
		t = aR
		u = aT
		v = 30
		goto b
	}
	hb = rU
	goto dH
mZ:
	MJ = m.G2
	MK = m.G2
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	*(*int32)(unsafe.Add(a, uint32(MJ))) = ML - 8
	MM = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(MM)))
	MN = *(*int32)(unsafe.Add(a, uint32(rM)))
	MO = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	d9 = MN
	rN = MO
	goto m0
m8:
	M3 = m.G2
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)))
	*(*int32)(unsafe.Add(a, uint32(M4))) = rR
	M5 = m.G2
	M6 = m.G2
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)))
	*(*int32)(unsafe.Add(a, uint32(M5))) = M7 + 4
	M8 = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(M8)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = g9
	*(*int32)(unsafe.Add(a, uint32(rT)+4)) = lC
	M9 = m.G2
	Na = m.G2
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	*(*int32)(unsafe.Add(a, uint32(M9))) = Nb + 8
	rU = 0
	goto ap
m1:
	MQ = m.G2
	MR = m.G2
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MS - 4
	MT = m.G2
	MU = *(*int32)(unsafe.Add(a, uint32(MT)))
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	rO = MV
	goto m2
m3:
	if 170 < uint32(d9) {
		goto m9
	}
	rP = d9
na:
	g9 = rP
	lC = 0
	goto m4
m9:
	rP = int32(uint32(d9) >> 4)
	goto na
m5:
	rR = 0
	m.StepsLeft = b - 1
	MY = Fn5573(m, g9, rR)
	a = m.M
	b = m.StepsLeft
	MZ = m.G1
	if MZ == 1 {
		goto m8
	}
	ha = MY
	goto m6
m7:
	if ha == 0 {
		lD = lC
		goto aq
	}
	rS = ha + 12
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+1)))
	if M1&32 == 0 {
		lD = rS
		goto aq
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(rS)))
	lD = M2
aq:
	rU = lD
	goto ap
dI:
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	rV = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if rV == 0 {
		goto nb
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(rV))))
	lF = lE & 15
	if 12 <= uint32(lF) {
		to = x
		tp = z
		tq = C
		tr = ea
		ts = aA
		tt = lE
		tu = hb
		mo = lF
		goto em
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(lF<<2)+uint32(_consts[90])))
	rW = Ne
	rX = int32(uint32(lE)>>6) & 1
nc:
	Nf = *(*int32)(unsafe.Add(a, uint32(C+16)))
	Ng = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(c+384))) = Ng
	*(*int32)(unsafe.Add(a, uint32(c+380))) = Nf
	*(*int32)(unsafe.Add(a, uint32(c+376))) = rX
	*(*int32)(unsafe.Add(a, uint32(c+372))) = rW
	if ea&2097152 != 0 {
		goto nd
	}
	lG = 16957783
ne:
	*(*int32)(unsafe.Add(a, uint32(c+368))) = lG
	if ea&1048576 != 0 {
		goto nf
	}
	rY = 16957783
ng:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = rY
	if ea&524288 != 0 {
		goto nh
	}
	rZ = 16957783
ni:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = rZ
	r0 = int32(uint32(ea)>>16) & 3
	if r0 == 2 {
		goto nj
	}
	r1 = 16820344
nk:
	if r0 == 1 {
		goto nl
	}
	r2 = r1
nm:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = r2
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = hb
	hc = x + aA
	aK = c + 352
	bb = z - aA
	aU = lG
	goto dJ
nb:
	rW = 16889422
	rX = -1
	goto nc
nd:
	lG = 16782170
	goto ne
nf:
	rY = 16875432
	goto ng
nh:
	rZ = 16818351
	goto ni
nj:
	r1 = 16835109
	goto nk
nl:
	r2 = 16876373
	goto nm
dK:
	lH = 0
	Ni = m.G1
	if Ni == 2 {
		goto nn
	}
	bJ = hc
	hd = bb
	lI = 16818973
	he = aK
	r3 = lH
	r4 = lH
no:
	Nt = m.G1
	if Nt == 2 {
		goto np
	}
	r5 = lH
nq:
	NA = m.G1
	if NA == 0 {
		goto nr
	}
	hf = r3
	as = r4
ns:
	NC = m.G1
	if NC == 0 {
		goto nt
	}
	lK = hd
	lL = hf
nu:
	NE = m.G1
	sa = 0
	if base.B2i32(NE == sa)|base.B2i32(r5 == sa) != 0 {
		goto nv
	}
	lM = lL
nw:
	NH = m.G1
	if NH == 0 {
		goto nx
	}
ny:
	lN = lM
ar:
	NK = m.G1
	if NK == 0 {
		goto nz
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	NU = m.G1
	if NU == 1 {
		n = x
		o = z
		p = C
		q = hc
		r = aA
		s = aK
		t = bb
		u = aU
		v = 31
		goto b
	}
	hg = sb
	goto dL
nn:
	Nj = m.G2
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(Nj))) = Nl - 24
	Nm = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(Nm)))
	Nn = *(*int32)(unsafe.Add(a, uint32(cY)))
	No = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	Np = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	Nq = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	Nr = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	Ns = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	bJ = Nn
	hd = No
	lI = Np
	he = Nq
	r3 = Ns
	r4 = Nr
	goto no
nA:
	NL = m.G2
	NM = *(*int32)(unsafe.Add(a, uint32(NL)))
	*(*int32)(unsafe.Add(a, uint32(NM))) = 0
	NN = m.G2
	NO = m.G2
	NP = *(*int32)(unsafe.Add(a, uint32(NO)))
	*(*int32)(unsafe.Add(a, uint32(NN))) = NP + 4
	NQ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(NQ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bJ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = lK
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = lI
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = lL
	NR = m.G2
	NS = m.G2
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	*(*int32)(unsafe.Add(a, uint32(NR))) = NT + 24
	sb = 0
	goto as
np:
	Nu = m.G2
	Nv = m.G2
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = Nw - 4
	Nx = m.G2
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)))
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	r5 = Nz
	goto nq
nr:
	NB = m.G0
	r6 = NB - 32
	m.G0 = r6
	hf = base.B2i32(bJ == 0)
	as = r6
	goto ns
nt:
	if hf == 0 {
		goto nB
	}
	r8 = hf
nC:
	*(*int32)(unsafe.Add(a, uint32(as))) = he
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bJ
	ND = 520
	*(*uint16)(unsafe.Add(a, uint32(as)+12)) = uint16(ND)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 3215
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = r9
	if bJ != 0 {
		goto nD
	}
	lJ = r9
nE:
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = lJ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = lJ
	lK = as + 4
	lL = r8
	goto nu
nB:
	r7 = -1
	if hd <= 0 {
		lN = r7
		goto ar
	}
	r8 = r7
	goto nC
nD:
	lJ = hd - 1
	goto nE
nv:
	m.StepsLeft = b - 1
	NF = Fn5164(m, lK, lI, he)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == 1 {
		goto nA
	}
	lM = NF
	goto nw
nx:
	if bJ == 0 {
		lN = lM
		goto ar
	}
	NI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	NJ = 0
	*(*uint8)(unsafe.Add(a, uint32(NI))) = uint8(NJ)
	goto ny
nz:
	m.G0 = as + 32
	sb = lN
	goto as
dM:
	a1 = hg + aA
	if uint32(z) <= uint32(a1) {
		d = x
		e = z
		f = C
		g = hg
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if eb == 0 {
		d = x
		e = z
		f = C
		g = eb
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	if uint32(z) <= uint32(a1+7) {
		d = x
		e = z
		f = C
		g = eb
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if NW&15 != 0 {
		d = x
		e = z
		f = C
		g = eb
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	sc = x + a1
	*(*int64)(unsafe.Add(a, uint32(sc))) = 16450229191125024
	sd = 8
	NX = *(*int32)(unsafe.Add(a, uint32(C+sd)))
	NY = *(*int32)(unsafe.Add(a, uint32(NX+sd)))
	hh = NY
	c0 = sc
	c1 = a1
	c2 = z - a1
	goto dN
dO:
	m.StepsLeft = b - 1
	N0 = Fn2763(m, c0, c2, hh)
	a = m.M
	b = m.StepsLeft
	N1 = m.G1
	if N1 == 1 {
		n = x
		o = z
		p = hh
		q = c0
		r = c1
		s = aK
		t = c2
		u = aU
		v = 32
		goto b
	}
	ec = N0
	goto dP
dQ:
	if uint32(z-1) <= uint32(c1) {
		d = x
		e = z
		f = ec
		g = c0
		h = c1
		i = aK
		j = c2
		k = aU
		goto a
	}
	N3 = 41
	*(*uint16)(unsafe.Add(a, uint32(ec))) = uint16(N3)
	d = x
	e = z
	f = ec
	g = c0
	h = c1
	i = aK
	j = c2
	k = aU
	goto a
dS:
	ef = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if ef == 0 {
		d = x
		e = z
		f = bc
		g = ef
		h = bK
		i = ed
		j = ee
		k = bL
		goto a
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(ef+60)))
	if N5 == 0 {
		d = x
		e = z
		f = bc
		g = ef
		h = bK
		i = ed
		j = ee
		k = bL
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ef+52)))
	if hi == 0 {
		goto at
	}
	if hi&3 != 0 {
		goto at
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if N6&31 == 30 {
		d = x
		e = z
		f = bc
		g = hi
		h = bK
		i = ed
		j = ee
		k = bL
		goto a
	}
at:
	N7 = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(N7+52)))
	sf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c3 == 0 {
		goto au
	}
	if c3&3 != 0 {
		goto au
	}
	if sf&31 == 5 {
		lO = c3
		goto nF
	}
au:
	if sf&8192 != 0 {
		goto nG
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(c3+16)))
	sg = N8
nH:
	N9 = *(*int32)(unsafe.Add(a, uint32(sg)))
	lO = N9
nF:
	sh = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	si = *(*int32)(unsafe.Add(a, uint32(sh+60)))
	sj = si + 12
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(si)+1)))
	if Oa&32 != 0 {
		goto nI
	}
	sk = sj
nJ:
	sl = *(*int32)(unsafe.Add(a, uint32(sh - -64)))
	sm = lO + 12
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+1)))
	sn = 0
	so = base.B2i32(Oc&32 == sn)
	if so == sn {
		goto nK
	}
	lP = sm
nL:
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = sl
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = lP
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = sk
	hj = z - bK
	eg = c + 416
	hk = so
	hl = lP
	eh = x + bK
	hm = sl
	goto dT
nG:
	sg = c3 + 8
	goto nH
nI:
	Ob = *(*int32)(unsafe.Add(a, uint32(sj)))
	sk = Ob
	goto nJ
nK:
	Od = *(*int32)(unsafe.Add(a, uint32(sm)))
	lP = Od
	goto nL
dU:
	lQ = 0
	Of = m.G1
	if Of == 2 {
		goto nM
	}
	bM = eh
	hn = hj
	lR = 16873032
	ho = eg
	sp = lQ
	sq = lQ
nN:
	Oq = m.G1
	if Oq == 2 {
		goto nO
	}
	sr = lQ
nP:
	Ox = m.G1
	if Ox == 0 {
		goto nQ
	}
	hp = sp
	at = sq
nR:
	Oz = m.G1
	if Oz == 0 {
		goto nS
	}
	lT = hn
	lU = hp
nT:
	OB = m.G1
	sw = 0
	if base.B2i32(OB == sw)|base.B2i32(sr == sw) != 0 {
		goto nU
	}
	lV = lU
nV:
	OE = m.G1
	if OE == 0 {
		goto nW
	}
nX:
	lW = lV
av:
	OH = m.G1
	if OH == 0 {
		goto nY
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	OR = m.G1
	if OR == 1 {
		n = x
		o = hj
		p = eg
		q = hk
		r = hl
		s = eh
		t = hm
		u = bL
		v = 33
		goto b
	}
	lX = sx
	goto dV
nM:
	Og = m.G2
	Oh = m.G2
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)))
	*(*int32)(unsafe.Add(a, uint32(Og))) = Oi - 24
	Oj = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(Oj)))
	Ok = *(*int32)(unsafe.Add(a, uint32(c4)))
	Ol = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	Om = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	On = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	Oo = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	Op = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	bM = Ok
	hn = Ol
	lR = Om
	ho = On
	sp = Op
	sq = Oo
	goto nN
nZ:
	OI = m.G2
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)))
	*(*int32)(unsafe.Add(a, uint32(OJ))) = 0
	OK = m.G2
	OL = m.G2
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	*(*int32)(unsafe.Add(a, uint32(OK))) = OM + 4
	ON = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ON)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bM
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = lT
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = ho
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(c5)+20)) = lU
	OO = m.G2
	OP = m.G2
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)))
	*(*int32)(unsafe.Add(a, uint32(OO))) = OQ + 24
	sx = 0
	goto aw
nO:
	Or = m.G2
	Os = m.G2
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)))
	*(*int32)(unsafe.Add(a, uint32(Or))) = Ot - 4
	Ou = m.G2
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	sr = Ow
	goto nP
nQ:
	Oy = m.G0
	ss = Oy - 32
	m.G0 = ss
	hp = base.B2i32(bM == 0)
	at = ss
	goto nR
nS:
	if hp == 0 {
		goto n0
	}
	su = hp
n1:
	*(*int32)(unsafe.Add(a, uint32(at))) = ho
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bM
	OA = 520
	*(*uint16)(unsafe.Add(a, uint32(at)+12)) = uint16(OA)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = 3215
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = sv
	if bM != 0 {
		goto n2
	}
	lS = sv
n3:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = lS
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = lS
	lT = at + 4
	lU = su
	goto nT
n0:
	st = -1
	if hn <= 0 {
		lW = st
		goto av
	}
	su = st
	goto n1
n2:
	lS = hn - 1
	goto n3
nU:
	m.StepsLeft = b - 1
	OC = Fn5164(m, lT, lR, ho)
	a = m.M
	b = m.StepsLeft
	OD = m.G1
	if OD == 1 {
		goto nZ
	}
	lV = OC
	goto nV
nW:
	if bM == 0 {
		lW = lV
		goto av
	}
	OF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	OG = 0
	*(*uint8)(unsafe.Add(a, uint32(OF))) = uint8(OG)
	goto nX
nY:
	m.G0 = at + 32
	sx = lW
	goto aw
dX:
	OU = *(*int32)(unsafe.Add(a, uint32(c6+8)))
	hr = OU
	goto dY
dZ:
	sz = 0
	OW = m.G1
	if OW == 2 {
		goto n4
	}
	ek = hr
	sB = sz
n5:
	O3 = m.G1
	if O3 == 2 {
		goto n6
	}
	sC = sz
n7:
	Pa = m.G1
	if Pa == 0 {
		goto n8
	}
	hs = ek
	lZ = sB
n9:
	Pb = m.G1
	sE = 0
	if base.B2i32(Pb == sE)|base.B2i32(sC == sE) != 0 {
		goto oa
	}
	ht = hs
ob:
	Pe = m.G1
	if Pe == 0 {
		goto oc
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Pq = m.G1
	if Pq == 1 {
		n = x
		o = hq
		p = c6
		q = hr
		r = bN
		s = ei
		t = lY
		u = ej
		v = 34
		goto b
	}
	l4 = sI
	goto d0
n4:
	OX = m.G2
	OY = m.G2
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)))
	*(*int32)(unsafe.Add(a, uint32(OX))) = OZ - 8
	O0 = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(O0)))
	O1 = *(*int32)(unsafe.Add(a, uint32(sA)))
	O2 = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	ek = O1
	sB = O2
	goto n5
od:
	Ph = m.G2
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)))
	*(*int32)(unsafe.Add(a, uint32(Pi))) = sF
	Pj = m.G2
	Pk = m.G2
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)))
	*(*int32)(unsafe.Add(a, uint32(Pj))) = Pl + 4
	Pm = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(Pm)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = hs
	*(*int32)(unsafe.Add(a, uint32(sH)+4)) = lZ
	Pn = m.G2
	Po = m.G2
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	*(*int32)(unsafe.Add(a, uint32(Pn))) = Pp + 8
	sI = 0
	goto ax
n6:
	O4 = m.G2
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O4))) = O6 - 4
	O7 = m.G2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	sC = O9
	goto n7
n8:
	if 170 < uint32(ek) {
		goto oe
	}
	sD = ek
of:
	hs = sD
	lZ = 0
	goto n9
oe:
	sD = int32(uint32(ek) >> 4)
	goto of
oa:
	sF = 0
	m.StepsLeft = b - 1
	Pc = Fn5573(m, hs, sF)
	a = m.M
	b = m.StepsLeft
	Pd = m.G1
	if Pd == 1 {
		goto od
	}
	ht = Pc
	goto ob
oc:
	if ht == 0 {
		l3 = lZ
		goto ay
	}
	sG = ht + 12
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+1)))
	if Pf&32 == 0 {
		l3 = sG
		goto ay
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(sG)))
	l3 = Pg
ay:
	sI = l3
	goto ax
d1:
	sJ = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	RL = *(*int64)(unsafe.Add(a, uint32(c6+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = RL
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = l4
	if sJ != 0 {
		goto og
	}
	sK = 16889422
oh:
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = sK
	hu = hq - bN
	el = x + bN
	em = c + 432
	hv = sJ
	goto d2
og:
	sK = 16854651
	goto oh
d3:
	l5 = 0
	Pt = m.G1
	if Pt == 2 {
		goto oi
	}
	bO = el
	hw = hu
	l6 = 16918269
	hx = em
	sL = l5
	sM = l5
oj:
	PE = m.G1
	if PE == 2 {
		goto ok
	}
	sN = l5
ol:
	PL = m.G1
	if PL == 0 {
		goto om
	}
	hy = sL
	au = sM
on:
	PN = m.G1
	if PN == 0 {
		goto oo
	}
	l8 = hw
	l9 = hy
op:
	PP = m.G1
	sS = 0
	if base.B2i32(PP == sS)|base.B2i32(sN == sS) != 0 {
		goto oq
	}
	ma = l9
or:
	PS = m.G1
	if PS == 0 {
		goto os
	}
ot:
	mb = ma
az:
	PV = m.G1
	if PV == 0 {
		goto ou
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	P5 = m.G1
	if P5 == 1 {
		n = x
		o = hu
		p = el
		q = em
		r = bN
		s = ei
		t = hv
		u = ej
		v = 35
		goto b
	}
	mc = sT
	goto d4
oi:
	Pu = m.G2
	Pv = m.G2
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)))
	*(*int32)(unsafe.Add(a, uint32(Pu))) = Pw - 24
	Px = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(Px)))
	Py = *(*int32)(unsafe.Add(a, uint32(c7)))
	Pz = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	PA = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	PB = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	PC = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	PD = *(*int32)(unsafe.Add(a, uint32(c7)+20))
	bO = Py
	hw = Pz
	l6 = PA
	hx = PB
	sL = PD
	sM = PC
	goto oj
ov:
	PW = m.G2
	PX = *(*int32)(unsafe.Add(a, uint32(PW)))
	*(*int32)(unsafe.Add(a, uint32(PX))) = 0
	PY = m.G2
	PZ = m.G2
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)))
	*(*int32)(unsafe.Add(a, uint32(PY))) = P0 + 4
	P1 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(P1)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = l8
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = hx
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = l9
	P2 = m.G2
	P3 = m.G2
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)))
	*(*int32)(unsafe.Add(a, uint32(P2))) = P4 + 24
	sT = 0
	goto aA
ok:
	PF = m.G2
	PG = m.G2
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	*(*int32)(unsafe.Add(a, uint32(PF))) = PH - 4
	PI = m.G2
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	sN = PK
	goto ol
om:
	PM = m.G0
	sO = PM - 32
	m.G0 = sO
	hy = base.B2i32(bO == 0)
	au = sO
	goto on
oo:
	if hy == 0 {
		goto ow
	}
	sQ = hy
ox:
	*(*int32)(unsafe.Add(a, uint32(au))) = hx
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bO
	PO = 520
	*(*uint16)(unsafe.Add(a, uint32(au)+12)) = uint16(PO)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = 3215
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = sR
	if bO != 0 {
		goto oy
	}
	l7 = sR
oz:
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = l7
	l8 = au + 4
	l9 = sQ
	goto op
ow:
	sP = -1
	if hw <= 0 {
		mb = sP
		goto az
	}
	sQ = sP
	goto ox
oy:
	l7 = hw - 1
	goto oz
oq:
	m.StepsLeft = b - 1
	PQ = Fn5164(m, l8, l6, hx)
	a = m.M
	b = m.StepsLeft
	PR = m.G1
	if PR == 1 {
		goto ov
	}
	ma = PQ
	goto or
os:
	if bO == 0 {
		mb = ma
		goto az
	}
	PT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	PU = 0
	*(*uint8)(unsafe.Add(a, uint32(PT))) = uint8(PU)
	goto ot
ou:
	m.G0 = au + 32
	sT = mb
	goto aA
d6:
	sV = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if sV == 0 {
		goto oA
	}
	sW = *(*int32)(unsafe.Add(a, uint32(sV+76)))
	if sW != 0 {
		goto oB
	}
	eo = 2
oC:
	mg = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	hA = base.B2i32(eo != 2)
	if hA == 0 {
		goto oD
	}
	sY = eo + 12
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+1)))
	s0 = base.B2i32(sZ&32 == 0)
	if sZ&32 == 0 {
		hB = sY
		hC = mg
		hD = s0
		hE = hA
		goto m
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(sY)))
	hB = Qa
	hC = mg
	hD = s0
	hE = hA
m:
	ep = md - hz
	hF = hB
	bd = hC
	eq = x + hz
	s1 = hD
	mh = hE
	goto d7
oA:
	P8 = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	hB = 16903342
	hC = P8
	hD = me
	hE = mf
	goto m
oB:
	eo = sW
	goto oC
oD:
	P9 = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if P9 != 0 {
		goto oE
	}
	sX = 16903342
oF:
	hB = sX
	hC = mg
	hD = eo
	hE = hA
	goto m
oE:
	sX = 16902654
	goto oF
d8:
	if bd != 0 {
		Qc = *(*int32)(unsafe.Add(a, uint32(bd+12)))
		hG = Qc
		goto d9
	}
	hJ = 16903342
	hK = 16957783
	goto eg
ea:
	s2 = 0
	Qe = m.G1
	if Qe == 2 {
		goto oG
	}
	er = hG
	s4 = s2
oH:
	Ql = m.G1
	if Ql == 2 {
		goto oI
	}
	s5 = s2
oJ:
	Qs = m.G1
	if Qs == 0 {
		goto oK
	}
	hH = er
	mi = s4
oL:
	Qt = m.G1
	s7 = 0
	if base.B2i32(Qt == s7)|base.B2i32(s5 == s7) != 0 {
		goto oM
	}
	hI = hH
oN:
	Qw = m.G1
	if Qw == 0 {
		goto oO
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	QI = m.G1
	if QI == 1 {
		n = x
		o = ep
		p = hF
		q = bd
		r = eq
		s = hG
		t = en
		u = mh
		v = 36
		goto b
	}
	tc = tb
	goto eb
oG:
	Qf = m.G2
	Qg = m.G2
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)))
	*(*int32)(unsafe.Add(a, uint32(Qf))) = Qh - 8
	Qi = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(Qi)))
	Qj = *(*int32)(unsafe.Add(a, uint32(s3)))
	Qk = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	er = Qj
	s4 = Qk
	goto oH
oP:
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	*(*int32)(unsafe.Add(a, uint32(QA))) = s8
	QB = m.G2
	QC = m.G2
	QD = *(*int32)(unsafe.Add(a, uint32(QC)))
	*(*int32)(unsafe.Add(a, uint32(QB))) = QD + 4
	QE = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = hH
	*(*int32)(unsafe.Add(a, uint32(ta)+4)) = mi
	QF = m.G2
	QG = m.G2
	QH = *(*int32)(unsafe.Add(a, uint32(QG)))
	*(*int32)(unsafe.Add(a, uint32(QF))) = QH + 8
	tb = 0
	goto aB
oI:
	Qm = m.G2
	Qn = m.G2
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)))
	*(*int32)(unsafe.Add(a, uint32(Qm))) = Qo - 4
	Qp = m.G2
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)))
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)))
	s5 = Qr
	goto oJ
oK:
	if 170 < uint32(er) {
		goto oQ
	}
	s6 = er
oR:
	hH = s6
	mi = 0
	goto oL
oQ:
	s6 = int32(uint32(er) >> 4)
	goto oR
oM:
	s8 = 0
	m.StepsLeft = b - 1
	Qu = Fn5573(m, hH, s8)
	a = m.M
	b = m.StepsLeft
	Qv = m.G1
	if Qv == 1 {
		goto oP
	}
	hI = Qu
	goto oN
oO:
	if hI == 0 {
		mj = mi
		goto aC
	}
	s9 = hI + 12
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+1)))
	if Qx&32 == 0 {
		mj = s9
		goto aC
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(s9)))
	mj = Qy
aC:
	tb = mj
	goto aB
ec:
	te = hG
	goto ef
ed:
	td = 16879549
	goto ee
eh:
	QM = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(c+464))) = QM
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = hK
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = hJ
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = hF
	hL = c + 448
	goto ei
ej:
	mk = 0
	QO = m.G1
	if QO == 2 {
		goto oS
	}
	bP = eq
	hM = ep
	ml = 16819080
	hN = hL
	tf = mk
	tg = mk
oT:
	QZ = m.G1
	if QZ == 2 {
		goto oU
	}
	th = mk
oV:
	Q6 = m.G1
	if Q6 == 0 {
		goto oW
	}
	hO = tf
	av = tg
oX:
	Q8 = m.G1
	if Q8 == 0 {
		goto oY
	}
	mn = hM
	tl = hO
oZ:
	Ra = m.G1
	tm = 0
	if base.B2i32(Ra == tm)|base.B2i32(th == tm) != 0 {
		goto o0
	}
o1:
	Rd = m.G1
	if Rd == 0 {
		goto o2
	}
n:
	Rg = m.G1
	if Rg == 0 {
		goto o3
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Rq = m.G1
	if Rq == 1 {
		n = x
		o = ep
		p = hL
		q = bd
		r = eq
		s = hK
		t = en
		u = hJ
		v = 37
		goto b
	}
	goto ek
oS:
	QP = m.G2
	QQ = m.G2
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)))
	*(*int32)(unsafe.Add(a, uint32(QP))) = QR - 24
	QS = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(QS)))
	QT = *(*int32)(unsafe.Add(a, uint32(da)))
	QU = *(*int32)(unsafe.Add(a, uint32(da)+4))
	QV = *(*int32)(unsafe.Add(a, uint32(da)+8))
	QW = *(*int32)(unsafe.Add(a, uint32(da)+12))
	QX = *(*int32)(unsafe.Add(a, uint32(da)+16))
	QY = *(*int32)(unsafe.Add(a, uint32(da)+20))
	bP = QT
	hM = QU
	ml = QV
	hN = QW
	tf = QY
	tg = QX
	goto oT
o4:
	Rh = m.G2
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)))
	*(*int32)(unsafe.Add(a, uint32(Ri))) = 0
	Rj = m.G2
	Rk = m.G2
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)))
	*(*int32)(unsafe.Add(a, uint32(Rj))) = Rl + 4
	Rm = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(Rm)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bP
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = mn
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = ml
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = tl
	Rn = m.G2
	Ro = m.G2
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	*(*int32)(unsafe.Add(a, uint32(Rn))) = Rp + 24
	goto aD
oU:
	Q0 = m.G2
	Q1 = m.G2
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)))
	*(*int32)(unsafe.Add(a, uint32(Q0))) = Q2 - 4
	Q3 = m.G2
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)))
	th = Q5
	goto oV
oW:
	Q7 = m.G0
	ti = Q7 - 32
	m.G0 = ti
	hO = base.B2i32(bP == 0)
	av = ti
	goto oX
oY:
	if hO == 0 {
		goto o5
	}
	tj = hO
o6:
	*(*int32)(unsafe.Add(a, uint32(av))) = hN
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bP
	Q9 = 520
	*(*uint16)(unsafe.Add(a, uint32(av)+12)) = uint16(Q9)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = 3215
	tk = 0
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = tk
	if bP != 0 {
		goto o7
	}
	mm = tk
o8:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = mm
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = mm
	mn = av + 4
	tl = tj
	goto oZ
o5:
	if hM <= 0 {
		goto n
	}
	tj = -1
	goto o6
o7:
	mm = hM - 1
	goto o8
o0:
	m.StepsLeft = b - 1
	Rb = Fn5164(m, mn, ml, hN)
	a = m.M
	b = m.StepsLeft
	Rc = m.G1
	if Rc == 1 {
		goto o4
	}
	goto o1
o2:
	if bP == 0 {
		goto n
	}
	Re = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Rf = 0
	*(*uint8)(unsafe.Add(a, uint32(Re))) = uint8(Rf)
	goto n
o3:
	m.G0 = av + 32
	goto aD
el:
	m.G0 = c + 528
	if es != 0 {
		goto o9
	}
	tn = d
pa:
	m.StepsLeft = b
	return tn
o9:
	tn = et
	goto pa
en:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = mo
	mp = c + 400
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn2330(m, 16924849, mp)
	a = m.M
	b = m.StepsLeft
	Ru = m.G1
	if Ru == 1 {
		n = mp
		o = tp
		p = tq
		q = tr
		r = ts
		s = tt
		t = tu
		u = mo
		v = 38
		goto b
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, hQ, hR, hS, hT, hU, P, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, d int32
	var U, aF, aG, O, cM, ac, c, a9, R, bF, eP, eQ, bG, eR, eS, ad int32
	var ag, bH, al, am, bI, an, ah, ik, il, im, in, io, ip, iq, f, ir int32
	var eT, eU, is, it, e, D, E, bJ, iu, eV, iv, eW, cN, iw, ix, ba int32
	var iy, cO, cP, eX, eY, eZ, e0, aw, ao, cQ, ax, iz, e1, iA, iB, iC int32
	var e2, e3, bK, ap, g, iD, iE, iF, ae, iG, iH, e4, e5, bL, bM, iI int32
	var e6, iJ, e7, iK, iL, aH, iM, cR, cS, e8, bb, cT, cU, iN, e9, iO int32
	var iP, bc, iQ, fa, cV, fb, fc, fd, cW, bN, cX, cY, iR, fe, iS, iT int32
	var bd, iU, ff, fg, cZ, fh, fi, fj, fk, c0, c1, bO, bP, iV, fl, fm int32
	var fn, c2, fo, c3, fp, fq, fr, bQ, c4, be, F, B, G, H, iW, fs int32
	var iX, iY, aI, iZ, c5, ft, fu, bR, fv, fw, bS, bf, S, c6, J, K int32
	var i0, i1, i2, bg, i3, fx, fy, i4, i5, c7, c8, fz, fA, fB, c9, bT int32
	var aJ, bU, da, bh, i6, db, fC, dc, bV, bW, i7, fD, i8, i9, ay, ja int32
	var fE, dd, fF, fG, bX, bY, fH, jb, fI, de, az, fJ, fK, fL, fM, jc int32
	var fN, fO, fP, jd, je, jf, jg, df, dg, fQ, fR, dh, C, aK, bZ, aL int32
	var bi, jh, di, fS, dj, b0, b1, ji, fT, jj, jk, aA, jl, fU, fV, dk int32
	var fW, fX, fY, b2, fZ, b3, f0, jm, aB, f1, f2, f3, f4, jn, f5, dl int32
	var dm, jo, f6, I, dn, do, dp, jp, f7, jq, jr, bj, js, dq, dr, f8 int32
	var f9, ga, b4, X, ds, L, dt, jt, gb, ju, jv, bk, jw, du, dv, jx int32
	var gc, dw, dx, dy, jy, gd, jz, jA, aq, jB, dz, ge, b5, N, jC, jD int32
	var jE, b6, jF, gf, jG, jH, bl, jI, dA, gg, gh, gi, gj, b7, bm, jJ int32
	var b8, aM, jK, b9, jL, dB, ca, ai, jM, gk, jN, jO, aC, jP, dC, dD int32
	var cb, Y, cc, jQ, cd, jR, gl, jS, jT, bn, jU, dE, gm, gn, gp, gq int32
	var dF, dG, dH, aN, jV, gr, jW, jX, aO, jY, dI, ce, dJ, jZ, gs, j0 int32
	var j1, aD, j2, dK, bo, cf, j3, gt, j4, j5, dL, j6, gu, V, cg, ch int32
	var ci, aa, j7, cj, j8, ck, j9, gv, ka, kb, aP, kc, dM, dN, gw, dO int32
	var ar, dP, kd, gx, ke, kf, aQ, kg, dQ, gy, dR, dS, kh, gz, ki, kj int32
	var bp, kk, dT, gA, gB, gC, gD, cl, cm, cn, kl, km, bq, gE, kn, gF int32
	var ko, kp, aR, kq, dU, dV, co, as, dW, kr, gG, ks, kt, aS, ku, dX int32
	var gH, dY, dZ, kv, gI, kw, kx, br, ky, d0, gJ, gK, gL, gM, gN, d1 int32
	var d2, d3, aT, kz, cp, kA, gO, kB, kC, aE, kD, cq, cr, kE, cs, aU int32
	var ct, kF, gP, kG, kH, aV, kI, d4, gQ, d5, d6, kJ, gR, kK, kL, gS int32
	var gT, gU, aW, gV, d7, d8, kM, d9, ea, gW, eb, bs, ec, kN, gX, kO int32
	var kP, bt, kQ, ed, gY, gZ, g0, ee, ef, eg, eh, ei, cu, kR, g1, aX int32
	var aY, af, Z, bu, kS, cv, kT, cw, kU, cx, kV, g2, kW, kX, aZ, kY int32
	var ej, ek, g3, el, ab, em, kZ, g4, k0, k1, a0, k2, en, cy, eo, k3 int32
	var g5, k4, k5, a1, k6, ep, g6, eq, er, k7, g7, k8, k9, bv, la, es int32
	var g8, g9, ha, et, eu, ev, ew, lb, hb, lc, ld, a2, le, ex, ey, hc int32
	var hd, he, cz, cA, ez, lf, cB, lg, hf, cC, bw, lh, hg, li, lj, a3 int32
	var lk, eA, eB, cD, a4, cE, ll, hh, lm, ln, a5, lo, eC, hi, hj, hk int32
	var bx, cF, eD, cG, lp, lq, by, hl, lr, hm, ls, lt, bz, lu, eE, eF int32
	var hn, ho, hp, hq, hr, hs, ht, hu, lv, hv, hw, hx, hy, cH, bA, bB int32
	var at, au, av, aj, ak, lw, cI, lx, ly, lz, a6, lA, eG, eH, hz, eI int32
	var W, eJ, lB, hA, hB, lC, lD, a7, lE, eK, cJ, eL, lF, hC, lG, lH int32
	var a8, lI, hD, hE, hF, eM, lJ, hG, eN, cK, bC, lK, cL, lL, hH, lM int32
	var lN, bD, lO, eO, hI, hJ, hK, hL, lP, lQ, hM, lR, lS, bE, lT, hN int32
	var hO, hP, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, lU, lV, lW, lX, lY, lZ, Q, ma, mb, mc int32
	T = 0
	hQ = m.G1
	if hQ == 2 {
		goto d
	}
	d = l0
	U = l1
	aF = l2
	aG = l3
	O = l4
	cM = l5
	ac = l6
	c = l7
	a9 = l8
	R = l9
	bF = T
	eP = T
	eQ = T
	bG = T
	eR = T
	eS = T
	ad = T
	ag = T
	bH = T
	al = T
	am = T
	bI = T
	an = T
	ah = T
e:
	ik = m.G1
	if ik == 2 {
		goto f
	}
	f = T
g:
	ir = m.G1
	if ir == 0 {
		goto h
	}
	e = eP
	D = eQ
	E = eR
	bJ = eS
i:
	iu = m.G1
	if a9 != 0 {
		goto j
	}
	eV = 1
k:
	if eV != 0 {
		goto l
	}
	aw = bF
	ao = bG
	cQ = bJ
	ax = bH
m:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	iB = m.G1
	if iB == 0 {
		goto p
	}
	bK = aF
	ap = cQ
	g = bI
q:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	ae = bK
s:
	iG = m.G1
	if iG == 0 {
		goto t
	}
	bL = aG
	bM = ac
u:
	iI = m.G1
	if O != 0 {
		goto v
	}
	e6 = 1
w:
	if e6 != 0 {
		goto x
	}
	cW = bL
	bN = bM
	cX = ao
	cY = ap
y:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 5) != 0 {
		goto z
	}
	bd = bN
A:
	iU = m.G1
	if iU == 0 {
		goto B
	}
	fi = cW
	fj = cX
	fk = cY
C:
	c0 = fi
	c1 = bd
	bO = fj
	bP = fk
c:
	iV = m.G1
	if iV == 0 {
		goto D
	}
	bQ = c0
	c4 = c1
	be = aw
	F = ax
	B = al
	G = am
	H = an
E:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 6) != 0 {
		goto F
	}
	aI = bQ
G:
	iZ = m.G1
	if iZ == 0 {
		goto H
	}
	bS = ae
	bf = c4
	S = bO
	c6 = bP
	J = ag
	K = ah
I:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(f == 7) != 0 {
		goto J
	}
	bg = bS
K:
	i3 = m.G1
	if i3 == 0 {
		goto L
	}
	c9 = bg
	bT = aI
	aJ = bf
	bU = be
	da = c6
	bh = ad
M:
	i6 = m.G1
	if i6 == 0 {
		goto N
	}
	bV = c9
	bW = aJ
O:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 8) != 0 {
		goto P
	}
	ay = bV
Q:
	ja = m.G1
	if ja == 0 {
		goto R
	}
	fF = bT
	fG = bW
S:
	bX = ay
	bY = fF
	fH = fG
T:
	jb = m.G1
	if jb == 0 {
		goto U
	}
	dh = bX
	C = bY
	aK = fH
	bZ = bU
	aL = da
	bi = bh
V:
	jh = m.G1
	if jh == 0 {
		goto W
	}
	b0 = dh
	b1 = aK
X:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(f == 9) != 0 {
		goto Y
	}
	aA = b0
Z:
	jl = m.G1
	if jl == 0 {
		goto aa
	}
	fW = b1
	fX = bZ
	fY = aL
ab:
	b2 = aA
	fZ = fW
	b3 = fX
	f0 = fY
ac:
	jm = m.G1
	if jm == 0 {
		goto ad
	}
	I = b2
	dn = fZ
	do = b3
	dp = f0
ae:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
	bj = do
ag:
	js = m.G1
	if js == 0 {
		goto ah
	}
	b4 = U
	X = dn
	ds = bj
	L = dp
	dt = bi
ai:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	bk = ds
ak:
	jw = m.G1
	if jw == 0 {
		goto al
	}
	dw = b4
	dx = bk
	dy = dt
am:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 12) != 0 {
		goto an
	}
	aq = dx
ao:
	jB = m.G1
	if jB == 0 {
		goto ap
	}
	b5 = dw
	N = dy
aq:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(f == 13) != 0 {
		goto ar
	}
as:
	jE = m.G1
	if jE == 0 {
		goto at
	}
	b6 = b5
au:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
	bl = R
aw:
	jI = m.G1
	if jI == 0 {
		goto ax
	}
	gh = b6
	gi = aq
ay:
	gj = gh
	b7 = bl
	bm = gi
az:
	jJ = m.G1
	if jJ == 0 {
		goto aA
	}
	b8 = gj
	aM = X
aB:
	jK = m.G1
	if jK == 0 {
		goto aC
	}
	b9 = b8
aD:
	jL = m.G1
	if jL == 0 {
		goto aE
	}
	ca = b9
	ai = b7
aF:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(f == 15) != 0 {
		goto aG
	}
	aC = O
aH:
	jP = m.G1
	if jP == 0 {
		goto aI
	}
	cb = ca
	Y = aM
	cc = bm
aJ:
	jQ = m.G1
	if jQ == 0 {
		goto aK
	}
	cd = cb
aL:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 16) != 0 {
		goto aM
	}
	bn = aC
aN:
	jU = m.G1
	if jU == 0 {
		goto aO
	}
	gn = cd
	gp = cc
	gq = S
aP:
	dF = gn
	dG = bn
	dH = gp
	aN = gq
aQ:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 17) != 0 {
		goto aR
	}
	aO = dG
aS:
	jY = m.G1
	if jY == 0 {
		goto aT
	}
	ce = dF
	dJ = dH
aU:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(f == 18) != 0 {
		goto aV
	}
	aD = aO
aW:
	j2 = m.G1
	if j2 == 0 {
		goto aX
	}
	bo = ce
	cf = dJ
aY:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(f == 19) != 0 {
		goto aZ
	}
	dL = Y
a0:
	j6 = m.G1
	if j6 == 0 {
		gT = bo
		gU = aD
		aW = dL
		gV = ai
		d7 = cf
		d8 = aN
		goto a1
	}
	gu = bo
	V = aD
	cg = dL
	ch = ai
	ci = cf
	aa = aN
a2:
	j7 = m.G1
	if j7 != 0 {
		goto a3
	}
	cj = base.B2i32(V == 0)
a4:
	j8 = m.G1
	if j8 == 0 {
		goto a5
	}
	ck = cj
a6:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(f == 20) != 0 {
		goto a7
	}
	aP = ch
a8:
	kc = m.G1
	if kc == 0 {
		goto a9
	}
	dO = ck
	ar = cg
	dP = ci
ba:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 21) != 0 {
		goto bb
	}
	aQ = aP
bc:
	kg = m.G1
	if kg == 0 {
		goto bd
	}
	dR = dO
	dS = dP
be:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 22) != 0 {
		goto bf
	}
	bp = aQ
bg:
	kk = m.G1
	if kk == 0 {
		goto bh
	}
	gB = dR
	gC = dS
bi:
	gD = gB
	cl = ar
	cm = bp
	cn = gC
bj:
	kl = m.G1
	km = m.G1
	if km != 0 {
		goto bk
	}
	bq = aa & 4096
bl:
	if bq != 0 {
		goto bm
	}
	gE = 1
bn:
	if gE != 0 {
		goto bo
	}
	gN = bq
	d1 = cl
	d2 = cm
	d3 = cn
	aT = aa
bp:
	kz = m.G1
	if kz == 0 {
		goto bq
	}
	cp = gN
br:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(f == 26) != 0 {
		goto bs
	}
	aE = d2
bt:
	kD = m.G1
	if kD == 0 {
		goto bu
	}
	cs = cp
	aU = d1
	ct = d3
bv:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 27) != 0 {
		goto bw
	}
	aV = V
bx:
	kI = m.G1
	if kI == 0 {
		goto by
	}
	d5 = cs
	d6 = aE
bz:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 28) != 0 {
		goto bA
	}
	gS = aU
bB:
	gT = d5
	gU = aV
	aW = gS
	gV = d6
	d7 = ct
	d8 = aT
a1:
	kM = m.G1
	if kM == 0 {
		goto bC
	}
	eb = gT
	bs = gU
	ec = gV
bD:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 29) != 0 {
		goto bE
	}
	bt = aW
bF:
	kQ = m.G1
	if kQ == 0 {
		goto bG
	}
	gZ = eb
	g0 = ec
bH:
	ee = gZ
	ef = bs
	eg = bt
	eh = g0
	ei = d7
	cu = d8
bI:
	kR = m.G1
	if kR == 0 {
		goto bJ
	}
	g1 = ee
	aX = ef
	aY = eg
	af = eh
	Z = ei
	bu = cu
bK:
	kS = m.G1
	if kS != 0 {
		goto bL
	}
	cv = base.B2i32(aY == 0)
bM:
	kT = m.G1
	if kT == 0 {
		goto bN
	}
	cw = cv
bO:
	kU = m.G1
	if kU == 0 {
		goto bP
	}
	cx = cw
bQ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(f == 30) != 0 {
		goto bR
	}
	aZ = aX
bS:
	kY = m.G1
	if kY == 0 {
		goto bT
	}
	el = cx
	ab = aY
	em = bu
bU:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 31) != 0 {
		goto bV
	}
	a0 = aZ
bW:
	k2 = m.G1
	if k2 == 0 {
		goto bX
	}
	cy = el
	eo = em
bY:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 32) != 0 {
		goto bZ
	}
	a1 = a0
b0:
	k6 = m.G1
	if k6 == 0 {
		goto b1
	}
	eq = cy
	er = eo
b2:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(f == 33) != 0 {
		goto b3
	}
	bv = a1
b4:
	la = m.G1
	if la == 0 {
		goto b5
	}
	g9 = eq
	ha = er
b6:
	et = g9
	eu = bv
	ev = ab
	ew = ha
b7:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 34) != 0 {
		goto b8
	}
	a2 = ev
b9:
	le = m.G1
	if le == 0 {
		goto ca
	}
	he = et
	cz = eu
	cA = a2
	ez = ew
cb:
	lf = m.G1
	if lf != 0 {
		goto cc
	}
	cB = base.B2i32(G == 0)
cd:
	lg = m.G1
	if lg == 0 {
		goto ce
	}
	cC = cB
	bw = ez
cf:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(f == 35) != 0 {
		goto cg
	}
	a3 = cz
ch:
	lk = m.G1
	if lk == 0 {
		goto ci
	}
	cD = cC
	a4 = cA
	cE = af
cj:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 36) != 0 {
		goto ck
	}
	a5 = a3
cl:
	lo = m.G1
	if lo == 0 {
		goto cm
	}
	hk = cD
	bx = a5
	cF = a4
	eD = cE
	cG = bw
cn:
	lp = m.G1
	lq = m.G1
	if lq != 0 {
		goto co
	}
	by = base.B2i32(bx == 0)
cp:
	if by != 0 {
		goto cq
	}
	hl = 1
cr:
	if hl != 0 {
		goto cs
	}
	hr = by
	hs = bx
	ht = cF
	hu = cG
ct:
	lv = m.G1
	if lv == 0 {
		goto cu
	}
	hx = hr
	hy = J
cv:
	cH = hx
	bA = hs
	bB = ht
	at = eD
	au = Z
	av = hu
	aj = hy
	ak = K
b:
	lw = m.G1
	if lw != 0 {
		goto cw
	}
	cI = ak | 1
cx:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(f == 38) != 0 {
		goto cy
	}
	a6 = bA
cz:
	lA = m.G1
	if lA == 0 {
		goto cA
	}
	eI = cI
	W = bB
	eJ = c
cB:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(f == 39) != 0 {
		goto cC
	}
	a7 = eJ
cD:
	lE = m.G1
	if lE == 0 {
		goto cE
	}
	cJ = eI
	eL = a6
cF:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(f == 40) != 0 {
		goto cG
	}
	a8 = a7
cH:
	lI = m.G1
	if lI == 0 {
		goto cI
	}
	eN = cJ
	cK = eL
	bC = a8
cJ:
	lK = m.G1
	if lK == 0 {
		goto cK
	}
	cL = eN
cL:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(f == 41) != 0 {
		goto cM
	}
	bD = C
cN:
	lO = m.G1
	if lO == 0 {
		goto cO
	}
	hI = cK
cP:
	hJ = cL
	hK = bD
	hL = hI
cQ:
	lP = m.G1
	if lP == 0 {
		goto cR
	}
cS:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(f == 42) != 0 {
		goto cT
	}
	bE = d
cU:
	lT = m.G1
	if lT == 0 {
		goto cV
	}
cW:
	m.StepsLeft = b
	return
d:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 96
	hU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(P)))
	hW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(P)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+32))
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(P)+52))
	h8 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(P)+60))
	ia = *(*int32)(unsafe.Add(a, uint32(P)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(P)+68))
	ic = *(*int32)(unsafe.Add(a, uint32(P)+72))
	id = *(*int32)(unsafe.Add(a, uint32(P)+76))
	ie = *(*int32)(unsafe.Add(a, uint32(P)+80))
	ig = *(*int32)(unsafe.Add(a, uint32(P)+84))
	ih = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ii = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ij = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = hV
	U = ij
	aF = hW
	aG = hX
	O = hY
	cM = hZ
	ac = h0
	c = h1
	a9 = h2
	R = h3
	bF = h4
	eP = h5
	eQ = h6
	bG = h7
	eR = h8
	eS = h9
	ad = ia
	ag = ib
	bH = ic
	al = id
	am = ie
	bI = ig
	an = ih
	ah = ii
	goto e
a:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = A
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cM
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+92)) = z
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 96
	m.StepsLeft = b
	return
f:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	f = iq
	goto g
h:
	eT = m.G0
	eU = eT - 288
	m.G0 = eU
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	it = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e = eU
	D = it
	E = is
	bJ = eT
	goto i
j:
	eV = iu
	goto k
l:
	iv = m.G1
	eW = 0
	if base.B2i32(iv == eW)|base.B2i32(f == eW) != 0 {
		goto cX
	}
	ba = bG
cY:
	iy = m.G1
	if iy == 0 {
		goto cZ
	}
	eY = bF
	eZ = bJ
	e0 = bH
c0:
	aw = eY
	ao = ba
	cQ = eZ
	ax = e0
	goto m
cX:
	cN = 0
	m.StepsLeft = b - 1
	iw = Fn3465(m, d, E, D, 17, cN, cN)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		h = U
		i = aF
		j = aG
		k = O
		l = ac
		n = c
		o = R
		p = bF
		q = bG
		r = bJ
		s = ad
		t = ag
		u = bH
		v = al
		w = am
		x = bI
		y = an
		z = ah
		A = cN
		goto a
	}
	ba = iw
	goto cY
cZ:
	cO = c + 12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = cP
	*(*int32)(unsafe.Add(a, uint32(cO))) = ba
	eX = cP + 4
	*(*int32)(unsafe.Add(a, uint32(eX))) = ba
	eY = cP
	eZ = eX
	e0 = cO
	goto c0
n:
	m.StepsLeft = b - 1
	Fn3492(m, d, aF, c, 0, R)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	iA = m.G1
	if iA == e1 {
		h = U
		i = aF
		j = aG
		k = O
		l = ac
		n = c
		o = R
		p = aw
		q = ao
		r = cQ
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = bI
		y = an
		z = ah
		A = e1
		goto a
	}
	goto o
p:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if iC == 133 {
		goto c1
	}
	e2 = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = e2
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = e3
	bK = e + 280
	ap = e + 284
	g = base.B2i32(O != e3)
	goto q
c1:
	e2 = 4
	goto c2
r:
	m.StepsLeft = b - 1
	iE = Fn3636(m, aG, O, ap, bK, d, c, R, ac)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		h = U
		i = bK
		j = aG
		k = O
		l = ac
		n = c
		o = R
		p = aw
		q = ao
		r = ap
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 2
		goto a
	}
	ae = iE
	goto s
t:
	if O == 0 {
		goto c3
	}
c4:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+284)))
	e5 = base.B2i32(e4&64 == 0)
	if e4&64 == 0 {
		c0 = e5
		c1 = ac
		bO = ao
		bP = ap
		goto c
	}
	bL = e5
	bM = 36
	goto u
c3:
	iH = base.B2i32(ae <= 0)
	if ae <= 0 {
		c0 = iH
		c1 = ac
		bO = ao
		bP = ap
		goto c
	}
	goto c4
v:
	e6 = iI
	goto w
x:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 3) != 0 {
		goto c5
	}
	aH = bL
c6:
	iM = m.G1
	if iM == 0 {
		goto c7
	}
	bb = bM
	cT = ao
	cU = ap
c8:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 4) != 0 {
		goto c9
	}
	bc = aH
da:
	iQ = m.G1
	if iQ != 0 {
		goto db
	}
	fa = bc + 8
	cV = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cV
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = bc
	fb = cV
	fc = fa
	fd = 39
dc:
	cW = bc
	bN = fd
	cX = fb
	cY = fc
	goto y
c5:
	e7 = 0
	m.StepsLeft = b - 1
	iK = Fn3465(m, d, E, D, 40, e7, e7)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		h = U
		i = ae
		j = bL
		k = O
		l = bM
		n = c
		o = R
		p = aw
		q = ao
		r = ap
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 3
		goto a
	}
	aH = iK
	goto c6
c7:
	cR = c + 12
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = cS
	*(*int32)(unsafe.Add(a, uint32(cR))) = aH
	e8 = cS + 4
	*(*int32)(unsafe.Add(a, uint32(e8))) = aH
	bb = cR
	cT = cS
	cU = e8
	goto c8
c9:
	e9 = 0
	m.StepsLeft = b - 1
	iO = Fn3465(m, d, E, D, 36, e9, e9)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		h = U
		i = ae
		j = aH
		k = O
		l = bb
		n = c
		o = R
		p = aw
		q = cT
		r = cU
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 4
		goto a
	}
	bc = iO
	goto da
db:
	fb = cT
	fc = cU
	fd = bb
	goto dc
z:
	fe = 0
	m.StepsLeft = b - 1
	iS = Fn3465(m, d, E, D, bN, fe, fe)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		h = U
		i = ae
		j = cW
		k = O
		l = bN
		n = c
		o = R
		p = aw
		q = cX
		r = cY
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 5
		goto a
	}
	bd = iS
	goto A
B:
	ff = bd + 8
	fg = c + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cZ
	*(*int32)(unsafe.Add(a, uint32(fg))) = bd
	fh = cZ + 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = bd
	fi = fh
	fj = cZ
	fk = ff
	goto C
D:
	fl = ae + 1
	fm = g + fl
	fn = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if c2 == fn {
		goto dd
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = fo + fm
	fp = fo
de:
	fq = 1
	fr = c3 << (uint(fq) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = fr | fq
	bQ = e + 272
	c4 = c3
	be = fn
	F = c2
	B = fl
	G = fp
	H = fr
	goto E
dd:
	c3 = fm
	fp = 0
	goto de
F:
	fs = 1
	m.StepsLeft = b - 1
	iX = Fn3468(m, d, E, D, 41, fs, bQ)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == fs {
		h = U
		i = ae
		j = bQ
		k = O
		l = c4
		n = c
		o = R
		p = be
		q = bO
		r = bP
		s = ad
		t = ag
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ah
		A = 6
		goto a
	}
	aI = iX
	goto G
H:
	c5 = c + 12
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = ft
	*(*int32)(unsafe.Add(a, uint32(c5))) = aI
	fu = ft + 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = aI
	bR = 1
	fv = *(*int32)(unsafe.Add(a, uint32(e)+284))
	fw = fv << (uint(bR) % 32)
	bS = fw&-12290 | bR
	bf = c5
	S = fv
	c6 = fu
	J = ae<<(uint(bR)%32) | bR
	K = fw
	goto I
J:
	m.StepsLeft = b - 1
	i1 = Fn3502(m, d, E, D, 145, J, 0, bS, F)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		h = U
		i = bS
		j = aI
		k = O
		l = bf
		n = c
		o = R
		p = be
		q = S
		r = c6
		s = ad
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 7
		goto a
	}
	bg = i1
	goto K
L:
	fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = fx
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	fy = 4
	*(*int32)(unsafe.Add(a, uint32(fx+fy))) = bg
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if i4&fy != 0 {
		goto df
	}
	c7 = be
dg:
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+32)))
	fz = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	fA = fz + 36
	fB = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	c9 = base.B2i32(uint32(fB) < uint32(fA))
	bT = fz
	aJ = fB
	bU = c7
	da = fA
	bh = c8
	goto M
df:
	i5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c7 = i5
	goto dg
N:
	if c9 == 0 {
		goto dh
	}
	if uint32(aJ) <= 35 {
		goto di
	}
	dc = aJ
dj:
	bV = dc + 12
	bW = dc
	goto O
dh:
	bX = bh
	bY = bT
	fH = aJ
	goto T
di:
	db = aJ
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = db << 1
	if uint32(db) < 18 {
		db = fC
		goto dk
	}
	dc = fC
	goto dj
P:
	fD = 1
	m.StepsLeft = b - 1
	i8 = Fn2766(m, bV, fD)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == fD {
		h = U
		i = bV
		j = bT
		k = O
		l = bW
		n = c
		o = R
		p = bU
		q = S
		r = da
		s = bh
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 8
		goto a
	}
	ay = i8
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(bh))) = ay
	*(*int32)(unsafe.Add(a, uint32(bU+32))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = bW
	fE = ay + 4
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(fE))) = dd
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd
	fF = dd
	fG = fE
	goto S
U:
	fI = 4
	*(*int32)(unsafe.Add(a, uint32(bX+fI))) = bY + 36
	de = 0
	az = bX + bY
	*(*int32)(unsafe.Add(a, uint32(az+16))) = de
	fJ = 12
	fK = az + fJ
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	fM = d + fJ
	jc = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = jc + 56
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO + fL
	*(*int32)(unsafe.Add(a, uint32(az+40))) = de
	*(*int64)(unsafe.Add(a, uint32(az+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(az+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(az+24))) = fO
	fP = az + 44
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	je = jd & 240
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(je)
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if jf&fI != 0 {
		goto dl
	}
	df = de
dm:
	dg = *(*int32)(unsafe.Add(a, uint32(df+32)))
	fQ = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	dh = base.B2i32(uint32(fR) < uint32(fQ+36))
	C = fK
	aK = fR
	bZ = fQ
	aL = dg
	bi = df
	goto V
dl:
	jg = *(*int32)(unsafe.Add(a, uint32(fM)))
	df = jg
	goto dm
W:
	if dh == 0 {
		goto dn
	}
	if uint32(aK) <= 35 {
		goto do
	}
	dj = aK
dp:
	b0 = dj + 12
	b1 = dj
	goto X
dn:
	b2 = aL
	fZ = aK
	b3 = bZ
	f0 = aL
	goto ac
do:
	di = aK
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = di << 1
	if uint32(di) < 18 {
		di = fS
		goto dq
	}
	dj = fS
	goto dp
Y:
	fT = 1
	m.StepsLeft = b - 1
	jj = Fn2766(m, b0, fT)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == fT {
		h = U
		i = b0
		j = C
		k = O
		l = b1
		n = c
		o = R
		p = bZ
		q = S
		r = aL
		s = bi
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 9
		goto a
	}
	aA = jj
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aA
	*(*int32)(unsafe.Add(a, uint32(bi+32))) = aA
	fU = aA + 8
	*(*int32)(unsafe.Add(a, uint32(fU))) = b1
	fV = aA + 4
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(fV))) = dk
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	fW = fV
	fX = dk
	fY = fU
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = b3 + 36
	aB = b2 + b3
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(aB+16))) = f1
	f2 = 12
	f3 = aB + f2
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	jn = *(*int32)(unsafe.Add(a, uint32(d+f2)))
	f5 = jn + 56
	dl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = dl + f4
	*(*int32)(unsafe.Add(a, uint32(aB+40))) = f1
	*(*int64)(unsafe.Add(a, uint32(aB+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(aB+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(aB+24))) = dl
	dm = aB + 44
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	f6 = jo & 240
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(f6)
	I = f3
	dn = dm
	do = dl
	dp = f6
	goto ae
af:
	f7 = 0
	m.StepsLeft = b - 1
	jq = Fn3465(m, d, E, D, 40, f7, f7)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		h = U
		i = I
		j = C
		k = O
		l = dn
		n = c
		o = R
		p = do
		q = S
		r = dp
		s = bi
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 10
		goto a
	}
	bj = jq
	goto ag
ah:
	dq = c + 12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = dr
	*(*int32)(unsafe.Add(a, uint32(dq))) = bj
	*(*int32)(unsafe.Add(a, uint32(dr+4))) = bj
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = C
	f9 = 72
	if f8 == f9 {
		goto dr
	}
	ga = f9
ds:
	b4 = e + 256
	X = dq
	ds = f8
	L = ga
	dt = dr
	goto ai
dr:
	ga = 73
	goto ds
aj:
	gb = 1
	m.StepsLeft = b - 1
	ju = Fn3468(m, d, E, D, L, gb, b4)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == gb {
		h = b4
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = ds
		q = S
		r = L
		s = dt
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 11
		goto a
	}
	bk = ju
	goto ak
al:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = du
	*(*int32)(unsafe.Add(a, uint32(X))) = bk
	*(*int32)(unsafe.Add(a, uint32(du+4))) = bk
	dv = C + 28
	jx = *(*int32)(unsafe.Add(a, uint32(dv)))
	gc = jx + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = gc
	dw = gc
	dx = dv
	dy = du
	goto am
an:
	gd = 0
	m.StepsLeft = b - 1
	jz = Fn3465(m, d, E, D, 39, gd, gd)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		h = dw
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = dx
		q = S
		r = L
		s = dy
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 12
		goto a
	}
	aq = jz
	goto ao
ap:
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = dz
	*(*int32)(unsafe.Add(a, uint32(X))) = aq
	ge = dz + 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = aq
	b5 = ge
	N = dz
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3492(m, d, cM, c, 0, R)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		h = b5
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = aq
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 13
		goto a
	}
	goto as
at:
	if a9 != 0 {
		gj = b5
		b7 = R
		bm = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = H + 3
	b6 = e + 240
	goto au
av:
	gf = 1
	m.StepsLeft = b - 1
	jG = Fn3468(m, d, E, D, 45, gf, b6)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == gf {
		h = b6
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = aq
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 14
		goto a
	}
	bl = jG
	goto aw
ax:
	dA = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = dA
	*(*int32)(unsafe.Add(a, uint32(X))) = bl
	gg = dA + 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = bl
	gh = gg
	gi = dA
	goto ay
aA:
	b8 = base.B2i32(S&1 == 0)
	aM = S & 64
	goto aB
aC:
	if b8 != 0 {
		g1 = b8
		aX = O
		aY = aM
		af = b7
		Z = bm
		bu = S
		goto bK
	}
	b9 = base.B2i32(aM == 0)
	goto aD
aE:
	if b9 != 0 {
		gu = b9
		V = O
		cg = aM
		ch = b7
		ci = bm
		aa = S
		goto a2
	}
	if O != 0 {
		goto dt
	}
	dB = 5
du:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dB
	ca = e + 224
	ai = dB
	goto aF
dt:
	dB = 7
	goto du
aG:
	gk = 1
	m.StepsLeft = b - 1
	jN = Fn3468(m, d, E, D, 44, gk, ca)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == gk {
		h = ca
		i = I
		j = C
		k = O
		l = aM
		n = c
		o = ai
		p = bm
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 15
		goto a
	}
	aC = jN
	goto aH
aI:
	dC = c + 12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = dD
	*(*int32)(unsafe.Add(a, uint32(dC))) = aC
	*(*int32)(unsafe.Add(a, uint32(dD+4))) = aC
	cb = S & 4096
	Y = dC
	cc = dD
	goto aJ
aK:
	if cb != 0 {
		dF = cb
		dG = aC
		dH = cc
		aN = S
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 6
	cd = e + 208
	goto aL
aM:
	gl = 1
	m.StepsLeft = b - 1
	jS = Fn3468(m, d, E, D, 35, gl, cd)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == gl {
		h = cd
		i = I
		j = C
		k = aC
		l = Y
		n = c
		o = ai
		p = cc
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 16
		goto a
	}
	bn = jS
	goto aN
aO:
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(bn+8))) = dE
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	gm = dE + 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = bn
	gn = gm
	gp = dE
	gq = S | 4096
	goto aP
aR:
	gr = 0
	m.StepsLeft = b - 1
	jW = Fn3465(m, d, E, D, 42, gr, gr)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = dF
		i = I
		j = C
		k = dG
		l = Y
		n = c
		o = ai
		p = dH
		q = aN
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 17
		goto a
	}
	aO = jW
	goto aS
aT:
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 3
	ce = e + 192
	dJ = dI
	goto aU
aV:
	gs = 1
	m.StepsLeft = b - 1
	j0 = Fn3468(m, d, E, D, 34, gs, ce)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == gs {
		h = ce
		i = I
		j = C
		k = aO
		l = Y
		n = c
		o = ai
		p = dJ
		q = aN
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 18
		goto a
	}
	aD = j0
	goto aW
aX:
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = dK
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD
	*(*int32)(unsafe.Add(a, uint32(dK+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = ai
	bo = e + 176
	cf = dK
	goto aY
aZ:
	gt = 1
	m.StepsLeft = b - 1
	j4 = Fn3468(m, d, E, D, 45, gt, bo)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == gt {
		h = bo
		i = I
		j = C
		k = aD
		l = Y
		n = c
		o = ai
		p = cf
		q = aN
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 19
		goto a
	}
	dL = j4
	goto a0
a3:
	cj = gu
	goto a4
a5:
	if cj != 0 {
		gD = cj
		cl = cg
		cm = ch
		cn = ci
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 7
	ck = e + 160
	goto a6
a7:
	gv = 1
	m.StepsLeft = b - 1
	ka = Fn3468(m, d, E, D, 41, gv, ck)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == gv {
		h = ck
		i = I
		j = C
		k = V
		l = cg
		n = c
		o = ch
		p = ci
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 20
		goto a
	}
	aP = ka
	goto a8
a9:
	dM = c + 12
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = dN
	*(*int32)(unsafe.Add(a, uint32(dM))) = aP
	gw = dN + 4
	*(*int32)(unsafe.Add(a, uint32(gw))) = aP
	dO = gw
	ar = dM
	dP = dN
	goto ba
bb:
	gx = 0
	m.StepsLeft = b - 1
	ke = Fn3465(m, d, E, D, 42, gx, gx)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		h = dO
		i = I
		j = C
		k = V
		l = ar
		n = c
		o = aP
		p = dP
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 21
		goto a
	}
	aQ = ke
	goto bc
bd:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = dQ
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ
	gy = dQ + 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = aQ
	dR = gy
	dS = dQ
	goto be
bf:
	gz = 0
	m.StepsLeft = b - 1
	ki = Fn3465(m, d, E, D, 39, gz, gz)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		h = dR
		i = I
		j = C
		k = V
		l = ar
		n = c
		o = aQ
		p = dS
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 22
		goto a
	}
	bp = ki
	goto bg
bh:
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bp+8))) = dT
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp
	gA = dT + 4
	*(*int32)(unsafe.Add(a, uint32(gA))) = bp
	gB = gA
	gC = dT
	goto bi
bk:
	bq = gD
	goto bl
bm:
	gE = kl
	goto bn
bo:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(f == 23) != 0 {
		goto dv
	}
	aR = cm
dw:
	kq = m.G1
	if kq == 0 {
		goto dx
	}
	co = bq
	as = cl
	dW = cn
dy:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 24) != 0 {
		goto dz
	}
	aS = aR
dA:
	ku = m.G1
	if ku == 0 {
		goto dB
	}
	dY = co
	dZ = dW
dC:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 25) != 0 {
		goto dD
	}
	br = aS
dE:
	ky = m.G1
	if ky != 0 {
		goto dF
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(br+8))) = d0
	*(*int32)(unsafe.Add(a, uint32(as))) = br
	gJ = d0 + 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = br
	gK = gJ
	gL = d0
	gM = aa | 4096
dG:
	gN = gK
	d1 = as
	d2 = br
	d3 = gL
	aT = gM
	goto bp
dv:
	gF = 0
	m.StepsLeft = b - 1
	ko = Fn3465(m, d, E, D, 42, gF, gF)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		h = bq
		i = I
		j = C
		k = V
		l = cl
		n = c
		o = cm
		p = cn
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 23
		goto a
	}
	aR = ko
	goto dw
dx:
	dU = c + 12
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = dV
	*(*int32)(unsafe.Add(a, uint32(dU))) = aR
	*(*int32)(unsafe.Add(a, uint32(dV+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 6
	co = e + 144
	as = dU
	dW = dV
	goto dy
dz:
	gG = 1
	m.StepsLeft = b - 1
	ks = Fn3468(m, d, E, D, 35, gG, co)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == gG {
		h = co
		i = I
		j = C
		k = V
		l = as
		n = c
		o = aR
		p = dW
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 24
		goto a
	}
	aS = ks
	goto dA
dB:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = dX
	*(*int32)(unsafe.Add(a, uint32(as))) = aS
	gH = dX + 4
	*(*int32)(unsafe.Add(a, uint32(gH))) = aS
	dY = gH
	dZ = dX
	goto dC
dD:
	gI = 0
	m.StepsLeft = b - 1
	kw = Fn3465(m, d, E, D, 42, gI, gI)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		h = dY
		i = I
		j = C
		k = V
		l = as
		n = c
		o = aS
		p = dZ
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 25
		goto a
	}
	br = kw
	goto dE
dF:
	gK = dY
	gL = dZ
	gM = aa
	goto dG
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 3
	cp = e + 128
	goto br
bs:
	gO = 1
	m.StepsLeft = b - 1
	kB = Fn3468(m, d, E, D, 34, gO, cp)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == gO {
		h = cp
		i = I
		j = C
		k = V
		l = d1
		n = c
		o = d2
		p = d3
		q = aT
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 26
		goto a
	}
	aE = kB
	goto bt
bu:
	cq = c + 12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = cr
	*(*int32)(unsafe.Add(a, uint32(cq))) = aE
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = aE
	kE = base.B2i32(V == 0)
	if V == 0 {
		ee = kE
		ef = V
		eg = cq
		eh = aE
		ei = cr
		cu = aT
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 7
	cs = e + 112
	aU = cq
	ct = cr
	goto bv
bw:
	gP = 1
	m.StepsLeft = b - 1
	kG = Fn3468(m, d, E, D, 45, gP, cs)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == gP {
		h = cs
		i = I
		j = C
		k = V
		l = aU
		n = c
		o = aE
		p = ct
		q = aT
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 27
		goto a
	}
	aV = kG
	goto bx
by:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = d4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	gQ = d4 + 4
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aV
	d5 = gQ
	d6 = d4
	goto bz
bA:
	gR = 0
	m.StepsLeft = b - 1
	kK = Fn3465(m, d, E, D, 39, gR, gR)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		h = d5
		i = I
		j = C
		k = aV
		l = aU
		n = c
		o = d6
		p = ct
		q = aT
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 28
		goto a
	}
	gS = kK
	goto bB
bC:
	d9 = c + 12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = ea
	*(*int32)(unsafe.Add(a, uint32(d9))) = aW
	gW = ea + 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = aW
	eb = gW
	bs = d9
	ec = ea
	goto bD
bE:
	gX = 0
	m.StepsLeft = b - 1
	kO = Fn3465(m, d, E, D, 39, gX, gX)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		h = eb
		i = I
		j = C
		k = bs
		l = aW
		n = c
		o = ec
		p = d7
		q = d8
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 29
		goto a
	}
	bt = kO
	goto bF
bG:
	ed = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt+8))) = ed
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	gY = ed + 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = bt
	gZ = gY
	g0 = ed
	goto bH
bJ:
	cH = ee
	bA = ef
	bB = eg
	at = eh
	au = ei
	av = cu
	aj = J
	ak = cu << 1
	goto b
bL:
	cv = g1
	goto bM
bN:
	if cv != 0 {
		he = cv
		cz = aX
		cA = aY
		ez = bu
		goto cb
	}
	cw = base.B2i32(aX == 0)
	goto bO
bP:
	if cw != 0 {
		et = cw
		eu = aX
		ev = aY
		ew = bu
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 5
	cx = e + 96
	goto bQ
bR:
	g2 = 1
	m.StepsLeft = b - 1
	kW = Fn3468(m, d, E, D, 44, g2, cx)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == g2 {
		h = cx
		i = I
		j = C
		k = aX
		l = aY
		n = c
		o = af
		p = Z
		q = bu
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 30
		goto a
	}
	aZ = kW
	goto bS
bT:
	ej = c + 12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej))) = aZ
	g3 = ek + 4
	*(*int32)(unsafe.Add(a, uint32(g3))) = aZ
	el = g3
	ab = ej
	em = ek
	goto bU
bV:
	g4 = 0
	m.StepsLeft = b - 1
	k0 = Fn3465(m, d, E, D, 42, g4, g4)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		h = el
		i = I
		j = C
		k = aZ
		l = ab
		n = c
		o = af
		p = Z
		q = em
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 31
		goto a
	}
	a0 = k0
	goto bW
bX:
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = en
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0
	*(*int32)(unsafe.Add(a, uint32(en+4))) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 7
	cy = e + 80
	eo = en
	goto bY
bZ:
	g5 = 1
	m.StepsLeft = b - 1
	k4 = Fn3468(m, d, E, D, 45, g5, cy)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == g5 {
		h = cy
		i = I
		j = C
		k = a0
		l = ab
		n = c
		o = af
		p = Z
		q = eo
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 32
		goto a
	}
	a1 = k4
	goto b0
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = ep
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1
	g6 = ep + 4
	*(*int32)(unsafe.Add(a, uint32(g6))) = a1
	eq = g6
	er = ep
	goto b2
b3:
	g7 = 0
	m.StepsLeft = b - 1
	k8 = Fn3465(m, d, E, D, 39, g7, g7)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		h = eq
		i = I
		j = C
		k = a1
		l = ab
		n = c
		o = af
		p = Z
		q = er
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 33
		goto a
	}
	bv = k8
	goto b4
b5:
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(bv+8))) = es
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv
	g8 = es + 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = bv
	g9 = g8
	ha = es
	goto b6
b8:
	hb = 0
	m.StepsLeft = b - 1
	lc = Fn3465(m, d, E, D, 42, hb, hb)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		h = et
		i = I
		j = C
		k = eu
		l = ev
		n = c
		o = af
		p = Z
		q = ew
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 34
		goto a
	}
	a2 = lc
	goto b9
ca:
	ex = c + 12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = ey
	*(*int32)(unsafe.Add(a, uint32(ex))) = a2
	*(*int32)(unsafe.Add(a, uint32(ey+4))) = a2
	hc = 1
	hd = B << (uint(hc) % 32)
	cH = hd
	bA = ex
	bB = a2
	at = af
	au = Z
	av = ey
	aj = hd | hc
	ak = K
	goto b
cc:
	cB = he
	goto cd
ce:
	if cB != 0 {
		hk = cB
		bx = cz
		cF = cA
		eD = af
		cG = ez
		goto cn
	}
	hf = (G + g) << 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = hf + 3
	cC = e - -64
	bw = hf
	goto cf
cg:
	hg = 1
	m.StepsLeft = b - 1
	li = Fn3468(m, d, E, D, 43, hg, cC)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == hg {
		h = cC
		i = I
		j = C
		k = cz
		l = cA
		n = c
		o = af
		p = Z
		q = bw
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 35
		goto a
	}
	a3 = li
	goto ch
ci:
	eA = c + 12
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = eB
	*(*int32)(unsafe.Add(a, uint32(eA))) = a3
	*(*int32)(unsafe.Add(a, uint32(eB+4))) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bw | 1
	cD = e + 48
	a4 = eA
	cE = eB
	goto cj
ck:
	hh = 1
	m.StepsLeft = b - 1
	lm = Fn3468(m, d, E, D, 43, hh, cD)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == hh {
		h = cD
		i = I
		j = C
		k = a3
		l = a4
		n = c
		o = cE
		p = Z
		q = bw
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 36
		goto a
	}
	a5 = lm
	goto cl
cm:
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5+8))) = eC
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(eC+4))) = a5
	hi = 1
	hj = B << (uint(hi) % 32)
	cH = hj
	bA = a5
	bB = a4
	at = cE
	au = Z
	av = eC
	aj = hj | hi
	ak = K
	goto b
co:
	by = hk
	goto cp
cq:
	hl = lp
	goto cr
cs:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(f == 37) != 0 {
		goto dH
	}
	bz = cF
dI:
	lu = m.G1
	if lu == 0 {
		goto dJ
	}
	ho = by
	hp = bx
	hq = cG
dK:
	hr = ho
	hs = hp
	ht = bz
	hu = hq
	goto ct
dH:
	hm = 0
	m.StepsLeft = b - 1
	ls = Fn3465(m, d, E, D, 42, hm, hm)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		h = by
		i = I
		j = C
		k = bx
		l = cF
		n = c
		o = eD
		p = Z
		q = cG
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 37
		goto a
	}
	bz = ls
	goto dI
dJ:
	eE = c + 12
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = eF
	*(*int32)(unsafe.Add(a, uint32(eE))) = bz
	hn = eF + 4
	*(*int32)(unsafe.Add(a, uint32(hn))) = bz
	ho = hn
	hp = eE
	hq = eF
	goto dK
cu:
	hv = 1
	hw = B << (uint(hv) % 32)
	hx = hw
	hy = hw | hv
	goto cv
cw:
	cI = cH
	goto cx
cy:
	m.StepsLeft = b - 1
	ly = Fn3502(m, d, E, D, 146, aj, 0, cI, F)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		h = cI
		i = I
		j = C
		k = bA
		l = bB
		n = c
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 38
		goto a
	}
	a6 = ly
	goto cz
cA:
	eG = c + 12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = eH
	*(*int32)(unsafe.Add(a, uint32(eG))) = a6
	hz = eH + 4
	*(*int32)(unsafe.Add(a, uint32(hz))) = a6
	eI = hz
	W = eG
	eJ = eH
	goto cB
cC:
	hA = 39
	hB = 0
	m.StepsLeft = b - 1
	lC = Fn3465(m, d, E, D, hA, hB, hB)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		h = eI
		i = I
		j = C
		k = a6
		l = W
		n = eJ
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = hA
		goto a
	}
	a7 = lC
	goto cD
cE:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = eK
	*(*int32)(unsafe.Add(a, uint32(W))) = a7
	*(*int32)(unsafe.Add(a, uint32(eK+4))) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	cJ = e + 32
	eL = eK
	goto cF
cG:
	hC = 1
	m.StepsLeft = b - 1
	lG = Fn3468(m, d, E, D, 71, hC, cJ)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == hC {
		h = cJ
		i = I
		j = C
		k = eL
		l = W
		n = a7
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 40
		goto a
	}
	a8 = lG
	goto cH
cI:
	hD = 8
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(a8+hD))) = hE
	hF = 4
	*(*int32)(unsafe.Add(a, uint32(hE+hF))) = a8
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(C+hD))) = a8
	eM = I + 28
	lJ = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = lJ + 1
	hG = a8 + hF
	*(*int32)(unsafe.Add(a, uint32(hG))) = C
	eN = hG
	cK = eM
	bC = H + 3
	goto cJ
cK:
	if a9 != 0 {
		hJ = eN
		hK = C
		hL = cK
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bC
	cL = e + 16
	goto cL
cM:
	hH = 1
	m.StepsLeft = b - 1
	lM = Fn3468(m, d, E, D, 45, hH, cL)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == hH {
		h = cL
		i = I
		j = C
		k = cK
		l = W
		n = bC
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 41
		goto a
	}
	bD = lM
	goto cN
cO:
	eO = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bD+8))) = eO
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	*(*int32)(unsafe.Add(a, uint32(eO+4))) = bD
	hI = eO
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	goto cS
cT:
	hM = 1
	m.StepsLeft = b - 1
	lR = Fn3468(m, d, E, D, 46, hM, e)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == hM {
		h = hJ
		i = I
		j = hK
		k = hL
		l = W
		n = bC
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 42
		goto a
	}
	bE = lR
	goto cU
cV:
	hN = 8
	hO = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bE+hN))) = hO
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(hO+hP))) = bE
	*(*int32)(unsafe.Add(a, uint32(W))) = I
	*(*int32)(unsafe.Add(a, uint32(I+hN))) = bE
	*(*int32)(unsafe.Add(a, uint32(bE+hP))) = I
	m.G0 = e + 288
	goto cW
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, kr, ks, kt, ku, kv, E, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, at, au, ad, bV, aX, fP, av, d1, aw, fQ, fR int32
	var fS, ax, ay, kK, kL, kM, kN, kO, kP, kQ, i, kR, kS, fT, fU, bW int32
	var c, aY, kT, d2, bX, bY, fV, fW, fX, fY, kU, fZ, bZ, d3, d4, d5 int32
	var d6, b0, b1, kV, f0, f1, kW, kX, aZ, kY, f2, f3, a0, d7, b2, b3 int32
	var b4, ae, a1, b5, kZ, d8, k0, k1, k2, k3, k4, f4, k5, k6, f5, f6 int32
	var k7, k8, k9, la, lb, lc, ld, f7, le, lf, f8, lg, f9, b6, a2, lh int32
	var li, ga, lj, lk, ll, lm, ln, lo, lp, lq, lr, gb, ls, lt, lu, gc int32
	var gd, lv, d9, lw, b7, b8, lx, az, ly, lz, lA, lB, lC, Q, lD, lE int32
	var lF, lG, lH, lI, lJ, lK, lL, a3, b9, ea, a4, ge, gf, gg, gh, gi int32
	var lM, lN, lO, lP, lQ, lR, lS, ca, lT, lU, eb, gj, lV, ec, lW, gk int32
	var ed, ee, cb, ef, eg, lX, gl, gm, lY, lZ, W, l5, l6, cc, l7, l8 int32
	var gn, l9, ma, mb, mc, md, me, mf, eh, ei, ej, mg, mh, mi, mj, mk int32
	var ml, R, mm, mn, mo, mp, mq, d, h, ek, el, a5, gp, em, en, eo int32
	var mr, ms, cd, gq, gr, gs, a6, mt, gt, a7, a8, mu, gu, mv, mw, mx int32
	var gv, gw, my, ep, eq, gx, er, mz, es, gy, gz, mA, gA, gB, gC, gD int32
	var f, g, y, e, et, D, C, ce, eu, O, cf, mB, ev, gE, mC, mD int32
	var mE, mF, mG, mH, mI, cg, gF, ch, ew, mJ, gG, mK, gH, ci, ex, ey int32
	var gI, mL, mM, mN, mO, mP, mQ, mR, cj, ez, gJ, gK, gL, mS, gM, eA int32
	var ck, gN, gO, eB, cl, S, X, mT, gP, eC, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, cm, m2, m3, m4, m5, m6, m7, m8, m9, gQ, gR, na, nb, gS int32
	var nc, nd, ne, nf, ng, nh, gT, ni, nj, nk, nl, nm, gU, nn, G, no int32
	var np, cn, gV, gW, aA, a9, nq, nr, co, ns, nt, nu, eD, nv, gX, nw int32
	var nx, cp, ba, ny, nz, nA, eE, nB, cq, nC, nD, nE, eF, nF, nG, gY int32
	var eG, gZ, g0, g1, g2, H, nH, g3, g4, g5, nI, g6, nJ, eH, cr, nK int32
	var cs, nL, nM, nN, nO, nP, ct, nQ, nR, nS, nT, bb, g7, g8, g9, nU int32
	var nV, nW, nX, nY, nZ, n0, eI, n1, n2, ha, n3, cu, cv, eJ, n4, hb int32
	var n5, n6, af, n7, eK, n8, eL, n9, oa, hc, ob, oc, od, oe, hd, he int32
	var hf, of, og, oh, oi, oj, ok, cw, ol, om, on, hg, oo, B, op, eM int32
	var oq, or, hh, hi, bc, Y, J, os, ot, ou, ov, ow, ox, cx, oy, cy int32
	var oz, hj, hk, hl, oA, oB, hm, oC, oD, hn, bd, be, cz, cA, oE, ho int32
	var oF, oG, eN, oH, hp, hq, bf, hr, oI, oJ, oK, cB, cC, cD, oL, hs int32
	var oM, oN, bg, oO, ht, hu, oP, oQ, cE, cF, eO, oR, hv, oS, oT, ag int32
	var oU, hw, hx, hy, hz, hA, oV, oW, hB, oX, oY, cG, cH, cI, eP, oZ int32
	var hC, hD, o0, o1, hE, hF, hG, aB, eQ, o2, eR, hH, hI, bh, eS, bi int32
	var o3, o4, o5, o6, bj, bk, cJ, o7, hJ, o8, o9, eT, pa, hK, eU, eV int32
	var eW, bl, eX, eY, pb, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, T int32
	var U, hV, A, z, ah, pc, hW, bm, cK, pd, aC, pe, pf, pg, hX, ph int32
	var pi, pj, cL, pk, pl, pm, bn, pn, hY, po, pp, pq, pr, ps, pt, pu int32
	var pv, eZ, pw, px, py, pz, pA, pB, pC, hZ, pD, pE, e0, h0, cM, pF int32
	var h1, pG, pH, h2, pI, pJ, pK, pL, pM, pN, h3, pO, pP, pQ, pR, pS int32
	var e1, pT, e2, pU, h4, cN, pV, h5, pW, pX, aD, pY, h6, h7, h8, cO int32
	var pZ, cP, p0, p1, p2, h9, ia, ib, Z, p3, cQ, e3, cR, cS, cT, p4 int32
	var ic, id, ie, p5, p6, ig, p7, p8, ih, bo, bp, cU, cV, p9, ii, qa int32
	var qb, e4, qc, ij, ik, bq, il, qd, qe, qf, cW, cX, cY, qg, im, qh int32
	var qi, br, qj, in, io, qk, ql, cZ, c0, e5, qm, ip, qn, qo, ai, qp int32
	var iq, ir, is, it, iu, qq, qr, iv, qs, qt, c1, c2, c3, e6, qu, iw int32
	var ix, qv, qw, iy, iz, iA, aE, e7, qx, iB, iC, iD, iE, bs, aF, bt int32
	var aG, qy, c4, qz, c5, qA, iF, iG, iH, qB, qC, iI, qD, qE, iJ, bu int32
	var bv, c6, c7, qF, iK, qG, qH, e8, qI, iL, iM, bw, iN, qJ, qK, qL int32
	var c8, c9, da, qM, iO, qN, qO, bx, qP, iP, iQ, qQ, qR, db, dc, e9 int32
	var qS, iR, qT, qU, aj, qV, iS, iT, iU, iV, iW, qW, qX, iX, qY, qZ int32
	var dd, de, df, fa, q0, iY, iZ, q1, q2, i0, i1, i2, by, i3, q3, i4 int32
	var i5, i6, i7, i8, i9, dg, ja, jb, q4, jc, jd, q5, je, dh, V, di int32
	var bz, q6, q7, dj, fb, jf, jg, q8, q9, jh, fc, fd, ji, ra, jj, jk int32
	var jl, bA, bB, aH, ak, rb, rc, dk, rd, re, rf, fe, rg, bC, ff, rh int32
	var dl, ri, rj, rk, dm, dn, do, dp, rl, jm, rm, rn, aI, ro, jn, jo int32
	var jp, aJ, aK, K, fg, bD, rp, bE, rq, rr, dq, rs, rt, ru, fh, rv int32
	var bF, fi, rw, rx, ry, dr, ds, dt, rz, jq, rA, rB, bG, rC, jr, js int32
	var rD, rE, du, bH, aL, aM, rF, bI, rG, jt, rH, rI, fj, rJ, fk, dv int32
	var rK, ju, rL, rM, jv, jw, bJ, rN, jx, jy, jz, fl, dw, dx, rO, rP int32
	var rQ, jA, rR, rS, rT, dy, dz, rU, jB, jC, rV, rW, bK, rX, jD, jE int32
	var jF, jG, jH, aN, aO, aP, aQ, aR, rY, jI, jJ, fm, fn, fo, fp, rZ int32
	var jK, r0, fq, jL, fr, jM, jN, jO, bL, al, P, am, dA, aS, an, r1 int32
	var dB, r2, jP, jQ, fs, r3, r4, jR, r5, jS, jT, bM, bN, dC, dD, dE int32
	var r6, jU, r7, r8, ft, r9, aa, jV, jW, jX, jY, sa, jZ, sb, j0, dF int32
	var aT, dG, fu, dH, sc, j1, sd, se, aU, sf, fv, fw, sg, sh, dI, bO int32
	var fx, ao, si, j2, sj, sk, ab, sl, j3, fy, sm, sn, so, sp, dJ, dK int32
	var dL, fz, sq, j4, j5, sr, ss, j6, j7, j8, j9, ka, kb, kc, aV, st int32
	var kd, ke, L, ap, I, fA, fB, fC, aq, ac, ar, as, su, sv, sw, dM int32
	var dN, dO, sx, kf, sy, sz, bP, sA, fD, sB, sC, dP, fE, dQ, sD, kg int32
	var sE, sF, bQ, sG, kh, sH, sI, dR, dS, dT, sJ, ki, sK, sL, bR, sM int32
	var fF, sN, sO, dU, fG, dV, sP, kj, kk, sQ, sR, kl, fH, fI, bS, km int32
	var kn, bT, fJ, aW, bU, fK, sS, fL, dW, ko, sT, fM, fN, sU, sV, fO int32
	var sW, kp, dX, dY, sX, kq, dZ, d0, sY, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, sZ, s0, s1, s2, s3, s4, F, s5, s6 int32
	var s7 int32
	_ = oa
	N = 0
	kr = m.G1
	if kr == 2 {
		goto y
	}
	at = l0
	au = l1
	ad = l2
	bV = l3
	aX = l4
	fP = N
	av = N
	d1 = N
	aw = N
	fQ = N
	fR = N
	fS = N
	ax = N
	ay = N
z:
	kK = m.G1
	if kK == 2 {
		goto A
	}
	i = N
B:
	kR = m.G1
	if kR == 0 {
		goto C
	}
	bW = fP
	c = fQ
	aY = fS
D:
	kT = m.G1
	if kT == 0 {
		goto E
	}
	bZ = ad
	d3 = bV
	d4 = aX
	d5 = bW
	d6 = d1
	b0 = fR
	b1 = aY
F:
	kV = m.G1
	f0 = 0
	if base.B2i32(kV == f0)|base.B2i32(i == f0) != 0 {
		goto G
	}
	aZ = at
H:
	kY = m.G1
	if kY == 0 {
		goto I
	}
	a0 = aZ
	d7 = bZ
	b2 = d3
	b3 = d4
	b4 = d5
	ae = d6
	a1 = b0
	b5 = b1
J:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(i == 1) != 0 {
		goto K
	}
	d9 = au
L:
	lw = m.G1
	if lw == 0 {
		goto M
	}
	b7 = d9
	b8 = d7
N:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	mq = m.G1
	if mq == 0 {
		goto Q
	}
	d = a0
	h = b7
	ek = b8
	el = b2
	a5 = b3
	gp = b4
	em = ae
	en = a1
	eo = b5
R:
	mr = m.G1
	ms = m.G1
	if ms != 0 {
		goto S
	}
	cd = base.B2i32(a5 == 0)
T:
	if cd != 0 {
		goto U
	}
	gq = 1
V:
	if gq != 0 {
		goto W
	}
	es = ek
	gy = en
	gz = eo
X:
	mA = m.G1
	if mA == 0 {
		goto Y
	}
	gB = a5
	gC = av
	gD = em
	f = ax
Z:
	g = es
	y = el
	e = gB
	et = cd
	D = gC
	C = gD
	ce = aw
	eu = gy
	O = gz
	cf = ay
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = m.G1
	if mB == 0 {
		goto aa
	}
	ch = et
	ew = eu
ab:
	mJ = m.G1
	if mJ == 0 {
		goto ac
	}
	eB = ch
	cl = ce
	S = ew
	X = cf
ad:
	mT = m.G1
	if mT|eB == 0 {
		goto ae
	}
	eC = eB
af:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
	G = eC
ah:
	no = m.G1
	np = m.G1
	if np != 0 {
		goto ai
	}
	cn = base.B2i32(S == 0)
aj:
	if cn != 0 {
		goto ak
	}
	gV = 1
al:
	if gV != 0 {
		goto am
	}
	g1 = cn
	g2 = S
	H = O
an:
	nH = m.G1
	if nH == 0 {
		goto ao
	}
	eH = g1
	cr = g2
ap:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	B = cr
ar:
	op = m.G1
	if op == 0 {
		goto as
	}
	bc = G
	Y = eH
	J = X
at:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
av:
	ou = m.G1
	if ou == 0 {
		goto aw
	}
ax:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(i == 10) != 0 {
		goto ay
	}
az:
	ox = m.G1
	if ox != 0 {
		goto aA
	}
	cx = base.B2i32(C == 0)
aB:
	oy = m.G1
	if oy == 0 {
		goto aC
	}
	cy = cx
aD:
	oz = m.G1
	if oz == 0 {
		goto aE
	}
	bd = cy
	be = D
	cz = C
	cA = Y
aF:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(i == 11) != 0 {
		goto aG
	}
	eN = cz
aH:
	oH = m.G1
	if oH == 0 {
		hF = bd
		hG = be
		aB = eN
		eQ = cA
		goto aI
	}
	hp = bd
	hq = be
	bf = eN
	hr = cA
aJ:
	oI = m.G1
	if oI == 0 {
		goto aK
	}
	cB = hp
	cC = hq
	cD = hr
aL:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(i == 12) != 0 {
		goto aM
	}
	bg = cC
aN:
	oO = m.G1
	if oO == 0 {
		goto aO
	}
	cE = cB
	cF = bg
	eO = cD
aP:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(i == 13) != 0 {
		goto aQ
	}
	ag = cF
aR:
	oU = m.G1
	if oU == 0 {
		goto aS
	}
	cG = cE
	cH = ag
	cI = bf
	eP = eO
aT:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(i == 14) != 0 {
		goto aU
	}
	hE = cI
aV:
	hF = cG
	hG = cH
	aB = hE
	eQ = eP
aI:
	o2 = m.G1
	if o2 == 0 {
		goto aW
	}
	hI = hF
	bh = hG
	eS = aB
	bi = eQ
aX:
	o3 = m.G1
	if o3 == 0 {
		goto aY
	}
	bj = hI
	bk = bh
	cJ = eS
aZ:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(i == 15) != 0 {
		goto a0
	}
	eT = cJ
a1:
	pa = m.G1
	if pa == 0 {
		fH = g
		fI = y
		bS = e
		km = bj
		kn = bk
		bT = eT
		fJ = bi
		aW = B
		bU = H
		fK = J
		goto a2
	}
	hK = bj
	eU = bk
	eV = eT
	eW = bi
	bl = B
	eX = H
	eY = J
a3:
	pb = m.G1
	if pb == 0 {
		goto a4
	}
	hM = hK
a5:
	hN = hM
	hO = eU
	hP = eV
	hQ = eW
	hR = bl
	hS = eX
	hT = eY
a6:
	hU = hN
	T = hO
	U = hP
	hV = hQ
	A = hR
	z = hS
	ah = hT
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = m.G1
	if pc == 0 {
		goto a8
	}
	bm = hU
	cK = hV
a9:
	pd = m.G1
	if pd == 0 {
		goto ba
	}
	aC = cK
bb:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(i == 16) != 0 {
		goto bc
	}
	hX = bm
bd:
	ph = m.G1
	if ph == 0 {
		goto be
	}
	cL = hX
bf:
	pk = m.G1
	if pk == 0 {
		goto bg
	}
	bn = cL
bh:
	pn = m.G1
	if bn != 0 {
		goto bi
	}
	hY = 1
bj:
	if hY != 0 {
		goto bk
	}
	cN = bn
bl:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(i == 18) != 0 {
		goto bm
	}
	aD = cN
bn:
	pY = m.G1
	if pY == 0 {
		goto bo
	}
	cO = aD
bp:
	pZ = m.G1
	if pZ != 0 {
		goto bq
	}
	cP = c + 256
br:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(i == 19) != 0 {
		goto bs
	}
	h9 = cO
bt:
	ia = h9
	ib = cP
	Z = ah
bu:
	p3 = m.G1
	if p3 == 0 {
		goto bv
	}
	cR = ia
	cS = T
	cT = ib
bw:
	p4 = m.G1
	if p4 == 0 {
		goto bx
	}
	bo = cR
	bp = cS
	cU = U
	cV = cT
by:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(i == 20) != 0 {
		goto bz
	}
	e4 = cU
bA:
	qc = m.G1
	if qc == 0 {
		iz = bo
		iA = bp
		aE = e4
		e7 = cV
		goto bB
	}
	ij = bo
	ik = bp
	bq = e4
	il = cV
bC:
	qd = m.G1
	if qd == 0 {
		goto bD
	}
	cW = ij
	cX = ik
	cY = il
bE:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(i == 21) != 0 {
		goto bF
	}
	br = cX
bG:
	qj = m.G1
	if qj == 0 {
		goto bH
	}
	cZ = cW
	c0 = br
	e5 = cY
bI:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(i == 22) != 0 {
		goto bJ
	}
	ai = c0
bK:
	qp = m.G1
	if qp == 0 {
		goto bL
	}
	c1 = cZ
	c2 = ai
	c3 = bq
	e6 = e5
bM:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(i == 23) != 0 {
		goto bN
	}
	iy = c3
bO:
	iz = c1
	iA = c2
	aE = iy
	e7 = e6
bB:
	qx = m.G1
	if qx == 0 {
		goto bP
	}
	iE = iz
	bs = iA
	aF = aE
	bt = e7
	aG = Z
bQ:
	qy = m.G1
	if qy != 0 {
		goto bR
	}
	c4 = base.B2i32(aF == 0)
bS:
	qz = m.G1
	if qz == 0 {
		goto bT
	}
	c5 = c4
bU:
	qA = m.G1
	if qA == 0 {
		goto bV
	}
	bu = c5
	bv = bs
	c6 = aF
	c7 = bt
bW:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(i == 24) != 0 {
		goto bX
	}
	e8 = c6
bY:
	qI = m.G1
	if qI == 0 {
		i1 = bu
		i2 = bv
		by = e8
		i3 = c7
		goto bZ
	}
	iL = bu
	iM = bv
	bw = e8
	iN = c7
b0:
	qJ = m.G1
	if qJ == 0 {
		goto b1
	}
	c8 = iL
	c9 = iM
	da = iN
b2:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(i == 25) != 0 {
		goto b3
	}
	bx = c9
b4:
	qP = m.G1
	if qP == 0 {
		goto b5
	}
	db = c8
	dc = bx
	e9 = da
b6:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(i == 26) != 0 {
		goto b7
	}
	aj = dc
b8:
	qV = m.G1
	if qV == 0 {
		goto b9
	}
	dd = db
	de = aj
	df = bw
	fa = e9
ca:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(i == 27) != 0 {
		goto cb
	}
	i0 = df
cc:
	i1 = dd
	i2 = de
	by = i0
	i3 = fa
bZ:
	q3 = m.G1
	if q3 == 0 {
		goto cd
	}
	i7 = i1
	i8 = i2
ce:
	i9 = i7
	dg = i8
	ja = by
	jb = i3
cf:
	q4 = m.G1
	if q4 == 0 {
		goto cg
	}
	dh = i9
	V = ja
	di = jb
	bz = aG
ch:
	q6 = m.G1
	if q6 == 0 {
		goto ci
	}
	bA = dh
	bB = dg
	aH = di
	ak = bz
cj:
	rb = m.G1
	if rb == 0 {
		goto ck
	}
	dk = bB
cl:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(i == 28) != 0 {
		goto cm
	}
	fe = bA
cn:
	rg = m.G1
	if rg == 0 {
		aN = fe
		aO = dk
		aP = V
		aQ = aH
		aR = ak
		goto b
	}
	bC = fe
	ff = dk
l:
	rh = m.G1
	if rh == 0 {
		goto co
	}
	dm = bC
	dn = ff
	do = V
	dp = aH
cp:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(i == 29) != 0 {
		goto cq
	}
	aI = do
cr:
	ro = m.G1
	if ro == 0 {
		goto cs
	}
	aJ = dm
	aK = dn
	K = aI
	fg = dp
	bD = ak
m:
	rp = m.G1
	if rp != 0 {
		goto ct
	}
	bE = base.B2i32(y == 0)
cu:
	rq = m.G1
	if rq == 0 {
		goto cv
	}
	dq = aK
cw:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(i == 30) != 0 {
		goto cx
	}
	fh = aJ
cy:
	rv = m.G1
	if rv == 0 {
		aN = fh
		aO = dq
		aP = K
		aQ = bE
		aR = bD
		goto b
	}
	bF = fh
	fi = dq
n:
	rw = m.G1
	if rw == 0 {
		goto cz
	}
	dr = fi
	ds = bE
	dt = bD
cA:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(i == 31) != 0 {
		goto cB
	}
	bG = dr
cC:
	rC = m.G1
	if rC == 0 {
		goto cD
	}
	du = bF
	bH = bG
	aL = ds
	aM = dt
cE:
	rF = m.G1
	if rF == 0 {
		goto cF
	}
	bI = du
cG:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(i == 32) != 0 {
		goto cH
	}
	fj = bH
cI:
	rJ = m.G1
	if rJ == 0 {
		jw = bI
		bJ = fj
		goto cJ
	}
	fk = bI
	dv = fj
cK:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(i == 33) != 0 {
		goto cL
	}
	jv = dv
cM:
	jw = fk
	bJ = jv
cJ:
	rN = m.G1
	if rN == 0 {
		goto cN
	}
	fl = jw
	dw = bJ
	dx = aL
cO:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(i == 34) != 0 {
		goto cP
	}
	jA = fl
cQ:
	rR = m.G1
	if rR == 0 {
		goto cR
	}
	dy = jA
	dz = K
cS:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(i == 35) != 0 {
		goto cT
	}
	bK = dz
cU:
	rX = m.G1
	if rX == 0 {
		goto cV
	}
	jG = dy
	jH = dx
cW:
	aN = jG
	aO = dw
	aP = bK
	aQ = jH
	aR = aM
b:
	rY = m.G1
	if rY != 0 {
		goto cX
	}
	jI = 0
cY:
	jJ = aN
	fm = aO
	fn = aQ
	fo = aR
	fp = jI
cZ:
	rZ = m.G1
	if rZ == 0 {
		goto c0
	}
	jM = jJ
	jN = A
	jO = z
c1:
	bL = jM
	al = fm
	P = fp
	am = fn
	dA = jN
	aS = jO
	an = fo
c2:
	r1 = m.G1
	if r1 == 0 {
		goto c3
	}
	dB = y
c4:
	r2 = m.G1
	if r2 == 0 {
		goto c5
	}
	bM = g
	bN = dB
	dC = e
	dD = dA
	dE = aS
c6:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(i == 36) != 0 {
		goto c7
	}
	ft = dE
c8:
	r9 = m.G1
	if r9 == 0 {
		j7 = bM
		j8 = bN
		j9 = dC
		ka = bL
		kb = al
		kc = dD
		aV = ft
		goto c9
	}
	aa = bM
	jV = bN
	jW = dC
	jX = dD
	jY = ft
da:
	sa = m.G1
	if sa == 0 {
		goto db
	}
	dF = jV
	aT = jW
	dG = bL
	fu = jX
	dH = jY
dc:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(i == 37) != 0 {
		goto dd
	}
	aU = dH
de:
	sf = m.G1
	if sf == 0 {
		goto df
	}
	dI = dF
	bO = dG
	fx = al
	ao = fu
dg:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(i == 38) != 0 {
		goto dh
	}
	ab = aU
di:
	sl = m.G1
	if sl == 0 {
		goto dj
	}
	dJ = aa
	dK = dI
	dL = aT
	fz = fx
dk:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(i == 39) != 0 {
		goto dl
	}
	j6 = ab
dm:
	j7 = dJ
	j8 = dK
	j9 = dL
	ka = bO
	kb = fz
	kc = ao
	aV = j6
c9:
	st = m.G1
	if st == 0 {
		goto dn
	}
	L = j7
	ap = j8
	I = j9
	fA = ka
	fB = kb
	fC = P
	aq = am
	ac = kc
	ar = aV
	as = an
o:
	su = m.G1
	if su == 0 {
		goto do
	}
	dM = fA
	dN = fB
	dO = fC
dp:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(i == 40) != 0 {
		goto dq
	}
	bP = dO
dr:
	sA = m.G1
	if sA == 0 {
		goto ds
	}
	dP = dM
	fE = dN
	dQ = bP
dt:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(i == 41) != 0 {
		goto du
	}
	bQ = dQ
dv:
	sG = m.G1
	if sG == 0 {
		goto dw
	}
	dR = dP
	dS = fE
	dT = bQ
dx:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(i == 42) != 0 {
		goto dy
	}
	bR = dT
dz:
	sM = m.G1
	if sM == 0 {
		goto dA
	}
	dU = dR
	fG = dS
	dV = bR
dB:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(i == 43) != 0 {
		goto dC
	}
	kl = dV
dD:
	fH = L
	fI = ap
	bS = I
	km = dU
	kn = fG
	bT = kl
	fJ = aq
	aW = ac
	bU = ar
	fK = as
a2:
	sS = m.G1
	if sS == 0 {
		goto dE
	}
	dW = km
	ko = kn
dF:
	sT = m.G1
	if sT == 0 {
		goto dG
	}
	fN = dW
dH:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(i == 44) != 0 {
		goto dI
	}
dJ:
	fO = fN
p:
	sW = m.G1
	if sW == 0 {
		goto dK
	}
dL:
	dX = c
	dY = bU
c:
	sX = m.G1
	if sX != 0 {
		goto dM
	}
	kq = 1
dN:
	dZ = dX
	d0 = kq
d:
	sY = m.G1
	if sY == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 56
	kv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(E)))
	kx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(E)+20))
	kB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	kC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	kD = *(*int32)(unsafe.Add(a, uint32(E)+32))
	kE = *(*int32)(unsafe.Add(a, uint32(E)+36))
	kF = *(*int32)(unsafe.Add(a, uint32(E)+40))
	kG = *(*int32)(unsafe.Add(a, uint32(E)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(E)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(E)+52))
	kJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = kw
	au = kJ
	ad = kx
	bV = ky
	aX = kz
	fP = kA
	av = kB
	d1 = kC
	aw = kD
	fQ = kE
	fR = kF
	fS = kG
	ax = kH
	ay = kI
	goto z
a:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = x
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = w
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 56
	m.StepsLeft = b
	return 0
A:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	i = kQ
	goto B
C:
	kS = m.G0
	fT = kS - 272
	m.G0 = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	bW = base.B2i32(fU == 0)
	c = fT
	aY = fU
	goto D
E:
	if bW != 0 {
		fV = bW
		fW = d1
		goto dP
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	bX = int32(uint32(d2)>>8) & 127
	bY = bX - 43
	switch bY {
	case 0:
		d = at
		h = au
		ek = ad
		el = bV
		a5 = aX
		gp = bY
		em = bX
		en = d2
		eo = aY
		goto R
	case 1:
		fV = bY
		fW = bX
	default:
		a0 = at
		d7 = ad
		b2 = bV
		b3 = aX
		b4 = bY
		ae = bX
		a1 = d2
		b5 = aY
		goto J
	}
dP:
	fX = 0
	if aX != 0 {
		dZ = c
		d0 = fX
		goto d
	}
	fY = ad + 20
	kU = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	bZ = fZ >> 15
	d3 = fY
	d4 = fZ
	d5 = fV
	d6 = fW
	b0 = kU
	b1 = fX
	goto F
G:
	f1 = 1
	m.StepsLeft = b - 1
	kW = Fn3468(m, at, bZ, b0, 37, f1, c)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == f1 {
		j = at
		k = au
		l = bZ
		n = d3
		o = d4
		p = d5
		q = av
		r = d6
		s = aw
		t = b0
		u = b1
		v = ax
		w = ay
		x = 0
		goto a
	}
	aZ = kW
	goto H
I:
	f2 = au + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = f3
	*(*int32)(unsafe.Add(a, uint32(f2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(f3+4))) = aZ
	dZ = c
	d0 = b1
	goto d
K:
	d8 = 0
	k0 = m.G1
	if k0 == 2 {
		goto dQ
	}
	f5 = d8
	f6 = d8
dR:
	k7 = m.G1
	if k7 == 2 {
		goto dS
	}
	f7 = d8
dT:
	le = m.G1
	if le == 0 {
		goto dU
	}
	b6 = f5
	a2 = f6
dV:
	lh = m.G1
	if lh == 0 {
		goto dW
	}
dX:
	li = m.G1
	ga = 0
	if base.B2i32(li == ga)|base.B2i32(f7 == ga) != 0 {
		goto dY
	}
dZ:
	lk = m.G1
	if lk == 0 {
		goto d0
	}
d1:
	ll = m.G1
	if ll == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gd = 1
	lv = m.G1
	if lv == gd {
		j = a0
		k = au
		l = d7
		n = b2
		o = b3
		p = b4
		q = av
		r = ae
		s = aw
		t = a1
		u = b5
		v = ax
		w = ay
		x = gd
		goto a
	}
	d9 = gc
	goto L
dQ:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 8
	k4 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = k6
	f6 = k5
	goto dR
d3:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = a2
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = b6
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 8
	gc = 0
	goto q
dS:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	f7 = ld
	goto dT
dU:
	lf = m.G0
	f8 = lf - 16
	m.G0 = f8
	if uint32(ae) <= 111 {
		goto d4
	}
	f9 = 0
d5:
	b6 = f9
	a2 = f8
	goto dV
d4:
	lg = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[91])))
	f9 = lg
	goto d5
dW:
	if b6 != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn2330(m, 16874491, a2)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto d3
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	m.G0 = a2 + 16
	gc = b6
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d9
	b7 = a1 >> 15
	b8 = c + 16
	goto N
O:
	az = 0
	ly = m.G1
	if ly == 2 {
		goto d6
	}
	a3 = a0
	b9 = b7
	ea = 16803328
	a4 = b8
	ge = az
	gf = az
	gg = az
	gh = az
	gi = az
d7:
	lM = m.G1
	if lM == 2 {
		goto d8
	}
	ca = az
d9:
	lT = m.G1
	if lT == 0 {
		goto ea
	}
	ed = ge
	ee = gf
	cb = gg
	ef = gh
	eg = gi
eb:
	lX = m.G1
	gl = 0
	if base.B2i32(lX == gl)|base.B2i32(ca == gl) != 0 {
		goto ec
	}
	W = a4
ed:
	l5 = m.G1
	if l5 == 0 {
		goto ee
	}
	cc = b9
ef:
	l7 = m.G1
	if l7 == 0 {
		goto eg
	}
eh:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(ca == 1) != 0 {
		goto ei
	}
e:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(ca == 2) != 0 {
		goto ej
	}
ek:
	mc = m.G1
	if mc == 0 {
		goto f
	}
el:
	md = m.G1
	if md == 0 {
		goto em
	}
f:
	mf = m.G1
	if mf == 0 {
		goto en
	}
r:
	mp = m.G1
	if mp == 1 {
		j = a0
		k = b7
		l = b8
		n = b2
		o = b3
		p = b4
		q = av
		r = ae
		s = aw
		t = a1
		u = b5
		v = ax
		w = ay
		x = 2
		goto a
	}
	goto P
d6:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 36
	lC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(Q)))
	lE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	lI = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	lJ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	lK = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	lL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a3 = lD
	b9 = lL
	ea = lE
	a4 = lF
	ge = lG
	gf = lH
	gg = lI
	gh = lJ
	gi = lK
	goto d7
g:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = ej
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a3
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = ef
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = eg
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 36
	goto r
d8:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	ca = lS
	goto d9
ea:
	lU = m.G0
	eb = lU - 16
	m.G0 = eb
	gj = a3 + 12
	lV = *(*int32)(unsafe.Add(a, uint32(gj)))
	ec = *(*int32)(unsafe.Add(a, uint32(lV)))
	m.StepsLeft = b - 1
	lW = Fn3669(m, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = a4
	if ec != 6 {
		goto eo
	}
	gk = 0
ep:
	ed = ec
	ee = eb
	cb = gj
	ef = gk
	eg = lW
	goto eb
eo:
	gk = ec
	goto ep
ec:
	gm = 0
	m.StepsLeft = b - 1
	lY = Fn2310(m, ef, eg, b9, -1, gm, ea, a4)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		eh = b9
		ei = a4
		ej = gm
		goto g
	}
	W = lY
	goto ed
ee:
	switch ed {
	case 0:
		goto el
	default:
		goto f
	case 2:
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = W
	cc = base.B2i32(W == 0)
	goto ef
eg:
	if cc != 0 {
		goto e
	}
	if W&3 != 0 {
		goto e
	}
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn2721(m, a3, W)
	a = m.M
	b = m.StepsLeft
	gn = 1
	l9 = m.G1
	if l9 == gn {
		eh = cc
		ei = W
		ej = gn
		goto g
	}
	goto e
ej:
	m.StepsLeft = b - 1
	Fn2466(m, W)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		eh = cc
		ei = W
		ej = 2
		goto g
	}
	goto ek
em:
	me = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 6
	goto f
en:
	m.G0 = ee + 16
	goto r
Q:
	dZ = c
	d0 = -1
	goto d
S:
	cd = gp
	goto T
U:
	gq = mr
	goto V
W:
	gr = ek
	gs = en
	a6 = eo
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = m.G1
	if mt == 0 {
		goto er
	}
	a7 = gr
	a8 = gs
es:
	mu = m.G1
	if a7 != 0 {
		goto et
	}
	gu = 1
eu:
	if gu != 0 {
		goto ev
	}
	gw = a7
ew:
	my = m.G1
	if my == 0 {
		goto ex
	}
	gx = gw
	er = a6
ey:
	mz = m.G1
	if mz == 0 {
		dX = c
		dY = er
		goto c
	}
	es = gx
	gy = a8
	gz = er
	goto X
er:
	gt = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	a7 = base.B2i32(gt == 0)
	a8 = gt
	goto es
et:
	gu = mu
	goto eu
ev:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(i == 3) != 0 {
		goto ez
	}
	gv = a7
eA:
	gw = gv
	goto ew
ez:
	m.StepsLeft = b - 1
	mw = Fn3475(m, d, h, a8, a5)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		j = d
		k = h
		l = a7
		n = el
		o = a5
		p = cd
		q = av
		r = em
		s = aw
		t = a8
		u = a6
		v = ax
		w = ay
		x = 3
		goto a
	}
	gv = mw
	goto eA
ex:
	ep = a6 + 32
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if eq != 0 {
		gr = ep
		gs = a8
		a6 = eq
		goto eq
	}
	gx = ep
	er = eq
	goto ey
Y:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = gA
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = c + 256
	gB = h + 12
	gC = 1
	gD = gA
	f = es + 20
	goto Z
aa:
	ev = 0
	gE = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if gE == ev {
		cg = ev
		goto h
	}
	mC = *(*int32)(unsafe.Add(a, uint32(gE)))
	switch int32(uint32(mC)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 51, 52:
		goto eB
	default:
		cg = ev
	}
h:
	gF = cg
eC:
	ch = base.B2i32(gF == 0)
	ew = 1
	goto ab
eB:
	mD = *(*int32)(unsafe.Add(a, uint32(O+32)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD+24)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	switch int32(uint32(mF)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		cg = 1
		goto h
	case 4, 51:
		goto eD
	default:
	}
	cg = 0
	goto h
eD:
	mG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG+76)))
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(mH))))
	gF = base.B2i32(mI&192 == 64)
	goto eC
ac:
	if ch != 0 {
		hN = ch
		hO = D
		hP = C
		hQ = ce
		hR = ew
		hS = O
		hT = cf
		goto a6
	}
	gG = 32
	mK = *(*int32)(unsafe.Add(a, uint32(O+gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(mK+gG)))
	if gH == 0 {
		goto eE
	}
	ci = gH
	ex = 1
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = 0
	gI = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	if gI == ey {
		cj = ey
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(gI)))
	switch int32(uint32(mL)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 51, 52:
		goto eG
	default:
		cj = ey
	}
i:
	ez = cj
eH:
	gJ = base.B2i32(ez == 0)
	if ez == 0 {
		eA = ex
		ck = gJ
		goto s
	}
	gK = ex + 1
	gL = 32
	mS = *(*int32)(unsafe.Add(a, uint32(ci+gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(mS+gL)))
	if gM != 0 {
		ci = gM
		ex = gK
		goto eF
	}
	eA = gK
	ck = gJ
s:
	gN = 0
	gO = base.B2i32(C != gN)
	eB = base.B2i32(ck|(gO|base.B2i32(D == gN)) != 1)
	cl = gO
	S = eA
	X = ck
	goto ad
eE:
	eA = 1
	ck = 0
	goto s
eG:
	mM = *(*int32)(unsafe.Add(a, uint32(ci+32)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+24)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	switch int32(uint32(mO)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		cj = 1
		goto i
	case 4, 51:
		goto eI
	default:
	}
	cj = 0
	goto i
eI:
	mP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+76)))
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(mQ))))
	ez = base.B2i32(mR&192 == 64)
	goto eH
ae:
	gP = base.B2i32(S < 2048)
	if S < 2048 {
		hK = gP
		eU = D
		eV = C
		eW = cl
		bl = S
		eX = O
		eY = X
		goto a3
	}
	eC = gP
	goto af
ag:
	mV = m.G1
	if mV == 2 {
		goto eJ
	}
	cm = S
eK:
	m2 = m.G1
	m3 = m.G1
	if m3 == 2 {
		goto eL
	}
	gQ = 0
eM:
	if base.B2i32(m2 == 0)|base.B2i32(gQ == 0) != 0 {
		goto eN
	}
	gS = cm
eO:
	nc = m.G1
	if nc == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	nn = m.G1
	if nn == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = eC
		q = D
		r = C
		s = cl
		t = S
		u = O
		v = f
		w = X
		x = 4
		goto a
	}
	G = gU
	goto ah
eJ:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	cm = m1
	goto eK
eQ:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = gR
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	gT = 4
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + gT
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = cm
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + gT
	gU = 0
	goto t
eL:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	gQ = m9
	goto eM
eN:
	gR = 0
	m.StepsLeft = b - 1
	na = Fn1386(m, gR, cm)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		goto eQ
	}
	gS = na
	goto eO
eP:
	gU = gS
	goto t
ai:
	cn = cl
	goto aj
ak:
	gV = no
	goto al
am:
	gW = cn
	aA = S
	a9 = O
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = m.G1
	if nq == 0 {
		goto eS
	}
	co = gW
eT:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(i == 5) != 0 {
		goto eU
	}
	eD = co
eV:
	nv = m.G1
	if nv == 0 {
		goto eW
	}
	cp = eD
	ba = a9
eX:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(i == 6) != 0 {
		goto eY
	}
	eE = cp
eZ:
	nB = m.G1
	if nB == 0 {
		goto e0
	}
	cq = eE
e1:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(i == 7) != 0 {
		goto e2
	}
	eF = cq
e3:
	nF = m.G1
	if nF == 0 {
		goto e4
	}
	gZ = aA
	g0 = ba
e5:
	g1 = eF
	g2 = gZ
	H = g0
	goto an
eS:
	nr = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	co = nr
	goto eT
eU:
	m.StepsLeft = b - 1
	nt = Fn3554(m, co, d)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = co
		t = aA
		u = a9
		v = f
		w = X
		x = 5
		goto a
	}
	eD = nt
	goto eV
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = eD
	gX = a9 + 32
	nw = *(*int32)(unsafe.Add(a, uint32(gX)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+24)))
	cp = nx
	ba = gX
	goto eX
eY:
	m.StepsLeft = b - 1
	nz = Fn3554(m, cp, d)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = cp
		t = aA
		u = ba
		v = f
		w = X
		x = 6
		goto a
	}
	eE = nz
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = eE
	cq = c + 248
	goto e1
e2:
	m.StepsLeft = b - 1
	nD = Fn1402(m, G, cq, 2)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = cq
		t = aA
		u = ba
		v = f
		w = X
		x = 7
		goto a
	}
	eF = nD
	goto e3
e4:
	nG = *(*int32)(unsafe.Add(a, uint32(ba)))
	gY = *(*int32)(unsafe.Add(a, uint32(nG+32)))
	eG = aA - 1
	if eG != 0 {
		gW = eF
		aA = eG
		a9 = gY
		goto eR
	}
	gZ = eG
	g0 = gY
	goto e5
ao:
	g3 = *(*int32)(unsafe.Add(a, uint32(G)))
	g4 = 0
	g5 = base.B2i32(g3&8192 == g4)
	if g5 == g4 {
		goto e6
	}
	nI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	g6 = nI
e7:
	nJ = base.I32_div_s(g6, int32(2))
	eH = g5
	cr = nJ
	goto ap
e6:
	g6 = int32(uint32(g3)>>15) & 127
	goto e7
aq:
	cs = 0
	nL = m.G1
	if nL == 2 {
		goto e8
	}
	bb = cr
	g7 = cs
	g8 = cs
	g9 = cs
e9:
	nU = m.G1
	if nU == 2 {
		goto fa
	}
	eI = cs
fb:
	n1 = m.G1
	if n1 == 0 {
		goto fc
	}
	cu = g7
	cv = g8
	eJ = g9
fd:
	n4 = m.G1
	hb = 0
	if base.B2i32(n4 == hb)|base.B2i32(eI == hb) != 0 {
		goto fe
	}
	af = cu
ff:
	n7 = m.G1
	if n7 == 0 {
		goto fg
	}
	eK = cv
fh:
	n8 = m.G1
	if n8 == 0 {
		goto fi
	}
	eL = eK
fj:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(eI == 1) != 0 {
		goto fk
	}
fl:
	oc = m.G1
	if oc == 0 {
		goto fm
	}
u:
	oe = m.G1
	if oe == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	oo = m.G1
	if oo == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = eH
		t = cr
		u = H
		v = f
		w = X
		x = 8
		goto a
	}
	B = hg
	goto ar
e8:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 16
	nP = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	nR = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	bb = nQ
	g7 = nT
	g8 = nR
	g9 = nS
	goto e9
w:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = hf
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bb
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = eJ
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 16
	hg = 0
	goto v
fa:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	eI = n0
	goto fb
fc:
	n2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if 4 < uint32(bb) {
		goto fo
	}
	ha = 48
fp:
	n3 = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = n3
	cv = n2
	eJ = ha
	goto fd
fo:
	ha = 44
	goto fp
fe:
	m.StepsLeft = b - 1
	n5 = Fn2662(m, cu, cv, 8, eJ)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		hd = cu
		he = cv
		hf = 0
		goto w
	}
	af = n5
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(af+8))) = 2
	eK = base.B2i32(uint32(bb) < 5)
	goto fh
fi:
	if eK != 0 {
		goto u
	}
	eL = af + 12
	goto fj
fk:
	m.StepsLeft = b - 1
	oa = Fn5172(m, eL, 17839016, bb)
	a = m.M
	b = m.StepsLeft
	hc = 1
	ob = m.G1
	if ob == hc {
		hd = af
		he = eL
		hf = hc
		goto w
	}
	goto fl
fm:
	od = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = od | 32768
	goto u
fn:
	hg = af
	goto v
as:
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if eM&8192 != 0 {
		goto fq
	}
	oq = *(*int32)(unsafe.Add(a, uint32(G+16)))
	or = *(*int32)(unsafe.Add(a, uint32(G+8)))
	hh = oq
	hi = or
fr:
	bc = hi
	Y = hh
	J = eM
	goto at
fq:
	hh = G + 8
	hi = int32(uint32(eM)>>15) & 127
	goto fr
au:
	m.StepsLeft = b - 1
	Fn2908(m, bc, Y, B)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bc
		q = D
		r = C
		s = Y
		t = B
		u = H
		v = f
		w = J
		x = 9
		goto a
	}
	goto av
aw:
	if B == 0 {
		goto x
	}
	if B&3 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
x:
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn6011(m, B)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bc
		q = D
		r = C
		s = Y
		t = B
		u = H
		v = f
		w = J
		x = 10
		goto a
	}
	goto az
aA:
	cx = bc
	goto aB
aC:
	if cx != 0 {
		hI = cx
		bh = D
		eS = C
		bi = Y
		goto aX
	}
	cy = base.B2i32(D == 0)
	goto aD
aE:
	if cy != 0 {
		hp = cy
		hq = D
		bf = C
		hr = Y
		goto aJ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if hj != 0 {
		goto fs
	}
	hm = Y
ft:
	oC = *(*int32)(unsafe.Add(a, uint32(f)))
	oD = *(*int32)(unsafe.Add(a, uint32(g)))
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = C<<(uint(hn)%32) | hn
	bd = oD >> 15
	be = oC
	cz = c + 240
	cA = hm
	goto aF
fs:
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	hl = hk + 4
	*(*int32)(unsafe.Add(a, uint32(hl))) = hj
	oA = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(oB+8))) = hk
	hm = hl
	goto ft
aG:
	ho = 1
	m.StepsLeft = b - 1
	oF = Fn3468(m, d, bd, be, 37, ho, cz)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == ho {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bd
		q = be
		r = cz
		s = cA
		t = B
		u = H
		v = f
		w = J
		x = 11
		goto a
	}
	eN = oF
	goto aH
aK:
	oJ = *(*int32)(unsafe.Add(a, uint32(f)))
	oK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 3
	cB = oK >> 15
	cC = oJ
	cD = c + 224
	goto aL
aM:
	hs = 1
	m.StepsLeft = b - 1
	oM = Fn3468(m, d, cB, cC, 20, hs, cD)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == hs {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cB
		q = cC
		r = bf
		s = cD
		t = B
		u = H
		v = f
		w = J
		x = 12
		goto a
	}
	bg = oM
	goto aN
aO:
	ht = bg + 8
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	*(*int32)(unsafe.Add(a, uint32(hu+4))) = bg
	oP = *(*int32)(unsafe.Add(a, uint32(g)))
	oQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = oP >> 15
	cF = oQ
	eO = ht
	goto aP
aQ:
	hv = 0
	m.StepsLeft = b - 1
	oS = Fn3465(m, d, cE, cF, 42, hv, hv)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cE
		q = cF
		r = bf
		s = eO
		t = B
		u = H
		v = f
		w = J
		x = 13
		goto a
	}
	ag = oS
	goto aR
aS:
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(hw+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = hw
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	hx = *(*int32)(unsafe.Add(a, uint32(c)+260))
	hy = 0
	hz = base.B2i32(hx == hy)
	if hz == hy {
		goto fu
	}
	hB = hz
fv:
	oX = *(*int32)(unsafe.Add(a, uint32(g)))
	oY = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = oX >> 15
	cH = oY
	cI = bf<<1 + 3
	eP = hB
	goto aT
fu:
	hA = ag + 4
	*(*int32)(unsafe.Add(a, uint32(hA))) = hx
	oV = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(oW+8))) = ag
	hB = hA
	goto fv
aU:
	hC = 0
	hD = 1
	m.StepsLeft = b - 1
	o0 = Fn3502(m, d, cG, cH, 166, cI, hC, hD, hC)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == hD {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cG
		q = cH
		r = cI
		s = eP
		t = B
		u = H
		v = f
		w = J
		x = 14
		goto a
	}
	hE = o0
	goto aV
aW:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(eR+4))) = aB
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = eR
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	hH = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = hH
	L = g
	ap = y
	I = e
	fA = hH
	fB = eR
	fC = aB
	aq = eQ
	ac = B
	ar = H
	as = J
	goto o
aY:
	o4 = base.B2i32(bh == 0)
	if bh == 0 {
		L = g
		ap = y
		I = e
		fA = o4
		fB = bh
		fC = eS
		aq = bi
		ac = B
		ar = H
		as = J
		goto o
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(f)))
	o6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = B
	bj = o6 >> 15
	bk = c + 208
	cJ = o5
	goto aZ
a0:
	hJ = 1
	m.StepsLeft = b - 1
	o8 = Fn3468(m, d, bj, cJ, 30, hJ, bk)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == hJ {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bj
		q = bk
		r = cJ
		s = bi
		t = B
		u = H
		v = f
		w = J
		x = 15
		goto a
	}
	eT = o8
	goto a1
a4:
	hL = base.B2i32(bl == 0)
	if bl == 0 {
		bL = hL
		al = eU
		P = eV
		am = eW
		dA = bl
		aS = eX
		an = eY
		goto c2
	}
	hM = hL
	goto a5
a8:
	hW = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bm = hW
	cK = base.B2i32(hW == 0)
	goto a9
ba:
	if cK != 0 {
		iE = bm
		bs = T
		aF = U
		bt = cK
		aG = ah
		goto bQ
	}
	aC = c + 256
	goto bb
bc:
	m.StepsLeft = b - 1
	pf = Fn3475(m, d, aC, bm, 0)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bm
		q = T
		r = U
		s = aC
		t = A
		u = z
		v = f
		w = ah
		x = 16
		goto a
	}
	hX = pf
	goto bd
be:
	pi = *(*int32)(unsafe.Add(a, uint32(z+32)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi+24)))
	cL = pj
	goto bf
bg:
	if cL != 0 {
		cO = cL
		goto bp
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl+52)))
	bn = pm
	goto bh
bi:
	hY = pn
	goto bj
bk:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(i == 17) != 0 {
		goto fw
	}
	e2 = bn
fx:
	pU = m.G1
	if pU != 0 {
		goto fy
	}
	h4 = e2 >> 1
fz:
	cN = h4
	goto bl
fw:
	pp = m.G1
	if pp == 2 {
		goto fA
	}
	eZ = d
fB:
	pw = m.G1
	if pw == 2 {
		goto fC
	}
	hZ = 0
fD:
	pD = m.G1
	if pD == 0 {
		goto fE
	}
	cM = eZ
fF:
	pF = m.G1
	h1 = 0
	if base.B2i32(pF == h1)|base.B2i32(hZ == h1) != 0 {
		goto fG
	}
	h2 = cM
fH:
	pI = m.G1
	if pI == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pT = m.G1
	if pT == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bn
		q = T
		r = U
		s = aC
		t = A
		u = z
		v = f
		w = ah
		x = 17
		goto a
	}
	e2 = e1
	goto fx
fA:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	eZ = pv
	goto fB
fJ:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = 0
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	h3 = 4
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + h3
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = cM
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + h3
	e1 = 0
	goto j
fC:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	hZ = pC
	goto fD
fE:
	pE = *(*int32)(unsafe.Add(a, uint32(eZ+8)))
	e0 = *(*int32)(unsafe.Add(a, uint32(pE - -64)))
	if !(0 <= e0+1073741824) {
		cM = e0
		goto fF
	}
	h0 = 1
	e1 = e0<<(uint(h0)%32) | h0
	goto j
fG:
	m.StepsLeft = b - 1
	pG = Fn1576(m, cM)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		goto fJ
	}
	h2 = pG
	goto fH
fI:
	e1 = h2
	goto j
fy:
	h4 = e2
	goto fz
bm:
	h5 = 0
	m.StepsLeft = b - 1
	pW = Fn3465(m, d, cN, -1, 17, h5, h5)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cN
		q = T
		r = U
		s = aC
		t = A
		u = z
		v = f
		w = ah
		x = 18
		goto a
	}
	aD = pW
	goto bn
bo:
	h6 = aD + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	h8 = h7 + 4
	*(*int32)(unsafe.Add(a, uint32(h8))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aD
	ia = aD
	ib = h8
	Z = h6
	goto bu
bq:
	cP = aC
	goto br
bs:
	m.StepsLeft = b - 1
	p1 = Fn3475(m, d, cP, cO, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cO
		q = T
		r = U
		s = cP
		t = A
		u = z
		v = f
		w = ah
		x = 19
		goto a
	}
	h9 = p1
	goto bt
bv:
	cQ = U + 2
	e3 = base.B2i32(256 <= cQ)
	if e3 != 0 {
		cR = cQ
		cS = base.B2i32(T == 0)
		cT = e3
		goto bw
	}
	jJ = cQ
	fm = T
	fn = e3
	fo = Z
	fp = cQ
	goto cZ
bx:
	if cS != 0 {
		ij = cR
		ik = cS
		bq = U
		il = cT
		goto bC
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if ic != 0 {
		goto fK
	}
	ig = cT
fL:
	p7 = *(*int32)(unsafe.Add(a, uint32(f)))
	p8 = *(*int32)(unsafe.Add(a, uint32(g)))
	ih = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cR<<(uint(ih)%32) | ih
	bo = p8 >> 15
	bp = c + 160
	cU = p7
	cV = ig
	goto by
fK:
	id = *(*int32)(unsafe.Add(a, uint32(e)))
	ie = id + 4
	*(*int32)(unsafe.Add(a, uint32(ie))) = ic
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(p6+8))) = id
	ig = ie
	goto fL
bz:
	ii = 1
	m.StepsLeft = b - 1
	qa = Fn3468(m, d, bo, cU, 37, ii, bp)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == ii {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bo
		q = bp
		r = cU
		s = cV
		t = A
		u = z
		v = f
		w = Z
		x = 20
		goto a
	}
	e4 = qa
	goto bA
bD:
	qe = *(*int32)(unsafe.Add(a, uint32(f)))
	qf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 3
	cW = qf >> 15
	cX = qe
	cY = c + 144
	goto bE
bF:
	im = 1
	m.StepsLeft = b - 1
	qh = Fn3468(m, d, cW, cX, 20, im, cY)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == im {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cW
		q = cX
		r = bq
		s = cY
		t = A
		u = z
		v = f
		w = Z
		x = 21
		goto a
	}
	br = qh
	goto bG
bH:
	in = br + 8
	io = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	*(*int32)(unsafe.Add(a, uint32(io+4))) = br
	qk = *(*int32)(unsafe.Add(a, uint32(g)))
	ql = *(*int32)(unsafe.Add(a, uint32(f)))
	cZ = qk >> 15
	c0 = ql
	e5 = in
	goto bI
bJ:
	ip = 0
	m.StepsLeft = b - 1
	qn = Fn3465(m, d, cZ, c0, 42, ip, ip)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cZ
		q = c0
		r = bq
		s = e5
		t = A
		u = z
		v = f
		w = Z
		x = 22
		goto a
	}
	ai = qn
	goto bK
bL:
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iq+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = iq
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	ir = *(*int32)(unsafe.Add(a, uint32(c)+260))
	is = 0
	it = base.B2i32(ir == is)
	if it == is {
		goto fM
	}
	iv = it
fN:
	qs = *(*int32)(unsafe.Add(a, uint32(g)))
	qt = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = qs >> 15
	c2 = qt
	c3 = bq<<1 + 7
	e6 = iv
	goto bM
fM:
	iu = ai + 4
	*(*int32)(unsafe.Add(a, uint32(iu))) = ir
	qq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(qr+8))) = ai
	iv = iu
	goto fN
bN:
	iw = 0
	ix = 1
	m.StepsLeft = b - 1
	qv = Fn3502(m, d, c1, c2, 166, c3, iw, ix, iw)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == ix {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = c1
		q = c2
		r = c3
		s = e6
		t = A
		u = z
		v = f
		w = Z
		x = 23
		goto a
	}
	iy = qv
	goto bO
bP:
	iB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iB+4))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = iB
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = iC
	iD = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = iD
	aN = iD
	aO = iC
	aP = aE
	aQ = e7
	aR = Z
	goto b
bR:
	c4 = iE
	goto bS
bT:
	if c4 != 0 {
		i9 = c4
		dg = bs
		ja = aF
		jb = bt
		goto cf
	}
	c5 = base.B2i32(bs == 0)
	goto bU
bV:
	if c5 != 0 {
		iL = c5
		iM = bs
		bw = aF
		iN = bt
		goto b0
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if iF != 0 {
		goto fO
	}
	iI = bt
fP:
	qD = *(*int32)(unsafe.Add(a, uint32(f)))
	qE = *(*int32)(unsafe.Add(a, uint32(g)))
	iJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aF<<(uint(iJ)%32) | iJ
	bu = qE >> 15
	bv = qD
	c6 = c + 128
	c7 = iI
	goto bW
fO:
	iG = *(*int32)(unsafe.Add(a, uint32(e)))
	iH = iG + 4
	*(*int32)(unsafe.Add(a, uint32(iH))) = iF
	qB = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(qC+8))) = iG
	iI = iH
	goto fP
bX:
	iK = 1
	m.StepsLeft = b - 1
	qG = Fn3468(m, d, bu, bv, 37, iK, c6)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == iK {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bu
		q = bv
		r = c6
		s = c7
		t = A
		u = z
		v = f
		w = aG
		x = 24
		goto a
	}
	e8 = qG
	goto bY
b1:
	qK = *(*int32)(unsafe.Add(a, uint32(f)))
	qL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3
	c8 = qL >> 15
	c9 = qK
	da = c + 112
	goto b2
b3:
	iO = 1
	m.StepsLeft = b - 1
	qN = Fn3468(m, d, c8, c9, 20, iO, da)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == iO {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = c8
		q = c9
		r = bw
		s = da
		t = A
		u = z
		v = f
		w = aG
		x = 25
		goto a
	}
	bx = qN
	goto b4
b5:
	iP = bx + 8
	iQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	*(*int32)(unsafe.Add(a, uint32(iQ+4))) = bx
	qQ = *(*int32)(unsafe.Add(a, uint32(g)))
	qR = *(*int32)(unsafe.Add(a, uint32(f)))
	db = qQ >> 15
	dc = qR
	e9 = iP
	goto b6
b7:
	iR = 0
	m.StepsLeft = b - 1
	qT = Fn3465(m, d, db, dc, 42, iR, iR)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = db
		q = dc
		r = bw
		s = e9
		t = A
		u = z
		v = f
		w = aG
		x = 26
		goto a
	}
	aj = qT
	goto b8
b9:
	iS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iS+4))) = aj
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = iS
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	iT = *(*int32)(unsafe.Add(a, uint32(c)+260))
	iU = 0
	iV = base.B2i32(iT == iU)
	if iV == iU {
		goto fQ
	}
	iX = iV
fR:
	qY = *(*int32)(unsafe.Add(a, uint32(g)))
	qZ = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = qY >> 15
	de = qZ
	df = bw<<1 + 3
	fa = iX
	goto ca
fQ:
	iW = aj + 4
	*(*int32)(unsafe.Add(a, uint32(iW))) = iT
	qW = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = qW
	qX = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(qX+8))) = aj
	iX = iW
	goto fR
cb:
	iY = 0
	iZ = 1
	m.StepsLeft = b - 1
	q1 = Fn3502(m, d, dd, de, 166, df, iY, iZ, iY)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == iZ {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dd
		q = de
		r = df
		s = fa
		t = A
		u = z
		v = f
		w = aG
		x = 27
		goto a
	}
	i0 = q1
	goto cc
cd:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i4+4))) = by
	*(*int32)(unsafe.Add(a, uint32(by+8))) = i4
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = i5
	i6 = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = i6
	i7 = i6
	i8 = i5
	goto ce
cg:
	jc = *(*int32)(unsafe.Add(a, uint32(z+32)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+24)))
	q5 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = int32(uint32(q5)>>8) & 127
	dh = jc
	V = jd
	di = je
	bz = base.B2i32(je != 45)
	goto ch
ci:
	if bz == 0 {
		goto fS
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dh+32)))
	jh = 0
	fc = base.B2i32(q9 == jh)
	fd = base.B2i32(dg != jh)
	ji = fc & fd
	ra = base.B2i32(di != 95)
	if di != 95 {
		aJ = fd
		aK = ji
		K = V
		fg = ra
		bD = fc
		goto m
	}
	jj = fd
	jk = ji
	jl = fc
fT:
	bA = jj
	bB = jk
	aH = base.B2i32(y == 0)
	ak = jl
	goto cj
fS:
	q7 = *(*int32)(unsafe.Add(a, uint32(dh+32)))
	dj = 0
	fb = base.B2i32(dg != dj)
	jf = base.B2i32(q7 == dj) & fb
	jg = *(*int32)(unsafe.Add(a, uint32(V+24)))
	q8 = base.B2i32(jg == dj)
	if jg == dj {
		jj = fb
		jk = jf
		jl = bz
		goto fT
	}
	aJ = fb
	aK = jf
	K = V
	fg = q8
	bD = bz
	goto m
ck:
	if aH != 0 {
		bC = bA
		ff = bB
		goto l
	}
	rc = base.B2i32(bB == 0)
	if bB == 0 {
		bC = bA
		ff = rc
		goto l
	}
	dk = 0
	goto cl
cm:
	m.StepsLeft = b - 1
	re = Fn3475(m, d, h, V, 0)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bA
		q = dk
		r = V
		s = aH
		t = A
		u = z
		v = f
		w = ak
		x = 28
		goto a
	}
	fe = re
	goto cn
co:
	dl = 0
	ri = base.B2i32(bC == dl)
	if bC == dl {
		aN = ri
		aO = dl
		aP = V
		aQ = aH
		aR = ak
		goto b
	}
	rj = *(*int32)(unsafe.Add(a, uint32(f)))
	rk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	dm = rk >> 15
	dn = dl
	do = rj
	dp = c - -64
	goto cp
cq:
	jm = 1
	m.StepsLeft = b - 1
	rm = Fn3468(m, d, dm, do, 37, jm, dp)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == jm {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dm
		q = dn
		r = do
		s = dp
		t = A
		u = z
		v = f
		w = ak
		x = 29
		goto a
	}
	aI = rm
	goto cr
cs:
	jn = aI + 8
	jo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jo
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	jp = jo + 4
	*(*int32)(unsafe.Add(a, uint32(jp))) = aI
	aN = jp
	aO = dn
	aP = aI
	aQ = jn
	aR = ak
	goto b
ct:
	bE = fg
	goto cu
cv:
	if bE != 0 {
		bF = aJ
		fi = aK
		goto n
	}
	rr = base.B2i32(aK == 0)
	if aK == 0 {
		bF = aJ
		fi = rr
		goto n
	}
	dq = 0
	goto cw
cx:
	m.StepsLeft = b - 1
	rt = Fn3475(m, d, h, K, 0)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = aJ
		q = dq
		r = K
		s = bE
		t = A
		u = z
		v = f
		w = bD
		x = 30
		goto a
	}
	fh = rt
	goto cy
cz:
	rx = *(*int32)(unsafe.Add(a, uint32(f)))
	ry = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	dr = rx
	ds = ry >> 15
	dt = c + 96
	goto cA
cB:
	jq = 1
	m.StepsLeft = b - 1
	rA = Fn3468(m, d, ds, dr, 20, jq, dt)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == jq {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bF
		q = dr
		r = K
		s = ds
		t = A
		u = z
		v = f
		w = dt
		x = 31
		goto a
	}
	bG = rA
	goto cC
cD:
	jr = bG + 8
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	*(*int32)(unsafe.Add(a, uint32(js+4))) = bG
	rD = *(*int32)(unsafe.Add(a, uint32(f)))
	rE = *(*int32)(unsafe.Add(a, uint32(g)))
	du = base.B2i32(bF == 0)
	bH = rE >> 15
	aL = rD
	aM = jr
	goto cE
cF:
	if du != 0 {
		fk = du
		dv = bH
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 1
	bI = c + 80
	goto cG
cH:
	jt = 1
	m.StepsLeft = b - 1
	rH = Fn3468(m, d, bH, aL, 37, jt, bI)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == jt {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bI
		q = bH
		r = K
		s = aL
		t = A
		u = z
		v = f
		w = aM
		x = 32
		goto a
	}
	fj = rH
	goto cI
cL:
	ju = 0
	m.StepsLeft = b - 1
	rL = Fn3465(m, d, dv, aL, 42, ju, ju)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = fk
		q = dv
		r = K
		s = aL
		t = A
		u = z
		v = f
		w = aM
		x = 33
		goto a
	}
	jv = rL
	goto cM
cN:
	jx = bJ + 8
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	jz = jy + 4
	*(*int32)(unsafe.Add(a, uint32(jz))) = bJ
	fl = jz
	dw = 0
	dx = jx
	goto cO
cP:
	m.StepsLeft = b - 1
	rP = Fn3475(m, d, h, K, 0)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = fl
		q = dw
		r = K
		s = dx
		t = A
		u = z
		v = f
		w = aM
		x = 34
		goto a
	}
	jA = rP
	goto cQ
cR:
	rS = *(*int32)(unsafe.Add(a, uint32(g)))
	rT = *(*int32)(unsafe.Add(a, uint32(f)))
	dy = rS >> 15
	dz = rT
	goto cS
cT:
	jB = 0
	jC = 1
	m.StepsLeft = b - 1
	rV = Fn3502(m, d, dy, dz, 167, 5, jB, jC, jB)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == jC {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dy
		q = dw
		r = dz
		s = dx
		t = A
		u = z
		v = f
		w = aM
		x = 35
		goto a
	}
	bK = rV
	goto cU
cV:
	jD = bK + 8
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jE
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	jF = jE + 4
	*(*int32)(unsafe.Add(a, uint32(jF))) = bK
	jG = jF
	jH = jD
	goto cW
cX:
	jI = aP
	goto cY
c0:
	jK = 32
	r0 = *(*int32)(unsafe.Add(a, uint32(z+jK)))
	fq = r0 + jK
	jL = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = A - 1
	if fr != 0 {
		hU = fq
		T = fm
		U = fp
		hV = fn
		A = fr
		z = jL
		ah = fo
		goto a7
	}
	jM = fq
	jN = fr
	jO = jL
	goto c1
c3:
	if aS != 0 {
		et = bL
		D = al
		C = P
		ce = am
		eu = dA
		O = aS
		cf = an
		goto k
	}
	if P == 0 {
		dX = c
		dY = aS
		goto c
	}
	dB = base.B2i32(al == 0)
	goto c4
c5:
	if dB != 0 {
		aa = g
		jV = dB
		jW = e
		jX = dA
		jY = aS
		goto da
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if jP != 0 {
		goto fU
	}
	jR = e
fV:
	r5 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	jT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P<<(uint(jT)%32) | jT
	bM = jS >> 15
	bN = c + 48
	dC = jR
	dD = jS
	dE = r5
	goto c6
fU:
	jQ = h + 12
	fs = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(fs+4))) = jP
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(r4+8))) = fs
	jR = fs
	goto fV
c7:
	jU = 1
	m.StepsLeft = b - 1
	r7 = Fn3468(m, d, bM, dE, 37, jU, bN)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == jU {
		j = d
		k = h
		l = bM
		n = bN
		o = dC
		p = bL
		q = al
		r = P
		s = am
		t = dD
		u = dE
		v = f
		w = an
		x = 36
		goto a
	}
	ft = r7
	goto c8
db:
	jZ = aa + 20
	sb = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	dF = j0 >> 15
	aT = jZ
	dG = c + 32
	fu = j0
	dH = sb
	goto dc
dd:
	j1 = 1
	m.StepsLeft = b - 1
	sd = Fn3468(m, d, dF, dH, 20, j1, dG)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == j1 {
		j = d
		k = h
		l = aa
		n = dF
		o = aT
		p = dG
		q = al
		r = P
		s = am
		t = fu
		u = dH
		v = f
		w = an
		x = 37
		goto a
	}
	aU = sd
	goto de
df:
	fv = h + 12
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = fw
	*(*int32)(unsafe.Add(a, uint32(fv))) = aU
	*(*int32)(unsafe.Add(a, uint32(fw+4))) = aU
	sg = *(*int32)(unsafe.Add(a, uint32(aT)))
	sh = *(*int32)(unsafe.Add(a, uint32(aa)))
	dI = sh >> 15
	bO = sg
	fx = fw
	ao = fv
	goto dg
dh:
	j2 = 0
	m.StepsLeft = b - 1
	sj = Fn3465(m, d, dI, bO, 42, j2, j2)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		j = d
		k = h
		l = aa
		n = dI
		o = aT
		p = bO
		q = fx
		r = P
		s = am
		t = ao
		u = aU
		v = f
		w = an
		x = 38
		goto a
	}
	ab = sj
	goto di
dj:
	j3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j3+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = j3
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	fy = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if fy != 0 {
		goto fW
	}
fX:
	so = *(*int32)(unsafe.Add(a, uint32(aT)))
	sp = *(*int32)(unsafe.Add(a, uint32(aa)))
	dJ = sp >> 15
	dK = so
	dL = P<<1 + 3
	fz = fy
	goto dk
fW:
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = fy
	sm = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(ao))) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(sn+8))) = ab
	goto fX
dl:
	j4 = 0
	j5 = 1
	m.StepsLeft = b - 1
	sr = Fn3502(m, d, dJ, dK, 166, dL, j4, j5, j4)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == j5 {
		j = d
		k = h
		l = dJ
		n = dK
		o = dL
		p = bO
		q = fz
		r = P
		s = am
		t = ao
		u = ab
		v = f
		w = an
		x = 39
		goto a
	}
	j6 = sr
	goto dm
dn:
	kd = h + 12
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = ke
	*(*int32)(unsafe.Add(a, uint32(kd))) = aV
	*(*int32)(unsafe.Add(a, uint32(ke+4))) = aV
	dX = c
	dY = aV
	goto c
do:
	sv = *(*int32)(unsafe.Add(a, uint32(f)))
	sw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	dM = sw >> 15
	dN = c + 192
	dO = sv
	goto dp
dq:
	kf = 1
	m.StepsLeft = b - 1
	sy = Fn3468(m, d, dM, dO, 20, kf, dN)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == kf {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dM
		q = dN
		r = dO
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 40
		goto a
	}
	bP = sy
	goto dr
ds:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = fD
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	*(*int32)(unsafe.Add(a, uint32(fD+4))) = bP
	sB = *(*int32)(unsafe.Add(a, uint32(L)))
	sC = *(*int32)(unsafe.Add(a, uint32(f)))
	dP = sB >> 15
	fE = fD
	dQ = sC
	goto dt
du:
	kg = 0
	m.StepsLeft = b - 1
	sE = Fn3465(m, d, dP, dQ, 42, kg, kg)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dP
		q = fE
		r = dQ
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 41
		goto a
	}
	bQ = sE
	goto dv
dw:
	kh = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bQ+8))) = kh
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	*(*int32)(unsafe.Add(a, uint32(kh+4))) = bQ
	sH = *(*int32)(unsafe.Add(a, uint32(f)))
	sI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ac
	dR = sI >> 15
	dS = c + 176
	dT = sH
	goto dx
dy:
	ki = 1
	m.StepsLeft = b - 1
	sK = Fn3468(m, d, dR, dT, 19, ki, dS)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == ki {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dR
		q = dS
		r = dT
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 42
		goto a
	}
	bR = sK
	goto dz
dA:
	fF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bR+8))) = fF
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	*(*int32)(unsafe.Add(a, uint32(fF+4))) = bR
	sN = *(*int32)(unsafe.Add(a, uint32(L)))
	sO = *(*int32)(unsafe.Add(a, uint32(f)))
	dU = sN >> 15
	fG = fF
	dV = sO
	goto dB
dC:
	kj = 0
	kk = 1
	m.StepsLeft = b - 1
	sQ = Fn3502(m, d, dU, dV, 167, 5, kj, kk, kj)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == kk {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dU
		q = fG
		r = dV
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 43
		goto a
	}
	kl = sQ
	goto dD
dE:
	fL = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = fL
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	*(*int32)(unsafe.Add(a, uint32(fL+4))) = bT
	dW = base.B2i32(aW == 0)
	ko = fL
	goto dF
dG:
	if dW != 0 {
		fO = dW
		goto p
	}
	fM = aW & 3
	if fM != 0 {
		fO = fM
		goto p
	}
	fN = fM
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn2721(m, d, aW)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		j = d
		k = h
		l = fH
		n = fI
		o = bS
		p = fN
		q = ko
		r = bT
		s = fJ
		t = aW
		u = bU
		v = f
		w = fK
		x = 44
		goto a
	}
	goto dJ
dK:
	kp = 0
	if bU != 0 {
		g = fH
		y = fI
		e = bS
		et = fO
		D = kp
		C = kp
		ce = fJ
		eu = aW
		O = bU
		cf = fK
		goto k
	}
	goto dL
dM:
	kq = dY
	goto dN
dO:
	m.G0 = dZ + 272
	m.StepsLeft = b
	return d0
}
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, j8, j9, ka, kb, kc, bC, kd, ke, kf, kg, kh, ki, kj, h, j int32
	var k, i, l, n, o, kk, kl, km, kn, ko, kp, kq, kr, gR, ks, kt int32
	var ku, kv, kw, U, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, ak, gS, gT, b7, I, p, gU, g, H, c6, q int32
	var c7, c8, V, J, c9, b8, kO, kP, kQ, kR, kS, kT, kU, r, kV, kW int32
	var gV, fl, c, kX, kY, fm, fn, bR, gW, gX, fo, gY, gZ, fp, kZ, g0 int32
	var g1, k0, k1, fq, k2, g2, k3, k4, fr, b9, da, fs, db, dc, g3, ft int32
	var dd, g4, de, bn, bS, fu, g5, g6, df, g7, fv, g8, g9, fw, fx, ha int32
	var hb, hc, fy, dg, dh, di, dj, dk, dl, fz, dm, K, fA, aS, bD, aT int32
	var W, Q, k5, aU, k6, hd, he, fB, hf, k7, fC, fD, dn, fE, k8, hg int32
	var k9, bE, bT, do, la, hh, hi, lb, lc, X, ld, hj, le, dp, bo, lf int32
	var lg, hk, lh, dq, li, hl, lj, dr, ca, lk, hm, ll, lm, aD, ln, lo int32
	var hn, ho, lp, ds, cb, cc, lq, lr, ls, fF, lt, dt, lu, hp, lv, cd int32
	var du, ce, dv, lw, lx, hq, ly, lz, lA, hr, lB, lC, hs, dw, fG, fH int32
	var lD, dx, lE, lF, lG, fI, ht, lH, hu, bF, bG, bH, aJ, lI, lJ, hv int32
	var fJ, dy, dz, dA, dB, dC, lK, fK, fL, cf, cg, ch, ci, cj, lL, hw int32
	var lM, hx, fM, fN, dD, ck, lN, fO, lO, lP, aK, lQ, lR, dE, lS, dF int32
	var aE, bp, Y, dG, aL, dH, dI, bq, lT, hy, hz, lU, cl, dJ, aV, bI int32
	var lV, cm, lW, dK, hA, lX, dL, fP, dM, lY, lZ, l6, hB, l7, l8, hC int32
	var bU, fQ, bV, l9, hD, dN, ma, cn, dO, dP, hE, mb, hF, hG, dQ, bW int32
	var dR, mc, hH, md, dS, dT, dU, me, mf, mg, hI, hJ, fR, co, mh, mi int32
	var fS, cp, dV, aZ, cq, bJ, cr, cs, ct, cu, cv, mj, hK, hL, hM, mk int32
	var hN, hO, hP, aM, ay, al, L, e, d, ap, f, am, an, ao, ml, fT int32
	var dW, cw, mm, dX, mn, mo, dY, mp, mq, mr, hQ, hR, cx, ms, hS, mt int32
	var hT, dZ, aN, mu, fU, mv, mw, hU, fV, hV, hW, hX, hY, hZ, bX, bY int32
	var bZ, h0, h1, d0, d1, h2, br, h3, fW, mx, d2, d3, bK, my, mz, mA int32
	var fX, mB, mC, cy, mD, h4, fY, mE, d4, d5, fZ, f0, cz, mF, h5, h6 int32
	var d6, f1, cA, mG, d7, az, mH, mI, mJ, bs, mK, mL, f2, h7, mM, d8 int32
	var d9, ea, mN, mO, h8, mP, mQ, mR, h9, ia, eb, mS, ec, ib, ic, id int32
	var ie, ig, ih, f3, ed, f4, cB, mT, ii, ij, mU, ik, il, f5, im, ee int32
	var in, io, ip, iq, ir, mV, f6, mW, is, it, iu, iv, ef, cC, eg, cD int32
	var cE, eh, ei, iw, f7, mX, ej, aA, mY, mZ, m0, f8, m1, f9, ix, iy int32
	var iz, aB, aO, aP, aQ, iA, ek, ga, iB, cF, cG, m2, el, aR, m3, m4 int32
	var m5, bt, m6, m7, gb, iC, m8, em, cH, en, m9, na, iD, nb, nc, nd int32
	var iE, iF, eo, ne, nf, ep, gc, ng, iG, iH, iI, iJ, R, b0, gd, nh int32
	var ni, nj, eq, Z, O, nk, iK, nl, er, aF, nm, nn, no, es, np, nq int32
	var iL, nr, et, eu, ns, nt, iM, nu, nv, nw, iN, iO, ge, nx, ev, ny int32
	var nz, ew, bL, nA, nB, nC, ex, nD, nE, nF, ey, nG, nH, nI, ez, nJ int32
	var iP, iQ, eA, bu, a0, nK, nL, eB, nM, nN, nO, eC, nP, nQ, gf, iR int32
	var nR, cI, cJ, eD, nS, iS, nT, nU, nV, eE, nW, iT, nX, gg, iU, iV int32
	var gh, gi, nY, cK, cL, cM, cN, cO, nZ, iW, iX, iY, eF, cP, cQ, gj int32
	var n0, iZ, i0, i1, n1, i2, eG, eH, cR, cS, eI, cT, gk, eJ, cU, a1 int32
	var n2, n3, eK, n4, eL, eM, n5, i3, n6, eN, eO, n7, n8, n9, i4, i5 int32
	var i6, bv, oa, gl, gm, ob, i7, oc, od, eP, cV, b1, bw, gn, oe, of int32
	var i8, b2, b3, b4, i9, ja, jb, bM, jc, og, gp, jd, eQ, eR, eS, bN int32
	var oh, oi, oj, gq, ok, gr, gs, ol, eT, eU, gt, om, je, bO, eV, gu int32
	var on, oo, eW, op, oq, or, a2, os, eX, ot, ou, ov, a3, ow, ox, jf int32
	var jg, jh, ji, jj, gv, eY, cW, oy, jk, jl, oz, jm, eZ, b5, gw, gx int32
	var gy, jn, gz, oA, e0, e1, oB, oC, oD, e2, oE, oF, jo, jp, jq, jr int32
	var js, jt, e3, ju, e4, e5, e6, oG, cX, cY, jv, gA, e7, bP, oH, oI int32
	var e8, oJ, oK, oL, a4, oM, e9, oN, oO, oP, aW, oQ, oR, jw, jx, jy int32
	var oS, gB, gC, gD, gE, gF, cZ, gG, gH, c0, c1, c2, oT, c3, c4, jz int32
	var fa, gI, jA, c5, oU, fb, aC, oV, oW, oX, bx, oY, oZ, gJ, jB, o0 int32
	var fc, fd, fe, o1, o2, jC, o3, o4, o5, jD, jE, b6, o6, ff, jF, jG int32
	var gK, fg, o7, gL, o8, o9, pa, a5, pb, pc, S, P, N, pd, gM, pe int32
	var pf, pg, aq, ar, as, at, au, av, aw, T, aX, aY, ax, ph, pi, pj int32
	var pk, pl, fh, jH, jI, jJ, jK, fi, jL, fj, by, fk, gN, jM, jN, gO int32
	var jO, jP, gP, gQ, jQ, jR, jS, jT, a6, a7, a8, a9, ba, bb, bz, aG int32
	var bA, bB, bc, pm, pn, po, pp, bd, be, bf, bg, bh, bi, bj, aH, bk int32
	var bl, bm, pq, pr, ps, pt, jU, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var pu, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var pv, pw, px, py, pz, pA, aj, pB, pC, pD, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, pE, j3, pF, pG, pH, pI, pJ, pK, pL, bQ, pM, pN, pO int32
	var j4, j5, j6, j7 int64
	aI = 0
	j8 = m.G1
	if j8 == 2 {
		goto t
	}
	h = l0
	j = l1
	k = l2
	i = l3
	l = l4
	n = l5
	o = aI
u:
	kk = m.G1
	kl = m.G1
	if kl == 2 {
		goto v
	}
	gR = 0
w:
	if base.B2i32(kk == 0)|base.B2i32(gR == 0) != 0 {
		goto x
	}
	j3 = h
y:
	pF = m.G1
	if pF == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 28
	kc = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(bC)))
	ke = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	h = kd
	j = ke
	k = kf
	i = kg
	l = kh
	n = ki
	o = kj
	goto u
A:
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = 0
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 4
	pL = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jV
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = jX
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = jY
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = jZ
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = j0
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = j1
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 28
	m.StepsLeft = b
	return 0
v:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	gR = kr
	goto w
x:
	ks = m.G1
	if ks == 2 {
		goto B
	}
	ak = i
	gS = aI
	gT = aI
	b7 = aI
	I = i
	p = k
	gU = aI
	g = h
	H = l
	c6 = aI
	q = j
	c7 = aI
	c8 = aI
	V = o
	J = n
	c9 = aI
	b8 = aI
C:
	kO = m.G1
	if kO == 2 {
		goto D
	}
	r = aI
E:
	kV = m.G1
	if kV == 0 {
		goto F
	}
	fl = gS
	c = gU
G:
	kX = m.G1
	if kX == 0 {
		goto H
	}
	dm = fl
	K = gT
	fA = b7
	aS = c6
	bD = c7
	aT = c8
	W = c9
	Q = b8
I:
	k5 = m.G1
	if k5 == 0 {
		goto J
	}
	fD = dm
	dn = fA
	fE = bD
K:
	k8 = m.G1
	if k8 == 0 {
		goto L
	}
	bE = fD
	bT = dn
	do = fE
M:
	la = m.G1
	hh = 0
	if base.B2i32(la == hh)|base.B2i32(r == hh) != 0 {
		goto N
	}
	X = do
O:
	ld = m.G1
	if ld == 0 {
		goto P
	}
	dp = aS
	bo = aT
Q:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(r == 1) != 0 {
		goto R
	}
	dq = dp
S:
	li = m.G1
	if li == 0 {
		goto T
	}
	dr = bE
	ca = dq
U:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
	aD = dr
W:
	ln = m.G1
	if ln == 0 {
		goto X
	}
	ds = bT
	cb = ca
	cc = bo
Y:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(r == 3) != 0 {
		goto Z
	}
	fF = ds
aa:
	lt = m.G1
	if lt == 0 {
		goto ab
	}
	cd = fF
	du = cb
	ce = cc
	dv = W
ac:
	lw = m.G1
	if lw|dv == 0 {
		goto ad
	}
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(r == 4) != 0 {
		goto ae
	}
	hr = du
af:
	lB = m.G1
	if lB == 0 {
		goto ag
	}
	hs = cd
ah:
	dw = hs
	fG = hr
	fH = dv
ai:
	lD = m.G1
	if lD != 0 {
		goto aj
	}
	dx = aD + fG
ak:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(r == 5) != 0 {
		goto al
	}
	fI = dw
am:
	if fI == 10 {
		goto an
	}
	ht = X
ao:
	lH = m.G1
	if lH != 0 {
		goto ap
	}
	hu = ht
aq:
	bF = dx
	bG = ce
	bH = fH
	aJ = hu
i:
	lI = m.G1
	if lI == 0 {
		goto ar
	}
	fJ = aD
	dy = aJ
	dz = bF
	dA = X
	dB = bG
	dC = bH
as:
	lK = m.G1
	if lK == 0 {
		goto at
	}
	fL = fJ
	cf = dy
	cg = dz
	ch = dA
	ci = dB
	cj = dC
n:
	lL = m.G1
	if lL == 0 {
		goto au
	}
	fN = fL
	dD = p
	ck = q
av:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(r == 6) != 0 {
		goto aw
	}
	aK = K
ax:
	lQ = m.G1
	if lQ == 0 {
		goto ay
	}
	dF = fN
	aE = aK
	bp = cf
	Y = dD
	dG = cg
	aL = ck
	dH = ch
	dI = ci
	bq = cj
j:
	lT = m.G1
	if lT == 0 {
		goto az
	}
	cl = dF
	dJ = dG
	aV = dH
	bI = dI
aA:
	lV = m.G1
	if lV == 0 {
		goto aB
	}
	cm = dJ
aC:
	lW = m.G1
	if lW == 0 {
		goto aD
	}
	dL = cl
	fP = bp
	dM = I
aE:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(r == 7) != 0 {
		goto aF
	}
	hB = dM
aG:
	l7 = m.G1
	if l7 == 0 {
		goto aH
	}
	hC = dL
aI:
	bU = hC
	fQ = fP
	bV = hB
o:
	l9 = m.G1
	if l9 == 0 {
		goto aJ
	}
	cn = bU
	dO = fQ
	dP = bV
	hE = cm
aK:
	mb = m.G1
	if mb == 0 {
		goto aL
	}
	dQ = dO
	bW = H
	dR = hE
aM:
	mc = m.G1
	if mc == 0 {
		goto aN
	}
	dS = cn
	dT = dQ
	dU = dP
aO:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(r == 8) != 0 {
		goto aP
	}
	hI = dU
aQ:
	hJ = dS
	fR = dT
	co = hI
aR:
	mh = m.G1
	if mh == 0 {
		goto aS
	}
	fS = hJ
	cp = aE
	dV = fR
	aZ = co
	cq = Y
	bJ = bW
	cr = dR
	cs = aL
	ct = aV
	cu = bI
	cv = bq
p:
	mj = m.G1
	if mj == 0 {
		goto aT
	}
	hO = fS
	hP = bJ
aU:
	aM = hO
	ay = cp
	al = dV
	L = aZ
	e = cq
	d = hP
	ap = cr
	f = cs
	am = ct
	an = cu
	ao = cv
d:
	ml = m.G1
	if ml == 0 {
		goto aV
	}
	dW = ak
	cw = aM
aW:
	mm = m.G1
	if mm == 0 {
		goto aX
	}
	dX = dW
aY:
	mn = m.G1
	if mn == 0 {
		goto aZ
	}
	dY = dX
a0:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(r == 9) != 0 {
		goto a1
	}
	hQ = cw
a2:
	hR = dY
	cx = hQ
a3:
	ms = m.G1
	if ms == 0 {
		goto a4
	}
	dZ = hR
	aN = ay
a5:
	mu = m.G1
	if mu == 0 {
		goto a6
	}
	hZ = dZ
	bX = ap
	bY = am
	bZ = an
	h0 = V
a7:
	h1 = hZ
	d0 = cx
	d1 = aN
	h2 = al
	br = L
	h3 = h0
	fW = ao
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = m.G1
	if mx == 0 {
		goto a9
	}
	d2 = h1
	d3 = h2
	bK = h3
ba:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(r == 10) != 0 {
		goto bb
	}
	fX = d2
bc:
	mB = m.G1
	if mB == 0 {
		goto bd
	}
	d4 = fX
	d5 = d1
	fZ = d3
	f0 = br
	cz = fW
be:
	mF = m.G1
	if mF|d4 == 0 {
		goto bf
	}
	h5 = d4
	h6 = d0
	d6 = d5
	f1 = fZ
	cA = f0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = m.G1
	if mG == 0 {
		goto bh
	}
	d7 = h5
	az = h6
bi:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(r == 11) != 0 {
		goto bj
	}
	bs = d6
bk:
	mK = m.G1
	if mK == 0 {
		goto bl
	}
	d8 = d7
	d9 = bs
	ea = f1
bm:
	mN = m.G1
	if mN|d8 == 0 {
		goto bn
	}
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(r == 12) != 0 {
		goto bo
	}
	h9 = ea
bp:
	ia = d8
	eb = h9
bq:
	mS = m.G1
	if mS == 0 {
		goto br
	}
	id = ia
	ie = d9
	ig = cA
bs:
	ih = id
	f3 = az
	ed = ie
	f4 = eb
	cB = ig
bt:
	mT = m.G1
	if mT == 0 {
		goto bu
	}
	ij = ih
bv:
	mU = m.G1
	if mU == 0 {
		S = ed
		P = d
		N = f
		goto b
	}
	ik = ij
	il = f3
	f5 = ed
	im = f4
	ee = cB
	in = bX
	io = bY
	ip = bZ
	iq = bK
	ir = cz
bw:
	mV = m.G1
	if mV == 0 {
		goto bx
	}
	is = ik
	it = in
	iu = iq
by:
	iv = is
	ef = il
	cC = f5
	eg = im
	cD = ee
	cE = it
	eh = io
	ei = ip
	iw = iu
	f7 = ir
bz:
	mX = m.G1
	if mX == 0 {
		goto bA
	}
	ej = iv
	aA = iw
bB:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(r == 13) != 0 {
		goto bC
	}
	f8 = ej
bD:
	m1 = m.G1
	if m1 == 0 {
		goto bE
	}
	iz = f8
	aB = eh
	aO = ei
	aP = f7
	aQ = Q
bF:
	iA = iz
	ek = ef
	ga = cC
	iB = eg
	cF = cD
	cG = cE
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = m.G1
	if m2 == 0 {
		goto bH
	}
	el = iA
	aR = iB
bI:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(r == 14) != 0 {
		goto bJ
	}
	bt = ga
bK:
	m6 = m.G1
	if m6 == 0 {
		goto bL
	}
	em = el
	cH = ek
	en = bt
bM:
	m9 = m.G1
	if m9|em == 0 {
		goto bN
	}
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(r == 15) != 0 {
		goto bO
	}
	iE = en
bP:
	iF = em
	eo = iE
bQ:
	ne = m.G1
	if ne == 0 {
		goto bR
	}
	ep = iF
	gc = cF
bS:
	ng = m.G1
	if ep != 0 {
		goto bT
	}
	iG = 1
bU:
	if iG != 0 {
		goto bV
	}
	iX = ep
	iY = cH
	eF = eo
	cP = aR
	cQ = gc
	gj = cG
bW:
	n0 = m.G1
	if n0 == 0 {
		goto bX
	}
	i0 = iX
	i1 = iY
bY:
	n1 = m.G1
	if n1 == 0 {
		S = eF
		P = d
		N = f
		goto b
	}
	i2 = i0
	eG = i1
	eH = eF
	cR = cP
	cS = cQ
	eI = gj
	cT = aB
	gk = aO
	eJ = aA
	cU = aP
	a1 = aQ
bZ:
	n2 = m.G1
	if n2 == 0 {
		goto b0
	}
	eK = i2
b1:
	n4 = m.G1
	if n4 == 0 {
		goto b2
	}
	eL = eK
	eM = gk
b3:
	n5 = m.G1
	if n5 == 0 {
		goto b4
	}
	eN = eL
	eO = eH
b5:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(r == 22) != 0 {
		goto b6
	}
	i4 = eM
b7:
	i5 = eN
	i6 = eO
	bv = i4
b8:
	oa = m.G1
	if oa == 0 {
		goto b9
	}
	eP = i5
	cV = eG
	b1 = i6
	bw = eI
	gn = eJ
ca:
	oe = m.G1
	if oe == 0 {
		goto cb
	}
	i8 = eP
	b2 = cR
	b3 = cT
	b4 = cU
cc:
	i9 = i8
	ja = cV
	jb = b1
	bM = cS
	jc = gn
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = m.G1
	if og == 0 {
		goto ce
	}
	eQ = i9
	eR = ja
	eS = jb
	bN = jc
cf:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(r == 23) != 0 {
		goto cg
	}
	gq = eQ
ch:
	ok = m.G1
	if ok == 0 {
		goto ci
	}
	eT = gq
	eU = eR
	gt = eS
cj:
	om = m.G1
	if om|eT == 0 {
		goto ck
	}
	je = eT
	bO = eU
	eV = gt
	gu = bM
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = m.G1
	if on == 0 {
		goto cm
	}
	eW = je
cn:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(r == 24) != 0 {
		goto co
	}
	a2 = gu
cp:
	os = m.G1
	if os != 0 {
		goto cq
	}
	eX = c + 24
cr:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(r == 25) != 0 {
		goto cs
	}
	a3 = eV
ct:
	ow = m.G1
	if ow == 0 {
		goto cu
	}
	jh = eX
	ji = bO
cv:
	jj = jh
	gv = ji
	eY = a3
	cW = a2
cw:
	oy = m.G1
	if oy == 0 {
		goto cx
	}
	jl = jj
cy:
	oz = m.G1
	if oz == 0 {
		S = eY
		P = d
		N = f
		goto b
	}
	jm = jl
	eZ = gv
	b5 = eY
	gw = b2
	gx = cW
	gy = b3
	jn = bN
	gz = b4
cz:
	oA = m.G1
	if oA == 0 {
		goto cA
	}
	e0 = jm
	e1 = jn
cB:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(r == 26) != 0 {
		goto cC
	}
	e2 = e0
cD:
	oE = m.G1
	if oE == 0 {
		goto cE
	}
	jo = e2
cF:
	jp = jo
	jq = eZ
	jr = b5
	js = gw
	jt = gx
	e3 = bw
	ju = gy
	e4 = bv
	e5 = e1
	e6 = gz
cG:
	oG = m.G1
	if oG == 0 {
		goto cH
	}
	cX = js
	cY = ju
cI:
	jv = jp
	gA = jq
	e7 = jr
	bP = jt
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = m.G1
	if oH == 0 {
		goto cK
	}
	e8 = jv
cL:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(r == 27) != 0 {
		goto cM
	}
	a4 = gA
cN:
	oM = m.G1
	if oM != 0 {
		goto cO
	}
	e9 = c + 24
cP:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(r == 28) != 0 {
		goto cQ
	}
	aW = e7
cR:
	oQ = m.G1
	if oQ == 0 {
		goto cS
	}
	jx = e9
	jy = bP
cT:
	oS = m.G1
	if oS == 0 {
		S = aW
		P = d
		N = f
		goto b
	}
	gB = jx
	gC = a4
	gD = aW
	gE = cX
	gF = jy
	cZ = e3
	gG = cY
	gH = e4
	c0 = e5
	c1 = e6
	c2 = a1
q:
	oT = m.G1
	if oT == 0 {
		goto cU
	}
	c3 = gG
	c4 = gH
cV:
	jz = gB
	fa = gC
	gI = gD
	jA = gE
	c5 = gF
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = m.G1
	if oU == 0 {
		goto cX
	}
	fb = jz
	aC = jA
cY:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(r == 29) != 0 {
		goto cZ
	}
	bx = gI
c0:
	oY = m.G1
	if oY == 0 {
		goto c1
	}
	fc = fb
	fd = fa
	fe = bx
c2:
	o1 = m.G1
	if o1|fc == 0 {
		goto c3
	}
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(r == 30) != 0 {
		goto c4
	}
	jD = fe
c5:
	jE = fc
	b6 = jD
c6:
	o6 = m.G1
	if o6 == 0 {
		goto c7
	}
	jG = jE
	gK = fd
	fg = c5
c8:
	o7 = m.G1
	if o7 == 0 {
		goto c9
	}
	gL = jG
da:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(r == 31) != 0 {
		goto db
	}
	a5 = b6
dc:
	pb = m.G1
	if pb == 0 {
		goto dd
	}
de:
	S = a5
	P = d
	N = f
b:
	pd = m.G1
	if pd == 0 {
		goto df
	}
	aq = h
	ar = j
	as = k
	at = i
	au = l
	av = n
	aw = S
	T = c
	aX = P
	aY = N
	ax = o
e:
	ph = m.G1
	if ph == 0 {
		goto dg
	}
	a6 = aq
	a7 = ar
	a8 = as
	a9 = at
	ba = au
	bb = av
	bz = aw
	aG = T
	bA = aX
	bB = aY
	bc = ax
g:
	pm = m.G1
	if pm == 0 {
		goto dh
	}
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bz
	aH = aG
	bk = bA
	bl = bB
	bm = bc
f:
	pq = m.G1
	if pq == 0 {
		goto di
	}
	jU = bj
dj:
	aa = bd
	ab = be
	ac = bf
	ad = bg
	ae = bh
	af = bi
	ag = jU
	ah = aH
	ai = bm
c:
	pu = m.G1
	if pu == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pE = m.G1
	if pE == 1 {
		goto A
	}
	j3 = j2
	goto y
B:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 68
	kw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(U)))
	ky = *(*int32)(unsafe.Add(a, uint32(U)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(U)+20))
	kC = *(*int32)(unsafe.Add(a, uint32(U)+24))
	kD = *(*int32)(unsafe.Add(a, uint32(U)+28))
	kE = *(*int32)(unsafe.Add(a, uint32(U)+36))
	kF = *(*int32)(unsafe.Add(a, uint32(U)+40))
	kG = *(*int32)(unsafe.Add(a, uint32(U)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(U)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(U)+52))
	kJ = *(*int32)(unsafe.Add(a, uint32(U)+56))
	kK = *(*int32)(unsafe.Add(a, uint32(U)+60))
	kL = *(*int32)(unsafe.Add(a, uint32(U)+64))
	kM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(U)+32))
	ak = kz
	gS = kN
	gT = kE
	b7 = kF
	I = kA
	p = ky
	gU = kG
	g = kx
	H = kB
	c6 = kI
	q = kM
	c7 = kH
	c8 = kJ
	V = kD
	J = kC
	c9 = kK
	b8 = kL
	goto C
a:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = G
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(aj)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = F
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 68
	jV = h
	jW = j
	jX = k
	jY = i
	jZ = l
	j0 = n
	j1 = o
	j2 = 0
	goto r
D:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	r = kU
	goto E
F:
	kW = m.G0
	gV = kW - 96
	m.G0 = gV
	fl = base.B2i32(J == 0)
	c = gV
	goto G
H:
	if fl != 0 {
		dg = b7
		dh = c6
		di = c7
		dj = c8
		dk = c9
		dl = b8
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	fm = kY + 1
	fn = 4
	*(*int32)(unsafe.Add(a, uint32(J+fn))) = fm
	if fm <= fn {
		goto dl
	}
	bR = fm
dm:
	gW = *(*int32)(unsafe.Add(a, uint32(J)))
	if gW == 0 {
		goto dn
	}
	if bR <= gW {
		fr = 0
		goto s
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = gZ
	fp = J + 8
	kZ = *(*int32)(unsafe.Add(a, uint32(fp)))
	g0 = bR << 2
	m.StepsLeft = b - 1
	g1 = Fn7303(m, kZ, g0)
	a = m.M
	b = m.StepsLeft
	if g1 == gZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = g1
	fq = J + 12
	k2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.StepsLeft = b - 1
	g2 = Fn7303(m, k2, g0)
	a = m.M
	b = m.StepsLeft
	if g2 == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	*(*int32)(unsafe.Add(a, uint32(fq))) = g2
dq:
	fr = 0
s:
	b9 = fr
l:
	if b9 != 0 {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = b9
		ah = c
		ai = o
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if da <= 0 {
		dg = b7
		dh = c6
		di = c7
		dj = c8
		dk = c9
		dl = b8
		goto k
	}
	fs = da & 3
	db = *(*int32)(unsafe.Add(a, uint32(J+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(J+12)))
	g3 = 0
	if 4 <= uint32(da) {
		goto dr
	}
	g7 = b7
	fv = g3
	g8 = b8
ds:
	g9 = fv << 2
	fw = g9 + db
	fx = dc + g9
	ha = fs
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = hb
	*(*int32)(unsafe.Add(a, uint32(fw))) = hb
	hc = 4
	fy = ha - 1
	if fy != 0 {
		fw = fw + hc
		fx = fx + hc
		ha = fy
		goto dt
	}
	dg = g7
	dh = db
	di = fy
	dj = fv
	dk = dc
	dl = g8
k:
	fz = -1
	if uint32(p) < uint32(I) {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = fz
		ah = c
		ai = o
		goto c
	}
	if uint32(I) < uint32(q) {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = fz
		ah = c
		ai = o
		goto c
	}
	dm = base.B2i32(uint32(p) <= uint32(q))
	K = fz
	fA = dg
	aS = dh
	bD = di
	aT = dj
	W = dk
	Q = dl
	goto I
dl:
	bR = fn
	goto dm
dn:
	gX = bR << 2
	m.StepsLeft = b - 1
	fo = Fn7300(m, gX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J+8))) = fo
	if fo == 0 {
		fr = -5
		goto s
	}
	m.StepsLeft = b - 1
	gY = Fn7300(m, gX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J+12))) = gY
	if gY != 0 {
		*(*int32)(unsafe.Add(a, uint32(J))) = bR
		goto dq
	}
	m.StepsLeft = b - 1
	Fn7301(m, fo)
	a = m.M
	b = m.StepsLeft
	b9 = -5
	goto l
do:
	k0 = *(*int32)(unsafe.Add(a, uint32(fp)))
	m.StepsLeft = b - 1
	Fn7301(m, k0)
	a = m.M
	b = m.StepsLeft
	k1 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	m.StepsLeft = b - 1
	Fn7301(m, k1)
	a = m.M
	b = m.StepsLeft
	b9 = -5
	goto l
dp:
	k3 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	Fn7301(m, k3)
	a = m.M
	b = m.StepsLeft
	k4 = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.StepsLeft = b - 1
	Fn7301(m, k4)
	a = m.M
	b = m.StepsLeft
	b9 = -5
	goto l
dr:
	ft = da & 2147483644
	dd = 0
	g4 = g3
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = dd + dc
	bn = -1
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	bS = dd + db
	*(*int32)(unsafe.Add(a, uint32(bS))) = bn
	fu = 4
	*(*int32)(unsafe.Add(a, uint32(de+fu))) = bn
	*(*int32)(unsafe.Add(a, uint32(bS+fu))) = bn
	g5 = 8
	*(*int32)(unsafe.Add(a, uint32(de+g5))) = bn
	*(*int32)(unsafe.Add(a, uint32(bS+g5))) = bn
	g6 = 12
	*(*int32)(unsafe.Add(a, uint32(de+g6))) = bn
	*(*int32)(unsafe.Add(a, uint32(bS+g6))) = bn
	df = g4 + fu
	if ft != df {
		dd = dd + 16
		g4 = df
		goto du
	}
	if fs == 0 {
		dg = bS
		dh = db
		di = fs
		dj = df
		dk = dc
		dl = ft
		goto k
	}
	g7 = bS
	fv = df
	g8 = ft
	goto ds
J:
	if dm != 0 {
		fL = dm
		cf = fA
		cg = aS
		ch = bD
		ci = aT
		cj = W
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+84)))
	k6 = base.B2i32(aU == 0)
	if aU == 0 {
		fL = aU
		cf = k6
		cg = aS
		ch = bD
		ci = aT
		cj = W
		goto n
	}
	hd = aU & 4
	if hd != 0 {
		fS = aU
		cp = K
		dV = hd
		aZ = I
		cq = p
		bJ = H
		cr = aS
		cs = q
		ct = bD
		cu = aT
		cv = W
		goto p
	}
	he = 0
	fB = base.B2i32(aU&1 == he)
	if fB == he {
		goto dv
	}
	fC = aU & 8
	if fC != 0 {
		dF = aU
		aE = K
		bp = p
		Y = p
		dG = aS
		aL = q
		dH = fC
		dI = aT
		bq = W
		goto j
	}
	fD = aU
	dn = base.B2i32(aU&16 == 0)
	fE = fC
	goto K
dv:
	hf = base.B2i32(uint32(H) <= uint32(I))
	if hf == 0 {
		goto dw
	}
	k7 = base.B2i32(base.B2i32(uint32(q) < uint32(H)) == 0)
	if base.B2i32(uint32(q) < uint32(H)) == 0 {
		aM = k7
		ay = K
		al = fB
		L = q
		e = p
		d = q
		ap = aS
		f = q
		am = bD
		an = aT
		ao = W
		goto d
	}
	aa = h
	ab = j
	ac = k
	ad = i
	ae = l
	af = n
	ag = K
	ah = c
	ai = o
	goto c
dw:
	if I != q {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = K
		ah = c
		ai = o
		goto c
	}
	aM = hf
	ay = K
	al = fB
	L = I
	e = p
	d = q + 1
	ap = aS
	f = q
	am = bD
	an = aT
	ao = W
	goto d
L:
	if dn != 0 {
		fJ = fD
		dy = dn
		dz = aS
		dA = fE
		dB = aT
		dC = W
		goto as
	}
	hg = g + 60
	k9 = *(*int32)(unsafe.Add(a, uint32(hg)))
	bE = hg
	bT = p
	do = k9
	goto M
N:
	hi = 1
	m.StepsLeft = b - 1
	lb = Fn4952(m, do, q, p, p, hi)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == hi {
		s = ak
		t = bE
		u = K
		v = bT
		w = I
		x = p
		y = H
		z = aS
		A = q
		B = do
		C = aT
		D = V
		E = W
		F = Q
		G = 0
		goto a
	}
	X = lb
	goto O
P:
	hj = *(*int32)(unsafe.Add(a, uint32(bE)))
	le = *(*int32)(unsafe.Add(a, uint32(hj+16)))
	dp = le
	bo = hj
	goto Q
R:
	m.StepsLeft = b - 1
	lg = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, X, p, bo)
	a = m.M
	b = m.StepsLeft
	hk = 1
	lh = m.G1
	if lh == hk {
		s = ak
		t = bE
		u = K
		v = bT
		w = I
		x = p
		y = H
		z = dp
		A = q
		B = X
		C = bo
		D = V
		E = W
		F = Q
		G = hk
		goto a
	}
	dq = lg
	goto S
T:
	hl = base.B2i32(dq == 0)
	if dq == 0 {
		dF = bE
		aE = K
		bp = bT
		Y = p
		dG = hl
		aL = q
		dH = X
		dI = bo
		bq = W
		goto j
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bE)))
	dr = lj
	ca = hl
	goto U
V:
	hm = 1
	m.StepsLeft = b - 1
	ll = Fn4952(m, dr, q, X, p, hm)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == hm {
		s = ak
		t = dr
		u = K
		v = bT
		w = I
		x = p
		y = H
		z = ca
		A = q
		B = X
		C = bo
		D = V
		E = W
		F = Q
		G = 2
		goto a
	}
	aD = ll
	goto W
X:
	if aD == 0 {
		bF = ca
		bG = bo
		bH = W
		aJ = X
		goto i
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(g+54))))
	if lo&1 == 0 {
		bF = ca
		bG = bo
		bH = W
		aJ = X
		goto i
	}
	hn = g + 60
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	lp = *(*int32)(unsafe.Add(a, uint32(ho+20)))
	ds = ho
	cb = lp
	cc = hn
	goto Y
Z:
	m.StepsLeft = b - 1
	lr = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, aD, p, ds)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		s = ak
		t = aD
		u = K
		v = ds
		w = I
		x = p
		y = H
		z = cb
		A = q
		B = X
		C = cc
		D = V
		E = W
		F = Q
		G = 3
		goto a
	}
	fF = lr
	goto aa
ab:
	if fF != 13 {
		bF = cb
		bG = cc
		bH = W
		aJ = X
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(cc)))
	lu = *(*int32)(unsafe.Add(a, uint32(dt+20)))
	hp = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	lv = *(*int32)(unsafe.Add(a, uint32(dt+12)))
	cd = dt
	du = hp
	ce = lu
	dv = base.B2i32(hp != lv)
	goto ac
ad:
	lx = base.B2i32(uint32(aD) < uint32(p))
	if uint32(aD) < uint32(p) {
		goto dx
	}
	hq = 0
dy:
	dw = cd
	fG = hq
	fH = lx
	goto ai
dx:
	hq = du
	goto dy
ae:
	m.StepsLeft = b - 1
	lz = Fn4948(m, aD, p, cd)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		s = ak
		t = aD
		u = K
		v = cd
		w = I
		x = p
		y = H
		z = du
		A = q
		B = X
		C = ce
		D = V
		E = dv
		F = Q
		G = 4
		goto a
	}
	hr = lz
	goto af
ag:
	lC = *(*int32)(unsafe.Add(a, uint32(g+60)))
	hs = lC
	goto ah
aj:
	dx = fG
	goto ak
al:
	m.StepsLeft = b - 1
	lF = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, dx, p, dw)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		s = ak
		t = aD
		u = K
		v = dw
		w = I
		x = p
		y = H
		z = dx
		A = q
		B = X
		C = ce
		D = V
		E = fH
		F = Q
		G = 5
		goto a
	}
	fI = lF
	goto am
an:
	ht = aD
	goto ao
ap:
	hu = fI
	goto aq
ar:
	lJ = base.B2i32(uint32(aJ) <= uint32(q))
	if uint32(aJ) <= uint32(q) {
		aM = lJ
		ay = K
		al = aJ
		L = I
		e = p
		d = H
		ap = bF
		f = q
		am = X
		an = bG
		ao = bH
		goto d
	}
	hv = base.B2i32(uint32(I) <= uint32(aJ))
	if uint32(I) <= uint32(aJ) {
		dF = hv
		aE = K
		bp = aJ
		Y = p
		dG = bF
		aL = q
		dH = X
		dI = bG
		bq = bH
		goto j
	}
	aM = hv
	ay = K
	al = aJ
	L = I
	e = p
	d = H
	ap = bF
	f = q
	am = X
	an = bG
	ao = bH
	goto d
at:
	fK = fJ & 32768
	if fK != 0 {
		fS = fK
		cp = K
		dV = dy
		aZ = I
		cq = p
		bJ = H
		cr = dz
		cs = q
		ct = dA
		cu = dB
		cv = dC
		goto p
	}
	aM = fK
	ay = K
	al = dy
	L = I
	e = p
	d = H
	ap = dz
	f = q
	am = dA
	an = dB
	ao = dC
	goto d
au:
	hw = base.B2i32(p != q)
	if p != q {
		aM = hw
		ay = K
		al = cf
		L = I
		e = p
		d = H
		ap = cg
		f = q
		am = ch
		an = ci
		ao = cj
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if lM != 0 {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = K
		ah = c
		ai = o
		goto c
	}
	j4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = j4
	j5 = 1
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = j5
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = j5
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j4
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	fM = 17932472
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hx
	fN = hw
	dD = c + 24
	ck = fM
	goto av
aw:
	fO = 17932472
	m.StepsLeft = b - 1
	lO = Fn4983(m, g, fO, fO, fO, 0, dD)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		s = ak
		t = fN
		u = K
		v = cf
		w = I
		x = dD
		y = H
		z = cg
		A = ck
		B = ch
		C = ci
		D = V
		E = cj
		F = Q
		G = 6
		goto a
	}
	aK = lO
	goto ax
ay:
	if aK == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = aK
		aG = c
		bA = H
		bB = ck
		bc = o
		goto g
	}
	if aK == -1 {
		S = aK
		P = H
		N = ck
		goto b
	}
	lR = base.B2i32(aK < 0)
	if aK < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = aK
		T = c
		aX = H
		aY = lR
		ax = o
		goto e
	}
	dE = 17932472
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(g+52))))
	if lS&16 != 0 {
		S = aK
		P = dE
		N = dE
		goto b
	}
	bd = h
	be = j
	bf = k
	bg = i
	bh = l
	bi = n
	bj = aK
	aH = c
	bk = dE
	bl = dE
	bm = o
	goto f
az:
	hy = *(*int32)(unsafe.Add(a, uint32(g+88)))
	hz = Y - aL
	if uint32(hz) < uint32(hy) {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = aE
		ah = c
		ai = o
		goto c
	}
	lU = *(*int32)(unsafe.Add(a, uint32(g+92)))
	cl = hy
	dJ = base.B2i32(uint32(H) <= uint32(I))
	aV = lU
	bI = hz
	goto aA
aB:
	if dJ != 0 {
		cn = cl
		dO = bp
		dP = I
		hE = dJ
		goto aK
	}
	cm = base.B2i32(uint32(bp-I) <= uint32(aV))
	goto aC
aD:
	if cm != 0 {
		bU = cl
		fQ = bp
		bV = I
		goto o
	}
	dK = bp - aV
	hA = base.B2i32(uint32(Y) <= uint32(dK))
	if uint32(Y) <= uint32(dK) {
		bU = cl
		fQ = hA
		bV = dK
		goto o
	}
	lX = *(*int32)(unsafe.Add(a, uint32(g+60)))
	dL = lX
	fP = hA
	dM = dK
	goto aE
aF:
	m.StepsLeft = b - 1
	lZ = Fn4950(m, dL, aL, dM, Y)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		s = ak
		t = dL
		u = aE
		v = fP
		w = dM
		x = Y
		y = H
		z = cm
		A = aL
		B = aV
		C = bI
		D = V
		E = bq
		F = Q
		G = 7
		goto a
	}
	hB = lZ
	goto aG
aH:
	l8 = *(*int32)(unsafe.Add(a, uint32(g+88)))
	hC = l8
	goto aI
aJ:
	hD = base.B2i32(uint32(bU) <= uint32(Y-H+1))
	if hD == 0 {
		goto dz
	}
	dN = H
dA:
	ma = base.B2i32(uint32(bV) <= uint32(dN))
	if uint32(bV) <= uint32(dN) {
		aM = ma
		ay = aE
		al = hD
		L = bV
		e = Y
		d = dN
		ap = cm
		f = aL
		am = aV
		an = bI
		ao = bq
		goto d
	}
	aa = h
	ab = j
	ac = k
	ad = i
	ae = l
	af = n
	ag = aE
	ah = c
	ai = o
	goto c
dz:
	if uint32(bI+1) < uint32(bU) {
		aa = h
		ab = j
		ac = k
		ad = i
		ae = l
		af = n
		ag = aE
		ah = c
		ai = o
		goto c
	}
	dN = Y - bU + 1
	goto dA
aL:
	hF = dO - aV
	if uint32(aV) < uint32(dO-H) {
		goto dB
	}
	hG = H
dC:
	dQ = base.B2i32(uint32(cn) <= uint32(Y-dP))
	bW = hG
	dR = hF
	goto aM
dB:
	hG = hF
	goto dC
aN:
	if dQ != 0 {
		hJ = cn
		fR = dQ
		co = dP
		goto aR
	}
	hH = *(*int32)(unsafe.Add(a, uint32(g+60)))
	md = *(*int32)(unsafe.Add(a, uint32(hH+56)))
	dS = hH
	dT = md
	dU = Y - cn
	goto aO
aP:
	m.StepsLeft = b - 1
	mf = m.T0[dT].(func(*base.Module, int32, int32, int32, int32) int32)(m, aL, dU, Y, dS)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		s = ak
		t = dS
		u = aE
		v = dT
		w = dU
		x = Y
		y = bW
		z = dR
		A = aL
		B = aV
		C = bI
		D = V
		E = bq
		F = Q
		G = 8
		goto a
	}
	hI = mf
	goto aQ
aS:
	mi = base.B2i32(uint32(bW) <= uint32(co))
	if uint32(bW) <= uint32(co) {
		aM = mi
		ay = aE
		al = fR
		L = co
		e = Y
		d = bW
		ap = dR
		f = aL
		am = aV
		an = bI
		ao = bq
		goto d
	}
	aa = h
	ab = j
	ac = k
	ad = i
	ae = l
	af = n
	ag = aE
	ah = c
	ai = o
	goto c
aT:
	hK = base.B2i32(uint32(aZ) < uint32(bJ))
	if hK == 0 {
		goto dD
	}
	hL = base.B2i32(uint32(ak) <= uint32(aZ))
	if hL == 0 {
		goto dE
	}
	hO = hL
	hP = aZ + 1
	goto aU
dD:
	aM = hK
	ay = cp
	al = dV
	L = aZ
	e = cq
	d = aZ
	ap = cr
	f = cs
	am = ct
	an = cu
	ao = cv
	goto d
dE:
	hM = ak + 1
	mk = base.B2i32(uint32(ak) < uint32(bJ))
	if uint32(ak) < uint32(bJ) {
		goto dF
	}
	hN = bJ
dG:
	aM = hM
	ay = cp
	al = mk
	L = aZ
	e = cq
	d = hN
	ap = cr
	f = cs
	am = ct
	an = cu
	ao = cv
	goto d
dF:
	hN = hM
	goto dG
aV:
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = j6
	j7 = 1
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = j7
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = j7
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j6
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	dW = base.B2i32(uint32(d) <= uint32(L))
	cw = fT
	goto aW
aX:
	if dW != 0 {
		i2 = dW
		eG = cw
		eH = ay
		cR = al
		cS = L
		eI = ap
		cT = am
		gk = an
		eJ = V
		cU = ao
		a1 = Q
		goto bZ
	}
	dX = base.B2i32(uint32(L) <= uint32(f))
	goto aY
aZ:
	if dX != 0 {
		hR = dX
		cx = cw
		goto a3
	}
	mo = *(*int32)(unsafe.Add(a, uint32(g+60)))
	dY = mo
	goto a0
a1:
	m.StepsLeft = b - 1
	mq = Fn4951(m, dY, f, L, e)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		s = dY
		t = cw
		u = ay
		v = al
		w = L
		x = e
		y = d
		z = ap
		A = f
		B = am
		C = an
		D = V
		E = ao
		F = Q
		G = 9
		goto a
	}
	hQ = mq
	goto a2
a4:
	hS = *(*int32)(unsafe.Add(a, uint32(g+76)))
	mt = base.B2i32(hS == 0)
	if hS == 0 {
		gB = mt
		gC = cx
		gD = ay
		gE = al
		gF = L
		cZ = ap
		gG = am
		gH = an
		c0 = V
		c1 = ao
		c2 = Q
		goto q
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g+376)))
	dZ = hT + 1
	aN = hT
	goto a5
a6:
	switch dZ {
	case 0:
		ik = dZ
		il = cx
		f5 = aN
		im = al
		ee = L
		in = ap
		io = am
		ip = an
		iq = V
		ir = ao
		goto bw
	case 1:
		goto dH
	default:
	}
	mw = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if e-L < mw {
		S = aN
		P = d
		N = f
		goto b
	}
	hU = base.B2i32(uint32(e-d) < uint32(aN))
	if uint32(e-d) < uint32(aN) {
		goto dI
	}
	fV = aN + d
dJ:
	hV = base.B2i32(aN == -1)
	if aN == -1 {
		iv = hV
		ef = cx
		cC = aN
		eg = al
		cD = L
		cE = fV
		eh = am
		ei = an
		iw = hU
		f7 = ao
		goto bz
	}
	hW = hV
	hX = fV
	hY = hU
dK:
	hZ = hW
	bX = hX
	bY = g + 60
	bZ = g + 52
	h0 = hY
	goto a7
dH:
	fU = *(*int32)(unsafe.Add(a, uint32(g+80)))
	mv = base.B2i32(fU <= e-L)
	if fU <= e-L {
		hW = mv
		hX = d
		hY = fU
		goto dK
	}
	S = aN
	P = d
	N = f
	goto b
dI:
	fV = e
	goto dJ
a9:
	d2 = c + 20
	d3 = c + 12
	bK = c + 16
	goto ba
bb:
	m.StepsLeft = b - 1
	mz = Fn4989(m, g, f, e, br, bX, d2, bK, d3)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		s = d2
		t = d0
		u = d1
		v = d3
		w = br
		x = e
		y = d
		z = bX
		A = f
		B = bY
		C = bZ
		D = bK
		E = fW
		F = Q
		G = 10
		goto a
	}
	fX = mz
	goto bc
bd:
	if fX == 0 {
		S = d1
		P = d
		N = f
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mD = base.B2i32(uint32(br) < uint32(cy))
	if uint32(br) < uint32(cy) {
		goto dL
	}
	h4 = d0
dM:
	if uint32(br) < uint32(cy) {
		goto dN
	}
	fY = br
dO:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = base.B2i32(uint32(fY) <= uint32(mE))
	d5 = h4
	fZ = cy
	f0 = fY
	cz = mD
	goto be
dL:
	h4 = mC
	goto dM
dN:
	fY = cy
	goto dO
bf:
	ih = d4
	f3 = d5
	ed = d5
	f4 = fZ
	cB = f0
	goto bt
bh:
	d7 = c + 24
	az = cA
	goto bi
bj:
	m.StepsLeft = b - 1
	mI = Fn4983(m, g, f, e, az, d6, d7)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		s = d7
		t = az
		u = d6
		v = f1
		w = cA
		x = e
		y = d
		z = bX
		A = f
		B = bY
		C = bZ
		D = bK
		E = cz
		F = Q
		G = 11
		goto a
	}
	bs = mI
	goto bk
bl:
	if bs == -1 {
		goto dP
	}
	if bs == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = bs
		aG = c
		bA = d
		bB = f
		bc = o
		goto g
	}
	if bs < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = bs
		T = c
		aX = d
		aY = f
		ax = o
		goto e
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if mL&16 == 0 {
		bd = h
		be = j
		bf = k
		bg = i
		bh = l
		bi = n
		bj = bs
		aH = c
		bk = az
		bl = f
		bm = o
		goto f
	}
dP:
	f2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	h7 = *(*int32)(unsafe.Add(a, uint32(f2+8)))
	mM = *(*int32)(unsafe.Add(a, uint32(f2+12)))
	d8 = base.B2i32(h7 != mM)
	d9 = f2
	ea = h7
	goto bm
bn:
	mO = base.B2i32(uint32(az) < uint32(e))
	if uint32(az) < uint32(e) {
		goto dQ
	}
	h8 = 0
dR:
	ia = mO
	eb = h8
	goto bq
dQ:
	h8 = ea
	goto dR
bo:
	m.StepsLeft = b - 1
	mQ = Fn4948(m, az, e, d9)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		s = d8
		t = az
		u = d9
		v = ea
		w = cA
		x = e
		y = d
		z = bX
		A = f
		B = bY
		C = bZ
		D = bK
		E = cz
		F = Q
		G = 12
		goto a
	}
	h9 = mQ
	goto bp
br:
	ec = az + eb
	ib = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ic = base.B2i32(uint32(ec) <= uint32(ib))
	if uint32(ec) <= uint32(ib) {
		h5 = ic
		h6 = az
		d6 = az
		f1 = eb
		cA = ec
		goto bg
	}
	id = ic
	ie = az
	ig = ec
	goto bs
bu:
	ii = base.B2i32(uint32(cB) < uint32(d))
	if uint32(cB) < uint32(d) {
		h1 = ii
		d0 = f3
		d1 = ed
		h2 = f4
		br = cB
		h3 = bK
		fW = cz
		goto a8
	}
	ij = ii
	goto bv
bx:
	f6 = *(*int32)(unsafe.Add(a, uint32(g+80)))
	mW = base.B2i32(e-ee < f6)
	if e-ee < f6 {
		S = f5
		P = d
		N = f
		goto b
	}
	is = mW
	it = e
	iu = f6
	goto by
bA:
	ej = c + 20
	aA = c + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	mZ = Fn4989(m, g, f, e, cD, cE, ej, aA, 0)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		s = ej
		t = ef
		u = cC
		v = eg
		w = cD
		x = e
		y = d
		z = cE
		A = f
		B = eh
		C = ei
		D = aA
		E = f7
		F = Q
		G = 13
		goto a
	}
	f8 = mZ
	goto bD
bE:
	if f8 == 0 {
		S = cC
		P = d
		N = f
		goto b
	}
	f9 = g + 85
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	iy = base.B2i32(ix&64 == 0)
	if ix&64 == 0 {
		gB = iy
		gC = ef
		gD = cC
		gE = eg
		gF = cD
		cZ = cE
		gG = eh
		gH = ei
		c0 = aA
		c1 = f9
		c2 = Q
		goto q
	}
	iz = iy
	aB = g + 60
	aO = g + 54
	aP = f9
	aQ = g + 52
	goto bF
bH:
	el = c + 24
	aR = cF
	goto bI
bJ:
	m.StepsLeft = b - 1
	m4 = Fn4983(m, g, f, e, aR, ek, el)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		s = el
		t = ek
		u = ga
		v = aR
		w = cF
		x = e
		y = d
		z = cG
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 14
		goto a
	}
	bt = m4
	goto bK
bL:
	if bt == -1 {
		goto dS
	}
	if bt == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = bt
		aG = c
		bA = d
		bB = f
		bc = o
		goto g
	}
	if bt < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = bt
		T = c
		aX = d
		aY = f
		ax = o
		goto e
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if m7&16 == 0 {
		bd = h
		be = j
		bf = k
		bg = i
		bh = l
		bi = n
		bj = bt
		aH = c
		bk = aR
		bl = f
		bm = o
		goto f
	}
dS:
	gb = *(*int32)(unsafe.Add(a, uint32(aB)))
	iC = *(*int32)(unsafe.Add(a, uint32(gb+8)))
	m8 = *(*int32)(unsafe.Add(a, uint32(gb+12)))
	em = base.B2i32(iC != m8)
	cH = iC
	en = gb
	goto bM
bN:
	na = base.B2i32(uint32(aR) < uint32(e))
	if uint32(aR) < uint32(e) {
		goto dT
	}
	iD = 0
dU:
	iF = na
	eo = iD
	goto bQ
dT:
	iD = cH
	goto dU
bO:
	m.StepsLeft = b - 1
	nc = Fn4948(m, aR, e, en)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		s = em
		t = cH
		u = en
		v = aR
		w = cF
		x = e
		y = d
		z = cG
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 15
		goto a
	}
	iE = nc
	goto bP
bR:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ep = nf & 24
	gc = eo + aR
	goto bS
bT:
	iG = ng
	goto bU
bV:
	iH = ep
	iI = cH
	iJ = eo
	R = aR
	b0 = gc
	gd = cG
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = m.G1
	if nh == 0 {
		goto dW
	}
	eq = iH
	Z = iI
	O = iJ
dX:
	nk = m.G1
	if nk == 0 {
		goto dY
	}
	er = eq
	aF = gd
dZ:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(r == 16) != 0 {
		goto d0
	}
	es = er
d1:
	np = m.G1
	if np == 0 {
		goto d2
	}
	et = es
	eu = b0
d3:
	ns = m.G1
	if ns|et == 0 {
		goto d4
	}
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(r == 17) != 0 {
		goto d5
	}
	iN = eu
d6:
	iO = et
	ge = iN
d7:
	nx = m.G1
	if nx == 0 {
		goto d8
	}
	ew = iO
	bL = ge
d9:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(r == 18) != 0 {
		goto ea
	}
	ex = ew
eb:
	nD = m.G1
	if nD == 0 {
		goto ec
	}
	ey = ex
ed:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(r == 19) != 0 {
		goto ee
	}
	ez = ey
ef:
	nJ = m.G1
	if nJ == 0 {
		goto eg
	}
	iQ = ez
eh:
	eA = iQ
	bu = bL
	a0 = aF
m:
	nK = m.G1
	if nK == 0 {
		goto ei
	}
	eB = eA
ej:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(r == 20) != 0 {
		goto ek
	}
	eC = eB
el:
	nP = m.G1
	if nP == 0 {
		goto em
	}
	cI = eC
	cJ = O
	eD = R
en:
	nS = m.G1
	if cI != 0 {
		goto eo
	}
	iS = 1
ep:
	if iS != 0 {
		goto eq
	}
	iT = cI
er:
	nX = m.G1
	if nX != 0 {
		goto es
	}
	if uint32(Z) < uint32(e) {
		goto et
	}
	gg = 0
eu:
	iU = gg
	iV = Z + gg
ev:
	gh = iU
	gi = iV
ew:
	nY = m.G1
	if nY == 0 {
		goto ex
	}
	cK = gh
	cL = cJ
	cM = eD
	cN = gi
	cO = a0
h:
	nZ = m.G1
	if nZ != 0 {
		goto ey
	}
	iW = Z
ez:
	iX = cK
	iY = Z
	eF = cL
	cP = cM
	cQ = iW
	gj = cO
	goto bW
dW:
	ni = *(*int32)(unsafe.Add(a, uint32(aB)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eq = base.B2i32(nj&1 == 0)
	Z = b0
	O = ni
	goto dX
dY:
	if eq != 0 {
		eA = eq
		bu = b0
		a0 = gd
		goto m
	}
	iK = O + 20
	nl = *(*int32)(unsafe.Add(a, uint32(iK)))
	er = nl
	aF = iK
	goto dZ
d0:
	m.StepsLeft = b - 1
	nn = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, R, e, O)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		s = er
		t = Z
		u = O
		v = R
		w = b0
		x = e
		y = d
		z = aF
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 16
		goto a
	}
	es = nn
	goto d1
d2:
	nq = base.B2i32(es == 10)
	if es == 10 {
		cK = nq
		cL = O
		cM = R
		cN = b0
		cO = aF
		goto h
	}
	iL = *(*int32)(unsafe.Add(a, uint32(O+8)))
	nr = *(*int32)(unsafe.Add(a, uint32(O+12)))
	et = base.B2i32(iL != nr)
	eu = iL
	goto d3
d4:
	nt = base.B2i32(uint32(R) < uint32(e))
	if uint32(R) < uint32(e) {
		goto eA
	}
	iM = 0
eB:
	iO = nt
	ge = iM
	goto d7
eA:
	iM = eu
	goto eB
d5:
	m.StepsLeft = b - 1
	nv = Fn4948(m, R, e, O)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		s = et
		t = Z
		u = O
		v = R
		w = eu
		x = e
		y = d
		z = aF
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 17
		goto a
	}
	iN = nv
	goto d6
d8:
	ev = R + ge
	ny = base.B2i32(uint32(e) <= uint32(ev))
	if uint32(e) <= uint32(ev) {
		eA = ny
		bu = ev
		a0 = aF
		goto m
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aF)))
	ew = nz
	bL = ev
	goto d9
ea:
	m.StepsLeft = b - 1
	nB = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, R, e, O)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		s = ew
		t = Z
		u = O
		v = R
		w = bL
		x = e
		y = d
		z = aF
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 18
		goto a
	}
	ex = nB
	goto eb
ec:
	nE = base.B2i32(ex != 13)
	if ex != 13 {
		eA = nE
		bu = bL
		a0 = aF
		goto m
	}
	nF = *(*int32)(unsafe.Add(a, uint32(aF)))
	ey = nF
	goto ed
ee:
	m.StepsLeft = b - 1
	nH = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, bL, e, O)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		s = ey
		t = Z
		u = O
		v = R
		w = bL
		x = e
		y = d
		z = aF
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 19
		goto a
	}
	ez = nH
	goto ef
eg:
	iP = base.B2i32(ez == 10)
	if ez == 10 {
		cK = iP
		cL = O
		cM = R
		cN = bL
		cO = aF
		goto h
	}
	iQ = iP
	goto eh
ei:
	nL = *(*int32)(unsafe.Add(a, uint32(O+16)))
	eB = nL
	goto ej
ek:
	m.StepsLeft = b - 1
	nN = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, R, e, O)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		s = eB
		t = Z
		u = O
		v = R
		w = bu
		x = e
		y = d
		z = a0
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 20
		goto a
	}
	eC = nN
	goto el
em:
	if eC != 0 {
		cK = eC
		cL = O
		cM = R
		cN = bu
		cO = a0
		goto h
	}
	nQ = base.B2i32(uint32(d) <= uint32(Z))
	if uint32(d) <= uint32(Z) {
		cK = nQ
		cL = O
		cM = R
		cN = bu
		cO = a0
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aB)))
	iR = *(*int32)(unsafe.Add(a, uint32(gf+8)))
	nR = *(*int32)(unsafe.Add(a, uint32(gf+12)))
	cI = base.B2i32(iR == nR)
	cJ = gf
	eD = iR
	goto en
eo:
	iS = nS
	goto ep
eq:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(r == 21) != 0 {
		goto eC
	}
	eE = cI
eD:
	nW = m.G1
	if nW == 0 {
		gh = eE
		gi = eE + Z
		goto ew
	}
	iT = eE
	goto er
eC:
	m.StepsLeft = b - 1
	nU = Fn4948(m, Z, e, cJ)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		s = cI
		t = Z
		u = cJ
		v = eD
		w = bu
		x = e
		y = d
		z = a0
		A = f
		B = aB
		C = aO
		D = aA
		E = aP
		F = aQ
		G = 21
		goto a
	}
	eE = nU
	goto eD
es:
	iU = iT
	iV = bu
	goto ev
et:
	gg = eD
	goto eu
ex:
	iH = gh
	iI = Z
	iJ = cJ
	R = Z
	b0 = gi
	gd = a0
	goto dV
ey:
	iW = cN
	goto ez
bX:
	iZ = base.B2i32(uint32(cQ) < uint32(d))
	if uint32(cQ) < uint32(d) {
		iA = iZ
		ek = cP
		ga = eF
		iB = cP
		cF = cQ
		cG = gj
		goto bG
	}
	i0 = iZ
	i1 = cP
	goto bY
b0:
	n3 = *(*int32)(unsafe.Add(a, uint32(g+76)))
	eK = base.B2i32(n3 == 0)
	goto b1
b2:
	if eK != 0 {
		jp = eK
		jq = eG
		jr = eH
		js = cR
		jt = cS
		e3 = eI
		ju = cT
		e4 = gk
		e5 = eJ
		e6 = cU
		goto cG
	}
	eL = base.B2i32(uint32(e) <= uint32(d))
	eM = e
	goto b3
b4:
	if eL != 0 {
		i5 = eL
		i6 = eH
		bv = eM
		goto b8
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g+60)))
	n6 = *(*int32)(unsafe.Add(a, uint32(i3+56)))
	eN = n6
	eO = i3
	goto b5
b6:
	m.StepsLeft = b - 1
	n8 = m.T0[eN].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, d, e, eO)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		s = eN
		t = eG
		u = eO
		v = cR
		w = cS
		x = e
		y = d
		z = eI
		A = f
		B = cT
		C = eM
		D = eJ
		E = cU
		F = a1
		G = 22
		goto a
	}
	i4 = n8
	goto b7
b9:
	gl = *(*int32)(unsafe.Add(a, uint32(g+372)))
	gm = e - d
	ob = base.B2i32(uint32(gl) < uint32(gm))
	if uint32(gl) < uint32(gm) {
		goto eE
	}
	i7 = e
eF:
	oc = *(*int32)(unsafe.Add(a, uint32(g+80)))
	od = *(*int32)(unsafe.Add(a, uint32(g+376)))
	eP = base.B2i32(od == -1)
	cV = gm
	b1 = oc
	bw = i7
	gn = ob
	goto ca
eE:
	i7 = gl + d
	goto eF
cb:
	if eP != 0 {
		jm = eP
		eZ = cV
		b5 = b1
		gw = cR
		gx = cS
		gy = cT
		jn = gn
		gz = cU
		goto cz
	}
	of = base.B2i32(cV < b1)
	if cV < b1 {
		S = b1
		P = d
		N = f
		goto b
	}
	i8 = of
	b2 = g + 60
	b3 = g + 52
	b4 = g + 376
	goto cc
ce:
	gp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(gp) < uint32(e-bM) {
		goto eG
	}
	jd = e
eH:
	eQ = jd
	eR = c + 16
	eS = gp
	bN = c + 20
	goto cf
eG:
	jd = gp + bM
	goto eH
cg:
	m.StepsLeft = b - 1
	oi = Fn4990(m, g, f, e, eQ, bw, bv, bN, eR)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		s = eQ
		t = eR
		u = eS
		v = b2
		w = bM
		x = e
		y = d
		z = bw
		A = f
		B = b3
		C = bv
		D = bN
		E = b4
		F = a1
		G = 23
		goto a
	}
	gq = oi
	goto ch
ci:
	if gq == 0 {
		S = eS
		P = d
		N = f
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(gr) < uint32(bM) {
		goto eI
	}
	gs = bM
eJ:
	ol = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eT = base.B2i32(uint32(ol) <= uint32(gs))
	eU = gs
	gt = gr
	goto cj
eI:
	gs = gr
	goto eJ
ck:
	jj = eT
	gv = eU
	eY = gt
	cW = eU
	goto cw
cm:
	oo = *(*int32)(unsafe.Add(a, uint32(b2)))
	eW = oo
	goto cn
co:
	m.StepsLeft = b - 1
	oq = Fn4951(m, eW, f, bO, e)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		s = eW
		t = bO
		u = eV
		v = b2
		w = gu
		x = e
		y = d
		z = bw
		A = f
		B = b3
		C = bv
		D = bN
		E = b4
		F = a1
		G = 24
		goto a
	}
	a2 = oq
	goto cp
cq:
	eX = eW
	goto cr
cs:
	m.StepsLeft = b - 1
	ou = Fn4983(m, g, f, e, bO, a2, eX)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		s = eX
		t = bO
		u = eV
		v = b2
		w = a2
		x = e
		y = d
		z = bw
		A = f
		B = b3
		C = bv
		D = bN
		E = b4
		F = a1
		G = 25
		goto a
	}
	a3 = ou
	goto ct
cu:
	if a3 == -1 {
		goto eK
	}
	if a3 == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = a3
		aG = c
		bA = d
		bB = f
		bc = o
		goto g
	}
	if a3 < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = a3
		T = c
		aX = d
		aY = f
		ax = o
		goto e
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if ox&16 == 0 {
		bd = h
		be = j
		bf = k
		bg = i
		bh = l
		bi = n
		bj = a3
		aH = c
		bk = bO
		bl = f
		bm = o
		goto f
	}
eK:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jg = base.B2i32(uint32(jf) <= uint32(a2))
	if uint32(jf) <= uint32(a2) {
		je = jg
		bO = a2
		eV = a3
		gu = a2
		goto cl
	}
	jh = jg
	ji = a2
	goto cv
cx:
	jk = base.B2i32(uint32(d) <= uint32(cW))
	if uint32(d) <= uint32(cW) {
		i9 = jk
		ja = gv
		jb = eY
		bM = cW
		jc = bN
		goto cd
	}
	jl = jk
	goto cy
cA:
	if eZ < b5 {
		S = b5
		P = d
		N = f
		goto b
	}
	e0 = c + 20
	e1 = c + 16
	goto cB
cC:
	m.StepsLeft = b - 1
	oC = Fn4990(m, g, f, e, e, bw, bv, e0, e1)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		s = e0
		t = eZ
		u = b5
		v = gw
		w = gx
		x = e
		y = d
		z = bw
		A = f
		B = gy
		C = bv
		D = e1
		E = gz
		F = a1
		G = 26
		goto a
	}
	e2 = oC
	goto cD
cE:
	oF = base.B2i32(e2 == 0)
	if e2 == 0 {
		S = b5
		P = d
		N = f
		goto b
	}
	jo = oF
	goto cF
cH:
	cX = g + 60
	cY = g + 52
	goto cI
cK:
	oI = *(*int32)(unsafe.Add(a, uint32(cX)))
	e8 = oI
	goto cL
cM:
	m.StepsLeft = b - 1
	oK = Fn4951(m, e8, f, bP, e)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		s = e8
		t = gA
		u = e7
		v = cX
		w = bP
		x = e
		y = d
		z = e3
		A = f
		B = cY
		C = e4
		D = e5
		E = e6
		F = a1
		G = 27
		goto a
	}
	a4 = oK
	goto cN
cO:
	e9 = e8
	goto cP
cQ:
	m.StepsLeft = b - 1
	oO = Fn4983(m, g, f, e, bP, a4, e9)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		s = e9
		t = a4
		u = e7
		v = cX
		w = bP
		x = e
		y = d
		z = e3
		A = f
		B = cY
		C = e4
		D = e5
		E = e6
		F = a1
		G = 28
		goto a
	}
	aW = oO
	goto cR
cS:
	if aW == -1 {
		goto eL
	}
	if aW == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = aW
		aG = c
		bA = d
		bB = f
		bc = o
		goto g
	}
	if aW < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = aW
		T = c
		aX = d
		aY = f
		ax = o
		goto e
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if oR&16 == 0 {
		bd = h
		be = j
		bf = k
		bg = i
		bh = l
		bi = n
		bj = aW
		aH = c
		bk = bP
		bl = f
		bm = o
		goto f
	}
eL:
	jw = base.B2i32(uint32(d) <= uint32(a4))
	if uint32(d) <= uint32(a4) {
		jv = jw
		gA = a4
		e7 = aW
		bP = a4
		goto cJ
	}
	jx = jw
	jy = a4
	goto cT
cU:
	c3 = g + 60
	c4 = g + 52
	goto cV
cX:
	fb = c + 24
	aC = c5
	goto cY
cZ:
	m.StepsLeft = b - 1
	oW = Fn4983(m, g, f, e, aC, fa, fb)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		s = fb
		t = fa
		u = gI
		v = aC
		w = c5
		x = e
		y = d
		z = cZ
		A = f
		B = c3
		C = c4
		D = c0
		E = c1
		F = c2
		G = 29
		goto a
	}
	bx = oW
	goto c0
c1:
	if bx == -1 {
		goto eM
	}
	if bx == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = bx
		aG = c
		bA = d
		bB = f
		bc = o
		goto g
	}
	if bx < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = bx
		T = c
		aX = d
		aY = f
		ax = o
		goto e
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if oZ&16 == 0 {
		bd = h
		be = j
		bf = k
		bg = i
		bh = l
		bi = n
		bj = bx
		aH = c
		bk = aC
		bl = f
		bm = o
		goto f
	}
eM:
	gJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	jB = *(*int32)(unsafe.Add(a, uint32(gJ+8)))
	o0 = *(*int32)(unsafe.Add(a, uint32(gJ+12)))
	fc = base.B2i32(jB != o0)
	fd = jB
	fe = gJ
	goto c2
c3:
	o2 = base.B2i32(uint32(aC) < uint32(e))
	if uint32(aC) < uint32(e) {
		goto eN
	}
	jC = 0
eO:
	jE = o2
	b6 = jC
	goto c6
eN:
	jC = fd
	goto eO
c4:
	m.StepsLeft = b - 1
	o4 = Fn4948(m, aC, e, fe)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		s = fc
		t = fd
		u = fe
		v = aC
		w = c5
		x = e
		y = d
		z = cZ
		A = f
		B = c3
		C = c4
		D = c0
		E = c1
		F = c2
		G = 30
		goto a
	}
	jD = o4
	goto c5
c7:
	ff = b6 + aC
	jF = base.B2i32(uint32(ff) < uint32(d))
	if uint32(ff) < uint32(d) {
		jz = jF
		fa = aC
		gI = b6
		jA = aC
		c5 = ff
		goto cW
	}
	jG = jF
	gK = aC
	fg = ff
	goto c8
c9:
	if fg != d {
		S = b6
		P = d
		N = f
		goto b
	}
	gL = c + 24
	goto da
db:
	m.StepsLeft = b - 1
	o9 = Fn4983(m, g, f, e, fg, gK, gL)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		s = gL
		t = gK
		u = b6
		v = aC
		w = fg
		x = e
		y = d
		z = cZ
		A = f
		B = c3
		C = c4
		D = c0
		E = c1
		F = c2
		G = 31
		goto a
	}
	a5 = o9
	goto dc
dd:
	if a5 == -23 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bz = a5
		aG = c
		bA = d
		bB = f
		bc = o
		goto g
	}
	if a5 == -1 {
		S = a5
		P = d
		N = f
		goto b
	}
	if a5 < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = a5
		T = c
		aX = d
		aY = f
		ax = o
		goto e
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(g+52))))
	if pc&16 == 0 {
		bd = h
		be = j
		bf = k
		bg = i
		bh = l
		bi = n
		bj = a5
		aH = c
		bk = d
		bl = f
		bm = o
		goto f
	}
	goto de
df:
	gM = -1
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(g+52))))
	if pe&16 == 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = gM
		T = c
		aX = P
		aY = N
		ax = o
		goto e
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if pf < 0 {
		aq = h
		ar = j
		as = k
		at = i
		au = l
		av = n
		aw = gM
		T = c
		aX = P
		aY = N
		ax = o
		goto e
	}
	pg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bd = h
	be = j
	bf = k
	bg = i
	bh = l
	bi = n
	bj = gM
	aH = c
	bk = pg
	bl = N
	bm = o
	goto f
dg:
	pi = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.StepsLeft = b - 1
	Fn7301(m, pi)
	a = m.M
	b = m.StepsLeft
	pj = *(*int32)(unsafe.Add(a, uint32(T)+84))
	m.StepsLeft = b - 1
	Fn7301(m, pj)
	a = m.M
	b = m.StepsLeft
	pk = *(*int32)(unsafe.Add(a, uint32(T)+92))
	m.StepsLeft = b - 1
	Fn7301(m, pk)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		aa = aq
		ab = ar
		ac = as
		ad = at
		ae = au
		af = av
		ag = aw
		ah = T
		ai = ax
		goto c
	}
	pl = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if pl&32 == 0 {
		aa = aq
		ab = ar
		ac = as
		ad = at
		ae = au
		af = av
		ag = aw
		ah = T
		ai = ax
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if fh <= 0 {
		aa = aq
		ab = ar
		ac = as
		ad = at
		ae = au
		af = av
		ag = aw
		ah = T
		ai = ax
		goto c
	}
	jH = fh & 3
	jI = *(*int32)(unsafe.Add(a, uint32(J+8)))
	jJ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	jK = 0
	if 4 <= uint32(fh) {
		goto eP
	}
	jO = jK
eQ:
	jP = jO << 2
	gP = jP + jJ
	gQ = jP + jI
	jQ = jH
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = jR
	*(*int32)(unsafe.Add(a, uint32(gQ))) = jR
	jS = 4
	jT = jQ - 1
	if jT != 0 {
		gP = gP + jS
		gQ = gQ + jS
		jQ = jT
		goto eR
	}
	aa = aq
	ab = ar
	ac = as
	ad = at
	ae = au
	af = av
	ag = aw
	ah = T
	ai = ax
	goto c
eP:
	fi = 0
	jL = jK
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = fi + jJ
	by = -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = by
	fk = fi + jI
	*(*int32)(unsafe.Add(a, uint32(fk))) = by
	gN = 4
	*(*int32)(unsafe.Add(a, uint32(fj+gN))) = by
	*(*int32)(unsafe.Add(a, uint32(fk+gN))) = by
	jM = 8
	*(*int32)(unsafe.Add(a, uint32(fj+jM))) = by
	*(*int32)(unsafe.Add(a, uint32(fk+jM))) = by
	jN = 12
	*(*int32)(unsafe.Add(a, uint32(fj+jN))) = by
	*(*int32)(unsafe.Add(a, uint32(fk+jN))) = by
	gO = jL + gN
	if fh&2147483644 != gO {
		fi = fi + 16
		jL = gO
		goto eS
	}
	if jH == 0 {
		aa = aq
		ab = ar
		ac = as
		ad = at
		ae = au
		af = av
		ag = aw
		ah = T
		ai = ax
		goto c
	}
	jO = gO
	goto eQ
dh:
	pn = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	m.StepsLeft = b - 1
	Fn7301(m, pn)
	a = m.M
	b = m.StepsLeft
	po = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	m.StepsLeft = b - 1
	Fn7301(m, po)
	a = m.M
	b = m.StepsLeft
	pp = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	m.StepsLeft = b - 1
	Fn7301(m, pp)
	a = m.M
	b = m.StepsLeft
	aa = a6
	ab = a7
	ac = a8
	ad = a9
	ae = ba
	af = bb
	ag = -23
	ah = aG
	ai = bc
	goto c
di:
	pr = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	m.StepsLeft = b - 1
	Fn7301(m, pr)
	a = m.M
	b = m.StepsLeft
	ps = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	m.StepsLeft = b - 1
	Fn7301(m, ps)
	a = m.M
	b = m.StepsLeft
	pt = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	m.StepsLeft = b - 1
	Fn7301(m, pt)
	a = m.M
	b = m.StepsLeft
	jU = bk - bl
	goto dj
dk:
	m.G0 = ah + 96
	jV = aa
	jW = ab
	jX = ac
	jY = ad
	jZ = ae
	j0 = af
	j1 = ai
	j2 = ag
	goto r
z:
	m.StepsLeft = b
	return j3
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, q7, q8, q9, ra, rb, W, rc, rd, re, rf, rg, rh, ri, rj, rk int32
	var rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA int32
	var bp, de, a4, l9, jA, ab, ac, ma, aw, V, jB, mb, ad, jC, df, P int32
	var ae, T, dg, Q, U, mc, aU, k, l, rB, rC, rD, rE, rF, rG, rH int32
	var j, rI, rJ, md, me, rK, rL, rM, es, R, et, g, rN, mf, rO, bL int32
	var eu, mg, mh, rP, ev, dh, cC, jD, mi, mj, ew, bA, aV, aW, aX, aY int32
	var aQ, rQ, rR, mk, rS, rT, ml, aL, rU, jE, mm, mn, rV, rW, cD, bq int32
	var rX, rY, jF, rZ, r0, r1, r2, r3, mo, r4, r5, ex, mp, r6, r7, r8 int32
	var r9, sa, sb, sc, mq, sd, se, jG, sf, mr, sg, sh, ms, si, sj, sk int32
	var sl, sm, sn, so, mt, sp, sq, sr, mu, mv, ss, jH, st, b8, su, sv int32
	var ey, sw, sx, sy, di, sz, sA, b9, mw, sB, sC, sD, jI, sE, dj, sF int32
	var sG, mx, sH, sI, jJ, sJ, dk, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var sK, sL, sM, eI, eJ, c, dl, af, aM, aN, f, Y, e, sN, sO, my int32
	var mz, eK, ba, sP, mA, sQ, sR, sS, mB, eL, sT, jK, mC, sU, sV, jL int32
	var eM, bb, n, sW, eN, sX, mD, mE, mF, mG, jM, sY, sZ, s0, cE, s1 int32
	var mH, jN, jO, s2, s3, s4, dm, s5, s6, mI, mJ, mK, mL, mM, jP, jQ int32
	var s7, s8, s9, mN, mO, ta, dn, mP, eO, do, ca, tb, mQ, mR, mS, jR int32
	var eP, tc, td, te, dp, tf, tg, eQ, th, ti, tj, eR, eS, tk, mT, tl int32
	var dq, bc, as, tm, tn, dr, to, mU, tp, jS, tq, tr, ts, tt, tu, mV int32
	var tv, tw, ds, mW, tx, ty, tz, tA, tB, tC, tD, mX, tE, mY, mZ, jT int32
	var tF, jU, m0, tG, tH, m1, tI, eT, tJ, m2, m3, tK, tL, m4, tM, m5 int32
	var tN, tO, tP, tQ, tR, tS, tT, m6, tU, tV, tW, m7, tX, m8, tY, m9 int32
	var tZ, jV, eU, bM, t0, t1, t2, eV, t3, eW, eX, eY, t4, t5, t6, na int32
	var t7, t8, nb, t9, nc, bB, eZ, br, e0, at, ua, jW, e1, nd, ne, ub int32
	var jX, nf, ng, cb, bd, d, be, bf, h, aR, i, uc, e2, ud, nh, ue int32
	var e3, uf, ug, uh, ui, uj, jY, uk, ul, um, ni, nj, nk, un, uo, up int32
	var uq, ur, us, ut, e4, uu, uv, uw, ux, dt, du, e5, uy, nl, uz, nm int32
	var uA, uB, jZ, uC, e6, uD, uE, nn, uF, cF, uG, no, j0, uH, uI, uJ int32
	var np, uK, j1, j2, j3, uL, uM, uN, uO, uP, uQ, j4, uR, uS, uT, j5 int32
	var uU, nq, uV, uW, nr, dv, ak, uX, e7, uY, ns, nt, e8, e9, uZ, nu int32
	var u0, u1, u2, nv, fa, u3, j6, nw, u4, u5, j7, u6, u7, u8, nx, fb int32
	var fc, fd, u9, va, vb, j8, vc, vd, ny, nz, j9, dw, dx, ve, ka, vf int32
	var vg, kb, nA, nB, nC, nD, bN, nE, bO, bP, kc, bs, kd, nF, nG, bC int32
	var a5, bQ, vh, nH, vi, ke, bD, bR, cG, vj, cH, nI, nJ, fe, ff, nK int32
	var fg, vk, cI, vl, vm, vn, dy, vo, vp, vq, kf, vr, nL, vs, nM, nN int32
	var nO, vt, nP, nQ, cc, cd, ce, dz, cf, cg, ch, vu, fh, nR, kg, kh int32
	var vv, nS, nT, nU, nV, nW, nX, nY, bg, nZ, n0, n1, vw, n2, n3, n4 int32
	var n5, n6, bE, bF, bG, fi, dA, n7, ki, bh, ci, bi, aZ, vx, fj, vy int32
	var vz, vA, a6, vB, n8, kj, a0, cJ, vC, bH, n9, cK, dB, kk, kl, vD int32
	var vE, cL, vF, vG, vH, dC, vI, vJ, vK, km, vL, oa, vM, ob, oc, vN int32
	var od, oe, bS, bT, cM, bU, bV, bW, bX, bY, vO, of, kn, vP, og, oh int32
	var bt, dD, oi, cj, ax, oj, cN, aq, cO, cP, cQ, vQ, ok, vR, vS, ol int32
	var om, vT, dE, au, ay, fk, vU, on, vV, fl, vW, vX, vY, vZ, v0, ko int32
	var v1, v2, v3, oo, op, oq, v4, v5, v6, v7, v8, v9, wa, fm, wb, wc int32
	var wd, we, dF, dG, fn, wf, or, wg, os, wh, wi, kp, wj, fo, wk, wl int32
	var ot, wm, cR, wn, ou, kq, wo, wp, wq, ov, wr, kr, ks, kt, ws, wt int32
	var wu, wv, ww, wx, ku, wy, wz, wA, kv, wB, ow, a1, wC, wD, wE, wF int32
	var wG, a7, wH, ox, oy, bu, bj, bv, bZ, oz, ck, cl, a8, oA, wI, fp int32
	var oB, aS, kw, wJ, wK, wL, fq, wM, bw, wN, fr, b0, wO, wP, wQ, b1 int32
	var wR, wS, wT, kx, wU, oC, wV, wW, wX, ky, wY, oD, wZ, cS, fs, oE int32
	var oF, oG, oH, oI, cT, kz, ft, fu, fv, w0, oJ, oK, fw, fx, fy, fz int32
	var fA, fB, w1, dH, dI, cU, cV, cW, cm, cX, oL, cY, aO, cZ, bk, bl int32
	var bm, bn, w2, fC, w3, oM, w4, oN, w5, w6, w7, w8, w9, oO, xa, xb int32
	var fD, oP, xc, xd, xe, xf, xg, xh, xi, oQ, xj, xk, kA, xl, oR, xm int32
	var xn, oS, xo, xp, xq, xr, xs, xt, xu, oT, xv, xw, xx, oU, xy, oV int32
	var bo, xz, xA, xB, oW, xC, xD, xE, xF, xG, oX, xH, xI, fE, oY, xJ int32
	var fF, xK, xL, xM, xN, xO, xP, xQ, xR, oZ, xS, xT, kB, xU, o0, xV int32
	var xW, kC, xX, xY, xZ, x0, x1, x2, o1, x3, x4, x5, o2, x6, bI, x7 int32
	var o3, b2, b3, bx, kD, kE, dJ, c0, bJ, x8, x9, ya, by, yb, yc, fG int32
	var yd, ye, yf, c1, yg, o4, dK, yh, o5, o6, fH, dL, fI, yi, kF, o7 int32
	var o8, o9, pa, pb, pc, fJ, fK, fL, fM, fN, fO, yj, pd, fP, c2, dM int32
	var dN, c3, ah, pe, dO, ag, dP, dQ, dR, pf, dS, yk, pg, dT, fQ, fR int32
	var yl, ph, ym, fS, yn, yo, yp, yq, yr, kG, ys, yt, yu, pi, pj, pk int32
	var yv, yw, yx, yy, yz, yA, yB, fT, yC, yD, yE, yF, dU, dV, fU, yG int32
	var pl, yH, pm, yI, yJ, kH, yK, fV, yL, yM, pn, yN, c4, yO, po, kI int32
	var yP, yQ, yR, pp, yS, kJ, kK, kL, yT, yU, yV, yW, yX, yY, kM, yZ int32
	var y0, y1, kN, y2, pq, y3, pr, y4, ps, pt, kO, Z, ai, y5, kP, y6 int32
	var y7, y8, y9, za, fW, zb, zc, zd, ze, fX, kQ, kR, kS, zf, zg, zh int32
	var zi, zj, zk, zl, zm, pu, pv, pw, zn, zo, px, zp, zq, zr, zs, zt int32
	var zu, zv, fY, zw, zx, zy, py, zz, fZ, zA, pz, kT, pA, pB, pC, pD int32
	var aj, ar, cn, pE, pF, a9, pG, pH, co, al, am, aT, aP, zB, dW, zC int32
	var cp, zD, zE, zF, zG, pI, zH, zI, kU, zJ, pJ, zK, kV, zL, zM, pK int32
	var f0, zN, pL, pM, kW, zO, zP, b4, pN, pO, zQ, pP, f1, c5, S, an int32
	var zR, zS, pQ, pR, f2, zT, pS, zU, pT, zV, zW, f3, zX, zY, pU, pV int32
	var zZ, f4, pW, pX, pY, z0, f5, kX, kY, z1, z2, z3, cq, pZ, bK, c6 int32
	var z4, f6, z5, f7, z6, z7, z8, z9, Aa, Ab, kZ, Ac, Ad, Ae, f8, k0 int32
	var k1, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, p0, An, Ao, p1, Ap, Aq, Ar int32
	var As, At, Au, Av, k2, Aw, Ax, Ay, p2, Az, f9, AA, AB, AC, ga, AD int32
	var p3, p4, AE, p5, p6, AF, AG, gb, k3, AH, AI, AJ, dX, p7, dY, AK int32
	var p8, p9, gc, gd, AL, AM, AN, AO, AP, AQ, k4, AR, AS, AT, ge, k5 int32
	var k6, AU, AV, AW, AX, AY, AZ, A0, A1, qa, A2, A3, qb, A4, A5, A6 int32
	var A7, A8, A9, Ba, k7, Bb, Bc, Bd, qc, Be, gf, Bf, c7, k8, cr, c8 int32
	var dZ, Bg, gg, Bh, Bi, Bj, gh, Bk, qd, k9, Bl, la, Bm, qe, Bn, qf int32
	var Bo, qg, qh, qi, qj, qk, lb, lc, ld, bz, Bp, ql, qm, gi, le, b5 int32
	var Bq, qn, qo, b6, lf, qp, c9, d0, qq, Br, Bs, qr, da, cs, Bt, Bu int32
	var Bv, db, Bw, Bx, By, gj, Bz, BA, BB, d1, BC, BD, qs, qt, d2, qu int32
	var lg, BE, qv, gk, qw, qx, qy, qz, qA, lh, gl, qB, gm, gn, BF, li int32
	var gp, qC, qD, qE, qF, qG, ct, gq, cu, cv, cw, cx, b7, cy, cz, BG int32
	var d3, BH, qH, BI, lj, BJ, BK, BL, BM, BN, lk, BO, BP, BQ, ll, qI int32
	var qJ, BR, BS, BT, BU, BV, BW, BX, qK, BY, gr, BZ, cA, B0, B1, B2 int32
	var B3, B4, B5, qL, B6, B7, lm, B8, qM, B9, ln, Ca, gs, lo, lp, Cb int32
	var qN, qO, Cc, Cd, Ce, Cf, Cg, Ch, Ci, lq, Cj, Ck, Cl, Cm, Cn, qP int32
	var Co, Cp, Cq, Cr, Cs, gt, Ct, Cu, Cv, Cw, gu, lr, ls, lt, Cx, Cy int32
	var Cz, CA, CB, CC, CD, CE, qQ, qR, qS, CF, CG, qT, CH, CI, CJ, CK int32
	var CL, CM, CN, gv, CO, CP, CQ, qU, CR, gw, CS, qV, qW, gx, lu, gy int32
	var gz, gA, gB, gC, gD, gE, CT, qX, qY, qZ, ao, a2, a3, az, aA, aB int32
	var aC, ap, av, aD, aE, aF, aG, aH, aI, aJ, aK, CU, q0, d4, cB, CV int32
	var dc, CW, CX, CY, q1, CZ, C0, C1, lv, C2, q2, q3, q4, lw, lx, q5 int32
	var C3, q6, d5, d6, dd, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, C4, ly, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, C5, C6, g2, C7, C8, C9, lz, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, Da, Db, hs, Dc, Dd, De, lA, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, Df, Dg, hS, Dh, Di, Dj, lB, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, Dk, Dl, ij, Dm, Dn, Do, lC, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, iI, Dp, Dq, iJ, Dr, Ds, Dt, lD, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, Du, Dv, i9, Dw, Dx, Dy, lE, ja, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, Dz, DA, jz, DB, DC, DD, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4 int32
	var l5, l6, l7, DE, DF, l8, DG, DH, DI, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, DJ, DK, DL, DM, DN, DO, X, DP, DQ, DR int32
	aa = 0
	q7 = m.G1
	if q7 == 2 {
		goto ad
	}
	bp = l0
	de = l1
	a4 = l2
	l9 = aa
	jA = aa
	ab = aa
	ac = aa
	ma = aa
	aw = aa
	V = aa
	jB = aa
	mb = aa
	ad = aa
	jC = aa
	df = aa
	P = aa
	ae = aa
	T = aa
	dg = aa
	Q = aa
	U = aa
	mc = aa
	aU = aa
	k = aa
	l = aa
ae:
	rB = m.G1
	if rB == 2 {
		goto af
	}
	j = aa
ag:
	rI = m.G1
	if rI == 0 {
		goto ah
	}
	es = l9
	R = ma
	et = mb
	g = mc
ai:
	rN = m.G1
	if rN == 0 {
		goto aj
	}
	ew = bp
	bA = de
	aV = es
	aW = jA
	aX = jB
	aY = et
	aQ = jC
ak:
	rQ = m.G1
	if rQ|ew == 0 {
		aL = aQ >> 1
		goto al
	}
	rR = m.G1
	mk = 0
	if base.B2i32(rR == mk)|base.B2i32(j == mk) != 0 {
		goto am
	}
	ml = dg
an:
	aL = ml
al:
	rU = m.G1
	if rU == 0 {
		goto ao
	}
	cD = ew
	bq = df
ap:
	rX = m.G1
	if rX == 0 {
		goto aq
	}
ar:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(j == 1) != 0 {
		goto as
	}
	jH = a4
at:
	st = m.G1
	if st == 0 {
		d5 = cD
		d6 = bA
		dd = jH
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = bq
		ej = P
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	b8 = jH
au:
	su = m.G1
	if su == 0 {
		goto av
	}
	ey = cD
aw:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(j == 2) != 0 {
		goto ax
	}
	di = ey
ay:
	sz = m.G1
	sA = m.G1
	if sA != 0 {
		goto az
	}
	b9 = base.B2i32(R == 0)
aA:
	if b9 != 0 {
		goto aB
	}
	mw = 1
aC:
	if mw != 0 {
		goto aD
	}
	dj = di
aE:
	sF = m.G1
	if sF == 0 {
		goto aF
	}
aG:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(j == 4) != 0 {
		goto aH
	}
	jJ = b8
aI:
	sJ = m.G1
	if sJ == 0 {
		d5 = dj
		d6 = b9
		dd = jJ
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = bq
		ej = P
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	dk = dj
	ez = b9
	eA = jJ
	eB = aV
	eC = aW
	eD = aX
	eE = aY
	eF = aQ
	eG = bq
	eH = aL
u:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(j == 5) != 0 {
		goto aJ
	}
aK:
	sM = m.G1
	if sM == 0 {
		goto aL
	}
	eI = dk
	eJ = ez
	c = eA
	dl = eB
	af = eC
	aM = eD
	aN = eE
	f = eF
	Y = eG
	e = eH
g:
	sN = m.G1
	if sN == 0 {
		goto aM
	}
	eK = eI
	ba = eJ
aN:
	sP = m.G1
	if ba != 0 {
		goto aO
	}
	mA = 1
aP:
	if mA != 0 {
		goto aQ
	}
	eL = eK
aR:
	sT = m.G1
	if sT == 0 {
		goto aS
	}
	eM = eL
	bb = dl
	n = aU
aT:
	sW = m.G1
	if sW == 0 {
		goto aU
	}
	eN = eM
aV:
	sX = m.G1
	if sX == 0 {
		goto aW
	}
	jM = eN
aX:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(j == 7) != 0 {
		goto aY
	}
	cE = aw
aZ:
	s1 = m.G1
	if s1 == 0 {
		goto a0
	}
	jN = jM
	jO = cE
a1:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(j == 8) != 0 {
		goto a2
	}
	dm = jO
a3:
	s5 = m.G1
	if s5 == 0 {
		goto a4
	}
	mL = jN
	mM = dm
a5:
	jP = mL
	jQ = mM
a6:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(j == 9) != 0 {
		goto a7
	}
a8:
	s9 = m.G1
	if s9 == 0 {
		goto a9
	}
	mN = jP
	mO = jQ
ba:
	ta = m.G1
	if ta == 0 {
		goto bb
	}
	eO = mN
	do = ba
	ca = mO
bc:
	tb = m.G1
	if tb == 0 {
		goto bd
	}
	eP = eO
be:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(j == 10) != 0 {
		goto bf
	}
	dp = ca
bg:
	tf = m.G1
	if tf == 0 {
		goto bh
	}
	eQ = eP
bi:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(j == 11) != 0 {
		goto bj
	}
bk:
	tj = m.G1
	if tj == 0 {
		goto bl
	}
	eR = eQ
	eS = dp
v:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(j == 12) != 0 {
		goto bm
	}
bn:
	dq = eR
	bc = do
	as = eS
e:
	tm = m.G1
	if tm == 0 {
		goto bo
	}
	dr = dq
bp:
	to = m.G1
	if dr != 0 {
		goto bq
	}
	mU = 1
br:
	if mU != 0 {
		goto bs
	}
	eW = dr
	eX = bb
	eY = af
bt:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(j == 15) != 0 {
		goto bu
	}
bv:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(j == 16) != 0 {
		goto bw
	}
	nb = eW
bx:
	t9 = m.G1
	if t9 != 0 {
		goto by
	}
	nc = as
bz:
	bB = nb
	eZ = bc
	br = nc
	e0 = eY
	at = as
h:
	ua = m.G1
	if ua == 0 {
		goto bA
	}
	cb = eZ
	bd = e0
	d = ab
	be = ac
	bf = aM
	h = aN
	aR = ad
	i = ae
bB:
	uc = m.G1
	if uc == 0 {
		goto bC
	}
	e2 = V
bD:
	ud = m.G1
	if R != 0 {
		goto bE
	}
	nh = 1
bF:
	if nh != 0 {
		goto bG
	}
	dv = cb
	ak = e2
bH:
	uX = m.G1
	if uX != 0 {
		goto bI
	}
	e7 = dv & 3145728
bJ:
	uY = m.G1
	if uY == 0 {
		goto bK
	}
	e8 = e7
	e9 = dv
bL:
	uZ = m.G1
	if e9 != 0 {
		goto bM
	}
	nu = 1
bN:
	if nu != 0 {
		goto bO
	}
	fa = e8
bP:
	u3 = m.G1
	if u3 == 0 {
		goto bQ
	}
	fb = fa
	fc = e9
	fd = br
bR:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(j == 19) != 0 {
		goto bS
	}
	j8 = fb
bT:
	vc = m.G1
	if vc == 0 {
		goto bU
	}
	nz = fc
bV:
	j9 = j8
	dw = nz
	dx = fd
bW:
	ve = m.G1
	if ve != 0 {
		goto bX
	}
	ka = base.B2i32(j9 == 1048576)
bY:
	vf = m.G1
	if vf == 0 {
		goto bZ
	}
	nA = ka
	nB = dw
	nC = dx
	nD = bd
	bN = aR
	nE = T
	bO = U
b0:
	bP = nA
	kc = nB
	bs = nC
	kd = nD
	nF = be
	nG = R
	bC = bf
	a5 = Y
	bQ = nE
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = m.G1
	if vh == 0 {
		goto b2
	}
	ke = kc
	bD = kd
	bR = nF
	cG = nG
b3:
	vj = m.G1
	if vj == 0 {
		goto b4
	}
	fg = ke
b5:
	vk = m.G1
	if vk == 0 {
		goto b6
	}
	cI = fg
b7:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(j == 20) != 0 {
		goto b8
	}
	dy = bC
b9:
	vo = m.G1
	if vo == 0 {
		goto ca
	}
	nN = cI
	nO = dy
cb:
	vt = m.G1
	if vt == 0 {
		goto cc
	}
	nP = nN
	nQ = bQ
cd:
	cc = bP
	cd = nP
	ce = bR
	dz = cG
	cf = nO
	cg = a5
	ch = nQ
f:
	vu = m.G1
	if vu == 0 {
		goto ce
	}
	kg = bs
	kh = dz
cf:
	vv = m.G1
	if vv == 0 {
		ao = cc
		a2 = cd
		a3 = kg
		az = bD
		aA = ce
		aB = kh
		aC = at
		ap = ak
		av = cf
		aD = bN
		aE = cg
		aF = P
		aG = ch
		aH = Q
		aI = bO
		aJ = k
		aK = l
		goto b
	}
	nS = cc
	nT = cd
	nU = kg
	nV = bD
	nW = ce
	nX = kh
	nY = cf
	bg = bN
	nZ = cg
	n0 = ch
	n1 = bO
cg:
	vw = m.G1
	if vw == 0 {
		goto ch
	}
	n3 = nS
	n4 = nT
	n5 = nU
	n6 = nX
	bE = n0
	bF = n1
ci:
	bG = n3
	fi = n4
	dA = n5
	n7 = nV
	ki = nW
	bh = n6
	ci = at
	bi = nY
	aZ = nZ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = m.G1
	if vx != 0 {
		goto ck
	}
	fj = g + 12
cl:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(j == 21) != 0 {
		goto cm
	}
	a6 = fj
cn:
	vB = m.G1
	if vB == 0 {
		goto co
	}
	kj = fi
	a0 = dA
	cJ = ki
cp:
	vC = m.G1
	if vC == 0 {
		goto cq
	}
	kl = kj
cr:
	vD = m.G1
	if vD == 0 {
		goto cs
	}
	cL = kl
ct:
	vF = m.G1
	if base.B2i32(vF == 0)|base.B2i32(j == 22) != 0 {
		goto cu
	}
	dC = bi
cv:
	vI = m.G1
	if vI == 0 {
		goto cw
	}
	ob = cL
	oc = dC
cx:
	vN = m.G1
	if vN == 0 {
		goto cy
	}
	od = ob
	oe = bh
cz:
	bS = bG
	bT = od
	cM = a6
	bU = cJ
	bV = oe
	bW = ci
	bX = oc
	bY = aZ
c:
	vO = m.G1
	if vO == 0 {
		goto cA
	}
	kn = cM
cB:
	vP = m.G1
	if vP == 0 {
		ao = bS
		a2 = bT
		a3 = a0
		az = kn
		aA = bU
		aB = bV
		aC = bW
		ap = ak
		av = bX
		aD = bg
		aE = bY
		aF = P
		aG = bE
		aH = Q
		aI = bF
		aJ = k
		aK = l
		goto b
	}
	og = bS
	oh = bT
	bt = a0
	dD = kn
	oi = bU
	cj = bV
	ax = bW
	oj = ak
	cN = bX
	aq = bg
	cO = bY
	cP = bE
	cQ = bF
cC:
	vQ = m.G1
	if vQ == 0 {
		goto cD
	}
	dE = og
	au = oh
	ay = oi
	fk = oj
cE:
	vU = m.G1
	if cj != 0 {
		goto cF
	}
	on = 1
cG:
	if on != 0 {
		goto cH
	}
	a1 = fk
cI:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(j == 24) != 0 {
		goto cJ
	}
cK:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(j == 25) != 0 {
		goto cL
	}
	a7 = dD
cM:
	wH = m.G1
	if wH == 0 {
		goto cN
	}
	ox = dE
	oy = cj
	bu = P
	bj = cP
	bv = cQ
cO:
	bZ = ox
	oz = bt
	ck = oy
	cl = cN
	a8 = cO
	oA = Q
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wI = m.G1
	if wI == 0 {
		goto cQ
	}
	aS = oz
	kw = oA
cR:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(j == 26) != 0 {
		goto cS
	}
	fq = bZ
cT:
	wM = m.G1
	if wM != 0 {
		goto cU
	}
	bw = base.B2i32(fq != aS)
cV:
	wN = m.G1
	if wN == 0 {
		goto cW
	}
	fr = fq
	b0 = ck
cX:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(j == 27) != 0 {
		goto cY
	}
	b1 = cl
cZ:
	wR = m.G1
	if wR == 0 {
		goto c0
	}
	oF = fr
	oG = aS
	oH = b0
	oI = a8
c1:
	cT = oF
	kz = oG
	ft = oH
	fu = b1
	fv = oI
w:
	w0 = m.G1
	if w0 == 0 {
		goto c2
	}
	oK = kz
c3:
	fw = cT
	fx = oK
	fy = ft
	fz = fu
	fA = fv
	fB = bw
x:
	w1 = m.G1
	if w1 == 0 {
		goto c4
	}
	dH = fw
	dI = au
	cU = fx
	cV = a7
	cW = ay
	cm = fy
	cX = ax
	oL = a1
	cY = fz
	aO = aq
	cZ = fA
	bk = bu
	bl = bj
	bm = fB
	bn = bv
c5:
	w2 = m.G1
	if w2 != 0 {
		goto c6
	}
	fC = 0
c7:
	w3 = m.G1
	if cm != 0 {
		goto c8
	}
	oM = 1
c9:
	if oM != 0 {
		goto da
	}
	bo = fC
db:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(j == 29) != 0 {
		goto dc
	}
dd:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(j == 30) != 0 {
		goto de
	}
	bI = dI
df:
	x7 = m.G1
	if x7 == 0 {
		goto dg
	}
	o3 = dH
	b2 = cW
	b3 = cm
dh:
	bx = o3
	kD = cU
	kE = cV
	dJ = cX
	c0 = cY
	bJ = cZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(j == 31) != 0 {
		goto dj
	}
	by = kD
dk:
	yb = m.G1
	if yb == 0 {
		goto dl
	}
	fG = kE
dm:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(j == 32) != 0 {
		goto dn
	}
	c1 = c0
do:
	yg = m.G1
	if yg == 0 {
		goto dp
	}
	o8 = bx
	o9 = by
	pa = fG
	pb = dJ
	pc = bJ
dq:
	fJ = o8
	fK = o9
	fL = pa
	fM = pb
	fN = c1
	fO = pc
y:
	yj = m.G1
	if yj == 0 {
		goto dr
	}
	pd = fJ
	fP = bI
	c2 = fK
	dM = fL
	dN = b2
	c3 = b3
	ah = fM
	pe = bo
	dO = fN
	ag = aO
	dP = fO
	dQ = bk
	dR = bl
	pf = bm
	dS = bn
ds:
	yk = m.G1
	if yk == 0 {
		goto dt
	}
	dT = pd
	fQ = pe
	fR = pf
du:
	yl = m.G1
	if c3 != 0 {
		goto dv
	}
	ph = 1
dw:
	if ph != 0 {
		goto dx
	}
	kO = fP
	Z = fQ
	ai = fR
dy:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(j == 34) != 0 {
		goto dz
	}
	fZ = kO
dA:
	zA = m.G1
	if zA == 0 {
		goto dB
	}
	pA = dT
	pB = fZ
	pC = dM
	pD = dQ
	aj = dR
	ar = l
dC:
	cn = pA
	pE = pB
	pF = c2
	a9 = pC
	pG = dN
	pH = c3
	co = dO
	al = dP
	am = pD
	aT = dS
	aP = k
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = m.G1
	if zB == 0 {
		goto dE
	}
	f1 = pE
	c5 = pF
	S = pG
	an = pH
dF:
	zR = m.G1
	if zR == 0 {
		goto dG
	}
	f2 = f1
dH:
	zT = m.G1
	if d != 0 {
		goto dI
	}
	pS = 1
dJ:
	if pS != 0 {
		goto dK
	}
	cq = cn
	pZ = f2
	bK = c5
	c6 = co
dL:
	z4 = m.G1
	if z4 != 0 {
		goto dM
	}
	f6 = base.B2i32(a9 != 1)
dN:
	z5 = m.G1
	if z5 == 0 {
		goto dO
	}
	f7 = f6
dP:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(j == 37) != 0 {
		goto dQ
	}
	f9 = f7
dR:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(j == 38) != 0 {
		goto dS
	}
	ga = c6
dT:
	AD = m.G1
	if AD == 0 {
		goto dU
	}
	gb = cq
	k3 = f9
dV:
	AH = m.G1
	if base.B2i32(AH == 0)|base.B2i32(j == 39) != 0 {
		goto dW
	}
dX:
	AJ = m.G1
	if AJ == 0 {
		goto dY
	}
	dX = gb
	p7 = k3
	dY = ga
dZ:
	AK = m.G1
	if AK == 0 {
		goto d0
	}
	gc = p7
	gd = a9
d1:
	AL = m.G1
	if base.B2i32(AL == 0)|base.B2i32(j == 40) != 0 {
		goto d2
	}
	gf = gc
d3:
	Bf = m.G1
	if Bf == 0 {
		goto d4
	}
	c7 = dX
	k8 = gf
	cr = bK
	c8 = gd
	dZ = dY
z:
	Bg = m.G1
	if Bg != 0 {
		goto d5
	}
	gg = cr - c7
d6:
	Bh = m.G1
	if base.B2i32(Bh == 0)|base.B2i32(j == 41) != 0 {
		goto d7
	}
	gh = dZ
d8:
	Bk = m.G1
	if Bk == 0 {
		goto d9
	}
	qg = c7
	qh = gg
	qi = am
ea:
	qj = qg
	qk = qh
	lb = cr
	lc = c8
	ld = gh
	bz = qi
eb:
	Bp = m.G1
	if Bp == 0 {
		goto ec
	}
	gi = qj
	le = qk
	b5 = aT
ed:
	Bq = m.G1
	if Bq == 0 {
		goto ee
	}
	qn = gi
	qo = lc
ef:
	b6 = qn
	lf = le
	qp = lb
	c9 = qo
	d0 = ld
	qq = aP
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Br = m.G1
	if Br == 0 {
		goto eh
	}
	da = qp
	cs = qq
ei:
	Bt = m.G1
	if Bt == 0 {
		goto ej
	}
	db = lf
ek:
	Bw = m.G1
	if base.B2i32(Bw == 0)|base.B2i32(j == 42) != 0 {
		goto el
	}
	gj = d0
em:
	Bz = m.G1
	if Bz == 0 {
		goto en
	}
	qs = db
	qt = da
eo:
	d2 = qs
	qu = qt
	lg = gj
ep:
	BE = m.G1
	if BE == 0 {
		goto eq
	}
	qx = b6
	qy = qu
	qz = c9
er:
	qA = qx
	lh = d2
	gl = qy
	qB = qz
	gm = lg
	gn = cs
es:
	BF = m.G1
	if BF == 0 {
		goto et
	}
	qD = qA
	qE = lh
	qF = qB
	qG = al
eu:
	ct = qD
	gq = qE
	cu = gl
	cv = qF
	cw = gm
	cx = qG
	b7 = bz
	cy = b5
	cz = gn
i:
	BG = m.G1
	if BG != 0 {
		goto ev
	}
	d3 = base.B2i32(S == 0)
ew:
	BH = m.G1
	if BH == 0 {
		goto ex
	}
ey:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(j == 43) != 0 {
		goto ez
	}
A:
	Cn = m.G1
	if base.B2i32(Cn == 0)|base.B2i32(j == 44) != 0 {
		goto eA
	}
	gw = d3
eB:
	CS = m.G1
	if CS == 0 {
		goto eC
	}
	qW = gw
eD:
	gx = ct
	lu = qW
	gy = cu
	gz = cv
	gA = cw
	gB = cx
	gC = b7
	gD = cy
	gE = cz
B:
	CT = m.G1
	if CT == 0 {
		goto eE
	}
	qZ = lu
eF:
	ao = gx
	a2 = qZ
	a3 = gy
	az = gz
	aA = S
	aB = an
	aC = ah
	ap = Z
	av = gA
	aD = ag
	aE = gB
	aF = gC
	aG = aj
	aH = ai
	aI = gD
	aJ = gE
	aK = ar
b:
	CU = m.G1
	if CU == 0 {
		goto eG
	}
	d4 = a2
	cB = a3
eH:
	CV = m.G1
	if CV == 0 {
		goto eI
	}
	dc = d4
eJ:
	CW = m.G1
	if base.B2i32(CW == 0)|base.B2i32(j == 45) != 0 {
		goto eK
	}
	q1 = ao
eL:
	CZ = m.G1
	if CZ == 0 {
		goto eM
	}
	q4 = q1
eN:
	lw = q4
	lx = dc
C:
	if ap != 0 {
		goto eO
	}
	q5 = c
eP:
	C3 = m.G1
	if C3 != 0 {
		goto eQ
	}
	q6 = q5
eR:
	d5 = lw
	d6 = lx
	dd = q6
	d7 = cB
	d8 = az
	d9 = d
	ea = aA
	eb = aB
	ec = aC
	ed = ap
	ee = av
	ef = h
	eg = aD
	eh = f
	ei = aE
	ej = aF
	ek = i
	el = aG
	em = e
	en = aH
	eo = aI
	ep = n
	eq = aJ
	er = aK
d:
	C4 = m.G1
	if C4 == 0 {
		goto eS
	}
	ly = d5
	gF = d6
	gG = dd
	gH = d7
	gI = d8
	gJ = d9
	gK = ea
	gL = eb
	gM = ec
	gN = ed
	gO = ee
	gP = ef
	gQ = eg
	gR = eh
	gS = ei
	gT = ej
	gU = ek
	gV = el
	gW = em
	gX = en
	gY = eo
	gZ = ep
	g0 = eq
	g1 = er
D:
	C5 = m.G1
	if C5 == 0 {
		goto eT
	}
	g2 = ly
eU:
	C7 = m.G1
	if base.B2i32(C7 == 0)|base.B2i32(j == 46) != 0 {
		goto eV
	}
eW:
	C9 = m.G1
	if C9 == 0 {
		goto eX
	}
	lz = g2
	g3 = gF
	g4 = gG
	g5 = gH
	g6 = j
	g7 = gI
	g8 = gJ
	g9 = gK
	ha = gL
	hb = gM
	hc = gN
	hd = gO
	he = gP
	hf = gQ
	hg = gR
	hh = gS
	hi = gT
	hj = gU
	hk = gV
	hl = gW
	hm = gX
	hn = gY
	ho = g
	hp = gZ
	hq = g0
	hr = g1
E:
	Da = m.G1
	if Da == 0 {
		goto eY
	}
	hs = lz
eZ:
	Dc = m.G1
	if base.B2i32(Dc == 0)|base.B2i32(g6 == 47) != 0 {
		goto e0
	}
e1:
	De = m.G1
	if De == 0 {
		goto e2
	}
	lA = hs
	ht = g3
	hu = g4
	hv = g5
	hw = g6
	hx = g7
	hy = g8
	hz = g9
	hA = ha
	hB = hb
	hC = hc
	hD = hd
	hE = he
	hF = hf
	hG = hg
	hH = hh
	hI = hi
	hJ = hj
	hK = hk
	hL = hl
	hM = hm
	hN = hn
	hO = ho
	hP = hp
	hQ = hq
	hR = hr
F:
	Df = m.G1
	if Df == 0 {
		goto e3
	}
	hS = lA
e4:
	Dh = m.G1
	if base.B2i32(Dh == 0)|base.B2i32(hw == 48) != 0 {
		goto e5
	}
e6:
	Dj = m.G1
	if Dj == 0 {
		goto e7
	}
	lB = hS
	hT = ht
	hU = hu
	hV = hv
	hW = hw
	hX = hx
	hY = hy
	hZ = hz
	h0 = hA
	h1 = hB
	h2 = hC
	h3 = hD
	h4 = hE
	h5 = hF
	h6 = hG
	h7 = hH
	h8 = hI
	h9 = hJ
	ia = hK
	ib = hL
	ic = hM
	id = hN
	ie = hO
	ig = hP
	ih = hQ
	ii = hR
G:
	Dk = m.G1
	if Dk == 0 {
		goto e8
	}
	ij = lB
e9:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(hW == 49) != 0 {
		goto fa
	}
fb:
	Do = m.G1
	if Do == 0 {
		goto fc
	}
	lC = ij
	ik = hT
	il = hU
	im = hV
	in = hW
	io = hX
	ip = hY
	iq = hZ
	ir = h0
	is = h1
	it = h2
	iu = h3
	iv = h4
	iw = h5
	ix = h6
	iy = h7
	iz = h8
	iA = h9
	iB = ia
	iC = ib
	iD = ic
	iE = id
	iF = ie
	iG = ig
	iH = ih
	iI = ii
H:
	Dp = m.G1
	if Dp == 0 {
		goto fd
	}
	iJ = lC
fe:
	Dr = m.G1
	if base.B2i32(Dr == 0)|base.B2i32(in == 50) != 0 {
		goto ff
	}
fg:
	Dt = m.G1
	if Dt == 0 {
		goto fh
	}
	lD = iJ
	iK = ik
	iL = il
	iM = im
	iN = in
	iO = io
	iP = ip
	iQ = iq
	iR = ir
	iS = is
	iT = it
	iU = iu
	iV = iv
	iW = iw
	iX = ix
	iY = iy
	iZ = iz
	i0 = iA
	i1 = iB
	i2 = iC
	i3 = iD
	i4 = iE
	i5 = iF
	i6 = iG
	i7 = iH
	i8 = iI
I:
	Du = m.G1
	if Du == 0 {
		goto fi
	}
	i9 = lD
fj:
	Dw = m.G1
	if base.B2i32(Dw == 0)|base.B2i32(iN == 51) != 0 {
		goto fk
	}
fl:
	Dy = m.G1
	if Dy == 0 {
		goto fm
	}
	lE = i9
	ja = iK
	jb = iL
	jc = iM
	jd = iN
	je = iO
	jf = iP
	jg = iQ
	jh = iR
	ji = iS
	jj = iT
	jk = iU
	jl = iV
	jm = iW
	jn = iX
	jo = iY
	jp = iZ
	jq = i0
	jr = i1
	js = i2
	jt = i3
	ju = i4
	jv = i5
	jw = i6
	jx = i7
	jy = i8
J:
	Dz = m.G1
	if Dz == 0 {
		goto fn
	}
	jz = lE
fo:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(jd == 52) != 0 {
		goto fp
	}
fq:
	DD = m.G1
	if DD == 0 {
		goto fr
	}
	lF = jz
	lG = ja
	lH = jb
	lI = jc
	lJ = jd
	lK = je
	lL = jf
	lM = jg
	lN = jh
	lO = ji
	lP = jj
	lQ = jk
	lR = jl
	lS = jm
	lT = jn
	lU = jo
	lV = jp
	lW = jq
	lX = jr
	lY = js
	lZ = jt
	l3 = ju
	l4 = jv
	l5 = jw
	l6 = jx
	l7 = jy
K:
	DE = m.G1
	if DE == 0 {
		goto fs
	}
	l8 = lF
ft:
	DG = m.G1
	if base.B2i32(DG == 0)|base.B2i32(lJ == 53) != 0 {
		goto fu
	}
fv:
	DI = m.G1
	if DI == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 100
	rb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(rb)))
	rc = *(*int32)(unsafe.Add(a, uint32(W)))
	rd = *(*int32)(unsafe.Add(a, uint32(W)+8))
	re = *(*int32)(unsafe.Add(a, uint32(W)+12))
	rf = *(*int32)(unsafe.Add(a, uint32(W)+16))
	rg = *(*int32)(unsafe.Add(a, uint32(W)+20))
	rh = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ri = *(*int32)(unsafe.Add(a, uint32(W)+28))
	rj = *(*int32)(unsafe.Add(a, uint32(W)+32))
	rk = *(*int32)(unsafe.Add(a, uint32(W)+36))
	rl = *(*int32)(unsafe.Add(a, uint32(W)+40))
	rm = *(*int32)(unsafe.Add(a, uint32(W)+44))
	rn = *(*int32)(unsafe.Add(a, uint32(W)+48))
	ro = *(*int32)(unsafe.Add(a, uint32(W)+52))
	rp = *(*int32)(unsafe.Add(a, uint32(W)+56))
	rq = *(*int32)(unsafe.Add(a, uint32(W)+60))
	rr = *(*int32)(unsafe.Add(a, uint32(W)+64))
	rs = *(*int32)(unsafe.Add(a, uint32(W)+68))
	rt = *(*int32)(unsafe.Add(a, uint32(W)+72))
	ru = *(*int32)(unsafe.Add(a, uint32(W)+76))
	rv = *(*int32)(unsafe.Add(a, uint32(W)+80))
	rw = *(*int32)(unsafe.Add(a, uint32(W)+84))
	rx = *(*int32)(unsafe.Add(a, uint32(W)+88))
	ry = *(*int32)(unsafe.Add(a, uint32(W)+92))
	rz = *(*int32)(unsafe.Add(a, uint32(W)+96))
	rA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bp = rc
	de = rA
	a4 = rd
	l9 = re
	jA = rf
	ab = rg
	ac = rh
	ma = ri
	aw = rj
	V = rk
	jB = rl
	mb = rm
	ad = rn
	jC = ro
	df = rp
	P = rq
	ae = rr
	T = rs
	dg = rt
	Q = ru
	U = rv
	mc = rw
	aU = rx
	k = ry
	l = rz
	goto ae
a:
	DJ = m.G2
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = O
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN + 4
	DO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+96)) = N
	DP = m.G2
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(DP))) = DR + 100
	m.StepsLeft = b
	return 0
af:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	j = rH
	goto ag
ah:
	rJ = m.G0
	md = rJ - 16
	m.G0 = md
	me = 0
	rK = *(*int32)(unsafe.Add(a, _consts[1]))
	rL = *(*int32)(unsafe.Add(a, uint32(rK+8)))
	m.StepsLeft = b - 1
	rM = Fn6142(m, rL)
	a = m.M
	b = m.StepsLeft
	es = me
	R = base.B2i32(rM != me)
	et = base.B2i32(bp < 0)
	g = md
	goto ai
aj:
	if et != 0 {
		dk = bp
		ez = de
		eA = a4
		eB = es
		eC = jA
		eD = jB
		eE = et
		eF = jC
		eG = df
		eH = dg
		goto u
	}
	mf = 2
	if bp != 0 {
		goto fx
	}
	bL = es
	eu = mf
fy:
	mg = base.B2i32(uint32(bL) < uint32(bp))
	if mg == 0 {
		ev = mg
		dh = mf
		cC = bL
		goto fz
	}
	mh = bL << 2
	rP = *(*int32)(unsafe.Add(a, uint32(mh+de)))
	ev = mh
	dh = rP
	cC = bL + 1
fz:
	jD = base.B2i32(cC != bp)
	if cC != bp {
		dk = bp
		ez = jD
		eA = a4
		eB = bL
		eC = eu
		eD = cC
		eE = ev
		eF = dh
		eG = df
		eH = dg
		goto u
	}
	mi = base.B2i32(bp == 2)
	if mi == 0 {
		goto fA
	}
	ew = base.B2i32(dh&1 == 0)
	bA = jD
	aV = bL
	aW = eu
	aX = cC
	aY = ev
	aQ = dh
	goto ak
fx:
	rO = *(*int32)(unsafe.Add(a, uint32(de)))
	bL = 1
	eu = rO
	goto fy
fA:
	mj = 0
	eI = mi
	eJ = jD
	c = a4
	dl = bL
	af = eu
	aM = cC
	aN = ev
	f = dh
	Y = mj
	e = mj
	goto g
am:
	m.StepsLeft = b - 1
	rS = Fn3881(m, aQ)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		o = ew
		p = bA
		q = a4
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = df
		D = P
		E = ae
		F = T
		G = dg
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 0
		goto a
	}
	ml = rS
	goto an
ao:
	jE = 1
	mm = 0
	mn = base.B2i32(mm < aL)
	if mn == mm {
		goto fB
	}
	rV = base.B2i32(aL != 1)
	if aL != 1 {
		eI = rV
		eJ = bA
		c = a4
		dl = aV
		af = aW
		aM = aX
		aN = aY
		f = aQ
		Y = jE
		e = aL
		goto g
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	cD = rW
	bq = jE
	goto ap
fB:
	eI = mn
	eJ = bA
	c = a4
	dl = aV
	af = aW
	aM = aX
	aN = aY
	f = 2
	Y = jE
	e = aL
	goto g
aq:
	if cD != 0 {
		b8 = a4
		goto au
	}
	if R != 0 {
		d5 = cD
		d6 = bA
		dd = a4
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = bq
		ej = P
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	goto ar
as:
	jF = 0
	rZ = m.G1
	if rZ == 2 {
		goto fC
	}
	ex = jF
	mp = jF
fD:
	r6 = m.G1
	if r6 == 2 {
		goto fE
	}
	mq = jF
fF:
	sd = m.G1
	if sd == 0 {
		goto fG
	}
	jG = mp
fH:
	sf = m.G1
	mr = 0
	if base.B2i32(sf == mr)|base.B2i32(mq == mr) != 0 {
		goto fI
	}
	ms = ex
fJ:
	si = m.G1
	if si == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	mv = 1
	ss = m.G1
	if ss == mv {
		o = cD
		p = bA
		q = a4
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = bq
		D = P
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = mv
		goto a
	}
	jH = mu
	goto at
fC:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 8
	r3 = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = *(*int32)(unsafe.Add(a, uint32(mo)))
	r5 = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	ex = r4
	mp = r5
	goto fD
fL:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = 0
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = ex
	*(*int32)(unsafe.Add(a, uint32(mt)+4)) = jG
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 8
	mu = 0
	goto L
fE:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	mq = sc
	goto fF
fG:
	se = *(*int32)(unsafe.Add(a, _consts[92]))
	jG = se
	goto fH
fI:
	m.StepsLeft = b - 1
	sg = Fn1386(m, jG, ex)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		goto fL
	}
	ms = sg
	goto fJ
fK:
	mu = ms
	goto L
av:
	sv = *(*int32)(unsafe.Add(a, _consts[14]))
	ey = sv
	goto aw
ax:
	m.StepsLeft = b - 1
	sx = Fn5250(m, ey, b8)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		o = ey
		p = bA
		q = b8
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = bq
		D = P
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 2
		goto a
	}
	di = sx
	goto ay
az:
	b9 = bA
	goto aA
aB:
	mw = sz
	goto aC
aD:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(j == 3) != 0 {
		goto fM
	}
	jI = di
fN:
	sE = m.G1
	if sE == 0 {
		d5 = jI
		d6 = b9
		dd = b8
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = bq
		ej = P
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	dj = jI
	goto aE
fM:
	m.StepsLeft = b - 1
	sC = Fn6302(m, di)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		o = di
		p = b9
		q = b8
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = bq
		D = P
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 3
		goto a
	}
	jI = sC
	goto fN
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	goto aG
aH:
	mx = 1
	m.StepsLeft = b - 1
	sH = Fn1388(m, mx, g)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == mx {
		o = dj
		p = b9
		q = b8
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = bq
		D = P
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 4
		goto a
	}
	jJ = sH
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn6149(m, dk, 0, 2)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		o = dk
		p = ez
		q = eA
		r = eB
		s = eC
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = eD
		z = eE
		A = ad
		B = eF
		C = eG
		D = P
		E = ae
		F = T
		G = eH
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 5
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	sO = *(*int32)(unsafe.Add(a, uint32(c)))
	my = 127
	mz = int32(uint32(sO)>>22) & my
	eK = mz
	ba = base.B2i32(mz != my)
	goto aN
aO:
	mA = sP
	goto aP
aQ:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(j == 6) != 0 {
		goto fO
	}
	mB = eK
fP:
	eL = mB
	goto aR
fO:
	m.StepsLeft = b - 1
	sR = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		o = eK
		p = ba
		q = c
		r = dl
		s = af
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 6
		goto a
	}
	mB = sR
	goto fP
aS:
	jK = 0
	if eL < jK {
		jL = jK
		goto M
	}
	mC = eL & 16777215
	sU = *(*int32)(unsafe.Add(a, _consts[93]))
	if sU <= mC {
		jL = jK
		goto M
	}
	sV = *(*int32)(unsafe.Add(a, uint32(mC*12)+uint32(_consts[94])))
	jL = sV
M:
	eM = base.B2i32(af == 2)
	bb = 2
	n = jL
	goto aT
aU:
	if eM != 0 {
		mN = eM
		mO = aw
		goto ba
	}
	eN = base.B2i32(af == 0)
	goto aV
aW:
	if eN != 0 {
		mG = eN
		goto N
	}
	mD = af & 3
	if mD != 0 {
		mG = mD
		goto N
	}
	mE = *(*int32)(unsafe.Add(a, uint32(af)))
	mF = base.B2i32(2 <= uint32(mE&31-5))
	if 2 <= uint32(mE&31-5) {
		jN = mF
		jO = aw
		goto a1
	}
	dq = mF
	bc = ba
	as = af
	goto e
N:
	jM = mG
	goto aX
aY:
	m.StepsLeft = b - 1
	sZ = Fn4073(m, af, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		o = jM
		p = ba
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 7
		goto a
	}
	cE = sZ
	goto aZ
a0:
	mH = base.B2i32(cE == 2)
	if cE == 2 {
		jP = mH
		jQ = cE
		goto a6
	}
	dq = mH
	bc = ba
	as = cE
	goto e
a2:
	m.StepsLeft = b - 1
	s3 = Fn4073(m, af, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		o = jN
		p = ba
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = jO
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 8
		goto a
	}
	dm = s3
	goto a3
a4:
	s6 = base.B2i32(dm != 2)
	if dm != 2 {
		dq = s6
		bc = ba
		as = dm
		goto e
	}
	mI = 2
	mJ = *(*int32)(unsafe.Add(a, uint32(af)))
	mK = base.B2i32(mJ&31 == 6)
	if mJ&31 == 6 {
		dq = mK
		bc = ba
		as = mI
		goto e
	}
	mL = mK
	mM = mI
	goto a5
a7:
	m.StepsLeft = b - 1
	Fn2314(m, af, 6)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		o = jP
		p = ba
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = jQ
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 9
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	dn = *(*int32)(unsafe.Add(a, _consts[95]))
	mP = base.B2i32(dn == 2)
	if dn == 2 {
		bB = 0
		eZ = mP
		br = bb
		e0 = af
		at = dn
		goto h
	}
	eO = base.B2i32(dn == 0)
	do = mP
	ca = dn
	goto bc
bd:
	if eO != 0 {
		jR = eO
		goto O
	}
	mQ = ca & 3
	if mQ != 0 {
		jR = mQ
		goto O
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ca)))
	mS = base.B2i32(uint32(mR&31-5) < 2)
	if uint32(mR&31-5) < 2 {
		eR = mS
		eS = ca
		goto v
	}
	jR = mS
O:
	eP = jR
	goto be
bf:
	m.StepsLeft = b - 1
	td = Fn4073(m, ca, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		o = eP
		p = do
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = ca
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 10
		goto a
	}
	dp = td
	goto bg
bh:
	switch dp {
	case 0, 2:
	default:
		eR = eP
		eS = dp
		goto v
	}
	tg = *(*int32)(unsafe.Add(a, _consts[17]))
	eQ = tg
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2311(m, eQ, 16817430, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		o = eQ
		p = do
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = dp
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 11
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	mT = 1
	m.StepsLeft = b - 1
	Fn2322(m, mT, 16843997, 0)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == mT {
		o = eR
		p = do
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = eS
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 12
		goto a
	}
	goto bn
bo:
	tn = *(*int32)(unsafe.Add(a, uint32(as)))
	dr = base.B2i32(tn&31 != 6)
	goto bp
bq:
	mU = to
	goto br
bs:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(j == 13) != 0 {
		goto fQ
	}
	m8 = dr
fR:
	tY = m.G1
	if tY == 0 {
		goto fS
	}
	jV = m8
	eU = bb
	bM = af
fT:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(j == 14) != 0 {
		goto fU
	}
	eV = jV
fV:
	t3 = m.G1
	if t3 == 0 {
		goto fW
	}
	eW = eV
	eX = eU
	eY = bM
	goto bt
fQ:
	jS = 0
	tq = m.G1
	if tq == 2 {
		goto fX
	}
	ds = as
	mW = jS
fY:
	tx = m.G1
	if tx == 2 {
		goto fZ
	}
	mX = jS
f0:
	tE = m.G1
	if tE == 0 {
		goto f1
	}
	mZ = jS
	jT = mW
f2:
	tF = m.G1
	if tF == 0 {
		goto f3
	}
	eT = ds
f4:
	tJ = m.G1
	m2 = 0
	if base.B2i32(tJ == m2)|base.B2i32(mX == m2) != 0 {
		goto f5
	}
f6:
	tL = m.G1
	if tL == 0 {
		goto f7
	}
	m4 = eT
f8:
	tM = m.G1
	if tM == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tX = m.G1
	if tX == 1 {
		o = dr
		p = bc
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 13
		goto a
	}
	m8 = m7
	goto fR
fX:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 8
	tu = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(mV)))
	tw = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	ds = tv
	mW = tw
	goto fY
ga:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = m3
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = eT
	*(*int32)(unsafe.Add(a, uint32(m6)+4)) = jT
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 8
	m7 = 0
	goto P
fZ:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	mX = tD
	goto f0
f1:
	mY = *(*int32)(unsafe.Add(a, uint32(ds+8)))
	mZ = base.B2i32(mY == 0)
	jT = mY
	goto f2
f3:
	if mZ != 0 {
		goto Q
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	if jU == 0 {
		goto Q
	}
	m0 = jU + 12
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+1)))
	if tG&32 != 0 {
		goto gb
	}
	m1 = m0
gc:
	if m1 != 0 {
		m4 = ds
		goto f8
	}
Q:
	tI = *(*int32)(unsafe.Add(a, _consts[17]))
	eT = tI
	goto f4
gb:
	tH = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = tH
	goto gc
f5:
	m3 = 0
	m.StepsLeft = b - 1
	Fn2311(m, eT, 16817506, m3)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		goto ga
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	tN = *(*int32)(unsafe.Add(a, uint32(jT+52)))
	m7 = int32(uint32(m5)>>12)&16 | tN&7 | int32(uint32(m5)>>13)&32
	goto P
fS:
	m9 = as + 12
	tZ = *(*int32)(unsafe.Add(a, uint32(m9)))
	jV = m9
	eU = as
	bM = tZ
	goto fT
fU:
	m.StepsLeft = b - 1
	t1 = Fn5347(m, bM, 2)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		o = jV
		p = bc
		q = c
		r = eU
		s = bM
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 14
		goto a
	}
	eV = t1
	goto fV
fW:
	if eV != 0 {
		bB = eV
		eZ = bc
		br = eU
		e0 = bM
		at = as
		goto h
	}
	bB = 1
	eZ = bc
	br = bM
	e0 = bM
	at = bM
	goto h
bu:
	m.StepsLeft = b - 1
	Fn5348(m, as)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		o = eW
		p = bc
		q = c
		r = eX
		s = eY
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 15
		goto a
	}
	goto bv
bw:
	na = 1
	m.StepsLeft = b - 1
	t7 = Fn5347(m, as, na)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == na {
		o = eW
		p = bc
		q = c
		r = eX
		s = eY
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = Y
		D = P
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 16
		goto a
	}
	nb = t7
	goto bx
by:
	nc = eX
	goto bz
bA:
	jW = c + 12
	e1 = 0
	nd = *(*int32)(unsafe.Add(a, uint32(c)))
	ne = base.B2i32(nd&8192 == e1)
	if ne == e1 {
		goto gd
	}
	jX = jW
ge:
	nf = c + 8
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	cb = nd
	bd = nf
	d = jX
	be = ne
	bf = e1 - (base.B2i32(e != e1) | base.B2i32(f != 2))
	h = jW
	aR = ng + jX
	i = ng
	goto bB
gd:
	ub = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = ub
	goto ge
bC:
	switch bB - 1 {
	case 0:
		og = bB
		oh = cb
		bt = br
		dD = bd
		oi = be
		cj = R
		ax = at
		oj = V
		cN = bf
		aq = aR
		cO = Y
		cP = T
		cQ = U
		goto cC
	case 1:
		pd = bB
		fP = cb
		c2 = br
		dM = bd
		dN = be
		c3 = R
		ah = at
		pe = V
		dO = bf
		ag = aR
		dP = Y
		dQ = P
		dR = T
		pf = Q
		dS = U
		goto ds
	case 2:
		dH = bB
		dI = cb
		cU = br
		cV = bd
		cW = be
		cm = R
		cX = at
		oL = V
		cY = bf
		aO = aR
		cZ = Y
		bk = P
		bl = T
		bm = Q
		bn = U
		goto c5
	default:
	}
	e2 = 0
	goto bD
bE:
	nh = ud
	goto bF
bG:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(j == 17) != 0 {
		goto gf
	}
	nq = e2
gg:
	uV = m.G1
	if uV != 0 {
		goto gh
	}
	uW = *(*int32)(unsafe.Add(a, uint32(c)))
	nr = uW
gi:
	dv = nr
	ak = nq
	goto bH
gf:
	e3 = 0
	uf = m.G1
	if uf == 2 {
		goto gj
	}
	ni = e3
	nj = e3
	nk = e3
gk:
	un = m.G1
	if un == 2 {
		goto gl
	}
	e4 = e3
gm:
	uu = m.G1
	if uu == 0 {
		goto gn
	}
	dt = ni
	du = nj
	e5 = nk
gp:
	uy = m.G1
	if du != 0 {
		goto gq
	}
	nl = 1
gr:
	if nl != 0 {
		goto gs
	}
	e6 = dt
gt:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(e4 == 1) != 0 {
		goto gu
	}
	cF = e6
gv:
	uG = m.G1
	if uG == 0 {
		goto gw
	}
	j0 = du
gx:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(e4 == 2) != 0 {
		goto gy
	}
	np = j0
gz:
	uK = m.G1
	if uK == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	uU = m.G1
	if uU == 1 {
		o = bB
		p = cb
		q = c
		r = br
		s = bd
		t = d
		u = be
		v = R
		w = at
		x = e2
		y = bf
		z = h
		A = aR
		B = f
		C = Y
		D = P
		E = i
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 17
		goto a
	}
	nq = j5
	goto gg
gj:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 12
	uj = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(uj)))
	uk = *(*int32)(unsafe.Add(a, uint32(jY)))
	ul = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	um = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	ni = uk
	nj = um
	nk = ul
	goto gk
k:
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = j3
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 4
	uQ = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j1
	*(*int32)(unsafe.Add(a, uint32(j4)+4)) = j2
	*(*int32)(unsafe.Add(a, uint32(j4)+8)) = e5
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 12
	j5 = 0
	goto j
gl:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 4
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	e4 = ut
	goto gm
gn:
	uv = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	uw = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	ux = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = uv
	du = base.B2i32(uw == 0)
	e5 = ux
	goto gp
gq:
	nl = uy
	goto gr
gs:
	uz = m.G1
	nm = 0
	if base.B2i32(uz == nm)|base.B2i32(e4 == nm) != 0 {
		goto gB
	}
	jZ = dt
gC:
	uC = m.G1
	if uC == 0 {
		goto gD
	}
	e6 = jZ
	goto gt
gB:
	m.StepsLeft = b - 1
	uA = Fn2662(m, e5, dt, 8199, 8)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		j1 = dt
		j2 = du
		j3 = 0
		goto k
	}
	jZ = uA
	goto gC
gD:
	j5 = jZ
	goto j
gu:
	m.StepsLeft = b - 1
	uE = Fn2662(m, e5, e6, 7, 20)
	a = m.M
	b = m.StepsLeft
	nn = 1
	uF = m.G1
	if uF == nn {
		j1 = e6
		j2 = du
		j3 = nn
		goto k
	}
	cF = uE
	goto gv
gw:
	no = cF + 12
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	j0 = no
	goto gx
gy:
	m.StepsLeft = b - 1
	uI = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		j1 = cF
		j2 = j0
		j3 = 2
		goto k
	}
	np = uI
	goto gz
gA:
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(cF+16))) = np
	j5 = cF
	goto j
gh:
	nr = cb
	goto gi
bI:
	e7 = bB
	goto bJ
bK:
	if e7 != 0 {
		j9 = e7
		dw = dv
		dx = br
		goto bW
	}
	ns = 127
	nt = int32(uint32(dv)>>22) & ns
	e8 = nt
	e9 = base.B2i32(nt != ns)
	goto bL
bM:
	nu = uZ
	goto bN
bO:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(j == 18) != 0 {
		goto gE
	}
	nv = e8
gF:
	fa = nv
	goto bP
gE:
	m.StepsLeft = b - 1
	u1 = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
		o = e8
		p = e9
		q = c
		r = br
		s = bd
		t = d
		u = be
		v = R
		w = at
		x = ak
		y = bf
		z = h
		A = aR
		B = f
		C = Y
		D = P
		E = i
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 18
		goto a
	}
	nv = u1
	goto gF
bQ:
	j6 = 0
	if fa < j6 {
		j7 = j6
		goto R
	}
	nw = fa & 16777215
	u4 = *(*int32)(unsafe.Add(a, _consts[93]))
	if u4 <= nw {
		j7 = j6
		goto R
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(nw*12)+uint32(_consts[94])))
	j7 = u5
R:
	u6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if u7&32 != 0 {
		goto gG
	}
	nx = h
gH:
	fb = nx
	fc = u6
	fd = j7
	goto bR
gG:
	u8 = *(*int32)(unsafe.Add(a, uint32(h)))
	nx = u8
	goto gH
bS:
	m.StepsLeft = b - 1
	va = Fn5230(m, fb, fc, fd)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		o = fb
		p = fc
		q = c
		r = fd
		s = bd
		t = d
		u = be
		v = R
		w = at
		x = ak
		y = bf
		z = h
		A = aR
		B = f
		C = Y
		D = P
		E = i
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 19
		goto a
	}
	j8 = va
	goto bT
bU:
	vd = *(*int32)(unsafe.Add(a, uint32(c)))
	ny = vd&-3145729 | j8
	*(*int32)(unsafe.Add(a, uint32(c))) = ny
	nz = ny
	goto bV
bX:
	ka = j9
	goto bY
bZ:
	if ka == 0 {
		goto gI
	}
	if uint32(aR) <= uint32(d) {
		goto gJ
	}
	kb = 0
	nA = kb
	nB = 1
	nC = kb
	nD = d
	bN = base.B2i32(f != 2)
	nE = kb
	bO = c + 8
	goto b0
gI:
	vg = base.B2i32(uint32(d) < uint32(aR))
	if uint32(d) < uint32(aR) {
		nS = vg
		nT = dw
		nU = dx
		nV = bd
		nW = be
		nX = R
		nY = bf
		bg = aR
		nZ = Y
		n0 = T
		n1 = U
		goto cg
	}
	ao = 0
	a2 = dw
	a3 = dx
	az = bd
	aA = be
	aB = R
	aC = at
	ap = ak
	av = bf
	aD = aR
	aE = Y
	aF = P
	aG = T
	aH = Q
	aI = U
	aJ = k
	aK = l
	goto b
gJ:
	ao = 0
	a2 = dw
	a3 = dx
	az = bd
	aA = be
	aB = R
	aC = at
	ap = ak
	av = bf
	aD = aR
	aE = Y
	aF = P
	aG = T
	aH = Q
	aI = U
	aJ = k
	aK = l
	goto b
b2:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bs+d))))
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(nH)+uint32(_consts[96]))))
	ke = base.B2i32(kc == 0)
	bD = kd + 1
	bR = vi
	cG = nH + 17935952
	goto b3
b4:
	if ke != 0 {
		fg = base.B2i32(bR&255 == 0)
		goto b5
	}
	cH = bD - d
	nI = 0
	nJ = base.B2i32(bR&255 == nI)
	if nJ == nI {
		goto gK
	}
	fe = 0
	ff = base.B2i32(f != 2)
	if ff == fe {
		goto gL
	}
	nK = base.B2i32(a5 < e)
	if a5 < e {
		cc = bP
		cd = fe
		ce = ff
		dz = nK
		cf = bC
		cg = a5
		ch = cH
		goto f
	}
	ao = bP
	a2 = fe
	a3 = bs
	az = bD
	aA = ff
	aB = nK
	aC = at
	ap = ak
	av = bC
	aD = bN
	aE = a5
	aF = P
	aG = cH
	aH = Q
	aI = bO
	aJ = k
	aK = l
	goto b
gK:
	cc = cH
	cd = 1
	ce = nJ
	dz = cH
	cf = bC
	cg = a5
	ch = bQ
	goto f
gL:
	cc = bP
	cd = fe
	ce = ff
	dz = cH
	cf = bC
	cg = a5
	ch = cH
	goto f
b6:
	if fg != 0 {
		nN = fg
		nO = bC
		goto cb
	}
	cI = bQ - bP
	goto b7
b8:
	m.StepsLeft = b - 1
	vm = Fn5349(m, ak, c, bP, cI, bC)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == 1 {
		o = bP
		p = cI
		q = c
		r = bs
		s = bD
		t = d
		u = bR
		v = cG
		w = at
		x = ak
		y = bC
		z = h
		A = bN
		B = f
		C = a5
		D = P
		E = i
		F = bQ
		G = e
		H = Q
		I = bO
		J = g
		K = n
		L = k
		N = l
		O = 20
		goto a
	}
	dy = vm
	goto b9
ca:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vp&32 != 0 {
		goto gM
	}
	kf = h
gN:
	vr = base.B2i32(kf != d)
	if kf != d {
		ly = vr
		gF = cI
		gG = c
		gH = bs
		gI = bD
		gJ = d
		gK = bR
		gL = cG
		gM = at
		gN = ak
		gO = dy
		gP = h
		gQ = bN
		gR = f
		gS = a5
		gT = P
		gU = i
		gV = bQ
		gW = e
		gX = Q
		gY = bO
		gZ = n
		g0 = k
		g1 = l
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bO)))
	vs = base.B2i32(i != nL)
	if i != nL {
		ly = vs
		gF = cI
		gG = c
		gH = bs
		gI = bD
		gJ = d
		gK = bR
		gL = cG
		gM = at
		gN = ak
		gO = dy
		gP = h
		gQ = bN
		gR = f
		gS = a5
		gT = P
		gU = i
		gV = bQ
		gW = e
		gX = Q
		gY = bO
		gZ = n
		g0 = k
		g1 = l
		goto D
	}
	nM = 1
	cc = bs + nM
	cd = nM
	ce = bR
	dz = cG
	cf = dy
	cg = bN + a5
	ch = bQ
	goto f
gM:
	vq = *(*int32)(unsafe.Add(a, uint32(h)))
	kf = vq
	goto gN
cc:
	nP = 0
	nQ = bs + 1
	goto cd
ce:
	fh = bs + 1
	nR = base.B2i32(i != fh)
	if i != fh {
		bP = cc
		kc = cd
		bs = fh
		kd = bD
		nF = ce
		nG = nR
		bC = cf
		a5 = cg
		bQ = ch
		goto b1
	}
	kg = fh
	kh = nR
	goto cf
ch:
	n2 = 0
	n3 = n2
	n4 = 1
	n5 = d
	n6 = n2
	bE = c + 8
	bF = base.B2i32(f != 2)
	goto ci
ck:
	fj = n7
	goto cl
cm:
	m.StepsLeft = b - 1
	vz = Fn1984(m, dA, bg, fj, n)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		o = bG
		p = fi
		q = c
		r = dA
		s = fj
		t = d
		u = ki
		v = bh
		w = ci
		x = ak
		y = bi
		z = h
		A = bg
		B = f
		C = aZ
		D = P
		E = i
		F = bE
		G = e
		H = Q
		I = bF
		J = g
		K = n
		L = k
		N = l
		O = 21
		goto a
	}
	a6 = vz
	goto cn
co:
	n8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kj = base.B2i32(fi == 0)
	a0 = n8 + dA
	cJ = n8
	goto cp
cq:
	if kj != 0 {
		kl = base.B2i32(uint32(a6-9) < 5)
		goto cr
	}
	bH = a0 - d
	n9 = 1
	cK = base.B2i32(5 <= uint32(a6-9))
	if cK == 0 {
		goto gO
	}
	dB = base.B2i32(a6 != 32)
	if dB == 0 {
		goto gP
	}
	kk = 0
	if f == 2 {
		goto gQ
	}
	if e <= aZ {
		ao = bG
		a2 = kk
		a3 = a0
		az = dB
		aA = bH
		aB = bh
		aC = cK
		ap = ak
		av = bi
		aD = bg
		aE = aZ
		aF = P
		aG = bE
		aH = Q
		aI = bF
		aJ = k
		aK = l
		goto b
	}
	bS = bG
	bT = kk
	cM = dB
	bU = bH
	bV = bH
	bW = cK
	bX = bi
	bY = aZ
	goto c
gO:
	bS = bH
	bT = n9
	cM = a6
	bU = bH
	bV = bh
	bW = cK
	bX = bi
	bY = aZ
	goto c
gP:
	bS = bH
	bT = n9
	cM = dB
	bU = bH
	bV = bh
	bW = cK
	bX = bi
	bY = aZ
	goto c
gQ:
	bS = bG
	bT = kk
	cM = dB
	bU = bH
	bV = bH
	bW = cK
	bX = bi
	bY = aZ
	goto c
cs:
	if kl == 0 {
		goto gR
	}
gS:
	cL = bh - bG
	goto ct
gR:
	vE = base.B2i32(a6 != 32)
	if a6 != 32 {
		ob = vE
		oc = bi
		goto cx
	}
	goto gS
cu:
	m.StepsLeft = b - 1
	vG = Fn5349(m, ak, c, bG, cL, bi)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		o = bG
		p = cL
		q = c
		r = a0
		s = a6
		t = d
		u = cJ
		v = bh
		w = ci
		x = ak
		y = bi
		z = h
		A = bg
		B = f
		C = aZ
		D = P
		E = i
		F = bE
		G = e
		H = Q
		I = bF
		J = g
		K = n
		L = k
		N = l
		O = 22
		goto a
	}
	dC = vG
	goto cv
cw:
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vJ&32 != 0 {
		goto gT
	}
	km = h
gU:
	vL = base.B2i32(km != d)
	if km != d {
		lz = vL
		g3 = cL
		g4 = c
		g5 = a0
		g6 = j
		g7 = a6
		g8 = d
		g9 = cJ
		ha = bh
		hb = ci
		hc = ak
		hd = dC
		he = h
		hf = bg
		hg = f
		hh = aZ
		hi = P
		hj = i
		hk = bE
		hl = e
		hm = Q
		hn = bF
		ho = g
		hp = n
		hq = k
		hr = l
		goto E
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bE)))
	vM = base.B2i32(i != oa)
	if i != oa {
		lz = vM
		g3 = cL
		g4 = c
		g5 = a0
		g6 = j
		g7 = a6
		g8 = d
		g9 = cJ
		ha = bh
		hb = ci
		hc = ak
		hd = dC
		he = h
		hf = bg
		hg = f
		hh = aZ
		hi = P
		hj = i
		hk = bE
		hl = e
		hm = Q
		hn = bF
		ho = g
		hp = n
		hq = k
		hr = l
		goto E
	}
	bS = a0 - d
	bT = 1
	cM = a6
	bU = cJ
	bV = bh
	bW = ci
	bX = dC
	bY = aZ + bF
	goto c
gT:
	vK = *(*int32)(unsafe.Add(a, uint32(h)))
	km = vK
	goto gU
cy:
	od = 0
	oe = a0 - d
	goto cz
cA:
	of = base.B2i32(uint32(a0) < uint32(bg))
	if uint32(a0) < uint32(bg) {
		bG = bS
		fi = bT
		dA = a0
		n7 = of
		ki = bU
		bh = bV
		ci = bW
		bi = bX
		aZ = bY
		goto cj
	}
	kn = of
	goto cB
cD:
	ok = bt + 12
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	if vR&32 != 0 {
		goto gV
	}
	ol = ok
gW:
	om = bt + 8
	vT = *(*int32)(unsafe.Add(a, uint32(om)))
	dE = om
	au = vT
	ay = ol
	fk = 0
	goto cE
gV:
	vS = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = vS
	goto gW
cF:
	on = vU
	goto cG
cH:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(j == 23) != 0 {
		goto gX
	}
	ow = fk
gY:
	a1 = ow
	goto cI
gX:
	fl = 0
	vW = m.G1
	if vW == 2 {
		goto gZ
	}
	oo = fl
	op = fl
	oq = fl
g0:
	v4 = m.G1
	if v4 == 2 {
		goto g1
	}
	fm = fl
g2:
	wb = m.G1
	if wb == 0 {
		goto g3
	}
	dF = oo
	dG = op
	fn = oq
g4:
	wf = m.G1
	if dG != 0 {
		goto g5
	}
	or = 1
g6:
	if or != 0 {
		goto g7
	}
	fo = dF
g8:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(fm == 1) != 0 {
		goto g9
	}
	cR = fo
ha:
	wn = m.G1
	if wn == 0 {
		goto hb
	}
	kq = dG
hc:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(fm == 2) != 0 {
		goto hd
	}
	ov = kq
he:
	wr = m.G1
	if wr == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	wB = m.G1
	if wB == 1 {
		o = dE
		p = au
		q = c
		r = bt
		s = dD
		t = d
		u = ay
		v = cj
		w = ax
		x = fk
		y = cN
		z = h
		A = aq
		B = f
		C = cO
		D = P
		E = i
		F = cP
		G = e
		H = Q
		I = cQ
		J = g
		K = n
		L = k
		N = l
		O = 23
		goto a
	}
	ow = kv
	goto gY
gZ:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 12
	v0 = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(ko)))
	v2 = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	v3 = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	oo = v1
	op = v3
	oq = v2
	goto g0
m:
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = kt
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 4
	wx = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kr
	*(*int32)(unsafe.Add(a, uint32(ku)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(ku)+8)) = fn
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA + 12
	kv = 0
	goto l
g1:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 4
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	fm = wa
	goto g2
g3:
	wc = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	wd = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	we = *(*int32)(unsafe.Add(a, _consts[1]))
	dF = wc
	dG = base.B2i32(wd == 0)
	fn = we
	goto g4
g5:
	or = wf
	goto g6
g7:
	wg = m.G1
	os = 0
	if base.B2i32(wg == os)|base.B2i32(fm == os) != 0 {
		goto hg
	}
	kp = dF
hh:
	wj = m.G1
	if wj == 0 {
		goto hi
	}
	fo = kp
	goto g8
hg:
	m.StepsLeft = b - 1
	wh = Fn2662(m, fn, dF, 8199, 8)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		kr = dF
		ks = dG
		kt = 0
		goto m
	}
	kp = wh
	goto hh
hi:
	kv = kp
	goto l
g9:
	m.StepsLeft = b - 1
	wl = Fn2662(m, fn, fo, 7, 20)
	a = m.M
	b = m.StepsLeft
	ot = 1
	wm = m.G1
	if wm == ot {
		kr = fo
		ks = dG
		kt = ot
		goto m
	}
	cR = wl
	goto ha
hb:
	ou = cR + 12
	*(*int32)(unsafe.Add(a, uint32(ou))) = 0
	kq = ou
	goto hc
hd:
	m.StepsLeft = b - 1
	wp = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		kr = cR
		ks = kq
		kt = 2
		goto m
	}
	ov = wp
	goto he
hf:
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(cR+16))) = ov
	kv = cR
	goto l
cJ:
	m.StepsLeft = b - 1
	Fn5348(m, c)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		o = dE
		p = au
		q = c
		r = bt
		s = dD
		t = d
		u = ay
		v = cj
		w = ax
		x = a1
		y = cN
		z = h
		A = aq
		B = f
		C = cO
		D = P
		E = i
		F = cP
		G = e
		H = Q
		I = cQ
		J = g
		K = n
		L = k
		N = l
		O = 24
		goto a
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	wF = Fn1976(m, c, bt)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		o = dE
		p = au
		q = c
		r = bt
		s = dD
		t = d
		u = ay
		v = cj
		w = ax
		x = a1
		y = cN
		z = h
		A = aq
		B = f
		C = cO
		D = P
		E = i
		F = cP
		G = e
		H = Q
		I = cQ
		J = g
		K = n
		L = k
		N = l
		O = 25
		goto a
	}
	a7 = wF
	goto cM
cN:
	if !(uint32(aq) <= uint32(d)) {
		ox = d
		oy = d
		bu = base.B2i32(f == 2)
		bj = ax + 12
		bv = c + 8
		goto cO
	}
	ao = 0
	a2 = au
	a3 = bt
	az = a7
	aA = ay
	aB = cj
	aC = ax
	ap = a1
	av = cN
	aD = aq
	aE = cO
	aF = P
	aG = cP
	aH = Q
	aI = cQ
	aJ = k
	aK = l
	goto b
cQ:
	m.StepsLeft = b - 1
	fp = Fn4798(m, ay, au, bZ, aq-bZ, a7)
	a = m.M
	b = m.StepsLeft
	oB = base.B2i32(fp < 0)
	if fp < 0 {
		fw = bZ
		fx = fp
		fy = ck
		fz = cl
		fA = a8
		fB = oB
		goto x
	}
	aS = bZ + fp
	kw = oB
	goto cR
cS:
	m.StepsLeft = b - 1
	wK = Fn4950(m, a7, bZ, aS, aq)
	a = m.M
	b = m.StepsLeft
	wL = m.G1
	if wL == 1 {
		o = bZ
		p = au
		q = c
		r = aS
		s = a7
		t = d
		u = ay
		v = ck
		w = ax
		x = a1
		y = cl
		z = h
		A = aq
		B = f
		C = a8
		D = bu
		E = i
		F = bj
		G = e
		H = kw
		I = bv
		J = g
		K = n
		L = k
		N = l
		O = 26
		goto a
	}
	fq = wK
	goto cT
cU:
	bw = kw
	goto cV
cW:
	if bw != 0 {
		cT = fq
		kz = aS
		ft = ck
		fu = cl
		fv = a8
		goto w
	}
	fr = ck - d
	b0 = aS - ck
	goto cX
cY:
	m.StepsLeft = b - 1
	wP = Fn5349(m, a1, c, fr, b0, cl)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		o = fr
		p = au
		q = c
		r = aS
		s = a7
		t = d
		u = ay
		v = b0
		w = ax
		x = a1
		y = cl
		z = h
		A = aq
		B = f
		C = a8
		D = bu
		E = i
		F = bj
		G = e
		H = bw
		I = bv
		J = g
		K = n
		L = k
		N = l
		O = 27
		goto a
	}
	b1 = wP
	goto cZ
c0:
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if wS&32 != 0 {
		goto hj
	}
	kx = h
hk:
	wU = base.B2i32(kx != d)
	if kx != d {
		lA = wU
		ht = au
		hu = c
		hv = aS
		hw = j
		hx = a7
		hy = d
		hz = ay
		hA = b0
		hB = ax
		hC = a1
		hD = b1
		hE = h
		hF = aq
		hG = f
		hH = a8
		hI = bu
		hJ = i
		hK = bj
		hL = e
		hM = bw
		hN = bv
		hO = g
		hP = n
		hQ = k
		hR = l
		goto F
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bv)))
	wV = base.B2i32(i != oC)
	if i != oC {
		lA = wV
		ht = au
		hu = c
		hv = aS
		hw = j
		hx = a7
		hy = d
		hz = ay
		hA = b0
		hB = ax
		hC = a1
		hD = b1
		hE = h
		hF = aq
		hG = f
		hH = a8
		hI = bu
		hJ = i
		hK = bj
		hL = e
		hM = bw
		hN = bv
		hO = g
		hP = n
		hQ = k
		hR = l
		goto F
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if wW&32 != 0 {
		goto hl
	}
	ky = bj
hm:
	wY = base.B2i32(ky != ay)
	if ky != ay {
		lB = wY
		hT = au
		hU = c
		hV = aS
		hW = j
		hX = a7
		hY = d
		hZ = ay
		h0 = b0
		h1 = ax
		h2 = a1
		h3 = b1
		h4 = h
		h5 = aq
		h6 = f
		h7 = a8
		h8 = bu
		h9 = i
		ia = bj
		ib = e
		ic = bw
		id = bv
		ie = g
		ig = n
		ih = k
		ii = l
		goto G
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	wZ = base.B2i32(au != oD)
	if au != oD {
		lB = wZ
		hT = au
		hU = c
		hV = aS
		hW = j
		hX = a7
		hY = d
		hZ = ay
		h0 = b0
		h1 = ax
		h2 = a1
		h3 = b1
		h4 = h
		h5 = aq
		h6 = f
		h7 = a8
		h8 = bu
		h9 = i
		ia = bj
		ib = e
		ic = bw
		id = bv
		ie = g
		ig = n
		ih = k
		ii = l
		goto G
	}
	cS = au + aS
	if bu != 0 {
		goto hn
	}
	fs = a8 + 1
	oE = base.B2i32(e <= fs)
	if e <= fs {
		fw = cS
		fx = oE
		fy = cS
		fz = b1
		fA = fs
		fB = bw
		goto x
	}
	oF = cS
	oG = oE
	oH = cS
	oI = fs
	goto c1
hj:
	wT = *(*int32)(unsafe.Add(a, uint32(h)))
	kx = wT
	goto hk
hl:
	wX = *(*int32)(unsafe.Add(a, uint32(bj)))
	ky = wX
	goto hm
hn:
	cT = cS
	kz = aS
	ft = cS
	fu = b1
	fv = a8
	goto w
c2:
	oJ = base.B2i32(uint32(cT) < uint32(aq))
	if uint32(cT) < uint32(aq) {
		bZ = cT
		oz = oJ
		ck = ft
		cl = fu
		a8 = fv
		oA = bw
		goto cP
	}
	oK = oJ
	goto c3
c4:
	ao = fw - d
	a2 = au
	a3 = fx
	az = a7
	aA = ay
	aB = fy
	aC = ax
	ap = a1
	av = fz
	aD = aq
	aE = fA
	aF = bu
	aG = bj
	aH = fB
	aI = bv
	aJ = k
	aK = l
	goto b
c6:
	fC = oL
	goto c7
c8:
	oM = w3
	goto c9
da:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(j == 28) != 0 {
		goto ho
	}
	oV = fC
hp:
	bo = oV
	goto db
ho:
	oN = 0
	w5 = m.G1
	if w5 == 2 {
		goto hq
	}
	fD = i
	oP = oN
hr:
	xc = m.G1
	if xc == 2 {
		goto hs
	}
	oQ = oN
ht:
	xj = m.G1
	if xj == 0 {
		goto hu
	}
	kA = oP
hv:
	xl = m.G1
	oR = 0
	if base.B2i32(xl == oR)|base.B2i32(oQ == oR) != 0 {
		goto hw
	}
	oS = fD
hx:
	xo = m.G1
	if xo == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	xy = m.G1
	if xy == 1 {
		o = dH
		p = dI
		q = c
		r = cU
		s = cV
		t = d
		u = cW
		v = cm
		w = cX
		x = fC
		y = cY
		z = h
		A = aO
		B = f
		C = cZ
		D = bk
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 28
		goto a
	}
	oV = oU
	goto hp
hq:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(oO)))
	xb = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	fD = xa
	oP = xb
	goto hr
hz:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = 0
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = fD
	*(*int32)(unsafe.Add(a, uint32(oT)+4)) = kA
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 8
	oU = 0
	goto S
hs:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	oQ = xi
	goto ht
hu:
	xk = *(*int32)(unsafe.Add(a, _consts[92]))
	kA = xk
	goto hv
hw:
	m.StepsLeft = b - 1
	xm = Fn1386(m, kA, fD)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		goto hz
	}
	oS = xm
	goto hx
hy:
	oU = oS
	goto S
dc:
	m.StepsLeft = b - 1
	Fn5348(m, c)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		o = dH
		p = dI
		q = c
		r = cU
		s = cV
		t = d
		u = cW
		v = cm
		w = cX
		x = bo
		y = cY
		z = h
		A = aO
		B = f
		C = cZ
		D = bk
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 29
		goto a
	}
	goto dd
de:
	oW = 0
	xC = m.G1
	if xC == 2 {
		goto hA
	}
	fE = c
	oY = oW
hB:
	xJ = m.G1
	if xJ != 0 {
		goto hC
	}
	fF = 0
hD:
	xK = m.G1
	xL = m.G1
	if xL == 2 {
		goto hE
	}
	oZ = oW
hF:
	if base.B2i32(xK == 0)|base.B2i32(oZ == 0) != 0 {
		goto hG
	}
	kB = fE
hH:
	xU = m.G1
	if xU == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	x6 = m.G1
	if x6 == 1 {
		o = dH
		p = dI
		q = c
		r = cU
		s = cV
		t = d
		u = cW
		v = cm
		w = cX
		x = bo
		y = cY
		z = h
		A = aO
		B = f
		C = cZ
		D = bk
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 30
		goto a
	}
	bI = o2
	goto df
hJ:
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = 0
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 + 4
	x2 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = fE
	*(*int32)(unsafe.Add(a, uint32(o1)+4)) = fF
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 8
	o2 = 0
	goto T
hA:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 8
	xG = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(xG)))
	xH = *(*int32)(unsafe.Add(a, uint32(oX)))
	xI = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	fE = xH
	oY = xI
	goto hB
hC:
	fF = oY
	goto hD
hE:
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO - 4
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	oZ = xR
	goto hF
hG:
	m.StepsLeft = b - 1
	xS = Fn1944(m, fE)
	a = m.M
	b = m.StepsLeft
	xT = m.G1
	if xT == 1 {
		goto hJ
	}
	kB = xS
	goto hH
hI:
	if kB < 0 {
		kC = fF
		goto U
	}
	o0 = kB & 16777215
	xV = *(*int32)(unsafe.Add(a, _consts[93]))
	if xV <= o0 {
		kC = fF
		goto U
	}
	xW = *(*int32)(unsafe.Add(a, uint32(o0*12)+uint32(_consts[94])))
	kC = xW
U:
	o2 = kC
	goto T
dg:
	if !(uint32(aO) <= uint32(d)) {
		o3 = d
		b2 = c + 8
		b3 = base.B2i32(f == 2)
		goto dh
	}
	ao = 0
	a2 = bI
	a3 = cU
	az = cV
	aA = cW
	aB = cm
	aC = cX
	ap = bo
	av = cY
	aD = aO
	aE = cZ
	aF = bk
	aG = bl
	aH = bm
	aI = bn
	aJ = k
	aK = l
	goto b
dj:
	m.StepsLeft = b - 1
	x9 = Fn1982(m, bx, aO, bI)
	a = m.M
	b = m.StepsLeft
	ya = m.G1
	if ya == 1 {
		o = bx
		p = bI
		q = c
		r = kD
		s = kE
		t = d
		u = b2
		v = b3
		w = dJ
		x = bo
		y = c0
		z = h
		A = aO
		B = f
		C = bJ
		D = bk
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 31
		goto a
	}
	by = x9
	goto dk
dl:
	yc = base.B2i32(by <= 0)
	if by <= 0 {
		fJ = bx
		fK = by
		fL = yc
		fM = dJ
		fN = c0
		fO = bJ
		goto y
	}
	fG = bx - d
	goto dm
dn:
	m.StepsLeft = b - 1
	ye = Fn5349(m, bo, c, fG, by, c0)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		o = bx
		p = bI
		q = c
		r = by
		s = fG
		t = d
		u = b2
		v = b3
		w = dJ
		x = bo
		y = c0
		z = h
		A = aO
		B = f
		C = bJ
		D = bk
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 32
		goto a
	}
	c1 = ye
	goto do
dp:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dK = base.B2i32(o4&32 == 0)
	if o4&32 == 0 {
		goto hK
	}
	yh = *(*int32)(unsafe.Add(a, uint32(h)))
	o5 = yh
hL:
	if o5 != d {
		lC = bx
		ik = bI
		il = c
		im = by
		in = j
		io = h
		ip = d
		iq = b2
		ir = b3
		is = dK
		it = bo
		iu = c1
		iv = h
		iw = aO
		ix = f
		iy = bJ
		iz = bk
		iA = i
		iB = bl
		iC = e
		iD = bm
		iE = bn
		iF = g
		iG = n
		iH = k
		iI = l
		goto H
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	fH = base.B2i32(i != o6)
	if i != o6 {
		lC = bx
		ik = bI
		il = c
		im = by
		in = j
		io = fH
		ip = d
		iq = b2
		ir = b3
		is = dK
		it = bo
		iu = c1
		iv = h
		iw = aO
		ix = f
		iy = bJ
		iz = bk
		iA = i
		iB = bl
		iC = e
		iD = bm
		iE = bn
		iF = g
		iG = n
		iH = k
		iI = l
		goto H
	}
	dL = bx + by
	if b3 == 0 {
		goto hM
	}
	kF = bJ
hN:
	o7 = base.B2i32(uint32(dL) < uint32(aO))
	if uint32(dL) < uint32(aO) {
		bx = dL
		kD = o7
		kE = fH
		dJ = dK
		c0 = c1
		bJ = kF
		goto di
	}
	o8 = dL
	o9 = o7
	pa = fH
	pb = dK
	pc = kF
	goto dq
hK:
	o5 = h
	goto hL
hM:
	fI = bJ + 1
	yi = base.B2i32(e <= fI)
	if e <= fI {
		fJ = dL
		fK = yi
		fL = fH
		fM = dK
		fN = c1
		fO = fI
		goto y
	}
	kF = fI
	goto hN
dr:
	ao = fJ - d
	a2 = bI
	a3 = fK
	az = fL
	aA = b2
	aB = b3
	aC = fM
	ap = bo
	av = fN
	aD = aO
	aE = fO
	aF = bk
	aG = bl
	aH = bm
	aI = bn
	aJ = k
	aK = l
	goto b
dt:
	pg = 0
	dT = pg
	fQ = pg
	fR = i
	goto du
dv:
	ph = yl
	goto dw
dx:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(j == 33) != 0 {
		goto hO
	}
	pq = fQ
hP:
	y3 = m.G1
	if y3 != 0 {
		goto hQ
	}
	pr = c + 8
	y4 = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = pr
	pt = y4
hR:
	kO = ps
	Z = pq
	ai = pt
	goto dy
hO:
	fS = 0
	yn = m.G1
	if yn == 2 {
		goto hS
	}
	pi = fS
	pj = fS
	pk = fS
hT:
	yv = m.G1
	if yv == 2 {
		goto hU
	}
	fT = fS
hV:
	yC = m.G1
	if yC == 0 {
		goto hW
	}
	dU = pi
	dV = pj
	fU = pk
hX:
	yG = m.G1
	if dV != 0 {
		goto hY
	}
	pl = 1
hZ:
	if pl != 0 {
		goto h0
	}
	fV = dU
h1:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(fT == 1) != 0 {
		goto h2
	}
	c4 = fV
h3:
	yO = m.G1
	if yO == 0 {
		goto h4
	}
	kI = dV
h5:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(fT == 2) != 0 {
		goto h6
	}
	pp = kI
h7:
	yS = m.G1
	if yS == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	y2 = m.G1
	if y2 == 1 {
		o = dT
		p = fP
		q = c
		r = c2
		s = dM
		t = d
		u = dN
		v = c3
		w = ah
		x = fQ
		y = dO
		z = h
		A = ag
		B = f
		C = dP
		D = dQ
		E = i
		F = dR
		G = e
		H = fR
		I = dS
		J = g
		K = n
		L = k
		N = l
		O = 33
		goto a
	}
	pq = kN
	goto hP
hS:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 12
	yr = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(kG)))
	yt = *(*int32)(unsafe.Add(a, uint32(kG)+8))
	yu = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	pi = ys
	pj = yu
	pk = yt
	goto hT
o:
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = kL
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 4
	yY = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kJ
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = kK
	*(*int32)(unsafe.Add(a, uint32(kM)+8)) = fU
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 + 12
	kN = 0
	goto n
hU:
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy - 4
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	fT = yB
	goto hV
hW:
	yD = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	yE = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	yF = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = yD
	dV = base.B2i32(yE == 0)
	fU = yF
	goto hX
hY:
	pl = yG
	goto hZ
h0:
	yH = m.G1
	pm = 0
	if base.B2i32(yH == pm)|base.B2i32(fT == pm) != 0 {
		goto h9
	}
	kH = dU
ia:
	yK = m.G1
	if yK == 0 {
		goto ib
	}
	fV = kH
	goto h1
h9:
	m.StepsLeft = b - 1
	yI = Fn2662(m, fU, dU, 8199, 8)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == 1 {
		kJ = dU
		kK = dV
		kL = 0
		goto o
	}
	kH = yI
	goto ia
ib:
	kN = kH
	goto n
h2:
	m.StepsLeft = b - 1
	yM = Fn2662(m, fU, fV, 7, 20)
	a = m.M
	b = m.StepsLeft
	pn = 1
	yN = m.G1
	if yN == pn {
		kJ = fV
		kK = dV
		kL = pn
		goto o
	}
	c4 = yM
	goto h3
h4:
	po = c4 + 12
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	kI = po
	goto h5
h6:
	m.StepsLeft = b - 1
	yQ = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		kJ = c4
		kK = kI
		kL = 2
		goto o
	}
	pp = yQ
	goto h7
h8:
	*(*int32)(unsafe.Add(a, uint32(c4+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c4+16))) = pp
	kN = c4
	goto n
hQ:
	ps = fP
	pt = fR
	goto hR
dz:
	kP = 0
	y6 = m.G1
	if y6 == 2 {
		goto ic
	}
	fX = c2
	kQ = c
	kR = kP
	kS = kP
id:
	zf = m.G1
	zg = m.G1
	if zg == 2 {
		goto ie
	}
	pu = kP
ig:
	if base.B2i32(zf == 0)|base.B2i32(pu == 0) != 0 {
		goto ih
	}
	px = fX
ii:
	zp = m.G1
	if zp == 0 {
		goto ij
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	zz = m.G1
	if zz == 1 {
		o = dT
		p = kO
		q = c
		r = c2
		s = dM
		t = d
		u = dN
		v = c3
		w = ah
		x = Z
		y = dO
		z = h
		A = ag
		B = f
		C = dP
		D = dQ
		E = i
		F = dR
		G = e
		H = ai
		I = dS
		J = g
		K = n
		L = k
		N = l
		O = 34
		goto a
	}
	fZ = py
	goto dA
ic:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 16
	za = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(za)))
	zb = *(*int32)(unsafe.Add(a, uint32(fW)))
	zc = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	zd = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	fX = zb
	kQ = zc
	kR = zd
	kS = ze
	goto id
ik:
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = pw
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 4
	zv = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = kQ
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = kS
	zw = m.G2
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = zy + 16
	py = 0
	goto V
ie:
	zh = m.G2
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zj - 4
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	pu = zm
	goto ig
ih:
	pv = 1
	pw = 0
	m.StepsLeft = b - 1
	zn = Fn4811(m, fX, kQ, kR, kS, pv, pw)
	a = m.M
	b = m.StepsLeft
	zo = m.G1
	if zo == pv {
		goto ik
	}
	px = zn
	goto ii
ij:
	py = px
	goto V
dB:
	pz = base.B2i32(fZ < 0)
	if fZ < 0 {
		ao = dT
		a2 = pz
		a3 = c2
		az = dM
		aA = dN
		aB = c3
		aC = ah
		ap = Z
		av = dO
		aD = ag
		aE = dP
		aF = dQ
		aG = dR
		aH = ai
		aI = dS
		aJ = k
		aK = l
		goto b
	}
	kT = 0
	pA = kT
	pB = pz
	pC = kT
	pD = kT
	aj = c + 8
	ar = ai + 1
	goto dC
dE:
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	zC = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	cp = zC
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if zD != 0 {
		goto im
	}
in:
	zF = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	if zG&2147418113 == 1717960705 {
		goto io
	}
	pI = cp + 28
	zH = *(*int32)(unsafe.Add(a, uint32(dW)))
	zI = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	if uint32(pI) < uint32(zH+zI<<2) {
		cp = pI
		goto il
	}
W:
	pL = dW + 52
ip:
	pM = 2
	kW = *(*int32)(unsafe.Add(a, uint32(pL)))
	if kW == 0 {
		b4 = pM
		goto X
	}
	zO = *(*int32)(unsafe.Add(a, uint32(kW)))
	if zO&61440 != 8192 {
		b4 = pM
		goto X
	}
	zP = *(*int32)(unsafe.Add(a, uint32(kW+12)))
	b4 = zP
X:
	if Z == 0 {
		goto iq
	}
ir:
	pO = b4 + 24
	zQ = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(zQ)))
	f1 = base.B2i32(am != pP)
	c5 = pP
	S = b4
	an = pO
	goto dF
p:
	zN = *(*int32)(unsafe.Add(a, uint32(dW+48)))
	if zN == f0 {
		goto W
	}
	pL = f0 - 8
	goto ip
io:
	zM = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	pK = *(*int32)(unsafe.Add(a, uint32(zM+4)))
	if pK == 0 {
		goto W
	}
	f0 = pK
	goto p
is:
	kU = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	if zJ&2 != 0 {
		f0 = kU
		goto p
	}
	pJ = kU
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zK = *(*int32)(unsafe.Add(a, uint32(pJ-4)))
	kV = zK & -4
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if zL&2 == 0 {
		pJ = kV
		goto it
	}
	f0 = kV
	goto p
im:
	zE = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if zE != 0 {
		goto is
	}
	goto in
iq:
	if b4 == 0 {
		goto q
	}
	if b4&3 != 0 {
		goto q
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if pN&31 == 27 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = pN | 16384
q:
	goto ir
dG:
	if f1 != 0 {
		c7 = cn
		k8 = f1
		cr = c5
		c8 = a9
		dZ = co
		goto z
	}
	zS = *(*int32)(unsafe.Add(a, uint32(S+28)))
	pQ = *(*int32)(unsafe.Add(a, uint32(zS)))
	pR = base.B2i32(am != pQ)
	if am != pQ {
		c7 = cn
		k8 = pR
		cr = c5
		c8 = a9
		dZ = co
		goto z
	}
	f2 = pR
	goto dH
dI:
	pS = zT
	goto dJ
dK:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(j == 35) != 0 {
		goto iu
	}
	f3 = co
iv:
	zX = m.G1
	if zX == 0 {
		goto iw
	}
	f5 = cn
	kX = f2
	kY = c5
ix:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(j == 36) != 0 {
		goto iy
	}
iz:
	z3 = m.G1
	if z3 == 0 {
		goto iA
	}
	cq = f5
	pZ = kX
	bK = kY
	c6 = f3
	goto dL
iu:
	pT = 0
	m.StepsLeft = b - 1
	zV = Fn5349(m, Z, c, pT, pT, co)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		o = cn
		p = f2
		q = c
		r = c5
		s = a9
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = co
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 35
		goto a
	}
	f3 = zV
	goto iv
iw:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	pU = 0
	pV = base.B2i32(zY&32 == pU)
	if pV == pU {
		goto iB
	}
	f4 = h
iC:
	if f4 == 0 {
		goto iD
	}
	pY = pV
iE:
	z0 = *(*int32)(unsafe.Add(a, _consts[97]))
	f5 = z0
	kX = pY
	kY = f4
	goto ix
iB:
	zZ = *(*int32)(unsafe.Add(a, uint32(h)))
	f4 = zZ
	goto iC
iD:
	pW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	pX = base.B2i32(i == pW)
	if i == pW {
		gx = cn
		lu = pX
		gy = f4
		gz = a9
		gA = f3
		gB = al
		gC = am
		gD = aT
		gE = aP
		goto B
	}
	pY = pX
	goto iE
iy:
	m.StepsLeft = b - 1
	Fn2311(m, f5, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	z2 = m.G1
	if z2 == 1 {
		o = f5
		p = kX
		q = c
		r = kY
		s = a9
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = f3
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 36
		goto a
	}
	goto iz
iA:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	f6 = pZ
	goto dN
dO:
	if f6 != 0 {
		dX = cq
		p7 = f6
		dY = c6
		goto dZ
	}
	f7 = cq + d
	goto dP
dQ:
	z7 = m.G1
	if z7 == 2 {
		goto iF
	}
	f8 = f7
	k0 = ag
	k1 = n
iG:
	Af = m.G1
	Ag = m.G1
	if Ag == 2 {
		goto iH
	}
	p0 = 0
iI:
	if base.B2i32(Af == 0)|base.B2i32(p0 == 0) != 0 {
		goto iJ
	}
	p1 = f8
iK:
	Ap = m.G1
	if Ap == 0 {
		goto iL
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Az = m.G1
	if Az == 1 {
		o = cq
		p = f7
		q = c
		r = bK
		s = a9
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = c6
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 37
		goto a
	}
	f9 = p2
	goto dR
iF:
	z8 = m.G2
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z8))) = Aa - 12
	Ab = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ac = *(*int32)(unsafe.Add(a, uint32(kZ)))
	Ad = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	Ae = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	f8 = Ac
	k0 = Ad
	k1 = Ae
	goto iG
iM:
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = 0
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au + 4
	Av = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = f8
	*(*int32)(unsafe.Add(a, uint32(k2)+4)) = k0
	*(*int32)(unsafe.Add(a, uint32(k2)+8)) = k1
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay + 12
	p2 = 0
	goto Y
iH:
	Ah = m.G2
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Aj - 4
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	p0 = Am
	goto iI
iJ:
	m.StepsLeft = b - 1
	An = Fn4948(m, f8, k0, k1)
	a = m.M
	b = m.StepsLeft
	Ao = m.G1
	if Ao == 1 {
		goto iM
	}
	p1 = An
	goto iK
iL:
	p2 = p1
	goto Y
dS:
	m.StepsLeft = b - 1
	AB = Fn5349(m, Z, c, cq, f9, c6)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		o = cq
		p = f9
		q = c
		r = bK
		s = a9
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = c6
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 38
		goto a
	}
	ga = AB
	goto dT
dU:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	p4 = base.B2i32(p3&32 == 0)
	if p3&32 == 0 {
		goto iN
	}
	AE = *(*int32)(unsafe.Add(a, uint32(h)))
	p5 = AE
iO:
	if p5 == d {
		goto iP
	}
iQ:
	AG = *(*int32)(unsafe.Add(a, _consts[97]))
	gb = AG
	k3 = p4
	goto dV
iN:
	p5 = h
	goto iO
iP:
	p6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	AF = base.B2i32(i == p6)
	if i == p6 {
		qj = AF
		qk = p4
		lb = bK
		lc = a9
		ld = ga
		bz = am
		goto eb
	}
	goto iQ
dW:
	m.StepsLeft = b - 1
	Fn2311(m, gb, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		o = gb
		p = k3
		q = c
		r = bK
		s = a9
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = ga
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 39
		goto a
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	p8 = 1
	p9 = base.B2i32(am != ai)
	if p9 != 0 {
		gc = d + am
		gd = p8
		goto d1
	}
	ct = dX
	gq = p9
	cu = bK
	cv = p8
	cw = dY
	cx = al
	b7 = ar
	cy = aT
	cz = aP
	goto i
d2:
	AM = m.G1
	if AM == 2 {
		goto iR
	}
	ge = gc
	k5 = ag
	k6 = n
iS:
	AU = m.G1
	AV = m.G1
	if AV == 2 {
		goto iT
	}
	qa = 0
iU:
	if base.B2i32(AU == 0)|base.B2i32(qa == 0) != 0 {
		goto iV
	}
	qb = ge
iW:
	A4 = m.G1
	if A4 == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Be = m.G1
	if Be == 1 {
		o = dX
		p = gc
		q = c
		r = bK
		s = gd
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = dY
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 40
		goto a
	}
	gf = qc
	goto d3
iR:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 12
	AQ = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AR = *(*int32)(unsafe.Add(a, uint32(k4)))
	AS = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	AT = *(*int32)(unsafe.Add(a, uint32(k4)+8))
	ge = AR
	k5 = AS
	k6 = AT
	goto iS
iY:
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = 0
	A7 = m.G2
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = A9 + 4
	Ba = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(Ba)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = ge
	*(*int32)(unsafe.Add(a, uint32(k7)+4)) = k5
	*(*int32)(unsafe.Add(a, uint32(k7)+8)) = k6
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd + 12
	qc = 0
	goto Z
iT:
	AW = m.G2
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = AY - 4
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	qa = A1
	goto iU
iV:
	m.StepsLeft = b - 1
	A2 = Fn4948(m, ge, k5, k6)
	a = m.M
	b = m.StepsLeft
	A3 = m.G1
	if A3 == 1 {
		goto iY
	}
	qb = A2
	goto iW
iX:
	qc = qb
	goto Z
d4:
	ct = dX
	gq = gf
	cu = bK
	cv = gd
	cw = dY
	cx = al
	b7 = gf + am
	cy = aT
	cz = aP
	goto i
d5:
	gg = k8
	goto d6
d7:
	m.StepsLeft = b - 1
	Bi = Fn5349(m, Z, c, c7, gg, dZ)
	a = m.M
	b = m.StepsLeft
	Bj = m.G1
	if Bj == 1 {
		o = c7
		p = gg
		q = c
		r = cr
		s = c8
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = dZ
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 41
		goto a
	}
	gh = Bi
	goto d8
d9:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k9 = base.B2i32(qd&32 == 0)
	if qd&32 == 0 {
		goto iZ
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(h)))
	la = Bl
i0:
	Bm = base.B2i32(la != d)
	if la != d {
		lD = Bm
		iK = k9
		iL = c
		iM = cr
		iN = j
		iO = c8
		iP = d
		iQ = S
		iR = an
		iS = ah
		iT = Z
		iU = gh
		iV = h
		iW = ag
		iX = f
		iY = al
		iZ = am
		i0 = i
		i1 = aj
		i2 = e
		i3 = ai
		i4 = aT
		i5 = g
		i6 = n
		i7 = aP
		i8 = ar
		goto I
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aj)))
	Bn = base.B2i32(i != qe)
	if i != qe {
		lD = Bn
		iK = k9
		iL = c
		iM = cr
		iN = j
		iO = c8
		iP = d
		iQ = S
		iR = an
		iS = ah
		iT = Z
		iU = gh
		iV = h
		iW = ag
		iX = f
		iY = al
		iZ = am
		i0 = i
		i1 = aj
		i2 = e
		i3 = ai
		i4 = aT
		i5 = g
		i6 = n
		i7 = aP
		i8 = ar
		goto I
	}
	qf = *(*int32)(unsafe.Add(a, uint32(S+28)))
	Bo = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = qf
	qh = k9
	qi = Bo
	goto ea
iZ:
	la = h
	goto i0
ec:
	ql = S + 20
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	gi = base.B2i32(qm < 2)
	le = qm
	b5 = ql
	goto ed
ee:
	if gi != 0 {
		qA = gi
		lh = le
		gl = lb
		qB = lc
		gm = ld
		gn = aP
		goto es
	}
	qn = 4
	qo = 1
	goto ef
eh:
	Bs = *(*int32)(unsafe.Add(a, uint32(an)))
	qr = *(*int32)(unsafe.Add(a, uint32(Bs+b6)))
	da = qr
	cs = base.B2i32(qr == -1)
	goto ei
ej:
	if cs != 0 {
		d2 = lf
		qu = da
		lg = d0
		goto ep
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(S+28)))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu+b6)))
	db = Bv - da
	goto ek
el:
	m.StepsLeft = b - 1
	Bx = Fn5349(m, Z, c, da, db, d0)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		o = b6
		p = db
		q = c
		r = da
		s = c9
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = d0
		z = h
		A = ag
		B = f
		C = al
		D = bz
		E = i
		F = aj
		G = e
		H = ai
		I = b5
		J = g
		K = n
		L = cs
		N = ar
		O = 42
		goto a
	}
	gj = Bx
	goto em
en:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if BA&32 != 0 {
		goto i1
	}
	d1 = h
i2:
	if d1 != d {
		lE = b6
		ja = db
		jb = c
		jc = d1
		jd = j
		je = c9
		jf = d
		jg = S
		jh = an
		ji = ah
		jj = Z
		jk = gj
		jl = h
		jm = ag
		jn = f
		jo = al
		jp = bz
		jq = i
		jr = aj
		js = e
		jt = ai
		ju = b5
		jv = g
		jw = n
		jx = cs
		jy = ar
		goto J
	}
	BC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if i != BC {
		lE = b6
		ja = db
		jb = c
		jc = d1
		jd = j
		je = c9
		jf = d
		jg = S
		jh = an
		ji = ah
		jj = Z
		jk = gj
		jl = h
		jm = ag
		jn = f
		jo = al
		jp = bz
		jq = i
		jr = aj
		js = e
		jt = ai
		ju = b5
		jv = g
		jw = n
		jx = cs
		jy = ar
		goto J
	}
	BD = *(*int32)(unsafe.Add(a, uint32(b5)))
	qs = BD
	qt = d1
	goto eo
i1:
	BB = *(*int32)(unsafe.Add(a, uint32(h)))
	d1 = BB
	goto i2
eq:
	qv = b6 + 4
	gk = c9 + 1
	qw = base.B2i32(gk < d2)
	if gk < d2 {
		b6 = qv
		lf = d2
		qp = qw
		c9 = gk
		d0 = lg
		qq = cs
		goto eg
	}
	qx = qv
	qy = qw
	qz = gk
	goto er
et:
	li = 0
	if f == 2 {
		goto i3
	}
	gp = al + 1
	qC = base.B2i32(e <= gp)
	if e <= gp {
		gx = bz
		lu = qC
		gy = gl
		gz = li
		gA = gm
		gB = gp
		gC = bz
		gD = b5
		gE = gn
		goto B
	}
	qD = bz
	qE = qC
	qF = li
	qG = gp
	goto eu
i3:
	ct = bz
	gq = lh
	cu = gl
	cv = li
	cw = gm
	cx = al
	b7 = bz
	cy = b5
	cz = gn
	goto i
ev:
	d3 = gq
	goto ew
ex:
	if d3 != 0 {
		goto A
	}
	if S == 0 {
		goto r
	}
	if S&3 != 0 {
		goto r
	}
	qH = *(*int32)(unsafe.Add(a, uint32(S)))
	if qH&31 == 27 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = qH & -16385
r:
	goto ey
ez:
	lj = 0
	BJ = m.G1
	if BJ == 2 {
		goto i4
	}
	ll = S
	qI = lj
	qJ = lj
i5:
	BR = m.G1
	if BR == 2 {
		goto i6
	}
	qK = lj
i7:
	BY = m.G1
	if BY == 0 {
		goto i8
	}
	lo = qI
	lp = qJ
i9:
	Cb = m.G1
	qN = 0
	if base.B2i32(Cb == qN)|base.B2i32(qK == qN) != 0 {
		goto ja
	}
aa:
	Cm = m.G1
	if Cm == 1 {
		o = ct
		p = d3
		q = c
		r = cu
		s = cv
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = cw
		z = h
		A = ag
		B = f
		C = cx
		D = b7
		E = i
		F = aj
		G = e
		H = ai
		I = cy
		J = g
		K = n
		L = cz
		N = ar
		O = 43
		goto a
	}
	goto A
i4:
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM - 12
	BN = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(BN)))
	BO = *(*int32)(unsafe.Add(a, uint32(lk)))
	BP = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	BQ = *(*int32)(unsafe.Add(a, uint32(lk)+8))
	ll = BO
	qI = BP
	qJ = BQ
	goto i5
jb:
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = 0
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch + 4
	Ci = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(Ci)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ll
	*(*int32)(unsafe.Add(a, uint32(lq)+4)) = lo
	*(*int32)(unsafe.Add(a, uint32(lq)+8)) = lp
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl + 12
	goto aa
i6:
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU - 4
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	qK = BX
	goto i7
i8:
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	BZ = *(*int32)(unsafe.Add(a, uint32(gr+8)))
	cA = BZ
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if B0 != 0 {
		goto jd
	}
je:
	B2 = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	if B3&2147418113 == 1717960705 {
		goto jf
	}
	qL = cA + 28
	B6 = *(*int32)(unsafe.Add(a, uint32(gr)))
	B7 = *(*int32)(unsafe.Add(a, uint32(gr+4)))
	if uint32(qL) < uint32(B6+B7<<2) {
		cA = qL
		goto jc
	}
	gs = 0
s:
	lo = gs
	lp = gr
	goto i9
jg:
	lm = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	if B8&2 != 0 {
		gs = lm
		goto s
	}
	qM = lm
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(qM-4)))
	ln = B9 & -4
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if Ca&2 == 0 {
		qM = ln
		goto jh
	}
	gs = ln
	goto s
jd:
	B1 = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	if B1 != 0 {
		goto jg
	}
	goto je
jf:
	B4 = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	B5 = *(*int32)(unsafe.Add(a, uint32(B4+4)))
	gs = B5
	goto s
ja:
	qO = 1
	m.StepsLeft = b - 1
	Fn6197(m, lp, lo, qO, ll)
	a = m.M
	b = m.StepsLeft
	Cc = m.G1
	if Cc == qO {
		goto jb
	}
	goto aa
eA:
	qP = 0
	Co = m.G1
	if Co == 2 {
		goto ji
	}
	gu = ah
	lr = c
	ls = b7
	lt = qP
jj:
	Cx = m.G1
	Cy = m.G1
	if Cy == 2 {
		goto jk
	}
	qQ = qP
jl:
	if base.B2i32(Cx == 0)|base.B2i32(qQ == 0) != 0 {
		goto jm
	}
	qT = gu
jn:
	CH = m.G1
	if CH == 0 {
		goto jo
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	CR = m.G1
	if CR == 1 {
		o = ct
		p = d3
		q = c
		r = cu
		s = cv
		t = d
		u = S
		v = an
		w = ah
		x = Z
		y = cw
		z = h
		A = ag
		B = f
		C = cx
		D = b7
		E = i
		F = aj
		G = e
		H = ai
		I = cy
		J = g
		K = n
		L = cz
		N = ar
		O = 44
		goto a
	}
	gw = qU
	goto eB
ji:
	Cp = m.G2
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cr - 16
	Cs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Ct = *(*int32)(unsafe.Add(a, uint32(gt)))
	Cu = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	Cv = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	Cw = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	gu = Ct
	lr = Cu
	ls = Cv
	lt = Cw
	goto jj
jp:
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = qS
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM + 4
	CN = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gu
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = ls
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = lt
	CO = m.G2
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = CQ + 16
	qU = 0
	goto ab
jk:
	Cz = m.G2
	CA = m.G2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CB - 4
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	qQ = CE
	goto jl
jm:
	qR = 1
	qS = 0
	m.StepsLeft = b - 1
	CF = Fn4811(m, gu, lr, ls, lt, qR, qS)
	a = m.M
	b = m.StepsLeft
	CG = m.G1
	if CG == qR {
		goto jp
	}
	qT = CF
	goto jn
jo:
	qU = qT
	goto ab
eC:
	qV = base.B2i32(0 <= gw)
	if 0 <= gw {
		cn = ct
		pE = qV
		pF = cu
		a9 = cv
		pG = S
		pH = an
		co = cw
		al = cx
		am = b7
		aT = cy
		aP = cz
		goto dD
	}
	qW = qV
	goto eD
eE:
	qX = base.B2i32(S == 0)
	if S == 0 {
		ao = gx
		a2 = qX
		a3 = gy
		az = gz
		aA = S
		aB = an
		aC = ah
		ap = Z
		av = gA
		aD = ag
		aE = gB
		aF = gC
		aG = aj
		aH = ai
		aI = gD
		aJ = gE
		aK = ar
		goto b
	}
	if S == 0 {
		goto t
	}
	if S&3 != 0 {
		goto t
	}
	qY = *(*int32)(unsafe.Add(a, uint32(S)))
	if qY&31 == 27 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = qY & -16385
t:
	qZ = qX
	goto eF
eG:
	q0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d4 = base.B2i32(q0 <= 0)
	cB = q0
	goto eH
eI:
	if d4 != 0 {
		lw = ao
		lx = d4
		goto C
	}
	if f != 2 {
		goto ac
	}
	if e < 0 {
		goto ac
	}
	if cB <= ao {
		lw = ao
		lx = d4
		goto C
	}
ac:
	dc = cB - ao
	goto eJ
eK:
	m.StepsLeft = b - 1
	CX = Fn5349(m, ap, c, ao, dc, av)
	a = m.M
	b = m.StepsLeft
	CY = m.G1
	if CY == 1 {
		o = ao
		p = dc
		q = c
		r = cB
		s = az
		t = d
		u = aA
		v = aB
		w = aC
		x = ap
		y = av
		z = h
		A = aD
		B = f
		C = aE
		D = aF
		E = i
		F = aG
		G = e
		H = aH
		I = aI
		J = g
		K = n
		L = aJ
		N = aK
		O = 45
		goto a
	}
	q1 = CX
	goto eL
eM:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if C0&32 != 0 {
		goto jq
	}
	lv = h
jr:
	C2 = base.B2i32(lv != d)
	if lv != d {
		lF = C2
		lG = dc
		lH = c
		lI = cB
		lJ = j
		lK = az
		lL = d
		lM = aA
		lN = aB
		lO = aC
		lP = ap
		lQ = av
		lR = h
		lS = aD
		lT = f
		lU = aE
		lV = aF
		lW = i
		lX = aG
		lY = e
		lZ = aH
		l3 = aI
		l4 = g
		l5 = n
		l6 = aJ
		l7 = aK
		goto K
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q3 = base.B2i32(i != q2)
	if i != q2 {
		lF = q3
		lG = dc
		lH = c
		lI = cB
		lJ = j
		lK = az
		lL = d
		lM = aA
		lN = aB
		lO = aC
		lP = ap
		lQ = av
		lR = h
		lS = aD
		lT = f
		lU = aE
		lV = aF
		lW = i
		lX = aG
		lY = e
		lZ = aH
		l3 = aI
		l4 = g
		l5 = n
		l6 = aJ
		l7 = aK
		goto K
	}
	q4 = q3
	goto eN
jq:
	C1 = *(*int32)(unsafe.Add(a, uint32(h)))
	lv = C1
	goto jr
eO:
	q5 = ap
	goto eP
eQ:
	q6 = c
	goto eR
eS:
	m.G0 = g + 16
	m.StepsLeft = b
	return dd
eT:
	C6 = *(*int32)(unsafe.Add(a, _consts[97]))
	g2 = C6
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn2311(m, g2, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	C8 = m.G1
	if C8 == 1 {
		o = g2
		p = gF
		q = gG
		r = gH
		s = gI
		t = gJ
		u = gK
		v = gL
		w = gM
		x = gN
		y = gO
		z = gP
		A = gQ
		B = gR
		C = gS
		D = gT
		E = gU
		F = gV
		G = gW
		H = gX
		I = gY
		J = g
		K = gZ
		L = g0
		N = g1
		O = 46
		goto a
	}
	goto eW
eX:
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	Db = *(*int32)(unsafe.Add(a, _consts[97]))
	hs = Db
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn2311(m, hs, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	Dd = m.G1
	if Dd == 1 {
		o = hs
		p = g3
		q = g4
		r = g5
		s = g7
		t = g8
		u = g9
		v = ha
		w = hb
		x = hc
		y = hd
		z = he
		A = hf
		B = hg
		C = hh
		D = hi
		E = hj
		F = hk
		G = hl
		H = hm
		I = hn
		J = ho
		K = hp
		L = hq
		N = hr
		O = 47
		goto a
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	Dg = *(*int32)(unsafe.Add(a, _consts[97]))
	hS = Dg
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn2311(m, hS, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	Di = m.G1
	if Di == 1 {
		o = hS
		p = ht
		q = hu
		r = hv
		s = hx
		t = hy
		u = hz
		v = hA
		w = hB
		x = hC
		y = hD
		z = hE
		A = hF
		B = hG
		C = hH
		D = hI
		E = hJ
		F = hK
		G = hL
		H = hM
		I = hN
		J = hO
		K = hP
		L = hQ
		N = hR
		O = 48
		goto a
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	Dl = *(*int32)(unsafe.Add(a, _consts[97]))
	ij = Dl
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn2311(m, ij, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	Dn = m.G1
	if Dn == 1 {
		o = ij
		p = hT
		q = hU
		r = hV
		s = hX
		t = hY
		u = hZ
		v = h0
		w = h1
		x = h2
		y = h3
		z = h4
		A = h5
		B = h6
		C = h7
		D = h8
		E = h9
		F = ia
		G = ib
		H = ic
		I = id
		J = ie
		K = ig
		L = ih
		N = ii
		O = 49
		goto a
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	Dq = *(*int32)(unsafe.Add(a, _consts[97]))
	iJ = Dq
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn2311(m, iJ, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	Ds = m.G1
	if Ds == 1 {
		o = iJ
		p = ik
		q = il
		r = im
		s = io
		t = ip
		u = iq
		v = ir
		w = is
		x = it
		y = iu
		z = iv
		A = iw
		B = ix
		C = iy
		D = iz
		E = iA
		F = iB
		G = iC
		H = iD
		I = iE
		J = iF
		K = iG
		L = iH
		N = iI
		O = 50
		goto a
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	Dv = *(*int32)(unsafe.Add(a, _consts[97]))
	i9 = Dv
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn2311(m, i9, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	Dx = m.G1
	if Dx == 1 {
		o = i9
		p = iK
		q = iL
		r = iM
		s = iO
		t = iP
		u = iQ
		v = iR
		w = iS
		x = iT
		y = iU
		z = iV
		A = iW
		B = iX
		C = iY
		D = iZ
		E = i0
		F = i1
		G = i2
		H = i3
		I = i4
		J = i5
		K = i6
		L = i7
		N = i8
		O = 51
		goto a
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	DA = *(*int32)(unsafe.Add(a, _consts[97]))
	jz = DA
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn2311(m, jz, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	DC = m.G1
	if DC == 1 {
		o = jz
		p = ja
		q = jb
		r = jc
		s = je
		t = jf
		u = jg
		v = jh
		w = ji
		x = jj
		y = jk
		z = jl
		A = jm
		B = jn
		C = jo
		D = jp
		E = jq
		F = jr
		G = js
		H = jt
		I = ju
		J = jv
		K = jw
		L = jx
		N = jy
		O = 52
		goto a
	}
	goto fq
fr:
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	DF = *(*int32)(unsafe.Add(a, _consts[97]))
	l8 = DF
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn2311(m, l8, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	DH = m.G1
	if DH == 1 {
		o = l8
		p = lG
		q = lH
		r = lI
		s = lK
		t = lL
		u = lM
		v = lN
		w = lO
		x = lP
		y = lQ
		z = lR
		A = lS
		B = lT
		C = lU
		D = lV
		E = lW
		F = lX
		G = lY
		H = lZ
		I = l3
		J = l4
		K = l5
		L = l6
		N = l7
		O = 53
		goto a
	}
	goto fv
fw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, qe, qf, qg, qh, qi, ad, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, L, eF, eG, X, jQ, cy, dw, jR, hd, cz, aB, Y, ax, R int32
	var aY, aa, aJ, ab, ac, aC, S, T, U, V, cA, W, g, qK, qL, qM int32
	var qN, qO, qP, qQ, h, qR, jS, eH, eI, K, qS, jT, qT, qU, ah, qV int32
	var jU, bX, eJ, qW, jV, jW, jX, he, hf, qX, qY, jY, qZ, hg, q0, cB int32
	var jZ, q1, j0, eK, bY, q2, j1, j2, j3, hh, hi, q3, q4, q5, hj, q6 int32
	var j4, aK, q7, q8, eL, eM, q9, eN, eO, j5, ra, hk, j6, rb, dx, cC int32
	var aZ, ag, f, rc, dy, rd, j7, re, rf, hl, rg, a0, hm, rh, ri, rj int32
	var d, rk, cD, rl, rm, rn, hn, ro, rp, eP, j8, rq, rr, rs, j9, c int32
	var rt, ka, ru, rv, eQ, kb, kc, eR, bZ, cE, cF, rw, eS, rx, ry, rz int32
	var eT, rA, rB, rC, dz, kd, ke, kf, kg, eU, eV, e, rD, ho, kh, rE int32
	var ki, kj, rF, hp, hq, kk, kl, hr, hs, a1, aj, am, rG, ht, eW, km int32
	var hu, eX, hv, bD, eY, rH, rI, rJ, eZ, rK, rL, e0, kn, bd, ko, cG int32
	var rM, e1, rN, kp, kq, rO, kr, rP, hw, rQ, rR, rS, rT, rU, ks, rV int32
	var rW, kt, ku, rX, rY, rZ, r0, r1, r2, r3, kv, r4, r5, r6, e2, hx int32
	var r7, kw, r8, r9, hy, sa, sb, sc, sd, se, sf, sg, kx, sh, si, sj int32
	var ky, sk, kz, dA, sl, dB, sm, sn, hz, so, sp, sq, sr, ss, hA, st int32
	var su, sv, e3, kA, kB, sw, sx, sy, sz, sA, sB, sC, hB, sD, sE, sF int32
	var e4, hC, sG, kC, sH, sI, a2, sJ, sK, sL, kD, sM, sN, kE, sO, kF int32
	var kG, kH, sP, sQ, sR, sS, sT, sU, hD, sV, sW, sX, kI, sY, kJ, kK int32
	var e5, sZ, s0, s1, kL, kM, hE, e6, s2, e7, s3, s4, s5, dC, s6, kN int32
	var kO, kP, hF, e8, kQ, s7, e9, s8, s9, ta, fa, tb, kR, kS, tc, cH int32
	var hG, kT, dD, td, kU, kV, kW, te, kX, kY, kZ, tf, hH, k0, k1, tg int32
	var hI, fb, th, k2, k3, hJ, hK, ti, fc, fd, tj, tk, tl, fe, tm, hL int32
	var k4, k5, cI, k6, hM, hN, be, bE, tn, ff, to, tp, tq, dE, tr, ts int32
	var tt, k7, aL, bf, fg, tu, k8, k9, hO, fh, tv, tw, tx, fi, ty, tz int32
	var la, b0, hP, tA, lb, tB, hQ, tC, tD, tE, tF, tG, lc, tH, tI, ld int32
	var le, tJ, tK, tL, tM, tN, tO, tP, lf, tQ, tR, tS, fj, hR, tT, lg int32
	var tU, tV, hS, tW, tX, tY, tZ, t0, t1, t2, lh, t3, t4, t5, li, t6 int32
	var lj, cJ, t7, fk, t8, t9, hT, ua, ub, uc, ud, ue, hU, uf, ug, uh int32
	var fl, lk, ll, ui, uj, uk, ul, um, un, uo, hV, up, uq, ur, fm, hW int32
	var us, lm, ut, uu, a3, uv, uw, ux, ln, uy, uz, lo, uA, lp, lq, lr int32
	var uB, uC, uD, uE, uF, uG, hX, uH, uI, uJ, ls, uK, lt, lu, dF, uL int32
	var dG, uM, uN, hY, uO, uP, uQ, uR, uS, hZ, uT, uU, uV, fn, lv, lw int32
	var uW, uX, uY, uZ, u0, u1, u2, h0, u3, u4, u5, fo, h1, u6, lx, u7 int32
	var u8, a4, u9, va, vb, ly, vc, vd, lz, ve, lA, lB, lC, vf, vg, vh int32
	var vi, vj, vk, h2, vl, vm, vn, lD, vo, lE, lF, fp, vp, vq, vr, lG int32
	var lH, lI, h3, fq, fr, vs, fs, ft, vt, vu, vv, dH, vw, lJ, lK, vx int32
	var lL, h4, b1, b2, fu, b3, b4, P, Q, vy, vz, lM, vA, vB, lN, lO int32
	var h5, h6, h7, cK, vC, dI, vD, vE, vF, vG, vH, dJ, vI, vJ, vK, vL int32
	var vM, aM, lP, lQ, h8, h9, vN, vO, vP, vQ, vR, vS, vT, fv, vU, lR int32
	var fw, fx, vV, lS, vW, lT, vX, vY, a5, vZ, fy, ia, fz, fA, v0, lU int32
	var lV, fB, fC, v1, lW, v2, v3, lX, v4, lY, ib, v5, v6, lZ, v7, l4 int32
	var l5, ic, id, v8, v9, wa, wb, l6, bF, wc, l7, ie, ig, ih, ii, ij int32
	var wd, we, wf, wg, wh, wi, dK, wj, wk, wl, wm, wn, wo, wp, ik, l8 int32
	var l9, wq, cL, fD, fE, N, cM, O, wr, fF, fG, ws, ma, wt, wu, dL int32
	var wv, il, ww, mb, mc, md, aD, aE, aF, an, bg, ai, im, in, ay, dM int32
	var at, ak, aN, dN, az, au, aO, wx, wy, wz, bG, wA, fH, wB, wC, fI int32
	var wD, wE, wF, ao, wG, fJ, b5, wH, me, wI, wJ, wK, mf, aP, wL, aG int32
	var io, wM, mg, wN, wO, fK, wP, wQ, ip, wR, wS, wT, wU, wV, iq, wW int32
	var wX, wY, fL, mh, mi, wZ, w0, w1, w2, w3, w4, w5, ir, w6, w7, w8 int32
	var fM, is, w9, mj, xa, xb, a6, xc, xd, xe, mk, xf, xg, ml, xh, mm int32
	var mn, mo, xi, xj, xk, xl, xm, xn, it, xo, xp, xq, mp, xr, mq, mr int32
	var fN, xs, xt, xu, xv, xw, xx, ms, xy, xz, fO, iu, xA, xB, xC, xD int32
	var xE, xF, xG, xH, mt, xI, xJ, mu, xK, xL, xM, xN, xO, xP, xQ, mv int32
	var xR, xS, xT, mw, xU, bH, xV, iv, xW, mx, iw, ix, xX, xY, xZ, my int32
	var aQ, fP, x0, fQ, fR, x1, x2, mz, fS, fT, fU, x3, x4, x5, iy, x6 int32
	var mA, iz, iA, iB, iC, iD, x7, mB, mC, dO, mD, iE, mE, mF, iF, mG int32
	var x8, x9, fV, fW, ya, yb, yc, dP, dQ, dR, cN, dS, dT, dU, yd, mH int32
	var mI, mJ, fX, cO, cP, mK, bI, fY, cQ, mL, dV, ye, mM, mN, fZ, dW int32
	var dX, yf, mO, f0, iG, yg, iH, yh, yi, yj, yk, yl, dY, ym, yn, yo int32
	var yp, iI, cR, cS, mP, yq, yr, ys, yt, yu, yv, yw, dZ, yx, yy, mQ int32
	var b6, mR, yz, mS, mT, yA, yB, f1, yC, mU, yD, yE, d0, yF, yG, yH int32
	var d1, f2, yI, yJ, mV, yK, d2, yL, iJ, iK, iL, yM, yN, yO, mW, mX int32
	var mY, yP, yQ, yR, f3, f4, f5, f6, yS, yT, yU, yV, yW, yX, d3, yY int32
	var yZ, y0, mZ, y1, iM, y2, m0, iN, cT, iO, y3, y4, f7, y5, y6, y7 int32
	var m1, y8, iP, iQ, m2, y9, za, m3, iR, m4, m5, m6, m7, iS, zb, m8 int32
	var m9, na, nb, nc, nd, f8, cU, f9, iT, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, zc, ne, nf, ap, ng, a7, nh, iU, aU, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, zd, ni, cV, gk, ze, zf, b7, gl, zg int32
	var nj, nk, gm, gn, zh, nl, zi, zj, zk, nm, gp, zl, iV, nn, zm, zn int32
	var iW, no, np, nq, zo, nr, ns, d4, nt, iX, nu, nv, iY, nw, gq, gr int32
	var b8, zp, zq, gs, gt, iZ, Z, bh, d5, aq, d6, d7, b9, cW, ca, i0 int32
	var cb, bi, cc, cd, ce, cf, cg, zr, zs, nx, i1, cX, ny, i2, nz, nA int32
	var i3, i4, nB, nC, nD, nE, nF, gu, gv, d8, nG, i5, nH, gw, gx, nI int32
	var nJ, gy, nK, i6, gz, gA, nL, nM, nN, i7, nO, nP, gB, gC, nQ, nR int32
	var nS, nT, nU, nV, nW, gD, gE, gF, zt, nX, zu, zv, d9, zw, gG, zx int32
	var nY, nZ, ar, aH, aI, al, gH, ea, aR, eb, aA, av, aS, cY, aT, i8 int32
	var aV, a8, zy, zz, zA, aw, zB, zC, gI, zD, zE, zF, as, zG, gJ, gK int32
	var zH, n0, zI, zJ, zK, n1, bj, zL, i9, zM, n2, zN, n3, gL, gM, zO int32
	var zP, ja, zQ, zR, zS, zT, zU, jb, zV, zW, zX, gN, n4, n5, zY, zZ int32
	var z0, z1, z2, z3, z4, jc, z5, z6, z7, gO, jd, z8, n6, z9, Aa, a9 int32
	var Ab, Ac, Ad, n7, Ae, Af, n8, Ag, n9, oa, ob, Ah, Ai, Aj, Ak, Al int32
	var Am, je, An, Ao, Ap, oc, Aq, od, oe, gP, Ar, As, At, Au, Av, Aw int32
	var of, Ax, Ay, gQ, jf, Az, AA, AB, AC, AD, AE, AF, AG, og, AH, AI int32
	var oh, AJ, AK, AL, AM, AN, AO, AP, oi, AQ, AR, AS, oj, AT, bU, AU int32
	var AV, ok, ol, jg, jh, AW, AX, AY, om, ec, aW, AZ, on, ji, jj, jk int32
	var A0, A1, A2, oo, A3, op, oq, gR, bV, aX, bk, gS, bW, A4, or, os int32
	var gT, cZ, c0, A5, ot, gU, jl, A6, jm, A7, A8, A9, Ba, Bb, ed, Bc int32
	var Bd, Be, Bf, jn, c1, c2, ou, Bg, Bh, Bi, Bj, Bk, Bl, Bm, ee, Bn int32
	var Bo, ov, ch, ow, Bp, ox, oy, Bq, Br, gV, Bs, oz, Bt, Bu, ef, Bv int32
	var Bw, Bx, eg, gW, By, Bz, oA, BA, eh, BB, jo, jp, jq, BC, BD, BE int32
	var oB, oC, oD, BF, BG, BH, gX, gY, gZ, g0, BI, BJ, BK, BL, BM, BN int32
	var ei, BO, BP, BQ, oE, BR, jr, BS, oF, ci, g1, g2, BT, g3, BU, BV int32
	var g4, BW, BX, BY, js, BZ, jt, ju, oG, B0, B1, oH, jv, oI, jw, oJ int32
	var oK, oL, jx, g5, B2, oM, oN, jy, oO, g6, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, cj, ba, ck, bl, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var B3, oX, c3, g7, B4, B5, ej, cv, B6, B7, oY, oZ, g8, o0, o1, B8 int32
	var B9, Ca, o2, g9, Cb, jz, o3, Cc, Cd, jA, o4, o5, Ce, o6, o7, ek int32
	var o8, jB, o9, pa, jC, pb, ha, c4, hb, Cf, Cg, el, jD, jE, pc, pd int32
	var jF, jG, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int32
	var ps, pt, Ch, bb, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bc, bw int32
	var bx, by, bz, bA, bB, Ci, bC, em, en, eo, ep, eq, er, es, cw, c5 int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, Cj, Ck, Cl, Cm, Cn, Co, Cp int32
	var Cq, pu, Cr, Cs, eC, eD, Ct, Cu, Cv, Cw, Cx, Cy, Cz, jH, CA, pv int32
	var CB, pw, px, CC, CD, py, CE, jI, CF, CG, jJ, CH, CI, pz, CJ, CK int32
	var pA, pB, pC, CL, CM, CN, CO, CP, CQ, pD, CR, CS, CT, CU, CV, pE int32
	var c6, c7, cx, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, CW, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, dv, pN, pO, pP, pQ, jK, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, p1, p2, CX, p3, p4, eE, p5, jL, p6, p7, jM, p8, CY int32
	var CZ, jN, C0, C1, C2, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var C3, C4, C5, C6, C7, C8, ae, C9, Da, Db int32
	var p9, hc, Dc, qa, qb, jO, Dd, qc, qd, jP int64
	_ = CI
	af = 0
	qe = m.G1
	if qe == 2 {
		goto V
	}
	L = l0
	eF = l1
	eG = l2
	X = l3
	jQ = af
	cy = af
	dw = af
	jR = af
	hd = af
	cz = af
	aB = af
	Y = af
	ax = af
	R = af
	aY = af
	aa = af
	aJ = af
	ab = af
	ac = af
	aC = af
	S = af
	T = af
	U = af
	V = af
	cA = af
	W = af
	g = af
W:
	qK = m.G1
	if qK == 2 {
		goto X
	}
	h = af
Y:
	qR = m.G1
	if qR == 0 {
		goto Z
	}
	eI = jQ
	K = jR
aa:
	qS = m.G1
	jT = 0
	if base.B2i32(qS == jT)|base.B2i32(h == jT) != 0 {
		goto ab
	}
	ah = hd
ac:
	qV = m.G1
	if qV == 0 {
		goto ad
	}
	bX = eF
	eJ = eG
ae:
	qW = m.G1
	if qW == 0 {
		goto af
	}
	hf = eJ
ag:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	hg = bX
ai:
	q0 = m.G1
	if q0 == 0 {
		goto aj
	}
ak:
	cB = hg
	jZ = hf
al:
	q1 = m.G1
	if q1 == 0 {
		goto am
	}
	eK = jZ
	bY = eI
an:
	q2 = m.G1
	if q2 == 0 {
		goto ao
	}
	hi = eK
ap:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(h == 2) != 0 {
		goto aq
	}
	hj = bY
ar:
	q6 = m.G1
	if q6 == 0 {
		goto as
	}
at:
	j4 = hi
	aK = hj
au:
	q7 = m.G1
	if q7 == 0 {
		goto av
	}
	eL = j4
	eM = dw
aw:
	q9 = m.G1
	if q9 == 0 {
		goto ax
	}
	dx = eL
	cC = cy
	aZ = eM
	ag = cz
	f = cA
ay:
	rc = m.G1
	if rc == 0 {
		goto az
	}
	dy = cB
aA:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(h == 3) != 0 {
		goto aB
	}
	hl = dx
aC:
	rg = m.G1
	if rg == 0 {
		c6 = L
		c7 = dy
		cx = hl
		c8 = X
		c9 = aK
		da = cC
		db = aZ
		dc = ah
		dd = ag
		de = aB
		df = Y
		dg = ax
		dh = R
		di = aY
		dj = aa
		dk = aJ
		dl = ab
		dm = ac
		dn = aC
		do = S
		dp = T
		dq = U
		dr = V
		ds = f
		dt = W
		du = g
		goto d
	}
	a0 = dy
	hm = hl
aD:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(h == 4) != 0 {
		goto aE
	}
	d = aY
aF:
	rk = m.G1
	if rk != 0 {
		goto aG
	}
	cD = d
aH:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(h == 5) != 0 {
		goto aI
	}
	hn = cC
aJ:
	ro = m.G1
	rp = m.G1
	if rp != 0 {
		goto aK
	}
	eP = base.B2i32(cD == hn)
aL:
	if eP != 0 {
		goto aM
	}
	j8 = 1
aN:
	if j8 != 0 {
		goto aO
	}
	c = cD
aP:
	rt = m.G1
	if rt == 0 {
		goto aQ
	}
	eR = a0
	bZ = aK
	cE = eP
	cF = aJ
aR:
	rw = m.G1
	if rw == 0 {
		goto aS
	}
	eS = eR
aT:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(h == 7) != 0 {
		goto aU
	}
	eT = eS
aV:
	rA = m.G1
	if rA == 0 {
		goto aW
	}
	ke = eT
	kf = bZ
	kg = cF
aX:
	eU = ke
	eV = kf
	e = kg
i:
	rD = m.G1
	if rD == 0 {
		goto aY
	}
	hr = eU
	hs = eV
	a1 = cE
	aj = aB
	am = aC
aZ:
	rG = m.G1
	if rG == 0 {
		goto a0
	}
	eX = hr
	hv = hs
	bD = aZ
	eY = ax
a1:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(h == 8) != 0 {
		goto a2
	}
	eZ = eX
a3:
	rK = m.G1
	rL = m.G1
	if rL != 0 {
		goto a4
	}
	e0 = base.B2i32(eZ == -1)
a5:
	if e0 != 0 {
		goto a6
	}
	kn = 1
a7:
	if kn != 0 {
		goto a8
	}
	kP = eZ
	hF = e0
	e8 = eY
a9:
	kQ = kP
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = m.G1
	if s7 != 0 {
		goto bb
	}
	e9 = K + 24
bc:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
	fa = e9
be:
	tb = m.G1
	if tb == 0 {
		goto bf
	}
	kS = fa
bg:
	tc = m.G1
	if tc == 0 {
		goto bh
	}
	k2 = kS
	k3 = hF
	hJ = bD
	hK = e8
bi:
	ti = m.G1
	if ti == 0 {
		goto bj
	}
	fc = k2
	fd = k3
bk:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(h == 14) != 0 {
		goto bl
	}
	fe = fc
bm:
	tm = m.G1
	if tm == 0 {
		goto bn
	}
	k4 = hJ
	k5 = hK
bo:
	cI = fe
	k6 = fd
	hM = a1
	hN = k4
	be = ah
	bE = k5
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tn = m.G1
	if tn != 0 {
		goto bq
	}
	ff = K + 24
br:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(h == 15) != 0 {
		goto bs
	}
	dE = ff
bt:
	tr = m.G1
	if tr == 0 {
		goto bu
	}
	aL = dE
	bf = hM
	fg = hN
bv:
	tu = m.G1
	if tu == 0 {
		goto bw
	}
	hO = cI
	fh = fg
bx:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(h == 16) != 0 {
		goto by
	}
	fi = hO
bz:
	ty = m.G1
	if ty == 0 {
		goto bA
	}
	b0 = fi
	hP = fh
bB:
	tA = m.G1
	if bE != 0 {
		goto bC
	}
	lb = 1
bD:
	if lb != 0 {
		goto bE
	}
	cJ = bE
bF:
	t7 = m.G1
	if t7 != 0 {
		goto bG
	}
	fk = base.B2i32(1073741823 < uint32(b0))
bH:
	t8 = m.G1
	if fk|t8 != 0 {
		goto bI
	}
	lu = 1
	dF = b0<<(uint(lu)%32) | lu
bJ:
	uL = m.G1
	if uL != 0 {
		goto bK
	}
	dG = base.B2i32(1073741823 < uint32(aL))
bL:
	uM = m.G1
	if dG|uM != 0 {
		goto bM
	}
	lF = 1
	fp = aL<<(uint(lF)%32) | lF
bN:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(h == 20) != 0 {
		goto bO
	}
	lG = dF
bP:
	lH = lG
	lI = fp
	h3 = dG
	fq = be
	fr = cJ
bQ:
	vs = m.G1
	if vs == 0 {
		goto bR
	}
	fs = lH
	ft = lI
bS:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(h == 21) != 0 {
		goto bT
	}
	dH = fs
bU:
	vw = m.G1
	if vw == 0 {
		goto bV
	}
	lK = h3
bW:
	vx = m.G1
	if vx != 0 {
		goto bX
	}
	lL = 0
bY:
	h4 = dH
	b1 = ft
	b2 = bf
	fu = lK
	b3 = fq
	b4 = ag
	P = fr
	Q = lL
r:
	vy = m.G1
	if vy == 0 {
		goto bZ
	}
	h7 = h4
	cK = aj
b0:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(h == 22) != 0 {
		goto b1
	}
b2:
	wn = m.G1
	if wn == 0 {
		goto b3
	}
	cL = h7
	fD = X
	fE = fu
	N = aa
	cM = ab
	O = ac
b4:
	wr = m.G1
	if wr == 0 {
		goto b5
	}
	fF = fD
	fG = Y
b6:
	ws = m.G1
	if base.B2i32(ws == 0)|base.B2i32(h == 23) != 0 {
		goto b7
	}
	dL = fE
b8:
	wv = m.G1
	if wv != 0 {
		goto b9
	}
	il = base.B2i32(uint32(cL) < uint32(N))
ca:
	ww = m.G1
	if ww == 0 {
		goto cb
	}
	mb = il
	mc = b4
	md = fG
	aD = T
	aE = U
	aF = W
cc:
	an = L
	bg = cL
	ai = mb
	im = b1
	in = b2
	ay = dL
	dM = b3
	at = mc
	ak = cK
	aN = md
	dN = R
	az = cM
	au = S
	aO = V
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(h == 24) != 0 {
		goto ce
	}
	bG = im
cf:
	wA = m.G1
	if wA != 0 {
		goto cg
	}
	fH = base.B2i32(bG <= 0)
ch:
	wB = m.G1
	if wB == 0 {
		goto ci
	}
	fI = fH
cj:
	wD = m.G1
	if base.B2i32(wD == 0)|base.B2i32(h == 25) != 0 {
		goto ck
	}
	ao = fI
cl:
	wG = m.G1
	if wG == 0 {
		goto cm
	}
	fJ = dM
	b5 = dN
cn:
	wH = m.G1
	if b5 != 0 {
		goto co
	}
	me = 1
cp:
	if me != 0 {
		goto cq
	}
	aP = fJ
cr:
	wL = m.G1
	if wL == 0 {
		goto cs
	}
	aG = bg
	io = bG
ct:
	wM = m.G1
	if wM == 0 {
		goto cu
	}
	fK = io
cv:
	wP = m.G1
	if wP|fK != 0 {
		goto cw
	}
	mr = 1
	fN = ao<<(uint(mr)%32) | mr
cx:
	xs = m.G1
	if base.B2i32(xs == 0)|base.B2i32(h == 28) != 0 {
		goto cy
	}
	bH = fN
cz:
	xV = m.G1
	if xV == 0 {
		goto cA
	}
	ix = b5
cB:
	xX = m.G1
	if base.B2i32(xX == 0)|base.B2i32(h == 29) != 0 {
		goto cC
	}
	my = bH
cD:
	aQ = my
	fP = ix
j:
	x0 = m.G1
	if x0 == 0 {
		goto cE
	}
	fS = ao
	fT = fP
	fU = au
cF:
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(h == 30) != 0 {
		goto cG
	}
	iy = aP
cH:
	x6 = m.G1
	if x6 == 0 {
		goto cI
	}
	mA = aG
	iz = aQ
	iA = fS
	iB = iy
	iC = fT
	iD = fU
cJ:
	x7 = m.G1
	if x7 == 0 {
		goto cK
	}
	fV = an
	fW = mA
cL:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(h == 31) != 0 {
		goto cM
	}
cN:
	yc = m.G1
	if yc == 0 {
		goto cO
	}
	dP = fV
	dQ = fW
	dR = iz
	cN = iA
	dS = iB
	dT = iC
	dU = iD
e:
	yd = m.G1
	if yd == 0 {
		goto cP
	}
	mH = dR
	mI = at
	mJ = dU
cQ:
	fX = dP
	cO = dQ
	cP = mH
	mK = cN
	bI = dS
	fY = mI
	cQ = aN
	mL = dT
	dV = mJ
cR:
	ye = m.G1
	if ye == 0 {
		goto cS
	}
	fZ = mK
	dW = mL
	dX = aO
cT:
	yf = m.G1
	if yf == 0 {
		goto cU
	}
	f0 = ay
	iG = az
cV:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(h == 32) != 0 {
		goto cW
	}
	iM = ai
cX:
	y2 = m.G1
	if y2 != 0 {
		goto cY
	}
	m0 = iM + fZ
cZ:
	iN = iM
	cT = m0
	iO = iG
c0:
	y3 = m.G1
	if y3 == 0 {
		goto c1
	}
	f7 = fZ
c2:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(h == 33) != 0 {
		goto c3
	}
	m1 = f7
c4:
	y8 = m.G1
	if y8 == 0 {
		goto c5
	}
	m9 = cP
	na = m1
	nb = cT
	nc = ak
	nd = cQ
c6:
	f8 = fX
	cU = cO
	f9 = iN
	iT = m9
	ga = na
	gb = nb
	gc = bI
	gd = fY
	ge = nc
	gf = nd
	gg = dW
	gh = iO
	gi = dV
	gj = dX
s:
	zc = m.G1
	if zc == 0 {
		goto c7
	}
	nf = iT
c8:
	ap = f8
	ng = cU
	a7 = f9
	nh = nf
	iU = ga
	aU = gb
	bJ = gc
	bK = gd
	bL = ge
	bM = gf
	bN = gg
	bO = gh
	bP = gi
	bQ = aD
	bR = aE
	bS = gj
	bT = aF
c9:
	zd = m.G1
	if zd == 0 {
		goto da
	}
	cV = ng
	gk = nh
db:
	ze = m.G1
	if ze == 0 {
		goto dc
	}
	b7 = gk
	gl = iU
dd:
	zg = m.G1
	if zg == 0 {
		goto de
	}
	gm = cV
	gn = gl
df:
	zh = m.G1
	if gn != 0 {
		goto dg
	}
	nl = 1
dh:
	if nl != 0 {
		goto di
	}
	gp = gm
dj:
	zl = m.G1
	if zl == 0 {
		goto dk
	}
	no = gp
dl:
	np = no
	nq = gn
dm:
	zo = m.G1
	if zo == 0 {
		goto dn
	}
do:
	gq = np
	gr = b7
	b8 = nq
dp:
	zp = m.G1
	if zp == 0 {
		goto dq
	}
	Z = ap
	bh = gq
	d5 = a7
	aq = gr
	d6 = b8
	d7 = aU
	b9 = bJ
	cW = bK
	ca = bL
	i0 = bM
	cb = bN
	bi = bO
	cc = bP
	cd = bQ
	ce = bR
	cf = bS
	cg = bT
dr:
	zr = m.G1
	if zr == 0 {
		goto ds
	}
	gD = d5
	gE = i0
	gF = bi
dt:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(h == 35) != 0 {
		goto du
	}
	d9 = d7
dv:
	zw = m.G1
	if zw != 0 {
		goto dw
	}
	gG = base.B2i32(uint32(bh) < uint32(N))
dx:
	zx = m.G1
	if zx == 0 {
		goto dy
	}
	nY = cW
	nZ = gE
	ar = cd
	aH = cf
	aI = cg
dz:
	al = bh
	gH = gG
	ea = d6
	aR = d9
	eb = b9
	aA = nY
	av = ca
	aS = nZ
	cY = cb
	aT = gF
	i8 = cc
	aV = ce
	a8 = g
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(h == 36) != 0 {
		goto dB
	}
	aw = i8
dC:
	zB = m.G1
	if zB == 0 {
		goto dD
	}
	gI = gH
dE:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(h == 37) != 0 {
		goto dF
	}
	as = ea
dG:
	zG = m.G1
	if zG == 0 {
		goto dH
	}
	gJ = gI
	gK = eb
dI:
	zH = m.G1
	if gJ != 0 {
		goto dJ
	}
	n0 = 1
dK:
	if n0 != 0 {
		goto dL
	}
	bj = gK
dM:
	zL = m.G1
	if zL != 0 {
		goto dN
	}
	i9 = base.B2i32(255 < uint32(as))
dO:
	zM = m.G1
	if zM == 0 {
		goto dP
	}
	gL = i9
	gM = cY
dQ:
	zO = m.G1
	if zO|gL != 0 {
		goto dR
	}
	oe = 1
	gP = as<<(uint(oe)%32) | oe
dS:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(h == 40) != 0 {
		goto dT
	}
	bU = gP
dU:
	AU = m.G1
	if AU == 0 {
		goto dV
	}
	jh = gM
dW:
	AW = m.G1
	if base.B2i32(AW == 0)|base.B2i32(h == 41) != 0 {
		goto dX
	}
	om = bU
dY:
	ec = jh
	aW = om
f:
	AZ = m.G1
	if AZ == 0 {
		goto dZ
	}
	ji = aS
	jj = ec
	jk = aV
d0:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(h == 42) != 0 {
		goto d1
	}
	oo = bj
d2:
	A3 = m.G1
	if A3 != 0 {
		goto d3
	}
	op = aW
	oq = 1
d4:
	gR = aW
	bV = op
	aX = oo
	bk = ji
	gS = jk
	bW = oq
k:
	A4 = m.G1
	if A4 == 0 {
		goto d5
	}
	gT = gR
	cZ = gS
	c0 = a8
d6:
	A5 = m.G1
	if A5 == 0 {
		goto d7
	}
	gU = aR
	jl = aT
d8:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(h == 43) != 0 {
		goto d9
	}
	jr = aA
ea:
	BS = m.G1
	if BS != 0 {
		goto eb
	}
	oF = gT + jr
ec:
	ci = oF
	g1 = jr
	g2 = jl
ed:
	BT = m.G1
	if BT != 0 {
		goto ee
	}
	g3 = base.B2i32(al == ci)
ef:
	BU = m.G1
	if BU == 0 {
		goto eg
	}
	g4 = g3
eh:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(h == 44) != 0 {
		goto ei
	}
	js = g4
ej:
	BZ = m.G1
	if BZ == 0 {
		goto ek
	}
	oK = js
	oL = bk
el:
	jx = oK
	g5 = oL
t:
	B2 = m.G1
	if B2 == 0 {
		goto em
	}
	oQ = al
	oR = jx
	oS = bV
	oT = ci
	oU = av
en:
	oV = oQ
	oW = oR
	cj = oS
	ba = oT
	ck = aX
	bl = g1
	cl = oU
	cm = g5
	cn = bW
	co = g2
	cp = aw
	cq = ar
	cr = cZ
	cs = aH
	ct = aI
	cu = c0
eo:
	B3 = m.G1
	if B3 == 0 {
		goto ep
	}
	c3 = oV
	g7 = oW
eq:
	B4 = m.G1
	if B4 == 0 {
		goto er
	}
	ej = g7
	cv = aq
es:
	B6 = m.G1
	B7 = m.G1
	if B7 != 0 {
		goto et
	}
	if ej != 0 {
		o5 = c3
		goto eu
	}
	oY = 127
	oZ = int32(uint32(c3)>>22) & oY
	g8 = oZ
	o0 = base.B2i32(oZ != oY)
ev:
	if o0 != 0 {
		goto ew
	}
	o1 = 1
ex:
	if o1 != 0 {
		goto ey
	}
	g9 = g8
ez:
	Cb = m.G1
	if Cb == 0 {
		goto eA
	}
	o4 = g9
eB:
	o5 = o4
eu:
	Ce = m.G1
	if Ce == 0 {
		goto eC
	}
eD:
	ha = o5
	c4 = ej
	hb = cv
eE:
	Cf = m.G1
	if Cf == 0 {
		goto eF
	}
	pc = ha
	pd = hb
eG:
	jF = Z
	jG = pc
	pe = c4
	pf = pd
	pg = cj
	ph = ba
	pi = ck
	pj = bl
	pk = cl
	pl = cm
	pm = cn
	pn = co
	po = cp
	pp = cq
	pq = cr
	pr = cs
	ps = ct
	pt = cu
eH:
	Ch = m.G1
	if Ch == 0 {
		goto eI
	}
eJ:
	bb = jF
	bm = jG
	bn = pe
	bo = pf
	bp = pg
	bq = ph
	br = pi
	bs = pj
	bt = pk
	bu = pl
	bv = pm
	bc = pn
	bw = po
	bx = pp
	by = pq
	bz = pr
	bA = ps
	bB = pt
b:
	Ci = m.G1
	if Ci == 0 {
		goto eK
	}
eL:
	bC = bb
	em = bm
	en = bn
	eo = bo
	ep = bp
	eq = bq
	er = br
	es = bs
	cw = bt
	c5 = bu
	et = bv
	eu = N
	ev = bc
	ew = bw
	ex = bx
	ey = by
	ez = bz
	eA = bA
	eB = bB
u:
	Cj = m.G1
	if Cj == 0 {
		goto eM
	}
eN:
	Cl = m.G1
	if base.B2i32(Cl == 0)|base.B2i32(h == 46) != 0 {
		goto eO
	}
eP:
	CV = m.G1
	if CV != 0 {
		goto eQ
	}
	pE = bC
eR:
	c6 = bC
	c7 = em
	cx = pE
	c8 = en
	c9 = eo
	da = ep
	db = eq
	dc = er
	dd = es
	de = cw
	df = c5
	dg = P
	dh = et
	di = d
	dj = eu
	dk = e
	dl = ev
	dm = O
	dn = Q
	do = ew
	dp = ex
	dq = ey
	dr = ez
	ds = f
	dt = eA
	du = eB
d:
	CW = m.G1
	if CW == 0 {
		goto eS
	}
	pF = c6
	pG = c7
	pH = cx
	pI = c8
	pJ = c9
	pK = da
	pL = db
	pM = dc
	dv = dd
	pN = de
	pO = df
	pP = dg
	pQ = dh
	jK = di
	pR = dj
	pS = dk
	pT = dl
	pU = dm
	pV = dn
	pW = do
	pX = dp
	pY = dq
	pZ = dr
	p0 = ds
	p1 = dt
	p2 = du
eT:
	CX = m.G1
	if CX == 0 {
		goto eU
	}
	jN = pF
eV:
	C0 = m.G1
	if base.B2i32(C0 == 0)|base.B2i32(h == 47) != 0 {
		goto eW
	}
eX:
	C2 = m.G1
	if C2 == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 108
	qi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(ad)))
	qk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	qn = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	qo = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	qp = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	qq = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	qr = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	qs = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	qt = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	qu = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	qv = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	qw = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	qx = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	qy = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	qz = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	qA = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	qB = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	qC = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	qD = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	qF = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	qG = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	qH = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	qI = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	qJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	L = qj
	eF = qJ
	eG = qk
	X = ql
	jQ = qm
	cy = qn
	dw = qo
	jR = qp
	hd = qt
	cz = qq
	aB = qr
	Y = qs
	ax = qw
	R = qu
	aY = qv
	aa = qx
	aJ = qy
	ab = qz
	ac = qA
	aC = qB
	S = qC
	T = qD
	U = qE
	V = qF
	cA = qG
	W = qH
	g = qI
	goto W
a:
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = J
	C5 = m.G2
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = C7 + 4
	C8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(ae)+104)) = I
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 108
	m.StepsLeft = b
	return 0
X:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	h = qQ
	goto Y
Z:
	jS = m.G0
	eH = jS - 1104
	m.G0 = eH
	*(*int32)(unsafe.Add(a, uint32(eH)+1096)) = eG
	*(*int32)(unsafe.Add(a, uint32(eH)+1100)) = eF
	eI = jS
	K = eH
	goto aa
ab:
	m.StepsLeft = b - 1
	qT = Fn5285(m, L)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		i = L
		j = eF
		k = eG
		l = X
		n = eI
		o = cy
		p = dw
		q = hd
		r = cz
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = cA
		H = W
		I = g
		J = 0
		goto a
	}
	ah = qT
	goto ac
ad:
	jU = *(*int32)(unsafe.Add(a, uint32(K)+1100))
	bX = jU
	eJ = base.B2i32(jU == 0)
	goto ae
af:
	if eJ != 0 {
		he = eJ
		goto v
	}
	jV = bX & 3
	if jV != 0 {
		he = jV
		goto v
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bX)))
	jX = base.B2i32(jW&31 == 5)
	if jW&31 == 5 {
		cB = bX
		jZ = jX
		goto al
	}
	he = jX
v:
	hf = he
	goto ag
ah:
	m.StepsLeft = b - 1
	qY = Fn4071(m, bX, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	jY = 1
	qZ = m.G1
	if qZ == jY {
		i = L
		j = bX
		k = hf
		l = X
		n = eI
		o = cy
		p = dw
		q = ah
		r = cz
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = cA
		H = W
		I = g
		J = jY
		goto a
	}
	hg = qY
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(K)+1100)) = hg
	goto ak
am:
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+1096))
	eK = base.B2i32(j0 == 0)
	bY = j0
	goto an
ao:
	if eK != 0 {
		hh = eK
		goto w
	}
	j1 = bY & 3
	if j1 != 0 {
		hh = j1
		goto w
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	j3 = base.B2i32(j2&31 == 5)
	if j2&31 == 5 {
		j4 = j3
		aK = bY
		goto au
	}
	hh = j3
w:
	hi = hh
	goto ap
aq:
	m.StepsLeft = b - 1
	q4 = Fn4071(m, bY, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		i = L
		j = cB
		k = hi
		l = X
		n = bY
		o = cy
		p = dw
		q = ah
		r = cz
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = cA
		H = W
		I = g
		J = 2
		goto a
	}
	hj = q4
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(K)+1096)) = hj
	goto at
av:
	q8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	eL = 2
	eM = base.B2i32(q8 == 0)
	goto aw
ax:
	if eM != 0 {
		c6 = L
		c7 = cB
		cx = eL
		c8 = X
		c9 = aK
		da = cy
		db = eM
		dc = ah
		dd = cz
		de = aB
		df = Y
		dg = ax
		dh = R
		di = aY
		dj = aa
		dk = aJ
		dl = ab
		dm = ac
		dn = aC
		do = S
		dp = T
		dq = U
		dr = V
		ds = cA
		dt = W
		du = g
		goto d
	}
	eN = L + 12
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	j5 = base.B2i32(eO&8192 == 0)
	if eO&8192 == 0 {
		goto eZ
	}
	ra = *(*int32)(unsafe.Add(a, uint32(eN)))
	hk = ra
e0:
	j6 = base.B2i32(hk == 0)
	if hk == 0 {
		c6 = L
		c7 = cB
		cx = eL
		c8 = X
		c9 = aK
		da = j6
		db = eO
		dc = ah
		dd = j5
		de = aB
		df = Y
		dg = ax
		dh = R
		di = aY
		dj = aa
		dk = aJ
		dl = ab
		dm = ac
		dn = aC
		do = S
		dp = T
		dq = U
		dr = V
		ds = eN
		dt = W
		du = g
		goto d
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	dx = rb
	cC = j6
	aZ = eO
	ag = j5
	f = eN
	goto ay
eZ:
	hk = eN
	goto e0
az:
	if dx != 0 {
		a0 = cB
		hm = dx
		goto aD
	}
	dy = K + 1100
	goto aA
aB:
	j7 = 1
	m.StepsLeft = b - 1
	re = Fn5455(m, j7, dy, L)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == j7 {
		i = L
		j = dy
		k = dx
		l = X
		n = aK
		o = cC
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 3
		goto a
	}
	hl = re
	goto aC
aE:
	m.StepsLeft = b - 1
	ri = Fn1976(m, L, a0)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		i = L
		j = a0
		k = hm
		l = X
		n = aK
		o = cC
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 4
		goto a
	}
	d = ri
	goto aF
aG:
	cD = hm
	goto aH
aI:
	m.StepsLeft = b - 1
	rm = Fn1976(m, L, aK)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		i = L
		j = a0
		k = cD
		l = X
		n = aK
		o = cC
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = d
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 5
		goto a
	}
	hn = rm
	goto aJ
aK:
	eP = hn
	goto aL
aM:
	j8 = ro
	goto aN
aO:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(h == 6) != 0 {
		goto e1
	}
	j9 = cD
e2:
	c = j9
	goto aP
e1:
	m.StepsLeft = b - 1
	rr = Fn1976(m, a0, aK)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		i = L
		j = a0
		k = cD
		l = X
		n = aK
		o = eP
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = d
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 6
		goto a
	}
	j9 = rr
	goto e2
aQ:
	ka = a0 + 12
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if ru&32 != 0 {
		goto e3
	}
	eQ = ka
e4:
	kb = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = eQ
	kc = kb + eQ
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = kc
	eR = base.B2i32(kb < 2)
	bZ = eQ
	cE = kc
	cF = 1
	goto aR
e3:
	rv = *(*int32)(unsafe.Add(a, uint32(ka)))
	eQ = rv
	goto e4
aS:
	if eR != 0 {
		eU = eR
		eV = bZ
		e = cF
		goto i
	}
	eS = K + 20
	goto aT
aU:
	m.StepsLeft = b - 1
	ry = Fn1983(m, bZ, cE, eS, c)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		i = L
		j = eS
		k = c
		l = X
		n = bZ
		o = cE
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = d
		x = aa
		y = cF
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 7
		goto a
	}
	eT = ry
	goto aV
aW:
	rB = base.B2i32(eT != 94)
	if eT != 94 {
		eU = rB
		eV = bZ
		e = cF
		goto i
	}
	rC = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dz = bZ + rC
	kd = base.B2i32(uint32(cE) <= uint32(dz))
	if uint32(cE) <= uint32(dz) {
		eU = dz
		eV = kd
		e = cF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = dz
	ke = dz
	kf = kd
	kg = 0
	goto aX
aY:
	ho = *(*int32)(unsafe.Add(a, uint32(K)+1096))
	kh = ho + 12
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+1)))
	ki = 0
	kj = base.B2i32(rE&32 == ki)
	if kj == ki {
		goto e5
	}
	hp = kh
e6:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = hq
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = hq
	p9 = 0
	*(*int64)(unsafe.Add(a, uint32(K)+28)) = p9
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = p9
	kk = *(*int32)(unsafe.Add(a, uint32(ho+8)))
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = hp
	kl = hp + kk
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = kl
	hr = kl
	hs = kk
	a1 = kj
	aj = aZ & 3145728
	am = hq
	goto aZ
e5:
	rF = *(*int32)(unsafe.Add(a, uint32(kh)))
	hp = rF
	goto e6
a0:
	if e != 0 {
		k2 = hr
		k3 = hs
		hJ = aZ
		hK = ax
		goto bi
	}
	ht = -1024
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = ht + (K - -64)
	hc = 4294967297
	*(*int64)(unsafe.Add(a, uint32(eW+1048))) = hc
	*(*int64)(unsafe.Add(a, uint32(eW+1040))) = hc
	km = eW + 1032
	*(*int64)(unsafe.Add(a, uint32(km))) = hc
	*(*int64)(unsafe.Add(a, uint32(eW+1024))) = hc
	hu = ht + 32
	if hu != 0 {
		ht = hu
		goto e7
	}
	eX = K + 44
	hv = hu
	bD = km
	eY = 0
	goto a1
a2:
	m.StepsLeft = b - 1
	rI = Fn5523(m, eX, c)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		i = L
		j = eX
		k = c
		l = X
		n = hv
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = eY
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 8
		goto a
	}
	eZ = rI
	goto a3
a4:
	e0 = hv
	goto a5
a6:
	kn = rK
	goto a7
a8:
	bd = eZ
	ko = e0
	cG = eY
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = m.G1
	if rM != 0 {
		goto e9
	}
	e1 = base.B2i32(255 < uint32(bd))
fa:
	rN = m.G1
	if e1|rN == 0 {
		goto fb
	}
	rO = m.G1
	if cG != 0 {
		goto fc
	}
	kr = 1
fd:
	if kr != 0 {
		goto fe
	}
	dA = cG
ff:
	sl = m.G1
	if sl != 0 {
		goto fg
	}
	dB = base.B2i32(1073741823 < uint32(bd))
fh:
	sm = m.G1
	if dB|sm != 0 {
		goto fi
	}
	kK = 1
	e5 = bd<<(uint(kK)%32) | kK
fj:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(h == 11) != 0 {
		goto fk
	}
	kL = e5
fl:
	kM = kL
	hE = dB
	e6 = dA
fm:
	s2 = m.G1
	if s2 != 0 {
		goto fn
	}
	e7 = K + 44
fo:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(h == 12) != 0 {
		goto fp
	}
	dC = e7
fq:
	s6 = m.G1
	if s6 == 0 {
		goto fr
	}
	kO = hE
fs:
	kP = dC
	hF = kO
	e8 = e6
	goto a9
e9:
	e1 = ko
	goto fa
fb:
	kp = K - -64
	kq = kp + bd<<2
	*(*int32)(unsafe.Add(a, uint32(kq))) = -1
	kM = kq
	hE = kp
	e6 = cG
	goto fm
fc:
	kr = rO
	goto fd
fe:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(h == 9) != 0 {
		goto ft
	}
	kz = cG
fu:
	dA = kz
	goto ff
ft:
	hw = 0
	rQ = m.G1
	if rQ == 2 {
		goto fv
	}
	kt = hw
	ku = hw
fw:
	rX = m.G1
	if rX == 2 {
		goto fx
	}
	kv = hw
fy:
	r4 = m.G1
	if r4 == 0 {
		goto fz
	}
	e2 = kt
	hx = ku
fA:
	r7 = m.G1
	kw = 0
	if base.B2i32(r7 == kw)|base.B2i32(kv == kw) != 0 {
		goto fB
	}
	hy = e2
fC:
	sa = m.G1
	if sa == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	sk = m.G1
	if sk == 1 {
		i = L
		j = bd
		k = c
		l = X
		n = e1
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = cG
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 9
		goto a
	}
	kz = ky
	goto fu
fv:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 8
	rU = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(rU)))
	rV = *(*int32)(unsafe.Add(a, uint32(ks)))
	rW = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	kt = rV
	ku = rW
	goto fw
fE:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = 0
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = e2
	*(*int32)(unsafe.Add(a, uint32(kx)+4)) = hx
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 8
	ky = 0
	goto x
fx:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 4
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	kv = r3
	goto fy
fz:
	r5 = *(*int32)(unsafe.Add(a, _consts[0]))
	r6 = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = r6
	hx = r5
	goto fA
fB:
	m.StepsLeft = b - 1
	r8 = Fn2662(m, e2, hx, 8, 48)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		goto fE
	}
	hy = r8
	goto fC
fD:
	*(*int32)(unsafe.Add(a, uint32(hy+8))) = 2
	ky = hy
	goto x
fg:
	dB = e1
	goto fh
fi:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(h == 10) != 0 {
		goto fF
	}
	kJ = bd
fG:
	e5 = kJ
	goto fj
fF:
	hz = 0
	so = m.G1
	if so == 2 {
		goto fH
	}
	e3 = bd
	kA = hz
	kB = hz
fI:
	sw = m.G1
	if sw == 2 {
		goto fJ
	}
	hB = hz
fK:
	sD = m.G1
	if sD == 0 {
		goto fL
	}
	e4 = kA
	hC = kB
fM:
	sG = m.G1
	kC = 0
	if base.B2i32(sG == kC)|base.B2i32(hB == kC) != 0 {
		goto fN
	}
	a2 = e4
fO:
	sJ = m.G1
	if sJ == 0 {
		goto fP
	}
fQ:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(hB == 1) != 0 {
		goto fR
	}
fS:
	sN = m.G1
	if sN == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sY = m.G1
	if sY == 1 {
		i = L
		j = bd
		k = c
		l = X
		n = dB
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = dA
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 10
		goto a
	}
	kJ = kI
	goto fG
fH:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 12
	ss = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(hA)))
	su = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	e3 = st
	kA = sv
	kB = su
	goto fI
z:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = kH
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = e3
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(hD)+8)) = hC
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 12
	kI = 0
	goto y
fJ:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	hB = sC
	goto fK
fL:
	sE = *(*int32)(unsafe.Add(a, _consts[98]))
	sF = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = sF
	hC = sE
	goto fM
fN:
	m.StepsLeft = b - 1
	sH = Fn2662(m, e4, hC, 10, 20)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		kG = e4
		kH = 0
		goto z
	}
	a2 = sH
	goto fO
fP:
	sK = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = sK&-253953 | 57344
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn6011(m, a2)
	a = m.M
	b = m.StepsLeft
	kD = 1
	sM = m.G1
	if sM == kD {
		kG = a2
		kH = kD
		goto z
	}
	goto fS
fT:
	kE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if kE&16384 != 0 {
		goto fU
	}
	sO = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = e3
	kF = 1
fV:
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = kF
	kI = a2
	goto y
fU:
	*(*int32)(unsafe.Add(a, uint32(a2))) = kE&-229377 | 32768
	kF = e3
	goto fV
fk:
	m.StepsLeft = b - 1
	s0 = Fn2883(m, dA, e5, 6)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		i = L
		j = e5
		k = c
		l = X
		n = dB
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = dA
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 11
		goto a
	}
	kL = s0
	goto fl
fn:
	e7 = kM
	goto fo
fp:
	m.StepsLeft = b - 1
	s4 = Fn5523(m, e7, c)
	a = m.M
	b = m.StepsLeft
	s5 = m.G1
	if s5 == 1 {
		i = L
		j = e7
		k = c
		l = X
		n = hE
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = e6
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 12
		goto a
	}
	dC = s4
	goto fq
fr:
	kN = base.B2i32(dC != -1)
	if dC != -1 {
		bd = dC
		ko = kN
		cG = e6
		goto e8
	}
	kO = kN
	goto fs
bb:
	e9 = kQ
	goto bc
bd:
	m.StepsLeft = b - 1
	s9 = Fn5523(m, e9, c)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		i = L
		j = e9
		k = c
		l = X
		n = hF
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = e8
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 13
		goto a
	}
	fa = s9
	goto be
bf:
	kR = base.B2i32(fa != -1)
	if fa != -1 {
		kQ = kR
		goto ba
	}
	kS = kR
	goto bg
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(K)+28))
	hG = 0
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = -1
	dD = hG + (K - -64)
	td = *(*int32)(unsafe.Add(a, uint32(dD)))
	if td == kT {
		goto fX
	}
	kU = cH
fY:
	*(*int32)(unsafe.Add(a, uint32(dD))) = kU
	kV = -1
	kW = dD + 4
	te = *(*int32)(unsafe.Add(a, uint32(kW)))
	if te == kV {
		goto fZ
	}
	kX = cH
f0:
	*(*int32)(unsafe.Add(a, uint32(kW))) = kX
	kY = -1
	kZ = dD + 8
	tf = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if tf == kY {
		goto f1
	}
	hH = cH
f2:
	*(*int32)(unsafe.Add(a, uint32(kZ))) = hH
	k0 = -1
	k1 = dD + 12
	tg = *(*int32)(unsafe.Add(a, uint32(k1)))
	if tg == k0 {
		goto f3
	}
	hI = cH
f4:
	*(*int32)(unsafe.Add(a, uint32(k1))) = hI
	fb = hG + 16
	th = base.B2i32(fb != 1024)
	if fb != 1024 {
		hG = fb
		goto fW
	}
	h4 = th
	b1 = cH
	b2 = fb
	fu = hI
	b3 = ah
	b4 = hH
	P = e8
	Q = cH
	goto r
fX:
	kU = kT
	goto fY
fZ:
	kX = kV
	goto f0
f1:
	hH = kY
	goto f2
f3:
	hI = k0
	goto f4
bj:
	base.MemoryFill(m, K - -64, int32(255), int32(1024))
	fc = K + 44
	fd = -1
	goto bk
bl:
	m.StepsLeft = b - 1
	tk = Fn5523(m, fc, c)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		i = L
		j = fc
		k = c
		l = X
		n = fd
		o = a1
		p = hJ
		q = ah
		r = ag
		s = aj
		t = Y
		u = hK
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 14
		goto a
	}
	fe = tk
	goto bm
bn:
	hL = base.B2i32(fe != -1)
	if hL != 0 {
		k4 = hL
		k5 = 0
		goto bo
	}
	h4 = fe
	b1 = fd
	b2 = a1
	fu = hL
	b3 = ah
	b4 = ag
	P = 0
	Q = am
	goto r
bq:
	ff = k6
	goto br
bs:
	m.StepsLeft = b - 1
	tp = Fn5523(m, ff, c)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		i = L
		j = cI
		k = c
		l = X
		n = ff
		o = hM
		p = hN
		q = be
		r = ag
		s = aj
		t = Y
		u = bE
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 15
		goto a
	}
	dE = tp
	goto bt
bu:
	ts = *(*int32)(unsafe.Add(a, uint32(K)+28))
	tt = base.B2i32(dE == -1)
	if dE == -1 {
		goto f5
	}
	k7 = dE
f6:
	aL = k7
	bf = tt
	fg = base.B2i32(255 < uint32(cI))
	goto bv
f5:
	k7 = ts
	goto f6
bw:
	if fg != 0 {
		b0 = cI
		hP = fg
		goto bB
	}
	k8 = K - -64
	k9 = k8 + cI<<2
	*(*int32)(unsafe.Add(a, uint32(k9))) = aL
	hO = k9
	fh = k8
	goto bx
by:
	m.StepsLeft = b - 1
	tw = Fn1985(m, aL, c)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		i = L
		j = hO
		k = c
		l = X
		n = aL
		o = bf
		p = fh
		q = be
		r = ag
		s = aj
		t = Y
		u = bE
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 16
		goto a
	}
	fi = tw
	goto bz
bA:
	tz = base.B2i32(fi == 1)
	if fi == 1 {
		goto f7
	}
	la = 0
f8:
	lH = tz
	lI = aL
	h3 = fh
	fq = la
	fr = bE
	goto bQ
f7:
	la = be
	goto f8
bC:
	lb = tA
	goto bD
bE:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(h == 17) != 0 {
		goto f9
	}
	lj = bE
ga:
	cJ = lj
	goto bF
f9:
	hQ = 0
	tC = m.G1
	if tC == 2 {
		goto gb
	}
	ld = hQ
	le = hQ
gc:
	tJ = m.G1
	if tJ == 2 {
		goto gd
	}
	lf = hQ
ge:
	tQ = m.G1
	if tQ == 0 {
		goto gf
	}
	fj = ld
	hR = le
gg:
	tT = m.G1
	lg = 0
	if base.B2i32(tT == lg)|base.B2i32(lf == lg) != 0 {
		goto gh
	}
	hS = fj
gi:
	tW = m.G1
	if tW == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	t6 = m.G1
	if t6 == 1 {
		i = L
		j = b0
		k = c
		l = X
		n = aL
		o = bf
		p = hP
		q = be
		r = ag
		s = aj
		t = Y
		u = bE
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 17
		goto a
	}
	lj = li
	goto ga
gb:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 8
	tG = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(tG)))
	tH = *(*int32)(unsafe.Add(a, uint32(lc)))
	tI = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	ld = tH
	le = tI
	goto gc
gk:
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = 0
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 + 4
	t2 = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = fj
	*(*int32)(unsafe.Add(a, uint32(lh)+4)) = hR
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 8
	li = 0
	goto A
gd:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	lf = tP
	goto ge
gf:
	tR = *(*int32)(unsafe.Add(a, _consts[0]))
	tS = *(*int32)(unsafe.Add(a, _consts[1]))
	fj = tS
	hR = tR
	goto gg
gh:
	m.StepsLeft = b - 1
	tU = Fn2662(m, fj, hR, 8, 48)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		goto gk
	}
	hS = tU
	goto gi
gj:
	*(*int32)(unsafe.Add(a, uint32(hS+8))) = 2
	li = hS
	goto A
bG:
	fk = hP
	goto bH
bI:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(h == 18) != 0 {
		goto gl
	}
	lt = b0
gm:
	dF = lt
	goto bJ
gl:
	hT = 0
	ua = m.G1
	if ua == 2 {
		goto gn
	}
	fl = b0
	lk = hT
	ll = hT
gp:
	ui = m.G1
	if ui == 2 {
		goto gq
	}
	hV = hT
gr:
	up = m.G1
	if up == 0 {
		goto gs
	}
	fm = lk
	hW = ll
gt:
	us = m.G1
	lm = 0
	if base.B2i32(us == lm)|base.B2i32(hV == lm) != 0 {
		goto gu
	}
	a3 = fm
gv:
	uv = m.G1
	if uv == 0 {
		goto gw
	}
gx:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(hV == 1) != 0 {
		goto gy
	}
gz:
	uz = m.G1
	if uz == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	uK = m.G1
	if uK == 1 {
		i = L
		j = b0
		k = c
		l = X
		n = aL
		o = bf
		p = fk
		q = be
		r = ag
		s = aj
		t = Y
		u = cJ
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 18
		goto a
	}
	lt = ls
	goto gm
gn:
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud - 12
	ue = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(ue)))
	uf = *(*int32)(unsafe.Add(a, uint32(hU)))
	ug = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	uh = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	fl = uf
	lk = uh
	ll = ug
	goto gp
C:
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = lr
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF + 4
	uG = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = fl
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = lq
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = hW
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 12
	ls = 0
	goto B
gq:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 4
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	hV = uo
	goto gr
gs:
	uq = *(*int32)(unsafe.Add(a, _consts[98]))
	ur = *(*int32)(unsafe.Add(a, _consts[1]))
	fm = ur
	hW = uq
	goto gt
gu:
	m.StepsLeft = b - 1
	ut = Fn2662(m, fm, hW, 10, 20)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		lq = fm
		lr = 0
		goto C
	}
	a3 = ut
	goto gv
gw:
	uw = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = uw&-253953 | 57344
	goto gx
gy:
	m.StepsLeft = b - 1
	Fn6011(m, a3)
	a = m.M
	b = m.StepsLeft
	ln = 1
	uy = m.G1
	if uy == ln {
		lq = a3
		lr = ln
		goto C
	}
	goto gz
gA:
	lo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if lo&16384 != 0 {
		goto gB
	}
	uA = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = fl
	lp = 1
gC:
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = lp
	ls = a3
	goto B
gB:
	*(*int32)(unsafe.Add(a, uint32(a3))) = lo&-229377 | 32768
	lp = fl
	goto gC
bK:
	dG = fk
	goto bL
bM:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(h == 19) != 0 {
		goto gD
	}
	lE = aL
gE:
	fp = lE
	goto bN
gD:
	hY = 0
	uO = m.G1
	if uO == 2 {
		goto gF
	}
	fn = aL
	lv = hY
	lw = hY
gG:
	uW = m.G1
	if uW == 2 {
		goto gH
	}
	h0 = hY
gI:
	u3 = m.G1
	if u3 == 0 {
		goto gJ
	}
	fo = lv
	h1 = lw
gK:
	u6 = m.G1
	lx = 0
	if base.B2i32(u6 == lx)|base.B2i32(h0 == lx) != 0 {
		goto gL
	}
	a4 = fo
gM:
	u9 = m.G1
	if u9 == 0 {
		goto gN
	}
gO:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(h0 == 1) != 0 {
		goto gP
	}
gQ:
	vd = m.G1
	if vd == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	vo = m.G1
	if vo == 1 {
		i = L
		j = dF
		k = c
		l = X
		n = aL
		o = bf
		p = dG
		q = be
		r = ag
		s = aj
		t = Y
		u = cJ
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 19
		goto a
	}
	lE = lD
	goto gE
gF:
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR - 12
	uS = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(uS)))
	uT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	uU = *(*int32)(unsafe.Add(a, uint32(hZ)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	fn = uT
	lv = uV
	lw = uU
	goto gG
E:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = lC
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = fn
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = lB
	*(*int32)(unsafe.Add(a, uint32(h2)+8)) = h1
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 12
	lD = 0
	goto D
gH:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 4
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	h0 = u2
	goto gI
gJ:
	u4 = *(*int32)(unsafe.Add(a, _consts[98]))
	u5 = *(*int32)(unsafe.Add(a, _consts[1]))
	fo = u5
	h1 = u4
	goto gK
gL:
	m.StepsLeft = b - 1
	u7 = Fn2662(m, fo, h1, 10, 20)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == 1 {
		lB = fo
		lC = 0
		goto E
	}
	a4 = u7
	goto gM
gN:
	va = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = va&-253953 | 57344
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn6011(m, a4)
	a = m.M
	b = m.StepsLeft
	ly = 1
	vc = m.G1
	if vc == ly {
		lB = a4
		lC = ly
		goto E
	}
	goto gQ
gR:
	lz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if lz&16384 != 0 {
		goto gS
	}
	ve = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = fn
	lA = 1
gT:
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = lA
	lD = a4
	goto D
gS:
	*(*int32)(unsafe.Add(a, uint32(a4))) = lz&-229377 | 32768
	lA = fn
	goto gT
bO:
	m.StepsLeft = b - 1
	vq = Fn2883(m, cJ, dF, fp)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		i = L
		j = dF
		k = c
		l = X
		n = fp
		o = bf
		p = dG
		q = be
		r = ag
		s = aj
		t = Y
		u = cJ
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 20
		goto a
	}
	lG = vq
	goto bP
bR:
	fs = K + 44
	ft = -1
	goto bS
bT:
	m.StepsLeft = b - 1
	vu = Fn5523(m, fs, c)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		i = L
		j = fs
		k = c
		l = X
		n = ft
		o = bf
		p = h3
		q = fq
		r = ag
		s = aj
		t = Y
		u = fr
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 21
		goto a
	}
	dH = vu
	goto bU
bV:
	lJ = base.B2i32(dH != -1)
	if dH != -1 {
		cI = dH
		k6 = ft
		hM = bf
		hN = lJ
		be = fq
		bE = fr
		goto bp
	}
	lK = lJ
	goto bW
bX:
	lL = am
	goto bY
bZ:
	vz = base.B2i32(aj != 2097152)
	if aj != 2097152 {
		h5 = vz
		h6 = aj
		goto F
	}
	lM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	vA = base.B2i32(lM != 1)
	if lM != 1 {
		h5 = vA
		h6 = 2097152
		goto F
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	lN = vB & 1
	if lN != 0 {
		goto gU
	}
	lO = 1048576
gV:
	h5 = lN
	h6 = lO
F:
	h7 = h5
	cK = h6
	goto b0
gU:
	lO = 2097152
	goto gV
b1:
	dI = 0
	vD = m.G1
	if vD == 2 {
		goto gW
	}
	aM = L
	lP = dI
	lQ = dI
	h8 = dI
	h9 = dI
gX:
	vN = m.G1
	if vN == 2 {
		goto gY
	}
	fv = dI
gZ:
	vU = m.G1
	if vU == 0 {
		goto g0
	}
	fw = lP
	fx = lQ
g1:
	vV = m.G1
	if fx != 0 {
		goto g2
	}
	lS = 1
g3:
	if lS == 0 {
		bF = fw
		goto c
	}
	vW = m.G1
	lT = 0
	if base.B2i32(vW == lT)|base.B2i32(fv == lT) != 0 {
		goto g4
	}
g5:
	vY = m.G1
	if vY == 0 {
		goto g6
	}
	fy = fw
	ia = fx
	fz = h8
	fA = h9
g7:
	v0 = m.G1
	if v0 == 0 {
		goto g8
	}
	fB = fy
	fC = ia
g9:
	v1 = m.G1
	if fC != 0 {
		goto ha
	}
	lW = 1
hb:
	if lW != 0 {
		goto hc
	}
	ib = fB
hd:
	v5 = m.G1
	if v5 == 0 {
		goto he
	}
	l4 = ib
	l5 = fC
hf:
	ic = l4
	id = l5
hg:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(fv == 2) != 0 {
		goto hh
	}
hi:
	wa = m.G1
	if wa == 0 {
		goto hj
	}
	l6 = ic
hk:
	bF = l6
c:
	wc = m.G1
	l7 = 3145728
	if base.B2i32(wc == 0)&base.B2i32(bF&l7 == l7) != 0 {
		goto hl
	}
G:
	wm = m.G1
	if wm == 1 {
		i = L
		j = h7
		k = c
		l = X
		n = b1
		o = b2
		p = fu
		q = b3
		r = b4
		s = cK
		t = Y
		u = P
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = Q
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 22
		goto a
	}
	goto b2
gW:
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG - 20
	vH = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(vH)))
	vI = *(*int32)(unsafe.Add(a, uint32(dJ)))
	vJ = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	vK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	vL = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	vM = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aM = vI
	lP = vM
	lQ = vJ
	h8 = vL
	h9 = vK
	goto gX
l:
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = ij
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 4
	wi = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aM
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = ii
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = ih
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 20
	goto G
gY:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	fv = vT
	goto gZ
g0:
	lR = *(*int32)(unsafe.Add(a, uint32(aM)))
	fw = lR
	fx = base.B2i32(lR&1074321408 == 0)
	goto g1
g2:
	lS = vV
	goto g3
g4:
	m.StepsLeft = b - 1
	Fn5221(m, aM)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		ie = fw
		ig = fx
		ih = h8
		ii = h9
		ij = 0
		goto l
	}
	goto g5
g6:
	a5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if a5&8192 == 0 {
		bF = a5
		goto c
	}
	if a5&1073745920 == 0 {
		bF = a5
		goto c
	}
	if aM == 0 {
		bF = a5
		goto c
	}
	if aM&3 != 0 {
		bF = a5
		goto c
	}
	if a5&31 == 27 {
		bF = a5
		goto c
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	fy = a5
	ia = 1
	fz = base.B2i32(uint32(a5&532676608) < 12582912)
	fA = vZ
	goto g7
g8:
	if fz != 0 {
		ic = fy
		id = ia
		goto hg
	}
	lU = 127
	lV = int32(uint32(fy)>>22) & lU
	fB = lV
	fC = base.B2i32(lV != lU)
	goto g9
ha:
	lW = v1
	goto hb
hc:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(fv == 1) != 0 {
		goto hm
	}
	lY = fB
hn:
	ib = lY
	goto hd
hm:
	m.StepsLeft = b - 1
	v3 = Fn1944(m, aM)
	a = m.M
	b = m.StepsLeft
	lX = 1
	v4 = m.G1
	if v4 == lX {
		ie = fB
		ig = fC
		ih = fz
		ii = fA
		ij = lX
		goto l
	}
	lY = v3
	goto hn
he:
	m.StepsLeft = b - 1
	v6 = Fn1951(m, ib)
	a = m.M
	b = m.StepsLeft
	lZ = v6 + 12
	v7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l4 = lZ
	l5 = v7
	goto hf
hh:
	m.StepsLeft = b - 1
	Fn5213(m, aM, fA, 0, id)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		ie = ic
		ig = id
		ih = fz
		ii = fA
		ij = 2
		goto l
	}
	goto hi
hj:
	wb = *(*int32)(unsafe.Add(a, uint32(aM)))
	l6 = wb
	goto hk
hl:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF & -3145729
	goto G
b3:
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if wo&32 != 0 {
		goto ho
	}
	ik = f
hp:
	l8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	l9 = c + 12
	wq = *(*int32)(unsafe.Add(a, uint32(l9)))
	cL = ik
	fD = base.B2i32(X == 0)
	fE = l9
	N = l8 + ik
	cM = l8
	O = wq
	goto b4
ho:
	wp = *(*int32)(unsafe.Add(a, uint32(f)))
	ik = wp
	goto hp
b5:
	if fD != 0 {
		Z = L
		bh = cL
		d5 = fD
		aq = b1
		d6 = b2
		d7 = fE
		b9 = b3
		cW = b4
		ca = cK
		i0 = Y
		cb = R
		bi = cM
		cc = S
		cd = T
		ce = U
		cf = V
		cg = W
		goto dr
	}
	fF = cM + O
	fG = 0
	goto b6
b7:
	ma = 1
	m.StepsLeft = b - 1
	wt = Fn2766(m, fF, ma)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == ma {
		i = L
		j = cL
		k = c
		l = fF
		n = b1
		o = b2
		p = fE
		q = b3
		r = b4
		s = cK
		t = fG
		u = P
		v = R
		w = d
		x = N
		y = e
		z = cM
		A = O
		B = Q
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 23
		goto a
	}
	dL = wt
	goto b8
b9:
	il = fF
	goto ca
cb:
	if il != 0 {
		mb = dL
		mc = -1
		md = 0
		aD = c + 28
		aE = d + 20
		aF = base.B2i32(c == d)
		goto cc
	}
	ap = L
	ng = cL
	a7 = dL
	nh = b1
	iU = b2
	aU = dL
	bJ = b3
	bK = b4
	bL = cK
	bM = fG
	bN = R
	bO = cM
	bP = S
	bQ = T
	bR = U
	bS = V
	bT = W
	goto c9
ce:
	m.StepsLeft = b - 1
	wy = Fn1982(m, bg, N, d)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		i = an
		j = bg
		k = c
		l = ai
		n = im
		o = in
		p = ay
		q = dM
		r = at
		s = ak
		t = aN
		u = P
		v = dN
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 24
		goto a
	}
	bG = wy
	goto cf
cg:
	fH = in
	goto ch
ci:
	if fH != 0 {
		mA = bg
		iz = bG
		iA = fH
		iB = dM
		iC = dN
		iD = au
		goto cJ
	}
	wC = *(*int32)(unsafe.Add(a, uint32(aE)))
	fI = wC
	goto cj
ck:
	m.StepsLeft = b - 1
	wE = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, bg, N, d)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		i = an
		j = bg
		k = c
		l = ai
		n = bG
		o = fI
		p = ay
		q = dM
		r = at
		s = ak
		t = aN
		u = P
		v = dN
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 25
		goto a
	}
	ao = wE
	goto cl
cm:
	fJ = bG
	b5 = base.B2i32(c == d)
	goto cn
co:
	me = wH
	goto cp
cq:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(h == 26) != 0 {
		goto hq
	}
	mf = fJ
hr:
	aP = mf
	goto cr
hq:
	m.StepsLeft = b - 1
	wJ = Fn1985(m, ao, c)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		i = an
		j = bg
		k = c
		l = ai
		n = bG
		o = ao
		p = ay
		q = fJ
		r = at
		s = ak
		t = aN
		u = P
		v = b5
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 26
		goto a
	}
	mf = wJ
	goto hr
cs:
	aG = bg + bG
	io = base.B2i32(255 < uint32(ao))
	goto ct
cu:
	if io == 0 {
		goto hs
	}
	wO = base.B2i32(P == 0)
	if P == 0 {
		dP = an
		dQ = aG
		dR = wO
		cN = ao
		dS = aP
		dT = b5
		dU = au
		goto e
	}
	fK = base.B2i32(1073741823 < uint32(ao))
	goto cv
hs:
	mg = ao << 2
	wN = *(*int32)(unsafe.Add(a, uint32(mg+(K - -64))))
	aQ = wN
	fP = mg
	goto j
cw:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(h == 27) != 0 {
		goto ht
	}
	mq = fK
hu:
	fN = mq
	goto cx
ht:
	ip = 0
	wR = m.G1
	if wR == 2 {
		goto hv
	}
	fL = ao
	mh = ip
	mi = ip
hw:
	wZ = m.G1
	if wZ == 2 {
		goto hx
	}
	ir = ip
hy:
	w6 = m.G1
	if w6 == 0 {
		goto hz
	}
	fM = mh
	is = mi
hA:
	w9 = m.G1
	mj = 0
	if base.B2i32(w9 == mj)|base.B2i32(ir == mj) != 0 {
		goto hB
	}
	a6 = fM
hC:
	xc = m.G1
	if xc == 0 {
		goto hD
	}
hE:
	xe = m.G1
	if base.B2i32(xe == 0)|base.B2i32(ir == 1) != 0 {
		goto hF
	}
hG:
	xg = m.G1
	if xg == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	xr = m.G1
	if xr == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = fK
		o = ao
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = b5
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 27
		goto a
	}
	mq = mp
	goto hu
hv:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 12
	wV = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(iq)))
	wX = *(*int32)(unsafe.Add(a, uint32(iq)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	fL = wW
	mh = wY
	mi = wX
	goto hw
I:
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = mo
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 4
	xn = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(it))) = fL
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = mn
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = is
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 12
	mp = 0
	goto H
hx:
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 - 4
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	ir = w5
	goto hy
hz:
	w7 = *(*int32)(unsafe.Add(a, _consts[98]))
	w8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fM = w8
	is = w7
	goto hA
hB:
	m.StepsLeft = b - 1
	xa = Fn2662(m, fM, is, 10, 20)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == 1 {
		mn = fM
		mo = 0
		goto I
	}
	a6 = xa
	goto hC
hD:
	xd = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = xd&-253953 | 57344
	goto hE
hF:
	m.StepsLeft = b - 1
	Fn6011(m, a6)
	a = m.M
	b = m.StepsLeft
	mk = 1
	xf = m.G1
	if xf == mk {
		mn = a6
		mo = mk
		goto I
	}
	goto hG
hH:
	ml = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ml&16384 != 0 {
		goto hI
	}
	xh = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = fL
	mm = 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = mm
	mp = a6
	goto H
hI:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ml&-229377 | 32768
	mm = fL
	goto hJ
cy:
	xt = m.G1
	if xt == 2 {
		goto hK
	}
	fO = P
	iu = fN
hL:
	xA = m.G1
	xB = m.G1
	if xB == 2 {
		goto hM
	}
	mt = 0
hN:
	if base.B2i32(xA == 0)|base.B2i32(mt == 0) != 0 {
		goto hO
	}
	mu = fO
hP:
	xK = m.G1
	if xK == 0 {
		goto hQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	xU = m.G1
	if xU == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = fN
		o = ao
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = b5
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 28
		goto a
	}
	bH = mw
	goto cz
hK:
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw - 8
	xx = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(xx)))
	xy = *(*int32)(unsafe.Add(a, uint32(ms)))
	xz = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	fO = xy
	iu = xz
	goto hL
hR:
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = 0
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP + 4
	xQ = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = fO
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = iu
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT + 8
	mw = 0
	goto J
hM:
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE - 4
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	mt = xH
	goto hN
hO:
	m.StepsLeft = b - 1
	xI = Fn2870(m, fO, iu, 2)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		goto hR
	}
	mu = xI
	goto hP
hQ:
	mw = mu
	goto J
cA:
	iv = base.B2i32(bH != 2)
	if iv == 0 {
		goto hS
	}
	xW = base.B2i32(e == 0)
	if e == 0 {
		dP = an
		dQ = aG
		dR = bH
		cN = ao
		dS = aP
		dT = xW
		dU = au
		goto e
	}
	mx = 0
	iw = base.B2i32(bH&1 == mx)
	if iw == mx {
		goto hT
	}
	ix = iw
	goto cB
hS:
	if e != 0 {
		dP = an
		dQ = aG
		dR = Q
		cN = ao
		dS = aP
		dT = iv
		dU = au
		goto e
	}
	aQ = Q
	fP = iv
	goto j
hT:
	aQ = bH >> 1
	fP = iw
	goto j
cC:
	m.StepsLeft = b - 1
	xY = Fn3881(m, bH)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = bH
		o = ao
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = ix
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 29
		goto a
	}
	my = xY
	goto cD
cE:
	fQ = base.B2i32(aQ == -1)
	if aQ == -1 {
		dP = an
		dQ = aG
		dR = aQ
		cN = ao
		dS = aP
		dT = fQ
		dU = au
		goto e
	}
	fR = base.B2i32(aQ != at)
	if fR != 0 {
		fS = fR
		fT = fQ
		fU = 1
		goto cF
	}
	x1 = base.B2i32(ak != 1048576)
	if ak != 1048576 {
		f8 = an
		cU = aG
		f9 = ai
		iT = x1
		ga = fR
		gb = ay
		gc = aP
		gd = at
		ge = ak
		gf = aN
		gg = fQ
		gh = az
		gi = au
		gj = aO
		goto s
	}
	x2 = base.B2i32(127 < uint32(at))
	if 127 < uint32(at) {
		goto hU
	}
	mz = 1048576
hV:
	f8 = an
	cU = aG
	f9 = ai
	iT = x2
	ga = fR
	gb = ay
	gc = aP
	gd = at
	ge = mz
	gf = aN
	gg = fQ
	gh = az
	gi = au
	gj = aO
	goto s
hU:
	mz = 2097152
	goto hV
cG:
	m.StepsLeft = b - 1
	x4 = Fn1985(m, aQ, c)
	a = m.M
	b = m.StepsLeft
	x5 = m.G1
	if x5 == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = aQ
		o = fS
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = fT
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = fU
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 30
		goto a
	}
	iy = x4
	goto cH
cI:
	fX = an
	cO = aG
	cP = aQ
	mK = fS
	bI = iy
	fY = aQ
	cQ = 1
	mL = fT
	dV = fU
	goto cR
cK:
	if ai == 0 {
		goto m
	}
	mB = *(*int32)(unsafe.Add(a, _consts[19]))
	if mB != 0 {
		goto hW
	}
	m.StepsLeft = b - 1
	Fn7301(m, ai)
	a = m.M
	b = m.StepsLeft
m:
	x8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = x8
	x9 = *(*int32)(unsafe.Add(a, _consts[16]))
	fV = x9
	fW = K + 16
	goto cL
hW:
	mC = *(*int32)(unsafe.Add(a, uint32(mB+552)))
	m.StepsLeft = b - 1
	dO = Fn7305(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, ai)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		goto m
	}
	mD = mC + 4
	iE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if uint32(iE) < uint32(dO) {
		goto hX
	}
	mE = dO
hY:
	*(*int32)(unsafe.Add(a, uint32(mD))) = iE - mE
	mF = mC + 632
	iF = *(*int32)(unsafe.Add(a, uint32(mF)))
	if uint32(iF) < uint32(dO) {
		goto hZ
	}
	mG = dO
h0:
	*(*int32)(unsafe.Add(a, uint32(mF))) = iF - mG
	goto m
hX:
	mE = iE
	goto hY
hZ:
	mG = iF
	goto h0
cM:
	m.StepsLeft = b - 1
	Fn2311(m, fV, 16804323, fW)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		i = fV
		j = fW
		k = c
		l = ai
		n = iz
		o = iA
		p = ay
		q = iB
		r = at
		s = ak
		t = aN
		u = P
		v = iC
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = iD
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 31
		goto a
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	mH = cN
	mI = -1
	mJ = aF
	goto cQ
cS:
	mM = ay - ai
	mN = bI + mM
	fZ = mM
	dW = mN
	dX = base.B2i32(mN <= az)
	goto cT
cU:
	if dX != 0 {
		iN = ai
		cT = ay
		iO = az
		goto c0
	}
	mO = dW + (N - cO)
	f0 = O + mO
	iG = mO
	goto cV
cW:
	iH = 0
	yh = m.G1
	if yh == 2 {
		goto h1
	}
	iI = ai
	cR = f0
	cS = 1
	mP = iH
	qa = 0
h2:
	yq = m.G1
	if yq == 2 {
		goto h3
	}
	dZ = iH
h4:
	yx = m.G1
	if yx == 0 {
		goto h5
	}
	b6 = mP
	mR = iH
	jO = qa
h6:
	yz = m.G1
	if yz == 0 {
		goto h7
	}
	f1 = iI
h8:
	yC = m.G1
	mU = 0
	if base.B2i32(yC == mU)|base.B2i32(dZ == mU) != 0 {
		goto h9
	}
ia:
	yE = m.G1
	if yE == 0 {
		goto ib
	}
	d0 = f1
ic:
	yF = m.G1
	if yF == 0 {
		goto id
	}
	d1 = cR
	f2 = cS
ie:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(dZ == 1) != 0 {
		goto ig
	}
	d2 = f2
ih:
	yL = m.G1
	if yL == 0 {
		goto ii
	}
	iJ = d0
	iK = d1
	iL = d2
ij:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(dZ == 2) != 0 {
		goto ik
	}
il:
	yO = m.G1
	if yO == 0 {
		goto im
	}
	mW = iJ
	mX = iK
	mY = iL
in:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(dZ == 3) != 0 {
		goto io
	}
ip:
	yR = m.G1
	if yR == 0 {
		goto iq
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	y1 = m.G1
	if y1 == 1 {
		i = fX
		j = cO
		k = c
		l = ai
		n = cP
		o = fZ
		p = f0
		q = bI
		r = fY
		s = ak
		t = cQ
		u = P
		v = dW
		w = d
		x = N
		y = e
		z = iG
		A = O
		B = Q
		C = dV
		D = aD
		E = aE
		F = dX
		G = f
		H = aF
		I = g
		J = 32
		goto a
	}
	iM = mZ
	goto cX
h1:
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk - 24
	yl = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(yl)))
	ym = *(*int32)(unsafe.Add(a, uint32(dY)))
	yn = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	yo = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	Dc = *(*int64)(unsafe.Add(a, uint32(dY)+16))
	yp = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	iI = ym
	cR = yp
	cS = yn
	mP = yo
	qa = Dc
	goto h2
g:
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = f6
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 4
	yX = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = f3
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = b6
	*(*int64)(unsafe.Add(a, uint32(d3)+16)) = jO
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 24
	mZ = 0
	goto K
h3:
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt - 4
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	dZ = yw
	goto h4
h5:
	yy = m.G0
	mQ = yy - 16
	m.G0 = mQ
	qb = base.I64_extend_i32_u(cR) * base.I64_extend_i32_u(cS)
	b6 = mQ
	mR = base.B2i32(int64(uint64(qb)>>32) == 0)
	jO = qb
	goto h6
h7:
	if mR != 0 {
		d0 = iI
		goto ic
	}
	mS = *(*int32)(unsafe.Add(a, _consts[16]))
	mT = *(*int32)(unsafe.Add(a, _consts[19]))
	if mT != 0 {
		goto ir
	}
is:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b6))) = cR
	f1 = mS
	goto h8
ir:
	yA = *(*int32)(unsafe.Add(a, uint32(mT+552)))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(yA+12))))
	if yB&32 != 0 {
		iJ = mS
		iK = cR
		iL = cS
		goto ij
	}
	goto is
h9:
	m.StepsLeft = b - 1
	Fn2655(m, f1, 16782428, b6)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == 1 {
		f3 = f1
		f4 = cR
		f5 = cS
		f6 = 0
		goto g
	}
	goto ia
ib:
	base.Wasm_trap_unreachable()
	for {
	}
id:
	yG = *(*int32)(unsafe.Add(a, _consts[19]))
	yH = *(*int32)(unsafe.Add(a, uint32(yG+552)))
	d1 = yH
	f2 = base.I32_wrap_i64(jO)
	goto ie
ig:
	m.StepsLeft = b - 1
	yJ = Fn2695(m, d1, d0, f2)
	a = m.M
	b = m.StepsLeft
	mV = 1
	yK = m.G1
	if yK == mV {
		f3 = d0
		f4 = d1
		f5 = f2
		f6 = mV
		goto g
	}
	d2 = yJ
	goto ih
ii:
	if d2 == 0 {
		mW = d0
		mX = d1
		mY = d2
		goto in
	}
	m.G0 = b6 + 16
	mZ = d2
	goto K
ik:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		f3 = iJ
		f4 = iK
		f5 = iL
		f6 = 2
		goto g
	}
	goto il
im:
	base.Wasm_trap_unreachable()
	for {
	}
io:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == 1 {
		f3 = mW
		f4 = mX
		f5 = mY
		f6 = 3
		goto g
	}
	goto ip
iq:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m0 = f0
	goto cZ
c1:
	y4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	f7 = y4
	goto c2
c3:
	m.StepsLeft = b - 1
	y6 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, cP, cT, c)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		i = fX
		j = cO
		k = c
		l = iN
		n = cP
		o = f7
		p = cT
		q = bI
		r = fY
		s = ak
		t = cQ
		u = P
		v = dW
		w = d
		x = N
		y = e
		z = iO
		A = O
		B = Q
		C = dV
		D = aD
		E = aE
		F = dX
		G = f
		H = aF
		I = g
		J = 33
		goto a
	}
	m1 = y6
	goto c4
c5:
	if dV == 0 {
		goto it
	}
	m7 = cQ
iu:
	if 127 < uint32(cP) {
		goto iv
	}
	iS = 1048576
iw:
	zb = base.B2i32(ak == 1048576)
	if ak == 1048576 {
		goto ix
	}
	m8 = ak
iy:
	m9 = iS
	na = zb
	nb = cT + bI
	nc = m8
	nd = m7
	goto c6
it:
	if bI != 0 {
		goto iz
	}
iA:
	m5 = 0
iB:
	if m5 != 0 {
		goto iC
	}
	m6 = cQ
iD:
	m7 = m6
	goto iu
iz:
	iP = cO
	iQ = cT
	m2 = bI
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	m3 = y9 - za
	if m3 != 0 {
		m5 = m3
		goto iB
	}
	iR = 1
	m4 = m2 - iR
	if m4 != 0 {
		iP = iP + iR
		iQ = iQ + iR
		m2 = m4
		goto iE
	}
	goto iA
iC:
	m6 = 1
	goto iD
iv:
	iS = 2097152
	goto iw
ix:
	m8 = iS
	goto iy
c7:
	ne = base.B2i32(uint32(cU) < uint32(N))
	if uint32(cU) < uint32(N) {
		an = f8
		bg = cU
		ai = f9
		im = ne
		in = ga
		ay = gb
		dM = gc
		at = gd
		ak = ge
		aN = gf
		dN = gg
		az = gh
		au = gi
		aO = gj
		goto cd
	}
	nf = ne
	goto c8
da:
	ni = *(*int32)(unsafe.Add(a, uint32(ap)))
	cV = ni
	gk = base.B2i32(ni&8192 == 0)
	goto db
dc:
	if gk != 0 {
		gq = cV
		gr = gk
		b8 = iU
		goto dp
	}
	zf = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = zf
	gl = base.B2i32(uint32(cV&532676608) < 12582912)
	goto dd
de:
	if gl != 0 {
		np = cV
		nq = gl
		goto dm
	}
	nj = 127
	nk = int32(uint32(cV)>>22) & nj
	gm = nk
	gn = base.B2i32(nk != nj)
	goto df
dg:
	nl = zh
	goto dh
di:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(h == 34) != 0 {
		goto iF
	}
	nm = gm
iG:
	gp = nm
	goto dj
iF:
	m.StepsLeft = b - 1
	zj = Fn1944(m, ap)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		i = ap
		j = gm
		k = c
		l = a7
		n = b7
		o = gn
		p = aU
		q = bJ
		r = bK
		s = bL
		t = bM
		u = P
		v = bN
		w = d
		x = N
		y = e
		z = bO
		A = O
		B = Q
		C = bP
		D = bQ
		E = bR
		F = bS
		G = f
		H = bT
		I = g
		J = 34
		goto a
	}
	nm = zj
	goto iG
dk:
	iV = 0
	if gp < iV {
		iW = iV
		goto L
	}
	nn = gp & 16777215
	zm = *(*int32)(unsafe.Add(a, _consts[93]))
	if zm <= nn {
		iW = iV
		goto L
	}
	zn = *(*int32)(unsafe.Add(a, uint32(nn*12)+uint32(_consts[94])))
	iW = zn
L:
	no = iW
	goto dl
dn:
	if b7 == 0 {
		goto n
	}
	nr = *(*int32)(unsafe.Add(a, _consts[19]))
	if nr != 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	Fn7301(m, b7)
	a = m.M
	b = m.StepsLeft
n:
	goto do
iH:
	ns = *(*int32)(unsafe.Add(a, uint32(nr+552)))
	m.StepsLeft = b - 1
	d4 = Fn7305(m, b7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, b7)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto n
	}
	nt = ns + 4
	iX = *(*int32)(unsafe.Add(a, uint32(nt)))
	if uint32(iX) < uint32(d4) {
		goto iI
	}
	nu = d4
iJ:
	*(*int32)(unsafe.Add(a, uint32(nt))) = iX - nu
	nv = ns + 632
	iY = *(*int32)(unsafe.Add(a, uint32(nv)))
	if uint32(iY) < uint32(d4) {
		goto iK
	}
	nw = d4
iL:
	*(*int32)(unsafe.Add(a, uint32(nv))) = iY - nw
	goto n
iI:
	nu = iX
	goto iJ
iK:
	nw = iY
	goto iL
dq:
	zq = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(zq)
	if O < 2 {
		goto M
	}
	if O == 0 {
		goto M
	}
	base.MemoryFill(m, aU, int32(0), O)
M:
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = aU - a7
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = a7
	if ap == 0 {
		bb = ap
		bm = gq
		bn = a7
		bo = gr
		bp = b8
		bq = aU
		br = bJ
		bs = bK
		bt = bL
		bu = bM
		bv = bN
		bc = bO
		bw = bP
		bx = bQ
		by = bR
		bz = bS
		bA = bT
		bB = g
		goto b
	}
	if ap&3 != 0 {
		bb = ap
		bm = gq
		bn = a7
		bo = gr
		bp = b8
		bq = aU
		br = bJ
		bs = bK
		bt = bL
		bu = bM
		bv = bN
		bc = bO
		bw = bP
		bx = bQ
		by = bR
		bz = bS
		bA = bT
		bB = g
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ap)))
	gt = base.B2i32(gs&31 == 27)
	if gs&31 == 27 {
		bb = ap
		bm = gs
		bn = a7
		bo = gt
		bp = b8
		bq = aU
		br = bJ
		bs = bK
		bt = bL
		bu = bM
		bv = bN
		bc = bO
		bw = bP
		bx = bQ
		by = bR
		bz = bS
		bA = bT
		bB = g
		goto b
	}
	iZ = gs | 8192
	*(*int32)(unsafe.Add(a, uint32(ap))) = iZ
	if gt == 0 {
		jF = ap
		jG = iZ
		pe = a7
		pf = gt
		pg = b8
		ph = aU
		pi = bJ
		pj = bK
		pk = bL
		pl = bM
		pm = bN
		pn = bO
		po = bP
		pp = bQ
		pq = bR
		pr = bS
		ps = bT
		pt = g
		goto eH
	}
	bb = ap
	bm = iZ
	bn = a7
	bo = gt
	bp = b8
	bq = aU
	br = bJ
	bs = bK
	bt = bL
	bu = bM
	bv = bN
	bc = bO
	bw = bP
	bx = bQ
	by = bR
	bz = bS
	bA = bT
	bB = g
	goto b
ds:
	zs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if zs != 1 {
		goto iM
	}
iN:
	if uint32(N) <= uint32(bh) {
		goto iO
	}
	nx = 0
	if bi != 1 {
		goto iP
	}
	gA = bh
	nL = d7
	nM = b9
	nN = cW
	i7 = ca
	nO = nx
	nP = N
iQ:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	gC = *(*int32)(unsafe.Add(a, uint32(K - -64 + gB<<2)))
	if gC != -1 {
		goto iR
	}
	nS = nO
	nT = gB
iS:
	if 127 < uint32(nT) {
		goto iT
	}
	nU = 1048576
iU:
	if i7 == 1048576 {
		goto iV
	}
	nV = i7
iW:
	bC = Z
	em = gA
	en = d5
	eo = gB
	ep = gC
	eq = nL
	er = nM
	es = nN
	cw = nV
	c5 = nS
	et = cb
	eu = nP
	ev = bi
	ew = cc
	ex = cd
	ey = ce
	ez = cf
	eA = cg
	eB = g
	goto u
N:
	nW = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(bi), float64(1.2)))
	gD = O + nW
	gE = 0
	gF = nW
	goto dt
iM:
	if b9 == 0 {
		goto N
	}
	if P != 0 {
		goto N
	}
	goto iN
iO:
	c6 = Z
	c7 = bh
	cx = 2
	c8 = d5
	c9 = aq
	da = d6
	db = d7
	dc = b9
	dd = cW
	de = ca
	df = i0
	dg = P
	dh = cb
	di = d
	dj = N
	dk = e
	dl = bi
	dm = O
	dn = Q
	do = cc
	dp = cd
	dq = ce
	dr = cf
	ds = f
	dt = cg
	du = g
	goto d
iP:
	i1 = bi & 1
	cX = bh
	ny = cW
	i2 = ca
	nz = nx
	nA = bi & -2
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	i4 = *(*int32)(unsafe.Add(a, uint32(K - -64 + i3<<2)))
	if i4 != -1 {
		goto iY
	}
	nD = nz
	nE = i3
iZ:
	if 127 < uint32(nE) {
		goto i0
	}
	nF = 1048576
i1:
	if i2 == 1048576 {
		goto i2
	}
	gu = i2
i3:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cX+1))))
	d8 = *(*int32)(unsafe.Add(a, uint32(K - -64 + gv<<2)))
	if d8 != -1 {
		goto i4
	}
	gw = ny
	gx = nD
	nI = gv
i5:
	if 127 < uint32(nI) {
		goto i6
	}
	nJ = 1048576
i7:
	if gu == 1048576 {
		goto i8
	}
	gy = gu
i9:
	nK = 2
	i6 = cX + nK
	gz = nA - nK
	if gz != 0 {
		cX = i6
		ny = gw
		i2 = gy
		nz = gx
		nA = gz
		goto iX
	}
	if i1 == 0 {
		bC = Z
		em = i6
		en = d5
		eo = gv
		ep = gu
		eq = d8
		er = i1
		es = gw
		cw = gy
		c5 = gx
		et = cb
		eu = gz
		ev = bi
		ew = cc
		ex = cd
		ey = ce
		ez = cf
		eA = cg
		eB = g
		goto u
	}
	gA = i6
	nL = d8
	nM = i1
	nN = gw
	i7 = gy
	nO = gx
	nP = gz
	goto iQ
iY:
	if e != 0 {
		goto ja
	}
	nB = Q
jb:
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(nB)
	if e != 0 {
		goto jc
	}
	nC = i3
jd:
	nD = 1
	nE = nC
	goto iZ
ja:
	nB = i4
	goto jb
jc:
	nC = i4
	goto jd
i0:
	nF = 2097152
	goto i1
i2:
	gu = nF
	goto i3
i4:
	nG = 1
	if e != 0 {
		goto je
	}
	i5 = Q
jf:
	*(*uint8)(unsafe.Add(a, uint32(cX+nG))) = uint8(i5)
	if e != 0 {
		goto jg
	}
	nH = gv
jh:
	gw = i5
	gx = nG
	nI = nH
	goto i5
je:
	i5 = d8
	goto jf
jg:
	nH = d8
	goto jh
i6:
	nJ = 2097152
	goto i7
i8:
	gy = nJ
	goto i9
iR:
	if e != 0 {
		goto ji
	}
	nQ = Q
jj:
	*(*uint8)(unsafe.Add(a, uint32(gA))) = uint8(nQ)
	if e != 0 {
		goto jk
	}
	nR = gB
jl:
	nS = 1
	nT = nR
	goto iS
ji:
	nQ = gC
	goto jj
jk:
	nR = gC
	goto jl
iT:
	nU = 2097152
	goto iU
iV:
	nV = nU
	goto iW
du:
	nX = 1
	m.StepsLeft = b - 1
	zu = Fn2766(m, gD, nX)
	a = m.M
	b = m.StepsLeft
	zv = m.G1
	if zv == nX {
		i = Z
		j = bh
		k = c
		l = gD
		n = aq
		o = d6
		p = d7
		q = b9
		r = cW
		s = ca
		t = gE
		u = P
		v = cb
		w = d
		x = N
		y = e
		z = gF
		A = O
		B = Q
		C = cc
		D = cd
		E = ce
		F = cf
		G = f
		H = cg
		I = g
		J = 35
		goto a
	}
	d9 = zu
	goto dv
dw:
	gG = gD
	goto dx
dy:
	if gG != 0 {
		nY = d9
		nZ = 0
		ar = base.B2i32(c == d)
		aH = c + 28
		aI = d + 20
		goto dz
	}
	oV = bh
	oW = gG
	cj = d6
	ba = d9
	ck = b9
	bl = d9
	cl = ca
	cm = gE
	cn = cb
	co = gF
	cp = cc
	cq = cd
	cr = ce
	cs = cf
	ct = cg
	cu = g
	goto eo
dB:
	m.StepsLeft = b - 1
	zz = Fn1982(m, al, N, d)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		i = Z
		j = al
		k = c
		l = gH
		n = aq
		o = ea
		p = aR
		q = eb
		r = aA
		s = av
		t = aS
		u = P
		v = cY
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = i8
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 36
		goto a
	}
	aw = zz
	goto dC
dD:
	if aw <= 0 {
		pF = Z
		pG = al
		pH = c
		pI = gH
		pJ = aq
		pK = ea
		pL = aR
		pM = eb
		dv = aA
		pN = av
		pO = aS
		pP = P
		pQ = cY
		jK = d
		pR = N
		pS = e
		pT = aT
		pU = O
		pV = Q
		pW = aw
		pX = ar
		pY = aV
		pZ = aH
		p0 = f
		p1 = aI
		p2 = a8
		goto eT
	}
	zC = *(*int32)(unsafe.Add(a, uint32(aI)))
	gI = zC
	goto dE
dF:
	m.StepsLeft = b - 1
	zE = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, al, N, d)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		i = Z
		j = al
		k = c
		l = gI
		n = aq
		o = ea
		p = aR
		q = eb
		r = aA
		s = av
		t = aS
		u = P
		v = cY
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 37
		goto a
	}
	as = zE
	goto dG
dH:
	gJ = base.B2i32(c == d)
	gK = aw
	goto dI
dJ:
	n0 = zH
	goto dK
dL:
	zI = m.G1
	if base.B2i32(zI == 0)|base.B2i32(h == 38) != 0 {
		goto jm
	}
	n1 = gK
jn:
	bj = n1
	goto dM
jm:
	m.StepsLeft = b - 1
	zJ = Fn1985(m, as, c)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		i = Z
		j = al
		k = c
		l = gJ
		n = aq
		o = as
		p = aR
		q = gK
		r = aA
		s = av
		t = aS
		u = P
		v = cY
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 38
		goto a
	}
	n1 = zJ
	goto jn
dN:
	i9 = gJ
	goto dO
dP:
	if i9 == 0 {
		goto jo
	}
	n3 = base.B2i32(P == 0)
	if P == 0 {
		ec = n3
		aW = aq
		goto f
	}
	gL = base.B2i32(1073741823 < uint32(as))
	gM = n3
	goto dQ
jo:
	n2 = as << 2
	zN = *(*int32)(unsafe.Add(a, uint32(n2+(K - -64))))
	ec = n2
	aW = zN
	goto f
dR:
	zP = m.G1
	if base.B2i32(zP == 0)|base.B2i32(h == 39) != 0 {
		goto jp
	}
	od = gL
jq:
	gP = od
	goto dS
jp:
	ja = 0
	zQ = m.G1
	if zQ == 2 {
		goto jr
	}
	gN = as
	n4 = ja
	n5 = ja
js:
	zY = m.G1
	if zY == 2 {
		goto jt
	}
	jc = ja
ju:
	z5 = m.G1
	if z5 == 0 {
		goto jv
	}
	gO = n4
	jd = n5
jw:
	z8 = m.G1
	n6 = 0
	if base.B2i32(z8 == n6)|base.B2i32(jc == n6) != 0 {
		goto jx
	}
	a9 = gO
jy:
	Ab = m.G1
	if Ab == 0 {
		goto jz
	}
jA:
	Ad = m.G1
	if base.B2i32(Ad == 0)|base.B2i32(jc == 1) != 0 {
		goto jB
	}
jC:
	Af = m.G1
	if Af == 0 {
		goto jD
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Aq = m.G1
	if Aq == 1 {
		i = Z
		j = al
		k = c
		l = gL
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = aS
		u = P
		v = gM
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 39
		goto a
	}
	od = oc
	goto jq
jr:
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT - 12
	zU = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(zU)))
	zV = *(*int32)(unsafe.Add(a, uint32(jb)))
	zW = *(*int32)(unsafe.Add(a, uint32(jb)+8))
	zX = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	gN = zV
	n4 = zX
	n5 = zW
	goto js
P:
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = ob
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al + 4
	Am = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(je))) = gN
	*(*int32)(unsafe.Add(a, uint32(je)+4)) = oa
	*(*int32)(unsafe.Add(a, uint32(je)+8)) = jd
	An = m.G2
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(An))) = Ap + 12
	oc = 0
	goto O
jt:
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 - 4
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	jc = z4
	goto ju
jv:
	z6 = *(*int32)(unsafe.Add(a, _consts[98]))
	z7 = *(*int32)(unsafe.Add(a, _consts[1]))
	gO = z7
	jd = z6
	goto jw
jx:
	m.StepsLeft = b - 1
	z9 = Fn2662(m, gO, jd, 10, 20)
	a = m.M
	b = m.StepsLeft
	Aa = m.G1
	if Aa == 1 {
		oa = gO
		ob = 0
		goto P
	}
	a9 = z9
	goto jy
jz:
	Ac = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ac&-253953 | 57344
	goto jA
jB:
	m.StepsLeft = b - 1
	Fn6011(m, a9)
	a = m.M
	b = m.StepsLeft
	n7 = 1
	Ae = m.G1
	if Ae == n7 {
		oa = a9
		ob = n7
		goto P
	}
	goto jC
jD:
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if n8&16384 != 0 {
		goto jE
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = gN
	n9 = 1
jF:
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = n9
	oc = a9
	goto O
jE:
	*(*int32)(unsafe.Add(a, uint32(a9))) = n8&-229377 | 32768
	n9 = gN
	goto jF
dT:
	As = m.G1
	if As == 2 {
		goto jG
	}
	gQ = P
	jf = gP
jH:
	Az = m.G1
	AA = m.G1
	if AA == 2 {
		goto jI
	}
	og = 0
jJ:
	if base.B2i32(Az == 0)|base.B2i32(og == 0) != 0 {
		goto jK
	}
	oh = gQ
jL:
	AJ = m.G1
	if AJ == 0 {
		goto jM
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	AT = m.G1
	if AT == 1 {
		i = Z
		j = al
		k = c
		l = gP
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = aS
		u = P
		v = gM
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 40
		goto a
	}
	bU = oj
	goto dU
jG:
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(At))) = Av - 8
	Aw = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ax = *(*int32)(unsafe.Add(a, uint32(of)))
	Ay = *(*int32)(unsafe.Add(a, uint32(of)+4))
	gQ = Ax
	jf = Ay
	goto jH
jN:
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = 0
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + 4
	AP = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = gQ
	*(*int32)(unsafe.Add(a, uint32(oi)+4)) = jf
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS + 8
	oj = 0
	goto Q
jI:
	AB = m.G2
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AD - 4
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	og = AG
	goto jJ
jK:
	m.StepsLeft = b - 1
	AH = Fn2870(m, gQ, jf, 2)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		goto jN
	}
	oh = AH
	goto jL
jM:
	oj = oh
	goto Q
dV:
	if bU == 2 {
		goto jO
	}
	if e == 0 {
		gR = bU
		bV = as
		aX = bj
		bk = aS
		gS = aV
		bW = ar
		goto k
	}
	ok = 1
	ol = 0
	jg = base.B2i32(bU&ok == ol)
	if jg == ol {
		ec = jg
		aW = bU >> (uint(ok) % 32)
		goto f
	}
	jh = jg
	goto dW
jO:
	AV = base.B2i32(e == 0)
	if e == 0 {
		ec = AV
		aW = Q
		goto f
	}
	gR = Q
	bV = as
	aX = bj
	bk = aS
	gS = aV
	bW = ar
	goto k
dX:
	m.StepsLeft = b - 1
	AX = Fn3881(m, bU)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		i = Z
		j = al
		k = c
		l = bU
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = aS
		u = P
		v = jh
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 41
		goto a
	}
	om = AX
	goto dY
dZ:
	on = base.B2i32(aW == -1)
	if aW == -1 {
		gR = aW
		bV = as
		aX = bj
		bk = aS
		gS = on
		bW = ar
		goto k
	}
	ji = 1
	jj = ar
	jk = on
	goto d0
d1:
	m.StepsLeft = b - 1
	A1 = Fn1985(m, aW, c)
	a = m.M
	b = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
		i = Z
		j = al
		k = c
		l = aW
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = ji
		u = P
		v = jj
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = jk
		F = aH
		G = f
		H = aI
		I = a8
		J = 42
		goto a
	}
	oo = A1
	goto d2
d3:
	op = as
	oq = jj
	goto d4
d5:
	or = aR - aA
	os = aX + or
	gT = or
	cZ = os
	c0 = base.B2i32(os <= aT)
	goto d6
d7:
	if c0 != 0 {
		ci = aR
		g1 = aA
		g2 = aT
		goto ed
	}
	ot = cZ + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(N-al), float64(1.2)))
	gU = O + ot
	jl = ot
	goto d8
d9:
	jm = 0
	A7 = m.G1
	if A7 == 2 {
		goto jP
	}
	jn = aA
	c1 = gU
	c2 = 1
	ou = jm
	qc = 0
jQ:
	Bg = m.G1
	if Bg == 2 {
		goto jR
	}
	ee = jm
jS:
	Bn = m.G1
	if Bn == 0 {
		goto jT
	}
	ch = ou
	ow = jm
	jP = qc
jU:
	Bp = m.G1
	if Bp == 0 {
		goto jV
	}
	gV = jn
jW:
	Bs = m.G1
	oz = 0
	if base.B2i32(Bs == oz)|base.B2i32(ee == oz) != 0 {
		goto jX
	}
jY:
	Bu = m.G1
	if Bu == 0 {
		goto jZ
	}
	ef = gV
j0:
	Bv = m.G1
	if Bv == 0 {
		goto j1
	}
	eg = c1
	gW = c2
j2:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(ee == 1) != 0 {
		goto j3
	}
	eh = gW
j4:
	BB = m.G1
	if BB == 0 {
		goto j5
	}
	jo = ef
	jp = eg
	jq = eh
j6:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(ee == 2) != 0 {
		goto j7
	}
j8:
	BE = m.G1
	if BE == 0 {
		goto j9
	}
	oB = jo
	oC = jp
	oD = jq
ka:
	BF = m.G1
	if base.B2i32(BF == 0)|base.B2i32(ee == 3) != 0 {
		goto kb
	}
kc:
	BH = m.G1
	if BH == 0 {
		goto kd
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	BR = m.G1
	if BR == 1 {
		i = Z
		j = al
		k = c
		l = gT
		n = aq
		o = bV
		p = gU
		q = aX
		r = aA
		s = av
		t = bk
		u = P
		v = bW
		w = d
		x = N
		y = e
		z = jl
		A = O
		B = Q
		C = aw
		D = ar
		E = cZ
		F = aH
		G = f
		H = aI
		I = c0
		J = 43
		goto a
	}
	jr = oE
	goto ea
jP:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 24
	Bb = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bc = *(*int32)(unsafe.Add(a, uint32(ed)))
	Bd = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	Be = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	Dd = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	Bf = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	jn = Bc
	c1 = Bf
	c2 = Bd
	ou = Be
	qc = Dd
	goto jQ
h:
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = g0
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 4
	BN = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = gX
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = ch
	*(*int64)(unsafe.Add(a, uint32(ei)+16)) = jP
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ + 24
	oE = 0
	goto R
jR:
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj - 4
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	ee = Bm
	goto jS
jT:
	Bo = m.G0
	ov = Bo - 16
	m.G0 = ov
	qd = base.I64_extend_i32_u(c1) * base.I64_extend_i32_u(c2)
	ch = ov
	ow = base.B2i32(int64(uint64(qd)>>32) == 0)
	jP = qd
	goto jU
jV:
	if ow != 0 {
		ef = jn
		goto j0
	}
	ox = *(*int32)(unsafe.Add(a, _consts[16]))
	oy = *(*int32)(unsafe.Add(a, _consts[19]))
	if oy != 0 {
		goto ke
	}
kf:
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(ch))) = c1
	gV = ox
	goto jW
ke:
	Bq = *(*int32)(unsafe.Add(a, uint32(oy+552)))
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(Bq+12))))
	if Br&32 != 0 {
		jo = ox
		jp = c1
		jq = c2
		goto j6
	}
	goto kf
jX:
	m.StepsLeft = b - 1
	Fn2655(m, gV, 16782428, ch)
	a = m.M
	b = m.StepsLeft
	Bt = m.G1
	if Bt == 1 {
		gX = gV
		gY = c1
		gZ = c2
		g0 = 0
		goto h
	}
	goto jY
jZ:
	base.Wasm_trap_unreachable()
	for {
	}
j1:
	Bw = *(*int32)(unsafe.Add(a, _consts[19]))
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw+552)))
	eg = Bx
	gW = base.I32_wrap_i64(jP)
	goto j2
j3:
	m.StepsLeft = b - 1
	Bz = Fn2695(m, eg, ef, gW)
	a = m.M
	b = m.StepsLeft
	oA = 1
	BA = m.G1
	if BA == oA {
		gX = ef
		gY = eg
		gZ = gW
		g0 = oA
		goto h
	}
	eh = Bz
	goto j4
j5:
	if eh == 0 {
		oB = ef
		oC = eg
		oD = eh
		goto ka
	}
	m.G0 = ch + 16
	oE = eh
	goto R
j7:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	BD = m.G1
	if BD == 1 {
		gX = jo
		gY = jp
		gZ = jq
		g0 = 2
		goto h
	}
	goto j8
j9:
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	BG = m.G1
	if BG == 1 {
		gX = oB
		gY = oC
		gZ = oD
		g0 = 3
		goto h
	}
	goto kc
kd:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	oF = gU
	goto ec
ee:
	g3 = gT
	goto ef
eg:
	if g3 != 0 {
		jx = g3
		g5 = bk
		goto t
	}
	BV = *(*int32)(unsafe.Add(a, uint32(aH)))
	g4 = BV
	goto eh
ei:
	m.StepsLeft = b - 1
	BX = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, bV, ci, c)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		i = Z
		j = al
		k = c
		l = g4
		n = aq
		o = bV
		p = ci
		q = aX
		r = g1
		s = av
		t = bk
		u = P
		v = bW
		w = d
		x = N
		y = e
		z = g2
		A = O
		B = Q
		C = aw
		D = ar
		E = cZ
		F = aH
		G = f
		H = aI
		I = c0
		J = 44
		goto a
	}
	js = BX
	goto ej
ek:
	if bW != 0 {
		jx = js
		g5 = bk
		goto t
	}
	if aX != 0 {
		goto kg
	}
kh:
	jw = 0
ki:
	if jw != 0 {
		goto kj
	}
	oJ = bk
kk:
	oK = jw
	oL = oJ
	goto el
kg:
	jt = al
	ju = ci
	oG = aX
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	oH = B0 - B1
	if oH != 0 {
		jw = oH
		goto ki
	}
	jv = 1
	oI = oG - jv
	if oI != 0 {
		jt = jt + jv
		ju = ju + jv
		oG = oI
		goto kl
	}
	goto kh
kj:
	oJ = 1
	goto kk
em:
	if 127 < uint32(bV) {
		goto km
	}
	oM = 1048576
kn:
	oN = base.B2i32(av == 1048576)
	if av == 1048576 {
		goto ko
	}
	jy = av
kp:
	oO = ci + aX
	g6 = al + aw
	oP = base.B2i32(uint32(g6) < uint32(N))
	if uint32(g6) < uint32(N) {
		al = g6
		gH = oP
		ea = oN
		aR = oO
		eb = aX
		aA = g1
		av = jy
		aS = g5
		cY = bW
		aT = g2
		i8 = aw
		aV = cZ
		a8 = c0
		goto dA
	}
	oQ = g6
	oR = oP
	oS = oN
	oT = oO
	oU = jy
	goto en
km:
	oM = 2097152
	goto kn
ko:
	jy = oM
	goto kp
ep:
	oX = *(*int32)(unsafe.Add(a, uint32(Z)))
	c3 = oX
	g7 = base.B2i32(oX&8192 == 0)
	goto eq
er:
	if g7 != 0 {
		ha = c3
		c4 = g7
		hb = aq
		goto eE
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = base.B2i32(uint32(c3&532676608) < 12582912)
	cv = B5
	goto es
et:
	g8 = c3
	o0 = ej
	goto ev
ew:
	o1 = B6
	goto ex
ey:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(h == 45) != 0 {
		goto kq
	}
	o2 = g8
kr:
	g9 = o2
	goto ez
kq:
	m.StepsLeft = b - 1
	B9 = Fn1944(m, Z)
	a = m.M
	b = m.StepsLeft
	Ca = m.G1
	if Ca == 1 {
		i = Z
		j = g8
		k = c
		l = ej
		n = cv
		o = cj
		p = ba
		q = ck
		r = bl
		s = cl
		t = cm
		u = P
		v = cn
		w = d
		x = N
		y = e
		z = co
		A = O
		B = Q
		C = cp
		D = cq
		E = cr
		F = cs
		G = f
		H = ct
		I = cu
		J = 45
		goto a
	}
	o2 = B9
	goto kr
eA:
	jz = 0
	if g9 < jz {
		jA = jz
		goto S
	}
	o3 = g9 & 16777215
	Cc = *(*int32)(unsafe.Add(a, _consts[93]))
	if Cc <= o3 {
		jA = jz
		goto S
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(o3*12)+uint32(_consts[94])))
	jA = Cd
S:
	o4 = jA
	goto eB
eC:
	if cv == 0 {
		goto o
	}
	o6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if o6 != 0 {
		goto ks
	}
	m.StepsLeft = b - 1
	Fn7301(m, cv)
	a = m.M
	b = m.StepsLeft
o:
	goto eD
ks:
	o7 = *(*int32)(unsafe.Add(a, uint32(o6+552)))
	m.StepsLeft = b - 1
	ek = Fn7305(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, cv)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto o
	}
	o8 = o7 + 4
	jB = *(*int32)(unsafe.Add(a, uint32(o8)))
	if uint32(jB) < uint32(ek) {
		goto kt
	}
	o9 = ek
ku:
	*(*int32)(unsafe.Add(a, uint32(o8))) = jB - o9
	pa = o7 + 632
	jC = *(*int32)(unsafe.Add(a, uint32(pa)))
	if uint32(jC) < uint32(ek) {
		goto kv
	}
	pb = ek
kw:
	*(*int32)(unsafe.Add(a, uint32(pa))) = jC - pb
	goto o
kt:
	o9 = jB
	goto ku
kv:
	pb = jC
	goto kw
eF:
	Cg = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(Cg)
	if O < 2 {
		goto T
	}
	if O == 0 {
		goto T
	}
	base.MemoryFill(m, ba, int32(0), O)
T:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = ba - bl
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = bl
	if Z == 0 {
		bb = Z
		bm = ha
		bn = c4
		bo = hb
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	if Z&3 != 0 {
		bb = Z
		bm = ha
		bn = c4
		bo = hb
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	jD = base.B2i32(el&31 == 27)
	if el&31 == 27 {
		bb = Z
		bm = el
		bn = c4
		bo = jD
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	jE = el | 8192
	*(*int32)(unsafe.Add(a, uint32(Z))) = jE
	if el&31 == 27 {
		bb = Z
		bm = jE
		bn = c4
		bo = jD
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	pc = jE
	pd = jD
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(jF))) = jG & -397313
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = bc
	goto eL
eM:
	if c5 == 0 {
		goto kx
	}
	if cw != 3145728 {
		goto ky
	}
kz:
	goto eN
kx:
	c6 = bC
	c7 = em
	cx = 2
	c8 = en
	c9 = eo
	da = ep
	db = eq
	dc = er
	dd = es
	de = cw
	df = c5
	dg = P
	dh = et
	di = d
	dj = eu
	dk = e
	dl = ev
	dm = O
	dn = Q
	do = ew
	dp = ex
	dq = ey
	dr = ez
	ds = f
	dt = eA
	du = eB
	goto d
ky:
	Ck = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cw | Ck&-3145729
	goto kz
eO:
	Cm = m.G1
	if Cm == 2 {
		goto kA
	}
	eC = bC
	eD = c
kB:
	Ct = m.G1
	if Ct == 2 {
		goto kC
	}
	jH = 0
kD:
	CA = m.G1
	if eD != 0 {
		goto kE
	}
	pv = 1
kF:
	if pv != 0 {
		goto kG
	}
	jI = eC
kH:
	CF = m.G1
	if CF == 0 {
		goto kI
	}
	jJ = eD
kJ:
	CH = m.G1
	if base.B2i32(CH == 0)|base.B2i32(jH == 1) != 0 {
		goto kK
	}
kL:
	CK = m.G1
	if CK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	CU = m.G1
	if CU == 1 {
		i = bC
		j = em
		k = c
		l = en
		n = eo
		o = ep
		p = eq
		q = er
		r = es
		s = cw
		t = c5
		u = P
		v = et
		w = d
		x = eu
		y = e
		z = ev
		A = O
		B = Q
		C = ew
		D = ex
		E = ey
		F = ez
		G = f
		H = eA
		I = eB
		J = 46
		goto a
	}
	goto eP
kA:
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp - 8
	Cq = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(Cq)))
	Cr = *(*int32)(unsafe.Add(a, uint32(pu)))
	Cs = *(*int32)(unsafe.Add(a, uint32(pu)+4))
	eC = Cr
	eD = Cs
	goto kB
U:
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = pC
	CN = m.G2
	CO = m.G2
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CN))) = CP + 4
	CQ = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(CQ)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pA
	*(*int32)(unsafe.Add(a, uint32(pD)+4)) = pB
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT + 8
	goto p
kC:
	Cu = m.G2
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	*(*int32)(unsafe.Add(a, uint32(Cu))) = Cw - 4
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	jH = Cz
	goto kD
kE:
	pv = CA
	goto kF
kG:
	CB = m.G1
	pw = 0
	if base.B2i32(CB == pw)|base.B2i32(jH == pw) != 0 {
		goto kM
	}
	py = eC
kN:
	CE = m.G1
	if CE == 0 {
		goto p
	}
	jI = py
	goto kH
kM:
	px = 0
	m.StepsLeft = b - 1
	CC = Fn1971(m, eC, px)
	a = m.M
	b = m.StepsLeft
	CD = m.G1
	if CD == 1 {
		pA = eC
		pB = eD
		pC = px
		goto U
	}
	py = CC
	goto kN
kI:
	CG = *(*int32)(unsafe.Add(a, uint32(eD+68)))
	jJ = CG & 16777215
	goto kJ
kK:
	m.StepsLeft = b - 1
	CI = Fn1971(m, jI, jJ)
	a = m.M
	b = m.StepsLeft
	pz = 1
	CJ = m.G1
	if CJ == pz {
		pA = jI
		pB = jJ
		pC = pz
		goto U
	}
	goto kL
eQ:
	pE = c
	goto eR
eS:
	m.G0 = K + 1104
	m.StepsLeft = b
	return cx
eU:
	if dv == 0 {
		goto q
	}
	p3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if p3 != 0 {
		goto kO
	}
	m.StepsLeft = b - 1
	Fn7301(m, dv)
	a = m.M
	b = m.StepsLeft
q:
	CY = *(*int32)(unsafe.Add(a, uint32(jK+4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = CY
	CZ = *(*int32)(unsafe.Add(a, _consts[16]))
	jN = CZ
	goto eV
kO:
	p4 = *(*int32)(unsafe.Add(a, uint32(p3+552)))
	m.StepsLeft = b - 1
	eE = Fn7305(m, dv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, dv)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		goto q
	}
	p5 = p4 + 4
	jL = *(*int32)(unsafe.Add(a, uint32(p5)))
	if uint32(jL) < uint32(eE) {
		goto kP
	}
	p6 = eE
kQ:
	*(*int32)(unsafe.Add(a, uint32(p5))) = jL - p6
	p7 = p4 + 632
	jM = *(*int32)(unsafe.Add(a, uint32(p7)))
	if uint32(jM) < uint32(eE) {
		goto kR
	}
	p8 = eE
kS:
	*(*int32)(unsafe.Add(a, uint32(p7))) = jM - p8
	goto q
kP:
	p6 = jL
	goto kQ
kR:
	p8 = jM
	goto kS
eW:
	m.StepsLeft = b - 1
	Fn2311(m, jN, 16804323, K)
	a = m.M
	b = m.StepsLeft
	C1 = m.G1
	if C1 == 1 {
		i = jN
		j = pG
		k = pH
		l = pI
		n = pJ
		o = pK
		p = pL
		q = pM
		r = dv
		s = pN
		t = pO
		u = pP
		v = pQ
		w = jK
		x = pR
		y = pS
		z = pT
		A = pU
		B = pV
		C = pW
		D = pX
		E = pY
		F = pZ
		G = p0
		H = p1
		I = p2
		J = 47
		goto a
	}
	goto eX
eY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, g0, g1, g2, g3, g4, P, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, v, R, eh, w, ae, cX, cY, O, x, D, ei int32
	var E, y, z, hj, hk, hl, hm, hn, ho, hp, d, hq, ej, ek, cZ, an int32
	var hr, el, hs, ht, c, hu, em, aD, bk, hv, ao, hw, aE, hx, hy, hz int32
	var en, hA, c0, hB, c1, hC, hD, hE, c2, hF, c3, hG, hH, hI, eo, bl int32
	var hJ, hK, bm, hL, ep, Z, bn, hM, eq, hN, er, es, bo, hO, hP, hQ int32
	var bp, hR, et, bq, br, hS, c4, eu, ev, aF, ap, aq, hT, hU, hV, hW int32
	var c5, hX, c6, hY, hZ, h0, c7, h1, c8, h2, h3, h4, ew, aS, ar, aj int32
	var h5, h6, aT, ex, h7, bs, h8, h9, ia, ib, ic, bt, id, ie, ig, ih int32
	var aU, ey, ez, eA, ii, ij, ik, il, im, in, io, c9, ip, iq, eB, ir int32
	var bu, bv, da, is, eC, it, iu, as, iv, db, iw, dc, ix, iy, eD, iz int32
	var iA, iB, iC, eE, eF, eG, iD, iE, iF, iG, iH, iI, bw, iJ, iK, iL int32
	var eH, iM, B, iN, iO, iP, bx, by, iQ, iR, iS, eI, iT, eJ, iU, iV int32
	var bz, aa, bA, iW, iX, iY, eK, iZ, i0, i1, bB, bC, i2, i3, i4, eL int32
	var i5, i6, eM, i7, bD, bE, i8, i9, ja, eN, jb, eO, jc, jd, bF, bG int32
	var at, je, jf, jg, eP, jh, ji, jj, bH, T, jk, jl, jm, eQ, jn, jo int32
	var jp, bI, bJ, jq, jr, js, eR, jt, ju, eS, jv, bK, au, jw, jx, jy int32
	var dd, jz, jA, af, jB, jC, jD, bL, jE, eT, eU, eV, bM, jF, de, jG int32
	var jH, jI, jJ, jK, df, jL, jM, eW, eX, jN, jO, jP, jQ, jR, jS, jT int32
	var dg, jU, eY, jV, jW, bN, dh, jX, eZ, jY, jZ, U, j0, j1, j2, e0 int32
	var j3, j4, e1, e2, e3, j5, e4, j6, e5, e6, j7, j8, j9, ka, kb, kc int32
	var di, kd, ke, kf, dj, kg, dk, kh, e7, e8, ki, e9, dl, av, kj, bO int32
	var kk, aV, dm, aW, kl, fa, fb, fc, fd, fe, dn, do, dp, km, dq, kn int32
	var ko, kp, kq, kr, bP, ks, kt, ku, kv, ab, ak, ff, fg, kw, kx, ky int32
	var kz, kA, kB, kC, aX, kD, kE, dr, bQ, bR, kF, fh, fi, fj, ds, kG int32
	var fk, kH, kI, dt, kJ, ag, bS, kK, aY, kL, kM, bT, kN, du, kO, kP int32
	var dv, kQ, aw, kR, kS, kT, dw, kU, kV, kW, fl, dx, kX, bU, bV, bW int32
	var bX, kY, kZ, k0, k1, k2, k3, bY, k4, k5, k6, fm, k7, fn, fo, aG int32
	var aH, X, k8, k9, fp, fq, la, fr, lb, fs, lc, aZ, a0, dy, bZ, ld int32
	var le, lf, ft, lg, lh, fu, li, b0, aI, lj, lk, ll, fv, lm, ln, a1 int32
	var lo, lp, lq, b1, lr, ls, lt, fw, lu, F, C, fx, aJ, a2, aK, aL int32
	var aM, lv, lw, fy, b2, lx, fz, b3, I, ly, b4, lz, lA, lB, lC, lD int32
	var b5, lE, lF, lG, lH, a3, fA, fB, fC, lI, lJ, lK, lL, lM, lN, lO int32
	var dz, lP, lQ, fD, lR, b6, b7, dA, lS, fE, lT, lU, ax, lV, dB, lW int32
	var dC, lX, lY, fF, lZ, l2, l3, l4, fG, fH, fI, l5, l6, l7, l8, l9 int32
	var ma, b8, mb, mc, md, fJ, me, A, mf, fK, fL, G, fM, J, N, fN int32
	var fO, K, V, L, mg, fP, mh, mi, fQ, fR, mj, u, b9, mk, ml, ca int32
	var mm, mn, mo, fS, fT, mp, mq, cb, mr, ms, cc, mt, mu, mv, fU, fV int32
	var mw, mx, cd, my, mz, ce, mA, mB, mC, fW, fX, mD, mE, cf, mF, mG int32
	var fY, cg, mH, mI, mJ, fZ, f0, mK, mL, ch, mM, mN, ci, mO, mP, mQ int32
	var f1, f2, mR, mS, cj, mT, mU, ck, mV, mW, mX, f3, f4, mY, mZ, cl int32
	var m0, m1, cm, m2, m3, m4, f5, f6, m5, m6, cn, m7, m8, f7, co, m9 int32
	var na, nb, f8, f9, nc, nd, a4, ne, nf, ng, nh, cp, ni, ga, gb, dD int32
	var nj, dE, nk, nl, nm, nn, no, dF, np, nq, gc, gd, nr, ns, nt, nu int32
	var nv, nw, nx, dG, ny, ge, nz, nA, cq, dH, nB, gf, nC, nD, W, nE int32
	var nF, nG, gg, nH, nI, gh, gi, gj, nJ, gk, nK, gl, gm, nL, nM, nN int32
	var nO, nP, nQ, dI, nR, nS, nT, dJ, nU, dK, nV, gn, nW, gp, ay, nX int32
	var cr, nY, dL, dM, dN, gq, gr, gs, dO, nZ, dP, n0, n1, n2, n3, n4 int32
	var cs, n5, n6, n7, n8, ac, al, gt, gu, n9, oa, ob, oc, od, oe, of int32
	var a5, og, oh, dQ, ct, cu, oi, gv, gw, gx, dR, oj, gy, ok, ol, dS int32
	var om, ah, cv, on, a6, oo, op, cw, oq, dT, or, os, dU, ot, az, ou int32
	var ov, ow, dV, ox, oy, oz, gz, dW, oA, cx, cy, cz, cA, oB, oC, oD int32
	var oE, oF, oG, cB, oH, oI, oJ, gA, oK, gB, gC, Y, oL, oM, gD, gE int32
	var oN, gF, gG, oO, a7, a8, cC, dX, oP, oQ, oR, gH, gI, aN, oS, oT int32
	var cD, oU, oV, gJ, cE, oW, oX, oY, gK, gL, oZ, o0, a9, o1, gM, o2 int32
	var o3, o4, cF, o5, o6, o7, gN, dY, dZ, o8, aA, d0, gO, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, o9, pa, gP, ba, gQ, bb, gR, gS, ea, eb int32
	var cG, pb, pc, pd, cH, ai, cI, cJ, bc, cK, cL, cM, cN, cO, cP, cQ int32
	var pe, pf, gT, bd, gU, be, gV, gW, gX, ec, ed, pg, ph, pi, cR, pj int32
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, pk, pl int32
	var pm, pn, po, pp, Q, pq, pr, ps int32
	var pt, H, pu, cS, pv, bf, cT, bg, pw, aB, gY, aO, ee, am, aP, ad int64
	var px, cU, py, bh, cV, bi, pz, aC, gZ, aQ, ef, bj, aR, eg, cW, t int64
	_, _ = iy, lY
	S = 0
	g0 = m.G1
	if g0 == 2 {
		goto K
	}
	v = l0
	R = l1
	eh = S
	w = S
	ae = S
	cX = S
	cY = S
	O = S
	x = S
	D = S
	ei = S
	E = S
	y = S
	z = S
	H = 0
L:
	hj = m.G1
	if hj == 2 {
		goto M
	}
	d = S
N:
	hq = m.G1
	if hq == 0 {
		goto O
	}
	cZ = eh
	an = ei
P:
	hr = m.G1
	el = 0
	if base.B2i32(hr == el)|base.B2i32(d == el) != 0 {
		goto Q
	}
	c = cY
R:
	hu = m.G1
	if hu == 0 {
		goto S
	}
	aD = cZ
	bk = cX
T:
	hv = m.G1
	if hv == 0 {
		goto U
	}
	ao = bk
V:
	hw = m.G1
	if hw == 0 {
		goto W
	}
	aE = aD
X:
	hx = m.G1
	if hx == 0 {
		goto Y
	}
Z:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
	c0 = aE
ab:
	hB = m.G1
	if hB == 0 {
		bl = c0
		goto i
	}
	c1 = c0
ac:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(d == 2) != 0 {
		goto ad
	}
	c2 = c1
ae:
	hF = m.G1
	if hF == 0 {
		bl = c2
		goto i
	}
	c3 = c2
af:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(d == 3) != 0 {
		goto ag
	}
	eo = c3
ah:
	bl = eo
i:
	hJ = m.G1
	if hJ == 0 {
		goto ai
	}
	bm = bl
aj:
	hL = m.G1
	if hL == 0 {
		goto ak
	}
	Z = bm
	bn = ao
al:
	hM = m.G1
	if hM == 0 {
		goto am
	}
	bo = bn
an:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	bp = Z
ap:
	hR = m.G1
	if bp != 0 {
		goto aq
	}
	et = 1
ar:
	if et == 0 {
		aS = bp
		ar = ae
		aj = bo
		goto b
	}
	bq = bp
	br = bo
j:
	hS = m.G1
	if hS == 0 {
		goto as
	}
	aF = bq
	ap = ae
	aq = br
at:
	hT = m.G1
	if hT == 0 {
		goto au
	}
av:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 5) != 0 {
		goto aw
	}
	c5 = aF
ax:
	hX = m.G1
	if hX == 0 {
		aS = c5
		ar = ap
		aj = aq
		goto b
	}
	c6 = c5
ay:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(d == 6) != 0 {
		goto az
	}
	c7 = c6
aA:
	h1 = m.G1
	if h1 == 0 {
		aS = c7
		ar = ap
		aj = aq
		goto b
	}
	c8 = c7
aB:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
	ew = c8
aD:
	aS = ew
	ar = ap
	aj = aq
b:
	h5 = m.G1
	h6 = m.G1
	if h6 != 0 {
		goto aE
	}
	aT = base.B2i32(R != 2)
aF:
	if aT != 0 {
		goto aG
	}
	ex = 1
aH:
	if ex != 0 {
		goto aI
	}
	F = v
	C = R
	fx = aT
	aJ = ar
	a2 = aj
	aK = O
	aL = D
	aM = E
	aP = H
aJ:
	lv = m.G1
	if lv == 0 {
		goto aK
	}
	b3 = fx
	I = a2
aL:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(d == 24) != 0 {
		goto aM
	}
	A = aJ
aN:
	mf = m.G1
	if mf == 0 {
		goto aO
	}
	fL = aK
	G = aL
	fM = aM
	J = y
	N = z
aP:
	fN = b3
	fO = w
	K = fL
	V = x
	L = fM
	ad = aP
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = m.G1
	if mg == 0 {
		goto aR
	}
	u = fN
	b9 = fO
aS:
	mk = m.G1
	if mk == 0 {
		goto aT
	}
	ca = b9
aU:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(d == 25) != 0 {
		goto aV
	}
	fS = ca
aW:
	fT = fS
aX:
	mp = m.G1
	if mp == 0 {
		goto aY
	}
	cb = fT
aZ:
	mr = m.G1
	if mr == 0 {
		goto a0
	}
	cc = cb
a1:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 26) != 0 {
		goto a2
	}
	fU = cc
a3:
	fV = fU
a4:
	mw = m.G1
	if mw == 0 {
		goto a5
	}
	cd = fV
a6:
	my = m.G1
	if my == 0 {
		goto a7
	}
	ce = cd
a8:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(d == 27) != 0 {
		goto a9
	}
	fW = ce
ba:
	fX = fW
bb:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	cf = fX
bd:
	mF = m.G1
	if mF == 0 {
		goto be
	}
	cg = cf
bf:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(d == 28) != 0 {
		goto bg
	}
	fZ = cg
bh:
	f0 = fZ
bi:
	mK = m.G1
	if mK == 0 {
		goto bj
	}
	ch = f0
bk:
	mM = m.G1
	if mM == 0 {
		goto bl
	}
	ci = ch
bm:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 29) != 0 {
		goto bn
	}
	f1 = ci
bo:
	f2 = f1
bp:
	mR = m.G1
	if mR == 0 {
		goto bq
	}
	cj = f2
br:
	mT = m.G1
	if mT == 0 {
		goto bs
	}
	ck = cj
bt:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 30) != 0 {
		goto bu
	}
	f3 = ck
bv:
	f4 = f3
bw:
	mY = m.G1
	if mY == 0 {
		goto bx
	}
	cl = f4
by:
	m0 = m.G1
	if m0 == 0 {
		goto bz
	}
	cm = cl
bA:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(d == 31) != 0 {
		goto bB
	}
	f5 = cm
bC:
	f6 = f5
bD:
	m5 = m.G1
	if m5 == 0 {
		goto bE
	}
	cn = f6
bF:
	m7 = m.G1
	if m7 == 0 {
		goto bG
	}
	co = cn
bH:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(d == 32) != 0 {
		goto bI
	}
	f8 = co
bJ:
	f9 = f8
bK:
	nc = m.G1
	if nc == 0 {
		goto bL
	}
	a4 = f9
bM:
	ne = m.G1
	if ne == 0 {
		goto bN
	}
	cU = ad
bO:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(d == 33) != 0 {
		goto bP
	}
	bh = cU
bQ:
	nh = m.G1
	if nh != 0 {
		goto bR
	}
	cp = base.B2i32(bh&1 == 0)
bS:
	ni = m.G1
	if ni == 0 {
		goto bT
	}
	dD = cp
	bi = bh
bU:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(d == 34) != 0 {
		goto bV
	}
	dK = dD
bW:
	nV = m.G1
	if nV == 0 {
		ay = dK
		bj = bi
		goto s
	}
	gn = dK
	ef = bi
bX:
	nW = m.G1
	if nW != 0 {
		goto bY
	}
	gp = base.I32_wrap_i64(ef)
bZ:
	ay = gp
	bj = ef
s:
	nX = m.G1
	if nX != 0 {
		goto b0
	}
	cr = base.B2i32(ay&1 == 0)
b1:
	nY = m.G1
	if nY == 0 {
		goto b2
	}
	dO = cr
b3:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(d == 35) != 0 {
		goto b4
	}
	gB = ay
b5:
	gC = dO
	Y = gB
b6:
	oL = m.G1
	if oL == 0 {
		goto b7
	}
	cC = Y
	dX = gC
b8:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 36) != 0 {
		goto b9
	}
	gH = cC
ca:
	gI = gH
	aN = dX
	aR = bj
cb:
	oS = m.G1
	if oS == 0 {
		goto cc
	}
	cD = gI
cd:
	oU = m.G1
	if oU == 0 {
		goto ce
	}
	cE = cD
cf:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(d == 37) != 0 {
		goto cg
	}
	gK = cE
ch:
	gL = gK
ci:
	oZ = m.G1
	if oZ == 0 {
		goto cj
	}
	a9 = gL
ck:
	o1 = m.G1
	if a9 != 0 {
		goto cl
	}
	gM = 1
cm:
	if gM != 0 {
		goto cn
	}
	dY = u
	dZ = a9
co:
	o8 = m.G1
	if o8 == 0 {
		goto cp
	}
	aA = F
	d0 = C
	gO = dY
	d1 = dZ
	d2 = A
	d3 = I
	d4 = K
	d5 = aN
	d6 = G
	d7 = L
	d8 = J
	d9 = N
	eg = aR
cq:
	o9 = m.G1
	if o9 == 0 {
		goto cr
	}
	eb = aA
	cG = gO
cs:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(d == 40) != 0 {
		goto ct
	}
cu:
	pd = m.G1
	if pd == 0 {
		goto cv
	}
	cH = eb
	ai = d0
	cI = cG
	cJ = d1
	bc = d2
	cK = d3
	cL = d4
	cM = d5
	cN = d6
	cO = d7
	cP = d8
	cQ = d9
	cW = eg
k:
	pe = m.G1
	if pe == 0 {
		goto cw
	}
	ec = cH
	ed = cI
cx:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(d == 41) != 0 {
		goto cy
	}
cz:
	pi = m.G1
	if pi == 0 {
		goto cA
	}
	cR = bc
l:
	pj = m.G1
	if pj == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + -64
	g4 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(P)))
	g6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	pt = *(*int64)(unsafe.Add(a, uint32(P)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(P)+32))
	hb = *(*int32)(unsafe.Add(a, uint32(P)+36))
	hc = *(*int32)(unsafe.Add(a, uint32(P)+40))
	hd = *(*int32)(unsafe.Add(a, uint32(P)+44))
	he = *(*int32)(unsafe.Add(a, uint32(P)+48))
	hf = *(*int32)(unsafe.Add(a, uint32(P)+52))
	hg = *(*int32)(unsafe.Add(a, uint32(P)+56))
	hh = *(*int32)(unsafe.Add(a, uint32(P)+60))
	hi = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = g5
	R = hi
	eh = g6
	w = g7
	ae = g9
	cX = g8
	cY = ha
	O = hb
	x = hc
	D = hd
	ei = he
	E = hf
	y = hg
	z = hh
	H = pt
	goto L
a:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = s
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = r
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - -64
	m.StepsLeft = b
	return 0
M:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	d = hp
	goto N
O:
	ej = m.G0
	ek = ej - 32
	m.G0 = ek
	cZ = ej
	an = ek
	goto P
Q:
	m.StepsLeft = b - 1
	hs = Fn2338(m, v, 17937184)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		e = v
		f = R
		g = cZ
		h = w
		i = ae
		j = cX
		k = cY
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 0
		goto a
	}
	c = hs
	goto R
S:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+28))))
	aD = em
	bk = base.B2i32(em&14336 == 6144)
	goto T
U:
	if bk != 0 {
		aA = v
		d0 = R
		gO = aD
		d1 = w
		d2 = ae
		d3 = bk
		d4 = O
		d5 = x
		d6 = D
		d7 = E
		d8 = y
		d9 = z
		eg = H
		goto cq
	}
	ao = aD & 16384
	goto V
W:
	if ao != 0 {
		bl = aD
		goto i
	}
	aE = int32(uint32(aD)>>11)&7 - 1
	goto X
Y:
	switch aE {
	case 0:
	case 1:
		c1 = aE
		goto ac
	default:
		c3 = aE
		goto af
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	hz = Fn5801(m, v)
	a = m.M
	b = m.StepsLeft
	en = 1
	hA = m.G1
	if hA == en {
		e = v
		f = R
		g = aE
		h = w
		i = ae
		j = ao
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = en
		goto a
	}
	c0 = hz
	goto ab
ad:
	m.StepsLeft = b - 1
	hD = Fn5819(m, v)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		e = v
		f = R
		g = c1
		h = w
		i = ae
		j = ao
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 2
		goto a
	}
	c2 = hD
	goto ae
ag:
	m.StepsLeft = b - 1
	hH = Fn5820(m, v)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		e = v
		f = R
		g = c3
		h = w
		i = ae
		j = ao
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 3
		goto a
	}
	eo = hH
	goto ah
ai:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(c+24))))
	bm = hK & 511
	goto aj
ak:
	if bm != 0 {
		aS = bm
		ar = ae
		aj = ao
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Z = ep
	bn = base.B2i32(ep == 2)
	goto al
am:
	if bn != 0 {
		bq = Z
		br = bn
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, _consts[99]))
	hN = base.B2i32(eq == Z)
	if eq == Z {
		bq = Z
		br = hN
		goto j
	}
	er = *(*int32)(unsafe.Add(a, _consts[100]))
	es = base.B2i32(er == Z)
	if er == Z {
		bq = Z
		br = es
		goto j
	}
	bo = es
	goto an
ao:
	m.StepsLeft = b - 1
	hP = Fn5880(m, Z, v)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		e = v
		f = R
		g = Z
		h = w
		i = ae
		j = bo
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 4
		goto a
	}
	bp = hP
	goto ap
aq:
	et = hR
	goto ar
as:
	c4 = c + 28
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	ev = eu & 49151
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(ev)
	aF = int32(uint32(eu)>>11)&7 - 1
	ap = ev
	aq = c4
	goto at
au:
	switch aF {
	case 0:
	case 1:
		c6 = aF
		goto ay
	default:
		c8 = aF
		goto aB
	}
	goto av
aw:
	m.StepsLeft = b - 1
	hV = Fn5801(m, v)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		e = v
		f = R
		g = aF
		h = w
		i = ap
		j = aq
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 5
		goto a
	}
	c5 = hV
	goto ax
az:
	m.StepsLeft = b - 1
	hZ = Fn5819(m, v)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		e = v
		f = R
		g = c6
		h = w
		i = ap
		j = aq
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 6
		goto a
	}
	c7 = hZ
	goto aA
aC:
	m.StepsLeft = b - 1
	h3 = Fn5820(m, v)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		e = v
		f = R
		g = c8
		h = w
		i = ap
		j = aq
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 7
		goto a
	}
	ew = h3
	goto aD
aE:
	aT = aS
	goto aF
aG:
	ex = h5
	goto aH
aI:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(d == 8) != 0 {
		goto cC
	}
	B = ar
cD:
	iN = m.G1
	if iN == 0 {
		goto cE
	}
	bx = R
	by = aT
cF:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 9) != 0 {
		goto cG
	}
	eI = bx
cH:
	iT = m.G1
	if iT == 0 {
		goto cI
	}
	bz = eI
	aa = by
	bA = aj
cJ:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 10) != 0 {
		goto cK
	}
	eK = bz
cL:
	iZ = m.G1
	if iZ == 0 {
		goto cM
	}
	bB = eK
	bC = bA
cN:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 11) != 0 {
		goto cO
	}
	eL = bB
cP:
	i5 = m.G1
	if i5 == 0 {
		goto cQ
	}
	bD = eL
	bE = bC
cR:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 12) != 0 {
		goto cS
	}
	eN = bD
cT:
	jb = m.G1
	if jb == 0 {
		goto cU
	}
	bF = eN
	bG = bE
	at = O
cV:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(d == 13) != 0 {
		goto cW
	}
	eP = bF
cX:
	jh = m.G1
	if jh == 0 {
		goto cY
	}
	bH = eP
	T = bG
cZ:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 14) != 0 {
		goto c0
	}
	eQ = bH
c1:
	jn = m.G1
	if jn == 0 {
		goto c2
	}
	bI = eQ
	bJ = aa
c3:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(d == 15) != 0 {
		goto c4
	}
	eR = bI
c5:
	jt = m.G1
	if jt == 0 {
		goto c6
	}
	bK = eR
	au = bJ
c7:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 16) != 0 {
		goto c8
	}
	dd = bK
c9:
	jz = m.G1
	if jz == 0 {
		goto da
	}
	af = at
	cS = H
db:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 17) != 0 {
		goto dc
	}
	bf = cS
dd:
	jD = m.G1
	if jD != 0 {
		goto de
	}
	bL = base.B2i32(bf&1 == 0)
df:
	jE = m.G1
	if jE == 0 {
		goto dg
	}
	bM = bL
	bg = bf
dh:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 18) != 0 {
		goto di
	}
	dk = au
dj:
	kh = m.G1
	if kh == 0 {
		dl = bM
		av = dk
		am = bg
		goto t
	}
	e7 = bM
	e8 = dk
	ee = bg
dk:
	ki = m.G1
	if ki != 0 {
		goto dl
	}
	e9 = base.I32_wrap_i64(ee)
dm:
	dl = e7
	av = e9
	am = ee
t:
	kj = m.G1
	if kj != 0 {
		goto dn
	}
	bO = base.B2i32(av&1 == 0)
do:
	kk = m.G1
	if kk == 0 {
		goto dp
	}
	dn = bO
	do = D
	dp = E
dq:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(d == 19) != 0 {
		goto dr
	}
	fn = av
ds:
	fo = dn
	aG = do
	aH = dp
	X = fn
dt:
	k8 = m.G1
	if k8 == 0 {
		goto du
	}
	dy = fo
	bZ = X
dv:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(d == 20) != 0 {
		goto dw
	}
	ft = dy
dx:
	lg = m.G1
	if lg == 0 {
		goto dy
	}
	b0 = ft
	aI = bZ
dz:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 21) != 0 {
		goto dA
	}
	fv = b0
dB:
	lm = m.G1
	if lm == 0 {
		goto dC
	}
	a1 = fv
dD:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(d == 22) != 0 {
		goto dE
	}
	b1 = v
dF:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 23) != 0 {
		goto dG
	}
	fw = b1
dH:
	lu = m.G1
	if lu == 0 {
		cR = B
		goto l
	}
	F = fw
	C = a1
	fx = aI
	aJ = B
	a2 = T
	aK = af
	aL = aG
	aM = aH
	aP = am
	goto aJ
cC:
	bs = 0
	h8 = m.G1
	if h8 == 2 {
		goto dI
	}
	aU = 11
	ey = bs
	ez = bs
	eA = bs
dJ:
	ii = m.G1
	if ii == 2 {
		goto dK
	}
	c9 = bs
dL:
	ip = m.G1
	if ip == 0 {
		goto dM
	}
	bu = ey
	bv = ez
	da = eA
dN:
	is = m.G1
	eC = 0
	if base.B2i32(is == eC)|base.B2i32(c9 == eC) != 0 {
		goto dO
	}
	as = bu
dP:
	iv = m.G1
	if iv == 0 {
		goto dQ
	}
	db = bv
dR:
	iw = m.G1
	if iw == 0 {
		goto dS
	}
	dc = db
dT:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(c9 == 1) != 0 {
		goto dU
	}
dV:
	iA = m.G1
	if iA == 0 {
		goto dW
	}
u:
	iC = m.G1
	if iC == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iM = m.G1
	if iM == 1 {
		e = v
		f = R
		g = aT
		h = w
		i = ar
		j = aj
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 8
		goto a
	}
	B = eH
	goto cD
dI:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 16
	ic = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	ie = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	aU = id
	ey = ih
	ez = ie
	eA = ig
	goto dJ
w:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = eG
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aU
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = da
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 16
	eH = 0
	goto v
dK:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	c9 = io
	goto dL
dM:
	iq = *(*int32)(unsafe.Add(a, _consts[0]))
	if 4 < uint32(aU) {
		goto dY
	}
	eB = 48
dZ:
	ir = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = ir
	bv = iq
	da = eB
	goto dN
dY:
	eB = 44
	goto dZ
dO:
	m.StepsLeft = b - 1
	it = Fn2662(m, bu, bv, 8, da)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		eE = bu
		eF = bv
		eG = 0
		goto w
	}
	as = it
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(as+8))) = 2
	db = base.B2i32(uint32(aU) < 5)
	goto dR
dS:
	if db != 0 {
		goto u
	}
	dc = as + 12
	goto dT
dU:
	m.StepsLeft = b - 1
	iy = Fn5172(m, dc, 17839016, aU)
	a = m.M
	b = m.StepsLeft
	eD = 1
	iz = m.G1
	if iz == eD {
		eE = as
		eF = dc
		eG = eD
		goto w
	}
	goto dV
dW:
	iB = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = iB | 32768
	goto u
dX:
	eH = as
	goto v
cE:
	iO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iP = *(*int32)(unsafe.Add(a, _consts[101]))
	bx = iP
	by = iO
	goto cF
cG:
	m.StepsLeft = b - 1
	iR = Fn2883(m, B, bx, by)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		e = v
		f = bx
		g = by
		h = w
		i = B
		j = aj
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 9
		goto a
	}
	eI = iR
	goto cH
cI:
	eJ = c + 24
	iU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	iV = *(*int32)(unsafe.Add(a, _consts[102]))
	bz = iV
	aa = eJ
	bA = int32(uint32(iU)>>8)&30 | 1
	goto cJ
cK:
	m.StepsLeft = b - 1
	iX = Fn2883(m, B, bz, bA)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e = v
		f = bz
		g = aa
		h = w
		i = B
		j = bA
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 10
		goto a
	}
	eK = iX
	goto cL
cM:
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	i1 = *(*int32)(unsafe.Add(a, _consts[103]))
	bB = i1
	bC = int32(uint32(i0)>>12)&62 | 1
	goto cN
cO:
	m.StepsLeft = b - 1
	i3 = Fn2883(m, B, bB, bC)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = v
		f = bB
		g = aa
		h = w
		i = B
		j = bC
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 11
		goto a
	}
	eL = i3
	goto cP
cQ:
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	eM = 1
	i7 = *(*int32)(unsafe.Add(a, _consts[104]))
	bD = i7
	bE = i6<<(uint(eM)%32)&1022 | eM
	goto cR
cS:
	m.StepsLeft = b - 1
	i9 = Fn2883(m, B, bD, bE)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		e = v
		f = bD
		g = aa
		h = w
		i = B
		j = bE
		k = c
		l = O
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 12
		goto a
	}
	eN = i9
	goto cT
cU:
	eO = c + 28
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	jd = *(*int32)(unsafe.Add(a, _consts[105]))
	bF = jd
	bG = int32(uint32(jc)>>5)&14 | 1
	at = eO
	goto cV
cW:
	m.StepsLeft = b - 1
	jf = Fn2883(m, B, bF, bG)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		e = v
		f = bF
		g = aa
		h = w
		i = B
		j = bG
		k = c
		l = at
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 13
		goto a
	}
	eP = jf
	goto cX
cY:
	ji = *(*int32)(unsafe.Add(a, uint32(aa)))
	jj = *(*int32)(unsafe.Add(a, _consts[106]))
	bH = jj
	T = int32(uint32(ji)>>17)&62 | 1
	goto cZ
c0:
	m.StepsLeft = b - 1
	jl = Fn2883(m, B, bH, T)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		e = v
		f = bH
		g = aa
		h = w
		i = B
		j = T
		k = c
		l = at
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 14
		goto a
	}
	eQ = jl
	goto c1
c2:
	jo = *(*int32)(unsafe.Add(a, uint32(aa)))
	jp = *(*int32)(unsafe.Add(a, _consts[107]))
	bI = jp
	bJ = int32(uint32(jo)>>22)&126 | 1
	goto c3
c4:
	m.StepsLeft = b - 1
	jr = Fn2883(m, B, bI, bJ)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		e = v
		f = bI
		g = bJ
		h = w
		i = B
		j = T
		k = c
		l = at
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 15
		goto a
	}
	eR = jr
	goto c5
c6:
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	eS = 1
	jv = *(*int32)(unsafe.Add(a, _consts[108]))
	bK = jv
	au = ju<<(uint(eS)%32)&126 | eS
	goto c7
c8:
	m.StepsLeft = b - 1
	jx = Fn2883(m, B, bK, au)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		e = v
		f = bK
		g = au
		h = w
		i = B
		j = T
		k = c
		l = at
		n = x
		o = D
		p = E
		q = y
		r = z
		t = H
		s = 16
		goto a
	}
	dd = jx
	goto c9
da:
	jA = *(*int32)(unsafe.Add(a, _consts[109]))
	pu = *(*int64)(unsafe.Add(a, uint32(c)))
	af = jA
	cS = pu
	goto db
dc:
	m.StepsLeft = b - 1
	pv = Fn5882(m, cS)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		e = v
		f = dd
		g = au
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = D
		p = E
		q = y
		r = z
		t = cS
		s = 17
		goto a
	}
	bf = pv
	goto dd
de:
	bL = dd
	goto df
dg:
	if bL != 0 {
		e7 = bL
		e8 = au
		ee = bf
		goto dk
	}
	cT = bf >> 1
	eT = base.B2i32(2147483647 < uint64(cT+1073741824))
	if eT != 0 {
		bM = eT
		bg = cT
		goto dh
	}
	eU = 1
	eV = base.I32_wrap_i64(cT) << (uint(eU) % 32)
	dl = eV
	av = eV | eU
	am = cT
	goto t
di:
	de = 0
	jG = m.G1
	if jG == 2 {
		goto d0
	}
	aB = bg
	eW = de
	eX = de
d1:
	jN = m.G1
	if jN == 2 {
		goto d2
	}
	dg = de
d3:
	jU = m.G1
	if jU == 0 {
		goto d4
	}
	bN = eW
	dh = eX
d5:
	jX = m.G1
	eZ = 0
	if base.B2i32(jX == eZ)|base.B2i32(dg == eZ) != 0 {
		goto d6
	}
	U = bN
d7:
	j0 = m.G1
	if j0 == 0 {
		goto d8
	}
d9:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(dg == 1) != 0 {
		goto ea
	}
eb:
	j4 = m.G1
	if j4 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kg = m.G1
	if kg == 1 {
		e = v
		f = bM
		g = au
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = D
		p = E
		q = y
		r = z
		t = bg
		s = 18
		goto a
	}
	dk = dj
	goto dj
d0:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 16
	jK = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(jK)))
	pw = *(*int64)(unsafe.Add(a, uint32(df)))
	jL = *(*int32)(unsafe.Add(a, uint32(df)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aB = pw
	eW = jM
	eX = jL
	goto d1
x:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = e6
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int64)(unsafe.Add(a, uint32(di))) = aB
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = dh
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 16
	dj = 0
	goto m
d2:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dg = jT
	goto d3
d4:
	if !(uint64(aB+1073741824) <= 2147483647) {
		jV = *(*int32)(unsafe.Add(a, _consts[98]))
		jW = *(*int32)(unsafe.Add(a, _consts[1]))
		bN = jW
		dh = jV
		goto d5
	}
	eY = 1
	dj = base.I32_wrap_i64(aB)<<(uint(eY)%32) | eY
	goto m
d6:
	m.StepsLeft = b - 1
	jY = Fn2662(m, bN, dh, 10, 20)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		e5 = bN
		e6 = 0
		goto x
	}
	U = jY
	goto d7
d8:
	j1 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j1&-253953 | 90112
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn6011(m, U)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	j3 = m.G1
	if j3 == e0 {
		e5 = U
		e6 = e0
		goto x
	}
	goto eb
ec:
	gY = aB >> 63
	aO = gY ^ aB - gY
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if e1&16384 != 0 {
		goto ed
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int64)(unsafe.Add(a, uint32(j5))) = aO
	if 4294967296 <= uint64(aO) {
		goto ee
	}
	e4 = base.B2i32(base.I32_wrap_i64(aO) != 0)
ef:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = e4
eg:
	if aB < 0 {
		goto eh
	}
ei:
	dj = U
	goto m
ed:
	*(*int64)(unsafe.Add(a, uint32(U+8))) = aO
	if base.I32_wrap_i64(aO) != 0 {
		goto ej
	}
	e2 = 0
ek:
	if 4294967296 <= uint64(aO) {
		goto el
	}
	e3 = e2
em:
	*(*int32)(unsafe.Add(a, uint32(U))) = e1&-229377 | e3
	goto eg
ej:
	e2 = 32768
	goto ek
el:
	e3 = 65536
	goto em
ee:
	e4 = 2
	goto ef
eh:
	j6 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j6 & -8193
	goto ei
dl:
	e9 = e8
	goto dm
dn:
	bO = dl
	goto do
dp:
	if bO != 0 {
		fc = bO
		fd = D
		fe = E
		goto y
	}
	aV = av >> 1
	dm = 1000000000
	aW = base.I32_div_s(aV, dm)
	kl = base.B2i32(aW*dm != aV)
	if aW*dm != aV {
		fc = kl
		fd = aW
		fe = aV
		goto y
	}
	fa = 1
	fb = aW << (uint(fa) % 32)
	fo = fb
	aG = aW
	aH = aV
	X = fb | fa
	goto dt
y:
	dn = fc
	do = fd
	dp = fe
	goto dq
dr:
	dq = 0
	kn = m.G1
	if kn == 2 {
		goto en
	}
	ab = av
	ak = 2000000001
	ff = dq
	fg = dq
eo:
	kw = m.G1
	if kw == 2 {
		goto ep
	}
	aX = dq
eq:
	kD = m.G1
	if kD == 0 {
		goto er
	}
	bQ = ff
	bR = fg
es:
	kF = m.G1
	if kF == 0 {
		goto et
	}
	ds = bQ
eu:
	kG = m.G1
	fk = 0
	if base.B2i32(kG == fk)|base.B2i32(aX == fk) != 0 {
		goto ev
	}
	dt = ak
ew:
	kJ = m.G1
	if kJ == 0 {
		dx = dt
		goto z
	}
	ag = dt
	bS = ds
n:
	kK = m.G1
	if kK != 0 {
		goto ex
	}
	aY = base.B2i32(ag == 0)
ey:
	kL = m.G1
	if kL == 0 {
		goto ez
	}
	bT = ag
eA:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(aX == 1) != 0 {
		goto eB
	}
	dv = bT
eC:
	kQ = m.G1
	if kQ == 0 {
		dx = dv
		goto z
	}
	aw = dv
o:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(aX == 2) != 0 {
		goto eD
	}
	dw = ab
eE:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(aX == 3) != 0 {
		goto eF
	}
	fl = aw
eG:
	dx = fl
z:
	kX = m.G1
	if kX == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	k7 = m.G1
	if k7 == 1 {
		e = v
		f = dn
		g = av
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = do
		p = dp
		q = y
		r = z
		t = am
		s = 19
		goto a
	}
	fn = fm
	goto ds
en:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 16
	kr = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bP)))
	kt = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ab = ks
	ak = kv
	ff = kt
	fg = ku
	goto eo
c:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = bX
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bU
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bR
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 16
	fm = 0
	goto A
ep:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	aX = kC
	goto eq
er:
	kE = m.G0
	dr = kE - 16
	m.G0 = dr
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = ak
	bQ = base.B2i32(ab == 0)
	bR = dr
	goto es
et:
	if bQ != 0 {
		ag = ak
		bS = bQ
		goto n
	}
	fh = ab & 3
	if fh != 0 {
		ag = ak
		bS = fh
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	fj = base.B2i32(fi&31 != 14)
	if fi&31 != 14 {
		ag = ak
		bS = fj
		goto n
	}
	ds = fj
	goto eu
ev:
	m.StepsLeft = b - 1
	kH = Fn1759(m, ab, ak)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		bU = ab
		bV = ak
		bW = ds
		bX = 0
		goto c
	}
	dt = kH
	goto ew
ex:
	aY = bS
	goto ey
ez:
	if aY != 0 {
		aw = ag
		goto o
	}
	if ag&3 != 0 {
		aw = ag
		goto o
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if kM&31 != 4 {
		aw = ag
		goto o
	}
	bT = bR + 12
	goto eA
eB:
	du = 1
	m.StepsLeft = b - 1
	kO = Fn6250(m, ab, 3601, du, bT)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == du {
		bU = ab
		bV = bT
		bW = aY
		bX = du
		goto c
	}
	dv = kO
	goto eC
eD:
	m.StepsLeft = b - 1
	kS = Fn4067(m, ab, 15, 16831949, 16817088)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		bU = ab
		bV = aw
		bW = aY
		bX = 2
		goto c
	}
	dw = kS
	goto eE
eF:
	m.StepsLeft = b - 1
	kV = Fn4739(m, dw, aw)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		bU = dw
		bV = aw
		bW = aY
		bX = 3
		goto c
	}
	fl = kV
	goto eG
eH:
	m.G0 = bR + 16
	fm = dx
	goto A
du:
	k9 = base.B2i32(X == 0)
	if X == 0 {
		aZ = k9
		a0 = X
		goto d
	}
	fp = X & 3
	if fp != 0 {
		aZ = fp
		a0 = X
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(X)))
	la = base.B2i32(fq&31 != 15)
	if fq&31 != 15 {
		aZ = la
		a0 = X
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(X+12)))
	lb = base.B2i32(fr != 3)
	if fr != 3 {
		aZ = lb
		a0 = X
		goto d
	}
	fs = X + 8
	lc = *(*int32)(unsafe.Add(a, uint32(fs)))
	aZ = fs
	a0 = lc
d:
	dy = aZ
	bZ = a0
	goto dv
dw:
	m.StepsLeft = b - 1
	le = Fn2883(m, B, af, bZ)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		e = v
		f = dy
		g = bZ
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = aG
		p = aH
		q = y
		r = z
		t = am
		s = 20
		goto a
	}
	ft = le
	goto dx
dy:
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(c+28))))
	if lh&1536 != 0 {
		goto eI
	}
	fu = 0
eJ:
	li = *(*int32)(unsafe.Add(a, _consts[110]))
	b0 = li
	aI = fu
	goto dz
eI:
	fu = 6
	goto eJ
dA:
	m.StepsLeft = b - 1
	lk = Fn2883(m, B, b0, aI)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		e = v
		f = b0
		g = aI
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = aG
		p = aH
		q = y
		r = z
		t = am
		s = 21
		goto a
	}
	fv = lk
	goto dB
dC:
	ln = *(*int32)(unsafe.Add(a, _consts[111]))
	a1 = ln
	goto dD
dE:
	m.StepsLeft = b - 1
	lp = Fn5854(m, v)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		e = v
		f = a1
		g = aI
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = aG
		p = aH
		q = y
		r = z
		t = am
		s = 22
		goto a
	}
	b1 = lp
	goto dF
dG:
	m.StepsLeft = b - 1
	ls = Fn2883(m, B, a1, b1)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		e = b1
		f = a1
		g = aI
		h = w
		i = B
		j = T
		k = c
		l = af
		n = x
		o = aG
		p = aH
		q = y
		r = z
		t = am
		s = 23
		goto a
	}
	fw = ls
	goto dH
aK:
	lw = base.B2i32(C == 0)
	if C == 0 {
		cH = F
		ai = C
		cI = lw
		cJ = w
		bc = aJ
		cK = a2
		cL = aK
		cM = x
		cN = aL
		cO = aM
		cP = y
		cQ = z
		cW = aP
		goto k
	}
	fy = C & 3
	if fy != 0 {
		cH = F
		ai = C
		cI = fy
		cJ = w
		bc = aJ
		cK = a2
		cL = aK
		cM = x
		cN = aL
		cO = aM
		cP = y
		cQ = z
		cW = aP
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b2&31 != 7 {
		cH = F
		ai = C
		cI = b2
		cJ = w
		bc = aJ
		cK = a2
		cL = aK
		cM = x
		cN = aL
		cO = aM
		cP = y
		cQ = z
		cW = aP
		goto k
	}
	if b2&8192 != 0 {
		goto eK
	}
	lx = *(*int32)(unsafe.Add(a, uint32(C+8)))
	fz = lx
eL:
	b3 = fz
	I = C + 8
	goto aL
eK:
	fz = int32(uint32(b2)>>15) & 127
	goto eL
aM:
	b4 = 0
	lz = m.G1
	if lz == 2 {
		goto eM
	}
	a3 = b3
	fA = b4
	fB = b4
	fC = b4
eN:
	lI = m.G1
	if lI == 2 {
		goto eO
	}
	dz = b4
eP:
	lP = m.G1
	if lP == 0 {
		goto eQ
	}
	b6 = fA
	b7 = fB
	dA = fC
eR:
	lS = m.G1
	fE = 0
	if base.B2i32(lS == fE)|base.B2i32(dz == fE) != 0 {
		goto eS
	}
	ax = b6
eT:
	lV = m.G1
	if lV == 0 {
		goto eU
	}
	dB = b7
eV:
	lW = m.G1
	if lW == 0 {
		goto eW
	}
	dC = dB
eX:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(dz == 1) != 0 {
		goto eY
	}
eZ:
	l2 = m.G1
	if l2 == 0 {
		goto e0
	}
B:
	l4 = m.G1
	if l4 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	me = m.G1
	if me == 1 {
		e = F
		f = C
		g = b3
		h = w
		i = aJ
		j = I
		k = c
		l = aK
		n = x
		o = aL
		p = aM
		q = y
		r = z
		t = aP
		s = 24
		goto a
	}
	A = fJ
	goto aN
eM:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 16
	lD = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(b5)))
	lF = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	a3 = lE
	fA = lH
	fB = lF
	fC = lG
	goto eN
D:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = fI
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = a3
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = dA
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 16
	fJ = 0
	goto C
eO:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	dz = lO
	goto eP
eQ:
	lQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if 4 < uint32(a3) {
		goto e2
	}
	fD = 48
e3:
	lR = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = lR
	b7 = lQ
	dA = fD
	goto eR
e2:
	fD = 44
	goto e3
eS:
	m.StepsLeft = b - 1
	lT = Fn2662(m, b6, b7, 8, dA)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		fG = b6
		fH = b7
		fI = 0
		goto D
	}
	ax = lT
	goto eT
eU:
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = 2
	dB = base.B2i32(uint32(a3) < 5)
	goto eV
eW:
	if dB != 0 {
		goto B
	}
	dC = ax + 12
	goto eX
eY:
	m.StepsLeft = b - 1
	lY = Fn5172(m, dC, 17839016, a3)
	a = m.M
	b = m.StepsLeft
	fF = 1
	lZ = m.G1
	if lZ == fF {
		fG = ax
		fH = dC
		fI = fF
		goto D
	}
	goto eZ
e0:
	l3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l3 | 32768
	goto B
e1:
	fJ = ax
	goto C
aO:
	fK = 0
	fL = fK
	G = c + 24
	fM = fK
	J = c + 28
	N = C + 16
	goto aP
aR:
	fP = *(*int32)(unsafe.Add(a, uint32(C)))
	if fP&8192 == 0 {
		goto e4
	}
	if uint32(int32(uint32(fP)>>15)&127) <= uint32(K) {
		cR = A
		goto l
	}
	fQ = I
e5:
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+L)))
	mj = *(*int32)(unsafe.Add(a, _consts[101]))
	u = fR
	b9 = base.B2i32(fR != mj)
	goto aS
e4:
	mh = *(*int32)(unsafe.Add(a, uint32(I)))
	if mh <= K {
		cR = A
		goto l
	}
	mi = *(*int32)(unsafe.Add(a, uint32(N)))
	fQ = mi
	goto e5
aT:
	if b9 != 0 {
		fT = b9
		goto aX
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ca = ml
	goto aU
aV:
	m.StepsLeft = b - 1
	mn = Fn2883(m, A, u, ca)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		e = F
		f = C
		g = u
		h = ca
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 25
		goto a
	}
	fS = mn
	goto aW
aY:
	mq = *(*int32)(unsafe.Add(a, _consts[102]))
	cb = base.B2i32(u != mq)
	goto aZ
a0:
	if cb != 0 {
		fV = cb
		goto a4
	}
	ms = *(*int32)(unsafe.Add(a, uint32(G)))
	cc = int32(uint32(ms)>>8)&30 | 1
	goto a1
a2:
	m.StepsLeft = b - 1
	mu = Fn2883(m, A, u, cc)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		e = F
		f = C
		g = u
		h = cc
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 26
		goto a
	}
	fU = mu
	goto a3
a5:
	mx = *(*int32)(unsafe.Add(a, _consts[103]))
	cd = base.B2i32(u != mx)
	goto a6
a7:
	if cd != 0 {
		fX = cd
		goto bb
	}
	mz = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = int32(uint32(mz)>>12)&62 | 1
	goto a8
a9:
	m.StepsLeft = b - 1
	mB = Fn2883(m, A, u, ce)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		e = F
		f = C
		g = u
		h = ce
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 27
		goto a
	}
	fW = mB
	goto ba
bc:
	mE = *(*int32)(unsafe.Add(a, _consts[104]))
	cf = base.B2i32(u != mE)
	goto bd
be:
	if cf != 0 {
		f0 = cf
		goto bi
	}
	mG = *(*int32)(unsafe.Add(a, uint32(G)))
	fY = 1
	cg = mG<<(uint(fY)%32)&1022 | fY
	goto bf
bg:
	m.StepsLeft = b - 1
	mI = Fn2883(m, A, u, cg)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		e = F
		f = C
		g = u
		h = cg
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 28
		goto a
	}
	fZ = mI
	goto bh
bj:
	mL = *(*int32)(unsafe.Add(a, _consts[105]))
	ch = base.B2i32(u != mL)
	goto bk
bl:
	if ch != 0 {
		f2 = ch
		goto bp
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ci = int32(uint32(mN)>>5)&14 | 1
	goto bm
bn:
	m.StepsLeft = b - 1
	mP = Fn2883(m, A, u, ci)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = F
		f = C
		g = u
		h = ci
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 29
		goto a
	}
	f1 = mP
	goto bo
bq:
	mS = *(*int32)(unsafe.Add(a, _consts[106]))
	cj = base.B2i32(u != mS)
	goto br
bs:
	if cj != 0 {
		f4 = cj
		goto bw
	}
	mU = *(*int32)(unsafe.Add(a, uint32(G)))
	ck = int32(uint32(mU)>>17)&62 | 1
	goto bt
bu:
	m.StepsLeft = b - 1
	mW = Fn2883(m, A, u, ck)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		e = F
		f = C
		g = u
		h = ck
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 30
		goto a
	}
	f3 = mW
	goto bv
bx:
	mZ = *(*int32)(unsafe.Add(a, _consts[107]))
	cl = base.B2i32(u != mZ)
	goto by
bz:
	if cl != 0 {
		f6 = cl
		goto bD
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(G)))
	cm = int32(uint32(m1)>>22)&126 | 1
	goto bA
bB:
	m.StepsLeft = b - 1
	m3 = Fn2883(m, A, u, cm)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		e = F
		f = C
		g = u
		h = cm
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 31
		goto a
	}
	f5 = m3
	goto bC
bE:
	m6 = *(*int32)(unsafe.Add(a, _consts[108]))
	cn = base.B2i32(u != m6)
	goto bF
bG:
	if cn != 0 {
		f9 = cn
		goto bK
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	f7 = 1
	co = m8<<(uint(f7)%32)&126 | f7
	goto bH
bI:
	m.StepsLeft = b - 1
	na = Fn2883(m, A, u, co)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		e = F
		f = C
		g = u
		h = co
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = ad
		s = 32
		goto a
	}
	f8 = na
	goto bJ
bL:
	nd = *(*int32)(unsafe.Add(a, _consts[109]))
	a4 = base.B2i32(u != nd)
	goto bM
bN:
	if a4 != 0 {
		gI = a4
		aN = V
		aR = ad
		goto cb
	}
	px = *(*int64)(unsafe.Add(a, uint32(c)))
	cU = px
	goto bO
bP:
	m.StepsLeft = b - 1
	py = Fn5882(m, cU)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		e = F
		f = C
		g = u
		h = a4
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = cU
		s = 33
		goto a
	}
	bh = py
	goto bQ
bR:
	cp = a4
	goto bS
bT:
	if cp != 0 {
		gn = cp
		ef = bh
		goto bX
	}
	cV = bh >> 1
	ga = base.B2i32(2147483647 < uint64(cV+1073741824))
	if ga != 0 {
		dD = ga
		bi = cV
		goto bU
	}
	gb = 1
	ay = base.I32_wrap_i64(cV)<<(uint(gb)%32) | gb
	bj = cV
	goto s
bV:
	dE = 0
	nk = m.G1
	if nk == 2 {
		goto e6
	}
	aC = bi
	gc = dE
	gd = dE
e7:
	nr = m.G1
	if nr == 2 {
		goto e8
	}
	dG = dE
e9:
	ny = m.G1
	if ny == 0 {
		goto fa
	}
	cq = gc
	dH = gd
fb:
	nB = m.G1
	gf = 0
	if base.B2i32(nB == gf)|base.B2i32(dG == gf) != 0 {
		goto fc
	}
	W = cq
fd:
	nE = m.G1
	if nE == 0 {
		goto fe
	}
ff:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(dG == 1) != 0 {
		goto fg
	}
fh:
	nI = m.G1
	if nI == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	nU = m.G1
	if nU == 1 {
		e = F
		f = C
		g = u
		h = dD
		i = A
		j = I
		k = c
		l = K
		n = V
		o = G
		p = L
		q = J
		r = N
		t = bi
		s = 34
		goto a
	}
	dK = dJ
	goto bW
e6:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 16
	no = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(no)))
	pz = *(*int64)(unsafe.Add(a, uint32(dF)))
	np = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	aC = pz
	gc = nq
	gd = np
	goto e7
E:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = gm
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int64)(unsafe.Add(a, uint32(dI))) = aC
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = gl
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = dH
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 16
	dJ = 0
	goto p
e8:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	dG = nx
	goto e9
fa:
	if !(uint64(aC+1073741824) <= 2147483647) {
		nz = *(*int32)(unsafe.Add(a, _consts[98]))
		nA = *(*int32)(unsafe.Add(a, _consts[1]))
		cq = nA
		dH = nz
		goto fb
	}
	ge = 1
	dJ = base.I32_wrap_i64(aC)<<(uint(ge)%32) | ge
	goto p
fc:
	m.StepsLeft = b - 1
	nC = Fn2662(m, cq, dH, 10, 20)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		gl = cq
		gm = 0
		goto E
	}
	W = nC
	goto fd
fe:
	nF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = nF&-253953 | 90112
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn6011(m, W)
	a = m.M
	b = m.StepsLeft
	gg = 1
	nH = m.G1
	if nH == gg {
		gl = W
		gm = gg
		goto E
	}
	goto fh
fi:
	gZ = aC >> 63
	aQ = gZ ^ aC - gZ
	gh = *(*int32)(unsafe.Add(a, uint32(W)))
	if gh&16384 != 0 {
		goto fj
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int64)(unsafe.Add(a, uint32(nJ))) = aQ
	if 4294967296 <= uint64(aQ) {
		goto fk
	}
	gk = base.B2i32(base.I32_wrap_i64(aQ) != 0)
fl:
	*(*int32)(unsafe.Add(a, uint32(W+8))) = gk
fm:
	if aC < 0 {
		goto fn
	}
fo:
	dJ = W
	goto p
fj:
	*(*int64)(unsafe.Add(a, uint32(W+8))) = aQ
	if base.I32_wrap_i64(aQ) != 0 {
		goto fp
	}
	gi = 0
fq:
	if 4294967296 <= uint64(aQ) {
		goto fr
	}
	gj = gi
fs:
	*(*int32)(unsafe.Add(a, uint32(W))) = gh&-229377 | gj
	goto fm
fp:
	gi = 32768
	goto fq
fr:
	gj = 65536
	goto fs
fk:
	gk = 2
	goto fl
fn:
	nK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = nK & -8193
	goto fo
bY:
	gp = gn
	goto bZ
b0:
	cr = V
	goto b1
b2:
	if cr != 0 {
		gs = cr
		goto F
	}
	dL = ay >> 1
	dM = 1000000000
	dN = base.I32_div_s(dL, dM)
	gq = base.B2i32(dN*dM != dL)
	if dN*dM != dL {
		gs = gq
		goto F
	}
	gr = 1
	gC = gq
	Y = dN<<(uint(gr)%32) | gr
	goto b6
F:
	dO = gs
	goto b3
b4:
	dP = 0
	n0 = m.G1
	if n0 == 2 {
		goto ft
	}
	ac = ay
	al = 2000000001
	gt = dP
	gu = dP
fu:
	n9 = m.G1
	if n9 == 2 {
		goto fv
	}
	a5 = dP
fw:
	og = m.G1
	if og == 0 {
		goto fx
	}
	ct = gt
	cu = gu
fy:
	oi = m.G1
	if oi == 0 {
		goto fz
	}
	dR = ct
fA:
	oj = m.G1
	gy = 0
	if base.B2i32(oj == gy)|base.B2i32(a5 == gy) != 0 {
		goto fB
	}
	dS = al
fC:
	om = m.G1
	if om == 0 {
		dW = dS
		goto G
	}
	ah = dS
	cv = dR
q:
	on = m.G1
	if on != 0 {
		goto fD
	}
	a6 = base.B2i32(ah == 0)
fE:
	oo = m.G1
	if oo == 0 {
		goto fF
	}
	cw = ah
fG:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(a5 == 1) != 0 {
		goto fH
	}
	dU = cw
fI:
	ot = m.G1
	if ot == 0 {
		dW = dU
		goto G
	}
	az = dU
r:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(a5 == 2) != 0 {
		goto fJ
	}
	dV = ac
fK:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(a5 == 3) != 0 {
		goto fL
	}
	gz = az
fM:
	dW = gz
G:
	oA = m.G1
	if oA == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oK = m.G1
	if oK == 1 {
		e = F
		f = C
		g = u
		h = ay
		i = A
		j = I
		k = c
		l = K
		n = dO
		o = G
		p = L
		q = J
		r = N
		t = bj
		s = 35
		goto a
	}
	gB = gA
	goto b5
ft:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 16
	n4 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(n4)))
	n5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	n6 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	n7 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ac = n5
	al = n8
	gt = n6
	gu = n7
	goto fu
e:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = cA
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cx
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = cu
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 16
	gA = 0
	goto H
fv:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 4
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	a5 = of
	goto fw
fx:
	oh = m.G0
	dQ = oh - 16
	m.G0 = dQ
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = al
	ct = base.B2i32(ac == 0)
	cu = dQ
	goto fy
fz:
	if ct != 0 {
		ah = al
		cv = ct
		goto q
	}
	gv = ac & 3
	if gv != 0 {
		ah = al
		cv = gv
		goto q
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ac)))
	gx = base.B2i32(gw&31 != 14)
	if gw&31 != 14 {
		ah = al
		cv = gx
		goto q
	}
	dR = gx
	goto fA
fB:
	m.StepsLeft = b - 1
	ok = Fn1759(m, ac, al)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		cx = ac
		cy = al
		cz = dR
		cA = 0
		goto e
	}
	dS = ok
	goto fC
fD:
	a6 = cv
	goto fE
fF:
	if a6 != 0 {
		az = ah
		goto r
	}
	if ah&3 != 0 {
		az = ah
		goto r
	}
	op = *(*int32)(unsafe.Add(a, uint32(ah)))
	if op&31 != 4 {
		az = ah
		goto r
	}
	cw = cu + 12
	goto fG
fH:
	dT = 1
	m.StepsLeft = b - 1
	or = Fn6250(m, ac, 3601, dT, cw)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == dT {
		cx = ac
		cy = cw
		cz = a6
		cA = dT
		goto e
	}
	dU = or
	goto fI
fJ:
	m.StepsLeft = b - 1
	ov = Fn4067(m, ac, 15, 16831949, 16817088)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		cx = ac
		cy = az
		cz = a6
		cA = 2
		goto e
	}
	dV = ov
	goto fK
fL:
	m.StepsLeft = b - 1
	oy = Fn4739(m, dV, az)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		cx = dV
		cy = az
		cz = a6
		cA = 3
		goto e
	}
	gz = oy
	goto fM
fN:
	m.G0 = cu + 16
	gA = dW
	goto H
b7:
	oM = base.B2i32(Y == 0)
	if Y == 0 {
		a7 = Y
		a8 = oM
		goto f
	}
	gD = Y & 3
	if gD != 0 {
		a7 = Y
		a8 = gD
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	oN = base.B2i32(gE&31 != 15)
	if gE&31 != 15 {
		a7 = Y
		a8 = oN
		goto f
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	gG = base.B2i32(gF != 3)
	if gF != 3 {
		a7 = Y
		a8 = gG
		goto f
	}
	oO = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	a7 = oO
	a8 = gG
f:
	cC = a7
	dX = a8
	goto b8
b9:
	m.StepsLeft = b - 1
	oQ = Fn2883(m, A, u, cC)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		e = F
		f = C
		g = u
		h = cC
		i = A
		j = I
		k = c
		l = K
		n = dX
		o = G
		p = L
		q = J
		r = N
		t = bj
		s = 36
		goto a
	}
	gH = oQ
	goto ca
cc:
	oT = *(*int32)(unsafe.Add(a, _consts[110]))
	cD = base.B2i32(u != oT)
	goto cd
ce:
	if cD != 0 {
		gL = cD
		goto ci
	}
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if oV&1536 != 0 {
		goto fO
	}
	gJ = 0
fP:
	cE = gJ
	goto cf
fO:
	gJ = 6
	goto fP
cg:
	m.StepsLeft = b - 1
	oX = Fn2883(m, A, u, cE)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		e = F
		f = C
		g = u
		h = cE
		i = A
		j = I
		k = c
		l = K
		n = aN
		o = G
		p = L
		q = J
		r = N
		t = aR
		s = 37
		goto a
	}
	gK = oX
	goto ch
cj:
	o0 = *(*int32)(unsafe.Add(a, _consts[111]))
	a9 = base.B2i32(u != o0)
	goto ck
cl:
	gM = o1
	goto cm
cn:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d == 38) != 0 {
		goto fQ
	}
	cF = a9
fR:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(d == 39) != 0 {
		goto fS
	}
	gN = u
fT:
	dY = gN
	dZ = cF
	goto co
fQ:
	m.StepsLeft = b - 1
	o3 = Fn5854(m, F)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		e = F
		f = C
		g = u
		h = a9
		i = A
		j = I
		k = c
		l = K
		n = aN
		o = G
		p = L
		q = J
		r = N
		t = aR
		s = 38
		goto a
	}
	cF = o3
	goto fR
fS:
	m.StepsLeft = b - 1
	o6 = Fn2883(m, A, u, cF)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		e = F
		f = C
		g = u
		h = cF
		i = A
		j = I
		k = c
		l = K
		n = aN
		o = G
		p = L
		q = J
		r = N
		t = aR
		s = 39
		goto a
	}
	gN = o6
	goto fT
cp:
	fN = dY
	fO = dZ
	K = K + 1
	V = aN
	L = L + 4
	ad = aR
	goto aQ
cr:
	pa = *(*int32)(unsafe.Add(a, _consts[17]))
	if aA == 0 {
		goto I
	}
	if aA&3 != 0 {
		goto I
	}
	ba = aA + 4
g:
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if gQ != 0 {
		goto fU
	}
fV:
	ea = 0
fW:
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	eb = ea
	cG = pa
	goto cs
I:
	switch aA {
	case 0:
		ba = 18598476
		goto g
	default:
	case 2:
		goto fX
	case 6:
		goto fY
	}
	if aA&1 != 0 {
		goto fZ
	}
	gP = 18599684
f0:
	ba = gP
	goto g
fY:
	ba = 18598472
	goto g
fX:
	ba = 18598468
	goto g
fZ:
	gP = 18598396
	goto f0
fU:
	bb = gQ
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if base.B2i32(bb&3 == 0)&base.B2i32(gR&8223 == 8194) != 0 {
		goto f2
	}
	if gR&31 != 28 {
		ea = bb
		goto fW
	}
f2:
	gS = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if gS != 0 {
		bb = gS
		goto f1
	}
	goto fV
ct:
	m.StepsLeft = b - 1
	Fn2311(m, cG, 16941562, an)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		e = eb
		f = d0
		g = cG
		h = d1
		i = d2
		j = d3
		k = c
		l = d4
		n = d5
		o = d6
		p = d7
		q = d8
		r = d9
		t = eg
		s = 40
		goto a
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	pf = *(*int32)(unsafe.Add(a, _consts[17]))
	if ai == 0 {
		goto J
	}
	if ai&3 != 0 {
		goto J
	}
	bd = ai + 4
h:
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gU != 0 {
		goto f3
	}
f4:
	gX = 0
f5:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = gX
	ec = an + 16
	ed = pf
	goto cx
J:
	switch ai {
	case 0:
		bd = 18598476
		goto h
	default:
	case 2:
		goto f6
	case 6:
		goto f7
	}
	if ai&1 != 0 {
		goto f8
	}
	gT = 18599684
f9:
	bd = gT
	goto h
f7:
	bd = 18598472
	goto h
f6:
	bd = 18598468
	goto h
f8:
	gT = 18598396
	goto f9
f3:
	be = gU
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(be)))
	if base.B2i32(be&3 == 0)&base.B2i32(gV&8223 == 8194) != 0 {
		goto gb
	}
	if gV&31 != 28 {
		gX = be
		goto f5
	}
gb:
	gW = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if gW != 0 {
		be = gW
		goto ga
	}
	goto f4
cy:
	m.StepsLeft = b - 1
	Fn2311(m, ed, 16920777, ec)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		e = ec
		f = ai
		g = ed
		h = cJ
		i = bc
		j = cK
		k = c
		l = cL
		n = cM
		o = cN
		p = cO
		q = cP
		r = cQ
		t = cW
		s = 41
		goto a
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	m.G0 = an + 32
	m.StepsLeft = b
	return cR
}
func Fn6002(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d0, hP, e, hQ, aG, d1, aH, hR, ap, hS, hT, hU, bv, hV, g, cg int32
	var hW, hX, aI, d2, ch, O, d, aJ, d3, aK, hY, ci, cj, aL, q, bw int32
	var bx, d4, ck, aM, P, d5, d6, aN, d7, cl, d8, cm, d9, cn, z, by int32
	var aq, bz, c, ea, eb, co, cp, cq, cr, cs, ct, ec, ed, cu, ee, ef int32
	var eg, cv, cw, cx, cy, eh, aO, ei, ej, G, Q, ek, bA, el, hZ, em int32
	var en, bB, cz, eo, h0, ep, eq, bC, h1, cA, er, cB, h2, bD, cC, aP int32
	var cD, cE, es, h3, et, eu, cF, cG, h4, aQ, h5, H, ev, h6, h7, ew int32
	var ex, h8, aR, h9, ar, ey, ia, cH, bE, ez, eA, ib, eB, cI, ic, cJ int32
	var bF, eC, cK, id, eD, eE, eF, aS, eG, aT, as, eH, at, eI, ie, ig int32
	var eJ, ih, au, av, D, R, bG, bH, cL, cM, aU, bI, cN, cO, ii, ij int32
	var eK, aV, ik, eL, cP, il, eM, im, aw, S, in, aW, io, I, eN, ip int32
	var iq, eO, eP, ir, aX, is, ax, eQ, it, cQ, aY, iu, bJ, eR, eS, eT int32
	var eU, bK, cR, eV, eW, iv, aZ, iw, cS, ay, ix, cT, az, iy, cU, aA int32
	var iz, cV, cW, eX, eY, eZ, e0, a0, cX, cY, bL, bM, bN, iA, T, iB int32
	var h, e1, cZ, e2, e3, bO, e4, e5, e6, e7, e8, iC, i, l, r, U int32
	var V, e9, c0, fa, bP, fb, fc, fd, fe, ff, fg, a1, s, c1, fh, fi int32
	var fj, fk, A, fl, a2, fm, c2, fn, c3, c4, iD, fo, bQ, bR, c5, fp int32
	var fq, iE, iF, fr, c6, c7, iG, fs, ft, a3, a4, a5, fu, fv, fw, c8 int32
	var c9, fx, fy, bS, da, fz, fA, fB, fC, iH, fD, db, dc, iI, fE, fF int32
	var dd, a6, fG, iJ, iK, fH, iL, fI, fJ, a7, W, a8, iM, a9, J, fK int32
	var iN, fL, fM, de, df, fN, iO, ba, iP, aB, fO, dg, dh, iQ, bT, fP int32
	var di, fQ, iR, dj, iS, fR, fS, fT, f, o, t, u, bb, fU, fV, fW int32
	var fX, B, fY, bc, fZ, dk, f0, dl, dm, iT, f1, bU, bV, dn, f2, f3 int32
	var iU, iV, f4, do, dp, iW, f5, f6, bd, be, bf, f7, f8, f9, dq, dr int32
	var ga, gb, bW, ds, gc, gd, ge, gf, iX, gg, dt, du, iY, gh, gi, dv int32
	var E, gj, gk, iZ, gl, gm, gn, gp, gq, dw, dx, gr, gs, gt, bg, K int32
	var i0, i1, gu, gv, bX, gw, gx, gy, gz, gA, dy, bY, dz, i2, i3, gB int32
	var bh, i4, gC, dA, gD, aC, p, i5, gE, i6, i7, F, gF, dB, gG, gH int32
	var bZ, gI, gJ, gK, i8, dC, gL, gM, gN, gO, i9, ja, gP, bi, bj, gQ int32
	var bk, L, gR, dD, gS, gT, b0, gU, gV, gW, dE, gX, jb, X, Y, dF int32
	var jc, bl, b1, bm, bn, b2, dG, dH, jd, gY, gZ, je, b3, g0, b4, b5 int32
	var b6, b7, jf, g1, Z, aa, ab, v, w, n, j, k, x, dI, jg, jh int32
	var g2, bo, ji, g3, dJ, g4, dK, jj, jk, g5, bp, jl, g6, dL, g7, dM int32
	var jm, jn, g8, bq, jo, g9, dN, jp, ha, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, aD, C, al, aE, am, dO, jq, jr, hb, br, js, hc, dP, hd int32
	var he, b8, b9, ca, cb, bs, bt int32
	var bu, jt, N, hf, hg, hh, hi, ju, jv, hj, hk, hl, hm, jw, jx, hn int64
	var ho, hp, hq, jy, jz, hr, hs, ht, hu, jA, jB, hv int64
	var hw, y, cc, jC, hx, hy, dQ, jD, dR, hz, jE, hA, dS, jF, dT, aF float64
	var an, cd, hB, hC, hD, hE, dU, dV, hF, hG, hH, hI, hJ, ce, hK, hL float64
	var dW, cf, ao, dX, hM, hN, dY, dZ, hO float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = hQ, hY, h5, h6, h9, io, ip, is, iw, ix, iy, iz, iP, i5
	d0 = 0
	hP = m.G0
	e = hP - 16
	m.G0 = e
	bu = base.I64_reinterpret_f64(l0)
	jt = int64(uint64(bu) >> 63)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(jt)
	hw = base.F64_abs(l0)
	hQ = base.B2i32(bu < 0)
	if bu < 0 {
		goto ak
	}
	N = bu
al:
	aG = base.I32_wrap_i64(int64(uint64(N) >> 32))
	d1 = 2146435072
	if aG&d1 == d1 {
		goto am
	}
	if bu < 0 {
		goto an
	}
	y = l0
ao:
	if base.F64_eq(y, float64(0)) != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	g = Fn5996(m, y, e+8, e+12)
	a = m.M
	b = m.StepsLeft
	cg = int32(uint32(aG)>>20) & 2047
	if cg != 0 {
		goto aq
	}
	hW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = hW + hX
	if 33 <= aI+1074 {
		goto ar
	}
	d2 = base.I32_wrap_i64(N) << (uint(-1042-aI) % 32)
as:
	hf = base.I64_reinterpret_f64(base.F64_convert_i32_u(d2)) - 139611588448485376
	ch = aI - 1
at:
	cc = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ch), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(hf), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	O = base.I32_trunc_sat_f64_s(cc) - base.F64_ne(cc, base.F64_trunc(cc))&base.F64_lt(cc, float64(0))
	if 22 < uint32(O) {
		d = O
		goto A
	}
	jC = *(*float64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[112])))
	if base.F64_lt(y, jC) == 0 {
		d = O
		goto A
	}
	d = O - 1
A:
	aJ = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = d3 + (ch ^ -1)
	hY = base.B2i32(aJ <= aK)
	if aJ <= aK {
		goto au
	}
	ci = aJ - aK
av:
	if aJ <= aK {
		goto aw
	}
	cj = 0
ax:
	if 0 <= d {
		goto ay
	}
	aL = cj
	q = ci - d
	bw = d0
	bx = 0 - d
az:
	d4 = -1
	ck = 1
	if uint32(l1) <= 9 {
		goto aA
	}
	aM = 0
aB:
	if uint32(aM) < 6 {
		goto aC
	}
	P = aM - 4
aD:
	switch P - 2 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		d5 = ck
		goto B
	case 3:
		d7 = ck
		goto C
	default:
		cn = 18
		z = d4
		by = ck
		aq = d4
		bz = d0
	}
D:
	m.StepsLeft = b - 1
	c = Fn7300(m, cn+1)
	a = m.M
	b = m.StepsLeft
	if 5 < uint32(aM) {
		goto e
	}
	if 14 < uint32(z) {
		goto e
	}
	if 0 < d {
		goto aG
	}
	cu = 2
	if d == 0 {
		goto aH
	}
	ee = 0
	ef = ee - d
	jE = *(*float64)(unsafe.Add(a, uint32(ef&15<<3)+uint32(_consts[112])))
	hA = base.F64_mul(y, jE)
	eg = ef >> 4
	if eg == ee {
		aF = hA
		aO = cu
		goto p
	}
	dS = hA
	cv = eg
	cw = 17939872
	cx = cu
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cv&1 != 0 {
		goto aJ
	}
	dT = dS
	cy = cx
aK:
	eh = cv >> 1
	if eh != 0 {
		dS = dT
		cv = eh
		cw = cw + 8
		cx = cy
		goto aI
	}
	aF = dT
	aO = cy
p:
	if z <= 0 {
		goto q
	}
	if uint32(O) < 23 {
		goto q
	}
	if base.F64_lt(aF, float64(1)) == 0 {
		goto q
	}
	if aq <= 0 {
		goto e
	}
	ei = 1
	an = base.F64_mul(aF, float64(10))
	ej = aO + ei
	G = d - ei
	Q = aq
aL:
	cd = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(base.F64_convert_i32_s(ej), an), float64(7))) - 234187180623265792)
	if Q == 0 {
		goto aM
	}
	bA = c + 1
	hC = *(*float64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[113])))
	if by != 0 {
		goto aN
	}
	bC = base.I32_trunc_sat_f64_s(an)
	h1 = bC + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h1)
	hJ = base.F64_mul(hC, cd)
	ce = base.F64_sub(an, base.F64_convert_i32_s(bC))
	if base.F64_eq(ce, float64(0)) != 0 {
		cf = ce
		aP = bA
		cD = bC
		goto E
	}
	if Q == 1 {
		cf = ce
		aP = bA
		cD = bC
		goto E
	}
	hK = ce
	cA = 1
	er = Q
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = base.F64_mul(hK, float64(10))
	cB = base.I32_trunc_sat_f64_s(hL)
	h2 = cB + 48
	*(*uint8)(unsafe.Add(a, uint32(cA+c))) = uint8(h2)
	bD = cA + 1
	dW = base.F64_sub(hL, base.F64_convert_i32_s(cB))
	if base.F64_ne(dW, float64(0)) != 0 {
		goto aP
	}
	cC = bD
aQ:
	if bD != cC {
		hK = dW
		cA = bD
		er = cC
		goto aO
	}
	cf = dW
	aP = bD + c
	cD = cB
E:
	if base.F64_gt(cf, base.F64_add(hJ, float64(0.5))) != 0 {
		aT = aP
		as = G
		goto f
	}
	if base.F64_lt(cf, base.F64_sub(float64(0.5), hJ)) == 0 {
		goto aR
	}
	cE = aP + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = cE - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cE-2))))
	if h3 == 48 {
		cE = es
		goto aS
	}
	aj = es
	ak = c
	aD = l3
	C = g
	al = l5
	aE = G
	am = e
g:
	if C == 0 {
		goto F
	}
	dO = C + 4
	jq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if jq <= 15 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7301(m, C)
	a = m.M
	b = m.StepsLeft
F:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(he)
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if al == he {
		bs = ak
		bt = am
		goto h
	}
	b8 = aj
	b9 = ak
	ca = al
	cb = am
s:
	*(*int32)(unsafe.Add(a, uint32(ca))) = b8
	bs = b9
	bt = cb
h:
	m.G0 = bt + 16
	m.StepsLeft = b
	return bs
ak:
	N = base.I64_reinterpret_f64(hw)
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	if base.I32_wrap_i64(N) != 0 {
		goto G
	}
	if aG&1048575 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aH = Fn7300(m, 9)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aH)+1)) = 34186468354778734
	hR = 73
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(hR)
	if l5 == 0 {
		bs = aH
		bt = e
		goto h
	}
	b8 = aH + 8
	b9 = aH
	ca = l5
	cb = e
	goto s
G:
	m.StepsLeft = b - 1
	ap = Fn7300(m, 4)
	a = m.M
	b = m.StepsLeft
	hS = 78
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(hS)
	hT = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+1)) = uint16(hT)
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	*(*uint8)(unsafe.Add(a, uint32(ap)+3)) = uint8(hU)
	if l5 == 0 {
		bs = ap
		bt = e
		goto h
	}
	b8 = ap + 3
	b9 = ap
	ca = l5
	cb = e
	goto s
an:
	y = hw
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	bv = Fn7300(m, 2)
	a = m.M
	b = m.StepsLeft
	hV = 48
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(hV)
	if l5 == 0 {
		bs = bv
		bt = e
		goto h
	}
	b8 = bv + 1
	b9 = bv
	ca = l5
	cb = e
	goto s
aq:
	hf = N&4503599627370495 | 4607182418800017408
	ch = cg - 1023
	goto at
ar:
	d2 = int32(int64(aG<<(uint(-1010-aI)%32)) | int64(int32(uint32(base.I32_wrap_i64(N))>>(uint(aI+1042)%32))))
	goto as
au:
	ci = aJ
	goto av
aw:
	cj = aK
	goto ax
ay:
	aL = cj + d
	q = ci
	bw = d
	bx = 0
	goto az
C:
	cl = 1
	d8 = l2 + d
	cm = d8 + cl
	if cm <= cl {
		goto aT
	}
	d9 = cm
aU:
	cn = d9
	z = cm
	by = d7
	aq = d8
	bz = l2
	goto D
aF:
	d7 = 0
	goto C
B:
	d6 = 1
	if l2 <= d6 {
		goto aV
	}
	aN = l2
aW:
	cn = aN
	z = aN
	by = d5
	aq = aN
	bz = aN
	goto D
aE:
	d5 = 0
	goto B
aA:
	aM = l1
	goto aB
aC:
	P = aM
	goto aD
aV:
	aN = d6
	goto aW
aT:
	d9 = cl
	goto aU
b:
	aj = ac
	ak = ad
	aD = ae
	C = af
	al = ag
	aE = ah
	am = ai
	goto g
a:
	if n == 0 {
		goto H
	}
	dI = n + 4
	jg = *(*int32)(unsafe.Add(a, uint32(dI)))
	if jg <= 15 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn7301(m, n)
	a = m.M
	b = m.StepsLeft
H:
	if j == 0 {
		ac = v
		ad = c
		ae = l3
		af = w
		ag = l5
		ah = x
		ai = e
		goto b
	}
	if k == 0 {
		goto u
	}
	if j == k {
		goto u
	}
	dK = k + 4
	jj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if jj <= 15 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7301(m, k)
	a = m.M
	b = m.StepsLeft
u:
	dM = j + 4
	jm = *(*int32)(unsafe.Add(a, uint32(dM)))
	if jm <= 15 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn7301(m, j)
	a = m.M
	b = m.StepsLeft
	ac = v
	ad = c
	ae = l3
	af = w
	ag = l5
	ah = x
	ai = e
	goto b
c:
	v = c
	w = Z
	n = aa
	j = ab
	k = 0
	x = bz ^ -1
	goto a
i:
	jf = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(jf)
	g1 = 1
	v = c + g1
	w = b4
	n = b5
	j = b6
	k = 0
	x = b7 + g1
	goto a
aX:
	b3 = 0
	if z < b3 {
		goto aY
	}
	g0 = 0
	if base.F64_le(y, base.F64_mul(ao, float64(5))) != 0 {
		Z = g
		aa = g0
		ab = b3
		goto c
	}
	b4 = g
	b5 = g0
	b6 = b3
	b7 = d
	goto i
j:
	if q <= 0 {
		cL = au
		cM = D
		aU = q
		goto I
	}
	if D <= 0 {
		cL = au
		cM = D
		aU = q
		goto I
	}
	if uint32(q) < uint32(D) {
		goto aZ
	}
	bH = D
a0:
	cL = au - bH
	cM = D - bH
	aU = q - bH
I:
	if bx <= 0 {
		goto a1
	}
	if R == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	im = Fn5997(m, g, bx)
	a = m.M
	b = m.StepsLeft
	aw = im
	S = av
k:
	in = *(*int32)(unsafe.Add(a, _consts[116]))
	aW = in
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto a3
	}
	io = 18600196
	I = *(*int32)(unsafe.Add(a, _consts[116]))
	if aW == I {
		goto a4
	}
	eN = I
a5:
	*(*int32)(unsafe.Add(a, _consts[116])) = eN
	if I == -1 {
		aW = I
		goto J
	}
	if aW != I {
		aW = I
		goto J
	}
	ip = 18600196
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	eO = *(*int32)(unsafe.Add(a, _consts[116]))
	if eO == -1 {
		goto a6
	}
	eP = eO
a7:
	*(*int32)(unsafe.Add(a, _consts[116])) = eP
	aY = I
a8:
	*(*int32)(unsafe.Add(a, uint32(aY+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(aY+12))) = 4294967296
	if 0 < bw {
		goto a9
	}
	bJ = aY
ba:
	eR = base.I32_wrap_i64(N)
	eS = 0
	eT = base.B2i32(1 < P)&R | base.B2i32(eR|aG&1048575 != eS) | base.B2i32(uint64(N) < 9007199254740992)
	eU = base.B2i32(eT == eS)
	bK = cM + eU
	cR = cL + eU
	if bw != 0 {
		goto bb
	}
	eZ = 1
bc:
	e0 = (eZ + bK) & 31
	if e0 != 0 {
		goto bd
	}
	a0 = 0
be:
	if 5 <= uint32(a0) {
		goto bf
	}
	if a0 == 4 {
		bL = bK
		bM = cR
		bN = aU
		goto K
	}
	cY = a0 + 28
	bL = cY + bK
	bM = cR + cY
	bN = cY + aU
K:
	if 0 < bM {
		goto bg
	}
	T = aw
bh:
	if 0 < bL {
		goto bi
	}
	h = bJ
bj:
	if uint32(O) < 23 {
		goto l
	}
	e1 = 16
	cZ = *(*int32)(unsafe.Add(a, uint32(T+e1)))
	e2 = h + e1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if cZ == e3 {
		goto bk
	}
	if 0 <= cZ-e3 {
		goto l
	}
bl:
	e7 = d - 1
	m.StepsLeft = b - 1
	e8 = Fn5995(m, T, 10, 0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		i = e8
		l = S
		r = e7
		U = aq
		goto L
	}
	m.StepsLeft = b - 1
	iC = Fn5995(m, S, 10, 0)
	a = m.M
	b = m.StepsLeft
	i = e8
	l = iC
	r = e7
	U = aq
L:
	if 0 < U {
		goto bm
	}
	switch P - 3 {
	case 0, 2:
		goto bn
	default:
	}
bm:
	if R != 0 {
		goto bo
	}
	if bN <= 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	fI = Fn5999(m, l, bN)
	a = m.M
	b = m.StepsLeft
	fJ = fI
	a7 = fI
bq:
	if eT == 0 {
		goto br
	}
	fR = fJ
bs:
	fS = 1
	fT = eR & fS
	f = i
	o = c
	t = fR
	u = a7
	bb = fS
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = 0
	fU = 16
	fV = *(*int32)(unsafe.Add(a, uint32(f+fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(h+fU)))
	if fV < fW {
		E = 0
		goto m
	}
	fX = 20
	B = f + fX
	fY = 1
	bc = fW - fY
	fZ = bc << 2
	dk = B + fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = h + fX
	dm = dl + fZ
	iT = *(*int32)(unsafe.Add(a, uint32(dm)))
	f1 = iT + fY
	bU = base.I32_div_u_s(f0, f1)
	if uint32(f0) < uint32(f1) {
		be = fV
		bf = bc
		goto N
	}
	bV = B
	dn = dl
	hp = ho
	hq = ho
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(bV))))
	jz = int64(*(*uint32)(unsafe.Add(a, uint32(dn))))
	hr = jz*base.I64_extend_i32_u(bU) + hq
	hs = jy - (hp + hr&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bV))) = uint32(hs)
	f2 = 4
	ht = 32
	f3 = dn + f2
	if uint32(f3) <= uint32(dm) {
		bV = bV + f2
		dn = f3
		hp = int64(uint64(hs)>>(uint(ht)%64)) & 1
		hq = int64(uint64(hr) >> (uint(ht) % 64))
		goto bt
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if iU != 0 {
		goto bu
	}
	f4 = dk - 4
	if uint32(f4) <= uint32(B) {
		goto bv
	}
	do = bc
	dp = f4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if iW != 0 {
		bd = do
		goto O
	}
	f5 = do - 1
	f6 = dp - 4
	if uint32(B) < uint32(f6) {
		do = f5
		dp = f6
		goto bw
	}
	bd = f5
O:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bd
	be = bd
	bf = bd
N:
	f7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if f7 == be {
		goto bx
	}
	if be-f7 < 0 {
		E = bU
		goto m
	}
P:
	bW = B
	ds = dl
	hu = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	hv = jA - (hu + jB)
	*(*uint32)(unsafe.Add(a, uint32(bW))) = uint32(hv)
	gc = 4
	gd = ds + gc
	if uint32(gd) <= uint32(dm) {
		bW = bW + gc
		ds = gd
		hu = int64(uint64(hv)>>32) & 1
		goto by
	}
	ge = bU + 1
	gf = B + bf<<2
	iX = *(*int32)(unsafe.Add(a, uint32(gf)))
	if iX != 0 {
		E = ge
		goto m
	}
	gg = gf - 4
	if uint32(gg) <= uint32(B) {
		dv = bf
		goto Q
	}
	dt = gg
	du = bf
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if iY != 0 {
		dv = du
		goto Q
	}
	gh = du - 1
	gi = dt - 4
	if uint32(B) < uint32(gi) {
		dt = gi
		du = gh
		goto bz
	}
	dv = gh
Q:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dv
	E = ge
m:
	gj = 16
	gk = f + gj
	iZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(u+gj)))
	gm = iZ - gl
	if gm != 0 {
		bg = gm
		goto R
	}
	gn = f + 20
	gp = gl << 2
	gq = gn + gp
	dw = gp + u + 16
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = gq - 4
	gr = *(*int32)(unsafe.Add(a, uint32(dx)))
	gs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if gr != gs {
		goto bB
	}
	if uint32(gn) < uint32(dx) {
		gq = dx
		dw = dw - 4
		goto bA
	}
	bg = 0
R:
	m.StepsLeft = b - 1
	K = Fn6000(m, h, t)
	a = m.M
	b = m.StepsLeft
	i0 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if i0 != 0 {
		bY = 1
		goto S
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(gk)))
	gu = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gv = i1 - gu
	if gv != 0 {
		bY = gv
		goto S
	}
	bX = gu << 2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 16
	gx = *(*int32)(unsafe.Add(a, uint32(bX+f+gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(bX+K+gw)))
	if gx != gy {
		goto bD
	}
	gA = bX - 4
	if uint32(f+20) < uint32(f+gA+20) {
		bX = gA
		goto bC
	}
	dy = 0
bE:
	if K == 0 {
		aC = dy
		goto T
	}
	bY = dy
S:
	dz = K + 4
	i2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 15 < i2 {
		goto bF
	}
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	gB = i3 << 2
	bh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[117]))) = bh
	if bh == -1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	i4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	gC = i4 << 2
	dA = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[117])))
	if bh == dA {
		goto bG
	}
	gD = dA
bH:
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[117]))) = gD
	if bh != dA {
		goto U
	}
	aC = bY
T:
	p = E + 48
	i5 = base.B2i32(P == 1)
	if P == 1 {
		goto V
	}
	if aC|fT != 0 {
		goto V
	}
	if p == 57 {
		dF = f
		goto x
	}
	if 0 < bg {
		goto bI
	}
	gE = p
bJ:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(gE)
	v = o + 1
	w = f
	n = h
	j = t
	k = u
	x = r
	goto a
f:
	eH = 1
	at = aT - eH
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if eI != 57 {
		goto bL
	}
	if c != at {
		at = at - 1
		goto bK
	}
	ie = 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ie)
	ig = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ig)
	aj = c + eH
	ak = c
	aD = l3
	C = g
	al = l5
	aE = as + 1
	am = e
	goto g
W:
	ao = *(*float64)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[112])))
	eB = 0
	if base.B2i32(bz < eB)&base.B2i32(z <= eB) != 0 {
		goto aX
	}
	cI = base.I32_trunc_sat_f64_s(base.F64_div(y, ao))
	ic = cI + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ic)
	cJ = c + 1
	dX = base.F64_sub(y, base.F64_mul(base.F64_convert_i32_s(cI), ao))
	if base.F64_eq(dX, float64(0)) != 0 {
		ac = cJ
		ad = c
		ae = l3
		af = g
		ag = l5
		ah = d
		ai = e
		goto b
	}
	if z != 1 {
		goto bM
	}
	aS = cJ
	eG = cI
	dZ = dX
bN:
	hO = base.F64_add(dZ, dZ)
	if base.F64_lt(ao, hO) != 0 {
		goto bO
	}
	if base.F64_ne(ao, hO) != 0 {
		ac = aS
		ad = c
		ae = l3
		af = g
		ag = l5
		ah = d
		ai = e
		goto b
	}
	if eG&1 == 0 {
		ac = aS
		ad = c
		ae = l3
		af = g
		ag = l5
		ah = d
		ai = e
		goto b
	}
	aT = aS
	as = d
	goto f
bP:
	eA = 0
	if 14 < d {
		goto bQ
	}
	ib = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ib < 0 {
		au = q
		av = eA
		D = aL
		R = cF
		bG = 1
		goto j
	}
	goto W
bR:
	if cg != 0 {
		goto bS
	}
	cG = et + 1075
bT:
	h4 = *(*int32)(unsafe.Add(a, _consts[116]))
	aQ = h4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto bU
	}
	h5 = 18600196
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	if aQ == H {
		goto bV
	}
	ev = H
bW:
	*(*int32)(unsafe.Add(a, _consts[116])) = ev
	if H == -1 {
		aQ = H
		goto X
	}
	if aQ != H {
		aQ = H
		goto X
	}
	h6 = 18600196
	h7 = *(*int32)(unsafe.Add(a, uint32(H)))
	ew = *(*int32)(unsafe.Add(a, _consts[116]))
	if ew == -1 {
		goto bX
	}
	ex = ew
bY:
	*(*int32)(unsafe.Add(a, _consts[116])) = ex
	bE = H
bZ:
	*(*int32)(unsafe.Add(a, uint32(bE+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(bE+12))) = 4294967296
	ez = 0
	au = cG + q
	av = bE
	D = cG + aL
	R = ez
	bG = ez
	goto j
aR:
	cF = 1
	if cD&cF == 0 {
		goto bP
	}
	aT = aP
	as = G
	goto f
e:
	et = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(d <= 14)&base.B2i32(0 <= et) != 0 {
		goto W
	}
	if by != 0 {
		goto bR
	}
	eu = 0
	au = q
	av = eu
	D = aL
	R = 1
	bG = eu
	goto j
aG:
	ea = int32(uint32(d) >> 4)
	eb = 3
	if d&256 == 0 {
		goto b0
	}
	co = ea & 15
	cp = eb
	hx = base.F64_div(y, float64(1e+256))
b1:
	hy = *(*float64)(unsafe.Add(a, uint32(d&15<<(uint(eb)%32))+uint32(_consts[112])))
	if co != 0 {
		goto b2
	}
	hz = hy
	ed = cp
b3:
	aF = base.F64_div(hx, hz)
	aO = ed
	goto p
b0:
	co = ea
	cp = 2
	hx = y
	goto b1
b2:
	dQ = hy
	cq = co
	cr = 17939872
	cs = cp
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq&1 != 0 {
		goto b5
	}
	dR = dQ
	ct = cs
b6:
	ec = int32(uint32(cq) >> 1)
	if ec != 0 {
		dQ = dR
		cq = ec
		cr = cr + 8
		cs = ct
		goto b4
	}
	hz = dR
	ed = ct
	goto b3
b5:
	jD = *(*float64)(unsafe.Add(a, uint32(cr)))
	dR = base.F64_mul(dQ, jD)
	ct = cs + 1
	goto b6
aH:
	aF = y
	aO = cu
	goto p
aJ:
	jF = *(*float64)(unsafe.Add(a, uint32(cw)))
	dT = base.F64_mul(dS, jF)
	cy = cx + 1
	goto aK
q:
	an = aF
	ej = aO
	G = d
	Q = z
	goto aL
aM:
	ek = 0
	hB = base.F64_add(an, float64(-5))
	if base.F64_lt(cd, hB) != 0 {
		goto b7
	}
	if base.F64_lt(hB, base.F64_neg(cd)) == 0 {
		goto e
	}
	Z = g
	aa = 0
	ab = ek
	goto c
b7:
	b4 = g
	b5 = 0
	b6 = ek
	b7 = G
	goto i
aN:
	el = base.I32_trunc_sat_f64_s(an)
	hZ = el + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hZ)
	hD = base.F64_sub(an, base.F64_convert_i32_s(el))
	hE = base.F64_sub(base.F64_div(float64(0.5), hC), cd)
	if base.F64_lt(hD, hE) != 0 {
		aj = bA
		ak = c
		aD = l3
		C = g
		al = l5
		aE = G
		am = e
		goto g
	}
	em = 1
	if Q <= em {
		goto b8
	}
	en = Q
b9:
	dU = hD
	bB = bA
	cz = en - 1
	dV = hE
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.F64_lt(base.F64_sub(float64(1), dU), dV) != 0 {
		aT = bB
		as = G
		goto f
	}
	if cz == 0 {
		goto e
	}
	hF = float64(10)
	hG = base.F64_mul(dU, hF)
	eo = base.I32_trunc_sat_f64_s(hG)
	h0 = eo + 48
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(h0)
	ep = 1
	eq = bB + ep
	hH = base.F64_sub(hG, base.F64_convert_i32_s(eo))
	hI = base.F64_mul(dV, hF)
	if base.F64_lt(hH, hI) == 0 {
		dU = hH
		bB = eq
		cz = cz - ep
		dV = hI
		goto ca
	}
	aj = eq
	ak = c
	aD = l3
	C = g
	al = l5
	aE = G
	am = e
	goto g
b8:
	en = em
	goto b9
aP:
	cC = er
	goto aQ
bS:
	cG = 54 - d3
	goto bT
bU:
	h8 = *(*int32)(unsafe.Add(a, _consts[118]))
	aR = h8
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((aR-18600256)>>3+4) {
		goto cc
	}
	h9 = 18570076
	ar = *(*int32)(unsafe.Add(a, _consts[118]))
	if aR == ar {
		goto cd
	}
	ey = ar
ce:
	*(*int32)(unsafe.Add(a, _consts[118])) = ey
	if aR != ar {
		aR = ar
		goto cb
	}
	if ar != 0 {
		cH = ar
		goto cf
	}
cc:
	m.StepsLeft = b - 1
	ia = Fn7300(m, 32)
	a = m.M
	b = m.StepsLeft
	cH = ia
cf:
	*(*int64)(unsafe.Add(a, uint32(cH+4))) = 8589934593
	bE = cH
	goto bZ
bV:
	ev = -1
	goto bW
bX:
	ex = h7
	goto bY
cd:
	ey = aR + 32
	goto ce
bQ:
	au = q
	av = eA
	D = aL
	R = cF
	bG = 1
	goto j
bM:
	bF = cJ
	eC = z - 1
	hM = dX
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = base.F64_mul(hM, float64(10))
	cK = base.I32_trunc_sat_f64_s(base.F64_div(hN, ao))
	id = cK + 48
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(id)
	dY = base.F64_sub(hN, base.F64_mul(base.F64_convert_i32_s(cK), ao))
	if base.F64_eq(dY, float64(0)) != 0 {
		goto ch
	}
	eD = 1
	eE = bF + eD
	eF = eC - eD
	if eF != 0 {
		bF = eE
		eC = eF
		hM = dY
		goto cg
	}
	aS = eE
	eG = cK
	dZ = dY
	goto bN
ch:
	ac = bF + 1
	ad = c
	ae = l3
	af = g
	ag = l5
	ah = d
	ai = e
	goto b
bO:
	aT = aS
	as = d
	goto f
bL:
	eJ = 1
	ih = eI + eJ
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ih)
	aj = at + eJ
	ak = c
	aD = l3
	C = g
	al = l5
	aE = as
	am = e
	goto g
aZ:
	bH = q
	goto a0
a1:
	aw = g
	S = av
	goto k
ci:
	m.StepsLeft = b - 1
	Fn7301(m, g)
	a = m.M
	b = m.StepsLeft
	aw = cN
	S = bI
	goto k
a2:
	m.StepsLeft = b - 1
	bI = Fn5997(m, av, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cN = Fn5998(m, bI, g)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		aw = cN
		S = bI
		goto k
	}
	cO = g + 4
	ii = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 15 < ii {
		goto ci
	}
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cO)))
	eK = ij << 2
	aV = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[117]))) = aV
	if aV == -1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	ik = *(*int32)(unsafe.Add(a, uint32(cO)))
	eL = ik << 2
	cP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[117])))
	il = base.B2i32(aV == cP)
	if aV == cP {
		goto cj
	}
	eM = cP
ck:
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[117]))) = eM
	if il == 0 {
		goto Y
	}
	aw = cN
	S = bI
	goto k
cj:
	eM = g
	goto ck
a3:
	ir = *(*int32)(unsafe.Add(a, _consts[118]))
	aX = ir
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((aX-18600256)>>3+4) {
		goto cm
	}
	is = 18570076
	ax = *(*int32)(unsafe.Add(a, _consts[118]))
	if aX == ax {
		goto cn
	}
	eQ = ax
co:
	*(*int32)(unsafe.Add(a, _consts[118])) = eQ
	if aX != ax {
		aX = ax
		goto cl
	}
	if ax != 0 {
		cQ = ax
		goto cp
	}
cm:
	m.StepsLeft = b - 1
	it = Fn7300(m, 32)
	a = m.M
	b = m.StepsLeft
	cQ = it
cp:
	*(*int64)(unsafe.Add(a, uint32(cQ+4))) = 8589934593
	aY = cQ
	goto a8
a4:
	eN = -1
	goto a5
a6:
	eP = iq
	goto a7
cn:
	eQ = aX + 32
	goto co
a9:
	m.StepsLeft = b - 1
	iu = Fn5997(m, aY, bw)
	a = m.M
	b = m.StepsLeft
	bJ = iu
	goto ba
bb:
	eV = 16
	eW = bJ + eV
	iv = *(*int32)(unsafe.Add(a, uint32(eW)))
	aZ = *(*int32)(unsafe.Add(a, uint32(eW+iv<<2)))
	iw = base.B2i32(uint32(aZ) < 65536)
	if uint32(aZ) < 65536 {
		goto cq
	}
	cS = 0
cr:
	if uint32(aZ) < 65536 {
		goto cs
	}
	ay = aZ
ct:
	ix = base.B2i32(uint32(ay) < 16777216)
	if uint32(ay) < 16777216 {
		goto cu
	}
	cT = cS
cv:
	if uint32(ay) < 16777216 {
		goto cw
	}
	az = ay
cx:
	iy = base.B2i32(uint32(az) < 268435456)
	if uint32(az) < 268435456 {
		goto cy
	}
	cU = cT
cz:
	if uint32(az) < 268435456 {
		goto cA
	}
	aA = az
cB:
	iz = base.B2i32(uint32(aA) < 1073741824)
	if uint32(aA) < 1073741824 {
		goto cC
	}
	cV = cU
cD:
	if uint32(aA) < 1073741824 {
		goto cE
	}
	cW = aA
cF:
	if uint32(cW) < 1073741824 {
		goto cG
	}
	eX = cV + 1
cH:
	if cW < 0 {
		goto cI
	}
	eY = eX
cJ:
	eZ = 32 - eY
	goto bc
cq:
	cS = eV
	goto cr
cs:
	ay = aZ << 16
	goto ct
cu:
	cT = cS | 8
	goto cv
cw:
	az = ay << 8
	goto cx
cy:
	cU = cT | 4
	goto cz
cA:
	aA = az << 4
	goto cB
cC:
	cV = cU | 2
	goto cD
cE:
	cW = aA << 2
	goto cF
cG:
	eX = 32
	goto cH
cI:
	eY = cV
	goto cJ
bd:
	a0 = 32 - e0
	goto be
bf:
	cX = a0 - 4
	bL = cX + bK
	bM = cR + cX
	bN = cX + aU
	goto K
bg:
	m.StepsLeft = b - 1
	iA = Fn5999(m, aw, bM)
	a = m.M
	b = m.StepsLeft
	T = iA
	goto bh
bi:
	m.StepsLeft = b - 1
	iB = Fn5999(m, bJ, bL)
	a = m.M
	b = m.StepsLeft
	h = iB
	goto bj
l:
	i = T
	l = S
	r = d
	U = z
	goto L
bk:
	bO = cZ << 2
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T+bO+16)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bO+e2)))
	if e4 != e5 {
		goto cL
	}
	e6 = bO - 4
	if uint32(T+20) < uint32(T+e6+20) {
		bO = e6
		goto cK
	}
	goto l
cL:
	if uint32(e5) <= uint32(e4) {
		goto l
	}
	goto bl
bn:
	if U < 0 {
		Z = i
		aa = h
		ab = l
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn5995(m, h, 5, 0)
	a = m.M
	b = m.StepsLeft
	e9 = 16
	c0 = *(*int32)(unsafe.Add(a, uint32(i+e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(V+e9)))
	if c0 == fa {
		goto cM
	}
	if 0 < c0-fa {
		b4 = i
		b5 = V
		b6 = l
		b7 = r
		goto i
	}
	Z = i
	aa = V
	ab = l
	goto c
cM:
	bP = c0 << 2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 16
	fc = *(*int32)(unsafe.Add(a, uint32(bP+i+fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(bP+V+fb)))
	if fc != fd {
		goto cO
	}
	fe = bP - 4
	if uint32(i+20) < uint32(i+fe+20) {
		bP = fe
		goto cN
	}
	Z = i
	aa = V
	ab = l
	goto c
cO:
	if uint32(fc) < uint32(fd) {
		Z = i
		aa = V
		ab = l
		goto c
	}
	b4 = i
	b5 = V
	b6 = l
	b7 = r
	goto i
n:
	b2 = b1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = b2 - 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dH != 57 {
		goto cQ
	}
	if c != dG {
		b2 = dG
		goto cP
	}
	jd = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(jd)
	v = c + 1
	w = bl
	n = h
	j = bm
	k = bn
	x = r + 1
	goto a
x:
	jc = 57
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(jc)
	bl = dF
	b1 = o + 1
	bm = t
	bn = u
	goto n
d:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Y)
	v = o + 1
	w = X
	n = h
	j = t
	k = u
	x = r
	goto a
y:
	if p == 57 {
		dF = F
		goto x
	}
	X = F
	Y = E + 49
	goto d
cR:
	if dB-gH <= 0 {
		X = F
		Y = p
		goto d
	}
	goto y
Z:
	m.StepsLeft = b - 1
	L = Fn5999(m, gP, 1)
	a = m.M
	b = m.StepsLeft
	gR = 16
	dD = *(*int32)(unsafe.Add(a, uint32(L+gR)))
	gS = h + gR
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if dD == gT {
		goto cS
	}
	if 0 < dD-gT {
		bl = L
		b1 = bi
		bm = bj
		bn = bk
		goto n
	}
aa:
	dE = bi + 1
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = dE - 1
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(dE-2))))
	if jb == 48 {
		dE = gX
		goto cT
	}
	v = gX
	w = L
	n = h
	j = bj
	k = bk
	x = r
	goto a
bo:
	ff = 1
	if U <= ff {
		goto cU
	}
	fg = U
cV:
	a1 = c
	s = i
	c1 = fg - 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = 0
	fh = 16
	fi = *(*int32)(unsafe.Add(a, uint32(s+fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(h+fh)))
	if fi < fj {
		a6 = 0
		goto o
	}
	fk = 20
	A = s + fk
	fl = 1
	a2 = fj - fl
	fm = a2 << 2
	c2 = A + fm
	fn = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = h + fk
	c4 = c3 + fm
	iD = *(*int32)(unsafe.Add(a, uint32(c4)))
	fo = iD + fl
	bQ = base.I32_div_u_s(fn, fo)
	if uint32(fn) < uint32(fo) {
		a4 = fi
		a5 = a2
		goto ab
	}
	bR = A
	c5 = c3
	hh = hg
	hi = hg
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int64(*(*uint32)(unsafe.Add(a, uint32(bR))))
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(c5))))
	hj = jv*base.I64_extend_i32_u(bQ) + hi
	hk = ju - (hh + hj&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bR))) = uint32(hk)
	fp = 4
	hl = 32
	fq = c5 + fp
	if uint32(fq) <= uint32(c4) {
		bR = bR + fp
		c5 = fq
		hh = int64(uint64(hk)>>(uint(hl)%64)) & 1
		hi = int64(uint64(hj) >> (uint(hl) % 64))
		goto cX
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if iE != 0 {
		goto cY
	}
	fr = c2 - 4
	if uint32(fr) <= uint32(A) {
		goto cZ
	}
	c6 = a2
	c7 = fr
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if iG != 0 {
		a3 = c6
		goto ac
	}
	fs = c6 - 1
	ft = c7 - 4
	if uint32(A) < uint32(ft) {
		c6 = fs
		c7 = ft
		goto c0
	}
	a3 = fs
ac:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = a3
	a4 = a3
	a5 = a3
ab:
	fu = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if fu == a4 {
		goto c1
	}
	if a4-fu < 0 {
		a6 = bQ
		goto o
	}
ad:
	bS = A
	da = c3
	hm = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(da))))
	hn = jw - (hm + jx)
	*(*uint32)(unsafe.Add(a, uint32(bS))) = uint32(hn)
	fz = 4
	fA = da + fz
	if uint32(fA) <= uint32(c4) {
		bS = bS + fz
		da = fA
		hm = int64(uint64(hn)>>32) & 1
		goto c2
	}
	fB = bQ + 1
	fC = A + a5<<2
	iH = *(*int32)(unsafe.Add(a, uint32(fC)))
	if iH != 0 {
		a6 = fB
		goto o
	}
	fD = fC - 4
	if uint32(fD) <= uint32(A) {
		dd = a5
		goto ae
	}
	db = fD
	dc = a5
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = *(*int32)(unsafe.Add(a, uint32(db)))
	if iI != 0 {
		dd = dc
		goto ae
	}
	fE = dc - 1
	fF = db - 4
	if uint32(A) < uint32(fF) {
		db = fF
		dc = fE
		goto c3
	}
	dd = fE
ae:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = dd
	a6 = fB
o:
	fG = a6 + 48
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(fG)
	iJ = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if iJ != 0 {
		goto af
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if 2 <= iK {
		goto af
	}
	v = a1 + 1
	w = s
	n = h
	j = l
	k = 0
	x = r
	goto a
cU:
	fg = ff
	goto cV
c4:
	gP = s
	bi = a1 + 1
	bj = l
	gQ = fG
	bk = 0
	goto Z
cY:
	iF = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a4 = iF
	a5 = a2
	goto ab
cZ:
	a3 = a2
	goto ac
c1:
	fv = a4 << 2
	fw = A + fv
	c8 = h + fv + 16
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = fw - 4
	fx = *(*int32)(unsafe.Add(a, uint32(c9)))
	fy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if fx != fy {
		goto c6
	}
	if uint32(A) < uint32(c9) {
		fw = c9
		c8 = c8 - 4
		goto c5
	}
	goto ad
c6:
	if uint32(fy) <= uint32(fx) {
		goto ad
	}
	a6 = bQ
	goto o
af:
	if c1 == 0 {
		goto c4
	}
	fH = 1
	m.StepsLeft = b - 1
	iL = Fn5995(m, s, 10, 0)
	a = m.M
	b = m.StepsLeft
	a1 = a1 + fH
	s = iL
	c1 = c1 - fH
	goto cW
bp:
	fJ = l
	a7 = l
	goto bq
br:
	W = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if 16 <= W {
		goto c7
	}
	a8 = W << 2
	iM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117])))
	a9 = iM
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		goto c8
	}
	J = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117])))
	if J == a9 {
		goto c9
	}
	fK = J
da:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117]))) = fK
	if J == -1 {
		a9 = J
		goto ag
	}
	if J != a9 {
		a9 = J
		goto ag
	}
	iN = *(*int32)(unsafe.Add(a, uint32(J)))
	fL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117])))
	if fL == -1 {
		goto db
	}
	fM = fL
dc:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117]))) = fM
	di = J
dd:
	fQ = di + 12
	*(*int64)(unsafe.Add(a, uint32(fQ))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	dj = iR<<2 + 8
	if dj == 0 {
		goto ah
	}
	if dj == 0 {
		goto ah
	}
	base.MemoryCopy(m, fQ, a7+12, dj)
ah:
	m.StepsLeft = b - 1
	iS = Fn5999(m, di, 1)
	a = m.M
	b = m.StepsLeft
	fR = iS
	goto bs
ai:
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = fP
	*(*int32)(unsafe.Add(a, uint32(bT+4))) = W
	di = bT
	goto dd
z:
	m.StepsLeft = b - 1
	iQ = Fn7300(m, dh&-8)
	a = m.M
	b = m.StepsLeft
	bT = iQ
	fP = dg
	goto ai
c7:
	dg = int32(1) << (uint(W) % 32)
	dh = int32(int64(int32(4)<<(uint(W)%32)) + int64(int32(27)))
	goto z
c8:
	de = int32(1) << (uint(W) % 32)
	df = int32(int64(int32(4)<<(uint(W)%32)) + int64(int32(27)))
	fN = int32(uint32(df) >> 3)
	iO = *(*int32)(unsafe.Add(a, _consts[118]))
	ba = iO
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((ba-18600256)>>3+fN) {
		dg = de
		dh = df
		goto z
	}
	iP = 18570076
	aB = *(*int32)(unsafe.Add(a, _consts[118]))
	if aB == ba {
		goto df
	}
	fO = aB
dg:
	*(*int32)(unsafe.Add(a, _consts[118])) = fO
	if aB != ba {
		ba = aB
		goto de
	}
	if aB != 0 {
		bT = aB
		fP = de
		goto ai
	}
	dg = de
	dh = df
	goto z
c9:
	fK = -1
	goto da
db:
	fM = iN
	goto dc
df:
	fO = ba + fN<<3
	goto dg
bu:
	iV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	be = iV
	bf = bc
	goto N
bv:
	bd = bc
	goto O
bx:
	f8 = be << 2
	f9 = B + f8
	dq = h + f8 + 16
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = f9 - 4
	ga = *(*int32)(unsafe.Add(a, uint32(dr)))
	gb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if ga != gb {
		goto di
	}
	if uint32(B) < uint32(dr) {
		f9 = dr
		dq = dq - 4
		goto dh
	}
	goto P
di:
	if uint32(gb) <= uint32(ga) {
		goto P
	}
	E = bU
	goto m
bB:
	if uint32(gr) < uint32(gs) {
		goto dj
	}
	gt = 1
dk:
	bg = gt
	goto R
dj:
	gt = -1
	goto dk
bD:
	if uint32(gx) < uint32(gy) {
		goto dl
	}
	gz = 1
dm:
	dy = gz
	goto bE
dl:
	gz = -1
	goto dm
bF:
	m.StepsLeft = b - 1
	Fn7301(m, K)
	a = m.M
	b = m.StepsLeft
	aC = bY
	goto T
bG:
	gD = K
	goto bH
V:
	if 0 <= bg {
		goto dn
	}
do:
	i6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if i6 == 0 {
		goto dp
	}
	if aC <= 0 {
		X = f
		Y = p
		goto d
	}
dq:
	m.StepsLeft = b - 1
	F = Fn5999(m, f, 1)
	a = m.M
	b = m.StepsLeft
	gF = 16
	dB = *(*int32)(unsafe.Add(a, uint32(F+gF)))
	gG = h + gF
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if dB != gH {
		goto cR
	}
	bZ = dB << 2
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bZ+F+16)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bZ+gG)))
	if gI != gJ {
		goto ds
	}
	gK = bZ - 4
	if uint32(F+20) < uint32(F+gK+20) {
		bZ = gK
		goto dr
	}
	if E&1 == 0 {
		X = F
		Y = p
		goto d
	}
	goto y
bI:
	gE = E + 49
	goto bJ
aj:
	if 0 < aC {
		goto dt
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	dC = o + 1
	if bb == U {
		gP = f
		bi = dC
		bj = t
		gQ = p
		bk = u
		goto Z
	}
	m.StepsLeft = b - 1
	gL = Fn5995(m, f, 10, 0)
	a = m.M
	b = m.StepsLeft
	if t == u {
		goto du
	}
	gN = 10
	gO = 0
	m.StepsLeft = b - 1
	i9 = Fn5995(m, u, gN, gO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ja = Fn5995(m, t, gN, gO)
	a = m.M
	b = m.StepsLeft
	f = gL
	o = dC
	t = ja
	u = i9
	bb = bb + 1
	goto M
dn:
	if P == 1 {
		goto aj
	}
	if bg|fT != 0 {
		goto aj
	}
	goto do
dp:
	if aC <= 0 {
		X = f
		Y = p
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if 1 < i7 {
		goto dq
	}
	X = f
	Y = p
	goto d
ds:
	if uint32(gJ) <= uint32(gI) {
		goto y
	}
	X = F
	Y = p
	goto d
dt:
	if p == 57 {
		dF = f
		goto x
	}
	i8 = E + 49
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(i8)
	v = o + 1
	w = f
	n = h
	j = t
	k = u
	x = r
	goto a
du:
	m.StepsLeft = b - 1
	gM = Fn5995(m, t, 10, 0)
	a = m.M
	b = m.StepsLeft
	f = gL
	o = dC
	t = gM
	u = gM
	bb = bb + 1
	goto M
cS:
	b0 = dD << 2
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b0+L+16)))
	gV = *(*int32)(unsafe.Add(a, uint32(b0+gS)))
	if gU != gV {
		goto dw
	}
	gW = b0 - 4
	if uint32(L+20) < uint32(L+gW+20) {
		b0 = gW
		goto dv
	}
	if gQ&1 != 0 {
		bl = L
		b1 = bi
		bm = bj
		bn = bk
		goto n
	}
	goto aa
dw:
	if uint32(gV) <= uint32(gU) {
		bl = L
		b1 = bi
		bm = bj
		bn = bk
		goto n
	}
	goto aa
cQ:
	gY = 0
	if bG&base.B2i32(dH&1 == gY) == gY {
		goto dx
	}
dy:
	v = b2
	w = bl
	n = h
	j = bm
	k = bn
	x = r
	goto a
dx:
	gZ = 1
	je = dH + gZ
	*(*uint8)(unsafe.Add(a, uint32(b2-gZ))) = uint8(je)
	goto dy
aY:
	Z = g
	aa = 0
	ab = b3
	goto c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(dI)))
	g2 = jh << 2
	bo = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[117]))) = bo
	if bo == -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	ji = *(*int32)(unsafe.Add(a, uint32(dI)))
	g3 = ji << 2
	dJ = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[117])))
	if bo == dJ {
		goto dz
	}
	g4 = dJ
dA:
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[117]))) = g4
	if bo != dJ {
		goto t
	}
	goto H
dz:
	g4 = n
	goto dA
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dK)))
	g5 = jk << 2
	bp = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[117]))) = bp
	if bp == -1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	jl = *(*int32)(unsafe.Add(a, uint32(dK)))
	g6 = jl << 2
	dL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[117])))
	if bp == dL {
		goto dB
	}
	g7 = dL
dC:
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[117]))) = g7
	if bp != dL {
		goto v
	}
	goto u
dB:
	g7 = k
	goto dC
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dM)))
	g8 = jn << 2
	bq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[117]))) = bq
	if bq == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	jo = *(*int32)(unsafe.Add(a, uint32(dM)))
	g9 = jo << 2
	dN = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[117])))
	jp = base.B2i32(bq == dN)
	if bq == dN {
		goto dD
	}
	ha = dN
dE:
	*(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[117]))) = ha
	if jp == 0 {
		goto w
	}
	ac = v
	ad = c
	ae = l3
	af = w
	ag = l5
	ah = x
	ai = e
	goto b
dD:
	ha = j
	goto dE
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dO)))
	hb = jr << 2
	br = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[117]))) = br
	if br == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	js = *(*int32)(unsafe.Add(a, uint32(dO)))
	hc = js << 2
	dP = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[117])))
	if br == dP {
		goto dF
	}
	hd = dP
dG:
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[117]))) = hd
	if br != dP {
		goto r
	}
	goto F
dF:
	hd = C
	goto dG
}
func Fn6777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l1
	return
}
