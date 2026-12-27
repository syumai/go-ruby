package p59

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p49"
	"math"
	"unsafe"
)

func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, gM, gN, gO, gP, gQ, I, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, e, c, ab, eG, C, B, w, eH, z, u, v, g2, g3, g4 int32
	var g5, g6, g7, g8, g, g9, eI, eJ, cA, Q, ha, eK, eL, hb, hc, hd int32
	var he, hf, cB, hg, hh, E, eM, hi, hj, hk, hl, hm, hn, ho, ai, hp int32
	var cC, hq, hr, eN, eO, cD, hs, eP, ht, hu, eQ, hv, hw, aj, hx, hy int32
	var eR, hz, hA, hB, hC, hD, hE, hF, hG, hH, eS, hI, hJ, eT, hK, aw int32
	var ax, hL, hM, hN, hO, hP, hQ, cE, hR, hS, hT, hU, hV, bp, hW, eU int32
	var eV, eW, cF, cG, hX, ay, hY, hZ, h0, h1, h2, az, h3, h4, h5, h6 int32
	var h7, aA, ak, eX, eY, cH, h8, h9, ia, ib, ic, id, ie, bq, ig, ih int32
	var eZ, ii, ij, cI, V, ik, br, il, e0, im, in, bs, io, ip, bt, iq int32
	var ir, e1, is, cJ, it, iu, iv, cK, cL, cM, iw, e2, ix, iy, iz, cN int32
	var cO, cP, cQ, cR, iA, iB, iC, iD, iE, iF, aB, iG, iH, iI, e3, iJ int32
	var iK, e4, f, cS, iL, bu, iM, iN, aC, iO, e5, iP, e6, iQ, iR, cT int32
	var iS, cU, iT, iU, bv, iV, iW, iX, cV, iY, bw, iZ, i0, aD, i1, e7 int32
	var i2, e8, i3, i4, cW, i5, cX, i6, i7, bx, i8, i9, ja, by, jb, jc int32
	var jd, aE, je, e9, jf, jg, jh, cY, ji, cZ, jj, jk, bz, jl, jm, jn int32
	var bA, jo, jp, jq, aF, jr, fa, js, jt, ju, c0, jv, c1, jw, jx, bB int32
	var jy, jz, jA, bC, jB, jC, jD, aG, jE, fb, jF, jG, jH, c2, jI, c3 int32
	var jJ, jK, bD, jL, jM, jN, bE, jO, jP, jQ, aH, jR, fc, jS, jT, jU int32
	var c4, jV, c5, jW, jX, bF, jY, jZ, j0, y, j1, j2, aI, j3, fd, j4 int32
	var j5, j6, c6, j7, c7, j8, j9, bG, ka, kb, kc, A, kd, ke, aJ, kf int32
	var fe, kg, kh, ki, c8, kj, c9, kk, kl, bH, km, kn, ko, bI, kp, kq int32
	var kr, D, ks, kt, aK, ku, ff, kv, kw, kx, da, ky, db, kz, kA, bJ int32
	var kB, kC, kD, dc, kE, kF, aL, fg, kG, fh, kH, kI, kJ, kK, kL, dd int32
	var kM, kN, kO, bK, bL, fi, kP, kQ, kR, kS, kT, kU, kV, fj, kW, kX int32
	var bM, kY, kZ, bN, k0, fk, k1, k2, de, k3, fl, k4, k5, k6, k7, k8 int32
	var k9, la, df, lb, lc, ld, fm, le, dg, lf, lg, bO, lh, fn, li, lj int32
	var fo, fp, lk, ll, aM, lm, fq, ln, lo, lp, dh, lq, di, lr, ls, bP int32
	var lt, lu, lv, dj, lw, lx, aN, fr, ly, fs, lz, lA, lB, lC, lD, dk int32
	var lE, lF, lG, bQ, bR, ft, lH, lI, lJ, lK, lL, lM, lN, fu, lO, lP int32
	var bS, lQ, lR, bT, lS, fv, lT, lU, dl, lV, fw, lW, lX, lY, lZ, l3 int32
	var l4, l5, dm, l6, l7, l8, fx, l9, dn, ma, mb, bU, mc, fy, md, me int32
	var fz, fA, mf, mg, aO, mh, fB, mi, mj, mk, do, ml, dp, mm, mn, bV int32
	var mo, mp, mq, dq, mr, ms, aP, fC, mt, fD, mu, mv, mw, mx, my, dr int32
	var mz, mA, mB, bW, bX, fE, mC, mD, mE, mF, mG, mH, mI, fF, mJ, mK int32
	var bY, mL, mM, bZ, mN, fG, mO, mP, ds, mQ, fH, mR, mS, mT, mU, mV int32
	var mW, mX, dt, mY, mZ, m0, fI, m1, du, m2, m3, b0, m4, fJ, m5, m6 int32
	var dv, m7, dw, m8, fK, m9, na, nb, nc, nd, dx, ne, nf, ng, b1, b2 int32
	var fL, nh, ni, nj, nk, nl, nm, nn, fM, no, np, b3, nq, nr, b4, ns int32
	var fN, nt, nu, dy, nv, fO, nw, nx, ny, nz, nA, nB, nC, dz, nD, nE int32
	var nF, fP, nG, dA, nH, nI, b5, nJ, nK, nL, b6, nM, dB, nN, nO, nP int32
	var nQ, nR, dC, nS, nT, nU, aQ, aR, fQ, nV, nW, nX, nY, nZ, n0, n1 int32
	var fR, n2, n3, fS, aS, fT, n4, fU, n5, b7, n6, fV, fW, n7, n8, fX int32
	var fY, n9, oa, ob, oc, od, oe, of, dD, og, oh, oi, fZ, oj, b8, ok int32
	var f0, dE, ol, f1, om, on, oo, op, oq, dF, or, os, ot, b9, ca, f2 int32
	var ou, ov, ow, ox, oy, oz, oA, f3, oB, oC, cb, oD, oE, cc, oF, f4 int32
	var oG, oH, dG, oI, f5, oJ, oK, oL, oM, oN, oO, oP, dH, oQ, oR, oS int32
	var f6, oT, dI, oU, oV, cd, oW, oX, oY, dJ, oZ, ac, R, S, T, o0 int32
	var o1, o2, ce, o3, o4, o5, cf, o6, o7, o8, f7, aT, ad, N, x, o9 int32
	var pa, aU, pb, f8, pc, pd, pe, dK, pf, dL, pg, ph, cg, pi, pj, pk int32
	var al, f9, pl, ch, pm, pn, po, pp, ga, F, pq, pr, aV, ps, gb, pt int32
	var pu, pv, dM, pw, dN, px, py, ci, pz, pA, pB, am, gc, pC, cj, pD int32
	var pE, pF, pG, gd, U, pH, pI, aW, pJ, ge, pK, pL, pM, dO, pN, dP int32
	var pO, pP, ck, pQ, pR, pS, an, gf, pT, ao, pU, pV, pW, pX, gg, W int32
	var pY, X, ae, dQ, ap, gh, pZ, aX, K, L, cl, H, p0, gi, p1, p2 int32
	var p3, dR, p4, dS, p5, p6, cm, aY, p7, p8, p9, aZ, qa, cn, qb, qc int32
	var gj, qd, qe, gk, O, qf, qg, a0, a1, qh, gl, qi, qj, qk, dT, ql int32
	var dU, qm, qn, co, qo, qp, qq, Y, qr, a2, qs, cp, qt, qu, qv, qw int32
	var gm, a3, qx, gn, dV, dW, qy, a4, qz, qA, qB, qC, qD, a5, qE, qF int32
	var qG, qH, qI, a6, aq, gp, gq, dX, qJ, qK, qL, qM, qN, qO, qP, cq int32
	var qQ, qR, gr, qS, qT, dY, Z, qU, cr, qV, gs, qW, qX, cs, qY, qZ int32
	var ct, q0, q1, gt, q2, dZ, q3, q4, q5, d0, d1, d2, q6, gu, q7, q8 int32
	var q9, d3, d4, d5, d6, d7, ra, rb, rc, rd, re, rf, a7, rg, rh, ri int32
	var rj, d8, aa, rk, cu, cv, rl, rm, rn, ro, rp, af, gv, gw, gx, gy int32
	var gz, a8, cw, a9, ba, rq, gA, rr, rs, rt, ru, rv, d9, rw, rx, G int32
	var gB, ry, rz, rA, rB, rC, rD, rE, ar, rF, ea, rG, rH, gC, gD, eb int32
	var rI, gE, rJ, rK, gF, rL, rM, as, rN, rO, gG, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, gH, rY, rZ, gI, r0, bb, bc, r1, r2, r3, r4, r5 int32
	var r6, ec, r7, r8, r9, sa, sb, at, sc, sd, ed, se, ee, ef, eg, eh int32
	var ei, ej, ek, el, sf, sg, cx, sh, si, sj, gJ, em, en, eo, ep, eq int32
	var er, es, et, sk, sl, cy, sm, sn, so, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, sp, sq, eu, sr, ss, st, h, i, j, k, l, n, o, p int32
	var q, r, s, su, sv, sw, sx, sy, sz, J, sA, sB, sC int32
	var sD, ev, sE, ag, sF, sG, ew, ex, sH, ey, ez, gK, sI, bm, au, d float64
	var sJ, ah, sK, sL, eA, eB, sM, eC, eD, gL, sN, bn, av, cz, eE, eF float64
	var bo, t float64
	_, _ = ix, q7
	P = 0
	gM = m.G1
	if gM == 2 {
		goto x
	}
	e = l0
	c = l1
	ab = l2
	eG = P
	C = P
	B = P
	w = P
	eH = P
	z = P
	u = P
	v = P
	ev = float64(0)
y:
	g2 = m.G1
	if g2 == 2 {
		goto z
	}
	g = P
A:
	g9 = m.G1
	if g9 == 0 {
		goto B
	}
	cA = eG
	Q = eH
C:
	ha = m.G1
	eK = 0
	if base.B2i32(ha == eK)|base.B2i32(g == eK) != 0 {
		goto D
	}
	d = ev
E:
	hV = m.G1
	if hV != 0 {
		goto F
	}
	bp = base.F64_ne(d, d)
G:
	hW = m.G1
	if hW == 0 {
		goto H
	}
	cG = bp
I:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	iK = m.G1
	if iK != 0 {
		goto L
	}
	e4 = 4598323
M:
	f = e4
	cS = cG
k:
	iL = m.G1
	if iL != 0 {
		goto N
	}
	bu = base.B2i32(c == 2)
O:
	iM = m.G1
	if iM == 0 {
		goto P
	}
	aC = bu
Q:
	iO = m.G1
	if aC != 0 {
		goto R
	}
	e5 = 1
S:
	if e5 != 0 {
		goto T
	}
	cU = aC
U:
	iT = m.G1
	if iT == 0 {
		goto V
	}
	bv = cU
W:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	cV = bv
Y:
	iY = m.G1
	if iY != 0 {
		goto Z
	}
	bw = base.B2i32(cV != 2)
aa:
	iZ = m.G1
	if iZ == 0 {
		goto ab
	}
	aD = bw
ac:
	i1 = m.G1
	if aD != 0 {
		goto ad
	}
	e7 = 1
ae:
	if e7 != 0 {
		goto af
	}
	cX = aD
ag:
	i6 = m.G1
	if i6 == 0 {
		goto ah
	}
	bx = cX
ai:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
	by = bx
ak:
	jb = m.G1
	if jb == 0 {
		goto al
	}
	aE = by
am:
	je = m.G1
	if aE != 0 {
		goto an
	}
	e9 = 1
ao:
	if e9 != 0 {
		goto ap
	}
	cZ = aE
aq:
	jj = m.G1
	if jj == 0 {
		goto ar
	}
	bz = cZ
as:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
	bA = bz
au:
	jo = m.G1
	if jo == 0 {
		goto av
	}
	aF = bA
aw:
	jr = m.G1
	if aF != 0 {
		goto ax
	}
	fa = 1
ay:
	if fa != 0 {
		goto az
	}
	c1 = aF
aA:
	jw = m.G1
	if jw == 0 {
		goto aB
	}
	bB = c1
aC:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(g == 9) != 0 {
		goto aD
	}
	bC = bB
aE:
	jB = m.G1
	if jB == 0 {
		goto aF
	}
	aG = bC
aG:
	jE = m.G1
	if aG != 0 {
		goto aH
	}
	fb = 1
aI:
	if fb != 0 {
		goto aJ
	}
	c3 = aG
aK:
	jJ = m.G1
	if jJ == 0 {
		goto aL
	}
	bD = c3
aM:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(g == 11) != 0 {
		goto aN
	}
	bE = bD
aO:
	jO = m.G1
	if jO == 0 {
		goto aP
	}
	aH = bE
aQ:
	jR = m.G1
	if aH != 0 {
		goto aR
	}
	fc = 1
aS:
	if fc != 0 {
		goto aT
	}
	c5 = aH
aU:
	jW = m.G1
	if jW == 0 {
		goto aV
	}
	bF = c5
aW:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 13) != 0 {
		goto aX
	}
	y = C
aY:
	j1 = m.G1
	if j1 == 0 {
		goto aZ
	}
	aI = bF
a0:
	j3 = m.G1
	if aI != 0 {
		goto a1
	}
	fd = 1
a2:
	if fd != 0 {
		goto a3
	}
	c7 = aI
a4:
	j8 = m.G1
	if j8 == 0 {
		goto a5
	}
	bG = c7
a6:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(g == 15) != 0 {
		goto a7
	}
	A = B
a8:
	kd = m.G1
	if kd == 0 {
		goto a9
	}
	aJ = bG
ba:
	kf = m.G1
	if aJ != 0 {
		goto bb
	}
	fe = 1
bc:
	if fe != 0 {
		goto bd
	}
	c9 = aJ
be:
	kk = m.G1
	if kk == 0 {
		goto bf
	}
	bH = c9
bg:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 17) != 0 {
		goto bh
	}
	bI = bH
bi:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(g == 18) != 0 {
		goto bj
	}
	D = z
bk:
	ks = m.G1
	if ks == 0 {
		goto bl
	}
	aK = bI
bm:
	ku = m.G1
	if aK != 0 {
		goto bn
	}
	ff = 1
bo:
	if ff != 0 {
		goto bp
	}
	db = aK
bq:
	kz = m.G1
	if kz == 0 {
		goto br
	}
	bJ = db
bs:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(g == 20) != 0 {
		goto bt
	}
	dc = bJ
bu:
	kE = m.G1
	kF = m.G1
	if kF != 0 {
		goto bv
	}
	aL = base.B2i32(dc != 2)
bw:
	if aL != 0 {
		goto bx
	}
	fg = 1
by:
	if fg != 0 {
		goto bz
	}
	fp = aL
bA:
	lk = m.G1
	if lk == 0 {
		goto bB
	}
	aM = fp
bC:
	lm = m.G1
	if aM != 0 {
		goto bD
	}
	fq = 1
bE:
	if fq != 0 {
		goto bF
	}
	di = aM
bG:
	lr = m.G1
	if lr == 0 {
		goto bH
	}
	bP = di
bI:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(g == 24) != 0 {
		goto bJ
	}
	dj = bP
bK:
	lw = m.G1
	lx = m.G1
	if lx != 0 {
		goto bL
	}
	aN = base.B2i32(dj != 2)
bM:
	if aN != 0 {
		goto bN
	}
	fr = 1
bO:
	if fr != 0 {
		goto bP
	}
	fA = aN
bQ:
	mf = m.G1
	if mf == 0 {
		goto bR
	}
	aO = fA
bS:
	mh = m.G1
	if aO != 0 {
		goto bT
	}
	fB = 1
bU:
	if fB != 0 {
		goto bV
	}
	dp = aO
bW:
	mm = m.G1
	if mm == 0 {
		goto bX
	}
	bV = dp
bY:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(g == 28) != 0 {
		goto bZ
	}
	dq = bV
b0:
	mr = m.G1
	ms = m.G1
	if ms != 0 {
		goto b1
	}
	aP = base.B2i32(dq != 2)
b2:
	if aP != 0 {
		goto b3
	}
	fC = 1
b4:
	if fC != 0 {
		goto b5
	}
	dw = aP
b6:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 31) != 0 {
		goto b7
	}
	dA = dw
b8:
	nH = m.G1
	if nH == 0 {
		goto b9
	}
	b5 = dA
ca:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(g == 32) != 0 {
		goto cb
	}
	b6 = b5
cc:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 33) != 0 {
		goto cd
	}
	b8 = b6
ce:
	ok = m.G1
	if ok == 0 {
		goto cf
	}
	dE = b8
cg:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(g == 34) != 0 {
		goto ch
	}
	dI = dE
ci:
	oU = m.G1
	if oU == 0 {
		goto cj
	}
	cd = dI
ck:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(g == 35) != 0 {
		goto cl
	}
	dJ = cd
cm:
	oZ = m.G1
	if oZ == 0 {
		aT = dJ
		ad = y
		N = A
		x = D
		goto h
	}
	ac = dJ
	R = y
	S = A
	T = D
d:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(g == 36) != 0 {
		goto cn
	}
	ce = ac
co:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(g == 37) != 0 {
		goto cp
	}
	cf = ce
cq:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(g == 38) != 0 {
		goto cr
	}
	f7 = T
cs:
	aT = cf
	ad = R
	N = S
	x = f7
h:
	o9 = m.G1
	if o9 == 0 {
		goto ct
	}
	aU = aT
cu:
	pb = m.G1
	if aU != 0 {
		goto cv
	}
	f8 = 1
cw:
	if f8 != 0 {
		goto cx
	}
	dL = aU
cy:
	pg = m.G1
	if pg == 0 {
		goto cz
	}
	cg = dL
cA:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(g == 40) != 0 {
		goto cB
	}
	al = cg
cC:
	f9 = 1
	pl = m.G1
	if pl != 0 {
		goto cD
	}
	ch = base.B2i32(al&f9 == 0)
cE:
	pm = m.G1
	if ch|pm == 0 {
		F = al >> (uint(f9) % 32)
		goto cF
	}
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(g == 41) != 0 {
		goto cG
	}
	ga = al
cH:
	F = ga
cF:
	pq = m.G1
	if pq == 0 {
		goto cI
	}
	aV = ch
cJ:
	ps = m.G1
	if aV != 0 {
		goto cK
	}
	gb = 1
cL:
	if gb != 0 {
		goto cM
	}
	dN = aV
cN:
	px = m.G1
	if px == 0 {
		goto cO
	}
	ci = dN
cP:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(g == 43) != 0 {
		goto cQ
	}
	am = ci
cR:
	gc = 1
	pC = m.G1
	if pC != 0 {
		goto cS
	}
	cj = base.B2i32(am&gc == 0)
cT:
	pD = m.G1
	if cj|pD == 0 {
		U = am >> (uint(gc) % 32)
		goto cU
	}
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(g == 44) != 0 {
		goto cV
	}
	gd = am
cW:
	U = gd
cU:
	pH = m.G1
	if pH == 0 {
		goto cX
	}
	aW = cj
cY:
	pJ = m.G1
	if aW != 0 {
		goto cZ
	}
	ge = 1
c0:
	if ge != 0 {
		goto c1
	}
	dP = aW
c2:
	pO = m.G1
	if pO == 0 {
		goto c3
	}
	ck = dP
c4:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(g == 46) != 0 {
		goto c5
	}
	an = ck
c6:
	gf = 1
	pT = m.G1
	if pT != 0 {
		goto c7
	}
	ao = base.B2i32(an&gf == 0)
c8:
	pU = m.G1
	if ao|pU == 0 {
		W = an >> (uint(gf) % 32)
		goto c9
	}
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(g == 47) != 0 {
		goto da
	}
	gg = an
db:
	W = gg
c9:
	pY = m.G1
	if pY == 0 {
		goto dc
	}
	aX = F
	K = U
	L = W
	cl = ao
	H = v
dd:
	p0 = m.G1
	if aX != 0 {
		goto de
	}
	gi = 1
df:
	if gi != 0 {
		goto dg
	}
	dS = aX
dh:
	p5 = m.G1
	if p5 == 0 {
		goto di
	}
	cm = dS
	aY = u
dj:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(g == 49) != 0 {
		goto dk
	}
	aZ = cm
dl:
	qa = m.G1
	if qa != 0 {
		goto dm
	}
	cn = base.B2i32(uint32(aZ-1) < 2)
dn:
	qb = m.G1
	if qb == 0 {
		goto do
	}
dp:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(g == 50) != 0 {
		goto dq
	}
	gk = aY
dr:
	O = gk
ds:
	qf = m.G1
	if qf == 0 {
		goto dt
	}
	a0 = aZ
	a1 = cn
du:
	qh = m.G1
	if a1 != 0 {
		goto dv
	}
	gl = 1
dw:
	if gl != 0 {
		goto dx
	}
	dU = a1
dy:
	qm = m.G1
	if qm == 0 {
		goto dz
	}
	co = dU
dA:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(g == 52) != 0 {
		goto dB
	}
	Y = c
dC:
	qr = m.G1
	if qr != 0 {
		goto dD
	}
	a2 = base.B2i32(Y == 2)
dE:
	qs = m.G1
	if qs == 0 {
		goto dF
	}
	cp = a0
dG:
	qt = m.G1
	if qt|cp != 0 {
		goto dH
	}
	a3 = Y >> 1
dI:
	qx = m.G1
	if qx == 0 {
		goto dJ
	}
	dV = Y
	dW = a3
dK:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(g == 54) != 0 {
		goto dL
	}
dM:
	d8 = dV
	aa = dW
l:
	rk = m.G1
	if rk == 0 {
		goto dN
	}
	cu = d8
	cv = a2
dO:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(g == 55) != 0 {
		goto dP
	}
dQ:
	rn = m.G1
	if rn == 0 {
		goto dR
	}
	a8 = cu
	cw = K
	a9 = L
	ba = cv
dS:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(g == 56) != 0 {
		goto dT
	}
	cz = d
dU:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(g == 57) != 0 {
		goto dV
	}
	ed = a8
dW:
	se = m.G1
	if se == 0 {
		goto dX
	}
	ee = ed
	ef = aa
	eg = cw
	eh = a9
	ei = ba
	ej = x
	ek = O
	el = H
	eE = cz
dY:
	sf = m.G1
	if sf == 0 {
		goto dZ
	}
	cx = e
d0:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(g == 58) != 0 {
		goto d1
	}
d2:
	sj = m.G1
	if sj == 0 {
		goto d3
	}
	gJ = cx
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ej
	es = ek
	et = el
	eF = eE
d4:
	sk = m.G1
	if sk == 0 {
		goto d5
	}
	cy = gJ
d6:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(g == 59) != 0 {
		goto d7
	}
d8:
	so = m.G1
	if so == 0 {
		goto d9
	}
	bd = cy
	be = em
	bf = en
	bg = eo
	bh = ep
	bi = eq
	bj = er
	bk = es
	bl = et
	bo = eF
g:
	sp = m.G1
	if sp == 0 {
		goto ea
	}
	eu = bd
eb:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(g == 60) != 0 {
		goto ec
	}
ed:
	st = m.G1
	if st == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 52
	gQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(I)))
	gS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+28))
	sD = *(*float64)(unsafe.Add(a, uint32(I)+32))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(I)+44))
	g0 = *(*int32)(unsafe.Add(a, uint32(I)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = gR
	c = g1
	ab = gS
	eG = gT
	C = gU
	B = gV
	w = gW
	eH = gX
	z = gY
	u = g0
	v = gZ
	ev = sD
	goto y
a:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = s
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = Q
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = q
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 52
	m.StepsLeft = b
	return 0
z:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g = g8
	goto A
B:
	eI = m.G0
	eJ = eI - 16
	m.G0 = eJ
	cA = eI
	Q = eJ
	goto C
D:
	eL = 0
	hb = m.G1
	if hb == 2 {
		goto ef
	}
	E = ab
	eM = eL
	ag = float64(0)
eg:
	hi = m.G1
	if hi == 2 {
		goto eh
	}
	ai = eL
ei:
	hp = m.G1
	if hp != 0 {
		goto ej
	}
	cC = base.B2i32(E == 0)
ek:
	hq = m.G1
	if hq == 0 {
		goto el
	}
	cD = cC
em:
	hs = m.G1
	eP = 0
	if base.B2i32(hs == eP)|base.B2i32(ai == eP) != 0 {
		goto en
	}
eo:
	hu = m.G1
	if hu == 0 {
		goto ep
	}
	eQ = cD
eq:
	hv = m.G1
	if hv == 0 {
		goto er
	}
	aj = eQ
es:
	hx = m.G1
	if hx == 0 {
		goto et
	}
eu:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(ai == 1) != 0 {
		goto ev
	}
	ew = ag
ew:
	hA = m.G1
	if hA == 0 {
		goto ex
	}
	ex = ew
ey:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(ai == 2) != 0 {
		goto ez
	}
	ey = ex
eA:
	hD = m.G1
	if hD == 0 {
		goto eB
	}
	ez = ey
eC:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(ai == 3) != 0 {
		goto eD
	}
eE:
	hG = m.G1
	if hG == 0 {
		goto eF
	}
	gK = ez
eG:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(ai == 4) != 0 {
		goto eH
	}
	eT = E
eI:
	hK = m.G1
	if hK == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hU = m.G1
	if hU == 1 {
		h = e
		i = c
		j = ab
		k = cA
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = ev
		s = 0
		goto a
	}
	d = au
	goto E
ef:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(cB)))
	hh = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	sE = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	E = hg
	eM = hh
	ag = sE
	goto eg
e:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = ax
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = E
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = aw
	*(*float64)(unsafe.Add(a, uint32(cE)+8)) = bm
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 16
	au = float64(0)
	goto b
eh:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	ai = ho
	goto ei
ej:
	cC = eM
	goto ek
el:
	if cC == 0 {
		goto eK
	}
eL:
	eN = 0
	eO = base.B2i32(E&1 == eN)
	if eO == eN {
		goto eM
	}
	cD = eO
	goto em
eK:
	hr = base.B2i32(E&3 == 0)
	if E&3 == 0 {
		eQ = hr
		goto eq
	}
	goto eL
eM:
	au = base.F64_convert_i32_s(E >> 1)
	goto b
en:
	m.StepsLeft = b - 1
	Fn3930(m, E, 16798671)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		aw = cD
		bm = ag
		ax = 0
		goto e
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	hw = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = hw&31 - 4
	goto es
et:
	switch aj {
	case 0:
		goto eN
	case 1:
		ez = ag
		goto eC
	default:
		gK = ag
		goto eG
	case 6:
	case 11:
		ex = ag
		goto ey
	}
	goto eu
eN:
	sF = *(*float64)(unsafe.Add(a, uint32(E+12)))
	au = sF
	goto b
ev:
	m.StepsLeft = b - 1
	sG = Fn3195(m, E)
	a = m.M
	b = m.StepsLeft
	eR = 1
	hz = m.G1
	if hz == eR {
		aw = aj
		bm = ag
		ax = eR
		goto e
	}
	ew = sG
	goto ew
ex:
	au = ew
	goto b
ez:
	m.StepsLeft = b - 1
	sH = Fn6006(m, E)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		aw = aj
		bm = ex
		ax = 2
		goto e
	}
	ey = sH
	goto eA
eB:
	au = ey
	goto b
eD:
	m.StepsLeft = b - 1
	Fn3930(m, E, 16798671)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		aw = aj
		bm = ez
		ax = 3
		goto e
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	eS = 4
	m.StepsLeft = b - 1
	hI = Fn5985(m, E, eS, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aw = aj
		bm = gK
		ax = eS
		goto e
	}
	eT = hI
	goto eI
eJ:
	sI = *(*float64)(unsafe.Add(a, uint32(eT+12)))
	au = sI
	goto b
F:
	bp = cA
	goto G
H:
	if bp != 0 {
		cF = bp
		goto m
	}
	eU = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if eU != 0 {
		f = ab
		cS = eU
		goto k
	}
	eV = base.F64_lt(d, float64(2.298874e+06))
	if eV != 0 {
		cF = eV
		goto m
	}
	eW = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		f = ab
		cS = eW
		goto k
	}
	cF = eW
m:
	cG = cF
	goto I
J:
	ay = 0
	hY = m.G1
	if hY == 2 {
		goto eO
	}
	aA = 16897266
	ak = ay
	eX = ay
	eY = ay
	cH = ay
eP:
	h8 = m.G1
	if h8 == 2 {
		goto eQ
	}
	bq = ay
eR:
	ig = m.G1
	if ig == 0 {
		goto eS
	}
	cI = eX
	V = eY
eT:
	ik = m.G1
	if ik == 0 {
		goto eU
	}
	br = cI
eV:
	il = m.G1
	e0 = 0
	if base.B2i32(il == e0)|base.B2i32(bq == e0) != 0 {
		goto eW
	}
	bs = br
eX:
	io = m.G1
	if io == 0 {
		goto eY
	}
	bt = cH
eZ:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bq == 1) != 0 {
		goto e0
	}
	cJ = ak
e1:
	it = m.G1
	if it == 0 {
		goto e2
	}
	cK = aA
	cL = cJ
	cM = bs
e3:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(bq == 2) != 0 {
		goto e4
	}
n:
	iz = m.G1
	if iz == 0 {
		goto e5
	}
o:
	e3 = 1
	iJ = m.G1
	if iJ == e3 {
		h = e
		i = c
		j = ab
		k = cG
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = e3
		goto a
	}
	goto K
eO:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 20
	h2 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(az)))
	h4 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = h3
	ak = h7
	eX = h4
	eY = h5
	cH = h6
	goto eP
i:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = cR
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cQ
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 20
	goto o
eQ:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	bq = ie
	goto eR
eS:
	ih = m.G0
	eZ = ih - 16
	m.G0 = eZ
	m.StepsLeft = b - 1
	ii = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cI = base.B2i32(ij&-3 == 0)
	V = eZ
	goto eT
eU:
	if cI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ak
	br = V + 8
	goto eV
eW:
	m.StepsLeft = b - 1
	im = Fn8720(m, br)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		cN = aA
		cO = ak
		cP = br
		cQ = cH
		cR = 0
		goto i
	}
	bs = im
	goto eX
eY:
	ip = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bt = ip
	goto eZ
e0:
	m.StepsLeft = b - 1
	ir = Fn3894(m, 0, bs, bt, aA, ak)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	is = m.G1
	if is == e1 {
		cN = aA
		cO = ak
		cP = bs
		cQ = bt
		cR = e1
		goto i
	}
	cJ = ir
	goto e1
e2:
	iu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cJ
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = iu
	cL = iv
	cM = V + 12
	goto e3
e4:
	e2 = 1
	m.StepsLeft = b - 1
	ix = Fn8603(m, cK, cL, e2, cM)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == e2 {
		cN = cK
		cO = cL
		cP = cM
		cQ = bt
		cR = 2
		goto i
	}
	goto n
e5:
	m.G0 = V + 16
	goto o
L:
	e4 = ab
	goto M
N:
	bu = cS
	goto O
P:
	if bu != 0 {
		ee = c
		ef = bu
		eg = C
		eh = B
		ei = w
		ej = z
		ek = u
		el = v
		eE = d
		goto dY
	}
	iN = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = iN
	goto Q
R:
	e5 = iO
	goto S
T:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(g == 2) != 0 {
		goto e6
	}
	cT = aC
e7:
	iS = m.G1
	if iS == 0 {
		goto e8
	}
e9:
	cU = cT
	goto U
e6:
	e6 = 2
	m.StepsLeft = b - 1
	iQ = Fn7829(m, 16893006, e6)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		h = e
		i = c
		j = f
		k = aC
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = e6
		goto a
	}
	cT = iQ
	goto e7
e8:
	*(*int32)(unsafe.Add(a, _consts[2])) = cT
	goto e9
V:
	m.StepsLeft = b - 1
	iU = Fn7835(m, cU)
	a = m.M
	b = m.StepsLeft
	bv = iU
	goto W
X:
	m.StepsLeft = b - 1
	iW = Fn4652(m, c, bv)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		h = e
		i = c
		j = f
		k = bv
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 3
		goto a
	}
	cV = iW
	goto Y
Z:
	bw = cV
	goto aa
ab:
	if bw != 0 {
		ac = bw
		R = C
		S = B
		T = z
		goto d
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = i0
	goto ac
ad:
	e7 = i1
	goto ae
af:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 4) != 0 {
		goto fa
	}
	cW = aD
fb:
	i5 = m.G1
	if i5 == 0 {
		goto fc
	}
fd:
	cX = cW
	goto ag
fa:
	e8 = 4
	m.StepsLeft = b - 1
	i3 = Fn7829(m, 16781375, e8)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		h = e
		i = c
		j = f
		k = aD
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = e8
		goto a
	}
	cW = i3
	goto fb
fc:
	*(*int32)(unsafe.Add(a, _consts[3])) = cW
	goto fd
ah:
	m.StepsLeft = b - 1
	i7 = Fn7835(m, cX)
	a = m.M
	b = m.StepsLeft
	bx = i7
	goto ai
aj:
	m.StepsLeft = b - 1
	i9 = Fn4652(m, c, bx)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		h = e
		i = c
		j = f
		k = bx
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 5
		goto a
	}
	by = i9
	goto ak
al:
	jc = base.B2i32(by != 2)
	if by != 2 {
		ac = jc
		R = C
		S = B
		T = z
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = jd
	goto am
an:
	e9 = je
	goto ao
ap:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(g == 6) != 0 {
		goto fe
	}
	cY = aE
ff:
	ji = m.G1
	if ji == 0 {
		goto fg
	}
fh:
	cZ = cY
	goto aq
fe:
	m.StepsLeft = b - 1
	jg = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = e
		i = c
		j = f
		k = aE
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 6
		goto a
	}
	cY = jg
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[4])) = cY
	goto fh
ar:
	m.StepsLeft = b - 1
	jk = Fn7835(m, cZ)
	a = m.M
	b = m.StepsLeft
	bz = jk
	goto as
at:
	m.StepsLeft = b - 1
	jm = Fn4652(m, c, bz)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		h = e
		i = c
		j = f
		k = bz
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 7
		goto a
	}
	bA = jm
	goto au
av:
	jp = base.B2i32(bA == 2)
	if bA == 2 {
		ac = jp
		R = C
		S = B
		T = z
		goto d
	}
	jq = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = jq
	goto aw
ax:
	fa = jr
	goto ay
az:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 8) != 0 {
		goto fi
	}
	c0 = aF
fj:
	jv = m.G1
	if jv == 0 {
		goto fk
	}
fl:
	c1 = c0
	goto aA
fi:
	m.StepsLeft = b - 1
	jt = Fn7829(m, 16837257, 3)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = e
		i = c
		j = f
		k = aF
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 8
		goto a
	}
	c0 = jt
	goto fj
fk:
	*(*int32)(unsafe.Add(a, _consts[5])) = c0
	goto fl
aB:
	m.StepsLeft = b - 1
	jx = Fn7835(m, c1)
	a = m.M
	b = m.StepsLeft
	bB = jx
	goto aC
aD:
	m.StepsLeft = b - 1
	jz = Fn4652(m, c, bB)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		h = e
		i = c
		j = f
		k = bB
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 9
		goto a
	}
	bC = jz
	goto aE
aF:
	jC = base.B2i32(bC == 2)
	if bC == 2 {
		ac = jC
		R = C
		S = B
		T = z
		goto d
	}
	jD = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = jD
	goto aG
aH:
	fb = jE
	goto aI
aJ:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(g == 10) != 0 {
		goto fm
	}
	c2 = aG
fn:
	jI = m.G1
	if jI == 0 {
		goto fo
	}
fp:
	c3 = c2
	goto aK
fm:
	m.StepsLeft = b - 1
	jG = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		h = e
		i = c
		j = f
		k = aG
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 10
		goto a
	}
	c2 = jG
	goto fn
fo:
	*(*int32)(unsafe.Add(a, _consts[6])) = c2
	goto fp
aL:
	m.StepsLeft = b - 1
	jK = Fn7835(m, c3)
	a = m.M
	b = m.StepsLeft
	bD = jK
	goto aM
aN:
	m.StepsLeft = b - 1
	jM = Fn4652(m, c, bD)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		h = e
		i = c
		j = f
		k = bD
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 11
		goto a
	}
	bE = jM
	goto aO
aP:
	jP = base.B2i32(bE == 2)
	if bE == 2 {
		ac = jP
		R = C
		S = B
		T = z
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = jQ
	goto aQ
aR:
	fc = jR
	goto aS
aT:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(g == 12) != 0 {
		goto fq
	}
	c4 = aH
fr:
	jV = m.G1
	if jV == 0 {
		goto fs
	}
ft:
	c5 = c4
	goto aU
fq:
	m.StepsLeft = b - 1
	jT = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		h = e
		i = c
		j = f
		k = aH
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 12
		goto a
	}
	c4 = jT
	goto fr
fs:
	*(*int32)(unsafe.Add(a, _consts[7])) = c4
	goto ft
aV:
	m.StepsLeft = b - 1
	jX = Fn7835(m, c5)
	a = m.M
	b = m.StepsLeft
	bF = jX
	goto aW
aX:
	m.StepsLeft = b - 1
	jZ = Fn4652(m, c, bF)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		h = e
		i = c
		j = f
		k = bF
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 13
		goto a
	}
	y = jZ
	goto aY
aZ:
	j2 = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = j2
	goto a0
a1:
	fd = j3
	goto a2
a3:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(g == 14) != 0 {
		goto fu
	}
	c6 = aI
fv:
	j7 = m.G1
	if j7 == 0 {
		goto fw
	}
fx:
	c7 = c6
	goto a4
fu:
	m.StepsLeft = b - 1
	j5 = Fn7829(m, 16837257, 3)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		h = e
		i = c
		j = f
		k = aI
		l = y
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 14
		goto a
	}
	c6 = j5
	goto fv
fw:
	*(*int32)(unsafe.Add(a, _consts[8])) = c6
	goto fx
a5:
	m.StepsLeft = b - 1
	j9 = Fn7835(m, c7)
	a = m.M
	b = m.StepsLeft
	bG = j9
	goto a6
a7:
	m.StepsLeft = b - 1
	kb = Fn4652(m, c, bG)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		h = e
		i = c
		j = f
		k = bG
		l = y
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 15
		goto a
	}
	A = kb
	goto a8
a9:
	ke = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = ke
	goto ba
bb:
	fe = kf
	goto bc
bd:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(g == 16) != 0 {
		goto fy
	}
	c8 = aJ
fz:
	kj = m.G1
	if kj == 0 {
		goto fA
	}
fB:
	c9 = c8
	goto be
fy:
	m.StepsLeft = b - 1
	kh = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		h = e
		i = c
		j = f
		k = aJ
		l = y
		n = A
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 16
		goto a
	}
	c8 = kh
	goto fz
fA:
	*(*int32)(unsafe.Add(a, _consts[9])) = c8
	goto fB
bf:
	m.StepsLeft = b - 1
	kl = Fn7835(m, c9)
	a = m.M
	b = m.StepsLeft
	bH = kl
	goto bg
bh:
	m.StepsLeft = b - 1
	kn = Fn4652(m, c, bH)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		h = e
		i = c
		j = f
		k = bH
		l = y
		n = A
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 17
		goto a
	}
	bI = kn
	goto bi
bj:
	m.StepsLeft = b - 1
	kq = Fn385(m, y, A, bI, f)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		h = e
		i = c
		j = f
		k = bI
		l = y
		n = A
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 18
		goto a
	}
	D = kq
	goto bk
bl:
	kt = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = kt
	goto bm
bn:
	ff = ku
	goto bo
bp:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 19) != 0 {
		goto fC
	}
	da = aK
fD:
	ky = m.G1
	if ky == 0 {
		goto fE
	}
fF:
	db = da
	goto bq
fC:
	m.StepsLeft = b - 1
	kw = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		h = e
		i = c
		j = f
		k = aK
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 19
		goto a
	}
	da = kw
	goto fD
fE:
	*(*int32)(unsafe.Add(a, _consts[10])) = da
	goto fF
br:
	m.StepsLeft = b - 1
	kA = Fn7835(m, db)
	a = m.M
	b = m.StepsLeft
	bJ = kA
	goto bs
bt:
	m.StepsLeft = b - 1
	kC = Fn4652(m, c, bJ)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		h = e
		i = c
		j = f
		k = bJ
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 20
		goto a
	}
	dc = kC
	goto bu
bv:
	aL = dc
	goto bw
bx:
	fg = kE
	goto by
bz:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(g == 21) != 0 {
		goto fG
	}
	dg = aL
fH:
	lf = m.G1
	if lf == 0 {
		goto fI
	}
	bO = dg
fJ:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(g == 22) != 0 {
		goto fK
	}
	fo = bO
fL:
	fp = fo
	goto bA
fG:
	fh = 0
	kH = m.G1
	if kH == 2 {
		goto fM
	}
	bK = 18699804
	bL = 16819813
	fi = fh
fN:
	kP = m.G1
	if kP == 2 {
		goto fO
	}
	fj = fh
fP:
	kW = m.G1
	if kW == 0 {
		goto fQ
	}
	bM = fi
fR:
	kY = m.G1
	if kY == 0 {
		goto fS
	}
	bN = bM
fT:
	k0 = m.G1
	fk = 0
	if base.B2i32(k0 == fk)|base.B2i32(fj == fk) != 0 {
		goto fU
	}
	de = bN
fV:
	k3 = m.G1
	if k3 == 0 {
		goto fW
	}
fX:
	fl = de
fY:
	k4 = m.G1
	if k4 == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	le = m.G1
	if le == 1 {
		h = e
		i = c
		j = f
		k = aL
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 21
		goto a
	}
	dg = fm
	goto fH
fM:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 12
	kL = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(dd)))
	kN = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	bK = kM
	bL = kN
	fi = kO
	goto fN
f0:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = 0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bK
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bN
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 12
	fm = 0
	goto p
fO:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	fj = kV
	goto fP
fQ:
	kX = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = kX
	goto fR
fS:
	if bM != 0 {
		fl = bM
		goto fY
	}
	m.StepsLeft = b - 1
	kZ = Fn9743(m, bL)
	a = m.M
	b = m.StepsLeft
	bN = kZ
	goto fT
fU:
	m.StepsLeft = b - 1
	k1 = Fn7829(m, bL, bN)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		goto f0
	}
	de = k1
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(bK))) = de
	goto fX
fZ:
	fm = fl
	goto p
fI:
	m.StepsLeft = b - 1
	lg = Fn7835(m, dg)
	a = m.M
	b = m.StepsLeft
	bO = lg
	goto fJ
fK:
	fn = 1
	m.StepsLeft = b - 1
	li = Fn4667(m, c, bO, fn)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == fn {
		h = e
		i = c
		j = f
		k = bO
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 22
		goto a
	}
	fo = li
	goto fL
bB:
	ll = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = ll
	goto bC
bD:
	fq = lm
	goto bE
bF:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(g == 23) != 0 {
		goto f1
	}
	dh = aM
f2:
	lq = m.G1
	if lq == 0 {
		goto f3
	}
f4:
	di = dh
	goto bG
f1:
	m.StepsLeft = b - 1
	lo = Fn7829(m, 16843811, 3)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		h = e
		i = c
		j = f
		k = aM
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 23
		goto a
	}
	dh = lo
	goto f2
f3:
	*(*int32)(unsafe.Add(a, _consts[11])) = dh
	goto f4
bH:
	m.StepsLeft = b - 1
	ls = Fn7835(m, di)
	a = m.M
	b = m.StepsLeft
	bP = ls
	goto bI
bJ:
	m.StepsLeft = b - 1
	lu = Fn4652(m, c, bP)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		h = e
		i = c
		j = f
		k = bP
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 24
		goto a
	}
	dj = lu
	goto bK
bL:
	aN = dj
	goto bM
bN:
	fr = lw
	goto bO
bP:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 25) != 0 {
		goto f5
	}
	dn = aN
f6:
	ma = m.G1
	if ma == 0 {
		goto f7
	}
	bU = dn
f8:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(g == 26) != 0 {
		goto f9
	}
	fz = bU
ga:
	fA = fz
	goto bQ
f5:
	fs = 0
	lz = m.G1
	if lz == 2 {
		goto gb
	}
	bQ = 18699812
	bR = 16843811
	ft = fs
gc:
	lH = m.G1
	if lH == 2 {
		goto gd
	}
	fu = fs
ge:
	lO = m.G1
	if lO == 0 {
		goto gf
	}
	bS = ft
gg:
	lQ = m.G1
	if lQ == 0 {
		goto gh
	}
	bT = bS
gi:
	lS = m.G1
	fv = 0
	if base.B2i32(lS == fv)|base.B2i32(fu == fv) != 0 {
		goto gj
	}
	dl = bT
gk:
	lV = m.G1
	if lV == 0 {
		goto gl
	}
gm:
	fw = dl
gn:
	lW = m.G1
	if lW == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l9 = m.G1
	if l9 == 1 {
		h = e
		i = c
		j = f
		k = aN
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 25
		goto a
	}
	dn = fx
	goto f6
gb:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 12
	lD = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(dk)))
	lF = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bQ = lE
	bR = lF
	ft = lG
	goto gc
gq:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 4
	l5 = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bQ
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = bT
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 12
	fx = 0
	goto q
gd:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 4
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	fu = lN
	goto ge
gf:
	lP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = lP
	goto gg
gh:
	if bS != 0 {
		fw = bS
		goto gn
	}
	m.StepsLeft = b - 1
	lR = Fn9743(m, bR)
	a = m.M
	b = m.StepsLeft
	bT = lR
	goto gi
gj:
	m.StepsLeft = b - 1
	lT = Fn7829(m, bR, bT)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		goto gq
	}
	dl = lT
	goto gk
gl:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dl
	goto gm
gp:
	fx = fw
	goto q
f7:
	m.StepsLeft = b - 1
	mb = Fn7835(m, dn)
	a = m.M
	b = m.StepsLeft
	bU = mb
	goto f8
f9:
	fy = 1
	m.StepsLeft = b - 1
	md = Fn4667(m, c, bU, fy)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == fy {
		h = e
		i = c
		j = f
		k = bU
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 26
		goto a
	}
	fz = md
	goto ga
bR:
	mg = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = mg
	goto bS
bT:
	fB = mh
	goto bU
bV:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(g == 27) != 0 {
		goto gr
	}
	do = aO
gs:
	ml = m.G1
	if ml == 0 {
		goto gt
	}
gu:
	dp = do
	goto bW
gr:
	m.StepsLeft = b - 1
	mj = Fn7829(m, 16906490, 3)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		h = e
		i = c
		j = f
		k = aO
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 27
		goto a
	}
	do = mj
	goto gs
gt:
	*(*int32)(unsafe.Add(a, _consts[12])) = do
	goto gu
bX:
	m.StepsLeft = b - 1
	mn = Fn7835(m, dp)
	a = m.M
	b = m.StepsLeft
	bV = mn
	goto bY
bZ:
	m.StepsLeft = b - 1
	mp = Fn4652(m, c, bV)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		h = e
		i = c
		j = f
		k = bV
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 28
		goto a
	}
	dq = mp
	goto b0
b1:
	aP = dq
	goto b2
b3:
	fC = mr
	goto b4
b5:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(g == 29) != 0 {
		goto gv
	}
	du = aP
gw:
	m2 = m.G1
	if m2 == 0 {
		goto gx
	}
	b0 = du
gy:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(g == 30) != 0 {
		goto gz
	}
	dv = b0
gA:
	m7 = m.G1
	if m7 == 0 {
		aT = dv
		ad = y
		N = A
		x = D
		goto h
	}
	dw = dv
	goto b6
gv:
	fD = 0
	mu = m.G1
	if mu == 2 {
		goto gB
	}
	bW = 18699820
	bX = 16906490
	fE = fD
gC:
	mC = m.G1
	if mC == 2 {
		goto gD
	}
	fF = fD
gE:
	mJ = m.G1
	if mJ == 0 {
		goto gF
	}
	bY = fE
gG:
	mL = m.G1
	if mL == 0 {
		goto gH
	}
	bZ = bY
gI:
	mN = m.G1
	fG = 0
	if base.B2i32(mN == fG)|base.B2i32(fF == fG) != 0 {
		goto gJ
	}
	ds = bZ
gK:
	mQ = m.G1
	if mQ == 0 {
		goto gL
	}
gM:
	fH = ds
gN:
	mR = m.G1
	if mR == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m1 = m.G1
	if m1 == 1 {
		h = e
		i = c
		j = f
		k = aP
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 29
		goto a
	}
	du = fI
	goto gw
gB:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 12
	my = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(dr)))
	mA = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	bW = mz
	bX = mA
	fE = mB
	goto gC
gP:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bW
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = bZ
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 12
	fI = 0
	goto r
gD:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	fF = mI
	goto gE
gF:
	mK = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = mK
	goto gG
gH:
	if bY != 0 {
		fH = bY
		goto gN
	}
	m.StepsLeft = b - 1
	mM = Fn9743(m, bX)
	a = m.M
	b = m.StepsLeft
	bZ = mM
	goto gI
gJ:
	m.StepsLeft = b - 1
	mO = Fn7829(m, bX, bZ)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto gP
	}
	ds = mO
	goto gK
gL:
	*(*int32)(unsafe.Add(a, uint32(bW))) = ds
	goto gM
gO:
	fI = fH
	goto r
gx:
	m.StepsLeft = b - 1
	m3 = Fn7835(m, du)
	a = m.M
	b = m.StepsLeft
	b0 = m3
	goto gy
gz:
	fJ = 1
	m.StepsLeft = b - 1
	m5 = Fn4667(m, c, b0, fJ)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == fJ {
		h = e
		i = c
		j = f
		k = b0
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 30
		goto a
	}
	dv = m5
	goto gA
b7:
	fK = 0
	m9 = m.G1
	if m9 == 2 {
		goto gQ
	}
	b1 = 18699824
	b2 = 16906490
	fL = fK
gR:
	nh = m.G1
	if nh == 2 {
		goto gS
	}
	fM = fK
gT:
	no = m.G1
	if no == 0 {
		goto gU
	}
	b3 = fL
gV:
	nq = m.G1
	if nq == 0 {
		goto gW
	}
	b4 = b3
gX:
	ns = m.G1
	fN = 0
	if base.B2i32(ns == fN)|base.B2i32(fM == fN) != 0 {
		goto gY
	}
	dy = b4
gZ:
	nv = m.G1
	if nv == 0 {
		goto g0
	}
g1:
	fO = dy
g2:
	nw = m.G1
	if nw == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nG = m.G1
	if nG == 1 {
		h = e
		i = c
		j = f
		k = dw
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 31
		goto a
	}
	dA = fP
	goto b8
gQ:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 12
	nd = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(dx)))
	nf = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	b1 = ne
	b2 = nf
	fL = ng
	goto gR
g4:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = 0
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	nC = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = b1
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = b4
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 12
	fP = 0
	goto s
gS:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	fM = nn
	goto gT
gU:
	np = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = np
	goto gV
gW:
	if b3 != 0 {
		fO = b3
		goto g2
	}
	m.StepsLeft = b - 1
	nr = Fn9743(m, b2)
	a = m.M
	b = m.StepsLeft
	b4 = nr
	goto gX
gY:
	m.StepsLeft = b - 1
	nt = Fn7829(m, b2, b4)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto g4
	}
	dy = nt
	goto gZ
g0:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dy
	goto g1
g3:
	fP = fO
	goto s
b9:
	m.StepsLeft = b - 1
	nI = Fn7835(m, dA)
	a = m.M
	b = m.StepsLeft
	b5 = nI
	goto ca
cb:
	m.StepsLeft = b - 1
	nK = Fn4652(m, c, b5)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		h = e
		i = c
		j = f
		k = b5
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 32
		goto a
	}
	b6 = nK
	goto cc
cd:
	dB = 0
	nN = m.G1
	if nN == 2 {
		goto g5
	}
	aQ = b6
	aR = 121
	fQ = dB
g6:
	nV = m.G1
	if nV == 2 {
		goto g7
	}
	fR = dB
g8:
	n2 = m.G1
	if n2 == 0 {
		goto g9
	}
	aS = fQ
	fT = dB
ha:
	n4 = m.G1
	if n4 == 0 {
		goto hb
	}
	b7 = aR
hc:
	n6 = m.G1
	fV = 0
	if base.B2i32(n6 == fV)|base.B2i32(fR == fV) != 0 {
		goto hd
	}
	fX = b7
he:
	fY = fX
hf:
	n9 = m.G1
	if n9 == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oj = m.G1
	if oj == 1 {
		h = e
		i = c
		j = f
		k = b6
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 33
		goto a
	}
	b8 = fZ
	goto ce
g5:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 12
	nR = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(dC)))
	nT = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	aQ = nS
	aR = nT
	fQ = nU
	goto g6
hh:
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = 0
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 4
	of = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aQ
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = aS
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 12
	fZ = 0
	goto t
g7:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	fR = n1
	goto g8
g9:
	n3 = m.G0
	fS = n3 - 16
	m.G0 = fS
	aS = fS
	fT = base.B2i32(aQ&aR&1 == 0)
	goto ha
hb:
	if uint32(aQ^aR) < 2 {
		goto hi
	}
	fU = 0
hj:
	if fT == 0 {
		fY = fU
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	n5 = *(*int32)(unsafe.Add(a, _consts[13]))
	b7 = n5
	goto hc
hi:
	fU = 6
	goto hj
hd:
	fW = 1
	m.StepsLeft = b - 1
	n7 = Fn8516(m, aQ, b7, fW, aS)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == fW {
		goto hh
	}
	fX = n7
	goto he
hg:
	m.G0 = aS + 16
	fZ = fY
	goto t
cf:
	f0 = base.B2i32(b8 == 0)
	if b8 == 0 {
		aT = f0
		ad = y
		N = A
		x = D
		goto h
	}
	dE = f0
	goto cg
ch:
	f1 = 0
	om = m.G1
	if om == 2 {
		goto hk
	}
	b9 = 18699828
	ca = 16906490
	f2 = f1
hl:
	ou = m.G1
	if ou == 2 {
		goto hm
	}
	f3 = f1
hn:
	oB = m.G1
	if oB == 0 {
		goto ho
	}
	cb = f2
hp:
	oD = m.G1
	if oD == 0 {
		goto hq
	}
	cc = cb
hr:
	oF = m.G1
	f4 = 0
	if base.B2i32(oF == f4)|base.B2i32(f3 == f4) != 0 {
		goto hs
	}
	dG = cc
ht:
	oI = m.G1
	if oI == 0 {
		goto hu
	}
hv:
	f5 = dG
hw:
	oJ = m.G1
	if oJ == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oT = m.G1
	if oT == 1 {
		h = e
		i = c
		j = f
		k = dE
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 34
		goto a
	}
	dI = f6
	goto ci
hk:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 12
	oq = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(oq)))
	or = *(*int32)(unsafe.Add(a, uint32(dF)))
	os = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	b9 = or
	ca = os
	f2 = ot
	goto hl
hy:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = b9
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = cc
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 12
	f6 = 0
	goto u
hm:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	f3 = oA
	goto hn
ho:
	oC = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = oC
	goto hp
hq:
	if cb != 0 {
		f5 = cb
		goto hw
	}
	m.StepsLeft = b - 1
	oE = Fn9743(m, ca)
	a = m.M
	b = m.StepsLeft
	cc = oE
	goto hr
hs:
	m.StepsLeft = b - 1
	oG = Fn7829(m, ca, cc)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		goto hy
	}
	dG = oG
	goto ht
hu:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dG
	goto hv
hx:
	f6 = f5
	goto u
cj:
	m.StepsLeft = b - 1
	oV = Fn7835(m, dI)
	a = m.M
	b = m.StepsLeft
	cd = oV
	goto ck
cl:
	m.StepsLeft = b - 1
	oX = Fn4667(m, c, cd, 119)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		h = e
		i = c
		j = f
		k = cd
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 35
		goto a
	}
	dJ = oX
	goto cm
cn:
	m.StepsLeft = b - 1
	o1 = Fn386(m, c)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		h = e
		i = c
		j = f
		k = ac
		l = R
		n = S
		o = w
		p = T
		q = u
		r = v
		t = d
		s = 36
		goto a
	}
	ce = o1
	goto co
cp:
	m.StepsLeft = b - 1
	o4 = Fn387(m, e, ce)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		h = e
		i = c
		j = f
		k = ce
		l = R
		n = S
		o = w
		p = T
		q = u
		r = v
		t = d
		s = 37
		goto a
	}
	cf = o4
	goto cq
cr:
	m.StepsLeft = b - 1
	o7 = Fn388(m, cf, f)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		h = e
		i = c
		j = f
		k = cf
		l = R
		n = S
		o = w
		p = T
		q = u
		r = v
		t = d
		s = 38
		goto a
	}
	f7 = o7
	goto cs
ct:
	if x == 2 {
		gJ = e
		em = c
		en = aT
		eo = ad
		ep = N
		eq = w
		er = x
		es = u
		et = v
		eF = d
		goto d4
	}
	pa = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = pa
	goto cu
cv:
	f8 = pb
	goto cw
cx:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(g == 39) != 0 {
		goto hz
	}
	dK = aU
hA:
	pf = m.G1
	if pf == 0 {
		goto hB
	}
hC:
	dL = dK
	goto cy
hz:
	m.StepsLeft = b - 1
	pd = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		h = e
		i = c
		j = f
		k = aU
		l = ad
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 39
		goto a
	}
	dK = pd
	goto hA
hB:
	*(*int32)(unsafe.Add(a, _consts[14])) = dK
	goto hC
cz:
	m.StepsLeft = b - 1
	ph = Fn7835(m, dL)
	a = m.M
	b = m.StepsLeft
	cg = ph
	goto cA
cB:
	m.StepsLeft = b - 1
	pj = Fn4652(m, c, cg)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		h = e
		i = c
		j = f
		k = cg
		l = ad
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 40
		goto a
	}
	al = pj
	goto cC
cD:
	ch = ad
	goto cE
cG:
	m.StepsLeft = b - 1
	po = Fn5792(m, al)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		h = e
		i = c
		j = f
		k = al
		l = ch
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 41
		goto a
	}
	ga = po
	goto cH
cI:
	pr = *(*int32)(unsafe.Add(a, _consts[15]))
	aV = pr
	goto cJ
cK:
	gb = ps
	goto cL
cM:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(g == 42) != 0 {
		goto hD
	}
	dM = aV
hE:
	pw = m.G1
	if pw == 0 {
		goto hF
	}
hG:
	dN = dM
	goto cN
hD:
	m.StepsLeft = b - 1
	pu = Fn7829(m, 16843811, 3)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		h = e
		i = c
		j = f
		k = F
		l = aV
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 42
		goto a
	}
	dM = pu
	goto hE
hF:
	*(*int32)(unsafe.Add(a, _consts[15])) = dM
	goto hG
cO:
	m.StepsLeft = b - 1
	py = Fn7835(m, dN)
	a = m.M
	b = m.StepsLeft
	ci = py
	goto cP
cQ:
	m.StepsLeft = b - 1
	pA = Fn4652(m, c, ci)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		h = e
		i = c
		j = f
		k = F
		l = ci
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 43
		goto a
	}
	am = pA
	goto cR
cS:
	cj = N
	goto cT
cV:
	m.StepsLeft = b - 1
	pF = Fn5792(m, am)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		h = e
		i = c
		j = f
		k = F
		l = am
		n = cj
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 44
		goto a
	}
	gd = pF
	goto cW
cX:
	pI = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = pI
	goto cY
cZ:
	ge = pJ
	goto c0
c1:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(g == 45) != 0 {
		goto hH
	}
	dO = aW
hI:
	pN = m.G1
	if pN == 0 {
		goto hJ
	}
hK:
	dP = dO
	goto c2
hH:
	m.StepsLeft = b - 1
	pL = Fn7829(m, 16906490, 3)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		h = e
		i = c
		j = f
		k = F
		l = U
		n = aW
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 45
		goto a
	}
	dO = pL
	goto hI
hJ:
	*(*int32)(unsafe.Add(a, _consts[16])) = dO
	goto hK
c3:
	m.StepsLeft = b - 1
	pP = Fn7835(m, dP)
	a = m.M
	b = m.StepsLeft
	ck = pP
	goto c4
c5:
	m.StepsLeft = b - 1
	pR = Fn4652(m, c, ck)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		h = e
		i = c
		j = f
		k = F
		l = U
		n = ck
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 46
		goto a
	}
	an = pR
	goto c6
c7:
	ao = w
	goto c8
da:
	m.StepsLeft = b - 1
	pW = Fn5792(m, an)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		h = e
		i = c
		j = f
		k = F
		l = U
		n = an
		o = ao
		p = x
		q = u
		r = v
		t = d
		s = 47
		goto a
	}
	gg = pW
	goto db
dc:
	if F < 0 {
		goto hL
	}
	X = F
hM:
	if 24 < uint32(X) {
		bd = e
		be = c
		bf = F
		bg = U
		bh = W
		bi = ao
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	if U < 0 {
		goto hN
	}
	ae = U
hO:
	if 59 < uint32(ae) {
		bd = e
		be = c
		bf = F
		bg = ae
		bh = W
		bi = ao
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	dQ = base.B2i32(W < 0)
	if W < 0 {
		goto hP
	}
	ap = W
hQ:
	if 59 < uint32(ap) {
		bd = e
		be = c
		bf = F
		bg = ae
		bh = ap
		bi = dQ
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	if ae|ap != 0 {
		goto hR
	}
	gh = 0
hS:
	if gh != 0 {
		bd = e
		be = c
		bf = F
		bg = ae
		bh = ap
		bi = dQ
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = pZ
	K = ae
	L = ap
	cl = dQ
	H = X
	goto dd
hL:
	X = F + 24
	goto hM
hN:
	ae = U + 60
	goto hO
hP:
	ap = W + 60
	goto hQ
hR:
	gh = base.B2i32(X == 24)
	goto hS
de:
	gi = p0
	goto df
dg:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(g == 48) != 0 {
		goto hT
	}
	dR = aX
hU:
	p4 = m.G1
	if p4 == 0 {
		goto hV
	}
hW:
	dS = dR
	goto dh
hT:
	m.StepsLeft = b - 1
	p2 = Fn7829(m, 16840135, 12)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		h = e
		i = c
		j = f
		k = aX
		l = K
		n = L
		o = cl
		p = x
		q = u
		r = H
		t = d
		s = 48
		goto a
	}
	dR = p2
	goto hU
hV:
	*(*int32)(unsafe.Add(a, _consts[17])) = dR
	goto hW
di:
	m.StepsLeft = b - 1
	p6 = Fn7835(m, dS)
	a = m.M
	b = m.StepsLeft
	cm = p6
	aY = 1
	goto dj
dk:
	m.StepsLeft = b - 1
	p8 = Fn4652(m, c, cm)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		h = e
		i = c
		j = f
		k = cm
		l = K
		n = L
		o = cl
		p = x
		q = aY
		r = H
		t = d
		s = 49
		goto a
	}
	aZ = p8
	goto dl
dm:
	cn = cl
	goto dn
do:
	if cn != 0 {
		O = aY
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2000000001
	goto dp
dq:
	gj = 1
	m.StepsLeft = b - 1
	qd = Fn8516(m, aZ, 42, gj, Q)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == gj {
		h = e
		i = c
		j = f
		k = aZ
		l = K
		n = L
		o = cn
		p = x
		q = aY
		r = H
		t = d
		s = 50
		goto a
	}
	gk = qd
	goto dr
dt:
	qg = *(*int32)(unsafe.Add(a, _consts[18]))
	a0 = 0
	a1 = qg
	goto du
dv:
	gl = qh
	goto dw
dx:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(g == 51) != 0 {
		goto hX
	}
	dT = a1
hY:
	ql = m.G1
	if ql == 0 {
		goto hZ
	}
h0:
	dU = dT
	goto dy
hX:
	m.StepsLeft = b - 1
	qj = Fn7829(m, 16795408, 6)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		h = e
		i = c
		j = f
		k = a0
		l = K
		n = L
		o = a1
		p = x
		q = O
		r = H
		t = d
		s = 51
		goto a
	}
	dT = qj
	goto hY
hZ:
	*(*int32)(unsafe.Add(a, _consts[18])) = dT
	goto h0
dz:
	m.StepsLeft = b - 1
	qn = Fn7835(m, dU)
	a = m.M
	b = m.StepsLeft
	co = qn
	goto dA
dB:
	m.StepsLeft = b - 1
	qp = Fn4652(m, c, co)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		h = e
		i = c
		j = f
		k = a0
		l = K
		n = L
		o = co
		p = x
		q = O
		r = H
		t = d
		s = 52
		goto a
	}
	Y = qp
	goto dC
dD:
	a2 = co
	goto dE
dF:
	if a2 != 0 {
		d8 = Y
		aa = a0
		goto l
	}
	cp = base.B2i32(Y&1 == 0)
	goto dG
dH:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(g == 53) != 0 {
		goto h1
	}
	gm = cp
h2:
	a3 = gm
	goto dI
h1:
	m.StepsLeft = b - 1
	qv = Fn5792(m, Y)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		h = e
		i = Y
		j = f
		k = cp
		l = K
		n = L
		o = a2
		p = x
		q = O
		r = H
		t = d
		s = 53
		goto a
	}
	gm = qv
	goto h2
dJ:
	gn = base.B2i32(4294794494 < uint32(a3-86401))
	if 4294794494 < uint32(a3-86401) {
		d8 = gn
		aa = a3
		goto l
	}
	dV = gn
	dW = 0
	goto dK
dL:
	a4 = 0
	qz = m.G1
	if qz == 2 {
		goto h3
	}
	a6 = 16897321
	aq = a4
	gp = a4
	gq = a4
	dX = a4
h4:
	qJ = m.G1
	if qJ == 2 {
		goto h5
	}
	cq = a4
h6:
	qQ = m.G1
	if qQ == 0 {
		goto h7
	}
	dY = gp
	Z = gq
h8:
	qU = m.G1
	if qU == 0 {
		goto h9
	}
	cr = dY
ia:
	qV = m.G1
	gs = 0
	if base.B2i32(qV == gs)|base.B2i32(cq == gs) != 0 {
		goto ib
	}
	cs = cr
ic:
	qY = m.G1
	if qY == 0 {
		goto id
	}
	ct = dX
ie:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(cq == 1) != 0 {
		goto ig
	}
	dZ = aq
ih:
	q3 = m.G1
	if q3 == 0 {
		goto ii
	}
	d0 = a6
	d1 = dZ
	d2 = cs
ij:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(cq == 2) != 0 {
		goto ik
	}
v:
	q9 = m.G1
	if q9 == 0 {
		goto il
	}
w:
	rj = m.G1
	if rj == 1 {
		h = e
		i = dV
		j = f
		k = dW
		l = K
		n = L
		o = a2
		p = x
		q = O
		r = H
		t = d
		s = 54
		goto a
	}
	goto dM
h3:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 20
	qD = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(qD)))
	qE = *(*int32)(unsafe.Add(a, uint32(a5)))
	qF = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	qG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	qH = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = qE
	aq = qI
	gp = qF
	gq = qG
	dX = qH
	goto h4
j:
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = d7
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 4
	rf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = d6
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 20
	goto w
h5:
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM - 4
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	cq = qP
	goto h6
h7:
	qR = m.G0
	gr = qR - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	qS = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	dY = base.B2i32(qT&-3 == 0)
	Z = gr
	goto h8
h9:
	if dY != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aq
	cr = Z + 8
	goto ia
ib:
	m.StepsLeft = b - 1
	qW = Fn8720(m, cr)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		d3 = a6
		d4 = aq
		d5 = cr
		d6 = dX
		d7 = 0
		goto j
	}
	cs = qW
	goto ic
id:
	qZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ct = qZ
	goto ie
ig:
	m.StepsLeft = b - 1
	q1 = Fn3894(m, 0, cs, ct, a6, aq)
	a = m.M
	b = m.StepsLeft
	gt = 1
	q2 = m.G1
	if q2 == gt {
		d3 = a6
		d4 = aq
		d5 = cs
		d6 = ct
		d7 = gt
		goto j
	}
	dZ = q1
	goto ih
ii:
	q4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = dZ
	q5 = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = q4
	d1 = q5
	d2 = Z + 12
	goto ij
ik:
	gu = 1
	m.StepsLeft = b - 1
	q7 = Fn8603(m, d0, d1, gu, d2)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == gu {
		d3 = d0
		d4 = d1
		d5 = d2
		d6 = ct
		d7 = 2
		goto j
	}
	goto v
il:
	m.G0 = Z + 16
	goto w
dN:
	cu = Q + 12
	cv = Q + 8
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn348(m, x, cu, cv)
	a = m.M
	b = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		h = e
		i = cu
		j = f
		k = aa
		l = K
		n = L
		o = cv
		p = x
		q = O
		r = H
		t = d
		s = 55
		goto a
	}
	goto dQ
dR:
	ro = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	af = L + (K*60 + H*3600) - aa
	gv = base.B2i32(86399 < uint32(af))
	if af < 0 {
		goto im
	}
	gw = gv
in:
	gx = 86400
	if 86399 < uint32(af) {
		goto io
	}
	gy = af
ip:
	if af < 0 {
		goto iq
	}
	gz = gy
ir:
	a8 = gz
	cw = gv
	a9 = rp + gw
	ba = ro
	goto dS
im:
	gw = -1
	goto in
io:
	gy = af - gx
	goto ip
iq:
	gz = af + gx
	goto ir
dT:
	gA = 0
	rr = m.G1
	if rr == 2 {
		goto is
	}
	G = f
	gB = gA
	ah = float64(0)
it:
	ry = m.G1
	if ry == 2 {
		goto iu
	}
	ar = gA
iv:
	rF = m.G1
	if rF != 0 {
		goto iw
	}
	ea = base.B2i32(G == 0)
ix:
	rG = m.G1
	if rG == 0 {
		goto iy
	}
	eb = ea
iz:
	rI = m.G1
	gE = 0
	if base.B2i32(rI == gE)|base.B2i32(ar == gE) != 0 {
		goto iA
	}
iB:
	rK = m.G1
	if rK == 0 {
		goto iC
	}
	gF = eb
iD:
	rL = m.G1
	if rL == 0 {
		goto iE
	}
	as = gF
iF:
	rN = m.G1
	if rN == 0 {
		goto iG
	}
iH:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(ar == 1) != 0 {
		goto iI
	}
	eA = ah
iJ:
	rQ = m.G1
	if rQ == 0 {
		goto iK
	}
	eB = eA
iL:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(ar == 2) != 0 {
		goto iM
	}
	eC = eB
iN:
	rT = m.G1
	if rT == 0 {
		goto iO
	}
	eD = eC
iP:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(ar == 3) != 0 {
		goto iQ
	}
iR:
	rW = m.G1
	if rW == 0 {
		goto iS
	}
	gL = eD
iT:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(ar == 4) != 0 {
		goto iU
	}
	gI = G
iV:
	r0 = m.G1
	if r0 == 0 {
		goto iW
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	sa = m.G1
	if sa == 1 {
		h = e
		i = a8
		j = f
		k = aa
		l = cw
		n = a9
		o = ba
		p = x
		q = O
		r = H
		t = d
		s = 56
		goto a
	}
	cz = av
	goto dU
is:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 16
	rv = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(d9)))
	rx = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	sJ = *(*float64)(unsafe.Add(a, uint32(d9)+8))
	G = rw
	gB = rx
	ah = sJ
	goto it
f:
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = bc
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 4
	r6 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = G
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = bb
	*(*float64)(unsafe.Add(a, uint32(ec)+8)) = bn
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 16
	av = float64(0)
	goto c
iu:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 4
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	ar = rE
	goto iv
iw:
	ea = gB
	goto ix
iy:
	if ea == 0 {
		goto iX
	}
iY:
	gC = 0
	gD = base.B2i32(G&1 == gC)
	if gD == gC {
		goto iZ
	}
	eb = gD
	goto iz
iX:
	rH = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		gF = rH
		goto iD
	}
	goto iY
iZ:
	av = base.F64_convert_i32_s(G >> 1)
	goto c
iA:
	m.StepsLeft = b - 1
	Fn3930(m, G, 16798671)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		bb = eb
		bn = ah
		bc = 0
		goto f
	}
	goto iB
iC:
	base.Wasm_trap_unreachable()
	for {
	}
iE:
	rM = *(*int32)(unsafe.Add(a, uint32(G)))
	as = rM&31 - 4
	goto iF
iG:
	switch as {
	case 0:
		goto i0
	case 1:
		eD = ah
		goto iP
	default:
		gL = ah
		goto iT
	case 6:
	case 11:
		eB = ah
		goto iL
	}
	goto iH
i0:
	sK = *(*float64)(unsafe.Add(a, uint32(G+12)))
	av = sK
	goto c
iI:
	m.StepsLeft = b - 1
	sL = Fn3195(m, G)
	a = m.M
	b = m.StepsLeft
	gG = 1
	rP = m.G1
	if rP == gG {
		bb = as
		bn = ah
		bc = gG
		goto f
	}
	eA = sL
	goto iJ
iK:
	av = eA
	goto c
iM:
	m.StepsLeft = b - 1
	sM = Fn6006(m, G)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		bb = as
		bn = eB
		bc = 2
		goto f
	}
	eC = sM
	goto iN
iO:
	av = eC
	goto c
iQ:
	m.StepsLeft = b - 1
	Fn3930(m, G, 16798671)
	a = m.M
	b = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		bb = as
		bn = eD
		bc = 3
		goto f
	}
	goto iR
iS:
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	gH = 4
	m.StepsLeft = b - 1
	rY = Fn5985(m, G, gH, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		bb = as
		bn = gL
		bc = gH
		goto f
	}
	gI = rY
	goto iV
iW:
	sN = *(*float64)(unsafe.Add(a, uint32(gI+12)))
	av = sN
	goto c
dV:
	at = 0
	m.StepsLeft = b - 1
	sc = Fn368(m, e, ba, a9, a8, O, aa, cz, at, at, at, at, at, at, 3)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		h = e
		i = a8
		j = f
		k = aa
		l = cw
		n = a9
		o = ba
		p = x
		q = O
		r = H
		t = cz
		s = 57
		goto a
	}
	ed = sc
	goto dW
dX:
	m.G0 = Q + 16
	m.StepsLeft = b
	return ed
dZ:
	sg = *(*int32)(unsafe.Add(a, _consts[19]))
	cx = sg
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn3887(m, cx, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		h = cx
		i = ee
		j = f
		k = ef
		l = eg
		n = eh
		o = ei
		p = ej
		q = ek
		r = el
		t = eE
		s = 58
		goto a
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	sl = *(*int32)(unsafe.Add(a, _consts[19]))
	cy = sl
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn3887(m, cy, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		h = cy
		i = em
		j = f
		k = en
		l = eo
		n = ep
		o = eq
		p = er
		q = es
		r = et
		t = eF
		s = 59
		goto a
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	sq = *(*int32)(unsafe.Add(a, _consts[19]))
	eu = sq
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn3887(m, eu, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		h = eu
		i = be
		j = f
		k = bf
		l = bg
		n = bh
		o = bi
		p = bj
		q = bk
		r = bl
		t = bo
		s = 60
		goto a
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, gK, gL, gM, gN, gO, K, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var c, ab, ek, bu, V, el, y, z, A, gY, gZ, g0, g1, g2, g3, g4 int32
	var d, g5, g6, em, g7, aF, s, g8, en, g9, eo, ha, hb, cR, hc, cS int32
	var hd, he, bv, hf, hg, ep, hh, bw, hi, aG, hj, hk, aH, hl, eq, hm int32
	var hn, ho, cT, hp, cU, hq, hr, bx, hs, ht, hu, H, hv, by, hw, hx int32
	var aI, hy, er, hz, es, hA, hB, cV, hC, cW, hD, hE, bz, hF, hG, hH int32
	var L, hI, hJ, aJ, hK, hL, hM, hN, et, aK, hO, eu, hP, hQ, hR, hS int32
	var hT, cX, hU, hV, t, ev, hW, hX, hY, hZ, h0, h1, h2, ak, h3, cY int32
	var h4, h5, ew, ex, cZ, h6, ey, h7, h8, ez, h9, ia, al, ib, ic, eA int32
	var id, ie, ig, ih, ii, ij, ik, il, im, eB, in, io, eC, ip, aL, aM int32
	var iq, ir, is, it, iu, iv, c0, iw, ix, iy, iz, iA, aN, am, an, ao int32
	var iB, iC, iD, bA, iE, iF, iG, iH, bB, bC, bD, iI, iJ, iK, bE, iL int32
	var eD, eE, bF, ap, W, B, o, p, iM, iN, aO, iO, eF, iP, iQ, iR int32
	var c1, iS, c2, iT, iU, bG, iV, iW, iX, C, iY, bH, iZ, i0, aP, i1 int32
	var eG, i2, i3, i4, c3, i5, c4, i6, i7, bI, i8, i9, ja, N, jb, jc int32
	var jd, aQ, je, eH, jf, jg, jh, c5, ji, c6, jj, jk, bJ, jl, jm, jn int32
	var ac, jo, eI, c7, jp, jq, jr, aR, js, jt, eJ, bK, aq, D, u, ju int32
	var jv, aS, jw, eK, jx, jy, jz, c8, jA, c9, jB, jC, bL, jD, jE, jF int32
	var ar, jG, bM, jH, jI, aT, jJ, eL, jK, jL, jM, da, jN, db, jO, jP int32
	var bN, jQ, jR, jS, Z, jT, eM, dc, jU, jV, jW, jX, jY, jZ, dd, j0 int32
	var j1, j2, eN, O, eO, j3, j4, j5, j6, j7, j8, j9, eP, ka, kb, eQ int32
	var de, aU, kc, kd, eR, eS, eT, eU, eV, eW, eX, ke, bO, kf, eY, eZ int32
	var kg, kh, e0, aV, ki, kj, kk, kl, km, kn, ko, df, kp, kq, kr, e1 int32
	var ks, dg, e2, kt, e3, e4, P, ku, kv, aW, kw, e5, kx, ky, kz, dh int32
	var kA, di, kB, kC, bP, kD, kE, kF, Q, kG, e6, dj, kH, e7, kI, kJ int32
	var kK, kL, kM, dk, kN, kO, kP, bQ, bR, e8, kQ, kR, kS, kT, kU, kV int32
	var kW, e9, kX, kY, bS, kZ, k0, bT, k1, fa, k2, k3, dl, k4, fb, k5 int32
	var k6, k7, k8, k9, la, lb, dm, lc, ld, le, fc, lf, dn, lg, lh, bU int32
	var li, lj, lk, ad, ll, fd, do, lm, ln, lo, lp, lq, lr, I, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, ae, as, af, fe, at, ff, aX, aY int32
	var aZ, a0, lC, lD, lE, lF, lG, lH, lI, au, lJ, lK, fg, x, bV, lL int32
	var lM, fh, lN, lO, fi, av, lP, a1, lQ, lR, lS, fj, lT, fk, a2, lU int32
	var fl, lV, lW, lX, lY, lZ, dp, l2, l3, v, fm, l4, l5, l6, l7, l8 int32
	var l9, ma, aw, mb, dq, mc, md, fn, fo, dr, me, fp, mf, mg, fq, mh int32
	var mi, ax, mj, mk, fr, ml, mm, mn, mo, mp, mq, mr, ms, mt, fs, mu int32
	var mv, ft, mw, a3, a4, mx, my, mz, mA, mB, mC, ds, mD, mE, mF, mG int32
	var mH, bW, bX, bY, bZ, b0, b1, mI, mJ, mK, dt, mL, mM, mN, du, b2 int32
	var dv, mO, mP, mQ, mR, fu, fv, mS, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, mT, mU, mV, mW, mX, mY, J, mZ, m0, m1, fw, m2, bf, m3 int32
	var m4, fx, bg, ay, E, w, m5, fy, m6, m7, m8, m9, na, dw, nb, nc int32
	var nd, b3, b4, fz, ne, nf, ng, nh, ni, nj, nk, fA, nl, nm, b5, nn int32
	var no, b6, np, fB, nq, nr, dx, ns, fC, nt, nu, nv, nw, nx, ny, nz int32
	var dy, nA, nB, nC, fD, nD, dz, nE, nF, b7, nG, nH, nI, bh, nJ, nK int32
	var az, fE, nL, fF, nM, nN, nO, nP, nQ, dA, nR, nS, nT, b8, b9, fG int32
	var nU, nV, nW, nX, nY, nZ, n0, fH, n1, n2, ca, n3, n4, cb, n5, fI int32
	var n6, n7, dB, n8, fJ, n9, oa, ob, oc, od, oe, of, dC, og, oh, oi int32
	var fK, oj, dD, ok, ol, cc, om, on, oo, aa, op, fL, dE, oq, dF, or int32
	var os, ot, ou, ov, dG, ow, ox, oy, bi, bj, fM, oz, oA, oB, oC, oD int32
	var oE, oF, fN, oG, oH, fO, bk, fP, oI, fQ, oJ, cd, oK, fR, fS, oL int32
	var oM, fT, fU, oN, oO, oP, oQ, oR, oS, oT, dH, oU, oV, oW, fV, oX int32
	var dI, fW, oY, fX, R, dJ, oZ, fY, o0, o1, o2, o3, o4, dK, o5, o6 int32
	var o7, ce, cf, fZ, o8, o9, pa, pb, pc, pd, pe, f0, pf, pg, cg, ph int32
	var pi, ch, pj, f1, pk, pl, dL, pm, f2, pn, po, pp, pq, pr, ps, pt int32
	var dM, pu, pv, pw, f3, px, dN, py, pz, ci, pA, pB, pC, S, pD, f4 int32
	var dO, pE, f5, pF, pG, pH, pI, pJ, dP, pK, pL, pM, cj, ck, f6, pN int32
	var pO, pP, pQ, pR, pS, pT, f7, pU, pV, cl, pW, pX, cm, pY, f8, pZ int32
	var p0, dQ, p1, f9, p2, p3, p4, p5, p6, p7, p8, dR, p9, qa, qb, ga int32
	var qc, dS, qd, qe, cn, qf, qg, qh, ag, qi, gb, dT, qj, gc, qk, ql int32
	var bl, qm, qn, gd, bm, aA, X, F, qo, ge, qp, qq, qr, qs, qt, dU int32
	var qu, qv, qw, co, cp, gf, qx, qy, qz, qA, qB, qC, qD, gg, qE, qF int32
	var cq, qG, qH, cr, qI, gh, qJ, qK, dV, qL, gi, qM, qN, qO, qP, qQ int32
	var qR, qS, dW, qT, qU, qV, gj, qW, dX, qX, qY, cs, qZ, q0, q1, bn int32
	var q2, ct, q3, bo, q4, gk, q5, q6, q7, q8, q9, dY, ra, rb, rc, cu int32
	var cv, gl, rd, re, rf, rg, rh, ri, rj, gm, rk, rl, cw, rm, rn, cx int32
	var ro, gn, rp, rq, dZ, rr, gp, rs, rt, ru, rv, rw, rx, ry, d0, rz int32
	var rA, rB, gq, rC, d1, rD, rE, cy, rF, rG, rH, cz, rI, rJ, gr, gs int32
	var cA, cB, rK, cC, rL, gt, rM, rN, cD, rO, cE, rP, gu, rQ, rR, Y int32
	var rS, rT, bp, d2, rU, gv, rV, rW, rX, rY, rZ, d3, r0, r1, r2, cF int32
	var cG, gw, r3, r4, r5, r6, r7, r8, r9, gx, sa, sb, cH, sc, sd, cI int32
	var se, gy, sf, sg, d4, sh, gz, si, sj, sk, sl, sm, sn, so, d5, sp int32
	var sq, sr, gA, ss, d6, st, su, cJ, sv, sw, sx, ah, sy, sz, aB, d7 int32
	var sA, gB, sB, sC, sD, sE, sF, d8, sG, sH, sI, cK, cL, gC, sJ, sK int32
	var sL, sM, sN, sO, sP, gD, sQ, sR, cM, sS, sT, cN, sU, gE, sV, sW int32
	var d9, sX, gF, sY, sZ, s0, s1, s2, s3, s4, ea, s5, s6, s7, gG, s8 int32
	var eb, s9, ta, cO, tb, tc, td, cP, te, tf, tg, th, gH, T, ti, e int32
	var f, g, h, i, j, k, l, tj, tk, tl, tm, tn, to, U, tp, tq int32
	var tr int32
	var ts, G, tt, ai, tu, tv, ec, ed, tw, ee, ef, gI, tx, bq, aC, aD float64
	var q, ty, br, tz, aj, tA, tB, eg, eh, tC, ei, ej, gJ, tD, bs, aE float64
	var cQ, bt, n float64
	r = 0
	gK = m.G1
	if gK == 2 {
		goto z
	}
	c = l0
	ab = l1
	ek = r
	bu = r
	V = r
	el = r
	y = r
	z = r
	A = r
	G = float64(0)
A:
	gY = m.G1
	if gY == 2 {
		goto B
	}
	d = r
C:
	g5 = m.G1
	if g5 == 0 {
		goto D
	}
	aF = ek
	s = el
E:
	g8 = m.G1
	if aF != 0 {
		goto F
	}
	en = 1
G:
	if en != 0 {
		goto H
	}
	cS = aF
I:
	hd = m.G1
	if hd == 0 {
		goto J
	}
	bv = cS
K:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bw = bv
M:
	hi = m.G1
	if hi != 0 {
		goto N
	}
	aG = base.B2i32(bw != 2)
O:
	hj = m.G1
	if hj == 0 {
		goto P
	}
	aH = bw
Q:
	hl = m.G1
	if aH != 0 {
		goto R
	}
	eq = 1
S:
	if eq != 0 {
		goto T
	}
	cU = aH
U:
	hq = m.G1
	if hq == 0 {
		goto V
	}
	bx = cU
W:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
	H = bx
Y:
	hv = m.G1
	if hv != 0 {
		goto Z
	}
	by = base.B2i32(H == 2)
aa:
	hw = m.G1
	if hw == 0 {
		goto ab
	}
	aI = by
ac:
	hy = m.G1
	if aI != 0 {
		goto ad
	}
	er = 1
ae:
	if er != 0 {
		goto af
	}
	cW = aI
ag:
	hD = m.G1
	if hD == 0 {
		goto ah
	}
	bz = cW
ai:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	L = bz
ak:
	hI = m.G1
	if hI == 0 {
		goto al
	}
	aJ = V
am:
	hK = m.G1
	if hK|aJ != 0 {
		goto an
	}
	aK = H >> 1
ao:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
	aD = G
aq:
	iA = m.G1
	if iA == 0 {
		goto ar
	}
	aN = aJ
	am = y
	an = z
	ao = A
as:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 8) != 0 {
		goto at
	}
	bA = aK
au:
	iE = m.G1
	if iE == 0 {
		goto av
	}
	bB = bA
	bC = L
	bD = aN
aw:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 9) != 0 {
		goto ax
	}
ay:
	iK = m.G1
	if iK == 0 {
		goto az
	}
	eD = bB
	eE = bC
aA:
	bF = eD
	ap = eE
	W = bD
	B = am
	o = an
	p = ao
	q = aD
i:
	iM = m.G1
	if iM == 0 {
		goto aB
	}
	aO = bF
aC:
	iO = m.G1
	if aO != 0 {
		goto aD
	}
	eF = 1
aE:
	if eF != 0 {
		goto aF
	}
	c2 = aO
aG:
	iT = m.G1
	if iT == 0 {
		goto aH
	}
	bG = c2
aI:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	C = ap
aK:
	iY = m.G1
	if iY != 0 {
		goto aL
	}
	bH = base.B2i32(C == 2)
aM:
	iZ = m.G1
	if iZ == 0 {
		goto aN
	}
	aP = bH
aO:
	i1 = m.G1
	if aP != 0 {
		goto aP
	}
	eG = 1
aQ:
	if eG != 0 {
		goto aR
	}
	c4 = aP
aS:
	i6 = m.G1
	if i6 == 0 {
		goto aT
	}
	bI = c4
aU:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 13) != 0 {
		goto aV
	}
	N = bI
aW:
	jb = m.G1
	if jb == 0 {
		goto aX
	}
	aQ = W
aY:
	je = m.G1
	if aQ != 0 {
		goto aZ
	}
	eH = 1
a0:
	if eH != 0 {
		goto a1
	}
	c6 = aQ
a2:
	jj = m.G1
	if jj == 0 {
		goto a3
	}
	bJ = c6
a4:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 15) != 0 {
		goto a5
	}
	ac = bJ
a6:
	jo = m.G1
	if jo == 0 {
		goto a7
	}
	c7 = B
a8:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 16) != 0 {
		goto a9
	}
	aR = N
ba:
	js = m.G1
	if js == 0 {
		goto bb
	}
	eJ = C
bc:
	bK = aR
	aq = eJ
	D = ac
	u = c7
j:
	ju = m.G1
	if ju == 0 {
		goto bd
	}
	aS = bK
be:
	jw = m.G1
	if aS != 0 {
		goto bf
	}
	eK = 1
bg:
	if eK != 0 {
		goto bh
	}
	c9 = aS
bi:
	jB = m.G1
	if jB == 0 {
		goto bj
	}
	bL = c9
bk:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(d == 18) != 0 {
		goto bl
	}
	ar = aq
bm:
	jG = m.G1
	if jG != 0 {
		goto bn
	}
	bM = base.B2i32(ar != 2)
bo:
	jH = m.G1
	if jH == 0 {
		goto bp
	}
	aT = bM
bq:
	jJ = m.G1
	if aT != 0 {
		goto br
	}
	eL = 1
bs:
	if eL != 0 {
		goto bt
	}
	db = aT
bu:
	jO = m.G1
	if jO == 0 {
		goto bv
	}
	bN = db
bw:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 20) != 0 {
		goto bx
	}
	Z = bN
by:
	jT = m.G1
	if jT == 0 {
		goto bz
	}
	dc = ar
bA:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 21) != 0 {
		goto bB
	}
	dg = dc
bC:
	if dg != 0 {
		goto bD
	}
	e2 = Z
bE:
	kt = m.G1
	if kt != 0 {
		goto bF
	}
	e3 = e2
bG:
	e4 = Z
	P = e3
bH:
	ku = m.G1
	if ku == 0 {
		goto bI
	}
	aW = e4
bJ:
	kw = m.G1
	if aW != 0 {
		goto bK
	}
	e5 = 1
bL:
	if e5 != 0 {
		goto bM
	}
	di = aW
bN:
	kB = m.G1
	if kB == 0 {
		goto bO
	}
	bP = di
bP:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(d == 23) != 0 {
		goto bQ
	}
	Q = bP
bR:
	kG = m.G1
	if kG == 0 {
		goto bS
	}
	dj = D
bT:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 24) != 0 {
		goto bU
	}
	dn = dj
bV:
	lg = m.G1
	if lg == 0 {
		goto bW
	}
	bU = dn
bX:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 25) != 0 {
		goto bY
	}
	ad = bU
bZ:
	ll = m.G1
	if ll == 0 {
		goto b0
	}
	do = u
b1:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 26) != 0 {
		goto b2
	}
	bf = Q
b3:
	m3 = m.G1
	if m3 == 0 {
		goto b4
	}
	fx = P
b5:
	bg = bf
	ay = fx
	E = ad
	w = do
k:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(d == 27) != 0 {
		goto b6
	}
	dz = bg
b7:
	nE = m.G1
	if nE == 0 {
		goto b8
	}
	b7 = dz
b9:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 28) != 0 {
		goto ca
	}
	bh = b7
cb:
	nJ = m.G1
	nK = m.G1
	if nK != 0 {
		goto cc
	}
	az = base.B2i32(bh != 2)
cd:
	if az != 0 {
		goto ce
	}
	fE = 1
cf:
	if fE != 0 {
		goto cg
	}
	R = bh
	dJ = az
ch:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(d == 32) != 0 {
		goto ci
	}
	dN = dJ
cj:
	py = m.G1
	if py == 0 {
		goto ck
	}
	ci = dN
cl:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(d == 33) != 0 {
		goto cm
	}
	S = ci
cn:
	pD = m.G1
	if pD == 0 {
		goto co
	}
	dO = E
cp:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(d == 34) != 0 {
		goto cq
	}
	dS = dO
cr:
	qd = m.G1
	if qd == 0 {
		goto cs
	}
	cn = dS
ct:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(d == 35) != 0 {
		goto cu
	}
	ag = cn
cv:
	qi = m.G1
	if qi == 0 {
		goto cw
	}
	dT = w
cx:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(d == 36) != 0 {
		goto cy
	}
	bl = R
cz:
	qm = m.G1
	if qm == 0 {
		goto cA
	}
	gd = S
cB:
	bm = bl
	aA = gd
	X = ag
	F = dT
l:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(d == 37) != 0 {
		goto cC
	}
	dX = bm
cD:
	qX = m.G1
	if qX == 0 {
		goto cE
	}
	cs = dX
cF:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(d == 38) != 0 {
		goto cG
	}
	bn = aA
cH:
	q2 = m.G1
	if q2 != 0 {
		goto cI
	}
	ct = base.B2i32(bn != 2)
cJ:
	q3 = m.G1
	if q3 == 0 {
		goto cK
	}
	bo = ct
cL:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(d == 39) != 0 {
		goto cM
	}
	d1 = bn
cN:
	rD = m.G1
	if rD == 0 {
		goto cO
	}
	cy = d1
cP:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(d == 40) != 0 {
		goto cQ
	}
	cz = cy
cR:
	rI = m.G1
	if rI == 0 {
		goto cS
	}
	gr = X
cT:
	gs = bo
	cA = cz
	cB = gr
cU:
	rK = m.G1
	if rK == 0 {
		goto cV
	}
	cC = gs
cW:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(d == 41) != 0 {
		goto cX
	}
	cD = cA
cY:
	rO = m.G1
	if rO == 0 {
		goto cZ
	}
	cE = cC
c0:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(d == 42) != 0 {
		goto c1
	}
	Y = cD
c2:
	rS = m.G1
	if rS == 0 {
		goto c3
	}
	bp = cE
	d2 = cB
c4:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(d == 43) != 0 {
		goto c5
	}
	d6 = d2
c6:
	st = m.G1
	if st == 0 {
		goto c7
	}
	cJ = d6
c8:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(d == 44) != 0 {
		goto c9
	}
	ah = cJ
da:
	sy = m.G1
	if sy == 0 {
		goto db
	}
	aB = bp
	d7 = F
dc:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(d == 45) != 0 {
		goto dd
	}
	eb = d7
de:
	s9 = m.G1
	if s9 == 0 {
		goto df
	}
	cO = eb
dg:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(d == 46) != 0 {
		goto dh
	}
	cP = c
di:
	te = m.G1
	if base.B2i32(te == 0)&base.B2i32(cP == 2) != 0 {
		T = aB
		goto b
	}
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(d == 47) != 0 {
		goto dj
	}
	gH = aB
dk:
	T = gH
b:
	ti = m.G1
	if ti == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 44
	gO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(K)))
	gQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ts = *(*float64)(unsafe.Add(a, uint32(K)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+36))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+40))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = gP
	ab = gX
	ek = gQ
	bu = gR
	V = gS
	el = gT
	y = gU
	z = gV
	A = gW
	G = ts
	goto A
a:
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = l
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 4
	to = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(U))) = e
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(U)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = k
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 44
	m.StepsLeft = b
	return 0
B:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	d = g4
	goto C
D:
	g6 = m.G0
	em = g6 - 48
	m.G0 = em
	g7 = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = g7
	s = em
	goto E
F:
	en = g8
	goto G
H:
	g9 = m.G1
	eo = 0
	if base.B2i32(g9 == eo)|base.B2i32(d == eo) != 0 {
		goto dm
	}
	cR = aF
dn:
	hc = m.G1
	if hc == 0 {
		goto do
	}
dp:
	cS = cR
	goto I
dm:
	m.StepsLeft = b - 1
	ha = Fn7829(m, 16893006, 2)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		e = c
		f = aF
		g = bu
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 0
		goto a
	}
	cR = ha
	goto dn
do:
	*(*int32)(unsafe.Add(a, _consts[20])) = cR
	goto dp
J:
	m.StepsLeft = b - 1
	he = Fn7835(m, cS)
	a = m.M
	b = m.StepsLeft
	bv = he
	goto K
L:
	m.StepsLeft = b - 1
	hg = Fn4652(m, c, bv)
	a = m.M
	b = m.StepsLeft
	ep = 1
	hh = m.G1
	if hh == ep {
		e = c
		f = bv
		g = bu
		h = V
		i = y
		j = z
		k = A
		n = G
		l = ep
		goto a
	}
	bw = hg
	goto M
N:
	aG = bu
	goto O
P:
	if aG != 0 {
		T = bw
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, _consts[21]))
	aH = hk
	goto Q
R:
	eq = hl
	goto S
T:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 2) != 0 {
		goto dq
	}
	cT = aH
dr:
	hp = m.G1
	if hp == 0 {
		goto ds
	}
dt:
	cU = cT
	goto U
dq:
	m.StepsLeft = b - 1
	hn = Fn7829(m, 16781375, 4)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		e = c
		f = aH
		g = aG
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 2
		goto a
	}
	cT = hn
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[21])) = cT
	goto dt
V:
	m.StepsLeft = b - 1
	hr = Fn7835(m, cU)
	a = m.M
	b = m.StepsLeft
	bx = hr
	goto W
X:
	m.StepsLeft = b - 1
	ht = Fn4652(m, c, bx)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		e = c
		f = bx
		g = aG
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 3
		goto a
	}
	H = ht
	goto Y
Z:
	by = aG
	goto aa
ab:
	if by != 0 {
		bF = H
		ap = by
		W = V
		B = y
		o = z
		p = A
		q = G
		goto i
	}
	hx = *(*int32)(unsafe.Add(a, _consts[22]))
	aI = hx
	goto ac
ad:
	er = hy
	goto ae
af:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 4) != 0 {
		goto du
	}
	cV = aI
dv:
	hC = m.G1
	if hC == 0 {
		goto dw
	}
dx:
	cW = cV
	goto ag
du:
	es = 4
	m.StepsLeft = b - 1
	hA = Fn7829(m, 16831398, es)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		e = c
		f = H
		g = aI
		h = V
		i = y
		j = z
		k = A
		n = G
		l = es
		goto a
	}
	cV = hA
	goto dv
dw:
	*(*int32)(unsafe.Add(a, _consts[22])) = cV
	goto dx
ah:
	m.StepsLeft = b - 1
	hE = Fn7835(m, cW)
	a = m.M
	b = m.StepsLeft
	bz = hE
	goto ai
aj:
	m.StepsLeft = b - 1
	hG = Fn4652(m, c, bz)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		e = c
		f = H
		g = bz
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 5
		goto a
	}
	L = hG
	goto ak
al:
	hJ = base.B2i32(L == 2)
	if L == 2 {
		bF = H
		ap = L
		W = hJ
		B = y
		o = z
		p = A
		q = G
		goto i
	}
	aJ = base.B2i32(H&1 == 0)
	goto am
an:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 6) != 0 {
		goto dy
	}
	et = H
dz:
	aK = et
	goto ao
dy:
	m.StepsLeft = b - 1
	hM = Fn5792(m, H)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		e = c
		f = H
		g = L
		h = aJ
		i = y
		j = z
		k = A
		n = G
		l = 6
		goto a
	}
	et = hM
	goto dz
ap:
	eu = 0
	hP = m.G1
	if hP == 2 {
		goto dA
	}
	t = ab
	ev = eu
	ai = float64(0)
dB:
	hW = m.G1
	if hW == 2 {
		goto dC
	}
	ak = eu
dD:
	h3 = m.G1
	if h3 != 0 {
		goto dE
	}
	cY = base.B2i32(t == 0)
dF:
	h4 = m.G1
	if h4 == 0 {
		goto dG
	}
	cZ = cY
dH:
	h6 = m.G1
	ey = 0
	if base.B2i32(h6 == ey)|base.B2i32(ak == ey) != 0 {
		goto dI
	}
dJ:
	h8 = m.G1
	if h8 == 0 {
		goto dK
	}
	ez = cZ
dL:
	h9 = m.G1
	if h9 == 0 {
		goto dM
	}
	al = ez
dN:
	ib = m.G1
	if ib == 0 {
		goto dO
	}
dP:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ak == 1) != 0 {
		goto dQ
	}
	ec = ai
dR:
	ie = m.G1
	if ie == 0 {
		goto dS
	}
	ed = ec
dT:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(ak == 2) != 0 {
		goto dU
	}
	ee = ed
dV:
	ii = m.G1
	if ii == 0 {
		goto dW
	}
	ef = ee
dX:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ak == 3) != 0 {
		goto dY
	}
dZ:
	il = m.G1
	if il == 0 {
		goto d0
	}
	gI = ef
d1:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(ak == 4) != 0 {
		goto d2
	}
	eC = t
d3:
	ip = m.G1
	if ip == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iz = m.G1
	if iz == 1 {
		e = c
		f = aK
		g = L
		h = aJ
		i = y
		j = z
		k = A
		n = G
		l = 7
		goto a
	}
	aD = aC
	goto aq
dA:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 16
	hT = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	hV = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	tt = *(*float64)(unsafe.Add(a, uint32(cX)+8))
	t = hU
	ev = hV
	ai = tt
	goto dB
e:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = aM
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = t
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aL
	*(*float64)(unsafe.Add(a, uint32(c0)+8)) = bq
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 16
	aC = float64(0)
	goto c
dC:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ak = h2
	goto dD
dE:
	cY = ev
	goto dF
dG:
	if cY == 0 {
		goto d5
	}
d6:
	ew = 0
	ex = base.B2i32(t&1 == ew)
	if ex == ew {
		goto d7
	}
	cZ = ex
	goto dH
d5:
	h5 = base.B2i32(t&3 == 0)
	if t&3 == 0 {
		ez = h5
		goto dL
	}
	goto d6
d7:
	aC = base.F64_convert_i32_s(t >> 1)
	goto c
dI:
	m.StepsLeft = b - 1
	Fn3930(m, t, 16798671)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		aL = cZ
		bq = ai
		aM = 0
		goto e
	}
	goto dJ
dK:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	al = ia&31 - 4
	goto dN
dO:
	switch al {
	case 0:
		goto d8
	case 1:
		ef = ai
		goto dX
	default:
		gI = ai
		goto d1
	case 6:
	case 11:
		ed = ai
		goto dT
	}
	goto dP
d8:
	tu = *(*float64)(unsafe.Add(a, uint32(t+12)))
	aC = tu
	goto c
dQ:
	m.StepsLeft = b - 1
	tv = Fn3195(m, t)
	a = m.M
	b = m.StepsLeft
	eA = 1
	id = m.G1
	if id == eA {
		aL = al
		bq = ai
		aM = eA
		goto e
	}
	ec = tv
	goto dR
dS:
	aC = ec
	goto c
dU:
	m.StepsLeft = b - 1
	tw = Fn6006(m, t)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		aL = al
		bq = ed
		aM = 2
		goto e
	}
	ee = tw
	goto dV
dW:
	aC = ee
	goto c
dY:
	m.StepsLeft = b - 1
	Fn3930(m, t, 16798671)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		aL = al
		bq = ef
		aM = 3
		goto e
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	eB = 4
	m.StepsLeft = b - 1
	in = Fn5985(m, t, eB, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		aL = al
		bq = gI
		aM = eB
		goto e
	}
	eC = in
	goto d3
d4:
	tx = *(*float64)(unsafe.Add(a, uint32(eC+12)))
	aC = tx
	goto c
ar:
	aN = s + 44
	am = s + 36
	an = s + 32
	ao = s + 28
	goto as
at:
	m.StepsLeft = b - 1
	iC = Fn343(m, L, aK, aD, aN, am, an, ao)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		e = c
		f = aK
		g = L
		h = aN
		i = am
		j = an
		k = ao
		n = aD
		l = 8
		goto a
	}
	bA = iC
	goto au
av:
	iF = base.B2i32(bA == 0)
	if bA == 0 {
		bF = iF
		ap = L
		W = aN
		B = am
		o = an
		p = ao
		q = aD
		goto i
	}
	iG = *(*int32)(unsafe.Add(a, uint32(s)+32))
	iH = *(*int32)(unsafe.Add(a, uint32(s)+44))
	bB = iH
	bC = iG
	bD = s + 40
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn357(m, bB, bC, bD)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		e = c
		f = bB
		g = bC
		h = bD
		i = am
		j = an
		k = ao
		n = aD
		l = 9
		goto a
	}
	goto ay
az:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+40))
	iL = base.B2i32(bE != 2)
	if bE != 2 {
		T = bE
		goto b
	}
	eD = bE
	eE = iL
	goto aA
aB:
	iN = *(*int32)(unsafe.Add(a, _consts[23]))
	aO = iN
	goto aC
aD:
	eF = iO
	goto aE
aF:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(d == 10) != 0 {
		goto d9
	}
	c1 = aO
ea:
	iS = m.G1
	if iS == 0 {
		goto eb
	}
ec:
	c2 = c1
	goto aG
d9:
	m.StepsLeft = b - 1
	iQ = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = c
		f = aO
		g = ap
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 10
		goto a
	}
	c1 = iQ
	goto ea
eb:
	*(*int32)(unsafe.Add(a, _consts[23])) = c1
	goto ec
aH:
	m.StepsLeft = b - 1
	iU = Fn7835(m, c2)
	a = m.M
	b = m.StepsLeft
	bG = iU
	goto aI
aJ:
	m.StepsLeft = b - 1
	iW = Fn4652(m, c, bG)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		e = c
		f = bG
		g = ap
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 11
		goto a
	}
	C = iW
	goto aK
aL:
	bH = bG
	goto aM
aN:
	if bH != 0 {
		bK = bH
		aq = C
		D = W
		u = B
		goto j
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[24]))
	aP = i0
	goto aO
aP:
	eG = i1
	goto aQ
aR:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 12) != 0 {
		goto ed
	}
	c3 = aP
ee:
	i5 = m.G1
	if i5 == 0 {
		goto ef
	}
eg:
	c4 = c3
	goto aS
ed:
	m.StepsLeft = b - 1
	i3 = Fn7829(m, 16837257, 3)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = c
		f = aP
		g = C
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 12
		goto a
	}
	c3 = i3
	goto ee
ef:
	*(*int32)(unsafe.Add(a, _consts[24])) = c3
	goto eg
aT:
	m.StepsLeft = b - 1
	i7 = Fn7835(m, c4)
	a = m.M
	b = m.StepsLeft
	bI = i7
	goto aU
aV:
	m.StepsLeft = b - 1
	i9 = Fn4652(m, c, bI)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		e = c
		f = bI
		g = C
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 13
		goto a
	}
	N = i9
	goto aW
aX:
	jc = base.B2i32(N == 2)
	if N == 2 {
		bK = N
		aq = C
		D = jc
		u = B
		goto j
	}
	jd = *(*int32)(unsafe.Add(a, _consts[25]))
	aQ = jd
	goto aY
aZ:
	eH = je
	goto a0
a1:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 14) != 0 {
		goto eh
	}
	c5 = aQ
ei:
	ji = m.G1
	if ji == 0 {
		goto ej
	}
ek:
	c6 = c5
	goto a2
eh:
	m.StepsLeft = b - 1
	jg = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = c
		f = N
		g = C
		h = aQ
		i = B
		j = o
		k = p
		n = q
		l = 14
		goto a
	}
	c5 = jg
	goto ei
ej:
	*(*int32)(unsafe.Add(a, _consts[25])) = c5
	goto ek
a3:
	m.StepsLeft = b - 1
	jk = Fn7835(m, c6)
	a = m.M
	b = m.StepsLeft
	bJ = jk
	goto a4
a5:
	m.StepsLeft = b - 1
	jm = Fn4652(m, c, bJ)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		e = c
		f = N
		g = C
		h = bJ
		i = B
		j = o
		k = p
		n = q
		l = 15
		goto a
	}
	ac = jm
	goto a6
a7:
	eI = base.B2i32(ac == 2)
	if ac == 2 {
		bK = N
		aq = C
		D = ac
		u = eI
		goto j
	}
	c7 = eI
	goto a8
a9:
	m.StepsLeft = b - 1
	jq = Fn385(m, ac, N, C, ab)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		e = c
		f = N
		g = C
		h = ac
		i = c7
		j = o
		k = p
		n = q
		l = 16
		goto a
	}
	aR = jq
	goto ba
bb:
	jt = base.B2i32(aR != 2)
	if aR != 2 {
		T = aR
		goto b
	}
	eJ = jt
	goto bc
bd:
	jv = *(*int32)(unsafe.Add(a, _consts[26]))
	aS = jv
	goto be
bf:
	eK = jw
	goto bg
bh:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(d == 17) != 0 {
		goto el
	}
	c8 = aS
em:
	jA = m.G1
	if jA == 0 {
		goto en
	}
eo:
	c9 = c8
	goto bi
el:
	m.StepsLeft = b - 1
	jy = Fn7829(m, 16781380, 5)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		e = c
		f = aS
		g = aq
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 17
		goto a
	}
	c8 = jy
	goto em
en:
	*(*int32)(unsafe.Add(a, _consts[26])) = c8
	goto eo
bj:
	m.StepsLeft = b - 1
	jC = Fn7835(m, c9)
	a = m.M
	b = m.StepsLeft
	bL = jC
	goto bk
bl:
	m.StepsLeft = b - 1
	jE = Fn4652(m, c, bL)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e = c
		f = bL
		g = aq
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 18
		goto a
	}
	ar = jE
	goto bm
bn:
	bM = bL
	goto bo
bp:
	if bM != 0 {
		e4 = bM
		P = ar
		goto bH
	}
	jI = *(*int32)(unsafe.Add(a, _consts[27]))
	aT = jI
	goto bq
br:
	eL = jJ
	goto bs
bt:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 19) != 0 {
		goto ep
	}
	da = aT
eq:
	jN = m.G1
	if jN == 0 {
		goto er
	}
es:
	db = da
	goto bu
ep:
	m.StepsLeft = b - 1
	jL = Fn7829(m, 16781381, 4)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		e = c
		f = aT
		g = ar
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 19
		goto a
	}
	da = jL
	goto eq
er:
	*(*int32)(unsafe.Add(a, _consts[27])) = da
	goto es
bv:
	m.StepsLeft = b - 1
	jP = Fn7835(m, db)
	a = m.M
	b = m.StepsLeft
	bN = jP
	goto bw
bx:
	m.StepsLeft = b - 1
	jR = Fn4652(m, c, bN)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = c
		f = bN
		g = ar
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 20
		goto a
	}
	Z = jR
	goto by
bz:
	eM = base.B2i32(Z == 2)
	if Z == 2 {
		bg = Z
		ay = eM
		E = D
		w = u
		goto k
	}
	dc = eM
	goto bA
bB:
	jV = m.G1
	if jV == 2 {
		goto et
	}
	eN = 0
	O = Z
	eO = r
eu:
	j3 = m.G1
	if j3 == 2 {
		goto ev
	}
	eP = r
ew:
	ka = m.G1
	if ka == 0 {
		goto ex
	}
	de = eN
	aU = eO
ey:
	kc = m.G1
	if kc == 0 {
		goto ez
	}
	bO = de
eA:
	kf = m.G1
	eY = 0
	if base.B2i32(kf == eY)|base.B2i32(eP == eY) != 0 {
		goto eB
	}
	e0 = bO
eC:
	aV = e0
h:
	ki = m.G1
	if ki == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ks = m.G1
	if ks == 1 {
		e = c
		f = Z
		g = dc
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 21
		goto a
	}
	dg = e1
	goto bC
et:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 12
	jZ = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	j1 = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	eN = j2
	O = j0
	eO = j1
	goto eu
eE:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(df))) = O
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = aU
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 12
	e1 = 0
	goto m
ev:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eP = j9
	goto ew
ex:
	kb = m.G0
	eQ = kb - 16
	m.G0 = eQ
	de = base.B2i32(O == 0)
	aU = eQ
	goto ey
ez:
	if de != 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	kd = *(*int32)(unsafe.Add(a, uint32(O)))
	eT = kd & 31
eF:
	eU = 0
	switch eT - 10 {
	case 0:
		aV = eU
		goto h
	default:
	case 5:
		goto eG
	case 11:
		goto eH
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 1
	ke = *(*int32)(unsafe.Add(a, _consts[13]))
	bO = ke
	goto eA
n:
	eR = base.I32_rotl(O, int32(31))
	if int32(1)<<(uint(eR)%32)&43 != 0 {
		goto eJ
	}
	eS = 0
eK:
	if eS != 0 {
		goto eI
	}
	eT = O&1 | 20
	goto eF
eJ:
	eS = base.B2i32(uint32(eR) <= 5)
	goto eK
eG:
	eW = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if eW&1 == 0 {
		aV = eU
		goto h
	}
	if uint32(eW) < 2 {
		goto eL
	}
	eX = 0
eM:
	aV = eX
	goto h
eH:
	if uint32(O) < 2 {
		goto eN
	}
	eV = 0
eO:
	aV = eV
	goto h
eN:
	eV = 6
	goto eO
eL:
	eX = 6
	goto eM
eB:
	eZ = 1
	m.StepsLeft = b - 1
	kg = Fn8516(m, O, bO, eZ, aU)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == eZ {
		goto eE
	}
	e0 = kg
	goto eC
eD:
	m.G0 = aU + 16
	e1 = aV
	goto m
bD:
	e2 = 15
	goto bE
bF:
	e3 = dg
	goto bG
bI:
	kv = *(*int32)(unsafe.Add(a, _consts[28]))
	aW = kv
	goto bJ
bK:
	e5 = kw
	goto bL
bM:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 22) != 0 {
		goto eP
	}
	dh = aW
eQ:
	kA = m.G1
	if kA == 0 {
		goto eR
	}
eS:
	di = dh
	goto bN
eP:
	m.StepsLeft = b - 1
	ky = Fn7829(m, 16851769, 5)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		e = c
		f = aW
		g = P
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 22
		goto a
	}
	dh = ky
	goto eQ
eR:
	*(*int32)(unsafe.Add(a, _consts[28])) = dh
	goto eS
bO:
	m.StepsLeft = b - 1
	kC = Fn7835(m, di)
	a = m.M
	b = m.StepsLeft
	bP = kC
	goto bP
bQ:
	m.StepsLeft = b - 1
	kE = Fn4652(m, c, bP)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		e = c
		f = bP
		g = P
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 23
		goto a
	}
	Q = kE
	goto bR
bS:
	e6 = base.B2i32(Q == 2)
	if Q == 2 {
		bg = Q
		ay = P
		E = e6
		w = u
		goto k
	}
	dj = e6
	goto bT
bU:
	e7 = 0
	kI = m.G1
	if kI == 2 {
		goto eT
	}
	bQ = 18699604
	bR = 16831376
	e8 = e7
eU:
	kQ = m.G1
	if kQ == 2 {
		goto eV
	}
	e9 = e7
eW:
	kX = m.G1
	if kX == 0 {
		goto eX
	}
	bS = e8
eY:
	kZ = m.G1
	if kZ == 0 {
		goto eZ
	}
	bT = bS
e0:
	k1 = m.G1
	fa = 0
	if base.B2i32(k1 == fa)|base.B2i32(e9 == fa) != 0 {
		goto e1
	}
	dl = bT
e2:
	k4 = m.G1
	if k4 == 0 {
		goto e3
	}
e4:
	fb = dl
e5:
	k5 = m.G1
	if k5 == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lf = m.G1
	if lf == 1 {
		e = c
		f = Q
		g = P
		h = dj
		i = u
		j = o
		k = p
		n = q
		l = 24
		goto a
	}
	dn = fc
	goto bV
eT:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(dk)))
	kO = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bQ = kN
	bR = kO
	e8 = kP
	goto eU
e7:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bQ
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = bT
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	fc = 0
	goto o
eV:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	e9 = kW
	goto eW
eX:
	kY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = kY
	goto eY
eZ:
	if bS != 0 {
		fb = bS
		goto e5
	}
	m.StepsLeft = b - 1
	k0 = Fn9743(m, bR)
	a = m.M
	b = m.StepsLeft
	bT = k0
	goto e0
e1:
	m.StepsLeft = b - 1
	k2 = Fn7829(m, bR, bT)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		goto e7
	}
	dl = k2
	goto e2
e3:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dl
	goto e4
e6:
	fc = fb
	goto o
bW:
	m.StepsLeft = b - 1
	lh = Fn7835(m, dn)
	a = m.M
	b = m.StepsLeft
	bU = lh
	goto bX
bY:
	m.StepsLeft = b - 1
	lj = Fn4652(m, c, bU)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		e = c
		f = Q
		g = P
		h = bU
		i = u
		j = o
		k = p
		n = q
		l = 25
		goto a
	}
	ad = lj
	goto bZ
b0:
	fd = base.B2i32(ad == 2)
	if ad == 2 {
		bg = Q
		ay = P
		E = ad
		w = fd
		goto k
	}
	do = fd
	goto b1
b2:
	ln = m.G1
	if ln == 2 {
		goto e8
	}
	ae = ad
	as = Q
	af = P
	fe = r
	at = ab
	ff = r
	aX = r
	aY = r
	aZ = r
	a0 = r
	br = float64(0)
e9:
	lC = m.G1
	if lC == 2 {
		goto fa
	}
	au = r
fb:
	lJ = m.G1
	if lJ == 0 {
		goto fc
	}
	x = fe
	bV = ff
fd:
	lL = m.G1
	if lL|bV != 0 {
		goto fe
	}
	av = as >> 1
ff:
	lP = m.G1
	if lP != 0 {
		goto fg
	}
	a1 = base.B2i32(af&1 == 0)
fh:
	lQ = m.G1
	if a1|lQ != 0 {
		goto fi
	}
	a2 = af >> 1
fj:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(au == 2) != 0 {
		goto fk
	}
	cQ = br
fl:
	mH = m.G1
	if mH == 0 {
		goto fm
	}
	bW = at
	bX = a1
	bY = aX
	bZ = aY
	b0 = aZ
	b1 = a0
fn:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(au == 3) != 0 {
		goto fo
	}
	dt = ae
fp:
	mL = m.G1
	if mL == 0 {
		goto fq
	}
	du = dt
	b2 = av
	dv = a2
fr:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(au == 4) != 0 {
		goto fs
	}
ft:
	mQ = m.G1
	if mQ != 0 {
		goto fu
	}
	mR = *(*int32)(unsafe.Add(a, uint32(x)+24))
	fu = mR
fv:
	fv = fu
fw:
	mS = m.G1
	if mS == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m2 = m.G1
	if m2 == 1 {
		e = c
		f = Q
		g = P
		h = ad
		i = do
		j = o
		k = p
		n = q
		l = 26
		goto a
	}
	bf = fw
	goto b3
e8:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 48
	lr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(I)))
	lt = *(*int32)(unsafe.Add(a, uint32(I)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(I)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ty = *(*float64)(unsafe.Add(a, uint32(I)+24))
	lx = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ly = *(*int32)(unsafe.Add(a, uint32(I)+36))
	lz = *(*int32)(unsafe.Add(a, uint32(I)+40))
	lA = *(*int32)(unsafe.Add(a, uint32(I)+44))
	lB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = ls
	as = lB
	af = lt
	fe = lv
	at = lu
	ff = lw
	aX = lx
	aY = ly
	aZ = lz
	a0 = lA
	br = ty
	goto e9
f:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = be
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a9
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = bd
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 48
	fw = 0
	goto p
fa:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	au = lI
	goto fb
fc:
	lK = m.G0
	fg = lK - 32
	m.G0 = fg
	x = fg
	bV = base.B2i32(as&1 == 0)
	goto fd
fe:
	lM = m.G1
	fh = 0
	if base.B2i32(lM == fh)|base.B2i32(au == fh) != 0 {
		goto fy
	}
	fi = as
fz:
	av = fi
	goto ff
fy:
	m.StepsLeft = b - 1
	lN = Fn5792(m, as)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		a5 = ae
		a6 = as
		a7 = af
		a8 = at
		a9 = bV
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		bt = br
		be = 0
		goto f
	}
	fi = lN
	goto fz
fg:
	a1 = bV
	goto fh
fi:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(au == 1) != 0 {
		goto fA
	}
	fk = af
fB:
	a2 = fk
	goto fj
fA:
	m.StepsLeft = b - 1
	lS = Fn5792(m, af)
	a = m.M
	b = m.StepsLeft
	fj = 1
	lT = m.G1
	if lT == fj {
		a5 = ae
		a6 = av
		a7 = af
		a8 = at
		a9 = a1
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		bt = br
		be = fj
		goto f
	}
	fk = lS
	goto fB
fk:
	fl = 0
	lV = m.G1
	if lV == 2 {
		goto fC
	}
	v = at
	fm = fl
	aj = float64(0)
fD:
	l4 = m.G1
	if l4 == 2 {
		goto fE
	}
	aw = fl
fF:
	mb = m.G1
	if mb != 0 {
		goto fG
	}
	dq = base.B2i32(v == 0)
fH:
	mc = m.G1
	if mc == 0 {
		goto fI
	}
	dr = dq
fJ:
	me = m.G1
	fp = 0
	if base.B2i32(me == fp)|base.B2i32(aw == fp) != 0 {
		goto fK
	}
fL:
	mg = m.G1
	if mg == 0 {
		goto fM
	}
	fq = dr
fN:
	mh = m.G1
	if mh == 0 {
		goto fO
	}
	ax = fq
fP:
	mj = m.G1
	if mj == 0 {
		goto fQ
	}
fR:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(aw == 1) != 0 {
		goto fS
	}
	eg = aj
fT:
	mm = m.G1
	if mm == 0 {
		goto fU
	}
	eh = eg
fV:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(aw == 2) != 0 {
		goto fW
	}
	ei = eh
fX:
	mp = m.G1
	if mp == 0 {
		goto fY
	}
	ej = ei
fZ:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(aw == 3) != 0 {
		goto f0
	}
f1:
	ms = m.G1
	if ms == 0 {
		goto f2
	}
	gJ = ej
f3:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(aw == 4) != 0 {
		goto f4
	}
	ft = v
f5:
	mw = m.G1
	if mw == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	mG = m.G1
	if mG == 1 {
		a5 = ae
		a6 = av
		a7 = a2
		a8 = at
		a9 = a1
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		bt = br
		be = 2
		goto f
	}
	cQ = aE
	goto fl
fC:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 16
	lZ = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	l3 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	tz = *(*float64)(unsafe.Add(a, uint32(dp)+8))
	v = l2
	fm = l3
	aj = tz
	goto fD
g:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = a4
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = v
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a3
	*(*float64)(unsafe.Add(a, uint32(ds)+8)) = bs
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 16
	aE = float64(0)
	goto d
fE:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	aw = ma
	goto fF
fG:
	dq = fm
	goto fH
fI:
	if dq == 0 {
		goto f7
	}
f8:
	fn = 0
	fo = base.B2i32(v&1 == fn)
	if fo == fn {
		goto f9
	}
	dr = fo
	goto fJ
f7:
	md = base.B2i32(v&3 == 0)
	if v&3 == 0 {
		fq = md
		goto fN
	}
	goto f8
f9:
	aE = base.F64_convert_i32_s(v >> 1)
	goto d
fK:
	m.StepsLeft = b - 1
	Fn3930(m, v, 16798671)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		a3 = dr
		bs = aj
		a4 = 0
		goto g
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	mi = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = mi&31 - 4
	goto fP
fQ:
	switch ax {
	case 0:
		goto ga
	case 1:
		ej = aj
		goto fZ
	default:
		gJ = aj
		goto f3
	case 6:
	case 11:
		eh = aj
		goto fV
	}
	goto fR
ga:
	tA = *(*float64)(unsafe.Add(a, uint32(v+12)))
	aE = tA
	goto d
fS:
	m.StepsLeft = b - 1
	tB = Fn3195(m, v)
	a = m.M
	b = m.StepsLeft
	fr = 1
	ml = m.G1
	if ml == fr {
		a3 = ax
		bs = aj
		a4 = fr
		goto g
	}
	eg = tB
	goto fT
fU:
	aE = eg
	goto d
fW:
	m.StepsLeft = b - 1
	tC = Fn6006(m, v)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		a3 = ax
		bs = eh
		a4 = 2
		goto g
	}
	ei = tC
	goto fX
fY:
	aE = ei
	goto d
f0:
	m.StepsLeft = b - 1
	Fn3930(m, v, 16798671)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		a3 = ax
		bs = ej
		a4 = 3
		goto g
	}
	goto f1
f2:
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	fs = 4
	m.StepsLeft = b - 1
	mu = Fn5985(m, v, fs, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		a3 = ax
		bs = gJ
		a4 = fs
		goto g
	}
	ft = mu
	goto f5
f6:
	tD = *(*float64)(unsafe.Add(a, uint32(ft+12)))
	aE = tD
	goto d
fm:
	bW = x + 28
	bX = x + 20
	bY = x + 16
	bZ = x + 12
	b0 = x + 8
	b1 = x + 4
	goto fn
fo:
	m.StepsLeft = b - 1
	mJ = Fn346(m, ae, av, a2, cQ, bW, bX, bY, bZ, b0, b1)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		a5 = ae
		a6 = av
		a7 = a2
		a8 = bW
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		bt = cQ
		be = 3
		goto f
	}
	dt = mJ
	goto fp
fq:
	if dt == 0 {
		fv = 2
		goto fw
	}
	mM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(x)+28))
	du = mN
	b2 = mM
	dv = x + 24
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn357(m, du, b2, dv)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		a5 = du
		a6 = b2
		a7 = dv
		a8 = bW
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		bt = cQ
		be = 4
		goto f
	}
	goto ft
fu:
	fu = b2
	goto fv
fx:
	m.G0 = x + 32
	fw = fv
	goto p
b4:
	m4 = base.B2i32(bf != 2)
	if bf != 2 {
		T = bf
		goto b
	}
	fx = m4
	goto b5
b6:
	fy = 0
	m6 = m.G1
	if m6 == 2 {
		goto gb
	}
	b3 = 18699608
	b4 = 16781381
	fz = fy
gc:
	ne = m.G1
	if ne == 2 {
		goto gd
	}
	fA = fy
ge:
	nl = m.G1
	if nl == 0 {
		goto gf
	}
	b5 = fz
gg:
	nn = m.G1
	if nn == 0 {
		goto gh
	}
	b6 = b5
gi:
	np = m.G1
	fB = 0
	if base.B2i32(np == fB)|base.B2i32(fA == fB) != 0 {
		goto gj
	}
	dx = b6
gk:
	ns = m.G1
	if ns == 0 {
		goto gl
	}
gm:
	fC = dx
gn:
	nt = m.G1
	if nt == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nD = m.G1
	if nD == 1 {
		e = c
		f = bg
		g = ay
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 27
		goto a
	}
	dz = fD
	goto b7
gb:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 12
	na = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(dw)))
	nc = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	b3 = nb
	b4 = nc
	fz = nd
	goto gc
gq:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = 0
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = b3
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = b6
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 12
	fD = 0
	goto q
gd:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	fA = nk
	goto ge
gf:
	nm = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = nm
	goto gg
gh:
	if b5 != 0 {
		fC = b5
		goto gn
	}
	m.StepsLeft = b - 1
	no = Fn9743(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = no
	goto gi
gj:
	m.StepsLeft = b - 1
	nq = Fn7829(m, b4, b6)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		goto gq
	}
	dx = nq
	goto gk
gl:
	*(*int32)(unsafe.Add(a, uint32(b3))) = dx
	goto gm
gp:
	fD = fC
	goto q
b8:
	m.StepsLeft = b - 1
	nF = Fn7835(m, dz)
	a = m.M
	b = m.StepsLeft
	b7 = nF
	goto b9
ca:
	m.StepsLeft = b - 1
	nH = Fn4652(m, c, b7)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		e = c
		f = b7
		g = ay
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 28
		goto a
	}
	bh = nH
	goto cb
cc:
	az = ay
	goto cd
ce:
	fE = nJ
	goto cf
cg:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 29) != 0 {
		goto gr
	}
	dD = bh
gs:
	ok = m.G1
	if ok == 0 {
		goto gt
	}
	cc = dD
gu:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(d == 30) != 0 {
		goto gv
	}
	aa = cc
gw:
	op = m.G1
	if op == 0 {
		goto gx
	}
	dE = az
gy:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(d == 31) != 0 {
		goto gz
	}
	dI = dE
gA:
	if dI != 0 {
		goto gB
	}
	fW = aa
gC:
	oY = m.G1
	if oY != 0 {
		goto gD
	}
	fX = fW
gE:
	R = fX
	dJ = dI
	goto ch
gr:
	fF = 0
	nM = m.G1
	if nM == 2 {
		goto gF
	}
	b8 = 18699612
	b9 = 16781380
	fG = fF
gG:
	nU = m.G1
	if nU == 2 {
		goto gH
	}
	fH = fF
gI:
	n1 = m.G1
	if n1 == 0 {
		goto gJ
	}
	ca = fG
gK:
	n3 = m.G1
	if n3 == 0 {
		goto gL
	}
	cb = ca
gM:
	n5 = m.G1
	fI = 0
	if base.B2i32(n5 == fI)|base.B2i32(fH == fI) != 0 {
		goto gN
	}
	dB = cb
gO:
	n8 = m.G1
	if n8 == 0 {
		goto gP
	}
gQ:
	fJ = dB
gR:
	n9 = m.G1
	if n9 == 0 {
		goto gS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	oj = m.G1
	if oj == 1 {
		e = c
		f = bh
		g = az
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 29
		goto a
	}
	dD = fK
	goto gs
gF:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 12
	nQ = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(dA)))
	nS = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	b8 = nR
	b9 = nS
	fG = nT
	goto gG
gT:
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = 0
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 4
	of = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = b8
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = cb
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 12
	fK = 0
	goto r
gH:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	fH = n0
	goto gI
gJ:
	n2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = n2
	goto gK
gL:
	if ca != 0 {
		fJ = ca
		goto gR
	}
	m.StepsLeft = b - 1
	n4 = Fn9743(m, b9)
	a = m.M
	b = m.StepsLeft
	cb = n4
	goto gM
gN:
	m.StepsLeft = b - 1
	n6 = Fn7829(m, b9, cb)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		goto gT
	}
	dB = n6
	goto gO
gP:
	*(*int32)(unsafe.Add(a, uint32(b8))) = dB
	goto gQ
gS:
	fK = fJ
	goto r
gt:
	m.StepsLeft = b - 1
	ol = Fn7835(m, dD)
	a = m.M
	b = m.StepsLeft
	cc = ol
	goto gu
gv:
	m.StepsLeft = b - 1
	on = Fn4652(m, c, cc)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		e = c
		f = cc
		g = az
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 30
		goto a
	}
	aa = on
	goto gw
gx:
	fL = base.B2i32(aa == 2)
	if aa == 2 {
		bm = aa
		aA = fL
		X = E
		F = w
		goto l
	}
	dE = fL
	goto gy
gz:
	dF = 0
	or = m.G1
	if or == 2 {
		goto gU
	}
	bi = aa
	bj = 15
	fM = dF
gV:
	oz = m.G1
	if oz == 2 {
		goto gW
	}
	fN = dF
gX:
	oG = m.G1
	if oG == 0 {
		goto gY
	}
	bk = fM
	fP = dF
gZ:
	oI = m.G1
	if oI == 0 {
		goto g0
	}
	cd = bj
g1:
	oK = m.G1
	fR = 0
	if base.B2i32(oK == fR)|base.B2i32(fN == fR) != 0 {
		goto g2
	}
	fT = cd
g3:
	fU = fT
g4:
	oN = m.G1
	if oN == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	oX = m.G1
	if oX == 1 {
		e = c
		f = aa
		g = dE
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 31
		goto a
	}
	dI = fV
	goto gA
gU:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 12
	ov = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(dG)))
	ox = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	bi = ow
	bj = ox
	fM = oy
	goto gV
g6:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = 0
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = bk
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 12
	fV = 0
	goto s
gW:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	fN = oF
	goto gX
gY:
	oH = m.G0
	fO = oH - 16
	m.G0 = fO
	bk = fO
	fP = base.B2i32(bi&bj&1 == 0)
	goto gZ
g0:
	if uint32(bi^bj) < 2 {
		goto g7
	}
	fQ = 0
g8:
	if fP == 0 {
		fU = fQ
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	oJ = *(*int32)(unsafe.Add(a, _consts[13]))
	cd = oJ
	goto g1
g7:
	fQ = 6
	goto g8
g2:
	fS = 1
	m.StepsLeft = b - 1
	oL = Fn8516(m, bi, cd, fS, bk)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == fS {
		goto g6
	}
	fT = oL
	goto g3
g5:
	m.G0 = bk + 16
	fV = fU
	goto s
gB:
	fW = 1
	goto gC
gD:
	fX = aa
	goto gE
ci:
	fY = 0
	o0 = m.G1
	if o0 == 2 {
		goto g9
	}
	ce = 18699616
	cf = 16947060
	fZ = fY
ha:
	o8 = m.G1
	if o8 == 2 {
		goto hb
	}
	f0 = fY
hc:
	pf = m.G1
	if pf == 0 {
		goto hd
	}
	cg = fZ
he:
	ph = m.G1
	if ph == 0 {
		goto hf
	}
	ch = cg
hg:
	pj = m.G1
	f1 = 0
	if base.B2i32(pj == f1)|base.B2i32(f0 == f1) != 0 {
		goto hh
	}
	dL = ch
hi:
	pm = m.G1
	if pm == 0 {
		goto hj
	}
hk:
	f2 = dL
hl:
	pn = m.G1
	if pn == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	px = m.G1
	if px == 1 {
		e = c
		f = R
		g = dJ
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 32
		goto a
	}
	dN = f3
	goto cj
g9:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 12
	o4 = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	o6 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	ce = o5
	cf = o6
	fZ = o7
	goto ha
hn:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = 0
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ce
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = ch
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 12
	f3 = 0
	goto t
hb:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	f0 = pe
	goto hc
hd:
	pg = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = pg
	goto he
hf:
	if cg != 0 {
		f2 = cg
		goto hl
	}
	m.StepsLeft = b - 1
	pi = Fn9743(m, cf)
	a = m.M
	b = m.StepsLeft
	ch = pi
	goto hg
hh:
	m.StepsLeft = b - 1
	pk = Fn7829(m, cf, ch)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto hn
	}
	dL = pk
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(ce))) = dL
	goto hk
hm:
	f3 = f2
	goto t
ck:
	m.StepsLeft = b - 1
	pz = Fn7835(m, dN)
	a = m.M
	b = m.StepsLeft
	ci = pz
	goto cl
cm:
	m.StepsLeft = b - 1
	pB = Fn4652(m, c, ci)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		e = c
		f = R
		g = ci
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 33
		goto a
	}
	S = pB
	goto cn
co:
	f4 = base.B2i32(S == 2)
	if S == 2 {
		bm = R
		aA = S
		X = f4
		F = w
		goto l
	}
	dO = f4
	goto cp
cq:
	f5 = 0
	pF = m.G1
	if pF == 2 {
		goto ho
	}
	cj = 18699620
	ck = 16831398
	f6 = f5
hp:
	pN = m.G1
	if pN == 2 {
		goto hq
	}
	f7 = f5
hr:
	pU = m.G1
	if pU == 0 {
		goto hs
	}
	cl = f6
ht:
	pW = m.G1
	if pW == 0 {
		goto hu
	}
	cm = cl
hv:
	pY = m.G1
	f8 = 0
	if base.B2i32(pY == f8)|base.B2i32(f7 == f8) != 0 {
		goto hw
	}
	dQ = cm
hx:
	p1 = m.G1
	if p1 == 0 {
		goto hy
	}
hz:
	f9 = dQ
hA:
	p2 = m.G1
	if p2 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qc = m.G1
	if qc == 1 {
		e = c
		f = R
		g = S
		h = dO
		i = w
		j = o
		k = p
		n = q
		l = 34
		goto a
	}
	dS = ga
	goto cr
ho:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 12
	pJ = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(dP)))
	pL = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	cj = pK
	ck = pL
	f6 = pM
	goto hp
hC:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = 0
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = cj
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = cm
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	ga = 0
	goto u
hq:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	f7 = pT
	goto hr
hs:
	pV = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = pV
	goto ht
hu:
	if cl != 0 {
		f9 = cl
		goto hA
	}
	m.StepsLeft = b - 1
	pX = Fn9743(m, ck)
	a = m.M
	b = m.StepsLeft
	cm = pX
	goto hv
hw:
	m.StepsLeft = b - 1
	pZ = Fn7829(m, ck, cm)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		goto hC
	}
	dQ = pZ
	goto hx
hy:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dQ
	goto hz
hB:
	ga = f9
	goto u
cs:
	m.StepsLeft = b - 1
	qe = Fn7835(m, dS)
	a = m.M
	b = m.StepsLeft
	cn = qe
	goto ct
cu:
	m.StepsLeft = b - 1
	qg = Fn4652(m, c, cn)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		e = c
		f = R
		g = S
		h = cn
		i = w
		j = o
		k = p
		n = q
		l = 35
		goto a
	}
	ag = qg
	goto cv
cw:
	gb = base.B2i32(ag == 2)
	if ag == 2 {
		bm = R
		aA = S
		X = ag
		F = gb
		goto l
	}
	dT = gb
	goto cx
cy:
	gc = 1
	m.StepsLeft = b - 1
	qk = Fn390(m, ag, S, R, gc, ab)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == gc {
		e = c
		f = R
		g = S
		h = ag
		i = dT
		j = o
		k = p
		n = q
		l = 36
		goto a
	}
	bl = qk
	goto cz
cA:
	qn = base.B2i32(bl != 2)
	if bl != 2 {
		T = bl
		goto b
	}
	gd = qn
	goto cB
cC:
	ge = 0
	qp = m.G1
	if qp == 2 {
		goto hD
	}
	co = 18699624
	cp = 16781381
	gf = ge
hE:
	qx = m.G1
	if qx == 2 {
		goto hF
	}
	gg = ge
hG:
	qE = m.G1
	if qE == 0 {
		goto hH
	}
	cq = gf
hI:
	qG = m.G1
	if qG == 0 {
		goto hJ
	}
	cr = cq
hK:
	qI = m.G1
	gh = 0
	if base.B2i32(qI == gh)|base.B2i32(gg == gh) != 0 {
		goto hL
	}
	dV = cr
hM:
	qL = m.G1
	if qL == 0 {
		goto hN
	}
hO:
	gi = dV
hP:
	qM = m.G1
	if qM == 0 {
		goto hQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	qW = m.G1
	if qW == 1 {
		e = c
		f = bm
		g = aA
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 37
		goto a
	}
	dX = gj
	goto cD
hD:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 12
	qt = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = *(*int32)(unsafe.Add(a, uint32(dU)))
	qv = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	co = qu
	cp = qv
	gf = qw
	goto hE
hR:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = 0
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = co
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = cr
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 12
	gj = 0
	goto v
hF:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	gg = qD
	goto hG
hH:
	qF = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = qF
	goto hI
hJ:
	if cq != 0 {
		gi = cq
		goto hP
	}
	m.StepsLeft = b - 1
	qH = Fn9743(m, cp)
	a = m.M
	b = m.StepsLeft
	cr = qH
	goto hK
hL:
	m.StepsLeft = b - 1
	qJ = Fn7829(m, cp, cr)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		goto hR
	}
	dV = qJ
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(co))) = dV
	goto hO
hQ:
	gj = gi
	goto v
cE:
	m.StepsLeft = b - 1
	qY = Fn7835(m, dX)
	a = m.M
	b = m.StepsLeft
	cs = qY
	goto cF
cG:
	m.StepsLeft = b - 1
	q0 = Fn4652(m, c, cs)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		e = c
		f = cs
		g = aA
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 38
		goto a
	}
	bn = q0
	goto cH
cI:
	ct = cs
	goto cJ
cK:
	if ct != 0 {
		gs = ct
		cA = bn
		cB = X
		goto cU
	}
	bo = 2
	goto cL
cM:
	gk = 0
	q5 = m.G1
	if q5 == 2 {
		goto hS
	}
	cu = 18699628
	cv = 16781380
	gl = gk
hT:
	rd = m.G1
	if rd == 2 {
		goto hU
	}
	gm = gk
hV:
	rk = m.G1
	if rk == 0 {
		goto hW
	}
	cw = gl
hX:
	rm = m.G1
	if rm == 0 {
		goto hY
	}
	cx = cw
hZ:
	ro = m.G1
	gn = 0
	if base.B2i32(ro == gn)|base.B2i32(gm == gn) != 0 {
		goto h0
	}
	dZ = cx
h1:
	rr = m.G1
	if rr == 0 {
		goto h2
	}
h3:
	gp = dZ
h4:
	rs = m.G1
	if rs == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	rC = m.G1
	if rC == 1 {
		e = c
		f = bo
		g = bn
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 39
		goto a
	}
	d1 = gq
	goto cN
hS:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 12
	q9 = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(dY)))
	rb = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	cu = ra
	cv = rb
	gl = rc
	goto hT
h6:
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = 0
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 4
	ry = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = cu
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = cx
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 12
	gq = 0
	goto w
hU:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	gm = rj
	goto hV
hW:
	rl = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = rl
	goto hX
hY:
	if cw != 0 {
		gp = cw
		goto h4
	}
	m.StepsLeft = b - 1
	rn = Fn9743(m, cv)
	a = m.M
	b = m.StepsLeft
	cx = rn
	goto hZ
h0:
	m.StepsLeft = b - 1
	rp = Fn7829(m, cv, cx)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		goto h6
	}
	dZ = rp
	goto h1
h2:
	*(*int32)(unsafe.Add(a, uint32(cu))) = dZ
	goto h3
h5:
	gq = gp
	goto w
cO:
	m.StepsLeft = b - 1
	rE = Fn7835(m, d1)
	a = m.M
	b = m.StepsLeft
	cy = rE
	goto cP
cQ:
	m.StepsLeft = b - 1
	rG = Fn4652(m, c, cy)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		e = c
		f = bo
		g = cy
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 40
		goto a
	}
	cz = rG
	goto cR
cS:
	rJ = base.B2i32(cz == 2)
	if cz == 2 {
		T = bo
		goto b
	}
	gr = rJ
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 3
	cC = s + 16
	goto cW
cX:
	gt = 1
	m.StepsLeft = b - 1
	rM = Fn8516(m, cA, 45, gt, cC)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == gt {
		e = c
		f = cC
		g = cA
		h = cB
		i = F
		j = o
		k = p
		n = q
		l = 41
		goto a
	}
	cD = rM
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(s))) = 15
	cE = 2
	goto c0
c1:
	gu = 1
	m.StepsLeft = b - 1
	rQ = Fn8516(m, cD, 37, gu, s)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == gu {
		e = c
		f = cE
		g = cD
		h = cB
		i = F
		j = o
		k = p
		n = q
		l = 42
		goto a
	}
	Y = rQ
	goto c2
c3:
	rT = base.B2i32(Y == 2)
	if Y == 2 {
		T = cE
		goto b
	}
	bp = 2
	d2 = rT
	goto c4
c5:
	gv = 0
	rV = m.G1
	if rV == 2 {
		goto h7
	}
	cF = 18699632
	cG = 16946268
	gw = gv
h8:
	r3 = m.G1
	if r3 == 2 {
		goto h9
	}
	gx = gv
ia:
	sa = m.G1
	if sa == 0 {
		goto ib
	}
	cH = gw
ic:
	sc = m.G1
	if sc == 0 {
		goto id
	}
	cI = cH
ie:
	se = m.G1
	gy = 0
	if base.B2i32(se == gy)|base.B2i32(gx == gy) != 0 {
		goto ig
	}
	d4 = cI
ih:
	sh = m.G1
	if sh == 0 {
		goto ii
	}
ij:
	gz = d4
ik:
	si = m.G1
	if si == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ss = m.G1
	if ss == 1 {
		e = c
		f = bp
		g = Y
		h = d2
		i = F
		j = o
		k = p
		n = q
		l = 43
		goto a
	}
	d6 = gA
	goto c6
h7:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 12
	rZ = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	r1 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	cF = r0
	cG = r1
	gw = r2
	goto h8
im:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = 0
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = cF
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = cI
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 12
	gA = 0
	goto x
h9:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	gx = r9
	goto ia
ib:
	sb = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = sb
	goto ic
id:
	if cH != 0 {
		gz = cH
		goto ik
	}
	m.StepsLeft = b - 1
	sd = Fn9743(m, cG)
	a = m.M
	b = m.StepsLeft
	cI = sd
	goto ie
ig:
	m.StepsLeft = b - 1
	sf = Fn7829(m, cG, cI)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		goto im
	}
	d4 = sf
	goto ih
ii:
	*(*int32)(unsafe.Add(a, uint32(cF))) = d4
	goto ij
il:
	gA = gz
	goto x
c7:
	m.StepsLeft = b - 1
	su = Fn7835(m, d6)
	a = m.M
	b = m.StepsLeft
	cJ = su
	goto c8
c9:
	m.StepsLeft = b - 1
	sw = Fn4652(m, c, cJ)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		e = c
		f = bp
		g = Y
		h = cJ
		i = F
		j = o
		k = p
		n = q
		l = 44
		goto a
	}
	ah = sw
	goto da
db:
	sz = base.B2i32(ah == 2)
	if ah == 2 {
		T = bp
		goto b
	}
	aB = 2
	d7 = sz
	goto dc
dd:
	gB = 0
	sB = m.G1
	if sB == 2 {
		goto in
	}
	cK = 18699636
	cL = 16831398
	gC = gB
io:
	sJ = m.G1
	if sJ == 2 {
		goto ip
	}
	gD = gB
iq:
	sQ = m.G1
	if sQ == 0 {
		goto ir
	}
	cM = gC
is:
	sS = m.G1
	if sS == 0 {
		goto it
	}
	cN = cM
iu:
	sU = m.G1
	gE = 0
	if base.B2i32(sU == gE)|base.B2i32(gD == gE) != 0 {
		goto iv
	}
	d9 = cN
iw:
	sX = m.G1
	if sX == 0 {
		goto ix
	}
iy:
	gF = d9
iz:
	sY = m.G1
	if sY == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	s8 = m.G1
	if s8 == 1 {
		e = c
		f = aB
		g = Y
		h = ah
		i = d7
		j = o
		k = p
		n = q
		l = 45
		goto a
	}
	eb = gG
	goto de
in:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 12
	sF = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(sF)))
	sG = *(*int32)(unsafe.Add(a, uint32(d8)))
	sH = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	cK = sG
	cL = sH
	gC = sI
	goto io
iB:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = 0
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = cK
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = cN
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 12
	gG = 0
	goto y
ip:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	gD = sP
	goto iq
ir:
	sR = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = sR
	goto is
it:
	if cM != 0 {
		gF = cM
		goto iz
	}
	m.StepsLeft = b - 1
	sT = Fn9743(m, cL)
	a = m.M
	b = m.StepsLeft
	cN = sT
	goto iu
iv:
	m.StepsLeft = b - 1
	sV = Fn7829(m, cL, cN)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		goto iB
	}
	d9 = sV
	goto iw
ix:
	*(*int32)(unsafe.Add(a, uint32(cK))) = d9
	goto iy
iA:
	gG = gF
	goto y
df:
	m.StepsLeft = b - 1
	ta = Fn7835(m, eb)
	a = m.M
	b = m.StepsLeft
	cO = ta
	goto dg
dh:
	m.StepsLeft = b - 1
	tc = Fn4652(m, c, cO)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		e = c
		f = aB
		g = Y
		h = ah
		i = cO
		j = o
		k = p
		n = q
		l = 46
		goto a
	}
	cP = tc
	goto di
dj:
	m.StepsLeft = b - 1
	tg = Fn390(m, cP, ah, Y, 3, ab)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == 1 {
		e = cP
		f = aB
		g = Y
		h = ah
		i = cO
		j = o
		k = p
		n = q
		l = 47
		goto a
	}
	gH = tg
	goto dk
dl:
	m.G0 = s + 48
	m.StepsLeft = b
	return T
}
func Fn1408(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, f9, ga, gb, gc, gd, C, ge, gf, gg, gh, gi, gj, gk, e, z int32
	var aa, cZ, ab, ac, c0, gl, gm, gn, gp, gq, gr, gs, f, gt, gu, c1 int32
	var R, ad, gv, gw, c2, c3, b3, ae, D, gx, af, c4, b4, b5, b6, gy int32
	var c5, gz, gA, c6, S, gB, c7, b7, c8, b, a1, gC, c9, q, a2, gD int32
	var a3, gE, da, gF, ag, a4, gG, db, gH, b8, gI, gJ, b9, gK, gL, dc int32
	var gM, dd, de, df, gN, gO, dg, a5, ah, J, gP, ai, gQ, dh, gR, di int32
	var gS, gT, ca, gU, gV, dj, dk, dl, gW, gX, dm, cb, gY, dn, gZ, aj int32
	var do, g0, dp, g1, g2, g3, dq, a6, g4, dr, g5, cc, ds, cd, K, g6 int32
	var a7, g7, dt, g8, ak, a8, g9, du, ha, ce, hb, hc, hd, dv, al, he int32
	var dw, cf, hf, a9, hg, hh, dx, am, ba, hi, dy, hj, dz, hk, hl, hm int32
	var dA, bb, hn, dB, ho, cg, dC, bc, hp, bd, hq, dD, hr, an, be, hs int32
	var dE, ht, dF, hu, hv, ch, hw, hx, dG, hy, hz, dH, dI, dJ, hA, dK int32
	var hB, ao, bf, hC, dL, hD, dM, hE, hF, ci, hG, hH, dN, hI, dO, x int32
	var ap, T, y, hJ, hK, bg, hL, dP, hM, hN, hO, hP, hQ, cj, hR, hS int32
	var hT, bh, U, dQ, hU, hV, hW, hX, hY, hZ, h0, dR, h1, h2, dS, V int32
	var h3, dT, h4, h5, E, h6, dU, dV, h7, h8, ck, dW, bi, cl, aq, cm int32
	var dX, dY, h9, cn, ia, dZ, co, ib, ic, id, ie, ig, ih, cp, ii, ij int32
	var ik, d0, il, F, im, in, bj, io, bk, ip, d1, d2, cq, iq, ir, is int32
	var bl, it, d3, ar, iu, iv, iw, ix, iy, iz, d4, iA, as, iB, iC, iD int32
	var iE, iF, iG, iH, cr, iI, d5, iJ, iK, iL, iM, cs, iN, d6, iO, iP int32
	var d7, d8, iQ, iR, iS, iT, iU, iV, d9, iW, iX, iY, iZ, i0, bm, i1 int32
	var i2, i3, W, G, H, bn, i4, at, i5, ea, i6, ct, i7, i8, i9, eb int32
	var au, ja, av, ec, jb, ed, jc, aw, ee, jd, ef, je, jf, jg, eg, bo int32
	var jh, eh, ji, cu, ei, cv, X, cw, jj, bp, jk, ej, jl, bq, ax, br int32
	var jm, ek, jn, el, jo, jp, cx, jq, jr, em, en, eo, js, jt, ep, eq int32
	var cy, cz, ju, bs, jv, er, jw, ay, az, bt, jx, es, jy, et, jz, jA int32
	var cA, jB, jC, eu, jD, ev, ew, ex, bu, jE, jF, ey, bv, aA, jG, ez int32
	var jH, eA, jI, jJ, jK, eB, bw, jL, jM, jN, jO, eC, L, eD, A, B int32
	var jP, jQ, bx, jR, eE, eF, cB, jS, jT, jU, by, jV, eG, N, jW, jX int32
	var jY, jZ, j0, j1, eH, j2, aB, j3, j4, j5, j6, j7, j8, j9, cC, ka int32
	var eI, kb, kc, kd, ke, cD, kf, eJ, kg, kh, eK, eL, ki, kj, kk, kl int32
	var km, kn, eM, ko, kp, kq, kr, ks, bz, kt, bA, ku, bB, kv, kw, eN int32
	var bC, aC, kx, eO, ky, eP, kz, kA, kB, eQ, bD, kC, kD, kE, kF, eR int32
	var eS, eT, kG, eU, kH, aD, aE, bE, kI, eV, kJ, eW, kK, kL, cE, kM int32
	var kN, eX, kO, eY, eZ, e0, bF, kP, kQ, e1, cF, bG, O, kR, bH, aF int32
	var kS, e2, kT, e3, kU, kV, cG, kW, kX, e4, e5, e6, kY, kZ, e7, bI int32
	var e8, k0, aG, aH, k1, e9, k2, fa, k3, k4, k5, fb, bJ, k6, fc, k7 int32
	var cH, fd, cI, cJ, Y, k8, bK, k9, fe, la, bL, aI, aJ, lb, ff, lc int32
	var cK, ld, le, lf, fg, aK, lg, fh, cL, cM, lh, bM, li, lj, fi, aL int32
	var bN, P, lk, aM, aN, ll, fj, lm, fk, ln, lo, lp, fl, bO, lq, fm int32
	var lr, cN, fn, fo, bP, ls, bQ, aO, lt, fp, lu, fq, lv, lw, cO, lx int32
	var ly, fr, fs, ft, lz, lA, fu, fv, cP, bR, aP, lB, bS, lC, lD, lE int32
	var aQ, aR, lF, fw, lG, fx, lH, lI, cQ, lJ, lK, fy, lL, fz, fA, bT int32
	var lM, lN, lO, fB, bU, fC, fD, lP, fE, lQ, lR, lS, fF, bV, lT, lU int32
	var lV, lW, fG, fH, s, t, u, v, lX, aS, aT, aU, aV, aW, lY, lZ int32
	var l2, cR, cS, cT, cU, cV, l3, l4, bW, l5, l6, l7, bX, aX, bY, bZ int32
	var b0, b1, l8, l9, ma, g, h, i, j, k, l, n, mb, mc, md, me int32
	var mf, mg, I, mh, mi, mj int32
	var mk, p, ml, cW, mm, aY, fI, fJ, fK, r, fL, fM, fN, fO, fP, fQ int64
	var fR, aZ, mn, cX, mo, Z, fS, fT, fU, d, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, f8, w, a0, cY, b2, o int64
	Q = 0
	f9 = m.G1
	if f9 == 2 {
		goto n
	}
	e = l0
	z = l1
	aa = Q
	cZ = Q
	ab = Q
	ac = Q
	c0 = Q
	p = 0
o:
	gl = m.G1
	if gl == 2 {
		goto p
	}
	f = Q
q:
	gt = m.G1
	if gt == 0 {
		goto r
	}
	R = cZ
	ad = c0
s:
	gv = m.G1
	if gv == 0 {
		goto t
	}
	b3 = aa
	ae = R
	D = ab
u:
	gx = m.G1
	if gx == 0 {
		goto v
	}
	b5 = b3
	b6 = ac
w:
	gy = m.G1
	c5 = 0
	if base.B2i32(gy == c5)|base.B2i32(f == c5) != 0 {
		goto x
	}
y:
	gA = m.G1
	if gA == 0 {
		goto z
	}
	c6 = b5
	S = b6
A:
	gB = m.G1
	if gB == 0 {
		goto B
	}
	b = c6
	a1 = ae
C:
	gC = m.G1
	if gC == 0 {
		goto D
	}
	q = z
	a2 = a1
E:
	gD = m.G1
	if gD == 0 {
		goto F
	}
	a3 = a2
G:
	gE = m.G1
	if gE == 0 {
		goto H
	}
	ag = a3
	a4 = S
I:
	gG = m.G1
	if ag != 0 {
		goto J
	}
	db = 1
K:
	if db != 0 {
		goto L
	}
M:
	gJ = m.G1
	if gJ == 0 {
		goto N
	}
	de = ag
	df = a4
O:
	gN = m.G1
	if gN == 0 {
		goto P
	}
	a5 = de
	ah = D
	J = df
Q:
	gP = m.G1
	if gP == 0 {
		goto R
	}
	ai = a5
S:
	gQ = m.G1
	if ai != 0 {
		goto T
	}
	dh = 1
U:
	if dh != 0 {
		goto V
	}
W:
	gT = m.G1
	if gT == 0 {
		goto X
	}
	cb = ai
Y:
	gY = m.G1
	dn = 1
	gZ = m.G1
	if gZ != 0 {
		goto Z
	}
	aj = base.B2i32(uint32(dn) < uint32(cb))
aa:
	if aj != 0 {
		goto ab
	}
	do = dn
ac:
	if do != 0 {
		goto ad
	}
	a6 = ah
ae:
	g4 = m.G1
	if g4 == 0 {
		goto af
	}
	ds = aj
	cd = a6
	K = J
ag:
	g6 = m.G1
	if g6 != 0 {
		goto ah
	}
	a7 = base.B2i32(127 < q)
ai:
	g7 = m.G1
	if g7 == 0 {
		goto aj
	}
	ak = a7
	a8 = cd
ak:
	g9 = m.G1
	if ak != 0 {
		goto al
	}
	du = 1
am:
	if du != 0 {
		goto an
	}
	al = a8
ao:
	he = m.G1
	if he == 0 {
		goto ap
	}
	dw = ak
	cf = al
aq:
	hf = m.G1
	if hf != 0 {
		goto ar
	}
	a9 = base.B2i32(255 < uint32(q))
as:
	hg = m.G1
	if hg == 0 {
		goto at
	}
	am = a9
	ba = cf
au:
	hi = m.G1
	if am != 0 {
		goto av
	}
	dy = 1
aw:
	if dy != 0 {
		goto ax
	}
	bb = ba
ay:
	hn = m.G1
	if hn == 0 {
		goto az
	}
	dC = am
	bc = bb
aA:
	hp = m.G1
	if hp != 0 {
		goto aB
	}
	bd = base.B2i32(65535 < uint32(q))
aC:
	hq = m.G1
	if hq == 0 {
		goto aD
	}
	an = bd
	be = K
aE:
	hs = m.G1
	if an != 0 {
		goto aF
	}
	dE = 1
aG:
	if dE != 0 {
		goto aH
	}
aI:
	hv = m.G1
	if hv == 0 {
		goto aJ
	}
	dI = an
	dJ = be
aK:
	hA = m.G1
	if hA == 0 {
		goto aL
	}
	ao = dI
	bf = dJ
aM:
	hC = m.G1
	if ao != 0 {
		goto aN
	}
	dL = 1
aO:
	if dL != 0 {
		goto aP
	}
aQ:
	hF = m.G1
	if hF == 0 {
		goto aR
	}
	x = q
	ap = ao
	T = bc
	y = bf
aS:
	hJ = m.G1
	if hJ == 0 {
		goto aT
	}
	bg = ap
aU:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
	F = T
aW:
	im = m.G1
	if im == 0 {
		goto aX
	}
	bj = bg
aY:
	io = m.G1
	if io == 0 {
		goto aZ
	}
	bk = bj
a0:
	ip = m.G1
	if ip == 0 {
		goto a1
	}
	cq = bk
a2:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(f == 9) != 0 {
		goto a3
	}
	bl = cq
a4:
	it = m.G1
	if bl != 0 {
		goto a5
	}
	d3 = 1
a6:
	if d3 == 0 {
		s = x
		t = bl
		u = F
		v = y
		w = p
		goto b
	}
	ar = bl
e:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 10) != 0 {
		goto a7
	}
	r = p
a8:
	i0 = m.G1
	if i0 != 0 {
		goto a9
	}
	bm = base.B2i32(255 < uint64(r))
ba:
	i1 = m.G1
	if i1 == 0 {
		goto bb
	}
	W = bm
	G = ar
	H = F
	bn = y
bc:
	i4 = m.G1
	if i4 == 0 {
		goto bd
	}
	at = bn
be:
	i5 = m.G1
	if at != 0 {
		goto bf
	}
	ea = 1
bg:
	if ea != 0 {
		goto bh
	}
	au = W
bi:
	ja = m.G1
	if ja == 0 {
		goto bj
	}
	av = au
	ec = at
bk:
	jb = m.G1
	ed = 1
	jc = m.G1
	if jc != 0 {
		goto bl
	}
	aw = base.B2i32(uint32(ed) < uint32(H-av))
bm:
	if aw != 0 {
		goto bn
	}
	ee = ed
bo:
	if ee != 0 {
		goto bp
	}
	bo = av
bq:
	jh = m.G1
	if jh == 0 {
		goto br
	}
	ei = bo
	cv = G
	X = H
	cw = aw
bs:
	jj = m.G1
	if jj != 0 {
		goto bt
	}
	bp = base.B2i32(65535 < uint64(r))
bu:
	jk = m.G1
	if jk == 0 {
		goto bv
	}
	bq = bp
	ax = cv
	br = cw
bw:
	jm = m.G1
	if ax != 0 {
		goto bx
	}
	ek = 1
by:
	if ek != 0 {
		goto bz
	}
bA:
	jp = m.G1
	if jp == 0 {
		goto bB
	}
	eq = bq
	cy = ax
	cz = br
bC:
	ju = m.G1
	if ju != 0 {
		goto bD
	}
	bs = base.B2i32(4294967295 < uint64(r))
bE:
	jv = m.G1
	if jv == 0 {
		goto bF
	}
	ay = bs
	az = cy
	bt = cz
bG:
	jx = m.G1
	if az != 0 {
		goto bH
	}
	es = 1
bI:
	if es != 0 {
		goto bJ
	}
bK:
	jA = m.G1
	if jA == 0 {
		goto bL
	}
	ew = ay
	ex = az
	bu = bt
bM:
	jE = m.G1
	if jE == 0 {
		goto bN
	}
	bv = ew
	aA = ex
bO:
	jG = m.G1
	if aA != 0 {
		goto bP
	}
	ez = 1
bQ:
	if ez != 0 {
		goto bR
	}
	bw = bv
bS:
	jL = m.G1
	if jL == 0 {
		goto bT
	}
	L = bw
	eD = aA
	A = X
	B = bu
	aZ = r
bU:
	jP = m.G1
	if jP == 0 {
		goto bV
	}
	bx = eD
bW:
	jR = m.G1
	if jR == 0 {
		goto bX
	}
	cB = bx
bY:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(f == 16) != 0 {
		goto bZ
	}
	by = cB
b0:
	jV = m.G1
	if by != 0 {
		goto b1
	}
	eG = 1
b2:
	if eG == 0 {
		s = L
		t = by
		u = A
		v = B
		w = aZ
		goto b
	}
	N = by
f:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(f == 17) != 0 {
		goto b3
	}
	d = aZ
b4:
	ks = m.G1
	if ks != 0 {
		goto b5
	}
	bz = base.B2i32(-33 < d)
b6:
	kt = m.G1
	if kt == 0 {
		goto b7
	}
	bA = bz
b8:
	ku = m.G1
	if ku == 0 {
		goto b9
	}
	bB = bA
ca:
	kv = m.G1
	if kv == 0 {
		goto cb
	}
	bC = bB
	aC = N
cc:
	kx = m.G1
	if aC != 0 {
		goto cd
	}
	eO = 1
ce:
	if eO != 0 {
		goto cf
	}
	bD = bC
cg:
	kC = m.G1
	if kC == 0 {
		goto ch
	}
	eS = bD
	eT = aC
ci:
	kG = m.G1
	if kG == 0 {
		goto cj
	}
	aD = eS
	aE = eT
	bE = B
ck:
	kI = m.G1
	if aE != 0 {
		goto cl
	}
	eV = 1
cm:
	if eV != 0 {
		goto cn
	}
co:
	kL = m.G1
	if kL == 0 {
		goto cp
	}
	eZ = aD
	e0 = aE
	bF = bE
cq:
	kP = m.G1
	if kP == 0 {
		goto cr
	}
	cF = eZ
	bG = e0
	O = A
cs:
	kR = m.G1
	if kR == 0 {
		goto ct
	}
	bH = cF
	aF = bG
cu:
	kS = m.G1
	if aF != 0 {
		goto cv
	}
	e2 = 1
cw:
	if e2 != 0 {
		goto cx
	}
cy:
	kV = m.G1
	if kV == 0 {
		goto cz
	}
	bI = bH
	e8 = aF
cA:
	k0 = m.G1
	if k0 == 0 {
		goto cB
	}
	aG = e8
	aH = bF
cC:
	k1 = m.G1
	if aH != 0 {
		goto cD
	}
	e9 = 1
cE:
	if e9 != 0 {
		goto cF
	}
	bJ = bI
cG:
	k6 = m.G1
	if k6 == 0 {
		goto cH
	}
	fd = bJ
	cI = aG
	cJ = O
	Y = aH
cI:
	k8 = m.G1
	if k8 != 0 {
		goto cJ
	}
	bK = base.B2i32(127 < d)
cK:
	k9 = m.G1
	if k9 == 0 {
		goto cL
	}
	bL = bK
	aI = cI
	aJ = cJ
cM:
	lb = m.G1
	if aI != 0 {
		goto cN
	}
	ff = 1
cO:
	if ff != 0 {
		goto cP
	}
	aK = bL
cQ:
	lg = m.G1
	if lg == 0 {
		goto cR
	}
	fh = aK
	cL = aI
	cM = aJ
cS:
	lh = m.G1
	if lh != 0 {
		goto cT
	}
	bM = base.B2i32(65535 < uint64(d))
cU:
	li = m.G1
	if li == 0 {
		goto cV
	}
	aL = bM
	bN = cL
	P = cM
cW:
	lk = m.G1
	if lk == 0 {
		goto cX
	}
	aM = bN
	aN = Y
cY:
	ll = m.G1
	if aN != 0 {
		goto cZ
	}
	fj = 1
c0:
	if fj != 0 {
		goto c1
	}
	bO = aL
c2:
	lq = m.G1
	if lq == 0 {
		goto c3
	}
	fn = bO
	fo = aM
	bP = aN
c4:
	ls = m.G1
	if ls == 0 {
		goto c5
	}
	bQ = fn
	aO = fo
c6:
	lt = m.G1
	if aO != 0 {
		goto c7
	}
	fp = 1
c8:
	if fp != 0 {
		goto c9
	}
da:
	lw = m.G1
	if lw == 0 {
		goto db
	}
	fv = bQ
	cP = aO
	bR = P
	aP = bP
dc:
	lB = m.G1
	if lB != 0 {
		goto dd
	}
	bS = base.B2i32(4294967295 < uint64(d))
de:
	lC = m.G1
	if lC == 0 {
		goto df
	}
	aQ = bS
	aR = cP
dg:
	lF = m.G1
	if aR != 0 {
		goto dh
	}
	fw = 1
di:
	if fw != 0 {
		goto dj
	}
dk:
	lI = m.G1
	if lI == 0 {
		goto dl
	}
	fA = aQ
	bT = aR
dm:
	lM = m.G1
	lN = m.G1
	if lN != 0 {
		goto dn
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = fB
	fC = base.B2i32(8 < uint32(lO-fB))
do:
	if fC != 0 {
		goto dp
	}
	fD = 1
dq:
	if fD != 0 {
		goto dr
	}
	bV = bU
ds:
	lT = m.G1
	if lT == 0 {
		goto dt
	}
	fH = bV
du:
	s = fH
	t = bT
	u = bR
	v = aP
	w = d
b:
	lX = m.G1
	if lX == 0 {
		goto dv
	}
	aS = s
	aT = b
	aU = t
	aV = u
	aW = v
	a0 = w
c:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(f == 27) != 0 {
		goto dw
	}
dx:
	l2 = m.G1
	if l2 == 0 {
		goto dy
	}
	cR = aS
	cS = aT
	cT = aU
	cU = aV
	cV = aW
	cY = a0
dz:
	l3 = m.G1
	if l3 == 0 {
		goto dA
	}
	bW = e
dB:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(f == 28) != 0 {
		goto dC
	}
dD:
	l7 = m.G1
	if l7 == 0 {
		goto dE
	}
	bX = bW
	aX = cR
	bY = cS
	bZ = cT
	b0 = cU
	b1 = cV
	b2 = cY
d:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(f == 29) != 0 {
		goto dF
	}
dG:
	ma = m.G1
	if ma == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 36
	gd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(C)))
	gf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	mk = *(*int64)(unsafe.Add(a, uint32(C)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(C)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = ge
	z = gk
	aa = gf
	cZ = gg
	ab = gh
	ac = gi
	c0 = gj
	p = mk
	goto o
a:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = n
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = ad
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 36
	m.StepsLeft = c
	return 0
p:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	f = gs
	goto q
r:
	gu = m.G0
	c1 = gu - 16
	m.G0 = c1
	R = base.B2i32(e == 0)
	ad = c1
	goto s
t:
	if R != 0 {
		aS = z
		aT = aa
		aU = R
		aV = ab
		aW = ac
		a0 = p
		goto c
	}
	if e&3 != 0 {
		aS = z
		aT = aa
		aU = R
		aV = ab
		aW = ac
		a0 = p
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)))
	if gw&31 != 12 {
		aS = z
		aT = aa
		aU = R
		aV = ab
		aW = ac
		a0 = p
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = c2 & -2
	b3 = c3
	ae = c3
	D = c2
	goto u
v:
	af = b3
dI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = base.B2i32(af == 17920708)
	if af == 17920708 {
		c6 = af
		S = c4
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if b4 != 0 {
		af = b4
		goto dI
	}
	b5 = b4
	b6 = c4
	goto w
x:
	m.StepsLeft = c - 1
	Fn3913(m, ae, 17920708)
	a = m.M
	c = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = e
		h = z
		i = b5
		j = ae
		k = D
		l = b6
		o = p
		n = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c7 = e + 20
	if D&1 == 0 {
		goto dJ
	}
	c8 = c7
dK:
	b = c8
	a1 = base.B2i32(z&1 == 0)
	goto C
dJ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if b7 == 0 {
		cR = z
		cS = b7
		cT = ae
		cU = D
		cV = S
		cY = p
		goto dz
	}
	c8 = b7
	goto dK
D:
	if a1 != 0 {
		x = z
		ap = a1
		T = D
		y = S
		goto aS
	}
	c9 = z >> 1
	q = c9
	a2 = base.B2i32(-33 < c9)
	goto E
F:
	if a2 != 0 {
		ds = a2
		cd = D
		K = S
		goto ag
	}
	a3 = base.B2i32(4294934527 < uint32(q))
	goto G
H:
	if a3 != 0 {
		de = a3
		df = S
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = base.B2i32(4 < uint32(da-gF))
	a4 = da
	goto I
J:
	db = gG
	goto K
L:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 1) != 0 {
		goto dL
	}
dM:
	goto M
dL:
	b8 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, b8)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == b8 {
		g = e
		h = q
		i = b
		j = ag
		k = D
		l = a4
		o = p
		n = b8
		goto a
	}
	goto dM
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9 + 1
	gK = 210
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(gK)
	gL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = 16711935
	*(*int32)(unsafe.Add(a, uint32(gL))) = base.I32_rotr(q, int32(24))&dc | base.I32_rotr(q&dc, int32(8))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = gM + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	s = dd
	t = ag
	u = b9
	v = a4
	w = p
	goto b
P:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = gO - dg
	ah = dg
	J = base.B2i32(4294967167 < uint32(q))
	goto Q
R:
	if J != 0 {
		cb = a5
		goto Y
	}
	ai = base.B2i32(2 < uint32(a5))
	goto S
T:
	dh = gQ
	goto U
V:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 2) != 0 {
		goto dN
	}
dO:
	goto W
dN:
	di = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, di)
	a = m.M
	c = m.StepsLeft
	gS = m.G1
	if gS == di {
		g = e
		h = q
		i = b
		j = ai
		k = ah
		l = J
		o = p
		n = 2
		goto a
	}
	goto dO
X:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca + 1
	gU = 209
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dj = 65535
	dk = q & dj
	dl = 8
	gW = (dk<<(uint(dl)%32) | int32(uint32(dk)>>(uint(dl)%32))) & dj
	*(*uint16)(unsafe.Add(a, uint32(gV))) = uint16(gW)
	gX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dm = gX + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	s = dm
	t = ai
	u = ca
	v = J
	w = p
	goto b
Z:
	aj = cb
	goto aa
ab:
	do = gY
	goto ac
ad:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 3) != 0 {
		goto dP
	}
dQ:
	g2 = m.G1
	if g2 != 0 {
		goto dR
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dq = g3
dS:
	a6 = dq
	goto ae
dP:
	dp = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, dp)
	a = m.M
	c = m.StepsLeft
	g1 = m.G1
	if g1 == dp {
		g = e
		h = q
		i = b
		j = aj
		k = ah
		l = J
		o = p
		n = 3
		goto a
	}
	goto dQ
dR:
	dq = ah
	goto dS
af:
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + dr
	g5 = 208
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(g5)
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc + dr
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(q)
	s = q
	t = aj
	u = cc
	v = J
	w = p
	goto b
ah:
	a7 = ds
	goto ai
aj:
	if a7 != 0 {
		dw = a7
		cf = cd
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = base.B2i32(dt != g8)
	a8 = dt
	goto ak
al:
	du = g9
	goto am
an:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 4) != 0 {
		goto dT
	}
dU:
	hc = m.G1
	if hc != 0 {
		goto dV
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = hd
dW:
	al = dv
	goto ao
dT:
	ce = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, ce, ce)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == ce {
		g = e
		h = q
		i = b
		j = ak
		k = a8
		l = K
		o = p
		n = 4
		goto a
	}
	goto dU
dV:
	dv = a8
	goto dW
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(q)
	s = q
	t = ak
	u = al
	v = K
	w = p
	goto b
ar:
	a9 = dw
	goto as
at:
	if a9 != 0 {
		dC = a9
		bc = cf
		goto aA
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = base.B2i32(1 < uint32(hh-dx))
	ba = dx
	goto au
av:
	dy = hi
	goto aw
ax:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 5) != 0 {
		goto dX
	}
dY:
	hl = m.G1
	if hl != 0 {
		goto dZ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = hm
d0:
	bb = dA
	goto ay
dX:
	dz = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, dz)
	a = m.M
	c = m.StepsLeft
	hk = m.G1
	if hk == dz {
		g = e
		h = q
		i = b
		j = am
		k = ba
		l = K
		o = p
		n = 5
		goto a
	}
	goto dY
dZ:
	dA = ba
	goto d0
az:
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb + dB
	ho = 204
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ho)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg + dB
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(q)
	s = q
	t = am
	u = cg
	v = K
	w = p
	goto b
aB:
	bd = dC
	goto aC
aD:
	if bd != 0 {
		dI = bd
		dJ = K
		goto aK
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = base.B2i32(2 < uint32(dD-hr))
	be = dD
	goto aE
aF:
	dE = hs
	goto aG
aH:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(f == 6) != 0 {
		goto d1
	}
d2:
	goto aI
d1:
	dF = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, dF)
	a = m.M
	c = m.StepsLeft
	hu = m.G1
	if hu == dF {
		g = e
		h = q
		i = b
		j = an
		k = bc
		l = be
		o = p
		n = 6
		goto a
	}
	goto d2
aJ:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch + 1
	hw = 205
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = 8
	hy = (q<<(uint(dG)%32) | int32(uint32(q)>>(uint(dG)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(hx))) = uint16(hy)
	hz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = hz + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dH
	s = dH
	t = an
	u = ch
	v = be
	w = p
	goto b
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = base.B2i32(4 < uint32(dK-hB))
	bf = dK
	goto aM
aN:
	dL = hC
	goto aO
aP:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 7) != 0 {
		goto d3
	}
d4:
	goto aQ
d3:
	dM = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, dM)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == dM {
		g = e
		h = q
		i = b
		j = ao
		k = bc
		l = bf
		o = p
		n = 7
		goto a
	}
	goto d4
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci + 1
	hG = 206
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(hG)
	hH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = 16711935
	*(*int32)(unsafe.Add(a, uint32(hH))) = base.I32_rotr(q, int32(24))&dN | base.I32_rotr(q&dN, int32(8))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dO = hI + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	s = dO
	t = ao
	u = ci
	v = bf
	w = p
	goto b
aT:
	if x == 0 {
		bX = e
		aX = x
		bY = b
		bZ = ap
		b0 = T
		b1 = y
		b2 = p
		goto d
	}
	if x&2 != 0 {
		bX = e
		aX = x
		bY = b
		bZ = ap
		b0 = T
		b1 = y
		b2 = p
		goto d
	}
	hK = *(*int32)(unsafe.Add(a, uint32(x)))
	if hK&31 != 10 {
		bX = e
		aX = x
		bY = b
		bZ = ap
		b0 = T
		b1 = y
		b2 = p
		goto d
	}
	bg = ad + 12
	goto aU
aV:
	dP = 0
	hM = m.G1
	if hM == 2 {
		goto d5
	}
	bh = x
	U = bg
	dQ = dP
d6:
	hU = m.G1
	if hU == 2 {
		goto d7
	}
	dR = dP
d8:
	h1 = m.G1
	if h1 == 0 {
		goto d9
	}
	V = dQ
ea:
	h3 = m.G1
	dT = 0
	if base.B2i32(h3 == dT)|base.B2i32(dR == dT) != 0 {
		goto eb
	}
	E = bh
ec:
	h6 = m.G1
	if h6 == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	il = m.G1
	if il == 1 {
		g = e
		h = x
		i = b
		j = bg
		k = T
		l = y
		o = p
		n = 8
		goto a
	}
	F = d0
	goto aW
d5:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(cj)))
	hS = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	bh = hR
	U = hT
	dQ = hS
	goto d6
ee:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = bh
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = V
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	d0 = 0
	goto g
d7:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dR = h0
	goto d8
d9:
	h2 = m.G0
	dS = h2 - 16
	m.G0 = dS
	V = dS
	goto ea
eb:
	m.StepsLeft = c - 1
	h4 = Fn5989(m, bh)
	a = m.M
	c = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto ee
	}
	E = h4
	goto ec
ed:
	if E&1 != 0 {
		goto ef
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if dV&16384 == 0 {
		goto eg
	}
	ck = E + 12
	dW = int32(uint32(dV)>>15) & 511
eh:
	bi = ck
	cl = dW<<2 + ck
ei:
	aq = cl
	cm = bi - cl
ej:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aq) <= uint32(bi) {
		goto ek
	}
	dX = 4
	dY = aq - dX
	h9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if h9 == 0 {
		aq = dY
		cm = cm + dX
		goto ej
	}
ek:
	if aq == bi {
		goto el
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	dZ = base.I32_clz(ia)
	if U != 0 {
		goto em
	}
en:
	co = 0 - (cm + int32(uint32(dZ)>>3))
h:
	m.G0 = V + 16
	d0 = co
	goto g
ef:
	dU = E >> 31
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E>>1 ^ dU - dU
	bi = V + 12
	cl = V + 16
	goto ei
eg:
	h7 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	h8 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ck = h7
	dW = h8
	goto eh
el:
	cn = 0
	if U == cn {
		co = cn
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	co = cn
	goto h
em:
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ & 7
	goto en
aX:
	in = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = base.B2i32(int32(uint32(in)>>13)&1 == 0)
	goto aY
aZ:
	if bj != 0 {
		L = x
		eD = bj
		A = F
		B = y
		aZ = p
		goto bU
	}
	bk = base.B2i32(uint32(F) < 9)
	goto a0
a1:
	if bk != 0 {
		ar = bk
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	d2 = base.B2i32(d1 != 1)
	if d1 != 1 {
		ar = d2
		goto e
	}
	cq = d2
	goto a2
a3:
	m.StepsLeft = c - 1
	ir = Fn1378(m, b, x)
	a = m.M
	c = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = e
		h = x
		i = b
		j = cq
		k = F
		l = y
		o = p
		n = 9
		goto a
	}
	bl = ir
	goto a4
a5:
	d3 = it
	goto a6
a7:
	iv = m.G1
	if iv == 2 {
		goto eo
	}
	as = x
	cW = 0
ep:
	iB = m.G1
	if iB == 2 {
		goto eq
	}
	cr = 0
er:
	iI = m.G1
	d5 = 0
	if base.B2i32(iI == d5)|base.B2i32(cr == d5) != 0 {
		goto es
	}
	aY = cW
et:
	iK = m.G1
	if iK == 0 {
		goto eu
	}
	cs = as
ev:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(cr == 1) != 0 {
		goto ew
	}
ex:
	iP = m.G1
	if iP == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iZ = m.G1
	if iZ == 1 {
		g = e
		h = x
		i = b
		j = ar
		k = F
		l = y
		o = p
		n = 10
		goto a
	}
	r = fK
	goto a8
eo:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 12
	iz = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(d4)))
	ml = *(*int64)(unsafe.Add(a, uint32(d4)+4))
	as = iA
	cW = ml
	goto ep
j:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = d8
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = d7
	*(*int64)(unsafe.Add(a, uint32(d9)+4)) = fJ
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	fK = 0
	goto i
eq:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	cr = iH
	goto er
es:
	m.StepsLeft = c - 1
	mm = Fn3191(m, as, 16857864)
	a = m.M
	c = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d7 = as
		fJ = cW
		d8 = 0
		goto j
	}
	aY = mm
	goto et
eu:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if iL&32 != 0 {
		goto ez
	}
	if 9223372036854775808 < uint64(aY) {
		goto eA
	}
	fI = 0 - aY
eB:
	fK = fI
	goto i
eA:
	iM = *(*int32)(unsafe.Add(a, _consts[29]))
	cs = iM
	goto ev
ez:
	fI = aY
	goto eB
ew:
	m.StepsLeft = c - 1
	Fn3887(m, cs, 16857841, 0)
	a = m.M
	c = m.StepsLeft
	d6 = 1
	iO = m.G1
	if iO == d6 {
		d7 = cs
		fJ = aY
		d8 = d6
		goto j
	}
	goto ex
ey:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bm = x
	goto ba
bb:
	if bm != 0 {
		ei = bm
		cv = ar
		X = F
		cw = y
		goto bs
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = i3
	G = base.I32_wrap_i64(r)
	H = i2
	bn = base.B2i32(127 < uint64(r))
	goto bc
bd:
	if bn != 0 {
		av = W
		ec = bn
		goto bk
	}
	at = base.B2i32(W != H)
	goto be
bf:
	ea = i5
	goto bg
bh:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(f == 11) != 0 {
		goto eC
	}
eD:
	i8 = m.G1
	if i8 != 0 {
		goto eE
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = i9
eF:
	au = eb
	goto bi
eC:
	ct = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, ct, ct)
	a = m.M
	c = m.StepsLeft
	i7 = m.G1
	if i7 == ct {
		g = e
		h = W
		i = b
		j = G
		k = H
		l = at
		o = r
		n = 11
		goto a
	}
	goto eD
eE:
	eb = W
	goto eF
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(G)
	s = au
	t = G
	u = H
	v = at
	w = r
	goto b
bl:
	aw = ec
	goto bm
bn:
	ee = jb
	goto bo
bp:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 12) != 0 {
		goto eG
	}
eH:
	jf = m.G1
	if jf != 0 {
		goto eI
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = jg
eJ:
	bo = eg
	goto bq
eG:
	ef = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, ef)
	a = m.M
	c = m.StepsLeft
	je = m.G1
	if je == ef {
		g = e
		h = av
		i = b
		j = G
		k = H
		l = aw
		o = r
		n = 12
		goto a
	}
	goto eH
eI:
	eg = av
	goto eJ
br:
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo + eh
	ji = 204
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(ji)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu + eh
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(G)
	s = cu
	t = G
	u = H
	v = aw
	w = r
	goto b
bt:
	bp = ei
	goto bu
bv:
	if bp != 0 {
		eq = bp
		cy = cv
		cz = cw
		goto bC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = base.I32_wrap_i64(r)
	ax = base.B2i32(2 < uint32(ej-jl))
	br = ej
	goto bw
bx:
	ek = jm
	goto by
bz:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(f == 13) != 0 {
		goto eK
	}
eL:
	goto bA
eK:
	el = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, el)
	a = m.M
	c = m.StepsLeft
	jo = m.G1
	if jo == el {
		g = e
		h = bq
		i = b
		j = ax
		k = X
		l = br
		o = r
		n = 13
		goto a
	}
	goto eL
bB:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx + 1
	jq = 205
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(jq)
	jr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	em = 65535
	en = bq & em
	eo = 8
	js = (en<<(uint(eo)%32) | int32(uint32(en)>>(uint(eo)%32))) & em
	*(*uint16)(unsafe.Add(a, uint32(jr))) = uint16(js)
	jt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ep = jt + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep
	s = ep
	t = ax
	u = cx
	v = br
	w = r
	goto b
bD:
	bs = eq
	goto bE
bF:
	if bs != 0 {
		ew = bs
		ex = cy
		bu = cz
		goto bM
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = base.I32_wrap_i64(r)
	az = base.B2i32(4 < uint32(er-jw))
	bt = er
	goto bG
bH:
	es = jx
	goto bI
bJ:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 14) != 0 {
		goto eM
	}
eN:
	goto bK
eM:
	et = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, et)
	a = m.M
	c = m.StepsLeft
	jz = m.G1
	if jz == et {
		g = e
		h = ay
		i = b
		j = az
		k = X
		l = bt
		o = r
		n = 14
		goto a
	}
	goto eN
bL:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA + 1
	jB = 206
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(jB)
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eu = 16711935
	*(*int32)(unsafe.Add(a, uint32(jC))) = base.I32_rotr(ay, int32(24))&eu | base.I32_rotr(ay&eu, int32(8))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = jD + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	s = ev
	t = az
	u = cA
	v = bt
	w = r
	goto b
bN:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = ey
	aA = base.B2i32(8 < uint32(jF-ey))
	goto bO
bP:
	ez = jG
	goto bQ
bR:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 15) != 0 {
		goto eO
	}
eP:
	jJ = m.G1
	if jJ != 0 {
		goto eQ
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eB = jK
eR:
	bw = eB
	goto bS
eO:
	eA = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 9, eA)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == eA {
		g = e
		h = bv
		i = b
		j = aA
		k = X
		l = bu
		o = r
		n = 15
		goto a
	}
	goto eP
eQ:
	eB = bv
	goto eR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw + 1
	jM = 207
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(jM)
	jN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fL = 40
	fM = 65280
	fN = 56
	fO = 24
	fP = 16711680
	fQ = 8
	fR = 4278190080
	*(*int64)(unsafe.Add(a, uint32(jN))) = int64(uint64(r)>>(uint(fL)%64))&fM | int64(uint64(r)>>(uint(fN)%64)) | (int64(uint64(r)>>(uint(fO)%64))&fP | int64(uint64(r)>>(uint(fQ)%64))&fR) | (r&fR<<(uint(fQ)%64) | r&fP<<(uint(fO)%64) | (r&fM<<(uint(fL)%64) | r<<(uint(fN)%64)))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eC = jO + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eC
	s = eC
	t = aA
	u = X
	v = bu
	w = r
	goto b
bV:
	jQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bx = base.B2i32(uint32(A+base.B2i32(jQ == 0)) < 9)
	goto bW
bX:
	if bx != 0 {
		N = bx
		goto f
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	eF = base.B2i32(eE != 1)
	if eE != 1 {
		N = eF
		goto f
	}
	cB = eF
	goto bY
bZ:
	m.StepsLeft = c - 1
	jT = Fn1378(m, b, L)
	a = m.M
	c = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		g = e
		h = L
		i = b
		j = cB
		k = A
		l = B
		o = aZ
		n = 16
		goto a
	}
	by = jT
	goto b0
b1:
	eG = jV
	goto b2
b3:
	jX = m.G1
	if jX == 2 {
		goto eS
	}
	aB = L
	cX = 0
eT:
	j3 = m.G1
	if j3 == 2 {
		goto eU
	}
	cC = 0
eV:
	ka = m.G1
	eI = 0
	if base.B2i32(ka == eI)|base.B2i32(cC == eI) != 0 {
		goto eW
	}
	Z = cX
eX:
	kc = m.G1
	if kc == 0 {
		goto eY
	}
	cD = aB
eZ:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cC == 1) != 0 {
		goto e0
	}
e1:
	kh = m.G1
	if kh == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kr = m.G1
	if kr == 1 {
		g = e
		h = L
		i = b
		j = N
		k = A
		l = B
		o = aZ
		n = 17
		goto a
	}
	d = fU
	goto b4
eS:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 12
	j1 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	mn = *(*int64)(unsafe.Add(a, uint32(eH)+4))
	aB = j2
	cX = mn
	goto eT
l:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = eL
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eK
	*(*int64)(unsafe.Add(a, uint32(eM)+4)) = fT
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 12
	fU = 0
	goto k
eU:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cC = j9
	goto eV
eW:
	m.StepsLeft = c - 1
	mo = Fn3191(m, aB, 16857873)
	a = m.M
	c = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		eK = aB
		fT = cX
		eL = 0
		goto l
	}
	Z = mo
	goto eX
eY:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if kd&32 != 0 {
		goto e3
	}
	if 9223372036854775808 < uint64(Z) {
		goto m
	}
	fS = 0 - Z
e4:
	fU = fS
	goto k
m:
	ke = *(*int32)(unsafe.Add(a, _consts[29]))
	cD = ke
	goto eZ
e3:
	if 0 <= Z {
		fS = Z
		goto e4
	}
	goto m
e0:
	m.StepsLeft = c - 1
	Fn3887(m, cD, 16975145, 0)
	a = m.M
	c = m.StepsLeft
	eJ = 1
	kg = m.G1
	if kg == eJ {
		eK = cD
		fT = Z
		eL = eJ
		goto l
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	bz = L
	goto b6
b7:
	if bz != 0 {
		fd = bz
		cI = N
		cJ = A
		Y = B
		goto cI
	}
	bA = base.B2i32(18446744073709518847 < uint64(d))
	goto b8
b9:
	if bA != 0 {
		eZ = bA
		e0 = N
		bF = B
		goto cq
	}
	bB = base.B2i32(18446744071562067967 < uint64(d))
	goto ca
cb:
	if bB != 0 {
		eS = bB
		eT = N
		goto ci
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = eN
	aC = base.B2i32(8 < uint32(kw-eN))
	goto cc
cd:
	eO = kx
	goto ce
cf:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(f == 18) != 0 {
		goto e5
	}
e6:
	kA = m.G1
	if kA != 0 {
		goto e7
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eQ = kB
e8:
	bD = eQ
	goto cg
e5:
	eP = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 9, eP)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == eP {
		g = e
		h = bC
		i = b
		j = aC
		k = A
		l = B
		o = d
		n = 18
		goto a
	}
	goto e6
e7:
	eQ = bC
	goto e8
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD + 1
	kD = 211
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fV = 40
	fW = 65280
	fX = 56
	fY = 24
	fZ = 16711680
	f0 = 8
	f1 = 4278190080
	*(*int64)(unsafe.Add(a, uint32(kE))) = int64(uint64(d)>>(uint(fV)%64))&fW | int64(uint64(d)>>(uint(fX)%64)) | (int64(uint64(d)>>(uint(fY)%64))&fZ | int64(uint64(d)>>(uint(f0)%64))&f1) | (d&f1<<(uint(f0)%64) | d&fZ<<(uint(fY)%64) | (d&fW<<(uint(fV)%64) | d<<(uint(fX)%64)))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eR = kF + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR
	s = eR
	t = aC
	u = A
	v = B
	w = d
	goto b
cj:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = base.I32_wrap_i64(d)
	aE = base.B2i32(4 < uint32(eU-kH))
	bE = eU
	goto ck
cl:
	eV = kI
	goto cm
cn:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 19) != 0 {
		goto e9
	}
fa:
	goto co
e9:
	eW = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, eW)
	a = m.M
	c = m.StepsLeft
	kK = m.G1
	if kK == eW {
		g = e
		h = aD
		i = b
		j = aE
		k = A
		l = bE
		o = d
		n = 19
		goto a
	}
	goto fa
cp:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE + 1
	kM = 210
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(kM)
	kN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eX = 16711935
	*(*int32)(unsafe.Add(a, uint32(kN))) = base.I32_rotr(aD, int32(24))&eX | base.I32_rotr(aD&eX, int32(8))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eY = kO + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eY
	s = eY
	t = aE
	u = cE
	v = bE
	w = d
	goto b
cr:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cF = e1
	bG = base.B2i32(18446744073709551487 < uint64(d))
	O = kQ - e1
	goto cs
ct:
	if bG != 0 {
		bI = cF
		e8 = bG
		goto cA
	}
	bH = base.I32_wrap_i64(d)
	aF = base.B2i32(2 < uint32(O))
	goto cu
cv:
	e2 = kS
	goto cw
cx:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 20) != 0 {
		goto fb
	}
fc:
	goto cy
fb:
	e3 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, e3)
	a = m.M
	c = m.StepsLeft
	kU = m.G1
	if kU == e3 {
		g = e
		h = bH
		i = b
		j = aF
		k = O
		l = bF
		o = d
		n = 20
		goto a
	}
	goto fc
cz:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 1
	kW = 209
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(kW)
	kX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e4 = 65535
	e5 = bH & e4
	e6 = 8
	kY = (e5<<(uint(e6)%32) | int32(uint32(e5)>>(uint(e6)%32))) & e4
	*(*uint16)(unsafe.Add(a, uint32(kX))) = uint16(kY)
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e7 = kZ + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	s = e7
	t = aF
	u = cG
	v = bF
	w = d
	goto b
cB:
	aG = base.I32_wrap_i64(d)
	aH = base.B2i32(1 < uint32(O))
	goto cC
cD:
	e9 = k1
	goto cE
cF:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 21) != 0 {
		goto fd
	}
fe:
	k4 = m.G1
	if k4 != 0 {
		goto ff
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fb = k5
fg:
	bJ = fb
	goto cG
fd:
	fa = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, fa)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == fa {
		g = e
		h = bI
		i = b
		j = aG
		k = O
		l = aH
		o = d
		n = 21
		goto a
	}
	goto fe
ff:
	fb = bI
	goto fg
cH:
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ + fc
	k7 = 208
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(k7)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH + fc
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(aG)
	s = cH
	t = aG
	u = O
	v = aH
	w = d
	goto b
cJ:
	bK = fd
	goto cK
cL:
	if bK != 0 {
		fh = bK
		cL = cI
		cM = cJ
		goto cS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	la = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = fe
	aI = base.B2i32(fe != la)
	aJ = base.I32_wrap_i64(d)
	goto cM
cN:
	ff = lb
	goto cO
cP:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f == 22) != 0 {
		goto fh
	}
fi:
	le = m.G1
	if le != 0 {
		goto fj
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fg = lf
fk:
	aK = fg
	goto cQ
fh:
	cK = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, cK, cK)
	a = m.M
	c = m.StepsLeft
	ld = m.G1
	if ld == cK {
		g = e
		h = bL
		i = b
		j = aI
		k = aJ
		l = Y
		o = d
		n = 22
		goto a
	}
	goto fi
fj:
	fg = bL
	goto fk
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aJ)
	s = aK
	t = aI
	u = aJ
	v = Y
	w = d
	goto b
cT:
	bM = fh
	goto cU
cV:
	if bM != 0 {
		fv = bM
		cP = cL
		bR = cM
		aP = Y
		goto dc
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = fi
	bN = base.B2i32(255 < uint64(d))
	P = lj - fi
	goto cW
cX:
	if bN != 0 {
		fn = aL
		fo = bN
		bP = Y
		goto c4
	}
	aM = base.I32_wrap_i64(d)
	aN = base.B2i32(1 < uint32(P))
	goto cY
cZ:
	fj = ll
	goto c0
c1:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(f == 23) != 0 {
		goto fl
	}
fm:
	lo = m.G1
	if lo != 0 {
		goto fn
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = lp
fo:
	bO = fl
	goto c2
fl:
	fk = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, fk)
	a = m.M
	c = m.StepsLeft
	ln = m.G1
	if ln == fk {
		g = e
		h = aL
		i = b
		j = aM
		k = P
		l = aN
		o = d
		n = 23
		goto a
	}
	goto fm
fn:
	fl = aL
	goto fo
c3:
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + fm
	lr = 204
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(lr)
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN + fm
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(aM)
	s = cN
	t = aM
	u = P
	v = aN
	w = d
	goto b
c5:
	bQ = base.I32_wrap_i64(d)
	aO = base.B2i32(2 < uint32(P))
	goto c6
c7:
	fp = lt
	goto c8
c9:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(f == 24) != 0 {
		goto fp
	}
fq:
	goto da
fp:
	fq = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, fq)
	a = m.M
	c = m.StepsLeft
	lv = m.G1
	if lv == fq {
		g = e
		h = bQ
		i = b
		j = aO
		k = P
		l = bP
		o = d
		n = 24
		goto a
	}
	goto fq
db:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO + 1
	lx = 205
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(lx)
	ly = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fr = 65535
	fs = bQ & fr
	ft = 8
	lz = (fs<<(uint(ft)%32) | int32(uint32(fs)>>(uint(ft)%32))) & fr
	*(*uint16)(unsafe.Add(a, uint32(ly))) = uint16(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fu = lA + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fu
	s = fu
	t = aO
	u = cO
	v = bP
	w = d
	goto b
dd:
	bS = fv
	goto de
df:
	if bS != 0 {
		fA = bS
		bT = cP
		goto dm
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = base.I32_wrap_i64(d)
	aR = base.B2i32(4 < uint32(lD-lE))
	goto dg
dh:
	fw = lF
	goto di
dj:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(f == 25) != 0 {
		goto fr
	}
fs:
	goto dk
fr:
	fx = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, fx)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == fx {
		g = e
		h = aQ
		i = b
		j = aR
		k = bR
		l = aP
		o = d
		n = 25
		goto a
	}
	goto fs
dl:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cQ + 1
	lJ = 206
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(lJ)
	lK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = 16711935
	*(*int32)(unsafe.Add(a, uint32(lK))) = base.I32_rotr(aQ, int32(24))&fy | base.I32_rotr(aQ&fy, int32(8))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fz = lL + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fz
	s = fz
	t = aR
	u = cQ
	v = aP
	w = d
	goto b
dn:
	bU = fA
	fC = bT
	goto do
dp:
	fD = lM
	goto dq
dr:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(f == 26) != 0 {
		goto ft
	}
fu:
	lR = m.G1
	if lR != 0 {
		goto fv
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fF = lS
fw:
	bV = fF
	goto ds
ft:
	fE = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 9, fE)
	a = m.M
	c = m.StepsLeft
	lQ = m.G1
	if lQ == fE {
		g = e
		h = bU
		i = b
		j = bT
		k = bR
		l = aP
		o = d
		n = 26
		goto a
	}
	goto fu
fv:
	fF = bU
	goto fw
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV + 1
	lU = 207
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(lU)
	lV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f2 = 40
	f3 = 65280
	f4 = 56
	f5 = 24
	f6 = 16711680
	f7 = 8
	f8 = 4278190080
	*(*int64)(unsafe.Add(a, uint32(lV))) = int64(uint64(d)>>(uint(f2)%64))&f3 | int64(uint64(d)>>(uint(f4)%64)) | (int64(uint64(d)>>(uint(f5)%64))&f6 | int64(uint64(d)>>(uint(f7)%64))&f8) | (d&f8<<(uint(f7)%64) | d&f6<<(uint(f5)%64) | (d&f3<<(uint(f2)%64) | d<<(uint(f4)%64)))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fG = lW + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fG
	fH = fG
	goto du
dv:
	m.G0 = ad + 16
	m.StepsLeft = c
	return e
dw:
	m.StepsLeft = c - 1
	Fn3914(m, e, 16828260)
	a = m.M
	c = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		g = e
		h = aS
		i = aT
		j = aU
		k = aV
		l = aW
		o = a0
		n = 27
		goto a
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	l4 = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = l4
	goto dB
dC:
	m.StepsLeft = c - 1
	Fn3887(m, bW, 16797623, 0)
	a = m.M
	c = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		g = bW
		h = cR
		i = cS
		j = cT
		k = cU
		l = cV
		o = cY
		n = 28
		goto a
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = c - 1
	Fn3890(m, aX, 10)
	a = m.M
	c = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		g = bX
		h = aX
		i = bY
		j = bZ
		k = b0
		l = b1
		o = b2
		n = 29
		goto a
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, ii, ij, ik, il, im, K, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, H, aq, be, bE, aJ, ew, ex, c6, ey, x, y, iy, iz, iA int32
	var iB, iC, iD, iE, f, iF, iG, ez, c7, eA, bF, c8, w, c, iH, eB int32
	var iI, eC, eD, eE, bG, bH, bI, iJ, eF, iK, iL, eG, aK, ak, z, iM int32
	var iN, aw, iO, eH, iP, iQ, eI, iR, bf, iS, c9, iT, iU, iV, eJ, iW int32
	var iX, bg, bJ, aL, iY, eK, eL, iZ, i0, bK, i1, eM, eN, i2, i3, bL int32
	var da, bM, i4, eO, i5, i6, eP, i7, eQ, eR, bN, i8, eS, bO, db, dc int32
	var dd, i9, eT, eU, eV, d, E, eW, de, bP, ja, jb, bQ, jc, eX, jd int32
	var je, bR, bS, jf, eY, jg, jh, al, ji, jj, jk, eZ, df, dg, jl, jm int32
	var e0, jn, jo, bT, aM, aN, jp, e1, jq, jr, aO, js, e2, bU, jt, ju int32
	var aP, e3, jv, jw, bh, ax, ay, jx, jy, jz, bi, jA, bV, dh, e4, jB int32
	var jC, bj, az, ar, jD, jE, jF, bW, jG, e5, jH, jI, e6, aQ, di, jJ int32
	var dj, jK, jL, jM, jN, jO, dk, jP, jQ, e7, e8, jR, jS, jT, jU, jV int32
	var jW, jX, dl, jY, jZ, bk, bX, j0, e9, j1, fa, j2, j3, dm, j4, fb int32
	var fc, j5, j6, fd, j7, fe, ff, j8, fg, fh, j9, ka, kb, kc, kd, ke int32
	var dn, kf, kg, kh, fi, ki, F, kj, kk, kl, km, do, bY, aR, aS, kn int32
	var aT, dp, fj, fk, ko, fl, kp, kq, bl, bm, kr, ks, kt, bn, ku, bZ int32
	var bo, fm, fn, fo, fp, fq, fr, kv, fs, ft, b0, fu, fv, fw, kw, kx int32
	var fx, fy, fz, ky, fA, fB, kz, fC, fD, fE, fF, aU, fG, fH, kA, fI int32
	var fJ, fK, fL, fM, fN, kB, fO, aV, aW, aX, aY, kC, kD, b1, kE, kF int32
	var b2, kG, kH, kI, dq, kJ, kK, kL, kM, kN, fP, fQ, fR, dr, kO, kP int32
	var b3, kQ, kR, b4, b5, bp, b6, b7, b8, b9, ca, kS, A, fS, fT, fU int32
	var ds, aA, fV, aB, aC, aD, kT, kU, dt, fW, cb, fX, fY, kV, du, aZ int32
	var bq, cc, cd, kW, fZ, kX, kY, ce, cf, kZ, f0, k0, k1, f1, k2, k3 int32
	var f2, f3, aE, cg, k4, ch, k5, f4, k6, k7, ci, cj, k8, k9, dv, ck int32
	var la, lb, aF, cl, dw, lc, f5, f6, f7, ld, le, cm, dx, cn, co, lf int32
	var f8, lg, lh, f9, li, dy, ga, gb, gc, lj, gd, dz, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, lk, ll, gn, gp, gq, e, dA, dB, L, dC, dD int32
	var dE, dF, dG, dH, lm, dI, a0, ln, dJ, dK, dL, dM, dN, gr, dO, dP int32
	var gs, gt, gu, dQ, gv, gw, lo, cp, N, a1, a2, aa, U, br, I, lp int32
	var gx, gy, gz, lq, lr, cq, ls, gA, lt, lu, cr, cs, lv, lw, gB, gC int32
	var lx, ly, a3, gD, gE, J, lz, gF, lA, lB, ct, cu, bs, cv, lC, gG int32
	var lD, lE, a4, lF, gH, lG, gI, gJ, gK, lH, lI, cw, cx, bt, cy, lJ int32
	var gL, lK, lL, a5, lM, gM, lN, gN, gO, gP, lO, lP, cz, cA, bu, cB int32
	var lQ, gQ, lR, lS, a6, lT, gR, lU, gS, gT, gU, lV, lW, bv, cC, a7 int32
	var bw, lX, gV, lY, lZ, a8, l4, V, ac, ad, ae, ab, l5, l6, cD, l7 int32
	var gW, l8, l9, cE, cF, ma, gX, mb, mc, gY, gZ, g0, md, g1, g2, cG int32
	var af, aG, as, bx, am, at, me, mf, au, cH, mg, g3, mh, mi, by, cI int32
	var mj, g4, mk, ml, cJ, mm, mn, g5, dR, bz, mo, mp, cK, mq, g6, mr int32
	var ms, cL, cM, mt, mu, g7, dS, mv, mw, dT, mx, my, a9, dU, mz, g8 int32
	var g9, ha, hb, mA, mB, cN, dV, cO, cP, dW, mC, hc, mD, mE, hd, mF int32
	var dX, dY, he, hf, hg, mG, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var mH, hh, hi, hj, hk, hl, hm, cQ, hn, ho, hp, mI, hq, g, O, an int32
	var ag, P, ah, ai, aj, Q, W, ao, mJ, hr, cR, d9, mK, mL, hs, ht int32
	var hu, hv, bA, aH, hw, ba, hx, bB, mM, hy, cS, aI, mN, mO, cT, mP int32
	var mQ, cU, mR, mS, mT, ea, mU, mV, mW, mX, mY, hz, hA, hB, eb, mZ int32
	var m0, cV, m1, m2, m3, m4, m5, hC, hD, hE, cW, bC, m6, hF, cX, hG int32
	var hH, hI, hJ, hK, hL, ec, ed, ee, ef, m7, hM, m8, eg, m9, na, nb int32
	var cY, bD, nc, cZ, nd, hN, ne, nf, c0, c1, ng, hO, nh, ni, hP, nj int32
	var nk, hQ, hR, hS, nl, eh, hT, ei, nm, ej, nn, no, hU, np, nq, ek int32
	var el, em, nr, hV, ns, nt, nu, nv, nw, B, C, nx, h, i, j, k int32
	var l, n, o, p, q, r, s, t, ny, nz, nA, nB, nC, nD, R, nE int32
	var nF, nG int32
	var hW, nH, nI, G, D, nJ, nK, nL, nM, nN, nO, nP, hX, hY, X, nQ int64
	var en, nR, nS, hZ, eo, av, nT, nU, h0, c2, h1, h2, bb, c3, c4, bc int64
	var bd, nV, nW, h3, nX, nY, nZ, n0, n1, n2, h4, n3, n4, n5, n6, ep int64
	var eq, h5, h6, S, T, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh int64
	var oi, oj, ok, er, ol, om, on, oo, op, oq, c5, h7, h8, h9, ia, ib int64
	var ic, es, et, id, ie, eu, ev, ig, ih, Y, Z, u, v int64
	_, _, _, _, _ = kK, kM, mV, mX, ns
	ap = 0
	hW = 0
	ii = m.G1
	if ii == 2 {
		goto o
	}
	H = l0
	aq = l1
	be = l2
	bE = l3
	aJ = ap
	ew = ap
	ex = ap
	c6 = ap
	ey = ap
	x = ap
	y = ap
	G = hW
	D = hW
p:
	iy = m.G1
	if iy == 2 {
		goto q
	}
	f = ap
r:
	iF = m.G1
	if iF == 0 {
		goto s
	}
	bF = bE
	c8 = ew
	w = ex
	c = ey
t:
	iH = m.G1
	if iH == 0 {
		goto u
	}
	bG = bF
	bH = c8
	bI = c6
v:
	iJ = m.G1
	eF = 0
	if base.B2i32(iJ == eF)|base.B2i32(f == eF) != 0 {
		goto w
	}
	eG = bG
x:
	aK = eG
	ak = bH
	z = bI
y:
	iM = m.G1
	if iM == 0 {
		goto z
	}
	aw = be
A:
	iO = m.G1
	if aw != 0 {
		goto B
	}
	eH = 1
C:
	if eH != 0 {
		goto D
	}
	d = H
	E = aq
	eW = aw
	de = aK
	bP = aJ
E:
	ja = m.G1
	if ja == 0 {
		goto F
	}
	bQ = eW
G:
	jc = m.G1
	if jc == 0 {
		goto H
	}
	bR = bQ
	bS = de
I:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	al = bS
K:
	ji = m.G1
	if ji == 0 {
		goto L
	}
	df = bR
	dg = al
h:
	jl = m.G1
	if jl == 0 {
		goto M
	}
	bT = df
	aM = dg
	aN = ak
N:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	aO = bP
P:
	js = m.G1
	if js == 0 {
		goto Q
	}
	bU = bT
R:
	jt = m.G1
	if jt == 0 {
		goto S
	}
	bh = bU
	ax = aM
	ay = aN
T:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	bi = aO
V:
	jA = m.G1
	if jA == 0 {
		goto W
	}
	bj = bh
	az = ax
	ar = ay
X:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
	bW = bi
Z:
	jG = m.G1
	if jG == 0 {
		goto aa
	}
	aQ = bj
	di = bW
	X = G
ab:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 8) != 0 {
		goto ac
	}
	F = az
ad:
	kj = m.G1
	if kj == 0 {
		goto ae
	}
	do = di
	bY = ar
	aR = x
	aS = y
	eo = D
af:
	kn = m.G1
	if kn == 0 {
		goto ag
	}
	aT = z
ah:
	dp = do
	fj = bY
	fk = w
	av = eo
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = m.G1
	if ko == 0 {
		goto aj
	}
	bl = fj
	bm = fk
ak:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
	bn = dp
am:
	ku = m.G1
	if ku == 0 {
		goto an
	}
	fM = bl
	fN = bm
	h2 = av
ao:
	kB = m.G1
	if kB != 0 {
		goto ap
	}
	fO = 0
aq:
	aV = fO
	aW = fM
	aX = fN
	aY = aT
	bb = h2
f:
	kC = m.G1
	if kC == 0 {
		goto ar
	}
	b1 = aQ
as:
	kE = m.G1
	if kE == 0 {
		goto at
	}
	b2 = b1
au:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(f == 10) != 0 {
		goto av
	}
	dq = aX
aw:
	kJ = m.G1
	if kJ == 0 {
		goto ax
	}
	fQ = b2
ay:
	fR = fQ
	dr = dq
az:
	kO = m.G1
	if kO == 0 {
		goto aA
	}
	b3 = fR
aB:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	b4 = b3
	b5 = F
	bp = aV
	b6 = aW
	b7 = dr
	b8 = aY
	b9 = aR
	ca = aS
	c3 = X
	c4 = bb
aE:
	kS = m.G1
	if kS == 0 {
		goto aF
	}
	A = d
	fS = E
	fT = b4
	fU = b5
	ds = bp
	aA = b6
	fV = b7
	aB = b8
	aC = b9
	aD = ca
	bc = c3
	bd = c4
aG:
	kT = m.G1
	if kT == 0 {
		goto aH
	}
	du = fS
	aZ = fT
	bq = fU
	cc = ds
	cd = fV
aI:
	kW = m.G1
	if kW == 0 {
		goto aJ
	}
	ce = du
	cf = cd
aK:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
	f1 = cc
aM:
	k2 = m.G1
	if k2 == 0 {
		goto aN
	}
	f2 = cf
aO:
	f3 = ce
	aE = f1
	cg = f2
aP:
	k4 = m.G1
	if k4 != 0 {
		goto aQ
	}
	ch = base.B2i32(cg&255 == 2)
aR:
	k5 = m.G1
	if k5 == 0 {
		goto aS
	}
	ci = ch
	cj = cg
aT:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(f == 13) != 0 {
		goto aU
	}
aV:
	dv = ci
	ck = cj
aW:
	la = m.G1
	if la == 0 {
		goto aX
	}
	cl = dv
	dw = bq
	ep = bc
	eq = bd
aY:
	lc = m.G1
	if lc == 0 {
		goto aZ
	}
	cm = A
	dx = cl
	cn = dw
	co = aE
a0:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(f == 14) != 0 {
		goto a1
	}
	f9 = cm
a2:
	li = m.G1
	if li == 0 {
		B = co
		C = c
		goto b
	}
	dy = f9
	ga = dx
	gb = cn
	gc = co
a3:
	lj = m.G1
	if lj == 0 {
		goto a4
	}
	dz = dy
	ge = ga
	gf = aZ
	gg = gb
	gh = gc
	gi = aA
	gj = ck
	gk = aB
	gl = aC
	gm = aD
	h5 = ep
	h6 = eq
a5:
	lk = m.G1
	if lk == 0 {
		goto a6
	}
	gp = ge
	gq = gg
a7:
	e = dz
	dA = gp
	dB = gf
	L = gq
	dC = gh
	dD = gi
	dE = gj
	dF = gk
	dG = gl
	dH = gm
	S = h5
	T = h6
i:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
	cp = dA
	N = dB
	a1 = dC
	a2 = dD
	aa = dE
	U = dF
	br = dG
	I = dH
a9:
	lp = m.G1
	if lp == 0 {
		goto ba
	}
	cq = cp
bb:
	ls = m.G1
	if ls == 0 {
		goto bc
	}
	cr = cq
	cs = L
bd:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(f == 15) != 0 {
		goto be
	}
bf:
	gB = cr
	gC = cs
bg:
	lx = m.G1
	if lx == 0 {
		goto bh
	}
	gE = gB
	J = gC
bi:
	lz = m.G1
	if lz == 0 {
		goto bj
	}
	ct = gE
	cu = a1
	bs = a2
	cv = br
bk:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
	a4 = cu
bm:
	lF = m.G1
	if lF == 0 {
		goto bn
	}
	cw = ct
	cx = a4
	bt = bs
	cy = cv
bo:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(f == 17) != 0 {
		goto bp
	}
	a5 = cx
bq:
	lM = m.G1
	if lM == 0 {
		goto br
	}
	cz = cw
	cA = a5
	bu = bt
	cB = cy
bs:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(f == 18) != 0 {
		goto bt
	}
	a6 = cA
bu:
	lT = m.G1
	if lT == 0 {
		goto bv
	}
	bv = cz
	cC = a6
	a7 = bu
	bw = cB
bw:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(f == 19) != 0 {
		goto bx
	}
	a8 = cC
by:
	l4 = m.G1
	if l4 == 0 {
		goto bz
	}
	V = bv
	ac = J
	ad = a8
	ae = a7
	ab = bw
c:
	l5 = m.G1
	if l5 == 0 {
		goto bA
	}
	cD = N
bB:
	l7 = m.G1
	if l7 == 0 {
		goto bC
	}
	cE = cD
	cF = ae
bD:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(f == 20) != 0 {
		goto bE
	}
	gY = cE
bF:
	gZ = gY
	g0 = cF
bG:
	md = m.G1
	if md == 0 {
		goto bH
	}
	g1 = gZ
	g2 = U
bI:
	cG = V
	af = g1
	aG = ac
	as = ad
	bx = g0
	am = g2
	at = ab
g:
	me = m.G1
	if me == 0 {
		goto bJ
	}
	au = cG
	cH = aa
bK:
	mg = m.G1
	if mg == 0 {
		goto bL
	}
	by = bx
	cI = cH
bM:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 21) != 0 {
		goto bN
	}
	cJ = cI
bO:
	mm = m.G1
	if mm == 0 {
		goto bP
	}
	g5 = cJ
bQ:
	dR = by
	bz = g5
bR:
	mo = m.G1
	if mo == 0 {
		goto bS
	}
	cK = aG
bT:
	mq = m.G1
	if mq == 0 {
		goto bU
	}
	cL = cK
	cM = dR
bV:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(f == 22) != 0 {
		goto bW
	}
bX:
	g7 = cL
	dS = cM
bY:
	mv = m.G1
	if mv == 0 {
		goto bZ
	}
	dT = g7
b0:
	mx = m.G1
	if mx == 0 {
		goto b1
	}
	cN = e
	dV = af
	cO = dT
	cP = as
	dW = dS
	es = S
	et = T
b2:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(f == 23) != 0 {
		goto b3
	}
	hd = cN
b4:
	mF = m.G1
	if mF == 0 {
		B = cP
		C = c
		goto b
	}
	dX = hd
	dY = dV
	he = cO
	hf = cP
	hg = dW
	id = es
	ie = et
b5:
	mG = m.G1
	if mG == 0 {
		goto b6
	}
b7:
	dZ = dX
	d0 = au
	d1 = dY
	d2 = he
	d3 = hf
	d4 = hg
	d5 = bz
	d6 = am
	d7 = at
	d8 = I
	eu = id
	ev = ie
j:
	mH = m.G1
	if mH == 0 {
		goto b8
	}
	hh = dZ
	hi = d0
	hj = d1
	hk = d2
	hl = d3
	hm = d4
	cQ = d5
	hn = d6
	ho = d7
	hp = d8
	ig = eu
	ih = ev
b9:
	mI = m.G1
	if mI == 0 {
		goto ca
	}
	g = hh
	O = hi
	an = hj
	ag = hk
	P = hl
	ah = hm
	ai = cQ
	aj = hn
	Q = c
	W = ho
	ao = hp
	Y = ig
	Z = ih
d:
	mJ = m.G1
	if mJ == 0 {
		goto cb
	}
	cR = an
	d9 = ao
cc:
	mK = m.G1
	if mK == 0 {
		goto cd
	}
	ht = cR
	hu = ag
	hv = ai
ce:
	bA = ht
	aH = hu
	hw = ah
	ba = hv
	hx = aj
	bB = d9
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = m.G1
	if mM == 0 {
		goto cg
	}
	cS = hw
	aI = hx
ch:
	mN = m.G1
	if mN == 0 {
		goto ci
	}
	cT = cS
cj:
	mP = m.G1
	if mP == 0 {
		goto ck
	}
	cU = cT
cl:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(f == 24) != 0 {
		goto cm
	}
	ea = ba
cn:
	mU = m.G1
	if mU == 0 {
		goto co
	}
	hA = cU
cp:
	hB = hA
	eb = ea
cq:
	mZ = m.G1
	if mZ == 0 {
		goto cr
	}
	cV = hB
cs:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(f == 25) != 0 {
		goto ct
	}
cu:
	m3 = m.G1
	if m3 == 0 {
		goto cv
	}
	hC = eb
	hD = bB
cw:
	hE = cV
	cW = hC
	bC = hD
cx:
	m6 = m.G1
	if m6 == 0 {
		goto cy
	}
	hH = bA
	hI = aH
	hJ = hE
cz:
	hK = hH
	hL = hI
	ec = hJ
	ed = cW
	ee = aI
	ef = bC
cA:
	m7 = m.G1
	if m7 == 0 {
		goto cB
	}
	eg = hK
cC:
	m9 = m.G1
	if m9 == 0 {
		goto cD
	}
	cY = eg
	bD = hL
cE:
	nc = m.G1
	if nc == 0 {
		goto cF
	}
	cZ = cY
cG:
	nd = m.G1
	if nd == 0 {
		goto cH
	}
	c0 = cZ
	c1 = bD
cI:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(f == 26) != 0 {
		goto cJ
	}
	hP = c0
cK:
	nj = m.G1
	if nj == 0 {
		goto cL
	}
	hQ = c1
cM:
	hR = hP
	hS = hQ
cN:
	nl = m.G1
	if nl == 0 {
		goto cO
	}
cP:
	hT = hR
	ei = hS
cQ:
	nm = m.G1
	if nm != 0 {
		goto cR
	}
	ej = ei & 255
cS:
	nn = m.G1
	if nn == 0 {
		goto cT
	}
	ek = ej
	el = ei
	em = ec
cU:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(f == 27) != 0 {
		goto cV
	}
k:
	nu = m.G1
	if nu == 0 {
		goto cW
	}
l:
	nw = m.G1
	if nw == 0 {
		goto cX
	}
cY:
	B = P
	C = Q
b:
	nx = m.G1
	if nx == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 60
	im = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(K)))
	io = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(K)+20))
	is = *(*int32)(unsafe.Add(a, uint32(K)+24))
	it = *(*int32)(unsafe.Add(a, uint32(K)+28))
	nH = *(*int64)(unsafe.Add(a, uint32(K)+32))
	iu = *(*int32)(unsafe.Add(a, uint32(K)+40))
	nI = *(*int64)(unsafe.Add(a, uint32(K)+44))
	iv = *(*int32)(unsafe.Add(a, uint32(K)+52))
	iw = *(*int32)(unsafe.Add(a, uint32(K)+56))
	ix = *(*int32)(unsafe.Add(a, uint32(K)+4))
	H = in
	aq = ix
	be = io
	bE = ip
	aJ = ir
	ew = iq
	ex = is
	c6 = it
	ey = iu
	x = iv
	y = iw
	G = nI
	D = nH
	goto p
a:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = t
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(R)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(R)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = s
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 60
	m.StepsLeft = b
	return 0
q:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	f = iE
	goto r
s:
	iG = m.G0
	ez = iG + -64
	m.G0 = ez
	c7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	eA = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eA
	bF = base.B2i32(c7 < 5)
	c8 = eA
	w = c7
	c = ez
	goto t
u:
	if bF != 0 {
		aK = bF
		ak = c8
		z = c6
		goto y
	}
	if 99 < uint32(w) {
		goto c0
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	iI = *(*int32)(unsafe.Add(a, uint32(eB)+60))
	eC = 8
	eD = w - eC
	if uint32(w) <= uint32(eC) {
		goto c1
	}
	eE = eD * eD * 39
c2:
	bG = eB
	bH = iI
	bI = eE
	goto v
c0:
	B = 15
	C = c
	goto b
c1:
	eE = 1
	goto c2
w:
	m.StepsLeft = b - 1
	iK = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, bG, bI)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		h = H
		i = aq
		j = be
		k = bG
		l = aJ
		n = bH
		o = w
		p = bI
		q = c
		r = x
		s = y
		u = G
		v = D
		t = 0
		goto a
	}
	eG = iK
	goto x
z:
	if be != 0 {
		dz = H
		ge = aq
		gf = be
		gg = aK
		gh = aJ
		gi = ak
		gj = w
		gk = z
		gl = x
		gm = y
		h5 = G
		h6 = D
		goto a5
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+50)))
	aw = iN
	goto A
B:
	eH = iO
	goto C
D:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 1) != 0 {
		goto c3
	}
	bf = aJ
c4:
	iS = m.G1
	if iS == 0 {
		goto c5
	}
	bg = aq
	bJ = aK
	aL = bf
c6:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 2) != 0 {
		goto c7
	}
	bK = bJ
c8:
	i1 = m.G1
	if i1 == 0 {
		goto c9
	}
	bL = H
	da = bg
	bM = bK
da:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(f == 3) != 0 {
		goto db
	}
	eP = bL
dc:
	i7 = m.G1
	if i7 == 0 {
		B = aL
		C = c
		goto b
	}
	eQ = eP
	eR = da
	bN = bM
dd:
	i8 = m.G1
	if i8 == 0 {
		goto de
	}
	bO = eQ
	db = eR
	dc = bN
	dd = aL
df:
	i9 = m.G1
	if i9 == 0 {
		goto dg
	}
	eV = aw
dh:
	d = bO
	E = db
	eW = eV
	de = dc
	bP = dd
	goto E
c3:
	m.StepsLeft = b - 1
	iQ = Fn1909(m, H, aq)
	a = m.M
	b = m.StepsLeft
	eI = 1
	iR = m.G1
	if iR == eI {
		h = H
		i = aq
		j = aw
		k = aK
		l = aJ
		n = ak
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = eI
		goto a
	}
	bf = iQ
	goto c4
c5:
	switch bf {
	case 0:
		bO = H
		db = aq
		dc = aK
		dd = bf
		goto df
	default:
		B = bf
		C = c
		goto b
	case 5:
	}
	c9 = -1
	iT = *(*int32)(unsafe.Add(a, uint32(H)+32))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	if iU == 0 {
		B = c9
		C = c
		goto b
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+43)))
	if iV != 0 {
		B = c9
		C = c
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(eJ)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	bg = iX
	bJ = eJ
	aL = c9
	goto c6
c7:
	eK = 2
	eL = 1
	m.StepsLeft = b - 1
	iZ = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, bJ, eK, eL, 6)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == eL {
		h = H
		i = bg
		j = aw
		k = bJ
		l = aL
		n = ak
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = eK
		goto a
	}
	bK = iZ
	goto c8
c9:
	if bK != 0 {
		eQ = H
		eR = bg
		bN = bK
		goto dd
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+43)))
	if eM != 0 {
		B = aL
		C = c
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(eN)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+56))
	bL = i3
	da = eM
	bM = eN
	goto da
db:
	eO = 1
	m.StepsLeft = b - 1
	i5 = m.T0[bL].(func(*base.Module, int32, int32, int32, int32) int32)(m, bM, 2, eO, 5)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == eO {
		h = bL
		i = da
		j = aw
		k = bM
		l = aL
		n = ak
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = 3
		goto a
	}
	eP = i5
	goto dc
de:
	if bN == 5 {
		goto di
	}
	eS = bN
dj:
	B = eS
	C = c
	goto b
di:
	eS = 261
	goto dj
dg:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+50)))
	eU = base.B2i32(eT == 0)
	if eT == 0 {
		A = bO
		fS = db
		fT = eU
		fU = dc
		ds = dd
		aA = ak
		fV = w
		aB = z
		aC = x
		aD = y
		bc = G
		bd = D
		goto aG
	}
	eV = eU
	goto dh
F:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	bQ = jb
	goto G
H:
	if bQ != 0 {
		df = bQ
		dg = de
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(eX)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+56))
	bR = je
	bS = eX
	goto I
J:
	eY = 1
	m.StepsLeft = b - 1
	jg = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, bS, 3, eY, 6)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == eY {
		h = d
		i = E
		j = bR
		k = bS
		l = bP
		n = ak
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = 4
		goto a
	}
	al = jg
	goto K
L:
	jj = base.B2i32(al == 0)
	if al == 0 {
		df = jj
		dg = al
		goto h
	}
	jk = base.B2i32(al == 5)
	if al == 5 {
		goto dk
	}
	eZ = al
dl:
	g = d
	O = E
	an = jk
	ag = al
	P = eZ
	ah = ak
	ai = w
	aj = z
	Q = c
	W = x
	ao = y
	Y = G
	Z = D
	goto d
dk:
	eZ = -1
	goto dl
M:
	jm = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(jm)
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(e0)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+52))
	bT = jo
	aM = e0
	aN = c + 12
	goto N
O:
	e1 = 0
	m.StepsLeft = b - 1
	jq = m.T0[bT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aM, e1, 32768, e1, aN)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		h = d
		i = E
		j = bT
		k = aM
		l = bP
		n = aN
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = 5
		goto a
	}
	aO = jq
	goto P
Q:
	e2 = base.B2i32(aO != 8)
	if e2 != 0 {
		bU = base.B2i32(aO != 1288)
		goto R
	}
	g = d
	O = E
	an = e2
	ag = aM
	P = -1
	ah = aN
	ai = w
	aj = z
	Q = c
	W = x
	ao = y
	Y = G
	Z = D
	goto d
S:
	if bU != 0 {
		b4 = bU
		b5 = aM
		bp = aO
		b6 = aN
		b7 = w
		b8 = z
		b9 = x
		ca = y
		c3 = G
		c4 = D
		goto aE
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(ju)))
	nJ = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(aP)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = nO
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(e3)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+24))
	bh = jw
	ax = e3
	ay = c + 56
	goto T
U:
	m.StepsLeft = b - 1
	jy = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = d
		i = E
		j = bh
		k = ax
		l = aO
		n = ay
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = 6
		goto a
	}
	bi = jy
	goto V
W:
	if bi != 0 {
		g = d
		O = E
		an = bh
		ag = ax
		P = bi
		ah = ay
		ai = w
		aj = z
		Q = c
		W = x
		ao = y
		Y = G
		Z = D
		goto d
	}
	nP = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if !(nP <= 31) {
		e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		jB = *(*int32)(unsafe.Add(a, uint32(e4)))
		jC = *(*int32)(unsafe.Add(a, uint32(jB)+8))
		bj = jC
		az = e4
		ar = c + 16
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	bV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bV != 0 {
		goto dm
	}
	dh = 0
dn:
	if bV != 0 {
		g = d
		O = E
		an = bV
		ag = ax
		P = dh
		ah = ay
		ai = w
		aj = z
		Q = c
		W = x
		ao = y
		Y = G
		Z = D
		goto d
	}
	dZ = d
	d0 = E
	d1 = bV
	d2 = ax
	d3 = dh
	d4 = ay
	d5 = w
	d6 = z
	d7 = x
	d8 = y
	eu = G
	ev = D
	goto j
dm:
	dh = -1
	goto dn
Y:
	m.StepsLeft = b - 1
	jE = m.T0[bj].(func(*base.Module, int32, int32, int32, int64) int32)(m, az, ar, 32, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		h = d
		i = E
		j = bj
		k = az
		l = bi
		n = ar
		o = w
		p = z
		q = c
		r = x
		s = y
		u = G
		v = D
		t = 7
		goto a
	}
	bW = jE
	goto Z
aa:
	if bW != 0 {
		g = d
		O = E
		an = bj
		ag = az
		P = bW
		ah = ar
		ai = w
		aj = z
		Q = c
		W = x
		ao = y
		Y = G
		Z = D
		goto d
	}
	e5 = -1
	hX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	hY = *(*int64)(unsafe.Add(a, uint32(d)+84))
	jH = base.B2i32(hX != hY)
	if hX != hY {
		g = d
		O = E
		an = jH
		ag = az
		P = e5
		ah = ar
		ai = w
		aj = z
		Q = c
		W = x
		ao = y
		Y = G
		Z = D
		goto d
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e6 = jI + 24
	aQ = e6
	di = e5
	X = base.I64_extend_i32_s(e6)
	goto ab
ac:
	dj = 0
	jK = m.G1
	if jK == 2 {
		goto do
	}
	en = X
	e7 = dj
	e8 = dj
dp:
	jR = m.G1
	if jR == 2 {
		goto dq
	}
	dl = dj
dr:
	jY = m.G1
	if jY == 0 {
		goto ds
	}
	bk = e7
	bX = e8
dt:
	j0 = m.G1
	if bk != 0 {
		goto du
	}
	e9 = 1
dv:
	if e9 != 0 {
		goto dw
	}
	fc = bk
dx:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(dl == 1) != 0 {
		goto dy
	}
	fe = bX
dz:
	ff = fe
dA:
	j8 = m.G1
	if j8 == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ki = m.G1
	if ki == 1 {
		h = d
		i = E
		j = aQ
		k = az
		l = di
		n = ar
		o = w
		p = z
		q = c
		r = x
		s = y
		u = X
		v = D
		t = 8
		goto a
	}
	F = fi
	goto ad
do:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 16
	jO = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(jO)))
	nQ = *(*int64)(unsafe.Add(a, uint32(dk)))
	jP = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	jQ = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	en = nQ
	e7 = jQ
	e8 = jP
	goto dp
n:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = fh
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int64)(unsafe.Add(a, uint32(dn))) = en
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bX
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 16
	fi = 0
	goto m
dq:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	dl = jX
	goto dr
ds:
	jZ = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = jZ
	bX = 0
	goto dt
du:
	e9 = j0
	goto dv
dw:
	j1 = m.G1
	fa = 0
	if base.B2i32(j1 == fa)|base.B2i32(dl == fa) != 0 {
		goto dC
	}
	dm = bk
dD:
	j4 = m.G1
	if dm != 0 {
		goto dE
	}
	fb = 1
dF:
	if fb == 0 {
		ff = bX
		goto dA
	}
	fc = dm
	goto dx
dC:
	m.StepsLeft = b - 1
	j2 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		fg = bk
		fh = 0
		goto n
	}
	dm = j2
	goto dD
dE:
	fb = j4
	goto dF
dy:
	m.StepsLeft = b - 1
	j6 = Fn1588(m, en)
	a = m.M
	b = m.StepsLeft
	fd = 1
	j7 = m.G1
	if j7 == fd {
		fg = fc
		fh = fd
		goto n
	}
	fe = j6
	goto dz
dB:
	fi = ff
	goto m
ae:
	if F != 0 {
		kk = *(*int32)(unsafe.Add(a, uint32(d)+80))
		kl = *(*int32)(unsafe.Add(a, uint32(d)+76))
		nR = *(*int64)(unsafe.Add(a, uint32(c)+56))
		nS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+68)))
		km = *(*int32)(unsafe.Add(a, uint32(d)+36))
		hZ = nS*base.I64_extend_i32_u(km+24) + 32
		do = 0
		bY = base.B2i32(nR < hZ+X)
		aR = kl
		aS = kk
		eo = hZ
		goto af
	}
	g = d
	O = E
	an = aQ
	ag = F
	P = 7
	ah = ar
	ai = w
	aj = z
	Q = c
	W = x
	ao = y
	Y = X
	Z = D
	goto d
ag:
	if bY != 0 {
		aV = do
		aW = bY
		aX = w
		aY = z
		bb = eo
		goto f
	}
	aT = F + 24
	goto ah
aj:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(fl)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+8))
	bl = kq
	bm = fl
	goto ak
al:
	m.StepsLeft = b - 1
	ks = m.T0[bl].(func(*base.Module, int32, int32, int32, int64) int32)(m, bm, F, aQ, av)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		h = d
		i = E
		j = aQ
		k = F
		l = dp
		n = bl
		o = bm
		p = aT
		q = c
		r = aR
		s = aS
		u = X
		v = av
		t = 9
		goto a
	}
	bn = ks
	goto am
an:
	if bn != 0 {
		aV = bn
		aW = bl
		aX = bm
		aY = aT
		bb = av
		goto f
	}
	bZ = c + 8
	bo = 0
	nT = *(*int64)(unsafe.Add(a, uint32(d)+84))
	nU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if nT != nU {
		aU = bo
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	fn = 16711935
	fo = base.I32_rotr(fm&fn, int32(8)) | base.I32_rotr(fm, int32(24))&fn
	if fo == 0 {
		aU = bo
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if fp == 0 {
		aU = bo
		goto e
	}
	fq = d + 76
	fr = *(*int32)(unsafe.Add(a, uint32(d)+80))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	if fs != 0 {
		goto dG
	}
	kw = *(*int32)(unsafe.Add(a, uint32(F)))
	kx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fx = kw
	fy = kx
dH:
	fz = fx + (fr + kv)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fz
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = fy + fr + fz
	m.StepsLeft = b - 1
	Fn1912(m, base.B2i32(fs == 0), aT, fp, fq, fq)
	a = m.M
	b = m.StepsLeft
	ky = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fB = 16711935
	if ky != base.I32_rotr(fA&fB, int32(8))|base.I32_rotr(fA, int32(24))&fB {
		aU = bo
		goto e
	}
	kz = *(*int32)(unsafe.Add(a, uint32(d)+80))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fD = 16711935
	if kz != base.I32_rotr(fC&fD, int32(8))|base.I32_rotr(fC, int32(24))&fD {
		aU = bo
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fo
	fE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fF = 16711935
	*(*int32)(unsafe.Add(a, uint32(c+4))) = base.I32_rotr(fE&fF, int32(8)) | base.I32_rotr(fE, int32(24))&fF
	aU = 1
e:
	fG = 0
	fH = base.B2i32(aU == fG)
	if fH == fG {
		goto dI
	}
	fL = fH
	h1 = av
dJ:
	fM = fL
	fN = bZ
	h2 = h1
	goto ao
dG:
	ft = *(*int32)(unsafe.Add(a, uint32(F)))
	b0 = 16711935
	fu = 8
	fv = 24
	fw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fx = base.I32_rotr(ft&b0, fu) | base.I32_rotr(ft, fv)&b0
	fy = base.I32_rotr(fw&b0, fu) | base.I32_rotr(fw, fv)&b0
	goto dH
dI:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = 0
	fJ = base.B2i32(kA == fI)
	if fJ == fI {
		goto dK
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c2 = X + av
	fK = base.B2i32(c2+X <= h0)
	if c2+X <= h0 {
		dp = bn
		fj = fK
		fk = bZ
		av = c2
		goto ai
	}
	fL = fK
	h1 = c2
	goto dJ
dK:
	aV = -1
	aW = fJ
	aX = bZ
	aY = aT
	bb = av
	goto f
ap:
	fO = bn
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aR
	kD = *(*int32)(unsafe.Add(a, _consts[32]))
	b1 = base.B2i32(kD == 0)
	goto as
at:
	if b1 != 0 {
		fR = b1
		dr = aX
		goto az
	}
	kF = *(*int32)(unsafe.Add(a, _consts[33]))
	b2 = kF
	goto au
av:
	m.StepsLeft = b - 1
	kH = m.T0[b2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		h = d
		i = E
		j = b2
		k = F
		l = aV
		n = aW
		o = aX
		p = aY
		q = c
		r = aR
		s = aS
		u = X
		v = bb
		t = 10
		goto a
	}
	dq = kH
	goto aw
ax:
	kK = 18703064
	kL = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = kL - dq
	kM = 18703100
	kN = *(*int32)(unsafe.Add(a, _consts[35]))
	fP = kN - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = fP
	fQ = fP
	goto ay
aA:
	kP = *(*int32)(unsafe.Add(a, _consts[36]))
	b3 = kP
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		h = d
		i = E
		j = b3
		k = F
		l = aV
		n = aW
		o = dr
		p = aY
		q = c
		r = aR
		s = aS
		u = X
		v = bb
		t = 11
		goto a
	}
	goto aD
aF:
	if bp != 0 {
		g = d
		O = E
		an = b4
		ag = b5
		P = bp
		ah = b6
		ai = b7
		aj = b8
		Q = c
		W = b9
		ao = ca
		Y = c3
		Z = c4
		goto d
	}
	dZ = d
	d0 = E
	d1 = b4
	d2 = b5
	d3 = bp
	d4 = b6
	d5 = b7
	d6 = b8
	d7 = b9
	d8 = ca
	eu = c3
	ev = c4
	goto j
aH:
	kU = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(kU)))
	fW = dt + 96
	cb = *(*int32)(unsafe.Add(a, uint32(dt)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(A)+68))
	fY = base.B2i32(cb != fX)
	if cb != fX {
		e = A
		dA = fY
		dB = cb
		L = fW
		dC = ds
		dD = aA
		dE = dt
		dF = aB
		dG = aC
		dH = aD
		S = bc
		T = bd
		goto i
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+43)))
	du = fY
	aZ = cb
	bq = fW
	cc = 0
	cd = kV
	goto aI
aJ:
	if cd != 0 {
		f3 = du
		aE = cc
		cg = cd
		goto aP
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(fZ)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+56))
	ce = kY
	cf = fZ
	goto aK
aL:
	f0 = 1
	m.StepsLeft = b - 1
	k0 = m.T0[ce].(func(*base.Module, int32, int32, int32, int32) int32)(m, cf, 3, f0, 6)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == f0 {
		h = A
		i = ce
		j = aZ
		k = bq
		l = cc
		n = aA
		o = cf
		p = aB
		q = c
		r = aC
		s = aD
		u = bc
		v = bd
		t = 12
		goto a
	}
	f1 = k0
	goto aM
aN:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+43)))
	f2 = k3
	goto aO
aQ:
	ch = f3
	goto aR
aS:
	if ch != 0 {
		dv = ch
		ck = cg
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(f4)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+60))
	ci = k7
	cj = f4
	goto aT
aU:
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, cj)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		h = A
		i = ci
		j = aZ
		k = bq
		l = aE
		n = aA
		o = cj
		p = aB
		q = c
		r = aC
		s = aD
		u = bc
		v = bd
		t = 13
		goto a
	}
	goto aV
aX:
	switch aE {
	case 0:
	default:
		B = aE
		C = c
		goto b
	case 5:
		e = A
		dA = dv
		dB = aZ
		L = bq
		dC = aE
		dD = aA
		dE = ck
		dF = aB
		dG = aC
		dH = aD
		S = bc
		T = bd
		goto i
	}
	nV = *(*int64)(unsafe.Add(a, uint32(A)+52))
	lb = *(*int32)(unsafe.Add(a, uint32(A)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(lb)))
	nW = *(*int64)(unsafe.Add(a, uint32(aF)))
	h3 = nV ^ nW
	nX = *(*int64)(unsafe.Add(a, uint32(A+76)))
	nY = *(*int64)(unsafe.Add(a, uint32(aF+24)))
	nZ = *(*int64)(unsafe.Add(a, uint32(A+68)))
	n0 = *(*int64)(unsafe.Add(a, uint32(aF+16)))
	n1 = *(*int64)(unsafe.Add(a, uint32(A+60)))
	n2 = *(*int64)(unsafe.Add(a, uint32(aF+8)))
	h4 = nX ^ nY | (nZ ^ n0) | (h3 | (n1 ^ n2))
	n3 = *(*int64)(unsafe.Add(a, uint32(A+92)))
	n4 = *(*int64)(unsafe.Add(a, uint32(aF+40)))
	n5 = *(*int64)(unsafe.Add(a, uint32(A+84)))
	n6 = *(*int64)(unsafe.Add(a, uint32(aF+32)))
	cl = base.B2i32(h4|(n3^n4|(n5^n6)) == 0)
	dw = aF
	ep = h3
	eq = h4
	goto aY
aZ:
	if cl != 0 {
		dy = A
		ga = cl
		gb = dw
		gc = aE
		goto a3
	}
	f5 = -1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+43)))
	if f6 != 0 {
		B = f5
		C = c
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(f7)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+56))
	cm = le
	dx = f6
	cn = f7
	co = f5
	goto a0
a1:
	f8 = 1
	m.StepsLeft = b - 1
	lg = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, cn, 3, f8, 5)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == f8 {
		h = cm
		i = dx
		j = aZ
		k = cn
		l = co
		n = aA
		o = ck
		p = aB
		q = c
		r = aC
		s = aD
		u = ep
		v = eq
		t = 14
		goto a
	}
	f9 = lg
	goto a2
a4:
	gd = 0
	*(*uint16)(unsafe.Add(a, uint32(dy)+40)) = uint16(gd)
	B = gd
	C = c
	goto b
a6:
	ll = *(*int32)(unsafe.Add(a, uint32(dz)+32))
	gn = *(*int32)(unsafe.Add(a, uint32(ll)))
	gp = gn
	gq = gn + 96
	goto a7
a8:
	dI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	ln = base.B2i32(uint32(dI) <= uint32(a0))
	if uint32(dI) <= uint32(a0) {
		goto dL
	}
	dJ = 0
dM:
	dK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dL = base.B2i32(uint32(dK) < uint32(dJ)) | base.B2i32(uint32(a0) < uint32(dK))
	if dL != 0 {
		goto dN
	}
	dM = dK
dO:
	dN = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gr = base.B2i32(uint32(dN) < uint32(dM)) | base.B2i32(uint32(a0) < uint32(dN))
	if gr != 0 {
		goto dP
	}
	dO = dN
dQ:
	dP = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gs = base.B2i32(uint32(dP) < uint32(dO))
	gt = gs | base.B2i32(uint32(a0) < uint32(dP))
	if gt != 0 {
		goto dR
	}
	gu = dP
dS:
	if dL != 0 {
		goto dT
	}
	dQ = 2
dU:
	if gr != 0 {
		goto dV
	}
	gv = 3
dW:
	if gt != 0 {
		goto dX
	}
	gw = 4
dY:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	cp = lo & 2
	N = gw
	a1 = dL
	a2 = dQ
	aa = a0
	U = gu
	br = gs
	I = L + 4
	goto a9
dL:
	dJ = dI
	goto dM
dN:
	dM = dJ
	goto dO
dP:
	dO = dM
	goto dQ
dR:
	gu = dO
	goto dS
dT:
	dQ = ln
	goto dU
dV:
	gv = dQ
	goto dW
dX:
	gw = gv
	goto dY
ba:
	if cp == 0 {
		goto dZ
	}
	if N != 0 {
		cG = cp
		af = N
		aG = L
		as = a1
		bx = a2
		am = U
		at = br
		goto g
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	cq = base.B2i32(lr == 2)
	goto bb
dZ:
	gx = base.B2i32(uint32(U) < uint32(aa))
	if N != 0 {
		goto d0
	}
	gy = 1
d1:
	if gy == 0 {
		cG = gx
		af = N
		aG = L
		as = a1
		bx = a2
		am = U
		at = br
		goto g
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	lq = base.B2i32(gz == 0)
	if gz == 0 {
		gE = lq
		J = L
		goto bi
	}
	V = 1
	ac = L
	ad = a1
	ae = a2
	ab = 4
	goto c
d0:
	gy = gx
	goto d1
bc:
	if cq != 0 {
		gB = cq
		gC = L
		goto bg
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(gA)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+60))
	cr = lu
	cs = gA
	goto bd
be:
	m.StepsLeft = b - 1
	m.T0[cr].(func(*base.Module, int32))(m, cs)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		h = e
		i = cr
		j = N
		k = cs
		l = a1
		n = a2
		o = aa
		p = U
		q = c
		r = br
		s = I
		u = S
		v = T
		t = 15
		goto a
	}
	goto bf
bh:
	n7 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(ly)))
	n8 = *(*int64)(unsafe.Add(a, uint32(a3)))
	n9 = *(*int64)(unsafe.Add(a, uint32(e+92)))
	oa = *(*int64)(unsafe.Add(a, uint32(a3+40)))
	ob = *(*int64)(unsafe.Add(a, uint32(e+84)))
	oc = *(*int64)(unsafe.Add(a, uint32(a3+32)))
	od = *(*int64)(unsafe.Add(a, uint32(e+76)))
	oe = *(*int64)(unsafe.Add(a, uint32(a3+24)))
	of = *(*int64)(unsafe.Add(a, uint32(e+68)))
	og = *(*int64)(unsafe.Add(a, uint32(a3+16)))
	oh = *(*int64)(unsafe.Add(a, uint32(e+60)))
	oi = *(*int64)(unsafe.Add(a, uint32(a3+8)))
	if n9^oa|(ob^oc)|(od^oe|(of^og)|(n7^n8|(oh^oi))) == 0 {
		goto d2
	}
	gD = -1
d3:
	B = gD
	C = c
	goto b
d2:
	gD = 1288
	goto d3
bj:
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(gF)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+56))
	ct = 1
	cu = gF
	bs = lB
	cv = 4
	goto bk
bl:
	gG = 1
	m.StepsLeft = b - 1
	lD = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, cu, 4, gG, 10)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == gG {
		h = e
		i = ct
		j = N
		k = J
		l = cu
		n = bs
		o = aa
		p = U
		q = c
		r = cv
		s = I
		u = S
		v = T
		t = 16
		goto a
	}
	a4 = lD
	goto bm
bn:
	switch a4 {
	case 0:
		V = ct
		ac = J
		ad = a4
		ae = bs
		ab = cv
		goto c
	default:
		B = a4
		C = c
		goto b
	case 5:
	}
	gH = 2
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	gI = 0
	gJ = base.B2i32(lG == gI)
	if gJ != gI {
		gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
		lH = *(*int32)(unsafe.Add(a, uint32(gK)))
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+56))
		cw = gH
		cx = gK
		bt = lI
		cy = 5
		goto bo
	}
	V = gH
	ac = J
	ad = a4
	ae = gJ
	ab = 5
	goto c
bp:
	gL = 1
	m.StepsLeft = b - 1
	lK = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, cx, 5, gL, 10)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == gL {
		h = e
		i = cw
		j = N
		k = J
		l = cx
		n = bt
		o = aa
		p = U
		q = c
		r = cy
		s = I
		u = S
		v = T
		t = 17
		goto a
	}
	a5 = lK
	goto bq
br:
	switch a5 {
	case 0:
		V = cw
		ac = J
		ad = a5
		ae = bt
		ab = cy
		goto c
	default:
		B = a5
		C = c
		goto b
	case 5:
	}
	gM = 3
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	gN = 0
	gO = base.B2i32(lN == gN)
	if gO != gN {
		gP = *(*int32)(unsafe.Add(a, uint32(e)+4))
		lO = *(*int32)(unsafe.Add(a, uint32(gP)))
		lP = *(*int32)(unsafe.Add(a, uint32(lO)+56))
		cz = gM
		cA = gP
		bu = lP
		cB = 6
		goto bs
	}
	V = gM
	ac = J
	ad = a5
	ae = gO
	ab = 6
	goto c
bt:
	gQ = 1
	m.StepsLeft = b - 1
	lR = m.T0[bu].(func(*base.Module, int32, int32, int32, int32) int32)(m, cA, 6, gQ, 10)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == gQ {
		h = e
		i = cz
		j = N
		k = J
		l = cA
		n = bu
		o = aa
		p = U
		q = c
		r = cB
		s = I
		u = S
		v = T
		t = 18
		goto a
	}
	a6 = lR
	goto bu
bv:
	switch a6 {
	case 0:
		V = cz
		ac = J
		ad = a6
		ae = bu
		ab = cB
		goto c
	default:
		B = a6
		C = c
		goto b
	case 5:
	}
	gR = 4
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	gS = 0
	gT = base.B2i32(lU == gS)
	if gT != gS {
		gU = *(*int32)(unsafe.Add(a, uint32(e)+4))
		lV = *(*int32)(unsafe.Add(a, uint32(gU)))
		lW = *(*int32)(unsafe.Add(a, uint32(lV)+56))
		bv = gR
		cC = gU
		a7 = lW
		bw = 7
		goto bw
	}
	V = gR
	ac = J
	ad = a6
	ae = gT
	ab = 7
	goto c
bx:
	gV = 1
	m.StepsLeft = b - 1
	lY = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, cC, 7, gV, 10)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == gV {
		h = e
		i = bv
		j = N
		k = J
		l = cC
		n = a7
		o = aa
		p = U
		q = c
		r = bw
		s = I
		u = S
		v = T
		t = 19
		goto a
	}
	a8 = lY
	goto by
bz:
	switch a8 {
	case 0:
		V = bv
		ac = J
		ad = a8
		ae = a7
		ab = bw
		goto c
	default:
		B = a8
		C = c
		goto b
	case 5:
	}
	if N != 0 {
		cG = bv
		af = N
		aG = J
		as = a8
		bx = a7
		am = U
		at = bw
		goto g
	}
	B = -1
	C = c
	goto b
bA:
	*(*int32)(unsafe.Add(a, uint32(I+V<<2))) = aa
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	cD = l6
	goto bB
bC:
	if cD != 0 {
		gZ = cD
		g0 = ae
		goto bG
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(gW)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+56))
	cE = gW
	cF = l9
	goto bD
bE:
	gX = 1
	m.StepsLeft = b - 1
	mb = m.T0[cF].(func(*base.Module, int32, int32, int32, int32) int32)(m, cE, ab, gX, 9)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == gX {
		h = e
		i = V
		j = cE
		k = ac
		l = ad
		n = cF
		o = aa
		p = U
		q = c
		r = ab
		s = I
		u = S
		v = T
		t = 20
		goto a
	}
	gY = mb
	goto bF
bH:
	g1 = V
	g2 = aa
	goto bI
bJ:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	au = af + 3
	cH = mf
	goto bK
bL:
	if cH != 0 {
		dR = bx
		bz = cH
		goto bR
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(g3)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+56))
	by = mi
	cI = g3
	goto bM
bN:
	g4 = 1
	m.StepsLeft = b - 1
	mk = m.T0[by].(func(*base.Module, int32, int32, int32, int32) int32)(m, cI, au, g4, 6)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == g4 {
		h = e
		i = au
		j = af
		k = aG
		l = as
		n = by
		o = cI
		p = am
		q = c
		r = at
		s = I
		u = S
		v = T
		t = 21
		goto a
	}
	cJ = mk
	goto bO
bP:
	if cJ != 0 {
		hh = e
		hi = au
		hj = af
		hk = aG
		hl = as
		hm = by
		cQ = cJ
		hn = am
		ho = at
		hp = I
		ig = S
		ih = T
		goto b9
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	g5 = mn
	goto bQ
bS:
	mp = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = mp + 1
	cK = base.B2i32(bz&255 == 2)
	goto bT
bU:
	if cK != 0 {
		g7 = cK
		dS = dR
		goto bY
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(g6)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+60))
	cL = g6
	cM = ms
	goto bV
bW:
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32))(m, cL)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		h = e
		i = au
		j = af
		k = cL
		l = as
		n = cM
		o = bz
		p = am
		q = c
		r = at
		s = I
		u = S
		v = T
		t = 22
		goto a
	}
	goto bX
bZ:
	mw = *(*int32)(unsafe.Add(a, uint32(I+af<<2)))
	dT = base.B2i32(am != mw)
	goto b0
b1:
	if dT == 0 {
		goto d4
	}
	g8 = dS
	ib = S
	ic = T
d5:
	g9 = -1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if ha != 0 {
		B = g9
		C = c
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(hb)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+56))
	cN = mB
	dV = ha
	cO = hb
	cP = g9
	dW = g8
	es = ib
	et = ic
	goto b2
d4:
	oj = *(*int64)(unsafe.Add(a, uint32(e)+52))
	my = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(my)))
	ok = *(*int64)(unsafe.Add(a, uint32(a9)))
	er = oj ^ ok
	ol = *(*int64)(unsafe.Add(a, uint32(e+76)))
	om = *(*int64)(unsafe.Add(a, uint32(a9+24)))
	on = *(*int64)(unsafe.Add(a, uint32(e+68)))
	oo = *(*int64)(unsafe.Add(a, uint32(a9+16)))
	op = *(*int64)(unsafe.Add(a, uint32(e+60)))
	oq = *(*int64)(unsafe.Add(a, uint32(a9+8)))
	c5 = ol ^ om | (on ^ oo) | (er | (op ^ oq))
	h7 = *(*int64)(unsafe.Add(a, uint32(e+92)))
	h8 = *(*int64)(unsafe.Add(a, uint32(a9+40)))
	dU = e + 84
	h9 = *(*int64)(unsafe.Add(a, uint32(dU)))
	ia = *(*int64)(unsafe.Add(a, uint32(a9+32)))
	mz = base.B2i32(c5|(h7^h8|(h9^ia)) == 0)
	if c5|(h7^h8|(h9^ia)) == 0 {
		dX = e
		dY = af
		he = mz
		hf = as
		hg = dU
		id = er
		ie = c5
		goto b5
	}
	g8 = dU
	ib = er
	ic = c5
	goto d5
b3:
	hc = 1
	m.StepsLeft = b - 1
	mD = m.T0[cN].(func(*base.Module, int32, int32, int32, int32) int32)(m, cO, au, hc, 5)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == hc {
		h = cN
		i = au
		j = dV
		k = cO
		l = cP
		n = dW
		o = bz
		p = am
		q = c
		r = at
		s = I
		u = es
		v = et
		t = 23
		goto a
	}
	hd = mD
	goto b4
b6:
	*(*uint16)(unsafe.Add(a, uint32(dX)+40)) = uint16(dY)
	goto b7
b8:
	B = 0
	C = c
	goto b
ca:
	if cQ&255 == 5 {
		goto d6
	}
	hq = cQ
d7:
	B = hq
	C = c
	goto b
d6:
	hq = -1
	goto d7
cb:
	hr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cR = base.B2i32(hr <= 0)
	d9 = hr
	goto cc
cd:
	if cR != 0 {
		hK = cR
		hL = ag
		ec = ah
		ed = ai
		ee = aj
		ef = d9
		goto cA
	}
	mL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hs = 0
	ht = hs
	hu = hs
	hv = mL
	goto ce
cg:
	hy = *(*int32)(unsafe.Add(a, uint32(aH+ba)))
	cS = base.B2i32(hy == 0)
	aI = hy
	goto ch
ci:
	if cS != 0 {
		hE = cS
		cW = ba
		bC = bB
		goto cx
	}
	mO = *(*int32)(unsafe.Add(a, _consts[32]))
	cT = base.B2i32(mO == 0)
	goto cj
ck:
	if cT != 0 {
		hB = cT
		eb = ba
		goto cq
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[33]))
	cU = mQ
	goto cl
cm:
	m.StepsLeft = b - 1
	mS = m.T0[cU].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		h = g
		i = O
		j = bA
		k = aH
		l = P
		n = cU
		o = ba
		p = aI
		q = Q
		r = W
		s = bB
		u = Y
		v = Z
		t = 24
		goto a
	}
	ea = mS
	goto cn
co:
	mV = 18703064
	mW = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = mW - ea
	mX = 18703100
	mY = *(*int32)(unsafe.Add(a, _consts[35]))
	hz = mY - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = hz
	hA = hz
	goto cp
cr:
	m0 = *(*int32)(unsafe.Add(a, _consts[36]))
	cV = m0
	goto cs
ct:
	m.StepsLeft = b - 1
	m.T0[cV].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		h = g
		i = O
		j = bA
		k = aH
		l = P
		n = cV
		o = eb
		p = aI
		q = Q
		r = W
		s = bB
		u = Y
		v = Z
		t = 25
		goto a
	}
	goto cu
cv:
	m4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hC = m5
	hD = m4
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(aH+cW))) = 0
	hF = aH + 4
	cX = bA + 1
	hG = base.B2i32(cX < bC)
	if cX < bC {
		bA = cX
		aH = hF
		hw = hG
		ba = cW
		hx = aI
		bB = bC
		goto cf
	}
	hH = cX
	hI = hF
	hJ = hG
	goto cz
cB:
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(hM)
	m8 = int32(*(*int16)(unsafe.Add(a, uint32(g)+40)))
	eg = base.B2i32(m8 < hM)
	goto cC
cD:
	if eg != 0 {
		goto l
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	cY = base.B2i32(nb == 0)
	bD = na
	goto cE
cF:
	if cY != 0 {
		hT = cY
		ei = bD
		goto cQ
	}
	cZ = bD & 255
	goto cG
cH:
	if cZ != 0 {
		hR = cZ
		hS = bD
		goto cN
	}
	hN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(hN)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+56))
	c0 = nf
	c1 = hN
	goto cI
cJ:
	hO = 1
	m.StepsLeft = b - 1
	nh = m.T0[c0].(func(*base.Module, int32, int32, int32, int32) int32)(m, c1, 0, hO, 9)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == hO {
		h = g
		i = O
		j = c0
		k = c1
		l = P
		n = ec
		o = ed
		p = ee
		q = Q
		r = W
		s = ef
		u = Y
		v = Z
		t = 26
		goto a
	}
	hP = nh
	goto cK
cL:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	hQ = nk
	goto cM
cO:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = eh
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(eh)
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(eh)
	goto cP
cR:
	ej = hT
	goto cS
cT:
	if ej != 0 {
		goto k
	}
	no = int32(*(*int16)(unsafe.Add(a, uint32(g)+40)))
	hU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	np = *(*int32)(unsafe.Add(a, uint32(hU)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+56))
	ek = nq
	el = hU
	em = no + 3
	goto cU
cV:
	hV = 1
	m.StepsLeft = b - 1
	ns = m.T0[ek].(func(*base.Module, int32, int32, int32, int32) int32)(m, el, em, hV, 5)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == hV {
		h = g
		i = O
		j = ek
		k = el
		l = P
		n = em
		o = ed
		p = ee
		q = Q
		r = W
		s = ef
		u = Y
		v = Z
		t = 27
		goto a
	}
	goto k
cW:
	nv = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(nv)
	goto l
cX:
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto cY
cZ:
	m.G0 = C - -64
	m.StepsLeft = b
	return B
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, is, it, iu, iv, iw, f, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, c, bE, j, fF, fG, fH, fI int32
	var aj, cZ, ee, bF, c0, ak, al, as, ck, ax, ay, az, cl, aA, am, aB int32
	var aC, an, aD, at, fJ, fK, fL, aU, aE, ao, ap, i5, i6, i7, i8, i9 int32
	var ja, jb, n, jc, jd, ef, je, jf, jg, eg, jh, ji, fM, c1, cm, d int32
	var cn, eh, ei, ej, jj, jk, fN, ek, fO, jl, c2, c3, jm, fP, jn, jo int32
	var c4, jp, jq, jr, fQ, fR, c5, c6, js, fS, jt, el, a8, ju, fT, c7 int32
	var em, jv, c8, jw, fU, jx, jy, b0, jz, fV, fW, jA, fX, fY, c9, aH int32
	var aI, da, aF, jB, db, jC, jD, jE, aN, jF, en, jG, jH, jI, jJ, fZ int32
	var jK, co, dc, aL, h, k, jL, jM, jN, dd, jO, cp, a9, jP, jQ, f0 int32
	var f1, f2, de, df, dg, jR, jS, jT, eo, bG, ep, jU, jV, dh, jW, jX int32
	var jY, di, eq, er, e, jZ, j0, j1, l, j2, j3, j4, bH, j5, b1, j6 int32
	var cq, j7, j8, j9, dj, ka, kb, kc, b2, kd, cr, ke, cs, kf, kg, kh int32
	var V, ki, f3, f4, ct, f5, f6, f7, f8, f9, ga, kj, gb, gc, es, gd int32
	var ge, bI, et, b3, eu, ac, W, X, aa, Z, ab, ad, kk, ev, gf, gg int32
	var kl, ew, cu, dk, bJ, km, kn, ko, kp, dl, cv, kq, kr, ks, ex, kt int32
	var gh, gi, gj, gk, gl, ku, gm, gn, gp, gq, af, ey, gr, ez, eA, eB int32
	var kv, ah, ae, kw, eC, gs, gt, gu, au, aJ, aK, av, gv, eD, dm, dn int32
	var cw, aM, ai, cx, aO, kx, gw, ky, gx, gy, kz, kA, gz, aq, do, aG int32
	var kB, gA, gB, dp, dq, kC, kD, kE, gC, dr, kF, kG, ds, b4, ar, kH int32
	var kI, kJ, kK, cy, kL, dt, kM, kN, kO, du, kP, gD, bK, dv, kQ, kR int32
	var gE, gF, dw, dx, kS, kT, kU, aP, eE, kV, kW, dy, kX, eF, kY, gG int32
	var gH, gI, dz, eG, kZ, k0, k1, k2, gJ, eH, eI, k3, gK, cz, b5, k4 int32
	var gL, dA, dB, k5, k6, gM, gN, k7, k8, cA, b6, cB, k9, gO, la, lb int32
	var lc, ld, gP, bL, bM, le, lf, dC, lg, gQ, gR, lh, b7, dD, li, gS int32
	var lj, lk, ll, dE, dF, lm, ln, lo, ba, lp, gT, dG, dH, lq, lr, ls int32
	var dI, gU, gV, lt, lu, eJ, gW, gX, lv, dJ, gY, dK, eK, gZ, eL, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, b8, bN, bO, bP, bQ, bR, bS, bT, lw int32
	var g8, g9, ha, hb, eM, eN, eO, cC, eP, eQ, eR, eS, eT, eU, lx, eV int32
	var hc, hd, eW, cD, cE, aV, cF, cG, aW, cH, aX, aY, aZ, a0, a1, a2 int32
	var ly, lz, lA, dL, lB, eX, eY, lC, he, hf, bb, dM, b9, hg, hh, hi int32
	var lD, lE, lF, lG, hj, cI, dN, cJ, lH, lI, lJ, eZ, lK, e0, e1, lL int32
	var dO, hk, dP, e2, hl, e3, hm, hn, ho, hp, hq, hr, hs, dQ, ht, hu int32
	var hv, hw, hx, e4, e5, Y, dR, dS, dT, lM, lN, lO, hy, hz, hA, dU int32
	var hB, cK, lP, hC, lQ, e6, cL, hD, hE, cM, e7, hF, e8, hG, hH, cN int32
	var e9, cO, hI, hJ, fa, fb, fc, dV, lR, hK, lS, hL, hM, hN, hO, hP int32
	var hQ, hR, lT, dW, cP, fd, fe, dX, ff, dY, lU, hS, dZ, fg, hT, fh int32
	var fi, cQ, hU, lV, fj, fk, lW, lX, fl, fm, fn, hV, fo, cR, fp, fq int32
	var fr, fs, ft, d0, fu, hW, hX, lY, lZ, fv, fw, fx, cS, ca, bc, cb int32
	var d1, d2, hY, cT, d3, d4, cc, fy, d5, d6, d7, d8, l4, l5, l6, l7 int32
	var hZ, cd, fz, ce, cf, bU, cg, ch, ci, bV, l8, d9, ea, cU, eb, ec int32
	var l9, ma, mb, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, mc, bd, be, bf, a3, bg, bh, bi, bj, a4 int32
	var bk, bl, bm, bn, bo, bp, aS, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, md, cV, me, cW, mf, mg, fA, mh, mi, fB, fC, mj, mk int32
	var ik, ml, il, cX, mm, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, mn, mo, mp, mq, mr, ms, g, mt, mu, mv int32
	var mw, mx, ag, aw, my, im, in, cY, mz, aQ, aR, mA, mB, aT, bW, mC int64
	var io, ed, cj, a5, mD, bX, ip, bY, bZ, fD, fE, mE, a6, a7, iq, ir int64
	var bC, bD, T, U int64
	i = 0
	is = m.G1
	if is == 2 {
		goto q
	}
	c = l0
	bE = l1
	j = l2
	ag = l3
	fF = i
	fG = i
	fH = i
	fI = i
	aj = i
	cZ = i
	ee = i
	bF = i
	c0 = i
	ak = i
	al = i
	as = i
	ck = i
	ax = i
	ay = i
	az = i
	cl = i
	aA = i
	am = i
	aB = i
	aC = i
	an = i
	aD = i
	at = i
	fJ = i
	fK = i
	fL = i
	aU = i
	aE = i
	ao = i
	ap = i
	aw = 0
r:
	i5 = m.G1
	if i5 == 2 {
		goto s
	}
	n = i
t:
	jc = m.G1
	if jc == 0 {
		goto u
	}
	c1 = fF
	cm = fG
	d = fH
	cn = fI
	eh = fJ
	ei = fK
	ej = fL
v:
	jj = m.G1
	if jj == 0 {
		goto w
	}
	c2 = c1
	c3 = ee
x:
	jm = m.G1
	fP = 0
	if base.B2i32(jm == fP)|base.B2i32(n == fP) != 0 {
		goto y
	}
	c4 = c2
z:
	jp = m.G1
	if jp == 0 {
		goto A
	}
	fR = c4
B:
	c5 = fR
	c6 = c3
e:
	js = m.G1
	if js == 0 {
		goto C
	}
	el = c5
	a8 = cm
D:
	ju = m.G1
	if ju == 0 {
		goto E
	}
	c7 = el
	em = c6
F:
	jv = m.G1
	if jv == 0 {
		goto G
	}
	c8 = bE
H:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
J:
	jy = m.G1
	if jy == 0 {
		cX = a8
		goto d
	}
	b0 = c8
K:
	jz = m.G1
	if jz == 0 {
		goto L
	}
	c9 = c7
	aH = cn
	aI = cZ
	da = em
	aF = c0
M:
	jB = m.G1
	if jB == 0 {
		goto N
	}
	db = b0
O:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
Q:
	jE = m.G1
	if jE == 0 {
		cX = a8
		goto d
	}
	aN = db
R:
	jF = m.G1
	if jF == 0 {
		goto S
	}
	co = c9
	dc = a8
	aL = da
	h = ck
	k = cl
T:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
	dd = dc
V:
	jO = m.G1
	if jO == 0 {
		goto W
	}
	de = co
	df = dd
	dg = bF
X:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
Z:
	jT = m.G1
	if jT == 0 {
		goto aa
	}
	eo = de
	bG = df
	ep = dg
ab:
	jU = m.G1
	if jU == 0 {
		goto ac
	}
	dh = aN
ad:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
af:
	jY = m.G1
	if jY == 0 {
		goto ag
	}
	di = dh
	eq = eo
	er = bG
	e = ep
ah:
	jZ = m.G1
	if jZ == 0 {
		goto ai
	}
	l = aU
aj:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	bH = er
al:
	j5 = m.G1
	if j5 != 0 {
		goto am
	}
	b1 = base.B2i32(bH == 0)
an:
	j6 = m.G1
	if j6 == 0 {
		goto ao
	}
	cq = di
ap:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(n == 7) != 0 {
		goto aq
	}
ar:
	j9 = m.G1
	if j9 == 0 {
		goto as
	}
	dj = cq
at:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(n == 8) != 0 {
		goto au
	}
	b2 = bH
av:
	kd = m.G1
	if kd != 0 {
		goto aw
	}
	cr = base.B2i32(b2 == 0)
ax:
	ke = m.G1
	if ke == 0 {
		goto ay
	}
	cs = dj
az:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(n == 9) != 0 {
		goto aA
	}
aB:
	kh = m.G1
	if kh == 0 {
		goto aC
	}
	V = cs
aD:
	ki = m.G1
	if ki == 0 {
		goto aE
	}
	bI = cr
	et = b2
	b3 = aH
	eu = aL
	ac = ax
	W = az
	X = aA
	aa = aB
	Z = aC
	ab = aD
	ad = aE
	cY = aw
aF:
	kk = m.G1
	if kk == 0 {
		goto aG
	}
	ew = et
	cu = aI
	dk = eu
	bJ = aF
aH:
	km = m.G1
	if km == 0 {
		goto aI
	}
aJ:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(n == 10) != 0 {
		goto aK
	}
g:
	kp = m.G1
	if kp == 0 {
		goto aL
	}
	dl = ew
	cv = dk
aM:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(n == 11) != 0 {
		goto aN
	}
	ex = ay
aO:
	kt = m.G1
	if kt == 0 {
		goto aP
	}
	gh = dl
	gi = cu
	gj = cv
	gk = bJ
	gl = ex
aQ:
	ku = m.G1
	if ku == 0 {
		goto aR
	}
	gn = gh
	gp = as
	gq = gl
aS:
	af = gn
	ey = gi
	gr = gj
	ez = gk
	eA = gp
	eB = gq
aT:
	kv = m.G1
	if kv == 0 {
		goto aU
	}
	ah = gr
	ae = at
aV:
	kw = m.G1
	if kw == 0 {
		goto aW
	}
	gs = bI
	gt = ey
	gu = ez
	au = al
	aJ = ao
	aK = ap
aX:
	aQ = ag
	av = gs
	gv = b3
	eD = aj
	dm = gt
	dn = gu
	cw = ak
	aM = eA
	ai = eB
	cx = am
	aO = an
	aR = cY
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = m.G1
	if kx == 0 {
		goto aZ
	}
	aq = gv
	do = eD
	aG = dn
a0:
	kB = m.G1
	if kB == 0 {
		goto a1
	}
	dp = do
	dq = dm
a2:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(n == 12) != 0 {
		goto a3
	}
a4:
	kE = m.G1
	if kE == 0 {
		goto a5
	}
	gC = dp
	dr = dq
a6:
	kF = m.G1
	if kF == 0 {
		goto a7
	}
	ds = gC
	b4 = cw
	ar = cx
a8:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(n == 13) != 0 {
		goto a9
	}
ba:
	kJ = m.G1
	if kJ == 0 {
		goto bb
	}
	cy = ds
bc:
	kL = m.G1
	if kL == 0 {
		goto bd
	}
	dt = dr
be:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(n == 14) != 0 {
		goto bf
	}
bg:
	kO = m.G1
	if kO == 0 {
		bY = aQ
		b8 = aq
		bN = cy
		bO = dt
		bP = b4
		bQ = aM
		bR = ai
		bS = ar
		bT = aO
		bZ = aR
		goto c
	}
	du = dt
bh:
	kP = m.G1
	if kP == 0 {
		goto bi
	}
	bK = cy
	dv = b4
bj:
	kQ = m.G1
	if kQ == 0 {
		goto bk
	}
	dw = du
	dx = dv
bl:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(n == 15) != 0 {
		goto bm
	}
bn:
	kU = m.G1
	if kU == 0 {
		bY = aQ
		b8 = aq
		bN = bK
		bO = dw
		bP = dx
		bQ = aM
		bR = ai
		bS = ar
		bT = aO
		bZ = aR
		goto c
	}
	aP = dw
	eE = dx
h:
	kV = m.G1
	if kV == 0 {
		goto bo
	}
	dy = eE
bp:
	kX = m.G1
	if kX == 0 {
		goto bq
	}
	aT = aQ
	eF = aM
	bW = aR
br:
	kY = m.G1
	if kY == 0 {
		goto bs
	}
	dz = bK
	eG = eF
bt:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(n == 16) != 0 {
		goto bu
	}
bv:
	k1 = m.G1
	if k1 == 0 {
		goto bw
	}
	io = aT
	gJ = dz
bx:
	ed = io
	eH = gJ
	eI = eG
i:
	k3 = m.G1
	if k3 == 0 {
		goto by
	}
	gK = eI
bz:
	cj = ed
	cz = eH
	b5 = gK
	a5 = bW
bA:
	k4 = m.G1
	if k4 == 0 {
		goto bB
	}
	dA = dy
	dB = aO
bC:
	k5 = m.G1
	if k5 == 0 {
		goto bD
	}
	cA = cz
	b6 = dA
	cB = dB
bE:
	k9 = m.G1
	if cB != 0 {
		goto bF
	}
	gO = 1
bG:
	if gO != 0 {
		goto bH
	}
bI:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(n == 18) != 0 {
		goto bJ
	}
bK:
	gP = cA
	bL = b6
	bM = cB
bL:
	le = m.G1
	if le == 0 {
		goto bM
	}
	dC = gP
bN:
	lg = m.G1
	if lg == 0 {
		goto bO
	}
	b7 = aq
	dD = dC
bP:
	li = m.G1
	if dD != 0 {
		goto bQ
	}
	gS = 1
bR:
	if gS != 0 {
		goto bS
	}
bT:
	ll = m.G1
	if ll == 0 {
		goto bU
	}
	bX = cj
	dE = dD
	dF = b5
bV:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(n == 20) != 0 {
		goto bW
	}
	ba = b7
bX:
	lp = m.G1
	if lp == 0 {
		goto bY
	}
	dG = dE
	dH = dF
bZ:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(n == 21) != 0 {
		goto b0
	}
b1:
	ls = m.G1
	if ls == 0 {
		goto b2
	}
	ip = bX
	dI = ba
	gU = dG
	gV = dH
b3:
	lt = m.G1
	if lt == 0 {
		goto b4
	}
	g6 = dI
	g7 = gU
b5:
	bY = ip
	b8 = g6
	bN = g7
	bO = aP
	bP = bL
	bQ = gV
	bR = ai
	bS = ar
	bT = bM
	bZ = a5
c:
	lw = m.G1
	if lw == 0 {
		goto b6
	}
	ha = av
	hb = b8
b7:
	fD = bY
	eM = ha
	eN = hb
	eO = bN
	cC = bO
	eP = aG
	eQ = bP
	eR = bQ
	eS = bR
	eT = bS
	eU = bT
	fE = bZ
b8:
	lx = m.G1
	if lx == 0 {
		goto b9
	}
	hd = j
ca:
	eW = hd
	a6 = fD
	cD = eM
	cE = eN
	aV = eO
	cF = cC
	cG = eP
	aW = eQ
	cH = au
	aX = eR
	aY = eS
	aZ = eT
	a0 = eU
	a1 = aJ
	a2 = aK
	a7 = fE
cb:
	ly = m.G1
	if ly == 0 {
		goto cc
	}
	dL = eW
cd:
	lB = m.G1
	if lB == 0 {
		goto ce
	}
	he = dL
	hf = cD
	bb = af
cf:
	dM = he
	b9 = hf
	hg = cE
	hh = cF
	hi = cH
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = m.G1
	if lD == 0 {
		goto ch
	}
	cI = hg
	dN = hh
	cJ = hi
ci:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(n == 22) != 0 {
		goto cj
	}
	eZ = dN
ck:
	lK = m.G1
	if lK == 0 {
		goto cl
	}
	hu = dM
	hv = b9
	hw = cI
	hx = eZ
cm:
	e4 = hu
	e5 = hv
	Y = bb
	dR = hw
	dS = hx
	dT = cJ
j:
	lM = m.G1
	if lM == 0 {
		goto cn
	}
	dW = e4
	cP = e5
	fd = dR
	fe = dS
	dX = cG
	ff = dT
	dY = h
co:
	lU = m.G1
	if lU == 0 {
		goto cp
	}
	cT = dW
	d3 = cP
	d4 = fd
	cc = fe
	fy = ah
	d5 = dX
	d6 = ff
	d7 = dY
	d8 = ac
cq:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(n == 23) != 0 {
		goto cr
	}
cs:
	l6 = m.G1
	if l6 == 0 {
		goto ct
	}
	hZ = fy
cu:
	cd = cT
	fz = d3
	ce = d4
	cf = cc
	bU = hZ
	cg = d5
	ch = d6
	ci = d7
	bV = d8
k:
	l8 = m.G1
	if l8 == 0 {
		goto cv
	}
	cU = V
	eb = fz
	ec = Y
cw:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(n == 24) != 0 {
		goto cx
	}
cy:
	mb = m.G1
	if mb == 0 {
		bd = cU
		be = cd
		bC = a6
		bf = eb
		a3 = ec
		bg = ce
		bh = aV
		bi = cf
		bj = bU
		a4 = e
		bk = cg
		bl = aW
		bm = ch
		bn = aX
		bo = ci
		bp = bV
		aS = aY
		bq = W
		br = X
		bs = aZ
		bt = aa
		bu = Z
		bv = a0
		bw = ab
		bx = ae
		by = l
		bz = ad
		bA = a1
		bB = a2
		bD = a7
		goto b
	}
	h0 = cU
	h1 = cd
	iq = a6
	h2 = eb
	h3 = ec
	h4 = ce
	h5 = aV
	h6 = cf
	h7 = bU
	h8 = cg
	h9 = aW
	ia = ch
	ib = aX
	ic = ci
	id = bV
	ie = aY
	ig = aZ
	ih = a0
	ii = a1
	ij = a2
	ir = a7
cz:
	mc = m.G1
	if mc == 0 {
		goto cA
	}
cB:
	bd = h0
	be = h1
	bC = iq
	bf = h2
	a3 = h3
	bg = h4
	bh = h5
	bi = h6
	bj = h7
	a4 = e
	bk = h8
	bl = h9
	bm = ia
	bn = ib
	bo = ic
	bp = id
	aS = ie
	bq = W
	br = X
	bs = ig
	bt = aa
	bu = Z
	bv = ih
	bw = ab
	bx = ae
	by = l
	bz = ad
	bA = ii
	bB = ij
	bD = ir
b:
	md = m.G1
	if md == 0 {
		goto cC
	}
	fA = bd
cD:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(n == 25) != 0 {
		goto cE
	}
cF:
	fB = a3
	fC = aS
l:
	mj = m.G1
	if mj == 0 {
		goto cG
	}
	il = fB
cH:
	cX = il
d:
	mm = m.G1
	if mm == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 152
	iw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(f)))
	iy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mw = *(*int64)(unsafe.Add(a, uint32(f)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	iA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	iB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	iC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	iD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	iE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	iF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	iG = *(*int32)(unsafe.Add(a, uint32(f)+48))
	iH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(f)+56))
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	iK = *(*int32)(unsafe.Add(a, uint32(f)+64))
	iL = *(*int32)(unsafe.Add(a, uint32(f)+68))
	iM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	iN = *(*int32)(unsafe.Add(a, uint32(f)+76))
	iO = *(*int32)(unsafe.Add(a, uint32(f)+80))
	iP = *(*int32)(unsafe.Add(a, uint32(f)+84))
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	iR = *(*int32)(unsafe.Add(a, uint32(f)+92))
	iS = *(*int32)(unsafe.Add(a, uint32(f)+96))
	iT = *(*int32)(unsafe.Add(a, uint32(f)+100))
	mx = *(*int64)(unsafe.Add(a, uint32(f)+104))
	iU = *(*int32)(unsafe.Add(a, uint32(f)+112))
	iV = *(*int32)(unsafe.Add(a, uint32(f)+116))
	iW = *(*int32)(unsafe.Add(a, uint32(f)+120))
	iX = *(*int32)(unsafe.Add(a, uint32(f)+124))
	iY = *(*int32)(unsafe.Add(a, uint32(f)+128))
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+132))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+136))
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+148))
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ix
	bE = i4
	j = iy
	ag = mw
	fF = iz
	fG = iA
	fH = iB
	fI = iC
	aj = iD
	cZ = iF
	ee = iE
	bF = iG
	c0 = iH
	ak = iI
	al = iJ
	as = iK
	ck = iL
	ax = iM
	ay = iN
	az = iO
	cl = iP
	aA = iQ
	am = iR
	aB = iS
	aC = iT
	an = iU
	aD = iV
	at = iW
	fJ = iX
	fK = iY
	fL = iZ
	aU = i0
	aE = i1
	ao = i2
	ap = i3
	aw = mx
	goto r
a:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = S
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = eh
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = ei
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = ej
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = R
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 152
	m.StepsLeft = b
	return 0
s:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	n = jb
	goto t
u:
	jd = m.G0
	ef = jd - 192
	m.G0 = ef
	*(*int64)(unsafe.Add(a, uint32(ef)+184)) = ag
	je = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jh = *(*int32)(unsafe.Add(a, uint32(eg)+320))
	if jh != 0 {
		goto cJ
	}
cK:
	fM = *(*int32)(unsafe.Add(a, uint32(eg)+396))
	c1 = base.B2i32(fM == 0)
	cm = eg
	d = ef
	cn = fM
	eh = je
	ei = jf
	ej = jg
	goto v
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ji + 1
	goto cK
w:
	if c1 != 0 {
		c5 = c1
		c6 = ee
		goto e
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fN = jk + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fN
	ek = *(*int32)(unsafe.Add(a, uint32(cm)+404))
	fO = base.I32_rem_u_s(fN, ek)
	if fO != 0 {
		c5 = fO
		c6 = ek
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cm)+400))
	c2 = jl
	c3 = ek
	goto x
y:
	m.StepsLeft = b - 1
	jn = m.T0[cn].(func(*base.Module, int32) int32)(m, c2)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		o = bE
		p = j
		T = ag
		q = c2
		r = cm
		s = cn
		t = aj
		u = cZ
		v = c3
		w = bF
		x = c0
		y = ak
		z = al
		A = as
		B = ck
		C = ax
		D = ay
		E = az
		F = cl
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = aU
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 0
		goto a
	}
	c4 = jn
	goto z
A:
	jq = base.B2i32(c4 == 0)
	if c4 == 0 {
		c5 = jq
		c6 = c3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fQ = jr + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fQ
	fR = fQ
	goto B
C:
	fS = 0
	jt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = base.B2i32(jt == fS)
	a8 = fS
	goto D
E:
	if el != 0 {
		cX = a8
		goto d
	}
	if bE == 0 {
		cX = a8
		goto d
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = base.B2i32(uint32(bE-1) < uint32(fT))
	em = fT
	goto F
G:
	if c7 != 0 {
		b0 = bE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bE
	c8 = d + 144
	goto H
I:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16784562, c8)
	a = m.M
	b = m.StepsLeft
	fU = 1
	jx = m.G1
	if jx == fU {
		o = c8
		p = j
		T = ag
		q = c7
		r = a8
		s = cn
		t = aj
		u = cZ
		v = em
		w = bF
		x = c0
		y = ak
		z = al
		A = as
		B = ck
		C = ax
		D = ay
		E = az
		F = cl
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = aU
		P = aE
		Q = ao
		R = ap
		U = aw
		S = fU
		goto a
	}
	goto J
L:
	fV = int32(1) << (uint(b0&7) % 32)
	fW = int32(uint32(b0) >> 3)
	jA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = fW + jA
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	c9 = fV
	aH = fX
	aI = fW
	da = base.B2i32(fV&fY == 0)
	aF = fY
	goto M
N:
	if da != 0 {
		aN = b0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = b0
	db = d + 128
	goto O
P:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16784607, db)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		o = db
		p = j
		T = ag
		q = c9
		r = a8
		s = aH
		t = aj
		u = aI
		v = da
		w = bF
		x = aF
		y = ak
		z = al
		A = as
		B = ck
		C = ax
		D = ay
		E = az
		F = cl
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = aU
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 2
		goto a
	}
	goto Q
S:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	jG = *(*int32)(unsafe.Add(a, uint32(en)+40))
	jH = c9 | aF
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(jH)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16985046
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	jJ = jI + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(jJ)
	fZ = *(*int32)(unsafe.Add(a, uint32(en)))
	jK = *(*int32)(unsafe.Add(a, uint32(fZ)+220))
	co = d + 160
	dc = fZ
	aL = jK
	h = en
	k = jG
	goto T
U:
	m.StepsLeft = b - 1
	jM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, dc, aN, co, 0)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		o = aN
		p = j
		T = ag
		q = co
		r = dc
		s = aH
		t = aj
		u = aI
		v = aL
		w = bF
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = aU
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 3
		goto a
	}
	dd = jM
	goto V
W:
	if dd != 0 {
		eo = co
		bG = dd
		ep = bF
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+160))
	a9 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if aN != jP {
		goto cL
	}
cM:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	f2 = base.B2i32(uint32(f1) < 21)
	if uint32(f1) < 21 {
		di = aN
		eq = f2
		er = cp
		e = a9
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 20
	de = f2
	df = cp
	dg = a9
	goto X
cL:
	*(*int32)(unsafe.Add(a, uint32(a9)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(a9)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aN
	jQ = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = jQ
	if aN == 1 {
		goto cN
	}
	f0 = 0
cO:
	*(*uint8)(unsafe.Add(a, uint32(a9)+9)) = uint8(f0)
	goto cM
cN:
	f0 = 100
	goto cO
Y:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16903490, d)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		o = aN
		p = j
		T = ag
		q = de
		r = df
		s = aH
		t = aj
		u = aI
		v = aL
		w = dg
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = aU
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 4
		goto a
	}
	goto Z
aa:
	bd = aN
	be = j
	bC = ag
	bf = de
	a3 = df
	bg = aH
	bh = aj
	bi = aI
	bj = aL
	a4 = dg
	bk = aF
	bl = ak
	bm = al
	bn = as
	bo = h
	bp = ax
	aS = -1
	bq = az
	br = aA
	bs = am
	bt = aB
	bu = aC
	bv = an
	bw = aD
	bx = at
	by = aU
	bz = aE
	bA = ao
	bB = ap
	bD = aw
	goto b
ac:
	if base.B2i32(bG != 3082)&base.B2i32(bG != 7) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	jV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if jV != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bG
	dh = d + 112
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16902712, dh)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		o = dh
		p = j
		T = ag
		q = eo
		r = bG
		s = aH
		t = aj
		u = aI
		v = aL
		w = ep
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = aU
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 5
		goto a
	}
	goto af
ag:
	fB = bG
	fC = -1
	goto l
ai:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j1)
	l = j0
	goto aj
ak:
	m.StepsLeft = b - 1
	j3 = Fn1936(m, e)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		o = di
		p = j
		T = ag
		q = eq
		r = er
		s = aH
		t = aj
		u = aI
		v = aL
		w = e
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = l
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 6
		goto a
	}
	bH = j3
	goto al
am:
	b1 = eq
	goto an
ao:
	if b1 != 0 {
		dj = di
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bH
	cq = d + 96
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16903912, cq)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		o = cq
		p = j
		T = ag
		q = b1
		r = bH
		s = aH
		t = aj
		u = aI
		v = aL
		w = e
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = l
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 7
		goto a
	}
	goto ar
as:
	bd = cq
	be = j
	bC = ag
	bf = b1
	a3 = bH
	bg = aH
	bh = aj
	bi = aI
	bj = aL
	a4 = e
	bk = aF
	bl = ak
	bm = al
	bn = as
	bo = h
	bp = ax
	aS = -1
	bq = az
	br = aA
	bs = am
	bt = aB
	bu = aC
	bv = an
	bw = aD
	bx = at
	by = l
	bz = aE
	bA = ao
	bB = ap
	bD = aw
	goto b
au:
	m.StepsLeft = b - 1
	kb = Fn2017(m, e)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		o = dj
		p = j
		T = ag
		q = b1
		r = bH
		s = aH
		t = aj
		u = aI
		v = aL
		w = e
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = l
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 8
		goto a
	}
	b2 = kb
	goto av
aw:
	cr = b1
	goto ax
ay:
	if cr != 0 {
		V = dj
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = b2
	cs = d + 80
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16837399, cs)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		o = cs
		p = j
		T = ag
		q = cr
		r = b2
		s = aH
		t = aj
		u = aI
		v = aL
		w = e
		x = aF
		y = ak
		z = al
		A = as
		B = h
		C = ax
		D = ay
		E = az
		F = k
		G = aA
		H = am
		I = aB
		J = aC
		K = an
		L = aD
		N = at
		O = l
		P = aE
		Q = ao
		R = ap
		U = aw
		S = 9
		goto a
	}
	goto aB
aC:
	bd = cs
	be = j
	bC = ag
	bf = cr
	a3 = b2
	bg = aH
	bh = aj
	bi = aI
	bj = aL
	a4 = e
	bk = aF
	bl = ak
	bm = al
	bn = as
	bo = h
	bp = ax
	aS = -1
	bq = az
	br = aA
	bs = am
	bt = aB
	bu = aC
	bv = an
	bw = aD
	bx = at
	by = l
	bz = aE
	bA = ao
	bB = ap
	bD = aw
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16985020
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	ct = f3 + f4
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+3)))
	f6 = 8
	f7 = f5 << (uint(f6) % 32)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	f9 = f7 | f8
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+6)))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+5)))
	gb = ga | kj<<(uint(f6)%32)
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gc == 0 {
		goto cP
	}
	gd = ga
cQ:
	my = *(*int64)(unsafe.Add(a, uint32(c)+88))
	im = my + base.I64_extend_i32_u(f9)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = im
	ge = gd
	in = im
cR:
	bI = gc
	et = gb
	b3 = gb - 1
	eu = ge
	ac = f3
	W = ct
	X = f9
	aa = f7
	Z = f8
	ab = f4
	ad = f5
	cY = in
	goto aF
cP:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if es != 0 {
		ge = es
		in = aw
		goto cR
	}
	gd = es
	goto cQ
aG:
	if bI != 0 {
		gh = et
		gi = aI
		gj = eu
		gk = aF
		gl = ay
		goto aQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gf = 16711935
	gg = base.I32_rotr(ev, int32(24)) & gf
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	ew = ev
	cu = gg
	dk = base.B2i32(kl == 0)
	bJ = base.I32_rotr(ev&gf, int32(8)) | gg
	goto aH
aI:
	if dk != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16990100
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2061(m, c, bJ, 5, V)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		o = V
		p = j
		T = ag
		q = bI
		r = ew
		s = b3
		t = aj
		u = cu
		v = dk
		w = e
		x = bJ
		y = ak
		z = al
		A = as
		B = h
		C = ac
		D = ay
		E = W
		F = k
		G = X
		H = am
		I = aa
		J = Z
		K = an
		L = ab
		N = at
		O = l
		P = ad
		Q = ao
		R = ap
		U = cY
		S = 10
		goto a
	}
	goto g
aL:
	dl = 0
	cv = d + 184
	goto aM
aN:
	m.StepsLeft = b - 1
	kr = Fn1977(m, c, bJ, cv, ag)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		o = V
		p = j
		T = ag
		q = bI
		r = dl
		s = b3
		t = aj
		u = cu
		v = cv
		w = e
		x = bJ
		y = ak
		z = al
		A = as
		B = h
		C = ac
		D = ay
		E = W
		F = k
		G = X
		H = am
		I = aa
		J = Z
		K = an
		L = ab
		N = at
		O = l
		P = ad
		Q = ao
		R = ap
		U = cY
		S = 11
		goto a
	}
	ex = kr
	goto aO
aP:
	af = dl
	ey = cu
	gr = cv
	ez = bJ
	eA = 0
	eB = ex
	goto aT
aR:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = gm
	gp = 1
	gq = -1
	goto aS
aU:
	ah = b3 & 65535
	ae = bI << 2
	goto aV
aW:
	if X != 0 {
		eC = 1
		gs = ac + (ab - ae) + X<<(uint(eC)%32) + 10
		gt = eC
		gu = aa + Z
		au = k - 4
		aJ = ah + eC
		aK = k - 5
		goto aX
	}
	mz = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(j))) = mz
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	eW = j
	a6 = ag
	cD = bI
	cE = b3
	aV = aj
	cF = ey
	cG = ez
	aW = ak
	cH = al
	aX = eA
	aY = eB
	aZ = am
	a0 = an
	a1 = ao
	a2 = ap
	a7 = cY
	goto cb
aZ:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ky = base.B2i32(gw == 0)
	if gw == 0 {
		fD = aQ
		eM = av
		eN = ky
		eO = eD
		cC = dm
		eP = dn
		eQ = cw
		eR = aM
		eS = ai
		eT = cx
		eU = aO
		fE = aR
		goto b8
	}
	gx = 1
	gy = dn - gx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gy
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(av+gx))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	gz = kz | kA<<8
	aq = gz
	do = base.B2i32(uint32(gz) <= uint32(ah))
	aG = gy
	goto a0
a1:
	if do == 0 {
		goto cS
	}
	gB = do
cT:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aq
	dp = gB
	dq = d + 48
	goto a2
cS:
	gA = base.B2i32(uint32(aq) <= uint32(au))
	if uint32(aq) <= uint32(au) {
		gC = gA
		dr = dm
		goto a6
	}
	gB = gA
	goto cT
a3:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16784532, dq)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		o = V
		p = j
		T = aQ
		q = av
		r = af
		s = aq
		t = dp
		u = dq
		v = ah
		w = e
		x = aG
		y = cw
		z = au
		A = aM
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = cx
		I = aa
		J = Z
		K = aO
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = aR
		S = 12
		goto a
	}
	goto a4
a5:
	bY = aQ
	b8 = aq
	bN = dp
	bO = 0
	bP = cw
	bQ = aM
	bR = ai
	bS = cx
	bT = aO
	bZ = aR
	goto c
a7:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ds = d + 160
	b4 = kG
	ar = aq + ac
	goto a8
a9:
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32, int32))(m, e, ar, ds)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		o = V
		p = j
		T = aQ
		q = av
		r = af
		s = aq
		t = ds
		u = dr
		v = ah
		w = e
		x = aG
		y = b4
		z = au
		A = aM
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = aO
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = aR
		S = 13
		goto a
	}
	goto ba
bb:
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+178)))
	cy = base.B2i32(uint32(kK+aq) <= uint32(k))
	goto bc
bd:
	if cy != 0 {
		du = dr
		goto bh
	}
	dt = 0
	goto be
bf:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16883202, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		o = V
		p = j
		T = aQ
		q = av
		r = af
		s = aq
		t = cy
		u = dt
		v = ah
		w = e
		x = aG
		y = b4
		z = au
		A = aM
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = aO
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = aR
		S = 14
		goto a
	}
	goto bg
bi:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bK = gD
	dv = base.B2i32(gD == 0)
	goto bj
bk:
	if dv != 0 {
		aP = du
		eE = dv
		goto h
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+168))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	gF = base.B2i32(1 < uint32(gE))
	if 1 < uint32(gE) {
		aP = du
		eE = gF
		goto h
	}
	dw = 0
	dx = gF
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16863278, 0)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		o = V
		p = j
		T = aQ
		q = av
		r = af
		s = aq
		t = bK
		u = dw
		v = ah
		w = e
		x = aG
		y = dx
		z = au
		A = aM
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = aO
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = aR
		S = 15
		goto a
	}
	goto bn
bo:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	dy = base.B2i32(kW == 0)
	goto bp
bq:
	if dy != 0 {
		cj = aQ
		cz = bK
		b5 = aM
		a5 = aR
		goto bA
	}
	mA = *(*int64)(unsafe.Add(a, uint32(d)+184))
	mB = *(*int64)(unsafe.Add(a, uint32(d)+160))
	aT = mB
	eF = base.B2i32(aM == 0)
	bW = mA
	goto br
bs:
	if eF == 0 {
		goto cU
	}
	gH = base.B2i32(aT < bW)
	if aT < bW {
		ed = aT
		eH = bK
		eI = gH
		goto i
	}
	gI = gH
cV:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aT
	dz = d - -64
	eG = gI
	goto bt
cU:
	gG = base.B2i32(bW < aT)
	if bW < aT {
		gI = gG
		goto cV
	}
	ed = aT
	eH = bK
	eI = gG
	goto i
bu:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16829408, dz)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		o = V
		p = j
		T = aT
		q = av
		r = af
		s = aq
		t = dz
		u = aP
		v = ah
		w = e
		x = aG
		y = dy
		z = au
		A = eG
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = aO
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = bW
		S = 16
		goto a
	}
	goto bv
bw:
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	mC = *(*int64)(unsafe.Add(a, uint32(d)+160))
	io = mC
	gJ = k2
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = ed
	gK = 0
	goto bz
bB:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+176)))
	dA = base.B2i32(uint32(cz) <= uint32(gL))
	dB = gL
	goto bC
bD:
	if dA != 0 {
		gP = cz
		bL = dA
		bM = dB
		goto bL
	}
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+178)))
	gM = *(*int32)(unsafe.Add(a, uint32(ar+k6-4)))
	gN = 16711935
	k7 = base.I32_div_u_s(cz+aK-dB, au)
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	cA = k7
	b6 = base.I32_rotr(gM&gN, int32(8)) | base.I32_rotr(gM, int32(24))&gN
	cB = base.B2i32(k8 == 0)
	goto bE
bF:
	gO = k9
	goto bG
bH:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(n == 17) != 0 {
		goto cW
	}
cX:
	goto bI
cW:
	m.StepsLeft = b - 1
	Fn2061(m, c, b6, 3, V)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		o = V
		p = j
		T = cj
		q = av
		r = af
		s = aq
		t = cA
		u = aP
		v = ah
		w = e
		x = aG
		y = b6
		z = au
		A = b5
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = cB
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = a5
		S = 17
		goto a
	}
	goto cX
bJ:
	m.StepsLeft = b - 1
	Fn1975(m, c, 0, b6, cA)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		o = V
		p = j
		T = cj
		q = av
		r = af
		s = aq
		t = cA
		u = aP
		v = ah
		w = e
		x = aG
		y = b6
		z = au
		A = b5
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = cB
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = a5
		S = 18
		goto a
	}
	goto bK
bM:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	dC = lf
	goto bN
bO:
	if dC != 0 {
		ip = cj
		dI = aq
		gU = dC
		gV = b5
		goto b3
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	gR = 16711935
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	b7 = base.I32_rotr(gQ&gR, int32(8)) | base.I32_rotr(gQ, int32(24))&gR
	dD = base.B2i32(lh == 0)
	goto bP
bQ:
	gS = li
	goto bR
bS:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(n == 19) != 0 {
		goto cY
	}
cZ:
	goto bT
cY:
	m.StepsLeft = b - 1
	Fn2061(m, c, b7, 5, V)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		o = V
		p = j
		T = cj
		q = av
		r = af
		s = b7
		t = dD
		u = aP
		v = ah
		w = e
		x = aG
		y = bL
		z = au
		A = b5
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = bM
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = a5
		S = 19
		goto a
	}
	goto cZ
bU:
	mD = *(*int64)(unsafe.Add(a, uint32(d)+184))
	bX = mD
	dE = d + 184
	dF = 0
	goto bV
bW:
	m.StepsLeft = b - 1
	ln = Fn1977(m, c, b7, dE, bX)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		o = V
		p = j
		T = bX
		q = av
		r = af
		s = b7
		t = dE
		u = aP
		v = ah
		w = e
		x = aG
		y = bL
		z = au
		A = dF
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = bM
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = a5
		S = 20
		goto a
	}
	ba = ln
	goto bX
bY:
	gT = base.B2i32(ba == ai)
	if ba == ai {
		bY = bX
		b8 = ba
		bN = gT
		bO = aP
		bP = bL
		bQ = dF
		bR = ai
		bS = ar
		bT = bM
		bZ = a5
		goto c
	}
	dG = gT
	dH = 0
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16804877, 0)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		o = V
		p = j
		T = bX
		q = av
		r = af
		s = ba
		t = dG
		u = aP
		v = ah
		w = e
		x = aG
		y = bL
		z = au
		A = dH
		B = h
		C = ac
		D = ai
		E = W
		F = k
		G = X
		H = ar
		I = aa
		J = Z
		K = bM
		L = ab
		N = ae
		O = l
		P = ad
		Q = aJ
		R = aK
		U = a5
		S = 21
		goto a
	}
	goto b1
b2:
	bY = bX
	b8 = ba
	bN = dG
	bO = aP
	bP = bL
	bQ = dH
	bR = ba
	bS = ar
	bT = bM
	bZ = a5
	goto c
b4:
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+178)))
	eJ = 1
	gW = lu + dI - eJ
	gX = gW | dI<<16
	lv = *(*int32)(unsafe.Add(a, uint32(af)))
	dJ = lv + eJ
	*(*int32)(unsafe.Add(a, uint32(af))) = dJ
	*(*int32)(unsafe.Add(a, uint32(af+dJ<<2))) = gX
	gY = int32(uint32(dJ) >> (uint(eJ) % 32))
	if gY == 0 {
		goto n
	}
	eK = gY
	eL = dJ
	dK = eK
	gZ = eL
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = 2
	g1 = af + dK<<(uint(g0)%32)
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = af + gZ<<(uint(g0)%32)
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if uint32(g2) <= uint32(g4) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = g4
	*(*int32)(unsafe.Add(a, uint32(g3))) = g2
	g5 = int32(uint32(dK) >> 1)
	if g5 != 0 {
		eK = g5
		eL = dK
		dK = eK
		gZ = eL
		goto c0
	}
n:
	g6 = gX
	g7 = gW
	goto b5
b6:
	g8 = av - 2
	g9 = base.B2i32(0 < aG)
	if 0 < aG {
		aQ = bY
		av = g8
		gv = g9
		eD = bN
		dm = bO
		dn = aG
		cw = bP
		aM = bQ
		ai = bR
		cx = bS
		aO = bT
		aR = bZ
		goto aY
	}
	ha = g8
	hb = g9
	goto b7
b9:
	mE = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(j))) = mE
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eV
	hc = base.B2i32(cC == eV)
	if cC == eV {
		h0 = V
		h1 = hc
		iq = fD
		h2 = eM
		h3 = af
		h4 = eN
		h5 = eO
		h6 = cC
		h7 = ah
		h8 = eP
		h9 = eQ
		ia = au
		ib = eR
		ic = h
		id = ac
		ie = eS
		ig = eT
		ih = eU
		ii = aJ
		ij = aK
		ir = fE
		goto cz
	}
	hd = hc
	goto ca
cc:
	lz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lz <= 0 {
		bd = V
		be = eW
		bC = a6
		bf = cD
		a3 = af
		bg = cE
		bh = aV
		bi = cF
		bj = ah
		a4 = e
		bk = cG
		bl = aW
		bm = cH
		bn = aX
		bo = h
		bp = ac
		aS = aY
		bq = W
		br = X
		bs = aZ
		bt = aa
		bu = Z
		bv = a0
		bw = ab
		bx = ae
		by = l
		bz = ad
		bA = a1
		bB = a2
		bD = a7
		goto b
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	dL = lA
	goto cd
ce:
	if dL != 0 {
		e4 = dL
		e5 = cD
		Y = af
		dR = cE
		dS = cF
		dT = cH
		goto j
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	lC = base.B2i32(X == eY)
	if X == eY {
		e4 = lC
		e5 = cD
		Y = eX
		dR = cE
		dS = cF
		dT = cH
		goto j
	}
	he = aa + Z
	hf = ac + (ab + (ad<<9 | Z<<1) - ae) + 10
	bb = eX
	goto cf
ch:
	lE = *(*int32)(unsafe.Add(a, uint32(e)+76))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	hj = lF | lG<<8
	cI = hj
	dN = ac + hj
	cJ = lE
	goto ci
cj:
	m.StepsLeft = b - 1
	lI = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, e, dN)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		o = V
		p = dM
		T = a6
		q = b9
		r = bb
		s = cI
		t = aV
		u = dN
		v = ah
		w = e
		x = cG
		y = aW
		z = cJ
		A = aX
		B = h
		C = ac
		D = aY
		E = W
		F = k
		G = X
		H = aZ
		I = aa
		J = Z
		K = a0
		L = ab
		N = ae
		O = l
		P = ad
		Q = a1
		R = a2
		U = a7
		S = 22
		goto a
	}
	eZ = lI
	goto ck
cl:
	e0 = 1
	e1 = cI << 16
	lL = *(*int32)(unsafe.Add(a, uint32(bb)))
	dO = lL + e0
	*(*int32)(unsafe.Add(a, uint32(bb))) = dO
	*(*int32)(unsafe.Add(a, uint32(bb+dO<<2))) = cI + eZ - e0 | e1
	hk = int32(uint32(dO) >> (uint(e0) % 32))
	if hk == 0 {
		goto o
	}
	e2 = hk
	e3 = dO
	dP = e2
	hl = e3
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = 2
	hn = bb + dP<<(uint(hm)%32)
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = bb + hl<<(uint(hm)%32)
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if uint32(ho) <= uint32(hq) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = hq
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho
	hr = int32(uint32(dP) >> 1)
	if hr != 0 {
		e2 = hr
		e3 = dP
		dP = e2
		hl = e3
		goto c1
	}
o:
	hs = b9 - 2
	dQ = dM - 1
	ht = base.B2i32(0 < dQ)
	if 0 < dQ {
		dM = dQ
		b9 = hs
		hg = e1
		hh = ht
		hi = cJ
		goto cg
	}
	hu = dQ
	hv = hs
	hw = e1
	hx = ht
	goto cm
cn:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	hy = lN | lO<<8
	hz = 0
	hA = base.B2i32(hy == hz)
	if hA == hz {
		goto c2
	}
	hM = hA
	hN = dR
	hO = dS
	hP = cG
	hQ = dT
	hR = h
c3:
	lT = *(*int32)(unsafe.Add(a, uint32(Y)))
	dW = hM
	cP = lT
	fd = hN
	fe = hO
	dX = hP
	ff = hQ
	dY = hR
	goto co
c2:
	dU = hy
	hB = h
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = dU + ac
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+3)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+2)))
	lQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	e6 = 1
	cL = lQ + e6
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	hD = cL<<2 + Y
	*(*int32)(unsafe.Add(a, uint32(hD))) = dU + (hC<<8 | lP) - e6 | dU<<16
	hE = int32(uint32(cL) >> (uint(e6) % 32))
	if hE == 0 {
		fa = cL
		fb = hD
		fc = hC
		dV = hB
		goto p
	}
	e7 = hE
	e8 = cL
	cM = e7
	hF = e8
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = 2
	hH = Y + cM<<(uint(hG)%32)
	cN = *(*int32)(unsafe.Add(a, uint32(hH)))
	e9 = hF<<(uint(hG)%32) + Y
	cO = *(*int32)(unsafe.Add(a, uint32(e9)))
	hI = base.B2i32(uint32(cN) <= uint32(cO))
	if uint32(cN) <= uint32(cO) {
		fa = e9
		fb = hI
		fc = cN
		dV = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = cO
	*(*int32)(unsafe.Add(a, uint32(e9))) = cN
	hJ = int32(uint32(cM) >> 1)
	if hJ != 0 {
		e7 = hJ
		e8 = cM
		cM = e7
		hF = e8
		goto c5
	}
	fa = cM
	fb = hI
	fc = cN
	dV = cO
p:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	hK = lR << 8
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+1)))
	hL = hK | lS
	if hL != 0 {
		dU = hL
		hB = dV
		goto c4
	}
	hM = hK
	hN = fa
	hO = fb
	hP = fc
	hQ = cK
	hR = dV
	goto c3
cp:
	if cP == 0 {
		goto c6
	}
	hS = dW
	dZ = cP
	fg = ah
	hT = dX
	fh = dY
	fi = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hU = Y + dZ<<2
	lV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = lV
	fj = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fj
	*(*int32)(unsafe.Add(a, uint32(hU))) = -1
	if uint32(dZ) < 3 {
		cS = hS
		ca = hT
		bc = fj
		cb = fh
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if uint32(lX) < uint32(lW) {
		goto c8
	}
	fl = 2
c9:
	fm = Y + fl<<2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if uint32(fk) < uint32(fn) {
		cS = fm
		ca = fn
		bc = fj
		cb = fh
		goto f
	}
	fo = fm
	fp = fl
	fr = fn
	ft = 1
	hV = fo
	cR = fp
	fq = fr
	fs = ft
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fs<<2+Y))) = fq
	*(*int32)(unsafe.Add(a, uint32(hV))) = fk
	d0 = cR << 1
	fu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(fu) < uint32(d0) {
		cS = cR
		ca = fq
		bc = fu
		cb = fs
		goto f
	}
	hW = d0 | 1
	hX = 2
	lY = *(*int32)(unsafe.Add(a, uint32(hW<<(uint(hX)%32)+Y)))
	lZ = *(*int32)(unsafe.Add(a, uint32(d0<<(uint(hX)%32)+Y)))
	if uint32(lY) < uint32(lZ) {
		goto db
	}
	fv = d0
dc:
	fw = Y + fv<<2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(fx) <= uint32(fk) {
		fo = fw
		fp = fv
		fr = fx
		ft = cR
		hV = fo
		cR = fp
		fq = fr
		fs = ft
		goto da
	}
	cS = fw
	ca = fx
	bc = fu
	cb = cR
f:
	d1 = int32(uint32(cQ) >> 16)
	d2 = fg & 65535
	if uint32(d2) < uint32(d1) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d1
	cT = d + 32
	d3 = d1
	d4 = d2
	cc = fg
	fy = cQ
	d5 = ca
	d6 = bc
	d7 = cb
	d8 = fi
	goto cq
c6:
	cd = dW
	fz = cP
	ce = fd
	cf = fe
	bU = ah
	cg = dX
	ch = ff
	ci = dY
	bV = 0
	goto k
c8:
	fl = 3
	goto c9
db:
	fv = hW
	goto dc
dd:
	hY = d1 + (fi + (d2 ^ -1))
	if bc != 0 {
		hS = cS
		dZ = bc
		fg = cQ
		hT = ca
		fh = cb
		fi = hY
		goto c7
	}
	cd = cS
	fz = bc
	ce = d2
	cf = cQ
	bU = cQ
	cg = ca
	ch = bc
	ci = cb
	bV = hY
	goto k
cr:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16784723, cT)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		o = V
		p = cT
		T = a6
		q = d3
		r = Y
		s = d4
		t = aV
		u = cc
		v = fy
		w = e
		x = d5
		y = aW
		z = d6
		A = aX
		B = d7
		C = d8
		D = aY
		E = W
		F = k
		G = X
		H = aZ
		I = aa
		J = Z
		K = a0
		L = ab
		N = ae
		O = l
		P = ad
		Q = a1
		R = a2
		U = a7
		S = 23
		goto a
	}
	goto cs
ct:
	l7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l7 != 0 {
		bd = V
		be = cT
		bC = a6
		bf = d3
		a3 = Y
		bg = d4
		bh = aV
		bi = cc
		bj = cc
		a4 = e
		bk = d5
		bl = aW
		bm = d6
		bn = aX
		bo = d7
		bp = d8
		aS = aY
		bq = W
		br = X
		bs = aZ
		bt = aa
		bu = Z
		bv = a0
		bw = ab
		bx = ae
		by = l
		bz = ad
		bA = a1
		bB = a2
		bD = a7
		goto b
	}
	hZ = cc
	goto cu
cv:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	ea = bV + (k + (bU ^ -1 | -65536))
	if d9 == ea {
		bd = V
		be = cd
		bC = a6
		bf = d9
		a3 = ea
		bg = ce
		bh = aV
		bi = cf
		bj = bU
		a4 = e
		bk = cg
		bl = aW
		bm = ch
		bn = aX
		bo = ci
		bp = bV
		aS = aY
		bq = W
		br = X
		bs = aZ
		bt = aa
		bu = Z
		bv = a0
		bw = ab
		bx = ae
		by = l
		bz = ad
		bA = a1
		bB = a2
		bD = a7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ea
	cU = d + 16
	eb = d9
	ec = ea
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn1976(m, c, 16784632, cU)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		o = cU
		p = cd
		T = a6
		q = eb
		r = ec
		s = ce
		t = aV
		u = cf
		v = bU
		w = e
		x = cg
		y = aW
		z = ch
		A = aX
		B = ci
		C = bV
		D = aY
		E = W
		F = k
		G = X
		H = aZ
		I = aa
		J = Z
		K = a0
		L = ab
		N = ae
		O = l
		P = ad
		Q = a1
		R = a2
		U = a7
		S = 24
		goto a
	}
	goto cy
cA:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	goto cB
cC:
	cV = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+28)))
	if me&32 == 0 {
		fA = cV
		goto cD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	mf = *(*int32)(unsafe.Add(a, uint32(cW)+144))
	*(*int32)(unsafe.Add(a, uint32(cW)+144)) = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	*(*int32)(unsafe.Add(a, uint32(cW)+128)) = mg - 1
	fB = cW
	fC = aS
	goto l
cE:
	m.StepsLeft = b - 1
	Fn1638(m, fA)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		o = fA
		p = be
		T = bC
		q = bf
		r = a3
		s = bg
		t = bh
		u = bi
		v = bj
		w = a4
		x = bk
		y = bl
		z = bm
		A = bn
		B = bo
		C = bp
		D = aS
		E = bq
		F = k
		G = br
		H = bs
		I = bt
		J = bu
		K = bv
		L = bw
		N = bx
		O = by
		P = bz
		Q = bA
		R = bB
		U = bD
		S = 25
		goto a
	}
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ei
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eh
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ik = 1
	ml = mk - ik
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ml)
	il = fC + ik
	goto cH
cI:
	m.G0 = d + 192
	m.StepsLeft = b
	return cX
}
func Fn2448(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, jw, jx, jy, jz, jA, u, jB, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, aT, fM, fN int32
	var fO, fP, bz, fQ, fR, bA, bB, fS, fT, fU, aU, aV, fV, aW, aX, aY int32
	var aZ, a0, a1, jX, jY, jZ, j0, j1, j2, j3, eJ, j4, j5, C, j6, fW int32
	var j7, fX, j8, eK, fY, bW, j9, eL, ka, kb, eM, dz, kc, fZ, f0, f1 int32
	var kd, ke, kf, kg, kh, bX, ki, a2, a3, D, cI, dA, cJ, bC, bY, bD int32
	var a4, kj, kk, f2, kl, km, f3, kn, f4, ko, f5, eN, bZ, f6, f7, f8 int32
	var eO, f9, ga, gb, kp, gc, as, dB, kq, gd, ge, gf, gg, gh, gi, cK int32
	var b0, b1, cL, cM, cN, cO, cP, cQ, cR, gj, F, gk, gl, kr, gm, eP int32
	var cS, dC, ks, N, gn, kt, ku, gp, gq, gr, kv, eQ, gs, kw, eR, gt int32
	var kx, cT, gu, dD, gv, gw, eS, gx, b2, gy, ky, cU, kz, eT, kA, kB int32
	var kC, gz, gA, eU, J, kD, gB, kE, kF, kG, gC, kH, eV, eW, kI, gD int32
	var kJ, kK, cV, eX, eY, kL, gE, kM, kN, gF, b3, cW, kO, dE, gG, gH int32
	var gI, O, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, kP int32
	var kQ, kR, gJ, gK, gL, gM, gN, k, gO, eZ, d, c, bi, gP, e, bE int32
	var cX, f, h, g, cY, v, bj, i, j, l, b4, bk, bl, bm, kS, gQ int32
	var cZ, dF, kT, kU, kV, b5, c0, kW, kX, gR, kY, dG, kZ, e0, bF, b6 int32
	var k0, k1, dH, k2, gS, k3, dI, dJ, A, k4, k5, bG, k6, gT, dK, gU int32
	var k7, gV, gW, gX, gY, bH, bn, bI, gZ, c1, g0, e1, at, b7, bo, au int32
	var k8, g1, dL, dM, k9, P, e2, g2, la, e3, g3, g4, e4, e5, lb, g5 int32
	var dN, lc, b8, c2, ld, dO, le, lf, dP, dQ, e6, g6, lg, g7, e7, g8 int32
	var g9, b9, lh, dR, ha, hb, hc, c3, hd, he, c4, e8, hf, hg, bJ, e9 int32
	var li, hh, lj, lk, fa, dS, ll, fb, dT, lm, hi, hj, fc, c5, ln, fd int32
	var fe, ff, dU, dV, c6, dW, lo, lp, lq, dX, lr, ls, lt, hk, c7, fg int32
	var hl, fh, lu, dY, hm, hn, ho, lv, lw, hp, bK, bp, bq, br, av, bL int32
	var bs, lx, fi, dZ, hq, hr, hs, ht, bM, bN, G, bO, z, n, x, o int32
	var p, q, r, ly, hu, hv, fj, c8, s, lz, lA, fk, fl, lB, lC, lD int32
	var hw, hx, fm, lE, lF, fn, lG, fo, hy, lH, fp, fq, lI, fr, lJ, hz int32
	var hA, d0, d1, d2, lK, lL, fs, lM, d3, ft, lN, hB, lO, lP, lQ, hC int32
	var hD, c9, bP, lR, d4, lS, d5, lT, d6, hE, lU, hF, d7, hG, da, d8 int32
	var db, lV, lW, lX, dc, lY, ca, hH, hI, lZ, fu, hJ, d9, l2, hK, hL int32
	var hM, cb, fv, dd, l3, l4, ea, l5, eb, l6, l7, l8, l9, ma, fw, mb int32
	var mc, md, hN, hO, hP, me, mf, mg, mh, mi, mj, mk, hQ, ml, mm, hR int32
	var hS, hT, hU, B, fx, cc, mn, mo, hV, mp, fy, hW, mq, hX, mr, ms int32
	var hY, mt, mu, mv, mw, hZ, mx, h0, h1, ec, my, mz, mA, mB, mC, mD int32
	var mE, fz, mF, mG, mH, h2, mI, cd, mJ, mK, h3, h4, h5, ce, de, df int32
	var mL, dg, dh, Q, mM, aw, mN, mO, mP, mQ, mR, h6, bQ, h7, mS, mT int32
	var h8, h9, mU, mV, mW, mX, ia, di, dj, mY, mZ, m0, ib, ed, ee, ef int32
	var m1, m2, eg, fA, m3, m4, ic, id, eh, cf, ie, ig, dk, dl, ih, m5 int32
	var m6, ii, ij, dm, cg, ei, m7, dn, m8, m9, na, ik, nb, fB, il, im int32
	var in, nc, io, fC, ip, nd, iq, ir, is, ej, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, ne, nf, iF, ch, iG, iH, aQ, iI, iJ, iK int32
	var ng, H, aR, iL, nh, fD, iM, ni, bR, ci, cj, iN, iO, iP, iQ, iR int32
	var fE, do, dp, dq, dr, ds, dt, nj, nk, nl, nm, iS, nn, iT, iU, iV int32
	var iW, iX, iY, fF, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, no, np, bS, ck, cl, bt, cm, cn, bT int32
	var bU, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var nq, nr, ns, ek, nt, I, aS, ax, ay, R, az, bu, aA, aB, aC, S int32
	var K, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, nu, nv, nw, nx int32
	var ny, fG, nz, nA, nB, el, bv, em, en, eo, ep, bV, eq, er, du, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, nC, nD, ji, jj, cD int32
	var cE, nE, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, nF, nG, nH, nI, nJ, nK, w int32
	var nL, nM, nN int32
	var nO, nP, eE, bw, jk, fH, jl, eF, fI, jm, jn, jo, nQ, nR, jp, eG int64
	var nS, nT, jq, fJ, dv, bx, t, L, nU, nV, jr, dw, nW, js, E, fK int64
	var dx, dy, by, jt, cF, fL, ju, jv, cG, cH, aO, aP, eH, eI, aq, ar int64
	_ = mt
	y = 0
	jw = m.G1
	if jw == 2 {
		goto D
	}
	aT = l0
	eE = l1
	fM = y
	fN = y
	fO = y
	fP = y
	bz = y
	fQ = y
	fR = y
	bA = y
	bB = y
	fS = y
	fT = y
	fU = y
	aU = y
	aV = y
	fV = y
	aW = y
	aX = y
	aY = y
	aZ = y
	a0 = y
	a1 = y
	bw = 0
E:
	jX = m.G1
	if jX == 2 {
		goto F
	}
	eJ = y
G:
	j4 = m.G1
	if j4 == 0 {
		goto H
	}
	a2 = fM
	a3 = fN
	D = fO
	cI = fP
	dA = fQ
	cJ = fR
	bC = fS
	bY = fT
	bD = fU
	a4 = fV
I:
	kj = m.G1
	if kj == 0 {
		goto J
	}
	gg = a2
	gh = a3
	gi = bz
	cK = dA
	b0 = bA
	b1 = bB
	cL = aU
	cM = aV
	cN = aW
	cO = aY
	cP = aZ
	cQ = a0
	cR = a1
K:
	gj = gg
	F = gh
	gk = gi
	gl = aX
	jo = bw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = m.G1
	if kr == 0 {
		goto M
	}
	eP = gj
	cS = gk
	dC = gl
	eG = jo
N:
	ks = m.G1
	if ks == 0 {
		goto O
	}
	eX = eP
	eY = dC
	fJ = eG
P:
	kL = m.G1
	gE = 0
	if base.B2i32(kL == gE)|base.B2i32(eJ == gE) != 0 {
		goto Q
	}
	gF = eX
R:
	b3 = gF
	cW = eY
	dv = fJ
t:
	kO = m.G1
	if kO == 0 {
		goto S
	}
	gH = F
	gI = cS
T:
	O = b3
	a5 = gH
	a6 = gI
	a7 = cK
	a8 = b0
	a9 = b1
	ba = cL
	bb = cM
	bc = cN
	bd = cW
	be = cO
	bf = cP
	bg = cQ
	bh = cR
	bx = dv
c:
	kP = m.G1
	if kP == 0 {
		goto U
	}
	gK = O
	gL = a7
	gM = bc
	gN = bd
V:
	k = aT
	t = eE
	gO = gK
	eZ = a5
	d = D
	c = cI
	bi = a6
	gP = gL
	e = cJ
	bE = a8
	cX = a9
	f = bC
	h = bY
	g = bD
	cY = ba
	v = eJ
	bj = bb
	i = a4
	j = gM
	l = gN
	b4 = be
	bk = bf
	bl = bg
	bm = bh
	L = bx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = m.G1
	if kS == 0 {
		goto X
	}
	cZ = gO
	dF = gP
Y:
	kT = m.G1
	if kT == 0 {
		goto Z
	}
	b5 = eZ
	c0 = dF
aa:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(v == 1) != 0 {
		goto ab
	}
	dG = cZ
ac:
	kZ = m.G1
	if kZ == 0 {
		goto ad
	}
	e0 = dG
	bF = b5
	b6 = c0
u:
	k0 = m.G1
	if k0 == 0 {
		goto ae
	}
	dI = e0
	dJ = cX
	A = cY
af:
	k4 = m.G1
	if k4 == 0 {
		goto ag
	}
	gV = dI
	gW = bE
	gX = dJ
	gY = bj
	bH = b4
	bn = bk
	bI = bm
ah:
	gZ = gV
	c1 = bF
	g0 = bi
	e1 = b6
	at = gW
	b7 = gX
	bo = gY
	au = bl
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = m.G1
	if k8 == 0 {
		goto aj
	}
	dL = gZ
	dM = g0
ak:
	k9 = m.G1
	if k9 == 0 {
		goto al
	}
	hb = dL
	hc = c1
	c3 = dM
	hd = e1
	he = at
	c4 = au
am:
	e8 = hb
	hf = hc
	hg = hd
	bJ = he
	e9 = b7
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = m.G1
	if li == 0 {
		goto ao
	}
	fa = hf
	dS = hg
ap:
	ll = m.G1
	if ll == 0 {
		goto aq
	}
	dU = e8
	dV = fa
	c6 = dS
	dW = e9
ar:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(v == 2) != 0 {
		goto as
	}
	dX = dU
at:
	lr = m.G1
	if lr == 0 {
		goto au
	}
	hk = dX
av:
	c7 = hk
	fg = dV
	hl = c6
	fh = dW
aw:
	lu = m.G1
	if lu == 0 {
		goto ax
	}
	hn = hl
	ho = bJ
ay:
	lv = m.G1
	if lv == 0 {
		goto az
	}
	hp = ho
aA:
	bK = c7
	bp = fg
	bq = c3
	br = hn
	av = hp
	bL = fh
	bs = c4
e:
	lx = m.G1
	if lx == 0 {
		goto aB
	}
	hr = bK
	hs = bL
	ht = bo
aC:
	bM = hr
	bN = bp
	G = bq
	bO = br
	z = av
	n = hs
	x = ht
	o = bH
	p = bn
	q = bs
	r = bI
f:
	ly = m.G1
	if ly == 0 {
		goto aD
	}
	fj = bM
	c8 = bN
	s = bO
aE:
	lz = m.G1
	if lz == 0 {
		goto aF
	}
	fl = fj
aG:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(v == 3) != 0 {
		goto aH
	}
aI:
	lD = m.G1
	if lD == 0 {
		goto aJ
	}
	fq = fl
aK:
	lI = m.G1
	if lI != 0 {
		goto aL
	}
	fr = base.B2i32(fq&32 == 0)
aM:
	lJ = m.G1
	if lJ == 0 {
		goto aN
	}
	d0 = fr
	d1 = c8
	d2 = G
	dw = L
aO:
	lK = m.G1
	if lK == 0 {
		goto aP
	}
	d3 = d0
	ft = d2
aQ:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(v == 4) != 0 {
		goto aR
	}
aS:
	lP = m.G1
	if lP == 0 {
		goto aT
	}
	hD = d3
	js = dw
aU:
	c9 = hD
	bP = ft
	E = js
v:
	lR = m.G1
	if lR == 0 {
		goto aV
	}
	d4 = d1
aW:
	lS = m.G1
	if lS == 0 {
		goto aX
	}
	d5 = d4
aY:
	lT = m.G1
	if lT == 0 {
		goto aZ
	}
	da = c9
	d8 = d5
	db = bP
a0:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(v == 5) != 0 {
		goto a1
	}
	dc = d8
a2:
	lY = m.G1
	if lY == 0 {
		goto a3
	}
	ca = da
	hH = dc
	hI = db
a4:
	lZ = m.G1
	if lZ == 0 {
		goto a5
	}
	hL = hH
	hM = hI
a6:
	cb = ca
	fv = hL
	dd = hM
w:
	l3 = m.G1
	if l3 == 0 {
		goto a7
	}
	ea = fv
a8:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(v == 6) != 0 {
		goto a9
	}
	cd = cb
ba:
	mJ = m.G1
	if mJ == 0 {
		goto bb
	}
	h4 = cd
	h5 = ea
bc:
	ce = h4
	de = h5
	df = dd
	dx = E
k:
	mL = m.G1
	if mL == 0 {
		goto bd
	}
be:
	dg = ce
	dh = de
	Q = df
	dy = dx
l:
	mM = m.G1
	if mM == 0 {
		goto bf
	}
	ed = dg
	ee = dh
	ef = Q
	cF = dy
bg:
	m1 = m.G1
	if m1 == 0 {
		goto bh
	}
	eg = ee
	fA = z
bi:
	m3 = m.G1
	if m3 == 0 {
		goto bj
	}
	ic = ed
	id = n
	eh = x
bk:
	cf = ic
	ie = eg
	ig = ef
	dk = fA
	dl = id
	ih = A
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = m.G1
	if m5 == 0 {
		goto bm
	}
	dm = ie
	cg = ig
	ei = ih
bn:
	m7 = m.G1
	if m7 == 0 {
		goto bo
	}
	dn = ei
bp:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(v == 7) != 0 {
		goto bq
	}
	ik = dm
br:
	nb = m.G1
	if nb == 0 {
		goto bs
	}
	il = ik
bt:
	im = il
	in = dn
bu:
	nc = m.G1
	if nc == 0 {
		goto bv
	}
	iv = cf
	iw = im
	ix = dk
	iy = dl
	iz = in
bw:
	iA = iv
	iB = iw
	iC = ix
	iD = iy
	iE = iz
bx:
	ne = m.G1
	if ne == 0 {
		goto by
	}
	iF = iA
bz:
	ch = iF
	iG = iB
	iH = cg
	aQ = iC
	iI = iD
	iJ = iE
	iK = eh
bA:
	ng = m.G1
	if ng == 0 {
		goto bB
	}
	iN = ch
	iO = iG
	iP = iH
	iQ = aQ
	iR = iK
bC:
	fE = iN
	do = iO
	dp = iP
	dq = iQ
	dr = iI
	ds = iJ
	dt = iR
bD:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(v == 8) != 0 {
		goto bE
	}
bF:
	nl = m.G1
	if nl == 0 {
		goto bG
	}
	iV = fE
bH:
	iW = k
	ju = t
	iX = iV
	iY = do
	fF = d
	iZ = c
	i0 = dp
	i1 = s
	i2 = e
	i3 = dq
	i4 = dr
	i5 = f
	i6 = h
	i7 = g
	i8 = ds
	i9 = v
	ja = dt
	jb = i
	jc = j
	jd = l
	je = o
	jf = p
	jg = q
	jh = r
	jv = cF
bI:
	no = m.G1
	if no == 0 {
		goto bJ
	}
bK:
	bS = iW
	cG = ju
	ck = iX
	cl = iY
	bt = fF
	cm = iZ
	cn = i0
	bT = i1
	bU = i2
	co = i3
	cp = i4
	cq = i5
	cr = i6
	cs = i7
	ct = i8
	cu = i9
	cv = ja
	cw = jb
	cx = jc
	cy = jd
	cz = je
	cA = jf
	cB = jg
	cC = jh
	cH = jv
m:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(cu == 9) != 0 {
		goto bL
	}
	ek = ck
bM:
	nt = m.G1
	if nt == 0 {
		goto bN
	}
bO:
	I = bS
	aO = cG
	aS = ek
	ax = cl
	ay = bt
	R = cm
	az = cn
	bu = bT
	aA = bU
	aB = co
	aC = cp
	S = cq
	K = cr
	aD = cs
	aE = ct
	aF = cu
	aG = cv
	aH = cw
	aI = cx
	aJ = cy
	aK = cz
	aL = cA
	aM = cB
	aN = cC
	aP = cH
d:
	nu = m.G1
	if nu == 0 {
		goto bP
	}
bQ:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(aF == 10) != 0 {
		goto bR
	}
	fG = aS
bS:
	nz = m.G1
	if nz == 0 {
		goto bT
	}
bU:
	el = I
	eH = aO
	bv = fG
	em = ax
	en = ay
	eo = R
	ep = az
	bV = aA
	eq = aB
	er = aC
	du = S
	es = K
	et = aD
	eu = aE
	ev = aF
	ew = aG
	ex = aH
	ey = aI
	ez = aJ
	eA = aK
	eB = aL
	eC = aM
	eD = aN
	eI = aP
o:
	nC = m.G1
	if nC == 0 {
		goto bV
	}
bW:
	cD = bv
	cE = bV
g:
	nE = m.G1
	if nE == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 104
	jA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(u)))
	jC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	jF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	jG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(u)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(u)+36))
	jJ = *(*int32)(unsafe.Add(a, uint32(u)+40))
	jK = *(*int32)(unsafe.Add(a, uint32(u)+44))
	jL = *(*int32)(unsafe.Add(a, uint32(u)+48))
	jM = *(*int32)(unsafe.Add(a, uint32(u)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(u)+56))
	jO = *(*int32)(unsafe.Add(a, uint32(u)+60))
	jP = *(*int32)(unsafe.Add(a, uint32(u)+64))
	jQ = *(*int32)(unsafe.Add(a, uint32(u)+68))
	jR = *(*int32)(unsafe.Add(a, uint32(u)+72))
	nO = *(*int64)(unsafe.Add(a, uint32(u)+76))
	jS = *(*int32)(unsafe.Add(a, uint32(u)+84))
	jT = *(*int32)(unsafe.Add(a, uint32(u)+88))
	jU = *(*int32)(unsafe.Add(a, uint32(u)+92))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+96))
	jW = *(*int32)(unsafe.Add(a, uint32(u)+100))
	nP = *(*int64)(unsafe.Add(a, uint32(u)+4))
	aT = jB
	eE = nP
	fM = jC
	fN = jD
	fO = jE
	fP = jG
	bz = jH
	fQ = jF
	fR = jI
	bA = jJ
	bB = jK
	fS = jL
	fT = jM
	fU = jN
	aU = jO
	aV = jP
	fV = jQ
	aW = jR
	aX = jS
	aY = jT
	aZ = jU
	a0 = jV
	a1 = jW
	bw = nO
	goto E
a:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = ap
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = aj
	*(*int64)(unsafe.Add(a, uint32(w)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+100)) = ao
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 104
	m.StepsLeft = b
	return 0
F:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	eJ = j3
	goto G
H:
	j5 = m.G0
	C = j5 - 128
	m.G0 = C
	j6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(C)+10)) = uint16(j6)
	fW = *(*int32)(unsafe.Add(a, uint32(aT)))
	j7 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+16)))
	eK = j7 + j8*48
	fY = eK + 8
	bW = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	j9 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+21)))
	if eL&2 != 0 {
		goto bY
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+28)))
	if kb&128 != 0 {
		goto bZ
	}
	f0 = C + 16
	f1 = 0
	base.MemoryFill(m, f0, f1, int32(72))
	kd = 3
	*(*uint16)(unsafe.Add(a, uint32(C)+71)) = uint16(kd)
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = 65539
	ke = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+68)) = uint16(ke)
	kf = 5
	*(*uint8)(unsafe.Add(a, uint32(C)+70)) = uint8(kf)
	*(*uint16)(unsafe.Add(a, uint32(C)+14)) = uint16(f1)
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bW
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+38)))
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(kg)
	kh = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = kh
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = C + 12
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 10
	bX = f0
h:
	ki = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	a2 = 0
	a3 = eL
	D = fX
	cI = bX
	dA = ki
	cJ = C
	bC = fY
	bY = bW
	bD = fW
	a4 = j9
	goto I
bY:
	ka = *(*int32)(unsafe.Add(a, uint32(fY)+36))
	bX = ka
	goto h
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if eL&1 == 0 {
		bX = eM
		goto h
	}
	if eM == 0 {
		goto b0
	}
	dz = eM
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+55)))
	if kc&3 == 2 {
		bX = dz
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	if fZ != 0 {
		dz = fZ
		goto b1
	}
	bX = 0
	goto h
b0:
	bX = 0
	goto h
J:
	if dA != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = dA
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+40)))
	f2 = kk & 4128
	if f2 != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = f2
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bD)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(km)+33)))
	kn = base.B2i32(f3&128 == 0)
	if f3&128 == 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = kn
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	f4 = a3 & 147
	if f4 != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = f4
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+12)))
	f5 = ko & 16
	if f5 != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = f5
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(bY)+38)))
	if 11 <= bZ {
		goto b2
	}
	gc = 0
b3:
	as = base.I32_extend16_s(gc)
	dB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kq = base.B2i32(dB <= 0)
	if dB <= 0 {
		O = a2
		a5 = eN
		a6 = bZ
		a7 = kq
		a8 = dB
		a9 = as
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	if as < -6 {
		goto b4
	}
	gd = 44
b5:
	ge = bZ + as
	gf = 43 - as
	gg = gf
	gh = eN
	gi = bZ
	cK = as + base.B2i32(uint32(as) < 93)
	b0 = eN + dB*48
	b1 = as
	cL = ge + 28
	cM = gd
	cN = ge - 25
	cO = gf + 17943680
	cP = base.B2i32(as < 12)
	cQ = as + 17943637
	cR = base.B2i32(74 < uint32(as))
	goto K
b2:
	jk = base.I64_extend_i32_s(bZ)
	f6 = 40
	if 256 <= uint32(bZ) {
		goto b6
	}
	eO = f6
	eF = jk
b7:
	if 16 <= uint64(eF) {
		goto b8
	}
	gb = eO
	jn = eF
b9:
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(jn)&7<<1)+uint32(_consts[37]))))
	gc = gb + kp - 43
	goto b3
b6:
	f7 = f6
	fH = jk
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int64(uint64(fH) >> 4)
	f8 = f7 + 40
	if 4095 < uint64(fH) {
		f7 = f8
		fH = jl
		goto ca
	}
	eO = f8
	eF = jl
	goto b7
b8:
	f9 = eO
	fI = eF
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = int64(uint64(fI) >> 1)
	ga = f9 + 10
	if 31 < uint64(fI) {
		f9 = ga
		fI = jm
		goto cb
	}
	gb = ga
	jn = jm
	goto b9
b4:
	gd = 43
	goto b5
M:
	nQ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	gm = F + 32
	nR = *(*int64)(unsafe.Add(a, uint32(gm)))
	jp = nQ & nR
	eP = 0
	cS = gm
	dC = base.B2i32(jp != 0)
	eG = jp
	goto N
O:
	if dC != 0 {
		b3 = eP
		cW = dC
		dv = eG
		goto t
	}
	N = 0
	gn = *(*int32)(unsafe.Add(a, uint32(F)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if gn != kt {
		J = N
		goto b
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if ku&130 == 0 {
		J = N
		goto b
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+12)))
	if gp&88 == 0 {
		goto x
	}
	gq = *(*int32)(unsafe.Add(a, uint32(F)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if gr&3 == 0 {
		J = N
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(gq)+36))
	if kv != gn {
		J = N
		goto b
	}
	if gp&24 == 0 {
		goto x
	}
	if gr&2 != 0 {
		J = N
		goto b
	}
x:
	nS = *(*int64)(unsafe.Add(a, uint32(F)+32))
	if nS&0 != 0 {
		J = N
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if eQ < 0 {
		J = N
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	eR = int32(*(*int8)(unsafe.Add(a, uint32(kw+eQ*12)+5)))
	gt = *(*int32)(unsafe.Add(a, uint32(F)))
	kx = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	m.StepsLeft = b - 1
	cT = Fn2311(m, kx)
	a = m.M
	b = m.StepsLeft
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+16))
	if gu != 0 {
		goto cc
	}
	if cT == 0 {
		goto i
	}
	eS = cT
cd:
	if eS < 66 {
		goto i
	}
	if eS != 66 {
		goto ce
	}
	if eR != 66 {
		J = N
		goto b
	}
i:
	gx = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	if gx != 0 {
		goto cf
	}
cg:
	eU = 1
y:
	J = eU
b:
	kD = base.B2i32(J == 0)
	if J == 0 {
		b3 = N
		cW = kD
		dv = eG
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = 0
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = gB
	*(*uint16)(unsafe.Add(a, uint32(D)+24)) = uint16(gB)
	kE = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(kE))) = F
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+43)))
	if kF != 2 {
		goto ch
	}
ci:
	gC = cN
cj:
	kH = 43
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(kH)
	eV = base.I32_extend16_s(gC)
	eW = 0
	kI = base.B2i32(eW < eV)
	if eW < eV {
		goto ck
	}
	gD = eW
cl:
	*(*uint16)(unsafe.Add(a, uint32(D)+18)) = uint16(gD)
	if 43 <= b1 {
		goto cm
	}
	if cP != 0 {
		cV = cM
		goto p
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cV = kK + 43
p:
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 16384
	*(*uint16)(unsafe.Add(a, uint32(D)+20)) = uint16(cV)
	nT = *(*int64)(unsafe.Add(a, uint32(cS)))
	jq = nT | eE
	*(*int64)(unsafe.Add(a, uint32(D))) = jq
	eX = cV
	eY = kI
	fJ = jq
	goto P
cc:
	m.StepsLeft = b - 1
	dD = Fn2311(m, gu)
	a = m.M
	b = m.StepsLeft
	if cT < 65 {
		goto z
	}
	if dD < 65 {
		goto z
	}
	gv = 67
	if base.B2i32(uint32(cT) < uint32(gv))&base.B2i32(uint32(dD) < uint32(gv)) != 0 {
		goto i
	}
	if 66 < eR {
		goto i
	}
	J = N
	goto b
z:
	if dD < 65 {
		goto cn
	}
	gw = dD
co:
	eS = gw | 64
	goto cd
cn:
	gw = cT
	goto co
ce:
	if 66 < eR {
		goto i
	}
	J = N
	goto b
cf:
	b2 = gx
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+50)))
	if gy == 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	cU = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*int16)(unsafe.Add(a, uint32(cU+ky))))
	if kz == eQ {
		goto cr
	}
	gz = cU + 2
	if gy<<1 != gz {
		cU = gz
		goto cq
	}
q:
	gA = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if gA != 0 {
		b2 = gA
		goto cp
	}
	goto cg
cr:
	eT = 0
	if cU == eT {
		eU = eT
		goto y
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+55)))
	if kA&128 == 0 {
		goto q
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kC = int32(*(*int16)(unsafe.Add(a, uint32(kB+cU+2))))
	if kC <= 20 {
		goto q
	}
	eU = eT
	goto y
ch:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+29)))
	if kG&64 == 0 {
		gC = cL
		goto cj
	}
	goto ci
ck:
	gD = eV
	goto cl
cm:
	if cR != 0 {
		cV = cK
		goto p
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cV = b1 + kJ
	goto p
Q:
	m.StepsLeft = b - 1
	kM = Fn2494(m, aT, D)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		T = aT
		aq = eE
		U = eX
		V = F
		W = D
		X = cI
		Y = cS
		Z = cK
		aa = cJ
		ab = b0
		ac = b1
		ad = bC
		ae = bY
		af = bD
		ag = cL
		ah = cM
		ai = a4
		aj = cN
		ak = eY
		al = cO
		am = cP
		an = cQ
		ao = cR
		ar = fJ
		ap = 0
		goto a
	}
	gF = kM
	goto R
S:
	if b3 != 0 {
		O = b3
		a5 = F
		a6 = cS
		a7 = cK
		a8 = b0
		a9 = b1
		ba = cL
		bb = cM
		bc = cN
		bd = cW
		be = cO
		bf = cP
		bg = cQ
		bh = cR
		bx = dv
		goto c
	}
	dE = F + 48
	gG = base.B2i32(uint32(dE) < uint32(b0))
	if uint32(dE) < uint32(b0) {
		gj = b3
		F = dE
		gk = gG
		gl = cW
		jo = dv
		goto L
	}
	gH = dE
	gI = gG
	goto T
U:
	if O != 0 {
		cD = O
		cE = cJ
		goto g
	}
	kQ = base.B2i32(cI == 0)
	if cI == 0 {
		cD = O
		cE = cJ
		goto g
	}
	kR = base.B2i32(a4 == bD+80)
	if a4 == bD+80 {
		goto cs
	}
	gJ = 0
ct:
	gK = kR
	gL = kQ
	gM = 1
	gN = gJ
	goto V
cs:
	gJ = a4
	goto ct
X:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cZ = gQ
	dF = base.B2i32(gQ == 0)
	goto Y
Z:
	if dF != 0 {
		e0 = cZ
		bF = eZ
		b6 = dF
		goto u
	}
	kU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	b5 = kV
	c0 = kU
	goto aa
ab:
	m.StepsLeft = b - 1
	kX = Fn2495(m, c0, b5, i, cZ)
	a = m.M
	b = m.StepsLeft
	gR = 1
	kY = m.G1
	if kY == gR {
		T = k
		aq = t
		U = cZ
		V = b5
		W = d
		X = c
		Y = bi
		Z = c0
		aa = e
		ab = bE
		ac = cX
		ad = f
		ae = h
		af = g
		ag = cY
		ah = bj
		ai = i
		aj = j
		ak = l
		al = b4
		am = bk
		an = bl
		ao = bm
		ar = L
		ap = gR
		goto a
	}
	dG = kX
	goto ac
ad:
	if dG != 0 {
		e0 = dG
		bF = b5
		b6 = c0
		goto u
	}
	el = k
	eH = t
	bv = 0
	em = b5
	en = d
	eo = c
	ep = bi
	bV = e
	eq = bE
	er = cX
	du = f
	es = h
	et = g
	eu = cY
	ev = v
	ew = bj
	ex = i
	ey = j
	ez = l
	eA = b4
	eB = bk
	eC = bl
	eD = bm
	eI = L
	goto o
ae:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if k1&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = t
		dH = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(dH)
		k2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		gS = int32(*(*uint16)(unsafe.Add(a, uint32(k2))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = dH
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
		*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(gS)
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = dH
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(dH)
		k3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
		dI = k3 & 4
		dJ = 1
		A = gS
		goto af
	}
	el = k
	eH = t
	bv = 0
	em = bF
	en = d
	eo = c
	ep = bi
	bV = e
	eq = bE
	er = cX
	du = f
	es = h
	et = g
	eu = cY
	ev = v
	ew = bj
	ex = i
	ey = j
	ez = l
	eA = b4
	eB = bk
	eC = bl
	eD = bm
	eI = L
	goto o
ag:
	if dI != 0 {
		bM = dI
		bN = bF
		G = bi
		bO = b6
		z = bE
		n = dJ
		x = bj
		o = b4
		p = bk
		q = bl
		r = bm
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = *(*int32)(unsafe.Add(a, uint32(k5)+8))
	k6 = base.B2i32(bG == 0)
	if bG == 0 {
		bM = k6
		bN = bF
		G = bi
		bO = b6
		z = bE
		n = dJ
		x = bj
		o = bG
		p = bk
		q = bl
		r = bm
		goto f
	}
	gT = 1
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	gU = base.B2i32(dK <= 0)
	if dK <= 0 {
		bM = gU
		bN = bF
		G = bi
		bO = b6
		z = dK
		n = gT
		x = bj
		o = bG
		p = bk
		q = bl
		r = bm
		goto f
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gV = gU
	gW = dK
	gX = gT
	gY = 0
	bH = bG
	bn = k7
	bI = bG + 8
	goto ah
aj:
	g1 = *(*int32)(unsafe.Add(a, uint32(bI+bo<<4)))
	dL = base.B2i32(g1 == 0)
	dM = g1
	goto ak
al:
	if dL != 0 {
		bK = dL
		bp = c1
		bq = dM
		br = e1
		av = at
		bL = b7
		bs = au
		goto e
	}
	P = dM
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g2 = base.B2i32(e2&532480 == 0)
	if e2&532480 == 0 {
		goto cv
	}
	if e2&524288 != 0 {
		goto cw
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	g3 = base.B2i32(e3 != 114)
	if e3 != 114 {
		g5 = e3
		dN = g3
		goto A
	}
	g4 = g3
	e4 = P + 12
cx:
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if e5 != 0 {
		P = e5
		goto cu
	}
	bK = e4
	bp = c1
	bq = e5
	br = g4
	av = at
	bL = b7
	bs = au
	goto e
A:
	switch g5&255 - 168 {
	case 0, 2:
		goto cy
	default:
	}
cz:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lh = base.B2i32(b9 == 0)
	if b9 == 0 {
		bK = lh
		bp = b9
		bq = P
		br = dN
		av = at
		bL = b7
		bs = au
		goto e
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	ha = base.B2i32(dR == 0)
	if dR == 0 {
		bK = dR
		bp = b9
		bq = P
		br = ha
		av = at
		bL = b7
		bs = au
		goto e
	}
	hb = dR
	hc = b9
	c3 = P
	hd = ha
	he = 0
	c4 = b9 + 8
	goto am
cv:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	g5 = lb
	dN = g2
	goto A
cw:
	la = *(*int32)(unsafe.Add(a, uint32(P)+20))
	g4 = g2
	e4 = la + 8
	goto cx
cy:
	lc = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if bn != lc {
		goto cz
	}
	b8 = 0
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(P)+32)))
	ld = base.B2i32(c2 < b8)
	if c2 < b8 {
		bM = ld
		bN = c1
		G = c2
		bO = dN
		z = at
		n = b8
		x = bo
		o = bH
		p = bn
		q = au
		r = bI
		goto f
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	le = base.B2i32(dO == 0)
	if dO == 0 {
		bK = le
		bp = dO
		bq = c2
		br = dN
		av = at
		bL = b8
		bs = au
		goto e
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = c2 & 65535
	dQ = lf
	e6 = dO
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	lg = base.B2i32(dP == g6)
	if dP == g6 {
		bM = dQ
		bN = e6
		G = dP
		bO = lg
		z = at
		n = b8
		x = bo
		o = bH
		p = bn
		q = au
		r = bI
		goto f
	}
	g7 = dQ + 2
	e7 = e6 - 1
	g8 = 0
	g9 = base.B2i32(e7 == g8)
	if g9 == g8 {
		dQ = g7
		e6 = e7
		goto cA
	}
	bK = g7
	bp = e7
	bq = dP
	br = g9
	av = at
	bL = b8
	bs = au
	goto e
ao:
	hh = bJ << 1
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(hh+lj))))
	fa = hh
	dS = base.B2i32(lk != 65534)
	goto ap
aq:
	if dS != 0 {
		c7 = e8
		fg = fa
		hl = dS
		fh = e9
		goto aw
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c4+bJ<<4)))
	dT = c3
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+5)))
	if lm&32 == 0 {
		hj = dT
		goto cC
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	if hi != 0 {
		dT = hi
		goto cB
	}
	hj = 0
cC:
	fc = 0
	if fb == fc {
		fe = fb
		ff = fc
		goto B
	}
	c5 = fb
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+5)))
	if ln&32 == 0 {
		fe = c5
		ff = c5
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if fd != 0 {
		c5 = fd
		goto cD
	}
	fe = fd
	ff = 0
B:
	dU = hj
	dV = fe
	c6 = ff
	dW = fc
	goto ar
as:
	m.StepsLeft = b - 1
	lp = Fn2391(m, 0, dU, c6, bn)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		T = k
		aq = t
		U = dU
		V = dV
		W = d
		X = c
		Y = c3
		Z = c6
		aa = e
		ab = bJ
		ac = dW
		ad = f
		ae = h
		af = g
		ag = A
		ah = bo
		ai = i
		aj = j
		ak = l
		al = bH
		am = bn
		an = c4
		ao = bI
		ar = L
		ap = 2
		goto a
	}
	dX = lp
	goto at
au:
	ls = base.B2i32(dX == 0)
	if dX == 0 {
		bM = ls
		bN = dV
		G = c3
		bO = c6
		z = bJ
		n = dW
		x = bo
		o = bH
		p = bn
		q = c4
		r = bI
		goto f
	}
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	hk = lt
	goto av
ax:
	dY = bJ + 1
	hm = base.B2i32(uint32(dY) < uint32(c7&65535))
	if uint32(dY) < uint32(c7&65535) {
		e8 = c7
		hf = fg
		hg = hm
		bJ = dY
		e9 = fh
		goto an
	}
	hn = hm
	ho = dY
	goto ay
az:
	lw = *(*int32)(unsafe.Add(a, uint32(bH)))
	hp = lw
	goto aA
aB:
	fi = 1
	dZ = bo + fi
	hq = base.B2i32(dZ < av)
	if dZ < av {
		gZ = hq
		c1 = bp
		g0 = bq
		e1 = br
		at = av
		b7 = fi
		bo = dZ
		au = bs
		goto ai
	}
	hr = hq
	hs = fi
	ht = dZ
	goto aC
aD:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hv = 3
	fj = hu
	c8 = base.B2i32(hu&hv != hv)
	s = base.I32_extend16_s(A)
	goto aE
aF:
	if c8 != 0 {
		fq = fj
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 256
	lA = s + 16
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(lA)
	if n != 0 {
		goto cE
	}
	fk = j
cF:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(fk)
	fl = fk
	goto aG
cE:
	fk = 0
	goto cF
aH:
	m.StepsLeft = b - 1
	Fn2496(m, i, d, s)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		T = k
		aq = t
		U = fl
		V = c8
		W = d
		X = c
		Y = G
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = L
		ap = 3
		goto a
	}
	goto aI
aJ:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+13)))
	hx = 0
	fm = base.B2i32(hw&4 == hx)
	if fm == hx {
		goto cG
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	fp = lH & 4
	if fp != 0 {
		iW = k
		ju = t
		iX = fp
		iY = fm
		fF = d
		iZ = c
		i0 = G
		i1 = s
		i2 = e
		i3 = z
		i4 = n
		i5 = f
		i6 = h
		i7 = g
		i8 = A
		i9 = v
		ja = x
		jb = i
		jc = j
		jd = l
		je = o
		jf = p
		jg = q
		jh = r
		jv = L
		goto bI
	}
	bS = k
	cG = t
	ck = fp
	cl = fm
	bt = d
	cm = c
	cn = G
	bT = s
	bU = e
	co = z
	cp = n
	cq = f
	cr = h
	cs = g
	ct = A
	cu = v
	cv = x
	cw = i
	cx = j
	cy = l
	cz = o
	cA = p
	cB = q
	cC = r
	cH = L
	goto m
cG:
	if hw&64 != 0 {
		goto cH
	}
cI:
	lF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+5)))
	fo = lG & 32
	if fo != 0 {
		bS = k
		cG = t
		ck = fn
		cl = fo
		bt = d
		cm = c
		cn = G
		bT = s
		bU = e
		co = z
		cp = n
		cq = f
		cr = h
		cs = g
		ct = A
		cu = v
		cv = x
		cw = i
		cx = j
		cy = l
		cz = o
		cA = p
		cB = q
		cC = r
		cH = L
		goto m
	}
	hy = *(*int32)(unsafe.Add(a, uint32(fn)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hy
	bS = k
	cG = t
	ck = hy
	cl = fo
	bt = d
	cm = c
	cn = G
	bT = s
	bU = e
	co = z
	cp = n
	cq = f
	cr = h
	cs = g
	ct = A
	cu = v
	cv = x
	cw = i
	cx = j
	cy = l
	cz = o
	cA = p
	cB = q
	cC = r
	cH = L
	goto m
cH:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = lE | 33554432
	goto cI
aL:
	fr = fq
	goto aM
aN:
	if fr != 0 {
		nU = *(*int64)(unsafe.Add(a, uint32(c)+64))
		nV = *(*int64)(unsafe.Add(a, uint32(f)+24))
		jr = nU & nV
		*(*int64)(unsafe.Add(a, uint32(e))) = jr
		hz = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hA = 0
		d0 = hA
		d1 = hz
		d2 = base.B2i32(hz == hA)
		dw = jr
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	ce = 576
	de = c8
	df = G
	dx = L
	goto k
aP:
	if d2 != 0 {
		c9 = d0
		bP = d2
		E = dw
		goto v
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	fs = lL & 32
	if fs != 0 {
		c9 = d0
		bP = fs
		E = dw
		goto v
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = lM
	ft = fs
	goto aQ
aR:
	hB = 0
	m.StepsLeft = b - 1
	Fn2452(m, d3, c, d1, e, hB, hB)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		T = k
		aq = t
		U = d3
		V = d1
		W = d
		X = c
		Y = ft
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = dw
		ap = 4
		goto a
	}
	goto aS
aT:
	nW = *(*int64)(unsafe.Add(a, uint32(e)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if lQ&88 != 0 {
		goto cJ
	}
	hC = l
cK:
	hD = hC
	js = nW
	goto aU
cJ:
	hC = 0
	goto cK
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 512
	d4 = base.B2i32(E == int64(-9223372036854775807-1))
	goto aW
aX:
	if d4 != 0 {
		cb = c9
		fv = d4
		dd = bP
		goto w
	}
	d5 = base.B2i32(E != 0)
	goto aY
aZ:
	if d5 != 0 {
		ca = c9
		hH = d5
		hI = bP
		goto a4
	}
	d6 = 576
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	lU = base.B2i32(hE&128 == 0)
	if hE&128 == 0 {
		ce = d6
		de = lU
		df = bP
		dx = E
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if hF != 0 {
		ce = d6
		de = hF
		df = bP
		dx = E
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[38]))
	hG = base.B2i32(d7 == 0)
	if d7 == 0 {
		dg = d6
		dh = d7
		Q = hG
		dy = E
		goto l
	}
	da = d6
	d8 = d7
	db = hG
	goto a0
a1:
	m.StepsLeft = b - 1
	lW = m.T0[d8].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		T = k
		aq = t
		U = da
		V = d8
		W = d
		X = c
		Y = db
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = E
		ap = 5
		goto a
	}
	dc = lW
	goto a2
a3:
	if dc != 0 {
		ce = da
		de = dc
		df = db
		dx = E
		goto k
	}
	dg = da
	dh = dc
	Q = db
	dy = E
	goto l
a5:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hJ = 0
	d9 = base.B2i32(fu&2048 == hJ)
	if d9 == hJ {
		goto cL
	}
cM:
	hK = base.B2i32(ca == 0)
	if ca == 0 {
		dg = ca
		dh = hK
		Q = d9
		dy = E
		goto l
	}
	hL = hK
	hM = d9
	goto a6
cL:
	l2 = base.B2i32(fu&1024 == 0)
	if fu&1024 == 0 {
		cb = ca
		fv = l2
		dd = d9
		goto w
	}
	goto cM
a7:
	l4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ea = l4
	goto a8
a9:
	eb = 0
	l6 = m.G1
	if l6 == 2 {
		goto cN
	}
	hN = eb
	hO = eb
	hP = eb
cO:
	me = m.G1
	if me == 2 {
		goto cP
	}
	hQ = eb
cQ:
	ml = m.G1
	if ml == 0 {
		goto cR
	}
	hU = g
	B = hN
	fx = hO
	cc = hP
cS:
	mn = m.G1
	if mn == 0 {
		goto cT
	}
cU:
	ms = m.G1
	hY = 0
	if base.B2i32(ms == hY)|base.B2i32(hQ == hY) != 0 {
		goto cV
	}
cW:
	mv = m.G1
	if mv == 0 {
		goto cX
	}
	h1 = cc
cY:
	ec = h1
r:
	my = m.G1
	if my == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mI = m.G1
	if mI == 1 {
		T = k
		aq = t
		U = cb
		V = ea
		W = d
		X = c
		Y = dd
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = E
		ap = 6
		goto a
	}
	cd = h2
	goto ba
cN:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 12
	ma = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fw)))
	mc = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	md = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	hN = mb
	hO = md
	hP = mc
	goto cO
c0:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = 0
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = B
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = fx
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 12
	h2 = 0
	goto C
cP:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	hQ = mk
	goto cQ
cR:
	mm = m.G0
	hR = mm - 48
	m.G0 = hR
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hU = base.B2i32(hT == hS)
	B = hR
	fx = hT
	cc = hS
	goto cS
cT:
	if hU != 0 {
		ec = cc
		goto r
	}
	if cb != 0 {
		goto s
	}
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	if mo&2048 != 0 {
		goto s
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if hV == 0 {
		ec = cc
		goto r
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = mp
	hW = hV
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = int32(*(*int16)(unsafe.Add(a, uint32(fy))))
	if 63 <= mq {
		goto s
	}
	hX = hW - 1
	if hX != 0 {
		fy = fy + 2
		hW = hX
		goto c1
	}
	ec = cc
	goto r
s:
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = fK
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = ea
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = fK
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1174
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1125
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = B + 32
	mr = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+44)) = uint16(mr)
	goto cU
cV:
	m.StepsLeft = b - 1
	mt = Fn2079(m, B, fx)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		goto c0
	}
	goto cW
cX:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+44)))
	if mw != 0 {
		goto c2
	}
	hZ = 64
c3:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+45)))
	if mx != 0 {
		goto c4
	}
	h0 = hZ
c5:
	h1 = h0
	goto cY
c2:
	hZ = 67108864
	goto c3
c4:
	h0 = 0
	goto c5
cZ:
	m.G0 = B + 48
	h2 = ec
	goto C
bb:
	mK = base.B2i32(cd == 0)
	if cd == 0 {
		dg = cd
		dh = mK
		Q = dd
		dy = E
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h4 = h3 | cd
	h5 = h3
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ce
	goto be
bf:
	if n == 0 {
		di = j
		dj = Q
		goto n
	}
	aw = 0
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if mN&128 != 0 {
		di = aw
		dj = Q
		goto n
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if mO != 0 {
		di = aw
		dj = Q
		goto n
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if mP&2 != 0 {
		di = aw
		dj = Q
		goto n
	}
	by = *(*int64)(unsafe.Add(a, uint32(e)))
	mQ = base.B2i32(by != 0)
	if by != 0 {
		I = k
		aO = t
		aS = aw
		ax = mQ
		ay = d
		R = c
		az = Q
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	h6 = mR & 4
	if h6 != 0 {
		I = k
		aO = t
		aS = aw
		ax = h6
		ay = d
		R = c
		az = Q
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(h)+40)))
	h7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	mS = base.B2i32(bQ <= h7)
	if bQ <= h7 {
		I = k
		aO = t
		aS = aw
		ax = mS
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	h8 = mT & 4
	if h8 != 0 {
		I = k
		aO = t
		aS = aw
		ax = h8
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	mU = base.B2i32(h9 == 0)
	if h9 == 0 {
		I = k
		aO = t
		aS = aw
		ax = mU
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(g)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+120)))
	ia = mX & 32
	if ia != 0 {
		I = k
		aO = t
		aS = aw
		ax = ia
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	di = aw
	dj = bQ
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(di)
	mY = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	mZ = int32(*(*int16)(unsafe.Add(a, uint32(h)+40)))
	m0 = base.I32_div_s(mY*15, mZ)
	ib = A + m0 + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(ib)
	jt = *(*int64)(unsafe.Add(a, uint32(e)))
	ed = ib
	ee = base.B2i32(jt == 0)
	ef = dj
	cF = jt
	goto bg
bh:
	if ee != 0 {
		fE = ed
		do = ee
		dp = ef
		dq = z
		dr = n
		ds = A
		dt = x
		goto bD
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	eg = base.B2i32(m2 <= 0)
	fA = s + 16
	goto bi
bj:
	if eg != 0 {
		ch = ed
		iG = eg
		iH = ef
		aQ = fA
		iI = n
		iJ = A
		iK = x
		goto bA
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ic = 12
	id = 0
	eh = m4
	goto bk
bm:
	m6 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ii = m6 + cf
	ij = *(*int32)(unsafe.Add(a, uint32(ii-12)))
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = fL
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = fL
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = fL
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 1171
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = eh
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = e + 88
	dm = ij
	cg = ii
	ei = base.B2i32(ij == 0)
	goto bn
bo:
	if ei != 0 {
		im = dm
		in = ei
		goto bu
	}
	dn = e + 96
	goto bp
bq:
	m.StepsLeft = b - 1
	m9 = Fn1763(m, dn, dm)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		T = k
		aq = t
		U = cf
		V = dm
		W = d
		X = c
		Y = cg
		Z = s
		aa = e
		ab = dk
		ac = dl
		ad = f
		ae = h
		af = g
		ag = dn
		ah = eh
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = cF
		ap = 7
		goto a
	}
	ik = m9
	goto br
bs:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	if fB != 0 {
		iA = cf
		iB = fB
		iC = dk
		iD = dl
		iE = dn
		goto bx
	}
	il = fB
	goto bt
bv:
	io = cf + 48
	fC = int32(*(*int16)(unsafe.Add(a, uint32(cg-4))))
	ip = base.B2i32(fC <= 0)
	if fC <= 0 {
		goto c6
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if nd&130 != 0 {
		goto c7
	}
	iq = -1
c8:
	ir = iq
c9:
	is = ir + dk
	ej = dl + 1
	it = *(*int32)(unsafe.Add(a, uint32(g)+92))
	iu = base.B2i32(ej < it)
	if ej < it {
		cf = io
		ie = iu
		ig = cg
		dk = is
		dl = ej
		ih = ip
		goto bl
	}
	iv = io
	iw = iu
	ix = is
	iy = ej
	iz = ip
	goto bw
c6:
	ir = fC
	goto c9
c7:
	iq = -20
	goto c8
by:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	iF = nf
	goto bz
bB:
	H = base.I32_extend16_s(ch)
	aR = base.I32_extend16_s(aQ)
	iL = base.B2i32(H < aR)
	if iL == 0 {
		goto da
	}
	if H+49 < aR {
		goto db
	}
	if H+31 < aR {
		goto dc
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aR-H)+uint32(_consts[40]))))
	bR = aQ + ni
	ci = H
	cj = aQ
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bR)
	iN = bR
	iO = ci
	iP = aR
	iQ = cj
	iR = iL
	goto bC
da:
	nh = base.B2i32(aR+49 < H)
	if aR+49 < H {
		bR = ch
		ci = H
		cj = nh
		goto j
	}
	fD = base.B2i32(H <= aR+31)
	if fD != 0 {
		iM = int32(*(*uint8)(unsafe.Add(a, uint32(H-aR)+uint32(_consts[40]))))
		bR = iM + ch
		ci = iM
		cj = fD
		goto j
	}
	bR = ch + 1
	ci = H
	cj = fD
	goto j
db:
	bR = aQ
	ci = H
	cj = aQ
	goto j
dc:
	bR = aQ + 1
	ci = H
	cj = aQ
	goto j
bE:
	m.StepsLeft = b - 1
	Fn2496(m, i, d, s)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		T = k
		aq = t
		U = fE
		V = do
		W = d
		X = c
		Y = dp
		Z = s
		aa = e
		ab = dq
		ac = dr
		ad = f
		ae = h
		af = g
		ag = ds
		ah = dt
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = cF
		ap = 8
		goto a
	}
	goto bF
bG:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if nm&16 == 0 {
		goto dd
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nn = base.B2i32(iS == 0)
	if iS != 0 {
		*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(s)
		I = k
		aO = t
		aS = nn
		ax = do
		ay = d
		R = c
		az = dp
		bu = s
		aA = e
		aB = dq
		aC = dr
		S = f
		K = h
		aD = g
		aE = ds
		aF = v
		aG = dt
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = cF
		goto d
	}
dd:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	iU = base.B2i32(iT&4 == 0)
	if iT&4 == 0 {
		bS = k
		cG = t
		ck = iU
		cl = do
		bt = d
		cm = c
		cn = dp
		bT = s
		bU = e
		co = dq
		cp = dr
		cq = f
		cr = h
		cs = g
		ct = ds
		cu = v
		cv = dt
		cw = i
		cx = j
		cy = l
		cz = o
		cA = p
		cB = q
		cC = r
		cH = cF
		goto m
	}
	iV = iU
	goto bH
bJ:
	np = 0
	*(*uint16)(unsafe.Add(a, uint32(fF)+22)) = uint16(np)
	goto bK
bL:
	m.StepsLeft = b - 1
	nr = Fn2494(m, bS, bt)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		T = bS
		aq = cG
		U = ck
		V = cl
		W = bt
		X = cm
		Y = cn
		Z = bT
		aa = bU
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = ct
		ah = cv
		ai = cw
		aj = cx
		ak = cy
		al = cz
		am = cA
		an = cB
		ao = cC
		ar = cH
		ap = 9
		goto a
	}
	ek = nr
	goto bM
bN:
	*(*uint16)(unsafe.Add(a, uint32(bt)+22)) = uint16(bT)
	if ek != 0 {
		cD = ek
		cE = bU
		goto g
	}
	goto bO
bP:
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(nv)
	goto bQ
bR:
	m.StepsLeft = b - 1
	nx = Fn2497(m, I, S, R, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		T = I
		aq = aO
		U = aS
		V = ax
		W = ay
		X = R
		Y = az
		Z = bu
		aa = aA
		ab = aB
		ac = aC
		ad = S
		ae = K
		af = aD
		ag = aE
		ah = aG
		ai = aH
		aj = aI
		ak = aJ
		al = aK
		am = aL
		an = aM
		ao = aN
		ar = aP
		ap = 10
		goto a
	}
	fG = nx
	goto bS
bT:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if nA != 1 {
		el = I
		eH = aO
		bv = fG
		em = ax
		en = ay
		eo = R
		ep = az
		bV = aA
		eq = aB
		er = aC
		du = S
		es = K
		et = aD
		eu = aE
		ev = aF
		ew = aG
		ex = aH
		ey = aI
		ez = aJ
		eA = aK
		eB = aL
		eC = aM
		eD = aN
		eI = aP
		goto o
	}
	nB = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = nB | 256
	goto bU
bV:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(du)+13)))
	ji = nD & 3
	if ji != 0 {
		cD = bv
		cE = bV
		goto g
	}
	if bv != 0 {
		cD = bv
		cE = bV
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	if jj != 0 {
		k = el
		t = eH
		gO = bv
		eZ = em
		d = en
		c = jj
		bi = ep
		gP = ji
		e = bV
		bE = eq
		cX = er
		f = du
		h = es
		g = et
		cY = eu
		v = ev
		bj = ew
		i = ex
		j = ey + 1
		l = ez
		b4 = eA
		bk = eB
		bl = eC
		bm = eD
		L = eI
		goto W
	}
	goto bW
bX:
	m.G0 = cE + 128
	m.StepsLeft = b
	return cD
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fH, fI, fJ, fK, fL, af, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var h, j, l, n, g, dE, bV, dF, ak, fV, fW, fX, fY, fZ, f0, f1 int32
	var C, f2, f3, dG, f4, bW, f, f5, bX, f6, a7, dH, f7, f8, dI, dJ int32
	var c5, bY, f9, dK, ga, gb, gc, gd, ge, W, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, dL, c, a8, a9, ba, dM, dN, ag, dO, bZ int32
	var bb, bc, gs, gt, gu, gv, gw, gx, gy, k, gz, gA, c6, aS, gB, gC int32
	var dP, gD, bd, al, ax, gE, dQ, gF, dR, gG, gH, b0, gI, dS, b1, gJ int32
	var gK, gL, dT, gM, b2, gN, dU, dV, dW, gO, dX, dY, e, gP, dZ, gQ int32
	var b3, D, gR, d0, d1, d2, ay, ah, am, F, T, G, U, gS, gT, b4 int32
	var gU, gV, be, gW, d3, gX, gY, gZ, b5, g0, d4, d5, g1, g2, b6, g3 int32
	var g4, b7, g5, g6, g7, aT, g8, g9, ha, hb, b8, hc, hd, he, an, hf int32
	var hg, hh, b9, hi, hj, hk, c7, hl, hm, hn, c8, ho, hp, hq, aU, d6 int32
	var d7, d8, ca, hr, hs, cb, ht, hu, hv, cc, hw, d9, bf, bg, hx, i int32
	var cd, ce, hy, ea, hz, aV, az, cf, hA, hB, bh, hC, eb, hD, hE, hF int32
	var cg, hG, ec, ch, hH, ed, c9, hI, hJ, hK, aW, hL, hM, hN, ee, ci int32
	var da, ef, hO, eg, hP, cj, eh, ao, ei, hQ, ck, hR, cl, hS, ej, cm int32
	var hT, db, aX, ek, el, em, en, dc, eo, ep, eq, dd, er, es, hU, bi int32
	var et, eu, hV, aA, bj, ai, ar, hW, ev, hX, hY, hZ, cn, h0, ew, de int32
	var h1, h2, h3, h4, aB, h5, ex, h6, bk, bl, bm, bn, h7, h8, h9, ia int32
	var df, dg, dh, di, ib, ey, bo, co, bp, bq, ic, ez, eA, cp, cq, id int32
	var ie, ig, cr, ih, eB, ii, ij, dj, ik, br, bs, bt, bu, bv, il, eC int32
	var eD, dk, eE, eF, eG, cs, aC, aD, aE, aF, aG, aH, aI, im, in, ct int32
	var io, eH, ip, iq, eI, ir, is, it, cu, iu, eJ, eK, cv, bw, iv, iw int32
	var cw, ix, iy, iz, eL, cx, eM, eN, eO, eP, eQ, eR, eS, bx, iA, eT int32
	var cy, aY, iB, iC, cz, iD, iE, cA, iF, iG, iH, dl, iI, iJ, iK, iL int32
	var iM, eU, eV, eW, dm, iN, iO, cB, iP, iQ, dn, do, iR, iS, cC, iT int32
	var iU, cD, iV, iW, iX, dp, iY, iZ, i0, i1, i2, eX, eY, eZ, i3, i4 int32
	var dq, i5, i6, cE, i7, o, p, q, r, s, t, u, v, w, x, y int32
	var z, i8, i9, ja, jb, jc, jd, X, je, jf, jg, cF, jh, dr, ji, e0 int32
	var e1, jj, e2, jk, e3, jl, jm, ds, e4, jn, e5, e6, e7, aJ, aZ, jo int32
	var jp, by, ae, jq, e8, jr, js, e9, jt, cG, ju, fa, dt, jv, jw, jx int32
	var jy, cH, jz, fb, cI, jA, fc, d, jB, a0, a1, jC, cJ, jD, aK, jE int32
	var jF, jG, bz, bA, du, jH, fd, fe, dv, ff, fg, cK, jI, fh, jJ, cL int32
	var cM, jK, fi, jL, jM, jN, cN, a2, a3, jO, bB, cO, cP, bC, bD, bE int32
	var jP, jQ, jR, jS, jT, bF, as, at, jU, jV, jW, jX, jY, jZ, a4, j0 int32
	var j1, j2, j3, j4, fj, bG, aL, bH, bI, j5, fk, au, ap, Y, Z, B int32
	var aq, ab, V, ac, j6, j7, j8, j9, ka, kb, cQ, kc, fl, fm, cR, fn int32
	var bJ, kd, ke, cS, kf, kg, kh, fo, cT, fp, fq, fr, fs, ft, fu, bK int32
	var fv, ki, fw, cU, a5, kj, kk, cV, kl, km, cW, kn, ko, kp, dw, kq int32
	var kr, ks, kt, ku, fx, fy, fz, kv, kw, cX, kx, ky, fA, kz, fB, kA int32
	var cY, cZ, kB, kC, c0, kD, kE, kF, dx, kG, kH, kI, kJ, kK, fC, fD int32
	var fE, kL, kM, dy, kN, kO, av, aw, kP, H, I, J, K, L, N, O int32
	var P, Q, R, kQ, kR, kS, kT, kU, kV, aj, kW, kX, kY int32
	var fF, kZ, aM, k0, c1, bL, fG, dz, aN, dA, dB, aO, dC, c2, aP, c3 int64
	var bM, aQ, bN, bO, bP, a6, bQ, dD, bR, bS, aR, A, bT, c4, aa, bU int64
	var ad, S int64
	_, _, _, _, _, _, _, _, _, _ = hm, hp, iJ, iL, iZ, i1, kr, kt, kH, kJ
	E = 0
	fF = 0
	fH = m.G1
	if fH == 2 {
		goto v
	}
	h = l0
	j = l1
	l = l2
	n = l3
	g = l4
	dE = E
	bV = E
	dF = E
	ak = E
	aM = fF
w:
	fV = m.G1
	if fV == 2 {
		goto x
	}
	C = E
y:
	f2 = m.G1
	if f2 == 0 {
		goto z
	}
	bW = dE
	f = dF
A:
	f5 = m.G1
	if f5 == 0 {
		goto B
	}
	bX = bW
C:
	f6 = m.G1
	if f6 == 0 {
		goto D
	}
	c5 = bX
	bY = bV
E:
	f9 = m.G1
	dK = 0
	if base.B2i32(f9 == dK)|base.B2i32(C == dK) != 0 {
		goto F
	}
	dr = c5
G:
	ji = m.G1
	if ji == 0 {
		bG = j
		aL = dr
		bH = bY
		bI = ak
		bU = aM
		goto f
	}
	e0 = dr
	e1 = bY
H:
	jj = m.G1
	if jj == 0 {
		goto I
	}
	e6 = e0
	e7 = e1
J:
	aJ = e6
	aZ = e7
d:
	jo = m.G1
	if jo == 0 {
		goto K
	}
	by = aJ
	ae = aZ
L:
	jq = m.G1
	if by != 0 {
		goto M
	}
	e8 = 1
N:
	if e8 != 0 {
		goto O
	}
	dt = by
P:
	jv = m.G1
	if jv != 0 {
		goto Q
	}
	bT = base.I64_extend_i32_u(ae)
R:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(C == 2) != 0 {
		goto S
	}
	cH = dt
T:
	jz = m.G1
	if cH != 0 {
		goto U
	}
	fb = 1
V:
	if fb == 0 {
		d = cH
		aa = bT
		goto W
	}
	cI = cH
	c4 = bT
X:
	jA = m.G1
	if jA == 0 {
		goto Y
	}
	d = cI
	aa = c4
W:
	jB = m.G1
	if jB == 0 {
		goto Z
	}
	a0 = ae
	a1 = ak
aa:
	jC = m.G1
	if jC == 0 {
		goto ab
	}
	bC = j
	bD = a0
	bE = a1
ac:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(C == 3) != 0 {
		goto ad
	}
ae:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(C == 4) != 0 {
		goto af
	}
ag:
	jT = m.G1
	if jT == 0 {
		goto ah
	}
	bF = bC
	as = bD
	at = bE
q:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(C == 5) != 0 {
		goto ai
	}
aj:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(C == 6) != 0 {
		goto ak
	}
al:
	jY = m.G1
	if jY == 0 {
		goto am
	}
	a4 = bF
an:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(C == 7) != 0 {
		goto ao
	}
ap:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(C == 8) != 0 {
		goto aq
	}
ar:
	j4 = m.G1
	if j4 == 0 {
		goto as
	}
	bG = a4
	aL = d
	bH = as
	bI = at
	bU = aa
f:
	j5 = m.G1
	if aL != 0 {
		goto at
	}
	fk = 1
au:
	if fk == 0 {
		av = aL
		aw = f
		goto c
	}
	au = h
	ap = bG
	Y = l
	Z = n
	B = g
	aq = aL
	ab = bH
	V = f
	ac = bI
	ad = bU
e:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(C == 9) != 0 {
		goto av
	}
aw:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(C == 10) != 0 {
		goto ax
	}
ay:
	ka = m.G1
	if ka == 0 {
		goto az
	}
	cQ = au
aA:
	kc = m.G1
	if kc == 0 {
		goto aB
	}
	fl = cQ
	fm = aq
aC:
	cR = fl
	fn = ap
	bJ = fm
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = m.G1
	if kd == 0 {
		goto aE
	}
	cS = fn
aF:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(C == 11) != 0 {
		goto aG
	}
aH:
	kh = m.G1
	if kh == 0 {
		goto aI
	}
	fr = cR
	fs = cS
	ft = bJ
aJ:
	fu = fr
	bK = fs
	fv = ft
aK:
	ki = m.G1
	if ki == 0 {
		goto aL
	}
	cU = fu
	a5 = fv
aM:
	kj = m.G1
	if kj == 0 {
		goto aN
	}
	cV = cU
aO:
	kl = m.G1
	if kl == 0 {
		goto aP
	}
	cW = cV
aQ:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(C == 12) != 0 {
		goto aR
	}
	dw = cW
aS:
	kq = m.G1
	if kq == 0 {
		goto aT
	}
	fy = dw
aU:
	fz = fy
aV:
	kv = m.G1
	if kv == 0 {
		goto aW
	}
	cX = fz
aX:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(C == 13) != 0 {
		goto aY
	}
aZ:
	fA = cX
a0:
	kz = m.G1
	if kz == 0 {
		goto a1
	}
	cY = fA
	cZ = a5
a2:
	kB = m.G1
	if kB == 0 {
		goto a3
	}
	c0 = cY
a4:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(C == 14) != 0 {
		goto a5
	}
	dx = c0
a6:
	kG = m.G1
	if kG == 0 {
		goto a7
	}
	fD = dx
a8:
	fE = fD
a9:
	kL = m.G1
	if kL == 0 {
		goto ba
	}
	dy = fE
bb:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(C == 15) != 0 {
		goto bc
	}
bd:
	av = cZ
	aw = V
c:
	kP = m.G1
	if kP == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 44
	fL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(af)))
	fN = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(af)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(af)+32))
	kZ = *(*int64)(unsafe.Add(a, uint32(af)+36))
	fU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	h = fM
	j = fU
	l = fN
	n = fO
	g = fP
	dE = fQ
	bV = fR
	dF = fS
	ak = fT
	aM = kZ
	goto w
b:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = R
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(aj)+36)) = S
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 44
	m.StepsLeft = b
	return 0
x:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	C = f1
	goto y
z:
	f3 = m.G0
	dG = f3 - 32
	m.G0 = dG
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = f4
	f = dG
	goto A
B:
	if bW != 0 {
		au = h
		ap = j
		Y = l
		Z = n
		B = g
		aq = bW
		ab = bV
		V = f
		ac = ak
		ad = aM
		goto e
	}
	if j != 9 {
		goto bf
	}
	if g == 0 {
		av = 0
		aw = f
		goto c
	}
bf:
	if j == 9 {
		goto bg
	}
	if l == 0 {
		av = n
		aw = f
		goto c
	}
bg:
	if j == 9 {
		goto bh
	}
	if n == 0 {
		av = l
		aw = f
		goto c
	}
bh:
	bX = base.B2i32(j != 9)
	goto C
D:
	if bX != 0 {
		e0 = bX
		e1 = bV
		goto H
	}
	a7 = 0
	dH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	f7 = base.B2i32(dH == a7)
	if dH == a7 {
		aJ = a7
		aZ = f7
		goto d
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(f8)+16))
	dJ = base.B2i32(dI < 2)
	if dI < 2 {
		aJ = a7
		aZ = dJ
		goto d
	}
	c5 = a7
	bY = dJ
	goto E
F:
	ga = m.G1
	if ga == 2 {
		goto bi
	}
	dL = E
	c = h
	a8 = E
	a9 = E
	ba = E
	dM = E
	dN = E
	ag = g
	dO = E
	bZ = E
	bb = E
	bc = E
	c1 = fF
bj:
	gs = m.G1
	if gs == 2 {
		goto bk
	}
	k = E
bl:
	gz = m.G1
	if gz == 0 {
		goto bm
	}
	c6 = dL
	aS = dM
bn:
	gB = m.G1
	if gB == 0 {
		goto bo
	}
	bd = c6
	al = dN
	ax = dO
bp:
	gE = m.G1
	if bd != 0 {
		goto bq
	}
	dQ = 1
br:
	if dQ != 0 {
		goto bs
	}
	b1 = bd
bt:
	gJ = m.G1
	if gJ != 0 {
		goto bu
	}
	bL = base.I64_extend_i32_s(al)
bv:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(k == 1) != 0 {
		goto bw
	}
	b2 = aS
bx:
	gN = m.G1
	if b2 != 0 {
		goto by
	}
	dU = 1
bz:
	if dU == 0 {
		dY = b1
		e = b2
		dz = bL
		goto bA
	}
	dV = b1
	dW = b2
	fG = bL
bB:
	gO = m.G1
	if gO == 0 {
		goto bC
	}
	dY = dV
	e = dW
	dz = fG
bA:
	gP = m.G1
	if gP == 0 {
		goto bD
	}
	b3 = dY
	D = bZ
bE:
	gR = m.G1
	if gR == 0 {
		goto bF
	}
	d0 = al
	d1 = bb
bG:
	d2 = b3
	ay = a8
	ah = a9
	am = ba
	F = d0
	T = ax
	G = d1
	U = bc
	aN = dz
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = m.G1
	if gS == 0 {
		goto bI
	}
	b4 = d2
bJ:
	gU = m.G1
	if gU == 0 {
		goto bK
	}
	be = b4
bL:
	gW = m.G1
	if be != 0 {
		goto bM
	}
	d3 = 1
bN:
	if d3 != 0 {
		goto bO
	}
	d5 = be
bP:
	g1 = m.G1
	if g1 == 0 {
		goto bQ
	}
	b6 = d5
bR:
	g3 = m.G1
	if g3 == 0 {
		goto bS
	}
	b7 = b6
bT:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(k == 3) != 0 {
		goto bU
	}
	aT = b7
bV:
	g8 = m.G1
	if g8 == 0 {
		goto bW
	}
	b8 = ay
	aP = aN
bX:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(k == 4) != 0 {
		goto bY
	}
	an = aT
bZ:
	hf = m.G1
	if hf == 0 {
		goto b0
	}
	b9 = b8
b1:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(k == 5) != 0 {
		goto b2
	}
	c7 = b9
b3:
	hl = m.G1
	if hl == 0 {
		goto b4
	}
	d8 = an
	ca = c7
	c3 = aP
b5:
	hr = m.G1
	if hr == 0 {
		goto b6
	}
	cb = d8
b7:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(k == 6) != 0 {
		goto b8
	}
	cc = cb
b9:
	hw = m.G1
	if cc != 0 {
		goto ca
	}
	d9 = 1
cb:
	if d9 == 0 {
		i = cc
		cd = ca
		ce = ah
		aQ = c3
		goto k
	}
	bf = cc
	bg = ca
	bM = c3
l:
	hx = m.G1
	if hx == 0 {
		goto cc
	}
	i = bf
	cd = bg
	ce = ah
	aQ = bM
k:
	hy = m.G1
	if hy == 0 {
		goto cd
	}
	aV = cd
	az = ce
	cf = am
ce:
	hA = m.G1
	if hA == 0 {
		goto cf
	}
	bh = cf
cg:
	hC = m.G1
	if bh != 0 {
		goto ch
	}
	eb = 1
ci:
	if eb != 0 {
		goto cj
	}
	ch = bh
ck:
	hH = m.G1
	if hH == 0 {
		goto cl
	}
	c9 = aV
	bO = aQ
cm:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(k == 8) != 0 {
		goto cn
	}
	aW = az
co:
	hL = m.G1
	if hL == 0 {
		goto cp
	}
	ee = c9
cq:
	ci = ee
	da = aW
	ef = ch
	bP = bO
cr:
	hO = m.G1
	if hO == 0 {
		goto cs
	}
	aA = ci
	bj = da
	ai = ef
	ar = U
ct:
	hW = m.G1
	if bj != 0 {
		goto cu
	}
	ev = 1
cv:
	if ev != 0 {
		goto cw
	}
	de = bj
cx:
	h1 = m.G1
	if h1 != 0 {
		goto cy
	}
	a6 = base.I64_extend_i32_s(ai) + 1
cz:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(k == 10) != 0 {
		goto cA
	}
	aB = de
cB:
	h5 = m.G1
	if h5 == 0 {
		goto cC
	}
	bk = aA
	bl = aB
	bm = ai
	bn = ar
	bQ = a6
r:
	h7 = m.G1
	if h7 == 0 {
		goto cD
	}
cE:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(k == 11) != 0 {
		goto cF
	}
cG:
	ia = m.G1
	if ia == 0 {
		br = i
		bs = bk
		bt = bl
		bu = bm
		bv = bn
		bS = bQ
		goto m
	}
	df = bk
	dg = bl
	dh = bm
	di = bn
	dD = bQ
s:
	ib = m.G1
	if ib == 0 {
		goto cH
	}
	ey = dg
cI:
	bo = df
	co = ey
	bp = dh
	bq = di
	bR = dD
t:
	ic = m.G1
	if ic == 0 {
		goto cJ
	}
	cp = bo
	cq = co
cK:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(k == 12) != 0 {
		goto cL
	}
	cr = i
cM:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(k == 13) != 0 {
		goto cN
	}
	dj = cr
cO:
	ik = m.G1
	if ik == 0 {
		goto cP
	}
cQ:
	br = dj
	bs = cp
	bt = cq
	bu = bp
	bv = bq
	bS = bR
m:
	il = m.G1
	if il == 0 {
		goto cR
	}
	eE = F
	eF = T
	eG = G
cS:
	cs = br
	aC = bs
	aD = bt
	aE = bu
	aF = eE
	aG = eF
	aH = eG
	aI = bv
	aR = bS
cT:
	im = m.G1
	if im == 0 {
		goto cU
	}
	ct = c
cV:
	io = m.G1
	if ct != 0 {
		goto cW
	}
	eH = 1
cX:
	if eH != 0 {
		goto cY
	}
cZ:
	is = m.G1
	if is == 0 {
		goto c0
	}
	cu = ct
c1:
	iu = m.G1
	if iu == 0 {
		goto c2
	}
	eJ = cu
c3:
	eK = cs
	cv = eJ
	bw = D
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = m.G1
	if iv == 0 {
		goto c5
	}
	cw = eK
c6:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(k == 15) != 0 {
		goto c7
	}
c8:
	iz = m.G1
	if iz == 0 {
		goto c9
	}
	eO = cw
	eP = cv
	eQ = bw
da:
	eR = eO
	eS = eP
	bx = eQ
db:
	iA = m.G1
	if iA == 0 {
		goto dc
	}
	cy = eR
	aY = eS
dd:
	iB = m.G1
	if iB == 0 {
		goto de
	}
	cz = cy
df:
	iD = m.G1
	if iD == 0 {
		goto dg
	}
	cA = cz
dh:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(k == 16) != 0 {
		goto di
	}
	dl = aG
dj:
	iI = m.G1
	if iI == 0 {
		goto dk
	}
	eV = cA
dl:
	eW = eV
	dm = dl
dm:
	iN = m.G1
	if iN == 0 {
		goto dn
	}
	cB = eW
do:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(k == 17) != 0 {
		goto dp
	}
dq:
	dn = cB
	do = dm
dr:
	iR = m.G1
	if iR == 0 {
		goto ds
	}
	cC = aY
dt:
	iT = m.G1
	if iT == 0 {
		goto du
	}
	cD = cC
dv:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(k == 18) != 0 {
		goto dw
	}
	dp = cD
dx:
	iY = m.G1
	if iY == 0 {
		goto dy
	}
	eY = dp
dz:
	eZ = eY
dA:
	i3 = m.G1
	if i3 == 0 {
		goto dB
	}
	dq = eZ
dC:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(k == 19) != 0 {
		goto dD
	}
dE:
	cE = e
n:
	i7 = m.G1
	if i7 == 0 {
		cF = cE
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jh = m.G1
	if jh == 1 {
		H = h
		I = j
		J = l
		K = n
		L = g
		N = c5
		O = bY
		P = f
		Q = ak
		S = aM
		R = 0
		goto b
	}
	dr = cF
	goto G
bi:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 56
	ge = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(W)))
	gg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(W)+20))
	k0 = *(*int64)(unsafe.Add(a, uint32(W)+24))
	gj = *(*int32)(unsafe.Add(a, uint32(W)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(W)+36))
	gl = *(*int32)(unsafe.Add(a, uint32(W)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(W)+44))
	gn = *(*int32)(unsafe.Add(a, uint32(W)+48))
	gp = *(*int32)(unsafe.Add(a, uint32(W)+52))
	gq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dL = gr
	c = gf
	a8 = gg
	a9 = gh
	ba = gi
	dM = gj
	dN = gk
	ag = gq
	dO = gl
	bZ = gm
	bb = gn
	bc = gp
	c1 = k0
	goto bj
a:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = z
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = y
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 56
	cF = 0
	goto g
bk:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	k = gy
	goto bl
bm:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = gA
	aS = 0
	goto bn
bo:
	if c6 != 0 {
		cE = aS
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(gC)+16))
	gD = *(*int32)(unsafe.Add(a, _consts[31]))
	bd = gD
	al = dP<<2 + 44
	ax = dP
	goto bp
bq:
	dQ = gE
	goto br
bs:
	gF = m.G1
	dR = 0
	if base.B2i32(gF == dR)|base.B2i32(k == dR) != 0 {
		goto dF
	}
	b0 = bd
dG:
	gI = m.G1
	if b0 != 0 {
		goto dH
	}
	dS = 1
dI:
	if dS == 0 {
		dV = b0
		dW = aS
		fG = c1
		goto bB
	}
	b1 = b0
	goto bt
dF:
	m.StepsLeft = b - 1
	gG = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		o = bd
		p = c
		q = a8
		r = a9
		s = ba
		t = aS
		u = al
		v = ax
		w = bZ
		x = bb
		y = bc
		A = c1
		z = 0
		goto a
	}
	b0 = gG
	goto dG
dH:
	dS = gI
	goto dI
bu:
	bL = c1
	goto bv
bw:
	m.StepsLeft = b - 1
	gL = Fn1588(m, bL)
	a = m.M
	b = m.StepsLeft
	dT = 1
	gM = m.G1
	if gM == dT {
		o = b1
		p = c
		q = a8
		r = a9
		s = ba
		t = aS
		u = al
		v = ax
		w = bZ
		x = bb
		y = bc
		A = bL
		z = dT
		goto a
	}
	b2 = gL
	goto bx
by:
	dU = gN
	goto bz
bC:
	dX = 0
	if al <= dX {
		cE = dX
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	cF = 0
	goto g
bD:
	if al != 0 {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1217
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gQ - dZ
	b3 = base.B2i32(ax <= 0)
	D = ag + 12
	goto bE
dJ:
	base.MemoryFill(m, e, int32(0), al)
	goto dK
bF:
	if b3 != 0 {
		cs = b3
		aC = a8
		aD = a9
		aE = ba
		aF = al
		aG = ax
		aH = bb
		aI = bc
		aR = dz
		goto cT
	}
	d0 = e + 40
	d1 = 32
	goto bG
bI:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = gT
	goto bJ
bK:
	if b4 != 0 {
		br = b4
		bs = ay
		bt = ah
		bu = am
		bv = U
		bS = aN
		goto m
	}
	gV = *(*int32)(unsafe.Add(a, _consts[31]))
	be = gV
	goto bL
bM:
	d3 = gW
	goto bN
bO:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 2) != 0 {
		goto dL
	}
	b5 = be
dM:
	g0 = m.G1
	if b5 != 0 {
		goto dN
	}
	d4 = 1
dO:
	if d4 == 0 {
		bf = b5
		bg = ay
		bM = aN
		goto l
	}
	d5 = b5
	goto bP
dL:
	m.StepsLeft = b - 1
	gY = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		o = be
		p = c
		q = ay
		r = ah
		s = am
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = aN
		z = 2
		goto a
	}
	b5 = gY
	goto dM
dN:
	d4 = g0
	goto dO
bQ:
	g2 = *(*int32)(unsafe.Add(a, _consts[32]))
	b6 = base.B2i32(g2 == 0)
	goto bR
bS:
	if b6 != 0 {
		d8 = b6
		ca = ay
		c3 = aN
		goto b5
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[41]))
	b7 = g4
	goto bT
bU:
	m.StepsLeft = b - 1
	g6 = m.T0[b7].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		o = b7
		p = c
		q = ay
		r = ah
		s = am
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = aN
		z = 3
		goto a
	}
	aT = g6
	goto bV
bW:
	g9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(g9) <= 43 {
		goto dP
	}
dQ:
	dA = *(*int64)(unsafe.Add(a, _consts[43]))
	if dA <= 0 {
		c2 = dA
		goto o
	}
	dB = base.I64_extend_i32_s(aT)
	aO = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	if dA-dB <= aO {
		goto dR
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	c2 = aO
o:
	hb = *(*int32)(unsafe.Add(a, _consts[45]))
	b8 = hb
	aP = c2
	goto bX
dP:
	*(*int32)(unsafe.Add(a, _consts[42])) = 44
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
	dC = *(*int64)(unsafe.Add(a, _consts[46]))
	if dC == 0 {
		c2 = aO
		goto o
	}
	ha = base.B2i32(aO < dC-dB)
	if aO < dC-dB {
		c2 = aO
		goto o
	}
	bf = aT
	bg = ha
	bM = aO
	goto l
bY:
	m.StepsLeft = b - 1
	hd = m.T0[b8].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		o = aT
		p = c
		q = b8
		r = ah
		s = am
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = aP
		z = 4
		goto a
	}
	an = hd
	goto bZ
b0:
	hg = base.B2i32(an == 0)
	if an == 0 {
		bf = an
		bg = hg
		bM = aP
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, _consts[33]))
	b9 = hh
	goto b1
b2:
	m.StepsLeft = b - 1
	hj = m.T0[b9].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		o = an
		p = c
		q = b9
		r = ah
		s = am
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = aP
		z = 5
		goto a
	}
	c7 = hj
	goto b3
b4:
	hm = 18703064
	hn = *(*int32)(unsafe.Add(a, _consts[34]))
	c8 = hn + c7
	*(*int32)(unsafe.Add(a, _consts[34])) = c8
	ho = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(ho) < uint32(c8) {
		goto dS
	}
dT:
	hp = 18703100
	hq = *(*int32)(unsafe.Add(a, _consts[35]))
	aU = hq + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aU
	d6 = *(*int32)(unsafe.Add(a, _consts[48]))
	d7 = base.B2i32(uint32(aU) <= uint32(d6))
	if uint32(aU) <= uint32(d6) {
		i = an
		cd = aU
		ce = d7
		aQ = aP
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = aU
	i = an
	cd = aU
	ce = d7
	aQ = aP
	goto k
dS:
	*(*int32)(unsafe.Add(a, _consts[47])) = c8
	goto dT
b6:
	hs = *(*int32)(unsafe.Add(a, _consts[45]))
	cb = hs
	goto b7
b8:
	m.StepsLeft = b - 1
	hu = m.T0[cb].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		o = cb
		p = c
		q = ca
		r = ah
		s = am
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = c3
		z = 6
		goto a
	}
	cc = hu
	goto b9
ca:
	d9 = hw
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	br = bf
	bs = bg
	bt = ah
	bu = am
	bv = U
	bS = bM
	goto m
cd:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(i))) = bN
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = ea
	az = hz
	cf = ea & 7
	goto ce
cf:
	if cf != 0 {
		ci = aV
		da = az
		ef = cf
		bP = aQ
		goto cr
	}
	hB = *(*int32)(unsafe.Add(a, _consts[31]))
	bh = hB
	goto cg
ch:
	eb = hC
	goto ci
cj:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(k == 7) != 0 {
		goto dU
	}
	cg = bh
dV:
	hG = m.G1
	if cg != 0 {
		goto dW
	}
	ec = 1
dX:
	if ec == 0 {
		bk = aV
		bl = az
		bm = cg
		bn = U
		bQ = aQ
		goto r
	}
	ch = cg
	goto ck
dU:
	m.StepsLeft = b - 1
	hE = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		o = i
		p = c
		q = aV
		r = az
		s = bh
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = aQ
		z = 7
		goto a
	}
	cg = hE
	goto dV
dW:
	ec = hG
	goto dX
cl:
	ed = aV<<2 + 32
	c9 = ed
	bO = base.I64_extend_i32_u(ed)
	goto cm
cn:
	m.StepsLeft = b - 1
	hJ = Fn1591(m, az, bO)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		o = i
		p = c
		q = c9
		r = az
		s = ch
		t = e
		u = F
		v = T
		w = D
		x = G
		y = U
		A = bO
		z = 8
		goto a
	}
	aW = hJ
	goto co
cp:
	hM = base.B2i32(aW == 0)
	if aW == 0 {
		bk = hM
		bl = aW
		bm = ch
		bn = U
		bQ = bO
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ee = hN
	goto cq
cs:
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci + eg
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eg
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(da+ci<<2))) = i
	cj = hP + G
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eh != 0 {
		bo = cj
		co = 0
		bp = eh
		bq = U
		bR = bP
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(cj-8)))
	ei = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ei < 0 {
		goto dY
	}
	eu = ei
dZ:
	hV = *(*int32)(unsafe.Add(a, _consts[31]))
	aA = cj
	bj = hV
	ai = eu
	ar = ao
	goto ct
dY:
	if ao&3 == 0 {
		aX = ao
		goto h
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if hQ == 0 {
		goto d0
	}
	ck = ao + 1
	if ck&3 == 0 {
		aX = ck
		goto h
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if hR == 0 {
		bi = ck
		goto i
	}
	cl = ao + 2
	if cl&3 == 0 {
		aX = cl
		goto h
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if hS == 0 {
		bi = cl
		goto i
	}
	ej = 3
	cm = ao + ej
	if cm&ej == 0 {
		aX = cm
		goto h
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if hT == 0 {
		bi = cm
		goto i
	}
	db = ao + 4
	if db&3 != 0 {
		bi = db
		goto i
	}
	aX = db
h:
	ek = aX - 5
	el = aX - 4
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 4
	en = ek + em
	dc = el + em
	eo = *(*int32)(unsafe.Add(a, uint32(dc)))
	ep = -2139062144
	if (16843008-eo|eo)&ep == ep {
		ek = en
		el = dc
		goto d1
	}
	eq = en
	dd = dc
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 1
	es = eq + er
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if hU != 0 {
		eq = es
		dd = dd + er
		goto d2
	}
	bi = es
i:
	et = bi - ao
d3:
	eu = et
	goto dZ
d0:
	et = 0
	goto d3
cu:
	ev = hW
	goto cv
cw:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(k == 9) != 0 {
		goto d4
	}
	cn = bj
d5:
	h0 = m.G1
	if cn != 0 {
		goto d6
	}
	ew = 1
d7:
	if ew == 0 {
		df = aA
		dg = cn
		dh = ai
		di = ar
		dD = bP
		goto s
	}
	de = cn
	goto cx
d4:
	m.StepsLeft = b - 1
	hY = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		o = i
		p = c
		q = aA
		r = bj
		s = ai
		t = e
		u = F
		v = T
		w = D
		x = G
		y = ar
		A = bP
		z = 9
		goto a
	}
	cn = hY
	goto d5
d6:
	ew = h0
	goto d7
cy:
	a6 = bP
	goto cz
cA:
	m.StepsLeft = b - 1
	h3 = Fn1588(m, a6)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		o = i
		p = c
		q = aA
		r = de
		s = ai
		t = e
		u = F
		v = T
		w = D
		x = G
		y = ar
		A = a6
		z = 10
		goto a
	}
	aB = h3
	goto cB
cC:
	if aB == 0 {
		df = aA
		dg = aB
		dh = ai
		di = ar
		dD = a6
		goto s
	}
	if ai != 0 {
		goto d8
	}
d9:
	ex = aB + ai
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(h6)
	bo = aA
	co = aB
	bp = ex
	bq = ar
	bR = a6
	goto t
d8:
	base.MemoryCopy(m, aB, ar, ai)
	goto d9
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2794(m, i)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		o = i
		p = c
		q = bk
		r = bl
		s = bm
		t = e
		u = F
		v = T
		w = D
		x = G
		y = bn
		A = bQ
		z = 11
		goto a
	}
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	ey = 0
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = co
	ez = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(bo-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = eA
	cp = eA
	cq = ez
	goto cK
cL:
	m.StepsLeft = b - 1
	ie = Fn2803(m, c, 0, i)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		o = i
		p = c
		q = cp
		r = cq
		s = bp
		t = e
		u = F
		v = T
		w = D
		x = G
		y = bq
		A = bR
		z = 12
		goto a
	}
	cr = ie
	goto cM
cN:
	eB = 0
	m.StepsLeft = b - 1
	ii = Fn2801(m, c, 9, eB, eB, cr)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		o = cr
		p = c
		q = cp
		r = cq
		s = bp
		t = e
		u = F
		v = T
		w = D
		x = G
		y = bq
		A = bR
		z = 13
		goto a
	}
	dj = ii
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(F))) = dj
	goto cQ
cR:
	eC = F + 4
	eD = G + 24
	dk = T - 1
	if dk != 0 {
		d2 = br
		ay = bs
		ah = bt
		am = bu
		F = eC
		T = dk
		G = eD
		U = bv
		aN = bS
		goto bH
	}
	eE = eC
	eF = dk
	eG = eD
	goto cS
cU:
	in = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = base.B2i32(in == 0)
	goto cV
cW:
	eH = io
	goto cX
cY:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(k == 14) != 0 {
		goto ea
	}
eb:
	eI = 0
	ir = m.G1
	if ir == eI {
		cF = eI
		goto g
	}
	goto cZ
ea:
	m.StepsLeft = b - 1
	Fn2735(m, e)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		o = cs
		p = ct
		q = aC
		r = aD
		s = aE
		t = e
		u = aF
		v = aG
		w = D
		x = aH
		y = aI
		A = aR
		z = 14
		goto a
	}
	goto eb
c0:
	if ag == 0 {
		cE = e
		goto n
	}
	it = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cu = base.B2i32(it <= 0)
	goto c1
c2:
	if cu != 0 {
		eR = cs
		eS = cu
		bx = D
		goto db
	}
	eJ = 0
	goto c3
c5:
	iw = *(*int32)(unsafe.Add(a, uint32(bw)))
	cw = iw
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2794(m, cw)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		o = cw
		p = cv
		q = aC
		r = aD
		s = aE
		t = e
		u = aF
		v = aG
		w = bw
		x = aH
		y = aI
		A = aR
		z = 15
		goto a
	}
	goto c8
c9:
	eL = bw + 4
	cx = cv + 1
	eM = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eN = base.B2i32(cx < eM)
	if cx < eM {
		eK = eN
		cv = cx
		bw = eL
		goto c4
	}
	eO = eN
	eP = cx
	eQ = eL
	goto da
dc:
	eT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cy = base.B2i32(eT == 0)
	aY = eT
	goto dd
de:
	if cy != 0 {
		dn = cy
		do = aG
		goto dr
	}
	iC = *(*int32)(unsafe.Add(a, _consts[32]))
	cz = base.B2i32(iC == 0)
	goto df
dg:
	if cz != 0 {
		eW = cz
		dm = aG
		goto dm
	}
	iE = *(*int32)(unsafe.Add(a, _consts[33]))
	cA = iE
	goto dh
di:
	m.StepsLeft = b - 1
	iG = m.T0[cA].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		o = cA
		p = aY
		q = aC
		r = aD
		s = aE
		t = e
		u = aF
		v = aG
		w = bx
		x = aH
		y = aI
		A = aR
		z = 16
		goto a
	}
	dl = iG
	goto dj
dk:
	iJ = 18703064
	iK = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = iK - dl
	iL = 18703100
	iM = *(*int32)(unsafe.Add(a, _consts[35]))
	eU = iM - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = eU
	eV = eU
	goto dl
dn:
	iO = *(*int32)(unsafe.Add(a, _consts[36]))
	cB = iO
	goto do
dp:
	m.StepsLeft = b - 1
	m.T0[cB].(func(*base.Module, int32))(m, aY)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		o = cB
		p = aY
		q = aC
		r = aD
		s = aE
		t = e
		u = aF
		v = dm
		w = bx
		x = aH
		y = aI
		A = aR
		z = 17
		goto a
	}
	goto dq
ds:
	iS = *(*int32)(unsafe.Add(a, _consts[32]))
	cC = base.B2i32(iS == 0)
	goto dt
du:
	if cC != 0 {
		eZ = cC
		goto dA
	}
	iU = *(*int32)(unsafe.Add(a, _consts[33]))
	cD = iU
	goto dv
dw:
	m.StepsLeft = b - 1
	iW = m.T0[cD].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		o = dn
		p = cD
		q = aC
		r = aD
		s = aE
		t = e
		u = aF
		v = do
		w = bx
		x = aH
		y = aI
		A = aR
		z = 18
		goto a
	}
	dp = iW
	goto dx
dy:
	iZ = 18703064
	i0 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = i0 - dp
	i1 = 18703100
	i2 = *(*int32)(unsafe.Add(a, _consts[35]))
	eX = i2 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = eX
	eY = eX
	goto dz
dB:
	i4 = *(*int32)(unsafe.Add(a, _consts[36]))
	dq = i4
	goto dC
dD:
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		o = dn
		p = dq
		q = aC
		r = aD
		s = aE
		t = e
		u = aF
		v = do
		w = bx
		x = aH
		y = aI
		A = aR
		z = 19
		goto a
	}
	goto dE
I:
	e2 = 2
	jk = base.B2i32(j == 3)
	if j == 3 {
		aJ = e2
		aZ = jk
		goto d
	}
	e3 = base.B2i32(uint32(j) <= 2)
	if e3 == 0 {
		goto ec
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l)))
	if j == jl {
		goto ed
	}
	ds = e2
ee:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	jn = base.B2i32(e4 != j)
	if e4 != j {
		aJ = ds
		aZ = jn
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	e6 = e5 + ds - 1
	e7 = e5
	goto J
ec:
	aJ = 0
	aZ = e3
	goto d
ed:
	jm = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ds = jm + 1
	goto ee
K:
	jp = *(*int32)(unsafe.Add(a, _consts[31]))
	by = jp
	ae = aJ<<2 + 40
	goto L
M:
	e8 = jq
	goto N
O:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(C == 1) != 0 {
		goto ef
	}
	cG = by
eg:
	ju = m.G1
	if cG != 0 {
		goto eh
	}
	fa = 1
ei:
	if fa == 0 {
		cI = cG
		c4 = aM
		goto X
	}
	dt = cG
	goto P
ef:
	m.StepsLeft = b - 1
	js = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	jt = m.G1
	if jt == e9 {
		H = h
		I = j
		J = l
		K = n
		L = g
		N = by
		O = ae
		P = f
		Q = ak
		S = aM
		R = e9
		goto b
	}
	cG = js
	goto eg
eh:
	fa = ju
	goto ei
Q:
	bT = aM
	goto R
S:
	m.StepsLeft = b - 1
	jx = Fn1588(m, bT)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		H = h
		I = j
		J = l
		K = n
		L = g
		N = dt
		O = ae
		P = f
		Q = ak
		S = bT
		R = 2
		goto b
	}
	cH = jx
	goto T
U:
	fb = jz
	goto V
Y:
	fc = base.B2i32(ae == 0)
	if ae == 0 {
		au = h
		ap = fc
		Y = l
		Z = n
		B = g
		aq = cI
		ab = ae
		V = f
		ac = ak
		ad = c4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 7
	au = h
	ap = fc
	Y = l
	Z = n
	B = g
	aq = cI
	ab = ae
	V = f
	ac = ak
	ad = c4
	goto e
Z:
	if ae != 0 {
		goto ej
	}
ek:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	a0 = 1214
	a1 = j - 1
	goto aa
ej:
	base.MemoryFill(m, d, int32(0), ae)
	goto ek
ab:
	switch a1 {
	case 0:
		du = a0
		goto u
	case 1:
		goto el
	default:
	case 8:
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1218
	jH = base.B2i32(j != 9)
	if j != 9 {
		bF = jH
		as = a0
		at = a1
		goto q
	}
	fd = a0
en:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < fe {
		goto eo
	}
	jM = *(*int32)(unsafe.Add(a, uint32(h)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+68))
	if jN == 0 {
		av = d
		aw = f
		goto c
	}
	bB = 16919714
	cO = fd
	cP = a1
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	bC = bB
	bD = cO
	bE = cP
	goto ac
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = du
	bF = j
	as = du
	at = a1
	goto q
el:
	du = 1217
	goto u
em:
	cJ = 1215
	jD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jD != 1 {
		bz = cJ
		bA = a0
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if jE != 1 {
		bz = cJ
		bA = aK
		goto j
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if jF != 0 {
		bz = cJ
		bA = aK
		goto j
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+21)))
	if jG != 0 {
		bz = cJ
		bA = aK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	bz = 1216
	bA = aK
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	fd = bA
	goto en
ep:
	cN = 16871481
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if 1 < a3 {
		bB = cN
		cO = a3
		cP = a2
		goto p
	}
	if a3 != 1 {
		bG = cN
		aL = d
		bH = a3
		bI = a2
		bU = aa
		goto f
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+21)))
	if jO == 0 {
		bG = cN
		aL = d
		bH = a3
		bI = a2
		bU = aa
		goto f
	}
	bB = cN
	cO = a3
	cP = a2
	goto p
eo:
	dv = g + 12
	ff = fe
	fg = 0
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = d
	jI = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	if jI == 0 {
		goto er
	}
	cL = ff
es:
	cM = fg + 1
	if cM < cL {
		dv = dv + 4
		ff = cL
		fg = cM
		goto eq
	}
	jK = *(*int32)(unsafe.Add(a, uint32(h)))
	fi = *(*int32)(unsafe.Add(a, uint32(jK)+68))
	jL = base.B2i32(fi == 0)
	if fi == 0 {
		bG = jL
		aL = d
		bH = cM
		bI = cK
		bU = aa
		goto f
	}
	if cL == 1 {
		goto ep
	}
	bB = 16919714
	cO = cM
	cP = cK
	goto p
er:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = fh
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fh
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = jJ
	goto es
ad:
	m.StepsLeft = b - 1
	Fn2797(m, h, 16962001, f)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		H = h
		I = bC
		J = l
		K = n
		L = g
		N = d
		O = bD
		P = f
		Q = bE
		S = aa
		R = 3
		goto b
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2735(m, d)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		H = h
		I = bC
		J = l
		K = n
		L = g
		N = d
		O = bD
		P = f
		Q = bE
		S = aa
		R = 4
		goto b
	}
	goto ag
ah:
	au = h
	ap = bC
	Y = l
	Z = n
	B = 0
	aq = d
	ab = bD
	V = f
	ac = bE
	ad = aa
	goto e
ai:
	m.StepsLeft = b - 1
	Fn2810(m, d, l)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		H = h
		I = bF
		J = l
		K = n
		L = g
		N = d
		O = as
		P = f
		Q = at
		S = aa
		R = 5
		goto b
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2810(m, d, n)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		H = h
		I = bF
		J = l
		K = n
		L = g
		N = d
		O = as
		P = f
		Q = at
		S = aa
		R = 6
		goto b
	}
	goto al
am:
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jZ < 257 {
		av = d
		aw = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 256
	a4 = f + 16
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2797(m, h, 16966624, a4)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		H = h
		I = a4
		J = l
		K = n
		L = g
		N = d
		O = as
		P = f
		Q = at
		S = aa
		R = 7
		goto b
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2735(m, d)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		H = h
		I = a4
		J = l
		K = n
		L = g
		N = d
		O = as
		P = f
		Q = at
		S = aa
		R = 8
		goto b
	}
	goto ar
as:
	fj = 0
	au = h
	ap = a4
	Y = fj
	Z = fj
	B = g
	aq = d
	ab = as
	V = f
	ac = at
	ad = aa
	goto e
at:
	fk = j5
	goto au
av:
	m.StepsLeft = b - 1
	Fn2735(m, Y)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		H = au
		I = ap
		J = Y
		K = Z
		L = B
		N = aq
		O = ab
		P = V
		Q = ac
		S = ad
		R = 9
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2735(m, Z)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		H = au
		I = ap
		J = Y
		K = Z
		L = B
		N = aq
		O = ab
		P = V
		Q = ac
		S = ad
		R = 10
		goto b
	}
	goto ay
az:
	if B != 0 {
		kb = *(*int32)(unsafe.Add(a, uint32(B)+8))
		cQ = base.B2i32(kb <= 0)
		goto aA
	}
	av = 0
	aw = V
	goto c
aB:
	if cQ != 0 {
		fu = cQ
		bK = ap
		fv = aq
		goto aK
	}
	fl = 0
	fm = B + 12
	goto aC
aE:
	ke = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cS = ke
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2794(m, cS)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		H = cR
		I = cS
		J = Y
		K = Z
		L = B
		N = bJ
		O = ab
		P = V
		Q = ac
		S = ad
		R = 11
		goto b
	}
	goto aH
aI:
	fo = bJ + 4
	cT = cR + 1
	fp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fq = base.B2i32(cT < fp)
	if cT < fp {
		cR = cT
		fn = fq
		bJ = fo
		goto aD
	}
	fr = cT
	fs = fq
	ft = fo
	goto aJ
aL:
	fw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cU = base.B2i32(fw == 0)
	a5 = fw
	goto aM
aN:
	if cU != 0 {
		fA = cU
		goto a0
	}
	kk = *(*int32)(unsafe.Add(a, _consts[32]))
	cV = base.B2i32(kk == 0)
	goto aO
aP:
	if cV != 0 {
		fz = cV
		goto aV
	}
	km = *(*int32)(unsafe.Add(a, _consts[33]))
	cW = km
	goto aQ
aR:
	m.StepsLeft = b - 1
	ko = m.T0[cW].(func(*base.Module, int32) int32)(m, a5)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		H = cW
		I = bK
		J = Y
		K = Z
		L = B
		N = a5
		O = ab
		P = V
		Q = ac
		S = ad
		R = 12
		goto b
	}
	dw = ko
	goto aS
aT:
	kr = 18703064
	ks = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = ks - dw
	kt = 18703100
	ku = *(*int32)(unsafe.Add(a, _consts[35]))
	fx = ku - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = fx
	fy = fx
	goto aU
aW:
	kw = *(*int32)(unsafe.Add(a, _consts[36]))
	cX = kw
	goto aX
aY:
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, a5)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		H = cX
		I = bK
		J = Y
		K = Z
		L = B
		N = a5
		O = ab
		P = V
		Q = ac
		S = ad
		R = 13
		goto b
	}
	goto aZ
a1:
	fB = 0
	kA = *(*int32)(unsafe.Add(a, _consts[32]))
	cY = base.B2i32(kA == fB)
	cZ = fB
	goto a2
a3:
	if cY != 0 {
		fE = cY
		goto a9
	}
	kC = *(*int32)(unsafe.Add(a, _consts[33]))
	c0 = kC
	goto a4
a5:
	m.StepsLeft = b - 1
	kE = m.T0[c0].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		H = c0
		I = bK
		J = Y
		K = Z
		L = B
		N = cZ
		O = ab
		P = V
		Q = ac
		S = ad
		R = 14
		goto b
	}
	dx = kE
	goto a6
a7:
	kH = 18703064
	kI = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = kI - dx
	kJ = 18703100
	kK = *(*int32)(unsafe.Add(a, _consts[35]))
	fC = kK - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = fC
	fD = fC
	goto a8
ba:
	kM = *(*int32)(unsafe.Add(a, _consts[36]))
	dy = kM
	goto bb
bc:
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		H = dy
		I = bK
		J = Y
		K = Z
		L = B
		N = cZ
		O = ab
		P = V
		Q = ac
		S = ad
		R = 15
		goto b
	}
	goto bd
be:
	m.G0 = aw + 32
	m.StepsLeft = b
	return av
}
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, i2, i3, i4, i5, i6, I, i7, i8, i9, ja, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, e, O, g, i, d, D, F, fD, fE, aj int32
	var fF, ak, al, am, an, jm, jn, jo, jp, jq, jr, js, k, jt, ju, fG int32
	var jv, fH, aN, ao, c, jw, fI, dt, jx, fJ, fK, jy, jz, cr, jA, aO int32
	var fL, bg, jB, fM, fN, du, fO, fP, aP, jC, fQ, fR, fS, jD, fT, bU int32
	var fU, fV, jE, ap, jF, jG, jH, jI, fW, fX, dv, dw, bV, f, cs, Y int32
	var G, Z, h, l, jJ, jK, fY, fZ, f0, ct, dx, jL, dy, jM, jN, jO int32
	var jP, jQ, bh, jR, jS, jT, jU, jV, jW, cu, cv, cw, bi, f1, f2, jX int32
	var jY, jZ, j0, j1, j2, j3, cx, j4, j5, dz, j6, f3, j7, aq, dA, j8 int32
	var f4, f5, j9, ka, aQ, kb, f6, f7, kc, cy, dB, dC, kd, cz, ke, f8 int32
	var kf, f9, kg, dD, ga, dE, kh, dF, ki, kj, kk, kl, cA, km, gb, kn int32
	var ko, kp, gc, dG, dH, dI, dJ, dK, kq, kr, ks, kt, ku, kv, bj, kw int32
	var kx, ky, gd, ge, kz, gf, gg, j, kA, dL, kB, kC, gh, dM, kD, kE int32
	var kF, gi, dN, kG, kH, gj, kI, kJ, kK, bk, bW, kL, gk, kM, gl, kN int32
	var kO, dO, kP, cB, kQ, gm, cC, kR, gn, kS, kT, gp, L, gq, kU, dP int32
	var cD, R, gr, gs, gt, gu, gv, gw, kV, gx, kW, gy, gz, cE, gA, dQ int32
	var dR, cF, H, ar, kX, cG, kY, kZ, k0, k1, k2, dS, gB, gC, gD, aR int32
	var bX, bY, aa, cH, k3, k4, dT, gE, gF, gG, cI, dU, k5, dV, k6, k7 int32
	var k8, k9, la, bl, lb, lc, ld, le, lf, lg, cJ, cK, cL, bm, gH, gI int32
	var lh, li, lj, lk, ll, lm, ln, cM, lo, lp, dW, lq, gJ, lr, as, dX int32
	var ls, gK, gL, lt, lu, aS, lv, gM, gN, lw, cN, dY, dZ, lx, cO, ly int32
	var gO, lz, gP, lA, d0, gQ, d1, lB, d2, lC, lD, lE, lF, cP, lG, gR int32
	var lH, lI, lJ, gS, d3, d4, d5, d6, d7, lK, lL, lM, lN, lO, lP, bn int32
	var lQ, lR, lS, gT, lT, gU, gV, bZ, b0, E, lU, cQ, lV, d8, d9, lW int32
	var lX, ea, lY, eb, lZ, ec, l7, l8, l9, gW, ed, gX, ee, b1, b2, aT int32
	var b3, at, aU, ma, mb, ef, gY, gZ, cR, eg, mc, eh, md, me, mf, mg int32
	var mh, bo, mi, mj, mk, ml, mm, mn, cS, cT, cU, bp, g0, g1, mo, mp int32
	var mq, mr, ms, mt, mu, cV, mv, mw, ei, mx, g2, my, au, ej, mz, g3 int32
	var g4, mA, mB, aV, mC, g5, g6, mD, cW, ek, el, mE, cX, mF, g7, mG int32
	var g8, mH, em, g9, en, mI, eo, mJ, mK, mL, mM, cY, mN, ha, mO, mP int32
	var mQ, hb, ep, eq, er, es, et, mR, mS, mT, mU, mV, mW, bq, mX, mY int32
	var mZ, hc, m0, hd, he, b4, ab, m1, eu, m2, ev, ew, ex, m3, m4, aW int32
	var S, b5, br, av, aw, m5, m6, cZ, m7, ey, ez, m8, m9, eA, na, nb int32
	var hf, nc, b6, T, c0, U, nd, hg, ne, hh, nf, ng, bs, nh, hi, hj int32
	var eB, ni, eC, hk, hl, hm, hn, b7, c1, eD, eE, nj, ho, nk, nl, aX int32
	var nm, hp, hq, eF, hr, hs, ht, hu, eG, eH, eI, nn, hv, no, np, aY int32
	var nq, hw, hx, hy, eJ, c2, hz, hA, hB, hC, hD, c3, c4, b8, b9, nr int32
	var ns, hE, nt, nu, aZ, nv, hF, c5, hG, eK, ca, nw, hH, hI, hJ, hK int32
	var hL, c6, cb, cc, bt, bu, ac, ad, nx, c7, ny, hM, nz, nA, cd, c8 int32
	var c9, nB, hN, nC, nD, a0, nE, eL, da, db, nF, nG, nH, dc, dd, eM int32
	var ce, eN, nI, hO, nJ, nK, cf, nL, eO, hP, hQ, hR, hS, eP, eQ, eR int32
	var eS, eT, nM, hT, hU, hV, hW, hX, hY, hZ, h0, nN, h1, bv, h2, cg int32
	var de, h3, h4, df, eU, nO, nP, nQ, dg, dh, nR, h5, nS, nT, a1, nU int32
	var eV, h6, eW, eX, eY, eZ, e0, nV, a2, ax, a3, ae, e1, h7, h8, h9 int32
	var ia, ib, bw, bx, nW, e2, ic, id, nX, ie, e3, nY, ig, a4, ch, by int32
	var a5, a6, a7, nZ, ih, n0, n1, bz, n2, ii, e4, e5, n3, n4, ij, ik int32
	var di, e6, e7, n5, n6, P, ay, bA, V, K, W, il, e8, ci, cj, af int32
	var ag, ah, n7, e9, fa, bB, n8, im, n9, oa, dj, ob, Q, in, dk, oc int32
	var io, ck, od, ip, iq, fb, ir, cl, oe, is, it, fc, cm, iu, fd, iv int32
	var dl, of, dm, fe, N, iw, ix, iy, iz, og, ff, oh, iA, oi, oj, ok int32
	var cn, co, fg, dn, do, dp, ol, iB, om, on, bC, oo, fh, fi, bD, dq int32
	var az, a8, a9, ba, bE, dr, bb, bc, bd, be, bf, op, iC, iD, bF, cp int32
	var oq, iE, or, os, cq, ot, iF, fj, iG, fk, ds, fl, fm, ou, ov, iH int32
	var iI, iJ, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var ow, iK, aA, aB, aC, aD, aE, aF, aG, aH, ai, aI, aJ, aK, aL, aM int32
	var ox, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, oy, oz, oA, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, oB, oC, oD, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, oE, oF, oG, oH, oI, oJ, J, oK, oL int32
	var oM int32
	var i1 int64
	_, _, _ = kj, lD, mK
	X = 0
	i2 = m.G1
	if i2 == 2 {
		goto t
	}
	e = l0
	O = l1
	g = l2
	i = l3
	d = l4
	D = l5
	F = l6
	fD = X
	fE = X
	aj = X
	fF = X
	ak = X
	al = X
	am = X
	an = X
u:
	jm = m.G1
	if jm == 2 {
		goto v
	}
	k = X
w:
	jt = m.G1
	if jt == 0 {
		goto x
	}
	aN = fD
	ao = fE
	c = fF
y:
	jw = m.G1
	if jw == 0 {
		goto z
	}
	dt = aN
A:
	jx = m.G1
	fJ = 0
	if base.B2i32(jx == fJ)|base.B2i32(k == fJ) != 0 {
		goto B
	}
	cr = dt
C:
	jA = m.G1
	if jA == 0 {
		goto D
	}
	bV = O
	f = cr
	cs = ao
	Y = aj
	G = ak
	Z = al
	h = am
	l = an
E:
	jJ = m.G1
	if jJ == 0 {
		goto F
	}
	dx = cs
G:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	gf = bV
I:
	gg = dx
	j = gf
J:
	kA = m.G1
	if kA != 0 {
		goto K
	}
	dL = base.B2i32(j == 0)
L:
	kB = m.G1
	if kB == 0 {
		goto M
	}
	dM = dL
N:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
P:
	kF = m.G1
	if kF == 0 {
		goto Q
	}
	dN = dM
R:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	gj = dN
U:
	kI = m.G1
	if kI == 0 {
		goto V
	}
	bk = gj
	bW = Y
W:
	kL = m.G1
	if h != 0 {
		goto X
	}
	gk = 1
Y:
	if gk != 0 {
		goto Z
	}
	cB = bW
aa:
	kQ = m.G1
	if kQ == 0 {
		goto ab
	}
	cC = Z
ac:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
	gp = cB
ae:
	L = gp
	gq = cC
af:
	kU = m.G1
	if kU == 0 {
		goto ag
	}
	dQ = D
	dR = F
	cF = bk
	H = G
	ar = gq
ah:
	kX = m.G1
	if kX == 0 {
		goto ai
	}
	aR = j
	bX = dQ
	bY = dR
	aa = cF
	cH = L
aj:
	k3 = m.G1
	if k3 == 0 {
		goto ak
	}
	dU = cH
al:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(k == 6) != 0 {
		goto am
	}
	gU = bX
an:
	gV = aR
	bZ = bY
	b0 = dU
	E = gU
ao:
	lU = m.G1
	if lU != 0 {
		goto ap
	}
	cQ = base.B2i32(E == 0)
aq:
	lV = m.G1
	if lV == 0 {
		goto ar
	}
	d9 = cQ
as:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
au:
	ea = d9
m:
	lY = m.G1
	if lY != 0 {
		goto av
	}
	eb = E & 1
aw:
	lZ = m.G1
	if lZ == 0 {
		goto ax
	}
	b1 = eb
	b2 = E
	aT = bZ
	b3 = aa
	at = b0
	aU = ar
ay:
	ma = m.G1
	if ma == 0 {
		goto az
	}
	eg = b3
aA:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(k == 8) != 0 {
		goto aB
	}
	hd = b2
aC:
	he = b1
	b4 = eg
	ab = hd
aD:
	m1 = m.G1
	if m1 == 0 {
		goto aE
	}
	ew = he
	ex = aT
aF:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(k == 9) != 0 {
		goto aG
	}
aH:
	aW = ew
	S = ab
	b5 = ex
	br = b4
	av = at
	aw = aU
d:
	m5 = m.G1
	if m5 == 0 {
		goto aI
	}
	cZ = b5
aJ:
	m7 = m.G1
	if m7 == 0 {
		goto aK
	}
	ez = cZ
aL:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(k == 10) != 0 {
		goto aM
	}
aN:
	eA = ez
n:
	na = m.G1
	if na == 0 {
		goto aO
	}
	b6 = aW
	T = S
	c0 = eA
	U = br
aP:
	nd = m.G1
	if b6 != 0 {
		goto aQ
	}
	hg = 1
aR:
	if hg == 0 {
		c3 = b6
		c4 = c0
		b8 = av
		b9 = aw
		goto o
	}
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(k == 11) != 0 {
		goto aS
	}
	bs = c0
aT:
	nh = m.G1
	if nh == 0 {
		goto aU
	}
	b7 = b6
	c1 = bs
	eD = av
	eE = aw
aV:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(k == 12) != 0 {
		goto aW
	}
	aX = c1
aX:
	nm = m.G1
	if nm == 0 {
		goto aY
	}
	eG = b7
	eH = eD
	eI = eE
aZ:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(k == 13) != 0 {
		goto a0
	}
	aY = eG
a1:
	nq = m.G1
	if nq == 0 {
		goto a2
	}
	hB = aX
	hC = eH
	hD = eI
a3:
	c3 = aY
	c4 = hB
	b8 = hC
	b9 = hD
o:
	nr = m.G1
	if nr == 0 {
		goto a4
	}
a5:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(k == 14) != 0 {
		goto a6
	}
	aZ = T
a7:
	nv = m.G1
	if nv == 0 {
		goto a8
	}
	hI = c3
	hJ = c4
	hK = f
	hL = U
a9:
	c6 = hI
	cb = aZ
	cc = hJ
	bt = hK
	bu = hL
	ac = b8
	ad = b9
h:
	nx = m.G1
	if nx != 0 {
		goto ba
	}
	c7 = base.B2i32(l != 25)
bb:
	ny = m.G1
	if ny == 0 {
		goto bc
	}
	cd = c7
	c8 = cb
	c9 = cc
bd:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(k == 15) != 0 {
		goto be
	}
	a0 = c8
bf:
	nE = m.G1
	if nE == 0 {
		goto bg
	}
	dc = cd
	dd = g
	eM = c9
	ce = bt
	eN = bu
bh:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(k == 16) != 0 {
		goto bi
	}
	cf = a0
bj:
	nL = m.G1
	if nL == 0 {
		goto bk
	}
	hQ = dc
	hR = eN
bl:
	hS = hQ
	eP = dd
	eQ = cf
	eR = eM
	eS = ce
	eT = hR
bm:
	nM = m.G1
	if nM == 0 {
		goto bn
	}
	hU = hS
bo:
	hV = hU
	hW = eP
	hX = eQ
	hY = eR
	hZ = eS
	h0 = eT
bp:
	nN = m.G1
	if nN == 0 {
		goto bq
	}
	bv = hV
	h2 = hX
	cg = hY
	de = h0
br:
	h3 = hW
	h4 = i
	df = h2
	eU = hZ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = m.G1
	if nO == 0 {
		goto bt
	}
	dg = h3
	dh = h4
bu:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(k == 17) != 0 {
		goto bv
	}
	a1 = eU
bw:
	nU = m.G1
	if nU == 0 {
		goto bx
	}
	eY = dg
	eZ = dh
	e0 = df
by:
	nV = m.G1
	if nV == 0 {
		aA = e
		aB = bv
		aC = eY
		aD = eZ
		aE = d
		aF = e0
		aG = cg
		aH = a1
		ai = de
		aI = ac
		aJ = H
		aK = ad
		aL = h
		aM = l
		goto b
	}
	a2 = bv
	ax = eY
	a3 = eZ
	ae = e0
	e1 = cg
	h7 = a1
	h8 = de
	h9 = ac
	ia = H
	ib = ad
	bw = h
	bx = l
bz:
	nW = m.G1
	if nW == 0 {
		goto bA
	}
	a4 = e1
	ch = h7
	by = h8
	a5 = h9
	a6 = ia
	a7 = ib
bB:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(k == 18) != 0 {
		goto bC
	}
	bz = e
bD:
	n2 = m.G1
	if n2 == 0 {
		goto bE
	}
	P = bz
	ay = a2
	bA = ax
	V = a3
	K = ae
	W = a4
	il = ch
	e8 = by
	ci = a5
	cj = a6
	af = a7
	ag = bw
	ah = bx
bF:
	n7 = m.G1
	if n7 == 0 {
		goto bG
	}
	fa = il
	bB = e8
bH:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(k == 19) != 0 {
		goto bI
	}
	dj = fa
bJ:
	ob = m.G1
	if ob == 0 {
		goto bK
	}
	cn = ay
	co = bA
	fg = dj
	dn = bB
	do = ci
	dp = cj
bL:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(k == 20) != 0 {
		goto bM
	}
	bC = fg
bN:
	oo = m.G1
	if oo == 0 {
		goto bO
	}
	bD = P
	dq = cn
	az = co
	a8 = V
	a9 = K
	ba = W
	bE = bC
	dr = dn
	bb = do
	bc = dp
	bd = af
	be = ag
	bf = ah
i:
	op = m.G1
	if op == 0 {
		goto bP
	}
	bF = dq
	cp = dr
bQ:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(k == 21) != 0 {
		goto bR
	}
	cq = bD
bS:
	ot = m.G1
	if ot == 0 {
		goto bT
	}
	iH = d
	iI = a9
	iJ = bE
bU:
	bG = cq
	bH = bF
	bI = az
	bJ = a8
	bK = iH
	bL = iI
	bM = ba
	bN = iJ
	bO = cp
	bP = bb
	bQ = bc
	bR = bd
	bS = be
	bT = bf
c:
	ow = m.G1
	if ow != 0 {
		goto bV
	}
	iK = 1
bW:
	aA = bG
	aB = bH
	aC = bI
	aD = bJ
	aE = bK
	aF = bL
	aG = bM
	aH = bN
	ai = iK
	aI = bP
	aJ = bQ
	aK = bR
	aL = bS
	aM = bT
b:
	ox = m.G1
	if ox == 0 {
		goto bX
	}
	fn = aA
	fo = aB
	fp = aC
	fq = aD
	fr = aE
	fs = aF
	ft = aG
	fu = aH
	fv = ai
	fw = aI
	fx = c
	fy = k
	fz = aJ
	fA = aK
	fB = aL
	fC = aM
bY:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(fy == 22) != 0 {
		goto bZ
	}
b0:
	oA = m.G1
	if oA == 0 {
		goto b1
	}
	iL = fn
	iM = fo
	iN = fp
	iO = fq
	iP = fr
	iQ = fs
	iR = ft
	iS = fu
	iT = fv
	iU = fw
	iV = fx
	iW = fy
	iX = fz
	iY = fA
	iZ = fB
	i0 = fC
b2:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(iW == 23) != 0 {
		goto b3
	}
b4:
	oD = m.G1
	if oD == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 60
	i6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(I)))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(I)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(I)+20))
	jc = *(*int32)(unsafe.Add(a, uint32(I)+24))
	jd = *(*int32)(unsafe.Add(a, uint32(I)+28))
	je = *(*int32)(unsafe.Add(a, uint32(I)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(I)+36))
	jg = *(*int32)(unsafe.Add(a, uint32(I)+40))
	jh = *(*int32)(unsafe.Add(a, uint32(I)+44))
	ji = *(*int32)(unsafe.Add(a, uint32(I)+48))
	jj = *(*int32)(unsafe.Add(a, uint32(I)+52))
	jk = *(*int32)(unsafe.Add(a, uint32(I)+56))
	jl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = i7
	O = jl
	g = i8
	i = i9
	d = ja
	D = jb
	F = jc
	fD = jd
	fE = je
	aj = jf
	fF = jg
	ak = jh
	al = ji
	am = jj
	an = jk
	goto u
a:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = C
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 4
	oJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = B
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 60
	m.StepsLeft = b
	return 0
v:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	k = js
	goto w
x:
	ju = m.G0
	fG = ju - 80
	m.G0 = fG
	jv = *(*int32)(unsafe.Add(a, uint32(d)))
	fH = int32(uint32(jv)>>8) & 127
	aN = fH
	ao = fH - 24
	c = fG
	goto y
z:
	switch ao {
	case 0:
		a2 = O
		ax = g
		a3 = i
		ae = D
		e1 = F
		h7 = aN
		h8 = ao
		h9 = aj
		ia = ak
		ib = al
		bw = am
		bx = an
		goto bz
	case 1, 2, 3, 4:
		bD = e
		dq = O
		az = g
		a8 = i
		a9 = D
		ba = F
		bE = aN
		dr = ao
		bb = aj
		bc = ak
		bd = al
		be = am
		bf = an
		goto i
	case 5:
		P = e
		ay = O
		bA = g
		V = i
		K = D
		W = F
		il = aN
		e8 = ao
		ci = aj
		cj = ak
		af = al
		ag = am
		ah = an
		goto bF
	default:
	}
	fI = base.B2i32(aN != 103)
	if aN != 103 {
		bD = e
		dq = O
		az = g
		a8 = i
		a9 = D
		ba = F
		bE = fI
		dr = ao
		bb = aj
		bc = ak
		bd = al
		be = am
		bf = an
		goto i
	}
	dt = fI
	goto A
B:
	fK = 1
	m.StepsLeft = b - 1
	jy = Fn5312(m, e, O, d, fK)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == fK {
		n = e
		o = O
		p = g
		q = i
		r = d
		s = D
		t = F
		u = dt
		v = ao
		w = aj
		x = c
		y = ak
		z = al
		A = am
		B = an
		C = 0
		goto a
	}
	cr = jy
	goto C
D:
	if cr == 0 {
		goto b6
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O+12)))
	fL = aO
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(fL+8)))
	if bg != 0 {
		goto b8
	}
b9:
	fM = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	fN = 4
	du = *(*int32)(unsafe.Add(a, uint32(aO+fN)))
	*(*int32)(unsafe.Add(a, uint32(fM+fN))) = du
	if du != 0 {
		goto ca
	}
cb:
	fO = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	if fO == 25 {
		bU = bg
		goto p
	}
	fP = bg
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(fP+8)))
	if aP != 0 {
		goto cd
	}
ce:
	fQ = 4
	fR = aO + fQ
	fS = aP + fQ
	jD = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = jD
	*(*int32)(unsafe.Add(a, uint32(fS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = aP
	fT = *(*int32)(unsafe.Add(a, uint32(fR)))
	if fT == 0 {
		bU = aP
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(fT+8))) = aO
	bU = aP
p:
	fU = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = fU
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(fU+4))) = fV
	jE = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(jE)))
	if ap&1 != 0 {
		goto cf
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	jG = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	jH = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	jI = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	fW = jG
	fX = jF
	dv = jH
	dw = jI
cg:
	bV = dw
	f = bU
	cs = base.B2i32(8191 < uint32(dw))
	Y = fW
	G = dv + 1
	Z = fX
	h = dv
	l = fO
	goto E
b6:
	aA = e
	aB = O
	aC = g
	aD = i
	aE = d
	aF = D
	aG = F
	aH = cr
	ai = 0
	aI = aj
	aJ = ak
	aK = al
	aL = am
	aM = an
	goto b
b8:
	jB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if jB&-2 != 2 {
		fL = bg
		goto b7
	}
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(du+8))) = fM
	goto cb
cd:
	jC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if jC&-2 != 2 {
		fP = aP
		goto cc
	}
	goto ce
cf:
	fW = int32(uint32(ap) >> 17)
	fX = fV
	dv = int32(uint32(ap)>>1) & 7
	dw = int32(uint32(ap)>>4) & 8191
	goto cg
F:
	if cs != 0 {
		ct = cs
		goto e
	}
	jK = base.B2i32(32767 < uint32(Y))
	if 32767 < uint32(Y) {
		ct = jK
		goto e
	}
	fY = base.B2i32(7 < uint32(G))
	if 7 < uint32(G) {
		ct = fY
		goto e
	}
	if Z != 0 {
		ct = fY
		goto e
	}
	fZ = 1
	f0 = G << (uint(fZ) % 32)
	gg = f0
	j = f0 | (bV<<4 | Y<<17) | fZ
	goto J
e:
	dx = ct
	goto G
H:
	dy = 0
	jM = m.G1
	if jM == 2 {
		goto ch
	}
	cu = Y
	cv = bV
	cw = G
	bi = Z
	f1 = dy
	f2 = dy
ci:
	jX = m.G1
	if jX == 2 {
		goto cj
	}
	cx = dy
ck:
	j4 = m.G1
	if j4 == 0 {
		goto cl
	}
	aq = f1
	dA = f2
cm:
	j8 = m.G1
	f4 = 0
	if base.B2i32(j8 == f4)|base.B2i32(cx == f4) != 0 {
		goto cn
	}
	aQ = bi
co:
	kb = m.G1
	if kb == 0 {
		goto cp
	}
	cy = cu
	dB = cv
	dC = cw
cq:
	kd = m.G1
	if kd == 0 {
		goto cr
	}
	cz = cy
cs:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(cx == 1) != 0 {
		goto ct
	}
cu:
	f9 = cz
cv:
	kg = m.G1
	if kg != 0 {
		goto cw
	}
	dD = dA + 628
cx:
	ga = f9
	dE = dC
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = m.G1
	if kh != 0 {
		goto cz
	}
	dF = aq + 12
cA:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(cx == 2) != 0 {
		goto cB
	}
cC:
	kl = m.G1
	if kl == 0 {
		goto cD
	}
	gb = dE
cE:
	kn = m.G1
	if kn == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ge = 1
	kz = m.G1
	if kz == ge {
		n = e
		o = bV
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = dx
		w = Y
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = ge
		goto a
	}
	gf = gd
	goto I
ch:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 24
	jQ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(bh)))
	jS = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	cu = jR
	cv = jW
	cw = jS
	bi = jT
	f1 = jU
	f2 = jV
	goto ci
j:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = dK
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dG
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = dA
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 24
	gd = 0
	goto q
cj:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cx = j3
	goto ck
cl:
	j5 = m.G0
	dz = j5 - 16
	m.G0 = dz
	j6 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = 0
	if bi != 0 {
		goto cG
	}
cH:
	aq = dz
	dA = j6
	goto cm
cG:
	f3 = bi + 4
	j7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = j7 + 1
	goto cH
cn:
	f5 = 1
	m.StepsLeft = b - 1
	j9 = Fn4841(m, 10, bi, 20, f5)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == f5 {
		dG = cu
		dH = cv
		dI = cw
		dJ = bi
		dK = 0
		goto j
	}
	aQ = j9
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(aQ+16))) = cw
	f6 = aQ + 12
	*(*int32)(unsafe.Add(a, uint32(f6))) = cv
	f7 = aQ + 8
	*(*int32)(unsafe.Add(a, uint32(f7))) = cu
	kc = *(*int32)(unsafe.Add(a, _consts[50]))
	cy = kc
	dB = f7
	dC = f6
	goto cq
cr:
	if cy != 0 {
		f9 = cy
		goto cv
	}
	cz = aq + 8
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn8975(m, cz)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	kf = m.G1
	if kf == f8 {
		dG = cz
		dH = dB
		dI = dC
		dJ = aQ
		dK = f8
		goto j
	}
	goto cu
cw:
	dD = dB
	goto cx
cz:
	dF = ga
	goto cA
cB:
	m.StepsLeft = b - 1
	kj = Fn7367(m, dD, aQ, 4621, dF)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		dG = dF
		dH = dD
		dI = dE
		dJ = aQ
		dK = 2
		goto j
	}
	goto cC
cD:
	cA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	km = base.B2i32(cA == 0)
	if cA == 0 {
		ga = km
		dE = cA
		goto cy
	}
	gb = cA
	goto cE
cF:
	ko = *(*int32)(unsafe.Add(a, _consts[50]))
	if ko == 0 {
		goto cI
	}
	gc = gb
cJ:
	m.G0 = aq + 16
	gd = gc
	goto q
cI:
	m.StepsLeft = b - 1
	Fn8978(m, aq+8)
	a = m.M
	b = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gc = kp
	goto cJ
K:
	dL = gg
	goto L
M:
	if dL == 0 {
		goto cK
	}
cL:
	gh = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = j
	gj = gh
	goto U
cM:
	dM = kC
	goto N
cK:
	kC = base.B2i32(j&3 == 0)
	if j&3 == 0 {
		goto cM
	}
	goto cL
O:
	m.StepsLeft = b - 1
	Fn4361(m, e, j)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = dM
		w = Y
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = 2
		goto a
	}
	goto P
Q:
	gi = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = j
	dN = gi
	goto R
S:
	m.StepsLeft = b - 1
	Fn4361(m, e, j)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = dN
		w = Y
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = 3
		goto a
	}
	goto T
V:
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	kK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bk = kJ >> 15
	bW = kK
	goto W
X:
	gk = kL
	goto Y
Z:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 4) != 0 {
		goto cN
	}
	dO = bW
cO:
	kP = m.G1
	if kP == 0 {
		L = dO
		gq = Z
		goto af
	}
	cB = dO
	goto aa
cN:
	gl = 0
	m.StepsLeft = b - 1
	kN = Fn5305(m, e, bk, bW, 57, gl, gl)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = bk
		w = bW
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = 4
		goto a
	}
	dO = kN
	goto cO
ab:
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G<<(uint(gm)%32) | gm
	cC = c + 32
	goto ac
ad:
	gn = 1
	m.StepsLeft = b - 1
	kS = Fn5308(m, e, bk, cB, 59, gn, cC)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == gn {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = bk
		w = cB
		x = c
		y = G
		z = cC
		A = h
		B = l
		C = 5
		goto a
	}
	gp = kS
	goto ae
ag:
	dP = g + 12
	cD = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = cD
	*(*int32)(unsafe.Add(a, uint32(dP))) = L
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = L
	if D == 0 {
		fn = e
		fo = j
		fp = g
		fq = i
		fr = d
		fs = D
		ft = F
		fu = f
		fv = dP
		fw = L
		fx = c
		fy = k
		fz = G
		fA = cD
		fB = h
		fC = l
		goto bY
	}
	m.StepsLeft = b - 1
	R = Fn9751(m, 24)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = L
	*(*int32)(unsafe.Add(a, uint32(R+8))) = d
	*(*int32)(unsafe.Add(a, uint32(R+16))) = G
	*(*int32)(unsafe.Add(a, uint32(R+20))) = F
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(R+4))) = gr
	gs = 12
	gt = D + gs
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = G + gu
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv
	gw = R + gs
	*(*int32)(unsafe.Add(a, uint32(gw))) = gu + 1
	kV = *(*int32)(unsafe.Add(a, uint32(D)))
	if kV == gr {
		goto cQ
	}
	gx = 4
	kW = *(*int32)(unsafe.Add(a, uint32(D+gx)))
	*(*int32)(unsafe.Add(a, uint32(kW+gx))) = R
cR:
	gy = f + 8
	*(*int32)(unsafe.Add(a, uint32(gy))) = L
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(D+gz))) = R
	*(*int32)(unsafe.Add(a, uint32(L+gz))) = f
	cE = f
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if gA != 0 {
		cE = gA
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cE
	dQ = j & 1
	dR = gy
	cF = cE
	H = gv
	ar = gw
	goto ah
cP:
	aA = e
	aB = j
	aC = g
	aD = i
	aE = d
	aF = D
	aG = F
	aH = f
	ai = 0
	aI = L
	aJ = G
	aK = cD
	aL = h
	aM = l
	goto b
cQ:
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	goto cR
ai:
	if dQ == 0 {
		goto cT
	}
	k2 = base.B2i32(j&16 == 0)
	if j&16 == 0 {
		c6 = j
		cb = k2
		cc = dR
		bt = f
		bu = cF
		ac = L
		ad = ar
		goto h
	}
	dS = int32(uint32(j)>>4) & 8191
	gB = 0
	gC = int32(uint32(j) >> 17)
	gD = int32(uint32(j)>>1) & 7
cU:
	aR = gD - 1
	bX = dS
	bY = gB
	aa = gC
	cH = base.B2i32(8191 < uint32(dS))
	goto aj
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	kY = base.B2i32(cG&1 == 0)
	if cG&1 == 0 {
		c6 = j
		cb = cG
		cc = kY
		bt = f
		bu = cF
		ac = L
		ad = ar
		goto h
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k0 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	k1 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dS = cG
	gB = kZ
	gC = k0
	gD = k1
	goto cU
ak:
	if cH != 0 {
		cI = cH
		goto f
	}
	k4 = base.B2i32(32767 < uint32(aa))
	if 32767 < uint32(aa) {
		cI = k4
		goto f
	}
	dT = base.B2i32(7 < uint32(aR))
	if 7 < uint32(aR) {
		cI = dT
		goto f
	}
	if bY != 0 {
		cI = dT
		goto f
	}
	gE = aa << 17
	gF = 1
	gG = gE | bX<<4 | aR<<(uint(gF)%32)
	gV = gG
	bZ = gE
	b0 = dT
	E = gG | gF
	goto ao
f:
	dU = cI
	goto al
am:
	dV = 0
	k6 = m.G1
	if k6 == 2 {
		goto cV
	}
	cJ = aa
	cK = bX
	cL = aR
	bm = bY
	gH = dV
	gI = dV
cW:
	lh = m.G1
	if lh == 2 {
		goto cX
	}
	cM = dV
cY:
	lo = m.G1
	if lo == 0 {
		goto cZ
	}
	as = gH
	dX = gI
c0:
	ls = m.G1
	gK = 0
	if base.B2i32(ls == gK)|base.B2i32(cM == gK) != 0 {
		goto c1
	}
	aS = bm
c2:
	lv = m.G1
	if lv == 0 {
		goto c3
	}
	cN = cJ
	dY = cK
	dZ = cL
c4:
	lx = m.G1
	if lx == 0 {
		goto c5
	}
	cO = cN
c6:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(cM == 1) != 0 {
		goto c7
	}
c8:
	gP = cO
c9:
	lA = m.G1
	if lA != 0 {
		goto da
	}
	d0 = dX + 628
db:
	gQ = gP
	d1 = dZ
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lB = m.G1
	if lB != 0 {
		goto dd
	}
	d2 = as + 12
de:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(cM == 2) != 0 {
		goto df
	}
dg:
	lF = m.G1
	if lF == 0 {
		goto dh
	}
	gR = d1
di:
	lH = m.G1
	if lH == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lT = m.G1
	if lT == 1 {
		n = e
		o = aR
		p = g
		q = i
		r = d
		s = bX
		t = bY
		u = f
		v = aa
		w = dU
		x = c
		y = H
		z = ar
		A = h
		B = l
		C = 6
		goto a
	}
	gU = gT
	goto an
cV:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 24
	la = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(bl)))
	lc = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	le = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	lg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	cJ = lb
	cK = lg
	cL = lc
	bm = ld
	gH = le
	gI = lf
	goto cW
k:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = d7
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = d3
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = dX
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 24
	gT = 0
	goto r
cX:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	cM = ln
	goto cY
cZ:
	lp = m.G0
	dW = lp - 16
	m.G0 = dW
	lq = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = 0
	if bm != 0 {
		goto dk
	}
dl:
	as = dW
	dX = lq
	goto c0
dk:
	gJ = bm + 4
	lr = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = lr + 1
	goto dl
c1:
	gL = 1
	m.StepsLeft = b - 1
	lt = Fn4841(m, 10, bm, 20, gL)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == gL {
		d3 = cJ
		d4 = cK
		d5 = cL
		d6 = bm
		d7 = 0
		goto k
	}
	aS = lt
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(aS+16))) = cL
	gM = aS + 12
	*(*int32)(unsafe.Add(a, uint32(gM))) = cK
	gN = aS + 8
	*(*int32)(unsafe.Add(a, uint32(gN))) = cJ
	lw = *(*int32)(unsafe.Add(a, _consts[50]))
	cN = lw
	dY = gN
	dZ = gM
	goto c4
c5:
	if cN != 0 {
		gP = cN
		goto c9
	}
	cO = as + 8
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn8975(m, cO)
	a = m.M
	b = m.StepsLeft
	gO = 1
	lz = m.G1
	if lz == gO {
		d3 = cO
		d4 = dY
		d5 = dZ
		d6 = aS
		d7 = gO
		goto k
	}
	goto c8
da:
	d0 = dY
	goto db
dd:
	d2 = gQ
	goto de
df:
	m.StepsLeft = b - 1
	lD = Fn7367(m, d0, aS, 4621, d2)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		d3 = d2
		d4 = d0
		d5 = d1
		d6 = aS
		d7 = 2
		goto k
	}
	goto dg
dh:
	cP = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lG = base.B2i32(cP == 0)
	if cP == 0 {
		gQ = lG
		d1 = cP
		goto dc
	}
	gR = cP
	goto di
dj:
	lI = *(*int32)(unsafe.Add(a, _consts[50]))
	if lI == 0 {
		goto dm
	}
	gS = gR
dn:
	m.G0 = as + 16
	gT = gS
	goto r
dm:
	m.StepsLeft = b - 1
	Fn8978(m, as+8)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gS = lJ
	goto dn
ap:
	cQ = gV
	goto aq
ar:
	if cQ != 0 {
		ea = cQ
		goto m
	}
	d8 = E & 3
	if d8 != 0 {
		ea = d8
		goto m
	}
	d9 = d8
	goto as
at:
	m.StepsLeft = b - 1
	Fn4361(m, e, E)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		n = e
		o = d9
		p = g
		q = i
		r = d
		s = E
		t = bZ
		u = f
		v = aa
		w = b0
		x = c
		y = H
		z = ar
		A = h
		B = l
		C = 7
		goto a
	}
	goto au
av:
	eb = ea
	goto aw
ax:
	if eb == 0 {
		goto do
	}
	if E&65536 != 0 {
		goto dp
	}
	gW = int32(uint32(E)>>1) & 7
	ed = int32(uint32(E)>>4) & 4095
	gX = 0
	ee = int32(uint32(E) >> 17)
dq:
	b1 = ee
	b2 = ed | 4096
	aT = gW
	b3 = ed
	at = gX
	aU = base.B2i32(32767 < uint32(ee))
	goto ay
dr:
	l7 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	l8 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	l9 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	gW = l8
	ed = ec
	gX = l7
	ee = l9
	goto dq
do:
	ec = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ec&4096 == 0 {
		goto dr
	}
	aW = 0
	S = E
	b5 = bZ
	br = ec
	av = b0
	aw = ar
	goto d
dp:
	aW = 0
	S = E
	b5 = bZ
	br = aa
	av = b0
	aw = ar
	goto d
az:
	if aU != 0 {
		cR = b3
		goto g
	}
	mb = base.B2i32(8191 < uint32(b3))
	if 8191 < uint32(b3) {
		cR = mb
		goto g
	}
	ef = base.B2i32(7 < uint32(aT))
	if 7 < uint32(aT) {
		cR = ef
		goto g
	}
	if at != 0 {
		cR = ef
		goto g
	}
	gY = 1
	gZ = b1<<17 | b2<<4 | aT<<(uint(gY)%32)
	he = gZ
	b4 = ef
	ab = gZ | gY
	goto aD
g:
	eg = cR
	goto aA
aB:
	eh = 0
	md = m.G1
	if md == 2 {
		goto ds
	}
	cS = b1
	cT = b2
	cU = aT
	bp = at
	g0 = eh
	g1 = eh
dt:
	mo = m.G1
	if mo == 2 {
		goto du
	}
	cV = eh
dv:
	mv = m.G1
	if mv == 0 {
		goto dw
	}
	au = g0
	ej = g1
dx:
	mz = m.G1
	g3 = 0
	if base.B2i32(mz == g3)|base.B2i32(cV == g3) != 0 {
		goto dy
	}
	aV = bp
dz:
	mC = m.G1
	if mC == 0 {
		goto dA
	}
	cW = cS
	ek = cT
	el = cU
dB:
	mE = m.G1
	if mE == 0 {
		goto dC
	}
	cX = cW
dD:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(cV == 1) != 0 {
		goto dE
	}
dF:
	g8 = cX
dG:
	mH = m.G1
	if mH != 0 {
		goto dH
	}
	em = ej + 628
dI:
	g9 = g8
	en = el
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = m.G1
	if mI != 0 {
		goto dK
	}
	eo = au + 12
dL:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(cV == 2) != 0 {
		goto dM
	}
dN:
	mM = m.G1
	if mM == 0 {
		goto dO
	}
	ha = en
dP:
	mO = m.G1
	if mO == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m0 = m.G1
	if m0 == 1 {
		n = e
		o = b1
		p = g
		q = i
		r = d
		s = b2
		t = aT
		u = f
		v = eg
		w = at
		x = c
		y = H
		z = aU
		A = h
		B = l
		C = 8
		goto a
	}
	hd = hc
	goto aC
ds:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 24
	mh = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(bo)))
	mj = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	mn = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cS = mi
	cT = mn
	cU = mj
	bp = mk
	g0 = ml
	g1 = mm
	goto dt
l:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = et
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ep
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = ej
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 24
	hc = 0
	goto s
du:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	cV = mu
	goto dv
dw:
	mw = m.G0
	ei = mw - 16
	m.G0 = ei
	mx = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = 0
	if bp != 0 {
		goto dR
	}
dS:
	au = ei
	ej = mx
	goto dx
dR:
	g2 = bp + 4
	my = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = my + 1
	goto dS
dy:
	g4 = 1
	m.StepsLeft = b - 1
	mA = Fn4841(m, 10, bp, 20, g4)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == g4 {
		ep = cS
		eq = cT
		er = cU
		es = bp
		et = 0
		goto l
	}
	aV = mA
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(aV+16))) = cU
	g5 = aV + 12
	*(*int32)(unsafe.Add(a, uint32(g5))) = cT
	g6 = aV + 8
	*(*int32)(unsafe.Add(a, uint32(g6))) = cS
	mD = *(*int32)(unsafe.Add(a, _consts[50]))
	cW = mD
	ek = g6
	el = g5
	goto dB
dC:
	if cW != 0 {
		g8 = cW
		goto dG
	}
	cX = au + 8
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn8975(m, cX)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	mG = m.G1
	if mG == g7 {
		ep = cX
		eq = ek
		er = el
		es = aV
		et = g7
		goto l
	}
	goto dF
dH:
	em = ek
	goto dI
dK:
	eo = g9
	goto dL
dM:
	m.StepsLeft = b - 1
	mK = Fn7367(m, em, aV, 4621, eo)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		ep = eo
		eq = em
		er = en
		es = aV
		et = 2
		goto l
	}
	goto dN
dO:
	cY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mN = base.B2i32(cY == 0)
	if cY == 0 {
		g9 = mN
		en = cY
		goto dJ
	}
	ha = cY
	goto dP
dQ:
	mP = *(*int32)(unsafe.Add(a, _consts[50]))
	if mP == 0 {
		goto dT
	}
	hb = ha
dU:
	m.G0 = au + 16
	hc = hb
	goto s
dT:
	m.StepsLeft = b - 1
	Fn8978(m, au+8)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	hb = mQ
	goto dU
aE:
	eu = 1
	m2 = base.B2i32(ab == 0)
	if ab == 0 {
		aW = eu
		S = ab
		b5 = m2
		br = b4
		av = at
		aw = aU
		goto d
	}
	ev = ab & 3
	if ev != 0 {
		aW = eu
		S = ab
		b5 = ev
		br = b4
		av = at
		aw = aU
		goto d
	}
	ew = eu
	ex = ev
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4361(m, e, ab)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		n = e
		o = ew
		p = g
		q = i
		r = d
		s = ab
		t = ex
		u = f
		v = b4
		w = at
		x = c
		y = H
		z = aU
		A = h
		B = l
		C = 9
		goto a
	}
	goto aH
aI:
	m6 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = S
	cZ = base.B2i32(S == 0)
	goto aJ
aK:
	if cZ != 0 {
		eA = cZ
		goto n
	}
	ey = S & 3
	if ey != 0 {
		eA = ey
		goto n
	}
	ez = ey
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4361(m, e, S)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		n = e
		o = aW
		p = g
		q = i
		r = d
		s = S
		t = ez
		u = f
		v = br
		w = av
		x = c
		y = H
		z = aw
		A = h
		B = l
		C = 10
		goto a
	}
	goto aN
aO:
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	hf = d + 20
	nc = *(*int32)(unsafe.Add(a, uint32(hf)))
	b6 = base.B2i32(aW == 0)
	T = nb >> 15
	c0 = hf
	U = nc
	goto aP
aQ:
	hg = nd
	goto aR
aS:
	hh = 0
	m.StepsLeft = b - 1
	nf = Fn5305(m, e, T, U, 57, hh, hh)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		n = e
		o = b6
		p = g
		q = i
		r = d
		s = T
		t = c0
		u = f
		v = U
		w = av
		x = c
		y = H
		z = aw
		A = h
		B = l
		C = 11
		goto a
	}
	bs = nf
	goto aT
aU:
	hi = 8
	hj = bs + hi
	eB = f + hi
	ni = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = ni
	*(*int32)(unsafe.Add(a, uint32(eB))) = bs
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = f
	eC = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = 0
	hl = base.B2i32(eC == hk)
	if hl == hk {
		goto dV
	}
	hn = eC
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	b7 = eB
	c1 = c + 16
	eD = hn
	eE = hl
	goto aV
dV:
	hm = eC + 4
	*(*int32)(unsafe.Add(a, uint32(hm))) = bs
	hn = hm
	goto dW
aW:
	ho = 1
	m.StepsLeft = b - 1
	nk = Fn5308(m, e, T, U, 53, ho, c1)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == ho {
		n = e
		o = b7
		p = g
		q = i
		r = d
		s = T
		t = c1
		u = f
		v = U
		w = eD
		x = c
		y = H
		z = eE
		A = h
		B = l
		C = 12
		goto a
	}
	aX = nk
	goto aX
aY:
	hp = aX + 8
	hq = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	*(*int32)(unsafe.Add(a, uint32(b7))) = aX
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = f
	eF = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = 0
	hs = base.B2i32(eF == hr)
	if hs == hr {
		goto dX
	}
	hu = eF
dY:
	eG = hu
	eH = hs
	eI = hq
	goto aZ
dX:
	ht = eF + 4
	*(*int32)(unsafe.Add(a, uint32(ht))) = aX
	hu = ht
	goto dY
a0:
	hv = 0
	m.StepsLeft = b - 1
	no = Fn5305(m, e, T, U, 57, hv, hv)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		n = e
		o = eG
		p = g
		q = i
		r = d
		s = T
		t = aX
		u = f
		v = U
		w = eH
		x = c
		y = H
		z = eI
		A = h
		B = l
		C = 13
		goto a
	}
	aY = no
	goto a1
a2:
	hw = 8
	hx = aY + hw
	hy = f + hw
	eJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = eJ
	*(*int32)(unsafe.Add(a, uint32(hy))) = aY
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = f
	c2 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = base.B2i32(c2 == 0)
	if c2 == 0 {
		c3 = aY
		c4 = c2
		b8 = hz
		b9 = eJ
		goto o
	}
	hA = c2 + 4
	*(*int32)(unsafe.Add(a, uint32(hA))) = aY
	hB = hA
	hC = hz
	hD = eJ
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto a5
a6:
	hE = 1
	m.StepsLeft = b - 1
	nt = Fn5308(m, e, T, U, 52, hE, c)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == hE {
		n = e
		o = c3
		p = g
		q = i
		r = d
		s = T
		t = c4
		u = f
		v = U
		w = b8
		x = c
		y = H
		z = b9
		A = h
		B = l
		C = 14
		goto a
	}
	aZ = nt
	goto a7
a8:
	hF = 8
	c5 = aZ + hF
	hG = f + hF
	eK = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = eK
	*(*int32)(unsafe.Add(a, uint32(hG))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = f
	ca = *(*int32)(unsafe.Add(a, uint32(c5)))
	nw = base.B2i32(ca == 0)
	if ca == 0 {
		c6 = nw
		cb = aZ
		cc = eK
		bt = ca
		bu = c5
		ac = b8
		ad = b9
		goto h
	}
	hH = ca + 4
	*(*int32)(unsafe.Add(a, uint32(hH))) = aZ
	hI = hH
	hJ = eK
	hK = ca
	hL = c5
	goto a9
ba:
	c7 = c6
	goto bb
bc:
	if c7 != 0 {
		hS = c7
		eP = g
		eQ = cb
		eR = cc
		eS = bt
		eT = bu
		goto bm
	}
	hM = d + 20
	nz = *(*int32)(unsafe.Add(a, uint32(hM)))
	nA = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = hM
	c8 = nA >> 15
	c9 = nz
	goto bd
be:
	hN = 0
	m.StepsLeft = b - 1
	nC = Fn5305(m, e, c8, c9, 9, hN, hN)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		n = e
		o = cd
		p = g
		q = i
		r = d
		s = c8
		t = c9
		u = bt
		v = bu
		w = ac
		x = c
		y = H
		z = ad
		A = h
		B = l
		C = 15
		goto a
	}
	a0 = nC
	goto bf
bg:
	eL = a0 + 8
	da = g + 12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = db
	*(*int32)(unsafe.Add(a, uint32(da))) = a0
	*(*int32)(unsafe.Add(a, uint32(db+4))) = a0
	nF = base.B2i32(h == 0)
	if h == 0 {
		hV = cd
		hW = nF
		hX = a0
		hY = eL
		hZ = da
		h0 = db
		goto bp
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d)))
	nH = *(*int32)(unsafe.Add(a, uint32(cd)))
	dc = nH
	dd = nG >> 15
	eM = eL
	ce = da
	eN = db
	goto bh
bi:
	hO = 0
	m.StepsLeft = b - 1
	nJ = Fn5305(m, e, dd, dc, 9, hO, hO)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		n = e
		o = dc
		p = dd
		q = i
		r = d
		s = a0
		t = eM
		u = ce
		v = eN
		w = ac
		x = c
		y = H
		z = ad
		A = h
		B = l
		C = 16
		goto a
	}
	cf = nJ
	goto bj
bk:
	eO = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf+8))) = eO
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	hP = eO + 4
	*(*int32)(unsafe.Add(a, uint32(hP))) = cf
	hQ = hP
	hR = eO
	goto bl
bn:
	hT = base.B2i32(2147483646 < uint32(h))
	if 2147483646 < uint32(h) {
		bG = e
		bH = hT
		bI = eP
		bJ = i
		bK = d
		bL = eQ
		bM = eR
		bN = eS
		bO = eT
		bP = ac
		bQ = H
		bR = ad
		bS = h
		bT = l
		goto c
	}
	hU = hT
	goto bo
bq:
	h1 = 1
	bv = i + 12
	h2 = h + h1
	cg = d + 20
	de = h1
	goto br
bt:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = nQ >> 15
	dh = nP
	goto bu
bv:
	h5 = 0
	m.StepsLeft = b - 1
	nS = Fn5305(m, e, dg, dh, 9, h5, h5)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		n = e
		o = bv
		p = dg
		q = dh
		r = d
		s = df
		t = cg
		u = eU
		v = de
		w = ac
		x = c
		y = H
		z = ad
		A = h
		B = l
		C = 17
		goto a
	}
	a1 = nS
	goto bw
bx:
	eV = a1 + 8
	h6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = h6
	*(*int32)(unsafe.Add(a, uint32(bv))) = a1
	eW = h6 + 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = a1
	eX = df - 1
	if eX != 0 {
		h3 = eW
		h4 = eV
		df = eX
		eU = a1
		goto bs
	}
	eY = eW
	eZ = eV
	e0 = eX
	goto by
bA:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e2
	i1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i1
	ic = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ic
	id = ae + 8
	nX = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = 1
	*(*int32)(unsafe.Add(a, uint32(id))) = e1 - ie
	e3 = ae + 16
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(ie)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e2
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i1
	ig = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ig
	a4 = nY
	ch = e3
	by = e2
	a5 = nX
	a6 = ig
	a7 = ic
	goto bB
bC:
	ih = 1
	m.StepsLeft = b - 1
	n0 = Fn5421(m, e, a2, a7, a6, a3, d, ae, ih)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == ih {
		n = e
		o = a2
		p = ax
		q = a3
		r = d
		s = ae
		t = a4
		u = ch
		v = by
		w = a5
		x = c
		y = a6
		z = a7
		A = bw
		B = bx
		C = 18
		goto a
	}
	bz = n0
	goto bD
bE:
	if bz == 0 {
		aA = bz
		aB = a2
		aC = ax
		aD = a3
		aE = d
		aF = ae
		aG = a4
		aH = ch
		ai = by
		aI = a5
		aJ = a6
		aK = a7
		aL = bw
		aM = bx
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = a5
	ii = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ii != 0 {
		goto dZ
	}
	ij = d
	ik = ae
d0:
	di = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if di == 0 {
		bG = bz
		bH = a2
		bI = ax
		bJ = a3
		bK = ij
		bL = ik
		bM = a4
		bN = di
		bO = by
		bP = a5
		bQ = a6
		bR = a7
		bS = bw
		bT = bx
		goto c
	}
	e6 = ax + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7+4))) = di
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(e6))) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(n6+8))) = e7
	bG = bz
	bH = a2
	bI = ax
	bJ = a3
	bK = e6
	bL = e7
	bM = a4
	bN = di
	bO = by
	bP = a5
	bQ = a6
	bR = a7
	bS = bw
	bT = bx
	goto c
dZ:
	e4 = ax + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5+4))) = ii
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(e4))) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(n4+8))) = e5
	ij = e4
	ik = e5
	goto d0
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if e9 != 0 {
		bD = P
		dq = ay
		az = bA
		a8 = V
		a9 = K
		ba = W
		bE = e9
		dr = e8
		bb = ci
		bc = cj
		bd = af
		be = ag
		bf = ah
		goto i
	}
	fa = e9
	bB = 0
	goto bH
bI:
	im = 1
	m.StepsLeft = b - 1
	n9 = Fn5312(m, P, ay, d, im)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == im {
		n = P
		o = ay
		p = bA
		q = V
		r = d
		s = K
		t = W
		u = fa
		v = bB
		w = ci
		x = c
		y = cj
		z = af
		A = ag
		B = ah
		C = 19
		goto a
	}
	dj = n9
	goto bJ
bK:
	if dj == 0 {
		aA = P
		aB = ay
		aC = bA
		aD = V
		aE = d
		aF = K
		aG = W
		aH = dj
		ai = bB
		aI = ci
		aJ = cj
		aK = af
		aL = ag
		aM = ah
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	in = Q
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(in+8)))
	if dk != 0 {
		goto d2
	}
d3:
	io = dk
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(io+8)))
	if ck != 0 {
		goto d5
	}
d6:
	ip = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	iq = 4
	fb = *(*int32)(unsafe.Add(a, uint32(ck+iq)))
	*(*int32)(unsafe.Add(a, uint32(ip+iq))) = fb
	if fb != 0 {
		goto d7
	}
d8:
	ir = Q
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ir+8)))
	if cl != 0 {
		goto ea
	}
eb:
	is = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	it = 4
	fc = *(*int32)(unsafe.Add(a, uint32(cl+it)))
	*(*int32)(unsafe.Add(a, uint32(is+it))) = fc
	if fc != 0 {
		goto ec
	}
ed:
	cm = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	iu = 4
	fd = *(*int32)(unsafe.Add(a, uint32(Q+iu)))
	*(*int32)(unsafe.Add(a, uint32(cm+iu))) = fd
	if fd != 0 {
		goto ee
	}
ef:
	iv = 12
	dl = Q + 8
	of = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(ay+iv))) = of
	dm = bA + iv
	fe = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Q
	*(*int32)(unsafe.Add(a, uint32(dl))) = fe
	*(*int32)(unsafe.Add(a, uint32(fe+4))) = Q
	if K == 0 {
		iL = P
		iM = dl
		iN = dm
		iO = V
		iP = d
		iQ = K
		iR = W
		iS = fe
		iT = bB
		iU = Q
		iV = c
		iW = k
		iX = cm
		iY = af
		iZ = ag
		i0 = ah
		goto b2
	}
	m.StepsLeft = b - 1
	N = Fn9751(m, 24)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		aA = P
		aB = dl
		aC = dm
		aD = V
		aE = d
		aF = K
		aG = W
		aH = N
		ai = bB
		aI = Q
		aJ = cm
		aK = af
		aL = ag
		aM = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N+8))) = d
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(N+16))) = iw
	*(*int32)(unsafe.Add(a, uint32(N+20))) = W
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(N+4))) = ix
	iy = 12
	iz = K + iy
	og = *(*int32)(unsafe.Add(a, uint32(iz)))
	ff = og + iw
	*(*int32)(unsafe.Add(a, uint32(iz))) = ff
	*(*int32)(unsafe.Add(a, uint32(N+iy))) = ff
	oh = *(*int32)(unsafe.Add(a, uint32(K)))
	if oh == ix {
		goto eg
	}
	iA = 4
	oi = *(*int32)(unsafe.Add(a, uint32(K+iA)))
	*(*int32)(unsafe.Add(a, uint32(oi+iA))) = N
eh:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = N
	oj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ok = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = ok >> 15
	co = oj
	fg = N
	dn = ff
	do = Q
	dp = cm
	goto bL
d2:
	oc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if oc&-2 != 2 {
		in = dk
		goto d1
	}
	goto d3
d5:
	od = *(*int32)(unsafe.Add(a, uint32(ck)))
	if od&-2 != 2 {
		io = ck
		goto d4
	}
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(fb+8))) = ip
	goto d8
ea:
	oe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if oe&-2 != 2 {
		ir = cl
		goto d9
	}
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(fc+8))) = is
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(fd+8))) = cm
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	goto eh
bM:
	iB = 0
	m.StepsLeft = b - 1
	om = Fn5305(m, P, cn, co, 9, iB, iB)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		n = P
		o = cn
		p = co
		q = V
		r = d
		s = K
		t = W
		u = fg
		v = dn
		w = do
		x = c
		y = dp
		z = af
		A = ag
		B = ah
		C = 20
		goto a
	}
	bC = om
	goto bN
bO:
	fh = V + 12
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(bC+8))) = fi
	*(*int32)(unsafe.Add(a, uint32(fh))) = bC
	*(*int32)(unsafe.Add(a, uint32(fi+4))) = bC
	bG = P
	bH = cn
	bI = co
	bJ = V
	bK = fh
	bL = fi
	bM = W
	bN = bC
	bO = dn
	bP = do
	bQ = dp
	bR = af
	bS = ag
	bT = ah
	goto c
bP:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = iC
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	iD = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = iD
	bF = iD
	cp = iC
	goto bQ
bR:
	iE = 1
	m.StepsLeft = b - 1
	or = Fn5312(m, bD, bF, d, iE)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == iE {
		n = bD
		o = bF
		p = az
		q = a8
		r = d
		s = a9
		t = ba
		u = bE
		v = cp
		w = bb
		x = c
		y = bc
		z = bd
		A = be
		B = bf
		C = 21
		goto a
	}
	cq = or
	goto bS
bT:
	if cq == 0 {
		aA = cq
		aB = bF
		aC = az
		aD = a8
		aE = d
		aF = a9
		aG = ba
		aH = bE
		ai = cp
		aI = bb
		aJ = bc
		aK = bd
		aL = be
		aM = bf
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fj = *(*int32)(unsafe.Add(a, uint32(iF+8)))
	iG = 4
	fk = *(*int32)(unsafe.Add(a, uint32(iF+iG)))
	*(*int32)(unsafe.Add(a, uint32(fj+iG))) = fk
	if fk != 0 {
		goto ei
	}
ej:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ds == 0 {
		bG = cq
		bH = bF
		bI = az
		bJ = a8
		bK = fj
		bL = a9
		bM = ba
		bN = ds
		bO = cp
		bP = bb
		bQ = bc
		bR = bd
		bS = be
		bT = bf
		goto c
	}
	fl = az + 12
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = ds
	ou = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ov+8))) = fm
	iH = fl
	iI = fm
	iJ = ds
	goto bU
ei:
	*(*int32)(unsafe.Add(a, uint32(fk+8))) = fj
	goto ej
bV:
	iK = bO
	goto bW
bX:
	m.G0 = c + 80
	m.StepsLeft = b
	return ai
bZ:
	m.StepsLeft = b - 1
	Fn3907(m, 16867325, 0)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		n = fn
		o = fo
		p = fp
		q = fq
		r = fr
		s = fs
		t = ft
		u = fu
		v = fv
		w = fw
		x = fx
		y = fz
		z = fA
		A = fB
		B = fC
		C = 22
		goto a
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	Fn3907(m, 16867325, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		n = iL
		o = iM
		p = iN
		q = iO
		r = iP
		s = iQ
		t = iR
		u = iS
		v = iT
		w = iU
		x = iV
		y = iX
		z = iY
		A = iZ
		B = i0
		C = 23
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, eK, eL, eM, eN, eO, u, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, n, y, aa, J, K, bn, cG, cH, cI, cJ, cK, cL, e1 int32
	var e2, e3, e4, e5, e6, e7, f, e8, e9, av, C, cM, x, aw, bo, z int32
	var cN, fa, bp, ax, fb, cO, ay, az, ab, bq, cP, cQ, cR, cS, aA, br int32
	var bs, bt, fc, bu, aB, fd, cT, aC, bv, aD, aE, fe, aF, bw, cU, ff int32
	var cV, ac, ad, cW, fg, fh, fi, bx, aG, aH, by, p, d, q, bz, fj int32
	var cX, fk, fl, r, fm, bA, fn, cY, cZ, c0, bB, fo, fp, fq, fr, bC int32
	var aI, aJ, bD, bE, fs, ft, c1, fu, e, fv, fw, c2, c3, c4, bF, fx int32
	var c5, bG, aK, bH, fy, bI, c6, ae, fz, fA, fB, fC, fD, aL, fE, fF int32
	var fG, fH, D, c7, c8, bJ, fI, fJ, fK, fL, fM, fN, fO, aM, fP, fQ int32
	var c9, fR, bK, A, da, fS, db, bL, bM, fT, bN, fU, dc, fV, fW, aN int32
	var fX, fY, dd, fZ, bO, f0, de, df, f1, f2, f3, bP, bQ, bR, f4, f5 int32
	var f6, f7, f8, f9, aO, ga, gb, gc, dg, gd, o, ge, gf, af, gg, dh int32
	var gh, gi, gj, bS, gk, ag, gl, di, gm, dj, gn, bT, ah, gp, dk, gq int32
	var gr, gs, bU, gt, ai, gu, gv, bV, aP, bW, gw, dl, gx, gy, aj, gz int32
	var bX, dm, aQ, c, gA, dn, gB, gC, ak, gD, do, aR, gE, dp, gF, gG int32
	var al, gH, dq, dr, gI, gJ, aS, gK, ds, gL, gM, am, gN, dt, aT, gO int32
	var du, gP, gQ, L, gR, dv, gS, dw, gT, gU, gV, gW, gX, bY, gY, gZ int32
	var g0, aU, E, dx, g1, g2, g3, g4, g5, g6, g7, aV, g8, g9, bZ, s int32
	var ha, dy, b0, hb, dz, hc, hd, aW, he, hf, hg, aX, hh, hi, dA, hj int32
	var b1, hk, aY, b2, hl, hm, hn, dB, ho, b3, b4, b5, hp, hq, hr, hs int32
	var ht, hu, b6, hv, hw, hx, dC, hy, b7, hz, aZ, hA, dD, hB, hC, an int32
	var hD, dE, a0, hE, dF, hF, hG, ao, hH, dG, a1, hI, dH, hJ, hK, N int32
	var hL, dI, hM, dJ, dK, hN, hO, O, hP, dL, hQ, dM, dN, hR, hS, ap int32
	var hT, dO, a2, hU, dP, hV, hW, P, hX, dQ, dR, dS, dT, hY, hZ, a3 int32
	var h0, dU, h1, h2, Q, h3, dV, a4, h4, dW, h5, h6, F, h7, dX, dY int32
	var b8, h8, dZ, h9, ia, ib, ic, id, b9, ie, ig, ih, a5, G, d0, ii int32
	var ij, ik, il, im, in, io, a6, ip, iq, ca, t, ir, d1, cb, is, d2 int32
	var it, iu, a7, iv, iw, ix, a8, iy, iz, d3, iA, cc, iB, a9, cd, iC int32
	var iD, iE, d4, iF, ce, cf, cg, iG, iH, iI, iJ, iK, iL, ch, iM, iN int32
	var iO, d5, iP, ci, iQ, ba, iR, d6, iS, iT, R, iU, d7, bb, iV, d8 int32
	var iW, iX, S, iY, d9, bc, iZ, ea, i0, i1, T, i2, eb, ec, cj, i3 int32
	var ed, ee, i4, i5, U, i6, ef, bd, i7, eg, i8, i9, V, ja, eh, be int32
	var jb, ei, jc, jd, aq, je, ck, jf, w, ar, jg, ej, jh, ji, jj, cl int32
	var jk, bf, jl, jm, jn, W, jo, ek, el, cm, jp, em, en, jq, jr, H int32
	var js, eo, ep, eq, bg, jt, er, ju, jv, I, jw, cn, es, bh, bi, jx int32
	var et, jy, eu, jz, jA, X, jB, co, cp, bj, as, cq, jC, ev, jD, jE int32
	var Y, jF, cr, cs, jG, bk, ct, cu, jH, ew, jI, jJ, cv, jK, ex, cw int32
	var cx, cy, jL, bl, jM, ey, jN, jO, at, jP, cz, cA, cB, jQ, ez, cC int32
	var Z, cD, cE, jR, eA, jS, jT, au, jU, cF, eB, jV, eC, jW, jX, eD int32
	var bm, jY, eE, eF, g, h, i, j, k, l, jZ, j0, j1, j2, j3, j4 int32
	var v, j5, j6, j7 int32
	var eG, eH, eI, eJ int64
	_ = fe
	B = 0
	eK = m.G1
	if eK == 2 {
		goto l
	}
	n = l0
	y = l1
	aa = l2
	J = l3
	K = l4
	bn = l5
	cG = B
	cH = B
	cI = B
	cJ = B
	cK = B
	cL = B
m:
	e1 = m.G1
	if e1 == 2 {
		goto n
	}
	f = B
o:
	e8 = m.G1
	if e8 == 0 {
		goto p
	}
	aG = y
	aH = cG
	by = cH
	p = cI
	d = cJ
	q = cK
	bz = cL
q:
	fj = m.G1
	cX = 0
	if base.B2i32(fj == cX)|base.B2i32(f == cX) != 0 {
		goto r
	}
	r = by
s:
	fm = m.G1
	if fm == 0 {
		goto t
	}
	aI = aG
	aJ = aa
	bD = aH
	bE = bz
u:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	e = bE
w:
	fv = m.G1
	if fv == 0 {
		goto x
	}
	bG = aI
	aK = aJ
	bH = bD
y:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	o = bG
A:
	ge = m.G1
	if ge == 0 {
		goto B
	}
	af = bH
C:
	gg = m.G1
	if af != 0 {
		goto D
	}
	dh = 1
E:
	if dh != 0 {
		goto F
	}
	ag = af
G:
	gl = m.G1
	if gl == 0 {
		goto H
	}
	bT = aK
	ah = ag
I:
	gp = m.G1
	if ah != 0 {
		goto J
	}
	dk = 1
K:
	if dk != 0 {
		goto L
	}
	ai = ah
M:
	gu = m.G1
	if gu == 0 {
		goto N
	}
	aP = bT
	bW = ai
O:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = aP
Q:
	gz = m.G1
	if gz == 0 {
		goto R
	}
	aQ = aj
	c = bW
S:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	ak = aQ
U:
	gD = m.G1
	if gD == 0 {
		goto V
	}
	aR = ak
W:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = aR
Y:
	gH = m.G1
	if gH == 0 {
		goto Z
	}
	aS = al
aa:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	am = aS
ac:
	gN = m.G1
	if gN == 0 {
		goto ad
	}
	aT = am
ae:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	L = aT
ag:
	gR = m.G1
	if gR == 0 {
		goto ah
	}
ai:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
	b7 = L
ak:
	hz = m.G1
	if hz == 0 {
		goto al
	}
	aZ = b7
am:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
	an = aZ
ao:
	hD = m.G1
	if hD == 0 {
		goto ap
	}
	a0 = an
aq:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	ao = a0
as:
	hH = m.G1
	if hH == 0 {
		goto at
	}
	a1 = ao
au:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 13) != 0 {
		goto av
	}
	N = a1
aw:
	hL = m.G1
	if hL == 0 {
		goto ax
	}
ay:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 14) != 0 {
		goto az
	}
	O = N
aA:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
aC:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 15) != 0 {
		goto aD
	}
	ap = O
aE:
	hT = m.G1
	if hT == 0 {
		goto aF
	}
	a2 = ap
aG:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(f == 16) != 0 {
		goto aH
	}
	P = a2
aI:
	hX = m.G1
	if hX == 0 {
		goto aJ
	}
	a3 = P
aK:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 17) != 0 {
		goto aL
	}
	Q = r
aM:
	h3 = m.G1
	if h3 == 0 {
		goto aN
	}
	a4 = a3
aO:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 18) != 0 {
		goto aP
	}
	F = Q
aQ:
	h7 = m.G1
	if h7 == 0 {
		goto aR
	}
	b8 = a4
aS:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 19) != 0 {
		goto aT
	}
	ci = b8
aU:
	iQ = m.G1
	if iQ == 0 {
		goto aV
	}
	ba = ci
aW:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 20) != 0 {
		goto aX
	}
	R = F
aY:
	iU = m.G1
	if iU == 0 {
		goto aZ
	}
	bb = ba
a0:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(f == 21) != 0 {
		goto a1
	}
	S = R
a2:
	iY = m.G1
	if iY == 0 {
		goto a3
	}
	bc = bb
a4:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 22) != 0 {
		goto a5
	}
	T = S
a6:
	i2 = m.G1
	if i2 == 0 {
		goto a7
	}
	cj = bc
a8:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 23) != 0 {
		goto a9
	}
	U = T
ba:
	i6 = m.G1
	if i6 == 0 {
		goto bb
	}
	bd = cj
bc:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 24) != 0 {
		goto bd
	}
	V = U
be:
	ja = m.G1
	if ja == 0 {
		goto bf
	}
	be = bd
bg:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(f == 25) != 0 {
		goto bh
	}
	aq = V
bi:
	je = m.G1
	if je == 0 {
		goto bj
	}
	w = be
	ar = aq
bk:
	jg = m.G1
	if ar != 0 {
		goto bl
	}
	ej = 1
bm:
	if ej != 0 {
		goto bn
	}
	bf = ar
bo:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(f == 27) != 0 {
		goto bp
	}
	W = bf
bq:
	jo = m.G1
	if jo == 0 {
		goto br
	}
	cm = o
bs:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 28) != 0 {
		goto bt
	}
	H = W
bu:
	js = m.G1
	if js == 0 {
		goto bv
	}
	bg = cm
bw:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 29) != 0 {
		goto bx
	}
	I = H
by:
	jw = m.G1
	if jw == 0 {
		goto bz
	}
	bh = bg
	bi = e
bA:
	jx = m.G1
	if bn != 0 {
		goto bB
	}
	et = 1
bC:
	if et != 0 {
		goto bD
	}
	ex = bh
	cw = c
	cx = I
	cy = bi
bE:
	jL = m.G1
	if jL == 0 {
		goto bF
	}
	bl = ex
bG:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(f == 33) != 0 {
		goto bH
	}
	at = cx
bI:
	jP = m.G1
	if jP == 0 {
		goto bJ
	}
	cC = bl
	Z = cw
	cD = at
	cE = cy
bK:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 34) != 0 {
		goto bL
	}
	au = cD
bM:
	jU = m.G1
	if jU == 0 {
		goto bN
	}
	eB = cE
bO:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 35) != 0 {
		goto bP
	}
	eD = Z
bQ:
	bm = eD
bR:
	jY = m.G1
	if jY == 0 {
		goto bS
	}
bT:
	m.StepsLeft = b
	return
l:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 48
	eO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(u)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(u)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(u)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = eP
	y = e0
	aa = eQ
	J = eR
	K = eS
	bn = eT
	cG = eU
	cH = eV
	cI = eW
	cJ = eX
	cK = eY
	cL = eZ
	goto m
a:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = l
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = k
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 48
	m.StepsLeft = b
	return
n:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	f = e7
	goto o
p:
	e9 = m.G0
	av = e9 - 336
	m.G0 = av
	C = *(*int32)(unsafe.Add(a, uint32(y - -64)))
	cM = 8
	x = *(*int32)(unsafe.Add(a, uint32(aa+cM)))
	aw = *(*int32)(unsafe.Add(a, uint32(y+60)))
	bo = *(*int32)(unsafe.Add(a, uint32(aw+cM)))
	z = *(*int32)(unsafe.Add(a, uint32(y+112)))
	cN = bo + z<<2
	fa = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(fa) <= uint32(x) {
		goto bU
	}
	cS = z - 8
	if uint32(z) < uint32(cS) {
		goto bV
	}
	aA = cS
bW:
	br = z
	bs = cN - 4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(br) <= uint32(aA) {
		bu = aA
		goto c
	}
	bt = br - 1
	fc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(x) < uint32(fc) {
		br = bt
		bs = bs - 4
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(y+112))) = bt
	ac = C + bt
	ad = aA
b:
	cW = 0
	fg = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if fh&16 != 0 {
		goto bY
	}
	bx = cW
bZ:
	aG = bx + 44
	aH = cW
	by = bx
	p = ac
	d = av
	q = fg
	bz = ad
	goto q
c:
	aB = av + 328
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	cT = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	aC = 0
	bv = fd - 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(uint32(bv-aC)>>1) + aC
	aE = *(*int32)(unsafe.Add(a, uint32(cT+aD<<2)))
	if x == aE {
		goto b1
	}
	fe = base.B2i32(uint32(aE) < uint32(x))
	if uint32(aE) < uint32(x) {
		goto b2
	}
	aF = aC
b3:
	if uint32(aE) < uint32(x) {
		goto b4
	}
	bw = aD - 1
b5:
	if uint32(aF) <= uint32(bw) {
		aC = aF
		bv = bw
		goto b0
	}
	cU = aF - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cU + C
	ff = *(*int32)(unsafe.Add(a, uint32(cT+cU<<2)))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = x - ff
b6:
	cV = *(*int32)(unsafe.Add(a, uint32(av)+328))
	*(*int32)(unsafe.Add(a, uint32(y+112))) = cV - C
	ac = cV
	ad = bu
	goto b
bU:
	bp = z + 1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(bp) < uint32(ax) {
		goto b7
	}
b8:
	ac = C + z
	ad = ax
	goto b
b9:
	cO = z + 9
	if uint32(cO) < uint32(ax) {
		goto ca
	}
	ay = ax
cb:
	if uint32(ay) <= uint32(bp) {
		bu = ay
		goto c
	}
	az = ay - 1
	ab = z
	bq = bo + z<<2 + 4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(x) < uint32(cP) {
		goto cd
	}
	if x == cP {
		goto ce
	}
	cR = ab + 1
	if az != cR {
		ab = cR
		bq = bq + 4
		goto cc
	}
	bu = az
	goto c
b7:
	fb = *(*int32)(unsafe.Add(a, uint32(bp<<2+bo)))
	if uint32(fb) <= uint32(x) {
		goto b9
	}
	goto b8
ca:
	ay = cO
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(y+112))) = ab
	ac = C + ab
	ad = az
	goto b
ce:
	cQ = ab + 1
	*(*int32)(unsafe.Add(a, uint32(y+112))) = cQ
	ac = C + cQ
	ad = az
	goto b
bV:
	aA = 0
	goto bW
b1:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = C + aD
	goto b6
b2:
	aF = aD + 1
	goto b3
b4:
	bw = bv
	goto b5
bY:
	fi = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bx = fi
	goto bZ
r:
	m.StepsLeft = b - 1
	fk = Fn5309(m, aG, 36)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = aG
		h = aa
		i = aH
		j = by
		k = bz
		l = 0
		goto a
	}
	r = fk
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1
	bA = n + 8
	fn = *(*int32)(unsafe.Add(a, uint32(bA)))
	cY = fn + 68
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ + 1
	eG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(r+24))) = eG
	c0 = 16
	*(*int64)(unsafe.Add(a, uint32(r+c0))) = eG
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cZ
	bB = r + 32
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	fp = fo & 192
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(fp)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if fq&c0 != 0 {
		goto cf
	}
	bC = aH
cg:
	aI = bA
	aJ = bC + 44
	bD = bC
	bE = bB
	goto u
cf:
	fr = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = fr
	goto cg
v:
	m.StepsLeft = b - 1
	ft = Fn5309(m, aJ, 36)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fu = m.G1
	if fu == c1 {
		g = aI
		h = aJ
		i = bD
		j = r
		k = bE
		l = c1
		goto a
	}
	e = ft
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	c2 = fw + 68
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4
	eH = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = eH
	*(*int64)(unsafe.Add(a, uint32(e+16))) = eH
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c3
	bF = e + 32
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	c5 = fx & 192
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(c5)
	bG = c5
	aK = c4
	bH = bF
	goto y
z:
	bI = 2
	c6 = 8
	ae = 0
	fz = m.G1
	if fz == bI {
		goto ch
	}
	D = 4
	c7 = ae
	c8 = ae
	bJ = ae
ci:
	fI = m.G1
	if fI == 2 {
		goto cj
	}
	aM = ae
ck:
	fP = m.G1
	if fP == 0 {
		goto cl
	}
	bK = c7
	A = c8
	da = ae
	eJ = 0
cm:
	fS = m.G1
	if fS == 0 {
		goto cn
	}
	bN = bJ
co:
	fU = m.G1
	dc = 0
	if base.B2i32(fU == dc)|base.B2i32(aM == dc) != 0 {
		goto cp
	}
cq:
	fW = m.G1
	if fW == 0 {
		goto cr
	}
	aN = bN
cs:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aM == 1) != 0 {
		goto ct
	}
	bO = D
cu:
	f0 = m.G1
	if f0 == 0 {
		goto cv
	}
	de = bO
	df = aN
cw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(aM == 2) != 0 {
		goto cx
	}
cy:
	f3 = m.G1
	if f3 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gd = m.G1
	if gd == 1 {
		g = bG
		h = aK
		i = bH
		j = r
		k = e
		l = 2
		goto a
	}
	o = dg
	goto A
ch:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aL)))
	fF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	D = fE
	c7 = fH
	c8 = fF
	bJ = fG
	goto ci
d:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bR
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bK
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	dg = 0
	goto g
cj:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aM = fO
	goto ck
cl:
	fQ = m.G0
	c9 = fQ - 16
	m.G0 = c9
	eI = base.I64_extend_i32_u(bI) * base.I64_extend_i32_u(D)
	fR = *(*int32)(unsafe.Add(a, _consts[30]))
	bK = fR
	A = c9
	da = base.I32_wrap_i64(int64(uint64(eI) >> 32))
	eJ = eI
	goto cm
cn:
	if da == 0 {
		goto cA
	}
	bM = bJ
cB:
	m.StepsLeft = b - 1
	fT = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		de = D
		df = bM
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	bN = bM
	goto co
cA:
	db = base.I32_wrap_i64(eJ)
	bL = db + c6
	if uint32(db) <= uint32(bL) {
		aN = bL
		goto cs
	}
	bM = bL
	goto cB
cp:
	m.StepsLeft = b - 1
	Fn4345(m, bK, 16784081, A)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bP = D
		bQ = bN
		bR = 0
		goto d
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	fY = Fn4485(m, aN)
	a = m.M
	b = m.StepsLeft
	dd = 1
	fZ = m.G1
	if fZ == dd {
		bP = D
		bQ = aN
		bR = dd
		goto d
	}
	bO = fY
	goto cu
cv:
	m.G0 = A + 16
	dg = bO
	goto g
cx:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		bP = de
		bQ = df
		bR = 2
		goto d
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	gf = *(*int32)(unsafe.Add(a, _consts[51]))
	af = gf
	goto C
D:
	dh = gg
	goto E
F:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(f == 3) != 0 {
		goto cC
	}
	bS = af
cD:
	gk = m.G1
	if gk == 0 {
		goto cE
	}
cF:
	ag = bS
	goto G
cC:
	m.StepsLeft = b - 1
	gi = Fn7829(m, 16883591, 7)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		g = o
		h = aK
		i = af
		j = r
		k = e
		l = 3
		goto a
	}
	bS = gi
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[51])) = bS
	goto cF
H:
	di = o + 8
	if ag&1 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	gm = Fn7835(m, ag)
	a = m.M
	b = m.StepsLeft
	dj = gm
cH:
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	gn = *(*int32)(unsafe.Add(a, _consts[52]))
	bT = di
	ah = gn
	goto I
cG:
	dj = ag<<8 | 14
	goto cH
J:
	dk = gp
	goto K
L:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 4) != 0 {
		goto cI
	}
	bU = ah
cJ:
	gt = m.G1
	if gt == 0 {
		goto cK
	}
cL:
	ai = bU
	goto M
cI:
	m.StepsLeft = b - 1
	gr = Fn7829(m, 16780594, 3)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		g = o
		h = bT
		i = ah
		j = r
		k = e
		l = 4
		goto a
	}
	bU = gr
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, _consts[52])) = bU
	goto cL
N:
	if ai&1 != 0 {
		goto cM
	}
	m.StepsLeft = b - 1
	gv = Fn7835(m, ai)
	a = m.M
	b = m.StepsLeft
	bV = gv
cN:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 3
	aP = d + 320
	bW = bV
	goto O
cM:
	bV = ai<<8 | 14
	goto cN
P:
	dl = 1
	m.StepsLeft = b - 1
	gx = Fn5308(m, n, p, q, 16, dl, aP)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == dl {
		g = o
		h = aP
		i = bW
		j = r
		k = e
		l = 5
		goto a
	}
	aj = gx
	goto Q
R:
	bX = J + 12
	dm = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = dm
	*(*int32)(unsafe.Add(a, uint32(bX))) = aj
	*(*int32)(unsafe.Add(a, uint32(dm+4))) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = 9
	aQ = d + 304
	c = bX
	goto S
T:
	dn = 1
	m.StepsLeft = b - 1
	gB = Fn5308(m, n, p, q, 59, dn, aQ)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == dn {
		g = o
		h = aQ
		i = c
		j = r
		k = e
		l = 6
		goto a
	}
	ak = gB
	goto U
V:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = do
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	*(*int32)(unsafe.Add(a, uint32(do+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = r
	aR = d + 288
	goto W
X:
	dp = 1
	m.StepsLeft = b - 1
	gF = Fn5308(m, n, p, q, 21, dp, aR)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == dp {
		g = o
		h = aR
		i = c
		j = r
		k = e
		l = 7
		goto a
	}
	al = gF
	goto Y
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = dq
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(dq+4))) = al
	dr = r + 28
	gI = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = gI + 1
	gJ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = gJ
	aS = d + 272
	goto aa
ab:
	ds = 1
	m.StepsLeft = b - 1
	gL = Fn5308(m, n, p, q, 7, ds, aS)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == ds {
		g = o
		h = aS
		i = c
		j = r
		k = e
		l = 8
		goto a
	}
	am = gL
	goto ac
ad:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = dt
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(dt+4))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 3
	aT = d + 256
	goto ae
af:
	du = 1
	m.StepsLeft = b - 1
	gP = Fn5308(m, n, p, q, 16, du, aT)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == du {
		g = o
		h = aT
		i = c
		j = r
		k = e
		l = 9
		goto a
	}
	L = gP
	goto ag
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dv
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(dv+4))) = L
	goto ai
aj:
	dw = 0
	gT = m.G1
	if gT == 2 {
		goto cO
	}
	aU = 16815730
	E = 6
	dx = dw
cP:
	g1 = m.G1
	if g1 == 2 {
		goto cQ
	}
	aV = dw
cR:
	g8 = m.G1
	if g8 == 0 {
		goto cS
	}
	s = dx
cT:
	ha = m.G1
	if ha == 0 {
		goto cU
	}
	b0 = aU
cV:
	hb = m.G1
	dz = 0
	if base.B2i32(hb == dz)|base.B2i32(aV == dz) != 0 {
		goto cW
	}
cX:
	hd = m.G1
	if hd == 0 {
		goto cY
	}
	aW = b0
h:
	he = m.G1
	if he == 0 {
		goto cZ
	}
	aX = aW
c0:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(aV == 1) != 0 {
		goto c1
	}
	b1 = aX
c2:
	hk = m.G1
	if hk == 0 {
		goto c3
	}
	aY = b1
	b2 = E
c4:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(aV == 2) != 0 {
		goto c5
	}
	dB = aY
c6:
	ho = m.G1
	if ho == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hy = m.G1
	if hy == 1 {
		g = o
		h = L
		i = c
		j = r
		k = e
		l = 10
		goto a
	}
	b7 = dC
	goto ak
cO:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(bY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aU = gY
	E = g0
	dx = gZ
	goto cP
e:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = b5
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = s
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 12
	dC = 0
	goto i
cQ:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	aV = g7
	goto cR
cS:
	g9 = m.G0
	bZ = g9 - 32
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 1610612736
	s = bZ
	goto cT
cU:
	if aU != 0 {
		aW = aU
		goto h
	}
	dy = 17010062
	if E == 0 {
		aW = dy
		goto h
	}
	b0 = dy
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		b3 = b0
		b4 = E
		b5 = 0
		goto e
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	hf = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hf
	hg = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+30)) = uint16(hg)
	aX = s + 4
	goto c0
c1:
	m.StepsLeft = b - 1
	hi = Fn7419(m, aX)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hj = m.G1
	if hj == dA {
		b3 = aX
		b4 = E
		b5 = dA
		goto e
	}
	b1 = hi
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = b1
	aY = s + 4
	b2 = s + 30
	goto c4
c5:
	m.StepsLeft = b - 1
	hm = Fn7403(m, 18730032, aY, b2)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		b3 = aY
		b4 = b2
		b5 = 2
		goto e
	}
	dB = hm
	goto c6
c7:
	m.G0 = s + 32
	dC = dB
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = b7
	aZ = d + 240
	goto am
an:
	dD = 1
	m.StepsLeft = b - 1
	hB = Fn5308(m, n, p, q, 7, dD, aZ)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == dD {
		g = o
		h = aZ
		i = c
		j = r
		k = e
		l = 11
		goto a
	}
	an = hB
	goto ao
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = dE
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	*(*int32)(unsafe.Add(a, uint32(dE+4))) = an
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 9
	a0 = d + 224
	goto aq
ar:
	dF = 1
	m.StepsLeft = b - 1
	hF = Fn5308(m, n, p, q, 59, dF, a0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == dF {
		g = o
		h = a0
		i = c
		j = r
		k = e
		l = 12
		goto a
	}
	ao = hF
	goto as
at:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 15
	a1 = d + 208
	goto au
av:
	dH = 1
	m.StepsLeft = b - 1
	hJ = Fn5308(m, n, p, q, 59, dH, a1)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dH {
		g = o
		h = a1
		i = c
		j = r
		k = e
		l = 13
		goto a
	}
	N = hJ
	goto aw
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = N
	goto ay
az:
	dJ = 0
	dK = 1
	m.StepsLeft = b - 1
	hN = Fn5346(m, n, p, q, 173, 7, dJ, dK, dJ)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == dK {
		g = o
		h = N
		i = c
		j = r
		k = e
		l = 14
		goto a
	}
	O = hN
	goto aA
aB:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = O
	goto aC
aD:
	dM = 0
	dN = 1
	m.StepsLeft = b - 1
	hR = Fn5346(m, n, p, q, 172, 5, dM, dN, dM)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == dN {
		g = o
		h = O
		i = c
		j = r
		k = e
		l = 15
		goto a
	}
	ap = hR
	goto aE
aF:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = dO
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	*(*int32)(unsafe.Add(a, uint32(dO+4))) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = e
	a2 = d + 192
	goto aG
aH:
	dP = 1
	m.StepsLeft = b - 1
	hV = Fn5308(m, n, p, q, 23, dP, a2)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == dP {
		g = o
		h = a2
		i = c
		j = r
		k = e
		l = 16
		goto a
	}
	P = hV
	goto aI
aJ:
	dQ = 8
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(P+dQ))) = dR
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(dR+dS))) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(r+dQ))) = P
	dT = e + 28
	hY = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = hY + 1
	*(*int32)(unsafe.Add(a, uint32(P+dS))) = r
	hZ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = hZ
	a3 = d + 176
	goto aK
aL:
	dU = 1
	m.StepsLeft = b - 1
	h1 = Fn5308(m, n, p, q, 7, dU, a3)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == dU {
		g = o
		h = a3
		i = c
		j = r
		k = e
		l = 17
		goto a
	}
	Q = h1
	goto aM
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = dV
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(dV+4))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 3
	a4 = d + 160
	goto aO
aP:
	dW = 1
	m.StepsLeft = b - 1
	h5 = Fn5308(m, n, p, q, 16, dW, a4)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == dW {
		g = o
		h = a4
		i = c
		j = Q
		k = e
		l = 18
		goto a
	}
	F = h5
	goto aQ
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = dX
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	dY = dX + 4
	*(*int32)(unsafe.Add(a, uint32(dY))) = F
	b8 = dY
	goto aS
aT:
	dZ = 0
	h9 = m.G1
	if h9 == 2 {
		goto c8
	}
	a5 = 16815730
	G = 6
	d0 = dZ
c9:
	ii = m.G1
	if ii == 2 {
		goto da
	}
	a6 = dZ
db:
	ip = m.G1
	if ip == 0 {
		goto dc
	}
	t = d0
dd:
	ir = m.G1
	if ir == 0 {
		goto de
	}
	cb = a5
df:
	is = m.G1
	d2 = 0
	if base.B2i32(is == d2)|base.B2i32(a6 == d2) != 0 {
		goto dg
	}
dh:
	iu = m.G1
	if iu == 0 {
		goto di
	}
	a7 = cb
j:
	iv = m.G1
	if iv == 0 {
		goto dj
	}
	a8 = a7
dk:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(a6 == 1) != 0 {
		goto dl
	}
	cc = a8
dm:
	iB = m.G1
	if iB == 0 {
		goto dn
	}
	a9 = cc
	cd = G
do:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(a6 == 2) != 0 {
		goto dp
	}
	d4 = a9
dq:
	iF = m.G1
	if iF == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iP = m.G1
	if iP == 1 {
		g = o
		h = b8
		i = c
		j = F
		k = e
		l = 19
		goto a
	}
	ci = d5
	goto aU
c8:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 12
	id = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(b9)))
	ig = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	a5 = ie
	G = ih
	d0 = ig
	goto c9
f:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cg
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ce
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = t
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	d5 = 0
	goto k
da:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	a6 = io
	goto db
dc:
	iq = m.G0
	ca = iq - 32
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = 1610612736
	t = ca
	goto dd
de:
	if a5 != 0 {
		a7 = a5
		goto j
	}
	d1 = 17010062
	if G == 0 {
		a7 = d1
		goto j
	}
	cb = d1
	goto df
dg:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ce = cb
		cf = G
		cg = 0
		goto f
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	iw = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = iw
	ix = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+30)) = uint16(ix)
	a8 = t + 4
	goto dk
dl:
	m.StepsLeft = b - 1
	iz = Fn7419(m, a8)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	iA = m.G1
	if iA == d3 {
		ce = a8
		cf = G
		cg = d3
		goto f
	}
	cc = iz
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cc
	a9 = t + 4
	cd = t + 30
	goto do
dp:
	m.StepsLeft = b - 1
	iD = Fn7403(m, 18730032, a9, cd)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		ce = a9
		cf = cd
		cg = 2
		goto f
	}
	d4 = iD
	goto dq
dr:
	m.G0 = t + 32
	d5 = d4
	goto k
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ci
	ba = d + 144
	goto aW
aX:
	d6 = 1
	m.StepsLeft = b - 1
	iS = Fn5308(m, n, p, q, 7, d6, ba)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == d6 {
		g = o
		h = ba
		i = c
		j = F
		k = e
		l = 20
		goto a
	}
	R = iS
	goto aY
aZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = d7
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(d7+4))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 9
	bb = d + 128
	goto a0
a1:
	d8 = 1
	m.StepsLeft = b - 1
	iW = Fn5308(m, n, p, q, 59, d8, bb)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == d8 {
		g = o
		h = bb
		i = c
		j = R
		k = e
		l = 21
		goto a
	}
	S = iW
	goto a2
a3:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = d9
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(d9+4))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 15
	bc = d + 112
	goto a4
a5:
	ea = 1
	m.StepsLeft = b - 1
	i0 = Fn5308(m, n, p, q, 59, ea, bc)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == ea {
		g = o
		h = bc
		i = c
		j = S
		k = e
		l = 22
		goto a
	}
	T = i0
	goto a6
a7:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = eb
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	ec = eb + 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = T
	cj = ec
	goto a8
a9:
	ed = 0
	ee = 1
	m.StepsLeft = b - 1
	i4 = Fn5346(m, n, p, q, 173, 7, ed, ee, ed)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == ee {
		g = o
		h = cj
		i = c
		j = T
		k = e
		l = 23
		goto a
	}
	U = i4
	goto ba
bb:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = ef
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int32)(unsafe.Add(a, uint32(ef+4))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 15
	bd = d + 96
	goto bc
bd:
	eg = 1
	m.StepsLeft = b - 1
	i8 = Fn5308(m, n, p, q, 59, eg, bd)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == eg {
		g = o
		h = bd
		i = c
		j = U
		k = e
		l = 24
		goto a
	}
	V = i8
	goto be
bf:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = eh
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(eh+4))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19
	be = d + 80
	goto bg
bh:
	ei = 1
	m.StepsLeft = b - 1
	jc = Fn5308(m, n, p, q, 59, ei, be)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == ei {
		g = o
		h = be
		i = c
		j = V
		k = e
		l = 25
		goto a
	}
	aq = jc
	goto bi
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = ck
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = aq
	jf = *(*int32)(unsafe.Add(a, _consts[56]))
	w = ck
	ar = jf
	goto bk
bl:
	ej = jg
	goto bm
bn:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(f == 26) != 0 {
		goto ds
	}
	cl = ar
dt:
	jk = m.G1
	if jk == 0 {
		goto du
	}
dv:
	bf = cl
	goto bo
ds:
	m.StepsLeft = b - 1
	ji = Fn7829(m, 16783725, 3)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		g = o
		h = w
		i = c
		j = ar
		k = e
		l = 26
		goto a
	}
	cl = ji
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[56])) = cl
	goto dv
bp:
	m.StepsLeft = b - 1
	jm = Fn5346(m, n, p, q, bf, 3, 0, 65, o)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		g = o
		h = w
		i = c
		j = bf
		k = e
		l = 27
		goto a
	}
	W = jm
	goto bq
br:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = ek
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	el = ek + 4
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	cm = el
	goto bs
bt:
	em = 0
	en = 1
	m.StepsLeft = b - 1
	jq = Fn5346(m, n, p, q, 172, 3, em, en, em)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == en {
		g = cm
		h = w
		i = c
		j = W
		k = e
		l = 28
		goto a
	}
	H = jq
	goto bu
bv:
	eo = 8
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(H+eo))) = ep
	eq = 4
	*(*int32)(unsafe.Add(a, uint32(ep+eq))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e+eo))) = H
	*(*int32)(unsafe.Add(a, uint32(H+eq))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 15
	bg = d - -64
	goto bw
bx:
	er = 1
	m.StepsLeft = b - 1
	ju = Fn5308(m, n, p, q, 61, er, bg)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == er {
		g = bg
		h = w
		i = c
		j = H
		k = e
		l = 29
		goto a
	}
	I = ju
	goto by
bz:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = cn
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	es = cn + 4
	*(*int32)(unsafe.Add(a, uint32(es))) = I
	bh = es
	bi = cn
	goto bA
bB:
	et = jx
	goto bC
bD:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 30) != 0 {
		goto dw
	}
	X = I
dx:
	jB = m.G1
	if jB == 0 {
		goto dy
	}
	bj = bh
	as = c
	cq = bi
dz:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(f == 31) != 0 {
		goto dA
	}
	Y = X
dB:
	jF = m.G1
	if jF == 0 {
		goto dC
	}
	bk = bj
	ct = as
	cu = cq
dD:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 32) != 0 {
		goto dE
	}
	cv = ct
dF:
	jK = m.G1
	if jK == 0 {
		bm = cv
		goto bR
	}
	ex = bk
	cw = cv
	cx = Y
	cy = cu
	goto bE
dw:
	eu = 0
	m.StepsLeft = b - 1
	jz = Fn5305(m, n, p, q, 14, eu, eu)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		g = bh
		h = w
		i = c
		j = I
		k = bi
		l = 30
		goto a
	}
	X = jz
	goto dx
dy:
	co = J + 12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = cp
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	*(*int32)(unsafe.Add(a, uint32(cp+4))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = K
	bj = d + 48
	as = co
	cq = cp
	goto dz
dA:
	ev = 1
	m.StepsLeft = b - 1
	jD = Fn5308(m, n, p, q, 23, ev, bj)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == ev {
		g = bj
		h = w
		i = as
		j = X
		k = cq
		l = 31
		goto a
	}
	Y = jD
	goto dB
dC:
	cr = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = cr
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = Y
	cs = K + 28
	jG = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = jG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 11
	bk = d + 32
	ct = cs
	cu = cr
	goto dD
dE:
	ew = 1
	m.StepsLeft = b - 1
	jI = Fn5308(m, n, p, q, 56, ew, bk)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == ew {
		g = bk
		h = w
		i = ct
		j = Y
		k = cu
		l = 32
		goto a
	}
	cv = jI
	goto dF
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	bl = d + 16
	goto bG
bH:
	ey = 1
	m.StepsLeft = b - 1
	jN = Fn5308(m, n, p, q, 23, ey, bl)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == ey {
		g = bl
		h = w
		i = cw
		j = cx
		k = cy
		l = 33
		goto a
	}
	at = jN
	goto bI
bJ:
	cz = J + 12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = cA
	*(*int32)(unsafe.Add(a, uint32(cz))) = at
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = at
	cB = K + 28
	jQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	ez = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ez
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	cC = ez
	Z = cz
	cD = cB
	cE = cA
	goto bK
bL:
	eA = 1
	m.StepsLeft = b - 1
	jS = Fn5308(m, n, p, q, 56, eA, d)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == eA {
		g = cC
		h = w
		i = Z
		j = cD
		k = cE
		l = 34
		goto a
	}
	au = jS
	goto bM
bN:
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = cF
	*(*int32)(unsafe.Add(a, uint32(Z))) = au
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = au
	eB = cF
	goto bO
bP:
	eC = 0
	m.StepsLeft = b - 1
	jW = Fn5305(m, n, p, q, 14, eC, eC)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		g = cC
		h = w
		i = Z
		j = au
		k = eB
		l = 35
		goto a
	}
	eD = jW
	goto bQ
bS:
	eE = J + 12
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bm+8))) = eF
	*(*int32)(unsafe.Add(a, uint32(eE))) = bm
	*(*int32)(unsafe.Add(a, uint32(eF+4))) = bm
	m.G0 = d + 336
	goto bT
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, jR, jS, jT, jU, jV, S, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var i, aa, ak, J, cK, a2, e0, e1, cL, j5, j6, j7, j8, j9, ka, kb int32
	var j, kc, e2, e3, e, cM, kd, e4, cN, ke, kf, kg, kh, ki, cO, kj int32
	var kk, kl, al, cP, cQ, km, kn, ko, kp, kq, kr, ks, a3, kt, e5, ku int32
	var kv, aw, kw, kx, e6, ky, a4, kz, kA, e7, e8, kB, kC, kD, cR, cS int32
	var cT, kE, kF, kG, kH, kI, kJ, cU, kK, kL, kM, e9, kN, g, kO, kP int32
	var a5, am, kQ, kR, fa, kS, cV, kT, kU, ax, fb, kV, cW, kW, kX, kY int32
	var kZ, k0, ay, k1, k2, k3, k4, k5, cX, cY, a6, fc, fd, k6, k7, k8 int32
	var k9, la, lb, lc, fe, ld, le, cZ, ff, lf, lg, lh, c0, c1, li, fg int32
	var lj, lk, fh, ll, lm, ln, lo, lp, lq, lr, az, ls, lt, lu, fi, lv int32
	var W, lw, c2, lx, ly, fj, aA, a7, lz, lA, lB, ab, a8, a9, c3, c4 int32
	var c, u, lC, lD, lE, T, lF, lG, lH, c5, lI, lJ, lK, lL, lM, fk int32
	var lN, lO, c6, c7, lP, lQ, lR, lS, lT, lU, lV, c8, lW, fl, lX, lY int32
	var c9, lZ, l6, fm, l7, an, l8, fn, fo, l9, ma, mb, mc, md, me, fp int32
	var mf, mg, mh, fq, mi, da, mj, fr, ba, mk, fs, ml, mm, mn, mo, mp int32
	var ft, mq, mr, bb, db, ms, mt, mu, mv, mw, mx, my, mz, fu, mA, mB int32
	var fv, mC, mD, mE, mF, mG, mH, mI, fw, mJ, mK, mL, fx, mM, fy, mN int32
	var dc, dd, fz, de, ac, mO, bc, mP, bd, mQ, mR, mS, mT, mU, df, mV int32
	var mW, mX, aB, fA, fB, mY, mZ, m0, m1, m2, m3, m4, aC, m5, m6, fC int32
	var fD, ad, fE, aD, m7, m8, m9, fF, na, nb, dg, nc, be, nd, aE, ne int32
	var nf, fG, ng, bf, nh, fH, ni, bg, nj, nk, nl, dh, nm, di, nn, no int32
	var np, bh, bi, bj, nq, nr, ns, nt, nu, nv, dj, nw, nx, ny, fI, nz int32
	var fJ, nA, nB, bk, nC, fK, nD, nE, nF, nG, nH, fL, nI, nJ, bl, fM int32
	var nK, dk, nL, nM, nN, nO, nP, nQ, nR, nS, fN, nT, nU, dl, nV, fO int32
	var nW, nX, dm, nY, nZ, n0, n1, n2, n3, fP, n4, n5, n6, fQ, n7, ao int32
	var n8, n9, oa, dn, ob, bm, bn, oc, fR, od, oe, of, og, oh, fS, oi int32
	var oj, ae, fT, ok, ol, om, on, oo, op, oq, fU, or, os, do, ot, ou int32
	var dp, ov, fV, fW, ow, ox, fX, fY, oy, oz, oA, oB, oC, oD, oE, fZ int32
	var oF, oG, oH, f0, oI, aF, oJ, oK, oL, aG, f1, oM, af, oN, oO, oP int32
	var oQ, oR, f2, bo, oS, oT, dq, oU, oV, f3, bp, oW, aH, oX, oY, oZ int32
	var o0, o1, bq, o2, o3, o4, o5, br, f4, f5, f6, o6, o7, o8, o9, pa int32
	var pb, pc, f7, pd, pe, dr, f8, f9, ga, gb, gc, pf, bs, pg, gd, bt int32
	var ge, bu, ph, gf, pi, gg, gh, gi, gj, gk, pj, ds, dt, pk, gl, pl int32
	var pm, pn, po, pp, pq, pr, ps, bv, pt, pu, pv, pw, px, py, gm, gn int32
	var bw, pz, pA, du, pB, gp, pC, gq, dv, pD, gr, gs, pE, pF, aI, dw int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, gt, pO, pP, pQ, pR, pS, pT, pU int32
	var gu, pV, pW, pX, pY, gv, gw, bx, gx, X, pZ, gy, dx, by, p0, bz int32
	var p1, gz, p2, p3, p4, p5, p6, p7, p8, gA, p9, qa, qb, qc, qd, gB int32
	var qe, aJ, qf, qg, qh, qi, qj, qk, ql, K, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, dy, gC, gD, dz, gE, f, dA, dB, gF, gG int32
	var dC, dD, qy, qz, qA, qB, qC, qD, qE, v, qF, gH, Q, gI, gJ, gK int32
	var gL, qG, dE, gM, qH, qI, bA, d, dF, I, L, aK, P, qJ, bB, qK int32
	var gN, aL, qL, qM, qN, qO, qP, bC, qQ, qR, qS, qT, bD, gO, gP, gQ int32
	var qU, qV, qW, qX, qY, qZ, q0, gR, q1, q2, dG, gS, gT, gU, gV, gW int32
	var q3, bE, q4, gX, bF, gY, bG, q5, gZ, q6, g0, g1, g2, g3, g4, q7 int32
	var dH, dI, q8, g5, q9, ra, rb, rc, rd, re, rf, rg, bH, rh, ri, rj int32
	var rk, g6, rl, g7, g8, g9, rm, ha, dJ, hb, hc, hd, dK, rn, he, hf int32
	var ro, dL, dM, bI, ap, ag, bJ, w, rp, rq, hg, rr, Y, rs, rt, ru int32
	var rv, rw, rx, ry, hh, rz, rA, s, hi, rB, rC, dN, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, hj, rL, hk, rM, dO, rN, hl, rO, rP, rQ, rR, rS int32
	var rT, rU, hm, rV, rW, rX, hn, rY, x, rZ, bK, r0, r1, bL, r2, aM int32
	var r3, r4, r5, r6, r7, bM, r8, r9, sa, sb, bN, ho, hp, hq, sc, sd int32
	var se, sf, sg, sh, si, hr, sj, sk, hs, ht, hu, hv, sl, hw, hx, hy int32
	var sm, sn, so, dP, hz, dQ, dR, dS, hA, hB, dT, sp, hC, sq, sr, ss int32
	var st, su, sv, sw, sx, bO, sy, sz, sA, hD, sB, dU, sC, sD, hE, hF int32
	var sE, hG, sF, bP, dV, dW, sG, sH, sI, sJ, sK, sL, aN, sM, sN, sO int32
	var sP, sQ, aO, hH, dX, hI, bQ, sR, sS, sT, sU, sV, sW, sX, aP, sY int32
	var hJ, hK, bR, bS, sZ, hL, s0, s1, s2, s3, s4, bT, s5, s6, s7, s8 int32
	var bU, dY, dZ, d0, s9, ta, tb, tc, td, te, tf, tg, hM, th, ti, hN int32
	var tj, tk, tl, tm, tn, to, tp, bV, tq, tr, ts, hO, tt, ah, tu, bW int32
	var tv, tw, tx, ty, tz, bX, tA, tB, tC, tD, Z, aq, aQ, hP, tE, tF int32
	var tG, tH, tI, tJ, tK, d1, tL, ar, tM, tN, hQ, hR, hS, bY, bZ, tO int32
	var d2, hT, tP, hU, tQ, tR, tS, hV, tT, hW, b0, b1, tU, tV, d3, tW int32
	var hX, tX, tY, hY, hZ, h0, h1, tZ, t0, t1, t2, t3, t4, b2, t5, t6 int32
	var t7, h2, h3, t8, ai, t9, h4, h5, h6, h7, ua, d4, h8, b3, ub, uc int32
	var ud, h9, ue, uf, ug, uh, ui, d5, uj, uk, ul, d6, b4, ia, um, un int32
	var uo, up, uq, ur, us, d7, ut, uu, ib, uv, uw, b5, d8, ux, ic, uy int32
	var uz, aR, uA, id, uB, uC, ie, ig, uD, uE, uF, uG, uH, uI, d9, uJ int32
	var uK, uL, uM, uN, b6, b7, b8, b9, uO, uP, uQ, uR, uS, uT, aS, uU int32
	var uV, uW, ih, uX, ea, uY, uZ, u0, ii, ij, ik, as, eb, aT, aU, u1 int32
	var il, u2, ec, u3, im, ed, ee, in, u4, aV, u5, u6, ca, u7, io, u8 int32
	var u9, cb, ef, va, eg, cc, ip, cd, eh, ce, vb, vc, vd, ei, cf, cg int32
	var ve, iq, ir, ch, vf, vg, ej, vh, is, vi, it, ek, vj, vk, el, iu int32
	var iv, iw, em, vl, ix, iy, vm, en, eo, ci, at, R, aj, U, vn, vo int32
	var vp, N, vq, vr, vs, vt, vu, vv, vw, iz, vx, vy, t, iA, vz, vA int32
	var ep, vB, vC, vD, vE, vF, vG, vH, vI, iB, vJ, iC, vK, eq, vL, iD int32
	var vM, vN, vO, vP, vQ, vR, vS, iE, vT, vU, vV, iF, vW, cj, vX, vY int32
	var ck, vZ, aW, v0, v1, v2, v3, v4, cl, v5, v6, v7, v8, cm, iG, iH int32
	var iI, v9, wa, wb, wc, wd, we, wf, iJ, wg, wh, iK, iL, iM, iN, wi int32
	var iO, iP, iQ, wj, wk, wl, er, iR, es, et, eu, iS, iT, ev, wm, iU int32
	var wn, wo, wp, wq, wr, ws, wt, wu, cn, wv, ww, wx, iV, wy, au, wz int32
	var wA, iW, wB, ew, wC, iX, ex, ey, iY, wD, aX, wE, wF, co, wG, wH int32
	var cp, av, wI, cq, wJ, aY, wK, wL, wM, wN, wO, cr, wP, wQ, wR, wS int32
	var cs, iZ, i0, i1, wT, wU, wV, wW, wX, wY, wZ, i2, w0, w1, ez, i3 int32
	var i4, i5, i6, i7, w2, ct, w3, i8, cu, i9, cv, w4, ja, w5, jb, jc int32
	var jd, je, jf, w6, eA, eB, w7, jg, w8, w9, xa, xb, xc, xd, xe, xf int32
	var cw, xg, xh, xi, xj, jh, xk, xl, eC, eD, xm, aZ, cx, ji, jj, xn int32
	var xo, xp, jk, jl, jm, xq, jn, jo, cy, xr, xs, eE, xt, jp, xu, jq int32
	var eF, xv, xw, xx, xy, xz, xA, xB, xC, eG, xD, xE, xF, xG, xH, xI int32
	var xJ, jr, xK, js, xL, eH, xM, jt, xN, xO, xP, xQ, xR, xS, xT, ju int32
	var xU, xV, xW, xX, xY, xZ, x0, eI, eJ, eK, eL, cz, eM, eN, x1, x2 int32
	var x3, x4, x5, x6, x7, x8, eO, x9, ya, yb, yc, yd, ye, yf, jv, yg int32
	var jw, yh, eP, yi, jx, yj, yk, yl, ym, yn, yo, yp, jy, yq, yr, ys int32
	var yt, yu, yv, yw, jz, jA, jB, jC, jD, eQ, jE, yx, eR, yy, yz, yA int32
	var y, z, A, B, C, D, E, F, G, H, yB, yC, yD, yE, yF, yG int32
	var O, yH, yI, yJ, yK, jF, yL, yM, jG, jH, cA, cB, cC, yN, yO, a0 int32
	var cD, yP, yQ, yR, cE, yS, jI, yT, yU, yV, yW, yX, eS, yY, yZ, y0 int32
	var cF, cG, jJ, y1, y2, y3, y4, y5, y6, y7, eT, y8, cH, y9, za, cI int32
	var zb, jK, zc, zd, jL, ze, jM, zf, zg, jN, jO, zh, zi, zj, zk, zl int32
	var zm, eU, zn, zo, zp, zq, zr, eV, cJ, eW, eX, eY, zs, zt, zu, eZ int32
	var zv, zw, zx, k, l, n, o, p, q, r, zy, zz, zA, zB, zC, zD int32
	var V, zE, zF, zG int32
	var zH, zI, zJ, jP, zK, jQ, zL, a1 int64
	_, _, _ = oV, py, zc
	h = 0
	jR = m.G1
	if jR == 2 {
		goto ac
	}
	i = l0
	aa = l1
	ak = l2
	J = l3
	cK = l4
	a2 = l5
	e0 = h
	e1 = h
	cL = h
ad:
	j5 = m.G1
	if j5 == 2 {
		goto ae
	}
	j = h
af:
	kc = m.G1
	if kc == 0 {
		goto ag
	}
	e = e0
	cM = e1
ah:
	kd = m.G1
	e4 = 0
	if base.B2i32(kd == e4)|base.B2i32(j == e4) != 0 {
		goto ai
	}
	g = cL
aj:
	kO = m.G1
	if kO == 0 {
		goto ak
	}
	a5 = a2
	am = cM
al:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(j == 1) != 0 {
		goto am
	}
	cV = a5
an:
	kT = m.G1
	kU = m.G1
	if kU != 0 {
		goto ao
	}
	ax = base.B2i32(cV == 0)
ap:
	if ax != 0 {
		goto aq
	}
	fb = 1
ar:
	if fb != 0 {
		goto as
	}
	jG = i
	jH = aa
	cA = J
	cB = ax
	cC = am
at:
	yN = m.G1
	if yN == 0 {
		goto au
	}
	a0 = jG
	cD = jH
av:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(j == 15) != 0 {
		goto aw
	}
	cE = cD
ax:
	yS = m.G1
	if base.B2i32(yS == 0)|base.B2i32(j == 16) != 0 {
		goto ay
	}
az:
	zr = m.G1
	if zr == 0 {
		goto aA
	}
	eV = a0
	cJ = cE
	eW = cA
	eX = cB
	eY = cC
o:
	zs = m.G1
	if zs == 0 {
		goto aB
	}
	eZ = eV
aC:
	zv = m.G1
	if base.B2i32(zv == 0)|base.B2i32(j == 17) != 0 {
		goto aD
	}
aE:
	zx = m.G1
	if zx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 36
	jV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(S)))
	jX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	j2 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(S)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = jW
	aa = j4
	ak = jX
	J = jY
	cK = jZ
	a2 = j0
	e0 = j1
	e1 = j2
	cL = j3
	goto ad
a:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = r
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = q
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 36
	m.StepsLeft = b
	return 0
ae:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	j = kb
	goto af
ag:
	e2 = m.G0
	e3 = e2 - 32
	m.G0 = e3
	e = e3
	cM = e2
	goto ah
ai:
	cN = 0
	ke = m.G1
	if ke == 2 {
		goto aG
	}
	al = a2
	cP = cN
	cQ = cN
aH:
	km = m.G1
	if km == 2 {
		goto aI
	}
	a3 = cN
aJ:
	kt = m.G1
	e5 = 0
	if base.B2i32(kt == e5)|base.B2i32(a3 == e5) != 0 {
		goto aK
	}
	aw = cP
aL:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(a3 == 1) != 0 {
		goto aM
	}
	a4 = al
aN:
	kz = m.G1
	kA = m.G1
	if kA != 0 {
		goto aO
	}
	e7 = base.B2i32(a4 == 2)
aP:
	if e7 != 0 {
		goto aQ
	}
	e8 = 1
aR:
	if e8 != 0 {
		goto aS
	}
aT:
	kD = m.G1
	if kD == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kN = m.G1
	if kN == 1 {
		k = i
		l = aa
		n = J
		o = a2
		p = cM
		q = cL
		r = 0
		goto a
	}
	g = e9
	goto aj
aG:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(cO)))
	kk = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	al = kj
	cP = kl
	cQ = kk
	goto aH
h:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = cT
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cQ
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 12
	e9 = 0
	goto p
aI:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	a3 = ks
	goto aJ
aK:
	m.StepsLeft = b - 1
	ku = Fn8724(m, al)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		cR = al
		cS = cP
		cT = 0
		goto h
	}
	aw = ku
	goto aL
aM:
	m.StepsLeft = b - 1
	kx = Fn6291(m, al)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	ky = m.G1
	if ky == e6 {
		cR = al
		cS = aw
		cT = e6
		goto h
	}
	a4 = kx
	goto aN
aO:
	e7 = cQ
	goto aP
aQ:
	e8 = kz
	goto aR
aS:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(a3 == 2) != 0 {
		goto aV
	}
aW:
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn6292(m, aw, a4)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		cR = a4
		cS = aw
		cT = 2
		goto h
	}
	goto aW
aU:
	e9 = aw
	goto p
ak:
	kP = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kP
	zH = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = zH
	zI = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = zI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	a5 = e + 8
	am = e + 4
	goto al
am:
	m.StepsLeft = b - 1
	kR = Fn8726(m, g, 2, a5, am)
	a = m.M
	b = m.StepsLeft
	fa = 1
	kS = m.G1
	if kS == fa {
		k = i
		l = aa
		n = J
		o = a5
		p = am
		q = g
		r = fa
		goto a
	}
	cV = kR
	goto an
ao:
	ax = cV
	goto ap
aq:
	fb = kT
	goto ar
as:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(j == 2) != 0 {
		goto aX
	}
	W = ax
aY:
	lw = m.G1
	if lw == 0 {
		goto aZ
	}
	aA = aa
	a7 = am
a0:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(j == 3) != 0 {
		goto a1
	}
a2:
	lB = m.G1
	if lB == 0 {
		goto a3
	}
	c4 = aA
	c = W
	u = a7
a4:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(j == 4) != 0 {
		goto a5
	}
	T = c4
a6:
	lF = m.G1
	if lF == 0 {
		goto a7
	}
a8:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(j == 5) != 0 {
		goto a9
	}
	da = T
ba:
	mj = m.G1
	if mj == 0 {
		goto bb
	}
	ba = da
bc:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(j == 6) != 0 {
		goto bd
	}
	fy = ba
be:
	mN = m.G1
	if mN == 0 {
		goto bf
	}
	de = fy
	ac = J
bg:
	mO = m.G1
	if mO == 0 {
		goto bh
	}
	bc = de
bi:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(j == 7) != 0 {
		goto bj
	}
	fJ = bc
bk:
	nA = m.G1
	if nA == 0 {
		goto bl
	}
	bk = fJ
bm:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(j == 8) != 0 {
		goto bn
	}
	ao = bk
bo:
	n8 = m.G1
	if n8 == 0 {
		goto bp
	}
	bm = ao
	bn = ac
bq:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(j == 9) != 0 {
		goto br
	}
	aF = bm
bs:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(j == 10) != 0 {
		goto bt
	}
bu:
	oL = m.G1
	if oL == 0 {
		goto bv
	}
bw:
	aG = aF
	f1 = bn
bx:
	oM = m.G1
	if oM != 0 {
		goto by
	}
	af = base.B2i32(ak == 0)
bz:
	oN = m.G1
	if oN == 0 {
		goto bA
	}
bB:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(j == 11) != 0 {
		goto bC
	}
bD:
	oQ = m.G1
	if oQ == 0 {
		goto bE
	}
	f2 = aG
bF:
	bo = f2
q:
	oS = m.G1
	if oS == 0 {
		goto bG
	}
	dq = bo
bH:
	oU = m.G1
	if oU == 0 {
		goto bI
	}
	bp = dq
bJ:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(j == 12) != 0 {
		goto bK
	}
bL:
	px = m.G1
	if px == 0 {
		goto bM
	}
	gq = bp
bN:
	dv = gq
r:
	pD = m.G1
	if pD == 0 {
		goto bO
	}
	aI = i
	dw = dv
bP:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(j == 13) != 0 {
		goto bQ
	}
	aJ = dw
bR:
	qf = m.G1
	if qf == 0 {
		goto bS
	}
bT:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(j == 14) != 0 {
		goto bU
	}
	jF = aI
bV:
	yL = m.G1
	if yL == 0 {
		goto bW
	}
	jG = jF
	jH = aJ
	cA = af
	cB = c
	cC = u
	goto at
aX:
	cW = 0
	kW = m.G1
	if kW == 2 {
		goto bX
	}
	cX = aa
	cY = 336
	a6 = 18066440
	fc = cW
	fd = cW
bY:
	k6 = m.G1
	if k6 == 2 {
		goto bZ
	}
	fe = cW
b0:
	ld = m.G1
	if ld == 0 {
		goto b1
	}
	c0 = fc
	c1 = fd
b2:
	li = m.G1
	fg = 0
	if base.B2i32(li == fg)|base.B2i32(fe == fg) != 0 {
		goto b3
	}
	fh = a6
b4:
	ll = m.G1
	if ll == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lv = m.G1
	if lv == 1 {
		k = i
		l = aa
		n = J
		o = ax
		p = am
		q = g
		r = 2
		goto a
	}
	W = fi
	goto aY
bX:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 20
	k0 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	k2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	cX = k1
	cY = k2
	a6 = k3
	fc = k5
	fd = k4
	goto bY
b6:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cX
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = c0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 20
	fi = 0
	goto s
bZ:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	fe = lc
	goto b0
b1:
	le = m.G0
	cZ = le - 16
	m.G0 = cZ
	ff = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = ff
	lf = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf+12)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+328)))
	c0 = lh
	c1 = cZ
	goto b2
b3:
	m.StepsLeft = b - 1
	lj = Fn4368(m, c0, cX, cY, a6)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto b6
	}
	fh = lj
	goto b4
b5:
	m.G0 = c1 + 16
	fi = fh
	goto s
aZ:
	c2 = W + 20
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if lx&1 != 0 {
		goto b7
	}
	ly = *(*int32)(unsafe.Add(a, uint32(c2)))
	fj = ly
b8:
	aA = fj
	a7 = c2
	goto a0
b7:
	fj = c2
	goto b8
a1:
	m.StepsLeft = b - 1
	Fn6521(m, W)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		k = i
		l = aA
		n = J
		o = W
		p = a7
		q = g
		r = 3
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	*(*int64)(unsafe.Add(a, uint32(aA+280))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	a8 = ab + 108
	*(*int32)(unsafe.Add(a, uint32(ab+112))) = a8
	a9 = ab + 100
	*(*int32)(unsafe.Add(a, uint32(ab+104))) = a9
	c3 = ab + 72
	*(*int32)(unsafe.Add(a, uint32(ab+76))) = c3
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = a8
	*(*int32)(unsafe.Add(a, uint32(c3))) = c3
	c4 = a8
	c = ab
	u = a9
	goto a4
a5:
	m.StepsLeft = b - 1
	lD = Fn4485(m, 12)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		k = i
		l = c4
		n = J
		o = c
		p = u
		q = g
		r = 4
		goto a
	}
	T = lD
	goto a6
a7:
	lG = 256
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(lG)
	*(*int32)(unsafe.Add(a, uint32(c+68))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = T
	goto a8
a9:
	c5 = 0
	lI = m.G1
	if lI == 2 {
		goto b9
	}
	c6 = c5
	c7 = c5
ca:
	lP = m.G1
	if lP == 2 {
		goto cb
	}
	c8 = c5
cc:
	lW = m.G1
	fl = 0
	if base.B2i32(lW == fl)|base.B2i32(c8 == fl) != 0 {
		goto cd
	}
	c9 = c7
ce:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(c8 == 1) != 0 {
		goto cf
	}
	an = c6
cg:
	l8 = m.G1
	if l8 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mi = m.G1
	if mi == 1 {
		k = i
		l = T
		n = J
		o = c
		p = u
		q = g
		r = 5
		goto a
	}
	da = fq
	goto ba
b9:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 8
	lM = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(fk)))
	lO = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	c6 = lN
	c7 = lO
	goto ca
u:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = fo
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = c6
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	fq = 0
	goto t
cb:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	c8 = lV
	goto cc
cd:
	m.StepsLeft = b - 1
	lX = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		fn = c7
		fo = 0
		goto u
	}
	c9 = lX
	goto ce
cf:
	m.StepsLeft = b - 1
	l6 = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	fm = 1
	l7 = m.G1
	if l7 == fm {
		fn = c9
		fo = fm
		goto u
	}
	an = l6
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = c9
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(an))) = 770
	fq = an
	goto t
bb:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = 10
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c+92))) = fr
	*(*int32)(unsafe.Add(a, uint32(c+80))) = fr
	*(*int32)(unsafe.Add(a, uint32(c+84))) = da
	ba = c + 36
	goto bc
bd:
	fs = 0
	ml = m.G1
	if ml == 2 {
		goto ci
	}
	bb = ba
	db = fs
cj:
	ms = m.G1
	mt = m.G1
	if mt == 2 {
		goto ck
	}
	fu = fs
cl:
	if base.B2i32(ms == 0)|base.B2i32(fu == 0) != 0 {
		goto cm
	}
	fv = bb
cn:
	mC = m.G1
	if mC == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mM = m.G1
	if mM == 1 {
		k = i
		l = ba
		n = J
		o = c
		p = u
		q = g
		r = 6
		goto a
	}
	fy = fx
	goto be
ci:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 8
	mp = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(ft)))
	mr = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	bb = mq
	db = mr
	goto cj
cp:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bb
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = db
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	fx = 0
	goto v
ck:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fu = mz
	goto cl
cm:
	m.StepsLeft = b - 1
	mA = Fn7340(m, bb, 18073952, db)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		goto cp
	}
	fv = mA
	goto cn
co:
	fx = fv
	goto v
bf:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dc
	*(*uint8)(unsafe.Add(a, uint32(c+240))) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(c+168))) = 0
	dd = c + 160
	*(*int32)(unsafe.Add(a, uint32(c+164))) = dd
	*(*int32)(unsafe.Add(a, uint32(c+236))) = dc
	*(*int32)(unsafe.Add(a, uint32(dd))) = dd
	fz = 2
	de = fz
	ac = base.B2i32(J == fz)
	goto bg
bh:
	if ac != 0 {
		aG = de
		f1 = ac
		goto bx
	}
	bc = e + 8
	goto bi
bj:
	bd = 0
	mQ = m.G1
	if mQ == 2 {
		goto cq
	}
	aB = bc
	fA = bd
	fB = bd
cr:
	mY = m.G1
	if mY == 2 {
		goto cs
	}
	aC = bd
ct:
	m5 = m.G1
	if m5 == 0 {
		goto cu
	}
	ad = fA
	fE = bd
	aD = fB
cv:
	m7 = m.G1
	if m7 == 0 {
		goto cw
	}
cx:
	m9 = m.G1
	fF = 0
	if base.B2i32(m9 == fF)|base.B2i32(aC == fF) != 0 {
		goto cy
	}
	dg = ad
cz:
	nc = m.G1
	if nc == 0 {
		goto cA
	}
cB:
	be = dg
cC:
	nd = m.G1
	if nd != 0 {
		goto cD
	}
	aE = aD + 12
cE:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aC == 1) != 0 {
		goto cF
	}
	bf = be
cG:
	nh = m.G1
	if nh == 0 {
		goto cH
	}
	bg = bf
cI:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aC == 2) != 0 {
		goto cJ
	}
cK:
	nl = m.G1
	if nl == 0 {
		goto cL
	}
	dh = bg
cM:
	nm = m.G1
	if nm == 0 {
		goto cN
	}
	di = dh
cO:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(aC == 3) != 0 {
		goto cP
	}
cQ:
	np = m.G1
	if np == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nz = m.G1
	if nz == 1 {
		k = i
		l = bc
		n = ac
		o = c
		p = u
		q = g
		r = 7
		goto a
	}
	fJ = fI
	goto bk
cq:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 12
	mU = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(df)))
	mW = *(*int32)(unsafe.Add(a, uint32(df)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aB = mV
	fA = mW
	fB = mX
	goto cr
d:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = bj
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bh
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = aD
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 12
	fI = 0
	goto w
cs:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	aC = m4
	goto ct
cu:
	m6 = m.G0
	fC = m6 - 16
	m.G0 = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	ad = fD
	fE = base.B2i32(fD == 0)
	aD = fC
	goto cv
cw:
	if fE != 0 {
		goto x
	}
	if ad&3 != 0 {
		goto x
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if m8&31 == 5 {
		be = ad
		goto cC
	}
x:
	goto cx
cy:
	m.StepsLeft = b - 1
	na = Fn5985(m, ad, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		bh = aB
		bi = ad
		bj = 0
		goto d
	}
	dg = na
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg
	goto cB
cD:
	aE = aB
	goto cE
cF:
	m.StepsLeft = b - 1
	nf = Fn7504(m, be, aE)
	a = m.M
	b = m.StepsLeft
	fG = 1
	ng = m.G1
	if ng == fG {
		bh = aE
		bi = be
		bj = fG
		goto d
	}
	bf = nf
	goto cG
cH:
	if bf != 0 {
		dh = bf
		goto cM
	}
	fH = *(*int32)(unsafe.Add(a, _consts[30]))
	ni = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ni != 0 {
		di = fH
		goto cO
	}
	bg = fH
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3887(m, bg, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		bh = aE
		bi = bg
		bj = 2
		goto d
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = aD + 16
	fI = dh
	goto w
cP:
	m.StepsLeft = b - 1
	Fn3887(m, di, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		bh = aE
		bi = di
		bj = 3
		goto d
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	nB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = nB
	goto bm
bn:
	fK = 0
	nD = m.G1
	if nD == 2 {
		goto cS
	}
	bl = bk
	fM = fK
cT:
	nK = m.G1
	if nK != 0 {
		goto cU
	}
	dk = 0
cV:
	nL = m.G1
	nM = m.G1
	if nM == 2 {
		goto cW
	}
	fN = fK
cX:
	if base.B2i32(nL == 0)|base.B2i32(fN == 0) != 0 {
		goto cY
	}
	dl = bl
cZ:
	nV = m.G1
	if nV == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n7 = m.G1
	if n7 == 1 {
		k = i
		l = bk
		n = ac
		o = c
		p = u
		q = g
		r = 8
		goto a
	}
	ao = fQ
	goto bo
c1:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = 0
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bl
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = dk
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 8
	fQ = 0
	goto y
cS:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 8
	nH = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(fL)))
	nJ = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	bl = nI
	fM = nJ
	goto cT
cU:
	dk = fM
	goto cV
cW:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	fN = nS
	goto cX
cY:
	m.StepsLeft = b - 1
	nT = Fn3462(m, bl)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		goto c1
	}
	dl = nT
	goto cZ
c0:
	if dl < 0 {
		dm = dk
		goto z
	}
	fO = dl & 16777215
	nW = *(*int32)(unsafe.Add(a, _consts[61]))
	if nW <= fO {
		dm = 0
		goto z
	}
	nX = *(*int32)(unsafe.Add(a, uint32(fO<<4)+uint32(_consts[62])))
	dm = nX
z:
	fQ = dm
	goto y
bp:
	n9 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if n9 != 1 {
		eV = i
		cJ = ao
		eW = ac
		eX = c
		eY = u
		goto o
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	dn = oa & 1
	if dn != 0 {
		eV = i
		cJ = ao
		eW = dn
		eX = c
		eY = u
		goto o
	}
	ob = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = ob
	bn = dn
	goto bq
br:
	fR = 0
	od = m.G1
	if od == 2 {
		goto c2
	}
	ae = bm
	fT = fR
c3:
	ok = m.G1
	if ok == 2 {
		goto c4
	}
	fU = fR
c5:
	or = m.G1
	if or == 0 {
		goto c6
	}
	do = fT
c7:
	ot = m.G1
	if ot == 0 {
		goto c8
	}
	dp = do
c9:
	ov = m.G1
	fV = 0
	if base.B2i32(ov == fV)|base.B2i32(fU == fV) != 0 {
		goto da
	}
	fX = ae
db:
	fY = fX
dc:
	oy = m.G1
	if oy == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oI = m.G1
	if oI == 1 {
		k = i
		l = bm
		n = bn
		o = c
		p = u
		q = g
		r = 9
		goto a
	}
	aF = f0
	goto bs
c2:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 8
	oh = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(fS)))
	oj = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	ae = oi
	fT = oj
	goto c3
de:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ae
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = dp
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	f0 = 0
	goto A
c4:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	fU = oq
	goto c5
c6:
	os = *(*int32)(unsafe.Add(a, uint32(ae)))
	do = base.B2i32(os&18432 == 2048)
	goto c7
c8:
	if do != 0 {
		fY = ae
		goto dc
	}
	m.StepsLeft = b - 1
	ou = Fn5948(m, ae)
	a = m.M
	b = m.StepsLeft
	dp = ou
	goto c9
da:
	fW = 1
	m.StepsLeft = b - 1
	ow = Fn7422(m, dp, ae, fW)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == fW {
		goto de
	}
	fX = ow
	goto db
dd:
	f0 = fY
	goto A
bt:
	m.StepsLeft = b - 1
	Fn6521(m, aF)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		k = i
		l = aF
		n = bn
		o = c
		p = u
		q = g
		r = 10
		goto a
	}
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	goto bw
by:
	af = f1
	goto bz
bA:
	if af != 0 {
		bo = aG
		goto q
	}
	if ak&3 != 0 {
		bo = aG
		goto q
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn6521(m, ak)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		k = i
		l = aG
		n = af
		o = c
		p = u
		q = g
		r = 11
		goto a
	}
	goto bD
bE:
	oR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f2 = oR
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(c+256))) = bo
	*(*int32)(unsafe.Add(a, uint32(c+260))) = ak
	oT = *(*int32)(unsafe.Add(a, _consts[50]))
	dq = base.B2i32(oT == 0)
	goto bH
bI:
	if dq != 0 {
		bp = e + 8
		goto bJ
	}
	oV = 18695720
	zJ = *(*int64)(unsafe.Add(a, _consts[63]))
	jP = zJ + 1
	*(*int64)(unsafe.Add(a, _consts[63])) = jP
	f3 = c + 8
	*(*int64)(unsafe.Add(a, uint32(f3))) = jP
	dv = f3
	goto r
bK:
	aH = 0
	oX = m.G1
	if oX == 2 {
		goto df
	}
	br = bp
	f4 = aH
	f5 = aH
	f6 = aH
dg:
	o6 = m.G1
	if o6 == 2 {
		goto dh
	}
	f7 = aH
di:
	pd = m.G1
	if pd == 0 {
		goto dj
	}
	gd = aH
	bt = f4
	ge = f5
	bu = f6
dk:
	ph = m.G1
	if ph == 0 {
		goto dl
	}
	dt = ge
dm:
	pk = m.G1
	gl = 0
	if base.B2i32(pk == gl)|base.B2i32(f7 == gl) != 0 {
		goto dn
	}
B:
	pm = m.G1
	if pm == 0 {
		goto do
	}
C:
	pw = m.G1
	if pw == 1 {
		k = i
		l = bp
		n = af
		o = c
		p = u
		q = g
		r = 12
		goto a
	}
	goto bL
df:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 16
	o1 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = o2
	f4 = o5
	f5 = o3
	f6 = o4
	goto dg
dp:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bt
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	goto C
dh:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	f7 = pc
	goto di
dj:
	pe = m.G0
	dr = pe - 16
	m.G0 = dr
	f8 = *(*int32)(unsafe.Add(a, _consts[49]))
	f9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if f9 != 0 {
		bs = f9
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = ga
	gb = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ga+28)))
	if gc == gb {
		bs = gb
		goto D
	}
	pf = *(*int32)(unsafe.Add(a, uint32(gc+12)))
	bs = pf
D:
	pg = *(*int32)(unsafe.Add(a, uint32(f8+44)))
	gd = base.B2i32(bs != pg)
	bt = dr
	ge = bs
	bu = f8
	goto dk
dl:
	if gd == 0 {
		goto dq
	}
	gh = *(*int32)(unsafe.Add(a, _consts[50]))
	if gh != 0 {
		ds = gh
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = gi
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(gi+28)))
	if gk == gj {
		ds = gj
		goto E
	}
	pj = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	ds = pj
E:
	dt = ds
	goto dm
dq:
	gf = bu + 48
	pi = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = pi + 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	goto B
dn:
	m.StepsLeft = b - 1
	Fn8976(m, dt, bu, br)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto dp
	}
	goto B
do:
	m.G0 = bt + 16
	goto C
bM:
	py = 18695720
	zK = *(*int64)(unsafe.Add(a, _consts[63]))
	jQ = zK + 1
	*(*int64)(unsafe.Add(a, _consts[63])) = jQ
	*(*int64)(unsafe.Add(a, uint32(c+8))) = jQ
	gm = *(*int32)(unsafe.Add(a, _consts[50]))
	if gm != 0 {
		dv = gm
		goto r
	}
	gn = e + 8
	bw = *(*int32)(unsafe.Add(a, _consts[49]))
	pz = *(*int32)(unsafe.Add(a, uint32(bw+184)))
	pA = *(*int32)(unsafe.Add(a, uint32(bw+44)))
	if pz == pA {
	}
	du = bw + 48
	pB = *(*int32)(unsafe.Add(a, uint32(du)))
	gp = pB - 1
	*(*int32)(unsafe.Add(a, uint32(du))) = gp
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	pC = *(*int32)(unsafe.Add(a, uint32(du)))
	if pC == 0 {
		goto dr
	}
ds:
	gq = gn
	goto bN
dr:
	*(*int32)(unsafe.Add(a, uint32(bw+44))) = 0
	goto ds
bO:
	gr = 312
	gs = c + gr
	pE = *(*int32)(unsafe.Add(a, uint32(i+28)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE+12)))
	zL = *(*int64)(unsafe.Add(a, uint32(pF+gr)))
	*(*int64)(unsafe.Add(a, uint32(gs))) = zL
	aI = c + 328
	dw = gs
	goto bP
bQ:
	pH = m.G1
	if pH == 2 {
		goto dt
	}
	gt = 0
du:
	pO = m.G1
	if pO == 2 {
		goto dv
	}
	gu = h
dw:
	pV = m.G1
	if pV == 0 {
		goto dx
	}
	bz = gt
dy:
	p1 = m.G1
	gz = 0
	if base.B2i32(p1 == gz)|base.B2i32(gu == gz) != 0 {
		goto dz
	}
dA:
	p3 = m.G1
	if p3 == 0 {
		gB = bz
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qe = m.G1
	if qe == 1 {
		k = aI
		l = dw
		n = af
		o = c
		p = u
		q = g
		r = 13
		goto a
	}
	aJ = gB
	goto bR
dt:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	gt = pN
	goto du
dB:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	gA = 4
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + gA
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = bz
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + gA
	gB = 0
	goto F
dv:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	gu = pU
	goto dw
dx:
	pW = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if pW == 0 {
		goto dC
	}
dD:
	pY = *(*int32)(unsafe.Add(a, _consts[65]))
	if pY == 0 {
		goto dE
	}
dF:
	dx = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(1408)))
	m.StepsLeft = b - 1
	by = Fn9751(m, dx)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto i
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(by-4))))
	if p0&3 == 0 {
		goto i
	}
	if dx == 0 {
		goto i
	}
	base.MemoryFill(m, by, int32(0), dx)
i:
	bz = by
	goto dy
dC:
	pX = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(pX)
	goto dD
dE:
	a1 = 0
	*(*int64)(unsafe.Add(a, _consts[66])) = a1
	gv = 18724200
	*(*int32)(unsafe.Add(a, _consts[67])) = gv
	*(*int32)(unsafe.Add(a, _consts[68])) = gv
	*(*int64)(unsafe.Add(a, _consts[69])) = a1
	*(*int64)(unsafe.Add(a, _consts[70])) = a1
	*(*int64)(unsafe.Add(a, _consts[71])) = a1
	*(*int32)(unsafe.Add(a, _consts[72])) = -1
	*(*int64)(unsafe.Add(a, _consts[73])) = a1
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = gw
	bx = int32(*(*int16)(unsafe.Add(a, _consts[75])))
	if bx != 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 28
	X = -1
c:
	if 0 < X {
		goto dH
	}
	gy = gw
dI:
	*(*int32)(unsafe.Add(a, _consts[65])) = 18724192
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(gy)
	goto dF
dG:
	if -2 < bx {
		goto dJ
	}
	switch bx&255 - 1 {
	case 0:
		gx = 200809
		goto dK
	case 1:
		goto dL
	default:
	case 3:
		goto dM
	case 5, 6:
		goto dN
	case 9:
		goto dO
	case 10:
		goto dP
	}
dJ:
	gx = bx
dK:
	X = gx
	goto c
dO:
	X = 0
	goto c
dN:
	X = 1
	goto c
dP:
	X = 2147483647
	goto c
dM:
	X = 65536
	goto c
dL:
	X = 131072
	goto c
dH:
	pZ = base.I32_rem_u_s(int32(65536), X)
	gy = base.B2i32(pZ == 0)
	goto dI
dz:
	m.StepsLeft = b - 1
	Fn4348(m, bz)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		goto dB
	}
	goto dA
bS:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ+1404))) = c
	goto bT
bU:
	qh = m.G1
	if qh == 2 {
		goto dQ
	}
	dy = cK
	gC = h
	gD = h
	dz = g
	gE = h
	f = c
	dA = h
	dB = h
	gF = h
	gG = h
	dC = h
	dD = h
dR:
	qy = m.G1
	if qy == 2 {
		goto dS
	}
	v = h
dT:
	qF = m.G1
	if qF == 0 {
		goto dU
	}
	bA = dy
	d = gC
	dF = gD
	I = dz
	L = gE
	aK = gF
	P = gG
dV:
	qJ = m.G1
	if qJ == 0 {
		goto dW
	}
	bB = bA
dX:
	qK = m.G1
	gN = 0
	if base.B2i32(qK == gN)|base.B2i32(v == gN) != 0 {
		goto dY
	}
dZ:
	g6 = bB
d0:
	rl = m.G1
	if rl == 0 {
		goto d1
	}
	dM = g6
	bI = dF
	ap = dA
	ag = dB
	bJ = dC
	w = dD
d2:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(v == 1) != 0 {
		goto d3
	}
	Y = dM
d4:
	rs = m.G1
	if rs == 0 {
		goto d5
	}
d6:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(v == 2) != 0 {
		goto d7
	}
	x = bJ
d8:
	rZ = m.G1
	if rZ != 0 {
		goto d9
	}
	bK = base.B2i32(x == 0)
ea:
	r0 = m.G1
	if r0 == 0 {
		goto eb
	}
	bL = bK
ec:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(v == 3) != 0 {
		goto ed
	}
	dU = ap
ee:
	sC = m.G1
	if sC == 0 {
		goto ef
	}
	hE = bL
	hF = dU
eg:
	sE = m.G1
	if sE == 0 {
		goto eh
	}
	bP = Y
	dV = hE
	dW = hF
ei:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(v == 4) != 0 {
		goto ej
	}
	ea = bP
ek:
	uY = m.G1
	if uY == 0 {
		goto el
	}
	ii = ea
	ij = dV
	ik = ag
em:
	as = ii
	eb = ij
	aT = dW
	aU = ik
en:
	u1 = m.G1
	if u1 == 0 {
		goto eo
	}
	cb = as
	ef = eb
ep:
	va = m.G1
	if va == 0 {
		goto eq
	}
	cd = cb
	eh = ef
	ce = L
er:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(v == 5) != 0 {
		goto es
	}
et:
	vd = m.G1
	if vd == 0 {
		goto eu
	}
ev:
	ei = cd
	cf = eh
	cg = ce
G:
	ve = m.G1
	if ve == 0 {
		goto ew
	}
	ek = ei
ex:
	vj = m.G1
	if vj == 0 {
		goto ey
	}
	eo = ek
	ci = cf
	at = cg
	R = aT
	aj = aU
	U = P
ez:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(v == 6) != 0 {
		goto eA
	}
	N = eo
eB:
	vq = m.G1
	if vq == 0 {
		goto eC
	}
eD:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(v == 7) != 0 {
		goto eE
	}
	cj = ci
eF:
	vX = m.G1
	if vX == 0 {
		goto eG
	}
	ck = cj
eH:
	vZ = m.G1
	if base.B2i32(vZ == 0)|base.B2i32(v == 8) != 0 {
		goto eI
	}
	au = at
eJ:
	wz = m.G1
	if wz == 0 {
		goto eK
	}
	cp = N
	av = ck
eL:
	wI = m.G1
	if wI == 0 {
		goto eM
	}
	cq = cp
eN:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(v == 9) != 0 {
		goto eO
	}
eP:
	jh = cq
eQ:
	xk = m.G1
	xl = m.G1
	if xl != 0 {
		goto eR
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f+328)))
	eD = aK + 332
	xm = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eC == xm {
		goto eS
	}
eT:
	aZ = eC
	cx = eD
	ji = base.B2i32(eC == 0)
eU:
	if ji != 0 {
		goto eV
	}
	jj = 1
eW:
	if jj != 0 {
		goto eX
	}
	jm = f
eY:
	xq = m.G1
	if xq == 0 {
		goto eZ
	}
	eF = jm
e0:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(v == 11) != 0 {
		goto e1
	}
e2:
	x0 = m.G1
	if x0 == 0 {
		goto e3
	}
	eI = aZ
	eJ = av
	eK = au
	eL = eF
	cz = R
	eM = cx
	eN = U
e4:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(v == 12) != 0 {
		goto e5
	}
e6:
	yw = m.G1
	if yw == 0 {
		goto e7
	}
	jz = eI
	jA = eJ
	jB = eK
	jC = eL
	jD = cz
	eQ = eM
	jE = eN
e8:
	yx = m.G1
	if yx == 0 {
		goto e9
	}
	eR = jC
fa:
	yy = m.G1
	if base.B2i32(yy == 0)|base.B2i32(v == 13) != 0 {
		goto fb
	}
fc:
	yA = m.G1
	if yA == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 48
	ql = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(K)))
	qn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(K)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(K)+24))
	qs = *(*int32)(unsafe.Add(a, uint32(K)+28))
	qt = *(*int32)(unsafe.Add(a, uint32(K)+32))
	qu = *(*int32)(unsafe.Add(a, uint32(K)+36))
	qv = *(*int32)(unsafe.Add(a, uint32(K)+40))
	qw = *(*int32)(unsafe.Add(a, uint32(K)+44))
	qx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dy = qx
	gC = qo
	gD = qp
	dz = qn
	gE = qq
	f = qm
	dA = qr
	dB = qs
	gF = qt
	gG = qu
	dC = qv
	dD = qw
	goto dR
b:
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = H
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF + 4
	yG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = G
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 48
	yK = m.G1
	if yK == 1 {
		k = aI
		l = aJ
		n = af
		o = c
		p = u
		q = g
		r = 14
		goto a
	}
	jF = 0
	goto bV
dS:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	v = qE
	goto dT
dU:
	gH = m.G0
	Q = gH + -64
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dz
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 0
	gI = *(*int32)(unsafe.Add(a, _consts[50]))
	if gI != 0 {
		dE = gI
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = gJ
	gK = 0
	gL = *(*int32)(unsafe.Add(a, uint32(gJ+28)))
	if gL == gK {
		dE = gK
		goto H
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gL+12)))
	dE = qG
H:
	gM = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = gM
	qH = *(*int32)(unsafe.Add(a, uint32(f+328)))
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = 10
	qI = *(*int32)(unsafe.Add(a, _consts[50]))
	bA = qI
	d = Q
	dF = gH
	I = gM
	L = qH
	aK = dE
	P = 1
	goto dV
dW:
	if bA != 0 {
		g6 = bA
		goto d0
	}
	bB = d + 56
	goto dX
dY:
	aL = 0
	qL = m.G1
	if qL == 2 {
		goto fe
	}
	bD = bB
	gO = aL
	gP = aL
	gQ = aL
ff:
	qU = m.G1
	if qU == 2 {
		goto fg
	}
	gR = aL
fh:
	q1 = m.G1
	if q1 == 0 {
		goto fi
	}
	gX = aL
	bF = gO
	gY = gP
	bG = gQ
fj:
	q5 = m.G1
	if q5 == 0 {
		goto fk
	}
	dI = gY
fl:
	q8 = m.G1
	g5 = 0
	if base.B2i32(q8 == g5)|base.B2i32(gR == g5) != 0 {
		goto fm
	}
I:
	ra = m.G1
	if ra == 0 {
		goto fn
	}
J:
	rk = m.G1
	if rk == 1 {
		y = bB
		z = dF
		A = L
		B = f
		C = dA
		D = dB
		E = P
		F = dC
		G = dD
		H = 0
		goto b
	}
	goto dZ
fe:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 16
	qP = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	qR = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = qQ
	gO = qT
	gP = qR
	gQ = qS
	goto ff
fo:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bF
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 16
	goto J
fg:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	gR = q0
	goto fh
fi:
	q2 = m.G0
	dG = q2 - 16
	m.G0 = dG
	gS = *(*int32)(unsafe.Add(a, _consts[49]))
	gT = *(*int32)(unsafe.Add(a, _consts[50]))
	if gT != 0 {
		bE = gT
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = gU
	gV = 0
	gW = *(*int32)(unsafe.Add(a, uint32(gU+28)))
	if gW == gV {
		bE = gV
		goto K
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(gW+12)))
	bE = q3
K:
	q4 = *(*int32)(unsafe.Add(a, uint32(gS+44)))
	gX = base.B2i32(bE != q4)
	bF = dG
	gY = bE
	bG = gS
	goto fj
fk:
	if gX == 0 {
		goto fp
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[50]))
	if g1 != 0 {
		dH = g1
		goto L
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = g2
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(g2+28)))
	if g4 == g3 {
		dH = g3
		goto L
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	dH = q7
L:
	dI = dH
	goto fl
fp:
	gZ = bG + 48
	q6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = q6 + 1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	goto I
fm:
	m.StepsLeft = b - 1
	Fn8976(m, dI, bG, bD)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		goto fo
	}
	goto I
fn:
	m.G0 = bF + 16
	goto J
d1:
	if P != 0 {
		goto fq
	}
fr:
	g7 = 16
	g8 = L + g7
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	rm = g9 | 8
	*(*uint16)(unsafe.Add(a, uint32(g8))) = uint16(rm)
	ha = 28
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 10
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ
	hb = 12
	hc = *(*int32)(unsafe.Add(a, uint32(I+hb)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(I+ha)))
	dK = *(*int32)(unsafe.Add(a, uint32(hd+g7)))
	rn = *(*int32)(unsafe.Add(a, uint32(dK+44)))
	he = *(*int32)(unsafe.Add(a, uint32(hd+hb)))
	hf = base.B2i32(rn != he)
	if hf == dJ {
		goto fs
	}
	dL = dJ
ft:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dL
	dM = dL
	bI = hf
	ap = he
	ag = hc
	bJ = dK
	w = g9 << (uint(ha) % 32) >> 31 & 6
	goto d2
fq:
	*(*int32)(unsafe.Add(a, uint32(aK+332))) = L
	goto fr
fs:
	ro = *(*int32)(unsafe.Add(a, uint32(dK+48)))
	dL = ro
	goto ft
d3:
	m.StepsLeft = b - 1
	rq = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	hg = 1
	rr = m.G1
	if rr == hg {
		y = dM
		z = bI
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = bJ
		G = w
		H = hg
		goto b
	}
	Y = rq
	goto d4
d5:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	goto d6
d7:
	ru = m.G1
	if ru == 2 {
		goto fu
	}
	s = Y
	hi = 0
fv:
	rB = m.G0
	rC = m.G1
	if rC != 0 {
		goto fw
	}
	dN = rB
fx:
	rD = m.G1
	rE = m.G1
	if rE == 2 {
		goto fy
	}
	hj = 0
fz:
	if base.B2i32(rD == 0)|base.B2i32(hj == 0) != 0 {
		goto fA
	}
	hl = s
fB:
	rO = m.G1
	if rO == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rY = m.G1
	if rY == 1 {
		y = Y
		z = bI
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = bJ
		G = w
		H = 2
		goto b
	}
	x = hn
	goto d8
fD:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = 0
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = s
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = dN
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 8
	hn = 0
	goto M
fu:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 8
	ry = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(hh)))
	rA = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	s = rz
	hi = rA
	goto fv
fw:
	dN = hi
	goto fx
fy:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 4
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	hj = rK
	goto fz
fA:
	rL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	switch rL {
	case 0:
		goto fE
	case 1:
		goto fF
	default:
	case 3:
		goto fG
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	rN = m.G1
	if rN == 1 {
		goto fD
	}
	hl = dO
	goto fB
fE:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79]))) = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = s
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 24584
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 8
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[81]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[82])) = s
	m.StepsLeft = b - 1
	Fn9765(m, s)
	a = m.M
	b = m.StepsLeft
	dO = -1
	goto j
fG:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78]))) = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	dO = rM
	goto j
fF:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78]))) = 2
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = hk
	dO = hk
	goto j
fC:
	m.G0 = dN
	hn = hl
	goto M
d9:
	bK = bI
	goto ea
eb:
	if bK != 0 {
		hE = bK
		hF = ap
		goto eg
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bL = r1
	goto ec
ed:
	aM = 0
	r3 = m.G1
	if r3 == 2 {
		goto fH
	}
	bN = bL
	ho = aM
	hp = aM
	hq = aM
fI:
	sc = m.G1
	if sc == 2 {
		goto fJ
	}
	hr = aM
fK:
	sj = m.G1
	sk = m.G1
	if sk != 0 {
		goto fL
	}
	hs = 12
	ht = *(*int32)(unsafe.Add(a, uint32(bN+hs)))
	hu = 16
	hv = ht + hu
	sl = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+hu)))
	sm = *(*int32)(unsafe.Add(a, uint32(hy+44)))
	sn = *(*int32)(unsafe.Add(a, uint32(hx+hs)))
	if sm == sn {
		goto fM
	}
	dP = hw
fN:
	hz = *(*int32)(unsafe.Add(a, uint32(ht+20)))
	dQ = sl
	dR = hz
	dS = dP
	hA = base.B2i32(dP == hz)
fO:
	if hA != 0 {
		goto fP
	}
	hB = 1
fQ:
	dT = 0
	sp = m.G1
	if base.B2i32(sp == dT)|base.B2i32(hr == dT) != 0 {
		goto fR
	}
	hC = dT
fS:
	if hC != 0 {
		goto fT
	}
fU:
	sr = m.G1
	if sr == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sB = m.G1
	if sB == 1 {
		y = Y
		z = bL
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = x
		G = w
		H = 3
		goto b
	}
	dU = hD
	goto ee
fH:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 16
	r7 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(r7)))
	r8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = r8
	ho = sb
	hp = r9
	hq = sa
	goto fI
fW:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = 0
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 4
	sx = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dQ
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 16
	hD = 0
	goto N
fJ:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 4
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	hr = si
	goto fK
fL:
	dQ = ho
	dR = hp
	dS = hq
	hA = aM
	goto fO
fM:
	so = *(*int32)(unsafe.Add(a, uint32(hy+48)))
	dP = so
	goto fN
fP:
	hB = sj
	goto fQ
fR:
	hC = hB
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn8982(m, dR, dS)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto fW
	}
	goto fU
fV:
	hD = dQ
	goto N
ef:
	sD = *(*int32)(unsafe.Add(a, uint32(d)+52))
	as = Y
	eb = sD
	aT = dU
	aU = ag
	goto en
eh:
	hG = d + 28
	*(*int32)(unsafe.Add(a, uint32(I+12))) = hG
	sF = *(*int32)(unsafe.Add(a, _consts[83]))
	bP = sF
	dV = hG
	dW = 0
	goto ei
ej:
	sH = m.G1
	if sH == 2 {
		goto fX
	}
	aO = bP
	hH = h
	dX = h
	hI = h
	bQ = L
fY:
	sR = m.G1
	if sR == 2 {
		goto fZ
	}
	aP = h
f0:
	sY = m.G1
	if sY == 0 {
		goto f1
	}
	bR = hH
	bS = hI
f2:
	sZ = m.G1
	hL = 0
	if base.B2i32(sZ == hL)|base.B2i32(aP == hL) != 0 {
		goto f3
	}
	ah = dX
f4:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(aP == 1) != 0 {
		goto f5
	}
	ai = aO
f6:
	t9 = m.G1
	if t9 == 0 {
		goto f7
	}
	b3 = bR
f8:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(aP == 2) != 0 {
		goto f9
	}
ga:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(aP == 3) != 0 {
		goto gb
	}
gc:
	uN = m.G1
	if uN == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	uX = m.G1
	if uX == 1 {
		y = bP
		z = dV
		A = L
		B = f
		C = dW
		D = ag
		E = P
		F = x
		G = w
		H = 4
		goto b
	}
	ea = ih
	goto ek
fX:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 20
	sL = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = *(*int32)(unsafe.Add(a, uint32(aN)))
	sN = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	sP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aO = sM
	hH = sN
	dX = sQ
	hI = sO
	bQ = sP
	goto fY
e:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = b9
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = b8
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 20
	ih = 0
	goto O
fZ:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	aP = sX
	goto f0
f1:
	hJ = m.G0
	hK = hJ - 16
	m.G0 = hK
	bR = hJ
	bS = hK
	goto f2
f3:
	s0 = m.G1
	if s0 == 2 {
		goto ge
	}
	bU = bQ
	dY = aO
	dZ = 18080544
	d0 = 264
gf:
	s9 = m.G1
	ta = m.G1
	if ta == 2 {
		goto gg
	}
	hM = 0
gh:
	if base.B2i32(s9 == 0)|base.B2i32(hM == 0) != 0 {
		goto gi
	}
	hN = bU
gj:
	tj = m.G1
	if tj == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tt = m.G1
	if tt == 1 {
		b6 = aO
		b7 = bR
		b8 = dX
		b9 = 0
		goto e
	}
	ah = hO
	goto f4
ge:
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 - 16
	s4 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(s4)))
	s5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	s6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = s5
	dY = s6
	dZ = s8
	d0 = s7
	goto gf
gl:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = 0
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dZ
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 16
	hO = 0
	goto P
gg:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	hM = tg
	goto gh
gi:
	m.StepsLeft = b - 1
	th = Fn4368(m, bU, dY, d0, dZ)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		goto gl
	}
	hN = th
	goto gj
gk:
	hO = hN
	goto P
f5:
	bW = 0
	tv = m.G1
	if tv == 2 {
		goto gm
	}
	Z = ah
	aq = 18080544
	aQ = bW
	hP = bW
gn:
	tE = m.G1
	if tE == 2 {
		goto gp
	}
	d1 = bW
gq:
	tL = m.G1
	if tL != 0 {
		goto gr
	}
	ar = base.B2i32(Z == 0)
gs:
	tM = m.G1
	if tM == 0 {
		goto gt
	}
	hS = bW
	bY = aQ
	bZ = ar
gu:
	tO = m.G1
	if tO == 0 {
		goto gv
	}
gw:
	tP = m.G1
	hU = 0
	if base.B2i32(tP == hU)|base.B2i32(d1 == hU) != 0 {
		goto gx
	}
gy:
	tR = m.G1
	if tR == 0 {
		goto gz
	}
gA:
	tS = m.G1
	if tS == 0 {
		goto gB
	}
	b0 = bY
	b1 = bZ
k:
	tU = m.G1
	if tU == 0 {
		goto gC
	}
	d3 = aq
gD:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(d1 == 1) != 0 {
		goto gE
	}
gF:
	tY = m.G1
	if tY == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	h3 = 1
	t8 = m.G1
	if t8 == h3 {
		b6 = aO
		b7 = bR
		b8 = ah
		b9 = h3
		goto e
	}
	ai = h2
	goto f6
gm:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 16
	tz = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(bX)))
	tB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Z = tA
	aq = tB
	aQ = tD
	hP = tC
	goto gn
R:
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = h1
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 4
	t4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Z
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = hZ
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 16
	h2 = 0
	goto Q
gp:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	d1 = tK
	goto gq
gr:
	ar = hP
	goto gs
gt:
	if ar != 0 {
		b0 = aQ
		b1 = ar
		goto k
	}
	if Z&3 != 0 {
		b0 = aQ
		b1 = ar
		goto k
	}
	tN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if tN&31 != 12 {
		b0 = aQ
		b1 = ar
		goto k
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	hR = hQ & -2
	hS = hR
	bY = hQ
	bZ = hR
	goto gu
gv:
	d2 = hS
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == d2 {
		goto gA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d2+52)))
	if hT != 0 {
		d2 = hT
		goto gH
	}
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn3913(m, bZ, aq)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		hY = aq
		hZ = bY
		h0 = bZ
		h1 = 0
		goto R
	}
	goto gy
gz:
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	hV = Z + 20
	if bY&1 != 0 {
		goto gI
	}
	tT = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = tT
gJ:
	h2 = hW
	goto Q
gI:
	hW = hV
	goto gJ
gC:
	tV = *(*int32)(unsafe.Add(a, uint32(aq)))
	d3 = tV
	goto gD
gE:
	m.StepsLeft = b - 1
	Fn3914(m, Z, d3)
	a = m.M
	b = m.StepsLeft
	hX = 1
	tX = m.G1
	if tX == hX {
		hY = d3
		hZ = b0
		h0 = b1
		h1 = hX
		goto R
	}
	goto gF
gG:
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	h4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if h4 != 0 {
		d4 = h4
		goto S
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = h5
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+28)))
	if h7 == h6 {
		d4 = h6
		goto S
	}
	ua = *(*int32)(unsafe.Add(a, uint32(h7+12)))
	d4 = ua
S:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = d4
	h8 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ai+16))) = h8
	b3 = h8
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn8771(m, ai, ah, b3)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		b6 = ai
		b7 = b3
		b8 = ah
		b9 = 2
		goto e
	}
	goto ga
gb:
	h9 = 0
	ue = m.G1
	if ue == 2 {
		goto gK
	}
	d6 = ai
	b4 = bQ
	ia = h9
gL:
	um = m.G1
	if um == 2 {
		goto gM
	}
	d7 = h9
gN:
	ut = m.G1
	if ut == 0 {
		goto gO
	}
	b5 = d6
	d8 = ia
gP:
	ux = m.G1
	ic = 0
	if base.B2i32(ux == ic)|base.B2i32(d7 == ic) != 0 {
		goto gQ
	}
	aR = b4
gR:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(d7 == 1) != 0 {
		goto gS
	}
gT:
	uC = m.G1
	if uC == 0 {
		goto gU
	}
T:
	uM = m.G1
	if uM == 1 {
		b6 = ai
		b7 = b3
		b8 = ah
		b9 = 3
		goto e
	}
	goto gc
gK:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 12
	ui = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(ui)))
	uj = *(*int32)(unsafe.Add(a, uint32(d5)))
	uk = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = uj
	b4 = ul
	ia = uk
	goto gL
U:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = ig
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = b5
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = d8
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 12
	goto T
gM:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 4
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	d7 = us
	goto gN
gO:
	uu = *(*int32)(unsafe.Add(a, _consts[84]))
	ib = 24
	uv = *(*int32)(unsafe.Add(a, uint32(d6+ib)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+ib)))
	b5 = uw
	d8 = uu
	goto gP
gQ:
	m.StepsLeft = b - 1
	uy = Fn4366(m, b4, d8)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		ie = b4
		ig = 0
		goto U
	}
	aR = uy
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn4371(m, aR)
	a = m.M
	b = m.StepsLeft
	id = 1
	uB = m.G1
	if uB == id {
		ie = aR
		ig = id
		goto U
	}
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(b5+12))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+20))) = b5
	goto T
gd:
	m.G0 = bS + 16
	ih = ah
	goto O
el:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ea
	uZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ii = u0
	ij = I
	ik = uZ
	goto em
eo:
	il = eb + 12
	*(*int32)(unsafe.Add(a, uint32(il))) = aU
	u2 = m.G0
	ec = u2 - 16
	m.G0 = ec
	if as == 0 {
		goto l
	}
	u3 = *(*int32)(unsafe.Add(a, _consts[49]))
	if u3 != 0 {
		goto gV
	}
	m.StepsLeft = b - 1
	Fn9752(m, as)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = ec + 16
	if w == 0 {
		goto gW
	}
gX:
	cb = base.B2i32(x == 0)
	ef = il
	goto ep
gV:
	im = *(*int32)(unsafe.Add(a, _consts[50]))
	if im == 0 {
		goto gY
	}
	aV = im
gZ:
	if aV == 0 {
		ca = aV
		goto f
	}
	u5 = *(*int32)(unsafe.Add(a, _consts[85]))
	if u5 != 0 {
		ca = aV
		goto f
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	m.StepsLeft = b - 1
	Fn4431(m, u6, as)
	a = m.M
	b = m.StepsLeft
	goto l
f:
	m.StepsLeft = b - 1
	u7 = Fn4342(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, u7, as)
	a = m.M
	b = m.StepsLeft
	goto l
gY:
	ed = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = ed
	ee = 0
	if ed == ee {
		ca = ee
		goto f
	}
	in = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	if in == 0 {
		ca = ee
		goto f
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(in+12)))
	aV = u4
	goto gZ
gW:
	io = L + 16
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	u9 = u8 & 65527
	*(*uint16)(unsafe.Add(a, uint32(io))) = uint16(u9)
	goto gX
eq:
	if cb != 0 {
		ei = cb
		cf = ef
		cg = L
		goto G
	}
	if P != 0 {
		goto g0
	}
g1:
	eg = f + 328
	cc = *(*int32)(unsafe.Add(a, uint32(eg)))
	ip = base.B2i32(cc == 0)
	if cc == 0 {
		ei = eg
		cf = ip
		cg = cc
		goto G
	}
	cd = eg
	eh = ip
	ce = cc
	goto er
g0:
	*(*int32)(unsafe.Add(a, uint32(aK+332))) = 0
	goto g1
es:
	m.StepsLeft = b - 1
	Fn4454(m, ce)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		y = cd
		z = eh
		A = ce
		B = f
		C = aT
		D = aU
		E = P
		F = x
		G = w
		H = 5
		goto b
	}
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	goto ev
ew:
	iq = *(*int32)(unsafe.Add(a, _consts[50]))
	if iq == 0 {
		goto g2
	}
	it = iq
g3:
	ek = it
	goto ex
g2:
	ir = d + 56
	ch = *(*int32)(unsafe.Add(a, _consts[49]))
	vf = *(*int32)(unsafe.Add(a, uint32(ch+184)))
	vg = *(*int32)(unsafe.Add(a, uint32(ch+44)))
	if vf == vg {
	}
	ej = ch + 48
	vh = *(*int32)(unsafe.Add(a, uint32(ej)))
	is = vh - 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = is
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	vi = *(*int32)(unsafe.Add(a, uint32(ej)))
	if vi == 0 {
		goto g4
	}
g5:
	it = ir
	goto g3
g4:
	*(*int32)(unsafe.Add(a, uint32(ch+44))) = 0
	goto g5
ey:
	if aT != 0 {
		eI = ek
		eJ = cf
		eK = cg
		eL = f
		cz = aT
		eM = aU
		eN = P
		goto e4
	}
	vk = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 10
	el = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = el
	iu = 12
	iv = *(*int32)(unsafe.Add(a, uint32(I+iu)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(I+28)))
	em = *(*int32)(unsafe.Add(a, uint32(iw+16)))
	vl = *(*int32)(unsafe.Add(a, uint32(em+44)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+iu)))
	iy = base.B2i32(vl != ix)
	if iy == el {
		goto g6
	}
	en = el
g7:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	eo = en
	ci = iy
	at = ix
	R = iv
	aj = vk
	U = em
	goto ez
g6:
	vm = *(*int32)(unsafe.Add(a, uint32(em+48)))
	en = vm
	goto g7
eA:
	m.StepsLeft = b - 1
	vo = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		y = eo
		z = ci
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 6
		goto b
	}
	N = vo
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	goto eD
eE:
	vs = m.G1
	if vs == 2 {
		goto g8
	}
	t = N
	iA = 0
g9:
	vz = m.G0
	vA = m.G1
	if vA != 0 {
		goto ha
	}
	ep = vz
hb:
	vB = m.G1
	vC = m.G1
	if vC == 2 {
		goto hc
	}
	iB = 0
hd:
	if base.B2i32(vB == 0)|base.B2i32(iB == 0) != 0 {
		goto he
	}
	iD = t
hf:
	vM = m.G1
	if vM == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	vW = m.G1
	if vW == 1 {
		y = N
		z = ci
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 7
		goto b
	}
	cj = iF
	goto eF
hh:
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = 0
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 4
	vS = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = t
	*(*int32)(unsafe.Add(a, uint32(iE)+4)) = ep
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + 8
	iF = 0
	goto V
g8:
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv - 8
	vw = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(vw)))
	vx = *(*int32)(unsafe.Add(a, uint32(iz)))
	vy = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	t = vx
	iA = vy
	goto g9
ha:
	ep = iA
	goto hb
hc:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	iB = vI
	goto hd
he:
	vJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	switch vJ {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
	case 3:
		goto hk
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	vL = m.G1
	if vL == 1 {
		goto hh
	}
	iD = eq
	goto hf
hi:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79]))) = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = t
	*(*int32)(unsafe.Add(a, uint32(t+4))) = t + 24584
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 8
	*(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[81]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[82])) = t
	m.StepsLeft = b - 1
	Fn9765(m, t)
	a = m.M
	b = m.StepsLeft
	eq = -1
	goto m
hk:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78]))) = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	vK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	eq = vK
	goto m
hj:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78]))) = 2
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = iC
	eq = iC
	goto m
hg:
	m.G0 = ep
	iF = iD
	goto V
eG:
	if cj == 0 {
		jz = N
		jA = cj
		jB = at
		jC = f
		jD = R
		eQ = aj
		jE = U
		goto e8
	}
	vY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ck = vY
	goto eH
eI:
	aW = 0
	v0 = m.G1
	if v0 == 2 {
		goto hl
	}
	cm = ck
	iG = aW
	iH = aW
	iI = aW
hm:
	v9 = m.G1
	if v9 == 2 {
		goto hn
	}
	iJ = aW
ho:
	wg = m.G1
	wh = m.G1
	if wh != 0 {
		goto hp
	}
	iK = 12
	iL = *(*int32)(unsafe.Add(a, uint32(cm+iK)))
	iM = 16
	iN = iL + iM
	wi = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+iM)))
	wj = *(*int32)(unsafe.Add(a, uint32(iQ+44)))
	wk = *(*int32)(unsafe.Add(a, uint32(iP+iK)))
	if wj == wk {
		goto hq
	}
	er = iO
hr:
	iR = *(*int32)(unsafe.Add(a, uint32(iL+20)))
	es = wi
	et = iR
	eu = er
	iS = base.B2i32(er == iR)
hs:
	if iS != 0 {
		goto ht
	}
	iT = 1
hu:
	ev = 0
	wm = m.G1
	if base.B2i32(wm == ev)|base.B2i32(iJ == ev) != 0 {
		goto hv
	}
	iU = ev
hw:
	if iU != 0 {
		goto hx
	}
hy:
	wo = m.G1
	if wo == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	wy = m.G1
	if wy == 1 {
		y = N
		z = ck
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 8
		goto b
	}
	au = iV
	goto eJ
hl:
	v1 = m.G2
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v3 - 16
	v4 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(v4)))
	v5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	v6 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = v5
	iG = v8
	iH = v6
	iI = v7
	goto hm
hA:
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = 0
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt + 4
	wu = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = es
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + 16
	iV = 0
	goto W
hn:
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc - 4
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	iJ = wf
	goto ho
hp:
	es = iG
	et = iH
	eu = iI
	iS = aW
	goto hs
hq:
	wl = *(*int32)(unsafe.Add(a, uint32(iQ+48)))
	er = wl
	goto hr
ht:
	iT = wg
	goto hu
hv:
	iU = iT
	goto hw
hx:
	m.StepsLeft = b - 1
	Fn8982(m, et, eu)
	a = m.M
	b = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		goto hA
	}
	goto hy
hz:
	iV = es
	goto W
eK:
	wA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	iW = wA + 12
	*(*int32)(unsafe.Add(a, uint32(iW))) = R
	wB = m.G0
	ew = wB - 16
	m.G0 = ew
	if N == 0 {
		goto n
	}
	wC = *(*int32)(unsafe.Add(a, _consts[49]))
	if wC != 0 {
		goto hB
	}
	m.StepsLeft = b - 1
	Fn9752(m, N)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = ew + 16
	wH = *(*int32)(unsafe.Add(a, _consts[50]))
	cp = wH
	av = iW
	goto eL
hB:
	iX = *(*int32)(unsafe.Add(a, _consts[50]))
	if iX == 0 {
		goto hC
	}
	aX = iX
hD:
	if aX == 0 {
		co = aX
		goto g
	}
	wE = *(*int32)(unsafe.Add(a, _consts[85]))
	if wE != 0 {
		co = aX
		goto g
	}
	wF = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	m.StepsLeft = b - 1
	Fn4431(m, wF, N)
	a = m.M
	b = m.StepsLeft
	goto n
g:
	m.StepsLeft = b - 1
	wG = Fn4342(m, co)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, wG, N)
	a = m.M
	b = m.StepsLeft
	goto n
hC:
	ex = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ex
	ey = 0
	if ex == ey {
		co = ey
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	if iY == 0 {
		co = ey
		goto g
	}
	wD = *(*int32)(unsafe.Add(a, uint32(iY+12)))
	aX = wD
	goto hD
eM:
	if cp != 0 {
		jh = cp
		goto eQ
	}
	cq = d + 28
	goto eN
eO:
	aY = 0
	wK = m.G1
	if wK == 2 {
		goto hE
	}
	cs = cq
	iZ = aY
	i0 = aY
	i1 = aY
hF:
	wT = m.G1
	if wT == 2 {
		goto hG
	}
	i2 = aY
hH:
	w0 = m.G1
	if w0 == 0 {
		goto hI
	}
	i8 = aY
	cu = iZ
	i9 = i0
	cv = i1
hJ:
	w4 = m.G1
	if w4 == 0 {
		goto hK
	}
	eB = i9
hL:
	w7 = m.G1
	jg = 0
	if base.B2i32(w7 == jg)|base.B2i32(i2 == jg) != 0 {
		goto hM
	}
X:
	w9 = m.G1
	if w9 == 0 {
		goto hN
	}
Y:
	xj = m.G1
	if xj == 1 {
		y = cq
		z = av
		A = au
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 9
		goto b
	}
	goto eP
hE:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 16
	wO = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(wO)))
	wP = *(*int32)(unsafe.Add(a, uint32(cr)))
	wQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	wS = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = wP
	iZ = wS
	i0 = wQ
	i1 = wR
	goto hF
hO:
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = 0
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe + 4
	xf = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cs
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = cu
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi + 16
	goto Y
hG:
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW - 4
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	i2 = wZ
	goto hH
hI:
	w1 = m.G0
	ez = w1 - 16
	m.G0 = ez
	i3 = *(*int32)(unsafe.Add(a, _consts[49]))
	i4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if i4 != 0 {
		ct = i4
		goto Z
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = i5
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(i5+28)))
	if i7 == i6 {
		ct = i6
		goto Z
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(i7+12)))
	ct = w2
Z:
	w3 = *(*int32)(unsafe.Add(a, uint32(i3+44)))
	i8 = base.B2i32(ct != w3)
	cu = ez
	i9 = ct
	cv = i3
	goto hJ
hK:
	if i8 == 0 {
		goto hP
	}
	jc = *(*int32)(unsafe.Add(a, _consts[50]))
	if jc != 0 {
		eA = jc
		goto aa
	}
	jd = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = jd
	je = 0
	jf = *(*int32)(unsafe.Add(a, uint32(jd+28)))
	if jf == je {
		eA = je
		goto aa
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(jf+12)))
	eA = w6
aa:
	eB = eA
	goto hL
hP:
	ja = cv + 48
	w5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = w5 + 1
	*(*int32)(unsafe.Add(a, uint32(ja))) = jb
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb
	goto X
hM:
	m.StepsLeft = b - 1
	Fn8976(m, eB, cv, cs)
	a = m.M
	b = m.StepsLeft
	w8 = m.G1
	if w8 == 1 {
		goto hO
	}
	goto X
hN:
	m.G0 = cu + 16
	goto Y
eR:
	aZ = jh
	cx = aj
	ji = av
	goto eU
eS:
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	goto eT
eV:
	jj = xk
	goto eW
eX:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(v == 10) != 0 {
		goto hQ
	}
hR:
	xp = m.G1
	if xp == 0 {
		goto hS
	}
	jl = f
hT:
	jm = jl
	goto eY
hQ:
	m.StepsLeft = b - 1
	Fn4454(m, aZ)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		y = aZ
		z = av
		A = au
		B = f
		C = R
		D = cx
		E = U
		F = x
		G = w
		H = 10
		goto b
	}
	goto hR
hS:
	jk = f + 328
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = jk
	goto hT
eZ:
	jn = *(*int32)(unsafe.Add(a, _consts[50]))
	if jn == 0 {
		goto hU
	}
	jq = jn
hV:
	eF = jq
	goto e0
hU:
	jo = d + 28
	cy = *(*int32)(unsafe.Add(a, _consts[49]))
	xr = *(*int32)(unsafe.Add(a, uint32(cy+184)))
	xs = *(*int32)(unsafe.Add(a, uint32(cy+44)))
	if xr == xs {
	}
	eE = cy + 48
	xt = *(*int32)(unsafe.Add(a, uint32(eE)))
	jp = xt - 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jp
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp
	xu = *(*int32)(unsafe.Add(a, uint32(eE)))
	if xu == 0 {
		goto hW
	}
hX:
	jq = jo
	goto hV
hW:
	*(*int32)(unsafe.Add(a, uint32(cy+44))) = 0
	goto hX
e1:
	xw = m.G1
	if xw == 2 {
		goto hY
	}
	eG = I
hZ:
	xD = m.G1
	if xD == 2 {
		goto h0
	}
	jr = 0
h1:
	xK = m.G1
	if xK == 0 {
		goto h2
	}
	eH = eG
h3:
	xM = m.G1
	jt = 0
	if base.B2i32(xM == jt)|base.B2i32(jr == jt) != 0 {
		goto h4
	}
h5:
	xO = m.G1
	if xO == 0 {
		goto h6
	}
h7:
	xZ = m.G1
	if xZ == 1 {
		y = aZ
		z = av
		A = au
		B = eF
		C = R
		D = cx
		E = U
		F = x
		G = w
		H = 11
		goto b
	}
	goto e2
hY:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz - 4
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	eG = xC
	goto hZ
h8:
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = 0
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	ju = 4
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT + ju
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = eH
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + ju
	goto h7
h0:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 4
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	jr = xJ
	goto h1
h2:
	js = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	*(*int32)(unsafe.Add(a, uint32(js+16))) = au
	xL = *(*int32)(unsafe.Add(a, uint32(js+8)))
	eH = xL
	goto h3
h4:
	m.StepsLeft = b - 1
	Fn9548(m, eH)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		goto h8
	}
	goto h5
h6:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	x2 = m.G1
	if x2 == 2 {
		goto h9
	}
	eO = I
ia:
	x9 = m.G1
	if x9 == 2 {
		goto ib
	}
	jv = 0
ic:
	yg = m.G1
	if yg == 0 {
		goto id
	}
	eP = eO
ie:
	yi = m.G1
	jx = 0
	if base.B2i32(yi == jx)|base.B2i32(jv == jx) != 0 {
		goto ig
	}
ih:
	yk = m.G1
	if yk == 0 {
		goto ii
	}
ij:
	yv = m.G1
	if yv == 1 {
		y = eI
		z = eJ
		A = eK
		B = eL
		C = cz
		D = eM
		E = eN
		F = x
		G = w
		H = 12
		goto b
	}
	goto e6
h9:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	eO = x8
	goto ia
ik:
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = 0
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	jy = 4
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + jy
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = eP
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + jy
	goto ij
ib:
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc - 4
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	jv = yf
	goto ic
id:
	jw = *(*int32)(unsafe.Add(a, uint32(eO+12)))
	*(*int32)(unsafe.Add(a, uint32(jw+16))) = cz
	yh = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	eP = yh
	goto ie
ig:
	m.StepsLeft = b - 1
	Fn9548(m, eP)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		goto ik
	}
	goto ih
ii:
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = d + 28
	eR = d + 8
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn7973(m, eQ, eR)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		y = jz
		z = jA
		A = jB
		B = eR
		C = jD
		D = eQ
		E = jE
		F = x
		G = w
		H = 13
		goto b
	}
	goto fc
fd:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 4
	yM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.G0 = e + 32
	m.StepsLeft = b
	return yM
au:
	yO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = yO
	cD = e + 8
	goto av
aw:
	m.StepsLeft = b - 1
	yQ = Fn6552(m, cD)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		k = a0
		l = cD
		n = cA
		o = cB
		p = cC
		q = g
		r = 15
		goto a
	}
	cE = yQ
	goto ax
ay:
	jI = 0
	yT = m.G1
	if yT == 2 {
		goto il
	}
	cF = a0
	cG = cE
	jJ = jI
im:
	y1 = m.G1
	if y1 == 2 {
		goto in
	}
	eT = jI
io:
	y8 = m.G1
	if y8 != 0 {
		goto ip
	}
	cH = base.B2i32(cG == 2)
iq:
	y9 = m.G1
	if y9 == 0 {
		goto ir
	}
	cI = cH
is:
	zb = m.G1
	jK = 0
	if base.B2i32(zb == jK)|base.B2i32(eT == jK) != 0 {
		goto it
	}
iu:
	jL = cI
iv:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(eT == 1) != 0 {
		goto iw
	}
ix:
	zg = m.G1
	if zg == 0 {
		goto iy
	}
iz:
	zq = m.G1
	if zq == 1 {
		k = a0
		l = cE
		n = cA
		o = cB
		p = cC
		q = g
		r = 16
		goto a
	}
	goto az
il:
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW - 12
	yX = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(yX)))
	yY = *(*int32)(unsafe.Add(a, uint32(eS)))
	yZ = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	y0 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	cF = yY
	cG = yZ
	jJ = y0
	goto im
ab:
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = jO
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 4
	zm = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = cF
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = jN
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 12
	goto iz
in:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 4
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	eT = y7
	goto io
ip:
	cH = jJ
	goto iq
ir:
	if cH != 0 {
		jL = cH
		goto iv
	}
	za = *(*int32)(unsafe.Add(a, _consts[86]))
	cI = za
	goto is
it:
	m.StepsLeft = b - 1
	zc = Fn8391(m, cF, cI, cG)
	a = m.M
	b = m.StepsLeft
	zd = m.G1
	if zd == 1 {
		jN = cI
		jO = 0
		goto ab
	}
	goto iu
iw:
	m.StepsLeft = b - 1
	Fn4016(m, cF)
	a = m.M
	b = m.StepsLeft
	jM = 1
	zf = m.G1
	if zf == jM {
		jN = jL
		jO = jM
		goto ab
	}
	goto ix
iy:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	zt = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = zt
	zu = *(*int32)(unsafe.Add(a, _consts[30]))
	eZ = zu
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3887(m, eZ, 16959347, e)
	a = m.M
	b = m.StepsLeft
	zw = m.G1
	if zw == 1 {
		k = eZ
		l = cJ
		n = eW
		o = eX
		p = eY
		q = g
		r = 17
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, eH, eI, eJ, eK, eL, D, eM, eN, eO, eP, eQ, eR, eS, eT, C int32
	var r, c, aR, cM, cN, X, E, eU, eV, eW, eX, eY, eZ, e0, e, e1 int32
	var e2, bI, d, au, e3, cO, e4, cP, av, e5, e6, e7, e8, e9, aw, fa int32
	var fb, fc, fd, fe, y, cQ, cR, bJ, bK, ff, fg, fh, fi, fj, fk, fl int32
	var aS, fm, cS, aT, aU, fn, cT, fo, cU, fp, fq, F, fr, aV, bL, aW int32
	var aX, fs, cV, cW, aY, aZ, ft, cX, fu, fv, cY, fw, cZ, bM, fx, fy int32
	var c0, fz, c1, c2, bN, bO, fA, fB, fC, fD, c3, N, fE, c4, bP, bQ int32
	var bR, bS, bT, fF, fG, fH, fI, fJ, fK, ax, fL, fM, fN, fO, fP, bU int32
	var c5, O, ay, fQ, fR, Y, P, fS, bV, fT, fU, fV, fW, fX, a0, fY int32
	var fZ, f0, f1, a1, bW, bX, bY, f2, f3, f4, f5, f6, f7, f8, f9, c6 int32
	var c7, c8, ga, gb, c9, gc, gd, ge, gf, gg, gh, gi, a2, gj, gk, gl int32
	var da, db, gm, a3, gn, gp, Z, gq, Q, gr, gs, gt, gu, dc, gv, gw int32
	var bZ, gx, dd, gy, b0, gz, gA, de, aa, gB, gC, df, gD, gE, dg, dh int32
	var b1, gF, gG, a4, gH, a5, G, s, gI, gJ, a6, gK, gL, gM, gN, gO int32
	var gP, di, gQ, gR, a7, b2, gS, gT, gU, gV, gW, gX, gY, gZ, dj, g0 int32
	var g1, dk, g2, g3, g4, g5, g6, g7, g8, dl, g9, ha, hb, dm, hc, ab int32
	var hd, he, a8, dn, b3, ac, hf, do, dp, dq, az, hg, b4, hh, hi, dr int32
	var hj, ds, dt, du, hk, H, dv, hl, a9, ba, b5, aA, dw, bb, I, p int32
	var b6, f, hm, bc, J, hn, bd, ho, hp, hq, hr, dx, aB, hs, be, dy int32
	var dz, dA, aC, ht, bf, hu, bg, ad, ae, hv, hw, hx, R, hy, hz, dB int32
	var hA, dC, hB, dD, dE, hC, b7, b8, af, o, ag, hD, dF, dG, b9, hE int32
	var dH, hF, hG, bh, hH, dI, dJ, hI, bi, aD, hJ, hK, hL, ca, hM, bj int32
	var cb, aE, hN, B, z, hO, hP, hQ, S, hR, hS, hT, ah, hU, hV, hW int32
	var hX, hY, aF, hZ, bk, ai, h0, h1, h2, T, h3, h4, dK, h5, dL, h6 int32
	var dM, dN, h7, cc, bl, cd, ce, cf, cg, h8, h9, ia, ch, ib, ci, aG int32
	var aj, aH, bm, ic, bn, id, ie, ig, aI, ih, dO, dP, ii, ij, dQ, dR int32
	var dS, cj, ck, cl, cm, bo, ik, cn, co, bp, cp, cq, ak, il, dT, im int32
	var dU, in, dV, io, dW, dX, al, bq, br, am, aJ, ip, dY, iq, ir, is int32
	var dZ, an, it, d0, d1, iu, iv, cr, aK, iw, ix, iy, bs, iz, iA, iB int32
	var iC, d2, bt, ao, ap, aq, U, ar, iD, d3, cs, iE, aL, iF, iG, iH int32
	var iI, iJ, aM, iK, iL, iM, iN, iO, A, d4, d5, ct, cu, iP, iQ, iR int32
	var iS, iT, iU, iV, bu, iW, d6, bv, bw, iX, d7, iY, d8, iZ, i0, K int32
	var i1, bx, cv, by, bz, i2, d9, ea, bA, bB, i3, eb, i4, i5, ec, i6 int32
	var ed, cw, i7, i8, ee, i9, ef, eg, cx, cy, ja, jb, jc, jd, eh, V int32
	var je, ei, cz, cA, cB, cC, cD, jf, jg, jh, ji, jj, jk, aN, jl, jm int32
	var jn, jo, jp, jq, bC, jr, js, bD, jt, ju, jv, cE, jw, aO, jx, ej int32
	var jy, jz, cF, aP, ek, el, em, en, cG, cH, eo, jA, ep, eq, bE, aQ int32
	var as, cI, cJ, jB, jC, jD, er, es, bF, et, eu, jE, jF, jG, ev, bG int32
	var jH, ew, ex, jI, jJ, cK, at, jK, ey, bH, jL, jM, ez, eA, t, u int32
	var v, w, q, x, jN, cL, eB, eC, eD, eE, eF, jO, eG, jP, jQ, g int32
	var h, i, j, k, l, n, jR, jS, jT, jU, jV, jW, L, jX, jY, jZ int32
	W = 0
	eH = m.G1
	if eH == 2 {
		goto x
	}
	C = l0
	r = l1
	c = l2
	aR = W
	cM = W
	cN = W
	X = W
	E = W
y:
	eU = m.G1
	if eU == 2 {
		goto z
	}
	e = W
A:
	e1 = m.G1
	if e1 == 0 {
		goto B
	}
	d = cM
	au = cN
C:
	e3 = m.G1
	if au != 0 {
		goto D
	}
	cO = 1
E:
	if cO != 0 {
		goto F
	}
	cL = C
	eB = r
	eC = aR
	eD = au
	eE = X
	eF = E
G:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 19) != 0 {
		goto H
	}
I:
	jQ = m.G1
	if jQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 32
	eL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(D)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	C = eM
	r = eT
	c = eN
	aR = eO
	cM = eP
	cN = eQ
	X = eR
	E = eS
	goto y
a:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = n
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = l
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 32
	m.StepsLeft = b
	return 0
z:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e = e0
	goto A
B:
	e2 = m.G0
	bI = e2 - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = 1
	d = bI
	au = base.B2i32(uint32(C-3) <= 4294967293)
	goto C
D:
	cO = e3
	goto E
F:
	e4 = m.G1
	cP = 0
	if base.B2i32(e4 == cP)|base.B2i32(e == cP) != 0 {
		goto K
	}
L:
	fP = m.G1
	if fP == 0 {
		goto M
	}
	O = aR
	ay = au
N:
	fQ = m.G1
	if fQ == 0 {
		goto O
	}
	Y = ay
	P = X
P:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	a3 = O
R:
	gn = m.G1
	if gn == 0 {
		goto S
	}
	a5 = C
	G = a3
	s = E
T:
	gI = m.G1
	if gI == 0 {
		goto U
	}
	a6 = a5
V:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	ab = Y
X:
	hd = m.G1
	if hd == 0 {
		goto Y
	}
	b3 = a6
	ac = ab
j:
	hf = m.G1
	if hf == 0 {
		goto Z
	}
	dp = b3
aa:
	dq = dp
	az = ac
ab:
	hg = m.G1
	if hg == 0 {
		goto ac
	}
	bb = dq
	I = G
	p = az
	b6 = P
	f = s
k:
	hm = m.G1
	if hm == 0 {
		goto ad
	}
	bc = bb
	J = b6
ae:
	hn = m.G1
	if hn == 0 {
		goto af
	}
	bd = bc
ag:
	ho = m.G1
	if ho|bd != 0 {
		goto ah
	}
	aB = I >> 1
ai:
	hs = m.G1
	if hs == 0 {
		goto aj
	}
	dA = bd
	aC = aB
ak:
	ht = m.G1
	if ht != 0 {
		goto al
	}
	bf = base.B2i32(J == 0)
am:
	hu = m.G1
	if hu == 0 {
		goto an
	}
	bg = bf
	ad = r
	ae = J
ao:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(e == 4) != 0 {
		goto ap
	}
	R = aC
aq:
	hy = m.G1
	if hy == 0 {
		goto ar
	}
	b8 = bg
	af = ad
	o = R
	ag = ae
as:
	hD = m.G1
	if hD == 0 {
		goto at
	}
	b9 = b8
au:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 5) != 0 {
		goto av
	}
	bh = b9
aw:
	hH = m.G1
	if hH == 0 {
		goto ax
	}
	bi = bh
	aD = af
ay:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 6) != 0 {
		goto az
	}
	ca = ag
aA:
	hM = m.G1
	if hM == 0 {
		bt = bi
		ao = aD
		ap = o
		aq = p
		U = ca
		ar = f
		goto aB
	}
	bj = bi
	cb = aD
	aE = ca
l:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	B = cb
	z = p
aD:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
	S = bj
aF:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(e == 8) != 0 {
		goto aG
	}
	ah = aE
aH:
	hU = m.G1
	if hU == 0 {
		goto aI
	}
aJ:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 9) != 0 {
		goto aK
	}
	aF = o
aL:
	hZ = m.G1
	if hZ == 0 {
		goto aM
	}
	bk = S
	ai = ah
aN:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	T = aF
aP:
	h3 = m.G1
	if h3 == 0 {
		goto aQ
	}
	bl = bk
	cd = B
	ce = T
	cf = z
	cg = ai
aR:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	ch = bl
aT:
	ib = m.G1
	if ib == 0 {
		goto aU
	}
aV:
	ci = ch
	aG = cd
	aj = ce
	aH = cf
	bm = cg
m:
	ic = m.G1
	if ic != 0 {
		goto aW
	}
	bn = d + 8
aX:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 12) != 0 {
		goto aY
	}
	aI = bn
aZ:
	ih = m.G1
	if ih != 0 {
		goto a0
	}
	if aI == 0 {
		goto a1
	}
	dO = c + 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ii = base.B2i32(dP&32 == 0)
	if dP&32 == 0 {
		goto a2
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = ij
a3:
	dR = ii
	dS = aI - dQ
a4:
	cj = aI
	ck = dR
	cl = aH
	cm = bm
	bo = dS
n:
	ik = m.G1
	if ik == 0 {
		goto a5
	}
a6:
	cn = cj
	co = ck
	bp = bo
	cp = cl
	cq = cm
	ak = f
o:
	il = m.G1
	if il == 0 {
		goto a7
	}
	al = cn
	bq = co
	br = bp
	am = cp
	aJ = cq
a8:
	ip = m.G1
	if bq != 0 {
		goto a9
	}
	dY = 1
ba:
	if dY != 0 {
		goto bb
	}
	an = br
bc:
	it = m.G1
	if it == 0 {
		goto bd
	}
	aK = bq
be:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 14) != 0 {
		goto bf
	}
	bs = aJ
bg:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 15) != 0 {
		goto bh
	}
bi:
	iB = m.G1
	if iB == 0 {
		goto bj
	}
	d2 = al
bk:
	bt = d2
	ao = aK
	ap = an
	aq = am
	U = bs
	ar = ak
aB:
	iD = m.G1
	if iD == 0 {
		goto bl
	}
	cs = bt
bm:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 16) != 0 {
		goto bn
	}
bo:
	jp = m.G1
	if jp == 0 {
		goto bp
	}
	bC = cs
bq:
	jr = m.G1
	if jr == 0 {
		goto br
	}
	bD = bC
bs:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(e == 17) != 0 {
		goto bt
	}
	cE = bD
bu:
	jw = m.G1
	if jw == 0 {
		t = cE
		u = ao
		v = ap
		w = aq
		q = U
		x = ar
		goto b
	}
	aO = cE
bv:
	jx = m.G1
	if jx == 0 {
		goto bw
	}
	bE = aO
	aQ = ao
	as = ap
	cI = aq
	cJ = ar
bx:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto by
	}
	if aQ == 0 {
		goto bz
	}
	er = 127
	es = int32(uint32(bE)>>22) & er
	bF = es
	et = base.B2i32(es != er)
bA:
	if et != 0 {
		goto bB
	}
	eu = 1
bC:
	if eu != 0 {
		goto bD
	}
	bG = bF
bE:
	jH = m.G1
	if jH == 0 {
		goto bF
	}
	ey = bG
bG:
	bH = ey
e:
	jL = m.G1
	if jL == 0 {
		goto bH
	}
	eA = bH
bI:
	t = eA
	u = aQ
	v = as
	w = cI
	q = U
	x = cJ
b:
	jN = m.G1
	if jN == 0 {
		goto bJ
	}
	cL = t
	eB = u
	eC = v
	eD = w
	eE = q
	eF = x
	goto G
K:
	av = 0
	e5 = m.G1
	if e5 == 2 {
		goto bK
	}
	y = c
	cQ = av
	cR = av
	bJ = av
	bK = av
bL:
	ff = m.G1
	if ff == 2 {
		goto bM
	}
	aS = av
bN:
	fm = m.G1
	if fm == 0 {
		goto bO
	}
	aT = cQ
	aU = cR
bP:
	fn = m.G1
	if aU != 0 {
		goto bQ
	}
	cT = 1
bR:
	if cT == 0 {
		N = aT
		goto c
	}
	fo = m.G1
	cU = 0
	if base.B2i32(fo == cU)|base.B2i32(aS == cU) != 0 {
		goto bS
	}
bT:
	fq = m.G1
	if fq == 0 {
		goto bU
	}
	aV = aT
	bL = aU
	aW = bJ
	aX = bK
bV:
	fs = m.G1
	if fs == 0 {
		goto bW
	}
	aY = aV
	aZ = bL
bX:
	ft = m.G1
	if aZ != 0 {
		goto bY
	}
	cX = 1
bZ:
	if cX != 0 {
		goto b0
	}
	bM = aY
b1:
	fx = m.G1
	if fx == 0 {
		goto b2
	}
	c1 = bM
	c2 = aZ
b3:
	bN = c1
	bO = c2
b4:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aS == 2) != 0 {
		goto b5
	}
b6:
	fC = m.G1
	if fC == 0 {
		goto b7
	}
	c3 = bN
b8:
	N = c3
c:
	fE = m.G1
	c4 = 3145728
	if base.B2i32(fE == 0)&base.B2i32(N&c4 == c4) != 0 {
		goto b9
	}
p:
	fO = m.G1
	if fO == 1 {
		g = C
		h = r
		i = aR
		j = au
		k = X
		l = E
		n = 0
		goto a
	}
	goto L
bK:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 20
	e9 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	fb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	y = fa
	cQ = fe
	cR = fb
	bJ = fd
	bK = fc
	goto bL
f:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bT
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bR
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	goto p
bM:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aS = fl
	goto bN
bO:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = cS
	aU = base.B2i32(cS&1074288640 == 0)
	goto bP
bQ:
	cT = fn
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn7421(m, y)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bP = aT
		bQ = aU
		bR = bJ
		bS = bK
		bT = 0
		goto f
	}
	goto bT
bU:
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F&8192 == 0 {
		N = F
		goto c
	}
	if y == 0 {
		N = F
		goto c
	}
	if y&3 != 0 {
		N = F
		goto c
	}
	if F&1073745920 == 0 {
		N = F
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aV = F
	bL = 1
	aW = base.B2i32(uint32(F&532676608) < 12582912)
	aX = fr
	goto bV
bW:
	if aW != 0 {
		bN = aV
		bO = bL
		goto b4
	}
	cV = 127
	cW = int32(uint32(aV)>>22) & cV
	aY = cW
	aZ = base.B2i32(cW != cV)
	goto bX
bY:
	cX = ft
	goto bZ
b0:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aS == 1) != 0 {
		goto ca
	}
	cZ = aY
cb:
	bM = cZ
	goto b1
ca:
	m.StepsLeft = b - 1
	fv = Fn3462(m, y)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fw = m.G1
	if fw == cY {
		bP = aY
		bQ = aZ
		bR = aW
		bS = aX
		bT = cY
		goto f
	}
	cZ = fv
	goto cb
b2:
	m.StepsLeft = b - 1
	fy = Fn3469(m, bM)
	a = m.M
	b = m.StepsLeft
	c0 = fy + 12
	fz = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = c0
	c2 = fz
	goto b3
b5:
	m.StepsLeft = b - 1
	Fn7411(m, y, aX, 0, bO)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bP = bN
		bQ = bO
		bR = aW
		bS = aX
		bT = 2
		goto f
	}
	goto b6
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = fD
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(y))) = N & -3145729
	goto p
M:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	c5 = 0
	O = bU
	ay = base.B2i32(bU == c5) | base.B2i32(bU&3 != c5)
	goto N
O:
	if ay != 0 {
		bb = C
		I = O
		p = ay
		b6 = X
		f = E
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if fR&31 != 6 {
		bb = C
		I = O
		p = ay
		b6 = X
		f = E
		goto k
	}
	Y = 0
	P = 2
	goto P
Q:
	bV = 0
	fT = m.G1
	if fT == 2 {
		goto cc
	}
	a1 = O
	bW = c
	bX = bV
	bY = bV
cd:
	f2 = m.G1
	f3 = m.G1
	if f3 == 2 {
		goto ce
	}
	c6 = bV
cf:
	if base.B2i32(f2 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cg
	}
	c9 = a1
ch:
	gc = m.G1
	if gc == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	db = 1
	gm = m.G1
	if gm == db {
		g = C
		h = r
		i = O
		j = Y
		k = P
		l = E
		n = db
		goto a
	}
	a3 = da
	goto R
cc:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = fY
	bW = fZ
	bX = f0
	bY = f1
	goto cd
cj:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = c8
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bY
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 16
	da = 0
	goto q
ce:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	c6 = f9
	goto cf
cg:
	c7 = 1
	c8 = 0
	m.StepsLeft = b - 1
	ga = Fn6847(m, a1, bW, bX, bY, c7, c8)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == c7 {
		goto cj
	}
	c9 = ga
	goto ch
ci:
	da = c9
	goto q
S:
	if a3 < 0 {
		t = C
		u = r
		v = a3
		w = Y
		q = P
		x = E
		goto b
	}
	gp = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(gp-16)+12)) = Z
	gq = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Q = gq
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gr != 0 {
		goto cl
	}
cm:
	gt = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu&2147418113 == 1717960705 {
		goto cn
	}
	dc = Q + 28
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	gw = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(dc) < uint32(gv+gw<<2) {
		Q = dc
		goto ck
	}
g:
	dg = Z + 68
co:
	dh = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if b1 == 0 {
		a4 = dh
		goto r
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if gF&126976 != 8192 {
		a4 = dh
		goto r
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	a4 = gG
r:
	gH = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	a5 = base.B2i32(uint32(C) < 2)
	G = gH
	s = a4
	goto T
s:
	dg = aa - 8
	goto co
h:
	gB = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	if gB == aa {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = 5
	if gC&df != df {
		goto s
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+1)))
	if gE&1 == 0 {
		goto s
	}
	goto g
cn:
	gA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	de = *(*int32)(unsafe.Add(a, uint32(gA+4)))
	if de == 0 {
		goto g
	}
	aa = de
	goto h
cp:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if gx&2 != 0 {
		aa = bZ
		goto h
	}
	dd = bZ
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dd-4)))
	b0 = gy & -4
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gz&2 == 0 {
		dd = b0
		goto cq
	}
	aa = b0
	goto h
cl:
	gs = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gs != 0 {
		goto cp
	}
	goto cm
U:
	if a5 != 0 {
		b3 = a5
		ac = Y
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = gJ
	goto V
W:
	gL = m.G1
	if gL == 2 {
		goto cr
	}
	a7 = s
	b2 = a6
cs:
	gS = m.G1
	gT = m.G1
	if gT == 2 {
		goto ct
	}
	dj = 0
cu:
	if base.B2i32(gS == 0)|base.B2i32(dj == 0) != 0 {
		goto cv
	}
	dk = a7
cw:
	g2 = m.G1
	if g2 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hc = m.G1
	if hc == 1 {
		g = a6
		h = r
		i = G
		j = Y
		k = P
		l = s
		n = 2
		goto a
	}
	ab = dm
	goto X
cr:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 8
	gP = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(di)))
	gR = *(*int32)(unsafe.Add(a, uint32(di)+4))
	a7 = gQ
	b2 = gR
	goto cs
cy:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = 0
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = a7
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = b2
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 8
	dm = 0
	goto t
ct:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dj = gZ
	goto cu
cv:
	m.StepsLeft = b - 1
	g0 = Fn6835(m, a7, b2)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto cy
	}
	dk = g0
	goto cw
cx:
	dm = dk
	goto t
Y:
	he = base.B2i32(0 <= ab)
	if 0 <= ab {
		b3 = he
		ac = ab
		goto j
	}
	a8 = G + ab
	dn = base.B2i32(0 < a8)
	if 0 < a8 {
		dq = dn
		az = a8
		goto ab
	}
	t = dn
	u = r
	v = G
	w = a8
	q = P
	x = s
	goto b
Z:
	do = base.B2i32(G <= ac)
	if G <= ac {
		t = do
		u = r
		v = G
		w = ac
		q = P
		x = s
		goto b
	}
	dp = do
	goto aa
ac:
	b4 = 2
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hh&32 != 0 {
		goto cz
	}
	ds = s + 36
	dt = 2
	du = *(*int32)(unsafe.Add(a, uint32(ds+az<<(uint(dt)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = du
	hk = *(*int32)(unsafe.Add(a, uint32(s+28)))
	H = du
	dv = hk<<(uint(dt)%32) + ds
cA:
	hl = *(*int32)(unsafe.Add(a, uint32(dv+az<<2)))
	a9 = hl - H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b5 = base.B2i32(ba < H)
	if ba < H {
		t = a9
		u = ba
		v = H
		w = b5
		q = b4
		x = s
		goto b
	}
	aA = ba - H
	dw = base.B2i32(a9 <= aA)
	if a9 <= aA {
		cn = dw
		co = aA
		bp = H
		cp = b5
		cq = b4
		ak = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	cn = dw
	co = aA
	bp = H
	cp = b5
	cq = b4
	ak = s
	goto o
cz:
	hi = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dr = *(*int32)(unsafe.Add(a, uint32(hi+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	hj = *(*int32)(unsafe.Add(a, uint32(s+48)))
	H = dr
	dv = hj
	goto cA
ad:
	bc = base.B2i32(bb != 2)
	J = I & 1
	goto ae
af:
	if bc != 0 {
		dA = bc
		aC = I
		goto ak
	}
	bd = base.B2i32(J == 0)
	goto ag
ah:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 3) != 0 {
		goto cB
	}
	dx = I
cC:
	aB = dx
	goto ai
cB:
	m.StepsLeft = b - 1
	hq = Fn5792(m, I)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		g = bd
		h = r
		i = I
		j = p
		k = J
		l = f
		n = 3
		goto a
	}
	dx = hq
	goto cC
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	dy = base.B2i32(be&1 == 0)
	if be&1 == 0 {
		bl = be
		cd = dy
		ce = aB
		cf = p
		cg = J
		goto aR
	}
	dz = be >> 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dz
	ci = dz
	aG = dy
	aj = aB
	aH = p
	bm = J
	goto m
al:
	bf = dA
	goto am
an:
	if bf != 0 {
		b8 = bf
		af = r
		o = aC
		ag = J
		goto as
	}
	bg = d + 8
	ad = aC >> 1
	ae = 2
	goto ao
ap:
	m.StepsLeft = b - 1
	hw = Fn7513(m, c, ad, bg)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		g = bg
		h = ad
		i = aC
		j = p
		k = ae
		l = f
		n = 4
		goto a
	}
	R = hw
	goto aq
ar:
	hz = base.B2i32(R == 0)
	if R == 0 {
		t = hz
		u = ad
		v = R
		w = p
		q = ae
		x = f
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hA = base.B2i32(dB == 0)
	if dB == 0 {
		t = hA
		u = ad
		v = R
		w = p
		q = ae
		x = f
		goto b
	}
	dC = c + 16
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dD = 0
	dE = base.B2i32(hB&32 == dD)
	if dE == dD {
		goto cD
	}
	b7 = dC
cE:
	cj = b7
	ck = dE
	cl = p
	cm = ae
	bo = R - b7
	goto n
cD:
	hC = *(*int32)(unsafe.Add(a, uint32(dC)))
	b7 = hC
	goto cE
at:
	if p != 0 {
		bj = b8
		cb = af
		aE = ag
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	dG = base.B2i32(dF&31 != 5)
	if dF&31 != 5 {
		bj = dG
		cb = af
		aE = ag
		goto l
	}
	b9 = dG
	goto au
av:
	dH = 0
	m.StepsLeft = b - 1
	hF = Fn7548(m, c, o, dH, dH)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		g = b9
		h = af
		i = o
		j = p
		k = ag
		l = f
		n = 5
		goto a
	}
	bh = hF
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	dI = base.B2i32(bh != -1)
	if dI != 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ
		hI = *(*int32)(unsafe.Add(a, _consts[54]))
		bi = dJ
		aD = hI
		goto ay
	}
	t = dI
	u = af
	v = o
	w = p
	q = 2
	x = f
	goto b
az:
	m.StepsLeft = b - 1
	hK = Fn7447(m, aD, o)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		g = bi
		h = aD
		i = o
		j = p
		k = ag
		l = f
		n = 6
		goto a
	}
	ca = hK
	goto aA
aC:
	B = d + 8
	z = d + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	hP = Fn7491(m, c, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		g = bj
		h = B
		i = o
		j = z
		k = aE
		l = f
		n = 7
		goto a
	}
	S = hP
	goto aF
aG:
	m.StepsLeft = b - 1
	hS = Fn6710(m, o, z, B, S, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		g = S
		h = B
		i = o
		j = z
		k = aE
		l = f
		n = 8
		goto a
	}
	ah = hS
	goto aH
aI:
	switch ah {
	case 0:
		goto aJ
	default:
	case 2:
		t = S
		u = B
		v = o
		w = z
		q = ah
		x = f
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = S
	aG = B
	aj = hV
	aH = z
	bm = ah
	goto m
aK:
	m.StepsLeft = b - 1
	hX = Fn5792(m, o)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		g = S
		h = B
		i = o
		j = z
		k = ah
		l = f
		n = 9
		goto a
	}
	aF = hX
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	bk = d + 8
	ai = 2
	goto aN
aO:
	m.StepsLeft = b - 1
	h1 = Fn7513(m, c, aF, bk)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		g = bk
		h = B
		i = aF
		j = z
		k = ai
		l = f
		n = 10
		goto a
	}
	T = h1
	goto aP
aQ:
	h4 = base.B2i32(T == 0)
	if T == 0 {
		t = h4
		u = B
		v = T
		w = z
		q = ai
		x = f
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h5 = base.B2i32(dK == 0)
	if dK == 0 {
		t = h5
		u = B
		v = T
		w = z
		q = ai
		x = f
		goto b
	}
	dL = c + 16
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dM = 0
	dN = base.B2i32(h6&32 == dM)
	if dN == dM {
		goto cF
	}
	cc = dL
cG:
	cj = cc
	ck = dN
	cl = z
	cm = ai
	bo = T - cc
	goto n
cF:
	h7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	cc = h7
	goto cG
aS:
	m.StepsLeft = b - 1
	h9 = Fn5792(m, bl)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = bl
		h = cd
		i = ce
		j = cf
		k = cg
		l = f
		n = 11
		goto a
	}
	ch = h9
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ch
	goto aV
aW:
	bn = ci
	goto aX
aY:
	m.StepsLeft = b - 1
	ie = Fn7513(m, c, aj, bn)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		g = bn
		h = aG
		i = aj
		j = aH
		k = bm
		l = f
		n = 12
		goto a
	}
	aI = ie
	goto aZ
a0:
	dR = aG
	dS = aj
	goto a4
a1:
	t = aI
	u = aG
	v = aj
	w = aH
	q = 2
	x = f
	goto b
a2:
	dQ = dO
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	goto a6
a7:
	dT = c + 16
	im = *(*int32)(unsafe.Add(a, _consts[54]))
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU&8192 != 0 {
		goto cH
	}
	dV = dT
cI:
	io = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dW = 127
	dX = int32(uint32(dU)>>22) & dW
	al = dV + bp
	bq = base.B2i32(dX != dW)
	br = dX
	am = io
	aJ = im
	goto a8
cH:
	in = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = in
	goto cI
a9:
	dY = ip
	goto ba
bb:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 13) != 0 {
		goto cJ
	}
	dZ = br
cK:
	an = dZ
	goto bc
cJ:
	m.StepsLeft = b - 1
	ir = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = al
		h = bq
		i = br
		j = am
		k = aJ
		l = ak
		n = 13
		goto a
	}
	dZ = ir
	goto cK
bd:
	d0 = 0
	if an < d0 {
		cr = d0
		goto u
	}
	d1 = an & 16777215
	iu = *(*int32)(unsafe.Add(a, _consts[61]))
	if iu <= d1 {
		cr = 0
		goto u
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d1<<4)+uint32(_consts[62])))
	cr = iv
u:
	aK = cr
	goto be
bf:
	m.StepsLeft = b - 1
	ix = Fn7417(m, aJ, al, am, aK)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		g = al
		h = aK
		i = an
		j = am
		k = aJ
		l = ak
		n = 14
		goto a
	}
	bs = ix
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn7498(m, bs, c)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		g = al
		h = aK
		i = an
		j = am
		k = bs
		l = ak
		n = 15
		goto a
	}
	goto bi
bj:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d2 = iC
	goto bk
bl:
	d3 = base.B2i32(bt <= 0)
	if bt <= 0 {
		t = d3
		u = ao
		v = ap
		w = aq
		q = U
		x = ar
		goto b
	}
	cs = d3
	goto bm
bn:
	aL = 0
	iF = m.G1
	if iF == 2 {
		goto cL
	}
	A = c
	d4 = aL
	d5 = aL
	ct = aL
	cu = aL
cM:
	iP = m.G1
	if iP == 2 {
		goto cN
	}
	bu = aL
cO:
	iW = m.G1
	if iW == 0 {
		goto cP
	}
	bv = d4
	bw = d5
cQ:
	iX = m.G1
	if bw != 0 {
		goto cR
	}
	d7 = 1
cS:
	if d7 == 0 {
		V = bv
		goto d
	}
	iY = m.G1
	d8 = 0
	if base.B2i32(iY == d8)|base.B2i32(bu == d8) != 0 {
		goto cT
	}
cU:
	i0 = m.G1
	if i0 == 0 {
		goto cV
	}
	bx = bv
	cv = bw
	by = ct
	bz = cu
cW:
	i2 = m.G1
	if i2 == 0 {
		goto cX
	}
	bA = bx
	bB = cv
cY:
	i3 = m.G1
	if bB != 0 {
		goto cZ
	}
	eb = 1
c0:
	if eb != 0 {
		goto c1
	}
	cw = bA
c2:
	i7 = m.G1
	if i7 == 0 {
		goto c3
	}
	ef = cw
	eg = bB
c4:
	cx = ef
	cy = eg
c5:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(bu == 2) != 0 {
		goto c6
	}
c7:
	jc = m.G1
	if jc == 0 {
		goto c8
	}
	eh = cx
c9:
	V = eh
d:
	je = m.G1
	ei = 3145728
	if base.B2i32(je == 0)&base.B2i32(V&ei == ei) != 0 {
		goto da
	}
v:
	jo = m.G1
	if jo == 1 {
		g = cs
		h = ao
		i = ap
		j = aq
		k = U
		l = ar
		n = 16
		goto a
	}
	goto bo
cL:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 20
	iJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(aM)))
	iL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	A = iK
	d4 = iO
	d5 = iL
	ct = iN
	cu = iM
	goto cM
i:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = cD
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = A
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = cB
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 20
	goto v
cN:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	bu = iV
	goto cO
cP:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	bv = d6
	bw = base.B2i32(d6&1074288640 == 0)
	goto cQ
cR:
	d7 = iX
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn7421(m, A)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		cz = bv
		cA = bw
		cB = ct
		cC = cu
		cD = 0
		goto i
	}
	goto cU
cV:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K&8192 == 0 {
		V = K
		goto d
	}
	if A == 0 {
		V = K
		goto d
	}
	if A&3 != 0 {
		V = K
		goto d
	}
	if K&1073745920 == 0 {
		V = K
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	bx = K
	cv = 1
	by = base.B2i32(uint32(K&532676608) < 12582912)
	bz = i1
	goto cW
cX:
	if by != 0 {
		cx = bx
		cy = cv
		goto c5
	}
	d9 = 127
	ea = int32(uint32(bx)>>22) & d9
	bA = ea
	bB = base.B2i32(ea != d9)
	goto cY
cZ:
	eb = i3
	goto c0
c1:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(bu == 1) != 0 {
		goto db
	}
	ed = bA
dc:
	cw = ed
	goto c2
db:
	m.StepsLeft = b - 1
	i5 = Fn3462(m, A)
	a = m.M
	b = m.StepsLeft
	ec = 1
	i6 = m.G1
	if i6 == ec {
		cz = bA
		cA = bB
		cB = by
		cC = bz
		cD = ec
		goto i
	}
	ed = i5
	goto dc
c3:
	m.StepsLeft = b - 1
	i8 = Fn3469(m, cw)
	a = m.M
	b = m.StepsLeft
	ee = i8 + 12
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = ee
	eg = i9
	goto c4
c6:
	m.StepsLeft = b - 1
	Fn7411(m, A, bz, 0, cy)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		cz = cx
		cA = cy
		cB = by
		cC = bz
		cD = 2
		goto i
	}
	goto c7
c8:
	jd = *(*int32)(unsafe.Add(a, uint32(A)))
	eh = jd
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(A))) = V & -3145729
	goto v
bp:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = jq
	goto bq
br:
	if bC != 0 {
		aO = bC
		goto bv
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = js
	goto bs
bt:
	m.StepsLeft = b - 1
	ju = Fn7541(m, c, bD)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = bD
		h = ao
		i = ap
		j = aq
		k = U
		l = ar
		n = 17
		goto a
	}
	cE = ju
	goto bu
bw:
	ej = c + 16
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jy&32 != 0 {
		goto dd
	}
	cF = ej
de:
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	el = ek + aO
	if aP < el {
		goto df
	}
	en = el
	cG = ek
dg:
	cH = aP - en
	if cH != 0 {
		goto dh
	}
di:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = aP - jA
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = eq
	aQ = base.B2i32(12582911 < uint32(eq&532676608))
	as = cF + ep
	cI = cH
	cJ = cG
	goto bx
dd:
	jz = *(*int32)(unsafe.Add(a, uint32(ej)))
	cF = jz
	goto de
df:
	em = aP - aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = em
	en = aP
	cG = em
	goto dg
dh:
	eo = aO + cF
	base.MemoryCopy(m, eo, cG+eo, cH)
	goto di
by:
	bF = bE
	et = aQ
	goto bA
bz:
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(jD)
	bH = bE
	goto e
bB:
	eu = jB
	goto bC
bD:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 18) != 0 {
		goto dj
	}
	ev = bF
dk:
	bG = ev
	goto bE
dj:
	m.StepsLeft = b - 1
	jF = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = bF
		h = aQ
		i = as
		j = cI
		k = U
		l = cJ
		n = 18
		goto a
	}
	ev = jF
	goto dk
bF:
	ew = 0
	if bG < ew {
		cK = ew
		goto w
	}
	ex = bG & 16777215
	jI = *(*int32)(unsafe.Add(a, _consts[61]))
	if jI <= ex {
		cK = 0
		goto w
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ex<<4)+uint32(_consts[62])))
	cK = jJ
w:
	at = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	jK = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(jK)
	if at < 2 {
		bH = at
		goto e
	}
	if at == 0 {
		bH = at
		goto e
	}
	base.MemoryFill(m, as, int32(0), at)
	ey = at
	goto bG
bH:
	jM = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = jM & -3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	eA = ez
	goto bI
bJ:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
H:
	eG = 1
	m.StepsLeft = b - 1
	Fn8492(m, cL, eG, 2)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == eG {
		g = cL
		h = eB
		i = eC
		j = eD
		k = eE
		l = eF
		n = 19
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8211(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, jF, jG, jH, jI, jJ, C, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, K, t, fI, bQ, fJ, u, bR, az, bS, v, jU, jV, jW, jX, jY int32
	var jZ, j0, d, j1, j2, bT, bU, c, j3, fK, j4, j5, bV, j6, bW, bg int32
	var aU, aV, j7, fL, j8, j9, bX, ka, fM, fN, ds, kb, fO, kc, kd, ke int32
	var kf, kg, dt, kh, fP, ki, kj, kk, kl, km, kn, ko, fQ, kp, fR, kq int32
	var bY, kr, fS, fT, ks, kt, U, ku, fU, fV, fW, kv, fX, kw, kx, ky int32
	var kz, kA, kB, kC, du, kD, kE, kF, dv, kG, dw, kH, fY, kI, fZ, ah int32
	var kJ, bZ, kK, b0, kL, kM, f0, kN, b1, aW, aA, bh, kO, kP, kQ, b2 int32
	var kR, f1, f2, b3, dx, bi, f3, kS, kT, dy, kU, kV, kW, kX, kY, dz int32
	var kZ, k0, k1, bj, f4, f5, k2, k3, k4, k5, k6, k7, k8, f6, k9, f7 int32
	var la, b4, b5, lb, f8, dA, lc, ld, aB, le, dB, f9, lf, ga, gb, lg int32
	var lh, li, lj, lk, ll, dC, lm, ln, lo, gc, lp, gd, dD, lq, lr, ge int32
	var ls, lt, gf, gg, lu, lv, lw, lx, ly, gh, lz, lA, gi, gj, lB, gk int32
	var bk, b6, dE, dF, b7, gl, lC, lD, dG, lE, lF, lG, lH, lI, dH, lJ int32
	var lK, lL, bl, gm, gn, lM, lN, lO, lP, lQ, lR, lS, gp, lT, gq, lU int32
	var b8, b9, lV, gr, dI, lW, lX, aC, lY, dJ, gs, lZ, gt, gu, l2, l3 int32
	var l4, l5, l6, l7, dK, l8, l9, ma, gv, mb, gw, dL, mc, md, r, dM int32
	var ca, D, E, dN, me, cb, q, mf, mg, mh, dO, mi, gx, z, dP, mj int32
	var gy, cc, mk, gz, gA, gB, cd, ml, mm, mn, dQ, mo, ai, ce, mp, cf int32
	var mq, gC, mr, ms, cg, mt, mu, mv, gD, dR, ch, mw, mx, my, gE, F int32
	var gF, mz, dS, mA, gG, gH, dT, gI, gJ, ci, mB, gK, gL, gM, cj, mC int32
	var mD, mE, dU, mF, aX, ck, mG, cl, mH, gN, mI, mJ, gO, aD, dV, cm int32
	var mK, cn, mL, mM, mN, mO, gP, aY, mP, gQ, co, gR, mQ, gS, cp, mR int32
	var mS, dW, mT, dX, mU, mV, gT, cq, gU, gV, bm, cr, dY, dZ, d0, cs int32
	var d1, mW, gW, ct, bn, w, bo, bp, x, mX, mY, mZ, cu, m0, gX, gY int32
	var d2, m1, gZ, m2, m3, m4, m5, m6, d3, m7, g0, m8, m9, na, nb, nc int32
	var nd, ne, g1, nf, g2, ng, cv, nh, g3, g4, ni, nj, V, nk, g5, g6 int32
	var g7, nl, g8, nm, nn, no, np, nq, nr, ns, d4, nt, nu, nv, d5, nw int32
	var d6, nx, g9, ny, ha, aE, nz, cw, nA, d7, hb, cx, cy, hc, hd, he int32
	var hf, hg, d8, d9, ea, nB, eb, nC, nD, nE, nF, nG, cz, nH, nI, nJ int32
	var nK, L, aj, hh, hi, nL, nM, nN, nO, nP, nQ, nR, bq, nS, nT, ec int32
	var cA, cB, nU, hj, hk, hl, ed, nV, hm, nW, nX, ee, nY, O, cC, nZ int32
	var br, n0, n1, cD, n2, ef, n3, n4, eg, n5, aF, n6, n7, n8, eh, n9 int32
	var oa, ob, hn, ei, oc, cE, cF, cG, cH, od, oe, of, og, oh, oi, cI int32
	var oj, ok, ol, ho, om, hp, hq, P, aZ, N, on, ej, oo, op, hr, oq int32
	var or, A, hs, ht, os, hu, hv, hw, B, ek, ot, el, ou, ov, ow, ox int32
	var oy, em, oz, oA, oB, cJ, a0, hx, oC, oD, oE, oF, oG, oH, oI, hy int32
	var oJ, oK, hz, a1, oL, hA, oM, oN, ak, oO, hB, hC, oP, oQ, en, hD int32
	var cK, eo, bs, ep, hE, hF, oR, eq, oS, hG, er, oT, oU, oV, oW, oX int32
	var oY, es, oZ, o0, o1, hH, o2, cL, o3, o4, cM, o5, bt, o6, o7, o8 int32
	var o9, pa, W, pb, pc, pd, pe, pf, pg, ph, pi, pj, bu, et, eu, ev int32
	var ew, ex, hI, ey, ez, pk, pl, pm, pn, po, pp, pq, eA, pr, ps, eB int32
	var al, pt, hJ, pu, pv, eC, pw, hK, hL, aG, hM, eD, eE, eF, px, py int32
	var eG, eH, eI, cN, eJ, eK, pz, pA, hN, pB, hO, pC, hP, hQ, hR, hS int32
	var pD, pE, pF, pG, pH, pI, X, pJ, pK, pL, hT, pM, a2, pN, aH, hU int32
	var pO, hV, Q, Y, Z, pP, bv, a3, aI, pQ, cO, pR, hW, hX, eL, pS int32
	var hY, pT, pU, pV, pW, pX, eM, pY, hZ, pZ, p0, p1, p2, p3, p4, p5 int32
	var h0, p6, h1, p7, cP, p8, h2, h3, p9, qa, aa, qb, h4, h5, h6, qc int32
	var h7, qd, qe, qf, qg, qh, qi, qj, eN, qk, ql, qm, eO, qn, eP, qo int32
	var h8, qp, h9, aJ, qq, cQ, qr, ia, qs, qt, ib, qu, qv, cR, aK, aL int32
	var am, qw, qx, qy, eQ, qz, qA, ic, qB, qC, bw, qD, qE, qF, cS, qG int32
	var qH, qI, qJ, qK, eR, qL, qM, qN, cT, id, ie, qO, qP, qQ, qR, qS int32
	var qT, qU, ig, qV, qW, cU, eS, cV, qX, ih, ii, qY, qZ, q0, q1, q2 int32
	var q3, q4, q5, q6, eT, q7, q8, q9, ra, rb, cW, a4, rc, rd, re, ij int32
	var rf, rg, rh, bx, ri, rj, rk, G, rl, rm, rn, ro, rp, rq, rr, rs int32
	var ik, rt, ru, a5, il, rv, by, im, cX, in, io, ip, rw, rx, an, cY int32
	var ry, rz, iq, rA, eU, eV, rB, eW, ir, rC, is, it, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, iu, eX, eY, rM, rN, iv, rO, eZ, e0, e1, e2 int32
	var e3, a6, rP, rQ, cZ, bz, bA, bB, bC, rR, rS, rT, e4, rU, e5, rV int32
	var rW, iw, c0, bD, bE, c1, rX, rY, rZ, e6, r0, r1, r2, ix, iy, iz int32
	var iA, iB, iC, r3, r4, r5, iD, iE, y, c2, c3, ab, ac, H, r6, e7 int32
	var e8, r7, iF, r8, r9, iG, sa, aM, iH, iI, I, c4, sb, iJ, iK, iL int32
	var e9, sc, fa, sd, se, sf, sg, sh, fb, si, sj, sk, c5, a7, iM, sl int32
	var sm, sn, so, sp, sq, sr, iN, ss, st, iO, a8, su, iP, sv, sw, ao int32
	var sx, iQ, iR, sy, sz, fc, iS, c6, fd, bF, fe, iT, iU, sA, ff, sB int32
	var iV, fg, sC, sD, sE, sF, sG, sH, fh, sI, sJ, sK, iW, sL, c7, sM int32
	var sN, c8, sO, bG, sP, sQ, sR, sS, sT, ad, sU, sV, sW, sX, sY, sZ int32
	var s0, s1, s2, bH, fi, fj, fk, fl, fm, iX, fn, fo, s3, s4, s5, s6 int32
	var s7, s8, s9, fp, ta, tb, fq, ap, tc, iY, td, te, fr, tf, iZ, i0 int32
	var aN, i1, fs, ft, fu, tg, th, fv, fw, fx, c9, fy, fz, ti, tj, i2 int32
	var tk, i3, tl, i4, i5, i6, i7, tm, tn, to, tp, tq, tr, ae, ts, tt int32
	var tu, i8, tv, a9, tw, aO, i9, tx, ja, aq, ar, ty, ba, bb, bc, tz int32
	var da, db, bI, tA, tB, tC, dc, dd, de, tD, tE, tF, df, tG, tH, tI int32
	var jb, tJ, jc, tK, tL, jd, tM, je, fA, tN, e, f, g, h, i, j int32
	var k, l, n, tO, tP, tQ, tR, tS, tT, J, tU, tV, tW int32
	var jf, tX, tY, jg, bJ, jh, dg, fB, ji, fC, tZ, jj, aP, dh, di, bK int64
	var t0, t1, aQ, jk, jl, as, fD, at, t2, jm, aR, fE, s, jn, au, t3 int64
	var t4, jo, bd, jp, dj, dk, bL, t5, t6, aS, jq, jr, av, fF, R, bM int64
	var dl, js, dm, jt, af, ju, aw, dn, bN, t7, t8, aT, jv, jw, ax, fG int64
	var do, t9, jx, bO, jy, dp, ua, jz, jA, be, fH, bf, ag, bP, dq, jB int64
	var dr, jC, ay, jD, S, jE, ub, uc, ud, o, p int64
	_ = qY
	T = 0
	jf = 0
	jF = m.G1
	if jF == 2 {
		goto S
	}
	K = l0
	t = l1
	fI = T
	bQ = T
	fJ = T
	u = T
	bR = T
	az = T
	bS = T
	v = T
	jg = jf
	bJ = jf
T:
	jU = m.G1
	if jU == 2 {
		goto U
	}
	d = T
V:
	j1 = m.G1
	if j1 == 0 {
		goto W
	}
	bU = fI
	c = fJ
	dg = jg
X:
	j3 = m.G1
	fK = 0
	if base.B2i32(j3 == fK)|base.B2i32(d == fK) != 0 {
		goto Y
	}
	bV = bU
Z:
	j6 = m.G1
	if j6 == 0 {
		goto aa
	}
	bW = bV
	bg = bQ
	aU = bR
	aV = bS
	fC = dg
ab:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(d == 1) != 0 {
		goto ac
	}
ad:
	j9 = m.G1
	if j9 == 0 {
		goto ae
	}
	bX = bW
	aP = fC
	dh = bJ
af:
	ka = m.G1
	if ka == 0 {
		goto ag
	}
	ds = bX
	bK = dh
ah:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(d == 2) != 0 {
		goto ai
	}
	dw = ds
aj:
	kH = m.G1
	if kH == 0 {
		ah = dw
		at = bK
		goto q
	}
	fY = dw
	fD = bK
ak:
	kI = m.G1
	if kI != 0 {
		goto al
	}
	fZ = base.I32_wrap_i64(fD)
am:
	ah = fZ
	at = fD
q:
	kJ = m.G1
	if kJ != 0 {
		goto an
	}
	bZ = base.B2i32(aP&1 == 0)
ao:
	kK = m.G1
	if kK == 0 {
		goto ap
	}
	b0 = bZ
aq:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 3) != 0 {
		goto ar
	}
	jm = aP
as:
	f0 = b0
	aR = jm
at:
	kN = m.G1
	if kN == 0 {
		goto au
	}
	b1 = f0
	aW = aU
	aA = az
	bh = aV
av:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(d == 4) != 0 {
		goto aw
	}
	b2 = b1
ax:
	kR = m.G1
	if kR == 0 {
		goto ay
	}
	b3 = K
	dx = b2
	bi = bh
az:
	f3 = 1
	kS = m.G1
	if kS|b3 == 0 {
		dD = bi<<(uint(f3)%32) | f3
		goto aA
	}
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 5) != 0 {
		goto aB
	}
	gd = b3
aC:
	dD = gd
aA:
	lq = m.G1
	if lq == 0 {
		goto aD
	}
	bk = dD
	b6 = ah
	dE = dx
	dF = aW
	b7 = bi
aE:
	gl = 1
	lC = m.G1
	if lC|b6 == 0 {
		dL = bk<<(uint(gl)%32) | gl
		goto aF
	}
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(d == 6) != 0 {
		goto aG
	}
	gw = bk
aH:
	dL = gw
aF:
	mc = m.G1
	if mc == 0 {
		goto aI
	}
	r = dL
	dM = b6
	ca = dE
	D = dF
	E = aA
	dN = b7
	fE = aR
	s = at
r:
	me = m.G1
	if me == 0 {
		goto aJ
	}
	cb = dM
	q = dN
	au = fE
aK:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	dO = cb
aM:
	mi = m.G1
	if mi == 0 {
		goto aN
	}
	z = dO
	dP = ca
aO:
	mj = m.G1
	if mj == 0 {
		goto aP
	}
	cc = dP
aQ:
	mk = m.G1
	if mk == 0 {
		goto aR
	}
	cd = cc
aS:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(d == 8) != 0 {
		goto aT
	}
	dQ = z
aU:
	mo = m.G1
	if mo == 0 {
		dR = cd
		ch = dQ >> 1
		goto aV
	}
	ai = dQ
	ce = cd
g:
	mp = m.G1
	if mp == 0 {
		goto aW
	}
	cf = ce
aX:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(d == 9) != 0 {
		goto aY
	}
	cg = cf
aZ:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 10) != 0 {
		goto a0
	}
	gD = ai
a1:
	dR = cg
	ch = gD
aV:
	mw = m.G1
	if mw == 0 {
		goto a2
	}
	gE = ch
a3:
	F = gE
	gF = dR
a4:
	mz = m.G1
	if mz == 0 {
		goto a5
	}
	dS = gF
	bd = au
a6:
	mA = m.G1
	if mA == 0 {
		goto a7
	}
	ci = dS
a8:
	mB = m.G1
	if mB == 0 {
		goto a9
	}
	cj = ci
ba:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(d == 11) != 0 {
		goto bb
	}
	dU = F
bc:
	mF = m.G1
	if mF == 0 {
		aD = dU
		dV = cj
		cm = D
		goto s
	}
	aX = dU
	ck = cj
h:
	mG = m.G1
	if mG == 0 {
		goto bd
	}
	cl = ck
be:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(d == 12) != 0 {
		goto bf
	}
	gO = aX
bg:
	aD = gO
	dV = cl
	cm = D
s:
	mK = m.G1
	if mK != 0 {
		goto bh
	}
	cn = base.B2i32(aD&1 == 0)
bi:
	mL = m.G1
	if cn|mL != 0 {
		goto bj
	}
	aY = aD >> 1
bk:
	mP = m.G1
	if mP == 0 {
		goto bl
	}
	ct = aD
	bn = aY
	w = u
	bo = cm
	bp = E
	x = v
bm:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(d == 14) != 0 {
		goto bn
	}
bo:
	mZ = m.G1
	if mZ == 0 {
		goto bp
	}
	cu = ct
	dj = bd
bq:
	m0 = m.G1
	if m0 == 0 {
		goto br
	}
	d2 = cu
	bL = dj
bs:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(d == 15) != 0 {
		goto bt
	}
	d6 = d2
bu:
	nx = m.G1
	if nx == 0 {
		aE = d6
		R = bL
		goto t
	}
	g9 = d6
	fF = bL
bv:
	ny = m.G1
	if ny != 0 {
		goto bw
	}
	ha = base.I32_wrap_i64(fF)
bx:
	aE = ha
	R = fF
t:
	nz = m.G1
	if nz != 0 {
		goto by
	}
	cw = base.B2i32(aE&1 == 0)
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	d8 = cw
	d9 = bo
	ea = bp
bB:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(d == 16) != 0 {
		goto bC
	}
	hp = aE
bD:
	hq = d8
	P = d9
	aZ = ea
	N = hp
bE:
	on = m.G1
	if on != 0 {
		goto bF
	}
	ej = base.B2i32(N == 0)
bG:
	oo = m.G1
	if oo == 0 {
		goto bH
	}
	B = N
	ek = ej
bI:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(d == 17) != 0 {
		goto bJ
	}
	cL = ek
bK:
	o3 = m.G1
	if o3 == 0 {
		goto bL
	}
	cM = cL
	bM = R
bM:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(d == 18) != 0 {
		goto bN
	}
	a2 = cM
bO:
	pN = m.G1
	if pN == 0 {
		goto bP
	}
	Q = B
	Y = a2
	Z = P
	af = bM
b:
	pP = m.G1
	if pP != 0 {
		goto bQ
	}
	ju = base.I64_extend_i32_u(Q)
bR:
	bv = Q
	a3 = Y
	aI = Z
	aw = ju
e:
	pQ = m.G1
	if pQ != 0 {
		goto bS
	}
	cO = base.B2i32(aw&1 == 0)
bT:
	pR = m.G1
	if pR == 0 {
		goto bU
	}
	eL = cO
	bN = aw
bV:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(d == 19) != 0 {
		goto bW
	}
	eP = eL
bX:
	qo = m.G1
	if qo == 0 {
		aJ = eP
		do = bN
		goto u
	}
	h8 = eP
	fG = bN
bY:
	qp = m.G1
	if qp != 0 {
		goto bZ
	}
	h9 = base.I32_wrap_i64(fG)
b0:
	aJ = h9
	do = fG
u:
	qq = m.G1
	if qq != 0 {
		goto b1
	}
	cQ = base.B2i32(aJ&1 == 0)
b2:
	qr = m.G1
	if cQ|qr == 0 {
		goto b3
	}
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(d == 20) != 0 {
		goto b4
	}
	jx = do
b5:
	ib = aJ
	bO = jx
b6:
	qu = m.G1
	if qu == 0 {
		goto b7
	}
	cR = ib
	aK = cQ
	aL = aI
	am = aZ
b8:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(d == 21) != 0 {
		goto b9
	}
	eQ = cR
ca:
	qz = m.G1
	if qz == 0 {
		goto cb
	}
	bw = eQ
	dp = bO
cc:
	qD = m.G1
	if qD|bw == 0 {
		goto cd
	}
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(d == 22) != 0 {
		goto ce
	}
	be = dp
cf:
	rb = m.G1
	if rb == 0 {
		goto cg
	}
	cW = bw
	a4 = aK
ch:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(d == 23) != 0 {
		goto ci
	}
	ij = cW
cj:
	rf = m.G1
	if rf == 0 {
		goto ck
	}
	bx = ij
cl:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(d == 24) != 0 {
		goto cm
	}
	G = aL
cn:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(d == 25) != 0 {
		goto co
	}
cp:
	rL = m.G1
	if rL == 0 {
		goto cq
	}
cr:
	iu = bx
	eX = a4
	eY = G
	fH = be
cs:
	rM = m.G1
	if rM == 0 {
		goto ct
	}
	eZ = iu
	e0 = eX
	e1 = w
	e2 = eY
	e3 = am
	a6 = x
	bf = fH
v:
	rP = m.G1
	if rP == 0 {
		goto cu
	}
	cZ = eZ
	bz = e0
	bA = e1
	bB = e2
	bC = e3
cv:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(d == 26) != 0 {
		goto cw
	}
	e4 = cZ
cx:
	rU = m.G1
	if rU != 0 {
		goto cy
	}
	e5 = base.B2i32(e4 == 0)
cz:
	rV = m.G1
	if rV == 0 {
		goto cA
	}
	c0 = e5
	bD = bz
	bE = bA
	c1 = bB
cB:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(d == 27) != 0 {
		goto cC
	}
	e6 = c0
cD:
	r0 = m.G1
	if r0 != 0 {
		goto cE
	}
	if e6 == 0 {
		goto cF
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ix = 1
	iy = r2<<(uint(ix)%32) | ix
cG:
	iz = bD
	iA = bE
	iB = c1
	iC = iy
cH:
	r3 = m.G1
	if r3 == 0 {
		goto cI
	}
	iD = iB
	iE = bC
cJ:
	y = iC
	c2 = iz
	c3 = iA
	ab = iD
	ac = iE
	H = a6
	ag = bf
i:
	r6 = m.G1
	if r6 == 0 {
		goto cK
	}
	e7 = c2
	e8 = c3
cL:
	r7 = m.G1
	if r7 == 0 {
		goto cM
	}
	I = e7
	c4 = e8
cN:
	sb = m.G1
	if sb == 0 {
		goto cO
	}
	e9 = c4
cP:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(d == 28) != 0 {
		goto cQ
	}
	c7 = e9
cR:
	sM = m.G1
	if sM == 0 {
		goto cS
	}
	c8 = c7
	bP = ag
cT:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(d == 29) != 0 {
		goto cU
	}
	a9 = c8
cV:
	tw = m.G1
	if tw == 0 {
		goto cW
	}
	aq = a9
	ar = H
	ay = bP
c:
	ty = m.G1
	if ty != 0 {
		goto cX
	}
	jD = base.I64_extend_i32_u(I)
cY:
	ba = I
	bb = aq
	bc = ar
	S = jD
d:
	tz = m.G1
	if tz == 0 {
		goto cZ
	}
	da = ba
	db = bb
	bI = bc
c0:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(d == 30) != 0 {
		goto c1
	}
c2:
	tC = m.G1
	if tC == 0 {
		goto c3
	}
	dc = r
	dd = da
	de = db
c4:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(d == 31) != 0 {
		goto c5
	}
c6:
	tF = m.G1
	if tF == 0 {
		goto c7
	}
	df = dc
c8:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(d == 32) != 0 {
		goto c9
	}
	jb = df
da:
	tJ = m.G1
	if tJ == 0 {
		goto db
	}
dc:
	jd = q
dd:
	tM = m.G1
	if tM != 0 {
		goto de
	}
	je = t
df:
	fA = je
w:
	tN = m.G1
	if tN == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 56
	jJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(C)))
	jL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	tX = *(*int64)(unsafe.Add(a, uint32(C)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(C)+28))
	jP = *(*int32)(unsafe.Add(a, uint32(C)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(C)+36))
	jR = *(*int32)(unsafe.Add(a, uint32(C)+40))
	tY = *(*int64)(unsafe.Add(a, uint32(C)+44))
	jS = *(*int32)(unsafe.Add(a, uint32(C)+52))
	jT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	K = jK
	t = jT
	fI = jL
	bQ = jM
	fJ = jN
	u = jO
	bR = jP
	az = jQ
	bS = jR
	v = jS
	jg = tX
	bJ = tY
	goto T
a:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = n
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(J)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = l
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 56
	m.StepsLeft = b
	return 0
U:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	d = j0
	goto V
W:
	j2 = m.G0
	bT = j2 - 240
	m.G0 = bT
	jh = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(bT)+96)) = jh
	bU = bT + 96
	c = bT
	dg = jh
	goto X
Y:
	m.StepsLeft = b - 1
	j4 = Fn8120(m, bU)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		e = K
		f = bU
		g = bQ
		h = u
		i = bR
		j = az
		k = bS
		l = v
		o = dg
		p = bJ
		n = 0
		goto a
	}
	bV = j4
	goto Z
aa:
	if bV != 0 {
		r = K
		dM = bV
		ca = bQ
		D = bR
		E = az
		dN = bS
		fE = dg
		s = bJ
		goto r
	}
	fB = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fB
	ji = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ji
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fB
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ji
	bW = c + 88
	bg = c + 80
	aU = c + 184
	aV = c + 160
	fC = fB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8114(m, bW, bg, aV, aU)
	a = m.M
	b = m.StepsLeft
	fL = 1
	j8 = m.G1
	if j8 == fL {
		e = K
		f = bW
		g = bg
		h = u
		i = aU
		j = az
		k = aV
		l = v
		o = fC
		p = bJ
		n = fL
		goto a
	}
	goto ad
ae:
	tZ = *(*int64)(unsafe.Add(a, uint32(c)+160))
	jj = *(*int64)(unsafe.Add(a, uint32(c)+184))
	bX = base.B2i32(jj&1 == 0)
	aP = tZ
	dh = jj
	goto af
ag:
	if bX != 0 {
		fY = bX
		fD = dh
		goto ak
	}
	di = dh >> 1
	fM = base.B2i32(2147483647 < uint64(di+1073741824))
	if fM != 0 {
		ds = fM
		bK = di
		goto ah
	}
	fN = 1
	ah = base.I32_wrap_i64(di)<<(uint(fN)%32) | fN
	at = di
	goto q
ai:
	fO = 0
	kc = m.G1
	if kc == 2 {
		goto dh
	}
	aQ = bK
	fP = fO
	jk = 0
di:
	ki = m.G1
	if ki == 2 {
		goto dj
	}
	fQ = fO
dk:
	kp = m.G1
	if kp == 0 {
		goto dl
	}
	bY = fP
	as = jk
dm:
	kr = m.G1
	fS = 0
	if base.B2i32(kr == fS)|base.B2i32(fQ == fS) != 0 {
		goto dn
	}
	U = bY
do:
	ku = m.G1
	if ku == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kG = m.G1
	if kG == 1 {
		e = K
		f = ds
		g = bg
		h = u
		i = aU
		j = az
		k = aV
		l = v
		o = aP
		p = bK
		n = 2
		goto a
	}
	dw = dv
	goto aj
dh:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 20
	kg = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(kg)))
	t0 = *(*int64)(unsafe.Add(a, uint32(dt)))
	t1 = *(*int64)(unsafe.Add(a, uint32(dt)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	aQ = t0
	fP = kh
	jk = t1
	goto di
dq:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int64)(unsafe.Add(a, uint32(du))) = aQ
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(du)+12)) = as
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 20
	dv = 0
	goto j
dj:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	fQ = ko
	goto dk
dl:
	if !(uint64(aQ+1073741824) <= 2147483647) {
		jl = aQ >> 63
		kq = *(*int32)(unsafe.Add(a, _consts[87]))
		bY = kq
		as = jl ^ aQ - jl
		goto dm
	}
	fR = 1
	dv = base.I32_wrap_i64(aQ)<<(uint(fR)%32) | fR
	goto j
dn:
	fT = 1
	m.StepsLeft = b - 1
	ks = Fn3147(m, bY, 2, fT)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == fT {
		goto dq
	}
	U = ks
	goto do
dp:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if fU&16384 != 0 {
		goto dr
	}
	kv = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(kv))) = as
	if 4294967296 <= uint64(as) {
		goto ds
	}
	fX = base.B2i32(base.I32_wrap_i64(as) != 0)
dt:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = fX
du:
	if aQ < 0 {
		goto dv
	}
dw:
	dv = U
	goto j
dr:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = as
	if base.I32_wrap_i64(as) != 0 {
		goto dx
	}
	fV = 0
dy:
	if 4294967296 <= uint64(as) {
		goto dz
	}
	fW = fV
dA:
	*(*int32)(unsafe.Add(a, uint32(U))) = fU&-16744449 | fW
	goto du
dx:
	fV = 32768
	goto dy
dz:
	fW = 65536
	goto dA
ds:
	fX = 2
	goto dt
dv:
	kw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = kw & -8193
	goto dw
al:
	fZ = fY
	goto am
an:
	bZ = bg
	goto ao
ap:
	if bZ == 0 {
		f0 = bZ
		aR = aP >> 1
		goto at
	}
	b0 = base.I32_wrap_i64(aP)
	goto aq
ar:
	m.StepsLeft = b - 1
	t2 = Fn5819(m, b0)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		e = K
		f = ah
		g = b0
		h = u
		i = aU
		j = az
		k = aV
		l = v
		o = aP
		p = at
		n = 3
		goto a
	}
	jm = t2
	goto as
au:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aR
	b1 = c + 120
	aW = c + 148
	aA = c + 132
	bh = c + 192
	goto av
aw:
	m.StepsLeft = b - 1
	kP = Fn8214(m, b1, bh, aW, aA)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		e = K
		f = ah
		g = b1
		h = u
		i = aW
		j = aA
		k = bh
		l = v
		o = aR
		p = at
		n = 4
		goto a
	}
	b2 = kP
	goto ax
ay:
	f1 = base.B2i32(b2 == 0)
	if b2 == 0 {
		r = K
		dM = ah
		ca = f1
		D = aW
		E = aA
		dN = bh
		fE = aR
		s = at
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	b3 = base.B2i32(f2+1073743724 < 0)
	dx = f1
	bi = f2 + 1900
	goto az
aB:
	dy = 0
	kU = m.G1
	if kU == 2 {
		goto dB
	}
	bj = bi
	f4 = dy
	f5 = dy
dC:
	k2 = m.G1
	if k2 == 2 {
		goto dD
	}
	f6 = dy
dE:
	k9 = m.G1
	if k9 == 0 {
		goto dF
	}
	b4 = f4
	b5 = f5
dG:
	lb = m.G1
	f8 = 0
	if base.B2i32(lb == f8)|base.B2i32(f6 == f8) != 0 {
		goto dH
	}
	aB = b4
dI:
	le = m.G1
	if le == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lp = m.G1
	if lp == 1 {
		e = b3
		f = ah
		g = dx
		h = u
		i = aW
		j = aA
		k = bi
		l = v
		o = aR
		p = at
		n = 5
		goto a
	}
	gd = gc
	goto aC
dB:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 12
	kY = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(dz)))
	k0 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	bj = kZ
	f4 = k0
	f5 = k1
	goto dC
dK:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bj
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = b5
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 12
	gc = 0
	goto x
dD:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	f6 = k8
	goto dE
dF:
	f7 = bj >> 31
	la = *(*int32)(unsafe.Add(a, _consts[87]))
	b4 = la
	b5 = f7 ^ bj - f7
	goto dG
dH:
	dA = 1
	m.StepsLeft = b - 1
	lc = Fn3147(m, b4, dA, dA)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == dA {
		goto dK
	}
	aB = lc
	goto dI
dJ:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dB&16384 != 0 {
		goto dL
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = b5
	ga = dB
	gb = 1
dM:
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = gb
	if bj < 0 {
		goto dN
	}
dO:
	gc = aB
	goto x
dL:
	f9 = dB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aB))) = f9
	ga = f9
	gb = b5
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(aB))) = ga & -8193
	goto dO
aD:
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	*(*int32)(unsafe.Add(a, uint32(t+4))) = ah
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+224)))
	ge = 9
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(c)+216)))
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+192)))
	gf = lt & 63
	gg = t + 20
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(gg))))
	lv = lr<<(uint(ge)%32)&1536 | (ls<<6&448 | (gf | lu&63488))
	*(*uint16)(unsafe.Add(a, uint32(gg))) = uint16(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(c)+200))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+208))
	gh = t + 16
	lz = *(*int32)(unsafe.Add(a, uint32(gh)))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+196))
	gi = lA << 23 & 528482304
	gj = gi | (lw<<18&8126464 | (lx<<13&253952 | ((ly<<(uint(ge)%32)+512)&7680 | lz&-536870912)))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj | (lB+1)&511
	gk = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bk = gk
	b6 = base.B2i32(gk+1073741824 < 0)
	dE = gj
	dF = gf
	b7 = gi
	goto aE
aG:
	dG = 0
	lE = m.G1
	if lE == 2 {
		goto dP
	}
	bl = bk
	gm = dG
	gn = dG
dQ:
	lM = m.G1
	if lM == 2 {
		goto dR
	}
	gp = dG
dS:
	lT = m.G1
	if lT == 0 {
		goto dT
	}
	b8 = gm
	b9 = gn
dU:
	lV = m.G1
	gr = 0
	if base.B2i32(lV == gr)|base.B2i32(gp == gr) != 0 {
		goto dV
	}
	aC = b8
dW:
	lY = m.G1
	if lY == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mb = m.G1
	if mb == 1 {
		e = bk
		f = b6
		g = dE
		h = u
		i = dF
		j = aA
		k = b7
		l = v
		o = aR
		p = at
		n = 6
		goto a
	}
	gw = gv
	goto aH
dP:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 12
	lI = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	lK = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	bl = lJ
	gm = lK
	gn = lL
	goto dQ
dY:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bl
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = b9
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 12
	gv = 0
	goto y
dR:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	gp = lS
	goto dS
dT:
	gq = bl >> 31
	lU = *(*int32)(unsafe.Add(a, _consts[87]))
	b8 = lU
	b9 = gq ^ bl - gq
	goto dU
dV:
	dI = 1
	m.StepsLeft = b - 1
	lW = Fn3147(m, b8, dI, dI)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == dI {
		goto dY
	}
	aC = lW
	goto dW
dX:
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dJ&16384 != 0 {
		goto dZ
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = b9
	gt = dJ
	gu = 1
d0:
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = gu
	if bl < 0 {
		goto d1
	}
d2:
	gv = aC
	goto y
dZ:
	gs = dJ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aC))) = gs
	gt = gs
	gu = b9
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(aC))) = gt & -8193
	goto d2
aI:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = dL
	md = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = md
	jd = b7
	goto dd
aJ:
	jn = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jn
	cb = c + 72
	q = 0
	au = jn
	goto aK
aL:
	m.StepsLeft = b - 1
	mg = Fn8113(m, cb, t)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		e = r
		f = cb
		g = ca
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 7
		goto a
	}
	dO = mg
	goto aM
aN:
	if dO == 0 {
		fA = q
		goto w
	}
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	z = gx
	dP = base.B2i32(gx&1 == 0)
	goto aO
aP:
	if dP != 0 {
		cc = base.B2i32(z == 0)
		goto aQ
	}
	gy = base.B2i32(3833 <= z)
	if 3833 <= z {
		F = z
		gF = gy
		goto a4
	}
	eZ = z
	e0 = gy
	e1 = u
	e2 = D
	e3 = E
	a6 = v
	bf = au
	goto v
aR:
	if cc != 0 {
		ai = z
		ce = cc
		goto g
	}
	gz = z & 2
	if gz != 0 {
		ai = z
		ce = gz
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	gB = base.B2i32(gA&31 != 10)
	if gA&31 != 10 {
		ai = z
		ce = gB
		goto g
	}
	cd = gB
	goto aS
aT:
	m.StepsLeft = b - 1
	mm = Fn3198(m, z, 3833)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		e = r
		f = z
		g = cd
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 8
		goto a
	}
	dQ = mm
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3833
	cf = c - -64
	goto aX
aY:
	gC = 1
	m.StepsLeft = b - 1
	mr = Fn8516(m, ai, 135, gC, cf)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == gC {
		e = r
		f = ai
		g = cf
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 9
		goto a
	}
	cg = mr
	goto aZ
a0:
	m.StepsLeft = b - 1
	mu = Fn3158(m, cg, ai, 3833)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		e = r
		f = ai
		g = cg
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 10
		goto a
	}
	gD = mu
	goto a1
a2:
	mx = base.B2i32(ch < 0)
	if ch < 0 {
		eZ = mx
		e0 = dR
		e1 = u
		e2 = D
		e3 = E
		a6 = v
		bf = au
		goto v
	}
	my = *(*int32)(unsafe.Add(a, uint32(t)))
	gE = my
	goto a3
a5:
	t3 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t4
	jo = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = jo
	dS = base.B2i32(F&1 == 0)
	bd = jo
	goto a6
a7:
	if dS != 0 {
		ci = base.B2i32(F == 0)
		goto a8
	}
	gG = 1
	gH = base.I32_rem_s(F>>(uint(gG)%32), int32(400))
	dT = gH << (uint(gG) % 32)
	gI = dT + 800
	if gH < 0 {
		goto d3
	}
	gJ = dT
d4:
	aD = gJ | 1
	dV = dT
	cm = gI
	goto s
d3:
	gJ = gI
	goto d4
a9:
	if ci != 0 {
		aX = F
		ck = ci
		goto h
	}
	gK = F & 2
	if gK != 0 {
		aX = F
		ck = gK
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, uint32(F)))
	gM = base.B2i32(gL&31 != 10)
	if gL&31 != 10 {
		aX = F
		ck = gM
		goto h
	}
	cj = gM
	goto ba
bb:
	m.StepsLeft = b - 1
	mD = Fn3217(m, F, 801)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		e = r
		f = F
		g = cj
		h = u
		i = D
		j = E
		k = q
		l = v
		o = bd
		p = s
		n = 11
		goto a
	}
	dU = mD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 801
	cl = c + 48
	goto be
bf:
	gN = 1
	m.StepsLeft = b - 1
	mI = Fn8516(m, aX, 37, gN, cl)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == gN {
		e = r
		f = aX
		g = cl
		h = u
		i = D
		j = E
		k = q
		l = v
		o = bd
		p = s
		n = 12
		goto a
	}
	gO = mI
	goto bg
bh:
	cn = dV
	goto bi
bj:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 13) != 0 {
		goto d5
	}
	gP = cn
d6:
	aY = gP
	goto bk
d5:
	m.StepsLeft = b - 1
	mN = Fn5792(m, aD)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = r
		f = aD
		g = cn
		h = u
		i = cm
		j = E
		k = q
		l = v
		o = bd
		p = s
		n = 13
		goto a
	}
	gP = mN
	goto d6
bl:
	gQ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	co = int32(uint32(gQ)>>9) & 15
	gR = 12
	mQ = base.I32_div_s(14-co, gR)
	gS = mQ & 255
	cp = aY - gS + 4800
	mR = base.I32_div_s(cp, int32(4))
	mS = base.I32_div_s(cp, int32(-100))
	dW = cp*365 + mR + mS
	mT = base.I32_div_s(base.I32_extend16_s((co+gS*gR)*153-457), int32(5))
	dX = base.I32_extend16_s(mT + 1)
	mU = base.I32_div_s(cp, int32(400))
	mV = base.I32_rem_s(dX+(dW+mU)+2, int32(7))
	if gQ&7680 != 1024 {
		dY = dX
		dZ = dW
		goto z
	}
	gT = 0
	if aY < gT {
		goto d7
	}
	cq = aY
d8:
	if cq&3 != 0 {
		dY = dX
		dZ = dW
		goto z
	}
	gU = 18078800
	gV = 100
	bm = base.I32_div_u_s(cq, gV)
	cr = bm * gV
	if cr != cq {
		d0 = bm
		cs = gU
		d1 = cr
		goto A
	}
	if bm&3 == 0 {
		d0 = bm
		cs = gU
		d1 = cr
		goto A
	}
	dY = bm
	dZ = cr
z:
	d0 = dY
	cs = co*28 + 18078804
	d1 = dZ
A:
	mW = *(*int32)(unsafe.Add(a, uint32(cs+mV<<2)))
	gW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mW<<(uint(gW)%32) | gW
	ct = c + 152
	bn = c + 160
	w = d0
	bo = cs
	bp = co
	x = d1
	goto bm
d7:
	cq = gT - aY
	goto d8
bn:
	m.StepsLeft = b - 1
	Fn8179(m, ct, bn)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		e = r
		f = ct
		g = bn
		h = w
		i = bo
		j = bp
		k = q
		l = x
		o = bd
		p = s
		n = 14
		goto a
	}
	goto bo
bp:
	jp = *(*int64)(unsafe.Add(a, uint32(c)+152))
	cu = base.B2i32(jp&1 == 0)
	dj = jp
	goto bq
br:
	if cu != 0 {
		g9 = cu
		fF = dj
		goto bv
	}
	dk = dj >> 1
	gX = base.B2i32(2147483647 < uint64(dk+1073741824))
	if gX != 0 {
		d2 = gX
		bL = dk
		goto bs
	}
	gY = 1
	aE = base.I32_wrap_i64(dk)<<(uint(gY)%32) | gY
	R = dk
	goto t
bt:
	gZ = 0
	m2 = m.G1
	if m2 == 2 {
		goto d9
	}
	aS = bL
	g0 = gZ
	jq = 0
ea:
	m8 = m.G1
	if m8 == 2 {
		goto eb
	}
	g1 = gZ
ec:
	nf = m.G1
	if nf == 0 {
		goto ed
	}
	cv = g0
	av = jq
ee:
	nh = m.G1
	g3 = 0
	if base.B2i32(nh == g3)|base.B2i32(g1 == g3) != 0 {
		goto ef
	}
	V = cv
eg:
	nk = m.G1
	if nk == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	nw = m.G1
	if nw == 1 {
		e = r
		f = d2
		g = bn
		h = w
		i = bo
		j = bp
		k = q
		l = x
		o = bL
		p = s
		n = 15
		goto a
	}
	d6 = d5
	goto bu
d9:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 20
	m6 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(m6)))
	t5 = *(*int64)(unsafe.Add(a, uint32(d3)))
	t6 = *(*int64)(unsafe.Add(a, uint32(d3)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	aS = t5
	g0 = m7
	jq = t6
	goto ea
ei:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int64)(unsafe.Add(a, uint32(d4))) = aS
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(d4)+12)) = av
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 20
	d5 = 0
	goto k
eb:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	g1 = ne
	goto ec
ed:
	if !(uint64(aS+1073741824) <= 2147483647) {
		jr = aS >> 63
		ng = *(*int32)(unsafe.Add(a, _consts[87]))
		cv = ng
		av = jr ^ aS - jr
		goto ee
	}
	g2 = 1
	d5 = base.I32_wrap_i64(aS)<<(uint(g2)%32) | g2
	goto k
ef:
	g4 = 1
	m.StepsLeft = b - 1
	ni = Fn3147(m, cv, 2, g4)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == g4 {
		goto ei
	}
	V = ni
	goto eg
eh:
	g5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if g5&16384 != 0 {
		goto ej
	}
	nl = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int64)(unsafe.Add(a, uint32(nl))) = av
	if 4294967296 <= uint64(av) {
		goto ek
	}
	g8 = base.B2i32(base.I32_wrap_i64(av) != 0)
el:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = g8
em:
	if aS < 0 {
		goto en
	}
eo:
	d5 = V
	goto k
ej:
	*(*int64)(unsafe.Add(a, uint32(V+12))) = av
	if base.I32_wrap_i64(av) != 0 {
		goto ep
	}
	g6 = 0
eq:
	if 4294967296 <= uint64(av) {
		goto er
	}
	g7 = g6
es:
	*(*int32)(unsafe.Add(a, uint32(V))) = g5&-16744449 | g7
	goto em
ep:
	g6 = 32768
	goto eq
er:
	g7 = 65536
	goto es
ek:
	g8 = 2
	goto el
en:
	nm = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = nm & -8193
	goto eo
bw:
	ha = g9
	goto bx
by:
	cw = bn
	goto bz
bA:
	if cw != 0 {
		he = cw
		hf = bo
		hg = bp
		goto B
	}
	d7 = aE >> 1
	hb = 1000000000
	cx = base.I32_div_s(d7, hb)
	cy = cx * hb
	hc = base.B2i32(d7 != cy)
	if d7 != cy {
		he = hc
		hf = cy
		hg = cx
		goto B
	}
	hd = 1
	hq = hc
	P = cy
	aZ = cx
	N = cx<<(uint(hd)%32) | hd
	goto bE
B:
	d8 = he
	d9 = hf
	ea = hg
	goto bB
bC:
	eb = 0
	nC = m.G1
	if nC == 2 {
		goto et
	}
	L = aE
	aj = 2000000001
	hh = eb
	hi = eb
eu:
	nL = m.G1
	if nL == 2 {
		goto ev
	}
	bq = eb
ew:
	nS = m.G1
	if nS == 0 {
		goto ex
	}
	cA = hh
	cB = hi
ey:
	nU = m.G1
	if nU == 0 {
		goto ez
	}
	ed = cA
eA:
	nV = m.G1
	hm = 0
	if base.B2i32(nV == hm)|base.B2i32(bq == hm) != 0 {
		goto eB
	}
	ee = aj
eC:
	nY = m.G1
	if nY == 0 {
		ei = ee
		goto C
	}
	O = ee
	cC = ed
l:
	nZ = m.G1
	if nZ != 0 {
		goto eD
	}
	br = base.B2i32(O == 0)
eE:
	n0 = m.G1
	if n0 == 0 {
		goto eF
	}
	cD = O
eG:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(bq == 1) != 0 {
		goto eH
	}
	eg = cD
eI:
	n5 = m.G1
	if n5 == 0 {
		ei = eg
		goto C
	}
	aF = eg
m:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(bq == 2) != 0 {
		goto eJ
	}
	eh = L
eK:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(bq == 3) != 0 {
		goto eL
	}
	hn = aF
eM:
	ei = hn
C:
	oc = m.G1
	if oc == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	om = m.G1
	if om == 1 {
		e = r
		f = aE
		g = d8
		h = w
		i = d9
		j = ea
		k = q
		l = x
		o = R
		p = s
		n = 16
		goto a
	}
	hp = ho
	goto bD
et:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 16
	nG = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(cz)))
	nI = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	L = nH
	aj = nK
	hh = nI
	hi = nJ
	goto eu
f:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = cH
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cE
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cB
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 16
	ho = 0
	goto D
ev:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	bq = nR
	goto ew
ex:
	nT = m.G0
	ec = nT - 16
	m.G0 = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = aj
	cA = base.B2i32(L == 0)
	cB = ec
	goto ey
ez:
	if cA != 0 {
		O = aj
		cC = cA
		goto l
	}
	hj = L & 3
	if hj != 0 {
		O = aj
		cC = hj
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	hl = base.B2i32(hk&31 != 14)
	if hk&31 != 14 {
		O = aj
		cC = hl
		goto l
	}
	ed = hl
	goto eA
eB:
	m.StepsLeft = b - 1
	nW = Fn3399(m, L, aj)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		cE = L
		cF = aj
		cG = ed
		cH = 0
		goto f
	}
	ee = nW
	goto eC
eD:
	br = cC
	goto eE
eF:
	if br != 0 {
		aF = O
		goto m
	}
	if O&3 != 0 {
		aF = O
		goto m
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if n1&31 != 4 {
		aF = O
		goto m
	}
	cD = cB + 12
	goto eG
eH:
	ef = 1
	m.StepsLeft = b - 1
	n3 = Fn8603(m, L, 3729, ef, cD)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == ef {
		cE = L
		cF = cD
		cG = br
		cH = ef
		goto f
	}
	eg = n3
	goto eI
eJ:
	m.StepsLeft = b - 1
	n7 = Fn5983(m, L, 15, 16850819, 16831423)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		cE = L
		cF = aF
		cG = br
		cH = 2
		goto f
	}
	eh = n7
	goto eK
eL:
	m.StepsLeft = b - 1
	oa = Fn6770(m, eh, aF)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		cE = eh
		cF = aF
		cG = br
		cH = 3
		goto f
	}
	hn = oa
	goto eM
eN:
	m.G0 = cB + 16
	ho = ei
	goto D
bF:
	ej = hq
	goto bG
bH:
	if ej != 0 {
		A = N
		goto n
	}
	if N&3 != 0 {
		A = N
		goto n
	}
	op = *(*int32)(unsafe.Add(a, uint32(N)))
	if op&31 != 15 {
		A = N
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(N+16)))
	oq = base.B2i32(hr != 3)
	if hr != 3 {
		Q = N
		Y = oq
		Z = P
		af = R
		goto b
	}
	or = *(*int32)(unsafe.Add(a, uint32(N+12)))
	A = or
n:
	hs = 0
	ht = base.B2i32(A&1 == hs)
	if ht == hs {
		goto eO
	}
	os = base.B2i32(A == 0)
	if A == 0 {
		Q = A
		Y = os
		Z = P
		af = R
		goto b
	}
	hu = A & 2
	if hu != 0 {
		Q = A
		Y = hu
		Z = P
		af = R
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(A)))
	hw = base.B2i32(hv&31 != 10)
	if hv&31 != 10 {
		Q = A
		Y = hw
		Z = P
		af = R
		goto b
	}
	B = A
	ek = hw
	goto bI
eO:
	bv = A
	a3 = ht
	aI = P
	aw = base.I64_extend_i32_s(A)
	goto e
bJ:
	el = 0
	ou = m.G1
	if ou == 2 {
		goto eP
	}
	cJ = B
	a0 = el
	hx = el
eQ:
	oC = m.G1
	if oC == 2 {
		goto eR
	}
	hy = el
eS:
	oJ = m.G1
	if oJ == 0 {
		goto eT
	}
	a1 = hx
eU:
	oL = m.G1
	hA = 0
	if base.B2i32(oL == hA)|base.B2i32(hy == hA) != 0 {
		goto eV
	}
	ak = cJ
eW:
	oO = m.G1
	if oO == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	o2 = m.G1
	if o2 == 1 {
		e = r
		f = B
		g = ek
		h = w
		i = P
		j = aZ
		k = q
		l = x
		o = R
		p = s
		n = 17
		goto a
	}
	cL = hH
	goto bK
eP:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 12
	oy = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(em)))
	oA = *(*int32)(unsafe.Add(a, uint32(em)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(em)+4))
	cJ = oz
	a0 = oB
	hx = oA
	goto eQ
eY:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(es))) = cJ
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = a1
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	hH = 0
	goto E
eR:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	hy = oI
	goto eS
eT:
	oK = m.G0
	hz = oK - 16
	m.G0 = hz
	a1 = hz
	goto eU
eV:
	m.StepsLeft = b - 1
	oM = Fn5989(m, cJ)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		goto eY
	}
	ak = oM
	goto eW
eX:
	if ak&1 != 0 {
		goto eZ
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hC&16384 == 0 {
		goto e0
	}
	en = ak + 12
	hD = int32(uint32(hC)>>15) & 511
e1:
	cK = en
	eo = hD<<2 + en
e2:
	bs = eo
	ep = cK - eo
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bs) <= uint32(cK) {
		goto e4
	}
	hE = 4
	hF = bs - hE
	oR = *(*int32)(unsafe.Add(a, uint32(hF)))
	if oR == 0 {
		bs = hF
		ep = ep + hE
		goto e3
	}
e4:
	if bs == cK {
		goto e5
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	hG = base.I32_clz(oS)
	if a0 != 0 {
		goto e6
	}
e7:
	er = 0 - (ep + int32(uint32(hG)>>3))
F:
	m.G0 = a1 + 16
	hH = er
	goto E
eZ:
	hB = ak >> 31
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ak>>1 ^ hB - hB
	cK = a1 + 12
	eo = a1 + 16
	goto e2
e0:
	oP = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	oQ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	en = oP
	hD = oQ
	goto e1
e5:
	eq = 0
	if a0 == eq {
		er = eq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	er = eq
	goto F
e6:
	*(*int32)(unsafe.Add(a, uint32(a0))) = hG & 7
	goto e7
bL:
	o4 = base.B2i32(8 < uint32(cL))
	if 8 < uint32(cL) {
		Q = B
		Y = o4
		Z = P
		af = R
		goto b
	}
	cM = c + 192
	bM = 1
	goto bM
bN:
	bt = 0
	o6 = m.G1
	if o6 == 2 {
		goto e8
	}
	bu = B
	et = cM
	eu = 1
	ev = 8
	ew = bt
	ex = 64
	hI = bt
	ey = bt
	ez = bt
e9:
	pk = m.G1
	if pk == 2 {
		goto fa
	}
	eA = bt
fb:
	pr = m.G1
	if pr == 0 {
		goto fc
	}
	al = hI
fd:
	pt = m.G1
	hJ = 0
	if base.B2i32(pt == hJ)|base.B2i32(eA == hJ) != 0 {
		goto fe
	}
	eC = bu
ff:
	pw = m.G1
	if pw == 0 {
		goto fg
	}
	cN = eC
	eJ = ey
	eK = ez
fh:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(eA == 1) != 0 {
		goto fi
	}
	hO = cN
fj:
	pC = m.G1
	if pC == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pM = m.G1
	if pM == 1 {
		e = r
		f = B
		g = cM
		h = w
		i = P
		j = aZ
		k = q
		l = x
		o = bM
		p = s
		n = 18
		goto a
	}
	a2 = hT
	goto bO
e8:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 36
	pa = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(W)))
	pc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	pe = *(*int32)(unsafe.Add(a, uint32(W)+16))
	pf = *(*int32)(unsafe.Add(a, uint32(W)+20))
	pg = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ph = *(*int32)(unsafe.Add(a, uint32(W)+28))
	pi = *(*int32)(unsafe.Add(a, uint32(W)+32))
	pj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bu = pb
	et = pj
	eu = pc
	ev = pd
	ew = pe
	ex = pf
	hI = pg
	ey = ph
	ez = pi
	goto e9
H:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = hS
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = hP
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ew
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = ex
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = hQ
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = hR
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 36
	hT = 0
	goto G
fa:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	eA = pq
	goto fb
fc:
	ps = m.G0
	eB = ps - 16
	m.G0 = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = bu
	al = eB
	goto fd
fe:
	m.StepsLeft = b - 1
	pu = Fn5989(m, bu)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		hP = bu
		hQ = ey
		hR = ez
		hS = 0
		goto H
	}
	eC = pu
	goto ff
fg:
	hK = al + 12
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(hK))) = eC
	hL = 1
	aG = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aG&hL != 0 {
		goto fl
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eE&8192 != 0 {
		goto fm
	}
	eF = -1
fn:
	if eE&16384 == 0 {
		goto fo
	}
	eG = int32(uint32(eE)>>15) & 511
	eH = eF
	eI = aG + 12
I:
	cN = eI
	eJ = eG
	eK = eH
	goto fh
fl:
	hM = 1
	eD = aG >> 31
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aG>>(uint(hM)%32) ^ eD - eD
	eG = hL
	eH = eD | hM
	eI = al + 8
	goto I
fm:
	eF = 1
	goto fn
fo:
	px = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	py = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	eG = px
	eH = eF
	eI = py
	goto I
fi:
	m.StepsLeft = b - 1
	pA = Fn3167(m, eK, cN, eJ, et, eu, ev, ew, ex)
	a = m.M
	b = m.StepsLeft
	hN = 1
	pB = m.G1
	if pB == hN {
		hP = cN
		hQ = eJ
		hR = eK
		hS = hN
		goto H
	}
	hO = pA
	goto fj
fk:
	m.G0 = al + 16
	hT = hO
	goto G
bP:
	aH = a2 + 1
	switch aH {
	case 0:
		goto fp
	case 1:
		bv = B
		a3 = a2
		aI = aH
		aw = bM
		goto e
	default:
	}
	pO = base.B2i32(a2 != 1)
	if a2 != 1 {
		Q = B
		Y = pO
		Z = aH
		af = bM
		goto b
	}
	dm = *(*int64)(unsafe.Add(a, uint32(c)+192))
	hV = base.B2i32(4611686018427387903 < uint64(dm))
	if 4611686018427387903 < uint64(dm) {
		Q = B
		Y = hV
		Z = aH
		af = dm
		goto b
	}
	jt = 1
	bv = B
	a3 = hV
	aI = aH
	aw = dm<<(uint(jt)%64) | jt
	goto e
fp:
	dl = *(*int64)(unsafe.Add(a, uint32(c)+192))
	hU = base.B2i32(4611686018427387904 < uint64(dl))
	if 4611686018427387904 < uint64(dl) {
		Q = B
		Y = hU
		Z = aH
		af = dl
		goto b
	}
	js = 1
	bv = B
	a3 = hU
	aI = aH
	aw = js - dl<<(uint(js)%64)
	goto e
bQ:
	ju = af
	goto bR
bS:
	cO = bv
	goto bT
bU:
	if cO != 0 {
		h8 = cO
		fG = aw
		goto bY
	}
	dn = aw >> 1
	hW = base.B2i32(2147483647 < uint64(dn+1073741824))
	if hW != 0 {
		eL = hW
		bN = dn
		goto bV
	}
	hX = 1
	aJ = base.I32_wrap_i64(dn)<<(uint(hX)%32) | hX
	do = dn
	goto u
bW:
	hY = 0
	pT = m.G1
	if pT == 2 {
		goto fq
	}
	aT = bN
	hZ = hY
	jv = 0
fr:
	pZ = m.G1
	if pZ == 2 {
		goto fs
	}
	h0 = hY
ft:
	p6 = m.G1
	if p6 == 0 {
		goto fu
	}
	cP = hZ
	ax = jv
fv:
	p8 = m.G1
	h2 = 0
	if base.B2i32(p8 == h2)|base.B2i32(h0 == h2) != 0 {
		goto fw
	}
	aa = cP
fx:
	qb = m.G1
	if qb == 0 {
		goto fy
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	qn = m.G1
	if qn == 1 {
		e = r
		f = eL
		g = a3
		h = w
		i = aI
		j = aZ
		k = q
		l = x
		o = bN
		p = s
		n = 19
		goto a
	}
	eP = eO
	goto bX
fq:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 20
	pX = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(pX)))
	t7 = *(*int64)(unsafe.Add(a, uint32(eM)))
	t8 = *(*int64)(unsafe.Add(a, uint32(eM)+12))
	pY = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	aT = t7
	hZ = pY
	jv = t8
	goto fr
fz:
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = 0
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 4
	qj = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = aT
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(eN)+12)) = ax
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm + 20
	eO = 0
	goto o
fs:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	h0 = p5
	goto ft
fu:
	if !(uint64(aT+1073741824) <= 2147483647) {
		jw = aT >> 63
		p7 = *(*int32)(unsafe.Add(a, _consts[87]))
		cP = p7
		ax = jw ^ aT - jw
		goto fv
	}
	h1 = 1
	eO = base.I32_wrap_i64(aT)<<(uint(h1)%32) | h1
	goto o
fw:
	h3 = 1
	m.StepsLeft = b - 1
	p9 = Fn3147(m, cP, 2, h3)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == h3 {
		goto fz
	}
	aa = p9
	goto fx
fy:
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h4&16384 != 0 {
		goto fA
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int64)(unsafe.Add(a, uint32(qc))) = ax
	if 4294967296 <= uint64(ax) {
		goto fB
	}
	h7 = base.B2i32(base.I32_wrap_i64(ax) != 0)
fC:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = h7
fD:
	if aT < 0 {
		goto fE
	}
fF:
	eO = aa
	goto o
fA:
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = ax
	if base.I32_wrap_i64(ax) != 0 {
		goto fG
	}
	h5 = 0
fH:
	if 4294967296 <= uint64(ax) {
		goto fI
	}
	h6 = h5
fJ:
	*(*int32)(unsafe.Add(a, uint32(aa))) = h4&-16744449 | h6
	goto fD
fG:
	h5 = 32768
	goto fH
fI:
	h6 = 65536
	goto fJ
fB:
	h7 = 2
	goto fC
fE:
	qd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = qd & -8193
	goto fF
bZ:
	h9 = h8
	goto b0
b1:
	cQ = a3
	goto b2
b3:
	ia = aJ >> 1
	ib = ia
	bO = base.I64_extend_i32_s(ia)
	goto b6
b4:
	m.StepsLeft = b - 1
	t9 = Fn5819(m, aJ)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		e = r
		f = aJ
		g = cQ
		h = w
		i = aI
		j = aZ
		k = q
		l = x
		o = do
		p = s
		n = 20
		goto a
	}
	jx = t9
	goto b5
b7:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bO
	qv = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = qv
	cR = c + 184
	aK = c + 192
	aL = c + 136
	am = c + 120
	goto b8
b9:
	m.StepsLeft = b - 1
	qx = Fn8214(m, cR, aK, aL, am)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		e = r
		f = cR
		g = aK
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = bO
		p = s
		n = 21
		goto a
	}
	eQ = qx
	goto ca
cb:
	if eQ == 0 {
		jy = *(*int64)(unsafe.Add(a, _consts[89]))
		bw = base.B2i32(jy == 0)
		dp = jy
		goto cc
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ic = 1
	qB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	qC = *(*int32)(unsafe.Add(a, uint32(c)+224))
	y = qA<<(uint(ic)%32) | ic
	c2 = aK
	c3 = w
	ab = qB
	ac = qC
	H = x
	ag = bO
	goto i
cd:
	qE = *(*int32)(unsafe.Add(a, _consts[90]))
	iu = bw
	eX = aK
	eY = qE
	fH = dp
	goto cs
ce:
	cS = 0
	qG = m.G1
	if qG == 2 {
		goto fK
	}
	cT = cS
	id = cS
	ie = cS
fL:
	qO = m.G1
	if qO == 2 {
		goto fM
	}
	ig = cS
fN:
	qV = m.G1
	if qV == 0 {
		goto fO
	}
	eS = id
	cV = ie
fP:
	qX = m.G1
	ih = 0
	if base.B2i32(qX == ih)|base.B2i32(ig == ih) != 0 {
		goto fQ
	}
fR:
	q0 = m.G1
	if q0 == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ra = m.G1
	if ra == 1 {
		e = r
		f = bw
		g = aK
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = dp
		p = s
		n = 22
		goto a
	}
	be = jA
	goto cf
fK:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 12
	qK = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(eR)))
	qM = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	cT = qL
	id = qN
	ie = qM
	goto fL
fT:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = ii
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cT
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = eS
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 12
	jA = 0
	goto J
fM:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 4
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	ig = qU
	goto fN
fO:
	qW = m.G0
	cU = qW - 16
	m.G0 = cU
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 0
	eS = cU + 8
	cV = cU
	goto fP
fQ:
	ii = 0
	m.StepsLeft = b - 1
	qY = Fn9597(m, ii, 1000000000, eS)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		goto fT
	}
	goto fR
fS:
	ua = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	jz = base.I64_div_u_s(ua, int64(1000000000))
	if cT != 0 {
		goto fU
	}
fV:
	m.G0 = cV + 16
	jA = jz
	goto J
fU:
	*(*int64)(unsafe.Add(a, uint32(cT))) = jz
	goto fV
cg:
	*(*int64)(unsafe.Add(a, _consts[89])) = be
	cW = c + 192
	a4 = c + 148
	goto ch
ci:
	m.StepsLeft = b - 1
	rd = Fn8214(m, 18730376, cW, 18730384, a4)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		e = r
		f = cW
		g = a4
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = be
		p = s
		n = 23
		goto a
	}
	ij = rd
	goto cj
ck:
	rg = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, _consts[91])) = rg
	rh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bx = rh
	goto cl
cm:
	m.StepsLeft = b - 1
	rj = Fn7416(m, bx)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		e = r
		f = bx
		g = a4
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = be
		p = s
		n = 24
		goto a
	}
	G = rj
	goto cn
co:
	rm = m.G1
	if rm == 2 {
		goto fW
	}
	ik = 0
fX:
	rt = m.G1
	if rt == 0 {
		goto fY
	}
fZ:
	rC = m.G1
	is = 0
	if base.B2i32(rC == is)|base.B2i32(ik == is) != 0 {
		goto f0
	}
f1:
	rE = m.G1
	if rE == 0 {
		goto f2
	}
K:
	rK = m.G1
	if rK == 1 {
		e = r
		f = bx
		g = a4
		h = w
		i = G
		j = am
		k = q
		l = x
		o = be
		p = s
		n = 25
		goto a
	}
	goto cp
f3:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = it
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	goto K
fW:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 4
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	ik = rs
	goto fX
fY:
	ru = m.G0
	a5 = ru - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = G
	if G == 0 {
		goto p
	}
	if G&3 != 0 {
		goto p
	}
	il = *(*int32)(unsafe.Add(a, uint32(G)))
	if il&30 != 2 {
		goto L
	}
	if il&4096 != 0 {
		goto p
	}
	rv = *(*int32)(unsafe.Add(a, uint32(G)))
	by = rv
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = by | 4096
	if im == by {
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if by == cX {
		goto f5
	}
	in = cX
f6:
	*(*int32)(unsafe.Add(a, uint32(G))) = in
	if by != cX {
		by = cX
		goto f4
	}
L:
	io = *(*int32)(unsafe.Add(a, _consts[50]))
	if io == 0 {
		goto f7
	}
	an = io
f8:
	cY = *(*int32)(unsafe.Add(a, uint32(an+132)))
	ry = *(*int32)(unsafe.Add(a, uint32(an+136)))
	if cY != ry {
		goto f9
	}
	iq = an + 128
	rA = *(*int32)(unsafe.Add(a, uint32(iq)))
	if cY != 0 {
		goto ga
	}
	eU = 64
gb:
	m.StepsLeft = b - 1
	eV = Fn9754(m, rA, eU<<2)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(an+136))) = eU
	*(*int32)(unsafe.Add(a, uint32(iq))) = eV
	rB = *(*int32)(unsafe.Add(a, uint32(an+132)))
	eW = rB
	ir = eV
gc:
	*(*int32)(unsafe.Add(a, uint32(an+132))) = eW + 1
	*(*int32)(unsafe.Add(a, uint32(ir+eW<<2))) = G
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a5 + 8
p:
	m.G0 = a5 + 16
	goto K
f5:
	in = im
	goto f6
f7:
	ip = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ip
	rw = *(*int32)(unsafe.Add(a, uint32(ip+28)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+12)))
	an = rx
	goto f8
f9:
	rz = *(*int32)(unsafe.Add(a, uint32(an+128)))
	eW = cY
	ir = rz
	goto gc
ga:
	eU = cY << 1
	goto gb
f0:
	it = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16778761, it)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		goto f3
	}
	goto f1
f2:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, _consts[90])) = G
	goto cr
ct:
	rN = *(*int32)(unsafe.Add(a, _consts[92]))
	iv = 1
	rO = *(*int32)(unsafe.Add(a, _consts[91]))
	y = rN<<(uint(iv)%32) | iv
	c2 = eX
	c3 = w
	ab = eY
	ac = rO
	H = x
	ag = fH
	goto i
cu:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -11700288000
	rQ = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = rQ
	cZ = c + 184
	bz = c + 192
	bA = c + 120
	bB = c + 136
	bC = 0
	goto cv
cw:
	m.StepsLeft = b - 1
	rS = Fn8214(m, cZ, bz, bB, bA)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		e = r
		f = cZ
		g = bz
		h = bA
		i = bB
		j = bC
		k = q
		l = a6
		o = bf
		p = s
		n = 26
		goto a
	}
	e4 = rS
	goto cx
cy:
	e5 = e4
	goto cz
cA:
	if e5 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
		c0 = c + 184
		bD = c + 192
		bE = c + 120
		c1 = c + 136
		goto cB
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iw = 1
	iz = bz
	iA = bA
	iB = bB
	iC = rW<<(uint(iw)%32) | iw
	goto cH
cC:
	m.StepsLeft = b - 1
	rY = Fn8214(m, c0, bD, c1, bE)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		e = r
		f = c0
		g = bD
		h = bE
		i = c1
		j = bC
		k = q
		l = a6
		o = bf
		p = s
		n = 27
		goto a
	}
	e6 = rY
	goto cD
cE:
	iy = e6
	goto cG
cF:
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	y = 1
	c2 = bD
	c3 = bE
	ab = r1
	ac = bC
	H = a6
	ag = bf
	goto i
cI:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iD = r5
	iE = r4
	goto cJ
cK:
	e7 = y
	e8 = y & 3
	goto cL
cM:
	if e8 != 0 {
		aM = e7
		goto M
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	r8 = base.B2i32(iF&31 != 15)
	if iF&31 != 15 {
		aM = y
		goto M
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	iG = base.B2i32(r9 == 3)
	if iG == 0 {
		goto gd
	}
	sa = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aM = sa
M:
	iH = 0
	iI = base.B2i32(aM&1 == iH)
	if iI == iH {
		goto ge
	}
	I = aM
	c4 = base.B2i32(aM == 0)
	goto cN
gd:
	ba = iG
	bb = r8
	bc = H
	S = base.I64_extend_i32_u(y)
	goto d
ge:
	ba = aM
	bb = iI
	bc = H
	S = base.I64_extend_i32_s(aM)
	goto d
cO:
	if c4 != 0 {
		aq = c4
		ar = H
		ay = ag
		goto c
	}
	iJ = I & 2
	if iJ != 0 {
		aq = iJ
		ar = H
		ay = ag
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(I)))
	iL = base.B2i32(iK&31 != 10)
	if iK&31 != 10 {
		aq = iL
		ar = H
		ay = ag
		goto c
	}
	e9 = iL
	goto cP
cQ:
	fa = 0
	sd = m.G1
	if sd == 2 {
		goto gf
	}
	c5 = I
	a7 = fa
	iM = fa
gg:
	sl = m.G1
	if sl == 2 {
		goto gh
	}
	iN = fa
gi:
	ss = m.G1
	if ss == 0 {
		goto gj
	}
	a8 = iM
gk:
	su = m.G1
	iP = 0
	if base.B2i32(su == iP)|base.B2i32(iN == iP) != 0 {
		goto gl
	}
	ao = c5
gm:
	sx = m.G1
	if sx == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sL = m.G1
	if sL == 1 {
		e = r
		f = y
		g = I
		h = e9
		i = ab
		j = ac
		k = q
		l = H
		o = ag
		p = s
		n = 28
		goto a
	}
	c7 = iW
	goto cR
gf:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 12
	sh = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(sh)))
	si = *(*int32)(unsafe.Add(a, uint32(fb)))
	sj = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	c5 = si
	a7 = sk
	iM = sj
	goto gg
gp:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = 0
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = c5
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = a8
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 12
	iW = 0
	goto N
gh:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	iN = sr
	goto gi
gj:
	st = m.G0
	iO = st - 16
	m.G0 = iO
	a8 = iO
	goto gk
gl:
	m.StepsLeft = b - 1
	sv = Fn5989(m, c5)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		goto gp
	}
	ao = sv
	goto gm
gn:
	if ao&1 != 0 {
		goto gq
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if iR&16384 == 0 {
		goto gr
	}
	fc = ao + 12
	iS = int32(uint32(iR)>>15) & 511
gs:
	c6 = fc
	fd = iS<<2 + fc
gt:
	bF = fd
	fe = c6 - fd
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) <= uint32(c6) {
		goto gv
	}
	iT = 4
	iU = bF - iT
	sA = *(*int32)(unsafe.Add(a, uint32(iU)))
	if sA == 0 {
		bF = iU
		fe = fe + iT
		goto gu
	}
gv:
	if bF == c6 {
		goto gw
	}
	sB = *(*int32)(unsafe.Add(a, uint32(bF-4)))
	iV = base.I32_clz(sB)
	if a7 != 0 {
		goto gx
	}
gy:
	fg = 0 - (fe + int32(uint32(iV)>>3))
O:
	m.G0 = a8 + 16
	iW = fg
	goto N
gq:
	iQ = ao >> 31
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ao>>1 ^ iQ - iQ
	c6 = a8 + 12
	fd = a8 + 16
	goto gt
gr:
	sy = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	sz = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	fc = sy
	iS = sz
	goto gs
gw:
	ff = 0
	if a7 == ff {
		fg = ff
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	fg = ff
	goto O
gx:
	*(*int32)(unsafe.Add(a, uint32(a7))) = iV & 7
	goto gy
cS:
	sN = base.B2i32(8 < uint32(c7))
	if 8 < uint32(c7) {
		aq = sN
		ar = H
		ay = ag
		goto c
	}
	c8 = c + 192
	bP = 1
	goto cT
cU:
	bG = 0
	sP = m.G1
	if sP == 2 {
		goto gz
	}
	bH = I
	fi = c8
	fj = 1
	fk = 8
	fl = bG
	fm = 64
	iX = bG
	fn = bG
	fo = bG
gA:
	s3 = m.G1
	if s3 == 2 {
		goto gB
	}
	fp = bG
gC:
	ta = m.G1
	if ta == 0 {
		goto gD
	}
	ap = iX
gE:
	tc = m.G1
	iY = 0
	if base.B2i32(tc == iY)|base.B2i32(fp == iY) != 0 {
		goto gF
	}
	fr = bH
gG:
	tf = m.G1
	if tf == 0 {
		goto gH
	}
	c9 = fr
	fy = fn
	fz = fo
gI:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(fp == 1) != 0 {
		goto gJ
	}
	i3 = c9
gK:
	tl = m.G1
	if tl == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tv = m.G1
	if tv == 1 {
		e = r
		f = y
		g = I
		h = c8
		i = ab
		j = ac
		k = q
		l = H
		o = bP
		p = s
		n = 29
		goto a
	}
	a9 = i8
	goto cV
gz:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 36
	sT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(ad)))
	sV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	sZ = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	s0 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	s1 = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	s2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bH = sU
	fi = s2
	fj = sV
	fk = sW
	fl = sX
	fm = sY
	iX = sZ
	fn = s0
	fo = s1
	goto gA
Q:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = i7
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i4
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fl
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = fm
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = i5
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = i6
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 36
	i8 = 0
	goto P
gB:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	fp = s9
	goto gC
gD:
	tb = m.G0
	fq = tb - 16
	m.G0 = fq
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = bH
	ap = fq
	goto gE
gF:
	m.StepsLeft = b - 1
	td = Fn5989(m, bH)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		i4 = bH
		i5 = fn
		i6 = fo
		i7 = 0
		goto Q
	}
	fr = td
	goto gG
gH:
	iZ = ap + 12
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(iZ))) = fr
	i0 = 1
	aN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if aN&i0 != 0 {
		goto gM
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ft&8192 != 0 {
		goto gN
	}
	fu = -1
gO:
	if ft&16384 == 0 {
		goto gP
	}
	fv = int32(uint32(ft)>>15) & 511
	fw = fu
	fx = aN + 12
R:
	c9 = fx
	fy = fv
	fz = fw
	goto gI
gM:
	i1 = 1
	fs = aN >> 31
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aN>>(uint(i1)%32) ^ fs - fs
	fv = i0
	fw = fs | i1
	fx = ap + 8
	goto R
gN:
	fu = 1
	goto gO
gP:
	tg = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	th = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	fv = tg
	fw = fu
	fx = th
	goto R
gJ:
	m.StepsLeft = b - 1
	tj = Fn3167(m, fz, c9, fy, fi, fj, fk, fl, fm)
	a = m.M
	b = m.StepsLeft
	i2 = 1
	tk = m.G1
	if tk == i2 {
		i4 = c9
		i5 = fy
		i6 = fz
		i7 = i2
		goto Q
	}
	i3 = tj
	goto gK
gL:
	m.G0 = ap + 16
	i8 = i3
	goto P
cW:
	aO = a9 + 1
	switch aO {
	case 0:
		goto gQ
	case 1:
		ba = I
		bb = a9
		bc = aO
		S = bP
		goto d
	default:
	}
	tx = base.B2i32(a9 != 1)
	if a9 != 1 {
		aq = tx
		ar = aO
		ay = bP
		goto c
	}
	dr = *(*int64)(unsafe.Add(a, uint32(c)+192))
	ja = base.B2i32(4611686018427387903 < uint64(dr))
	if 4611686018427387903 < uint64(dr) {
		aq = ja
		ar = aO
		ay = dr
		goto c
	}
	jC = 1
	ba = I
	bb = ja
	bc = aO
	S = dr<<(uint(jC)%64) | jC
	goto d
gQ:
	dq = *(*int64)(unsafe.Add(a, uint32(c)+192))
	i9 = base.B2i32(4611686018427387904 < uint64(dq))
	if 4611686018427387904 < uint64(dq) {
		aq = i9
		ar = aO
		ay = dq
		goto c
	}
	jB = 1
	ba = I
	bb = i9
	bc = aO
	S = jB - dq<<(uint(jB)%64)
	goto d
cX:
	jD = ay
	goto cY
cZ:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	jE = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jE
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = jE
	da = c + 104
	db = c + 40
	bI = c + 32
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn8102(m, da, db, bI)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		e = r
		f = y
		g = da
		h = db
		i = ab
		j = ac
		k = q
		l = bI
		o = S
		p = s
		n = 30
		goto a
	}
	goto c2
c3:
	ub = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = uc
	dc = c + 112
	dd = c + 24
	de = c + 16
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn8103(m, dc, dd, de)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		e = dc
		f = y
		g = dd
		h = de
		i = ab
		j = ac
		k = q
		l = bI
		o = S
		p = s
		n = 31
		goto a
	}
	goto c6
c7:
	ud = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ud
	df = c + 8
	goto c8
c9:
	m.StepsLeft = b - 1
	tH = Fn8113(m, df, t)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		e = df
		f = y
		g = dd
		h = de
		i = ab
		j = ac
		k = q
		l = bI
		o = S
		p = s
		n = 32
		goto a
	}
	jb = tH
	goto da
db:
	if jb == 0 {
		fA = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t+8))) = y
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ab
	jc = t + 20
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	tL = tK&63999 | ac<<9&1536
	*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(tL)
	goto dc
de:
	je = jd
	goto df
dg:
	m.G0 = c + 240
	m.StepsLeft = b
	return fA
}
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var K, jg, jh, ji, jj, jk, H, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, c, bp, an, fJ int32
	var fK, fL, bB, fM, bC, af, bD, R, e, S, bq, L, N, O, P, f int32
	var g, jG, jH, jI, jJ, jK, jL, jM, j, jN, jO, fN, b, dE, jP, dF int32
	var dG, dH, cg, fO, ch, ci, cj, jQ, fP, jR, jS, dI, jT, br, fQ, dJ int32
	var dK, jU, aD, jV, jW, jX, jY, jZ, fR, fS, dL, aj, aE, ag, av, aF int32
	var j0, fT, j1, j2, j3, fU, j4, bE, h, j5, fV, dM, j6, j7, j8, fW int32
	var j9, fX, ka, kb, fY, ck, bF, fZ, dN, f0, kc, f1, f2, dO, f3, cl int32
	var cm, cn, co, kd, ke, kf, f4, f5, f6, f7, f8, f9, ga, dP, bG, dQ int32
	var kg, cp, kh, gb, gc, ki, gd, ge, dR, gf, gg, gh, gi, kj, cq, bH int32
	var bI, bJ, bK, cr, bL, bM, kk, dS, kl, km, kn, ko, kp, ao, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, cs, dT, dU, dV, dW, dX, dY, gj, dZ int32
	var kz, kA, kB, kC, kD, kE, kF, gk, kG, gl, aG, gm, kH, kI, d0, gn int32
	var gp, ct, kJ, gq, kK, kL, gr, ak, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var ap, kU, kV, kW, gs, kX, d1, kY, gt, gu, cu, gv, gw, gx, gy, gz int32
	var kZ, d2, gA, k0, gB, gC, gD, d3, gE, gF, gG, gH, gI, k1, gJ, gK int32
	var cv, cw, cx, cy, cz, d4, cA, cB, cC, k2, d5, k3, k4, k5, k6, k7 int32
	var aq, k8, k9, la, lb, lc, ld, le, lf, lg, cD, d6, d7, d8, d9, ea int32
	var eb, ec, gL, lh, li, lj, lk, ll, lm, ln, gM, lo, gN, aH, gO, lp int32
	var lq, ed, gP, gQ, cE, lr, gR, ls, lt, gS, al, lu, lv, lw, lx, ly int32
	var lz, lA, lB, ar, lC, lD, lE, gT, lF, gU, bN, ee, ef, eg, eh, cF int32
	var ei, ej, ek, lG, lH, lI, el, cG, cH, cI, aI, cJ, am, gV, k, lJ int32
	var gW, cK, aJ, lK, lL, lM, cL, lN, lO, gX, gY, gZ, lP, g0, g1, lQ int32
	var cM, cN, bO, bP, cO, lR, bQ, lS, lT, lU, lV, lW, bs, lX, lY, lZ int32
	var l3, l4, l5, cP, em, en, eo, g2, ep, l6, l7, l8, l9, ma, mb, mc int32
	var g3, md, g4, aK, g5, me, mf, eq, g6, g7, cQ, mg, g8, mh, mi, g9 int32
	var aL, mj, mk, ml, mm, mn, mo, mp, mq, bt, mr, ms, mt, ha, mu, er int32
	var mv, aa, cR, hb, ah, i, mw, mx, cS, my, mz, hc, hd, mA, es, mB int32
	var he, hf, mC, et, mD, eu, hg, mE, hh, hi, hj, hk, mF, hl, hm, cT int32
	var ev, aM, aN, aO, aP, mG, cU, mH, mI, cV, cW, cX, mJ, mK, ew, bR int32
	var bS, mL, mM, cY, mN, hn, cZ, mO, mP, mQ, ho, mR, mS, hp, c0, bT int32
	var hq, ex, hr, mT, hs, ht, ey, hu, bU, bV, bW, bX, mU, mV, mW, mX int32
	var J, ez, V, eA, T, c1, eB, eC, mY, ai, W, X, U, Y, Q, Z int32
	var hv, bY, bu, mZ, m0, bZ, hw, m1, hx, hy, b0, c2, hz, eD, hA, b1 int32
	var c3, c4, m2, m3, m4, eE, c5, b2, m5, m6, b3, m7, hB, m8, m9, na int32
	var c6, nb, hC, nc, hD, c7, nd, b4, c8, hE, eF, hF, c9, eG, eH, ne int32
	var nf, b5, as, ad, ab, ng, nh, bv, ni, nj, nk, nl, eI, nm, hG, nn int32
	var hH, da, no, np, nq, hI, nr, ns, hJ, db, b6, hK, eJ, hL, nt, hM int32
	var hN, eK, hO, dc, dd, de, df, nu, nv, nw, hP, hQ, hR, hS, hT, hU int32
	var hV, bw, nx, ny, hW, hX, dg, aQ, eL, nz, dh, b7, nA, nB, nC, eM int32
	var nD, hY, hZ, nE, di, dj, nF, nG, nH, dk, nI, nJ, h0, nK, nL, h1 int32
	var nM, h2, h3, h4, h5, h6, h7, ac, dl, h8, dm, nN, nO, b8, nP, eN int32
	var nQ, nR, eO, h9, ia, ib, ic, id, at, ie, aw, ax, ay, az, aA, ig int32
	var au, bx, aB, aR, eP, by, dn, aS, nS, nT, eQ, nU, ae, b9, nV, ih int32
	var nW, nX, nY, eR, nZ, ii, ij, ca, n0, ik, bz, cb, n1, do, n2, n3 int32
	var dp, dq, n4, n5, eS, eT, n6, n7, n8, n9, oa, ob, dr, cc, cd, oc int32
	var od, oe, ds, of, eU, eV, eW, og, il, oh, im, in, eX, io, eY, eZ int32
	var oi, ip, iq, dt, ir, is, it, iu, iv, iw, du, ce, dv, dw, dx, dy int32
	var cf, dz, dA, oj, ok, e0, ol, ix, iy, iz, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, om, on, oo, a8, a9, aC, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, op, oq int32
	var dB, iA, or, dC, os, dD, e1, ot, iB, iC, iD, e2, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, ou, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, ov, iW, ow, ox, oy, oz, oA, oB, oC, iX, oD, oE, oF int32
	var oG, oH, oI, oJ, iY, oK, oL, bA, fn, oM, iZ, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, i0, oV, oW, oX, oY, oZ, o0, o1, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, o2 int32
	var i1, o3, o4, o5, o6, o7, o8, o9, i2, pa, pb, pc, pd, pe, pf, pg int32
	var i3, ph, pi, fI, pj, i4, i5, pk, pl, pm, pn, po, pp, pq, pr, i6 int32
	var ps, pt, pu, pv, pw, px, py, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, pz, pA, pB, pC int32
	var pD, pE, I, pF, pG, pH int32
	var pI, pJ, i7, i8, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int64
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, i9, ja, p7, jb, jc int64
	var p8, jd, p9, je, jf, qa, qb int64
	_, _ = oN, pk
	K = 0
	jg = m.G1
	if jg == 2 {
		goto t
	}
	c = l0
	bp = l1
	an = l2
	fJ = K
	fK = K
	fL = K
	bB = K
	fM = K
	bC = K
	af = K
	bD = K
	R = K
	e = K
	S = K
	bq = K
	L = K
	N = K
	O = K
	P = K
	f = K
	g = K
u:
	jG = m.G1
	if jG == 2 {
		goto v
	}
	j = K
w:
	jN = m.G1
	if jN == 0 {
		goto x
	}
	b = fJ
	dE = fL
y:
	jP = m.G1
	if jP|dE == 0 {
		goto z
	}
	ch = fK
	ci = dE
	cj = fM
A:
	jQ = m.G1
	fP = 0
	if base.B2i32(jQ == fP)|base.B2i32(j == fP) != 0 {
		goto B
	}
	dI = bp
C:
	jT = m.G1
	if jT == 0 {
		iD = c
		e2 = dI
		iE = an
		iF = ch
		iG = ci
		iH = bB
		iI = cj
		iJ = bC
		iK = af
		iL = bD
		iM = R
		iN = e
		iO = S
		iP = bq
		iQ = L
		iR = N
		iS = O
		iT = P
		iU = f
		iV = g
		goto D
	}
	br = dI
	fQ = ch
	dJ = ci
	dK = cj
E:
	jU = m.G1
	if jU == 0 {
		goto F
	}
	dL = fQ
	aj = dJ
	aE = bB
	ag = dK
	av = bC
	aF = bD
G:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
I:
	j2 = m.G1
	if j2 == 0 {
		goto J
	}
	bE = dL
	h = bq
K:
	j5 = m.G1
	if j5 == 0 {
		goto L
	}
	dM = br
M:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
O:
	j8 = m.G1
	if j8 == 0 {
		goto P
	}
	fX = dM
Q:
	ka = m.G1
	if ka == 0 {
		goto R
	}
	cl = fX
	cm = an
	cn = bE
	co = aj
S:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	kf = m.G1
	if kf == 0 {
		goto V
	}
	f7 = cl
	f8 = cm
	f9 = cn
W:
	ga = f7
	dP = f8
	bG = f9
	dQ = co
X:
	kg = m.G1
	if kg != 0 {
		goto Y
	}
	cp = base.B2i32(av != 96)
Z:
	kh = m.G1
	if kh == 0 {
		goto aa
	}
	cq = cp
	bH = dP
	bI = bG
	bJ = dQ
	bK = aE
	cr = ag
	bL = av
	bM = aF
ab:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 4) != 0 {
		goto ac
	}
	d1 = cq
ad:
	kY = m.G1
	if kY == 0 {
		bN = d1
		ee = bH
		ef = bI
		eg = bJ
		eh = bK
		cF = cr
		ei = bL
		ej = af
		ek = bM
		goto ae
	}
	gt = d1
	gu = bH
	cu = bI
	gv = bJ
	gw = bK
	gx = cr
	gy = bL
	gz = bM
af:
	kZ = m.G1
	if kZ == 0 {
		goto ag
	}
	cv = gt
	cw = gu
	cx = cu
	cy = gv
	cz = gw
	d4 = gx
	cA = gy
	cB = af
	cC = gz
ah:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(j == 5) != 0 {
		goto ai
	}
	gU = cv
aj:
	bN = gU
	ee = cw
	ef = cx
	eg = cy
	eh = cz
	cF = d4
	ei = cA
	ej = cB
	ek = cC
ae:
	lG = m.G1
	if lG == 0 {
		goto ak
	}
	el = bN
	cG = ee
	cH = ef
	cI = eg
	aI = eh
	cJ = cF
	am = ei
	gV = ej
	k = ek
al:
	lJ = m.G1
	if lJ == 0 {
		goto am
	}
	cK = el
	aJ = gV
an:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(j == 6) != 0 {
		goto ao
	}
	cL = cK
ap:
	lN = m.G1
	if lN == 0 {
		goto aq
	}
	cM = cL
	cN = cG
	bO = cH
	bP = cI
	cO = cJ
ar:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(j == 7) != 0 {
		goto as
	}
	er = cM
at:
	mv = m.G1
	if mv == 0 {
		a8 = er
		a9 = cN
		aC = bO
		ba = bP
		bb = aI
		bc = cO
		bd = am
		be = aJ
		bf = k
		bg = R
		bh = e
		bi = S
		bj = L
		bk = N
		bl = O
		bm = P
		bn = f
		bo = g
		goto b
	}
	aa = er
	cR = cN
	hb = bO
	ah = bP
	i = cO
au:
	mw = m.G1
	if mw == 0 {
		goto av
	}
	cS = hb
aw:
	my = m.G1
	if my == 0 {
		goto ax
	}
	cT = cR
	ev = cS
	aM = aI
	aN = aJ
	aO = R
	aP = S
ay:
	mG = m.G1
	if mG == 0 {
		goto az
	}
	cV = cT
	cW = ev
	cX = am
aA:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(j == 8) != 0 {
		goto aB
	}
aC:
	ew = cV
	bR = cW
	bS = cX
e:
	mL = m.G1
	if mL == 0 {
		goto aD
	}
	cY = ew
aE:
	mN = m.G1
	if mN == 0 {
		goto aF
	}
	cZ = cY
aG:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(j == 9) != 0 {
		goto aH
	}
aI:
	mQ = m.G1
	if mQ == 0 {
		a8 = aa
		a9 = cZ
		aC = bR
		ba = ah
		bb = aM
		bc = i
		bd = bS
		be = aN
		bf = k
		bg = aO
		bh = e
		bi = aP
		bj = L
		bk = N
		bl = O
		bm = P
		bn = f
		bo = g
		goto b
	}
	ho = cZ
aJ:
	mR = m.G1
	if mR == 0 {
		goto aK
	}
	bU = ho
	bV = bR
	bW = ah
	bX = bS
aL:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(j == 10) != 0 {
		goto aM
	}
aN:
	mW = m.G1
	if mW == 0 {
		goto aO
	}
	J = bU
	ez = bV
	V = bW
	eA = aM
	T = bX
	c1 = aN
	eB = aO
	eC = aP
f:
	mY = m.G1
	if mY == 0 {
		goto aP
	}
	ai = ez
	W = c1
	X = eB
	U = L
	Y = N
	Q = P
aQ:
	Z = aa
	hv = eA
	bY = eC
	bu = O
aR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mZ = m.G1
	m0 = m.G1
	if m0 != 0 {
		goto aS
	}
	bZ = base.B2i32(Z == 0)
aT:
	if bZ != 0 {
		goto aU
	}
	hw = 1
aV:
	if hw == 0 {
		b5 = Z
		as = bZ
		ad = bY
		ab = bu
		goto c
	}
	m1 = m.G1
	if m1 == 0 {
		goto aW
	}
	b1 = bZ
	c3 = bY
	c4 = bu
aX:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(j == 11) != 0 {
		goto aY
	}
aZ:
	m4 = m.G1
	if m4 == 0 {
		b5 = Z
		as = b1
		ad = c3
		ab = c4
		goto c
	}
	eE = b1
	c5 = c3
	b2 = c4
g:
	m5 = m.G1
	if m5 == 0 {
		goto a0
	}
	b3 = eE
a1:
	m7 = m.G1
	if b3 != 0 {
		goto a2
	}
	hB = 1
a3:
	if hB == 0 {
		c7 = b3
		goto h
	}
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(j == 12) != 0 {
		goto a4
	}
	c6 = b3
a5:
	nb = m.G1
	if nb == 0 {
		goto a6
	}
	hD = c6
a7:
	c7 = hD
h:
	nd = m.G1
	if nd == 0 {
		goto a8
	}
	c9 = c7
	eG = c5
	eH = b2
a9:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
bb:
	b5 = Z
	as = c9
	ad = eG
	ab = eH
c:
	ng = m.G1
	if ng == 0 {
		goto bc
	}
	bv = b5
bd:
	ni = m.G1
	if ni == 0 {
		goto be
	}
bf:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(j == 14) != 0 {
		goto bg
	}
	eI = bv
bh:
	nm = m.G1
	if nm == 0 {
		Z = eI
		hv = as
		bY = ad
		bu = ab
		goto aR
	}
	hG = eI
bi:
	nn = m.G1
	if nn == 0 {
		goto bj
	}
	da = hG
bk:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(j == 15) != 0 {
		goto bl
	}
bm:
	nq = m.G1
	if nq == 0 {
		hT = da
		hU = ai
		hV = V
		bw = as
		goto bn
	}
	hI = da
bo:
	nr = m.G1
	if nr == 0 {
		goto bp
	}
	dc = hI
	dd = ai
	de = V
	df = as
bq:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(j == 16) != 0 {
		goto br
	}
bs:
	nw = m.G1
	if nw == 0 {
		goto bt
	}
	hR = dc
	hS = de
bu:
	hT = hR
	hU = dd
	hV = hS
	bw = df
bn:
	nx = m.G1
	if nx == 0 {
		goto bv
	}
	dg = hT
	aQ = hU
	eL = hV
bw:
	nz = m.G1
	if nz == 0 {
		goto bx
	}
	dh = dg
	b7 = eL
by:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(j == 17) != 0 {
		goto bz
	}
	eM = dh
bA:
	nD = m.G1
	if nD == 0 {
		ac = eM
		dl = aQ
		h8 = b7
		dm = i
		goto bB
	}
	hY = eM
	hZ = b7
bC:
	nE = m.G1
	if nE == 0 {
		goto bD
	}
	di = hY
	dj = hZ
bE:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(j == 18) != 0 {
		goto bF
	}
	dk = di
bG:
	nI = m.G1
	if nI == 0 {
		goto bH
	}
	h5 = aQ
	h6 = dj
	h7 = i
bI:
	ac = dk
	dl = h5
	h8 = h6
	dm = h7
bB:
	nN = m.G1
	if nN == 0 {
		goto bJ
	}
	b8 = h8
bK:
	nP = m.G1
	if nP == 0 {
		goto bL
	}
	ia = b8
	ib = bw
	ic = dm
	id = T
	at = k
	ie = X
	aw = ad
	ax = U
	ay = Y
	az = ab
	aA = f
bM:
	ig = dl
	au = ia
	bx = ib
	aB = ic
	aR = id
	eP = W
	by = ie
	dn = e
	aS = g
bN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nS = m.G1
	if nS == 0 {
		goto bO
	}
	ae = ig
	b9 = eP
bP:
	nV = m.G1
	if b9 != 0 {
		goto bQ
	}
	ih = 1
bR:
	if ih != 0 {
		goto bS
	}
	ij = b9
	ca = by
bT:
	n0 = m.G1
	if n0 == 0 {
		goto bU
	}
	bz = ij
	cb = dn
bV:
	n1 = m.G1
	if n1 == 0 {
		goto bW
	}
	do = bx
bX:
	n2 = m.G1
	if n2 == 0 {
		goto bY
	}
	dp = do
	dq = cb
bZ:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(j == 20) != 0 {
		goto b0
	}
b1:
	eS = dp
	eT = dq
b2:
	n6 = m.G1
	if n6 == 0 {
		goto b3
	}
	dr = eS
	cc = eT
	cd = aS
b4:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(j == 21) != 0 {
		goto b5
	}
	ds = dr
b6:
	of = m.G1
	if of|ds == 0 {
		eX = au
		io = ds
		eY = cc
		eZ = cd
		goto b7
	}
	eU = ds
	eV = cc
	eW = cd
i:
	og = m.G1
	if og == 0 {
		goto b8
	}
	im = au
	in = eV
b9:
	eX = im
	io = eU
	eY = in
	eZ = eW
b7:
	oi = m.G1
	if oi == 0 {
		goto ca
	}
	it = ae
	iu = io
	iv = aB
	iw = aR
cb:
	du = it
	ce = eX
	dv = iu
	dw = iv
	dx = iw
	dy = bz
	cf = ca
	dz = eY
	dA = eZ
cc:
	oj = m.G1
	if oj == 0 {
		goto cd
	}
	iy = du
	iz = ce
ce:
	aT = iy
	aU = iz
	aV = dv
	aW = dw
	aX = dx
	aY = dy
	aZ = at
	a0 = cf
	a1 = dz
	a2 = aw
	a3 = ax
	a4 = ay
	a5 = az
	a6 = aA
	a7 = dA
d:
	om = m.G1
	if om == 0 {
		goto cf
	}
cg:
	a8 = ac
	a9 = J
	aC = aT
	ba = aU
	bb = aV
	bc = aW
	bd = aX
	be = aY
	bf = aZ
	bg = a0
	bh = a1
	bi = a2
	bj = a3
	bk = a4
	bl = a5
	bm = Q
	bn = a6
	bo = a7
b:
	op = m.G1
	if op == 0 {
		goto ch
	}
	iB = c
	iC = aC
ci:
	iD = iB
	e2 = a8
	iE = a9
	iF = iC
	iG = ba
	iH = bb
	iI = bc
	iJ = bd
	iK = be
	iL = bf
	iM = bg
	iN = bh
	iO = bi
	iP = h
	iQ = bj
	iR = bk
	iS = bl
	iT = bm
	iU = bn
	iV = bo
D:
	ou = m.G1
	if ou == 0 {
		goto cj
	}
	e3 = iD
	e4 = e2
	e5 = iE
	e6 = iF
	e7 = iG
	e8 = iH
	e9 = iI
	fa = iJ
	fb = iK
	fc = iL
	fd = iM
	fe = iN
	ff = iO
	fg = iP
	fh = iQ
	fi = iR
	fj = iS
	fk = iT
	fl = iU
	fm = iV
ck:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(j == 22) != 0 {
		goto cl
	}
cm:
	o1 = m.G1
	if o1 == 0 {
		goto cn
	}
	fo = e3
	fp = e4
	fq = e5
	fr = e6
	fs = e7
	ft = e8
	fu = e9
	fv = fa
	fw = fb
	fx = fc
	fy = fd
	fz = fe
	fA = ff
	fB = fg
	fC = fh
	fD = fi
	fE = fj
	fF = fk
	fG = fl
	fH = fm
j:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(j == 23) != 0 {
		goto co
	}
cp:
	py = m.G1
	if py == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 84
	jk = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	jm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(H)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(H)+24))
	jr = *(*int32)(unsafe.Add(a, uint32(H)+28))
	js = *(*int32)(unsafe.Add(a, uint32(H)+32))
	jt = *(*int32)(unsafe.Add(a, uint32(H)+36))
	ju = *(*int32)(unsafe.Add(a, uint32(H)+40))
	jv = *(*int32)(unsafe.Add(a, uint32(H)+44))
	jw = *(*int32)(unsafe.Add(a, uint32(H)+48))
	jx = *(*int32)(unsafe.Add(a, uint32(H)+52))
	jy = *(*int32)(unsafe.Add(a, uint32(H)+56))
	jz = *(*int32)(unsafe.Add(a, uint32(H)+60))
	jA = *(*int32)(unsafe.Add(a, uint32(H)+64))
	jB = *(*int32)(unsafe.Add(a, uint32(H)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(H)+72))
	jD = *(*int32)(unsafe.Add(a, uint32(H)+76))
	jE = *(*int32)(unsafe.Add(a, uint32(H)+80))
	jF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = jl
	bp = jF
	an = jm
	fJ = jn
	fK = jo
	fL = jp
	bB = jq
	fM = jr
	bC = js
	af = jt
	bD = ju
	R = jv
	e = jw
	S = jx
	bq = jy
	L = jz
	N = jA
	O = jB
	P = jC
	f = jD
	g = jE
	goto u
a:
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = G
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 4
	pE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = F
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 84
	m.StepsLeft = d
	return 0
v:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	j = jM
	goto w
x:
	jO = m.G0
	fN = jO - 192
	m.G0 = fN
	b = fN
	dE = base.B2i32(9999 < uint32(bp))
	goto y
z:
	dF = *(*int32)(unsafe.Add(a, uint32(c+464)))
	dG = b - dF
	if uint32(b) < uint32(dF) {
		goto cr
	}
	dH = dG
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(c+468)))
	fO = base.B2i32(uint32(dH) <= uint32(cg))
	if uint32(dH) <= uint32(cg) {
		br = bp
		fQ = cg
		dJ = fO
		dK = dG
		goto E
	}
	ch = cg
	ci = fO
	cj = dG
	goto A
cr:
	dH = dF - b
	goto cs
B:
	m.StepsLeft = d - 1
	jR = Fn9291(m, c, bp)
	a = m.M
	d = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		l = c
		n = bp
		o = an
		p = ch
		q = ci
		r = bB
		s = cj
		t = bC
		u = af
		v = bD
		w = R
		x = e
		y = S
		z = bq
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 0
		goto a
	}
	dI = jR
	goto C
F:
	aD = *(*int32)(unsafe.Add(a, uint32(c+112)))
	jV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if jV != 3 {
		e3 = c
		e4 = br
		e5 = an
		e6 = aD
		e7 = dJ
		e8 = bB
		e9 = dK
		fa = bC
		fb = af
		fc = bD
		fd = R
		fe = e
		ff = S
		fg = bq
		fh = L
		fi = N
		fj = O
		fk = P
		fl = f
		fm = g
		goto ck
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	jX = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	jY = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -1
	fR = aD + 24
	fS = b + 164
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	dL = fR
	aj = jZ
	aE = fS
	ag = jY
	av = jX
	aF = jW
	goto G
H:
	m.StepsLeft = d - 1
	Fn9258(m, c)
	a = m.M
	d = m.StepsLeft
	fT = 1
	j1 = m.G1
	if j1 == fT {
		l = c
		n = br
		o = an
		p = dL
		q = aj
		r = aE
		s = ag
		t = av
		u = af
		v = aF
		w = R
		x = e
		y = S
		z = bq
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = fT
		goto a
	}
	goto I
J:
	j3 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j3
	fU = c + 184
	pI = *(*int64)(unsafe.Add(a, uint32(fU)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pI
	j4 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bE = j4 - 1
	h = fU
	goto K
L:
	switch bE {
	case 0:
		fX = br
		goto Q
	default:
		el = br
		cG = an
		cH = bE
		cI = aj
		aI = aE
		cJ = ag
		am = av
		gV = af
		k = aF
		goto al
	case 4:
	}
	fV = c + 44
	*(*int32)(unsafe.Add(a, uint32(fV))) = 2
	dM = fV
	goto M
N:
	m.StepsLeft = d - 1
	Fn9258(m, c)
	a = m.M
	d = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		l = c
		n = dM
		o = an
		p = bE
		q = aj
		r = aE
		s = ag
		t = av
		u = af
		v = aF
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 2
		goto a
	}
	goto O
P:
	fW = c + 188
	j9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	ga = fW
	dP = an
	bG = j9
	dQ = aj
	goto X
R:
	kb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if ag != 0 {
		goto ct
	}
	dO = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	if dO != 0 {
		goto cv
	}
	f3 = ag
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f3
	pK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pK
	cl = aj - kb
	cm = c + 4
	cn = b + 112
	co = c + 276
	goto S
ct:
	fY = 0
	ck = aj
	bF = ag
cx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(bF) < 8 {
		goto cy
	}
	fZ = 8
	pJ = *(*int64)(unsafe.Add(a, uint32(ck)))
	i7 = pJ ^ base.I64_extend_i32_u(fY)*72340172838076673
	i8 = -9187201950435737472
	if (72340172838076672-i7|i7)&i8 == i8 {
		ck = ck + fZ
		bF = bF - fZ
		goto cx
	}
cz:
	dN = 0
cA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f0 = dN + ck
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if kc == fY {
		f2 = f0
		goto cB
	}
	f1 = dN + 1
	if bF != f1 {
		dN = f1
		goto cA
	}
cC:
	f2 = 0
cB:
	dO = f2
	goto cu
cy:
	if bF == 0 {
		goto cC
	}
	goto cz
cv:
	f3 = dO - aj
	goto cw
T:
	m.StepsLeft = d - 1
	Fn9118(m, cm, co, cl, ag, 137, cn)
	a = m.M
	d = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		l = c
		n = cl
		o = cm
		p = cn
		q = co
		r = aE
		s = ag
		t = av
		u = af
		v = aF
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 3
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	f4 = c + 188
	f5 = c + 192
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6
	f7 = f4
	f8 = f5
	f9 = f6
	goto W
Y:
	cp = ga
	goto Z
aa:
	if cp != 0 {
		gt = cp
		gu = dP
		cu = bG
		gv = dQ
		gw = aE
		gx = ag
		gy = av
		gz = aF
		goto af
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 18097944
	gc = c + 28
	ki = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = ki + 1
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ge - dR
	gf = *(*int32)(unsafe.Add(a, uint32(c+172)))
	gg = dR - gf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh - dR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gb
	gi = bG - gf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ge - bG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gi
	kj = *(*int32)(unsafe.Add(a, uint32(c)))
	pL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pP
	cq = b - -64
	bH = b + 56
	bI = kj
	bJ = gd
	bK = b + 40
	cr = gh
	bL = b + 48
	bM = b + 32
	goto ab
ac:
	dS = 0
	kl = m.G1
	if kl == 2 {
		goto cD
	}
	cs = bI
	dT = bJ
	dU = cq
	dV = bH
	dW = bL
	dX = bK
	dY = bM
	gj = dS
	dZ = 16
cE:
	kz = m.G1
	if kz == 2 {
		goto cF
	}
	gk = dS
cG:
	kG = m.G1
	if kG == 0 {
		goto cH
	}
	aG = gj
	gm = dS
cI:
	kH = m.G1
	if kH == 0 {
		goto cJ
	}
cK:
	kJ = m.G1
	gq = 0
	if base.B2i32(kJ == gq)|base.B2i32(gk == gq) != 0 {
		goto cL
	}
	gr = aG
cM:
	ak = gr
cN:
	kM = m.G1
	if kM == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kX = m.G1
	if kX == 1 {
		l = c
		n = cq
		o = bH
		p = bI
		q = bJ
		r = bK
		s = cr
		t = bL
		u = af
		v = bM
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 4
		goto a
	}
	d1 = gs
	goto ad
cD:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 36
	kp = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(ao)))
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	kw = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	kx = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cs = kq
	dT = ky
	dU = ks
	dV = kt
	dW = ku
	dX = kv
	dY = kw
	gj = kx
	dZ = kr
	goto cE
cP:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = 0
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dX
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = dY
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = aG
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 36
	gs = 0
	goto k
cF:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	gk = kF
	goto cG
cH:
	gl = *(*int32)(unsafe.Add(a, uint32(cs)))
	aG = gl
	gm = base.B2i32(gl == 0)
	goto cI
cJ:
	if gm != 0 {
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	gn = kI - d0
	gp = aG + d0
	ct = (-12 - gp) & 3
	if uint32(gn) < uint32(ct) {
		goto l
	}
	if !(uint32(gn-ct) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aG+8))) = ct + d0 + 48
		ak = ct + (gp + 12)
		goto cN
	}
l:
	goto cK
cL:
	m.StepsLeft = d - 1
	kK = Fn9069(m, cs, 48, 4)
	a = m.M
	d = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto cP
	}
	gr = kK
	goto cM
cO:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dT
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(dZ)
	kN = 151
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(kN)
	pQ = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = pU
	gs = ak
	goto k
ag:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 18097944
	gA = c + 28
	k0 = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = 1
	gC = k0 + gB
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(c+192)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD - d3
	gE = *(*int32)(unsafe.Add(a, uint32(c+172)))
	gF = d3 - gE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gG - d3
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	gH = cu - gE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gD - cu
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gH
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c+477))))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	pV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pZ
	if gI == gB {
		goto cQ
	}
	gJ = d2
cR:
	if gI == 255 {
		goto cS
	}
	gK = gJ
cT:
	cv = k1
	cw = gK
	cx = b + 104
	cy = gC
	cz = b + 88
	d4 = gG
	cA = b + 96
	cB = b + 72
	cC = b + 80
	goto ah
cQ:
	gJ = 18
	goto cR
cS:
	gK = 32
	goto cT
ai:
	d5 = 0
	k3 = m.G1
	if k3 == 2 {
		goto cU
	}
	cD = cv
	d6 = cy
	d7 = cw
	d8 = cx
	d9 = cA
	ea = cz
	eb = cC
	ec = cB
	gL = d5
cV:
	lh = m.G1
	if lh == 2 {
		goto cW
	}
	gM = d5
cX:
	lo = m.G1
	if lo == 0 {
		goto cY
	}
	aH = gL
	gO = d5
cZ:
	lp = m.G1
	if lp == 0 {
		goto c0
	}
c1:
	lr = m.G1
	gR = 0
	if base.B2i32(lr == gR)|base.B2i32(gM == gR) != 0 {
		goto c2
	}
	gS = aH
c3:
	al = gS
c4:
	lu = m.G1
	if lu == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lF = m.G1
	if lF == 1 {
		l = c
		n = cv
		o = cw
		p = cx
		q = cy
		r = cz
		s = d4
		t = cA
		u = cB
		v = cC
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 5
		goto a
	}
	gU = gT
	goto aj
cU:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 36
	k7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	k9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	la = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	le = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	lg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cD = k8
	d6 = lg
	d7 = k9
	d8 = la
	d9 = lb
	ea = lc
	eb = ld
	ec = le
	gL = lf
	goto cV
c6:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = 0
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = eb
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = ec
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = aH
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 36
	gT = 0
	goto m
cW:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	gM = ln
	goto cX
cY:
	gN = *(*int32)(unsafe.Add(a, uint32(cD)))
	aH = gN
	gO = base.B2i32(gN == 0)
	goto cZ
c0:
	if gO != 0 {
		goto n
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	gP = lq - ed
	gQ = aH + ed
	cE = (-12 - gQ) & 3
	if uint32(gP) < uint32(cE) {
		goto n
	}
	if !(uint32(gP-cE) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aH+8))) = cE + ed + 48
		al = cE + (gQ + 12)
		goto c4
	}
n:
	goto c1
c2:
	m.StepsLeft = d - 1
	ls = Fn9069(m, cD, 48, 4)
	a = m.M
	d = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		goto c6
	}
	gS = ls
	goto c3
c5:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = d6
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(d7)
	lv = 142
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(lv)
	p0 = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(al)+40)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = p4
	gT = al
	goto m
ak:
	lH = *(*int32)(unsafe.Add(a, uint32(c+172)))
	lI = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = cF - (lH + lI)
	a8 = bN
	a9 = ee
	aC = ef
	ba = eg
	bb = eh
	bc = cF
	bd = ei
	be = ej
	bf = ek
	bg = R
	bh = e
	bi = S
	bj = L
	bk = N
	bl = O
	bm = P
	bn = f
	bo = g
	goto b
am:
	gW = el + 1
	cK = gW & 65535
	aJ = gW
	goto an
ao:
	m.StepsLeft = d - 1
	lL = Fn9334(m, c, cK)
	a = m.M
	d = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		l = c
		n = cK
		o = cG
		p = cH
		q = cI
		r = aI
		s = cJ
		t = am
		u = aJ
		v = k
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 6
		goto a
	}
	cL = lL
	goto ap
aq:
	if cL != 0 {
		aa = cL
		cR = cG
		hb = cH
		ah = cI
		i = cJ
		goto au
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c+172)))
	gX = *(*int32)(unsafe.Add(a, uint32(c+192)))
	gY = *(*int32)(unsafe.Add(a, uint32(c+188)))
	gZ = c + 28
	lP = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = lP + 1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	g1 = gX - gY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gY - lO
	lQ = *(*int32)(unsafe.Add(a, uint32(c)))
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p5
	cM = b + 8
	cN = g1
	bO = lQ
	bP = g0
	cO = gX
	goto ar
as:
	bQ = 0
	lS = m.G1
	if lS == 2 {
		goto c7
	}
	cP = bO
	em = bP
	en = cM
	eo = bQ
	g2 = bQ
	ep = bQ
c8:
	l6 = m.G1
	if l6 == 2 {
		goto c9
	}
	g3 = bQ
da:
	md = m.G1
	if md == 0 {
		goto db
	}
	aK = g2
	g5 = bQ
dc:
	me = m.G1
	if me == 0 {
		goto dd
	}
de:
	mg = m.G1
	g8 = 0
	if base.B2i32(mg == g8)|base.B2i32(g3 == g8) != 0 {
		goto df
	}
	g9 = aK
dg:
	aL = g9
dh:
	mj = m.G1
	if mj == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	mu = m.G1
	if mu == 1 {
		l = c
		n = cM
		o = cN
		p = bO
		q = bP
		r = aI
		s = cO
		t = am
		u = aJ
		v = k
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 7
		goto a
	}
	er = ha
	goto at
c7:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 24
	lW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(bs)))
	lY = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	l3 = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	l4 = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	cP = lX
	em = l5
	en = lZ
	eo = l3
	g2 = l4
	ep = lY
	goto c8
dj:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cP
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = aK
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 24
	ha = 0
	goto o
c9:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	g3 = mc
	goto da
db:
	g4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	aK = g4
	g5 = base.B2i32(g4 == 0)
	goto dc
dd:
	if g5 != 0 {
		goto p
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	g6 = mf - eq
	g7 = aK + eq
	cQ = (-12 - g7) & 3
	if uint32(g6) < uint32(cQ) {
		goto p
	}
	if !(uint32(g6-cQ) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aK+8))) = cQ + eq + 20
		aL = cQ + (g7 + 12)
		goto dh
	}
p:
	goto de
df:
	m.StepsLeft = d - 1
	mh = Fn9069(m, cP, 20, 4)
	a = m.M
	d = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto dj
	}
	g9 = mh
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = em
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(ep)
	mk = 51
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(mk)
	p6 = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = p6
	ha = aL
	goto o
av:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	cS = base.B2i32(mx != 142)
	goto aw
ax:
	if cS != 0 {
		J = cR
		ez = cS
		V = ah
		eA = aI
		T = am
		c1 = aJ
		eB = R
		eC = S
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c+196)))
	hc = mz - 1
	switch hc {
	case 0, 4:
	default:
		J = cR
		ez = hc
		V = ah
		eA = aI
		T = am
		c1 = aJ
		eB = R
		eC = S
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if hd == 0 {
		goto q
	}
	if hd == 18089760 {
		es = 4
		goto r
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if mA != 18089772 {
		goto q
	}
	es = 8
r:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	he = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i9 = 32
	hf = c + 172
	mC = *(*int32)(unsafe.Add(a, uint32(hf)))
	ja = base.I64_extend_i32_u(mB-he)<<(uint(i9)%64) | base.I64_extend_i32_u(he-mC)
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = ja
	et = aa + 2
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	eu = mD | es
	*(*uint16)(unsafe.Add(a, uint32(et))) = uint16(eu)
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	mE = *(*int32)(unsafe.Add(a, uint32(c+204)))
	hh = *(*int32)(unsafe.Add(a, uint32(c+200)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = ja
	hi = aa + 32
	hj = mE - hh
	*(*int64)(unsafe.Add(a, uint32(hi))) = base.I64_extend_i32_u(hh-hg) | base.I64_extend_i32_u(hj)<<(uint(i9)%64)
	hk = base.B2i32(am != 96)
	if hk == 0 {
		goto dk
	}
	hm = hk
dl:
	cT = base.B2i32(k != 2)
	ev = hm
	aM = eu
	aN = hg
	aO = hj
	aP = hi
	goto ay
q:
	es = 0
	goto r
dk:
	mF = 151
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(mF)
	hl = eu & 65533
	*(*uint16)(unsafe.Add(a, uint32(et))) = uint16(hl)
	hm = hl
	goto dl
az:
	if cT != 0 {
		ew = cT
		bR = ev
		bS = am
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mH = base.B2i32(cU == 0)
	if cU == 0 {
		ew = mH
		bR = cU
		bS = am
		goto e
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = mI
	cW = cU
	cX = aa + 40
	goto aA
aB:
	m.StepsLeft = d - 1
	Fn9379(m, cV, cX, cW)
	a = m.M
	d = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		l = c
		n = aa
		o = cV
		p = cW
		q = ah
		r = aM
		s = i
		t = cX
		u = aN
		v = k
		w = aO
		x = e
		y = aP
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 8
		goto a
	}
	goto aC
aD:
	mM = *(*int32)(unsafe.Add(a, uint32(c+196)))
	cY = base.B2i32(mM != 5)
	goto aE
aF:
	if cY != 0 {
		ho = cY
		goto aJ
	}
	hn = c + 44
	*(*int32)(unsafe.Add(a, uint32(hn))) = 2
	cZ = hn
	goto aG
aH:
	m.StepsLeft = d - 1
	Fn9258(m, c)
	a = m.M
	d = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		l = c
		n = aa
		o = cZ
		p = bR
		q = ah
		r = aM
		s = i
		t = bS
		u = aN
		v = k
		w = aO
		x = e
		y = aP
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 9
		goto a
	}
	goto aI
aK:
	mS = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto dm
	}
	ey = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ey != 0 {
		goto do
	}
	hu = i
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hu
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p8
	bU = c + 4
	bV = b + 24
	bW = c + 276
	bX = ah - mS
	goto aL
dm:
	hp = 0
	c0 = ah
	bT = i
dq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(bT) < 8 {
		goto dr
	}
	hq = 8
	p7 = *(*int64)(unsafe.Add(a, uint32(c0)))
	jb = p7 ^ base.I64_extend_i32_u(hp)*72340172838076673
	jc = -9187201950435737472
	if (72340172838076672-jb|jb)&jc == jc {
		c0 = c0 + hq
		bT = bT - hq
		goto dq
	}
ds:
	ex = 0
dt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hr = ex + c0
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if mT == hp {
		ht = hr
		goto du
	}
	hs = ex + 1
	if bT != hs {
		ex = hs
		goto dt
	}
dv:
	ht = 0
du:
	ey = ht
	goto dn
dr:
	if bT == 0 {
		goto dv
	}
	goto ds
do:
	hu = ey - ah
	goto dp
aM:
	m.StepsLeft = d - 1
	Fn9118(m, bU, bW, bX, i, 137, bV)
	a = m.M
	d = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		l = c
		n = aa
		o = bU
		p = bV
		q = bW
		r = aM
		s = i
		t = bX
		u = aN
		v = k
		w = aO
		x = e
		y = aP
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 10
		goto a
	}
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(c+188))) = mX
	a8 = aa
	a9 = bU
	aC = bV
	ba = bW
	bb = aM
	bc = i
	bd = bX
	be = aN
	bf = k
	bg = aO
	bh = e
	bi = aP
	bj = L
	bk = N
	bl = O
	bm = P
	bn = f
	bo = g
	goto b
aP:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jd
	ai = c + 196
	W = c1 & 65535
	X = base.B2i32(k != 2)
	U = c + 156
	Y = c + 486
	Q = b + 128
	goto aQ
aS:
	bZ = hv
	goto aT
aU:
	hw = mZ
	goto aV
aW:
	if X != 0 {
		eE = bZ
		c5 = bY
		b2 = bu
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hy = base.B2i32(hx == 0)
	if hx == 0 {
		eE = hy
		c5 = bY
		b2 = bu
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == -1 {
		fo = c
		fp = Z
		fq = J
		fr = ai
		fs = V
		ft = hy
		fu = i
		fv = T
		fw = W
		fx = k
		fy = X
		fz = e
		fA = b0
		fB = h
		fC = U
		fD = Y
		fE = bu
		fF = Q
		fG = f
		fH = g
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hz = 0
	eD = base.B2i32(c2&31 == hz)
	if eD != hz {
		b1 = b + 120
		c3 = b0
		c4 = eD
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2 + 4
	hA = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hA
	b5 = hA
	as = c2
	ad = b0
	ab = eD
	goto c
aY:
	m.StepsLeft = d - 1
	Fn9143(m, U, b1, Z)
	a = m.M
	d = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		l = c
		n = Z
		o = J
		p = ai
		q = V
		r = b1
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = c3
		z = h
		A = U
		B = Y
		C = c4
		D = Q
		E = f
		F = g
		G = 11
		goto a
	}
	goto aZ
a0:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	b3 = base.B2i32(m6 != 1)
	goto a1
a2:
	hB = m7
	goto a3
a4:
	m.StepsLeft = d - 1
	m9 = Fn9380(m, c, Z, Q)
	a = m.M
	d = m.StepsLeft
	na = m.G1
	if na == 1 {
		l = c
		n = Z
		o = J
		p = ai
		q = V
		r = b3
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = c5
		z = h
		A = U
		B = Y
		C = b2
		D = Q
		E = f
		F = g
		G = 12
		goto a
	}
	c6 = m9
	goto a5
a6:
	hC = base.B2i32(c6 != 2)
	if c6 != 2 {
		c7 = hC
		goto h
	}
	nc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(nc)
	hD = hC
	goto a7
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b4 == -1 {
		fo = c
		fp = Z
		fq = J
		fr = ai
		fs = V
		ft = c7
		fu = i
		fv = T
		fw = W
		fx = k
		fy = X
		fz = e
		fA = b4
		fB = h
		fC = U
		fD = Y
		fE = b2
		fF = Q
		fG = f
		fH = g
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hE = 0
	eF = base.B2i32(c8&31 == hE)
	if eF != hE {
		c9 = b + 120
		eG = b4
		eH = eF
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8 + 4
	hF = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hF
	b5 = hF
	as = c8
	ad = b4
	ab = eF
	goto c
ba:
	m.StepsLeft = d - 1
	Fn9143(m, U, c9, Z)
	a = m.M
	d = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		l = c
		n = Z
		o = J
		p = ai
		q = V
		r = c9
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = eG
		z = h
		A = U
		B = Y
		C = eH
		D = Q
		E = f
		F = g
		G = 13
		goto a
	}
	goto bb
bc:
	nh = *(*int32)(unsafe.Add(a, uint32(ai)))
	bv = nh - 1
	goto bd
be:
	switch bv {
	case 0:
		hI = bv
		goto bo
	default:
	case 4:
		hG = bv
		goto bi
	}
	goto bf
bg:
	m.StepsLeft = d - 1
	nk = Fn9334(m, c, W)
	a = m.M
	d = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		l = c
		n = bv
		o = J
		p = ai
		q = V
		r = as
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 14
		goto a
	}
	eI = nk
	goto bh
bj:
	hH = c + 44
	*(*int32)(unsafe.Add(a, uint32(hH))) = 2
	da = hH
	goto bk
bl:
	m.StepsLeft = d - 1
	Fn9258(m, c)
	a = m.M
	d = m.StepsLeft
	np = m.G1
	if np == 1 {
		l = c
		n = da
		o = J
		p = ai
		q = V
		r = as
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 15
		goto a
	}
	goto bm
bp:
	ns = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto dw
	}
	eK = 0
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if eK != 0 {
		goto dy
	}
	hO = i
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hO
	qa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qa
	dc = V - ns
	dd = c + 276
	de = c + 4
	df = b + 16
	goto bq
dw:
	hJ = 0
	db = V
	b6 = i
dA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(b6) < 8 {
		goto dB
	}
	hK = 8
	p9 = *(*int64)(unsafe.Add(a, uint32(db)))
	je = p9 ^ base.I64_extend_i32_u(hJ)*72340172838076673
	jf = -9187201950435737472
	if (72340172838076672-je|je)&jf == jf {
		db = db + hK
		b6 = b6 - hK
		goto dA
	}
dC:
	eJ = 0
dD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hL = eJ + db
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	if nt == hJ {
		hN = hL
		goto dE
	}
	hM = eJ + 1
	if b6 != hM {
		eJ = hM
		goto dD
	}
dF:
	hN = 0
dE:
	eK = hN
	goto dx
dB:
	if b6 == 0 {
		goto dF
	}
	goto dC
dy:
	hO = eK - V
	goto dz
br:
	m.StepsLeft = d - 1
	Fn9118(m, de, dd, dc, i, 137, df)
	a = m.M
	d = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		l = c
		n = dc
		o = J
		p = dd
		q = de
		r = df
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 16
		goto a
	}
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	hP = c + 188
	hQ = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	hR = hP
	hS = hQ
	goto bu
bv:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hW = base.B2i32(ny != 0)
	hX = hW & base.B2i32(k == 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(hX)
	dg = base.B2i32(T != 96)
	aQ = hX
	eL = hW
	goto bw
bx:
	if dg != 0 {
		hY = dg
		hZ = eL
		goto bC
	}
	dh = b + 152
	b7 = b + 120
	goto by
bz:
	m.StepsLeft = d - 1
	nB = Fn9335(m, c, dh, b7, h, aQ)
	a = m.M
	d = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		l = c
		n = dh
		o = J
		p = aQ
		q = b7
		r = bw
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 17
		goto a
	}
	eM = nB
	goto bA
bD:
	di = b + 152
	dj = b + 120
	goto bE
bF:
	m.StepsLeft = d - 1
	nG = Fn9381(m, c, di, dj, h, aQ)
	a = m.M
	d = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		l = c
		n = di
		o = J
		p = aQ
		q = dj
		r = bw
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 18
		goto a
	}
	dk = nG
	goto bG
bH:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if nJ == 1 {
		goto dG
	}
dH:
	h1 = dk + 8
	nM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	h3 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	h4 = h2 - h3
	*(*int64)(unsafe.Add(a, uint32(h1))) = base.I64_extend_i32_u(nM-h2)<<32 | base.I64_extend_i32_u(h4)
	h5 = h4
	h6 = h1
	h7 = h3
	goto bI
dG:
	h0 = dk + 2
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	nL = nK & 65489
	*(*uint16)(unsafe.Add(a, uint32(h0))) = uint16(nL)
	goto dH
bJ:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+133)))
	b8 = base.B2i32(nO != 1)
	goto bK
bL:
	if b8 != 0 {
		aT = dl
		aU = b8
		aV = bw
		aW = dm
		aX = T
		aY = W
		aZ = k
		a0 = X
		a1 = e
		a2 = ad
		a3 = U
		a4 = Y
		a5 = ab
		a6 = f
		a7 = g
		goto d
	}
	eN = ac + 24
	nQ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if nQ == 0 {
		aT = dl
		aU = b8
		aV = bw
		aW = dm
		aX = T
		aY = W
		aZ = k
		a0 = X
		a1 = e
		a2 = eN
		a3 = U
		a4 = Y
		a5 = ab
		a6 = f
		a7 = g
		goto d
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eO = 0
	h9 = 1
	ia = eO
	ib = h9
	ic = eO
	id = eO
	at = ac + 28
	ie = h9
	aw = eN
	ax = nR
	ay = c + 486
	az = c + 172
	aA = c + 336
	goto bM
bO:
	nT = *(*int32)(unsafe.Add(a, uint32(at)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aB+nT)))
	if eQ == 0 {
		du = eQ
		ce = au
		dv = bx
		dw = aB
		dx = aR
		dy = eP
		cf = by
		dz = dn
		dA = aS
		goto cc
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ae = eQ
	b9 = base.B2i32(by&nU&1 == 0)
	goto bP
bQ:
	ih = nV
	goto bR
bS:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(j == 19) != 0 {
		goto dI
	}
	eR = b9
dJ:
	nZ = m.G1
	if nZ != 0 {
		goto dK
	}
	ii = base.B2i32(eR != 2)
dL:
	ij = eR
	ca = ii
	goto bT
dI:
	m.StepsLeft = d - 1
	nX = Fn9380(m, c, ae, Q)
	a = m.M
	d = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		l = c
		n = ac
		o = J
		p = ae
		q = au
		r = bx
		s = aB
		t = aR
		u = b9
		v = at
		w = by
		x = dn
		y = aw
		z = h
		A = ax
		B = ay
		C = az
		D = Q
		E = aA
		F = aS
		G = 19
		goto a
	}
	eR = nX
	goto dJ
dK:
	ii = by
	goto dL
bU:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bz = ik
	cb = base.B2i32(ik != 142)
	goto bV
bW:
	if cb != 0 {
		eU = bx
		eV = cb
		eW = aS
		goto i
	}
	do = base.B2i32(bx&1 == 0)
	goto bX
bY:
	if do != 0 {
		eS = do
		eT = cb
		goto b2
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = n3
	dq = ae + 40
	goto bZ
b0:
	m.StepsLeft = d - 1
	Fn9379(m, dp, dq, ax)
	a = m.M
	d = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		l = c
		n = ac
		o = J
		p = ae
		q = au
		r = dp
		s = aB
		t = aR
		u = bz
		v = at
		w = ca
		x = dq
		y = aw
		z = h
		A = ax
		B = ay
		C = az
		D = Q
		E = aA
		F = aS
		G = 20
		goto a
	}
	goto b1
b3:
	n7 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	if n7 != 0 {
		eU = eS
		eV = eT
		eW = aS
		goto i
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	n9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	oa = *(*int32)(unsafe.Add(a, uint32(az)))
	ob = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	dr = oa + ob
	cc = n8
	cd = n9
	goto b4
b5:
	m.StepsLeft = d - 1
	od = Fn9210(m, dr, 92, cc, cd)
	a = m.M
	d = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		l = c
		n = ac
		o = J
		p = ae
		q = au
		r = dr
		s = aB
		t = aR
		u = bz
		v = at
		w = ca
		x = cc
		y = aw
		z = h
		A = ax
		B = ay
		C = az
		D = Q
		E = aA
		F = cd
		G = 21
		goto a
	}
	ds = od
	goto b6
b8:
	il = au << 2
	oh = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(il+oh))) = ae
	im = au + 1
	in = il
	goto b9
ca:
	ip = base.B2i32(bz == 142)
	iq = aB + 4
	dt = aR + 1
	ir = *(*int32)(unsafe.Add(a, uint32(aw)))
	is = base.B2i32(uint32(dt) < uint32(ir))
	if uint32(dt) < uint32(ir) {
		ig = is
		au = eX
		bx = ip
		aB = iq
		aR = dt
		eP = bz
		by = ca
		dn = eY
		aS = eZ
		goto bN
	}
	it = is
	iu = ip
	iv = iq
	iw = dt
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(ac+24))) = ce
	if cf&1 != 0 {
		aT = du
		aU = ce
		aV = dv
		aW = dw
		aX = dx
		aY = dy
		aZ = at
		a0 = cf
		a1 = dz
		a2 = aw
		a3 = ax
		a4 = ay
		a5 = az
		a6 = aA
		a7 = dA
		goto d
	}
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ok != 86 {
		aT = du
		aU = ce
		aV = dv
		aW = dw
		aX = dx
		aY = dy
		aZ = at
		a0 = cf
		a1 = dz
		a2 = aw
		a3 = ax
		a4 = ay
		a5 = az
		a6 = aA
		a7 = dA
		goto d
	}
	e0 = ac + 2
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	ix = ol & 65489
	*(*uint16)(unsafe.Add(a, uint32(e0))) = uint16(ix)
	iy = e0
	iz = ix
	goto ce
cf:
	if J == 0 {
		a8 = ac
		a9 = J
		aC = aT
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = Q
		bn = a6
		bo = a7
		goto b
	}
	on = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if on != 86 {
		a8 = ac
		a9 = J
		aC = aT
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = Q
		bn = a6
		bo = a7
		goto b
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(J))) = oo
	goto cg
ch:
	oq = *(*int32)(unsafe.Add(a, uint32(c+112)))
	dB = oq
	iA = aC
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	or = *(*int32)(unsafe.Add(a, uint32(dB)))
	if or != 3 {
		dD = iA
		goto s
	}
	dC = dB + 24
	os = *(*int32)(unsafe.Add(a, uint32(dC)))
	if os != b+164 {
		dD = dC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = dC
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	if e1 != 0 {
		dB = e1
		iA = dD
		goto dM
	}
	ot = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ot
	qb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(h))) = qb
	iB = e1
	iC = dD
	goto ci
cj:
	m.G0 = b + 192
	m.StepsLeft = d
	return e2
cl:
	iW = 0
	ow = m.G1
	if ow == 2 {
		goto dN
	}
	iX = iW
dO:
	oD = m.G1
	if oD == 2 {
		goto dP
	}
	iY = iW
dQ:
	oK = m.G1
	if oK == 0 {
		goto dR
	}
	fn = iX
dS:
	oM = m.G1
	iZ = 0
	if base.B2i32(oM == iZ)|base.B2i32(iY == iZ) != 0 {
		goto dT
	}
dU:
	oP = m.G1
	if oP == 0 {
		goto dV
	}
dW:
	o0 = m.G1
	if o0 == 1 {
		l = e3
		n = e4
		o = e5
		p = e6
		q = e7
		r = e8
		s = e9
		t = fa
		u = fb
		v = fc
		w = fd
		x = fe
		y = ff
		z = fg
		A = fh
		B = fi
		C = fj
		D = fk
		E = fl
		F = fm
		G = 22
		goto a
	}
	goto cm
dN:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	iX = oC
	goto dO
dX:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = 0
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	i0 = 4
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + i0
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = fn
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + i0
	goto dW
dP:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	iY = oJ
	goto dQ
dR:
	oL = m.G0
	bA = oL - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 19675
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 16905949
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(bA))) = 16934290
	fn = bA
	goto dS
dT:
	m.StepsLeft = d - 1
	oN = Fn9710(m, 18698112, 17008085, fn)
	a = m.M
	d = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		goto dX
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	i1 = 0
	o3 = m.G1
	if o3 == 2 {
		goto dY
	}
	i2 = i1
dZ:
	pa = m.G1
	if pa == 2 {
		goto d0
	}
	i3 = i1
d1:
	ph = m.G1
	if ph == 0 {
		goto d2
	}
	fI = i2
d3:
	pj = m.G1
	i4 = 0
	if base.B2i32(pj == i4)|base.B2i32(i3 == i4) != 0 {
		goto d4
	}
d5:
	pm = m.G1
	if pm == 0 {
		goto d6
	}
d7:
	px = m.G1
	if px == 1 {
		l = fo
		n = fp
		o = fq
		p = fr
		q = fs
		r = ft
		s = fu
		t = fv
		u = fw
		v = fx
		w = fy
		x = fz
		y = fA
		z = fB
		A = fC
		B = fD
		C = fE
		D = fF
		E = fG
		F = fH
		G = 23
		goto a
	}
	goto cp
dY:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 4
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	i2 = o9
	goto dZ
d8:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	i6 = 4
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + i6
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = fI
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + i6
	goto d7
d0:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	i3 = pg
	goto d1
d2:
	pi = *(*int32)(unsafe.Add(a, _consts[93]))
	fI = pi
	goto d3
d4:
	i5 = 1
	m.StepsLeft = d - 1
	pk = Fn9715(m, 16999327, 33, i5, fI)
	a = m.M
	d = m.StepsLeft
	pl = m.G1
	if pl == i5 {
		goto d8
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, i3, i4, i5, i6, i7, S, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, b, U, H, V int32
	var fY, fZ, f0, aj, bW, aP, ak, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, jt, ju, jv, jw, jx, jy, jz, e, jA, jB, aQ, f1, ai, d, eo int32
	var jC, jD, f2, jE, jF, jG, jH, f3, aR, f4, jI, ep, jJ, f5, f6, cT int32
	var eq, er, es, jK, jL, jM, bX, bY, bZ, b0, jN, f7, jO, jP, f8, cU int32
	var cV, cW, jQ, cX, jR, et, jS, jT, cY, jU, jV, jW, jX, cZ, c0, c1 int32
	var c2, jY, jZ, eu, c3, aD, aE, j0, j1, ax, j2, ev, j3, j4, j5, j6 int32
	var j7, f9, j8, j9, bf, ga, ka, kb, kc, kd, ke, kf, kg, gb, kh, b1 int32
	var gc, ki, gd, kj, ew, kk, ge, kl, km, gf, kn, gg, ko, kp, gh, ex int32
	var kq, kr, ks, kt, ku, kv, kw, gi, kx, ky, kz, ey, kA, c4, kB, ez int32
	var kC, kD, b2, c5, kE, gj, kF, kG, kH, eA, kI, gk, kJ, kK, gl, gm int32
	var kL, gn, kM, c6, b3, c7, b4, kN, b5, kO, kP, kQ, kR, kS, bg, kT int32
	var kU, kV, kW, kX, kY, c8, eB, eC, eD, gp, eE, kZ, k0, k1, k2, k3 int32
	var k4, k5, gq, k6, gr, aS, gs, k7, k8, eF, gt, gu, c9, k9, gv, la int32
	var lb, gw, aT, lc, ld, le, lf, lg, lh, li, lj, bh, lk, ll, lm, gx int32
	var ln, eG, lo, da, b6, b7, b8, lp, db, lq, lr, ls, gy, bi, b9, dc int32
	var aK, lt, lu, lv, aL, lw, eH, eI, gz, eJ, gA, gB, ca, cb, dd, lx int32
	var ly, lz, av, bj, cc, cd, ce, lA, gC, lB, lC, gD, de, df, aF, dg int32
	var aG, aH, lD, lE, lF, gE, lG, gF, lH, dh, bk, cf, lI, cg, lJ, lK int32
	var lL, lM, lN, bl, lO, lP, lQ, lR, lS, lT, di, eK, eL, eM, gG, eN int32
	var lU, lV, lW, lX, lY, lZ, l4, gH, l5, gI, aU, gJ, l6, l7, eO, gK int32
	var gL, dj, l8, gM, l9, ma, gN, aV, mb, mc, md, me, mf, mg, mh, mi int32
	var bm, mj, mk, ml, gO, mm, ch, mn, mo, mp, aW, mq, eP, eQ, gP, eR int32
	var gQ, gR, dk, dl, eS, mr, ms, dm, dn, do, dp, dq, dr, ds, mt, gS int32
	var dt, eT, du, dv, eU, dw, dx, mu, gT, mv, dy, E, mw, gU, gV, B int32
	var C, F, G, I, J, K, L, N, aM, D, dz, eV, at, ap, P, Q int32
	var R, mx, my, mz, mA, au, mB, eW, mC, mD, mE, mF, mG, gW, mH, mI int32
	var bn, gX, mJ, mK, mL, mM, mN, mO, mP, gY, mQ, ci, gZ, mR, g0, mS int32
	var eX, mT, g1, mU, mV, g2, mW, g3, mX, mY, g4, eY, mZ, m0, m1, m2 int32
	var m3, m4, m5, g5, m6, m7, m8, eZ, m9, dA, na, nb, g6, e0, nc, nd int32
	var cj, ck, dB, ne, nf, ng, O, dC, dD, nh, g7, aN, bo, ni, nj, nk int32
	var nl, ar, nm, nn, no, cl, dE, np, nq, nr, cm, e1, g8, e2, g9, cn int32
	var dF, dG, ns, nt, nu, e3, e4, e5, aX, nv, ha, hb, nw, nx, ao, ny int32
	var hc, co, cp, nz, nA, nB, nC, cq, cr, nD, nE, nF, hd, he, nG, nH int32
	var cs, hf, nI, e6, nJ, e7, hg, hh, hi, hj, hk, e8, e9, ct, nK, nL int32
	var nM, cu, cv, nN, nO, nP, hl, cw, fa, fb, nQ, hm, hn, ho, hp, fc int32
	var fd, nR, hq, nS, dH, dI, nT, nU, nV, dJ, nW, nX, hr, nY, hs, nZ int32
	var cx, dK, cy, cz, cA, cB, cC, n0, ht, fe, n1, n2, n3, n4, n5, aI int32
	var n6, n7, n8, n9, oa, ob, oc, od, oe, dL, ff, fg, fh, fi, fj, fk int32
	var fl, hu, of, og, oh, oi, oj, ok, ol, hv, om, hw, aY, hx, on, oo int32
	var fm, hy, hz, dM, op, hA, oq, or, hB, ay, os, ot, ou, ov, ow, ox int32
	var oy, oz, aJ, oA, oB, oC, hC, oD, fn, oE, dN, dO, dP, dQ, dR, dS int32
	var dT, oF, oG, oH, oI, oJ, hD, cD, W, aZ, as, al, am, an, oK, dU int32
	var oL, hE, oM, oN, fo, oO, dV, oP, oQ, oR, dW, dX, oS, oT, hF, fp int32
	var oU, oV, az, oW, fq, oX, oY, oZ, o0, o1, hG, o2, o3, bp, hH, o4 int32
	var o5, o6, o7, o8, o9, pa, hI, pb, cE, hJ, pc, hK, pd, fr, pe, hL int32
	var pf, pg, hM, ph, hN, pi, pj, hO, fs, pk, pl, pm, pn, po, pp, pq int32
	var hP, pr, ps, pt, ft, pu, dY, pv, fu, pw, px, cF, dZ, py, hQ, pz int32
	var pA, pB, fv, pC, hR, pD, pE, pF, pG, hS, pH, d0, cG, cH, pI, cI int32
	var pJ, pK, pL, pM, pN, bq, pO, pP, pQ, pR, pS, pT, d1, fw, fx, fy int32
	var hT, fz, pU, pV, pW, pX, pY, pZ, p0, hU, p1, hV, a0, hW, p2, p3 int32
	var fA, hX, hY, d2, p4, hZ, p5, p6, h0, a1, p7, p8, p9, qa, qb, qc int32
	var qd, qe, br, qf, qg, qh, h1, qi, fB, qj, cJ, cK, cL, qk, ql, qm int32
	var h2, cM, cN, bs, qn, qo, qp, aA, qq, d3, qr, qs, qt, d4, d5, qu int32
	var qv, fC, h3, qw, cO, fD, h4, fE, h5, d6, fF, fG, qx, qy, bt, cP int32
	var bu, bv, bw, bx, by, bz, qz, h6, h7, h8, d7, aq, d8, d9, bA, a2 int32
	var aO, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, qA, qB, cQ, cR int32
	var ea, qC, qD, qE, eb, fH, h9, ia, qF, ib, qG, ic, fI, qH, id, ie int32
	var qI, ig, ih, ii, ij, qJ, ik, qK, qL, qM, il, qN, ec, ed, fJ, im int32
	var qO, in, qP, ee, ef, eg, eh, ei, fK, fL, qQ, cS, qR, qS, qT, qU int32
	var qV, aB, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, ej, fM, fN, fO int32
	var fP, fQ, fR, io, fS, fT, q6, q7, q8, q9, ra, rb, rc, ip, rd, iq int32
	var be, ir, re, rf, fU, is, it, ek, rg, iu, rh, ri, iv, aw, rj, rk int32
	var rl, rm, rn, ro, rp, rq, aC, rr, rs, rt, iw, ru, fV, rv, rw, rx int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, ry, ix, rz, rA, rB, rC, rD, rE, rF, iy, rG, rH int32
	var rI, rJ, rK, rL, rM, iz, rN, rO, fW, rP, iA, iB, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, iC, rY, rZ, r0, r1, r2, r3, r4, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var r5, iX, r6, r7, r8, r9, sa, sb, sc, iY, sd, se, sf, sg, sh, si int32
	var sj, iZ, sk, sl, bV, fX, sm, i0, sn, so, sp, sq, sr, ss, st, su int32
	var i1, sv, sw, sx, sy, sz, sA, sB, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, sC, sD, sE int32
	var sF, sG, sH, T, sI, sJ, sK int32
	var el, sL, sM, i2, sN, em, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX int64
	var en, sY, sZ, s0, s1, s2, s3 int64
	_, _ = rQ, sn
	X = 0
	i3 = m.G1
	if i3 == 2 {
		goto G
	}
	b = l0
	U = l1
	H = l2
	V = l3
	fY = X
	fZ = X
	f0 = X
	aj = X
	bW = X
	aP = X
	ak = X
	Y = X
	Z = X
	aa = X
	ab = X
	ac = X
	ad = X
	ae = X
	af = X
	ag = X
	ah = X
H:
	jt = m.G1
	if jt == 2 {
		goto I
	}
	e = X
J:
	jA = m.G1
	if jA == 0 {
		goto K
	}
	ai = fY
	d = fZ
	eo = f0
L:
	jC = m.G1
	if jC == 0 {
		goto M
	}
	cT = ai
	eq = eo
	er = bW
	es = aP
N:
	jK = m.G1
	if jK == 0 {
		goto O
	}
	bX = cT
	bY = eq
	bZ = er
	b0 = es
P:
	jN = m.G1
	f7 = 0
	if base.B2i32(jN == f7)|base.B2i32(e == f7) != 0 {
		goto Q
	}
R:
	jP = m.G1
	if jP == 0 {
		eu = bX
		c3 = bY
		aD = bZ
		aE = b0
		goto n
	}
	f8 = bX
	cU = bY
	cV = bZ
	cW = b0
S:
	jQ = m.G1
	if jQ != 0 {
		goto T
	}
	cX = d + 96
U:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
	cY = cX
W:
	jU = m.G1
	if jU == 0 {
		goto X
	}
	cZ = cY
	c0 = cU
	c1 = cV
	c2 = cW
Y:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
aa:
	eu = cZ
	c3 = c0
	aD = c1
	aE = c2
n:
	j0 = m.G1
	if j0 == 0 {
		goto ab
	}
	ax = eu
ac:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	c4 = c3
ae:
	kB = m.G1
	if kB == 0 {
		goto af
	}
	b2 = ax
	c5 = c4
ag:
	kE = m.G1
	if b2 != 0 {
		goto ah
	}
	gj = 1
ai:
	if gj != 0 {
		goto aj
	}
	gk = b2
ak:
	kJ = m.G1
	if kJ == 0 {
		goto al
	}
	c6 = gk
	b3 = c5
	c7 = aD
	b4 = aE
am:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
	eG = c6
ao:
	lo = m.G1
	if lo == 0 {
		bi = eG
		b9 = b3
		dc = c7
		aK = b4
		goto o
	}
	da = eG
	b6 = b3
	b7 = c7
	b8 = b4
f:
	lp = m.G1
	if lp != 0 {
		goto ap
	}
	db = (V + 1) & 65535
aq:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	gy = db
as:
	bi = gy
	b9 = b6
	dc = b7
	aK = b8
o:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	aL = dc
au:
	lw = m.G1
	if lw == 0 {
		goto av
	}
	ca = H
	cb = bi
	dd = b9
aw:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
ay:
	lz = m.G1
	if lz == 0 {
		dm = ca
		dn = cb
		do = dd
		dp = aj
		dq = aL
		dr = aK
		ds = ak
		goto g
	}
	av = ca
	bj = cb
	cc = dd
	cd = aL
	ce = aK
b:
	lA = m.G1
	if lA == 0 {
		goto az
	}
	de = bj
	df = cc
	aF = aj
	dg = cd
	aG = ce
	aH = ak
aA:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
aC:
	lF = m.G1
	if lF == 0 {
		goto aD
	}
	dh = de
	bk = df
	cf = dg
aE:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
	ch = dh
aG:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
	aW = cf
aI:
	mq = m.G1
	if mq == 0 {
		goto aJ
	}
	dk = av
	dl = ch
	eS = bk
aK:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 12) != 0 {
		goto aL
	}
aM:
	dm = dk
	dn = dl
	do = eS
	dp = aF
	dq = aW
	dr = aG
	ds = aH
g:
	mt = m.G1
	if mt != 0 {
		goto aN
	}
	gS = 0
aO:
	dt = gS
	eT = dn
	du = do
	dv = dp
	eU = dq
	dw = dr
	dx = ds
p:
	mu = m.G1
	if mu == 0 {
		goto aP
	}
	dy = eT
	E = eU
aQ:
	mw = m.G1
	if mw == 0 {
		goto aR
	}
	gV = V
	B = du
	C = dw
	F = dx
	G = Z
	I = aa
	J = ab
	K = ac
	L = ad
	N = ae
aS:
	aM = U
	D = dt
	dz = gV
	eV = dy
	at = dv
	ap = Y
	P = af
	Q = ag
	R = ah
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 13) != 0 {
		goto aU
	}
aV:
	mz = m.G1
	if mz == 0 {
		goto aW
	}
	au = eV
aX:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	dA = dz
aZ:
	na = m.G1
	if na == 0 {
		goto a0
	}
	cj = aM
	ck = dA
	dB = au
a1:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	ng = m.G1
	if ng == 0 {
		d7 = cj
		aq = D
		d8 = ck
		d9 = dB
		bA = B
		a2 = at
		aO = C
		a3 = F
		a4 = ap
		a5 = G
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = P
		bc = Q
		bd = R
		goto h
	}
	O = cj
	dC = ck
	dD = dB
i:
	nh = m.G1
	if nh == 0 {
		goto a4
	}
	aN = dC
	bo = dD
a5:
	ni = m.G1
	if ni == 0 {
		goto a6
	}
a7:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
	ar = bo
a9:
	nm = m.G1
	if nm == 0 {
		goto ba
	}
	cl = aN
	dE = at
bb:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	nr = m.G1
	if nr == 0 {
		goto be
	}
	cn = cl
	dF = dE
	dG = ap
bf:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(e == 18) != 0 {
		goto bg
	}
bh:
	nu = m.G1
	if nu == 0 {
		bt = D
		cP = cn
		bu = ar
		bv = dF
		bw = dG
		bx = P
		by = Q
		bz = R
		goto c
	}
	e3 = cn
	e4 = ar
	e5 = dF
	aX = dG
bi:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(e == 19) != 0 {
		goto bj
	}
	ao = e4
bk:
	ny = m.G1
	if ny == 0 {
		goto bl
	}
	co = e3
	cp = e5
bm:
	nz = m.G1
	if nz == 0 {
		goto bn
	}
	cq = co
	cr = cp
bo:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 20) != 0 {
		goto bp
	}
bq:
	nF = m.G1
	if nF == 0 {
		cD = cq
		W = ao
		aZ = cr
		as = aX
		al = P
		am = Q
		an = R
		goto d
	}
	hd = cq
	he = cr
br:
	nG = m.G1
	if nG == 0 {
		goto bs
	}
	hi = hd
	hj = he
	hk = aX
bt:
	e8 = hi
	e9 = hj
	ct = hk
q:
	nK = m.G1
	if nK == 0 {
		goto bu
	}
	cu = e8
	cv = e9
bv:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(e == 21) != 0 {
		goto bw
	}
bx:
	nP = m.G1
	if nP == 0 {
		cD = cu
		W = ao
		aZ = cv
		as = ct
		al = P
		am = Q
		an = R
		goto d
	}
	hl = cu
	cw = ao
	fa = cv
	fb = ct
by:
	nQ = m.G1
	if nQ == 0 {
		goto bz
	}
	hn = hl
bA:
	ho = hn
	hp = cw
	fc = fa
	fd = fb
bB:
	nR = m.G1
	if nR == 0 {
		goto bC
	}
	dH = ho
	dI = hp
bD:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(e == 22) != 0 {
		goto bE
	}
bF:
	nV = m.G1
	if nV == 0 {
		goto bG
	}
	cx = dH
	dK = dI
	cy = fc
	cz = fd
	cA = P
	cB = Q
	cC = R
bH:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(e == 23) != 0 {
		goto bI
	}
	fn = dK
bJ:
	oE = m.G1
	if oE == 0 {
		cD = cx
		W = fn
		aZ = cy
		as = cz
		al = cA
		am = cB
		an = cC
		goto d
	}
	dN = cx
	dO = fn
	dP = cy
	dQ = cz
	dR = cA
	dS = cB
	dT = cC
bK:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 24) != 0 {
		goto bL
	}
bM:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(e == 25) != 0 {
		goto bN
	}
	hD = dO
bO:
	cD = dN
	W = hD
	aZ = dP
	as = dQ
	al = dR
	am = dS
	an = dT
d:
	oK = m.G1
	if oK != 0 {
		goto bP
	}
	dU = d + 96
bQ:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(e == 26) != 0 {
		goto bR
	}
	fo = dU
bS:
	oO = m.G1
	if oO != 0 {
		goto bT
	}
	dV = base.B2i32(fo == 0)
bU:
	oP = m.G1
	if oP == 0 {
		goto bV
	}
	dW = dV
	dX = aZ
bW:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(e == 27) != 0 {
		goto bX
	}
bY:
	hF = dW
	fp = dX
bZ:
	oU = m.G1
	if oU == 0 {
		goto b0
	}
	az = hF
b1:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(e == 28) != 0 {
		goto b2
	}
	dY = fp
b3:
	pv = m.G1
	if pv == 0 {
		goto b4
	}
	cF = az
	dZ = dY
b5:
	py = m.G1
	if cF != 0 {
		goto b6
	}
	hQ = 1
b7:
	if hQ != 0 {
		goto b8
	}
	hR = cF
b9:
	pD = m.G1
	if pD == 0 {
		goto ca
	}
	d0 = hR
	cG = dZ
	cH = as
cb:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(e == 30) != 0 {
		goto cc
	}
	fB = d0
cd:
	qj = m.G1
	if qj == 0 {
		cM = fB
		cN = cG
		bs = cH
		goto r
	}
	cJ = fB
	cK = cG
	cL = cH
j:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 31) != 0 {
		goto ce
	}
	h2 = cJ
cf:
	cM = h2
	cN = cK
	bs = cL
r:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 32) != 0 {
		goto cg
	}
	aA = W
ch:
	qq = m.G1
	if qq != 0 {
		goto ci
	}
	d3 = base.B2i32(D == 0)
cj:
	qr = m.G1
	if qr == 0 {
		goto ck
	}
	d4 = d3
	d5 = cN
cl:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(e == 33) != 0 {
		goto cm
	}
cn:
	fC = d4
	h3 = d5
co:
	qw = m.G1
	if qw == 0 {
		goto cp
	}
	d6 = fC
	fF = h3
	fG = bs
cq:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 34) != 0 {
		goto cr
	}
cs:
	bt = D
	cP = d6
	bu = aA
	bv = fF
	bw = fG
	bx = al
	by = am
	bz = an
c:
	qz = m.G1
	if qz == 0 {
		goto ct
	}
	h8 = cP
cu:
	d7 = O
	aq = bt
	d8 = h8
	d9 = bu
	bA = B
	a2 = bv
	aO = C
	a3 = F
	a4 = bw
	a5 = G
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = bx
	bc = by
	bd = bz
h:
	qA = m.G1
	if qA == 0 {
		goto cv
	}
	cQ = d7
	cR = d8
	ea = d9
cw:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(e == 35) != 0 {
		goto cx
	}
cy:
	qE = m.G1
	if qE == 0 {
		goto cz
	}
	ee = b
	ef = cQ
	eg = cR
	eh = ea
	ei = bA
	fK = E
	fL = aO
cA:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(e == 36) != 0 {
		goto cB
	}
	fV = ee
cC:
	rv = m.G1
	if rv == 0 {
		goto cD
	}
	bB = fV
	bC = ef
	bD = aq
	bE = eg
	bF = eh
	bG = ei
	bH = a2
	bI = fK
	bJ = fL
	bK = a3
	bL = a4
	bM = a5
	bN = a6
	bO = a7
	bP = a8
	bQ = a9
	bR = ba
	bS = bb
	bT = bc
	bU = bd
e:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(e == 37) != 0 {
		goto cE
	}
cF:
	r4 = m.G1
	if r4 == 0 {
		goto cG
	}
	iD = bB
	iE = bC
	iF = bD
	iG = bE
	iH = bF
	iI = bG
	iJ = bH
	iK = bI
	iL = bJ
	iM = bK
	iN = bL
	iO = bM
	iP = bN
	iQ = bO
	iR = bP
	iS = bQ
	iT = bR
	iU = bS
	iV = bT
	iW = bU
cH:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(e == 38) != 0 {
		goto cI
	}
cJ:
	sB = m.G1
	if sB == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 84
	i7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(S)))
	i9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(S)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(S)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(S)+24))
	je = *(*int32)(unsafe.Add(a, uint32(S)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(S)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(S)+36))
	jh = *(*int32)(unsafe.Add(a, uint32(S)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(S)+44))
	jj = *(*int32)(unsafe.Add(a, uint32(S)+48))
	jk = *(*int32)(unsafe.Add(a, uint32(S)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(S)+56))
	jm = *(*int32)(unsafe.Add(a, uint32(S)+60))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+64))
	jo = *(*int32)(unsafe.Add(a, uint32(S)+68))
	jp = *(*int32)(unsafe.Add(a, uint32(S)+72))
	jq = *(*int32)(unsafe.Add(a, uint32(S)+76))
	jr = *(*int32)(unsafe.Add(a, uint32(S)+80))
	js = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = i8
	U = js
	H = i9
	V = ja
	fY = jb
	fZ = jc
	f0 = jd
	aj = je
	bW = jf
	aP = jg
	ak = jh
	Y = ji
	Z = jj
	aa = jk
	ab = jl
	ac = jm
	ad = jn
	ae = jo
	af = jp
	ag = jq
	ah = jr
	goto H
a:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = A
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = z
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 84
	m.StepsLeft = c
	return 0
I:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	e = jz
	goto J
K:
	jB = m.G0
	aQ = jB - 176
	m.G0 = aQ
	el = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+128)) = el
	*(*int32)(unsafe.Add(a, uint32(aQ)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+112)) = el
	*(*int64)(unsafe.Add(a, uint32(aQ)+104)) = el
	*(*int64)(unsafe.Add(a, uint32(aQ)+96)) = el
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ai = f1
	d = aQ
	eo = base.B2i32(109 < uint32(f1))
	goto L
M:
	if eo == 0 {
		goto cL
	}
	jF = base.B2i32(ai == 110)
	if ai == 110 {
		dt = H
		eT = ai
		du = jF
		dv = aj
		eU = bW
		dw = aP
		dx = ak
		goto p
	}
	jG = base.B2i32(ai != 144)
	if ai != 144 {
		av = H
		bj = ai
		cc = jG
		cd = bW
		ce = aP
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(H+20)))
	if jH != 0 {
		goto cM
	}
	f3 = 1
cN:
	aR = f3
cO:
	f4 = *(*int32)(unsafe.Add(a, uint32(H+36)))
	jI = base.B2i32(aR != f4)
	if aR != f4 {
		av = H
		bj = ai
		cc = jI
		cd = aR
		ce = aP
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H+32)))
	jJ = *(*int32)(unsafe.Add(a, uint32(b+172)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+(ep+jJ)-1))))
	f6 = base.B2i32(f5 != 58)
	if f5 != 58 {
		av = H
		bj = ai
		cc = f6
		cd = aR
		ce = ep
		goto b
	}
	cT = base.B2i32(ai != 87)
	eq = f6
	er = aR
	es = ep
	goto N
cL:
	jD = base.B2i32(ai == 9)
	if ai == 9 {
		dt = H
		eT = ai
		du = jD
		dv = aj
		eU = bW
		dw = aP
		dx = ak
		goto p
	}
	f2 = 2
	jE = base.B2i32(ai == 87)
	if ai == 87 {
		aR = f2
		goto cO
	}
	av = H
	bj = ai
	cc = jE
	cd = f2
	ce = aP
	goto b
cM:
	f3 = 2
	goto cN
O:
	if cT != 0 {
		f8 = cT
		cU = eq
		cV = er
		cW = es
		goto S
	}
	jL = *(*int32)(unsafe.Add(a, uint32(H+8)))
	jM = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bX = b + 4
	bY = b + 276
	bZ = jM
	b0 = jL
	goto P
Q:
	m.StepsLeft = c - 1
	Fn9114(m, bX, bY, b0, bZ, 237)
	a = m.M
	c = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		f = b
		g = U
		h = H
		i = V
		j = bX
		k = bY
		l = aj
		n = bZ
		o = b0
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 0
		goto a
	}
	goto R
T:
	cX = f8
	goto U
V:
	et = 1
	m.StepsLeft = c - 1
	jS = Fn9467(m, b, cX, H, et)
	a = m.M
	c = m.StepsLeft
	jT = m.G1
	if jT == et {
		f = b
		g = U
		h = H
		i = V
		j = cX
		k = cU
		l = aj
		n = cV
		o = cW
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = et
		goto a
	}
	cY = jS
	goto W
X:
	jV = base.B2i32(cY == 0)
	if cY == 0 {
		eu = jV
		c3 = cU
		aD = cV
		aE = cW
		goto n
	}
	jW = *(*int32)(unsafe.Add(a, uint32(H+8)))
	jX = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cZ = b + 4
	c0 = b + 276
	c1 = jX
	c2 = jW
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn9114(m, cZ, c0, c2, c1, 236)
	a = m.M
	c = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		f = b
		g = U
		h = H
		i = V
		j = cZ
		k = c0
		l = aj
		n = c1
		o = c2
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 2
		goto a
	}
	goto aa
ab:
	j1 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ax = j1
	goto ac
ad:
	ev = 0
	j3 = m.G1
	if j3 == 2 {
		goto cP
	}
	bf = ax
	ga = ev
cQ:
	ka = m.G1
	if ka == 2 {
		goto cR
	}
	gb = ev
cS:
	kh = m.G1
	if kh == 0 {
		goto cT
	}
	b1 = ga
	gc = ev
cU:
	ki = m.G1
	if ki == 0 {
		goto cV
	}
	ew = bf
cW:
	kk = m.G1
	ge = 0
	if base.B2i32(kk == ge)|base.B2i32(gb == ge) != 0 {
		goto cX
	}
cY:
	km = m.G1
	if km == 0 {
		goto cZ
	}
	gf = ew
c0:
	kn = m.G1
	if kn == 0 {
		goto c1
	}
	gg = gf
c2:
	ko = m.G1
	if ko == 0 {
		goto c3
	}
	gh = b1
c4:
	ex = gh
s:
	kq = m.G1
	if kq == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kA = m.G1
	if kA == 1 {
		f = b
		g = U
		h = H
		i = V
		j = ax
		k = c3
		l = aj
		n = aD
		o = aE
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 3
		goto a
	}
	c4 = ey
	goto ae
cP:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 8
	j7 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(f9)))
	j9 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	bf = j8
	ga = j9
	goto cQ
c6:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = 0
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ew
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = b1
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 8
	ey = 0
	goto k
cR:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	gb = kg
	goto cS
cT:
	b1 = 0
	gc = bf - 1
	goto cU
cV:
	switch gc {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		ex = b1
		goto s
	default:
		gg = bf
		goto c2
	case 26, 156, 158, 159, 160, 161, 162, 163:
		gf = bf
		goto c0
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bf*12)+uint32(_consts[94])))
	kj = base.B2i32(gd == 0)
	if gd == 0 {
		ex = b1
		goto s
	}
	ew = kj
	goto cW
cX:
	m.StepsLeft = c - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	c = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto c6
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	ey = 1
	goto k
c3:
	kp = *(*int32)(unsafe.Add(a, uint32(gg*12)+uint32(_consts[94])))
	gh = base.B2i32(kp == 0)
	goto c4
c5:
	ey = ex
	goto k
af:
	if c4 != 0 {
		da = ax
		b6 = c4
		b7 = aD
		b8 = aE
		goto f
	}
	ez = base.B2i32(uint32(ax-165) < 2)
	if uint32(ax-165) < 2 {
		da = ax
		b6 = ez
		b7 = aD
		b8 = aE
		goto f
	}
	kC = base.B2i32(ax == 38)
	if ax == 38 {
		da = kC
		b6 = ez
		b7 = aD
		b8 = aE
		goto f
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	b2 = base.B2i32(kD != 144)
	c5 = ez
	goto ag
ah:
	gj = kE
	goto ai
aj:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(e == 4) != 0 {
		goto c7
	}
	eA = b2
c8:
	kI = m.G1
	if kI == 0 {
		bi = eA
		b9 = c5
		dc = aD
		aK = aE
		goto o
	}
	gk = eA
	goto ak
c7:
	m.StepsLeft = c - 1
	kG = Fn9419(m, b, U, H)
	a = m.M
	c = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		f = b
		g = U
		h = H
		i = V
		j = b2
		k = c5
		l = aj
		n = aD
		o = aE
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 4
		goto a
	}
	eA = kG
	goto c8
al:
	kK = *(*int32)(unsafe.Add(a, uint32(H+12)))
	gl = *(*int32)(unsafe.Add(a, uint32(H+8)))
	gm = b + 28
	kL = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = kL + 1
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = kK + gl
	kM = *(*int32)(unsafe.Add(a, uint32(b)))
	sL = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = sL
	c6 = kM
	b3 = gn
	c7 = gl
	b4 = d + 88
	goto am
an:
	b5 = 0
	kO = m.G1
	if kO == 2 {
		goto c9
	}
	c8 = c6
	eB = b3
	eC = b4
	eD = b5
	gp = b5
	eE = b5
da:
	kZ = m.G1
	if kZ == 2 {
		goto db
	}
	gq = b5
dc:
	k6 = m.G1
	if k6 == 0 {
		goto dd
	}
	aS = gp
	gs = b5
de:
	k7 = m.G1
	if k7 == 0 {
		goto df
	}
dg:
	k9 = m.G1
	gv = 0
	if base.B2i32(k9 == gv)|base.B2i32(gq == gv) != 0 {
		goto dh
	}
	gw = aS
di:
	aT = gw
dj:
	lc = m.G1
	if lc == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ln = m.G1
	if ln == 1 {
		f = b
		g = U
		h = H
		i = V
		j = c6
		k = b3
		l = aj
		n = c7
		o = b4
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 5
		goto a
	}
	eG = gx
	goto ao
c9:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 24
	kS = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(bg)))
	kU = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	kX = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	c8 = kT
	eB = kY
	eC = kV
	eD = kW
	gp = kX
	eE = kU
	goto da
dl:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c8
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = eD
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = aS
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 24
	gx = 0
	goto t
db:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	gq = k5
	goto dc
dd:
	gr = *(*int32)(unsafe.Add(a, uint32(c8)))
	aS = gr
	gs = base.B2i32(gr == 0)
	goto de
df:
	if gs != 0 {
		goto u
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	gt = k8 - eF
	gu = aS + eF
	c9 = (-12 - gu) & 3
	if uint32(gt) < uint32(c9) {
		goto u
	}
	if !(uint32(gt-c9) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aS+8))) = c9 + eF + 20
		aT = c9 + (gu + 12)
		goto dj
	}
u:
	goto dg
dh:
	m.StepsLeft = c - 1
	la = Fn9069(m, c8, 20, 4)
	a = m.M
	c = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto dl
	}
	gw = la
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = eD
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = eB
	*(*uint16)(unsafe.Add(a, uint32(aT)+2)) = uint16(eE)
	ld = 51
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(ld)
	sM = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = sM
	gx = aT
	goto t
ap:
	db = da
	goto aq
ar:
	m.StepsLeft = c - 1
	lr = Fn9360(m, b, U, 0, 227, db)
	a = m.M
	c = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		f = b
		g = U
		h = H
		i = V
		j = db
		k = b6
		l = aj
		n = b7
		o = b8
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 6
		goto a
	}
	gy = lr
	goto as
at:
	m.StepsLeft = c - 1
	lu = Fn9263(m, b, H, 0, bi)
	a = m.M
	c = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		f = b
		g = U
		h = H
		i = V
		j = bi
		k = b9
		l = aj
		n = dc
		o = aK
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 7
		goto a
	}
	aL = lu
	goto au
av:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if eH == -1 {
		bB = b
		bC = U
		bD = eH
		bE = V
		bF = bi
		bG = b9
		bH = aj
		bI = aL
		bJ = aK
		bK = ak
		bL = Y
		bM = Z
		bN = aa
		bO = ab
		bP = ac
		bQ = ad
		bR = ae
		bS = af
		bT = ag
		bU = ah
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+132))
	gz = 0
	eJ = base.B2i32(eI&31 == gz)
	if eJ != gz {
		ca = b + 156
		cb = d + 128
		dd = eJ
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = aL
	gA = eI + 4
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = gA
	gB = eH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = gB
	dm = gB
	dn = gA
	do = eJ
	dp = aj
	dq = aL
	dr = aK
	ds = ak
	goto g
ax:
	m.StepsLeft = c - 1
	Fn9143(m, ca, cb, aL)
	a = m.M
	c = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		f = b
		g = U
		h = ca
		i = V
		j = cb
		k = dd
		l = aj
		n = aL
		o = aK
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 8
		goto a
	}
	goto ay
az:
	gC = av + 8
	lB = *(*int32)(unsafe.Add(a, uint32(gC)))
	lC = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if bj == 87 {
		goto dm
	}
	gD = 238
dn:
	de = gD
	df = b + 4
	aF = lB
	dg = gC
	aG = b + 276
	aH = lC
	goto aA
dm:
	gD = 237
	goto dn
aB:
	m.StepsLeft = c - 1
	Fn9114(m, df, aG, aF, aH, de)
	a = m.M
	c = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		f = b
		g = U
		h = av
		i = V
		j = de
		k = df
		l = aF
		n = dg
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 9
		goto a
	}
	goto aC
aD:
	i2 = *(*int64)(unsafe.Add(a, uint32(dg)))
	gE = b + 28
	lG = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = lG + 1
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = i2
	lH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = i2
	dh = gF
	bk = d + 80
	cf = lH
	goto aE
aF:
	cg = 0
	lJ = m.G1
	if lJ == 2 {
		goto do
	}
	di = cf
	eK = dh
	eL = bk
	eM = cg
	gG = cg
	eN = cg
dp:
	lU = m.G1
	if lU == 2 {
		goto dq
	}
	gH = cg
dr:
	l5 = m.G1
	if l5 == 0 {
		goto ds
	}
	aU = gG
	gJ = cg
dt:
	l6 = m.G1
	if l6 == 0 {
		goto du
	}
dv:
	l8 = m.G1
	gM = 0
	if base.B2i32(l8 == gM)|base.B2i32(gH == gM) != 0 {
		goto dw
	}
	gN = aU
dx:
	aV = gN
dy:
	mb = m.G1
	if mb == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mm = m.G1
	if mm == 1 {
		f = b
		g = U
		h = av
		i = V
		j = dh
		k = bk
		l = aF
		n = cf
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 10
		goto a
	}
	ch = gO
	goto aG
do:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 24
	lN = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(bl)))
	lP = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	di = lO
	eK = lT
	eL = lQ
	eM = lR
	gG = lS
	eN = lP
	goto dp
dA:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = di
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = aU
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 24
	gO = 0
	goto v
dq:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	gH = l4
	goto dr
ds:
	gI = *(*int32)(unsafe.Add(a, uint32(di)))
	aU = gI
	gJ = base.B2i32(gI == 0)
	goto dt
du:
	if gJ != 0 {
		goto w
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	gK = l7 - eO
	gL = aU + eO
	dj = (-12 - gL) & 3
	if uint32(gK) < uint32(dj) {
		goto w
	}
	if !(uint32(gK-dj) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aU+8))) = dj + eO + 20
		aV = dj + (gL + 12)
		goto dy
	}
w:
	goto dv
dw:
	m.StepsLeft = c - 1
	l9 = Fn9069(m, di, 20, 4)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		goto dA
	}
	gN = l9
	goto dx
dz:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = eK
	*(*uint16)(unsafe.Add(a, uint32(aV)+2)) = uint16(eN)
	mc = 51
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(mc)
	sN = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = sN
	gO = aV
	goto v
aH:
	m.StepsLeft = c - 1
	mo = Fn9263(m, b, av, 0, ch)
	a = m.M
	c = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		f = b
		g = U
		h = av
		i = V
		j = ch
		k = bk
		l = aF
		n = cf
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 11
		goto a
	}
	aW = mo
	goto aI
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if eP == -1 {
		bB = b
		bC = U
		bD = eP
		bE = V
		bF = ch
		bG = bk
		bH = aF
		bI = aW
		bJ = aG
		bK = aH
		bL = Y
		bM = Z
		bN = aa
		bO = ab
		bP = ac
		bQ = ad
		bR = ae
		bS = af
		bT = ag
		bU = ah
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+132))
	gP = 0
	eR = base.B2i32(eQ&31 == gP)
	if eR != gP {
		dk = b + 156
		dl = d + 128
		eS = eR
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aW
	gQ = eQ + 4
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = gQ
	gR = eP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = gR
	dm = gR
	dn = gQ
	do = eR
	dp = aF
	dq = aW
	dr = aG
	ds = aH
	goto g
aL:
	m.StepsLeft = c - 1
	Fn9143(m, dk, dl, aW)
	a = m.M
	c = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		f = b
		g = U
		h = dk
		i = V
		j = dl
		k = eS
		l = aF
		n = aW
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 12
		goto a
	}
	goto aM
aN:
	gS = dm
	goto aO
aP:
	gT = b + 196
	mv = *(*int32)(unsafe.Add(a, uint32(gT)))
	dy = base.B2i32(mv != 3)
	E = gT
	goto aQ
aR:
	if dy != 0 {
		d7 = U
		aq = dt
		d8 = V
		d9 = dy
		bA = du
		a2 = dv
		aO = dw
		a3 = dx
		a4 = Y
		a5 = Z
		a6 = aa
		a7 = ab
		a8 = ac
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		bd = ah
		goto h
	}
	gU = V + 1
	gV = gU
	B = b + 276
	C = b + 4
	F = b + 28
	G = b + 172
	I = b + 156
	J = b + 184
	K = gU & 65535
	L = b + 192
	N = b + 188
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	my = m.G1
	if my == 1 {
		f = b
		g = aM
		h = D
		i = dz
		j = eV
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 13
		goto a
	}
	goto aV
aW:
	mA = *(*int32)(unsafe.Add(a, uint32(E)))
	au = mA
	goto aX
aY:
	eW = 0
	mC = m.G1
	if mC == 2 {
		goto dB
	}
	bn = au
	gX = eW
dC:
	mJ = m.G1
	if mJ == 2 {
		goto dD
	}
	gY = eW
dE:
	mQ = m.G1
	if mQ == 0 {
		goto dF
	}
	ci = gX
	gZ = eW
dG:
	mR = m.G1
	if mR == 0 {
		goto dH
	}
	eX = bn
dI:
	mT = m.G1
	g1 = 0
	if base.B2i32(mT == g1)|base.B2i32(gY == g1) != 0 {
		goto dJ
	}
dK:
	mV = m.G1
	if mV == 0 {
		goto dL
	}
	g2 = eX
dM:
	mW = m.G1
	if mW == 0 {
		goto dN
	}
	g3 = g2
dO:
	mX = m.G1
	if mX == 0 {
		goto dP
	}
	g4 = ci
dQ:
	eY = g4
x:
	mZ = m.G1
	if mZ == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m9 = m.G1
	if m9 == 1 {
		f = b
		g = aM
		h = D
		i = dz
		j = au
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 14
		goto a
	}
	dA = eZ
	goto aZ
dB:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(gW)))
	mI = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bn = mH
	gX = mI
	goto dC
dS:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = eX
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = ci
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 8
	eZ = 0
	goto l
dD:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gY = mP
	goto dE
dF:
	ci = 0
	gZ = bn - 1
	goto dG
dH:
	switch gZ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		eY = ci
		goto x
	default:
		g3 = bn
		goto dO
	case 26, 156, 158, 159, 160, 161, 162, 163:
		g2 = bn
		goto dM
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bn*12)+uint32(_consts[94])))
	mS = base.B2i32(g0 == 0)
	if g0 == 0 {
		eY = ci
		goto x
	}
	eX = mS
	goto dI
dJ:
	m.StepsLeft = c - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	c = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		goto dS
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	eZ = 1
	goto l
dP:
	mY = *(*int32)(unsafe.Add(a, uint32(g3*12)+uint32(_consts[94])))
	g4 = base.B2i32(mY == 0)
	goto dQ
dR:
	eZ = eY
	goto l
a0:
	if dA != 0 {
		O = aM
		dC = dA
		dD = au
		goto i
	}
	nb = base.B2i32(uint32(au-165) < 2)
	if uint32(au-165) < 2 {
		O = aM
		dC = nb
		dD = au
		goto i
	}
	g6 = base.B2i32(au == 38)
	if au == 38 {
		O = aM
		dC = g6
		dD = au
		goto i
	}
	if D != 0 {
		e0 = *(*int32)(unsafe.Add(a, uint32(b+200)))
		nc = *(*int32)(unsafe.Add(a, uint32(b+172)))
		nd = *(*int32)(unsafe.Add(a, uint32(b+204)))
		cj = e0 - nc
		ck = nd - e0
		dB = e0
		goto a1
	}
	d7 = aM
	aq = 0
	d8 = g6
	d9 = au
	bA = B
	a2 = at
	aO = C
	a3 = F
	a4 = ap
	a5 = G
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = P
	bc = Q
	bd = R
	goto h
a2:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, cj, ck, 232)
	a = m.M
	c = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		f = b
		g = cj
		h = D
		i = ck
		j = dB
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 15
		goto a
	}
	goto a3
a4:
	g7 = *(*int32)(unsafe.Add(a, uint32(E)))
	aN = g7 - 153
	bo = g7
	goto a5
a6:
	switch aN {
	case 0:
		e3 = aN
		e4 = bo
		e5 = at
		aX = ap
		goto bi
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		ho = aN
		hp = bo
		fc = at
		fd = ap
		goto bB
	case 13:
	default:
		hl = aN
		cw = bo
		fa = at
		fb = ap
		goto by
	}
	goto a7
a8:
	m.StepsLeft = c - 1
	nk = Fn9415(m, b, O)
	a = m.M
	c = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = b
		g = O
		h = D
		i = aN
		j = bo
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 16
		goto a
	}
	ar = nk
	goto a9
ba:
	if D != 0 {
		nn = *(*int32)(unsafe.Add(a, uint32(ar+12)))
		no = *(*int32)(unsafe.Add(a, uint32(ar+8)))
		cl = no
		dE = nn
		goto bb
	}
	bt = ar
	cP = aN
	bu = ar
	bv = at
	bw = ap
	bx = P
	by = Q
	bz = R
	goto c
bc:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, cl, dE, 232)
	a = m.M
	c = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		f = b
		g = O
		h = D
		i = cl
		j = ar
		k = B
		l = dE
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 17
		goto a
	}
	goto bd
be:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if cm == -1 {
		bB = b
		bC = O
		bD = D
		bE = cl
		bF = ar
		bG = B
		bH = cm
		bI = E
		bJ = C
		bK = F
		bL = ap
		bM = G
		bN = I
		bO = J
		bP = K
		bQ = L
		bR = N
		bS = P
		bT = Q
		bU = R
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	g8 = 0
	e2 = base.B2i32(e1&31 == g8)
	if e2 != g8 {
		cn = d + 128
		dF = cm
		dG = e2
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = e1 + 4
	g9 = cm + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = g9
	bt = D
	cP = g9
	bu = ar
	bv = cm
	bw = e2
	bx = P
	by = Q
	bz = R
	goto c
bg:
	m.StepsLeft = c - 1
	Fn9143(m, I, cn, ar)
	a = m.M
	c = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		f = b
		g = O
		h = D
		i = cn
		j = ar
		k = B
		l = dF
		n = E
		o = C
		p = F
		q = dG
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 18
		goto a
	}
	goto bh
bj:
	ha = 0
	hb = 1
	m.StepsLeft = c - 1
	nw = Fn9312(m, b, ha, ha, hb, K)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == hb {
		f = b
		g = O
		h = D
		i = e3
		j = e4
		k = B
		l = e5
		n = E
		o = C
		p = F
		q = aX
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 19
		goto a
	}
	ao = nw
	goto bk
bl:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	co = hc
	cp = base.B2i32(hc == 144)
	goto bm
bn:
	if cp != 0 {
		hd = co
		he = cp
		goto br
	}
	nA = base.B2i32(co != 87)
	if co != 87 {
		e8 = nA
		e9 = cp
		ct = aX
		goto q
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	nC = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	cq = nC
	cr = nB
	goto bo
bp:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, cq, cr, 237)
	a = m.M
	c = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = b
		g = O
		h = D
		i = cq
		j = ao
		k = B
		l = cr
		n = E
		o = C
		p = F
		q = aX
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 20
		goto a
	}
	goto bq
bs:
	nH = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	if nH != 0 {
		goto dT
	}
	cs = 1
dU:
	hf = *(*int32)(unsafe.Add(a, uint32(ao+36)))
	nI = base.B2i32(cs != hf)
	if cs != hf {
		e8 = cs
		e9 = nI
		ct = aX
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	nJ = *(*int32)(unsafe.Add(a, uint32(G)))
	e7 = e6 + nJ
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(e7+cs-1))))
	hh = base.B2i32(hg == 58)
	if hg == 58 {
		cD = hh
		W = ao
		aZ = e7
		as = e6
		al = P
		am = Q
		an = R
		goto d
	}
	hi = hh
	hj = e7
	hk = e6
	goto bt
dT:
	cs = 2
	goto dU
bu:
	nL = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	nM = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	cu = nM
	cv = nL
	goto bv
bw:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, cu, cv, 241)
	a = m.M
	c = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		f = b
		g = O
		h = D
		i = cu
		j = ao
		k = B
		l = cv
		n = E
		o = C
		p = F
		q = ct
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 21
		goto a
	}
	goto bx
bz:
	hm = base.B2i32(cw == 116)
	if cw == 116 {
		dN = hm
		dO = cw
		dP = fa
		dQ = fb
		dR = P
		dS = Q
		dT = R
		goto bK
	}
	hn = hm
	goto bA
bC:
	hq = *(*int32)(unsafe.Add(a, uint32(L)))
	nS = *(*int32)(unsafe.Add(a, uint32(G)))
	dH = hq - nS
	dI = hq
	goto bD
bE:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, dH, 0, 241)
	a = m.M
	c = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		f = b
		g = O
		h = D
		i = dH
		j = dI
		k = B
		l = fc
		n = E
		o = C
		p = F
		q = fd
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 22
		goto a
	}
	goto bF
bG:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dJ
	*(*int32)(unsafe.Add(a, uint32(N))) = dI
	nW = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 18097944
	nX = *(*int32)(unsafe.Add(a, uint32(F)))
	hr = nX + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hr
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = dJ
	nY = *(*int32)(unsafe.Add(a, uint32(G)))
	hs = nW - nY
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = hs
	em = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = em
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = hs
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = em
	nZ = *(*int32)(unsafe.Add(a, uint32(b)))
	sO = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = sO
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = em
	sP = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = sP
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = em
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = sQ
	cx = hr
	dK = nZ
	cy = d + 72
	cz = d - -64
	cA = d + 56
	cB = d + 48
	cC = d + 40
	goto bH
bI:
	ht = 2
	fe = 0
	n1 = m.G1
	if n1 == ht {
		goto dV
	}
	dL = dK
	ff = cx
	fg = ht
	fh = cy
	fi = cz
	fj = cA
	fk = cB
	fl = cC
	hu = fe
dW:
	of = m.G1
	if of == 2 {
		goto dX
	}
	hv = fe
dY:
	om = m.G1
	if om == 0 {
		goto dZ
	}
	aY = hu
	hx = fe
d0:
	on = m.G1
	if on == 0 {
		goto d1
	}
d2:
	op = m.G1
	hA = 0
	if base.B2i32(op == hA)|base.B2i32(hv == hA) != 0 {
		goto d3
	}
	hB = aY
d4:
	ay = hB
d5:
	os = m.G1
	if os == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oD = m.G1
	if oD == 1 {
		f = b
		g = O
		h = D
		i = cx
		j = dK
		k = B
		l = cy
		n = E
		o = C
		p = F
		q = cz
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = cA
		y = cB
		z = cC
		A = 23
		goto a
	}
	fn = hC
	goto bJ
dV:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 36
	n5 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	n7 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	ob = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	oc = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	od = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	oe = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dL = n6
	ff = oe
	fg = n7
	fh = n8
	fi = n9
	fj = oa
	fk = ob
	fl = oc
	hu = od
	goto dW
d7:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = fi
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = fj
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = fk
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = fl
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = aY
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 36
	hC = 0
	goto y
dX:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	hv = ol
	goto dY
dZ:
	hw = *(*int32)(unsafe.Add(a, uint32(dL)))
	aY = hw
	hx = base.B2i32(hw == 0)
	goto d0
d1:
	if hx != 0 {
		goto z
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	hy = oo - fm
	hz = aY + fm
	dM = (-12 - hz) & 3
	if uint32(hy) < uint32(dM) {
		goto z
	}
	if !(uint32(hy-dM) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aY+8))) = dM + fm + 48
		ay = dM + (hz + 12)
		goto d5
	}
z:
	goto d2
d3:
	m.StepsLeft = c - 1
	oq = Fn9069(m, dL, 48, 4)
	a = m.M
	c = m.StepsLeft
	or = m.G1
	if or == 1 {
		goto d7
	}
	hB = oq
	goto d4
d6:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ff
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(fg)
	ot = 144
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(ot)
	sR = *(*int64)(unsafe.Add(a, uint32(fl)))
	*(*int64)(unsafe.Add(a, uint32(ay)+40)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(fk)))
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(fj)))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(fi)))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = sV
	hC = ay
	goto y
bL:
	m.StepsLeft = c - 1
	Fn9258(m, b)
	a = m.M
	c = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		f = b
		g = O
		h = D
		i = dN
		j = dO
		k = B
		l = dP
		n = E
		o = C
		p = F
		q = dQ
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = dR
		y = dS
		z = dT
		A = 24
		goto a
	}
	goto bM
bN:
	m.StepsLeft = c - 1
	oI = Fn9404(m, b, J)
	a = m.M
	c = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		f = b
		g = O
		h = D
		i = dN
		j = dO
		k = B
		l = dP
		n = E
		o = C
		p = F
		q = dQ
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = dR
		y = dS
		z = dT
		A = 25
		goto a
	}
	hD = oI
	goto bO
bP:
	dU = cD
	goto bQ
bR:
	hE = 1
	m.StepsLeft = c - 1
	oM = Fn9467(m, b, dU, W, hE)
	a = m.M
	c = m.StepsLeft
	oN = m.G1
	if oN == hE {
		f = b
		g = O
		h = D
		i = dU
		j = W
		k = B
		l = aZ
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 26
		goto a
	}
	fo = oM
	goto bS
bT:
	dV = fo
	goto bU
bV:
	if dV != 0 {
		hF = dV
		fp = aZ
		goto bZ
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	oR = *(*int32)(unsafe.Add(a, uint32(W+8)))
	dW = oR
	dX = oQ
	goto bW
bX:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, dW, dX, 236)
	a = m.M
	c = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		f = b
		g = O
		h = D
		i = dW
		j = W
		k = B
		l = dX
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 27
		goto a
	}
	goto bY
b0:
	oV = *(*int32)(unsafe.Add(a, uint32(E)))
	az = oV
	goto b1
b2:
	fq = 0
	oX = m.G1
	if oX == 2 {
		goto d8
	}
	bp = az
	hH = fq
d9:
	o4 = m.G1
	if o4 == 2 {
		goto ea
	}
	hI = fq
eb:
	pb = m.G1
	if pb == 0 {
		goto ec
	}
	cE = hH
	hJ = fq
ed:
	pc = m.G1
	if pc == 0 {
		goto ee
	}
	fr = bp
ef:
	pe = m.G1
	hL = 0
	if base.B2i32(pe == hL)|base.B2i32(hI == hL) != 0 {
		goto eg
	}
eh:
	pg = m.G1
	if pg == 0 {
		goto ei
	}
	hM = fr
ej:
	ph = m.G1
	if ph == 0 {
		goto ek
	}
	hN = hM
el:
	pi = m.G1
	if pi == 0 {
		goto em
	}
	hO = cE
en:
	fs = hO
A:
	pk = m.G1
	if pk == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	pu = m.G1
	if pu == 1 {
		f = b
		g = O
		h = D
		i = az
		j = W
		k = B
		l = fp
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 28
		goto a
	}
	dY = ft
	goto b3
d8:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 8
	o1 = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	o3 = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	bp = o2
	hH = o3
	goto d9
ep:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = 0
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = fr
	*(*int32)(unsafe.Add(a, uint32(hP)+4)) = cE
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 8
	ft = 0
	goto m
ea:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	hI = pa
	goto eb
ec:
	cE = 0
	hJ = bp - 1
	goto ed
ee:
	switch hJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		fs = cE
		goto A
	default:
		hN = bp
		goto el
	case 26, 156, 158, 159, 160, 161, 162, 163:
		hM = bp
		goto ej
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bp*12)+uint32(_consts[94])))
	pd = base.B2i32(hK == 0)
	if hK == 0 {
		fs = cE
		goto A
	}
	fr = pd
	goto ef
eg:
	m.StepsLeft = c - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	c = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto ep
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	ft = 1
	goto m
em:
	pj = *(*int32)(unsafe.Add(a, uint32(hN*12)+uint32(_consts[94])))
	hO = base.B2i32(pj == 0)
	goto en
eo:
	ft = fs
	goto m
b4:
	if dY != 0 {
		cJ = az
		cK = dY
		cL = as
		goto j
	}
	fu = base.B2i32(uint32(az-165) < 2)
	if uint32(az-165) < 2 {
		cJ = az
		cK = fu
		cL = as
		goto j
	}
	pw = base.B2i32(az == 38)
	if az == 38 {
		cJ = pw
		cK = fu
		cL = as
		goto j
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	cF = base.B2i32(px != 144)
	dZ = fu
	goto b5
b6:
	hQ = py
	goto b7
b8:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(e == 29) != 0 {
		goto eq
	}
	fv = cF
er:
	pC = m.G1
	if pC == 0 {
		cM = fv
		cN = dZ
		bs = as
		goto r
	}
	hR = fv
	goto b9
eq:
	m.StepsLeft = c - 1
	pA = Fn9419(m, b, O, W)
	a = m.M
	c = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		f = b
		g = O
		h = D
		i = cF
		j = W
		k = B
		l = dZ
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 29
		goto a
	}
	fv = pA
	goto er
ca:
	pE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	pF = *(*int32)(unsafe.Add(a, uint32(W+8)))
	pG = *(*int32)(unsafe.Add(a, uint32(F)))
	hS = pG + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hS
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = pE + pF
	pH = *(*int32)(unsafe.Add(a, uint32(b)))
	sW = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = sW
	d0 = pH
	cG = d + 32
	cH = hS
	goto cb
cc:
	cI = 0
	pJ = m.G1
	if pJ == 2 {
		goto es
	}
	d1 = d0
	fw = cH
	fx = cG
	fy = cI
	hT = cI
	fz = cI
et:
	pU = m.G1
	if pU == 2 {
		goto eu
	}
	hU = cI
ev:
	p1 = m.G1
	if p1 == 0 {
		goto ew
	}
	a0 = hT
	hW = cI
ex:
	p2 = m.G1
	if p2 == 0 {
		goto ey
	}
ez:
	p4 = m.G1
	hZ = 0
	if base.B2i32(p4 == hZ)|base.B2i32(hU == hZ) != 0 {
		goto eA
	}
	h0 = a0
eB:
	a1 = h0
eC:
	p7 = m.G1
	if p7 == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qi = m.G1
	if qi == 1 {
		f = b
		g = O
		h = D
		i = d0
		j = W
		k = B
		l = cG
		n = E
		o = C
		p = F
		q = cH
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 30
		goto a
	}
	fB = h1
	goto cd
es:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 24
	pN = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(bq)))
	pP = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	pS = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	pT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	d1 = pO
	fw = pT
	fx = pQ
	fy = pR
	hT = pS
	fz = pP
	goto et
eE:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = 0
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(br))) = d1
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = fy
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = a0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 24
	h1 = 0
	goto B
eu:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 4
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	hU = p0
	goto ev
ew:
	hV = *(*int32)(unsafe.Add(a, uint32(d1)))
	a0 = hV
	hW = base.B2i32(hV == 0)
	goto ex
ey:
	if hW != 0 {
		goto C
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	hX = p3 - fA
	hY = a0 + fA
	d2 = (-12 - hY) & 3
	if uint32(hX) < uint32(d2) {
		goto C
	}
	if !(uint32(hX-d2) < 20) {
		*(*int32)(unsafe.Add(a, uint32(a0+8))) = d2 + fA + 20
		a1 = d2 + (hY + 12)
		goto eC
	}
C:
	goto ez
eA:
	m.StepsLeft = c - 1
	p5 = Fn9069(m, d1, 20, 4)
	a = m.M
	c = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		goto eE
	}
	h0 = p5
	goto eB
eD:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = fy
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fw
	*(*uint16)(unsafe.Add(a, uint32(a1)+2)) = uint16(fz)
	p8 = 51
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(p8)
	sX = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = sX
	h1 = a1
	goto B
ce:
	m.StepsLeft = c - 1
	ql = Fn9360(m, b, O, 0, 227, K)
	a = m.M
	c = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		f = b
		g = O
		h = D
		i = cJ
		j = W
		k = B
		l = cK
		n = E
		o = C
		p = F
		q = cL
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 31
		goto a
	}
	h2 = ql
	goto cf
cg:
	m.StepsLeft = c - 1
	qo = Fn9263(m, b, W, 0, cM)
	a = m.M
	c = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		f = b
		g = O
		h = D
		i = cM
		j = W
		k = B
		l = cN
		n = E
		o = C
		p = F
		q = bs
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 32
		goto a
	}
	aA = qo
	goto ch
ci:
	d3 = cM
	goto cj
ck:
	if d3 != 0 {
		fC = d3
		h3 = cN
		goto co
	}
	qs = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	qt = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	d4 = qt
	d5 = qs
	goto cl
cm:
	m.StepsLeft = c - 1
	Fn9114(m, C, B, d4, d5, 232)
	a = m.M
	c = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		f = b
		g = O
		h = D
		i = d4
		j = aA
		k = B
		l = d5
		n = E
		o = C
		p = F
		q = bs
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 33
		goto a
	}
	goto cn
cp:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if cO == -1 {
		bB = b
		bC = O
		bD = D
		bE = fC
		bF = aA
		bG = B
		bH = cO
		bI = E
		bJ = C
		bK = F
		bL = bs
		bM = G
		bN = I
		bO = J
		bP = K
		bQ = L
		bR = N
		bS = al
		bT = am
		bU = an
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+132))
	h4 = 0
	fE = base.B2i32(fD&31 == h4)
	if fE != h4 {
		d6 = d + 128
		fF = cO
		fG = fE
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = fD + 4
	h5 = cO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = h5
	bt = D
	cP = h5
	bu = aA
	bv = cO
	bw = fE
	bx = al
	by = am
	bz = an
	goto c
cr:
	m.StepsLeft = c - 1
	Fn9143(m, I, d6, aA)
	a = m.M
	c = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		f = b
		g = O
		h = D
		i = d6
		j = aA
		k = B
		l = fF
		n = E
		o = C
		p = F
		q = fG
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 34
		goto a
	}
	goto cs
ct:
	h6 = *(*int32)(unsafe.Add(a, uint32(E)))
	h7 = base.B2i32(h6 == 3)
	if h6 == 3 {
		aM = O
		D = bt
		dz = h7
		eV = bu
		at = bv
		ap = bw
		P = bx
		Q = by
		R = bz
		goto aT
	}
	h8 = h7
	goto cu
cv:
	qB = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = b + 156
	cR = qB
	ea = d + 128
	goto cw
cx:
	m.StepsLeft = c - 1
	Fn9144(m, cQ, cR, ea)
	a = m.M
	c = m.StepsLeft
	qD = m.G1
	if qD == 1 {
		f = b
		g = cQ
		h = aq
		i = cR
		j = ea
		k = bA
		l = a2
		n = E
		o = aO
		p = a3
		q = a4
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = ba
		x = bb
		y = bc
		z = bd
		A = 35
		goto a
	}
	goto cy
cz:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if eb != 0 {
		goto eF
	}
	if aq == 0 {
		iD = b
		iE = cQ
		iF = aq
		iG = cR
		iH = eb
		iI = bA
		iJ = a2
		iK = E
		iL = aO
		iM = a3
		iN = a4
		iO = a5
		iP = a6
		iQ = a7
		iR = a8
		iS = a9
		iT = ba
		iU = bb
		iV = bc
		iW = bd
		goto cH
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	qN = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	ec = il
	ed = il + qN
	fJ = aO
D:
	im = b + 28
	qO = *(*int32)(unsafe.Add(a, uint32(im)))
	in = qO + 1
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ec
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = ed - ec
	en = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = en
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = en
	qP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = en
	*(*int64)(unsafe.Add(a, uint32(d))) = en
	sY = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sZ
	ee = qP
	ef = d + 24
	eg = d + 16
	eh = d + 8
	ei = in
	fK = ed
	fL = fJ
	goto cA
eF:
	if aq == 0 {
		ii = *(*int32)(unsafe.Add(a, uint32(d)+132))
		ij = *(*int32)(unsafe.Add(a, uint32(ii+eb<<2-4)))
		qJ = *(*int32)(unsafe.Add(a, uint32(ij+12)))
		ik = 8
		qK = *(*int32)(unsafe.Add(a, uint32(ij+ik)))
		qL = *(*int32)(unsafe.Add(a, uint32(ii)))
		qM = *(*int32)(unsafe.Add(a, uint32(qL+ik)))
		ec = qM
		ed = qJ + qK
		fJ = aO
		goto D
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+132))
	h9 = *(*int32)(unsafe.Add(a, uint32(fH+eb<<2-4)))
	ia = 12
	qF = *(*int32)(unsafe.Add(a, uint32(h9+ia)))
	ib = 8
	qG = *(*int32)(unsafe.Add(a, uint32(h9+ib)))
	ic = qF + qG
	fI = *(*int32)(unsafe.Add(a, uint32(aq+ib)))
	qH = *(*int32)(unsafe.Add(a, uint32(aq+ia)))
	id = fI + qH
	if uint32(ic) < uint32(id) {
		goto eG
	}
	ie = ic
eH:
	qI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ig = *(*int32)(unsafe.Add(a, uint32(qI+8)))
	if uint32(fI) < uint32(ig) {
		goto eI
	}
	ih = ig
eJ:
	ec = ih
	ed = ie
	fJ = fH
	goto D
eG:
	ie = id
	goto eH
eI:
	ih = fI
	goto eJ
cB:
	cS = 0
	qR = m.G1
	if qR == 2 {
		goto eK
	}
	ej = ee
	fM = ei
	fN = ef
	fO = eg
	fP = aq
	fQ = eh
	fR = d
	io = cS
	fS = cS
	fT = cS
eL:
	q6 = m.G1
	if q6 == 2 {
		goto eM
	}
	ip = cS
eN:
	rd = m.G1
	if rd == 0 {
		goto eO
	}
	be = io
	ir = cS
eP:
	re = m.G1
	if re == 0 {
		goto eQ
	}
eR:
	rg = m.G1
	iu = 0
	if base.B2i32(rg == iu)|base.B2i32(ip == iu) != 0 {
		goto eS
	}
	iv = be
eT:
	aw = iv
eU:
	rj = m.G1
	if rj == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ru = m.G1
	if ru == 1 {
		f = ee
		g = ef
		h = aq
		i = eg
		j = eh
		k = ei
		l = a2
		n = fK
		o = fL
		p = a3
		q = a4
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = ba
		x = bb
		y = bc
		z = bd
		A = 36
		goto a
	}
	fV = iw
	goto cC
eK:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 40
	qV = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qV)))
	qW = *(*int32)(unsafe.Add(a, uint32(aB)))
	qX = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	qZ = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	q0 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	q1 = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	q2 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	q3 = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	q4 = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	q5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ej = qW
	fM = q5
	fN = qY
	fO = q0
	fP = q1
	fQ = q2
	fR = q3
	io = q4
	fS = qZ
	fT = qX
	goto eL
eW:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ej
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = fT
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = fO
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = fP
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = fR
	*(*int32)(unsafe.Add(a, uint32(aC)+36)) = be
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 40
	iw = 0
	goto E
eM:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	ip = rc
	goto eN
eO:
	iq = *(*int32)(unsafe.Add(a, uint32(ej)))
	be = iq
	ir = base.B2i32(iq == 0)
	goto eP
eQ:
	if ir != 0 {
		goto F
	}
	rf = *(*int32)(unsafe.Add(a, uint32(be+4)))
	fU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	is = rf - fU
	it = be + fU
	ek = (-12 - it) & 3
	if uint32(is) < uint32(ek) {
		goto F
	}
	if !(uint32(is-ek) < 48) {
		*(*int32)(unsafe.Add(a, uint32(be+8))) = ek + fU + 48
		aw = ek + (it + 12)
		goto eU
	}
F:
	goto eR
eS:
	m.StepsLeft = c - 1
	rh = Fn9069(m, ej, 48, 4)
	a = m.M
	c = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		goto eW
	}
	iv = rh
	goto eT
eV:
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = fP
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fM
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(fT)
	rk = 67
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(rk)
	s0 = *(*int64)(unsafe.Add(a, uint32(fR)))
	*(*int64)(unsafe.Add(a, uint32(aw)+40)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(aw)+32)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(fO)))
	*(*int64)(unsafe.Add(a, uint32(aw)+20)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(fN)))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = s3
	iw = aw
	goto E
cD:
	rw = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if rw != 0 {
		goto eX
	}
eY:
	m.G0 = d + 176
	m.StepsLeft = c
	return fV
eX:
	rx = *(*int32)(unsafe.Add(a, uint32(d+112)))
	m.StepsLeft = c - 1
	Fn4506(m, rx)
	a = m.M
	c = m.StepsLeft
	goto eY
cE:
	ix = 0
	rz = m.G1
	if rz == 2 {
		goto eZ
	}
	iy = ix
e0:
	rG = m.G1
	if rG == 2 {
		goto e1
	}
	iz = ix
e2:
	rN = m.G1
	if rN == 0 {
		goto e3
	}
	fW = iy
e4:
	rP = m.G1
	iA = 0
	if base.B2i32(rP == iA)|base.B2i32(iz == iA) != 0 {
		goto e5
	}
e6:
	rS = m.G1
	if rS == 0 {
		goto e7
	}
e8:
	r3 = m.G1
	if r3 == 1 {
		f = bB
		g = bC
		h = bD
		i = bE
		j = bF
		k = bG
		l = bH
		n = bI
		o = bJ
		p = bK
		q = bL
		r = bM
		s = bN
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = bT
		z = bU
		A = 37
		goto a
	}
	goto cF
eZ:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	iy = rF
	goto e0
e9:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = 0
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	iC = 4
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + iC
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = fW
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + iC
	goto e8
e1:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	iz = rM
	goto e2
e3:
	rO = *(*int32)(unsafe.Add(a, _consts[93]))
	fW = rO
	goto e4
e5:
	iB = 1
	m.StepsLeft = c - 1
	rQ = Fn9715(m, 16999327, 33, iB, fW)
	a = m.M
	c = m.StepsLeft
	rR = m.G1
	if rR == iB {
		goto e9
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	iX = 0
	r6 = m.G1
	if r6 == 2 {
		goto fa
	}
	iY = iX
fb:
	sd = m.G1
	if sd == 2 {
		goto fc
	}
	iZ = iX
fd:
	sk = m.G1
	if sk == 0 {
		goto fe
	}
	fX = iY
ff:
	sm = m.G1
	i0 = 0
	if base.B2i32(sm == i0)|base.B2i32(iZ == i0) != 0 {
		goto fg
	}
fh:
	sp = m.G1
	if sp == 0 {
		goto fi
	}
fj:
	sA = m.G1
	if sA == 1 {
		f = iD
		g = iE
		h = iF
		i = iG
		j = iH
		k = iI
		l = iJ
		n = iK
		o = iL
		p = iM
		q = iN
		r = iO
		s = iP
		t = iQ
		u = iR
		v = iS
		w = iT
		x = iU
		y = iV
		z = iW
		A = 38
		goto a
	}
	goto cJ
fa:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	iY = sc
	goto fb
fk:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	i1 = 4
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + i1
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = fX
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + i1
	goto fj
fc:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	iZ = sj
	goto fd
fe:
	sl = m.G0
	bV = sl - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 4406
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 16867695
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(bV))) = 16968847
	fX = bV
	goto ff
fg:
	m.StepsLeft = c - 1
	sn = Fn9710(m, 18698112, 17008085, fX)
	a = m.M
	c = m.StepsLeft
	so = m.G1
	if so == 1 {
		goto fk
	}
	goto fh
fi:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9479(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	a := m.M
	var bW, iF, b, bX, iG, iH, iI, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var v, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ad, ac, ci, cj int32
	var ck, ae, cl, cm, aI, af, cn, co, cp, cq, cr, aJ, ag, cs, ct, cu int32
	var cv, cw, cx, ah, cy, cz, cA, cB, cC, cD, cE, cF, aK, cG, e, f int32
	var cH, cI, cJ, cK, g, h, cL, cM, cN, i, cO, cP, cQ int32
	var cR, cS, iJ, iK, aL, cT, cU, cV, iL, ai, cW, iM, d, w, cX, cY int64
	var aj, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, iN, iO, db int64
	var dc, dd, iP, aM, de, iQ, aN, x, df, dg, ak, dh, di, dj, dk, dl int64
	var iR, aO, dm, iS, aP, y, dn, do, al, dp, dq, dr, ds, dt, iT, aQ int64
	var du, iU, aR, z, dv, dw, am, dx, dy, dz, dA, dB, iV, aS, dC, iW int64
	var aT, A, dD, dE, an, dF, dG, dH, dI, dJ, iX, aU, dK, iY, aV, B int64
	var dL, dM, ao, dN, dO, dP, dQ, dR, iZ, aW, dS, i0, aX, C, dT, dU int64
	var ap, dV, dW, dX, dY, dZ, i1, aY, d0, i2, aZ, D, d1, d2, aq, d3 int64
	var d4, d5, d6, d7, i3, a0, d8, i4, a1, E, d9, ea, ar, eb, ec, ed int64
	var ee, ef, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int64
	var jj, jk, eg, eh, ei, jl, a2, ej, jm, a3, F, ek, el, as, em, en int64
	var eo, ep, eq, jn, jo, er, jp, a4, es, jq, a5, G, et, eu, at, ev int64
	var ew, ex, ey, ez, jr, js, eA, jt, a6, eB, ju, a7, H, eC, eD, au int64
	var eE, eF, eG, eH, eI, jv, jw, eJ, jx, a8, eK, jy, a9, I, eL, eM int64
	var av, eN, eO, eP, eQ, eR, jz, jA, eS, jB, ba, eT, jC, bb, J, eU int64
	var eV, aw, eW, eX, eY, eZ, e0, jD, jE, e1, jF, bc, e2, jG, bd, K int64
	var e3, e4, ax, e5, e6, e7, e8, e9, jH, jI, fa, jJ, be, fb, jK, bf int64
	var L, fc, fd, ay, fe, ff, fg, fh, fi, jL, jM, j, jN, bg, fj, jO int64
	var bh, N, fk, fl, az, fm, fn, fo, fp, fq, jP, jQ, jR, jS, bi, fr int64
	var jT, jU, bj, O, fs, ft, aA, fu, fv, fw, fx, fy, jV, jW, bk, fz int64
	var jX, jY, bl, P, fA, fB, aB, fC, fD, fE, fF, fG, jZ, j0, j1, j2 int64
	var fH, j3, j4, bm, fI, j5, j6, bn, Q, fJ, fK, aC, fL, fM, fN, fO int64
	var fP, j7, j8, bo, fQ, j9, ka, bp, R, fR, fS, aD, fT, fU, fV, fW int64
	var fX, kb, kc, kd, ke, fY, kf, kg, bq, fZ, kh, ki, br, S, f0, f1 int64
	var aE, f2, f3, f4, f5, f6, kj, kk, bs, f7, kl, km, bt, T, f8, f9 int64
	var aF, ga, gb, gc, gd, ge, kn, ko, kp, kq, gf, kr, ks, bu, gg, kt int64
	var ku, bv, U, gh, gi, aG, gj, gk, gl, gm, gn, kv, kw, bw, gp, kx int64
	var ky, bx, V, gq, gr, aH, gs, gt, gu, gv, gw, kz, kA, kB, kC, W int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, kD, gQ, k, l, by, kE, gR, bz, gS, gT, kF, gU, bA int64
	var kG, gV, bB, gW, gX, kH, gY, bC, kI, gZ, bD, g0, g1, kJ, g2, bE int64
	var kK, g3, bF, n, o, g4, g5, g6, g7, g8, g9, ha, hb, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, kL int64
	var hm, p, q, hn, kM, ho, hp, hq, hr, kN, hs, ht, kO, hu, hv, hw int64
	var hx, kP, hy, hz, kQ, hA, hB, hC, hD, kR, hE, hF, kS, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, X, r, bO, hT, hU, bP int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, Y, s, bQ, h5, h6, bR int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, Z, t, bS, ii, ij, bT int64
	var ik, il, im, in, io, ip, iq, ir, is, it, aa, u, bU, iu, iv, bV int64
	var iw, ix, iy, iz, iA, iB, iC, kT, kU, kV, kW, kX, kY, kZ, k0, iD int64
	var iE, ab int64
	bW = 0
	iF = m.G0
	b = iF - 464
	m.G0 = b
	if l1 == bW {
		ab = 3244421341483603138
	} else {
		if uint32(l1) <= 3 {
			bX = 1
			iG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-bX))))
			iH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			iI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>(uint(bX)%32))))))
			cR = base.I64_extend_i32_u(iG|l1<<8|iH<<16|iI<<24^-2027464037) * -4417276706812531889
			cS = (int64(uint64(cR)>>29) ^ cR) * 1609587929392839161
			ab = int64(uint64(cS)>>32) ^ cS
		} else {
			if uint32(l1) <= 8 {
				iJ = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1-4))))
				iK = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
				aL = iJ | iK<<32 ^ -4090762196417718878
				cT = -6939452855193903323
				cU = (base.I64_rotl(aL, int64(49)) ^ base.I64_rotl(aL, int64(24)) ^ aL) * cT
				cV = (base.I64_extend_i32_u(l1) + int64(uint64(cU)>>35) ^ cU) * cT
				ab = int64(uint64(cV)>>28) ^ cV
			} else {
				if uint32(l1) <= 16 {
					iL = *(*int64)(unsafe.Add(a, uint32(l0+l1-8)))
					ai = iL ^ -5812251307325107654
					cW = 0
					iM = *(*int64)(unsafe.Add(a, uint32(l0)))
					d = iM ^ 7458650908927343033
					w = 32
					cX = int64(uint64(d) >> (uint(w) % 64))
					cY = int64(uint64(ai) >> (uint(w) % 64))
					aj = 4294967295
					cZ = d & aj
					c0 = ai & aj
					c1 = cZ * c0
					c2 = int64(uint64(c1)>>(uint(w)%64)) + cZ*cY
					c3 = c0*cX + c2&aj
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai*cW + cW*d + cX*cY + int64(uint64(c2)>>(uint(w)%64)) + int64(uint64(c3)>>(uint(w)%64))
					*(*int64)(unsafe.Add(a, uint32(b))) = c1&aj | c3<<(uint(w)%64)
					c4 = 56
					c5 = 65280
					c6 = 40
					c7 = 16711680
					c8 = 24
					c9 = 4278190080
					da = 8
					iN = *(*int64)(unsafe.Add(a, uint32(b)+8))
					iO = *(*int64)(unsafe.Add(a, uint32(b)))
					db = base.I64_extend_i32_u(l1) + (d<<(uint(c4)%64) | d&c5<<(uint(c6)%64) | (d&c7<<(uint(c8)%64) | d&c9<<(uint(da)%64)) | (int64(uint64(d)>>(uint(da)%64))&c9 | int64(uint64(d)>>(uint(c8)%64))&c7 | (int64(uint64(d)>>(uint(c6)%64))&c5 | int64(uint64(d)>>(uint(c4)%64))))) + ai + (iN ^ iO)
					dc = (int64(uint64(db)>>37) ^ db) * 1609587791953885689
					ab = int64(uint64(dc)>>32) ^ dc
				} else {
					if uint32(l1) <= 240 {
						dd = base.I64_extend_i32_u(l1) * -7046029288634856825
						if 129 <= uint32(l1) {
							bY = b + 384
							iP = *(*int64)(unsafe.Add(a, uint32(l0+8)))
							aM = iP ^ 2066345149520216444
							de = 0
							iQ = *(*int64)(unsafe.Add(a, uint32(l0)))
							aN = iQ ^ -4734510112055689544
							x = 32
							df = int64(uint64(aN) >> (uint(x) % 64))
							dg = int64(uint64(aM) >> (uint(x) % 64))
							ak = 4294967295
							dh = aN & ak
							di = aM & ak
							dj = dh * di
							dk = int64(uint64(dj)>>(uint(x)%64)) + dh*dg
							dl = di*df + dk&ak
							*(*int64)(unsafe.Add(a, uint32(bY)+8)) = aM*de + de*aN + df*dg + int64(uint64(dk)>>(uint(x)%64)) + int64(uint64(dl)>>(uint(x)%64))
							*(*int64)(unsafe.Add(a, uint32(bY))) = dj&ak | dl<<(uint(x)%64)
							bZ = b + 368
							iR = *(*int64)(unsafe.Add(a, uint32(l0+24)))
							aO = iR ^ 2262974939099578482
							dm = 0
							iS = *(*int64)(unsafe.Add(a, uint32(l0+16)))
							aP = iS ^ -2623469361688619810
							y = 32
							dn = int64(uint64(aP) >> (uint(y) % 64))
							do = int64(uint64(aO) >> (uint(y) % 64))
							al = 4294967295
							dp = aP & al
							dq = aO & al
							dr = dp * dq
							ds = int64(uint64(dr)>>(uint(y)%64)) + dp*do
							dt = dq*dn + ds&al
							*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = aO*dm + dm*aP + dn*do + int64(uint64(ds)>>(uint(y)%64)) + int64(uint64(dt)>>(uint(y)%64))
							*(*int64)(unsafe.Add(a, uint32(bZ))) = dr&al | dt<<(uint(y)%64)
							b0 = b + 352
							iT = *(*int64)(unsafe.Add(a, uint32(l0+40)))
							aQ = iT ^ 2410270004345854594
							du = 0
							iU = *(*int64)(unsafe.Add(a, uint32(l0+32)))
							aR = iU ^ 8711581037947681227
							z = 32
							dv = int64(uint64(aR) >> (uint(z) % 64))
							dw = int64(uint64(aQ) >> (uint(z) % 64))
							am = 4294967295
							dx = aR & am
							dy = aQ & am
							dz = dx * dy
							dA = int64(uint64(dz)>>(uint(z)%64)) + dx*dw
							dB = dy*dv + dA&am
							*(*int64)(unsafe.Add(a, uint32(b0)+8)) = aQ*du + du*aR + dv*dw + int64(uint64(dA)>>(uint(z)%64)) + int64(uint64(dB)>>(uint(z)%64))
							*(*int64)(unsafe.Add(a, uint32(b0))) = dz&am | dB<<(uint(z)%64)
							b1 = b + 336
							iV = *(*int64)(unsafe.Add(a, uint32(l0+56)))
							aS = iV ^ 5487137525590930912
							dC = 0
							iW = *(*int64)(unsafe.Add(a, uint32(l0+48)))
							aT = iW ^ -8204357891075471176
							A = 32
							dD = int64(uint64(aT) >> (uint(A) % 64))
							dE = int64(uint64(aS) >> (uint(A) % 64))
							an = 4294967295
							dF = aT & an
							dG = aS & an
							dH = dF * dG
							dI = int64(uint64(dH)>>(uint(A)%64)) + dF*dE
							dJ = dG*dD + dI&an
							*(*int64)(unsafe.Add(a, uint32(b1)+8)) = aS*dC + dC*aT + dD*dE + int64(uint64(dI)>>(uint(A)%64)) + int64(uint64(dJ)>>(uint(A)%64))
							*(*int64)(unsafe.Add(a, uint32(b1))) = dH&an | dJ<<(uint(A)%64)
							b2 = b + 320
							iX = *(*int64)(unsafe.Add(a, uint32(l0+72)))
							aU = iX ^ -6688317018830679928
							dK = 0
							iY = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
							aV = iY ^ -3818837453329782724
							B = 32
							dL = int64(uint64(aV) >> (uint(B) % 64))
							dM = int64(uint64(aU) >> (uint(B) % 64))
							ao = 4294967295
							dN = aV & ao
							dO = aU & ao
							dP = dN * dO
							dQ = int64(uint64(dP)>>(uint(B)%64)) + dN*dM
							dR = dO*dL + dQ&ao
							*(*int64)(unsafe.Add(a, uint32(b2)+8)) = aU*dK + dK*aV + dL*dM + int64(uint64(dQ)>>(uint(B)%64)) + int64(uint64(dR)>>(uint(B)%64))
							*(*int64)(unsafe.Add(a, uint32(b2))) = dP&ao | dR<<(uint(B)%64)
							b3 = b + 304
							iZ = *(*int64)(unsafe.Add(a, uint32(l0+88)))
							aW = iZ ^ -2833645246901970632
							dS = 0
							i0 = *(*int64)(unsafe.Add(a, uint32(l0+80)))
							aX = i0 ^ 5690594596133299313
							C = 32
							dT = int64(uint64(aX) >> (uint(C) % 64))
							dU = int64(uint64(aW) >> (uint(C) % 64))
							ap = 4294967295
							dV = aX & ap
							dW = aW & ap
							dX = dV * dW
							dY = int64(uint64(dX)>>(uint(C)%64)) + dV*dU
							dZ = dW*dT + dY&ap
							*(*int64)(unsafe.Add(a, uint32(b3)+8)) = aW*dS + dS*aX + dT*dU + int64(uint64(dY)>>(uint(C)%64)) + int64(uint64(dZ)>>(uint(C)%64))
							*(*int64)(unsafe.Add(a, uint32(b3))) = dX&ap | dZ<<(uint(C)%64)
							b4 = b + 288
							i1 = *(*int64)(unsafe.Add(a, uint32(l0+104)))
							aY = i1 ^ 2111919702937427193
							d0 = 0
							i2 = *(*int64)(unsafe.Add(a, uint32(l0+96)))
							aZ = i2 ^ 4554437623014685352
							D = 32
							d1 = int64(uint64(aZ) >> (uint(D) % 64))
							d2 = int64(uint64(aY) >> (uint(D) % 64))
							aq = 4294967295
							d3 = aZ & aq
							d4 = aY & aq
							d5 = d3 * d4
							d6 = int64(uint64(d5)>>(uint(D)%64)) + d3*d2
							d7 = d4*d1 + d6&aq
							*(*int64)(unsafe.Add(a, uint32(b4)+8)) = aY*d0 + d0*aZ + d1*d2 + int64(uint64(d6)>>(uint(D)%64)) + int64(uint64(d7)>>(uint(D)%64))
							*(*int64)(unsafe.Add(a, uint32(b4))) = d5&aq | d7<<(uint(D)%64)
							b5 = b + 272
							i3 = *(*int64)(unsafe.Add(a, uint32(l0+120)))
							a0 = i3 ^ 7238261902898274248
							d8 = 0
							i4 = *(*int64)(unsafe.Add(a, uint32(l0+112)))
							a1 = i4 ^ 3556072174620004746
							E = 32
							d9 = int64(uint64(a1) >> (uint(E) % 64))
							ea = int64(uint64(a0) >> (uint(E) % 64))
							ar = 4294967295
							eb = a1 & ar
							ec = a0 & ar
							ed = eb * ec
							ee = int64(uint64(ed)>>(uint(E)%64)) + eb*ea
							ef = ec*d9 + ee&ar
							*(*int64)(unsafe.Add(a, uint32(b5)+8)) = a0*d8 + d8*a1 + d9*ea + int64(uint64(ee)>>(uint(E)%64)) + int64(uint64(ef)>>(uint(E)%64))
							*(*int64)(unsafe.Add(a, uint32(b5))) = ed&ar | ef<<(uint(E)%64)
							i5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
							i6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
							i7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
							i8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
							i9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
							ja = *(*int64)(unsafe.Add(a, uint32(b)+352))
							jb = *(*int64)(unsafe.Add(a, uint32(b)+344))
							jc = *(*int64)(unsafe.Add(a, uint32(b)+336))
							jd = *(*int64)(unsafe.Add(a, uint32(b)+328))
							je = *(*int64)(unsafe.Add(a, uint32(b)+320))
							jf = *(*int64)(unsafe.Add(a, uint32(b)+312))
							jg = *(*int64)(unsafe.Add(a, uint32(b)+304))
							jh = *(*int64)(unsafe.Add(a, uint32(b)+296))
							ji = *(*int64)(unsafe.Add(a, uint32(b)+288))
							jj = *(*int64)(unsafe.Add(a, uint32(b)+280))
							jk = *(*int64)(unsafe.Add(a, uint32(b)+272))
							eg = dd + (i5 ^ i6) + (i7 ^ i8) + (i9 ^ ja) + (jb ^ jc) + (jd ^ je) + (jf ^ jg) + (jh ^ ji) + (jj ^ jk)
							eh = (int64(uint64(eg)>>37) ^ eg) * 1609587791953885689
							ei = int64(uint64(eh)>>32) ^ eh
							if uint32(l1) <= 143 {
								j = ei
							} else {
								b6 = b + 256
								jl = *(*int64)(unsafe.Add(a, uint32(l0+136)))
								a2 = jl ^ 7914194659941938988
								ej = 0
								jm = *(*int64)(unsafe.Add(a, uint32(l0+128)))
								a3 = jm ^ -9150895811085458631
								F = 32
								ek = int64(uint64(a3) >> (uint(F) % 64))
								el = int64(uint64(a2) >> (uint(F) % 64))
								as = 4294967295
								em = a3 & as
								en = a2 & as
								eo = em * en
								ep = int64(uint64(eo)>>(uint(F)%64)) + em*el
								eq = en*ek + ep&as
								*(*int64)(unsafe.Add(a, uint32(b6)+8)) = a2*ej + ej*a3 + ek*el + int64(uint64(ep)>>(uint(F)%64)) + int64(uint64(eq)>>(uint(F)%64))
								*(*int64)(unsafe.Add(a, uint32(b6))) = eo&as | eq<<(uint(F)%64)
								jn = *(*int64)(unsafe.Add(a, uint32(b)+264))
								jo = *(*int64)(unsafe.Add(a, uint32(b)+256))
								er = ei + (jn ^ jo)
								v = int32(uint32(l1) >> 4)
								if v == 9 {
									j = er
								} else {
									b7 = b + 240
									jp = *(*int64)(unsafe.Add(a, uint32(l0+152)))
									a4 = jp ^ -1839215637059881052
									es = 0
									jq = *(*int64)(unsafe.Add(a, uint32(l0+144)))
									a5 = jq ^ -6611157965513653271
									G = 32
									et = int64(uint64(a5) >> (uint(G) % 64))
									eu = int64(uint64(a4) >> (uint(G) % 64))
									at = 4294967295
									ev = a5 & at
									ew = a4 & at
									ex = ev * ew
									ey = int64(uint64(ex)>>(uint(G)%64)) + ev*eu
									ez = ew*et + ey&at
									*(*int64)(unsafe.Add(a, uint32(b7)+8)) = a4*es + es*a5 + et*eu + int64(uint64(ey)>>(uint(G)%64)) + int64(uint64(ez)>>(uint(G)%64))
									*(*int64)(unsafe.Add(a, uint32(b7))) = ex&at | ez<<(uint(G)%64)
									jr = *(*int64)(unsafe.Add(a, uint32(b)+248))
									js = *(*int64)(unsafe.Add(a, uint32(b)+240))
									eA = er + (jr ^ js)
									if v == 10 {
										j = eA
									} else {
										b8 = b + 224
										jt = *(*int64)(unsafe.Add(a, uint32(l0+168)))
										a6 = jt ^ 5046485836271438973
										eB = 0
										ju = *(*int64)(unsafe.Add(a, uint32(l0+160)))
										a7 = ju ^ -3433288310154277810
										H = 32
										eC = int64(uint64(a7) >> (uint(H) % 64))
										eD = int64(uint64(a6) >> (uint(H) % 64))
										au = 4294967295
										eE = a7 & au
										eF = a6 & au
										eG = eE * eF
										eH = int64(uint64(eG)>>(uint(H)%64)) + eE*eD
										eI = eF*eC + eH&au
										*(*int64)(unsafe.Add(a, uint32(b8)+8)) = a6*eB + eB*a7 + eC*eD + int64(uint64(eH)>>(uint(H)%64)) + int64(uint64(eI)>>(uint(H)%64))
										*(*int64)(unsafe.Add(a, uint32(b8))) = eG&au | eI<<(uint(H)%64)
										jv = *(*int64)(unsafe.Add(a, uint32(b)+232))
										jw = *(*int64)(unsafe.Add(a, uint32(b)+224))
										eJ = eA + (jv ^ jw)
										if v == 11 {
											j = eJ
										} else {
											b9 = b + 208
											jx = *(*int64)(unsafe.Add(a, uint32(l0+184)))
											a8 = jx ^ 5920048007935066598
											eK = 0
											jy = *(*int64)(unsafe.Add(a, uint32(l0+176)))
											a9 = jy ^ -8055285457383852172
											I = 32
											eL = int64(uint64(a9) >> (uint(I) % 64))
											eM = int64(uint64(a8) >> (uint(I) % 64))
											av = 4294967295
											eN = a9 & av
											eO = a8 & av
											eP = eN * eO
											eQ = int64(uint64(eP)>>(uint(I)%64)) + eN*eM
											eR = eO*eL + eQ&av
											*(*int64)(unsafe.Add(a, uint32(b9)+8)) = a8*eK + eK*a9 + eL*eM + int64(uint64(eQ)>>(uint(I)%64)) + int64(uint64(eR)>>(uint(I)%64))
											*(*int64)(unsafe.Add(a, uint32(b9))) = eP&av | eR<<(uint(I)%64)
											jz = *(*int64)(unsafe.Add(a, uint32(b)+216))
											jA = *(*int64)(unsafe.Add(a, uint32(b)+208))
											eS = eJ + (jz ^ jA)
											if v == 12 {
												j = eS
											} else {
												ca = 192
												cb = b + ca
												jB = *(*int64)(unsafe.Add(a, uint32(l0+200)))
												ba = jB ^ 5216419214072683403
												eT = 0
												jC = *(*int64)(unsafe.Add(a, uint32(l0+ca)))
												bb = jC ^ 7336514198459093435
												J = 32
												eU = int64(uint64(bb) >> (uint(J) % 64))
												eV = int64(uint64(ba) >> (uint(J) % 64))
												aw = 4294967295
												eW = bb & aw
												eX = ba & aw
												eY = eW * eX
												eZ = int64(uint64(eY)>>(uint(J)%64)) + eW*eV
												e0 = eX*eU + eZ&aw
												*(*int64)(unsafe.Add(a, uint32(cb)+8)) = ba*eT + eT*bb + eU*eV + int64(uint64(eZ)>>(uint(J)%64)) + int64(uint64(e0)>>(uint(J)%64))
												*(*int64)(unsafe.Add(a, uint32(cb))) = eY&aw | e0<<(uint(J)%64)
												jD = *(*int64)(unsafe.Add(a, uint32(b)+200))
												jE = *(*int64)(unsafe.Add(a, uint32(b)+192))
												e1 = eS + (jD ^ jE)
												if v == 13 {
													j = e1
												} else {
													cc = b + 176
													jF = *(*int64)(unsafe.Add(a, uint32(l0+216)))
													bc = jF ^ 8573350489219836230
													e2 = 0
													jG = *(*int64)(unsafe.Add(a, uint32(l0+208)))
													bd = jG ^ -1217880312389983593
													K = 32
													e3 = int64(uint64(bd) >> (uint(K) % 64))
													e4 = int64(uint64(bc) >> (uint(K) % 64))
													ax = 4294967295
													e5 = bd & ax
													e6 = bc & ax
													e7 = e5 * e6
													e8 = int64(uint64(e7)>>(uint(K)%64)) + e5*e4
													e9 = e6*e3 + e8&ax
													*(*int64)(unsafe.Add(a, uint32(cc)+8)) = bc*e2 + e2*bd + e3*e4 + int64(uint64(e8)>>(uint(K)%64)) + int64(uint64(e9)>>(uint(K)%64))
													*(*int64)(unsafe.Add(a, uint32(cc))) = e7&ax | e9<<(uint(K)%64)
													jH = *(*int64)(unsafe.Add(a, uint32(b)+184))
													jI = *(*int64)(unsafe.Add(a, uint32(b)+176))
													fa = e1 + (jH ^ jI)
													if v == 14 {
														j = fa
													} else {
														cd = b + 160
														jJ = *(*int64)(unsafe.Add(a, uint32(l0+232)))
														be = jJ ^ -2282891677615274041
														fb = 0
														jK = *(*int64)(unsafe.Add(a, uint32(l0+224)))
														bf = jK ^ -4909775443879730369
														L = 32
														fc = int64(uint64(bf) >> (uint(L) % 64))
														fd = int64(uint64(be) >> (uint(L) % 64))
														ay = 4294967295
														fe = bf & ay
														ff = be & ay
														fg = fe * ff
														fh = int64(uint64(fg)>>(uint(L)%64)) + fe*fd
														fi = ff*fc + fh&ay
														*(*int64)(unsafe.Add(a, uint32(cd)+8)) = be*fb + fb*bf + fc*fd + int64(uint64(fh)>>(uint(L)%64)) + int64(uint64(fi)>>(uint(L)%64))
														*(*int64)(unsafe.Add(a, uint32(cd))) = fg&ay | fi<<(uint(L)%64)
														jL = *(*int64)(unsafe.Add(a, uint32(b)+168))
														jM = *(*int64)(unsafe.Add(a, uint32(b)+160))
														j = fa + (jL ^ jM)
													}
												}
											}
										}
									}
								}
							}
							ce = b + 144
							cf = l0 + l1
							jN = *(*int64)(unsafe.Add(a, uint32(cf-8)))
							bg = jN ^ -1453760514566526364
							fj = 0
							jO = *(*int64)(unsafe.Add(a, uint32(cf-16)))
							bh = jO ^ 8320639771003045937
							N = 32
							fk = int64(uint64(bh) >> (uint(N) % 64))
							fl = int64(uint64(bg) >> (uint(N) % 64))
							az = 4294967295
							fm = bh & az
							fn = bg & az
							fo = fm * fn
							fp = int64(uint64(fo)>>(uint(N)%64)) + fm*fl
							fq = fn*fk + fp&az
							*(*int64)(unsafe.Add(a, uint32(ce)+8)) = bg*fj + fj*bh + fk*fl + int64(uint64(fp)>>(uint(N)%64)) + int64(uint64(fq)>>(uint(N)%64))
							*(*int64)(unsafe.Add(a, uint32(ce))) = fo&az | fq<<(uint(N)%64)
							jP = *(*int64)(unsafe.Add(a, uint32(b)+152))
							jQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
							W = j + (jP ^ jQ)
						} else {
							cg = b + 112
							ch = l1 - 1
							ad = ch & -32
							jR = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
							ac = int32(uint32(ch) >> 5)
							ci = ac << 4
							cj = l0 + ci
							jS = *(*int64)(unsafe.Add(a, uint32(cj+8)))
							bi = jR ^ jS
							fr = 0
							jT = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
							jU = *(*int64)(unsafe.Add(a, uint32(cj)))
							bj = jT ^ jU
							O = 32
							fs = int64(uint64(bj) >> (uint(O) % 64))
							ft = int64(uint64(bi) >> (uint(O) % 64))
							aA = 4294967295
							fu = bj & aA
							fv = bi & aA
							fw = fu * fv
							fx = int64(uint64(fw)>>(uint(O)%64)) + fu*ft
							fy = fv*fs + fx&aA
							*(*int64)(unsafe.Add(a, uint32(cg)+8)) = bi*fr + fr*bj + fs*ft + int64(uint64(fx)>>(uint(O)%64)) + int64(uint64(fy)>>(uint(O)%64))
							*(*int64)(unsafe.Add(a, uint32(cg))) = fw&aA | fy<<(uint(O)%64)
							ck = b + 128
							jV = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
							ae = l0 + l1
							cl = ae - ci
							jW = *(*int64)(unsafe.Add(a, uint32(cl-8)))
							bk = jV ^ jW
							fz = 0
							jX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[98])))
							jY = *(*int64)(unsafe.Add(a, uint32(cl-16)))
							bl = jX ^ jY
							P = 32
							fA = int64(uint64(bl) >> (uint(P) % 64))
							fB = int64(uint64(bk) >> (uint(P) % 64))
							aB = 4294967295
							fC = bl & aB
							fD = bk & aB
							fE = fC * fD
							fF = int64(uint64(fE)>>(uint(P)%64)) + fC*fB
							fG = fD*fA + fF&aB
							*(*int64)(unsafe.Add(a, uint32(ck)+8)) = bk*fz + fz*bl + fA*fB + int64(uint64(fF)>>(uint(P)%64)) + int64(uint64(fG)>>(uint(P)%64))
							*(*int64)(unsafe.Add(a, uint32(ck))) = fE&aB | fG<<(uint(P)%64)
							jZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
							j0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
							j1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
							j2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
							fH = dd + (jZ ^ j0) + (j1 ^ j2)
							if ac == 0 {
								W = fH
							} else {
								cm = b + 96
								aI = ac - 1
								af = aI << 5
								j3 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
								cn = aI << 4
								co = l0 + cn
								j4 = *(*int64)(unsafe.Add(a, uint32(co+8)))
								bm = j3 ^ j4
								fI = 0
								j5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
								j6 = *(*int64)(unsafe.Add(a, uint32(co)))
								bn = j5 ^ j6
								Q = 32
								fJ = int64(uint64(bn) >> (uint(Q) % 64))
								fK = int64(uint64(bm) >> (uint(Q) % 64))
								aC = 4294967295
								fL = bn & aC
								fM = bm & aC
								fN = fL * fM
								fO = int64(uint64(fN)>>(uint(Q)%64)) + fL*fK
								fP = fM*fJ + fO&aC
								*(*int64)(unsafe.Add(a, uint32(cm)+8)) = bm*fI + fI*bn + fJ*fK + int64(uint64(fO)>>(uint(Q)%64)) + int64(uint64(fP)>>(uint(Q)%64))
								*(*int64)(unsafe.Add(a, uint32(cm))) = fN&aC | fP<<(uint(Q)%64)
								cp = b + 80
								j7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
								cq = ae - cn
								j8 = *(*int64)(unsafe.Add(a, uint32(cq-8)))
								bo = j7 ^ j8
								fQ = 0
								j9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[98])))
								ka = *(*int64)(unsafe.Add(a, uint32(cq-16)))
								bp = j9 ^ ka
								R = 32
								fR = int64(uint64(bp) >> (uint(R) % 64))
								fS = int64(uint64(bo) >> (uint(R) % 64))
								aD = 4294967295
								fT = bp & aD
								fU = bo & aD
								fV = fT * fU
								fW = int64(uint64(fV)>>(uint(R)%64)) + fT*fS
								fX = fU*fR + fW&aD
								*(*int64)(unsafe.Add(a, uint32(cp)+8)) = bo*fQ + fQ*bp + fR*fS + int64(uint64(fW)>>(uint(R)%64)) + int64(uint64(fX)>>(uint(R)%64))
								*(*int64)(unsafe.Add(a, uint32(cp))) = fV&aD | fX<<(uint(R)%64)
								kb = *(*int64)(unsafe.Add(a, uint32(b)+104))
								kc = *(*int64)(unsafe.Add(a, uint32(b)+96))
								kd = *(*int64)(unsafe.Add(a, uint32(b)+88))
								ke = *(*int64)(unsafe.Add(a, uint32(b)+80))
								fY = fH + (kb ^ kc) + (kd ^ ke)
								if aI == 0 {
									W = fY
								} else {
									cr = b - -64
									aJ = ac - 2
									ag = aJ << 5
									kf = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
									cs = aJ << 4
									ct = l0 + cs
									kg = *(*int64)(unsafe.Add(a, uint32(ct+8)))
									bq = kf ^ kg
									fZ = 0
									kh = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
									ki = *(*int64)(unsafe.Add(a, uint32(ct)))
									br = kh ^ ki
									S = 32
									f0 = int64(uint64(br) >> (uint(S) % 64))
									f1 = int64(uint64(bq) >> (uint(S) % 64))
									aE = 4294967295
									f2 = br & aE
									f3 = bq & aE
									f4 = f2 * f3
									f5 = int64(uint64(f4)>>(uint(S)%64)) + f2*f1
									f6 = f3*f0 + f5&aE
									*(*int64)(unsafe.Add(a, uint32(cr)+8)) = bq*fZ + fZ*br + f0*f1 + int64(uint64(f5)>>(uint(S)%64)) + int64(uint64(f6)>>(uint(S)%64))
									*(*int64)(unsafe.Add(a, uint32(cr))) = f4&aE | f6<<(uint(S)%64)
									cu = b + 48
									kj = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[97])))
									cv = ae - cs
									kk = *(*int64)(unsafe.Add(a, uint32(cv-8)))
									bs = kj ^ kk
									f7 = 0
									kl = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
									km = *(*int64)(unsafe.Add(a, uint32(cv-16)))
									bt = kl ^ km
									T = 32
									f8 = int64(uint64(bt) >> (uint(T) % 64))
									f9 = int64(uint64(bs) >> (uint(T) % 64))
									aF = 4294967295
									ga = bt & aF
									gb = bs & aF
									gc = ga * gb
									gd = int64(uint64(gc)>>(uint(T)%64)) + ga*f9
									ge = gb*f8 + gd&aF
									*(*int64)(unsafe.Add(a, uint32(cu)+8)) = bs*f7 + f7*bt + f8*f9 + int64(uint64(gd)>>(uint(T)%64)) + int64(uint64(ge)>>(uint(T)%64))
									*(*int64)(unsafe.Add(a, uint32(cu))) = gc&aF | ge<<(uint(T)%64)
									kn = *(*int64)(unsafe.Add(a, uint32(b)+72))
									ko = *(*int64)(unsafe.Add(a, uint32(b)+64))
									kp = *(*int64)(unsafe.Add(a, uint32(b)+56))
									kq = *(*int64)(unsafe.Add(a, uint32(b)+48))
									gf = fY + (kn ^ ko) + (kp ^ kq)
									if aJ == 0 {
										W = gf
									} else {
										cw = b + 32
										cx = ac - 3
										ah = cx << 5
										kr = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
										cy = cx << 4
										cz = l0 + cy
										ks = *(*int64)(unsafe.Add(a, uint32(cz+8)))
										bu = kr ^ ks
										gg = 0
										kt = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[96])))
										ku = *(*int64)(unsafe.Add(a, uint32(cz)))
										bv = kt ^ ku
										U = 32
										gh = int64(uint64(bv) >> (uint(U) % 64))
										gi = int64(uint64(bu) >> (uint(U) % 64))
										aG = 4294967295
										gj = bv & aG
										gk = bu & aG
										gl = gj * gk
										gm = int64(uint64(gl)>>(uint(U)%64)) + gj*gi
										gn = gk*gh + gm&aG
										*(*int64)(unsafe.Add(a, uint32(cw)+8)) = bu*gg + gg*bv + gh*gi + int64(uint64(gm)>>(uint(U)%64)) + int64(uint64(gn)>>(uint(U)%64))
										*(*int64)(unsafe.Add(a, uint32(cw))) = gl&aG | gn<<(uint(U)%64)
										cA = 16
										cB = b + cA
										kv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
										cC = ae - cy
										kw = *(*int64)(unsafe.Add(a, uint32(cC-8)))
										bw = kv ^ kw
										gp = 0
										kx = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
										ky = *(*int64)(unsafe.Add(a, uint32(cC-cA)))
										bx = kx ^ ky
										V = 32
										gq = int64(uint64(bx) >> (uint(V) % 64))
										gr = int64(uint64(bw) >> (uint(V) % 64))
										aH = 4294967295
										gs = bx & aH
										gt = bw & aH
										gu = gs * gt
										gv = int64(uint64(gu)>>(uint(V)%64)) + gs*gr
										gw = gt*gq + gv&aH
										*(*int64)(unsafe.Add(a, uint32(cB)+8)) = bw*gp + gp*bx + gq*gr + int64(uint64(gv)>>(uint(V)%64)) + int64(uint64(gw)>>(uint(V)%64))
										*(*int64)(unsafe.Add(a, uint32(cB))) = gu&aH | gw<<(uint(V)%64)
										kz = *(*int64)(unsafe.Add(a, uint32(b)+40))
										kA = *(*int64)(unsafe.Add(a, uint32(b)+32))
										kB = *(*int64)(unsafe.Add(a, uint32(b)+24))
										kC = *(*int64)(unsafe.Add(a, uint32(b)+16))
										W = gf + (kz ^ kA) + (kB ^ kC)
									}
								}
							}
						}
						gx = (W ^ int64(uint64(W)>>37)) * 1609587791953885689
						ab = int64(uint64(gx)>>32) ^ gx
					} else {
						cD = l1 - 1
						cE = cD & -1024
						cF = int32(uint32(cD) >> 10)
						if cF == 0 {
							bG = 3266489917
							bH = -7046029288634856825
							bI = -4417276706812531889
							bJ = 1609587929392839161
							bK = -8796714831421723037
							bL = 2246822519
							bM = 2870177450012600261
							bN = 2654435761
						} else {
							gy = 3266489917
							gz = -7046029288634856825
							gA = -4417276706812531889
							gB = 1609587929392839161
							gC = -8796714831421723037
							gD = 2246822519
							gE = 2870177450012600261
							gF = 2654435761
							aK = l0
							cG = bW
							for {
								c--
								if c < 0 {
									c = base.StepsOut(m, c)
								}
								gG = gy
								gH = gz
								gI = gA
								gJ = gB
								gK = gC
								gL = gD
								gM = gE
								gN = gF
								e = aK
								f = 0
								for {
									c--
									if c < 0 {
										c = base.StepsOut(m, c)
									}
									gO = *(*int64)(unsafe.Add(a, uint32(e+48)))
									gP = *(*int64)(unsafe.Add(a, uint32(e+56)))
									kD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
									gQ = gP ^ kD
									k = 4294967295
									l = 32
									by = gO + gN + gQ&k*int64(uint64(gQ)>>(uint(l)%64))
									kE = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
									gR = kE ^ gO
									bz = gP + gM + gR&k*int64(uint64(gR)>>(uint(l)%64))
									gS = *(*int64)(unsafe.Add(a, uint32(e+32)))
									gT = *(*int64)(unsafe.Add(a, uint32(e+40)))
									kF = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
									gU = gT ^ kF
									bA = gS + gL + gU&k*int64(uint64(gU)>>(uint(l)%64))
									kG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
									gV = kG ^ gS
									bB = gT + gK + gV&k*int64(uint64(gV)>>(uint(l)%64))
									gW = *(*int64)(unsafe.Add(a, uint32(e+16)))
									gX = *(*int64)(unsafe.Add(a, uint32(e+24)))
									kH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
									gY = gX ^ kH
									bC = gW + gJ + gY&k*int64(uint64(gY)>>(uint(l)%64))
									kI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
									gZ = kI ^ gW
									bD = gI + gX + gZ&k*int64(uint64(gZ)>>(uint(l)%64))
									g0 = *(*int64)(unsafe.Add(a, uint32(e)))
									cH = 8
									g1 = *(*int64)(unsafe.Add(a, uint32(e+cH)))
									kJ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
									g2 = g1 ^ kJ
									bE = g0 + gH + g2&k*int64(uint64(g2)>>(uint(l)%64))
									kK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
									g3 = kK ^ g0
									bF = gG + g1 + g3&k*int64(uint64(g3)>>(uint(l)%64))
									cI = f + cH
									if cI != 128 {
										gG = bF
										gH = bE
										gI = bD
										gJ = bC
										gK = bB
										gL = bA
										gM = bz
										gN = by
										e = e - -64
										f = cI
										continue
									}
									break
									break
								}
								n = 47
								o = 2654435761
								g4 = (by ^ int64(uint64(by)>>(uint(n)%64)) ^ 9097354517224871855) * o
								g5 = (bz ^ int64(uint64(bz)>>(uint(n)%64)) ^ 2883454493032893253) * o
								g6 = (bA ^ int64(uint64(bA)>>(uint(n)%64)) ^ -3588858202114426737) * o
								g7 = (bB ^ int64(uint64(bB)>>(uint(n)%64)) ^ -242834301215959509) * o
								g8 = (bC ^ int64(uint64(bC)>>(uint(n)%64)) ^ -7032137544937171245) * o
								g9 = (bD ^ int64(uint64(bD)>>(uint(n)%64)) ^ 5321830579834785047) * o
								ha = (bE ^ int64(uint64(bE)>>(uint(n)%64)) ^ -1485321483350670907) * o
								hb = (bF ^ int64(uint64(bF)>>(uint(n)%64)) ^ -4329134394285701654) * o
								cJ = cG + 1
								if cJ != cF {
									gy = hb
									gz = ha
									gA = g9
									gB = g8
									gC = g7
									gD = g6
									gE = g5
									gF = g4
									aK = aK + 1024
									cG = cJ
									continue
								}
								break
								break
							}
							bG = hb
							bH = ha
							bI = g9
							bJ = g8
							bK = g7
							bL = g6
							bM = g5
							bN = g4
						}
						cK = int32(uint32(l1+(cE^-1)) >> 6)
						if cK != 0 {
							hc = bG
							hd = bH
							he = bI
							hf = bJ
							hg = bK
							hh = bL
							hi = bM
							hj = bN
							g = l0 + cE
							h = 0
							for {
								c--
								if c < 0 {
									c = base.StepsOut(m, c)
								}
								hk = *(*int64)(unsafe.Add(a, uint32(g+48)))
								hl = *(*int64)(unsafe.Add(a, uint32(g+56)))
								kL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
								hm = hl ^ kL
								p = 4294967295
								q = 32
								hn = hk + hj + hm&p*int64(uint64(hm)>>(uint(q)%64))
								kM = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
								ho = kM ^ hk
								hp = hl + hi + ho&p*int64(uint64(ho)>>(uint(q)%64))
								hq = *(*int64)(unsafe.Add(a, uint32(g+32)))
								hr = *(*int64)(unsafe.Add(a, uint32(g+40)))
								kN = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
								hs = hr ^ kN
								ht = hq + hh + hs&p*int64(uint64(hs)>>(uint(q)%64))
								kO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
								hu = kO ^ hq
								hv = hr + hg + hu&p*int64(uint64(hu)>>(uint(q)%64))
								hw = *(*int64)(unsafe.Add(a, uint32(g+16)))
								hx = *(*int64)(unsafe.Add(a, uint32(g+24)))
								kP = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
								hy = hx ^ kP
								hz = hw + hf + hy&p*int64(uint64(hy)>>(uint(q)%64))
								kQ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
								hA = kQ ^ hw
								hB = he + hx + hA&p*int64(uint64(hA)>>(uint(q)%64))
								hC = *(*int64)(unsafe.Add(a, uint32(g)))
								cL = 8
								hD = *(*int64)(unsafe.Add(a, uint32(g+cL)))
								kR = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
								hE = hD ^ kR
								hF = hC + hd + hE&p*int64(uint64(hE)>>(uint(q)%64))
								kS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
								hG = kS ^ hC
								hH = hc + hD + hG&p*int64(uint64(hG)>>(uint(q)%64))
								cM = h + cL
								if cK<<3 != cM {
									hc = hH
									hd = hF
									he = hB
									hf = hz
									hg = hv
									hh = ht
									hi = hp
									hj = hn
									g = g - -64
									h = cM
									continue
								}
								break
								break
							}
							hI = hH
							hJ = hF
							hK = hB
							hL = hz
							hM = hv
							hN = ht
							hO = hp
							hP = hn
						} else {
							hI = bG
							hJ = bH
							hK = bI
							hL = bJ
							hM = bK
							hN = bL
							hO = bM
							hP = bN
						}
						cN = b + 448
						i = l0 + l1
						hQ = *(*int64)(unsafe.Add(a, uint32(i+-64)))
						hR = *(*int64)(unsafe.Add(a, uint32(i-56)))
						hS = hR ^ -4196251135427498811
						X = 4294967295
						r = 32
						bO = hQ + hJ + hS&X*int64(uint64(hS)>>(uint(r)%64)) ^ -6611157965513653271
						hT = 0
						hU = hQ ^ -1556992608276218209
						bP = hI + hR + hU&X*int64(uint64(hU)>>(uint(r)%64)) ^ 7914194659941938988
						hV = int64(uint64(bP) >> (uint(r) % 64))
						hW = int64(uint64(bO) >> (uint(r) % 64))
						hX = bP & X
						hY = bO & X
						hZ = hX * hY
						h0 = int64(uint64(hZ)>>(uint(r)%64)) + hX*hW
						h1 = hY*hV + h0&X
						*(*int64)(unsafe.Add(a, uint32(cN)+8)) = bO*hT + hT*bP + hV*hW + int64(uint64(h0)>>(uint(r)%64)) + int64(uint64(h1)>>(uint(r)%64))
						*(*int64)(unsafe.Add(a, uint32(cN))) = hZ&X | h1<<(uint(r)%64)
						cO = b + 432
						h2 = *(*int64)(unsafe.Add(a, uint32(i-48)))
						h3 = *(*int64)(unsafe.Add(a, uint32(i-40)))
						h4 = h3 ^ -3221803331004277491
						Y = 4294967295
						s = 32
						bQ = h2 + hL + h4&Y*int64(uint64(h4)>>(uint(s)%64)) ^ -3433288310154277810
						h5 = 0
						h6 = h2 ^ 1723580219865931905
						bR = h3 + hK + h6&Y*int64(uint64(h6)>>(uint(s)%64)) ^ -1839215637059881052
						h7 = int64(uint64(bR) >> (uint(s) % 64))
						h8 = int64(uint64(bQ) >> (uint(s) % 64))
						h9 = bR & Y
						ia = bQ & Y
						ib = h9 * ia
						ic = int64(uint64(ib)>>(uint(s)%64)) + h9*h8
						id = ia*h7 + ic&Y
						*(*int64)(unsafe.Add(a, uint32(cO)+8)) = bQ*h5 + h5*bR + h7*h8 + int64(uint64(ic)>>(uint(s)%64)) + int64(uint64(id)>>(uint(s)%64))
						*(*int64)(unsafe.Add(a, uint32(cO))) = ib&Y | id<<(uint(s)%64)
						cP = b + 416
						ie = *(*int64)(unsafe.Add(a, uint32(i-32)))
						ig = *(*int64)(unsafe.Add(a, uint32(i-24)))
						ih = ig ^ -8071399103737053674
						Z = 4294967295
						t = 32
						bS = ie + hN + ih&Z*int64(uint64(ih)>>(uint(t)%64)) ^ -8055285457383852172
						ii = 0
						ij = ie ^ 3143064850383918358
						bT = ig + hM + ij&Z*int64(uint64(ij)>>(uint(t)%64)) ^ 5046485836271438973
						ik = int64(uint64(bT) >> (uint(t) % 64))
						il = int64(uint64(bS) >> (uint(t) % 64))
						im = bT & Z
						in = bS & Z
						io = im * in
						ip = int64(uint64(io)>>(uint(t)%64)) + im*il
						iq = in*ik + ip&Z
						*(*int64)(unsafe.Add(a, uint32(cP)+8)) = bS*ii + ii*bT + ik*il + int64(uint64(ip)>>(uint(t)%64)) + int64(uint64(iq)>>(uint(t)%64))
						*(*int64)(unsafe.Add(a, uint32(cP))) = io&Z | iq<<(uint(t)%64)
						cQ = b + 400
						ir = *(*int64)(unsafe.Add(a, uint32(i-16)))
						is = *(*int64)(unsafe.Add(a, uint32(i-8)))
						it = is ^ -5825401622958753077
						aa = 4294967295
						u = 32
						bU = ir + hP + it&aa*int64(uint64(it)>>(uint(u)%64)) ^ 7336514198459093435
						iu = 0
						iv = ir ^ 5030012605302946040
						bV = is + hO + iv&aa*int64(uint64(iv)>>(uint(u)%64)) ^ 5920048007935066598
						iw = int64(uint64(bV) >> (uint(u) % 64))
						ix = int64(uint64(bU) >> (uint(u) % 64))
						iy = bV & aa
						iz = bU & aa
						iA = iy * iz
						iB = int64(uint64(iA)>>(uint(u)%64)) + iy*ix
						iC = iz*iw + iB&aa
						*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = bU*iu + iu*bV + iw*ix + int64(uint64(iB)>>(uint(u)%64)) + int64(uint64(iC)>>(uint(u)%64))
						*(*int64)(unsafe.Add(a, uint32(cQ))) = iA&aa | iC<<(uint(u)%64)
						kT = *(*int64)(unsafe.Add(a, uint32(b)+456))
						kU = *(*int64)(unsafe.Add(a, uint32(b)+448))
						kV = *(*int64)(unsafe.Add(a, uint32(b)+440))
						kW = *(*int64)(unsafe.Add(a, uint32(b)+432))
						kX = *(*int64)(unsafe.Add(a, uint32(b)+424))
						kY = *(*int64)(unsafe.Add(a, uint32(b)+416))
						kZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
						k0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
						iD = base.I64_extend_i32_u(l1)*-7046029288634856825 + (kT ^ kU) + (kV ^ kW) + (kX ^ kY) + (kZ ^ k0)
						iE = (int64(uint64(iD)>>37) ^ iD) * 1609587791953885689
						ab = int64(uint64(iE)>>32) ^ iE
					}
				}
			}
		}
	}
	m.G0 = b + 464
	m.StepsLeft = c
	return ab
}
func Fn9670(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = bn + x*-24
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[104])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 18671736
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+18671728+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
