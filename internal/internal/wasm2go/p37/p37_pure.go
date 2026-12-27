package p37

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p27"
	"math"
	"unsafe"
)

func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, i5, i6, i7, i8, i9, S, ja, jb, jc, jd, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, bK, s, ao, ft, bL, fu, be, aX, aY, aZ int32
	var aa, v, w, x, t, jp, jq, jr, js, jt, ju, jv, c, jw, jx, fv int32
	var bM, y, jy, jz, fw, fx, fy, da, jA, bN, db, jB, fz, fA, jC, jD int32
	var dc, dd, jE, de, df, jF, jG, fB, jH, fC, K, fD, F, jI, bO, jJ int32
	var jK, dg, fE, fF, dh, av, at, aw, aM, ax, jL, jM, jN, fG, di, fH int32
	var dj, jO, fI, fJ, fK, bf, fL, fM, jP, fN, jQ, jR, fO, a0, jS, bP int32
	var fP, fQ, jT, dk, dl, dm, dn, bg, jU, do, bQ, dp, bR, bS, bT, bU int32
	var jV, fR, jW, jX, dq, jY, fS, fT, dr, fU, ds, aN, jZ, j0, bV, a1 int32
	var bh, j1, fV, j2, j3, aO, j4, bi, dt, fW, bW, bX, bY, j5, fX, j6 int32
	var j7, du, j8, dv, dw, dx, dy, dz, dA, j9, ka, bZ, kb, kc, kd, b0 int32
	var b1, dB, fY, dC, b2, b3, ke, b4, kf, kg, kh, dD, ki, fZ, dE, dF int32
	var dG, dH, dI, dJ, kj, kk, b5, kl, km, kn, a2, ap, a3, P, T, N int32
	var U, ko, kp, f0, bj, bk, ay, kq, f1, kr, ks, I, kt, f2, ku, dK int32
	var kv, kw, kx, ky, kz, dL, kA, kB, kC, dM, dN, b6, kD, kE, kF, kG int32
	var kH, kI, kJ, dO, kK, kL, f3, kM, kN, b7, kO, f4, f5, kP, kQ, b8 int32
	var kR, kS, f6, kT, f7, kU, f8, f9, kV, kW, kX, kY, kZ, k0, dP, k1 int32
	var k2, k3, ga, k4, az, k5, k6, b9, k7, gb, gc, gd, dQ, k8, k9, ge int32
	var la, lb, lc, ca, cb, ld, le, lf, dR, lg, cc, bl, bm, cd, lh, gf int32
	var li, gg, bn, aP, bo, aA, lj, gh, lk, ll, J, lm, gi, ln, dS, lo int32
	var lp, lq, lr, ls, dT, lt, lu, lv, dU, dV, ce, lw, lx, ly, lz, lA int32
	var lB, lC, dW, lD, lE, gj, lF, lG, cf, lH, gk, gl, lI, lJ, cg, lK int32
	var lL, gm, lM, gn, lN, gp, gq, lO, lP, lQ, lR, lS, lT, dX, lU, lV int32
	var lW, gr, lX, aB, lY, lZ, ch, l3, gs, gt, gu, dY, l4, l5, gv, l6 int32
	var gw, l7, ci, cj, l8, l9, ma, dZ, mb, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, mc, d9, gx, gy, gz, aq, ad, ar, E, u, X, ab, A, H int32
	var md, gA, gB, me, ck, ea, mf, mg, mh, z, gC, mi, gD, eb, mj, mk int32
	var ml, L, mm, mn, mo, mp, mq, mr, cl, cm, aC, ms, gE, mt, mu, mv int32
	var mw, mx, ec, my, mz, mA, cn, co, gF, mB, mC, mD, mE, mF, mG, mH int32
	var gG, mI, mJ, gH, bp, mK, gI, mL, mM, ed, mN, mO, mP, mQ, gJ, mR int32
	var mS, gK, ee, mT, mU, mV, mW, mX, mY, ef, mZ, m0, m1, gL, m2, cp int32
	var m3, cq, m4, m5, m6, m7, m8, cr, bq, m9, eg, na, nb, nc, nd, ne int32
	var br, nf, ng, nh, ni, nj, ah, bs, aD, gM, cs, nk, nl, nm, nn, no int32
	var np, nq, bt, nr, bu, ns, ct, eh, ei, ej, ek, nt, gN, nu, nv, a4 int32
	var nw, gO, nx, aE, bv, ny, nz, nA, gP, nB, nC, gQ, nD, el, nE, nF int32
	var cu, nG, nH, nI, gR, gS, nJ, a5, bw, bx, nK, nL, nM, cv, cw, cx int32
	var cy, nN, nO, nP, nQ, nR, nS, by, nT, nU, nV, cz, nW, em, nX, a6 int32
	var gT, nY, en, eo, nZ, n0, n1, n2, n3, n4, n5, n6, cA, n7, n8, n9 int32
	var oa, ob, oc, od, oe, gU, gV, of, og, gW, oh, oi, oj, ok, ol, om int32
	var gX, on, oo, op, oq, or, gY, os, gZ, cB, bz, ot, g0, ou, ov, V int32
	var ow, g1, ox, oy, ep, oz, oA, oB, oC, oD, eq, oE, oF, oG, er, es int32
	var cC, oH, oI, oJ, oK, oL, oM, oN, et, oO, oP, g2, oQ, oR, cD, oS int32
	var g3, g4, oT, oU, cE, oV, oW, g5, oX, g6, oY, g7, g8, oZ, o0, o1 int32
	var o2, o3, o4, eu, o5, o6, o7, g9, o8, au, o9, pa, cF, pb, ha, hb int32
	var hc, ev, pc, pd, aF, pe, pf, pg, Q, ph, pi, cG, pj, cH, pk, pl int32
	var cI, pm, pn, po, D, pp, cJ, C, pq, hd, he, pr, ew, ps, pt, pu int32
	var pv, pw, ex, px, py, pz, bA, hf, hg, pA, pB, pC, pD, pE, pF, pG int32
	var ey, pH, pI, pJ, cK, ez, pK, hh, pL, pM, ai, pN, pO, pP, hi, pQ int32
	var pR, hj, hk, eA, hl, pS, hm, hn, ho, hp, pT, pU, pV, pW, pX, pY int32
	var eB, pZ, p0, p1, hq, p2, hr, eC, B, p3, p4, Y, p5, p6, hs, ht int32
	var hu, hv, eD, p7, eE, cL, hw, cM, eF, a7, p8, eG, p9, qa, qb, qc int32
	var qd, a8, qe, qf, qg, qh, qi, qj, aQ, cN, eH, cO, hx, hy, qk, ql int32
	var qm, qn, qo, qp, qq, hz, qr, qs, hA, cP, ac, qt, hB, hC, qu, hD int32
	var eI, eJ, eK, qv, hE, qw, qx, eL, qy, qz, qA, eM, qB, qC, qD, qE int32
	var qF, qG, qH, a9, qI, qJ, qK, hF, qL, hG, qM, qN, cQ, ba, qO, cR int32
	var qP, qQ, cS, qR, qS, qT, cT, qU, qV, qW, hH, cU, bB, aG, G, qX int32
	var qY, qZ, bb, q0, q1, q2, bC, q3, q4, q5, aH, q6, q7, q8, R, q9 int32
	var hI, hJ, hK, eN, aR, hL, cV, cW, ae, O, ra, eO, bD, hM, rb, eP int32
	var hN, eQ, rc, hO, hP, hQ, hR, hS, eR, aS, rd, re, hT, rf, hU, hV int32
	var hW, eS, eT, eU, hX, hY, bE, rg, bc, aj, bF, cX, rh, ri, rj, aI int32
	var rk, rl, hZ, rm, eV, rn, ro, rp, rq, rr, eW, rs, rt, ru, bG, h0 int32
	var h1, rv, rw, rx, ry, rz, rA, rB, eX, rC, rD, rE, cY, eY, rF, h2 int32
	var rG, rH, ak, rI, rJ, rK, h3, rL, rM, h4, h5, eZ, h6, rN, h7, h8 int32
	var h9, ia, rO, rP, rQ, rR, rS, rT, e0, rU, rV, rW, ib, rX, ic, id int32
	var aT, rY, ie, cZ, aJ, ig, rZ, r0, e1, r1, r2, r3, r4, r5, e2, r6 int32
	var r7, r8, bH, ih, ii, r9, sa, sb, sc, sd, se, sf, e3, sg, sh, si int32
	var c0, e4, sj, ij, sk, sl, al, sm, sn, so, ik, sp, sq, il, im, e5 int32
	var in, sr, io, ip, iq, ir, ss, st, su, sv, sw, sx, e6, sy, sz, sA int32
	var is, sB, it, c1, sC, sD, sE, bd, sF, sG, sH, sI, c2, sJ, bI, af int32
	var aU, aK, am, ag, sK, sL, sM, as, sN, sO, iu, iv, sP, sQ, sR, aL int32
	var sS, c3, sT, iw, ix, sU, e7, sV, sW, sX, sY, sZ, e8, s0, s1, s2 int32
	var bJ, iy, iz, s3, s4, s5, s6, s7, s8, s9, e9, ta, tb, tc, c4, fa int32
	var td, iA, te, tf, an, tg, th, ti, iB, tj, tk, iC, iD, fb, iE, tl int32
	var iF, iG, iH, iI, tm, tn, to, tp, tq, tr, fc, ts, tt, tu, iJ, tv int32
	var iK, fd, aV, tw, iL, tx, ty, c5, tz, tA, tB, c6, tC, tD, tE, c7 int32
	var tF, tG, tH, fe, tI, iM, iN, iO, tJ, iP, tK, tL, iQ, iR, ff, c8 int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, tM, iS, fr, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, tN, tO, fs, tP, tQ, tR, d int32
	var e, f, g, h, i, j, k, l, n, o, p, q, r, tS, tT, tU int32
	var tV, tW, tX, W, tY, tZ, t0 int32
	var aW, c9, i4 float64
	_ = nz
	Z = 0
	i5 = m.G1
	if i5 == 2 {
		goto K
	}
	bK = l0
	s = l1
	ao = l2
	ft = Z
	bL = Z
	fu = Z
	be = Z
	aX = Z
	aY = Z
	aZ = Z
	aa = Z
	v = Z
	w = Z
	x = Z
	t = Z
L:
	jp = m.G1
	if jp == 2 {
		goto M
	}
	c = Z
N:
	jw = m.G1
	if jw == 0 {
		goto O
	}
	bM = ft
	y = fu
P:
	jy = m.G1
	if jy == 0 {
		goto Q
	}
	bN = bK
	db = bM
R:
	jB = m.G1
	fz = 0
	if base.B2i32(jB == fz)|base.B2i32(c == fz) != 0 {
		goto S
	}
T:
	jD = m.G1
	if jD == 0 {
		goto U
	}
	dc = bN
	dd = db
V:
	jE = m.G1
	if jE == 0 {
		K = dc
		fD = dd
		F = ao >> 1
		goto W
	}
	de = dc
	df = dd
X:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(c == 1) != 0 {
		goto Y
	}
	fC = bL
Z:
	K = de
	fD = df
	F = fC
W:
	jI = m.G1
	if jI != 0 {
		goto aa
	}
	bO = base.B2i32(F <= 0)
ab:
	jJ = m.G1
	if jJ == 0 {
		goto ac
	}
	av = bO
	at = be
	aw = aX
	aM = aY
	ax = aZ
ad:
	jL = m.G1
	if jL == 0 {
		goto ae
	}
af:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(c == 2) != 0 {
		goto ag
	}
	fO = av
ah:
	a0 = fO
ai:
	jS = m.G1
	if jS == 0 {
		goto aj
	}
	fQ = a0
ak:
	jT = m.G1
	if jT == 0 {
		goto al
	}
	bQ = fQ
	dp = at
	bR = aw
	bS = aM
	bT = ax
	bU = aa
am:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(c == 3) != 0 {
		goto an
	}
	dq = dp
ao:
	jY = m.G1
	if jY == 0 {
		aq = K
		ad = s
		ar = bQ
		E = F
		u = dq
		X = bR
		ab = bS
		A = bT
		H = bU
		goto b
	}
	fS = bQ
	fT = dq
	dr = bR
	fU = bS
	ds = bT
	aN = bU
ap:
	jZ = m.G1
	if jZ == 0 {
		goto aq
	}
	bV = fS
	a1 = fT
	bh = fU
ar:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 4) != 0 {
		goto as
	}
	aO = bV
at:
	j4 = m.G1
	if j4 == 0 {
		goto au
	}
	bW = dr
	bX = bh
	bY = ds
av:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 5) != 0 {
		goto aw
	}
	du = a1
ax:
	j8 = m.G1
	if j8 == 0 {
		aq = K
		ad = s
		ar = aO
		E = F
		u = du
		X = bW
		ab = bX
		A = bY
		H = aN
		goto b
	}
	dv = aO
	dw = du
	dx = bW
	dy = bX
	dz = bY
	dA = aN
ay:
	j9 = m.G1
	if j9 == 0 {
		goto az
	}
	bZ = K
aA:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(c == 6) != 0 {
		goto aB
	}
aC:
	kd = m.G1
	if kd == 0 {
		goto aD
	}
	b0 = bZ
	b1 = dv
	dB = dw
	fY = dx
	dC = dy
	b2 = dz
	b3 = dA
aE:
	ke = m.G1
	if ke != 0 {
		goto aF
	}
	b4 = 0
aG:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(c == 7) != 0 {
		goto aH
	}
	dD = dB
aI:
	ki = m.G1
	if ki == 0 {
		goto aJ
	}
	fZ = b0
	dE = b1
	dF = dD
	dG = b4
	dH = dC
	dI = b2
	dJ = b3
aK:
	kj = m.G1
	if kj == 0 {
		goto aL
	}
	b5 = fZ
aM:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(c == 8) != 0 {
		goto aN
	}
aO:
	kn = m.G1
	if kn == 0 {
		goto aP
	}
	a2 = b5
	ap = dE
	a3 = dF
	P = dG
	T = dH
	N = dI
	U = dJ
g:
	ko = m.G1
	if ko == 0 {
		goto aQ
	}
	bj = a2
	bk = F
	ay = a3
aR:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 9) != 0 {
		goto aS
	}
	I = s
aT:
	kt = m.G1
	if kt == 0 {
		goto aU
	}
aV:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(c == 10) != 0 {
		goto aW
	}
	az = bk
aX:
	k5 = m.G1
	if k5 == 0 {
		goto aY
	}
	b9 = bj
aZ:
	k7 = m.G1
	if k7 == 0 {
		goto a0
	}
	dQ = b9
a1:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(c == 11) != 0 {
		goto a2
	}
a3:
	ge = dQ
a4:
	la = m.G1
	if la == 0 {
		goto a5
	}
	ca = ge
	cb = az
a6:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(c == 12) != 0 {
		goto a7
	}
	dR = I
a8:
	lg = m.G1
	if lg == 0 {
		ff = ca
		c8 = dR
		fg = ap
		fh = cb
		fi = ay
		fj = P
		fk = T
		fl = N
		fm = U
		fn = v
		fo = w
		fp = x
		fq = t
		goto i
	}
	cc = ca
	bl = dR
	bm = cb
	cd = ay
j:
	lh = m.G1
	if lh == 0 {
		goto a9
	}
	bn = cc
	aP = ap
	bo = bm
	aA = cd
ba:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(c == 13) != 0 {
		goto bb
	}
	J = bl
bc:
	lm = m.G1
	if lm == 0 {
		goto bd
	}
be:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(c == 14) != 0 {
		goto bf
	}
	aB = bo
bg:
	lY = m.G1
	if lY == 0 {
		goto bh
	}
	ch = bn
bi:
	l3 = m.G1
	if l3 == 0 {
		goto bj
	}
	dY = ch
bk:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(c == 15) != 0 {
		goto bl
	}
bm:
	gv = dY
bn:
	l6 = m.G1
	if l6 == 0 {
		goto bo
	}
	ci = gv
	cj = aB
bp:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(c == 16) != 0 {
		goto bq
	}
	dZ = J
br:
	mb = m.G1
	if mb == 0 {
		ff = ci
		c8 = dZ
		fg = aP
		fh = cj
		fi = aA
		fj = P
		fk = T
		fl = N
		fm = U
		fn = v
		fo = w
		fp = x
		fq = t
		goto i
	}
	d0 = ci
	d1 = dZ
	d2 = aP
	d3 = cj
	d4 = aA
	d5 = P
	d6 = T
	d7 = N
	d8 = U
k:
	mc = m.G1
	if mc == 0 {
		goto bs
	}
	gx = d4
	gy = d5
	gz = d6
bt:
	aq = d0
	ad = d1
	ar = d2
	E = d3
	u = gx
	X = gy
	ab = gz
	A = d7
	H = d8
b:
	md = m.G1
	if md == 0 {
		goto bu
	}
	ck = aq
	ea = ar
bv:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(c == 17) != 0 {
		goto bw
	}
bx:
	mh = m.G1
	if mh == 0 {
		goto by
	}
	z = ck
	gC = ea
bz:
	mi = m.G1
	if mi == 0 {
		goto bA
	}
	eb = gC
bB:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(c == 18) != 0 {
		goto bC
	}
	L = ab
bD:
	mm = m.G1
	if mm == 0 {
		goto bE
	}
	cl = ad
	cm = eb
	aC = X
bF:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(c == 19) != 0 {
		goto bG
	}
	cp = cl
bH:
	m3 = m.G1
	if m3 != 0 {
		goto bI
	}
	cq = base.B2i32(cp != 2)
bJ:
	m4 = m.G1
	if m4 == 0 {
		goto bK
	}
	cr = cp
	bq = cq
bL:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(c == 20) != 0 {
		goto bM
	}
	em = cr
bN:
	nX = m.G1
	if nX == 0 {
		cB = em
		bz = bq
		goto l
	}
	a6 = em
	gT = bq
bO:
	nY = m.G1
	if nY == 0 {
		goto bP
	}
	eo = gT
bQ:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(c == 21) != 0 {
		goto bR
	}
	gZ = a6
bS:
	cB = gZ
	bz = eo
l:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(c == 22) != 0 {
		goto bT
	}
	V = cB
bU:
	ow = m.G1
	if ow == 0 {
		goto bV
	}
bW:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(c == 23) != 0 {
		goto bX
	}
	au = aC
bY:
	o9 = m.G1
	if o9 == 0 {
		goto bZ
	}
	cF = bz
b0:
	pb = m.G1
	if pb == 0 {
		goto b1
	}
	ev = cF
b2:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(c == 24) != 0 {
		goto b3
	}
b4:
	aF = ev
b5:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(c == 25) != 0 {
		goto b6
	}
	Q = au
b7:
	ph = m.G1
	if ph == 0 {
		goto b8
	}
	cG = V
b9:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(c == 26) != 0 {
		goto ca
	}
	cI = cG
cb:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(c == 27) != 0 {
		goto cc
	}
	D = x
cd:
	pp = m.G1
	if pp == 0 {
		goto ce
	}
	cJ = cI
	C = w
cf:
	pq = m.G1
	if pq|cJ == 0 {
		goto cg
	}
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(c == 28) != 0 {
		goto ch
	}
	hr = v
ci:
	eC = cJ
	B = hr
cj:
	p3 = m.G1
	if p3 == 0 {
		goto ck
	}
	Y = E
cl:
	p5 = m.G1
	if p5 == 0 {
		goto cm
	}
	cM = eC
	eF = aF
	a7 = H
cn:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(c == 29) != 0 {
		goto co
	}
	hG = cM
cp:
	qM = m.G1
	if qM == 0 {
		goto cq
	}
	cQ = hG
	ba = eF
cr:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(c == 30) != 0 {
		goto cs
	}
	cS = cQ
ct:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(c == 31) != 0 {
		goto cu
	}
	cT = cS
cv:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(c == 32) != 0 {
		goto cw
	}
	hH = L
cx:
	cU = cT
	bB = ba
	aG = hH
	G = a7
m:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(c == 33) != 0 {
		goto cy
	}
	bb = cU
cz:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(c == 34) != 0 {
		goto cA
	}
	bC = bB
cB:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(c == 35) != 0 {
		goto cC
	}
	aH = aG
cD:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(c == 36) != 0 {
		goto cE
	}
	R = t
cF:
	q9 = m.G1
	if q9 == 0 {
		goto cG
	}
	hI = bb
	hJ = bC
	hK = A
cH:
	eN = hI
	aR = hJ
	hL = Y
	cV = u
	cW = Q
	ae = aH
	O = hK
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ra = m.G1
	if ra == 0 {
		goto cJ
	}
	bc = eN
	aj = hL
	bF = cV
	cX = cW
cK:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(c == 37) != 0 {
		goto cL
	}
	aI = aR
cM:
	rk = m.G1
	rl = m.G1
	if rl != 0 {
		goto cN
	}
	hZ = base.B2i32(O+1073741826 < 0)
cO:
	if rk|hZ != 0 {
		goto cP
	}
	id = 1
	aT = aj<<(uint(id)%32) | id
cQ:
	rY = m.G1
	if rY == 0 {
		goto cR
	}
	cZ = bc
	aJ = bF
cS:
	ig = 1
	rZ = m.G1
	if rZ|cZ == 0 {
		c1 = aJ<<(uint(ig)%32) | ig
		goto cT
	}
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(c == 39) != 0 {
		goto cU
	}
	it = cZ
cV:
	c1 = it
cT:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(c == 40) != 0 {
		goto cW
	}
	bd = c1
cX:
	sF = m.G1
	if sF == 0 {
		goto cY
	}
cZ:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(c == 41) != 0 {
		goto c0
	}
	c2 = ae
c1:
	sJ = m.G1
	if sJ == 0 {
		goto c2
	}
	bI = bd
	af = aI
	aU = aj
	aK = aJ
	am = aT
	ag = c2
h:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(c == 42) != 0 {
		goto c3
	}
	as = bI
c4:
	sN = m.G1
	sO = m.G1
	if sO != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = as
	iu = base.B2i32(G == 0)
c6:
	if iu != 0 {
		goto c7
	}
	iv = 1
c8:
	if iv != 0 {
		goto c9
	}
	iM = z
	iN = aU
	iO = aK
da:
	tJ = m.G1
	if tJ == 0 {
		goto db
	}
	iQ = iM
	iR = as
dc:
	ff = iQ
	c8 = iR
	fg = af
	fh = iN
	fi = iO
	fj = am
	fk = ag
	fl = O
	fm = G
	fn = B
	fo = C
	fp = D
	fq = R
i:
	tM = m.G1
	if tM == 0 {
		goto dd
	}
	iS = ff
	fr = c8
	iT = fg
	iU = fh
	iV = fi
	iW = fj
	iX = fk
	iY = fl
	iZ = fm
	i0 = fn
	i1 = fo
	i2 = fp
	i3 = fq
de:
	tN = m.G1
	if tN == 0 {
		goto df
	}
	fs = iS
dg:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(c == 49) != 0 {
		goto dh
	}
di:
	tR = m.G1
	if tR == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 60
	i9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(S)))
	jb = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(S)+16))
	je = *(*int32)(unsafe.Add(a, uint32(S)+20))
	jf = *(*int32)(unsafe.Add(a, uint32(S)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(S)+28))
	jh = *(*int32)(unsafe.Add(a, uint32(S)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(S)+36))
	jj = *(*int32)(unsafe.Add(a, uint32(S)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(S)+44))
	jl = *(*int32)(unsafe.Add(a, uint32(S)+48))
	jm = *(*int32)(unsafe.Add(a, uint32(S)+52))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+56))
	jo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bK = ja
	s = jo
	ao = jb
	ft = jc
	bL = jd
	fu = je
	be = jf
	aX = jg
	aY = jh
	aZ = ji
	aa = jj
	v = jk
	w = jl
	x = jm
	t = jn
	goto L
a:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = r
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	tX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = q
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 60
	m.StepsLeft = b
	return 0
M:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	c = jv
	goto N
O:
	jx = m.G0
	fv = jx + -64
	m.G0 = fv
	bM = ao & 1
	y = fv
	goto P
Q:
	if bM != 0 {
		dc = bK
		dd = bM
		goto V
	}
	jz = base.B2i32(ao == 0)
	if ao == 0 {
		da = jz
		goto n
	}
	fw = ao & 2
	if fw != 0 {
		da = fw
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ao)))
	fy = base.B2i32(fx&31 == 10)
	if fx&31 == 10 {
		de = bK
		df = fy
		goto X
	}
	da = fy
n:
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = jA
	db = da
	goto R
S:
	fA = 0
	m.StepsLeft = b - 1
	Fn2311(m, bN, 16815132, fA)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		d = bN
		e = s
		f = db
		g = bL
		h = be
		i = aX
		j = aY
		k = aZ
		l = aa
		n = v
		o = w
		p = x
		q = t
		r = fA
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	jG = Fn3881(m, ao)
	a = m.M
	b = m.StepsLeft
	fB = 1
	jH = m.G1
	if jH == fB {
		d = de
		e = s
		f = df
		g = bL
		h = be
		i = aX
		j = aY
		k = aZ
		l = aa
		n = v
		o = w
		p = x
		q = t
		r = fB
		goto a
	}
	fC = jG
	goto Z
aa:
	bO = fD
	goto ab
ac:
	if bO != 0 {
		fZ = K
		dE = bO
		dF = be
		dG = aX
		dH = aY
		dI = aZ
		dJ = aa
		goto aK
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)))
	fF = jK & 31
dk:
	dh = 0
	av = s
	at = dh
	aw = dh
	aM = dh
	ax = fF - 4
	goto ad
o:
	dg = base.I32_rotl(s, int32(31))
	if uint32(dg) <= 5 {
		goto dl
	}
dm:
	fF = s&1 | 20
	goto dk
dl:
	fE = int32(1) << (uint(dg) % 32) & 43
	if fE != 0 {
		d0 = K
		d1 = s
		d2 = fE
		d3 = F
		d4 = dg
		d5 = aX
		d6 = aY
		d7 = aZ
		d8 = aa
		goto k
	}
	goto dm
ae:
	switch ax {
	case 0:
		fQ = av
		goto ak
	default:
		aq = K
		ad = s
		ar = av
		E = F
		u = at
		X = aw
		ab = aM
		A = ax
		H = aa
		goto b
	case 6:
	case 8:
		goto dn
	case 10:
		dv = av
		dw = at
		dx = aw
		dy = aM
		dz = ax
		dA = aa
		goto ay
	case 11:
		fS = av
		fT = at
		dr = aw
		fU = aM
		ds = ax
		aN = aa
		goto ap
	case 17:
		a0 = av
		goto ai
	}
	goto af
dn:
	if s == 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	jM = *(*int32)(unsafe.Add(a, uint32(s)))
	if jM&31 != 12 {
		goto c
	}
	jN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if 2 < uint32(jN-1) {
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if fG == 0 {
		goto c
	}
	di = fG
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == 17139440 {
		goto dp
	}
	fH = *(*int32)(unsafe.Add(a, uint32(di+24)))
	if fH != 0 {
		di = fH
		goto do
	}
c:
	dj = 0
dq:
	jO = base.B2i32(dj == 0)
	if dj == 0 {
		d0 = K
		d1 = s
		d2 = jO
		d3 = F
		d4 = at
		d5 = aw
		d6 = aM
		d7 = ax
		d8 = aa
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(fI)+16)))
	fK = 65535
	bf = fJ & fK
	fL = base.B2i32(bf == fK)
	fM = 0
	a2 = K
	ap = base.B2i32(bf != 3) & base.B2i32(bf != 65533)
	a3 = fI
	P = base.B2i32(fJ < fM)
	T = fL | base.B2i32(bf == 1)
	N = base.B2i32(bf == fM)
	U = fL
	goto g
dp:
	dj = 1
	goto dq
ag:
	fN = 1
	m.StepsLeft = b - 1
	jQ = Fn1609(m, s, fN)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == fN {
		d = K
		e = s
		f = av
		g = F
		h = at
		i = aw
		j = aM
		k = ax
		l = aa
		n = v
		o = w
		p = x
		q = t
		r = 2
		goto a
	}
	fO = jQ
	goto ah
aj:
	bP = a0 >> 1
	fP = base.B2i32(0 < bP)
	if 0 < bP {
		b0 = K
		b1 = a0
		dB = at
		fY = aw
		dC = bP
		b2 = fP
		b3 = aa
		goto aE
	}
	aq = K
	ad = s
	ar = a0
	E = F
	u = at
	X = int32(uint32(a0) >> 31)
	ab = base.B2i32(bP == 0)
	A = fP
	H = aa
	goto b
al:
	aW = *(*float64)(unsafe.Add(a, uint32(s+8)))
	c9 = float64(0)
	dk = base.F64_lt(aW, c9)
	dl = base.F64_eq(aW, c9)
	i4 = base.F64_abs(aW)
	dm = base.F64_ne(i4, math.Float64frombits(uint64(0x7ff0000000000000)))
	dn = base.F64_ne(aW, aW)
	bg = 0
	jU = base.B2i32(base.F64_gt(aW, c9) == bg)
	if base.F64_gt(aW, c9) == bg {
		a2 = K
		ap = dm
		a3 = bg
		P = dk
		T = dl
		N = dn
		U = jU
		goto g
	}
	do = base.F64_eq(i4, math.Float64frombits(uint64(0x7ff0000000000000)))
	if do != 0 {
		a2 = K
		ap = dm
		a3 = bg
		P = dk
		T = dl
		N = dn
		U = do
		goto g
	}
	bQ = dm
	dp = bg
	bR = dk
	bS = dl
	bT = dn
	bU = do
	goto am
an:
	fR = 1
	m.StepsLeft = b - 1
	jW = Fn476(m, s, 0, fR)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == fR {
		d = K
		e = s
		f = bQ
		g = F
		h = dp
		i = bR
		j = bS
		k = bT
		l = bU
		n = v
		o = w
		p = x
		q = t
		r = 3
		goto a
	}
	dq = jW
	goto ao
aq:
	j0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	bV = y + 16
	a1 = 0
	bh = j0
	goto ar
as:
	fV = 1
	m.StepsLeft = b - 1
	j2 = Fn6295(m, s, 60, fV, bV)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == fV {
		d = K
		e = s
		f = bV
		g = F
		h = a1
		i = dr
		j = bh
		k = ds
		l = aN
		n = v
		o = w
		p = x
		q = t
		r = 4
		goto a
	}
	aO = j2
	goto at
au:
	bi = aO & -3
	dt = base.B2i32(bi != 0)
	fW = base.B2i32(bh == 1)
	if bh == 1 {
		aq = K
		ad = s
		ar = aO
		E = F
		u = a1
		X = dt
		ab = fW
		A = bi
		H = aN
		goto b
	}
	if bi != 0 {
		aq = K
		ad = s
		ar = aO
		E = F
		u = a1
		X = dt
		ab = fW
		A = bi
		H = aN
		goto b
	}
	bW = dt
	bX = 0
	bY = bi
	goto av
aw:
	fX = 1
	m.StepsLeft = b - 1
	j6 = Fn476(m, s, F, fX)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == fX {
		d = K
		e = s
		f = aO
		g = F
		h = a1
		i = bW
		j = bX
		k = bY
		l = aN
		n = v
		o = w
		p = x
		q = t
		r = 5
		goto a
	}
	du = j6
	goto ax
az:
	ka = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = ka
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2311(m, bZ, 16837148, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		d = bZ
		e = s
		f = dv
		g = F
		h = dw
		i = dx
		j = dy
		k = dz
		l = dA
		n = v
		o = w
		p = x
		q = t
		r = 6
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	b4 = fY
	goto aG
aH:
	m.StepsLeft = b - 1
	kg = Fn476(m, s, -1, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		d = b0
		e = s
		f = b1
		g = F
		h = dB
		i = b4
		j = dC
		k = b2
		l = b3
		n = v
		o = w
		p = x
		q = t
		r = 7
		goto a
	}
	dD = kg
	goto aI
aJ:
	aq = b0
	ad = s
	ar = b1
	E = F
	u = dD
	X = b4
	ab = 0
	A = b2
	H = b3
	goto b
aL:
	kk = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = kk
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2311(m, b5, 16817533, 0)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		d = b5
		e = s
		f = dE
		g = F
		h = dF
		i = dG
		j = dH
		k = dI
		l = dJ
		n = v
		o = w
		p = x
		q = t
		r = 8
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if ap != 0 {
		cc = a2
		bl = s
		bm = F
		cd = a3
		goto j
	}
	if P != 0 {
		cc = a2
		bl = s
		bm = F
		cd = a3
		goto j
	}
	kp = *(*int32)(unsafe.Add(a, _consts[2]))
	f0 = base.I32_div_u_s(F+8, int32(9))
	bj = f0<<2 + 20
	bk = f0
	ay = kp
	goto aR
aS:
	f1 = 1
	m.StepsLeft = b - 1
	kr = Fn2663(m, f1, bj)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == f1 {
		d = bj
		e = s
		f = ap
		g = bk
		h = ay
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 9
		goto a
	}
	I = kr
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bk
	f2 = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f2
	goto aV
aW:
	dK = 0
	kv = m.G1
	if kv == 2 {
		goto dr
	}
	dM = ay
	dN = dK
	b6 = 17139440
ds:
	kD = m.G1
	if kD == 2 {
		goto dt
	}
	dO = dK
du:
	kK = m.G1
	if kK == 0 {
		goto dv
	}
	f3 = dK
dw:
	kM = m.G1
	if kM == 0 {
		goto dx
	}
	b7 = dM
dy:
	kO = m.G1
	f4 = 0
	if base.B2i32(kO == f4)|base.B2i32(dO == f4) != 0 {
		goto dz
	}
dA:
	kQ = m.G1
	if kQ == 0 {
		goto dB
	}
	b8 = b7
dC:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(dO == 1) != 0 {
		goto dD
	}
	f7 = b8
dE:
	kU = m.G1
	if kU == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k4 = m.G1
	if k4 == 1 {
		d = bj
		e = I
		f = ap
		g = bk
		h = ay
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 10
		goto a
	}
	az = ga
	goto aX
dr:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 12
	kz = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(dL)))
	kB = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	dM = kA
	dN = kB
	b6 = kC
	goto ds
q:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = f9
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = f8
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = b6
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 12
	ga = 0
	goto p
dt:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	dO = kJ
	goto du
dv:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(b6+32))))
	f3 = base.B2i32(kL&2 == 0)
	goto dw
dx:
	if f3 != 0 {
		b8 = dM
		goto dC
	}
	kN = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = kN
	goto dy
dz:
	f5 = 0
	m.StepsLeft = b - 1
	Fn2311(m, b7, 16876992, f5)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		f8 = b7
		f9 = f5
		goto q
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	m.StepsLeft = b - 1
	kS = Fn2668(m, b8, 0, dN, b6, 20)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	kT = m.G1
	if kT == f6 {
		f8 = b8
		f9 = f6
		goto q
	}
	f7 = kS
	goto dE
dF:
	ga = f7
	goto p
aY:
	k6 = *(*int32)(unsafe.Add(a, uint32(I)))
	b9 = base.B2i32(az != k6)
	goto aZ
a0:
	if b9 == 0 {
		goto dG
	}
	gd = b9
dH:
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = I
	dQ = gd
	goto a1
dG:
	gb = *(*int32)(unsafe.Add(a, uint32(az)+16))
	gc = base.B2i32(I == gb)
	if I == gb {
		ge = gc
		goto a4
	}
	gd = gc
	goto dH
a2:
	m.StepsLeft = b - 1
	Fn6011(m, az)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		d = dQ
		e = I
		f = ap
		g = az
		h = ay
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 11
		goto a
	}
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	lb = 3
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 1
	ca = lc
	cb = I
	goto a6
a7:
	m.StepsLeft = b - 1
	le = Fn467(m, I)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		d = ca
		e = I
		f = ap
		g = cb
		h = ay
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 12
		goto a
	}
	dR = le
	goto a8
a9:
	gf = base.B2i32(N == 0)
	if N == 0 {
		aq = cc
		ad = bl
		ar = gf
		E = bm
		u = cd
		X = P
		ab = T
		A = N
		H = U
		goto b
	}
	li = *(*int32)(unsafe.Add(a, _consts[2]))
	gg = base.I32_div_u_s(bm+8, int32(9))
	bn = gg<<2 + 20
	aP = gf
	bo = gg
	aA = li
	goto ba
bb:
	gh = 1
	m.StepsLeft = b - 1
	lk = Fn2663(m, gh, bn)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == gh {
		d = bn
		e = bl
		f = aP
		g = bo
		h = aA
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 13
		goto a
	}
	J = lk
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bo
	gi = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(gi)
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gi
	goto be
bf:
	dS = 0
	lo = m.G1
	if lo == 2 {
		goto dI
	}
	dU = aA
	dV = dS
	ce = 17139440
dJ:
	lw = m.G1
	if lw == 2 {
		goto dK
	}
	dW = dS
dL:
	lD = m.G1
	if lD == 0 {
		goto dM
	}
	gj = dS
dN:
	lF = m.G1
	if lF == 0 {
		goto dO
	}
	cf = dU
dP:
	lH = m.G1
	gk = 0
	if base.B2i32(lH == gk)|base.B2i32(dW == gk) != 0 {
		goto dQ
	}
dR:
	lJ = m.G1
	if lJ == 0 {
		goto dS
	}
	cg = cf
dT:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(dW == 1) != 0 {
		goto dU
	}
	gn = cg
dV:
	lN = m.G1
	if lN == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lX = m.G1
	if lX == 1 {
		d = bn
		e = J
		f = aP
		g = bo
		h = aA
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 14
		goto a
	}
	aB = gr
	goto bg
dI:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 12
	ls = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(dT)))
	lu = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	dU = lt
	dV = lu
	ce = lv
	goto dJ
s:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = gq
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gp
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = ce
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 12
	gr = 0
	goto r
dK:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	dW = lC
	goto dL
dM:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(ce+32))))
	gj = base.B2i32(lE&2 == 0)
	goto dN
dO:
	if gj != 0 {
		cg = dU
		goto dT
	}
	lG = *(*int32)(unsafe.Add(a, _consts[3]))
	cf = lG
	goto dP
dQ:
	gl = 0
	m.StepsLeft = b - 1
	Fn2311(m, cf, 16876992, gl)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		gp = cf
		gq = gl
		goto s
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	lL = Fn2668(m, cg, 0, dV, ce, 20)
	a = m.M
	b = m.StepsLeft
	gm = 1
	lM = m.G1
	if lM == gm {
		gp = cg
		gq = gm
		goto s
	}
	gn = lL
	goto dV
dW:
	gr = gn
	goto r
bh:
	lZ = *(*int32)(unsafe.Add(a, uint32(J)))
	ch = base.B2i32(aB != lZ)
	goto bi
bj:
	if ch == 0 {
		goto dX
	}
	gu = ch
dY:
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = J
	dY = gu
	goto bk
dX:
	gs = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	gt = base.B2i32(J == gs)
	if J == gs {
		gv = gt
		goto bn
	}
	gu = gt
	goto dY
bl:
	m.StepsLeft = b - 1
	Fn6011(m, aB)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		d = dY
		e = J
		f = aP
		g = aB
		h = aA
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 15
		goto a
	}
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = J
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = gw
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(gw)
	l7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	ci = l7
	cj = J
	goto bp
bq:
	m.StepsLeft = b - 1
	l9 = Fn467(m, J)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		d = ci
		e = J
		f = aP
		g = cj
		h = aA
		i = P
		j = T
		k = N
		l = U
		n = v
		o = w
		p = x
		q = t
		r = 16
		goto a
	}
	dZ = l9
	goto br
bs:
	d9 = 0
	gx = d9
	gy = d9
	gz = d9
	goto bt
bu:
	if ab == 0 {
		goto dZ
	}
	gB = ar
d0:
	me = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = me
	ea = gB
	goto bv
dZ:
	gA = base.B2i32(X == 0)
	if X == 0 {
		z = aq
		gC = gA
		goto bz
	}
	gB = gA
	goto d0
bw:
	m.StepsLeft = b - 1
	Fn2311(m, ck, 16837181, 0)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		d = ck
		e = ad
		f = ea
		g = E
		h = u
		i = X
		j = ab
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 17
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	gD = base.B2i32(u == 0)
	if u == 0 {
		iS = z
		fr = ad
		iT = gD
		iU = E
		iV = u
		iW = X
		iX = ab
		iY = A
		iZ = H
		i0 = v
		i1 = w
		i2 = x
		i3 = t
		goto de
	}
	eb = gD
	goto bB
bC:
	m.StepsLeft = b - 1
	mk = Fn467(m, u)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		d = z
		e = ad
		f = eb
		g = E
		h = u
		i = X
		j = ab
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 18
		goto a
	}
	L = mk
	goto bD
bE:
	mn = *(*int32)(unsafe.Add(a, _consts[2]))
	mo = *(*int32)(unsafe.Add(a, _consts[4]))
	mp = *(*int32)(unsafe.Add(a, uint32(mo+28)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp+8)))
	mr = *(*int32)(unsafe.Add(a, _consts[5]))
	cl = mq
	cm = mr
	aC = mn
	goto bF
bG:
	gE = 0
	mt = m.G1
	if mt == 2 {
		goto d1
	}
	cn = cl
	co = cm
	gF = gE
d2:
	mB = m.G1
	if mB == 2 {
		goto d3
	}
	gG = gE
d4:
	mI = m.G1
	if mI == 0 {
		goto d5
	}
	bp = gF
d6:
	mK = m.G1
	gI = 0
	if base.B2i32(mK == gI)|base.B2i32(gG == gI) != 0 {
		goto d7
	}
	ed = cn
d8:
	mN = m.G1
	if mN == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m2 = m.G1
	if m2 == 1 {
		d = z
		e = cl
		f = cm
		g = E
		h = u
		i = aC
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 19
		goto a
	}
	cp = gL
	goto bH
d1:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 12
	mx = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(ec)))
	mz = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	cn = my
	co = mz
	gF = mA
	goto d2
ea:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cn
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = bp
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	gL = 0
	goto t
d3:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	gG = mH
	goto d4
d5:
	mJ = m.G0
	gH = mJ - 16
	m.G0 = gH
	bp = gH
	goto d6
d7:
	m.StepsLeft = b - 1
	mL = Fn2338(m, cn, 17940296)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		goto ea
	}
	ed = mL
	goto d8
d9:
	if co == 3153 {
		goto eb
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(ed+24)))
	gJ = *(*int32)(unsafe.Add(a, uint32(mQ+32)))
	if gJ == 0 {
		ee = 2
		goto u
	}
	m.StepsLeft = b - 1
	mR = Fn5612(m, gJ, co, bp+12)
	a = m.M
	b = m.StepsLeft
	mS = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if mR != 0 {
		goto ec
	}
	gK = 2
ed:
	ee = gK
u:
	m.G0 = bp + 16
	gL = ee
	goto t
eb:
	mO = *(*int32)(unsafe.Add(a, uint32(ed+24)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO+36)))
	ee = mP
	goto u
ec:
	gK = mS
	goto ed
bI:
	cq = cm
	goto bJ
bK:
	if cq != 0 {
		a6 = cp
		gT = cq
		goto bO
	}
	m5 = *(*int32)(unsafe.Add(a, _consts[4]))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5+28)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6+8)))
	m8 = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = m7
	bq = m8
	goto bL
bM:
	eg = 0
	na = m.G1
	if na == 2 {
		goto ee
	}
	ah = cr
	bs = bq
	aD = 1
	gM = eg
	cs = eg
ef:
	nk = m.G1
	if nk == 2 {
		goto eg
	}
	bt = eg
eh:
	nr = m.G1
	if nr != 0 {
		goto ei
	}
	bu = base.B2i32(ah == 0)
ej:
	ns = m.G1
	if ns == 0 {
		goto ek
	}
	ej = bu
	ek = cs
el:
	nt = m.G1
	gN = 0
	if base.B2i32(nt == gN)|base.B2i32(bt == gN) != 0 {
		goto em
	}
	a4 = ej
en:
	nw = m.G1
	if nw == 0 {
		goto eo
	}
	aE = ah
	bv = ek
ep:
	ny = m.G1
	if ny|bv == 0 {
		goto eq
	}
	nA = m.G1
	if aE != 0 {
		goto er
	}
	gP = 1
es:
	if gP != 0 {
		goto et
	}
	cu = aE
eu:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(bt == 2) != 0 {
		goto ev
	}
	gR = cu
ew:
	gS = gR
ex:
	nJ = m.G1
	if nJ == 0 {
		goto ey
	}
	a5 = gS
	bw = a4
	bx = bv
d:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(bt == 3) != 0 {
		goto ez
	}
eA:
	nM = m.G1
	if nM == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	nW = m.G1
	if nW == 1 {
		d = z
		e = cr
		f = bq
		g = E
		h = u
		i = aC
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 20
		goto a
	}
	em = cz
	goto bN
ee:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 20
	ne = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(br)))
	ng = *(*int32)(unsafe.Add(a, uint32(br)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(br)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ah = nf
	bs = nj
	aD = ng
	gM = nh
	cs = ni
	goto ef
f:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = cy
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cv
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = cx
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 20
	cz = 0
	goto e
eg:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	bt = nq
	goto eh
ei:
	bu = gM
	goto ej
ek:
	if bu != 0 {
		a5 = ah
		bw = bu
		bx = cs
		goto d
	}
	if ah&3 != 0 {
		a5 = ah
		bw = bu
		bx = cs
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	eh = base.B2i32(ct&31 == 27)
	if ct&31 == 27 {
		a5 = ah
		bw = ct
		bx = eh
		goto d
	}
	ei = ct & 2048
	if ei != 0 {
		a5 = ah
		bw = ei
		bx = eh
		goto d
	}
	ej = ei
	ek = eh
	goto el
em:
	m.StepsLeft = b - 1
	nu = Fn2338(m, ah, 17940296)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		cv = ah
		cw = ej
		cx = ek
		cy = 0
		goto f
	}
	a4 = nu
	goto en
eo:
	gO = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	if bs != 3153 {
		nx = *(*int32)(unsafe.Add(a, uint32(gO+32)))
		aE = nx
		bv = base.B2i32(aD != 2)
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(gO+36))) = aD
	cz = aD
	goto e
eq:
	if aE == 0 {
		gS = aE
		goto ex
	}
	m.StepsLeft = b - 1
	nz = Fn5614(m, aE, bs)
	a = m.M
	b = m.StepsLeft
	cz = aD
	goto e
er:
	gP = nA
	goto es
et:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(bt == 1) != 0 {
		goto eC
	}
	el = aE
eD:
	nE = m.G1
	if nE == 0 {
		goto eE
	}
eF:
	cu = el
	goto eu
eC:
	m.StepsLeft = b - 1
	nC = Fn5609(m, 0)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	nD = m.G1
	if nD == gQ {
		cv = aE
		cw = a4
		cx = bv
		cy = gQ
		goto f
	}
	el = nC
	goto eD
eE:
	nF = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	*(*int32)(unsafe.Add(a, uint32(nF+32))) = el
	goto eF
ev:
	m.StepsLeft = b - 1
	nH = Fn5613(m, cu, bs, aD)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		cv = cu
		cw = a4
		cx = bv
		cy = 2
		goto f
	}
	gR = nH
	goto ew
ey:
	cz = aD
	goto e
ez:
	m.StepsLeft = b - 1
	Fn2414(m, a5, 16799807, 0)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		cv = a5
		cw = bw
		cx = bx
		cy = 3
		goto f
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	en = a6 & 1
	if en != 0 {
		cB = a6
		bz = en
		goto l
	}
	eo = en
	goto bQ
bR:
	n0 = m.G1
	if n0 == 2 {
		goto eG
	}
	cA = a6
eH:
	n7 = m.G1
	n8 = m.G1
	if n8 == 2 {
		goto eI
	}
	gU = 0
eJ:
	if base.B2i32(n7 == 0)|base.B2i32(gU == 0) != 0 {
		goto eK
	}
	gW = cA
eL:
	oh = m.G1
	if oh == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	os = m.G1
	if os == 1 {
		d = z
		e = a6
		f = eo
		g = E
		h = u
		i = aC
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 21
		goto a
	}
	gZ = gY
	goto bS
eG:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 4
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	cA = n6
	goto eH
eN:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = gV
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	gX = 4
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + gX
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = cA
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + gX
	gY = 0
	goto v
eI:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	gU = oe
	goto eJ
eK:
	gV = 0
	m.StepsLeft = b - 1
	of = Fn3905(m, cA, gV)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		goto eN
	}
	gW = of
	goto eL
eM:
	gY = gW
	goto v
bT:
	g0 = 1
	m.StepsLeft = b - 1
	ou = Fn2663(m, g0, 24)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == g0 {
		d = z
		e = cB
		f = bz
		g = E
		h = u
		i = aC
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 22
		goto a
	}
	V = ou
	goto bU
bV:
	g1 = 1
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = g1
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = g1
	ox = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(ox)
	goto bW
bX:
	ep = 0
	oz = m.G1
	if oz == 2 {
		goto eO
	}
	er = aC
	es = ep
	cC = 17139440
eP:
	oH = m.G1
	if oH == 2 {
		goto eQ
	}
	et = ep
eR:
	oO = m.G1
	if oO == 0 {
		goto eS
	}
	g2 = ep
eT:
	oQ = m.G1
	if oQ == 0 {
		goto eU
	}
	cD = er
eV:
	oS = m.G1
	g3 = 0
	if base.B2i32(oS == g3)|base.B2i32(et == g3) != 0 {
		goto eW
	}
eX:
	oU = m.G1
	if oU == 0 {
		goto eY
	}
	cE = cD
eZ:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(et == 1) != 0 {
		goto e0
	}
	g6 = cE
e1:
	oY = m.G1
	if oY == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	o8 = m.G1
	if o8 == 1 {
		d = z
		e = V
		f = bz
		g = E
		h = u
		i = aC
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 23
		goto a
	}
	au = g9
	goto bY
eO:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 12
	oD = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(oD)))
	oE = *(*int32)(unsafe.Add(a, uint32(eq)))
	oF = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	er = oE
	es = oF
	cC = oG
	goto eP
x:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = g8
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = g7
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = cC
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 12
	g9 = 0
	goto w
eQ:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	et = oN
	goto eR
eS:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(cC+32))))
	g2 = base.B2i32(oP&2 == 0)
	goto eT
eU:
	if g2 != 0 {
		cE = er
		goto eZ
	}
	oR = *(*int32)(unsafe.Add(a, _consts[3]))
	cD = oR
	goto eV
eW:
	g4 = 0
	m.StepsLeft = b - 1
	Fn2311(m, cD, 16876992, g4)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		g7 = cD
		g8 = g4
		goto x
	}
	goto eX
eY:
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.StepsLeft = b - 1
	oW = Fn2668(m, cE, 0, es, cC, 20)
	a = m.M
	b = m.StepsLeft
	g5 = 1
	oX = m.G1
	if oX == g5 {
		g7 = cE
		g8 = g5
		goto x
	}
	g6 = oW
	goto e1
e2:
	g9 = g6
	goto w
bZ:
	pa = *(*int32)(unsafe.Add(a, uint32(V)))
	cF = base.B2i32(au != pa)
	goto b0
b1:
	if cF == 0 {
		goto e3
	}
	hc = cF
e4:
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = V
	ev = hc
	goto b2
e3:
	ha = *(*int32)(unsafe.Add(a, uint32(au)+16))
	hb = base.B2i32(ha == V)
	if ha == V {
		aF = hb
		goto b5
	}
	hc = hb
	goto e4
b3:
	m.StepsLeft = b - 1
	Fn6011(m, au)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		d = z
		e = V
		f = ev
		g = E
		h = u
		i = au
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 24
		goto a
	}
	goto b4
b6:
	m.StepsLeft = b - 1
	pf = Fn467(m, V)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		d = z
		e = V
		f = aF
		g = E
		h = u
		i = au
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 25
		goto a
	}
	Q = pf
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = Q
	pi = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = pi
	goto b9
ca:
	cH = 1
	m.StepsLeft = b - 1
	pk = Fn471(m, cH, 16908560, cG, cH, cH)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == cH {
		d = z
		e = cG
		f = aF
		g = E
		h = u
		i = Q
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 26
		goto a
	}
	cI = pk
	goto cb
cc:
	m.StepsLeft = b - 1
	pn = Fn467(m, cI)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		d = z
		e = cI
		f = aF
		g = E
		h = u
		i = Q
		j = L
		k = A
		l = H
		n = v
		o = w
		p = x
		q = t
		r = 27
		goto a
	}
	D = pn
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = D
	cJ = base.B2i32(1073741807 < uint32(E))
	C = E + 16
	goto cf
cg:
	hd = 1
	he = C << (uint(hd) % 32)
	eC = he
	B = he | hd
	goto cj
ch:
	ew = 0
	ps = m.G1
	if ps == 2 {
		goto e5
	}
	bA = C
	hf = ew
	hg = ew
e6:
	pA = m.G1
	if pA == 2 {
		goto e7
	}
	ey = ew
e8:
	pH = m.G1
	if pH == 0 {
		goto e9
	}
	cK = hf
	ez = hg
fa:
	pK = m.G1
	hh = 0
	if base.B2i32(pK == hh)|base.B2i32(ey == hh) != 0 {
		goto fb
	}
	ai = cK
fc:
	pN = m.G1
	if pN == 0 {
		goto fd
	}
fe:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(ey == 1) != 0 {
		goto ff
	}
fg:
	pR = m.G1
	if pR == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	p2 = m.G1
	if p2 == 1 {
		d = z
		e = cJ
		f = aF
		g = E
		h = u
		i = Q
		j = L
		k = A
		l = H
		n = v
		o = C
		p = D
		q = t
		r = 28
		goto a
	}
	hr = hq
	goto ci
e5:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 12
	pw = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(ex)))
	py = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	bA = px
	hf = pz
	hg = py
	goto e6
z:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = hp
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bA
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = ez
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 12
	hq = 0
	goto y
e7:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	ey = pG
	goto e8
e9:
	pI = *(*int32)(unsafe.Add(a, _consts[6]))
	pJ = *(*int32)(unsafe.Add(a, _consts[4]))
	cK = pJ
	ez = pI
	goto fa
fb:
	m.StepsLeft = b - 1
	pL = Fn2662(m, cK, ez, 10, 20)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		ho = cK
		hp = 0
		goto z
	}
	ai = pL
	goto fc
fd:
	pO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = pO&-253953 | 57344
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn6011(m, ai)
	a = m.M
	b = m.StepsLeft
	hi = 1
	pQ = m.G1
	if pQ == hi {
		ho = ai
		hp = hi
		goto z
	}
	goto fg
fh:
	hj = bA >> 31
	hk = hj ^ bA - hj
	eA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eA&16384 != 0 {
		goto fi
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = hk
	hm = eA
	hn = 1
fj:
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = hn
	if bA < 0 {
		goto fk
	}
fl:
	hq = ai
	goto y
fi:
	hl = eA&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(ai))) = hl
	hm = hl
	hn = hk
	goto fj
fk:
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm & -8193
	goto fl
ck:
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = B
	p4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Y = p4
	goto cl
cm:
	if Y == 0 {
		goto fm
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hs = p6 * 9
	if uint32(Y) <= 99999999 {
		goto fn
	}
	eE = aF
	cL = hs
fo:
	hw = base.B2i32(3 <= uint32(cL))
	if hw == 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - cL
	cM = y + 28
	eF = eE
	a7 = cL
	goto cn
fm:
	cU = eC
	bB = aF
	aG = L
	G = 0
	goto m
fn:
	ht = 100000000
	hu = hs
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = hu - 1
	eD = base.I32_div_u_s(ht, int32(10))
	p7 = base.B2i32(uint32(Y) < uint32(eD))
	if uint32(Y) < uint32(eD) {
		ht = eD
		hu = hv
		goto fq
	}
	eE = p7
	cL = hv
	goto fo
fp:
	cU = hw
	bB = eE
	aG = L
	G = 0
	goto m
co:
	eG = 0
	p9 = m.G1
	if p9 == 2 {
		goto fr
	}
	aQ = cM
	cN = 14
	eH = 16864926
	cO = y
	hx = eG
	hy = eG
fs:
	qk = m.G1
	if qk == 2 {
		goto ft
	}
	hz = eG
fu:
	qr = m.G1
	if qr == 0 {
		goto fv
	}
	cP = hx
	ac = hy
fw:
	qt = m.G1
	if qt == 0 {
		goto fx
	}
	eJ = cN
	eK = cP
fy:
	qv = m.G1
	hE = 0
	if base.B2i32(qv == hE)|base.B2i32(hz == hE) != 0 {
		goto fz
	}
	eL = eK
fA:
	qy = m.G1
	if qy == 0 {
		goto fB
	}
fC:
	eM = eL
A:
	qB = m.G1
	if qB == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qL = m.G1
	if qL == 1 {
		d = z
		e = cM
		f = eF
		g = Y
		h = u
		i = Q
		j = L
		k = A
		l = a7
		n = B
		o = C
		p = D
		q = t
		r = 29
		goto a
	}
	hG = hF
	goto cp
fr:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 24
	qd = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(a8)))
	qf = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	qi = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qj = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	aQ = qe
	cN = qf
	eH = qg
	cO = qh
	hx = qj
	hy = qi
	goto fs
fE:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = 0
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aQ
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = eK
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 24
	hF = 0
	goto B
ft:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	hz = qq
	goto fu
fv:
	qs = m.G0
	hA = qs - 32
	m.G0 = hA
	cP = base.B2i32(aQ == 0)
	ac = hA
	goto fw
fx:
	if cP == 0 {
		goto fF
	}
	hC = cP
fG:
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aQ
	qu = 520
	*(*uint16)(unsafe.Add(a, uint32(ac)+12)) = uint16(qu)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 3215
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = hD
	if aQ != 0 {
		goto fH
	}
	eI = hD
fI:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = eI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = eI
	eJ = ac + 4
	eK = hC
	goto fy
fF:
	hB = -1
	if cN <= 0 {
		eM = hB
		goto A
	}
	hC = hB
	goto fG
fH:
	eI = cN - 1
	goto fI
fz:
	m.StepsLeft = b - 1
	qw = Fn5164(m, eJ, eH, cO)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		goto fE
	}
	eL = qw
	goto fA
fB:
	if aQ == 0 {
		eM = eL
		goto A
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qA = 0
	*(*uint8)(unsafe.Add(a, uint32(qz))) = uint8(qA)
	goto fC
fD:
	m.G0 = ac + 32
	hF = eM
	goto B
cq:
	qN = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = y + 28
	ba = qN
	goto cr
cs:
	cR = 1
	m.StepsLeft = b - 1
	qP = Fn471(m, cR, cQ, ba, cR, cR)
	a = m.M
	b = m.StepsLeft
	qQ = m.G1
	if qQ == cR {
		d = z
		e = cQ
		f = ba
		g = Y
		h = u
		i = Q
		j = L
		k = A
		l = a7
		n = B
		o = C
		p = D
		q = t
		r = 30
		goto a
	}
	cS = qP
	goto ct
cu:
	m.StepsLeft = b - 1
	qS = Fn467(m, cS)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		d = z
		e = cS
		f = ba
		g = Y
		h = u
		i = Q
		j = L
		k = A
		l = a7
		n = B
		o = C
		p = D
		q = t
		r = 31
		goto a
	}
	cT = qS
	goto cv
cw:
	m.StepsLeft = b - 1
	qV = Fn422(m, L, cT, B)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		d = z
		e = cT
		f = ba
		g = Y
		h = u
		i = Q
		j = L
		k = A
		l = a7
		n = B
		o = C
		p = D
		q = t
		r = 32
		goto a
	}
	hH = qV
	goto cx
cy:
	m.StepsLeft = b - 1
	qY = Fn430(m, aG, Q)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		d = z
		e = cU
		f = bB
		g = Y
		h = u
		i = Q
		j = aG
		k = A
		l = G
		n = B
		o = C
		p = D
		q = t
		r = 33
		goto a
	}
	bb = qY
	goto cz
cA:
	m.StepsLeft = b - 1
	q1 = Fn429(m, aG, Q)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		d = z
		e = bb
		f = bB
		g = Y
		h = u
		i = Q
		j = aG
		k = A
		l = G
		n = B
		o = C
		p = D
		q = t
		r = 34
		goto a
	}
	bC = q1
	goto cB
cC:
	m.StepsLeft = b - 1
	q4 = Fn479(m, bb, bC, B)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		d = z
		e = bb
		f = bC
		g = Y
		h = u
		i = Q
		j = aG
		k = A
		l = G
		n = B
		o = C
		p = D
		q = t
		r = 35
		goto a
	}
	aH = q4
	goto cD
cE:
	m.StepsLeft = b - 1
	q7 = Fn422(m, aH, aH, B)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		d = z
		e = bb
		f = bC
		g = Y
		h = u
		i = Q
		j = aH
		k = A
		l = G
		n = B
		o = C
		p = D
		q = t
		r = 36
		goto a
	}
	R = q7
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = R
	hI = aH
	hJ = aH
	hK = 1
	goto cH
cJ:
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+16))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(eO)+16)))
	hM = base.B2i32(bD == 1)
	if bD == 1 {
		bI = bD
		af = aR
		aU = hM
		aK = cV
		am = cW
		ag = ae
		goto h
	}
	rb = base.B2i32(bD == 65535)
	if bD == 65535 {
		bI = rb
		af = aR
		aU = hM
		aK = cV
		am = cW
		ag = ae
		goto h
	}
	eP = 0
	hN = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(hN)+20))
	if eQ == eP {
		eR = eP
		goto C
	}
	rc = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	hO = rc * 9
	if 99999999 < uint32(eQ) {
		eR = hO
		goto C
	}
	hP = hO
	hQ = 100000000
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = hP - 1
	hS = base.I32_div_u_s(hQ, int32(10))
	if uint32(eQ) < uint32(hS) {
		hP = hR
		hQ = hS
		goto fJ
	}
	eR = hR
C:
	aS = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	rd = base.B2i32(aS == 0)
	if aS == 0 {
		eT = eP
		eU = rd
		goto D
	}
	re = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	hT = re * 9
	rf = base.B2i32(99999999 < uint32(aS))
	if 99999999 < uint32(aS) {
		eT = hT
		eU = rf
		goto D
	}
	hU = hT
	hV = 100000000
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = hU - 1
	eS = base.I32_div_u_s(hV, int32(10))
	if uint32(aS) < uint32(eS) {
		hU = hW
		hV = eS
		goto fK
	}
	eT = hW
	eU = eS
D:
	hX = eR - eT
	hY = hX >> 31
	bE = C + (hY - (hX ^ hY))
	rg = base.B2i32(bE <= 0)
	if bE <= 0 {
		bI = bE
		af = aR
		aU = rg
		aK = eU
		am = aS
		ag = ae
		goto h
	}
	bc = bE
	aj = O + 2
	bF = base.B2i32(16 < uint32(bE))
	cX = aS
	goto cK
cL:
	m.StepsLeft = b - 1
	ri = Fn422(m, R, aR, B)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		d = z
		e = bc
		f = aR
		g = aj
		h = bF
		i = cX
		j = ae
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 37
		goto a
	}
	aI = ri
	goto cM
cN:
	hZ = O
	goto cO
cP:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(c == 38) != 0 {
		goto fL
	}
	ic = cX
fM:
	aT = ic
	goto cQ
fL:
	eV = 0
	rn = m.G1
	if rn == 2 {
		goto fN
	}
	bG = aj
	h0 = eV
	h1 = eV
fO:
	rv = m.G1
	if rv == 2 {
		goto fP
	}
	eX = eV
fQ:
	rC = m.G1
	if rC == 0 {
		goto fR
	}
	cY = h0
	eY = h1
fS:
	rF = m.G1
	h2 = 0
	if base.B2i32(rF == h2)|base.B2i32(eX == h2) != 0 {
		goto fT
	}
	ak = cY
fU:
	rI = m.G1
	if rI == 0 {
		goto fV
	}
fW:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(eX == 1) != 0 {
		goto fX
	}
fY:
	rM = m.G1
	if rM == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rX = m.G1
	if rX == 1 {
		d = z
		e = bc
		f = aI
		g = aj
		h = bF
		i = cX
		j = ae
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 38
		goto a
	}
	ic = ib
	goto fM
fN:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 12
	rr = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(rr)))
	rs = *(*int32)(unsafe.Add(a, uint32(eW)))
	rt = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	ru = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	bG = rs
	h0 = ru
	h1 = rt
	goto fO
F:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = ia
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bG
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = eY
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 12
	ib = 0
	goto E
fP:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 4
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	eX = rB
	goto fQ
fR:
	rD = *(*int32)(unsafe.Add(a, _consts[6]))
	rE = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = rE
	eY = rD
	goto fS
fT:
	m.StepsLeft = b - 1
	rG = Fn2662(m, cY, eY, 10, 20)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		h9 = cY
		ia = 0
		goto F
	}
	ak = rG
	goto fU
fV:
	rJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = rJ&-253953 | 57344
	goto fW
fX:
	m.StepsLeft = b - 1
	Fn6011(m, ak)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	rL = m.G1
	if rL == h3 {
		h9 = ak
		ia = h3
		goto F
	}
	goto fY
fZ:
	h4 = bG >> 31
	h5 = h4 ^ bG - h4
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eZ&16384 != 0 {
		goto f0
	}
	rN = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = h5
	h7 = eZ
	h8 = 1
f1:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = h8
	if bG < 0 {
		goto f2
	}
f3:
	ib = ak
	goto E
f0:
	h6 = eZ&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(ak))) = h6
	h7 = h6
	h8 = h5
	goto f1
f2:
	*(*int32)(unsafe.Add(a, uint32(ak))) = h7 & -8193
	goto f3
cR:
	if bF != 0 {
		goto f4
	}
	ie = 16
f5:
	cZ = base.B2i32(1073741823 < uint32(bc))
	aJ = ie
	goto cS
f4:
	ie = bc
	goto f5
cU:
	e1 = 0
	r1 = m.G1
	if r1 == 2 {
		goto f6
	}
	bH = aJ
	ih = e1
	ii = e1
f7:
	r9 = m.G1
	if r9 == 2 {
		goto f8
	}
	e3 = e1
f9:
	sg = m.G1
	if sg == 0 {
		goto ga
	}
	c0 = ih
	e4 = ii
gb:
	sj = m.G1
	ij = 0
	if base.B2i32(sj == ij)|base.B2i32(e3 == ij) != 0 {
		goto gc
	}
	al = c0
gd:
	sm = m.G1
	if sm == 0 {
		goto ge
	}
gf:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(e3 == 1) != 0 {
		goto gg
	}
gh:
	sq = m.G1
	if sq == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	sB = m.G1
	if sB == 1 {
		d = z
		e = cZ
		f = aI
		g = aj
		h = aJ
		i = aT
		j = ae
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 39
		goto a
	}
	it = is
	goto cV
f6:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 12
	r5 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r6 = *(*int32)(unsafe.Add(a, uint32(e2)))
	r7 = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	bH = r6
	ih = r8
	ii = r7
	goto f7
H:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = ir
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 4
	sx = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bH
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(e6)+8)) = e4
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 12
	is = 0
	goto G
f8:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 4
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	e3 = sf
	goto f9
ga:
	sh = *(*int32)(unsafe.Add(a, _consts[6]))
	si = *(*int32)(unsafe.Add(a, _consts[4]))
	c0 = si
	e4 = sh
	goto gb
gc:
	m.StepsLeft = b - 1
	sk = Fn2662(m, c0, e4, 10, 20)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		iq = c0
		ir = 0
		goto H
	}
	al = sk
	goto gd
ge:
	sn = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = sn&-253953 | 57344
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn6011(m, al)
	a = m.M
	b = m.StepsLeft
	ik = 1
	sp = m.G1
	if sp == ik {
		iq = al
		ir = ik
		goto H
	}
	goto gh
gi:
	il = bH >> 31
	im = il ^ bH - il
	e5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if e5&16384 != 0 {
		goto gj
	}
	sr = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = im
	io = e5
	ip = 1
gk:
	*(*int32)(unsafe.Add(a, uint32(al+8))) = ip
	if bH < 0 {
		goto gl
	}
gm:
	is = al
	goto G
gj:
	in = e5&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(al))) = in
	io = in
	ip = im
	goto gk
gl:
	*(*int32)(unsafe.Add(a, uint32(al))) = io & -8193
	goto gm
cW:
	m.StepsLeft = b - 1
	sD = Fn479(m, aI, aT, c1)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		d = z
		e = c1
		f = aI
		g = aj
		h = aJ
		i = aT
		j = ae
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 40
		goto a
	}
	bd = sD
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = bd
	goto cZ
c0:
	m.StepsLeft = b - 1
	sH = Fn429(m, ae, bd)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		d = z
		e = bd
		f = aI
		g = aj
		h = aJ
		i = aT
		j = ae
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 41
		goto a
	}
	c2 = sH
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = c2
	eN = bd
	aR = aI
	hL = aj
	cV = aJ
	cW = aT
	ae = c2
	O = aj
	goto cI
c3:
	m.StepsLeft = b - 1
	sL = Fn432(m, ag, D)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		d = z
		e = bI
		f = af
		g = aU
		h = aK
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 42
		goto a
	}
	as = sL
	goto c4
c5:
	iu = af
	goto c6
c7:
	iv = sN
	goto c8
c9:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(c == 43) != 0 {
		goto gn
	}
	aL = aU
gp:
	sS = m.G1
	if sS != 0 {
		goto gq
	}
	c3 = base.B2i32(G+1073741824 < 0)
gr:
	sT = m.G1
	if c3|sT == 0 {
		goto gs
	}
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(c == 44) != 0 {
		goto gt
	}
	iK = aK
gu:
	fd = c3
	aV = iK
gv:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(c == 45) != 0 {
		goto gw
	}
	c5 = fd
gx:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(c == 46) != 0 {
		goto gy
	}
	c6 = c5
gz:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(c == 47) != 0 {
		goto gA
	}
	c7 = c6
gB:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(c == 48) != 0 {
		goto gC
	}
	fe = c7
gD:
	tI = m.G1
	if tI == 0 {
		goto gE
	}
gF:
	iM = fe
	iN = aL
	iO = aV
	goto da
gn:
	m.StepsLeft = b - 1
	sQ = Fn466(m, z, 21, ao)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		d = z
		e = as
		f = af
		g = aU
		h = aK
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 43
		goto a
	}
	aL = sQ
	goto gp
gq:
	c3 = z
	goto gr
gs:
	iw = 1
	ix = G << (uint(iw) % 32)
	fd = ix
	aV = ix | iw
	goto gv
gt:
	e7 = 0
	sV = m.G1
	if sV == 2 {
		goto gG
	}
	bJ = G
	iy = e7
	iz = e7
gH:
	s3 = m.G1
	if s3 == 2 {
		goto gI
	}
	e9 = e7
gJ:
	ta = m.G1
	if ta == 0 {
		goto gK
	}
	c4 = iy
	fa = iz
gL:
	td = m.G1
	iA = 0
	if base.B2i32(td == iA)|base.B2i32(e9 == iA) != 0 {
		goto gM
	}
	an = c4
gN:
	tg = m.G1
	if tg == 0 {
		goto gO
	}
gP:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(e9 == 1) != 0 {
		goto gQ
	}
gR:
	tk = m.G1
	if tk == 0 {
		goto gS
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tv = m.G1
	if tv == 1 {
		d = c3
		e = as
		f = af
		g = aL
		h = aK
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 44
		goto a
	}
	iK = iJ
	goto gu
gG:
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY - 12
	sZ = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(e8)))
	s1 = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	bJ = s0
	iy = s2
	iz = s1
	goto gH
J:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = iI
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bJ
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = iH
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = fa
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 12
	iJ = 0
	goto I
gI:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	e9 = s9
	goto gJ
gK:
	tb = *(*int32)(unsafe.Add(a, _consts[6]))
	tc = *(*int32)(unsafe.Add(a, _consts[4]))
	c4 = tc
	fa = tb
	goto gL
gM:
	m.StepsLeft = b - 1
	te = Fn2662(m, c4, fa, 10, 20)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		iH = c4
		iI = 0
		goto J
	}
	an = te
	goto gN
gO:
	th = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = th&-253953 | 57344
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn6011(m, an)
	a = m.M
	b = m.StepsLeft
	iB = 1
	tj = m.G1
	if tj == iB {
		iH = an
		iI = iB
		goto J
	}
	goto gR
gS:
	iC = bJ >> 31
	iD = iC ^ bJ - iC
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if fb&16384 != 0 {
		goto gT
	}
	tl = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = iD
	iF = fb
	iG = 1
gU:
	*(*int32)(unsafe.Add(a, uint32(an+8))) = iG
	if bJ < 0 {
		goto gV
	}
gW:
	iJ = an
	goto I
gT:
	iE = fb&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(an))) = iE
	iF = iE
	iG = iD
	goto gU
gV:
	*(*int32)(unsafe.Add(a, uint32(an))) = iF & -8193
	goto gW
gw:
	iL = 1
	m.StepsLeft = b - 1
	tx = Fn476(m, aV, -1, iL)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == iL {
		d = fd
		e = as
		f = af
		g = aL
		h = aV
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 45
		goto a
	}
	c5 = tx
	goto gx
gy:
	m.StepsLeft = b - 1
	tA = Fn467(m, c5)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		d = c5
		e = as
		f = af
		g = aL
		h = aV
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 46
		goto a
	}
	c6 = tA
	goto gz
gA:
	m.StepsLeft = b - 1
	tD = Fn432(m, aL, c6)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		d = c6
		e = as
		f = af
		g = aL
		h = aV
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 47
		goto a
	}
	c7 = tD
	goto gB
gC:
	m.StepsLeft = b - 1
	tG = Fn429(m, as, c7)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		d = c7
		e = as
		f = af
		g = aL
		h = aV
		i = am
		j = ag
		k = O
		l = G
		n = B
		o = C
		p = D
		q = R
		r = 48
		goto a
	}
	fe = tG
	goto gD
gE:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = fe
	goto gF
db:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = y + 56
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = y + 52
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = y + 60
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = y + 28
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = y + 48
	iP = y + 44
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = iP
	tK = *(*int32)(unsafe.Add(a, uint32(y)+48))
	tL = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = tL
	iR = tK
	goto dc
dd:
	m.G0 = y - -64
	m.StepsLeft = b
	return c8
df:
	tO = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = tO
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn497(m, fs, fr)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		d = fs
		e = fr
		f = iT
		g = iU
		h = iV
		i = iW
		j = iX
		k = iY
		l = iZ
		n = i0
		o = i1
		p = i2
		q = i3
		r = 49
		goto a
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn955(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var df, d, j, k, bs, dg, bt, dh, an, di, bu, dj, dk, dl, ao, dm int32
	var l, c, n, o, dn, do, dp, ap, dq, p, q, dr, bv, r, s, ds int32
	var aq, dt, bw, du, bx, dv, t, u, v, w, x, y, z, dw, ar, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, as int32
	var by, ah, ai, aj, ak, bz, bA, dx, dy, al, bB, at, dz, au, a, bC int32
	var av, am, f, bD, b, aw, ax, bE, ay, bF, bG, az, aA, bH, bI, aB int32
	var aC, bJ, aD, bK, bL, aE, aF, bM, bN, aG, aH, bO, aI, bP, bQ, aJ int32
	var aK, bR, bS, aL, aM, aN, bT, bU, bV, bW, bX, bY, g, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, aO, aP, cz, aQ, h, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, cA, br, cB, cC, i, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, dA, c7, dB int32
	var c8, c9, da, dC, db, dc, dD, dd, de, dE int32
	df = *(*int32)(unsafe.Add(e, uint32(l1)+20))
	d = 16711935
	j = 8
	k = 24
	bs = base.I32_rotr(df&d, j) | base.I32_rotr(df, k)&d
	dg = *(*int32)(unsafe.Add(e, uint32(l1)+12))
	bt = base.I32_rotr(dg&d, j) | base.I32_rotr(dg, k)&d
	dh = *(*int32)(unsafe.Add(e, uint32(l1)+44))
	an = base.I32_rotr(dh&d, j) | base.I32_rotr(dh, k)&d
	di = *(*int32)(unsafe.Add(e, uint32(l1)+8))
	bu = base.I32_rotr(di&d, j) | base.I32_rotr(di, k)&d
	dj = *(*int32)(unsafe.Add(e, uint32(l1)))
	dk = base.I32_rotr(dj&d, j) | base.I32_rotr(dj, k)&d
	dl = *(*int32)(unsafe.Add(e, uint32(l1)+32))
	ao = base.I32_rotr(dl&d, j) | base.I32_rotr(dl, k)&d
	dm = *(*int32)(unsafe.Add(e, uint32(l1)+52))
	l = base.I32_rotr(dm&d, j) | base.I32_rotr(dm, k)&d
	c = 1
	n = base.I32_rotl(bu^dk^ao^l, c)
	o = base.I32_rotl(bs^bt^an^n, c)
	dn = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	do = base.I32_rotr(dn&d, j) | base.I32_rotr(dn, k)&d
	dp = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	ap = base.I32_rotr(dp&d, j) | base.I32_rotr(dp, k)&d
	dq = *(*int32)(unsafe.Add(e, uint32(l1)+56))
	p = base.I32_rotr(dq&d, j) | base.I32_rotr(dq, k)&d
	q = base.I32_rotl(bt^do^ap^p, c)
	dr = *(*int32)(unsafe.Add(e, uint32(l1)+24))
	bv = base.I32_rotr(dr&d, j) | base.I32_rotr(dr, k)&d
	r = base.I32_rotl(ao^bv^p^o, c)
	s = base.I32_rotl(r^(an^ap^q), c)
	ds = *(*int32)(unsafe.Add(e, uint32(l1)+40))
	aq = base.I32_rotr(ds&d, j) | base.I32_rotr(ds, k)&d
	dt = *(*int32)(unsafe.Add(e, uint32(l1)+28))
	bw = base.I32_rotr(dt&d, j) | base.I32_rotr(dt, k)&d
	du = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	bx = base.I32_rotr(du&d, j) | base.I32_rotr(du, k)&d
	dv = *(*int32)(unsafe.Add(e, uint32(l1)+60))
	t = base.I32_rotr(dv&d, j) | base.I32_rotr(dv, k)&d
	u = base.I32_rotl(bx^bu^aq^t, c)
	v = base.I32_rotl(bw^bs^l^u, c)
	w = base.I32_rotl(aq^ao^n^v, c)
	x = base.I32_rotl(w^(l^an^o), c)
	y = base.I32_rotl(x^(n^p^r), c)
	z = base.I32_rotl(o^q^s^y, c)
	dw = *(*int32)(unsafe.Add(e, uint32(l1)+48))
	ar = base.I32_rotr(dw&d, j) | base.I32_rotr(dw, k)&d
	A = base.I32_rotl(ar^(bv^bx)^q, c)
	B = base.I32_rotl(A^(ap^bw^t), c)
	C = base.I32_rotl(p^ar^A^s, c)
	D = base.I32_rotl(B^(q^t)^C, c)
	E = base.I32_rotl(A^r^C^z, c)
	F = base.I32_rotl(E^(s^B^D), c)
	G = base.I32_rotl(aq^ar^u^B, c)
	H = base.I32_rotl(G^(l^t^v), c)
	I = base.I32_rotl(H^(n^u^w), c)
	J = base.I32_rotl(I^(o^v^x), c)
	K = base.I32_rotl(J^(r^w^y), c)
	L = base.I32_rotl(K^(s^x^z), c)
	N = base.I32_rotl(L^(y^C^E), c)
	O = base.I32_rotl(z^D^F^N, c)
	P = base.I32_rotl(A^u^G^D, c)
	Q = base.I32_rotl(P^(v^B^H), c)
	R = base.I32_rotl(C^G^P^F, c)
	S = base.I32_rotl(Q^(D^H)^R, c)
	T = base.I32_rotl(E^P^R^O, c)
	U = base.I32_rotl(T^(F^Q^S), c)
	V = base.I32_rotl(w^G^I^Q, c)
	W = base.I32_rotl(V^(x^H^J), c)
	X = base.I32_rotl(W^(y^I^K), c)
	Y = base.I32_rotl(X^(z^J^L), c)
	Z = base.I32_rotl(Y^(E^K^N), c)
	aa = base.I32_rotl(Z^(F^L^O), c)
	ab = base.I32_rotl(aa^(N^R^T), c)
	ac = base.I32_rotl(O^S^U^ab, c)
	ad = base.I32_rotl(I^P^V^S, c)
	ae = base.I32_rotl(ad^(J^Q^W), c)
	af = base.I32_rotl(R^V^ad^U, c)
	ag = base.I32_rotl(ae^(S^W)^af, c)
	as = base.I32_rotl(T^ad^af^ac, c)
	by = base.I32_rotl(as^(U^ae^ag), c)
	ah = base.I32_rotl(K^V^X^ae, c)
	ai = base.I32_rotl(ah^(L^W^Y), c)
	aj = base.I32_rotl(ai^(N^X^Z), c)
	ak = base.I32_rotl(aj^(O^Y^aa), c)
	bz = base.I32_rotl(ak^(T^Z^ab), c)
	bA = base.I32_rotl(bz^(U^aa^ac), c)
	dx = base.I32_rotl(bA^(ab^af^as), c)
	dy = base.I32_rotl(ac^ag^by^dx, c)
	al = base.I32_rotl(X^ad^ah^ag, c)
	bB = base.I32_rotl(al^(af^ah)^by, c)
	at = base.I32_rotl(Y^ae^ai^al, c)
	dz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(e, uint32(l0)))
	a = 5
	bC = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	f = 1518500249
	bD = dz + (dk + base.I32_rotl(au, a)) + (bC&(av^am) ^ av) + f
	b = 30
	aw = base.I32_rotl(bD, b)
	ax = base.I32_rotl(bC, b)
	bE = do + av + ((ax^am)&au ^ am) + base.I32_rotl(bD, a) + f
	ay = base.I32_rotl(au, b)
	bF = bu + am + (bD&(ax^ay) ^ ax) + base.I32_rotl(bE, a) + f
	bG = bt + ax + (bE&(aw^ay) ^ ay) + base.I32_rotl(bF, a) + f
	az = base.I32_rotl(bF, b)
	aA = base.I32_rotl(bE, b)
	bH = ay + bx + (bF&(aw^aA) ^ aw) + base.I32_rotl(bG, a) + f
	bI = bs + aw + (bG&(az^aA) ^ aA) + base.I32_rotl(bH, a) + f
	aB = base.I32_rotl(bI, b)
	aC = base.I32_rotl(bG, b)
	bJ = aA + bv + (bH&(az^aC) ^ az) + base.I32_rotl(bI, a) + f
	aD = base.I32_rotl(bH, b)
	bK = az + bw + (bI&(aD^aC) ^ aC) + base.I32_rotl(bJ, a) + f
	bL = ao + aC + (bJ&(aB^aD) ^ aD) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(bK, b)
	aF = base.I32_rotl(bJ, b)
	bM = aD + ap + (bK&(aF^aB) ^ aB) + base.I32_rotl(bL, a) + f
	bN = aq + aB + (bL&(aE^aF) ^ aF) + base.I32_rotl(bM, a) + f
	aG = base.I32_rotl(bN, b)
	aH = base.I32_rotl(bL, b)
	bO = aF + an + (bM&(aH^aE) ^ aE) + base.I32_rotl(bN, a) + f
	aI = base.I32_rotl(bM, b)
	bP = aE + ar + (bN&(aI^aH) ^ aH) + base.I32_rotl(bO, a) + f
	bQ = l + aH + (bO&(aG^aI) ^ aI) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bP, b)
	aK = base.I32_rotl(bO, b)
	bR = aI + p + (bP&(aG^aK) ^ aG) + base.I32_rotl(bQ, a) + f
	bS = t + aG + (bQ&(aJ^aK) ^ aK) + base.I32_rotl(bR, a) + f
	aL = base.I32_rotl(bS, b)
	aM = base.I32_rotl(bR, b)
	aN = base.I32_rotl(bQ, b)
	bT = n + aK + (bR&(aN^aJ) ^ aJ) + base.I32_rotl(bS, a) + f
	bU = q + aJ + (bS&(aM^aN) ^ aN) + base.I32_rotl(bT, a) + f
	bV = base.I32_rotl(bU, b)
	bW = base.I32_rotl(bT, b)
	bX = aN + u + (bT&(aM^aL) ^ aM) + base.I32_rotl(bU, a) + f
	bY = aM + o + (bU&(aL^bW) ^ aL) + base.I32_rotl(bX, a) + f
	g = 1859775393
	bZ = A + aL + (bV ^ bW ^ bX) + base.I32_rotl(bY, a) + g
	b0 = base.I32_rotl(bZ, b)
	b1 = base.I32_rotl(bY, b)
	b2 = base.I32_rotl(bX, b)
	b3 = bW + v + (b2 ^ bV ^ bY) + base.I32_rotl(bZ, a) + g
	b4 = r + bV + (b1 ^ b2 ^ bZ) + base.I32_rotl(b3, a) + g
	b5 = base.I32_rotl(b4, b)
	b6 = base.I32_rotl(b3, b)
	b7 = b2 + B + (b1 ^ b0 ^ b3) + base.I32_rotl(b4, a) + g
	b8 = b1 + w + (b0 ^ b6 ^ b4) + base.I32_rotl(b7, a) + g
	b9 = s + b0 + (b5 ^ b6 ^ b7) + base.I32_rotl(b8, a) + g
	ca = base.I32_rotl(b9, b)
	cb = base.I32_rotl(b8, b)
	cc = base.I32_rotl(b7, b)
	cd = b6 + G + (cc ^ b5 ^ b8) + base.I32_rotl(b9, a) + g
	ce = b5 + x + (cb ^ cc ^ b9) + base.I32_rotl(cd, a) + g
	cf = base.I32_rotl(ce, b)
	cg = base.I32_rotl(cd, b)
	ch = cc + C + (cb ^ ca ^ cd) + base.I32_rotl(ce, a) + g
	ci = cb + H + (ca ^ cg ^ ce) + base.I32_rotl(ch, a) + g
	cj = y + ca + (cf ^ cg ^ ch) + base.I32_rotl(ci, a) + g
	ck = base.I32_rotl(cj, b)
	cl = base.I32_rotl(ci, b)
	cm = base.I32_rotl(ch, b)
	cn = cg + D + (cm ^ cf ^ ci) + base.I32_rotl(cj, a) + g
	co = cf + I + (cl ^ cm ^ cj) + base.I32_rotl(cn, a) + g
	cp = base.I32_rotl(co, b)
	cq = base.I32_rotl(cn, b)
	cr = cm + z + (cl ^ ck ^ cn) + base.I32_rotl(co, a) + g
	cs = cl + P + (ck ^ cq ^ co) + base.I32_rotl(cr, a) + g
	ct = J + ck + (cp ^ cq ^ cr) + base.I32_rotl(cs, a) + g
	cu = base.I32_rotl(ct, b)
	cv = base.I32_rotl(cr, b)
	cw = cq + E + (cv ^ cp ^ cs) + base.I32_rotl(ct, a) + g
	cx = base.I32_rotl(cs, b)
	cy = cp + Q + (cv ^ cx ^ ct) + base.I32_rotl(cw, a) + g
	aO = K + cv + (cw ^ (cu ^ cx)) + base.I32_rotl(cy, a) + g
	aP = base.I32_rotl(cy, b)
	cz = base.I32_rotl(cw, b)
	aQ = cx + F + (cz ^ cu ^ cy) + base.I32_rotl(aO, a) + g
	h = 1894007588
	aR = V + cu + ((aO|aP)&cz | aO&aP) + base.I32_rotl(aQ, a) - h
	aS = base.I32_rotl(aR, b)
	aT = base.I32_rotl(aO, b)
	aU = cz + L + ((aT|aQ)&aP | aT&aQ) + base.I32_rotl(aR, a) - h
	aV = base.I32_rotl(aQ, b)
	aW = aP + R + ((aV|aR)&aT | aV&aR) + base.I32_rotl(aU, a) - h
	aX = W + aT + ((aU|aS)&aV | aU&aS) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aW, b)
	aZ = base.I32_rotl(aU, b)
	a0 = aV + N + ((aW|aZ)&aS | aW&aZ) + base.I32_rotl(aX, a) - h
	a1 = S + aS + ((aX|aY)&aZ | aX&aY) + base.I32_rotl(a0, a) - h
	a2 = base.I32_rotl(a1, b)
	a3 = base.I32_rotl(aX, b)
	a4 = aZ + X + ((a0|a3)&aY | a0&a3) + base.I32_rotl(a1, a) - h
	a5 = base.I32_rotl(a0, b)
	a6 = aY + O + ((a5|a1)&a3 | a5&a1) + base.I32_rotl(a4, a) - h
	a7 = ad + a3 + ((a4|a2)&a5 | a4&a2) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a6, b)
	a9 = base.I32_rotl(a4, b)
	ba = a5 + Y + ((a6|a9)&a2 | a6&a9) + base.I32_rotl(a7, a) - h
	bb = T + a2 + ((a7|a8)&a9 | a7&a8) + base.I32_rotl(ba, a) - h
	bc = base.I32_rotl(bb, b)
	bd = base.I32_rotl(a7, b)
	be = a9 + ae + ((ba|bd)&a8 | ba&bd) + base.I32_rotl(bb, a) - h
	bf = base.I32_rotl(ba, b)
	bg = a8 + Z + ((bf|bb)&bd | bf&bb) + base.I32_rotl(be, a) - h
	bh = U + bd + ((be|bc)&bf | be&bc) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bg, b)
	bj = base.I32_rotl(be, b)
	bk = bf + ah + ((bg|bj)&bc | bg&bj) + base.I32_rotl(bh, a) - h
	bl = aa + bc + ((bh|bi)&bj | bh&bi) + base.I32_rotl(bk, a) - h
	bm = base.I32_rotl(bl, b)
	bn = base.I32_rotl(bh, b)
	bo = base.I32_rotl(bk, b)
	bp = bj + af + ((bk|bn)&bi | bk&bn) + base.I32_rotl(bl, a) - h
	bq = bi + ai + (bn&(bl|bo) | bl&bo) + base.I32_rotl(bp, a) - h
	cA = base.I32_rotl(bq, b)
	br = base.I32_rotl(bp, b)
	cB = bn + ab + ((bp|bm)&bo | bp&bm) + base.I32_rotl(bq, a) - h
	cC = bo + ag + ((bq|br)&bm | bq&br) + base.I32_rotl(cB, a) - h
	i = 899497514
	cD = aj + bm + (cA ^ br ^ cB) + base.I32_rotl(cC, a) - i
	cE = base.I32_rotl(cD, b)
	cF = base.I32_rotl(cC, b)
	cG = base.I32_rotl(cB, b)
	cH = br + ac + (cG ^ cA ^ cC) + base.I32_rotl(cD, a) - i
	cI = cA + al + (cF ^ cG ^ cD) + base.I32_rotl(cH, a) - i
	cJ = base.I32_rotl(cI, b)
	cK = base.I32_rotl(cH, b)
	cL = cG + ak + (cE ^ cF ^ cH) + base.I32_rotl(cI, a) - i
	cM = cF + as + (cK ^ cE ^ cI) + base.I32_rotl(cL, a) - i
	cN = at + cE + (cJ ^ cK ^ cL) + base.I32_rotl(cM, a) - i
	cO = base.I32_rotl(cN, b)
	cP = base.I32_rotl(cM, b)
	cQ = base.I32_rotl(cL, b)
	cR = cK + bz + (cQ ^ cJ ^ cM) + base.I32_rotl(cN, a) - i
	cS = cJ + by + (cP ^ cQ ^ cN) + base.I32_rotl(cR, a) - i
	cT = base.I32_rotl(cS, b)
	cU = base.I32_rotl(cR, b)
	cV = base.I32_rotl(Z^ah^aj^at, c)
	cW = cV + cQ + (cO ^ cP ^ cR) + base.I32_rotl(cS, a) - i
	cX = cP + bA + (cU ^ cO ^ cS) + base.I32_rotl(cW, a) - i
	cY = bB + cO + (cT ^ cU ^ cW) + base.I32_rotl(cX, a) - i
	cZ = base.I32_rotl(cY, b)
	c0 = base.I32_rotl(cX, b)
	c1 = base.I32_rotl(cW, b)
	c2 = base.I32_rotl(aa^ai^ak^cV, c)
	c3 = c2 + cU + (c1 ^ cT ^ cX) + base.I32_rotl(cY, a) - i
	c4 = cT + dx + (c0 ^ c1 ^ cY) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	dA = base.I32_rotl(ag^ai^at^bB, c)
	c7 = dA + c1 + (cZ ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	dB = base.I32_rotl(ab^aj^bz^c2, c)
	c8 = dB + c0 + (c6 ^ cZ ^ c4) + base.I32_rotl(c7, a) - i
	c9 = dy + cZ + (c5 ^ c6 ^ c7) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = da + dz
	dC = base.I32_rotl(aj^al^cV^dA, c)
	db = base.I32_rotl(c7, b)
	dc = dC + c6 + (db ^ c5 ^ c8) + base.I32_rotl(c9, a) - i
	dD = base.I32_rotl(dc, b)
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = av + dD
	dd = base.I32_rotl(c8, b)
	de = base.I32_rotl(ac^ak^bA^dB, c) + c5 + (dd ^ db ^ c9) + base.I32_rotl(dc, a) - i
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = am + base.I32_rotl(de, b)
	dE = base.I32_rotl(al^as^bB^dy, c) + db + (dd ^ da ^ dc) + base.I32_rotl(de, a) - i
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = bC + dE
	*(*int32)(unsafe.Add(e, uint32(l0))) = au + base.I32_rotl(ak^at^c2^dC, c) + dd + (da ^ dD ^ de) + base.I32_rotl(dE, a) - i
	return
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, jx, jy, jz, jA, jB, j, jC, jD, jE, jF, jG, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, bH, b5, c, p, w, g int32
	var fS, fT, bI, z, fU, A, eb, as, B, ah, C, D, E, jV, jW, jX int32
	var jY, jZ, j0, j1, k, j2, j3, fV, cG, e, j4, cH, ec, ed, ee, ef int32
	var eg, eh, j5, j6, cI, b6, bh, ei, cJ, j7, fW, j8, j9, fX, ka, cK int32
	var kb, kc, fY, d, h, bJ, b7, bi, kd, ai, b8, fZ, ej, cL, f0, ke int32
	var ek, f1, el, em, kf, f2, kg, en, f3, f4, kh, ki, cM, cN, n, kj int32
	var kk, f5, kl, bj, km, f6, kn, ko, f7, f8, kp, cO, eo, ep, q, kq int32
	var eq, f9, ga, gb, gc, aj, ak, al, am, gd, er, bK, F, bk, cP, G int32
	var kr, ks, es, et, kt, ge, aX, eu, ev, ew, gf, aY, gg, gh, ex, cQ int32
	var ey, ku, kv, gi, gj, gk, ez, cR, bL, gl, eA, eB, gm, gn, kw, eC int32
	var eD, kx, aZ, cS, cT, b9, eE, ky, kz, kA, bM, kB, gp, gq, eF, kC int32
	var kD, eG, eH, gr, eI, eJ, eK, eL, eM, kE, bl, bm, bn, bo, bp, bq int32
	var a0, br, bs, bt, bu, kF, gs, gt, ca, bN, bv, at, au, eN, av, aw int32
	var ax, ay, kG, gu, eO, kH, cU, eP, eQ, kI, gv, az, eR, eS, kJ, gw int32
	var bO, eT, gx, gy, eU, eV, eW, kK, kL, gz, gA, eX, gB, eY, gC, kM int32
	var kN, gD, gE, cb, gF, gG, gH, gI, eZ, gJ, cV, e0, gK, gL, gM, gN int32
	var gO, gP, gQ, bP, bw, bx, cW, cX, x, by, kO, cY, gR, gS, gT, e1 int32
	var gU, e2, e3, kP, gV, gW, e4, gX, gY, gZ, g0, kQ, e5, g1, cZ, cc int32
	var kR, c0, bQ, a1, e6, kS, c1, kT, kU, kV, kW, kX, c2, kY, kZ, k0 int32
	var k1, c3, e7, g2, g3, k2, k3, k4, k5, k6, k7, k8, g4, k9, la, lb int32
	var e8, e9, lc, g5, ld, le, g6, lf, lg, lh, li, lj, lk, ll, c4, lm int32
	var ln, lo, g7, lp, cd, lq, g8, lr, ls, c5, ce, lt, g9, ha, hb, lu int32
	var hc, fa, cf, lv, hd, he, hf, hg, hh, hi, cg, ch, ci, c6, bR, lw int32
	var fb, lx, hj, fc, fd, fe, ff, fg, ly, lz, c7, lA, lB, lC, t, i int32
	var r, a2, cj, ck, f, y, aA, bz, u, cl, an, ao, ap, lD, hk, lE int32
	var c8, hl, hm, fh, hn, fi, bS, c9, H, lF, ho, da, lG, lH, lI, hp int32
	var lJ, fj, hq, bT, bU, hr, fk, hs, ht, hu, hv, fl, db, hw, hx, hy int32
	var hz, fm, fn, hA, hB, hC, fo, fp, hD, hE, bA, hF, hG, hH, hI, dc int32
	var fq, dd, hJ, hK, hL, hM, de, hN, hO, hP, hQ, hR, hS, fr, df, cm int32
	var dg, bV, lK, lL, lM, lN, dh, di, dj, fs, dk, hT, hU, cn, hV, lO int32
	var hW, hX, hY, hZ, h0, ft, h1, h2, h3, h4, h5, h6, dl, dm, dn, do int32
	var bB, bC, lP, fu, h7, fv, fw, lQ, h8, dp, h9, lR, dq, bW, bX, co int32
	var cp, bY, lS, lT, lU, dr, ds, lV, ia, fx, fy, fz, dt, cq, du, dv int32
	var cr, lW, lX, lY, v, cs, ct, a3, bZ, aB, dw, dx, a4, a5, aq, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, lZ, fA, l6, dy, dz, b0, b1, bf int32
	var fB, l7, dA, l8, l9, ma, mb, mc, dB, md, me, mf, mg, dC, fC, ib int32
	var ic, mh, mi, mj, mk, ml, mm, mn, id, mo, mp, mq, fD, fE, mr, ie int32
	var ms, mt, ig, mu, mv, mw, mx, my, mz, mA, dD, mB, mC, mD, ih, mE int32
	var cu, mF, ii, mG, mH, dE, cv, mI, mJ, ij, dF, mK, ik, il, cw, dG int32
	var dH, dI, dJ, dK, dL, cx, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, mL, fF, mM, im, in, io, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, ar, aM, aN, aO, aP, aQ, aR, aS, aT, aU, mN, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, mO, mP, fG, mQ, mR, mS, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, mT, mU, mV, mW, mX int32
	var mY, l, mZ, m0, m1 int32
	var iJ, m2, m3, ad, o, iK, iL, iM, b2, iN, iO, fH, fI, iP, dY, iQ int64
	var fJ, iR, iS, iT, iU, iV, b3, iW, iX, iY, iZ, fK, fL, i0, fM, i1 int64
	var fN, i2, i3, i4, dZ, cy, d0, d1, cz, cA, cB, cC, fO, fP, bD, bE int64
	var ae, i5, i6, m4, i7, m5, m6, i8, d2, m7, m8, i9, m9, na, ja, nb int64
	var jb, jc, jd, nc, je, nd, jf, jg, ne, jh, nf, ng, ji, d3, nh, ni int64
	var jj, nj, nk, jk, nl, fQ, jl, jm, nm, jn, nn, jo, fR, d4, bg, jp int64
	var jq, jr, no, d5, np, js, nq, jt, ju, bF, bG, b4, d6, cD, d7, d8 int64
	var cE, cF, d9, ea, aV, aW, jv, jw, af, ag int64
	s = 0
	iJ = 0
	jx = m.G1
	if jx == 2 {
		goto x
	}
	bH = l0
	b5 = l1
	c = l2
	p = l3
	w = l4
	g = l5
	fS = s
	fT = s
	bI = s
	z = s
	fU = s
	A = s
	eb = s
	as = s
	B = s
	ah = s
	C = s
	D = s
	E = s
	ad = iJ
	o = iJ
y:
	jV = m.G1
	if jV == 2 {
		goto z
	}
	k = s
A:
	j2 = m.G1
	if j2 == 0 {
		goto B
	}
	cG = fT
	e = fU
C:
	j4 = m.G1
	if j4 == 0 {
		goto D
	}
	cI = bH
	b6 = b5
	bh = fS
	ei = cG
	cJ = eb
E:
	j7 = m.G1
	fW = 0
	if base.B2i32(j7 == fW)|base.B2i32(k == fW) != 0 {
		goto F
	}
	fX = cI
G:
	ka = m.G1
	if ka == 0 {
		goto H
	}
	d = fX
	h = b6
	bJ = bh
	b7 = ei
	bi = cJ
I:
	kd = m.G1
	if kd == 0 {
		goto J
	}
	cM = w
	cN = b7
	n = as
K:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(k == 1) != 0 {
		goto L
	}
	bj = bJ
M:
	km = m.G1
	if km == 0 {
		goto N
	}
	cO = cM
	eo = cN
	ep = bI
	q = ah
O:
	kq = m.G1
	if kq == 0 {
		goto P
	}
	gb = cO
	gc = bi
	aj = B
	ak = C
	al = D
	am = E
Q:
	gd = gb
	er = bj
	bK = eo
	F = ep
	bk = z
	cP = A
	G = gc
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = m.G1
	if kr == 0 {
		goto S
	}
	aZ = gd
	cS = er
	cT = bK
	b9 = bk
	eE = cP
T:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(k == 2) != 0 {
		goto U
	}
	bM = cS
V:
	kB = m.G1
	if kB == 0 {
		goto W
	}
	eI = bM
	eJ = cT
	eK = F
	eL = eE
	eM = G
X:
	kE = m.G1
	if kE == 0 {
		gt = aZ
		ca = eI
		bN = eJ
		bv = eK
		at = b9
		au = eL
		eN = eM
		av = aj
		aw = ak
		ax = al
		ay = am
		goto Y
	}
	bl = aZ
	bm = eI
	bn = eJ
	bo = eK
	bp = b9
	bq = eL
	a0 = eM
	br = aj
	bs = ak
	bt = al
	bu = am
c:
	kF = m.G1
	if a0 != 0 {
		goto Z
	}
	gs = 1
aa:
	if gs == 0 {
		t = d
		i = h
		r = c
		a2 = p
		cj = bl
		ck = bm
		f = bn
		y = bo
		aA = bp
		bz = bq
		u = a0
		cl = br
		an = bs
		ao = bt
		ap = bu
		bD = ad
		bE = o
		goto d
	}
	gt = bl
	ca = bm
	bN = bn
	bv = bo
	at = bp
	au = bq
	eN = a0
	av = br
	aw = bs
	ax = bt
	ay = bu
Y:
	kG = m.G1
	if kG == 0 {
		goto ab
	}
	bP = c
	bw = p
	bx = gt
	cW = ca
	cX = bN
	x = bv
	by = eN
ac:
	kO = m.G1
	if kO == 0 {
		goto ad
	}
	c0 = h
	bQ = bP
	a1 = cW
	e6 = cX
	cz = ad
	cA = o
ae:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(k == 3) != 0 {
		goto af
	}
	cd = bx
ag:
	lq = m.G1
	if lq == 0 {
		goto ah
	}
	hf = c0
	hg = bQ
	hh = cd
	hi = e6
ai:
	cg = hf
	ch = hg
	ci = hh
	c6 = a1
	bR = hi
	cB = cz
	cC = cA
e:
	lw = m.G1
	if lw == 0 {
		goto aj
	}
	fc = cg
	fd = ch
	fe = ci
	ff = c6
	fg = bR
	fO = cB
	fP = cC
ak:
	ly = m.G1
	if ly == 0 {
		goto al
	}
	c7 = d
am:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(k == 4) != 0 {
		goto an
	}
ao:
	lC = m.G1
	if lC == 0 {
		goto ap
	}
	t = c7
	i = fc
	r = fd
	a2 = bw
	cj = fe
	ck = ff
	f = fg
	y = x
	aA = at
	bz = au
	u = by
	cl = av
	an = aw
	ao = ax
	ap = ay
	bD = fO
	bE = fP
d:
	lD = m.G1
	if lD == 0 {
		goto aq
	}
	fi = cj
	bS = ck
	c9 = bz
	H = cl
ar:
	lF = m.G1
	if lF == 0 {
		goto as
	}
	da = fi
at:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(k == 5) != 0 {
		goto au
	}
av:
	lI = m.G1
	if lI == 0 {
		dl = da
		dm = bS
		dn = y
		do = aA
		bB = c9
		bC = n
		bF = bD
		bG = bE
		goto f
	}
	hp = da
aw:
	lJ = m.G1
	if lJ == 0 {
		goto ax
	}
	fr = hp
	df = bS
	cm = y
	dg = aA
	bV = c9
	d4 = bD
	bg = bE
ay:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(k == 6) != 0 {
		goto az
	}
aA:
	lM = m.G1
	if lM == 0 {
		goto aB
	}
	h1 = fr
	h2 = df
	h3 = cm
	h4 = dg
	h5 = bV
	h6 = n
	ju = d4
aC:
	dl = h1
	dm = h2
	dn = h3
	do = h4
	bB = h5
	bC = h6
	bF = ju
	bG = bg
f:
	lP = m.G1
	if lP == 0 {
		goto aD
	}
	dq = r
	bW = a2
	bX = dl
	co = dm
	cp = dn
	bY = do
aE:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(k == 7) != 0 {
		goto aF
	}
aG:
	lU = m.G1
	if lU == 0 {
		goto aH
	}
	cq = dq
	du = co
	dv = f
	cr = cp
aI:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(k == 8) != 0 {
		goto aJ
	}
aK:
	lY = m.G1
	if lY == 0 {
		aC = t
		aD = i
		aE = cq
		aF = bW
		aG = bX
		aH = g
		aI = du
		aJ = dv
		aK = cr
		aL = bY
		ar = e
		aM = bB
		aN = u
		aO = k
		aP = bC
		aQ = H
		aR = q
		aS = an
		aT = ao
		aU = ap
		aV = bF
		aW = bG
		goto b
	}
	v = t
	cs = i
	ct = cq
	a3 = bW
	bZ = bX
	aB = g
	dw = du
	dx = dv
	a4 = cr
	a5 = bY
	aq = e
	a6 = bB
	a7 = u
	a8 = k
	a9 = bC
	ba = H
	bb = q
	bc = an
	bd = ao
	be = ap
	b4 = bF
	d6 = bG
l:
	lZ = m.G1
	if lZ == 0 {
		goto aL
	}
	b0 = cs
	b1 = ct
	bf = dw
	fB = dx
	cE = b4
	cF = d6
aM:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(a8 == 9) != 0 {
		goto aN
	}
	cu = bZ
aO:
	mF = m.G1
	if mF == 0 {
		goto aP
	}
	ik = cu
	il = fB
aQ:
	cw = v
	dG = b0
	dH = b1
	dI = a3
	dJ = ik
	dK = aB
	dL = bf
	cx = il
	dM = a4
	dN = a5
	dO = aq
	dP = a6
	dQ = a7
	dR = a8
	dS = a9
	dT = ba
	dU = bb
	dV = bc
	dW = bd
	dX = be
	d9 = cE
	ea = cF
g:
	mL = m.G1
	if mL == 0 {
		goto aR
	}
	in = cw
	io = dL
aS:
	aC = in
	aD = dG
	aE = dH
	aF = dI
	aG = dJ
	aH = dK
	aI = io
	aJ = cx
	aK = dM
	aL = dN
	ar = dO
	aM = dP
	aN = dQ
	aO = dR
	aP = dS
	aQ = dT
	aR = dU
	aS = dV
	aT = dW
	aU = dX
	aV = d9
	aW = ea
b:
	mN = m.G1
	if mN == 0 {
		goto aT
	}
	ip = aC
	iq = aD
	ir = aE
	is = aF
	it = aG
	iu = aH
	iv = aI
	iw = aJ
	ix = aK
	iy = aL
	iz = ar
	iA = aM
	iB = aN
	iC = aO
	iD = aP
	iE = aQ
	iF = aR
	iG = aS
	iH = aT
	iI = aU
	jv = aV
	jw = aW
aU:
	mO = m.G1
	if mO == 0 {
		goto aV
	}
	fG = ip
aW:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(iC == 10) != 0 {
		goto aX
	}
aY:
	mS = m.G1
	if mS == 0 {
		goto aZ
	}
	m.StepsLeft = b
	return
x:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 92
	jB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(j)))
	jD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	jI = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m2 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m3 = *(*int64)(unsafe.Add(a, uint32(j)+44))
	jK = *(*int32)(unsafe.Add(a, uint32(j)+52))
	jL = *(*int32)(unsafe.Add(a, uint32(j)+56))
	jM = *(*int32)(unsafe.Add(a, uint32(j)+60))
	jN = *(*int32)(unsafe.Add(a, uint32(j)+64))
	jO = *(*int32)(unsafe.Add(a, uint32(j)+68))
	jP = *(*int32)(unsafe.Add(a, uint32(j)+72))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+76))
	jR = *(*int32)(unsafe.Add(a, uint32(j)+80))
	jS = *(*int32)(unsafe.Add(a, uint32(j)+84))
	jT = *(*int32)(unsafe.Add(a, uint32(j)+88))
	jU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = jC
	b5 = jU
	c = jD
	p = jE
	w = jF
	g = jG
	fS = jH
	fT = jI
	bI = jJ
	z = jK
	fU = jL
	A = jM
	eb = jN
	as = jO
	B = jP
	ah = jQ
	C = jR
	D = jS
	E = jT
	ad = m2
	o = m3
	goto y
a:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = ac
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(l)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = ab
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 92
	m.StepsLeft = b
	return
z:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	k = j1
	goto A
B:
	j3 = m.G0
	fV = j3 - 80
	m.G0 = fV
	cG = base.B2i32(c == 0)
	e = fV
	goto C
D:
	if cG == 0 {
		goto a0
	}
	ef = cG
	eg = eb
a1:
	eh = bH + 24
	j5 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if j5 == 0 {
		aC = bH
		aD = b5
		aE = c
		aF = p
		aG = w
		aH = g
		aI = eh
		aJ = ef
		aK = bI
		aL = z
		ar = e
		aM = A
		aN = eg
		aO = k
		aP = as
		aQ = B
		aR = ah
		aS = C
		aT = D
		aU = E
		aV = ad
		aW = o
		goto b
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	cI = j6
	b6 = e + 16
	bh = eh
	ei = ef
	cJ = eg
	goto E
a0:
	cH = c<<2 + b5 - 4
	ec = c
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cH)))
	if ed != 0 {
		d = bH
		h = b5
		bJ = cH
		b7 = ec
		bi = ed
		goto I
	}
	ee = ec - 1
	if ee != 0 {
		cH = cH - 4
		ec = ee
		goto a2
	}
	ef = ee
	eg = ed
	goto a1
F:
	m.StepsLeft = b - 1
	j8 = Fn1592(m, cI, w, b6)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		I = cI
		J = b6
		K = c
		L = p
		N = w
		O = g
		P = bh
		Q = ei
		R = bI
		S = z
		T = e
		U = A
		V = cJ
		W = as
		X = B
		Y = ah
		Z = C
		aa = D
		ab = E
		af = ad
		ag = o
		ac = 0
		goto a
	}
	fX = j8
	goto G
H:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cK != 0 {
		goto a3
	}
a4:
	kc = *(*int32)(unsafe.Add(a, uint32(bh)))
	fY = cK + kc
	*(*int32)(unsafe.Add(a, uint32(bh))) = fY
	aC = fY
	aD = b6
	aE = c
	aF = p
	aG = w
	aH = g
	aI = bh
	aJ = cK
	aK = bI
	aL = z
	ar = e
	aM = A
	aN = cJ
	aO = k
	aP = as
	aQ = B
	aR = ah
	aS = C
	aT = D
	aU = E
	aV = ad
	aW = o
	goto b
a3:
	kb = *(*int32)(unsafe.Add(a, uint32(bh)))
	base.MemoryFill(m, kb, int32(48), cK)
	goto a4
J:
	if w != 0 {
		ki = *(*int32)(unsafe.Add(a, uint32(d+4)))
		cM = e + 12
		cN = ki
		n = w - 1
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b8 = c - 1
	switch b8 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	iK = 0
	if ai != 0 {
		ej = h
		b2 = iK
		goto h
	}
	aC = d
	aD = h
	aE = b8
	aF = p
	aG = w
	aH = g
	aI = bJ
	aJ = b7
	aK = ai
	aL = z
	ar = e
	aM = A
	aN = bi
	aO = k
	aP = as
	aQ = B
	aR = ah
	aS = C
	aT = D
	aU = E
	aV = iK
	aW = o
	goto b
h:
	cL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cL&1 == 0 {
		goto a7
	}
	f0 = cL - 1
	iN = int64(*(*int32)(unsafe.Add(a, uint32(d+4))))
	iO = base.I64_div_u_s(b2, iN)
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2-iO*iN))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(ai+f0))) = uint8(ke)
	ek = f0
	fH = iO
a8:
	if cL != 1 {
		goto a9
	}
	f3 = w
	f4 = ek
	iR = b2
	iS = fH
ba:
	kh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cw = d
	dG = ej
	dH = b8
	dI = p
	dJ = f3
	dK = g
	dL = f4
	cx = kh
	dM = ai
	dN = z
	dO = e
	dP = A
	dQ = bi
	dR = k
	dS = as
	dT = B
	dU = ah
	dV = C
	dW = D
	dX = E
	d9 = iR
	ea = iS
	goto g
a6:
	iM = *(*int64)(unsafe.Add(a, uint32(h)))
	fZ = base.B2i32(ai == 0)
	if ai == 0 {
		v = d
		cs = fZ
		ct = b8
		a3 = p
		bZ = w
		aB = g
		dw = bJ
		dx = b7
		a4 = ai
		a5 = z
		aq = e
		a6 = A
		a7 = bi
		a8 = k
		a9 = as
		ba = B
		bb = ah
		bc = C
		bd = D
		be = E
		b4 = iM
		d6 = o
		goto l
	}
	ej = fZ
	b2 = iM
	goto h
a5:
	iL = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	if ai != 0 {
		ej = h
		b2 = iL
		goto h
	}
	v = d
	cs = h
	ct = b8
	a3 = p
	bZ = w
	aB = g
	dw = bJ
	dx = b7
	a4 = ai
	a5 = z
	aq = e
	a6 = A
	a7 = bi
	a8 = k
	a9 = as
	ba = B
	bb = ah
	bc = C
	bd = D
	be = E
	b4 = iL
	d6 = o
	goto l
a7:
	ek = cL
	fH = b2
	goto a8
a9:
	f1 = d + 4
	el = ek
	fI = fH
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = el + ai
	iP = int64(*(*int32)(unsafe.Add(a, uint32(f1))))
	dY = base.I64_div_u_s(fI, iP)
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fI-dY*iP))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(em-1))) = uint8(kf)
	f2 = 2
	iQ = int64(*(*int32)(unsafe.Add(a, uint32(f1))))
	fJ = base.I64_div_u_s(dY, iQ)
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dY-fJ*iQ))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(em-f2))) = uint8(kg)
	en = el - f2
	if en != 0 {
		el = en
		fI = fJ
		goto bb
	}
	f3 = em
	f4 = en
	iR = dY
	iS = fJ
	goto ba
L:
	m.StepsLeft = b - 1
	kk = Fn1592(m, cN, n, cM)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	kl = m.G1
	if kl == f5 {
		I = d
		J = h
		K = c
		L = p
		N = cM
		O = g
		P = bJ
		Q = cN
		R = bI
		S = z
		T = e
		U = A
		V = bi
		W = n
		X = B
		Y = ah
		Z = C
		aa = D
		ab = E
		af = ad
		ag = o
		ac = f5
		goto a
	}
	bj = kk
	goto M
N:
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if f6&16384 != 0 {
		goto bc
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	ko = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	f7 = kn
	f8 = ko
bd:
	kp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = base.B2i32(0 < n)
	eo = f8
	ep = f7
	q = kp
	goto O
bc:
	f7 = bj + 8
	f8 = int32(uint32(f6)>>15) & 7
	goto bd
P:
	if cO != 0 {
		eq = 4
		f9 = c << 2
		ga = f9 - eq
		gb = f9
		gc = n
		aj = d + eq
		ak = h - eq
		al = ga
		am = ga + h
		goto Q
	}
	bl = cO
	bm = bj
	bn = eo
	bo = ep
	bp = z
	bq = A
	a0 = n
	br = B
	bs = C
	bt = D
	bu = E
	goto c
S:
	if uint32(c) < uint32(bK) {
		eC = bk
		eD = cP
		goto i
	}
	ks = base.B2i32(c != bK)
	if c != bK {
		t = d
		i = h
		r = c
		a2 = p
		cj = ks
		ck = er
		f = bK
		y = F
		aA = bk
		bz = cP
		u = G
		cl = aj
		an = ak
		ao = al
		ap = am
		bD = ad
		bE = o
		goto d
	}
	es = am
	et = c
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = *(*int32)(unsafe.Add(a, uint32(es)))
	if kt != 0 {
		aX = et
		goto bf
	}
	ge = et - 1
	if ge != 0 {
		es = es - 4
		et = ge
		goto be
	}
	aX = 0
bf:
	eu = c
	ev = F + al
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew != 0 {
		aY = eu
		goto bh
	}
	gf = eu - 1
	if gf != 0 {
		eu = gf
		ev = ev - 4
		goto bg
	}
	aY = 0
bh:
	if uint32(aX) < uint32(aY) {
		eC = bk
		eD = ew
		goto i
	}
	gg = base.B2i32(uint32(aX) <= uint32(aY))
	if gg == 0 {
		goto bi
	}
	if aX == 0 {
		goto bj
	}
	gh = 2
	ex = ak + aX<<(uint(gh)%32)
	cQ = aY<<(uint(gh)%32) + F - 4
	ey = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ex)))
	kv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if ku != kv {
		cR = cQ
		bL = ey
		goto m
	}
	gi = 4
	gj = ex - gi
	gk = cQ - gi
	ez = ey + 1
	if ez != aX {
		ex = gj
		cQ = gk
		ey = ez
		goto bk
	}
	bl = aY
	bm = gj
	bn = c
	bo = F
	bp = gk
	bq = ez
	a0 = G
	br = aj
	bs = ak
	bt = al
	bu = am
	goto c
i:
	kx = *(*int32)(unsafe.Add(a, uint32(aj)))
	aZ = G - 1
	cS = e + 12
	cT = kx
	b9 = eC
	eE = eD
	goto T
bi:
	bl = aY
	bm = gg
	bn = c
	bo = F
	bp = bk
	bq = ew
	a0 = G
	br = aj
	bs = ak
	bt = al
	bu = am
	goto c
m:
	gl = base.B2i32(aX != bL)
	if gl == 0 {
		goto bl
	}
	eA = 2
	eB = (bL ^ -1) << (uint(eA) % 32)
	gm = *(*int32)(unsafe.Add(a, uint32(eB+(aX<<(uint(eA)%32)+h))))
	gn = *(*int32)(unsafe.Add(a, uint32(eB+(F+aY<<(uint(eA)%32)))))
	kw = base.B2i32(uint32(gm) < uint32(gn))
	if uint32(gm) < uint32(gn) {
		eC = cR
		eD = bL
		goto i
	}
	bl = kw
	bm = eB
	bn = c
	bo = F
	bp = cR
	bq = bL
	a0 = G
	br = aj
	bs = ak
	bt = al
	bu = am
	goto c
bj:
	cR = bk
	bL = 0
	goto m
bl:
	bl = aY
	bm = gl
	bn = c
	bo = F
	bp = cR
	bq = bL
	a0 = G
	br = aj
	bs = ak
	bt = al
	bu = am
	goto c
U:
	m.StepsLeft = b - 1
	kz = Fn1592(m, cT, aZ, cS)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		I = d
		J = h
		K = c
		L = p
		N = aZ
		O = g
		P = cS
		Q = cT
		R = F
		S = b9
		T = e
		U = eE
		V = G
		W = n
		X = aj
		Y = q
		Z = ak
		aa = al
		ab = am
		af = ad
		ag = o
		ac = 2
		goto a
	}
	bM = kz
	goto V
W:
	gp = *(*int32)(unsafe.Add(a, uint32(bM)))
	gq = 0
	eF = base.B2i32(gp&16384 == gq)
	if eF == gq {
		goto bm
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	kD = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	eG = kC
	eH = kD
bn:
	gr = base.B2i32(1 < G)
	if 1 < G {
		gd = aZ
		er = gr
		bK = eH
		F = eG
		bk = b9
		cP = eF
		G = aZ
		goto R
	}
	eI = gr
	eJ = eH
	eK = eG
	eL = eF
	eM = aZ
	goto X
bm:
	eG = bM + 8
	eH = int32(uint32(gp)>>15) & 7
	goto bn
Z:
	gs = kF
	goto aa
ab:
	gu = base.B2i32(uint32(c) < uint32(bN))
	if gu == 0 {
		goto bo
	}
	gG = gu
	gH = eN
bp:
	gI = d + 24
	eZ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if eZ == 0 {
		goto bq
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cV = q<<1 - gJ
	if cV != 0 {
		goto br
	}
bs:
	e0 = d + 24
	gK = *(*int32)(unsafe.Add(a, uint32(e0)))
	gL = cV + gK
	*(*int32)(unsafe.Add(a, uint32(e0))) = gL
	gM = gK
	gN = gJ
	gO = cV
	gP = e0
	gQ = gL
bt:
	bP = c - 1
	bw = gM
	bx = gN
	cW = gO
	cX = gP
	x = gQ
	by = gH
	goto ac
bo:
	eO = 0
	kH = base.B2i32(c != bN)
	if c != bN {
		t = d
		i = h
		r = c
		a2 = p
		cj = kH
		ck = ca
		f = bN
		y = bv
		aA = at
		bz = au
		u = eO
		cl = av
		an = aw
		ao = ax
		ap = ay
		bD = ad
		bE = o
		goto d
	}
	cU = 0
	if c == cU {
		az = cU
		goto n
	}
	eP = c<<2 + h - 4
	eQ = c
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if kI != 0 {
		az = eQ
		goto n
	}
	gv = eQ - 1
	if gv != 0 {
		eP = eP - 4
		eQ = gv
		goto bu
	}
	az = 0
n:
	if c == 0 {
		bO = cU
		goto o
	}
	eR = c
	eS = c<<2 + bv - 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kJ != 0 {
		goto bw
	}
	gw = eR - 1
	if gw != 0 {
		eR = gw
		eS = eS - 4
		goto bv
	}
	bO = cU
o:
	if uint32(az) < uint32(bO) {
		cb = -1
		goto j
	}
	if uint32(bO) < uint32(az) {
		cb = 1
		goto j
	}
	eT = 0
	if az == eT {
		eX = eT
		goto p
	}
	gx = 2
	gy = 4
	eU = bO<<(uint(gx)%32) + bv - gy
	eV = az<<(uint(gx)%32) + h - gy
	eW = eT
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = *(*int32)(unsafe.Add(a, uint32(eV)))
	kL = *(*int32)(unsafe.Add(a, uint32(eU)))
	if kK != kL {
		eX = eW
		goto p
	}
	gz = 4
	gA = eW + 1
	if az != gA {
		eU = eU - gz
		eV = eV - gz
		eW = gA
		goto bx
	}
	cb = 0
j:
	gF = base.B2i32(0 <= cb)
	if 0 <= cb {
		t = d
		i = h
		r = c
		a2 = p
		cj = gF
		ck = ca
		f = c
		y = bv
		aA = at
		bz = au
		u = eO
		cl = av
		an = aw
		ao = ax
		ap = ay
		bD = ad
		bE = o
		goto d
	}
	gG = gF
	gH = eO
	goto bp
bw:
	bO = eR
	goto o
p:
	if eX != az {
		goto by
	}
	gE = 0
bz:
	cb = gE
	goto j
by:
	gB = -1
	eY = 2
	gC = (eX ^ gB) << (uint(eY) % 32)
	kM = *(*int32)(unsafe.Add(a, uint32(gC+(h+az<<(uint(eY)%32)))))
	kN = *(*int32)(unsafe.Add(a, uint32(bv+bO<<(uint(eY)%32)+gC)))
	if uint32(kM) < uint32(kN) {
		goto bA
	}
	gD = 1
bB:
	gE = gD
	goto bz
bA:
	gD = gB
	goto bB
bq:
	gM = gI
	gN = gG
	gO = ca
	gP = eZ
	gQ = 0
	goto bt
br:
	base.MemoryFill(m, eZ, int32(48), cV)
	goto bs
ad:
	switch bP {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	iT = 0
	if x != 0 {
		b3 = iT
		goto k
	}
	aC = d
	aD = h
	aE = bP
	aF = bw
	aG = bx
	aH = g
	aI = cW
	aJ = cX
	aK = x
	aL = at
	ar = e
	aM = au
	aN = by
	aO = k
	aP = n
	aQ = av
	aR = q
	aS = aw
	aT = ax
	aU = ay
	aV = iT
	aW = o
	goto b
q:
	if dZ == 0 {
		aC = d
		aD = h
		aE = bP
		aF = bw
		aG = bx
		aH = g
		aI = cW
		aJ = cX
		aK = x
		aL = at
		ar = e
		aM = au
		aN = by
		aO = k
		aP = n
		aQ = av
		aR = q
		aS = aw
		aT = ax
		aU = ay
		aV = dZ
		aW = o
		goto b
	}
	cy = int64(*(*int32)(unsafe.Add(a, uint32(d+4))))
	e5 = 0
	d0 = dZ
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = base.I64_div_u_s(d0, cy)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(d0-cy*d1))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(e5+e+79))) = uint8(g1)
	cZ = e5 - 1
	if uint64(cy) <= uint64(d0) {
		e5 = cZ
		d0 = d1
		goto bE
	}
	cc = g - cZ
	kR = base.B2i32(2147483647 <= uint32(cc))
	if 2147483647 <= uint32(cc) {
		fc = kR
		fd = g1
		fe = bx
		ff = cZ
		fg = cc
		fO = d1
		fP = cy
		goto ak
	}
	c0 = d + 20
	bQ = cc + 1
	a1 = cZ
	e6 = cc
	cz = d1
	cA = cy
	goto ae
k:
	cY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cY&1 == 0 {
		goto bF
	}
	gR = cY - 1
	iW = int64(*(*int32)(unsafe.Add(a, uint32(d+4))))
	iX = base.I64_div_u_s(b3, iW)
	iY = b3 - iX*iW
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(iY))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(x+gR))) = uint8(gS)
	gT = gS
	e1 = gR
	iZ = iY
	fK = iX
bG:
	if cY != 1 {
		goto bH
	}
	gX = gT
	gY = bx
	gZ = e1
	i3 = iZ
	i4 = fK
bI:
	g0 = d + 16
	kQ = *(*int32)(unsafe.Add(a, uint32(g0)))
	cg = g0
	ch = gX
	ci = gY
	c6 = gZ
	bR = kQ
	cB = i3
	cC = i4
	goto e
bD:
	iV = *(*int64)(unsafe.Add(a, uint32(h)))
	if x == 0 {
		dZ = iV
		goto q
	}
	b3 = iV
	goto k
bC:
	iU = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	if x != 0 {
		b3 = iU
		goto k
	}
	dZ = iU
	goto q
bF:
	gT = bP
	e1 = cY
	iZ = b3
	fK = b3
	goto bG
bH:
	gU = d + 4
	e2 = e1
	fL = fK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = e2 + x
	i0 = int64(*(*int32)(unsafe.Add(a, uint32(gU))))
	fM = base.I64_div_u_s(fL, i0)
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fL-fM*i0))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(e3-1))) = uint8(kP)
	gV = 2
	i1 = int64(*(*int32)(unsafe.Add(a, uint32(gU))))
	fN = base.I64_div_u_s(fM, i1)
	i2 = fM - fN*i1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(i2))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(e3-gV))) = uint8(gW)
	e4 = e2 - gV
	if e4 != 0 {
		e2 = e4
		fL = fN
		goto bJ
	}
	gX = gW
	gY = e3
	gZ = e4
	i3 = i2
	i4 = fN
	goto bI
af:
	c1 = 0
	kT = m.G1
	if kT == 2 {
		goto bK
	}
	c3 = c1
	e7 = bQ
	g2 = c1
	g3 = c1
bL:
	k2 = m.G1
	if k2 == 2 {
		goto bM
	}
	g4 = c1
bN:
	k9 = m.G1
	if k9 == 0 {
		goto bO
	}
	e8 = g2
	e9 = g3
bP:
	lc = m.G1
	g5 = 0
	if base.B2i32(lc == g5)|base.B2i32(g4 == g5) != 0 {
		goto bQ
	}
	g6 = c3
bR:
	lf = m.G1
	if lf == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lp = m.G1
	if lp == 1 {
		I = d
		J = c0
		K = bQ
		L = bw
		N = bx
		O = g
		P = a1
		Q = e6
		R = x
		S = at
		T = e
		U = au
		V = by
		W = n
		X = av
		Y = q
		Z = aw
		aa = ax
		ab = ay
		af = cz
		ag = cA
		ac = 3
		goto a
	}
	cd = g7
	goto ag
bK:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 16
	kX = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(c2)))
	kZ = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = kY
	e7 = kZ
	g2 = k1
	g3 = k0
	goto bL
bT:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = e8
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 16
	g7 = 0
	goto r
bM:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	g4 = k8
	goto bN
bO:
	la = *(*int32)(unsafe.Add(a, _consts[8]))
	lb = *(*int32)(unsafe.Add(a, _consts[9]))
	e8 = lb
	e9 = la
	goto bP
bQ:
	m.StepsLeft = b - 1
	ld = Fn5236(m, e8, c3, e7, e9)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		goto bT
	}
	g6 = ld
	goto bR
bS:
	g7 = g6
	goto r
ah:
	*(*int32)(unsafe.Add(a, uint32(c0))) = cd
	g8 = cd + 12
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	if lr&32 != 0 {
		goto bU
	}
	c5 = g8
bV:
	ce = d + 24
	*(*int32)(unsafe.Add(a, uint32(ce))) = c5
	lt = *(*int32)(unsafe.Add(a, uint32(d)))
	g9 = 0
	ha = base.B2i32(lt == g9)
	if ha == g9 {
		goto bW
	}
	hc = ha
bX:
	if a1 == 0 {
		goto bY
	}
	fa = 0
	cf = fa - a1
	lv = base.B2i32(cf == fa)
	if cf == fa {
		cg = lv
		ch = bQ
		ci = ce
		c6 = a1
		bR = cf
		cB = cz
		cC = cA
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	he = a1 + e + 80
	base.MemoryCopy(m, hd, he, cf)
	hf = hd
	hg = he
	hh = ce
	hi = cf
	goto ai
bU:
	ls = *(*int32)(unsafe.Add(a, uint32(g8)))
	c5 = ls
	goto bV
bW:
	hb = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb
	lu = 45
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(lu)
	hc = hb
	goto bX
bY:
	cg = hc
	ch = bQ
	ci = ce
	c6 = a1
	bR = 0
	cB = cz
	cC = cA
	goto e
aj:
	fb = d + 24
	lx = *(*int32)(unsafe.Add(a, uint32(fb)))
	hj = bR + lx
	*(*int32)(unsafe.Add(a, uint32(fb))) = hj
	aC = hj
	aD = cg
	aE = ch
	aF = bw
	aG = ci
	aH = g
	aI = fb
	aJ = bR
	aK = x
	aL = at
	ar = e
	aM = au
	aN = by
	aO = k
	aP = n
	aQ = av
	aR = q
	aS = aw
	aT = ax
	aU = ay
	aV = cB
	aW = cC
	goto b
al:
	lz = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = lz
	goto am
an:
	m.StepsLeft = b - 1
	Fn2311(m, c7, 16815894, 0)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		I = c7
		J = fc
		K = fd
		L = bw
		N = fe
		O = g
		P = ff
		Q = fg
		R = x
		S = at
		T = e
		U = au
		V = by
		W = n
		X = av
		Y = q
		Z = aw
		aa = ax
		ab = ay
		af = fO
		ag = fP
		ac = 4
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if u == n {
		fh = bz
		goto s
	}
	hk = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if hk == 0 {
		fh = bz
		goto s
	}
	lE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c8 = (q - lE) << 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8
	if c8 != 0 {
		goto bZ
	}
b0:
	hl = t + 24
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm + c8
	fh = hm
s:
	hn = *(*int32)(unsafe.Add(a, uint32(y+f<<2-4)))
	fi = hn
	bS = base.I32_clz(hn)
	c9 = fh
	H = r + 1
	goto ar
bZ:
	base.MemoryFill(m, hk, int32(48), c8)
	goto b0
as:
	if bS != 0 {
		hp = fi
		goto aw
	}
	ho = r<<2 + i
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	da = ho
	goto at
au:
	m.StepsLeft = b - 1
	Fn1569(m, i, H, y, f)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		I = t
		J = i
		K = r
		L = a2
		N = da
		O = g
		P = bS
		Q = f
		R = y
		S = aA
		T = e
		U = c9
		V = u
		W = n
		X = H
		Y = q
		Z = an
		aa = ao
		ab = ap
		af = bD
		ag = bE
		ac = 5
		goto a
	}
	goto av
ax:
	fj = H<<2 + i
	ae = base.I64_extend_i32_u(bS)
	if f == 0 {
		fo = y
		fp = aA
		goto t
	}
	hq = f & 3
	i5 = 0
	if uint32(f) < 4 {
		goto b1
	}
	bT = fj
	bU = y
	hr = f & -4
	i6 = i5
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(bU))))
	i7 = m4 << (uint(ae) % 64)
	m5 = i7 | i6
	*(*uint32)(unsafe.Add(a, uint32(bT))) = uint32(m5)
	fk = 4
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(bU+fk))))
	i8 = m6 << (uint(ae) % 64)
	d2 = 32
	m7 = i8 | int64(uint64(i7)>>(uint(d2)%64))
	*(*uint32)(unsafe.Add(a, uint32(bT+fk))) = uint32(m7)
	hs = 8
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(bU+hs))))
	i9 = m8 << (uint(ae) % 64)
	m9 = i9 | int64(uint64(i8)>>(uint(d2)%64))
	*(*uint32)(unsafe.Add(a, uint32(bT+hs))) = uint32(m9)
	ht = 12
	na = int64(*(*uint32)(unsafe.Add(a, uint32(bU+ht))))
	ja = na << (uint(ae) % 64)
	nb = ja | int64(uint64(i9)>>(uint(d2)%64))
	*(*uint32)(unsafe.Add(a, uint32(bT+ht))) = uint32(nb)
	hu = 16
	hv = bT + hu
	fl = bU + hu
	jb = int64(uint64(ja) >> (uint(d2) % 64))
	db = hr - fk
	if db != 0 {
		bT = hv
		bU = fl
		hr = db
		i6 = jb
		goto b2
	}
	if hq == 0 {
		fo = fl
		fp = db
		goto t
	}
	hw = hv
	hx = fl
	hy = db
	jc = jb
b3:
	hz = hq
	fm = hw
	fn = hx
	jd = jc
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = int64(*(*uint32)(unsafe.Add(a, uint32(fn))))
	je = nc << (uint(ae) % 64)
	nd = je | jd
	*(*uint32)(unsafe.Add(a, uint32(fm))) = uint32(nd)
	hA = 4
	hB = fn + hA
	hC = hz - 1
	if hC != 0 {
		hz = hC
		fm = fm + hA
		fn = hB
		jd = int64(uint64(je) >> 32)
		goto b4
	}
	fo = hB
	fp = hy
t:
	hD = 3
	hE = r & hD
	jf = 0
	if uint32(hD) <= uint32(r-1) {
		goto b5
	}
	hJ = i
	hK = fo
	hL = fp
	jl = jf
b6:
	hM = hE
	de = hJ
	jm = jl
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = int64(*(*uint32)(unsafe.Add(a, uint32(de))))
	jn = nm << (uint(ae) % 64)
	nn = jn | jm
	*(*uint32)(unsafe.Add(a, uint32(de))) = uint32(nn)
	hN = de + 4
	jo = int64(uint64(jn) >> 32)
	hO = hM - 1
	if hO != 0 {
		hM = hO
		de = hN
		jm = jo
		goto b7
	}
	hP = hN
	hQ = hK
	hR = hL
	fR = jo
b8:
	hS = r<<2 + i
	*(*uint32)(unsafe.Add(a, uint32(hS))) = uint32(fR)
	fr = hS
	df = hP
	cm = hQ
	dg = hR
	bV = fj
	d4 = fR
	bg = ae
	goto ay
b1:
	hw = fj
	hx = y
	hy = aA
	jc = i5
	goto b3
b5:
	bA = i
	hF = r & -4
	jg = jf
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(bA))))
	jh = ne << (uint(ae) % 64)
	nf = jh | jg
	*(*uint32)(unsafe.Add(a, uint32(bA))) = uint32(nf)
	hG = 4
	hH = bA + hG
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(hH))))
	ji = ng << (uint(ae) % 64)
	d3 = 32
	nh = ji | int64(uint64(jh)>>(uint(d3)%64))
	*(*uint32)(unsafe.Add(a, uint32(hH))) = uint32(nh)
	hI = bA + 8
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(hI))))
	jj = ni << (uint(ae) % 64)
	nj = jj | int64(uint64(ji)>>(uint(d3)%64))
	*(*uint32)(unsafe.Add(a, uint32(hI))) = uint32(nj)
	dc = bA + 12
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(dc))))
	jk = nk << (uint(ae) % 64)
	nl = jk | int64(uint64(jj)>>(uint(d3)%64))
	*(*uint32)(unsafe.Add(a, uint32(dc))) = uint32(nl)
	fq = bA + 16
	fQ = int64(uint64(jk) >> (uint(d3) % 64))
	dd = hF - hG
	if dd != 0 {
		bA = fq
		hF = dd
		jg = fQ
		goto b9
	}
	if hE == 0 {
		hP = fq
		hQ = dd
		hR = dc
		fR = fQ
		goto b8
	}
	hJ = fq
	hK = dd
	hL = dc
	jl = fQ
	goto b6
az:
	m.StepsLeft = b - 1
	Fn1569(m, i, H, bV, f)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		I = t
		J = i
		K = r
		L = a2
		N = fr
		O = g
		P = df
		Q = f
		R = cm
		S = dg
		T = e
		U = bV
		V = u
		W = n
		X = H
		Y = q
		Z = an
		aa = ao
		ab = ap
		af = d4
		ag = bg
		ac = 6
		goto a
	}
	goto aA
aB:
	lN = base.B2i32(f == 0)
	if f == 0 {
		dl = lN
		dm = df
		dn = cm
		do = dg
		bB = bV
		bC = n
		bF = d4
		bG = bg
		goto f
	}
	dh = f<<2 + i
	if f == 1 {
		goto ca
	}
	di = f & 1
	dj = f & -2
	fs = 0
	dk = f<<2 + i - 4
	jp = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = 32
	jr = int64(*(*uint32)(unsafe.Add(a, uint32(dk))))
	no = int64(uint64(jp<<(uint(jq)%64)|jr) >> (uint(bg) % 64))
	*(*uint32)(unsafe.Add(a, uint32(dk))) = uint32(no)
	hT = 2
	hU = dh + (fs^1073741822)<<(uint(hT)%32)
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(hU))))
	np = int64(uint64(jr<<(uint(jq)%64)|d5) >> (uint(bg) % 64))
	*(*uint32)(unsafe.Add(a, uint32(hU))) = uint32(np)
	cn = fs + hT
	hV = base.B2i32(dj != cn)
	if dj != cn {
		fs = cn
		dk = dk - 8
		jp = d5
		goto cb
	}
	lO = base.B2i32(di == 0)
	if di == 0 {
		dl = cn
		dm = lO
		dn = hV
		do = dh
		bB = dj
		bC = di
		bF = d5
		bG = bg
		goto f
	}
	hW = cn
	hX = hV
	hY = dj
	hZ = di
	js = d5
cc:
	h0 = (hW ^ -1) << 2
	ft = dh + h0
	nq = int64(*(*uint32)(unsafe.Add(a, uint32(ft))))
	jt = int64(uint64(nq|js<<32) >> (uint(bg) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ft))) = uint32(jt)
	h1 = h0
	h2 = ft
	h3 = hX
	h4 = dh
	h5 = hY
	h6 = hZ
	ju = jt
	goto aC
ca:
	hW = 0
	hX = cm
	hY = bV
	hZ = n
	js = 0
	goto cc
aD:
	fu = 0
	h7 = H - f
	if h7 == fu {
		dp = fu
		goto u
	}
	fv = h7
	fw = r<<2 + i
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fw)))
	if lQ != 0 {
		dp = fv
		goto u
	}
	h8 = fv - 1
	if h8 != 0 {
		fv = h8
		fw = fw - 4
		goto cd
	}
	dp = 0
u:
	h9 = r + a2
	lR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dq = h9 - (dp + f)
	bW = g + lR
	bX = h9
	co = dp
	cp = fu
	bY = f<<2 + i
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1599(m, t, bY, co, dq, u, bW)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		I = t
		J = i
		K = dq
		L = bW
		N = bX
		O = g
		P = co
		Q = f
		R = cp
		S = bY
		T = e
		U = bB
		V = u
		W = bC
		X = H
		Y = q
		Z = an
		aa = ao
		ab = ap
		af = bF
		ag = bG
		ac = 7
		goto a
	}
	goto aG
aH:
	if f == 0 {
		fy = co
		fz = f
		dt = cp
		goto v
	}
	dr = f<<2 + i - 4
	ds = f
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if lV != 0 {
		goto cf
	}
	ia = dr - 4
	fx = ds - 1
	if fx != 0 {
		dr = ia
		ds = fx
		goto ce
	}
	fy = ia
	fz = fx
	dt = cp
v:
	cq = bX - dt
	du = fy
	dv = fz
	cr = dt
	goto aI
cf:
	fy = dr
	fz = ds
	dt = ds
	goto v
aJ:
	m.StepsLeft = b - 1
	Fn1599(m, t, i, cr, cq, u, g)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		I = t
		J = i
		K = cq
		L = bW
		N = bX
		O = g
		P = du
		Q = dv
		R = cr
		S = bY
		T = e
		U = bB
		V = u
		W = bC
		X = H
		Y = q
		Z = an
		aa = ao
		ab = ap
		af = bF
		ag = bG
		ac = 8
		goto a
	}
	goto aK
aL:
	if b4 == 0 {
		aC = v
		aD = cs
		aE = ct
		aF = a3
		aG = bZ
		aH = aB
		aI = dw
		aJ = dx
		aK = a4
		aL = a5
		ar = aq
		aM = a6
		aN = a7
		aO = a8
		aP = a9
		aQ = ba
		aR = bb
		aS = bc
		aT = bd
		aU = be
		aV = b4
		aW = d6
		goto b
	}
	cD = int64(*(*int32)(unsafe.Add(a, uint32(v+4))))
	fA = 0
	d7 = b4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = base.I64_div_u_s(d7, cD)
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(d7-cD*d8))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(fA+aq+79))) = uint8(l6)
	dy = fA - 1
	if uint64(cD) <= uint64(d7) {
		fA = dy
		d7 = d8
		goto cg
	}
	dz = aB - dy
	if 2147483647 <= uint32(dz) {
		ip = v
		iq = cs
		ir = ct
		is = a3
		it = bZ
		iu = aB
		iv = dy
		iw = dz
		ix = a4
		iy = a5
		iz = aq
		iA = a6
		iB = a7
		iC = a8
		iD = a9
		iE = ba
		iF = bb
		iG = bc
		iH = bd
		iI = be
		jv = d8
		jw = cD
		goto aU
	}
	b0 = v + 20
	b1 = dz + 1
	bf = dy
	fB = dz
	cE = d8
	cF = cD
	goto aM
aN:
	dA = 0
	l8 = m.G1
	if l8 == 2 {
		goto ch
	}
	dC = dA
	fC = b1
	ib = dA
	ic = dA
ci:
	mh = m.G1
	if mh == 2 {
		goto cj
	}
	id = dA
ck:
	mo = m.G1
	if mo == 0 {
		goto cl
	}
	fD = ib
	fE = ic
cm:
	mr = m.G1
	ie = 0
	if base.B2i32(mr == ie)|base.B2i32(id == ie) != 0 {
		goto cn
	}
	ig = dC
co:
	mu = m.G1
	if mu == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mE = m.G1
	if mE == 1 {
		I = v
		J = b0
		K = b1
		L = a3
		N = bZ
		O = aB
		P = bf
		Q = fB
		R = a4
		S = a5
		T = aq
		U = a6
		V = a7
		W = a9
		X = ba
		Y = bb
		Z = bc
		aa = bd
		ab = be
		af = cE
		ag = cF
		ac = 9
		goto a
	}
	cu = ih
	goto aO
ch:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 16
	mc = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = *(*int32)(unsafe.Add(a, uint32(dB)))
	me = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	dC = md
	fC = me
	ib = mg
	ic = mf
	goto ci
cq:
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = 0
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 4
	mA = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = fD
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 16
	ih = 0
	goto w
cj:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	id = mn
	goto ck
cl:
	mp = *(*int32)(unsafe.Add(a, _consts[8]))
	mq = *(*int32)(unsafe.Add(a, _consts[9]))
	fD = mq
	fE = mp
	goto cm
cn:
	m.StepsLeft = b - 1
	ms = Fn5236(m, fD, dC, fC, fE)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		goto cq
	}
	ig = ms
	goto co
cp:
	ih = ig
	goto w
aP:
	*(*int32)(unsafe.Add(a, uint32(b0))) = cu
	ii = cu + 12
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	if mG&32 != 0 {
		goto cr
	}
	dE = ii
cs:
	cv = v + 24
	*(*int32)(unsafe.Add(a, uint32(cv))) = dE
	mI = *(*int32)(unsafe.Add(a, uint32(v)))
	if mI != 0 {
		goto ct
	}
cu:
	if bf == 0 {
		goto cv
	}
	ij = 0
	dF = ij - bf
	if dF == ij {
		cw = v
		dG = b0
		dH = b1
		dI = a3
		dJ = cv
		dK = aB
		dL = bf
		cx = dF
		dM = a4
		dN = a5
		dO = aq
		dP = a6
		dQ = a7
		dR = a8
		dS = a9
		dT = ba
		dU = bb
		dV = bc
		dW = bd
		dX = be
		d9 = cE
		ea = cF
		goto g
	}
	mK = *(*int32)(unsafe.Add(a, uint32(v+24)))
	base.MemoryCopy(m, mK, bf+aq+80, dF)
	ik = cv
	il = dF
	goto aQ
cr:
	mH = *(*int32)(unsafe.Add(a, uint32(ii)))
	dE = mH
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(cv))) = dE + 1
	mJ = 45
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(mJ)
	goto cu
cv:
	cw = v
	dG = b0
	dH = b1
	dI = a3
	dJ = cv
	dK = aB
	dL = bf
	cx = 0
	dM = a4
	dN = a5
	dO = aq
	dP = a6
	dQ = a7
	dR = a8
	dS = a9
	dT = ba
	dU = bb
	dV = bc
	dW = bd
	dX = be
	d9 = cE
	ea = cF
	goto g
aR:
	fF = cw + 24
	mM = *(*int32)(unsafe.Add(a, uint32(fF)))
	im = cx + mM
	*(*int32)(unsafe.Add(a, uint32(fF))) = im
	in = im
	io = fF
	goto aS
aT:
	m.G0 = ar + 80
	m.StepsLeft = b
	return
aV:
	mP = *(*int32)(unsafe.Add(a, _consts[0]))
	fG = mP
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2311(m, fG, 16815894, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		I = fG
		J = iq
		K = ir
		L = is
		N = it
		O = iu
		P = iv
		Q = iw
		R = ix
		S = iy
		T = iz
		U = iA
		V = iB
		W = iD
		X = iE
		Y = iF
		Z = iG
		aa = iH
		ab = iI
		af = jv
		ag = jw
		ac = 10
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1600(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j6, j7, j8, j9, ka, at, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var f, v, f7, bI, bh, bJ, bK, f8, bL, kk, kl, km, kn, ko, kp, kq int32
	var e, kr, ks, f9, bi, d, kt, ga, ku, gb, kv, kw, kx, ky, kz, bj int32
	var kA, kB, kC, kD, kE, aS, aH, gc, cW, bk, kF, kG, kH, kI, kJ, kK int32
	var kL, bM, kM, kN, gd, ge, aI, kO, ay, kP, gf, kQ, gg, gh, kR, kS int32
	var kT, kU, kV, cX, kW, kX, kY, bN, cY, gi, kZ, k0, k1, k2, k3, k4 int32
	var k5, gj, k6, k7, cZ, k8, gk, k9, la, gl, lb, lc, ld, le, lf, lg int32
	var lh, c0, li, lj, lk, gm, ll, c1, lm, gn, ln, gp, bO, c2, gq, lo int32
	var bP, lp, c3, bQ, bR, lq, c4, lr, ls, lt, lu, lv, bS, lw, lx, ly int32
	var lz, bT, c5, gr, gs, lA, lB, lC, lD, lE, lF, lG, gt, lH, lI, lJ int32
	var c6, c7, lK, gu, lL, lM, gv, lN, lO, lP, lQ, lR, lS, lT, bU, lU int32
	var lV, lW, gw, gx, lX, gy, c8, gz, lY, gA, gB, gC, lZ, l2, c9, l3 int32
	var l4, l5, da, db, dc, dd, l6, l7, l8, l9, ma, mb, bl, mc, md, me int32
	var gD, mf, de, mg, gE, mh, df, gF, mi, mj, gG, dg, bV, bW, bm, aT int32
	var n, mk, dh, az, gH, ml, di, mm, bn, gI, dj, dk, bX, dl, mn, gJ int32
	var mo, mp, mq, gK, dm, dn, aA, do, w, mr, ms, mt, gL, dp, dq, dr int32
	var bY, mu, bZ, ds, dt, gM, du, b0, b1, dv, mv, gN, mw, mx, my, mz int32
	var mA, dw, mB, mC, mD, b2, dx, gO, mE, mF, mG, mH, mI, mJ, mK, gP int32
	var mL, mM, dy, mN, gQ, mO, mP, gR, mQ, mR, mS, mT, mU, mV, mW, dz int32
	var mX, mY, mZ, gS, m0, dA, m1, b3, ap, aq, m2, bo, m3, ar, m4, m5 int32
	var m6, g, m7, m8, bp, m9, b4, na, b5, nb, nc, nd, ne, nf, b6, ng int32
	var nh, ni, nj, b7, dB, gT, gU, nk, nl, nm, nn, no, np, nq, gV, nr int32
	var ns, nt, dC, dD, nu, gW, nv, nw, gX, nx, ny, nz, nA, nB, nC, nD int32
	var b8, nE, nF, nG, gY, nH, bq, nI, gZ, nJ, nK, dE, nL, dF, g0, b9 int32
	var nM, g1, dG, nN, ca, nO, nP, nQ, nR, nS, cb, nT, nU, nV, nW, cc int32
	var dH, g2, g3, nX, nY, nZ, n0, n1, n2, n3, g4, n4, n5, n6, dI, dJ int32
	var n7, g5, n8, n9, g6, oa, ob, oc, od, oe, of, og, cd, oh, oi, oj int32
	var g7, ok, br, ol, g8, g9, ha, om, hb, hc, ce, aB, au, on, oo, dK int32
	var op, oq, or, os, ot, dL, ou, ov, ow, as, hd, he, ox, oy, oz, oA int32
	var oB, oC, oD, dM, oE, oF, oG, hf, oH, dN, dO, oI, hg, oJ, oK, aC int32
	var oL, oM, oN, oO, hh, oP, oQ, hi, hj, oR, oS, oT, oU, oV, oW, dP int32
	var oX, oY, oZ, cf, o0, dQ, o1, hk, hl, aJ, hm, hn, dR, dS, dT, o2 int32
	var o3, dU, dV, dW, dX, cg, bs, bt, aK, aU, o4, ho, o5, o6, hp, o7 int32
	var o8, dY, ch, hq, o9, pa, hr, hs, dZ, d0, d1, ht, pb, hu, aL, pc int32
	var pd, hv, pe, pf, hw, pg, ph, d2, pi, hx, hy, hz, d3, j, k, o int32
	var p, q, r, s, t, pj, aV, pk, pl, pm, pn, po, B, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, aW, hA, x, hB, hC, hD int32
	var hE, l, bu, hF, ci, av, aM, pC, pD, pE, pF, pG, pH, pI, A, pJ int32
	var pK, d4, d5, pL, pM, hG, d6, d7, hH, cj, c, i, pN, d8, ck, d9 int32
	var hI, hJ, ea, cl, pO, cm, eb, cn, co, pP, hK, hL, pQ, pR, pS, pT int32
	var pU, ec, pV, pW, pX, cp, ed, hM, pY, pZ, p0, p1, p2, p3, p4, hN int32
	var p5, p6, ee, p7, hO, p8, p9, hP, qa, qb, qc, qd, qe, qf, qg, ef int32
	var qh, qi, qj, hQ, qk, eg, ql, cq, an, C, bv, qm, bw, eh, hR, qn int32
	var bx, aX, y, u, qo, qp, qq, by, aY, qr, hS, qs, qt, qu, qv, qw int32
	var bz, qx, qy, qz, qA, qB, ei, ej, ek, el, hT, qC, qD, qE, qF, qG int32
	var qH, qI, hU, qJ, em, hV, qK, hW, hX, en, eo, qL, hY, cr, hZ, qM int32
	var qN, h0, qO, qP, qQ, qR, qS, qT, qU, bA, qV, qW, qX, h1, h2, qY int32
	var z, qZ, q0, q1, q2, q3, h3, q4, q5, ep, eq, er, q6, q7, h4, es int32
	var h5, h6, q8, h7, cs, aZ, ct, h8, q9, cu, ra, h9, a0, cv, rb, rc int32
	var rd, cw, re, rf, rg, ia, ib, a1, et, ao, rh, ic, ri, eu, rj, rk int32
	var id, a2, aN, aD, aw, rl, ev, ew, rm, bB, ie, ex, a3, ey, aO, ez int32
	var cx, rn, cy, ro, rp, rq, rr, rs, cz, rt, ru, rv, rw, cA, eA, ig int32
	var ih, rx, ry, rz, rA, rB, rC, rD, ii, rE, rF, rG, eB, eC, rH, ij int32
	var rI, rJ, ik, rK, rL, rM, rN, rO, rP, rQ, cB, rR, rS, rT, il, rU int32
	var bC, rV, im, rW, in, io, rX, a4, ip, rY, cC, rZ, iq, ir, eD, aE int32
	var aF, eE, cD, r0, is, r1, it, iu, iv, aP, cE, aG, r2, iw, ix, cF int32
	var cG, r3, iy, r4, r5, r6, r7, r8, cH, r9, sa, sb, sc, cI, eF, eG int32
	var eH, sd, se, sf, sg, sh, si, sj, eI, sk, iz, iA, sl, sm, bD, sn int32
	var so, sp, iB, sq, eJ, sr, iC, iD, ss, st, su, sv, sw, sx, cJ, sy int32
	var sz, sA, iE, sB, iF, iG, a5, cK, sC, cL, sD, sE, sF, iH, sG, eK int32
	var eL, iI, iJ, sH, iK, a6, a7, bE, bF, bG, a8, sI, sJ, sK, eM, iL int32
	var sL, sM, eN, sN, cM, eO, cN, sO, sP, sQ, iM, sR, iN, sS, sT, iO int32
	var iP, iQ, iR, iS, eP, iT, iU, iV, iW, iX, iY, iZ, sU, eQ, eR, eS int32
	var eT, eU, cO, eV, eW, eX, eY, eZ, sV, i0, sW, sX, sY, sZ, s0, i1 int32
	var s1, s2, e0, i2, s3, s4, s5, s6, s7, s8, s9, i3, ta, tb, e1, tc int32
	var e2, e3, td, i4, te, tf, tg, th, ti, tj, tk, tl, i5, tm, tn, to int32
	var tp, tq, e4, e5, i6, e6, e7, e8, e9, fa, fb, fc, fd, tr, ts, cP int32
	var tt, tu, tv, fe, ff, i7, fg, fh, fi, fj, fk, fl, fm, fn, tw, tx int32
	var cQ, ty, tz, tA, i8, i9, ja, jb, jc, jd, je, jf, fo, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, tB, ju, tC, tD, tE int32
	var tF, tG, jv, tH, tI, fp, jw, tJ, tK, tL, tM, tN, tO, tP, jx, tQ int32
	var tR, cR, tS, fq, fr, tT, jy, tU, tV, tW, tX, tY, tZ, t0, t1, jz int32
	var t2, t3, t4, t5, t6, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, t7, t8, t9 int32
	var ua, ub, uc, ac, ud, ue, uf, fs, ft, fu, fv, fw, jA, jB, fx, fy int32
	var fz, jC, ug, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, a9, ba, bb int32
	var bc, bd, aQ, be, bf, aR, bg, uh, fA, cS, fB, fC, fD, fE, fF, fG int32
	var fH, fI, ui, jN, uj, uk, ul, um, un, jO, uo, up, fJ, jP, uq, ur int32
	var us, ut, uu, uv, uw, jQ, ux, uy, fK, uz, fL, fM, uA, jR, uB, uC int32
	var uD, uE, uF, uG, uH, uI, jS, uJ, uK, uL, uM, uN, jT, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, uO, uP, cT, uQ, uR, uS, jU, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, uT, uU, cU, uV, uW, uX, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, uY, uZ, f5, u0, u1, u2, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, u3, u4, u5, u6, u7, u8, ax, u9, va, vb int32
	var vc, vd, ve, vf, f6, cV, bH, j5 int64
	h = 0
	j6 = m.G1
	if j6 == 2 {
		goto A
	}
	f = l0
	v = l1
	f7 = h
	bI = h
	bh = h
	bJ = h
	bK = h
	f8 = h
	bL = h
B:
	kk = m.G1
	if kk == 2 {
		goto C
	}
	e = h
D:
	kr = m.G1
	if kr == 0 {
		goto E
	}
	bi = f7
	d = f8
F:
	kt = m.G1
	if bi != 0 {
		goto G
	}
	ga = 1
H:
	if ga != 0 {
		goto I
	}
	gE = bJ
J:
	mh = m.G1
	if mh == 0 {
		goto K
	}
	bV = bi
	bW = bI
	bm = gE
	aT = bK
	n = bL
L:
	mk = m.G1
	if mk == 0 {
		goto M
	}
	dj = bV
	dk = bW
	bX = bh
	dl = bm
N:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
P:
	mp = m.G1
	if mp == 0 {
		goto Q
	}
	gK = aT
R:
	dm = dj
	dn = dk
	aA = bX
	do = dl
	w = gK
i:
	mr = m.G1
	if mr == 0 {
		goto S
	}
	dq = dm
	dr = dn
	bY = do
T:
	mu = m.G1
	if mu|dq == 0 {
		goto U
	}
	b0 = dq
	b1 = dr
	dv = bY
V:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	dA = dv
X:
	m1 = m.G1
	if m1 == 0 {
		a9 = f
		ba = v
		bb = b0
		bc = b1
		bd = aA
		aQ = dA
		be = e
		bf = w
		aR = d
		bg = n
		goto c
	}
	b3 = b0
	ap = b1
	aq = dA
Y:
	m2 = m.G1
	if m2 == 0 {
		goto Z
	}
	bo = b3
aa:
	m3 = m.G1
	if m3 == 0 {
		goto ab
	}
	ar = aA
ac:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	g = v
ae:
	m7 = m.G1
	if m7 == 0 {
		goto af
	}
	bp = bo
ag:
	m9 = m.G1
	if m9 == 0 {
		goto ah
	}
	b4 = bp
ai:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	bq = aq
ak:
	nI = m.G1
	if nI == 0 {
		goto al
	}
	g0 = b4
	b9 = bq
am:
	nM = m.G1
	if nM == 0 {
		goto an
	}
	dG = g0
ao:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	br = b9
aq:
	ol = m.G1
	if ol != 0 {
		goto ar
	}
	g8 = br + 12
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	ha = base.B2i32(g9&32 == 0)
	if g9&32 == 0 {
		ce = ha
		aB = br
		au = g8
		goto j
	}
	om = *(*int32)(unsafe.Add(a, uint32(g8)))
	hb = ha
	hc = om
as:
	ce = hb
	aB = br
	au = hc
j:
	on = m.G1
	if on == 0 {
		goto at
	}
au:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(e == 6) != 0 {
		goto av
	}
	dQ = ce
aw:
	o1 = m.G1
	if o1 == 0 {
		goto ax
	}
	cg = f
	bs = dQ
	bt = ar
	aK = w
	aU = n
ay:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(e == 7) != 0 {
		goto az
	}
	hp = cg
aA:
	o7 = m.G1
	if o7 == 0 {
		goto aB
	}
	j = hp
	k = g
	o = bs
	p = au
	q = bt
	r = aB
	s = aK
	t = aU
aC:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(e == 8) != 0 {
		goto aD
	}
	jD = j
	jE = k
	jF = o
	jG = p
	jH = q
	jI = r
	jJ = e
	jK = s
	jL = d
	jM = t
aE:
	a9 = jD
	ba = jE
	bb = jF
	bc = jG
	bd = jH
	aQ = jI
	be = jJ
	bf = jK
	aR = jL
	bg = jM
c:
	uh = m.G1
	if uh == 0 {
		goto aF
	}
	fA = a9
	cS = ba
	fB = bb
	fC = bc
	fD = bd
	fE = aQ
	fF = be
	fG = bf
	fH = aR
	fI = bg
aG:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(fF == 9) != 0 {
		goto aH
	}
aI:
	uN = m.G1
	if uN == 0 {
		goto aJ
	}
	jT = fA
	fN = cS
	fO = fB
	fP = fC
	fQ = fD
	fR = fE
	fS = fF
	fT = fG
	fU = fH
	fV = fI
aK:
	uO = m.G1
	if uO == 0 {
		goto aL
	}
	cT = jT
aM:
	uQ = m.G1
	if base.B2i32(uQ == 0)|base.B2i32(fS == 10) != 0 {
		goto aN
	}
aO:
	uS = m.G1
	if uS == 0 {
		goto aP
	}
	jU = cT
	fW = fN
	fX = fO
	fY = fP
	fZ = fQ
	f0 = fR
	f1 = fS
	f2 = fT
	f3 = fU
	f4 = fV
aQ:
	uT = m.G1
	if uT == 0 {
		goto aR
	}
	cU = jU
aS:
	uV = m.G1
	if base.B2i32(uV == 0)|base.B2i32(f1 == 11) != 0 {
		goto aT
	}
aU:
	uX = m.G1
	if uX == 0 {
		goto aV
	}
	jV = cU
	jW = fW
	jX = fX
	jY = fY
	jZ = fZ
	j0 = f0
	j1 = f1
	j2 = f2
	j3 = f3
	j4 = f4
aW:
	uY = m.G1
	if uY == 0 {
		goto aX
	}
	f5 = jV
aY:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(j1 == 12) != 0 {
		goto aZ
	}
a0:
	u2 = m.G1
	if u2 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 36
	ka = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(at)))
	kc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(at)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(at)+20))
	kg = *(*int32)(unsafe.Add(a, uint32(at)+24))
	kh = *(*int32)(unsafe.Add(a, uint32(at)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(at)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	f = kb
	v = kj
	f7 = kc
	bI = kd
	bh = ke
	bJ = kf
	bK = kg
	f8 = kh
	bL = ki
	goto B
a:
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = am
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 + 4
	u8 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ad
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(ax)+32)) = al
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 36
	m.StepsLeft = b
	return 0
C:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	e = kq
	goto D
E:
	ks = m.G0
	f9 = ks - 16
	m.G0 = f9
	bi = base.B2i32(f&1 == 0)
	d = f9
	goto F
G:
	ga = kt
	goto H
I:
	ku = m.G1
	gb = 0
	if base.B2i32(ku == gb)|base.B2i32(e == gb) != 0 {
		goto a2
	}
	de = bJ
a3:
	mg = m.G1
	if mg == 0 {
		a9 = f
		ba = v
		bb = bi
		bc = bI
		bd = bh
		aQ = de
		be = e
		bf = bK
		aR = d
		bg = bL
		goto c
	}
	gE = de
	goto J
a2:
	kv = m.G1
	if kv == 2 {
		goto a4
	}
	aS = f
	aH = v
	gc = h
	cW = h
	bk = h
a5:
	kF = m.G1
	if kF == 2 {
		goto a6
	}
	bM = h
a7:
	kM = m.G1
	if kM == 0 {
		goto a8
	}
	ge = h
	aI = gc
a9:
	kO = m.G1
	if kO == 0 {
		goto ba
	}
	ay = cW
bb:
	kP = m.G1
	if ay != 0 {
		goto bc
	}
	gf = 1
bd:
	if gf != 0 {
		goto be
	}
	gn = aS
bf:
	ln = m.G1
	if ln == 0 {
		goto bg
	}
	bQ = gn
	bR = bk
bh:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(bM == 1) != 0 {
		goto bi
	}
	gy = bQ
bj:
	c8 = gy
	gz = bR
bk:
	lY = m.G1
	if lY == 0 {
		goto bl
	}
	gA = c8
	gB = ay
	gC = gz
bm:
	lZ = m.G1
	if lZ == 0 {
		goto bn
	}
	c9 = gA
bo:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(bM == 2) != 0 {
		goto bp
	}
bq:
	l5 = m.G1
	if l5 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	mf = m.G1
	if mf == 1 {
		ad = f
		ae = v
		af = bi
		ag = bI
		ah = bh
		ai = bJ
		aj = bK
		ak = d
		al = bL
		am = 0
		goto a
	}
	de = gD
	goto a3
a4:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 20
	kz = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(bj)))
	kB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	aS = kA
	aH = kB
	gc = kD
	cW = kE
	bk = kC
	goto a5
f:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = dd
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = da
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = db
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 20
	gD = 0
	goto k
a6:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	bM = kL
	goto a7
a8:
	kN = m.G0
	gd = kN + -64
	m.G0 = gd
	ge = base.B2i32(uint32(aH-37) <= 4294967260)
	aI = gd
	goto a9
ba:
	if ge != 0 {
		gA = aS
		gB = cW
		gC = bk
		goto bm
	}
	ay = aS >> 1
	goto bb
bc:
	gf = kP
	goto bd
be:
	kQ = m.G1
	gg = 0
	if base.B2i32(kQ == gg)|base.B2i32(bM == gg) != 0 {
		goto bs
	}
	c1 = aS
bt:
	lm = m.G1
	if lm == 0 {
		c8 = c1
		gz = bk
		goto bk
	}
	gn = c1
	goto bf
bs:
	gh = 0
	kR = m.G1
	if kR == 2 {
		goto bu
	}
	bN = 16909827
	cY = 1
	gi = gh
bv:
	kZ = m.G1
	if kZ == 2 {
		goto bw
	}
	gj = gh
bx:
	k6 = m.G1
	if k6 == 0 {
		goto by
	}
	cZ = gi
bz:
	k8 = m.G1
	gk = 0
	if base.B2i32(k8 == gk)|base.B2i32(gj == gk) != 0 {
		goto bA
	}
	gl = bN
bB:
	lb = m.G1
	if lb == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ll = m.G1
	if ll == 1 {
		da = aS
		db = ay
		dc = bk
		dd = 0
		goto f
	}
	c1 = gm
	goto bt
bu:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 12
	kV = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(cX)))
	kX = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	bN = kW
	cY = kX
	gi = kY
	goto bv
bD:
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = 0
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 4
	lh = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bN
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = cZ
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 12
	gm = 0
	goto l
bw:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	gj = k5
	goto bx
by:
	k7 = *(*int32)(unsafe.Add(a, _consts[9]))
	cZ = k7
	goto bz
bA:
	m.StepsLeft = b - 1
	k9 = Fn5245(m, cZ, bN, cY, 2)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		goto bD
	}
	gl = k9
	goto bB
bC:
	gm = gl
	goto l
bg:
	gp = ay >> 31
	bO = ay ^ gp - gp
	c2 = aI + 48
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = base.I32_div_u_s(bO, aH)
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bO-gq*aH)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(lo)
	bP = c2 - 1
	if uint32(aH) <= uint32(bO) {
		bO = gq
		c2 = bP
		goto bE
	}
	if 0 <= ay {
		goto bF
	}
	lp = 45
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(lp)
	c3 = bP
bG:
	bQ = aI + 49 - c3
	bR = c3
	goto bh
bF:
	c3 = bP + 1
	goto bG
bi:
	c4 = 0
	lr = m.G1
	if lr == 2 {
		goto bH
	}
	bT = bR
	c5 = bQ
	gr = c4
	gs = c4
bI:
	lA = m.G1
	if lA == 2 {
		goto bJ
	}
	gt = c4
bK:
	lH = m.G1
	if lH == 0 {
		goto bL
	}
	c6 = gr
	c7 = gs
bM:
	lK = m.G1
	gu = 0
	if base.B2i32(lK == gu)|base.B2i32(gt == gu) != 0 {
		goto bN
	}
	gv = bT
bO:
	lN = m.G1
	if lN == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gx = 1
	lX = m.G1
	if lX == gx {
		da = bQ
		db = ay
		dc = bR
		dd = gx
		goto f
	}
	gy = gw
	goto bj
bH:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 16
	lv = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(bS)))
	lx = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = lw
	c5 = lx
	gr = lz
	gs = ly
	goto bI
bQ:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = c6
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 16
	gw = 0
	goto m
bJ:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	gt = lG
	goto bK
bL:
	lI = *(*int32)(unsafe.Add(a, _consts[8]))
	lJ = *(*int32)(unsafe.Add(a, _consts[9]))
	c6 = lJ
	c7 = lI
	goto bM
bN:
	m.StepsLeft = b - 1
	lL = Fn5236(m, c6, bT, c5, c7)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		goto bQ
	}
	gv = lL
	goto bO
bP:
	gw = gv
	goto m
bl:
	m.G0 = aI - -64
	gD = c8
	goto k
bn:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	l2 = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = l2
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2311(m, c9, 16873215, aI)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		da = c9
		db = gB
		dc = gC
		dd = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	gF = df & 16384
	if gF != 0 {
		goto bR
	}
	mi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	mj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	gG = mi
	dg = mj
bS:
	bV = base.B2i32(dg == 0)
	bW = gG
	bm = dg
	aT = df
	n = gF
	goto L
bR:
	gG = f + 8
	dg = int32(uint32(df)>>15) & 7
	goto bS
M:
	if bV != 0 {
		dm = bV
		dn = bW
		aA = bh
		do = bm
		w = aT
		goto i
	}
	dh = bW + bm<<2 - 4
	az = bm
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 1 {
		goto bU
	}
	di = az
bV:
	if n == 0 {
		goto bW
	}
	bn = int32(uint32(aT)>>15) & 7
bX:
	gI = base.B2i32(uint32(bn) <= uint32(az))
	if uint32(bn) <= uint32(az) {
		dm = gI
		dn = bn
		aA = az
		do = di
		w = aT
		goto i
	}
	dj = gI
	dk = bn
	bX = az
	dl = di
	goto N
bU:
	gH = az - 1
	ml = *(*int32)(unsafe.Add(a, uint32(dh)))
	if ml == 0 {
		dh = dh - 4
		az = gH
		goto bT
	}
	di = gH
	goto bV
bW:
	mm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bn = mm
	goto bX
O:
	m.StepsLeft = b - 1
	Fn1568(m, f, bX)
	a = m.M
	b = m.StepsLeft
	gJ = 1
	mo = m.G1
	if mo == gJ {
		ad = f
		ae = v
		af = dj
		ag = dk
		ah = bX
		ai = dl
		aj = aT
		ak = d
		al = n
		am = gJ
		goto a
	}
	goto P
Q:
	mq = *(*int32)(unsafe.Add(a, uint32(f)))
	gK = mq
	goto R
S:
	if w&16384 == 0 {
		goto bY
	}
	gL = f + 8
	dp = int32(uint32(w)>>15) & 7
bZ:
	dq = base.B2i32(dp == 0)
	dr = gL
	bY = dp
	goto T
bY:
	ms = *(*int32)(unsafe.Add(a, uint32(f+12)))
	mt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	gL = ms
	dp = mt
	goto bZ
U:
	bZ = dr + bY<<2 - 4
	ds = bY
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dt != 0 {
		b3 = dt
		ap = bZ
		aq = ds
		goto Y
	}
	gM = bZ - 4
	du = ds - 1
	if du != 0 {
		bZ = gM
		ds = du
		goto b0
	}
	b0 = dt
	b1 = gM
	dv = du
	goto V
W:
	gN = 0
	mw = m.G1
	if mw == 2 {
		goto b1
	}
	b2 = 16909827
	dx = 1
	gO = gN
b2:
	mE = m.G1
	if mE == 2 {
		goto b3
	}
	gP = gN
b4:
	mL = m.G1
	if mL == 0 {
		goto b5
	}
	dy = gO
b6:
	mN = m.G1
	gQ = 0
	if base.B2i32(mN == gQ)|base.B2i32(gP == gQ) != 0 {
		goto b7
	}
	gR = b2
b8:
	mQ = m.G1
	if mQ == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m0 = m.G1
	if m0 == 1 {
		ad = f
		ae = v
		af = b0
		ag = b1
		ah = aA
		ai = dv
		aj = w
		ak = d
		al = n
		am = 2
		goto a
	}
	dA = gS
	goto X
b1:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 12
	mA = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(dw)))
	mC = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	b2 = mB
	dx = mC
	gO = mD
	goto b2
ca:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = 0
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = b2
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dy
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 12
	gS = 0
	goto n
b3:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	gP = mK
	goto b4
b5:
	mM = *(*int32)(unsafe.Add(a, _consts[9]))
	dy = mM
	goto b6
b7:
	m.StepsLeft = b - 1
	mO = Fn5245(m, dy, b2, dx, 2)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto ca
	}
	gR = mO
	goto b8
b9:
	gS = gR
	goto n
Z:
	if uint32(v-37) <= 4294967260 {
		fA = f
		cS = v
		fB = b3
		fC = ap
		fD = aA
		fE = aq
		fF = e
		fG = w
		fH = d
		fI = n
		goto aG
	}
	if 67108863 <= uint32(aq) {
		jT = f
		fN = v
		fO = b3
		fP = ap
		fQ = aA
		fR = aq
		fS = e
		fT = w
		fU = d
		fV = n
		goto aK
	}
	bo = (v - 1) & v
	goto aa
ab:
	if bo != 0 {
		j = f
		k = v
		o = bo
		p = ap
		q = aA
		r = aq
		s = w
		t = n
		goto aC
	}
	ar = base.I32_ctz(v)
	goto ac
ad:
	m.StepsLeft = b - 1
	m5 = Fn1586(m, f, ar, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		ad = f
		ae = v
		af = bo
		ag = ap
		ah = ar
		ai = aq
		aj = w
		ak = d
		al = n
		am = 3
		goto a
	}
	g = m5
	goto ae
af:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bp = m8 & 32
	goto ag
ah:
	if bp != 0 {
		g0 = bp
		b9 = aq
		goto am
	}
	if 2147483647 <= uint32(g) {
		jU = f
		fW = g
		fX = bp
		fY = ap
		fZ = ar
		f0 = aq
		f1 = e
		f2 = w
		f3 = d
		f4 = n
		goto aQ
	}
	b4 = g + 1
	goto ai
aj:
	b5 = 0
	nb = m.G1
	if nb == 2 {
		goto cb
	}
	b7 = b5
	dB = b4
	gT = b5
	gU = b5
cc:
	nk = m.G1
	if nk == 2 {
		goto cd
	}
	gV = b5
ce:
	nr = m.G1
	if nr == 0 {
		goto cf
	}
	dC = gT
	dD = gU
cg:
	nu = m.G1
	gW = 0
	if base.B2i32(nu == gW)|base.B2i32(gV == gW) != 0 {
		goto ch
	}
	gX = b7
ci:
	nx = m.G1
	if nx == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	nH = m.G1
	if nH == 1 {
		ad = f
		ae = g
		af = b4
		ag = ap
		ah = ar
		ai = aq
		aj = w
		ak = d
		al = n
		am = 4
		goto a
	}
	bq = gY
	goto ak
cb:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 16
	nf = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(b6)))
	nh = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = ng
	dB = nh
	gT = nj
	gU = ni
	goto cc
ck:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = 0
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = dC
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 16
	gY = 0
	goto o
cd:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	gV = nq
	goto ce
cf:
	ns = *(*int32)(unsafe.Add(a, _consts[8]))
	nt = *(*int32)(unsafe.Add(a, _consts[9]))
	dC = nt
	dD = ns
	goto cg
ch:
	m.StepsLeft = b - 1
	nv = Fn5236(m, dC, b7, dB, dD)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		goto ck
	}
	gX = nv
	goto ci
cj:
	gY = gX
	goto o
al:
	gZ = bq + 12
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if nJ&32 != 0 {
		goto cl
	}
	dE = gZ
cm:
	nL = *(*int32)(unsafe.Add(a, uint32(f)))
	if nL&8192 != 0 {
		goto cn
	}
	dF = 45
co:
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(dF)
	ce = dF
	aB = bq
	au = dE + 1
	goto j
cl:
	nK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	dE = nK
	goto cm
cn:
	dF = 43
	goto co
an:
	g1 = base.B2i32(g < 0)
	if g < 0 {
		jV = f
		jW = g
		jX = g1
		jY = ap
		jZ = ar
		j0 = b9
		j1 = e
		j2 = w
		j3 = d
		j4 = n
		goto aW
	}
	dG = g1
	goto ao
ap:
	ca = 0
	nO = m.G1
	if nO == 2 {
		goto cp
	}
	cc = ca
	dH = g
	g2 = ca
	g3 = ca
cq:
	nX = m.G1
	if nX == 2 {
		goto cr
	}
	g4 = ca
cs:
	n4 = m.G1
	if n4 == 0 {
		goto ct
	}
	dI = g2
	dJ = g3
cu:
	n7 = m.G1
	g5 = 0
	if base.B2i32(n7 == g5)|base.B2i32(g4 == g5) != 0 {
		goto cv
	}
	g6 = cc
cw:
	oa = m.G1
	if oa == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ok = m.G1
	if ok == 1 {
		ad = f
		ae = g
		af = dG
		ag = ap
		ah = ar
		ai = b9
		aj = w
		ak = d
		al = n
		am = 5
		goto a
	}
	br = g7
	goto aq
cp:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 16
	nS = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(cb)))
	nU = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = nT
	dH = nU
	g2 = nW
	g3 = nV
	goto cq
cy:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = 0
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = dI
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 16
	g7 = 0
	goto p
cr:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	g4 = n3
	goto cs
ct:
	n5 = *(*int32)(unsafe.Add(a, _consts[8]))
	n6 = *(*int32)(unsafe.Add(a, _consts[9]))
	dI = n6
	dJ = n5
	goto cu
cv:
	m.StepsLeft = b - 1
	n8 = Fn5236(m, dI, cc, dH, dJ)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto cy
	}
	g6 = n8
	goto cw
cx:
	g7 = g6
	goto p
ar:
	hb = dG
	hc = ap
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto au
av:
	dK = 0
	op = m.G1
	if op == 2 {
		goto cz
	}
	as = f
	hd = dK
	he = dK
cA:
	ox = m.G1
	if ox == 2 {
		goto cB
	}
	dM = dK
cC:
	oE = m.G1
	if oE == 0 {
		goto cD
	}
	dN = hd
	dO = he
cE:
	oI = m.G1
	hg = 0
	if base.B2i32(oI == hg)|base.B2i32(dM == hg) != 0 {
		goto cF
	}
	aC = dN
cG:
	oL = m.G1
	if oL == 0 {
		goto cH
	}
cI:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(dM == 1) != 0 {
		goto cJ
	}
cK:
	oQ = m.G1
	if oQ == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o0 = m.G1
	if o0 == 1 {
		ad = f
		ae = g
		af = ce
		ag = au
		ah = ar
		ai = aB
		aj = w
		ak = d
		al = n
		am = 6
		goto a
	}
	dQ = cf
	goto aw
cz:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 12
	ot = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(ot)))
	ou = *(*int32)(unsafe.Add(a, uint32(dL)))
	ov = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	as = ou
	hd = ow
	he = ov
	goto cA
q:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = hj
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = as
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = dO
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 12
	cf = 0
	goto d
cB:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	dM = oD
	goto cC
cD:
	if as&1 != 0 {
		goto cM
	}
	if as == 0 {
		goto g
	}
	if as&2 != 0 {
		goto g
	}
	oF = *(*int32)(unsafe.Add(a, uint32(as)))
	if oF&31 != 10 {
		goto g
	}
	cf = as
	goto d
cM:
	cf = as
	goto d
g:
	oG = *(*int32)(unsafe.Add(a, _consts[4]))
	hf = oG + 8
	oH = *(*int32)(unsafe.Add(a, uint32(hf)))
	dN = hf
	dO = oH
	goto cE
cF:
	m.StepsLeft = b - 1
	oJ = Fn4069(m, as, 16815153, 3233, -1)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		hi = dN
		hj = 0
		goto q
	}
	aC = oJ
	goto cG
cH:
	if aC&1 == 0 {
		goto cN
	}
cO:
	oN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(oN+8))) = dO
	cf = aC
	goto d
h:
	goto cI
cN:
	if aC == 0 {
		goto h
	}
	if aC&2 != 0 {
		goto h
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if oM&31 != 10 {
		goto h
	}
	goto cO
cJ:
	m.StepsLeft = b - 1
	Fn4070(m, as, 16815153, 16786030, aC)
	a = m.M
	b = m.StepsLeft
	hh = 1
	oP = m.G1
	if oP == hh {
		hi = aC
		hj = hh
		goto q
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	hk = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(hk))) = dQ
	hl = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ&hl != 0 {
		goto cP
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dS&8192 != 0 {
		goto cQ
	}
	dT = -1
cR:
	if dS&16384 == 0 {
		goto cS
	}
	dU = int32(uint32(dS)>>15) & 7
	dV = dT
	dW = n
	dX = aJ + 8
r:
	cg = 8 - ar
	bs = dU
	bt = dX
	aK = dV
	aU = dW
	goto ay
cP:
	hm = 1
	hn = aJ >> (uint(hm) % 32)
	dR = aJ >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hn ^ dR - dR
	dU = hl
	dV = dR | hm
	dW = hn
	dX = d + 8
	goto r
cQ:
	dT = 1
	goto cR
cS:
	o2 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	o3 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	dU = o2
	dV = dT
	dW = n
	dX = o3
	goto r
az:
	ho = 1
	m.StepsLeft = b - 1
	o5 = Fn1580(m, aK, bt, bs, au, g, ho, cg, 17)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == ho {
		ad = cg
		ae = g
		af = bs
		ag = au
		ah = bt
		ai = aB
		aj = aK
		ak = d
		al = aU
		am = 7
		goto a
	}
	hp = o5
	goto aA
aB:
	o8 = base.B2i32(g == 0)
	if g == 0 {
		a9 = o8
		ba = g
		bb = bs
		bc = au
		bd = bt
		aQ = aB
		be = e
		bf = aK
		aR = d
		bg = aU
		goto c
	}
	dY = g & 3
	if dY == 0 {
		goto cT
	}
	ch = au
	hq = dY
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(o9)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(pa)
	hr = 1
	hs = ch + hr
	dZ = hq - hr
	if dZ != 0 {
		ch = hs
		hq = dZ
		goto cU
	}
	d0 = g & -4
	d1 = hs
	ht = dZ
cV:
	pb = base.B2i32(uint32(g) < 4)
	if uint32(g) < 4 {
		a9 = pb
		ba = g
		bb = d0
		bc = d1
		bd = ht
		aQ = aB
		be = e
		bf = aK
		aR = d
		bg = aU
		goto c
	}
	hu = d0
	aL = d1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(pd)
	hv = aL + 1
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(pf)
	hw = aL + 2
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(ph)
	d2 = aL + 3
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(hx)
	hy = 4
	hz = aL + hy
	d3 = hu - hy
	if d3 != 0 {
		hu = d3
		aL = hz
		goto cW
	}
	a9 = hx
	ba = g
	bb = d3
	bc = hz
	bd = d2
	aQ = aB
	be = e
	bf = aK
	aR = d
	bg = aU
	goto c
cT:
	d0 = g
	d1 = au
	ht = dY
	goto cV
aD:
	aV = 0
	pk = m.G1
	if pk == 2 {
		goto cX
	}
	aW = aV
	hA = aV
	x = j
	hB = aV
	hC = aV
	hD = h
	hE = aV
	l = k
	bu = aV
	hF = h
	ci = h
	av = h
	aM = h
cY:
	pC = m.G1
	if pC == 2 {
		goto cZ
	}
	A = h
c0:
	pJ = m.G1
	if pJ == 0 {
		goto c1
	}
	d7 = hA
	hH = hB
	cj = hC
	c = hD
	i = hE
c2:
	pN = m.G1
	if pN|d7 == 0 {
		goto c3
	}
	cm = d7
	eb = hH
	cn = cj
	co = hF
c4:
	pP = m.G1
	hK = 0
	if base.B2i32(pP == hK)|base.B2i32(A == hK) != 0 {
		goto c5
	}
	eg = eb
c6:
	ql = m.G1
	if ql == 0 {
		iQ = aW
		iR = cm
		iS = x
		eP = eg
		iT = cn
		iU = l
		iV = bu
		iW = co
		iX = ci
		iY = av
		iZ = aM
		goto c7
	}
	cq = cm
	an = eg
	C = cn
	bv = co
c8:
	qm = m.G1
	if qm == 0 {
		goto c9
	}
	bx = aW
	aX = cq
	y = bu
	u = ci
da:
	qo = m.G1
	if qo == 0 {
		goto db
	}
	by = bv
	aY = aM
dc:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(A == 1) != 0 {
		goto dd
	}
	z = bx
de:
	qZ = m.G1
	if qZ == 0 {
		goto df
	}
dg:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(A == 2) != 0 {
		goto dh
	}
di:
	q3 = m.G1
	if q3 == 0 {
		goto dj
	}
	eq = by
	er = av
dk:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(A == 3) != 0 {
		goto dl
	}
dm:
	h4 = z
	es = eq
	h5 = er
	h6 = aY
dn:
	q8 = m.G1
	if q8 == 0 {
		goto do
	}
	h7 = aX
	cs = h6
dp:
	aZ = h4
	ct = h7
	h8 = h5
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q9 = m.G1
	if q9 == 0 {
		goto dr
	}
	a0 = ct
	cv = h8
ds:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(A == 4) != 0 {
		goto dt
	}
	cw = aZ
du:
	re = m.G1
	if base.B2i32(re == 0)&base.B2i32(a0 != 33) != 0 {
		aZ = cw
		ct = a0
		h8 = cv
		goto dq
	}
	rf = m.G1
	if rf == 0 {
		goto dv
	}
	ia = a0
	ib = cv
dw:
	a1 = cw
	et = ia
	ao = ib
dx:
	rh = m.G1
	if rh == 0 {
		goto dy
	}
	a2 = et
	aN = x
	aD = es
	aw = cs
dz:
	rl = m.G1
	if rl == 0 {
		goto dA
	}
	a3 = a1
	ey = a2
	aO = an
	ez = C
	cx = l
dB:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(A == 5) != 0 {
		goto dC
	}
	bC = ey
dD:
	rV = m.G1
	if rV == 0 {
		goto dE
	}
	eD = a3
	aE = bC
	aF = aO
	eE = ez
	cD = cx
dF:
	r0 = m.G1
	if r0 == 0 {
		goto dG
	}
	aP = eD
	cE = aN
	aG = eE
dH:
	r2 = m.G1
	if r2 == 0 {
		goto dI
	}
	cF = cE
	cG = cD
dJ:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(A == 6) != 0 {
		goto dK
	}
	iF = aG
dL:
	iG = cF
	a5 = iF
	cK = cG
dM:
	sC = m.G1
	if sC == 0 {
		goto dN
	}
	cL = iG
dO:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(A == 7) != 0 {
		goto dP
	}
dQ:
	sF = m.G1
	if sF == 0 {
		goto dR
	}
	iK = cL
dS:
	a6 = aP
	a7 = aE
	bE = iK
	bF = aF
	bG = a5
	a8 = cK
e:
	sI = m.G1
	if sI == 0 {
		goto dT
	}
	cM = bE
	eO = bF
	cN = bG
dU:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(A == 8) != 0 {
		goto dV
	}
	iM = cM
dW:
	sR = m.G1
	if sR == 0 {
		goto dX
	}
	iO = iM
	iP = eO
dY:
	iQ = a6
	iR = a7
	iS = iO
	eP = iP
	iT = cN
	iU = a8
	iV = y
	iW = aD
	iX = u
	iY = ao
	iZ = aw
c7:
	sU = m.G1
	if sU == 0 {
		goto dZ
	}
	eQ = iQ
	eR = iR
	eS = iS
	eT = eP
	eU = iT
	cO = iU
	eV = iV
	eW = iW
	eX = iX
	eY = iY
	eZ = iZ
d0:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(A == 9) != 0 {
		goto d1
	}
d2:
	tq = m.G1
	if tq == 0 {
		goto d3
	}
	e4 = eQ
	e5 = eR
	i6 = eS
	e6 = eT
	e7 = eU
	e8 = cO
	e9 = eV
	fa = eW
	fb = eX
	fc = eY
	fd = eZ
d4:
	tr = m.G1
	if tr == 0 {
		goto d5
	}
	cP = i6
d6:
	tt = m.G1
	if base.B2i32(tt == 0)|base.B2i32(A == 10) != 0 {
		goto d7
	}
d8:
	tv = m.G1
	if tv == 0 {
		goto d9
	}
	fe = e4
	ff = e5
	i7 = cP
	fg = e6
	fh = e7
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fc
	fn = fd
ea:
	tw = m.G1
	if tw == 0 {
		goto eb
	}
	cQ = i7
ec:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(A == 11) != 0 {
		goto ed
	}
ee:
	tA = m.G1
	if tA == 0 {
		goto ef
	}
	i8 = j
	i9 = k
	ja = fe
	jb = ff
	jc = o
	jd = cQ
	je = p
	jf = fg
	fo = fh
	jg = c
	jh = q
	ji = r
	jj = i
	jk = fi
	jl = fj
	jm = e
	jn = s
	jo = d
	jp = fk
	jq = fl
	jr = fm
	js = fn
	jt = t
eg:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(A == 12) != 0 {
		goto eh
	}
ei:
	t6 = m.G1
	if t6 == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ug = m.G1
	if ug == 1 {
		ad = fs
		ae = ft
		af = fu
		ag = fv
		ah = fw
		ai = jA
		aj = fx
		ak = fy
		al = fz
		am = 8
		goto a
	}
	jD = fs
	jE = ft
	jF = fu
	jG = fv
	jH = fw
	jI = jC
	jJ = jB
	jK = fx
	jL = fy
	jM = fz
	goto aE
cX:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 52
	po = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(B)))
	pq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(B)+16))
	pt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	pu = *(*int32)(unsafe.Add(a, uint32(B)+28))
	pv = *(*int32)(unsafe.Add(a, uint32(B)+32))
	pw = *(*int32)(unsafe.Add(a, uint32(B)+36))
	px = *(*int32)(unsafe.Add(a, uint32(B)+40))
	py = *(*int32)(unsafe.Add(a, uint32(B)+44))
	pz = *(*int32)(unsafe.Add(a, uint32(B)+48))
	pA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(B)+24))
	aW = pB
	hA = ps
	x = pp
	hB = pt
	hC = pr
	hD = pq
	hE = px
	l = pA
	bu = pz
	hF = pu
	ci = pv
	av = pw
	aM = py
	goto cY
b:
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ab
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 4
	uc = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = I
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = S
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 52
	fs = D
	ft = E
	fu = H
	fv = J
	fw = O
	jA = P
	jB = T
	fx = U
	fy = V
	fz = aa
	jC = 0
	goto s
cZ:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	A = pI
	goto c0
c1:
	pK = m.G0
	d4 = pK - 112
	m.G0 = d4
	*(*int32)(unsafe.Add(a, uint32(d4)+44)) = x
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d5&16384 == 0 {
		goto ek
	}
	hG = x + 8
	d6 = int32(uint32(d5)>>15) & 7
el:
	d7 = base.B2i32(d6 == 0)
	hH = d5
	cj = d6
	c = d4
	i = hG
	goto c2
ek:
	pL = *(*int32)(unsafe.Add(a, uint32(x+12)))
	pM = *(*int32)(unsafe.Add(a, uint32(x+8)))
	hG = pL
	d6 = pM
	goto el
c3:
	d8 = i - 4
	ck = cj << 2
	d9 = cj + 1
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(d8+ck)))
	if hI != 0 {
		cq = d8
		an = ck
		C = d9
		bv = hI
		goto c8
	}
	hJ = ck - 4
	ea = 1
	cl = d9 - ea
	pO = base.B2i32(cl != ea)
	if cl != ea {
		ck = hJ
		d9 = cl
		goto em
	}
	cm = d8
	eb = hJ
	cn = cl
	co = pO
	goto c4
c5:
	hL = 0
	pQ = m.G1
	if pQ == 2 {
		goto en
	}
	cp = 16909827
	ed = 1
	hM = hL
eo:
	pY = m.G1
	if pY == 2 {
		goto ep
	}
	hN = hL
eq:
	p5 = m.G1
	if p5 == 0 {
		goto er
	}
	ee = hM
es:
	p7 = m.G1
	hO = 0
	if base.B2i32(p7 == hO)|base.B2i32(hN == hO) != 0 {
		goto et
	}
	hP = cp
eu:
	qa = m.G1
	if qa == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	qk = m.G1
	if qk == 1 {
		D = j
		E = k
		F = aW
		G = cm
		H = o
		I = x
		J = p
		K = eb
		L = cn
		N = c
		O = q
		P = r
		Q = i
		R = l
		S = bu
		T = e
		U = s
		V = d
		W = co
		X = ci
		Y = av
		Z = aM
		aa = t
		ab = 0
		goto b
	}
	eg = hQ
	goto c6
en:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 12
	pU = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(ec)))
	pW = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	cp = pV
	ed = pW
	hM = pX
	goto eo
ew:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = 0
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cp
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = ee
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 12
	hQ = 0
	goto t
ep:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	hN = p4
	goto eq
er:
	p6 = *(*int32)(unsafe.Add(a, _consts[9]))
	ee = p6
	goto es
et:
	m.StepsLeft = b - 1
	p8 = Fn5245(m, ee, cp, ed, 2)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		goto ew
	}
	hP = p8
	goto eu
ev:
	hQ = hP
	goto t
c9:
	bw = l - 2
	if 35 <= uint32(bw) {
		eQ = aW
		eR = cq
		eS = x
		eT = an
		eU = C
		cO = l
		eV = bu
		eW = bv
		eX = bw
		eY = av
		eZ = aM
		goto d0
	}
	eh = C - 1
	if 67108863 <= uint32(eh) {
		e4 = aW
		e5 = cq
		i6 = x
		e6 = an
		e7 = C
		e8 = l
		e9 = eh
		fa = bv
		fb = bw
		fc = av
		fd = aM
		goto d4
	}
	hR = bw * 132
	qn = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[10])))
	bx = qn
	aX = hR + 18579296
	y = eh
	u = bw
	goto da
db:
	if bx != 0 {
		h4 = bx
		es = bv
		h5 = av
		h6 = aM
		goto dn
	}
	qp = *(*int32)(unsafe.Add(a, _consts[6]))
	qq = *(*int32)(unsafe.Add(a, _consts[4]))
	by = qp
	aY = qq
	goto dc
dd:
	hS = 0
	qs = m.G1
	if qs == 2 {
		goto ex
	}
	ei = aY
	ej = by
	ek = 10
	el = 20
	hT = hS
ey:
	qC = m.G1
	if qC == 2 {
		goto ez
	}
	hU = hS
eA:
	qJ = m.G1
	if qJ == 0 {
		goto eB
	}
	en = ei
	eo = hT
eC:
	qL = m.G1
	hY = 0
	if base.B2i32(qL == hY)|base.B2i32(hU == hY) != 0 {
		goto eD
	}
	h0 = en
eE:
	qO = m.G1
	if qO == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h2 = 1
	qY = m.G1
	if qY == h2 {
		D = j
		E = k
		F = bx
		G = aX
		H = o
		I = x
		J = p
		K = an
		L = C
		N = c
		O = q
		P = r
		Q = i
		R = l
		S = y
		T = e
		U = s
		V = d
		W = by
		X = u
		Y = av
		Z = aY
		aa = t
		ab = h2
		goto b
	}
	z = h1
	goto de
ex:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 20
	qw = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = *(*int32)(unsafe.Add(a, uint32(bz)))
	qy = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	ei = qx
	ej = qy
	ek = qz
	el = qA
	hT = qB
	goto ey
eG:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = cr
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = en
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = eo
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 20
	h1 = 0
	goto u
ez:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 4
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	hU = qI
	goto eA
eB:
	em = *(*int32)(unsafe.Add(a, uint32(ei+28)))
	if em != 0 {
		goto eH
	}
	hW = em
	hX = 0
eI:
	en = hW
	eo = hX
	goto eC
eH:
	hV = em + 12
	qK = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = hV
	hX = qK
	goto eI
eD:
	cr = 0
	hZ = 1
	m.StepsLeft = b - 1
	qM = Fn2660(m, eo, ej, ek, cr, cr, cr, hZ, el)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == hZ {
		goto eG
	}
	h0 = qM
	goto eE
eF:
	h1 = h0
	goto u
df:
	q0 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = q0&-253953 | 90112
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn6011(m, z)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		D = j
		E = k
		F = z
		G = aX
		H = o
		I = x
		J = p
		K = an
		L = C
		N = c
		O = q
		P = r
		Q = i
		R = l
		S = y
		T = e
		U = s
		V = d
		W = by
		X = u
		Y = av
		Z = aY
		aa = t
		ab = 2
		goto b
	}
	goto di
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[11])))
	vc = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[12])))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if q4&64 != 0 {
		goto eJ
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ep = q5
eK:
	*(*int64)(unsafe.Add(a, uint32(ep))) = vc
	if z == 0 {
		goto v
	}
	if z&3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(u*132)+uint32(_consts[13]))) = h3
	*(*int32)(unsafe.Add(a, uint32(aX))) = z
	eq = h3
	er = ep
	goto dk
eJ:
	ep = z + 8
	goto eK
dl:
	m.StepsLeft = b - 1
	Fn6386(m, z)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		D = j
		E = k
		F = z
		G = aX
		H = o
		I = x
		J = p
		K = an
		L = C
		N = c
		O = q
		P = r
		Q = i
		R = l
		S = y
		T = e
		U = s
		V = d
		W = eq
		X = u
		Y = er
		Z = aY
		aa = t
		ab = 3
		goto b
	}
	goto dm
do:
	h7 = 0
	cs = int32(uint32(C) >> 1)
	goto dp
dr:
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cu&16384 == 0 {
		goto eL
	}
	h9 = int32(uint32(cu)>>15) & 7
eM:
	if uint32(cs) < uint32(h9) {
		a1 = aZ
		et = ct
		ao = cu
		goto dx
	}
	a0 = ct + 1
	cv = cu
	goto ds
eL:
	ra = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	h9 = ra
	goto eM
dt:
	m.StepsLeft = b - 1
	rc = Fn1592(m, l, a0, 0)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		D = j
		E = k
		F = aZ
		G = a0
		H = o
		I = x
		J = p
		K = an
		L = C
		N = c
		O = q
		P = r
		Q = i
		R = l
		S = y
		T = e
		U = s
		V = d
		W = es
		X = u
		Y = cv
		Z = cs
		aa = t
		ab = 4
		goto b
	}
	cw = rc
	goto du
dv:
	rg = *(*int32)(unsafe.Add(a, uint32(cw)))
	ia = 33
	ib = rg
	goto dw
dy:
	ic = ao & 16384
	if ic == 0 {
		goto eN
	}
	eu = int32(uint32(ao)>>15) & 7
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 2
	rj = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = rj
	vd = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = vd
	rk = *(*int32)(unsafe.Add(a, uint32(x)))
	id = int32(uint32(rk)>>13) & 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(id == 0)
	a2 = et + base.B2i32(uint32(eu) <= uint32(y))
	aN = id
	aD = eu
	aw = ic
	goto dz
eN:
	ri = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	eu = ri
	goto eO
dA:
	if a2 != 0 {
		eD = a1
		aE = a2
		aF = an
		eE = C
		cD = l
		goto dF
	}
	switch y - 1 {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
		a6 = a1
		a7 = a2
		bE = aN
		bF = an
		bG = C
		a8 = l
		goto e
	}
w:
	if f6 == 0 {
		a6 = a1
		a7 = a2
		bE = aN
		bF = an
		bG = C
		a8 = l
		goto e
	}
	cV = base.I64_extend_i32_u(l)
	ev = 0
	bH = f6
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = ev + c + 111
	j5 = base.I64_div_u_s(bH, cV)
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bH-cV*j5))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(rm)
	bB = ev - 1
	ie = base.B2i32(uint64(cV) <= uint64(bH))
	if uint64(cV) <= uint64(bH) {
		ev = bB
		bH = j5
		goto eR
	}
	ex = 0 - bB
	if 2147483647 <= uint32(ex) {
		fe = ex
		ff = ew
		i7 = aN
		fg = bB
		fh = ie
		fi = l
		fj = y
		fk = aD
		fl = u
		fm = ao
		fn = aw
		goto ea
	}
	a3 = ex
	ey = ew
	aO = bB
	ez = ie
	cx = 1 - bB
	goto dB
eP:
	vf = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	f6 = vf
	goto w
eQ:
	ve = *(*int64)(unsafe.Add(a, uint32(i)))
	f6 = ve
	goto w
dC:
	cy = 0
	ro = m.G1
	if ro == 2 {
		goto eS
	}
	cA = cy
	eA = cx
	ig = cy
	ih = cy
eT:
	rx = m.G1
	if rx == 2 {
		goto eU
	}
	ii = cy
eV:
	rE = m.G1
	if rE == 0 {
		goto eW
	}
	eB = ig
	eC = ih
eX:
	rH = m.G1
	ij = 0
	if base.B2i32(rH == ij)|base.B2i32(ii == ij) != 0 {
		goto eY
	}
	ik = cA
eZ:
	rK = m.G1
	if rK == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	rU = m.G1
	if rU == 1 {
		D = j
		E = k
		F = a3
		G = ey
		H = o
		I = aN
		J = p
		K = aO
		L = ez
		N = c
		O = q
		P = r
		Q = i
		R = cx
		S = y
		T = e
		U = s
		V = d
		W = aD
		X = u
		Y = ao
		Z = aw
		aa = t
		ab = 5
		goto b
	}
	bC = il
	goto dD
eS:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 16
	rs = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(rs)))
	rt = *(*int32)(unsafe.Add(a, uint32(cz)))
	ru = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	rw = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = rt
	eA = ru
	ig = rw
	ih = rv
	goto eT
e1:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = 0
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = eB
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 16
	il = 0
	goto x
eU:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	ii = rD
	goto eV
eW:
	rF = *(*int32)(unsafe.Add(a, _consts[8]))
	rG = *(*int32)(unsafe.Add(a, _consts[9]))
	eB = rG
	eC = rF
	goto eX
eY:
	m.StepsLeft = b - 1
	rI = Fn5236(m, eB, cA, eA, eC)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		goto e1
	}
	ik = rI
	goto eZ
e0:
	il = ik
	goto x
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bC
	im = bC + 12
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	in = 0
	io = base.B2i32(rW&32 == in)
	if io == in {
		goto e2
	}
	a4 = im
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a4
	if aN != 0 {
		goto e4
	}
	ip = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ip
	rY = 45
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(rY)
	cC = ip
e5:
	if aO != 0 {
		goto e6
	}
	iq = cC
e7:
	ir = iq - aO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ir
	a6 = a3
	a7 = cC
	bE = ir
	bF = aO
	bG = a4
	a8 = io
	goto e
e2:
	rX = *(*int32)(unsafe.Add(a, uint32(im)))
	a4 = rX
	goto e3
e4:
	cC = a4
	goto e5
e6:
	if a3 != 0 {
		goto e8
	}
e9:
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iq = rZ
	goto e7
e8:
	base.MemoryCopy(m, cC, aO+c+112, a3)
	goto e9
dG:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = is
	if aw == is {
		goto fa
	}
	it = int32(uint32(ao)>>15) & 7
fb:
	iu = it + aE
	iv = iu + eE - 1
	aP = iu
	cE = base.B2i32(255 < uint32(iv))
	aG = iv
	goto dH
fa:
	r1 = *(*int32)(unsafe.Add(a, uint32(eD+8)))
	it = r1
	goto fb
dI:
	if cE == 0 {
		goto fc
	}
	if 1073741824 <= uint32(aG) {
		i8 = j
		i9 = k
		ja = aP
		jb = aE
		jc = o
		jd = cE
		je = p
		jf = aF
		fo = aG
		jg = c
		jh = q
		ji = r
		jj = i
		jk = cD
		jl = y
		jm = e
		jn = s
		jo = d
		jp = aD
		jq = u
		jr = ao
		js = aw
		jt = t
		goto eg
	}
	cF = aG << 2
	cG = c + 48
	goto dJ
fc:
	iw = (aG<<2 + 15) & -16
	ix = c - iw
	m.G0 = ix
	iG = iw
	a5 = ix
	cK = cD
	goto dM
dK:
	iy = 0
	r4 = m.G1
	if r4 == 2 {
		goto fd
	}
	cI = cG
	eF = cF
	eG = aG
	eH = iy
fe:
	sd = m.G1
	if sd == 2 {
		goto ff
	}
	eI = iy
fg:
	sk = m.G1
	iz = 0
	if base.B2i32(sk == iz)|base.B2i32(eI == iz) != 0 {
		goto fh
	}
	bD = eH
fi:
	sn = m.G1
	if sn == 0 {
		goto fj
	}
fk:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(eI == 1) != 0 {
		goto fl
	}
	eJ = cI
fm:
	sr = m.G1
	if sr == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sB = m.G1
	if sB == 1 {
		D = j
		E = k
		F = aP
		G = aE
		H = o
		I = cF
		J = p
		K = aF
		L = aG
		N = c
		O = q
		P = r
		Q = i
		R = cG
		S = y
		T = e
		U = s
		V = d
		W = aD
		X = u
		Y = ao
		Z = aw
		aa = t
		ab = 6
		goto b
	}
	iF = iE
	goto dL
fd:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 16
	r8 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(r8)))
	r9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	sa = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	sc = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = r9
	eF = sc
	eG = sa
	eH = sb
	goto fe
z:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = iD
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 4
	sx = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = iC
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 16
	iE = 0
	goto y
ff:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	eI = sj
	goto fg
fh:
	iA = 0
	m.StepsLeft = b - 1
	sl = Fn2659(m, iA, 32794, 20)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		iC = eH
		iD = iA
		goto z
	}
	bD = sl
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(cI))) = bD
	goto fk
fl:
	m.StepsLeft = b - 1
	sp = Fn2731(m, eF)
	a = m.M
	b = m.StepsLeft
	iB = 1
	sq = m.G1
	if sq == iB {
		iC = bD
		iD = iB
		goto z
	}
	eJ = sp
	goto fm
fn:
	*(*int32)(unsafe.Add(a, uint32(bD+16))) = eG
	*(*int32)(unsafe.Add(a, uint32(bD+8))) = eJ
	iE = eJ
	goto y
dN:
	if aF != 0 {
		goto fo
	}
fp:
	cL = c + 8
	goto dO
fo:
	base.MemoryCopy(m, a5, i, aF)
	goto fp
dP:
	m.StepsLeft = b - 1
	Fn1599(m, cL, a5, y, aP, aE, 0)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		D = j
		E = k
		F = aP
		G = aE
		H = o
		I = cL
		J = p
		K = aF
		L = a5
		N = c
		O = q
		P = r
		Q = i
		R = cK
		S = y
		T = e
		U = s
		V = d
		W = aD
		X = u
		Y = ao
		Z = aw
		aa = t
		ab = 7
		goto b
	}
	goto dQ
dR:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	sG = base.B2i32(iH == 0)
	if iH == 0 {
		a6 = aP
		a7 = aE
		bE = sG
		bF = aF
		bG = a5
		a8 = cK
		goto e
	}
	eK = c + 48
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	if eL != 0 {
		goto fq
	}
fr:
	iK = eK
	goto dS
fq:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(eL+16))) = iI
	iJ = eL + 8
	sH = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iI
	m.StepsLeft = b - 1
	Fn2673(m, sH)
	a = m.M
	b = m.StepsLeft
	goto fr
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sK = 0
	*(*uint8)(unsafe.Add(a, uint32(sJ))) = uint8(sK)
	eM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iL = eM + 12
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+1)))
	if sL&32 != 0 {
		goto fs
	}
	eN = iL
ft:
	sN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cM = sN - eN
	eO = eN
	cN = eM
	goto dU
fs:
	sM = *(*int32)(unsafe.Add(a, uint32(iL)))
	eN = sM
	goto ft
dV:
	m.StepsLeft = b - 1
	sP = Fn5218(m, cN, cM)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		D = j
		E = k
		F = a6
		G = a7
		H = o
		I = cM
		J = p
		K = eO
		L = cN
		N = c
		O = q
		P = r
		Q = i
		R = a8
		S = y
		T = e
		U = s
		V = d
		W = aD
		X = u
		Y = ao
		Z = aw
		aa = t
		ab = 8
		goto b
	}
	iM = sP
	goto dW
dX:
	iN = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iN
	sS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sT = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = sT
	iP = sS
	goto dY
dZ:
	m.G0 = c + 112
	fs = j
	ft = k
	fu = o
	fv = p
	fw = q
	jA = r
	jB = e
	fx = s
	fy = d
	fz = t
	jC = eP
	goto s
d1:
	i0 = 0
	sW = m.G1
	if sW == 2 {
		goto fu
	}
	e0 = cO
	i2 = i0
fv:
	s3 = m.G1
	if s3 == 2 {
		goto fw
	}
	i3 = i0
fx:
	ta = m.G1
	if ta == 0 {
		goto fy
	}
	e2 = e0
	e3 = i2
fz:
	td = m.G1
	i4 = 0
	if base.B2i32(td == i4)|base.B2i32(i3 == i4) != 0 {
		goto fA
	}
fB:
	tf = m.G1
	if tf == 0 {
		goto fC
	}
fD:
	tp = m.G1
	if tp == 1 {
		D = j
		E = k
		F = eQ
		G = eR
		H = o
		I = eS
		J = p
		K = eT
		L = eU
		N = c
		O = q
		P = r
		Q = i
		R = cO
		S = eV
		T = e
		U = s
		V = d
		W = eW
		X = eX
		Y = eY
		Z = eZ
		aa = t
		ab = 9
		goto b
	}
	goto d2
fu:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 8
	s0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = *(*int32)(unsafe.Add(a, uint32(i1)))
	s2 = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	e0 = s1
	i2 = s2
	goto fv
fE:
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = 0
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 4
	tl = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = e2
	*(*int32)(unsafe.Add(a, uint32(i5)+4)) = e3
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 8
	goto fD
fw:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	i3 = s9
	goto fx
fy:
	tb = m.G0
	e1 = tb - 16
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0
	tc = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = tc
	e3 = e1
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn2311(m, e2, 16873215, e3)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		goto fE
	}
	goto fB
fC:
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	ts = *(*int32)(unsafe.Add(a, _consts[14]))
	cP = ts
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn2311(m, cP, 16929243, 0)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		D = j
		E = k
		F = e4
		G = e5
		H = o
		I = cP
		J = p
		K = e6
		L = e7
		N = c
		O = q
		P = r
		Q = i
		R = e8
		S = e9
		T = e
		U = s
		V = d
		W = fa
		X = fb
		Y = fc
		Z = fd
		aa = t
		ab = 10
		goto b
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	tx = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = tx
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn2311(m, cQ, 16815894, 0)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		D = j
		E = k
		F = fe
		G = ff
		H = o
		I = cQ
		J = p
		K = fg
		L = fh
		N = c
		O = q
		P = r
		Q = i
		R = fi
		S = fj
		T = e
		U = s
		V = d
		W = fk
		X = fl
		Y = fm
		Z = fn
		aa = t
		ab = 11
		goto b
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	ju = 0
	tC = m.G1
	if tC == 2 {
		goto fF
	}
	fp = fo
	jw = ju
fG:
	tJ = m.G1
	if tJ == 2 {
		goto fH
	}
	jx = ju
fI:
	tQ = m.G1
	if tQ == 0 {
		goto fJ
	}
	fq = fp
	fr = jw
fK:
	tT = m.G1
	jy = 0
	if base.B2i32(tT == jy)|base.B2i32(jx == jy) != 0 {
		goto fL
	}
fM:
	tV = m.G1
	if tV == 0 {
		goto fN
	}
fO:
	t5 = m.G1
	if t5 == 1 {
		D = i8
		E = i9
		F = ja
		G = jb
		H = jc
		I = jd
		J = je
		K = jf
		L = fo
		N = jg
		O = jh
		P = ji
		Q = jj
		R = jk
		S = jl
		T = jm
		U = jn
		V = jo
		W = jp
		X = jq
		Y = jr
		Z = js
		aa = jt
		ab = 12
		goto b
	}
	goto ei
fF:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 8
	tG = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(tG)))
	tH = *(*int32)(unsafe.Add(a, uint32(jv)))
	tI = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	fp = tH
	jw = tI
	goto fG
fP:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = 0
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = fq
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = fr
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 8
	goto fO
fH:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	jx = tP
	goto fI
fJ:
	tR = m.G0
	cR = tR - 16
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR))) = fp
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = 4
	tS = *(*int32)(unsafe.Add(a, _consts[0]))
	fq = tS
	fr = cR
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn2311(m, fq, 16916280, fr)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		goto fP
	}
	goto fM
fN:
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = aR + 16
	m.StepsLeft = b
	return aQ
aH:
	jN = 0
	uj = m.G1
	if uj == 2 {
		goto fQ
	}
	fJ = cS
	jP = jN
fR:
	uq = m.G1
	if uq == 2 {
		goto fS
	}
	jQ = jN
fT:
	ux = m.G1
	if ux == 0 {
		goto fU
	}
	fL = fJ
	fM = jP
fV:
	uA = m.G1
	jR = 0
	if base.B2i32(uA == jR)|base.B2i32(jQ == jR) != 0 {
		goto fW
	}
fX:
	uC = m.G1
	if uC == 0 {
		goto fY
	}
fZ:
	uM = m.G1
	if uM == 1 {
		ad = fA
		ae = cS
		af = fB
		ag = fC
		ah = fD
		ai = fE
		aj = fG
		ak = fH
		al = fI
		am = 9
		goto a
	}
	goto aI
fQ:
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um - 8
	un = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(un)))
	uo = *(*int32)(unsafe.Add(a, uint32(jO)))
	up = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	fJ = uo
	jP = up
	goto fR
f0:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = 0
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = fL
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = fM
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 8
	goto fZ
fS:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	jQ = uw
	goto fT
fU:
	uy = m.G0
	fK = uy - 16
	m.G0 = fK
	*(*int32)(unsafe.Add(a, uint32(fK))) = fJ
	uz = *(*int32)(unsafe.Add(a, _consts[0]))
	fL = uz
	fM = fK
	goto fV
fW:
	m.StepsLeft = b - 1
	Fn2311(m, fL, 16873215, fM)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		goto f0
	}
	goto fX
fY:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	uP = *(*int32)(unsafe.Add(a, _consts[14]))
	cT = uP
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2311(m, cT, 16929243, 0)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		ad = cT
		ae = fN
		af = fO
		ag = fP
		ah = fQ
		ai = fR
		aj = fT
		ak = fU
		al = fV
		am = 10
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	uU = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = uU
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2311(m, cU, 16815894, 0)
	a = m.M
	b = m.StepsLeft
	uW = m.G1
	if uW == 1 {
		ad = cU
		ae = fW
		af = fX
		ag = fY
		ah = fZ
		ai = f0
		aj = f2
		ak = f3
		al = f4
		am = 11
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	uZ = *(*int32)(unsafe.Add(a, _consts[0]))
	f5 = uZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2311(m, f5, 16815894, 0)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		ad = f5
		ae = jW
		af = jX
		ag = jY
		ah = jZ
		ai = j0
		aj = j2
		ak = j3
		al = j4
		am = 12
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ec, ed, ee, ef, eg, g, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, d, an, c, O, ax, ao, ae int32
	var cg, ch, ci, cj, ck, cl, V, P, cm, I, J, ez, eA, eB, eC, eD int32
	var eE, eF, j, eG, eH, cn, eI, eJ, eK, bc, bd, co, cp, be, af, ag int32
	var ay, f, az, aA, eL, bf, cq, bg, aB, aC, eM, cr, cs, eN, eO, W int32
	var eP, ct, cu, bh, cv, cw, cx, aD, cy, cz, aE, eQ, X, cA, cB, bi int32
	var cC, eR, cD, bj, bk, eS, eT, cE, cF, aF, bl, bm, bn, cG, eU, eV int32
	var aG, h, eW, cH, eX, eY, eZ, e0, e1, bo, bp, cI, cJ, cK, aH, ap int32
	var bq, ah, aI, aJ, e2, aK, cL, cM, br, aL, bs, aM, e3, cN, e4, e5 int32
	var Y, e6, cO, bt, cP, cQ, cR, aN, cS, aO, e7, cT, bu, Z, cU, cV int32
	var cW, cX, e8, cY, bv, cZ, e9, fa, fb, fc, bw, bx, c0, c1, c2, aP int32
	var aQ, by, aq, bz, ai, aR, e, fd, aS, c3, c4, bA, aT, bB, aU, fe int32
	var c5, ff, fg, aa, fh, c6, bC, c7, c8, c9, aV, da, aW, fi, Q, bD int32
	var db, dc, dd, de, fj, df, dg, dh, bE, fk, di, K, bF, A, B, L int32
	var ab, R, fl, bG, fm, fn, fo, fp, fq, bH, fr, fs, ft, bI, bJ, dj int32
	var fu, fv, fw, fx, fy, fz, fA, dk, fB, fC, aX, bK, fD, dl, fE, fF int32
	var dm, fG, fH, fI, fJ, fK, fL, fM, bL, fN, fO, fP, dn, fQ, S, fR int32
	var do, bM, fS, dp, fT, fU, fV, fW, fX, bN, fY, fZ, f0, aY, bO, dq int32
	var f1, f2, f3, f4, f5, f6, f7, dr, f8, f9, bP, ga, ds, dt, gb, gc int32
	var du, gd, ge, gf, gg, gh, gi, gj, bQ, gk, gl, gm, dv, gn, aZ, gp int32
	var gq, gr, a0, gs, gt, gu, a1, gv, gw, aj, dw, gx, dx, gy, dy, gz int32
	var ak, dz, gA, dA, gB, dB, gC, gD, a2, D, E, gE, gF, gG, F, gH int32
	var bR, gI, dC, gJ, gK, bS, gL, dD, dE, dF, bT, bU, bV, gM, bW, dG int32
	var dH, ar, bX, bY, bZ, N, gN, gO, gP, G, gQ, dI, dJ, gR, b0, dK int32
	var gS, gT, gU, gV, b1, gW, gX, b2, as, T, gY, dL, dM, b3, dN, dO int32
	var dP, dQ, a3, al, gZ, g0, g1, g2, g3, g4, g5, g6, a4, g7, g8, g9 int32
	var ha, hb, hc, hd, he, dR, dS, hf, hg, dT, hh, hi, hj, hk, hl, hm int32
	var dU, hn, ho, hp, hq, hr, dV, hs, H, ht, hu, b4, b5, hv, hw, at int32
	var ac, au, hx, hy, dW, hz, b6, am, hA, hB, hC, dX, b7, hD, hE, hF int32
	var dY, hG, hH, hI, hJ, a5, a6, hK, dZ, hL, hM, ad, hN, d0, d1, b8 int32
	var hO, b9, d2, hP, hQ, a7, a8, ca, cb, a9, hR, d3, hS, hT, U, hU int32
	var ba, d4, av, hV, hW, cc, cd, bb, d5, hX, d6, hY, hZ, aw, h0, d7 int32
	var d8, d9, ce, h1, cf, ea, eb, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, h2, h3, h4, h5, h6, h7, i, h8, h9, ia int32
	C = 0
	ec = m.G1
	if ec == 2 {
		goto i
	}
	d = l0
	an = l1
	c = l2
	O = l3
	ax = l4
	ao = l5
	ae = l6
	cg = C
	ch = C
	ci = C
	cj = C
	ck = C
	cl = C
	V = C
	P = C
	cm = C
	I = C
	J = C
j:
	ez = m.G1
	if ez == 2 {
		goto k
	}
	j = C
l:
	eG = m.G1
	if eG == 0 {
		goto m
	}
	be = cg
	af = ch
	ag = ci
	ay = cj
	f = ck
	az = cl
	aA = cm
n:
	eL = m.G1
	if eL == 0 {
		goto o
	}
	aB = be
	aC = af
p:
	eM = m.G1
	cr = 0
	if base.B2i32(eM == cr)|base.B2i32(j == cr) != 0 {
		goto q
	}
	W = aB
r:
	eP = m.G1
	if eP == 0 {
		goto s
	}
	cv = aC
	cw = ag
	cx = ay
t:
	aD = W
	cy = cv
	cz = cw
	aE = cx
u:
	eQ = m.G1
	if eQ == 0 {
		goto v
	}
	aF = aD
	bl = cy
	bm = cz
	bn = aE
	cG = az
w:
	eU = m.G1
	if eU == 0 {
		goto x
	}
	aG = ax
	h = cG
y:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
A:
	eY = m.G1
	if eY == 0 {
		goto B
	}
	aH = an
	ap = aG
	bq = ao
	ah = bl
	aI = bm
	aJ = bn
C:
	e2 = m.G1
	if e2 == 0 {
		goto D
	}
	aL = aH
	bs = aF
	aM = ah
E:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
	Y = bs
G:
	e6 = m.G1
	if e6 == 0 {
		goto H
	}
	cP = aL
	cQ = aJ
I:
	cR = cP
	aN = Y
	cS = aM
	aO = cQ
J:
	e7 = m.G1
	if e7 == 0 {
		goto K
	}
	aP = cR
	aQ = ap
	by = bq
	aq = ae
	bz = aN
	ai = cS
	aR = aI
	e = aO
L:
	fd = m.G1
	if fd == 0 {
		goto M
	}
	aT = aP
	bB = bz
	aU = ai
N:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(j == 3) != 0 {
		goto O
	}
	aa = bB
P:
	fh = m.G1
	if fh == 0 {
		goto Q
	}
	c7 = aT
	c8 = aR
R:
	c9 = c7
	aV = aa
	da = aU
	aW = c8
S:
	fi = m.G1
	if fi == 0 {
		goto T
	}
	K = c9
	bF = aQ
	A = by
	B = aq
	L = aV
	ab = da
	R = aW
U:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	S = bF
W:
	fR = m.G1
	if fR == 0 {
		goto X
	}
	bM = V
Y:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(j == 5) != 0 {
		goto Z
	}
	aZ = bM
aa:
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	a0 = P
ac:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(j == 6) != 0 {
		goto ad
	}
	a1 = aZ
ae:
	gv = m.G1
	if gv == 0 {
		goto af
	}
	a2 = a0
	D = I
	E = J
ag:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(j == 7) != 0 {
		goto ah
	}
	F = a2
ai:
	gH = m.G1
	if gH == 0 {
		goto aj
	}
	ar = S
	bX = L
	bY = ab
	bZ = R
	N = a1
ak:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(j == 8) != 0 {
		goto al
	}
	G = bY
am:
	gQ = m.G1
	if gQ == 0 {
		goto an
	}
	b2 = ar
	as = bX
	T = bZ
ao:
	gY = m.G1
	if gY == 0 {
		goto ap
	}
	a3 = K
	al = b2
aq:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 9) != 0 {
		goto ar
	}
	H = as
as:
	ht = m.G1
	if ht == 0 {
		goto at
	}
	b5 = a3
au:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(j == 10) != 0 {
		goto av
	}
aw:
	at = b5
	ac = al
	au = H
b:
	hx = m.G1
	if hx == 0 {
		goto ax
	}
	b6 = at
	am = au
ay:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(j == 11) != 0 {
		goto az
	}
aA:
	hC = m.G1
	if hC == 0 {
		goto aB
	}
	b7 = b6
aC:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(j == 12) != 0 {
		goto aD
	}
	dY = b7
aE:
	hG = m.G1
	if hG == 0 {
		goto aF
	}
	a5 = dY
	a6 = ac
aG:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(j == 13) != 0 {
		goto aH
	}
	ad = G
aI:
	hN = m.G1
	if hN == 0 {
		goto aJ
	}
	a7 = a5
	a8 = a6
	ca = am
	cb = e
	a9 = h
aK:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(j == 14) != 0 {
		goto aL
	}
	U = ca
aM:
	hU = m.G1
	if hU == 0 {
		goto aN
	}
	cc = a7
	cd = c
	bb = ad
	d5 = cb
aO:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(j == 15) != 0 {
		goto aP
	}
	aw = U
aQ:
	h0 = m.G1
	if h0 == 0 {
		goto aR
	}
c:
	h1 = m.G1
	if h1 == 0 {
		goto aS
	}
aT:
	m.StepsLeft = b
	return
i:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 72
	eg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(g)+16))
	el = *(*int32)(unsafe.Add(a, uint32(g)+20))
	em = *(*int32)(unsafe.Add(a, uint32(g)+24))
	en = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+40))
	er = *(*int32)(unsafe.Add(a, uint32(g)+44))
	es = *(*int32)(unsafe.Add(a, uint32(g)+48))
	et = *(*int32)(unsafe.Add(a, uint32(g)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(g)+68))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = eh
	an = ey
	c = ei
	O = ej
	ax = ek
	ao = el
	ae = em
	cg = en
	ch = eo
	ci = ep
	cj = eq
	ck = er
	cl = es
	V = et
	P = eu
	cm = ev
	I = ew
	J = ex
	goto j
a:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = z
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = y
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 72
	m.StepsLeft = b
	return
k:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	j = eF
	goto l
m:
	eH = m.G0
	cn = eH - 32
	m.G0 = cn
	eI = *(*int32)(unsafe.Add(a, uint32(O+12)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eJ&4 != 0 {
		goto aU
	}
	bc = 0
aV:
	bd = *(*int32)(unsafe.Add(a, uint32(bc+32)))
	co = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	be = base.B2i32(uint32(cp) < uint32(co+36))
	af = cp
	ag = bd
	ay = co
	f = cn
	az = bc
	aA = eI
	goto n
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bc = eK
	goto aV
o:
	if be == 0 {
		goto aW
	}
	if uint32(af) <= 35 {
		goto aX
	}
	bg = af
aY:
	aB = bg + 12
	aC = bg
	goto p
aW:
	aD = ag
	cy = af
	cz = ag
	aE = ay
	goto u
aX:
	bf = af
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = bf << 1
	if uint32(bf) < 18 {
		bf = cq
		goto aZ
	}
	bg = cq
	goto aY
q:
	cs = 1
	m.StepsLeft = b - 1
	eN = Fn2766(m, aB, cs)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cs {
		k = an
		l = c
		n = ax
		o = ao
		p = ae
		q = aB
		r = aC
		s = ag
		t = ay
		u = az
		v = V
		w = P
		x = I
		y = J
		z = 0
		goto a
	}
	W = eN
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(ag))) = W
	*(*int32)(unsafe.Add(a, uint32(az+32))) = W
	ct = W + 8
	*(*int32)(unsafe.Add(a, uint32(ct))) = aC
	cu = W + 4
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = bh
	*(*int32)(unsafe.Add(a, uint32(W))) = bh
	cv = cu
	cw = ct
	cx = bh
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = aE + 36
	X = aD + aE
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(X+16))) = cA
	cB = 12
	bi = X + cB
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cC
	eR = *(*int32)(unsafe.Add(a, uint32(d+cB)))
	cD = eR + 56
	bj = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bj + cC
	bk = X + 44
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	eT = eS & 240
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(X+40))) = cA
	*(*int64)(unsafe.Add(a, uint32(X+32))) = -4294967296
	cE = X + 24
	*(*int32)(unsafe.Add(a, uint32(cE))) = bj
	cF = X + 28
	*(*int32)(unsafe.Add(a, uint32(cF))) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bi
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	aF = bi
	bl = cF
	bm = cE
	bn = bj
	cG = bk
	goto w
x:
	if ax != 0 {
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aG = f + 20
	h = eV
	goto y
z:
	m.StepsLeft = b - 1
	Fn3632(m, d, an, c, O, ao, ae, aG, 0)
	a = m.M
	b = m.StepsLeft
	cH = 1
	eX = m.G1
	if eX == cH {
		k = an
		l = c
		n = aG
		o = ao
		p = ae
		q = aF
		r = bl
		s = bm
		t = bn
		u = h
		v = V
		w = P
		x = I
		y = J
		z = cH
		goto a
	}
	goto A
B:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eZ == 0 {
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if e0&4 != 0 {
		goto a0
	}
	bo = 0
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(bo+32)))
	cI = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	cJ = bp + 8
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aH = base.B2i32(uint32(cK) < uint32(cI+36))
	ap = bp
	bq = cJ
	ah = cK
	aI = bo
	aJ = cI
	goto C
a0:
	e1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bo = e1
	goto a1
D:
	if aH == 0 {
		goto a2
	}
	if uint32(ah) <= 35 {
		goto a3
	}
	cM = aF
	br = ah
a4:
	aL = br + 12
	bs = cM
	aM = br
	goto E
a2:
	cR = aH
	aN = ap
	cS = ah
	aO = aJ
	goto J
a3:
	aK = ah
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = aK << 1
	if uint32(aK) < 18 {
		aK = cL
		goto a5
	}
	cM = aK
	br = cL
	goto a4
F:
	cN = 1
	m.StepsLeft = b - 1
	e4 = Fn2766(m, aL, cN)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == cN {
		k = aL
		l = c
		n = ap
		o = bq
		p = ae
		q = bs
		r = aM
		s = aI
		t = aJ
		u = h
		v = V
		w = P
		x = I
		y = J
		z = 2
		goto a
	}
	Y = e4
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(ap))) = Y
	*(*int32)(unsafe.Add(a, uint32(aI+32))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = aM
	cO = Y + 4
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(cO))) = bt
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt
	cP = cO
	cQ = bt
	goto I
K:
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(aN+cT))) = aO + 36
	bu = 0
	Z = aN + aO
	*(*int32)(unsafe.Add(a, uint32(Z+16))) = bu
	cU = 12
	cV = Z + cU
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	cX = d + cU
	e8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = e8 + 56
	bv = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bv + cW
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = bu
	*(*int64)(unsafe.Add(a, uint32(Z+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(Z+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(Z+24))) = bv
	cZ = Z + 44
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	fa = e9 & 240
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fb&cT != 0 {
		goto a6
	}
	bw = bu
a7:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+32)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	c1 = bx + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aP = base.B2i32(uint32(c2) < uint32(c0+36))
	aQ = bw
	by = c1
	aq = bx
	bz = bv
	ai = c2
	aR = c0
	e = cV
	goto L
a6:
	fc = *(*int32)(unsafe.Add(a, uint32(cX)))
	bw = fc
	goto a7
M:
	if aP == 0 {
		goto a8
	}
	if uint32(ai) <= 35 {
		goto a9
	}
	c4 = bz
	bA = ai
ba:
	aT = bA + 12
	bB = c4
	aU = bA
	goto N
a8:
	c9 = aP
	aV = aq
	da = ai
	aW = aR
	goto S
a9:
	aS = ai
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = aS << 1
	if uint32(aS) < 18 {
		aS = c3
		goto bb
	}
	c4 = aS
	bA = c3
	goto ba
O:
	c5 = 1
	m.StepsLeft = b - 1
	ff = Fn2766(m, aT, c5)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == c5 {
		k = aT
		l = c
		n = aQ
		o = by
		p = aq
		q = bB
		r = aU
		s = aR
		t = e
		u = h
		v = V
		w = P
		x = I
		y = J
		z = 3
		goto a
	}
	aa = ff
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aa
	*(*int32)(unsafe.Add(a, uint32(aQ+32))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = aU
	c6 = aa + 4
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(c6))) = bC
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	c7 = c6
	c8 = bC
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = aW + 36
	Q = aV + aW
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(Q+16))) = bD
	db = 12
	dc = Q + db
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	de = d + db
	fj = *(*int32)(unsafe.Add(a, uint32(de)))
	df = fj + 56
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg + dd
	dh = Q + 40
	*(*int32)(unsafe.Add(a, uint32(dh))) = bD
	*(*int64)(unsafe.Add(a, uint32(Q+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(Q+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(Q+24))) = dg
	bE = Q + 44
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	di = fk & 240
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(di)
	K = bD
	bF = di
	A = de
	B = dh
	L = dc
	ab = Q
	R = bE
	goto U
V:
	bG = 0
	fm = m.G1
	if fm == 2 {
		goto bc
	}
	bI = 4
	bJ = bG
	dj = bG
bd:
	fu = m.G1
	if fu == 2 {
		goto be
	}
	dk = bG
bf:
	fB = m.G1
	if fB == 0 {
		goto bg
	}
	aX = bI
	bK = dj
bh:
	fD = m.G1
	dl = 0
	if base.B2i32(fD == dl)|base.B2i32(dk == dl) != 0 {
		goto bi
	}
	dm = aX
bj:
	fG = m.G1
	if fG == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fQ = m.G1
	if fQ == 1 {
		k = K
		l = c
		n = bF
		o = A
		p = B
		q = L
		r = ab
		s = R
		t = e
		u = h
		v = V
		w = P
		x = I
		y = J
		z = 4
		goto a
	}
	S = dn
	goto W
bc:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	fs = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	bI = fr
	bJ = fs
	dj = ft
	goto bd
bl:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aX
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bK
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	dn = 0
	goto d
be:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	dk = fA
	goto bf
bg:
	fC = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = bI<<12 | 26
	bK = fC
	goto bh
bi:
	m.StepsLeft = b - 1
	fE = Fn2662(m, bK, bJ, aX, 20)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bl
	}
	dm = fE
	goto bj
bk:
	dn = dm
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = 0
	do = S + 8
	*(*int32)(unsafe.Add(a, uint32(do))) = 2362
	bM = do
	goto Y
Z:
	dp = 0
	fT = m.G1
	if fT == 2 {
		goto bm
	}
	aY = 16934629
	bO = 17
	dq = dp
bn:
	f1 = m.G1
	if f1 == 2 {
		goto bo
	}
	dr = dp
bp:
	f8 = m.G1
	if f8 == 0 {
		goto bq
	}
	bP = dq
br:
	ga = m.G1
	ds = 0
	if base.B2i32(ga == ds)|base.B2i32(dr == ds) != 0 {
		goto bs
	}
	du = aY
bt:
	gd = m.G1
	if gd == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gn = m.G1
	if gn == 1 {
		k = K
		l = c
		n = S
		o = A
		p = B
		q = L
		r = ab
		s = R
		t = e
		u = h
		v = bM
		w = P
		x = I
		y = J
		z = 5
		goto a
	}
	aZ = dv
	goto aa
bm:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bN)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	aY = fY
	bO = fZ
	dq = f0
	goto bn
bv:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = dt
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	dv = 0
	goto e
bo:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	dr = f7
	goto bp
bq:
	f9 = *(*int32)(unsafe.Add(a, _consts[9]))
	bP = f9
	goto br
bs:
	dt = 0
	m.StepsLeft = b - 1
	gb = Fn5245(m, bP, aY, bO, dt)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bv
	}
	du = gb
	goto bt
bu:
	dv = du
	goto e
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+60)))
	a0 = gr
	goto ac
ad:
	m.StepsLeft = b - 1
	gt = Fn5321(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = K
		l = c
		n = S
		o = A
		p = B
		q = L
		r = ab
		s = R
		t = e
		u = h
		v = aZ
		w = a0
		x = I
		y = J
		z = 6
		goto a
	}
	a1 = gt
	goto ae
af:
	gw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(gw+52)))
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aj == 0 {
		goto f
	}
	if aj&3 != 0 {
		goto f
	}
	if dw&31 == 5 {
		dy = aj
		goto bw
	}
f:
	if dw&8192 != 0 {
		goto bx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	dx = gx
by:
	gy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = gy
bw:
	gz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(gz+52)))
	dz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ak == 0 {
		goto g
	}
	if ak&3 != 0 {
		goto g
	}
	if dz&31 == 5 {
		dB = ak
		goto bz
	}
g:
	if dz&8192 != 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	dA = gA
bB:
	gB = *(*int32)(unsafe.Add(a, uint32(dA+4)))
	dB = gB
bz:
	gC = *(*int32)(unsafe.Add(a, uint32(A)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+76)))
	a2 = dy
	D = gD
	E = dB
	goto ag
bx:
	dx = aj + 8
	goto by
bA:
	dA = ak + 8
	goto bB
ah:
	m.StepsLeft = b - 1
	gF = Fn3667(m, S, a1, a2, E, 0, d, 4, D)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		k = K
		l = c
		n = S
		o = A
		p = B
		q = L
		r = ab
		s = R
		t = e
		u = h
		v = a1
		w = a2
		x = D
		y = E
		z = 7
		goto a
	}
	F = gF
	goto ai
aj:
	bR = e + 32
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	dC = 249
	gJ = gI&dC | 2
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(gJ)
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bS = 4
	gL = gK&dC | bS
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(gL)
	dD = 8
	*(*int32)(unsafe.Add(a, uint32(e+dD))) = h
	dE = h + bS
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(e+bS))) = dF
	*(*int32)(unsafe.Add(a, uint32(dF+dD))) = e
	*(*int32)(unsafe.Add(a, uint32(dE))) = e
	bT = O + 12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = L
	if bU == h {
		goto bC
	}
	bV = bU
bD:
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = bV
	*(*int32)(unsafe.Add(a, uint32(bV+4))) = L
	gM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = gM | bW
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	dG = e | bW
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dG
	dH = L | bW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	ar = bR
	bX = dH
	bY = dG
	bZ = bU
	N = bT
	goto ak
bC:
	bV = e
	goto bD
al:
	m.StepsLeft = b - 1
	gO = Fn1388(m, 5, f)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		k = K
		l = c
		n = ar
		o = A
		p = B
		q = bX
		r = bY
		s = bZ
		t = e
		u = h
		v = N
		w = F
		x = D
		y = E
		z = 8
		goto a
	}
	G = gO
	goto am
an:
	dI = 28
	dJ = e + dI
	gR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	b0 = 1
	dK = gR + b0
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	gT = gS | 8
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(gT)
	gU = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = gU + b0
	gV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = gV + dI
	gW = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = gW + b0
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b2 = gX & 4
	as = b1
	T = dK
	goto ao
ap:
	if b2 == 0 {
		goto bE
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	dN = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	dO = base.B2i32(dN != 2)
	if dN != 2 {
		at = b3
		ac = dO
		au = as
		goto b
	}
	dP = b3
	dQ = dO
bF:
	a3 = dP + 4
	al = dQ
	goto aq
bE:
	dL = *(*int32)(unsafe.Add(a, 4))
	dM = base.B2i32(dL == 2)
	if dL == 2 {
		dP = K
		dQ = dM
		goto bF
	}
	at = K
	ac = dM
	au = as
	goto b
ar:
	g0 = m.G1
	if g0 == 2 {
		goto bG
	}
	a4 = 3
bH:
	g7 = m.G1
	g8 = m.G1
	if g8 == 2 {
		goto bI
	}
	dR = 0
bJ:
	if base.B2i32(g7 == 0)|base.B2i32(dR == 0) != 0 {
		goto bK
	}
	dT = a4
bL:
	hh = m.G1
	if hh == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hs = m.G1
	if hs == 1 {
		k = a3
		l = c
		n = al
		o = A
		p = B
		q = as
		r = G
		s = T
		t = e
		u = h
		v = N
		w = F
		x = D
		y = E
		z = 9
		goto a
	}
	H = dV
	goto as
bG:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	a4 = g6
	goto bH
bN:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = dS
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + dU
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = a4
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + dU
	dV = 0
	goto h
bI:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	dR = he
	goto bJ
bK:
	dS = 0
	m.StepsLeft = b - 1
	hf = Fn1386(m, dS, a4)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto bN
	}
	dT = hf
	goto bL
bM:
	dV = dT
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(a3))) = H
	hu = base.B2i32(H == 0)
	if H == 0 {
		at = hu
		ac = al
		au = H
		goto b
	}
	b4 = H & 3
	if b4 != 0 {
		at = b4
		ac = al
		au = H
		goto b
	}
	b5 = b4
	goto au
av:
	m.StepsLeft = b - 1
	Fn2721(m, d, H)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		k = b5
		l = c
		n = al
		o = A
		p = B
		q = H
		r = G
		s = T
		t = e
		u = h
		v = N
		w = F
		x = D
		y = E
		z = 10
		goto a
	}
	goto aw
ax:
	hy = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dW = hy + 4
	hz = *(*int32)(unsafe.Add(a, uint32(dW)))
	b6 = dW
	am = hz
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6011(m, G)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		k = b6
		l = c
		n = ac
		o = A
		p = B
		q = am
		r = G
		s = T
		t = e
		u = h
		v = N
		w = F
		x = D
		y = E
		z = 11
		goto a
	}
	goto aA
aB:
	dX = G + 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	b7 = dX
	goto aC
aD:
	m.StepsLeft = b - 1
	hE = Fn1400(m, am, G)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		k = b7
		l = c
		n = ac
		o = A
		p = B
		q = am
		r = G
		s = T
		t = e
		u = h
		v = N
		w = F
		x = D
		y = E
		z = 12
		goto a
	}
	dY = hE
	goto aE
aF:
	hH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if hH == 0 {
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = hJ
	a6 = hI
	goto aG
aH:
	dZ = 0
	m.StepsLeft = b - 1
	hL = Fn3465(m, d, a5, a6, 17, dZ, dZ)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		k = a5
		l = c
		n = a6
		o = A
		p = B
		q = am
		r = G
		s = T
		t = e
		u = h
		v = N
		w = F
		x = D
		y = E
		z = 13
		goto a
	}
	ad = hL
	goto aI
aJ:
	d0 = 4
	d1 = ad + d0
	b8 = aA + d0
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = hO
	*(*int32)(unsafe.Add(a, uint32(b8))) = ad
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = aA
	b9 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if b9 != 0 {
		goto bO
	}
bP:
	d2 = c + 4
	hP = *(*int32)(unsafe.Add(a, uint32(d2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = hQ
	a8 = hP
	ca = b9
	cb = b8
	a9 = d2
	goto aK
bO:
	*(*int32)(unsafe.Add(a, uint32(b9+8))) = ad
	goto bP
aL:
	d3 = 0
	m.StepsLeft = b - 1
	hS = Fn3465(m, d, a7, a8, 42, d3, d3)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		k = a7
		l = c
		n = a8
		o = A
		p = B
		q = ca
		r = ad
		s = T
		t = cb
		u = a9
		v = N
		w = F
		x = D
		y = E
		z = 14
		goto a
	}
	U = hS
	goto aM
aN:
	ba = O + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = d4
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	*(*int32)(unsafe.Add(a, uint32(d4+4))) = U
	av = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if av != 0 {
		goto bQ
	}
bR:
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	hW = *(*int32)(unsafe.Add(a, uint32(a9)))
	cc = hV
	cd = hW
	bb = ba
	d5 = av
	goto aO
bQ:
	*(*int32)(unsafe.Add(a, uint32(U+4))) = av
	*(*int32)(unsafe.Add(a, uint32(av+8))) = U
	*(*int32)(unsafe.Add(a, uint32(ba))) = av
	goto bR
aP:
	d6 = 0
	m.StepsLeft = b - 1
	hY = Fn3465(m, d, cc, cd, 39, d6, d6)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		k = cc
		l = cd
		n = a8
		o = A
		p = B
		q = U
		r = bb
		s = T
		t = d5
		u = a9
		v = N
		w = F
		x = D
		y = E
		z = 15
		goto a
	}
	aw = hY
	goto aQ
aR:
	d7 = 8
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(aw+d7))) = d8
	d9 = 4
	*(*int32)(unsafe.Add(a, uint32(d8+d9))) = aw
	ce = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ce
	*(*int32)(unsafe.Add(a, uint32(ce+d7))) = aw
	*(*int32)(unsafe.Add(a, uint32(aw+d9))) = ce
	goto c
aS:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ea = O + 12
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(cf+8))) = eb
	*(*int32)(unsafe.Add(a, uint32(ea))) = cf
	*(*int32)(unsafe.Add(a, uint32(eb+4))) = cf
	m.G0 = f + 32
	goto aT
}
func Fn3532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ns, nt, nu, nv, nw, z, nx, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, nJ, nK, d, cg, D, hJ, hK, hL, hM, hN, hO, V, W int32
	var a0, X, Y, nL, nM, nN, nO, nP, nQ, nR, e, nS, nT, hP, hQ, nU int32
	var hR, nV, ch, c, Z, ci, N, O, nW, hS, hT, nX, nY, hU, nZ, n0 int32
	var cj, ay, aa, n1, hV, n2, n3, n4, n5, n6, hW, n7, n8, ck, hX, n9 int32
	var eP, oa, ob, oc, od, oe, of, og, oh, hY, oi, oj, eQ, ok, hZ, h0 int32
	var h1, ol, om, h2, on, oo, op, oq, or, os, h3, ot, ou, ov, h4, h5 int32
	var ow, cl, ox, cm, oy, cn, oz, h6, oA, co, az, oB, h7, oC, oD, oE int32
	var oF, oG, h8, oH, oI, cp, h9, oJ, oK, oL, oM, oN, oO, oP, ia, oQ int32
	var oR, eR, oS, ib, oT, oU, ic, oV, oW, oX, oY, oZ, o0, o1, id, o2 int32
	var o3, o4, ie, o5, eS, o6, ig, cq, eT, o7, ih, ii, a1, bs, bt, bu int32
	var a2, a3, eU, ij, ik, il, o8, o9, im, eV, pa, in, pb, pc, io, ip int32
	var pd, pe, bv, a4, cr, a5, pf, iq, pg, ph, pi, pj, pk, cs, pl, pm int32
	var pn, po, ct, eW, eX, ir, pp, pq, pr, ps, pt, pu, pv, is, pw, px int32
	var eY, py, it, pz, pA, iu, pB, pC, pD, pE, pF, pG, pH, cu, pI, pJ int32
	var pK, iv, pL, cv, pM, pN, pO, iw, pP, ix, cw, cx, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, pQ, iN, iO, iP, eZ int32
	var e0, e1, iQ, iR, e2, e3, e4, E, v, pR, iS, pS, iT, e5, cy, ab int32
	var w, pT, ac, a6, a7, P, iU, iV, e6, e7, pU, pV, pW, bw, bx, pX int32
	var pY, pZ, p0, p1, p2, p3, p4, iW, p5, iX, cz, p6, p7, cA, e8, cB int32
	var cC, p8, cD, e9, p9, iY, qa, qb, qc, qd, qe, qf, qg, fa, qh, aA int32
	var qi, qj, qk, ql, aB, cE, a8, qm, by, qn, fb, qo, qp, qq, qr, qs int32
	var a9, qt, qu, qv, qw, qx, qy, bz, iZ, cF, cG, cH, fc, qz, qA, qB int32
	var qC, qD, qE, qF, fd, qG, qH, i0, i1, i2, qI, i3, qJ, fe, qK, ba int32
	var i4, qL, qM, i5, qN, qO, ff, qP, qQ, qR, fg, fh, fi, qS, qT, qU int32
	var qV, qW, qX, cI, qY, qZ, q0, q1, fj, fk, fl, fm, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, i6, i7, ra, rb, rc, rd, re, rf, rg, rh, ri, cJ int32
	var rj, rk, rl, i8, rm, rn, i9, ja, jb, jc, jd, ro, rp, rq, rr, rs int32
	var rt, bb, ru, rv, rw, rx, ry, fn, rz, cK, rA, fo, rB, rC, rD, rE int32
	var rF, bc, rG, rH, rI, rJ, rK, rL, bA, je, cL, cM, cN, fp, rM, rN int32
	var rO, rP, rQ, rR, rS, fq, rT, rU, jf, jg, jh, rV, ji, rW, fr, rX int32
	var bd, jj, rY, rZ, jk, r0, r1, fs, r2, r3, r4, ft, fu, fv, r5, r6 int32
	var r7, r8, r9, sa, cO, sb, sc, sd, se, fw, fx, fy, fz, sf, sg, sh int32
	var si, sj, sk, sl, sm, jl, jm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var cP, sw, sx, sy, jn, sz, sA, jo, jp, jq, jr, js, sB, sC, sD, sE int32
	var sF, sG, be, sH, sI, sJ, sK, fA, sL, fB, jt, ju, bf, bB, fC, bg int32
	var jv, ad, ae, sM, jw, sN, cQ, F, sO, jx, sP, jy, fD, bC, x, sQ int32
	var cR, sR, sS, sT, sU, sV, sW, sX, jz, sY, sZ, s0, s1, s2, s3, s4 int32
	var jA, s5, s6, jB, fE, jC, jD, s7, jE, s8, s9, ta, tb, cS, tc, jF int32
	var td, te, jG, jH, tf, tg, th, ti, tj, tk, jI, tl, tm, tn, to, tp int32
	var jJ, tq, fF, tr, ts, bD, jK, tt, bE, tu, tv, tw, tx, ty, tz, tA int32
	var aC, tB, tC, tD, tE, tF, tG, tH, tI, jL, tJ, tK, jM, fG, tL, fH int32
	var jN, fI, fJ, tM, jO, tN, jP, bF, tO, tP, tQ, tR, tS, jQ, tT, tU int32
	var tV, tW, tX, fK, tY, bG, tZ, jR, jS, jT, jU, fL, Q, t0, cT, fM int32
	var t1, jV, jW, af, jX, bh, bH, t2, t3, bi, t4, cU, cV, t5, cW, fN int32
	var fO, t6, t7, t8, jY, cX, cY, cZ, t9, fP, jZ, j0, j1, bj, j2, ua int32
	var ub, uc, ud, j3, ue, c0, A, c1, bI, R, bJ, uf, ug, uh, ui, uj int32
	var uk, ul, um, j4, un, j5, c2, uo, up, c3, fQ, c4, c5, uq, c6, fR int32
	var ur, j6, us, ut, uu, uv, uw, ux, uy, fS, uz, ag, uA, j7, j8, c7 int32
	var bK, aD, uB, bL, uC, uD, uE, uF, uG, aE, uH, uI, uJ, uK, uL, uM int32
	var uN, G, c8, bk, j9, fT, ka, fU, uO, uP, uQ, uR, uS, uT, uU, fV int32
	var uV, kb, fW, fX, c9, uW, kc, fY, uX, uY, da, uZ, fZ, u0, kd, ke int32
	var bM, f0, kf, db, kg, dc, kh, ki, u1, kj, u2, f1, kk, f2, u3, u4 int32
	var kl, u5, u6, u7, u8, km, kn, ko, kp, u9, va, vb, vc, vd, ve, aF int32
	var vf, vg, vh, vi, vj, kq, kr, ah, ks, kt, ku, kv, vk, vl, vm, vn int32
	var vo, dd, bN, aG, bO, vp, vq, vr, vs, vt, vu, vv, vw, kw, vx, kx int32
	var de, vy, vz, df, f3, dg, dh, vA, di, f4, vB, ky, vC, vD, vE, vF int32
	var vG, vH, vI, f5, vJ, f6, vK, kz, kA, bl, bm, bP, vL, bQ, vM, vN int32
	var vO, vP, vQ, aH, vR, vS, vT, vU, vV, vW, vX, H, dj, bn, kB, f7 int32
	var kC, f8, vY, vZ, v0, v1, v2, v3, v4, f9, v5, kD, ga, gb, dk, v6 int32
	var kE, gc, v7, v8, dl, v9, gd, wa, kF, kG, bR, ge, kH, dm, kI, dn int32
	var kJ, kK, wb, kL, wc, gf, kM, gg, wd, we, kN, wf, wg, wh, wi, kO int32
	var kP, kQ, kR, wj, wk, wl, wm, wn, wo, aI, wp, wq, wr, ws, wt, gh int32
	var gi, wu, K, kS, kT, S, kU, ai, aj, ak, al, wv, kV, ww, wx, bo int32
	var T, bS, bT, wy, wz, wA, wB, wC, wD, wE, wF, kW, wG, kX, do, wH int32
	var wI, dp, gj, dq, dr, wJ, ds, gk, wK, kY, wL, wM, wN, wO, wP, wQ int32
	var wR, gl, wS, am, wT, wU, wV, kZ, bU, an, aJ, wW, bV, wX, wY, wZ int32
	var w0, w1, aK, w2, w3, w4, w5, w6, w7, w8, I, dt, bp, k0, gm, k1 int32
	var gn, w9, xa, xb, xc, xd, xe, xf, gp, xg, k2, gq, gr, du, xh, k3 int32
	var gs, xi, xj, dv, xk, gt, xl, k4, k5, bW, gu, k6, dw, k7, dx, k8 int32
	var k9, xm, la, xn, gv, lb, gw, xo, xp, lc, xq, xr, xs, xt, ld, le int32
	var lf, lg, xu, xv, xw, xx, xy, xz, aL, xA, xB, xC, xD, xE, xF, xG int32
	var gx, xH, dy, xI, lh, dz, dA, xJ, xK, li, lj, xL, xM, xN, xO, bX int32
	var dB, bY, xP, lk, xQ, xR, xS, xT, xU, dC, xV, xW, xX, xY, gy, dD int32
	var dE, ll, xZ, x0, x1, x2, x3, x4, x5, gz, x6, x7, lm, bZ, x8, ln int32
	var x9, ya, gA, yb, gB, yc, gC, yd, ye, lo, yf, lp, lq, yg, yh, yi int32
	var yj, yk, yl, dF, ym, yn, yo, lr, yp, gD, yq, yr, dG, ls, gE, gF int32
	var dH, gG, gH, gI, dI, gJ, gK, gL, ys, dJ, yt, lt, yu, bq, lu, lv int32
	var dK, ao, ap, lw, L, aq, ar, as, at, yv, yw, yx, yy, dL, dM, U int32
	var yz, lx, yA, yB, yC, yD, yE, dN, yF, yG, yH, yI, dO, gM, gN, ly int32
	var yJ, yK, yL, yM, yN, yO, yP, lz, yQ, yR, gO, yS, lA, yT, yU, lB int32
	var yV, yW, yX, yY, yZ, y0, y1, dP, y2, y3, y4, lC, y5, dQ, y6, y7 int32
	var dR, y8, lD, y9, za, zb, zc, zd, gP, ze, zf, zg, gQ, gR, lE, zh int32
	var zi, zj, zk, zl, zm, zn, gS, zo, zp, dS, dT, dU, zq, lF, zr, zs int32
	var lG, zt, dV, zu, gT, zv, zw, lH, zx, lI, lJ, zy, zz, zA, zB, zC int32
	var zD, gU, zE, zF, zG, lK, zH, aM, zI, lL, zJ, lM, zK, zL, b0, aN int32
	var dW, zM, lN, zN, zO, zP, zQ, zR, dX, zS, zT, zU, zV, dY, gV, gW int32
	var lO, zW, zX, zY, zZ, z0, z1, z2, lP, z3, z4, gX, z5, lQ, z6, z7 int32
	var lR, z8, z9, Aa, Ab, Ac, Ad, Ae, dZ, Af, Ag, Ah, lS, Ai, br, Aj int32
	var Ak, Al, d0, Am, gY, An, Ao, Ap, Aq, Ar, gZ, As, At, Au, au, g0 int32
	var d1, Av, Aw, Ax, Ay, Az, AA, AB, d2, AC, g1, AD, g2, lT, lU, lV int32
	var AE, AF, lW, AG, AH, lX, AI, AJ, AK, AL, AM, g3, AN, AO, AP, AQ int32
	var AR, AS, g4, AT, AU, AV, lY, AW, g5, AX, AY, y, lZ, l3, d3, d4 int32
	var d5, l4, d6, d7, d8, d9, aO, AZ, l5, A0, ea, av, aw, A1, A2, A3 int32
	var g6, A4, A5, eb, A6, l6, l7, l8, l9, ec, ed, b1, b2, ma, ee, mb int32
	var mc, A7, A8, md, A9, Ba, Bb, ef, eg, b3, Bc, Bd, Be, g7, Bf, Bg int32
	var g8, me, mf, eh, mg, mh, mi, mj, mk, ml, mm, g9, ei, ha, mn, ej int32
	var b4, b5, b6, Bh, aP, Bi, hb, Bj, Bk, Bl, Bm, Bn, mo, Bo, Bp, hc int32
	var hd, Bq, Br, Bs, Bt, Bu, Bv, Bw, he, Bx, mp, By, Bz, J, BA, mq int32
	var BB, BC, BD, mr, BE, ms, BF, mt, mu, mv, BG, BH, BI, BJ, BK, BL int32
	var mw, BM, BN, BO, mx, BP, hf, BQ, my, BR, ek, b7, BS, mz, mA, mB int32
	var el, b8, mC, b9, mD, BT, BU, BV, BW, em, ca, BX, BY, BZ, B0, mE int32
	var en, mF, mG, mH, mI, mJ, mK, hg, hh, hi, hj, B1, B2, mL, eo, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, B3, B4, cb, B5, hk, B6, B7 int32
	var B8, B9, Ca, mM, Cb, Cc, hl, mN, Cd, ep, Ce, Cf, Cg, Ch, Ci, Cj int32
	var Ck, Cl, mO, Cm, Cn, hm, Co, mP, Cp, Cq, hn, Cr, Cs, Ct, Cu, Cv int32
	var Cw, mQ, Cx, Cy, Cz, mR, CA, eq, CB, ho, CC, CD, CE, CF, CG, er int32
	var CH, CI, CJ, CK, hp, es, hq, mS, CL, CM, CN, CO, CP, CQ, CR, hr int32
	var CS, CT, et, CU, CV, eu, CW, mT, mU, CX, CY, cc, CZ, C0, C1, hs int32
	var ht, C2, C3, mV, C4, mW, C5, mX, mY, mZ, m0, C6, C7, C8, C9, Da int32
	var Db, ev, Dc, Dd, De, m1, Df, ew, Dg, Dh, cd, Di, m2, Dj, Dk, Dl int32
	var Dm, Dn, hu, Do, Dp, Dq, hv, hw, m3, Dr, Ds, Dt, Du, Dv, Dw, Dx int32
	var hx, Dy, Dz, ex, ey, ez, DA, m4, DB, DC, m5, DD, eA, DE, hy, DF int32
	var DG, m6, DH, m7, m8, DI, DJ, DK, DL, DM, DN, hz, DO, DP, DQ, m9 int32
	var DR, ce, DS, DT, DU, eB, DV, na, hA, DW, DX, DY, DZ, D0, hB, D1 int32
	var D2, D3, ax, hC, hD, D4, D5, D6, D7, D8, D9, Ea, eC, Eb, hE, Ec int32
	var hF, nb, nc, nd, Ed, Ee, ne, Ef, Eg, nf, Eh, Ei, Ej, Ek, El, hG int32
	var Em, En, Eo, Ep, Eq, Er, hH, Es, Et, Eu, Ev, eD, cf, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, Ew, ng, nh, ni, hI, eO, nj, nk, nl int32
	var nm, nn, no, np, nq, nr, Ex, Ey, Ez, EA, EB, EC, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, ED, EE, EF, EG, EH int32
	var EI, B, EJ, EK, EL int32
	_, _, _, _, _, _, _, _, _, _ = p8, ra, sn, uq, u4, vA, we, wJ, xp, BY
	C = 0
	ns = m.G1
	if ns == 2 {
		goto ad
	}
	d = l0
	cg = l1
	D = l2
	hJ = C
	hK = C
	hL = C
	hM = C
	hN = C
	hO = C
	V = C
	W = C
	a0 = C
	X = C
	Y = C
ae:
	nL = m.G1
	if nL == 2 {
		goto af
	}
	e = C
ag:
	nS = m.G1
	if nS == 0 {
		goto ah
	}
	ch = hJ
	c = hK
	Z = hL
	ci = hM
	N = hN
	O = hO
ai:
	nW = m.G1
	hS = 0
	if base.B2i32(nW == hS)|base.B2i32(e == hS) != 0 {
		goto aj
	}
ak:
	nY = m.G1
	if nY == 0 {
		goto al
	}
	cj = cg
	ay = ch
	aa = ci
am:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(e == 1) != 0 {
		goto an
	}
	cl = cj
ao:
	ox = m.G1
	if ox == 0 {
		goto ap
	}
	cm = cl
aq:
	oy = m.G1
	if oy == 0 {
		goto ar
	}
	cn = cm
as:
	oz = m.G1
	if oz == 0 {
		goto at
	}
	co = cn
	az = a0
au:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(e == 2) != 0 {
		goto av
	}
	eS = co
aw:
	o6 = m.G1
	if o6 == 0 {
		goto ax
	}
	cq = eS
	eT = Z
ay:
	o7 = m.G1
	if o7 == 0 {
		goto az
	}
	ih = cq
	ii = ay
	a1 = O
	bs = V
	bt = W
	bu = X
aA:
	a2 = ih
	a3 = ii
	eU = eT
	ij = aa
	ik = N
	il = Y
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = m.G1
	if o8 == 0 {
		goto aC
	}
	bv = eU
	a4 = ij
	cr = ik
	a5 = il
aD:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(e == 3) != 0 {
		goto aE
	}
	cv = cr
aF:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(e == 4) != 0 {
		goto aG
	}
	iw = cv
aH:
	pP = m.G1
	if pP == 0 {
		goto aI
	}
	iz = a2
	iA = a3
	iB = bv
	iC = iw
aJ:
	iD = iz
	iE = iA
	iF = iB
	iG = a4
	iH = iC
	iI = a1
	iJ = bs
	iK = bt
	iL = bu
	iM = a5
aK:
	pQ = m.G1
	if pQ == 0 {
		goto aL
	}
	iO = iD
aM:
	iP = iO
	eZ = iE
	e0 = iF
	e1 = iG
	iQ = iH
	iR = iI
	e2 = iJ
	e3 = iK
	e4 = az
	E = iL
	v = iM
aN:
	pR = m.G1
	if pR == 0 {
		goto aO
	}
	e5 = iP
	cy = D
	ab = iQ
	w = iR
aP:
	pT = m.G1
	if pT == 0 {
		goto aQ
	}
	ac = cy
	a6 = e2
	a7 = e4
aR:
	P = e5
	iU = eZ
	iV = e0
	e6 = e1
	e7 = e3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = m.G1
	if pU == 0 {
		goto aT
	}
	bw = iU
	bx = iV
aU:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(e == 5) != 0 {
		goto aV
	}
	aA = bw
aW:
	qi = m.G1
	if qi == 0 {
		goto aX
	}
	aB = bx
	cE = e6
	a8 = e7
aY:
	qm = m.G1
	if qm == 0 {
		goto aZ
	}
	by = cE
a0:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 6) != 0 {
		goto a1
	}
a2:
	ry = m.G1
	if ry == 0 {
		fA = by
		goto a3
	}
	fn = by
a4:
	rz = m.G1
	if rz == 0 {
		goto a5
	}
	cK = fn
a6:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(e == 7) != 0 {
		goto a7
	}
a8:
	fA = cK
a3:
	sL = m.G1
	if sL == 0 {
		goto a9
	}
	jt = P
ba:
	ju = jt
	bf = ac
	bB = aA
	fC = aB
	bg = fA
	jv = a6
	ad = a8
	ae = a7
bb:
	sM = m.G1
	if sM == 0 {
		goto bc
	}
	cQ = ju
	F = jv
bd:
	sO = m.G1
	if sO == 0 {
		goto be
	}
	fD = cQ
	bC = fC
	x = ab
bf:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(e == 8) != 0 {
		goto bg
	}
	fF = fD
bh:
	tr = m.G1
	ts = m.G1
	if ts != 0 {
		goto bi
	}
	bD = base.B2i32(fF == 0)
bj:
	if bD != 0 {
		goto bk
	}
	jK = 1
bl:
	if jK == 0 {
		fL = bD
		Q = bC
		goto r
	}
	tt = m.G1
	if base.B2i32(tt == 0)|base.B2i32(e == 9) != 0 {
		goto bm
	}
	bG = bD
bn:
	tZ = m.G1
	if tZ == 0 {
		goto bo
	}
	jT = bG
	jU = bC
bp:
	fL = jT
	Q = jU
r:
	t0 = m.G1
	if t0 == 0 {
		goto bq
	}
	cT = fL
	fM = bB
br:
	t1 = m.G1
	if t1 == 0 {
		goto bs
	}
	jV = cT
	jW = fM
bt:
	af = jV
	jX = bf
	bh = jW
	bH = bg
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t2 = m.G1
	if t2 == 0 {
		goto bv
	}
	bi = jX
bw:
	t4 = m.G1
	if t4 == 0 {
		goto bx
	}
	cW = bi
	fN = bh
	fO = bH
by:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(e == 10) != 0 {
		goto bz
	}
	jY = fN
bA:
	cX = cW
	cY = jY
	cZ = fO
s:
	t9 = m.G1
	if t9 == 0 {
		goto bB
	}
	jZ = af
bC:
	j0 = jZ
	j1 = cX
	bj = cY
	j2 = cZ
bD:
	ua = m.G1
	if ua == 0 {
		goto bE
	}
	c0 = j0
	A = j1
	c1 = j2
	bI = ad
	R = ae
	bJ = E
bF:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(e == 11) != 0 {
		goto bG
	}
	ag = bJ
bH:
	uA = m.G1
	if uA == 0 {
		goto bI
	}
	c7 = c0
	bK = c1
	aD = bI
bJ:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(e == 12) != 0 {
		goto bK
	}
bL:
	vj = m.G1
	if vj == 0 {
		goto bM
	}
	kr = c7
bN:
	ah = kr
	ks = bj
	kt = Q
	ku = bK
	kv = F
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = m.G1
	if vk == 0 {
		goto bP
	}
	dd = ks
	bN = kt
	aG = ku
	bO = kv
bQ:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(e == 13) != 0 {
		goto bR
	}
	f6 = bN
bS:
	vK = m.G1
	if vK == 0 {
		goto bT
	}
	bl = dd
	bm = f6
	bP = bO
bU:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(e == 14) != 0 {
		goto bV
	}
bW:
	wt = m.G1
	if wt == 0 {
		goto bX
	}
	gi = ah
bY:
	wu = m.G1
	if wu == 0 {
		bq = d
		lu = gi
		lv = A
		dK = bl
		ao = bm
		ap = aG
		lw = x
		L = w
		aq = bP
		ar = aD
		as = R
		at = ag
		goto bZ
	}
	K = gi
	kS = A
	kT = bl
	S = bm
	kU = aG
	ai = bP
	aj = aD
	ak = R
	al = ag
b0:
	wv = m.G1
	if wv == 0 {
		goto b1
	}
	bo = kS
	T = kT
	bS = kU
	bT = x
b2:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(e == 15) != 0 {
		goto b3
	}
	am = bS
b4:
	wT = m.G1
	if wT == 0 {
		goto b5
	}
	bU = bo
	an = bT
	aJ = w
b6:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(e == 16) != 0 {
		goto b7
	}
b8:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(e == 17) != 0 {
		goto b9
	}
	gx = bU
ca:
	xH = m.G1
	if xH != 0 {
		goto cb
	}
	dy = base.B2i32(gx == 0)
cc:
	xI = m.G1
	if xI == 0 {
		goto cd
	}
	dz = K
	dA = dy
ce:
	xJ = m.G1
	if base.B2i32(xJ == 0)|base.B2i32(e == 18) != 0 {
		goto cf
	}
cg:
	li = dz
	lj = dA
ch:
	xL = m.G1
	if xL == 0 {
		goto ci
	}
	bX = d
	dB = li
	bY = lj
cj:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(e == 19) != 0 {
		goto ck
	}
	gD = dB
cl:
	yq = m.G1
	if yq == 0 {
		goto cm
	}
	dG = bX
	ls = gD
	gE = bY
	gF = T
	dH = S
	gG = am
	gH = an
	gI = aJ
	dI = ai
	gJ = aj
	gK = ak
	gL = al
cn:
	ys = m.G1
	if ys != 0 {
		goto co
	}
	dJ = c + 96
cp:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(e == 20) != 0 {
		goto cq
	}
cr:
	bq = dG
	lu = dJ
	lv = gE
	dK = gF
	ao = dH
	ap = gG
	lw = gH
	L = gI
	aq = dI
	ar = gJ
	as = gK
	at = gL
bZ:
	yv = m.G1
	if yv == 0 {
		goto cs
	}
	dL = lu
	dM = lv
	U = lw
ct:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(e == 21) != 0 {
		goto cu
	}
	dQ = dL
cv:
	y6 = m.G1
	if y6 == 0 {
		goto cw
	}
	dR = dM
cx:
	y8 = m.G1
	if base.B2i32(y8 == 0)|base.B2i32(e == 22) != 0 {
		goto cy
	}
	aM = dQ
cz:
	zI = m.G1
	if zI == 0 {
		goto cA
	}
	b0 = bq
	aN = dR
	dW = dK
cB:
	zM = m.G1
	if base.B2i32(zM == 0)|base.B2i32(e == 23) != 0 {
		goto cC
	}
	br = dW
cD:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(e == 24) != 0 {
		goto cE
	}
	d0 = b0
cF:
	Am = m.G1
	if base.B2i32(Am == 0)|base.B2i32(e == 25) != 0 {
		goto cG
	}
	g5 = d0
cH:
	AX = m.G1
	if AX == 0 {
		goto cI
	}
	y = g5
	lZ = aM
	l3 = aN
	d3 = br
	d4 = ao
	d5 = ap
	l4 = U
	d6 = L
	d7 = aq
	d8 = ar
	d9 = as
	aO = at
cJ:
	AZ = m.G1
	if AZ == 0 {
		goto cK
	}
	ea = lZ
	av = l3
	aw = l4
cL:
	A1 = m.G1
	if base.B2i32(A1 == 0)|base.B2i32(e == 26) != 0 {
		goto cM
	}
	g6 = ea
cN:
	A4 = m.G1
	if A4 == 0 {
		goto cO
	}
	eb = g6
cP:
	A6 = m.G1
	if A6 == 0 {
		goto cQ
	}
	l7 = eb
	l8 = d3
	l9 = d5
	ec = d7
	ed = d9
cR:
	b1 = l7
	b2 = l8
	ma = d4
	ee = l9
	mb = d6
	mc = d8
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A7 = m.G1
	if A7 == 0 {
		goto cT
	}
	ef = ma
	eg = mb
	b3 = mc
cU:
	Bc = m.G1
	if base.B2i32(Bc == 0)|base.B2i32(e == 27) != 0 {
		goto cV
	}
	g7 = ef
cW:
	Bf = m.G1
	if Bf == 0 {
		goto cX
	}
	mi = b1
	mj = b2
	mk = g7
	ml = ee
	mm = eg
cY:
	g9 = mi
	ei = mj
	ha = mk
	mn = ml
	ej = mm
	b4 = ec
	b5 = b3
	b6 = ed
cZ:
	Bh = m.G1
	if Bh != 0 {
		goto c0
	}
	aP = y + 532
c1:
	Bi = m.G1
	if base.B2i32(Bi == 0)|base.B2i32(e == 28) != 0 {
		goto c2
	}
	hf = g9
c3:
	BQ = m.G1
	if BQ == 0 {
		goto c4
	}
	ek = hf
	b7 = ha
c5:
	BS = m.G1
	if BS == 0 {
		goto c6
	}
	mA = ek
	mB = ei
	el = aw
c7:
	b8 = mA
	mC = av
	b9 = mB
	mD = ej
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BT = m.G1
	if BT == 0 {
		goto c9
	}
	em = mC
	ca = mD
da:
	BX = m.G1
	if base.B2i32(BX == 0)|base.B2i32(e == 29) != 0 {
		goto db
	}
dc:
	B0 = m.G1
	if B0 == 0 {
		goto dd
	}
	mH = b8
	mI = em
	mJ = b9
de:
	mK = mH
	hg = mI
	hh = mJ
	hi = el
	hj = ca
df:
	B1 = m.G1
	if B1 == 0 {
		goto dg
	}
	mL = y
	eo = mK
	aQ = hg
	aR = hh
	aS = b7
	aT = aP
	aU = hi
	aV = hj
	aW = b4
	aX = b5
	aY = b6
	aZ = aO
dh:
	B3 = m.G1
	if B3 == 0 {
		goto di
	}
	cb = mL
dj:
	B5 = m.G1
	if base.B2i32(B5 == 0)|base.B2i32(e == 30) != 0 {
		goto dk
	}
	eq = eo
dl:
	CB = m.G1
	if base.B2i32(CB == 0)|base.B2i32(e == 31) != 0 {
		goto dm
	}
	ew = eq
dn:
	Dg = m.G1
	if Dg == 0 {
		goto do
	}
	cd = cb
dp:
	Di = m.G1
	if base.B2i32(Di == 0)|base.B2i32(e == 32) != 0 {
		goto dq
	}
	ce = ew
dr:
	DS = m.G1
	if base.B2i32(DS == 0)|base.B2i32(e == 33) != 0 {
		goto ds
	}
	eB = cd
dt:
	DV = m.G1
	if base.B2i32(DV == 0)|base.B2i32(e == 34) != 0 {
		goto du
	}
dv:
	eD = eB
	cf = ce
	eE = aQ
	eF = aR
	eG = aS
	eH = aT
	eI = aU
	eJ = aV
	eK = aW
	eL = aX
	eM = aY
	eN = aZ
e:
	Ew = m.G1
	if Ew == 0 {
		goto dw
	}
	ng = eD
	nh = cf
	ni = eE
	hI = eF
	eO = c
	nj = eG
	nk = eH
	nl = eI
	nm = eJ
	nn = eK
	no = eL
	np = eM
	nq = eN
	nr = v
dx:
	Ex = m.G1
	if Ex == 0 {
		goto dy
	}
dz:
	EA = m.G1
	if base.B2i32(EA == 0)|base.B2i32(e == 35) != 0 {
		goto dA
	}
dB:
	EC = m.G1
	if EC == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 56
	nw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(z)))
	ny = *(*int32)(unsafe.Add(a, uint32(z)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	nB = *(*int32)(unsafe.Add(a, uint32(z)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	nD = *(*int32)(unsafe.Add(a, uint32(z)+28))
	nE = *(*int32)(unsafe.Add(a, uint32(z)+32))
	nF = *(*int32)(unsafe.Add(a, uint32(z)+36))
	nG = *(*int32)(unsafe.Add(a, uint32(z)+40))
	nH = *(*int32)(unsafe.Add(a, uint32(z)+44))
	nI = *(*int32)(unsafe.Add(a, uint32(z)+48))
	nJ = *(*int32)(unsafe.Add(a, uint32(z)+52))
	nK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = nx
	cg = nK
	D = ny
	hJ = nB
	hK = nz
	hL = nA
	hM = nC
	hN = nD
	hO = nE
	V = nF
	W = nG
	a0 = nH
	X = nI
	Y = nJ
	goto ae
a:
	ED = m.G2
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = u
	EF = m.G2
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(EF))) = EH + 4
	EI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = t
	EJ = m.G2
	EK = m.G2
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	*(*int32)(unsafe.Add(a, uint32(EJ))) = EL + 56
	m.StepsLeft = b
	return 0
af:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	e = nR
	goto ag
ah:
	nT = m.G0
	hP = nT - 112
	m.G0 = hP
	hQ = d + 520
	nU = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = d + 536
	nV = *(*int32)(unsafe.Add(a, uint32(hR)))
	ch = hQ
	c = hP
	Z = hR
	ci = nU
	N = nV
	O = d + 464
	goto ai
aj:
	hT = 0
	m.StepsLeft = b - 1
	Fn3490(m, cg, O, hT)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		f = d
		g = cg
		h = D
		i = ch
		j = c
		k = Z
		l = ci
		n = N
		o = O
		p = V
		q = W
		r = a0
		s = X
		t = Y
		u = hT
		goto a
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	hU = d + 288
	nZ = *(*int32)(unsafe.Add(a, uint32(hU)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ+16)))
	cj = n0
	ay = hU
	aa = d + 512
	goto am
an:
	hV = 0
	n2 = m.G1
	if n2 == 2 {
		goto dD
	}
	ck = cj
	hX = hV
dE:
	n9 = m.G1
	if n9 != 0 {
		goto dF
	}
	eP = 0
dG:
	oa = m.G1
	ob = m.G1
	if ob == 2 {
		goto dH
	}
	hY = hV
dI:
	if base.B2i32(oa == 0)|base.B2i32(hY == 0) != 0 {
		goto dJ
	}
	eQ = ck
dK:
	ok = m.G1
	if ok == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h5 = 1
	ow = m.G1
	if ow == h5 {
		f = d
		g = cj
		h = D
		i = ay
		j = c
		k = Z
		l = aa
		n = N
		o = O
		p = V
		q = W
		r = a0
		s = X
		t = Y
		u = h5
		goto a
	}
	cl = h4
	goto ao
dM:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = 0
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = ck
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = eP
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 8
	h4 = 0
	goto t
dD:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 8
	n6 = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	n8 = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	ck = n7
	hX = n8
	goto dE
dF:
	eP = hX
	goto dG
dH:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	hY = oh
	goto dI
dJ:
	m.StepsLeft = b - 1
	oi = Fn1945(m, ck)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		goto dM
	}
	eQ = oi
	goto dK
dL:
	hZ = 0
	if hZ < eQ {
		goto dN
	}
	h0 = hZ
dO:
	h1 = h0 & 16777215
	ol = *(*int32)(unsafe.Add(a, _consts[15]))
	if h1 < ol {
		goto dP
	}
	h2 = eP
dQ:
	h4 = h2
	goto t
dN:
	h0 = eQ
	goto dO
dP:
	om = *(*int32)(unsafe.Add(a, uint32(h1*12)+uint32(_consts[16])))
	h2 = om
	goto dQ
ap:
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl
	cm = base.B2i32(cl == 0)
	goto aq
ar:
	if cm != 0 {
		ng = d
		nh = cm
		ni = D
		hI = ay
		eO = c
		nj = Z
		nk = aa
		nl = N
		nm = O
		nn = V
		no = W
		np = a0
		nq = X
		nr = Y
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = N
	cn = base.B2i32(D == 0)
	goto as
at:
	if cn != 0 {
		iP = cn
		eZ = ay
		e0 = Z
		e1 = aa
		iQ = N
		iR = O
		e2 = V
		e3 = W
		e4 = a0
		E = X
		v = Y
		goto aN
	}
	h6 = d + 336
	oA = *(*int32)(unsafe.Add(a, uint32(h6)))
	co = oA
	az = h6
	goto au
av:
	h7 = 0
	oC = m.G1
	if oC == 2 {
		goto dR
	}
	cp = co
	h9 = h7
dS:
	oJ = m.G1
	if oJ == 2 {
		goto dT
	}
	ia = h7
dU:
	oQ = m.G1
	if oQ == 0 {
		goto dV
	}
	eR = h9
dW:
	oS = m.G1
	ib = 0
	if base.B2i32(oS == ib)|base.B2i32(ia == ib) != 0 {
		goto dX
	}
	ic = cp
dY:
	oV = m.G1
	if oV == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	o5 = m.G1
	if o5 == 1 {
		f = d
		g = co
		h = D
		i = ay
		j = c
		k = Z
		l = aa
		n = N
		o = O
		p = V
		q = W
		r = az
		s = X
		t = Y
		u = 2
		goto a
	}
	eS = ie
	goto aw
dR:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 8
	oG = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(oG)))
	oH = *(*int32)(unsafe.Add(a, uint32(h8)))
	oI = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	cp = oH
	h9 = oI
	goto dS
d0:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = 0
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(id))) = cp
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = eR
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 8
	ie = 0
	goto u
dT:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 4
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	ia = oP
	goto dU
dV:
	oR = *(*int32)(unsafe.Add(a, _consts[17]))
	eR = oR
	goto dW
dX:
	m.StepsLeft = b - 1
	oT = Fn1386(m, eR, cp)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto d0
	}
	ic = oT
	goto dY
dZ:
	ie = ic
	goto u
ax:
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	ig = *(*int32)(unsafe.Add(a, uint32(az)))
	cq = base.B2i32(ig == 0)
	eT = ig
	goto ay
az:
	if cq != 0 {
		iD = cq
		iE = ay
		iF = eT
		iG = aa
		iH = N
		iI = O
		iJ = V
		iK = W
		iL = X
		iM = Y
		goto aK
	}
	ih = 0
	ii = 4
	a1 = d + 180
	bs = d + 344
	bt = d + 184
	bu = d + 512
	goto aA
aC:
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	im = o9 + a3
	eV = *(*int32)(unsafe.Add(a, uint32(im-4)))
	if a2 == eU-1 {
		goto d1
	}
	pb = *(*int32)(unsafe.Add(a, uint32(a1)))
	pc = *(*int32)(unsafe.Add(a, uint32(im)))
	io = pb
	ip = pc - eV
d2:
	pd = *(*int32)(unsafe.Add(a, uint32(D)))
	pe = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = io + eV
	a4 = pe
	cr = ip
	a5 = pd
	goto aD
d1:
	pa = *(*int32)(unsafe.Add(a, uint32(bt)))
	in = *(*int32)(unsafe.Add(a, uint32(a1)))
	io = in
	ip = pa - (eV + in)
	goto d2
aE:
	iq = 0
	pg = m.G1
	if pg == 2 {
		goto d3
	}
	ct = bv
	eW = cr
	eX = a4
	ir = iq
d4:
	pp = m.G1
	if pp == 2 {
		goto d5
	}
	is = iq
d6:
	pw = m.G1
	if pw == 0 {
		goto d7
	}
	eY = ir
d8:
	py = m.G1
	it = 0
	if base.B2i32(py == it)|base.B2i32(is == it) != 0 {
		goto d9
	}
	iu = ct
ea:
	pB = m.G1
	if pB == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pL = m.G1
	if pL == 1 {
		f = d
		g = a2
		h = D
		i = a3
		j = c
		k = bv
		l = a4
		n = cr
		o = a1
		p = bs
		q = bt
		r = az
		s = bu
		t = a5
		u = 3
		goto a
	}
	cv = iv
	goto aF
d3:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 16
	pk = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = *(*int32)(unsafe.Add(a, uint32(cs)))
	pm = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	po = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = pl
	eW = pm
	eX = pn
	ir = po
	goto d4
ec:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = 0
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = eY
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 16
	iv = 0
	goto v
d5:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	is = pv
	goto d6
d7:
	px = *(*int32)(unsafe.Add(a, _consts[9]))
	eY = px
	goto d8
d9:
	m.StepsLeft = b - 1
	pz = Fn5236(m, eY, ct, eW, eX)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		goto ec
	}
	iu = pz
	goto ea
eb:
	iv = iu
	goto v
aG:
	m.StepsLeft = b - 1
	pN = Fn1400(m, a5, cv)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		f = d
		g = a2
		h = D
		i = a3
		j = c
		k = bv
		l = a4
		n = cv
		o = a1
		p = bs
		q = bt
		r = az
		s = bu
		t = a5
		u = 4
		goto a
	}
	iw = pN
	goto aH
aI:
	ix = a3 + 4
	cw = a2 + 1
	cx = *(*int32)(unsafe.Add(a, uint32(az)))
	iy = base.B2i32(uint32(cw) < uint32(cx))
	if uint32(cw) < uint32(cx) {
		a2 = cw
		a3 = ix
		eU = cx
		ij = a4
		ik = iy
		il = a5
		goto aB
	}
	iz = cw
	iA = ix
	iB = cx
	iC = iy
	goto aJ
aL:
	iN = d + 516
	*(*int32)(unsafe.Add(a, uint32(iN))) = D
	iO = iN
	goto aM
aO:
	iS = d + 304
	pS = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(d+256)))
	e5 = iT
	cy = base.B2i32(iT == 0)
	ab = pS
	w = iS
	goto aP
aQ:
	if cy != 0 {
		ju = e5
		bf = cy
		bB = eZ
		fC = e0
		bg = e1
		jv = e2
		ad = e3
		ae = e4
		goto bb
	}
	ac = d + 332
	a6 = d + 512
	a7 = d + 364
	goto aR
aT:
	pV = *(*int32)(unsafe.Add(a, uint32(a7)))
	pW = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bw = pW
	bx = pV
	goto aU
aV:
	pY = m.G1
	if pY == 2 {
		goto ed
	}
	iW = 0
ee:
	p5 = m.G1
	if p5 == 0 {
		goto ef
	}
eg:
	p9 = m.G1
	iY = 0
	if base.B2i32(p9 == iY)|base.B2i32(iW == iY) != 0 {
		goto eh
	}
ei:
	qb = m.G1
	if qb == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	qh = m.G1
	if qh == 1 {
		f = d
		g = P
		h = ac
		i = bw
		j = c
		k = bx
		l = e6
		n = ab
		o = w
		p = a6
		q = e7
		r = a7
		s = E
		t = v
		u = 5
		goto a
	}
	aA = fa
	goto aW
ek:
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = 0
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 4
	fa = 0
	goto f
ed:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	iW = p4
	goto ee
ef:
	iX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(uint32(iX) <= uint32(bw)) {
		goto eg
	}
	cz = bw - iX
	p6 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	p7 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	cA = 0
	e8 = p6 - 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(uint32(e8-cA)>>1) + cA
	cC = *(*int32)(unsafe.Add(a, uint32(p7+cB<<2)))
	if cC == cz {
		goto em
	}
	p8 = base.B2i32(uint32(cC) < uint32(cz))
	if uint32(cC) < uint32(cz) {
		goto en
	}
	cD = cA
eo:
	if uint32(cC) < uint32(cz) {
		goto ep
	}
	e9 = cB - 1
eq:
	if uint32(cD) <= uint32(e9) {
		cA = cD
		e8 = e9
		goto el
	}
	fa = cD + bx - 1
	goto f
em:
	fa = bx + cB
	goto f
en:
	cD = cB + 1
	goto eo
ep:
	e9 = e8
	goto eq
eh:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 63, 16850564)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		goto ek
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	qj = *(*int32)(unsafe.Add(a, uint32(P+16)))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(P+21))))
	ql = *(*int32)(unsafe.Add(a, uint32(a6)))
	aB = ql
	cE = qj
	a8 = base.B2i32(qk != 1)
	goto aY
aZ:
	if a8 != 0 {
		fn = cE
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cE
	by = c - -64
	goto a0
a1:
	fb = 0
	qo = m.G1
	if qo == 2 {
		goto er
	}
	bz = by
	iZ = fb
	cF = ab
	cG = aB
	cH = 16807276
	fc = aA
es:
	qz = m.G1
	if qz == 2 {
		goto et
	}
	fd = fb
eu:
	qG = m.G1
	if qG == 0 {
		goto ev
	}
	ba = iZ
	i4 = fb
ew:
	qL = m.G1
	if qL == 0 {
		goto ex
	}
ey:
	qM = m.G1
	i5 = 0
	if base.B2i32(qM == i5)|base.B2i32(fd == i5) != 0 {
		goto ez
	}
	ff = bz
eA:
	qP = m.G1
	if qP == 0 {
		goto eB
	}
	fg = cF
	fh = cG
	fi = cH
eC:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(fd == 1) != 0 {
		goto eD
	}
w:
	rn = m.G1
	if rn == 0 {
		goto eE
	}
x:
	rx = m.G1
	if rx == 1 {
		f = d
		g = P
		h = ac
		i = aA
		j = c
		k = aB
		l = by
		n = ab
		o = w
		p = a6
		q = a8
		r = a7
		s = E
		t = v
		u = 6
		goto a
	}
	goto a2
er:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 24
	qs = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(a9)))
	qu = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	qw = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	qy = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	bz = qx
	iZ = qy
	cF = qu
	cG = qt
	cH = qw
	fc = qv
	goto es
y:
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = jd
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 4
	rt = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = jb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ja
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = jc
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = i9
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = ba
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 24
	goto x
et:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 4
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	fd = qF
	goto eu
ev:
	qH = m.G0
	i0 = qH - 16
	m.G0 = i0
	i1 = *(*int32)(unsafe.Add(a, _consts[18]))
	if i1 != 0 {
		fe = i1
		goto z
	}
	i2 = 0
	qI = *(*int32)(unsafe.Add(a, _consts[4]))
	i3 = *(*int32)(unsafe.Add(a, uint32(qI+28)))
	if i3 == i2 {
		fe = i2
		goto z
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(i3+12)))
	fe = qJ
z:
	qK = *(*int32)(unsafe.Add(a, uint32(fe+196)))
	ba = i0
	i4 = base.B2i32(qK&-3 == 0)
	goto ew
ex:
	if i4 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = bz
	goto ey
ez:
	m.StepsLeft = b - 1
	qN = Fn2318(m, cG, cF, fc, cH, bz)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		i9 = bz
		ja = cF
		jb = cG
		jc = cH
		jd = 0
		goto y
	}
	ff = qN
	goto eA
eB:
	qQ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ff
	qR = *(*int32)(unsafe.Add(a, _consts[20]))
	fg = ba + 12
	fh = qR
	fi = qQ
	goto eC
eD:
	qT = m.G1
	if qT == 2 {
		goto eF
	}
	fj = fi
	fk = fh
	fl = 1
	fm = fg
eG:
	q2 = m.G1
	q3 = m.G1
	if q3 == 2 {
		goto eH
	}
	i6 = 0
eI:
	if base.B2i32(q2 == 0)|base.B2i32(i6 == 0) != 0 {
		goto eJ
	}
eK:
	rc = m.G1
	if rc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i8 = 1
	rm = m.G1
	if rm == i8 {
		i9 = ff
		ja = fg
		jb = fh
		jc = fi
		jd = i8
		goto y
	}
	goto w
eF:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 16
	qX = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(cI)))
	qZ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	fj = qY
	fk = qZ
	fl = q0
	fm = q1
	goto eG
eL:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fj
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = fm
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 16
	goto A
eH:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 4
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	i6 = q9
	goto eI
eJ:
	i7 = 1
	m.StepsLeft = b - 1
	ra = Fn6194(m, fj, fk, fl, fm, i7)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == i7 {
		goto eL
	}
	goto eK
eE:
	m.G0 = ba + 16
	goto x
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fn
	cK = c + 80
	goto a6
a7:
	fo = 0
	rB = m.G1
	if rB == 2 {
		goto eM
	}
	bA = cK
	je = fo
	cL = ab
	cM = aB
	cN = 16807276
	fp = aA
eN:
	rM = m.G1
	if rM == 2 {
		goto eO
	}
	fq = fo
eP:
	rT = m.G1
	if rT == 0 {
		goto eQ
	}
	bd = je
	jj = fo
eR:
	rY = m.G1
	if rY == 0 {
		goto eS
	}
eT:
	rZ = m.G1
	jk = 0
	if base.B2i32(rZ == jk)|base.B2i32(fq == jk) != 0 {
		goto eU
	}
	fs = bA
eV:
	r2 = m.G1
	if r2 == 0 {
		goto eW
	}
	ft = cL
	fu = cM
	fv = cN
eX:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(fq == 1) != 0 {
		goto eY
	}
B:
	sA = m.G1
	if sA == 0 {
		goto eZ
	}
C:
	sK = m.G1
	if sK == 1 {
		f = d
		g = P
		h = ac
		i = aA
		j = c
		k = aB
		l = cK
		n = ab
		o = w
		p = a6
		q = a8
		r = a7
		s = E
		t = v
		u = 7
		goto a
	}
	goto a8
eM:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 24
	rF = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = *(*int32)(unsafe.Add(a, uint32(bc)))
	rH = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	rK = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	bA = rK
	je = rL
	cL = rH
	cM = rG
	cN = rJ
	fp = rI
	goto eN
D:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = js
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(be))) = jq
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = jp
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = jr
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = jo
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = bd
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 24
	goto C
eO:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	fq = rS
	goto eP
eQ:
	rU = m.G0
	jf = rU - 16
	m.G0 = jf
	jg = *(*int32)(unsafe.Add(a, _consts[18]))
	if jg != 0 {
		fr = jg
		goto E
	}
	jh = 0
	rV = *(*int32)(unsafe.Add(a, _consts[4]))
	ji = *(*int32)(unsafe.Add(a, uint32(rV+28)))
	if ji == jh {
		fr = jh
		goto E
	}
	rW = *(*int32)(unsafe.Add(a, uint32(ji+12)))
	fr = rW
E:
	rX = *(*int32)(unsafe.Add(a, uint32(fr+196)))
	bd = jf
	jj = base.B2i32(rX == 2)
	goto eR
eS:
	if jj != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bA
	goto eT
eU:
	m.StepsLeft = b - 1
	r0 = Fn2318(m, cM, cL, fp, cN, bA)
	a = m.M
	b = m.StepsLeft
	r1 = m.G1
	if r1 == 1 {
		jo = bA
		jp = cL
		jq = cM
		jr = cN
		js = 0
		goto D
	}
	fs = r0
	goto eV
eW:
	r3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = fs
	r4 = *(*int32)(unsafe.Add(a, _consts[20]))
	ft = bd + 12
	fu = r4
	fv = r3
	goto eX
eY:
	r6 = m.G1
	if r6 == 2 {
		goto e0
	}
	fw = fv
	fx = fu
	fy = 1
	fz = ft
e1:
	sf = m.G1
	sg = m.G1
	if sg == 2 {
		goto e2
	}
	jl = 0
e3:
	if base.B2i32(sf == 0)|base.B2i32(jl == 0) != 0 {
		goto e4
	}
e5:
	sp = m.G1
	if sp == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jn = 1
	sz = m.G1
	if sz == jn {
		jo = fs
		jp = ft
		jq = fu
		jr = fv
		js = jn
		goto D
	}
	goto B
e0:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 16
	sa = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(cO)))
	sc = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	se = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	fw = sb
	fx = sc
	fy = sd
	fz = se
	goto e1
e6:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 4
	sv = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fw
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fz
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 16
	goto F
e2:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 4
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	jl = sm
	goto e3
e4:
	jm = 1
	m.StepsLeft = b - 1
	sn = Fn6194(m, fw, fx, fy, fz, jm)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == jm {
		goto e6
	}
	goto e5
eZ:
	m.G0 = bd + 16
	goto C
a9:
	fB = *(*int32)(unsafe.Add(a, uint32(P)))
	if fB != 0 {
		P = fB
		iU = aA
		iV = aB
		e6 = fA
		e7 = a8
		goto aS
	}
	jt = fB
	goto ba
bc:
	jw = d + 264
	sN = *(*int32)(unsafe.Add(a, uint32(jw)))
	cQ = base.B2i32(sN == 0)
	F = jw
	goto bd
be:
	if cQ != 0 {
		y = d
		lZ = cQ
		l3 = bf
		d3 = bB
		d4 = fC
		d5 = bg
		l4 = ab
		d6 = w
		d7 = F
		d8 = ad
		d9 = ae
		aO = E
		goto cJ
	}
	jx = d + 268
	sP = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jy
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	fD = jx
	bC = jy
	x = sP
	goto bf
bg:
	cR = 0
	sR = m.G1
	if sR == 2 {
		goto e7
	}
	jz = cR
e8:
	sY = m.G1
	if sY == 2 {
		goto e9
	}
	jA = cR
fa:
	s5 = m.G1
	if s5 == 0 {
		goto fb
	}
	fE = jz
	jC = cR
	jD = cR
fc:
	s7 = m.G1
	if s7 == 0 {
		goto fd
	}
	cS = fE
fe:
	tc = m.G1
	jF = 0
	if base.B2i32(tc == jF)|base.B2i32(jA == jF) != 0 {
		goto ff
	}
	jG = cS
fg:
	jH = jG
fh:
	tf = m.G1
	if tf == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tq = m.G1
	if tq == 1 {
		f = d
		g = fD
		h = bf
		i = bB
		j = c
		k = bC
		l = bg
		n = x
		o = w
		p = F
		q = ad
		r = ae
		s = E
		t = v
		u = 8
		goto a
	}
	fF = jJ
	goto bh
e7:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	jz = sX
	goto e8
fj:
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = 0
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	jI = 4
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + jI
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = cS
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + jI
	jJ = 0
	goto G
e9:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	jA = s4
	goto fa
fb:
	m.StepsLeft = b - 1
	s6 = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	jB = *(*int32)(unsafe.Add(a, _consts[21]))
	fE = 0
	jC = jB
	jD = base.B2i32(s6 == jB)
	goto fc
fd:
	if jD == 0 {
		goto fk
	}
fl:
	ta = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	tb = Fn7256(m, ta)
	a = m.M
	b = m.StepsLeft
	cS = tb
	goto fe
fk:
	jE = 8
	s8 = *(*int32)(unsafe.Add(a, uint32(jC+jE)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8+jE)))
	if 0 <= s9 {
		jH = fE
		goto fh
	}
	goto fl
ff:
	m.StepsLeft = b - 1
	td = Fn7172(m, cS)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		goto fj
	}
	jG = td
	goto fg
fi:
	jJ = jH
	goto G
bi:
	bD = fF
	goto bj
bk:
	jK = tr
	goto bl
bm:
	bE = 0
	tu = m.G1
	if tu == 2 {
		goto fm
	}
	aC = 16885948
fn:
	tB = m.G1
	tC = m.G1
	if tC == 2 {
		goto fo
	}
	jL = bE
fp:
	if base.B2i32(tB == 0)|base.B2i32(jL == 0) != 0 {
		goto fq
	}
fr:
	tK = m.G1
	if tK == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	tY = m.G1
	if tY == 1 {
		f = d
		g = bD
		h = bf
		i = bB
		j = c
		k = bC
		l = bg
		n = x
		o = w
		p = F
		q = ad
		r = ae
		s = E
		t = v
		u = 9
		goto a
	}
	bG = fK
	goto bn
fm:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx - 4
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	aC = tA
	goto fn
ft:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = 0
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	jQ = 4
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + jQ
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = aC
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX + jQ
	fK = 0
	goto g
fo:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	jL = tI
	goto fp
fq:
	m.StepsLeft = b - 1
	Fn7169(m)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		goto ft
	}
	goto fr
fs:
	m.StepsLeft = b - 1
	jM = Fn7287(m, aC, 61)
	a = m.M
	b = m.StepsLeft
	if aC == jM {
		goto fu
	}
	fG = jM - aC
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(fG+aC))))
	if tL != 0 {
		bF = bE
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, _consts[23]))
	if fH == 0 {
		bF = bE
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(fH)))
	if jN == 0 {
		bF = bE
		goto b
	}
	fI = jN
	fJ = fH + 4
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	tM = Fn7295(m, aC, fI, fG)
	a = m.M
	b = m.StepsLeft
	if tM == 0 {
		goto fw
	}
fx:
	jP = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if jP != 0 {
		fI = jP
		fJ = fJ + 4
		goto fv
	}
	bF = bE
b:
	fK = bF
	goto g
fu:
	fK = 0
	goto g
fy:
	bF = jO + 1
	goto b
fw:
	jO = fI + fG
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	if tN == 61 {
		goto fy
	}
	goto fx
bo:
	if bG == 0 {
		goto fz
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if jR != 0 {
		goto fA
	}
	jS = 2
fB:
	jT = jR
	jU = jS
	goto bp
fz:
	fL = bG
	Q = 2
	goto r
fA:
	jS = 1
	goto fB
bq:
	cT = base.B2i32(x == 0)
	fM = 1
	goto br
bs:
	if cT != 0 {
		j0 = cT
		j1 = bf
		bj = fM
		j2 = bg
		goto bD
	}
	jV = x
	jW = 1
	goto bt
bv:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(af+21))))
	bi = t3
	goto bw
bx:
	switch bi {
	case 0:
	case 1:
		K = af
		kS = bi
		kT = bh
		S = Q
		kU = bH
		ai = F
		aj = ad
		ak = ae
		al = E
		goto b0
	case 2:
		mL = d
		eo = af
		aQ = bi
		aR = bh
		aS = Q
		aT = bH
		aU = x
		aV = w
		aW = F
		aX = ad
		aY = ae
		aZ = E
		goto dh
	default:
		cX = bi
		cY = bh
		cZ = bH
		goto s
	}
	cU = bh & 1
	cV = 0
	t5 = base.B2i32(cU == cV)
	if cU == cV {
		cX = t5
		cY = cV
		cZ = cU
		goto s
	}
	cW = af + 4
	fN = cV
	fO = cU
	goto by
bz:
	m.StepsLeft = b - 1
	t7 = Fn3533(m, d, cW)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		f = d
		g = af
		h = cW
		i = fN
		j = c
		k = Q
		l = fO
		n = x
		o = w
		p = F
		q = ad
		r = ae
		s = E
		t = v
		u = 10
		goto a
	}
	jY = t7
	goto bA
bB:
	fP = *(*int32)(unsafe.Add(a, uint32(af)))
	if fP != 0 {
		af = fP
		jX = cX
		bh = cY
		bH = cZ
		goto bu
	}
	jZ = fP
	goto bC
bE:
	ub = *(*int32)(unsafe.Add(a, uint32(w+4)))
	uc = *(*int32)(unsafe.Add(a, uint32(w)))
	ud = *(*int32)(unsafe.Add(a, uint32(x+4)))
	j3 = d + 364
	ue = *(*int32)(unsafe.Add(a, uint32(j3)))
	c0 = ub
	A = d + 332
	c1 = uc
	bI = ud
	R = j3
	bJ = ue
	goto bF
bG:
	ug = m.G1
	if ug == 2 {
		goto fC
	}
	j4 = 0
fD:
	un = m.G1
	if un == 0 {
		goto fE
	}
fF:
	ur = m.G1
	j6 = 0
	if base.B2i32(ur == j6)|base.B2i32(j4 == j6) != 0 {
		goto fG
	}
fH:
	ut = m.G1
	if ut == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	uz = m.G1
	if uz == 1 {
		f = d
		g = c0
		h = A
		i = bj
		j = c
		k = Q
		l = c1
		n = x
		o = w
		p = F
		q = bI
		r = R
		s = bJ
		t = v
		u = 11
		goto a
	}
	ag = fS
	goto bH
fJ:
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = 0
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 4
	fS = 0
	goto h
fC:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 4
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	j4 = um
	goto fD
fE:
	j5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(uint32(j5) <= uint32(bI)) {
		goto fF
	}
	c2 = bI - j5
	uo = *(*int32)(unsafe.Add(a, uint32(A+4)))
	up = *(*int32)(unsafe.Add(a, uint32(A+12)))
	c3 = 0
	fQ = uo - 1
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(uint32(fQ-c3)>>1) + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(up+c4<<2)))
	if c5 == c2 {
		goto fL
	}
	uq = base.B2i32(uint32(c5) < uint32(c2))
	if uint32(c5) < uint32(c2) {
		goto fM
	}
	c6 = c3
fN:
	if uint32(c5) < uint32(c2) {
		goto fO
	}
	fR = c4 - 1
fP:
	if uint32(c6) <= uint32(fR) {
		c3 = c6
		fQ = fR
		goto fK
	}
	fS = c6 + bJ - 1
	goto h
fL:
	fS = bJ + c4
	goto h
fM:
	c6 = c4 + 1
	goto fN
fO:
	fR = fQ
	goto fP
fG:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 63, 16850564)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		goto fJ
	}
	goto fH
fI:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	j7 = *(*int32)(unsafe.Add(a, uint32(d+264)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c0
	if 1 < uint32(j7) {
		goto fQ
	}
	j8 = 16957783
fR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j8
	c7 = c + 96
	bK = c + 32
	aD = j7
	goto bJ
fQ:
	j8 = 16807854
	goto fR
bK:
	bL = 0
	uC = m.G1
	if uC == 2 {
		goto fS
	}
	G = c7
	c8 = 16948736
	bk = bK
	j9 = bL
	fT = bL
	ka = bL
	fU = bL
fT:
	uO = m.G1
	if uO == 2 {
		goto fU
	}
	fV = bL
fV:
	uV = m.G1
	if uV == 0 {
		goto fW
	}
	fX = j9
	c9 = ka
fX:
	uW = m.G1
	kc = 0
	if base.B2i32(uW == kc)|base.B2i32(fV == kc) != 0 {
		goto fY
	}
	da = fX
fZ:
	uZ = m.G1
	if uZ != 0 {
		goto f0
	}
	fZ = base.B2i32(da < 0)
f1:
	u0 = m.G1
	if u0 == 0 {
		goto f2
	}
	f1 = da
	kk = fZ
	f2 = fU
f3:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(fV == 1) != 0 {
		goto f4
	}
f5:
	u6 = m.G1
	if u6 == 0 {
		goto f6
	}
i:
	u8 = m.G1
	if u8 == 0 {
		goto f7
	}
H:
	vi = m.G1
	if vi == 1 {
		f = d
		g = c7
		h = A
		i = bj
		j = c
		k = Q
		l = bK
		n = x
		o = w
		p = F
		q = aD
		r = R
		s = ag
		t = v
		u = 12
		goto a
	}
	goto bL
fS:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 28
	uG = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(uG)))
	uH = *(*int32)(unsafe.Add(a, uint32(aE)))
	uI = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	uL = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	uM = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	uN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	G = uH
	c8 = uN
	bk = uI
	j9 = uJ
	fT = uK
	ka = uL
	fU = uM
	goto fT
I:
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(va))) = kp
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 4
	ve = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = kn
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = c9
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = ko
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh + 28
	goto H
fU:
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR - 4
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	fV = uU
	goto fV
fW:
	kb = m.G0
	fW = kb - 16
	m.G0 = fW
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = bk
	fX = kb
	c9 = fW
	goto fX
fY:
	fY = 0
	m.StepsLeft = b - 1
	uX = Fn7271(m, fY, fY, c8, bk)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		km = fX
		kn = fT
		ko = fU
		kp = fY
		goto I
	}
	da = uX
	goto fZ
f0:
	fZ = fT
	goto f1
f2:
	if fZ != 0 {
		goto i
	}
	kd = *(*int32)(unsafe.Add(a, uint32(G)))
	ke = da + 1
	bM = kd + ke
	f0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if uint32(f0) < uint32(bM) {
		goto f8
	}
f9:
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = bk
	u2 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	f1 = kd + u2
	kk = bM
	f2 = ke
	goto f3
f8:
	if f0 == 0 {
		goto ga
	}
	db = f0
gb:
	if uint32(db) < uint32(bM) {
		goto gc
	}
	kh = db
gd:
	ki = G + 8
	u1 = *(*int32)(unsafe.Add(a, uint32(ki)))
	m.StepsLeft = b - 1
	kj = Fn7303(m, u1, kh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
	if kj == 0 {
		goto i
	}
	goto f9
ga:
	kf = 1
	*(*int32)(unsafe.Add(a, uint32(G+4))) = kf
	db = kf
	goto gb
gc:
	kg = db
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = kg << 1
	if uint32(dc) < uint32(bM) {
		kg = dc
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = dc
	kh = dc
	goto gd
f4:
	m.StepsLeft = b - 1
	u4 = Fn7271(m, f1, f2, c8, bk)
	a = m.M
	b = m.StepsLeft
	kl = 1
	u5 = m.G1
	if u5 == kl {
		km = f1
		kn = kk
		ko = f2
		kp = kl
		goto I
	}
	goto f5
f6:
	u7 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = u7 - 1
	goto i
f7:
	m.G0 = c9 + 16
	goto H
bM:
	kq = bj & 1
	if kq != 0 {
		dG = d
		ls = kq
		gE = A
		gF = bj
		dH = Q
		gG = bK
		gH = x
		gI = w
		dI = F
		gJ = aD
		gK = R
		gL = ag
		goto cn
	}
	kr = x
	goto bN
bP:
	if ah != x {
		goto gf
	}
gg:
	vl = *(*int32)(unsafe.Add(a, uint32(w+4)))
	vm = *(*int32)(unsafe.Add(a, uint32(w)))
	vn = *(*int32)(unsafe.Add(a, uint32(R)))
	vo = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	dd = vl
	bN = vo
	aG = vm
	bO = vn
	goto bQ
gf:
	m.StepsLeft = b - 1
	Fn6793(m, c+96, 10)
	a = m.M
	b = m.StepsLeft
	goto gg
bR:
	vq = m.G1
	if vq == 2 {
		goto gh
	}
	kw = 0
gi:
	vx = m.G1
	if vx == 0 {
		goto gj
	}
gk:
	vB = m.G1
	ky = 0
	if base.B2i32(vB == ky)|base.B2i32(kw == ky) != 0 {
		goto gl
	}
gm:
	vD = m.G1
	if vD == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	vJ = m.G1
	if vJ == 1 {
		f = d
		g = ah
		h = A
		i = dd
		j = c
		k = bN
		l = aG
		n = x
		o = w
		p = bO
		q = aD
		r = R
		s = ag
		t = v
		u = 13
		goto a
	}
	f6 = f5
	goto bS
gp:
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = 0
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + 4
	f5 = 0
	goto j
gh:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 4
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	kw = vw
	goto gi
gj:
	kx = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(uint32(kx) <= uint32(bN)) {
		goto gk
	}
	de = bN - kx
	vy = *(*int32)(unsafe.Add(a, uint32(A+4)))
	vz = *(*int32)(unsafe.Add(a, uint32(A+12)))
	df = 0
	f3 = vy - 1
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(uint32(f3-df)>>1) + df
	dh = *(*int32)(unsafe.Add(a, uint32(vz+dg<<2)))
	if dh == de {
		goto gr
	}
	vA = base.B2i32(uint32(dh) < uint32(de))
	if uint32(dh) < uint32(de) {
		goto gs
	}
	di = df
gt:
	if uint32(dh) < uint32(de) {
		goto gu
	}
	f4 = dg - 1
gv:
	if uint32(di) <= uint32(f4) {
		df = di
		f3 = f4
		goto gq
	}
	f5 = di + bO - 1
	goto j
gr:
	f5 = bO + dg
	goto j
gs:
	di = dg + 1
	goto gt
gu:
	f4 = f3
	goto gv
gl:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 63, 16850564)
	a = m.M
	b = m.StepsLeft
	vC = m.G1
	if vC == 1 {
		goto gp
	}
	goto gm
gn:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	kz = 16
	kA = *(*int32)(unsafe.Add(a, uint32(ah+kz)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd
	bl = c + 96
	bm = c + kz
	bP = kA
	goto bU
bV:
	bQ = 0
	vM = m.G1
	if vM == 2 {
		goto gw
	}
	H = bl
	dj = 16805543
	bn = bm
	kB = bQ
	f7 = bQ
	kC = bQ
	f8 = bQ
gx:
	vY = m.G1
	if vY == 2 {
		goto gy
	}
	f9 = bQ
gz:
	v5 = m.G1
	if v5 == 0 {
		goto gA
	}
	gb = kB
	dk = kC
gB:
	v6 = m.G1
	kE = 0
	if base.B2i32(v6 == kE)|base.B2i32(f9 == kE) != 0 {
		goto gC
	}
	dl = gb
gD:
	v9 = m.G1
	if v9 != 0 {
		goto gE
	}
	gd = base.B2i32(dl < 0)
gF:
	wa = m.G1
	if wa == 0 {
		goto gG
	}
	gf = dl
	kM = gd
	gg = f8
gH:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(f9 == 1) != 0 {
		goto gI
	}
gJ:
	wg = m.G1
	if wg == 0 {
		goto gK
	}
k:
	wi = m.G1
	if wi == 0 {
		goto gL
	}
J:
	ws = m.G1
	if ws == 1 {
		f = d
		g = ah
		h = A
		i = bl
		j = c
		k = bm
		l = aG
		n = x
		o = w
		p = bP
		q = aD
		r = R
		s = ag
		t = v
		u = 14
		goto a
	}
	goto bW
gw:
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP - 28
	vQ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vR = *(*int32)(unsafe.Add(a, uint32(aH)))
	vS = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	vU = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	vV = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	vW = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	vX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = vR
	dj = vX
	bn = vS
	kB = vT
	f7 = vU
	kC = vV
	f8 = vW
	goto gx
K:
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = kR
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn + 4
	wo = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = H
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = kO
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = kP
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = kQ
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr + 28
	goto J
gy:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 4
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	f9 = v4
	goto gz
gA:
	kD = m.G0
	ga = kD - 16
	m.G0 = ga
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = bn
	gb = kD
	dk = ga
	goto gB
gC:
	gc = 0
	m.StepsLeft = b - 1
	v7 = Fn7271(m, gc, gc, dj, bn)
	a = m.M
	b = m.StepsLeft
	v8 = m.G1
	if v8 == 1 {
		kO = gb
		kP = f7
		kQ = f8
		kR = gc
		goto K
	}
	dl = v7
	goto gD
gE:
	gd = f7
	goto gF
gG:
	if gd != 0 {
		goto k
	}
	kF = *(*int32)(unsafe.Add(a, uint32(H)))
	kG = dl + 1
	bR = kF + kG
	ge = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if uint32(ge) < uint32(bR) {
		goto gM
	}
gN:
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = bn
	wc = *(*int32)(unsafe.Add(a, uint32(H+8)))
	gf = kF + wc
	kM = bR
	gg = kG
	goto gH
gM:
	if ge == 0 {
		goto gO
	}
	dm = ge
gP:
	if uint32(dm) < uint32(bR) {
		goto gQ
	}
	kJ = dm
gR:
	kK = H + 8
	wb = *(*int32)(unsafe.Add(a, uint32(kK)))
	m.StepsLeft = b - 1
	kL = Fn7303(m, wb, kJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kK))) = kL
	if kL == 0 {
		goto k
	}
	goto gN
gO:
	kH = 1
	*(*int32)(unsafe.Add(a, uint32(H+4))) = kH
	dm = kH
	goto gP
gQ:
	kI = dm
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = kI << 1
	if uint32(dn) < uint32(bR) {
		kI = dn
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = dn
	kJ = dn
	goto gR
gI:
	m.StepsLeft = b - 1
	we = Fn7271(m, gf, gg, dj, bn)
	a = m.M
	b = m.StepsLeft
	kN = 1
	wf = m.G1
	if wf == kN {
		kO = gf
		kP = kM
		kQ = gg
		kR = kN
		goto K
	}
	goto gJ
gK:
	wh = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = wh - 1
	goto k
gL:
	m.G0 = dk + 16
	goto J
bX:
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gh != 0 {
		ah = gh
		ks = bl
		kt = bm
		ku = aG
		kv = bP
		goto bO
	}
	gi = gh
	goto bY
b1:
	kV = K + 4
	ww = *(*int32)(unsafe.Add(a, uint32(kV)))
	wx = *(*int32)(unsafe.Add(a, uint32(d+364)))
	bo = d + 332
	T = kV
	bS = wx
	bT = ww
	goto b2
b3:
	wz = m.G1
	if wz == 2 {
		goto gT
	}
	kW = 0
gU:
	wG = m.G1
	if wG == 0 {
		goto gV
	}
gW:
	wK = m.G1
	kY = 0
	if base.B2i32(wK == kY)|base.B2i32(kW == kY) != 0 {
		goto gX
	}
gY:
	wM = m.G1
	if wM == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	wS = m.G1
	if wS == 1 {
		f = d
		g = K
		h = bo
		i = T
		j = c
		k = S
		l = bS
		n = bT
		o = w
		p = ai
		q = aj
		r = ak
		s = al
		t = v
		u = 15
		goto a
	}
	am = gl
	goto b4
g0:
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = 0
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR + 4
	gl = 0
	goto l
gT:
	wA = m.G2
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = wC - 4
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	kW = wF
	goto gU
gV:
	kX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(uint32(kX) <= uint32(bT)) {
		goto gW
	}
	do = bT - kX
	wH = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	wI = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	dp = 0
	gj = wH - 1
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(uint32(gj-dp)>>1) + dp
	dr = *(*int32)(unsafe.Add(a, uint32(wI+dq<<2)))
	if dr == do {
		goto g2
	}
	wJ = base.B2i32(uint32(dr) < uint32(do))
	if uint32(dr) < uint32(do) {
		goto g3
	}
	ds = dp
g4:
	if uint32(dr) < uint32(do) {
		goto g5
	}
	gk = dq - 1
g6:
	if uint32(ds) <= uint32(gk) {
		dp = ds
		gj = gk
		goto g1
	}
	gl = ds + bS - 1
	goto l
g2:
	gl = bS + dq
	goto l
g3:
	ds = dq + 1
	goto g4
g5:
	gk = gj
	goto g6
gX:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 63, 16850564)
	a = m.M
	b = m.StepsLeft
	wL = m.G1
	if wL == 1 {
		goto g0
	}
	goto gY
gZ:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	wU = *(*int32)(unsafe.Add(a, uint32(w+4)))
	wV = *(*int32)(unsafe.Add(a, uint32(w)))
	kZ = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = kZ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = wV
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = wU
	bU = c + 96
	an = c + 48
	aJ = kZ
	goto b6
b7:
	bV = 0
	wX = m.G1
	if wX == 2 {
		goto g7
	}
	I = bU
	dt = 16805543
	bp = an
	k0 = bV
	gm = bV
	k1 = bV
	gn = bV
g8:
	w9 = m.G1
	if w9 == 2 {
		goto g9
	}
	gp = bV
ha:
	xg = m.G1
	if xg == 0 {
		goto hb
	}
	gr = k0
	du = k1
hc:
	xh = m.G1
	k3 = 0
	if base.B2i32(xh == k3)|base.B2i32(gp == k3) != 0 {
		goto hd
	}
	dv = gr
he:
	xk = m.G1
	if xk != 0 {
		goto hf
	}
	gt = base.B2i32(dv < 0)
hg:
	xl = m.G1
	if xl == 0 {
		goto hh
	}
	gv = dv
	lb = gt
	gw = gn
hi:
	xo = m.G1
	if base.B2i32(xo == 0)|base.B2i32(gp == 1) != 0 {
		goto hj
	}
hk:
	xr = m.G1
	if xr == 0 {
		goto hl
	}
m:
	xt = m.G1
	if xt == 0 {
		goto hm
	}
L:
	xD = m.G1
	if xD == 1 {
		f = d
		g = K
		h = bU
		i = T
		j = c
		k = S
		l = am
		n = an
		o = aJ
		p = ai
		q = aj
		r = ak
		s = al
		t = v
		u = 16
		goto a
	}
	goto b8
g7:
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 - 28
	w1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(w1)))
	w2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	w3 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	w4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	w5 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	w6 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	w7 = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	w8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	I = w2
	dt = w8
	bp = w3
	k0 = w4
	gm = w5
	k1 = w6
	gn = w7
	goto g8
M:
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = lg
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy + 4
	xz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ld
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = le
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = lf
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 28
	goto L
g9:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 4
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	gp = xf
	goto ha
hb:
	k2 = m.G0
	gq = k2 - 16
	m.G0 = gq
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = bp
	gr = k2
	du = gq
	goto hc
hd:
	gs = 0
	m.StepsLeft = b - 1
	xi = Fn7271(m, gs, gs, dt, bp)
	a = m.M
	b = m.StepsLeft
	xj = m.G1
	if xj == 1 {
		ld = gr
		le = gm
		lf = gn
		lg = gs
		goto M
	}
	dv = xi
	goto he
hf:
	gt = gm
	goto hg
hh:
	if gt != 0 {
		goto m
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(I)))
	k5 = dv + 1
	bW = k4 + k5
	gu = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(gu) < uint32(bW) {
		goto hn
	}
ho:
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bp
	xn = *(*int32)(unsafe.Add(a, uint32(I+8)))
	gv = k4 + xn
	lb = bW
	gw = k5
	goto hi
hn:
	if gu == 0 {
		goto hp
	}
	dw = gu
hq:
	if uint32(dw) < uint32(bW) {
		goto hr
	}
	k8 = dw
hs:
	k9 = I + 8
	xm = *(*int32)(unsafe.Add(a, uint32(k9)))
	m.StepsLeft = b - 1
	la = Fn7303(m, xm, k8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k9))) = la
	if la == 0 {
		goto m
	}
	goto ho
hp:
	k6 = 1
	*(*int32)(unsafe.Add(a, uint32(I+4))) = k6
	dw = k6
	goto hq
hr:
	k7 = dw
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = k7 << 1
	if uint32(dx) < uint32(bW) {
		k7 = dx
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = dx
	k8 = dx
	goto hs
hj:
	m.StepsLeft = b - 1
	xp = Fn7271(m, gv, gw, dt, bp)
	a = m.M
	b = m.StepsLeft
	lc = 1
	xq = m.G1
	if xq == lc {
		ld = gv
		le = lb
		lf = gw
		lg = lc
		goto M
	}
	goto hk
hl:
	xs = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = xs - 1
	goto m
hm:
	m.G0 = du + 16
	goto L
b9:
	m.StepsLeft = b - 1
	xF = Fn3533(m, d, T)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		f = d
		g = K
		h = bU
		i = T
		j = c
		k = S
		l = am
		n = an
		o = aJ
		p = ai
		q = aj
		r = ak
		s = al
		t = v
		u = 17
		goto a
	}
	gx = xF
	goto ca
cb:
	dy = gx
	goto cc
cd:
	if dy != 0 {
		li = K
		lj = dy
		goto ch
	}
	lh = c + 96
	m.StepsLeft = b - 1
	Fn6793(m, lh, 10)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	dz = c + 84
	dA = lh
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3534(m, d, dz, dA, S, 0)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		f = d
		g = dz
		h = dA
		i = T
		j = c
		k = S
		l = am
		n = an
		o = aJ
		p = ai
		q = aj
		r = ak
		s = al
		t = v
		u = 18
		goto a
	}
	goto cg
ci:
	xM = *(*int32)(unsafe.Add(a, _consts[0]))
	xN = *(*int32)(unsafe.Add(a, uint32(c+104)))
	xO = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bX = xM
	dB = xN
	bY = xO
	goto cj
ck:
	lk = 0
	xQ = m.G1
	if xQ == 2 {
		goto hu
	}
	gy = bX
	dD = dB
	dE = bY
	ll = lk
hv:
	xZ = m.G1
	if xZ == 2 {
		goto hw
	}
	gz = lk
hx:
	x6 = m.G1
	if x6 == 0 {
		goto hy
	}
	bZ = ll
hz:
	x8 = m.G1
	ln = 0
	if base.B2i32(x8 == ln)|base.B2i32(gz == ln) != 0 {
		goto hA
	}
	gA = dD
hB:
	yb = m.G1
	if yb == 0 {
		goto hC
	}
	gB = gA
hD:
	yc = m.G1
	if base.B2i32(yc == 0)|base.B2i32(gz == 1) != 0 {
		goto hE
	}
	lo = dE
hF:
	yf = m.G1
	if yf == 0 {
		goto hG
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	yp = m.G1
	if yp == 1 {
		f = bX
		g = dB
		h = bY
		i = T
		j = c
		k = S
		l = am
		n = an
		o = aJ
		p = ai
		q = aj
		r = ak
		s = al
		t = v
		u = 19
		goto a
	}
	gD = lr
	goto cl
hu:
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT - 16
	xU = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(xU)))
	xV = *(*int32)(unsafe.Add(a, uint32(dC)))
	xW = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	xX = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	xY = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	gy = xV
	dD = xY
	dE = xW
	ll = xX
	goto hv
O:
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = lq
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + 4
	yl = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = gy
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = lp
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = bZ
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo + 16
	lr = 0
	goto N
hw:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 4
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	gz = x5
	goto hx
hy:
	x7 = m.G0
	lm = x7 - 16
	m.G0 = lm
	bZ = lm
	goto hz
hA:
	m.StepsLeft = b - 1
	x9 = Fn5235(m, dD, dE)
	a = m.M
	b = m.StepsLeft
	ya = m.G1
	if ya == 1 {
		lp = dD
		lq = 0
		goto O
	}
	gA = x9
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gA
	gB = bZ + 12
	goto hD
hE:
	gC = 1
	m.StepsLeft = b - 1
	yd = Fn4062(m, gC, gB, gy)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == gC {
		lp = gB
		lq = gC
		goto O
	}
	lo = yd
	goto hF
hG:
	m.G0 = bZ + 16
	lr = lo
	goto N
cm:
	yr = *(*int32)(unsafe.Add(a, uint32(c+104)))
	m.StepsLeft = b - 1
	Fn7301(m, yr)
	a = m.M
	b = m.StepsLeft
	eD = bX
	cf = gD
	eE = bY
	eF = T
	eG = S
	eH = am
	eI = an
	eJ = aJ
	eK = ai
	eL = aj
	eM = ak
	eN = al
	goto e
co:
	dJ = ls
	goto cp
cq:
	lt = 1
	m.StepsLeft = b - 1
	Fn3534(m, dG, dI, dJ, dH, lt)
	a = m.M
	b = m.StepsLeft
	yu = m.G1
	if yu == lt {
		f = dG
		g = dJ
		h = gE
		i = gF
		j = c
		k = dH
		l = gG
		n = gH
		o = gI
		p = dI
		q = gJ
		r = gK
		s = gL
		t = v
		u = 20
		goto a
	}
	goto cr
cs:
	yw = *(*int32)(unsafe.Add(a, uint32(c+104)))
	yx = *(*int32)(unsafe.Add(a, uint32(bq+512)))
	yy = *(*int32)(unsafe.Add(a, uint32(c+96)))
	dL = yw
	dM = yy
	U = yx
	goto ct
cu:
	lx = 0
	yA = m.G1
	if yA == 2 {
		goto hH
	}
	dO = dL
	gM = dM
	gN = U
	ly = lx
hI:
	yJ = m.G1
	if yJ == 2 {
		goto hJ
	}
	lz = lx
hK:
	yQ = m.G1
	if yQ == 0 {
		goto hL
	}
	gO = ly
hM:
	yS = m.G1
	lA = 0
	if base.B2i32(yS == lA)|base.B2i32(lz == lA) != 0 {
		goto hN
	}
	lB = dO
hO:
	yV = m.G1
	if yV == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	y5 = m.G1
	if y5 == 1 {
		f = bq
		g = dL
		h = dM
		i = dK
		j = c
		k = ao
		l = ap
		n = U
		o = L
		p = aq
		q = ar
		r = as
		s = at
		t = v
		u = 21
		goto a
	}
	dQ = lC
	goto cv
hH:
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD - 16
	yE = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(yE)))
	yF = *(*int32)(unsafe.Add(a, uint32(dN)))
	yG = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	yH = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	yI = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = yF
	gM = yG
	gN = yH
	ly = yI
	goto hI
hQ:
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yX))) = 0
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 4
	y1 = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = gO
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 + 16
	lC = 0
	goto P
hJ:
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM - 4
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	lz = yP
	goto hK
hL:
	yR = *(*int32)(unsafe.Add(a, _consts[9]))
	gO = yR
	goto hM
hN:
	m.StepsLeft = b - 1
	yT = Fn5236(m, gO, dO, gM, gN)
	a = m.M
	b = m.StepsLeft
	yU = m.G1
	if yU == 1 {
		goto hQ
	}
	lB = yT
	goto hO
hP:
	lC = lB
	goto P
cw:
	y7 = *(*int32)(unsafe.Add(a, _consts[24]))
	dR = y7
	goto cx
cy:
	lD = 0
	y9 = m.G1
	if y9 == 2 {
		goto hR
	}
	gQ = dR
	gR = dQ
	lE = lD
hS:
	zh = m.G1
	if zh == 2 {
		goto hT
	}
	gS = lD
hU:
	zo = m.G1
	if zo == 0 {
		goto hV
	}
	dT = gR
	dU = lE
hW:
	zq = m.G1
	lF = 0
	if base.B2i32(zq == lF)|base.B2i32(gS == lF) != 0 {
		goto hX
	}
	lG = dT
hY:
	zt = m.G1
	if zt != 0 {
		goto hZ
	}
	dV = dU + 12
h0:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(gS == 1) != 0 {
		goto h1
	}
	lH = dV
h2:
	zx = m.G1
	if zx == 0 {
		goto h3
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	zH = m.G1
	if zH == 1 {
		f = bq
		g = dQ
		h = dR
		i = dK
		j = c
		k = ao
		l = ap
		n = U
		o = L
		p = aq
		q = ar
		r = as
		s = at
		t = v
		u = 22
		goto a
	}
	aM = lK
	goto cz
hR:
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc - 12
	zd = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(zd)))
	ze = *(*int32)(unsafe.Add(a, uint32(gP)))
	zf = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	zg = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	gQ = ze
	gR = zg
	lE = zf
	goto hS
R:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = lJ
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gQ
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(gU)+8)) = dU
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 12
	lK = 0
	goto Q
hT:
	zi = m.G2
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = zk - 4
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	gS = zn
	goto hU
hV:
	zp = m.G0
	dS = zp - 16
	m.G0 = dS
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = gR
	dT = dS + 12
	dU = dS
	goto hW
hX:
	m.StepsLeft = b - 1
	zr = Fn5289(m, dT)
	a = m.M
	b = m.StepsLeft
	zs = m.G1
	if zs == 1 {
		lI = dT
		lJ = 0
		goto R
	}
	lG = zr
	goto hY
hZ:
	dV = lG
	goto h0
h1:
	gT = 1
	m.StepsLeft = b - 1
	zv = Fn4062(m, gT, dV, gQ)
	a = m.M
	b = m.StepsLeft
	zw = m.G1
	if zw == gT {
		lI = dV
		lJ = gT
		goto R
	}
	lH = zv
	goto h2
h3:
	m.G0 = dU + 16
	lK = lH
	goto Q
cA:
	lL = *(*int32)(unsafe.Add(a, uint32(bq+520)))
	if lL == 0 {
		goto h4
	}
	lM = lL
h5:
	zK = *(*int32)(unsafe.Add(a, uint32(L)))
	zL = *(*int32)(unsafe.Add(a, uint32(L+4)))
	b0 = zK
	aN = zL
	dW = lM
	goto cB
h4:
	zJ = *(*int32)(unsafe.Add(a, _consts[25]))
	lM = zJ
	goto h5
cC:
	lN = 0
	zN = m.G1
	if zN == 2 {
		goto h6
	}
	dY = b0
	gV = aN
	gW = dW
	lO = lN
h7:
	zW = m.G1
	if zW == 2 {
		goto h8
	}
	lP = lN
h9:
	z3 = m.G1
	if z3 == 0 {
		goto ia
	}
	gX = lO
ib:
	z5 = m.G1
	lQ = 0
	if base.B2i32(z5 == lQ)|base.B2i32(lP == lQ) != 0 {
		goto ic
	}
	lR = dY
id:
	z8 = m.G1
	if z8 == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Ai = m.G1
	if Ai == 1 {
		f = b0
		g = aM
		h = aN
		i = dW
		j = c
		k = ao
		l = ap
		n = U
		o = L
		p = aq
		q = ar
		r = as
		s = at
		t = v
		u = 23
		goto a
	}
	br = lS
	goto cD
h6:
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ - 16
	zR = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(zR)))
	zS = *(*int32)(unsafe.Add(a, uint32(dX)))
	zT = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	zU = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	zV = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dY = zS
	gV = zT
	gW = zU
	lO = zV
	goto h7
ig:
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = 0
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad + 4
	Ae = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(Ae)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = gX
	Af = m.G2
	Ag = m.G2
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = Ah + 16
	lS = 0
	goto S
h8:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 4
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	lP = z2
	goto h9
ia:
	z4 = *(*int32)(unsafe.Add(a, _consts[9]))
	gX = z4
	goto ib
ic:
	m.StepsLeft = b - 1
	z6 = Fn5236(m, gX, dY, gV, gW)
	a = m.M
	b = m.StepsLeft
	z7 = m.G1
	if z7 == 1 {
		goto ig
	}
	lR = z6
	goto id
ie:
	lS = lR
	goto S
cE:
	m.StepsLeft = b - 1
	Ak = Fn5582(m, 16835802, 5)
	a = m.M
	b = m.StepsLeft
	Al = m.G1
	if Al == 1 {
		f = b0
		g = aM
		h = aN
		i = br
		j = c
		k = ao
		l = ap
		n = U
		o = L
		p = aq
		q = ar
		r = as
		s = at
		t = v
		u = 24
		goto a
	}
	d0 = Ak
	goto cF
cG:
	gY = 0
	An = m.G1
	if An == 2 {
		goto ih
	}
	au = aM
	g0 = d0
	d1 = br
ii:
	Av = m.G1
	if Av == 2 {
		goto ij
	}
	d2 = gY
ik:
	AC = m.G1
	if AC != 0 {
		goto il
	}
	g1 = base.B2i32(au == 0)
im:
	AD = m.G1
	if AD == 0 {
		goto in
	}
	lU = g1
	lV = gY
io:
	AE = m.G1
	if AE == 0 {
		goto ip
	}
iq:
	AF = m.G1
	lW = 0
	if base.B2i32(AF == lW)|base.B2i32(d2 == lW) != 0 {
		goto ir
	}
n:
	AH = m.G1
	if base.B2i32(AH == 0)|base.B2i32(d2 == 1) != 0 {
		goto is
	}
it:
	AJ = m.G1
	if AJ == 0 {
		goto iu
	}
c:
	AK = m.G1
	if base.B2i32(AK == 0)|base.B2i32(d2 == 2) != 0 {
		goto iv
	}
iw:
	AM = m.G1
	if AM == 0 {
		goto ix
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	AW = m.G1
	if AW == 1 {
		f = d0
		g = aM
		h = aN
		i = br
		j = c
		k = ao
		l = ap
		n = U
		o = L
		p = aq
		q = ar
		r = as
		s = at
		t = v
		u = 25
		goto a
	}
	g5 = lY
	goto cH
ih:
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq - 12
	Ar = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(Ar)))
	As = *(*int32)(unsafe.Add(a, uint32(gZ)))
	At = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	Au = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	au = As
	g0 = At
	d1 = Au
	goto ii
o:
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = g3
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR + 4
	AS = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = au
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(g4)+8)) = d1
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV + 12
	lY = 0
	goto T
ij:
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay - 4
	Az = m.G2
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	d2 = AB
	goto ik
il:
	g1 = gY
	goto im
in:
	if g1 != 0 {
		goto c
	}
	if au&3 != 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(au)))
	lT = g2 & 31
	if lT == 27 {
		goto c
	}
	if g2&2048 != 0 {
		goto c
	}
	lU = g2
	lV = base.B2i32(lT != 5)
	goto io
ip:
	if lV != 0 {
		goto n
	}
	if lU&49152 == 0 {
		goto n
	}
	goto iq
ir:
	m.StepsLeft = b - 1
	Fn5257(m, au)
	a = m.M
	b = m.StepsLeft
	AG = m.G1
	if AG == 1 {
		g3 = 0
		goto o
	}
	goto n
is:
	m.StepsLeft = b - 1
	Fn6063(m, au, g0, d1)
	a = m.M
	b = m.StepsLeft
	lX = 1
	AI = m.G1
	if AI == lX {
		g3 = lX
		goto o
	}
	goto it
iu:
	lY = d1
	goto T
iv:
	m.StepsLeft = b - 1
	Fn2415(m, au)
	a = m.M
	b = m.StepsLeft
	AL = m.G1
	if AL == 1 {
		g3 = 2
		goto o
	}
	goto iw
ix:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	AY = *(*int32)(unsafe.Add(a, uint32(c+104)))
	m.StepsLeft = b - 1
	Fn7301(m, AY)
	a = m.M
	b = m.StepsLeft
	eD = g5
	cf = aM
	eE = aN
	eF = br
	eG = ao
	eH = ap
	eI = U
	eJ = L
	eK = aq
	eL = ar
	eM = as
	eN = at
	goto e
cK:
	*(*int32)(unsafe.Add(a, uint32(y+508))) = y
	l5 = y + 324
	A0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	ea = A0
	av = y + 528
	aw = l5
	goto cL
cM:
	m.StepsLeft = b - 1
	A2 = Fn2663(m, ea, 4)
	a = m.M
	b = m.StepsLeft
	A3 = m.G1
	if A3 == 1 {
		f = y
		g = ea
		h = av
		i = d3
		j = c
		k = d4
		l = d5
		n = aw
		o = d6
		p = d7
		q = d8
		r = d9
		s = aO
		t = v
		u = 26
		goto a
	}
	g6 = A2
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(av))) = g6
	A5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	eb = base.B2i32(A5 == 0)
	goto cP
cQ:
	if eb != 0 {
		g9 = eb
		ei = d3
		ha = d4
		mn = d5
		ej = d6
		b4 = d7
		b5 = d8
		b6 = d9
		goto cZ
	}
	l6 = 0
	l7 = l6
	l8 = 4
	l9 = l6
	ec = y + 320
	ed = y + 512
	goto cR
cT:
	A8 = *(*int32)(unsafe.Add(a, uint32(ec)))
	md = b2 + A8
	A9 = *(*int32)(unsafe.Add(a, uint32(md-4)))
	Ba = *(*int32)(unsafe.Add(a, uint32(ed)))
	Bb = *(*int32)(unsafe.Add(a, uint32(md)))
	ef = Bb
	eg = A9
	b3 = Ba
	goto cU
cV:
	m.StepsLeft = b - 1
	Bd = Fn5581(m, eg, ef, b3)
	a = m.M
	b = m.StepsLeft
	Be = m.G1
	if Be == 1 {
		f = y
		g = b1
		h = av
		i = b2
		j = c
		k = ef
		l = ee
		n = aw
		o = eg
		p = ec
		q = b3
		r = ed
		s = aO
		t = v
		u = 27
		goto a
	}
	g7 = Bd
	goto cW
cX:
	Bg = *(*int32)(unsafe.Add(a, uint32(av)))
	g8 = Bg + b1
	*(*int32)(unsafe.Add(a, uint32(g8))) = g7
	me = b2 + 8
	mf = b1 + 4
	eh = ee + 1
	mg = *(*int32)(unsafe.Add(a, uint32(aw)))
	mh = base.B2i32(uint32(eh) < uint32(mg))
	if uint32(eh) < uint32(mg) {
		b1 = mf
		b2 = me
		ma = mh
		ee = eh
		mb = g8
		mc = b3
		goto cS
	}
	mi = mf
	mj = me
	mk = mh
	ml = eh
	mm = g8
	goto cY
c0:
	aP = mn
	goto c1
c2:
	hb = 0
	Bj = m.G1
	if Bj == 2 {
		goto iy
	}
	hc = hb
	hd = hb
iz:
	Bq = m.G1
	if Bq == 2 {
		goto iA
	}
	he = hb
iB:
	Bx = m.G1
	mp = 0
	if base.B2i32(Bx == mp)|base.B2i32(he == mp) != 0 {
		goto iC
	}
	J = hc
iD:
	BA = m.G1
	if BA == 0 {
		goto iE
	}
iF:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(he == 1) != 0 {
		goto iG
	}
	ms = hd
iH:
	BF = m.G1
	if BF == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	BP = m.G1
	if BP == 1 {
		f = y
		g = g9
		h = av
		i = ei
		j = c
		k = ha
		l = aP
		n = aw
		o = ej
		p = b4
		q = b5
		r = b6
		s = aO
		t = v
		u = 28
		goto a
	}
	hf = mx
	goto c3
iy:
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm - 8
	Bn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bo = *(*int32)(unsafe.Add(a, uint32(mo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	hc = Bo
	hd = Bp
	goto iz
V:
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = mv
	BI = m.G2
	BJ = m.G2
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = BK + 4
	BL = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = mu
	*(*int32)(unsafe.Add(a, uint32(mw)+4)) = hd
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO + 8
	mx = 0
	goto U
iA:
	Br = m.G2
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bt - 4
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	he = Bw
	goto iB
iC:
	m.StepsLeft = b - 1
	By = Fn2731(m, 32)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		mu = hc
		mv = 0
		goto V
	}
	J = By
	goto iD
iE:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = mq
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(mq)
	BB = 770
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(BB)
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 17935616
	goto iF
iG:
	m.StepsLeft = b - 1
	BD = Fn2731(m, 48)
	a = m.M
	b = m.StepsLeft
	mr = 1
	BE = m.G1
	if BE == mr {
		mu = J
		mv = mr
		goto V
	}
	ms = BD
	goto iH
iI:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = mt
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = ms
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = mt
	mx = J
	goto U
c4:
	*(*int32)(unsafe.Add(a, uint32(aP))) = hf
	my = y + 496
	BR = *(*int32)(unsafe.Add(a, uint32(my)))
	ek = base.B2i32(BR == 0)
	b7 = my
	goto c5
c6:
	if ek != 0 {
		mK = ek
		hg = av
		hh = ei
		hi = aw
		hj = ej
		goto df
	}
	mz = 0
	mA = mz
	mB = mz
	el = y + 504
	goto c7
c9:
	BU = *(*int32)(unsafe.Add(a, uint32(el)))
	BV = *(*int32)(unsafe.Add(a, uint32(BU+b8)))
	BW = *(*int32)(unsafe.Add(a, uint32(aP)))
	em = BW
	ca = BV
	goto da
db:
	m.StepsLeft = b - 1
	BY = Fn5185(m, em, ca, b9)
	a = m.M
	b = m.StepsLeft
	BZ = m.G1
	if BZ == 1 {
		f = y
		g = b8
		h = em
		i = b9
		j = c
		k = b7
		l = aP
		n = el
		o = ca
		p = b4
		q = b5
		r = b6
		s = aO
		t = v
		u = 29
		goto a
	}
	goto dc
dd:
	mE = b8 + 4
	en = b9 + 1
	mF = *(*int32)(unsafe.Add(a, uint32(b7)))
	mG = base.B2i32(uint32(en) < uint32(mF))
	if uint32(en) < uint32(mF) {
		b8 = mE
		mC = mG
		b9 = en
		mD = ca
		goto c8
	}
	mH = mE
	mI = mG
	mJ = en
	goto de
dg:
	B2 = 1
	*(*uint8)(unsafe.Add(a, uint32(y+544))) = uint8(B2)
	eD = y
	cf = 2
	eE = hg
	eF = hh
	eG = b7
	eH = aP
	eI = hi
	eJ = hj
	eK = b4
	eL = b5
	eM = b6
	eN = aO
	goto e
di:
	B4 = *(*int32)(unsafe.Add(a, uint32(eo+16)))
	cb = B4
	goto dj
dk:
	hk = 0
	B6 = m.G1
	if B6 == 2 {
		goto iJ
	}
	hl = hk
	mN = hk
iK:
	Cd = m.G1
	if Cd != 0 {
		goto iL
	}
	ep = 0
iM:
	Ce = m.G1
	Cf = m.G1
	if Cf == 2 {
		goto iN
	}
	mO = hk
iO:
	if base.B2i32(Ce == 0)|base.B2i32(mO == 0) != 0 {
		goto iP
	}
	hm = hl
iQ:
	Co = m.G1
	if Co == 0 {
		goto iR
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	CA = m.G1
	if CA == 1 {
		f = cb
		g = eo
		h = aQ
		i = aR
		j = c
		k = aS
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = v
		u = 30
		goto a
	}
	eq = mR
	goto dl
iS:
	Cr = m.G2
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = 0
	Ct = m.G2
	Cu = m.G2
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	*(*int32)(unsafe.Add(a, uint32(Ct))) = Cv + 4
	Cw = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = hl
	*(*int32)(unsafe.Add(a, uint32(mQ)+4)) = ep
	Cx = m.G2
	Cy = m.G2
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = Cz + 8
	mR = 0
	goto W
iJ:
	B7 = m.G2
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = B9 - 8
	Ca = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cb = *(*int32)(unsafe.Add(a, uint32(mM)))
	Cc = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	hl = Cb
	mN = Cc
	goto iK
iL:
	ep = mN
	goto iM
iN:
	Cg = m.G2
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ci - 4
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	mO = Cl
	goto iO
iP:
	m.StepsLeft = b - 1
	Cm = Fn1987(m)
	a = m.M
	b = m.StepsLeft
	Cn = m.G1
	if Cn == 1 {
		goto iS
	}
	hm = Cm
	goto iQ
iR:
	if hm < 0 {
		hn = ep
		goto X
	}
	mP = hm & 16777215
	Cp = *(*int32)(unsafe.Add(a, _consts[15]))
	if Cp <= mP {
		hn = ep
		goto X
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(mP*12)+uint32(_consts[16])))
	hn = Cq
X:
	mR = hn
	goto W
dm:
	ho = 0
	CC = m.G1
	if CC == 2 {
		goto iT
	}
	hp = cb
	es = eq
	hq = ho
	mS = ho
iU:
	CL = m.G1
	if CL == 2 {
		goto iV
	}
	hr = ho
iW:
	CS = m.G1
	if CS == 0 {
		goto iX
	}
	et = mS
iY:
	CU = m.G1
	if CU == 0 {
		goto iZ
	}
	eu = hp
i0:
	CW = m.G1
	mT = 0
	if base.B2i32(CW == mT)|base.B2i32(hr == mT) != 0 {
		goto i1
	}
i2:
	CY = m.G1
	if CY == 0 {
		goto i3
	}
	cc = eu
i4:
	CZ = m.G1
	if CZ == 0 {
		goto i5
	}
	hs = hq
	ht = et
i6:
	C2 = m.G1
	if base.B2i32(C2 == 0)|base.B2i32(hr == 1) != 0 {
		goto i7
	}
	mW = cc
i8:
	C5 = m.G1
	if C5 == 0 {
		goto i9
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Df = m.G1
	if Df == 1 {
		f = cb
		g = eq
		h = aQ
		i = aR
		j = c
		k = aS
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = v
		u = 31
		goto a
	}
	ew = m1
	goto dn
iT:
	CD = m.G2
	CE = m.G2
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(CD))) = CF - 16
	CG = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(CG)))
	CH = *(*int32)(unsafe.Add(a, uint32(er)))
	CI = *(*int32)(unsafe.Add(a, uint32(er)+4))
	CJ = *(*int32)(unsafe.Add(a, uint32(er)+8))
	CK = *(*int32)(unsafe.Add(a, uint32(er)+12))
	hp = CH
	es = CI
	hq = CK
	mS = CJ
	goto iU
Z:
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C7))) = m0
	C8 = m.G2
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = Da + 4
	Db = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(Db)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = mX
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = mZ
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = mY
	Dc = m.G2
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	*(*int32)(unsafe.Add(a, uint32(Dc))) = De + 16
	m1 = 0
	goto Y
iV:
	CM = m.G2
	CN = m.G2
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = CO - 4
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	hr = CR
	goto iW
iX:
	CT = *(*int32)(unsafe.Add(a, uint32(es+12)))
	et = base.B2i32(CT == 1)
	goto iY
iZ:
	if et != 0 {
		cc = hp
		goto i4
	}
	CV = *(*int32)(unsafe.Add(a, _consts[0]))
	eu = CV
	goto i0
i1:
	mU = 0
	m.StepsLeft = b - 1
	Fn2311(m, eu, 16826640, mU)
	a = m.M
	b = m.StepsLeft
	CX = m.G1
	if CX == 1 {
		mX = eu
		mY = hq
		mZ = et
		m0 = mU
		goto Z
	}
	goto i2
i3:
	base.Wasm_trap_unreachable()
	for {
	}
i5:
	C0 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	C1 = Fn7293(m, cc)
	a = m.M
	b = m.StepsLeft
	hs = C1
	ht = C0
	goto i6
i7:
	m.StepsLeft = b - 1
	C3 = Fn5236(m, ht, cc, hs, es)
	a = m.M
	b = m.StepsLeft
	mV = 1
	C4 = m.G1
	if C4 == mV {
		mX = cc
		mY = hs
		mZ = ht
		m0 = mV
		goto Z
	}
	mW = C3
	goto i8
i9:
	m1 = mW
	goto Y
do:
	Dh = *(*int32)(unsafe.Add(a, _consts[26]))
	cd = Dh
	goto dp
dq:
	m2 = 0
	Dj = m.G1
	if Dj == 2 {
		goto ja
	}
	hv = cd
	hw = ew
	m3 = m2
jb:
	Dr = m.G1
	if Dr == 2 {
		goto jc
	}
	hx = m2
jd:
	Dy = m.G1
	if Dy == 0 {
		goto je
	}
	ey = hw
	ez = m3
jf:
	DA = m.G1
	m4 = 0
	if base.B2i32(DA == m4)|base.B2i32(hx == m4) != 0 {
		goto jg
	}
	m5 = ey
jh:
	DD = m.G1
	if DD != 0 {
		goto ji
	}
	eA = ez + 12
jj:
	DE = m.G1
	if base.B2i32(DE == 0)|base.B2i32(hx == 1) != 0 {
		goto jk
	}
	m6 = eA
jl:
	DH = m.G1
	if DH == 0 {
		goto jm
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	DR = m.G1
	if DR == 1 {
		f = cd
		g = ew
		h = aQ
		i = aR
		j = c
		k = aS
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = v
		u = 32
		goto a
	}
	ce = m9
	goto dr
ja:
	Dk = m.G2
	Dl = m.G2
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	*(*int32)(unsafe.Add(a, uint32(Dk))) = Dm - 12
	Dn = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(Dn)))
	Do = *(*int32)(unsafe.Add(a, uint32(hu)))
	Dp = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	Dq = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = Do
	hw = Dq
	m3 = Dp
	goto jb
ab:
	DI = m.G2
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = m8
	DK = m.G2
	DL = m.G2
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = DM + 4
	DN = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hv
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = m7
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = ez
	DO = m.G2
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	*(*int32)(unsafe.Add(a, uint32(DO))) = DQ + 12
	m9 = 0
	goto aa
jc:
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du - 4
	Dv = m.G2
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)))
	hx = Dx
	goto jd
je:
	Dz = m.G0
	ex = Dz - 16
	m.G0 = ex
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = hw
	ey = ex + 12
	ez = ex
	goto jf
jg:
	m.StepsLeft = b - 1
	DB = Fn5289(m, ey)
	a = m.M
	b = m.StepsLeft
	DC = m.G1
	if DC == 1 {
		m7 = ey
		m8 = 0
		goto ab
	}
	m5 = DB
	goto jh
ji:
	eA = m5
	goto jj
jk:
	hy = 1
	m.StepsLeft = b - 1
	DF = Fn4062(m, hy, eA, hv)
	a = m.M
	b = m.StepsLeft
	DG = m.G1
	if DG == hy {
		m7 = eA
		m8 = hy
		goto ab
	}
	m6 = DF
	goto jl
jm:
	m.G0 = ez + 16
	m9 = m6
	goto aa
ds:
	m.StepsLeft = b - 1
	DT = Fn5582(m, 16835802, 5)
	a = m.M
	b = m.StepsLeft
	DU = m.G1
	if DU == 1 {
		f = cd
		g = ce
		h = aQ
		i = aR
		j = c
		k = aS
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = v
		u = 33
		goto a
	}
	eB = DT
	goto dt
du:
	na = 2
	hA = 0
	DW = m.G1
	if DW == na {
		goto jn
	}
	ax = ce
	hC = eB
	hD = na
jo:
	D4 = m.G1
	if D4 == 2 {
		goto jp
	}
	eC = hA
jq:
	Eb = m.G1
	if Eb != 0 {
		goto jr
	}
	hE = base.B2i32(ax == 0)
js:
	Ec = m.G1
	if Ec == 0 {
		goto jt
	}
	nc = hE
	nd = hA
ju:
	Ed = m.G1
	if Ed == 0 {
		goto jv
	}
jw:
	Ee = m.G1
	ne = 0
	if base.B2i32(Ee == ne)|base.B2i32(eC == ne) != 0 {
		goto jx
	}
p:
	Eg = m.G1
	if base.B2i32(Eg == 0)|base.B2i32(eC == 1) != 0 {
		goto jy
	}
jz:
	Ei = m.G1
	if Ei == 0 {
		goto ac
	}
d:
	Ej = m.G1
	if base.B2i32(Ej == 0)|base.B2i32(eC == 2) != 0 {
		goto jA
	}
jB:
	El = m.G1
	if El == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Ev = m.G1
	if Ev == 1 {
		f = eB
		g = ce
		h = aQ
		i = aR
		j = c
		k = aS
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = v
		u = 34
		goto a
	}
	goto dv
jn:
	DX = m.G2
	DY = m.G2
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(DX))) = DZ - 12
	D0 = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(D0)))
	D1 = *(*int32)(unsafe.Add(a, uint32(hB)))
	D2 = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	D3 = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	ax = D1
	hC = D2
	hD = D3
	goto jo
q:
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	*(*int32)(unsafe.Add(a, uint32(En))) = hG
	Eo = m.G2
	Ep = m.G2
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	*(*int32)(unsafe.Add(a, uint32(Eo))) = Eq + 4
	Er = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(Er)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = ax
	*(*int32)(unsafe.Add(a, uint32(hH)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(hH)+8)) = hD
	Es = m.G2
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(Es))) = Eu + 12
	goto ac
jp:
	D5 = m.G2
	D6 = m.G2
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	*(*int32)(unsafe.Add(a, uint32(D5))) = D7 - 4
	D8 = m.G2
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	eC = Ea
	goto jq
jr:
	hE = hA
	goto js
jt:
	if hE != 0 {
		goto d
	}
	if ax&3 != 0 {
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ax)))
	nb = hF & 31
	if nb == 27 {
		goto d
	}
	if hF&2048 != 0 {
		goto d
	}
	nc = hF
	nd = base.B2i32(nb != 5)
	goto ju
jv:
	if nd != 0 {
		goto p
	}
	if nc&49152 == 0 {
		goto p
	}
	goto jw
jx:
	m.StepsLeft = b - 1
	Fn5257(m, ax)
	a = m.M
	b = m.StepsLeft
	Ef = m.G1
	if Ef == 1 {
		hG = 0
		goto q
	}
	goto p
jy:
	m.StepsLeft = b - 1
	Fn6063(m, ax, hC, hD)
	a = m.M
	b = m.StepsLeft
	nf = 1
	Eh = m.G1
	if Eh == nf {
		hG = nf
		goto q
	}
	goto jz
jA:
	m.StepsLeft = b - 1
	Fn2415(m, ax)
	a = m.M
	b = m.StepsLeft
	Ek = m.G1
	if Ek == 1 {
		hG = 2
		goto q
	}
	goto jB
jC:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	m.G0 = c + 112
	m.StepsLeft = b
	return cf
dy:
	Ey = *(*int32)(unsafe.Add(a, uint32(hI)))
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey+16)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = Ez
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn2330(m, 16932917, eO)
	a = m.M
	b = m.StepsLeft
	EB = m.G1
	if EB == 1 {
		f = ng
		g = nh
		h = ni
		i = hI
		j = eO
		k = nj
		l = nk
		n = nl
		o = nm
		p = nn
		q = no
		r = np
		s = nq
		t = nr
		u = 35
		goto a
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, g9, ha, hb, hc, hd, I, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, e, O, g, i, d, D, F, en, eo, ai int32
	var ep, aj, ak, al, am, ht, hu, hv, hw, hx, hy, hz, k, hA, hB, eq int32
	var hC, er, aJ, an, c, hD, es, cS, hE, et, eu, hF, hG, cc, hH, aK int32
	var ev, ba, hI, ew, ex, cT, ey, ez, aL, hJ, eA, eB, eC, hK, eD, bF int32
	var eE, eF, hL, ao, hM, hN, hO, hP, eG, eH, cU, cV, bG, f, cd, X int32
	var G, Y, h, l, hQ, hR, eI, eJ, eK, ce, cW, hS, hT, eL, hU, eM int32
	var eN, j, hV, cX, hW, hX, eO, cY, hY, hZ, h0, eP, cZ, h1, h2, eQ int32
	var h3, h4, h5, bb, bH, h6, eR, h7, eS, h8, h9, c0, ia, cf, ib, eT int32
	var cg, ic, eU, id, ie, eV, L, eW, ig, c1, ch, R, eX, eY, eZ, e0 int32
	var e1, e2, ih, e3, ii, e4, e5, ci, e6, c2, c3, cj, H, ap, ij, ck int32
	var ik, il, im, in, io, c4, e7, e8, e9, aM, bI, bJ, Z, cl, ip, iq int32
	var c5, fa, fb, fc, cm, c6, ir, is, it, fd, fe, bK, bL, E, iu, cn int32
	var iv, c7, c8, iw, ix, c9, iy, da, iz, db, iA, iB, iC, ff, dc, fg int32
	var dd, bM, bN, aN, bO, aq, aO, iD, iE, de, fh, fi, co, df, iF, iG int32
	var iH, fj, fk, bP, aa, iI, dg, iJ, dh, di, dj, iK, iL, aP, aQ, bQ int32
	var bc, ar, as, iM, fl, dk, iN, iO, iP, iQ, fm, iR, bR, S, cp, T int32
	var iS, fn, iT, fo, iU, iV, bd, iW, fp, fq, dl, iX, dm, fr, fs, ft int32
	var fu, bS, cq, dn, do, iY, fv, iZ, i0, aR, i1, fw, fx, dp, fy, fz int32
	var fA, fB, dq, dr, ds, i2, fC, i3, i4, aS, i5, fD, fE, fF, dt, cr int32
	var fG, fH, fI, fJ, fK, cs, ct, bT, bU, i6, i7, fL, i8, i9, aT, ja int32
	var fM, cu, fN, du, bV, jb, fO, fP, fQ, fR, fS, cv, bW, bX, be, bf int32
	var ab, ac, jc, cw, jd, fT, je, jf, bY, cx, cy, jg, fU, jh, ji, aU int32
	var jj, dv, cz, cA, jk, jl, jm, cB, cC, dw, bZ, dx, jn, fV, jo, jp int32
	var b0, jq, dy, fW, fX, fY, fZ, dz, dA, dB, dC, dD, jr, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, js, f8, bg, f9, b1, cD, ga, gb, cE, dE, jt int32
	var ju, jv, cF, cG, jw, gc, jx, jy, aV, jz, dF, gd, dG, dH, dI, dJ int32
	var dK, jA, aW, at, aX, ad, dL, ge, gf, gg, gh, gi, bh, bi, jB, dM int32
	var gj, gk, jC, gl, dN, jD, gm, aY, b2, bj, aZ, a0, a1, jE, gn, jF int32
	var jG, bk, jH, gp, dO, dP, jI, jJ, gq, gr, cH, dQ, dR, jK, jL, P int32
	var au, bl, U, K, V, gs, dS, b3, b4, ae, af, ag, jM, dT, dU, bm int32
	var jN, gt, jO, jP, cI, jQ, Q, gu, cJ, jR, gv, b5, jS, gw, gx, dV int32
	var gy, b6, jT, gz, gA, dW, b7, gB, dX, gC, cK, jU, cL, dY, N, gD int32
	var gE, gF, gG, jV, dZ, jW, gH, jX, jY, jZ, b8, b9, d0, cM, cN, cO int32
	var j0, gI, j1, j2, bn, j3, d1, d2, bo, cP, av, a2, a3, a4, bp, cQ int32
	var a5, a6, a7, a8, a9, j4, gJ, gK, bq, ca, j5, gL, j6, j7, cb, j8 int32
	var gM, d3, gN, d4, cR, d5, d6, j9, ka, gO, gP, gQ, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, kb, gR, aw, ax, ay, az int32
	var aA, aB, aC, aD, ah, aE, aF, aG, aH, aI, kc, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, kd, ke, kf, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, kg, kh int32
	var ki, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, kj, kk, kl, km, kn, ko, J, kp, kq, kr int32
	var g8 int64
	W = 0
	g9 = m.G1
	if g9 == 2 {
		goto m
	}
	e = l0
	O = l1
	g = l2
	i = l3
	d = l4
	D = l5
	F = l6
	en = W
	eo = W
	ai = W
	ep = W
	aj = W
	ak = W
	al = W
	am = W
n:
	ht = m.G1
	if ht == 2 {
		goto o
	}
	k = W
p:
	hA = m.G1
	if hA == 0 {
		goto q
	}
	aJ = en
	an = eo
	c = ep
r:
	hD = m.G1
	if hD == 0 {
		goto s
	}
	cS = aJ
t:
	hE = m.G1
	et = 0
	if base.B2i32(hE == et)|base.B2i32(k == et) != 0 {
		goto u
	}
	cc = cS
v:
	hH = m.G1
	if hH == 0 {
		goto w
	}
	bG = O
	f = cc
	cd = an
	X = ai
	G = aj
	Y = ak
	h = al
	l = am
x:
	hQ = m.G1
	if hQ == 0 {
		goto y
	}
	cW = cd
z:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	eM = bG
B:
	eN = cW
	j = eM
C:
	hV = m.G1
	if hV != 0 {
		goto D
	}
	cX = base.B2i32(j == 0)
E:
	hW = m.G1
	if hW == 0 {
		goto F
	}
	cY = cX
G:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
I:
	h0 = m.G1
	if h0 == 0 {
		goto J
	}
	cZ = cY
K:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
M:
	eQ = cZ
N:
	h3 = m.G1
	if h3 == 0 {
		goto O
	}
	bb = eQ
	bH = X
P:
	h6 = m.G1
	if h != 0 {
		goto Q
	}
	eR = 1
R:
	if eR != 0 {
		goto S
	}
	cf = bH
T:
	ib = m.G1
	if ib == 0 {
		goto U
	}
	cg = Y
V:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(k == 5) != 0 {
		goto W
	}
	eV = cf
X:
	L = eV
	eW = cg
Y:
	ig = m.G1
	if ig == 0 {
		goto Z
	}
	c2 = D
	c3 = F
	cj = bb
	H = G
	ap = eW
aa:
	ij = m.G1
	if ij == 0 {
		goto ab
	}
	aM = j
	bI = c2
	bJ = c3
	Z = cj
	cl = L
ac:
	ip = m.G1
	if ip == 0 {
		goto ad
	}
	c6 = cl
ae:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(k == 6) != 0 {
		goto af
	}
	fd = bI
ag:
	fe = aM
	bK = bJ
	bL = c6
	E = fd
ah:
	iu = m.G1
	if iu != 0 {
		goto ai
	}
	cn = base.B2i32(E == 0)
aj:
	iv = m.G1
	if iv == 0 {
		goto ak
	}
	c8 = cn
al:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(k == 7) != 0 {
		goto am
	}
an:
	c9 = c8
j:
	iy = m.G1
	if iy != 0 {
		goto ao
	}
	da = E & 1
ap:
	iz = m.G1
	if iz == 0 {
		goto aq
	}
	bM = da
	bN = E
	aN = bK
	bO = Z
	aq = bL
	aO = ap
ar:
	iD = m.G1
	if iD == 0 {
		goto as
	}
	df = bO
at:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(k == 8) != 0 {
		goto au
	}
	fj = bN
av:
	fk = bM
	bP = df
	aa = fj
aw:
	iI = m.G1
	if iI == 0 {
		goto ax
	}
	di = fk
	dj = aN
ay:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(k == 9) != 0 {
		goto az
	}
aA:
	aP = di
	aQ = aa
	bQ = dj
	bc = bP
	ar = aq
	as = aO
d:
	iM = m.G1
	if iM == 0 {
		goto aB
	}
	dk = bQ
aC:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(k == 10) != 0 {
		goto aD
	}
aE:
	iP = m.G1
	if iP == 0 {
		goto aF
	}
	bR = aP
	S = aQ
	cp = dk
	T = bc
aG:
	iS = m.G1
	if bR != 0 {
		goto aH
	}
	fn = 1
aI:
	if fn == 0 {
		cs = bR
		ct = cp
		bT = ar
		bU = as
		goto k
	}
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(k == 11) != 0 {
		goto aJ
	}
	bd = cp
aK:
	iW = m.G1
	if iW == 0 {
		goto aL
	}
	bS = bR
	cq = bd
	dn = ar
	do = as
aM:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(k == 12) != 0 {
		goto aN
	}
	aR = cq
aO:
	i1 = m.G1
	if i1 == 0 {
		goto aP
	}
	dq = bS
	dr = dn
	ds = do
aQ:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(k == 13) != 0 {
		goto aR
	}
	aS = dq
aS:
	i5 = m.G1
	if i5 == 0 {
		goto aT
	}
	fI = aR
	fJ = dr
	fK = ds
aU:
	cs = aS
	ct = fI
	bT = fJ
	bU = fK
k:
	i6 = m.G1
	if i6 == 0 {
		goto aV
	}
aW:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(k == 14) != 0 {
		goto aX
	}
	aT = S
aY:
	ja = m.G1
	if ja == 0 {
		goto aZ
	}
	fP = cs
	fQ = ct
	fR = f
	fS = T
a0:
	cv = fP
	bW = aT
	bX = fQ
	be = fR
	bf = fS
	ab = bT
	ac = bU
h:
	jc = m.G1
	if jc != 0 {
		goto a1
	}
	cw = base.B2i32(l != 55)
a2:
	jd = m.G1
	if jd == 0 {
		goto a3
	}
	bY = cw
	cx = bW
	cy = bX
a4:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(k == 15) != 0 {
		goto a5
	}
	aU = cx
a6:
	jj = m.G1
	if jj == 0 {
		goto a7
	}
	cB = bY
	cC = g
	dw = cy
	bZ = be
	dx = bf
a8:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(k == 16) != 0 {
		goto a9
	}
	b0 = aU
ba:
	jq = m.G1
	if jq == 0 {
		goto bb
	}
	fX = cB
	fY = dx
bc:
	fZ = fX
	dz = cC
	dA = b0
	dB = dw
	dC = bZ
	dD = fY
bd:
	jr = m.G1
	if jr == 0 {
		goto be
	}
	f1 = fZ
bf:
	f2 = f1
	f3 = dz
	f4 = dA
	f5 = dB
	f6 = dC
	f7 = dD
bg:
	js = m.G1
	if js == 0 {
		goto bh
	}
	bg = f2
	f9 = f4
	b1 = f5
	cD = f7
bi:
	ga = f3
	gb = i
	cE = f9
	dE = f6
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = m.G1
	if jt == 0 {
		goto bk
	}
	cF = ga
	cG = gb
bl:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(k == 17) != 0 {
		goto bm
	}
	aV = dE
bn:
	jz = m.G1
	if jz == 0 {
		goto bo
	}
	dI = cF
	dJ = cG
	dK = cE
bp:
	jA = m.G1
	if jA == 0 {
		aw = e
		ax = bg
		ay = dI
		az = dJ
		aA = d
		aB = dK
		aC = b1
		aD = aV
		ah = cD
		aE = ab
		aF = H
		aG = ac
		aH = h
		aI = l
		goto b
	}
	aW = bg
	at = dI
	aX = dJ
	ad = dK
	dL = b1
	ge = aV
	gf = cD
	gg = ab
	gh = H
	gi = ac
	bh = h
	bi = l
bq:
	jB = m.G1
	if jB == 0 {
		goto br
	}
	aY = dL
	b2 = ge
	bj = gf
	aZ = gg
	a0 = gh
	a1 = gi
bs:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(k == 18) != 0 {
		goto bt
	}
	bk = e
bu:
	jH = m.G1
	if jH == 0 {
		goto bv
	}
	P = bk
	au = aW
	bl = at
	U = aX
	K = ad
	V = aY
	gs = b2
	dS = bj
	b3 = aZ
	b4 = a0
	ae = a1
	af = bh
	ag = bi
bw:
	jM = m.G1
	if jM == 0 {
		goto bx
	}
	dU = gs
	bm = dS
by:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(k == 19) != 0 {
		goto bz
	}
	cI = dU
bA:
	jQ = m.G1
	if jQ == 0 {
		goto bB
	}
	b8 = au
	b9 = bl
	d0 = cI
	cM = bm
	cN = b3
	cO = b4
bC:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(k == 20) != 0 {
		goto bD
	}
	bn = d0
bE:
	j3 = m.G1
	if j3 == 0 {
		goto bF
	}
	bo = P
	cP = b8
	av = b9
	a2 = U
	a3 = K
	a4 = V
	bp = bn
	cQ = cM
	a5 = cN
	a6 = cO
	a7 = ae
	a8 = af
	a9 = ag
i:
	j4 = m.G1
	if j4 == 0 {
		goto bG
	}
	bq = cP
	ca = cQ
bH:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(k == 21) != 0 {
		goto bI
	}
	cb = bo
bJ:
	j8 = m.G1
	if j8 == 0 {
		goto bK
	}
	gO = d
	gP = a3
	gQ = bp
bL:
	br = cb
	bs = bq
	bt = av
	bu = a2
	bv = gO
	bw = gP
	bx = a4
	by = gQ
	bz = ca
	bA = a5
	bB = a6
	bC = a7
	bD = a8
	bE = a9
c:
	kb = m.G1
	if kb != 0 {
		goto bM
	}
	gR = 1
bN:
	aw = br
	ax = bs
	ay = bt
	az = bu
	aA = bv
	aB = bw
	aC = bx
	aD = by
	ah = gR
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
b:
	kc = m.G1
	if kc == 0 {
		goto bO
	}
	d7 = aw
	d8 = ax
	d9 = ay
	ea = az
	eb = aA
	ec = aB
	ed = aC
	ee = aD
	ef = ah
	eg = aE
	eh = c
	ei = k
	ej = aF
	ek = aG
	el = aH
	em = aI
bP:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(ei == 22) != 0 {
		goto bQ
	}
bR:
	kf = m.G1
	if kf == 0 {
		goto bS
	}
	gS = d7
	gT = d8
	gU = d9
	gV = ea
	gW = eb
	gX = ec
	gY = ed
	gZ = ee
	g0 = ef
	g1 = eg
	g2 = eh
	g3 = ei
	g4 = ej
	g5 = ek
	g6 = el
	g7 = em
bT:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(g3 == 23) != 0 {
		goto bU
	}
bV:
	ki = m.G1
	if ki == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 60
	hd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(I)))
	hf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hk = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hl = *(*int32)(unsafe.Add(a, uint32(I)+32))
	hm = *(*int32)(unsafe.Add(a, uint32(I)+36))
	hn = *(*int32)(unsafe.Add(a, uint32(I)+40))
	ho = *(*int32)(unsafe.Add(a, uint32(I)+44))
	hp = *(*int32)(unsafe.Add(a, uint32(I)+48))
	hq = *(*int32)(unsafe.Add(a, uint32(I)+52))
	hr = *(*int32)(unsafe.Add(a, uint32(I)+56))
	hs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = he
	O = hs
	g = hf
	i = hg
	d = hh
	D = hi
	F = hj
	en = hk
	eo = hl
	ai = hm
	ep = hn
	aj = ho
	ak = hp
	al = hq
	am = hr
	goto n
a:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = C
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ko)))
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
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 60
	m.StepsLeft = b
	return 0
o:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	k = hz
	goto p
q:
	hB = m.G0
	eq = hB - 80
	m.G0 = eq
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	er = int32(uint32(hC)>>8) & 127
	aJ = er
	an = er - 24
	c = eq
	goto r
s:
	switch an {
	case 0:
		aW = O
		at = g
		aX = i
		ad = D
		dL = F
		ge = aJ
		gf = an
		gg = ai
		gh = aj
		gi = ak
		bh = al
		bi = am
		goto bq
	case 1, 2, 3, 4:
		bo = e
		cP = O
		av = g
		a2 = i
		a3 = D
		a4 = F
		bp = aJ
		cQ = an
		a5 = ai
		a6 = aj
		a7 = ak
		a8 = al
		a9 = am
		goto i
	case 5:
		P = e
		au = O
		bl = g
		U = i
		K = D
		V = F
		gs = aJ
		dS = an
		b3 = ai
		b4 = aj
		ae = ak
		af = al
		ag = am
		goto bw
	default:
	}
	es = base.B2i32(aJ != 103)
	if aJ != 103 {
		bo = e
		cP = O
		av = g
		a2 = i
		a3 = D
		a4 = F
		bp = es
		cQ = an
		a5 = ai
		a6 = aj
		a7 = ak
		a8 = al
		a9 = am
		goto i
	}
	cS = es
	goto t
u:
	eu = 1
	m.StepsLeft = b - 1
	hF = Fn3475(m, e, O, d, eu)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == eu {
		n = e
		o = O
		p = g
		q = i
		r = d
		s = D
		t = F
		u = cS
		v = an
		w = ai
		x = c
		y = aj
		z = ak
		A = al
		B = am
		C = 0
		goto a
	}
	cc = hF
	goto v
w:
	if cc == 0 {
		goto bX
	}
	aK = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ev = aK
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	if ba != 0 {
		goto bZ
	}
b0:
	ew = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	ex = 4
	cT = *(*int32)(unsafe.Add(a, uint32(aK+ex)))
	*(*int32)(unsafe.Add(a, uint32(ew+ex))) = cT
	if cT != 0 {
		goto b1
	}
b2:
	ey = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if ey == 55 {
		bF = ba
		goto l
	}
	ez = ba
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ez+8)))
	if aL != 0 {
		goto b4
	}
b5:
	eA = 4
	eB = aK + eA
	eC = aL + eA
	hK = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = hK
	*(*int32)(unsafe.Add(a, uint32(eC))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = aL
	eD = *(*int32)(unsafe.Add(a, uint32(eB)))
	if eD == 0 {
		bF = aL
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(eD+8))) = aK
	bF = aL
l:
	eE = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = eE
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(eE+4))) = eF
	hL = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(hL)))
	if ao&1 != 0 {
		goto b6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	hN = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	hO = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	hP = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	eG = hN
	eH = hM
	cU = hO
	cV = hP
b7:
	bG = cV
	f = bF
	cd = base.B2i32(8191 < uint32(cV))
	X = eG
	G = cU + 1
	Y = eH
	h = cU
	l = ey
	goto x
bX:
	aw = e
	ax = O
	ay = g
	az = i
	aA = d
	aB = D
	aC = F
	aD = cc
	ah = 0
	aE = ai
	aF = aj
	aG = ak
	aH = al
	aI = am
	goto b
bZ:
	hI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hI&-2 != 2 {
		ev = ba
		goto bY
	}
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(cT+8))) = ew
	goto b2
b4:
	hJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hJ&-2 != 2 {
		ez = aL
		goto b3
	}
	goto b5
b6:
	eG = int32(uint32(ao) >> 17)
	eH = eF
	cU = int32(uint32(ao)>>1) & 7
	cV = int32(uint32(ao)>>4) & 8191
	goto b7
y:
	if cd != 0 {
		ce = cd
		goto e
	}
	hR = base.B2i32(32767 < uint32(X))
	if 32767 < uint32(X) {
		ce = hR
		goto e
	}
	eI = base.B2i32(7 < uint32(G))
	if 7 < uint32(G) {
		ce = eI
		goto e
	}
	if Y != 0 {
		ce = eI
		goto e
	}
	eJ = 1
	eK = G << (uint(eJ) % 32)
	eN = eK
	j = eK | (bG<<4 | X<<17) | eJ
	goto C
e:
	cW = ce
	goto z
A:
	m.StepsLeft = b - 1
	hT = Fn6182(m, X, bG, G, Y)
	a = m.M
	b = m.StepsLeft
	eL = 1
	hU = m.G1
	if hU == eL {
		n = e
		o = bG
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = cW
		w = X
		x = c
		y = G
		z = Y
		A = h
		B = l
		C = eL
		goto a
	}
	eM = hT
	goto B
D:
	cX = eN
	goto E
F:
	if cX == 0 {
		goto b8
	}
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = j
	eQ = eO
	goto N
ca:
	cY = hX
	goto G
b8:
	hX = base.B2i32(j&3 == 0)
	if j&3 == 0 {
		goto ca
	}
	goto b9
H:
	m.StepsLeft = b - 1
	Fn2721(m, e, j)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = cY
		w = X
		x = c
		y = G
		z = Y
		A = h
		B = l
		C = 2
		goto a
	}
	goto I
J:
	eP = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = j
	cZ = eP
	goto K
L:
	m.StepsLeft = b - 1
	Fn2721(m, e, j)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = cZ
		w = X
		x = c
		y = G
		z = Y
		A = h
		B = l
		C = 3
		goto a
	}
	goto M
O:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	h5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bb = h4 >> 15
	bH = h5
	goto P
Q:
	eR = h6
	goto R
S:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 4) != 0 {
		goto cb
	}
	c0 = bH
cc:
	ia = m.G1
	if ia == 0 {
		L = c0
		eW = Y
		goto Y
	}
	cf = c0
	goto T
cb:
	eS = 0
	m.StepsLeft = b - 1
	h8 = Fn3465(m, e, bb, bH, 42, eS, eS)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = bb
		w = bH
		x = c
		y = G
		z = Y
		A = h
		B = l
		C = 4
		goto a
	}
	c0 = h8
	goto cc
U:
	eT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G<<(uint(eT)%32) | eT
	cg = c + 32
	goto V
W:
	eU = 1
	m.StepsLeft = b - 1
	id = Fn3468(m, e, bb, cf, 44, eU, cg)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == eU {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = bb
		w = cf
		x = c
		y = G
		z = cg
		A = h
		B = l
		C = 5
		goto a
	}
	eV = id
	goto X
Z:
	c1 = g + 12
	ch = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = ch
	*(*int32)(unsafe.Add(a, uint32(c1))) = L
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = L
	if D == 0 {
		d7 = e
		d8 = j
		d9 = g
		ea = i
		eb = d
		ec = D
		ed = F
		ee = f
		ef = c1
		eg = L
		eh = c
		ei = k
		ej = G
		ek = ch
		el = h
		em = l
		goto bP
	}
	m.StepsLeft = b - 1
	R = Fn7300(m, 24)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = L
	*(*int32)(unsafe.Add(a, uint32(R+8))) = d
	*(*int32)(unsafe.Add(a, uint32(R+16))) = G
	*(*int32)(unsafe.Add(a, uint32(R+20))) = F
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(R+4))) = eX
	eY = 12
	eZ = D + eY
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = G + e0
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1
	e2 = R + eY
	*(*int32)(unsafe.Add(a, uint32(e2))) = e0 + 1
	ih = *(*int32)(unsafe.Add(a, uint32(D)))
	if ih == eX {
		goto ce
	}
	e3 = 4
	ii = *(*int32)(unsafe.Add(a, uint32(D+e3)))
	*(*int32)(unsafe.Add(a, uint32(ii+e3))) = R
cf:
	e4 = f + 8
	*(*int32)(unsafe.Add(a, uint32(e4))) = L
	e5 = 4
	*(*int32)(unsafe.Add(a, uint32(D+e5))) = R
	*(*int32)(unsafe.Add(a, uint32(L+e5))) = f
	ci = f
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if e6 != 0 {
		ci = e6
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ci
	c2 = j & 1
	c3 = e4
	cj = ci
	H = e1
	ap = e2
	goto aa
cd:
	aw = e
	ax = j
	ay = g
	az = i
	aA = d
	aB = D
	aC = F
	aD = f
	ah = 0
	aE = L
	aF = G
	aG = ch
	aH = h
	aI = l
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	goto cf
ab:
	if c2 == 0 {
		goto ch
	}
	io = base.B2i32(j&16 == 0)
	if j&16 == 0 {
		cv = j
		bW = io
		bX = c3
		be = f
		bf = cj
		ab = L
		ac = ap
		goto h
	}
	c4 = int32(uint32(j)>>4) & 8191
	e7 = 0
	e8 = int32(uint32(j) >> 17)
	e9 = int32(uint32(j)>>1) & 7
ci:
	aM = e9 - 1
	bI = c4
	bJ = e7
	Z = e8
	cl = base.B2i32(8191 < uint32(c4))
	goto ac
ch:
	ck = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ik = base.B2i32(ck&1 == 0)
	if ck&1 == 0 {
		cv = j
		bW = ck
		bX = ik
		be = f
		bf = cj
		ab = L
		ac = ap
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(j+4)))
	im = *(*int32)(unsafe.Add(a, uint32(j+8)))
	in = *(*int32)(unsafe.Add(a, uint32(j+16)))
	c4 = ck
	e7 = il
	e8 = im
	e9 = in
	goto ci
ad:
	if cl != 0 {
		cm = cl
		goto f
	}
	iq = base.B2i32(32767 < uint32(Z))
	if 32767 < uint32(Z) {
		cm = iq
		goto f
	}
	c5 = base.B2i32(7 < uint32(aM))
	if 7 < uint32(aM) {
		cm = c5
		goto f
	}
	if bJ != 0 {
		cm = c5
		goto f
	}
	fa = Z << 17
	fb = 1
	fc = fa | bI<<4 | aM<<(uint(fb)%32)
	fe = fc
	bK = fa
	bL = c5
	E = fc | fb
	goto ah
f:
	c6 = cm
	goto ae
af:
	m.StepsLeft = b - 1
	is = Fn6182(m, Z, bI, aM, bJ)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		n = e
		o = aM
		p = g
		q = i
		r = d
		s = bI
		t = bJ
		u = f
		v = Z
		w = c6
		x = c
		y = H
		z = ap
		A = h
		B = l
		C = 6
		goto a
	}
	fd = is
	goto ag
ai:
	cn = fe
	goto aj
ak:
	if cn != 0 {
		c9 = cn
		goto j
	}
	c7 = E & 3
	if c7 != 0 {
		c9 = c7
		goto j
	}
	c8 = c7
	goto al
am:
	m.StepsLeft = b - 1
	Fn2721(m, e, E)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		n = e
		o = c8
		p = g
		q = i
		r = d
		s = E
		t = bK
		u = f
		v = Z
		w = bL
		x = c
		y = H
		z = ap
		A = h
		B = l
		C = 7
		goto a
	}
	goto an
ao:
	da = c9
	goto ap
aq:
	if da == 0 {
		goto cj
	}
	if E&65536 != 0 {
		goto ck
	}
	ff = int32(uint32(E)>>1) & 7
	dc = int32(uint32(E)>>4) & 4095
	fg = 0
	dd = int32(uint32(E) >> 17)
cl:
	bM = dd
	bN = dc | 4096
	aN = ff
	bO = dc
	aq = fg
	aO = base.B2i32(32767 < uint32(dd))
	goto ar
cm:
	iA = *(*int32)(unsafe.Add(a, uint32(E+4)))
	iB = *(*int32)(unsafe.Add(a, uint32(E+16)))
	iC = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ff = iB
	dc = db
	fg = iA
	dd = iC
	goto cl
cj:
	db = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if db&4096 == 0 {
		goto cm
	}
	aP = 0
	aQ = E
	bQ = bK
	bc = db
	ar = bL
	as = ap
	goto d
ck:
	aP = 0
	aQ = E
	bQ = bK
	bc = Z
	ar = bL
	as = ap
	goto d
as:
	if aO != 0 {
		co = bO
		goto g
	}
	iE = base.B2i32(8191 < uint32(bO))
	if 8191 < uint32(bO) {
		co = iE
		goto g
	}
	de = base.B2i32(7 < uint32(aN))
	if 7 < uint32(aN) {
		co = de
		goto g
	}
	if aq != 0 {
		co = de
		goto g
	}
	fh = 1
	fi = bM<<17 | bN<<4 | aN<<(uint(fh)%32)
	fk = fi
	bP = de
	aa = fi | fh
	goto aw
g:
	df = co
	goto at
au:
	m.StepsLeft = b - 1
	iG = Fn6182(m, bM, bN, aN, aq)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		n = e
		o = bM
		p = g
		q = i
		r = d
		s = bN
		t = aN
		u = f
		v = df
		w = aq
		x = c
		y = H
		z = aO
		A = h
		B = l
		C = 8
		goto a
	}
	fj = iG
	goto av
ax:
	dg = 1
	iJ = base.B2i32(aa == 0)
	if aa == 0 {
		aP = dg
		aQ = aa
		bQ = iJ
		bc = bP
		ar = aq
		as = aO
		goto d
	}
	dh = aa & 3
	if dh != 0 {
		aP = dg
		aQ = aa
		bQ = dh
		bc = bP
		ar = aq
		as = aO
		goto d
	}
	di = dg
	dj = dh
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2721(m, e, aa)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		n = e
		o = di
		p = g
		q = i
		r = d
		s = aa
		t = dj
		u = f
		v = bP
		w = aq
		x = c
		y = H
		z = aO
		A = h
		B = l
		C = 9
		goto a
	}
	goto aA
aB:
	fl = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = aQ
	dk = fl
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2721(m, e, f)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		n = e
		o = aP
		p = g
		q = i
		r = d
		s = aQ
		t = dk
		u = f
		v = bc
		w = ar
		x = c
		y = H
		z = as
		A = h
		B = l
		C = 10
		goto a
	}
	goto aE
aF:
	iQ = *(*int32)(unsafe.Add(a, uint32(d)))
	fm = d + 20
	iR = *(*int32)(unsafe.Add(a, uint32(fm)))
	bR = base.B2i32(aP == 0)
	S = iQ >> 15
	cp = fm
	T = iR
	goto aG
aH:
	fn = iS
	goto aI
aJ:
	fo = 0
	m.StepsLeft = b - 1
	iU = Fn3465(m, e, S, T, 42, fo, fo)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		n = e
		o = bR
		p = g
		q = i
		r = d
		s = S
		t = cp
		u = f
		v = T
		w = ar
		x = c
		y = H
		z = as
		A = h
		B = l
		C = 11
		goto a
	}
	bd = iU
	goto aK
aL:
	fp = 8
	fq = bd + fp
	dl = f + fp
	iX = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = iX
	*(*int32)(unsafe.Add(a, uint32(dl))) = bd
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = f
	dm = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = 0
	fs = base.B2i32(dm == fr)
	if fs == fr {
		goto cn
	}
	fu = dm
co:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	bS = dl
	cq = c + 16
	dn = fu
	do = fs
	goto aM
cn:
	ft = dm + 4
	*(*int32)(unsafe.Add(a, uint32(ft))) = bd
	fu = ft
	goto co
aN:
	fv = 1
	m.StepsLeft = b - 1
	iZ = Fn3468(m, e, S, T, 35, fv, cq)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == fv {
		n = e
		o = bS
		p = g
		q = i
		r = d
		s = S
		t = cq
		u = f
		v = T
		w = dn
		x = c
		y = H
		z = do
		A = h
		B = l
		C = 12
		goto a
	}
	aR = iZ
	goto aO
aP:
	fw = aR + 8
	fx = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	*(*int32)(unsafe.Add(a, uint32(bS))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = f
	dp = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = 0
	fz = base.B2i32(dp == fy)
	if fz == fy {
		goto cp
	}
	fB = dp
cq:
	dq = fB
	dr = fz
	ds = fx
	goto aQ
cp:
	fA = dp + 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = aR
	fB = fA
	goto cq
aR:
	fC = 0
	m.StepsLeft = b - 1
	i3 = Fn3465(m, e, S, T, 42, fC, fC)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		n = e
		o = dq
		p = g
		q = i
		r = d
		s = S
		t = aR
		u = f
		v = T
		w = dr
		x = c
		y = H
		z = ds
		A = h
		B = l
		C = 13
		goto a
	}
	aS = i3
	goto aS
aT:
	fD = 8
	fE = aS + fD
	fF = f + fD
	dt = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = dt
	*(*int32)(unsafe.Add(a, uint32(fF))) = aS
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = f
	cr = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = base.B2i32(cr == 0)
	if cr == 0 {
		cs = aS
		ct = cr
		bT = fG
		bU = dt
		goto k
	}
	fH = cr + 4
	*(*int32)(unsafe.Add(a, uint32(fH))) = aS
	fI = fH
	fJ = fG
	fK = dt
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto aW
aX:
	fL = 1
	m.StepsLeft = b - 1
	i8 = Fn3468(m, e, S, T, 34, fL, c)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == fL {
		n = e
		o = cs
		p = g
		q = i
		r = d
		s = S
		t = ct
		u = f
		v = T
		w = bT
		x = c
		y = H
		z = bU
		A = h
		B = l
		C = 14
		goto a
	}
	aT = i8
	goto aY
aZ:
	fM = 8
	cu = aT + fM
	fN = f + fM
	du = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = du
	*(*int32)(unsafe.Add(a, uint32(fN))) = aT
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = f
	bV = *(*int32)(unsafe.Add(a, uint32(cu)))
	jb = base.B2i32(bV == 0)
	if bV == 0 {
		cv = jb
		bW = aT
		bX = du
		be = bV
		bf = cu
		ab = bT
		ac = bU
		goto h
	}
	fO = bV + 4
	*(*int32)(unsafe.Add(a, uint32(fO))) = aT
	fP = fO
	fQ = du
	fR = bV
	fS = cu
	goto a0
a1:
	cw = cv
	goto a2
a3:
	if cw != 0 {
		fZ = cw
		dz = g
		dA = bW
		dB = bX
		dC = be
		dD = bf
		goto bd
	}
	fT = d + 20
	je = *(*int32)(unsafe.Add(a, uint32(fT)))
	jf = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = fT
	cx = jf >> 15
	cy = je
	goto a4
a5:
	fU = 0
	m.StepsLeft = b - 1
	jh = Fn3465(m, e, cx, cy, 39, fU, fU)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		n = e
		o = bY
		p = g
		q = i
		r = d
		s = cx
		t = cy
		u = be
		v = bf
		w = ab
		x = c
		y = H
		z = ac
		A = h
		B = l
		C = 15
		goto a
	}
	aU = jh
	goto a6
a7:
	dv = aU + 8
	cz = g + 12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = cA
	*(*int32)(unsafe.Add(a, uint32(cz))) = aU
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = aU
	jk = base.B2i32(h == 0)
	if h == 0 {
		f2 = bY
		f3 = jk
		f4 = aU
		f5 = dv
		f6 = cz
		f7 = cA
		goto bg
	}
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	jm = *(*int32)(unsafe.Add(a, uint32(bY)))
	cB = jm
	cC = jl >> 15
	dw = dv
	bZ = cz
	dx = cA
	goto a8
a9:
	fV = 0
	m.StepsLeft = b - 1
	jo = Fn3465(m, e, cC, cB, 39, fV, fV)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		n = e
		o = cB
		p = cC
		q = i
		r = d
		s = aU
		t = dw
		u = bZ
		v = dx
		w = ab
		x = c
		y = H
		z = ac
		A = h
		B = l
		C = 16
		goto a
	}
	b0 = jo
	goto ba
bb:
	dy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = dy
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	fW = dy + 4
	*(*int32)(unsafe.Add(a, uint32(fW))) = b0
	fX = fW
	fY = dy
	goto bc
be:
	f0 = base.B2i32(2147483646 < uint32(h))
	if 2147483646 < uint32(h) {
		br = e
		bs = f0
		bt = dz
		bu = i
		bv = d
		bw = dA
		bx = dB
		by = dC
		bz = dD
		bA = ab
		bB = H
		bC = ac
		bD = h
		bE = l
		goto c
	}
	f1 = f0
	goto bf
bh:
	f8 = 1
	bg = i + 12
	f9 = h + f8
	b1 = d + 20
	cD = f8
	goto bi
bk:
	ju = *(*int32)(unsafe.Add(a, uint32(b1)))
	jv = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = jv >> 15
	cG = ju
	goto bl
bm:
	gc = 0
	m.StepsLeft = b - 1
	jx = Fn3465(m, e, cF, cG, 39, gc, gc)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		n = e
		o = bg
		p = cF
		q = cG
		r = d
		s = cE
		t = b1
		u = dE
		v = cD
		w = ab
		x = c
		y = H
		z = ac
		A = h
		B = l
		C = 17
		goto a
	}
	aV = jx
	goto bn
bo:
	dF = aV + 8
	gd = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = gd
	*(*int32)(unsafe.Add(a, uint32(bg))) = aV
	dG = gd + 4
	*(*int32)(unsafe.Add(a, uint32(dG))) = aV
	dH = cE - 1
	if dH != 0 {
		ga = dG
		gb = dF
		cE = dH
		dE = aV
		goto bj
	}
	dI = dG
	dJ = dF
	dK = dH
	goto bp
br:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dM
	g8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g8
	gj = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gj
	gk = ad + 8
	jC = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(gk))) = dL - gl
	dN = ad + 16
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dM
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g8
	gm = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gm
	aY = jD
	b2 = dN
	bj = dM
	aZ = jC
	a0 = gm
	a1 = gj
	goto bs
bt:
	gn = 1
	m.StepsLeft = b - 1
	jF = Fn3567(m, e, aW, a1, a0, aX, d, ad, gn)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == gn {
		n = e
		o = aW
		p = at
		q = aX
		r = d
		s = ad
		t = aY
		u = b2
		v = bj
		w = aZ
		x = c
		y = a0
		z = a1
		A = bh
		B = bi
		C = 18
		goto a
	}
	bk = jF
	goto bu
bv:
	if bk == 0 {
		aw = bk
		ax = aW
		ay = at
		az = aX
		aA = d
		aB = ad
		aC = aY
		aD = b2
		ah = bj
		aE = aZ
		aF = a0
		aG = a1
		aH = bh
		aI = bi
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = aZ
	gp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if gp != 0 {
		goto cr
	}
	gq = d
	gr = ad
cs:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cH == 0 {
		br = bk
		bs = aW
		bt = at
		bu = aX
		bv = gq
		bw = gr
		bx = aY
		by = cH
		bz = bj
		bA = aZ
		bB = a0
		bC = a1
		bD = bh
		bE = bi
		goto c
	}
	dQ = at + 12
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR+4))) = cH
	jK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jL+8))) = dR
	br = bk
	bs = aW
	bt = at
	bu = aX
	bv = dQ
	bw = dR
	bx = aY
	by = cH
	bz = bj
	bA = aZ
	bB = a0
	bC = a1
	bD = bh
	bE = bi
	goto c
cr:
	dO = at + 12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP+4))) = gp
	jI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(dO))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jJ+8))) = dP
	gq = dO
	gr = dP
	goto cs
bx:
	dT = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if dT != 0 {
		bo = P
		cP = au
		av = bl
		a2 = U
		a3 = K
		a4 = V
		bp = dT
		cQ = dS
		a5 = b3
		a6 = b4
		a7 = ae
		a8 = af
		a9 = ag
		goto i
	}
	dU = dT
	bm = 0
	goto by
bz:
	gt = 1
	m.StepsLeft = b - 1
	jO = Fn3475(m, P, au, d, gt)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == gt {
		n = P
		o = au
		p = bl
		q = U
		r = d
		s = K
		t = V
		u = dU
		v = bm
		w = b3
		x = c
		y = b4
		z = ae
		A = af
		B = ag
		C = 19
		goto a
	}
	cI = jO
	goto bA
bB:
	if cI == 0 {
		aw = P
		ax = au
		ay = bl
		az = U
		aA = d
		aB = K
		aC = V
		aD = cI
		ah = bm
		aE = b3
		aF = b4
		aG = ae
		aH = af
		aI = ag
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(au+12)))
	gu = Q
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(gu+8)))
	if cJ != 0 {
		goto cu
	}
cv:
	gv = cJ
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(gv+8)))
	if b5 != 0 {
		goto cx
	}
cy:
	gw = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	gx = 4
	dV = *(*int32)(unsafe.Add(a, uint32(b5+gx)))
	*(*int32)(unsafe.Add(a, uint32(gw+gx))) = dV
	if dV != 0 {
		goto cz
	}
cA:
	gy = Q
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(gy+8)))
	if b6 != 0 {
		goto cC
	}
cD:
	gz = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	gA = 4
	dW = *(*int32)(unsafe.Add(a, uint32(b6+gA)))
	*(*int32)(unsafe.Add(a, uint32(gz+gA))) = dW
	if dW != 0 {
		goto cE
	}
cF:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	gB = 4
	dX = *(*int32)(unsafe.Add(a, uint32(Q+gB)))
	*(*int32)(unsafe.Add(a, uint32(b7+gB))) = dX
	if dX != 0 {
		goto cG
	}
cH:
	gC = 12
	cK = Q + 8
	jU = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(au+gC))) = jU
	cL = bl + gC
	dY = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = Q
	*(*int32)(unsafe.Add(a, uint32(cK))) = dY
	*(*int32)(unsafe.Add(a, uint32(dY+4))) = Q
	if K == 0 {
		gS = P
		gT = cK
		gU = cL
		gV = U
		gW = d
		gX = K
		gY = V
		gZ = dY
		g0 = bm
		g1 = Q
		g2 = c
		g3 = k
		g4 = b7
		g5 = ae
		g6 = af
		g7 = ag
		goto bT
	}
	m.StepsLeft = b - 1
	N = Fn7300(m, 24)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		aw = P
		ax = cK
		ay = cL
		az = U
		aA = d
		aB = K
		aC = V
		aD = N
		ah = bm
		aE = Q
		aF = b7
		aG = ae
		aH = af
		aI = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N+8))) = d
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(N+16))) = gD
	*(*int32)(unsafe.Add(a, uint32(N+20))) = V
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(N+4))) = gE
	gF = 12
	gG = K + gF
	jV = *(*int32)(unsafe.Add(a, uint32(gG)))
	dZ = jV + gD
	*(*int32)(unsafe.Add(a, uint32(gG))) = dZ
	*(*int32)(unsafe.Add(a, uint32(N+gF))) = dZ
	jW = *(*int32)(unsafe.Add(a, uint32(K)))
	if jW == gE {
		goto cI
	}
	gH = 4
	jX = *(*int32)(unsafe.Add(a, uint32(K+gH)))
	*(*int32)(unsafe.Add(a, uint32(jX+gH))) = N
cJ:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = N
	jY = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = jZ >> 15
	b9 = jY
	d0 = N
	cM = dZ
	cN = Q
	cO = b7
	goto bC
cu:
	jR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if jR&-2 != 2 {
		gu = cJ
		goto ct
	}
	goto cv
cx:
	jS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if jS&-2 != 2 {
		gv = b5
		goto cw
	}
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(dV+8))) = gw
	goto cA
cC:
	jT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if jT&-2 != 2 {
		gy = b6
		goto cB
	}
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(dW+8))) = gz
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(dX+8))) = b7
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	goto cJ
bD:
	gI = 0
	m.StepsLeft = b - 1
	j1 = Fn3465(m, P, b8, b9, 39, gI, gI)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		n = P
		o = b8
		p = b9
		q = U
		r = d
		s = K
		t = V
		u = d0
		v = cM
		w = cN
		x = c
		y = cO
		z = ae
		A = af
		B = ag
		C = 20
		goto a
	}
	bn = j1
	goto bE
bF:
	d1 = U + 12
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bn+8))) = d2
	*(*int32)(unsafe.Add(a, uint32(d1))) = bn
	*(*int32)(unsafe.Add(a, uint32(d2+4))) = bn
	br = P
	bs = b8
	bt = b9
	bu = U
	bv = d1
	bw = d2
	bx = V
	by = bn
	bz = cM
	bA = cN
	bB = cO
	bC = ae
	bD = af
	bE = ag
	goto c
bG:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gJ
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	gK = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gK
	bq = gK
	ca = gJ
	goto bH
bI:
	gL = 1
	m.StepsLeft = b - 1
	j6 = Fn3475(m, bo, bq, d, gL)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == gL {
		n = bo
		o = bq
		p = av
		q = a2
		r = d
		s = a3
		t = a4
		u = bp
		v = ca
		w = a5
		x = c
		y = a6
		z = a7
		A = a8
		B = a9
		C = 21
		goto a
	}
	cb = j6
	goto bJ
bK:
	if cb == 0 {
		aw = cb
		ax = bq
		ay = av
		az = a2
		aA = d
		aB = a3
		aC = a4
		aD = bp
		ah = ca
		aE = a5
		aF = a6
		aG = a7
		aH = a8
		aI = a9
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(gM+8)))
	gN = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(gM+gN)))
	*(*int32)(unsafe.Add(a, uint32(d3+gN))) = d4
	if d4 != 0 {
		goto cK
	}
cL:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cR == 0 {
		br = cb
		bs = bq
		bt = av
		bu = a2
		bv = d3
		bw = a3
		bx = a4
		by = cR
		bz = ca
		bA = a5
		bB = a6
		bC = a7
		bD = a8
		bE = a9
		goto c
	}
	d5 = av + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6+4))) = cR
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(d5))) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ka+8))) = d6
	gO = d5
	gP = d6
	gQ = cR
	goto bL
cK:
	*(*int32)(unsafe.Add(a, uint32(d4+8))) = d3
	goto cL
bM:
	gR = bz
	goto bN
bO:
	m.G0 = c + 80
	m.StepsLeft = b
	return ah
bQ:
	m.StepsLeft = b - 1
	Fn2330(m, 16845082, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		n = d7
		o = d8
		p = d9
		q = ea
		r = eb
		s = ec
		t = ed
		u = ee
		v = ef
		w = eg
		x = eh
		y = ej
		z = ek
		A = el
		B = em
		C = 22
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn2330(m, 16845082, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		n = gS
		o = gT
		p = gU
		q = gV
		r = gW
		s = gX
		t = gY
		u = gZ
		v = g0
		w = g1
		x = g2
		y = g4
		z = g5
		A = g6
		B = g7
		C = 23
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, iz, iA, iB, iC, iD, H, iE, iF, iG, iH, iI, iJ, iK, iL, p int32
	var N, d, q, r, fi, fj, du, iM, iN, iO, iP, iQ, iR, iS, e, iT int32
	var fk, bD, bE, iU, bF, fl, bG, iV, fm, fn, fo, at, c, bH, dv, iW int32
	var F, iX, fp, iY, fq, fr, dw, iZ, i0, fs, au, ft, i1, i2, bI, bJ int32
	var dx, i3, fu, bK, i4, i5, i6, i7, i8, av, i9, ja, jb, jc, jd, bL int32
	var bM, bN, aw, fv, je, jf, jg, jh, ji, jj, jk, dy, jl, jm, fw, jn int32
	var jo, R, fx, jp, jq, fy, fz, jr, js, dz, jt, ju, jv, dA, dB, dC int32
	var jw, dD, jx, jy, jz, fA, fB, fC, fD, fE, jA, jB, jC, jD, jE, jF int32
	var ax, jG, jH, jI, jJ, jK, jL, fF, ay, t, s, jM, u, jN, fG, jO int32
	var bO, bP, jP, jQ, fH, jR, dE, jS, S, fI, az, jT, aA, jU, jV, jW int32
	var bQ, bR, jX, bS, jY, jZ, j0, j1, j2, aB, j3, j4, j5, j6, j7, bT int32
	var bU, bV, aC, fJ, j8, j9, ka, kb, kc, kd, ke, dF, kf, kg, fK, kh int32
	var ki, T, fL, kj, kk, fM, fN, kl, km, dG, kn, ko, kp, dH, dI, dJ int32
	var kq, dK, kr, ks, kt, fO, fP, fQ, fR, fS, ku, kv, kw, kx, ky, kz int32
	var aD, kA, kB, kC, kD, kE, bW, fT, kF, kG, kH, bX, bY, kI, bZ, kJ int32
	var kK, kL, kM, kN, aE, kO, kP, kQ, kR, kS, b0, b1, b2, aF, fU, kT int32
	var kU, kV, kW, kX, kY, kZ, dL, k0, k1, fV, k2, k3, U, fW, k4, k5 int32
	var fX, fY, k6, k7, dM, k8, k9, la, dN, dO, dP, lb, dQ, lc, ld, le int32
	var fZ, f0, f1, f2, f3, lf, lg, lh, li, lj, lk, aG, ll, lm, ln, lo int32
	var lp, V, f4, dR, lq, f5, lr, W, b3, ls, f6, lt, f7, f8, b4, f9 int32
	var dS, ga, lu, b5, dT, dU, b6, lv, b7, lw, lx, ly, lz, lA, aH, lB int32
	var lC, lD, lE, lF, b8, b9, ca, aI, gb, lG, lH, lI, lJ, lK, lL, lM int32
	var dV, lN, lO, gc, lP, lQ, X, gd, lR, lS, ge, gf, lT, lU, dW, lV int32
	var lW, lX, dX, dY, dZ, lY, d0, lZ, l5, l6, gg, gh, gi, gj, gk, l7 int32
	var l8, l9, ma, mb, mc, aJ, md, me, mf, mg, d1, d2, d3, d4, mh, mi int32
	var G, gl, cb, O, d5, mj, gm, mk, P, cc, ml, gn, mm, gp, gq, cd int32
	var gr, gs, gt, mn, ce, d6, cf, mo, cg, mp, mq, mr, ms, mt, aK, mu int32
	var mv, mw, mx, my, ch, ci, cj, aL, gu, mz, mA, mB, mC, mD, mE, mF int32
	var d7, mG, mH, gv, mI, mJ, Y, gw, mK, mL, gx, gy, mM, mN, d8, mO int32
	var mP, mQ, d9, ea, eb, mR, ec, mS, mT, mU, gz, gA, gB, gC, gD, mV int32
	var mW, mX, mY, mZ, m0, aM, m1, m2, m3, m4, aN, aO, aP, m5, m6, m7 int32
	var m8, m9, na, ck, nb, nc, nd, ne, aQ, gE, ed, cl, nf, ng, nh, ni int32
	var nj, nk, nl, gF, nm, nn, cm, no, gG, np, nq, w, nr, gH, gI, ns int32
	var nt, nu, nv, nw, nx, ny, nz, cn, nA, nB, nC, gJ, nD, co, nE, nF int32
	var nG, nH, nI, nJ, aR, nK, nL, nM, nN, nO, ee, cp, gK, ef, aS, nP int32
	var nQ, nR, nS, nT, nU, nV, gL, nW, nX, cq, nY, gM, nZ, n0, v, n1 int32
	var gN, gO, n2, n3, n4, n5, n6, n7, n8, n9, aT, oa, ob, oc, gP, od int32
	var eg, oe, cr, gQ, cs, ct, eh, gR, of, ei, gS, og, cu, cv, ej, cw int32
	var oh, oi, oj, ek, ok, Z, gT, gU, aa, cx, cy, cz, ol, gV, om, cA int32
	var cB, on, el, oo, op, em, oq, gW, or, cC, cD, os, en, ot, ou, eo int32
	var ov, Q, gX, ep, I, J, ab, ac, ow, ox, gY, oy, cE, cF, oz, oA int32
	var oB, eq, oC, gZ, oD, aU, aV, oE, oF, oG, er, oH, oI, g0, oJ, oK int32
	var ad, g1, ae, aW, aX, aY, aZ, oL, a0, oM, oN, oO, cG, cH, oP, cI int32
	var oQ, oR, oS, oT, oU, a1, oV, oW, oX, oY, oZ, cJ, cK, cL, a2, g2 int32
	var o0, o1, o2, o3, o4, o5, o6, es, o7, o8, g3, o9, pa, af, g4, pb int32
	var pc, g5, g6, pd, pe, et, pf, pg, ph, eu, ev, ew, pi, ex, pj, pk int32
	var pl, g7, g8, g9, ha, hb, pm, pn, po, pp, pq, pr, a3, ps, pt, pu int32
	var pv, pw, cM, hc, px, py, pz, cN, cO, pA, cP, pB, pC, pD, pE, pF int32
	var a4, pG, pH, pI, pJ, pK, cQ, cR, cS, a5, hd, pL, pM, pN, pO, pP int32
	var pQ, pR, ey, pS, pT, he, pU, pV, ag, hf, pW, pX, hg, hh, pY, pZ int32
	var ez, p0, p1, p2, eA, eB, eC, p3, eD, p4, p5, p6, hi, hj, hk, hl int32
	var hm, p7, p8, p9, qa, qb, qc, a6, qd, qe, qf, qg, qh, ah, hn, ai int32
	var a7, a8, a9, ba, qi, bb, qj, qk, ql, cT, cU, qm, cV, qn, qo, qp int32
	var qq, qr, bc, qs, qt, qu, qv, qw, cW, cX, cY, bd, ho, qx, qy, qz int32
	var qA, qB, qC, qD, eE, qE, qF, hp, qG, qH, aj, hq, qI, qJ, hr, hs int32
	var qK, qL, eF, qM, qN, qO, eG, eH, eI, qP, eJ, qQ, qR, qS, ht, hu int32
	var hv, hw, hx, qT, qU, qV, qW, qX, qY, be, qZ, q0, q1, q2, q3, cZ int32
	var hy, q4, q5, q6, c0, c1, q7, c2, q8, q9, ra, rb, rc, bf, rd, re int32
	var rf, rg, rh, c3, c4, c5, bg, hz, ri, rj, rk, rl, rm, rn, ro, eK int32
	var rp, rq, hA, rr, rs, ak, hB, rt, ru, hC, hD, rv, rw, eL, rx, ry int32
	var rz, eM, eN, eO, rA, eP, rB, rC, rD, hE, hF, hG, hH, hI, rE, rF int32
	var rG, rH, rI, rJ, bh, rK, rL, rM, rN, rO, al, hJ, am, bi, bj, bk int32
	var bl, rP, bm, rQ, rR, rS, c6, c7, rT, c8, rU, rV, rW, rX, rY, bn int32
	var rZ, r0, r1, r2, r3, c9, da, db, bo, hK, r4, r5, r6, r7, r8, r9 int32
	var sa, eQ, sb, sc, hL, sd, se, an, hM, sf, sg, hN, hO, sh, si, eR int32
	var sj, sk, sl, eS, eT, eU, sm, eV, sn, so, sp, hP, hQ, hR, hS, hT int32
	var sq, sr, ss, st, su, sv, bp, sw, sx, sy, sz, sA, dc, hU, sB, sC int32
	var sD, dd, de, sE, df, sF, sG, sH, sI, sJ, bq, sK, sL, sM, sN, sO int32
	var dg, dh, di, br, hV, sP, sQ, sR, sS, sT, sU, sV, eW, sW, sX, hW int32
	var sY, sZ, ao, hX, s0, s1, hY, hZ, s2, s3, eX, s4, s5, s6, eY, eZ int32
	var e0, s7, e1, s8, s9, ta, h0, h1, h2, h3, h4, tb, tc, td, te, tf int32
	var tg, bs, th, ti, tj, tk, tl, ap, h5, aq, bt, bu, bv, bw, tm, e2 int32
	var tn, to, dj, dk, tp, dl, tq, tr, ts, tt, tu, bx, tv, tw, tx, ty int32
	var tz, dm, dn, do, by, h6, tA, tB, tC, tD, tE, tF, tG, e3, tH, tI int32
	var h7, tJ, tK, ar, h8, tL, tM, h9, ia, tN, tO, e4, tP, tQ, tR, e5 int32
	var e6, e7, tS, e8, tT, tU, tV, ib, ic, id, ie, ig, tW, tX, tY, tZ int32
	var t0, t1, bz, t2, t3, t4, t5, y, z, A, B, C, x, D, E, t6 int32
	var dp, ih, ii, ij, ik, e9, il, im, t7, t8, t9, fa, fb, ua, dq, ub int32
	var uc, ud, ue, uf, bA, ug, uh, ui, uj, uk, dr, ds, dt, bB, in, ul int32
	var um, un, uo, up, uq, ur, fc, us, ut, io, uu, uv, as, ip, uw, ux int32
	var iq, ir, uy, uz, fd, uA, uB, uC, fe, ff, fg, uD, fh, uE, uF, uG int32
	var is, it, iu, iv, iw, uH, uI, uJ, uK, uL, uM, bC, uN, uO, uP, uQ int32
	var uR, f, g, h, i, j, k, l, n, o, uS, uT, uU, uV, uW, uX int32
	var K, uY, uZ, u0 int32
	var ix, u1, u2, iy, u3, u4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jx, kr, lc, lZ, mS, pj, p4, qQ, rB, sn, s8, tT, uE
	L = 0
	iz = m.G1
	if iz == 2 {
		goto Z
	}
	p = l0
	N = l1
	d = l2
	q = l3
	r = l4
	fi = L
	fj = L
	du = L
aa:
	iM = m.G1
	if iM == 2 {
		goto ab
	}
	e = L
ac:
	iT = m.G1
	if iT == 0 {
		goto ad
	}
	bD = fi
	bE = fj
ae:
	iU = m.G1
	if iU == 0 {
		goto af
	}
	at = N
	c = bD
	bH = bE
	dv = du
ag:
	iW = m.G1
	if iW == 0 {
		goto ah
	}
	bI = at
	bJ = bH
	dx = dv
ai:
	i3 = m.G1
	fu = 0
	if base.B2i32(i3 == fu)|base.B2i32(e == fu) != 0 {
		goto aj
	}
ak:
	jK = m.G1
	if jK == 0 {
		goto al
	}
	fF = bI
am:
	ay = fF
	t = bJ
	s = dx
c:
	jM = m.G1
	if jM != 0 {
		goto an
	}
	u = ay&127 - 1
ao:
	jN = m.G1
	if jN == 0 {
		goto ap
	}
	bO = u
	bP = t
aq:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 1) != 0 {
		goto ar
	}
	dE = p
as:
	jS = m.G1
	if jS == 0 {
		goto at
	}
	S = dE
	fI = bO
	az = bP
au:
	jT = m.G1
	if jT != 0 {
		goto av
	}
	aA = d - 1
aw:
	jU = m.G1
	if jU == 0 {
		goto ax
	}
	bQ = S
	bR = aA
ay:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(e == 2) != 0 {
		goto az
	}
aA:
	kE = m.G1
	if kE == 0 {
		goto aB
	}
	bW = bQ
	fT = bR
aC:
	kF = m.G1
	if kF == 0 {
		goto aD
	}
	bX = bW
	bY = fT
aE:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(e == 3) != 0 {
		goto aF
	}
aG:
	lp = m.G1
	if lp == 0 {
		goto aH
	}
	V = bX
	f4 = bY
	dR = az
aI:
	lq = m.G1
	if lq == 0 {
		goto aJ
	}
	W = f4
	b3 = q
aK:
	ls = m.G1
	if ls == 0 {
		goto aL
	}
	b5 = V
	dT = d
	dU = b3
	b6 = dR
aM:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(e == 4) != 0 {
		goto aN
	}
aO:
	d1 = b5
	d2 = dT
	d3 = dU
	d4 = b6
f:
	mh = m.G1
	if mh == 0 {
		goto aP
	}
	G = d1
	gl = W
	cb = d2
	O = d3
	d5 = d4
aQ:
	mj = m.G1
	if mj == 0 {
		goto aR
	}
	P = gl
	cc = r
aS:
	ml = m.G1
	if ml == 0 {
		goto aT
	}
	ce = cb
	d6 = cc
	cf = d5
aU:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(e == 5) != 0 {
		goto aV
	}
aW:
	aN = ce
	aO = d6
	aP = cf
g:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(e == 6) != 0 {
		goto aX
	}
	co = P
aY:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(e == 7) != 0 {
		goto aZ
	}
	eg = G
a0:
	oe = m.G1
	if oe == 0 {
		goto a1
	}
	cr = eg
	gQ = co
	cs = aN
	ct = O
	eh = aO
	gR = aP
a2:
	of = m.G1
	if of == 0 {
		goto a3
	}
	cu = gQ
	cv = eh
	ej = gR
	cw = s
a4:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(e == 8) != 0 {
		goto a5
	}
	ek = cr
a6:
	ok = m.G1
	if ok == 0 {
		goto a7
	}
	Z = ek
	gT = cu
	gU = cs
	aa = ct
	cx = cv
	cy = ej
	cz = cw
a8:
	ol = m.G1
	if ol == 0 {
		goto a9
	}
	cA = gT
	cB = gU
ba:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(e == 9) != 0 {
		goto bb
	}
	em = cB
bc:
	oq = m.G1
	if oq == 0 {
		goto bd
	}
	cC = cA
	cD = em
be:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(e == 10) != 0 {
		goto bf
	}
	eo = Z
bg:
	ov = m.G1
	if ov == 0 {
		goto bh
	}
	Q = eo
	gX = cC
	ep = cD
	I = aa
	J = cx
	ab = cy
	ac = cz
bi:
	ow = m.G1
	if ow == 0 {
		goto bj
	}
	cE = gX
	cF = ep
bk:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(e == 11) != 0 {
		goto bl
	}
	eq = cF
bm:
	oC = m.G1
	if oC == 0 {
		goto bn
	}
	aU = cE
	aV = eq
bo:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(e == 12) != 0 {
		goto bp
	}
	er = Q
bq:
	oH = m.G1
	if oH == 0 {
		goto br
	}
	ad = er
	g1 = aU
	ae = aV
	aW = I
	aX = J
	aY = ab
	aZ = ac
bs:
	oL = m.G1
	if oL != 0 {
		goto bt
	}
	a0 = ae - 1
bu:
	oM = m.G1
	if oM == 0 {
		goto bv
	}
	cG = ad
	cH = a0
bw:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(e == 13) != 0 {
		goto bx
	}
by:
	pw = m.G1
	if pw == 0 {
		goto bz
	}
	cM = cG
	hc = cH
bA:
	px = m.G1
	if px == 0 {
		goto bB
	}
	cN = cM
	cO = hc
bC:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(e == 14) != 0 {
		goto bD
	}
bE:
	qh = m.G1
	if qh == 0 {
		goto bF
	}
	ah = cN
	hn = cO
	ai = ae
	a7 = aW
	a8 = aX
	a9 = aY
	ba = aZ
bG:
	qi = m.G1
	if qi != 0 {
		goto bH
	}
	bb = ai - 1
bI:
	qj = m.G1
	if qj == 0 {
		goto bJ
	}
	cT = ah
	cU = bb
bK:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(e == 15) != 0 {
		goto bL
	}
bM:
	q3 = m.G1
	if q3 == 0 {
		goto bN
	}
	cZ = cT
	hy = cU
bO:
	q4 = m.G1
	if q4 == 0 {
		goto bP
	}
	c0 = cZ
	c1 = hy
bQ:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(e == 16) != 0 {
		goto bR
	}
bS:
	rO = m.G1
	if rO == 0 {
		goto bT
	}
	al = c0
	hJ = c1
	am = ai
	bi = a7
	bj = a8
	bk = a9
	bl = ba
bU:
	rP = m.G1
	if rP != 0 {
		goto bV
	}
	bm = am - 1
bW:
	rQ = m.G1
	if rQ == 0 {
		goto bX
	}
	c6 = al
	c7 = bm
bY:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 17) != 0 {
		goto bZ
	}
b0:
	sA = m.G1
	if sA == 0 {
		goto b1
	}
	dc = c6
	hU = c7
b2:
	sB = m.G1
	if sB == 0 {
		goto b3
	}
	dd = dc
	de = hU
b4:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(e == 18) != 0 {
		goto b5
	}
b6:
	tl = m.G1
	if tl == 0 {
		goto b7
	}
	ap = dd
	h5 = de
	aq = am
	bt = bi
	bu = bj
	bv = bk
	bw = bl
b8:
	tm = m.G1
	if tm == 0 {
		goto b9
	}
	dj = ap
	dk = h5
ca:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(e == 19) != 0 {
		goto cb
	}
cc:
	y = dj
	z = dk
	A = aq
	B = bt
	C = bu
	x = c
	D = bv
	E = bw
b:
	t6 = m.G1
	if t6 == 0 {
		goto cd
	}
	dp = y
	ih = z
	ii = A
	ij = B
	ik = C
	e9 = x
	il = D
	im = E
ce:
	t7 = m.G1
	if t7 == 0 {
		goto cf
	}
	fa = dp
	fb = ih
cg:
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(e == 20) != 0 {
		goto ch
	}
ci:
	uR = m.G1
	if uR == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 32
	iD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(H)))
	iF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(H)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(H)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(H)+24))
	iK = *(*int32)(unsafe.Add(a, uint32(H)+28))
	iL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p = iE
	N = iL
	d = iF
	q = iG
	r = iH
	fi = iI
	fj = iJ
	du = iK
	goto aa
a:
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = o
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 4
	uX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = n
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + 32
	m.StepsLeft = b
	return 0
ab:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	e = iS
	goto ac
ad:
	fk = 0
	bD = fk
	bE = base.B2i32(N == fk)
	goto ae
af:
	if bE != 0 {
		y = p
		z = N
		A = d
		B = q
		C = r
		x = bD
		D = bE
		E = du
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	fl = base.B2i32(bF&32512 == 17920)
	if bF&32512 == 17920 {
		goto ck
	}
	fm = bF
	fn = N
cl:
	fo = int32(uint32(fm) >> 8)
	at = fo
	c = fn
	bH = base.B2i32(6 < uint32(fo&127-24))
	dv = fl
	goto ag
ck:
	bG = *(*int32)(unsafe.Add(a, uint32(N+24)))
	if bG == 0 {
		y = p
		z = bG
		A = d
		B = q
		C = r
		x = bD
		D = bF
		E = fl
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bG)))
	fm = iV
	fn = bG
	goto cl
ah:
	if bH != 0 {
		ay = at
		t = bH
		s = dv
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+28)))
	iX = base.B2i32(F == 0)
	if F == 0 {
		ay = at
		t = F
		s = iX
		goto c
	}
	if F == 0 {
		au = 1
		goto d
	}
	fp = 0
	iY = *(*int32)(unsafe.Add(a, uint32(F)))
	switch int32(uint32(iY)>>8)&127 - 43 {
	case 0:
		fr = F
		goto h
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto e
	case 2:
		goto cm
	default:
		au = fp
	}
d:
	ft = base.B2i32(au == 0)
	if au == 0 {
		ay = at
		t = F
		s = ft
		goto c
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(F)))
	i2 = *(*int32)(unsafe.Add(a, uint32(p+120)))
	bI = i2
	bJ = i1 >> 15
	dx = ft
	goto ai
e:
	au = 1
	goto d
h:
	dw = fr
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dw+24)))
	m.StepsLeft = b - 1
	i0 = Fn4347(m, iZ)
	a = m.M
	b = m.StepsLeft
	if i0 == 0 {
		au = fp
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(dw+32)))
	if fs != 0 {
		dw = fs
		goto cn
	}
	goto e
cm:
	fq = *(*int32)(unsafe.Add(a, uint32(F+24)))
	if fq == 0 {
		goto e
	}
	fr = fq
	goto h
aj:
	bK = 0
	i4 = m.G1
	if i4 == 2 {
		goto co
	}
	bL = bI
	bM = bJ
	bN = 16904396
	aw = bK
	fv = bK
cp:
	je = m.G1
	if je == 2 {
		goto cq
	}
	dy = bK
cr:
	jl = m.G1
	if jl == 0 {
		goto cs
	}
	R = fv
	fx = bK
ct:
	jp = m.G1
	if jp == 0 {
		goto cu
	}
cv:
	jq = m.G1
	fy = 0
	if base.B2i32(jq == fy)|base.B2i32(dy == fy) != 0 {
		goto cw
	}
	dz = aw
cx:
	jt = m.G1
	if jt == 0 {
		goto cy
	}
	dA = bL
	dB = bM
	dC = bN
cz:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(dy == 1) != 0 {
		goto cA
	}
i:
	jz = m.G1
	if jz == 0 {
		goto cB
	}
j:
	jJ = m.G1
	if jJ == 1 {
		f = p
		g = bI
		h = d
		i = q
		j = r
		k = c
		l = bJ
		n = dx
		o = 0
		goto a
	}
	goto ak
co:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 20
	i8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ja = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bL = i9
	bM = ja
	bN = jb
	aw = jc
	fv = jd
	goto cp
k:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = fE
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fA
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = fD
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = R
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 20
	goto j
cq:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	dy = jk
	goto cr
cs:
	jm = m.G0
	fw = jm - 16
	m.G0 = fw
	m.StepsLeft = b - 1
	jn = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	R = fw
	fx = base.B2i32(jo == 2)
	goto ct
cu:
	if fx != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	goto cv
cw:
	fz = 0
	m.StepsLeft = b - 1
	jr = Fn2318(m, fz, bL, bM, bN, aw)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		fA = bL
		fB = bM
		fC = bN
		fD = aw
		fE = fz
		goto k
	}
	dz = jr
	goto cx
cy:
	ju = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dz
	jv = *(*int32)(unsafe.Add(a, _consts[20]))
	dA = jv
	dB = R + 12
	dC = ju
	goto cz
cA:
	dD = 1
	m.StepsLeft = b - 1
	jx = Fn6250(m, dC, dA, dD, dB)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == dD {
		fA = dA
		fB = dB
		fC = dC
		fD = dz
		fE = dD
		goto k
	}
	goto i
cB:
	m.G0 = R + 16
	goto j
al:
	jL = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = int32(uint32(jL) >> 8)
	goto am
an:
	u = ay
	goto ao
ap:
	switch u {
	case 0:
		cr = p
		gQ = u
		cs = d
		ct = q
		eh = r
		gR = t
		goto a2
	default:
		y = p
		z = u
		A = d
		B = q
		C = r
		x = c
		D = t
		E = s
		goto b
	case 17:
	case 21, 22:
		Z = p
		gT = u
		gU = d
		aa = q
		cx = r
		cy = t
		cz = s
		goto a8
	case 58, 59, 60, 61:
		ap = p
		h5 = u
		aq = d
		bt = q
		bu = r
		bv = t
		bw = s
		goto b8
	case 62, 63, 66, 109:
		S = p
		fI = u
		az = t
		goto au
	case 67:
		V = p
		f4 = u
		dR = t
		goto aI
	case 68:
		G = p
		gl = u
		cb = d
		O = q
		d5 = t
		goto aQ
	case 89, 90:
		Q = p
		gX = u
		ep = d
		I = q
		J = r
		ab = t
		ac = s
		goto bi
	case 100, 101:
		ad = p
		g1 = u
		ae = d
		aW = q
		aX = r
		aY = t
		aZ = s
		goto bs
	case 108:
		ah = p
		hn = u
		ai = d
		a7 = q
		a8 = r
		a9 = t
		ba = s
		goto bG
	case 110:
		al = p
		hJ = u
		am = d
		bi = q
		bj = r
		bk = t
		bl = s
		goto bU
	}
	fG = c + 24
	jO = *(*int32)(unsafe.Add(a, uint32(fG)))
	bO = fG
	bP = jO
	goto aq
ar:
	m.StepsLeft = b - 1
	jQ = Fn4182(m, p, bP, d, q, r)
	a = m.M
	b = m.StepsLeft
	fH = 1
	jR = m.G1
	if jR == fH {
		f = p
		g = bO
		h = d
		i = q
		j = r
		k = c
		l = bP
		n = s
		o = fH
		goto a
	}
	dE = jQ
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dE
	m.StepsLeft = b
	return c
av:
	aA = fI
	goto aw
ax:
	switch aA {
	case 0:
	case 1:
		bW = S
		fT = aA
		goto aC
	default:
		y = S
		z = aA
		A = d
		B = q
		C = r
		x = c
		D = az
		E = s
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(S+120)))
	jW = *(*int32)(unsafe.Add(a, uint32(S+116)))
	bQ = jW
	bR = jV
	goto ay
az:
	bS = 0
	jY = m.G1
	if jY == 2 {
		goto cC
	}
	bT = bR
	bU = bQ
	bV = 16822752
	aC = bS
	fJ = bS
cD:
	j8 = m.G1
	if j8 == 2 {
		goto cE
	}
	dF = bS
cF:
	kf = m.G1
	if kf == 0 {
		goto cG
	}
	T = fJ
	fL = bS
cH:
	kj = m.G1
	if kj == 0 {
		goto cI
	}
cJ:
	kk = m.G1
	fM = 0
	if base.B2i32(kk == fM)|base.B2i32(dF == fM) != 0 {
		goto cK
	}
	dG = aC
cL:
	kn = m.G1
	if kn == 0 {
		goto cM
	}
	dH = bT
	dI = bU
	dJ = bV
cN:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(dF == 1) != 0 {
		goto cO
	}
l:
	kt = m.G1
	if kt == 0 {
		goto cP
	}
m:
	kD = m.G1
	if kD == 1 {
		f = bQ
		g = bR
		h = d
		i = q
		j = r
		k = c
		l = az
		n = s
		o = 2
		goto a
	}
	goto aA
cC:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 20
	j2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bT = j3
	bU = j4
	bV = j5
	aC = j6
	fJ = j7
	goto cD
n:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = fS
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = fO
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = T
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 20
	goto m
cE:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	dF = ke
	goto cF
cG:
	kg = m.G0
	fK = kg - 16
	m.G0 = fK
	m.StepsLeft = b - 1
	kh = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	T = fK
	fL = base.B2i32(ki == 2)
	goto cH
cI:
	if fL != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aC
	goto cJ
cK:
	fN = 0
	m.StepsLeft = b - 1
	kl = Fn2318(m, fN, bT, bU, bV, aC)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		fO = bT
		fP = bU
		fQ = bV
		fR = aC
		fS = fN
		goto n
	}
	dG = kl
	goto cL
cM:
	ko = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dG
	kp = *(*int32)(unsafe.Add(a, _consts[20]))
	dH = kp
	dI = T + 12
	dJ = ko
	goto cN
cO:
	dK = 1
	m.StepsLeft = b - 1
	kr = Fn6250(m, dJ, dH, dK, dI)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == dK {
		fO = dH
		fP = dI
		fQ = dJ
		fR = dG
		fS = dK
		goto n
	}
	goto l
cP:
	m.G0 = T + 16
	goto m
aB:
	m.StepsLeft = b
	return c
aD:
	kG = *(*int32)(unsafe.Add(a, uint32(bW+120)))
	kH = *(*int32)(unsafe.Add(a, uint32(bW+116)))
	bX = kH
	bY = kG
	goto aE
aF:
	bZ = 0
	kJ = m.G1
	if kJ == 2 {
		goto cQ
	}
	b0 = bY
	b1 = bX
	b2 = 16818122
	aF = bZ
	fU = bZ
cR:
	kT = m.G1
	if kT == 2 {
		goto cS
	}
	dL = bZ
cT:
	k0 = m.G1
	if k0 == 0 {
		goto cU
	}
	U = fU
	fW = bZ
cV:
	k4 = m.G1
	if k4 == 0 {
		goto cW
	}
cX:
	k5 = m.G1
	fX = 0
	if base.B2i32(k5 == fX)|base.B2i32(dL == fX) != 0 {
		goto cY
	}
	dM = aF
cZ:
	k8 = m.G1
	if k8 == 0 {
		goto c0
	}
	dN = b0
	dO = b1
	dP = b2
c1:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(dL == 1) != 0 {
		goto c2
	}
o:
	le = m.G1
	if le == 0 {
		goto c3
	}
p:
	lo = m.G1
	if lo == 1 {
		f = bX
		g = bY
		h = d
		i = q
		j = r
		k = c
		l = az
		n = s
		o = 3
		goto a
	}
	goto aG
cQ:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 20
	kN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(aE)))
	kP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	b0 = kO
	b1 = kP
	b2 = kQ
	aF = kR
	fU = kS
	goto cR
q:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = f3
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = fZ
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = U
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 20
	goto p
cS:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	dL = kZ
	goto cT
cU:
	k1 = m.G0
	fV = k1 - 16
	m.G0 = fV
	m.StepsLeft = b - 1
	k2 = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	U = fV
	fW = base.B2i32(k3 == 2)
	goto cV
cW:
	if fW != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aF
	goto cX
cY:
	fY = 0
	m.StepsLeft = b - 1
	k6 = Fn2318(m, fY, b0, b1, b2, aF)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		fZ = b0
		f0 = b1
		f1 = b2
		f2 = aF
		f3 = fY
		goto q
	}
	dM = k6
	goto cZ
c0:
	k9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dM
	la = *(*int32)(unsafe.Add(a, _consts[20]))
	dN = la
	dO = U + 12
	dP = k9
	goto c1
c2:
	dQ = 1
	m.StepsLeft = b - 1
	lc = Fn6250(m, dP, dN, dQ, dO)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == dQ {
		fZ = dN
		f0 = dO
		f1 = dP
		f2 = dM
		f3 = dQ
		goto q
	}
	goto o
c3:
	m.G0 = U + 16
	goto p
aH:
	m.StepsLeft = b
	return c
aJ:
	f5 = *(*int32)(unsafe.Add(a, uint32(V+120)))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	W = f5
	b3 = base.B2i32(lr != 45)
	goto aK
aL:
	if b3 != 0 {
		b4 = b3
		goto r
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	lt = base.B2i32(f6 != 101)
	if f6 != 101 {
		b4 = lt
		goto r
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	f8 = base.B2i32(f7 == 0)
	if f7 == 0 {
		d1 = V
		d2 = d
		d3 = f8
		d4 = dR
		goto f
	}
	b4 = f8
r:
	f9 = 16822697
	dS = d - 1
	switch dS {
	case 0:
		ga = f9
	case 1:
		goto c4
	default:
		d1 = V
		d2 = dS
		d3 = b4
		d4 = f9
		goto f
	}
c5:
	lu = *(*int32)(unsafe.Add(a, uint32(V+116)))
	b5 = lu
	dT = dS
	dU = b4
	b6 = ga
	goto aM
c4:
	ga = 16818038
	goto c5
aN:
	b7 = 0
	lw = m.G1
	if lw == 2 {
		goto c6
	}
	b8 = W
	b9 = b5
	ca = b6
	aI = b7
	gb = b7
c7:
	lG = m.G1
	if lG == 2 {
		goto c8
	}
	dV = b7
c9:
	lN = m.G1
	if lN == 0 {
		goto da
	}
	X = gb
	gd = b7
db:
	lR = m.G1
	if lR == 0 {
		goto dc
	}
dd:
	lS = m.G1
	ge = 0
	if base.B2i32(lS == ge)|base.B2i32(dV == ge) != 0 {
		goto de
	}
	dW = aI
df:
	lV = m.G1
	if lV == 0 {
		goto dg
	}
	dX = b8
	dY = b9
	dZ = ca
dh:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(dV == 1) != 0 {
		goto di
	}
s:
	l6 = m.G1
	if l6 == 0 {
		goto dj
	}
t:
	mg = m.G1
	if mg == 1 {
		f = b5
		g = W
		h = dT
		i = dU
		j = r
		k = c
		l = b6
		n = s
		o = 4
		goto a
	}
	goto aO
c6:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 20
	lA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(aH)))
	lC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	b8 = lB
	b9 = lC
	ca = lD
	aI = lE
	gb = lF
	goto c7
u:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = gk
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gg
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = X
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 20
	goto t
c8:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	dV = lM
	goto c9
da:
	lO = m.G0
	gc = lO - 16
	m.G0 = gc
	m.StepsLeft = b - 1
	lP = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	X = gc
	gd = base.B2i32(lQ == 2)
	goto db
dc:
	if gd != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aI
	goto dd
de:
	gf = 0
	m.StepsLeft = b - 1
	lT = Fn2318(m, gf, b8, b9, ca, aI)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		gg = b8
		gh = b9
		gi = ca
		gj = aI
		gk = gf
		goto u
	}
	dW = lT
	goto df
dg:
	lW = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dW
	lX = *(*int32)(unsafe.Add(a, _consts[20]))
	dX = lX
	dY = X + 12
	dZ = lW
	goto dh
di:
	d0 = 1
	m.StepsLeft = b - 1
	lZ = Fn6250(m, dZ, dX, d0, dY)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == d0 {
		gg = dX
		gh = dY
		gi = dZ
		gj = dW
		gk = d0
		goto u
	}
	goto s
dj:
	m.G0 = X + 16
	goto t
aP:
	mi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mi&-32513 | 14336
	m.StepsLeft = b
	return c
aR:
	gm = *(*int32)(unsafe.Add(a, uint32(G+120)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	P = gm
	cc = base.B2i32(mk != 45)
	goto aS
aT:
	if cc != 0 {
		cd = cc
		goto v
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	mm = base.B2i32(gn != 101)
	if gn != 101 {
		cd = mm
		goto v
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	gq = base.B2i32(gp == 0)
	if gp == 0 {
		aN = cb
		aO = gq
		aP = d5
		goto g
	}
	cd = gq
v:
	gr = 16822697
	gs = cb - 1
	switch gs {
	case 0:
		gt = gr
	case 1:
		goto dk
	default:
		aN = gs
		aO = cd
		aP = gr
		goto g
	}
dl:
	mn = *(*int32)(unsafe.Add(a, uint32(G+116)))
	ce = mn
	d6 = cd
	cf = gt
	goto aU
dk:
	gt = 16818038
	goto dl
aV:
	cg = 0
	mp = m.G1
	if mp == 2 {
		goto dm
	}
	ch = P
	ci = ce
	cj = cf
	aL = cg
	gu = cg
dn:
	mz = m.G1
	if mz == 2 {
		goto do
	}
	d7 = cg
dp:
	mG = m.G1
	if mG == 0 {
		goto dq
	}
	Y = gu
	gw = cg
dr:
	mK = m.G1
	if mK == 0 {
		goto ds
	}
dt:
	mL = m.G1
	gx = 0
	if base.B2i32(mL == gx)|base.B2i32(d7 == gx) != 0 {
		goto du
	}
	d8 = aL
dv:
	mO = m.G1
	if mO == 0 {
		goto dw
	}
	d9 = ch
	ea = ci
	eb = cj
dx:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(d7 == 1) != 0 {
		goto dy
	}
w:
	mU = m.G1
	if mU == 0 {
		goto dz
	}
x:
	m4 = m.G1
	if m4 == 1 {
		f = G
		g = P
		h = ce
		i = O
		j = d6
		k = c
		l = cf
		n = s
		o = 5
		goto a
	}
	goto aW
dm:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 20
	mt = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(aK)))
	mv = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	my = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	ch = mu
	ci = mv
	cj = mw
	aL = mx
	gu = my
	goto dn
y:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = gD
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = gz
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = gB
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = gC
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = Y
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 20
	goto x
do:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	d7 = mF
	goto dp
dq:
	mH = m.G0
	gv = mH - 16
	m.G0 = gv
	m.StepsLeft = b - 1
	mI = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	Y = gv
	gw = base.B2i32(mJ&-3 == 0)
	goto dr
ds:
	if gw != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aL
	goto dt
du:
	gy = 0
	m.StepsLeft = b - 1
	mM = Fn2318(m, gy, ch, ci, cj, aL)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		gz = ch
		gA = ci
		gB = cj
		gC = aL
		gD = gy
		goto y
	}
	d8 = mM
	goto dv
dw:
	mP = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d8
	mQ = *(*int32)(unsafe.Add(a, _consts[20]))
	d9 = mQ
	ea = Y + 12
	eb = mP
	goto dx
dy:
	ec = 1
	m.StepsLeft = b - 1
	mS = Fn6250(m, eb, d9, ec, ea)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == ec {
		gz = d9
		gA = ea
		gB = eb
		gC = d8
		gD = ec
		goto y
	}
	goto w
dz:
	m.G0 = Y + 16
	goto x
aX:
	m6 = m.G1
	if m6 == 2 {
		goto dA
	}
	aQ = O
	gE = L
	ed = 3895
	cl = G
dB:
	nf = m.G1
	if nf == 2 {
		goto dC
	}
	gF = L
dD:
	nm = m.G1
	if nm == 0 {
		goto dE
	}
	cm = gE
dF:
	no = m.G1
	gG = 0
	if base.B2i32(no == gG)|base.B2i32(gF == gG) != 0 {
		goto dG
	}
	w = cm
dH:
	nr = m.G1
	if nr == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nD = m.G1
	if nD == 1 {
		f = G
		g = P
		h = aN
		i = O
		j = aO
		k = c
		l = aP
		n = s
		o = 6
		goto a
	}
	co = gJ
	goto aY
dA:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 16
	na = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(ck)))
	nc = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aQ = nd
	gE = ne
	ed = nc
	cl = nb
	goto dB
dJ:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = 0
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cl
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = cm
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 16
	gJ = 0
	goto z
dC:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	gF = nl
	goto dD
dE:
	nn = *(*int32)(unsafe.Add(a, uint32(cl+172)))
	cm = nn
	goto dF
dG:
	m.StepsLeft = b - 1
	np = Fn3848(m, cm, 50, 28)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		goto dJ
	}
	w = np
	goto dH
dI:
	ix = 0
	*(*int64)(unsafe.Add(a, uint32(w+4))) = ix
	*(*int64)(unsafe.Add(a, uint32(w+12))) = ix
	*(*int32)(unsafe.Add(a, uint32(w+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = 12800
	u1 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(w+12))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(w+4))) = u2
	*(*int32)(unsafe.Add(a, uint32(w+24))) = ed
	gH = cl + 176
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = gI
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI + 1
	ns = *(*int32)(unsafe.Add(a, uint32(w)))
	nt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ns&32767 | nt<<15
	gJ = w
	goto z
aZ:
	nF = m.G1
	if nF == 2 {
		goto dK
	}
	ee = c
	cp = G
	gK = L
	ef = co
	aS = O
dL:
	nP = m.G1
	if nP == 2 {
		goto dM
	}
	gL = 0
dN:
	nW = m.G1
	if nW == 0 {
		goto dO
	}
	cq = gK
dP:
	nY = m.G1
	gM = 0
	if base.B2i32(nY == gM)|base.B2i32(gL == gM) != 0 {
		goto dQ
	}
	v = cq
dR:
	n1 = m.G1
	if n1 == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	od = m.G1
	if od == 1 {
		f = G
		g = co
		h = aN
		i = O
		j = aO
		k = c
		l = aP
		n = s
		o = 7
		goto a
	}
	eg = gP
	goto a0
dK:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 20
	nJ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(aR)))
	nL = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	nO = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ee = nL
	cp = nK
	gK = nO
	ef = nM
	aS = nN
	goto dL
dT:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = 0
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cp
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = cq
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 20
	gP = 0
	goto A
dM:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	gL = nV
	goto dN
dO:
	nX = *(*int32)(unsafe.Add(a, uint32(cp+172)))
	cq = nX
	goto dP
dQ:
	m.StepsLeft = b - 1
	nZ = Fn3848(m, cq, 57, 36)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto dT
	}
	v = nZ
	goto dR
dS:
	iy = 0
	*(*int64)(unsafe.Add(a, uint32(v+4))) = iy
	*(*int64)(unsafe.Add(a, uint32(v+12))) = iy
	*(*int32)(unsafe.Add(a, uint32(v+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = 14592
	u3 = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(v+12))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(v+4))) = u4
	*(*int32)(unsafe.Add(a, uint32(v+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+28))) = ef
	*(*int32)(unsafe.Add(a, uint32(v+24))) = ee
	gN = cp + 176
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(v+20))) = gO
	*(*int32)(unsafe.Add(a, uint32(gN))) = gO + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(v)))
	n3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n2&32767 | n3<<15
	gP = v
	goto A
a1:
	m.StepsLeft = b
	return eg
a3:
	ei = *(*int32)(unsafe.Add(a, uint32(c+28)))
	gS = ei + 24
	og = *(*int32)(unsafe.Add(a, uint32(gS)))
	cu = gS
	cv = base.B2i32(c == ei) & eh
	ej = ei
	cw = og
	goto a4
a5:
	m.StepsLeft = b - 1
	oi = Fn4182(m, cr, cw, cs, ct, cv)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		f = cr
		g = cu
		h = cs
		i = ct
		j = cv
		k = c
		l = ej
		n = cw
		o = 8
		goto a
	}
	ek = oi
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ek
	m.StepsLeft = b
	return c
a9:
	gV = c + 24
	om = *(*int32)(unsafe.Add(a, uint32(gV)))
	cA = gV
	cB = om
	goto ba
bb:
	el = 1
	m.StepsLeft = b - 1
	oo = Fn4182(m, Z, cB, el, aa, el)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == el {
		f = Z
		g = cA
		h = cB
		i = aa
		j = cx
		k = c
		l = cy
		n = cz
		o = 9
		goto a
	}
	em = oo
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(cA))) = em
	gW = c + 28
	or = *(*int32)(unsafe.Add(a, uint32(gW)))
	cC = gW
	cD = or
	goto be
bf:
	en = 1
	m.StepsLeft = b - 1
	ot = Fn4182(m, Z, cD, en, aa, en)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == en {
		f = Z
		g = cC
		h = cD
		i = aa
		j = cx
		k = c
		l = cy
		n = cz
		o = 10
		goto a
	}
	eo = ot
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(cC))) = eo
	m.StepsLeft = b
	return c
bj:
	ox = base.B2i32(J == 0)
	if J == 0 {
		y = Q
		z = ox
		A = ep
		B = I
		C = J
		x = c
		D = ab
		E = ac
		goto b
	}
	gY = c + 24
	oy = *(*int32)(unsafe.Add(a, uint32(gY)))
	cE = gY
	cF = oy
	goto bk
bl:
	m.StepsLeft = b - 1
	oA = Fn4348(m, Q, cF, I)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		f = Q
		g = cE
		h = cF
		i = I
		j = J
		k = c
		l = ab
		n = ac
		o = 11
		goto a
	}
	eq = oA
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(cE))) = eq
	gZ = c + 28
	oD = *(*int32)(unsafe.Add(a, uint32(gZ)))
	aU = gZ
	aV = oD
	goto bo
bp:
	m.StepsLeft = b - 1
	oF = Fn4348(m, Q, aV, I)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		f = Q
		g = aU
		h = aV
		i = I
		j = J
		k = c
		l = ab
		n = ac
		o = 12
		goto a
	}
	er = oF
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(aU))) = er
	oI = *(*int32)(unsafe.Add(a, uint32(c)))
	g0 = int32(uint32(oI)>>8)&127 - 90
	switch g0 {
	case 0:
		goto dU
	case 1:
	default:
		y = g0
		z = aU
		A = aV
		B = I
		C = J
		x = c
		D = ab
		E = ac
		goto b
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = oK&-32513 | 23808
	m.StepsLeft = b
	return c
dU:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = oJ&-32513 | 23552
	m.StepsLeft = b
	return c
bt:
	a0 = g1
	goto bu
bv:
	switch a0 {
	case 0:
	case 1:
		cM = ad
		hc = a0
		goto bA
	default:
		y = ad
		z = a0
		A = ae
		B = aW
		C = aX
		x = c
		D = aY
		E = aZ
		goto b
	}
	oN = *(*int32)(unsafe.Add(a, uint32(ad+120)))
	oO = *(*int32)(unsafe.Add(a, uint32(ad+116)))
	cG = oO
	cH = oN
	goto bw
bx:
	cI = 0
	oQ = m.G1
	if oQ == 2 {
		goto dV
	}
	cJ = cH
	cK = cG
	cL = 16822724
	a2 = cI
	g2 = cI
dW:
	o0 = m.G1
	if o0 == 2 {
		goto dX
	}
	es = cI
dY:
	o7 = m.G1
	if o7 == 0 {
		goto dZ
	}
	af = g2
	g4 = cI
d0:
	pb = m.G1
	if pb == 0 {
		goto d1
	}
d2:
	pc = m.G1
	g5 = 0
	if base.B2i32(pc == g5)|base.B2i32(es == g5) != 0 {
		goto d3
	}
	et = a2
d4:
	pf = m.G1
	if pf == 0 {
		goto d5
	}
	eu = cJ
	ev = cK
	ew = cL
d6:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(es == 1) != 0 {
		goto d7
	}
B:
	pl = m.G1
	if pl == 0 {
		goto d8
	}
C:
	pv = m.G1
	if pv == 1 {
		f = cG
		g = cH
		h = ae
		i = aW
		j = aX
		k = c
		l = aY
		n = aZ
		o = 13
		goto a
	}
	goto by
dV:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 20
	oU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(a1)))
	oW = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	cJ = oV
	cK = oW
	cL = oX
	a2 = oY
	g2 = oZ
	goto dW
D:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = hb
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = g7
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ha
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = af
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 20
	goto C
dX:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	es = o6
	goto dY
dZ:
	o8 = m.G0
	g3 = o8 - 16
	m.G0 = g3
	m.StepsLeft = b - 1
	o9 = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	af = g3
	g4 = base.B2i32(pa&-3 == 0)
	goto d0
d1:
	if g4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a2
	goto d2
d3:
	g6 = 0
	m.StepsLeft = b - 1
	pd = Fn2318(m, g6, cJ, cK, cL, a2)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		g7 = cJ
		g8 = cK
		g9 = cL
		ha = a2
		hb = g6
		goto D
	}
	et = pd
	goto d4
d5:
	pg = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = et
	ph = *(*int32)(unsafe.Add(a, _consts[20]))
	eu = ph
	ev = af + 12
	ew = pg
	goto d6
d7:
	ex = 1
	m.StepsLeft = b - 1
	pj = Fn6250(m, ew, eu, ex, ev)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == ex {
		g7 = eu
		g8 = ev
		g9 = ew
		ha = et
		hb = ex
		goto D
	}
	goto B
d8:
	m.G0 = af + 16
	goto C
bz:
	m.StepsLeft = b
	return c
bB:
	py = *(*int32)(unsafe.Add(a, uint32(cM+120)))
	pz = *(*int32)(unsafe.Add(a, uint32(cM+116)))
	cN = pz
	cO = py
	goto bC
bD:
	cP = 0
	pB = m.G1
	if pB == 2 {
		goto d9
	}
	cQ = cO
	cR = cN
	cS = 16818094
	a5 = cP
	hd = cP
ea:
	pL = m.G1
	if pL == 2 {
		goto eb
	}
	ey = cP
ec:
	pS = m.G1
	if pS == 0 {
		goto ed
	}
	ag = hd
	hf = cP
ee:
	pW = m.G1
	if pW == 0 {
		goto ef
	}
eg:
	pX = m.G1
	hg = 0
	if base.B2i32(pX == hg)|base.B2i32(ey == hg) != 0 {
		goto eh
	}
	ez = a5
ei:
	p0 = m.G1
	if p0 == 0 {
		goto ej
	}
	eA = cQ
	eB = cR
	eC = cS
ek:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(ey == 1) != 0 {
		goto el
	}
E:
	p6 = m.G1
	if p6 == 0 {
		goto em
	}
F:
	qg = m.G1
	if qg == 1 {
		f = cN
		g = cO
		h = ae
		i = aW
		j = aX
		k = c
		l = aY
		n = aZ
		o = 14
		goto a
	}
	goto bE
d9:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 20
	pF = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = *(*int32)(unsafe.Add(a, uint32(a4)))
	pH = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	cQ = pG
	cR = pH
	cS = pI
	a5 = pJ
	hd = pK
	goto ea
G:
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = hm
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 4
	qc = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = hi
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = hl
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = ag
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 20
	goto F
eb:
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO - 4
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	ey = pR
	goto ec
ed:
	pT = m.G0
	he = pT - 16
	m.G0 = he
	m.StepsLeft = b - 1
	pU = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	ag = he
	hf = base.B2i32(pV&-3 == 0)
	goto ee
ef:
	if hf != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a5
	goto eg
eh:
	hh = 0
	m.StepsLeft = b - 1
	pY = Fn2318(m, hh, cQ, cR, cS, a5)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		hi = cQ
		hj = cR
		hk = cS
		hl = a5
		hm = hh
		goto G
	}
	ez = pY
	goto ei
ej:
	p1 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ez
	p2 = *(*int32)(unsafe.Add(a, _consts[20]))
	eA = p2
	eB = ag + 12
	eC = p1
	goto ek
el:
	eD = 1
	m.StepsLeft = b - 1
	p4 = Fn6250(m, eC, eA, eD, eB)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == eD {
		hi = eA
		hj = eB
		hk = eC
		hl = ez
		hm = eD
		goto G
	}
	goto E
em:
	m.G0 = ag + 16
	goto F
bF:
	m.StepsLeft = b
	return c
bH:
	bb = hn
	goto bI
bJ:
	switch bb {
	case 0:
	case 1:
		cZ = ah
		hy = bb
		goto bO
	default:
		y = ah
		z = bb
		A = ai
		B = a7
		C = a8
		x = c
		D = a9
		E = ba
		goto b
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ah+120)))
	ql = *(*int32)(unsafe.Add(a, uint32(ah+116)))
	cT = ql
	cU = qk
	goto bK
bL:
	cV = 0
	qn = m.G1
	if qn == 2 {
		goto en
	}
	cW = cU
	cX = cT
	cY = 16822759
	bd = cV
	ho = cV
eo:
	qx = m.G1
	if qx == 2 {
		goto ep
	}
	eE = cV
eq:
	qE = m.G1
	if qE == 0 {
		goto er
	}
	aj = ho
	hq = cV
es:
	qI = m.G1
	if qI == 0 {
		goto et
	}
eu:
	qJ = m.G1
	hr = 0
	if base.B2i32(qJ == hr)|base.B2i32(eE == hr) != 0 {
		goto ev
	}
	eF = bd
ew:
	qM = m.G1
	if qM == 0 {
		goto ex
	}
	eG = cW
	eH = cX
	eI = cY
ey:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(eE == 1) != 0 {
		goto ez
	}
H:
	qS = m.G1
	if qS == 0 {
		goto eA
	}
I:
	q2 = m.G1
	if q2 == 1 {
		f = cT
		g = cU
		h = ai
		i = a7
		j = a8
		k = c
		l = a9
		n = ba
		o = 15
		goto a
	}
	goto bM
en:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 20
	qr = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(bc)))
	qt = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	qu = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	qv = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cW = qs
	cX = qt
	cY = qu
	bd = qv
	ho = qw
	goto eo
J:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = hx
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ht
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = hv
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = hw
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = aj
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 20
	goto I
ep:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	eE = qD
	goto eq
er:
	qF = m.G0
	hp = qF - 16
	m.G0 = hp
	m.StepsLeft = b - 1
	qG = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	aj = hp
	hq = base.B2i32(qH&-3 == 0)
	goto es
et:
	if hq != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bd
	goto eu
ev:
	hs = 0
	m.StepsLeft = b - 1
	qK = Fn2318(m, hs, cW, cX, cY, bd)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		ht = cW
		hu = cX
		hv = cY
		hw = bd
		hx = hs
		goto J
	}
	eF = qK
	goto ew
ex:
	qN = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eF
	qO = *(*int32)(unsafe.Add(a, _consts[20]))
	eG = qO
	eH = aj + 12
	eI = qN
	goto ey
ez:
	eJ = 1
	m.StepsLeft = b - 1
	qQ = Fn6250(m, eI, eG, eJ, eH)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == eJ {
		ht = eG
		hu = eH
		hv = eI
		hw = eF
		hx = eJ
		goto J
	}
	goto H
eA:
	m.G0 = aj + 16
	goto I
bN:
	m.StepsLeft = b
	return c
bP:
	q5 = *(*int32)(unsafe.Add(a, uint32(cZ+120)))
	q6 = *(*int32)(unsafe.Add(a, uint32(cZ+116)))
	c0 = q6
	c1 = q5
	goto bQ
bR:
	c2 = 0
	q8 = m.G1
	if q8 == 2 {
		goto eB
	}
	c3 = c1
	c4 = c0
	c5 = 16818129
	bg = c2
	hz = c2
eC:
	ri = m.G1
	if ri == 2 {
		goto eD
	}
	eK = c2
eE:
	rp = m.G1
	if rp == 0 {
		goto eF
	}
	ak = hz
	hB = c2
eG:
	rt = m.G1
	if rt == 0 {
		goto eH
	}
eI:
	ru = m.G1
	hC = 0
	if base.B2i32(ru == hC)|base.B2i32(eK == hC) != 0 {
		goto eJ
	}
	eL = bg
eK:
	rx = m.G1
	if rx == 0 {
		goto eL
	}
	eM = c3
	eN = c4
	eO = c5
eM:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(eK == 1) != 0 {
		goto eN
	}
K:
	rD = m.G1
	if rD == 0 {
		goto eO
	}
L:
	rN = m.G1
	if rN == 1 {
		f = c0
		g = c1
		h = ai
		i = a7
		j = a8
		k = c
		l = a9
		n = ba
		o = 16
		goto a
	}
	goto bS
eB:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 20
	rc = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = *(*int32)(unsafe.Add(a, uint32(bf)))
	re = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	rg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	c3 = rd
	c4 = re
	c5 = rf
	bg = rg
	hz = rh
	goto eC
M:
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = hI
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 4
	rJ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = hE
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = hG
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = hH
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = ak
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 20
	goto L
eD:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 4
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	eK = ro
	goto eE
eF:
	rq = m.G0
	hA = rq - 16
	m.G0 = hA
	m.StepsLeft = b - 1
	rr = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	ak = hA
	hB = base.B2i32(rs&-3 == 0)
	goto eG
eH:
	if hB != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bg
	goto eI
eJ:
	hD = 0
	m.StepsLeft = b - 1
	rv = Fn2318(m, hD, c3, c4, c5, bg)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		hE = c3
		hF = c4
		hG = c5
		hH = bg
		hI = hD
		goto M
	}
	eL = rv
	goto eK
eL:
	ry = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eL
	rz = *(*int32)(unsafe.Add(a, _consts[20]))
	eM = rz
	eN = ak + 12
	eO = ry
	goto eM
eN:
	eP = 1
	m.StepsLeft = b - 1
	rB = Fn6250(m, eO, eM, eP, eN)
	a = m.M
	b = m.StepsLeft
	rC = m.G1
	if rC == eP {
		hE = eM
		hF = eN
		hG = eO
		hH = eL
		hI = eP
		goto M
	}
	goto K
eO:
	m.G0 = ak + 16
	goto L
bT:
	m.StepsLeft = b
	return c
bV:
	bm = hJ
	goto bW
bX:
	switch bm {
	case 0:
	case 1:
		dc = al
		hU = bm
		goto b2
	default:
		y = al
		z = bm
		A = am
		B = bi
		C = bj
		x = c
		D = bk
		E = bl
		goto b
	}
	rR = *(*int32)(unsafe.Add(a, uint32(al+120)))
	rS = *(*int32)(unsafe.Add(a, uint32(al+116)))
	c6 = rS
	c7 = rR
	goto bY
bZ:
	c8 = 0
	rU = m.G1
	if rU == 2 {
		goto eP
	}
	c9 = c7
	da = c6
	db = 16822759
	bo = c8
	hK = c8
eQ:
	r4 = m.G1
	if r4 == 2 {
		goto eR
	}
	eQ = c8
eS:
	sb = m.G1
	if sb == 0 {
		goto eT
	}
	an = hK
	hM = c8
eU:
	sf = m.G1
	if sf == 0 {
		goto eV
	}
eW:
	sg = m.G1
	hN = 0
	if base.B2i32(sg == hN)|base.B2i32(eQ == hN) != 0 {
		goto eX
	}
	eR = bo
eY:
	sj = m.G1
	if sj == 0 {
		goto eZ
	}
	eS = c9
	eT = da
	eU = db
e0:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(eQ == 1) != 0 {
		goto e1
	}
N:
	sp = m.G1
	if sp == 0 {
		goto e2
	}
O:
	sz = m.G1
	if sz == 1 {
		f = c6
		g = c7
		h = am
		i = bi
		j = bj
		k = c
		l = bk
		n = bl
		o = 17
		goto a
	}
	goto b0
eP:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 20
	rY = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	r0 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	r1 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	r2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	r3 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	c9 = rZ
	da = r0
	db = r1
	bo = r2
	hK = r3
	goto eQ
P:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = hT
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 4
	sv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = hP
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = hS
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = an
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 20
	goto O
eR:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	eQ = sa
	goto eS
eT:
	sc = m.G0
	hL = sc - 16
	m.G0 = hL
	m.StepsLeft = b - 1
	sd = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	an = hL
	hM = base.B2i32(se&-3 == 0)
	goto eU
eV:
	if hM != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bo
	goto eW
eX:
	hO = 0
	m.StepsLeft = b - 1
	sh = Fn2318(m, hO, c9, da, db, bo)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		hP = c9
		hQ = da
		hR = db
		hS = bo
		hT = hO
		goto P
	}
	eR = sh
	goto eY
eZ:
	sk = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = eR
	sl = *(*int32)(unsafe.Add(a, _consts[20]))
	eS = sl
	eT = an + 12
	eU = sk
	goto e0
e1:
	eV = 1
	m.StepsLeft = b - 1
	sn = Fn6250(m, eU, eS, eV, eT)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == eV {
		hP = eS
		hQ = eT
		hR = eU
		hS = eR
		hT = eV
		goto P
	}
	goto N
e2:
	m.G0 = an + 16
	goto O
b1:
	m.StepsLeft = b
	return c
b3:
	sC = *(*int32)(unsafe.Add(a, uint32(dc+120)))
	sD = *(*int32)(unsafe.Add(a, uint32(dc+116)))
	dd = sD
	de = sC
	goto b4
b5:
	df = 0
	sF = m.G1
	if sF == 2 {
		goto e3
	}
	dg = de
	dh = dd
	di = 16818129
	br = df
	hV = df
e4:
	sP = m.G1
	if sP == 2 {
		goto e5
	}
	eW = df
e6:
	sW = m.G1
	if sW == 0 {
		goto e7
	}
	ao = hV
	hX = df
e8:
	s0 = m.G1
	if s0 == 0 {
		goto e9
	}
fa:
	s1 = m.G1
	hY = 0
	if base.B2i32(s1 == hY)|base.B2i32(eW == hY) != 0 {
		goto fb
	}
	eX = br
fc:
	s4 = m.G1
	if s4 == 0 {
		goto fd
	}
	eY = dg
	eZ = dh
	e0 = di
fe:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(eW == 1) != 0 {
		goto ff
	}
Q:
	ta = m.G1
	if ta == 0 {
		goto fg
	}
R:
	tk = m.G1
	if tk == 1 {
		f = dd
		g = de
		h = am
		i = bi
		j = bj
		k = c
		l = bk
		n = bl
		o = 18
		goto a
	}
	goto b6
e3:
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI - 20
	sJ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(bq)))
	sL = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	sM = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	sN = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	sO = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	dg = sK
	dh = sL
	di = sM
	br = sN
	hV = sO
	goto e4
S:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = h4
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + 4
	tg = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = h0
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = h3
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = ao
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 20
	goto R
e5:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	eW = sV
	goto e6
e7:
	sX = m.G0
	hW = sX - 16
	m.G0 = hW
	m.StepsLeft = b - 1
	sY = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	ao = hW
	hX = base.B2i32(sZ&-3 == 0)
	goto e8
e9:
	if hX != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = br
	goto fa
fb:
	hZ = 0
	m.StepsLeft = b - 1
	s2 = Fn2318(m, hZ, dg, dh, di, br)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		h0 = dg
		h1 = dh
		h2 = di
		h3 = br
		h4 = hZ
		goto S
	}
	eX = s2
	goto fc
fd:
	s5 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eX
	s6 = *(*int32)(unsafe.Add(a, _consts[20]))
	eY = s6
	eZ = ao + 12
	e0 = s5
	goto fe
ff:
	e1 = 1
	m.StepsLeft = b - 1
	s8 = Fn6250(m, e0, eY, e1, eZ)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == e1 {
		h0 = eY
		h1 = eZ
		h2 = e0
		h3 = eX
		h4 = e1
		goto S
	}
	goto Q
fg:
	m.G0 = ao + 16
	goto R
b7:
	m.StepsLeft = b
	return c
b9:
	e2 = aq - 1
	switch e2 {
	case 0:
	case 1:
		dp = ap
		ih = e2
		ii = aq
		ij = bt
		ik = bu
		e9 = c
		il = bv
		im = bw
		goto ce
	default:
		y = ap
		z = e2
		A = aq
		B = bt
		C = bu
		x = c
		D = bv
		E = bw
		goto b
	}
	tn = *(*int32)(unsafe.Add(a, uint32(ap+120)))
	to = *(*int32)(unsafe.Add(a, uint32(ap+116)))
	dj = to
	dk = tn
	goto ca
cb:
	dl = 0
	tq = m.G1
	if tq == 2 {
		goto fh
	}
	dm = dk
	dn = dj
	do = 16822759
	by = dl
	h6 = dl
fi:
	tA = m.G1
	if tA == 2 {
		goto fj
	}
	e3 = dl
fk:
	tH = m.G1
	if tH == 0 {
		goto fl
	}
	ar = h6
	h8 = dl
fm:
	tL = m.G1
	if tL == 0 {
		goto fn
	}
fo:
	tM = m.G1
	h9 = 0
	if base.B2i32(tM == h9)|base.B2i32(e3 == h9) != 0 {
		goto fp
	}
	e4 = by
fq:
	tP = m.G1
	if tP == 0 {
		goto fr
	}
	e5 = dm
	e6 = dn
	e7 = do
fs:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(e3 == 1) != 0 {
		goto ft
	}
T:
	tV = m.G1
	if tV == 0 {
		goto fu
	}
U:
	t5 = m.G1
	if t5 == 1 {
		f = dj
		g = dk
		h = aq
		i = bt
		j = bu
		k = c
		l = bv
		n = bw
		o = 19
		goto a
	}
	goto cc
fh:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 20
	tu = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(bx)))
	tw = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	tz = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	dm = tv
	dn = tw
	do = tx
	by = ty
	h6 = tz
	goto fi
V:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = ig
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ib
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ie
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = ar
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 20
	goto U
fj:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 4
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	e3 = tG
	goto fk
fl:
	tI = m.G0
	h7 = tI - 16
	m.G0 = h7
	m.StepsLeft = b - 1
	tJ = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	ar = h7
	h8 = base.B2i32(tK&-3 == 0)
	goto fm
fn:
	if h8 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = by
	goto fo
fp:
	ia = 0
	m.StepsLeft = b - 1
	tN = Fn2318(m, ia, dm, dn, do, by)
	a = m.M
	b = m.StepsLeft
	tO = m.G1
	if tO == 1 {
		ib = dm
		ic = dn
		id = do
		ie = by
		ig = ia
		goto V
	}
	e4 = tN
	goto fq
fr:
	tQ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = e4
	tR = *(*int32)(unsafe.Add(a, _consts[20]))
	e5 = tR
	e6 = ar + 12
	e7 = tQ
	goto fs
ft:
	e8 = 1
	m.StepsLeft = b - 1
	tT = Fn6250(m, e7, e5, e8, e6)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == e8 {
		ib = e5
		ic = e6
		id = e7
		ie = e4
		ig = e8
		goto V
	}
	goto T
fu:
	m.G0 = ar + 16
	goto U
cd:
	m.StepsLeft = b
	return x
cf:
	t8 = *(*int32)(unsafe.Add(a, uint32(dp+120)))
	t9 = *(*int32)(unsafe.Add(a, uint32(dp+116)))
	fa = t9
	fb = t8
	goto cg
ch:
	dq = 0
	ub = m.G1
	if ub == 2 {
		goto fv
	}
	dr = fb
	ds = fa
	dt = 16818129
	bB = dq
	in = dq
fw:
	ul = m.G1
	if ul == 2 {
		goto fx
	}
	fc = dq
fy:
	us = m.G1
	if us == 0 {
		goto fz
	}
	as = in
	ip = dq
fA:
	uw = m.G1
	if uw == 0 {
		goto fB
	}
fC:
	ux = m.G1
	iq = 0
	if base.B2i32(ux == iq)|base.B2i32(fc == iq) != 0 {
		goto fD
	}
	fd = bB
fE:
	uA = m.G1
	if uA == 0 {
		goto fF
	}
	fe = dr
	ff = ds
	fg = dt
fG:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(fc == 1) != 0 {
		goto fH
	}
W:
	uG = m.G1
	if uG == 0 {
		goto fI
	}
X:
	uQ = m.G1
	if uQ == 1 {
		f = fa
		g = fb
		h = ii
		i = ij
		j = ik
		k = e9
		l = il
		n = im
		o = 20
		goto a
	}
	goto ci
fv:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 20
	uf = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = *(*int32)(unsafe.Add(a, uint32(bA)))
	uh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ui = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	uj = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	uk = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	dr = ug
	ds = uh
	dt = ui
	bB = uj
	in = uk
	goto fw
Y:
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = iw
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 4
	uM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = is
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = iu
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = iv
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = as
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 20
	goto X
fx:
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo - 4
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	fc = ur
	goto fy
fz:
	ut = m.G0
	io = ut - 16
	m.G0 = io
	m.StepsLeft = b - 1
	uu = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	as = io
	ip = base.B2i32(uv&-3 == 0)
	goto fA
fB:
	if ip != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bB
	goto fC
fD:
	ir = 0
	m.StepsLeft = b - 1
	uy = Fn2318(m, ir, dr, ds, dt, bB)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		is = dr
		it = ds
		iu = dt
		iv = bB
		iw = ir
		goto Y
	}
	fd = uy
	goto fE
fF:
	uB = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = fd
	uC = *(*int32)(unsafe.Add(a, _consts[20]))
	fe = uC
	ff = as + 12
	fg = uB
	goto fG
fH:
	fh = 1
	m.StepsLeft = b - 1
	uE = Fn6250(m, fg, fe, fh, ff)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == fh {
		is = fe
		it = ff
		iu = fg
		iv = fd
		iw = fh
		goto Y
	}
	goto W
fI:
	m.G0 = as + 16
	goto X
cj:
	m.StepsLeft = b
	return e9
}
func Fn4348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bJ, bK, bL, bM, bN, j, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var c, v, g, aN, am, an, J, aO, D, bX, bY, bZ, b0, b1, b2, b3 int32
	var i, b4, aP, aQ, aR, K, b5, b6, A, b7, aS, b8, b9, L, ca, N int32
	var cb, w, cc, E, cd, ce, cf, cg, ch, k, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, h, O, ao, S, ap, aT, aU, aV, aq, cr, cs, ct, cu int32
	var cv, cw, cx, ar, cy, cz, aW, cA, cB, cC, aX, aY, cD, cE, T, U int32
	var as, at, cF, aZ, cG, cH, a0, cI, a1, cJ, a2, cK, cL, cM, V, au int32
	var av, aw, cN, cO, a3, cP, a4, cQ, a5, a6, a7, a8, a9, cR, cS, cT int32
	var cU, cV, cW, l, cX, cY, cZ, ba, c0, c1, W, bb, c2, c3, c4, X int32
	var Y, Z, c5, c6, aa, B, F, x, c7, ab, c8, bc, c9, G, ax, da int32
	var db, bd, dc, dd, ac, de, ad, df, dg, dh, di, dj, P, dk, dl, dm int32
	var dn, do, ae, af, ag, Q, be, dp, dq, dr, ds, dt, du, dv, ay, dw int32
	var dx, bf, dy, dz, H, bg, dA, dB, bh, bi, dC, dD, az, dE, dF, dG int32
	var aA, aB, aC, dH, aD, dI, dJ, dK, bj, bk, bl, bm, bn, dL, dM, dN int32
	var dO, dP, dQ, R, dR, dS, dT, dU, aE, dV, dW, ah, dX, bo, aF, aG int32
	var dY, dZ, d0, I, d1, bp, bq, ai, br, d2, bs, d3, aj, C, d4, d5 int32
	var d6, e, d7, aH, bt, d8, bu, d9, ea, ak, aI, y, eb, ec, ed, d int32
	var ee, bv, bw, bx, ef, eg, al, aJ, eh, by, ei, ej, f, ek, bz, el int32
	var em, aK, aL, bA, bB, bC, bD, en, bE, eo, ep, bF, aM, eq, n, o int32
	var p, q, r, s, t, er, es, et, eu, ev, ew, u, ex, ey, ez int32
	var bG, eA, eB, bH, eC, eD, bI, eE, eF int64
	_ = dI
	z = 0
	bJ = m.G1
	if bJ == 2 {
		goto j
	}
	c = l0
	v = l1
	g = l2
	aN = z
	am = z
	an = z
	J = z
	aO = z
	D = z
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	i = z
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	aR = aN
	K = aO
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	A = aR
q:
	b7 = m.G1
	aS = 0
	if base.B2i32(b7 == aS)|base.B2i32(i == aS) != 0 {
		goto r
	}
	L = am
s:
	ca = m.G1
	if ca != 0 {
		goto t
	}
	N = base.B2i32(L == 0)
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	w = L
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
	X = N
	Y = J
	Z = D
A:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	aa = w
	B = X
	F = Y
	x = Z
b:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	ab = base.B2i32(A&32512 != 15104)
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	G = ab
	ax = aa
G:
	da = m.G1
	if da == 0 {
		goto H
	}
	ac = ax
I:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	aE = ac
L:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	ah = G
N:
	dX = m.G1
	if ah != 0 {
		goto O
	}
	bo = 1
P:
	if bo != 0 {
		goto Q
	}
	ai = ah
	br = aE
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	aj = br
	C = F
T:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	e = aj
V:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	ak = c
	aI = ai
	y = B
X:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	d = ak
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	al = aI
	aJ = x
ab:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	f = al
ad:
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	aK = d
	aL = f
	bA = e
	bB = y
	bC = C
	bD = aJ
af:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
	bF = aL
ah:
	aM = bF
c:
	eq = m.G1
	if eq == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 36
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bO
	v = bW
	g = bP
	aN = bQ
	am = bR
	an = bS
	J = bT
	aO = bU
	D = bV
	goto k
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = t
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 36
	m.StepsLeft = b
	return 0
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	i = b3
	goto m
n:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	aR = aP
	K = aQ
	goto o
p:
	if v != 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(v)))
		A = b6
		goto q
	}
	aM = 0
	goto c
r:
	m.StepsLeft = b - 1
	b8 = Fn4288(m, c, v)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		n = c
		o = A
		p = am
		q = an
		r = J
		s = D
		t = 0
		goto a
	}
	L = b8
	goto s
t:
	N = an
	goto u
v:
	if N != 0 {
		aa = L
		B = N
		F = J
		x = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 16825048
	w = L + 4
	goto w
x:
	E = 0
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	h = c
	O = w
	ao = 16807276
	S = K
	ap = E
	aT = E
	aU = E
	aV = E
	aq = E
ak:
	cr = m.G1
	if cr == 2 {
		goto al
	}
	ar = E
am:
	cy = m.G1
	if cy == 0 {
		goto an
	}
	T = O
	U = aT
	as = aU
	at = aV
ao:
	cF = m.G1
	aZ = 0
	if base.B2i32(cF == aZ)|base.B2i32(ar == aZ) != 0 {
		goto ap
	}
	a0 = T
aq:
	cI = m.G1
	if cI == 0 {
		goto ar
	}
	V = h
	au = a0
	av = ap
	aw = aq
as:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ar == 1) != 0 {
		goto at
	}
	a4 = V
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
d:
	ba = 1
	c0 = m.G1
	if c0 == ba {
		n = c
		o = A
		p = w
		q = N
		r = J
		s = D
		t = ba
		goto a
	}
	goto y
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+24))
	co = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = ci
	O = cq
	ao = cj
	S = ck
	ap = cl
	aT = cm
	aU = cn
	aV = co
	aq = cp
	goto ak
e:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a9
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = a8
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 36
	goto d
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ar = cx
	goto am
an:
	cz = m.G0
	aW = cz - 16
	m.G0 = aW
	if O != 0 {
		goto aw
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h+40)))
	cC = *(*int32)(unsafe.Add(a, uint32(h+36)))
	aX = cB - cC
	aY = h + 116
ax:
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	cE = *(*int32)(unsafe.Add(a, uint32(h+148)))
	T = cE
	U = aW
	as = aX
	at = cD
	goto ao
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aX = cA
	aY = O + 8
	goto ax
ap:
	m.StepsLeft = b - 1
	cG = Fn3124(m, T)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		a5 = h
		a6 = T
		a7 = ap
		a8 = aq
		a9 = 0
		goto e
	}
	a0 = cG
	goto aq
ar:
	a1 = h + 208
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cJ | 512
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	a2 = h + 212
	cK = *(*int32)(unsafe.Add(a, uint32(a2)))
	cL = *(*int32)(unsafe.Add(a, uint32(h+124)))
	cM = *(*int32)(unsafe.Add(a, uint32(h+128)))
	V = cM
	au = a2
	av = cK
	aw = cL
	goto as
at:
	m.StepsLeft = b - 1
	cO = Fn2310(m, av, aw, at, as, V, ao, S)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cP = m.G1
	if cP == a3 {
		a5 = V
		a6 = au
		a7 = av
		a8 = aw
		a9 = a3
		goto e
	}
	a4 = cO
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	m.G0 = U + 16
	goto d
z:
	W = *(*int32)(unsafe.Add(a, uint32(c+116)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	c2 = base.B2i32(W != bb)
	if W != bb {
		aa = w
		B = W
		F = c2
		x = D
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+212)))
	X = W
	Y = c4
	Z = c3
	goto A
B:
	m.StepsLeft = b - 1
	Fn4284(m, A, Y, w, X, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = c
		o = A
		p = w
		q = X
		r = Y
		s = Z
		t = 2
		goto a
	}
	goto C
D:
	ab = A
	goto E
F:
	if ab != 0 {
		aK = c
		aL = ab
		bA = aa
		bB = B
		bC = F
		bD = x
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+120)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	G = bc
	ax = base.B2i32(c9 != 45)
	goto G
H:
	if ax != 0 {
		goto f
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if db != 101 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	dc = base.B2i32(bd == 0)
	if bd == 0 {
		aE = dc
		goto L
	}
f:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = dd >> 15
	goto I
J:
	ad = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	ae = G
	af = ac
	ag = 16818065
	Q = ad
	be = ad
az:
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	ay = ad
aB:
	dw = m.G1
	if dw == 0 {
		goto aC
	}
	H = be
	bg = ad
aD:
	dA = m.G1
	if dA == 0 {
		goto aE
	}
aF:
	dB = m.G1
	bh = 0
	if base.B2i32(dB == bh)|base.B2i32(ay == bh) != 0 {
		goto aG
	}
	az = Q
aH:
	dE = m.G1
	if dE == 0 {
		goto aI
	}
	aA = ae
	aB = af
	aC = ag
aJ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(ay == 1) != 0 {
		goto aK
	}
g:
	dK = m.G1
	if dK == 0 {
		goto aL
	}
h:
	dU = m.G1
	if dU == 1 {
		n = c
		o = G
		p = ac
		q = B
		r = F
		s = x
		t = 3
		goto a
	}
	goto K
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	dl = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	do = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ae = dk
	af = dl
	ag = dm
	Q = dn
	be = do
	goto az
i:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bn
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = H
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	goto h
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ay = dv
	goto aB
aC:
	dx = m.G0
	bf = dx - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	dy = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	H = bf
	bg = base.B2i32(dz == 2)
	goto aD
aE:
	if bg != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Q
	goto aF
aG:
	bi = 0
	m.StepsLeft = b - 1
	dC = Fn2318(m, bi, ae, af, ag, Q)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bj = ae
		bk = af
		bl = ag
		bm = Q
		bn = bi
		goto i
	}
	az = dC
	goto aH
aI:
	dF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	dG = *(*int32)(unsafe.Add(a, _consts[20]))
	aA = dG
	aB = H + 12
	aC = dF
	goto aJ
aK:
	aD = 1
	m.StepsLeft = b - 1
	dI = Fn6250(m, aC, aA, aD, aB)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == aD {
		bj = aA
		bk = aB
		bl = aC
		bm = az
		bn = aD
		goto i
	}
	goto g
aL:
	m.G0 = H + 16
	goto h
M:
	dW = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = dW
	goto N
O:
	bo = dX
	goto P
Q:
	aF = ah
	aG = aE
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 4) != 0 {
		goto aN
	}
	I = aF
aO:
	d1 = m.G1
	if d1 == 0 {
		goto aP
	}
	bq = aG
aQ:
	ai = I
	br = bq
	goto R
aN:
	m.StepsLeft = b - 1
	dZ = Fn5582(m, 16915220, 2)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		n = c
		o = aF
		p = aG
		q = B
		r = F
		s = x
		t = 4
		goto a
	}
	I = dZ
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[27])) = I
	bp = base.B2i32(I == 0)
	if I == 0 {
		aF = I
		aG = bp
		goto aM
	}
	bq = bp
	goto aQ
S:
	bs = c + 172
	d3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	aj = d3
	C = bs
	goto T
U:
	m.StepsLeft = b - 1
	d5 = Fn3848(m, aj, 50, 28)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		n = c
		o = ai
		p = aj
		q = B
		r = C
		s = x
		t = 5
		goto a
	}
	e = d5
	goto V
W:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bG
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bG
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12800
	eA = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = eB
	*(*int32)(unsafe.Add(a, uint32(e+24))) = ai
	aH = c + 176
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bt
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = d8 & 32767
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bu | d9<<15
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = ea
	aI = bu
	y = aH
	goto X
Y:
	m.StepsLeft = b - 1
	ec = Fn3848(m, ak, 43, 36)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		n = ak
		o = aI
		p = e
		q = y
		r = C
		s = x
		t = 6
		goto a
	}
	d = ec
	goto Z
aa:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bH
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bH
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	eC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = eD
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + bw
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bw
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bv
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ef&32767 | bx<<15
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	al = eg
	aJ = bx
	goto ab
ac:
	by = 36
	m.StepsLeft = b - 1
	ei = Fn3848(m, al, by, by)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		n = d
		o = al
		p = e
		q = y
		r = C
		s = aJ
		t = 7
		goto a
	}
	f = ei
	goto ad
ae:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bI
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 9216
	eE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = eF
	*(*int32)(unsafe.Add(a, uint32(f+32))) = d
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 140
	*(*int32)(unsafe.Add(a, uint32(f+24))) = v
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = bz
	*(*int32)(unsafe.Add(a, uint32(y))) = bz + 1
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = el&32767 | em<<15
	aM = f
	goto c
ag:
	bE = 1
	m.StepsLeft = b - 1
	eo = Fn4182(m, aK, v, 2, g, bE)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bE {
		n = aK
		o = aL
		p = bA
		q = bB
		r = bC
		s = bD
		t = 8
		goto a
	}
	bF = eo
	goto ah
ai:
	m.G0 = K + 16
	m.StepsLeft = b
	return aM
}
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ns, nt, nu, nv, nw, I, nx, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, t, aq, x, bb, hJ, hK, aJ, z, T, aK, u, B, nJ int32
	var nK, nL, nM, nN, nO, nP, d, nQ, nR, cw, ar, c, nS, hL, nT, nU int32
	var hM, nV, cx, nW, nX, bc, nY, hN, nZ, n0, n1, n2, n3, cy, n4, n5 int32
	var n6, n7, cz, eN, eO, eP, n8, n9, oa, ob, oc, od, oe, eQ, of, hO int32
	var hP, og, oh, bd, oi, oj, ok, hQ, ol, eR, om, hR, hS, on, oo, op int32
	var oq, or, os, cA, ot, ou, ov, hT, hU, ow, eS, ox, hV, hW, oy, eT int32
	var eU, hX, hY, hZ, h0, F, oz, h1, eV, h2, h3, h4, cB, as, P, aL int32
	var oA, h5, oB, eW, eX, oC, oD, oE, oF, oG, oH, oI, oJ, cC, oK, oL int32
	var oM, oN, oO, oP, oQ, oR, h6, oS, oT, h7, oU, oV, oW, oX, oY, oZ int32
	var h8, o0, o1, o2, o3, o4, h9, o5, cD, o6, ia, cE, ib, ic, id, Q int32
	var be, J, o7, ai, o8, ie, o9, eY, eZ, cF, pa, pb, pc, pd, pe, pf int32
	var pg, ph, cG, pi, pj, pk, pl, pm, pn, po, pp, ig, pq, pr, ih, ps int32
	var pt, pu, pv, pw, px, ii, py, pz, pA, pB, pC, ij, pD, at, pE, pF int32
	var cH, ik, bf, bg, bh, bi, bj, bk, pG, il, pH, pI, bl, bm, bn, bo int32
	var bp, bq, pJ, im, D, A, in, e0, w, r, pK, pL, cI, pM, pN, pO int32
	var pP, pQ, pR, pS, pT, cJ, pU, pV, pW, pX, pY, pZ, p0, p1, io, p2 int32
	var p3, ip, p4, p5, p6, p7, p8, p9, iq, qa, qb, qc, qd, qe, ir, qf int32
	var U, qg, cK, qh, e1, cL, is, qi, qj, qk, e2, it, ql, cM, br, bs int32
	var qm, e3, qn, qo, qp, qq, qr, iu, qs, qt, cN, iv, qu, qv, qw, qx int32
	var qy, qz, qA, iw, qB, ix, au, iy, qC, qD, qE, iz, qF, qG, e4, qH int32
	var iA, qI, qJ, qK, qL, qM, qN, qO, iB, qP, qQ, qR, iC, qS, iD, qT int32
	var cO, qU, cP, qV, qW, qX, qY, qZ, e5, q0, q1, q2, bt, iE, iF, q3 int32
	var q4, q5, q6, q7, q8, q9, bu, ra, rb, iG, iH, av, iI, bv, rc, rd int32
	var re, iJ, rf, rg, e6, rh, cQ, ri, bw, rj, rk, iK, rl, cR, rm, iL int32
	var rn, cS, ro, rp, rq, e7, rr, e8, rs, rt, ru, cT, cU, cV, rv, rw int32
	var rx, ry, rz, rA, e9, rB, rC, rD, iM, rE, iN, rF, rG, cW, rH, iO int32
	var rI, rJ, rK, rL, rM, iP, rN, rO, aw, iQ, rP, rQ, rR, rS, rT, rU int32
	var rV, iR, rW, rX, fa, rY, rZ, fb, r0, iS, iT, r1, r2, iU, iV, r3 int32
	var r4, r5, r6, r7, r8, r9, iW, sa, sb, sc, iX, sd, fc, se, iY, iZ int32
	var i0, sf, i1, i2, V, aM, fd, sg, fe, sh, si, sj, sk, sl, i3, sm int32
	var sn, cX, i4, so, sp, sq, sr, ss, st, su, i5, sv, i6, ax, i7, sw int32
	var sx, sy, i8, sz, sA, ff, sB, i9, sC, sD, sE, sF, sG, sH, sI, ja int32
	var sJ, sK, sL, jb, sM, jc, sN, sO, cY, sP, jd, sQ, sR, sS, sT, sU int32
	var je, sV, sW, ay, jf, sX, sY, sZ, s0, s1, s2, s3, jg, s4, s5, fg int32
	var s6, s7, fh, s8, jh, ji, s9, ta, jj, jk, tb, tc, td, te, tf, tg int32
	var th, jl, ti, tj, tk, jm, tl, cZ, tm, tn, c0, to, tp, tq, tr, ts int32
	var fi, tt, tu, tv, bx, jn, jo, tw, tx, ty, tz, tA, tB, tC, by, tD int32
	var tE, jp, jq, az, jr, bz, tF, tG, tH, js, tI, tJ, fj, tK, c1, tL int32
	var bA, tM, tN, jt, tO, c2, tP, ju, tQ, c3, tR, tS, tT, fk, tU, fl int32
	var tV, tW, tX, c4, c5, c6, tY, tZ, t0, t1, t2, t3, fm, t4, t5, t6 int32
	var jv, t7, aj, t8, jw, fn, jx, c7, t9, jy, ua, jz, jA, jB, jC, jD int32
	var C, ak, y, ub, uc, ud, v, ue, c8, uf, jE, ug, bB, jF, fo, fp int32
	var uh, ui, uj, jG, fq, aN, uk, ul, bC, jH, um, c9, un, uo, up, uq int32
	var ur, fr, us, ut, uu, jI, jJ, jK, uv, uw, ux, uy, uz, uA, uB, da int32
	var uC, uD, uE, uF, bD, bE, db, uG, jL, uH, jM, uI, uJ, fs, uK, dc int32
	var uL, uM, jN, uN, aO, uO, jO, ft, uP, uQ, uR, jP, uS, fu, fv, fw int32
	var uT, uU, uV, uW, uX, uY, fx, uZ, u0, u1, fy, u2, bF, u3, jQ, dd int32
	var u4, u5, u6, jR, u7, u8, jS, jT, jU, jV, jW, jX, jY, u9, fz, va int32
	var jZ, j0, fA, fB, vb, vc, fC, j1, fD, fE, fF, aA, fG, aB, vd, aC int32
	var aP, al, W, de, j2, df, dg, ve, fH, dh, di, vf, dj, vg, j3, j4 int32
	var vh, dk, fI, vi, j5, j6, j7, j8, fJ, j9, fK, fL, fM, dl, ka, vj int32
	var kb, kc, kd, ke, dm, kf, dn, fN, kg, bG, bH, aQ, do, bI, vk, kh int32
	var fO, vl, dp, vm, vn, vo, dq, vp, fP, ki, kj, kk, fQ, fR, dr, vq int32
	var kl, km, kn, ko, ds, aR, aD, aS, R, K, vr, fS, fT, vs, aT, vt int32
	var vu, vv, vw, vx, bJ, vy, vz, vA, vB, vC, bK, kp, kq, kr, ks, vD int32
	var vE, vF, vG, vH, vI, vJ, dt, vK, kt, vL, vM, vN, bL, bM, du, dv int32
	var vO, ku, vP, kv, vQ, vR, fU, vS, bN, vT, vU, kw, vV, bO, vW, dw int32
	var fV, vX, kx, vY, vZ, fW, v0, v1, fX, fY, fZ, f0, v2, v3, v4, v5 int32
	var v6, v7, bP, v8, v9, wa, f1, wb, X, wc, wd, we, dx, dy, ky, kz int32
	var kA, kB, aU, f2, am, Y, wf, an, wg, kC, kD, kE, dz, kF, dA, wh int32
	var kG, kH, wi, kI, f3, ao, dB, wj, wk, wl, f4, wm, kJ, wn, wo, dC int32
	var wp, f5, f6, dD, dE, f7, wq, kK, wr, f8, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, ws, wt, dO, wu, wv, ww, dP, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, wx, kL, wy, wz, wA, wB, wC, kM, wD, wE, gj, kN int32
	var wF, wG, wH, wI, wJ, wK, wL, kO, wM, wN, dQ, wO, gk, gl, wP, kP int32
	var wQ, wR, wS, wT, wU, wV, wW, wX, kQ, wY, wZ, w0, w1, w2, aV, aa int32
	var dR, dS, aW, aX, ab, aY, aZ, a0, aE, w3, kR, kS, w4, w5, Z, w6 int32
	var dT, w7, dU, w8, kT, dV, w9, gm, a1, kU, kV, kW, kX, gn, kY, kZ int32
	var k0, gp, k1, k2, xa, bQ, k3, bR, gq, xb, k4, xc, xd, xe, xf, xg int32
	var gr, xh, xi, xj, dW, gs, dX, xk, xl, xm, xn, xo, xp, xq, gt, xr int32
	var k5, xs, xt, dY, xu, k6, xv, xw, k7, k8, xx, xy, xz, xA, xB, xC int32
	var gu, xD, xE, xF, k9, xG, a2, xH, la, gv, xI, xJ, xK, xL, xM, xN int32
	var lb, xO, xP, gw, dZ, xQ, xR, xS, xT, xU, xV, xW, gx, xX, lc, xY int32
	var xZ, gy, x0, x1, ld, x2, le, lf, x3, x4, x5, x6, x7, x8, lg, x9 int32
	var ya, yb, yc, yd, lh, ye, li, lj, S, gz, ac, d0, d1, d2, s, G int32
	var ad, E, H, yf, d3, yg, lk, gA, ll, yh, yi, gB, gC, lm, yj, yk int32
	var ln, bS, d4, bT, d5, yl, ym, yn, yo, yp, yq, bU, yr, ys, yt, yu int32
	var yv, bV, lo, gD, gE, gF, yw, yx, yy, yz, yA, yB, yC, gG, lp, yD int32
	var d6, yE, yF, lq, bW, yG, yH, yI, yJ, yK, yL, yM, aF, yN, yO, yP int32
	var yQ, yR, yS, yT, yU, lr, yV, yW, ls, gH, yX, gI, lt, gJ, gK, yY int32
	var lu, yZ, lv, bX, y0, y1, y2, y3, y4, lw, y5, y6, y7, y8, y9, gL int32
	var za, bY, zb, lx, zc, gM, d7, ly, lz, bZ, d8, lA, zd, d9, ze, gN int32
	var zf, zg, lB, zh, lC, lD, lE, zi, zj, zk, zl, zm, zn, b0, zo, zp int32
	var zq, lF, zr, b1, zs, zt, ea, zu, zv, zw, zx, zy, eb, zz, zA, zB int32
	var zC, ec, gO, gP, gQ, zD, zE, zF, zG, zH, zI, zJ, gR, zK, zL, ed int32
	var zM, lG, lH, zN, zO, b2, zP, zQ, zR, zS, gS, gT, gU, zT, zU, lI int32
	var zV, lJ, zW, lK, lL, lM, lN, lO, zX, zY, zZ, z0, z1, z2, ee, z3 int32
	var z4, z5, lP, z6, lQ, gV, z7, lR, lS, lT, lU, b3, aG, z8, lV, ef int32
	var a3, z9, gW, gX, Aa, a4, Ab, Ac, Ad, Ae, Af, b4, Ag, Ah, Ai, Aj int32
	var Ak, b5, lW, lX, lY, lZ, Al, Am, An, Ao, Ap, Aq, Ar, eg, As, l4 int32
	var At, Au, Av, b6, b7, eh, ei, Aw, l5, Ax, l6, Ay, Az, gY, AA, b8 int32
	var AB, AC, l7, AD, b9, AE, ej, gZ, AF, l8, AG, AH, g0, AI, AJ, g1 int32
	var g2, g3, g4, AK, AL, AM, AN, AO, AP, ca, AQ, AR, AS, g5, AT, aH int32
	var AU, l9, ek, AV, ma, mb, g6, cb, a5, AW, AX, el, AY, em, AZ, A0 int32
	var A1, A2, A3, g7, A4, A5, A6, cc, mc, md, A7, A8, A9, Ba, Bb, Bc int32
	var Bd, cd, Be, Bf, me, mf, aI, mg, ce, Bg, Bh, Bi, mh, Bj, Bk, g8 int32
	var Bl, en, Bm, cf, Bn, Bo, mi, Bp, eo, Bq, mj, Br, ep, Bs, Bt, Bu int32
	var g9, Bv, ha, Bw, Bx, By, eq, er, es, Bz, BA, BB, BC, BD, BE, hb int32
	var BF, BG, BH, mk, BI, et, BJ, BK, BL, cg, BM, BN, BO, hc, BP, ml int32
	var hd, mm, mn, mo, mp, mq, mr, BQ, ms, BR, mt, mu, he, ae, a6, eu int32
	var af, BS, ag, BT, ev, BU, ch, BV, BW, BX, BY, BZ, ci, B0, B1, B2 int32
	var B3, B4, cj, mv, mw, mx, my, B5, B6, B7, B8, B9, Ca, Cb, ew, Cc int32
	var mz, Cd, Ce, Cf, ck, cl, ex, ey, Cg, mA, Ch, mB, Ci, Cj, hf, Ck int32
	var cm, Cl, Cm, mC, Cn, cn, Co, ez, hg, Cp, mD, Cq, Cr, hh, Cs, Ct int32
	var hi, hj, hk, hl, Cu, Cv, Cw, Cx, Cy, Cz, co, CA, CB, CC, hm, CD int32
	var L, CE, eA, CF, CG, CH, mE, CI, mF, hn, mG, CJ, CK, cp, CL, mH int32
	var eB, ho, ap, CM, mI, mJ, hp, CN, eC, CO, CP, CQ, mK, CR, ah, CS int32
	var eD, CT, eE, CU, mL, eF, CV, hq, a7, mM, mN, mO, mP, hr, mQ, mR int32
	var mS, hs, mT, mU, CW, cq, mV, cr, mW, mX, mY, mZ, cs, CX, eG, CY int32
	var CZ, C0, m0, C1, ct, C2, ht, C3, C4, C5, C6, C7, m1, C8, C9, eH int32
	var m2, Da, Db, Dc, Dd, De, Df, Dg, m3, Dh, m4, a8, m5, Di, Dj, Dk int32
	var m6, Dl, Dm, m7, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, m8, Dv, Dw, Dx int32
	var Dy, Dz, hu, DA, DB, DC, DD, DE, hv, DF, DG, DH, hw, hx, m9, DI int32
	var DJ, DK, DL, DM, DN, DO, na, DP, DQ, eI, hy, DR, nb, DS, DT, nc int32
	var DU, DV, DW, DX, DY, DZ, D0, hz, D1, D2, D3, nd, D4, eJ, D5, eK int32
	var ne, D6, D7, D8, nf, hA, a9, hB, D9, ng, Ea, Eb, Ec, Ed, Ee, nh int32
	var Ef, Eg, ba, ni, Eh, Ei, Ej, Ek, El, Em, En, eL, Eo, eM, Ep, Eq int32
	var Er, cu, Es, nj, Et, Eu, cv, Ev, hC, hD, Ew, nk, Ex, Ey, nl, nm int32
	var Ez, EA, EB, hE, hF, hG, EC, ED, EE, EF, EG, EH, nn, EI, EJ, EK int32
	var no, EL, hH, EM, np, EN, hI, nq, nr, EO, e, f, g, h, i, j int32
	var k, l, n, o, p, q, EP, EQ, ER, ES, ET, EU, N, EV, EW, EX int32
	_ = x1
	O = 0
	ns = m.G1
	if ns == 2 {
		goto at
	}
	t = l0
	aq = l1
	x = l2
	bb = l3
	hJ = O
	hK = O
	aJ = O
	z = O
	T = O
	aK = O
	u = O
	B = O
au:
	nJ = m.G1
	if nJ == 2 {
		goto av
	}
	d = O
aw:
	nQ = m.G1
	if nQ == 0 {
		goto ax
	}
	ar = hJ
	c = hK
ay:
	nS = m.G1
	hL = 0
	if base.B2i32(nS == hL)|base.B2i32(d == hL) != 0 {
		goto az
	}
	hM = bb
aA:
	nV = m.G1
	if nV != 0 {
		goto aB
	}
	cx = base.B2i32(uint32(t) < 256)
aC:
	nW = m.G1
	if nW == 0 {
		goto aD
	}
	bc = cx
aE:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(d == 1) != 0 {
		goto aF
	}
	eS = aK
aG:
	ox = m.G1
	if ox == 0 {
		h0 = bc
		F = eS
		goto aH
	}
	hV = bc
	hW = eS
aI:
	oy = m.G1
	if oy == 0 {
		goto aJ
	}
	hY = hV
	hZ = hW
aK:
	h0 = hY
	F = hZ
aH:
	oz = m.G1
	if oz == 0 {
		goto aL
	}
	cB = aq
	as = h0
	P = ar
	aL = aJ
aM:
	oA = m.G1
	if oA == 0 {
		goto aN
	}
	eX = cB
aO:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(d == 2) != 0 {
		goto aP
	}
	cD = aL
aQ:
	o6 = m.G1
	if o6 == 0 {
		goto aR
	}
	ic = t
	id = eX
aS:
	Q = ic
	be = id
	J = cD
b:
	o7 = m.G1
	if o7 == 0 {
		goto aT
	}
	eZ = be
	cF = as
aU:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(d == 3) != 0 {
		goto aV
	}
	at = eZ
aW:
	pE = m.G1
	if pE == 0 {
		goto aX
	}
	bf = Q
	bg = at
	bh = cF
	bi = P
	bj = J
	bk = F
l:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(d == 4) != 0 {
		goto aY
	}
aZ:
	pI = m.G1
	if pI == 0 {
		goto a0
	}
	bl = bf
	bm = bg
	bn = bh
	bo = bi
	bp = bj
	bq = bk
c:
	pJ = m.G1
	if pJ != 0 {
		goto a1
	}
	im = 2
a2:
	D = bl
	A = im
	in = bn
	e0 = bo
	w = bp
	r = bq
a3:
	pK = m.G1
	if pK == 0 {
		goto a4
	}
	cI = in
a5:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 5) != 0 {
		goto a6
	}
	U = cI
a7:
	qg = m.G1
	if qg != 0 {
		goto a8
	}
	cK = base.B2i32(U == 2)
a9:
	qh = m.G1
	if qh == 0 {
		goto ba
	}
	cM = U
	br = cK
	bs = T
bb:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(d == 6) != 0 {
		goto bc
	}
	iD = cM
bd:
	qT = m.G1
	if qT != 0 {
		goto be
	}
	cO = c + 16
bf:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(d == 7) != 0 {
		goto bg
	}
	iN = cO
bh:
	rF = m.G1
	if rF == 0 {
		goto bi
	}
	cW = iN
bj:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(d == 8) != 0 {
		goto bk
	}
	fc = cW
bl:
	se = m.G1
	if se == 0 {
		goto bm
	}
bn:
	iY = fc
	iZ = br
	i0 = bs
bo:
	sf = m.G1
	if sf == 0 {
		goto bp
	}
	i1 = iY
	i2 = iZ
bq:
	V = i1
	aM = i2
	fd = i0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(d == 9) != 0 {
		goto bs
	}
	jc = fd
bt:
	sN = m.G1
	if sN == 0 {
		goto bu
	}
	cY = jc
bv:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(d == 10) != 0 {
		goto bw
	}
	cZ = cY
bx:
	tm = m.G1
	if tm == 0 {
		goto by
	}
bz:
	tn = m.G1
	if base.B2i32(tn == 0)|base.B2i32(d == 11) != 0 {
		goto bA
	}
	aj = cZ
bB:
	t8 = m.G1
	if t8 == 0 {
		goto bC
	}
	jx = V
	c7 = aM
bD:
	t9 = m.G1
	if t9 == 0 {
		goto bE
	}
	C = D
	ak = jx
	y = B
bF:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(d == 12) != 0 {
		goto bG
	}
	v = z
bH:
	ue = m.G1
	if ue == 0 {
		goto bI
	}
	c8 = x
bJ:
	uf = m.G1
	if uf == 0 {
		goto bK
	}
	fo = c8
	fp = c7
bL:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(d == 13) != 0 {
		goto bM
	}
	jG = fo
bN:
	fq = jG
	aN = fp
z:
	uk = m.G1
	ul = m.G1
	if ul != 0 {
		goto bO
	}
	bC = base.B2i32(A == 2)
bP:
	if bC != 0 {
		goto bQ
	}
	jH = 1
bR:
	if jH != 0 {
		goto bS
	}
	jW = A
	jX = bC
	jY = ak
bT:
	u9 = m.G1
	if u9 == 0 {
		goto bU
	}
	fD = jW
	fE = jX
	fF = jY
	aA = w
	fG = aj
	aB = u
bV:
	vd = m.G1
	if vd == 0 {
		goto bW
	}
	bG = fD
	bH = fE
	aQ = fF
	do = aN
	bI = fG
bX:
	vk = m.G1
	if vk == 0 {
		goto bY
	}
	dp = bG
bZ:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(d == 16) != 0 {
		goto b0
	}
	dq = aQ
b1:
	vp = m.G1
	if vp == 0 {
		goto b2
	}
	kj = dp
	kk = aB
b3:
	fQ = kj
	fR = dq
	dr = kk
A:
	vq = m.G1
	if vq == 0 {
		goto b4
	}
	kn = fQ
	ko = dr
b5:
	ds = kn
	aR = bH
	aD = fR
	aS = do
	R = bI
	K = ko
m:
	vr = m.G1
	if vr == 0 {
		goto b6
	}
	fT = ds
b7:
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(d == 17) != 0 {
		goto b8
	}
	X = fT
b9:
	wc = m.G1
	if wc == 0 {
		goto ca
	}
	kz = aR
	kA = aS
	kB = aA
cb:
	aU = kz
	f2 = aD
	am = kA
	Y = kB
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wf = m.G1
	if wf != 0 {
		goto cc
	}
	an = am & 255
cd:
	wg = m.G1
	if wg == 0 {
		goto ce
	}
	f3 = aU
	ao = an
	dB = am
cf:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	f4 = f3
ch:
	wm = m.G1
	if base.B2i32(wm == 0)|base.B2i32(d == 19) != 0 {
		goto ci
	}
	dC = f4
cj:
	wp = m.G1
	if wp == 0 {
		goto ck
	}
	dD = dC
	dE = ao
	f7 = dB
C:
	wq = m.G1
	if wq == 0 {
		goto cl
	}
	f8 = C
	dF = X
	dG = dD
	dH = dE
	dI = f7
	dJ = Y
	dK = v
	dL = R
	dM = K
	dN = y
D:
	ws = m.G1
	if ws == 0 {
		goto cm
	}
	dO = f8
cn:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(d == 20) != 0 {
		goto co
	}
cp:
	ww = m.G1
	if ww == 0 {
		goto cq
	}
	dP = dO
	f9 = dF
	ga = dG
	gb = dH
	gc = dI
	gd = dJ
	ge = dK
	gf = dL
	gg = r
	gh = dM
	gi = dN
cr:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(d == 21) != 0 {
		goto cs
	}
ct:
	w2 = m.G1
	if w2 == 0 {
		goto cu
	}
	aV = dP
	aa = f9
	dR = ga
	dS = gb
	aW = gc
	aX = gd
	ab = ge
	aY = gf
	aZ = gg
	a0 = gh
	aE = gi
n:
	w3 = m.G1
	if w3 == 0 {
		goto cv
	}
	bR = dR
	gq = dS
cw:
	xb = m.G1
	if base.B2i32(xb == 0)|base.B2i32(d == 22) != 0 {
		goto cx
	}
	a2 = gq
cy:
	xH = m.G1
	if xH == 0 {
		goto cz
	}
	gv = aa
cA:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(d == 23) != 0 {
		goto cB
	}
cC:
	yd = m.G1
	if yd == 0 {
		goto cD
	}
	li = gv
	lj = a0
cE:
	S = aV
	gz = li
	ac = bR
	d0 = a2
	d1 = aW
	d2 = aX
	s = ab
	G = aY
	ad = aZ
	E = lj
	H = aE
E:
	yf = m.G1
	if yf != 0 {
		goto cF
	}
	d3 = E & 1
cG:
	yg = m.G1
	if yg == 0 {
		goto cH
	}
	bS = d3
	d4 = d0
	bT = d1
	d5 = d2
cI:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(d == 24) != 0 {
		goto cJ
	}
	b1 = d4
cK:
	zs = m.G1
	if zs|b1 != 0 {
		goto cL
	}
	gV = 2
cM:
	z7 = m.G1
	if z7 == 0 {
		goto cN
	}
	lS = bS
cO:
	lT = lS
	lU = gV
	b3 = bT
	aG = d5
cP:
	z8 = m.G1
	if z8 == 0 {
		goto cQ
	}
	ef = lT
	a3 = lU
cR:
	z9 = m.G1
	if z9 == 0 {
		goto cS
	}
	gX = ef
cT:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(d == 26) != 0 {
		goto cU
	}
	aH = b3
cV:
	AU = m.G1
	if AU == 0 {
		goto cW
	}
	ek = gX
cX:
	AV = m.G1
	if AV == 0 {
		goto cY
	}
	ma = a3
cZ:
	mb = ek
	g6 = ac
	cb = ma
	a5 = ad
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AW = m.G1
	if AW == 0 {
		goto c1
	}
	el = mb
c2:
	AY = m.G1
	if base.B2i32(AY == 0)|base.B2i32(d == 27) != 0 {
		goto c3
	}
	et = el
c4:
	BJ = m.G1
	if BJ == 0 {
		goto c5
	}
	cg = g6
c6:
	BM = m.G1
	if base.B2i32(BM == 0)|base.B2i32(d == 28) != 0 {
		goto c7
	}
	hc = et
c8:
	BP = m.G1
	if BP == 0 {
		goto c9
	}
	mm = cb
	mn = a5
da:
	mo = hc
	mp = cg
	mq = mm
	mr = mn
db:
	BQ = m.G1
	if BQ == 0 {
		goto dc
	}
	mt = mo
	mu = mq
dd:
	he = mt
	ae = mp
	a6 = mu
	eu = aH
	af = mr
F:
	BS = m.G1
	if BS != 0 {
		goto de
	}
	ag = a6 & 1
df:
	BT = m.G1
	if BT == 0 {
		goto dg
	}
	ev = S
dh:
	BU = m.G1
	if base.B2i32(BU == 0)|base.B2i32(d == 29) != 0 {
		goto di
	}
	L = eu
dj:
	CE = m.G1
	if CE == 0 {
		goto dk
	}
	eA = ev
dl:
	CF = m.G1
	if base.B2i32(CF == 0)|base.B2i32(d == 30) != 0 {
		goto dm
	}
	mE = eA
dn:
	CI = m.G1
	if CI == 0 {
		goto do
	}
	eB = mE
	ho = a6
	ap = aG
dp:
	CM = m.G1
	if eB != 0 {
		goto dq
	}
	mI = 1
dr:
	if mI != 0 {
		goto ds
	}
	mZ = eB
	cs = ho
dt:
	CX = m.G1
	if CX != 0 {
		goto du
	}
	eG = c + 8
dv:
	CY = m.G1
	if base.B2i32(CY == 0)|base.B2i32(d == 32) != 0 {
		goto dw
	}
	m0 = eG
dx:
	C1 = m.G1
	if C1 == 0 {
		goto dy
	}
	ct = m0
dz:
	C2 = m.G1
	if base.B2i32(C2 == 0)|base.B2i32(d == 33) != 0 {
		goto dA
	}
dB:
	Dz = m.G1
	if base.B2i32(Dz == 0)|base.B2i32(d == 34) != 0 {
		goto dC
	}
	eJ = L
dD:
	D5 = m.G1
	if D5 == 0 {
		goto dE
	}
	hA = ag
	a9 = cs
	hB = ap
dF:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(d == 35) != 0 {
		goto dG
	}
	hH = hB
dH:
	EM = m.G1
	if EM == 0 {
		goto dI
	}
G:
	EN = m.G1
	if EN == 0 {
		goto dJ
	}
dK:
	m.StepsLeft = b
	return
at:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 48
	nw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(I)))
	ny = *(*int32)(unsafe.Add(a, uint32(I)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	nB = *(*int32)(unsafe.Add(a, uint32(I)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(I)+24))
	nD = *(*int32)(unsafe.Add(a, uint32(I)+28))
	nE = *(*int32)(unsafe.Add(a, uint32(I)+32))
	nF = *(*int32)(unsafe.Add(a, uint32(I)+36))
	nG = *(*int32)(unsafe.Add(a, uint32(I)+40))
	nH = *(*int32)(unsafe.Add(a, uint32(I)+44))
	nI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	t = nx
	aq = nI
	x = ny
	bb = nz
	hJ = nA
	hK = nB
	aJ = nC
	z = nD
	T = nE
	aK = nF
	u = nG
	B = nH
	goto au
a:
	EP = m.G2
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(EQ))) = q
	ER = m.G2
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ET + 4
	EU = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(EU)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = p
	EV = m.G2
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = EX + 48
	m.StepsLeft = b
	return
av:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	d = nP
	goto aw
ax:
	nR = m.G0
	cw = nR - 4128
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bb
	ar = cw
	c = cw
	goto ay
az:
	m.StepsLeft = b - 1
	nT = Fn2338(m, bb, 17929104)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		e = t
		f = aq
		g = x
		h = bb
		i = ar
		j = aJ
		k = z
		l = T
		n = aK
		o = u
		p = B
		q = 0
		goto a
	}
	hM = nT
	goto aA
aB:
	cx = hM
	goto aC
aD:
	if cx != 0 {
		hV = cx
		hW = aK
		goto aI
	}
	nX = base.B2i32(1073741824 <= uint32(t))
	if 1073741824 <= uint32(t) {
		dP = t
		f9 = aq
		ga = x
		gb = nX
		gc = ar
		gd = aJ
		ge = z
		gf = T
		gg = aK
		gh = u
		gi = B
		goto cr
	}
	bc = t << 2
	goto aE
aF:
	hN = 0
	nZ = m.G1
	if nZ == 2 {
		goto dL
	}
	cz = c
	eN = bc
	eO = t
	eP = hN
dM:
	n8 = m.G1
	if n8 == 2 {
		goto dN
	}
	eQ = hN
dO:
	of = m.G1
	hO = 0
	if base.B2i32(of == hO)|base.B2i32(eQ == hO) != 0 {
		goto dP
	}
	bd = eP
dQ:
	oi = m.G1
	if oi == 0 {
		goto dR
	}
dS:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(eQ == 1) != 0 {
		goto dT
	}
	eR = cz
dU:
	om = m.G1
	if om == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hU = 1
	ow = m.G1
	if ow == hU {
		e = t
		f = aq
		g = x
		h = bc
		i = ar
		j = aJ
		k = z
		l = T
		n = aK
		o = u
		p = B
		q = hU
		goto a
	}
	eS = hT
	goto aG
dL:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 16
	n3 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(n3)))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	n5 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = n4
	eN = n7
	eO = n5
	eP = n6
	goto dM
I:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = hS
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = hR
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 16
	hT = 0
	goto H
dN:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	eQ = oe
	goto dO
dP:
	hP = 0
	m.StepsLeft = b - 1
	og = Fn2659(m, hP, 32794, 20)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		hR = eP
		hS = hP
		goto I
	}
	bd = og
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(cz))) = bd
	goto dS
dT:
	m.StepsLeft = b - 1
	ok = Fn2731(m, eN)
	a = m.M
	b = m.StepsLeft
	hQ = 1
	ol = m.G1
	if ol == hQ {
		hR = bd
		hS = hQ
		goto I
	}
	eR = ok
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(bd+16))) = eO
	*(*int32)(unsafe.Add(a, uint32(bd+8))) = eR
	hT = eR
	goto H
aJ:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	eU = ar - (t<<2+15)&-16
	m.G0 = eU
	hX = base.B2i32(t == eT)
	if t == eT {
		bf = t
		bg = aq
		bh = hX
		bi = ar
		bj = aJ
		bk = eU
		goto l
	}
	hY = hX
	hZ = eU
	goto aK
aL:
	h1 = 2
	eV = t << (uint(h1) % 32)
	h2 = 0
	h3 = base.B2i32(eV == h2)
	if h3 == h2 {
		goto dW
	}
dX:
	h4 = *(*int32)(unsafe.Add(a, uint32(eV+F-4)))
	cB = base.B2i32(h4 == 0)
	as = h4
	P = h3
	aL = h1
	goto aM
dW:
	base.MemoryCopy(m, F, aq, eV)
	goto dX
aN:
	if cB != 0 {
		Q = t
		be = cB
		J = aL
		goto b
	}
	h5 = as & 3
	if h5 != 0 {
		Q = t
		be = h5
		J = aL
		goto b
	}
	oB = *(*int32)(unsafe.Add(a, uint32(as)))
	eW = oB&31 - 5
	switch eW {
	case 0, 2:
		Q = t
		be = eW
		J = aL
		goto b
	default:
	}
	eX = eW
	goto aO
aP:
	oD = m.G1
	if oD == 2 {
		goto dY
	}
	cC = as
dZ:
	oK = m.G1
	oL = m.G1
	if oL == 2 {
		goto d0
	}
	h6 = 0
d1:
	if base.B2i32(oK == 0)|base.B2i32(h6 == 0) != 0 {
		goto d2
	}
	h7 = cC
d3:
	oU = m.G1
	if oU == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o5 = m.G1
	if o5 == 1 {
		e = t
		f = eX
		g = x
		h = as
		i = P
		j = aL
		k = z
		l = T
		n = F
		o = u
		p = B
		q = 2
		goto a
	}
	cD = h9
	goto aQ
dY:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	cC = oJ
	goto dZ
d5:
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = 0
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	h8 = 4
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + h8
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = cC
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + h8
	h9 = 0
	goto J
d0:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	h6 = oR
	goto d1
d2:
	m.StepsLeft = b - 1
	oS = Fn4073(m, cC, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		goto d5
	}
	h7 = oS
	goto d3
d4:
	h9 = h7
	goto J
aR:
	ia = base.B2i32(cD != 2)
	if ia == 0 {
		goto d6
	}
	cE = t - 1
	ib = base.B2i32(cE == 0)
	if cE == 0 {
		bf = cE
		bg = ib
		bh = as
		bi = P
		bj = cD
		bk = F
		goto l
	}
	ic = cE
	id = ib
	goto aS
d6:
	Q = t
	be = ia
	J = 2
	goto b
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	o8 = base.B2i32(ai == 0)
	if ai == 0 {
		bl = Q
		bm = o8
		bn = ai
		bo = P
		bp = J
		bq = F
		goto c
	}
	ie = ai & 3
	if ie != 0 {
		bl = Q
		bm = ie
		bn = ai
		bo = P
		bp = J
		bq = F
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	eY = o9&31 - 5
	switch eY {
	case 0, 2:
		bl = Q
		bm = eY
		bn = ai
		bo = P
		bp = J
		bq = F
		goto c
	default:
	}
	eZ = eY
	cF = ai
	goto aU
aV:
	pb = m.G1
	if pb == 2 {
		goto d7
	}
	cG = cF
d8:
	pi = m.G1
	pj = m.G1
	if pj == 2 {
		goto d9
	}
	ig = 0
ea:
	if base.B2i32(pi == 0)|base.B2i32(ig == 0) != 0 {
		goto eb
	}
	ih = cG
ec:
	ps = m.G1
	if ps == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	pD = m.G1
	if pD == 1 {
		e = Q
		f = eZ
		g = x
		h = cF
		i = P
		j = J
		k = z
		l = T
		n = F
		o = u
		p = B
		q = 3
		goto a
	}
	at = ij
	goto aW
d7:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	cG = ph
	goto d8
ee:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = 0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	ii = 4
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + ii
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = cG
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + ii
	ij = 0
	goto K
d9:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	ig = pp
	goto ea
eb:
	m.StepsLeft = b - 1
	pq = Fn4073(m, cG, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto ee
	}
	ih = pq
	goto ec
ed:
	ij = ih
	goto K
aX:
	pF = base.B2i32(at == 2)
	if at == 2 {
		bl = Q
		bm = at
		bn = pF
		bo = P
		bp = J
		bq = F
		goto c
	}
	cH = Q - 1
	ik = base.B2i32(cH == 0)
	if cH == 0 {
		bf = cH
		bg = at
		bh = ik
		bi = P
		bj = J
		bk = F
		goto l
	}
	D = cH
	A = at
	in = ik
	e0 = P
	w = J
	r = F + 4
	goto a3
aY:
	il = 1
	m.StepsLeft = b - 1
	Fn6149(m, 0, il, -1)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == il {
		e = bf
		f = bg
		g = x
		h = bh
		i = bi
		j = bj
		k = z
		l = T
		n = bk
		o = u
		p = B
		q = 4
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	im = bm
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	pL = *(*int32)(unsafe.Add(a, uint32(r)))
	cI = pL
	goto a5
a6:
	pN = m.G1
	if pN == 2 {
		goto ef
	}
	cJ = cI
eg:
	pU = m.G1
	pV = m.G1
	if pV == 2 {
		goto eh
	}
	io = 0
ei:
	if base.B2i32(pU == 0)|base.B2i32(io == 0) != 0 {
		goto ej
	}
	ip = cJ
ek:
	p4 = m.G1
	if p4 == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qf = m.G1
	if qf == 1 {
		e = D
		f = A
		g = x
		h = cI
		i = e0
		j = w
		k = z
		l = T
		n = r
		o = u
		p = B
		q = 5
		goto a
	}
	U = ir
	goto a7
ef:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	cJ = pT
	goto eg
em:
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = 0
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	iq = 4
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + iq
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = cJ
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + iq
	ir = 0
	goto L
eh:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 4
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	io = p1
	goto ei
ej:
	m.StepsLeft = b - 1
	p2 = Fn4073(m, cJ, 7, 16780132, 3249)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		goto em
	}
	ip = p2
	goto ek
el:
	ir = ip
	goto L
a8:
	cK = e0
	goto a9
ba:
	if cK != 0 {
		iY = U
		iZ = cK
		i0 = T
		goto bo
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	cL = e1 & 8192
	if cL == 0 {
		goto en
	}
	qk = base.B2i32(e1&4161536 != 65536)
	if e1&4161536 != 65536 {
		f8 = D
		dF = A
		dG = x
		dH = U
		dI = qk
		dJ = w
		dK = z
		dL = cL
		dM = u
		dN = B
		goto D
	}
	e2 = U + 8
eo:
	it = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = it
	ql = *(*int32)(unsafe.Add(a, uint32(e2+4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ql
	cM = c + 16
	br = it
	bs = cL
	goto bb
en:
	is = *(*int32)(unsafe.Add(a, uint32(U+8)))
	qi = base.B2i32(is != 2)
	if is != 2 {
		f8 = D
		dF = A
		dG = x
		dH = U
		dI = qi
		dJ = w
		dK = z
		dL = cL
		dM = u
		dN = B
		goto D
	}
	qj = *(*int32)(unsafe.Add(a, uint32(U+16)))
	e2 = qj
	goto eo
bc:
	e3 = 0
	qn = m.G1
	if qn == 2 {
		goto ep
	}
	cN = cM
	iv = e3
eq:
	qu = m.G1
	if qu == 2 {
		goto er
	}
	iw = e3
es:
	qB = m.G1
	if qB == 0 {
		goto et
	}
	au = iv
	iy = e3
eu:
	qC = m.G1
	if qC == 0 {
		goto ev
	}
ew:
	qE = m.G1
	iz = 0
	if base.B2i32(qE == iz)|base.B2i32(iw == iz) != 0 {
		goto ex
	}
	e4 = au
ey:
	qH = m.G1
	if qH == 0 {
		goto ez
	}
eA:
	iA = e4
eB:
	qI = m.G1
	if qI == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qS = m.G1
	if qS == 1 {
		e = D
		f = A
		g = x
		h = cM
		i = br
		j = w
		k = z
		l = bs
		n = r
		o = u
		p = B
		q = 6
		goto a
	}
	iD = iC
	goto bd
ep:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 8
	qr = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(iu)))
	qt = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	cN = qs
	iv = qt
	goto eq
eD:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = cN
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = au
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	iC = 0
	goto M
er:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	iw = qA
	goto es
et:
	ix = *(*int32)(unsafe.Add(a, uint32(cN)))
	au = ix
	iy = base.B2i32(ix == 0)
	goto eu
ev:
	if iy != 0 {
		goto N
	}
	if au&3 != 0 {
		goto N
	}
	qD = *(*int32)(unsafe.Add(a, uint32(au)))
	if qD&31 == 5 {
		iA = au
		goto eB
	}
N:
	goto ew
ex:
	m.StepsLeft = b - 1
	qF = Fn4071(m, au, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		goto eD
	}
	e4 = qF
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(cN))) = e4
	goto eA
eC:
	iC = iA
	goto M
be:
	cO = iD
	goto bf
bg:
	cP = 0
	qV = m.G1
	if qV == 2 {
		goto eE
	}
	bt = cO
	iE = cP
	iF = cP
eF:
	q3 = m.G1
	if q3 == 2 {
		goto eG
	}
	bu = cP
eH:
	ra = m.G1
	if ra == 0 {
		goto eI
	}
	av = iE
	iI = cP
	bv = iF
eJ:
	rc = m.G1
	if rc == 0 {
		goto eK
	}
eL:
	re = m.G1
	iJ = 0
	if base.B2i32(re == iJ)|base.B2i32(bu == iJ) != 0 {
		goto eM
	}
	e6 = av
eN:
	rh = m.G1
	if rh == 0 {
		goto eO
	}
eP:
	cQ = e6
eQ:
	ri = m.G1
	if ri != 0 {
		goto eR
	}
	bw = bv + 12
eS:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(bu == 1) != 0 {
		goto eT
	}
	cR = cQ
eU:
	rm = m.G1
	if rm == 0 {
		goto eV
	}
	cS = cR
eW:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(bu == 2) != 0 {
		goto eX
	}
eY:
	rq = m.G1
	if rq == 0 {
		goto eZ
	}
	e7 = cS
e0:
	rr = m.G1
	if rr == 0 {
		goto e1
	}
	e8 = e7
e2:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(bu == 3) != 0 {
		goto e3
	}
e4:
	ru = m.G1
	if ru == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	rE = m.G1
	if rE == 1 {
		e = D
		f = A
		g = x
		h = cO
		i = br
		j = w
		k = z
		l = bs
		n = r
		o = u
		p = B
		q = 7
		goto a
	}
	iN = iM
	goto bh
eE:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 12
	qZ = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(e5)))
	q1 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	bt = q0
	iE = q1
	iF = q2
	goto eF
d:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = cV
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cT
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = bv
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 12
	iM = 0
	goto O
eG:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 4
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	bu = q9
	goto eH
eI:
	rb = m.G0
	iG = rb - 16
	m.G0 = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bt)))
	av = iH
	iI = base.B2i32(iH == 0)
	bv = iG
	goto eJ
eK:
	if iI != 0 {
		goto P
	}
	if av&3 != 0 {
		goto P
	}
	rd = *(*int32)(unsafe.Add(a, uint32(av)))
	if rd&31 == 5 {
		cQ = av
		goto eQ
	}
P:
	goto eL
eM:
	m.StepsLeft = b - 1
	rf = Fn4071(m, av, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		cT = bt
		cU = av
		cV = 0
		goto d
	}
	e6 = rf
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(bt))) = e6
	goto eP
eR:
	bw = bt
	goto eS
eT:
	m.StepsLeft = b - 1
	rk = Fn5298(m, cQ, bw)
	a = m.M
	b = m.StepsLeft
	iK = 1
	rl = m.G1
	if rl == iK {
		cT = bw
		cU = cQ
		cV = iK
		goto d
	}
	cR = rk
	goto eU
eV:
	if cR != 0 {
		e7 = cR
		goto e0
	}
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	rn = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if rn != 0 {
		e8 = iL
		goto e2
	}
	cS = iL
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn2311(m, cS, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		cT = bw
		cU = cS
		cV = 2
		goto d
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	m.G0 = bv + 16
	iM = e7
	goto O
e3:
	m.StepsLeft = b - 1
	Fn2311(m, e8, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		cT = bw
		cU = e8
		cV = 3
		goto d
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = rG
	goto bj
bk:
	iO = 0
	rI = m.G1
	if rI == 2 {
		goto e6
	}
	aw = cW
	iQ = iO
e7:
	rP = m.G1
	if rP == 2 {
		goto e8
	}
	iR = iO
e9:
	rW = m.G1
	if rW == 0 {
		goto fa
	}
	fa = iQ
fb:
	rY = m.G1
	if rY == 0 {
		goto fc
	}
	fb = fa
fd:
	r0 = m.G1
	iS = 0
	if base.B2i32(r0 == iS)|base.B2i32(iR == iS) != 0 {
		goto fe
	}
	iU = aw
ff:
	iV = iU
fg:
	r3 = m.G1
	if r3 == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	sd = m.G1
	if sd == 1 {
		e = D
		f = A
		g = x
		h = cW
		i = br
		j = w
		k = z
		l = bs
		n = r
		o = u
		p = B
		q = 8
		goto a
	}
	fc = iX
	goto bl
e6:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 8
	rM = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(rM)))
	rN = *(*int32)(unsafe.Add(a, uint32(iP)))
	rO = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	aw = rN
	iQ = rO
	goto e7
fi:
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = 0
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 4
	r9 = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = aw
	*(*int32)(unsafe.Add(a, uint32(iW)+4)) = fb
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 8
	iX = 0
	goto Q
e8:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	iR = rV
	goto e9
fa:
	rX = *(*int32)(unsafe.Add(a, uint32(aw)))
	fa = base.B2i32(rX&51200 == 2048)
	goto fb
fc:
	if fa != 0 {
		iV = aw
		goto fg
	}
	m.StepsLeft = b - 1
	rZ = Fn4032(m, aw)
	a = m.M
	b = m.StepsLeft
	fb = rZ
	goto fd
fe:
	iT = 1
	m.StepsLeft = b - 1
	r1 = Fn5223(m, fb, aw, iT)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == iT {
		goto fi
	}
	iU = r1
	goto ff
fh:
	iX = iV
	goto Q
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fc
	goto bn
bp:
	i1 = r
	i2 = D
	goto bq
bs:
	fe = 0
	sh = m.G1
	if sh == 2 {
		goto fj
	}
	cX = V
	i4 = fe
fk:
	so = m.G1
	if so == 2 {
		goto fl
	}
	i5 = fe
fm:
	sv = m.G1
	if sv == 0 {
		goto fn
	}
	ax = i4
	i7 = fe
fo:
	sw = m.G1
	if sw == 0 {
		goto fp
	}
fq:
	sy = m.G1
	i8 = 0
	if base.B2i32(sy == i8)|base.B2i32(i5 == i8) != 0 {
		goto fr
	}
	ff = ax
fs:
	sB = m.G1
	if sB == 0 {
		goto ft
	}
fu:
	i9 = ff
fv:
	sC = m.G1
	if sC == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	sM = m.G1
	if sM == 1 {
		e = D
		f = A
		g = x
		h = V
		i = aM
		j = w
		k = z
		l = fd
		n = r
		o = u
		p = B
		q = 9
		goto a
	}
	jc = jb
	goto bt
fj:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 8
	sl = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(sl)))
	sm = *(*int32)(unsafe.Add(a, uint32(i3)))
	sn = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	cX = sm
	i4 = sn
	goto fk
fx:
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = 0
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 4
	sI = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = cX
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = ax
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 8
	jb = 0
	goto R
fl:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 4
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	i5 = su
	goto fm
fn:
	i6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	ax = i6
	i7 = base.B2i32(i6 == 0)
	goto fo
fp:
	if i7 != 0 {
		goto S
	}
	if ax&3 != 0 {
		goto S
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if sx&31 == 5 {
		i9 = ax
		goto fv
	}
S:
	goto fq
fr:
	m.StepsLeft = b - 1
	sz = Fn4071(m, ax, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		goto fx
	}
	ff = sz
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(cX))) = ff
	goto fu
fw:
	jb = i9
	goto R
bu:
	sO = *(*int32)(unsafe.Add(a, uint32(V)))
	cY = sO
	goto bv
bw:
	jd = 0
	sQ = m.G1
	if sQ == 2 {
		goto fy
	}
	ay = cY
	jf = jd
fz:
	sX = m.G1
	if sX == 2 {
		goto fA
	}
	jg = jd
fB:
	s4 = m.G1
	if s4 == 0 {
		goto fC
	}
	fg = jf
fD:
	s6 = m.G1
	if s6 == 0 {
		goto fE
	}
	fh = fg
fF:
	s8 = m.G1
	jh = 0
	if base.B2i32(s8 == jh)|base.B2i32(jg == jh) != 0 {
		goto fG
	}
	jj = ay
fH:
	jk = jj
fI:
	tb = m.G1
	if tb == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	tl = m.G1
	if tl == 1 {
		e = D
		f = A
		g = x
		h = V
		i = aM
		j = w
		k = z
		l = cY
		n = r
		o = u
		p = B
		q = 10
		goto a
	}
	cZ = jm
	goto bx
fy:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 8
	sU = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(sU)))
	sV = *(*int32)(unsafe.Add(a, uint32(je)))
	sW = *(*int32)(unsafe.Add(a, uint32(je)+4))
	ay = sV
	jf = sW
	goto fz
fK:
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(td))) = 0
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 4
	th = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = ay
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = fh
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 8
	jm = 0
	goto T
fA:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 4
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	jg = s3
	goto fB
fC:
	s5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	fg = base.B2i32(s5&51200 == 2048)
	goto fD
fE:
	if fg != 0 {
		jk = ay
		goto fI
	}
	m.StepsLeft = b - 1
	s7 = Fn4032(m, ay)
	a = m.M
	b = m.StepsLeft
	fh = s7
	goto fF
fG:
	ji = 1
	m.StepsLeft = b - 1
	s9 = Fn5223(m, fh, ay, ji)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == ji {
		goto fK
	}
	jj = s9
	goto fH
fJ:
	jm = jk
	goto T
by:
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	goto bz
bA:
	c0 = 0
	to = m.G1
	if to == 2 {
		goto fL
	}
	bx = V
	jn = c0
	jo = c0
fM:
	tw = m.G1
	if tw == 2 {
		goto fN
	}
	by = c0
fO:
	tD = m.G1
	if tD == 0 {
		goto fP
	}
	az = jn
	jr = c0
	bz = jo
fQ:
	tF = m.G1
	if tF == 0 {
		goto fR
	}
fS:
	tH = m.G1
	js = 0
	if base.B2i32(tH == js)|base.B2i32(by == js) != 0 {
		goto fT
	}
	fj = az
fU:
	tK = m.G1
	if tK == 0 {
		goto fV
	}
fW:
	c1 = fj
fX:
	tL = m.G1
	if tL != 0 {
		goto fY
	}
	bA = bz + 12
fZ:
	tM = m.G1
	if base.B2i32(tM == 0)|base.B2i32(by == 1) != 0 {
		goto f0
	}
	c2 = c1
f1:
	tP = m.G1
	if tP == 0 {
		goto f2
	}
	c3 = c2
f3:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(by == 2) != 0 {
		goto f4
	}
f5:
	tT = m.G1
	if tT == 0 {
		goto f6
	}
	fk = c3
f7:
	tU = m.G1
	if tU == 0 {
		goto f8
	}
	fl = fk
f9:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(by == 3) != 0 {
		goto ga
	}
gb:
	tX = m.G1
	if tX == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	t7 = m.G1
	if t7 == 1 {
		e = D
		f = A
		g = x
		h = V
		i = aM
		j = w
		k = z
		l = cZ
		n = r
		o = u
		p = B
		q = 11
		goto a
	}
	aj = jv
	goto bB
fL:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 12
	ts = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(ts)))
	tt = *(*int32)(unsafe.Add(a, uint32(fi)))
	tu = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	tv = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	bx = tt
	jn = tu
	jo = tv
	goto fM
e:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = c6
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = c4
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = bz
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 12
	jv = 0
	goto U
fN:
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz - 4
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	by = tC
	goto fO
fP:
	tE = m.G0
	jp = tE - 16
	m.G0 = jp
	jq = *(*int32)(unsafe.Add(a, uint32(bx)))
	az = jq
	jr = base.B2i32(jq == 0)
	bz = jp
	goto fQ
fR:
	if jr != 0 {
		goto V
	}
	if az&3 != 0 {
		goto V
	}
	tG = *(*int32)(unsafe.Add(a, uint32(az)))
	if tG&31 == 5 {
		c1 = az
		goto fX
	}
V:
	goto fS
fT:
	m.StepsLeft = b - 1
	tI = Fn4071(m, az, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		c4 = bx
		c5 = az
		c6 = 0
		goto e
	}
	fj = tI
	goto fU
fV:
	*(*int32)(unsafe.Add(a, uint32(bx))) = fj
	goto fW
fY:
	bA = bx
	goto fZ
f0:
	m.StepsLeft = b - 1
	tN = Fn5298(m, c1, bA)
	a = m.M
	b = m.StepsLeft
	jt = 1
	tO = m.G1
	if tO == jt {
		c4 = bA
		c5 = c1
		c6 = jt
		goto e
	}
	c2 = tN
	goto f1
f2:
	if c2 != 0 {
		fk = c2
		goto f7
	}
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	tQ = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if tQ != 0 {
		fl = ju
		goto f9
	}
	c3 = ju
	goto f3
f4:
	m.StepsLeft = b - 1
	Fn2311(m, c3, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		c4 = bA
		c5 = c3
		c6 = 2
		goto e
	}
	goto f5
f6:
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	m.G0 = bz + 16
	jv = fk
	goto U
ga:
	m.StepsLeft = b - 1
	Fn2311(m, fl, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		c4 = bA
		c5 = fl
		c6 = 3
		goto e
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	jw = V + 4
	fn = aM - 1
	if fn != 0 {
		V = jw
		aM = fn
		fd = aj
		goto br
	}
	jx = jw
	c7 = fn
	goto bD
bE:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if jy == 0 {
		goto gd
	}
	jB = D
	jC = jy
ge:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = jD
	C = jB
	ak = jD
	y = jC
	goto bF
gd:
	ua = *(*int32)(unsafe.Add(a, uint32(r)))
	if D != 1 {
		goto gf
	}
	jz = 0
gg:
	if x != 0 {
		goto gh
	}
	jA = D
gi:
	jB = jA
	jC = ua
	goto ge
gf:
	jz = D
	goto gg
gh:
	jA = jz
	goto gi
bG:
	m.StepsLeft = b - 1
	uc = Fn2338(m, ak, 17929104)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		e = C
		f = A
		g = x
		h = ak
		i = c7
		j = w
		k = z
		l = aj
		n = r
		o = u
		p = y
		q = 12
		goto a
	}
	v = uc
	goto bH
bI:
	base.MemoryFill(m, v, int32(0), int32(96))
	c8 = base.B2i32(w == 2)
	goto bJ
bK:
	if c8 != 0 {
		fq = c8
		aN = c7
		goto z
	}
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	if jE&32768 == 0 {
		goto gj
	}
	ug = *(*int32)(unsafe.Add(a, uint32(w+24)))
	bB = ug
gk:
	jF = base.B2i32(bB == 0)
	if bB == 0 {
		fq = jF
		aN = bB
		goto z
	}
	fo = jF
	fp = bB
	goto bL
gj:
	bB = int32(uint32(jE)>>16) & 15
	goto gk
bM:
	m.StepsLeft = b - 1
	ui = Fn2846(m, w, 2822, ak)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		e = C
		f = A
		g = fo
		h = ak
		i = fp
		j = w
		k = v
		l = aj
		n = r
		o = u
		p = y
		q = 13
		goto a
	}
	jG = ui
	goto bN
bO:
	bC = fq
	goto bP
bQ:
	jH = uk
	goto bR
bS:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(d == 14) != 0 {
		goto gl
	}
	bF = ak
gm:
	u3 = m.G1
	if u3 == 0 {
		goto gn
	}
	dd = bC
gp:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(d == 15) != 0 {
		goto gq
	}
	jR = A
gr:
	u7 = m.G1
	if u7 == 0 {
		goto gs
	}
	jU = jR
	jV = dd
gt:
	jW = jU
	jX = jV
	jY = bF
	goto bT
gl:
	c9 = 0
	un = m.G1
	if un == 2 {
		goto gu
	}
	jI = c9
	jJ = c9
	jK = c9
gv:
	uv = m.G1
	if uv == 2 {
		goto gw
	}
	da = c9
gx:
	uC = m.G1
	if uC == 0 {
		goto gy
	}
	bD = jI
	bE = jJ
	db = jK
gz:
	uG = m.G1
	if bE != 0 {
		goto gA
	}
	jL = 1
gB:
	if jL != 0 {
		goto gC
	}
	dc = bD
gD:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(da == 1) != 0 {
		goto gE
	}
	aO = dc
gF:
	uO = m.G1
	if uO == 0 {
		goto gG
	}
	ft = bE
gH:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(da == 2) != 0 {
		goto gI
	}
	jP = ft
gJ:
	uS = m.G1
	if uS == 0 {
		goto gK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	u2 = m.G1
	if u2 == 1 {
		e = C
		f = A
		g = bC
		h = ak
		i = aN
		j = w
		k = v
		l = aj
		n = r
		o = u
		p = y
		q = 14
		goto a
	}
	bF = fy
	goto gm
gu:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 12
	ur = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(ur)))
	us = *(*int32)(unsafe.Add(a, uint32(fr)))
	ut = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	uu = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	jI = us
	jJ = uu
	jK = ut
	goto gv
p:
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = fw
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 4
	uY = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fu
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = db
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 + 12
	fy = 0
	goto o
gw:
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy - 4
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	da = uB
	goto gx
gy:
	uD = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	uE = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	uF = *(*int32)(unsafe.Add(a, _consts[4]))
	bD = uD
	bE = base.B2i32(uE == 0)
	db = uF
	goto gz
gA:
	jL = uG
	goto gB
gC:
	uH = m.G1
	jM = 0
	if base.B2i32(uH == jM)|base.B2i32(da == jM) != 0 {
		goto gL
	}
	fs = bD
gM:
	uK = m.G1
	if uK == 0 {
		goto gN
	}
	dc = fs
	goto gD
gL:
	m.StepsLeft = b - 1
	uI = Fn2662(m, db, bD, 8199, 8)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		fu = bD
		fv = bE
		fw = 0
		goto p
	}
	fs = uI
	goto gM
gN:
	fy = fs
	goto o
gE:
	m.StepsLeft = b - 1
	uM = Fn2662(m, db, dc, 7, 20)
	a = m.M
	b = m.StepsLeft
	jN = 1
	uN = m.G1
	if uN == jN {
		fu = dc
		fv = bE
		fw = jN
		goto p
	}
	aO = uM
	goto gF
gG:
	jO = aO + 12
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	ft = jO
	goto gH
gI:
	m.StepsLeft = b - 1
	uQ = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		fu = aO
		fv = ft
		fw = 2
		goto p
	}
	jP = uQ
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(aO+16))) = jP
	fy = aO
	goto o
gn:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF
	dd = c + 16
	goto gp
gq:
	m.StepsLeft = b - 1
	u5 = Fn2846(m, A, 2823, dd)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		e = C
		f = A
		g = dd
		h = bF
		i = aN
		j = w
		k = v
		l = aj
		n = r
		o = u
		p = y
		q = 15
		goto a
	}
	jR = u5
	goto gr
gs:
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(v+88))) = u8
	jS = v + 84
	jT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jT
	jU = jS
	jV = jT
	goto gt
bU:
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	fz = v + 32
	va = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	jZ = va & -2
	j0 = base.B2i32(C == 0)
	fA = jZ | j0
	*(*uint16)(unsafe.Add(a, uint32(fz))) = uint16(fA)
	if C != 0 {
		S = C
		gz = jZ
		ac = j0
		d0 = fz
		d1 = aN
		d2 = w
		s = v
		G = aj
		ad = r
		E = fA
		H = y
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	fB = y + 12
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if vb&32 != 0 {
		goto gO
	}
	fC = fB
gP:
	j1 = 0
	fD = j1
	fE = fC
	fF = fC
	aA = fB
	fG = j1
	aB = fA
	goto bV
gO:
	vc = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = vc
	goto gP
bW:
	aC = fD
	aP = fE
	al = fF
	W = fG
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch de {
	case 0:
		goto gR
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto W
	case 9:
		goto gS
	default:
	}
	if de != 32 {
		goto W
	}
gS:
	if aC != 0 {
		df = aC
		dg = W
		goto q
	}
	if W == 0 {
		df = aC
		dg = W
		goto q
	}
	j2 = aP - W
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j2
	df = j2
	dg = W
q:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fH = df
	dh = ve
	di = dg
gT:
	vf = 16930811
	dj = base.I32_extend8_s(dh)
	vg = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if vg == dj&255 {
		goto gU
	}
	j3 = 21
	j4 = 16930812
	vh = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if vh == dj&255 {
		j9 = j4
		fK = j3
		goto gV
	}
	dk = j4
	fI = j3
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = *(*int32)(unsafe.Add(a, uint32(dk)))
	j5 = vi ^ dj&255*16843009
	j6 = -2139062144
	if (16843008-j5|j5)&j6 != j6 {
		fL = dk
		fM = fI
		goto X
	}
	j7 = 4
	j8 = dk + j7
	fJ = fI - j7
	if 3 < uint32(fJ) {
		dk = j8
		fI = fJ
		goto gW
	}
	j9 = j8
	fK = fJ
gV:
	if fK == 0 {
		goto gX
	}
	fL = j9
	fM = fK
X:
	dl = fL
	ka = fM
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dj&255 == vj {
		goto gZ
	}
	kb = 1
	kc = ka - kb
	if kc != 0 {
		dl = dl + kb
		ka = kc
		goto gY
	}
gX:
	kd = 0
g0:
	if fH != 0 {
		dn = fH
		fN = dh
		goto Y
	}
	ke = 0
	dm = dh&255 - 47
	switch dm {
	case 0:
		goto g1
	default:
		dn = ke
		fN = dm
	case 14:
		ds = ke
		aR = aP
		aD = al
		aS = dm
		R = di
		K = aB
		goto m
	}
Y:
	if kd != 0 {
		ds = dn
		aR = aP
		aD = al
		aS = fN
		R = di
		K = aB
		goto m
	}
	kg = 1
	aC = dn
	aP = aP + kg
	al = al + kg
	W = di
	goto gQ
gR:
	bG = aC
	bH = aP
	aQ = base.B2i32(W == 0)
	do = de
	bI = W
	goto bX
W:
	if W != 0 {
		fH = aC
		dh = de
		di = W
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	df = aC
	dg = al
	goto q
gU:
	fL = vf
	fM = 22
	goto X
gZ:
	kd = dl
	goto g0
g1:
	kf = 256
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kf
	dn = kf
	fN = dm
	goto Y
bY:
	if aQ != 0 {
		fQ = bG
		fR = aQ
		dr = aB
		goto A
	}
	if bG == 0 {
		goto g2
	}
	fO = bG
g3:
	vl = base.B2i32(8 < uint32(fO-1))
	if 8 < uint32(fO-1) {
		fQ = vl
		fR = aQ
		dr = aB
		goto A
	}
	dp = c + 16
	goto bZ
g2:
	kh = bH - bI
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kh
	fO = kh
	goto g3
b0:
	m.StepsLeft = b - 1
	vn = Fn7274(m, dp, 17929152, 29, 9, 2824)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		e = C
		f = dp
		g = bH
		h = aQ
		i = do
		j = aA
		k = v
		l = bI
		n = r
		o = aB
		p = y
		q = 16
		goto a
	}
	dq = vn
	goto b1
b2:
	fP = v + 32
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if dq != 0 {
		ds = fP
		aR = bH
		aD = dq
		aS = do
		R = bI
		K = ki
		goto m
	}
	kj = fP
	kk = ki
	goto b3
b4:
	kl = v + 32
	km = dr & 65534
	*(*uint16)(unsafe.Add(a, uint32(kl))) = uint16(km)
	kn = kl
	ko = km
	goto b5
b6:
	fS = K & 1
	if fS != 0 {
		S = C
		gz = fS
		ac = aR
		d0 = aD
		d1 = aS
		d2 = aA
		s = v
		G = R
		ad = r
		E = K
		H = y
		goto E
	}
	fT = fS
	goto b7
b8:
	aT = 0
	vt = m.G1
	if vt == 2 {
		goto g4
	}
	bK = aT
	kp = aT
	kq = aT
	kr = aT
	ks = aT
g5:
	vD = m.G1
	if vD == 2 {
		goto g6
	}
	dt = aT
g7:
	vK = m.G1
	if vK == 0 {
		goto g8
	}
	bL = kp
	bM = kq
	du = kr
	dv = ks
g9:
	vO = m.G1
	if bL != 0 {
		goto ha
	}
	ku = 1
hb:
	if ku != 0 {
		goto hc
	}
	bN = bK
hd:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(dt == 1) != 0 {
		goto he
	}
	bO = bL
hf:
	vW = m.G1
	if vW == 0 {
		goto hg
	}
	dw = bN
	fV = bM
hh:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(dt == 2) != 0 {
		goto hi
	}
	fW = dw
hj:
	v0 = m.G1
	if v0 == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	wb = m.G1
	if wb == 1 {
		e = C
		f = fT
		g = aR
		h = aD
		i = aS
		j = aA
		k = v
		l = R
		n = r
		o = K
		p = y
		q = 17
		goto a
	}
	X = f1
	goto b9
g4:
	vu = m.G2
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = vw - 20
	vx = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(vx)))
	vy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	vz = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	vA = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	vB = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	vC = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = vy
	kp = vC
	kq = vz
	kr = vA
	ks = vB
	goto g5
s:
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = f0
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 + 4
	v7 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = fX
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = dv
	v8 = m.G2
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = wa + 20
	f1 = 0
	goto r
g6:
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG - 4
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	dt = vJ
	goto g7
g8:
	kt = bK + 13
	m.StepsLeft = b - 1
	vL = Fn2670(m, kt)
	a = m.M
	b = m.StepsLeft
	vM = *(*int32)(unsafe.Add(a, _consts[4]))
	vN = *(*int32)(unsafe.Add(a, _consts[9]))
	bL = base.B2i32(vL == 0)
	bM = kt
	du = vM
	dv = vN
	goto g9
ha:
	ku = vO
	goto hb
hc:
	vP = m.G1
	kv = 0
	if base.B2i32(vP == kv)|base.B2i32(dt == kv) != 0 {
		goto hl
	}
	fU = bK
hm:
	vS = m.G1
	if vS == 0 {
		goto hn
	}
	bN = fU
	goto hd
hl:
	m.StepsLeft = b - 1
	vQ = Fn2662(m, du, dv, 5, bM)
	a = m.M
	b = m.StepsLeft
	vR = m.G1
	if vR == 1 {
		fX = bK
		fY = bL
		fZ = bM
		f0 = 0
		goto s
	}
	fU = vQ
	goto hm
hn:
	f1 = fU
	goto r
he:
	m.StepsLeft = b - 1
	vU = Fn2662(m, du, dv, 8197, 20)
	a = m.M
	b = m.StepsLeft
	kw = 1
	vV = m.G1
	if vV == kw {
		fX = bN
		fY = bL
		fZ = bM
		f0 = kw
		goto s
	}
	bO = vU
	goto hf
hg:
	*(*int32)(unsafe.Add(a, uint32(bO+16))) = bN
	dw = bN + 1
	fV = bO + 12
	goto hh
hi:
	kx = 1
	m.StepsLeft = b - 1
	vY = Fn2766(m, dw, kx)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == kx {
		fX = dw
		fY = bO
		fZ = fV
		f0 = 2
		goto s
	}
	fW = vY
	goto hj
hk:
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	v1 = 0
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(v1)
	f1 = bO
	goto r
ca:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if wd&32 != 0 {
		goto ho
	}
	dx = aA
hp:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	ky = base.B2i32(dy == 0)
	if dy == 0 {
		aV = C
		aa = X
		dR = ky
		dS = aD
		aW = dy
		aX = dx
		ab = v
		aY = R
		aZ = r
		a0 = K
		aE = y
		goto n
	}
	kz = ky
	kA = dy
	kB = dx
	goto cb
ho:
	we = *(*int32)(unsafe.Add(a, uint32(aA)))
	dx = we
	goto hp
cc:
	an = f2
	goto cd
ce:
	switch an {
	case 0:
		aV = C
		aa = X
		dR = aU
		dS = an
		aW = am
		aX = Y
		ab = v
		aY = R
		aZ = r
		a0 = K
		aE = y
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8:
		kD = aU
		goto hq
	case 9:
		dD = aU
		dE = an
		f7 = am
		goto C
	default:
	}
	kC = base.B2i32(an == 32)
	if an == 32 {
		dD = kC
		dE = an
		f7 = am
		goto C
	}
	kD = kC
hq:
	kE = kD
	dz = 0
	kF = am
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = kF & 255
	switch dA {
	case 0, 9:
		kI = kE
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto hs
	default:
	}
	wh = base.B2i32(dA == 32)
	if dA == 32 {
		kI = wh
		goto Z
	}
hs:
	kG = 1
	kH = dz + Y + kG
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	kE = kH
	dz = dz + kG
	kF = wi
	goto hr
ht:
	f3 = kI
	ao = dz
	dB = dA
	goto cf
Z:
	goto ht
cg:
	m.StepsLeft = b - 1
	wk = Fn5258(m, X, Y, ao)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		e = C
		f = X
		g = f3
		h = ao
		i = dB
		j = Y
		k = v
		l = R
		n = r
		o = K
		p = y
		q = 18
		goto a
	}
	f4 = wk
	goto ch
ci:
	kJ = 1
	m.StepsLeft = b - 1
	wn = Fn5258(m, X, 16957783, kJ)
	a = m.M
	b = m.StepsLeft
	wo = m.G1
	if wo == kJ {
		e = C
		f = X
		g = f4
		h = ao
		i = dB
		j = Y
		k = v
		l = R
		n = r
		o = K
		p = y
		q = 19
		goto a
	}
	dC = wn
	goto cj
ck:
	f5 = ao + Y
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if f6 != 0 {
		aU = dC
		f2 = ao
		am = f6
		Y = f5
		goto B
	}
	aV = C
	aa = X
	dR = dC
	dS = ao
	aW = f6
	aX = f5
	ab = v
	aY = R
	aZ = r
	a0 = K
	aE = y
	goto n
cl:
	kK = Y + 1
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	aU = dD
	f2 = dE
	am = wr
	Y = kK
	goto B
cm:
	wt = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = wt
	goto cn
co:
	m.StepsLeft = b - 1
	Fn2311(m, dO, 16786530, 0)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		e = dO
		f = dF
		g = dG
		h = dH
		i = dI
		j = dJ
		k = dK
		l = dL
		n = r
		o = dM
		p = dN
		q = 20
		goto a
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	kL = 0
	wy = m.G1
	if wy == 2 {
		goto hu
	}
	gj = dP
	kN = kL
hv:
	wF = m.G1
	if wF == 2 {
		goto hw
	}
	kO = kL
hx:
	wM = m.G1
	if wM == 0 {
		goto hy
	}
	gk = gj
	gl = kN
hz:
	wP = m.G1
	kP = 0
	if base.B2i32(wP == kP)|base.B2i32(kO == kP) != 0 {
		goto hA
	}
hB:
	wR = m.G1
	if wR == 0 {
		goto hC
	}
hD:
	w1 = m.G1
	if w1 == 1 {
		e = dP
		f = f9
		g = ga
		h = gb
		i = gc
		j = gd
		k = ge
		l = gf
		n = gg
		o = gh
		p = gi
		q = 21
		goto a
	}
	goto ct
hu:
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB - 8
	wC = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(wC)))
	wD = *(*int32)(unsafe.Add(a, uint32(kM)))
	wE = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	gj = wD
	kN = wE
	goto hv
hE:
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = 0
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW + 4
	wX = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = gk
	*(*int32)(unsafe.Add(a, uint32(kQ)+4)) = gl
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 8
	goto hD
hw:
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI - 4
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	kO = wL
	goto hx
hy:
	wN = m.G0
	dQ = wN - 16
	m.G0 = dQ
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gj
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = 4
	wO = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = wO
	gl = dQ
	goto hz
hA:
	m.StepsLeft = b - 1
	Fn2311(m, gk, 16916280, gl)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		goto hE
	}
	goto hB
hC:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	kR = 12
	*(*int32)(unsafe.Add(a, uint32(ab+kR))) = aa
	kS = aa + kR
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if w4&32 != 0 {
		goto hF
	}
	Z = kS
hG:
	if Z&3 == 0 {
		a1 = Z
		goto f
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if w6 == 0 {
		goto hH
	}
	dT = Z + 1
	if dT&3 == 0 {
		a1 = dT
		goto f
	}
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if w7 == 0 {
		bQ = dT
		goto g
	}
	dU = Z + 2
	if dU&3 == 0 {
		a1 = dU
		goto f
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if w8 == 0 {
		bQ = dU
		goto g
	}
	kT = 3
	dV = Z + kT
	if dV&kT == 0 {
		a1 = dV
		goto f
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if w9 == 0 {
		bQ = dV
		goto g
	}
	gm = Z + 4
	if gm&3 != 0 {
		bQ = gm
		goto g
	}
	a1 = gm
f:
	kU = a1 - 5
	kV = a1 - 4
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = 4
	kX = kU + kW
	gn = kV + kW
	kY = *(*int32)(unsafe.Add(a, uint32(gn)))
	kZ = -2139062144
	if (16843008-kY|kY)&kZ == kZ {
		kU = kX
		kV = gn
		goto hI
	}
	k0 = kX
	gp = gn
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = 1
	k2 = k0 + k1
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if xa != 0 {
		k0 = k2
		gp = gp + k1
		goto hJ
	}
	bQ = k2
g:
	k3 = bQ - Z
hK:
	bR = k3
	gq = Z
	goto cw
hF:
	w5 = *(*int32)(unsafe.Add(a, uint32(kS)))
	Z = w5
	goto hG
hH:
	k3 = 0
	goto hK
cx:
	k4 = 0
	xc = m.G1
	if xc == 2 {
		goto hL
	}
	dW = aa
	gs = k4
	dX = bR
hM:
	xk = m.G1
	if xk == 2 {
		goto hN
	}
	gt = k4
hO:
	xr = m.G1
	k5 = 0
	if base.B2i32(xr == k5)|base.B2i32(gt == k5) != 0 {
		goto hP
	}
	dY = dX
hQ:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(gt == 1) != 0 {
		goto hR
	}
hS:
	xw = m.G1
	if xw == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	xG = m.G1
	if xG == 1 {
		e = aV
		f = aa
		g = bR
		h = gq
		i = aW
		j = aX
		k = ab
		l = aY
		n = aZ
		o = a0
		p = aE
		q = 22
		goto a
	}
	a2 = k9
	goto cy
hL:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 12
	xg = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(xg)))
	xh = *(*int32)(unsafe.Add(a, uint32(gr)))
	xi = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	dW = xh
	gs = xi
	dX = xj
	goto hM
ab:
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = k8
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB + 4
	xC = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = dW
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = k7
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF + 12
	k9 = 0
	goto aa
hN:
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn - 4
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	gt = xq
	goto hO
hP:
	m.StepsLeft = b - 1
	xs = Fn5305(m, dW, gs, dX)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		k7 = dX
		k8 = 0
		goto ab
	}
	dY = xs
	goto hQ
hR:
	m.StepsLeft = b - 1
	Fn5291(m, dY, dW)
	a = m.M
	b = m.StepsLeft
	k6 = 1
	xv = m.G1
	if xv == k6 {
		k7 = dY
		k8 = k6
		goto ab
	}
	goto hS
hT:
	k9 = dY
	goto aa
cz:
	la = a2 + 4
	*(*int32)(unsafe.Add(a, uint32(la))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2
	gv = la
	goto cA
cB:
	xJ = m.G1
	if xJ == 2 {
		goto hU
	}
	gw = a2
	dZ = aE
hV:
	xQ = m.G1
	if xQ == 2 {
		goto hW
	}
	gx = 0
hX:
	xX = m.G1
	lc = 0
	if base.B2i32(xX == lc)|base.B2i32(gx == lc) != 0 {
		goto hY
	}
	gy = dZ
hZ:
	x0 = m.G1
	if base.B2i32(x0 == 0)|base.B2i32(gx == 1) != 0 {
		goto h0
	}
ac:
	yc = m.G1
	if yc == 1 {
		e = aV
		f = gv
		g = bR
		h = a2
		i = aW
		j = aX
		k = ab
		l = aY
		n = aZ
		o = a0
		p = aE
		q = 23
		goto a
	}
	goto cC
hU:
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM - 8
	xN = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(xN)))
	xO = *(*int32)(unsafe.Add(a, uint32(lb)))
	xP = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	gw = xO
	dZ = xP
	goto hV
ad:
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = lf
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 + 4
	x8 = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = gw
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = le
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb + 8
	goto ac
hW:
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT - 4
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	gx = xW
	goto hX
hY:
	m.StepsLeft = b - 1
	xY = Fn1944(m, dZ)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		le = dZ
		lf = 0
		goto ad
	}
	gy = xY
	goto hZ
h0:
	m.StepsLeft = b - 1
	x1 = Fn1971(m, gw, gy)
	a = m.M
	b = m.StepsLeft
	ld = 1
	x2 = m.G1
	if x2 == ld {
		le = gy
		lf = ld
		goto ad
	}
	goto ac
cD:
	lh = ab + 32
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	li = lh
	lj = ye
	goto cE
cF:
	d3 = gz
	goto cG
cH:
	if d3 != 0 {
		lT = d3
		lU = d0
		b3 = d1
		aG = d2
		goto cP
	}
	lk = 0
	gA = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if gA&-3 == lk {
		gB = lk
		goto ae
	}
	ll = gA + 12
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+1)))
	if yh&32 == 0 {
		gB = ll
		goto ae
	}
	yi = *(*int32)(unsafe.Add(a, uint32(ll)))
	gB = yi
ae:
	gC = *(*int32)(unsafe.Add(a, uint32(s)))
	lm = gC + 12
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+1)))
	if yj&32 != 0 {
		goto h1
	}
	ln = lm
h2:
	bS = c + 16
	d4 = ln
	bT = gB
	d5 = gC
	goto cI
h1:
	yk = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = yk
	goto h2
cJ:
	ym = m.G1
	if ym == 2 {
		goto h3
	}
	bV = bT
	lo = O
	gD = d4
	gE = bS
	gF = 4096
h4:
	yw = m.G1
	if yw == 2 {
		goto h5
	}
	gG = O
h6:
	lp = 0
	yD = m.G1
	if yD != 0 {
		goto h7
	}
	d6 = base.B2i32(bV == lp)
h8:
	yE = m.G1
	if d6|yE == 0 {
		bZ = bV
		d8 = lp
		goto af
	}
	yF = m.G1
	lq = 0
	if base.B2i32(yF == lq)|base.B2i32(gG == lq) != 0 {
		goto h9
	}
	bY = bV
ia:
	zb = m.G1
	if zb != 0 {
		goto ib
	}
	if bY == 0 {
		goto ic
	}
	m.StepsLeft = b - 1
	zc = Fn7293(m, bY)
	a = m.M
	b = m.StepsLeft
	gM = zc + 1
	m.StepsLeft = b - 1
	d7 = Fn7300(m, gM)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto ag
	}
	if gM == 0 {
		goto ag
	}
	base.MemoryCopy(m, d7, bY, gM)
ag:
	ly = d7
	lz = d7
id:
	bZ = ly
	d8 = lz
af:
	if bZ != 0 {
		goto ie
	}
	lA = 16914255
ig:
	zd = m.G1
	if zd != 0 {
		goto ih
	}
	d9 = lA
ii:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(gG == 1) != 0 {
		goto ij
	}
	lB = d9
ik:
	zh = m.G1
	if zh == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	zr = m.G1
	if zr == 1 {
		e = S
		f = bS
		g = ac
		h = d4
		i = bT
		j = d5
		k = s
		l = G
		n = ad
		o = E
		p = H
		q = 24
		goto a
	}
	b1 = lF
	goto cK
h3:
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp - 20
	yq = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(yq)))
	yr = *(*int32)(unsafe.Add(a, uint32(bU)))
	ys = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	yt = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	yu = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	yv = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = yv
	lo = yu
	gD = yr
	gE = ys
	gF = yt
	goto h4
ai:
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = lE
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + 4
	zn = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = gD
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = lC
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = lD
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 20
	lF = 0
	goto ah
h5:
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz - 4
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	gG = yC
	goto h6
h7:
	d6 = lo
	goto h8
h9:
	bW = 0
	yG = m.G1
	if yG == 2 {
		goto im
	}
	aF = 16890820
in:
	yN = m.G1
	yO = m.G1
	if yO == 2 {
		goto io
	}
	lr = bW
ip:
	if base.B2i32(yN == 0)|base.B2i32(lr == 0) != 0 {
		goto iq
	}
ir:
	yW = m.G1
	if yW == 0 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	za = m.G1
	if za == 1 {
		lC = bV
		lD = d6
		lE = 0
		goto ai
	}
	bY = gL
	goto ia
im:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 4
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	aF = yM
	goto in
it:
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = 0
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	lw = 4
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 + lw
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = aF
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 + lw
	gL = 0
	goto t
io:
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR - 4
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	lr = yU
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn7169(m)
	a = m.M
	b = m.StepsLeft
	yV = m.G1
	if yV == 1 {
		goto it
	}
	goto ir
is:
	m.StepsLeft = b - 1
	ls = Fn7287(m, aF, 61)
	a = m.M
	b = m.StepsLeft
	if aF == ls {
		goto iu
	}
	gH = ls - aF
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(gH+aF))))
	if yX != 0 {
		bX = bW
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, _consts[23]))
	if gI == 0 {
		bX = bW
		goto h
	}
	lt = *(*int32)(unsafe.Add(a, uint32(gI)))
	if lt == 0 {
		bX = bW
		goto h
	}
	gJ = lt
	gK = gI + 4
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	yY = Fn7295(m, aF, gJ, gH)
	a = m.M
	b = m.StepsLeft
	if yY == 0 {
		goto iw
	}
ix:
	lv = *(*int32)(unsafe.Add(a, uint32(gK)))
	if lv != 0 {
		gJ = lv
		gK = gK + 4
		goto iv
	}
	bX = bW
h:
	gL = bX
	goto t
iu:
	gL = 0
	goto t
iy:
	bX = lu + 1
	goto h
iw:
	lu = gJ + gH
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	if yZ == 61 {
		goto iy
	}
	goto ix
ib:
	ly = bY
	lz = d6
	goto id
ic:
	lx = 0
	bZ = lx
	d8 = lx
	goto af
ie:
	lA = bZ
	goto ig
ih:
	d9 = bZ
	goto ii
ij:
	gN = 1
	m.StepsLeft = b - 1
	zf = Fn4453(m, gD, d9, gE, gF, gN)
	a = m.M
	b = m.StepsLeft
	zg = m.G1
	if zg == gN {
		lC = d9
		lD = d8
		lE = gN
		goto ai
	}
	lB = zf
	goto ik
il:
	m.StepsLeft = b - 1
	Fn7301(m, d8)
	a = m.M
	b = m.StepsLeft
	lF = lB
	goto ah
cL:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(d == 25) != 0 {
		goto iz
	}
	lQ = b1
iA:
	gV = lQ
	goto cM
iz:
	ea = 0
	zu = m.G1
	if zu == 2 {
		goto iB
	}
	ec = b1
	gO = ea
	gP = ea
	gQ = ea
iC:
	zD = m.G1
	if zD == 2 {
		goto iD
	}
	gR = ea
iE:
	zK = m.G1
	if zK == 0 {
		goto iF
	}
	ed = ec
iG:
	zM = m.G1
	lG = 0
	if base.B2i32(zM == lG)|base.B2i32(gR == lG) != 0 {
		goto iH
	}
iI:
	zO = m.G1
	if zO == 0 {
		goto iJ
	}
	b2 = ed
iK:
	zP = m.G1
	if zP == 0 {
		goto iL
	}
	gS = gO
	gT = gP
	gU = gQ
iM:
	zT = m.G1
	if base.B2i32(zT == 0)|base.B2i32(gR == 1) != 0 {
		goto iN
	}
	lJ = b2
iO:
	zW = m.G1
	if zW == 0 {
		goto iP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	z6 = m.G1
	if z6 == 1 {
		e = S
		f = bS
		g = ac
		h = b1
		i = bT
		j = d5
		k = s
		l = G
		n = ad
		o = E
		p = H
		q = 25
		goto a
	}
	lQ = lP
	goto iA
iB:
	zv = m.G2
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = zx - 16
	zy = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(zy)))
	zz = *(*int32)(unsafe.Add(a, uint32(eb)))
	zA = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	zC = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = zz
	gO = zC
	gP = zA
	gQ = zB
	goto iC
ak:
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = lO
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 4
	z2 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = lK
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = lM
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = lL
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 16
	lP = 0
	goto aj
iD:
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG - 4
	zH = m.G2
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	gR = zJ
	goto iE
iF:
	if ec != 0 {
		b2 = ec
		goto iK
	}
	zL = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = zL
	goto iG
iH:
	lH = 0
	m.StepsLeft = b - 1
	Fn2311(m, ed, 16826484, lH)
	a = m.M
	b = m.StepsLeft
	zN = m.G1
	if zN == 1 {
		lK = ed
		lL = gO
		lM = gP
		lN = gQ
		lO = lH
		goto ak
	}
	goto iI
iJ:
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	zQ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	zR = Fn7293(m, b2)
	a = m.M
	b = m.StepsLeft
	zS = *(*int32)(unsafe.Add(a, _consts[31]))
	gS = zR
	gT = zS
	gU = zQ
	goto iM
iN:
	m.StepsLeft = b - 1
	zU = Fn5236(m, gU, b2, gS, gT)
	a = m.M
	b = m.StepsLeft
	lI = 1
	zV = m.G1
	if zV == lI {
		lK = b2
		lL = gS
		lM = gT
		lN = gU
		lO = lI
		goto ak
	}
	lJ = zU
	goto iO
iP:
	lP = lJ
	goto aj
cN:
	lR = s + 4
	*(*int32)(unsafe.Add(a, uint32(lR))) = gV
	lS = lR
	goto cO
cQ:
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(s+32))))
	ef = lV & 1
	a3 = lV
	goto cR
cS:
	if ef != 0 {
		he = ef
		ae = ac
		a6 = a3
		eu = b3
		af = ad
		goto F
	}
	gW = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if gW != 0 {
		he = gW
		ae = ac
		a6 = a3
		eu = b3
		af = ad
		goto F
	}
	gX = gW
	goto cT
cU:
	a4 = 0
	Ab = m.G1
	if Ab == 2 {
		goto iQ
	}
	b5 = a4
	lW = a4
	lX = a4
	lY = a4
	lZ = a4
iR:
	Al = m.G1
	if Al == 2 {
		goto iS
	}
	eg = a4
iT:
	As = m.G1
	if As == 0 {
		goto iU
	}
	b6 = lW
	b7 = lX
	eh = lY
	ei = lZ
iV:
	Aw = m.G1
	if b6 != 0 {
		goto iW
	}
	l5 = 1
iX:
	if l5 != 0 {
		goto iY
	}
	b8 = b5
iZ:
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(eg == 1) != 0 {
		goto i0
	}
	b9 = b6
i1:
	AE = m.G1
	if AE == 0 {
		goto i2
	}
	ej = b8
	gZ = b7
i3:
	AF = m.G1
	if base.B2i32(AF == 0)|base.B2i32(eg == 2) != 0 {
		goto i4
	}
	g0 = ej
i5:
	AI = m.G1
	if AI == 0 {
		goto i6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	AT = m.G1
	if AT == 1 {
		e = S
		f = gX
		g = ac
		h = a3
		i = b3
		j = aG
		k = s
		l = G
		n = ad
		o = E
		p = H
		q = 26
		goto a
	}
	aH = g5
	goto cV
iQ:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 20
	Af = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(b4)))
	Ah = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	Aj = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	Ak = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b5 = Ag
	lW = Ak
	lX = Ah
	lY = Ai
	lZ = Aj
	goto iR
v:
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = g4
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + 4
	AP = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = g1
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = ei
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS + 20
	g5 = 0
	goto u
iS:
	Am = m.G2
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(Am))) = Ao - 4
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	eg = Ar
	goto iT
iU:
	l4 = b5 + 13
	m.StepsLeft = b - 1
	At = Fn2670(m, l4)
	a = m.M
	b = m.StepsLeft
	Au = *(*int32)(unsafe.Add(a, _consts[4]))
	Av = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = base.B2i32(At == 0)
	b7 = l4
	eh = Au
	ei = Av
	goto iV
iW:
	l5 = Aw
	goto iX
iY:
	Ax = m.G1
	l6 = 0
	if base.B2i32(Ax == l6)|base.B2i32(eg == l6) != 0 {
		goto i7
	}
	gY = b5
i8:
	AA = m.G1
	if AA == 0 {
		goto i9
	}
	b8 = gY
	goto iZ
i7:
	m.StepsLeft = b - 1
	Ay = Fn2662(m, eh, ei, 5, b7)
	a = m.M
	b = m.StepsLeft
	Az = m.G1
	if Az == 1 {
		g1 = b5
		g2 = b6
		g3 = b7
		g4 = 0
		goto v
	}
	gY = Ay
	goto i8
i9:
	g5 = gY
	goto u
i0:
	m.StepsLeft = b - 1
	AC = Fn2662(m, eh, ei, 8197, 20)
	a = m.M
	b = m.StepsLeft
	l7 = 1
	AD = m.G1
	if AD == l7 {
		g1 = b8
		g2 = b6
		g3 = b7
		g4 = l7
		goto v
	}
	b9 = AC
	goto i1
i2:
	*(*int32)(unsafe.Add(a, uint32(b9+16))) = b8
	ej = b8 + 1
	gZ = b9 + 12
	goto i3
i4:
	l8 = 1
	m.StepsLeft = b - 1
	AG = Fn2766(m, ej, l8)
	a = m.M
	b = m.StepsLeft
	AH = m.G1
	if AH == l8 {
		g1 = ej
		g2 = b9
		g3 = gZ
		g4 = 2
		goto v
	}
	g0 = AG
	goto i5
i6:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	AJ = 0
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(AJ)
	g5 = b9
	goto u
cW:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(aH+4))) = l9
	ek = base.B2i32(S <= l9)
	goto cX
cY:
	if ek != 0 {
		mo = ek
		mp = ac
		mq = a3
		mr = ad
		goto db
	}
	ma = S
	goto cZ
c1:
	AX = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = AX
	el = c + 4124
	goto c2
c3:
	em = 0
	AZ = m.G1
	if AZ == 2 {
		goto ja
	}
	cc = el
	mc = em
	md = em
jb:
	A7 = m.G1
	if A7 == 2 {
		goto jc
	}
	cd = em
jd:
	Be = m.G1
	if Be == 0 {
		goto je
	}
	aI = mc
	mg = em
	ce = md
jf:
	Bg = m.G1
	if Bg == 0 {
		goto jg
	}
jh:
	Bi = m.G1
	mh = 0
	if base.B2i32(Bi == mh)|base.B2i32(cd == mh) != 0 {
		goto ji
	}
	g8 = aI
jj:
	Bl = m.G1
	if Bl == 0 {
		goto jk
	}
jl:
	en = g8
jm:
	Bm = m.G1
	if Bm != 0 {
		goto jn
	}
	cf = ce + 12
jo:
	Bn = m.G1
	if base.B2i32(Bn == 0)|base.B2i32(cd == 1) != 0 {
		goto jp
	}
	eo = en
jq:
	Bq = m.G1
	if Bq == 0 {
		goto jr
	}
	ep = eo
js:
	Bs = m.G1
	if base.B2i32(Bs == 0)|base.B2i32(cd == 2) != 0 {
		goto jt
	}
ju:
	Bu = m.G1
	if Bu == 0 {
		goto jv
	}
	g9 = ep
jw:
	Bv = m.G1
	if Bv == 0 {
		goto jx
	}
	ha = g9
jy:
	Bw = m.G1
	if base.B2i32(Bw == 0)|base.B2i32(cd == 3) != 0 {
		goto jz
	}
jA:
	By = m.G1
	if By == 0 {
		goto jB
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	BI = m.G1
	if BI == 1 {
		e = S
		f = el
		g = g6
		h = cb
		i = aH
		j = aG
		k = s
		l = G
		n = a5
		o = E
		p = H
		q = 27
		goto a
	}
	et = mk
	goto c4
ja:
	A0 = m.G2
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = A2 - 12
	A3 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(A3)))
	A4 = *(*int32)(unsafe.Add(a, uint32(g7)))
	A5 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	A6 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	cc = A4
	mc = A5
	md = A6
	goto jb
i:
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(BA))) = es
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD + 4
	BE = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = eq
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = ce
	BF = m.G2
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BH + 12
	mk = 0
	goto al
jc:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	cd = Bd
	goto jd
je:
	Bf = m.G0
	me = Bf - 16
	m.G0 = me
	mf = *(*int32)(unsafe.Add(a, uint32(cc)))
	aI = mf
	mg = base.B2i32(mf == 0)
	ce = me
	goto jf
jg:
	if mg != 0 {
		goto am
	}
	if aI&3 != 0 {
		goto am
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if Bh&31 == 5 {
		en = aI
		goto jm
	}
am:
	goto jh
ji:
	m.StepsLeft = b - 1
	Bj = Fn4071(m, aI, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	Bk = m.G1
	if Bk == 1 {
		eq = cc
		er = aI
		es = 0
		goto i
	}
	g8 = Bj
	goto jj
jk:
	*(*int32)(unsafe.Add(a, uint32(cc))) = g8
	goto jl
jn:
	cf = cc
	goto jo
jp:
	m.StepsLeft = b - 1
	Bo = Fn5298(m, en, cf)
	a = m.M
	b = m.StepsLeft
	mi = 1
	Bp = m.G1
	if Bp == mi {
		eq = cf
		er = en
		es = mi
		goto i
	}
	eo = Bo
	goto jq
jr:
	if eo != 0 {
		g9 = eo
		goto jw
	}
	mj = *(*int32)(unsafe.Add(a, _consts[0]))
	Br = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if Br != 0 {
		ha = mj
		goto jy
	}
	ep = mj
	goto js
jt:
	m.StepsLeft = b - 1
	Fn2311(m, ep, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	Bt = m.G1
	if Bt == 1 {
		eq = cf
		er = ep
		es = 2
		goto i
	}
	goto ju
jv:
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	m.G0 = ce + 16
	mk = g9
	goto al
jz:
	m.StepsLeft = b - 1
	Fn2311(m, ha, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		eq = cf
		er = ha
		es = 3
		goto i
	}
	goto jA
jB:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	BK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	BL = *(*int32)(unsafe.Add(a, uint32(BK+8)))
	cg = BL + 1
	goto c6
c7:
	m.StepsLeft = b - 1
	BN = Fn5258(m, aH, et, cg)
	a = m.M
	b = m.StepsLeft
	BO = m.G1
	if BO == 1 {
		e = S
		f = et
		g = cg
		h = cb
		i = aH
		j = aG
		k = s
		l = G
		n = a5
		o = E
		p = H
		q = 28
		goto a
	}
	hc = BN
	goto c8
c9:
	ml = a5 + 4
	hd = cb - 1
	if hd != 0 {
		mb = hc
		g6 = cg
		cb = hd
		a5 = ml
		goto c0
	}
	mm = hd
	mn = ml
	goto da
dc:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aH
	ms = s + 32
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(ms))))
	mt = ms
	mu = BR
	goto dd
de:
	ag = he
	goto df
dg:
	if ag != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ev = S<<2 + 8
	goto dh
di:
	ch = 0
	BV = m.G1
	if BV == 2 {
		goto jC
	}
	cj = ev
	mv = ch
	mw = ch
	mx = ch
	my = ch
jD:
	B5 = m.G1
	if B5 == 2 {
		goto jE
	}
	ew = ch
jF:
	Cc = m.G1
	if Cc == 0 {
		goto jG
	}
	ck = mv
	cl = mw
	ex = mx
	ey = my
jH:
	Cg = m.G1
	if ck != 0 {
		goto jI
	}
	mA = 1
jJ:
	if mA != 0 {
		goto jK
	}
	cm = cj
jL:
	Cl = m.G1
	if base.B2i32(Cl == 0)|base.B2i32(ew == 1) != 0 {
		goto jM
	}
	cn = ck
jN:
	Co = m.G1
	if Co == 0 {
		goto jO
	}
	ez = cm
	hg = cl
jP:
	Cp = m.G1
	if base.B2i32(Cp == 0)|base.B2i32(ew == 2) != 0 {
		goto jQ
	}
	hh = ez
jR:
	Cs = m.G1
	if Cs == 0 {
		goto jS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	CD = m.G1
	if CD == 1 {
		e = ev
		f = ag
		g = ae
		h = a6
		i = eu
		j = aG
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 29
		goto a
	}
	L = hm
	goto dj
jC:
	BW = m.G2
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BY - 20
	BZ = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(BZ)))
	B0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	B1 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	B2 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	B3 = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	B4 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	cj = B0
	mv = B4
	mw = B1
	mx = B2
	my = B3
	goto jD
x:
	Cu = m.G2
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = hl
	Cw = m.G2
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cy + 4
	Cz = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(co))) = hi
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = ey
	CA = m.G2
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = CC + 20
	hm = 0
	goto w
jE:
	B6 = m.G2
	B7 = m.G2
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	*(*int32)(unsafe.Add(a, uint32(B6))) = B8 - 4
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	ew = Cb
	goto jF
jG:
	mz = cj + 13
	m.StepsLeft = b - 1
	Cd = Fn2670(m, mz)
	a = m.M
	b = m.StepsLeft
	Ce = *(*int32)(unsafe.Add(a, _consts[4]))
	Cf = *(*int32)(unsafe.Add(a, _consts[9]))
	ck = base.B2i32(Cd == 0)
	cl = mz
	ex = Ce
	ey = Cf
	goto jH
jI:
	mA = Cg
	goto jJ
jK:
	Ch = m.G1
	mB = 0
	if base.B2i32(Ch == mB)|base.B2i32(ew == mB) != 0 {
		goto jT
	}
	hf = cj
jU:
	Ck = m.G1
	if Ck == 0 {
		goto jV
	}
	cm = hf
	goto jL
jT:
	m.StepsLeft = b - 1
	Ci = Fn2662(m, ex, ey, 5, cl)
	a = m.M
	b = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		hi = cj
		hj = ck
		hk = cl
		hl = 0
		goto x
	}
	hf = Ci
	goto jU
jV:
	hm = hf
	goto w
jM:
	m.StepsLeft = b - 1
	Cm = Fn2662(m, ex, ey, 8197, 20)
	a = m.M
	b = m.StepsLeft
	mC = 1
	Cn = m.G1
	if Cn == mC {
		hi = cm
		hj = ck
		hk = cl
		hl = mC
		goto x
	}
	cn = Cm
	goto jN
jO:
	*(*int32)(unsafe.Add(a, uint32(cn+16))) = cm
	ez = cm + 1
	hg = cn + 12
	goto jP
jQ:
	mD = 1
	m.StepsLeft = b - 1
	Cq = Fn2766(m, ez, mD)
	a = m.M
	b = m.StepsLeft
	Cr = m.G1
	if Cr == mD {
		hi = ez
		hj = cn
		hk = hg
		hl = 2
		goto x
	}
	hh = Cq
	goto jR
jS:
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	Ct = 0
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(Ct)
	hm = cn
	goto w
dk:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
	eA = c + 8
	goto dl
dm:
	m.StepsLeft = b - 1
	CG = Fn5258(m, L, eA, 4)
	a = m.M
	b = m.StepsLeft
	CH = m.G1
	if CH == 1 {
		e = eA
		f = ag
		g = ae
		h = a6
		i = L
		j = aG
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 30
		goto a
	}
	mE = CG
	goto dn
do:
	mF = 12
	hn = *(*int32)(unsafe.Add(a, uint32(s+mF)))
	mG = hn + mF
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+1)))
	if CJ&32 != 0 {
		goto jW
	}
	cp = mG
jX:
	CL = *(*int32)(unsafe.Add(a, uint32(hn+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	mH = cp + CL
	eB = base.B2i32(uint32(mH) <= uint32(cp))
	ho = cp
	ap = mH
	goto dp
jW:
	CK = *(*int32)(unsafe.Add(a, uint32(mG)))
	cp = CK
	goto jX
dq:
	mI = CM
	goto dr
ds:
	mJ = eB
	hp = ho
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CN = m.G1
	if CN != 0 {
		goto jZ
	}
	eC = c + 12
j0:
	CO = m.G1
	if base.B2i32(CO == 0)|base.B2i32(d == 31) != 0 {
		goto j1
	}
	mK = eC
j2:
	CR = m.G1
	if CR == 0 {
		goto j3
	}
	mX = mK
	mY = hp
j4:
	mZ = mX
	cs = mY
	goto dt
jZ:
	eC = mJ
	goto j0
j1:
	m.StepsLeft = b - 1
	CP = Fn5258(m, L, eC, 4)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == 1 {
		e = eC
		f = ag
		g = ae
		h = hp
		i = L
		j = ap
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 31
		goto a
	}
	mK = CP
	goto j2
j3:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah&3 == 0 {
		a7 = ah
		goto j
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if CS == 0 {
		goto j5
	}
	eD = ah + 1
	if eD&3 == 0 {
		a7 = eD
		goto j
	}
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if CT == 0 {
		cq = eD
		goto k
	}
	eE = ah + 2
	if eE&3 == 0 {
		a7 = eE
		goto j
	}
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if CU == 0 {
		cq = eE
		goto k
	}
	mL = 3
	eF = ah + mL
	if eF&mL == 0 {
		a7 = eF
		goto j
	}
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if CV == 0 {
		cq = eF
		goto k
	}
	hq = ah + 4
	if hq&3 != 0 {
		cq = hq
		goto k
	}
	a7 = hq
j:
	mM = a7 - 5
	mN = a7 - 4
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = 4
	mP = mM + mO
	hr = mN + mO
	mQ = *(*int32)(unsafe.Add(a, uint32(hr)))
	mR = -2139062144
	if (16843008-mQ|mQ)&mR == mR {
		mM = mP
		mN = hr
		goto j6
	}
	mS = mP
	hs = hr
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = 1
	mU = mS + mT
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if CW != 0 {
		mS = mU
		hs = hs + mT
		goto j7
	}
	cq = mU
k:
	mV = cq - ah
j8:
	cr = mV + ah + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	mW = base.B2i32(uint32(cr) < uint32(ap))
	if uint32(cr) < uint32(ap) {
		mJ = mW
		hp = cr
		goto jY
	}
	mX = mW
	mY = cr
	goto j4
j5:
	mV = 0
	goto j8
du:
	eG = mZ
	goto dv
dw:
	m.StepsLeft = b - 1
	CZ = Fn5258(m, L, eG, 4)
	a = m.M
	b = m.StepsLeft
	C0 = m.G1
	if C0 == 1 {
		e = eG
		f = ag
		g = ae
		h = cs
		i = L
		j = ap
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 32
		goto a
	}
	m0 = CZ
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = L
	ct = c + 4124
	goto dz
dA:
	ht = 0
	C3 = m.G1
	if C3 == 2 {
		goto j9
	}
	eH = ct
	m2 = ht
ka:
	Da = m.G1
	if Da == 2 {
		goto kb
	}
	m3 = ht
kc:
	Dh = m.G1
	if Dh == 0 {
		goto kd
	}
	a8 = m2
	m5 = ht
ke:
	Di = m.G1
	if Di == 0 {
		goto kf
	}
kg:
	Dk = m.G1
	m6 = 0
	if base.B2i32(Dk == m6)|base.B2i32(m3 == m6) != 0 {
		goto kh
	}
	m7 = a8
ki:
	Dn = m.G1
	if Dn == 0 {
		goto kj
	}
an:
	Do = m.G1
	if Do == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Dy = m.G1
	if Dy == 1 {
		e = ct
		f = ag
		g = ae
		h = cs
		i = L
		j = ap
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 33
		goto a
	}
	goto dB
j9:
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 - 8
	C7 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(C7)))
	C8 = *(*int32)(unsafe.Add(a, uint32(m1)))
	C9 = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	eH = C8
	m2 = C9
	goto ka
kk:
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = 0
	Dr = m.G2
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = Dt + 4
	Du = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(Du)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = eH
	*(*int32)(unsafe.Add(a, uint32(m8)+4)) = a8
	Dv = m.G2
	Dw = m.G2
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)))
	*(*int32)(unsafe.Add(a, uint32(Dv))) = Dx + 8
	goto ao
kb:
	Db = m.G2
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Db))) = Dd - 4
	De = m.G2
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	m3 = Dg
	goto kc
kd:
	m4 = *(*int32)(unsafe.Add(a, uint32(eH)))
	a8 = m4
	m5 = base.B2i32(m4 == 0)
	goto ke
kf:
	if m5 != 0 {
		goto ap
	}
	if a8&3 != 0 {
		goto ap
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if Dj&31 == 5 {
		goto an
	}
ap:
	goto kg
kh:
	m.StepsLeft = b - 1
	Dl = Fn4071(m, a8, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	Dm = m.G1
	if Dm == 1 {
		goto kk
	}
	m7 = Dl
	goto ki
kj:
	*(*int32)(unsafe.Add(a, uint32(eH))) = m7
	goto an
dC:
	hu = 0
	DA = m.G1
	if DA == 2 {
		goto kl
	}
	hw = 8
	hx = hu
	m9 = hu
km:
	DI = m.G1
	if DI == 2 {
		goto kn
	}
	na = hu
ko:
	DP = m.G1
	if DP == 0 {
		goto kp
	}
	eI = hw
	hy = m9
kq:
	DR = m.G1
	nb = 0
	if base.B2i32(DR == nb)|base.B2i32(na == nb) != 0 {
		goto kr
	}
	nc = eI
ks:
	DU = m.G1
	if DU == 0 {
		goto kt
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	D4 = m.G1
	if D4 == 1 {
		e = ct
		f = ag
		g = ae
		h = cs
		i = L
		j = ap
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 34
		goto a
	}
	eJ = nd
	goto dD
kl:
	DB = m.G2
	DC = m.G2
	DD = *(*int32)(unsafe.Add(a, uint32(DC)))
	*(*int32)(unsafe.Add(a, uint32(DB))) = DD - 12
	DE = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(DE)))
	DF = *(*int32)(unsafe.Add(a, uint32(hv)))
	DG = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	DH = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	hw = DF
	hx = DG
	m9 = DH
	goto km
ku:
	DV = m.G2
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = 0
	DX = m.G2
	DY = m.G2
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(DX))) = DZ + 4
	D0 = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = eI
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = hy
	D1 = m.G2
	D2 = m.G2
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(D1))) = D3 + 12
	nd = 0
	goto aq
kn:
	DJ = m.G2
	DK = m.G2
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = DL - 4
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	na = DO
	goto ko
kp:
	DQ = *(*int32)(unsafe.Add(a, _consts[4]))
	eI = hw<<12 | 26
	hy = DQ
	goto kq
kr:
	m.StepsLeft = b - 1
	DS = Fn2662(m, hy, hx, eI, 20)
	a = m.M
	b = m.StepsLeft
	DT = m.G1
	if DT == 1 {
		goto ku
	}
	nc = DS
	goto ks
kt:
	nd = nc
	goto aq
dE:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	ne = eK + 12
	D6 = *(*int32)(unsafe.Add(a, uint32(eK+8)))
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+1)))
	if D7&32 != 0 {
		goto kv
	}
	nf = ne
kw:
	hA = nf
	a9 = D6
	hB = eK
	goto dF
kv:
	D8 = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = D8
	goto kw
dG:
	ng = 0
	Ea = m.G1
	if Ea == 2 {
		goto kx
	}
	ba = a9
	ni = ng
ky:
	Eh = m.G1
	if Eh == 2 {
		goto kz
	}
	eL = ng
kA:
	Eo = m.G1
	if Eo != 0 {
		goto kB
	}
	eM = base.B2i32(ba < 0)
kC:
	Ep = m.G1
	if Ep == 0 {
		goto kD
	}
	cu = eM
kE:
	Es = m.G1
	nj = 0
	if base.B2i32(Es == nj)|base.B2i32(eL == nj) != 0 {
		goto kF
	}
	cv = ba
kG:
	Ev = m.G1
	if Ev == 0 {
		goto kH
	}
	hC = cv
	hD = cu
kI:
	Ew = m.G1
	if base.B2i32(Ew == 0)|base.B2i32(eL == 1) != 0 {
		goto kJ
	}
kK:
	Ey = m.G1
	if Ey == 0 {
		goto kL
	}
	nl = hC
	nm = hD
kM:
	Ez = m.G1
	if base.B2i32(Ez == 0)|base.B2i32(eL == 2) != 0 {
		goto kN
	}
kO:
	EB = m.G1
	if EB == 0 {
		goto kP
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	EL = m.G1
	if EL == 1 {
		e = ct
		f = hA
		g = ae
		h = a9
		i = eJ
		j = hB
		k = s
		l = G
		n = af
		o = E
		p = H
		q = 35
		goto a
	}
	hH = no
	goto dH
kx:
	Eb = m.G2
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = Ed - 8
	Ee = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(Ee)))
	Ef = *(*int32)(unsafe.Add(a, uint32(nh)))
	Eg = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	ba = Ef
	ni = Eg
	goto ky
y:
	EC = m.G2
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = hG
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG + 4
	EH = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = hE
	*(*int32)(unsafe.Add(a, uint32(nn)+4)) = hF
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 8
	no = 0
	goto ar
kz:
	Ei = m.G2
	Ej = m.G2
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	*(*int32)(unsafe.Add(a, uint32(Ei))) = Ek - 4
	El = m.G2
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	eL = En
	goto kA
kB:
	eM = ni
	goto kC
kD:
	if eM != 0 {
		hC = ba
		hD = eM
		goto kI
	}
	Eq = *(*int32)(unsafe.Add(a, _consts[33]))
	Er = *(*int32)(unsafe.Add(a, uint32(Eq+552)))
	cu = Er
	goto kE
kF:
	m.StepsLeft = b - 1
	Et = Fn2652(m, cu, ba)
	a = m.M
	b = m.StepsLeft
	Eu = m.G1
	if Eu == 1 {
		hE = ba
		hF = cu
		hG = 0
		goto y
	}
	cv = Et
	goto kG
kH:
	if cv == 0 {
		nl = cv
		nm = cu
		goto kM
	}
	no = cv
	goto ar
kJ:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	nk = 1
	Ex = m.G1
	if Ex == nk {
		hE = hC
		hF = hD
		hG = nk
		goto y
	}
	goto kK
kL:
	base.Wasm_trap_unreachable()
	for {
	}
kN:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	EA = m.G1
	if EA == 1 {
		hE = nl
		hF = nm
		hG = 2
		goto y
	}
	goto kO
kP:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	if a9 == 0 {
		goto as
	}
	if a9 == 0 {
		goto as
	}
	base.MemoryCopy(m, hH, hA, a9)
as:
	np = 8
	*(*int32)(unsafe.Add(a, uint32(eJ+np))) = hH
	*(*int32)(unsafe.Add(a, uint32(s+np))) = eJ
	goto G
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 4120
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if hI != 0 {
		goto kQ
	}
kR:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 4
	m.G0 = c + 4128
	goto dK
kQ:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(hI+16))) = nq
	nr = hI + 8
	EO = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nq
	m.StepsLeft = b - 1
	Fn2673(m, EO)
	a = m.M
	b = m.StepsLeft
	goto kR
}
func Fn4588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, kN, kO, kP, kQ, kR, aM, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, k2, k3, R, gf, bh, aN, aO, aP, aQ, ea, gg, gh, eb, bC, k4 int32
	var k5, k6, k7, k8, k9, la, aU, lb, lc, ec, gi, ld, le, gj, gk, lf int32
	var S, bm, bD, ck, lg, gl, ed, lh, li, lj, lk, ll, cl, lm, ln, lo int32
	var lp, bi, aR, bb, gm, lq, lr, ls, lt, lu, lv, lw, bE, lx, gn, gp int32
	var bF, ly, ee, bG, lz, gq, gr, lA, lB, bH, lC, lD, bI, bJ, lE, gs int32
	var lF, gt, lG, cm, lH, cn, lI, gu, lJ, lK, ef, lL, gv, gw, eg, gx int32
	var lM, gy, gz, gA, gB, lN, lO, eh, lP, lQ, lR, co, cp, cq, cr, cs int32
	var lS, lT, lU, lV, lW, lX, ct, lY, lZ, l7, ei, l8, U, l9, gC, ma int32
	var mb, ej, gD, cu, ek, mc, el, md, me, mf, mg, mh, gE, mi, mj, em int32
	var en, mk, ml, mm, mn, mo, mp, mq, eo, mr, gF, ms, mt, aT, mu, gG int32
	var mv, mw, mx, gH, my, gI, mz, gJ, gK, gL, mA, mB, mC, mD, mE, mF int32
	var gM, mG, mH, mI, gN, gO, mJ, cv, mK, cw, mL, gP, cx, gQ, bK, mM int32
	var mN, cy, mO, bL, mP, mQ, mR, mS, mT, bn, mU, mV, mW, mX, mY, mZ int32
	var cz, aV, ep, gR, bM, bN, m0, m1, m2, m3, m4, m5, m6, bo, m7, m8 int32
	var m9, gS, eq, gT, gU, cA, na, gV, nb, gW, nc, cB, aW, bc, nd, gX int32
	var gY, ne, nf, cC, ng, gZ, nh, g0, g1, ni, g2, nj, er, cD, bp, bO int32
	var nk, es, nl, nm, et, nn, cE, no, np, cF, nq, nr, ns, g3, g4, nt int32
	var g5, eu, ev, ew, ex, nu, nv, cG, nw, nx, ny, g6, g7, g8, g9, ha int32
	var nz, nA, ey, nB, nC, nD, bP, bQ, bR, bS, bT, bU, nE, nF, nG, nH int32
	var nI, nJ, bq, nK, nL, nM, hb, nN, ez, nO, hc, eA, hd, he, hf, hg int32
	var hh, nP, eB, hi, eC, hj, hk, nQ, eD, eE, hl, nR, hm, hn, nS, ho int32
	var eF, cH, bd, eG, be, aX, nT, hp, nU, nV, nW, nX, nY, hq, nZ, n0 int32
	var br, hr, n1, n2, n3, n4, n5, n6, n7, cI, n8, cJ, n9, oa, ob, bV int32
	var oc, hs, od, oe, bW, of, eH, eI, og, ht, oh, oi, hu, hv, oj, ok int32
	var ol, eJ, eK, eL, om, on, oo, op, oq, or, hw, os, ot, ou, hx, ov int32
	var aL, ow, ox, oy, oz, oA, oB, oC, hy, oD, oE, T, hz, oF, oG, eM int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, hA, oP, hB, oQ, eN, oR, hC, oS int32
	var oT, oU, oV, oW, oX, oY, hD, oZ, o0, o1, hE, o2, eO, o3, cK, o4 int32
	var o5, bX, o6, bs, o7, o8, o9, pa, pb, cL, pc, pd, pe, pf, bY, hF int32
	var hG, hH, pg, ph, pi, pj, pk, pl, pm, hI, pn, po, hJ, hK, pp, eP int32
	var eQ, pq, hL, hM, hN, hO, pr, ps, eR, hP, eS, eT, eU, hQ, hR, eV int32
	var pt, hS, pu, pv, pw, px, py, pz, pA, pB, cM, pC, pD, pE, hT, pF int32
	var bZ, pG, hU, hV, hW, b0, hX, eW, hY, hZ, eX, h0, eY, pH, pI, pJ int32
	var pK, pL, pM, eZ, pN, pO, pP, b1, h1, h2, pQ, pR, pS, pT, pU, pV int32
	var pW, h3, pX, pY, h4, pZ, e0, e1, p0, h5, h6, p1, p2, p3, p4, p5 int32
	var cN, p6, p7, p8, p9, e2, e3, e4, h7, qa, qb, qc, qd, qe, qf, qg int32
	var h8, qh, qi, b2, e5, e6, qj, h9, e7, qk, ql, qm, qn, qo, qp, qq int32
	var qr, qs, cO, qt, qu, qv, qw, qx, b3, ia, ib, qy, qz, ic, id, qA int32
	var qB, qC, qD, qE, qF, qG, e8, qH, qI, qJ, ie, qK, e9, qL, qM, qN int32
	var qO, qP, qQ, qR, qS, fa, qT, qU, qV, qW, qX, qY, qZ, ig, q0, ih int32
	var q1, fb, q2, ii, q3, q4, q5, q6, q7, q8, q9, ij, ra, rb, rc, rd int32
	var re, rf, rg, b4, cP, rh, ik, cQ, ri, bt, rj, rk, rl, rm, rn, d int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, cR, fc, il, im, cS int32
	var in, io, fd, fe, ip, ff, iq, ir, is, it, fg, fh, fi, fj, iu, fk int32
	var fl, fm, fn, fo, fp, fq, rP, rQ, rR, rS, rT, rU, rV, fr, rW, rX int32
	var iv, iw, ix, iy, rY, iz, iA, iB, iC, iD, rZ, r0, iE, iF, iG, iH int32
	var fs, cT, cU, aJ, ft, fu, fv, fw, fx, fy, fz, fA, r1, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, r, s, t, u, v int32
	var w, x, b5, iW, cV, h, bu, N, c, e, y, z, A, B, C, i int32
	var D, j, k, E, l, Q, n, o, p, q, O, F, G, H, I, J int32
	var K, L, P, r2, r3, b6, iX, r4, iY, r5, r6, bf, r7, iZ, r8, cW int32
	var b7, r9, i0, fB, fC, sa, sb, i1, sc, bv, sd, i2, i3, cX, cY, se int32
	var sf, sg, fD, sh, bw, fE, bj, bk, si, sj, b8, i4, sk, sl, sm, cZ int32
	var sn, i5, so, c0, b9, sp, i6, fF, fG, sq, sr, ss, bx, st, i7, i8 int32
	var c1, c2, su, c3, sv, sw, sx, fH, sy, c4, fI, c5, aK, sz, sA, c6 int32
	var sB, i9, sC, sD, sE, sF, sG, c7, sH, sI, sJ, sK, fJ, fK, c8, ja int32
	var sL, sM, sN, sO, sP, sQ, sR, jb, sS, sT, ca, fL, fM, sU, jc, fN int32
	var sV, sW, jd, sX, sY, sZ, s0, s1, s2, s3, c9, s4, s5, s6, je, s7 int32
	var jf, jg, jh, ji, fO, jj, fP, s8, s9, da, ta, jk, db, jl, fQ, tb int32
	var fR, fS, jm, dc, dd, tc, jn, td, te, fT, jo, jp, tf, tg, th, jq int32
	var de, df, fU, ti, tj, jr, js, fV, dg, cb, tk, dh, tl, tm, tn, to int32
	var fW, di, tp, fX, tq, tr, jt, ju, jv, jw, jx, fY, fZ, f0, f1, dj int32
	var f2, dk, ts, tt, tu, jy, jz, jA, dl, dm, cc, tv, cd, by, jB, jC int32
	var tw, f3, jD, jE, dn, do, dp, tx, ty, tz, bl, bz, bg, tA, tB, tC int32
	var tD, tE, tF, dq, tG, tH, tI, dr, tJ, bA, jF, tK, f4, jG, jH, tL int32
	var tM, ds, tN, tO, tP, jI, dt, du, dv, f5, tQ, dw, tR, tS, tT, jJ int32
	var tU, tV, jK, ce, dx, cf, dy, tW, tX, tY, tZ, f6, t0, dz, dA, dB int32
	var dC, dD, dE, dF, dG, f7, f8, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, cg, dR, dS, dT, ch, dU, dV, dW, dX, dY, ci, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, t1, t2, t3, jL, d7, f9, d8, jM, jN, jO, jP, jQ int32
	var jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, t4, t5, ga, t6, t7, t8, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, t9, ua, ub, uc, ud, ue, f, uf, ug, uh, kt, gb int32
	var ku, kv, kw, kx, ky, kz, gc, kA, kB, kC, kD, ui, bB, kE, kF, uj int32
	var uk, d9, kG, kH, cj, kI, gd, kJ, kK, ge, kL, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, ul, um, un, uo, up, uq, aS, ur int32
	var us, ut int32
	var uu, kM, uv, uw int64
	_ = qk
	g = 0
	kN = m.G1
	if kN == 2 {
		goto F
	}
	R = l0
	gf = l1
	bh = l2
	aN = l3
	aO = l4
	aP = l5
	aQ = l6
	ea = g
	gg = g
	gh = g
	eb = g
	bC = g
G:
	k4 = m.G1
	if k4 == 2 {
		goto H
	}
	aU = g
I:
	lb = m.G1
	if lb == 0 {
		goto J
	}
	S = gf
	bm = bh
	bD = gg
	ck = gh
K:
	lg = m.G1
	gl = 0
	if base.B2i32(lg == gl)|base.B2i32(aU == gl) != 0 {
		goto L
	}
	U = ck
M:
	l9 = m.G1
	if l9 == 0 {
		goto N
	}
	cu = ea
	ek = eb
O:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(aU == 1) != 0 {
		goto P
	}
	cv = ek
Q:
	mK = m.G1
	if mK == 0 {
		goto R
	}
	cw = cu
S:
	mL = m.G1
	if cw != 0 {
		goto T
	}
	gP = 1
U:
	if gP != 0 {
		goto V
	}
	hf = bm
	hg = cw
	hh = bD
W:
	nP = m.G1
	if nP == 0 {
		goto X
	}
	cH = hf
	bd = hg
	eG = hh
	be = cv
	aX = bC
Y:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(aU == 3) != 0 {
		goto Z
	}
	aL = eG
aa:
	ow = m.G1
	if ow == 0 {
		goto ab
	}
ac:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(aU == 4) != 0 {
		goto ad
	}
	eO = cH
ae:
	o3 = m.G1
	if o3 != 0 {
		goto af
	}
	cK = base.B2i32(eO == 0)
ag:
	o4 = m.G1
	if o4 == 0 {
		goto ah
	}
	bX = cK
ai:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(aU == 5) != 0 {
		goto aj
	}
	bZ = S
ak:
	pG = m.G1
	if pG == 0 {
		goto al
	}
	eY = bX
am:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(aU == 6) != 0 {
		goto an
	}
	e9 = eY
ao:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(aU == 7) != 0 {
		goto ap
	}
aq:
	rg = m.G1
	if rg == 0 {
		goto ar
	}
	b4 = bZ
	cP = e9
as:
	rh = m.G1
	if rh == 0 {
		goto at
	}
	cQ = aL
au:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(aU == 8) != 0 {
		goto av
	}
	bB = b4
	kE = cP
	kF = cQ
aw:
	uj = m.G1
	if uj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 48
	kR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(aM)))
	kT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	kY = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	k1 = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	k2 = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	k3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	R = kS
	gf = k3
	bh = kT
	aN = kU
	aO = kV
	aP = kW
	aQ = kX
	ea = kY
	gg = kZ
	gh = k0
	eb = k1
	bC = k2
	goto G
b:
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(um))) = ba
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 4
	uq = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aY
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(aS)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(aS)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(aS)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(aS)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(aS)+44)) = a9
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 48
	m.StepsLeft = b
	return 0
H:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	aU = la
	goto I
J:
	lc = m.G0
	ec = lc - 32
	m.G0 = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+28)) = bh
	gi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gi&8192 != 0 {
		goto ay
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	le = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	gj = ld
	gk = le
az:
	lf = *(*int32)(unsafe.Add(a, _consts[34]))
	S = ec
	bm = gk
	bD = gj
	ck = lf
	goto K
ay:
	gj = bh + 8
	gk = int32(uint32(gi)>>15) & 127
	goto az
L:
	ed = 0
	lh = m.G1
	if lh == 2 {
		goto aA
	}
	bi = ck
	aR = 24
	bb = 17929920
	gm = ed
aB:
	lq = m.G1
	if lq == 2 {
		goto aC
	}
	bE = ed
aD:
	lx = m.G1
	if lx == 0 {
		goto aE
	}
	gp = ed
	bF = gm
aF:
	ly = m.G1
	if ly == 0 {
		goto aG
	}
	bG = bF
aH:
	lz = m.G1
	gq = 0
	if base.B2i32(lz == gq)|base.B2i32(bE == gq) != 0 {
		goto aI
	}
	bH = bb
aJ:
	lC = m.G1
	if lC == 0 {
		goto aK
	}
	bI = bH
	bJ = bG
m:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(bE == 1) != 0 {
		goto aL
	}
	cm = bI
aM:
	lH = m.G1
	if lH != 0 {
		goto aN
	}
	cn = cm + 16
aO:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(bE == 2) != 0 {
		goto aP
	}
	ef = aR
aQ:
	lL = m.G1
	if lL == 0 {
		goto aR
	}
aS:
	gv = cn
	gw = ef
	eg = cm
	gx = bJ
aT:
	lM = m.G1
	if lM == 0 {
		goto aU
	}
	gy = gv
	gz = gw
	gA = eg
	gB = gx
aV:
	lN = m.G1
	if lN == 0 {
		goto aW
	}
	eh = gy
aX:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(bE == 3) != 0 {
		goto aY
	}
aZ:
	lR = m.G1
	if lR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l8 = m.G1
	if l8 == 1 {
		aY = R
		aZ = S
		a0 = bm
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = ea
		a6 = bD
		a7 = ck
		a8 = eb
		a9 = bC
		ba = 0
		goto b
	}
	U = ei
	goto M
aA:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 16
	ll = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ln = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	bi = lm
	aR = ln
	bb = lo
	gm = lp
	goto aB
e:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = cs
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = co
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = cr
	lY = m.G2
	lZ = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l7 + 16
	ei = 0
	goto f
aC:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	bE = lw
	goto aD
aE:
	gn = *(*int32)(unsafe.Add(a, uint32(bb+32)))
	gp = base.B2i32(gn&2 == 0)
	bF = gn
	goto aF
aG:
	if gp != 0 {
		bI = bb
		bJ = bF
		goto m
	}
	if bF&1 == 0 {
		gy = bi
		gz = aR
		gA = bb
		gB = bF
		goto aV
	}
	ee = aR + 16
	if 320 < uint32(ee) {
		bI = bb
		bJ = ee
		goto m
	}
	bG = ee
	goto aH
aI:
	gr = 0
	m.StepsLeft = b - 1
	lA = Fn2668(m, bi, 2, gr, bb, bG)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		co = bi
		cp = aR
		cq = bb
		cr = bG
		cs = gr
		goto e
	}
	bH = lA
	goto aJ
aK:
	lD = base.B2i32(aR == 0)
	if aR == 0 {
		gv = lD
		gw = aR
		eg = bH
		gx = bG
		goto aT
	}
	base.MemoryFill(m, bH+16, int32(0), aR)
	ei = bH
	goto f
aL:
	gs = 0
	m.StepsLeft = b - 1
	lF = Fn2668(m, bi, gs, gs, bI, 20)
	a = m.M
	b = m.StepsLeft
	gt = 1
	lG = m.G1
	if lG == gt {
		co = bi
		cp = aR
		cq = bI
		cr = bJ
		cs = gt
		goto e
	}
	cm = lF
	goto aM
aN:
	cn = bi
	goto aO
aP:
	gu = 1
	m.StepsLeft = b - 1
	lJ = Fn2663(m, gu, aR)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == gu {
		co = cn
		cp = aR
		cq = cm
		cr = bJ
		cs = 2
		goto e
	}
	ef = lJ
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(cn))) = ef
	goto aS
aU:
	ei = eg
	goto f
aW:
	lO = *(*int32)(unsafe.Add(a, _consts[3]))
	eh = lO
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2311(m, eh, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		co = eh
		cp = gz
		cq = gA
		cr = gB
		cs = 3
		goto e
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gC = U + 16
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(U+12))))
	if ma&2 == 0 {
		goto a1
	}
	ej = gC
a2:
	gD = ej + 4
	*(*int32)(unsafe.Add(a, uint32(gD))) = 6
	cu = ej + 20
	ek = gD
	goto O
a1:
	mb = *(*int32)(unsafe.Add(a, uint32(gC)))
	ej = mb
	goto a2
P:
	el = 0
	md = m.G1
	if md == 2 {
		goto a3
	}
	em = el
	en = el
a4:
	mk = m.G1
	if mk == 2 {
		goto a5
	}
	eo = el
a6:
	mr = m.G1
	gF = 0
	if base.B2i32(mr == gF)|base.B2i32(eo == gF) != 0 {
		goto a7
	}
	aT = em
a8:
	mu = m.G1
	if mu == 0 {
		goto a9
	}
ba:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(eo == 1) != 0 {
		goto bb
	}
	gI = en
bc:
	mz = m.G1
	if mz == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gO = 1
	mJ = m.G1
	if mJ == gO {
		aY = R
		aZ = S
		a0 = bm
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = cu
		a6 = bD
		a7 = U
		a8 = ek
		a9 = bC
		ba = gO
		goto b
	}
	cv = gN
	goto Q
a3:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 8
	mh = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(gE)))
	mj = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	em = mi
	en = mj
	goto a4
o:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = gL
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gK
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = en
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 8
	gN = 0
	goto n
a5:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	eo = mq
	goto a6
a7:
	m.StepsLeft = b - 1
	ms = Fn2731(m, 32)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		gK = em
		gL = 0
		goto o
	}
	aT = ms
	goto a8
a9:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = gG
	*(*uint8)(unsafe.Add(a, uint32(aT)+2)) = uint8(gG)
	mv = 770
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(mv)
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 17935616
	goto ba
bb:
	m.StepsLeft = b - 1
	mx = Fn2731(m, 48)
	a = m.M
	b = m.StepsLeft
	gH = 1
	my = m.G1
	if my == gH {
		gK = aT
		gL = gH
		goto o
	}
	gI = mx
	goto bc
bd:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(aT)+28)) = gI
	*(*int64)(unsafe.Add(a, uint32(aT)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = gJ
	gN = aT
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	cw = base.B2i32(bm <= 0)
	goto S
T:
	gP = mL
	goto U
V:
	cx = bm
	gQ = cw
	bK = bD
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = m.G1
	if mM == 0 {
		goto bf
	}
	cy = gQ
bg:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(aU == 2) != 0 {
		goto bh
	}
	ez = cy
bi:
	nO = m.G1
	if nO == 0 {
		goto bj
	}
	hd = cx
	he = bK
bk:
	hf = hd
	hg = ez
	hh = he
	goto W
bf:
	mN = *(*int32)(unsafe.Add(a, uint32(bK)))
	cy = mN
	goto bg
bh:
	bL = 0
	mP = m.G1
	if mP == 2 {
		goto bl
	}
	cz = U
	aV = cy
	ep = bL
	gR = bL
	bM = bL
	bN = bL
bm:
	m0 = m.G1
	if m0 == 2 {
		goto bn
	}
	bo = bL
bo:
	m7 = m.G1
	if m7 == 0 {
		goto bp
	}
	cA = gR
bq:
	na = m.G1
	if na == 0 {
		goto br
	}
	cB = cz
	aW = ep
	bc = cA
bs:
	nd = m.G1
	gX = 0
	if base.B2i32(nd == gX)|base.B2i32(bo == gX) != 0 {
		goto bt
	}
	cC = cB
bu:
	ng = m.G1
	if ng == 0 {
		goto bv
	}
	cD = cC
	bp = bM
	bO = bN
bw:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(bo == 1) != 0 {
		goto bx
	}
	et = cD
by:
	nn = m.G1
	if nn != 0 {
		goto bz
	}
	cE = base.B2i32(et == 0)
bA:
	no = m.G1
	if no == 0 {
		goto bB
	}
	cF = cE
bC:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(bo == 2) != 0 {
		goto bD
	}
	g3 = cF
bE:
	g4 = g3
bF:
	nt = m.G1
	if nt == 0 {
		hb = aV
		goto p
	}
	g5 = g4
	eu = aW
	ev = bc
	ew = bp
	ex = bO
bG:
	nu = m.G1
	if nu == 0 {
		goto bH
	}
	cG = g5
bI:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(bo == 3) != 0 {
		goto bJ
	}
bK:
	ny = m.G1
	if ny == 0 {
		goto bL
	}
	g6 = cG
	g7 = eu
	g8 = ev
	g9 = ew
	ha = ex
bM:
	nz = m.G1
	if nz == 0 {
		goto bN
	}
	ey = g6
bO:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(bo == 4) != 0 {
		goto bP
	}
bQ:
	nD = m.G1
	if nD == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	nN = m.G1
	if nN == 1 {
		aY = R
		aZ = S
		a0 = cx
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = cy
		a6 = bK
		a7 = U
		a8 = cv
		a9 = bC
		ba = 2
		goto b
	}
	ez = hb
	goto bi
bl:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 24
	mT = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(bn)))
	mV = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	mX = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	mY = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	cz = mU
	aV = mZ
	ep = mX
	gR = mV
	bM = mY
	bN = mW
	goto bm
c:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = bU
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bP
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = bS
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 24
	hb = 0
	goto p
bn:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	bo = m6
	goto bo
bp:
	if aV == 0 {
		goto d
	}
	if aV&3 != 0 {
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if m8&31 != 12 {
		goto d
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	if 2 < uint32(m9-1) {
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if gS == 0 {
		goto d
	}
	eq = gS
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eq == 17929416 {
		goto bT
	}
	gT = *(*int32)(unsafe.Add(a, uint32(eq+24)))
	if gT != 0 {
		eq = gT
		goto bS
	}
d:
	gU = 0
bU:
	cA = base.B2i32(gU == 0)
	goto bq
bT:
	gU = 1
	goto bU
br:
	if cA != 0 {
		g5 = cz
		eu = ep
		ev = cA
		ew = bM
		ex = bN
		goto bG
	}
	gV = 16
	nb = *(*int32)(unsafe.Add(a, uint32(aV+gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(cz+gV)))
	nc = *(*int32)(unsafe.Add(a, uint32(gW+20)))
	cB = nc
	aW = nb
	bc = gW
	goto bs
bt:
	gY = 0
	m.StepsLeft = b - 1
	ne = Fn5182(m, cB, aW, gY)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		bP = cB
		bQ = aW
		bR = bc
		bS = bM
		bT = bN
		bU = gY
		goto c
	}
	cC = ne
	goto bu
bv:
	if cC != 0 {
		g6 = cC
		g7 = aW
		g8 = bc
		g9 = bM
		ha = bN
		goto bM
	}
	m.StepsLeft = b - 1
	gZ = Fn7300(m, 2)
	a = m.M
	b = m.StepsLeft
	nh = 0
	*(*uint16)(unsafe.Add(a, uint32(gZ))) = uint16(nh)
	g0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if g0 != 0 {
		er = g0
		goto q
	}
	g1 = 0
	ni = *(*int32)(unsafe.Add(a, _consts[4]))
	g2 = *(*int32)(unsafe.Add(a, uint32(ni+28)))
	if g2 == g1 {
		er = g1
		goto q
	}
	nj = *(*int32)(unsafe.Add(a, uint32(g2+12)))
	er = nj
q:
	cD = er
	bp = gZ
	bO = bc + 4
	goto bw
bx:
	es = 1
	m.StepsLeft = b - 1
	nl = Fn4551(m, cD, aW, bO, 0, bp, es)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == es {
		bP = cD
		bQ = aW
		bR = bc
		bS = bp
		bT = bO
		bU = es
		goto c
	}
	et = nl
	goto by
bz:
	cE = et
	goto bA
bB:
	if cE != 0 {
		g4 = cE
		goto bF
	}
	np = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cF = np
	goto bC
bD:
	m.StepsLeft = b - 1
	nr = Fn5185(m, cF, aW, bp)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		bP = cF
		bQ = aW
		bR = bc
		bS = bp
		bT = bO
		bU = 2
		goto c
	}
	g3 = nr
	goto bE
bH:
	nv = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = nv
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2311(m, cG, 16792731, 0)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		bP = cG
		bQ = eu
		bR = ev
		bS = ew
		bT = ex
		bU = 3
		goto c
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = nA
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2311(m, ey, 16871435, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		bP = ey
		bQ = g7
		bR = g8
		bS = g9
		bT = ha
		bU = 4
		goto c
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	hc = bK + 4
	eA = cx - 1
	if eA != 0 {
		cx = eA
		gQ = ez
		bK = hc
		goto be
	}
	hd = eA
	he = hc
	goto bk
X:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = 10
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = eB
	hi = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = hi
	eC = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if eC == eB {
		goto bV
	}
	hk = *(*int32)(unsafe.Add(a, uint32(eC+16)))
	nQ = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	eD = hk + 32
	eE = hk
	hl = nQ
bW:
	nR = *(*int32)(unsafe.Add(a, uint32(eD)))
	hm = base.B2i32(hl != nR)
	if hm == 0 {
		goto bX
	}
	ho = hm
	eF = eB
bY:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = eF
	cH = ho
	bd = eD
	eG = eF
	be = eE
	aX = hi
	goto Y
bV:
	hj = 0
	eD = 32
	eE = hj
	hl = hj
	goto bW
bX:
	hn = eE + 36
	nS = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = hn
	eF = nS
	goto bY
Z:
	hp = 0
	nU = m.G1
	if nU == 2 {
		goto bZ
	}
	br = 24600
	hr = hp
b0:
	n1 = m.G1
	if n1 == 2 {
		goto b1
	}
	cI = hp
b2:
	n8 = m.G1
	if n8 != 0 {
		goto b3
	}
	cJ = base.B2i32(br < 0)
b4:
	n9 = m.G1
	if n9 == 0 {
		goto b5
	}
	bV = cJ
b6:
	oc = m.G1
	hs = 0
	if base.B2i32(oc == hs)|base.B2i32(cI == hs) != 0 {
		goto b7
	}
	bW = br
b8:
	of = m.G1
	if of == 0 {
		goto b9
	}
	eH = bW
	eI = bV
ca:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(cI == 1) != 0 {
		goto cb
	}
cc:
	oi = m.G1
	if oi == 0 {
		goto cd
	}
	hu = eH
	hv = eI
ce:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(cI == 2) != 0 {
		goto cf
	}
cg:
	ol = m.G1
	if ol == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ov = m.G1
	if ov == 1 {
		aY = R
		aZ = S
		a0 = cH
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = bd
		a6 = eG
		a7 = U
		a8 = be
		a9 = aX
		ba = 3
		goto b
	}
	aL = hx
	goto aa
bZ:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 8
	nY = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	n0 = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	br = nZ
	hr = n0
	goto b0
g:
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(on))) = eL
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 4
	or = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = eJ
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = eK
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 8
	hx = 0
	goto r
b1:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	cI = n7
	goto b2
b3:
	cJ = hr
	goto b4
b5:
	if cJ != 0 {
		eH = br
		eI = cJ
		goto ca
	}
	oa = *(*int32)(unsafe.Add(a, _consts[33]))
	ob = *(*int32)(unsafe.Add(a, uint32(oa+552)))
	bV = ob
	goto b6
b7:
	m.StepsLeft = b - 1
	od = Fn2652(m, bV, br)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		eJ = br
		eK = bV
		eL = 0
		goto g
	}
	bW = od
	goto b8
b9:
	if bW == 0 {
		hu = bW
		hv = bV
		goto ce
	}
	hx = bW
	goto r
cb:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	ht = 1
	oh = m.G1
	if oh == ht {
		eJ = eH
		eK = eI
		eL = ht
		goto g
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		eJ = hu
		eK = hv
		eL = 2
		goto g
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[35]))) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aL
	goto ac
ad:
	oy = m.G1
	if oy == 2 {
		goto ci
	}
	T = aL
	hz = 0
cj:
	oF = m.G0
	oG = m.G1
	if oG != 0 {
		goto ck
	}
	eM = oF
cl:
	oH = m.G1
	oI = m.G1
	if oI == 2 {
		goto cm
	}
	hA = 0
cn:
	if base.B2i32(oH == 0)|base.B2i32(hA == 0) != 0 {
		goto co
	}
	hC = T
cp:
	oS = m.G1
	if oS == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o2 = m.G1
	if o2 == 1 {
		aY = R
		aZ = S
		a0 = cH
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = bd
		a6 = aL
		a7 = U
		a8 = be
		a9 = aX
		ba = 4
		goto b
	}
	eO = hE
	goto ae
cr:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = T
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = eM
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 8
	hE = 0
	goto s
ci:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 8
	oC = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(hy)))
	oE = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	T = oD
	hz = oE
	goto cj
ck:
	eM = hz
	goto cl
cm:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	hA = oO
	goto cn
co:
	oP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	switch oP {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	case 3:
		goto cu
	}
	m.StepsLeft = b - 1
	Fn7188(m, 16931617, 16875697, 108, 16831790)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	oR = m.G1
	if oR == 1 {
		goto cr
	}
	hC = eN
	goto cp
cs:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = T
	*(*int32)(unsafe.Add(a, uint32(T+4))) = T + 24584
	*(*int32)(unsafe.Add(a, uint32(T))) = T + 8
	*(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[39])) = T
	m.StepsLeft = b - 1
	Fn7319(m, T)
	a = m.M
	b = m.StepsLeft
	eN = -1
	goto h
cu:
	m.StepsLeft = b - 1
	Fn7320(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35]))) = 2
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	eN = oQ
	goto h
ct:
	m.StepsLeft = b - 1
	Fn7320(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35]))) = 2
	hB = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = hB
	eN = hB
	goto h
cq:
	m.G0 = eM
	hE = hC
	goto s
af:
	cK = eO
	goto ag
ah:
	if cK != 0 {
		b4 = S
		cP = cK
		goto as
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	bX = o5
	goto ai
aj:
	bs = 0
	o7 = m.G1
	if o7 == 2 {
		goto cv
	}
	bY = bX
	hF = bs
	hG = bs
	hH = bs
cw:
	pg = m.G1
	if pg == 2 {
		goto cx
	}
	hI = bs
cy:
	pn = m.G1
	po = m.G1
	if po != 0 {
		goto cz
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	hK = hJ + 16
	pp = *(*int32)(unsafe.Add(a, uint32(hK)))
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(hK))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if eQ == eP {
		goto cA
	}
	pq = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	hL = *(*int32)(unsafe.Add(a, uint32(eQ+16)))
	hM = hL
	hN = pq
	hO = hL + 32
cB:
	pr = *(*int32)(unsafe.Add(a, uint32(hO)))
	if pr == hN {
		goto cC
	}
	eR = eP
cD:
	hP = *(*int32)(unsafe.Add(a, uint32(hJ+20)))
	eS = hP
	eT = pp
	eU = eR
	hQ = base.B2i32(eR == hP)
cE:
	if hQ != 0 {
		goto cF
	}
	hR = 1
cG:
	eV = 0
	pt = m.G1
	if base.B2i32(pt == eV)|base.B2i32(hI == eV) != 0 {
		goto cH
	}
	hS = eV
cI:
	if hS != 0 {
		goto cJ
	}
cK:
	pv = m.G1
	if pv == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pF = m.G1
	if pF == 1 {
		aY = R
		aZ = S
		a0 = bX
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = bd
		a6 = aL
		a7 = U
		a8 = be
		a9 = aX
		ba = 5
		goto b
	}
	bZ = hT
	goto ak
cv:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 16
	pb = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(cL)))
	pd = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bY = pc
	hF = pd
	hG = pf
	hH = pe
	goto cw
cM:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = 0
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bY
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eT
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 16
	hT = 0
	goto t
cx:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	hI = pm
	goto cy
cz:
	eS = hF
	eT = hG
	eU = hH
	hQ = bs
	goto cE
cA:
	hM = 0
	hN = bs
	hO = 32
	goto cB
cC:
	ps = *(*int32)(unsafe.Add(a, uint32(hM+36)))
	eR = ps
	goto cD
cF:
	hR = pn
	goto cG
cH:
	hS = hR
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn6592(m, bY, eS, eU)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		goto cM
	}
	goto cK
cL:
	hT = eT
	goto t
al:
	hU = bX + 12
	*(*int32)(unsafe.Add(a, uint32(hU))) = aX
	if aL == 0 {
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, _consts[33]))
	if hV != 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	Fn7301(m, aL)
	a = m.M
	b = m.StepsLeft
i:
	eY = hU
	goto am
cN:
	hW = *(*int32)(unsafe.Add(a, uint32(hV+552)))
	m.StepsLeft = b - 1
	b0 = Fn7305(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, aL)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto i
	}
	hX = hW + 4
	eW = *(*int32)(unsafe.Add(a, uint32(hX)))
	if uint32(eW) < uint32(b0) {
		goto cO
	}
	hY = b0
cP:
	*(*int32)(unsafe.Add(a, uint32(hX))) = eW - hY
	hZ = hW + 632
	eX = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if uint32(eX) < uint32(b0) {
		goto cQ
	}
	h0 = b0
cR:
	*(*int32)(unsafe.Add(a, uint32(hZ))) = eX - h0
	goto i
cO:
	hY = eW
	goto cP
cQ:
	h0 = eX
	goto cR
an:
	pI = m.G1
	if pI == 2 {
		goto cS
	}
	b1 = U
	h1 = g
	h2 = g
cT:
	pQ = m.G1
	if pQ == 2 {
		goto cU
	}
	h3 = g
cV:
	pX = m.G1
	if pX == 0 {
		goto cW
	}
	e0 = h1
	e1 = h2
cX:
	p0 = m.G1
	h5 = 0
	if base.B2i32(p0 == h5)|base.B2i32(h3 == h5) != 0 {
		goto cY
	}
cZ:
	qx = m.G1
	if qx == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qK = m.G1
	if qK == 1 {
		aY = R
		aZ = bZ
		a0 = eY
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = bd
		a6 = aL
		a7 = U
		a8 = be
		a9 = aX
		ba = 6
		goto b
	}
	e9 = ie
	goto ao
cS:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 12
	pM = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	pO = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	b1 = pN
	h1 = pP
	h2 = pO
	goto cT
c1:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = b1
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e0
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 12
	ie = 0
	goto u
cU:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 4
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	h3 = pW
	goto cV
cW:
	pY = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	h4 = pY + 20
	pZ = *(*int32)(unsafe.Add(a, uint32(h4)))
	e0 = h4
	e1 = pZ
	goto cX
cY:
	h6 = 0
	p1 = m.G1
	if p1 == 2 {
		goto c2
	}
	e2 = e1
	e3 = 2902
	e4 = b1
	h7 = h6
c3:
	qa = m.G1
	if qa == 2 {
		goto c4
	}
	h8 = h6
c5:
	qh = m.G1
	if qh == 0 {
		goto c6
	}
	e5 = e3
	e6 = h7
c7:
	qj = m.G1
	h9 = 0
	if base.B2i32(qj == h9)|base.B2i32(h8 == h9) != 0 {
		goto c8
	}
c9:
	qm = m.G1
	if qm == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	qw = m.G1
	if qw == 1 {
		goto c1
	}
	goto cZ
c2:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 16
	p5 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(p5)))
	p6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	p7 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	p8 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	e2 = p6
	e3 = p7
	e4 = p8
	h7 = p9
	goto c3
db:
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = e7
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 4
	qs = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = e2
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = e6
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + 16
	goto v
c4:
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd - 4
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	h8 = qg
	goto c5
c6:
	qi = m.G0
	b2 = qi - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = e3
	e5 = b2 + 8
	e6 = b2
	goto c7
c8:
	e7 = 0
	m.StepsLeft = b - 1
	qk = Fn5196(m, e2, 3216, e7, e5, e7)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		goto db
	}
	goto c9
da:
	m.G0 = e6 + 16
	goto v
c0:
	b3 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b3+12))) = ia
	*(*int64)(unsafe.Add(a, uint32(b3+20))) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	if ib == ia {
		goto w
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	qz = *(*int32)(unsafe.Add(a, uint32(qy<<3)+uint32(_consts[40])))
	ic = qz << 2
	if ic == 0 {
		goto w
	}
	base.MemoryFill(m, ib, int32(0), ic)
w:
	id = b3 + 4
	qA = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(id))) = qA + 1
	ie = b1
	goto u
ap:
	qM = m.G1
	if qM == 2 {
		goto dc
	}
	fa = R
dd:
	qT = m.G1
	if qT == 2 {
		goto de
	}
	ig = 0
df:
	q0 = m.G1
	if q0 == 0 {
		goto dg
	}
	fb = fa
dh:
	q2 = m.G1
	ii = 0
	if base.B2i32(q2 == ii)|base.B2i32(ig == ii) != 0 {
		goto di
	}
dj:
	q4 = m.G1
	if q4 == 0 {
		goto dk
	}
dl:
	rf = m.G1
	if rf == 1 {
		aY = R
		aZ = bZ
		a0 = e9
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = bd
		a6 = aL
		a7 = U
		a8 = be
		a9 = aX
		ba = 7
		goto b
	}
	goto aq
dc:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 4
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	fa = qS
	goto dd
dm:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = 0
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ij = 4
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + ij
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = fb
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + ij
	goto dl
de:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 4
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	ig = qZ
	goto df
dg:
	ih = *(*int32)(unsafe.Add(a, uint32(fa+12)))
	*(*int32)(unsafe.Add(a, uint32(ih+16))) = bZ
	q1 = *(*int32)(unsafe.Add(a, uint32(ih+8)))
	fb = q1
	goto dh
di:
	m.StepsLeft = b - 1
	Fn7106(m, fb)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		goto dm
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ik = R + 12
	*(*int32)(unsafe.Add(a, uint32(ik))) = b4
	cQ = ik
	goto au
av:
	bt = 0
	rj = m.G1
	if rj == 2 {
		goto dn
	}
	cR = aO
	fc = aN
	il = bt
	im = bt
	cS = U
	in = bt
	io = bt
	fd = aP
	fe = aQ
	ip = bt
	ff = g
	iq = g
	ir = g
	is = g
	it = g
	fg = g
	fh = g
	fi = g
	fj = g
	iu = g
	fk = g
	fl = g
	fm = g
	fn = g
	fo = g
	fp = g
	fq = g
do:
	rP = m.G1
	if rP == 2 {
		goto dp
	}
	fr = bt
dq:
	rW = m.G1
	if rW == 0 {
		goto dr
	}
	cT = fc
	cU = il
	aJ = im
	ft = in
	fu = io
	fv = ip
	fw = iq
	fx = ir
	fy = is
	fz = it
	fA = iu
ds:
	r1 = m.G1
	if r1 == 0 {
		goto dt
	}
	iJ = fu
	iK = ff
	iL = fg
	iM = fh
	iN = fi
	iO = fj
	iP = fk
	iQ = fl
	iR = fm
	iS = fn
	iT = fo
	iU = fp
	iV = fq
du:
	r = R
	s = b4
	t = cP
	u = aN
	v = aO
	w = aP
	x = aQ
	b5 = cR
	iW = cT
	cV = cU
	h = aJ
	bu = cS
	N = fr
	c = ft
	e = iJ
	y = bd
	z = cQ
	A = U
	B = fd
	C = fe
	i = fv
	D = be
	j = iK
	k = fw
	E = fx
	l = fy
	Q = fz
	n = iL
	o = iM
	p = iN
	q = iO
	O = fA
	F = iP
	G = iQ
	H = iR
	I = iS
	J = iT
	K = iU
	L = aX
	P = iV
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = m.G1
	r3 = m.G1
	if r3 != 0 {
		goto dw
	}
	b6 = base.B2i32(l == 0)
dx:
	if b6 != 0 {
		goto dy
	}
	iX = 1
dz:
	if iX == 0 {
		bw = b5
		fE = b6
		bj = cV
		bk = bu
		goto x
	}
	r4 = m.G1
	iY = 0
	if base.B2i32(r4 == iY)|base.B2i32(N == iY) != 0 {
		goto dA
	}
	bf = cV
dB:
	r7 = m.G1
	if r7 == 0 {
		goto dC
	}
	cW = b5
	b7 = b6
dD:
	r9 = m.G1
	if cW != 0 {
		goto dE
	}
	i0 = 1
dF:
	if i0 != 0 {
		goto dG
	}
	cX = cW
	cY = bu
dH:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(N == 2) != 0 {
		goto dI
	}
	fD = cX
dJ:
	sh = m.G1
	if sh == 0 {
		ce = fD
		dx = b7
		cf = bf
		dy = cY
		goto y
	}
	bw = fD
	fE = b7
	bj = bf
	bk = cY
x:
	si = m.G1
	sj = m.G1
	if sj != 0 {
		goto dK
	}
	b8 = base.B2i32(i == 0)
dL:
	if b8 != 0 {
		goto dM
	}
	i4 = 1
dN:
	if i4 == 0 {
		c4 = bw
		fI = b8
		c5 = bj
		aK = bk
		goto z
	}
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(N == 3) != 0 {
		goto dO
	}
	cZ = b8
dP:
	sn = m.G1
	if sn == 0 {
		goto dQ
	}
	c0 = bw
	b9 = cZ
dR:
	sp = m.G1
	if c0 != 0 {
		goto dS
	}
	i6 = 1
dT:
	if i6 != 0 {
		goto dU
	}
	c1 = c0
	c2 = bk
dV:
	su = m.G1
	if su != 0 {
		goto dW
	}
	c3 = 2
dX:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(N == 5) != 0 {
		goto dY
	}
	fH = c1
dZ:
	sy = m.G1
	if sy == 0 {
		ce = fH
		dx = b9
		cf = c3
		dy = c2
		goto y
	}
	c4 = fH
	fI = b9
	c5 = c3
	aK = c2
z:
	sz = m.G1
	if sz == 0 {
		goto d0
	}
	c6 = fI
d1:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(N == 6) != 0 {
		goto d2
	}
	jf = c6
d3:
	jg = c4
	jh = jf
	ji = c5
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = jg
	jj = jh
	fP = ji
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s8 = m.G1
	if s8 == 0 {
		goto d6
	}
	da = jj
d7:
	ta = m.G1
	if da != 0 {
		goto d8
	}
	jk = 1
d9:
	if jk == 0 {
		dl = fO
		dm = da
		cc = fP
		goto j
	}
	db = fO
	jl = da
	fQ = fP
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = m.G1
	if tb == 0 {
		goto eb
	}
	dj = db
	f2 = jl
	dk = fQ
ec:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(N == 7) != 0 {
		goto ed
	}
ee:
	tu = m.G1
	if tu == 0 {
		goto ef
	}
	jA = f2
eg:
	dl = dj
	dm = jA
	cc = dk
j:
	tv = m.G1
	if tv == 0 {
		goto eh
	}
	dn = dl
	do = dm
	dp = cc
ei:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(N == 8) != 0 {
		goto ej
	}
ek:
	tz = m.G1
	if tz == 0 {
		jg = dn
		jh = do
		ji = dp
		goto d4
	}
	bl = dn
	bz = do
	bg = dp
el:
	tA = m.G1
	if tA == 0 {
		goto em
	}
en:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(N == 9) != 0 {
		goto eo
	}
ep:
	tD = m.G1
	if tD == 0 {
		goto eq
	}
er:
	tE = m.G1
	if tE == 0 {
		goto es
	}
	dq = bz
et:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(N == 10) != 0 {
		goto eu
	}
	dr = dq
ev:
	tJ = m.G1
	if tJ == 0 {
		goto ew
	}
	jH = dr
ex:
	tL = m.G1
	if tL == 0 {
		goto ey
	}
	ds = jH
ez:
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(N == 11) != 0 {
		goto eA
	}
	jI = aK
eB:
	dt = bl
	du = ds
	dv = bg
	f5 = jI
A:
	tQ = m.G1
	if tQ != 0 {
		goto eC
	}
	dw = c + 16
eD:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(N == 12) != 0 {
		goto eE
	}
	jJ = dv
eF:
	tU = m.G1
	if tU == 0 {
		goto eG
	}
	jK = dt
eH:
	ce = jK
	dx = du
	cf = jJ
	dy = dw
y:
	tW = m.G1
	if tW == 0 {
		goto eI
	}
eJ:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(N == 13) != 0 {
		goto eK
	}
	f6 = cf
eL:
	t0 = m.G1
	if t0 == 0 {
		goto eM
	}
	dz = r
	dA = s
	dB = t
	dC = u
	dD = v
	dE = w
	dF = x
	dG = ce
	f7 = dx
	f8 = f6
	dH = h
	dI = dy
	dJ = N
	dK = c
	dL = e
	dM = y
	dN = z
	dO = A
	dP = B
	dQ = C
	cg = i
	dR = D
	dS = j
	dT = k
	ch = E
	dU = l
	dV = n
	dW = o
	dX = p
	dY = q
	ci = O
	dZ = F
	d0 = G
	d1 = H
	d2 = I
	d3 = J
	d4 = K
	d5 = L
	d6 = P
B:
	t1 = m.G1
	if t1 == 0 {
		goto eN
	}
	jM = f7
	jN = f8
	jO = Q
eO:
	jP = dz
	jQ = dA
	jR = dB
	jS = dC
	jT = dD
	jU = dE
	jV = dF
	jW = dG
	jX = jM
	jY = jN
	jZ = dH
	j0 = dI
	j1 = dJ
	j2 = dK
	j3 = dL
	j4 = dM
	j5 = dN
	j6 = dO
	j7 = dP
	j8 = dQ
	j9 = cg
	ka = dR
	kb = dS
	kc = dT
	kd = ch
	ke = dU
	kf = jO
	kg = dV
	kh = dW
	ki = dX
	kj = dY
	kk = ci
	kl = dZ
	km = d0
	kn = d1
	ko = d2
	kp = d3
	kq = d4
	kr = d5
	ks = d6
eP:
	t4 = m.G1
	if t4 == 0 {
		goto eQ
	}
	ga = j0
eR:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(j1 == 14) != 0 {
		goto eS
	}
eT:
	t8 = m.G1
	if t8 == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ui = m.G1
	if ui == 1 {
		aY = kt
		aZ = gb
		a0 = ku
		a1 = kv
		a2 = kw
		a3 = kx
		a4 = ky
		a5 = kz
		a6 = gc
		a7 = kA
		a8 = kB
		a9 = kC
		ba = 8
		goto b
	}
	bB = gb
	kE = kD
	kF = gc
	goto aw
dn:
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm - 108
	rn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(rn)))
	ro = *(*int32)(unsafe.Add(a, uint32(d)))
	rp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	rq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	rs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	rt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ru = *(*int32)(unsafe.Add(a, uint32(d)+32))
	rv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	rx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ry = *(*int32)(unsafe.Add(a, uint32(d)+48))
	rz = *(*int32)(unsafe.Add(a, uint32(d)+52))
	rA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	rC = *(*int32)(unsafe.Add(a, uint32(d)+64))
	rD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	rE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	rF = *(*int32)(unsafe.Add(a, uint32(d)+76))
	rG = *(*int32)(unsafe.Add(a, uint32(d)+80))
	rH = *(*int32)(unsafe.Add(a, uint32(d)+84))
	rI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	rJ = *(*int32)(unsafe.Add(a, uint32(d)+92))
	rK = *(*int32)(unsafe.Add(a, uint32(d)+96))
	rL = *(*int32)(unsafe.Add(a, uint32(d)+100))
	rM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	rN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cR = rO
	fc = rN
	il = rr
	im = rs
	cS = ro
	in = rt
	io = ru
	fd = rp
	fe = rq
	ip = rv
	ff = rx
	iq = ry
	ir = rz
	is = rA
	it = rB
	fg = rC
	fh = rD
	fi = rE
	fj = rF
	iu = rG
	fk = rH
	fl = rI
	fm = rJ
	fn = rK
	fo = rL
	fp = rM
	fq = rw
	goto do
a:
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = aI
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + 4
	ue = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = aF
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 108
	kt = V
	gb = W
	ku = X
	kv = Y
	kw = Z
	kx = aa
	ky = ab
	kz = aj
	gc = ak
	kA = al
	kB = ap
	kC = aG
	kD = 0
	goto C
dp:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	fr = rV
	goto dq
dr:
	rX = m.G0
	iv = rX - 32
	m.G0 = iv
	iw = *(*int32)(unsafe.Add(a, uint32(cS+16)))
	ix = *(*int32)(unsafe.Add(a, _consts[4]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix+28)))
	if iy != 0 {
		goto eV
	}
	iz = 0
eW:
	iA = fc & -3
	iB = 0
	iC = base.B2i32(iA != iB)
	iD = iw + 20
	rZ = *(*int32)(unsafe.Add(a, uint32(iD)))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ+12)))
	if r0 != 0 {
		goto eX
	}
	iE = iB
eY:
	iF = iC | iE
	iG = iF | 4
	iH = cR & -3
	if iH != 0 {
		goto eZ
	}
	fs = iF
e0:
	cT = base.B2i32(fs == 0)
	cU = iw
	aJ = iz
	ft = iv
	fu = iG
	fv = iH
	fw = ix
	fx = iD
	fy = iA
	fz = fs
	fA = iC
	goto ds
eV:
	rY = *(*int32)(unsafe.Add(a, uint32(iy+12)))
	iz = rY
	goto eW
eX:
	iE = 2
	goto eY
eZ:
	fs = iG
	goto e0
dt:
	if cT != 0 {
		jP = R
		jQ = b4
		jR = cP
		jS = aN
		jT = aO
		jU = aP
		jV = aQ
		jW = cR
		jX = cT
		jY = cU
		jZ = aJ
		j0 = cS
		j1 = fr
		j2 = ft
		j3 = fu
		j4 = bd
		j5 = cQ
		j6 = U
		j7 = fd
		j8 = fe
		j9 = fv
		ka = be
		kb = ff
		kc = fw
		kd = fx
		ke = fy
		kf = fz
		kg = fg
		kh = fh
		ki = fi
		kj = fj
		kk = fA
		kl = fk
		km = fl
		kn = fm
		ko = fn
		kp = fo
		kq = fp
		kr = aX
		ks = fq
		goto eP
	}
	iI = cU + 4
	iJ = iI
	iK = aJ + 40
	iL = aJ + 56
	iM = aJ + 32
	iN = aJ + 36
	iO = aJ + 48
	iP = iI
	iQ = aJ + 44
	iR = aJ + 52
	iS = aJ - -64
	iT = aJ + 68
	iU = aJ + 60
	iV = aJ + 24
	goto du
dw:
	b6 = iW
	goto dx
dy:
	iX = r2
	goto dz
dA:
	m.StepsLeft = b - 1
	r5 = Fn4543(m, h, o)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = b5
		ad = b6
		ae = cV
		af = h
		ag = bu
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 0
		goto a
	}
	bf = r5
	goto dB
dC:
	iZ = base.B2i32(bf == 10)
	if bf == 10 {
		bw = b5
		fE = iZ
		bj = bf
		bk = bu
		goto x
	}
	r8 = *(*int32)(unsafe.Add(a, _consts[41]))
	cW = r8
	b7 = iZ
	goto dD
dE:
	i0 = r9
	goto dF
dG:
	fB = cW
	fC = bu
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(N == 1) != 0 {
		goto e2
	}
	bv = fB
e3:
	sd = m.G1
	if sd == 0 {
		goto e4
	}
	i3 = fC
e5:
	cX = bv
	cY = i3
	goto dH
e2:
	m.StepsLeft = b - 1
	sb = Fn5582(m, 16843265, 7)
	a = m.M
	b = m.StepsLeft
	i1 = 1
	sc = m.G1
	if sc == i1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = fB
		ad = b7
		ae = bf
		af = h
		ag = fC
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = i1
		goto a
	}
	bv = sb
	goto e3
e4:
	*(*int32)(unsafe.Add(a, _consts[41])) = bv
	i2 = base.B2i32(bv == 0)
	if bv == 0 {
		fB = bv
		fC = i2
		goto e1
	}
	i3 = i2
	goto e5
dI:
	m.StepsLeft = b - 1
	sf = Fn5587(m, cX)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = cX
		ad = b7
		ae = bf
		af = h
		ag = cY
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 2
		goto a
	}
	fD = sf
	goto dJ
dK:
	b8 = fE
	goto dL
dM:
	i4 = si
	goto dN
dO:
	m.StepsLeft = b - 1
	sl = Fn4541(m, k, h, n, B, C)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = bw
		ad = b8
		ae = bj
		af = h
		ag = bk
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 3
		goto a
	}
	cZ = sl
	goto dP
dQ:
	i5 = base.B2i32(cZ == 0)
	if cZ == 0 {
		c4 = bw
		fI = i5
		c5 = bj
		aK = bk
		goto z
	}
	so = *(*int32)(unsafe.Add(a, _consts[42]))
	c0 = so
	b9 = i5
	goto dR
dS:
	i6 = sp
	goto dT
dU:
	fF = c0
	fG = bk
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(N == 4) != 0 {
		goto e7
	}
	bx = fF
e8:
	st = m.G1
	if st == 0 {
		goto e9
	}
	i8 = fG
fa:
	c1 = bx
	c2 = i8
	goto dV
e7:
	m.StepsLeft = b - 1
	sr = Fn5582(m, 16864794, 5)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = fF
		ad = b9
		ae = bj
		af = h
		ag = fG
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 4
		goto a
	}
	bx = sr
	goto e8
e9:
	*(*int32)(unsafe.Add(a, _consts[42])) = bx
	i7 = base.B2i32(bx == 0)
	if bx == 0 {
		fF = bx
		fG = i7
		goto e6
	}
	i8 = i7
	goto fa
dW:
	c3 = bj
	goto dX
dY:
	m.StepsLeft = b - 1
	sw = Fn5587(m, c1)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = c1
		ad = b9
		ae = c3
		af = h
		ag = c2
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 5
		goto a
	}
	fH = sw
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	sA = *(*int32)(unsafe.Add(a, uint32(E)))
	c6 = sA
	goto d1
d2:
	i9 = 0
	sC = m.G1
	if sC == 2 {
		goto fb
	}
	fJ = c6
	fK = 2903
	c8 = e
	ja = i9
fc:
	sL = m.G1
	if sL == 2 {
		goto fd
	}
	jb = i9
fe:
	sS = m.G1
	if sS == 0 {
		goto ff
	}
	fL = fK
	fM = ja
fg:
	sU = m.G1
	jc = 0
	if base.B2i32(sU == jc)|base.B2i32(jb == jc) != 0 {
		goto fh
	}
	jd = c8
fi:
	sX = m.G1
	if sX == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	s7 = m.G1
	if s7 == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = c4
		ad = c6
		ae = c5
		af = h
		ag = aK
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 6
		goto a
	}
	jf = je
	goto d3
fb:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 16
	sG = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(c7)))
	sI = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	fJ = sH
	fK = sI
	c8 = sJ
	ja = sK
	goto fc
fk:
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = fN
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 4
	s3 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fJ
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = fM
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 16
	je = 0
	goto D
fd:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	jb = sR
	goto fe
ff:
	sT = m.G0
	ca = sT - 16
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = fK
	fL = ca + 8
	fM = ca
	goto fg
fh:
	fN = 0
	m.StepsLeft = b - 1
	sV = Fn5196(m, fJ, 3216, fN, fL, fN)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		goto fk
	}
	jd = sV
	goto fi
fj:
	m.G0 = fM + 16
	je = jd
	goto D
d6:
	s9 = *(*int32)(unsafe.Add(a, uint32(e)))
	da = s9
	goto d7
d8:
	jk = ta
	goto d9
eb:
	if l == 0 {
		dg = db
		cb = fQ
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(j)))
	if fR <= 0 {
		dg = db
		cb = fR
		goto k
	}
	fS = fR
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	tc = base.I32_rem_s(dc, dd)
	jn = jm + tc<<4
	td = *(*int32)(unsafe.Add(a, uint32(jn)))
	if td != 5 {
		goto fm
	}
	te = *(*int32)(unsafe.Add(a, uint32(H)))
	if te == 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = 5
	th = *(*int32)(unsafe.Add(a, uint32(j)))
	jq = dc
	de = th
fo:
	if 0 < de {
		fS = de
		goto fl
	}
	dg = jq
	cb = de
k:
	tk = base.B2i32(i == 0)
	if i == 0 {
		fZ = dg
		f0 = tk
		f1 = cb
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(I)))
	tl = base.B2i32(dh <= 0)
	if dh <= 0 {
		fZ = dh
		f0 = tl
		f1 = cb
		goto E
	}
	tm = *(*int32)(unsafe.Add(a, uint32(J)))
	tn = *(*int32)(unsafe.Add(a, uint32(K)))
	to = *(*int32)(unsafe.Add(a, uint32(n)))
	fW = dh
	di = tn
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = base.I32_rem_s(di, tm)
	fX = to + tp<<4
	tq = *(*int32)(unsafe.Add(a, uint32(fX)))
	if tq == 7 {
		goto fq
	}
	jv = fX
fr:
	jw = 1
	jx = di + jw
	fY = fW - jw
	if fY != 0 {
		fW = fY
		di = jx
		goto fp
	}
	fZ = fY
	f0 = jv
	f1 = jx
E:
	dj = fZ
	f2 = f0
	dk = f1
	goto ec
fm:
	df = dc
	fU = fS
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = base.I32_rem_s(df, dd)
	tj = *(*int32)(unsafe.Add(a, uint32(jm+ti<<4)))
	if 2 <= uint32(tj-5) {
		dl = df
		dm = dd
		cc = fU
		goto j
	}
	jr = 1
	js = df + jr
	fV = fU - jr
	if fV != 0 {
		df = js
		fU = fV
		goto fs
	}
	dg = js
	cb = fV
	goto k
fn:
	fT = 1
	jo = fS - fT
	*(*int32)(unsafe.Add(a, uint32(j))) = jo
	jp = dc + fT
	tf = base.I32_rem_s(jp, dd)
	*(*int32)(unsafe.Add(a, uint32(p))) = tf
	tg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = tg + fT
	jq = jp
	de = jo
	goto fo
fq:
	tr = *(*int32)(unsafe.Add(a, uint32(fX+8)))
	jt = *(*int32)(unsafe.Add(a, uint32(tr)))
	ju = base.B2i32(jt == 0)
	if jt == 0 {
		dl = fW
		dm = ju
		cc = di
		goto j
	}
	jv = ju
	goto fr
ed:
	m.StepsLeft = b - 1
	Fn4556(m, k, h, Q, 2904, e)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = dj
		ad = f2
		ae = dk
		af = h
		ag = aK
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 7
		goto a
	}
	goto ee
ef:
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	jz = base.B2i32(jy == 0)
	if jy == 0 {
		db = dj
		jl = jz
		fQ = dk
		goto ea
	}
	jA = jz
	goto eg
eh:
	uu = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = uu
	kM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kM
	cd = base.I32_wrap_i64(kM)
	if cd != 8 {
		goto ft
	}
	f3 = cc
fu:
	jD = *(*int32)(unsafe.Add(a, uint32(e)))
	jE = base.B2i32(jD != 8)
	if jD != 8 {
		fO = cd
		jj = jE
		fP = f3
		goto d5
	}
	dn = cd
	do = jE
	dp = f3
	goto ei
ft:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if by == cd {
		goto fv
	}
	jB = by
fw:
	*(*int32)(unsafe.Add(a, uint32(e))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tw = base.B2i32(by == jC)
	if by == jC {
		bl = cd
		bz = tw
		bg = by
		goto el
	}
	f3 = by
	goto fu
fv:
	jB = 6
	goto fw
ej:
	m.StepsLeft = b - 1
	Fn5656(m)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = dn
		ad = do
		ae = dp
		af = h
		ag = aK
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 8
		goto a
	}
	goto ek
em:
	switch bg {
	case 0:
		dz = r
		dA = s
		dB = t
		dC = u
		dD = v
		dE = w
		dF = x
		dG = bl
		f7 = bz
		f8 = bg
		dH = h
		dI = aK
		dJ = N
		dK = c
		dL = e
		dM = y
		dN = z
		dO = A
		dP = B
		dQ = C
		cg = i
		dR = D
		dS = j
		dT = k
		ch = E
		dU = l
		dV = n
		dW = o
		dX = p
		dY = q
		ci = O
		dZ = F
		d0 = G
		d1 = H
		d2 = I
		d3 = J
		d4 = K
		d5 = L
		d6 = P
		goto B
	default:
		dt = bl
		du = bz
		dv = bg
		f5 = aK
		goto A
	case 4:
		jH = bz
		goto ex
	case 5:
		goto er
	case 8:
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn2330(m, 16855613, 0)
	a = m.M
	b = m.StepsLeft
	tC = m.G1
	if tC == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = bl
		ad = bz
		ae = bg
		af = h
		ag = aK
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 9
		goto a
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	tF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = tF
	goto et
eu:
	m.StepsLeft = b - 1
	tH = Fn4550(m, aK, dq)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = bl
		ad = dq
		ae = bg
		af = h
		ag = aK
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 10
		goto a
	}
	dr = tH
	goto ev
ew:
	bA = *(*int32)(unsafe.Add(a, uint32(dr+16)))
	jF = bA + 24
	tK = *(*int32)(unsafe.Add(a, uint32(bA+80)))
	if tK != 4 {
		dz = r
		dA = s
		dB = t
		dC = u
		dD = v
		dE = w
		dF = x
		dG = jF
		f7 = dr
		f8 = bA
		dH = h
		dI = aK
		dJ = N
		dK = c
		dL = e
		dM = y
		dN = z
		dO = A
		dP = B
		dQ = C
		cg = i
		dR = D
		dS = j
		dT = k
		ch = E
		dU = l
		dV = n
		dW = o
		dX = p
		dY = q
		ci = O
		dZ = F
		d0 = G
		d1 = H
		d2 = I
		d3 = J
		d4 = K
		d5 = L
		d6 = P
		goto B
	}
	f4 = bA + 80
	uv = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	jG = bA + 88
	uw = *(*int64)(unsafe.Add(a, uint32(jG)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = uw
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = uv
	dt = jF
	du = f4
	dv = bA
	f5 = jG
	goto A
ey:
	tM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ds = tM
	goto ez
eA:
	m.StepsLeft = b - 1
	tO = Fn4550(m, aK, ds)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = bl
		ad = ds
		ae = bg
		af = h
		ag = aK
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 11
		goto a
	}
	jI = tO
	goto eB
eC:
	dw = f5
	goto eD
eE:
	m.StepsLeft = b - 1
	tS = Fn4557(m, dw)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = dt
		ad = du
		ae = dv
		af = h
		ag = dw
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 12
		goto a
	}
	jJ = tS
	goto eF
eG:
	tV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jK = tV
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	goto eJ
eK:
	m.StepsLeft = b - 1
	tY = Fn1388(m, 2, c)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		V = r
		W = s
		X = t
		Y = u
		Z = v
		aa = w
		ab = x
		ac = ce
		ad = dx
		ae = cf
		af = h
		ag = dy
		ah = c
		ai = e
		aj = y
		ak = z
		al = A
		am = B
		an = C
		ao = i
		ap = D
		aq = j
		ar = k
		as = E
		at = l
		au = Q
		av = n
		aw = o
		ax = p
		ay = q
		az = O
		aA = F
		aB = G
		aC = H
		aD = I
		aE = J
		aF = K
		aG = L
		aH = P
		aI = 13
		goto a
	}
	f6 = tY
	goto eL
eM:
	m.G0 = c + 32
	kt = r
	gb = s
	ku = t
	kv = u
	kw = v
	kx = w
	ky = x
	kz = y
	gc = z
	kA = A
	kB = D
	kC = L
	kD = f6
	goto C
eN:
	t2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2+12)))
	if t3 != 0 {
		goto fx
	}
	jL = 0
fy:
	d7 = ci | jL
	f9 = d7 | 4
	if cg != 0 {
		goto fz
	}
	d8 = d7
fA:
	if d8 != 0 {
		r = dz
		s = dA
		t = dB
		u = dC
		v = dD
		w = dE
		x = dF
		b5 = dG
		iW = f9
		cV = d7
		h = dH
		bu = dI
		N = dJ
		c = dK
		e = dL
		y = dM
		z = dN
		A = dO
		B = dP
		C = dQ
		i = cg
		D = dR
		j = dS
		k = dT
		E = ch
		l = dU
		Q = d8
		n = dV
		o = dW
		p = dX
		q = dY
		O = ci
		F = dZ
		G = d0
		H = d1
		I = d2
		J = d3
		K = d4
		L = d5
		P = d6
		goto dv
	}
	jM = f9
	jN = d7
	jO = d8
	goto eO
fx:
	jL = 2
	goto fy
fz:
	d8 = f9
	goto fA
eQ:
	t5 = *(*int32)(unsafe.Add(a, _consts[43]))
	ga = t5
	goto eR
eS:
	m.StepsLeft = b - 1
	Fn2311(m, ga, 16797157, 0)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		V = jP
		W = jQ
		X = jR
		Y = jS
		Z = jT
		aa = jU
		ab = jV
		ac = jW
		ad = jX
		ae = jY
		af = jZ
		ag = ga
		ah = j2
		ai = j3
		aj = j4
		ak = j5
		al = j6
		am = j7
		an = j8
		ao = j9
		ap = ka
		aq = kb
		ar = kc
		as = kd
		at = ke
		au = kf
		av = kg
		aw = kh
		ax = ki
		ay = kj
		az = kk
		aA = kl
		aB = km
		aC = kn
		aD = ko
		aE = kp
		aF = kq
		aG = kr
		aH = ks
		aI = 14
		goto a
	}
	goto eT
eU:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	uk = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(kF))) = uk
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if d9 == 0 {
		goto l
	}
	kG = *(*int32)(unsafe.Add(a, _consts[33]))
	if kG != 0 {
		goto fB
	}
	m.StepsLeft = b - 1
	Fn7301(m, d9)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bB + 28
	m.G0 = bB + 32
	m.StepsLeft = b
	return kE
fB:
	kH = *(*int32)(unsafe.Add(a, uint32(kG+552)))
	m.StepsLeft = b - 1
	cj = Fn7305(m, d9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, d9)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto l
	}
	kI = kH + 4
	gd = *(*int32)(unsafe.Add(a, uint32(kI)))
	if uint32(gd) < uint32(cj) {
		goto fC
	}
	kJ = cj
fD:
	*(*int32)(unsafe.Add(a, uint32(kI))) = gd - kJ
	kK = kH + 632
	ge = *(*int32)(unsafe.Add(a, uint32(kK)))
	if uint32(ge) < uint32(cj) {
		goto fE
	}
	kL = cj
fF:
	*(*int32)(unsafe.Add(a, uint32(kK))) = ge - kL
	goto l
fC:
	kJ = gd
	goto fD
fE:
	kL = ge
	goto fF
}
func Fn5402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, ii, ij, ik, il, im, W, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, t, fE, fF, cZ, fG, a8, fH, fI, by, C, ix, iy, iz, iA, iB int32
	var iC, iD, D, iE, iF, fJ, c0, c1, fK, iG, iH, iI, fL, x, K, z int32
	var A, c2, iJ, fM, fN, iK, iL, iM, iN, iO, fO, iP, iQ, bz, fP, iR int32
	var bA, iS, iT, iU, iV, iW, iX, iY, iZ, fQ, i0, i1, c3, i2, fR, i3 int32
	var i4, c4, i5, i6, i7, i8, i9, ja, fS, jb, jc, jd, fT, je, E, jf int32
	var jg, a9, jh, ji, fU, jj, H, jk, jl, jm, aJ, jn, bB, jo, ba, jp int32
	var c5, fV, jq, jr, aZ, js, jt, fW, bC, bD, ju, fX, fY, bE, bF, jv int32
	var fZ, jw, jx, jy, f0, bG, jz, c6, f1, jA, jB, c7, jC, jD, jE, f2 int32
	var bH, bI, bJ, jF, jG, jH, c8, jI, jJ, f3, f4, f5, ar, as, jK, bK int32
	var jL, bL, jM, jN, jO, c9, jP, aK, jQ, f6, jR, f7, jS, f8, f9, da int32
	var bM, db, jT, ga, gb, gc, X, gd, ge, r, c, d, s, v, u, e int32
	var gf, jU, gg, O, bb, F, jV, jW, bc, jX, aL, jY, I, gh, P, at int32
	var gi, jZ, bd, gj, gk, be, j0, bf, gl, gm, bg, j1, gn, bh, gp, gq int32
	var bi, j2, gr, Q, R, au, j3, bN, dc, j4, gs, gt, gu, gv, dd, de int32
	var bO, a0, a1, bP, gw, j5, gx, gy, Y, j6, gz, gA, Z, bQ, bj, j7 int32
	var bR, j8, j9, ka, kb, kc, gB, kd, ke, gC, gD, kf, kg, kh, ki, kj int32
	var kk, kl, gE, km, kn, gF, a2, df, gG, ko, kp, gH, dg, kq, dh, kr int32
	var gI, ks, kt, gJ, gK, ku, kv, kw, kx, ky, kz, kA, gL, kB, kC, kD int32
	var gM, kE, aM, kF, gN, di, kG, kH, kI, gO, gP, gQ, gR, kJ, G, y int32
	var gS, kK, bS, kL, kM, av, w, kN, kO, gT, kP, kQ, dj, kR, dk, kS int32
	var dl, kT, dm, kU, dn, kV, do, kW, dp, kX, gU, kY, gV, aw, S, kZ int32
	var bT, k0, gW, k1, k2, dq, k3, gX, dr, k4, bU, k5, gY, bV, aN, k6 int32
	var gZ, g0, ds, bk, a3, k7, g1, k8, k9, la, lb, lc, ld, g2, le, lf int32
	var bl, bm, lg, lh, li, lj, lk, ll, lm, dt, ln, g3, lo, g4, g5, lp int32
	var lq, du, lr, bW, ls, lt, dv, lu, lv, g6, lw, g7, lx, g8, g9, ha int32
	var ly, lz, lA, lB, lC, lD, hb, lE, lF, lG, dw, lH, hc, lI, hd, J int32
	var lJ, he, lK, hf, dx, bX, lL, hg, B, hh, hi, hj, lM, bY, hk, hl int32
	var bn, bZ, ax, lN, lO, dy, dz, hm, b0, dA, lP, hn, ho, hp, hq, dB int32
	var dC, lQ, T, b1, lR, lS, lT, lU, b2, aO, lV, lW, lX, ao, lY, b3 int32
	var lZ, l1, b4, l2, l3, l4, hr, dD, hs, l5, l6, dE, dF, dG, l7, l8 int32
	var b5, l9, ma, mb, ht, dH, dI, dJ, mc, md, b6, me, mf, mg, hu, dK int32
	var dL, dM, mh, mi, b7, mj, mk, ml, hv, dN, dO, dP, mm, mn, b8, mo int32
	var mp, mq, bo, b9, a4, bp, mr, ca, hw, hx, hy, hz, dQ, dR, dS, ms int32
	var mt, cb, mu, mv, mw, hA, dT, dU, dV, dW, mx, my, cc, mz, mA, mB int32
	var hB, dX, dY, dZ, d0, mC, mD, cd, mE, mF, mG, hC, d1, d2, d3, d4 int32
	var d5, mH, mI, ce, mJ, mK, mL, hD, d6, d7, d8, d9, ea, mM, mN, cf int32
	var mO, mP, mQ, hE, eb, ec, ed, ee, ef, mR, mS, cg, mT, mU, mV, ch int32
	var bq, ci, cj, ck, cl, mW, hF, mX, mY, hG, mZ, br, eg, cm, cn, co int32
	var cp, cq, cr, cs, bs, ct, m0, m1, m2, eh, m3, bt, hH, aP, aQ, ap int32
	var L, bu, a5, aR, ay, aS, m4, cu, m5, aT, m6, hI, cv, ei, m7, hJ int32
	var hK, hL, hM, hN, hO, hP, m8, cw, cx, cy, cz, m9, hQ, na, nb, ej int32
	var nc, nd, hR, ek, el, em, ne, nf, cA, ng, nh, ni, hS, en, eo, ep int32
	var nj, nk, cB, nl, nm, nn, hT, eq, er, es, no, np, cC, nq, nr, ns int32
	var hU, cD, U, aU, aV, N, aW, cE, aq, az, aX, nt, hV, hW, cF, et int32
	var nu, hX, hY, hZ, h0, h1, bv, nv, nw, cG, cH, a6, nx, ny, nz, aA int32
	var nA, bw, nB, cI, nC, nD, nE, h2, h3, h4, nF, nG, h5, h6, h7, aY int32
	var aB, aC, aa, aD, aE, aF, aG, aH, aI, ab, nH, h8, h9, ia, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, nI, nJ, cJ, nK, nL, nM, ib, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, nN, nO, cK, nP, nQ, nR, ic int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, nS, nT, cL, nU, nV, nW int32
	var id, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, nX, nY, cM, nZ, n0 int32
	var n1, ie, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, n2, n3, cN, n4 int32
	var n5, n6, ig, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, n7, n8, cO int32
	var n9, oa, ob, fs, cP, cQ, cR, bx, a7, cS, cT, cU, cV, cW, oc, od int32
	var oe, cX, of, og, oh, ih, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var oi, oj, cY, ok, ol, om, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, on, oo, fD, op, oq, or, f, g, h, i, j, k, l, n, o int32
	var p, q, os, ot, ou, ov, ow, ox, an, oy, oz, oA int32
	var oB, oC, oD int64
	V = 0
	ii = m.G1
	if ii == 2 {
		goto u
	}
	t = l0
	fE = V
	fF = V
	cZ = V
	fG = V
	a8 = V
	fH = V
	fI = V
	by = V
	C = V
v:
	ix = m.G1
	if ix == 2 {
		goto w
	}
	D = V
x:
	iE = m.G1
	if iE == 0 {
		goto y
	}
	x = fE
	K = fF
	z = fG
	A = fH
	c2 = fI
z:
	iJ = m.G1
	fM = 0
	if base.B2i32(iJ == fM)|base.B2i32(D == fM) != 0 {
		goto A
	}
	E = c2
B:
	jf = m.G1
	if jf == 0 {
		goto C
	}
	a9 = cZ
D:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(D == 1) != 0 {
		goto E
	}
	H = by
F:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(D == 2) != 0 {
		goto G
	}
	aJ = a9
H:
	jn = m.G1
	if jn != 0 {
		goto I
	}
	bB = base.B2i32(aJ == -1)
J:
	jo = m.G1
	if jo == 0 {
		goto K
	}
	ba = bB
L:
	jp = m.G1
	if jp == 0 {
		goto M
	}
	bC = aJ
	bD = ba
N:
	ju = m.G1
	if ju == 0 {
		goto O
	}
	bE = bC
	bF = bD
P:
	jv = m.G1
	if bF != 0 {
		goto Q
	}
	fZ = 1
R:
	if fZ != 0 {
		goto S
	}
	bG = bE
T:
	jz = m.G1
	if jz == 0 {
		goto U
	}
	bH = K
	bI = bG
	bJ = bF
V:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(D == 4) != 0 {
		goto W
	}
	c8 = bI
X:
	jI = m.G1
	if jI == 0 {
		goto Y
	}
	f4 = bH
Z:
	f5 = f4
	ar = c8
	as = bJ
aa:
	jK = m.G1
	if jK != 0 {
		goto ab
	}
	bK = base.B2i32(ar != 1048576)
ac:
	jL = m.G1
	if jL == 0 {
		goto ad
	}
	bL = bK
ae:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(D == 5) != 0 {
		goto af
	}
	c9 = bL
ag:
	jP = m.G1
	if jP != 0 {
		goto ah
	}
	aK = base.B2i32(c9 == 0)
ai:
	jQ = m.G1
	if jQ == 0 {
		goto aj
	}
	da = t
	bM = x
	db = ar
ak:
	jT = m.G1
	if jT == 0 {
		goto al
	}
	gb = as
	gc = A
am:
	X = da
	gd = bM
	ge = aK
	r = D
	c = db
	d = z
	s = gb
	v = gc
	u = E
	e = H
	gf = C
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = m.G1
	if jU == 0 {
		goto ao
	}
	O = gd
	bb = ge
	F = gf
ap:
	jV = m.G1
	if jV == 0 {
		goto aq
	}
	bc = bb
ar:
	jX = m.G1
	if jX == 0 {
		goto as
	}
	Z = X
	bQ = O
	bj = bc
at:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(r == 6) != 0 {
		goto au
	}
	aM = Z
av:
	kF = m.G1
	if kF == 0 {
		goto aw
	}
	di = bQ
ax:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(r == 7) != 0 {
		goto ay
	}
	gO = aM
az:
	gP = gO
	gQ = di
	gR = bj
aA:
	kJ = m.G1
	if kJ == 0 {
		goto aB
	}
	G = gP
	y = gQ
	gS = gR
aC:
	kK = m.G1
	if kK != 0 {
		goto aD
	}
	bS = base.B2i32(uint32(c) <= uint32(y))
aE:
	kL = m.G1
	if kL == 0 {
		goto aF
	}
	av = bS
	w = F
aG:
	kN = m.G1
	if kN == 0 {
		goto aH
	}
aI:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(r == 8) != 0 {
		goto aJ
	}
	dj = y
aK:
	kR = m.G1
	if kR == 0 {
		aY = dj
		aB = av
		aC = r
		aa = c
		aD = d
		aE = s
		aF = v
		aG = u
		aH = e
		aI = w
		ab = G + 2
		goto e
	}
	dk = dj
aL:
	kS = m.G1
	if kS == 0 {
		goto aM
	}
	dl = dk
aN:
	kT = m.G1
	if kT == 0 {
		goto aO
	}
	dm = dl
aP:
	kU = m.G1
	if kU == 0 {
		goto aQ
	}
	dn = dm
aR:
	kV = m.G1
	if kV == 0 {
		goto aS
	}
	do = dn
aT:
	kW = m.G1
	if kW == 0 {
		goto aU
	}
	dp = do
aV:
	kX = m.G1
	if kX == 0 {
		goto aW
	}
	gU = dp
aX:
	kY = m.G1
	if kY != 0 {
		goto aY
	}
	gV = 27
aZ:
	aw = gU
	S = gV
c:
	kZ = m.G1
	if kZ == 0 {
		goto a0
	}
	bT = aw
a1:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(r == 9) != 0 {
		goto a2
	}
	dq = bT
a3:
	k3 = m.G1
	if k3 == 0 {
		aY = dq
		aB = S
		aC = r
		aa = c
		aD = d
		aE = s
		aF = v
		aG = u
		aH = e
		aI = w
		ab = G + 2
		goto e
	}
	gX = dq
	dr = S
a4:
	k4 = m.G1
	if k4 != 0 {
		goto a5
	}
	bU = s & 1
a6:
	k5 = m.G1
	if k5 == 0 {
		goto a7
	}
	bV = bU
	aN = dr
a8:
	k6 = m.G1
	if k6 == 0 {
		goto a9
	}
	bk = bV
	a3 = v
ba:
	k7 = m.G1
	if a3 != 0 {
		goto bb
	}
	g1 = 1
bc:
	if g1 != 0 {
		goto bd
	}
	J = u
be:
	lJ = m.G1
	if lJ == 0 {
		goto bf
	}
	dx = G
	bX = bk
bg:
	lL = m.G1
	if bX != 0 {
		goto bh
	}
	hg = 1
bi:
	if hg != 0 {
		goto bj
	}
	hz = dx
	dQ = bX
	dR = aN
	dS = a3
bk:
	ms = m.G1
	if ms == 0 {
		goto bl
	}
	cb = hz
bm:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(r == 17) != 0 {
		goto bn
	}
bo:
	mw = m.G1
	if mw == 0 {
		goto bp
	}
	hA = cb
	dT = dQ
	dU = dR
	dV = dS
	dW = J
bq:
	mx = m.G1
	if mx == 0 {
		goto br
	}
	cc = hA
bs:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(r == 18) != 0 {
		goto bt
	}
bu:
	mB = m.G1
	if mB == 0 {
		goto bv
	}
	hB = cc
	dX = dT
	dY = dU
	dZ = dV
	d0 = dW
bw:
	mC = m.G1
	if mC == 0 {
		goto bx
	}
	cd = hB
by:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(r == 19) != 0 {
		goto bz
	}
bA:
	mG = m.G1
	if mG == 0 {
		goto bB
	}
	hC = cd
	d1 = dX
	d2 = dY
	d3 = dZ
	d4 = d0
	d5 = w
bC:
	mH = m.G1
	if mH == 0 {
		goto bD
	}
	ce = hC
bE:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(r == 20) != 0 {
		goto bF
	}
bG:
	mL = m.G1
	if mL == 0 {
		goto bH
	}
	hD = ce
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = d4
	ea = d5
bI:
	mM = m.G1
	if mM == 0 {
		goto bJ
	}
	cf = hD
bK:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(r == 21) != 0 {
		goto bL
	}
bM:
	mQ = m.G1
	if mQ == 0 {
		goto bN
	}
	hE = cf
	eb = d6
	ec = d7
	ed = d8
	ee = d9
	ef = ea
bO:
	mR = m.G1
	if mR == 0 {
		goto bP
	}
	cg = hE
bQ:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(r == 22) != 0 {
		goto bR
	}
bS:
	mV = m.G1
	if mV == 0 {
		goto bT
	}
	ch = cg
	bq = eb
	ci = ec
	cj = ed
	ck = ee
	cl = ef
bU:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(r == 23) != 0 {
		goto bV
	}
	hG = ch
bW:
	mZ = m.G1
	if mZ == 0 {
		aY = bq
		aB = ci
		aC = r
		aa = c
		aD = d
		aE = s
		aF = cj
		aG = ck
		aH = e
		aI = cl
		ab = bq
		goto e
	}
	br = hG
	eg = bq
	cm = ci
	cn = r
	co = c
	cp = d
	cq = s
	cr = cj
	cs = ck
	bs = e
	ct = cl
bX:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(cn == 24) != 0 {
		goto bY
	}
	eh = eg
bZ:
	m3 = m.G1
	if m3 == 0 {
		aY = eh
		aB = cm
		aC = cn
		aa = co
		aD = cp
		aE = cq
		aF = cr
		aG = cs
		aH = bs
		aI = ct
		ab = br + 2
		goto e
	}
	bt = br
	hH = eh
	aP = cm
	aQ = cn
	ap = co
	L = cp
	bu = cq
	a5 = cr
	aR = cs
	ay = bs
	aS = ct
b0:
	m4 = m.G1
	if m4 != 0 {
		goto b1
	}
	cu = a5 & 1
b2:
	m5 = m.G1
	if m5 == 0 {
		goto b3
	}
	cw = bt
	cx = cu
	cy = bu
	cz = a5
b4:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(aQ == 25) != 0 {
		goto b5
	}
	ej = cx
b6:
	nc = m.G1
	if nc == 0 {
		goto b7
	}
	hR = cw
	ek = ej
	el = cy
	em = cz
b8:
	ne = m.G1
	if ne == 0 {
		goto b9
	}
	cA = hR
ca:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(aQ == 26) != 0 {
		goto cb
	}
cc:
	ni = m.G1
	if ni == 0 {
		goto cd
	}
	hS = cA
	en = ek
	eo = el
	ep = em
ce:
	nj = m.G1
	if nj == 0 {
		goto cf
	}
	cB = hS
cg:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(aQ == 27) != 0 {
		goto ch
	}
ci:
	nn = m.G1
	if nn == 0 {
		goto cj
	}
	hT = cB
	eq = en
	er = eo
	es = ep
ck:
	no = m.G1
	if no == 0 {
		goto cl
	}
	cC = hT
cm:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(aQ == 28) != 0 {
		goto cn
	}
co:
	ns = m.G1
	if ns == 0 {
		goto cp
	}
	hU = cC
	cD = eq
	U = aP
	aU = aQ
	aV = ap
	N = L
	aW = er
	cE = es
	aq = aR
	az = ay
	aX = aS
cq:
	nt = m.G1
	if nt == 0 {
		goto cr
	}
	cG = hU
	cH = cD
	a6 = cE
cs:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(aU == 29) != 0 {
		goto ct
	}
	aA = cG
cu:
	nA = m.G1
	if nA != 0 {
		goto cv
	}
	bw = base.B2i32(aA == 0)
cw:
	nB = m.G1
	if nB == 0 {
		goto cx
	}
	cI = bw
cy:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(aU == 30) != 0 {
		goto cz
	}
	h2 = aA
cA:
	h3 = h2
	h4 = cI
cB:
	nF = m.G1
	if nF != 0 {
		goto cC
	}
	nG = *(*int32)(unsafe.Add(a, uint32(N)+28))
	h5 = 0
	h6 = 1
	h7 = U + nG
cD:
	aY = h4
	aB = U
	aC = aU
	aa = aV
	aD = N
	aE = h5
	aF = h6
	aG = aq
	aH = az
	aI = aX
	ab = h7
e:
	nH = m.G1
	if nH == 0 {
		goto cE
	}
	h9 = aY
cF:
	ia = ab
	eu = h9
	ev = aB
	ew = aC
	ex = aa
	ey = aD
	ez = aE
	eA = aF
	eB = aG
	eC = aH
	eD = aI
cG:
	nI = m.G1
	if nI == 0 {
		goto cH
	}
	cJ = ia
cI:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(ew == 31) != 0 {
		goto cJ
	}
cK:
	nM = m.G1
	if nM == 0 {
		goto cL
	}
	ib = cJ
	eE = eu
	eF = ev
	eG = ew
	eH = ex
	eI = ey
	eJ = ez
	eK = eA
	eL = eB
	eM = eC
	eN = eD
cM:
	nN = m.G1
	if nN == 0 {
		goto cN
	}
	cK = ib
cO:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(eG == 32) != 0 {
		goto cP
	}
cQ:
	nR = m.G1
	if nR == 0 {
		goto cR
	}
	ic = cK
	eO = eE
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = eJ
	eU = eK
	eV = eL
	eW = eM
	eX = eN
cS:
	nS = m.G1
	if nS == 0 {
		goto cT
	}
	cL = ic
cU:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(eQ == 33) != 0 {
		goto cV
	}
cW:
	nW = m.G1
	if nW == 0 {
		goto cX
	}
	id = cL
	eY = eO
	eZ = eP
	e0 = eQ
	e1 = eR
	e2 = eS
	e3 = eT
	e4 = eU
	e5 = eV
	e6 = eW
	e7 = eX
cY:
	nX = m.G1
	if nX == 0 {
		goto cZ
	}
	cM = id
c0:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(e0 == 34) != 0 {
		goto c1
	}
c2:
	n1 = m.G1
	if n1 == 0 {
		goto c3
	}
	ie = cM
	e8 = eY
	e9 = eZ
	fa = e0
	fb = e1
	fc = e2
	fd = e3
	fe = e4
	ff = e5
	fg = e6
	fh = e7
c4:
	n2 = m.G1
	if n2 == 0 {
		goto c5
	}
	cN = ie
c6:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(fa == 35) != 0 {
		goto c7
	}
c8:
	n6 = m.G1
	if n6 == 0 {
		goto c9
	}
	ig = cN
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fc
	fn = fd
	fo = fe
	fp = ff
	fq = fg
	fr = fh
da:
	n7 = m.G1
	if n7 == 0 {
		goto db
	}
	cO = ig
dc:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(fk == 36) != 0 {
		goto dd
	}
de:
	ob = m.G1
	if ob == 0 {
		goto df
	}
	fs = cO
	cP = fi
	cQ = fj
	cR = fk
	bx = fl
	a7 = fm
	cS = fn
	cT = fo
	cU = fp
	cV = fq
	cW = fr
i:
	oc = m.G1
	if oc == 0 {
		goto dg
	}
	cX = fs
dh:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(cR == 37) != 0 {
		goto di
	}
dj:
	oh = m.G1
	if oh == 0 {
		goto dk
	}
	ih = cX
	ft = cP
	fu = cQ
	fv = cR
	fw = bx
	fx = a7
	fy = cS
	fz = cT
	fA = cU
	fB = cV
	fC = cW
dl:
	oi = m.G1
	if oi == 0 {
		goto dm
	}
	cY = ih
dn:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(fv == 38) != 0 {
		goto do
	}
dp:
	om = m.G1
	if om == 0 {
		goto dq
	}
	ac = cY
	ad = ft
	ae = fu
	af = fv
	ag = fw
	ah = fx
	ai = fy
	aj = fz
	ak = fA
	al = fB
	am = fC
b:
	on = m.G1
	if on == 0 {
		goto dr
	}
	fD = ac
ds:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(af == 39) != 0 {
		goto dt
	}
du:
	or = m.G1
	if or == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 40
	im = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(W)))
	io = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(W)+20))
	is = *(*int32)(unsafe.Add(a, uint32(W)+24))
	it = *(*int32)(unsafe.Add(a, uint32(W)+28))
	iu = *(*int32)(unsafe.Add(a, uint32(W)+32))
	iv = *(*int32)(unsafe.Add(a, uint32(W)+36))
	iw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = in
	fE = iw
	fF = io
	cZ = ip
	fG = iq
	a8 = ir
	fH = is
	fI = it
	by = iu
	C = iv
	goto v
a:
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = q
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 4
	ox = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+36)) = p
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 40
	m.StepsLeft = b
	return 0
w:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	D = iD
	goto x
y:
	iF = m.G0
	fJ = 32
	c0 = iF - fJ
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = t
	c1 = t + 12
	fK = t + 8
	iG = *(*int32)(unsafe.Add(a, uint32(fK)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if iH&fJ != 0 {
		goto dw
	}
	fL = c1
dx:
	x = fL
	K = c1
	z = c0
	A = iG
	c2 = fK
	goto z
dw:
	iI = *(*int32)(unsafe.Add(a, uint32(c1)))
	fL = iI
	goto dx
A:
	fN = 0
	iK = m.G1
	if iK == 2 {
		goto dy
	}
	bz = t
	fP = fN
dz:
	iR = m.G1
	if iR != 0 {
		goto dA
	}
	bA = 0
dB:
	iS = m.G1
	iT = m.G1
	if iT == 2 {
		goto dC
	}
	fQ = fN
dD:
	if base.B2i32(iS == 0)|base.B2i32(fQ == 0) != 0 {
		goto dE
	}
	c3 = bz
dF:
	i2 = m.G1
	if i2 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	je = m.G1
	if je == 1 {
		f = t
		g = x
		h = K
		i = cZ
		j = z
		k = a8
		l = A
		n = c2
		o = by
		p = C
		q = 0
		goto a
	}
	E = fT
	goto B
dH:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = bz
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = bA
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	fT = 0
	goto j
dy:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 8
	iO = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(fO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	bz = iP
	fP = iQ
	goto dz
dA:
	bA = fP
	goto dB
dC:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	fQ = iZ
	goto dD
dE:
	m.StepsLeft = b - 1
	i0 = Fn1944(m, bz)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto dH
	}
	c3 = i0
	goto dF
dG:
	if c3 < 0 {
		c4 = bA
		goto k
	}
	fR = c3 & 16777215
	i3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if i3 <= fR {
		c4 = bA
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(fR*12)+uint32(_consts[16])))
	c4 = i4
k:
	fT = c4
	goto j
C:
	jg = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = jg
	goto D
E:
	m.StepsLeft = b - 1
	ji = Fn5236(m, a9, x, 0, E)
	a = m.M
	b = m.StepsLeft
	fU = 1
	jj = m.G1
	if jj == fU {
		f = t
		g = x
		h = K
		i = a9
		j = z
		k = a8
		l = A
		n = E
		o = by
		p = C
		q = fU
		goto a
	}
	H = ji
	goto F
G:
	m.StepsLeft = b - 1
	jl = Fn1944(m, t)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		f = t
		g = x
		h = K
		i = a9
		j = z
		k = a8
		l = A
		n = E
		o = H
		p = C
		q = 2
		goto a
	}
	aJ = jl
	goto H
I:
	bB = a8
	goto J
K:
	if bB != 0 {
		ih = t
		ft = x
		fu = K
		fv = D
		fw = aJ
		fx = z
		fy = bB
		fz = A
		fA = E
		fB = H
		fC = C
		goto dl
	}
	ba = base.B2i32(uint32(aJ) < 3)
	goto L
M:
	if ba == 0 {
		goto dI
	}
dJ:
	fW = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = fW & 3145728
	bD = fW
	goto N
dI:
	c5 = 0
	if aJ < c5 {
		aZ = c5
		goto l
	}
	fV = aJ & 16777215
	jq = *(*int32)(unsafe.Add(a, _consts[15]))
	if jq <= fV {
		aZ = c5
		goto l
	}
	jr = *(*int32)(unsafe.Add(a, uint32(fV*12)+uint32(_consts[16])))
	aZ = jr
l:
	js = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if js != 1 {
		fs = t
		cP = x
		cQ = K
		cR = D
		bx = aZ
		a7 = z
		cS = ba
		cT = A
		cU = E
		cV = H
		cW = C
		goto i
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+71))))
	if jt&1 != 0 {
		fs = t
		cP = x
		cQ = K
		cR = D
		bx = aZ
		a7 = z
		cS = ba
		cT = A
		cU = E
		cV = H
		cW = C
		goto i
	}
	goto dJ
O:
	if bC != 0 {
		f5 = K
		ar = bC
		as = bD
		goto aa
	}
	fX = 127
	fY = int32(uint32(bD)>>22) & fX
	bE = fY
	bF = base.B2i32(fY != fX)
	goto P
Q:
	fZ = jv
	goto R
S:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(D == 3) != 0 {
		goto dK
	}
	f0 = bE
dL:
	bG = f0
	goto T
dK:
	m.StepsLeft = b - 1
	jx = Fn1944(m, t)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		f = t
		g = x
		h = K
		i = bE
		j = z
		k = bF
		l = A
		n = E
		o = H
		p = C
		q = 3
		goto a
	}
	f0 = jx
	goto dL
U:
	c6 = 0
	if bG < c6 {
		c7 = c6
		goto m
	}
	f1 = bG & 16777215
	jA = *(*int32)(unsafe.Add(a, _consts[15]))
	if jA <= f1 {
		c7 = c6
		goto m
	}
	jB = *(*int32)(unsafe.Add(a, uint32(f1*12)+uint32(_consts[16])))
	c7 = jB
m:
	jC = *(*int32)(unsafe.Add(a, uint32(t+8)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if jD&32 != 0 {
		goto dM
	}
	f2 = K
dN:
	bH = f2
	bI = c7
	bJ = jC
	goto V
dM:
	jE = *(*int32)(unsafe.Add(a, uint32(K)))
	f2 = jE
	goto dN
W:
	m.StepsLeft = b - 1
	jG = Fn5230(m, bH, bJ, bI)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		f = t
		g = x
		h = bH
		i = bI
		j = z
		k = bJ
		l = A
		n = E
		o = H
		p = C
		q = 4
		goto a
	}
	c8 = jG
	goto X
Y:
	jJ = *(*int32)(unsafe.Add(a, uint32(t)))
	f3 = c8 | jJ&-3145729
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	f4 = f3
	goto Z
ab:
	bK = f5
	goto ac
ad:
	if bK != 0 {
		ig = t
		fi = x
		fj = bK
		fk = D
		fl = ar
		fm = z
		fn = as
		fo = A
		fp = E
		fq = H
		fr = C
		goto da
	}
	bL = z + 12
	goto ae
af:
	m.StepsLeft = b - 1
	jN = Fn5298(m, t, bL)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		f = t
		g = x
		h = bL
		i = ar
		j = z
		k = as
		l = A
		n = E
		o = H
		p = C
		q = 5
		goto a
	}
	c9 = jN
	goto ag
ah:
	aK = c9
	goto ai
aj:
	if aK != 0 {
		ie = t
		e8 = x
		e9 = aK
		fa = D
		fb = ar
		fc = z
		fd = as
		fe = A
		ff = E
		fg = H
		fh = C
		goto c4
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	jR = base.B2i32(f6 < 2)
	if f6 < 2 {
		ac = jR
		ad = x
		ae = aK
		af = D
		ag = ar
		ah = z
		ai = as
		aj = A
		ak = E
		al = H
		am = C
		goto b
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	jS = base.B2i32(f7 != 34)
	if f7 != 34 {
		ac = jS
		ad = x
		ae = aK
		af = D
		ag = ar
		ah = z
		ai = as
		aj = A
		ak = E
		al = H
		am = C
		goto b
	}
	f8 = x + 1
	f9 = x + A
	da = f8
	bM = base.B2i32(uint32(f9) <= uint32(f8))
	db = f9
	goto ak
al:
	if bM != 0 {
		ia = da
		eu = bM
		ev = aK
		ew = D
		ex = db
		ey = z
		ez = as
		eA = A
		eB = E
		eC = H
		eD = C
		goto cG
	}
	ga = 0
	gb = ga
	gc = ga
	goto am
ao:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	O = X + 1
	bb = gg
	F = base.B2i32(gg == 92)
	goto ap
aq:
	if F != 0 {
		G = X
		y = O
		gS = bb
		goto aC
	}
	jW = base.B2i32(bb != 34)
	if bb != 34 {
		ch = X
		bq = O
		ci = jW
		cj = v
		ck = u
		cl = F
		goto bU
	}
	bc = base.B2i32(O == c)
	goto ar
as:
	if bc != 0 {
		gP = X
		gQ = O
		gR = bc
		goto aA
	}
	if c-O < 5 {
		ac = X
		ad = O
		ae = bc
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	aL = X + 5
	jY = *(*int32)(unsafe.Add(a, uint32(X+1)))
	if jY == 1886741550 {
		goto dO
	}
	I = O
dP:
	if c-I < 18 {
		ac = I
		ad = O
		ae = aL
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	oB = *(*int64)(unsafe.Add(a, uint32(I)))
	oC = *(*int64)(unsafe.Add(a, uint32(I+8)))
	oD = int64(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if oB^7304668598414304814|(oC^2911417083053957998)|(oD^34) != 0 {
		ac = I
		ad = O
		ae = aL
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	gh = v & 1
	if gh != 0 {
		hE = I
		eb = gh
		ec = aL
		ed = v
		ee = u
		ef = F
		goto bO
	}
	P = I + 17
	at = c - P
	gi = 0
	if P&3 == gi {
		goto n
	}
	if at == 0 {
		goto n
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if jZ == 34 {
		goto dQ
	}
	bd = at - 1
	gj = 0
	gk = base.B2i32(bd != gj)
	be = I + 18
	if be&3 == gj {
		Q = be
		R = bd
		au = gk
		goto d
	}
	if bd == 0 {
		Q = be
		R = bd
		au = gk
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if j0 == 34 {
		a0 = be
		a1 = bd
		goto f
	}
	bf = at - 2
	gl = 0
	gm = base.B2i32(bf != gl)
	bg = I + 19
	if bg&3 == gl {
		Q = bg
		R = bf
		au = gm
		goto d
	}
	if bf == 0 {
		Q = bg
		R = bf
		au = gm
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if j1 == 34 {
		a0 = bg
		a1 = bf
		goto f
	}
	gn = 3
	bh = at - gn
	gp = 0
	gq = base.B2i32(bh != gp)
	bi = I + 20
	if bi&gn == gp {
		Q = bi
		R = bh
		au = gq
		goto d
	}
	if bh == 0 {
		Q = bi
		R = bh
		au = gq
		goto d
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if j2 == 34 {
		a0 = bi
		a1 = bh
		goto f
	}
	gr = at - 4
	Q = I + 21
	R = gr
	au = base.B2i32(gr != 0)
d:
	if au == 0 {
		goto o
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if j3 == 34 {
		de = Q
		bO = R
		goto p
	}
	if uint32(R) < 4 {
		de = Q
		bO = R
		goto p
	}
	bN = Q
	dc = R
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	gs = j4 ^ 572662306
	gt = -2139062144
	if (16843008-gs|gs)&gt != gt {
		a0 = bN
		a1 = dc
		goto f
	}
	gu = 4
	gv = bN + gu
	dd = dc - gu
	if 3 < uint32(dd) {
		bN = gv
		dc = dd
		goto dR
	}
	de = gv
	bO = dd
p:
	if bO == 0 {
		goto o
	}
	a0 = de
	a1 = bO
f:
	bP = a0
	gw = a1
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if 34 == j5 {
		goto dT
	}
	gx = 1
	gy = gw - gx
	if gy != 0 {
		bP = bP + gx
		gw = gy
		goto dS
	}
o:
	Y = 0
dU:
	if Y == 0 {
		ac = Y
		ad = P
		ae = aL
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	if c-Y != 2 {
		ac = Y
		ad = P
		ae = aL
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if j6 != 34 {
		ac = Y
		ad = P
		ae = aL
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	gA = base.B2i32(gz != 41)
	if gz != 41 {
		ac = Y
		ad = P
		ae = gA
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = F
		goto b
	}
	Z = Y - P
	bQ = P
	bj = gA
	goto at
dO:
	I = aL
	goto dP
n:
	Q = P
	R = at
	au = base.B2i32(at != gi)
	goto d
dQ:
	a0 = P
	a1 = at
	goto f
dT:
	Y = bP
	goto dU
au:
	bR = 0
	j8 = m.G1
	if j8 == 2 {
		goto dV
	}
	gC = bR
	gD = bR
dW:
	kf = m.G1
	if kf == 2 {
		goto dX
	}
	gE = bR
dY:
	km = m.G1
	if km == 0 {
		goto dZ
	}
	a2 = gC
	df = gD
	gG = bR
d0:
	ko = m.G1
	if ko == 0 {
		goto d1
	}
	dh = df
d2:
	kr = m.G1
	gI = 0
	if base.B2i32(kr == gI)|base.B2i32(gE == gI) != 0 {
		goto d3
	}
	gJ = dh
d4:
	gK = gJ
d5:
	ku = m.G1
	if ku == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kE = m.G1
	if kE == 1 {
		f = Z
		g = bQ
		h = bj
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = F
		q = 6
		goto a
	}
	aM = gM
	goto av
dV:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 8
	kc = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(gB)))
	ke = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gC = ke
	gD = kd
	goto dW
d7:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = dh
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = a2
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 8
	gM = 0
	goto q
dX:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	gE = kl
	goto dY
dZ:
	kn = m.G0
	gF = kn + -64
	m.G0 = gF
	a2 = gF
	df = -1
	gG = base.B2i32(63 < Z)
	goto d0
d1:
	if gG != 0 {
		gK = df
		goto d5
	}
	kp = base.B2i32(Z == 0)
	if Z == 0 {
		dg = kp
		goto r
	}
	gH = base.B2i32(Z == 0)
	if Z == 0 {
		dg = gH
		goto r
	}
	base.MemoryCopy(m, a2, bQ, Z)
	dg = gH
r:
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+a2))) = uint8(kq)
	dh = dg
	goto d2
d3:
	m.StepsLeft = b - 1
	ks = Fn1945(m, a2)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto d7
	}
	gJ = ks
	goto d4
d6:
	m.G0 = a2 - -64
	gM = gK
	goto q
aw:
	gN = base.B2i32(aM < 0)
	if aM < 0 {
		hD = aM
		d6 = gN
		d7 = bj
		d8 = v
		d9 = u
		ea = F
		goto bI
	}
	di = gN
	goto ax
ay:
	m.StepsLeft = b - 1
	kH = Fn1971(m, e, aM)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = aM
		g = di
		h = bj
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = F
		q = 7
		goto a
	}
	gO = kH
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return e
aD:
	bS = gS
	goto aE
aF:
	if bS != 0 {
		hC = G
		d1 = y
		d2 = bS
		d3 = v
		d4 = u
		d5 = F
		goto bC
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	av = 10
	w = kM - 34
	goto aG
aH:
	switch w {
	case 0, 1, 58:
	default:
		br = G
		eg = y
		cm = av
		cn = r
		co = c
		cp = d
		cq = s
		cr = v
		cs = u
		bs = e
		ct = w
		goto bX
	case 63:
		dp = y
		goto aV
	case 64:
		do = y
		goto aT
	case 67:
		gU = y
		goto aX
	case 68:
		dm = y
		goto aP
	case 76:
		aw = y
		S = av
		goto c
	case 80:
		dk = y
		goto aL
	case 82:
		dl = y
		goto aN
	case 83:
		gX = y
		dr = av
		goto a4
	case 84:
		dn = y
		goto aR
	case 86:
		bt = G
		hH = y
		aP = av
		aQ = r
		ap = c
		L = d
		bu = s
		a5 = v
		aR = u
		ay = e
		aS = w
		goto b0
	}
	goto aI
aJ:
	gT = 1
	m.StepsLeft = b - 1
	kP = Fn5256(m, e, y, gT, 0)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == gT {
		f = G
		g = y
		h = av
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = w
		q = 8
		goto a
	}
	dj = kP
	goto aK
aM:
	aw = dk
	S = 13
	goto c
aO:
	aw = dl
	S = 9
	goto c
aQ:
	aw = dm
	S = 12
	goto c
aS:
	aw = dn
	S = 11
	goto c
aU:
	aw = do
	S = 8
	goto c
aW:
	aw = dp
	S = 7
	goto c
aY:
	gV = av
	goto aZ
a0:
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(S)
	bT = d + 20
	goto a1
a2:
	gW = 1
	m.StepsLeft = b - 1
	k1 = Fn5256(m, e, bT, gW, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == gW {
		f = G
		g = bT
		h = S
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = w
		q = 9
		goto a
	}
	dq = k1
	goto a3
a5:
	bU = gX
	goto a6
a7:
	if bU != 0 {
		hB = G
		dX = bU
		dY = dr
		dZ = v
		d0 = u
		goto bw
	}
	gY = G + 2
	bV = base.B2i32(uint32(c) <= uint32(gY))
	aN = gY
	goto a8
a9:
	if bV != 0 {
		hA = G
		dT = bV
		dU = aN
		dV = v
		dW = u
		goto bq
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if gZ == 0 {
		goto d8
	}
	ds = gZ
d9:
	bk = ds
	a3 = base.B2i32(ds == u)
	goto ba
d8:
	g0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[44])) = g0
	ds = g0
	goto d9
bb:
	g1 = k7
	goto bc
bd:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(r == 10) != 0 {
		goto ea
	}
	hc = u
eb:
	lI = m.G1
	if lI != 0 {
		goto ec
	}
	hd = bk
ed:
	J = hd
	goto be
ea:
	k9 = m.G1
	if k9 == 2 {
		goto ee
	}
	bl = e
	bm = bk
ef:
	lg = m.G1
	if lg == 2 {
		goto eg
	}
	dt = 0
eh:
	ln = m.G1
	if bm != 0 {
		goto ei
	}
	g3 = 1
ej:
	if g3 != 0 {
		goto ek
	}
	bW = bl
el:
	ls = m.G1
	if ls == 0 {
		goto em
	}
	dv = bm
en:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(dt == 1) != 0 {
		goto eo
	}
	g7 = bW
ep:
	lx = m.G1
	if lx == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lH = m.G1
	if lH == 1 {
		f = G
		g = bk
		h = aN
		i = c
		j = d
		k = s
		l = a3
		n = u
		o = e
		p = w
		q = 10
		goto a
	}
	hc = dw
	goto eb
ee:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 8
	ld = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(g2)))
	lf = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	bl = le
	bm = lf
	goto ef
s:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = ha
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = g8
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = g9
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 8
	dw = 0
	goto g
eg:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dt = lm
	goto eh
ei:
	g3 = ln
	goto ej
ek:
	lo = m.G1
	g4 = 0
	if base.B2i32(lo == g4)|base.B2i32(dt == g4) != 0 {
		goto er
	}
	du = bl
es:
	lr = m.G1
	if lr == 0 {
		goto et
	}
	bW = du
	goto el
er:
	g5 = 0
	m.StepsLeft = b - 1
	lp = Fn1971(m, bl, g5)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		g8 = bl
		g9 = bm
		ha = g5
		goto s
	}
	du = lp
	goto es
et:
	dw = du
	goto g
em:
	lt = *(*int32)(unsafe.Add(a, uint32(bm+68)))
	dv = lt & 16777215
	goto en
eo:
	m.StepsLeft = b - 1
	lv = Fn1971(m, bW, dv)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	lw = m.G1
	if lw == g6 {
		g8 = bW
		g9 = dv
		ha = g6
		goto s
	}
	g7 = lv
	goto ep
eq:
	dw = g7
	goto g
ec:
	hd = hc
	goto ed
bf:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	lK = base.B2i32(he != 123)
	if he != 123 {
		hU = G
		cD = lK
		U = aN
		aU = r
		aV = c
		N = d
		aW = s
		cE = a3
		aq = J
		az = e
		aX = w
		goto cq
	}
	hf = G + 3
	dx = hf
	bX = base.B2i32(uint32(c) <= uint32(hf))
	goto bg
bh:
	hg = lL
	goto bi
bj:
	B = dx
	hh = bX
	hi = aN
	hj = a3
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = m.G1
	if lM == 0 {
		goto ev
	}
	bn = hh
	bZ = hi
	ax = hj
ew:
	lN = m.G1
	if lN == 0 {
		goto ex
	}
	T = bn
	b1 = bZ
ey:
	lR = m.G1
	if lR == 0 {
		goto ez
	}
	b2 = b1
	aO = ax
eA:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(r == 11) != 0 {
		goto eB
	}
	ao = T
eC:
	lY = m.G1
	if lY != 0 {
		goto eD
	}
	b3 = base.B2i32(ao == 0)
eE:
	lZ = m.G1
	if lZ == 0 {
		goto eF
	}
	b4 = b3
eG:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(r == 12) != 0 {
		goto eH
	}
	hr = ao
eI:
	dD = hr
	hs = b4
eJ:
	l5 = m.G1
	if l5 == 0 {
		goto eK
	}
	dE = dD
	dF = hs
	dG = aO
eL:
	l7 = m.G1
	if l7 == 0 {
		goto eM
	}
	b5 = B
eN:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(r == 13) != 0 {
		goto eO
	}
eP:
	mb = m.G1
	if mb == 0 {
		goto eQ
	}
	ht = b5
	dH = dE
	dI = dF
	dJ = dG
eR:
	mc = m.G1
	if mc == 0 {
		goto eS
	}
	b6 = ht
eT:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(r == 14) != 0 {
		goto eU
	}
eV:
	mg = m.G1
	if mg == 0 {
		goto eW
	}
	hu = b6
	dK = dH
	dL = dI
	dM = dJ
eX:
	mh = m.G1
	if mh == 0 {
		goto eY
	}
	b7 = hu
eZ:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(r == 15) != 0 {
		goto e0
	}
e1:
	ml = m.G1
	if ml == 0 {
		goto e2
	}
	hv = b7
	dN = dK
	dO = dL
	dP = dM
e3:
	mm = m.G1
	if mm == 0 {
		goto e4
	}
	b8 = hv
e5:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(r == 16) != 0 {
		goto e6
	}
e7:
	mq = m.G1
	if mq == 0 {
		goto e8
	}
	bo = b8
	b9 = dN
	a4 = dO
	bp = dP
h:
	mr = m.G1
	if mr == 0 {
		goto e9
	}
	hx = bo
	hy = b9
fa:
	hz = hx
	dQ = hy
	dR = a4
	dS = bp
	goto bk
ev:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	hk = base.B2i32(bY != 125)
	if hk != 0 {
		bn = bY
		bZ = 1
		ax = base.B2i32(bY == 32)
		goto ew
	}
	hl = 1
	aY = bY
	aB = hk
	aC = r
	aa = c
	aD = d
	aE = 0
	aF = hl
	aG = J
	aH = e
	aI = w
	ab = B + hl
	goto e
ex:
	if ax != 0 {
		bo = B
		b9 = bn
		a4 = bZ
		bp = ax
		goto h
	}
	lO = base.B2i32(4294967291 <= uint32(base.I32_extend8_s(bn)-14))
	if 4294967291 <= uint32(base.I32_extend8_s(bn)-14) {
		bo = B
		b9 = lO
		a4 = bZ
		bp = ax
		goto h
	}
	dy = c - B
	dz = 0
	if dy == dz {
		goto fb
	}
	hm = dy
	b0 = B
	dA = dz
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(lP)+uint32(_consts[45]))))
	if 15 < uint32(hn) {
		dB = b0
		dC = dA
		goto t
	}
	ho = 1
	hp = dA<<4 | hn
	hq = hm - ho
	if hq != 0 {
		hm = hq
		b0 = b0 + ho
		dA = hp
		goto fc
	}
	dB = B + dy
	dC = hp
t:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = dB - B
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = dC
	b1 = base.B2i32(uint32(lQ-7) <= 4294967289)
	goto ey
fb:
	dB = B
	dC = dz
	goto t
ez:
	if b1 != 0 {
		dE = T
		dF = b1
		dG = ax
		goto eL
	}
	lS = base.B2i32(1114112 <= uint32(T))
	if 1114112 <= uint32(T) {
		ht = B
		dH = T
		dI = lS
		dJ = ax
		goto eR
	}
	lT = base.B2i32(T&2095104 == 55296)
	if T&2095104 == 55296 {
		hu = B
		dK = T
		dL = lT
		dM = ax
		goto eX
	}
	lU = *(*int32)(unsafe.Add(a, uint32(J+28)))
	b2 = d + 20
	aO = lU
	goto eA
eB:
	m.StepsLeft = b - 1
	lW = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, T, b2, J)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		f = B
		g = T
		h = b2
		i = c
		j = d
		k = s
		l = aO
		n = J
		o = e
		p = w
		q = 11
		goto a
	}
	ao = lW
	goto eC
eD:
	b3 = b2
	goto eE
eF:
	if b3 != 0 {
		dD = ao
		hs = b3
		goto eJ
	}
	l1 = base.B2i32(ao < 0)
	if ao < 0 {
		hv = B
		dN = ao
		dO = l1
		dP = aO
		goto e3
	}
	b4 = d + 20
	goto eG
eH:
	m.StepsLeft = b - 1
	l3 = Fn5256(m, e, b4, ao, 0)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		f = B
		g = ao
		h = b4
		i = c
		j = d
		k = s
		l = aO
		n = J
		o = e
		p = w
		q = 12
		goto a
	}
	hr = l3
	goto eI
eK:
	l6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bo = B
	b9 = dD
	a4 = l6
	bp = aO
	goto h
eM:
	l8 = *(*int32)(unsafe.Add(a, _consts[46]))
	b5 = l8
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn2311(m, b5, 16850278, 0)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		f = b5
		g = dE
		h = dF
		i = c
		j = d
		k = s
		l = dG
		n = J
		o = e
		p = w
		q = 13
		goto a
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	md = *(*int32)(unsafe.Add(a, _consts[46]))
	b6 = md
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn2311(m, b6, 16922977, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		f = b6
		g = dH
		h = dI
		i = c
		j = d
		k = s
		l = dJ
		n = J
		o = e
		p = w
		q = 14
		goto a
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	mi = *(*int32)(unsafe.Add(a, _consts[46]))
	b7 = mi
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn2311(m, b7, 16785940, 0)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		f = b7
		g = dK
		h = dL
		i = c
		j = d
		k = s
		l = dM
		n = J
		o = e
		p = w
		q = 15
		goto a
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = mn
	goto e5
e6:
	m.StepsLeft = b - 1
	Fn2311(m, b8, 16921771, 0)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		f = b8
		g = dN
		h = dO
		i = c
		j = d
		k = s
		l = dP
		n = J
		o = e
		p = w
		q = 16
		goto a
	}
	goto e7
e8:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	ca = bo + a4
	hw = base.B2i32(uint32(ca) < uint32(c))
	if uint32(ca) < uint32(c) {
		B = ca
		hh = hw
		hi = a4
		hj = bp
		goto eu
	}
	hx = ca
	hy = hw
	goto fa
bl:
	mt = *(*int32)(unsafe.Add(a, _consts[46]))
	cb = mt
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2311(m, cb, 16850301, 0)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		f = cb
		g = dQ
		h = dR
		i = c
		j = d
		k = s
		l = dS
		n = J
		o = e
		p = w
		q = 17
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	my = *(*int32)(unsafe.Add(a, _consts[46]))
	cc = my
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2311(m, cc, 16850278, 0)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		f = cc
		g = dT
		h = dU
		i = c
		j = d
		k = s
		l = dV
		n = dW
		o = e
		p = w
		q = 18
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	mD = *(*int32)(unsafe.Add(a, _consts[46]))
	cd = mD
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2311(m, cd, 16866195, 0)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		f = cd
		g = dX
		h = dY
		i = c
		j = d
		k = s
		l = dZ
		n = d0
		o = e
		p = w
		q = 19
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	mI = *(*int32)(unsafe.Add(a, _consts[46]))
	ce = mI
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn2311(m, ce, 16850329, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		f = ce
		g = d1
		h = d2
		i = c
		j = d
		k = s
		l = d3
		n = d4
		o = e
		p = d5
		q = 20
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	mN = *(*int32)(unsafe.Add(a, _consts[46]))
	cf = mN
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn2311(m, cf, 16851811, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		f = cf
		g = d6
		h = d7
		i = c
		j = d
		k = s
		l = d8
		n = d9
		o = e
		p = ea
		q = 21
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	mS = *(*int32)(unsafe.Add(a, _consts[46]))
	cg = mS
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn2311(m, cg, 16839562, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		f = cg
		g = eb
		h = ec
		i = c
		j = d
		k = s
		l = ed
		n = ee
		o = e
		p = ef
		q = 22
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	hF = 1
	m.StepsLeft = b - 1
	mX = Fn5256(m, e, ch, hF, 0)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == hF {
		f = ch
		g = bq
		h = ci
		i = c
		j = d
		k = s
		l = cj
		n = ck
		o = e
		p = cl
		q = 23
		goto a
	}
	hG = mX
	goto bW
bY:
	m.StepsLeft = b - 1
	m1 = Fn5256(m, bs, br, 2, 0)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		f = br
		g = eg
		h = cm
		i = co
		j = cp
		k = cq
		l = cr
		n = cs
		o = bs
		p = ct
		q = 24
		goto a
	}
	eh = m1
	goto bZ
b1:
	cu = hH
	goto b2
b3:
	if cu != 0 {
		hR = bt
		ek = cu
		el = bu
		em = a5
		goto b8
	}
	aT = bt + 2
	m6 = base.B2i32(uint32(ap) <= uint32(aT))
	if uint32(ap) <= uint32(aT) {
		hS = aT
		en = m6
		eo = bu
		ep = a5
		goto ce
	}
	hI = 2
	cv = aT
	ei = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[45]))))
	if 15 < uint32(hJ) {
		hN = cv
		hO = ei
		goto fe
	}
	hK = 1
	hL = ei<<4 | hJ
	hM = hI - hK
	if hM != 0 {
		hI = hM
		cv = cv + hK
		ei = hL
		goto fd
	}
	hN = bt + 4
	hO = hL
fe:
	*(*int32)(unsafe.Add(a, uint32(L+28))) = hN - aT
	*(*uint8)(unsafe.Add(a, uint32(L)+20)) = uint8(hO)
	hP = *(*int32)(unsafe.Add(a, uint32(L)+28))
	m8 = base.B2i32(hP != 2)
	if hP != 2 {
		hT = aT
		eq = m8
		er = bu
		es = a5
		goto ck
	}
	cw = aT
	cx = L + 20
	cy = 1
	cz = 0
	goto b4
b5:
	hQ = 1
	m.StepsLeft = b - 1
	na = Fn5256(m, ay, cx, hQ, 0)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == hQ {
		f = cw
		g = cx
		h = aP
		i = ap
		j = L
		k = cy
		l = cz
		n = aR
		o = ay
		p = aS
		q = 25
		goto a
	}
	ej = na
	goto b6
b7:
	nd = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aY = ej
	aB = aP
	aC = aQ
	aa = ap
	aD = L
	aE = cy
	aF = cz
	aG = aR
	aH = ay
	aI = aS
	ab = nd + cw
	goto e
b9:
	nf = *(*int32)(unsafe.Add(a, _consts[46]))
	cA = nf
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2311(m, cA, 16866195, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		f = cA
		g = ek
		h = aP
		i = ap
		j = L
		k = el
		l = em
		n = aR
		o = ay
		p = aS
		q = 26
		goto a
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	nk = *(*int32)(unsafe.Add(a, _consts[46]))
	cB = nk
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn2311(m, cB, 16850079, 0)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		f = cB
		g = en
		h = aP
		i = ap
		j = L
		k = eo
		l = ep
		n = aR
		o = ay
		p = aS
		q = 27
		goto a
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	np = *(*int32)(unsafe.Add(a, _consts[46]))
	cC = np
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn2311(m, cC, 16850079, 0)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		f = cC
		g = eq
		h = aP
		i = ap
		j = L
		k = er
		l = es
		n = aR
		o = ay
		p = aS
		q = 28
		goto a
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	hV = 4
	hW = hV
	cF = U
	et = 0
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(nu)+uint32(_consts[45]))))
	if 15 < uint32(hX) {
		h1 = cF
		bv = et
		goto fg
	}
	hY = 1
	hZ = et<<4 | hX
	h0 = hW - hY
	if h0 != 0 {
		hW = h0
		cF = cF + hY
		et = hZ
		goto ff
	}
	h1 = U + hV
	bv = hZ
fg:
	*(*int32)(unsafe.Add(a, uint32(N+28))) = h1 - U
	nv = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if nv != 4 {
		ib = bv
		eE = cD
		eF = U
		eG = aU
		eH = aV
		eI = N
		eJ = aW
		eK = cE
		eL = aq
		eM = az
		eN = aX
		goto cM
	}
	if bv&-2048 == 55296 {
		ic = bv
		eO = cD
		eP = U
		eQ = aU
		eR = aV
		eS = N
		eT = aW
		eU = cE
		eV = aq
		eW = az
		eX = aX
		goto cS
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	cG = bv
	cH = N + 20
	a6 = nw
	goto cs
ct:
	m.StepsLeft = b - 1
	ny = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, cG, cH, aq)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		f = cG
		g = cH
		h = U
		i = aV
		j = N
		k = aW
		l = a6
		n = aq
		o = az
		p = aX
		q = 29
		goto a
	}
	aA = ny
	goto cu
cv:
	bw = cH
	goto cw
cx:
	if bw != 0 {
		h3 = aA
		h4 = bw
		goto cB
	}
	if aA < 0 {
		id = aA
		eY = bw
		eZ = U
		e0 = aU
		e1 = aV
		e2 = N
		e3 = aW
		e4 = a6
		e5 = aq
		e6 = az
		e7 = aX
		goto cY
	}
	cI = N + 20
	goto cy
cz:
	m.StepsLeft = b - 1
	nD = Fn5256(m, az, cI, aA, 0)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = aA
		g = cI
		h = U
		i = aV
		j = N
		k = aW
		l = a6
		n = aq
		o = az
		p = aX
		q = 30
		goto a
	}
	h2 = nD
	goto cA
cC:
	h5 = aW
	h6 = a6
	h7 = h3
	goto cD
cE:
	h8 = base.B2i32(uint32(ab) < uint32(aa))
	if uint32(ab) < uint32(aa) {
		X = ab
		gd = h8
		ge = aB
		r = aC
		c = aa
		d = aD
		s = aE
		v = aF
		u = aG
		e = aH
		gf = aI
		goto an
	}
	h9 = h8
	goto cF
cH:
	nJ = *(*int32)(unsafe.Add(a, _consts[46]))
	cJ = nJ
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn2311(m, cJ, 16838609, 0)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		f = cJ
		g = eu
		h = ev
		i = ex
		j = ey
		k = ez
		l = eA
		n = eB
		o = eC
		p = eD
		q = 31
		goto a
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	nO = *(*int32)(unsafe.Add(a, _consts[46]))
	cK = nO
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn2311(m, cK, 16850278, 0)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		f = cK
		g = eE
		h = eF
		i = eH
		j = eI
		k = eJ
		l = eK
		n = eL
		o = eM
		p = eN
		q = 32
		goto a
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	nT = *(*int32)(unsafe.Add(a, _consts[46]))
	cL = nT
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn2311(m, cL, 16785940, 0)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = cL
		g = eO
		h = eP
		i = eR
		j = eS
		k = eT
		l = eU
		n = eV
		o = eW
		p = eX
		q = 33
		goto a
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = nY
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn2311(m, cM, 16921771, 0)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		f = cM
		g = eY
		h = eZ
		i = e1
		j = e2
		k = e3
		l = e4
		n = e5
		o = e6
		p = e7
		q = 34
		goto a
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	n3 = *(*int32)(unsafe.Add(a, _consts[46]))
	cN = n3
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2311(m, cN, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		f = cN
		g = e8
		h = e9
		i = fb
		j = fc
		k = fd
		l = fe
		n = ff
		o = fg
		p = fh
		q = 35
		goto a
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	n8 = *(*int32)(unsafe.Add(a, _consts[46]))
	cO = n8
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn2311(m, cO, 16867387, 0)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		f = cO
		g = fi
		h = fj
		i = fl
		j = fm
		k = fn
		l = fo
		n = fp
		o = fq
		p = fr
		q = 36
		goto a
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	od = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = od
	oe = *(*int32)(unsafe.Add(a, _consts[47]))
	cX = oe
	goto dh
di:
	m.StepsLeft = b - 1
	Fn2311(m, cX, 16805683, a7)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		f = cX
		g = cP
		h = cQ
		i = bx
		j = a7
		k = cS
		l = cT
		n = cU
		o = cV
		p = cW
		q = 37
		goto a
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	oj = *(*int32)(unsafe.Add(a, _consts[3]))
	cY = oj
	goto dn
do:
	m.StepsLeft = b - 1
	Fn2311(m, cY, 16792988, 0)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		f = cY
		g = ft
		h = fu
		i = fw
		j = fx
		k = fy
		l = fz
		n = fA
		o = fB
		p = fC
		q = 38
		goto a
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	oo = *(*int32)(unsafe.Add(a, _consts[46]))
	fD = oo
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn2311(m, fD, 16828132, 0)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		f = fD
		g = ad
		h = ae
		i = ag
		j = ah
		k = ai
		l = aj
		n = ak
		o = al
		p = am
		q = 39
		goto a
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, kP, kQ, kR, kS, kT, ac, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, la, lb, iu, G, cn, h, as, iv, N int32
	var a4, al, a5, O, ee, H, a6, T, an, af, ap, lc, ld, le, lf, lg int32
	var lh, li, i, lj, lk, iw, bP, c, ll, ix, lm, ln, lo, lp, lq, lr int32
	var ls, co, lt, lu, lv, lw, lx, ly, lz, lA, iy, lB, lC, iz, lD, lE int32
	var lF, lG, lH, lI, iA, lJ, lK, lL, lM, lN, iB, lO, e, lP, lQ, cp int32
	var iC, lR, iD, lS, lT, lU, lV, lW, iE, lX, lY, cq, iF, lZ, cr, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, iG, md, me, ef, mf, iH, mg, mh, eg int32
	var mi, mj, mk, ml, mm, mn, iI, mo, mp, mq, iJ, iK, mr, bQ, ms, mt int32
	var bR, mu, mv, iL, iM, iN, mw, mx, cs, ct, g, d, cu, f, my, iO int32
	var eh, ei, mz, mA, mB, mC, mD, mE, mF, mG, cv, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, iP, iQ, mP, mQ, iR, mR, mS, mT, mU, mV, mW, iS, mX int32
	var mY, mZ, m0, m1, iT, m2, iU, ej, j, m3, bS, iV, m4, bT, iW, m5 int32
	var cw, bU, m6, iX, m7, m8, k, m9, na, ek, cx, aE, bV, el, em, nb int32
	var cy, aF, K, ag, nc, nd, ne, F, nf, ng, bW, nh, cz, bX, ni, nj int32
	var nk, J, nl, nm, aG, a7, nn, aH, iY, iZ, i0, en, i1, i2, cA, cB int32
	var Q, eo, no, np, nq, U, nr, ns, i3, a8, cC, nt, aI, ep, nu, i4 int32
	var i5, nv, cD, cE, eq, er, nw, nx, ny, es, bY, i6, bZ, nz, cF, b0 int32
	var nA, nB, nC, ah, nD, nE, i7, a9, cG, nF, aJ, et, nG, i8, i9, nH int32
	var cH, cI, eu, ev, nI, nJ, nK, ew, aq, ja, ex, nL, cJ, aK, nM, nN int32
	var nO, ao, nP, nQ, b1, nR, ey, aL, nS, b2, nT, aM, nU, ba, nV, ez int32
	var cK, cL, cM, cN, bb, nW, nX, nY, aN, nZ, bc, n0, n1, jb, cO, eA int32
	var jc, jd, je, jf, eB, eC, eD, eE, eF, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, n2, n3, c3, n4, n5, n6, b3, b4, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, n7, n8, c4, c5 int32
	var n9, oa, ob, jg, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, oc, od, c6, oe, of, og, c7, jh, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, oh, oi, oj, c8, c9, ok, ol, om, ji int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, on, oo int32
	var da, op, oq, or, jj, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, os, ot, db, ou, ov, ow, jk, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, ox, oy, dc, oz int32
	var oA, oB, fR, jl, fS, fT, fU, bq, fV, b5, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, oC, oD, dd, de, oE, oF, oG, jm, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, oH int32
	var oI, df, oJ, oK, oL, gq, jn, gr, gs, gt, br, gu, b6, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, oM, oN, dg, dh, oO, oP, oQ, jo int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, oR, oS, di, oT, oU, oV, b7, bs, aO, aP, az, at, aQ, aw int32
	var aA, aR, aS, aT, aB, aU, aV, aW, aX, aY, aZ, oW, jp, oX, oY, oZ int32
	var o0, o1, jq, o2, o3, dj, jr, o4, dk, o5, o6, o7, o8, o9, pa, pb int32
	var pc, js, pd, pe, gY, pf, jt, pg, ph, gZ, pi, pj, pk, pl, pm, pn int32
	var ju, po, pp, pq, jv, pr, dl, ps, pt, pu, dm, pv, pw, jw, jx, px int32
	var dn, do, py, pz, pA, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var b8, bE, b9, bF, bG, bH, bI, bJ, pB, jy, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, g0, dA, g1, dB, g2, dC, dD, dE, pC, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, pD, dF, jz, jA, jB, jC, ar, ai, a0, av, aC, L, X, a1 int32
	var I, P, a2, R, V, Y, W, Z, aa, ab, S, pE, ca, jD, dG, jE int32
	var hn, jF, aD, ho, hp, jG, a3, jH, cb, jI, hq, jJ, cc, dH, dI, dJ int32
	var dK, hr, aj, ad, pF, dL, hs, dM, jK, jL, ht, jM, jN, dN, hu, au int32
	var pG, cd, ce, pH, pI, pJ, pK, pL, pM, hv, pN, pO, pP, dO, hw, dP int32
	var pQ, pR, pS, pT, pU, pV, pW, hx, pX, jO, pY, pZ, dQ, p0, jP, p1 int32
	var p2, jQ, jR, p3, p4, p5, p6, p7, p8, hy, p9, qa, qb, jS, qc, hz int32
	var qd, jT, hA, hB, qe, jU, jV, jW, hC, ax, qf, qg, jX, dR, ay, qh int32
	var dS, qi, qj, qk, ql, qm, qn, jY, qo, qp, dT, hD, qq, qr, qs, qt int32
	var qu, qv, qw, qx, jZ, qy, qz, j0, qA, qB, qC, qD, qE, qF, qG, j1 int32
	var qH, qI, qJ, j2, qK, dU, qL, qM, qN, hE, qO, cf, qP, dV, qQ, qR int32
	var qS, qT, qU, qV, j3, qW, qX, dW, hF, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, j4, q6, q7, j5, q8, q9, ra, rb, rc, rd, re, j6, rf, rg, rh int32
	var j7, ri, dX, rj, j8, rk, rl, rm, rn, ro, hG, rp, rq, rr, dY, hH int32
	var j9, rs, rt, ru, rv, rw, rx, ry, ka, rz, rA, hI, rB, kb, rC, rD int32
	var kc, rE, rF, rG, rH, rI, rJ, rK, hJ, rL, rM, rN, kd, rO, ke, cg int32
	var rP, kf, hK, bK, bL, bM, rQ, rR, rS, rT, rU, rV, rW, rX, hL, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, kg, kh, r6, r7, r8, r9, sa, hM, sb int32
	var sc, sd, dZ, hN, ki, se, sf, sg, sh, si, sj, sk, kj, sl, sm, hO int32
	var sn, kk, kl, so, sp, km, sq, sr, ss, st, su, sv, sw, hP, sx, sy int32
	var sz, kn, sA, ko, sB, sC, sD, sE, sF, sG, kp, sH, sI, sJ, sK, sL int32
	var kq, sM, bN, sN, kr, d0, bO, sO, sP, sQ, ks, sR, sS, ch, sT, kt int32
	var sU, sV, sW, sX, sY, hQ, sZ, s0, s1, hR, hS, ku, s2, s3, s4, s5 int32
	var s6, s7, s8, hT, s9, ta, d1, d2, d3, tb, kv, tc, td, kw, te, d4 int32
	var tf, hU, tg, th, kx, ti, ky, kz, tj, tk, tl, tm, tn, to, hV, tp int32
	var tq, tr, kA, ts, d5, tt, tu, tv, tw, tx, ty, tz, tA, hW, tB, tC int32
	var tD, tE, tF, tG, tH, tI, kB, tJ, tK, tL, tM, tN, tO, tP, kC, tQ int32
	var tR, tS, tT, tU, tV, tW, kD, hX, hY, hZ, h0, h1, tX, tY, d6, tZ int32
	var t0, t1, h2, h3, h4, h5, h6, d7, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, d8, t2, kE, ik, d9, il, ea, im, ak, in, io, ip int32
	var eb, iq, ci, ir, cj, is, ck, cl, cm, it, t3, ec, t4, kF, t5, kG int32
	var kH, kI, kJ, kK, kL, ed, t6, t7, t8, kM, kN, kO, t9, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var ua, ub, uc, ud, ue, uf, ae, ug, uh, ui int32
	var uj, uk, ul int64
	am = 0
	kP = m.G1
	if kP == 2 {
		goto F
	}
	iu = l0
	G = l1
	cn = l2
	h = l3
	as = l4
	iv = am
	N = am
	a4 = am
	al = am
	a5 = am
	O = am
	ee = am
	H = am
	a6 = am
	T = am
	an = am
	af = am
	ap = am
G:
	lc = m.G1
	if lc == 2 {
		goto H
	}
	i = am
I:
	lj = m.G1
	if lj == 0 {
		goto J
	}
	bP = iu
	c = iv
K:
	ll = m.G1
	ix = 0
	if base.B2i32(ll == ix)|base.B2i32(i == ix) != 0 {
		goto L
	}
	e = ee
M:
	lP = m.G1
	lQ = m.G1
	if lQ != 0 {
		goto N
	}
	cp = base.B2i32(e == 2)
O:
	if cp != 0 {
		goto P
	}
	iC = 1
Q:
	if iC != 0 {
		goto R
	}
	kN = bP
	kO = c
S:
	t9 = m.G1
	if t9 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 72
	kT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(ac)))
	kV = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kX = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	kY = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	k2 = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	k3 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	k4 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	k7 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	k8 = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	k9 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	la = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	lb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iu = kU
	G = lb
	cn = kV
	h = kW
	as = kX
	iv = kY
	N = kZ
	a4 = k0
	al = k1
	a5 = k2
	O = k3
	ee = k4
	H = k6
	a6 = k5
	T = k7
	an = k8
	af = k9
	ap = la
	goto G
a:
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = E
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 4
	uf = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = D
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 72
	m.StepsLeft = b
	return 0
H:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	i = li
	goto I
J:
	lk = m.G0
	iw = lk - 176
	m.G0 = iw
	bP = 2
	c = iw
	goto K
L:
	lm = m.G1
	if lm == 2 {
		goto U
	}
	co = cn
V:
	lt = m.G1
	lu = m.G1
	if lu == 2 {
		goto W
	}
	iy = 0
X:
	if base.B2i32(lt == 0)|base.B2i32(iy == 0) != 0 {
		goto Y
	}
	iz = co
Z:
	lD = m.G1
	if lD == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lO = m.G1
	if lO == 1 {
		l = bP
		n = G
		o = cn
		p = h
		q = as
		r = c
		s = N
		t = a4
		u = al
		v = a5
		w = O
		x = ee
		y = H
		z = a6
		A = T
		B = an
		C = af
		D = ap
		E = 0
		goto a
	}
	e = iB
	goto M
U:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	co = ls
	goto V
ab:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = 0
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	iA = 4
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + iA
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = co
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + iA
	iB = 0
	goto g
W:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	iy = lA
	goto X
Y:
	m.StepsLeft = b - 1
	lB = Fn4073(m, co, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		goto ab
	}
	iz = lB
	goto Z
aa:
	iB = iz
	goto g
N:
	cp = cn
	goto O
P:
	iC = lP
	goto Q
R:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(i == 1) != 0 {
		goto ac
	}
	bQ = bP
ad:
	ms = m.G1
	if ms == 0 {
		goto ae
	}
	bR = cp
af:
	mu = m.G1
	if mu == 0 {
		goto ag
	}
	ct = bQ
	g = bR
	d = a4
	cu = a5
	f = a6
ah:
	my = m.G1
	if my == 0 {
		goto ai
	}
	ei = ct
aj:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(i == 2) != 0 {
		goto ak
	}
	iU = cu
al:
	ej = ei
	j = iU
h:
	m3 = m.G1
	if m3 == 0 {
		goto am
	}
	cw = ej
	bU = as
an:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(i == 3) != 0 {
		goto ao
	}
	k = ap
ap:
	m9 = m.G1
	if m9 == 0 {
		goto aq
	}
	cy = cw
	aF = bU
	K = al
	ag = an
ar:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(i == 4) != 0 {
		goto as
	}
	F = af
at:
	nf = m.G1
	if nf == 0 {
		goto au
	}
	cz = cy
	bX = aF
av:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(i == 5) != 0 {
		goto aw
	}
	J = T
ax:
	nl = m.G1
	if nl == 0 {
		goto ay
	}
	cA = cz
	cB = bX
	Q = N
	eo = O
az:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(i == 6) != 0 {
		goto aA
	}
	U = eo
aB:
	nr = m.G1
	if nr == 0 {
		goto aC
	}
	a8 = cA
	cC = cB
aD:
	nt = m.G1
	if nt == 0 {
		goto aE
	}
	cD = a8
	cE = G
	eq = cC
	er = H
aF:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(i == 7) != 0 {
		goto aG
	}
aH:
	ny = m.G1
	if ny == 0 {
		goto aI
	}
	es = cD
	bY = cE
	i6 = eq
	bZ = er
aJ:
	nz = m.G1
	if nz == 0 {
		goto aK
	}
	cF = es
	b0 = i6
aL:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(i == 8) != 0 {
		goto aM
	}
	ah = ag
aN:
	nD = m.G1
	if nD == 0 {
		goto aO
	}
	a9 = cF
	cG = b0
aP:
	nF = m.G1
	if nF == 0 {
		goto aQ
	}
	cH = a9
	cI = bY
	eu = cG
	ev = bZ
aR:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(i == 9) != 0 {
		goto aS
	}
aT:
	nK = m.G1
	if nK == 0 {
		goto aU
	}
	ew = cH
	aq = cI
	ja = eu
	ex = ev
aV:
	nL = m.G1
	if nL == 0 {
		goto aW
	}
	cJ = ew
	aK = ja
aX:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(i == 10) != 0 {
		goto aY
	}
	ao = ex
aZ:
	nP = m.G1
	if nP == 0 {
		goto a0
	}
	cK = cJ
	cL = aK
	cM = Q
	cN = K
	bb = j
a1:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(i == 11) != 0 {
		goto a2
	}
	aN = cL
a3:
	nZ = m.G1
	if nZ == 0 {
		goto a4
	}
	eF = cK
	cP = aq
	cQ = g
	cR = aN
	cS = cM
	cT = d
	cU = cN
	cV = bb
	cW = U
	cX = ao
	cY = f
	cZ = J
	c0 = ah
	c1 = F
	c2 = k
i:
	n2 = m.G1
	if n2 == 0 {
		goto a5
	}
	c3 = eF
a6:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(i == 12) != 0 {
		goto a7
	}
a8:
	n6 = m.G1
	if n6 == 0 {
		goto a9
	}
	b3 = c3
	b4 = cP
	bd = cQ
	be = cR
	bf = cS
	bg = cT
	bh = cU
	bi = cV
	bj = cW
	bk = cX
	bl = cY
	bm = cZ
	bn = c0
	bo = c1
	bp = c2
c:
	n7 = m.G1
	if n7 == 0 {
		goto ba
	}
	c4 = b3
	c5 = b4
bb:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(i == 13) != 0 {
		goto bc
	}
bd:
	ob = m.G1
	if ob == 0 {
		goto be
	}
	jg = c4
	eG = c5
	eH = bd
	eI = be
	eJ = bf
	eK = bg
	eL = bh
	eM = bi
	eN = bj
	eO = bk
	eP = bl
	eQ = bm
	eR = bn
	eS = bo
	eT = bp
bf:
	oc = m.G1
	if oc == 0 {
		goto bg
	}
	c6 = jg
bh:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(i == 14) != 0 {
		goto bi
	}
bj:
	og = m.G1
	if og == 0 {
		goto bk
	}
	c7 = c6
	jh = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
	e5 = eS
	e6 = eT
bl:
	oh = m.G1
	if oh == 0 {
		goto bm
	}
	c8 = c7
	c9 = jh
bn:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(i == 15) != 0 {
		goto bo
	}
bp:
	om = m.G1
	if om == 0 {
		goto bq
	}
	ji = c8
	e7 = c9
	e8 = eU
	e9 = eV
	fa = eW
	fb = eX
	fc = eY
	fd = eZ
	fe = e0
	ff = e1
	fg = e2
	fh = e3
	fi = e4
	fj = e5
	fk = e6
br:
	on = m.G1
	if on == 0 {
		goto bs
	}
	da = ji
bt:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(i == 16) != 0 {
		goto bu
	}
bv:
	or = m.G1
	if or == 0 {
		goto bw
	}
	jj = da
	fl = e7
	fm = e8
	fn = e9
	fo = fa
	fp = fb
	fq = fc
	fr = fd
	fs = fe
	ft = ff
	fu = fg
	fv = fh
	fw = fi
	fx = fj
	fy = fk
bx:
	os = m.G1
	if os == 0 {
		goto by
	}
	db = jj
bz:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(i == 17) != 0 {
		goto bA
	}
bB:
	ow = m.G1
	if ow == 0 {
		goto bC
	}
	jk = db
	fz = fl
	fA = fm
	fB = h
	fC = fn
	fD = c
	fE = i
	fF = fo
	fG = fp
	fH = fq
	fI = fr
	fJ = fs
	fK = e
	fL = ft
	fM = fu
	fN = fv
	fO = fw
	fP = fx
	fQ = fy
bD:
	ox = m.G1
	if ox == 0 {
		goto bE
	}
	dc = jk
bF:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(fE == 18) != 0 {
		goto bG
	}
bH:
	oB = m.G1
	if oB == 0 {
		goto bI
	}
	fR = dc
	jl = fz
	fS = fA
	fT = fB
	fU = fC
	bq = fD
	fV = fE
	b5 = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fK
	f1 = fL
	f2 = fM
	f3 = fN
	f4 = fO
	f5 = fP
	f6 = fQ
bJ:
	oC = m.G1
	if oC == 0 {
		goto bK
	}
	dd = fR
	de = jl
bL:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(fV == 19) != 0 {
		goto bM
	}
bN:
	oG = m.G1
	if oG == 0 {
		goto bO
	}
	jm = dd
	f7 = de
	f8 = fS
	f9 = fT
	ga = fU
	gb = bq
	gc = fV
	gd = b5
	ge = fW
	gf = fX
	gg = fY
	gh = fZ
	gi = f0
	gj = f1
	gk = f2
	gl = f3
	gm = f4
	gn = f5
	gp = f6
bP:
	oH = m.G1
	if oH == 0 {
		goto bQ
	}
	df = jm
bR:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(gc == 20) != 0 {
		goto bS
	}
bT:
	oL = m.G1
	if oL == 0 {
		goto bU
	}
	gq = df
	jn = f7
	gr = f8
	gs = f9
	gt = ga
	br = gb
	gu = gc
	b6 = gd
	gv = ge
	gw = gf
	gx = gg
	gy = gh
	gz = gi
	gA = gj
	gB = gk
	gC = gl
	gD = gm
	gE = gn
	gF = gp
bV:
	oM = m.G1
	if oM == 0 {
		goto bW
	}
	dg = gq
	dh = jn
bX:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(gu == 21) != 0 {
		goto bY
	}
bZ:
	oQ = m.G1
	if oQ == 0 {
		goto b0
	}
	jo = dg
	gG = dh
	gH = gr
	gI = gs
	gJ = gt
	gK = br
	gL = gu
	gM = b6
	gN = gv
	gO = gw
	gP = gx
	gQ = gy
	gR = gz
	gS = gA
	gT = gB
	gU = gC
	gV = gD
	gW = gE
	gX = gF
b1:
	oR = m.G1
	if oR == 0 {
		goto b2
	}
	di = jo
b3:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(gL == 22) != 0 {
		goto b4
	}
b5:
	oV = m.G1
	if oV == 0 {
		goto b6
	}
	b7 = di
	bs = gG
	aO = gH
	aP = gI
	az = gJ
	at = gK
	aQ = gL
	aw = gM
	aA = gN
	aR = gO
	aS = gP
	aT = gQ
	aB = gR
	aU = gS
	aV = gT
	aW = gU
	aX = gV
	aY = gW
	aZ = gX
e:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(aQ == 23) != 0 {
		goto b7
	}
	dl = b7
b8:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(aQ == 24) != 0 {
		goto b9
	}
	dm = dl
ca:
	pv = m.G1
	if pv == 0 {
		goto cb
	}
	dn = dm
	do = bs
cc:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(aQ == 25) != 0 {
		goto cd
	}
ce:
	pA = m.G1
	if pA == 0 {
		goto cf
	}
	bt = dn
	bu = do
	bv = aO
	bw = aP
	bx = az
	by = at
	bz = aQ
	bA = aw
	bB = aA
	bC = aR
	bD = aS
	b8 = aT
	bE = aB
	b9 = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
d:
	pB = m.G1
	if pB == 0 {
		goto cg
	}
	dp = bt
	dq = bu
	dr = bv
	ds = bw
	dt = bx
	du = by
	dv = bz
	dw = bA
	dx = bB
	dy = bC
	dz = bD
	g0 = b8
	dA = bE
	g1 = b9
	dB = bF
	g2 = bG
	dC = bH
	dD = bI
	dE = bJ
j:
	pC = m.G1
	if pC == 0 {
		goto ch
	}
	g4 = dp
	g5 = dq
	g6 = dr
	g7 = ds
	g8 = dt
	g9 = du
	ha = dv
	hb = dw
	hc = dx
	hd = dy
	he = dz
	hf = g0
	hg = dA
	hh = g1
	hi = dB
	hj = g2
	hk = dC
	hl = dD
	hm = dE
k:
	pD = m.G1
	if pD == 0 {
		goto ci
	}
	jz = hf
	jA = hh
	jB = hj
	jC = hl
cj:
	ar = g4
	ai = g5
	a0 = g6
	av = g7
	aC = g8
	L = g9
	X = ha
	a1 = hb
	I = hc
	P = hd
	a2 = he
	R = jz
	V = hg
	Y = jA
	W = hi
	Z = jB
	aa = hk
	ab = jC
	S = hm
b:
	pE = m.G1
	if pE == 0 {
		goto ck
	}
	dJ = ar
	dK = a0
	hr = aC
	aj = a1
	ad = a2
cl:
	pF = m.G1
	if pF == 0 {
		goto cm
	}
	dN = dJ
	hu = dK
	au = hr
cn:
	pG = m.G1
	if pG == 0 {
		goto co
	}
	cd = dN
	ce = hu
cp:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(X == 26) != 0 {
		goto cq
	}
	hz = av
cr:
	qd = m.G1
	if qd == 0 {
		jW = cd
		hC = ce
		ax = hz
		goto cs
	}
	jT = cd
	hA = ce
	hB = hz
ct:
	qe = m.G1
	if qe == 0 {
		goto cu
	}
	jV = jT
cv:
	jW = jV
	hC = hA
	ax = hB
cs:
	qf = m.G1
	if qf == 0 {
		goto cw
	}
	dR = jW
	ay = hC
cx:
	qh = m.G1
	if qh == 0 {
		goto cy
	}
	dS = dR
cz:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(X == 27) != 0 {
		goto cA
	}
	dU = dS
cB:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(X == 28) != 0 {
		goto cC
	}
	hE = dU
cD:
	qO = m.G1
	if qO == 0 {
		cg = hE
		goto cE
	}
	cf = hE
cF:
	qP = m.G1
	if qP == 0 {
		goto cG
	}
	dV = cf
cH:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(X == 29) != 0 {
		goto cI
	}
	dX = dV
cJ:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(X == 30) != 0 {
		goto cK
	}
	ke = dX
cL:
	cg = ke
cE:
	rP = m.G1
	if rP == 0 {
		goto cM
	}
	hK = cg
	bK = ay
	bL = ax
	bM = au
cN:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(X == 31) != 0 {
		goto cO
	}
	bN = hK
cP:
	sN = m.G1
	if sN == 0 {
		goto cQ
	}
	d0 = ai
	bO = L
cR:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(X == 32) != 0 {
		goto cS
	}
	ks = d0
cT:
	sR = m.G1
	if sR == 0 {
		goto cU
	}
	ch = ks
cV:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(X == 33) != 0 {
		goto cW
	}
	d5 = bN
cX:
	tt = m.G1
	if base.B2i32(tt == 0)|base.B2i32(X == 34) != 0 {
		goto cY
	}
cZ:
	tW = m.G1
	if tW == 0 {
		goto c0
	}
	kD = d5
	hX = ch
	hY = bK
	hZ = bL
	h0 = bM
	h1 = bO
c1:
	tX = m.G1
	if tX == 0 {
		goto c2
	}
	d6 = kD
c3:
	tZ = m.G1
	if base.B2i32(tZ == 0)|base.B2i32(X == 35) != 0 {
		goto c4
	}
c5:
	t1 = m.G1
	if t1 == 0 {
		goto c6
	}
	h2 = d6
	h3 = hX
	h4 = hY
	h5 = hZ
	h6 = h0
	d7 = h1
	h7 = X
	h8 = aj
	h9 = I
	ia = P
	ib = ad
	ic = R
	id = V
	ie = Y
	ig = W
	ih = Z
	ii = aa
	ij = ab
	d8 = S
l:
	t2 = m.G1
	if t2 == 0 {
		goto c7
	}
	kE = ia
c8:
	ik = h2
	d9 = h3
	il = h4
	ea = h5
	im = h6
	ak = d7
	in = h7
	io = h8
	ip = h9
	eb = kE
	iq = ib
	ci = ic
	ir = id
	cj = ie
	is = ig
	ck = ih
	cl = ii
	cm = ij
	it = d8
m:
	t3 = m.G1
	if t3 == 0 {
		goto c9
	}
	ed = ik
da:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(in == 36) != 0 {
		goto db
	}
	kM = ed
dc:
	kN = kM
	kO = ak
	goto S
ac:
	iD = 0
	lS = m.G1
	if lS == 2 {
		goto dd
	}
	cq = e
	iF = iD
de:
	lZ = m.G1
	if lZ != 0 {
		goto df
	}
	cr = 0
dg:
	l5 = m.G1
	l6 = m.G1
	if l6 == 2 {
		goto dh
	}
	iG = iD
di:
	if base.B2i32(l5 == 0)|base.B2i32(iG == 0) != 0 {
		goto dj
	}
	ef = cq
dk:
	mf = m.G1
	if mf == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iK = 1
	mr = m.G1
	if mr == iK {
		l = bP
		n = G
		o = cp
		p = h
		q = as
		r = c
		s = N
		t = a4
		u = al
		v = a5
		w = O
		x = e
		y = H
		z = a6
		A = T
		B = an
		C = af
		D = ap
		E = iK
		goto a
	}
	bQ = iJ
	goto ad
dm:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = 0
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = cq
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = cr
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 8
	iJ = 0
	goto n
dd:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 8
	lW = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(iE)))
	lY = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	cq = lX
	iF = lY
	goto de
df:
	cr = iF
	goto dg
dh:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	iG = mc
	goto di
dj:
	m.StepsLeft = b - 1
	md = Fn1944(m, cq)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dm
	}
	ef = md
	goto dk
dl:
	if ef < 0 {
		eg = cr
		goto o
	}
	iH = ef & 16777215
	mg = *(*int32)(unsafe.Add(a, _consts[15]))
	if mg <= iH {
		eg = cr
		goto o
	}
	mh = *(*int32)(unsafe.Add(a, uint32(iH*12)+uint32(_consts[16])))
	eg = mh
o:
	iJ = eg
	goto n
ae:
	mt = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	bR = base.B2i32(mt != 1)
	goto af
ag:
	if bR != 0 {
		eF = bQ
		cP = G
		cQ = bR
		cR = as
		cS = N
		cT = a4
		cU = al
		cV = a5
		cW = O
		cX = H
		cY = a6
		cZ = T
		c0 = an
		c1 = af
		c2 = ap
		goto i
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+71))))
	iL = mv & 1
	if iL != 0 {
		eF = iL
		cP = G
		cQ = bR
		cR = as
		cS = N
		cT = a4
		cU = al
		cV = a5
		cW = O
		cX = H
		cY = a6
		cZ = T
		c0 = an
		c1 = af
		c2 = ap
		goto i
	}
	iM = e + 12
	iN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mw&32 != 0 {
		goto dn
	}
	cs = iM
do:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cs
	ct = base.B2i32(as == 2)
	g = iN
	d = iN + cs
	cu = -1
	f = cs
	goto ah
dn:
	mx = *(*int32)(unsafe.Add(a, uint32(iM)))
	cs = mx
	goto do
ai:
	if ct != 0 {
		ej = ct
		j = cu
		goto h
	}
	iO = 0
	eh = base.B2i32(as&1 == iO)
	if eh != iO {
		ei = eh
		goto aj
	}
	ej = eh
	j = as >> 1
	goto h
ak:
	mA = m.G1
	if mA == 2 {
		goto dp
	}
	cv = as
dq:
	mH = m.G1
	mI = m.G1
	if mI == 2 {
		goto dr
	}
	iP = 0
ds:
	if base.B2i32(mH == 0)|base.B2i32(iP == 0) != 0 {
		goto dt
	}
	iR = cv
du:
	mR = m.G1
	if mR == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m2 = m.G1
	if m2 == 1 {
		l = ei
		n = G
		o = g
		p = h
		q = as
		r = c
		s = N
		t = d
		u = al
		v = cu
		w = O
		x = e
		y = H
		z = f
		A = T
		B = an
		C = af
		D = ap
		E = 2
		goto a
	}
	iU = iT
	goto al
dp:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	cv = mG
	goto dq
dw:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = iQ
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	iS = 4
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + iS
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = cv
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + iS
	iT = 0
	goto p
dr:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	iP = mO
	goto ds
dt:
	iQ = 0
	m.StepsLeft = b - 1
	mP = Fn3905(m, cv, iQ)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		goto dw
	}
	iR = mP
	goto du
dv:
	iT = iR
	goto p
am:
	if uint32(f) < uint32(d) {
		goto dx
	}
dy:
	cw = c + 172
	bU = c + 168
	goto an
dx:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	iV = base.B2i32(bS == 32)
	if bS == 32 {
		b3 = bS
		b4 = G
		bd = g
		be = iV
		bf = N
		bg = d
		bh = al
		bi = j
		bj = O
		bk = H
		bl = f
		bm = T
		bn = an
		bo = af
		bp = ap
		goto c
	}
	m4 = base.B2i32(4294967290 < uint32(bS-14))
	if 4294967290 < uint32(bS-14) {
		b3 = m4
		b4 = G
		bd = g
		be = iV
		bf = N
		bg = d
		bh = al
		bi = j
		bj = O
		bk = H
		bl = f
		bm = T
		bn = an
		bo = af
		bp = ap
		goto c
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d-1))))
	iW = base.B2i32(bT == 32)
	if bT == 32 {
		b3 = bT
		b4 = G
		bd = g
		be = iW
		bf = N
		bg = d
		bh = al
		bi = j
		bj = O
		bk = H
		bl = f
		bm = T
		bn = an
		bo = af
		bp = ap
		goto c
	}
	m5 = base.B2i32(4294967291 <= uint32(bT-14))
	if 4294967291 <= uint32(bT-14) {
		b3 = m5
		b4 = G
		bd = g
		be = iW
		bf = N
		bg = d
		bh = al
		bi = j
		bj = O
		bk = H
		bl = f
		bm = T
		bn = an
		bo = af
		bp = ap
		goto c
	}
	goto dy
ao:
	iX = 1
	m.StepsLeft = b - 1
	m7 = Fn1589(m, f, g, cw, bU, 10, iX)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == iX {
		l = cw
		n = G
		o = g
		p = h
		q = bU
		r = c
		s = N
		t = d
		u = al
		v = j
		w = O
		x = e
		y = H
		z = f
		A = T
		B = an
		C = af
		D = ap
		E = 3
		goto a
	}
	k = m7
	goto ap
aq:
	na = base.B2i32(k == 2)
	if k == 2 {
		jg = na
		eG = G
		eH = g
		eI = bU
		eJ = N
		eK = d
		eL = al
		eM = j
		eN = O
		eO = H
		eP = f
		eQ = T
		eR = an
		eS = af
		eT = k
		goto bf
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cx = base.B2i32(uint32(ek) <= 3)
	if uint32(ek) <= 3 {
		c7 = ek
		jh = G
		eU = g
		eV = cx
		eW = N
		eX = d
		eY = al
		eZ = j
		e0 = O
		e1 = H
		e2 = f
		e3 = T
		e4 = an
		e5 = af
		e6 = k
		goto bl
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aE == d {
		goto dz
	}
	el = 2
	em = -1
	if d-aE <= 0 {
		g4 = aE
		g5 = G
		g6 = g
		g7 = h
		g8 = cx
		g9 = c
		ha = i
		hb = N
		hc = d
		hd = el
		he = j
		hf = O
		hg = e
		hh = H
		hi = f
		hj = T
		hk = em
		hl = af
		hm = k
		goto k
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if nb != 45 {
		g4 = aE
		g5 = G
		g6 = g
		g7 = h
		g8 = cx
		g9 = c
		ha = i
		hb = N
		hc = d
		hd = el
		he = j
		hf = O
		hg = e
		hh = H
		hi = f
		hj = T
		hk = em
		hl = af
		hm = k
		goto k
	}
	cy = aE + 1
	aF = c + 172
	K = el
	ag = em
	goto ar
dz:
	bV = -1
	h2 = aE
	h3 = G
	h4 = g
	h5 = h
	h6 = cx
	d7 = c
	h7 = i
	h8 = N
	h9 = d
	ia = al
	ib = j
	ic = bV
	id = e
	ie = bV
	ig = f
	ih = bV
	ii = bV
	ij = bV
	d8 = k
	goto l
as:
	m.StepsLeft = b - 1
	nd = Fn5895(m, cy, d, aF, 16821677)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		l = cy
		n = G
		o = g
		p = h
		q = aF
		r = c
		s = N
		t = d
		u = K
		v = j
		w = O
		x = e
		y = H
		z = f
		A = T
		B = ag
		C = af
		D = k
		E = 4
		goto a
	}
	F = nd
	goto at
au:
	ng = base.B2i32(16 <= uint32(F))
	if 16 <= uint32(F) {
		ji = ng
		e7 = G
		e8 = g
		e9 = aF
		fa = N
		fb = d
		fc = K
		fd = j
		fe = O
		ff = H
		fg = f
		fh = T
		fi = ag
		fj = F
		fk = k
		goto br
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-bW <= 0 {
		dp = bW
		dq = G
		dr = g
		ds = h
		dt = aF
		du = c
		dv = i
		dw = N
		dx = d
		dy = K
		dz = j
		g0 = O
		dA = e
		g1 = H
		dB = f
		g2 = T
		dC = ag
		dD = F
		dE = k
		goto j
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if nh != 45 {
		dp = bW
		dq = G
		dr = g
		ds = h
		dt = aF
		du = c
		dv = i
		dw = N
		dx = d
		dy = K
		dz = j
		g0 = O
		dA = e
		g1 = H
		dB = f
		g2 = T
		dC = ag
		dD = F
		dE = k
		goto j
	}
	cz = bW + 1
	bX = c + 172
	goto av
aw:
	m.StepsLeft = b - 1
	nj = Fn5895(m, cz, d, bX, 16780213)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		l = cz
		n = G
		o = g
		p = h
		q = bX
		r = c
		s = N
		t = d
		u = K
		v = j
		w = O
		x = e
		y = H
		z = f
		A = T
		B = ag
		C = F
		D = k
		E = 5
		goto a
	}
	J = nj
	goto ax
ay:
	nm = base.B2i32(32 <= uint32(J))
	if 32 <= uint32(J) {
		jj = nm
		fl = G
		fm = g
		fn = bX
		fo = N
		fp = d
		fq = K
		fr = j
		fs = O
		ft = H
		fu = f
		fv = J
		fw = ag
		fx = F
		fy = k
		goto bx
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a7 = d - aG
	nn = base.B2i32(a7 <= 0)
	if a7 <= 0 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = a7
		by = c
		bz = i
		bA = nn
		bB = d
		bC = K
		bD = j
		b8 = O
		bE = e
		b9 = H
		bF = f
		bG = J
		bH = ag
		bI = F
		bJ = k
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	iY = base.B2i32(aH == 84)
	if iY == 0 {
		goto dA
	}
	i0 = iY
dB:
	if a7 == 1 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = a7
		by = c
		bz = i
		bA = i0
		bB = d
		bC = K
		bD = j
		b8 = aH
		bE = e
		b9 = H
		bF = f
		bG = J
		bH = ag
		bI = F
		bJ = k
		goto d
	}
	en = aG + 1
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	i2 = base.B2i32(uint32((i1-58)&255) < 246)
	if uint32((i1-58)&255) < 246 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = i2
		by = c
		bz = i
		bA = en
		bB = d
		bC = K
		bD = j
		b8 = aH
		bE = e
		b9 = H
		bF = f
		bG = J
		bH = ag
		bI = F
		bJ = k
		goto d
	}
	cA = c + 172
	cB = i2
	Q = en
	eo = aH
	goto az
dA:
	iZ = base.B2i32(aH != 32)
	if aH != 32 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = a7
		by = c
		bz = i
		bA = iZ
		bB = d
		bC = K
		bD = j
		b8 = aH
		bE = e
		b9 = H
		bF = f
		bG = J
		bH = ag
		bI = F
		bJ = k
		goto d
	}
	i0 = iZ
	goto dB
aA:
	m.StepsLeft = b - 1
	np = Fn5895(m, Q, d, cA, 16807856)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		l = cA
		n = G
		o = g
		p = h
		q = cB
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = eo
		x = e
		y = H
		z = f
		A = J
		B = ag
		C = F
		D = k
		E = 6
		goto a
	}
	U = np
	goto aB
aC:
	ns = base.B2i32(32 <= uint32(U))
	if 32 <= uint32(U) {
		jk = ns
		fz = G
		fA = g
		fB = h
		fC = cB
		fD = c
		fE = i
		fF = Q
		fG = d
		fH = K
		fI = j
		fJ = U
		fK = e
		fL = H
		fM = f
		fN = J
		fO = ag
		fP = F
		fQ = k
		goto bD
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a8 = i3
	cC = base.B2i32(d-i3 <= 0)
	goto aD
aE:
	if cC == 0 {
		goto dC
	}
	i4 = cC
	i5 = H
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8 - Q + 1
	nv = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = nv
	cE = c + 48
	eq = i4
	er = i5
	goto aF
dC:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ep = base.B2i32(aI == 58)
	if aI == 58 {
		es = a8
		bY = G
		i6 = aI
		bZ = ep
		goto aJ
	}
	nu = base.B2i32(aI == 46)
	if aI == 46 {
		fR = a8
		jl = nu
		fS = g
		fT = h
		fU = aI
		bq = c
		fV = i
		b5 = Q
		fW = d
		fX = K
		fY = j
		fZ = U
		f0 = e
		f1 = ep
		f2 = f
		f3 = J
		f4 = ag
		f5 = F
		f6 = k
		goto bJ
	}
	i4 = aI
	i5 = ep
	goto dD
aG:
	m.StepsLeft = b - 1
	Fn2311(m, cD, 16802622, cE)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		l = cD
		n = cE
		o = g
		p = h
		q = eq
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = U
		x = e
		y = er
		z = f
		A = J
		B = ag
		C = F
		D = k
		E = 7
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cF = es + 1
	b0 = c + 172
	goto aL
aM:
	m.StepsLeft = b - 1
	nB = Fn5895(m, cF, d, b0, 16825803)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		l = cF
		n = bY
		o = g
		p = h
		q = b0
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = U
		x = e
		y = bZ
		z = f
		A = J
		B = ag
		C = F
		D = k
		E = 8
		goto a
	}
	ah = nB
	goto aN
aO:
	nE = base.B2i32(64 <= uint32(ah))
	if 64 <= uint32(ah) {
		jm = nE
		f7 = bY
		f8 = g
		f9 = h
		ga = b0
		gb = c
		gc = i
		gd = Q
		ge = d
		gf = K
		gg = j
		gh = U
		gi = e
		gj = bZ
		gk = f
		gl = J
		gm = ah
		gn = F
		gp = k
		goto bP
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a9 = i7
	cG = base.B2i32(d-i7 <= 0)
	goto aP
aQ:
	if cG == 0 {
		goto dE
	}
	i8 = cG
	i9 = bZ
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9 - Q + 1
	nH = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = nH
	cI = c + 80
	eu = i8
	ev = i9
	goto aR
dE:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	et = base.B2i32(aJ == 58)
	if aJ == 58 {
		ew = a9
		aq = bY
		ja = aJ
		ex = et
		goto aV
	}
	nG = base.B2i32(aJ == 46)
	if aJ == 46 {
		gq = a9
		jn = nG
		gr = g
		gs = h
		gt = aJ
		br = c
		gu = i
		b6 = Q
		gv = d
		gw = K
		gx = j
		gy = U
		gz = e
		gA = et
		gB = f
		gC = J
		gD = ah
		gE = F
		gF = k
		goto bV
	}
	i8 = aJ
	i9 = et
	goto dF
aS:
	m.StepsLeft = b - 1
	Fn2311(m, cH, 16802645, cI)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		l = cH
		n = cI
		o = g
		p = h
		q = eu
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = U
		x = e
		y = ev
		z = f
		A = J
		B = ah
		C = F
		D = k
		E = 9
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cJ = ew + 1
	aK = c + 172
	goto aX
aY:
	m.StepsLeft = b - 1
	nN = Fn5895(m, cJ, d, aK, 16875406)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		l = cJ
		n = aq
		o = g
		p = h
		q = aK
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = U
		x = e
		y = ex
		z = f
		A = J
		B = ah
		C = F
		D = k
		E = 10
		goto a
	}
	ao = nN
	goto aZ
a0:
	nQ = base.B2i32(64 <= uint32(ao))
	if 64 <= uint32(ao) {
		jo = nQ
		gG = aq
		gH = g
		gI = h
		gJ = aK
		gK = c
		gL = i
		gM = Q
		gN = d
		gO = K
		gP = j
		gQ = U
		gR = e
		gS = ao
		gT = f
		gU = J
		gV = ah
		gW = F
		gX = k
		goto b1
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b1 <= 0 {
		ar = b1
		ai = aq
		a0 = g
		av = h
		aC = aK
		L = c
		X = i
		a1 = Q
		I = d
		P = K
		a2 = j
		R = U
		V = e
		Y = ao
		W = f
		Z = J
		aa = ah
		ab = F
		S = k
		goto b
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if nR != 46 {
		ar = b1
		ai = aq
		a0 = g
		av = h
		aC = aK
		L = c
		X = i
		a1 = Q
		I = d
		P = K
		a2 = j
		R = U
		V = e
		Y = ao
		W = f
		Z = J
		aa = ah
		ab = F
		S = k
		goto b
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ey
	aL = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aL
	nS = base.B2i32(j == ey)
	if j == ey {
		b7 = nS
		bs = aq
		aO = g
		aP = h
		az = aL
		at = c
		aQ = i
		aw = Q
		aA = d
		aR = K
		aS = j
		aT = U
		aB = e
		aU = ao
		aV = f
		aW = J
		aX = ah
		aY = F
		aZ = k
		goto e
	}
	b2 = d - aL
	nT = base.B2i32(b2 <= 0)
	if b2 <= 0 {
		b7 = nT
		bs = aq
		aO = g
		aP = h
		az = aL
		at = c
		aQ = i
		aw = Q
		aA = d
		aR = b2
		aS = j
		aT = U
		aB = e
		aU = ao
		aV = f
		aW = J
		aX = ah
		aY = F
		aZ = k
		goto e
	}
	aM = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aL))))
	if uint32((nU-58)&255) < 246 {
		goto dH
	}
	ba = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ba
	if uint32(j) <= uint32(ba) {
		ez = ba
		goto q
	}
	if ba < b2 {
		aM = ba
		goto dG
	}
	ez = ba
q:
	cK = ez
	cL = aL
	cM = c + 172
	cN = 2
	bb = c + 168
	goto a1
dH:
	nV = base.B2i32(aM == 0)
	if aM == 0 {
		b7 = aM
		bs = aq
		aO = g
		aP = h
		az = aL
		at = c
		aQ = i
		aw = Q
		aA = d
		aR = b2
		aS = nV
		aT = U
		aB = e
		aU = ao
		aV = f
		aW = J
		aX = ah
		aY = F
		aZ = k
		goto e
	}
	ez = aM
	goto q
a2:
	m.StepsLeft = b - 1
	nX = Fn1589(m, cL, cK, cM, bb, 10, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		l = cK
		n = aq
		o = g
		p = h
		q = cL
		r = c
		s = cM
		t = d
		u = cN
		v = bb
		w = U
		x = e
		y = ao
		z = f
		A = J
		B = ah
		C = F
		D = k
		E = 11
		goto a
	}
	aN = nX
	goto a3
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	n0 = base.B2i32(aN == 2)
	if aN == 2 {
		ar = bc
		ai = aq
		a0 = g
		av = h
		aC = aN
		L = c
		X = i
		a1 = n0
		I = d
		P = cN
		a2 = bb
		R = U
		V = e
		Y = ao
		W = f
		Z = J
		aa = ah
		ab = F
		S = k
		goto b
	}
	n1 = base.B2i32(uint32(d) <= uint32(bc))
	if uint32(d) <= uint32(bc) {
		eC = bc
		eD = g
		eE = n1
		goto r
	}
	jb = g + f
	cO = bc
	eA = jb - bc
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*int8)(unsafe.Add(a, uint32(cO))))
	jd = base.B2i32(uint32(jc-58) < 4294967286)
	if uint32(jc-58) < 4294967286 {
		eC = cO
		eD = eA
		eE = jd
		goto r
	}
	je = 1
	jf = cO + je
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = jf
	eB = eA - je
	if eB != 0 {
		cO = jf
		eA = eB
		goto dI
	}
	eC = jb
	eD = eB
	eE = jd
r:
	ar = eC
	ai = aq
	a0 = eD
	av = h
	aC = aN
	L = c
	X = i
	a1 = eE
	I = d
	P = aN
	a2 = bb
	R = U
	V = e
	Y = ao
	W = f
	Z = J
	aa = ah
	ab = F
	S = k
	goto b
a5:
	n3 = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = n3
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2311(m, c3, 16840099, 0)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		l = c3
		n = cP
		o = cQ
		p = h
		q = cR
		r = c
		s = cS
		t = cT
		u = cU
		v = cV
		w = cW
		x = e
		y = cX
		z = cY
		A = cZ
		B = c0
		C = c1
		D = c2
		E = 12
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	n8 = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = n8
	c5 = c + 128
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2311(m, c4, 16940356, c5)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		l = c4
		n = c5
		o = bd
		p = h
		q = be
		r = c
		s = bf
		t = bg
		u = bh
		v = bi
		w = bj
		x = e
		y = bk
		z = bl
		A = bm
		B = bn
		C = bo
		D = bp
		E = 13
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	od = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = od
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2311(m, c6, 16940356, c)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		l = c6
		n = eG
		o = eH
		p = h
		q = eI
		r = c
		s = eJ
		t = eK
		u = eL
		v = eM
		w = eN
		x = e
		y = eO
		z = eP
		A = eQ
		B = eR
		C = eS
		D = eT
		E = 14
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c7
	oi = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oi - c7
	oj = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = oj
	c9 = c + 16
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2311(m, c8, 16802703, c9)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		l = c8
		n = c9
		o = eU
		p = h
		q = eV
		r = c
		s = eW
		t = eX
		u = eY
		v = eZ
		w = e0
		x = e
		y = e1
		z = e2
		A = e3
		B = e4
		C = e5
		D = e6
		E = 15
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	oo = *(*int32)(unsafe.Add(a, _consts[0]))
	da = oo
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2311(m, da, 16856655, 0)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		l = da
		n = e7
		o = e8
		p = h
		q = e9
		r = c
		s = fa
		t = fb
		u = fc
		v = fd
		w = fe
		x = e
		y = ff
		z = fg
		A = fh
		B = fi
		C = fj
		D = fk
		E = 16
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ot = *(*int32)(unsafe.Add(a, _consts[0]))
	db = ot
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2311(m, db, 16856475, 0)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		l = db
		n = fl
		o = fm
		p = h
		q = fn
		r = c
		s = fo
		t = fp
		u = fq
		v = fr
		w = fs
		x = e
		y = ft
		z = fu
		A = fv
		B = fw
		C = fx
		D = fy
		E = 17
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	oy = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = oy
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2311(m, dc, 16856637, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		l = dc
		n = fz
		o = fA
		p = fB
		q = fC
		r = fD
		s = fF
		t = fG
		u = fH
		v = fI
		w = fJ
		x = fK
		y = fL
		z = fM
		A = fN
		B = fO
		C = fP
		D = fQ
		E = 18
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(bq)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = fR - b5 + 1
	oD = *(*int32)(unsafe.Add(a, _consts[0]))
	dd = oD
	de = bq - -64
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2311(m, dd, 16802837, de)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		l = dd
		n = de
		o = fS
		p = fT
		q = fU
		r = bq
		s = b5
		t = fW
		u = fX
		v = fY
		w = fZ
		x = f0
		y = f1
		z = f2
		A = f3
		B = f4
		C = f5
		D = f6
		E = 19
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	oI = *(*int32)(unsafe.Add(a, _consts[0]))
	df = oI
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn2311(m, df, 16856672, 0)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		l = df
		n = f7
		o = f8
		p = f9
		q = ga
		r = gb
		s = gd
		t = ge
		u = gf
		v = gg
		w = gh
		x = gi
		y = gj
		z = gk
		A = gl
		B = gm
		C = gn
		D = gp
		E = 20
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(br)+100)) = b6
	*(*int32)(unsafe.Add(a, uint32(br)+96)) = gq - b6 + 1
	oN = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = oN
	dh = br + 96
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn2311(m, dg, 16802874, dh)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		l = dg
		n = dh
		o = gr
		p = gs
		q = gt
		r = br
		s = b6
		t = gv
		u = gw
		v = gx
		w = gy
		x = gz
		y = gA
		z = gB
		A = gC
		B = gD
		C = gE
		D = gF
		E = 21
		goto a
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	oS = *(*int32)(unsafe.Add(a, _consts[0]))
	di = oS
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn2311(m, di, 16856735, 0)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		l = di
		n = gG
		o = gH
		p = gI
		q = gJ
		r = gK
		s = gM
		t = gN
		u = gO
		v = gP
		w = gQ
		x = gR
		y = gS
		z = gT
		A = gU
		B = gV
		C = gW
		D = gX
		E = 22
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	jp = 0
	oX = m.G1
	if oX == 2 {
		goto dJ
	}
	dj = aB
	jr = jp
dK:
	o4 = m.G1
	if o4 != 0 {
		goto dL
	}
	dk = 0
dM:
	o5 = m.G1
	o6 = m.G1
	if o6 == 2 {
		goto dN
	}
	js = jp
dO:
	if base.B2i32(o5 == 0)|base.B2i32(js == 0) != 0 {
		goto dP
	}
	gY = dj
dQ:
	pf = m.G1
	if pf == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	pr = m.G1
	if pr == 1 {
		l = b7
		n = bs
		o = aO
		p = aP
		q = az
		r = at
		s = aw
		t = aA
		u = aR
		v = aS
		w = aT
		x = aB
		y = aU
		z = aV
		A = aW
		B = aX
		C = aY
		D = aZ
		E = 23
		goto a
	}
	dl = jv
	goto b8
dS:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = 0
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	pn = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = dj
	*(*int32)(unsafe.Add(a, uint32(ju)+4)) = dk
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 8
	jv = 0
	goto s
dJ:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 8
	o1 = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(jq)))
	o3 = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	dj = o2
	jr = o3
	goto dK
dL:
	dk = jr
	goto dM
dN:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	js = pc
	goto dO
dP:
	m.StepsLeft = b - 1
	pd = Fn1944(m, dj)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		goto dS
	}
	gY = pd
	goto dQ
dR:
	if gY < 0 {
		gZ = dk
		goto t
	}
	jt = gY & 16777215
	pg = *(*int32)(unsafe.Add(a, _consts[15]))
	if pg <= jt {
		gZ = dk
		goto t
	}
	ph = *(*int32)(unsafe.Add(a, uint32(jt*12)+uint32(_consts[16])))
	gZ = ph
t:
	jv = gZ
	goto s
b9:
	m.StepsLeft = b - 1
	pt = Fn1982(m, az, aA, dl)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		l = dl
		n = bs
		o = aO
		p = aP
		q = az
		r = at
		s = aw
		t = aA
		u = aR
		v = aS
		w = aT
		x = aB
		y = aU
		z = aV
		A = aW
		B = aX
		C = aY
		D = aZ
		E = 24
		goto a
	}
	dm = pt
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(at)+116)) = aw
	pw = *(*int32)(unsafe.Add(a, uint32(at)+172))
	jw = 0
	if jw < dm {
		goto dT
	}
	jx = jw
dU:
	*(*int32)(unsafe.Add(a, uint32(at)+112)) = pw + (jx - aw)
	px = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = px
	do = at + 112
	goto cc
dT:
	jx = dm
	goto dU
cd:
	m.StepsLeft = b - 1
	Fn2311(m, dn, 16802668, do)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		l = dn
		n = do
		o = aO
		p = aP
		q = az
		r = at
		s = aw
		t = aA
		u = aR
		v = aS
		w = aT
		x = aB
		y = aU
		z = aV
		A = aW
		B = aX
		C = aY
		D = aZ
		E = 25
		goto a
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	jy = -1
	ar = bt
	ai = bu
	a0 = bv
	av = bw
	aC = bx
	L = by
	X = bz
	a1 = bA
	I = bB
	P = bC
	a2 = bD
	R = jy
	V = bE
	Y = jy
	W = bF
	Z = bG
	aa = bH
	ab = bI
	S = bJ
	goto b
ch:
	g3 = -1
	ar = dp
	ai = dq
	a0 = dr
	av = ds
	aC = dt
	L = du
	X = dv
	a1 = dw
	I = dx
	P = dy
	a2 = dz
	R = g3
	V = dA
	Y = g3
	W = dB
	Z = g3
	aa = dC
	ab = dD
	S = dE
	goto b
ci:
	dF = -1
	jz = dF
	jA = dF
	jB = dF
	jC = dF
	goto cj
ck:
	if uint32(I) <= uint32(ar) {
		aD = ar
		ho = aC
		hp = ar
		goto u
	}
	ca = ar
	jD = I - ar
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	if dG == 32 {
		goto v
	}
	if 4294967291 <= uint32(dG-14) {
		goto v
	}
	aD = ca
	ho = dG
	hp = ca
u:
	if uint32(I) <= uint32(aD) {
		goto dW
	}
	jG = I - aD
	a3 = aD
	jH = jG
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if cb == 32 {
		goto dY
	}
	if 4294967290 < uint32(cb-14) {
		goto dZ
	}
	jI = 1
	hq = a3 + jI
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hq
	jJ = jH - jI
	if jJ != 0 {
		a3 = hq
		jH = jJ
		goto dX
	}
	cc = hq
	dH = cb
	dI = jG + aD
f:
	dJ = cc
	dK = base.B2i32(uint32(I) <= uint32(cc))
	hr = dH
	aj = dI
	ad = hp
	goto cl
d0:
	aD = hn
	ho = dG
	hp = I
	goto u
v:
	jE = 1
	hn = ca + jE
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hn
	jF = jD - jE
	if jF != 0 {
		ca = hn
		jD = jF
		goto dV
	}
	goto d0
dW:
	cc = aD
	dH = ho
	dI = aD
	goto f
dY:
	cc = a3
	dH = cb
	dI = a3
	goto f
dZ:
	cc = a3
	dH = cb
	dI = a3
	goto f
cm:
	if dK == 0 {
		goto d1
	}
	jM = dK
	jN = hr
d2:
	dN = base.B2i32(uint32(aj) <= uint32(ad))
	hu = jM
	au = jN
	goto cn
d1:
	dL = dJ
	hs = I - dJ
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(dL))))
	if base.B2i32(dM != 32)&base.B2i32(uint32(dM-14) < 4294967291) != 0 {
		hK = dL
		bK = hs
		bL = av
		bM = dM
		goto cN
	}
	jK = 1
	jL = dL + jK
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = jL
	ht = hs - jK
	if ht != 0 {
		dL = jL
		hs = ht
		goto d3
	}
	jM = ht
	jN = dM
	goto d2
co:
	if dN != 0 {
		jT = dN
		hA = hu
		hB = av
		goto ct
	}
	cd = ad - W
	ce = aj - ad
	goto cp
cq:
	pI = m.G1
	if pI == 2 {
		goto d4
	}
	dO = V
	hw = cd
	dP = ce
d5:
	pQ = m.G1
	if pQ == 2 {
		goto d6
	}
	hx = 0
d7:
	pX = m.G1
	jO = 0
	if base.B2i32(pX == jO)|base.B2i32(hx == jO) != 0 {
		goto d8
	}
	dQ = dP
d9:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(hx == 1) != 0 {
		goto ea
	}
eb:
	p2 = m.G1
	if p2 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	qc = m.G1
	if qc == 1 {
		l = cd
		n = ai
		o = ce
		p = av
		q = au
		r = L
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 26
		goto a
	}
	hz = jS
	goto cr
d4:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 12
	pM = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(hv)))
	pO = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	dO = pN
	hw = pO
	dP = pP
	goto d5
x:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = jR
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = dO
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = jQ
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	jS = 0
	goto w
d6:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 4
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	hx = pW
	goto d7
d8:
	m.StepsLeft = b - 1
	pY = Fn5305(m, dO, hw, dP)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		jQ = dP
		jR = 0
		goto x
	}
	dQ = pY
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn5291(m, dQ, dO)
	a = m.M
	b = m.StepsLeft
	jP = 1
	p1 = m.G1
	if p1 == jP {
		jQ = dQ
		jR = jP
		goto x
	}
	goto eb
ec:
	jS = dQ
	goto w
cu:
	jU = base.B2i32(R == -1)
	if R == -1 {
		kD = jU
		hX = ai
		hY = hA
		hZ = hB
		h0 = au
		h1 = L
		goto c1
	}
	jV = jU
	goto cv
cw:
	qg = base.B2i32(P == 2)
	if P == 2 {
		h2 = qg
		h3 = ai
		h4 = hC
		h5 = ax
		h6 = au
		d7 = L
		h7 = X
		h8 = aj
		h9 = I
		ia = P
		ib = ad
		ic = R
		id = V
		ie = Y
		ig = W
		ih = Z
		ii = aa
		ij = ab
		d8 = S
		goto l
	}
	jX = *(*int32)(unsafe.Add(a, uint32(L)+168))
	dR = jX
	ay = base.B2i32(8 < uint32(jX))
	goto cx
cy:
	if ay != 0 {
		cf = dR
		goto cF
	}
	dS = 9 - dR
	goto cz
cA:
	qj = m.G1
	if qj == 2 {
		goto ed
	}
	dT = 10
	hD = dS
ee:
	qq = m.G1
	qr = m.G1
	if qr == 2 {
		goto ef
	}
	jZ = 0
eg:
	if base.B2i32(qq == 0)|base.B2i32(jZ == 0) != 0 {
		goto eh
	}
	j0 = dT
ei:
	qA = m.G1
	if qA == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	qK = m.G1
	if qK == 1 {
		l = dS
		n = ai
		o = ay
		p = ax
		q = au
		r = L
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 27
		goto a
	}
	dU = j2
	goto cB
ed:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 8
	qn = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(qn)))
	qo = *(*int32)(unsafe.Add(a, uint32(jY)))
	qp = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	dT = qo
	hD = qp
	goto ee
ek:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = dT
	*(*int32)(unsafe.Add(a, uint32(j1)+4)) = hD
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 8
	j2 = 0
	goto y
ef:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 4
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	jZ = qx
	goto eg
eh:
	m.StepsLeft = b - 1
	qy = Fn3889(m, dT, hD)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		goto ek
	}
	j0 = qy
	goto ei
ej:
	j2 = j0
	goto y
cC:
	m.StepsLeft = b - 1
	qM = Fn3893(m, P, dU)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		l = dU
		n = ai
		o = ay
		p = ax
		q = au
		r = L
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 28
		goto a
	}
	hE = qM
	goto cD
cG:
	if cf != 9 {
		dV = cf - 9
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	ik = cf
	d9 = ai
	il = ay
	ea = ax
	im = au
	ak = L
	in = X
	io = aj
	ip = I
	eb = P
	iq = ad
	ci = R
	ir = V
	cj = Y
	is = W
	ck = Z
	cl = aa
	cm = ab
	it = S
	goto m
cI:
	qR = m.G1
	if qR == 2 {
		goto el
	}
	dW = 10
	hF = dV
em:
	qY = m.G1
	qZ = m.G1
	if qZ == 2 {
		goto en
	}
	j4 = 0
eo:
	if base.B2i32(qY == 0)|base.B2i32(j4 == 0) != 0 {
		goto ep
	}
	j5 = dW
eq:
	q8 = m.G1
	if q8 == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ri = m.G1
	if ri == 1 {
		l = dV
		n = ai
		o = ay
		p = ax
		q = au
		r = L
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 29
		goto a
	}
	dX = j7
	goto cJ
el:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 8
	qV = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(qV)))
	qW = *(*int32)(unsafe.Add(a, uint32(j3)))
	qX = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	dW = qW
	hF = qX
	goto em
es:
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = 0
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 4
	re = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dW
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = hF
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 8
	j7 = 0
	goto z
en:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	j4 = q5
	goto eo
ep:
	m.StepsLeft = b - 1
	q6 = Fn3889(m, dW, hF)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		goto es
	}
	j5 = q6
	goto eq
er:
	j7 = j5
	goto z
cK:
	j8 = 0
	rk = m.G1
	if rk == 2 {
		goto et
	}
	dY = P
	hH = dX
	j9 = j8
eu:
	rs = m.G1
	if rs == 2 {
		goto ev
	}
	ka = j8
ew:
	rz = m.G1
	if rz == 0 {
		goto ex
	}
	hI = j9
ey:
	rB = m.G1
	kb = 0
	if base.B2i32(rB == kb)|base.B2i32(ka == kb) != 0 {
		goto ez
	}
	kc = dY
eA:
	rE = m.G1
	if rE == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rO = m.G1
	if rO == 1 {
		l = dX
		n = ai
		o = ay
		p = ax
		q = au
		r = L
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 30
		goto a
	}
	ke = kd
	goto cL
et:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 12
	ro = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(hG)))
	rq = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	dY = rp
	hH = rq
	j9 = rr
	goto eu
eC:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = 0
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dY
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = hI
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 12
	kd = 0
	goto A
ev:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 4
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	ka = ry
	goto ew
ex:
	rA = *(*int32)(unsafe.Add(a, _consts[48]))
	hI = rA
	goto ey
ez:
	m.StepsLeft = b - 1
	rC = Fn4730(m, hI, dY, hH)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		goto eC
	}
	kc = rC
	goto eA
eB:
	kd = kc
	goto A
cM:
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	if cg == 2 {
		goto eD
	}
	kf = cg
eE:
	ik = cg
	d9 = ai
	il = ay
	ea = ax
	im = au
	ak = L
	in = X
	io = aj
	ip = I
	eb = kf
	iq = ad
	ci = R
	ir = V
	cj = Y
	is = W
	ck = Z
	cl = aa
	cm = ab
	it = S
	goto m
eD:
	kf = 1
	goto eE
cO:
	rR = m.G1
	if rR == 2 {
		goto eF
	}
	hL = 0
eG:
	rY = m.G1
	rZ = m.G1
	if rZ == 2 {
		goto eH
	}
	kg = 0
eI:
	if base.B2i32(rY == 0)|base.B2i32(kg == 0) != 0 {
		goto eJ
	}
	ko = hL
eK:
	sB = m.G1
	if sB == 0 {
		kq = ko
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	sM = m.G1
	if sM == 1 {
		l = hK
		n = ai
		o = bK
		p = bL
		q = bM
		r = L
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 31
		goto a
	}
	bN = kq
	goto cP
eF:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 4
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	hL = rX
	goto eG
eL:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = 0
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	kp = 4
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + kp
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = hL
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + kp
	kq = 0
	goto B
eH:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	kg = r5
	goto eI
eJ:
	kh = 0
	r6 = m.G1
	if r6 == 2 {
		goto eM
	}
	dZ = 16934920
	hN = 16
	ki = kh
eN:
	se = m.G1
	if se == 2 {
		goto eO
	}
	kj = kh
eP:
	sl = m.G1
	if sl == 0 {
		goto eQ
	}
	hO = ki
eR:
	sn = m.G1
	kk = 0
	if base.B2i32(sn == kk)|base.B2i32(kj == kk) != 0 {
		goto eS
	}
	km = dZ
eT:
	sq = m.G1
	if sq == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sA = m.G1
	if sA == 1 {
		goto eL
	}
	ko = kn
	goto eK
eM:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 12
	sa = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(hM)))
	sc = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	dZ = sb
	hN = sc
	ki = sd
	goto eN
eV:
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = kl
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 4
	sw = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dZ
	*(*int32)(unsafe.Add(a, uint32(hP)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(hP)+8)) = hO
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 12
	kn = 0
	goto C
eO:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	kj = sk
	goto eP
eQ:
	sm = *(*int32)(unsafe.Add(a, _consts[9]))
	hO = sm
	goto eR
eS:
	kl = 0
	m.StepsLeft = b - 1
	so = Fn5245(m, hO, dZ, hN, kl)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		goto eV
	}
	km = so
	goto eT
eU:
	kn = km
	goto C
cQ:
	kr = *(*int32)(unsafe.Add(a, uint32(L)+172))
	d0 = I - kr
	bO = kr
	goto cR
cS:
	m.StepsLeft = b - 1
	sP = Fn5258(m, bN, bO, d0)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		l = bN
		n = d0
		o = bK
		p = bL
		q = bM
		r = bO
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 32
		goto a
	}
	ks = sP
	goto cT
cU:
	sS = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = sS
	goto cV
cW:
	kt = 0
	sU = m.G1
	if sU == 2 {
		goto eW
	}
	hR = ch
	hS = bN
	ku = kt
eX:
	s2 = m.G1
	if s2 == 2 {
		goto eY
	}
	hT = kt
eZ:
	s9 = m.G1
	if s9 == 0 {
		goto e0
	}
	d2 = hS
	d3 = ku
e1:
	tb = m.G1
	kv = 0
	if base.B2i32(tb == kv)|base.B2i32(hT == kv) != 0 {
		goto e2
	}
	kw = d2
e3:
	te = m.G1
	if te != 0 {
		goto e4
	}
	d4 = d3 + 12
e5:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(hT == 1) != 0 {
		goto e6
	}
	kx = d4
e7:
	ti = m.G1
	if ti == 0 {
		goto e8
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ts = m.G1
	if ts == 1 {
		l = bN
		n = ch
		o = bK
		p = bL
		q = bM
		r = bO
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 33
		goto a
	}
	d5 = kA
	goto cX
eW:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 12
	sY = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(sY)))
	sZ = *(*int32)(unsafe.Add(a, uint32(hQ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	s1 = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	hR = sZ
	hS = s1
	ku = s0
	goto eX
E:
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = kz
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 4
	to = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hR
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(hV)+8)) = d3
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 12
	kA = 0
	goto D
eY:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	hT = s8
	goto eZ
e0:
	ta = m.G0
	d1 = ta - 16
	m.G0 = d1
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = hS
	d2 = d1 + 12
	d3 = d1
	goto e1
e2:
	m.StepsLeft = b - 1
	tc = Fn5289(m, d2)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		ky = d2
		kz = 0
		goto E
	}
	kw = tc
	goto e3
e4:
	d4 = kw
	goto e5
e6:
	hU = 1
	m.StepsLeft = b - 1
	tg = Fn4062(m, hU, d4, hR)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == hU {
		ky = d4
		kz = hU
		goto E
	}
	kx = tg
	goto e7
e8:
	m.G0 = d3 + 16
	kA = kx
	goto D
cY:
	tu = m.G1
	if tu == 2 {
		goto e9
	}
	hW = d5
fa:
	tB = m.G1
	tC = m.G1
	if tC == 2 {
		goto fb
	}
	kB = 0
fc:
	if base.B2i32(tB == 0)|base.B2i32(kB == 0) != 0 {
		goto fd
	}
fe:
	tK = m.G1
	if tK == 0 {
		goto ff
	}
fg:
	tV = m.G1
	if tV == 1 {
		l = d5
		n = ch
		o = bK
		p = bL
		q = bM
		r = bO
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 34
		goto a
	}
	goto cZ
e9:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx - 4
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	hW = tA
	goto fa
fh:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = 0
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	kC = 4
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + kC
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = hW
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + kC
	goto fg
fb:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	kB = tI
	goto fc
fd:
	m.StepsLeft = b - 1
	Fn2445(m, hW, 6, 10)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		goto fh
	}
	goto fe
ff:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	tY = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = tY
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn2311(m, d6, 16824043, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		l = d6
		n = hX
		o = hY
		p = hZ
		q = h0
		r = h1
		s = aj
		t = I
		u = P
		v = ad
		w = R
		x = V
		y = Y
		z = W
		A = Z
		B = aa
		C = ab
		D = S
		E = 35
		goto a
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(d7)+144)) = d8
	kE = 1
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(ak)+148)) = eb
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+152)) = ec
	t4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ak)+156)) = t4
	*(*uint16)(unsafe.Add(a, uint32(ak)+166)) = uint16(ec)
	if ec < cj {
		goto fi
	}
	kF = ec
fj:
	t5 = kF&63 | 448
	*(*uint16)(unsafe.Add(a, uint32(ak)+164)) = uint16(t5)
	kG = 0
	if kG < cl {
		goto fk
	}
	kH = kG
fl:
	kI = 0
	if kI < ci {
		goto fm
	}
	kJ = kI
fn:
	if ck < 0 {
		goto fo
	}
	kK = ck << 13 & 253952
fp:
	if cm < 0 {
		goto fq
	}
	kL = cm << 9 & 7680
fr:
	*(*int32)(unsafe.Add(a, uint32(ak)+160)) = kH<<23&528482304 | (kJ<<18&8126464 | (kK | kL))
	uj = *(*int64)(unsafe.Add(a, uint32(ak)+144))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(ak)+152))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(ak)+160))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = ul
	ed = ak + 24
	goto da
fi:
	kF = cj
	goto fj
fk:
	kH = cl
	goto fl
fm:
	kJ = ci
	goto fn
fo:
	kK = 8192
	goto fp
fq:
	kL = 512
	goto fr
db:
	m.StepsLeft = b - 1
	t7 = Fn5896(m, d9, ed, ea)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		l = ed
		n = d9
		o = il
		p = ea
		q = im
		r = ak
		s = io
		t = ip
		u = eb
		v = iq
		w = ci
		x = ir
		y = cj
		z = is
		A = ck
		B = cl
		C = cm
		D = it
		E = 36
		goto a
	}
	kM = t7
	goto dc
T:
	m.G0 = kO + 176
	m.StepsLeft = b
	return kN
}
func Fn6855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e0, e1, e2, e3, e4, l, e5, e6, e7, e8, e9, d, c, aP, f int32
	var aQ, fa, fb, fc, fd, fe, ff, fg, C, fh, fi, aR, fj, e, n, fk int32
	var ah, D, aS, aT, E, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var ai, a5, a6, a7, a8, a9, aj, ba, bb, bc, bd, be, bf, bg, fl, bh int32
	var bi, fm, fn, fo, o, p, i, j, fp, bj, fq, fr, fs, ft, fu, fv int32
	var fw, bk, fx, bl, q, fy, bm, F, ak, G, H, fz, r, al, fA, fB int32
	var bn, fC, fD, fE, fF, fG, fH, fI, fJ, fK, bo, bp, bq, br, bs, bt int32
	var bu, I, bv, bw, fL, bx, by, bz, bA, bB, am, bC, an, bD, bE, bF int32
	var bG, bH, bI, g, bJ, bK, fM, ao, J, bL, bM, K, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, ap, bY, bZ, b0, b1, b2, aq, b3, b4 int32
	var b5, b6, b7, b8, fN, ar, L, b9, ca, N, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, as, cm, cn, co, cp, cq, at, cr, cs, ct, cu int32
	var cv, cw, cx, cy, fO, cz, O, s, cA, au, fP, fQ, P, fR, fS, cB int32
	var fT, av, fU, cC, cD, t, cE, cF, fV, fW, Q, R, S, cG, T, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aw, cS, cT, cU, cV, cW int32
	var cX, cY, ax, cZ, ay, c0, c1, c2, fX, c3, c4, fY, u, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, U, de, df, fZ, V, W, X, dg, Y, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, az, ds, dt, du, dv, dw int32
	var dx, dy, aA, aB, dz, dA, dB, f0, dC, dD, f1, v, dE, dF, dG, dH int32
	var dI, w, dJ, dK, f2, Z, aa, ab, dL, ac, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, aC, dX, dY, dZ, d0, d1, d2, d3, aD, aE, d4 int32
	var d5, d6, f3, d7, d8, f4, x, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, y, ej, ek, f5, ad, ae, af, el, ag, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, aF, ex, ey, ez, eA, eB, eC, eD, aG, aH, eE int32
	var eF, eG, f6, eH, eI, f7, z, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var aI, eS, eT, eU, f8, eV, f9, ga, gb, gc, gd, ge, gf, eW, gg, gh int32
	var gi, gj, gk, gl, gm, eX, gn, gp, k, aJ, gq, eY, gr, gs, gt, gu int32
	var gv, gw, gx, gy, eZ, gz, gA, gB, gC, gD, gE, gF, h, gG, aK, aL int32
	var aM, aN, aO, gH, gI, gJ, gK, gL, gM, A, gN, gO, gP int32
	_, _ = fz, gr
	B = 0
	e0 = m.G1
	if e0 == 2 {
		goto k
	}
	d = l0
	c = l1
	aP = B
	f = B
	aQ = B
l:
	fa = m.G1
	if fa == 2 {
		goto m
	}
	C = B
n:
	fh = m.G1
	if fh == 0 {
		goto o
	}
	e = aP
	n = aQ
p:
	fk = m.G1
	if fk == 0 {
		goto q
	}
	o = d
	p = c
	i = e
	j = f
r:
	fp = m.G1
	bj = 0
	if base.B2i32(fp == bj)|base.B2i32(C == bj) != 0 {
		goto s
	}
t:
	fK = m.G1
	if fK == 0 {
		goto u
	}
	bu = o
	I = p
	bv = i
	bw = j
v:
	fL = m.G1
	if fL == 0 {
		goto w
	}
	bI = bu
	g = I
	bJ = bv
	bK = bw
x:
	fM = m.G1
	if fM == 0 {
		goto y
	}
	O = bI
	s = g
	cA = bJ
	au = bK
z:
	fP = m.G1
	if fP == 0 {
		goto A
	}
	P = cA
B:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(C == 1) != 0 {
		goto C
	}
	av = P
D:
	fU = m.G1
	if fU == 0 {
		goto E
	}
	cD = O
	t = s
	cE = av
	cF = au
F:
	fV = m.G1
	if fV == 0 {
		goto G
	}
	dd = cD
	U = t
	de = cE
	df = cF
H:
	fZ = m.G1
	if fZ == 0 {
		goto I
	}
	dI = dd
	w = U
	dJ = de
	dK = df
J:
	f2 = m.G1
	if f2 == 0 {
		goto K
	}
	ei = dI
	y = w
	ej = dJ
	ek = dK
L:
	f5 = m.G1
	if f5 == 0 {
		goto M
	}
	aI = ei
	eS = y
	eT = ej
	eU = ek
N:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(C == 2) != 0 {
		goto O
	}
P:
	gF = m.G1
	if gF == 0 {
		goto Q
	}
	h = aI
a:
	gG = m.G1
	if gG == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 20
	e4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = e5
	c = e9
	aP = e6
	f = e7
	aQ = e8
	goto l
b:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = aO
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	m.StepsLeft = b
	return 0
m:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	C = fg
	goto n
o:
	fi = m.G0
	aR = fi - 16
	m.G0 = aR
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	e = fj - 54
	n = aR
	goto p
q:
	switch e {
	case 0:
		bu = d
		I = c
		bv = e
		bw = f
		goto v
	default:
		aI = d
		eS = c
		eT = e
		eU = f
		goto N
	case 14:
		O = d
		s = c
		cA = e
		au = f
		goto z
	case 28:
		goto S
	case 69:
		bI = d
		g = c
		bJ = e
		bK = f
		goto x
	case 71:
		dI = d
		w = c
		dJ = e
		dK = f
		goto J
	case 83:
		dd = d
		U = c
		de = e
		df = f
		goto H
	case 84:
	case 87:
		cD = d
		t = c
		cE = e
		cF = f
		goto F
	case 89:
		ei = d
		y = c
		ej = e
		ek = f
		goto L
	}
	bi = 8
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	fn = *(*int32)(unsafe.Add(a, uint32(c+bi)))
	fo = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = fo
	p = fn
	i = n + bi
	j = fm
	goto r
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ah != 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bc = base.I32_rotl((int32(uint32(bb*-862048943)>>17)|bb*380141568)*461845907^-1756908916, int32(13))*5 - 430675100
	bd = bc ^ int32(uint32(bc)>>16) ^ 4
U:
	be = bd * -2048144789
	bf = (be ^ int32(uint32(be)>>13)) * -1028477387
	bg = bf ^ int32(uint32(bf)>>16)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if fl != 0 {
		goto V
	}
	bh = bg
W:
	h = bh
	goto a
T:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aS = D & 1073741823
	if aS == 0 {
		goto X
	}
	aT = -1756908916
	if aS != 1 {
		goto Y
	}
	a7 = ah
	a8 = aT
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	aj = base.I32_rotl(a8^(int32(uint32(a9*-862048943)>>17)|a9*380141568)*461845907, int32(13))*5 - 430675100
h:
	ba = aj ^ D<<2
	bd = ba ^ int32(uint32(ba)>>16)
	goto U
X:
	aj = -1756908916
	goto h
Y:
	E = ah
	aU = D & 1073741822
	aV = aT
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aX = -862048943
	aY = 17
	aZ = 380141568
	a0 = 461845907
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	a2 = 13
	a3 = 5
	a4 = 430675100
	ai = base.I32_rotl((int32(uint32(aW*aX)>>(uint(aY)%32))|aW*aZ)*a0^(base.I32_rotl(aV^(int32(uint32(a1*aX)>>(uint(aY)%32))|a1*aZ)*a0, a2)*a3-a4), a2)*a3 - a4
	a5 = E + 8
	a6 = aU - 2
	if a6 != 0 {
		E = a5
		aU = a6
		aV = ai
		goto aa
	}
	if D&1 == 0 {
		aj = ai
		goto h
	}
	a7 = a5
	a8 = ai
	goto Z
V:
	bh = bg ^ -1017931171
	goto W
s:
	fq = m.G1
	if fq == 2 {
		goto ab
	}
	bk = 0
ac:
	fx = m.G1
	if fx == 0 {
		goto ad
	}
ae:
	fB = m.G1
	bn = 0
	if base.B2i32(fB == bn)|base.B2i32(bk == bn) != 0 {
		goto af
	}
ag:
	fD = m.G1
	if fD == 0 {
		goto ah
	}
c:
	fJ = m.G1
	if fJ == 1 {
		aK = o
		aL = p
		aM = i
		aN = j
		aO = 0
		goto b
	}
	goto t
ai:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	goto c
ab:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bk = fw
	goto ac
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(uint32(bl) <= uint32(p)) {
		goto ae
	}
	q = p - bl
	fy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	F = 0
	ak = fy - 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(uint32(ak-F)>>1) + F
	H = *(*int32)(unsafe.Add(a, uint32(bm+G<<2)))
	if H == q {
		goto ak
	}
	fz = base.B2i32(uint32(H) < uint32(q))
	if uint32(H) < uint32(q) {
		goto al
	}
	r = F
am:
	if uint32(H) < uint32(q) {
		goto an
	}
	al = G - 1
ao:
	if uint32(r) <= uint32(al) {
		F = r
		ak = al
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + o - 1
	fA = *(*int32)(unsafe.Add(a, uint32(bm+r<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q - fA
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o + G
	goto c
al:
	r = G + 1
	goto am
an:
	al = ak
	goto ao
af:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 93, 16825672)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto ai
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = 13
	bq = base.I32_rotl((int32(uint32(bo*-862048943)>>17)|bo*380141568)*461845907^-1756908916, bp)*5 - 430675100
	br = 16
	bs = (bq ^ int32(uint32(bq)>>(uint(br)%32)) ^ 4) * -2048144789
	bt = (bs ^ int32(uint32(bs)>>(uint(bp)%32))) * -1028477387
	h = bt ^ int32(uint32(bt)>>(uint(br)%32))
	goto a
w:
	bx = *(*int32)(unsafe.Add(a, uint32(I+20)))
	by = -862048943
	bz = 17
	bA = 380141568
	bB = 461845907
	am = 16
	bC = *(*int32)(unsafe.Add(a, uint32(I+am)))
	an = 13
	bD = 5
	bE = 430675100
	bF = base.I32_rotl((int32(uint32(bx*by)>>(uint(bz)%32))|bx*bA)*bB^(base.I32_rotl((int32(uint32(bC*by)>>(uint(bz)%32))|bC*bA)*bB^-1756908916, an)*bD-bE), an)*bD - bE
	bG = (bF ^ int32(uint32(bF)>>(uint(am)%32)) ^ 8) * -2048144789
	bH = (bG ^ int32(uint32(bG)>>(uint(an)%32))) * -1028477387
	h = bH ^ int32(uint32(bH)>>(uint(am)%32))
	goto a
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if ao != 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	b5 = base.I32_rotl((int32(uint32(b4*-862048943)>>17)|b4*380141568)*461845907^-1756908916, int32(13))*5 - 430675100
	b6 = b5 ^ int32(uint32(b5)>>16) ^ 4
aq:
	b7 = b6 * -2048144789
	b8 = (b7 ^ int32(uint32(b7)>>13)) * -1028477387
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(g+28))))
	ar = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if ar != 0 {
		goto ar
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g+40)))
	ct = base.I32_rotl((int32(uint32(cs*-862048943)>>17)|cs*380141568)*461845907^-1756908916, int32(13))*5 - 430675100
	cu = ct ^ int32(uint32(ct)>>16) ^ 4
as:
	cv = cu * -2048144789
	cw = (cv ^ int32(uint32(cv)>>13)) * -1028477387
	if fN&1 != 0 {
		goto at
	}
	cx = -1420803475
au:
	cy = cw ^ int32(uint32(cw)>>16)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(g+44))))
	if fO != 0 {
		goto av
	}
	cz = cy
aw:
	h = b8 ^ (int32(uint32(b8)>>16) ^ cx ^ cz)
	goto a
ap:
	J = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bL = J & 1073741823
	if bL == 0 {
		goto ax
	}
	bM = -1756908916
	if bL != 1 {
		goto ay
	}
	b0 = ao
	b1 = bM
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aq = base.I32_rotl(b1^(int32(uint32(b2*-862048943)>>17)|b2*380141568)*461845907, int32(13))*5 - 430675100
i:
	b3 = aq ^ J<<2
	b6 = b3 ^ int32(uint32(b3)>>16)
	goto aq
ax:
	aq = -1756908916
	goto i
ay:
	K = ao
	bN = J & 1073741822
	bO = bM
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bQ = -862048943
	bR = 17
	bS = 380141568
	bT = 461845907
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	bV = 13
	bW = 5
	bX = 430675100
	ap = base.I32_rotl((int32(uint32(bP*bQ)>>(uint(bR)%32))|bP*bS)*bT^(base.I32_rotl(bO^(int32(uint32(bU*bQ)>>(uint(bR)%32))|bU*bS)*bT, bV)*bW-bX), bV)*bW - bX
	bY = K + 8
	bZ = bN - 2
	if bZ != 0 {
		K = bY
		bN = bZ
		bO = ap
		goto aA
	}
	if J&1 == 0 {
		aq = ap
		goto i
	}
	b0 = bY
	b1 = ap
	goto az
ar:
	L = *(*int32)(unsafe.Add(a, uint32(g+32)))
	b9 = L & 1073741823
	if b9 == 0 {
		goto aB
	}
	ca = -1756908916
	if b9 != 1 {
		goto aC
	}
	co = ar
	cp = ca
aD:
	cq = *(*int32)(unsafe.Add(a, uint32(co)))
	at = base.I32_rotl(cp^(int32(uint32(cq*-862048943)>>17)|cq*380141568)*461845907, int32(13))*5 - 430675100
j:
	cr = at ^ L<<2
	cu = cr ^ int32(uint32(cr)>>16)
	goto as
aB:
	at = -1756908916
	goto j
aC:
	N = ar
	cb = L & 1073741822
	cc = ca
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ce = -862048943
	cf = 17
	cg = 380141568
	ch = 461845907
	ci = *(*int32)(unsafe.Add(a, uint32(N)))
	cj = 13
	ck = 5
	cl = 430675100
	as = base.I32_rotl((int32(uint32(cd*ce)>>(uint(cf)%32))|cd*cg)*ch^(base.I32_rotl(cc^(int32(uint32(ci*ce)>>(uint(cf)%32))|ci*cg)*ch, cj)*ck-cl), cj)*ck - cl
	cm = N + 8
	cn = cb - 2
	if cn != 0 {
		N = cm
		cb = cn
		cc = as
		goto aE
	}
	if L&1 == 0 {
		at = as
		goto j
	}
	co = cm
	cp = as
	goto aD
at:
	cx = 1745082416
	goto au
av:
	cz = cy ^ -1017931171
	goto aw
A:
	fQ = *(*int32)(unsafe.Add(a, uint32(s+16)))
	P = fQ
	goto B
C:
	m.StepsLeft = b - 1
	fS = Fn6855(m, O, P)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fT = m.G1
	if fT == cB {
		aK = O
		aL = s
		aM = P
		aN = au
		aO = cB
		goto b
	}
	av = fS
	goto D
E:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	h = av ^ (int32(uint32(cC*-862048943)>>17)|cC*380141568)*461845907
	goto a
G:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	Q = *(*int32)(unsafe.Add(a, uint32(t+40)))
	R = *(*int32)(unsafe.Add(a, uint32(t+44)))
	S = int32(uint32(R) >> 2)
	if S == 0 {
		goto aF
	}
	cG = -1756908916
	if S != 1 {
		goto aG
	}
	cU = Q
	cV = cG
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(cU)))
	cX = base.I32_rotl(cV^(int32(uint32(cW*-862048943)>>17)|cW*380141568)*461845907, int32(13))*5 - 430675100
aI:
	cY = cX
	ax = Q + R&-4
aJ:
	cZ = fW & 12
	ay = R & 3
	if ay == 0 {
		goto aK
	}
	c0 = ay - 1
	c1 = c0 + ax
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if c0 == 0 {
		u = c2
		goto d
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c1-1))))
	c3 = fX | c2<<8
	c4 = ay - 2
	if c4 == 0 {
		u = c3
		goto d
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ax+c4-1))))
	u = fY | c3<<8
d:
	c5 = 380141568
	c6 = -862048943
	c7 = 17
	c8 = 461845907
	c9 = R ^ (cY ^ (u*c5|int32(uint32(u*c6)>>(uint(c7)%32)))*c8)
	da = 16
	db = (c9 ^ int32(uint32(c9)>>(uint(da)%32))) * -2048144789
	dc = (db ^ int32(uint32(db)>>13)) * -1028477387
	h = dc ^ ((cZ*c5|int32(uint32(cZ*c6)>>(uint(c7)%32)))*c8 ^ int32(uint32(dc)>>(uint(da)%32)))
	goto a
aF:
	cY = -1756908916
	ax = Q
	goto aJ
aG:
	T = Q
	cH = cG
	cI = S & 1073741822
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cK = -862048943
	cL = 17
	cM = 380141568
	cN = 461845907
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	cP = 13
	cQ = 5
	cR = 430675100
	aw = base.I32_rotl((int32(uint32(cJ*cK)>>(uint(cL)%32))|cJ*cM)*cN^(base.I32_rotl((int32(uint32(cO*cK)>>(uint(cL)%32))|cO*cM)*cN^cH, cP)*cQ-cR), cP)*cQ - cR
	cS = T + 8
	cT = cI - 2
	if cT != 0 {
		T = cS
		cH = aw
		cI = cT
		goto aL
	}
	if S&1 == 0 {
		cX = aw
		goto aI
	}
	cU = cS
	cV = aw
	goto aH
aK:
	u = 0
	goto d
I:
	V = *(*int32)(unsafe.Add(a, uint32(U+16)))
	W = *(*int32)(unsafe.Add(a, uint32(U+20)))
	X = int32(uint32(W) >> 2)
	if X == 0 {
		goto aM
	}
	dg = -1756908916
	if X != 1 {
		goto aN
	}
	du = V
	dv = dg
aO:
	dw = *(*int32)(unsafe.Add(a, uint32(du)))
	dx = base.I32_rotl(dv^(int32(uint32(dw*-862048943)>>17)|dw*380141568)*461845907, int32(13))*5 - 430675100
aP:
	dy = dx
	aA = V + W&-4
aQ:
	aB = W & 3
	if aB == 0 {
		goto aR
	}
	dz = aB - 1
	dA = dz + aA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if dz == 0 {
		v = dB
		goto e
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(dA-1))))
	dC = f0 | dB<<8
	dD = aB - 2
	if dD == 0 {
		v = dC
		goto e
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+dD-1))))
	v = f1 | dC<<8
e:
	dE = W ^ (dy ^ (v*380141568|int32(uint32(v*-862048943)>>17))*461845907)
	dF = 16
	dG = (dE ^ int32(uint32(dE)>>(uint(dF)%32))) * -2048144789
	dH = (dG ^ int32(uint32(dG)>>13)) * -1028477387
	h = dH ^ int32(uint32(dH)>>(uint(dF)%32))
	goto a
aM:
	dy = -1756908916
	aA = V
	goto aQ
aN:
	Y = V
	dh = dg
	di = X & 1073741822
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	dk = -862048943
	dl = 17
	dm = 380141568
	dn = 461845907
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	dp = 13
	dq = 5
	dr = 430675100
	az = base.I32_rotl((int32(uint32(dj*dk)>>(uint(dl)%32))|dj*dm)*dn^(base.I32_rotl((int32(uint32(do*dk)>>(uint(dl)%32))|do*dm)*dn^dh, dp)*dq-dr), dp)*dq - dr
	ds = Y + 8
	dt = di - 2
	if dt != 0 {
		Y = ds
		dh = az
		di = dt
		goto aS
	}
	if X&1 == 0 {
		dx = az
		goto aP
	}
	du = ds
	dv = az
	goto aO
aR:
	v = 0
	goto e
K:
	Z = *(*int32)(unsafe.Add(a, uint32(w+40)))
	aa = *(*int32)(unsafe.Add(a, uint32(w+44)))
	ab = int32(uint32(aa) >> 2)
	if ab == 0 {
		goto aT
	}
	dL = -1756908916
	if ab != 1 {
		goto aU
	}
	dZ = Z
	d0 = dL
aV:
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d2 = base.I32_rotl(d0^(int32(uint32(d1*-862048943)>>17)|d1*380141568)*461845907, int32(13))*5 - 430675100
aW:
	d3 = d2
	aD = Z + aa&-4
aX:
	aE = aa & 3
	if aE == 0 {
		goto aY
	}
	d4 = aE - 1
	d5 = aD + d4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if d4 == 0 {
		x = d6
		goto f
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(d5-1))))
	d7 = f3 | d6<<8
	d8 = aE - 2
	if d8 == 0 {
		x = d7
		goto f
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+aD-1))))
	x = f4 | d7<<8
f:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	ea = -862048943
	eb = 17
	ec = 380141568
	ed = 461845907
	ee = aa ^ (d3 ^ (x*ec|int32(uint32(x*ea)>>(uint(eb)%32)))*ed)
	ef = 16
	eg = (ee ^ int32(uint32(ee)>>(uint(ef)%32))) * -2048144789
	eh = (eg ^ int32(uint32(eg)>>13)) * -1028477387
	h = eh ^ (int32(uint32(eh)>>(uint(ef)%32)) ^ (int32(uint32(d9*ea)>>(uint(eb)%32))|d9*ec)*ed)
	goto a
aT:
	d3 = -1756908916
	aD = Z
	goto aX
aU:
	ac = Z
	dM = ab & 1073741822
	dN = dL
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	dP = -862048943
	dQ = 17
	dR = 380141568
	dS = 461845907
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	dU = 13
	dV = 5
	dW = 430675100
	aC = base.I32_rotl((int32(uint32(dO*dP)>>(uint(dQ)%32))|dO*dR)*dS^(base.I32_rotl(dN^(int32(uint32(dT*dP)>>(uint(dQ)%32))|dT*dR)*dS, dU)*dV-dW), dU)*dV - dW
	dX = ac + 8
	dY = dM - 2
	if dY != 0 {
		ac = dX
		dM = dY
		dN = aC
		goto aZ
	}
	if ab&1 == 0 {
		d2 = aC
		goto aW
	}
	dZ = dX
	d0 = aC
	goto aV
aY:
	x = 0
	goto f
M:
	ad = *(*int32)(unsafe.Add(a, uint32(y+40)))
	ae = *(*int32)(unsafe.Add(a, uint32(y+44)))
	af = int32(uint32(ae) >> 2)
	if af == 0 {
		goto a0
	}
	el = -1756908916
	if af != 1 {
		goto a1
	}
	ez = ad
	eA = el
a2:
	eB = *(*int32)(unsafe.Add(a, uint32(ez)))
	eC = base.I32_rotl(eA^(int32(uint32(eB*-862048943)>>17)|eB*380141568)*461845907, int32(13))*5 - 430675100
a3:
	eD = eC
	aG = ad + ae&-4
a4:
	aH = ae & 3
	if aH == 0 {
		goto a5
	}
	eE = aH - 1
	eF = aG + eE
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if eE == 0 {
		z = eG
		goto g
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(eF-1))))
	eH = f6 | eG<<8
	eI = aH - 2
	if eI == 0 {
		z = eH
		goto g
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(eI+aG-1))))
	z = f7 | eH<<8
g:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	eK = -862048943
	eL = 17
	eM = 380141568
	eN = 461845907
	eO = ae ^ (eD ^ (z*eM|int32(uint32(z*eK)>>(uint(eL)%32)))*eN)
	eP = 16
	eQ = (eO ^ int32(uint32(eO)>>(uint(eP)%32))) * -2048144789
	eR = (eQ ^ int32(uint32(eQ)>>13)) * -1028477387
	h = eR ^ (int32(uint32(eR)>>(uint(eP)%32)) ^ (int32(uint32(eJ*eK)>>(uint(eL)%32))|eJ*eM)*eN)
	goto a
a0:
	eD = -1756908916
	aG = ad
	goto a4
a1:
	ag = ad
	em = af & 1073741822
	en = el
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ep = -862048943
	eq = 17
	er = 380141568
	es = 461845907
	et = *(*int32)(unsafe.Add(a, uint32(ag)))
	eu = 13
	ev = 5
	ew = 430675100
	aF = base.I32_rotl((int32(uint32(eo*ep)>>(uint(eq)%32))|eo*er)*es^(base.I32_rotl(en^(int32(uint32(et*ep)>>(uint(eq)%32))|et*er)*es, eu)*ev-ew), eu)*ev - ew
	ex = ag + 8
	ey = em - 2
	if ey != 0 {
		ag = ex
		em = ey
		en = aF
		goto a6
	}
	if af&1 == 0 {
		eC = aF
		goto a3
	}
	ez = ex
	eA = aF
	goto a2
a5:
	z = 0
	goto g
O:
	eV = 0
	f9 = m.G1
	if f9 == 2 {
		goto a7
	}
	eW = eV
a8:
	gg = m.G1
	if gg == 2 {
		goto a9
	}
	eX = eV
ba:
	gn = m.G1
	if gn == 0 {
		goto bb
	}
	aJ = eW
bc:
	gq = m.G1
	eY = 0
	if base.B2i32(gq == eY)|base.B2i32(eX == eY) != 0 {
		goto bd
	}
be:
	gt = m.G1
	if gt == 0 {
		goto bf
	}
bg:
	gE = m.G1
	if gE == 1 {
		aK = aI
		aL = eS
		aM = eT
		aN = eU
		aO = 2
		goto b
	}
	goto P
a7:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	eW = gf
	goto a8
bh:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	eZ = 4
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + eZ
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = aJ
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + eZ
	goto bg
a9:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	eX = gm
	goto ba
bb:
	gp = m.G0
	k = gp - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 145
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16836137
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16875536
	*(*int32)(unsafe.Add(a, uint32(k))) = 16931728
	aJ = k
	goto bc
bd:
	m.StepsLeft = b - 1
	gr = Fn7259(m, 18572104, 16955816, aJ)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = n + 16
	m.StepsLeft = b
	return h
}
func Fn6910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, mP, mQ, mR, mS, mT, ad, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni int32
	var nj, nk, nl, nm, aE, fq, cw, eg, ij, fr, ik, fs, ft, il, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, nn, no, np, nq, nr, ns, nt, fN, nu, nv, im, in, eh, fO, dh int32
	var nw, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, d, N, U, ei, ej, aZ, V, c, aX, ax, J, ag int32
	var K, O, P, ah, ai, ac, ab, L, W, Q, an, R, X, Y, S, T int32
	var Z, aa, nx, iH, di, cx, ny, iI, fP, nz, iJ, nA, nB, nC, iK, ek int32
	var cy, nD, nE, iL, nF, iM, nG, bR, nH, nI, nJ, a3, nK, nL, nM, nN int32
	var el, dj, nO, fQ, nP, nQ, nR, nS, nT, nU, nV, fR, nW, iN, bf, iO int32
	var nX, nY, nZ, n0, iP, n1, n2, n3, iQ, n4, n5, iR, n6, n7, n8, n9 int32
	var oa, iS, ob, fS, oc, em, en, dk, eo, od, fT, oe, of, og, oh, oi int32
	var iT, oj, ok, cz, iU, ol, om, on, oo, op, oq, or, iV, os, dl, iW int32
	var ot, iX, ou, fU, ov, iY, ow, ox, iZ, oy, i0, oz, oA, i1, fV, oB int32
	var oC, oD, oE, oF, oG, oH, i2, oI, oJ, oK, fW, oL, ep, oM, i3, i4 int32
	var dm, i5, i6, i7, dn, bS, oN, i8, fX, i9, oO, fY, fZ, oP, oQ, eq int32
	var do, er, es, a4, oR, f0, oS, oT, oU, oV, oW, oX, oY, f1, oZ, ja int32
	var bg, jb, o0, jc, o1, o2, o3, jd, o4, o5, o6, je, o7, o8, jf, o9 int32
	var pa, pb, pc, pd, jg, pe, jh, pf, ji, a5, a6, a0, ao, pg, jj, f2 int32
	var ph, pi, pj, dp, pk, pl, pm, al, pn, po, pp, jk, pq, et, pr, f3 int32
	var ps, pt, pu, pv, pw, jl, px, py, cA, jm, pz, pA, pB, pC, pD, pE int32
	var pF, jn, pG, dq, jo, pH, jp, pI, f4, pJ, jq, pK, pL, jr, pM, js int32
	var pN, pO, jt, f5, pP, pQ, pR, pS, pT, pU, pV, ju, pW, pX, pY, f6 int32
	var pZ, f7, p0, p1, dr, jv, p2, jw, p3, p4, bT, p5, p6, p7, a7, p8 int32
	var p9, qa, qb, eu, ds, qc, f8, qd, qe, qf, qg, qh, qi, qj, f9, qk int32
	var jx, bh, jy, ql, qm, qn, qo, jz, qp, qq, qr, jA, qs, qt, jB, qu int32
	var qv, qw, qx, qy, jC, qz, ga, qA, jD, jE, dt, a8, qB, jF, jG, jH int32
	var qC, qD, ev, ew, aj, aq, ar, qE, qF, qG, gb, qH, du, qI, jI, dv int32
	var qJ, qK, qL, gc, qM, gd, bU, qN, jJ, ex, bV, qO, qP, ey, qQ, qR int32
	var qS, ge, qT, gf, qU, qV, qW, qX, qY, qZ, gg, q0, q1, q2, ez, gh int32
	var gi, q3, q4, q5, q6, q7, q8, q9, ra, jK, jL, rb, rc, jM, rd, re int32
	var rf, rg, rh, ri, rj, gj, rk, rl, rm, jN, rn, aV, ro, gk, rp, gl int32
	var jO, jP, jQ, cB, bW, jR, bX, jS, jT, jU, cC, rq, gm, gn, jV, rr int32
	var eA, rs, dw, rt, gp, eB, eC, ru, jW, jX, dx, eD, eE, bY, cD, cE int32
	var gq, jY, jZ, j0, j1, j2, j3, j4, j5, j6, dy, cF, dz, bi, bj, bk int32
	var bl, rv, gr, ay, rw, rx, ry, gs, gt, dA, eF, rz, rA, rB, rC, rD int32
	var rE, gu, rF, rG, rH, eG, gv, gw, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var j7, j8, rQ, rR, j9, rS, rT, rU, rV, rW, rX, rY, gx, rZ, r0, r1 int32
	var ka, r2, eH, r3, gy, kb, eI, eJ, eK, eL, dB, r4, dC, r5, r6, r7 int32
	var r8, r9, sa, gz, sb, sc, sd, eM, gA, gB, se, sf, sg, sh, si, sj int32
	var sk, sl, kc, kd, sm, sn, ke, so, sp, sq, sr, ss, st, su, gC, sv int32
	var sw, sx, kf, sy, eN, sz, sA, sB, kg, gD, gE, bZ, eO, eP, eQ, eR int32
	var sC, kh, sD, ki, gF, aY, sE, sF, sG, gG, kj, sH, kk, kl, km, cG int32
	var dD, dE, dF, gH, dG, dH, cH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, cI, dW, dX, dY, dZ, d0, d1, d2, sI, d3, sJ int32
	var sK, sL, gI, sM, ak, az, aF, gJ, eS, eT, aG, am, d4, a9, aA, aH int32
	var as, at, au, aI, aJ, aK, aL, aM, aN, aO, aP, aB, aQ, aR, aS, aT int32
	var aC, aD, sN, kn, sO, sP, ap, sQ, sR, sS, b0, sT, eU, sU, sV, sW int32
	var eV, eW, sX, gK, sY, sZ, s0, s1, s2, s3, s4, gL, s5, ko, bm, kp int32
	var s6, s7, s8, s9, kq, ta, tb, tc, kr, td, te, ks, tf, tg, th, ti int32
	var tj, kt, tk, ku, kv, bn, tl, tm, kw, gM, tn, kx, ky, kz, gN, gO int32
	var to, tp, tq, kA, gP, eX, tr, kB, eY, kC, ts, gQ, gR, tt, cJ, eZ int32
	var tu, kD, tv, tw, tx, ty, tz, cK, tA, gS, tB, tC, tD, tE, tF, tG int32
	var tH, gT, tI, kE, bo, kF, tJ, tK, tL, tM, kG, tN, tO, tP, kH, tQ int32
	var tR, kI, tS, tT, tU, tV, tW, kJ, tX, kK, tY, kL, kM, tZ, kN, kO int32
	var e0, e1, t0, kP, t1, t2, bp, t3, t4, t5, bq, t6, e2, t7, t8, t9 int32
	var e3, e4, ua, gU, ub, uc, ud, ue, uf, ug, uh, gV, ui, kQ, br, kR int32
	var uj, uk, ul, um, kS, un, uo, up, kT, uq, ur, kU, us, ut, uu, uv int32
	var uw, kV, ux, kW, kX, e5, uy, d5, uz, uA, uB, gW, uC, kY, kZ, gX int32
	var gY, gZ, g0, g1, d6, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, uD, uE, e6, e7, uF int32
	var k0, uG, uH, uI, uJ, uK, e8, uL, uM, uN, uO, ho, hp, d7, k1, uP int32
	var uQ, uR, uS, uT, uU, uV, k2, uW, uX, hq, hr, uY, k3, uZ, u0, k4 int32
	var u1, u2, u3, u4, u5, u6, u7, e9, u8, u9, va, k5, vb, k6, vc, k7 int32
	var hs, ht, hu, hv, hw, hx, d8, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, vd, ve, fa int32
	var vf, k8, vg, vh, vi, vj, vk, fb, vl, vm, vn, vo, hU, hV, d9, k9 int32
	var vp, vq, vr, vs, vt, vu, vv, la, vw, vx, hW, hX, vy, lb, vz, vA int32
	var lc, vB, vC, vD, vE, vF, vG, vH, fc, vI, vJ, vK, ld, vL, le, vM int32
	var bs, cL, cM, hY, fd, fe, cN, cO, ea, cP, cQ, cR, b1, cS, b2, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, vN, lf int32
	var vO, vP, c8, vQ, vR, vS, bt, vT, vU, vV, vW, ff, fg, vX, hZ, vY int32
	var vZ, v0, v1, v2, v3, v4, h0, v5, lg, bu, lh, v6, v7, v8, v9, li int32
	var wa, wb, wc, lj, wd, we, lk, wf, wg, wh, wi, wj, ll, wk, lm, bv int32
	var b3, b4, a1, c9, b5, b6, bw, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, wl, da, wm int32
	var ln, wn, wo, wp, wq, wr, lo, ws, wt, eb, lp, wu, wv, ww, wx, wy int32
	var wz, wA, h1, wB, wC, lq, wD, ec, lr, wE, ba, wF, wG, ls, lt, wH int32
	var lu, lv, wI, wJ, lw, wK, wL, wM, wN, h2, wO, wP, lx, wQ, wR, ly int32
	var lz, wS, wT, wU, wV, wW, wX, lA, wY, wZ, w0, lB, w1, lC, w2, lD int32
	var bb, bx, aU, aW, h3, fh, by, bc, bz, ed, a2, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bd, bJ, bK, bL, av, aw, bM, bN, bO, bP, w3, w4 int32
	var lE, fi, fj, w5, h4, db, lF, w6, h5, lG, lH, lI, lJ, w7, bQ, be int32
	var h6, lK, w8, lL, w9, dc, dd, lM, xa, lN, xb, xc, xd, lO, xe, xf int32
	var lP, fk, fl, xg, h7, de, lQ, xh, h8, lR, lS, lT, lU, h9, xi, xj int32
	var lV, lW, xk, ia, ib, ic, xl, ee, fm, ct, cu, xm, lX, xn, xo, xp int32
	var cv, xq, lY, fn, fo, xr, id, xs, xt, xu, xv, xw, lZ, xx, xy, df int32
	var l4, xz, xA, xB, xC, xD, xE, xF, l5, xG, ef, l6, xH, l7, xI, ie int32
	var xJ, l8, xK, xL, l9, xM, ma, xN, xO, mb, ig, xP, xQ, xR, xS, xT int32
	var xU, xV, mc, xW, xX, xY, ih, xZ, fp, x0, md, me, mf, x1, mg, mh int32
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, x2, mK, x3, x4 int32
	var x5, x6, x7, x8, x9, mL, ya, yb, yc, yd, ye, yf, yg, mM, yh, yi int32
	var dg, ii, yj, mN, yk, yl, ym, yn, yo, yp, yq, yr, mO, ys, yt, yu int32
	var yv, yw, yx, yy, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, yz, yA, yB, yC, yD, yE, ae, yF, yG, yH int32
	var yI, yJ, yK, yL int64
	_, _ = wP, yk
	af = 0
	mP = m.G1
	if mP == 2 {
		goto T
	}
	aE = l0
	fq = l1
	cw = l2
	eg = l3
	ij = af
	fr = af
	ik = af
	fs = af
	ft = af
	il = af
	fu = af
	fv = af
	fw = af
	fx = af
	fy = af
	fz = af
	fA = af
	fB = af
	fC = af
	fD = af
	fE = af
	fF = af
	fG = af
	fH = af
	fI = af
	fJ = af
	fK = af
	fL = af
	fM = af
U:
	nn = m.G1
	if nn == 2 {
		goto V
	}
	fN = af
W:
	nu = m.G1
	if nu == 0 {
		goto X
	}
	eh = ij
	fO = ik
	dh = il
Y:
	nw = m.G1
	if nw == 0 {
		goto Z
	}
	ir = eg
	is = eh
	it = dh
	iu = fv
	iv = fw
	iw = fx
	ix = fC
	iy = fD
	iz = fE
	iA = fG
	iB = fH
	iC = fI
	iD = fJ
	iE = fK
	iF = fL
	iG = fM
aa:
	d = aE
	N = fq
	U = cw
	ei = ir
	ej = is
	aZ = fr
	V = fN
	c = fO
	aX = fs
	ax = ft
	J = it
	ag = fu
	K = iu
	O = iv
	P = iw
	ah = fy
	ai = fz
	ac = fA
	ab = fB
	L = ix
	W = iy
	Q = iz
	an = fF
	R = iA
	X = iB
	Y = iC
	S = iD
	T = iE
	Z = iF
	aa = iG
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = m.G1
	if nx == 0 {
		goto ab
	}
	di = ei
	cx = ej
ac:
	ny = m.G1
	if ny == 0 {
		goto ad
	}
	fP = di
ae:
	nz = m.G1
	iJ = 0
	if base.B2i32(nz == iJ)|base.B2i32(V == iJ) != 0 {
		goto af
	}
ag:
	nB = m.G1
	if nB == 0 {
		goto ah
	}
	ek = fP
	cy = cx
ai:
	nD = m.G1
	if nD == 0 {
		goto aj
	}
ak:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(V == 1) != 0 {
		goto al
	}
	bR = ek
am:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(V == 2) != 0 {
		goto an
	}
	a3 = aZ
ao:
	nK = m.G1
	if nK == 0 {
		goto ap
	}
	el = cy
	dj = aX
aq:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(V == 3) != 0 {
		goto ar
	}
	fS = el
as:
	oc = m.G1
	if oc == 0 {
		bv = d
		b3 = N
		b4 = U
		a1 = bR
		c9 = fS
		b5 = a3
		b6 = V
		bw = c
		b7 = dj
		b8 = ax
		b9 = J
		ca = ag
		cb = K
		cc = O
		cd = P
		ce = ah
		cf = ai
		cg = ac
		ch = ab
		ci = L
		cj = W
		ck = Q
		cl = an
		cm = R
		cn = X
		co = Y
		cp = S
		cq = T
		cr = Z
		cs = aa
		goto b
	}
	em = bR
	en = fS
	dk = a3
	eo = dj
at:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(V == 4) != 0 {
		goto au
	}
	ep = em
av:
	oM = m.G1
	if oM == 0 {
		goto aw
	}
	eq = ep
	do = en
	er = dk
	es = eo
	a4 = ax
ax:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(V == 5) != 0 {
		goto ay
	}
	jh = eq
az:
	pf = m.G1
	if pf == 0 {
		goto aA
	}
	ji = jh
	a5 = do
	a6 = er
	a0 = es
	ao = a4
aB:
	pg = m.G1
	if pg == 0 {
		goto aC
	}
	f2 = ji
aD:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(V == 6) != 0 {
		goto aE
	}
aF:
	pj = m.G1
	if pj != 0 {
		goto aG
	}
	dp = c - -64
aH:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(V == 7) != 0 {
		goto aI
	}
	al = an
aJ:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(V == 8) != 0 {
		goto aK
	}
aL:
	pp = m.G1
	if pp == 0 {
		goto aM
	}
	et = dp
aN:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(V == 9) != 0 {
		goto aO
	}
	f7 = et
aP:
	p0 = m.G1
	p1 = m.G1
	if p1 != 0 {
		goto aQ
	}
	dr = base.B2i32(f7 == 0)
aR:
	if dr != 0 {
		goto aS
	}
	jv = 1
aT:
	if jv != 0 {
		goto aU
	}
	jD = dr
	jE = a5
	dt = a6
	a8 = a0
aV:
	qB = m.G1
	if qB == 0 {
		goto aW
	}
	ev = jD
	ew = jE
	aj = ag
	aq = ah
	ar = ai
aX:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(V == 13) != 0 {
		goto aY
	}
	gb = ew
aZ:
	qH = m.G1
	if qH != 0 {
		goto a0
	}
	du = base.B2i32(gb == 0)
a1:
	qI = m.G1
	if qI == 0 {
		goto a2
	}
	dv = ev
a3:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(V == 14) != 0 {
		goto a4
	}
	gc = dt
a5:
	qM = m.G1
	if qM == 0 {
		gD = dv
		gE = du
		bZ = gc
		eO = a8
		eP = ao
		eQ = ac
		eR = ab
		goto o
	}
	gd = dv
	bU = gc
a6:
	qN = m.G1
	if qN == 0 {
		goto a7
	}
	ex = gd
	bV = du
a8:
	qO = m.G1
	if qO == 0 {
		goto a9
	}
	ey = ex
ba:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(V == 15) != 0 {
		goto bb
	}
	ge = ey
bc:
	qT = m.G1
	if qT == 0 {
		dy = ge
		cF = bV
		dz = bU
		bi = a8
		bj = ao
		bk = ac
		bl = ab
		goto d
	}
	gf = ge
bd:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(V == 16) != 0 {
		goto be
	}
	aV = ac
bf:
	ro = m.G1
	if ro == 0 {
		goto bg
	}
	j1 = gf
	j2 = bV
	j3 = bU
	j4 = a8
	j5 = ao
	j6 = ab
bh:
	dy = j1
	cF = j2
	dz = j3
	bi = j4
	bj = j5
	bk = aV
	bl = j6
d:
	rv = m.G1
	if rv == 0 {
		goto bi
	}
	gt = dy
	dA = cF
	eF = dz
bj:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(V == 17) != 0 {
		goto bk
	}
	eH = gt
bl:
	r3 = m.G1
	if r3 == 0 {
		goto bm
	}
	gy = eH
	kb = dA
	eI = eF
	eJ = bi
	eK = bj
	eL = bk
	dB = bl
bn:
	r4 = m.G1
	if r4 != 0 {
		goto bo
	}
	dC = c + 40
bp:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(V == 18) != 0 {
		goto bq
	}
	eN = gy
br:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(V == 19) != 0 {
		goto bs
	}
	kg = eI
bt:
	gD = eN
	gE = dC
	bZ = kg
	eO = eJ
	eP = eK
	eQ = eL
	eR = dB
o:
	sC = m.G1
	if sC == 0 {
		goto bu
	}
	kk = gD
	kl = gE
	km = eP
bv:
	cG = d
	dD = N
	dE = U
	dF = kk
	gH = kl
	dG = bZ
	dH = V
	cH = c
	dI = eO
	dJ = km
	dK = J
	dL = aj
	dM = K
	dN = O
	dO = P
	dP = aq
	dQ = ar
	dR = eQ
	dS = eR
	dT = L
	dU = W
	dV = Q
	cI = al
	dW = R
	dX = X
	dY = Y
	dZ = S
	d0 = T
	d1 = Z
	d2 = aa
p:
	sI = m.G1
	if sI != 0 {
		goto bw
	}
	d3 = cH + 52
bx:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(dH == 20) != 0 {
		goto by
	}
	gI = dF
bz:
	sM = m.G1
	if sM == 0 {
		bb = cG
		bx = dD
		aU = dE
		aW = gI
		h3 = d3
		fh = dG
		by = dH
		bc = cH
		bz = dI
		ed = dJ
		a2 = dK
		bA = dL
		bB = dM
		bC = dN
		bD = dO
		bE = dP
		bF = dQ
		bG = dR
		bH = dS
		bI = dT
		bd = dU
		bJ = dV
		bK = cI
		bL = dW
		av = dX
		aw = dY
		bM = dZ
		bN = d0
		bO = d1
		bP = d2
		goto q
	}
	ak = cG
	az = dD
	aF = dE
	gJ = gI
	eS = d3
	eT = dG
	aG = dH
	am = cH
	d4 = dI
	a9 = dJ
	aA = dK
	aH = dL
	as = dM
	at = dN
	au = dO
	aI = dP
	aJ = dQ
	aK = dR
	aL = dS
	aM = dT
	aN = dU
	aO = dV
	aP = cI
	aB = dW
	aQ = dX
	aR = dY
	aS = dZ
	aT = d0
	aC = d1
	aD = d2
bA:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(aG == 21) != 0 {
		goto bB
	}
	ap = gJ
bC:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(aG == 22) != 0 {
		goto bD
	}
	b0 = eT
bE:
	sT = m.G1
	if sT != 0 {
		goto bF
	}
	eU = base.B2i32(b0 == 0)
bG:
	sU = m.G1
	if sU == 0 {
		goto bH
	}
	eV = eU
	eW = d4
bI:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(aG == 23) != 0 {
		goto bJ
	}
	ku = eV
bK:
	kv = ku
	bn = eW
bL:
	tl = m.G1
	if tl == 0 {
		goto bM
	}
	gN = kv
	gO = b0
bN:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(aG == 24) != 0 {
		goto bO
	}
bP:
	tq = m.G1
	if tq == 0 {
		goto bQ
	}
	gP = gN
	eX = gO
bR:
	tr = m.G1
	if tr == 0 {
		goto bS
	}
	cJ = gP
	eZ = eX
bT:
	tu = m.G1
	if cJ != 0 {
		goto bU
	}
	kD = 1
bV:
	if kD != 0 {
		goto bW
	}
bX:
	ty = m.G1
	if ty == 0 {
		goto bY
	}
	cK = eZ
bZ:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(aG == 26) != 0 {
		goto b0
	}
	kK = cJ
b1:
	tY = m.G1
	if tY == 0 {
		goto b2
	}
b3:
	kL = kK
	kM = cK
b4:
	tZ = m.G1
	if tZ == 0 {
		goto b5
	}
	kO = kL
b6:
	e0 = kO
	e1 = kM
b7:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(aG == 27) != 0 {
		goto b8
	}
	bp = a9
b9:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(aG == 28) != 0 {
		goto ca
	}
	bq = e1
cb:
	t6 = m.G1
	if t6 != 0 {
		goto cc
	}
	e2 = base.B2i32(bq == 0)
cd:
	t7 = m.G1
	if t7 == 0 {
		goto ce
	}
	e3 = e2
	e4 = bn
cf:
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(aG == 29) != 0 {
		goto cg
	}
	kW = e3
ch:
	kX = kW
	e5 = e4
ci:
	uy = m.G1
	if uy != 0 {
		goto cj
	}
	d5 = am - -64
ck:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(aG == 30) != 0 {
		goto cl
	}
	gW = ap
cm:
	uC = m.G1
	if uC == 0 {
		bb = ak
		bx = az
		aU = aF
		aW = gW
		h3 = d5
		fh = bq
		by = aG
		bc = am
		bz = e5
		ed = bp
		a2 = aA
		bA = aH
		bB = as
		bC = at
		bD = au
		bE = aI
		bF = aJ
		bG = aK
		bH = aL
		bI = aM
		bd = aN
		bJ = aO
		bK = aP
		bL = aB
		av = aQ
		aw = aR
		bM = aS
		bN = aT
		bO = aC
		bP = aD
		goto q
	}
	kY = ak
	kZ = az
	gX = aF
	gY = gW
	gZ = d5
	g0 = bq
	g1 = aG
	d6 = am
	g2 = e5
	g3 = bp
	g4 = aA
	g5 = aH
	g6 = as
	g7 = at
	g8 = au
	g9 = aI
	ha = aJ
	hb = aK
	hc = aL
	hd = aM
	he = aN
	hf = aO
	hg = aP
	hh = aB
	hi = aQ
	hj = aR
	hk = aS
	hl = aT
	hm = aC
	hn = aD
cn:
	uD = m.G1
	if uD == 0 {
		goto co
	}
	e6 = kY
	e7 = kZ
cp:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(g1 == 31) != 0 {
		goto cq
	}
	k6 = e6
cr:
	vc = m.G1
	if vc == 0 {
		goto cs
	}
	k7 = k6
	hs = e7
	ht = gX
	hu = gY
	hv = gZ
	hw = g0
	hx = g1
	d8 = d6
	hy = g2
	hz = g3
	hA = g4
	hB = g5
	hC = g6
	hD = g7
	hE = g8
	hF = g9
	hG = ha
	hH = hb
	hI = hc
	hJ = hd
	hK = he
	hL = hf
	hM = hg
	hN = hh
	hO = hi
	hP = hj
	hQ = hk
	hR = hl
	hS = hm
	hT = hn
ct:
	vd = m.G1
	if vd == 0 {
		goto cu
	}
	fa = k7
cv:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(hx == 32) != 0 {
		goto cw
	}
	le = fa
cx:
	vM = m.G1
	if vM == 0 {
		goto cy
	}
	bs = le
	cL = hs
	cM = ht
	hY = hu
	fd = hv
	fe = hw
	cN = hx
	cO = d8
	ea = hy
	cP = hz
	cQ = hA
	cR = hB
	b1 = hC
	cS = hD
	b2 = hE
	cT = hF
	cU = hG
	cV = hH
	cW = hI
	cX = hJ
	cY = hK
	cZ = hL
	c0 = hM
	c1 = hN
	c2 = hO
	c3 = hP
	c4 = hQ
	c5 = hR
	c6 = hS
	c7 = hT
cz:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(cN == 33) != 0 {
		goto cA
	}
	c8 = hY
cB:
	vQ = m.G1
	if base.B2i32(vQ == 0)|base.B2i32(cN == 34) != 0 {
		goto cC
	}
	bt = fe
cD:
	vT = m.G1
	if vT == 0 {
		goto cE
	}
	ff = fd
	fg = ea
cF:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(cN == 35) != 0 {
		goto cG
	}
	lm = ff
cH:
	bv = bs
	b3 = cL
	b4 = cM
	a1 = c8
	c9 = lm
	b5 = bt
	b6 = cN
	bw = cO
	b7 = fg
	b8 = cP
	b9 = cQ
	ca = cR
	cb = b1
	cc = cS
	cd = b2
	ce = cT
	cf = cU
	cg = cV
	ch = cW
	ci = cX
	cj = cY
	ck = cZ
	cl = c0
	cm = c1
	cn = c2
	co = c3
	cp = c4
	cq = c5
	cr = c6
	cs = c7
b:
	wl = m.G1
	if wl != 0 {
		goto cI
	}
	da = bw - -64
cJ:
	wm = m.G1
	if base.B2i32(wm == 0)|base.B2i32(b6 == 36) != 0 {
		goto cK
	}
	lC = a1
cL:
	w2 = m.G1
	if w2 != 0 {
		goto cM
	}
	lD = 1
cN:
	bb = bv
	bx = b3
	aU = b4
	aW = lC
	h3 = da
	fh = b5
	by = b6
	bc = bw
	bz = b7
	ed = b8
	a2 = b9
	bA = ca
	bB = cb
	bC = cc
	bD = cd
	bE = ce
	bF = cf
	bG = cg
	bH = ch
	bI = ci
	bd = lD
	bJ = ck
	bK = cl
	bL = cm
	av = cn
	aw = co
	bM = cp
	bN = cq
	bO = cr
	bP = cs
q:
	w3 = m.G1
	if w3 == 0 {
		goto cO
	}
	ee = aW
	fm = h3
	ct = fh
	cu = ed
cP:
	xm = m.G1
	if ee != 0 {
		goto cQ
	}
	lX = 1
cR:
	if lX != 0 {
		goto cS
	}
	me = ee
	mf = fm
cT:
	x1 = m.G1
	if x1 == 0 {
		goto cU
	}
	mg = bb
	mh = bx
	mi = aU
	mj = me
	mk = mf
	ml = ct
	mm = by
	mn = bc
	mo = bz
	mp = cu
	mq = a2
	mr = bA
	ms = bB
	mt = bC
	mu = bD
	mv = bE
	mw = bF
	mx = bG
	my = bH
	mz = bI
	mA = bd
	mB = bJ
	mC = bK
	mD = bL
	mE = av
	mF = aw
	mG = bM
	mH = bN
	mI = bO
	mJ = bP
cV:
	x2 = m.G1
	if base.B2i32(x2 == 0)|base.B2i32(mm == 39) != 0 {
		goto cW
	}
cX:
	yy = m.G1
	if yy == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 116
	mT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(ad)))
	mV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	mX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	mY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m0 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	m1 = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	m2 = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	m3 = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	m4 = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	m5 = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	m6 = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	m7 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	m8 = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	m9 = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	na = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	nb = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	nc = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	nd = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	ne = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	nf = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	ng = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	nh = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	ni = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	nj = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	nk = *(*int32)(unsafe.Add(a, uint32(ad)+108))
	nl = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	nm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aE = mU
	fq = nm
	cw = mV
	eg = mW
	ij = mX
	fr = mY
	ik = mZ
	fs = m0
	ft = m1
	il = m2
	fu = m3
	fv = m4
	fw = m5
	fx = m6
	fy = m7
	fz = m8
	fA = m9
	fB = na
	fC = nb
	fD = nc
	fE = nd
	fF = nf
	fG = ne
	fH = ng
	fI = nh
	fJ = ni
	fK = nj
	fL = nk
	fM = nl
	goto U
a:
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = I
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD + 4
	yE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = e
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(ae)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+112)) = H
	yF = m.G2
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = yH + 116
	m.StepsLeft = b
	return 0
V:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	fN = nt
	goto W
X:
	nv = m.G0
	im = nv - 80
	m.G0 = im
	in = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	eh = base.B2i32(in == 65)
	fO = im
	dh = in
	goto Y
Z:
	if eh == 0 {
		goto cZ
	}
	ip = eh
c0:
	iq = eg + 1
	ir = iq
	is = ip
	it = aE + 200
	iu = aE + 264
	iv = aE + 188
	iw = iq & 65535
	ix = aE + 316
	iy = 0
	iz = aE + 276
	iA = aE + 180
	iB = cw + 24
	iC = cw + 16
	iD = aE + 288
	iE = aE + 284
	iF = aE + 196
	iG = aE + 192
	goto aa
cZ:
	io = base.B2i32(dh != 90)
	if dh != 90 {
		mg = aE
		mh = fq
		mi = cw
		mj = eg
		mk = io
		ml = fr
		mm = fN
		mn = fO
		mo = fs
		mp = ft
		mq = dh
		mr = fu
		ms = fv
		mt = fw
		mu = fx
		mv = fy
		mw = fz
		mx = fA
		my = fB
		mz = fC
		mA = fD
		mB = fE
		mC = fF
		mD = fG
		mE = fH
		mF = fI
		mG = fJ
		mH = fK
		mI = fL
		mJ = fM
		goto cV
	}
	ip = io
	goto c0
ab:
	iH = *(*int32)(unsafe.Add(a, uint32(J)))
	di = iH
	cx = base.B2i32(iH == 110)
	goto ac
ad:
	if cx != 0 {
		ji = di
		a5 = cx
		a6 = aZ
		a0 = aX
		ao = ax
		goto aB
	}
	iI = base.B2i32(di != 160)
	if di != 160 {
		ak = d
		az = N
		aF = U
		gJ = iI
		eS = cx
		eT = aZ
		aG = V
		am = c
		d4 = aX
		a9 = ax
		aA = J
		aH = ag
		as = K
		at = O
		au = P
		aI = ah
		aJ = ai
		aK = ac
		aL = ab
		aM = L
		aN = W
		aO = Q
		aP = an
		aB = R
		aQ = X
		aR = Y
		aS = S
		aT = T
		aC = Z
		aD = aa
		goto bA
	}
	fP = iI
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6873(m, d)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		e = d
		f = N
		g = U
		h = fP
		i = cx
		j = aZ
		k = c
		l = aX
		n = ax
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 0
		goto a
	}
	goto ag
ah:
	nC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nC
	yI = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = yI
	iK = *(*int32)(unsafe.Add(a, uint32(J)))
	ek = iK
	cy = base.B2i32(iK != 27)
	goto ai
aj:
	if cy != 0 {
		em = ek
		en = cy
		dk = aZ
		eo = aX
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = N
	goto ak
al:
	iL = 0
	m.StepsLeft = b - 1
	nF = Fn6899(m, d, 14, iL, iL, 98, P)
	a = m.M
	b = m.StepsLeft
	iM = 1
	nG = m.G1
	if nG == iM {
		e = d
		f = N
		g = U
		h = ek
		i = cy
		j = aZ
		k = c
		l = aX
		n = ax
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = iM
		goto a
	}
	bR = nF
	goto am
an:
	m.StepsLeft = b - 1
	nI = Fn6909(m, d, bR)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		e = d
		f = N
		g = U
		h = bR
		i = cy
		j = aZ
		k = c
		l = aX
		n = ax
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 2
		goto a
	}
	a3 = nI
	goto ao
ap:
	nL = base.B2i32(a3 == 0)
	if a3 == 0 {
		bv = d
		b3 = N
		b4 = U
		a1 = bR
		c9 = nL
		b5 = a3
		b6 = V
		bw = c
		b7 = aX
		b8 = ax
		b9 = J
		ca = ag
		cb = K
		cc = O
		cd = P
		ce = ah
		cf = ai
		cg = ac
		ch = ab
		ci = L
		cj = W
		ck = Q
		cl = an
		cm = R
		cn = X
		co = Y
		cp = S
		cq = T
		cr = Z
		cs = aa
		goto b
	}
	nM = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	nN = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	el = nN
	dj = nM
	goto aq
ar:
	fQ = 0
	nP = m.G1
	if nP == 2 {
		goto c1
	}
	fR = fQ
c2:
	nW = m.G1
	if nW == 0 {
		goto c3
	}
	bf = fQ
	iO = fQ
c4:
	nX = m.G1
	if nX == 0 {
		goto c5
	}
	n0 = m.G1
	iP = 0
	if base.B2i32(n0 == iP)|base.B2i32(fR == iP) != 0 {
		goto c6
	}
c7:
	n2 = m.G1
	if n2 == 0 {
		goto c8
	}
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(fR == 1) != 0 {
		goto c9
	}
da:
	n5 = m.G1
	if n5 == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ob = m.G1
	if ob == 1 {
		e = d
		f = N
		g = U
		h = bR
		i = el
		j = a3
		k = c
		l = dj
		n = ax
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 3
		goto a
	}
	fS = iS
	goto as
s:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = iR
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	iS = 0
	goto r
c1:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	fR = nV
	goto c2
c3:
	m.StepsLeft = b - 1
	iN = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	bf = iN
	iO = base.B2i32(iN == 0)
	goto c4
c5:
	if iO == 0 {
		goto dc
	}
dd:
	iS = base.B2i32(bf != 0)
	goto r
dc:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dj
	nY = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(bf)+21)) = uint8(nY)
	nZ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = nZ
	m.StepsLeft = b - 1
	Fn6835(m, K, bf)
	a = m.M
	b = m.StepsLeft
	goto dd
c6:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		iR = 0
		goto s
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	iQ = 1
	n4 = m.G1
	if n4 == iQ {
		iR = iQ
		goto s
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fT = 0
	oe = m.G1
	if oe == 2 {
		goto de
	}
	cz = em
	iU = fT
df:
	ol = m.G1
	if ol == 2 {
		goto dg
	}
	iV = fT
dh:
	os = m.G1
	if os == 0 {
		goto di
	}
	dl = iU
	iW = fT
dj:
	ot = m.G1
	if ot == 0 {
		goto dk
	}
	fU = cz
dl:
	ov = m.G1
	iY = 0
	if base.B2i32(ov == iY)|base.B2i32(iV == iY) != 0 {
		goto dm
	}
dn:
	ox = m.G1
	if ox == 0 {
		goto do
	}
	iZ = fU
dp:
	oy = m.G1
	if oy == 0 {
		goto dq
	}
	i0 = iZ
dr:
	oz = m.G1
	if oz == 0 {
		goto ds
	}
	i1 = dl
dt:
	fV = i1
t:
	oB = m.G1
	if oB == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	oL = m.G1
	if oL == 1 {
		e = d
		f = N
		g = U
		h = em
		i = en
		j = dk
		k = c
		l = eo
		n = ax
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 4
		goto a
	}
	ep = fW
	goto av
de:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 8
	oi = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(iT)))
	ok = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	cz = oj
	iU = ok
	goto df
dv:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = fU
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = dl
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 8
	fW = 0
	goto i
dg:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	iV = or
	goto dh
di:
	dl = 0
	iW = cz - 1
	goto dj
dk:
	switch iW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 31, 36, 80, 111:
	case 9, 51, 151:
		fV = dl
		goto t
	default:
		i0 = cz
		goto dr
	case 23, 150, 152, 153, 154, 155, 156, 157:
		iZ = cz
		goto dp
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cz*12)+uint32(_consts[52])))
	ou = base.B2i32(iX == 0)
	if iX == 0 {
		fV = dl
		goto t
	}
	fU = ou
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn7188(m, 16882932, 16875716, 13357, 16818871)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto dv
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	fW = 1
	goto i
ds:
	oA = *(*int32)(unsafe.Add(a, uint32(i0*12)+uint32(_consts[52])))
	i1 = base.B2i32(oA == 0)
	goto dt
du:
	fW = fV
	goto i
aw:
	if ep != 0 {
		bs = d
		cL = N
		cM = U
		hY = ep
		fd = en
		fe = dk
		cN = V
		cO = c
		ea = eo
		cP = ax
		cQ = J
		cR = ag
		b1 = K
		cS = O
		b2 = P
		cT = ah
		cU = ai
		cV = ac
		cW = ab
		cX = L
		cY = W
		cZ = Q
		c0 = an
		c1 = R
		c2 = X
		c3 = Y
		c4 = S
		c5 = T
		c6 = Z
		c7 = aa
		goto cz
	}
	i3 = Q
	i4 = dk
	dm = 0
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = i3
	i6 = i4
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = 19
	dn = *(*int32)(unsafe.Add(a, uint32(i5)))
	if dn == 0 {
		fY = i6
		fZ = i7
		goto u
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(dn+30))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(dn+28))))
	if oN&2 == 0 {
		goto dy
	}
	i8 = 1
	if bS&i8 == 0 {
		i3 = dn
		i4 = bS
		dm = i8
		goto dw
	}
	fX = 0
	i9 = 10
	oO = base.B2i32(dm&1 == fX)
	if dm&1 == fX {
		bv = d
		b3 = N
		b4 = U
		a1 = fX
		c9 = oO
		b5 = bS
		b6 = V
		bw = c
		b7 = dm
		b8 = i9
		b9 = J
		ca = ag
		cb = K
		cc = O
		cd = P
		ce = ah
		cf = ai
		cg = ac
		ch = ab
		ci = L
		cj = W
		ck = Q
		cl = an
		cm = R
		cn = X
		co = Y
		cp = S
		cq = T
		cr = Z
		cs = aa
		goto b
	}
	fY = bS
	fZ = i9
u:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eq = oQ
	do = oP
	er = fY
	es = dm
	a4 = fZ
	goto ax
dy:
	if bS&1 == 0 {
		i5 = dn
		i6 = bS
		goto dx
	}
	fY = bS
	fZ = i7
	goto u
ay:
	f0 = 0
	oS = m.G1
	if oS == 2 {
		goto dz
	}
	f1 = f0
dA:
	oZ = m.G1
	if oZ == 0 {
		goto dB
	}
	bg = f0
	jb = f0
dC:
	o0 = m.G1
	if o0 == 0 {
		goto dD
	}
dE:
	o3 = m.G1
	jd = 0
	if base.B2i32(o3 == jd)|base.B2i32(f1 == jd) != 0 {
		goto dF
	}
dG:
	o5 = m.G1
	if o5 == 0 {
		goto dH
	}
v:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(f1 == 1) != 0 {
		goto dI
	}
dJ:
	o8 = m.G1
	if o8 == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	pe = m.G1
	if pe == 1 {
		e = d
		f = N
		g = U
		h = eq
		i = do
		j = er
		k = c
		l = es
		n = a4
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 5
		goto a
	}
	jh = jg
	goto az
x:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = jf
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	jg = 0
	goto w
dz:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	f1 = oY
	goto dA
dB:
	m.StepsLeft = b - 1
	ja = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	bg = ja
	jb = base.B2i32(ja == 0)
	goto dC
dD:
	if jb == 0 {
		goto dL
	}
dM:
	jg = base.B2i32(bg != 0)
	goto w
dL:
	if 322 <= uint32(a4) {
		goto dE
	}
	if a4 == 96 {
		goto v
	}
	if a4 == 6 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = do
	jc = a4 << 3
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(bg)+21)) = uint8(o1)
	o2 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = o2
	m.StepsLeft = b - 1
	Fn6835(m, K, bg)
	a = m.M
	b = m.StepsLeft
	goto dM
dF:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		jf = 0
		goto x
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	je = 1
	o7 = m.G1
	if o7 == je {
		jf = je
		goto x
	}
	goto dJ
dK:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bv = d
	b3 = N
	b4 = U
	a1 = 0
	c9 = do
	b5 = er
	b6 = V
	bw = c
	b7 = es
	b8 = a4
	b9 = J
	ca = ag
	cb = K
	cc = O
	cd = P
	ce = ah
	cf = ai
	cg = ac
	ch = ab
	ci = L
	cj = W
	ck = Q
	cl = an
	cm = R
	cn = X
	co = Y
	cp = S
	cq = T
	cr = Z
	cs = aa
	goto b
aC:
	jj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jj
	yJ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = yJ
	f2 = jj
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn6873(m, d)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		e = d
		f = N
		g = U
		h = f2
		i = a5
		j = a6
		k = c
		l = a0
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 6
		goto a
	}
	goto aF
aG:
	dp = f2
	goto aH
aI:
	m.StepsLeft = b - 1
	pl = Fn7013(m, d, dp)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		e = d
		f = N
		g = U
		h = dp
		i = a5
		j = a6
		k = c
		l = a0
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = an
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 7
		goto a
	}
	al = pl
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn6911(m, d, N, al)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		e = d
		f = N
		g = U
		h = dp
		i = a5
		j = a6
		k = c
		l = a0
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 8
		goto a
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 164
	jk = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jk
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jk
	pq = *(*int32)(unsafe.Add(a, uint32(J)))
	et = pq
	goto aN
aO:
	f3 = 0
	ps = m.G1
	if ps == 2 {
		goto dN
	}
	cA = et
	jm = f3
dO:
	pz = m.G1
	if pz == 2 {
		goto dP
	}
	jn = f3
dQ:
	pG = m.G1
	if pG == 0 {
		goto dR
	}
	dq = jm
	jo = f3
dS:
	pH = m.G1
	if pH == 0 {
		goto dT
	}
	f4 = cA
dU:
	pJ = m.G1
	jq = 0
	if base.B2i32(pJ == jq)|base.B2i32(jn == jq) != 0 {
		goto dV
	}
dW:
	pL = m.G1
	if pL == 0 {
		goto dX
	}
	jr = f4
dY:
	pM = m.G1
	if pM == 0 {
		goto dZ
	}
	js = jr
d0:
	pN = m.G1
	if pN == 0 {
		goto d1
	}
	jt = dq
d2:
	f5 = jt
y:
	pP = m.G1
	if pP == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pZ = m.G1
	if pZ == 1 {
		e = d
		f = N
		g = U
		h = et
		i = a5
		j = a6
		k = c
		l = a0
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 9
		goto a
	}
	f7 = f6
	goto aP
dN:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 8
	pw = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(jl)))
	py = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	cA = px
	jm = py
	goto dO
d4:
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = 0
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 4
	pV = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = f4
	*(*int32)(unsafe.Add(a, uint32(ju)+4)) = dq
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 8
	f6 = 0
	goto j
dP:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	jn = pF
	goto dQ
dR:
	dq = 0
	jo = cA - 1
	goto dS
dT:
	switch jo {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 31, 36, 80, 111:
	case 9, 51, 151:
		f5 = dq
		goto y
	default:
		js = cA
		goto d0
	case 23, 150, 152, 153, 154, 155, 156, 157:
		jr = cA
		goto dY
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cA*12)+uint32(_consts[52])))
	pI = base.B2i32(jp == 0)
	if jp == 0 {
		f5 = dq
		goto y
	}
	f4 = pI
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn7188(m, 16882932, 16875716, 13357, 16818871)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		goto d4
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	f6 = 1
	goto j
d1:
	pO = *(*int32)(unsafe.Add(a, uint32(js*12)+uint32(_consts[52])))
	jt = base.B2i32(pO == 0)
	goto d2
d3:
	f6 = f5
	goto j
aQ:
	dr = f7
	goto aR
aS:
	jv = p0
	goto aT
aU:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(V == 10) != 0 {
		goto d5
	}
	bT = dr
d6:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(V == 11) != 0 {
		goto d7
	}
	a7 = a6
d8:
	p8 = m.G1
	if p8 == 0 {
		goto d9
	}
	eu = a5
	ds = a0
ea:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(V == 12) != 0 {
		goto eb
	}
	ga = eu
ec:
	qA = m.G1
	if qA == 0 {
		cG = d
		dD = N
		dE = U
		dF = bT
		gH = ga
		dG = a7
		dH = V
		cH = c
		dI = ds
		dJ = ao
		dK = J
		dL = ag
		dM = K
		dN = O
		dO = P
		dP = ah
		dQ = ai
		dR = ac
		dS = ab
		dT = L
		dU = W
		dV = Q
		cI = al
		dW = R
		dX = X
		dY = Y
		dZ = S
		d0 = T
		d1 = Z
		d2 = aa
		goto p
	}
	jD = bT
	jE = ga
	dt = a7
	a8 = ds
	goto aV
d5:
	jw = 0
	m.StepsLeft = b - 1
	p3 = Fn6899(m, d, 14, jw, jw, 130, P)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		e = d
		f = N
		g = U
		h = dr
		i = a5
		j = a6
		k = c
		l = a0
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 10
		goto a
	}
	bT = p3
	goto d6
d7:
	m.StepsLeft = b - 1
	p6 = Fn6909(m, d, bT)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		e = d
		f = N
		g = U
		h = bT
		i = a5
		j = a6
		k = c
		l = a0
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 11
		goto a
	}
	a7 = p6
	goto d8
d9:
	p9 = base.B2i32(a7 == 0)
	if a7 == 0 {
		cG = d
		dD = N
		dE = U
		dF = bT
		gH = p9
		dG = a7
		dH = V
		cH = c
		dI = a0
		dJ = ao
		dK = J
		dL = ag
		dM = K
		dN = O
		dO = P
		dP = ah
		dQ = ai
		dR = ac
		dS = ab
		dT = L
		dU = W
		dV = Q
		cI = al
		dW = R
		dX = X
		dY = Y
		dZ = S
		d0 = T
		d1 = Z
		d2 = aa
		goto p
	}
	qa = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	qb = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	eu = qb
	ds = qa
	goto ea
eb:
	f8 = 0
	qd = m.G1
	if qd == 2 {
		goto ed
	}
	f9 = f8
ee:
	qk = m.G1
	if qk == 0 {
		goto ef
	}
	bh = f8
	jy = f8
eg:
	ql = m.G1
	if ql == 0 {
		goto eh
	}
	qo = m.G1
	jz = 0
	if base.B2i32(qo == jz)|base.B2i32(f9 == jz) != 0 {
		goto ei
	}
ej:
	qq = m.G1
	if qq == 0 {
		goto ek
	}
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(f9 == 1) != 0 {
		goto el
	}
em:
	qt = m.G1
	if qt == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qz = m.G1
	if qz == 1 {
		e = d
		f = N
		g = U
		h = bT
		i = eu
		j = a7
		k = c
		l = ds
		n = ao
		o = J
		p = ag
		q = K
		r = O
		s = P
		t = ah
		u = ai
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 12
		goto a
	}
	ga = jC
	goto ec
A:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = jB
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	jC = 0
	goto z
ed:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	f9 = qj
	goto ee
ef:
	m.StepsLeft = b - 1
	jx = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	bh = jx
	jy = base.B2i32(jx == 0)
	goto eg
eh:
	if jy == 0 {
		goto eo
	}
ep:
	jC = base.B2i32(bh != 0)
	goto z
eo:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ds
	qm = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(bh)+21)) = uint8(qm)
	qn = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = qn
	m.StepsLeft = b - 1
	Fn6835(m, K, bh)
	a = m.M
	b = m.StepsLeft
	goto ep
ei:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		jB = 0
		goto A
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
el:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	jA = 1
	qs = m.G1
	if qs == jA {
		jB = jA
		goto A
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jG = jF - 1
	jH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	qC = *(*int32)(unsafe.Add(a, uint32(S)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC+12)))
	ev = jF
	ew = qD
	aj = jH
	aq = jG
	ar = jG - jH
	goto aX
aY:
	m.StepsLeft = b - 1
	qF = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, aj, ar)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		e = d
		f = N
		g = U
		h = ev
		i = ew
		j = dt
		k = c
		l = a8
		n = ao
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 13
		goto a
	}
	gb = qF
	goto aZ
a0:
	du = gb
	goto a1
a2:
	if du != 0 {
		gd = ev
		bU = dt
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	jI = 40
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jI
	dv = c + jI
	goto a3
a4:
	m.StepsLeft = b - 1
	qK = Fn6961(m, d, dv)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		e = d
		f = N
		g = U
		h = dv
		i = du
		j = dt
		k = c
		l = a8
		n = ao
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 14
		goto a
	}
	gc = qK
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 65
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(gd-2))))
	ex = jJ
	bV = base.B2i32(jJ == 63)
	goto a8
a9:
	if bV == 0 {
		goto eq
	}
er:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	ey = c + 32
	goto ba
eq:
	qP = base.B2i32(ex != 33)
	if ex != 33 {
		gf = qP
		goto bd
	}
	goto er
bb:
	m.StepsLeft = b - 1
	qR = Fn6838(m, K, aj, aq, 149, ey)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		e = d
		f = N
		g = U
		h = ey
		i = bV
		j = bU
		k = c
		l = a8
		n = ao
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 15
		goto a
	}
	ge = qR
	goto bc
be:
	qV = m.G1
	if qV == 2 {
		goto es
	}
	ez = L
	gh = aj
	gi = ar
et:
	q3 = m.G1
	q4 = m.G1
	if q4 == 2 {
		goto eu
	}
	jK = 0
ev:
	if base.B2i32(q3 == 0)|base.B2i32(jK == 0) != 0 {
		goto ew
	}
	jM = ez
ex:
	rd = m.G1
	if rd == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rn = m.G1
	if rn == 1 {
		e = d
		f = N
		g = U
		h = gf
		i = bV
		j = bU
		k = c
		l = a8
		n = ao
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = ac
		w = ab
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 16
		goto a
	}
	aV = jN
	goto bf
es:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 12
	qZ = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(gg)))
	q1 = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	ez = q0
	gh = q1
	gi = q2
	goto et
ez:
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = jL
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 4
	rj = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ez
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(gj)+8)) = gi
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 12
	jN = 0
	goto B
eu:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 4
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	jK = ra
	goto ev
ew:
	jL = 0
	m.StepsLeft = b - 1
	rb = Fn6815(m, ez, gh, gi, jL)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		goto ez
	}
	jM = rb
	goto ex
ey:
	jN = jM
	goto B
bg:
	gk = *(*int32)(unsafe.Add(a, uint32(Q)))
	rp = base.B2i32(gk == 0)
	if gk == 0 {
		dy = rp
		cF = bV
		dz = bU
		bi = a8
		bj = ao
		bk = aV
		bl = ab
		goto d
	}
	gl = 16
	jO = 73244475
	jP = (aV ^ int32(uint32(aV)>>(uint(gl)%32))) * jO
	jQ = (jP ^ int32(uint32(jP)>>(uint(gl)%32))) * jO
	cB = jQ ^ int32(uint32(jQ)>>(uint(gl)%32))
	bW = gk
	jR = bU
	bX = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = 8
	jT = *(*int32)(unsafe.Add(a, uint32(bW+jS)))
	jU = base.B2i32(uint32(jS) < uint32(jT))
	if jU == 0 {
		goto eB
	}
	dw = jT - 1
	rt = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	gp = cB
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = gp & dw
	eC = *(*int32)(unsafe.Add(a, uint32(rt+eB*24)))
	if eC == 0 {
		bY = eB
		cD = eC
		cE = dw
		goto e
	}
	ru = base.B2i32(eC == aV)
	if eC == aV {
		dx = eB
		eD = ru
		eE = dw
		goto C
	}
	jW = gp + 1
	jX = dw & (cB ^ jW)
	if jX != 0 {
		gp = jW
		goto eC
	}
	bY = eB
	cD = jX
	cE = dw
e:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bW+30))))
	if gq != 0 {
		dy = gq
		cF = cB
		dz = bY
		bi = cD
		bj = cE
		bk = aV
		bl = bX
		goto d
	}
	jY = bX + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if jZ != 0 {
		bW = jZ
		jR = bY
		bX = jY
		goto eA
	}
	dy = gq
	cF = cB
	dz = bY
	bi = cD
	bj = cE
	bk = aV
	bl = jY
	goto d
eD:
	j0 = base.B2i32(bX != -1)
	if bX != -1 {
		gy = j0
		kb = cB
		eI = dx
		eJ = eD
		eK = eE
		eL = aV
		dB = bX
		goto bn
	}
	j1 = j0
	j2 = cB
	j3 = dx
	j4 = eD
	j5 = eE
	j6 = bX
	goto bh
C:
	if dx != -1 {
		goto eD
	}
	bY = dx
	cD = eD
	cE = eE
	goto e
eB:
	cC = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if cC == 0 {
		bY = jR
		cD = jU
		cE = cC
		goto e
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	gm = rq
	gn = 0
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(gm)))
	rr = base.B2i32(aV == jV)
	if aV == jV {
		dx = gn
		eD = rr
		eE = cC
		goto C
	}
	eA = gn + 1
	rs = base.B2i32(cC != eA)
	if cC != eA {
		gm = gm + 24
		gn = eA
		goto eE
	}
	bY = eA
	cD = rs
	cE = cC
	goto e
bi:
	gr = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = b - 1
	ay = Fn7300(m, gr)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto k
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(ay-4))))
	if rw&3 == 0 {
		goto k
	}
	if gr == 0 {
		goto k
	}
	base.MemoryFill(m, ay, int32(0), gr)
k:
	rx = base.B2i32(ay == 0)
	if ay == 0 {
		kY = d
		kZ = N
		gX = U
		gY = rx
		gZ = cF
		g0 = ay
		g1 = V
		d6 = c
		g2 = bi
		g3 = bj
		g4 = J
		g5 = aj
		g6 = K
		g7 = O
		g8 = P
		g9 = aq
		ha = ar
		hb = bk
		hc = bl
		hd = L
		he = W
		hf = Q
		hg = al
		hh = R
		hi = X
		hj = Y
		hk = S
		hl = T
		hm = Z
		hn = aa
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ay))) = 2097171
	*(*int32)(unsafe.Add(a, uint32(ay+36))) = aq
	*(*int32)(unsafe.Add(a, uint32(ay+32))) = aj
	ry = *(*int32)(unsafe.Add(a, uint32(d)))
	gs = ry + 1
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	gt = gs
	dA = ay + 28
	eF = ay
	goto bj
bk:
	rA = m.G1
	if rA == 2 {
		goto eF
	}
	eG = L
	gv = aj
	gw = ar
eG:
	rI = m.G1
	rJ = m.G1
	if rJ == 2 {
		goto eH
	}
	j7 = 0
eI:
	if base.B2i32(rI == 0)|base.B2i32(j7 == 0) != 0 {
		goto eJ
	}
	j9 = eG
eK:
	rS = m.G1
	if rS == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	r2 = m.G1
	if r2 == 1 {
		e = d
		f = N
		g = U
		h = gt
		i = dA
		j = eF
		k = c
		l = bi
		n = bj
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = bk
		w = bl
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 17
		goto a
	}
	eH = ka
	goto bl
eF:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 12
	rE = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = *(*int32)(unsafe.Add(a, uint32(gu)))
	rG = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	eG = rF
	gv = rG
	gw = rH
	goto eG
eM:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = j8
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = eG
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(gx)+8)) = gw
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 12
	ka = 0
	goto D
eH:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	j7 = rP
	goto eI
eJ:
	j8 = 0
	m.StepsLeft = b - 1
	rQ = Fn6815(m, eG, gv, gw, j8)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		goto eM
	}
	j9 = rQ
	goto eK
eL:
	ka = j9
	goto D
bm:
	*(*int32)(unsafe.Add(a, uint32(dA))) = eH
	gD = eH
	gE = dA
	bZ = eF
	eO = bi
	eP = bj
	eQ = bk
	eR = bl
	goto o
bo:
	dC = kb
	goto bp
bq:
	r6 = m.G1
	if r6 == 2 {
		goto eN
	}
	eM = L
	gA = aj
	gB = ar
eO:
	se = m.G1
	sf = m.G1
	if sf == 2 {
		goto eP
	}
	kc = 0
eQ:
	if base.B2i32(se == 0)|base.B2i32(kc == 0) != 0 {
		goto eR
	}
	ke = eM
eS:
	so = m.G1
	if so == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	sy = m.G1
	if sy == 1 {
		e = d
		f = N
		g = U
		h = gy
		i = dC
		j = eI
		k = c
		l = eJ
		n = eK
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = eL
		w = dB
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 18
		goto a
	}
	eN = kf
	goto br
eN:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 12
	sa = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(gz)))
	sc = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	eM = sb
	gA = sc
	gB = sd
	goto eO
eU:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = kd
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = eM
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = gB
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 12
	kf = 0
	goto E
eP:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 4
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	kc = sl
	goto eQ
eR:
	kd = 0
	m.StepsLeft = b - 1
	sm = Fn6815(m, eM, gA, gB, kd)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		goto eU
	}
	ke = sm
	goto eS
eT:
	kf = ke
	goto E
bs:
	m.StepsLeft = b - 1
	sA = Fn7014(m, d, dC, eN, dB)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		e = d
		f = N
		g = U
		h = eN
		i = dC
		j = eI
		k = c
		l = eJ
		n = eK
		o = J
		p = aj
		q = K
		r = O
		s = P
		t = aq
		u = ar
		v = eL
		w = dB
		x = L
		y = W
		z = Q
		A = al
		B = R
		C = X
		D = Y
		E = S
		F = T
		G = Z
		H = aa
		I = 19
		goto a
	}
	kg = sA
	goto bt
bu:
	kh = bZ + 12
	sD = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = 1
	*(*int32)(unsafe.Add(a, uint32(kh))) = sD + ki
	gF = base.I32_wrap_i64(base.I64_extend_i32_u(ki) * base.I64_extend_i32_u(int32(20)))
	m.StepsLeft = b - 1
	aY = Fn7300(m, gF)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto l
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(aY-4))))
	if sE&3 == 0 {
		goto l
	}
	if gF == 0 {
		goto l
	}
	base.MemoryFill(m, aY, int32(0), gF)
l:
	sF = base.B2i32(aY == 0)
	if aY == 0 {
		k7 = d
		hs = N
		ht = U
		hu = aY
		hv = sF
		hw = bZ
		hx = V
		d8 = c
		hy = eO
		hz = eP
		hA = J
		hB = aj
		hC = K
		hD = O
		hE = P
		hF = aq
		hG = ar
		hH = eQ
		hI = eR
		hJ = L
		hK = W
		hL = Q
		hM = al
		hN = R
		hO = X
		hP = Y
		hQ = S
		hR = T
		hS = Z
		hT = aa
		goto ct
	}
	sG = *(*int32)(unsafe.Add(a, uint32(d)))
	gG = sG + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	kj = bZ + 8
	yK = *(*int64)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = yK
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = gG
	sH = 69
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(sH)
	kk = aY
	kl = kj
	km = gG
	goto bv
bw:
	d3 = gH
	goto bx
by:
	m.StepsLeft = b - 1
	sK = Fn6877(m, cG, cI, d3, dF)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		e = cG
		f = dD
		g = dE
		h = dF
		i = d3
		j = dG
		k = cH
		l = dI
		n = dJ
		o = dK
		p = dL
		q = dM
		r = dN
		s = dO
		t = dP
		u = dQ
		v = dR
		w = dS
		x = dT
		y = dU
		z = dV
		A = cI
		B = dW
		C = dX
		D = dY
		E = dZ
		F = d0
		G = d1
		H = d2
		I = 20
		goto a
	}
	gI = sK
	goto bz
bB:
	kn = 1
	m.StepsLeft = b - 1
	sO = Fn6899(m, ak, 14, 0, kn, 131, au)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == kn {
		e = ak
		f = az
		g = aF
		h = gJ
		i = eS
		j = eT
		k = am
		l = d4
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 21
		goto a
	}
	ap = sO
	goto bC
bD:
	m.StepsLeft = b - 1
	sR = Fn6909(m, ak, ap)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = eS
		j = eT
		k = am
		l = d4
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 22
		goto a
	}
	b0 = sR
	goto bE
bF:
	eU = eS
	goto bG
bH:
	if eU != 0 {
		kv = eU
		bn = d4
		goto bL
	}
	sV = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	sW = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	eV = sW
	eW = sV
	goto bI
bJ:
	gK = 0
	sY = m.G1
	if sY == 2 {
		goto eV
	}
	gL = gK
eW:
	s5 = m.G1
	if s5 == 0 {
		goto eX
	}
	bm = gK
	kp = gK
eY:
	s6 = m.G1
	if s6 == 0 {
		goto eZ
	}
	s9 = m.G1
	kq = 0
	if base.B2i32(s9 == kq)|base.B2i32(gL == kq) != 0 {
		goto e0
	}
e1:
	tb = m.G1
	if tb == 0 {
		goto e2
	}
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(gL == 1) != 0 {
		goto e3
	}
e4:
	te = m.G1
	if te == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	tk = m.G1
	if tk == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = eV
		j = b0
		k = am
		l = eW
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 23
		goto a
	}
	ku = kt
	goto bK
G:
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ks
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 4
	kt = 0
	goto F
eV:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	gL = s4
	goto eW
eX:
	m.StepsLeft = b - 1
	ko = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	bm = ko
	kp = base.B2i32(ko == 0)
	goto eY
eZ:
	if kp == 0 {
		goto e6
	}
e7:
	kt = base.B2i32(bm != 0)
	goto F
e6:
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = eW
	s7 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(bm)+21)) = uint8(s7)
	s8 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = s8
	m.StepsLeft = b - 1
	Fn6835(m, as, bm)
	a = m.M
	b = m.StepsLeft
	goto e7
e0:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		ks = 0
		goto G
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	kr = 1
	td = m.G1
	if td == kr {
		ks = kr
		goto G
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	kw = base.B2i32(tm != 141)
	if kw == 0 {
		goto e8
	}
	ky = kw
	kz = b0
e9:
	gN = ky
	gO = kz
	goto bN
e8:
	gM = ap + 2
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(gM))))
	kx = tn | 18
	*(*uint16)(unsafe.Add(a, uint32(gM))) = uint16(kx)
	ky = kx
	kz = gM
	goto e9
bO:
	m.StepsLeft = b - 1
	Fn6911(m, ak, az, ap)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = gN
		j = gO
		k = am
		l = bn
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 24
		goto a
	}
	goto bP
bQ:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	gP = base.B2i32(kA != 143)
	eX = kA
	goto bR
bS:
	if gP != 0 {
		goto fa
	}
	kB = 36
fb:
	eY = *(*int32)(unsafe.Add(a, uint32(kB+ap)))
	if eY == 0 {
		gR = eY
		goto m
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(eY-1))))
	ts = base.B2i32(kC != 58)
	if kC != 58 {
		gR = eY
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = 164
	gQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = gQ
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = gQ
	e0 = ts
	e1 = gQ
	goto b7
m:
	tt = *(*int32)(unsafe.Add(a, uint32(aA)))
	cJ = base.B2i32(tt != 52)
	eZ = gR
	goto bT
fa:
	if eX != 86 {
		gR = eX
		goto m
	}
	kB = 40
	goto fb
bU:
	kD = tu
	goto bV
bW:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(aG == 25) != 0 {
		goto fc
	}
fd:
	tx = m.G1
	if tx == 0 {
		kL = cJ
		kM = eZ
		goto b4
	}
	goto bX
fc:
	m.StepsLeft = b - 1
	Fn6873(m, ak)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = cJ
		j = eZ
		k = am
		l = bn
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 25
		goto a
	}
	goto fd
bY:
	tz = *(*int32)(unsafe.Add(a, uint32(aC)))
	cK = tz
	goto bZ
b0:
	gS = 0
	tB = m.G1
	if tB == 2 {
		goto fe
	}
	gT = gS
ff:
	tI = m.G1
	if tI == 0 {
		goto fg
	}
	bo = gS
	kF = gS
fh:
	tJ = m.G1
	if tJ == 0 {
		goto fi
	}
	tM = m.G1
	kG = 0
	if base.B2i32(tM == kG)|base.B2i32(gT == kG) != 0 {
		goto fj
	}
fk:
	tO = m.G1
	if tO == 0 {
		goto fl
	}
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(gT == 1) != 0 {
		goto fm
	}
fn:
	tR = m.G1
	if tR == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	tX = m.G1
	if tX == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = cJ
		j = cK
		k = am
		l = bn
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 26
		goto a
	}
	kK = kJ
	goto b1
I:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = kI
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	kJ = 0
	goto H
fe:
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE - 4
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	gT = tH
	goto ff
fg:
	m.StepsLeft = b - 1
	kE = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	bo = kE
	kF = base.B2i32(kE == 0)
	goto fh
fi:
	if kF == 0 {
		goto fp
	}
fq:
	kJ = base.B2i32(bo != 0)
	goto H
fp:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = 132
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cK
	tK = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(bo)+21)) = uint8(tK)
	tL = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = tL
	m.StepsLeft = b - 1
	Fn6835(m, as, bo)
	a = m.M
	b = m.StepsLeft
	goto fq
fj:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		kI = 0
		goto I
	}
	goto fk
fl:
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	kH = 1
	tQ = m.G1
	if tQ == kH {
		kI = kH
		goto I
	}
	goto fn
fo:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(at))) = 163
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK
	goto b3
b5:
	kN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = kN
	yL = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(am)+64)) = yL
	kO = kN
	goto b6
b8:
	kP = 0
	m.StepsLeft = b - 1
	t1 = Fn6899(m, ak, 14, kP, kP, 134, au)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = e0
		j = e1
		k = am
		l = bn
		n = a9
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 27
		goto a
	}
	bp = t1
	goto b9
ca:
	m.StepsLeft = b - 1
	t4 = Fn6909(m, ak, bp)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = e0
		j = e1
		k = am
		l = bn
		n = bp
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 28
		goto a
	}
	bq = t4
	goto cb
cc:
	e2 = e0
	goto cd
ce:
	if e2 != 0 {
		kX = e2
		e5 = bn
		goto ci
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	t9 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	e3 = t9
	e4 = t8
	goto cf
cg:
	gU = 0
	ub = m.G1
	if ub == 2 {
		goto fr
	}
	gV = gU
fs:
	ui = m.G1
	if ui == 0 {
		goto ft
	}
	br = gU
	kR = gU
fu:
	uj = m.G1
	if uj == 0 {
		goto fv
	}
	um = m.G1
	kS = 0
	if base.B2i32(um == kS)|base.B2i32(gV == kS) != 0 {
		goto fw
	}
fx:
	uo = m.G1
	if uo == 0 {
		goto fy
	}
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(gV == 1) != 0 {
		goto fz
	}
fA:
	ur = m.G1
	if ur == 0 {
		goto fB
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ux = m.G1
	if ux == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = e3
		j = bq
		k = am
		l = e4
		n = bp
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 29
		goto a
	}
	kW = kV
	goto ch
K:
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = kU
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 4
	kV = 0
	goto J
fr:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 4
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	gV = uh
	goto fs
ft:
	m.StepsLeft = b - 1
	kQ = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	br = kQ
	kR = base.B2i32(kQ == 0)
	goto fu
fv:
	if kR == 0 {
		goto fC
	}
fD:
	kV = base.B2i32(br != 0)
	goto J
fC:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = e4
	uk = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(br)+21)) = uint8(uk)
	ul = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = ul
	m.StepsLeft = b - 1
	Fn6835(m, as, br)
	a = m.M
	b = m.StepsLeft
	goto fD
fw:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		kU = 0
		goto K
	}
	goto fx
fy:
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	kT = 1
	uq = m.G1
	if uq == kT {
		kU = kT
		goto K
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	d5 = kX
	goto ck
cl:
	m.StepsLeft = b - 1
	uA = Fn6877(m, ak, ap, d5, bp)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		e = ak
		f = az
		g = aF
		h = ap
		i = d5
		j = bq
		k = am
		l = e5
		n = bp
		o = aA
		p = aH
		q = as
		r = at
		s = au
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = aB
		C = aQ
		D = aR
		E = aS
		F = aT
		G = aC
		H = aD
		I = 30
		goto a
	}
	gW = uA
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = 64
	uE = *(*int32)(unsafe.Add(a, _consts[22]))
	e6 = d6 + 16
	e7 = uE
	goto cp
cq:
	k0 = 0
	uG = m.G1
	if uG == 2 {
		goto fE
	}
	ho = e7
	hp = 16944681
	d7 = e6
	k1 = k0
fF:
	uP = m.G1
	if uP == 2 {
		goto fG
	}
	k2 = k0
fH:
	uW = m.G1
	if uW == 0 {
		goto fI
	}
	hr = k1
fJ:
	uY = m.G1
	k3 = 0
	if base.B2i32(uY == k3)|base.B2i32(k2 == k3) != 0 {
		goto fK
	}
	k4 = d7
fL:
	u1 = m.G1
	if u1 == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	vb = m.G1
	if vb == 1 {
		e = e6
		f = e7
		g = gX
		h = gY
		i = gZ
		j = g0
		k = d6
		l = g2
		n = g3
		o = g4
		p = g5
		q = g6
		r = g7
		s = g8
		t = g9
		u = ha
		v = hb
		w = hc
		x = hd
		y = he
		z = hf
		A = hg
		B = hh
		C = hi
		D = hj
		E = hk
		F = hl
		G = hm
		H = hn
		I = 31
		goto a
	}
	k6 = k5
	goto cr
fE:
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ - 16
	uK = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(uK)))
	uL = *(*int32)(unsafe.Add(a, uint32(e8)))
	uM = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	ho = uL
	hp = uM
	d7 = uN
	k1 = uO
	goto fF
fN:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = 0
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = ho
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = hr
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 16
	k5 = 0
	goto L
fG:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	k2 = uV
	goto fH
fI:
	uX = m.G0
	hq = uX - 16
	m.G0 = hq
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = d7
	hr = hq
	goto fJ
fK:
	m.StepsLeft = b - 1
	uZ = Fn7123(m, ho, hp, d7)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto fN
	}
	k4 = uZ
	goto fL
fM:
	m.G0 = hr + 16
	k5 = k4
	goto L
cs:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(d8))) = 20
	ve = *(*int32)(unsafe.Add(a, _consts[22]))
	fa = ve
	goto cv
cw:
	k8 = 0
	vg = m.G1
	if vg == 2 {
		goto fO
	}
	hU = fa
	hV = 16944681
	d9 = d8
	k9 = k8
fP:
	vp = m.G1
	if vp == 2 {
		goto fQ
	}
	la = k8
fR:
	vw = m.G1
	if vw == 0 {
		goto fS
	}
	hX = k9
fT:
	vy = m.G1
	lb = 0
	if base.B2i32(vy == lb)|base.B2i32(la == lb) != 0 {
		goto fU
	}
	lc = d9
fV:
	vB = m.G1
	if vB == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	vL = m.G1
	if vL == 1 {
		e = fa
		f = hs
		g = ht
		h = hu
		i = hv
		j = hw
		k = d8
		l = hy
		n = hz
		o = hA
		p = hB
		q = hC
		r = hD
		s = hE
		t = hF
		u = hG
		v = hH
		w = hI
		x = hJ
		y = hK
		z = hL
		A = hM
		B = hN
		C = hO
		D = hP
		E = hQ
		F = hR
		G = hS
		H = hT
		I = 32
		goto a
	}
	le = ld
	goto cx
fO:
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj - 16
	vk = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(vk)))
	vl = *(*int32)(unsafe.Add(a, uint32(fb)))
	vm = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	vo = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	hU = vl
	hV = vm
	d9 = vn
	k9 = vo
	goto fP
fX:
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = 0
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG + 4
	vH = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = hU
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = hX
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK + 16
	ld = 0
	goto M
fQ:
	vq = m.G2
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = vs - 4
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	la = vv
	goto fR
fS:
	vx = m.G0
	hW = vx - 16
	m.G0 = hW
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = d9
	hX = hW
	goto fT
fU:
	m.StepsLeft = b - 1
	vz = Fn7123(m, hU, hV, d9)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		goto fX
	}
	lc = vz
	goto fV
fW:
	m.G0 = hX + 16
	ld = lc
	goto M
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	lf = 0
	m.StepsLeft = b - 1
	vO = Fn6899(m, bs, 14, lf, lf, 98, b2)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		e = bs
		f = cL
		g = cM
		h = hY
		i = fd
		j = fe
		k = cO
		l = ea
		n = cP
		o = cQ
		p = cR
		q = b1
		r = cS
		s = b2
		t = cT
		u = cU
		v = cV
		w = cW
		x = cX
		y = cY
		z = cZ
		A = c0
		B = c1
		C = c2
		D = c3
		E = c4
		F = c5
		G = c6
		H = c7
		I = 33
		goto a
	}
	c8 = vO
	goto cB
cC:
	m.StepsLeft = b - 1
	vR = Fn6909(m, bs, c8)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		e = bs
		f = cL
		g = cM
		h = c8
		i = fd
		j = fe
		k = cO
		l = ea
		n = cP
		o = cQ
		p = cR
		q = b1
		r = cS
		s = b2
		t = cT
		u = cU
		v = cV
		w = cW
		x = cX
		y = cY
		z = cZ
		A = c0
		B = c1
		C = c2
		D = c3
		E = c4
		F = c5
		G = c6
		H = c7
		I = 34
		goto a
	}
	bt = vR
	goto cD
cE:
	vU = base.B2i32(bt == 0)
	if bt == 0 {
		bv = bs
		b3 = cL
		b4 = cM
		a1 = c8
		c9 = vU
		b5 = bt
		b6 = cN
		bw = cO
		b7 = ea
		b8 = cP
		b9 = cQ
		ca = cR
		cb = b1
		cc = cS
		cd = b2
		ce = cT
		cf = cU
		cg = cV
		ch = cW
		ci = cX
		cj = cY
		ck = cZ
		cl = c0
		cm = c1
		cn = c2
		co = c3
		cp = c4
		cq = c5
		cr = c6
		cs = c7
		goto b
	}
	vV = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	vW = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	ff = vW
	fg = vV
	goto cF
cG:
	hZ = 0
	vY = m.G1
	if vY == 2 {
		goto fY
	}
	h0 = hZ
fZ:
	v5 = m.G1
	if v5 == 0 {
		goto f0
	}
	bu = hZ
	lh = hZ
f1:
	v6 = m.G1
	if v6 == 0 {
		goto f2
	}
	v9 = m.G1
	li = 0
	if base.B2i32(v9 == li)|base.B2i32(h0 == li) != 0 {
		goto f3
	}
f4:
	wb = m.G1
	if wb == 0 {
		goto f5
	}
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(h0 == 1) != 0 {
		goto f6
	}
f7:
	we = m.G1
	if we == 0 {
		goto f8
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	wk = m.G1
	if wk == 1 {
		e = bs
		f = cL
		g = cM
		h = c8
		i = ff
		j = bt
		k = cO
		l = fg
		n = cP
		o = cQ
		p = cR
		q = b1
		r = cS
		s = b2
		t = cT
		u = cU
		v = cV
		w = cW
		x = cX
		y = cY
		z = cZ
		A = c0
		B = c1
		C = c2
		D = c3
		E = c4
		F = c5
		G = c6
		H = c7
		I = 35
		goto a
	}
	lm = ll
	goto cH
O:
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = lk
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj + 4
	ll = 0
	goto N
fY:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 4
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	h0 = v4
	goto fZ
f0:
	m.StepsLeft = b - 1
	lg = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	bu = lg
	lh = base.B2i32(lg == 0)
	goto f1
f2:
	if lh == 0 {
		goto f9
	}
ga:
	ll = base.B2i32(bu != 0)
	goto N
f9:
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = fg
	v7 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(bu)+21)) = uint8(v7)
	v8 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = v8
	m.StepsLeft = b - 1
	Fn6835(m, b1, bu)
	a = m.M
	b = m.StepsLeft
	goto ga
f3:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	wa = m.G1
	if wa == 1 {
		lk = 0
		goto O
	}
	goto f4
f5:
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	lj = 1
	wd = m.G1
	if wd == lj {
		lk = lj
		goto O
	}
	goto f7
f8:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	da = c9
	goto cJ
cK:
	ln = 0
	wn = m.G1
	if wn == 2 {
		goto gb
	}
	eb = bv
	lp = ln
gc:
	wu = m.G1
	if wu == 2 {
		goto gd
	}
	h1 = ln
ge:
	wB = m.G1
	if wB != 0 {
		goto gf
	}
	wC = m.G0
	lq = wC - 16
	m.G0 = lq
	wD = *(*int32)(unsafe.Add(a, uint32(da)))
	ec = lq
	lr = base.B2i32(wD != 160)
gg:
	wE = m.G1
	if lr|wE == 0 {
		goto gh
	}
	wJ = m.G1
	lw = 0
	if base.B2i32(wJ == lw)|base.B2i32(h1 == lw) != 0 {
		goto gi
	}
gj:
	wL = m.G1
	if wL == 0 {
		goto gk
	}
gl:
	wM = m.G1
	if wM == 0 {
		goto gm
	}
	h2 = eb
gn:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(h1 == 1) != 0 {
		goto gp
	}
gq:
	wR = m.G1
	if wR == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w1 = m.G1
	if w1 == 1 {
		e = bv
		f = b3
		g = b4
		h = a1
		i = da
		j = b5
		k = bw
		l = b7
		n = b8
		o = b9
		p = ca
		q = cb
		r = cc
		s = cd
		t = ce
		u = cf
		v = cg
		w = ch
		x = ci
		y = cj
		z = ck
		A = cl
		B = cm
		C = cn
		D = co
		E = cp
		F = cq
		G = cr
		H = cs
		I = 36
		goto a
	}
	lC = lB
	goto cL
gb:
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq - 8
	wr = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(wr)))
	ws = *(*int32)(unsafe.Add(a, uint32(lo)))
	wt = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	eb = ws
	lp = wt
	goto gc
Q:
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = lz
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW + 4
	wX = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = ly
	*(*int32)(unsafe.Add(a, uint32(lA)+4)) = ec
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 8
	lB = 0
	goto P
gd:
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx - 4
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	h1 = wA
	goto ge
gf:
	ec = lp
	lr = 0
	goto gg
gh:
	m.StepsLeft = b - 1
	ba = Fn7302(m, 1, 28)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = a1
	wF = 9
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(wF)
	wG = *(*int32)(unsafe.Add(a, uint32(eb)))
	ls = wG + 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ls
	lt = da + 8
	wH = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = wH
	lu = *(*int32)(unsafe.Add(a, uint32(da+4)))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = lu
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = lu
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ls
	if a1 != 0 {
		goto gs
	}
	lv = lt
gt:
	wI = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = wI
	m.G0 = ec + 16
	lB = ba
	goto P
gs:
	lv = a1 + 12
	goto gt
gi:
	m.StepsLeft = b - 1
	Fn7188(m, 16886665, 16875716, 2338, 16845710)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		ly = eb
		lz = 0
		goto Q
	}
	goto gj
gk:
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	*(*int32)(unsafe.Add(a, uint32(ec))) = 28
	wN = *(*int32)(unsafe.Add(a, _consts[22]))
	h2 = wN
	goto gn
gp:
	m.StepsLeft = b - 1
	wP = Fn7259(m, h2, 16944681, ec)
	a = m.M
	b = m.StepsLeft
	lx = 1
	wQ = m.G1
	if wQ == lx {
		ly = h2
		lz = lx
		goto Q
	}
	goto gq
gr:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	lD = cj
	goto cN
cO:
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if w4 == 65 {
		goto gu
	}
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if xb == 8 {
		goto gv
	}
gw:
	lO = aU + 2
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	xf = xe & 65531
	*(*uint16)(unsafe.Add(a, uint32(lO))) = uint16(xf)
gx:
	lP = *(*int32)(unsafe.Add(a, uint32(aw)))
	fk = lP + 1
	if fk == 0 {
		goto f
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if uint32(fk) < uint32(fl) {
		goto gy
	}
	if fl != 0 {
		goto gz
	}
	h7 = 4
gA:
	if uint32(h7) < uint32(fl) {
		goto f
	}
	de = h7
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(de) < uint32(fk) {
		goto gC
	}
	lQ = aw + 8
	xh = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.StepsLeft = b - 1
	h8 = Fn7303(m, xh, de<<2)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = de
	*(*int32)(unsafe.Add(a, uint32(lQ))) = h8
	lR = *(*int32)(unsafe.Add(a, uint32(aw)))
	lS = lR
	lT = h8
	lU = lR + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(aw))) = lU
	*(*int32)(unsafe.Add(a, uint32(lT+lS<<2))) = aW
f:
	h9 = aU + 8
	xi = *(*int32)(unsafe.Add(a, uint32(h9)))
	if xi == 0 {
		goto gE
	}
gF:
	lV = 12
	lW = aU + lV
	xk = *(*int32)(unsafe.Add(a, uint32(aW+lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = xk
	ia = lW
	ib = h9
	ic = ed
R:
	xl = *(*int32)(unsafe.Add(a, uint32(a2)))
	ee = base.B2i32(xl != 3)
	fm = ia
	ct = ib
	cu = ic
	goto cP
gu:
	lE = *(*int32)(unsafe.Add(a, uint32(av)))
	fi = lE + 1
	if fi == 0 {
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(fi) < uint32(fj) {
		goto gG
	}
	if fj != 0 {
		goto gH
	}
	h4 = 4
gI:
	if uint32(h4) < uint32(fj) {
		goto g
	}
	db = h4
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(db) < uint32(fi) {
		goto gK
	}
	lF = av + 8
	w6 = *(*int32)(unsafe.Add(a, uint32(lF)))
	m.StepsLeft = b - 1
	h5 = Fn7303(m, w6, db<<2)
	a = m.M
	b = m.StepsLeft
	if h5 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(av+4))) = db
	*(*int32)(unsafe.Add(a, uint32(lF))) = h5
	lG = *(*int32)(unsafe.Add(a, uint32(av)))
	lH = lG
	lI = h5
	lJ = lG + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(av))) = lJ
	*(*int32)(unsafe.Add(a, uint32(lI+lH<<2))) = aW
g:
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if w7 != 8 {
		dc = fh
		dd = ed
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if be == 6 {
		dc = be
		dd = bQ
		goto c
	}
	if be == 65 {
		dc = be
		dd = bQ
		goto c
	}
	if be == 122 {
		dc = be
		dd = bQ
		goto c
	}
	h6 = 2
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+h6))))
	w8 = base.B2i32(lK&h6 == 0)
	if lK&h6 == 0 {
		dc = be
		dd = bQ
		goto c
	}
	lL = 2
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+lL))))
	if w9&lL != 0 {
		ia = w8
		ib = be
		ic = bQ
		goto R
	}
	dc = be
	dd = bQ
c:
	lM = aU + 2
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	lN = xa & 65533
	*(*uint16)(unsafe.Add(a, uint32(lM))) = uint16(lN)
	ia = lN
	ib = dc
	ic = dd
	goto R
gG:
	w5 = *(*int32)(unsafe.Add(a, uint32(av+8)))
	lH = lE
	lI = w5
	lJ = fi
	goto gL
gH:
	h4 = fj << 1
	goto gI
gK:
	if 0 <= db {
		db = db << 1
		goto gJ
	}
	goto g
gv:
	xc = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(xc))))
	if xd == 143 {
		goto gx
	}
	goto gw
gy:
	xg = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	lS = lP
	lT = xg
	lU = fk
	goto gD
gz:
	h7 = fl << 1
	goto gA
gC:
	if 0 <= de {
		de = de << 1
		goto gB
	}
	goto f
gE:
	xj = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = xj
	goto gF
cQ:
	lX = xm
	goto cR
cS:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(by == 37) != 0 {
		goto gM
	}
gN:
	xp = m.G1
	if xp == 0 {
		goto gO
	}
	fn = ee
	fo = fm
gP:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(by == 38) != 0 {
		goto gQ
	}
	fp = fn
gR:
	x0 = m.G1
	if fp != 0 {
		goto gS
	}
	md = 1
gT:
	if md == 0 {
		d = bb
		N = bx
		U = aU
		ei = fp
		ej = fo
		aZ = ct
		V = by
		c = bc
		aX = bz
		ax = cu
		J = a2
		ag = bA
		K = bB
		O = bC
		P = bD
		ah = bE
		ai = bF
		ac = bG
		ab = bH
		L = bI
		W = bd
		Q = bJ
		an = bK
		R = bL
		X = av
		Y = aw
		S = bM
		T = bN
		Z = bO
		aa = bP
		goto h
	}
	me = fp
	mf = fo
	goto cT
gM:
	m.StepsLeft = b - 1
	Fn6873(m, bb)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		e = bb
		f = bx
		g = aU
		h = ee
		i = fm
		j = ct
		k = bc
		l = bz
		n = cu
		o = a2
		p = bA
		q = bB
		r = bC
		s = bD
		t = bE
		u = bF
		v = bG
		w = bH
		x = bI
		y = bd
		z = bJ
		A = bK
		B = bL
		C = av
		D = aw
		E = bM
		F = bN
		G = bO
		H = bP
		I = 37
		goto a
	}
	goto gN
gO:
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	xq = base.B2i32(cv == 110)
	if cv == 110 {
		d = bb
		N = bx
		U = aU
		ei = cv
		ej = xq
		aZ = ct
		V = by
		c = bc
		aX = bz
		ax = cu
		J = a2
		ag = bA
		K = bB
		O = bC
		P = bD
		ah = bE
		ai = bF
		ac = bG
		ab = bH
		L = bI
		W = bd
		Q = bJ
		an = bK
		R = bL
		X = av
		Y = aw
		S = bM
		T = bN
		Z = bO
		aa = bP
		goto h
	}
	lY = base.B2i32(cv == 160)
	if cv == 160 {
		d = bb
		N = bx
		U = aU
		ei = cv
		ej = lY
		aZ = ct
		V = by
		c = bc
		aX = bz
		ax = cu
		J = a2
		ag = bA
		K = bB
		O = bC
		P = bD
		ah = bE
		ai = bF
		ac = bG
		ab = bH
		L = bI
		W = bd
		Q = bJ
		an = bK
		R = bL
		X = av
		Y = aw
		S = bM
		T = bN
		Z = bO
		aa = bP
		goto h
	}
	fn = cv
	fo = lY
	goto gP
gQ:
	id = 0
	xs = m.G1
	if xs == 2 {
		goto gU
	}
	df = fn
	l4 = id
gV:
	xz = m.G1
	if xz == 2 {
		goto gW
	}
	l5 = id
gX:
	xG = m.G1
	if xG == 0 {
		goto gY
	}
	ef = l4
	l6 = id
gZ:
	xH = m.G1
	if xH == 0 {
		goto g0
	}
	ie = df
g1:
	xJ = m.G1
	l8 = 0
	if base.B2i32(xJ == l8)|base.B2i32(l5 == l8) != 0 {
		goto g2
	}
g3:
	xL = m.G1
	if xL == 0 {
		goto g4
	}
	l9 = ie
g5:
	xM = m.G1
	if xM == 0 {
		goto g6
	}
	ma = l9
g7:
	xN = m.G1
	if xN == 0 {
		goto g8
	}
	mb = ef
g9:
	ig = mb
S:
	xP = m.G1
	if xP == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	xZ = m.G1
	if xZ == 1 {
		e = bb
		f = bx
		g = aU
		h = fn
		i = fo
		j = ct
		k = bc
		l = bz
		n = cu
		o = a2
		p = bA
		q = bB
		r = bC
		s = bD
		t = bE
		u = bF
		v = bG
		w = bH
		x = bI
		y = bd
		z = bJ
		A = bK
		B = bL
		C = av
		D = aw
		E = bM
		F = bN
		G = bO
		H = bP
		I = 38
		goto a
	}
	fp = ih
	goto gR
gU:
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv - 8
	xw = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(xw)))
	xx = *(*int32)(unsafe.Add(a, uint32(lZ)))
	xy = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	df = xx
	l4 = xy
	goto gV
hb:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = 0
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = ie
	*(*int32)(unsafe.Add(a, uint32(mc)+4)) = ef
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 8
	ih = 0
	goto n
gW:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 4
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	l5 = xF
	goto gX
gY:
	ef = 0
	l6 = df - 1
	goto gZ
g0:
	switch l6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 31, 36, 80, 111:
	case 9, 51, 151:
		ig = ef
		goto S
	default:
		ma = df
		goto g7
	case 23, 150, 152, 153, 154, 155, 156, 157:
		l9 = df
		goto g5
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(df*12)+uint32(_consts[52])))
	xI = base.B2i32(l7 == 0)
	if l7 == 0 {
		ig = ef
		goto S
	}
	ie = xI
	goto g1
g2:
	m.StepsLeft = b - 1
	Fn7188(m, 16882932, 16875716, 13357, 16818871)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		goto hb
	}
	goto g3
g4:
	base.Wasm_trap_unreachable()
	for {
	}
g6:
	ih = 1
	goto n
g8:
	xO = *(*int32)(unsafe.Add(a, uint32(ma*12)+uint32(_consts[52])))
	mb = base.B2i32(xO == 0)
	goto g9
ha:
	ih = ig
	goto n
gS:
	md = x0
	goto gT
cU:
	m.G0 = bc + 80
	m.StepsLeft = b
	return bd
cW:
	mK = 0
	x3 = m.G1
	if x3 == 2 {
		goto hc
	}
	mL = mK
hd:
	ya = m.G1
	if ya == 2 {
		goto he
	}
	mM = mK
hf:
	yh = m.G1
	if yh == 0 {
		goto hg
	}
	ii = mL
hh:
	yj = m.G1
	mN = 0
	if base.B2i32(yj == mN)|base.B2i32(mM == mN) != 0 {
		goto hi
	}
hj:
	ym = m.G1
	if ym == 0 {
		goto hk
	}
hl:
	yx = m.G1
	if yx == 1 {
		e = mg
		f = mh
		g = mi
		h = mj
		i = mk
		j = ml
		k = mn
		l = mo
		n = mp
		o = mq
		p = mr
		q = ms
		r = mt
		s = mu
		t = mv
		u = mw
		v = mx
		w = my
		x = mz
		y = mA
		z = mB
		A = mC
		B = mD
		C = mE
		D = mF
		E = mG
		F = mH
		G = mI
		H = mJ
		I = 39
		goto a
	}
	goto cX
hc:
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 - 4
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	mL = x9
	goto hd
hm:
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = 0
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	mO = 4
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + mO
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = ii
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw + mO
	goto hl
he:
	yb = m.G2
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = yd - 4
	ye = m.G2
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	mM = yg
	goto hf
hg:
	yi = m.G0
	dg = yi - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = 14106
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = 16802237
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(dg))) = 16926133
	ii = dg
	goto hh
hi:
	m.StepsLeft = b - 1
	yk = Fn7259(m, 18572104, 16955816, ii)
	a = m.M
	b = m.StepsLeft
	yl = m.G1
	if yl == 1 {
		goto hm
	}
	goto hj
hk:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, iB, iC, iD, iE, iF, N, iG, iH, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, c int32
	var e, K, L, aF, fI, fJ, fK, c9, da, af, fL, fM, bo, at, ag, aI int32
	var ah, ai, aj, fN, ak, al, am, i4, i5, i6, i7, i8, i9, ja, g, jb int32
	var jc, aG, fO, jd, je, fP, fQ, bR, db, fR, fS, fT, fU, fV, bp, d int32
	var bS, bT, bq, au, f, h, jf, fW, fX, fY, jg, jh, X, ji, jj, fZ int32
	var jk, a5, jl, bU, jm, jn, jo, bV, bW, bX, jp, dc, jq, jr, js, jt int32
	var ju, jv, jw, dd, jx, f0, aJ, f1, jy, jz, jA, jB, f2, jC, jD, jE int32
	var f3, jF, jG, f4, jH, jI, jJ, jK, jL, f5, jM, f6, f7, a6, a7, jN int32
	var f8, jO, a8, j, jP, jQ, jR, jS, f9, ga, gb, de, jT, jU, jV, gc int32
	var gd, jW, jX, jY, bY, bZ, b0, jZ, df, j0, j1, j2, j3, j4, j5, j6 int32
	var dg, j7, ge, aK, gf, j8, j9, ka, kb, gg, kc, kd, ke, gh, kf, kg int32
	var gi, kh, ki, kj, kk, kl, gj, km, gk, dh, di, dj, kn, gl, dk, ko int32
	var gm, kp, dl, br, dm, aL, i, kq, dn, kr, b1, a0, ks, kt, ku, b2 int32
	var kv, kw, kx, do, dp, ky, kz, aD, dq, dr, kA, ds, b3, bs, kB, bt int32
	var kC, gn, kD, kE, kF, dt, Z, kG, kH, gp, kI, du, kJ, dv, kK, gq int32
	var kL, gr, gs, kM, kN, kO, gt, kP, kQ, kR, kS, kT, kU, kV, gu, kW int32
	var kX, kY, kZ, k0, k1, k2, gv, k3, k4, a9, dw, k5, gw, k6, k7, k8 int32
	var k9, la, lb, lc, ld, gx, le, lf, lg, lh, li, lj, lk, gy, ll, b4 int32
	var bu, bv, lm, ln, lo, aa, lp, dx, dy, dz, gz, gA, av, Y, gB, ab int32
	var ac, an, ao, aw, ax, gC, gD, gE, ay, aA, az, lq, lr, dA, ls, b5 int32
	var lt, b6, lu, gF, gG, lv, gH, gI, dB, b7, b8, b9, lw, lx, ly, gJ int32
	var gK, ca, ba, lz, cb, lA, gL, lB, lC, gM, dC, lD, lE, lF, bw, gN int32
	var gO, gP, gQ, cc, dD, lG, gR, lH, lI, aB, lJ, lK, lL, bb, lM, cd int32
	var lN, lO, lP, ce, cf, lQ, dE, lR, lS, lT, lU, lV, lW, lX, dF, lY int32
	var gS, aM, gT, lZ, l5, l6, l7, gU, l8, l9, ma, gV, mb, mc, gW, md int32
	var me, mf, mg, mh, gX, mi, gY, gZ, bc, mj, mk, bd, ml, mm, mn, mo int32
	var g0, g1, g2, dG, mp, mq, mr, g3, g4, ms, mt, mu, cg, ch, mv, dH int32
	var mw, mx, my, mz, mA, mB, mC, dI, mD, g5, aN, g6, mE, mF, mG, mH int32
	var g7, mI, mJ, mK, g8, mL, mM, g9, mN, mO, mP, mQ, mR, ha, mS, hb int32
	var dJ, dK, mT, hc, mU, dL, mV, bx, ci, mW, mX, mY, be, mZ, m0, hd int32
	var m1, cj, dM, m2, m3, m4, m5, he, ck, cl, by, bz, m6, m7, m8, cm int32
	var m9, cn, hf, hg, hh, co, O, aO, bf, ap, aq, ad, ar, as, Q, R int32
	var S, T, U, V, na, a1, nb, bA, nc, hi, nd, ne, nf, dN, ng, hj int32
	var nh, bg, bB, ni, dO, nj, nk, nl, nm, nn, no, np, hk, nq, hl, cp int32
	var nr, ns, cq, dP, cr, cs, nt, ct, dQ, nu, hm, nv, nw, nx, ny, nz int32
	var nA, nB, dR, nC, hn, dS, aP, aH, nD, nE, nF, dT, nG, nH, cu, bC int32
	var nI, nJ, nK, aC, nL, nM, ho, nN, cv, a2, nO, nP, nQ, nR, cw, nS int32
	var hp, nT, nU, nV, bD, nW, hq, nX, nY, nZ, n0, hr, n1, cx, dU, bh int32
	var n2, dV, n3, n4, n5, n6, n7, n8, n9, dW, oa, hs, aQ, ht, ob, oc int32
	var od, oe, hu, of, og, oh, hv, oi, oj, hw, ok, ol, om, on, oo, hx int32
	var op, hy, oq, hz, hA, dX, bE, hB, or, dY, ae, os, ot, cy, bF, hC int32
	var dZ, hD, hE, d0, d1, d2, cz, ou, ov, cA, cB, ow, d3, cC, a3, hF int32
	var bi, bj, ox, bk, oy, oz, oA, oB, bG, oC, hG, oD, oE, oF, oG, oH int32
	var cD, bl, oI, d4, oJ, oK, oL, oM, oN, oO, oP, d5, oQ, hH, a4, hI int32
	var oR, oS, oT, oU, hJ, oV, oW, oX, hK, oY, oZ, hL, o0, o1, o2, o3 int32
	var o4, o5, o6, aR, aS, bH, bI, bJ, bK, aT, aU, aV, aW, aX, aY, o7 int32
	var cE, cF, aE, d6, d7, o8, d8, o9, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, pa, pb, cG, cH int32
	var pc, hM, pd, pe, pf, pg, ph, cI, pi, pj, pk, pl, et, eu, bL, hN int32
	var pm, pn, po, pp, pq, pr, ps, hO, pt, pu, ev, ew, pv, hP, pw, px int32
	var hQ, py, pz, pA, pB, pC, pD, pE, cJ, pF, pG, pH, hR, pI, hS, pJ int32
	var hT, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, pK, pL, cK, pM, hU, pN, pO, pP, pQ, pR, cL int32
	var pS, pT, pU, pV, eR, eS, bM, hV, pW, pX, pY, pZ, p0, p1, p2, hW int32
	var p3, p4, eT, eU, p5, hX, p6, p7, hY, p8, p9, qa, qb, qc, qd, qe int32
	var cM, qf, qg, qh, hZ, qi, h0, qj, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, qk, h1, ql int32
	var qm, qn, qo, qp, qq, qr, h2, qs, qt, qu, qv, qw, qx, qy, h3, qz int32
	var qA, bm, fg, qB, h4, qC, qD, qE, qF, qG, qH, qI, qJ, h5, qK, qL int32
	var qM, qN, qO, qP, qQ, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, qR, h6 int32
	var qS, qT, qU, qV, qW, qX, qY, h7, qZ, q0, q1, q2, q3, q4, q5, h8 int32
	var q6, q7, bn, fG, q8, h9, q9, ra, rb, rc, rd, re, rf, rg, ia, rh int32
	var ri, rj, rk, rl, rm, rn, cN, ib, ic, id, ie, bN, ig, ih, ii, ij int32
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, ro int32
	var fH, rp, iz, bO, cO, cP, cQ, cR, bP, aZ, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, bQ, c6, c7, c8, rq, rr, rs, rt int32
	var iA, ru, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, rv, rw, rx, ry, rz int32
	var rA, P, rB, rC, rD int32
	var rE, rF, rG, rH, rI int64
	_, _, _, _ = k6, nt, qC, q9
	W = 0
	iB = m.G1
	if iB == 2 {
		goto B
	}
	c = l0
	e = l1
	K = l2
	L = l3
	aF = l4
	fI = W
	fJ = W
	fK = W
	c9 = W
	da = W
	af = W
	fL = W
	fM = W
	bo = W
	at = W
	ag = W
	aI = W
	ah = W
	ai = W
	aj = W
	fN = W
	ak = W
	al = W
	am = W
C:
	i4 = m.G1
	if i4 == 2 {
		goto D
	}
	g = W
E:
	jb = m.G1
	if jb == 0 {
		goto F
	}
	bp = fI
	d = fJ
	bS = fK
	bT = c9
	bq = da
	au = fL
	f = fM
	h = fN
G:
	jf = m.G1
	fW = 0
	if base.B2i32(jf == fW)|base.B2i32(g == fW) != 0 {
		goto H
	}
	X = bS
I:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
	a5 = bT
K:
	jl = m.G1
	if jl != 0 {
		goto L
	}
	bU = base.B2i32(a5 == 0)
M:
	jm = m.G1
	if jm == 0 {
		goto N
	}
	bV = bU
	bW = a5
	bX = bq
O:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	f6 = bV
Q:
	f7 = f6
	a6 = bW
	a7 = bX
R:
	jN = m.G1
	if jN == 0 {
		goto S
	}
	a8 = f7
	j = bo
T:
	jP = m.G1
	if jP == 0 {
		goto U
	}
V:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
X:
	jS = m.G1
	if jS == 0 {
		goto Y
	}
	gb = a8
Z:
	de = gb
aa:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
ac:
	jV = m.G1
	if jV == 0 {
		goto ad
	}
	gd = de
ae:
	jW = m.G1
	if jW == 0 {
		goto af
	}
	bY = gd
	bZ = a6
	b0 = a7
ag:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
	gk = bY
ai:
	dh = gk
	di = bZ
	dj = b0
g:
	kn = m.G1
	if kn == 0 {
		goto aj
	}
	dl = aF
	br = dh
	dm = di
	aL = dj
	i = aI
ak:
	kq = m.G1
	if kq == 0 {
		goto al
	}
	b1 = dl
	a0 = dm
am:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	b2 = b1
ao:
	kv = m.G1
	if kv == 0 {
		goto ap
	}
	dp = br
aq:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	aD = b2
	dq = dp
	dr = a0
h:
	kA = m.G1
	if kA == 0 {
		goto at
	}
	b3 = dq
	bs = dr
au:
	kB = m.G1
	if kB == 0 {
		goto av
	}
	bt = b3
aw:
	kC = m.G1
	if bt != 0 {
		goto ax
	}
	gn = 1
ay:
	if gn != 0 {
		goto az
	}
aA:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(g == 9) != 0 {
		goto aB
	}
aC:
	lk = m.G1
	if lk == 0 {
		goto aD
	}
	gy = bt
aE:
	ll = m.G1
	if ll == 0 {
		goto aF
	}
	b4 = gy
	bu = bs
	bv = aL
aG:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(g == 10) != 0 {
		goto aH
	}
	aa = b4
aI:
	lp = m.G1
	if lp == 0 {
		goto aJ
	}
	gz = aD
	gA = X
	av = bu
	Y = bv
	gB = au
	ab = at
	ac = ag
	an = ah
	ao = ai
	aw = ak
	ax = al
aK:
	gC = gz
	gD = gA
	gE = af
	ay = gB
	aA = aj
	az = am
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = m.G1
	if lq == 0 {
		goto aM
	}
	dA = gC
aN:
	ls = m.G1
	if ls == 0 {
		goto aO
	}
	b7 = dA
	b8 = gD
	b9 = gE
aP:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(g == 11) != 0 {
		goto aQ
	}
	gJ = b7
aR:
	gK = gJ
	ca = b8
	ba = b9
aS:
	lz = m.G1
	if lz != 0 {
		goto aT
	}
	cb = d + 80
aU:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(g == 12) != 0 {
		goto aV
	}
aW:
	lC = m.G1
	if lC == 0 {
		goto aX
	}
	dC = cb
aY:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(g == 13) != 0 {
		goto aZ
	}
a0:
	lF = m.G1
	if lF == 0 {
		goto a1
	}
	cc = dC
	dD = ca
a2:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(g == 14) != 0 {
		goto a3
	}
	aB = dD
a4:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(g == 15) != 0 {
		goto a5
	}
	bb = cc
a6:
	lM = m.G1
	if lM != 0 {
		goto a7
	}
	cd = base.B2i32(bb == 0)
a8:
	lN = m.G1
	if lN == 0 {
		goto a9
	}
	ce = bb
	cf = cd
ba:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(g == 16) != 0 {
		goto bb
	}
	gY = ce
bc:
	gZ = gY
	bc = cf
bd:
	mj = m.G1
	if mj == 0 {
		goto be
	}
	bd = gZ
bf:
	ml = m.G1
	if ml == 0 {
		goto bg
	}
bh:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(g == 17) != 0 {
		goto bi
	}
bj:
	mo = m.G1
	if mo == 0 {
		goto bk
	}
	g2 = bd
bl:
	dG = g2
bm:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(g == 18) != 0 {
		goto bn
	}
bo:
	mr = m.G1
	if mr == 0 {
		goto bp
	}
	g4 = dG
bq:
	ms = m.G1
	if ms == 0 {
		goto br
	}
	cg = g4
	ch = bc
bs:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(g == 19) != 0 {
		goto bt
	}
	hb = cg
bu:
	dJ = hb
	dK = ch
i:
	mT = m.G1
	if mT == 0 {
		goto bv
	}
	bx = dJ
	ci = dK
bw:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(g == 20) != 0 {
		goto bx
	}
	be = ci
by:
	mZ = m.G1
	if mZ == 0 {
		goto bz
	}
	cj = bx
	dM = aA
bA:
	m2 = m.G1
	if m2 == 0 {
		goto bB
	}
bC:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(g == 21) != 0 {
		goto bD
	}
j:
	m5 = m.G1
	if m5 == 0 {
		goto bE
	}
	ck = cj
	cl = ay
	by = dM
	bz = az
bF:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(g == 22) != 0 {
		goto bG
	}
	cm = cl
bH:
	m9 = m.G1
	if m9 == 0 {
		goto bI
	}
	hg = ck
	hh = aB
bJ:
	co = hg
	O = aa
	aO = hh
	bf = av
	ap = Y
	aq = be
	ad = cm
	ar = ab
	as = ac
	Q = an
	R = ao
	S = by
	T = aw
	U = ax
	V = bz
k:
	na = m.G1
	if na != 0 {
		goto bK
	}
	a1 = base.B2i32(co != 6)
bL:
	nb = m.G1
	if nb == 0 {
		goto bM
	}
	bA = L
bN:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(g == 23) != 0 {
		goto bO
	}
bP:
	ne = m.G1
	if ne == 0 {
		goto bQ
	}
	dN = K
bR:
	ng = m.G1
	if ng == 0 {
		goto bS
	}
	bg = dN
	bB = bA
bT:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(g == 24) != 0 {
		goto bU
	}
	hn = bf
bV:
	dS = bg
	aP = bB
	aH = hn
bW:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(g == 25) != 0 {
		goto bX
	}
bY:
	nF = m.G1
	if nF == 0 {
		goto bZ
	}
	cu = dS
	bC = a1
b0:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 26) != 0 {
		goto b1
	}
	aC = aO
b2:
	nL = m.G1
	if nL == 0 {
		goto b3
	}
	cv = cu
	a2 = bC
b4:
	nO = m.G1
	if nO == 0 {
		goto b5
	}
b6:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(g == 27) != 0 {
		goto b7
	}
l:
	nR = m.G1
	if nR != 0 {
		goto b8
	}
	cw = d + 40
b9:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(g == 28) != 0 {
		goto ca
	}
cb:
	nU = m.G1
	if nU == 0 {
		goto cc
	}
	bD = cw
cd:
	nW = m.G1
	if bD != 0 {
		goto ce
	}
	hq = 1
cf:
	if hq != 0 {
		goto cg
	}
ch:
	n0 = m.G1
	if n0 == 0 {
		goto ci
	}
	cx = bD
	dU = aP
	bh = a2
cj:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(g == 30) != 0 {
		goto ck
	}
	hy = cx
cl:
	oq = m.G1
	if oq == 0 {
		goto cm
	}
	hA = hy
cn:
	dX = hA
	bE = dU
	hB = bh
co:
	or = m.G1
	if or == 0 {
		goto cp
	}
	cC = dX
	a3 = bE
	hF = hB
	bi = aC
	bj = aH
cq:
	ox = m.G1
	if ox != 0 {
		goto cr
	}
	bk = d + 80
cs:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(g == 31) != 0 {
		goto ct
	}
cu:
	oA = m.G1
	if oA == 0 {
		goto cv
	}
	bG = cC
cw:
	oC = m.G1
	if bG != 0 {
		goto cx
	}
	hG = 1
cy:
	if hG != 0 {
		goto cz
	}
cA:
	oG = m.G1
	if oG == 0 {
		goto cB
	}
	cD = bG
	bl = bk
cC:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(g == 33) != 0 {
		goto cD
	}
cE:
	o6 = m.G1
	if o6 == 0 {
		goto cF
	}
cG:
	aR = cD
	aS = a3
	bH = bl
	bI = bi
	bJ = bj
	bK = ap
	aT = aq
	aU = ad
	aV = f
	aW = j
	aX = ar
	aY = as
m:
	o7 = m.G1
	if o7 == 0 {
		goto cH
	}
	ea = aR
	eb = aS
	ec = bH
	ed = O
	ee = bI
	ef = bJ
	eg = bK
	eh = aT
	ei = aU
	ej = aV
	ek = aW
	el = aX
	em = aY
	en = Q
	eo = R
	ep = S
	eq = T
	er = U
	es = V
cI:
	pa = m.G1
	if pa == 0 {
		goto cJ
	}
	cG = c
	cH = e
cK:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(g == 34) != 0 {
		goto cL
	}
	hS = cG
cM:
	pJ = m.G1
	if pJ == 0 {
		goto cN
	}
	hT = hS
	ex = cH
	ey = ea
	ez = eb
	eA = ec
	eB = ed
	eC = ee
	eD = ef
	eE = eg
	eF = eh
	eG = ei
	eH = ej
	eI = ek
	eJ = el
	eK = em
	eL = en
	eM = eo
	eN = ep
	eO = eq
	eP = er
	eQ = es
cO:
	pK = m.G1
	if pK == 0 {
		goto cP
	}
	cK = hT
cQ:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(g == 35) != 0 {
		goto cR
	}
	h0 = cK
cS:
	qj = m.G1
	if qj == 0 {
		goto cT
	}
	eV = h0
	eW = ex
	eX = ey
	eY = ez
	eZ = eA
	e0 = eB
	e1 = eC
	e2 = eD
	e3 = eE
	e4 = eF
	e5 = eG
	e6 = eH
	e7 = eI
	e8 = eJ
	e9 = eK
	fa = eL
	fb = eM
	fc = eN
	fd = eO
	fe = eP
	ff = eQ
cU:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(g == 36) != 0 {
		goto cV
	}
cW:
	qQ = m.G1
	if qQ == 0 {
		goto cX
	}
	fh = eV
	fi = eW
	fj = eX
	fk = eY
	fl = eZ
	fm = e0
	fn = d
	fo = e1
	fp = g
	fq = e2
	fr = e3
	fs = e4
	ft = e5
	fu = e6
	fv = e7
	fw = e8
	fx = e9
	fy = i
	fz = fa
	fA = fb
	fB = fc
	fC = h
	fD = fd
	fE = fe
	fF = ff
cY:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(fp == 37) != 0 {
		goto cZ
	}
c0:
	rn = m.G1
	if rn == 0 {
		goto c1
	}
	cN = fh
	ib = fi
	ic = fj
	id = fk
	ie = fl
	bN = fm
	ig = fn
	ih = fo
	ii = fp
	ij = fq
	ik = fr
	il = fs
	im = ft
	in = fu
	io = fv
	ip = fw
	iq = fx
	ir = fy
	is = fz
	it = fA
	iu = fB
	iv = fC
	iw = fD
	ix = fE
	iy = fF
c2:
	ro = m.G1
	if ro == 0 {
		goto c3
	}
	iz = ie
c4:
	bO = cN
	cO = ib
	cP = ic
	cQ = id
	cR = iz
	bP = bN
	aZ = ig
	cS = ih
	cT = ii
	cU = ij
	cV = ik
	cW = il
	cX = im
	cY = in
	cZ = io
	c0 = ip
	c1 = iq
	c2 = ir
	c3 = is
	c4 = it
	c5 = iu
	bQ = iv
	c6 = iw
	c7 = ix
	c8 = iy
b:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(cT == 38) != 0 {
		goto c5
	}
c6:
	rs = m.G1
	if rs == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 96
	iF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(N)))
	iH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	iK = *(*int32)(unsafe.Add(a, uint32(N)+20))
	iL = *(*int32)(unsafe.Add(a, uint32(N)+24))
	iM = *(*int32)(unsafe.Add(a, uint32(N)+28))
	iN = *(*int32)(unsafe.Add(a, uint32(N)+32))
	iO = *(*int32)(unsafe.Add(a, uint32(N)+36))
	iP = *(*int32)(unsafe.Add(a, uint32(N)+40))
	iQ = *(*int32)(unsafe.Add(a, uint32(N)+44))
	iR = *(*int32)(unsafe.Add(a, uint32(N)+48))
	iS = *(*int32)(unsafe.Add(a, uint32(N)+52))
	iT = *(*int32)(unsafe.Add(a, uint32(N)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(N)+60))
	iV = *(*int32)(unsafe.Add(a, uint32(N)+64))
	iW = *(*int32)(unsafe.Add(a, uint32(N)+68))
	iX = *(*int32)(unsafe.Add(a, uint32(N)+72))
	iY = *(*int32)(unsafe.Add(a, uint32(N)+76))
	iZ = *(*int32)(unsafe.Add(a, uint32(N)+80))
	i0 = *(*int32)(unsafe.Add(a, uint32(N)+84))
	i1 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	i2 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	i3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = iG
	e = i3
	K = iH
	L = iI
	aF = iJ
	fI = iK
	fJ = iL
	fK = iM
	c9 = iN
	da = iO
	af = iP
	fL = iQ
	fM = iR
	bo = iS
	at = iT
	ag = iU
	aI = iV
	ah = iW
	ai = iX
	aj = iY
	fN = iZ
	ak = i0
	al = i1
	am = i2
	goto C
a:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = J
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(P)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(P)+92)) = I
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 96
	m.StepsLeft = b
	return 0
D:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	g = ja
	goto E
F:
	jc = m.G0
	aG = jc - 112
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+96)) = 0
	fO = c + 372
	jd = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aG + 96
	je = *(*int32)(unsafe.Add(a, uint32(c+196)))
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = je
	fP = c + 188
	rE = *(*int64)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(aG)+80)) = rE
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = 164
	fQ = *(*int32)(unsafe.Add(a, uint32(c+180)))
	*(*int32)(unsafe.Add(a, uint32(aG)+72)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aG)+68)) = fQ
	m.StepsLeft = b - 1
	bR = Fn7300(m, 8)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto c8
	}
	fS = c9
	fT = da
c9:
	fU = aF + 2
	if e == 28 {
		goto da
	}
	fV = 56
db:
	bp = fV
	d = aG
	bS = fU & 65535
	bT = fS
	bq = fT
	au = fU
	f = fP
	h = jd
	goto G
c8:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 43
	db = c + 280
	fR = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = fR
	fS = db
	fT = fR
	goto c9
da:
	fV = 52
	goto db
H:
	fX = 1
	fY = 0
	m.StepsLeft = b - 1
	jg = Fn6899(m, c, 6, fX, fY, bp, bS)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == fX {
		k = c
		l = e
		n = K
		o = L
		p = aF
		q = bp
		r = d
		s = bS
		t = bT
		u = bq
		v = af
		w = au
		x = f
		y = bo
		z = at
		A = ag
		B = aI
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = fY
		goto a
	}
	X = jg
	goto I
J:
	m.StepsLeft = b - 1
	jj = Fn6909(m, c, X)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	jk = m.G1
	if jk == fZ {
		k = c
		l = e
		n = K
		o = L
		p = aF
		q = bp
		r = d
		s = X
		t = bT
		u = bq
		v = af
		w = au
		x = f
		y = bo
		z = at
		A = ag
		B = aI
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = fZ
		goto a
	}
	a5 = jj
	goto K
L:
	bU = bp
	goto M
N:
	if bU != 0 {
		f7 = bU
		a6 = a5
		a7 = bq
		goto R
	}
	jn = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	jo = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	bV = c + 264
	bW = jo
	bX = jn
	goto O
P:
	dc = 0
	jq = m.G1
	if jq == 2 {
		goto dc
	}
	dd = dc
dd:
	jx = m.G1
	if jx == 0 {
		goto de
	}
	aJ = dc
	f1 = dc
df:
	jy = m.G1
	if jy == 0 {
		goto dg
	}
	jB = m.G1
	f2 = 0
	if base.B2i32(jB == f2)|base.B2i32(dd == f2) != 0 {
		goto dh
	}
di:
	jD = m.G1
	if jD == 0 {
		goto dj
	}
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(dd == 1) != 0 {
		goto dk
	}
dl:
	jG = m.G1
	if jG == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jM = m.G1
	if jM == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aF
		q = bV
		r = d
		s = X
		t = bW
		u = bX
		v = af
		w = au
		x = f
		y = bo
		z = at
		A = ag
		B = aI
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 2
		goto a
	}
	f6 = f5
	goto Q
o:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = f4
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	f5 = 0
	goto n
dc:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	dd = jw
	goto dd
de:
	m.StepsLeft = b - 1
	f0 = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aJ = f0
	f1 = base.B2i32(f0 == 0)
	goto df
dg:
	if f1 == 0 {
		goto dn
	}
do:
	f5 = base.B2i32(aJ != 0)
	goto n
dn:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bX
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+21)) = uint8(jz)
	jA = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = jA
	m.StepsLeft = b - 1
	Fn6835(m, bV, aJ)
	a = m.M
	b = m.StepsLeft
	goto do
dh:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		f4 = 0
		goto o
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	jF = m.G1
	if jF == f3 {
		f4 = f3
		goto o
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	f8 = c + 200
	jO = *(*int32)(unsafe.Add(a, uint32(f8)))
	a8 = jO - 12
	j = f8
	goto T
U:
	switch a8 {
	case 0:
		de = a8
		goto aa
	default:
		gd = a8
		goto ae
	case 2, 4:
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aF
		q = a8
		r = d
		s = X
		t = a6
		u = a7
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = aI
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 3
		goto a
	}
	goto X
Y:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ga = base.B2i32(f9 != 12)
	if f9 != 12 {
		dh = ga
		di = a6
		dj = a7
		goto g
	}
	gb = ga
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aF
		q = de
		r = d
		s = X
		t = a6
		u = a7
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = aI
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 4
		goto a
	}
	goto ac
ad:
	gc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gc
	rF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = rF
	dh = gc
	di = a6
	dj = a7
	goto g
af:
	jX = *(*int32)(unsafe.Add(a, uint32(c+204)))
	jY = *(*int32)(unsafe.Add(a, uint32(c+208)))
	bY = c + 264
	bZ = jX
	b0 = jY
	goto ag
ah:
	df = 0
	j0 = m.G1
	if j0 == 2 {
		goto dp
	}
	dg = df
dq:
	j7 = m.G1
	if j7 == 0 {
		goto dr
	}
	aK = df
	gf = df
ds:
	j8 = m.G1
	if j8 == 0 {
		goto dt
	}
	kb = m.G1
	gg = 0
	if base.B2i32(kb == gg)|base.B2i32(dg == gg) != 0 {
		goto du
	}
dv:
	kd = m.G1
	if kd == 0 {
		goto dw
	}
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(dg == 1) != 0 {
		goto dx
	}
dy:
	kg = m.G1
	if kg == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	km = m.G1
	if km == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aF
		q = bY
		r = d
		s = X
		t = bZ
		u = b0
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = aI
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 5
		goto a
	}
	gk = gj
	goto ai
q:
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = gi
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 4
	gj = 0
	goto p
dp:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	dg = j6
	goto dq
dr:
	m.StepsLeft = b - 1
	ge = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aK = ge
	gf = base.B2i32(ge == 0)
	goto ds
dt:
	if gf == 0 {
		goto dA
	}
dB:
	gj = base.B2i32(aK != 0)
	goto p
dA:
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 53
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bZ
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(aK)+21)) = uint8(j9)
	ka = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ka
	m.StepsLeft = b - 1
	Fn6835(m, bY, aK)
	a = m.M
	b = m.StepsLeft
	goto dB
du:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		gi = 0
		goto q
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	gh = 1
	kf = m.G1
	if kf == gh {
		gi = gh
		goto q
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gl = c + 280
	dk = *(*int32)(unsafe.Add(a, uint32(gl)))
	ko = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	m.StepsLeft = b - 1
	Fn7301(m, dk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gl))) = ko
	gm = c + 200
	kp = *(*int32)(unsafe.Add(a, uint32(gm)))
	dl = 0
	br = base.B2i32(uint32(kp-6) < 3)
	dm = dk
	aL = gm
	i = aF + 1
	goto ak
al:
	if br != 0 {
		aD = dl
		dq = br
		dr = dm
		goto h
	}
	dn = c + 24
	kr = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = kr << 1
	b1 = i & 65535
	a0 = dn
	goto am
an:
	m.StepsLeft = b - 1
	kt = Fn6874(m, c, e, b1)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		k = c
		l = e
		n = K
		o = L
		p = b1
		q = br
		r = d
		s = X
		t = a0
		u = aL
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = i
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 6
		goto a
	}
	b2 = kt
	goto ao
ap:
	kw = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(uint32(kw) >> 1)
	kx = *(*int32)(unsafe.Add(a, uint32(aL)))
	do = kx - 14
	switch do {
	case 0, 2:
	default:
		aD = b2
		dq = do
		dr = a0
		goto h
	}
	dp = do
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		k = c
		l = e
		n = K
		o = L
		p = b2
		q = dp
		r = d
		s = X
		t = a0
		u = aL
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = i
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 7
		goto a
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 164
	ds = *(*int32)(unsafe.Add(a, uint32(c+180)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ds
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ds
	b3 = base.B2i32(e == 28)
	bs = ds
	goto au
av:
	if b3 != 0 {
		gy = b3
		goto aE
	}
	bt = base.B2i32(e != 51)
	goto aw
ax:
	gn = kC
	goto ay
az:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(g == 8) != 0 {
		goto dC
	}
dD:
	kF = m.G1
	if kF == 0 {
		goto dE
	}
	goto aA
dC:
	m.StepsLeft = b - 1
	Fn6930(m, c, X, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aD
		q = bt
		r = d
		s = X
		t = bs
		u = aL
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = i
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 8
		goto a
	}
	goto dD
dE:
	dt = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = b - 1
	Z = Fn7300(m, dt)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto c
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(Z-4))))
	if kG&3 == 0 {
		goto c
	}
	if dt == 0 {
		goto c
	}
	base.MemoryFill(m, Z, int32(0), dt)
c:
	if Z == 0 {
		ea = K
		eb = L
		ec = aD
		ed = Z
		ee = X
		ef = bs
		eg = aL
		eh = af
		ei = au
		ej = f
		ek = j
		el = at
		em = ag
		en = ah
		eo = ai
		ep = aj
		eq = ak
		er = al
		es = am
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = X
	kH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = kH
	gp = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = gp
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(Z))) = 65682
	kI = *(*int32)(unsafe.Add(a, uint32(c)))
	du = kI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	kK = base.B2i32(dv == 164)
	if dv == 164 {
		goto dF
	}
	gq = kJ
dG:
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = gq
	kL = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if dv == 164 {
		goto dH
	}
	gr = kL
dI:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = gr
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = du
	if aD != 0 {
		goto dJ
	}
	gs = X
dK:
	kM = *(*int32)(unsafe.Add(a, uint32(gs+12)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(c+200)))
	co = kN
	O = Z
	aO = X
	bf = du
	ap = kK
	aq = af
	ad = Z
	ar = at
	as = ag
	Q = ah
	R = ai
	S = aj
	T = ak
	U = al
	V = am
	goto k
dF:
	gq = 0
	goto dG
dH:
	gr = 0
	goto dI
dJ:
	gs = aD
	goto dK
aB:
	gt = 0
	kP = m.G1
	if kP == 2 {
		goto dL
	}
	gu = gt
dM:
	kW = m.G1
	if kW == 2 {
		goto dN
	}
	gv = gt
dO:
	k3 = m.G1
	if k3 == 0 {
		goto dP
	}
	dw = gu
dQ:
	k5 = m.G1
	gw = 0
	if base.B2i32(k5 == gw)|base.B2i32(gv == gw) != 0 {
		goto dR
	}
dS:
	k8 = m.G1
	if k8 == 0 {
		goto dT
	}
dU:
	lj = m.G1
	if lj == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aD
		q = bt
		r = d
		s = X
		t = bs
		u = aL
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = i
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 9
		goto a
	}
	goto aC
dL:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	gu = kV
	goto dM
dV:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = 0
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	gx = 4
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + gx
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = dw
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + gx
	goto dU
dN:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	gv = k2
	goto dO
dP:
	k4 = m.G0
	a9 = k4 - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 15972
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 16831863
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(a9))) = 16931728
	dw = a9
	goto dQ
dR:
	m.StepsLeft = b - 1
	k6 = Fn7259(m, 18572104, 16955816, dw)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto dV
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	b4 = d + 80
	bu = d - -64
	bv = d + 52
	goto aG
aH:
	m.StepsLeft = b - 1
	ln = Fn7029(m, c, b4, X, bu, aD, bv)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		k = c
		l = e
		n = K
		o = L
		p = aD
		q = b4
		r = d
		s = X
		t = bu
		u = bv
		v = af
		w = au
		x = f
		y = j
		z = at
		A = ag
		B = i
		C = ah
		D = ai
		E = aj
		F = h
		G = ak
		H = al
		I = am
		J = 10
		goto a
	}
	aa = ln
	goto aI
aJ:
	dx = c + 200
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = base.B2i32(dy == 7)
	if dz != 0 {
		gz = dy
		gA = dz
		av = c + 184
		Y = c + 280
		gB = aa
		ab = dx
		ac = c + 208
		an = c + 264
		ao = c + 204
		aw = c + 252
		ax = au & 65535
		goto aK
	}
	co = dy
	O = aa
	aO = dz
	bf = bu
	ap = bv
	aq = af
	ad = aa
	ar = dx
	as = ag
	Q = ah
	R = ai
	S = aj
	T = ak
	U = al
	V = am
	goto k
aM:
	lr = *(*int32)(unsafe.Add(a, uint32(ac)))
	dA = lr
	goto aN
aO:
	b5 = dA
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(lt) <= uint32(b5) {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if b6 == 10 {
		goto d
	}
	lu = base.B2i32(b6 == 35)
	if b6 == 35 {
		goto d
	}
	gF = 1
	gG = b5 + gF
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[59]))))
	gH = int32(uint32(lv&2) >> (uint(gF) % 32))
	if gH != 0 {
		b5 = gG
		goto dW
	}
	gK = gG
	ca = gH
	ba = lu
	goto aS
d:
	gI = *(*int32)(unsafe.Add(a, uint32(ac)))
	dB = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gI - dB
	b7 = gI
	b8 = dB
	b9 = d + 16
	goto aP
aQ:
	m.StepsLeft = b - 1
	lx = Fn6838(m, aw, b8, b7, 313, b9)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		k = c
		l = e
		n = K
		o = L
		p = b7
		q = aa
		r = d
		s = b8
		t = av
		u = Y
		v = b9
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 11
		goto a
	}
	gJ = lx
	goto aR
aT:
	cb = gK
	goto aU
aV:
	gL = 0
	m.StepsLeft = b - 1
	Fn6926(m, c, K, cb, gL, gL)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		k = c
		l = e
		n = K
		o = L
		p = cb
		q = aa
		r = d
		s = ca
		t = av
		u = Y
		v = ba
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 12
		goto a
	}
	goto aW
aX:
	gM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gM
	rG = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = rG
	dC = gM
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		k = c
		l = e
		n = K
		o = L
		p = dC
		q = aa
		r = d
		s = ca
		t = av
		u = Y
		v = ba
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 13
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	bw = Fn7300(m, 8)
	a = m.M
	b = m.StepsLeft
	gN = 0
	gO = base.B2i32(bw == gN)
	if gO == gN {
		goto dX
	}
	gQ = gO
dY:
	cc = bw
	dD = gQ
	goto a2
dX:
	*(*int32)(unsafe.Add(a, uint32(bw))) = 43
	gP = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = gP
	gQ = gP
	goto dY
a3:
	gR = 1
	m.StepsLeft = b - 1
	lH = Fn6899(m, c, 6, gR, 0, 56, ax)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == gR {
		k = c
		l = e
		n = K
		o = L
		p = cc
		q = aa
		r = d
		s = dD
		t = av
		u = Y
		v = ba
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 14
		goto a
	}
	aB = lH
	goto a4
a5:
	m.StepsLeft = b - 1
	lK = Fn6909(m, c, aB)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		k = c
		l = e
		n = K
		o = L
		p = cc
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = ba
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 15
		goto a
	}
	bb = lK
	goto a6
a7:
	cd = ba
	goto a8
a9:
	if cd != 0 {
		gZ = bb
		bc = cd
		goto bd
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	lP = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ce = lP
	cf = lO
	goto ba
bb:
	dE = 0
	lR = m.G1
	if lR == 2 {
		goto dZ
	}
	dF = dE
d0:
	lY = m.G1
	if lY == 0 {
		goto d1
	}
	aM = dE
	gT = dE
d2:
	lZ = m.G1
	if lZ == 0 {
		goto d3
	}
	l7 = m.G1
	gU = 0
	if base.B2i32(l7 == gU)|base.B2i32(dF == gU) != 0 {
		goto d4
	}
d5:
	l9 = m.G1
	if l9 == 0 {
		goto d6
	}
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(dF == 1) != 0 {
		goto d7
	}
d8:
	mc = m.G1
	if mc == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mi = m.G1
	if mi == 1 {
		k = c
		l = e
		n = K
		o = L
		p = ce
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = cf
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 16
		goto a
	}
	gY = gX
	goto bc
s:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = gW
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	gX = 0
	goto r
dZ:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	dF = lX
	goto d0
d1:
	m.StepsLeft = b - 1
	gS = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aM = gS
	gT = base.B2i32(gS == 0)
	goto d2
d3:
	if gT == 0 {
		goto ea
	}
eb:
	gX = base.B2i32(aM != 0)
	goto r
ea:
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = cf
	l5 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+21)) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = l6
	m.StepsLeft = b - 1
	Fn6835(m, an, aM)
	a = m.M
	b = m.StepsLeft
	goto eb
d4:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		gW = 0
		goto s
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	gV = 1
	mb = m.G1
	if mb == gV {
		gW = gV
		goto s
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	mk = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = mk - 12
	goto bf
bg:
	switch bd {
	case 0:
		dG = bd
		goto bm
	default:
		g4 = bd
		goto bq
	case 2, 4:
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		k = c
		l = e
		n = K
		o = L
		p = bd
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = bc
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 17
		goto a
	}
	goto bj
bk:
	g0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	g1 = base.B2i32(g0 != 12)
	if g0 != 12 {
		dJ = g1
		dK = bc
		goto i
	}
	g2 = g1
	goto bl
bn:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		k = c
		l = e
		n = K
		o = L
		p = dG
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = bc
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 18
		goto a
	}
	goto bo
bp:
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g3
	rH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = rH
	dJ = g3
	dK = bc
	goto i
br:
	mt = *(*int32)(unsafe.Add(a, uint32(ac)))
	mu = *(*int32)(unsafe.Add(a, uint32(ao)))
	cg = mu
	ch = mt
	goto bs
bt:
	dH = 0
	mw = m.G1
	if mw == 2 {
		goto ec
	}
	dI = dH
ed:
	mD = m.G1
	if mD == 0 {
		goto ee
	}
	aN = dH
	g6 = dH
ef:
	mE = m.G1
	if mE == 0 {
		goto eg
	}
	mH = m.G1
	g7 = 0
	if base.B2i32(mH == g7)|base.B2i32(dI == g7) != 0 {
		goto eh
	}
ei:
	mJ = m.G1
	if mJ == 0 {
		goto ej
	}
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(dI == 1) != 0 {
		goto ek
	}
el:
	mM = m.G1
	if mM == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mS = m.G1
	if mS == 1 {
		k = c
		l = e
		n = K
		o = L
		p = cg
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = ch
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 19
		goto a
	}
	hb = ha
	goto bu
u:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = g9
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	ha = 0
	goto t
ec:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	dI = mC
	goto ed
ee:
	m.StepsLeft = b - 1
	g5 = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aN = g5
	g6 = base.B2i32(g5 == 0)
	goto ef
eg:
	if g6 == 0 {
		goto en
	}
eo:
	ha = base.B2i32(aN != 0)
	goto t
en:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 53
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cg
	mF = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(aN)+21)) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = mG
	m.StepsLeft = b - 1
	Fn6835(m, an, aN)
	a = m.M
	b = m.StepsLeft
	goto eo
eh:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		g9 = 0
		goto u
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	mL = m.G1
	if mL == g8 {
		g9 = g8
		goto u
	}
	goto el
em:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	mU = *(*int32)(unsafe.Add(a, uint32(hc+4)))
	m.StepsLeft = b - 1
	Fn7301(m, hc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = mU
	dL = c + 24
	mV = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = mV << 1
	bx = dL
	ci = i & 65535
	goto bw
bx:
	m.StepsLeft = b - 1
	mX = Fn6874(m, c, 24, ci)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		k = c
		l = e
		n = K
		o = L
		p = bx
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = ci
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = aA
		F = h
		G = aw
		H = ax
		I = az
		J = 20
		goto a
	}
	be = mX
	goto by
bz:
	m0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	hd = int32(uint32(m0) >> 1)
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	m1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	cj = m1 - 14
	dM = hd
	goto bA
bB:
	switch cj {
	case 0, 2:
	default:
		goto j
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		k = c
		l = e
		n = K
		o = L
		p = cj
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = be
		w = ay
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = dM
		F = h
		G = aw
		H = ax
		I = az
		J = 21
		goto a
	}
	goto j
bE:
	he = 40
	ck = ay + he
	cl = d + he
	by = d - -64
	bz = d + 52
	goto bF
bG:
	m.StepsLeft = b - 1
	m7 = Fn7029(m, c, cl, aB, by, be, bz)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		k = c
		l = e
		n = K
		o = L
		p = ck
		q = aa
		r = d
		s = aB
		t = av
		u = Y
		v = be
		w = cl
		x = f
		y = j
		z = ab
		A = ac
		B = i
		C = an
		D = ao
		E = by
		F = h
		G = aw
		H = ax
		I = bz
		J = 22
		goto a
	}
	cm = m7
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	hf = base.B2i32(cn == 7)
	if cn == 7 {
		gC = cn
		gD = hf
		gE = be
		ay = cm
		aA = by
		az = bz
		goto aL
	}
	hg = cn
	hh = hf
	goto bJ
bK:
	a1 = co
	goto bL
bM:
	if a1 != 0 {
		cC = K
		a3 = L
		hF = a1
		bi = aO
		bj = bf
		goto cq
	}
	bA = d + 80
	goto bN
bO:
	hi = 0
	m.StepsLeft = b - 1
	Fn6926(m, c, K, bA, hi, hi)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		k = c
		l = e
		n = K
		o = bA
		p = a1
		q = O
		r = d
		s = aO
		t = bf
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 23
		goto a
	}
	goto bP
bQ:
	nf = *(*int32)(unsafe.Add(a, uint32(c+216)))
	dN = nf
	goto bR
bS:
	if dN != 0 {
		nh = *(*int32)(unsafe.Add(a, uint32(c+204)))
		bg = c + 332
		bB = nh
		goto bT
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c+336)))
	dS = hj
	aP = bA
	aH = hj - 1
	goto bW
bU:
	dO = 0
	nj = m.G1
	if nj == 2 {
		goto ep
	}
	hk = dO
eq:
	nq = m.G1
	if nq == 0 {
		goto er
	}
es:
	nu = m.G1
	hm = 0
	if base.B2i32(nu == hm)|base.B2i32(hk == hm) != 0 {
		goto et
	}
eu:
	nw = m.G1
	if nw == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	nC = m.G1
	if nC == 1 {
		k = c
		l = e
		n = bg
		o = bB
		p = a1
		q = O
		r = d
		s = aO
		t = bf
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 24
		goto a
	}
	hn = dR
	goto bV
ew:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = 0
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	dR = 0
	goto e
ep:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	hk = np
	goto eq
er:
	hl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if !(uint32(hl) <= uint32(bB)) {
		goto es
	}
	cp = bB - hl
	nr = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	ns = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	cq = 0
	dP = nr - 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(uint32(dP-cq)>>1) + cq
	cs = *(*int32)(unsafe.Add(a, uint32(ns+cr<<2)))
	if cs == cp {
		goto ey
	}
	nt = base.B2i32(uint32(cs) < uint32(cp))
	if uint32(cs) < uint32(cp) {
		goto ez
	}
	ct = cq
eA:
	if uint32(cs) < uint32(cp) {
		goto eB
	}
	dQ = cr - 1
eC:
	if uint32(ct) <= uint32(dQ) {
		cq = ct
		dP = dQ
		goto ex
	}
	dR = ct + dO - 1
	goto e
ey:
	dR = dO + cr
	goto e
ez:
	ct = cr + 1
	goto eA
eB:
	dQ = dP
	goto eC
et:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 63, 16850564)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		goto ew
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		k = c
		l = e
		n = dS
		o = aP
		p = a1
		q = O
		r = d
		s = aO
		t = aH
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 25
		goto a
	}
	goto bY
bZ:
	dT = c + 24
	nG = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = nG << 1
	nH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nH
	rI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = rI
	cu = i & 65535
	bC = dT
	goto b0
b1:
	m.StepsLeft = b - 1
	nJ = Fn6874(m, c, 23, cu)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		k = c
		l = e
		n = cu
		o = aP
		p = bC
		q = O
		r = d
		s = aO
		t = aH
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 26
		goto a
	}
	aC = nJ
	goto b2
b3:
	nM = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = int32(uint32(nM) >> 1)
	ho = c + 200
	nN = *(*int32)(unsafe.Add(a, uint32(ho)))
	cv = nN - 14
	a2 = ho
	goto b4
b5:
	switch cv {
	case 0, 2:
	default:
		goto l
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		k = c
		l = e
		n = cv
		o = aP
		p = a2
		q = O
		r = d
		s = aC
		t = aH
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 27
		goto a
	}
	goto l
b8:
	cw = cv
	goto b9
ca:
	hp = 0
	m.StepsLeft = b - 1
	Fn6926(m, c, aH, cw, hp, hp)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		k = c
		l = e
		n = cw
		o = aP
		p = a2
		q = O
		r = d
		s = aC
		t = aH
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 28
		goto a
	}
	goto cb
cc:
	nV = *(*int32)(unsafe.Add(a, uint32(a2)))
	bD = base.B2i32(nV != 8)
	goto cd
ce:
	hq = nW
	goto cf
cg:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(g == 29) != 0 {
		goto eD
	}
eE:
	nZ = m.G1
	if nZ == 0 {
		dX = bD
		bE = aP
		hB = a2
		goto co
	}
	goto ch
eD:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		k = c
		l = e
		n = bD
		o = aP
		p = a2
		q = O
		r = d
		s = aC
		t = aH
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 29
		goto a
	}
	goto eE
ci:
	hr = c + 196
	n1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	cx = c + 264
	dU = hr
	bh = n1
	goto cj
ck:
	dV = 0
	n3 = m.G1
	if n3 == 2 {
		goto eF
	}
	dW = dV
eG:
	oa = m.G1
	if oa == 0 {
		goto eH
	}
	aQ = dV
	ht = dV
eI:
	ob = m.G1
	if ob == 0 {
		goto eJ
	}
	oe = m.G1
	hu = 0
	if base.B2i32(oe == hu)|base.B2i32(dW == hu) != 0 {
		goto eK
	}
eL:
	og = m.G1
	if og == 0 {
		goto eM
	}
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(dW == 1) != 0 {
		goto eN
	}
eO:
	oj = m.G1
	if oj == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	op = m.G1
	if op == 1 {
		k = c
		l = e
		n = cx
		o = dU
		p = bh
		q = O
		r = d
		s = aC
		t = aH
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 30
		goto a
	}
	hy = hx
	goto cl
w:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = hw
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	hx = 0
	goto v
eF:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	dW = n9
	goto eG
eH:
	m.StepsLeft = b - 1
	hs = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aQ = hs
	ht = base.B2i32(hs == 0)
	goto eI
eJ:
	if ht == 0 {
		goto eQ
	}
eR:
	hx = base.B2i32(aQ != 0)
	goto v
eQ:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 55
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bh
	oc = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+21)) = uint8(oc)
	od = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = od
	m.StepsLeft = b - 1
	Fn6835(m, cx, aQ)
	a = m.M
	b = m.StepsLeft
	goto eR
eK:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		hw = 0
		goto w
	}
	goto eL
eM:
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	hv = 1
	oi = m.G1
	if oi == hv {
		hw = hv
		goto w
	}
	goto eO
eP:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 163
	hz = c + 192
	*(*int32)(unsafe.Add(a, uint32(hz))) = bh
	hA = hz
	goto cn
cp:
	dY = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(36)))
	m.StepsLeft = b - 1
	ae = Fn7300(m, dY)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto f
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(ae-4))))
	if os&3 == 0 {
		goto f
	}
	if dY == 0 {
		goto f
	}
	base.MemoryFill(m, ae, int32(0), dY)
f:
	if ae == 0 {
		hT = c
		ex = e
		ey = dX
		ez = bE
		eA = ae
		eB = O
		eC = aC
		eD = aH
		eE = ap
		eF = aq
		eG = ad
		eH = f
		eI = j
		eJ = ar
		eK = as
		eL = Q
		eM = R
		eN = S
		eO = T
		eP = U
		eQ = V
		goto cO
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = ot + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	bF = c + 196
	hC = *(*int32)(unsafe.Add(a, uint32(c+188)))
	dZ = base.B2i32(hC == 164)
	if hC == 164 {
		goto eS
	}
	hD = bF
eT:
	if aC != 0 {
		goto eU
	}
	hE = bF
eV:
	d0 = *(*int32)(unsafe.Add(a, uint32(hE)))
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dZ == d1 {
		goto eW
	}
	cA = d1
	cB = d1
eX:
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = cA
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = d2
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cy
	ow = 47
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(ow)
	if e != 28 {
		goto eY
	}
	d3 = ad
eZ:
	*(*int32)(unsafe.Add(a, uint32(d3+40))) = ae
	aR = d2
	aS = bE
	bH = ae
	bI = aC
	bJ = cz
	bK = bF
	aT = cy
	aU = d3
	aV = d0
	aW = cA
	aX = cB
	aY = dZ
	goto m
eS:
	hD = aC + 12
	goto eT
eU:
	hE = hD
	goto eV
eW:
	ou = *(*int32)(unsafe.Add(a, uint32(bF)))
	ov = *(*int32)(unsafe.Add(a, uint32(c+192)))
	cA = ov
	cB = ou
	goto eX
eY:
	if e != 51 {
		eV = c
		eW = e
		eX = d2
		eY = bE
		eZ = ae
		e0 = O
		e1 = aC
		e2 = cz
		e3 = bF
		e4 = cy
		e5 = O
		e6 = d0
		e7 = cA
		e8 = cB
		e9 = dZ
		fa = Q
		fb = R
		fc = S
		fd = T
		fe = U
		ff = V
		goto cU
	}
	d3 = O
	goto eZ
cr:
	bk = hF
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn6926(m, c, cC, bk, a3, 0)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		k = c
		l = e
		n = cC
		o = a3
		p = bk
		q = O
		r = d
		s = bi
		t = bj
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 31
		goto a
	}
	goto cu
cv:
	oB = *(*int32)(unsafe.Add(a, uint32(c+200)))
	bG = base.B2i32(oB != 8)
	goto cw
cx:
	hG = oC
	goto cy
cz:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(g == 32) != 0 {
		goto e0
	}
e1:
	oF = m.G1
	if oF == 0 {
		aR = bG
		aS = a3
		bH = bk
		bI = bi
		bJ = bj
		bK = ap
		aT = aq
		aU = ad
		aV = f
		aW = j
		aX = ar
		aY = as
		goto m
	}
	goto cA
e0:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		k = c
		l = e
		n = bG
		o = a3
		p = bk
		q = O
		r = d
		s = bi
		t = bj
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 32
		goto a
	}
	goto e1
cB:
	oH = *(*int32)(unsafe.Add(a, uint32(c+196)))
	cD = c + 264
	bl = oH
	goto cC
cD:
	d4 = 0
	oJ = m.G1
	if oJ == 2 {
		goto e2
	}
	d5 = d4
e3:
	oQ = m.G1
	if oQ == 0 {
		goto e4
	}
	a4 = d4
	hI = d4
e5:
	oR = m.G1
	if oR == 0 {
		goto e6
	}
	oU = m.G1
	hJ = 0
	if base.B2i32(oU == hJ)|base.B2i32(d5 == hJ) != 0 {
		goto e7
	}
e8:
	oW = m.G1
	if oW == 0 {
		goto e9
	}
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(d5 == 1) != 0 {
		goto fa
	}
fb:
	oZ = m.G1
	if oZ == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	o5 = m.G1
	if o5 == 1 {
		k = c
		l = e
		n = cD
		o = a3
		p = bl
		q = O
		r = d
		s = bi
		t = bj
		u = ap
		v = aq
		w = ad
		x = f
		y = j
		z = ar
		A = as
		B = i
		C = Q
		D = R
		E = S
		F = h
		G = T
		H = U
		I = V
		J = 33
		goto a
	}
	goto cE
y:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = hL
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	goto x
e2:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 4
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	d5 = oP
	goto e3
e4:
	m.StepsLeft = b - 1
	hH = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	a4 = hH
	hI = base.B2i32(hH == 0)
	goto e5
e6:
	if hI == 0 {
		goto fd
	}
fe:
	goto x
fd:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = 54
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = bl
	oS = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(a4)+21)) = uint8(oS)
	oT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = oT
	m.StepsLeft = b - 1
	Fn6835(m, cD, a4)
	a = m.M
	b = m.StepsLeft
	goto fe
e7:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		hL = 0
		goto y
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	hK = 1
	oY = m.G1
	if oY == hK {
		hL = hK
		goto y
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 163
	*(*int32)(unsafe.Add(a, uint32(c+192))) = bl
	goto cG
cH:
	if e == 51 {
		cN = c
		ib = e
		ic = aR
		id = aS
		ie = bH
		bN = O
		ig = d
		ih = bI
		ii = g
		ij = bJ
		ik = bK
		il = aT
		im = aU
		in = aV
		io = aW
		ip = aX
		iq = aY
		ir = i
		is = Q
		it = R
		iu = S
		iv = h
		iw = T
		ix = U
		iy = V
		goto c2
	}
	if e != 28 {
		fh = c
		fi = e
		fj = aR
		fk = aS
		fl = bH
		fm = O
		fn = d
		fo = bI
		fp = g
		fq = bJ
		fr = bK
		fs = aT
		ft = aU
		fu = aV
		fv = aW
		fw = aX
		fx = aY
		fy = i
		fz = Q
		fA = R
		fB = S
		fC = h
		fD = T
		fE = U
		fF = V
		goto cY
	}
	cE = c + 196
	cF = c + 192
	aE = O
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if d6 != 67 {
		goto fg
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = d8
	o9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aE+44))) = o9
	*(*int32)(unsafe.Add(a, uint32(aE+48))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aE+40)))
	if d9 != 0 {
		aE = d9
		goto ff
	}
	bO = c
	cO = e
	cP = aR
	cQ = aS
	cR = d9
	bP = O
	aZ = d
	cS = d8
	cT = g
	cU = cE
	cV = cF
	cW = aT
	cX = aU
	cY = aV
	cZ = aW
	c0 = aX
	c1 = aY
	c2 = i
	c3 = Q
	c4 = R
	c5 = S
	bQ = h
	c6 = T
	c7 = U
	c8 = V
	goto b
fg:
	if d6 != 47 {
		bO = c
		cO = e
		cP = aR
		cQ = aS
		cR = aE
		bP = O
		aZ = d
		cS = d6
		cT = g
		cU = cE
		cV = cF
		cW = aT
		cX = aU
		cY = aV
		cZ = aW
		c0 = aX
		c1 = aY
		c2 = i
		c3 = Q
		c4 = R
		c5 = S
		bQ = h
		c6 = T
		c7 = U
		c8 = V
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = d7
	o8 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(aE+28))) = o8
	*(*int32)(unsafe.Add(a, uint32(aE+32))) = d7
	bO = c
	cO = e
	cP = aR
	cQ = aS
	cR = aE
	bP = O
	aZ = d
	cS = d7
	cT = g
	cU = cE
	cV = cF
	cW = aT
	cX = aU
	cY = aV
	cZ = aW
	c0 = aX
	c1 = aY
	c2 = i
	c3 = Q
	c4 = R
	c5 = S
	bQ = h
	c6 = T
	c7 = U
	c8 = V
	goto b
cJ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 52
	pb = *(*int32)(unsafe.Add(a, _consts[22]))
	cG = pb
	cH = d + 32
	goto cK
cL:
	hM = 0
	pd = m.G1
	if pd == 2 {
		goto fh
	}
	et = cG
	eu = 16944681
	bL = cH
	hN = hM
fi:
	pm = m.G1
	if pm == 2 {
		goto fj
	}
	hO = hM
fk:
	pt = m.G1
	if pt == 0 {
		goto fl
	}
	ew = hN
fm:
	pv = m.G1
	hP = 0
	if base.B2i32(pv == hP)|base.B2i32(hO == hP) != 0 {
		goto fn
	}
	hQ = bL
fo:
	py = m.G1
	if py == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pI = m.G1
	if pI == 1 {
		k = cG
		l = cH
		n = ea
		o = eb
		p = ec
		q = ed
		r = d
		s = ee
		t = ef
		u = eg
		v = eh
		w = ei
		x = ej
		y = ek
		z = el
		A = em
		B = i
		C = en
		D = eo
		E = ep
		F = h
		G = eq
		H = er
		I = es
		J = 34
		goto a
	}
	hS = hR
	goto cM
fh:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 16
	ph = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(cI)))
	pj = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	et = pi
	eu = pj
	bL = pk
	hN = pl
	goto fi
fq:
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = 0
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 4
	pE = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = et
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = ew
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 16
	hR = 0
	goto z
fj:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 4
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	hO = ps
	goto fk
fl:
	pu = m.G0
	ev = pu - 16
	m.G0 = ev
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = bL
	ew = ev
	goto fm
fn:
	m.StepsLeft = b - 1
	pw = Fn7123(m, et, eu, bL)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		goto fq
	}
	hQ = pw
	goto fo
fp:
	m.G0 = ew + 16
	hR = hQ
	goto z
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 36
	pL = *(*int32)(unsafe.Add(a, _consts[22]))
	cK = pL
	goto cQ
cR:
	hU = 0
	pN = m.G1
	if pN == 2 {
		goto fr
	}
	eR = cK
	eS = 16944681
	bM = d
	hV = hU
fs:
	pW = m.G1
	if pW == 2 {
		goto ft
	}
	hW = hU
fu:
	p3 = m.G1
	if p3 == 0 {
		goto fv
	}
	eU = hV
fw:
	p5 = m.G1
	hX = 0
	if base.B2i32(p5 == hX)|base.B2i32(hW == hX) != 0 {
		goto fx
	}
	hY = bM
fy:
	p8 = m.G1
	if p8 == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	qi = m.G1
	if qi == 1 {
		k = cK
		l = ex
		n = ey
		o = ez
		p = eA
		q = eB
		r = d
		s = eC
		t = eD
		u = eE
		v = eF
		w = eG
		x = eH
		y = eI
		z = eJ
		A = eK
		B = i
		C = eL
		D = eM
		E = eN
		F = h
		G = eO
		H = eP
		I = eQ
		J = 35
		goto a
	}
	h0 = hZ
	goto cS
fr:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 16
	pR = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(pR)))
	pS = *(*int32)(unsafe.Add(a, uint32(cL)))
	pT = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	eR = pS
	eS = pT
	bM = pU
	hV = pV
	goto fs
fA:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = 0
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eR
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eU
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 16
	hZ = 0
	goto A
ft:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 4
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	hW = p2
	goto fu
fv:
	p4 = m.G0
	eT = p4 - 16
	m.G0 = eT
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = bM
	eU = eT
	goto fw
fx:
	m.StepsLeft = b - 1
	p6 = Fn7123(m, eR, eS, bM)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		goto fA
	}
	hY = p6
	goto fy
fz:
	m.G0 = eU + 16
	hZ = hY
	goto A
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	h1 = 0
	ql = m.G1
	if ql == 2 {
		goto fB
	}
	h2 = h1
fC:
	qs = m.G1
	if qs == 2 {
		goto fD
	}
	h3 = h1
fE:
	qz = m.G1
	if qz == 0 {
		goto fF
	}
	fg = h2
fG:
	qB = m.G1
	h4 = 0
	if base.B2i32(qB == h4)|base.B2i32(h3 == h4) != 0 {
		goto fH
	}
fI:
	qE = m.G1
	if qE == 0 {
		goto fJ
	}
fK:
	qP = m.G1
	if qP == 1 {
		k = eV
		l = eW
		n = eX
		o = eY
		p = eZ
		q = e0
		r = d
		s = e1
		t = e2
		u = e3
		v = e4
		w = e5
		x = e6
		y = e7
		z = e8
		A = e9
		B = i
		C = fa
		D = fb
		E = fc
		F = h
		G = fd
		H = fe
		I = ff
		J = 36
		goto a
	}
	goto cW
fB:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	h2 = qr
	goto fC
fL:
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = 0
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	h5 = 4
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + h5
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = fg
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + h5
	goto fK
fD:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 4
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	h3 = qy
	goto fE
fF:
	qA = m.G0
	bm = qA - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = 16028
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 16831863
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(bm))) = 16931728
	fg = bm
	goto fG
fH:
	m.StepsLeft = b - 1
	qC = Fn7259(m, 18572104, 16955816, fg)
	a = m.M
	b = m.StepsLeft
	qD = m.G1
	if qD == 1 {
		goto fL
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	h6 = 0
	qS = m.G1
	if qS == 2 {
		goto fM
	}
	h7 = h6
fN:
	qZ = m.G1
	if qZ == 2 {
		goto fO
	}
	h8 = h6
fP:
	q6 = m.G1
	if q6 == 0 {
		goto fQ
	}
	fG = h7
fR:
	q8 = m.G1
	h9 = 0
	if base.B2i32(q8 == h9)|base.B2i32(h8 == h9) != 0 {
		goto fS
	}
fT:
	rb = m.G1
	if rb == 0 {
		goto fU
	}
fV:
	rm = m.G1
	if rm == 1 {
		k = fh
		l = fi
		n = fj
		o = fk
		p = fl
		q = fm
		r = fn
		s = fo
		t = fq
		u = fr
		v = fs
		w = ft
		x = fu
		y = fv
		z = fw
		A = fx
		B = fy
		C = fz
		D = fA
		E = fB
		F = fC
		G = fD
		H = fE
		I = fF
		J = 37
		goto a
	}
	goto c0
fM:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 4
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	h7 = qY
	goto fN
fW:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = 0
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	ia = 4
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + ia
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = fG
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + ia
	goto fV
fO:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	h8 = q5
	goto fP
fQ:
	q7 = m.G0
	bn = q7 - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 16065
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 16831863
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(bn))) = 16931728
	fG = bn
	goto fR
fS:
	m.StepsLeft = b - 1
	q9 = Fn7259(m, 18572104, 16955816, fG)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto fW
	}
	goto fT
fU:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	fH = *(*int32)(unsafe.Add(a, uint32(cN+196)))
	*(*int32)(unsafe.Add(a, uint32(bN+48))) = fH
	rp = *(*int32)(unsafe.Add(a, uint32(cN+192)))
	*(*int32)(unsafe.Add(a, uint32(bN+44))) = rp
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = fH
	iz = fH
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn6915(m, bO, bQ)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		k = bO
		l = cO
		n = cP
		o = cQ
		p = cR
		q = bP
		r = aZ
		s = cS
		t = cU
		u = cV
		v = cW
		w = cX
		x = cY
		y = cZ
		z = c0
		A = c1
		B = c2
		C = c3
		D = c4
		E = c5
		F = bQ
		G = c6
		H = c7
		I = c8
		J = 38
		goto a
	}
	goto c6
c7:
	rt = *(*int32)(unsafe.Add(a, uint32(aZ+100)))
	if rt != 0 {
		goto fX
	}
fY:
	m.G0 = aZ + 112
	m.StepsLeft = b
	return bP
fX:
	iA = aZ + 104
	ru = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.StepsLeft = b - 1
	Fn7301(m, ru)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(iA))) = 0
	*(*int64)(unsafe.Add(a, uint32(aZ+96))) = 0
	goto fY
}
func Fn7216(m *base.Module, l0 float64, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[64]))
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
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[65])))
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
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 18553128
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
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+18553120+ac<<2)))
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
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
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
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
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
